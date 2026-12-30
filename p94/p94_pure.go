package p94

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p84"
	"unsafe"
)

func Fn83(m *base.Module, l0 int32) int32 {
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
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	f = b3
	B = b4
	aS = b5
	C = b6
	aT = b7
	l = b9
	D = b8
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
	aZ = base.B2i32(E == 17198480)
	if E == 17198480 {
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
	Fn4019(m, U, 17198480)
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
	cA = Fn95(m, x, X, W)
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
	cN = Fn4148(m, 78, y, ab)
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
	Fn4020(m, z, 16828288)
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
	Fn3993(m, ae, 16780193, 0)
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
	db = Fn7598(m, Q, ak)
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
	Fn4013(m, 16905361, S)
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
	dG = Fn4127(m)
	a = m.M
	c = m.StepsLeft
	aR = dG
	goto aY
aZ:
	m.StepsLeft = c - 1
	Fn4142(m, aR, R)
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
func Fn255(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bW, bX, bY, bZ, b0, x, b1, b2, b3, b4, b5, b6, l, F, aV int32
	var G, aW, H, b7, b8, b9, ca, cb, cc, cd, d, ce, cf, aX, y, e int32
	var cg, ch, aY, aZ, I, au, r, ci, J, a0, av, aw, ax, cj, a1, ck int32
	var cl, a2, s, cm, a3, a4, cn, a5, c, ay, co, cp, a6, cq, t, cr int32
	var W, cs, a7, a8, az, ct, cu, cv, X, cw, Y, cx, a9, cy, cz, ba int32
	var aA, Z, cA, bb, cB, cC, cD, cE, cF, aB, cG, cH, cI, aa, aC, bc int32
	var cJ, cK, cL, cM, cN, cO, cP, bd, cQ, cR, aD, cS, be, cT, cU, bf int32
	var cV, cW, cX, cY, cZ, c0, c1, aE, c2, c3, c4, bg, c5, u, c6, bh int32
	var ab, z, c7, c8, bi, aF, bj, c9, K, bk, bl, aG, aH, bm, ac, L int32
	var N, da, bn, ad, db, bo, dc, dd, de, df, dg, aI, dh, di, dj, ae int32
	var aJ, bp, dk, dl, dm, dn, do, dp, dq, bq, dr, ds, aK, dt, br, du int32
	var dv, bs, dw, dx, dy, dz, dA, dB, dC, aL, dD, dE, dF, bt, dG, aM int32
	var dH, af, dI, bu, dJ, dK, bv, dL, dM, bw, bx, n, o, dN, aN, ag int32
	var dO, A, dP, B, by, bz, bA, bB, q, C, bC, bD, bE, bF, bG, bH int32
	var dQ, ah, O, P, dR, bI, dS, dT, ai, dU, bJ, aj, p, v, dV, ak int32
	var dW, dX, al, dY, bK, dZ, d0, d1, d2, d3, aO, d4, d5, d6, am, aP int32
	var bL, d7, d8, d9, ea, eb, ec, ed, bM, ee, ef, aQ, eg, bN, eh, ei int32
	var bO, ej, ek, el, em, en, eo, ep, aR, eq, er, es, bP, et, aS, eu int32
	var bQ, ev, ew, Q, ex, bR, ey, ez, eA, aT, eB, an, eC, eD, ao, eE int32
	var bS, eF, eG, bT, ap, aU, eH, eI, bU, eJ, eK, bV, R, S, D, T int32
	var U, eL, V, aq, ar, as, at, eM, eN, eO, f, g, h, i, j, k int32
	var eP, eQ, eR, eS, eT, eU, E, eV, eW, eX int32
	w = 0
	bW = m.G1
	if bW == 2 {
		goto j
	}
	l = l0
	F = w
	aV = w
	G = w
	aW = w
	H = w
k:
	b7 = m.G1
	if b7 == 2 {
		goto l
	}
	d = w
m:
	ce = m.G1
	if ce == 0 {
		goto n
	}
	y = aV
	e = aW
o:
	cg = m.G1
	if cg == 0 {
		goto p
	}
	I = F
	au = y
	r = H
q:
	ci = m.G1
	if ci == 0 {
		goto r
	}
	aw = au
	ax = G
s:
	cj = m.G1
	a1 = 0
	if base.B2i32(cj == a1)|base.B2i32(d == a1) != 0 {
		goto t
	}
u:
	cl = m.G1
	if cl == 0 {
		goto v
	}
	a2 = aw
	s = ax
w:
	cm = m.G1
	if cm == 0 {
		goto x
	}
	c = l
	ay = a2
y:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
	t = ay
A:
	cr = m.G1
	if cr != 0 {
		goto B
	}
	W = base.B2i32(t < -2142683646)
C:
	cs = m.G1
	if cs == 0 {
		goto D
	}
	az = W
E:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
	X = t
G:
	cw = m.G1
	if cw == 0 {
		goto H
	}
	Y = az
I:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(d == 3) != 0 {
		goto J
	}
	ba = X
K:
	aA = Y
	Z = ba
L:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 4) != 0 {
		goto M
	}
	u = Z
N:
	c6 = m.G1
	if c6 == 0 {
		goto O
	}
	ab = aA
	z = r
P:
	c7 = m.G1
	if c7 == 0 {
		goto Q
	}
	ac = ab
	L = s
	N = z
R:
	da = m.G1
	if da == 0 {
		goto S
	}
	ad = ac
T:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(d == 5) != 0 {
		goto U
	}
	aM = ad
V:
	dH = m.G1
	if dH == 0 {
		goto W
	}
	af = aM
X:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(d == 6) != 0 {
		goto Y
	}
	bv = u
Z:
	dL = m.G1
	if dL == 0 {
		goto aa
	}
	bw = N
ab:
	bx = af
	n = bv
	o = bw
ac:
	dN = m.G1
	if dN == 0 {
		goto ad
	}
	aN = bx
	ag = L
ae:
	dO = m.G1
	if dO == 0 {
		goto af
	}
	ah = c
	O = aN
	P = ag
ag:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(d == 7) != 0 {
		goto ah
	}
	ai = ah
ai:
	dU = m.G1
	if ai != 0 {
		goto aj
	}
	bJ = 1
ak:
	if bJ == 0 {
		R = ai
		S = O
		D = n
		T = P
		U = o
		goto b
	}
	aj = ai
	p = O
	v = P
c:
	dV = m.G1
	if dV != 0 {
		goto al
	}
	ak = base.B2i32(p&1 == 0)
am:
	dW = m.G1
	if dW == 0 {
		goto an
	}
	al = ak
ao:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(d == 8) != 0 {
		goto ap
	}
	aS = al
aq:
	eu = m.G1
	if eu == 0 {
		ap = aS
		aU = v
		goto ar
	}
	bQ = aS
as:
	ev = m.G1
	if ev == 0 {
		goto at
	}
	Q = bQ
au:
	ex = m.G1
	if Q != 0 {
		goto av
	}
	bR = 1
aw:
	if bR != 0 {
		goto ax
	}
	an = Q
ay:
	eC = m.G1
	if eC == 0 {
		goto az
	}
	ao = v
aA:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(d == 10) != 0 {
		goto aB
	}
	bT = an
aC:
	ap = bT
	aU = ao
ar:
	eH = m.G1
	if eH == 0 {
		goto aD
	}
aE:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(d == 11) != 0 {
		goto aF
	}
	bV = n
aG:
	R = ap
	S = p
	D = bV
	T = aU
	U = o
b:
	eL = m.G1
	if eL == 0 {
		goto aH
	}
	V = R
	aq = S
	ar = D
	as = T
	at = U
d:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(d == 12) != 0 {
		goto aI
	}
aJ:
	eO = m.G1
	if eO == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 24
	b0 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(x)))
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	l = b1
	F = b2
	aV = b6
	G = b3
	aW = b4
	H = b5
	goto k
a:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = k
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = j
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 24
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
	d = cd
	goto m
n:
	cf = m.G0
	aX = cf - 80
	m.G0 = aX
	y = base.B2i32(l == 0)
	e = aX
	goto o
p:
	if y != 0 {
		V = l
		aq = F
		ar = y
		as = G
		at = H
		goto d
	}
	if l&3 != 0 {
		V = l
		aq = F
		ar = y
		as = G
		at = H
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l)))
	if ch&31 != 12 {
		V = l
		aq = F
		ar = y
		as = G
		at = H
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aZ = aY & -2
	I = aZ
	au = aZ
	r = aY
	goto q
r:
	J = au
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = base.B2i32(J == 17201076)
	if J == 17201076 {
		a2 = J
		s = a0
		goto w
	}
	av = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if av != 0 {
		J = av
		goto aL
	}
	aw = av
	ax = a0
	goto s
t:
	m.StepsLeft = b - 1
	Fn4019(m, I, 17201076)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		f = l
		g = I
		h = aw
		i = ax
		j = r
		k = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	a3 = l + 20
	a4 = r & 1
	if a4 != 0 {
		goto aM
	}
	cn = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = cn
aN:
	c = a5
	ay = a4
	goto y
aM:
	a5 = a3
	goto aN
z:
	m.StepsLeft = b - 1
	cp = Fn360(m, c)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cq = m.G1
	if cq == a6 {
		f = c
		g = I
		h = ay
		i = s
		j = r
		k = a6
		goto a
	}
	t = cp
	goto A
B:
	W = I
	goto C
D:
	if W != 0 {
		a8 = W
		goto f
	}
	a7 = base.B2i32(t&1 == 0)
	if t&1 == 0 {
		a8 = a7
		goto f
	}
	aA = a7
	Z = t - 4800002
	goto L
f:
	az = a8
	goto E
F:
	m.StepsLeft = b - 1
	cu = Fn360(m, c)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		f = c
		g = az
		h = t
		i = s
		j = r
		k = 2
		goto a
	}
	X = cu
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 4800003
	Y = e - -64
	goto I
J:
	a9 = 1
	m.StepsLeft = b - 1
	cy = Fn8625(m, X, 45, a9, Y)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == a9 {
		f = c
		g = Y
		h = X
		i = s
		j = r
		k = 3
		goto a
	}
	ba = cy
	goto K
M:
	bb = 0
	cB = m.G1
	if cB == 2 {
		goto aO
	}
	aa = Z
	aC = 3
	bc = bb
aP:
	cJ = m.G1
	if cJ == 2 {
		goto aQ
	}
	bd = bb
aR:
	cQ = m.G1
	if cQ == 0 {
		goto aS
	}
	aD = bc
aT:
	cS = m.G1
	be = 0
	if base.B2i32(cS == be)|base.B2i32(bd == be) != 0 {
		goto aU
	}
	bf = aa
aV:
	cV = m.G1
	if cV == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c5 = m.G1
	if c5 == 1 {
		f = c
		g = aA
		h = Z
		i = s
		j = r
		k = 4
		goto a
	}
	u = bg
	goto N
aO:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 12
	cF = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(aB)))
	cH = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aa = cG
	aC = cH
	bc = cI
	goto aP
aX:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = 0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aa
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aD
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 12
	bg = 0
	goto g
aQ:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	bd = cP
	goto aR
aS:
	cR = *(*int32)(unsafe.Add(a, _consts[2]))
	aD = cR
	goto aT
aU:
	m.StepsLeft = b - 1
	cT = Fn6870(m, aD, aa, aC)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aX
	}
	bf = cT
	goto aV
aW:
	bg = bf
	goto g
O:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	ab = base.B2i32(bh&128 == 0)
	z = bh
	goto P
Q:
	if ab != 0 {
		R = c
		S = ab
		D = u
		T = s
		U = z
		goto b
	}
	if z&2 != 0 {
		goto aY
	}
	bi = z | 2
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bj = 63
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	K = aF&bj - c9 + int32(uint32(aF)>>12)&31*3600 + int32(uint32(aF)>>6)&bj*60
	bk = 86400
	if 86399 < uint32(K) {
		goto aZ
	}
	bl = K
a0:
	if K < 0 {
		goto a1
	}
	aG = bl
a2:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aG
	aH = aG
	bm = bi
a3:
	ac = aH
	L = base.B2i32(aH == 0)
	N = bm
	goto R
aY:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aH = c8
	bm = z
	goto a3
aZ:
	bl = K - bk
	goto a0
a1:
	aG = K + bk
	goto a2
S:
	if L != 0 {
		bx = ac
		n = u
		o = N
		goto ac
	}
	bn = 1
	ad = ac<<(uint(bn)%32) | bn
	goto T
U:
	bo = 0
	dc = m.G1
	if dc == 2 {
		goto a4
	}
	ae = ad
	aJ = 172801
	bp = bo
a5:
	dk = m.G1
	if dk == 2 {
		goto a6
	}
	bq = bo
a7:
	dr = m.G1
	if dr == 0 {
		goto a8
	}
	aK = bp
a9:
	dt = m.G1
	br = 0
	if base.B2i32(dt == br)|base.B2i32(bq == br) != 0 {
		goto ba
	}
	bs = ae
bb:
	dw = m.G1
	if dw == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dG = m.G1
	if dG == 1 {
		f = c
		g = ad
		h = u
		i = L
		j = N
		k = 5
		goto a
	}
	aM = bt
	goto V
a4:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(aI)))
	di = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	ae = dh
	aJ = di
	bp = dj
	goto a5
bd:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ae
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aK
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 12
	bt = 0
	goto h
a6:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bq = dq
	goto a7
a8:
	ds = *(*int32)(unsafe.Add(a, _consts[2]))
	aK = ds
	goto a9
ba:
	m.StepsLeft = b - 1
	du = Fn6870(m, aK, ae, aJ)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto bd
	}
	bs = du
	goto bb
bc:
	bt = bs
	goto h
W:
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aM
	af = e + 48
	goto X
Y:
	bu = 1
	m.StepsLeft = b - 1
	dJ = Fn8625(m, u, 43, bu, af)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == bu {
		f = c
		g = af
		h = u
		i = L
		j = N
		k = 6
		goto a
	}
	bv = dJ
	goto Z
aa:
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = dM
	goto ab
ad:
	aN = 1
	ag = base.B2i32(o&128 == 0)
	goto ae
af:
	if ag != 0 {
		B = aN
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if A == 0 {
		B = A
		goto e
	}
	if A&3 != 0 {
		B = A
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(A)))
	q = A
	C = ag
	bC = dP & 31
be:
	bD = bC - 10
	switch bD {
	case 0:
		aj = bD
		p = q
		v = C
		goto c
	default:
		bH = q
	case 5:
		goto bf
	case 11:
		goto bg
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 1
	dQ = *(*int32)(unsafe.Add(a, _consts[3]))
	ah = e + 32
	O = bH
	P = dQ
	goto ag
bf:
	bF = *(*int32)(unsafe.Add(a, uint32(q+12)))
	bG = base.B2i32(bF != 1)
	if bF != 1 {
		aj = bG
		p = q
		v = C
		goto c
	}
	R = bG
	S = q
	D = n
	T = C
	U = o
	goto b
bg:
	bE = base.B2i32(2 <= uint32(q))
	if 2 <= uint32(q) {
		aj = bE
		p = q
		v = C
		goto c
	}
	R = bE
	S = q
	D = n
	T = C
	U = o
	goto b
e:
	by = base.I32_rotl(B, int32(31))
	bz = base.B2i32(5 < uint32(by))
	bA = 1
	if bA<<(uint(by)%32)&43 != 0 {
		goto bi
	}
	bB = bA
bj:
	if bB == 0 {
		bH = B
		goto bh
	}
	q = B
	C = bz
	bC = B&1 | 20
	goto be
bi:
	bB = bz
	goto bj
ah:
	bI = 1
	m.StepsLeft = b - 1
	dS = Fn8625(m, O, P, bI, ah)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == bI {
		f = ah
		g = O
		h = n
		i = P
		j = o
		k = 7
		goto a
	}
	ai = dS
	goto ai
aj:
	bJ = dU
	goto ak
al:
	ak = aj
	goto am
an:
	if ak != 0 {
		bQ = ak
		goto as
	}
	dX = *(*int32)(unsafe.Add(a, _consts[4]))
	al = dX
	goto ao
ap:
	bK = 0
	dZ = m.G1
	if dZ == 2 {
		goto bk
	}
	am = p
	aP = al
	bL = bK
bl:
	d7 = m.G1
	if d7 == 2 {
		goto bm
	}
	bM = bK
bn:
	ee = m.G1
	if ee == 0 {
		goto bo
	}
	aQ = bL
bp:
	eg = m.G1
	bN = 0
	if base.B2i32(eg == bN)|base.B2i32(bM == bN) != 0 {
		goto bq
	}
	bO = am
br:
	ej = m.G1
	if ej == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	et = m.G1
	if et == 1 {
		f = al
		g = p
		h = n
		i = v
		j = o
		k = 8
		goto a
	}
	aS = bP
	goto aq
bk:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 12
	d3 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	am = d4
	aP = d5
	bL = d6
	goto bl
bt:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = am
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aQ
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 12
	bP = 0
	goto i
bm:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bM = ed
	goto bn
bo:
	ef = *(*int32)(unsafe.Add(a, _consts[2]))
	aQ = ef
	goto bp
bq:
	m.StepsLeft = b - 1
	eh = Fn6870(m, aQ, am, aP)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto bt
	}
	bO = eh
	goto br
bs:
	bP = bO
	goto i
at:
	ew = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = ew
	goto au
av:
	bR = ex
	goto aw
ax:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(d == 9) != 0 {
		goto bu
	}
	aT = Q
bv:
	eB = m.G1
	if eB == 0 {
		goto bw
	}
bx:
	an = aT
	goto ay
bu:
	m.StepsLeft = b - 1
	ez = Fn7939(m, 16835376, 3)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		f = Q
		g = p
		h = n
		i = v
		j = o
		k = 9
		goto a
	}
	aT = ez
	goto bv
bw:
	*(*int32)(unsafe.Add(a, _consts[5])) = aT
	goto bx
az:
	eD = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eD
	ao = e + 16
	goto aA
aB:
	bS = 1
	m.StepsLeft = b - 1
	eF = Fn8625(m, p, an, bS, ao)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == bS {
		f = an
		g = p
		h = n
		i = ao
		j = o
		k = 10
		goto a
	}
	bT = eF
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	goto aE
aF:
	bU = 1
	m.StepsLeft = b - 1
	eJ = Fn8625(m, n, 43, bU, e)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bU {
		f = ap
		g = p
		h = n
		i = aU
		j = o
		k = 11
		goto a
	}
	bV = eJ
	goto aG
aH:
	m.G0 = e + 80
	m.StepsLeft = b
	return D
aI:
	m.StepsLeft = b - 1
	Fn4020(m, V, 16871513)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		f = V
		g = aq
		h = ar
		i = as
		j = at
		k = 12
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ab, b4, b5, b6, b7, b8, x, b9, ca, cb, cc, cd, b, s, f, a1 int32
	var F, ce, cf, cg, ch, ci, cj, ck, g, cl, G, cm, H, cn, a2, ac int32
	var a3, co, cp, ad, cq, a4, cr, I, ae, af, a5, cs, ag, a6, ah, a7 int32
	var ai, ct, cu, y, cv, cw, a8, cx, cy, aj, cz, ak, al, am, cA, a9 int32
	var ba, an, cB, bb, ao, cC, bc, cD, cE, bd, be, bf, bg, bh, ap, v int32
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
	co = Fn592(m, b, 16777390, ac, ac, a3)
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
	cu = Fn9848(m, ai)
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
	ct = Fn9851(m, ag, ai)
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
	cE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	bd = *(*int32)(unsafe.Add(a, uint32(b)+144))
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
	cI = Fn592(m, b, 16958710, at, at, at)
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
	cN = Fn591(m, b)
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
	cT = Fn592(m, b, 16777334, aw, aw, aw)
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
	c0 = Fn592(m, b, 16958710, aA, aA, aA)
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
	c8 = Fn591(m, b)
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
	ds = Fn9848(m, aI)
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
	dr = Fn9851(m, aG, aI)
	a = m.M
	c = m.StepsLeft
	B = dr
	goto aW
aj:
	bQ = 0
	aN = 1
	m.StepsLeft = c - 1
	dz = Fn590(m, b, t, bQ, bQ, aN, aN)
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
	dF = Fn592(m, d, 16940841, bU, bV, bV)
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
	dM = Fn9848(m, aX)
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
	dL = Fn9851(m, aV, aX)
	a = m.M
	c = m.StepsLeft
	D = dL
	goto a2
aw:
	aZ = 0
	b2 = 1
	m.StepsLeft = c - 1
	dT = Fn590(m, d, t, aZ, aZ, b2, aZ)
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
func Fn716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bF = Fn974(m, b)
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
	bO = Fn9848(m, Y)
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
	bN = Fn9851(m, W, Y)
	a = m.M
	d = m.StepsLeft
	u = bN
	goto ak
r:
	aM = bW
	goto s
u:
	m.StepsLeft = d - 1
	bY = Fn974(m, b)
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
	b6 = Fn974(m, b)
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
	ck = Fn9848(m, am)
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
	cj = Fn9851(m, ak, am)
	a = m.M
	d = m.StepsLeft
	z = cj
	goto ar
M:
	a6 = 0
	m.StepsLeft = d - 1
	cr = Fn713(m, b, c, a6, a6)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16889213
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16979114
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
func Fn777(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, cg, ch, ci, cj, ck, f, cl, cm, cn, co, cp, cq, cr, cs, ct int32
	var b, a9, ba, aq, bb, bc, bd, be, bf, cu, cv, cw, cx, cy, cz, cA int32
	var g, cB, cC, bg, bh, ar, e, j, cD, as, cE, bi, bj, at, cF, cG int32
	var v, bk, c, bl, bm, w, cH, cI, cJ, cK, s, x, y, cL, bn, bo int32
	var cM, bp, cN, cO, bq, au, av, aw, cP, P, k, z, ax, cQ, br, bs int32
	var cR, cS, cT, cU, cV, Q, cW, cX, cY, cZ, R, ay, az, bt, c0, c1 int32
	var c2, c3, c4, c5, c6, bu, c7, c8, aA, c9, bv, da, db, bw, dc, dd int32
	var de, df, dg, dh, di, S, dj, dk, dl, bx, dm, aB, dn, do, T, A int32
	var dp, aC, dq, dr, by, ds, dt, du, bz, U, bA, aD, aE, dv, bB, bC int32
	var dw, bD, dx, dy, bE, aF, aG, aH, dz, V, t, B, aI, dA, bF, dB int32
	var dC, dD, dE, dF, W, dG, dH, dI, dJ, X, aJ, aK, bG, dK, dL, dM int32
	var dN, dO, dP, dQ, bH, dR, dS, aL, dT, bI, dU, dV, bJ, dW, dX, dY int32
	var dZ, d0, d1, d2, Y, d3, d4, d5, bK, d6, aM, d7, d8, Z, C, d9 int32
	var bL, ea, eb, bM, ec, ed, aN, aa, bN, aO, aP, ee, bO, bP, ef, bQ int32
	var eg, eh, bR, aQ, aR, aS, ei, ab, u, E, aT, ej, bS, ek, el, em int32
	var en, eo, ac, ep, eq, er, es, ad, aU, aV, bT, et, eu, ev, ew, ex int32
	var ey, ez, bU, eA, eB, aW, eC, bV, eD, eE, bW, eF, eG, eH, eI, eJ int32
	var eK, eL, ae, eM, eN, eO, bX, eP, aX, eQ, eR, af, F, eS, bY, eT int32
	var eU, bZ, eV, eW, eX, b0, b1, ag, G, H, ah, eY, ai, b2, aY, aZ int32
	var eZ, b3, a0, e0, b4, e1, e2, b5, a1, a2, a3, a4, e3, aj, a5, D int32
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
	a9 = i
	ba = i
	aq = 1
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
	bi = ar
	bj = ba
	at = aq
u:
	cF = m.G1
	if cF == 0 {
		goto v
	}
	v = bf
w:
	bk = bi
	c = bj
	bl = at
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
	s = bk
	x = bl
	y = bm
z:
	cL = m.G1
	if cL == 0 {
		goto A
	}
	P = s
	k = x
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
	U = by
	bA = k
	aD = z
	aE = A
J:
	dv = m.G1
	if dv == 0 {
		goto K
	}
	V = U
	t = bA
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
	aa = bM
	bN = t
	aO = B
	aP = C
T:
	ee = m.G1
	if ee == 0 {
		goto U
	}
	ab = aa
	u = bN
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
	ag = b1
	G = u
	H = E
	ah = F
e:
	eY = m.G1
	if eY == 0 {
		goto ae
	}
	ai = ag
	b2 = G
	aY = H
	aZ = ah
af:
	eZ = m.G1
	if eZ == 0 {
		goto ag
	}
	aj = ai
	a5 = c
	D = b2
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
	J = cd
	K = ao
	L = D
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
	cm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	co = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b = cl
	a9 = ct
	ba = cm
	aq = cs
	bb = cn
	bc = co
	bd = cp
	be = cq
	bf = cr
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
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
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
	bi = cE
	bj = as
	at = base.B2i32(aq == 0)
	goto u
v:
	if at != 0 {
		goto ar
	}
	cG = *(*int32)(unsafe.Add(a, _consts[6]))
	v = cG
	goto w
y:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+144))
	s = cK
	x = int32(uint32(cJ)>>8)&127 - 14
	y = cI
	goto z
A:
	switch x {
	case 0:
	case 1:
		U = s
		bA = x
		aD = y
		aE = w
		goto J
	case 2:
		aa = s
		bN = x
		aO = y
		aP = w
		goto T
	default:
		ai = s
		b2 = x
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
	P = cP
	k = au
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
	R = 16855570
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
		l = P
		n = c
		o = k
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
	c8 = *(*int32)(unsafe.Add(a, _consts[7]))
	aA = c8
	goto aC
aD:
	m.StepsLeft = d - 1
	da = Fn7527(m, aA, R, ay, az)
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
	dq = Fn8625(m, A, v, aC, T)
	a = m.M
	d = m.StepsLeft
	dr = m.G1
	if dr == aC {
		l = T
		n = c
		o = k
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
		J = bz
		K = c
		L = k
		N = z
		O = A
		goto c
	}
	ag = bz
	G = k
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
	V = dz
	t = aF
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
	X = 16785593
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
		l = V
		n = c
		o = t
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
	dS = *(*int32)(unsafe.Add(a, _consts[7]))
	aL = dS
	goto aN
aO:
	m.StepsLeft = d - 1
	dU = Fn7527(m, aL, X, aJ, aK)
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
	ea = Fn8625(m, C, v, bL, Z)
	a = m.M
	d = m.StepsLeft
	eb = m.G1
	if eb == bL {
		l = Z
		n = c
		o = t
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
		ag = aN
		G = t
		H = B
		ah = C
		goto e
	}
	J = aN
	K = c
	L = t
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
	ab = ei
	u = aQ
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
	ad = 16837066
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
		l = ab
		n = c
		o = u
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
	eB = *(*int32)(unsafe.Add(a, _consts[7]))
	aW = eB
	goto aY
aZ:
	m.StepsLeft = d - 1
	eD = Fn7527(m, aW, ad, aU, aV)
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
	eT = Fn8625(m, F, v, bY, af)
	a = m.M
	d = m.StepsLeft
	eU = m.G1
	if eU == bY {
		l = af
		n = c
		o = u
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
		J = b0
		K = c
		L = u
		N = E
		O = F
		goto c
	}
	b1 = b0
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	J = ag
	K = c
	L = G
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
		a1 = c
		a2 = b3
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
	a1 = b5
	a2 = e2
	a3 = e0
	a4 = a0
l:
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aj = e3
	a5 = a1
	D = a2
	I = a3
	ak = a4
	goto ah
a3:
	a1 = c
	a2 = b3
	a3 = 0
	a4 = aZ
	goto l
ai:
	b6 = 0
	e5 = m.G1
	if e5 == 2 {
		goto a4
	}
	am = 16885419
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
		l = aj
		n = a5
		o = D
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
	fm = *(*int32)(unsafe.Add(a, _consts[7]))
	a8 = fm
	goto a9
ba:
	m.StepsLeft = d - 1
	fo = Fn7527(m, a8, am, a6, a7)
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
	fE = Fn8625(m, ap, v, cc, e)
	a = m.M
	d = m.StepsLeft
	fF = m.G1
	if fF == cc {
		l = ap
		n = ao
		o = D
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
	ce = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if ce != 0 {
		bk = J
		c = ce
		bl = L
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
func Fn1256(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn1509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, b3, b4, b5, b6, b7, x, b8, b9, ca, cb, cc, cd, h, d, g int32
	var O, a4, P, ce, cf, cg, ch, ci, cj, ck, i, cl, y, cm, cn, a5 int32
	var a6, aB, e, j, co, ag, aC, aD, cp, a7, cq, cr, a8, cs, a9, ah int32
	var ct, ba, cu, ai, f, cv, cw, cx, cy, cz, cA, bb, cB, cC, aE, aF int32
	var cD, cE, cF, cG, cH, cI, cJ, cK, bc, cL, cM, Q, cN, bd, cO, cP int32
	var aj, cQ, cR, cS, cT, cU, cV, cW, be, cX, cY, cZ, bf, bg, c0, c int32
	var c1, c2, c3, bh, c4, c5, bi, bj, c6, bk, bl, ak, aG, z, c7, al int32
	var aH, aI, c8, c9, da, bm, db, bn, am, dc, aJ, an, ao, dd, de, df int32
	var dg, dh, di, R, dj, dk, dl, dm, dn, bo, bp, t, A, B, do, dp int32
	var dq, dr, ds, dt, du, v, dv, bq, k, aK, dw, br, dx, bs, ap, dy int32
	var S, dz, bt, aL, dA, bu, dB, dC, aq, bv, ar, aM, dD, bw, dE, dF int32
	var as, aN, C, dG, aO, dH, dI, dJ, dK, dL, bx, dM, dN, D, by, dO int32
	var dP, dQ, dR, dS, dT, dU, aP, dV, bz, at, bA, dW, au, dX, bB, dY int32
	var dZ, aQ, d0, T, bC, d1, d2, aR, d3, d4, bD, d5, bE, d6, bF, bG int32
	var bH, d7, d8, d9, ea, eb, ec, bI, ed, ee, ef, aS, eg, w, eh, U int32
	var ei, ej, ek, el, bJ, av, em, aT, en, eo, ep, eq, er, bK, es, et int32
	var E, bL, eu, ev, ew, ex, ey, ez, eA, aU, eB, bM, aw, bN, eC, ax int32
	var eD, bO, eE, eF, aV, eG, V, bP, eH, eI, aW, eJ, eK, bQ, eL, bR int32
	var eM, bS, bT, bU, eN, eO, eP, eQ, eR, eS, bV, eT, eU, eV, aX, eW int32
	var F, eX, eY, eZ, e0, e1, G, H, I, J, e2, e3, e4, e5, e6, e7 int32
	var W, e8, e9, fa, fb, fc, fd, X, Y, K, Z, aa, ab, fe, ff, fg int32
	var bW, aY, aZ, a0, a1, a2, fh, fi, ay, fj, fk, fl, az, ac, L, ad int32
	var ae, af, fm, fn, aA, fo, fp, fq, bX, bY, bZ, b0, b1, b2, fr, fs int32
	var a3, ft, fu, fv, l, n, o, p, q, r, s, fw, fx, fy, fz, fA int32
	var fB, N, fC, fD, fE int32
	u = 0
	b3 = m.G1
	if b3 == 2 {
		goto m
	}
	h = l0
	d = l1
	g = l2
	O = u
	a4 = u
	P = u
n:
	ce = m.G1
	if ce == 2 {
		goto o
	}
	i = u
p:
	cl = m.G1
	if cl != 0 {
		goto q
	}
	y = base.B2i32(g == 0)
r:
	cm = m.G1
	if cm == 0 {
		goto s
	}
	aB = O
	e = y
	j = P
t:
	co = m.G1
	if co == 0 {
		goto u
	}
	aD = aB
v:
	cp = m.G1
	a7 = 0
	if base.B2i32(cp == a7)|base.B2i32(i == a7) != 0 {
		goto w
	}
x:
	cr = m.G1
	if cr == 0 {
		goto y
	}
	a8 = aD
z:
	cs = m.G1
	if cs == 0 {
		goto A
	}
	ai = g
	f = a8
B:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(i == 1) != 0 {
		goto C
	}
	c = ai
D:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(i == 2) != 0 {
		goto E
	}
	bh = h
F:
	c4 = m.G1
	if c4 == 0 {
		goto G
	}
	ak = bh
	aG = d
	z = j
H:
	c7 = m.G1
	if c7 == 0 {
		goto I
	}
	aI = aG
J:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
L:
	da = m.G1
	if da == 0 {
		goto M
	}
	bm = aI
N:
	db = m.G1
	if db == 0 {
		goto O
	}
	an = ak
	ao = bm
P:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(i == 4) != 0 {
		goto Q
	}
R:
	fc = m.G1
	if fc == 0 {
		goto S
	}
	X = an
	Y = ao
	K = c
	Z = f
	aa = e
	ab = z
d:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(i == 5) != 0 {
		goto T
	}
U:
	fg = m.G1
	if fg == 0 {
		goto V
	}
	bW = X
	aY = Y
	aZ = K
	a0 = Z
	a1 = aa
	a2 = ab
W:
	fh = m.G1
	if fh == 0 {
		goto X
	}
	ay = bW
Y:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(i == 6) != 0 {
		goto Z
	}
aa:
	fl = m.G1
	if fl == 0 {
		goto ab
	}
	az = ay
	ac = aY
	L = aZ
	ad = a0
	ae = a1
	af = a2
e:
	fm = m.G1
	if fm == 0 {
		goto ac
	}
	aA = az
ad:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(i == 7) != 0 {
		goto ae
	}
af:
	fq = m.G1
	if fq == 0 {
		goto ag
	}
	bX = aA
	bY = ac
	bZ = L
	b0 = ad
	b1 = ae
	b2 = af
ah:
	fr = m.G1
	if fr == 0 {
		goto ai
	}
	a3 = bX
aj:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(i == 8) != 0 {
		goto ak
	}
al:
	fv = m.G1
	if fv == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 24
	b7 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cc = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h = b8
	d = cd
	g = b9
	O = ca
	a4 = cb
	P = cc
	goto n
a:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = s
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(N))) = l
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = r
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 24
	m.StepsLeft = b
	return 0
o:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	i = ck
	goto p
q:
	y = a4
	goto r
s:
	if y != 0 {
		X = h
		Y = d
		K = g
		Z = O
		aa = y
		ab = P
		goto d
	}
	if g&3 != 0 {
		X = h
		Y = d
		K = g
		Z = O
		aa = y
		ab = P
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if cn&31 != 12 {
		X = h
		Y = d
		K = g
		Z = O
		aa = y
		ab = P
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a6 = a5 & -2
	aB = a6
	e = a6
	j = a5
	goto t
u:
	ag = aB
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ag == 17924916 {
		a8 = ag
		goto z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	if aC != 0 {
		ag = aC
		goto an
	}
	aD = aC
	goto v
w:
	m.StepsLeft = b - 1
	Fn4019(m, e, 17924916)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		l = h
		n = d
		o = g
		p = aD
		q = e
		r = j
		s = 0
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a9 = g + 20
	if j&1 == 0 {
		goto ao
	}
	ba = a9
ap:
	cu = *(*int32)(unsafe.Add(a, _consts[11]))
	ai = cu
	f = ba
	goto B
ao:
	ah = *(*int32)(unsafe.Add(a, uint32(a9)))
	ct = base.B2i32(ah == 0)
	if ah == 0 {
		bW = h
		aY = d
		aZ = ct
		a0 = ah
		a1 = e
		a2 = j
		goto W
	}
	ba = ah
	goto ap
C:
	cw = m.G1
	if cw == 2 {
		goto aq
	}
	aE = ai
	aF = 0
ar:
	cD = m.G1
	cE = m.G1
	if cE == 2 {
		goto as
	}
	bc = 0
at:
	if base.B2i32(cD == 0)|base.B2i32(bc == 0) != 0 {
		goto au
	}
	Q = aF
av:
	cN = m.G1
	if cN == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bg = 1
	c0 = m.G1
	if c0 == bg {
		l = h
		n = d
		o = ai
		p = f
		q = e
		r = j
		s = bg
		goto a
	}
	c = bf
	goto D
aq:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 8
	cA = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(bb)))
	cC = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	aE = cB
	aF = cC
	goto ar
ax:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(be))) = aE
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = aF
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 8
	bf = 0
	goto i
as:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	bc = cK
	goto at
au:
	m.StepsLeft = b - 1
	cL = Fn4473(m, aE, 104, 17924852)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto ax
	}
	Q = cL
	goto av
aw:
	bd = Q + 20
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if cO&1 == 0 {
		goto ay
	}
	aj = bd
az:
	m.StepsLeft = b - 1
	Fn1414(m, aj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+84)) = Q
	cQ = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*int32)(unsafe.Add(a, uint32(aj)+80)) = cQ
	bf = Q
	goto i
ay:
	cP = *(*int32)(unsafe.Add(a, uint32(bd)))
	aj = cP
	goto az
E:
	m.StepsLeft = b - 1
	c2 = Fn1476(m, h, d, c)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		l = h
		n = d
		o = c
		p = f
		q = e
		r = j
		s = 2
		goto a
	}
	bh = c2
	goto F
G:
	c5 = base.B2i32(c == 0)
	if c == 0 {
		az = c5
		ac = d
		L = c
		ad = f
		ae = e
		af = j
		goto e
	}
	bi = c & 3
	if bi != 0 {
		az = bi
		ac = d
		L = c
		ad = f
		ae = e
		af = j
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	c6 = base.B2i32(bj&31 != 12)
	if bj&31 != 12 {
		az = c6
		ac = d
		L = c
		ad = f
		ae = e
		af = j
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bl = bk & -2
	ak = bk
	aG = bl
	z = bl
	goto H
I:
	al = aG
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 17924852 {
		bm = al
		goto N
	}
	aH = *(*int32)(unsafe.Add(a, uint32(al)+52))
	if aH != 0 {
		al = aH
		goto aA
	}
	aI = aH
	goto J
K:
	m.StepsLeft = b - 1
	Fn4019(m, z, 17924852)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		l = ak
		n = aI
		o = c
		p = f
		q = e
		r = z
		s = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bn = c + 20
	if ak&1 == 0 {
		goto aB
	}
	aJ = bn
aC:
	an = aJ + 96
	ao = aJ
	goto P
aB:
	am = *(*int32)(unsafe.Add(a, uint32(bn)))
	dc = base.B2i32(am == 0)
	if am == 0 {
		bX = dc
		bY = am
		bZ = c
		b0 = f
		b1 = e
		b2 = z
		goto ah
	}
	aJ = am
	goto aC
Q:
	de = m.G1
	if de == 2 {
		goto aD
	}
	bo = u
	bp = u
	t = an
	A = c
	B = f
aE:
	do = m.G1
	if do == 2 {
		goto aF
	}
	v = u
aG:
	dv = m.G1
	if dv == 0 {
		goto aH
	}
	k = bo
	aK = bp
aI:
	dw = m.G1
	if dw == 0 {
		goto aJ
	}
	ap = aK
aK:
	dy = m.G1
	if dy == 0 {
		goto aL
	}
	S = ap
aM:
	dz = m.G1
	if S != 0 {
		goto aN
	}
	bt = 1
aO:
	aL = 0
	dA = m.G1
	if base.B2i32(dA == aL)|base.B2i32(v == aL) != 0 {
		goto aP
	}
	bu = aL
aQ:
	if bu != 0 {
		goto aR
	}
aS:
	dC = m.G1
	if dC == 0 {
		goto aT
	}
	ar = k
	aM = B
aU:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(v == 1) != 0 {
		goto aV
	}
aW:
	dF = m.G1
	if dF == 0 {
		goto b
	}
	as = ar
	aN = S
	C = aM
aX:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(v == 2) != 0 {
		goto aY
	}
	w = as
aZ:
	eh = m.G1
	if eh == 0 {
		goto a0
	}
	U = aN
a1:
	ei = m.G1
	if ei == 0 {
		goto a2
	}
a3:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(v == 3) != 0 {
		goto a4
	}
f:
	el = m.G1
	if el == 0 {
		goto a5
	}
	av = w
a6:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(v == 4) != 0 {
		goto a7
	}
	F = av
a8:
	eX = m.G1
	if eX == 0 {
		goto a9
	}
ba:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(v == 5) != 0 {
		goto bb
	}
bc:
	e0 = m.G1
	if e0 == 0 {
		goto b
	}
bd:
	e1 = m.G1
	if e1 == 0 {
		goto be
	}
b:
	fb = m.G1
	if fb == 1 {
		l = an
		n = ao
		o = c
		p = f
		q = e
		r = z
		s = 4
		goto a
	}
	goto R
aD:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 20
	di = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(R)))
	dk = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(R)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(R)+12))
	bo = dn
	bp = dl
	t = dk
	A = dj
	B = dm
	goto aE
c:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = J
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(W))) = A
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = H
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 20
	goto b
aF:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	v = du
	goto aG
aH:
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	k = bq
	aK = base.B2i32(bq&-3 == 0)
	goto aI
aJ:
	if aK != 0 {
		goto bd
	}
	if k == 0 {
		goto j
	}
	if k&3 != 0 {
		goto j
	}
	br = 0
	dx = *(*int32)(unsafe.Add(a, uint32(k)))
	if dx&2048 == br {
		bs = br
		goto bf
	}
j:
	bs = 6
bf:
	ap = base.B2i32(bs == 0)
	goto aK
aL:
	if ap != 0 {
		as = k
		aN = ap
		C = B
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	S = k & 3
	goto aM
aN:
	bt = dz
	goto aO
aP:
	bu = bt
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn4467(m, A, k)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		G = k
		H = S
		I = B
		J = 0
		goto c
	}
	goto aS
aT:
	aq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = aq
	if aq == 0 {
		goto b
	}
	bv = aq & 3
	if bv != 0 {
		goto b
	}
	ar = aq
	aM = bv
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn4467(m, A, ar)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dE = m.G1
	if dE == bw {
		G = ar
		H = S
		I = aM
		J = bw
		goto c
	}
	goto aW
aY:
	aO = 0
	dH = m.G1
	if dH == 2 {
		goto bg
	}
	D = as
	by = aO
bh:
	dO = m.G1
	if dO == 2 {
		goto bi
	}
	aP = aO
bj:
	dV = m.G1
	if dV == 0 {
		goto bk
	}
	at = by
	bA = aO
bl:
	dW = m.G1
	if dW == 0 {
		goto bm
	}
	au = at
bn:
	dX = m.G1
	bB = 0
	if base.B2i32(dX == bB)|base.B2i32(aP == bB) != 0 {
		goto bo
	}
	aQ = D
bp:
	d0 = m.G1
	if d0 == 0 {
		goto bq
	}
	T = aQ
	bC = au
br:
	d1 = m.G1
	if d1 == 0 {
		goto bs
	}
	aR = bC
bt:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(aP == 1) != 0 {
		goto bu
	}
	bE = T
bv:
	d6 = m.G1
	if d6 == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eg = m.G1
	if eg == 1 {
		G = as
		H = aN
		I = C
		J = 2
		goto c
	}
	w = aS
	goto aZ
bg:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 8
	dL = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(bx)))
	dN = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	D = dM
	by = dN
	goto bh
k:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = bH
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bF
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = bG
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 8
	aS = 0
	goto g
bi:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	aP = dU
	goto bj
bk:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	at = bz
	bA = bz & 32768
	goto bl
bm:
	if bA != 0 {
		T = D
		bC = at
		goto br
	}
	au = int32(uint32(at)>>16) & 15
	goto bn
bo:
	m.StepsLeft = b - 1
	dY = Fn4745(m, D, au)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		bF = D
		bG = au
		bH = 0
		goto k
	}
	aQ = dY
	goto bp
bq:
	aS = aQ
	goto g
bs:
	d2 = *(*int32)(unsafe.Add(a, uint32(T+28)))
	aR = d2
	goto bt
bu:
	m.StepsLeft = b - 1
	d4 = Fn4745(m, T, aR)
	a = m.M
	b = m.StepsLeft
	bD = 1
	d5 = m.G1
	if d5 == bD {
		bF = T
		bG = aR
		bH = bD
		goto k
	}
	bE = d4
	goto bv
bw:
	aS = bE
	goto g
a0:
	*(*int32)(unsafe.Add(a, uint32(t))) = w
	U = base.B2i32(w == 0)
	goto a1
a2:
	if U != 0 {
		goto f
	}
	if w&3 != 0 {
		goto f
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn4467(m, A, w)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		G = w
		H = U
		I = C
		J = 3
		goto c
	}
	goto f
a5:
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if bJ != 2 {
		av = bJ
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 2
	goto b
a7:
	aT = 0
	en = m.G1
	if en == 2 {
		goto bx
	}
	E = av
	bL = aT
by:
	eu = m.G1
	if eu == 2 {
		goto bz
	}
	aU = aT
bA:
	eB = m.G1
	if eB == 0 {
		goto bB
	}
	aw = bL
	bN = aT
bC:
	eC = m.G1
	if eC == 0 {
		goto bD
	}
	ax = aw
bE:
	eD = m.G1
	bO = 0
	if base.B2i32(eD == bO)|base.B2i32(aU == bO) != 0 {
		goto bF
	}
	aV = E
bG:
	eG = m.G1
	if eG == 0 {
		goto bH
	}
	V = aV
	bP = ax
bI:
	eH = m.G1
	if eH == 0 {
		goto bJ
	}
	aW = bP
bK:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(aU == 1) != 0 {
		goto bL
	}
	bR = V
bM:
	eM = m.G1
	if eM == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eW = m.G1
	if eW == 1 {
		G = av
		H = U
		I = C
		J = 4
		goto c
	}
	F = aX
	goto a8
bx:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 8
	er = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(bK)))
	et = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	E = es
	bL = et
	goto by
l:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = bU
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bS
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bT
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 8
	aX = 0
	goto h
bz:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	aU = eA
	goto bA
bB:
	bM = *(*int32)(unsafe.Add(a, uint32(E)))
	aw = bM
	bN = bM & 32768
	goto bC
bD:
	if bN != 0 {
		V = E
		bP = aw
		goto bI
	}
	ax = int32(uint32(aw)>>16) & 15
	goto bE
bF:
	m.StepsLeft = b - 1
	eE = Fn4745(m, E, ax)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		bS = E
		bT = ax
		bU = 0
		goto l
	}
	aV = eE
	goto bG
bH:
	aX = aV
	goto h
bJ:
	eI = *(*int32)(unsafe.Add(a, uint32(V+28)))
	aW = eI
	goto bK
bL:
	m.StepsLeft = b - 1
	eK = Fn4745(m, V, aW)
	a = m.M
	b = m.StepsLeft
	bQ = 1
	eL = m.G1
	if eL == bQ {
		bS = V
		bT = aW
		bU = bQ
		goto l
	}
	bR = eK
	goto bM
bN:
	aX = bR
	goto h
a9:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = F
	if F == 0 {
		goto b
	}
	if F&3 != 0 {
		goto b
	}
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn4467(m, A, F)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		G = F
		H = U
		I = C
		J = 5
		goto c
	}
	goto bc
be:
	*(*int64)(unsafe.Add(a, uint32(t))) = 8589934594
	goto b
S:
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(f)+12)))
	*(*uint16)(unsafe.Add(a, uint32(ao)+93)) = uint16(fd)
	m.StepsLeft = b
	return c
T:
	m.StepsLeft = b - 1
	Fn4020(m, K, 16778620)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		l = X
		n = Y
		o = K
		p = Z
		q = aa
		r = ab
		s = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	fi = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = fi
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn3993(m, ay, 16797618, 0)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		l = ay
		n = aY
		o = aZ
		p = a0
		q = a1
		r = a2
		s = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	fn = *(*int32)(unsafe.Add(a, _consts[13]))
	aA = fn
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4020(m, L, aA)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		l = aA
		n = ac
		o = L
		p = ad
		q = ae
		r = af
		s = 7
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fs = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = fs
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3993(m, a3, 16797831, 0)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		l = a3
		n = bY
		o = bZ
		p = b0
		q = b1
		r = b2
		s = 8
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if bw == 17925172 {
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
	Fn4019(m, al, 17925172)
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
	Fn4020(m, y, 16873807)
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
	fH = *(*int32)(unsafe.Add(a, _consts[14]))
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
	fK = Fn7939(m, 16777880, 5)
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
	*(*int32)(unsafe.Add(a, _consts[14])) = by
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
	c3 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = c3
	bC = c3
	bD = bB
	goto bH
bI:
	c5 = 0
	m.StepsLeft = b - 1
	f7 = Fn8635(m, bC, bA, ar, c5)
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
		gl = *(*int32)(unsafe.Add(a, _consts[16]))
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
	gp = Fn7939(m, 16777880, 5)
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
	*(*int32)(unsafe.Add(a, _consts[16])) = bE
	goto bP
ab:
	c9 = 0
	m.StepsLeft = b - 1
	gt = Fn8625(m, o, au, c9, c9)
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
	gy = Fn5901(m, G)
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
	gC = *(*int32)(unsafe.Add(a, _consts[17]))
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
	gF = Fn7939(m, 16804276, 12)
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
	*(*int32)(unsafe.Add(a, _consts[17])) = bF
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
	g3 = Fn8478(m, z)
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
	g7 = Fn8508(m, bM, bI)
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
	hs = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(S)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(S)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(S)+16))
	dr = hr
	ds = hs
	dt = ht
	bO = hv
	ay = hu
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
	hF = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	hG = Fn4579(m, 24)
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
	hJ = Fn4463(m, T, 8199, 24)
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
	dx = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = dx
	aD = dx
	goto cq
cr:
	m.StepsLeft = b - 1
	hO = Fn4462(m, aD, aC, 7, 24)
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
	hS = Fn4537(m, 0, 4)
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
	aG = 16804276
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
	io = Fn7940(m, aG)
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
	Fn8498(m, aF)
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
	it = Fn8501(m, aF, aJ, aH)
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
	W = 16804276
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
	iY = Fn9840(m, W)
	a = m.M
	b = m.StepsLeft
	iZ = *(*int32)(unsafe.Add(a, _consts[19]))
	b3 = iZ
	b4 = iY
	goto cT
cU:
	m.StepsLeft = b - 1
	i1 = Fn7960(m, W, b4, b3)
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
	i5 = Fn8485(m, aL, aM, 2)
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
	jj = *(*int32)(unsafe.Add(a, _consts[20]))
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
	jB = Fn6086(m, aP, b8, b9, dQ)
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
	aR = 16803093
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
	j5 = Fn7940(m, aR)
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
	Fn8498(m, aQ)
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
	ka = Fn8501(m, aQ, aU, aS)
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
	ku = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kv = *(*int32)(unsafe.Add(a, uint32(X)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(X)+12))
	kx = *(*int32)(unsafe.Add(a, uint32(X)+16))
	dW = kt
	dX = ku
	dY = kv
	cg = kx
	aV = kw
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
	kH = *(*int32)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	kI = Fn4579(m, 24)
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
	kL = Fn4463(m, Y, 8199, 24)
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
	d2 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = d2
	a0 = d2
	goto du
dv:
	m.StepsLeft = b - 1
	kQ = Fn4462(m, a0, aZ, 7, 24)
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
	kU = Fn4537(m, 0, 4)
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
	a3 = 16810429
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
	lp = Fn7940(m, a3)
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
	Fn8498(m, a2)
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
	lu = Fn8501(m, a2, a6, a4)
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
	l7 = Fn6094(m, C, 5, 16860765, 3377)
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
	mc = Fn7614(m, a9, af)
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
	Fn3993(m, bb, 16868051, 0)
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
	Fn3993(m, cv, 16831979, 0)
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
	cD = 1057
	bf = 1058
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
	mV = Fn1894(m, ag, cy, cz, cA, cB, cC, cD, bf, bh, bh, bh)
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
	m0 = Fn1724(m, ag, bi)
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
	Fn1556(m, K, ah)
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
	ni = Fn3077(m, q, t)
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
	Fn4467(m, c, q)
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
	bp = 16839278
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
	nF = Fn7547(m, bp)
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
	nI = Fn8435(m, bq)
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
	Fn3993(m, br, 16873695, 0)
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
	Fn3993(m, cI, 16946846, B)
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
func Fn1703(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aT, aU, aV, aW, aX, i, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, d, B, al, am, an, ao, ap, aq, ar, as, a8, a9, ba, bb, bc int32
	var bd, be, l, bf, bg, C, at, au, c, T, av, v, aw, D, ax, ay int32
	var bh, az, w, aA, U, h, V, n, E, F, bi, bj, bk, G, aB, aC int32
	var bl, H, aD, bm, x, bn, aE, aF, bo, aG, bp, aH, W, bq, br, bs int32
	var bt, bu, I, e, t, bv, aI, bw, bx, X, by, y, bz, bA, J, bB int32
	var aJ, bC, bD, Y, bE, aK, bF, aL, Z, K, aa, L, bG, bH, bI, z int32
	var aM, ab, bJ, bK, aN, aO, N, O, bL, bM, bN, bO, bP, bQ, P, Q int32
	var bR, bS, bT, A, bU, u, bV, R, bW, bX, bY, ac, bZ, aP, b0, ad int32
	var S, ae, b1, b2, b3, af, ag, b4, aQ, aR, b5, b6, ah, ai, aj, ak int32
	var b7, b8, f, g, b9, aS, ca, o, p, q, r, s, cb, cc, cd, ce int32
	var cf, cg, j, ch, ci, cj int32
	k = 0
	aT = m.G1
	if aT == 2 {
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
	a8 = m.G1
	if a8 == 2 {
		goto g
	}
	l = k
h:
	bf = m.G1
	if bf == 0 {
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
	bh = m.G1
	if bh == 0 {
		goto l
	}
	h = av
	V = v
	n = aw
	E = ax
	F = ay
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	I = V
	e = n
	t = D
o:
	bv = m.G1
	aI = 0
	if base.B2i32(bv == aI)|base.B2i32(l == aI) != 0 {
		goto p
	}
	X = I
q:
	by = m.G1
	if by != 0 {
		goto r
	}
	y = base.B2i32(X == 0)
s:
	bz = m.G1
	if bz == 0 {
		goto t
	}
	J = h
u:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
w:
	bD = m.G1
	if bD == 0 {
		goto x
	}
	K = J
	aa = y
	L = t
y:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
A:
	bI = m.G1
	if bI == 0 {
		goto B
	}
	z = K
	aM = aa
	ab = L
C:
	bJ = m.G1
	if bJ == 0 {
		goto D
	}
	N = aM
	O = ab
E:
	bL = m.G1
	if bL == 0 {
		goto F
	}
G:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(l == 3) != 0 {
		goto H
	}
I:
	bO = m.G1
	if bO == 0 {
		goto J
	}
K:
	bP = m.G1
	if bP == 0 {
		goto L
	}
	P = N
	Q = O
M:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(l == 4) != 0 {
		goto N
	}
	A = P
O:
	bU = m.G1
	if bU != 0 {
		goto P
	}
	u = base.B2i32(4294963200 < uint32(A-4096))
Q:
	bV = m.G1
	if bV == 0 {
		goto R
	}
	R = z
S:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(l == 5) != 0 {
		goto T
	}
U:
	bY = m.G1
	if bY == 0 {
		goto V
	}
	S = R
	ae = A
W:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(l == 6) != 0 {
		goto X
	}
Y:
	b3 = m.G1
	if b3 == 0 {
		goto Z
	}
	af = S
	ag = ae
aa:
	b4 = m.G1
	if b4 == 0 {
		goto ab
	}
	ai = af
	aj = e
	ak = u
ac:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(l == 7) != 0 {
		goto ad
	}
ae:
	f = aj
	g = ak
a:
	b9 = m.G1
	if b9 == 0 {
		goto af
	}
ag:
	ca = m.G1
	if ca == 0 {
		goto ah
	}
ai:
	m.StepsLeft = b
	return
e:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 40
	aX = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = aY
	B = a7
	al = aZ
	am = a0
	an = a1
	ao = a2
	ap = a3
	aq = a4
	ar = a5
	as = a6
	goto f
b:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = s
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cg)))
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
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 40
	m.StepsLeft = b
	return
g:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	l = be
	goto h
i:
	bg = m.G0
	C = bg - 4368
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
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bj != 46 {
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
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = G - 1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = H
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(H+bl))))
	bm = base.B2i32(aD != 47)
	if aD != 47 {
		H = H - 1
		goto am
	}
	f = bm
	g = aC
	goto a
c:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = base.B2i32(h+x+2 < bn)
	if aE == 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = x + 1
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bo = 47
	*(*uint8)(unsafe.Add(a, uint32(aF+x))) = uint8(bo)
	if h != 0 {
		goto ao
	}
	aH = aF
ap:
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W + h
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq != 0 {
		f = W
		g = aH
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bs = 0
	*(*uint8)(unsafe.Add(a, uint32(h+(W+br)))) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = *(*int32)(unsafe.Add(a, _consts[21]))
	I = c + 4224
	e = bt
	t = bu
	goto o
al:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = bk
	goto c
an:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	f = n
	g = aE
	goto a
ao:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	base.MemoryCopy(m, aG+bp, n, h)
	aH = aG
	goto ap
p:
	m.StepsLeft = b - 1
	bw = m.T0[t].(func(*base.Module, int32, int32) int32)(m, e, I)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		o = h
		p = I
		q = e
		r = t
		s = 0
		goto b
	}
	X = bw
	goto q
r:
	y = X
	goto s
t:
	if y != 0 {
		z = h
		aM = y
		ab = t
		goto C
	}
	bA = *(*int32)(unsafe.Add(a, _consts[22]))
	if bA == 44 {
		f = e
		g = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 48890
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 16879462
	J = c + 96
	goto u
v:
	m.StepsLeft = b - 1
	Fn1658(m, 14, 16913046, J)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bC = m.G1
	if bC == aJ {
		o = J
		p = y
		q = e
		r = t
		s = aJ
		goto b
	}
	goto w
x:
	Y = *(*int32)(unsafe.Add(a, _consts[22]))
	bE = *(*int32)(unsafe.Add(a, _consts[23]))
	if bE != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 18890564
aq:
	if uint32(Y) <= 76 {
		goto ar
	}
	aK = 0
as:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<1)+uint32(_consts[24]))))
	aL = bF + 18664880
	*(*int32)(unsafe.Add(a, uint32(c+80))) = aL
	if e != 0 {
		goto at
	}
	Z = 17013876
au:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 16798674
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 48890
	K = c - -64
	aa = Z
	L = aL
	goto y
ar:
	aK = Y
	goto as
at:
	Z = e
	goto au
z:
	m.StepsLeft = b - 1
	Fn1658(m, 14, 16819514, K)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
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
	bK = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	if bK&61440 != 40960 {
		f = e
		g = ab
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aO
	N = base.B2i32(aN < 201)
	O = aO
	goto E
F:
	if N != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 48896
	*(*int32)(unsafe.Add(a, uint32(c))) = 16879462
	goto G
H:
	m.StepsLeft = b - 1
	Fn1658(m, 14, 16913046, c)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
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
	bQ = *(*int32)(unsafe.Add(a, _consts[26]))
	P = c + 112
	Q = bQ
	goto M
N:
	m.StepsLeft = b - 1
	bS = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, e, P, 4096)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		o = z
		p = P
		q = e
		r = Q
		s = 4
		goto b
	}
	A = bS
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
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 48901
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 16879462
	R = c + 48
	goto S
T:
	m.StepsLeft = b - 1
	Fn1658(m, 14, 16913046, R)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		o = R
		p = A
		q = e
		r = u
		s = 5
		goto b
	}
	goto U
V:
	ac = *(*int32)(unsafe.Add(a, _consts[22]))
	bZ = *(*int32)(unsafe.Add(a, _consts[23]))
	if bZ != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 18890564
av:
	if uint32(ac) <= 76 {
		goto aw
	}
	aP = 0
ax:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[24]))))
	*(*int32)(unsafe.Add(a, uint32(T))) = b0 + 18664880
	if e != 0 {
		goto ay
	}
	ad = 17013876
az:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16852758
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 48901
	S = c + 16
	ae = ad
	goto W
aw:
	aP = ac
	goto ax
ay:
	ad = e
	goto az
X:
	m.StepsLeft = b - 1
	Fn1658(m, 14, 16819514, S)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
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
	aQ = 0
	aR = c + 112
	*(*uint8)(unsafe.Add(a, uint32(aR+ag))) = uint8(aQ)
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if b5 != 47 {
		goto aA
	}
	ah = aQ
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ah
	ai = c + 112
	aj = ah
	ak = aR
	goto ac
aA:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = b6 + (af ^ -1)
	goto aB
ad:
	m.StepsLeft = b - 1
	Fn1703(m, d, ai)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		o = ai
		p = ag
		q = aj
		r = ak
		s = 7
		goto b
	}
	goto ae
af:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aS != 0 {
		av = aS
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
func Fn1767(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, bu, bv, bw, bx, by, l, bz, bA, bB, bC, bD, bE, bF, b, av int32
	var aM, aw, A, v, aN, bG, bH, bI, bJ, bK, bL, bM, d, bN, bO, aO int32
	var bP, E, n, bQ, bR, F, bS, aP, aQ, aR, bT, ax, ay, bU, bV, G int32
	var az, bW, aS, bX, bY, H, I, bZ, aT, b0, b1, r, b2, aU, aV, aA int32
	var aB, b3, b4, aW, aX, b5, b6, b7, J, B, b8, b9, aY, ca, K, cb int32
	var aZ, cc, L, w, cd, ce, N, cf, cg, ch, O, ci, a0, cj, aC, a1 int32
	var ck, P, Q, cl, cm, cn, x, co, a2, R, aD, cp, aE, o, cq, a3 int32
	var a4, a5, cr, cs, S, y, p, ct, cu, cv, T, cw, cx, a6, cy, cz int32
	var U, V, cA, a7, cB, cC, a8, s, a9, cD, ba, bb, aF, C, cE, W int32
	var cF, bc, cG, X, cH, bd, cI, cJ, Y, Z, aa, cK, cL, cM, ab, cN int32
	var be, ac, ad, ae, cO, bf, cP, cQ, af, ag, ah, cR, cS, cT, ai, cU int32
	var bg, bh, aj, ak, al, cV, am, cW, bi, aG, aH, bj, cX, cY, an, ao int32
	var ap, cZ, c0, c1, aq, c2, bk, D, aI, aJ, c3, c4, c5, c6, ar, c7 int32
	var bl, as, c8, aK, bm, at, c9, da, bn, db, dc, bo, e, dd, f, g int32
	var h, i, j, de, df, dg, dh, di, dj, q, dk, dl, dm int32
	var dn, z, do, bp, bq, br, dp, bs, t, bt, dq, au, aL, dr, k int64
	u = 0
	bu = m.G1
	if bu == 2 {
		goto j
	}
	b = l0
	av = l1
	aM = u
	aw = u
	A = u
	v = u
	aN = u
	z = 0
k:
	bG = m.G1
	if bG == 2 {
		goto l
	}
	d = u
m:
	bN = m.G1
	if bN == 0 {
		goto n
	}
	E = aM
	n = aN
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	F = E
q:
	bS = m.G1
	if F != 0 {
		goto r
	}
	aP = 1
s:
	if aP == 0 {
		L = F
		w = aw
		goto c
	}
	aQ = F
	aR = aw
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bT = m.G1
	if bT == 0 {
		goto u
	}
	G = aQ
	az = aR
v:
	bW = m.G1
	if bW == 0 {
		goto w
	}
	H = G
	I = az
x:
	bZ = m.G1
	aT = 0
	if base.B2i32(bZ == aT)|base.B2i32(d == aT) != 0 {
		goto y
	}
	r = H
z:
	b2 = m.G1
	if b2 == 0 {
		goto A
	}
	aV = I
B:
	aA = r
	aB = aV
C:
	b3 = m.G1
	if b3 == 0 {
		goto D
	}
	aW = aA
	aX = aB
E:
	b5 = m.G1
	if b5 == 0 {
		goto F
	}
	J = aW
	B = aX
G:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(d == 1) != 0 {
		goto H
	}
	K = J
I:
	cb = m.G1
	if K != 0 {
		goto J
	}
	aZ = 1
K:
	if aZ == 0 {
		aQ = K
		aR = B
		goto t
	}
	cc = m.G1
	if cc == 0 {
		goto L
	}
	L = K
	w = B
c:
	cd = m.G1
	if cd == 0 {
		goto M
	}
	N = L
N:
	cf = m.G1
	if cf == 0 {
		goto O
	}
	O = N
P:
	ci = m.G1
	if ci == 0 {
		goto Q
	}
	P = O
	Q = w
R:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(d == 2) != 0 {
		goto S
	}
	x = Q
T:
	co = m.G1
	if co == 0 {
		goto U
	}
	R = P
	aD = x
f:
	cp = m.G1
	if cp == 0 {
		goto V
	}
	aE = R
	o = aD
g:
	cq = m.G1
	if cq == 0 {
		goto W
	}
	S = aE
	y = A
	p = v
	t = z
X:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(d == 3) != 0 {
		goto Y
	}
	T = S
Z:
	cw = m.G1
	if cw == 0 {
		goto aa
	}
	U = T
	V = y
ab:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(d == 4) != 0 {
		goto ac
	}
	a8 = U
ad:
	s = a8
	a9 = V
ae:
	cD = m.G1
	if cD == 0 {
		goto af
	}
	bb = a9
ag:
	aF = s
	C = bb
h:
	cE = m.G1
	if cE != 0 {
		goto ah
	}
	W = o & 1024
ai:
	cF = m.G1
	if cF == 0 {
		goto aj
	}
	Y = W
	Z = C
	aa = p
ak:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(d == 5) != 0 {
		goto al
	}
	ab = Y
am:
	cN = m.G1
	if ab != 0 {
		goto an
	}
	be = 1
ao:
	if be == 0 {
		e = ab
		goto b
	}
	ac = ab
	ad = Z
	ae = aa
d:
	cO = m.G1
	if cO == 0 {
		goto ap
	}
	af = ac
	ag = ad
	ah = ae
	au = t
aq:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(d == 6) != 0 {
		goto ar
	}
	ai = af
as:
	cU = m.G1
	if cU != 0 {
		goto at
	}
	if ai != 0 {
		e = ai
		goto b
	}
	bg = 0
au:
	bh = ai
	aj = o
	ak = ah
	aL = au
	al = bg
av:
	cV = m.G1
	if cV != 0 {
		goto aw
	}
	am = aj & 1024
ax:
	cW = m.G1
	if cW == 0 {
		goto ay
	}
	an = am
	ao = aj
	ap = ak
az:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(d == 7) != 0 {
		goto aA
	}
	aq = an
aB:
	c2 = m.G1
	if aq != 0 {
		goto aC
	}
	bk = 1
aD:
	if bk == 0 {
		e = aq
		goto b
	}
	D = aq
	aI = ao
	aJ = ap
i:
	c3 = m.G1
	if c3 == 0 {
		goto aE
	}
aF:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(d == 8) != 0 {
		goto aG
	}
	ar = D
aH:
	c7 = m.G1
	if ar != 0 {
		goto aI
	}
	bl = 1
aJ:
	if bl == 0 {
		e = ar
		goto b
	}
	as = ar
e:
	c8 = m.G1
	if c8 == 0 {
		goto aK
	}
	bo = as
aL:
	e = bo
b:
	dd = m.G1
	if dd == 0 {
		goto aM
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
	l = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	bA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+20))
	dn = *(*int64)(unsafe.Add(a, uint32(l)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+32))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b = bz
	av = bF
	aM = bA
	aw = bB
	A = bC
	v = bD
	aN = bE
	z = dn
	goto k
a:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = j
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = i
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = n
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 36
	m.StepsLeft = c
	return 0
l:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	d = bM
	goto m
n:
	bO = m.G0
	aO = bO - 32
	m.G0 = aO
	bP = *(*int32)(unsafe.Add(a, uint32(b)+44))
	E = bP
	n = aO
	goto o
p:
	if E != 0 {
		e = E
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(b)+232))
	F = bR
	goto q
r:
	aP = bS
	goto s
u:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	ay = base.B2i32(uint32(ax) < 4)
	if ay == 0 {
		goto aN
	}
aO:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	G = bV
	az = ay
	goto v
aN:
	bU = base.B2i32(ax != 5)
	if ax != 5 {
		L = bU
		w = ay
		goto c
	}
	goto aO
w:
	if G != 0 {
		aA = G
		aB = az
		goto C
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bX = *(*int32)(unsafe.Add(a, uint32(aS)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+28))
	H = aS
	I = bY
	goto x
y:
	m.StepsLeft = c - 1
	b0 = m.T0[I].(func(*base.Module, int32, int32) int32)(m, H, 4)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		f = H
		g = I
		h = A
		i = v
		k = z
		j = 0
		goto a
	}
	r = b0
	goto z
A:
	aU = base.B2i32(r == 5)
	if r == 5 {
		aW = r
		aX = aU
		goto E
	}
	if r != 0 {
		e = r
		goto b
	}
	aV = aU
	goto B
D:
	b4 = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(b4)
	L = aA
	w = aB
	goto c
F:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	J = b7
	B = b6
	goto G
H:
	m.StepsLeft = c - 1
	b9 = m.T0[B].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	c = m.StepsLeft
	aY = 1
	ca = m.G1
	if ca == aY {
		f = J
		g = B
		h = A
		i = v
		k = z
		j = aY
		goto a
	}
	K = b9
	goto I
J:
	aZ = cb
	goto K
L:
	e = 5
	goto b
M:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	N = ce
	goto N
O:
	if N != 0 {
		as = N
		goto e
	}
	cg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	O = base.B2i32(ch == 0)
	goto P
Q:
	if O != 0 {
		R = O
		aD = w
		goto f
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	cj = base.B2i32(a0 == 4)
	if a0 == 4 {
		R = cj
		aD = w
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if a1 != 0 {
		ck = *(*int32)(unsafe.Add(a, uint32(a1)+48))
		P = aC
		Q = ck
		goto R
	}
	aE = aC
	o = 0
	goto g
S:
	m.StepsLeft = c - 1
	cm = m.T0[Q].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	c = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		f = P
		g = Q
		h = A
		i = v
		k = z
		j = 2
		goto a
	}
	x = cm
	goto T
U:
	a2 = base.B2i32(x&512 == 0)
	if x&512 == 0 {
		aE = a2
		o = x
		goto g
	}
	bh = a2
	aj = x
	ak = v
	aL = z
	al = 1
	goto av
V:
	do = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = do
	as = R
	goto e
W:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = -2926318169871755815
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	a4 = 16711935
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = base.I32_rotr(a3&a4, int32(8)) | base.I32_rotr(a3, int32(24))&a4
	bp = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if bp == 0 {
		goto aP
	}
	bq = 1
	br = int64(*(*uint32)(unsafe.Add(a, uint32(b)+156)))
	dp = base.I64_div_s(bp-bq, br)
	bs = br * (dp + bq)
aQ:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cr = *(*int32)(unsafe.Add(a, uint32(a5)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	S = a5
	y = n + 24
	p = cs
	t = bs
	goto X
aP:
	bs = 0
	goto aQ
Y:
	m.StepsLeft = c - 1
	cu = m.T0[p].(func(*base.Module, int32, int32, int32, int64) int32)(m, S, y, 8, t)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		f = S
		g = o
		h = y
		i = p
		k = t
		j = 3
		goto a
	}
	T = cu
	goto Z
aa:
	if T != 0 {
		s = T
		a9 = y
		goto ae
	}
	bt = *(*int64)(unsafe.Add(a, uint32(n)+24))
	cx = base.B2i32(bt != -2926318169871755815)
	if bt != -2926318169871755815 {
		aF = cx
		C = y
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cy = *(*int32)(unsafe.Add(a, uint32(a6)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	U = a6
	V = cz
	goto ab
ac:
	a7 = 1
	m.StepsLeft = c - 1
	cB = m.T0[V].(func(*base.Module, int32, int32, int32, int64) int32)(m, U, 17929036, a7, t)
	a = m.M
	c = m.StepsLeft
	cC = m.G1
	if cC == a7 {
		f = U
		g = o
		h = V
		i = p
		k = t
		j = 4
		goto a
	}
	a8 = cB
	goto ad
af:
	ba = base.B2i32(s == 522)
	if s == 522 {
		aF = s
		C = ba
		goto h
	}
	if s != 0 {
		e = s
		goto b
	}
	bb = ba
	goto ag
ah:
	W = aF
	goto ai
aj:
	if W != 0 {
		ac = W
		ad = C
		ae = p
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	cG = base.B2i32(bc == 0)
	if bc == 0 {
		ac = cG
		ad = C
		ae = p
		goto d
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	cH = base.B2i32(X == 0)
	if X == 0 {
		ac = X
		ad = cH
		ae = p
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cI = *(*int32)(unsafe.Add(a, uint32(bd)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+20))
	Y = X
	Z = bd
	aa = cJ
	goto ak
al:
	m.StepsLeft = c - 1
	cL = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, Z, Y)
	a = m.M
	c = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		f = Y
		g = o
		h = Z
		i = aa
		k = t
		j = 5
		goto a
	}
	ab = cL
	goto am
an:
	be = cN
	goto ao
ap:
	dq = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cP = *(*int32)(unsafe.Add(a, uint32(bf)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	af = bf
	ag = n + 8
	ah = cQ
	au = dq
	goto aq
ar:
	m.StepsLeft = c - 1
	cS = m.T0[ah].(func(*base.Module, int32, int32, int32, int64) int32)(m, af, ag, 12, au)
	a = m.M
	c = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		f = af
		g = o
		h = ag
		i = ah
		k = au
		j = 6
		goto a
	}
	ai = cS
	goto as
at:
	bg = ag
	goto au
aw:
	am = bh
	goto ax
ay:
	if am != 0 {
		D = am
		aI = aj
		aJ = ak
		goto i
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	if bi == 3 {
		goto aR
	}
	aG = 0
aS:
	aH = bi | aG
	if aH == 0 {
		D = aH
		aI = aG
		aJ = ak
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cX = *(*int32)(unsafe.Add(a, uint32(bj)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+20))
	an = aH
	ao = bj
	ap = cY
	goto az
aR:
	aG = 16
	goto aS
aA:
	m.StepsLeft = c - 1
	c0 = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, ao, an)
	a = m.M
	c = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		f = an
		g = ao
		h = al
		i = ap
		k = aL
		j = 7
		goto a
	}
	aq = c0
	goto aB
aC:
	bk = c2
	goto aD
aE:
	dr = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dr
	if al|base.B2i32(av == 0) != 0 {
		as = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto aF
aG:
	m.StepsLeft = c - 1
	c5 = Fn2002(m, b)
	a = m.M
	c = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		f = D
		g = aI
		h = al
		i = aJ
		k = aL
		j = 8
		goto a
	}
	ar = c5
	goto aH
aI:
	bl = c7
	goto aJ
aK:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+228))
	bm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bm != 0 {
		goto aT
	}
aU:
	db = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(db)
	dc = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = dc
	bo = 0
	goto aL
aT:
	at = bm
aV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c9 = int32(*(*uint16)(unsafe.Add(a, uint32(at)+28)))
	da = c9 & 65527
	*(*uint16)(unsafe.Add(a, uint32(at)+28)) = uint16(da)
	bn = *(*int32)(unsafe.Add(a, uint32(at)+40))
	if bn != 0 {
		at = bn
		goto aV
	}
	goto aU
aM:
	m.G0 = n + 32
	m.StepsLeft = c
	return e
}
func Fn1895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, ba, bb, bc, bd, be, f, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, d, j, J, v, K, w, c, D, L, N, O, P int32
	var Q, bs, bt, bu, bv, bw, bx, by, g, bz, aG, bA, aH, aI, bB, bC int32
	var an, bD, r, bE, bF, R, bG, bH, S, bI, bJ, aJ, bK, z, bL, bM int32
	var bN, E, bO, bP, bQ, t, bR, bS, T, bT, bU, bV, ao, bW, bX, bY int32
	var ap, bZ, b0, b1, F, b2, aK, U, b3, b4, V, b5, b6, b7, W, b8 int32
	var aL, G, A, b9, ca, X, cb, aM, cc, cd, aq, ce, Y, aN, ar, Z int32
	var cf, cg, ch, aO, aa, ci, H, cj, aP, as, aQ, aR, x, y, ck, cl int32
	var cm, B, e, s, cn, co, cp, cq, C, cr, at, au, cs, ct, cu, cv int32
	var ab, cw, cx, ac, cy, cz, cA, av, cB, cC, cD, cE, cF, aS, aT, aU int32
	var aw, cG, cH, ad, cI, cJ, ae, af, ag, ah, I, cK, ax, cL, aV, ay int32
	var az, aA, ai, aj, cM, aB, cN, cO, cP, cQ, cR, aW, cS, cT, h, ak int32
	var cU, cV, cW, cX, cY, cZ, c0, aX, c1, c2, al, aY, c3, c4, aZ, am int32
	var c5, a0, c6, aC, aD, aE, c7, a1, c8, c9, a2, da, db, dc, dd, de int32
	var df, dg, dh, a3, di, dj, dk, aF, dl, a4, a5, dm, k, l, n, o int32
	var p, q, dn, do, dp, dq, dr, ds, i, dt, du, dv int32
	var a6, a7, a8, a9 int64
	_, _, _, _ = bX, b0, cC, cE
	u = 0
	ba = m.G1
	if ba == 2 {
		goto j
	}
	d = l0
	j = l1
	J = l2
	v = l3
	K = u
	w = u
	c = 1147
	D = u
	L = u
	N = u
	O = u
	P = 1169
	Q = 1
k:
	bs = m.G1
	if bs == 2 {
		goto l
	}
	g = u
m:
	bz = m.G1
	if c != 0 {
		goto n
	}
	aG = 1
o:
	if aG != 0 {
		goto p
	}
	r = D
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	R = K
s:
	bG = m.G1
	if bG == 0 {
		goto t
	}
	S = R
u:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	z = S
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	E = w
y:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	t = z
A:
	bR = m.G1
	if bR == 0 {
		goto B
	}
	T = E
C:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	ao = T
E:
	bW = m.G1
	if bW == 0 {
		goto F
	}
	aK = t
	U = ao
G:
	b3 = m.G1
	if b3 == 0 {
		goto H
	}
	V = aK
I:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
	W = V
K:
	b8 = m.G1
	if W != 0 {
		goto L
	}
	aL = 1
M:
	if aL == 0 {
		B = j
		e = W
		s = U
		goto c
	}
	G = W
	A = U
f:
	b9 = m.G1
	if b9 == 0 {
		goto N
	}
	X = j
O:
	cb = m.G1
	if cb == 0 {
		goto P
	}
	ar = X
	Z = G
Q:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	ch = m.G1
	if ch == 0 {
		goto T
	}
	aQ = ar
	aR = Z
U:
	x = aQ
	y = aR
b:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	cm = m.G1
	if cm == 0 {
		goto X
	}
	B = x
	e = y
	s = A
c:
	cn = m.G1
	if cn == 0 {
		goto Y
	}
Z:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 7) != 0 {
		goto aa
	}
	C = r
ab:
	cr = m.G1
	if cr == 0 {
		goto ac
	}
	au = B
ad:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 8) != 0 {
		goto ae
	}
af:
	cu = m.G1
	if cu == 0 {
		goto ag
	}
	ab = au
ah:
	cw = m.G1
	if cw == 0 {
		goto ai
	}
	ac = ab
aj:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 9) != 0 {
		goto ak
	}
	av = c
al:
	cB = m.G1
	if cB == 0 {
		goto am
	}
	aT = ac
an:
	aU = aT
	aw = av
ao:
	cG = m.G1
	if cG == 0 {
		goto ap
	}
	ad = aU
aq:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 10) != 0 {
		goto ar
	}
as:
	ae = ad
	af = e
	ag = s
	ah = aw
	I = C
g:
	cK = m.G1
	if cK == 0 {
		goto at
	}
	aV = ah
au:
	ay = ae
	az = af
	aA = ag
	ai = aV
	aj = I
h:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 11) != 0 {
		goto av
	}
	a4 = ai
aw:
	a5 = a4
ax:
	dm = m.G1
	if dm == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 52
	be = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+48))
	br = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = bf
	j = br
	J = bg
	v = bi
	K = bp
	w = bq
	c = bo
	D = bn
	L = bm
	N = bl
	O = bk
	P = bj
	Q = bh
	goto k
a:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = q
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = n
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 52
	m.StepsLeft = b
	return 0
l:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	g = by
	goto m
n:
	aG = bz
	goto o
p:
	bA = m.G1
	aH = 0
	if base.B2i32(bA == aH)|base.B2i32(g == aH) != 0 {
		goto az
	}
	an = D
aA:
	bD = m.G1
	if bD == 0 {
		ae = j
		af = K
		ag = w
		ah = c
		I = an
		goto g
	}
	r = an
	goto q
az:
	aI = 0
	m.StepsLeft = b - 1
	bB = Fn1894(m, d, j, J, Q, v, P, O, N, L, D, aI)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		k = j
		l = K
		n = w
		o = c
		p = D
		q = aI
		goto a
	}
	an = bB
	goto aA
r:
	bF = *(*int32)(unsafe.Add(a, _consts[27]))
	R = base.B2i32(bF == 0)
	goto s
t:
	if R != 0 {
		aK = R
		U = w
		goto G
	}
	bH = *(*int32)(unsafe.Add(a, _consts[28]))
	S = bH
	goto u
v:
	m.StepsLeft = b - 1
	bJ = m.T0[S].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bK = m.G1
	if bK == aJ {
		k = j
		l = S
		n = w
		o = c
		p = r
		q = aJ
		goto a
	}
	z = bJ
	goto w
x:
	bM = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(bM) <= 11 {
		goto aB
	}
aC:
	a6 = *(*int64)(unsafe.Add(a, _consts[30]))
	if a6 <= 0 {
		goto d
	}
	a7 = base.I64_extend_i32_s(z)
	a8 = int64(*(*uint32)(unsafe.Add(a, _consts[31])))
	if a6-a7 <= a8 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
d:
	bN = *(*int32)(unsafe.Add(a, _consts[33]))
	E = bN
	goto y
aB:
	*(*int32)(unsafe.Add(a, _consts[29])) = 12
	goto aC
aD:
	*(*int32)(unsafe.Add(a, _consts[32])) = 1
	a9 = *(*int64)(unsafe.Add(a, _consts[34]))
	if a9 == 0 {
		goto d
	}
	if a8 < a9-a7 {
		goto d
	}
	G = z
	A = w
	goto f
z:
	m.StepsLeft = b - 1
	bP = m.T0[E].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		k = j
		l = z
		n = E
		o = c
		p = r
		q = 2
		goto a
	}
	t = bP
	goto A
B:
	if t == 0 {
		G = t
		A = E
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, _consts[35]))
	T = bS
	goto C
D:
	m.StepsLeft = b - 1
	bU = m.T0[T].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		k = j
		l = t
		n = T
		o = c
		p = r
		q = 3
		goto a
	}
	ao = bU
	goto E
F:
	bX = 18699368
	bY = *(*int32)(unsafe.Add(a, _consts[31]))
	ap = bY + ao
	*(*int32)(unsafe.Add(a, _consts[31])) = ap
	bZ = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(bZ) < uint32(ap) {
		goto aE
	}
aF:
	b0 = 18699404
	b1 = *(*int32)(unsafe.Add(a, _consts[37]))
	F = b1 + 1
	*(*int32)(unsafe.Add(a, _consts[37])) = F
	b2 = *(*int32)(unsafe.Add(a, _consts[38]))
	if uint32(F) <= uint32(b2) {
		B = j
		e = t
		s = F
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = F
	B = j
	e = t
	s = F
	goto c
aE:
	*(*int32)(unsafe.Add(a, _consts[36])) = ap
	goto aF
H:
	b4 = *(*int32)(unsafe.Add(a, _consts[33]))
	V = b4
	goto I
J:
	m.StepsLeft = b - 1
	b6 = m.T0[V].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		k = j
		l = V
		n = U
		o = c
		p = r
		q = 4
		goto a
	}
	W = b6
	goto K
L:
	aL = b8
	goto M
N:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	X = ca
	goto O
P:
	if X != 0 {
		x = X
		y = G
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if aM != 0 {
		x = aM
		y = G
		goto b
	}
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(cc)
	cd = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < cd {
		goto aG
	}
aH:
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(aq)
	ce = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = ce + 1
	Y = *(*int32)(unsafe.Add(a, uint32(d)+288))
	aN = base.B2i32(Y == aq)
	if Y == aq {
		x = aN
		y = Y
		goto b
	}
	ar = aN
	Z = Y
	goto Q
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto aH
R:
	m.StepsLeft = b - 1
	Fn1725(m, Z, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		k = ar
		l = Z
		n = A
		o = c
		p = r
		q = 5
		goto a
	}
	goto S
T:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = 7
	aa = *(*int32)(unsafe.Add(a, uint32(aO)+164))
	ci = base.B2i32(aa == 0)
	if aa == 0 {
		x = ci
		y = aa
		goto b
	}
	H = aa
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 7
	cj = *(*int32)(unsafe.Add(a, uint32(H)+40))
	aP = cj + 1
	*(*int32)(unsafe.Add(a, uint32(H)+40)) = aP
	as = *(*int32)(unsafe.Add(a, uint32(H)+164))
	if as != 0 {
		H = as
		goto aI
	}
	aQ = aP
	aR = as
	goto U
V:
	m.StepsLeft = b - 1
	m.T0[c].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		k = x
		l = y
		n = A
		o = c
		p = r
		q = 6
		goto a
	}
	goto W
X:
	ay = x
	az = y
	aA = A
	ai = c
	aj = 1
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto Z
aa:
	m.StepsLeft = b - 1
	cp = Fn1894(m, d, B, J, Q, v, P, O, N, L, r, e)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		k = B
		l = e
		n = s
		o = c
		p = r
		q = 7
		goto a
	}
	C = cp
	goto ab
ac:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at != 0 {
		ae = at
		af = e
		ag = s
		ah = c
		I = C
		goto g
	}
	au = at
	goto ad
ae:
	m.StepsLeft = b - 1
	m.T0[c].(func(*base.Module, int32))(m, v)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		k = au
		l = e
		n = s
		o = c
		p = C
		q = 8
		goto a
	}
	goto af
ag:
	cv = *(*int32)(unsafe.Add(a, _consts[27]))
	ab = base.B2i32(cv == 0)
	goto ah
ai:
	if ab != 0 {
		aU = ab
		aw = c
		goto ao
	}
	cx = *(*int32)(unsafe.Add(a, _consts[35]))
	ac = cx
	goto aj
ak:
	m.StepsLeft = b - 1
	cz = m.T0[ac].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		k = ac
		l = e
		n = s
		o = c
		p = C
		q = 9
		goto a
	}
	av = cz
	goto al
am:
	cC = 18699368
	cD = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = cD - av
	cE = 18699404
	cF = *(*int32)(unsafe.Add(a, _consts[37]))
	aS = cF - 1
	*(*int32)(unsafe.Add(a, _consts[37])) = aS
	aT = aS
	goto an
ap:
	cH = *(*int32)(unsafe.Add(a, _consts[39]))
	ad = cH
	goto aq
ar:
	m.StepsLeft = b - 1
	m.T0[ad].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		k = ad
		l = e
		n = s
		o = aw
		p = C
		q = 10
		goto a
	}
	goto as
at:
	if I != 0 {
		ay = ae
		az = af
		aA = ag
		ai = ah
		aj = I
		goto h
	}
	ax = 0
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if cL == ax {
		a5 = ax
		goto ax
	}
	aV = ax
	goto au
av:
	aB = 0
	cN = m.G1
	if cN == 2 {
		goto aJ
	}
	h = d
	ak = aj
aK:
	cU = m.G1
	if cU == 2 {
		goto aL
	}
	aX = aB
aM:
	c1 = m.G1
	if c1 == 0 {
		goto aN
	}
	al = aB
	aY = aB
aO:
	c3 = m.G1
	if c3 == 0 {
		goto aP
	}
	aE = ak
aQ:
	c7 = m.G1
	a1 = 0
	if base.B2i32(c7 == a1)|base.B2i32(aX == a1) != 0 {
		goto aR
	}
aS:
	c9 = m.G1
	if c9 == 0 {
		goto aT
	}
	a2 = aE
aU:
	da = m.G1
	if da == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dl = m.G1
	if dl == 1 {
		k = ay
		l = az
		n = aA
		o = ai
		p = aj
		q = 11
		goto a
	}
	a4 = aF
	goto aw
aJ:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(aW)))
	cT = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	h = cS
	ak = cT
	goto aK
aW:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = h
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = aE
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	aF = 0
	goto e
aL:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aX = c0
	goto aM
aN:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+83)))
	al = c2
	aY = base.B2i32(ak == 3082)
	goto aO
aP:
	if aY|al&255 == 0 {
		a2 = ak
		goto aU
	}
	c4 = base.B2i32(al&255 == 0)
	if al&255 == 0 {
		aD = c4
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+220))
	if aZ != 0 {
		aD = aZ
		goto i
	}
	am = 0
	*(*int32)(unsafe.Add(a, uint32(h)+320)) = am
	*(*uint8)(unsafe.Add(a, uint32(h)+83)) = uint8(am)
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+328))
	a0 = c5 - 1
	*(*int32)(unsafe.Add(a, uint32(h)+328)) = a0
	if a0 == am {
		goto aX
	}
	aC = am
aY:
	*(*uint16)(unsafe.Add(a, uint32(h)+332)) = uint16(aC)
	aD = aC
i:
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = 7
	aE = aD
	goto aQ
aX:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(h)+334)))
	aC = c6
	goto aY
aR:
	m.StepsLeft = b - 1
	Fn1732(m, h, 7)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aW
	}
	goto aS
aT:
	aF = 7
	goto e
aV:
	db = *(*int32)(unsafe.Add(a, uint32(h)+72))
	aF = a2 & db
	goto e
ay:
	m.StepsLeft = b
	return a5
}
func Fn1918(m *base.Module, l0 int32, l1 int32) int32 {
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
	cd = Fn1917(m, D)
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
	cn = *(*int32)(unsafe.Add(a, _consts[27]))
	ag = base.B2i32(cn == 0)
	goto y
z:
	if ag != 0 {
		bs = ag
		aj = K
		ax = v
		goto M
	}
	cp = *(*int32)(unsafe.Add(a, _consts[28]))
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
	cu = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(cu) <= 499 {
		goto aJ
	}
aK:
	bI = *(*int64)(unsafe.Add(a, _consts[30]))
	if bI <= 0 {
		goto c
	}
	bJ = base.I64_extend_i32_s(L)
	bK = int64(*(*uint32)(unsafe.Add(a, _consts[31])))
	if bI-bJ <= bK {
		goto aL
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
c:
	cv = *(*int32)(unsafe.Add(a, _consts[33]))
	N = cv
	goto E
aJ:
	*(*int32)(unsafe.Add(a, _consts[29])) = 500
	goto aK
aL:
	*(*int32)(unsafe.Add(a, _consts[32])) = 1
	bL = *(*int64)(unsafe.Add(a, _consts[34]))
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
		cA = *(*int32)(unsafe.Add(a, _consts[35]))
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
	cF = 18699368
	cG = *(*int32)(unsafe.Add(a, _consts[31]))
	aw = cG + av
	*(*int32)(unsafe.Add(a, _consts[31])) = aw
	cH = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(cH) < uint32(aw) {
		goto aM
	}
aN:
	cI = 18699404
	cJ = *(*int32)(unsafe.Add(a, _consts[37]))
	w = cJ + 1
	*(*int32)(unsafe.Add(a, _consts[37])) = w
	bq = *(*int32)(unsafe.Add(a, _consts[38]))
	br = base.B2i32(uint32(w) <= uint32(bq))
	if uint32(w) <= uint32(bq) {
		al = w
		am = br
		d = q
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = w
	al = w
	am = br
	d = q
	goto b
aM:
	*(*int32)(unsafe.Add(a, _consts[36])) = aw
	goto aN
N:
	cL = *(*int32)(unsafe.Add(a, _consts[33]))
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
	cT = Fn1918(m, c, g)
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
	cY = Fn1918(m, c, R)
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
	c3 = *(*int32)(unsafe.Add(a, _consts[27]))
	ao = base.B2i32(c3 == 0)
	goto ag
ah:
	if ao != 0 {
		bH = ao
		goto an
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[35]))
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
	da = 18699368
	db = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = db - aH
	dc = 18699404
	dd = *(*int32)(unsafe.Add(a, _consts[37]))
	bF = dd - 1
	*(*int32)(unsafe.Add(a, _consts[37])) = bF
	bG = bF
	goto am
ao:
	df = *(*int32)(unsafe.Add(a, _consts[39]))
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
func Fn2139(m *base.Module, l0 int32, l1 int32) int32 {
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
	bs = *(*int64)(unsafe.Add(a, uint32(e)))
	F = *(*int32)(unsafe.Add(a, uint32(e)+44))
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
	bc = Fn2140(m, e, ad, r)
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
func Fn2144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	ak = ai
	E = 0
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
	r = ak
	af = E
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
	s = r
	C = B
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
	ak = br
	E = cU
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
		s = ak
		C = E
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
		s = x
		C = E
		goto d
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aR = base.B2i32(ao == 92)
	if aR == 0 {
		goto av
	}
aw:
	aS = *(*int32)(unsafe.Add(a, _consts[40]))
	if aS <= 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[41]))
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
		s = x
		C = E
		goto d
	}
	goto aw
j:
	aY = x + 59
	au = aY
	S = 7
	r = x
	af = base.I64_extend_i32_u(aY)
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
	bM = Fn1669(m, af)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		j = au
		k = d
		l = S
		n = r
		q = af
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
	cV = int64(*(*int32)(unsafe.Add(a, _consts[40])))
	bP = *(*int32)(unsafe.Add(a, _consts[41]))
	T = bP
	B = cV<<2 + 4
	goto v
w:
	m.StepsLeft = b - 1
	bR = Fn1672(m, T, B)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	bS = m.G1
	if bS == a0 {
		j = c
		k = d
		l = T
		n = r
		q = B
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
	bU = *(*int32)(unsafe.Add(a, _consts[27]))
	U = base.B2i32(bU == 0)
	goto z
A:
	if U != 0 {
		a3 = U
		aw = y
		goto G
	}
	bW = *(*int32)(unsafe.Add(a, _consts[35]))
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
		n = r
		q = B
		o = 2
		goto a
	}
	av = bY
	goto D
E:
	b1 = 18699368
	b2 = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = b2 - av
	b3 = 18699404
	b4 = *(*int32)(unsafe.Add(a, _consts[37]))
	a1 = b4 - 1
	*(*int32)(unsafe.Add(a, _consts[37])) = a1
	a2 = a1
	goto F
H:
	b6 = *(*int32)(unsafe.Add(a, _consts[39]))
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
		n = r
		q = B
		o = 3
		goto a
	}
	goto K
L:
	m.StepsLeft = b
	return 7
N:
	cb = 18699640
	a4 = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(a4<<2+X))) = c
	t = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, _consts[41])) = X
	a5 = 1
	*(*int32)(unsafe.Add(a, _consts[40])) = a4 + a5
	a6 = c + 56
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 3
	cW = *(*int64)(unsafe.Add(a, _consts[42]))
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
	cd = *(*int32)(unsafe.Add(a, _consts[27]))
	Z = base.B2i32(cd == 0)
	goto P
Q:
	if Z != 0 {
		a8 = Z
		a9 = z
		bg = C
		goto ad
	}
	cf = *(*int32)(unsafe.Add(a, _consts[28]))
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
		n = s
		q = C
		o = 4
		goto a
	}
	A = ch
	goto T
U:
	ck = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(ck) <= 55 {
		goto aC
	}
aD:
	aD = *(*int64)(unsafe.Add(a, _consts[30]))
	if aD <= 0 {
		ag = aD
		goto g
	}
	be = base.I64_extend_i32_s(A)
	F = int64(*(*uint32)(unsafe.Add(a, _consts[31])))
	if aD-be <= F {
		goto aE
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	ag = F
g:
	cl = *(*int32)(unsafe.Add(a, _consts[33]))
	ab = cl
	ah = ag
	goto V
aC:
	*(*int32)(unsafe.Add(a, _consts[29])) = 56
	goto aD
aE:
	*(*int32)(unsafe.Add(a, _consts[32])) = 1
	bf = *(*int64)(unsafe.Add(a, _consts[34]))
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
		n = s
		q = ah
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
	cq = *(*int32)(unsafe.Add(a, _consts[35]))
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
		n = s
		q = ah
		o = 6
		goto a
	}
	ay = cs
	goto ab
ac:
	cv = 18699368
	cw = *(*int32)(unsafe.Add(a, _consts[31]))
	az = cw + ay
	*(*int32)(unsafe.Add(a, _consts[31])) = az
	cx = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(cx) < uint32(az) {
		goto aF
	}
aG:
	cy = 18699404
	cz = *(*int32)(unsafe.Add(a, _consts[37]))
	aA = cz + 1
	*(*int32)(unsafe.Add(a, _consts[37])) = aA
	cA = *(*int32)(unsafe.Add(a, _consts[38]))
	if uint32(aA) <= uint32(cA) {
		e = i
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = aA
	e = i
	goto e
aF:
	*(*int32)(unsafe.Add(a, _consts[36])) = az
	goto aG
ae:
	cC = *(*int32)(unsafe.Add(a, _consts[33]))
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
		n = s
		q = bg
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
	cX = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cX
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aC
	if G != 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(v))) = 17928808
	m.StepsLeft = b
	return 0
aH:
	*(*int32)(unsafe.Add(a, uint32(G))) = aj | 128
	goto aI
}
func Fn2276(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bJ = Fn1845(m, c)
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
	Fn1725(m, c, 16873538, 0)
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
	bX = Fn2293(m, y, f)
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
	Fn1725(m, c, 16917779, T)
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
	b8 = Fn1742(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 1212
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1213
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
	Fn1725(m, c, 16970054, b)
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
	cn = Fn1844(m, ad, g)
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
	Fn2291(m, c, g, af)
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
	cE = Fn1858(m, d, 5, k, O, 0)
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
	Fn1664(m, aw, g)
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
func Fn2306(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	var O, a6, a7, a8, ax, cF, cG, a9, cH, A, P, Q, cI, ba, cJ, cK int32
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
	o = 18699784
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
	cA = Fn1858(m, c, 98, K, J, H)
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
	cG = int32(*(*int16)(unsafe.Add(a, uint32(N)+36)))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	cH = *(*int32)(unsafe.Add(a, uint32(e)+112))
	A = a9
	P = cG
	Q = base.B2i32(a9 < cH)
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
	cK = Fn1858(m, e, 96, O, P, 0)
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
	cY = Fn1669(m, Z)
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
	df = Fn2289(m, h, 97, i, U, 0, d, U)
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
	Fn1725(m, ao, 16779118, 0)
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
	Fn1862(m, aq, W, X)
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
	Fn1848(m, p, aT, X, W)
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
func Fn2327(m *base.Module, l0 int32, l1 int32) {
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
	a4 = 18699764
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
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[43]))))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[43]))))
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
	cr = Fn2292(m, c, Z, J, K, o)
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
	bj = 16826228
aA:
	ac = bj
	goto v
az:
	bj = 16826209
	goto aA
w:
	m.StepsLeft = b - 1
	cx = Fn2292(m, c, 9, ac, 0, o)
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
	cF = Fn1845(m, c)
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
	Fn2308(m, c, 16978067, D)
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
	cW = Fn1858(m, r, 101, h, bv, s)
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
	c5 = Fn1858(m, d, 158, h, bF, bF)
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
	Fn1848(m, d, aH, ag, 0)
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
func Fn2441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bv, bw, bx, by, bz, h, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var v, f, y, d, c, aO, aP, aq, aQ, bJ, bK, bL, bM, bN, bO, bP int32
	var g, bQ, bR, bS, W, w, i, bT, aR, X, Y, bU, aS, bV, H, bW int32
	var aT, aU, Z, aa, bX, aV, aW, bY, bZ, aX, b0, b1, aY, ar, b2, aZ int32
	var a0, ab, I, b3, b4, b5, as, b6, a1, ac, b7, b8, A, b9, ca, ad int32
	var cb, cc, cd, B, ce, cf, cg, ae, af, ch, ci, cj, t, ck, a2, cl int32
	var ag, at, cm, cn, co, au, cp, cq, cr, av, cs, ct, cu, C, a3, a4 int32
	var a5, aw, ax, cv, cw, ah, cx, cy, cz, a6, J, ay, a7, cA, a8, a9 int32
	var e, ai, aj, cB, cC, ba, cD, cE, az, cF, bb, bc, bd, aA, aB, aC int32
	var cG, cH, be, bf, aD, aE, bg, bh, bi, cI, D, ak, aF, al, cJ, cK int32
	var cL, x, cM, bj, aG, bk, aH, cN, cO, bl, aI, K, L, cP, bm, aJ int32
	var aK, am, cQ, bn, N, O, bo, bp, bq, P, Q, R, S, E, T, cR int32
	var cS, cT, j, k, l, n, o, p, q, cU, cV, cW, cX, cY, cZ, r int32
	var c0, c1, c2 int32
	var c3, u, aL, br, F, bs, an, z, aM, aN, ao, U, bt, bu, ap, V int64
	var s int64
	_, _ = cq, ct
	G = 0
	bv = m.G1
	if bv == 2 {
		goto h
	}
	v = l0
	f = l1
	y = l2
	d = l3
	c = l4
	aO = G
	aP = G
	aq = G
	aQ = G
	u = 0
i:
	bJ = m.G1
	if bJ == 2 {
		goto j
	}
	g = G
k:
	bQ = m.G1
	if bQ == 0 {
		goto l
	}
	W = aO
	w = aP
	i = aQ
m:
	bT = m.G1
	if bT == 0 {
		goto n
	}
	X = W
	Y = aq
o:
	bU = m.G1
	if bU == 0 {
		goto p
	}
	Z = X
	aa = Y
q:
	bX = m.G1
	aV = 0
	if base.B2i32(bX == aV)|base.B2i32(g == aV) != 0 {
		goto r
	}
s:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
u:
	b1 = m.G1
	if b1 == 0 {
		goto v
	}
	aY = Z
	ar = aa
w:
	b2 = m.G1
	if b2 == 0 {
		goto x
	}
	a0 = aY
y:
	ab = a0
	I = ar
e:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	as = ab
A:
	b6 = m.G1
	if b6 == 0 {
		J = as
		ay = w
		a7 = I
		aN = u
		goto B
	}
	a1 = as
	ac = I
C:
	b7 = m.G1
	if b7 == 0 {
		goto D
	}
	A = a1
E:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	ad = w
G:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
	B = ac
I:
	ce = m.G1
	if ce == 0 {
		goto J
	}
	ae = A
	af = ad
	z = u
K:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
	t = ae
M:
	ck = m.G1
	if ck == 0 {
		goto N
	}
	ag = af
	at = B
O:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
	au = ag
Q:
	cp = m.G1
	if cp == 0 {
		goto R
	}
	a5 = t
	aw = au
	ax = at
	aM = z
S:
	cv = m.G1
	if cv == 0 {
		goto T
	}
	ah = a5
U:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
	a6 = ah
W:
	J = a6
	ay = aw
	a7 = ax
	aN = aM
B:
	cA = m.G1
	if cA == 0 {
		goto X
	}
	a9 = a7
Y:
	e = J
	ai = ay
	aj = a9
	ao = aN
f:
	cB = m.G1
	if cB == 0 {
		goto Z
	}
aa:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(g == 7) != 0 {
		goto ab
	}
	az = ai
ac:
	cF = m.G1
	if cF == 0 {
		goto ad
	}
	D = f
	ak = d
	aF = az
	al = aj
	ap = ao
ae:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(g == 8) != 0 {
		goto af
	}
	x = c
ag:
	cM = m.G1
	if cM == 0 {
		goto ah
	}
	bo = D
	bp = ak
	bq = aF
ai:
	P = bo
	Q = bp
	R = x
	S = e
	E = bq
	T = al
	V = ap
b:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 9) != 0 {
		goto aj
	}
ak:
	cT = m.G1
	if cT == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 44
	bz = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+32))
	c3 = *(*int64)(unsafe.Add(a, uint32(h)+36))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	v = bA
	f = bI
	y = bB
	d = bC
	c = bD
	aO = bF
	aP = bE
	aq = bG
	aQ = bH
	u = c3
	goto i
a:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = q
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = v
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(r)+36)) = s
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 44
	m.StepsLeft = b
	return 0
j:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	g = bP
	goto k
l:
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	bS = *(*int32)(unsafe.Add(a, uint32(v)+40))
	W = bS
	w = 0
	i = bR
	goto m
n:
	if W != 0 {
		P = f
		Q = d
		R = c
		S = W
		E = w
		T = aq
		V = u
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)+276))
	X = base.B2i32(aR == 0)
	Y = aR
	goto o
p:
	if X != 0 {
		aY = X
		ar = Y
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	H = *(*int32)(unsafe.Add(a, uint32(bV)+28))
	bW = base.B2i32(aS == H)
	if aS == H {
		ab = bW
		I = H
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(y)+52))
	aU = base.B2i32(aT == 0)
	if aT == 0 {
		ab = aU
		I = H
		goto e
	}
	Z = aU
	aa = H
	goto q
r:
	aW = 0
	m.StepsLeft = b - 1
	Fn1725(m, v, 16805111, aW)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		j = f
		k = d
		l = c
		n = Z
		o = w
		p = aa
		s = u
		q = aW
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn2119(m, i, y)
	a = m.M
	b = m.StepsLeft
	aX = 1
	b0 = m.G1
	if b0 == aX {
		j = f
		k = d
		l = c
		n = Z
		o = w
		p = aa
		s = u
		q = aX
		goto a
	}
	goto u
v:
	m.StepsLeft = b
	return 0
x:
	aZ = base.B2i32(i == 0)
	if i == 0 {
		a1 = aZ
		ac = ar
		goto C
	}
	a0 = aZ
	goto y
z:
	m.StepsLeft = b - 1
	b4 = Fn1684(m, i, 44)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		j = f
		k = d
		l = c
		n = ab
		o = w
		p = I
		s = u
		q = 2
		goto a
	}
	as = b4
	goto A
D:
	b8 = *(*int32)(unsafe.Add(a, _consts[27]))
	A = base.B2i32(b8 == 0)
	goto E
F:
	if A != 0 {
		a5 = A
		aw = w
		ax = ac
		aM = u
		goto S
	}
	ca = *(*int32)(unsafe.Add(a, _consts[28]))
	ad = ca
	goto G
H:
	m.StepsLeft = b - 1
	cc = m.T0[ad].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		j = f
		k = d
		l = c
		n = A
		o = ad
		p = ac
		s = u
		q = 3
		goto a
	}
	B = cc
	goto I
J:
	cf = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(cf) <= 43 {
		goto am
	}
an:
	aL = *(*int64)(unsafe.Add(a, _consts[30]))
	if aL <= 0 {
		an = aL
		goto d
	}
	br = base.I64_extend_i32_s(B)
	F = int64(*(*uint32)(unsafe.Add(a, _consts[31])))
	if aL-br <= F {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	an = F
d:
	cg = *(*int32)(unsafe.Add(a, _consts[33]))
	ae = cg
	af = 0
	z = an
	goto K
am:
	*(*int32)(unsafe.Add(a, _consts[29])) = 44
	goto an
ao:
	*(*int32)(unsafe.Add(a, _consts[32])) = 1
	bs = *(*int64)(unsafe.Add(a, _consts[34]))
	if bs == 0 {
		an = F
		goto d
	}
	if F < bs-br {
		an = F
		goto d
	}
	P = f
	Q = d
	R = c
	S = A
	E = 0
	T = B
	V = F
	goto b
L:
	m.StepsLeft = b - 1
	ci = m.T0[ae].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		j = f
		k = d
		l = c
		n = ae
		o = af
		p = B
		s = z
		q = 4
		goto a
	}
	t = ci
	goto M
N:
	a2 = base.B2i32(t == 0)
	if t == 0 {
		P = f
		Q = d
		R = c
		S = t
		E = af
		T = a2
		V = z
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, _consts[35]))
	ag = cl
	at = a2
	goto O
P:
	m.StepsLeft = b - 1
	cn = m.T0[ag].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		j = f
		k = d
		l = c
		n = t
		o = ag
		p = at
		s = z
		q = 5
		goto a
	}
	au = cn
	goto Q
R:
	cq = 18699368
	cr = *(*int32)(unsafe.Add(a, _consts[31]))
	av = cr + au
	*(*int32)(unsafe.Add(a, _consts[31])) = av
	cs = *(*int32)(unsafe.Add(a, _consts[36]))
	if uint32(cs) < uint32(av) {
		goto ap
	}
aq:
	ct = 18699404
	cu = *(*int32)(unsafe.Add(a, _consts[37]))
	C = cu + 1
	*(*int32)(unsafe.Add(a, _consts[37])) = C
	a3 = *(*int32)(unsafe.Add(a, _consts[38]))
	a4 = base.B2i32(uint32(C) <= uint32(a3))
	if uint32(C) <= uint32(a3) {
		e = t
		ai = C
		aj = a4
		ao = z
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = C
	e = t
	ai = C
	aj = a4
	ao = z
	goto f
ap:
	*(*int32)(unsafe.Add(a, _consts[36])) = av
	goto aq
T:
	cw = *(*int32)(unsafe.Add(a, _consts[33]))
	ah = cw
	goto U
V:
	m.StepsLeft = b - 1
	cy = m.T0[ah].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		j = f
		k = d
		l = c
		n = ah
		o = aw
		p = ax
		s = aM
		q = 6
		goto a
	}
	a6 = cy
	goto W
X:
	a8 = base.B2i32(J == 0)
	if J == 0 {
		P = f
		Q = d
		R = c
		S = J
		E = ay
		T = a8
		V = aN
		goto b
	}
	a9 = a8
	goto Y
Z:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	U = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = U
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(e))) = U
	goto aa
ab:
	ba = 1
	m.StepsLeft = b - 1
	cD = Fn2442(m, i, y, ba)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == ba {
		j = f
		k = d
		l = c
		n = e
		o = ai
		p = aj
		s = ao
		q = 7
		goto a
	}
	az = cD
	goto ac
ad:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = az
	bb = 1
	bc = c - d + bb
	bd = d - bb
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 1
	aB = bc - aA
	aC = bd + aA
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[44]))))
	if cH&aA != 0 {
		bc = aB
		bd = aC
		goto ar
	}
	be = 1
	bf = aB + be
	aD = c - be
	bt = base.I64_extend_i32_s(aB) + 2
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = bt - 1
	aE = 1
	bg = bf - aE
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	bi = aD - aE
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[44]))))
	if cI&aE != 0 {
		bf = bg
		aD = bi
		bt = bu
		goto as
	}
	D = bg
	ak = bh
	aF = bi
	al = aC
	ap = bu
	goto ae
af:
	m.StepsLeft = b - 1
	cK = Fn1684(m, i, ap)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		j = D
		k = ak
		l = c
		n = e
		o = aF
		p = al
		s = ap
		q = 8
		goto a
	}
	x = cK
	goto ag
ah:
	if x == 0 {
		K = ak
		goto g
	}
	if D != 0 {
		goto at
	}
au:
	bj = 0
	*(*uint8)(unsafe.Add(a, uint32(D+x))) = uint8(bj)
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aG == bj {
		K = aG
		goto g
	}
	bk = aG
	aH = x
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bk&255)+uint32(_consts[44]))))
	if cN&1 != 0 {
		goto aw
	}
ax:
	bl = aH + 1
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if aI != 0 {
		bk = aI
		aH = bl
		goto av
	}
	K = aI
g:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = x
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L == 0 {
		N = L
		O = K
		goto c
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(v)+242)))
	if uint32(cP) < 2 {
		N = L
		O = K
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(v)+300))
	if bm == 0 {
		N = L
		O = K
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(L)+8))
	am = bm
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if cQ == aJ {
		goto az
	}
	bn = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if bn != 0 {
		am = bn
		goto ay
	}
	N = aK
	O = aJ
c:
	bo = N
	bp = O
	bq = e
	goto ai
at:
	base.MemoryCopy(m, x, al, D)
	goto au
aw:
	cO = 32
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(cO)
	goto ax
az:
	*(*int32)(unsafe.Add(a, uint32(am))) = aK
	N = aK
	O = aJ
	goto c
aj:
	m.StepsLeft = b - 1
	Fn2119(m, i, y)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		j = P
		k = Q
		l = R
		n = S
		o = E
		p = T
		s = V
		q = 9
		goto a
	}
	goto ak
al:
	m.StepsLeft = b
	return E
}
func Fn2517(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, dI, dJ, dK, dL, dM, i, dN, dO, dP, dQ, dR, dS, dT, dU, dV int32
	var dW, dX, e, al, f, b0, b1, am, an, b2, ao, ap, aq, dY, dZ, d0 int32
	var d1, d2, d3, d4, l, d5, d6, D, b3, a9, d7, d8, ar, c, as, d9 int32
	var b4, b5, ea, b6, b7, b8, b9, n, ca, ba, bb, cb, q, r, eb, ec int32
	var ed, ee, ef, at, d, eg, cc, cd, eh, bc, Q, R, ei, S, ej, ce int32
	var cf, ek, el, em, en, eo, au, ep, eq, er, E, bd, av, es, et, eu int32
	var ev, ew, ex, ey, ez, eA, cg, eB, eC, T, eD, ch, eE, eF, eG, eH int32
	var eI, eJ, eK, eL, eM, aw, eN, eO, eP, eQ, eR, be, eS, ci, cj, eT int32
	var ck, cl, bf, bg, bh, eU, cm, g, bi, eV, cn, eW, ax, eX, ay, eY int32
	var co, az, eZ, bj, L, cp, cq, cr, cs, bk, ct, cu, cv, bl, cw, cx int32
	var e0, U, cy, o, bm, e1, e2, e3, cz, cA, cB, cC, e4, cD, aA, aB int32
	var e5, e6, e7, e8, e9, fa, aC, fb, fc, fd, F, bn, aD, fe, ff, fg int32
	var fh, fi, fj, fk, fl, fm, cE, fn, fo, V, fp, cF, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, aE, fz, fA, fB, cG, fC, W, X, fD, cH, cI int32
	var fE, bo, Y, aF, fF, Z, fG, fH, fI, fJ, fK, fL, aG, fM, fN, fO int32
	var G, bp, aH, fP, fQ, fR, fS, fT, fU, fV, fW, fX, cJ, fY, fZ, aa int32
	var f0, cK, f1, f2, f3, f4, f5, f6, f7, f8, f9, aI, ga, gb, gc, gd int32
	var ge, bq, gf, cL, cM, gg, cN, cO, cP, cQ, gh, br, gi, N, gj, aJ int32
	var gk, aK, gl, cR, aL, gm, bs, O, cS, cT, cU, cV, bt, cW, cX, cY int32
	var bu, cZ, c0, gn, ab, c1, p, bv, gp, gq, gr, c2, c3, aM, c4, gs int32
	var c5, c6, aN, aO, bw, gt, gu, gv, gw, gx, gy, aP, gz, gA, gB, H int32
	var bx, aQ, gC, gD, gE, gF, gG, gH, gI, gJ, gK, c7, gL, gM, ac, gN int32
	var c8, gO, gP, gQ, gR, gS, gT, gU, gV, gW, aR, gX, gY, gZ, g0, ad int32
	var I, J, g1, c9, aS, da, db, by, bz, bA, g2, dc, bB, bC, bD, bE int32
	var bF, bG, g3, g4, aT, g5, dd, g6, g7, g8, g9, ha, aU, hb, hc, hd int32
	var he, bH, bI, aV, de, hf, hg, hh, hi, hj, hk, hl, df, hm, hn, bJ int32
	var bK, ho, dg, hp, hq, hr, hs, ht, hu, hv, hw, aW, hx, hy, hz, hA int32
	var bL, ae, af, bM, K, aX, ag, hB, dh, P, aY, hC, hD, di, hE, hF int32
	var ah, hG, bN, hH, hI, hJ, hK, hL, aZ, hM, hN, hO, h, dj, dk, hP int32
	var hQ, hR, hS, hT, hU, hV, a0, hW, dl, ai, a1, hX, dm, hY, dn, hZ int32
	var h0, bO, h1, bP, h2, h3, do, h4, dp, s, h5, h6, h7, dq, h8, h9 int32
	var ia, ib, ic, dr, ds, id, ie, ig, bQ, bR, ih, ii, ij, ik, il, im int32
	var a2, in, io, ip, bS, iq, bT, ir, a3, a4, is, it, dt, bU, a5, iu int32
	var iv, iw, aj, a6, ix, iy, iz, iA, iB, iC, iD, du, ak, iE, dv, dw int32
	var a7, iF, dx, dy, dz, dA, dB, bV, iG, iH, iI, iJ, dC, iK, iL, t int32
	var u, v, w, x, y, z, A, B, C, iM, iN, iO, iP, iQ, iR, j int32
	var iS, iT, iU int32
	var iV, dD, bW, iW, dE, bX, iX, dF, bY, iY, dG, bZ, iZ, dH, i0, a8 int64
	_ = iH
	k = 0
	dI = m.G1
	if dI == 2 {
		goto r
	}
	e = l0
	al = l1
	f = l2
	b0 = k
	b1 = k
	am = k
	an = k
	b2 = k
	ao = k
	ap = k
	aq = k
s:
	dY = m.G1
	if dY == 2 {
		goto t
	}
	l = k
u:
	d5 = m.G1
	if d5 == 0 {
		goto v
	}
	ar = b0
	c = b1
	as = b2
w:
	d9 = m.G1
	if d9 == 0 {
		goto x
	}
	b7 = ar
	b8 = ao
	b9 = ap
	n = aq
y:
	ca = b7
	ba = am
	bb = an
	cb = as
	q = b8
	r = b9
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = m.G1
	if eb == 0 {
		goto A
	}
	at = ca
	d = cb
B:
	eg = m.G1
	if eg == 0 {
		goto C
	}
	bc = at
	Q = ba
	R = bb
D:
	ei = m.G1
	if ei == 0 {
		goto E
	}
	S = bc
F:
	ej = m.G1
	ce = 0
	if base.B2i32(ej == ce)|base.B2i32(l == ce) != 0 {
		goto G
	}
H:
	eR = m.G1
	if eR == 0 {
		bf = S
		bg = Q
		bh = R
		goto k
	}
	be = S
I:
	eS = m.G1
	if eS == 0 {
		goto J
	}
	ck = be
	cl = Q
K:
	bf = ck
	bg = cl
	bh = R
k:
	eU = m.G1
	if eU == 0 {
		goto L
	}
	g = bf
	bi = bg
M:
	eV = m.G1
	if eV == 0 {
		goto N
	}
	aA = bi
	aB = bh
O:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(l == 1) != 0 {
		goto P
	}
Q:
	W = aA
	X = aB
b:
	fD = m.G1
	if fD == 0 {
		goto R
	}
	bo = g
	Y = W
	aF = X
S:
	fF = m.G1
	if fF == 0 {
		goto T
	}
	Z = bo
U:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(l == 2) != 0 {
		goto V
	}
W:
	ge = m.G1
	if ge == 0 {
		cP = Z
		cQ = Y
		goto X
	}
	bq = Z
Y:
	gf = m.G1
	if gf == 0 {
		goto Z
	}
	cN = bq
	cO = Y
aa:
	cP = cN
	cQ = cO
X:
	gh = m.G1
	if gh != 0 {
		goto ab
	}
	br = base.B2i32(d == 0)
ac:
	gi = m.G1
	if gi == 0 {
		goto ad
	}
	aN = br
	aO = cQ
	bw = aF
ae:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(l == 3) != 0 {
		goto af
	}
ag:
	ad = aN
	I = aO
	J = bw
c:
	g1 = m.G1
	if g1 == 0 {
		goto ah
	}
	by = ad
	bz = q
	bA = r
ai:
	g2 = m.G1
	if g2 == 0 {
		bL = by
		ae = I
		af = J
		bM = d
		K = bz
		aX = bA
		ag = n
		goto l
	}
	dc = by
	bB = I
	bC = J
	bD = d
	bE = bz
	bF = bA
	bG = n
aj:
	g3 = m.G1
	if g3 == 0 {
		goto ak
	}
	aT = dc
al:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(l == 4) != 0 {
		goto am
	}
an:
	bL = aT
	ae = bB
	af = bC
	bM = bD
	K = bE
	aX = bF
	ag = bG
l:
	hB = m.G1
	if hB == 0 {
		goto ao
	}
	P = bL
	aY = bM
ap:
	hC = m.G1
	if hC == 0 {
		goto aq
	}
	ah = P
ar:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(l == 5) != 0 {
		goto as
	}
	bT = K
at:
	ir = m.G1
	if ir == 0 {
		bU = ah
		a5 = bT
		goto au
	}
	a3 = ah
	a4 = bT
h:
	is = m.G1
	if is == 0 {
		goto av
	}
	dt = a4
aw:
	bU = a3
	a5 = dt
au:
	iu = m.G1
	if iu == 0 {
		goto ax
	}
	aj = aY
	a6 = aX
ay:
	ix = m.G1
	if ix == 0 {
		goto az
	}
aA:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(l == 6) != 0 {
		goto aB
	}
	du = aj
aC:
	ak = du
aD:
	iE = m.G1
	if iE == 0 {
		goto aE
	}
	dA = e
	dB = f
	bV = a6
aF:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(l == 7) != 0 {
		goto aG
	}
aH:
	iJ = m.G1
	if iJ == 0 {
		goto aI
	}
aJ:
	m.StepsLeft = b
	return
r:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 44
	dM = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(i)))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dS = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dT = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dU = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dV = *(*int32)(unsafe.Add(a, uint32(i)+36))
	dW = *(*int32)(unsafe.Add(a, uint32(i)+40))
	dX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = dN
	al = dX
	f = dO
	b0 = dP
	b1 = dQ
	am = dR
	an = dS
	b2 = dT
	ao = dU
	ap = dV
	aq = dW
	goto s
a:
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = C
	iO = m.G2
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = iQ + 4
	iR = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = B
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU + 44
	m.StepsLeft = b
	return
t:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	l = d4
	goto u
v:
	d6 = m.G0
	D = d6 - 32
	m.G0 = D
	b3 = 0
	*(*uint16)(unsafe.Add(a, uint32(D)+28)) = uint16(b3)
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = b3
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = a9
	d7 = *(*int32)(unsafe.Add(a, uint32(a9)+128))
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+40))
	ar = d8
	c = D
	as = a9
	goto w
x:
	if ar != 0 {
		dc = ar
		bB = am
		bC = an
		bD = as
		bE = ao
		bF = ap
		bG = aq
		goto aj
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	b5 = base.B2i32(b4 == 0)
	if b4 == 0 {
		bL = b5
		ae = am
		af = an
		bM = as
		K = ao
		aX = ap
		ag = aq
		goto l
	}
	ea = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b6 = 0
	b7 = b5
	b8 = b6
	b9 = b6
	n = ea
	goto y
A:
	ec = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ee = int32(*(*int16)(unsafe.Add(a, uint32(q+ed))))
	ef = *(*int32)(unsafe.Add(a, uint32(ec+ee*12)))
	at = base.B2i32(r == 0)
	d = ef
	goto B
C:
	if at != 0 {
		bf = at
		bg = ba
		bh = bb
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cd = cc + 2
	eh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bc = cc
	Q = cd
	R = base.B2i32(uint32(cd) < uint32(eh))
	goto D
E:
	if R != 0 {
		be = bc
		goto I
	}
	S = c + 8
	goto F
G:
	cf = 2
	ek = m.G1
	if ek == cf {
		goto aK
	}
	E = S
	bd = 16994187
	av = cf
	dD = 0
aL:
	es = m.G1
	if es != 0 {
		goto aM
	}
	bW = base.I64_extend_i32_s(av)
aN:
	et = m.G1
	eu = m.G1
	if eu == 2 {
		goto aO
	}
	cg = 0
aP:
	if base.B2i32(et == 0)|base.B2i32(cg == 0) != 0 {
		goto aQ
	}
	T = av
aR:
	eD = m.G1
	ch = 0
	if base.B2i32(eD == ch)&base.B2i32(ch < T) != 0 {
		goto aS
	}
m:
	eQ = m.G1
	if eQ == 1 {
		t = e
		u = f
		v = S
		w = Q
		x = R
		y = d
		z = q
		A = r
		B = n
		C = 0
		goto a
	}
	goto H
aK:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 20
	eo = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(au)))
	eq = *(*int32)(unsafe.Add(a, uint32(au)+8))
	iV = *(*int64)(unsafe.Add(a, uint32(au)+12))
	er = *(*int32)(unsafe.Add(a, uint32(au)+4))
	E = ep
	bd = er
	av = eq
	dD = iV
	goto aL
aT:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = E
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(aw)+12)) = bW
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 20
	goto m
aM:
	bW = dD
	goto aN
aO:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	cg = eA
	goto aP
aQ:
	m.StepsLeft = b - 1
	eB = Fn1678(m, E, bW)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto aT
	}
	T = eB
	goto aR
aS:
	if T != 0 {
		goto aU
	}
aV:
	eG = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = T + eG
	goto m
aU:
	eE = *(*int32)(unsafe.Add(a, uint32(E)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(E)+16))
	base.MemoryCopy(m, eE+eF, bd, T)
	goto aV
J:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Q
	ci = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cj = ci + be
	eT = 8236
	*(*uint16)(unsafe.Add(a, uint32(cj))) = uint16(eT)
	ck = cj
	cl = ci
	goto K
L:
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	g = cm
	bi = base.B2i32(cm == 0)
	goto M
N:
	if bi == 0 {
		goto aW
	}
	cA = 0
	cB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e4 = base.B2i32(uint32(cB) < uint32(cC))
	if uint32(cB) < uint32(cC) {
		W = cA
		X = e4
		goto b
	}
	cD = cA
aX:
	aA = cD
	aB = c + 8
	goto O
aW:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if g&3 == 0 {
		L = g
		goto d
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if eW == 0 {
		goto aY
	}
	ax = g + 1
	if ax&3 == 0 {
		L = ax
		goto d
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if eX == 0 {
		U = ax
		goto e
	}
	ay = g + 2
	if ay&3 == 0 {
		L = ay
		goto d
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if eY == 0 {
		U = ay
		goto e
	}
	co = 3
	az = g + co
	if az&co == 0 {
		L = az
		goto d
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if eZ == 0 {
		U = az
		goto e
	}
	bj = g + 4
	if bj&3 != 0 {
		U = bj
		goto e
	}
	L = bj
d:
	cp = L - 5
	cq = L - 4
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = 4
	cs = cp + cr
	bk = cq + cr
	ct = *(*int32)(unsafe.Add(a, uint32(bk)))
	cu = -2139062144
	if (16843008-ct|ct)&cu == cu {
		cp = cs
		cq = bk
		goto aZ
	}
	cv = cs
	bl = bk
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = 1
	cx = cv + cw
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if e0 != 0 {
		cv = cx
		bl = bl + cw
		goto a0
	}
	U = cx
e:
	cy = U - g
a1:
	o = cy & 1073741823
	bm = cn + o
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(e1) <= uint32(bm) {
		cD = o
		goto aX
	}
	if o == 0 {
		W = o
		X = bm
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bm
	e2 = base.B2i32(o == 0)
	if o == 0 {
		W = o
		X = e2
		goto b
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cz = cn + e3
	base.MemoryCopy(m, cz, g, o)
	W = o
	X = cz
	goto b
aY:
	cy = 0
	goto a1
P:
	e6 = m.G1
	if e6 == 2 {
		goto a2
	}
	F = aB
	bn = g
	aD = aA
	dE = 0
a3:
	fe = m.G1
	if fe != 0 {
		goto a4
	}
	bX = base.I64_extend_i32_s(aD)
a5:
	ff = m.G1
	fg = m.G1
	if fg == 2 {
		goto a6
	}
	cE = 0
a7:
	if base.B2i32(ff == 0)|base.B2i32(cE == 0) != 0 {
		goto a8
	}
	V = aD
a9:
	fp = m.G1
	cF = 0
	if base.B2i32(fp == cF)&base.B2i32(cF < V) != 0 {
		goto ba
	}
n:
	cG = 1
	fC = m.G1
	if fC == cG {
		t = e
		u = f
		v = g
		w = aA
		x = aB
		y = d
		z = q
		A = r
		B = n
		C = cG
		goto a
	}
	goto Q
a2:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 20
	fa = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(aC)))
	fc = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	iW = *(*int64)(unsafe.Add(a, uint32(aC)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	F = fb
	bn = fd
	aD = fc
	dE = iW
	goto a3
bb:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = 0
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = F
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(aE)+12)) = bX
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 20
	goto n
a4:
	bX = dE
	goto a5
a6:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	cE = fm
	goto a7
a8:
	m.StepsLeft = b - 1
	fn = Fn1678(m, F, bX)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		goto bb
	}
	V = fn
	goto a9
ba:
	if V != 0 {
		goto bc
	}
bd:
	fs = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = V + fs
	goto n
bc:
	fq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(F)+16))
	base.MemoryCopy(m, fq+fr, bn, V)
	goto bd
R:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cI = cH + 1
	fE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bo = cH
	Y = cI
	aF = base.B2i32(uint32(cI) < uint32(fE))
	goto S
T:
	if aF != 0 {
		bq = bo
		goto Y
	}
	Z = c + 8
	goto U
V:
	fH = m.G1
	if fH == 2 {
		goto be
	}
	G = Z
	bp = 16958561
	aH = 1
	dF = 0
bf:
	fP = m.G1
	if fP != 0 {
		goto bg
	}
	bY = base.I64_extend_i32_s(aH)
bh:
	fQ = m.G1
	fR = m.G1
	if fR == 2 {
		goto bi
	}
	cJ = 0
bj:
	if base.B2i32(fQ == 0)|base.B2i32(cJ == 0) != 0 {
		goto bk
	}
	aa = aH
bl:
	f0 = m.G1
	cK = 0
	if base.B2i32(f0 == cK)&base.B2i32(cK < aa) != 0 {
		goto bm
	}
o:
	gd = m.G1
	if gd == 1 {
		t = e
		u = f
		v = Z
		w = Y
		x = aF
		y = d
		z = q
		A = r
		B = n
		C = 2
		goto a
	}
	goto W
be:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 20
	fL = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(aG)))
	fN = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	iX = *(*int64)(unsafe.Add(a, uint32(aG)+12))
	fO = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	G = fM
	bp = fO
	aH = fN
	dF = iX
	goto bf
bn:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = 0
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = G
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aH
	*(*int64)(unsafe.Add(a, uint32(aI)+12)) = bY
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 20
	goto o
bg:
	bY = dF
	goto bh
bi:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	cJ = fX
	goto bj
bk:
	m.StepsLeft = b - 1
	fY = Fn1678(m, G, bY)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		goto bn
	}
	aa = fY
	goto bl
bm:
	if aa != 0 {
		goto bo
	}
bp:
	f3 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aa + f3
	goto o
bo:
	f1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	base.MemoryCopy(m, f1+f2, bp, aa)
	goto bp
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Y
	cL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cM = cL + bq
	gg = 46
	*(*uint8)(unsafe.Add(a, uint32(cM))) = uint8(gg)
	cN = cM
	cO = cL
	goto aa
ab:
	br = cP
	goto ac
ad:
	if br == 0 {
		goto bq
	}
	c3 = 0
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gs = base.B2i32(uint32(c4) < uint32(aM))
	if uint32(c4) < uint32(aM) {
		ad = c3
		I = gs
		J = aM
		goto c
	}
	c5 = c3
	c6 = aM
br:
	aN = c5
	aO = c + 8
	bw = c6
	goto ae
bq:
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d&3 == 0 {
		O = d
		goto f
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if gj == 0 {
		goto bs
	}
	aJ = d + 1
	if aJ&3 == 0 {
		O = aJ
		goto f
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if gk == 0 {
		ab = aJ
		goto g
	}
	aK = d + 2
	if aK&3 == 0 {
		O = aK
		goto f
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if gl == 0 {
		ab = aK
		goto g
	}
	cR = 3
	aL = d + cR
	if aL&cR == 0 {
		O = aL
		goto f
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if gm == 0 {
		ab = aL
		goto g
	}
	bs = d + 4
	if bs&3 != 0 {
		ab = bs
		goto g
	}
	O = bs
f:
	cS = O - 5
	cT = O - 4
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = 4
	cV = cS + cU
	bt = cT + cU
	cW = *(*int32)(unsafe.Add(a, uint32(bt)))
	cX = -2139062144
	if (16843008-cW|cW)&cX == cX {
		cS = cV
		cT = bt
		goto bt
	}
	cY = cV
	bu = bt
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = 1
	c0 = cY + cZ
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	if gn != 0 {
		cY = c0
		bu = bu + cZ
		goto bu
	}
	ab = c0
g:
	c1 = ab - d
bv:
	p = c1 & 1073741823
	bv = N + p
	gp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uint32(gp) <= uint32(bv) {
		c5 = p
		c6 = N
		goto br
	}
	if p == 0 {
		ad = p
		I = bv
		J = N
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bv
	gq = base.B2i32(p == 0)
	if p == 0 {
		ad = p
		I = gq
		J = N
		goto c
	}
	gr = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c2 = N + gr
	base.MemoryCopy(m, c2, d, p)
	ad = p
	I = c2
	J = N
	goto c
bs:
	c1 = 0
	goto bv
af:
	gu = m.G1
	if gu == 2 {
		goto bw
	}
	H = aO
	bx = d
	aQ = aN
	dG = 0
bx:
	gC = m.G1
	if gC != 0 {
		goto by
	}
	bZ = base.I64_extend_i32_s(aQ)
bz:
	gD = m.G1
	gE = m.G1
	if gE == 2 {
		goto bA
	}
	c7 = 0
bB:
	if base.B2i32(gD == 0)|base.B2i32(c7 == 0) != 0 {
		goto bC
	}
	ac = aQ
bD:
	gN = m.G1
	c8 = 0
	if base.B2i32(gN == c8)&base.B2i32(c8 < ac) != 0 {
		goto bE
	}
p:
	g0 = m.G1
	if g0 == 1 {
		t = e
		u = f
		v = aN
		w = aO
		x = bw
		y = d
		z = q
		A = r
		B = n
		C = 3
		goto a
	}
	goto ag
bw:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 20
	gy = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = *(*int32)(unsafe.Add(a, uint32(aP)))
	gA = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	iY = *(*int64)(unsafe.Add(a, uint32(aP)+12))
	gB = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	H = gz
	bx = gB
	aQ = gA
	dG = iY
	goto bx
bF:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = 0
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = H
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = aQ
	*(*int64)(unsafe.Add(a, uint32(aR)+12)) = bZ
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 20
	goto p
by:
	bZ = dG
	goto bz
bA:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	c7 = gK
	goto bB
bC:
	m.StepsLeft = b - 1
	gL = Fn1678(m, H, bZ)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		goto bF
	}
	ac = gL
	goto bD
bE:
	if ac != 0 {
		goto bG
	}
bH:
	gQ = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ac + gQ
	goto p
bG:
	gO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(H)+16))
	base.MemoryCopy(m, gO+gP, bx, ac)
	goto bH
ah:
	c9 = q + 2
	aS = r + 1
	da = int32(*(*uint16)(unsafe.Add(a, uint32(f)+50)))
	db = base.B2i32(uint32(aS) < uint32(da))
	if uint32(aS) < uint32(da) {
		ca = db
		ba = I
		bb = J
		cb = d
		q = c9
		r = aS
		goto z
	}
	by = db
	bz = c9
	bA = aS
	goto ai
ak:
	g4 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g4
	aT = c + 8
	goto al
am:
	dd = 0
	g6 = m.G1
	if g6 == 2 {
		goto bI
	}
	bH = aT
	bI = 16978476
	aV = c
	de = dd
bJ:
	hf = m.G1
	if hf == 2 {
		goto bK
	}
	df = dd
bL:
	hm = m.G1
	if hm == 0 {
		goto bM
	}
	bK = de
bN:
	ho = m.G1
	dg = 0
	if base.B2i32(ho == dg)|base.B2i32(df == dg) != 0 {
		goto bO
	}
bP:
	hq = m.G1
	if hq == 0 {
		goto bQ
	}
q:
	hA = m.G1
	if hA == 1 {
		t = e
		u = f
		v = aT
		w = bB
		x = bC
		y = bD
		z = bE
		A = bF
		B = bG
		C = 4
		goto a
	}
	goto an
bI:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 16
	ha = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ha)))
	hb = *(*int32)(unsafe.Add(a, uint32(aU)))
	hc = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	he = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	bH = hb
	bI = hc
	aV = hd
	de = he
	goto bJ
bR:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = 0
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = bH
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = bK
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 16
	goto q
bK:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	df = hl
	goto bL
bM:
	hn = m.G0
	bJ = hn - 16
	m.G0 = bJ
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = aV
	bK = bJ
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn1673(m, bH, bI, aV)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		goto bR
	}
	goto bP
bQ:
	m.G0 = bK + 16
	goto q
ao:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	P = base.B2i32(dh == 0)
	aY = dh
	goto ap
aq:
	if P != 0 {
		a3 = P
		a4 = K
		goto h
	}
	hD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(aY+hD))) = uint8(di)
	hE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if hE == di {
		a3 = P
		a4 = K
		goto h
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+29)))
	if hF&4 != 0 {
		a3 = P
		a4 = K
		goto h
	}
	ah = c + 8
	goto ar
as:
	bN = 0
	hH = m.G1
	if hH == 2 {
		goto bS
	}
	h = ah
	dj = bN
	dk = bN
	dH = 0
bT:
	hP = m.G1
	if hP == 2 {
		goto bU
	}
	a0 = bN
bV:
	hW = m.G1
	if hW == 0 {
		goto bW
	}
	ai = dj
	a1 = dk
	a8 = dH
bX:
	hX = m.G1
	if a1 != 0 {
		goto bY
	}
	dm = 1
bZ:
	if dm != 0 {
		goto b0
	}
	bP = ai
b1:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(a0 == 1) != 0 {
		goto b2
	}
	dp = bP
b3:
	s = dp
b4:
	h5 = m.G1
	h6 = m.G1
	if h6 != 0 {
		goto b5
	}
	if s != 0 {
		goto b6
	}
	ib = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(ib)
	ic = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dr = base.B2i32(ic == 0)
b7:
	if dr != 0 {
		goto b8
	}
	ds = 1
b9:
	if ds != 0 {
		goto ca
	}
cb:
	ig = m.G1
	if ig == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	iq = m.G1
	if iq == 1 {
		t = e
		u = f
		v = ah
		w = ae
		x = af
		y = aY
		z = K
		A = aX
		B = ag
		C = 5
		goto a
	}
	bT = bS
	goto at
bS:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 20
	hL = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	hN = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	iZ = *(*int64)(unsafe.Add(a, uint32(aZ)+12))
	hO = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	h = hM
	dj = hO
	dk = hN
	dH = iZ
	goto bT
j:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = bR
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = h
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = a1
	*(*int64)(unsafe.Add(a, uint32(a2)+12)) = a8
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 20
	bS = 0
	goto i
bU:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	a0 = hV
	goto bV
bW:
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
	i0 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	ai = dl
	a1 = base.B2i32(dl == 0)
	a8 = i0 + 1
	goto bX
bY:
	dm = hX
	goto bZ
b0:
	hY = m.G1
	dn = 0
	if base.B2i32(hY == dn)|base.B2i32(a0 == dn) != 0 {
		goto cd
	}
	bO = ai
ce:
	h1 = m.G1
	if h1 == 0 {
		s = bO
		goto b4
	}
	bP = bO
	goto b1
cd:
	m.StepsLeft = b - 1
	hZ = Fn1684(m, ai, a8)
	a = m.M
	b = m.StepsLeft
	h0 = m.G1
	if h0 == 1 {
		bQ = ai
		bR = 0
		goto j
	}
	bO = hZ
	goto ce
b2:
	m.StepsLeft = b - 1
	h3 = Fn1669(m, a8)
	a = m.M
	b = m.StepsLeft
	do = 1
	h4 = m.G1
	if h4 == do {
		bQ = bP
		bR = do
		goto j
	}
	dp = h3
	goto b3
b5:
	dr = a1
	goto b7
b6:
	h7 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dq = h7 + 1
	if dq != 0 {
		goto cf
	}
cg:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+21)))
	ia = h9 | 4
	*(*uint8)(unsafe.Add(a, uint32(h)+21)) = uint8(ia)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	bS = s
	goto i
cf:
	h8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	base.MemoryCopy(m, s, h8, dq)
	goto cg
b8:
	ds = h5
	goto b9
ca:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(a0 == 2) != 0 {
		goto ch
	}
ci:
	goto cb
ch:
	m.StepsLeft = b - 1
	Fn1680(m, h)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		bQ = s
		bR = 2
		goto j
	}
	goto ci
cc:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	bS = s
	goto i
av:
	it = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dt = it
	goto aw
ax:
	iv = int32(*(*uint16)(unsafe.Add(a, uint32(f)+55)))
	iw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = iw
	a6 = base.B2i32(iv&3 == 2)
	goto ay
az:
	if aj != 0 {
		ak = aj
		goto aD
	}
	iy = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if iy == 0 {
		goto cj
	}
ck:
	goto aA
cj:
	iz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+27)))
	iA = iz | 128
	*(*uint16)(unsafe.Add(a, uint32(e)+27)) = uint16(iA)
	goto ck
aB:
	m.StepsLeft = b - 1
	iC = Fn1845(m, e)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		t = e
		u = f
		v = bU
		w = ae
		x = af
		y = aj
		z = a5
		A = a6
		B = ag
		C = 6
		goto a
	}
	du = iC
	goto aC
aE:
	if a6 != 0 {
		goto cl
	}
	dv = 2067
cm:
	if al == 2 {
		goto cn
	}
	dy = e
	dz = f
co:
	dA = dy
	dB = dz
	bV = dv
	goto aF
cl:
	dv = 1555
	goto cm
cn:
	dw = *(*int32)(unsafe.Add(a, uint32(e)+112))
	if dw != 0 {
		goto cp
	}
	a7 = e
cq:
	iF = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+27)))
	dx = iF | 2
	*(*uint16)(unsafe.Add(a, uint32(a7)+27)) = uint16(dx)
	dy = dx
	dz = a7
	goto co
cp:
	a7 = dw
	goto cq
aG:
	m.StepsLeft = b - 1
	iH = Fn2289(m, ak, 71, bV, al, 0, a5, -7)
	a = m.M
	b = m.StepsLeft
	iI = m.G1
	if iI == 1 {
		t = dA
		u = dB
		v = bU
		w = ae
		x = af
		y = ak
		z = a5
		A = bV
		B = ag
		C = 7
		goto a
	}
	goto aH
aI:
	dC = *(*int32)(unsafe.Add(a, uint32(ak)+108))
	if 0 < dC {
		goto cr
	}
cs:
	m.G0 = c + 32
	goto aJ
cr:
	iK = *(*int32)(unsafe.Add(a, uint32(ak)+104))
	iL = 2
	*(*uint16)(unsafe.Add(a, uint32(iK+dC*20-18))) = uint16(iL)
	goto cs
}
func Fn2606(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, cn, co, cp, cq, cr, d, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, n, U, e, a4, a5, a6, K, a7, a8, a9, cC, cD, cE, cF, cG int32
	var cH, cI, o, cJ, cK, ba, cL, cM, cN, cO, bb, bc, ax, f, q, g int32
	var r, k, cP, cQ, cR, bd, be, bf, bg, ay, az, aA, cS, bh, cT, cU int32
	var cV, cW, cX, bi, cY, cZ, ae, af, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var bj, c8, c9, bk, da, db, dc, dd, de, df, dg, dh, bl, di, dj, dk int32
	var aB, dl, bm, V, i, L, dm, bn, W, ag, dn, do, ah, dp, aC, dq int32
	var dr, bo, ds, s, dt, ai, du, aD, bp, bq, aE, t, N, dv, br, dw int32
	var dx, bs, aF, dy, bt, dz, dA, bu, bv, c, dB, aj, dC, O, dD, aG int32
	var bw, P, bx, dE, by, aH, bz, aI, X, bA, bB, bC, aJ, bD, aK, aL int32
	var aM, aN, aO, dF, ak, aP, aQ, aR, aS, aT, dG, bE, dH, dI, bF, dJ int32
	var Y, Z, bG, al, aU, aa, dK, bH, bI, bJ, aV, bK, bL, bM, bN, bO int32
	var ab, bP, bQ, bR, j, bS, am, dL, bT, dM, aW, an, dN, bU, bV, dO int32
	var bW, bX, bY, bZ, b0, b1, b2, dP, dQ, b3, u, v, ao, ap, aq, Q int32
	var w, R, dR, b4, b5, x, ac, ar, dS, aX, b6, dT, dU, aY, aZ, dV int32
	var b7, dW, dX, b8, y, as, dY, a0, b9, ca, at, S, au, dZ, d0, d1 int32
	var d2, cb, d3, d4, cc, av, d5, d6, cd, ce, d7, a1, ad, d8, cf, d9 int32
	var cg, ea, eb, ec, ed, ee, ch, ef, T, eg, eh, ei, ej, ek, el, em int32
	var ci, en, eo, ep, cj, ck, a2, eq, cl, er, es, et, eu, ev, ew, ex int32
	var ey, ez, cm, eA, eB, eC, eD, eE, eF, eG, eH, z, A, B, C, D int32
	var E, F, G, H, I, eI, eJ, eK, eL, eM, eN, h, eO, eP, eQ int32
	var eR, p, aw, eS, a3, J int64
	l = 0
	cn = m.G1
	if cn == 2 {
		goto i
	}
	n = l0
	U = l1
	e = l2
	a4 = l
	a5 = l
	a6 = l
	K = l
	a7 = l
	a8 = l
	a9 = l
	p = 0
j:
	cC = m.G1
	if cC == 2 {
		goto k
	}
	o = l
l:
	cJ = m.G1
	if cJ == 0 {
		goto m
	}
	ax = a4
	f = a5
	q = a6
	g = a7
	r = a8
	k = a9
n:
	cP = m.G1
	if cP == 0 {
		goto o
	}
	az = ax
	aA = q
p:
	cS = m.G1
	bh = 0
	if base.B2i32(cS == bh)|base.B2i32(o == bh) != 0 {
		goto q
	}
	bm = az
r:
	V = f
	i = aA
	L = bm
c:
	dm = m.G1
	if dm == 0 {
		goto s
	}
	W = L
	ag = V
t:
	dn = m.G1
	if dn == 0 {
		goto u
	}
	ah = n
v:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(o == 1) != 0 {
		goto w
	}
	bo = ah
x:
	ds = m.G1
	if ds == 0 {
		goto a
	}
	s = bo
y:
	dt = m.G1
	if dt != 0 {
		goto z
	}
	ai = base.B2i32(U != 3)
A:
	du = m.G1
	if du == 0 {
		goto B
	}
	aE = ai
	t = W
	N = ag
C:
	dv = m.G1
	if dv == 0 {
		goto D
	}
	aF = aE
E:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(o == 2) != 0 {
		goto F
	}
	bu = K
G:
	bv = aF
	c = bu
H:
	dB = m.G1
	if dB == 0 {
		goto I
	}
	aj = bv
J:
	dC = m.G1
	if dC == 0 {
		goto K
	}
	ak = s
	aP = aj
	aQ = t
	aR = N
	aS = i
	aT = k
L:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(o == 3) != 0 {
		goto M
	}
	bF = ak
N:
	dJ = m.G1
	if dJ == 0 {
		goto a
	}
	Y = bF
	Z = aP
	bG = aQ
	al = aR
	aU = aS
	aa = aT
O:
	dK = m.G1
	if dK == 0 {
		goto P
	}
	bW = Y
	bX = Z
	bY = bG
	bZ = al
	b0 = aU
	b1 = c
	b2 = aa
Q:
	dP = m.G1
	if dP == 0 {
		goto R
	}
	b3 = bX
S:
	u = bW
	v = b3
	ao = bY
	ap = bZ
	aq = b0
	Q = b1
	w = g
	R = b2
d:
	dR = m.G1
	if dR == 0 {
		goto T
	}
	x = ao
	ac = ap
	ar = aq
U:
	dS = m.G1
	if dS == 0 {
		goto V
	}
	aZ = ar
W:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(o == 4) != 0 {
		goto X
	}
	b8 = ac
Y:
	y = b8
	as = aZ
e:
	dY = m.G1
	if dY == 0 {
		goto Z
	}
	at = e
	S = x
	au = as
aa:
	dZ = m.G1
	if dZ == 0 {
		goto ab
	}
ac:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(o == 5) != 0 {
		goto ad
	}
	cc = S
ae:
	av = cc
af:
	d5 = m.G1
	if d5 == 0 {
		goto ag
	}
	a1 = u
	ad = av
	aw = p
ah:
	d8 = m.G1
	if a1 != 0 {
		goto ai
	}
	cf = 1
aj:
	if cf != 0 {
		goto ak
	}
al:
	eF = m.G1
	if eF == 0 {
		goto am
	}
a:
	eH = m.G1
	if eH == 0 {
		goto an
	}
ao:
	m.StepsLeft = b
	return
i:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 48
	cr = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	ct = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(d)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+28))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	eR = *(*int64)(unsafe.Add(a, uint32(d)+40))
	cB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = cs
	U = cB
	e = ct
	a4 = cu
	a5 = cv
	a6 = cw
	K = cx
	a7 = cy
	a8 = cz
	a9 = cA
	p = eR
	goto j
b:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = I
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = H
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = J
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 48
	m.StepsLeft = b
	return
k:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	o = cI
	goto l
m:
	cK = m.G0
	ba = cK - 16
	m.G0 = ba
	cL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(n)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(bb)+16)))
	ax = base.B2i32(bc&2 == 0)
	f = bb
	q = bc
	g = cM
	r = ba
	k = cO
	goto n
o:
	if ax != 0 {
		goto ap
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if cQ == 1 {
		cR = *(*int32)(unsafe.Add(a, uint32(f)+12))
		V = f
		i = q
		L = cR
		goto c
	}
ap:
	if q&16 != 0 {
		goto aq
	}
	bg = 0
	ay = q & 1
	if ay != 0 {
		V = f
		i = ay
		L = bg
		goto c
	}
	az = bg
	aA = ay
	goto p
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = base.B2i32(q&1024 == 0)
	if q&1024 == 0 {
		V = f
		i = be
		L = bd
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	V = bf
	i = be
	L = bf + bd
	goto c
q:
	cT = m.G1
	if cT == 2 {
		goto ar
	}
	ae = f
	af = 1
as:
	c0 = m.G1
	c1 = m.G1
	if c1 == 2 {
		goto at
	}
	bj = 0
au:
	if base.B2i32(c0 == 0)|base.B2i32(bj == 0) != 0 {
		goto av
	}
	bk = af
aw:
	da = m.G1
	if da == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dl = m.G1
	if dl == 1 {
		z = n
		A = U
		B = e
		C = az
		D = f
		E = aA
		F = K
		G = g
		H = k
		J = p
		I = 0
		goto b
	}
	bm = aB
	goto r
ar:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 8
	cX = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(bi)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ae = cY
	af = cZ
	goto as
ay:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ae
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = af
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	aB = 0
	goto f
at:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bj = c7
	goto au
av:
	m.StepsLeft = b - 1
	c8 = Fn1677(m, ae, af)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto ay
	}
	bk = c8
	goto aw
ax:
	if bk != 0 {
		db = *(*int32)(unsafe.Add(a, uint32(ae)+12))
		aB = db
		goto f
	}
	aB = 0
	goto f
s:
	bn = *(*int32)(unsafe.Add(a, uint32(k)+160))
	W = base.B2i32(L <= bn)
	ag = bn
	goto t
u:
	if W != 0 {
		s = n
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 1
	do = *(*int32)(unsafe.Add(a, uint32(n)))
	ah = do
	goto v
w:
	aC = 1
	m.StepsLeft = b - 1
	dq = Fn1729(m, ah, 16782538, -1, aC, -1)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == aC {
		z = ah
		A = U
		B = e
		C = W
		D = ag
		E = i
		F = K
		G = g
		H = k
		J = p
		I = aC
		goto b
	}
	bo = dq
	goto x
z:
	ai = U
	goto A
B:
	if ai != 0 {
		bW = s
		bX = ai
		bY = W
		bZ = ag
		b0 = i
		b1 = K
		b2 = k
		goto Q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aD == 0 {
		goto a
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(aD)+16)))
	bq = 514
	aE = base.B2i32(bp&bq != bq)
	t = aD
	N = bp
	goto C
D:
	if aE != 0 {
		goto az
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(t)+18)))
	dw = base.B2i32(br != 1)
	if br == 1 {
		dx = *(*int32)(unsafe.Add(a, uint32(t)+8))
		bv = dw
		c = dx
		goto H
	}
az:
	bs = N & 1
	if bs != 0 {
		goto a
	}
	aF = bs
	goto E
F:
	bt = 1
	m.StepsLeft = b - 1
	dz = Fn1677(m, t, bt)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == bt {
		z = s
		A = aF
		B = e
		C = t
		D = N
		E = i
		F = K
		G = g
		H = k
		J = p
		I = 2
		goto b
	}
	bu = dz
	goto G
I:
	if c == 0 {
		goto a
	}
	aj = base.B2i32(c == -1)
	goto J
K:
	if aj != 0 {
		aK = aj
		aL = t
		aM = N
		aN = i
		aO = k
		goto g
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	dD = base.B2i32(O == 0)
	if O == 0 {
		aK = O
		aL = dD
		aM = N
		aN = i
		aO = k
		goto g
	}
	aG = c
	bw = O
	P = 0
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bw&255) < 192 {
		goto aB
	}
	by = aG
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = by + 1
	bz = int32(*(*int8)(unsafe.Add(a, uint32(aH))))
	if bz < -64 {
		by = aH
		goto aC
	}
	aI = aH
	X = bz
aD:
	bA = 0
	bB = base.B2i32(X&255 == bA)
	if bB == bA {
		goto aE
	}
	aJ = bB
aF:
	bD = base.B2i32(P == 0)
	if P == 0 {
		Y = s
		Z = O
		bG = bD
		al = X
		aU = aJ
		aa = P
		goto O
	}
	aK = O
	aL = bD
	aM = X
	aN = aJ
	aO = P
g:
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 1
	dF = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = dF
	aP = aK
	aQ = aL
	aR = aM
	aS = aN
	aT = aO
	goto L
aB:
	bx = aG + 1
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	aI = bx
	X = dE
	goto aD
aE:
	bC = P + 1
	if aI != -1 {
		aG = aI
		bw = X
		P = bC
		goto aA
	}
	aJ = bC
	goto aF
M:
	bE = 1
	m.StepsLeft = b - 1
	dH = Fn1729(m, ak, 16827960, -1, bE, -1)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == bE {
		z = ak
		A = aP
		B = e
		C = aQ
		D = aR
		E = aS
		F = c
		G = g
		H = aT
		J = p
		I = 3
		goto b
	}
	bF = dH
	goto N
P:
	if 192 <= uint32(Z) {
		goto aG
	}
	j = Z
	bS = al
	am = aU
aH:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if j != dL {
		goto aI
	}
aJ:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aW
	an = int32(uint32(aW) >> 8)
	if j == aW&255 {
		goto aK
	}
aL:
	bU = r + 12
	bV = base.B2i32(an&255 != j)
	if an&255 != j {
		u = Y
		v = j
		ao = bV
		ap = an
		aq = am
		Q = c
		w = bU
		R = aa
		goto d
	}
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+13)) = uint8(dO)
	u = Y
	v = j
	ao = bV
	ap = an
	aq = am
	Q = c
	w = bU
	R = aa
	goto d
aG:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[45]))))
	bI = int32(*(*int8)(unsafe.Add(a, uint32(c)+1)))
	if bI <= -65 {
		goto aM
	}
	bO = al
	ab = bH
aN:
	bP = 65533
	if ab&-2048 == 55296 {
		goto aO
	}
	bQ = ab
aP:
	if uint32(ab) < 128 {
		goto aQ
	}
	bR = bQ
aR:
	j = bR
	bS = bO
	am = ab
	goto aH
aM:
	bJ = bI
	aV = c + 2
	bK = bH
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = bJ&63 | bK<<6
	bM = int32(*(*int8)(unsafe.Add(a, uint32(aV))))
	bN = aV + 1
	if bM < -64 {
		bJ = bM
		aV = bN
		bK = bL
		goto aS
	}
	bO = bN
	ab = bL
	goto aN
aO:
	bQ = bP
	goto aP
aQ:
	bR = bP
	goto aR
aI:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	dM = base.B2i32(bT != j)
	if bT != j {
		u = Y
		v = j
		ao = dM
		ap = bS
		aq = am
		Q = c
		w = g
		R = aa
		goto d
	}
	goto aJ
aK:
	dN = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(dN)
	goto aL
R:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	b3 = dQ
	goto S
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	b5 = 0
	x = b4
	ac = b5
	ar = base.B2i32(b4 == b5)
	goto U
V:
	if ar != 0 {
		y = ac
		as = ar
		goto e
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(x)+16)))
	b6 = 514
	if aX&b6 != b6 {
		goto aT
	}
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(x)+18)))
	if dT == 1 {
		dU = *(*int32)(unsafe.Add(a, uint32(x)+8))
		y = dU
		as = aX
		goto e
	}
aT:
	aY = aX & 1
	if aY != 0 {
		y = ac
		as = aY
		goto e
	}
	aZ = aY
	goto W
X:
	b7 = 1
	m.StepsLeft = b - 1
	dW = Fn1677(m, x, b7)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == b7 {
		z = u
		A = v
		B = e
		C = x
		D = ac
		E = aZ
		F = Q
		G = w
		H = R
		J = p
		I = 4
		goto b
	}
	b8 = dW
	goto Y
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if a0 == 0 {
		goto a
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+16)))
	ca = 514
	at = b9
	S = a0
	au = base.B2i32(b9&ca != ca)
	goto aa
ab:
	if au != 0 {
		goto aU
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+18)))
	if d0 == 1 {
		d1 = *(*int32)(unsafe.Add(a, uint32(S)+8))
		av = d1
		goto af
	}
aU:
	if at&1 != 0 {
		goto a
	}
	goto ac
ad:
	cb = 1
	m.StepsLeft = b - 1
	d3 = Fn1677(m, S, cb)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == cb {
		z = u
		A = v
		B = at
		C = S
		D = y
		E = au
		F = Q
		G = w
		H = R
		J = p
		I = 5
		goto b
	}
	cc = d3
	goto ae
ag:
	if av == 0 {
		goto a
	}
	if y == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	d6 = Fn1871(m, y, av, w, v)
	a = m.M
	b = m.StepsLeft
	cd = 0
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(ce)+17)))
	a1 = base.B2i32(d7&144 == cd)
	ad = ce
	aw = base.I64_extend_i32_u(base.B2i32(d6 == cd))
	goto ah
ai:
	cf = d8
	goto aj
ak:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(o == 6) != 0 {
		goto aV
	}
aW:
	eE = m.G1
	if eE == 0 {
		goto a
	}
	goto al
aV:
	cg = 0
	ea = m.G1
	if ea == 2 {
		goto aX
	}
	T = ad
	a3 = aw
aY:
	eg = m.G1
	if eg == 2 {
		goto aZ
	}
	ci = cg
a0:
	en = m.G1
	eo = m.G1
	if eo != 0 {
		goto a1
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(T)+17)))
	cj = base.B2i32(ep&144 == 0)
a2:
	if cj != 0 {
		goto a3
	}
	ck = 1
a4:
	a2 = 0
	eq = m.G1
	if base.B2i32(eq == a2)|base.B2i32(ci == a2) != 0 {
		goto a5
	}
	cl = a2
a6:
	if cl != 0 {
		goto a7
	}
a8:
	es = m.G1
	if es == 0 {
		goto a9
	}
h:
	eD = m.G1
	if eD == 1 {
		z = a1
		A = v
		B = at
		C = ad
		D = y
		E = au
		F = Q
		G = w
		H = R
		J = aw
		I = 6
		goto b
	}
	goto aW
aX:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 12
	ee = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(ch)))
	eS = *(*int64)(unsafe.Add(a, uint32(ch)+4))
	T = ef
	a3 = eS
	goto aY
ba:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = 0
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = T
	*(*int64)(unsafe.Add(a, uint32(cm)+4)) = a3
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 12
	goto h
aZ:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	ci = em
	goto a0
a1:
	cj = cg
	goto a2
a3:
	ck = en
	goto a4
a5:
	cl = ck
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn1730(m, T)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		goto ba
	}
	goto a8
a9:
	et = 4
	*(*uint16)(unsafe.Add(a, uint32(T)+16)) = uint16(et)
	*(*int64)(unsafe.Add(a, uint32(T))) = a3
	goto h
am:
	eG = 4
	*(*uint16)(unsafe.Add(a, uint32(ad)+16)) = uint16(eG)
	*(*int64)(unsafe.Add(a, uint32(ad))) = aw
	goto a
an:
	m.G0 = r + 16
	goto ao
}
func Fn2668(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c6, c7, c8, c9, da, c, db, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, I, J, bW, K, bX int32
	var L, N, O, P, bY, Q, R, bv, bw, S, T, aY, U, V, W, dv int32
	var dw, dx, dy, dz, dA, dB, D, dC, dD, bZ, dE, bx, by, s, dF, b0 int32
	var t, E, dG, X, Y, bz, dH, dI, dJ, b1, dK, b2, b3, b4, f, i int32
	var o, k, p, u, b5, aZ, bA, Z, a0, a1, a2, b6, a3, b7, bB, dL int32
	var b8, b9, a4, l, q, dM, a5, a6, ca, cb, cc, cd, r, n, ce, x int32
	var bC, j, a7, a8, F, dN, dO, aa, dP, dQ, dR, a9, ba, bD, cf, bE int32
	var cg, dS, ch, bF, y, bG, z, dT, bb, ci, cj, ck, bH, dU, cl, cm int32
	var bc, dV, cn, co, cp, cq, dW, dX, bI, bJ, bK, cr, dY, dZ, cs, ct int32
	var cu, cv, bd, cw, d0, d1, bL, bM, bN, cx, d2, d3, cy, cz, be, d4 int32
	var d5, d6, cA, bf, cB, d7, cC, cD, cE, d8, cF, cG, d9, cH, h, bg int32
	var G, v, w, A, ea, cI, bh, g, eb, ec, ed, cJ, ee, cK, cL, cM int32
	var bi, ef, cN, eg, eh, bO, ei, ej, bj, ek, el, bk, em, en, cO, eo int32
	var bP, ep, eq, er, es, et, cP, cQ, cR, bQ, eu, ev, bl, ew, ex, B int32
	var C, ey, ez, bR, bm, bn, eA, cS, eB, eC, eD, eE, eF, bo, eG, eH int32
	var eI, eJ, bS, bT, ab, cT, eK, eL, eM, eN, eO, eP, eQ, cU, eR, eS int32
	var bU, bV, eT, cV, eU, eV, cW, eW, eX, eY, eZ, e0, e1, e2, bp, e3 int32
	var e4, e5, cX, e6, bq, e7, br, ac, ad, ae, af, ag, ah, e8, bs, cY int32
	var cZ, c0, bt, ai, aj, ak, al, am, an, ao, ap, e9, bu, c1, c2, c3 int32
	var H, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE int32
	var aF, fa, fb, fc, c4, c5, fd, aG, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, fe, ff, fg, fh, fi, fj, d int32
	var fk, fl, fm int32
	_, _ = eq, es
	e = 0
	c6 = m.G1
	if c6 == 2 {
		goto p
	}
	I = l0
	J = l1
	bW = e
	K = e
	bX = e
	L = e
	N = e
	O = e
	P = e
	bY = e
	Q = e
	R = e
	bv = e
	bw = e
	S = e
	T = e
	aY = e
	U = e
	V = e
	W = e
q:
	dv = m.G1
	if dv == 2 {
		goto r
	}
	D = e
s:
	dC = m.G1
	if dC == 0 {
		goto t
	}
	bx = bW
	by = bX
	s = bY
u:
	dF = m.G1
	if dF == 0 {
		goto v
	}
	t = bx
	E = by
w:
	dG = m.G1
	if dG == 0 {
		goto x
	}
	b2 = K
	b3 = E
	b4 = L
	f = Q
	i = R
	o = bv
	k = bw
	p = aY
	u = U
y:
	b5 = t
	aZ = b2
	bA = b3
	Z = b4
	a0 = N
	a1 = O
	a2 = P
	b6 = S
	a3 = T
	b7 = V
	bB = W
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = m.G1
	if dL == 0 {
		goto A
	}
	a4 = b5
	l = b6
	q = b7
B:
	dM = m.G1
	if dM == 0 {
		goto C
	}
	cb = a4
	cc = bA
	cd = a2
	r = a3
	n = bB
D:
	ce = cb
	x = aZ
	bC = cc
	j = Z
	a7 = a0
	a8 = a1
	F = cd
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = m.G1
	if dN == 0 {
		goto F
	}
	aa = ce
G:
	dP = m.G1
	if dP == 0 {
		goto H
	}
	h = aa
	bg = x
	G = bC
	v = a7
	w = a8
	A = F
I:
	ea = m.G1
	if ea == 0 {
		goto J
	}
	bh = bg
	g = j
K:
	eb = m.G1
	if eb == 0 {
		goto L
	}
	bi = bh
M:
	ef = m.G1
	cN = 0
	if base.B2i32(ef == cN)|base.B2i32(D == cN) != 0 {
		goto N
	}
O:
	eh = m.G1
	if eh == 0 {
		B = bi
		C = g
		goto b
	}
	bO = bi
h:
	ei = m.G1
	if ei == 0 {
		goto P
	}
	bj = bO
Q:
	ek = m.G1
	if ek == 0 {
		goto R
	}
	bk = bj
S:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(D == 1) != 0 {
		goto T
	}
	bP = g
U:
	ep = m.G1
	if ep == 0 {
		goto V
	}
	cQ = bk
W:
	cR = cQ
	bQ = bP
X:
	eu = m.G1
	if eu == 0 {
		goto Y
	}
	bl = cR
Z:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(D == 2) != 0 {
		goto aa
	}
ab:
	B = bl
	C = bQ
b:
	ey = m.G1
	if ey == 0 {
		goto ac
	}
	bm = h
	bn = G
ad:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(D == 3) != 0 {
		goto ae
	}
	bq = bm
af:
	e7 = m.G1
	if e7 == 0 {
		goto ag
	}
	br = bq
	ac = B
	ad = bn
	ae = C
	af = v
	ag = w
	ah = A
d:
	e8 = m.G1
	if e8 == 0 {
		goto ah
	}
	cZ = br
	c0 = ah
ai:
	bt = cZ
	ai = ac
	aj = ad
	ak = ae
	al = af
	am = ag
	an = c0
	ao = r
	ap = n
e:
	e9 = m.G1
	if e9 == 0 {
		goto aj
	}
	c2 = bt
	c3 = ak
ak:
	H = c2
	aq = ai
	ar = aj
	as = c3
	at = al
	au = am
	av = an
	aw = f
	ax = i
	ay = o
	az = k
	aA = l
	aB = ao
	aC = p
	aD = u
	aE = q
	aF = ap
c:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(D == 4) != 0 {
		goto al
	}
am:
	fc = m.G1
	if fc != 0 {
		goto an
	}
	c4 = 0
ao:
	c5 = c4
ap:
	fd = m.G1
	if fd == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 80
	da = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(c)))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	de = *(*int32)(unsafe.Add(a, uint32(c)+16))
	df = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	di = *(*int32)(unsafe.Add(a, uint32(c)+32))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+44))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	do = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dt = *(*int32)(unsafe.Add(a, uint32(c)+76))
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = db
	J = du
	bW = dc
	K = dd
	bX = de
	L = df
	N = dg
	O = di
	P = dh
	bY = dj
	Q = dk
	R = dl
	bv = dm
	bw = dn
	S = do
	T = dt
	aY = dp
	U = dq
	V = dr
	W = ds
	goto q
a:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = aX
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aK
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aT
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aW
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aS
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 80
	m.StepsLeft = b
	return 0
r:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	D = dB
	goto s
t:
	dD = m.G0
	bZ = dD - 16
	m.G0 = bZ
	dE = int32(*(*uint16)(unsafe.Add(a, uint32(J)+6)))
	bx = 1
	by = dE & 1056
	s = bZ
	goto u
v:
	if by != 0 {
		c5 = bx
		goto ap
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(J)+24))
	t = b0
	E = base.B2i32(b0 == 0)
	goto w
x:
	if E != 0 {
		H = t
		aq = K
		ar = E
		as = L
		at = N
		au = O
		av = P
		aw = Q
		ax = R
		ay = bv
		az = bw
		aA = S
		aB = T
		aC = aY
		aD = U
		aE = V
		aF = W
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(I)+24))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	if Y == 0 {
		H = t
		aq = K
		ar = E
		as = L
		at = N
		au = O
		av = P
		aw = Q
		ax = R
		ay = X
		az = Y
		aA = S
		aB = T
		aC = aY
		aD = U
		aE = V
		aF = W
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if bz < 2 {
		H = t
		aq = K
		ar = E
		as = L
		at = N
		au = O
		av = P
		aw = Q
		ax = R
		ay = X
		az = Y
		aA = S
		aB = T
		aC = bz
		aD = U
		aE = V
		aF = W
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(I)))
	dI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	b1 = dI + dJ*12
	dK = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = t + 16
	b3 = b1
	b4 = 1
	f = dK
	i = dH
	o = X
	k = Y
	p = bz
	u = t + 8
	goto y
A:
	b8 = u + Z*48
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+13)))
	a4 = base.B2i32(b9&2048 == 0)
	l = b8
	q = b9
	goto B
C:
	if a4 != 0 {
		bt = a4
		ai = aZ
		aj = bA
		ak = Z
		al = a0
		am = a1
		an = a2
		ao = a3
		ap = bB
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+40))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ca = base.B2i32(a6 <= 0)
	if a6 <= 0 {
		bt = a5
		ai = aZ
		aj = ca
		ak = Z
		al = a0
		am = a1
		an = a2
		ao = a3
		ap = a6
		goto e
	}
	cb = a5
	cc = ca
	cd = 0
	r = a5 + 4
	n = a6
	goto D
F:
	dO = *(*int32)(unsafe.Add(a, uint32(r+F<<2)))
	aa = dO
	goto G
H:
	if aa == 0 {
		goto ar
	}
	dR = base.B2i32(f == 0)
	if f == 0 {
		br = aa
		ac = x
		ad = dR
		ae = j
		af = a7
		ag = a8
		ah = F
		goto d
	}
	a9 = aa
	ba = f
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if bD == cf {
		goto at
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+uint32(_consts[43]))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[43]))))
	dS = base.B2i32(bE != cg)
	if bE != cg {
		br = a9
		ac = x
		ad = ba
		ae = j
		af = dS
		ag = bE
		ah = F
		goto d
	}
au:
	ch = 1
	a9 = a9 + ch
	ba = ba + ch
	goto as
i:
	bF = x
	y = 1
	bG = 0
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(bF)))
	if z == 0 {
		goto j
	}
	dT = int32(*(*int16)(unsafe.Add(a, uint32(z)+34)))
	if dT <= 0 {
		goto j
	}
	bb = 0
	if f == bb {
		bc = bb
		goto k
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ci == 0 {
		bc = bb
		goto k
	}
	cj = ci
	ck = bb
	bH = f + 1
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(cj&255)+uint32(_consts[43]))))
	cl = dU + ck
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if cm != 0 {
		cj = cm
		ck = cl
		bH = bH + 1
		goto aw
	}
	bc = cl
k:
	dV = int32(*(*uint16)(unsafe.Add(a, uint32(z)+34)))
	cn = bc & 255
	co = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(z+bc&15)+64)))
	cq = co + cp*12
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(cq)+7)))
	if cn != dW {
		goto l
	}
	dX = *(*int32)(unsafe.Add(a, uint32(cq)))
	bI = dX
	bJ = f
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if bK == cr {
		goto ay
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[43]))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+uint32(_consts[43]))))
	if dY != dZ {
		goto l
	}
az:
	cs = 1
	bI = bI + cs
	bJ = bJ + cs
	goto ax
ar:
	dQ = base.B2i32(f == 0)
	if f == 0 {
		goto i
	}
	br = dQ
	ac = x
	ad = bC
	ae = j
	af = a7
	ag = a8
	ah = F
	goto d
at:
	if bD != 0 {
		goto au
	}
	goto i
aA:
	if z != k {
		goto aB
	}
aC:
	cC = int32(uint32(q)>>13) & 1
	cD = *(*int32)(unsafe.Add(a, uint32(i)+268))
	if cD != 0 {
		goto aD
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(i)+276))
	cF = d8
	cG = 16921536
aE:
	d9 = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(o)+20))
	h = cH
	bg = base.B2i32(cH == 0)
	G = cC
	v = cG
	w = d9
	A = bf
	goto I
f:
	goto aA
m:
	cA = 1
	bF = bF + 48
	y = y + cA
	bG = bG + cA
	goto av
j:
	d6 = base.B2i32(uint32(j) <= uint32(y))
	if uint32(j) <= uint32(y) {
		bf = d6
		goto f
	}
	goto m
aF:
	d4 = base.B2i32(0 <= be)
	if 0 <= be {
		bf = d4
		goto f
	}
	d5 = base.B2i32(uint32(y) < uint32(j))
	if uint32(y) < uint32(j) {
		goto m
	}
	bf = d5
	goto f
g:
	goto aF
l:
	ct = 1
	cu = base.I32_extend16_s(dV)
	if cu <= ct {
		goto aG
	}
	cv = cu
aH:
	bd = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = co + bd*12
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(cw)+7)))
	if d0 != cn {
		goto n
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(cw)))
	bL = d1
	bM = f
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	if bN == cx {
		goto aK
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+uint32(_consts[43]))))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(cx)+uint32(_consts[43]))))
	if d2 != d3 {
		goto n
	}
aL:
	cy = 1
	bL = bL + cy
	bM = bM + cy
	goto aJ
ay:
	if bK != 0 {
		goto az
	}
	be = cp
	goto g
aG:
	cv = ct
	goto aH
aM:
	be = -1
	goto g
n:
	cz = bd + 1
	if cz != cv {
		bd = cz
		goto aI
	}
	goto aM
aK:
	if bN != 0 {
		goto aL
	}
	be = bd
	goto g
aB:
	cB = *(*int32)(unsafe.Add(a, uint32(l)+8))
	d7 = base.B2i32(k != cB)
	if k != cB {
		bt = d7
		ai = x
		aj = y
		ak = j
		al = z
		am = bG
		an = bf
		ao = r
		ap = n
		goto e
	}
	goto aC
aD:
	if cC != 0 {
		goto aN
	}
	cE = 16915800
aO:
	cF = cD
	cG = cE
	goto aE
aN:
	cE = 16915792
	goto aO
J:
	if bg != 0 {
		B = bg
		C = j
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	bh = base.B2i32(cI == 0)
	g = cI
	goto K
L:
	if bh != 0 {
		bO = bh
		goto h
	}
	ec = *(*int32)(unsafe.Add(a, uint32(g)+380))
	if uint32(ec) <= uint32(h) {
		goto aP
	}
	ed = *(*int32)(unsafe.Add(a, uint32(g)+372))
	if uint32(ed) <= uint32(h) {
		goto aQ
	}
	ee = *(*int32)(unsafe.Add(a, uint32(g)+376))
	if !(uint32(h) < uint32(ee)) {
		cK = *(*int32)(unsafe.Add(a, uint32(g)+360))
		*(*int32)(unsafe.Add(a, uint32(h))) = cK
		*(*int32)(unsafe.Add(a, uint32(g)+360)) = h
		B = cK
		C = g
		goto b
	}
aP:
	cL = *(*int32)(unsafe.Add(a, uint32(g)+552))
	cM = base.B2i32(cL == 0)
	if cL == 0 {
		bO = cM
		goto h
	}
	bi = cM
	goto M
aQ:
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+368))
	*(*int32)(unsafe.Add(a, uint32(h))) = cJ
	*(*int32)(unsafe.Add(a, uint32(g)+368)) = h
	B = cJ
	C = g
	goto b
N:
	m.StepsLeft = b - 1
	Fn1663(m, g, h)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		aG = h
		aH = bi
		aI = G
		aJ = g
		aK = v
		aL = w
		aM = A
		aN = f
		aO = i
		aP = o
		aQ = k
		aR = l
		aS = r
		aT = p
		aU = u
		aV = q
		aW = n
		aX = 0
		goto a
	}
	goto O
P:
	ej = *(*int32)(unsafe.Add(a, _consts[27]))
	bj = base.B2i32(ej == 0)
	goto Q
R:
	if bj != 0 {
		cR = bj
		bQ = g
		goto X
	}
	el = *(*int32)(unsafe.Add(a, _consts[35]))
	bk = el
	goto S
T:
	m.StepsLeft = b - 1
	en = m.T0[bk].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	cO = 1
	eo = m.G1
	if eo == cO {
		aG = h
		aH = bk
		aI = G
		aJ = g
		aK = v
		aL = w
		aM = A
		aN = f
		aO = i
		aP = o
		aQ = k
		aR = l
		aS = r
		aT = p
		aU = u
		aV = q
		aW = n
		aX = cO
		goto a
	}
	bP = en
	goto U
V:
	eq = 18699368
	er = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = er - bP
	es = 18699404
	et = *(*int32)(unsafe.Add(a, _consts[37]))
	cP = et - 1
	*(*int32)(unsafe.Add(a, _consts[37])) = cP
	cQ = cP
	goto W
Y:
	ev = *(*int32)(unsafe.Add(a, _consts[39]))
	bl = ev
	goto Z
aa:
	m.StepsLeft = b - 1
	m.T0[bl].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		aG = h
		aH = bl
		aI = G
		aJ = bQ
		aK = v
		aL = w
		aM = A
		aN = f
		aO = i
		aP = o
		aQ = k
		aR = l
		aS = r
		aT = p
		aU = u
		aV = q
		aW = n
		aX = 2
		goto a
	}
	goto ab
ac:
	ez = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = v
	if G != 0 {
		goto aR
	}
	bR = 16872115
aS:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	bm = ez
	bn = bR
	goto ad
aR:
	bR = 16924447
	goto aS
ae:
	cS = 0
	eB = m.G1
	if eB == 2 {
		goto aT
	}
	bS = bm
	bT = 16813169
	ab = s
	cT = cS
aU:
	eK = m.G1
	if eK == 2 {
		goto aV
	}
	cU = cS
aW:
	eR = m.G1
	if eR == 0 {
		goto aX
	}
	bV = cT
aY:
	eT = m.G1
	cV = 0
	if base.B2i32(eT == cV)|base.B2i32(cU == cV) != 0 {
		goto aZ
	}
	cW = ab
a0:
	eW = m.G1
	if eW == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	e6 = m.G1
	if e6 == 1 {
		aG = bm
		aH = B
		aI = bn
		aJ = C
		aK = v
		aL = w
		aM = A
		aN = f
		aO = i
		aP = o
		aQ = k
		aR = l
		aS = r
		aT = p
		aU = u
		aV = q
		aW = n
		aX = 3
		goto a
	}
	bq = cX
	goto af
aT:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 16
	eF = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(bo)))
	eH = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	bS = eG
	bT = eH
	ab = eI
	cT = eJ
	goto aU
a2:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bS
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(bp)+12)) = bV
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	cX = 0
	goto o
aV:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	cU = eQ
	goto aW
aX:
	eS = m.G0
	bU = eS - 16
	m.G0 = bU
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = ab
	bV = bU
	goto aY
aZ:
	m.StepsLeft = b - 1
	eU = Fn1740(m, bS, bT, ab)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		goto a2
	}
	cW = eU
	goto a0
a1:
	m.G0 = bV + 16
	cX = cW
	goto o
ag:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bq
	H = bq
	aq = B
	ar = bn
	as = C
	at = v
	au = w
	av = A
	aw = f
	ax = i
	ay = o
	az = k
	aA = l
	aB = r
	aC = p
	aD = u
	aE = q
	aF = n
	goto c
ah:
	bs = ah + 1
	cY = base.B2i32(n != bs)
	if n != bs {
		ce = cY
		x = ac
		bC = ad
		j = ae
		a7 = af
		a8 = ag
		F = bs
		goto E
	}
	cZ = cY
	c0 = bs
	goto ai
aj:
	bu = ak + 1
	c1 = base.B2i32(p != bu)
	if p != bu {
		b5 = c1
		aZ = ai
		bA = aj
		Z = bu
		a0 = al
		a1 = am
		a2 = an
		b6 = l
		a3 = ao
		b7 = q
		bB = ap
		goto z
	}
	c2 = c1
	c3 = bu
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2516(m, I, J)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		aG = H
		aH = aq
		aI = ar
		aJ = as
		aK = at
		aL = au
		aM = av
		aN = aw
		aO = ax
		aP = ay
		aQ = az
		aR = aA
		aS = aB
		aT = aC
		aU = aD
		aV = aE
		aW = aF
		aX = 4
		goto a
	}
	goto am
an:
	c4 = H
	goto ao
aq:
	m.G0 = s + 16
	m.StepsLeft = b
	return c5
}
func Fn2970(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, b5, b6, b7, b8, b9, d, ca, cb, cc, cd, ce, cf, cg, ch, ci int32
	var cj, ck, cl, cm, cn, co, c, a5, a6, aa, a7, ab, v, a8, ac, a9 int32
	var w, ad, ae, ba, x, cp, cq, cr, cs, ct, cu, cv, q, cw, cx, bb int32
	var cy, bc, ax, cz, bd, cA, cB, ay, az, o, i, p, aA, cC, cD, l int32
	var y, cE, be, cF, bf, cG, cH, af, cI, bg, ag, cJ, cK, cL, bh, cM int32
	var ah, cN, bi, bj, bk, cO, bl, bm, bn, ai, cP, bo, bp, bq, br, bs int32
	var g, cQ, aB, aC, aD, r, cR, bt, bu, h, z, bv, bw, aE, aF, cS int32
	var aj, ak, cT, cU, cV, al, cW, bx, by, am, aG, an, cX, cY, bz, ao int32
	var bA, bB, bC, bD, bE, bF, bG, cZ, bH, ap, aq, ar, aH, aI, aJ, j int32
	var aK, aL, c0, bI, bJ, s, as, A, c1, bK, t, c2, B, aM, aN, C int32
	var bL, c3, D, bM, bN, c4, u, k, E, aO, F, c5, c6, G, c7, bO int32
	var c8, c9, da, aP, db, bP, bQ, dc, aQ, aR, dd, de, df, at, dg, bR int32
	var dh, bS, aS, n, bT, bU, di, aT, aU, bV, bW, dj, au, dk, dl, aV int32
	var dm, bX, H, dn, I, J, K, L, N, O, P, Q, R, S, T, U int32
	var do, dp, dq, dr, ds, dt, e, du, dv, dw int32
	var dx, V, W, bY, bZ, aW, b0, X, aX, aY, dy, b1, av, aZ, dz, b2 int64
	var Y, a0, a1, dA, b3, aw, a2, a3, b4, a4, Z int64
	f = 0
	b5 = m.G1
	if b5 == 2 {
		goto i
	}
	c = l0
	a5 = f
	a6 = f
	aa = f
	a7 = f
	ab = f
	v = f
	a8 = f
	ac = f
	a9 = f
	w = f
	ad = f
	ae = f
	ba = f
	x = f
	V = 0
j:
	cp = m.G1
	if cp == 2 {
		goto k
	}
	q = f
l:
	cw = m.G1
	if cw == 0 {
		goto m
	}
	ay = a5
	az = a6
	o = a7
	i = a8
	p = a9
	aA = ba
n:
	cC = m.G1
	if cC == 0 {
		goto o
	}
	l = ay
	y = az
p:
	cE = m.G1
	if y != 0 {
		goto q
	}
	be = 1
r:
	if be != 0 {
		goto s
	}
	ag = y
t:
	cJ = m.G1
	if cJ != 0 {
		goto u
	}
	W = base.I64_extend_i32_u(l)
v:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(q == 1) != 0 {
		goto w
	}
	ah = o
x:
	cN = m.G1
	if ah != 0 {
		goto y
	}
	bi = 1
z:
	if bi == 0 {
		bn = ag
		ai = ah
		bZ = W
		goto A
	}
	bj = ag
	bk = ah
	bY = W
B:
	cO = m.G1
	if cO == 0 {
		goto C
	}
	bn = bj
	ai = bk
	bZ = bY
A:
	cP = m.G1
	if cP == 0 {
		goto D
	}
	bq = bn
E:
	br = l
	bs = bq
	g = ai
	aW = bZ
F:
	cQ = m.G1
	if cQ == 0 {
		goto G
	}
	aC = bs
	aD = ab
	r = ac
H:
	cR = m.G1
	if cR == 0 {
		goto I
	}
	bt = br
	bu = aC
J:
	h = bt
	z = bu
	bv = aa
	bw = aD
	aE = ad
	aF = ae
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = m.G1
	if cS == 0 {
		goto L
	}
	aj = bv
	ak = bw
M:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(q == 2) != 0 {
		goto N
	}
	al = aj
O:
	cW = m.G1
	if cW == 0 {
		goto P
	}
	bB = h
	bC = z
	bD = al
	bE = ak
	bF = aE
	bG = aF
Q:
	cZ = m.G1
	if cZ == 0 {
		goto R
	}
	bH = bE
	ap = bF
	aq = bG
	ar = x
S:
	aH = bB
	aI = bC
	aJ = bD
	j = bH
	aK = v
	aL = w
	X = aW
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = m.G1
	if c0 == 0 {
		goto T
	}
	u = aH
	k = aI
	E = aJ
	aO = aK
	F = aL
	a2 = X
U:
	c5 = m.G1
	if c5 == 0 {
		goto V
	}
	G = aO
W:
	c7 = m.G1
	if G != 0 {
		goto X
	}
	bO = 1
Y:
	if bO != 0 {
		goto Z
	}
	bQ = G
aa:
	dc = m.G1
	if dc == 0 {
		goto ab
	}
	aR = F
	a3 = a2
ac:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(q == 4) != 0 {
		goto ad
	}
	at = u
ae:
	dg = m.G1
	if dg == 0 {
		goto af
	}
ag:
	bR = at
ah:
	dh = m.G1
	if dh == 0 {
		goto ai
	}
	au = j
e:
	dk = m.G1
	if dk == 0 {
		goto aj
	}
	aV = au
f:
	dm = m.G1
	if dm == 0 {
		goto ak
	}
	bX = r
al:
	H = bX
b:
	dn = m.G1
	if dn == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 68
	b9 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dx = *(*int64)(unsafe.Add(a, uint32(d)+24))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+32))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+36))
	cg = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+48))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+56))
	cl = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	co = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c = ca
	a5 = cb
	a6 = co
	aa = cn
	a7 = cc
	ab = cd
	v = cg
	a8 = ce
	ac = cf
	a9 = ch
	w = ci
	ad = cj
	ae = ck
	ba = cl
	x = cm
	V = dx
	goto j
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = U
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = T
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 68
	m.StepsLeft = b
	return 0
k:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	q = cv
	goto l
m:
	cx = m.G0
	bb = cx - 16
	m.G0 = bb
	cy = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = *(*int32)(unsafe.Add(a, uint32(cy)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if ax != 0 {
		goto an
	}
	bd = 0
ao:
	cA = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	ay = bc
	az = ax
	o = cB
	i = bd
	p = bb
	aA = cA
	goto n
an:
	cz = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	bd = cz
	goto ao
o:
	if o != 0 {
		br = ay
		bs = az
		g = o
		aW = V
		goto F
	}
	cD = *(*int32)(unsafe.Add(a, _consts[46]))
	l = i * 24
	y = cD
	goto p
q:
	be = cE
	goto r
s:
	cF = m.G1
	bf = 0
	if base.B2i32(cF == bf)|base.B2i32(q == bf) != 0 {
		goto ap
	}
	af = y
aq:
	cI = m.G1
	if af != 0 {
		goto ar
	}
	bg = 1
as:
	if bg == 0 {
		bj = af
		bk = o
		bY = V
		goto B
	}
	ag = af
	goto t
ap:
	m.StepsLeft = b - 1
	cG = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		I = l
		J = y
		K = aa
		L = o
		N = ab
		O = v
		P = ac
		Q = w
		R = ad
		S = ae
		T = x
		Z = V
		U = 0
		goto a
	}
	af = cG
	goto aq
ar:
	bg = cI
	goto as
u:
	W = V
	goto v
w:
	m.StepsLeft = b - 1
	cL = Fn1669(m, W)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cM = m.G1
	if cM == bh {
		I = l
		J = ag
		K = aa
		L = o
		N = ab
		O = v
		P = ac
		Q = w
		R = ad
		S = ae
		T = x
		Z = W
		U = bh
		goto a
	}
	ah = cL
	goto x
y:
	bi = cN
	goto z
C:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bl
	if l != 0 {
		goto at
	}
	bm = bl
au:
	H = bm
	goto b
at:
	bm = 7
	goto au
D:
	bo = 0
	bp = base.B2i32(l == bo)
	if bp == bo {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ai
	bq = bp
	goto E
av:
	base.MemoryFill(m, ai, int32(0), l)
	goto aw
G:
	aB = 0
	aC = base.B2i32(i <= aB)
	aD = aB
	r = aB
	goto H
I:
	if aC != 0 {
		au = aD
		goto e
	}
	bt = g + 8
	bu = 0
	goto J
L:
	aj = p + 12
	ak = p + 8
	goto M
N:
	m.StepsLeft = b - 1
	cU = Fn2981(m, c, z, aj, ak)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		I = h
		J = z
		K = aj
		L = g
		N = ak
		O = v
		P = r
		Q = w
		R = aE
		S = aF
		T = x
		Z = aW
		U = 2
		goto a
	}
	al = cU
	goto O
P:
	if al != 0 {
		goto ax
	}
	b0 = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = b0
	bx = 8
	by = h + bx
	*(*int64)(unsafe.Add(a, uint32(by))) = b0
	am = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(h-4))) = am
	aG = h - bx
	an = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(aG))) = an
	m.StepsLeft = b - 1
	cX = Fn2908(m, an, am, h, by)
	a = m.M
	b = m.StepsLeft
	if cX != 0 {
		goto ay
	}
az:
	bz = h + 24
	ao = z + 1
	bA = base.B2i32(ao < i)
	if ao < i {
		h = bz
		z = ao
		bv = bA
		bw = an
		aE = am
		aF = aG
		goto K
	}
	bB = bz
	bC = ao
	bD = bA
	bE = an
	bF = am
	bG = aG
	goto Q
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	H = al
	goto b
ay:
	cY = 1
	*(*uint8)(unsafe.Add(a, uint32(h+5))) = uint8(cY)
	goto az
R:
	bH = 0
	ap = i & 2147483646
	aq = g + 40
	ar = i & 1
	goto S
T:
	bI = -1
	bJ = 0
	if i != 1 {
		goto aA
	}
	aN = bJ
	C = bI
	a0 = X
aB:
	bL = g + aN*24
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+13)))
	if c3 != 0 {
		D = C
		aw = a0
		goto c
	}
	if 0 <= C {
		goto aC
	}
	b3 = a0
aD:
	D = aN
	aw = b3
c:
	if D < 0 {
		au = j
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+108))
	bN = j + 1
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	u = c4
	k = bN
	E = D
	aO = base.B2i32(bN < bM)
	F = bM
	a2 = aw
	goto U
aA:
	s = aq
	as = bJ
	A = bI
	aX = X
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(s-27))))
	if c1 != 0 {
		t = A
		av = aX
		goto g
	}
	if 0 <= A {
		goto aF
	}
	b1 = aX
aG:
	t = as
	av = b1
g:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(s-3))))
	if c2 != 0 {
		B = t
		Y = av
		goto h
	}
	if 0 <= t {
		goto aH
	}
	b2 = av
aI:
	B = as + 1
	Y = b2
h:
	aM = as + 2
	if ap != aM {
		s = s + 48
		as = aM
		A = B
		aX = Y
		goto aE
	}
	if ar == 0 {
		D = B
		aw = Y
		goto c
	}
	aN = aM
	C = B
	a0 = Y
	goto aB
aF:
	bK = 24
	aY = *(*int64)(unsafe.Add(a, uint32(s-bK)))
	dy = *(*int64)(unsafe.Add(a, uint32(g+A*bK)+16))
	if dy <= aY {
		t = A
		av = aY
		goto g
	}
	b1 = aY
	goto aG
aH:
	aZ = *(*int64)(unsafe.Add(a, uint32(s)))
	dz = *(*int64)(unsafe.Add(a, uint32(g+t*24)+16))
	if dz <= aZ {
		B = t
		Y = aZ
		goto h
	}
	b2 = aZ
	goto aI
aC:
	a1 = *(*int64)(unsafe.Add(a, uint32(bL)+16))
	dA = *(*int64)(unsafe.Add(a, uint32(g+C*24)+16))
	if dA <= a1 {
		D = C
		aw = a1
		goto c
	}
	b3 = a1
	goto aD
V:
	if aO != 0 {
		bR = u
		goto ah
	}
	c6 = *(*int32)(unsafe.Add(a, _consts[46]))
	G = c6
	goto W
X:
	bO = c7
	goto Y
Z:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(q == 3) != 0 {
		goto aJ
	}
	aP = G
aK:
	db = m.G1
	if aP != 0 {
		goto aL
	}
	bP = 1
aM:
	if bP == 0 {
		aV = j
		goto f
	}
	bQ = aP
	goto aa
aJ:
	m.StepsLeft = b - 1
	c9 = Fn1668(m)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		I = u
		J = k
		K = E
		L = g
		N = j
		O = G
		P = r
		Q = F
		R = ap
		S = aq
		T = ar
		Z = a2
		U = 3
		goto a
	}
	aP = c9
	goto aK
aL:
	bP = db
	goto aM
ab:
	if F != 0 {
		goto aN
	}
	aQ = 32
aO:
	aR = aQ
	a3 = base.I64_extend_i32_u(aQ * 12)
	goto ac
aN:
	aQ = F << 1
	goto aO
ad:
	m.StepsLeft = b - 1
	de = Fn1672(m, u, a3)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		I = u
		J = k
		K = E
		L = g
		N = j
		O = bQ
		P = r
		Q = aR
		R = ap
		S = aq
		T = ar
		Z = a3
		U = 4
		goto a
	}
	at = de
	goto ae
af:
	if at == 0 {
		aV = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = at
	goto ag
ai:
	bS = 12
	aS = k*bS + bR
	*(*int32)(unsafe.Add(a, uint32(aS-bS))) = E
	n = g + E*24
	b4 = *(*int64)(unsafe.Add(a, uint32(n)+16))
	bT = 2147483647
	*(*int32)(unsafe.Add(a, uint32(aS-4))) = base.I32_wrap_i64(b4) & bT
	a4 = int64(uint64(b4) >> 32)
	bU = base.I32_wrap_i64(a4) & bT
	*(*int32)(unsafe.Add(a, uint32(aS-8))) = bU
	if aA <= bU {
		goto aP
	}
	di = *(*int32)(unsafe.Add(a, uint32(n)))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aU = n + 8
	m.StepsLeft = b - 1
	bV = Fn2908(m, di, aT, aU, n+16)
	a = m.M
	b = m.StepsLeft
	bW = base.B2i32(bV == 0)
	if bV == 0 {
		aH = n
		aI = k
		aJ = bW
		j = k
		aK = aU
		aL = aT
		X = a4
		goto d
	}
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+13)) = uint8(dj)
	aH = n
	aI = k
	aJ = bW
	j = k
	aK = aU
	aL = aT
	X = a4
	goto d
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = k
	H = 267
	goto b
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = au
	dl = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dl & -9
	H = r
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aV
	bX = 7
	goto al
am:
	m.G0 = p + 16
	m.StepsLeft = b
	return H
}
func Fn3865(m *base.Module, l0 int32) int32 {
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
	cw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(A)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	e = cv
	Q = cw
	R = cx
	S = cB
	bE = cy
	g = cz
	d = cA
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
	cN = base.B2i32(U == 17966032)
	if U == 17966032 {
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
	Fn4019(m, s, 17966032)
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
	bR = base.B2i32(V == 17966264)
	if V == 17966264 {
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
	Fn4019(m, E, 17966264)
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
	do = Fn8637(m, ay, bo, bp, bq, 10, bX)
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
	if aB == 17966328 {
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
	Fn4019(m, aA, 17966328)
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
	em = Fn8637(m, aJ, by, bz, bA, 10, bB)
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
	Fn4020(m, O, 16823649)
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
	Fn3993(m, aW, 16823612, 0)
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
	Fn4020(m, P, 16823592)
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
	Fn3993(m, a4, 16823556, 0)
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
	Fn4020(m, at, 16778307)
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
func Fn4077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, db, dc, dd, de, df, z, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var c, A, i, bX, bY, bZ, ab, ac, ad, dp, dq, dr, ds, dt, du, dv int32
	var f, dw, dx, b0, b1, P, ae, dy, b2, bd, dz, b3, be, dA, bf, F int32
	var g, dB, b4, dC, G, b5, dD, K, Q, b6, dE, af, H, R, ag, dF int32
	var b7, b8, dG, dH, L, ah, b9, dI, bg, bh, S, ca, dJ, T, ai, aj int32
	var ak, al, am, dK, cb, dL, dM, dN, dO, dP, cc, dQ, dR, an, bi, dS int32
	var dT, dU, dV, dW, dX, dY, dZ, cd, bj, ce, d0, d1, cf, d2, d3, d4 int32
	var d5, d6, d7, d8, cg, d9, ea, eb, ch, ec, bk, ed, U, ao, ap, aq int32
	var ar, as, at, ee, bl, ef, eg, V, au, av, aw, ax, ay, az, eh, ci int32
	var ei, ej, bm, bn, bo, aA, bp, bq, aB, ek, cj, ck, cl, br, u, e int32
	var aC, v, w, el, em, en, W, aD, eo, ep, eq, er, cm, C, es, y int32
	var et, eu, ev, aE, ew, ex, ey, cn, co, ez, I, eA, bs, aF, bt, eB int32
	var eC, N, O, x, d, s, h, t, eD, bu, X, eE, aG, eF, eG, eH int32
	var eI, cp, aH, eJ, eK, cq, eL, cr, Y, eM, bv, eN, eO, eP, eQ, eR int32
	var cs, eS, eT, bw, ct, eU, bx, eV, eW, eX, eY, eZ, e0, e1, e2, cu int32
	var e3, e4, by, e5, cv, e6, e7, bz, e8, e9, fa, fb, fc, fd, cw, fe int32
	var ff, fg, cx, fh, aI, fi, bA, fj, fk, fl, fm, fn, aJ, fo, fp, fq int32
	var fr, bB, aK, bC, cy, fs, ft, fu, fv, fw, fx, fy, bD, fz, fA, aL int32
	var fB, fC, aM, fD, cz, cA, fE, fF, Z, fG, fH, fI, bE, bF, fJ, fK int32
	var cB, fL, cC, fM, cD, cE, cF, cG, fN, fO, fP, fQ, fR, fS, aN, fT int32
	var fU, fV, cH, fW, D, fX, aO, fY, aP, fZ, bG, f0, f1, f2, f3, f4 int32
	var cI, f5, f6, aQ, cJ, f7, f8, f9, ga, gb, gc, gd, cK, ge, cL, J int32
	var cM, gf, gg, gh, cN, gi, gj, bH, gk, cO, gl, gm, gn, gp, gq, gr int32
	var gs, cP, gt, gu, gv, cQ, gw, aa, gx, aR, gy, aS, gz, cR, gA, gB int32
	var gC, gD, gE, aT, gF, gG, gH, gI, bI, bJ, aU, cS, gJ, gK, gL, gM int32
	var gN, gO, gP, cT, gQ, gR, bK, bL, gS, cU, gT, gU, gV, gW, gX, gY int32
	var gZ, g0, g1, aV, g2, g3, g4, g5, bM, g6, g7, cV, g8, g9, ha, hb int32
	var hc, aW, hd, he, hf, hg, bN, bO, aX, cW, hh, hi, hj, hk, hl, hm int32
	var hn, cX, ho, hp, bP, bQ, hq, cY, hr, hs, ht, hu, hv, hw, hx, hy int32
	var hz, aY, hA, hB, hC, hD, aZ, a0, hE, a1, hF, hG, hH, hI, hJ, hK int32
	var cZ, hL, hM, a2, bR, hN, hO, hP, hQ, hR, hS, hT, hU, c0, c1, hV int32
	var hW, c2, hX, hY, hZ, h0, h1, h2, h3, c3, h4, h5, h6, c4, h7, c5 int32
	var h8, h9, a3, ia, ib, ic, id, ie, ig, bS, ih, ii, ij, a4, bT, a5 int32
	var ik, il, im, in, io, ip, iq, bU, ir, c6, is, it, iu, c7, iv, iw int32
	var c8, ix, iy, iz, iA, iB, iC, bV, iD, iE, iF, c9, iG, da, iH, a6 int32
	var a7, a8, a9, ba, bb, bc, iI, iJ, bW, iK, iL, iM, j, k, l, n int32
	var o, p, q, r, iN, iO, iP, iQ, iR, iS, B, iT, iU, iV int32
	_, _, _ = gT, hr, iu
	E = 0
	db = m.G1
	if db == 2 {
		goto u
	}
	c = l0
	A = l1
	i = l2
	bX = E
	bY = E
	bZ = E
	ab = E
	ac = E
	ad = E
v:
	dp = m.G1
	if dp == 2 {
		goto w
	}
	f = E
x:
	dw = m.G1
	if dw == 0 {
		goto y
	}
	bf = bX
	F = bY
	g = bZ
z:
	dB = m.G1
	if dB == 0 {
		goto A
	}
	T = c
	ai = A
	aj = bf
	ak = ab
	al = ac
	am = ad
B:
	dK = m.G1
	cb = 0
	if base.B2i32(dK == cb)|base.B2i32(f == cb) != 0 {
		goto C
	}
	bk = F
D:
	ed = m.G1
	if ed == 0 {
		N = T
		O = ai
		x = aj
		d = bk
		s = ak
		h = al
		t = am
		goto b
	}
	U = T
	ao = ai
	ap = aj
	aq = bk
	ar = ak
	as = al
	at = am
e:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
F:
	eg = m.G1
	if eg == 0 {
		goto G
	}
	V = U
	au = ao
	av = ap
	aw = aq
	ax = ar
	ay = as
	az = at
f:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
I:
	ej = m.G1
	if ej == 0 {
		goto J
	}
	bm = V
	bn = au
	bo = av
	aA = aw
	bp = ax
	bq = ay
	aB = az
g:
	ek = m.G1
	if ek == 0 {
		goto K
	}
	cj = bo
	ck = aA
L:
	cl = bm
	br = bn
	u = cj
	e = ck
	aC = bp
	v = bq
	w = aB
M:
	el = m.G1
	if el == 0 {
		goto N
	}
	W = cl
	aD = br
O:
	eo = m.G1
	if eo|aD != 0 {
		goto P
	}
	C = e >> 1
Q:
	es = m.G1
	if es != 0 {
		goto R
	}
	y = g + 24
S:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(f == 4) != 0 {
		goto T
	}
	aE = W
U:
	ew = m.G1
	if ew == 0 {
		goto V
	}
	aF = aE
	bt = C
W:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 5) != 0 {
		goto X
	}
Y:
	N = aF
	O = bt
	x = u
	d = e
	s = y
	h = v
	t = w
b:
	eD = m.G1
	if eD == 0 {
		goto Z
	}
	bu = N
	X = O
aa:
	eE = m.G1
	if eE == 0 {
		goto ab
	}
	aG = bu
ac:
	eF = m.G1
	if eF|aG != 0 {
		goto ad
	}
	aH = d >> 1
ae:
	eJ = m.G1
	if eJ == 0 {
		goto af
	}
	cr = aH
ag:
	Y = cr
ah:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(f == 7) != 0 {
		goto ai
	}
	aI = X
aj:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
	D = Y
al:
	fX = m.G1
	if fX != 0 {
		goto am
	}
	aO = base.B2i32(x == 2)
an:
	fY = m.G1
	if fY == 0 {
		goto ao
	}
	aP = aO
ap:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(f == 9) != 0 {
		goto aq
	}
	aa = aP
ar:
	gx = m.G1
	if gx != 0 {
		goto as
	}
	aR = base.B2i32(h == 2)
at:
	gy = m.G1
	if gy == 0 {
		goto au
	}
	aS = aR
av:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(f == 10) != 0 {
		goto aw
	}
ax:
	bM = aS
ay:
	g6 = m.G1
	if g6 == 0 {
		goto az
	}
aA:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(f == 11) != 0 {
		goto aB
	}
aC:
	aZ = aa
	a0 = bM
aD:
	hE = m.G1
	if hE == 0 {
		goto aE
	}
	a1 = D
aF:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(f == 12) != 0 {
		goto aG
	}
	c5 = a1
aH:
	h8 = m.G1
	if h8 == 0 {
		goto aI
	}
	a3 = c5
aJ:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(f == 13) != 0 {
		goto aK
	}
	da = a3
aL:
	iH = m.G1
	if iH == 0 {
		goto aM
	}
	a6 = da
	a7 = aZ
	a8 = a0
	a9 = d
	ba = s
	bb = h
	bc = t
d:
	iI = m.G1
	if iI == 0 {
		goto aN
	}
	bW = a6
aO:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(f == 14) != 0 {
		goto aP
	}
aQ:
	iM = m.G1
	if iM == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 36
	df = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(z)))
	dh = *(*int32)(unsafe.Add(a, uint32(z)+8))
	di = *(*int32)(unsafe.Add(a, uint32(z)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(z)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(z)+28))
	dn = *(*int32)(unsafe.Add(a, uint32(z)+32))
	do = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c = dg
	A = do
	i = dh
	bX = di
	bY = dj
	bZ = dk
	ab = dl
	ac = dm
	ad = dn
	goto v
a:
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iO))) = r
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR + 4
	iS = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = q
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 36
	m.StepsLeft = b
	return 0
w:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	f = dv
	goto x
y:
	dx = m.G0
	b0 = dx - 32
	m.G0 = b0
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
		goto aS
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if dy&8220 != 0 {
		goto aT
	}
	b3 = ae
aU:
	be = b3
aV:
	dA = *(*int32)(unsafe.Add(a, _consts[47]))
	bf = base.B2i32(be != dA)
	F = be
	g = b0
	goto z
h:
	switch i {
	case 0:
		P = 18725124
		goto c
	default:
	case 2:
		goto aW
	case 6:
		goto aX
	}
	if i&1 != 0 {
		goto aY
	}
	b1 = 18726620
aZ:
	P = b1
	goto c
aX:
	P = 18725120
	goto c
aW:
	P = 18725116
	goto c
aY:
	b1 = 18725052
	goto aZ
aS:
	be = 0
	goto aV
aT:
	b2 = ae
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b2+20)))
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(bd))))
	if dz&8220 != 0 {
		b2 = bd
		goto a0
	}
	b3 = bd
	goto aU
A:
	if bf == 0 {
		goto a1
	}
	dG = base.B2i32(c < 0)
	if c < 0 {
		V = c
		au = A
		av = dG
		aw = F
		ax = ab
		ay = ac
		az = ad
		goto f
	}
	if c == 0 {
		goto a2
	}
	dH = *(*int32)(unsafe.Add(a, uint32(A)))
	L = 1
	ah = dH
a3:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ah
	if uint32(c) <= uint32(L) {
		goto a4
	}
	b9 = L << 2
	dI = *(*int32)(unsafe.Add(a, uint32(b9+A)))
	bg = b9
	bh = dI
	S = L + 1
a5:
	ca = base.B2i32(c != S)
	if c != S {
		V = c
		au = ca
		av = ah
		aw = F
		ax = bg
		ay = bh
		az = S
		goto f
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[48]))
	T = dJ
	ai = ca
	aj = ah
	ak = bg
	al = bh
	am = S
	goto B
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = F
	b4 = 1
	dC = base.B2i32(c <= 0)
	if c <= 0 {
		U = c
		ao = A
		ap = b4
		aq = dC
		ar = ab
		as = ac
		at = ad
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = G
	b5 = 2
	if c != 1 {
		goto a6
	}
	K = b4
	Q = b5
a7:
	if uint32(c) <= uint32(K) {
		goto a8
	}
	b6 = K << 2
	dE = *(*int32)(unsafe.Add(a, uint32(b6+A)))
	af = b6
	H = K + 1
	R = dE
a9:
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
	dF = base.B2i32(c != 1)
	if c != 1 {
		bm = dF
		bn = ag
		bo = af
		aA = G
		bp = H
		bq = R
		aB = Q
		goto g
	}
	b7 = base.B2i32(G&1 == 0)
	if G&1 == 0 {
		bm = b7
		bn = ag
		bo = af
		aA = G
		bp = H
		bq = R
		aB = Q
		goto g
	}
	b8 = 2
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = b8
	cl = b7
	br = ag
	u = b8
	e = G
	aC = H
	v = R
	w = Q
	goto M
a6:
	dD = *(*int32)(unsafe.Add(a, uint32(A+4)))
	K = 2
	Q = dD
	goto a7
a8:
	af = K
	H = K
	R = b5
	goto a9
a2:
	L = 0
	ah = 2
	goto a3
a4:
	bg = L
	bh = 2
	S = L
	goto a5
C:
	dL = m.G1
	if dL == 2 {
		goto ba
	}
	an = F
	bi = T
bb:
	dS = m.G1
	dT = m.G1
	if dT == 2 {
		goto bc
	}
	cd = 0
bd:
	if base.B2i32(dS == 0)|base.B2i32(cd == 0) != 0 {
		goto be
	}
	cf = an
bf:
	d2 = m.G1
	if d2 == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ec = m.G1
	if ec == 1 {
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
	bk = ch
	goto D
ba:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 8
	dP = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(cc)))
	dR = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	an = dQ
	bi = dR
	goto bb
bh:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bj
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = an
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = bi
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 8
	ch = 0
	goto i
bc:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	cd = dZ
	goto bd
be:
	bj = 0
	ce = 1
	m.StepsLeft = b - 1
	d0 = Fn8538(m, an, bi, bj, ce, bj)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == ce {
		goto bh
	}
	cf = d0
	goto bf
bg:
	ch = cf
	goto i
E:
	bl = 1
	m.StepsLeft = b - 1
	Fn8601(m, U, bl, 3)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == bl {
		j = U
		k = ao
		l = ap
		n = aq
		o = ar
		p = as
		q = at
		r = bl
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ci = 2
	m.StepsLeft = b - 1
	Fn8601(m, V, 0, ci)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		j = V
		k = au
		l = av
		n = aw
		o = ax
		p = ay
		q = az
		r = ci
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cj = aA
	ck = aB
	goto L
N:
	em = base.B2i32(e == 2)
	if e == 2 {
		N = em
		O = br
		x = u
		d = e
		s = aC
		h = v
		t = w
		goto b
	}
	en = *(*int32)(unsafe.Add(a, _consts[49]))
	W = en
	aD = base.B2i32(e&1 == 0)
	goto O
P:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(f == 3) != 0 {
		goto bi
	}
	cm = aD
bj:
	C = cm
	goto Q
bi:
	m.StepsLeft = b - 1
	eq = Fn5901(m, e)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		j = W
		k = aD
		l = u
		n = e
		o = aC
		p = v
		q = w
		r = 3
		goto a
	}
	cm = eq
	goto bj
R:
	y = aC
	goto S
T:
	m.StepsLeft = b - 1
	eu = Fn7464(m, W, C, y)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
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
	aE = eu
	goto U
V:
	ex = base.B2i32(aE == 0)
	if aE == 0 {
		N = ex
		O = C
		x = u
		d = e
		s = y
		h = v
		t = w
		goto b
	}
	ey = base.B2i32(i == 0)
	if i == 0 {
		a6 = ey
		a7 = C
		a8 = u
		a9 = e
		ba = y
		bb = v
		bc = w
		goto d
	}
	cn = i & 3
	if cn != 0 {
		a6 = cn
		a7 = C
		a8 = u
		a9 = e
		ba = y
		bb = v
		bc = w
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(i)))
	ez = base.B2i32(co&31 != 1)
	if co&31 != 1 {
		a6 = ez
		a7 = C
		a8 = u
		a9 = e
		ba = y
		bb = v
		bc = w
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(i+4))) = I
	eA = base.B2i32(I == 0)
	if I == 0 {
		N = I
		O = eA
		x = u
		d = e
		s = y
		h = v
		t = w
		goto b
	}
	bs = I & 3
	if bs != 0 {
		N = I
		O = bs
		x = u
		d = e
		s = y
		h = v
		t = w
		goto b
	}
	aF = I
	bt = bs
	goto W
X:
	m.StepsLeft = b - 1
	Fn4467(m, i, aF)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		j = aF
		k = bt
		l = u
		n = e
		o = y
		p = v
		q = w
		r = 5
		goto a
	}
	goto Y
Z:
	bu = 16824291
	X = base.B2i32(d == 2)
	goto aa
ab:
	if X != 0 {
		Y = bu
		goto ah
	}
	aG = base.B2i32(d&1 == 0)
	goto ac
ad:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(f == 6) != 0 {
		goto bk
	}
	cp = aG
bl:
	aH = cp
	goto ae
bk:
	m.StepsLeft = b - 1
	eH = Fn5901(m, d)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		j = aG
		k = X
		l = x
		n = d
		o = s
		p = h
		q = t
		r = 6
		goto a
	}
	cp = eH
	goto bl
af:
	eK = *(*int32)(unsafe.Add(a, _consts[23]))
	if eK != 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 18890564
bm:
	if uint32(aH) <= 76 {
		goto bn
	}
	cq = 0
bo:
	eL = int32(*(*uint16)(unsafe.Add(a, uint32(cq<<1)+uint32(_consts[24]))))
	cr = eL + 18664880
	goto ag
bn:
	cq = aH
	goto bo
ai:
	bv = 0
	eN = m.G1
	if eN == 2 {
		goto bp
	}
	bw = bv
	ct = bv
bq:
	eU = m.G1
	if eU != 0 {
		goto br
	}
	bx = 0
bs:
	eV = m.G1
	eW = m.G1
	if eW == 2 {
		goto bt
	}
	cu = bv
bu:
	if base.B2i32(eV == 0)|base.B2i32(cu == 0) != 0 {
		goto bv
	}
	by = bw
bw:
	e5 = m.G1
	if e5 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fh = m.G1
	if fh == 1 {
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
	aI = cx
	goto aj
bp:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 8
	eR = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(cs)))
	eT = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	bw = eT
	ct = eS
	goto bq
by:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = bx
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = bw
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 8
	cx = 0
	goto j
br:
	bx = ct
	goto bs
bt:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	cu = e2
	goto bu
bv:
	m.StepsLeft = b - 1
	e3 = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto by
	}
	by = e3
	goto bw
bx:
	if by < 0 {
		bz = bx
		goto k
	}
	cv = by & 16777215
	e6 = *(*int32)(unsafe.Add(a, _consts[50]))
	if e6 <= cv {
		bz = 0
		goto k
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(cv<<4)+uint32(_consts[51])))
	bz = e7
k:
	cx = bz
	goto j
ak:
	bA = 0
	fj = m.G1
	if fj == 2 {
		goto bz
	}
	bB = Y
	aK = aI
	bC = bA
	cy = bA
bA:
	fs = m.G1
	if fs == 2 {
		goto bB
	}
	bD = bA
bC:
	fz = m.G1
	if fz == 0 {
		goto bD
	}
	aL = cy
bE:
	fB = m.G1
	if fB == 0 {
		goto bF
	}
	aM = bB
bG:
	fD = m.G1
	cz = 0
	if base.B2i32(fD == cz)|base.B2i32(bD == cz) != 0 {
		goto bH
	}
bI:
	fF = m.G1
	if fF == 0 {
		goto bJ
	}
	Z = aM
bK:
	fG = m.G1
	if fG == 0 {
		goto bL
	}
	bE = bC
	bF = aL
bM:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(bD == 1) != 0 {
		goto bN
	}
	cC = Z
bO:
	fM = m.G1
	if fM == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fW = m.G1
	if fW == 1 {
		j = Y
		k = aI
		l = x
		n = d
		o = s
		p = h
		q = t
		r = 8
		goto a
	}
	D = cH
	goto al
bz:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 16
	fn = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(fn)))
	fo = *(*int32)(unsafe.Add(a, uint32(aJ)))
	fp = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	bB = fo
	aK = fp
	bC = fr
	cy = fq
	goto bA
m:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = cG
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = cD
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = cE
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 16
	cH = 0
	goto l
bB:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	bD = fy
	goto bC
bD:
	fA = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	aL = base.B2i32(fA == 1)
	goto bE
bF:
	if aL != 0 {
		Z = bB
		goto bK
	}
	fC = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = fC
	goto bG
bH:
	cA = 0
	m.StepsLeft = b - 1
	Fn3993(m, aM, 16845613, cA)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		cD = aM
		cE = bC
		cF = aL
		cG = cA
		goto m
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	fH = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = b - 1
	fI = Fn9840(m, Z)
	a = m.M
	b = m.StepsLeft
	bE = fI
	bF = fH
	goto bM
bN:
	m.StepsLeft = b - 1
	fK = Fn7527(m, bF, Z, bE, aK)
	a = m.M
	b = m.StepsLeft
	cB = 1
	fL = m.G1
	if fL == cB {
		cD = Z
		cE = bE
		cF = bF
		cG = cB
		goto m
	}
	cC = fK
	goto bO
bP:
	cH = cC
	goto l
am:
	aO = aI
	goto an
ao:
	if aO != 0 {
		aZ = aO
		a0 = x
		goto aD
	}
	aP = g + 28
	goto ap
aq:
	bG = 0
	f0 = m.G1
	if f0 == 2 {
		goto bQ
	}
	aQ = aP
	cJ = bG
bR:
	f7 = m.G1
	if f7 == 2 {
		goto bS
	}
	cK = bG
bT:
	ge = m.G1
	if ge == 0 {
		goto bU
	}
	J = cJ
	cM = bG
bV:
	gf = m.G1
	if gf == 0 {
		goto bW
	}
bX:
	gh = m.G1
	cN = 0
	if base.B2i32(gh == cN)|base.B2i32(cK == cN) != 0 {
		goto bY
	}
	bH = J
bZ:
	gk = m.G1
	if gk == 0 {
		goto b0
	}
b1:
	cO = bH
b2:
	gl = m.G1
	if gl == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gw = m.G1
	if gw == 1 {
		j = D
		k = aP
		l = x
		n = d
		o = s
		p = h
		q = t
		r = 9
		goto a
	}
	aa = cQ
	goto ar
bQ:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 8
	f4 = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(f4)))
	f5 = *(*int32)(unsafe.Add(a, uint32(cI)))
	f6 = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	aQ = f5
	cJ = f6
	goto bR
b4:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = 0
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = aQ
	*(*int32)(unsafe.Add(a, uint32(cP)+4)) = J
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 8
	cQ = 0
	goto n
bS:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	cK = gd
	goto bT
bU:
	cL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	J = cL
	cM = base.B2i32(cL == 0)
	goto bV
bW:
	if cM != 0 {
		goto o
	}
	if J&3 != 0 {
		goto o
	}
	gg = *(*int32)(unsafe.Add(a, uint32(J)))
	if gg&31 == 5 {
		cO = J
		goto b2
	}
o:
	goto bX
bY:
	m.StepsLeft = b - 1
	gi = Fn6094(m, J, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		goto b4
	}
	bH = gi
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bH
	goto b1
b3:
	cQ = cO
	goto n
as:
	aR = x
	goto at
au:
	if aR != 0 {
		bM = aR
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	aS = g + 16
	goto av
aw:
	cR = 0
	gA = m.G1
	if gA == 2 {
		goto b5
	}
	bI = D
	bJ = 16996308
	aU = aS
	cS = cR
b6:
	gJ = m.G1
	if gJ == 2 {
		goto b7
	}
	cT = cR
b8:
	gQ = m.G1
	if gQ == 0 {
		goto b9
	}
	bL = cS
ca:
	gS = m.G1
	cU = 0
	if base.B2i32(gS == cU)|base.B2i32(cT == cU) != 0 {
		goto cb
	}
cc:
	gV = m.G1
	if gV == 0 {
		goto cd
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g5 = m.G1
	if g5 == 1 {
		j = D
		k = aa
		l = aS
		n = d
		o = s
		p = h
		q = t
		r = 10
		goto a
	}
	goto ax
b5:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 16
	gE = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(aT)))
	gG = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	bI = gF
	bJ = gG
	aU = gH
	cS = gI
	goto b6
ce:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = 0
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = bI
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bL
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 16
	goto p
b7:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 4
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	cT = gP
	goto b8
b9:
	gR = m.G0
	bK = gR - 16
	m.G0 = bK
	*(*int32)(unsafe.Add(a, uint32(bK)+12)) = aU
	bL = bK
	goto ca
cb:
	m.StepsLeft = b - 1
	gT = Fn7440(m, bI, bJ, aU)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		goto ce
	}
	goto cc
cd:
	m.G0 = bL + 16
	goto p
az:
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	goto aA
aB:
	cV = 0
	g8 = m.G1
	if g8 == 2 {
		goto cf
	}
	bN = D
	bO = 16997645
	aX = g
	cW = cV
cg:
	hh = m.G1
	if hh == 2 {
		goto ch
	}
	cX = cV
ci:
	ho = m.G1
	if ho == 0 {
		goto cj
	}
	bQ = cW
ck:
	hq = m.G1
	cY = 0
	if base.B2i32(hq == cY)|base.B2i32(cX == cY) != 0 {
		goto cl
	}
cm:
	ht = m.G1
	if ht == 0 {
		goto cn
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hD = m.G1
	if hD == 1 {
		j = D
		k = aa
		l = bM
		n = d
		o = s
		p = h
		q = t
		r = 11
		goto a
	}
	goto aC
cf:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 16
	hc = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(aW)))
	he = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	bN = hd
	bO = he
	aX = hf
	cW = hg
	goto cg
co:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = 0
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bN
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = bQ
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 16
	goto q
ch:
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk - 4
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	cX = hn
	goto ci
cj:
	hp = m.G0
	bP = hp - 16
	m.G0 = bP
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = aX
	bQ = bP
	goto ck
cl:
	m.StepsLeft = b - 1
	hr = Fn7440(m, bN, bO, aX)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
		goto co
	}
	goto cm
cn:
	m.G0 = bQ + 16
	goto q
aE:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = D
	a1 = g + 28
	goto aF
aG:
	hG = m.G1
	if hG == 2 {
		goto cp
	}
	a2 = 1
	bR = a1
cq:
	hN = m.G1
	hO = m.G1
	if hO == 2 {
		goto cr
	}
	c0 = 0
cs:
	if base.B2i32(hN == 0)|base.B2i32(c0 == 0) != 0 {
		goto ct
	}
	c2 = a2
cu:
	hX = m.G1
	if hX == 0 {
		goto cv
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	h7 = m.G1
	if h7 == 1 {
		j = a1
		k = aZ
		l = a0
		n = d
		o = s
		p = h
		q = t
		r = 12
		goto a
	}
	c5 = c4
	goto aH
cp:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 8
	hK = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(cZ)))
	hM = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	a2 = hL
	bR = hM
	goto cq
cw:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = c1
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = a2
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = bR
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 8
	c4 = 0
	goto r
cr:
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR - 4
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	c0 = hU
	goto cs
ct:
	c1 = 0
	m.StepsLeft = b - 1
	hV = Fn8697(m, a2, bR, c1)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == 1 {
		goto cw
	}
	c2 = hV
	goto cu
cv:
	c4 = c2
	goto r
aI:
	h9 = *(*int32)(unsafe.Add(a, _consts[52]))
	a3 = h9
	goto aJ
aK:
	ib = m.G1
	if ib == 2 {
		goto cx
	}
	a4 = i
	bT = a3
	a5 = d
cy:
	ik = m.G1
	if ik == 2 {
		goto cz
	}
	bU = 0
cA:
	ir = m.G1
	c6 = 0
	if base.B2i32(ir == c6)|base.B2i32(bU == c6) != 0 {
		goto cB
	}
cC:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(bU == 1) != 0 {
		goto cD
	}
cE:
	iw = m.G1
	if iw == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iG = m.G1
	if iG == 1 {
		j = a3
		k = aZ
		l = a0
		n = d
		o = s
		p = h
		q = t
		r = 13
		goto a
	}
	da = c9
	goto aL
cx:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 12
	ig = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(ig)))
	ih = *(*int32)(unsafe.Add(a, uint32(bS)))
	ii = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	a4 = ih
	bT = ii
	a5 = ij
	goto cy
t:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = c8
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = a4
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = a5
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 12
	c9 = 0
	goto s
cz:
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in - 4
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	bU = iq
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn8498(m, a4)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		c8 = 0
		goto t
	}
	goto cC
cD:
	m.StepsLeft = b - 1
	iu = Fn8501(m, a4, bT, a5)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	iv = m.G1
	if iv == c7 {
		c8 = c7
		goto t
	}
	goto cE
cF:
	c9 = a5
	goto s
aM:
	m.G0 = g + 32
	m.StepsLeft = b
	return i
aN:
	iJ = *(*int32)(unsafe.Add(a, _consts[53]))
	bW = iJ
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3993(m, bW, 16875373, 0)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		j = bW
		k = a7
		l = a8
		n = a9
		o = ba
		p = bb
		q = bc
		r = 14
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aK, aL, aM, aN, aO, f, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var t, c, O, P, l, j, ae, af, u, aY, aZ, a0, a1, a2, a3, a4 int32
	var n, a5, a6, ag, v, g, a7, ah, a8, ai, Q, aj, w, a9, ak, al int32
	var ba, bb, bc, bd, be, bf, bg, d, bh, bi, bj, bk, bl, bm, bn, R int32
	var bo, am, bp, bq, br, o, an, x, ao, bs, ap, bt, bu, bv, aq, bw int32
	var bx, ar, by, bz, bA, bB, bC, as, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var y, bL, bM, bN, bO, bP, p, bQ, bR, bS, bT, bU, q, k, at, au int32
	var S, bV, bW, bX, bY, bZ, b0, b1, z, b2, b3, av, b4, b5, T, i int32
	var b6, A, b7, aw, b8, b9, B, ca, cb, C, cc, cd, ax, ce, U, cf int32
	var cg, ch, V, W, X, ci, ay, cj, ck, cl, Y, Z, aa, ab, ac, cm int32
	var cn, co, cp, cq, cr, r, cs, ct, cu, az, cv, D, cw, cx, cy, aA int32
	var cz, E, F, cA, cB, cC, e, cD, cE, aB, G, H, ad, cF, aC, aD int32
	var aE, cG, aF, aG, aH, aI, cH, cI, cJ, cK, cL, aJ, I, J, K, L int32
	var N, cM, cN, cO, cP, cQ, cR, h, cS, cT, cU int32
	_ = cj
	s = 0
	aK = m.G1
	if aK == 2 {
		goto j
	}
	t = l0
	c = l1
	O = l2
	P = l3
	l = l4
	j = l5
	ae = s
	af = s
	u = s
k:
	aY = m.G1
	if aY == 2 {
		goto l
	}
	n = s
m:
	a5 = m.G1
	if a5 == 0 {
		goto n
	}
	v = ae
	g = af
o:
	a7 = m.G1
	if a7 == 0 {
		goto p
	}
	w = v
q:
	a9 = m.G1
	ak = 0
	if base.B2i32(a9 == ak)|base.B2i32(n == ak) != 0 {
		goto r
	}
s:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
u:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(n == 1) != 0 {
		goto v
	}
w:
	D = w
b:
	cw = m.G1
	if cw == 0 {
		goto x
	}
	E = D
	F = u
y:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
	e = c
A:
	cD = m.G1
	cE = m.G1
	if cE != 0 {
		goto B
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if e&3 != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if G&31 != 26 {
		goto c
	}
	if G&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = G & -131078
	aD = G
	aE = aB
C:
	cG = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	aF = aD
	aG = aE
	aH = base.B2i32(cG&64 == 0)
D:
	if aH != 0 {
		goto E
	}
	aI = 1
F:
	if aI != 0 {
		goto G
	}
H:
	cJ = m.G1
	if cJ == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 36
	aO = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = aP
	c = aX
	O = aQ
	P = aR
	l = aS
	j = aT
	ae = aU
	af = aV
	u = aW
	goto k
a:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = N
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = L
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 36
	m.StepsLeft = b
	return 0
l:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	n = a4
	goto m
n:
	a6 = m.G0
	ag = a6 - 16
	m.G0 = ag
	v = base.B2i32(c == 0)
	g = ag
	goto o
p:
	if v != 0 {
		D = v
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, _consts[55]))
	a8 = base.B2i32(ah == c)
	if ah == c {
		D = a8
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if ai != -1 {
		goto J
	}
	Q = 0
K:
	aj = base.B2i32(Q != 1824)
	if Q != 1824 {
		D = aj
		goto b
	}
	w = aj
	goto q
J:
	Q = ai
	goto K
r:
	al = 0
	ba = m.G1
	if ba == 2 {
		goto L
	}
	d = c
M:
	bh = m.G1
	if bh == 2 {
		goto N
	}
	R = al
O:
	bo = m.G1
	if bo != 0 {
		goto P
	}
	am = base.B2i32(d == 0)
Q:
	bp = m.G1
	if bp == 0 {
		goto R
	}
S:
	bs = m.G1
	ap = 0
	if base.B2i32(bs == ap)|base.B2i32(R == ap) != 0 {
		goto T
	}
U:
	bu = m.G1
	if bu == 0 {
		goto f
	}
d:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(R == 1) != 0 {
		goto V
	}
W:
	bx = m.G1
	if bx == 0 {
		goto X
	}
f:
	bI = m.G1
	if bI == 1 {
		I = c
		J = j
		K = w
		L = u
		N = 0
		goto a
	}
	goto s
L:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	d = bg
	goto M
g:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ar
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + as
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = d
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + as
	goto f
N:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	R = bn
	goto O
P:
	am = al
	goto Q
R:
	if am != 0 {
		goto d
	}
	if d&3 != 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq&31 != 2 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d+68))) = -1
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	o = br
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = o | 131072
	if o != an {
		goto Z
	}
aa:
	goto S
Z:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == x {
		goto ab
	}
	ao = x
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if o != x {
		o = x
		goto Y
	}
	goto aa
ab:
	ao = an
	goto ac
T:
	m.StepsLeft = b - 1
	Fn3399(m, d, 4721, -1)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		ar = 0
		goto g
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn3996(m, d, 2)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bw = m.G1
	if bw == aq {
		ar = aq
		goto g
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	goto u
v:
	y = 0
	bL = m.G1
	if bL == 2 {
		goto ad
	}
	q = 16995511
	k = g
	at = y
	au = y
	S = y
ae:
	bV = m.G1
	if bV == 2 {
		goto af
	}
	z = y
ag:
	b2 = m.G1
	if b2 == 0 {
		goto ah
	}
	T = at
	i = au
ai:
	b6 = m.G1
	if b6 == 0 {
		goto aj
	}
	A = T
ak:
	b7 = m.G1
	aw = 0
	if base.B2i32(b7 == aw)|base.B2i32(z == aw) != 0 {
		goto al
	}
	B = A
am:
	ca = m.G1
	if ca == 0 {
		goto an
	}
	C = S
ao:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(z == 1) != 0 {
		goto ap
	}
	U = k
aq:
	cf = m.G1
	if cf == 0 {
		goto ar
	}
	V = q
	W = U
	X = B
as:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(z == 2) != 0 {
		goto at
	}
h:
	cl = m.G1
	if cl == 0 {
		goto au
	}
i:
	az = 1
	cv = m.G1
	if cv == az {
		I = c
		J = j
		K = w
		L = u
		N = az
		goto a
	}
	goto w
ad:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 20
	bP = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = bQ
	k = bU
	at = bR
	au = bS
	S = bT
	goto ae
e:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ac
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ab
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	goto i
af:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	z = b1
	goto ag
ah:
	b3 = m.G0
	av = b3 - 16
	m.G0 = av
	m.StepsLeft = b - 1
	b4 = Fn8728(m)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	T = base.B2i32(b5 == 2)
	i = av
	goto ai
aj:
	if T != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	A = i + 8
	goto ak
al:
	m.StepsLeft = b - 1
	b8 = Fn8830(m, A)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		Y = q
		Z = k
		aa = A
		ab = S
		ac = 0
		goto e
	}
	B = b8
	goto am
an:
	cb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	C = cb
	goto ao
ap:
	m.StepsLeft = b - 1
	cd = Fn4000(m, 0, B, C, q, k)
	a = m.M
	b = m.StepsLeft
	ax = 1
	ce = m.G1
	if ce == ax {
		Y = q
		Z = k
		aa = B
		ab = C
		ac = ax
		goto e
	}
	U = cd
	goto aq
ar:
	cg = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	ch = *(*int32)(unsafe.Add(a, _consts[57]))
	V = cg
	W = ch
	X = i + 12
	goto as
at:
	ay = 1
	m.StepsLeft = b - 1
	cj = Fn8712(m, V, W, ay, X)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == ay {
		Y = V
		Z = W
		aa = X
		ab = C
		ac = 2
		goto e
	}
	goto h
au:
	m.G0 = i + 16
	goto i
x:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l+60))))
	if cx&32 == 0 {
		goto av
	}
	aA = 1
aw:
	cz = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cz
	E = aA
	F = g + 12
	goto y
av:
	cy = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aA = base.B2i32(cy == 0)
	goto aw
z:
	m.StepsLeft = b - 1
	cB = Fn4460(m, t, c, 12, E, j, F)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		I = c
		J = j
		K = E
		L = F
		N = 2
		goto a
	}
	e = cB
	goto A
B:
	aF = j
	aG = E
	aH = t
	goto D
c:
	H = int32(uint32(aB-12) >> 2)
	ad = 127
	cF = base.B2i32(uint32(H) < uint32(ad))
	if uint32(H) < uint32(ad) {
		goto ax
	}
	aC = ad
ay:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aC<<19 | 1073741824
	aD = cF
	aE = H
	goto C
ax:
	aC = H
	goto ay
E:
	aI = cD
	goto F
G:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(n == 3) != 0 {
		goto az
	}
aA:
	goto H
az:
	m.StepsLeft = b - 1
	Fn4461(m, e)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		I = e
		J = aF
		K = aG
		L = F
		N = 3
		goto a
	}
	goto aA
I:
	cK = *(*int32)(unsafe.Add(a, _consts[58]))
	if cK == 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = P
	aJ = 16
	*(*int32)(unsafe.Add(a, uint32(e+aJ))) = O | l
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	m.G0 = g + aJ
	m.StepsLeft = b
	return e
aB:
	cL = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = cL
	goto aC
}
func Fn4979(m *base.Module, l0 int32, l1 int32) int32 {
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
	cK = base.B2i32(ao == 17968780)
	if ao == 17968780 {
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
	Fn4019(m, O, 17968780)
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
	if aI == 18080988 {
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
	Fn4019(m, aq, 18080988)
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
	Fn4020(m, ar, 16916253)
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
	gt = *(*int32)(unsafe.Add(a, _consts[18]))
	bK = gt
	goto bj
bk:
	m.StepsLeft = b - 1
	gv = Fn3063(m, bK, aP)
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
	g7 = *(*int32)(unsafe.Add(a, _consts[59]))
	g8 = *(*int32)(unsafe.Add(a, _consts[7]))
	bO = g8
	bP = g7
	goto bt
bu:
	m.StepsLeft = b - 1
	ha = Fn7527(m, bO, aV, bN, bP)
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
	hG = *(*int32)(unsafe.Add(a, _consts[60]))
	aY = hG
	aZ = dz ^ au - dz
	goto bD
bE:
	bS = 1
	m.StepsLeft = b - 1
	hI = Fn3252(m, aY, bS, bS)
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
	ig = *(*int32)(unsafe.Add(a, _consts[60]))
	a1 = ig
	a2 = dL ^ aw - dL
	goto bR
bS:
	bX = 1
	m.StepsLeft = b - 1
	ii = Fn3252(m, a1, bX, bX)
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
	iP = *(*int32)(unsafe.Add(a, _consts[60]))
	a4 = iP
	a5 = dX ^ ay - dX
	goto b5
b6:
	b2 = 1
	m.StepsLeft = b - 1
	iR = Fn3252(m, a4, b2, b2)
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
	jo = *(*int32)(unsafe.Add(a, _consts[60]))
	a6 = jo
	a7 = d9 ^ aA - d9
	goto cj
ck:
	b7 = 1
	m.StepsLeft = b - 1
	jq = Fn3252(m, a6, b7, b7)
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
	jG = Fn3065(m, 4, a8)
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
	j2 = Fn9840(m, aB)
	a = m.M
	b = m.StepsLeft
	j3 = *(*int32)(unsafe.Add(a, _consts[19]))
	cc = j2
	cd = j3
	goto cx
cy:
	el = 0
	m.StepsLeft = b - 1
	j5 = Fn7938(m, aB, cc, cd, el)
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
	kk = Fn7945(m, ah)
	a = m.M
	b = m.StepsLeft
	cf = kk
	goto cD
aC:
	m.StepsLeft = b - 1
	km = Fn3065(m, 4, v)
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
	kp = Fn3077(m, e, ba)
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
	kz = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	kB = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	kC = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	kD = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	K = ky
	ev = kz
	ew = kD
	bc = kA
	cr = kB
	bd = kC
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
	kQ = Fn4613(m, bg, aD, 4, bf)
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
	kU = Fn6077(m, K)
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
	Fn4020(m, aE, 16885251)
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
func Fn5164(m *base.Module, l0 int32) int32 {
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
	var W, ek, el, cg, ch, em, en, ci, eo, az, ep, cj, eq, ck, er, cl int32
	var es, cm, a7, et, cn, co, eu, ev, ew, ex, ey, ez, H, eA, eB, eC int32
	var cp, eD, a8, eE, e, a9, q, o, eF, I, eG, ba, aA, eH, cq, eI int32
	var eJ, eK, bb, eL, aB, eM, cr, eN, eO, eP, eQ, eR, bc, eS, eT, eU int32
	var aC, bd, aD, eV, eW, eX, eY, eZ, e0, e1, be, e2, cs, e3, e4, e5 int32
	var ct, e6, e7, cu, e8, e9, fa, fb, fc, fd, bf, fe, ff, fg, cv, fh int32
	var cw, bg, J, fi, fj, fk, K, fl, fm, aE, cx, fn, fo, cy, bh, cz int32
	var fp, fq, aF, aG, fr, X, fs, ft, fu, fv, fw, L, fx, fy, fz, fA int32
	var fB, fC, aH, aI, aJ, cA, bi, cB, fD, fE, fF, fG, fH, fI, fJ, bj int32
	var fK, fL, cC, aK, aL, fM, cD, fN, fO, Y, fP, fQ, cE, cF, fR, fS int32
	var cG, fT, aM, fU, cH, fV, cI, fW, cJ, fX, cK, bk, fY, cL, cM, fZ int32
	var f0, f1, f2, f3, f4, N, f5, f6, f7, cN, f8, cO, f9, u, v, w int32
	var x, y, ga, cP, bl, bm, bn, bo, gb, gc, aN, gd, ge, gf, Z, aa int32
	var O, ab, ac, gg, gh, gi, cQ, bp, bq, br, bs, gj, gk, aO, gl, gm int32
	var gn, cR, bt, bu, bv, aP, gp, gq, aQ, gr, gs, gt, gu, gv, gw, bw int32
	var gx, gy, gz, aR, bx, by, gA, gB, gC, gD, gE, gF, gG, bz, gH, cS int32
	var gI, gJ, bA, gK, cT, gL, gM, cU, cV, gN, gO, gP, gQ, gR, gS, bB int32
	var gT, gU, gV, gW, gX, bC, aS, bD, bE, bF, gY, bG, gZ, g0, g1, g2 int32
	var g3, bH, g4, g5, g6, C, cW, cX, g7, g8, g9, ha, hb, hc, hd, aT int32
	var he, hf, hg, aU, ad, hh, cY, hi, hj, ae, hk, aV, hl, hm, hn, aW int32
	var ho, hp, cZ, hq, bI, hr, hs, ht, bJ, bK, bL, bM, hu, hv, hw, hx int32
	var hy, hz, bN, hA, hB, hC, hD, hE, c0, bO, bP, bQ, bR, hF, hG, aX int32
	var hH, hI, hJ, P, af, ag, ah, ai, hK, hL, hM, c1, c2, c3, c4, c5 int32
	var hN, hO, bS, hP, hQ, hR, f, g, h, i, j, k, hS, hT, hU, hV int32
	var hW, hX, Q, hY, hZ, h0 int32
	_, _ = e5, hp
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
	eE = m.G1
	if eE == 0 {
		goto Z
	}
	e = a8
	a9 = B
	q = U
	o = r
aa:
	eF = m.G1
	if eF == 0 {
		goto ab
	}
	I = a9
ac:
	eG = m.G1
	if eG == 0 {
		goto ad
	}
	aA = I
ae:
	eH = m.G1
	if aA != 0 {
		goto af
	}
	cq = 1
ag:
	if cq != 0 {
		goto ah
	}
ai:
	eK = m.G1
	if eK == 0 {
		goto aj
	}
	aB = aA
ak:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(d == 6) != 0 {
		goto al
	}
	cw = e
am:
	bg = cw
	J = aB
an:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(d == 7) != 0 {
		goto ao
	}
	K = q
ap:
	fl = m.G1
	if fl == 0 {
		goto aq
	}
	aF = bg
	aG = K
ar:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(d == 8) != 0 {
		goto as
	}
	cO = aF
at:
	f9 = m.G1
	if f9 == 0 {
		goto au
	}
av:
	u = cO
	v = J
	w = aG
	x = o
	y = c
b:
	ga = m.G1
	if ga == 0 {
		goto aw
	}
	cP = u
	bl = v
	bm = w
	bn = x
	bo = y
ax:
	gb = m.G1
	if gb == 0 {
		goto ay
	}
	aN = cP
az:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(d == 9) != 0 {
		goto aA
	}
aB:
	gf = m.G1
	if gf == 0 {
		goto aC
	}
	Z = aN
	aa = bl
	O = bm
	ab = bn
	ac = bo
c:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(d == 10) != 0 {
		goto aD
	}
aE:
	gi = m.G1
	if gi == 0 {
		goto aF
	}
	cQ = Z
	bp = aa
	bq = O
	br = ab
	bs = ac
aG:
	gj = m.G1
	if gj == 0 {
		goto aH
	}
	aO = cQ
aI:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(d == 11) != 0 {
		goto aJ
	}
aK:
	gn = m.G1
	if gn == 0 {
		goto aL
	}
	cR = aO
	bt = bp
	bu = bq
	bv = br
	aP = bs
aM:
	gp = m.G1
	if gp == 0 {
		goto aN
	}
	aQ = cR
aO:
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(d == 12) != 0 {
		goto aP
	}
aQ:
	gX = m.G1
	if gX == 0 {
		goto aR
	}
	bC = aQ
	aS = bt
	bD = bu
	bE = bv
	bF = aP
aS:
	gY = m.G1
	if base.B2i32(gY == 0)|base.B2i32(d == 13) != 0 {
		goto aT
	}
aU:
	hE = m.G1
	if hE == 0 {
		goto aV
	}
	c0 = bC
	bO = aS
	bP = bD
	bQ = bE
	bR = bF
aW:
	hF = m.G1
	if hF == 0 {
		goto aX
	}
	aX = c0
aY:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(d == 14) != 0 {
		goto aZ
	}
a0:
	hJ = m.G1
	if hJ == 0 {
		goto a1
	}
	P = aX
	af = bO
	ag = bP
	ah = bQ
	ai = bR
d:
	hK = m.G1
	if base.B2i32(hK == 0)|base.B2i32(d == 15) != 0 {
		goto a2
	}
a3:
	hM = m.G1
	if hM == 0 {
		goto a4
	}
	c1 = P
	c2 = af
	c3 = ag
	c4 = ah
	c5 = ai
a5:
	hN = m.G1
	if hN == 0 {
		goto a6
	}
	bS = c1
a7:
	hP = m.G1
	if base.B2i32(hP == 0)|base.B2i32(d == 16) != 0 {
		goto a8
	}
a9:
	hR = m.G1
	if hR == 0 {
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
	dc = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+12))
	de = *(*int32)(unsafe.Add(a, uint32(E)+16))
	df = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(E)+8))
	n = db
	bT = dc
	bU = dg
	R = dd
	t = de
	bV = df
	goto q
a:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = k
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = z
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 24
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
	Fn7564(m, l)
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
	dz = Fn9692(m, S, z)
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
	dH = Fn5017(m, p)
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
	dO = Fn5057(m, l)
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
	cb = *(*int32)(unsafe.Add(a, _consts[15]))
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
	et = m.G1
	if et == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eD = m.G1
	if eD == 1 {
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
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = co
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	ez = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(H))) = au
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = ay
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = a5
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 24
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
	ei = Fn6534(m, au, aw)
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
	en = Fn4021(m, W, 18074828)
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
	cl = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = cl
	es = *(*int32)(unsafe.Add(a, uint32(cl+28)))
	*(*int32)(unsafe.Add(a, uint32(es+144))) = W
	cm = cj
	goto bw
by:
	eq = *(*int32)(unsafe.Add(a, uint32(az+4)))
	*(*int32)(unsafe.Add(a, uint32(av))) = eq
	goto bz
bA:
	er = *(*int32)(unsafe.Add(a, uint32(az+8)))
	*(*int32)(unsafe.Add(a, _consts[22])) = er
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
	cq = eH
	goto ag
ah:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(d == 5) != 0 {
		goto bB
	}
bC:
	goto ai
bB:
	m.StepsLeft = b - 1
	Fn7564(m, e)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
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
	eL = *(*int32)(unsafe.Add(a, _consts[62]))
	aB = eL
	goto ak
al:
	cr = 2
	eN = m.G1
	if eN == cr {
		goto bD
	}
	aC = e
	bd = aB
	aD = cr
bE:
	eV = m.G1
	if eV == 2 {
		goto bF
	}
	be = 0
bG:
	e2 = m.G1
	cs = 0
	if base.B2i32(e2 == cs)|base.B2i32(be == cs) != 0 {
		goto bH
	}
bI:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(be == 1) != 0 {
		goto bJ
	}
bK:
	e7 = m.G1
	if e7 == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fh = m.G1
	if fh == 1 {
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
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 12
	eR = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(bc)))
	eT = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	aC = eS
	bd = eT
	aD = eU
	goto bE
j:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = cu
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = aC
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = aD
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 12
	cv = 0
	goto i
bF:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	be = e1
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn8498(m, aC)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == 1 {
		cu = 0
		goto j
	}
	goto bI
bJ:
	m.StepsLeft = b - 1
	e5 = Fn8501(m, aC, bd, aD)
	a = m.M
	b = m.StepsLeft
	ct = 1
	e6 = m.G1
	if e6 == ct {
		cu = ct
		goto j
	}
	goto bK
bL:
	cv = aD
	goto i
ao:
	m.StepsLeft = b - 1
	fj = Fn5057(m, q)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		f = bg
		g = J
		h = q
		i = o
		j = c
		k = 7
		goto a
	}
	K = fj
	goto ap
aq:
	fm = base.B2i32(K == 0)
	if K == 0 {
		u = fm
		v = J
		w = K
		x = o
		y = c
		goto b
	}
	aE = K + 16
	cx = *(*int32)(unsafe.Add(a, uint32(aE)))
	fn = base.B2i32(cx == 0)
	if cx == 0 {
		u = fn
		v = J
		w = aE
		x = o
		y = c
		goto b
	}
	fo = m.G0
	cy = 16
	bh = fo - cy
	m.G0 = bh
	cz = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = cz
	fp = *(*int32)(unsafe.Add(a, uint32(cz+28)))
	*(*int32)(unsafe.Add(a, uint32(fp+144))) = 2
	m.G0 = bh + cy
	fq = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = fq
	aG = aE
	goto ar
as:
	X = 0
	fs = m.G1
	if fs == 2 {
		goto bM
	}
	aH = aF
	aI = z
	aJ = X
	cA = X
	bi = X
	cB = X
bN:
	fD = m.G1
	if fD == 2 {
		goto bO
	}
	bj = X
bP:
	fK = m.G1
	if fK == 0 {
		goto bQ
	}
	aK = cA
	aL = cB
bR:
	fM = m.G1
	cD = 0
	if base.B2i32(fM == cD)|base.B2i32(bj == cD) != 0 {
		goto bS
	}
	Y = aJ
bT:
	fP = m.G1
	fQ = m.G1
	if fQ != 0 {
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
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(bj == 1) != 0 {
		goto bY
	}
	aM = bi
bZ:
	fU = m.G1
	if fU == 0 {
		goto b0
	}
	cK = aK
b1:
	bk = cK
k:
	fY = m.G1
	if fY == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f8 = m.G1
	if f8 == 1 {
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
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 24
	fw = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(L)))
	fy = *(*int32)(unsafe.Add(a, uint32(L)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(L)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(L)+16))
	fB = *(*int32)(unsafe.Add(a, uint32(L)+20))
	fC = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aH = fx
	aI = fC
	aJ = fy
	cA = fz
	bi = fB
	cB = fA
	goto bN
m:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = cM
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aH
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = cL
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = bi
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 24
	cN = 0
	goto l
bO:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	bj = fJ
	goto bP
bQ:
	fL = m.G0
	cC = fL - 16
	m.G0 = cC
	aK = 0
	aL = cC
	goto bR
bS:
	m.StepsLeft = b - 1
	fN = Fn6534(m, aH, aJ)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		cL = aJ
		cM = 0
		goto m
	}
	Y = fN
	goto bT
bU:
	cE = aH
	goto bV
bW:
	cF = fP
	goto bX
bY:
	m.StepsLeft = b - 1
	fS = Fn4021(m, Y, 18074828)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fT = m.G1
	if fT == cG {
		cL = Y
		cM = cG
		goto m
	}
	aM = fS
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
	cJ = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = cJ
	fX = *(*int32)(unsafe.Add(a, uint32(cJ+28)))
	*(*int32)(unsafe.Add(a, uint32(fX+144))) = Y
	cK = cH
	goto b1
b3:
	fV = *(*int32)(unsafe.Add(a, uint32(aM+4)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = fV
	goto b4
b5:
	fW = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	*(*int32)(unsafe.Add(a, _consts[22])) = fW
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
	gc = *(*int32)(unsafe.Add(a, _consts[61]))
	aN = gc
	goto az
aA:
	m.StepsLeft = b - 1
	Fn3993(m, aN, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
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
	Fn4103(m, O)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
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
	gk = *(*int32)(unsafe.Add(a, _consts[61]))
	aO = gk
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn3993(m, aO, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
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
	gq = *(*int32)(unsafe.Add(a, _consts[22]))
	aQ = gq
	goto aO
aP:
	gs = m.G1
	if gs == 2 {
		goto b6
	}
	aR = 16796400
	bx = aQ
	by = aP
b7:
	gA = m.G1
	if gA == 2 {
		goto b8
	}
	bz = 0
b9:
	gH = m.G1
	cS = 0
	if base.B2i32(gH == cS)|base.B2i32(bz == cS) != 0 {
		goto ca
	}
	bA = aR
cb:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(bz == 1) != 0 {
		goto cc
	}
cd:
	gM = m.G1
	if gM == 0 {
		goto ce
	}
cf:
	gW = m.G1
	if gW == 1 {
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
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 12
	gw = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(gw)))
	gx = *(*int32)(unsafe.Add(a, uint32(bw)))
	gy = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	aR = gx
	bx = gy
	by = gz
	goto b7
n:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = cV
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = cU
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = by
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 12
	goto cf
b8:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	bz = gG
	goto b9
ca:
	m.StepsLeft = b - 1
	gI = Fn4099(m, aR, bx, by)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		cU = aR
		cV = 0
		goto n
	}
	bA = gI
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn4122(m, bA)
	a = m.M
	b = m.StepsLeft
	cT = 1
	gL = m.G1
	if gL == cT {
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
	gZ = m.G1
	if gZ == 2 {
		goto cg
	}
	C = aS
	cW = bG
	cX = bG
ch:
	g7 = m.G1
	if g7 == 2 {
		goto ci
	}
	aT = bG
cj:
	he = m.G1
	if he == 0 {
		goto ck
	}
	aU = cW
	ad = cX
cl:
	hh = m.G1
	cY = 0
	if base.B2i32(hh == cY)|base.B2i32(aT == cY) != 0 {
		goto cm
	}
	ae = aU
cn:
	hk = m.G1
	if hk != 0 {
		goto co
	}
	aV = base.B2i32(ad != 64)
cp:
	hl = m.G1
	if hl == 0 {
		goto cq
	}
	aW = C
cr:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(aT == 1) != 0 {
		goto cs
	}
ct:
	bI = aW
o:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(aT == 2) != 0 {
		goto cu
	}
cv:
	ht = m.G1
	if ht == 0 {
		goto cw
	}
cx:
	hD = m.G1
	if hD == 1 {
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
	g0 = m.G2
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g2 - 12
	g3 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(g3)))
	g4 = *(*int32)(unsafe.Add(a, uint32(bH)))
	g5 = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	C = g4
	cW = g6
	cX = g5
	goto ch
e:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = bM
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bJ
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = bK
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 12
	goto cx
ci:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 4
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	aT = hd
	goto cj
ck:
	hf = *(*int32)(unsafe.Add(a, _consts[22]))
	hg = *(*int32)(unsafe.Add(a, uint32(C+24)))
	aU = hg
	ad = hf
	goto cl
cm:
	m.StepsLeft = b - 1
	hi = Fn4099(m, 16868302, ad, aU)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		bJ = C
		bK = aU
		bL = ad
		bM = 0
		goto e
	}
	ae = hi
	goto cn
co:
	aV = ad
	goto cp
cq:
	if aV != 0 {
		bI = C
		goto o
	}
	hm = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if hm&131072 == 0 {
		bI = C
		goto o
	}
	hn = *(*int32)(unsafe.Add(a, _consts[63]))
	aW = hn
	goto cr
cs:
	m.StepsLeft = b - 1
	hp = Fn8500(m, ae, aW, 27)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	hq = m.G1
	if hq == cZ {
		bJ = aW
		bK = ae
		bL = aV
		bM = cZ
		goto e
	}
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn4122(m, ae)
	a = m.M
	b = m.StepsLeft
	hs = m.G1
	if hs == 1 {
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
	hG = *(*int32)(unsafe.Add(a, _consts[61]))
	aX = hG
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn3993(m, aX, 16859228, 0)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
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
	Fn4103(m, P)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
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
	hO = *(*int32)(unsafe.Add(a, _consts[61]))
	bS = hO
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn3993(m, bS, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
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
func Fn5299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, ck, cl, cm, cn, co, h, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, y, j, N, O, a8, a9, ba, bb, bc, bd, cz, cA, cB, cC, cD int32
	var cE, cF, c, cG, be, bf, bg, k, q, U, z, A, l, cH, cI, B int32
	var V, cJ, r, cK, bh, cL, bi, cM, cN, aA, cO, aB, cP, cQ, W, cR int32
	var bj, cS, cT, cU, cV, cW, X, cX, cY, cZ, c0, aC, aD, aE, bk, c1 int32
	var c2, c3, c4, c5, c6, c7, bl, c8, c9, C, aF, Y, Z, da, bm, bn int32
	var db, dc, aa, dd, bo, de, bp, df, dg, dh, di, dj, dk, ab, dl, dm int32
	var dn, bq, br, do, aG, dp, aH, aI, dq, dr, ac, ds, dt, du, bs, s int32
	var aJ, dv, dw, D, dx, dy, ad, dz, dA, dB, dC, dD, dE, dF, dG, ae int32
	var dH, dI, dJ, dK, dL, dM, dN, dO, bt, dP, dQ, bu, dR, bv, dS, dT int32
	var dU, dV, dW, dX, dY, bw, dZ, d0, d1, d2, d3, bx, d4, af, d5, d6 int32
	var d7, t, u, d8, by, d9, ea, eb, ec, ed, ee, ef, eg, ag, eh, ei int32
	var ej, ek, el, em, en, aK, eo, bz, ep, eq, aL, er, aM, es, et, bA int32
	var bB, eu, ev, ew, ex, ey, bC, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, aN, eJ, ah, bD, eK, aO, bE, bF, bG, ai, E, n, eL, aj, eM int32
	var eN, ak, eO, eP, eQ, F, eR, bH, aP, al, eS, eT, eU, aQ, eV, bI int32
	var bJ, eW, eX, eY, P, am, eZ, bK, e0, e1, e2, e3, e4, bL, e5, e6 int32
	var an, bM, e7, aR, e8, e9, fa, fb, fc, fd, fe, ff, bN, fg, fh, aS int32
	var fi, fj, fk, bO, fl, fm, fn, fo, fp, fq, bP, fr, fs, ft, bQ, fu int32
	var G, fv, v, fw, ao, fx, fy, fz, aT, fA, aU, fB, aV, bR, bS, ap int32
	var aq, fC, H, fD, fE, fF, fG, fH, I, fI, fJ, fK, fL, fM, fN, ar int32
	var as, at, au, J, bT, fO, fP, fQ, fR, fS, fT, fU, aW, fV, fW, bU int32
	var w, bV, fX, bW, aX, fY, bX, fZ, f0, aY, f1, aZ, f2, f3, bY, f4 int32
	var bZ, a0, f5, b0, b1, f6, f7, f8, f9, ga, gb, K, gc, gd, ge, b2 int32
	var gf, b3, L, a1, av, gg, b4, b5, a2, b6, x, gh, gi, o, gj, gk int32
	var aw, gl, gm, gn, gp, gq, gr, gs, gt, ax, gu, gv, gw, gx, gy, gz int32
	var gA, gB, b7, gC, gD, b8, gE, b9, gF, gG, gH, gI, gJ, gK, gL, ca int32
	var gM, gN, gO, gP, gQ, cb, gR, ay, gS, gT, gU, Q, gV, cc, gW, gX int32
	var gY, a3, gZ, R, g0, g1, g2, g3, g4, g5, g6, g7, az, g8, g9, ha int32
	var hb, hc, hd, he, a4, hf, cd, hg, hh, a5, hi, a6, hj, hk, ce, cf int32
	var hl, hm, hn, ho, hp, cg, hq, hr, hs, ht, hu, hv, hw, a7, hx, hy int32
	var ch, hz, ci, hA, S, hB, d, e, f, g, hC, hD, hE, hF, hG, hH int32
	var i, hI, hJ, hK int32
	var hL, T, cj, hM int64
	_, _ = es, hj
	p = 0
	ck = m.G1
	if ck == 2 {
		goto r
	}
	y = l0
	j = l1
	N = l2
	O = l3
	T = l4
	a8 = p
	a9 = p
	ba = p
	bb = p
	bc = p
	bd = p
s:
	cz = m.G1
	if cz == 2 {
		goto t
	}
	c = p
u:
	cG = m.G1
	if cG == 0 {
		goto v
	}
	bg = a8
	k = ba
	q = bb
	U = bd
w:
	z = bg
	A = a9
	l = bc
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = m.G1
	if cH == 0 {
		goto x
	}
	B = z
	V = A
y:
	cJ = m.G1
	if cJ == 0 {
		goto z
	}
	r = V
A:
	cK = m.G1
	if r != 0 {
		goto B
	}
	bh = 1
C:
	if bh != 0 {
		goto D
	}
	aB = B
E:
	cP = m.G1
	if cP == 0 {
		goto F
	}
	W = aB
G:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(c == 1) != 0 {
		goto H
	}
	aG = W
I:
	dp = m.G1
	if dp == 0 {
		s = aG
		aJ = r
		goto e
	}
	aH = aG
	aI = r
J:
	dq = m.G1
	if dq == 0 {
		goto K
	}
	ac = aH
L:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(c == 2) != 0 {
		goto M
	}
	bs = ac
N:
	s = bs
	aJ = aI
e:
	dv = m.G1
	if dv == 0 {
		goto O
	}
	D = aJ
P:
	dx = m.G1
	if dx == 0 {
		goto Q
	}
	ad = s
R:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(c == 3) != 0 {
		goto S
	}
	af = ad
T:
	d5 = m.G1
	if d5 == 0 {
		goto U
	}
	t = af
	u = D
V:
	d8 = m.G1
	if u != 0 {
		goto W
	}
	by = 1
X:
	if by != 0 {
		goto Y
	}
Z:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(c == 5) != 0 {
		goto aa
	}
	aN = t
ab:
	eJ = m.G1
	if eJ == 0 {
		z = aN
		A = u
		goto b
	}
	ah = aN
	bD = u
ac:
	eK = m.G1
	if eK == 0 {
		goto ad
	}
	bF = bD
	bG = l
ae:
	ai = ah
	E = bF
	n = bG
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = m.G1
	if eL != 0 {
		goto af
	}
	aj = base.B2i32(y == 0)
ag:
	eM = m.G1
	if eM == 0 {
		goto ah
	}
	ak = aj
ai:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(c == 6) != 0 {
		goto aj
	}
	F = ak
ak:
	eR = m.G1
	if eR == 0 {
		goto al
	}
	al = E
am:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(c == 7) != 0 {
		goto an
	}
	aQ = F
ao:
	eV = m.G1
	if eV == 0 {
		L = aQ
		a1 = al
		av = n
		goto f
	}
	bI = aQ
	bJ = al
ap:
	eW = m.G1
	if eW == 0 {
		goto aq
	}
	P = bI
	am = bJ
ar:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(c == 8) != 0 {
		goto as
	}
	G = am
at:
	fv = m.G1
	if fv != 0 {
		goto au
	}
	v = base.B2i32(G == 2)
av:
	fw = m.G1
	if fw == 0 {
		goto aw
	}
	ao = P
ax:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(c == 9) != 0 {
		goto ay
	}
	aT = ao
az:
	fA = m.G1
	if fA == 0 {
		z = aT
		A = G
		l = v
		goto b
	}
	aU = aT
aA:
	fB = m.G1
	if fB == 0 {
		goto aB
	}
	ap = aU
	aq = G
aC:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(c == 10) != 0 {
		goto aD
	}
	b3 = ap
aE:
	L = b3
	a1 = aq
	av = v
f:
	gg = m.G1
	if gg == 0 {
		goto aF
	}
	b5 = a1
aG:
	a2 = L
	b6 = b5
	x = av
aH:
	gh = m.G1
	if gh == 0 {
		goto aI
	}
	o = b6
aJ:
	gj = m.G1
	if gj == 0 {
		goto aK
	}
	aw = a2
aL:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(c == 11) != 0 {
		goto aM
	}
	ay = aw
aN:
	gS = m.G1
	if gS == 0 {
		goto aO
	}
	Q = ay
aP:
	gV = m.G1
	if y != 0 {
		goto aQ
	}
	cc = 1
aR:
	if cc != 0 {
		goto aS
	}
	R = Q
aT:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(c == 13) != 0 {
		goto aU
	}
aV:
	hw = m.G1
	if hw == 0 {
		ai = R
		E = o
		n = x
		goto d
	}
	a7 = R
aW:
	hx = m.G1
	if hx == 0 {
		goto aX
	}
	ch = a7
aY:
	hz = m.G1
	if hz == 0 {
		goto aZ
	}
a0:
	S = ch
c:
	hB = m.G1
	if hB == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 48
	co = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(h)))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+12))
	hL = *(*int64)(unsafe.Add(a, uint32(h)+16))
	cs = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cv = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cw = *(*int32)(unsafe.Add(a, uint32(h)+40))
	cx = *(*int32)(unsafe.Add(a, uint32(h)+44))
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = cp
	j = cy
	N = cq
	O = cr
	T = hL
	a8 = cs
	a9 = ct
	ba = cu
	bb = cv
	bc = cw
	bd = cx
	goto s
a:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = g
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = U
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 48
	m.StepsLeft = b
	return 0
t:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	c = cF
	goto u
v:
	be = m.G0
	bf = be - 4112
	m.G0 = bf
	bg = be
	k = bf
	q = j - -64
	U = j + 32
	goto w
x:
	cI = *(*int32)(unsafe.Add(a, uint32(U)))
	B = cI
	V = base.B2i32(0 <= T)
	goto y
z:
	if V != 0 {
		aH = B
		aI = V
		goto J
	}
	r = base.B2i32(y == 0)
	goto A
B:
	bh = cK
	goto C
D:
	cL = m.G1
	bi = 0
	if base.B2i32(cL == bi)|base.B2i32(c == bi) != 0 {
		goto a2
	}
	aA = B
a3:
	cO = m.G1
	if cO == 0 {
		s = aA
		aJ = r
		goto e
	}
	aB = aA
	goto E
a2:
	m.StepsLeft = b - 1
	cM = Fn5036(m, B, N, O)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		d = B
		e = r
		f = l
		g = 0
		goto a
	}
	aA = cM
	goto a3
F:
	cQ = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	W = cQ
	goto G
H:
	bj = 0
	cS = m.G1
	if cS == 2 {
		goto a4
	}
	aC = W
	aD = N
	aE = O
	bk = bj
a5:
	c1 = m.G1
	if c1 == 2 {
		goto a6
	}
	bl = bj
a7:
	c8 = m.G1
	if c8 == 0 {
		goto a8
	}
	aF = aD
	Y = aE
	Z = bk
a9:
	da = m.G1
	bm = 0
	if base.B2i32(da == bm)|base.B2i32(bl == bm) != 0 {
		goto ba
	}
	aa = Y
bb:
	dd = m.G1
	if dd == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	br = 1
	do = m.G1
	if do == br {
		d = W
		e = r
		f = l
		g = br
		goto a
	}
	aG = bq
	goto I
a4:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 16
	cW = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(X)))
	cY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	aC = cX
	aD = cY
	aE = cZ
	bk = c0
	goto a5
bd:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aC
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Z
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	bq = 0
	goto g
a6:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bl = c7
	goto a7
a8:
	c9 = m.G0
	C = c9 - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aD
	aF = C + 8
	Y = C + 4
	Z = C
	goto a9
ba:
	bn = 1
	m.StepsLeft = b - 1
	db = Fn9713(m, aC, aF, bn, Y)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == bn {
		goto bd
	}
	aa = db
	goto bb
bc:
	if aa != 0 {
		goto be
	}
	de = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bp = de
bf:
	m.G0 = Z + 16
	bq = bp
	goto g
be:
	if aa == 76 {
		goto bg
	}
	bo = aa
bh:
	*(*int32)(unsafe.Add(a, _consts[22])) = bo
	bp = -1
	goto bf
bg:
	bo = 8
	goto bh
K:
	dr = *(*int32)(unsafe.Add(a, uint32(aH+8)))
	ac = dr
	goto L
M:
	m.StepsLeft = b - 1
	dt = Fn9702(m, ac, N, O, T)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		d = ac
		e = aI
		f = l
		g = 2
		goto a
	}
	bs = dt
	goto N
O:
	if s == 0 {
		goto bi
	}
	if 0 <= s {
		S = s
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, _consts[22]))
	D = base.B2i32(dw != 27)
	goto P
bi:
	S = 0
	goto c
Q:
	if D != 0 {
		ah = s
		bD = D
		goto ac
	}
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = dy
	goto R
S:
	dA = m.G1
	if dA == 2 {
		goto bj
	}
	ae = ad
bk:
	dH = m.G1
	dI = m.G1
	if dI == 2 {
		goto bl
	}
	bt = 0
bm:
	if base.B2i32(dH == 0)|base.B2i32(bt == 0) != 0 {
		goto bn
	}
	bu = ae
bo:
	dR = m.G1
	if dR == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d4 = m.G1
	if d4 == 1 {
		d = ad
		e = D
		f = l
		g = 3
		goto a
	}
	af = bx
	goto T
bj:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	ae = dG
	goto bk
bq:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bw = 4
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + bw
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = ae
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + bw
	bx = 0
	goto h
bl:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bt = dO
	goto bm
bn:
	m.StepsLeft = b - 1
	dP = Fn4021(m, ae, 18089328)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto bq
	}
	bu = dP
	goto bo
bp:
	bv = *(*int32)(unsafe.Add(a, uint32(bu+24)))
	dS = *(*int32)(unsafe.Add(a, uint32(bv+16)))
	dT = *(*int32)(unsafe.Add(a, uint32(bv+20)))
	bx = base.B2i32(dS&(dT^-1)&10 != 0)
	goto h
U:
	d6 = base.B2i32(af == 0)
	if af == 0 {
		z = d6
		A = D
		goto b
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(q)))
	t = d7
	u = base.B2i32(y == 0)
	goto V
W:
	by = d8
	goto X
Y:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(c == 4) != 0 {
		goto br
	}
bs:
	eF = m.G1
	if eF == 0 {
		z = t
		A = u
		goto b
	}
	goto Z
br:
	ea = m.G1
	if ea == 2 {
		goto bt
	}
	ag = t
bu:
	eh = m.G1
	if eh == 2 {
		goto bv
	}
	aK = 0
bw:
	eo = m.G1
	bz = 0
	if base.B2i32(eo == bz)|base.B2i32(aK == bz) != 0 {
		goto bx
	}
	aL = ag
by:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(aK == 1) != 0 {
		goto bz
	}
i:
	eE = m.G1
	if eE == 1 {
		d = t
		e = u
		f = l
		g = 4
		goto a
	}
	goto bs
bt:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	ag = eg
	goto bu
j:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bB
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bC = 4
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + bC
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = bA
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + bC
	goto i
bv:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	aK = en
	goto bw
bx:
	m.StepsLeft = b - 1
	ep = Fn4021(m, ag, 18089328)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		bA = ag
		bB = 0
		goto j
	}
	aL = ep
	goto by
bz:
	aM = 1
	m.StepsLeft = b - 1
	es = Fn8013(m, aL, aM)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == aM {
		bA = aL
		bB = aM
		goto j
	}
	goto i
aa:
	m.StepsLeft = b - 1
	eH = Fn8105(m, 3025, t)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		d = t
		e = u
		f = l
		g = 5
		goto a
	}
	aN = eH
	goto ab
ad:
	aO = *(*int32)(unsafe.Add(a, _consts[22]))
	bE = base.B2i32(aO == 6)
	if bE != 0 {
		bF = aO
		bG = bE
		goto ae
	}
	if aO != 52 {
		ch = ah
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(j+60))) = 16903489
	S = ah
	goto c
af:
	aj = ai
	goto ag
ah:
	if aj != 0 {
		bI = aj
		bJ = E
		goto ap
	}
	eN = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = eN
	goto ai
aj:
	m.StepsLeft = b - 1
	eP = Fn5023(m, ak, 3, 2)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		d = ak
		e = E
		f = n
		g = 6
		goto a
	}
	F = eP
	goto ak
al:
	bH = 0
	aP = base.B2i32(F&1 == bH)
	if aP != bH {
		al = aP
		goto am
	}
	L = F >> 1
	a1 = aP
	av = n
	goto f
an:
	m.StepsLeft = b - 1
	eT = Fn5901(m, F)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		d = F
		e = al
		f = n
		g = 7
		goto a
	}
	aQ = eT
	goto ao
aq:
	eX = *(*int32)(unsafe.Add(a, uint32(q)))
	eY = *(*int32)(unsafe.Add(a, uint32(U)))
	P = eY
	am = eX
	goto ar
as:
	bK = 0
	e0 = m.G1
	if e0 == 2 {
		goto bA
	}
	an = am
	bM = bK
bB:
	e7 = m.G1
	if e7 != 0 {
		goto bC
	}
	aR = 2
bD:
	e8 = m.G1
	e9 = m.G1
	if e9 == 2 {
		goto bE
	}
	bN = bK
bF:
	if base.B2i32(e8 == 0)|base.B2i32(bN == 0) != 0 {
		goto bG
	}
	aS = an
bH:
	fi = m.G1
	if fi == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fu = m.G1
	if fu == 1 {
		d = P
		e = am
		f = n
		g = 8
		goto a
	}
	G = bQ
	goto at
bJ:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = 0
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = an
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = aR
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 8
	bQ = 0
	goto k
bA:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 8
	e4 = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bL)))
	e6 = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	an = e5
	bM = e6
	goto bB
bC:
	aR = bM
	goto bD
bE:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	bN = ff
	goto bF
bG:
	m.StepsLeft = b - 1
	fg = Fn4021(m, an, 18089328)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto bJ
	}
	aS = fg
	goto bH
bI:
	fj = *(*int32)(unsafe.Add(a, uint32(aS+248)))
	if fj != 0 {
		goto bK
	}
	fk = *(*int32)(unsafe.Add(a, uint32(aS+244)))
	bO = fk
bL:
	bQ = bO
	goto k
bK:
	bO = aR
	goto bL
au:
	v = n
	goto av
aw:
	if v != 0 {
		aU = P
		goto aA
	}
	*(*int64)(unsafe.Add(a, uint32(k)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = G
	ao = k + 12
	goto ax
ay:
	m.StepsLeft = b - 1
	fy = Fn8105(m, 3022, ao)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		d = ao
		e = G
		f = v
		g = 9
		goto a
	}
	aT = fy
	goto az
aB:
	aV = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	bR = base.B2i32(aV != -1)
	if bR != 0 {
		bS = 1
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = bS
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = aV
		ap = aV + bS
		aq = k + 12
		goto aC
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 8
	a2 = -1
	b6 = bR
	x = v
	goto aH
aD:
	H = 0
	fD = m.G1
	if fD == 2 {
		goto bM
	}
	ar = ap
	as = aq
	at = H
	au = H
	J = H
	bT = H
bN:
	fO = m.G1
	if fO == 2 {
		goto bO
	}
	aW = H
bP:
	fV = m.G1
	if fV == 0 {
		goto bQ
	}
	w = bT
	bV = H
bR:
	fX = m.G1
	if fX == 0 {
		goto bS
	}
	aX = J
bT:
	fY = m.G1
	bX = 0
	if base.B2i32(fY == bX)|base.B2i32(aW == bX) != 0 {
		goto bU
	}
	aY = aX
bV:
	f1 = m.G1
	if f1 == 0 {
		a0 = aY
		goto l
	}
	aZ = aY
bW:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(aW == 1) != 0 {
		goto bX
	}
	bZ = aZ
bY:
	a0 = bZ
l:
	f5 = m.G1
	if f5 == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gf = m.G1
	if gf == 1 {
		d = ap
		e = aq
		f = v
		g = 10
		goto a
	}
	b3 = b2
	goto aE
bM:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 24
	fH = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(I)))
	fJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(I)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(I)+12))
	fM = *(*int32)(unsafe.Add(a, uint32(I)+16))
	fN = *(*int32)(unsafe.Add(a, uint32(I)+20))
	ar = fI
	as = fJ
	at = fK
	au = fL
	J = fM
	bT = fN
	goto bN
n:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = b1
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ar
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = b0
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = w
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 24
	b2 = 0
	goto m
bO:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	aW = fU
	goto bP
bQ:
	fW = m.G0
	bU = fW - 16
	m.G0 = bU
	w = bU
	bV = base.B2i32(J == 0)
	goto bR
bS:
	if bV != 0 {
		aZ = J
		goto bW
	}
	cj = *(*int64)(unsafe.Add(a, uint32(J)+8))
	if !(1000000 <= uint64(cj)) {
		*(*int32)(unsafe.Add(a, uint32(w)+12)) = 0
		hM = *(*int64)(unsafe.Add(a, uint32(J)))
		*(*int64)(unsafe.Add(a, uint32(w))) = hM
		bW = base.I32_wrap_i64(cj) * 1000
		*(*int32)(unsafe.Add(a, uint32(w)+8)) = bW
		aX = bW
		goto bT
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 28
	a0 = -1
	goto l
bU:
	m.StepsLeft = b - 1
	fZ = Fn9690(m, ar, as, at, au, w)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		b0 = aX
		b1 = 0
		goto n
	}
	aY = fZ
	goto bV
bX:
	m.StepsLeft = b - 1
	f3 = Fn9690(m, ar, as, at, au, 0)
	a = m.M
	b = m.StepsLeft
	bY = 1
	f4 = m.G1
	if f4 == bY {
		b0 = aZ
		b1 = bY
		goto n
	}
	bZ = f3
	goto bY
bZ:
	m.G0 = w + 16
	b2 = a0
	goto m
aF:
	b4 = base.B2i32(0 <= L)
	if 0 <= L {
		z = L
		A = b4
		l = av
		goto b
	}
	b5 = b4
	goto aG
aI:
	gi = *(*int32)(unsafe.Add(a, _consts[22]))
	o = base.B2i32(gi != 27)
	goto aJ
aK:
	if o != 0 {
		a7 = a2
		goto aW
	}
	gk = *(*int32)(unsafe.Add(a, uint32(q)))
	aw = gk
	goto aL
aM:
	gm = m.G1
	if gm == 2 {
		goto b0
	}
	ax = aw
b1:
	gu = m.G1
	gv = m.G1
	if gv == 2 {
		goto b2
	}
	b7 = 0
b3:
	if base.B2i32(gu == 0)|base.B2i32(b7 == 0) != 0 {
		goto b4
	}
	b8 = ax
b5:
	gE = m.G1
	if gE == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gR = m.G1
	if gR == 1 {
		d = aw
		e = o
		f = x
		g = 11
		goto a
	}
	ay = cb
	goto aN
b0:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	ax = gt
	goto b1
b7:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = 0
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + ca
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = ax
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + ca
	cb = 0
	goto o
b2:
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy - 4
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	b7 = gB
	goto b3
b4:
	m.StepsLeft = b - 1
	gC = Fn4021(m, ax, 18089328)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		goto b7
	}
	b8 = gC
	goto b5
b6:
	b9 = *(*int32)(unsafe.Add(a, uint32(b8+24)))
	gF = *(*int32)(unsafe.Add(a, uint32(b9+16)))
	gG = *(*int32)(unsafe.Add(a, uint32(b9+20)))
	cb = base.B2i32(gF&(gG^-1)&10 != 0)
	goto o
aO:
	gT = base.B2i32(ay == 0)
	if ay == 0 {
		ai = gT
		E = o
		n = x
		goto d
	}
	gU = *(*int32)(unsafe.Add(a, uint32(q)))
	Q = gU
	goto aP
aQ:
	cc = gV
	goto aR
aS:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(c == 12) != 0 {
		goto b8
	}
	a3 = Q
b9:
	gZ = m.G1
	if gZ == 0 {
		ai = a3
		E = o
		n = x
		goto d
	}
	R = a3
	goto aT
b8:
	m.StepsLeft = b - 1
	gX = Fn8105(m, 3025, Q)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		d = Q
		e = o
		f = x
		g = 12
		goto a
	}
	a3 = gX
	goto b9
aU:
	g1 = m.G1
	if g1 == 2 {
		goto ca
	}
	az = R
cb:
	g8 = m.G1
	if g8 == 2 {
		goto cc
	}
	a4 = 0
cd:
	hf = m.G1
	cd = 0
	if base.B2i32(hf == cd)|base.B2i32(a4 == cd) != 0 {
		goto ce
	}
	a5 = az
cf:
	hi = m.G1
	if base.B2i32(hi == 0)|base.B2i32(a4 == 1) != 0 {
		goto cg
	}
p:
	hv = m.G1
	if hv == 1 {
		d = R
		e = o
		f = x
		g = 13
		goto a
	}
	goto aV
ca:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	az = g7
	goto cb
q:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = cf
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	cg = 4
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + cg
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ce
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + cg
	goto p
cc:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	a4 = he
	goto cd
ce:
	m.StepsLeft = b - 1
	hg = Fn4021(m, az, 18089328)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		ce = az
		cf = 0
		goto q
	}
	a5 = hg
	goto cf
cg:
	a6 = 1
	m.StepsLeft = b - 1
	hj = Fn8013(m, a5, a6)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == a6 {
		ce = a5
		cf = a6
		goto q
	}
	goto p
aX:
	*(*int32)(unsafe.Add(a, uint32(j+56))) = 16797435
	hy = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(j+44))) = hy
	S = a7
	goto c
aZ:
	if T < 0 {
		goto ch
	}
	ci = 16903489
ci:
	*(*int32)(unsafe.Add(a, uint32(j+56))) = ci
	hA = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(j+44))) = hA
	goto a0
ch:
	ci = 16904007
	goto ci
a1:
	m.G0 = k + 4112
	m.StepsLeft = b
	return S
}
func Fn5437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	R = 17970272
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
	bz = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bz
	c0 = *(*int32)(unsafe.Add(a, uint32(bz+28)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+12)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+328)))
	ay = c2
	az = ax
	goto aI
aJ:
	m.StepsLeft = b - 1
	c4 = Fn4474(m, ay, av, aw, R)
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
	Fn4467(m, u, w)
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
	W = 17970272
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
	bK = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bK
	dI = *(*int32)(unsafe.Add(a, uint32(bK+28)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+12)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+328)))
	aF = dK
	aG = aE
	goto aU
aV:
	m.StepsLeft = b - 1
	dM = Fn4474(m, aF, aC, aD, W)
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
	Fn4467(m, u, t)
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
	bR = 16937799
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
	y = *(*int32)(unsafe.Add(a, _consts[64]))
	aN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, _consts[65]))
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
	ec = *(*int32)(unsafe.Add(a, _consts[66]))
	aa = ec
	goto K
L:
	m.StepsLeft = b - 1
	Fn3993(m, aa, 16798924, 0)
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
	eh = *(*int32)(unsafe.Add(a, _consts[66]))
	ab = eh
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16798924, 0)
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
	em = *(*int32)(unsafe.Add(a, _consts[66]))
	ac = em
	goto W
X:
	m.StepsLeft = b - 1
	Fn3993(m, ac, 16798902, 0)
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
	er = *(*int32)(unsafe.Add(a, _consts[66]))
	ag = er
	ah = e - -64
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3993(m, ag, 16959944, ah)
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
	ew = *(*int32)(unsafe.Add(a, _consts[66]))
	aj = ew
	ak = e + 48
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3993(m, aj, 16909345, ak)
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
	eB = *(*int32)(unsafe.Add(a, _consts[66]))
	am = eB
	an = e + 32
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3993(m, am, 16906558, an)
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
	Fn3993(m, ap, 16784845, aq)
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
	Fn3993(m, bk, 16784904, e)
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
func Fn5490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, dl, dm, dn, do, dp, d, dq, dr, ds, dt, du, dv, dw, dx, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, c, X, L, bM, bd, av, aw int32
	var ax, C, bN, G, H, I, J, V, z, A, B, dI, dJ, dK, dL, dM int32
	var dN, dO, g, dP, bO, bP, be, ay, dQ, bQ, bR, dR, dS, dT, dU, dV int32
	var bS, dW, dX, az, bT, dY, bf, dZ, d0, d1, d2, d3, d4, d5, d6, bU int32
	var d7, d8, bg, d9, bV, ea, eb, bh, ec, ed, ee, ef, eg, eh, bW, ei int32
	var ej, ek, bX, el, aA, em, aB, en, bY, eo, ep, eq, er, es, et, eu int32
	var ag, ev, ew, ex, ey, ez, eA, eB, bZ, eC, eD, eE, b0, b1, bi, eF int32
	var b2, bj, eG, eH, b3, eI, eJ, eK, eL, eM, eN, b4, eO, eP, eQ, eR int32
	var eS, b5, b6, eT, Y, eU, b7, aC, eV, eW, eX, b8, eY, eZ, e0, e1 int32
	var ah, e2, b9, Z, aa, e3, ca, cb, bk, cc, cd, aD, ce, e4, cf, e5 int32
	var e6, e7, aE, N, D, O, P, e8, cg, e9, fa, fb, fc, fd, ai, fe int32
	var ff, fg, fh, fi, bl, bm, bn, bo, bp, fj, fk, fl, fm, fn, fo, fp int32
	var bq, fq, ch, fr, fs, aF, ft, ci, fu, fv, cj, ck, fw, fx, fy, fz int32
	var fA, fB, aj, fC, fD, fE, cl, fF, ak, fG, fH, fI, fJ, aG, fK, fL int32
	var fM, E, fN, fO, al, fP, cm, fQ, fR, fS, br, fT, ab, fU, fV, aH int32
	var fW, aI, fX, fY, fZ, f0, f1, am, f2, f3, f4, f5, f6, W, an, cn int32
	var co, cp, f7, f8, f9, ga, gb, gc, gd, aJ, ge, gf, cq, cr, ao, aK int32
	var ap, gg, cs, gh, ct, gi, gj, aL, gk, gl, gm, aM, bs, gn, ac, gp int32
	var gq, cu, gr, bt, gs, cv, gt, gu, gv, cw, gw, bu, gx, cx, aN, gy int32
	var bv, bw, bx, gz, gA, gB, gC, gD, gE, aq, gF, gG, gH, cy, gI, by int32
	var gJ, bz, gK, gL, aO, gM, gN, gO, gP, gQ, gR, cz, gS, gT, aP, bA int32
	var gU, gV, gW, gX, gY, gZ, g0, g1, cA, cB, bB, g2, g3, cC, g4, g5 int32
	var g6, g7, g8, g9, ha, cD, hb, hc, hd, cE, he, F, hf, hg, aQ, cF int32
	var cG, cH, bC, cI, hh, hi, cJ, cK, aR, aS, aT, K, S, T, Q, U int32
	var hj, cL, hk, hl, hm, hn, ho, cM, hp, hq, aU, cN, hr, hs, ht, hu int32
	var hv, hw, hx, cO, hy, hz, bD, hA, cP, hB, hC, cQ, hD, hE, hF, hG int32
	var hH, hI, hJ, cR, hK, hL, hM, cS, hN, R, hO, hP, aV, hQ, cT, cU int32
	var ar, as, cV, ad, at, cW, cX, hR, hS, cY, cZ, hT, hU, aW, ae, af int32
	var hV, c0, hW, hX, hY, hZ, h0, aX, h1, h2, h3, h4, aY, bE, bF, c1 int32
	var h5, h6, h7, h8, h9, ia, ib, c2, ic, id, bG, ie, c3, ig, ih, c4 int32
	var ii, ij, ik, il, im, in, io, aZ, ip, iq, ir, c5, is, a0, it, iu int32
	var iv, c6, iw, c7, bH, a1, c8, c9, da, db, dc, bI, a2, a3, a4, a5 int32
	var a6, a7, ix, iy, a8, au, iz, dd, iA, iB, iC, iD, iE, a9, iF, iG int32
	var iH, iI, ba, bJ, bK, de, iJ, iK, iL, iM, iN, iO, iP, df, iQ, iR int32
	var bL, iS, dg, iT, iU, dh, iV, iW, iX, iY, iZ, i0, i1, bb, i2, i3 int32
	var i4, di, i5, bc, i6, i7, i8, dj, dk, i9, ja, jb, jc, h, i, j int32
	var k, l, n, o, p, q, r, s, t, u, v, w, x, y, jd, je int32
	var jf, jg, jh, ji, e, jj, jk, jl int32
	_, _, _ = e0, i7, ja
	f = 0
	dl = m.G1
	if dl == 2 {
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
	dI = m.G1
	if dI == 2 {
		goto s
	}
	g = f
t:
	dP = m.G1
	if dP == 0 {
		goto u
	}
	be = bM
	ay = bN
v:
	dQ = m.G1
	bQ = 0
	if base.B2i32(dQ == bQ)|base.B2i32(g == bQ) != 0 {
		goto w
	}
	aA = be
x:
	em = m.G1
	if em == 0 {
		goto y
	}
	aB = bd
z:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	Y = aA
B:
	eU = m.G1
	if eU == 0 {
		goto C
	}
	aE = Y
	N = aB
	D = av
	O = aw
	P = ax
D:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	ak = aE
F:
	fG = m.G1
	if fG == 0 {
		goto G
	}
H:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
	aG = ak
J:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	E = V
L:
	fN = m.G1
	if fN == 0 {
		goto M
	}
	al = aG
N:
	fP = m.G1
	if al != 0 {
		goto O
	}
	cm = 1
P:
	if cm != 0 {
		goto Q
	}
	ab = al
R:
	fU = m.G1
	if fU == 0 {
		goto S
	}
	aH = L
T:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(g == 6) != 0 {
		goto U
	}
	by = aH
V:
	gJ = m.G1
	if gJ != 0 {
		goto W
	}
	bz = base.B2i32(by == 0)
X:
	gK = m.G1
	if gK == 0 {
		goto Y
	}
	aO = bz
Z:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(g == 7) != 0 {
		goto aa
	}
	F = P
ab:
	hf = m.G1
	if hf == 0 {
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
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(g == 8) != 0 {
		goto ae
	}
	R = C
af:
	hO = m.G1
	if hO == 0 {
		goto ag
	}
	aV = aR
ah:
	hQ = m.G1
	if hQ == 0 {
		goto ai
	}
	cT = aS
	cU = aT
	ar = z
	as = A
aj:
	cV = aV
	ad = cT
	at = cU
	cW = D
	cX = B
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hR = m.G1
	if hR == 0 {
		goto al
	}
	aW = cV
	ae = cW
	af = cX
am:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(g == 9) != 0 {
		goto an
	}
	a0 = aW
ao:
	it = m.G1
	if base.B2i32(it == 0)|base.B2i32(g == 10) != 0 {
		goto ap
	}
	c6 = a0
aq:
	iw = m.G1
	if iw == 0 {
		goto ar
	}
	da = c6
	db = ad
	dc = at
as:
	bI = da
	a2 = db
	a3 = dc
	a4 = ae
	a5 = ar
	a6 = as
	a7 = af
at:
	ix = m.G1
	if ix == 0 {
		goto au
	}
	a8 = c
	au = bI
av:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(g == 11) != 0 {
		goto aw
	}
	bc = a8
ax:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(g == 12) != 0 {
		goto ay
	}
az:
	dj = bc
	dk = au
aA:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(g == 13) != 0 {
		goto aB
	}
b:
	jc = m.G1
	if jc == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 72
	dp = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(d)))
	dr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	du = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dw = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dx = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dz = *(*int32)(unsafe.Add(a, uint32(d)+40))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+44))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+52))
	dD = *(*int32)(unsafe.Add(a, uint32(d)+56))
	dE = *(*int32)(unsafe.Add(a, uint32(d)+60))
	dF = *(*int32)(unsafe.Add(a, uint32(d)+64))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+68))
	dH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = dq
	X = dH
	L = dr
	bM = ds
	bd = dt
	av = du
	aw = dv
	ax = dw
	C = dy
	bN = dx
	G = dz
	H = dA
	I = dB
	J = dC
	V = dD
	z = dE
	A = dF
	B = dG
	goto r
a:
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = y
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 4
	ji = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ji)))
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
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 72
	m.StepsLeft = b
	return 0
s:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	g = dO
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
	dR = m.G1
	if dR == 2 {
		goto aD
	}
	az = X
	bT = bR
aE:
	dY = m.G1
	if dY != 0 {
		goto aF
	}
	bf = 0
aG:
	dZ = m.G1
	d0 = m.G1
	if d0 == 2 {
		goto aH
	}
	bU = bR
aI:
	if base.B2i32(dZ == 0)|base.B2i32(bU == 0) != 0 {
		goto aJ
	}
	bg = az
aK:
	d9 = m.G1
	if d9 == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	el = m.G1
	if el == 1 {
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
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = 0
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 4
	eh = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = az
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = bf
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 8
	bX = 0
	goto f
aD:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 8
	dV = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(bS)))
	dX = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	az = dW
	bT = dX
	goto aE
aF:
	bf = bT
	goto aG
aH:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bU = d6
	goto aI
aJ:
	m.StepsLeft = b - 1
	d7 = Fn3568(m, az)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		goto aM
	}
	bg = d7
	goto aK
aL:
	if bg < 0 {
		bh = bf
		goto g
	}
	bV = bg & 16777215
	ea = *(*int32)(unsafe.Add(a, _consts[50]))
	if ea <= bV {
		bh = 0
		goto g
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bV<<4)+uint32(_consts[51])))
	bh = eb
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
	eo = m.G1
	if eo == 2 {
		goto aN
	}
	ag = X
aO:
	ev = m.G1
	if ev == 2 {
		goto aP
	}
	bZ = bY
aQ:
	eC = m.G1
	eD = m.G1
	if eD != 0 {
		goto aR
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	b0 = eE & 8
aS:
	if b0 != 0 {
		goto aT
	}
	b1 = 1
aU:
	bi = 0
	eF = m.G1
	if base.B2i32(eF == bi)|base.B2i32(bZ == bi) != 0 {
		goto aV
	}
	b2 = bi
aW:
	if b2 != 0 {
		goto aX
	}
	b3 = ag
aY:
	eI = m.G1
	if eI == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	b6 = 1
	eT = m.G1
	if eT == b6 {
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
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ag = eu
	goto aO
a0:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = bj
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + b4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = ag
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + b4
	b5 = 0
	goto h
aP:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	bZ = eB
	goto aQ
aR:
	b0 = bY
	goto aS
aT:
	b1 = eC
	goto aU
aV:
	b2 = b1
	goto aW
aX:
	bj = 0
	m.StepsLeft = b - 1
	eG = Fn7532(m, bj, ag, bj)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto a0
	}
	b3 = eG
	goto aY
aZ:
	b5 = b3
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(aB))) = Y
	b7 = Y + 16
	aC = c + 8
	eV = *(*int32)(unsafe.Add(a, uint32(aC)))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+1)))
	if eW&32 != 0 {
		goto a1
	}
	b8 = b7
a2:
	eY = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	m.StepsLeft = b - 1
	Fn9587(m, eV+8, b8, eY)
	a = m.M
	b = m.StepsLeft
	eZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.StepsLeft = b - 1
	e0 = Fn9308(m, 16949928, 3, eZ+40)
	a = m.M
	b = m.StepsLeft
	e1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	ah = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ah
	e2 = *(*int32)(unsafe.Add(a, uint32(ah+108)))
	if uint32(e2) < 4 {
		aD = -1
		goto c
	}
	b9 = ah + 104
	m.StepsLeft = b - 1
	Fn8091(m, b9)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(b9)))
	aa = *(*int32)(unsafe.Add(a, uint32(ah+100)))
	e3 = base.B2i32(uint32(aa) <= uint32(Z))
	if e3 == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(e1+28))) = aD
	ce = 4
	e4 = *(*int32)(unsafe.Add(a, uint32(c)))
	cf = *(*int32)(unsafe.Add(a, uint32(c+12)))
	e5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	e6 = *(*int32)(unsafe.Add(a, uint32(cf+ce)))
	e7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = e6
	N = e7
	D = e4
	O = c + ce
	P = e5
	goto D
a1:
	eX = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = eX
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
	cg = 0
	e9 = m.G1
	if e9 == 2 {
		goto a9
	}
	bl = D
	bm = P
	bn = aE
	bo = N
	bp = cg
ba:
	fj = m.G1
	if fj == 2 {
		goto bb
	}
	bq = cg
bc:
	fq = m.G1
	ch = 0
	if base.B2i32(fq == ch)|base.B2i32(bq == ch) != 0 {
		goto bd
	}
	aF = bp
be:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(bq == 1) != 0 {
		goto bf
	}
bg:
	fv = m.G1
	if fv == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fF = m.G1
	if fF == 1 {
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
	ak = cl
	goto F
a9:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 20
	fd = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(ai)))
	ff = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fg = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	bl = fe
	bm = ff
	bn = fg
	bo = fh
	bp = fi
	goto ba
j:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = ck
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = bl
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = cj
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 20
	cl = 0
	goto i
bb:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	bq = fp
	goto bc
bd:
	m.StepsLeft = b - 1
	fr = Fn4592(m, 576)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		cj = bp
		ck = 0
		goto j
	}
	aF = fr
	goto be
bf:
	m.StepsLeft = b - 1
	Fn9363(m, bl, aF, bm, bn, bo)
	a = m.M
	b = m.StepsLeft
	ci = 1
	fu = m.G1
	if fu == ci {
		cj = aF
		ck = ci
		goto j
	}
	goto bg
bh:
	cl = aF
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(O))) = ak
	goto H
I:
	m.StepsLeft = b - 1
	fI = Fn9370(m, ak)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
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
	aG = fI
	goto J
K:
	m.StepsLeft = b - 1
	fL = Fn5491(m, c, aG, L)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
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
	E = fL
	goto L
M:
	fO = *(*int32)(unsafe.Add(a, _consts[67]))
	al = fO
	goto N
O:
	cm = fP
	goto P
Q:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(g == 5) != 0 {
		goto bi
	}
	br = al
bj:
	fT = m.G1
	if fT == 0 {
		goto bk
	}
bl:
	ab = br
	goto R
bi:
	m.StepsLeft = b - 1
	fR = Fn7939(m, 16912690, 14)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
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
	br = fR
	goto bj
bk:
	*(*int32)(unsafe.Add(a, _consts[67])) = br
	goto bl
S:
	fV = *(*int32)(unsafe.Add(a, _consts[55]))
	aH = fV
	goto T
U:
	aI = 0
	fX = m.G1
	if fX == 2 {
		goto bm
	}
	W = aH
	an = ab
	cn = aI
	co = aI
	cp = aI
bn:
	f7 = m.G1
	if f7 == 2 {
		goto bo
	}
	aJ = aI
bp:
	ge = m.G1
	if ge == 0 {
		goto bq
	}
	ao = cn
	aK = co
	ap = cp
br:
	gg = m.G1
	if aK != 0 {
		goto bs
	}
	cs = 1
bt:
	if cs == 0 {
		aN = ao
		goto d
	}
	gh = m.G1
	ct = 0
	if base.B2i32(gh == ct)|base.B2i32(aJ == ct) != 0 {
		goto bu
	}
	aL = aK
bv:
	gk = m.G1
	if gk == 0 {
		goto bw
	}
	aM = ao
	bs = aL
bx:
	gn = m.G1
	if gn == 0 {
		goto by
	}
	ac = aM
bz:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(aJ == 1) != 0 {
		goto bA
	}
	bt = bs
bB:
	gs = m.G1
	if bt != 0 {
		goto bC
	}
	cv = 1
bD:
	if cv == 0 {
		bu = ac
		goto k
	}
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(aJ == 2) != 0 {
		goto bE
	}
	cw = W
bF:
	gw = m.G1
	if cw|gw == 0 {
		aN = ac
		goto d
	}
	bu = ac
k:
	gx = m.G1
	if gx != 0 {
		goto bG
	}
	cx = 6
bH:
	aN = cx
d:
	gy = m.G1
	if gy == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gI = m.G1
	if gI == 1 {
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
	by = cy
	goto V
bm:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 20
	f1 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(am)))
	f3 = *(*int32)(unsafe.Add(a, uint32(am)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	f5 = *(*int32)(unsafe.Add(a, uint32(am)+16))
	f6 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	W = f2
	an = f6
	cn = f3
	co = f4
	cp = f5
	goto bn
e:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = bx
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = W
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = ap
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 20
	cy = 0
	goto l
bo:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	aJ = gd
	goto bp
bq:
	gf = m.G0
	cq = gf - 16
	m.G0 = cq
	cr = 0
	ao = cr
	aK = base.B2i32(W == cr)
	ap = cq
	goto br
bs:
	cs = gg
	goto bt
bu:
	m.StepsLeft = b - 1
	gi = Fn8548(m, W, an, ap)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		bv = ao
		bw = aK
		bx = 0
		goto e
	}
	aL = gi
	goto bv
bw:
	gl = base.B2i32(aL == 0)
	if aL == 0 {
		aN = ao
		goto d
	}
	gm = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	aM = base.B2i32(gm != 10)
	bs = gl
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
	gq = Fn8529(m, W, an, 0)
	a = m.M
	b = m.StepsLeft
	cu = 1
	gr = m.G1
	if gr == cu {
		bv = ac
		bw = bs
		bx = cu
		goto e
	}
	bt = gq
	goto bB
bC:
	cv = gs
	goto bD
bE:
	m.StepsLeft = b - 1
	gu = Fn8527(m, W, an)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		bv = ac
		bw = bt
		bx = 2
		goto e
	}
	cw = gu
	goto bF
bG:
	cx = bu
	goto bH
bI:
	m.G0 = ap + 16
	cy = aN
	goto l
W:
	bz = by
	goto X
Y:
	if bz != 0 {
		goto b
	}
	gL = *(*int32)(unsafe.Add(a, _consts[55]))
	aO = gL
	goto Z
aa:
	gN = m.G1
	if gN == 2 {
		goto bJ
	}
	aP = aO
	bA = ab
bK:
	gU = m.G1
	gV = m.G1
	if gV == 2 {
		goto bL
	}
	cA = 0
bM:
	if base.B2i32(gU == 0)|base.B2i32(cA == 0) != 0 {
		goto bN
	}
	cC = aP
bO:
	g4 = m.G1
	if g4 == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	he = m.G1
	if he == 1 {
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
	F = cE
	goto ab
bJ:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 8
	gR = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(cz)))
	gT = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	aP = gS
	bA = gT
	goto bK
bQ:
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = bB
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 + 4
	ha = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aP
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = bA
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 8
	cE = 0
	goto m
bL:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	cA = g1
	goto bM
bN:
	cB = 1
	bB = 0
	m.StepsLeft = b - 1
	g2 = Fn8538(m, aP, bA, cB, bB, bB)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == cB {
		goto bQ
	}
	cC = g2
	goto bO
bP:
	cE = cC
	goto m
ac:
	if F == 0 {
		goto b
	}
	if F&3 != 0 {
		goto b
	}
	hg = *(*int32)(unsafe.Add(a, uint32(F)))
	if hg&31 != 8 {
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	cF = aQ + 380
	cG = *(*int32)(unsafe.Add(a, uint32(aQ+172)))
	cH = *(*int32)(unsafe.Add(a, uint32(aQ+176)))
	bC = *(*int32)(unsafe.Add(a, uint32(cF)))
	cI = bC << 2
	hh = *(*int32)(unsafe.Add(a, uint32(aQ+388)))
	hi = *(*int32)(unsafe.Add(a, uint32(cI+hh-4)))
	cJ = cG + hi
	cK = base.B2i32(cH == cJ)
	aR = bC - cK
	aS = bC
	aT = cI
	K = cF
	S = cG
	T = cH
	Q = cJ
	U = cK
	goto ad
ae:
	cL = 0
	hk = m.G1
	if hk == 2 {
		goto bR
	}
	aU = aR
	cN = cL
bS:
	hr = m.G1
	if hr == 2 {
		goto bT
	}
	cO = cL
bU:
	hy = m.G1
	if hy == 0 {
		goto bV
	}
	bD = cN
bW:
	hA = m.G1
	cP = 0
	if base.B2i32(hA == cP)|base.B2i32(cO == cP) != 0 {
		goto bX
	}
	cQ = aU
bY:
	hD = m.G1
	if hD == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hN = m.G1
	if hN == 1 {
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
	R = cS
	goto af
bR:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 8
	ho = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(cM)))
	hq = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	aU = hp
	cN = hq
	goto bS
b0:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = 0
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 4
	hJ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aU
	*(*int32)(unsafe.Add(a, uint32(cR)+4)) = bD
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM + 8
	cS = 0
	goto n
bT:
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu - 4
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	cO = hx
	goto bU
bV:
	hz = *(*int32)(unsafe.Add(a, _consts[18]))
	bD = hz
	goto bW
bX:
	m.StepsLeft = b - 1
	hB = Fn3063(m, bD, aU)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		goto b0
	}
	cQ = hB
	goto bY
bZ:
	cS = cQ
	goto n
ag:
	hP = *(*int32)(unsafe.Add(a, uint32(K)))
	aV = base.B2i32(hP == 1)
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
	cT = 4
	cU = 0
	ar = K + 8
	as = c + 100
	goto aj
al:
	hS = *(*int32)(unsafe.Add(a, uint32(ar)))
	cY = ad + hS
	cZ = *(*int32)(unsafe.Add(a, uint32(cY-4)))
	hT = *(*int32)(unsafe.Add(a, uint32(cY)))
	hU = *(*int32)(unsafe.Add(a, uint32(as)))
	aW = hT - cZ
	ae = hU
	af = S + cZ
	goto am
an:
	c0 = 0
	hW = m.G1
	if hW == 2 {
		goto b1
	}
	aY = af
	bE = aW
	bF = ae
	c1 = c0
b2:
	h5 = m.G1
	if h5 == 2 {
		goto b3
	}
	c2 = c0
b4:
	ic = m.G1
	if ic == 0 {
		goto b5
	}
	bG = c1
b6:
	ie = m.G1
	c3 = 0
	if base.B2i32(ie == c3)|base.B2i32(c2 == c3) != 0 {
		goto b7
	}
	c4 = aY
b8:
	ii = m.G1
	if ii == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	is = m.G1
	if is == 1 {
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
	a0 = c5
	goto ao
b1:
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ - 16
	h0 = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(h0)))
	h1 = *(*int32)(unsafe.Add(a, uint32(aX)))
	h2 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	h3 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	h4 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aY = h1
	bE = h2
	bF = h3
	c1 = h4
	goto b2
ca:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = 0
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = bG
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 16
	c5 = 0
	goto o
b3:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 4
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	c2 = ib
	goto b4
b5:
	id = *(*int32)(unsafe.Add(a, _consts[7]))
	bG = id
	goto b6
b7:
	m.StepsLeft = b - 1
	ig = Fn7527(m, bG, aY, bE, bF)
	a = m.M
	b = m.StepsLeft
	ih = m.G1
	if ih == 1 {
		goto ca
	}
	c4 = ig
	goto b8
b9:
	c5 = c4
	goto o
ap:
	m.StepsLeft = b - 1
	iu = Fn3077(m, R, a0)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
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
	c6 = iu
	goto aq
ar:
	c7 = ad + 4
	bH = 1
	a1 = at + bH
	c8 = *(*int32)(unsafe.Add(a, uint32(K)))
	c9 = base.B2i32(uint32(a1) < uint32(c8-bH))
	if uint32(a1) < uint32(c8-bH) {
		cV = c9
		ad = c7
		at = a1
		cW = ae
		cX = af
		goto ak
	}
	da = c9
	db = c7
	dc = a1
	goto as
au:
	if U != 0 {
		dj = c
		dk = bI
		goto aA
	}
	iy = *(*int32)(unsafe.Add(a, uint32(c+100)))
	a8 = iy
	au = T - Q
	goto av
aw:
	dd = 0
	iA = m.G1
	if iA == 2 {
		goto cb
	}
	ba = Q
	bJ = au
	bK = a8
	de = dd
cc:
	iJ = m.G1
	if iJ == 2 {
		goto cd
	}
	df = dd
ce:
	iQ = m.G1
	if iQ == 0 {
		goto cf
	}
	bL = de
cg:
	iS = m.G1
	dg = 0
	if base.B2i32(iS == dg)|base.B2i32(df == dg) != 0 {
		goto ch
	}
	dh = ba
ci:
	iV = m.G1
	if iV == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	i5 = m.G1
	if i5 == 1 {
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
	bc = di
	goto ax
cb:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 16
	iE = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = *(*int32)(unsafe.Add(a, uint32(a9)))
	iG = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	ba = iF
	bJ = iG
	bK = iH
	de = iI
	goto cc
ck:
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = 0
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 4
	i1 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = bL
	i2 = m.G2
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i4 + 16
	di = 0
	goto p
cd:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 4
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	df = iP
	goto ce
cf:
	iR = *(*int32)(unsafe.Add(a, _consts[7]))
	bL = iR
	goto cg
ch:
	m.StepsLeft = b - 1
	iT = Fn7527(m, bL, ba, bJ, bK)
	a = m.M
	b = m.StepsLeft
	iU = m.G1
	if iU == 1 {
		goto ck
	}
	dh = iT
	goto ci
cj:
	di = dh
	goto p
ay:
	m.StepsLeft = b - 1
	i7 = Fn3077(m, R, bc)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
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
	ja = Fn4775(m, F, X, R)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		h = dj
		i = dk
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
func Fn5773(m *base.Module, l0 int32) int32 {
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
	dv = *(*int32)(unsafe.Add(a, _consts[68]))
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
	dO = Fn8649(m, aq, aR, aS, aT, bI)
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
	ep = *(*int32)(unsafe.Add(a, _consts[60]))
	at = ep
	au = bX ^ T - bX
	goto aQ
aR:
	aZ = 1
	m.StepsLeft = c - 1
	er = Fn3252(m, at, aZ, aZ)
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
	eI = *(*int32)(unsafe.Add(a, _consts[69]))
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
	e1 = Fn8649(m, ay, a2, a3, a4, b8)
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
	fA = Fn6094(m, H, 5, 16860765, 3377)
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
	fT = Fn4613(m, V, A, cq, aF)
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
	f7 = Fn5901(m, o)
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 16904007
	gb = *(*int32)(unsafe.Add(a, _consts[66]))
	aL = gb
	goto ag
ah:
	m.StepsLeft = c - 1
	Fn3993(m, aL, 16812945, g)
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
	Fn3993(m, bn, 16787676, cJ)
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
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 16867947
	gN = *(*int32)(unsafe.Add(a, _consts[66]))
	aM = g + 16
	aN = gN
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn3993(m, aN, 16812945, aM)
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
	g7 = *(*int32)(unsafe.Add(a, _consts[70]))
	bu = g7
	goto bI
bJ:
	cZ = 0
	m.StepsLeft = c - 1
	Fn3993(m, bu, 16902570, cZ)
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
func Fn5907(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, d2, d3, d4, d5, d6, y, d7, d8, d9, ea, eb, as, at, b1, b2 int32
	var V, ec, ed, ee, ef, eg, eh, ei, g, ej, ek, b3, W, h, el, b4 int32
	var em, au, av, en, b5, bd, eo, ep, eq, er, es, G, et, eu, ev, ew int32
	var ex, ey, be, aw, ax, ay, b6, b7, ez, eA, eB, eC, eD, eE, eF, bf int32
	var eG, eH, bg, b8, eI, eJ, eK, az, aA, bh, eL, b9, ca, eM, eN, l int32
	var eO, eP, cb, aB, aC, bi, eQ, cc, cd, ce, eR, cf, cg, ch, ci, eS int32
	var cj, eT, eU, ck, cl, cm, cn, eV, eW, eX, eY, eZ, e0, H, e1, e2 int32
	var e3, co, e4, e, e5, e6, cp, bj, e7, cq, e8, e9, I, i, fa, aD int32
	var fb, X, cr, bk, fc, aE, fd, cs, J, z, fe, ff, bl, ct, cu, fg int32
	var aF, aG, aH, fh, bm, fi, fj, fk, fl, fm, K, fn, fo, fp, fq, fr int32
	var fs, bn, aI, aJ, aK, cv, cw, ft, fu, fv, fw, fx, fy, fz, bo, fA int32
	var fB, bp, cx, fC, fD, fE, aL, aM, bq, fF, cy, cz, fG, fH, n, fI int32
	var fJ, cA, aN, aO, br, fK, cB, cC, cD, fL, cE, cF, cG, cH, fM, cI int32
	var fN, fO, cJ, cK, cL, cM, fP, fQ, fR, fS, fT, fU, L, fV, fW, fX int32
	var cN, fY, f, fZ, cO, f0, N, A, O, f1, f2, cP, cQ, f3, f4, f5 int32
	var f6, f7, f8, bs, f9, ga, gb, aP, B, bt, gc, gd, ge, gf, gg, gh int32
	var gi, Y, gj, cR, gk, gl, Z, gm, gn, cS, gp, bu, gq, gr, gs, gt int32
	var gu, bv, gv, gw, gx, aa, cT, cU, gy, gz, gA, gB, gC, gD, gE, cV int32
	var gF, cW, gG, aQ, aR, gH, cX, bw, gI, gJ, C, gK, bx, cY, gL, cZ int32
	var c0, gM, gN, gO, gP, gQ, gR, by, gS, gT, gU, c1, c2, gV, c3, c4 int32
	var aS, gW, gX, gY, aT, gZ, bz, g0, g1, g2, g3, g4, ab, g5, g6, g7 int32
	var o, c5, c6, g8, g9, ha, hb, hc, hd, he, P, hf, c7, bA, p, hg int32
	var hh, c8, c9, hi, j, hj, Q, ac, hk, da, hl, hm, hn, ad, ho, db int32
	var hp, hq, hr, hs, ht, bB, hu, ae, af, hv, hw, hx, hy, hz, dc, hA int32
	var ag, ah, ai, hB, hC, hD, hE, hF, hG, aj, hH, hI, hJ, bC, hK, dd int32
	var hL, aU, aV, aW, hM, hN, hO, hP, hQ, hR, bD, hS, hT, hU, de, hV int32
	var bE, hW, df, hX, hY, hZ, h0, aX, aY, h1, bF, h2, h3, h4, h5, h6 int32
	var R, h7, h8, h9, ia, ib, ic, bG, aZ, a0, a1, dg, dh, id, ie, ig int32
	var ih, ii, ij, ik, bH, il, im, bI, di, in, io, ip, a2, a3, bJ, iq int32
	var dj, dk, ir, is, q, it, iu, dl, a4, a5, bK, iv, dm, dn, do, iw int32
	var dp, dq, dr, ds, ix, dt, iy, iz, du, dv, dw, dx, iA, iB, iC, iD int32
	var iE, iF, S, iG, iH, iI, dy, iJ, k, iK, dz, iL, dA, dB, dC, ak int32
	var bL, bM, iM, iN, iO, dD, al, bN, bO, iP, a6, iQ, iR, dE, dF, bP int32
	var iS, dG, iT, iU, iV, iW, iX, dH, iY, bQ, iZ, i0, i1, i2, i3, i4 int32
	var i5, bR, i6, dI, i7, i8, a7, i9, ja, dJ, jb, dK, jc, dL, dM, jd int32
	var je, jf, jg, jh, ji, dN, jj, jk, jl, dO, jm, dP, am, jn, dQ, jo int32
	var jp, jq, dR, d, jr, r, s, t, u, v, js, jt, ju, jv, jw, jx int32
	var D, jy, jz, jA int32
	var dS, jB, jC, dT, an, dU, c, jD, dV, bS, ao, dW, jE, jF, ap, T float64
	var jG, a8, jH, a9, ba, bb, bc, jI, bT, aq, ar, jJ, U, dX, bU, bV float64
	var dY, dZ, bW, bX, bY, bZ, d0, E, jK, b0, w, x float64
	var d1 int64
	F = 0
	dS = float64(0)
	d2 = m.G1
	if d2 == 2 {
		goto x
	}
	as = l0
	at = l1
	b1 = F
	b2 = F
	V = F
	dT = dS
	an = dS
y:
	ec = m.G1
	if ec == 2 {
		goto z
	}
	g = F
A:
	ej = m.G1
	if ej == 0 {
		goto B
	}
	W = b1
	h = b2
	c = dT
C:
	el = m.G1
	if el == 0 {
		goto D
	}
	au = as
	av = at
E:
	en = m.G1
	b5 = 0
	if base.B2i32(en == b5)|base.B2i32(g == b5) != 0 {
		goto F
	}
	e = au
G:
	e5 = m.G1
	if e5 == 0 {
		goto H
	}
	bj = av
I:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(g == 1) != 0 {
		goto J
	}
K:
	e9 = m.G1
	if e9 == 0 {
		d = e
		goto a
	}
	I = e
	i = bj
L:
	fa = m.G1
	if fa != 0 {
		goto M
	}
	aD = base.B2i32(i <= 0)
N:
	fb = m.G1
	if fb == 0 {
		goto O
	}
	J = aD
	z = V
	ao = an
P:
	fe = m.G1
	if fe == 0 {
		goto Q
	}
	aF = I
	aG = i
	aH = J
R:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(g == 2) != 0 {
		goto S
	}
	f = aF
T:
	fZ = m.G1
	if fZ == 0 {
		goto U
	}
	N = f
	A = aG
	O = aH
j:
	f1 = m.G1
	f2 = m.G1
	if f2 != 0 {
		goto V
	}
	cP = base.B2i32(uint32(A) < 15)
W:
	if cP != 0 {
		goto X
	}
	cQ = 1
Y:
	if cQ != 0 {
		goto Z
	}
	df = N
aa:
	hX = m.G1
	if hX == 0 {
		goto ab
	}
	aX = df
	aY = A
	U = ao
ac:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(g == 4) != 0 {
		goto ad
	}
	k = aX
ae:
	iK = m.G1
	if iK == 0 {
		goto af
	}
	dB = aY
	dC = O
	dY = c
	dZ = U
ag:
	ak = k
	bL = dB
	bM = dC
	bW = dY
	bX = dZ
ah:
	iM = m.G1
	if base.B2i32(iM == 0)|base.B2i32(g == 5) != 0 {
		goto ai
	}
aj:
	iO = m.G1
	if iO == 0 {
		d = ak
		goto a
	}
	dD = ak
	al = bL
	bN = bM
	bO = z
	bY = bW
	bZ = bX
ak:
	iP = m.G1
	if iP == 0 {
		goto al
	}
	a6 = dD
	E = bY
am:
	iQ = m.G1
	if iQ == 0 {
		goto an
	}
	bP = a6
ao:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(g == 6) != 0 {
		goto ap
	}
	dP = bP
aq:
	am = dP
ar:
	jn = m.G1
	dQ = 0
	if base.B2i32(jn == dQ)&base.B2i32(dQ <= al) != 0 {
		d = am
		goto a
	}
	jo = m.G1
	if base.B2i32(jo == 0)|base.B2i32(g == 7) != 0 {
		goto as
	}
	dR = am
at:
	d = dR
a:
	jr = m.G1
	if jr == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 36
	d6 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(d6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(y)))
	d8 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	jB = *(*float64)(unsafe.Add(a, uint32(y)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(y)+20))
	jC = *(*float64)(unsafe.Add(a, uint32(y)+24))
	ea = *(*int32)(unsafe.Add(a, uint32(y)+32))
	eb = *(*int32)(unsafe.Add(a, uint32(y)+4))
	as = d7
	at = eb
	b1 = d8
	b2 = d9
	V = ea
	dT = jB
	an = jC
	goto y
b:
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = v
	ju = m.G2
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(ju))) = jw + 4
	jx = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = t
	*(*float64)(unsafe.Add(a, uint32(D)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = h
	*(*float64)(unsafe.Add(a, uint32(D)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(D)+32)) = u
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA + 36
	m.StepsLeft = b
	return 0
z:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	g = ei
	goto A
B:
	ek = m.G0
	b3 = ek - 16
	m.G0 = b3
	dU = *(*float64)(unsafe.Add(a, uint32(as+12)))
	W = base.F64_ne(dU, float64(0))
	h = b3
	c = dU
	goto C
D:
	if W != 0 {
		I = as
		i = at
		goto L
	}
	if at <= 0 {
		d = 1
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b4
	em = *(*int32)(unsafe.Add(a, _consts[71]))
	au = b4
	av = em
	goto E
F:
	bd = 0
	eo = m.G1
	if eo == 2 {
		goto av
	}
	be = au
	aw = av
	ax = 4
	ay = 20
	b6 = bd
	b7 = bd
aw:
	ez = m.G1
	if ez == 2 {
		goto ax
	}
	bf = bd
ay:
	eG = m.G1
	if eG == 0 {
		goto az
	}
	az = be
	aA = b6
	bh = b7
aA:
	eL = m.G1
	b9 = 0
	if base.B2i32(eL == b9)|base.B2i32(bf == b9) != 0 {
		goto aB
	}
	l = az
aC:
	eO = m.G1
	eP = m.G1
	if eP != 0 {
		goto aD
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	if l&3 != 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if aB&31 != 26 {
		goto f
	}
	if aB&127002 == 53274 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aB & -131078
	cd = aB
	ce = cb
aE:
	eR = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	cf = cd
	cg = ce
	ch = base.B2i32(eR&64 == 0)
aF:
	if ch != 0 {
		goto aG
	}
	ci = 1
aH:
	if ci != 0 {
		goto aI
	}
aJ:
	eU = m.G1
	if eU == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e4 = m.G1
	if e4 == 1 {
		r = au
		s = av
		t = W
		u = V
		w = c
		x = an
		v = 0
		goto b
	}
	e = co
	goto G
av:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 24
	es = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(G)))
	eu = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ex = *(*int32)(unsafe.Add(a, uint32(G)+20))
	ey = *(*int32)(unsafe.Add(a, uint32(G)+4))
	be = et
	aw = ey
	ax = eu
	ay = ev
	b6 = ew
	b7 = ex
	goto aw
l:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = cn
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ck
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cl
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = bh
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 24
	co = 0
	goto k
ax:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	bf = eF
	goto ay
az:
	eH = m.G0
	bg = eH - 16
	m.G0 = bg
	b8 = 12
	eI = *(*int32)(unsafe.Add(a, uint32(be+28)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI+b8)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+328)))
	az = eK
	aA = bg
	bh = bg + b8
	goto aA
aB:
	ca = 1
	m.StepsLeft = b - 1
	eM = Fn4460(m, az, aw, ax, ca, ay, bh)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == ca {
		ck = az
		cl = ax
		cm = ay
		cn = 0
		goto l
	}
	l = eM
	goto aC
aD:
	cf = ax
	cg = ay
	ch = aw
	goto aF
f:
	aC = int32(uint32(cb-12) >> 2)
	bi = 127
	eQ = base.B2i32(uint32(aC) < uint32(bi))
	if uint32(aC) < uint32(bi) {
		goto aL
	}
	cc = bi
aM:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = cc<<19 | 1610612736
	cd = eQ
	ce = aC
	goto aE
aL:
	cc = aC
	goto aM
aG:
	ci = eO
	goto aH
aI:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(bf == 1) != 0 {
		goto aN
	}
aO:
	goto aJ
aN:
	m.StepsLeft = b - 1
	Fn4461(m, l)
	a = m.M
	b = m.StepsLeft
	cj = 1
	eT = m.G1
	if eT == cj {
		ck = l
		cl = cf
		cm = cg
		cn = cj
		goto l
	}
	goto aO
aK:
	m.G0 = aA + 16
	co = l
	goto k
H:
	*(*float64)(unsafe.Add(a, uint32(e+12))) = c
	if e == 0 {
		d = e
		goto a
	}
	if e&3 != 0 {
		d = e
		goto a
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	cp = e6 & 8
	if cp != 0 {
		d = e
		goto a
	}
	bj = cp
	goto I
J:
	m.StepsLeft = b - 1
	Fn8431(m, e)
	a = m.M
	b = m.StepsLeft
	cq = 1
	e8 = m.G1
	if e8 == cq {
		r = e
		s = bj
		t = W
		u = V
		w = c
		x = an
		v = cq
		goto b
	}
	goto K
M:
	aD = W
	goto N
O:
	if aD != 0 {
		dD = I
		al = i
		bN = aD
		bO = V
		bY = c
		bZ = an
		goto ak
	}
	X = h + 8
	d1 = base.I64_reinterpret_f64(c)
	cr = 2047
	bk = base.I32_wrap_i64(int64(uint64(d1)>>52)) & cr
	if bk != cr {
		goto aP
	}
	dV = c
aQ:
	bS = dV
m:
	aE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 0 < aE {
		goto aR
	}
	fd = base.I32_div_u_s(0-aE, int32(3))
	cs = fd ^ -1
aS:
	if 17-cs <= i {
		d = I
		goto a
	}
	J = aE
	z = base.B2i32(base.F64_gt(c, float64(0)) == 0)
	ao = bS
	goto P
aP:
	if bk != 0 {
		*(*int32)(unsafe.Add(a, uint32(X))) = bk - 1022
		dV = base.F64_reinterpret_i64(d1&-9218868437227405313 | 4602678819172646912)
		goto aQ
	}
	if base.F64_eq(c, float64(0)) == 0 {
		m.StepsLeft = b - 1
		jD = Fn9780(m, base.F64_mul(c, float64(1.8446744073709552e+19)), X)
		a = m.M
		b = m.StepsLeft
		fc = *(*int32)(unsafe.Add(a, uint32(X)))
		*(*int32)(unsafe.Add(a, uint32(X))) = fc + -64
		bS = jD
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
	bS = c
	goto m
aR:
	cs = int32(uint32(aE) >> 2)
	goto aS
Q:
	if z != 0 {
		N = I
		A = i
		O = J
		goto j
	}
	if 0 < J {
		goto aT
	}
	bl = int32(uint32(0-J) >> 2)
aU:
	ct = base.B2i32(bl <= i)
	if bl <= i {
		N = I
		A = i
		O = ct
		goto j
	}
	cu = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cu
	fg = *(*int32)(unsafe.Add(a, _consts[71]))
	aF = cu
	aG = fg
	aH = ct
	goto R
aT:
	ff = base.I32_div_u_s(J, int32(3))
	bl = ff ^ -1
	goto aU
S:
	bm = 0
	fi = m.G1
	if fi == 2 {
		goto aV
	}
	bn = aF
	aI = aG
	aJ = 4
	aK = 20
	cv = bm
	cw = bm
aW:
	ft = m.G1
	if ft == 2 {
		goto aX
	}
	bo = bm
aY:
	fA = m.G1
	if fA == 0 {
		goto aZ
	}
	aL = bn
	aM = cv
	bq = cw
a0:
	fF = m.G1
	cy = 0
	if base.B2i32(fF == cy)|base.B2i32(bo == cy) != 0 {
		goto a1
	}
	n = aL
a2:
	fI = m.G1
	fJ = m.G1
	if fJ != 0 {
		goto a3
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if n&3 != 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if aN&31 != 26 {
		goto g
	}
	if aN&127002 == 53274 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aN & -131078
	cC = aN
	cD = cA
a4:
	fL = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	cE = cC
	cF = cD
	cG = base.B2i32(fL&64 == 0)
a5:
	if cG != 0 {
		goto a6
	}
	cH = 1
a7:
	if cH != 0 {
		goto a8
	}
a9:
	fO = m.G1
	if fO == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fY = m.G1
	if fY == 1 {
		r = aF
		s = aG
		t = aH
		u = z
		w = c
		x = ao
		v = 2
		goto b
	}
	f = cN
	goto T
aV:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 24
	fm = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(K)))
	fo = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(K)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(K)+20))
	fs = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bn = fn
	aI = fs
	aJ = fo
	aK = fp
	cv = fq
	cw = fr
	goto aW
o:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cM
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(L))) = cJ
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = cL
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bq
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 24
	cN = 0
	goto n
aX:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	bo = fz
	goto aY
aZ:
	fB = m.G0
	bp = fB - 16
	m.G0 = bp
	cx = 12
	fC = *(*int32)(unsafe.Add(a, uint32(bn+28)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC+cx)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD+328)))
	aL = fE
	aM = bp
	bq = bp + cx
	goto a0
a1:
	cz = 1
	m.StepsLeft = b - 1
	fG = Fn4460(m, aL, aI, aJ, cz, aK, bq)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == cz {
		cJ = aL
		cK = aJ
		cL = aK
		cM = 0
		goto o
	}
	n = fG
	goto a2
a3:
	cE = aJ
	cF = aK
	cG = aI
	goto a5
g:
	aO = int32(uint32(cA-12) >> 2)
	br = 127
	fK = base.B2i32(uint32(aO) < uint32(br))
	if uint32(aO) < uint32(br) {
		goto bb
	}
	cB = br
bc:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = cB<<19 | 1610612736
	cC = fK
	cD = aO
	goto a4
bb:
	cB = aO
	goto bc
a6:
	cH = fI
	goto a7
a8:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(bo == 1) != 0 {
		goto bd
	}
be:
	goto a9
bd:
	m.StepsLeft = b - 1
	Fn4461(m, n)
	a = m.M
	b = m.StepsLeft
	cI = 1
	fN = m.G1
	if fN == cI {
		cJ = n
		cK = cE
		cL = cF
		cM = cI
		goto o
	}
	goto be
ba:
	m.G0 = aM + 16
	cN = n
	goto n
U:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 0
	if f == 0 {
		d = f
		goto a
	}
	if f&3 != 0 {
		d = f
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	f0 = base.B2i32(cO&8 == 0)
	if cO&8 == 0 {
		ak = f
		bL = f0
		bM = aH
		bW = c
		bX = ao
		goto ah
	}
	d = f
	goto a
V:
	cP = O
	goto W
X:
	cQ = f1
	goto Y
Z:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(g == 3) != 0 {
		goto bf
	}
	bE = N
bg:
	hW = m.G1
	if hW == 0 {
		d = bE
		goto a
	}
	df = bE
	goto aa
bf:
	f4 = m.G1
	if f4 == 2 {
		goto bh
	}
	aP = N
	B = A
	bt = F
bi:
	gc = m.G1
	if gc == 2 {
		goto bj
	}
	Y = F
bk:
	gj = m.G1
	cR = 0
	if base.B2i32(gj == cR)|base.B2i32(Y == cR) != 0 {
		goto bl
	}
	Z = aP
bm:
	gm = m.G1
	gn = m.G1
	if gn != 0 {
		goto bn
	}
	cS = base.B2i32(B+1073741824 < 0)
bo:
	if gm|cS != 0 {
		goto bp
	}
	c4 = 1
	aS = B<<(uint(c4)%32) | c4
bq:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(Y == 2) != 0 {
		goto br
	}
	aT = Z
bs:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(Y == 3) != 0 {
		goto bt
	}
	dd = aT
bu:
	hL = m.G1
	if hL == 0 {
		de = dd
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	hV = m.G1
	if hV == 1 {
		r = N
		s = A
		t = O
		u = z
		w = c
		x = ao
		v = 3
		goto b
	}
	bE = de
	goto bg
bh:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 12
	f8 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	ga = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	aP = f9
	B = gb
	bt = ga
	goto bi
e:
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = aW
	hO = m.G2
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = hQ + 4
	hR = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = aU
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = bt
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 12
	de = 0
	goto p
bj:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	Y = gi
	goto bk
bl:
	m.StepsLeft = b - 1
	gk = Fn6888(m, aP)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		aU = aP
		aV = B
		aW = 0
		goto e
	}
	Z = gk
	goto bm
bn:
	cS = bt
	goto bo
bp:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(Y == 1) != 0 {
		goto bv
	}
	c3 = B
bw:
	aS = c3
	goto bq
bv:
	bu = 0
	gq = m.G1
	if gq == 2 {
		goto bx
	}
	aa = B
	cT = bu
	cU = bu
by:
	gy = m.G1
	if gy == 2 {
		goto bz
	}
	cV = bu
bA:
	gF = m.G1
	if gF == 0 {
		goto bB
	}
	aQ = cT
	aR = cU
bC:
	gH = m.G1
	cX = 0
	if base.B2i32(gH == cX)|base.B2i32(cV == cX) != 0 {
		goto bD
	}
	C = aQ
bE:
	gK = m.G1
	if gK == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	c2 = 1
	gV = m.G1
	if gV == c2 {
		aU = Z
		aV = B
		aW = c2
		goto e
	}
	c3 = c1
	goto bw
bx:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 12
	gu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(bv)))
	gw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	aa = gv
	cT = gw
	cU = gx
	goto by
bG:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = 0
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(by))) = aa
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = aR
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 12
	c1 = 0
	goto q
bz:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cV = gE
	goto bA
bB:
	cW = aa >> 31
	gG = *(*int32)(unsafe.Add(a, _consts[60]))
	aQ = gG
	aR = cW ^ aa - cW
	goto bC
bD:
	bw = 1
	m.StepsLeft = b - 1
	gI = Fn3252(m, aQ, bw, bw)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == bw {
		goto bG
	}
	C = gI
	goto bE
bF:
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if bx&16384 != 0 {
		goto bH
	}
	gL = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = aR
	cZ = bx
	c0 = 1
bI:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = c0
	if aa < 0 {
		goto bJ
	}
bK:
	c1 = C
	goto q
bH:
	cY = bx&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(C))) = cY
	cZ = cY
	c0 = aR
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(C))) = cZ & -8193
	goto bK
br:
	m.StepsLeft = b - 1
	gX = Fn6887(m, Z, aS, 3867)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		aU = Z
		aV = aS
		aW = 2
		goto e
	}
	aT = gX
	goto bs
bt:
	bz = 0
	dW = float64(0)
	g0 = m.G1
	if g0 == 2 {
		goto bL
	}
	o = aT
	c5 = bz
	c6 = bz
	ap = dW
	T = dW
bM:
	g8 = m.G1
	if g8 == 2 {
		goto bN
	}
	P = bz
bO:
	hf = m.G1
	if hf == 0 {
		goto bP
	}
	bA = c5
	p = c6
bQ:
	hg = m.G1
	if hg == 0 {
		goto bR
	}
	ac = bA
bS:
	hk = m.G1
	da = 0
	if base.B2i32(hk == da)|base.B2i32(P == da) != 0 {
		goto bT
	}
	a8 = ap
bU:
	hm = m.G1
	if hm == 0 {
		goto bV
	}
	ad = o
bW:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(P == 1) != 0 {
		goto bX
	}
	a9 = T
bY:
	hq = m.G1
	if hq != 0 {
		goto bZ
	}
	ba = base.F64_div(a8, a9)
b0:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(P == 2) != 0 {
		goto b1
	}
	bB = ad
b2:
	hu = m.G1
	if hu == 0 {
		goto b3
	}
	ae = bB
	af = ac
	bb = ba
	bc = a9
r:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(P == 3) != 0 {
		goto b4
	}
	bT = bb
b5:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(P == 4) != 0 {
		goto b6
	}
	dc = ae
b7:
	hA = m.G1
	if hA == 0 {
		goto b8
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hK = m.G1
	if hK == 1 {
		aU = aT
		aV = aS
		aW = 3
		goto e
	}
	dd = bC
	goto bu
bL:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 28
	g4 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	g6 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	jE = *(*float64)(unsafe.Add(a, uint32(ab)+20))
	jF = *(*float64)(unsafe.Add(a, uint32(ab)+8))
	o = g5
	c5 = g6
	c6 = g7
	ap = jF
	T = jE
	goto bM
c:
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = ai
	hD = m.G2
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = hF + 4
	hG = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*float64)(unsafe.Add(a, uint32(aj)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = p
	*(*float64)(unsafe.Add(a, uint32(aj)+20)) = ar
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 28
	bC = 0
	goto h
bN:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	P = he
	goto bO
bP:
	c7 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	bA = c7 & 1
	p = c7
	goto bQ
bR:
	if bA == 0 {
		goto b9
	}
ca:
	j = *(*int32)(unsafe.Add(a, uint32(o+16)))
	if j&1 != 0 {
		ae = o
		af = j
		bb = ap
		bc = T
		goto r
	}
	if j == 0 {
		Q = j
		goto d
	}
	if j&2 != 0 {
		Q = j
		goto d
	}
	hj = *(*int32)(unsafe.Add(a, uint32(j)))
	if hj&31 == 10 {
		ae = o
		af = j
		bb = ap
		bc = T
		goto r
	}
	Q = j
d:
	ac = Q
	goto bS
b9:
	hh = base.B2i32(p == 0)
	if p == 0 {
		Q = hh
		goto d
	}
	c8 = p & 2
	if c8 != 0 {
		Q = c8
		goto d
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(p)))
	hi = base.B2i32(c9&31 != 10)
	if c9&31 != 10 {
		Q = hi
		goto d
	}
	goto ca
bT:
	m.StepsLeft = b - 1
	jG = Fn6118(m, p)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		ag = o
		ah = ac
		aq = ap
		ar = T
		ai = 0
		goto c
	}
	a8 = jG
	goto bU
bV:
	hn = *(*int32)(unsafe.Add(a, uint32(o+16)))
	ad = hn
	goto bW
bX:
	m.StepsLeft = b - 1
	jH = Fn6118(m, ad)
	a = m.M
	b = m.StepsLeft
	db = 1
	hp = m.G1
	if hp == db {
		ag = ad
		ah = ac
		aq = a8
		ar = T
		ai = db
		goto c
	}
	a9 = jH
	goto bY
bZ:
	ba = a8
	goto b0
b1:
	m.StepsLeft = b - 1
	hs = Fn5888(m, ba)
	a = m.M
	b = m.StepsLeft
	ht = m.G1
	if ht == 1 {
		ag = ad
		ah = ac
		aq = ba
		ar = a9
		ai = 2
		goto c
	}
	bB = hs
	goto b2
b3:
	bC = bB
	goto h
b4:
	m.StepsLeft = b - 1
	jI = Fn5942(m, p, af)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		ag = ae
		ah = af
		aq = bb
		ar = bc
		ai = 3
		goto c
	}
	bT = jI
	goto b5
b6:
	m.StepsLeft = b - 1
	hy = Fn5888(m, bT)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		ag = ae
		ah = af
		aq = bT
		ar = bc
		ai = 4
		goto c
	}
	dc = hy
	goto b7
b8:
	bC = dc
	goto h
ab:
	hY = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = hY
	m.StepsLeft = b - 1
	jJ = Fn9790(m, float64(10), base.F64_convert_i32_u(A))
	a = m.M
	b = m.StepsLeft
	hZ = *(*int32)(unsafe.Add(a, _consts[71]))
	h0 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aX = h0
	aY = hZ
	U = jJ
	goto ac
ad:
	bF = 0
	h2 = m.G1
	if h2 == 2 {
		goto cb
	}
	bG = aX
	aZ = aY
	a0 = 4
	a1 = 20
	dg = bF
	dh = bF
cc:
	id = m.G1
	if id == 2 {
		goto cd
	}
	bH = bF
ce:
	il = m.G1
	if il == 0 {
		goto cf
	}
	a2 = bG
	a3 = dg
	bJ = dh
cg:
	iq = m.G1
	dj = 0
	if base.B2i32(iq == dj)|base.B2i32(bH == dj) != 0 {
		goto ch
	}
	q = a2
ci:
	it = m.G1
	iu = m.G1
	if iu != 0 {
		goto cj
	}
	dl = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if q&3 != 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a4&31 != 26 {
		goto i
	}
	if a4&127002 == 53274 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a4 & -131078
	dn = a4
	do = dl
ck:
	iw = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	dp = dn
	dq = do
	dr = base.B2i32(iw&64 == 0)
cl:
	if dr != 0 {
		goto cm
	}
	ds = 1
cn:
	if ds != 0 {
		goto co
	}
cp:
	iz = m.G1
	if iz == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iJ = m.G1
	if iJ == 1 {
		r = aX
		s = aY
		t = O
		u = z
		w = c
		x = U
		v = 4
		goto b
	}
	k = dy
	goto ae
cb:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 24
	h6 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(R)))
	h8 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ia = *(*int32)(unsafe.Add(a, uint32(R)+16))
	ib = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ic = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bG = h7
	aZ = ic
	a0 = h8
	a1 = h9
	dg = ia
	dh = ib
	goto cc
t:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = dx
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(S))) = du
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = dv
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = dw
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = a3
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = bJ
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 24
	dy = 0
	goto s
cd:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 4
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	bH = ik
	goto ce
cf:
	im = m.G0
	bI = im - 16
	m.G0 = bI
	di = 12
	in = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	io = *(*int32)(unsafe.Add(a, uint32(in+di)))
	ip = *(*int32)(unsafe.Add(a, uint32(io+328)))
	a2 = ip
	a3 = bI
	bJ = bI + di
	goto cg
ch:
	dk = 1
	m.StepsLeft = b - 1
	ir = Fn4460(m, a2, aZ, a0, dk, a1, bJ)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == dk {
		du = a2
		dv = a0
		dw = a1
		dx = 0
		goto t
	}
	q = ir
	goto ci
cj:
	dp = a0
	dq = a1
	dr = aZ
	goto cl
i:
	a5 = int32(uint32(dl-12) >> 2)
	bK = 127
	iv = base.B2i32(uint32(a5) < uint32(bK))
	if uint32(a5) < uint32(bK) {
		goto cr
	}
	dm = bK
cs:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = dm<<19 | 1610612736
	dn = iv
	do = a5
	goto ck
cr:
	dm = a5
	goto cs
cm:
	ds = it
	goto cn
co:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(bH == 1) != 0 {
		goto ct
	}
cu:
	goto cp
ct:
	m.StepsLeft = b - 1
	Fn4461(m, q)
	a = m.M
	b = m.StepsLeft
	dt = 1
	iy = m.G1
	if iy == dt {
		du = q
		dv = dp
		dw = dq
		dx = dt
		goto t
	}
	goto cu
cq:
	m.G0 = a3 + 16
	dy = q
	goto s
af:
	dX = base.F64_floor(base.F64_mul(U, c))
	bU = base.F64_div(base.F64_add(dX, float64(1)), U)
	dz = base.F64_gt(bU, c)
	if dz != 0 {
		goto cv
	}
	bV = bU
cw:
	*(*float64)(unsafe.Add(a, uint32(k+12))) = bV
	if k == 0 {
		d = k
		goto a
	}
	if k&3 != 0 {
		d = k
		goto a
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	dA = iL & 8
	if dA != 0 {
		d = k
		goto a
	}
	dB = dA
	dC = dz
	dY = bV
	dZ = bU
	goto ag
cv:
	bV = base.F64_div(dX, U)
	goto cw
ai:
	m.StepsLeft = b - 1
	Fn8431(m, ak)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		r = ak
		s = bL
		t = bM
		u = z
		w = bW
		x = bX
		v = 5
		goto b
	}
	goto aj
al:
	d0 = base.F64_floor(bY)
	a6 = base.B2i32(base.F64_lt(d0, float64(1.073741824e+09)) == 0)
	E = d0
	goto am
an:
	if a6 != 0 {
		dF = a6
		goto u
	}
	iR = base.B2i32(base.F64_ge(E, float64(-1.073741824e+09)) == 0)
	if base.F64_ge(E, float64(-1.073741824e+09)) == 0 {
		dF = iR
		goto u
	}
	dE = 1
	am = base.I32_trunc_sat_f64_s(E)<<(uint(dE)%32) | dE
	goto ar
u:
	bP = dF
	goto ao
ap:
	dG = 0
	iT = m.G1
	if iT == 2 {
		goto cx
	}
	b0 = E
	bQ = dG
cy:
	iZ = m.G1
	if iZ == 2 {
		goto cz
	}
	bR = dG
cA:
	i6 = m.G1
	dI = 0
	if base.B2i32(i6 == dI)|base.B2i32(bR == dI) != 0 {
		goto cB
	}
	a7 = bQ
cC:
	i9 = m.G1
	if base.B2i32(i9 == 0)|base.B2i32(bR == 1) != 0 {
		goto cD
	}
	dK = a7
cE:
	jc = m.G1
	if jc == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	jm = m.G1
	if jm == 1 {
		r = bP
		s = al
		t = bN
		u = bO
		w = E
		x = bZ
		v = 6
		goto b
	}
	dP = dO
	goto aq
cx:
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW - 12
	iX = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(iX)))
	jK = *(*float64)(unsafe.Add(a, uint32(dH)))
	iY = *(*int32)(unsafe.Add(a, uint32(dH)+8))
	b0 = jK
	bQ = iY
	goto cy
w:
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = dM
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 4
	ji = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*float64)(unsafe.Add(a, uint32(dN))) = b0
	*(*int32)(unsafe.Add(a, uint32(dN)+8)) = dL
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 12
	dO = 0
	goto v
cz:
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 - 4
	i3 = m.G2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	bR = i5
	goto cA
cB:
	m.StepsLeft = b - 1
	i7 = Fn3299(m, b0)
	a = m.M
	b = m.StepsLeft
	i8 = m.G1
	if i8 == 1 {
		dL = bQ
		dM = 0
		goto w
	}
	a7 = i7
	goto cC
cD:
	m.StepsLeft = b - 1
	ja = Fn3267(m, a7)
	a = m.M
	b = m.StepsLeft
	dJ = 1
	jb = m.G1
	if jb == dJ {
		dL = a7
		dM = dJ
		goto w
	}
	dK = ja
	goto cE
cF:
	dO = dK
	goto v
as:
	m.StepsLeft = b - 1
	jp = Fn5908(m, am, al)
	a = m.M
	b = m.StepsLeft
	jq = m.G1
	if jq == 1 {
		r = am
		s = al
		t = bN
		u = bO
		w = E
		x = bZ
		v = 7
		goto b
	}
	dR = jp
	goto at
au:
	m.G0 = h + 16
	m.StepsLeft = b
	return d
}
func Fn6676(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, ct, cu, cv, cw, cx, D, cy, cz, cA, cB, cC, cD, cE, cF, c int32
	var q, bp, n, U, aV, o, p, cG, cH, cI, cJ, cK, cL, cM, d, cN int32
	var ad, cO, bq, cP, aW, cQ, aX, ae, cR, br, aY, cS, cT, af, cU, bs int32
	var ag, ah, cV, bt, bu, cW, aZ, O, cX, ai, cY, cZ, bv, c0, aj, c1 int32
	var e, c2, c3, c4, bw, c5, bx, a0, c6, c7, c8, u, r, c9, da, ak int32
	var db, dc, dd, a1, de, df, al, dg, dh, di, am, dj, by, dk, dl, dm int32
	var a2, bz, an, a3, dn, do, dp, ao, dq, bA, dr, bB, E, bC, bD, P int32
	var bE, F, bF, Q, ds, ap, bG, dt, du, bH, dv, aq, ar, V, as, dw int32
	var dx, dy, at, dz, bI, dA, a4, au, av, W, aw, ax, dB, dC, dD, ay int32
	var dE, bJ, bK, bL, v, bM, bN, dF, bO, bP, a5, a6, w, G, X, dG int32
	var dH, dI, dJ, dK, dL, dM, dN, az, dO, dP, dQ, dR, dS, dT, dU, bQ int32
	var dV, bR, dW, aA, bS, aB, dX, bT, dY, dZ, bU, d0, d1, d2, d3, d4 int32
	var d5, bV, d6, d7, d8, d9, ea, a7, eb, R, bW, ec, aC, ed, ee, ef int32
	var eg, bX, aD, eh, a8, Y, aE, J, ei, bY, ej, a9, ek, el, em, en int32
	var eo, ba, ep, eq, er, Z, bZ, b0, es, et, eu, ev, ew, ex, ey, b1 int32
	var ez, b2, eA, aF, aG, eB, b3, bb, eC, eD, K, eE, bc, b4, eF, b5 int32
	var b6, eG, eH, eI, eJ, eK, eL, bd, eM, eN, eO, b7, eP, b8, S, eQ int32
	var aa, ab, eR, b9, eS, eT, eU, eV, eW, be, eX, eY, eZ, L, bf, ca int32
	var e0, e1, e2, e3, e4, e5, e6, bg, e7, e8, aH, aI, aJ, e9, cb, cc int32
	var fa, fb, aK, fc, fd, fe, cd, ff, fg, bh, fh, ce, fi, fj, cf, cg int32
	var fk, fl, fm, fn, fo, fp, bi, fq, fr, fs, ch, ft, aL, fu, fv, fw int32
	var aM, fx, ci, fy, bj, aN, aO, T, aP, aQ, fz, fA, fB, cj, fC, fD int32
	var fE, aR, fF, fG, fH, bk, fI, x, y, z, t, A, B, fJ, bl, fK int32
	var fL, fM, fN, fO, aS, fP, fQ, fR, fS, C, ac, aT, ck, fT, fU, fV int32
	var fW, fX, fY, fZ, bm, f0, f1, cl, N, cm, f2, f3, f4, f5, f6, f7 int32
	var cn, co, f8, f9, ga, bn, gb, bo, gc, gd, cp, cq, ge, gf, gg, gh int32
	var gi, gj, aU, gk, gl, gm, gn, gp, gq, cr, s, gr, f, g, h, i int32
	var j, k, l, gs, gt, gu, gv, gw, gx, H, gy, gz, gA int32
	var cs int64
	I = 0
	ct = m.G1
	if ct == 2 {
		goto o
	}
	c = l0
	q = l1
	bp = I
	n = I
	U = I
	aV = I
	o = I
	p = I
p:
	cG = m.G1
	if cG == 2 {
		goto q
	}
	d = I
r:
	cN = m.G1
	if cN != 0 {
		goto s
	}
	ad = base.B2i32(c == 0)
t:
	cO = m.G1
	if cO == 0 {
		goto u
	}
	aX = ad
	ae = U
v:
	cR = m.G1
	br = 0
	if base.B2i32(cR == br)|base.B2i32(d == br) != 0 {
		goto w
	}
	af = aX
x:
	cU = m.G1
	if af != 0 {
		goto y
	}
	bs = 1
z:
	if bs == 0 {
		aZ = af
		O = ae
		goto A
	}
	ag = af
	ah = ae
e:
	cV = m.G1
	if cV == 0 {
		goto B
	}
	aZ = ag
	O = ah
A:
	cX = m.G1
	if cX != 0 {
		goto C
	}
	ai = 1
D:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(d == 1) != 0 {
		goto E
	}
	aj = aZ
F:
	c1 = m.G1
	if c1 == 0 {
		goto G
	}
	e = ai
H:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(d == 2) != 0 {
		goto I
	}
	bw = aj
J:
	c5 = m.G1
	if c5 == 0 {
		goto K
	}
	u = bw
	r = O
L:
	c9 = m.G1
	if c9 == 0 {
		goto M
	}
	ak = u
N:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(d == 3) != 0 {
		goto O
	}
	a1 = ak
P:
	de = m.G1
	if de == 0 {
		goto Q
	}
	al = a1
R:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(d == 4) != 0 {
		goto S
	}
	am = al
T:
	dj = m.G1
	if dj == 0 {
		goto U
	}
	by = am
V:
	dk = m.G1
	if dk == 0 {
		goto W
	}
	a3 = by
X:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(d == 5) != 0 {
		goto Y
	}
	ao = a3
Z:
	dq = m.G1
	if dq == 0 {
		goto aa
	}
	bA = ao
ab:
	dr = m.G1
	if dr == 0 {
		goto ac
	}
	E = bA
	bC = r
	bD = o
	P = p
ad:
	bE = n
	F = bC
	bF = e
	Q = bD
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = m.G1
	if ds == 0 {
		goto af
	}
	aq = bE
	ar = F
	V = bF
	as = Q
ag:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(d == 6) != 0 {
		goto ah
	}
	at = aq
ai:
	dz = m.G1
	if at != 0 {
		goto aj
	}
	bI = 1
ak:
	if bI == 0 {
		bE = at
		F = ar
		bF = V
		Q = as
		goto ae
	}
	dA = m.G1
	if dA == 0 {
		s = V
		goto b
	}
	a4 = E
	au = at
	av = ar
	W = V
	aw = as
	ax = P
al:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(d == 7) != 0 {
		goto am
	}
	ay = a4
an:
	dE = m.G1
	if dE == 0 {
		goto ao
	}
	bJ = ay
	bK = au
	bL = av
	v = W
	bM = aw
	bN = ax
ap:
	dF = m.G1
	if dF == 0 {
		goto aq
	}
	bO = bL
	bP = bM
ar:
	a5 = bJ
	a6 = bK
	w = bO
	G = bP
	X = bN
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(d == 8) != 0 {
		goto at
	}
	R = a6
au:
	bW = 1
	ec = m.G1
	if ec != 0 {
		goto av
	}
	aC = base.B2i32(R&bW == 0)
aw:
	ed = m.G1
	if aC|ed == 0 {
		aD = R >> (uint(bW) % 32)
		goto ax
	}
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 9) != 0 {
		goto ay
	}
	bX = R
az:
	aD = bX
ax:
	eh = m.G1
	if eh == 0 {
		goto aA
	}
	Y = aC
	aE = aD
	J = X
aB:
	ei = m.G1
	if J != 0 {
		goto aC
	}
	bY = 1
aD:
	if bY != 0 {
		goto aE
	}
	S = aE
aF:
	eQ = m.G1
	if eQ == 0 {
		goto aG
	}
	aa = w
	ab = G
aH:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(d == 11) != 0 {
		goto aI
	}
	aL = Y
aJ:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(d == 12) != 0 {
		goto aK
	}
	aM = aL
aL:
	fx = m.G1
	if aM != 0 {
		goto aM
	}
	ci = 1
aN:
	if ci == 0 {
		a5 = aM
		a6 = S
		w = aa
		G = ab
		X = J
		goto as
	}
	fy = m.G1
	if fy == 0 {
		s = v
		goto b
	}
	bj = aM
	aN = S
	aO = aa
	T = v
	aP = ab
	aQ = J
aO:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(d == 13) != 0 {
		goto aP
	}
	cj = bj
aQ:
	fC = m.G1
	if fC == 0 {
		goto aR
	}
	aR = cj
aS:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(d == 14) != 0 {
		goto aT
	}
	bk = aR
aU:
	fI = m.G1
	if fI|bk == 0 {
		s = T
		goto b
	}
	x = bk
	y = aN
	z = aO
	t = T
	A = aP
	B = aQ
c:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(d == 15) != 0 {
		goto aV
	}
aW:
	gp = m.G1
	if gp == 0 {
		goto aX
	}
	cr = t
aY:
	s = cr
b:
	gr = m.G1
	if gr == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 32
	cx = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(D)))
	cz = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cC = *(*int32)(unsafe.Add(a, uint32(D)+20))
	cD = *(*int32)(unsafe.Add(a, uint32(D)+24))
	cE = *(*int32)(unsafe.Add(a, uint32(D)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	c = cy
	q = cF
	bp = cz
	n = cA
	U = cB
	aV = cC
	o = cD
	p = cE
	goto p
a:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = l
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(H))) = c
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = k
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 32
	m.StepsLeft = b
	return 0
q:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	d = cM
	goto r
s:
	ad = bp
	goto t
u:
	if ad != 0 {
		ag = ad
		ah = U
		goto e
	}
	bq = c & 3
	if bq != 0 {
		ag = bq
		ah = U
		goto e
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aW = cP & 1
	if aW != 0 {
		ag = aW
		ah = U
		goto e
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	aX = aW
	ae = cQ
	goto v
w:
	aY = 0
	m.StepsLeft = b - 1
	cS = Fn6660(m, c, 3716, aY, aY)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		f = aX
		g = n
		h = ae
		i = aV
		j = o
		k = p
		l = aY
		goto a
	}
	af = cS
	goto x
y:
	bs = cU
	goto z
B:
	bt = 1
	bu = q + 8
	cW = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = cW + bt
	s = bt
	goto b
C:
	ai = aV
	goto D
E:
	m.StepsLeft = b - 1
	cZ = Fn7464(m, O, c, 0)
	a = m.M
	b = m.StepsLeft
	bv = 1
	c0 = m.G1
	if c0 == bv {
		f = aZ
		g = n
		h = O
		i = ai
		j = o
		k = p
		l = bv
		goto a
	}
	aj = cZ
	goto F
G:
	if aj != 0 {
		s = ai
		goto b
	}
	e = 0
	goto H
I:
	m.StepsLeft = b - 1
	c3 = Fn7467(m, O, c, 0)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		f = aj
		g = n
		h = O
		i = e
		j = o
		k = p
		l = 2
		goto a
	}
	bw = c3
	goto J
K:
	bx = 4
	a0 = q + bx
	c6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = c6 + 1
	c7 = *(*int32)(unsafe.Add(a, uint32(c+bx)))
	if c7 == 0 {
		s = e
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)))
	u = c8&31 - 1
	r = a0
	goto L
M:
	switch u {
	case 0, 4, 5:
		x = u
		y = n
		z = r
		t = e
		A = o
		B = p
		goto c
	default:
		a4 = u
		au = n
		av = r
		W = e
		aw = o
		ax = p
		goto al
	case 6:
		bA = u
		goto ab
	case 7:
		bj = u
		aN = n
		aO = r
		T = e
		aP = o
		aQ = p
		goto aO
	case 8:
		bJ = u
		bK = n
		bL = r
		v = e
		bM = o
		bN = p
		goto ap
	case 11:
		by = u
		goto V
	case 12:
	}
	da = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ak = da
	goto N
O:
	m.StepsLeft = b - 1
	dc = Fn6676(m, ak, q)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		f = ak
		g = n
		h = r
		i = e
		j = o
		k = p
		l = 3
		goto a
	}
	a1 = dc
	goto P
Q:
	if a1 == 0 {
		s = e
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(c+12)))
	al = df
	goto R
S:
	m.StepsLeft = b - 1
	dh = Fn6676(m, al, q)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		f = al
		g = n
		h = r
		i = e
		j = o
		k = p
		l = 4
		goto a
	}
	am = dh
	goto T
U:
	if am != 0 {
		x = am
		y = n
		z = r
		t = e
		A = o
		B = p
		goto c
	}
	s = e
	goto b
W:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	if dl&31 != 12 {
		goto f
	}
	dm = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a2 = dm & -2
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a2 == 18091032 {
		an = 1
		goto a1
	}
	bz = *(*int32)(unsafe.Add(a, uint32(a2+52)))
	if bz != 0 {
		a2 = bz
		goto a0
	}
f:
	an = 0
a1:
	if an != 0 {
		x = an
		y = n
		z = r
		t = e
		A = o
		B = p
		goto c
	}
	a3 = an
	goto X
Y:
	m.StepsLeft = b - 1
	do = Fn6678(m, c)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		f = a3
		g = n
		h = r
		i = e
		j = o
		k = p
		l = 5
		goto a
	}
	ao = do
	goto Z
aa:
	if ao != 0 {
		x = ao
		y = n
		z = r
		t = e
		A = o
		B = p
		goto c
	}
	s = e
	goto b
ac:
	bB = 0
	E = c + 12
	bC = bB
	bD = bB
	P = c + 20
	goto ad
af:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap&8192 == 0 {
		goto a2
	}
	if uint32(int32(uint32(ap)>>15)&127) <= uint32(F) {
		x = E
		y = ap
		z = F
		t = E
		A = Q
		B = P
		goto c
	}
	bH = E
a3:
	dv = *(*int32)(unsafe.Add(a, uint32(bH+Q)))
	aq = dv
	ar = F + 1
	V = 0
	as = Q + 4
	goto ag
a2:
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	dt = base.B2i32(bG <= F)
	if bG <= F {
		x = E
		y = ap
		z = F
		t = dt
		A = Q
		B = P
		goto c
	}
	du = *(*int32)(unsafe.Add(a, uint32(P)))
	bH = du
	goto a3
ah:
	m.StepsLeft = b - 1
	dx = Fn6676(m, aq, q)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		f = E
		g = aq
		h = ar
		i = V
		j = as
		k = P
		l = 6
		goto a
	}
	at = dx
	goto ai
aj:
	bI = dz
	goto ak
am:
	m.StepsLeft = b - 1
	dC = Fn6678(m, c)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		f = a4
		g = au
		h = av
		i = W
		j = aw
		k = ax
		l = 7
		goto a
	}
	ay = dC
	goto an
ao:
	if ay == 0 {
		s = W
		goto b
	}
	x = ay
	y = au
	z = av
	t = W
	A = aw
	B = ax
	goto c
aq:
	bO = 1073741824
	bP = 1
	goto ar
at:
	dH = m.G1
	if dH == 2 {
		goto a4
	}
	az = c
a5:
	dO = m.G1
	if dO == 2 {
		goto a6
	}
	bQ = 0
a7:
	dV = m.G1
	if dV == 0 {
		goto a8
	}
	aB = az
a9:
	dX = m.G1
	bT = 0
	if base.B2i32(dX == bT)|base.B2i32(bQ == bT) != 0 {
		goto ba
	}
	bU = aB
bb:
	d0 = m.G1
	if d0 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eb = m.G1
	if eb == 1 {
		f = a5
		g = a6
		h = w
		i = v
		j = G
		k = X
		l = 8
		goto a
	}
	R = a7
	goto au
a4:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	az = dN
	goto a5
bd:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bV = 4
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + bV
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = aB
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + bV
	a7 = 0
	goto g
a6:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bQ = dU
	goto a7
a8:
	bR = *(*int32)(unsafe.Add(a, uint32(az)))
	if bR&1040384 != 0 {
		goto be
	}
	dW = *(*int32)(unsafe.Add(a, uint32(az+16)))
	aA = dW
bf:
	if 0 <= aA+1073741824 {
		goto bg
	}
	aB = aA
	goto a9
be:
	aA = int32(uint32(bR)>>13) & 127
	goto bf
bg:
	bS = 1
	a7 = aA<<(uint(bS)%32) | bS
	goto g
ba:
	m.StepsLeft = b - 1
	dY = Fn3269(m, aB)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto bd
	}
	bU = dY
	goto bb
bc:
	a7 = bU
	goto g
av:
	aC = a5
	goto aw
ay:
	m.StepsLeft = b - 1
	ef = Fn5901(m, R)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		f = aC
		g = R
		h = w
		i = v
		j = G
		k = X
		l = 9
		goto a
	}
	bX = ef
	goto az
aA:
	a8 = w - 1073741824
	if aD <= a8 {
		x = a8
		y = aD
		z = w
		t = v
		A = G
		B = X
		goto c
	}
	Y = a8
	aE = G
	J = base.B2i32(0 <= w)
	goto aB
aC:
	bY = ei
	goto aD
aE:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(d == 10) != 0 {
		goto bh
	}
	b8 = aE
bi:
	S = b8
	goto aF
bh:
	a9 = 0
	ek = m.G1
	if ek == 2 {
		goto bj
	}
	Z = Y
	bZ = a9
	b0 = a9
bk:
	es = m.G1
	if es == 2 {
		goto bl
	}
	b1 = a9
bm:
	ez = m.G1
	if ez == 0 {
		goto bn
	}
	aF = bZ
	aG = b0
bo:
	eB = m.G1
	b3 = 0
	if base.B2i32(eB == b3)|base.B2i32(b1 == b3) != 0 {
		goto bp
	}
	K = aF
bq:
	eE = m.G1
	if eE == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eP = m.G1
	if eP == 1 {
		f = Y
		g = aE
		h = w
		i = v
		j = G
		k = J
		l = 10
		goto a
	}
	b8 = b7
	goto bi
bj:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(ba)))
	eq = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	er = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	Z = ep
	bZ = eq
	b0 = er
	goto bk
bs:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = 0
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = Z
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(bd)+8)) = aG
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 12
	b7 = 0
	goto h
bl:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	b1 = ey
	goto bm
bn:
	b2 = Z >> 31
	eA = *(*int32)(unsafe.Add(a, _consts[60]))
	aF = eA
	aG = b2 ^ Z - b2
	goto bo
bp:
	bb = 1
	m.StepsLeft = b - 1
	eC = Fn3252(m, aF, bb, bb)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == bb {
		goto bs
	}
	K = eC
	goto bq
br:
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if bc&16384 != 0 {
		goto bt
	}
	eF = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = aG
	b5 = bc
	b6 = 1
bu:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = b6
	if Z < 0 {
		goto bv
	}
bw:
	b7 = K
	goto h
bt:
	b4 = bc&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(K))) = b4
	b5 = b4
	b6 = aG
	goto bu
bv:
	*(*int32)(unsafe.Add(a, uint32(K))) = b5 & -8193
	goto bw
aG:
	aa = w + 1
	ab = G + 2
	goto aH
aI:
	b9 = 0
	eS = m.G1
	if eS == 2 {
		goto bx
	}
	L = c
	bf = S
	ca = b9
by:
	e0 = m.G1
	if e0 == 2 {
		goto bz
	}
	bg = b9
bA:
	e7 = m.G1
	if e7 == 0 {
		goto bB
	}
	aI = bf
	aJ = ca
bC:
	e9 = m.G1
	cb = 0
	if base.B2i32(e9 == cb)|base.B2i32(bg == cb) != 0 {
		goto bD
	}
	aK = aI
bE:
	fc = m.G1
	if fc == 0 {
		goto bF
	}
	bh = aK
bG:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(bg == 1) != 0 {
		goto bH
	}
bI:
	fj = m.G1
	if fj == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ft = m.G1
	if ft == 1 {
		f = Y
		g = S
		h = aa
		i = v
		j = ab
		k = J
		l = 11
		goto a
	}
	aL = ch
	goto aJ
bx:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 12
	eW = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(be)))
	eY = *(*int32)(unsafe.Add(a, uint32(be)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	L = eX
	bf = eZ
	ca = eY
	goto by
j:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = cg
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = L
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = aJ
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 12
	ch = 0
	goto i
bz:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	bg = e6
	goto bA
bB:
	e8 = m.G0
	aH = e8 - 16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bf
	aI = aH + 12
	aJ = aH
	goto bC
bD:
	cc = 0
	m.StepsLeft = b - 1
	fa = Fn7892(m, L, aI, cc)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		cf = aI
		cg = cc
		goto j
	}
	aK = fa
	goto bE
bF:
	if !(0 <= aK) {
		fg = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
		bh = fg
		goto bG
	}
	fd = int32(*(*uint16)(unsafe.Add(a, uint32(L)+1)))
	if fd&4064 != 0 {
		goto bK
	}
	fe = *(*int32)(unsafe.Add(a, uint32(L+20)))
	cd = fe
bL:
	ff = *(*int32)(unsafe.Add(a, uint32(cd+aK<<2)))
	m.G0 = aJ + 16
	ch = ff
	goto i
bK:
	cd = L + 16
	goto bL
bH:
	m.StepsLeft = b - 1
	Fn7893(m, L, bh)
	a = m.M
	b = m.StepsLeft
	ce = 1
	fi = m.G1
	if fi == ce {
		cf = bh
		cg = ce
		goto j
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = b - 1
	fv = Fn6676(m, aL, q)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		f = aL
		g = S
		h = aa
		i = v
		j = ab
		k = J
		l = 12
		goto a
	}
	aM = fv
	goto aL
aM:
	ci = fx
	goto aN
aP:
	m.StepsLeft = b - 1
	fA = Fn4733(m, c, 3724, q)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		f = bj
		g = aN
		h = aO
		i = T
		j = aP
		k = aQ
		l = 13
		goto a
	}
	cj = fA
	goto aQ
aR:
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(q+12))))
	if fD != 1 {
		s = T
		goto b
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aR = fE
	goto aS
aT:
	m.StepsLeft = b - 1
	fG = Fn6676(m, aR, q)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		f = aR
		g = aN
		h = aO
		i = T
		j = aP
		k = aQ
		l = 14
		goto a
	}
	bk = fG
	goto aU
aV:
	bl = 0
	fK = m.G1
	if fK == 2 {
		goto bM
	}
	C = c
	ac = 3725
	aT = q
	ck = bl
bN:
	fT = m.G1
	if fT == 2 {
		goto bO
	}
	bm = bl
bP:
	f0 = m.G1
	if f0 == 0 {
		goto bQ
	}
	N = ck
	cm = bl
bR:
	f2 = m.G1
	if f2 == 0 {
		goto bS
	}
bT:
	f7 = m.G1
	cn = 0
	if base.B2i32(f7 == cn)|base.B2i32(bm == cn) != 0 {
		goto bU
	}
bV:
	f9 = m.G1
	if f9 == 0 {
		goto k
	}
l:
	ga = m.G1
	if ga == 0 {
		goto bW
	}
	bn = ac
bX:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(bm == 1) != 0 {
		goto bY
	}
k:
	gd = m.G1
	if gd == 0 {
		goto bZ
	}
m:
	gn = m.G1
	if gn == 1 {
		f = x
		g = y
		h = z
		i = t
		j = A
		k = B
		l = 15
		goto a
	}
	goto aW
bM:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 16
	fO = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(aS)))
	fQ = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	fS = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	C = fP
	ac = fQ
	aT = fR
	ck = fS
	goto bN
n:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = cq
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = C
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cp
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = N
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 16
	goto m
bO:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 4
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	bm = fZ
	goto bP
bQ:
	f1 = m.G0
	cl = f1 - 16
	m.G0 = cl
	N = cl
	cm = base.B2i32(C == 0)
	goto bR
bS:
	if cm != 0 {
		goto d
	}
	if C&3 != 0 {
		goto d
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if f3&30 != 2 {
		goto d
	}
	cs = *(*int64)(unsafe.Add(a, uint32(C+80)))
	if cs == 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	f6 = Fn3400(m, cs)
	a = m.M
	b = m.StepsLeft
	if f6 == 0 {
		goto l
	}
d:
	goto bT
b0:
	f4 = *(*int32)(unsafe.Add(a, _consts[58]))
	if f4 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	f5 = Fn6638(m)
	a = m.M
	b = m.StepsLeft
	if f5 != 0 {
		goto d
	}
	goto l
bU:
	co = 1
	m.StepsLeft = b - 1
	Fn8493(m, C, ac, aT, co)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == co {
		cp = ac
		cq = 0
		goto n
	}
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = C
	bn = N + 4
	goto bX
bY:
	bo = 1
	m.StepsLeft = b - 1
	Fn8493(m, C, 4672, bn, bo)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == bo {
		cp = bn
		cq = bo
		goto n
	}
	goto k
bZ:
	m.G0 = N + 16
	goto m
aX:
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(q+12))))
	cr = gq
	goto aY
aZ:
	m.StepsLeft = b
	return s & 1
}
func Fn6806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aR, ds, dt, du, dv, dw, t, dx, dy, dz, dA, dB, dC, dD, E, Q int32
	var K, v, k, bK, bL, dE, dF, dG, dH, dI, dJ, dK, c, dL, dM, bM int32
	var q, l, dN, bN, dO, bO, dP, Z, dQ, bP, dR, dS, bQ, dT, dU, dV int32
	var bR, dW, bS, L, N, dX, bT, dY, aS, dZ, d0, aa, d1, d2, d3, d4 int32
	var d5, ab, d6, d7, d8, bU, bV, bW, d9, ea, eb, ec, ed, ee, ef, aT int32
	var eg, eh, aU, bX, ei, ac, ad, aV, ej, bY, ek, el, w, em, aW, en int32
	var eo, ep, bZ, eq, er, b0, b1, b2, es, et, eu, ev, ew, ex, ae, ey int32
	var ez, eA, b3, eB, aX, eC, b4, eD, b5, eE, af, ag, eF, eG, eH, aY int32
	var eI, eJ, ah, eK, eL, eM, b6, aZ, a0, eN, b7, b8, a1, ai, eO, aj int32
	var eP, eQ, eR, eS, eT, ak, eU, eV, eW, b9, ca, cb, eX, eY, eZ, e0 int32
	var e1, e2, e3, a2, e4, e5, a3, cc, e6, al, am, a4, e7, cd, e8, e9 int32
	var x, fa, a5, fb, fc, fd, ce, fe, ff, cf, cg, ch, fg, fh, fi, fj int32
	var fk, fl, an, fm, fn, fo, ci, fp, a6, fq, cj, a7, fr, a8, R, ck int32
	var ao, n, ap, fs, cl, cm, cn, a9, ba, ft, co, fu, fv, fw, fx, fy int32
	var cp, fz, fA, r, cq, fB, fC, fD, fE, fF, fG, fH, cr, fI, fJ, bb int32
	var fK, cs, bc, fL, fM, y, fN, ct, fO, cu, aq, fP, fQ, fR, fS, fT int32
	var fU, cv, fV, fW, fX, S, fY, F, fZ, cw, ar, f0, cx, f1, f2, bd int32
	var f3, as, at, f4, cy, f5, f6, f7, f8, f9, cz, ga, gb, o, cA, gc int32
	var gd, ge, gf, gg, gh, gi, au, gj, av, gk, cB, gl, gm, aw, gn, cC int32
	var gp, gq, ax, gr, be, gs, gt, ay, gu, gv, cD, gw, az, gx, cE, gy int32
	var gz, cF, gA, gB, gC, cG, bf, gD, bg, bh, gE, gF, gG, gH, gI, gJ int32
	var cH, gK, gL, gM, aA, gN, O, gO, p, gP, cI, bi, bj, bk, gQ, aB int32
	var gR, gS, gT, cJ, gU, gV, gW, cK, gX, cL, T, U, gY, cM, gZ, cN int32
	var g0, g1, g2, cO, g3, aC, aD, g4, g5, g6, bl, g7, g8, aE, g9, ha int32
	var hb, cP, bm, bn, hc, cQ, cR, cS, cT, cU, aF, hd, cV, bo, he, aG int32
	var hf, hg, hh, hi, hj, aH, hk, hl, hm, cW, cX, cY, hn, ho, hp, hq int32
	var hr, hs, ht, bp, hu, hv, bq, cZ, hw, aI, aJ, br, hx, c0, hy, hz int32
	var z, hA, bs, hB, hC, hD, c1, hE, hF, c2, c3, c4, hG, hH, hI, hJ int32
	var hK, hL, aK, hM, hN, hO, c5, hP, bt, hQ, bu, aL, hR, hS, hT, c6 int32
	var A, G, H, hU, aM, bv, bw, hV, c7, hW, hX, c8, c9, da, hY, bx int32
	var hZ, h0, h1, h2, h3, db, h4, h5, dc, dd, h6, h7, h8, h9, ia, ib int32
	var ic, by, id, ie, bz, ig, aN, bA, ih, de, df, ii, ij, bB, ik, dg int32
	var il, im, dh, di, in, io, ip, iq, ir, is, dj, it, iu, iv, iw, ix int32
	var d, e, f, g, iy, iz, iA, iB, iC, iD, u, iE, iF, iG int32
	var dk, iH, iI, B, s, iJ, V, iK, bC, aO, dl, dm, W, aP, iL, bD float64
	var C, j, X, D, iM, bE, aQ, dn, do, P, dp, Y, iN, bF, bG, bH float64
	var I, J, bI, bJ, dq, dr, h, i float64
	aR = 0
	dk = float64(0)
	ds = m.G1
	if ds == 2 {
		goto v
	}
	E = l0
	Q = l1
	K = l2
	v = l3
	k = l4
	bK = aR
	bL = aR
	B = dk
	s = dk
w:
	dE = m.G1
	if dE == 2 {
		goto x
	}
	c = aR
y:
	dL = m.G1
	if dL == 0 {
		goto z
	}
	q = bK
	l = bL
A:
	dN = m.G1
	if l != 0 {
		goto B
	}
	bN = 1
C:
	if bN != 0 {
		goto D
	}
	aM = E
	bv = Q
	bw = l
	bI = B
	bJ = s
E:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(c == 15) != 0 {
		goto F
	}
G:
	hX = m.G1
	if hX == 0 {
		goto H
	}
	c8 = aM
	c9 = bv
	da = bw
	dq = bI
	dr = bJ
I:
	hY = m.G1
	if base.B2i32(hY == 0)|base.B2i32(c == 16) != 0 {
		goto J
	}
K:
	ix = m.G1
	if ix == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 44
	dw = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(t)))
	dy = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(t)+16))
	iH = *(*float64)(unsafe.Add(a, uint32(t)+20))
	dB = *(*int32)(unsafe.Add(a, uint32(t)+28))
	dC = *(*int32)(unsafe.Add(a, uint32(t)+32))
	iI = *(*float64)(unsafe.Add(a, uint32(t)+36))
	dD = *(*int32)(unsafe.Add(a, uint32(t)+4))
	E = dx
	Q = dD
	K = dy
	v = dz
	k = dA
	bK = dB
	bL = dC
	B = iH
	s = iI
	goto w
a:
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = g
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 4
	iD = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*float64)(unsafe.Add(a, uint32(u)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = f
	*(*float64)(unsafe.Add(a, uint32(u)+36)) = i
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 44
	m.StepsLeft = b
	return 0
x:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	c = dK
	goto y
z:
	dM = m.G0
	bM = dM - 16
	m.G0 = bM
	q = bM
	l = base.B2i32(2 <= uint32(E))
	goto A
B:
	bN = dN
	goto C
D:
	dO = m.G1
	if E != 0 {
		goto M
	}
	bO = 1
N:
	if bO != 0 {
		goto O
	}
	cj = E
	a7 = Q
	C = B
	j = s
P:
	fr = m.G1
	if fr == 0 {
		goto Q
	}
	ao = cj
	n = a7
	ap = l
R:
	fs = m.G1
	if fs == 0 {
		goto S
	}
	ba = ao
T:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(c == 6) != 0 {
		goto U
	}
	F = ba
V:
	fZ = m.G1
	if fZ == 0 {
		goto W
	}
	ar = ap
X:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(c == 7) != 0 {
		goto Y
	}
	bd = F
Z:
	f3 = m.G1
	if f3 == 0 {
		A = bd
		G = n
		H = ar
		I = C
		J = j
		goto b
	}
	as = bd
	at = ar
k:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(c == 8) != 0 {
		goto aa
	}
	O = as
ab:
	gO = m.G1
	if gO != 0 {
		goto ac
	}
	p = base.B2i32(O == 2)
ad:
	gP = m.G1
	if gP == 0 {
		goto ae
	}
	bj = O
	bk = n
	D = C
af:
	gQ = m.G1
	if gQ == 0 {
		goto ag
	}
	aB = bj
ah:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(c == 9) != 0 {
		goto ai
	}
	cJ = aB
aj:
	gU = m.G1
	if gU == 0 {
		goto ak
	}
	cK = cJ
al:
	gX = m.G1
	if gX == 0 {
		goto am
	}
	T = cK
	U = bk
an:
	gY = m.G1
	if U != 0 {
		goto ao
	}
	cM = 1
ap:
	if cM != 0 {
		goto aq
	}
	aQ = j
ar:
	g2 = m.G1
	if g2 == 0 {
		goto as
	}
	aC = T
	aD = U
at:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(c == 11) != 0 {
		goto au
	}
	bl = aD
av:
	g7 = m.G1
	if g7 == 0 {
		goto aw
	}
	aE = aC
ax:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(c == 12) != 0 {
		goto ay
	}
	cP = aE
az:
	bm = bl
	dn = aQ
	bn = cP
aA:
	hc = m.G1
	if hc == 0 {
		goto aB
	}
	cS = bn
	cT = bm
	do = dn
aC:
	cU = cS
	aF = cT
	P = do
aD:
	hd = m.G1
	if hd == 0 {
		goto aE
	}
	bo = cU
	Y = D
aF:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(c == 13) != 0 {
		goto aG
	}
	bt = bo
aH:
	hQ = m.G1
	if hQ == 0 {
		A = bt
		G = aF
		H = p
		I = Y
		J = P
		goto b
	}
	bu = bt
	aL = aF
	bG = Y
	bH = P
aI:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(c == 14) != 0 {
		goto aJ
	}
	c6 = bu
aK:
	A = c6
	G = aL
	H = p
	I = bG
	J = bH
b:
	hU = m.G1
	if hU == 0 {
		goto aL
	}
	aM = A
	bv = G
	bw = H
	bI = I
	bJ = J
	goto E
M:
	bO = dO
	goto N
O:
	dP = m.G1
	if dP == 0 {
		goto aM
	}
	Z = E
aN:
	dQ = m.G1
	bP = 0
	if base.B2i32(dQ == bP)|base.B2i32(c == bP) != 0 {
		goto aO
	}
	bQ = Z
aP:
	dT = m.G1
	if dT == 0 {
		goto aQ
	}
	bR = bQ
aR:
	dW = m.G1
	if dW == 0 {
		goto aS
	}
	L = bR
	N = Q
aT:
	dX = m.G1
	if N != 0 {
		goto aU
	}
	bT = 1
aV:
	if bT != 0 {
		goto aW
	}
	b4 = L
	aO = B
aX:
	eD = m.G1
	if eD == 0 {
		goto aY
	}
	af = b4
	ag = N
aZ:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(c == 3) != 0 {
		goto a0
	}
	aY = ag
a1:
	eI = m.G1
	if eI == 0 {
		goto a2
	}
	ah = af
a3:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(c == 4) != 0 {
		goto a4
	}
	b6 = ah
a5:
	aZ = aY
	dl = aO
	a0 = b6
a6:
	eN = m.G1
	if eN == 0 {
		goto a7
	}
	a1 = a0
	ai = aZ
	W = dl
	aP = s
a8:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(c == 5) != 0 {
		goto a9
	}
	a6 = a1
ba:
	fq = m.G1
	if fq == 0 {
		A = a6
		G = ai
		H = l
		I = W
		J = aP
		goto b
	}
	cj = a6
	a7 = ai
	C = W
	j = aP
	goto P
aM:
	if k != 0 {
		bR = E
		goto aR
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	Z = q + 8
	goto aN
aO:
	m.StepsLeft = b - 1
	dR = Fn6777(m, K, Z, 8)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		d = Z
		e = Q
		f = l
		h = B
		i = s
		g = 0
		goto a
	}
	bQ = dR
	goto aP
aQ:
	dU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aZ = dU
	dl = B
	a0 = dV
	goto a6
aS:
	bS = *(*int32)(unsafe.Add(a, uint32(v+24)))
	L = bS
	N = base.B2i32(bS == 0)
	goto aT
aU:
	bT = dX
	goto aV
aW:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(c == 1) != 0 {
		goto bb
	}
	V = B
bc:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(c == 2) != 0 {
		goto bd
	}
	aX = L
be:
	eC = m.G1
	if eC == 0 {
		A = aX
		G = N
		H = l
		I = V
		J = s
		goto b
	}
	b4 = aX
	aO = V
	goto aX
bb:
	aS = 1
	m.StepsLeft = b - 1
	iJ = m.T0[L].(func(*base.Module, int32, int32) float64)(m, k, aS)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == aS {
		d = L
		e = N
		f = l
		h = B
		i = s
		g = aS
		goto a
	}
	V = iJ
	goto bc
bd:
	aa = 0
	d1 = m.G1
	if d1 == 2 {
		goto bf
	}
	bC = V
	bU = aa
	bV = aa
	bW = aa
bg:
	d9 = m.G1
	if d9 == 2 {
		goto bh
	}
	aT = aa
bi:
	eg = m.G1
	if eg == 0 {
		goto bj
	}
	ac = bU
	ad = bV
	aV = bW
bk:
	ej = m.G1
	bY = 0
	if base.B2i32(ej == bY)|base.B2i32(aT == bY) != 0 {
		goto bl
	}
	w = ac
bm:
	em = m.G1
	if em == 0 {
		goto bn
	}
	aW = ad
bo:
	en = m.G1
	if en == 0 {
		goto bp
	}
bq:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(aT == 1) != 0 {
		goto br
	}
d:
	er = m.G1
	if er == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eB = m.G1
	if eB == 1 {
		d = L
		e = N
		f = l
		h = V
		i = s
		g = 2
		goto a
	}
	aX = b3
	goto be
bf:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 20
	d5 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(d5)))
	iK = *(*float64)(unsafe.Add(a, uint32(ab)))
	d6 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	d8 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	bC = iK
	bU = d8
	bV = d6
	bW = d7
	goto bg
m:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = b2
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*float64)(unsafe.Add(a, uint32(ae))) = bC
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aV
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 20
	b3 = 0
	goto l
bh:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 4
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	aT = ef
	goto bi
bj:
	eh = m.G0
	aU = eh - 16
	m.G0 = aU
	bX = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bX
	ei = *(*int32)(unsafe.Add(a, _consts[71]))
	ac = bX
	ad = ei
	aV = aU
	goto bk
bl:
	m.StepsLeft = b - 1
	ek = Fn4462(m, ac, ad, 4, 20)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		b0 = ac
		b1 = ad
		b2 = 0
		goto m
	}
	w = ek
	goto bm
bn:
	*(*float64)(unsafe.Add(a, uint32(w+12))) = bC
	aW = base.B2i32(w == 0)
	goto bo
bp:
	if aW != 0 {
		goto d
	}
	if w&3 != 0 {
		goto d
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	if eo&8 != 0 {
		goto d
	}
	goto bq
br:
	m.StepsLeft = b - 1
	Fn8431(m, w)
	a = m.M
	b = m.StepsLeft
	bZ = 1
	eq = m.G1
	if eq == bZ {
		b0 = w
		b1 = aW
		b2 = bZ
		goto m
	}
	goto d
bs:
	m.G0 = aV + 16
	b3 = w
	goto l
aY:
	b5 = v + 16
	eE = *(*int32)(unsafe.Add(a, uint32(b5)))
	af = b5
	ag = eE
	goto aZ
a0:
	m.StepsLeft = b - 1
	eG = m.T0[ag].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		d = af
		e = ag
		f = l
		h = aO
		i = s
		g = 3
		goto a
	}
	aY = eG
	goto a1
a2:
	eJ = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = eJ
	goto a3
a4:
	m.StepsLeft = b - 1
	eL = m.T0[ah].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		d = ah
		e = aY
		f = l
		h = aO
		i = s
		g = 4
		goto a
	}
	b6 = eL
	goto a5
a7:
	b7 = int32(uint32(aZ) >> 5)
	b8 = int32(uint32(a0) >> 6)
	dm = base.F64_convert_i32_u(b8)
	a1 = b8
	ai = b7
	W = base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i32_u(b7), float64(6.7108864e+07)), dm), float64(1.1102230246251565e-16))
	aP = dm
	goto a8
a9:
	aj = 0
	eP = m.G1
	if eP == 2 {
		goto bt
	}
	bD = W
	b9 = aj
	ca = aj
	cb = aj
bu:
	eX = m.G1
	if eX == 2 {
		goto bv
	}
	a2 = aj
bw:
	e4 = m.G1
	if e4 == 0 {
		goto bx
	}
	al = b9
	am = ca
	a4 = cb
by:
	e7 = m.G1
	cd = 0
	if base.B2i32(e7 == cd)|base.B2i32(a2 == cd) != 0 {
		goto bz
	}
	x = al
bA:
	fa = m.G1
	if fa == 0 {
		goto bB
	}
	a5 = am
bC:
	fb = m.G1
	if fb == 0 {
		goto bD
	}
bE:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(a2 == 1) != 0 {
		goto bF
	}
e:
	ff = m.G1
	if ff == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fp = m.G1
	if fp == 1 {
		d = a1
		e = ai
		f = l
		h = W
		i = aP
		g = 5
		goto a
	}
	a6 = ci
	goto ba
bt:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 20
	eT = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(eT)))
	iL = *(*float64)(unsafe.Add(a, uint32(ak)))
	eU = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	bD = iL
	b9 = eW
	ca = eU
	cb = eV
	goto bu
o:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = ch
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*float64)(unsafe.Add(a, uint32(an))) = bD
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = cg
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = a4
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 20
	ci = 0
	goto n
bv:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	a2 = e3
	goto bw
bx:
	e5 = m.G0
	a3 = e5 - 16
	m.G0 = a3
	cc = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = cc
	e6 = *(*int32)(unsafe.Add(a, _consts[71]))
	al = cc
	am = e6
	a4 = a3
	goto by
bz:
	m.StepsLeft = b - 1
	e8 = Fn4462(m, al, am, 4, 20)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		cf = al
		cg = am
		ch = 0
		goto o
	}
	x = e8
	goto bA
bB:
	*(*float64)(unsafe.Add(a, uint32(x+12))) = bD
	a5 = base.B2i32(x == 0)
	goto bC
bD:
	if a5 != 0 {
		goto e
	}
	if x&3 != 0 {
		goto e
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if fc&8 != 0 {
		goto e
	}
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn8431(m, x)
	a = m.M
	b = m.StepsLeft
	ce = 1
	fe = m.G1
	if fe == ce {
		cf = x
		cg = a5
		ch = ce
		goto o
	}
	goto e
bG:
	m.G0 = a4 + 16
	ci = x
	goto n
Q:
	a8 = 2
	R = *(*int32)(unsafe.Add(a, uint32(a7)))
	ck = base.B2i32(R == a8)
	if R == a8 {
		A = a8
		G = R
		H = ck
		I = C
		J = j
		goto b
	}
	ao = base.B2i32(R == 0)
	n = R
	ap = ck
	goto R
S:
	if ao != 0 {
		a9 = ao
		goto p
	}
	cl = n & 3
	if cl != 0 {
		a9 = cl
		goto p
	}
	cm = *(*int32)(unsafe.Add(a, uint32(n)))
	cn = base.B2i32(cm&31 == 4)
	if cm&31 == 4 {
		as = cn
		at = ap
		goto k
	}
	a9 = cn
p:
	ba = a9
	goto T
U:
	co = 0
	fu = m.G1
	if fu == 2 {
		goto bH
	}
	r = n
	cq = co
bI:
	fB = m.G1
	if fB == 2 {
		goto bJ
	}
	cr = co
bK:
	fI = m.G1
	if fI == 0 {
		goto bL
	}
	bb = cq
bM:
	fK = m.G1
	cs = 0
	if base.B2i32(fK == cs)|base.B2i32(cr == cs) != 0 {
		goto bN
	}
	y = r
bO:
	fN = m.G1
	if fN == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fY = m.G1
	if fY == 1 {
		d = ba
		e = n
		f = ap
		h = C
		i = j
		g = 6
		goto a
	}
	F = S
	goto V
bH:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 8
	fy = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(cp)))
	fA = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	r = fz
	cq = fA
	goto bI
bQ:
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = bc
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 4
	fU = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = r
	*(*int32)(unsafe.Add(a, uint32(cv)+4)) = bb
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 8
	S = 0
	goto c
bJ:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	cr = fH
	goto bK
bL:
	if r&1 != 0 {
		goto bR
	}
	if r == 0 {
		goto h
	}
	if r&2 != 0 {
		goto h
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if fJ&31 != 10 {
		goto h
	}
	S = r
	goto c
bR:
	S = r
	goto c
h:
	bb = 2
	goto bM
bN:
	bc = 0
	m.StepsLeft = b - 1
	fL = Fn8762(m, r, 3345, bc, bc)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		goto bQ
	}
	y = fL
	goto bO
bP:
	if y == 10 {
		aq = bb
		goto i
	}
	if y&1 != 0 {
		goto bS
	}
	ct = 2
	if y == 0 {
		aq = ct
		goto i
	}
	if y&2 != 0 {
		aq = ct
		goto i
	}
	fO = *(*int32)(unsafe.Add(a, uint32(y)))
	if fO&31 != 10 {
		goto bT
	}
	cu = y
bU:
	aq = cu
i:
	S = aq
	goto c
bS:
	S = y
	goto c
bT:
	cu = 2
	goto bU
W:
	cw = base.B2i32(F == 2)
	if F == 2 {
		as = F
		at = cw
		goto k
	}
	ar = cw
	goto X
Y:
	cx = 1
	m.StepsLeft = b - 1
	f1 = Fn6805(m, K, v, k, F, cx)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == cx {
		d = F
		e = n
		f = ar
		h = C
		i = j
		g = 7
		goto a
	}
	bd = f1
	goto Z
aa:
	cy = 0
	f5 = m.G1
	if f5 == 2 {
		goto bV
	}
	o = n
	cA = cy
bW:
	gc = m.G1
	if gc == 2 {
		goto bX
	}
	au = cy
bY:
	gj = m.G1
	if gj != 0 {
		goto bZ
	}
	av = base.B2i32(o == 0)
b0:
	gk = m.G1
	if gk == 0 {
		goto b1
	}
	aw = av
b2:
	gn = m.G1
	cC = 0
	if base.B2i32(gn == cC)|base.B2i32(au == cC) != 0 {
		goto b3
	}
	ax = aw
b4:
	gr = m.G1
	if gr == 0 {
		goto b5
	}
	be = ax
q:
	gs = m.G1
	if gs == 0 {
		goto b6
	}
	ay = be
b7:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(au == 1) != 0 {
		goto b8
	}
	az = ay
b9:
	gx = m.G1
	if gx == 0 {
		goto ca
	}
	cE = az
cb:
	gy = m.G1
	if gy == 0 {
		goto cc
	}
cd:
	cF = cE
ce:
	gA = m.G1
	if base.B2i32(gA == 0)|base.B2i32(au == 2) != 0 {
		goto cf
	}
	cG = o
cg:
	bf = cG
r:
	gD = m.G1
	if gD == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	gN = m.G1
	if gN == 1 {
		d = as
		e = n
		f = at
		h = C
		i = j
		g = 8
		goto a
	}
	O = aA
	goto ab
bV:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 8
	f9 = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(f9)))
	ga = *(*int32)(unsafe.Add(a, uint32(cz)))
	gb = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	o = ga
	cA = gb
	goto bW
j:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = bh
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = o
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = bg
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 8
	aA = 0
	goto f
bX:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	au = gi
	goto bY
bZ:
	av = cA
	goto b0
b1:
	if av != 0 {
		be = av
		goto q
	}
	cB = o & 3
	if cB != 0 {
		be = cB
		goto q
	}
	gl = *(*int32)(unsafe.Add(a, uint32(o)))
	if gl&31 == 4 {
		bf = o
		goto r
	}
	gm = *(*int32)(unsafe.Add(a, _consts[72]))
	aw = gm
	goto b2
b3:
	m.StepsLeft = b - 1
	gp = Fn6075(m, o, aw)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		bg = aw
		bh = 0
		goto j
	}
	ax = gp
	goto b4
b5:
	if ax != 0 {
		cE = ax
		goto cb
	}
	aA = 2
	goto f
b6:
	gt = *(*int32)(unsafe.Add(a, _consts[72]))
	ay = gt
	goto b7
b8:
	m.StepsLeft = b - 1
	gv = Fn6075(m, o, ay)
	a = m.M
	b = m.StepsLeft
	cD = 1
	gw = m.G1
	if gw == cD {
		bg = ay
		bh = cD
		goto j
	}
	az = gv
	goto b9
ca:
	if az != 0 {
		cF = az
		goto ce
	}
	aA = 2
	goto f
cc:
	gz = *(*int32)(unsafe.Add(a, uint32(o)))
	if gz&31 == 4 {
		bf = o
		goto r
	}
	goto cd
cf:
	m.StepsLeft = b - 1
	gB = Fn6096(m, o, 4, 16798879, 3505)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		bg = cF
		bh = 2
		goto j
	}
	cG = gB
	goto cg
ch:
	aA = bf
	goto f
ac:
	p = at
	goto ad
ae:
	if p != 0 {
		bu = O
		aL = n
		bG = C
		bH = j
		goto aI
	}
	X = *(*float64)(unsafe.Add(a, uint32(O+12)))
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(X)&9223372036854775807) {
		c8 = O
		c9 = n
		da = p
		dq = X
		dr = j
		goto I
	}
	cI = 2
	bi = base.F64_lt(X, float64(0))
	if bi != 0 {
		A = cI
		G = bi
		H = p
		I = X
		J = j
		goto b
	}
	bj = cI
	bk = bi
	D = X
	goto af
ag:
	if k != 0 {
		cK = bj
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	aB = q + 8
	goto ah
ai:
	m.StepsLeft = b - 1
	gS = Fn6777(m, K, aB, 8)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == 1 {
		d = aB
		e = bk
		f = p
		h = D
		i = j
		g = 9
		goto a
	}
	cJ = gS
	goto aj
ak:
	gV = *(*int32)(unsafe.Add(a, uint32(q)+8))
	gW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bm = gV
	dn = j
	bn = gW
	goto aA
am:
	cL = *(*int32)(unsafe.Add(a, uint32(v+24)))
	T = cL
	U = base.B2i32(cL == 0)
	goto an
ao:
	cM = gY
	goto ap
aq:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(c == 10) != 0 {
		goto ci
	}
	bE = j
cj:
	g1 = m.G1
	if g1 == 0 {
		cU = T
		aF = U
		P = bE
		goto aD
	}
	aQ = bE
	goto ar
ci:
	cN = 1
	m.StepsLeft = b - 1
	iM = m.T0[T].(func(*base.Module, int32, int32) float64)(m, k, cN)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == cN {
		d = T
		e = U
		f = p
		h = D
		i = j
		g = 10
		goto a
	}
	bE = iM
	goto cj
as:
	cO = v + 16
	g3 = *(*int32)(unsafe.Add(a, uint32(cO)))
	aC = cO
	aD = g3
	goto at
au:
	m.StepsLeft = b - 1
	g5 = m.T0[aD].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	g6 = m.G1
	if g6 == 1 {
		d = aC
		e = aD
		f = p
		h = D
		i = aQ
		g = 11
		goto a
	}
	bl = g5
	goto av
aw:
	g8 = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = g8
	goto ax
ay:
	m.StepsLeft = b - 1
	ha = m.T0[aE].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		d = aE
		e = bl
		f = p
		h = D
		i = aQ
		g = 12
		goto a
	}
	cP = ha
	goto az
aB:
	cQ = int32(uint32(bm) >> 5)
	cR = int32(uint32(bn) >> 6)
	cS = cR
	cT = cQ
	do = base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i32_u(cQ), float64(6.7108864e+07)), base.F64_convert_i32_u(cR)), float64(1.1102230246251565e-16))
	goto aC
aE:
	cV = base.F64_gt(D, float64(0))
	if cV != 0 {
		goto ck
	}
	dp = P
cl:
	bo = cV
	Y = dp
	goto aF
ck:
	dp = base.F64_mul(D, P)
	goto cl
aG:
	aG = 0
	hf = m.G1
	if hf == 2 {
		goto cm
	}
	bF = Y
	cW = aG
	cX = aG
	cY = aG
cn:
	hn = m.G1
	if hn == 2 {
		goto co
	}
	bp = aG
cp:
	hu = m.G1
	if hu == 0 {
		goto cq
	}
	aI = cW
	aJ = cX
	br = cY
cr:
	hx = m.G1
	c0 = 0
	if base.B2i32(hx == c0)|base.B2i32(bp == c0) != 0 {
		goto cs
	}
	z = aI
ct:
	hA = m.G1
	if hA == 0 {
		goto cu
	}
	bs = aJ
cv:
	hB = m.G1
	if hB == 0 {
		goto cw
	}
cx:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(bp == 1) != 0 {
		goto cy
	}
g:
	hF = m.G1
	if hF == 0 {
		goto cz
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hP = m.G1
	if hP == 1 {
		d = bo
		e = aF
		f = p
		h = Y
		i = P
		g = 13
		goto a
	}
	bt = c5
	goto aH
cm:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 20
	hj = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(hj)))
	iN = *(*float64)(unsafe.Add(a, uint32(aH)))
	hk = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	hm = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	bF = iN
	cW = hm
	cX = hk
	cY = hl
	goto cn
t:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = c4
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*float64)(unsafe.Add(a, uint32(aK))) = bF
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = c3
	*(*int32)(unsafe.Add(a, uint32(aK)+16)) = br
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 20
	c5 = 0
	goto s
co:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	bp = ht
	goto cp
cq:
	hv = m.G0
	bq = hv - 16
	m.G0 = bq
	cZ = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = cZ
	hw = *(*int32)(unsafe.Add(a, _consts[71]))
	aI = cZ
	aJ = hw
	br = bq
	goto cr
cs:
	m.StepsLeft = b - 1
	hy = Fn4462(m, aI, aJ, 4, 20)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		c2 = aI
		c3 = aJ
		c4 = 0
		goto t
	}
	z = hy
	goto ct
cu:
	*(*float64)(unsafe.Add(a, uint32(z+12))) = bF
	bs = base.B2i32(z == 0)
	goto cv
cw:
	if bs != 0 {
		goto g
	}
	if z&3 != 0 {
		goto g
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if hC&8 != 0 {
		goto g
	}
	goto cx
cy:
	m.StepsLeft = b - 1
	Fn8431(m, z)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	hE = m.G1
	if hE == c1 {
		c2 = z
		c3 = bs
		c4 = c1
		goto t
	}
	goto g
cz:
	m.G0 = br + 16
	c5 = z
	goto s
aJ:
	m.StepsLeft = b - 1
	hS = Fn6804(m, K, v, k, aL)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		d = bu
		e = aL
		f = p
		h = bG
		i = bH
		g = 14
		goto a
	}
	c6 = hS
	goto aK
aL:
	m.G0 = q + 16
	m.StepsLeft = b
	return A
F:
	c7 = 1
	m.StepsLeft = b - 1
	Fn8601(m, aM, 0, c7)
	a = m.M
	b = m.StepsLeft
	hW = m.G1
	if hW == c7 {
		d = aM
		e = bv
		f = bw
		h = bI
		i = bJ
		g = 15
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	bx = 0
	hZ = m.G1
	if hZ == 2 {
		goto cA
	}
	dc = bx
	dd = bx
cB:
	h6 = m.G1
	if h6 == 2 {
		goto cC
	}
	by = bx
cD:
	id = m.G1
	if id == 0 {
		goto cE
	}
	aN = dc
	bA = dd
cF:
	ih = m.G1
	de = 0
	if base.B2i32(ih == de)|base.B2i32(by == de) != 0 {
		goto cG
	}
	bB = aN
cH:
	ik = m.G1
	if base.B2i32(ik == 0)|base.B2i32(by == 1) != 0 {
		goto cI
	}
cJ:
	im = m.G1
	if im == 0 {
		goto cK
	}
cL:
	iw = m.G1
	if iw == 1 {
		d = c8
		e = c9
		f = da
		h = dq
		i = dr
		g = 16
		goto a
	}
	goto K
cA:
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 - 8
	h3 = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(h3)))
	h4 = *(*int32)(unsafe.Add(a, uint32(db)))
	h5 = *(*int32)(unsafe.Add(a, uint32(db)+4))
	dc = h4
	dd = h5
	goto cB
u:
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(io))) = di
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 4
	is = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dh
	*(*int32)(unsafe.Add(a, uint32(dj)+4)) = bA
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 8
	goto cL
cC:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	by = ic
	goto cD
cE:
	ie = m.G0
	bz = ie - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+12)) = 37
	ig = *(*int32)(unsafe.Add(a, _consts[47]))
	aN = bz + 12
	bA = ig
	goto cF
cG:
	df = 1
	m.StepsLeft = b - 1
	ii = Fn6087(m, df, aN, bA)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == df {
		dh = aN
		di = 0
		goto u
	}
	bB = ii
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn4122(m, bB)
	a = m.M
	b = m.StepsLeft
	dg = 1
	il = m.G1
	if il == dg {
		dh = bB
		di = dg
		goto u
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6846(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bj, bk, bl, bm, bn, t, bo, bp, bq, br, bs, bt, bu, bv, bw int32
	var d, c, aJ, aK, aL, R, S, aM, z, bx, by, bz, bA, bB, bC, bD int32
	var i, bE, bF, aN, bG, bH, ak, bI, bJ, bK, T, j, f, w, bL, aO int32
	var bM, bN, al, bO, U, bP, bQ, bR, am, aP, bS, an, g, e, bT, bU int32
	var V, bV, W, bW, bX, aQ, bY, ao, bZ, aR, b0, ap, aS, H, b1, X int32
	var b2, Y, b3, b4, b5, Z, b6, b7, aT, aU, aq, b8, b9, ar, ca, as int32
	var aa, I, cb, cc, cd, ab, ce, cf, aV, aW, J, A, B, cg, ch, ci int32
	var ac, cj, aX, ck, cl, D, cm, aY, at, cn, co, cp, au, cq, K, L int32
	var N, O, cr, cs, ct, aZ, a0, x, ad, ae, cu, cv, a1, af, a2, a3 int32
	var cw, a4, a5, cx, a6, a7, av, a8, a9, ba, aw, C, cy, cz, cA, E int32
	var cB, cC, ax, cD, cE, cF, ay, cG, y, P, bb, F, az, aA, aB, cH int32
	var ag, cI, ah, cJ, cK, cL, ai, cM, cN, bc, bd, be, cO, cP, aC, bf int32
	var aD, aE, aF, Q, aj, cQ, cR, cS, bg, cT, aG, aH, cU, aI, bh, G int32
	var cV, bi, h, cW, k, l, n, o, p, q, r, s, cX, cY, cZ, c0 int32
	var c1, c2, u, c3, c4, c5 int32
	v = 0
	bj = m.G1
	if bj == 2 {
		goto m
	}
	d = l0
	c = l1
	aJ = v
	aK = v
	aL = v
	R = v
	S = v
	aM = v
	z = v
n:
	bx = m.G1
	if bx == 2 {
		goto o
	}
	i = v
p:
	bE = m.G1
	if bE == 0 {
		goto q
	}
	T = aJ
	j = aK
	f = aL
	w = aM
r:
	bL = m.G1
	aO = 0
	if base.B2i32(bL == aO)|base.B2i32(i == aO) != 0 {
		goto s
	}
	al = T
t:
	bO = m.G1
	if bO != 0 {
		goto u
	}
	U = base.B2i32(al == 0)
v:
	bP = m.G1
	if bP == 0 {
		goto w
	}
	an = U
	g = R
	e = S
x:
	bT = m.G1
	if bT == 0 {
		goto y
	}
	V = an
z:
	bV = m.G1
	if bV == 0 {
		goto A
	}
	W = V
B:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(i == 1) != 0 {
		goto C
	}
	ao = z
D:
	bZ = m.G1
	if bZ == 0 {
		goto E
	}
F:
	aS = W
	H = ao
G:
	b1 = m.G1
	if b1 != 0 {
		goto H
	}
	X = base.B2i32(j == 2)
I:
	b2 = m.G1
	if b2 == 0 {
		goto J
	}
	Y = X
K:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 2) != 0 {
		goto L
	}
	Z = j
M:
	b6 = m.G1
	if b6 == 0 {
		goto N
	}
	aT = Z
O:
	aU = Y
	aq = aT
P:
	b8 = m.G1
	if b8 == 0 {
		goto Q
	}
	aa = aU
	I = aq
R:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(i == 3) != 0 {
		goto S
	}
	ab = g
T:
	ce = m.G1
	if ce == 0 {
		goto U
	}
	aV = I
V:
	aW = aa
	J = aV
	A = ab
	B = H
W:
	cg = m.G1
	if cg == 0 {
		goto X
	}
	ac = aW
Y:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(i == 4) != 0 {
		goto Z
	}
	D = ac
aa:
	cm = m.G1
	if cm == 0 {
		goto ab
	}
	at = J
ac:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(i == 5) != 0 {
		goto ad
	}
	au = at
ae:
	cq = m.G1
	if cq == 0 {
		a0 = D
		x = au
		ad = A
		ae = B
		goto af
	}
	K = D
	L = au
	N = A
	O = B
e:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
	aZ = L
ah:
	a0 = K
	x = aZ
	ad = N
	ae = O
af:
	cu = m.G1
	if cu == 0 {
		goto ai
	}
	aw = d
	C = a0
aj:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 7) != 0 {
		goto ak
	}
	E = c
al:
	cB = m.G1
	if cB == 0 {
		goto am
	}
	ax = aw
an:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 8) != 0 {
		goto ao
	}
	ay = ax
ap:
	cG = m.G1
	if cG == 0 {
		goto aq
	}
	y = ay
	P = E
	bb = C
	F = x
	az = ad
	aA = e
	aB = ae
ar:
	cH = m.G1
	if cH != 0 {
		goto as
	}
	ag = base.B2i32(F == 2)
at:
	cI = m.G1
	if cI == 0 {
		goto au
	}
	ah = ag
av:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(i == 9) != 0 {
		goto aw
	}
	ai = F
ax:
	cM = m.G1
	if cM == 0 {
		goto ay
	}
	bc = ai
az:
	bd = ah
	be = bc
aA:
	cO = m.G1
	if cO == 0 {
		goto aB
	}
	aF = y
	Q = bd
	aj = be
aC:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(i == 10) != 0 {
		goto aD
	}
	bg = aF
aE:
	cT = m.G1
	if cT == 0 {
		goto aF
	}
	aG = Q
	aH = aj
f:
	cU = m.G1
	if cU == 0 {
		goto aG
	}
	bh = aG
aH:
	G = bh
c:
	cV = m.G1
	if cV != 0 {
		goto aI
	}
	bi = 6
aJ:
	h = bi
a:
	cW = m.G1
	if cW == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 36
	bn = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+12))
	br = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+28))
	bv = *(*int32)(unsafe.Add(a, uint32(t)+32))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = bo
	c = bw
	aJ = bp
	aK = bq
	aL = br
	R = bt
	S = bs
	aM = bu
	z = bv
	goto n
b:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = s
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+32)) = r
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 36
	m.StepsLeft = b
	return 0
o:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	i = bD
	goto p
q:
	bF = m.G0
	aN = bF - 32
	m.G0 = aN
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+1)))
	if bG&4064 != 0 {
		goto aL
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ak = bH
aM:
	bI = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	bK = *(*int32)(unsafe.Add(a, _consts[73]))
	T = bK
	j = bJ
	f = bI
	w = aN
	goto r
aL:
	ak = d + 16
	goto aM
s:
	m.StepsLeft = b - 1
	bM = Fn6075(m, c, T)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		k = d
		l = c
		n = T
		o = j
		p = R
		q = S
		r = z
		s = 0
		goto b
	}
	al = bM
	goto t
u:
	U = al
	goto v
w:
	if U != 0 {
		y = d
		P = c
		bb = U
		F = j
		az = R
		aA = S
		aB = z
		goto ar
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if bQ&4064 != 0 {
		goto aN
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+20)))
	am = bR
aO:
	aP = *(*int32)(unsafe.Add(a, uint32(am+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(am)))
	if f == 2 {
		goto g
	}
	if aP != 2 {
		goto g
	}
	h = 0
	goto a
aN:
	am = c + 16
	goto aO
g:
	an = base.B2i32(j == 2)
	g = bS
	e = aP
	goto x
y:
	if an == 0 {
		goto aP
	}
	bU = base.B2i32(g == 2)
	if g == 2 {
		aW = bU
		J = j
		A = g
		B = z
		goto W
	}
aQ:
	V = base.B2i32(e == 2)
	goto z
aP:
	if g != 2 {
		goto aQ
	}
	h = 0
	goto a
A:
	if V != 0 {
		aS = V
		H = z
		goto G
	}
	W = 0
	goto B
C:
	m.StepsLeft = b - 1
	bX = Fn6852(m, g, e)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	bY = m.G1
	if bY == aQ {
		k = d
		l = c
		n = W
		o = j
		p = g
		q = e
		r = z
		s = aQ
		goto b
	}
	ao = bX
	goto D
E:
	aR = 0
	if c == aR {
		ap = aR
		goto h
	}
	if c&3 != 0 {
		ap = 0
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = b0 >> 31
h:
	if ap < ao {
		h = W
		goto a
	}
	goto F
H:
	X = aS
	goto I
J:
	if X != 0 {
		aU = X
		aq = j
		goto P
	}
	Y = 0
	goto K
L:
	m.StepsLeft = b - 1
	b4 = Fn6852(m, j, g)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		k = d
		l = c
		n = Y
		o = j
		p = g
		q = e
		r = H
		s = 2
		goto b
	}
	Z = b4
	goto M
N:
	b7 = base.B2i32(0 < Z)
	if 0 < Z {
		h = Y
		goto a
	}
	aT = b7
	goto O
Q:
	b9 = base.B2i32(f == 2)
	if f == 2 {
		K = b9
		L = aq
		N = g
		O = H
		goto e
	}
	ar = 0
	if d == ar {
		as = ar
		goto i
	}
	if d&3 != 0 {
		as = 0
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	as = ca >> 31
i:
	aa = ar
	I = as
	goto R
S:
	m.StepsLeft = b - 1
	cc = Fn6852(m, g, f)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		k = d
		l = c
		n = aa
		o = I
		p = g
		q = e
		r = H
		s = 3
		goto b
	}
	ab = cc
	goto T
U:
	cf = base.B2i32(I < ab)
	if I < ab {
		h = aa
		goto a
	}
	aV = cf
	goto V
X:
	ch = base.B2i32(f == 2)
	if f == 2 {
		K = ch
		L = J
		N = A
		O = B
		goto e
	}
	ci = base.B2i32(e == 2)
	if e == 2 {
		K = ci
		L = J
		N = A
		O = B
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = e
	ac = w + 16
	goto Y
Z:
	aX = 1
	m.StepsLeft = b - 1
	ck = Fn8625(m, f, 135, aX, ac)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == aX {
		k = d
		l = c
		n = ac
		o = J
		p = A
		q = e
		r = B
		s = 4
		goto b
	}
	D = ck
	goto aa
ab:
	aY = base.B2i32(D != 2)
	if aY != 0 {
		at = aY
		goto ac
	}
	h = 0
	goto a
ad:
	m.StepsLeft = b - 1
	co = Fn3263(m, D, f, e)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		k = d
		l = c
		n = D
		o = at
		p = A
		q = e
		r = B
		s = 5
		goto b
	}
	au = co
	goto ae
ag:
	m.StepsLeft = b - 1
	cs = Fn6852(m, f, e)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		k = d
		l = c
		n = K
		o = L
		p = N
		q = e
		r = O
		s = 6
		goto b
	}
	aZ = cs
	goto ah
ai:
	cv = base.B2i32(d == 0)
	if d == 0 {
		a5 = cv
		goto j
	}
	a1 = d & 3
	if a1 != 0 {
		a5 = a1
		goto j
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = 0
	a3 = base.B2i32(c == a2)
	if a3 == a2 {
		goto aR
	}
	a4 = a3
aS:
	if 0 <= af {
		goto d
	}
	aG = a4
	aH = x
	goto f
k:
	if 0 <= x {
		G = a8
		goto c
	}
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = a9
	ba = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	aw = ba
	C = a9
	goto aj
aT:
	if af < 0 {
		aG = a7
		aH = x
		goto f
	}
	a8 = a7
	goto k
d:
	av = 0
	if av <= x {
		G = av
		goto c
	}
	h = av
	goto a
aU:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = base.B2i32(a6^af < 0)
	if a6^af < 0 {
		goto aT
	}
	goto d
j:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= cx {
		goto d
	}
	a8 = a5
	goto k
aR:
	cw = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		goto aU
	}
	a4 = cw
	goto aS
ak:
	m.StepsLeft = b - 1
	cz = Fn4146(m, 3866, c, 0, 2, w)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		k = aw
		l = c
		n = C
		o = x
		p = ad
		q = e
		r = ae
		s = 7
		goto b
	}
	E = cz
	goto al
am:
	cC = base.B2i32(E == 2)
	if E == 2 {
		h = C
		goto a
	}
	ax = cC
	goto an
ao:
	m.StepsLeft = b - 1
	cE = Fn6852(m, f, E)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		k = ax
		l = E
		n = C
		o = x
		p = ad
		q = e
		r = ae
		s = 8
		goto b
	}
	ay = cE
	goto ap
aq:
	if 0 <= ay {
		G = C
		goto c
	}
	h = C
	goto a
as:
	ag = bb
	goto at
au:
	if ag != 0 {
		bd = ag
		be = F
		goto aA
	}
	ah = 0
	goto av
aw:
	m.StepsLeft = b - 1
	cK = Fn6852(m, F, P)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		k = y
		l = P
		n = ah
		o = F
		p = az
		q = aA
		r = aB
		s = 9
		goto b
	}
	ai = cK
	goto ax
ay:
	cN = base.B2i32(0 < ai)
	if 0 < ai {
		h = ah
		goto a
	}
	bc = cN
	goto az
aB:
	cP = base.B2i32(f == 2)
	if f == 2 {
		G = cP
		goto c
	}
	aC = 0
	if y == aC {
		aD = y
		aE = aC
		goto l
	}
	if y&3 != 0 {
		aD = y
		aE = 0
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	aD = bf
	aE = bf >> 31
l:
	aF = aD
	Q = aC
	aj = aE
	goto aC
aD:
	m.StepsLeft = b - 1
	cR = Fn6852(m, P, f)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		k = aF
		l = P
		n = Q
		o = aj
		p = az
		q = aA
		r = aB
		s = 10
		goto b
	}
	bg = cR
	goto aE
aF:
	if aj < bg {
		h = Q
		goto a
	}
	G = Q
	goto c
aG:
	aI = 0
	if aH <= aI {
		h = aI
		goto a
	}
	bh = aI
	goto aH
aI:
	bi = G
	goto aJ
aK:
	m.G0 = w + 32
	m.StepsLeft = b
	return h
}
func Fn7094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cS = Fn7094(m, S, e, T, f)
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
	cZ = Fn7094(m, Y, e, Z, f)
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
	c6 = Fn7094(m, ad, e, ae, f)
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
	di = Fn7102(m, K, L, aj)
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
	dt = Fn7094(m, ap, an, aq, ao)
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
	dB = Fn7094(m, aw, at, d, av)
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
	dL = Fn7094(m, ay, P, d, Q)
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
	dT = Fn7094(m, a4, P, d, Q)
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
func Fn7561(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, bV, bW, bX, bY, bZ, t, b0, b1, b2, b3, b4, b5, b6, b7, b int32
	var e, aU, aV, d, aW, f, I, b8, b9, ca, cb, cc, cd, ce, g, cf int32
	var cg, aX, aY, i, ad, j, ch, ae, ci, aZ, a0, a1, au, av, cj, a2 int32
	var ck, y, z, cl, cm, cn, co, cp, cq, cr, cs, J, ct, cu, cv, cw int32
	var cx, cy, cz, a3, cA, cB, cC, aw, cD, a4, a5, cE, cF, cG, cH, cI int32
	var cJ, cK, a6, cL, cM, cN, cO, cP, a7, cQ, cR, a8, cS, cT, cU, cV int32
	var cW, cX, cY, x, cZ, c0, c1, c2, c3, c4, c5, ax, c6, ay, c7, c8 int32
	var a9, ba, bb, az, c9, bc, da, db, dc, bd, dd, de, be, df, dg, dh int32
	var di, dj, bf, dk, dl, dm, dn, do, dp, dq, dr, bg, K, bh, ds, af int32
	var ag, dt, bi, bj, ah, ai, du, bk, dv, dw, dx, bl, aj, dy, bm, bn int32
	var dz, dA, aA, dB, dC, bo, bp, k, bq, h, br, dD, A, dE, bs, dF int32
	var aB, bt, dG, dH, bu, dI, dJ, L, bv, bw, B, aC, dK, bx, N, C int32
	var dL, by, dM, dN, dO, dP, dQ, dR, dS, dT, ak, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, bz, d2, d3, bA, d4, d5, d6, d7, d8, d9, bB, ea, eb int32
	var ec, ed, ee, bC, ef, O, eg, bD, aD, eh, bE, ei, bF, bG, aE, aF int32
	var ej, aG, al, ek, el, u, D, aH, em, bH, am, E, en, P, eo, bI int32
	var ep, aI, Q, F, eq, bJ, er, es, et, eu, ev, bK, ew, ex, an, bL int32
	var ey, aJ, ez, eA, eB, eC, eD, eE, eF, eG, bM, eH, eI, aK, eJ, bN int32
	var eK, eL, aL, eM, eN, eO, eP, eQ, eR, bO, eS, eT, eU, bP, eV, R int32
	var eW, S, eX, eY, eZ, bQ, e0, e1, e2, ao, T, ap, aq, e3, U, V int32
	var ar, W, e4, bR, X, Y, Z, G, e5, H, aa, ab, ac, e6, bS, e7 int32
	var bT, bU, e8, aM, aN, aO, aP, e9, fa, as, fb, fc, fd, aQ, at, aR int32
	var aS, aT, fe, ff, fg, fh, l, n, o, p, q, r, s, fi, fj, fk int32
	var fl, fm, fn, v, fo, fp, fq int32
	w = 0
	bV = m.G1
	if bV == 2 {
		goto r
	}
	b = l0
	e = l1
	aU = w
	aV = w
	d = w
	aW = w
	f = w
	I = w
s:
	b8 = m.G1
	if b8 == 2 {
		goto t
	}
	g = w
u:
	cf = m.G1
	if cf == 0 {
		goto v
	}
	i = aU
	ad = aV
	j = aW
w:
	ch = m.G1
	if ch == 0 {
		goto x
	}
	ae = ad
y:
	ci = m.G1
	if ci == 0 {
		goto z
	}
	au = i
	av = ae
A:
	cj = m.G1
	a2 = 0
	if base.B2i32(cj == a2)|base.B2i32(g == a2) != 0 {
		goto B
	}
C:
	y = au
	z = av
f:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
E:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	dq = m.G1
	if dq == 0 {
		goto H
	}
	bg = y
I:
	K = bg
	bh = z
J:
	ds = m.G1
	if ds == 0 {
		goto K
	}
	af = bh
	ag = I
L:
	dt = m.G1
	if dt == 0 {
		goto M
	}
	ah = K
	ai = af
N:
	du = m.G1
	if ai != 0 {
		goto O
	}
	bk = 1
P:
	if bk != 0 {
		goto Q
	}
	aj = ah
R:
	dy = m.G1
	if dy == 0 {
		goto S
	}
	bo = aj
	bp = ag
T:
	k = bo
	bq = ai
	h = bp
U:
	br = 12288
	dD = m.G1
	if dD != 0 {
		goto V
	}
	A = base.B2i32(k&br == br)
W:
	dE = m.G1
	if dE == 0 {
		goto X
	}
	B = k
	aC = A
Y:
	dK = m.G1
	if dK == 0 {
		goto Z
	}
	N = aC
	C = f
aa:
	dL = m.G1
	if C != 0 {
		goto ab
	}
	by = 1
ac:
	if by != 0 {
		goto ad
	}
	aE = B
	aF = N
ae:
	ej = m.G1
	if ej == 0 {
		X = aF
		Y = d
		Z = C
		G = aE&-3145729 | 1048576
		goto b
	}
	aG = aE
	al = aF
h:
	ek = m.G1
	if ek == 0 {
		goto af
	}
	u = aG
	D = al
	aH = C
ag:
	em = m.G1
	if em == 0 {
		goto ah
	}
	am = d
	E = aH
ai:
	en = m.G1
	if en == 0 {
		goto aj
	}
	P = am
ak:
	eo = m.G1
	if eo == 0 {
		goto al
	}
	Q = u
	F = D
am:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(g == 5) != 0 {
		goto an
	}
	R = E
ao:
	eW = m.G1
	if eW != 0 {
		goto ap
	}
	S = j + 12
aq:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 6) != 0 {
		goto ar
	}
	bQ = Q
as:
	e0 = m.G1
	if e0 == 0 {
		goto at
	}
	ao = bQ
	T = F
	ap = S
	aq = R
au:
	e3 = m.G1
	if e3 == 0 {
		goto av
	}
	U = ao
	V = T
	ar = ap
	W = aq
aw:
	e4 = m.G1
	if e4 != 0 {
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
	bR = U & -3145729
ay:
	X = V
	Y = ar
	Z = W
	G = bR
b:
	e5 = m.G1
	if e5 == 0 {
		goto az
	}
aA:
	H = G
	aa = X
	ab = Y
	ac = Z
c:
	e6 = m.G1
	if e6 == 0 {
		goto aB
	}
	aM = H
	aN = aa
	aO = ab
	aP = ac
aC:
	e9 = m.G1
	if e9 == 0 {
		goto aD
	}
	as = b
aE:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(g == 7) != 0 {
		goto aF
	}
aG:
	fd = m.G1
	if fd == 0 {
		goto aH
	}
	aQ = as
	at = aM
	aR = aN
	aS = aO
	aT = aP
i:
	fe = m.G1
	if fe == 0 {
		goto aI
	}
aJ:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(g == 8) != 0 {
		goto aK
	}
aL:
	fh = m.G1
	if fh == 0 {
		goto aM
	}
	m.StepsLeft = c
	return
r:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 32
	bZ = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b = b0
	e = b7
	aU = b1
	aV = b2
	d = b3
	aW = b4
	f = b5
	I = b6
	goto s
a:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = s
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = r
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 32
	m.StepsLeft = c
	return
t:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	g = ce
	goto u
v:
	cg = m.G0
	aX = cg - 16
	m.G0 = aX
	aY = *(*int32)(unsafe.Add(a, uint32(b)))
	i = aY
	ad = base.B2i32(aY&542720 == 0)
	j = aX
	goto w
x:
	if ad != 0 {
		K = i
		bh = ad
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
	aZ = b & 3
	if aZ != 0 {
		y = i
		z = aZ
		goto f
	}
	a0 = base.B2i32(i&16415 != 16389)
	if i&16415 != 16389 {
		y = i
		z = a0
		goto f
	}
	a1 = i & -16411
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	au = a1
	av = a0
	goto A
B:
	m.StepsLeft = c - 1
	Fn4105(m, b)
	a = m.M
	c = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		l = b
		n = au
		o = av
		p = d
		q = f
		r = I
		s = 0
		goto a
	}
	goto C
D:
	cm = m.G1
	if cm == 2 {
		goto aN
	}
	J = b
aO:
	ct = m.G1
	if ct == 2 {
		goto aP
	}
	a3 = 0
aQ:
	cA = m.G1
	if cA == 0 {
		goto aR
	}
	aw = J
aS:
	cD = m.G1
	a4 = 0
	if base.B2i32(cD == a4)|base.B2i32(a3 == a4) != 0 {
		goto aT
	}
aU:
	cF = m.G1
	if cF == 0 {
		goto aV
	}
d:
	a7 = 1
	cQ = m.G1
	if cQ == a7 {
		l = b
		n = y
		o = z
		p = d
		q = f
		r = I
		s = a7
		goto a
	}
	goto E
aN:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	J = cs
	goto aO
aW:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = a5
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + a6
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aw
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + a6
	goto d
aP:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	a3 = cz
	goto aQ
aR:
	if J == 0 {
		goto d
	}
	if J&3 != 0 {
		goto d
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	if cB&8 == 0 {
		goto d
	}
	cC = *(*int32)(unsafe.Add(a, _consts[66]))
	aw = cC
	goto aS
aT:
	a5 = 0
	m.StepsLeft = c - 1
	Fn3993(m, aw, 16901375, a5)
	a = m.M
	c = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto aW
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	a8 = 0
	cS = m.G1
	if cS == 2 {
		goto aX
	}
	x = b
aY:
	cZ = m.G1
	if cZ == 2 {
		goto aZ
	}
	ax = a8
a0:
	c6 = m.G1
	if c6 != 0 {
		goto a1
	}
	ay = base.B2i32(x == 0)
a2:
	c7 = m.G1
	c8 = m.G1
	if c8 != 0 {
		goto a3
	}
	if ay != 0 {
		goto g
	}
	if x&3 != 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a9&2048 != 0 {
		goto g
	}
	ba = base.B2i32(a9&16415 != 16389)
a4:
	if ba != 0 {
		goto a5
	}
	bb = 1
a6:
	az = 0
	c9 = m.G1
	if base.B2i32(c9 == az)|base.B2i32(ax == az) != 0 {
		goto a7
	}
	bc = az
a8:
	if bc != 0 {
		goto a9
	}
ba:
	db = m.G1
	if db == 0 {
		goto j
	}
g:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(ax == 1) != 0 {
		goto bb
	}
bc:
	de = m.G1
	if de == 0 {
		goto bd
	}
j:
	dp = m.G1
	if dp == 1 {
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
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	x = cY
	goto aY
k:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = be
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + bf
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = x
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + bf
	goto j
aZ:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	ax = c5
	goto a0
a1:
	ay = a8
	goto a2
a3:
	ba = ay
	goto a4
a5:
	bb = c7
	goto a6
a7:
	bc = bb
	goto a8
a9:
	m.StepsLeft = c - 1
	Fn7564(m, x)
	a = m.M
	c = m.StepsLeft
	da = m.G1
	if da == 1 {
		be = 0
		goto k
	}
	goto ba
bb:
	m.StepsLeft = c - 1
	Fn4103(m, x)
	a = m.M
	c = m.StepsLeft
	bd = 1
	dd = m.G1
	if dd == bd {
		be = bd
		goto k
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dr = *(*int32)(unsafe.Add(a, uint32(b)))
	bg = dr
	goto I
K:
	af = base.B2i32(uint32(K&532676608) < 12582912)
	ag = 1
	goto L
M:
	if af != 0 {
		k = K
		bq = af
		h = ag
		goto U
	}
	bi = 127
	bj = int32(uint32(K)>>22) & bi
	ah = bj
	ai = base.B2i32(bj != bi)
	goto N
O:
	bk = du
	goto P
Q:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(g == 3) != 0 {
		goto be
	}
	bl = ah
bf:
	aj = bl
	goto R
be:
	m.StepsLeft = c - 1
	dw = Fn3568(m, b)
	a = m.M
	c = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		l = b
		n = ah
		o = ai
		p = d
		q = f
		r = ag
		s = 3
		goto a
	}
	bl = dw
	goto bf
S:
	bm = 0
	if aj < bm {
		aA = bm
		goto l
	}
	bn = aj & 16777215
	dz = *(*int32)(unsafe.Add(a, _consts[50]))
	if dz <= bn {
		aA = 0
		goto l
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bn<<4)+uint32(_consts[51])))
	aA = dA
l:
	dB = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	dC = *(*int32)(unsafe.Add(a, uint32(b)))
	bo = dC
	bp = dB
	goto T
V:
	A = bq
	goto W
X:
	if A != 0 {
		aM = k
		aN = A
		aO = d
		aP = f
		goto aC
	}
	if k&8192 == 0 {
		goto bg
	}
	if k&1073745920 != 0 {
		goto bh
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b+20)))
	L = dJ
m:
	if e < 0 {
		aQ = b
		at = L
		aR = A
		aS = d
		aT = f
		goto i
	}
	if L < e {
		aQ = b
		at = L
		aR = A
		aS = d
		aT = f
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	bw = bv & 3145728
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bw
	B = bv
	aC = bw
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
	bs = 1610612736
bj:
	aB = bs
bk:
	bt = 66584576
	if aB&bt != bt {
		goto bl
	}
	dG = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(dG+16))))
	bu = dH
bm:
	L = bu - h - 16
	goto m
e:
	dF = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aB = dF
	goto bk
bi:
	bs = 1879048193
	goto bj
bl:
	bu = int32(uint32(aB)>>17)&508 + 12
	goto bm
bh:
	dI = *(*int32)(unsafe.Add(a, uint32(b+12)))
	L = dI
	goto m
Z:
	if e != 0 {
		u = B
		D = aC
		aH = f
		goto ag
	}
	bx = int32(uint32(B)>>22) & 127
	N = bx
	C = base.B2i32(uint32(bx) < 3)
	goto aa
ab:
	by = dL
	goto ac
ad:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 4) != 0 {
		goto bn
	}
	O = B
bo:
	eg = m.G1
	if eg != 0 {
		goto bp
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O+12)))
	aD = base.B2i32(bD != 1)
	if bD != 1 {
		aG = O
		al = aD
		goto h
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(O+71))))
	bE = eh & 1
	if bE != 0 {
		aG = bE
		al = aD
		goto h
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)))
	bF = aD
	bG = ei
bq:
	aE = bG
	aF = bF
	goto ae
bn:
	dN = m.G1
	if dN == 2 {
		goto br
	}
	ak = N
bs:
	dU = m.G1
	dV = m.G1
	if dV == 2 {
		goto bt
	}
	bz = 0
bu:
	if base.B2i32(dU == 0)|base.B2i32(bz == 0) != 0 {
		goto bv
	}
	bA = ak
bw:
	d4 = m.G1
	if d4 == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ef = m.G1
	if ef == 1 {
		l = b
		n = B
		o = N
		p = d
		q = C
		r = h
		s = 4
		goto a
	}
	O = bC
	goto bo
br:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	ak = dT
	goto bs
by:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = 0
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + bB
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ak
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + bB
	bC = 0
	goto n
bt:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bz = d1
	goto bu
bv:
	m.StepsLeft = c - 1
	d2 = Fn3590(m, ak)
	a = m.M
	c = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto by
	}
	bA = d2
	goto bw
bx:
	bC = bA
	goto n
bp:
	bF = N
	bG = O
	goto bq
af:
	el = *(*int32)(unsafe.Add(a, uint32(b)))
	X = al
	Y = d
	Z = C
	G = el&-3145729 | 2097152
	goto b
ah:
	if D == 0 {
		H = u
		aa = D
		ab = d
		ac = aH
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b+12)))
	am = base.B2i32(e <= bH)
	E = bH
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
	bI = b + 16
	if u&8192 != 0 {
		goto bz
	}
	aI = bI
bA:
	Q = aI + E
	F = e + aI
	goto am
bz:
	ep = *(*int32)(unsafe.Add(a, uint32(bI)))
	aI = ep
	goto bA
an:
	bJ = 0
	er = m.G1
	if er == 2 {
		goto bB
	}
	an = b
	bL = bJ
bC:
	ey = m.G1
	if ey != 0 {
		goto bD
	}
	aJ = 0
bE:
	ez = m.G1
	eA = m.G1
	if eA == 2 {
		goto bF
	}
	bM = bJ
bG:
	if base.B2i32(ez == 0)|base.B2i32(bM == 0) != 0 {
		goto bH
	}
	aK = an
bI:
	eJ = m.G1
	if eJ == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eV = m.G1
	if eV == 1 {
		l = b
		n = Q
		o = F
		p = P
		q = E
		r = h
		s = 5
		goto a
	}
	R = bP
	goto ao
bK:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = 0
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = an
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = aJ
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 8
	bP = 0
	goto o
bB:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 8
	ev = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bK)))
	ex = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	an = ew
	bL = ex
	goto bC
bD:
	aJ = bL
	goto bE
bF:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bM = eG
	goto bG
bH:
	m.StepsLeft = c - 1
	eH = Fn3568(m, an)
	a = m.M
	c = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		goto bK
	}
	aK = eH
	goto bI
bJ:
	if aK < 0 {
		aL = aJ
		goto p
	}
	bN = aK & 16777215
	eK = *(*int32)(unsafe.Add(a, _consts[50]))
	if eK <= bN {
		aL = 0
		goto p
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bN<<4)+uint32(_consts[51])))
	aL = eL
p:
	bP = aL
	goto o
ap:
	S = P
	goto aq
ar:
	m.StepsLeft = c - 1
	eY = Fn7539(m, Q, F, R, S)
	a = m.M
	c = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		l = b
		n = Q
		o = F
		p = S
		q = R
		r = h
		s = 6
		goto a
	}
	bQ = eY
	goto as
at:
	e1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	e2 = *(*int32)(unsafe.Add(a, uint32(b)))
	X = F
	Y = S
	Z = R
	G = e1 | e2&-3145729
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
	bR = U
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = e
	bS = b + 16
	if H&8192 != 0 {
		goto bL
	}
	bT = bS
bM:
	bU = bT + e
	e8 = 0
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(e8)
	if h < 2 {
		goto q
	}
	if h == 0 {
		goto q
	}
	base.MemoryFill(m, bU, int32(0), h)
q:
	m.G0 = j + 16
	m.StepsLeft = c
	return
bL:
	e7 = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = e7
	goto bM
aD:
	fa = *(*int32)(unsafe.Add(a, _consts[66]))
	as = fa
	goto aE
aF:
	m.StepsLeft = c - 1
	Fn3993(m, as, 16860510, 0)
	a = m.M
	c = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		l = as
		n = aM
		o = aN
		p = aO
		q = aP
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
	m.StepsLeft = c - 1
	Fn4013(m, 16894294, j)
	a = m.M
	c = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		l = aQ
		n = at
		o = aR
		p = aS
		q = aT
		r = h
		s = 8
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn4105(m, b)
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
	cM = *(*int32)(unsafe.Add(a, _consts[66]))
	az = cM
	goto aH
aI:
	bn = 0
	m.StepsLeft = c - 1
	Fn3993(m, az, 16901375, bn)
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
	Fn7564(m, H)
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
	Fn4103(m, H)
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
	dB = Fn7602(m, b)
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
	dH = Fn6094(m, I, 5, 16860765, 3377)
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
	dL = Fn3602(m, b, P)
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
	dO = Fn7601(m, b, h)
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
	dV = Fn7619(m, V, G, ao, h)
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
	d7 = Fn7619(m, K, S, ap, h)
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
	Fn7653(m, b, ad, ab, aa, 0, ac)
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
	ez = Fn3597(m, ae, bS)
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
	eF = Fn3597(m, ar, aT)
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
	Fn3993(m, at, 16894408, g)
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
	Fn3993(m, bc, 16860096, bd)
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
func Fn7693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bo, bp, bq, br, bs, s, bt, bu, bv, bw, bx, by, bz, bA, I int32
	var p, q, aK, y, n, aL, o, bB, bC, bD, bE, bF, bG, bH, e, bI int32
	var bJ, aM, J, z, bK, aN, r, ah, bL, aO, aP, bM, bN, bO, K, L int32
	var bP, aQ, bQ, bR, ai, N, bS, aj, bT, bU, bV, aR, bW, aS, O, bX int32
	var aT, P, ak, bY, bZ, b0, b1, aU, al, b2, b3, am, b4, b5, aV, ax int32
	var ay, b6, b7, an, az, aA, b8, b9, ca, aW, aX, aB, cb, cc, aY, c int32
	var d, aC, cd, ce, aZ, aD, a0, a1, a2, t, A, cf, cg, a3, ch, ci int32
	var cj, a4, ck, cl, u, cm, a5, aE, cn, co, cp, ao, cq, a6, a7, cr int32
	var aF, a8, a9, ap, Q, aq, R, cs, ba, ct, cu, cv, bb, ar, cw, bc int32
	var bd, cx, cy, aG, cz, as, at, cA, cB, cC, be, F, S, T, U, cD int32
	var cE, cF, V, cG, cH, cI, B, aH, aI, au, v, cJ, W, w, cK, cL int32
	var cM, C, cN, cO, cP, av, cQ, cR, cS, cT, X, Y, cU, cV, cW, D int32
	var G, Z, aa, ab, cX, cY, bf, cZ, c0, c1, bg, aw, c2, bh, c3, H int32
	var ac, ad, ae, af, ag, c4, bi, bj, bk, bl, bm, bn, c5, c6, aJ, c7 int32
	var c8, c9, f, g, h, i, j, k, l, da, db, dc, dd, de, df, x int32
	var dg, dh, di int32
	E = 0
	bo = m.G1
	if bo == 2 {
		goto h
	}
	I = l0
	p = l1
	q = l2
	aK = E
	y = E
	n = E
	aL = E
	o = E
i:
	bB = m.G1
	if bB == 2 {
		goto j
	}
	e = E
k:
	bI = m.G1
	if bI == 0 {
		goto l
	}
	J = aK
	z = aL
m:
	bK = m.G1
	if bK == 0 {
		goto n
	}
	r = I
	ah = J
o:
	bL = m.G1
	if bL == 0 {
		goto p
	}
	K = ah
	L = y
q:
	bP = m.G1
	aQ = 0
	if base.B2i32(bP == aQ)|base.B2i32(e == aQ) != 0 {
		goto r
	}
s:
	bR = m.G1
	if bR == 0 {
		aV = r
		ax = K
		ay = L
		goto t
	}
	ai = K
	N = L
c:
	bS = m.G1
	if bS != 0 {
		goto u
	}
	aj = base.B2i32(r&1 == 0)
v:
	bT = m.G1
	if aj|bT != 0 {
		goto w
	}
	O = r >> 1
x:
	bX = m.G1
	if bX == 0 {
		goto y
	}
	P = aj
	ak = N
z:
	bY = m.G1
	if bY|ak == 0 {
		al = P >> 1
		goto A
	}
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	aU = P
C:
	al = aU
A:
	b2 = m.G1
	if b2 == 0 {
		goto D
	}
	am = ak
E:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
G:
	aV = O
	ax = al
	ay = am
t:
	b6 = m.G1
	if b6 == 0 {
		goto H
	}
	an = aV
	az = ax
	aA = ay
I:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	ca = m.G1
	if ca == 0 {
		goto L
	}
	aW = an
	aX = az
	aB = aA
M:
	cb = m.G1
	if cb == 0 {
		goto N
	}
	c = aW
	d = p
	aC = aX
O:
	cd = m.G1
	if cd == 0 {
		goto P
	}
	t = aC
	A = aB
Q:
	cf = m.G1
	if cf == 0 {
		goto R
	}
S:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 5) != 0 {
		goto T
	}
U:
	ci = m.G1
	if ci == 0 {
		H = c
		ac = d
		ad = t
		ae = A
		af = n
		ag = o
		goto b
	}
V:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(e == 6) != 0 {
		goto W
	}
	u = t
X:
	cm = m.G1
	if cm == 0 {
		goto Y
	}
	aE = A
Z:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(e == 7) != 0 {
		goto aa
	}
	ao = aE
ab:
	cq = m.G1
	if cq == 0 {
		goto ac
	}
	ap = u
	Q = ao
	aq = n
	R = o
ad:
	cs = m.G1
	if aq != 0 {
		goto ae
	}
	ba = 1
af:
	if ba != 0 {
		goto ag
	}
	ar = ap
ah:
	cw = m.G1
	if cw == 0 {
		goto ai
	}
	as = ar
	at = aq
aj:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 9) != 0 {
		goto ak
	}
	be = as
al:
	F = be
	S = Q
	T = at
	U = R
am:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 10) != 0 {
		goto an
	}
	V = d
ao:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(e == 11) != 0 {
		goto ap
	}
aq:
	cI = m.G1
	if cI == 0 {
		H = c
		ac = V
		ad = F
		ae = S
		af = T
		ag = U
		goto b
	}
	B = V
	aH = F
	aI = S
	au = T
	v = U
d:
	cJ = m.G1
	if cJ == 0 {
		goto ar
	}
	W = aH
	w = aI
as:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 12) != 0 {
		goto at
	}
	C = au
au:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 13) != 0 {
		goto av
	}
	av = W
aw:
	cQ = m.G1
	if cQ == 0 {
		goto ax
	}
	X = B
	Y = av
ay:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(e == 14) != 0 {
		goto az
	}
aA:
	cW = m.G1
	if cW == 0 {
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
	cX = m.G1
	cY = m.G1
	if cY != 0 {
		goto aB
	}
	bf = base.B2i32(D&1 == 0)
aC:
	if cX|bf != 0 {
		goto aD
	}
	aw = D >> 1
aE:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 16) != 0 {
		goto aF
	}
aG:
	H = c
	ac = aw
	ad = G
	ae = Z
	af = aa
	ag = ab
b:
	c4 = m.G1
	if c4 == 0 {
		goto aH
	}
	bi = H
	bj = ac
	bk = ad
	bl = ae
	bm = af
	bn = ag
aI:
	c5 = m.G1
	if c5 == 0 {
		goto aJ
	}
	aJ = bi
aK:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 17) != 0 {
		goto aL
	}
aM:
	c9 = m.G1
	if c9 == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 32
	bs = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	bu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(s)+20))
	by = *(*int32)(unsafe.Add(a, uint32(s)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(s)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(s)+4))
	I = bt
	p = bA
	q = bu
	aK = bv
	y = bw
	n = bx
	aL = by
	o = bz
	goto i
a:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = l
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = k
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 32
	m.StepsLeft = b
	return 0
j:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	e = bH
	goto k
l:
	bJ = m.G0
	aM = bJ - 16
	m.G0 = aM
	J = I - 2
	z = aM
	goto m
n:
	switch J {
	case 0:
		aW = I
		aX = J
		aB = y
		goto M
	case 1:
	default:
		an = I
		az = J
		aA = y
		goto I
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	r = aN
	ah = base.B2i32(aN == 0)
	goto o
p:
	if ah != 0 {
		ai = ah
		N = y
		goto c
	}
	aO = r & 3
	if aO != 0 {
		ai = aO
		N = y
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	bM = base.B2i32(aP&31 != 6)
	if aP&31 != 6 {
		ai = bM
		N = y
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(p+8)))
	bO = *(*int32)(unsafe.Add(a, uint32(p+4)))
	K = bO
	L = bN
	goto q
r:
	m.StepsLeft = b - 1
	Fn7820(m, q, r, K, L)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		f = r
		g = p
		h = K
		i = L
		j = n
		k = o
		l = 0
		goto a
	}
	goto s
u:
	aj = ai
	goto v
w:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 1) != 0 {
		goto aO
	}
	aS = r
aP:
	O = aS
	goto x
aO:
	m.StepsLeft = b - 1
	bV = Fn5901(m, r)
	a = m.M
	b = m.StepsLeft
	aR = 1
	bW = m.G1
	if bW == aR {
		f = r
		g = p
		h = aj
		i = N
		j = n
		k = o
		l = aR
		goto a
	}
	aS = bV
	goto aP
y:
	aT = *(*int32)(unsafe.Add(a, uint32(p+4)))
	P = aT
	ak = base.B2i32(aT&1 == 0)
	goto z
B:
	m.StepsLeft = b - 1
	b0 = Fn5901(m, P)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		f = O
		g = p
		h = P
		i = ak
		j = n
		k = o
		l = 2
		goto a
	}
	aU = b0
	goto C
D:
	b3 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	am = b3
	goto E
F:
	m.StepsLeft = b - 1
	Fn7652(m, q, O, al, am)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		f = O
		g = p
		h = al
		i = am
		j = n
		k = o
		l = 3
		goto a
	}
	goto G
H:
	b7 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	H = b7
	ac = p
	ad = ax
	ae = ay
	af = n
	ag = o
	goto b
J:
	m.StepsLeft = b - 1
	Fn8601(m, an, 2, 3)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		f = an
		g = p
		h = az
		i = aA
		j = n
		k = o
		l = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cc = *(*int32)(unsafe.Add(a, uint32(p+4)))
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	c = cc
	d = aY
	aC = base.B2i32(aY == 0)
	goto O
P:
	if aC != 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	a1 = aB
	a2 = ce & 31
aQ:
	t = a2 - 5
	A = a1
	goto Q
f:
	aZ = base.I32_rotl(d, int32(31))
	aD = base.B2i32(5 < uint32(aZ))
	if aD == 0 {
		goto aR
	}
aS:
	a1 = aD
	a2 = d&1 | 20
	goto aQ
aR:
	a0 = int32(1) << (uint(aZ) % 32) & 43
	if a0 != 0 {
		B = d
		aH = a0
		aI = aD
		au = n
		v = o
		goto d
	}
	goto aS
R:
	switch t {
	case 0:
		goto V
	case 1:
	default:
		B = d
		aH = t
		aI = A
		au = n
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
	goto S
T:
	a3 = 1
	m.StepsLeft = b - 1
	Fn7820(m, q, d, a3, c)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == a3 {
		f = c
		g = d
		h = t
		i = A
		j = n
		k = o
		l = 5
		goto a
	}
	goto U
W:
	a4 = 0
	m.StepsLeft = b - 1
	ck = Fn7658(m, q, d, a4, a4)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		f = c
		g = d
		h = t
		i = A
		j = n
		k = o
		l = 6
		goto a
	}
	u = ck
	goto X
Y:
	a5 = base.B2i32(u < 0)
	if u < 0 {
		bi = c
		bj = d
		bk = u
		bl = a5
		bm = n
		bn = o
		goto aI
	}
	aE = a5
	goto Z
aa:
	m.StepsLeft = b - 1
	co = Fn7602(m, q)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		f = c
		g = d
		h = u
		i = aE
		j = n
		k = o
		l = 7
		goto a
	}
	ao = co
	goto ab
ac:
	if ao != 0 {
		F = u
		S = ao
		T = n
		U = o
		goto am
	}
	a6 = q + 16
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if a7&8192 != 0 {
		goto aT
	}
	aF = a6
aU:
	a8 = 127
	a9 = int32(uint32(a7)>>22) & a8
	ap = a9
	Q = aF
	aq = base.B2i32(a9 != a8)
	R = u + aF
	goto ad
aT:
	cr = *(*int32)(unsafe.Add(a, uint32(a6)))
	aF = cr
	goto aU
ae:
	ba = cs
	goto af
ag:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 8) != 0 {
		goto aV
	}
	bb = ap
aW:
	ar = bb
	goto ah
aV:
	m.StepsLeft = b - 1
	cu = Fn3568(m, q)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		f = c
		g = d
		h = ap
		i = Q
		j = aq
		k = R
		l = 8
		goto a
	}
	bb = cu
	goto aW
ai:
	bc = 0
	if ar < bc {
		aG = bc
		goto g
	}
	bd = ar & 16777215
	cx = *(*int32)(unsafe.Add(a, _consts[50]))
	if cx <= bd {
		aG = 0
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bd<<4)+uint32(_consts[51])))
	aG = cy
g:
	cz = *(*int32)(unsafe.Add(a, uint32(q)))
	as = aG
	at = cz & 3145728
	goto aj
ak:
	m.StepsLeft = b - 1
	cB = Fn7600(m, Q, R, as, at)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		f = c
		g = d
		h = as
		i = Q
		j = at
		k = R
		l = 9
		goto a
	}
	be = cB
	goto al
an:
	m.StepsLeft = b - 1
	cE = Fn7601(m, d, 0)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		f = c
		g = d
		h = F
		i = S
		j = T
		k = U
		l = 10
		goto a
	}
	V = cE
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn7652(m, q, F, V, c)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		f = c
		g = V
		h = F
		i = S
		j = T
		k = U
		l = 11
		goto a
	}
	goto aq
ar:
	W = z + 12
	w = z + 8
	goto as
at:
	m.StepsLeft = b - 1
	cL = Fn7601(m, q, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		f = c
		g = B
		h = W
		i = w
		j = au
		k = v
		l = 12
		goto a
	}
	C = cL
	goto au
av:
	m.StepsLeft = b - 1
	cO = Fn6819(m, B, W, w, C, 2)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		f = c
		g = B
		h = W
		i = w
		j = C
		k = v
		l = 13
		goto a
	}
	av = cO
	goto aw
ax:
	cR = base.B2i32(av == 0)
	if av == 0 {
		D = B
		G = cR
		Z = w
		aa = C
		ab = v
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(z)+12))
	X = cT
	Y = cS
	goto ay
az:
	m.StepsLeft = b - 1
	Fn7652(m, q, X, Y, c)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		f = c
		g = X
		h = Y
		i = w
		j = C
		k = v
		l = 14
		goto a
	}
	goto aA
aB:
	bf = G
	goto aC
aD:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 15) != 0 {
		goto aX
	}
	bg = D
aY:
	aw = bg
	goto aE
aX:
	m.StepsLeft = b - 1
	c0 = Fn5901(m, D)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		f = c
		g = D
		h = G
		i = Z
		j = aa
		k = ab
		l = 15
		goto a
	}
	bg = c0
	goto aY
aF:
	bh = 1
	m.StepsLeft = b - 1
	Fn7652(m, q, aw, bh, c)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == bh {
		f = c
		g = aw
		h = G
		i = Z
		j = aa
		k = ab
		l = 16
		goto a
	}
	goto aG
aH:
	m.G0 = z + 16
	m.StepsLeft = b
	return H
aJ:
	c6 = *(*int32)(unsafe.Add(a, _consts[74]))
	aJ = c6
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3993(m, aJ, 16902450, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		f = aJ
		g = bj
		h = bk
		i = bl
		j = bm
		k = bn
		l = 17
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7752(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, dF, dG, dH, dI, dJ, L, dK, dL, dM, dN, dO, n, ad, aV, bR int32
	var ae, dP, dQ, dR, dS, dT, dU, dV, d, dW, dX, af, e, dY, bS, dZ int32
	var d0, d1, d2, d3, t, d4, d5, d6, d7, d8, d9, ea, bT, N, bU, aW int32
	var aX, aY, ag, eb, ec, ed, ee, ef, eg, eh, ah, ei, ej, bV, bW, ek int32
	var bX, bY, bZ, b0, el, aZ, em, a0, B, en, ai, eo, b1, C, ep, eq int32
	var er, es, et, O, eu, ev, ew, ex, ey, D, b2, b3, b4, b5, ez, eA int32
	var eB, eC, eD, eE, eF, b6, eG, eH, a1, aj, eI, eJ, b7, b8, a2, a3 int32
	var P, a4, b9, eK, ak, eL, eM, ca, cb, al, am, eN, cc, eO, cd, eP int32
	var eQ, ce, eR, eS, eT, a5, cf, eU, eV, cg, Q, eW, eX, eY, eZ, e0 int32
	var e1, e2, R, e3, e4, e5, ch, e6, an, e7, e8, ao, e9, fa, ci, fb int32
	var a6, fc, cj, a7, fd, fe, ff, fg, fh, E, fi, fj, fk, fl, fm, fn int32
	var o, u, ap, a8, ck, cl, fo, fp, fq, fr, fs, ft, fu, v, fv, fw int32
	var cm, fx, S, w, fy, cn, fz, fA, fB, co, fC, cp, fD, F, fE, aq int32
	var fF, fG, fH, cq, cr, fI, T, fJ, fK, fL, fM, fN, cs, fO, fP, fQ int32
	var fR, fS, G, H, I, fT, fU, fV, fW, fX, fY, J, fZ, f0, f1, f2 int32
	var f3, a9, ba, bb, bc, f4, f5, f6, f7, f8, f9, x, ga, gb, gc, gd int32
	var ge, ct, y, ar, gf, cu, cv, cw, bd, be, gg, gh, cx, gi, bf, gj int32
	var p, cy, gk, gl, cz, cA, as, at, gm, cB, gn, gp, gq, cC, r, gr int32
	var cD, cE, gs, gt, bg, gu, au, gv, gw, cF, cG, av, f, gx, cH, gy int32
	var gz, gA, cI, aw, gB, cJ, cK, gC, gD, bh, cL, gE, ax, gF, ay, gG int32
	var gH, gI, gJ, gK, bi, gL, gM, gN, U, cM, cN, gO, gP, gQ, gR, gS int32
	var gT, gU, V, gV, gW, cO, cP, z, cQ, W, gX, gY, gZ, cR, g0, g1 int32
	var bj, g2, az, g3, X, g4, g5, cS, g6, aA, g7, cT, g8, aB, g9, ha int32
	var hb, bk, hc, bl, hd, he, hf, aC, aD, aE, hg, hh, hi, hj, hk, hl int32
	var bm, hm, hn, ho, cU, hp, A, hq, bn, cV, hr, hs, q, cW, ht, cX int32
	var hu, cY, hv, bo, s, cZ, hw, hx, hy, hz, hA, c, hB, hC, aF, hD int32
	var aG, hE, c0, aH, hF, bp, K, c1, c2, c3, c4, bq, c5, c6, c7, br int32
	var c8, c9, hG, Y, da, hH, aI, aJ, aK, aL, hI, hJ, hK, bs, hL, bt int32
	var hM, db, dc, dd, hN, aM, bu, bv, bw, hO, bx, hP, hQ, hR, hS, hT int32
	var by, hU, hV, hW, aN, de, df, hX, hY, hZ, h0, h1, h2, h3, bz, h4 int32
	var h5, dg, h6, aO, bA, h7, dh, h8, h9, bB, ia, ib, ic, di, id, ie int32
	var dj, dk, ig, ih, ii, ij, ik, il, bC, im, in, io, ip, iq, bD, aP int32
	var bE, bF, ir, bG, is, it, iu, iv, iw, bH, ix, iy, iz, aQ, dl, dm int32
	var iA, iB, iC, iD, iE, iF, iG, bI, iH, iI, dn, iJ, aR, bJ, iK, do int32
	var iL, iM, bK, iN, iO, iP, dp, iQ, iR, dq, dr, iS, iT, iU, iV, iW int32
	var iX, bL, iY, iZ, i0, i1, i2, aS, Z, aa, ab, i3, i4, aT, i5, i6 int32
	var i7, ds, dt, du, dv, i8, i9, bM, ja, dw, dx, dy, jb, bN, jc, jd int32
	var je, jf, jg, jh, dz, ji, jj, aU, bO, jk, jl, jm, jn, jo, jp, jq int32
	var bP, jr, dA, js, jt, bQ, ju, dB, jv, jw, dC, dD, jx, jy, jz, jA int32
	var jB, jC, dE, jD, jE, jF, jG, jH, g, h, i, j, k, jI, jJ, jK int32
	var jL, jM, jN, ac, jO, jP, jQ int32
	_, _ = fL, fO
	l = 0
	dF = m.G1
	if dF == 2 {
		goto z
	}
	n = l0
	ad = l1
	aV = l
	bR = l
	ae = l
A:
	dP = m.G1
	if dP == 2 {
		goto B
	}
	d = l
C:
	dW = m.G1
	if dW == 0 {
		goto D
	}
	e = bR
E:
	dY = m.G1
	bS = 0
	if base.B2i32(dY == bS)|base.B2i32(d == bS) != 0 {
		goto F
	}
G:
	ge = m.G1
	if ge == 0 {
		goto H
	}
	y = ad
	ar = aV
I:
	gf = m.G1
	if gf == 0 {
		goto J
	}
	be = ar
K:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(d == 1) != 0 {
		goto L
	}
	bf = y
M:
	gj = m.G1
	if gj == 0 {
		goto N
	}
O:
	p = bf
	cy = be
P:
	gk = m.G1
	if gk == 0 {
		goto Q
	}
	as = cy
	at = ae
R:
	gm = m.G1
	if as != 0 {
		goto S
	}
	cB = 1
T:
	if cB != 0 {
		goto U
	}
	r = at
V:
	gr = m.G1
	if gr == 0 {
		goto W
	}
	au = as
X:
	gv = m.G1
	if gv == 0 {
		goto Y
	}
	av = n
	f = au
Z:
	gx = m.G1
	if f != 0 {
		goto aa
	}
	cH = 1
ab:
	if cH != 0 {
		goto ac
	}
	aw = av
ad:
	gB = m.G1
	if gB == 0 {
		goto ae
	}
	ax = aw
af:
	gF = m.G1
	if base.B2i32(gF == 0)|base.B2i32(d == 4) != 0 {
		goto ag
	}
	A = r
ah:
	hq = m.G1
	if hq == 0 {
		goto ai
	}
	aI = ax
	aJ = p
	aK = f
	aL = A
aj:
	hI = m.G1
	if base.B2i32(hI == 0)|base.B2i32(d == 5) != 0 {
		goto ak
	}
	bs = aJ
al:
	hL = m.G1
	if hL == 0 {
		goto am
	}
	aM = aI
	bu = bs
	bv = aK
	bw = aL
an:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(d == 6) != 0 {
		goto ao
	}
ap:
	iq = m.G1
	if iq == 0 {
		goto aq
	}
	bD = aM
	aP = bu
	bE = bv
	bF = bw
ar:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(d == 7) != 0 {
		goto as
	}
at:
	i2 = m.G1
	if i2 == 0 {
		goto au
	}
	aS = bD
	Z = aP
	aa = bE
	ab = bF
g:
	i3 = m.G1
	if i3 == 0 {
		goto av
	}
	aT = aS
aw:
	i5 = m.G1
	if base.B2i32(i5 == 0)|base.B2i32(d == 8) != 0 {
		goto ax
	}
ay:
	i7 = m.G1
	if i7 == 0 {
		goto az
	}
	ds = aT
	dt = Z
	du = aa
	dv = ab
aA:
	i8 = m.G1
	if i8 == 0 {
		goto aB
	}
	bN = dt
aC:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(d == 9) != 0 {
		goto aD
	}
aE:
	jH = m.G1
	if jH == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 20
	dJ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(L)))
	dL = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(L)+16))
	dO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	n = dK
	ad = dO
	aV = dL
	bR = dM
	ae = dN
	goto A
a:
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = k
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 4
	jN = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = g
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = j
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 20
	m.StepsLeft = b
	return 0
B:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	d = dV
	goto C
D:
	dX = m.G0
	af = dX - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = n
	e = af
	goto E
F:
	dZ = m.G1
	if dZ == 2 {
		goto aG
	}
	bT = l
	N = 16788198
	bU = l
	aW = l
	aX = 16848129
	aY = 16949296
	ag = l
aH:
	eb = m.G1
	if eb == 2 {
		goto aI
	}
	ah = l
aJ:
	ei = m.G1
	if ei == 0 {
		goto aK
	}
	a0 = bT
	B = bU
aL:
	en = m.G1
	if en == 0 {
		goto aM
	}
	ai = a0
aN:
	eo = m.G1
	b1 = 0
	if base.B2i32(eo == b1)|base.B2i32(ah == b1) != 0 {
		goto aO
	}
	an = ai
aP:
	e7 = m.G1
	if e7 == 0 {
		goto aQ
	}
	ao = aW
aR:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(ah == 1) != 0 {
		goto aS
	}
	a6 = N
aT:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(ah == 2) != 0 {
		goto aU
	}
i:
	f3 = m.G1
	if f3 == 0 {
		goto aV
	}
j:
	gd = m.G1
	if gd == 1 {
		g = n
		h = ad
		i = aV
		j = ae
		k = 0
		goto a
	}
	goto G
aG:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 28
	d3 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(d3)))
	d4 = *(*int32)(unsafe.Add(a, uint32(t)))
	d5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	d8 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	d9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bT = ea
	N = d9
	bU = d7
	aW = d8
	aX = d5
	aY = d4
	ag = d6
	goto aH
h:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = bc
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = bb
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 28
	goto j
aI:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ah = eh
	goto aJ
aK:
	ej = m.G0
	bV = 16
	bW = ej - bV
	m.G0 = bW
	ek = m.G0
	bX = *(*int32)(unsafe.Add(a, _consts[58]))
	if bX != 0 {
		aZ = bX
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(ek-bV)+12)) = bY
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(bY+28)))
	if b0 == bZ {
		aZ = bZ
		goto k
	}
	el = *(*int32)(unsafe.Add(a, uint32(b0+12)))
	aZ = el
k:
	em = *(*int32)(unsafe.Add(a, uint32(aZ+312)))
	a0 = base.B2i32(em == 2)
	B = bW
	goto aL
aM:
	if a0 != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = ag
	ai = B + 12
	goto aN
aO:
	C = 0
	ep = m.G1
	if ep == 2 {
		goto aW
	}
	D = ai
	b2 = C
	b3 = C
	b4 = C
	b5 = C
aX:
	ez = m.G1
	if ez == 2 {
		goto aY
	}
	b6 = C
aZ:
	eG = m.G1
	if eG == 0 {
		goto a0
	}
	a2 = b2
	a3 = b3
	P = b4
	a4 = b5
	b9 = C
a1:
	eK = m.G1
	if eK == 0 {
		goto a2
	}
	al = a2
	am = a3
a3:
	eN = m.G1
	if am != 0 {
		goto a4
	}
	cc = 1
a5:
	if cc != 0 {
		goto a6
	}
a7:
	eS = m.G1
	if eS == 0 {
		goto a8
	}
	cg = P
a9:
	Q = cg
c:
	eW = m.G1
	if eW == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	e6 = m.G1
	if e6 == 1 {
		a9 = ai
		ba = N
		bb = aW
		bc = 0
		goto h
	}
	an = ch
	goto aP
aW:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 20
	et = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(O)))
	ev = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(O)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(O)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(O)+8))
	D = eu
	b2 = ev
	b3 = ey
	b4 = ew
	b5 = ex
	goto aX
bb:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(R))) = D
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = a4
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 20
	ch = 0
	goto l
aY:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	b6 = eF
	goto aZ
a0:
	eH = m.G0
	a1 = eH - 16
	m.G0 = a1
	aj = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = aj
	eI = *(*int32)(unsafe.Add(a, uint32(aj)))
	eJ = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	b7 = eI + eJ<<2
	b8 = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	a2 = b8
	a3 = b7
	P = 0
	a4 = a1
	b9 = base.B2i32(uint32(b7) <= uint32(b8))
	goto a1
a2:
	if b9 == 0 {
		goto bc
	}
bd:
	if D == 0 {
		Q = P
		goto c
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = cb
	Q = cb
	goto c
be:
	al = ak
	am = base.B2i32(D == 0)
	goto a3
bc:
	ak = a2
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(eL))))
	if eM&128 == 0 {
		goto be
	}
	ca = ak + 28
	if uint32(ca) < uint32(a3) {
		ak = ca
		goto bf
	}
	goto bd
a4:
	cc = eN
	goto a5
a6:
	eO = m.G1
	cd = 0
	if base.B2i32(eO == cd)|base.B2i32(b6 == cd) != 0 {
		goto bg
	}
	ce = am
bh:
	eR = m.G1
	if eR == 0 {
		goto bi
	}
bj:
	goto a7
bg:
	m.StepsLeft = b - 1
	eP = Fn9045(m, al)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		goto bb
	}
	ce = eP
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(D))) = ce
	goto bj
a8:
	eT = *(*int32)(unsafe.Add(a, uint32(al+8)))
	m.StepsLeft = b - 1
	a5 = Fn5667(m, eT)
	a = m.M
	b = m.StepsLeft
	if a5 == 2 {
		Q = P
		goto c
	}
	cf = a5 + 16
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+1)))
	if eU&32 == 0 {
		Q = cf
		goto c
	}
	eV = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = eV
	goto a9
ba:
	m.G0 = a4 + 16
	ch = Q
	goto l
aQ:
	e8 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ao = e8
	goto aR
aS:
	m.StepsLeft = b - 1
	fa = Fn4000(m, 0, an, ao, N, ag)
	a = m.M
	b = m.StepsLeft
	ci = 1
	fb = m.G1
	if fb == ci {
		a9 = an
		ba = N
		bb = ao
		bc = ci
		goto h
	}
	a6 = fa
	goto aT
aU:
	cj = 2
	a7 = 0
	fd = m.G1
	if fd == cj {
		goto bk
	}
	o = a6
	u = aY
	ap = aX
	a8 = cj
	ck = a7
	cl = a7
bl:
	fo = m.G1
	if fo == 2 {
		goto bm
	}
	v = a7
bn:
	fv = m.G1
	if fv == 0 {
		goto bo
	}
	S = ck
	w = cl
bp:
	fy = m.G1
	cn = 0
	if base.B2i32(fy == cn)|base.B2i32(v == cn) != 0 {
		goto bq
	}
br:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(v == 1) != 0 {
		goto bs
	}
	cp = S
bt:
	fD = m.G1
	if fD != 0 {
		goto bu
	}
	F = base.B2i32(u == 0)
bv:
	fE = m.G1
	if fE == 0 {
		goto bw
	}
	aq = u
bx:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(v == 2) != 0 {
		goto by
	}
	cq = aq
bz:
	cr = cq
bA:
	fI = m.G1
	if fI != 0 {
		goto bB
	}
	T = base.B2i32(ap == 0)
bC:
	fJ = m.G1
	if fJ == 0 {
		goto bD
	}
bE:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(v == 3) != 0 {
		goto bF
	}
m:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(v == 4) != 0 {
		goto bG
	}
bH:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(v == 5) != 0 {
		goto bI
	}
bJ:
	fS = m.G1
	if fS == 0 {
		goto bK
	}
n:
	f2 = m.G1
	if f2 == 1 {
		a9 = an
		ba = a6
		bb = ao
		bc = 2
		goto h
	}
	goto i
bk:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 24
	fh = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(E)))
	fj = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(E)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(E)+20))
	fn = *(*int32)(unsafe.Add(a, uint32(E)+4))
	o = fi
	u = fn
	ap = fj
	a8 = fk
	ck = fl
	cl = fm
	goto bl
b:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = I
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(J))) = o
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = w
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 24
	goto n
bm:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	v = fu
	goto bn
bo:
	fw = m.G0
	cm = fw - 32
	m.G0 = cm
	fx = *(*int32)(unsafe.Add(a, uint32(o+12)))
	S = fx - 1
	w = cm
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn7561(m, o, S)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		G = u
		H = S
		I = 0
		goto b
	}
	goto br
bs:
	m.StepsLeft = b - 1
	fB = Fn7565(m, o, 16898532, 14)
	a = m.M
	b = m.StepsLeft
	co = 1
	fC = m.G1
	if fC == co {
		G = u
		H = S
		I = co
		goto b
	}
	cp = fB
	goto bt
bu:
	F = cp
	goto bv
bw:
	if F != 0 {
		cr = u
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	aq = w + 16
	goto bx
by:
	m.StepsLeft = b - 1
	fG = Fn7437(m, o, 16812428, aq)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		G = aq
		H = F
		I = 2
		goto b
	}
	cq = fG
	goto bz
bB:
	T = cr
	goto bC
bD:
	if T != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	goto bE
bF:
	m.StepsLeft = b - 1
	fL = Fn7437(m, o, 16903283, w)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		G = T
		H = F
		I = 3
		goto b
	}
	goto m
bG:
	cs = 1
	m.StepsLeft = b - 1
	fO = Fn7565(m, o, 17013873, cs)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == cs {
		G = T
		H = F
		I = 4
		goto b
	}
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn4002(m, o, a8)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		G = T
		H = F
		I = 5
		goto b
	}
	goto bJ
bK:
	m.G0 = w + 32
	goto n
aV:
	m.G0 = B + 16
	goto j
H:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+8))
	y = ct
	ar = base.B2i32(ct == 0)
	goto I
J:
	if ar != 0 {
		bd = ar
		goto o
	}
	cu = y & 3
	if cu != 0 {
		bd = cu
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, uint32(y)))
	cw = base.B2i32(cv&31 == 5)
	if cv&31 == 5 {
		p = y
		cy = cw
		goto P
	}
	bd = cw
o:
	be = bd
	goto K
L:
	m.StepsLeft = b - 1
	gh = Fn6094(m, y, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cx = 1
	gi = m.G1
	if gi == cx {
		g = n
		h = y
		i = be
		j = ae
		k = cx
		goto a
	}
	bf = gh
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bf
	goto O
Q:
	gl = *(*int32)(unsafe.Add(a, uint32(n)))
	cz = 127
	cA = int32(uint32(gl)>>22) & cz
	as = base.B2i32(cA != cz)
	at = cA
	goto R
S:
	cB = gm
	goto T
U:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(d == 2) != 0 {
		goto bL
	}
	cC = at
bM:
	r = cC
	goto V
bL:
	m.StepsLeft = b - 1
	gp = Fn3568(m, n)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		g = n
		h = p
		i = as
		j = at
		k = 2
		goto a
	}
	cC = gp
	goto bM
W:
	cD = 0
	if r < cD {
		bg = cD
		goto p
	}
	cE = r & 16777215
	gs = *(*int32)(unsafe.Add(a, _consts[50]))
	if gs <= cE {
		bg = 0
		goto p
	}
	gt = *(*int32)(unsafe.Add(a, uint32(cE<<4)+uint32(_consts[51])))
	bg = gt
p:
	gu = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	au = base.B2i32(2 <= gu)
	goto X
Y:
	if au != 0 {
		aM = n
		bu = p
		bv = au
		bw = r
		goto an
	}
	gw = *(*int32)(unsafe.Add(a, uint32(p)))
	cF = 127
	cG = int32(uint32(gw)>>22) & cF
	av = cG
	f = base.B2i32(cG != cF)
	goto Z
aa:
	cH = gx
	goto ab
ac:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(d == 3) != 0 {
		goto bN
	}
	cI = av
bO:
	aw = cI
	goto ad
bN:
	m.StepsLeft = b - 1
	gz = Fn3568(m, p)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == 1 {
		g = av
		h = p
		i = f
		j = r
		k = 3
		goto a
	}
	cI = gz
	goto bO
ae:
	cJ = 0
	if aw < cJ {
		bh = cJ
		goto q
	}
	cK = aw & 16777215
	gC = *(*int32)(unsafe.Add(a, _consts[50]))
	if gC <= cK {
		bh = 0
		goto q
	}
	gD = *(*int32)(unsafe.Add(a, uint32(cK<<4)+uint32(_consts[51])))
	bh = gD
q:
	cL = *(*int32)(unsafe.Add(a, uint32(bh+12)))
	gE = base.B2i32(2 <= cL)
	if 2 <= cL {
		bD = gE
		aP = p
		bE = f
		bF = r
		goto ar
	}
	ax = e + 12
	goto af
ag:
	ay = 0
	gG = m.G1
	if gG == 2 {
		goto bP
	}
	U = ax
	cM = ay
	cN = ay
bQ:
	gO = m.G1
	if gO == 2 {
		goto bR
	}
	V = ay
bS:
	gV = m.G1
	if gV == 0 {
		goto bT
	}
	z = cM
	cQ = ay
	W = cN
bU:
	gX = m.G1
	if gX == 0 {
		goto bV
	}
bW:
	gZ = m.G1
	cR = 0
	if base.B2i32(gZ == cR)|base.B2i32(V == cR) != 0 {
		goto bX
	}
	bj = z
bY:
	g2 = m.G1
	if g2 == 0 {
		goto bZ
	}
b0:
	az = bj
b1:
	g3 = m.G1
	if g3 != 0 {
		goto b2
	}
	X = W + 12
b3:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(V == 1) != 0 {
		goto b4
	}
	aA = az
b5:
	g7 = m.G1
	if g7 == 0 {
		goto b6
	}
	aB = aA
b7:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(V == 2) != 0 {
		goto b8
	}
b9:
	hb = m.G1
	if hb == 0 {
		goto ca
	}
	bk = aB
cb:
	hc = m.G1
	if hc == 0 {
		goto cc
	}
	bl = bk
cd:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(V == 3) != 0 {
		goto ce
	}
cf:
	hf = m.G1
	if hf == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hp = m.G1
	if hp == 1 {
		g = ax
		h = p
		i = f
		j = r
		k = 4
		goto a
	}
	A = cU
	goto ah
bP:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 12
	gK = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(bi)))
	gM = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	U = gL
	cM = gM
	cN = gN
	goto bQ
d:
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = aE
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 4
	hl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = aC
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = W
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + 12
	cU = 0
	goto r
bR:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	V = gU
	goto bS
bT:
	gW = m.G0
	cO = gW - 16
	m.G0 = cO
	cP = *(*int32)(unsafe.Add(a, uint32(U)))
	z = cP
	cQ = base.B2i32(cP == 0)
	W = cO
	goto bU
bV:
	if cQ != 0 {
		goto s
	}
	if z&3 != 0 {
		goto s
	}
	gY = *(*int32)(unsafe.Add(a, uint32(z)))
	if gY&31 == 5 {
		az = z
		goto b1
	}
s:
	goto bW
bX:
	m.StepsLeft = b - 1
	g0 = Fn6094(m, z, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		aC = U
		aD = z
		aE = 0
		goto d
	}
	bj = g0
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(U))) = bj
	goto b0
b2:
	X = U
	goto b3
b4:
	m.StepsLeft = b - 1
	g5 = Fn7614(m, az, X)
	a = m.M
	b = m.StepsLeft
	cS = 1
	g6 = m.G1
	if g6 == cS {
		aC = X
		aD = az
		aE = cS
		goto d
	}
	aA = g5
	goto b5
b6:
	if aA != 0 {
		bk = aA
		goto cb
	}
	cT = *(*int32)(unsafe.Add(a, _consts[0]))
	g8 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if g8 != 0 {
		bl = cT
		goto cd
	}
	aB = cT
	goto b7
b8:
	m.StepsLeft = b - 1
	Fn3993(m, aB, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		aC = X
		aD = aB
		aE = 2
		goto d
	}
	goto b9
ca:
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	m.G0 = W + 16
	cU = bk
	goto r
ce:
	m.StepsLeft = b - 1
	Fn3993(m, bl, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		aC = X
		aD = bl
		aE = 3
		goto d
	}
	goto cf
cg:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cV = bn + 16
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+1)))
	if hr&32 != 0 {
		goto ch
	}
	q = cV
ci:
	cW = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	ht = base.B2i32(cW < 2)
	if cW < 2 {
		aS = ht
		Z = q
		aa = f
		ab = A
		goto g
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	hu = base.B2i32(cX == 0)
	if cX == 0 {
		aS = hu
		Z = q
		aa = f
		ab = A
		goto g
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	hv = base.B2i32(cY == 0)
	if cY == 0 {
		aS = hv
		Z = q
		aa = f
		ab = A
		goto g
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bo
	s = e - 272
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	m.StepsLeft = b - 1
	cZ = Fn3037(m, A, q, s, 61)
	a = m.M
	b = m.StepsLeft
	if cZ == bo {
		goto cj
	}
	c = cZ
ck:
	if c == 0 {
		ds = s
		dt = c
		du = f
		dv = A
		goto aA
	}
	hB = *(*int32)(unsafe.Add(a, _consts[7]))
	if c&3 == 0 {
		K = c
		goto e
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hC == 0 {
		goto cl
	}
	aF = c + 1
	if aF&3 == 0 {
		K = aF
		goto e
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if hD == 0 {
		Y = aF
		goto f
	}
	aG = c + 2
	if aG&3 == 0 {
		K = aG
		goto e
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if hE == 0 {
		Y = aG
		goto f
	}
	c0 = 3
	aH = c + c0
	if aH&c0 == 0 {
		K = aH
		goto e
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if hF == 0 {
		Y = aH
		goto f
	}
	bp = c + 4
	if bp&3 != 0 {
		Y = bp
		goto f
	}
	K = bp
e:
	c1 = K - 5
	c2 = K - 4
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = 4
	c4 = c1 + c3
	bq = c2 + c3
	c5 = *(*int32)(unsafe.Add(a, uint32(bq)))
	c6 = -2139062144
	if (16843008-c5|c5)&c6 == c6 {
		c1 = c4
		c2 = bq
		goto cm
	}
	c7 = c4
	br = bq
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = 1
	c9 = c7 + c8
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if hG != 0 {
		c7 = c9
		br = br + c8
		goto cn
	}
	Y = c9
f:
	da = Y - c
co:
	hH = *(*int32)(unsafe.Add(a, _consts[59]))
	aI = hH
	aJ = c
	aK = da
	aL = hB
	goto aj
ch:
	hs = *(*int32)(unsafe.Add(a, uint32(cV)))
	q = hs
	goto ci
cj:
	hw = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(hw)
	hx = 12330
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(hx)
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if hy != 42 {
		goto t
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if hz != 48 {
		goto t
	}
	hA = 49
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(hA)
t:
	c = s
	goto ck
cl:
	da = 0
	goto co
ak:
	m.StepsLeft = b - 1
	hJ = Fn7527(m, aL, aJ, aK, aI)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		g = aI
		h = aJ
		i = aK
		j = aL
		k = 5
		goto a
	}
	bs = hJ
	goto al
am:
	bt = e + 4
	hM = *(*int32)(unsafe.Add(a, uint32(bt)))
	if hM == 0 {
		goto u
	}
	db = *(*int32)(unsafe.Add(a, uint32(bt)))
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(bt))) = dc
	if db == dc {
		goto u
	}
	dd = db + 4
	hN = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int64)(unsafe.Add(a, uint32(dd))) = 0
	m.StepsLeft = b - 1
	Fn4615(m, hN)
	a = m.M
	b = m.StepsLeft
u:
	m.G0 = e + 16
	m.StepsLeft = b
	return bs
ao:
	bx = 0
	hP = m.G1
	if hP == 2 {
		goto cp
	}
	aN = aM
	de = bx
	df = bx
cq:
	hX = m.G1
	if hX == 2 {
		goto cr
	}
	bz = bx
cs:
	h4 = m.G1
	if h4 == 0 {
		goto ct
	}
	aO = de
	bA = df
cu:
	h7 = m.G1
	dh = 0
	if base.B2i32(h7 == dh)|base.B2i32(bz == dh) != 0 {
		goto cv
	}
	bB = aN
cw:
	ia = m.G1
	if ia == 0 {
		goto cx
	}
cy:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(bz == 1) != 0 {
		goto cz
	}
cA:
	ie = m.G1
	if ie == 0 {
		goto cB
	}
cC:
	ip = m.G1
	if ip == 1 {
		g = aM
		h = bu
		i = bv
		j = bw
		k = 6
		goto a
	}
	goto ap
cp:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 12
	hT = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = *(*int32)(unsafe.Add(a, uint32(by)))
	hV = *(*int32)(unsafe.Add(a, uint32(by)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(by)+4))
	aN = hU
	de = hW
	df = hV
	goto cq
v:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = dk
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = dj
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(bC)+8)) = bA
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 12
	goto cC
cr:
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 - 4
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	bz = h3
	goto cs
ct:
	h5 = m.G0
	dg = h5 - 16
	m.G0 = dg
	h6 = *(*int32)(unsafe.Add(a, _consts[0]))
	aO = dg
	bA = h6
	goto cu
cv:
	m.StepsLeft = b - 1
	h8 = Fn4285(m, aN)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		dj = aN
		dk = 0
		goto v
	}
	bB = h8
	goto cw
cx:
	ib = *(*int32)(unsafe.Add(a, uint32(bB+4)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ib
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn3993(m, bA, 16816932, aO)
	a = m.M
	b = m.StepsLeft
	di = 1
	id = m.G1
	if id == di {
		dj = bB
		dk = di
		goto v
	}
	goto cA
cB:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	bG = 0
	is = m.G1
	if is == 2 {
		goto cD
	}
	aQ = aP
	dl = bG
	dm = bG
cE:
	iA = m.G1
	if iA == 2 {
		goto cF
	}
	bI = bG
cG:
	iH = m.G1
	if iH == 0 {
		goto cH
	}
	aR = dl
	bJ = dm
cI:
	iK = m.G1
	do = 0
	if base.B2i32(iK == do)|base.B2i32(bI == do) != 0 {
		goto cJ
	}
	bK = aQ
cK:
	iN = m.G1
	if iN == 0 {
		goto cL
	}
cM:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(bI == 1) != 0 {
		goto cN
	}
cO:
	iR = m.G1
	if iR == 0 {
		goto cP
	}
cQ:
	i1 = m.G1
	if i1 == 1 {
		g = bD
		h = aP
		i = bE
		j = bF
		k = 7
		goto a
	}
	goto at
cD:
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv - 12
	iw = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(iw)))
	ix = *(*int32)(unsafe.Add(a, uint32(bH)))
	iy = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	iz = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	aQ = ix
	dl = iz
	dm = iy
	goto cE
w:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = dr
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = dq
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(bL)+8)) = bJ
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 12
	goto cQ
cF:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 4
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	bI = iG
	goto cG
cH:
	iI = m.G0
	dn = iI - 16
	m.G0 = dn
	iJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = dn
	bJ = iJ
	goto cI
cJ:
	m.StepsLeft = b - 1
	iL = Fn4285(m, aQ)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		dq = aQ
		dr = 0
		goto w
	}
	bK = iL
	goto cK
cL:
	iO = *(*int32)(unsafe.Add(a, uint32(bK+4)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = iO
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn3993(m, bJ, 16816932, aR)
	a = m.M
	b = m.StepsLeft
	dp = 1
	iQ = m.G1
	if iQ == dp {
		dq = bK
		dr = dp
		goto w
	}
	goto cO
cP:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	i4 = *(*int32)(unsafe.Add(a, _consts[0]))
	aT = i4
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3993(m, aT, 16962225, 0)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		g = aT
		h = Z
		i = aa
		j = ab
		k = 8
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	i9 = *(*int32)(unsafe.Add(a, _consts[22]))
	bM = e + 4
	ja = *(*int32)(unsafe.Add(a, uint32(bM)))
	if ja == 0 {
		goto x
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bM)))
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(bM))) = dx
	if dw == dx {
		goto x
	}
	dy = dw + 4
	jb = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int64)(unsafe.Add(a, uint32(dy))) = 0
	m.StepsLeft = b - 1
	Fn4615(m, jb)
	a = m.M
	b = m.StepsLeft
x:
	bN = i9
	goto aC
aD:
	jd = m.G1
	if jd == 2 {
		goto cR
	}
	aU = bN
	bO = 16788205
cS:
	jk = m.G1
	if jk == 2 {
		goto cT
	}
	bP = 0
cU:
	jr = m.G1
	dA = 0
	if base.B2i32(jr == dA)|base.B2i32(bP == dA) != 0 {
		goto cV
	}
	bQ = aU
cW:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(bP == 1) != 0 {
		goto cX
	}
cY:
	jw = m.G1
	if jw == 0 {
		goto cZ
	}
c0:
	jG = m.G1
	if jG == 1 {
		g = ds
		h = bN
		i = du
		j = dv
		k = 9
		goto a
	}
	goto aE
cR:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 8
	jh = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(dz)))
	jj = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	aU = ji
	bO = jj
	goto cS
y:
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = dD
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 4
	jC = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dC
	*(*int32)(unsafe.Add(a, uint32(dE)+4)) = bO
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 8
	goto c0
cT:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	bP = jq
	goto cU
cV:
	m.StepsLeft = b - 1
	js = Fn4092(m, aU, bO)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		dC = aU
		dD = 0
		goto y
	}
	bQ = js
	goto cW
cX:
	m.StepsLeft = b - 1
	Fn4122(m, bQ)
	a = m.M
	b = m.StepsLeft
	dB = 1
	jv = m.G1
	if jv == dB {
		dC = bQ
		dD = dB
		goto y
	}
	goto cY
cZ:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8224(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, cU, cV, cW, cX, cY, z, cZ, c0, c1, c2, c3, I, J, aL, bL int32
	var aj, c4, c5, c6, c7, c8, c9, da, f, db, dc, bM, c, dd, bN, K int32
	var de, df, dg, dh, di, L, dj, dk, dl, dm, dn, q, N, O, bO, bP int32
	var do, dp, dq, dr, ds, dt, du, ak, dv, dw, bQ, A, P, dx, dy, bR int32
	var bS, aM, Q, R, dz, al, aN, aO, dA, bT, dB, dC, bU, dD, bV, dE int32
	var am, dF, S, T, U, dG, bW, dH, dI, bX, bY, bZ, dJ, dK, dL, aP int32
	var dM, dN, dO, aQ, aR, aS, aT, dP, dQ, dR, dS, dT, dU, V, dV, dW int32
	var dX, b0, dY, an, dZ, aU, d0, d1, d2, d3, d4, W, d5, d6, d7, d8 int32
	var d9, aV, aW, ao, b1, b2, ea, eb, ec, ed, ee, ef, eg, b3, eh, ei int32
	var aX, b4, ej, ek, el, aY, aZ, em, b5, en, eo, b6, ep, eq, er, es int32
	var et, eu, ev, X, ew, ex, ey, b7, b8, ez, d, eA, ap, b9, eB, eC int32
	var aq, ca, eD, eE, eF, eG, cb, e, ar, Y, eH, eI, eJ, a0, eK, as int32
	var eL, cc, o, a1, eM, eN, eO, cd, eP, t, ce, cf, g, at, eQ, cg int32
	var ch, ci, a2, eR, a3, eS, eT, eU, eV, eW, a4, eX, eY, eZ, au, B int32
	var cj, e0, e1, e2, e3, e4, e5, e6, ck, e7, e8, cl, C, e9, cm, fa int32
	var fb, u, fc, cn, co, fd, fe, a5, cp, av, a6, Z, a7, cq, cr, ff int32
	var a8, fg, cs, a9, fh, fi, fj, fk, fl, fm, ba, fn, fo, fp, ct, fq int32
	var aw, fr, fs, ax, ft, aa, fu, fv, fw, fx, fy, r, fz, fA, fB, fC int32
	var fD, fE, fF, fG, fH, ab, bb, bc, bd, be, bf, cu, bg, bh, fI, fJ int32
	var fK, fL, fM, fN, fO, bi, fP, fQ, bj, v, fR, cv, fS, fT, bk, fU int32
	var cw, cx, w, cy, bl, bm, bn, fV, fW, bo, bp, bq, ay, br, bs, fX int32
	var fY, cz, fZ, cA, f0, cB, cC, cD, cE, f1, f2, f3, f4, f5, f6, s int32
	var f7, f8, f9, cF, ga, D, gb, cG, gc, cH, bt, cI, ac, gd, E, F int32
	var ge, az, aA, gf, gg, gh, cJ, x, aB, gi, gj, bu, bv, gk, gl, aC int32
	var gm, cK, ad, aD, gn, bw, bx, gp, gq, by, gr, cL, ae, aE, gs, bz int32
	var bA, gt, gu, bB, gv, cM, af, aF, gw, bC, bD, gx, gy, bE, gz, cN int32
	var ag, aG, gA, gB, gC, gD, cO, gE, gF, cP, cQ, gG, gH, bF, gI, gJ int32
	var gK, h, i, j, k, l, gL, gM, gN, gO, gP, gQ, G, gR, gS, gT int32
	var gU, aH, bG, p, aI, aJ, cR, aK, cS, bH, ah, y, gV, gW, bI, bJ int64
	var gX, bK, gY, H, cT, n int64
	ai = 0
	cU = m.G1
	if cU == 2 {
		goto u
	}
	I = l0
	J = l1
	aL = ai
	bL = ai
	aj = ai
	aH = 0
v:
	c4 = m.G1
	if c4 == 2 {
		goto w
	}
	f = ai
x:
	db = m.G1
	if db == 0 {
		goto y
	}
	c = bL
z:
	dd = m.G1
	bN = 0
	if base.B2i32(dd == bN)|base.B2i32(f == bN) != 0 {
		goto A
	}
	an = aL
B:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(f == 1) != 0 {
		goto C
	}
	d = aj
D:
	eA = m.G1
	if eA == 0 {
		goto E
	}
	e = I
	ar = J
	Y = an
	p = aH
F:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(f == 2) != 0 {
		goto G
	}
	a0 = ar
H:
	eK = m.G1
	if eK != 0 {
		goto I
	}
	as = base.B2i32(a0 == 0)
J:
	eL = m.G1
	if eL == 0 {
		goto K
	}
	o = as
	a1 = Y
L:
	eM = m.G1
	if eM == 0 {
		goto M
	}
	g = o
	at = a1
N:
	eQ = m.G1
	if eQ == 0 {
		goto O
	}
	a2 = at
P:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(f == 3) != 0 {
		goto Q
	}
	aw = a2
R:
	fr = m.G1
	if fr == 0 {
		goto S
	}
	ax = aw
	aI = p
T:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
	D = ax
V:
	gb = m.G1
	if gb == 0 {
		goto W
	}
	ac = D
	ah = aI
c:
	gd = m.G1
	if gd == 0 {
		goto X
	}
Y:
	E = g
	F = ac
	y = ah
b:
	ge = m.G1
	if ge == 0 {
		goto Z
	}
	az = E
	aA = F
aa:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
ac:
	gh = m.G1
	if gh == 0 {
		goto ad
	}
	x = az
	aB = aA
	bJ = y
ae:
	gi = m.G1
	if gi == 0 {
		goto af
	}
	bv = aB
ag:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(f == 6) != 0 {
		goto ah
	}
ai:
	aC = bv
d:
	gm = m.G1
	if gm == 0 {
		goto aj
	}
	ad = x
	aD = aC
	H = bJ
ak:
	gn = m.G1
	if gn == 0 {
		goto al
	}
	bx = aD
am:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(f == 7) != 0 {
		goto an
	}
ao:
	by = bx
j:
	gr = m.G1
	if gr == 0 {
		goto ap
	}
	ae = ad
	aE = by
aq:
	gs = m.G1
	if gs == 0 {
		goto ar
	}
	bA = aE
as:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(f == 8) != 0 {
		goto at
	}
au:
	bB = bA
k:
	gv = m.G1
	if gv == 0 {
		goto av
	}
	af = ae
	aF = bB
aw:
	gw = m.G1
	if gw == 0 {
		goto ax
	}
	bD = aF
ay:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(f == 9) != 0 {
		goto az
	}
aA:
	bE = bD
l:
	gz = m.G1
	if gz == 0 {
		goto aB
	}
	ag = af
	aG = bE
aC:
	gA = m.G1
	if gA == 0 {
		goto aD
	}
aE:
	gB = m.G1
	if base.B2i32(gB == 0)|base.B2i32(f == 10) != 0 {
		goto aF
	}
e:
	gD = m.G1
	if gD == 0 {
		goto aG
	}
	cP = ag
	cQ = aG
	cT = H
aH:
	gG = m.G1
	if gG == 0 {
		goto aI
	}
	bF = e
aJ:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(f == 11) != 0 {
		goto aK
	}
aL:
	gK = m.G1
	if gK == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 28
	cY = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)))
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	gU = *(*int64)(unsafe.Add(a, uint32(z)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	I = cZ
	J = c3
	aL = c0
	bL = c1
	aj = c2
	aH = gU
	goto v
a:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = l
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = k
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 28
	m.StepsLeft = b
	return 0
w:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	f = da
	goto x
y:
	dc = m.G0
	bM = dc - 80
	m.G0 = bM
	c = bM
	goto z
A:
	K = 0
	de = m.G1
	if de == 2 {
		goto aN
	}
	q = J
	N = K
	O = K
	bO = K
	bP = K
aO:
	do = m.G1
	if do == 2 {
		goto aP
	}
	ak = K
aQ:
	dv = m.G1
	if dv == 0 {
		goto aR
	}
	A = bO
	P = bP
aS:
	dx = m.G1
	if dx == 0 {
		goto aT
	}
	aM = N
	Q = O
	R = A
aU:
	dz = m.G1
	if dz == 0 {
		goto aV
	}
	aO = aM
aW:
	dA = m.G1
	bT = 0
	if base.B2i32(dA == bT)|base.B2i32(ak == bT) != 0 {
		goto aX
	}
aY:
	dC = m.G1
	if dC == 0 {
		goto aZ
	}
	bU = aO
a0:
	dD = m.G1
	if dD == 0 {
		goto a1
	}
	S = bU
	T = Q
	U = R
f:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(ak == 1) != 0 {
		goto a2
	}
a3:
	dI = m.G1
	if dI == 0 {
		goto a4
	}
	bX = S
	bY = T
	bZ = U
a5:
	dJ = m.G1
	if dJ == 0 {
		goto a6
	}
	aP = bX
a7:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(ak == 2) != 0 {
		goto a8
	}
a9:
	dO = m.G1
	if dO == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	dY = m.G1
	if dY == 1 {
		h = I
		i = J
		j = aL
		k = aj
		n = aH
		l = 0
		goto a
	}
	an = b0
	goto B
aN:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 20
	di = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(L)))
	dk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(L)+16))
	q = dj
	N = dk
	O = dn
	bO = dl
	bP = dm
	goto aO
g:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = aT
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(V))) = q
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = aR
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 20
	b0 = 0
	goto m
aP:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	ak = du
	goto aQ
aR:
	dw = m.G0
	bQ = dw - 16
	m.G0 = bQ
	A = base.B2i32(q == 0)
	P = bQ
	goto aS
aT:
	if A != 0 {
		S = N
		T = O
		U = A
		goto f
	}
	if q&3 != 0 {
		S = N
		T = O
		U = A
		goto f
	}
	dy = *(*int32)(unsafe.Add(a, uint32(q)))
	if dy&31 != 12 {
		S = N
		T = O
		U = A
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(q+16)))
	bS = bR & -2
	aM = bS
	Q = bR
	R = bS
	goto aU
aV:
	al = aM
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 18085776 {
		bU = al
		goto a0
	}
	aN = *(*int32)(unsafe.Add(a, uint32(al+52)))
	if aN != 0 {
		al = aN
		goto bb
	}
	aO = aN
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn4019(m, R, 18085776)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		aQ = aO
		aR = Q
		aS = R
		aT = 0
		goto g
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	bV = q + 20
	if Q&1 == 0 {
		goto bc
	}
	am = bV
bd:
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(am+28))))
	if dF&14336 == 6144 {
		bX = am
		bY = Q
		bZ = R
		goto a5
	}
	m.G0 = P + 16
	b0 = am
	goto m
bc:
	dE = *(*int32)(unsafe.Add(a, uint32(bV)))
	am = dE
	goto bd
a2:
	m.StepsLeft = b - 1
	Fn4020(m, q, 16877298)
	a = m.M
	b = m.StepsLeft
	bW = 1
	dH = m.G1
	if dH == bW {
		aQ = S
		aR = T
		aS = U
		aT = bW
		goto g
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	dK = *(*int32)(unsafe.Add(a, _consts[53]))
	m.StepsLeft = b - 1
	dL = Fn6057(m, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P))) = dL
	aP = dK
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn3993(m, aP, 16996176, P)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		aQ = aP
		aR = bY
		aS = bZ
		aT = 2
		goto g
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aU = 0
	d0 = m.G1
	if d0 == 2 {
		goto be
	}
	aV = I
	aW = 32
	ao = 18085776
	b1 = aU
	b2 = aU
bf:
	ea = m.G1
	if ea == 2 {
		goto bg
	}
	b3 = aU
bh:
	eh = m.G1
	if eh == 0 {
		goto bi
	}
	aY = b1
	aZ = b2
bj:
	em = m.G1
	b5 = 0
	if base.B2i32(em == b5)|base.B2i32(b3 == b5) != 0 {
		goto bk
	}
	b6 = ao
bl:
	ep = m.G1
	if ep == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b8 = 1
	ez = m.G1
	if ez == b8 {
		h = I
		i = J
		j = an
		k = aj
		n = aH
		l = b8
		goto a
	}
	d = b7
	goto D
be:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 20
	d4 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(W)))
	d6 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	aV = d5
	aW = d6
	ao = d7
	b1 = d9
	b2 = d8
	goto bf
bn:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aV
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = aY
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 20
	b7 = 0
	goto n
bg:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	b3 = eg
	goto bh
bi:
	ei = m.G0
	aX = ei - 16
	m.G0 = aX
	b4 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = b4
	ej = *(*int32)(unsafe.Add(a, uint32(b4+28)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej+12)))
	el = *(*int32)(unsafe.Add(a, uint32(ek+328)))
	aY = el
	aZ = aX
	goto bj
bk:
	m.StepsLeft = b - 1
	en = Fn4474(m, aY, aV, aW, ao)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		goto bn
	}
	b6 = en
	goto bl
bm:
	m.G0 = aZ + 16
	b7 = b6
	goto n
E:
	ap = d + 20
	b9 = d + 16
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if eB&1 == 0 {
		goto bo
	}
	aq = ap
bp:
	*(*int64)(unsafe.Add(a, uint32(aq))) = 1
	*(*int32)(unsafe.Add(a, uint32(aq+20))) = 2
	ca = aq + 28
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	eE = eD&34815 | 6144
	*(*uint16)(unsafe.Add(a, uint32(ca))) = uint16(eE)
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if eF&1 == 0 {
		goto bq
	}
	cb = ap
br:
	bG = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bG
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bG
	e = cb
	ar = c + 16
	Y = c + 48
	p = bG
	goto F
bo:
	eC = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = eC
	goto bp
bq:
	eG = *(*int32)(unsafe.Add(a, uint32(ap)))
	cb = eG
	goto br
G:
	m.StepsLeft = b - 1
	eI = Fn8222(m, ar, Y)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		h = e
		i = ar
		j = Y
		k = d
		n = p
		l = 2
		goto a
	}
	a0 = eI
	goto H
I:
	as = a0
	goto J
K:
	if as != 0 {
		cP = as
		cQ = Y
		cT = p
		goto aH
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	o = cc
	a1 = base.B2i32(cc == 0)
	goto L
M:
	if a1 != 0 {
		t = o
		goto h
	}
	if o&3 != 0 {
		t = o
		goto h
	}
	eN = *(*int32)(unsafe.Add(a, uint32(o)))
	if eN&31 != 15 {
		t = o
		goto h
	}
	eO = *(*int32)(unsafe.Add(a, uint32(o+16)))
	cd = base.B2i32(eO == 3)
	if cd == 0 {
		goto bs
	}
	eP = *(*int32)(unsafe.Add(a, uint32(o+12)))
	t = eP
h:
	ce = 0
	cf = base.B2i32(t&1 == ce)
	if cf == ce {
		goto bt
	}
	g = t
	at = base.B2i32(t == 0)
	goto N
bs:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(o)
	E = o
	F = cd
	y = p
	goto b
bt:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_s(t)
	E = t
	F = cf
	y = p
	goto b
O:
	if at != 0 {
		ac = at
		ah = p
		goto c
	}
	cg = g & 2
	if cg != 0 {
		ac = cg
		ah = p
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(g)))
	ci = base.B2i32(ch&31 != 10)
	if ch&31 != 10 {
		ac = ci
		ah = p
		goto c
	}
	a2 = ci
	goto P
Q:
	a3 = 0
	eS = m.G1
	if eS == 2 {
		goto bu
	}
	au = g
	B = a3
	cj = a3
bv:
	e0 = m.G1
	if e0 == 2 {
		goto bw
	}
	ck = a3
bx:
	e7 = m.G1
	if e7 == 0 {
		goto by
	}
	C = cj
bz:
	e9 = m.G1
	cm = 0
	if base.B2i32(e9 == cm)|base.B2i32(ck == cm) != 0 {
		goto bA
	}
	u = au
bB:
	fc = m.G1
	if fc == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fq = m.G1
	if fq == 1 {
		h = e
		i = g
		j = a2
		k = d
		n = p
		l = 3
		goto a
	}
	aw = ct
	goto R
bu:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 12
	eW = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(a4)))
	eY = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	au = eX
	B = eZ
	cj = eY
	goto bv
bD:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = 0
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = au
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = C
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 12
	ct = 0
	goto o
bw:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	ck = e6
	goto bx
by:
	e8 = m.G0
	cl = e8 - 16
	m.G0 = cl
	C = cl
	goto bz
bA:
	m.StepsLeft = b - 1
	fa = Fn6098(m, au)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		goto bD
	}
	u = fa
	goto bB
bC:
	if u&1 != 0 {
		goto bE
	}
	co = *(*int32)(unsafe.Add(a, uint32(u)))
	if co&16384 == 0 {
		goto bF
	}
	a5 = u + 12
	cp = int32(uint32(co)>>15) & 511
bG:
	av = a5
	a6 = cp<<2 + a5
bH:
	Z = a6
	a7 = av - a6
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(Z) <= uint32(av) {
		goto bJ
	}
	cq = 4
	cr = Z - cq
	ff = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ff == 0 {
		Z = cr
		a7 = a7 + cq
		goto bI
	}
bJ:
	if Z == av {
		goto bK
	}
	fg = *(*int32)(unsafe.Add(a, uint32(Z-4)))
	cs = base.I32_clz(fg)
	if B != 0 {
		goto bL
	}
bM:
	a9 = 0 - (a7 + int32(uint32(cs)>>3))
p:
	m.G0 = C + 16
	ct = a9
	goto o
bE:
	cn = u >> 31
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = u>>1 ^ cn - cn
	av = C + 12
	a6 = C + 16
	goto bH
bF:
	fd = *(*int32)(unsafe.Add(a, uint32(u+16)))
	fe = *(*int32)(unsafe.Add(a, uint32(u+12)))
	a5 = fd
	cp = fe
	goto bG
bK:
	a8 = 0
	if B == a8 {
		a9 = a8
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = 0
	a9 = a8
	goto p
bL:
	*(*int32)(unsafe.Add(a, uint32(B))) = cs & 7
	goto bM
S:
	fs = base.B2i32(8 < uint32(aw))
	if 8 < uint32(aw) {
		ac = fs
		ah = p
		goto c
	}
	ax = c + 72
	aI = 1
	goto T
U:
	aa = 0
	fu = m.G1
	if fu == 2 {
		goto bN
	}
	ab = g
	bb = ax
	bc = 1
	bd = 8
	be = aa
	bf = 64
	cu = aa
	bg = aa
	bh = aa
bO:
	fI = m.G1
	if fI == 2 {
		goto bP
	}
	bi = aa
bQ:
	fP = m.G1
	if fP == 0 {
		goto bR
	}
	v = cu
bS:
	fR = m.G1
	cv = 0
	if base.B2i32(fR == cv)|base.B2i32(bi == cv) != 0 {
		goto bT
	}
	bk = ab
bU:
	fU = m.G1
	if fU == 0 {
		goto bV
	}
	ay = bk
	br = bg
	bs = bh
bW:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(bi == 1) != 0 {
		goto bX
	}
	cA = ay
bY:
	f0 = m.G1
	if f0 == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	ga = m.G1
	if ga == 1 {
		h = e
		i = g
		j = ax
		k = d
		n = aI
		l = 4
		goto a
	}
	D = cF
	goto V
bN:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 36
	fy = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(r)))
	fA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	fC = *(*int32)(unsafe.Add(a, uint32(r)+16))
	fD = *(*int32)(unsafe.Add(a, uint32(r)+20))
	fE = *(*int32)(unsafe.Add(a, uint32(r)+24))
	fF = *(*int32)(unsafe.Add(a, uint32(r)+28))
	fG = *(*int32)(unsafe.Add(a, uint32(r)+32))
	fH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ab = fz
	bb = fH
	bc = fA
	bd = fB
	be = fC
	bf = fD
	cu = fE
	bg = fF
	bh = fG
	goto bO
r:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = cE
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(s))) = cB
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = cC
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = cD
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 36
	cF = 0
	goto q
bP:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	bi = fO
	goto bQ
bR:
	fQ = m.G0
	bj = fQ - 16
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = ab
	v = bj
	goto bS
bT:
	m.StepsLeft = b - 1
	fS = Fn6098(m, ab)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		cB = ab
		cC = bg
		cD = bh
		cE = 0
		goto r
	}
	bk = fS
	goto bU
bV:
	cw = v + 12
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(cw))) = bk
	cx = 1
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if w&cx != 0 {
		goto b0
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if bm&8192 != 0 {
		goto b1
	}
	bn = -1
b2:
	if bm&16384 == 0 {
		goto b3
	}
	bo = int32(uint32(bm)>>15) & 511
	bp = bn
	bq = w + 12
s:
	ay = bq
	br = bo
	bs = bp
	goto bW
b0:
	cy = 1
	bl = w >> 31
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = w>>(uint(cy)%32) ^ bl - bl
	bo = cx
	bp = bl | cy
	bq = v + 8
	goto s
b1:
	bn = 1
	goto b2
b3:
	fV = *(*int32)(unsafe.Add(a, uint32(w+12)))
	fW = *(*int32)(unsafe.Add(a, uint32(w+16)))
	bo = fV
	bp = bn
	bq = fW
	goto s
bX:
	m.StepsLeft = b - 1
	fY = Fn3272(m, bs, ay, br, bb, bc, bd, be, bf)
	a = m.M
	b = m.StepsLeft
	cz = 1
	fZ = m.G1
	if fZ == cz {
		cB = ay
		cC = br
		cD = bs
		cE = cz
		goto r
	}
	cA = fY
	goto bY
bZ:
	m.G0 = v + 16
	cF = cA
	goto q
W:
	switch D + 1 {
	case 0:
		goto b4
	case 1:
		cI = D
		bH = aI
		goto t
	default:
	}
	gc = base.B2i32(D != 1)
	if D != 1 {
		bt = gc
		goto i
	}
	aK = *(*int64)(unsafe.Add(a, uint32(c)+72))
	cH = base.B2i32(4611686018427387903 < uint64(aK))
	if 4611686018427387903 < uint64(aK) {
		bt = cH
		goto i
	}
	cS = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aK<<(uint(cS)%64) | cS
	E = g
	F = cH
	y = aK
	goto b
t:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bH
	E = g
	F = cI
	y = bH
	goto b
i:
	cI = bt
	bH = base.I64_extend_i32_u(g)
	goto t
b4:
	aJ = *(*int64)(unsafe.Add(a, uint32(c)+72))
	cG = base.B2i32(4611686018427387904 < uint64(aJ))
	if 4611686018427387904 < uint64(aJ) {
		bt = cG
		goto i
	}
	cR = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cR - aJ<<(uint(cR)%64)
	E = g
	F = cG
	y = aJ
	goto b
X:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(g)
	goto Y
Z:
	gV = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gV
	gW = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c))) = gW
	az = c + 32
	aA = c + 8
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn8234(m, az, aA, c)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		h = e
		i = az
		j = aA
		k = d
		n = y
		l = 5
		goto a
	}
	goto ac
ad:
	bI = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e))) = bI
	cJ = base.I32_wrap_i64(bI)
	x = cJ
	aB = cJ & 1
	bJ = bI
	goto ae
af:
	if aB != 0 {
		aC = aB
		goto d
	}
	gj = base.B2i32(x == 0)
	if x == 0 {
		aC = gj
		goto d
	}
	bu = x & 2
	if bu != 0 {
		aC = bu
		goto d
	}
	bv = bu
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4467(m, d, x)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		h = e
		i = x
		j = bv
		k = d
		n = bJ
		l = 6
		goto a
	}
	goto ai
aj:
	gX = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(e+24))) = gX
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 1
	bK = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = bK
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 2
	gY = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = gY
	cK = base.I32_wrap_i64(bK)
	ad = cK
	aD = base.B2i32(cK == 0)
	H = bK
	goto ak
al:
	if aD != 0 {
		by = aD
		goto j
	}
	bw = ad & 3
	if bw != 0 {
		by = bw
		goto j
	}
	bx = bw
	goto am
an:
	m.StepsLeft = b - 1
	Fn4467(m, d, ad)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		h = e
		i = ad
		j = bx
		k = d
		n = H
		l = 7
		goto a
	}
	goto ao
ap:
	cL = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ae = cL
	aE = base.B2i32(cL == 0)
	goto aq
ar:
	if aE != 0 {
		bB = aE
		goto k
	}
	bz = ae & 3
	if bz != 0 {
		bB = bz
		goto k
	}
	bA = bz
	goto as
at:
	m.StepsLeft = b - 1
	Fn4467(m, d, ae)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		h = e
		i = ae
		j = bA
		k = d
		n = H
		l = 8
		goto a
	}
	goto au
av:
	cM = *(*int32)(unsafe.Add(a, uint32(e+16)))
	af = cM
	aF = base.B2i32(cM == 0)
	goto aw
ax:
	if aF != 0 {
		bE = aF
		goto l
	}
	bC = af & 3
	if bC != 0 {
		bE = bC
		goto l
	}
	bD = bC
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4467(m, d, af)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == 1 {
		h = e
		i = af
		j = bD
		k = d
		n = H
		l = 9
		goto a
	}
	goto aA
aB:
	cN = *(*int32)(unsafe.Add(a, uint32(e+20)))
	ag = cN
	aG = base.B2i32(cN == 0)
	goto aC
aD:
	if aG != 0 {
		goto e
	}
	if ag&3 != 0 {
		goto e
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4467(m, d, ag)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		h = e
		i = ag
		j = aG
		k = d
		n = H
		l = 10
		goto a
	}
	goto e
aG:
	cO = e + 28
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	gF = gE&34815 | 18432
	*(*uint16)(unsafe.Add(a, uint32(cO))) = uint16(gF)
	m.G0 = c + 80
	m.StepsLeft = b
	return d
aI:
	gH = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = gH
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3993(m, bF, 16824383, 0)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		h = bF
		i = cP
		j = cQ
		k = d
		n = cT
		l = 11
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, b2, b3, b4, b5, b6, g, b7, b8, b9, ca, cb, cc, cd, ce, d int32
	var h, o, al, a0, F, G, H, cf, cg, ch, ci, cj, ck, cl, z, cm int32
	var cn, co, am, an, a1, a2, cp, cq, cr, cs, ao, a3, a4, ct, cu, a5 int32
	var cv, A, cw, cx, a6, ap, cy, cz, cA, cB, cC, a7, cD, cE, a8, a9 int32
	var cF, cG, cH, cI, cJ, cK, cL, ba, cM, cN, bb, cO, I, J, cP, cQ int32
	var bc, K, cR, bd, cS, cT, be, aq, cU, cV, cW, cX, cY, cZ, c0, bf int32
	var c1, c2, c3, bg, c4, i, c5, c6, bh, ar, as, at, c7, c8, bi, c9 int32
	var bj, au, L, da, bk, av, t, c, db, dc, bl, dd, aw, de, bm, p int32
	var bn, df, bo, bp, ax, dg, bq, br, q, j, N, O, P, dh, ay, az int32
	var di, dj, aA, dk, dl, bs, Q, bt, dm, R, bu, bv, aB, dn, bw, S int32
	var T, aC, aD, bx, do, dp, dq, dr, ds, dt, u, du, dv, dw, dx, dy int32
	var dz, by, r, U, aE, aF, aG, dA, dB, dC, dD, dE, dF, dG, V, dH int32
	var dI, W, dJ, dK, bz, aH, dL, dM, dN, dO, dP, bA, dQ, dR, bB, bC int32
	var dS, dT, dU, dV, dW, dX, dY, bD, dZ, d0, bE, d1, X, Y, d2, d3 int32
	var bF, Z, d4, bG, d5, d6, bH, aI, d7, d8, d9, ea, eb, ec, ed, bI int32
	var ee, ef, eg, bJ, eh, k, ei, ej, bK, aJ, aK, aL, ek, el, bL, em int32
	var bM, aa, B, en, eo, ep, bN, bO, eq, ab, er, es, et, eu, ev, v int32
	var ew, ex, ey, ez, eA, eB, aM, l, aN, ac, aO, bP, eC, eD, eE, eF int32
	var eG, eH, eI, aP, eJ, bQ, ad, aQ, eK, bR, eL, aR, bS, eM, aS, aT int32
	var eN, bT, eO, eP, C, e, eQ, w, eR, eS, eT, bU, s, aU, aV, eU int32
	var bV, eV, D, eW, aW, eX, bW, bX, bY, bZ, eY, eZ, e0, e1, e2, e3 int32
	var x, e4, e5, e6, e7, aX, aY, aZ, e8, e9, fa, fb, fc, fd, y, fe int32
	var ff, fg, fh, fi, b0, E, fj, ae, af, ag, ah, ai, aj, ak, fk, fl int32
	var fm, fn, fo, fp, n, fq, fr, fs int32
	var b1, ft int64
	f = 0
	b2 = m.G1
	if b2 == 2 {
		goto y
	}
	d = l0
	h = l1
	o = l2
	al = f
	a0 = f
	F = f
	G = f
	H = f
z:
	cf = m.G1
	if cf == 2 {
		goto A
	}
	z = f
B:
	cm = m.G1
	if cm == 0 {
		goto C
	}
	A = a0
D:
	cw = m.G1
	if cw|A == 0 {
		au = A
		L = d + 16
		goto l
	}
	cx = m.G1
	a6 = 0
	if base.B2i32(cx == a6)|base.B2i32(z == a6) != 0 {
		goto E
	}
	i = al
F:
	c5 = m.G1
	if c5 == 0 {
		goto G
	}
	at = A
H:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(z == 1) != 0 {
		goto I
	}
	bj = i
J:
	au = at
	L = bj
l:
	da = m.G1
	if da == 0 {
		goto K
	}
	av = L
	t = au
	c = F
L:
	db = m.G1
	if db == 0 {
		goto M
	}
	q = o
	j = av
	N = t
	O = G
	P = H
N:
	dh = m.G1
	if dh == 0 {
		goto O
	}
	az = N
P:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(z == 2) != 0 {
		goto Q
	}
R:
	aA = az
m:
	dk = m.G1
	if dk == 0 {
		goto S
	}
	aC = q
	aD = aA
	bx = c
T:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(z == 3) != 0 {
		goto U
	}
V:
	fi = m.G1
	if fi != 0 {
		goto W
	}
	b0 = h
X:
	E = b0
a:
	fj = m.G1
	if fj == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 32
	b6 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = b7
	h = ce
	o = b8
	al = ca
	a0 = b9
	F = cb
	G = cc
	H = cd
	goto z
b:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = ak
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ai
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = aj
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 32
	m.StepsLeft = b
	return 0
A:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	z = cl
	goto B
C:
	b1 = *(*int64)(unsafe.Add(a, uint32(d+80)))
	if b1 == 0 {
		goto Z
	}
	cs = m.G0
	ao = cs - 16
	m.G0 = ao
	a3 = *(*int32)(unsafe.Add(a, _consts[58]))
	if a3 != 0 {
		goto aa
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = a4
	ct = *(*int32)(unsafe.Add(a, uint32(a4+28)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+12)))
	a5 = cu
ab:
	ft = *(*int64)(unsafe.Add(a, uint32(a5+8)))
	m.G0 = ao + 16
	if b1 != ft {
		m.StepsLeft = b
		return 10
	}
n:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	A = base.B2i32(cv&64 == 0)
	goto D
Z:
	cn = *(*int32)(unsafe.Add(a, _consts[58]))
	if cn != 0 {
		goto n
	}
	co = m.G0
	am = 16
	an = co - am
	m.G0 = an
	a1 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	cp = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	cq = *(*int32)(unsafe.Add(a, uint32(a2+am)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+32)))
	m.G0 = an + am
	if cr == cp {
		goto n
	}
	m.StepsLeft = b
	return 10
aa:
	a5 = a3
	goto ab
E:
	ap = 0
	cy = m.G1
	if cy == 2 {
		goto ac
	}
	a8 = ap
	a9 = ap
ad:
	cF = m.G1
	if cF == 2 {
		goto ae
	}
	ba = ap
af:
	cM = m.G1
	if cM == 0 {
		goto ag
	}
	I = a8
	J = a9
ah:
	cP = m.G1
	if cP == 0 {
		goto ai
	}
	K = I
aj:
	cR = m.G1
	bd = 0
	if base.B2i32(cR == bd)|base.B2i32(ba == bd) != 0 {
		goto ak
	}
	be = K
al:
	aq = be
o:
	cU = m.G1
	if cU == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c4 = m.G1
	if c4 == 1 {
		ae = o
		af = al
		ag = A
		ah = F
		ai = G
		aj = H
		ak = 0
		goto b
	}
	i = bg
	goto F
ac:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 8
	cC = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(a7)))
	cE = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = cD
	a9 = cE
	goto ad
an:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = K
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = J
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 8
	bg = 0
	goto p
ae:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	ba = cL
	goto af
ag:
	cN = m.G0
	bb = cN - 16
	m.G0 = bb
	cO = *(*int32)(unsafe.Add(a, _consts[75]))
	I = cO
	J = bb
	goto ah
ai:
	if I == 0 {
		goto ao
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[76]))
	if cQ == 0 {
		aq = I
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bc
	K = bc
	goto aj
ao:
	aq = 18709248
	goto o
ak:
	m.StepsLeft = b - 1
	cS = Fn8865(m, K)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto an
	}
	be = cS
	goto al
am:
	m.G0 = J + 16
	bg = aq
	goto p
G:
	c6 = base.B2i32(i == 0)
	if i == 0 {
		as = c6
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(i+72))))
	if bh != 0 {
		as = bh
		goto e
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(i+73))))
	if ar != 0 {
		as = ar
		goto e
	}
	au = ar
	L = d + 16
	goto l
e:
	at = as
	goto H
I:
	m.StepsLeft = b - 1
	c8 = Fn3392(m, d, i)
	a = m.M
	b = m.StepsLeft
	bi = 1
	c9 = m.G1
	if c9 == bi {
		ae = o
		af = i
		ag = at
		ah = F
		ai = G
		aj = H
		ak = bi
		goto b
	}
	bj = c8
	goto J
K:
	bk = *(*int32)(unsafe.Add(a, uint32(L+8)))
	av = base.B2i32(bk == 0)
	t = 10
	c = bk
	goto L
M:
	if av != 0 {
		E = t
		goto a
	}
	dc = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bl = c & 3
	if bl != 0 {
		goto ap
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(aw&31 == 26)&base.B2i32(aw&127002 != 53274) == 0 {
		goto aq
	}
	if aw&131072 != 0 {
		goto ar
	}
	bm = 1610612736
as:
	p = bm
q:
	if dc != p&-1945632769 {
		E = t
		goto a
	}
	bn = int32(uint32(p)>>19) & 127
	df = *(*int32)(unsafe.Add(a, _consts[77]))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(df+p&524287*20+17))))
	if uint32(bo) < uint32(bn) {
		goto at
	}
	bp = bo
au:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if uint32(bp) <= uint32(ax) {
		E = t
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bq = 524287
	br = dg&bq | p&2146959360
	if br == bq {
		E = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+ax<<2+12))) = h
	q = br
	j = p
	N = base.B2i32(h == 0)
	O = ax
	P = bl
	goto N
ap:
	dd = *(*int32)(unsafe.Add(a, uint32(c+8)))
	p = dd
	goto q
aq:
	de = *(*int32)(unsafe.Add(a, uint32(c+8)))
	p = de
	goto q
ar:
	bm = 1879048193
	goto as
at:
	bp = bn
	goto au
O:
	if N != 0 {
		aA = N
		goto m
	}
	ay = h & 3
	if ay != 0 {
		aA = ay
		goto m
	}
	az = ay
	goto P
Q:
	m.StepsLeft = b - 1
	Fn4467(m, c, h)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		ae = q
		af = j
		ag = az
		ah = c
		ai = O
		aj = P
		ak = 2
		goto b
	}
	goto R
S:
	dl = base.B2i32(q == j)
	if q == j {
		S = dl
		T = c
		goto f
	}
	bs = q & 470286335
	if d&3 != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q&31 != 26 {
		goto g
	}
	if Q&127002 == 53274 {
		goto g
	}
	if j&268435456 != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q & -131078
r:
	if P != 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if R&31 != 26 {
		goto h
	}
	if R&127002 == 53274 {
		goto h
	}
	if j&268435456 != 0 {
		goto aw
	}
	bv = R & -131078
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	S = bv
	T = c
f:
	aC = base.B2i32(q != j)
	aD = S
	bx = T
	goto T
g:
	bt = d + 8
	dm = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = dm&1677197312 | bs
	goto r
av:
	*(*int32)(unsafe.Add(a, uint32(d))) = Q | 131072
	goto r
h:
	aB = c + 8
	dn = *(*int32)(unsafe.Add(a, uint32(aB)))
	bw = dn&1677197312 | bs
	*(*int32)(unsafe.Add(a, uint32(aB))) = bw
	S = bw
	T = aB
	goto f
aw:
	bu = R | 131072
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	S = bu
	T = c
	goto f
U:
	dp = m.G1
	if dp == 2 {
		goto ax
	}
	by = 0
	r = d
	U = f
	aE = O
	aF = h
	aG = aC
ay:
	dA = m.G1
	if dA == 2 {
		goto az
	}
	V = f
aA:
	dH = m.G1
	if dH == 0 {
		goto aB
	}
	W = by
aC:
	dJ = m.G1
	if dJ|W == 0 {
		aa = U
		B = r + 16
		goto s
	}
	dK = m.G1
	bz = 0
	if base.B2i32(dK == bz)|base.B2i32(V == bz) != 0 {
		goto aD
	}
	k = W
aE:
	ei = m.G1
	if ei == 0 {
		goto aF
	}
	aL = U
aG:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(V == 1) != 0 {
		goto aH
	}
	bM = k
aI:
	aa = aL
	B = bM
s:
	en = m.G1
	eo = m.G1
	if eo != 0 {
		goto aJ
	}
	ep = *(*int32)(unsafe.Add(a, uint32(B+12)))
	bN = base.B2i32(ep == 0)
aK:
	if bN != 0 {
		goto aL
	}
	bO = 1
aM:
	if bO != 0 {
		goto aN
	}
t:
	fh = m.G1
	if fh == 1 {
		ae = aC
		af = j
		ag = aD
		ah = bx
		ai = O
		aj = P
		ak = 3
		goto b
	}
	goto V
ax:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 24
	dt = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(u)))
	dv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(u)+16))
	by = dz
	r = du
	U = dx
	aE = dy
	aF = dv
	aG = dw
	goto ay
i:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = aZ
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(y))) = r
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aY
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 24
	goto t
az:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	V = dG
	goto aA
aB:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	W = base.B2i32(dI&64 == 0)
	goto aC
aD:
	aH = 0
	dL = m.G1
	if dL == 2 {
		goto aO
	}
	bB = aH
	bC = aH
aP:
	dS = m.G1
	if dS == 2 {
		goto aQ
	}
	bD = aH
aR:
	dZ = m.G1
	if dZ == 0 {
		goto aS
	}
	X = bB
	Y = bC
aT:
	d2 = m.G1
	if d2 == 0 {
		goto aU
	}
	Z = X
aV:
	d4 = m.G1
	bG = 0
	if base.B2i32(d4 == bG)|base.B2i32(bD == bG) != 0 {
		goto aW
	}
	bH = Z
aX:
	aI = bH
u:
	d7 = m.G1
	if d7 == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	eh = m.G1
	if eh == 1 {
		aX = W
		aY = U
		aZ = 0
		goto i
	}
	k = bJ
	goto aE
aO:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 8
	dP = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bA)))
	dR = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	bB = dQ
	bC = dR
	goto aP
aZ:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = 0
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = Z
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = Y
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 8
	bJ = 0
	goto v
aQ:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bD = dY
	goto aR
aS:
	d0 = m.G0
	bE = d0 - 16
	m.G0 = bE
	d1 = *(*int32)(unsafe.Add(a, _consts[75]))
	X = d1
	Y = bE
	goto aT
aU:
	if X == 0 {
		goto a0
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[76]))
	if d3 == 0 {
		aI = X
		goto u
	}
	bF = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bF
	Z = bF
	goto aV
a0:
	aI = 18709248
	goto u
aW:
	m.StepsLeft = b - 1
	d5 = Fn8865(m, Z)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		goto aZ
	}
	bH = d5
	goto aX
aY:
	m.G0 = Y + 16
	bJ = aI
	goto v
aF:
	ej = base.B2i32(k == 0)
	if k == 0 {
		aK = ej
		goto j
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(k+72))))
	if bK != 0 {
		aK = bK
		goto j
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(k+73))))
	if aJ != 0 {
		aK = aJ
		goto j
	}
	aa = aJ
	B = r + 16
	goto s
j:
	aL = aK
	goto aG
aH:
	m.StepsLeft = b - 1
	el = Fn3392(m, r, k)
	a = m.M
	b = m.StepsLeft
	bL = 1
	em = m.G1
	if em == bL {
		aX = k
		aY = aL
		aZ = bL
		goto i
	}
	bM = el
	goto aI
aJ:
	bN = aa
	goto aK
aL:
	bO = en
	goto aM
aN:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(V == 2) != 0 {
		goto a1
	}
a2:
	goto t
a1:
	ab = 0
	er = m.G1
	if er == 2 {
		goto a3
	}
	aM = r
	l = B
	aN = ab
	ac = aE
	aO = aF
	bP = ab
a4:
	eC = m.G1
	if eC == 2 {
		goto a5
	}
	aP = ab
a6:
	eJ = m.G1
	if eJ == 0 {
		goto a7
	}
	ad = bP
	aQ = ab
a8:
	eK = m.G1
	if eK == 0 {
		goto a9
	}
	bR = aQ
ba:
	eL = m.G1
	if eL == 0 {
		goto bb
	}
	aS = aN
	aT = aO
bc:
	eN = m.G1
	bT = 0
	if base.B2i32(eN == bT)|base.B2i32(aP == bT) != 0 {
		goto bd
	}
be:
	eP = m.G1
	if eP == 0 {
		goto c
	}
	C = aS
	e = aT
bf:
	eQ = m.G1
	if eQ == 0 {
		goto bg
	}
	aU = l
	aV = e
bh:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(aP == 1) != 0 {
		goto bi
	}
bj:
	D = aU
d:
	eW = m.G1
	if eW == 0 {
		goto c
	}
	aW = D
w:
	eX = m.G1
	if eX == 0 {
		goto bk
	}
c:
	e7 = m.G1
	if e7 == 1 {
		aX = B
		aY = aa
		aZ = 2
		goto i
	}
	goto a2
a3:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 24
	ev = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(v)))
	ex = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ey = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(v)+12))
	eA = *(*int32)(unsafe.Add(a, uint32(v)+16))
	eB = *(*int32)(unsafe.Add(a, uint32(v)+20))
	aM = ew
	l = ex
	aN = ey
	ac = ez
	aO = eA
	bP = eB
	goto a4
x:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = bZ
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aM
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = bW
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bX
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = ad
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 24
	goto c
a5:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	aP = eI
	goto a6
a7:
	bQ = *(*int32)(unsafe.Add(a, uint32(l+12)))
	ad = bQ
	aQ = base.B2i32(bQ == 0)
	goto a8
a9:
	if aQ != 0 {
		D = l
		goto d
	}
	bR = base.B2i32(ac == 255)
	goto ba
bb:
	if aG|bR == 0 {
		C = aN
		e = aO
		goto bf
	}
	aR = l + 12
	bS = *(*int32)(unsafe.Add(a, uint32(aR)))
	eM = base.B2i32(bS == 0)
	if bS == 0 {
		D = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = eM
	aT = aR
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn8473(m, aM, l)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		bW = l
		bX = aS
		bY = aT
		bZ = 0
		goto x
	}
	goto be
bg:
	w = ad + ac<<2 + 12
	if e == 0 {
		s = e
		goto k
	}
	if e&3 != 0 {
		s = e
		goto k
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if eR&1 != 0 {
		s = e
		goto k
	}
	if C == 0 {
		aW = w
		goto w
	}
	m.StepsLeft = b - 1
	eS = Fn7953(m, C)
	a = m.M
	b = m.StepsLeft
	if eS != 0 {
		aW = w
		goto w
	}
	m.StepsLeft = b - 1
	eT = Fn7952(m, C)
	a = m.M
	b = m.StepsLeft
	if eT != 0 {
		goto bl
	}
	bU = e
bm:
	s = bU
k:
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	if s == 0 {
		D = w
		goto d
	}
	if s&3 != 0 {
		D = w
		goto d
	}
	aU = w
	aV = s
	goto bh
bl:
	bU = 18
	goto bm
bi:
	m.StepsLeft = b - 1
	Fn4467(m, ad, aV)
	a = m.M
	b = m.StepsLeft
	bV = 1
	eV = m.G1
	if eV == bV {
		bW = aU
		bX = C
		bY = aV
		bZ = bV
		goto x
	}
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(aW))) = 18
	goto c
W:
	b0 = aD
	goto X
Y:
	m.StepsLeft = b
	return E
}
func Fn8646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	cC = Fn8640(m, e, w, t, bb)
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
	bE = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = bE
	aB = bE
	goto ao
ap:
	bG = 1
	m.StepsLeft = b - 1
	Fn8597(m, aB, bG)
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
	Fn3993(m, aF, 16959708, aG)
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
	Fn3993(m, aI, 16959708, aJ)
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
func Fn8909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bq, br, bs, bt, bu, j, bv, bw, bx, by, bz, bA, bB, ai, y int32
	var e, aM, aN, aO, k, bC, bD, bE, bF, bG, bH, bI, l, bJ, bK, n int32
	var aP, aQ, aR, aS, aT, bL, aj, aU, p, z, c, A, bM, ak, al, bN int32
	var bO, bP, L, g, bQ, aV, am, bR, aW, bS, bT, bU, N, bV, bW, aX int32
	var bX, O, bY, q, bZ, b0, B, b1, b2, P, b3, b4, b5, C, b6, aY int32
	var b7, b8, Q, b9, ca, cb, R, cc, S, cd, ce, cf, cg, ch, ci, D int32
	var cj, ck, cl, cm, cn, r, d, an, h, s, co, cp, cq, cr, cs, ct int32
	var cu, T, cv, aZ, U, cw, cx, cy, cz, cA, ao, cB, cC, cD, f, a0 int32
	var a1, cE, cF, cG, cH, cI, cJ, cK, V, cL, cM, a2, W, E, cN, a3 int32
	var F, cO, X, a4, cP, a5, ap, cQ, a6, cR, a7, cS, G, cT, a8, cU int32
	var cV, cW, cX, aq, cY, cZ, c0, ar, as, c1, c2, c3, c4, c5, c6, at int32
	var c7, c8, c9, da, db, au, dc, dd, de, Y, df, dg, dh, di, dj, dk int32
	var av, dl, dm, dn, Z, aw, ax, do, dp, dq, dr, ds, dt, du, dv, a9 int32
	var dw, dx, ba, dy, dz, dA, dB, dC, dD, dE, ay, dF, dG, dH, bb, bc int32
	var dI, az, dJ, aa, bd, dK, aA, be, dL, bf, t, dM, dN, dO, dP, dQ int32
	var dR, aB, dS, dT, dU, ab, aC, aD, dV, dW, dX, dY, dZ, d0, d1, d2 int32
	var bg, d3, d4, bh, d5, d6, d7, d8, d9, ea, eb, aE, ec, ed, ee, bi int32
	var ef, H, eg, aF, bj, ac, ad, eh, ei, bk, bl, bm, aG, ej, ek, el int32
	var I, bn, ae, bo, aH, aI, aJ, em, en, eo, ep, eq, er, J, es, et int32
	var eu, aK, ev, bp, K, ew, af, ag, ah, ex, ey, ez, u, v, w, x int32
	var eA, eB, eC, eD, eE, eF, o, eG, eH, eI int32
	var aL, eJ, eK, eL int64
	i = 0
	bq = m.G1
	if bq == 2 {
		goto o
	}
	ai = l0
	y = l1
	e = l2
	aM = i
	aN = i
	aO = i
	k = i
p:
	bC = m.G1
	if bC == 2 {
		goto q
	}
	l = i
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	p = ai
	z = aM
	c = aN
	A = aO
t:
	bM = m.G1
	if bM == 0 {
		goto u
	}
	L = z
	g = A
v:
	bQ = m.G1
	if L != 0 {
		goto w
	}
	aV = 1
x:
	am = 0
	bR = m.G1
	if base.B2i32(bR == am)|base.B2i32(l == am) != 0 {
		goto y
	}
	aW = am
z:
	if aW != 0 {
		goto A
	}
B:
	bT = m.G1
	if bT == 0 {
		goto C
	}
	N = L
D:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(l == 1) != 0 {
		goto E
	}
	O = N
F:
	bY = m.G1
	if bY != 0 {
		goto G
	}
	q = base.B2i32(O != 10)
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	B = O
J:
	b1 = m.G1
	if b1 == 0 {
		goto K
	}
	P = B
L:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(l == 2) != 0 {
		goto M
	}
	C = P
N:
	b6 = m.G1
	if b6 == 0 {
		goto O
	}
	aY = C
P:
	b7 = m.G1
	if b7 == 0 {
		goto Q
	}
	Q = aY
R:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(l == 3) != 0 {
		goto S
	}
	R = Q
T:
	cc = m.G1
	if base.B2i32(cc == 0)&base.B2i32(R != 10) != 0 {
		K = R
		goto b
	}
	S = R
i:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(l == 4) != 0 {
		goto U
	}
	bp = S
V:
	K = bp
b:
	ew = m.G1
	if ew == 0 {
		goto W
	}
	af = K
	ag = g
	ah = q
c:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(l == 5) != 0 {
		goto X
	}
Y:
	ez = m.G1
	if ez == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 28
	bu = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(j)+12))
	by = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ai = bv
	y = bB
	e = bw
	aM = bx
	aN = by
	aO = bz
	k = bA
	goto p
a:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = x
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = w
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 28
	m.StepsLeft = b
	return 0
q:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	l = bI
	goto r
s:
	bK = m.G0
	n = bK + -64
	m.G0 = n
	aP = 4
	aQ = ai + aP
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = 8
	aT = aR - aS
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aT
	bL = *(*int32)(unsafe.Add(a, uint32(aR-aP)))
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+53)) = uint16(aj)
	*(*uint8)(unsafe.Add(a, uint32(n)+55)) = uint8(aj)
	aL = *(*int64)(unsafe.Add(a, uint32(y+16)))
	*(*uint8)(unsafe.Add(a, uint32(n)+52)) = uint8(aL)
	aU = 524287
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = base.I32_wrap_i64(int64(uint64(aL)>>27)) & aU
	*(*int32)(unsafe.Add(a, uint32(n)+56)) = int32(uint32(base.I32_wrap_i64(aL))>>(uint(aS)%32)) & aU
	p = bL
	z = base.B2i32(e == aj)
	c = n
	A = aT
	goto t
u:
	if z != 0 {
		af = z
		ag = A
		ah = k
		goto c
	}
	if e&3 != 0 {
		af = z
		ag = A
		ah = k
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak&2048 != 0 {
		af = ak
		ag = A
		ah = k
		goto c
	}
	al = 8
	bN = *(*int32)(unsafe.Add(a, uint32(y+al)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+al)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO+al)))
	L = base.B2i32(ak&16415 != 16389)
	g = bP
	goto v
w:
	aV = bQ
	goto x
y:
	aW = aV
	goto z
A:
	m.StepsLeft = b - 1
	Fn7564(m, e)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		u = L
		v = g
		w = k
		x = 0
		goto a
	}
	goto B
C:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bU
	eJ = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = eJ
	N = c + 40
	goto D
E:
	m.StepsLeft = b - 1
	bW = Fn8611(m, e, p, N)
	a = m.M
	b = m.StepsLeft
	aX = 1
	bX = m.G1
	if bX == aX {
		u = N
		v = g
		w = k
		x = aX
		goto a
	}
	O = bW
	goto F
G:
	q = k
	goto H
I:
	if q != 0 {
		K = O
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	B = b0&31 - 1
	goto J
K:
	switch B {
	case 0:
		S = B
		goto i
	case 1, 2:
	default:
		aY = B
		goto P
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = b2
	eK = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = eK
	P = c + 24
	goto L
M:
	m.StepsLeft = b - 1
	b4 = Fn8612(m, e, p, P)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		u = P
		v = g
		w = q
		x = 2
		goto a
	}
	C = b4
	goto N
O:
	if C == 10 {
		S = C
		goto i
	}
	K = C
	goto b
Q:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b8
	eL = *(*int64)(unsafe.Add(a, uint32(c)+52))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = eL
	Q = c + 8
	goto R
S:
	m.StepsLeft = b - 1
	ca = Fn8613(m, e, g, p, Q)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		u = Q
		v = g
		w = q
		x = 3
		goto a
	}
	R = ca
	goto T
U:
	ce = m.G1
	if ce == 2 {
		goto aa
	}
	r = g
	d = e
	an = i
	h = y
	s = p
ab:
	co = m.G1
	if co == 2 {
		goto ac
	}
	T = i
ad:
	cv = m.G1
	aZ = 0
	if base.B2i32(cv == aZ)|base.B2i32(T == aZ) != 0 {
		goto ae
	}
af:
	db = m.G1
	if db != 0 {
		goto ag
	}
	au = base.B2i32(d == 0)
ah:
	dc = m.G1
	if dc == 0 {
		goto ai
	}
	Y = au
aj:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(T == 1) != 0 {
		goto ak
	}
	az = r
al:
	dJ = m.G1
	if dJ == 0 {
		ac = az
		ad = Y
		goto d
	}
	aa = az
	bd = Y
am:
	dK = m.G1
	if dK == 0 {
		goto an
	}
	t = bd
ao:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(T == 2) != 0 {
		goto ap
	}
	H = aa
aq:
	eg = m.G1
	if eg == 0 {
		goto ar
	}
	ac = H
	ad = t
d:
	eh = m.G1
	if eh != 0 {
		goto as
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bk = ei
at:
	bl = ac
	bm = ad
	aG = bk
au:
	ej = m.G1
	if ej == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ev = m.G1
	if ev == 1 {
		u = S
		v = g
		w = q
		x = 4
		goto a
	}
	bp = aK
	goto V
aa:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 20
	ci = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(D)))
	ck = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(D)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(D)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(D)+4))
	r = cn
	d = cj
	an = cm
	h = cl
	s = ck
	goto ab
f:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = aJ
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(J))) = d
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aI
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 20
	aK = 0
	goto e
ac:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	T = cu
	goto ad
ae:
	U = 0
	cw = m.G1
	if cw == 2 {
		goto aw
	}
	f = d
	a0 = U
	a1 = U
ax:
	cE = m.G1
	if cE == 2 {
		goto ay
	}
	V = U
az:
	cL = m.G1
	if cL == 0 {
		goto aA
	}
	W = a0
	E = a1
aB:
	cN = m.G1
	if cN == 0 {
		goto aC
	}
	X = W
	a4 = U
aD:
	cP = m.G1
	if cP == 0 {
		goto aE
	}
	ap = X
aF:
	cQ = m.G1
	a6 = 0
	if base.B2i32(cQ == a6)|base.B2i32(V == a6) != 0 {
		goto aG
	}
aH:
	a7 = ap
aI:
	cS = m.G1
	if cS == 0 {
		goto aJ
	}
	G = a7
g:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(V == 1) != 0 {
		goto aK
	}
aL:
	cV = m.G1
	if cV == 0 {
		goto aM
	}
	aq = G
aN:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(V == 2) != 0 {
		goto aO
	}
aP:
	c0 = m.G1
	if c0 == 0 {
		goto aQ
	}
j:
	da = m.G1
	if da == 1 {
		aH = r
		aI = an
		aJ = 0
		goto f
	}
	goto af
aw:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(ao)))
	cC = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	f = cB
	a0 = cC
	a1 = cD
	goto ax
h:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = as
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(at))) = f
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = E
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 12
	goto j
ay:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	V = cK
	goto az
aA:
	cM = m.G0
	a2 = cM - 16
	m.G0 = a2
	W = base.B2i32(f == 0)
	E = a2
	goto aB
aC:
	if W != 0 {
		G = W
		goto g
	}
	a3 = f & 3
	if a3 != 0 {
		G = a3
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.B2i32(F&31 == 26)&base.B2i32(F&127002 != 53274) == 0 {
		goto aR
	}
aS:
	X = F
	a4 = base.B2i32(F&16415 != 16389)
	goto aD
aR:
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(f+11))))
	if cO&8 != 0 {
		G = F
		goto g
	}
	goto aS
aE:
	if a4 != 0 {
		a7 = X
		goto aI
	}
	a5 = X & -16411
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	ap = a5
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn4105(m, f)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		ar = ap
		as = 0
		goto h
	}
	goto aH
aJ:
	m.G0 = E + 16
	goto j
aK:
	m.StepsLeft = b - 1
	Fn7597(m, f)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cU = m.G1
	if cU == a8 {
		ar = G
		as = a8
		goto h
	}
	goto aL
aM:
	cW = *(*int32)(unsafe.Add(a, _consts[78]))
	m.StepsLeft = b - 1
	cX = Fn6057(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E))) = cX
	aq = cW
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn3993(m, aq, 16996086, E)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		ar = aq
		as = 2
		goto h
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	au = an
	goto ah
ai:
	if au == 0 {
		goto aT
	}
aU:
	de = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Y = de
	goto aj
aT:
	dd = base.B2i32(d&3 == 0)
	if d&3 == 0 {
		aa = r
		bd = dd
		goto am
	}
	goto aU
ak:
	dg = m.G1
	if dg == 2 {
		goto aV
	}
	Z = d
	aw = r
	ax = s
aW:
	do = m.G1
	dp = m.G1
	if dp == 2 {
		goto aX
	}
	a9 = 0
aY:
	if base.B2i32(do == 0)|base.B2i32(a9 == 0) != 0 {
		goto aZ
	}
	ba = Z
a0:
	dy = m.G1
	if dy == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bc = 1
	dI = m.G1
	if dI == bc {
		aH = r
		aI = Y
		aJ = bc
		goto f
	}
	az = bb
	goto al
aV:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(av)))
	dm = *(*int32)(unsafe.Add(a, uint32(av)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(av)+8))
	Z = dl
	aw = dm
	ax = dn
	goto aW
a2:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = Z
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ax
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 12
	bb = 0
	goto k
aX:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	a9 = dv
	goto aY
aZ:
	m.StepsLeft = b - 1
	dw = Fn8501(m, Z, aw, ax)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		goto a2
	}
	ba = dw
	goto a0
a1:
	bb = ba
	goto k
an:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if aA&31 != 26 {
		goto l
	}
	if aA&127002 == 53274 {
		goto l
	}
	if aA&131072 != 0 {
		goto a3
	}
	be = 1610612736
a4:
	bf = be
a5:
	t = bf
	goto ao
l:
	dL = *(*int32)(unsafe.Add(a, uint32(d+8)))
	bf = dL
	goto a5
a3:
	be = 1879048193
	goto a4
ap:
	dN = m.G1
	if dN == 2 {
		goto a6
	}
	ab = d
	aC = aa
	aD = s
a7:
	dV = m.G1
	dW = m.G1
	if dW == 2 {
		goto a8
	}
	bg = 0
a9:
	if base.B2i32(dV == 0)|base.B2i32(bg == 0) != 0 {
		goto ba
	}
	bh = ab
bb:
	d5 = m.G1
	if d5 == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ef = m.G1
	if ef == 1 {
		aH = aa
		aI = t
		aJ = 2
		goto f
	}
	H = bi
	goto aq
a6:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(aB)))
	dT = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	ab = dS
	aC = dT
	aD = dU
	goto a7
bd:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = 0
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = ab
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aD
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 12
	bi = 0
	goto m
a8:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bg = d2
	goto a9
ba:
	m.StepsLeft = b - 1
	d3 = Fn8501(m, ab, aC, aD)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto bd
	}
	bh = d3
	goto bb
bc:
	bi = bh
	goto m
ar:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if aF&31 != 26 {
		ac = H
		ad = t
		goto d
	}
	if aF&127002 == 53274 {
		ac = H
		ad = t
		goto d
	}
	if aF&131072 != 0 {
		goto be
	}
	bj = 1610612736
bf:
	bl = H
	bm = t
	aG = bj
	goto au
be:
	bj = 1879048193
	goto bf
as:
	bk = d
	goto at
av:
	if aG&67108864 != 0 {
		goto n
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if ek&64 != 0 {
		goto bg
	}
	*(*int64)(unsafe.Add(a, uint32(h+16))) = base.I64_extend_i32_u(bl) | (base.I64_extend_i32_u(bm<<8&134217472) | base.I64_extend_i32_u(aG&524287)<<27)
	el = *(*int32)(unsafe.Add(a, uint32(h)))
	I = el
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = I | 262144
	if bn == I {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if ae == I {
		goto bi
	}
	bo = ae
bj:
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if ae != I {
		I = ae
		goto bh
	}
n:
	aK = s
	goto e
bg:
	*(*int64)(unsafe.Add(a, uint32(h+16))) = -1
	aK = s
	goto e
bi:
	bo = bn
	goto bj
W:
	m.G0 = c - -64
	m.StepsLeft = b
	return K
X:
	m.StepsLeft = b - 1
	Fn4103(m, e)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		u = af
		v = ag
		w = ah
		x = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, bf, bg, bh, bi, bj, bk, bl, Z, bm, bn, aa, ab, z, ac, e int32
	var o, p, bo, ad, bp, ae, bq, br, af, u, bs, bt, A, B, bu, C int32
	var ag, ah, ai, aj, ak, al, am, bv, an, c, d, q, D, ao, E, ap int32
	var F, aq, g, bw, ar, as, at, au, h, i, av, bx, G, by, aw, bz int32
	var ax, bA, ay, H, az, I, aA, J, K, aB, bB, aC, aD, L, aE, r int32
	var bC, bD, bE, N, O, aF, P, aG, aH, j, aI, aJ, Q, aK, aL, R int32
	var aM, aN, aO, bF, aP, aQ, bG, bH, S, aR, bI, s, aS, bJ, aT, aU int32
	var k, aV, T, bK, bL, bM, bN, U, aW, aX, l, aY, aZ, V, a0, a1 int32
	var W, a2, a3, X, a4, a5, bO, a6, a7, bP, bQ, bR, bS, bT, bU, bV int32
	var a8, bW, bX, bY, bZ, b0, b1, b2, a9, b3, b4, ba, bb, Y, b5, bc int32
	var bd, b6, b7, b8, b9, ca, cb, cc, be, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co int32
	var f, n, v, cp, w, x, y int64
	t = 0
	bf = m.G1
	if bf == 2 {
		goto f
	}
	Z = t
g:
	bm = m.G1
	if bm == 0 {
		goto h
	}
i:
	bO = m.G1
	a6 = 0
	if base.B2i32(bO == a6)|base.B2i32(Z == a6) != 0 {
		goto j
	}
k:
	cj = m.G1
	if cj == 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	m.StepsLeft = b
	return 0
f:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	Z = bl
	goto g
h:
	bn = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	aa = 8
	ab = *(*int32)(unsafe.Add(a, uint32(bn+aa)))
	z = *(*int32)(unsafe.Add(a, uint32(ab+aa)))
	ac = 16
	e = *(*int32)(unsafe.Add(a, uint32(z+ac)))
	f = *(*int64)(unsafe.Add(a, uint32(e+ac)))
	o = base.I32_wrap_i64(f)
	if o&1 == 0 {
		goto n
	}
	af = int32(uint32(o)>>1) & 127
	u = base.I32_wrap_i64(int64(uint64(f)>>48)) & 255
o:
	if u != af {
		goto p
	}
	A = t
q:
	B = l1 + 4
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	ag = bu - C<<2
	if base.I32_wrap_i64(f&1) != 0 {
		goto r
	}
	ah = o
	ai = u
	aj = ag
	ak = C
	al = A
	am = B
s:
	bv = *(*int32)(unsafe.Add(a, uint32(ah+32)))
	c = ai
	d = aj
	q = ak
	D = al
	ao = am
	E = bv
t:
	ap = 28
	F = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aq = 2
	g = d + F<<(uint(aq)%32)
	bw = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(l1-ap) <= uint32(g+bw<<(uint(aq)%32)+ap) {
		goto a
	}
	ar = 2
	as = d + E<<(uint(ar)%32) - c<<(uint(ar)%32)
	if c <= 0 {
		goto u
	}
	at = c & 3
	if 4 <= uint32(c) {
		goto v
	}
	az = 0
w:
	I = 2
	aA = az << (uint(I) % 32)
	J = d + (aA + E<<(uint(I)%32) - c<<(uint(I)%32))
	K = aA + D
	aB = at
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = bB
	aC = 4
	aD = aB - 1
	if aD != 0 {
		J = J + aC
		K = K + aC
		aB = aD
		goto x
	}
	L = c
b:
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(as+L<<2))) = aE
	n = *(*int64)(unsafe.Add(a, uint32(e+16)))
	r = base.I32_wrap_i64(n)
	if r&aE == 0 {
		goto y
	}
	if n&512 != 0 {
		goto z
	}
	x = n
	S = 0
c:
	aR = base.I32_wrap_i64(x)
	if aR&1 == 0 {
		goto A
	}
	s = base.I32_wrap_i64(int64(uint64(x)>>40)) & 255
B:
	aS = 8
	bJ = *(*int32)(unsafe.Add(a, uint32(z+aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(z+16)))
	aU = 4
	*(*int32)(unsafe.Add(a, uint32(ao))) = d - aU
	k = *(*int32)(unsafe.Add(a, uint32(l0+aS)))
	aV = 28
	T = k - aV
	bK = *(*int32)(unsafe.Add(a, uint32(aT+aU)))
	if uint32(T) <= uint32(g+bK<<2+aV) {
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	bM = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	bN = *(*int32)(unsafe.Add(a, uint32(aT)))
	U = F - s
	if U <= 0 {
		goto d
	}
	aW = U & 7
	aX = 0
	if uint32(s-F) <= 4294967288 {
		goto C
	}
	a0 = aX
D:
	a1 = 2
	W = d + (s<<(uint(a1)%32) + a0<<(uint(a1)%32))
	a2 = aW
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 2
	a3 = a2 - 1
	if a3 != 0 {
		W = W + 4
		a2 = a3
		goto E
	}
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	X = 8
	a4 = g + X
	*(*int32)(unsafe.Add(a, uint32(a4))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(g+4))) = bL
	*(*int64)(unsafe.Add(a, uint32(k-X))) = 0
	a5 = 12
	*(*int32)(unsafe.Add(a, uint32(k-a5))) = a4
	*(*int32)(unsafe.Add(a, uint32(k-20))) = bJ
	*(*int32)(unsafe.Add(a, uint32(k-24))) = g + a5
	*(*int32)(unsafe.Add(a, uint32(T))) = bN + S<<2
	*(*int32)(unsafe.Add(a, uint32(k-16))) = bM
	*(*int32)(unsafe.Add(a, uint32(l0+X))) = T
	m.StepsLeft = b
	return 10
r:
	an = 255
	c = u
	d = ag
	q = C
	D = A
	ao = B
	E = base.I32_wrap_i64(int64(uint64(f)>>56)) + int32(uint32(o)>>24) + base.I32_wrap_i64(int64(uint64(f)>>32))&an + int32(uint32(o)>>10)&1 + base.I32_wrap_i64(int64(uint64(f)>>48))&an
	goto t
F:
	bq = *(*int32)(unsafe.Add(a, uint32(p+28)))
	br = *(*int32)(unsafe.Add(a, uint32(p+24)))
	af = bq
	u = br
	goto o
n:
	p = base.I32_wrap_i64(f)
	if p != -24 {
		goto G
	}
H:
	ad = l1 + 4
	bp = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	ah = p
	ai = t
	aj = bp - ae<<2
	ak = ae
	al = t
	am = ad
	goto s
G:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if bo&48 != 0 {
		goto F
	}
	goto H
p:
	bs = *(*int32)(unsafe.Add(a, uint32(e+24)))
	bt = *(*int32)(unsafe.Add(a, uint32(e+8)))
	A = bs + bt<<2
	goto q
a:
	goto i
u:
	L = 0
	goto b
v:
	au = 0
	h = as
	i = D
	av = au
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	G = 4
	by = *(*int32)(unsafe.Add(a, uint32(i+G)))
	*(*int32)(unsafe.Add(a, uint32(h+G))) = by
	aw = 8
	bz = *(*int32)(unsafe.Add(a, uint32(i+aw)))
	*(*int32)(unsafe.Add(a, uint32(h+aw))) = bz
	ax = 12
	bA = *(*int32)(unsafe.Add(a, uint32(i+ax)))
	*(*int32)(unsafe.Add(a, uint32(h+ax))) = bA
	ay = 16
	H = av - G
	if au-c&2147483644 != H {
		h = h + ay
		i = i + ay
		av = H
		goto I
	}
	if at == 0 {
		L = c
		goto b
	}
	az = 0 - H
	goto w
e:
	aF = q - O
	P = N - aF
	if 0 < P {
		goto J
	}
	w = n
K:
	aO = base.I32_wrap_i64(w)
	if aO&1 == 0 {
		goto L
	}
	aP = base.I32_wrap_i64(int64(uint64(w) >> 56))
M:
	aQ = 2
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	bH = *(*int32)(unsafe.Add(a, uint32((aP^-1)<<(uint(aQ)%32)+bG+aF<<(uint(aQ)%32))))
	x = w
	S = bH
	goto c
z:
	N = base.I32_wrap_i64(int64(uint64(n) >> 56))
	O = int32(uint32(r) >> 24)
	goto e
N:
	bD = *(*int32)(unsafe.Add(a, uint32(r+12)))
	bE = *(*int32)(unsafe.Add(a, uint32(r+8)))
	N = bD
	O = bE
	goto e
y:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bC&2 != 0 {
		goto N
	}
	x = n
	S = 0
	goto c
J:
	aG = P & 7
	aH = 0
	if uint32(q-(O+N)) <= 4294967288 {
		goto O
	}
	aK = aH
P:
	aL = 2
	R = d + (q<<(uint(aL)%32) + aK<<(uint(aL)%32))
	aM = aG
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = 2
	aN = aM - 1
	if aN != 0 {
		R = R + 4
		aM = aN
		goto Q
	}
R:
	cp = *(*int64)(unsafe.Add(a, uint32(e+16)))
	w = cp
	goto K
O:
	j = d + q<<2
	aI = aH
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = 8589934594
	*(*int64)(unsafe.Add(a, uint32(j))) = v
	*(*int64)(unsafe.Add(a, uint32(j+24))) = v
	*(*int64)(unsafe.Add(a, uint32(j+16))) = v
	aJ = 8
	*(*int64)(unsafe.Add(a, uint32(j+aJ))) = v
	Q = aI + aJ
	if P&2147483640 != Q {
		j = j + 32
		aI = Q
		goto S
	}
	if aG == 0 {
		goto R
	}
	aK = Q
	goto P
L:
	bF = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	aP = bF
	goto M
A:
	bI = *(*int32)(unsafe.Add(a, uint32(aR+4)))
	s = bI
	goto B
C:
	l = d + s<<2
	aY = aX
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 8589934594
	*(*int64)(unsafe.Add(a, uint32(l))) = y
	*(*int64)(unsafe.Add(a, uint32(l+24))) = y
	*(*int64)(unsafe.Add(a, uint32(l+16))) = y
	aZ = 8
	*(*int64)(unsafe.Add(a, uint32(l+aZ))) = y
	V = aY + aZ
	if U&2147483640 != V {
		l = l + 32
		aY = V
		goto T
	}
	if aW == 0 {
		goto d
	}
	a0 = V
	goto D
j:
	a7 = 0
	bP = m.G1
	if bP == 2 {
		goto U
	}
	a8 = a7
V:
	bW = m.G1
	if bW == 2 {
		goto W
	}
	a9 = a7
X:
	b3 = m.G1
	if b3 == 0 {
		goto Y
	}
	Y = a8
Z:
	b5 = m.G1
	bc = 0
	if base.B2i32(b5 == bc)|base.B2i32(a9 == bc) != 0 {
		goto aa
	}
ab:
	b7 = m.G1
	if b7 == 0 {
		goto ac
	}
ad:
	ci = m.G1
	if ci == 1 {
		goto m
	}
	goto k
U:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	a8 = bV
	goto V
ae:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + be
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = Y
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + be
	goto ad
W:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	a9 = b2
	goto X
Y:
	b4 = m.G0
	ba = b4 - 16
	m.G0 = ba
	bb = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = bb
	Y = bb
	goto Z
aa:
	bd = 1
	m.StepsLeft = b - 1
	Fn8597(m, Y, bd)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == bd {
		goto ae
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, cu, cv, cw, cx, cy, f, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, c, n, k, g, e, N, bm, bn, U, an, V, cK, cL, cM int32
	var cN, cO, cP, cQ, u, cR, cS, bo, O, d, cT, W, ao, ap, aq, bp int32
	var cU, X, bq, br, bs, ar, Y, bt, as, cV, at, cW, P, au, Z, av int32
	var bu, aw, cX, bv, aa, o, h, Q, l, p, cY, bw, cZ, c0, ax, c1 int32
	var c2, ab, v, c3, R, c4, c5, c6, c7, c8, q, c9, da, db, dc, dd int32
	var de, df, dg, S, ac, ad, ay, bx, by, bz, bA, dh, di, dj, dk, dl int32
	var dm, dn, bB, do, az, bC, dp, dq, dr, ds, dt, ae, af, aA, aB, aC int32
	var aD, du, bD, dv, dw, aE, dx, aF, aG, dy, bE, dz, dA, dB, dC, dD int32
	var dE, r, dF, dG, dH, bF, dI, dJ, bG, ag, dK, aH, dL, dM, dN, aI int32
	var ah, bH, dO, aJ, s, aK, bI, bJ, ai, T, aj, bK, bL, bM, bN, aL int32
	var bO, aM, bP, bQ, bR, bS, ak, al, aN, aO, bT, bU, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, dP, aX, aY, aZ, a0, a1, a2, a3, a4, dQ, bV, dR int32
	var dS, dT, dU, dV, dW, dX, bW, dY, dZ, d0, d1, d2, d3, d4, bX, d5 int32
	var d6, w, a5, d7, bY, d8, d9, ea, eb, ec, ed, ee, ef, bZ, eg, eh int32
	var ei, ej, ek, el, em, a6, a7, a8, a9, ba, bb, bc, bd, en, b0, eo int32
	var ep, eq, er, es, et, eu, b1, ev, ew, ex, ey, ez, eA, eB, b2, eC int32
	var eD, x, be, eE, b3, eF, eG, eH, eI, eJ, eK, eL, eM, b4, eN, eO int32
	var eP, eQ, eR, eS, eT, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var eU, cg, eV, eW, eX, eY, eZ, e0, e1, ch, e2, e3, e4, e5, e6, e7 int32
	var e8, ci, e9, fa, y, bf, fb, cj, fc, fd, fe, ff, fg, fh, fi, fj int32
	var ck, fk, fl, fm, fn, fo, fp, fq, z, A, B, C, D, E, F, G int32
	var H, I, J, K, fr, fs, ft, fu, fv, fw, i, fx, fy, fz int32
	var fA, bg, cl, cm, fB, cn, co, am, bh, t, fC, fD, cp, fE, fF, cq int64
	var cr, fG, fH, cs, fI, bi, bj, bk, bl, ct, L int64
	_, _, _ = d8, eF, fc
	j = 0
	cu = m.G1
	if cu == 2 {
		goto f
	}
	c = l0
	n = l1
	k = l2
	g = l3
	e = l4
	N = j
	bm = j
	bn = j
	U = j
	an = j
	V = j
	bg = 0
g:
	cK = m.G1
	if cK == 2 {
		goto h
	}
	u = j
i:
	cR = m.G1
	if cR == 0 {
		goto j
	}
	O = bm
	d = bn
k:
	cT = m.G1
	if cT == 0 {
		goto l
	}
	aa = n
	o = N
	h = O
	Q = U
	l = an
	p = V
	t = bg
m:
	cY = m.G1
	bw = 0
	if base.B2i32(cY == bw)|base.B2i32(u == bw) != 0 {
		goto n
	}
o:
	c0 = m.G1
	if c0 == 0 {
		goto p
	}
	ab = aa
	v = Q
q:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(u == 1) != 0 {
		goto r
	}
s:
	dJ = m.G1
	if dJ == 0 {
		goto t
	}
	aH = ab
u:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(u == 2) != 0 {
		goto v
	}
w:
	dN = m.G1
	if dN == 0 {
		goto x
	}
y:
	aP = aH
	aQ = g
	aR = e
	aS = o
	aT = h
	aU = v
	aV = l
	aW = p
	bj = t
c:
	dP = m.G1
	if dP == 0 {
		goto z
	}
	aX = aP
	aY = aQ
	aZ = aR
	a0 = aS
	a1 = aT
	a2 = aU
	a3 = aV
	a4 = aW
	bk = bj
A:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(u == 3) != 0 {
		goto B
	}
C:
	em = m.G1
	if em == 0 {
		goto D
	}
	a6 = aX
	a7 = aY
	a8 = aZ
	a9 = a0
	ba = a1
	bb = a2
	bc = a3
	bd = a4
	bl = bk
E:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(u == 4) != 0 {
		goto F
	}
G:
	eT = m.G1
	if eT == 0 {
		goto H
	}
	b5 = c
	b6 = a6
	b7 = k
	b8 = a7
	b9 = a8
	ca = a9
	cb = ba
	cc = d
	cd = bb
	ce = bc
	cf = bd
	ct = bl
I:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(u == 5) != 0 {
		goto J
	}
K:
	fq = m.G1
	if fq == 0 {
		goto L
	}
	m.StepsLeft = b
	return
f:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 52
	cy = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fA = *(*int64)(unsafe.Add(a, uint32(f)+28))
	cG = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cJ = *(*int32)(unsafe.Add(a, uint32(f)+48))
	c = cz
	n = cA
	k = cB
	g = cC
	e = cD
	N = cJ
	bm = cE
	bn = cF
	U = cG
	an = cH
	V = cI
	bg = fA
	goto g
a:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = K
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = E
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 52
	m.StepsLeft = b
	return
h:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	u = cQ
	goto i
j:
	cS = m.G0
	bo = cS - 16
	m.G0 = bo
	O = base.B2i32(224 < uint32(n))
	d = bo
	goto k
l:
	if O == 0 {
		goto M
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	bh = base.I64_extend_i32_u(n)
	au = 63 - base.I32_wrap_i64(base.I64_clz(bh-1))
	Z = int32(1) << (uint(au) % 32)
	av = n - Z
	bu = 2
	aw = base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(av)*30618)>>15)) + bu
	cX = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32((cX-P)>>(uint(bu)%32)) < uint32(aw) {
		aX = av
		aY = g
		aZ = e
		a0 = N
		a1 = P
		a2 = aw
		a3 = au
		a4 = Z
		bk = bh
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = P
	bv = 2
	*(*int32)(unsafe.Add(a, uint32(e))) = P + aw<<(uint(bv)%32)
	aa = av
	o = Z<<(uint(bv)%32) + k
	h = P
	Q = d + 8
	l = au
	p = Z
	t = bh
	goto m
M:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if n == W {
		aP = n
		aQ = g
		aR = W
		aS = N
		aT = O
		aU = U
		aV = an
		aW = V
		bj = bg
		goto c
	}
	ao = c + 4
	ap = n
	aq = W
	bp = O
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int64(*(*uint32)(unsafe.Add(a, uint32(ap<<2+k-4))))
	if aq == 0 {
		goto O
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ao)))
	X = cU
	bq = 0
	cm = cl
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = int64(*(*uint32)(unsafe.Add(a, uint32(X))))
	cn = fB*1000000000 + cm
	*(*uint32)(unsafe.Add(a, uint32(X))) = uint32(cn)
	br = X + 4
	co = int64(uint64(cn) >> 32)
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = bq + 1
	if uint32(ar) < uint32(bs) {
		X = br
		bq = ar
		cm = co
		goto P
	}
	Y = bs
	bt = br
	as = ar
	am = co
Q:
	if am != 0 {
		goto R
	}
S:
	at = ap - 1
	if at == 0 {
		aP = at
		aQ = Y
		aR = bt
		aS = N
		aT = as
		aU = U
		aV = ao
		aW = V
		bj = am
		goto c
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = at
	aq = cW
	bp = as
	goto N
O:
	Y = 0
	bt = aq
	as = bp
	am = cl
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
	cV = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*uint32)(unsafe.Add(a, uint32(cV+Y<<2))) = uint32(am)
	goto S
n:
	m.StepsLeft = b - 1
	Fn9351(m, Q, aa, o, g, e)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		z = c
		A = aa
		B = k
		C = g
		D = e
		E = o
		F = h
		G = d
		H = Q
		I = l
		J = p
		L = t
		K = 0
		goto a
	}
	goto o
p:
	ax = g + l<<3
	c1 = *(*int32)(unsafe.Add(a, uint32(ax)))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(base.I32_wrap_i64(int64(uint64(t*30618)>>15))+2) < uint32(c1+c2) {
		a6 = ax
		a7 = g
		a8 = e
		a9 = o
		ba = h
		bb = Q
		bc = l
		bd = p
		bl = t
		goto E
	}
	ab = ax
	v = d + 8
	goto q
r:
	R = 0
	c4 = m.G1
	if c4 == 2 {
		goto T
	}
	S = c
	ac = v
	ad = ab
	ay = e
	bx = R
	by = R
	bz = R
	bA = R
U:
	dh = m.G1
	if dh == 2 {
		goto V
	}
	bB = R
W:
	do = m.G1
	if do == 0 {
		goto X
	}
	ae = ac
	af = ad
	aA = bx
	aB = by
	aC = bz
	aD = bA
Y:
	du = m.G1
	bD = 0
	if base.B2i32(du == bD)|base.B2i32(bB == bD) != 0 {
		goto Z
	}
aa:
	dw = m.G1
	if dw == 0 {
		goto ab
	}
b:
	bF = 1
	dI = m.G1
	if dI == bF {
		z = c
		A = ab
		B = k
		C = g
		D = e
		E = o
		F = h
		G = d
		H = v
		I = l
		J = p
		L = t
		K = bF
		goto a
	}
	goto s
T:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 32
	c8 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(q)))
	da = *(*int32)(unsafe.Add(a, uint32(q)+4))
	db = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(q)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(q)+16))
	de = *(*int32)(unsafe.Add(a, uint32(q)+20))
	df = *(*int32)(unsafe.Add(a, uint32(q)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(q)+28))
	S = c9
	ac = da
	ad = db
	ay = dc
	bx = dg
	by = dd
	bz = de
	bA = df
	goto U
ac:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = aA
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 32
	goto b
V:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bB = dn
	goto W
X:
	az = 4
	bC = S + az
	dp = *(*int32)(unsafe.Add(a, uint32(bC)))
	dq = *(*int32)(unsafe.Add(a, uint32(ac+az)))
	dr = *(*int32)(unsafe.Add(a, uint32(ad+az)))
	ds = *(*int32)(unsafe.Add(a, uint32(ad)))
	dt = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = dt
	af = ds
	aA = dr
	aB = bC
	aC = dp
	aD = dq
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn9346(m, aC, aD, ae, aA, af, ay)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto ac
	}
	goto aa
ab:
	aE = ae + af
	if aE != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	goto b
ad:
	dx = *(*int32)(unsafe.Add(a, uint32(aB)))
	aF = aE
	aG = dx + aE<<2 - 4
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if dy != 0 {
		goto ag
	}
	bE = aF - 1
	if bE != 0 {
		aF = bE
		aG = aG - 4
		goto af
	}
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(S))) = aF
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	bG = 2
	ag = base.I32_wrap_i64(int64(uint64(int64(30618)<<(uint(base.I64_extend_i32_u(l))%64))>>15)) + bG
	dK = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32((dK-h)>>(uint(bG)%32)) < uint32(ag) {
		b5 = c
		b6 = ag
		b7 = k
		b8 = g
		b9 = e
		ca = o
		cb = h
		cc = d
		cd = v
		ce = l
		cf = p
		ct = t
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + ag<<2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	aH = ag
	goto u
v:
	m.StepsLeft = b - 1
	Fn9351(m, d, p, k, g, e)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		z = c
		A = aH
		B = k
		C = g
		D = e
		E = o
		F = h
		G = d
		H = v
		I = l
		J = p
		L = t
		K = 2
		goto a
	}
	goto w
x:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(ah) < uint32(aI) {
		goto ah
	}
	s = aI
	aK = ah
ai:
	if s == 0 {
		goto d
	}
	bI = 4
	bJ = *(*int32)(unsafe.Add(a, uint32(d+bI)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+bI)))
	if s != 1 {
		goto aj
	}
	bP = j
	bQ = j
ak:
	bR = bQ << 2
	bS = ai + bR
	fG = int64(*(*uint32)(unsafe.Add(a, uint32(bR+bJ))))
	fH = int64(*(*uint32)(unsafe.Add(a, uint32(bS))))
	cs = fG + (fH + base.I64_extend_i32_u(bP))
	*(*uint32)(unsafe.Add(a, uint32(bS))) = uint32(cs)
	ak = base.B2i32(4294967295 < uint64(cs))
al:
	if uint32(aK) <= uint32(s) {
		aO = ak
		goto e
	}
	if ak == 0 {
		aO = ak
		goto e
	}
	al = ai + s<<2
	aN = s + 1
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	bi = fI + 1
	*(*uint32)(unsafe.Add(a, uint32(al))) = uint32(bi)
	if bi != 4294967296 {
		goto an
	}
	if uint32(aN) < uint32(aK) {
		al = al + 4
		aN = aN + 1
		goto am
	}
an:
	aO = base.B2i32(bi == 4294967296)
e:
	if aO == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	bU = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT + bU
	*(*int32)(unsafe.Add(a, uint32(ai+bT<<2))) = bU
d:
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	goto y
ah:
	bH = (aI - ah) << 2
	if bH != 0 {
		goto ao
	}
ap:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	s = aJ
	aK = aJ
	goto ai
ao:
	dO = *(*int32)(unsafe.Add(a, uint32(c+4)))
	base.MemoryFill(m, dO+ah<<2, int32(0), bH)
	goto ap
aj:
	T = ai
	aj = bJ
	bK = j
	bL = j
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = int64(*(*uint32)(unsafe.Add(a, uint32(aj))))
	fD = int64(*(*uint32)(unsafe.Add(a, uint32(T))))
	cp = fC + (fD + base.I64_extend_i32_u(bK))
	*(*uint32)(unsafe.Add(a, uint32(T))) = uint32(cp)
	bM = 4
	bN = T + bM
	fE = int64(*(*uint32)(unsafe.Add(a, uint32(aj+bM))))
	fF = int64(*(*uint32)(unsafe.Add(a, uint32(bN))))
	cq = 4294967295
	cr = fE + (fF + base.I64_extend_i32_u(base.B2i32(uint64(cq) < uint64(cp))))
	*(*uint32)(unsafe.Add(a, uint32(bN))) = uint32(cr)
	aL = base.B2i32(uint64(cq) < uint64(cr))
	bO = 8
	aM = bL + 2
	if s&-2 != aM {
		T = T + bO
		aj = aj + bO
		bK = aL
		bL = aM
		goto aq
	}
	if s&1 == 0 {
		ak = aL
		goto al
	}
	bP = aL
	bQ = aM
	goto ak
z:
	m.G0 = d + 16
	m.StepsLeft = b
	return
B:
	bV = 0
	dR = m.G1
	if dR == 2 {
		goto ar
	}
	bW = bV
as:
	dY = m.G1
	if dY == 2 {
		goto at
	}
	bX = bV
au:
	d5 = m.G1
	if d5 == 0 {
		goto av
	}
	a5 = bW
aw:
	d7 = m.G1
	bY = 0
	if base.B2i32(d7 == bY)|base.B2i32(bX == bY) != 0 {
		goto ax
	}
ay:
	ea = m.G1
	if ea == 0 {
		goto az
	}
aA:
	el = m.G1
	if el == 1 {
		z = c
		A = aX
		B = k
		C = aY
		D = aZ
		E = a0
		F = a1
		G = d
		H = a2
		I = a3
		J = a4
		L = bk
		K = 3
		goto a
	}
	goto C
ar:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	bW = dX
	goto as
aB:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bZ = 4
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + bZ
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = a5
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + bZ
	goto aA
at:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bX = d4
	goto au
av:
	d6 = m.G0
	w = d6 - 16
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 16883095
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 16858261
	*(*int32)(unsafe.Add(a, uint32(w))) = 16788918
	a5 = w
	goto aw
ax:
	m.StepsLeft = b - 1
	d8 = Fn9809(m, 18694048, 17011899, a5)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		goto aB
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	b0 = 0
	eo = m.G1
	if eo == 2 {
		goto aC
	}
	b1 = b0
aD:
	ev = m.G1
	if ev == 2 {
		goto aE
	}
	b2 = b0
aF:
	eC = m.G1
	if eC == 0 {
		goto aG
	}
	be = b1
aH:
	eE = m.G1
	b3 = 0
	if base.B2i32(eE == b3)|base.B2i32(b2 == b3) != 0 {
		goto aI
	}
aJ:
	eH = m.G1
	if eH == 0 {
		goto aK
	}
aL:
	eS = m.G1
	if eS == 1 {
		z = c
		A = a6
		B = k
		C = a7
		D = a8
		E = a9
		F = ba
		G = d
		H = bb
		I = bc
		J = bd
		L = bl
		K = 4
		goto a
	}
	goto G
aC:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	b1 = eu
	goto aD
aM:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	b4 = 4
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + b4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = be
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + b4
	goto aL
aE:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	b2 = eB
	goto aF
aG:
	eD = m.G0
	x = eD - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 190
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 16807585
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 16908724
	*(*int32)(unsafe.Add(a, uint32(x))) = 16962033
	be = x
	goto aH
aI:
	m.StepsLeft = b - 1
	eF = Fn9809(m, 18694048, 17011899, be)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		goto aM
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cg = 0
	eV = m.G1
	if eV == 2 {
		goto aN
	}
	ch = cg
aO:
	e2 = m.G1
	if e2 == 2 {
		goto aP
	}
	ci = cg
aQ:
	e9 = m.G1
	if e9 == 0 {
		goto aR
	}
	bf = ch
aS:
	fb = m.G1
	cj = 0
	if base.B2i32(fb == cj)|base.B2i32(ci == cj) != 0 {
		goto aT
	}
aU:
	fe = m.G1
	if fe == 0 {
		goto aV
	}
aW:
	fp = m.G1
	if fp == 1 {
		z = b5
		A = b6
		B = b7
		C = b8
		D = b9
		E = ca
		F = cb
		G = cc
		H = cd
		I = ce
		J = cf
		L = ct
		K = 5
		goto a
	}
	goto K
aN:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 4
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	ch = e1
	goto aO
aX:
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = 0
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	ck = 4
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj + ck
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = bf
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + ck
	goto aW
aP:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	ci = e8
	goto aQ
aR:
	fa = m.G0
	y = fa - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 220
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 16883095
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 16858261
	*(*int32)(unsafe.Add(a, uint32(y))) = 16788918
	bf = y
	goto aS
aT:
	m.StepsLeft = b - 1
	fc = Fn9809(m, 18694048, 17011899, bf)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		goto aX
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
