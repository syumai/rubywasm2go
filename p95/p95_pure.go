package p95

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p85"
	"math"
	"unsafe"
)

func Fn115(m *base.Module, l0 int32) int32 {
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
	aZ = base.B2i32(E == 25589584)
	if E == 25589584 {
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
	Fn5139(m, U, 25589584)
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
	cA = Fn127(m, x, X, W)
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
	cN = Fn5315(m, 134, y, ab)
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
	Fn5140(m, z, 25217607)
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
	Fn5099(m, ae, 25168946, 0)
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
	db = Fn9640(m, Q, ak)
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
	Fn5129(m, 25296024, S)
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
	dG = Fn5283(m)
	a = m.M
	c = m.StepsLeft
	aR = dG
	goto aY
aZ:
	m.StepsLeft = c - 1
	Fn5308(m, aR, R)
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
func Fn402(m *base.Module, l0 int32) int32 {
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
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	l = b1
	F = b6
	aV = b5
	G = b2
	aW = b3
	H = b4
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
	a0 = base.B2i32(J == 25603588)
	if J == 25603588 {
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
	Fn5139(m, I, 25603588)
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
	cp = Fn511(m, c)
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
	cu = Fn511(m, c)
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
	cy = Fn10915(m, X, 45, a9, Y)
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
	cT = Fn8698(m, aD, aa, aC)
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
	du = Fn8698(m, aK, ae, aJ)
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
	dJ = Fn10915(m, u, 43, bu, af)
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
	dS = Fn10915(m, O, P, bI, ah)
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
	eh = Fn8698(m, aQ, am, aP)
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
	ez = Fn10027(m, 25224801, 3)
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
	eF = Fn10915(m, p, an, bS, ao)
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
	eJ = Fn10915(m, n, 43, bU, e)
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
	Fn5140(m, V, 25261850)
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
func Fn494(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, de, df, dg, dh, di, x, dj, dk, dl, dm, dn, do, dp, dq, e int32
	var W, bm, bn, X, Y, h, t, dr, ds, dt, du, dv, dw, dx, i, dy int32
	var dz, aN, O, d, dA, dB, bo, bp, aO, an, v, dC, Z, bq, aP, aQ int32
	var aR, dD, br, dE, dF, bs, E, dG, bt, bu, dH, bv, y, aS, dI, dJ int32
	var bw, dK, aT, dL, F, dM, dN, dO, dP, u, dQ, dR, bx, by, aU, ao int32
	var ap, dS, aa, bz, aV, aW, aX, dT, dU, dV, bA, bB, dW, bC, bD, dX int32
	var bE, bF, bG, aq, c, ar, bH, J, dY, dZ, d0, ab, w, d1, bI, d2 int32
	var d3, d4, aY, d5, z, d6, d7, d8, G, d9, bJ, as, P, ea, bK, eb int32
	var K, ec, ed, ee, bL, bM, bN, bO, aZ, bP, bQ, bR, bS, bT, bU, bV int32
	var a0, ef, eg, bW, bX, bY, eh, bZ, ei, ej, ek, el, b0, b1, b2, a1 int32
	var em, at, en, eo, ep, eq, er, au, es, et, eu, f, b3, b4, ev, ew int32
	var ex, ey, ez, eA, eB, b5, eC, eD, b6, b7, av, b8, A, eE, eF, eG int32
	var a2, b9, ca, ac, cb, cc, a3, cd, ce, eH, cf, cg, a4, eI, ch, eJ int32
	var eK, ci, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, aw, eX int32
	var eY, eZ, e0, a5, a6, a7, e1, cj, e2, Q, ax, R, e3, e4, L, e5 int32
	var e6, e7, ck, cl, cm, cn, a8, co, cp, cq, cr, cs, ct, cu, a9, e8 int32
	var e9, cv, cw, cx, fa, cy, fb, fc, cz, fd, cA, ba, fe, ay, ff, fg int32
	var fh, fi, fj, az, fk, fl, fm, g, cB, cC, fn, fo, fp, fq, fr, fs int32
	var ft, cD, fu, fv, cE, cF, aA, cG, B, fw, fx, fy, bb, cH, cI, ad int32
	var cJ, cK, bc, cL, cM, fz, cN, cO, bd, fA, cP, fB, fC, cQ, fD, fE int32
	var fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, aB, fP, fQ, fR, fS, fT int32
	var fU, cR, ae, aC, fV, cS, cT, be, fW, fX, fY, bf, fZ, S, af, ag int32
	var ah, ai, aj, ak, f0, f1, f2, al, aD, aE, aF, aG, aH, aI, f3, f4 int32
	var f5, j, k, l, n, o, p, q, r, f6, f7, f8, f9, ga, gb, C int32
	var gc, gd, ge int32
	var gf, H, gg, I, N, gh, T, aJ, cU, cV, cW, cX, cY, cZ, bg, c0 float64
	var c1, bh, gi, bi, gj, c2, U, gk, V, aK, c3, c4, c5, c6, c7, c8 float64
	var bj, c9, da, bk, gl, bl, gm, db, aL, am, aM, s float64
	var dc, dd int64
	D = 0
	de = m.G1
	if de == 2 {
		goto l
	}
	e = l0
	W = D
	bm = D
	bn = D
	X = D
	H = float64(0)
	Y = D
	h = D
	t = D
m:
	dr = m.G1
	if dr == 2 {
		goto n
	}
	i = D
o:
	dy = m.G1
	if dy == 0 {
		goto p
	}
	O = bm
	d = bn
q:
	dA = m.G1
	if dA == 0 {
		goto r
	}
	aO = W
	an = O
	v = X
s:
	dC = m.G1
	if dC == 0 {
		goto t
	}
	aQ = aO
	aR = Y
u:
	dD = m.G1
	br = 0
	if base.B2i32(dD == br)|base.B2i32(i == br) != 0 {
		goto v
	}
w:
	dF = m.G1
	if dF == 0 {
		goto x
	}
	bs = aQ
	E = aR
y:
	dG = m.G1
	if dG == 0 {
		goto z
	}
	y = bs
	aS = an
A:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
	aT = aS
C:
	dL = m.G1
	if dL != 0 {
		goto D
	}
	F = base.B2i32(aT == 0)
E:
	dM = m.G1
	if dM == 0 {
		goto F
	}
	I = H
G:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
	u = e
I:
	dQ = m.G1
	if dQ == 0 {
		goto J
	}
	aU = y
	ao = F
	ap = v
K:
	dS = m.G1
	if dS == 0 {
		goto L
	}
	aW = aU
	aX = E
M:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
O:
	dV = m.G1
	if dV == 0 {
		goto P
	}
	bA = aW
	bB = aX
Q:
	dW = m.G1
	if dW == 0 {
		goto R
	}
	bF = bA
	bG = ao
S:
	aq = u
	c = bF
	ar = bG
	bH = ap
	N = I
	J = bB
T:
	dY = m.G1
	if dY == 0 {
		goto U
	}
	ab = bH
	w = t
V:
	d1 = m.G1
	if ab != 0 {
		goto W
	}
	bI = 1
X:
	if bI != 0 {
		goto Y
	}
	z = ab
Z:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(i == 5) != 0 {
		goto aa
	}
	G = h
ab:
	d9 = m.G1
	if d9 == 0 {
		goto ac
	}
	as = aq
	P = ar
ad:
	ea = m.G1
	if ea == 0 {
		goto ae
	}
	K = as
af:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(i == 6) != 0 {
		goto ag
	}
	T = N
ah:
	ee = m.G1
	if ee == 0 {
		goto ai
	}
	a1 = K
	bh = T
aj:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(i == 7) != 0 {
		goto ak
	}
al:
	a5 = a1
	a6 = P
	U = bh
	a7 = J
d:
	e1 = m.G1
	if e1 == 0 {
		goto am
	}
	Q = a5
	ax = a6
	R = a7
an:
	e3 = m.G1
	if e3 == 0 {
		goto ao
	}
	L = ax
ap:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(i == 8) != 0 {
		goto aq
	}
	V = U
ar:
	e7 = m.G1
	if e7 == 0 {
		goto as
	}
	ba = L
	bk = V
at:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(i == 9) != 0 {
		goto au
	}
av:
	fT = m.G1
	if fT == 0 {
		goto aw
	}
	cR = ba
ax:
	ae = cR
	aL = bk
	aC = R
e:
	fV = m.G1
	if fV == 0 {
		goto ay
	}
	be = Q
az:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(i == 10) != 0 {
		goto aA
	}
	bf = c
aB:
	fZ = m.G1
	if fZ == 0 {
		goto aC
	}
	S = be
	af = bf
	ag = ae
	ah = z
	am = aL
	ai = aC
	aj = G
	ak = w
b:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(i == 11) != 0 {
		goto aD
	}
aE:
	f2 = m.G1
	if f2 == 0 {
		goto aF
	}
	al = S
	aD = af
	aE = ag
	aF = ah
	aM = am
	aG = ai
	aH = aj
	aI = ak
c:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(i == 12) != 0 {
		goto aG
	}
aH:
	f5 = m.G1
	if f5 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 40
	di = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(x)))
	dk = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(x)+20))
	gf = *(*float64)(unsafe.Add(a, uint32(x)+24))
	dn = *(*int32)(unsafe.Add(a, uint32(x)+32))
	do = *(*int32)(unsafe.Add(a, uint32(x)+36))
	dp = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	e = dj
	W = dq
	bm = dp
	bn = dk
	X = dl
	H = gf
	Y = dm
	h = do
	t = dn
	goto m
a:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = r
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = o
	*(*float64)(unsafe.Add(a, uint32(C)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+36)) = p
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 40
	m.StepsLeft = b
	return 0
n:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	i = dx
	goto o
p:
	dz = m.G0
	aN = dz - 32
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+16)) = e
	O = base.B2i32(e == 0)
	d = aN
	goto q
r:
	if O != 0 {
		S = e
		af = W
		ag = O
		ah = X
		am = H
		ai = Y
		aj = h
		ak = t
		goto b
	}
	if e&3 != 0 {
		S = e
		af = W
		ag = O
		ah = X
		am = H
		ai = Y
		aj = h
		ak = t
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if dB&31 != 12 {
		S = e
		af = W
		ag = O
		ah = X
		am = H
		ai = Y
		aj = h
		ak = t
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bp = bo & -2
	aO = bp
	an = bp
	v = bo
	goto s
t:
	Z = aO
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = base.B2i32(Z == 25603588)
	if Z == 25603588 {
		bs = Z
		E = bq
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	if aP != 0 {
		Z = aP
		goto aJ
	}
	aQ = aP
	aR = bq
	goto u
v:
	m.StepsLeft = b - 1
	Fn5139(m, an, 25603588)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		j = e
		k = aQ
		l = an
		n = v
		s = H
		o = aR
		p = h
		q = t
		r = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bt = e + 20
	bu = v & 1
	if bu != 0 {
		goto aK
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = dH
aL:
	y = bv
	aS = bu
	goto A
aK:
	bv = bt
	goto aL
B:
	m.StepsLeft = b - 1
	dJ = Fn522(m, y)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dK = m.G1
	if dK == bw {
		j = e
		k = y
		l = aS
		n = v
		s = H
		o = E
		p = h
		q = t
		r = bw
		goto a
	}
	aT = dJ
	goto C
D:
	F = aT
	goto E
F:
	if F != 0 {
		aq = e
		c = y
		ar = F
		bH = v
		N = H
		J = E
		goto T
	}
	gg = *(*float64)(unsafe.Add(a, _consts[6]))
	I = gg
	goto G
H:
	m.StepsLeft = b - 1
	dO = Fn524(m, e, I)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = e
		k = y
		l = F
		n = v
		s = I
		o = E
		p = h
		q = t
		r = 2
		goto a
	}
	u = dO
	goto I
J:
	if u == 0 {
		al = u
		aD = y
		aE = F
		aF = v
		aM = I
		aG = E
		aH = h
		aI = t
		goto c
	}
	if u&3 != 0 {
		al = u
		aD = y
		aE = F
		aF = v
		aM = I
		aG = E
		aH = h
		aI = t
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if dR&31 != 12 {
		al = u
		aD = y
		aE = F
		aF = v
		aM = I
		aG = E
		aH = h
		aI = t
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(u)+16))
	by = bx & -2
	aU = by
	ao = by
	ap = bx
	goto K
L:
	aa = aU
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = base.B2i32(aa == 25603588)
	if aa == 25603588 {
		bA = aa
		bB = bz
		goto Q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	if aV != 0 {
		aa = aV
		goto aM
	}
	aW = aV
	aX = bz
	goto M
N:
	m.StepsLeft = b - 1
	Fn5139(m, ao, 25603588)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		j = u
		k = aW
		l = ao
		n = ap
		s = I
		o = aX
		p = h
		q = t
		r = 3
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bC = u + 20
	bD = ap & 1
	if bD == 0 {
		goto aN
	}
	bE = bC
aO:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	bF = bE
	bG = bD
	goto S
aN:
	dX = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = dX
	goto aO
U:
	dZ = *(*int32)(unsafe.Add(a, _consts[7]))
	d0 = *(*int32)(unsafe.Add(a, _consts[8]))
	ab = d0
	w = dZ
	goto V
W:
	bI = d1
	goto X
Y:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(i == 4) != 0 {
		goto aP
	}
	aY = ab
aQ:
	d5 = m.G1
	if d5 == 0 {
		goto aR
	}
aS:
	z = aY
	goto Z
aP:
	m.StepsLeft = b - 1
	d3 = Fn10027(m, 25242568, 5)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		j = aq
		k = c
		l = ar
		n = ab
		s = N
		o = J
		p = h
		q = w
		r = 4
		goto a
	}
	aY = d3
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, _consts[8])) = aY
	goto aS
aa:
	m.StepsLeft = b - 1
	d7 = Fn515(m, c)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		j = aq
		k = c
		l = ar
		n = z
		s = N
		o = J
		p = h
		q = w
		r = 5
		goto a
	}
	G = d7
	goto ab
ac:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bJ
	P = bJ & 128
	goto ad
ae:
	if P != 0 {
		a1 = as
		bh = N
		goto aj
	}
	bK = as & 4
	if bK != 0 {
		a5 = bK
		a6 = P
		U = N
		a7 = J
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = eb
	goto af
ag:
	m.StepsLeft = b - 1
	gh = Fn517(m, c)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		j = K
		k = c
		l = P
		n = z
		s = N
		o = J
		p = G
		q = w
		r = 6
		goto a
	}
	T = gh
	goto ah
ai:
	bL = d + 28
	bM = d + 24
	bN = d + 20
	aJ = base.F64_convert_i32_s(K)
	if uint32(K-538000001) < 3392967295 {
		goto f
	}
	if base.B2i32(base.F64_le(T, aJ) == 0)&base.F64_ne(T, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto f
	}
	bO = K << 2
	aZ = bO - 6884477
	if aZ < 0 {
		goto aT
	}
	bS = 146097
	bT = base.I32_div_u_s(aZ, bS)
	bU = aZ - bT*bS
	bV = bT
aU:
	dc = base.I64_extend_i32_u(bU|3) * 2939745
	a0 = base.I32_wrap_i64(dc)
	ef = base.B2i32(3598247879 < uint32(a0))
	*(*int32)(unsafe.Add(a, uint32(bL))) = base.I32_wrap_i64(int64(uint64(dc)>>32)) + bV*100 + ef
	eg = base.I32_div_u_s(a0, int32(11758980))
	bW = eg*2141 + 197913
	bX = int32(uint32(bW) >> 16)
	if 3598247879 < uint32(a0) {
		goto aV
	}
	bY = bX
aW:
	*(*int32)(unsafe.Add(a, uint32(bM))) = bY
	eh = base.I32_div_u_s(bW&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(bN))) = eh + 1
aX:
	ei = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(d)+24))
	el = *(*int32)(unsafe.Add(a, uint32(c)))
	b0 = el | 4
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	b1 = ek << 22
	b2 = b1 | ej<<17
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b2
	a5 = b2
	a6 = b1
	U = T
	a7 = b0
	goto d
f:
	if base.F64_gt(T, aJ) == 0 {
		goto aY
	}
	cV = aJ
aZ:
	cW = base.F64_add(cV, float64(1524))
	cX = float64(365.25)
	cY = base.F64_floor(base.F64_div(base.F64_add(cW, float64(-122.1)), cX))
	cZ = base.F64_sub(cW, base.F64_floor(base.F64_mul(cY, cX)))
	bg = base.F64_floor(base.F64_div(cZ, float64(30.6001)))
	bZ = base.F64_le(bg, float64(13))
	if bZ != 0 {
		goto a0
	}
	c0 = float64(-4715)
a1:
	*(*int32)(unsafe.Add(a, uint32(bL))) = base.I32_trunc_sat_f64_s(base.F64_add(cY, c0))
	if bZ != 0 {
		goto a2
	}
	c1 = float64(-13)
a3:
	*(*int32)(unsafe.Add(a, uint32(bM))) = base.I32_trunc_sat_f64_s(base.F64_add(bg, c1))
	*(*int32)(unsafe.Add(a, uint32(bN))) = base.I32_trunc_sat_f64_s(base.F64_sub(cZ, base.F64_floor(base.F64_mul(bg, float64(30.6001)))))
	goto aX
aT:
	bP = 6884476 - bO
	bQ = 146097
	bR = base.I32_div_u_s(bP, bQ)
	bU = bR*bQ - bP + 146096
	bV = bR ^ -1
	goto aU
aV:
	bY = bX - 12
	goto aW
aY:
	cU = base.F64_floor(base.F64_div(base.F64_add(aJ, float64(-1.86721625e+06)), float64(36524.25)))
	cV = base.F64_sub(base.F64_add(cU, base.F64_convert_i32_s(K+1)), base.F64_floor(base.F64_mul(cU, float64(0.25))))
	goto aZ
a0:
	c0 = float64(-4716)
	goto a1
a2:
	c1 = float64(-1)
	goto a3
ak:
	at = 0
	en = m.G1
	if en == 2 {
		goto a4
	}
	f = c
	b3 = at
	b4 = at
	bi = float64(0)
a5:
	ev = m.G1
	if ev == 2 {
		goto a6
	}
	b5 = at
a7:
	eC = m.G1
	if eC == 0 {
		goto a8
	}
	av = b3
	b8 = at
	A = b4
a9:
	eE = m.G1
	if eE == 0 {
		goto ba
	}
	a4 = av
bb:
	eI = m.G1
	ch = 0
	if base.B2i32(eI == ch)|base.B2i32(b5 == ch) != 0 {
		goto bc
	}
	c2 = bi
bd:
	eK = m.G1
	if eK == 0 {
		goto be
	}
g:
	eQ = m.G1
	if eQ == 0 {
		goto bf
	}
h:
	e0 = m.G1
	if e0 == 1 {
		j = a1
		k = c
		l = P
		n = z
		s = bh
		o = J
		p = G
		q = w
		r = 7
		goto a
	}
	goto al
a4:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 20
	er = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(au)))
	et = *(*int32)(unsafe.Add(a, uint32(au)+8))
	gi = *(*float64)(unsafe.Add(a, uint32(au)+12))
	eu = *(*int32)(unsafe.Add(a, uint32(au)+4))
	f = es
	b3 = eu
	b4 = et
	bi = gi
	goto a5
bg:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = 0
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = f
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = A
	*(*float64)(unsafe.Add(a, uint32(aw)+12)) = bi
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 20
	goto h
a6:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 4
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	b5 = eB
	goto a7
a8:
	eD = m.G0
	b6 = eD - 16
	m.G0 = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	av = b7
	b8 = b7 & 4
	A = b6
	goto a9
ba:
	if b8 != 0 {
		goto g
	}
	if av&2 != 0 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = av | 2
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	b9 = 63
	ca = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ac = a2&b9 - ca + int32(uint32(a2)>>12)&31*3600 + int32(uint32(a2)>>6)&b9*60
	cb = 86400
	if 86399 < uint32(ac) {
		goto bi
	}
	cc = ac
bj:
	if ac < 0 {
		goto bk
	}
	a3 = cc
bl:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = a3
	cd = a3
	ce = ca
bm:
	eH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cf = cd + ce
	if cf < 0 {
		goto bn
	}
	cg = base.B2i32(86399 < uint32(cf))
bo:
	a4 = eH + cg
	goto bb
bh:
	eF = *(*int32)(unsafe.Add(a, uint32(f)+28))
	eG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cd = eG
	ce = eF
	goto bm
bi:
	cc = ac - cb
	goto bj
bk:
	a3 = ac + cb
	goto bl
bn:
	cg = -1
	goto bo
bc:
	m.StepsLeft = b - 1
	gj = Fn520(m, f)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto bg
	}
	c2 = gj
	goto bd
be:
	ci = 4
	m.StepsLeft = b - 1
	Fn518(m, a4, c2, A+12, A+8, A+ci)
	a = m.M
	b = m.StepsLeft
	eL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = eM | ci
	eN = *(*int32)(unsafe.Add(a, uint32(f)+20))
	eO = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = eN&131071 | eO<<22 | eP<<17
	goto g
bf:
	m.G0 = A + 16
	goto h
am:
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Q = e2
	ax = cj & 128
	R = cj
	goto an
ao:
	if ax != 0 {
		ba = ax
		bk = U
		goto at
	}
	if R&4 != 0 {
		ae = Q
		aL = U
		aC = R
		goto e
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = e4
	goto ap
aq:
	m.StepsLeft = b - 1
	gk = Fn517(m, c)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		j = Q
		k = c
		l = L
		n = z
		s = U
		o = R
		p = G
		q = w
		r = 8
		goto a
	}
	V = gk
	goto ar
as:
	ck = d + 28
	cl = d + 24
	cm = d + 20
	aK = base.F64_convert_i32_s(L)
	if uint32(L-538000001) < 3392967295 {
		goto i
	}
	if base.B2i32(base.F64_le(V, aK) == 0)&base.F64_ne(V, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto i
	}
	cn = L << 2
	a8 = cn - 6884477
	if a8 < 0 {
		goto bp
	}
	cr = 146097
	cs = base.I32_div_u_s(a8, cr)
	ct = a8 - cs*cr
	cu = cs
bq:
	dd = base.I64_extend_i32_u(ct|3) * 2939745
	a9 = base.I32_wrap_i64(dd)
	e8 = base.B2i32(3598247879 < uint32(a9))
	*(*int32)(unsafe.Add(a, uint32(ck))) = base.I32_wrap_i64(int64(uint64(dd)>>32)) + cu*100 + e8
	e9 = base.I32_div_u_s(a9, int32(11758980))
	cv = e9*2141 + 197913
	cw = int32(uint32(cv) >> 16)
	if 3598247879 < uint32(a9) {
		goto br
	}
	cx = cw
bs:
	*(*int32)(unsafe.Add(a, uint32(cl))) = cx
	fa = base.I32_div_u_s(cv&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(cm))) = fa + 1
bt:
	fb = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	fd = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fd | 4
	cA = fc<<17 | cz<<22
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cA
	ae = cA
	aL = V
	aC = cz
	goto e
i:
	if base.F64_gt(V, aK) == 0 {
		goto bu
	}
	c4 = aK
bv:
	c5 = base.F64_add(c4, float64(1524))
	c6 = float64(365.25)
	c7 = base.F64_floor(base.F64_div(base.F64_add(c5, float64(-122.1)), c6))
	c8 = base.F64_sub(c5, base.F64_floor(base.F64_mul(c7, c6)))
	bj = base.F64_floor(base.F64_div(c8, float64(30.6001)))
	cy = base.F64_le(bj, float64(13))
	if cy != 0 {
		goto bw
	}
	c9 = float64(-4715)
bx:
	*(*int32)(unsafe.Add(a, uint32(ck))) = base.I32_trunc_sat_f64_s(base.F64_add(c7, c9))
	if cy != 0 {
		goto by
	}
	da = float64(-13)
bz:
	*(*int32)(unsafe.Add(a, uint32(cl))) = base.I32_trunc_sat_f64_s(base.F64_add(bj, da))
	*(*int32)(unsafe.Add(a, uint32(cm))) = base.I32_trunc_sat_f64_s(base.F64_sub(c8, base.F64_floor(base.F64_mul(bj, float64(30.6001)))))
	goto bt
bp:
	co = 6884476 - cn
	cp = 146097
	cq = base.I32_div_u_s(co, cp)
	ct = cq*cp - co + 146096
	cu = cq ^ -1
	goto bq
br:
	cx = cw - 12
	goto bs
bu:
	c3 = base.F64_floor(base.F64_div(base.F64_add(aK, float64(-1.86721625e+06)), float64(36524.25)))
	c4 = base.F64_sub(base.F64_add(c3, base.F64_convert_i32_s(L+1)), base.F64_floor(base.F64_mul(c3, float64(0.25))))
	goto bv
bw:
	c9 = float64(-4716)
	goto bx
by:
	da = float64(-1)
	goto bz
au:
	ay = 0
	ff = m.G1
	if ff == 2 {
		goto bA
	}
	g = c
	cB = ay
	cC = ay
	bl = float64(0)
bB:
	fn = m.G1
	if fn == 2 {
		goto bC
	}
	cD = ay
bD:
	fu = m.G1
	if fu == 0 {
		goto bE
	}
	aA = cB
	cG = ay
	B = cC
bF:
	fw = m.G1
	if fw == 0 {
		goto bG
	}
	bd = aA
bH:
	fA = m.G1
	cP = 0
	if base.B2i32(fA == cP)|base.B2i32(cD == cP) != 0 {
		goto bI
	}
	db = bl
bJ:
	fC = m.G1
	if fC == 0 {
		goto bK
	}
j:
	fI = m.G1
	if fI == 0 {
		goto bL
	}
k:
	fS = m.G1
	if fS == 1 {
		j = Q
		k = c
		l = ba
		n = z
		s = bk
		o = R
		p = G
		q = w
		r = 9
		goto a
	}
	goto av
bA:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 20
	fj = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(az)))
	fl = *(*int32)(unsafe.Add(a, uint32(az)+8))
	gl = *(*float64)(unsafe.Add(a, uint32(az)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(az)+4))
	g = fk
	cB = fm
	cC = fl
	bl = gl
	goto bB
bM:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = 0
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = g
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(aB)+12)) = bl
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 20
	goto k
bC:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cD = ft
	goto bD
bE:
	fv = m.G0
	cE = fv - 16
	m.G0 = cE
	cF = *(*int32)(unsafe.Add(a, uint32(g)))
	aA = cF
	cG = cF & 4
	B = cE
	goto bF
bG:
	if cG != 0 {
		goto j
	}
	if aA&2 != 0 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aA | 2
	bb = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cH = 63
	cI = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ad = bb&cH - cI + int32(uint32(bb)>>12)&31*3600 + int32(uint32(bb)>>6)&cH*60
	cJ = 86400
	if 86399 < uint32(ad) {
		goto bO
	}
	cK = ad
bP:
	if ad < 0 {
		goto bQ
	}
	bc = cK
bR:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bc
	cL = bc
	cM = cI
bS:
	fz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cN = cL + cM
	if cN < 0 {
		goto bT
	}
	cO = base.B2i32(86399 < uint32(cN))
bU:
	bd = fz + cO
	goto bH
bN:
	fx = *(*int32)(unsafe.Add(a, uint32(g)+28))
	fy = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cL = fy
	cM = fx
	goto bS
bO:
	cK = ad - cJ
	goto bP
bQ:
	bc = ad + cJ
	goto bR
bT:
	cO = -1
	goto bU
bI:
	m.StepsLeft = b - 1
	gm = Fn520(m, g)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		goto bM
	}
	db = gm
	goto bJ
bK:
	cQ = 4
	m.StepsLeft = b - 1
	Fn518(m, bd, db, B+12, B+8, B+cQ)
	a = m.M
	b = m.StepsLeft
	fD = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = fE | cQ
	fF = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = fF&131071 | fG<<22 | fH<<17
	goto j
bL:
	m.G0 = B + 16
	goto k
aw:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cR = fU
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	cS = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = int32(uint32(ae)>>16)&62 | cS
	cT = int32(uint32(Q)>>21)&30 | cS
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cT
	be = cT
	goto az
aA:
	m.StepsLeft = b - 1
	fX = Fn10915(m, w, z, 3, d)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		j = be
		k = c
		l = ae
		n = z
		s = aL
		o = aC
		p = G
		q = w
		r = 10
		goto a
	}
	bf = fX
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d + 16
	m.G0 = d + 32
	m.StepsLeft = b
	return bf
aD:
	m.StepsLeft = b - 1
	Fn5140(m, S, 25261850)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		j = S
		k = af
		l = ag
		n = ah
		s = am
		o = ai
		p = aj
		q = ak
		r = 11
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = b - 1
	Fn5140(m, al, 25261850)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		j = al
		k = aD
		l = aE
		n = aF
		s = aM
		o = aG
		p = aH
		q = aI
		r = 12
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bF = Fn1464(m, b)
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
	bO = Fn12767(m, Y)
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
	bN = Fn12773(m, W, Y)
	a = m.M
	d = m.StepsLeft
	u = bN
	goto ak
r:
	aM = bW
	goto s
u:
	m.StepsLeft = d - 1
	bY = Fn1464(m, b)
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
	b6 = Fn1464(m, b)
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
	ck = Fn12767(m, am)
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
	cj = Fn12773(m, ak, am)
	a = m.M
	d = m.StepsLeft
	z = cj
	goto ar
M:
	a6 = 0
	m.StepsLeft = d - 1
	cr = Fn1099(m, b, c, a6, a6)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 25279671
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25370092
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
func Fn1116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	c2 = base.B2i32(ah == 25647480)
	if ah == 25647480 {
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
	Fn5139(m, N, 25647480)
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
	fr = *(*int32)(unsafe.Add(a, _consts[9]))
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
	fM = Fn4623(m, V)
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
	fP = Fn4630(m, bP)
	a = m.M
	b = m.StepsLeft
	bQ = fP
	goto bn
bo:
	m.StepsLeft = b - 1
	fR = Fn9590(m, V, bQ, bK, 0, 2)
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
	gr = Fn4623(m, W)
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
	gu = Fn4630(m, b0)
	a = m.M
	b = m.StepsLeft
	b1 = gu
	goto bE
bF:
	m.StepsLeft = b - 1
	gw = Fn9590(m, W, b1, bV, 0, 2)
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
	g6 = Fn4623(m, Y)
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
	g9 = Fn4630(m, ca)
	a = m.M
	b = m.StepsLeft
	cb = g9
	goto bV
bW:
	m.StepsLeft = b - 1
	hb = Fn9590(m, Y, cb, b5, 0, 2)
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
	hJ = Fn7699(m, O, 5, 25251021, 3377)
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
	in = Fn7699(m, P, 5, 25251021, 3377)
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
	is = Fn9659(m, bi, an)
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
	Fn5099(m, bk, 25258388, 0)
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
	Fn5099(m, cm, 25221314, 0)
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
	i9 = Fn7699(m, Q, 5, 25251021, 3377)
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
	je = Fn9659(m, bq, ar)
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
	Fn5099(m, bs, 25258388, 0)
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
	Fn5099(m, cs, 25221314, 0)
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
	jE = Fn7484(m, d)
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
	jI = Fn302(m, S, H, J, F, K, L, as, R)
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
	jM = Fn829(m, j, by)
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
	Fn5140(m, e, 25215435)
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
	Fn5129(m, 25281270, eo)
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
	ke = Fn5143(m, aM)
	a = m.M
	b = m.StepsLeft
	cy = ke
	goto dn
do:
	m.StepsLeft = b - 1
	Fn5142(m, aM, cy, cw)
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
	Fn5129(m, 25281270, ew)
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
	kP = Fn5143(m, aW)
	a = m.M
	b = m.StepsLeft
	cD = kP
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn5142(m, aW, cD, cB)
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
	Fn5129(m, 25281270, eE)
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
	lq = Fn5143(m, a6)
	a = m.M
	b = m.StepsLeft
	cI = lq
	goto dZ
d0:
	m.StepsLeft = b - 1
	Fn5142(m, a6, cI, cG)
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
	lG = *(*int32)(unsafe.Add(a, _consts[10]))
	bD = lG
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5099(m, bD, 25178505, 0)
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
	lM = *(*int32)(unsafe.Add(a, _consts[10]))
	cV = lM
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn5099(m, cV, 25209015, bE)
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
func Fn1243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var C, aK, aL, aM, aN, aO, n, aP, aQ, aR, aS, aT, aU, aV, aW, b int32
	var k, f, z, ac, P, Q, E, aX, aY, aZ, a0, a1, a2, a3, l, a4 int32
	var a5, F, a6, ad, a7, a8, e, a9, ae, ba, af, bb, bc, G, R, bd int32
	var be, ag, bf, g, bg, ah, ai, bh, aj, ak, bi, bj, H, S, bk, bl int32
	var bm, h, bn, al, bo, bp, am, T, bq, br, bs, x, bt, bu, I, bv int32
	var an, bw, bx, i, by, ao, bz, bA, bB, J, bC, bD, bE, c, bF, ap int32
	var aq, bG, bH, bI, bJ, D, bK, ar, bL, bM, bN, U, bO, V, bP, bQ int32
	var K, bR, bS, bT, j, bU, as, bV, bW, at, au, av, L, bX, bY, aw int32
	var W, bZ, b0, b1, X, b2, b3, b4, N, b5, o, p, q, r, s, t int32
	var b6, b7, b8, b9, ca, cb, u, cc, cd, ce int32
	var ax, cf, cg, Y, y, ay, ch, az, Z, aA, ci, aB, aa, aC, cj, aD int64
	var O, aE, ck, aF, ab, aG, cl, cm, aH, aI, A, B, aJ, cn, co, cp int64
	var v, w int64
	C = 0
	ax = 0
	aK = m.G1
	if aK == 2 {
		goto b
	}
	b = l0
	k = l1
	f = l2
	z = l3
	ac = C
	P = C
	Q = C
	E = C
	Y = ax
	y = ax
c:
	aX = m.G1
	if aX == 2 {
		goto d
	}
	l = C
e:
	a4 = m.G1
	if a4 == 0 {
		goto f
	}
	F = ac
g:
	a6 = m.G1
	ad = 0
	if base.B2i32(a6 == ad)|base.B2i32(l == ad) != 0 {
		goto h
	}
	e = Q
i:
	a9 = m.G1
	if a9 == 0 {
		goto j
	}
	G = F
	R = P
	Z = Y
k:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
	g = G
m:
	bg = m.G1
	if bg == 0 {
		goto n
	}
	H = R
	S = E
	aa = Z
o:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(l == 2) != 0 {
		goto p
	}
	h = H
q:
	bn = m.G1
	if bn == 0 {
		goto r
	}
	T = S
	O = aa
s:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(l == 3) != 0 {
		goto t
	}
	x = T
u:
	bt = m.G1
	if bt == 0 {
		goto v
	}
	I = g
w:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(l == 4) != 0 {
		goto x
	}
	i = h
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	J = I
	ab = O
A:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(l == 5) != 0 {
		goto B
	}
	c = J
C:
	bF = m.G1
	if bF == 0 {
		goto D
	}
	D = i
	A = ab
	B = y
E:
	bK = m.G1
	if D != 0 {
		goto F
	}
	ar = 1
G:
	if ar != 0 {
		goto H
	}
	V = D
I:
	bP = m.G1
	if bP == 0 {
		goto J
	}
	K = k
K:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(l == 7) != 0 {
		goto L
	}
	j = V
M:
	bU = m.G1
	if bU == 0 {
		goto N
	}
	au = K
O:
	av = au
	L = j
P:
	bX = m.G1
	if bX == 0 {
		goto Q
	}
	W = av
R:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(l == 8) != 0 {
		goto S
	}
	X = W
T:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(l == 9) != 0 {
		goto U
	}
	N = b
V:
	b5 = m.G1
	if b5 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 48
	aO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+28))
	cf = *(*int64)(unsafe.Add(a, uint32(n)+32))
	cg = *(*int64)(unsafe.Add(a, uint32(n)+40))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b = aP
	k = aW
	f = aQ
	z = aR
	ac = aS
	P = aT
	Q = aU
	E = aV
	Y = cf
	y = cg
	goto c
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = t
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(u)+40)) = w
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 48
	m.StepsLeft = d
	return 0
d:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	l = a3
	goto e
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	F = a5
	goto g
h:
	m.StepsLeft = d - 1
	a7 = Fn7443(m, F, 48, 28, 4)
	a = m.M
	d = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		o = k
		p = F
		q = P
		r = Q
		s = E
		v = Y
		w = y
		t = 0
		goto a
	}
	e = a7
	goto i
j:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = ay
	*(*int64)(unsafe.Add(a, uint32(e+12))) = ay
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 12288
	ch = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = ch
	az = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 42
	ae = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ae + 1
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	af = ba << 15
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af | bb&32767
	bc = *(*int32)(unsafe.Add(a, uint32(b)+204))
	G = bc
	R = af
	Z = az
	goto k
l:
	m.StepsLeft = d - 1
	be = Fn7443(m, G, 43, 36, 4)
	a = m.M
	d = m.StepsLeft
	ag = 1
	bf = m.G1
	if bf == ag {
		o = k
		p = G
		q = R
		r = e
		s = E
		v = Z
		w = y
		t = ag
		goto a
	}
	g = be
	goto m
n:
	aA = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = aA
	*(*int64)(unsafe.Add(a, uint32(g+12))) = aA
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 11008
	ci = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = ci
	aB = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = aB
	ah = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ah + ai
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ai
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ah
	ak = bh << 15
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ak | bi&32767
	bj = *(*int32)(unsafe.Add(a, uint32(b)+204))
	H = bj
	S = ak
	aa = aB
	goto o
p:
	m.StepsLeft = d - 1
	bl = Fn7443(m, H, 48, 28, 4)
	a = m.M
	d = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		o = k
		p = g
		q = H
		r = e
		s = S
		v = aa
		w = y
		t = 2
		goto a
	}
	h = bl
	goto q
r:
	aC = 0
	*(*int64)(unsafe.Add(a, uint32(h+4))) = aC
	*(*int64)(unsafe.Add(a, uint32(h+12))) = aC
	*(*int32)(unsafe.Add(a, uint32(h+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = 12288
	cj = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = cj
	aD = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 134
	al = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = al + 1
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	am = bo&32767 | bp<<15
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	T = am
	O = aD
	goto s
t:
	m.StepsLeft = d - 1
	br = Fn1224(m, b, g, h)
	a = m.M
	d = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		o = k
		p = g
		q = h
		r = e
		s = T
		v = O
		w = y
		t = 3
		goto a
	}
	x = br
	goto u
v:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+204))
	I = bu
	goto w
x:
	an = 4
	m.StepsLeft = d - 1
	bw = Fn7443(m, I, 48, 28, an)
	a = m.M
	d = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		o = k
		p = I
		q = h
		r = e
		s = x
		v = O
		w = y
		t = an
		goto a
	}
	i = bw
	goto y
z:
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = aE
	*(*int64)(unsafe.Add(a, uint32(i+12))) = aE
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 12288
	ck = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = ck
	aF = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 38
	ao = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ao + 1
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bz&32767 | bA<<15
	bB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	J = bB
	ab = aF
	goto A
B:
	m.StepsLeft = d - 1
	bD = Fn7443(m, J, 79, 52, 4)
	a = m.M
	d = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		o = k
		p = J
		q = i
		r = e
		s = x
		v = ab
		w = y
		t = 5
		goto a
	}
	c = bD
	goto C
D:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aG
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aG
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 20224
	cl = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cm
	ap = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ap + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ap
	bG = *(*int32)(unsafe.Add(a, uint32(z)))
	aH = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aH
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bH&32767 | bG<<15
	aI = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aI
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	bJ = bI & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bJ)
	D = base.B2i32(k == aq)
	A = aH
	B = aI
	goto E
F:
	ar = bK
	goto G
H:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(l == 6) != 0 {
		goto X
	}
	U = D
Y:
	bO = m.G1
	if bO == 0 {
		av = k
		L = U
		goto P
	}
	V = U
	goto I
X:
	m.StepsLeft = d - 1
	bM = Fn1338(m, b, k, e, z)
	a = m.M
	d = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		o = k
		p = c
		q = D
		r = e
		s = x
		v = A
		w = B
		t = 6
		goto a
	}
	U = bM
	goto Y
J:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	K = bQ
	goto K
L:
	m.StepsLeft = d - 1
	bS = Fn7443(m, K, 78, 44, 4)
	a = m.M
	d = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		o = K
		p = c
		q = V
		r = e
		s = x
		v = A
		w = B
		t = 7
		goto a
	}
	j = bS
	goto M
N:
	aJ = 0
	*(*int64)(unsafe.Add(a, uint32(j+4))) = aJ
	*(*int64)(unsafe.Add(a, uint32(j+12))) = aJ
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = 19968
	cn = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = co
	as = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = as + 1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = as
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	at = bV&32767 | bW<<15
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = A
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = B
	au = at
	goto O
Q:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	aw = bY | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(aw)
	W = aw
	goto R
S:
	m.StepsLeft = d - 1
	b0 = Fn1240(m, b, x, f)
	a = m.M
	d = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		o = W
		p = c
		q = L
		r = e
		s = x
		v = A
		w = B
		t = 8
		goto a
	}
	X = b0
	goto T
U:
	m.StepsLeft = d - 1
	b3 = Fn1241(m, b, L, X, z)
	a = m.M
	d = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		o = X
		p = c
		q = L
		r = e
		s = x
		v = A
		w = B
		t = 9
		goto a
	}
	N = b3
	goto V
W:
	if N != 0 {
		goto Z
	}
aa:
	m.StepsLeft = d
	return c
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	cp = *(*int64)(unsafe.Add(a, uint32(N)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cp
	goto aa
}
func Fn1323(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, do, dp, dq, dr, ds, u, dt, du, dv, dw, dx, dy, dz, d, c int32
	var bQ, bR, bS, A, bT, dA, dB, dC, dD, dE, dF, dG, k, dH, dI, bU int32
	var bV, bW, U, B, l, g, dJ, bX, dK, bY, aJ, V, dL, aK, dM, dN int32
	var bZ, aL, b0, b1, b2, C, b3, b4, b5, dO, b6, aM, b7, b8, b9, ca int32
	var aN, aO, cb, aP, dP, W, D, cc, dQ, aQ, cd, dR, ce, cf, dS, aR int32
	var cg, dT, ch, aS, dU, ci, cj, dV, dW, aT, X, aU, aV, dX, ck, cl int32
	var aW, aX, aY, Y, cm, dY, cn, dZ, d0, E, F, co, d1, aZ, cp, d2 int32
	var cq, cr, cs, d3, a0, ct, d4, cu, a1, G, cv, cw, a2, d5, cx, Z int32
	var d6, a3, H, d7, a4, cy, d8, d9, a5, cz, ea, eb, a6, cA, ec, ed int32
	var cB, aa, ee, a7, I, ef, cC, eg, eh, a8, ei, ab, ej, ac, a9, ba int32
	var bb, ad, ek, cD, cE, el, em, en, eo, ep, ae, eq, er, es, et, af int32
	var bc, bd, cF, eu, ev, ew, ex, ey, ez, eA, cG, eB, eC, be, eD, cH int32
	var eE, eF, cI, eG, eH, eI, eJ, eK, eL, eM, ag, eN, eO, eP, cJ, eQ int32
	var bf, eR, eS, eT, ah, ai, aj, ak, eU, bg, eV, eW, cK, eX, eY, eZ int32
	var al, bh, bi, J, K, e0, e1, cL, L, f, e2, N, e3, e4, e5, am int32
	var e6, cM, e7, e8, x, O, an, e9, cN, ao, fa, fb, fc, bj, fd, fe int32
	var cO, ap, bk, cP, ff, cQ, cR, cS, cT, cU, cV, bl, bm, fg, bn, fh int32
	var bo, aq, ar, y, fi, as, fj, fk, fl, j, fm, fn, cW, fo, fp, P int32
	var z, at, au, fq, cX, av, fr, fs, ft, bp, fu, fv, cY, bq, aw, cZ int32
	var fw, h, e, br, bs, ax, ay, fx, az, bt, bu, fy, c0, c1, bv, bw int32
	var bx, aA, c2, fz, c3, fA, fB, Q, R, c4, fC, by, c5, fD, c6, c7 int32
	var c8, fE, bz, c9, fF, da, bA, aB, fG, db, aC, fH, bB, S, fI, bC int32
	var dc, fJ, fK, bD, dd, fL, fM, bE, de, fN, fO, df, aD, fP, bF, T int32
	var fQ, dg, fR, fS, bG, fT, aE, fU, aF, bH, bI, fV, dh, fW, fX, fY int32
	var fZ, f0, aG, f1, f2, f3, f4, aH, bJ, bK, di, f5, f6, f7, f8, f9 int32
	var ga, gb, dj, gc, gd, bL, ge, dk, gf, gg, dl, gh, gi, gj, gk, gl int32
	var gm, gn, aI, gp, gq, gr, dm, gs, bM, gt, gu, gv, bN, bO, bP, gw int32
	var dn, gx, gy, gz, gA, gB, i, gC, n, o, p, q, r, s, t, gD int32
	var gE, gF, gG, gH, gI, v, gJ, gK, gL int32
	_ = gx
	w = 0
	do = m.G1
	if do == 2 {
		goto A
	}
	d = l0
	c = l1
	bQ = w
	bR = w
	bS = w
	A = w
	bT = w
B:
	dA = m.G1
	if dA == 2 {
		goto C
	}
	k = w
D:
	dH = m.G1
	if dH == 0 {
		goto E
	}
	U = bQ
	B = bR
	l = bS
	g = bT
F:
	dJ = m.G1
	if dJ == 0 {
		goto G
	}
	aJ = U
	V = B
H:
	dL = m.G1
	if dL == 0 {
		goto I
	}
	ac = c
	a9 = aJ
	ba = V
	bb = l
	ad = A
J:
	ek = m.G1
	cD = 0
	if base.B2i32(ek == cD)|base.B2i32(k == cD) != 0 {
		goto K
	}
	bf = ac
L:
	eR = m.G1
	if eR == 0 {
		goto M
	}
	ah = bf
	ai = a9
	aj = ba
	ak = bb
N:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(k == 1) != 0 {
		goto O
	}
	cK = ah
P:
	eX = m.G1
	if eX == 0 {
		goto Q
	}
	al = cK
	bh = ai
	bi = aj
	J = ak
	K = ad
l:
	e0 = m.G1
	if e0 == 0 {
		goto R
	}
	L = bh
	f = bi
S:
	e2 = m.G1
	if e2 == 0 {
		goto T
	}
	N = al
U:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(k == 2) != 0 {
		goto V
	}
W:
	e5 = m.G1
	if e5 == 0 {
		cU = N
		cV = L
		bl = J
		bm = K
		goto X
	}
	am = N
Y:
	e6 = m.G1
	if e6 == 0 {
		goto Z
	}
	x = L
	O = J
	an = K
aa:
	e9 = m.G1
	if e9 == 0 {
		goto ab
	}
	ao = an
ac:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(k == 3) != 0 {
		goto ad
	}
	bj = O
ae:
	fd = m.G1
	if fd == 0 {
		goto af
	}
	cO = x
ag:
	ap = cO
	bk = bj
	cP = ao
ah:
	ff = m.G1
	if ff == 0 {
		goto ai
	}
	cS = ap
	cT = cP
aj:
	cU = am
	cV = cS
	bl = bk
	bm = cT
X:
	fg = m.G1
	if fg == 0 {
		goto ak
	}
	aq = cU
	ar = cV
	y = f
al:
	fi = m.G1
	if fi == 0 {
		goto am
	}
	as = aq
an:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(k == 4) != 0 {
		goto ao
	}
ap:
	fl = m.G1
	if fl == 0 {
		i = y
		goto a
	}
	j = as
aq:
	fm = m.G1
	if fm == 0 {
		goto ar
	}
	P = d
	z = ar
	at = bl
	au = bm
as:
	fq = m.G1
	if fq == 0 {
		goto at
	}
	av = au
au:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(k == 5) != 0 {
		goto av
	}
	bp = P
aw:
	fu = m.G1
	if fu == 0 {
		goto ax
	}
	cY = z
ay:
	bq = bp
	aw = cY
	cZ = av
az:
	fw = m.G1
	if fw == 0 {
		goto aA
	}
	h = bq
	e = j
	br = aw
	bs = y
	ax = at
	ay = cZ
m:
	fx = m.G1
	if fx == 0 {
		goto aB
	}
	aF = e
	bH = br
	bI = bs
aC:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(k == 6) != 0 {
		goto aD
	}
	bM = aF
aE:
	gt = m.G1
	if gt == 0 {
		goto aF
	}
	bN = bM
	bO = bH
	bP = bI
aG:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(k == 7) != 0 {
		goto aH
	}
aI:
	gz = m.G1
	if gz == 0 {
		goto aJ
	}
aK:
	i = bP
a:
	gC = m.G1
	if gC == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 28
	ds = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(u)))
	du = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(u)+24))
	dz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = dt
	c = dz
	bQ = du
	bR = dv
	bS = dw
	A = dx
	bT = dy
	goto B
b:
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = t
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 4
	gI = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = g
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 28
	m.StepsLeft = b
	return 0
C:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	k = dG
	goto D
E:
	dI = m.G0
	bU = dI + -64
	m.G0 = bU
	bV = *(*int32)(unsafe.Add(a, uint32(d)+128))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	U = base.B2i32(uint32(bW) < 2)
	B = bV
	l = bW
	g = bU
	goto F
G:
	if U != 0 {
		h = d
		e = c
		br = U
		bs = B
		ax = l
		ay = A
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dK = base.B2i32(bX == 0)
	if bX == 0 {
		h = d
		e = c
		br = dK
		bs = B
		ax = l
		ay = A
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	aJ = base.B2i32(uint32(bY) < 2)
	V = bY
	goto H
I:
	if aJ != 0 {
		C = A
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dM = base.B2i32(aK <= 0)
	if aK <= 0 {
		C = dM
		goto n
	}
	dN = *(*int32)(unsafe.Add(a, uint32(V)))
	bZ = aK
	aL = dN
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aL)))
	b1 = base.B2i32(b0 == c)
	if b0 == c {
		cv = l
		cw = b1
		goto o
	}
	b2 = bZ - 1
	if b2 != 0 {
		bZ = b2
		aL = aL + 4
		goto aM
	}
	C = b1
n:
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b4 = 0
	b5 = base.B2i32(b3 <= b4)
	if b5 == b4 {
		goto aN
	}
	aN = b5
	aO = l
aO:
	cb = *(*int32)(unsafe.Add(a, uint32(d+128)))
	aP = *(*int32)(unsafe.Add(a, uint32(cb+4)))
	if 2 <= uint32(aP) {
		goto aP
	}
	ci = aP
aQ:
	cj = 0
	if ci != 1 {
		aT = cj
		goto c
	}
	if uint32(c) < 3904 {
		goto p
	}
	if c&14 != 0 {
		goto p
	}
	if 4294967285 < uint32(int32(uint32(c)>>4)-253) {
		aT = cj
		goto c
	}
p:
	dV = *(*int32)(unsafe.Add(a, uint32(d+236)))
	m.StepsLeft = b - 1
	dW = Fn6833(m, c, dV)
	a = m.M
	b = m.StepsLeft
	X = dW
q:
	if X != 0 {
		al = c
		bh = X
		bi = aN
		J = aO
		K = C
		goto l
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, uint32(d)+128))
	dX = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(aV)))
	cl = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if cl == aU {
		goto aR
	}
	aW = ck
	aX = dX
	aY = cl
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if 2 <= uint32(Y) {
		goto aT
	}
	if Y != 1 {
		E = aW
		F = aY
		goto d
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+236))
	m.StepsLeft = b - 1
	d0 = Fn8041(m, d, c, dZ)
	a = m.M
	b = m.StepsLeft
	G = d0
e:
	if G != 0 {
		al = c
		bh = G
		bi = aN
		J = aO
		K = C
		goto l
	}
	i = 1
	goto a
o:
	a2 = 1
	if c == 3889 {
		i = a2
		goto a
	}
	d5 = base.B2i32(uint32(c) < 175)
	if uint32(c) < 175 {
		ab = d5
		goto f
	}
	cx = c & 14
	if cx != 0 {
		ab = cx
		goto f
	}
	Z = 0
	d6 = m.G0
	a3 = d6 - 16
	if 174 < uint32(c) {
		goto aU
	}
	H = c
aV:
	if H == 0 {
		a7 = Z
		goto r
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(d7) <= uint32(H) {
		a7 = Z
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = a4
	cy = a4 + 20
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+16))))
	if d8&1 == 0 {
		goto aW
	}
	a5 = cy
aX:
	cz = int32(uint32(H) >> 9)
	ea = *(*int32)(unsafe.Add(a, uint32(a5)))
	if uint32(ea) <= uint32(cz) {
		aa = Z
		goto s
	}
	eb = *(*int32)(unsafe.Add(a, uint32(a5+4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(eb+cz<<2)))
	if a6 == 0 {
		aa = Z
		goto s
	}
	cA = a6 + 20
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(a6+16))))
	if ec&1 == 0 {
		goto aY
	}
	cB = cA
aZ:
	aa = cB + H&511<<3 + 8
s:
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a3 + 12
	if aa == 0 {
		goto a0
	}
	ee = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	a7 = ee
r:
	I = a7
a1:
	ef = base.B2i32(I == 0)
	if I == 0 {
		ab = ef
		goto f
	}
	cC = I + 16
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if eg&32 != 0 {
		goto a2
	}
	a8 = cC
a3:
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if ei == 95 {
		i = a2
		goto a
	}
	ab = a8
f:
	ej = *(*int32)(unsafe.Add(a, uint32(d)+156))
	ac = ej
	a9 = ab
	ba = a2
	bb = cv
	ad = cw
	goto J
aN:
	dO = *(*int32)(unsafe.Add(a, uint32(l)))
	b6 = b3
	aM = dO
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(aM)))
	b8 = base.B2i32(b7 == c)
	if b7 == c {
		cv = b8
		cw = C
		goto o
	}
	b9 = aM + 4
	ca = b6 - 1
	if ca != 0 {
		b6 = ca
		aM = b9
		goto a4
	}
	aN = b9
	aO = b8
	goto aO
c:
	X = aT
	goto q
a5:
	aT = 1
	goto c
aP:
	dP = *(*int32)(unsafe.Add(a, uint32(cb)))
	W = aP
	D = dP
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(D) < 2 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if cc <= 0 {
		goto t
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	aQ = dQ
	cd = cc
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if c == dR {
		goto a8
	}
	ce = cd - 1
	if ce != 0 {
		aQ = aQ + 4
		cd = ce
		goto a7
	}
t:
	cf = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if 0 < cf {
		goto a9
	}
ba:
	aS = *(*int32)(unsafe.Add(a, uint32(W+12)))
	dU = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if 1 < uint32(aS) {
		W = aS
		D = dU
		goto a6
	}
	ci = aS
	goto aQ
a8:
	X = 1
	goto q
a9:
	dS = *(*int32)(unsafe.Add(a, uint32(W)))
	aR = 0
	cg = cf
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aR+dS)))
	if dT == c {
		goto a5
	}
	ch = cg - 1
	if ch != 0 {
		aR = aR + 4
		cg = ch
		goto bb
	}
	goto ba
d:
	if uint32(E) < 2 {
		goto u
	}
	co = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if co <= 0 {
		goto u
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(E)))
	aZ = d1
	cp = co
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if c == d2 {
		goto bd
	}
	cq = cp - 1
	if cq != 0 {
		aZ = aZ + 4
		cp = cq
		goto bc
	}
u:
	cr = 0
	if uint32(F) < 2 {
		a1 = cr
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cs <= 0 {
		a1 = cr
		goto g
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(F)))
	a0 = 0
	ct = cs
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(a0+d3)))
	if d4 == c {
		goto bf
	}
	cu = ct - 1
	if cu != 0 {
		a0 = a0 + 4
		ct = cu
		goto be
	}
	G = 0
	goto e
aR:
	E = ck
	F = aU
	goto d
aT:
	cm = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if aX != 0 {
		goto bg
	}
	cn = 0
bh:
	if Y != 0 {
		aW = cm
		aX = cn
		aY = Y
		goto aS
	}
	E = cm
	F = aU
	goto d
bg:
	dY = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	cn = dY
	goto bh
bd:
	G = 1
	goto e
g:
	G = a1
	goto e
bf:
	a1 = 1
	goto g
aU:
	H = int32(uint32(c) >> 4)
	goto aV
aW:
	d9 = *(*int32)(unsafe.Add(a, uint32(cy)))
	a5 = d9
	goto aX
aY:
	ed = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = ed
	goto aZ
a0:
	I = 0
	goto a1
a2:
	eh = *(*int32)(unsafe.Add(a, uint32(cC)))
	a8 = eh
	goto a3
K:
	cE = 0
	el = m.G1
	if el == 2 {
		goto bi
	}
	af = 25268150
	bc = 24
	bd = ac
	cF = cE
bj:
	eu = m.G1
	if eu == 2 {
		goto bk
	}
	cG = cE
bl:
	eB = m.G1
	if eB == 0 {
		goto bm
	}
	be = cF
bn:
	eD = m.G1
	cH = 0
	if base.B2i32(eD == cH)|base.B2i32(cG == cH) != 0 {
		goto bo
	}
	cI = af
bp:
	eG = m.G1
	if eG == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	eQ = m.G1
	if eQ == 1 {
		n = d
		o = ac
		p = a9
		q = ba
		r = bb
		s = ad
		t = 0
		goto b
	}
	bf = cJ
	goto L
bi:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 16
	ep = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(ae)))
	er = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	es = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	et = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	af = eq
	bc = er
	bd = es
	cF = et
	goto bj
br:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = be
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	cJ = 0
	goto v
bk:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	cG = eA
	goto bl
bm:
	eC = *(*int32)(unsafe.Add(a, _consts[15]))
	be = eC
	goto bn
bo:
	m.StepsLeft = b - 1
	eE = Fn9554(m, be, af, bc, bd)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto br
	}
	cI = eE
	goto bp
bq:
	cJ = cI
	goto v
M:
	eS = *(*int32)(unsafe.Add(a, uint32(d)+256))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bf
	eT = *(*int32)(unsafe.Add(a, _consts[16]))
	ah = eT
	ai = eS
	aj = 1
	ak = g + 16
	goto N
O:
	bg = 1
	m.StepsLeft = b - 1
	eV = Fn10915(m, ai, ah, bg, ak)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == bg {
		n = d
		o = ah
		p = ai
		q = aj
		r = ak
		s = ad
		t = bg
		goto b
	}
	cK = eV
	goto P
Q:
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	eZ = eY | 4096
	*(*uint16)(unsafe.Add(a, uint32(d)+240)) = uint16(eZ)
	i = aj
	goto a
R:
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	cL = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	L = base.B2i32(1 < uint32(cL))
	f = cL
	goto S
T:
	if L != 0 {
		am = al
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = f
	N = g + 48
	goto U
V:
	m.StepsLeft = b - 1
	Fn8019(m, d, 25355413, N)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		n = d
		o = N
		p = L
		q = f
		r = J
		s = K
		t = 2
		goto b
	}
	goto W
Z:
	cM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e7 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(f)))
	x = cM
	O = e8
	an = base.B2i32(cM != e7)
	goto aa
ab:
	if an != 0 {
		ap = x
		bk = O
		cP = an
		goto ah
	}
	cN = x << 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cN
	ao = cN
	goto ac
ad:
	m.StepsLeft = b - 1
	fb = Fn5861(m, O, ao, 4, x)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		n = d
		o = am
		p = x
		q = f
		r = O
		s = ao
		t = 3
		goto b
	}
	bj = fb
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	fe = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cO = fe
	goto ag
ai:
	cQ = ap + 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cQ
	cR = bk + ap<<2
	*(*int32)(unsafe.Add(a, uint32(cR))) = am
	cS = cR
	cT = cQ
	goto aj
ak:
	bn = 0
	fh = *(*int32)(unsafe.Add(a, uint32(d)+128))
	bo = *(*int32)(unsafe.Add(a, uint32(fh)+8))
	if bo == bn {
		i = bn
		goto a
	}
	aq = bo
	ar = base.B2i32(1 < uint32(bo))
	y = bn
	goto al
am:
	if ar != 0 {
		j = aq
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aq
	as = g + 32
	goto an
ao:
	m.StepsLeft = b - 1
	Fn8019(m, d, 25355413, as)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		n = d
		o = as
		p = ar
		q = y
		r = bl
		s = bm
		t = 4
		goto b
	}
	goto ap
ar:
	fn = *(*int32)(unsafe.Add(a, uint32(d)+144))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(j)))
	P = fp
	z = cW
	at = fn | -2147483648
	au = base.B2i32(cW != fo)
	goto as
at:
	if au != 0 {
		bq = P
		aw = z
		cZ = au
		goto az
	}
	cX = z << 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cX
	av = cX
	goto au
av:
	m.StepsLeft = b - 1
	fs = Fn5861(m, P, av, 4, z)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		n = P
		o = j
		p = z
		q = y
		r = at
		s = av
		t = 5
		goto b
	}
	bp = fs
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	fv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cY = fv
	goto ay
aA:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aw + 1
	*(*int32)(unsafe.Add(a, uint32(aw<<2+bq))) = at
	i = y
	goto a
aB:
	az = 1
	bt = 0
	bu = *(*int32)(unsafe.Add(a, uint32(h)+128))
	fy = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(bu)))
	c1 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if c1 == bt {
		goto bs
	}
	bv = c0
	bw = fy
	bx = c1
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if 2 <= uint32(aA) {
		goto bu
	}
	if aA != 1 {
		Q = bv
		R = bx
		goto h
	}
	fA = *(*int32)(unsafe.Add(a, uint32(h)+236))
	m.StepsLeft = b - 1
	fB = Fn8041(m, h, e, fA)
	a = m.M
	b = m.StepsLeft
	aB = fB
i:
	if e == 3889 {
		i = az
		goto a
	}
	if aB == 0 {
		i = az
		goto a
	}
	fG = base.B2i32(uint32(e) < 175)
	if uint32(e) < 175 {
		aE = fG
		goto j
	}
	db = e & 14
	if db != 0 {
		aE = db
		goto j
	}
	aC = 0
	fH = m.G0
	bB = fH - 16
	if 174 < uint32(e) {
		goto bv
	}
	S = e
bw:
	if S == 0 {
		bF = aC
		goto w
	}
	fI = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(fI) <= uint32(S) {
		bF = aC
		goto w
	}
	bC = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = bC
	dc = bC + 20
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(bC+16))))
	if fJ&1 == 0 {
		goto bx
	}
	bD = dc
by:
	dd = int32(uint32(S) >> 9)
	fL = *(*int32)(unsafe.Add(a, uint32(bD)))
	if uint32(fL) <= uint32(dd) {
		aD = aC
		goto x
	}
	fM = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	bE = *(*int32)(unsafe.Add(a, uint32(fM+dd<<2)))
	if bE == 0 {
		aD = aC
		goto x
	}
	de = bE + 20
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(bE+16))))
	if fN&1 == 0 {
		goto bz
	}
	df = de
bA:
	aD = df + S&511<<3 + 8
x:
	*(*int32)(unsafe.Add(a, uint32(bB)+8)) = bB + 12
	if aD == 0 {
		goto bB
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	bF = fP
w:
	T = bF
bC:
	fQ = base.B2i32(T == 0)
	if T == 0 {
		aE = fQ
		goto j
	}
	dg = T + 16
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if fR&32 != 0 {
		goto bD
	}
	bG = dg
bE:
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	if fT == 95 {
		i = az
		goto a
	}
	aE = bG
j:
	fU = *(*int32)(unsafe.Add(a, uint32(h)+156))
	aF = fU
	bH = aE
	bI = az
	goto aC
h:
	if uint32(Q) < 2 {
		goto y
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if c4 <= 0 {
		goto y
	}
	fC = *(*int32)(unsafe.Add(a, uint32(Q)))
	by = fC
	c5 = c4
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = *(*int32)(unsafe.Add(a, uint32(by)))
	if e == fD {
		goto bG
	}
	c6 = c5 - 1
	if c6 != 0 {
		by = by + 4
		c5 = c6
		goto bF
	}
y:
	c7 = 0
	if uint32(R) < 2 {
		bA = c7
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if c8 <= 0 {
		bA = c7
		goto k
	}
	fE = *(*int32)(unsafe.Add(a, uint32(R)))
	bz = 0
	c9 = c8
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = *(*int32)(unsafe.Add(a, uint32(bz+fE)))
	if fF == e {
		goto bI
	}
	da = c9 - 1
	if da != 0 {
		bz = bz + 4
		c9 = da
		goto bH
	}
	aB = 0
	goto i
bs:
	Q = c0
	R = bt
	goto h
bu:
	c2 = *(*int32)(unsafe.Add(a, uint32(bv)+12))
	if bw != 0 {
		goto bJ
	}
	c3 = 0
bK:
	if aA != 0 {
		bv = c2
		bw = c3
		bx = aA
		goto bt
	}
	Q = c2
	R = bt
	goto h
bJ:
	fz = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	c3 = fz
	goto bK
bG:
	aB = 1
	goto i
k:
	aB = bA
	goto i
bI:
	bA = 1
	goto k
bv:
	S = int32(uint32(e) >> 4)
	goto bw
bx:
	fK = *(*int32)(unsafe.Add(a, uint32(dc)))
	bD = fK
	goto by
bz:
	fO = *(*int32)(unsafe.Add(a, uint32(de)))
	df = fO
	goto bA
bB:
	T = 0
	goto bC
bD:
	fS = *(*int32)(unsafe.Add(a, uint32(dg)))
	bG = fS
	goto bE
aD:
	dh = 0
	fW = m.G1
	if fW == 2 {
		goto bL
	}
	aH = 25268150
	bJ = 24
	bK = aF
	di = dh
bM:
	f5 = m.G1
	if f5 == 2 {
		goto bN
	}
	dj = dh
bO:
	gc = m.G1
	if gc == 0 {
		goto bP
	}
	bL = di
bQ:
	ge = m.G1
	dk = 0
	if base.B2i32(ge == dk)|base.B2i32(dj == dk) != 0 {
		goto bR
	}
	dl = aH
bS:
	gh = m.G1
	if gh == 0 {
		goto bT
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	gs = m.G1
	if gs == 1 {
		n = h
		o = aF
		p = bH
		q = bI
		r = ax
		s = ay
		t = 6
		goto b
	}
	bM = dm
	goto aE
bL:
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ - 16
	f0 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(f0)))
	f1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	f2 = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	f3 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aH = f1
	bJ = f2
	bK = f3
	di = f4
	goto bM
bU:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = 0
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bJ
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bK
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bL
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 16
	dm = 0
	goto z
bN:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	dj = gb
	goto bO
bP:
	gd = *(*int32)(unsafe.Add(a, _consts[15]))
	bL = gd
	goto bQ
bR:
	m.StepsLeft = b - 1
	gf = Fn9554(m, bL, aH, bJ, bK)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		goto bU
	}
	dl = gf
	goto bS
bT:
	dm = dl
	goto z
aF:
	gu = *(*int32)(unsafe.Add(a, uint32(h)+256))
	*(*int32)(unsafe.Add(a, uint32(g))) = bM
	gv = *(*int32)(unsafe.Add(a, _consts[16]))
	bN = gv
	bO = gu
	bP = 1
	goto aG
aH:
	dn = 1
	m.StepsLeft = b - 1
	gx = Fn10915(m, bO, bN, dn, g)
	a = m.M
	b = m.StepsLeft
	gy = m.G1
	if gy == dn {
		n = h
		o = bN
		p = bO
		q = bP
		r = ax
		s = ay
		t = 7
		goto b
	}
	goto aI
aJ:
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(h)+240)))
	gB = gA | 4096
	*(*uint16)(unsafe.Add(a, uint32(h)+240)) = uint16(gB)
	goto aK
aL:
	m.G0 = g - -64
	m.StepsLeft = b
	return i
}
func Fn1434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cO = 854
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
	b5 = base.B2i32(X == 25742216)
	if X == 25742216 {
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
	Fn5139(m, G, 25742216)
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
	ca = base.B2i32(aa == 25742216)
	if aa == 25742216 {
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
	Fn5139(m, G, 25742216)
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
		D = 852
		goto f
	}
h:
	ef = *(*int32)(unsafe.Add(a, _consts[17]))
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
	cl = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = cl
	bj = cl
	bk = bi
	goto a6
a7:
	cn = 0
	m.StepsLeft = b - 1
	eA = Fn10928(m, bj, bh, aw, cn)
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
	D = 853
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
	e7 = Fn7699(m, H, 5, 25251021, 3377)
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
	fF = Fn7656(m, I)
	a = m.M
	b = m.StepsLeft
	bp = fF
	goto bx
by:
	cH = 1
	m.StepsLeft = b - 1
	fH = Fn9561(m, bp, I, cH)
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
	aF = 25354556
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
	gg = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	gh = Fn4619(m, bs)
	a = m.M
	b = m.StepsLeft
	bt = gh
	bu = gg
	goto bI
bJ:
	m.StepsLeft = b - 1
	gj = Fn9585(m, bu, aF, br, bt)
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
	Fn10641(m, j)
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
	gZ = Fn7699(m, J, 5, 25251021, 3377)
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
	g4 = Fn9659(m, aL, ag)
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
	Fn5099(m, aN, 25258388, 0)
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
	Fn5099(m, bz, 25221314, 0)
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
	hJ = Fn7656(m, K)
	a = m.M
	b = m.StepsLeft
	bC = hJ
	goto cm
cn:
	dc = 1
	m.StepsLeft = b - 1
	hL = Fn9561(m, bC, K, dc)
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
	ii = Fn5838(m, 76)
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
	Fn9204(m, dm)
	a = m.M
	b = m.StepsLeft
	dy = 8589934594
	*(*int64)(unsafe.Add(a, uint32(d)+268)) = dy
	*(*int64)(unsafe.Add(a, uint32(d)+260)) = dy
	bG = dm
	goto cB
cC:
	m.StepsLeft = b - 1
	io = Fn4027(m)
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
	is = Fn8426(m)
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
	iv = Fn4674(m)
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
	iM = Fn7484(m, f)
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
	Fn5140(m, S, 25217673)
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
	jc = Fn10881(m, aZ, bW, bX)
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
	Fn5273(m, bZ)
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
func Fn2410(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = 0
	aN = u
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
	z = dn
	aN = bE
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
	cB = m.T0[V].(func(*base.Module, int32, int32, int32, int64) int32)(m, U, 27722076, a7, t)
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
	c5 = Fn2730(m, b)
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
func Fn2592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, ba, bb, bc, bd, be, f, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, d, j, I, J, u, K, L, N, O, C, c, P int32
	var v, bs, bt, bu, bv, bw, bx, by, g, bz, aG, bA, aH, aI, bB, bC int32
	var an, bD, r, bE, bF, Q, bG, bH, R, bI, bJ, aJ, bK, y, bL, bM int32
	var bN, D, bO, bP, bQ, t, bR, bS, S, bT, bU, bV, ao, bW, bX, bY int32
	var ap, bZ, b0, b1, E, b2, aK, T, b3, b4, U, b5, b6, b7, V, b8 int32
	var aL, F, z, b9, ca, W, cb, aM, cc, cd, aq, ce, X, aN, ar, Y int32
	var cf, cg, ch, aO, Z, ci, G, cj, aP, as, aQ, aR, w, x, ck, cl int32
	var cm, A, e, s, cn, co, cp, cq, B, cr, at, au, cs, ct, cu, cv int32
	var aa, cw, cx, ab, cy, cz, cA, av, cB, cC, cD, cE, cF, aS, aT, aU int32
	var aw, cG, cH, ac, cI, cJ, ad, H, ae, af, ag, cK, ax, cL, aV, ay int32
	var ah, ai, az, aA, cM, aB, cN, cO, cP, cQ, cR, aW, cS, cT, h, aj int32
	var cU, cV, cW, cX, cY, cZ, c0, aX, c1, c2, ak, aY, c3, c4, aZ, al int32
	var c5, a0, c6, aC, aD, aE, c7, a1, c8, c9, a2, da, db, dc, dd, de int32
	var df, dg, dh, a3, di, dj, dk, aF, dl, a4, a5, dm, k, l, n, o int32
	var p, q, dn, do, dp, dq, dr, ds, i, dt, du, dv int32
	var a6, a7, a8, a9 int64
	_, _, _, _ = bX, b0, cC, cE
	am = 0
	ba = m.G1
	if ba == 2 {
		goto j
	}
	d = l0
	j = l1
	I = l2
	J = l3
	u = l4
	K = l5
	L = l6
	N = l7
	O = l8
	C = l9
	c = l10
	P = am
	v = am
k:
	bs = m.G1
	if bs == 2 {
		goto l
	}
	g = am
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
	r = C
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	Q = P
s:
	bG = m.G1
	if bG == 0 {
		goto t
	}
	R = Q
u:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	y = R
w:
	bL = m.G1
	if bL == 0 {
		goto x
	}
	D = v
y:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	t = y
A:
	bR = m.G1
	if bR == 0 {
		goto B
	}
	S = D
C:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	ao = S
E:
	bW = m.G1
	if bW == 0 {
		goto F
	}
	aK = t
	T = ao
G:
	b3 = m.G1
	if b3 == 0 {
		goto H
	}
	U = aK
I:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
	V = U
K:
	b8 = m.G1
	if V != 0 {
		goto L
	}
	aL = 1
M:
	if aL == 0 {
		A = j
		e = V
		s = T
		goto c
	}
	F = V
	z = T
f:
	b9 = m.G1
	if b9 == 0 {
		goto N
	}
	W = j
O:
	cb = m.G1
	if cb == 0 {
		goto P
	}
	ar = W
	Y = F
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
	aR = Y
U:
	w = aQ
	x = aR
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
	A = w
	e = x
	s = z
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
	B = r
ab:
	cr = m.G1
	if cr == 0 {
		goto ac
	}
	au = A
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
	aa = au
ah:
	cw = m.G1
	if cw == 0 {
		goto ai
	}
	ab = aa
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
	aT = ab
an:
	aU = aT
	aw = av
ao:
	cG = m.G1
	if cG == 0 {
		goto ap
	}
	ac = aU
aq:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 10) != 0 {
		goto ar
	}
as:
	ad = ac
	H = B
	ae = aw
	af = e
	ag = s
g:
	cK = m.G1
	if cK == 0 {
		goto at
	}
	aV = ae
au:
	ay = ad
	ah = H
	ai = aV
	az = af
	aA = ag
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
	I = bg
	J = bh
	u = bi
	K = bj
	L = bk
	N = bl
	O = bm
	C = bn
	c = bo
	P = bp
	v = bq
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
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = p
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
	an = C
aA:
	bD = m.G1
	if bD == 0 {
		ad = j
		H = an
		ae = c
		af = P
		ag = v
		goto g
	}
	r = an
	goto q
az:
	aI = 0
	m.StepsLeft = b - 1
	bB = Fn2591(m, d, j, I, J, u, K, L, N, O, C, aI)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		k = j
		l = C
		n = c
		o = P
		p = v
		q = aI
		goto a
	}
	an = bB
	goto aA
r:
	bF = *(*int32)(unsafe.Add(a, _consts[19]))
	Q = base.B2i32(bF == 0)
	goto s
t:
	if Q != 0 {
		aK = Q
		T = v
		goto G
	}
	bH = *(*int32)(unsafe.Add(a, _consts[20]))
	R = bH
	goto u
v:
	m.StepsLeft = b - 1
	bJ = m.T0[R].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bK = m.G1
	if bK == aJ {
		k = j
		l = r
		n = c
		o = R
		p = v
		q = aJ
		goto a
	}
	y = bJ
	goto w
x:
	bM = *(*int32)(unsafe.Add(a, _consts[21]))
	if uint32(bM) <= 11 {
		goto aB
	}
aC:
	a6 = *(*int64)(unsafe.Add(a, _consts[22]))
	if a6 <= 0 {
		goto d
	}
	a7 = base.I64_extend_i32_s(y)
	a8 = int64(*(*uint32)(unsafe.Add(a, _consts[23])))
	if a6-a7 <= a8 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 0
d:
	bN = *(*int32)(unsafe.Add(a, _consts[25]))
	D = bN
	goto y
aB:
	*(*int32)(unsafe.Add(a, _consts[21])) = 12
	goto aC
aD:
	*(*int32)(unsafe.Add(a, _consts[24])) = 1
	a9 = *(*int64)(unsafe.Add(a, _consts[26]))
	if a9 == 0 {
		goto d
	}
	if a8 < a9-a7 {
		goto d
	}
	F = y
	z = v
	goto f
z:
	m.StepsLeft = b - 1
	bP = m.T0[D].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		k = j
		l = r
		n = c
		o = y
		p = D
		q = 2
		goto a
	}
	t = bP
	goto A
B:
	if t == 0 {
		F = t
		z = D
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, _consts[27]))
	S = bS
	goto C
D:
	m.StepsLeft = b - 1
	bU = m.T0[S].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		k = j
		l = r
		n = c
		o = t
		p = S
		q = 3
		goto a
	}
	ao = bU
	goto E
F:
	bX = 28492568
	bY = *(*int32)(unsafe.Add(a, _consts[23]))
	ap = bY + ao
	*(*int32)(unsafe.Add(a, _consts[23])) = ap
	bZ = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(bZ) < uint32(ap) {
		goto aE
	}
aF:
	b0 = 28492604
	b1 = *(*int32)(unsafe.Add(a, _consts[29]))
	E = b1 + 1
	*(*int32)(unsafe.Add(a, _consts[29])) = E
	b2 = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(E) <= uint32(b2) {
		A = j
		e = t
		s = E
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = E
	A = j
	e = t
	s = E
	goto c
aE:
	*(*int32)(unsafe.Add(a, _consts[28])) = ap
	goto aF
H:
	b4 = *(*int32)(unsafe.Add(a, _consts[25]))
	U = b4
	goto I
J:
	m.StepsLeft = b - 1
	b6 = m.T0[U].(func(*base.Module, int32) int32)(m, 12)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		k = j
		l = r
		n = c
		o = U
		p = T
		q = 4
		goto a
	}
	V = b6
	goto K
L:
	aL = b8
	goto M
N:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	W = ca
	goto O
P:
	if W != 0 {
		w = W
		x = F
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if aM != 0 {
		w = aM
		x = F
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
	X = *(*int32)(unsafe.Add(a, uint32(d)+288))
	aN = base.B2i32(X == aq)
	if X == aq {
		w = aN
		x = X
		goto b
	}
	ar = aN
	Y = X
	goto Q
aG:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto aH
R:
	m.StepsLeft = b - 1
	Fn2362(m, Y, 25167818, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		k = ar
		l = r
		n = c
		o = Y
		p = z
		q = 5
		goto a
	}
	goto S
T:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = 7
	Z = *(*int32)(unsafe.Add(a, uint32(aO)+164))
	ci = base.B2i32(Z == 0)
	if Z == 0 {
		w = ci
		x = Z
		goto b
	}
	G = Z
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 7
	cj = *(*int32)(unsafe.Add(a, uint32(G)+40))
	aP = cj + 1
	*(*int32)(unsafe.Add(a, uint32(G)+40)) = aP
	as = *(*int32)(unsafe.Add(a, uint32(G)+164))
	if as != 0 {
		G = as
		goto aI
	}
	aQ = aP
	aR = as
	goto U
V:
	m.StepsLeft = b - 1
	m.T0[c].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		k = w
		l = r
		n = c
		o = x
		p = z
		q = 6
		goto a
	}
	goto W
X:
	ay = w
	ah = 1
	ai = c
	az = x
	aA = z
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto Z
aa:
	m.StepsLeft = b - 1
	cp = Fn2591(m, d, A, I, J, u, K, L, N, O, r, e)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		k = A
		l = r
		n = c
		o = e
		p = s
		q = 7
		goto a
	}
	B = cp
	goto ab
ac:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if at != 0 {
		ad = at
		H = B
		ae = c
		af = e
		ag = s
		goto g
	}
	au = at
	goto ad
ae:
	m.StepsLeft = b - 1
	m.T0[c].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		k = au
		l = B
		n = c
		o = e
		p = s
		q = 8
		goto a
	}
	goto af
ag:
	cv = *(*int32)(unsafe.Add(a, _consts[19]))
	aa = base.B2i32(cv == 0)
	goto ah
ai:
	if aa != 0 {
		aU = aa
		aw = c
		goto ao
	}
	cx = *(*int32)(unsafe.Add(a, _consts[27]))
	ab = cx
	goto aj
ak:
	m.StepsLeft = b - 1
	cz = m.T0[ab].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		k = ab
		l = B
		n = c
		o = e
		p = s
		q = 9
		goto a
	}
	av = cz
	goto al
am:
	cC = 28492568
	cD = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = cD - av
	cE = 28492604
	cF = *(*int32)(unsafe.Add(a, _consts[29]))
	aS = cF - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = aS
	aT = aS
	goto an
ap:
	cH = *(*int32)(unsafe.Add(a, _consts[31]))
	ac = cH
	goto aq
ar:
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		k = ac
		l = B
		n = aw
		o = e
		p = s
		q = 10
		goto a
	}
	goto as
at:
	if H != 0 {
		ay = ad
		ah = H
		ai = ae
		az = af
		aA = ag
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
	aj = ah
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
	ak = aB
	aY = aB
aO:
	c3 = m.G1
	if c3 == 0 {
		goto aP
	}
	aE = aj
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
		l = ah
		n = ai
		o = az
		p = aA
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
	aj = cT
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
	ak = c2
	aY = base.B2i32(aj == 3082)
	goto aO
aP:
	if aY|ak&255 == 0 {
		a2 = aj
		goto aU
	}
	c4 = base.B2i32(ak&255 == 0)
	if ak&255 == 0 {
		aD = c4
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+220))
	if aZ != 0 {
		aD = aZ
		goto i
	}
	al = 0
	*(*int32)(unsafe.Add(a, uint32(h)+320)) = al
	*(*uint8)(unsafe.Add(a, uint32(h)+83)) = uint8(al)
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+328))
	a0 = c5 - 1
	*(*int32)(unsafe.Add(a, uint32(h)+328)) = a0
	if a0 == al {
		goto aX
	}
	aC = al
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
	Fn2370(m, h, 7)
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
func Fn2893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, ch, ci, cj, ck, cl, b, cm, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, C, D, E, g, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, cN, cO, cP int32
	var cQ, cR, cS, cT, F, cU, cV, a7, G, cW, ab, cX, cY, a8, a9, H int32
	var I, ba, cZ, bb, c0, bc, bd, ac, be, bf, bg, bh, bi, bj, bk, f int32
	var bl, h, bm, bn, bo, J, ad, ae, q, af, ag, K, bp, L, bq, br int32
	var bs, N, bt, bu, bv, ah, bw, bx, by, bz, bA, bB, c1, ai, aj, bC int32
	var c2, O, bD, bE, bF, bG, bH, l, i, P, bI, bJ, y, bK, bL, r int32
	var z, A, B, Q, R, c3, c4, ak, c5, bM, n, s, j, S, c6, al int32
	var bN, T, am, an, c7, bO, c8, c9, o, t, ao, da, ap, bP, U, V int32
	var aq, ar, db, bQ, dc, dd, bR, as, bS, bT, de, bU, bV, bW, W, X int32
	var at, au, df, av, aw, bX, dg, bY, k, u, v, Y, dh, Z, aa, di int32
	var dj, dk, ax, ay, dl, bZ, az, w, dm, b0, b1, b2, b3, b4, b5, b6 int32
	var aA, b7, aB, b8, b9, aC, ca, dn, cb, cc, cd, ce, do, p, dp, dq int32
	var dr, ds, dt, cf, cg, x, du, aD, aE, aF, aG, aH, aI, aJ, dv, dw int32
	var dx, dy, dz, dA, c, dB, dC, dD int32
	d = 0
	ch = m.G1
	if ch == 2 {
		goto e
	}
	C = l0
	D = l1
	E = l2
	g = l3
	aK = d
	aL = d
	aM = d
	aN = d
	aO = d
	aP = d
	aQ = d
	aR = d
	aS = d
	aT = d
	aU = d
	aV = d
	aW = d
	aX = d
	aY = d
	aZ = d
	a0 = d
	a1 = d
	a2 = d
	a3 = d
	a4 = d
	a5 = d
	a6 = d
f:
	cN = m.G1
	if cN == 2 {
		goto g
	}
	F = d
h:
	cU = m.G1
	if cU == 0 {
		goto i
	}
	bj = aL
	bk = aM
	f = aN
	bl = aO
	h = aP
	bm = aQ
	bn = aR
	bo = aT
	J = aU
	ad = a0
	ae = a1
	q = a2
	af = a4
	ag = a5
	K = a6
j:
	bp = C
	L = D
	bq = aK
	br = bj
	bs = bk
	N = bl
	bt = bm
	bu = bn
	bv = aS
	ah = bo
	bw = aV
	bx = aW
	by = aX
	bz = aY
	bA = aZ
	bB = a3
k:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	c1 = m.G1
	if c1 == 0 {
		goto l
	}
	O = bq
	bD = br
	bE = bs
	bF = bw
	bG = bx
	bH = by
	l = bB
m:
	i = bp
	P = L
	bI = bD
	bJ = bE
	y = bt
	bK = bu
	bL = bv
	r = ah
	z = bF
	A = bG
	B = bH
	Q = bz
	R = bA
n:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	c3 = m.G1
	if c3 == 0 {
		goto o
	}
	n = bI
	s = bJ
	j = bK
	S = bL
p:
	c6 = m.G1
	if c6 == 0 {
		goto q
	}
	T = n
	am = s
	an = S
r:
	c7 = m.G1
	bO = 0
	if base.B2i32(c7 == bO)|base.B2i32(F == bO) != 0 {
		goto s
	}
t:
	c9 = m.G1
	if c9 == 0 {
		x = T
		goto a
	}
	o = T
	t = am
	ao = an
c:
	da = m.G1
	if da == 0 {
		goto u
	}
	U = i
	V = o
	aq = t
	ar = ao
v:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(F == 1) != 0 {
		goto w
	}
x:
	dd = m.G1
	if dd == 0 {
		x = V
		goto a
	}
	bR = U
	as = V
	bS = aq
	bT = ar
y:
	de = m.G1
	if de == 0 {
		goto z
	}
	bV = as
	bW = bS
A:
	W = bR
	X = bV
	at = bW
	au = bT
d:
	df = m.G1
	if df == 0 {
		goto B
	}
	k = at
	u = au
	v = Q
	Y = R
C:
	dh = m.G1
	if dh == 0 {
		goto D
	}
	Z = W
	aa = X
E:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(F == 2) != 0 {
		goto F
	}
G:
	dk = m.G1
	if dk == 0 {
		x = aa
		goto a
	}
	ax = Z
	ay = aa
H:
	dl = m.G1
	if dl == 0 {
		goto I
	}
	b6 = P
	aA = ay
	b7 = y
	aB = r
	b8 = z
	b9 = A
	aC = B
	ca = Y
J:
	dn = m.G1
	if dn == 0 {
		goto K
	}
	cb = aA
	cc = b7
	cd = aB
	ce = aC
L:
	do = m.G1
	if do == 0 {
		goto M
	}
	cg = cb
N:
	x = cg
a:
	du = m.G1
	if du == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 108
	cl = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(b)))
	cn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+48))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	cI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+92))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	C = cm
	D = cn
	E = co
	g = cp
	aK = cM
	aL = cq
	aM = cr
	aN = cs
	aO = ct
	aP = cu
	aQ = cv
	aR = cw
	aS = cx
	aT = cy
	aU = cz
	aV = cA
	aW = cB
	aX = cC
	aY = cD
	aZ = cE
	a0 = cF
	a1 = cG
	a2 = cH
	a3 = cI
	a4 = cJ
	a5 = cK
	a6 = cL
	goto f
b:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = aJ
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aG
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aH
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aI
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = O
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 108
	m.StepsLeft = e
	return 0
g:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	F = cT
	goto h
i:
	cV = m.G0
	a7 = cV - 48
	m.G0 = a7
	G = *(*int32)(unsafe.Add(a, uint32(g)+56))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	ab = G + cW
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+5)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+6)))
	a8 = cX<<8 | cY
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	H = *(*int32)(unsafe.Add(a, uint32(a9)+40))
	if uint32(a8) <= uint32(H) {
		goto P
	}
	I = 0
Q:
	ba = G + I
	cZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(cZ)+224))
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+64))
	bc = H - I
	if bc != 0 {
		goto R
	}
S:
	bd = C + 40
	ac = bd
	be = -1
T:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	bf = be + 1
	bg = *(*int32)(unsafe.Add(a, uint32(ac)))
	bh = ac + 4
	if bg <= D {
		ac = bh
		be = bf
		goto T
	}
	bi = H + G
	bj = bh
	bk = H
	f = a7
	bl = bf
	h = ab
	bm = bi
	bn = bg
	bo = c0
	J = G
	ad = ba
	ae = bb
	q = bi
	af = bd
	ag = C + 16
	K = D + E
	goto j
P:
	I = a8
	goto Q
R:
	base.MemoryCopy(m, I+bb, ba, bc)
	goto S
l:
	ai = 2
	aj = N << (uint(ai) % 32)
	bC = aj + ag
	c2 = *(*int32)(unsafe.Add(a, uint32(bC)))
	O = af + aj
	bD = aj
	bE = bC
	bF = L << (uint(ai) % 32)
	bG = L << 1
	bH = ah + ai
	l = c2
	goto m
o:
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(z+c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(A+c5))))
	n = ak
	s = ak + bM
	j = bM
	S = base.B2i32(uint32(ak) < uint32(ad))
	goto p
q:
	if S != 0 {
		o = n
		t = s
		ao = S
		goto c
	}
	al = base.B2i32(uint32(q) <= uint32(n))
	if uint32(q) <= uint32(n) {
		o = n
		t = s
		ao = al
		goto c
	}
	bN = base.B2i32(uint32(s) <= uint32(q))
	if uint32(s) <= uint32(q) {
		bR = i
		as = n
		bS = bN
		bT = al
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 81852
	*(*int32)(unsafe.Add(a, uint32(f))) = 25228376
	T = 11
	am = bN
	an = al
	goto r
s:
	m.StepsLeft = e - 1
	Fn2284(m, 11, 25303715, f)
	a = m.M
	e = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		aD = i
		aE = T
		aF = am
		aG = an
		aH = Q
		aI = R
		aJ = 0
		goto b
	}
	goto t
u:
	ap = base.B2i32(uint32(l) <= uint32(o))
	if uint32(l) <= uint32(o) {
		W = i
		X = o
		at = t
		au = ap
		goto d
	}
	bP = base.B2i32(uint32(t) <= uint32(l))
	if uint32(t) <= uint32(l) {
		W = i
		X = o
		at = bP
		au = ap
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 81857
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 25228376
	U = f + 32
	V = 11
	aq = bP
	ar = ap
	goto v
w:
	m.StepsLeft = e - 1
	Fn2284(m, 11, 25303715, U)
	a = m.M
	e = m.StepsLeft
	bQ = 1
	dc = m.G1
	if dc == bQ {
		aD = U
		aE = V
		aF = aq
		aG = ar
		aH = Q
		aI = R
		aJ = bQ
		goto b
	}
	goto x
z:
	bU = as - J
	bV = ae + bU
	bW = bU
	goto A
B:
	av = y - j
	aw = av - J
	bX = 8
	dg = aw<<(uint(bX)%32) | int32(uint32(aw&65280)>>(uint(bX)%32))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(dg)
	bY = r + 2
	k = av
	u = bY
	v = aw
	Y = base.B2i32(uint32(bY) <= uint32(av))
	goto C
D:
	if Y != 0 {
		ax = W
		ay = X
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 25338191
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 81863
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 25228376
	Z = f + 16
	aa = 11
	goto E
F:
	m.StepsLeft = e - 1
	Fn2284(m, 11, 25303715, Z)
	a = m.M
	e = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		aD = Z
		aE = aa
		aF = k
		aG = u
		aH = v
		aI = Y
		aJ = 2
		goto b
	}
	goto G
I:
	bZ = 0
	az = base.B2i32(j == bZ)
	if az == bZ {
		goto U
	}
V:
	w = P + 1
	dm = base.B2i32(K <= w)
	if K <= w {
		cb = dm
		cc = y
		cd = r
		ce = B
		goto L
	}
	b0 = z + 4
	b1 = 2
	b2 = A + b1
	b3 = B + b1
	b4 = *(*int32)(unsafe.Add(a, uint32(O)))
	b5 = base.B2i32(w < b4)
	if w < b4 {
		i = ax
		P = w
		bI = b5
		bJ = k
		y = k
		bK = j
		bL = u
		r = u
		z = b0
		A = b2
		B = b3
		Q = v
		R = az
		goto n
	}
	b6 = w
	aA = b5
	b7 = k
	aB = u
	b8 = b0
	b9 = b2
	aC = b3
	ca = az
	goto J
U:
	base.MemoryCopy(m, k, ay, j)
	goto V
K:
	bp = ax
	L = b6
	bq = O
	br = aA
	bs = k
	N = N + 1
	bt = k
	bu = j
	bv = u
	ah = aB
	bw = b8
	bx = b9
	by = aC
	bz = v
	bA = ca
	bB = l
	goto k
M:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(p)
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(E)
	*(*uint16)(unsafe.Add(a, uint32(h)+1)) = uint16(p)
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(g)+25)))
	*(*uint8)(unsafe.Add(a, uint32(h)+3)) = uint8(dp)
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+24)))
	*(*uint8)(unsafe.Add(a, uint32(h)+7)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(h)+6)) = uint8(v)
	dr = int32(uint32(v) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(h)+5)) = uint8(dr)
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(dq)
	ds = *(*int32)(unsafe.Add(a, uint32(g)+52))
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(ds)+24)))
	if dt&12 == p {
		x = p
		goto a
	}
	cf = cc - j - ce
	if cf == 0 {
		x = p
		goto a
	}
	base.MemoryFill(m, cd+2, int32(0), cf)
	cg = p
	goto N
O:
	m.G0 = f + 48
	m.StepsLeft = e
	return x
}
func Fn2905(m *base.Module, l0 int32, l1 int32) int32 {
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
	bc = Fn2906(m, e, ad, r)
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
func Fn3012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, dj, dk, dl, dm, dn, f, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, dz, dA, dB, dC, dD, e, d, aQ, i, j, bn, cd, v, ce int32
	var aj, cf, ak, w, al, z, x, dE, dF, dG, dH, dI, dJ, dK, A, dL int32
	var dM, cg, ch, aR, c, g, dN, ci, am, at, dO, dP, au, dQ, cj, dR int32
	var dS, s, dT, ck, bo, dU, aS, dV, dW, bp, aT, bq, br, cl, aU, aV int32
	var aW, aX, aY, dX, cm, dY, dZ, bs, cn, bt, bu, bv, d0, aZ, co, cp int32
	var cq, cr, cs, ct, an, a0, cu, cv, cw, av, cx, aw, a1, d1, cy, cz int32
	var a2, d2, cA, ax, cB, bw, B, ay, a3, d3, bx, cC, d4, by, d5, d6 int32
	var bz, az, cD, aA, a4, cE, cF, cG, bA, d7, cH, cI, a5, d8, cJ, cK int32
	var cL, cM, d9, ea, bB, bC, bD, cN, eb, ec, cO, cP, cQ, cR, a6, cS int32
	var ed, ee, bE, bF, bG, cT, ef, eg, cU, cV, O, eh, a7, a8, bH, bI int32
	var bJ, bK, bL, bM, ei, ej, ao, aB, ap, aq, ar, ek, a9, cW, cX, cY int32
	var el, cZ, t, P, o, k, p, u, n, q, r, em, en, eo, c0, ep int32
	var bN, c1, ba, eq, c2, bO, bb, er, bP, aC, es, bQ, bR, Q, aD, R int32
	var bc, et, eu, bd, ev, be, bS, ew, c3, bT, c4, c5, bU, c6, bV, bf int32
	var bg, bh, bi, bj, bk, ex, ey, ez, C, y, D, E, F, G, H, I int32
	var J, K, L, N, eA, eB, eC, bW, bX, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, eD, eE, c7, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, eF, eG, bl, eH, eI, eJ, b8, b9, ca, c8, cb, c9, da, db int32
	var dc, dd, cc, de, df, dg, dh, di, eK, as, eL, bm, eM, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, eN, eO int32
	var eP, eQ, eR, eS, h, eT, eU, eV int32
	l = 0
	dj = m.G1
	if dj == 2 {
		goto p
	}
	e = l0
	d = l1
	aQ = l2
	i = l3
	j = l4
	bn = l
	cd = l
	v = l
	ce = l
	aj = l
	cf = l
	ak = l
	w = l
	al = l
	z = l
	x = l
q:
	dE = m.G1
	if dE == 2 {
		goto r
	}
	A = l
s:
	dL = m.G1
	if dL == 0 {
		goto t
	}
	aR = cd
	c = ce
	g = cf
u:
	dN = m.G1
	if dN == 0 {
		goto v
	}
	am = bn
	at = aR
w:
	dO = m.G1
	if dO == 0 {
		goto x
	}
	au = aQ
y:
	dQ = m.G1
	cj = 0
	if base.B2i32(dQ == cj)|base.B2i32(A == cj) != 0 {
		goto z
	}
A:
	dS = m.G1
	if dS == 0 {
		bW = au
		bX = i
		bY = j
		bZ = am
		b0 = at
		b1 = v
		b2 = aj
		b3 = ak
		b4 = w
		b5 = al
		b6 = z
		b7 = x
		goto h
	}
	s = au
B:
	dT = m.G1
	if dT == 0 {
		goto C
	}
	bo = at
D:
	dU = m.G1
	if dU == 0 {
		goto E
	}
	aU = am
	aV = bo
	aW = aj
	aX = ak
	aY = al
F:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(A == 1) != 0 {
		goto G
	}
H:
	dZ = m.G1
	if dZ == 0 {
		t = aU
		P = aV
		o = v
		k = aW
		p = aX
		u = w
		n = aY
		q = z
		r = x
		goto i
	}
	bs = aU
	cn = aV
	bt = aW
	bu = aX
	bv = aY
I:
	d0 = m.G1
	if d0 == 0 {
		goto J
	}
	cq = cn
	cr = bt
	cs = w
	ct = bv
	an = z
	a0 = x
K:
	cu = bs
	cv = cq
	cw = v
	av = cr
	cx = bu
	aw = cs
	a1 = ct
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = m.G1
	if d1 == 0 {
		goto M
	}
	bw = cu
	B = cv
	ay = cw
	a3 = cx
N:
	d3 = m.G1
	if d3 == 0 {
		goto O
	}
	bI = bw
	bJ = B
	bK = av
	bL = a3
	bM = a1
P:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(A == 2) != 0 {
		goto Q
	}
R:
	ao = bI
	aB = bJ
	ap = bK
	aq = bL
	ar = bM
c:
	ek = m.G1
	if ek == 0 {
		goto S
	}
	cX = aB
	cY = aw
T:
	el = m.G1
	if el != 0 {
		goto U
	}
	cZ = base.B2i32(an == 1)
V:
	t = cZ
	P = cX
	o = ay
	k = ap
	p = aq
	u = cY
	n = ar
	q = an
	r = a0
i:
	em = m.G1
	if em == 0 {
		goto W
	}
	bf = s
	bg = i
	bh = j
	bi = t
	bj = P
	bk = u
X:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(A == 3) != 0 {
		goto Y
	}
Z:
	ez = m.G1
	if ez == 0 {
		aE = bf
		aF = bg
		aG = bh
		aH = bi
		aI = bj
		aJ = o
		aK = k
		aL = p
		aM = bk
		aN = n
		aO = q
		aP = r
		goto e
	}
	C = bf
	y = bg
	D = bh
	E = bi
	F = bj
	G = o
	H = k
	I = p
	J = bk
	K = n
	L = q
	N = r
b:
	eA = m.G1
	if eA|y == 0 {
		b8 = e
		b9 = d
		ca = C
		c8 = y
		cb = D
		c9 = E
		da = F
		db = G
		dc = c
		dd = H
		cc = g
		de = I
		df = J
		dg = K
		dh = L
		di = N
		goto aa
	}
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(A == 4) != 0 {
		goto ab
	}
ac:
	bW = C
	bX = y
	bY = D
	bZ = E
	b0 = F
	b1 = G
	b2 = H
	b3 = I
	b4 = J
	b5 = K
	b6 = L
	b7 = N
h:
	eD = m.G1
	if eD == 0 {
		goto ad
	}
	c7 = bW
ae:
	aE = c7
	aF = bX
	aG = bY
	aH = bZ
	aI = b0
	aJ = b1
	aK = b2
	aL = b3
	aM = b4
	aN = b5
	aO = b6
	aP = b7
e:
	eF = m.G1
	if eF == 0 {
		goto af
	}
	bl = e
ag:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(A == 5) != 0 {
		goto ah
	}
ai:
	eJ = m.G1
	if eJ == 0 {
		bm = g
		goto f
	}
	b8 = bl
	b9 = d
	ca = aE
	c8 = aF
	cb = aG
	c9 = aH
	da = aI
	db = aJ
	dc = c
	dd = aK
	cc = g
	de = aL
	df = aM
	dg = aN
	dh = aO
	di = aP
aa:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(A == 6) != 0 {
		goto aj
	}
ak:
	bm = cc
f:
	eM = m.G1
	if eM == 0 {
		goto al
	}
am:
	m.StepsLeft = b
	return
p:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + -64
	dn = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(f)))
	dp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(f)+20))
	du = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(f)+36))
	dy = *(*int32)(unsafe.Add(a, uint32(f)+40))
	dz = *(*int32)(unsafe.Add(a, uint32(f)+44))
	dA = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dB = *(*int32)(unsafe.Add(a, uint32(f)+52))
	dC = *(*int32)(unsafe.Add(a, uint32(f)+56))
	dD = *(*int32)(unsafe.Add(a, uint32(f)+60))
	e = do
	d = dp
	aQ = dq
	i = dr
	j = ds
	bn = dt
	cd = du
	v = dD
	ce = dv
	aj = dw
	cf = dx
	ak = dy
	w = dz
	al = dA
	z = dB
	x = dC
	goto q
a:
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = ai
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 4
	eS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(h))) = S
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+52)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = Z
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - -64
	m.StepsLeft = b
	return
r:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	A = dK
	goto s
t:
	dM = m.G0
	cg = dM - 32
	m.G0 = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+268))
	aR = base.B2i32(ch == 0)
	c = ch
	g = cg
	goto u
v:
	if aR != 0 {
		bW = aQ
		bX = i
		bY = j
		bZ = bn
		b0 = aR
		b1 = v
		b2 = aj
		b3 = ak
		b4 = w
		b5 = al
		b6 = z
		b7 = x
		goto h
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+28))
	am = ci
	at = base.B2i32(ci&4 == 0)
	goto w
x:
	if at != 0 {
		s = aQ
		goto B
	}
	dP = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = dP
	au = g + 16
	goto y
z:
	m.StepsLeft = b - 1
	Fn2362(m, e, 25169246, au)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		S = e
		T = d
		U = au
		V = i
		W = j
		X = am
		Y = at
		Z = v
		aa = c
		ab = aj
		ac = g
		ad = ak
		ae = w
		af = al
		ag = z
		ah = x
		ai = 0
		goto a
	}
	goto A
C:
	ck = am | 4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ck
	bo = ck
	goto D
E:
	if d != 0 {
		bs = am
		cn = bo
		bt = aj
		bu = ak
		bv = al
		goto I
	}
	aS = 1
	dV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = int32(*(*int16)(unsafe.Add(a, uint32(c)+34)))
	bp = dW - aS
	aT = dV + bp*12
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+10)))
	br = bq | aS
	*(*uint16)(unsafe.Add(a, uint32(aT)+10)) = uint16(br)
	cl = base.B2i32(bq&96 == 0)
	if bq&96 == 0 {
		t = aS
		P = cl
		o = v
		k = aT
		p = br
		u = w
		n = bp
		q = z
		r = x
		goto i
	}
	aU = aS
	aV = cl
	aW = aT
	aX = br
	aY = bp
	goto F
G:
	m.StepsLeft = b - 1
	Fn2362(m, e, 25304610, 0)
	a = m.M
	b = m.StepsLeft
	cm = 1
	dY = m.G1
	if dY == cm {
		S = e
		T = d
		U = s
		V = i
		W = j
		X = aU
		Y = aV
		Z = v
		aa = c
		ab = aW
		ac = g
		ad = aX
		ae = w
		af = aY
		ag = z
		ah = x
		ai = cm
		goto a
	}
	goto H
J:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	co = base.B2i32(aZ <= 0)
	if aZ <= 0 {
		C = s
		y = i
		D = j
		E = bs
		F = co
		G = v
		H = bt
		I = bu
		J = w
		K = bv
		L = aZ
		N = x
		goto b
	}
	cp = 0
	cq = co
	cr = cp
	cs = cp
	ct = -1
	an = aZ
	a0 = d + 8
	goto K
M:
	cy = 0
	cz = *(*int32)(unsafe.Add(a, uint32(a0+aw<<4)))
	if cz == cy {
		ax = cy
		goto j
	}
	a2 = cz
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+5)))
	if d2&32 == 0 {
		ax = a2
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if cA != 0 {
		a2 = cA
		goto an
	}
	ax = 0
j:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bw = cB
	B = ax
	ay = cB - 114
	a3 = ax
	goto N
O:
	switch ay {
	case 0:
		goto ao
	default:
		bz = bw
		az = a3
	case 4:
		by = a3
		goto k
	}
ap:
	cD = base.B2i32(bz&255 != 60)
	if bz&255 != 60 {
		ao = cD
		aB = B
		ap = av
		aq = az
		ar = a1
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	a4 = 0
	if aA == a4 {
		a5 = a4
		goto l
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if cE == 0 {
		a5 = a4
		goto l
	}
	cF = cE
	cG = a4
	bA = aA + 1
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(cF&255)+uint32(_consts[32]))))
	cH = d7 + cG
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if cI != 0 {
		cF = cI
		cG = cH
		bA = bA + 1
		goto aq
	}
	a5 = cH
l:
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+34)))
	cJ = a5 & 255
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c+a5&15)+64)))
	cM = cK + cL*12
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+7)))
	if cJ != d9 {
		goto m
	}
	ea = *(*int32)(unsafe.Add(a, uint32(cM)))
	bB = ea
	bC = aA
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if bD == cN {
		goto as
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(bD)+uint32(_consts[32]))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+uint32(_consts[32]))))
	if eb != ec {
		goto m
	}
at:
	cO = 1
	bB = bB + cO
	bC = bC + cO
	goto ar
k:
	d5 = 60
	*(*uint8)(unsafe.Add(a, uint32(by))) = uint8(d5)
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bz = d6
	az = by
	goto ap
ao:
	bx = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	d4 = base.B2i32(cC != 118)
	if cC != 118 {
		ao = d4
		aB = B
		ap = av
		aq = bx
		ar = a1
		goto c
	}
	by = bx
	goto k
au:
	if O < 0 {
		ao = cD
		aB = B
		ap = av
		aq = az
		ar = O
		goto c
	}
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = eh + O*12
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+10)))
	bH = a8 | 1
	*(*uint16)(unsafe.Add(a, uint32(a7)+10)) = uint16(bH)
	if a8&96 == 0 {
		ao = a8
		aB = bH
		ap = a7
		aq = az
		ar = O
		goto c
	}
	bI = a8
	bJ = bH
	bK = a7
	bL = az
	bM = O
	goto P
g:
	goto au
m:
	cP = 1
	cQ = base.I32_extend16_s(d8)
	if cQ <= cP {
		goto av
	}
	cR = cQ
aw:
	a6 = 0
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = cK + a6*12
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+7)))
	if ed != cJ {
		goto n
	}
	ee = *(*int32)(unsafe.Add(a, uint32(cS)))
	bE = ee
	bF = aA
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	if bG == cT {
		goto az
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[32]))))
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+uint32(_consts[32]))))
	if ef != eg {
		goto n
	}
aA:
	cU = 1
	bE = bE + cU
	bF = bF + cU
	goto ay
as:
	if bD != 0 {
		goto at
	}
	O = cL
	goto g
av:
	cR = cP
	goto aw
aB:
	O = -1
	goto g
n:
	cV = a6 + 1
	if cV != cR {
		a6 = cV
		goto ax
	}
	goto aB
az:
	if bG != 0 {
		goto aA
	}
	O = a6
	goto g
Q:
	m.StepsLeft = b - 1
	Fn2362(m, e, 25304610, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		S = e
		T = d
		U = s
		V = i
		W = j
		X = bI
		Y = bJ
		Z = ay
		aa = c
		ab = bK
		ac = g
		ad = bL
		ae = aw
		af = bM
		ag = an
		ah = a0
		ai = 2
		goto a
	}
	goto R
S:
	a9 = aw + 1
	cW = base.B2i32(an != a9)
	if an != a9 {
		cu = ao
		cv = cW
		cw = ay
		av = ap
		cx = aq
		aw = a9
		a1 = ar
		goto L
	}
	cX = cW
	cY = a9
	goto T
U:
	cZ = ao
	goto V
W:
	if t == 0 {
		C = s
		y = i
		D = j
		E = t
		F = P
		G = o
		H = k
		I = p
		J = u
		K = n
		L = q
		N = r
		goto b
	}
	if k == 0 {
		C = s
		y = i
		D = j
		E = t
		F = P
		G = o
		H = k
		I = p
		J = u
		K = n
		L = q
		N = r
		goto b
	}
	if j == 1 {
		C = s
		y = i
		D = j
		E = t
		F = P
		G = o
		H = k
		I = p
		J = u
		K = n
		L = q
		N = r
		goto b
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if en&-16 != 64 {
		C = s
		y = i
		D = j
		E = t
		F = P
		G = o
		H = k
		I = p
		J = u
		K = n
		L = q
		N = r
		goto b
	}
	eo = base.B2i32(d == 0)
	if d == 0 {
		Q = eo
		aD = t
		R = u
		goto d
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+242)))
	ep = base.B2i32(uint32(c0) < 2)
	if uint32(c0) < 2 {
		Q = ep
		aD = t
		R = u
		goto d
	}
	bN = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c1 == bN {
		bO = bN
		goto o
	}
	ba = c1
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+5)))
	if eq&32 == 0 {
		goto aD
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	if c2 != 0 {
		ba = c2
		goto aC
	}
	bO = bN
o:
	bb = *(*int32)(unsafe.Add(a, uint32(e)+300))
	er = base.B2i32(bb == 0)
	if bb == 0 {
		Q = er
		aD = bb
		R = u
		goto d
	}
	bP = c + 32
	aC = bb
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int32)(unsafe.Add(a, uint32(aC)))
	bQ = base.B2i32(bO != es)
	if bQ == 0 {
		goto aF
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if bR != 0 {
		aC = bR
		goto aE
	}
	Q = bQ
	aD = bR
	R = bP
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+42)) = uint8(s)
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(n)
	bc = i << 3
	et = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bc | et
	if d == 0 {
		bm = g
		goto f
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*uint8)(unsafe.Add(a, uint32(e)+240)) = uint8(eu)
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	ev = base.B2i32(bd <= 0)
	if bd <= 0 {
		aE = ev
		aF = bc
		aG = Q
		aH = aD
		aI = bd
		aJ = o
		aK = k
		aL = p
		aM = R
		aN = n
		aO = q
		aP = r
		goto e
	}
	be = d + 16
	bS = bd
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(be+1))))
	if ew&32 == 0 {
		goto aH
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if bU == 3 {
		goto aI
	}
	c6 = 25306953
aJ:
	if bU != 0 {
		goto aK
	}
	bV = 25306866
aL:
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	bf = bV
	bg = bc
	bh = Q
	bi = bU
	bj = bS
	bk = R
	goto X
aD:
	bO = ba
	goto o
aF:
	*(*int32)(unsafe.Add(a, uint32(aC))) = bP
	Q = bQ
	aD = aC
	R = bP
	goto d
aH:
	c3 = be + 16
	bT = bS - 1
	c4 = 0
	c5 = base.B2i32(bT == c4)
	if c5 == c4 {
		be = c3
		bS = bT
		goto aG
	}
	aE = c5
	aF = bc
	aG = Q
	aH = c3
	aI = bT
	aJ = o
	aK = k
	aL = p
	aM = R
	aN = n
	aO = q
	aP = r
	goto e
aI:
	c6 = 25306866
	goto aJ
aK:
	bV = c6
	goto aL
Y:
	m.StepsLeft = b - 1
	Fn2362(m, e, 25204277, g)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		S = e
		T = d
		U = bf
		V = bg
		W = bh
		X = bi
		Y = bj
		Z = o
		aa = c
		ab = k
		ac = g
		ad = p
		ae = bk
		af = n
		ag = q
		ah = r
		ai = 3
		goto a
	}
	goto Z
ab:
	m.StepsLeft = b - 1
	Fn2362(m, e, 25304662, 0)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		S = e
		T = d
		U = C
		V = y
		W = D
		X = E
		Y = F
		Z = G
		aa = c
		ab = H
		ac = g
		ad = I
		ae = J
		af = K
		ag = L
		ah = N
		ai = 4
		goto a
	}
	goto ac
ad:
	eE = base.B2i32(d == 0)
	if d == 0 {
		bm = g
		goto f
	}
	c7 = eE
	goto ae
af:
	eG = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = eG
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn2539(m, bl, d)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		S = bl
		T = d
		U = aE
		V = aF
		W = aG
		X = aH
		Y = aI
		Z = aJ
		aa = c
		ab = aK
		ac = g
		ad = aL
		ae = aM
		af = aN
		ag = aO
		ah = aP
		ai = 5
		goto a
	}
	goto ai
aj:
	as = 0
	m.StepsLeft = b - 1
	Fn3013(m, b8, as, as, as, b9, ca, as, as, cb, as, 2)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		S = b8
		T = b9
		U = ca
		V = c8
		W = cb
		X = c9
		Y = da
		Z = db
		aa = dc
		ab = dd
		ac = cc
		ad = de
		ae = df
		af = dg
		ag = dh
		ah = di
		ai = 6
		goto a
	}
	goto ak
al:
	m.G0 = bm + 32
	goto am
}
func Fn3079(m *base.Module, l0 int32, l1 int32) {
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
	cU = Fn2513(m, e, bw, n, aa)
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
	Fn2362(m, e, 25290541, 0)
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
	Fn2362(m, e, 25172635, 0)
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
	c6 = Fn3300(m, e, c)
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
	dd = Fn2318(m, l, 80)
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
	di = Fn2318(m, l, P)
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
	aP = 25201031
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
	dF = Fn2380(m, aO, aP, ac)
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
	d6 = Fn2318(m, l, ah)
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
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(cc&255)+uint32(_consts[32]))))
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
	eg = Fn3147(m, l, aD, 0)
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
	Fn2882(m, l, S)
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
func Fn3115(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = 28492984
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
	cA = Fn2533(m, c, 98, K, J, H)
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
	cK = Fn2533(m, e, 96, O, P, 0)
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
	cY = Fn2302(m, Z)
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
	df = Fn3096(m, h, 97, i, U, 0, d, U)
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
	Fn2362(m, ao, 25167818, 0)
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
	Fn2537(m, aq, W, X)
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
	Fn2521(m, p, aT, X, W)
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
func Fn3293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bv, bw, bx, by, bz, h, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var v, f, y, d, c, aO, aP, aq, aQ, bJ, bK, bL, bM, bN, bO, bP int32
	var g, bQ, bR, bS, w, W, i, bT, aR, X, Y, bU, aS, bV, H, bW int32
	var aT, aU, Z, aa, bX, aV, aW, bY, bZ, aX, b0, b1, aY, ar, b2, aZ int32
	var a0, ab, I, b3, b4, b5, as, b6, a1, ac, b7, b8, A, b9, ca, ad int32
	var cb, cc, cd, B, ce, cf, cg, ae, af, ch, ci, cj, t, ck, a2, cl int32
	var ag, at, cm, cn, co, au, cp, cq, cr, av, cs, ct, cu, C, a3, a4 int32
	var aw, a5, ax, cv, cw, ah, cx, cy, cz, a6, ay, J, a7, cA, a8, a9 int32
	var ai, e, aj, cB, cC, ba, cD, cE, az, cF, bb, bc, bd, aA, aB, aC int32
	var cG, cH, be, bf, aD, aE, bg, bh, bi, cI, D, ak, aF, al, cJ, cK int32
	var cL, x, cM, bj, aG, bk, aH, cN, cO, bl, aI, K, L, cP, bm, aJ int32
	var aK, am, cQ, bn, N, O, bo, bp, bq, P, Q, R, E, S, T, cR int32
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
	w = aO
	W = aP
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
		ay = w
		J = as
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
	ae = ad
	af = A
	z = u
K:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
	t = af
M:
	ck = m.G1
	if ck == 0 {
		goto N
	}
	ag = ae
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
	aw = au
	a5 = t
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
	ay = aw
	J = a6
	a7 = ax
	aN = aM
B:
	cA = m.G1
	if cA == 0 {
		goto X
	}
	a9 = a7
Y:
	ai = ay
	e = J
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
	E = bq
	S = e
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
	aO = bE
	aP = bF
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
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = o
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
	w = 0
	W = bS
	i = bR
	goto m
n:
	if W != 0 {
		P = f
		Q = d
		R = c
		E = w
		S = W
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
	Fn2362(m, v, 25194284, aW)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		j = f
		k = d
		l = c
		n = w
		o = Z
		p = aa
		s = u
		q = aW
		goto a
	}
	goto s
t:
	m.StepsLeft = b - 1
	Fn2882(m, i, y)
	a = m.M
	b = m.StepsLeft
	aX = 1
	b0 = m.G1
	if b0 == aX {
		j = f
		k = d
		l = c
		n = w
		o = Z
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
	b4 = Fn2318(m, i, 44)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		j = f
		k = d
		l = c
		n = w
		o = ab
		p = I
		s = u
		q = 2
		goto a
	}
	as = b4
	goto A
D:
	b8 = *(*int32)(unsafe.Add(a, _consts[19]))
	A = base.B2i32(b8 == 0)
	goto E
F:
	if A != 0 {
		aw = w
		a5 = A
		ax = ac
		aM = u
		goto S
	}
	ca = *(*int32)(unsafe.Add(a, _consts[20]))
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
		n = ad
		o = A
		p = ac
		s = u
		q = 3
		goto a
	}
	B = cc
	goto I
J:
	cf = *(*int32)(unsafe.Add(a, _consts[21]))
	if uint32(cf) <= 43 {
		goto am
	}
an:
	aL = *(*int64)(unsafe.Add(a, _consts[22]))
	if aL <= 0 {
		an = aL
		goto d
	}
	br = base.I64_extend_i32_s(B)
	F = int64(*(*uint32)(unsafe.Add(a, _consts[23])))
	if aL-br <= F {
		goto ao
	}
	*(*int32)(unsafe.Add(a, _consts[24])) = 0
	an = F
d:
	cg = *(*int32)(unsafe.Add(a, _consts[25]))
	ae = 0
	af = cg
	z = an
	goto K
am:
	*(*int32)(unsafe.Add(a, _consts[21])) = 44
	goto an
ao:
	*(*int32)(unsafe.Add(a, _consts[24])) = 1
	bs = *(*int64)(unsafe.Add(a, _consts[26]))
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
	E = 0
	S = A
	T = B
	V = F
	goto b
L:
	m.StepsLeft = b - 1
	ci = m.T0[af].(func(*base.Module, int32) int32)(m, B)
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
		E = ae
		S = t
		T = a2
		V = z
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, _consts[27]))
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
		n = ag
		o = t
		p = at
		s = z
		q = 5
		goto a
	}
	au = cn
	goto Q
R:
	cq = 28492568
	cr = *(*int32)(unsafe.Add(a, _consts[23]))
	av = cr + au
	*(*int32)(unsafe.Add(a, _consts[23])) = av
	cs = *(*int32)(unsafe.Add(a, _consts[28]))
	if uint32(cs) < uint32(av) {
		goto ap
	}
aq:
	ct = 28492604
	cu = *(*int32)(unsafe.Add(a, _consts[29]))
	C = cu + 1
	*(*int32)(unsafe.Add(a, _consts[29])) = C
	a3 = *(*int32)(unsafe.Add(a, _consts[30]))
	a4 = base.B2i32(uint32(C) <= uint32(a3))
	if uint32(C) <= uint32(a3) {
		ai = C
		e = t
		aj = a4
		ao = z
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[30])) = C
	ai = C
	e = t
	aj = a4
	ao = z
	goto f
ap:
	*(*int32)(unsafe.Add(a, _consts[28])) = av
	goto aq
T:
	cw = *(*int32)(unsafe.Add(a, _consts[25]))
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
		n = aw
		o = ah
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
		E = ay
		S = J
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
	cD = Fn3294(m, i, y, ba)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == ba {
		j = f
		k = d
		l = c
		n = ai
		o = e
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
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(cG)+uint32(_consts[33]))))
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
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+uint32(_consts[33]))))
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
	cK = Fn2318(m, i, ap)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		j = D
		k = ak
		l = c
		n = aF
		o = e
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
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bk&255)+uint32(_consts[33]))))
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
	Fn2882(m, i, y)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		j = P
		k = Q
		l = R
		n = E
		o = S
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
func Fn3391(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bd = 25385165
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
	eB = Fn2312(m, E, bW)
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
	fn = Fn2312(m, F, bX)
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
	bp = 25349524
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
	fY = Fn2312(m, G, bY)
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
	gL = Fn2312(m, H, bZ)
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
	bI = 25369454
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
	Fn2307(m, bH, bI, aV)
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
	i0 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+16)))
	dl = *(*int32)(unsafe.Add(a, uint32(h)))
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
	hZ = Fn2318(m, ai, a8)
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
	h3 = Fn2302(m, a8)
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
	Fn2314(m, h)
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
	iC = Fn2518(m, e)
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
	iH = Fn3096(m, ak, 71, bV, al, 0, a5, -7)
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
func Fn3543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c0, c1, c2, c3, c4, c, c5, c6, c7, c8, c9, da, db, dc, dd int32
	var de, df, dg, K, f, l, L, aN, bn, aO, aP, aQ, aR, aS, bo, dh int32
	var di, dj, dk, dl, dm, dn, n, do, dp, dq, ap, aT, dr, bp, bq, br int32
	var ad, bs, aq, bt, bu, ae, ds, bv, bw, o, ar, k, dt, aU, du, dv int32
	var dw, bx, dx, by, bz, aV, aW, aX, dy, bA, dz, dA, dB, dC, dD, bB int32
	var dE, dF, as, at, dG, dH, dI, dJ, dK, dL, dM, dN, bC, dO, dP, bD int32
	var dQ, dR, dS, dT, dU, dV, dW, dX, bE, dY, dZ, d0, aY, d1, bF, af int32
	var S, d2, bG, au, av, N, d3, bH, aZ, bI, a0, d4, d5, bJ, bK, a1 int32
	var t, u, v, O, w, d6, aw, d7, d8, ax, d9, a2, ea, eb, bL, ec int32
	var p, ed, ee, ag, ef, bM, eg, eh, ei, ay, ej, bN, a3, ek, el, em int32
	var en, P, eo, ep, bO, az, aA, eq, bP, er, es, et, eu, ev, bQ, ew int32
	var ex, T, a4, ey, ez, eA, eB, eC, eD, eE, a5, eF, eG, bR, eH, ah int32
	var bS, bT, eI, bU, eJ, eK, eL, eM, eN, a6, eO, bV, eP, h, a7, eQ int32
	var eR, eS, eT, bW, eU, bX, a8, eV, bY, eW, eX, bZ, b0, ai, eY, b1 int32
	var b2, b3, b4, eZ, e0, e1, e2, e3, e4, b5, e5, e6, e7, e8, e9, b6 int32
	var U, fa, b7, aj, Q, b8, b9, ca, q, ak, fb, cb, cc, e, aB, r int32
	var fc, a9, fd, fe, ff, cd, fg, ce, cf, ba, bb, bc, fh, fi, fj, fk int32
	var fl, fm, cg, fn, fo, aC, aD, fp, fq, fr, fs, ft, fu, fv, fw, ch int32
	var fx, fy, ci, fz, fA, fB, fC, fD, fE, fF, fG, cj, fH, fI, fJ, bd int32
	var fK, be, fL, aE, ck, cl, cm, i, j, al, fM, cn, co, aF, aG, fN int32
	var cp, cq, fO, bf, bg, bh, bi, fP, cr, fQ, fR, cs, ct, bj, V, fS int32
	var fT, cu, cv, cw, cx, cy, cz, W, X, Y, Z, aa, fU, cA, bk, cB int32
	var cC, cD, cE, cF, cG, cH, cI, aH, cJ, fV, fW, fX, fY, x, y, z int32
	var A, B, C, D, E, F, G, fZ, f0, f1, f2, f3, f4, d, f5, f6 int32
	var f7 int32
	var cK, f8, f9, cL, bl, cM, am, cN, cO, aI, cP, cQ, cR, an, aJ, cS int64
	var cT, cU, H, bm, cV, R, ab, aK, cW, cX, ao, g, aL, cY, ac, aM int64
	var cZ, I, J int64
	s = 0
	cK = 0
	c0 = m.G1
	if c0 == 2 {
		goto n
	}
	K = l0
	f = l1
	l = l2
	L = l3
	aN = l4
	bn = s
	cL = cK
	aO = s
	aP = s
	aQ = s
	aR = s
	aS = s
	bl = cK
	bo = s
o:
	dh = m.G1
	if dh == 2 {
		goto p
	}
	n = s
q:
	do = m.G1
	if do == 0 {
		goto r
	}
	ap = bn
	aT = bo
s:
	dr = m.G1
	if dr == 0 {
		goto t
	}
	bp = ap
	cM = cL
	bq = aP
	br = aS
u:
	ad = bp
	am = cM
	bs = aO
	aq = bq
	bt = aQ
	bu = aR
	ae = br
	cN = bl
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = m.G1
	if ds == 0 {
		goto w
	}
	o = bs
	ar = bt
	k = bu
	aI = cN
x:
	dt = m.G1
	if dt == 0 {
		goto y
	}
	aU = ar
z:
	du = m.G1
	if du == 0 {
		goto A
	}
	aW = o
	aX = aU
B:
	dy = m.G1
	bA = 0
	if base.B2i32(dy == bA)|base.B2i32(n == bA) != 0 {
		goto C
	}
	bF = aX
D:
	af = aW
	S = bF
c:
	d2 = m.G1
	if d2 == 0 {
		goto E
	}
	cQ = am
	bG = ae
	cR = aI
F:
	an = cQ
	au = af
	av = S
	N = bG
	aJ = cR
G:
	d3 = m.G1
	if d3 == 0 {
		goto H
	}
	bI = ad
	a0 = aq
I:
	d4 = m.G1
	if d4 == 0 {
		goto J
	}
	bK = bI
	cT = an
	cU = aJ
K:
	a1 = bK
	H = cT
	t = au
	u = a0
	v = av
	O = k
	w = N
	bm = cU
h:
	d6 = m.G1
	if d6 == 0 {
		goto L
	}
	aw = a1
	R = bm
M:
	d7 = m.G1
	if d7 == 0 {
		goto N
	}
	ax = K
O:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(n == 1) != 0 {
		goto P
	}
	bL = ax
Q:
	ec = m.G1
	if ec == 0 {
		goto R
	}
	p = bL
S:
	ed = m.G1
	if ed == 0 {
		goto T
	}
	ag = aw
U:
	ef = m.G1
	if ag != 0 {
		goto V
	}
	bM = 1
W:
	if bM != 0 {
		goto X
	}
	a3 = ag
Y:
	ek = m.G1
	if ek != 0 {
		goto Z
	}
	ab = H + 1
aa:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(n == 3) != 0 {
		goto ab
	}
	P = O
ac:
	eo = m.G1
	if eo == 0 {
		goto ad
	}
	az = a3
	aK = ab
	aA = P
i:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(n == 4) != 0 {
		goto ae
	}
af:
	e9 = m.G1
	if e9 == 0 {
		goto ag
	}
	b6 = az
	cW = aK
	U = aA
ah:
	fa = m.G1
	if fa == 0 {
		goto ai
	}
	cX = cW
	b7 = v
	ao = R
aj:
	aj = f
	Q = l
	b8 = b6
	g = cX
	b9 = t
	ca = u
	q = b7
	ak = w
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = m.G1
	if fb == 0 {
		goto al
	}
	e = b8
	aB = b9
	r = ca
am:
	fc = m.G1
	if fc == 0 {
		goto an
	}
	a9 = aB
ao:
	fd = m.G1
	if fd == 0 {
		goto ap
	}
	bb = a9
	bc = r
aq:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(n == 5) != 0 {
		goto ar
	}
	be = bb
as:
	fL = m.G1
	if fL == 0 {
		goto at
	}
	cl = e
	cm = bc
au:
	i = cl
	j = be
	al = cm
d:
	fM = m.G1
	if fM == 0 {
		goto av
	}
	aF = al
	aG = ak
aw:
	fN = m.G1
	if fN == 0 {
		goto ax
	}
	bh = aF
	bi = aG
ay:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(n == 6) != 0 {
		goto az
	}
	cs = i
aA:
	ct = bh
	bj = bi
	V = cs
aB:
	fS = m.G1
	if fS == 0 {
		goto aC
	}
	cY = g
	cy = ct
	cz = q
aD:
	W = V
	ac = cY
	X = j
	Y = cy
	Z = cz
	aa = bj
e:
	fU = m.G1
	if fU == 0 {
		goto aE
	}
	cB = aj
	cC = Q
aF:
	cD = cB
	cE = cC
	cF = W
	aM = ac
	cG = X
	cH = Y
	cI = Z
	aH = U
	cJ = aa
	cZ = ao
aG:
	fV = m.G1
	if fV == 0 {
		goto aH
	}
aI:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(n == 7) != 0 {
		goto aJ
	}
j:
	m.StepsLeft = b
	return
n:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + -64
	c4 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	da = *(*int32)(unsafe.Add(a, uint32(c)+32))
	db = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+44))
	de = *(*int32)(unsafe.Add(a, uint32(c)+48))
	f9 = *(*int64)(unsafe.Add(a, uint32(c)+52))
	df = *(*int32)(unsafe.Add(a, uint32(c)+60))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = c5
	f = dg
	l = c6
	L = c7
	aN = c8
	bn = c9
	cL = f8
	aO = da
	aP = db
	aQ = dc
	aR = dd
	aS = de
	bl = f9
	bo = df
	goto o
a:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = G
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aT
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - -64
	m.StepsLeft = b
	return
p:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	n = dn
	goto q
r:
	dp = *(*int32)(unsafe.Add(a, uint32(K)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+20))
	ap = base.B2i32(0 < f)
	aT = dq
	goto s
t:
	if ap != 0 {
		bp = l
		cM = 0
		bq = f
		br = 0
		goto u
	}
	a1 = ap
	H = 0
	t = aO
	u = aP
	v = aQ
	O = aR
	w = aS
	bm = bl
	goto h
w:
	bv = *(*int32)(unsafe.Add(a, uint32(ad)))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv)+16)))
	cO = int64(1) << (uint(base.I64_extend_i32_u(bw)) % 64) & -6148914691236517206
	o = bw
	ar = base.B2i32(cO != 0)
	k = bv
	aI = cO
	goto x
y:
	if ar != 0 {
		an = am
		au = o
		av = ar
		N = ae
		aJ = aI
		goto G
	}
	aU = base.B2i32(o&2 == 0)
	goto z
A:
	if aU != 0 {
		goto aK
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(k)+18)))
	if dv == 1 {
		dw = *(*int32)(unsafe.Add(a, uint32(k)+12))
		af = o
		S = dw
		goto c
	}
aK:
	if o&16 != 0 {
		goto aL
	}
	bz = 0
	aV = o & 1
	if aV != 0 {
		af = aV
		S = bz
		goto c
	}
	aW = aV
	aX = bz
	goto B
aL:
	bx = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dx = base.B2i32(o&1024 == 0)
	if o&1024 == 0 {
		af = dx
		S = bx
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(k)))
	af = by
	S = bx + by
	goto c
C:
	dz = m.G1
	if dz == 2 {
		goto aM
	}
	as = k
	at = 1
aN:
	dG = m.G1
	dH = m.G1
	if dH == 2 {
		goto aO
	}
	bC = 0
aP:
	if base.B2i32(dG == 0)|base.B2i32(bC == 0) != 0 {
		goto aQ
	}
	bD = at
aR:
	dQ = m.G1
	if dQ == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d1 = m.G1
	if d1 == 1 {
		x = K
		y = f
		z = l
		A = ad
		I = am
		B = aW
		C = aq
		D = aX
		E = k
		F = ae
		J = aI
		G = 0
		goto a
	}
	bF = aY
	goto D
aM:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 8
	dD = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(bB)))
	dF = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	as = dE
	at = dF
	goto aN
aT:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = as
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = at
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 8
	aY = 0
	goto f
aO:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	bC = dN
	goto aP
aQ:
	m.StepsLeft = b - 1
	dO = Fn2311(m, as, at)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto aT
	}
	bD = dO
	goto aR
aS:
	if bD != 0 {
		dR = *(*int32)(unsafe.Add(a, uint32(as)+12))
		aY = dR
		goto f
	}
	aY = 0
	goto f
E:
	cP = base.I64_extend_i32_s(S)
	cQ = cP + am
	bG = ae + 1
	cR = cP
	goto F
H:
	bH = ad + 4
	aZ = aq - 1
	if aZ != 0 {
		ad = bH
		am = an
		bs = au
		aq = aZ
		bt = av
		bu = k
		ae = N
		cN = aJ
		goto v
	}
	bI = bH
	a0 = aZ
	goto I
J:
	d5 = base.B2i32(N < 2)
	if N < 2 {
		a1 = d5
		H = an
		t = au
		u = a0
		v = av
		O = k
		w = N
		bm = aJ
		goto h
	}
	bJ = N - 1
	cS = base.I64_extend_i32_s(L) * base.I64_extend_i32_u(bJ)
	bK = bJ
	cT = cS + an
	cU = cS
	goto K
L:
	cV = int64(*(*int32)(unsafe.Add(a, uint32(aT)+128)))
	aw = base.B2i32(H <= cV)
	R = cV
	goto M
N:
	if aw != 0 {
		p = K
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 18
	d8 = *(*int32)(unsafe.Add(a, uint32(K)))
	ax = d8
	goto O
P:
	a2 = 1
	m.StepsLeft = b - 1
	ea = Fn2366(m, ax, 25253090, -1, a2, 0)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == a2 {
		x = ax
		y = f
		z = l
		A = aw
		I = H
		B = t
		C = u
		D = v
		E = O
		F = w
		J = R
		G = a2
		goto a
	}
	bL = ea
	goto Q
R:
	m.StepsLeft = b
	return
T:
	ee = *(*int32)(unsafe.Add(a, _consts[34]))
	ag = ee
	goto U
V:
	bM = ef
	goto W
X:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(n == 2) != 0 {
		goto aU
	}
	ay = ag
aV:
	ej = m.G1
	if ay != 0 {
		goto aW
	}
	bN = 1
aX:
	if bN == 0 {
		az = ay
		aK = H
		aA = O
		goto i
	}
	a3 = ay
	goto Y
aU:
	m.StepsLeft = b - 1
	eh = Fn2296(m)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		x = p
		y = f
		z = l
		A = ag
		I = H
		B = t
		C = u
		D = v
		E = O
		F = w
		J = R
		G = 2
		goto a
	}
	ay = eh
	goto aV
aW:
	bN = ej
	goto aX
Z:
	ab = H
	goto aa
ab:
	m.StepsLeft = b - 1
	em = Fn2302(m, ab)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		x = p
		y = f
		z = l
		A = a3
		I = ab
		B = t
		C = u
		D = v
		E = O
		F = w
		J = R
		G = 3
		goto a
	}
	P = em
	goto ac
ad:
	ep = base.B2i32(P == 0)
	if P == 0 {
		az = ep
		aK = ab
		aA = P
		goto i
	}
	bO = base.B2i32(0 < f)
	if 0 < f {
		b6 = bO
		cW = ab
		U = P
		goto ah
	}
	cD = f
	cE = l
	cF = bO
	aM = 0
	cG = t
	cH = u
	cI = v
	aH = P
	cJ = w
	cZ = R
	goto aG
ae:
	bP = 0
	er = m.G1
	if er == 2 {
		goto aY
	}
	T = p
	a4 = bP
aZ:
	ey = m.G1
	if ey == 2 {
		goto a0
	}
	a5 = bP
a1:
	eF = m.G1
	eG = m.G1
	if eG != 0 {
		goto a2
	}
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+17)))
	ah = bR
	bS = base.B2i32(eH&144 == 0)
a3:
	if bS != 0 {
		goto a4
	}
	bT = 1
a5:
	if bT != 0 {
		goto a6
	}
a7:
	eM = m.G1
	if eM == 0 {
		goto a8
	}
a9:
	a6 = ah
ba:
	eO = m.G1
	if eO == 0 {
		goto bb
	}
	h = T
	a7 = a6
bc:
	eQ = m.G1
	if eQ == 0 {
		goto bd
	}
	a8 = a7
be:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(a5 == 1) != 0 {
		goto bf
	}
bg:
	eX = m.G1
	if eX == 0 {
		goto bh
	}
b:
	e8 = m.G1
	if e8 == 1 {
		x = p
		y = f
		z = l
		A = az
		I = aK
		B = t
		C = u
		D = v
		E = aA
		F = w
		J = R
		G = 4
		goto a
	}
	goto af
aY:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 8
	ev = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ex = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	T = ew
	a4 = ex
	goto aZ
k:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = b4
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b2
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = b3
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 8
	goto b
a0:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	a5 = eE
	goto a1
a2:
	ah = a4
	bS = a4
	goto a3
a4:
	bT = eF
	goto a5
a6:
	eI = m.G1
	bU = 0
	if base.B2i32(eI == bU)|base.B2i32(a5 == bU) != 0 {
		goto bi
	}
bj:
	eK = m.G1
	if eK == 0 {
		goto bk
	}
	goto a7
bi:
	m.StepsLeft = b - 1
	Fn2367(m, ah)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		b2 = T
		b3 = ah
		b4 = 0
		goto k
	}
	goto bj
bk:
	eL = *(*int32)(unsafe.Add(a, uint32(T)))
	a6 = eL
	goto ba
a8:
	eN = 1
	*(*uint16)(unsafe.Add(a, uint32(ah)+16)) = uint16(eN)
	goto a9
bb:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = 7
	bV = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+83)))
	h = bV
	a7 = eP
	goto bc
bd:
	if a7 != 0 {
		goto b
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+84)))
	if eR != 0 {
		goto b
	}
	eS = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+83)) = uint8(eS)
	eT = *(*int32)(unsafe.Add(a, uint32(h)+220))
	if 0 < eT {
		goto bl
	}
bm:
	bW = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+332)) = uint16(bW)
	eU = *(*int32)(unsafe.Add(a, uint32(h)+328))
	*(*int32)(unsafe.Add(a, uint32(h)+328)) = eU + 1
	bX = *(*int32)(unsafe.Add(a, uint32(h)+288))
	if bX == bW {
		goto b
	}
	a8 = bX
	goto be
bl:
	*(*int32)(unsafe.Add(a, uint32(h)+320)) = 1
	goto bm
bf:
	m.StepsLeft = b - 1
	Fn2362(m, a8, 25167818, 0)
	a = m.M
	b = m.StepsLeft
	bY = 1
	eW = m.G1
	if eW == bY {
		b2 = h
		b3 = a8
		b4 = bY
		goto k
	}
	goto bg
bh:
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+288))
	*(*int32)(unsafe.Add(a, uint32(bZ)+12)) = 7
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+164))
	if b0 == 0 {
		goto b
	}
	ai = b0
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = 7
	eY = *(*int32)(unsafe.Add(a, uint32(ai)+40))
	*(*int32)(unsafe.Add(a, uint32(ai)+40)) = eY + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)+164))
	if b1 != 0 {
		ai = b1
		goto bn
	}
	goto b
ag:
	m.StepsLeft = b
	return
ai:
	cX = 0
	b7 = 0
	ao = base.I64_extend_i32_u(L)
	goto aj
al:
	cb = *(*int32)(unsafe.Add(a, uint32(Q)))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(cb)+16)))
	e = cb
	aB = base.B2i32(int64(1)<<(uint(base.I64_extend_i32_u(cc))%64)&-6148914691236517206 != 0)
	r = cc
	goto am
an:
	if aB != 0 {
		W = e
		ac = g
		X = aB
		Y = r
		Z = q
		aa = ak
		goto e
	}
	a9 = base.B2i32(r&2 == 0)
	goto ao
ap:
	if a9 != 0 {
		goto bo
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if fe == 1 {
		ff = *(*int32)(unsafe.Add(a, uint32(e)+12))
		i = e
		j = ff
		al = r
		goto d
	}
bo:
	if r&16 != 0 {
		goto bp
	}
	cf = 0
	ba = r & 1
	if ba != 0 {
		i = e
		j = cf
		al = ba
		goto d
	}
	bb = cf
	bc = ba
	goto aq
bp:
	cd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fg = base.B2i32(r&1024 == 0)
	if r&1024 == 0 {
		i = e
		j = cd
		al = fg
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	i = e
	j = cd + ce
	al = ce
	goto d
ar:
	fi = m.G1
	if fi == 2 {
		goto bq
	}
	aC = e
	aD = 1
br:
	fp = m.G1
	fq = m.G1
	if fq == 2 {
		goto bs
	}
	ch = 0
bt:
	if base.B2i32(fp == 0)|base.B2i32(ch == 0) != 0 {
		goto bu
	}
	ci = aD
bv:
	fz = m.G1
	if fz == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fK = m.G1
	if fK == 1 {
		x = p
		y = aj
		z = Q
		A = e
		I = g
		B = bb
		C = bc
		D = q
		E = U
		F = ak
		J = ao
		G = 5
		goto a
	}
	be = bd
	goto as
bq:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 8
	fm = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(cg)))
	fo = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	aC = fn
	aD = fo
	goto br
bx:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = 0
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 4
	fG = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aC
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = aD
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 8
	bd = 0
	goto g
bs:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	ch = fw
	goto bt
bu:
	m.StepsLeft = b - 1
	fx = Fn2311(m, aC, aD)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto bx
	}
	ci = fx
	goto bv
bw:
	if ci != 0 {
		fA = *(*int32)(unsafe.Add(a, uint32(aC)+12))
		bd = fA
		goto g
	}
	bd = 0
	goto g
at:
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	ck = base.B2i32(aE == 0)
	if aE == 0 {
		W = aE
		ac = g
		X = be
		Y = ck
		Z = q
		aa = ak
		goto e
	}
	cl = aE
	cm = ck
	goto au
av:
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(i)+16)))
	co = 514
	aF = cn
	aG = base.B2i32(cn&co != co)
	goto aw
ax:
	if aG != 0 {
		bf = aG
		goto l
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(i)+18)))
	cq = base.B2i32(cp != 1)
	if cp != 1 {
		bf = cq
		goto l
	}
	fO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ct = aF
	bj = cq
	V = fO
	goto aB
l:
	bg = aF & 1
	if bg != 0 {
		W = i
		ac = g
		X = j
		Y = bg
		Z = q
		aa = bf
		goto e
	}
	bh = bg
	bi = bf
	goto ay
az:
	cr = 1
	m.StepsLeft = b - 1
	fQ = Fn2311(m, i, cr)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == cr {
		x = p
		y = aj
		z = Q
		A = i
		I = g
		B = j
		C = bh
		D = q
		E = U
		F = bi
		J = ao
		G = 6
		goto a
	}
	cs = fQ
	goto aA
aC:
	fT = base.B2i32(V == 0)
	if V == 0 {
		W = V
		ac = g
		X = j
		Y = fT
		Z = q
		aa = bj
		goto e
	}
	if L <= 0 {
		aL = g
		goto m
	}
	if q == 0 {
		aL = g
		goto m
	}
	if L != 0 {
		goto by
	}
bz:
	aL = g + ao
m:
	cu = 0
	cv = base.B2i32(j == cu)
	if cv == cu {
		goto bA
	}
	cx = cv
bB:
	cY = base.I64_extend_i32_s(j) + aL
	cy = cx
	cz = 1
	goto aD
by:
	base.MemoryCopy(m, U+base.I32_wrap_i64(g), aN, L)
	goto bz
bA:
	cw = U + base.I32_wrap_i64(aL)
	base.MemoryCopy(m, cw, V, j)
	cx = cw
	goto bB
aE:
	cA = Q + 4
	bk = aj - 1
	if bk != 0 {
		aj = bk
		Q = cA
		b8 = W
		g = ac
		b9 = X
		ca = Y
		q = Z
		ak = aa
		goto ak
	}
	cB = bk
	cC = cA
	goto aF
aH:
	fW = 0
	*(*uint8)(unsafe.Add(a, uint32(aH+base.I32_wrap_i64(aM)))) = uint8(fW)
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2460(m, p, aH, aM, 1448, 16)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		x = p
		y = cD
		z = cE
		A = cF
		I = aM
		B = cG
		C = cH
		D = cI
		E = aH
		F = cJ
		J = cZ
		G = 7
		goto a
	}
	goto j
	goto j
}
func Fn3725(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bi, bj, bk, bl, bm, h, bn, bo, bp, bq, br, bs, bt, bu, G int32
	var c, aE, aF, aG, aH, aI, A, bv, bw, bx, by, bz, bA, bB, e, bC int32
	var bD, B, ao, Q, ap, C, bE, R, bF, bG, bH, bI, y, S, f, H int32
	var g, bJ, aJ, aK, bK, bL, aq, bM, bN, T, bO, bP, bQ, I, J, bR int32
	var aL, bS, bT, aM, bU, U, bV, aN, V, bW, aO, aP, W, K, bX, bY int32
	var bZ, i, b0, b1, aQ, b2, L, b3, ar, aR, aS, aT, X, Y, Z, b4 int32
	var as, b5, aU, b6, aV, aW, at, b7, aX, aY, au, av, aZ, a0, a1, a2 int32
	var a3, aw, ax, a4, a5, a6, aa, d, j, z, k, b8, a7, D, ab, b9 int32
	var ca, ac, cb, cc, ad, cd, ce, cf, ay, cg, ch, ci, cj, ck, a8, a9 int32
	var ba, az, cl, cm, ae, cn, co, N, O, cp, cq, af, cr, cs, ag, ct int32
	var cu, cv, aA, cw, cx, cy, cz, cA, bb, bc, bd, cB, cC, ah, cD, cE int32
	var cF, be, cG, ai, E, cH, cI, aj, cJ, cK, cL, aB, cM, cN, cO, cP int32
	var cQ, bf, bg, bh, cR, cS, ak, cT, cU, cV, aC, al, am, cW, an, cX int32
	var l, n, o, p, q, r, s, t, cY, cZ, c0, c1, c2, c3, u, c4 int32
	var c5, c6 int32
	var c7, F, aD, P, v, w int64
	_, _, _, _, _, _ = ch, cj, cx, cz, cN, cP
	x = 0
	bi = m.G1
	if bi == 2 {
		goto g
	}
	G = l0
	c = l1
	aE = x
	aF = x
	aG = x
	aH = x
	aI = x
	F = 0
	A = x
h:
	bv = m.G1
	if bv == 2 {
		goto i
	}
	e = x
j:
	bC = m.G1
	if bC == 0 {
		goto k
	}
	Q = aE
	ap = aF
	C = aI
l:
	bE = m.G1
	if bE == 0 {
		goto m
	}
	y = G
	S = Q
	f = ap
	H = aG
	g = aH
n:
	bJ = m.G1
	aJ = 0
	if base.B2i32(bJ == aJ)|base.B2i32(e == aJ) != 0 {
		goto o
	}
	aq = S
p:
	bM = m.G1
	if bM == 0 {
		goto q
	}
	T = aq
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	I = T
	J = H
t:
	bR = m.G1
	if J != 0 {
		goto u
	}
	aL = 1
v:
	if aL == 0 {
		V = J
		goto d
	}
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	U = J
x:
	bV = m.G1
	if bV == 0 {
		goto y
	}
	V = U
d:
	bW = m.G1
	if bW == 0 {
		goto z
	}
	W = y
	P = F
	K = A
A:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	i = V
C:
	b0 = m.G1
	if b0 == 0 {
		goto D
	}
	a4 = W
	a5 = I
	a6 = g
E:
	aa = a4
	d = a5
	j = i
	z = a6
	v = P
	k = K
b:
	b8 = m.G1
	if b8 == 0 {
		goto F
	}
	D = aa
	ab = f
G:
	b9 = m.G1
	if b9 == 0 {
		goto H
	}
	ac = ab
I:
	cb = m.G1
	if cb == 0 {
		goto J
	}
	ad = ac
K:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
	ay = z
M:
	cg = m.G1
	if cg == 0 {
		goto N
	}
	a9 = ad
O:
	ba = a9
	az = ay
P:
	cl = m.G1
	if cl == 0 {
		goto Q
	}
	ae = ba
R:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
T:
	N = ae
	O = az
U:
	cp = m.G1
	if cp == 0 {
		goto V
	}
	af = D
W:
	cr = m.G1
	if cr == 0 {
		goto X
	}
	ag = af
Y:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 5) != 0 {
		goto Z
	}
	aA = ag
aa:
	cw = m.G1
	if cw == 0 {
		goto ab
	}
	bc = aA
ac:
	bd = bc
ad:
	cB = m.G1
	if cB == 0 {
		goto ae
	}
	ah = bd
af:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
ah:
	cF = m.G1
	if cF == 0 {
		goto ai
	}
	ai = ah
	E = c
aj:
	cH = m.G1
	if cH == 0 {
		goto ak
	}
	aj = ai
al:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
	aB = aj
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	bg = aB
ap:
	bh = bg
aq:
	cR = m.G1
	if cR == 0 {
		goto ar
	}
	ak = bh
as:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(e == 8) != 0 {
		goto at
	}
au:
	cV = m.G1
	if cV == 0 {
		an = d
		goto c
	}
	aC = ak
	al = E
	am = d
e:
	cW = m.G1
	if cW == 0 {
		goto av
	}
aw:
	an = am
c:
	cX = m.G1
	if cX == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 40
	bm = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	br = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c7 = *(*int64)(unsafe.Add(a, uint32(h)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	G = bn
	c = bu
	aE = bo
	aF = bp
	aG = bq
	aH = br
	aI = bs
	F = c7
	A = bt
	goto h
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = t
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = s
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 40
	m.StepsLeft = b
	return 0
i:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	e = bB
	goto j
k:
	bD = m.G0
	B = bD - 32
	m.G0 = B
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = ao
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = aD
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = aD
	*(*int64)(unsafe.Add(a, uint32(B))) = aD
	Q = ao
	ap = base.B2i32(c == ao)
	C = B
	goto l
m:
	if ap != 0 {
		aC = G
		al = c
		am = Q
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	if R == 0 {
		aC = G
		al = c
		am = Q
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(R)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = bI
	S = bG
	f = R
	H = bH
	g = bF
	goto n
o:
	aK = 0
	m.StepsLeft = b - 1
	bK = Fn3807(m, C, 2, S, H, aK)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		l = y
		n = c
		o = S
		p = f
		q = H
		r = g
		w = F
		s = A
		t = aK
		goto a
	}
	aq = bK
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	bN = *(*int32)(unsafe.Add(a, uint32(C)+8))
	T = bN
	goto r
s:
	if T != 0 {
		aa = y
		d = T
		j = H
		z = g
		v = F
		k = A
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, _consts[34]))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	I = bQ
	J = bP
	goto t
u:
	aL = bR
	goto v
w:
	m.StepsLeft = b - 1
	bT = Fn2296(m)
	a = m.M
	b = m.StepsLeft
	aM = 1
	bU = m.G1
	if bU == aM {
		l = y
		n = c
		o = I
		p = f
		q = J
		r = g
		w = F
		s = A
		t = aM
		goto a
	}
	U = bT
	goto x
y:
	aN = base.B2i32(U == 0)
	if U == 0 {
		V = aN
		goto d
	}
	aa = y
	d = 7
	j = aN
	z = g
	v = F
	k = A
	goto b
z:
	aO = y + g
	aP = aO << 2
	W = aP
	P = base.I64_extend_i32_u(aP)
	K = aO
	goto A
B:
	m.StepsLeft = b - 1
	bY = Fn2305(m, I, P)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		l = W
		n = c
		o = I
		p = f
		q = V
		r = g
		w = P
		s = K
		t = 2
		goto a
	}
	i = bY
	goto C
D:
	if i == 0 {
		goto ay
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aQ = b1 << 2
	if aQ != 0 {
		goto az
	}
aA:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b3 = base.B2i32(L <= 0)
	if L <= 0 {
		aw = b3
		ax = g
		goto f
	}
	ar = L & 3
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = 0
	if 4 <= uint32(L) {
		goto aB
	}
	aX = aS
aC:
	aY = aX << 2
	au = aY + i
	av = aR + aY
	aZ = ar
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = a0
	a1 = 4
	a2 = au + a1
	a3 = aZ - 1
	if a3 != 0 {
		au = a2
		av = av + a1
		aZ = a3
		goto aD
	}
	aw = a2
	ax = a0
f:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = K
	a4 = aw
	a5 = 0
	a6 = ax
	goto E
ay:
	aa = W
	d = 7
	j = i
	z = g
	v = P
	k = K
	goto b
az:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, i+b2<<2, i, aQ)
	goto aA
aB:
	aT = aS
	X = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = X + i
	Z = X + aR
	b4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	as = 4
	b5 = *(*int32)(unsafe.Add(a, uint32(Z+as)))
	*(*int32)(unsafe.Add(a, uint32(Y+as))) = b5
	aU = 8
	b6 = *(*int32)(unsafe.Add(a, uint32(Z+aU)))
	*(*int32)(unsafe.Add(a, uint32(Y+aU))) = b6
	aV = 12
	aW = *(*int32)(unsafe.Add(a, uint32(Z+aV)))
	*(*int32)(unsafe.Add(a, uint32(Y+aV))) = aW
	at = aT + as
	if L&2147483644 != at {
		aT = at
		X = X + 16
		goto aE
	}
	b7 = base.B2i32(ar == 0)
	if ar == 0 {
		aw = b7
		ax = aW
		goto f
	}
	aX = at
	goto aC
F:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	D = a7
	ab = base.B2i32(a7 == 0)
	goto G
H:
	if ab != 0 {
		N = ab
		O = z
		goto U
	}
	ca = *(*int32)(unsafe.Add(a, _consts[19]))
	ac = base.B2i32(ca == 0)
	goto I
J:
	if ac != 0 {
		ba = ac
		az = z
		goto P
	}
	cc = *(*int32)(unsafe.Add(a, _consts[27]))
	ad = cc
	goto K
L:
	m.StepsLeft = b - 1
	ce = m.T0[ad].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		l = D
		n = c
		o = d
		p = ad
		q = j
		r = z
		w = v
		s = k
		t = 3
		goto a
	}
	ay = ce
	goto M
N:
	ch = 28492568
	ci = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ci - ay
	cj = 28492604
	ck = *(*int32)(unsafe.Add(a, _consts[29]))
	a8 = ck - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = a8
	a9 = a8
	goto O
Q:
	cm = *(*int32)(unsafe.Add(a, _consts[31]))
	ae = cm
	goto R
S:
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		l = D
		n = c
		o = d
		p = ae
		q = j
		r = az
		w = v
		s = k
		t = 4
		goto a
	}
	goto T
V:
	cq = *(*int32)(unsafe.Add(a, _consts[19]))
	af = base.B2i32(cq == 0)
	goto W
X:
	if af != 0 {
		bd = af
		goto ad
	}
	cs = *(*int32)(unsafe.Add(a, _consts[27]))
	ag = cs
	goto Y
Z:
	m.StepsLeft = b - 1
	cu = m.T0[ag].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		l = ag
		n = c
		o = d
		p = N
		q = j
		r = O
		w = v
		s = k
		t = 5
		goto a
	}
	aA = cu
	goto aa
ab:
	cx = 28492568
	cy = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = cy - aA
	cz = 28492604
	cA = *(*int32)(unsafe.Add(a, _consts[29]))
	bb = cA - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = bb
	bc = bb
	goto ac
ae:
	cC = *(*int32)(unsafe.Add(a, _consts[31]))
	ah = cC
	goto af
ag:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		l = ah
		n = c
		o = d
		p = N
		q = j
		r = O
		w = v
		s = k
		t = 6
		goto a
	}
	goto ah
ai:
	be = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if be == 0 {
		an = d
		goto c
	}
	cG = *(*int32)(unsafe.Add(a, _consts[19]))
	ai = base.B2i32(cG == 0)
	E = be
	goto aj
ak:
	if ai != 0 {
		bh = ai
		goto aq
	}
	cI = *(*int32)(unsafe.Add(a, _consts[27]))
	aj = cI
	goto al
am:
	m.StepsLeft = b - 1
	cK = m.T0[aj].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		l = aj
		n = E
		o = d
		p = N
		q = j
		r = O
		w = v
		s = k
		t = 7
		goto a
	}
	aB = cK
	goto an
ao:
	cN = 28492568
	cO = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = cO - aB
	cP = 28492604
	cQ = *(*int32)(unsafe.Add(a, _consts[29]))
	bf = cQ - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = bf
	bg = bf
	goto ap
ar:
	cS = *(*int32)(unsafe.Add(a, _consts[31]))
	ak = cS
	goto as
at:
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, E)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		l = ak
		n = E
		o = d
		p = N
		q = j
		r = O
		w = v
		s = k
		t = 8
		goto a
	}
	goto au
av:
	if al == 0 {
		an = am
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = al
	goto aw
ax:
	m.G0 = C + 32
	m.StepsLeft = b
	return an
}
func Fn3907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bC, bD, bE, bF, bG, e, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, d, G, H, aR, aS, aT, aU, I, J, aV, K int32
	var L, N, O, bV, bW, bX, bY, bZ, b0, b1, n, b2, b3, aW, aX, b4 int32
	var b5, aY, az, c, P, ag, j, b6, b7, ah, b8, aZ, ai, Q, b9, ca int32
	var aj, cb, cc, R, cd, a0, a1, ce, cf, a2, cg, ch, a3, a4, aA, ci int32
	var cj, ck, ak, al, cl, cm, a5, cn, aB, co, a6, aC, aD, cp, cq, a7 int32
	var cr, a8, cs, a9, ba, aE, aF, ct, cu, cv, aG, bb, aH, cw, cx, cy int32
	var am, cz, bc, bd, be, bf, k, o, aI, bg, p, B, h, i, cA, cB int32
	var cC, cD, aJ, aK, cE, aL, cF, cG, an, C, ao, cH, cI, cJ, ap, cK int32
	var bh, cL, cM, cN, S, T, D, l, cO, bi, cP, cQ, cR, aq, cS, bj int32
	var bk, cT, bl, U, ar, as, cU, cV, cW, V, W, cX, cY, cZ, aM, c0 int32
	var at, bm, bn, c1, c2, c3, c4, c5, c6, au, av, aw, ax, c7, c8, c9 int32
	var bo, X, Y, Z, aa, ab, ac, da, ad, bp, bq, br, bs, bt, db, dc int32
	var E, dd, de, ay, df, aN, dg, dh, bu, aO, bv, di, bw, bx, dj, dk int32
	var dl, dm, by, bz, aP, q, r, s, t, u, v, w, x, y, z, dn int32
	var do, dp, dq, dr, ds, f, dt, du, dv int32
	var dw, ae, dx, dy, aQ, bA, dz, bB, af, F, A int64
	g = 0
	bC = m.G1
	if bC == 2 {
		goto f
	}
	d = l0
	G = l1
	H = l2
	aR = g
	aS = g
	aT = g
	aU = g
	I = g
	J = g
	aV = g
	K = g
	ae = 0
	L = g
	N = g
	O = g
g:
	bV = m.G1
	if bV == 2 {
		goto h
	}
	n = g
i:
	b2 = m.G1
	if b2 == 0 {
		goto j
	}
	az = aR
	c = aS
	P = aT
	ag = aU
	j = aV
k:
	b6 = m.G1
	if b6 == 0 {
		goto l
	}
	ah = az
m:
	b8 = m.G1
	if b8 == 0 {
		goto n
	}
	ai = ah
	Q = ag
o:
	b9 = m.G1
	if b9 == 0 {
		goto p
	}
	aj = ai
q:
	cb = m.G1
	if cb == 0 {
		goto r
	}
	R = aj
s:
	cd = m.G1
	a0 = 0
	if base.B2i32(cd == a0)|base.B2i32(n == a0) != 0 {
		goto t
	}
	aQ = ae
u:
	cf = m.G1
	if cf == 0 {
		aA = R
		af = aQ
		goto d
	}
	a2 = R
	bA = aQ
v:
	cg = m.G1
	if cg == 0 {
		goto w
	}
	a4 = a2
	bB = bA
x:
	aA = a4
	af = bB
d:
	ci = m.G1
	if ci == 0 {
		goto y
	}
	ak = aA
	al = P
z:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(n == 1) != 0 {
		goto A
	}
	aB = ak
B:
	co = m.G1
	if co == 0 {
		E = aB
		goto b
	}
	a6 = aB
	aC = al
	aD = Q
	F = af
C:
	cp = m.G1
	if cp == 0 {
		goto D
	}
	aH = a6
E:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	am = aH
G:
	cz = m.G1
	if cz == 0 {
		goto H
	}
	bd = aC
	be = aD
I:
	bf = am
	k = bd
	o = be
	aI = I
	bg = J
	p = K
	B = L
	h = N
	i = O
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = m.G1
	if cA == 0 {
		goto K
	}
	aJ = bf
	aK = bg
L:
	cE = m.G1
	if cE == 0 {
		goto M
	}
	an = aJ
	C = aI
	ao = aK
N:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(n == 3) != 0 {
		goto O
	}
	ap = an
P:
	cK = m.G1
	if cK == 0 {
		goto Q
	}
	S = ap
	T = C
	D = ao
	l = B
R:
	cO = m.G1
	if S != 0 {
		goto S
	}
	bi = 1
T:
	if bi != 0 {
		goto U
	}
	bk = S
V:
	cT = m.G1
	if cT == 0 {
		goto W
	}
	U = bk
	ar = T
	as = p
X:
	cU = m.G1
	if cU == 0 {
		goto Y
	}
	V = ar
	W = as
Z:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(n == 5) != 0 {
		goto aa
	}
	aM = U
ab:
	c0 = m.G1
	if c0 == 0 {
		X = aM
		Y = V
		Z = W
		aa = l
		ab = h
		ac = i
		goto c
	}
	at = aM
	bm = V
	bn = W
ac:
	c1 = m.G1
	if c1 == 0 {
		goto ad
	}
	au = bm
	av = bn
	aw = h
	ax = i
ae:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(n == 6) != 0 {
		goto af
	}
	bo = at
ag:
	X = bo
	Y = au
	Z = av
	aa = l
	ab = aw
	ac = ax
c:
	da = m.G1
	if da == 0 {
		goto ah
	}
ai:
	ad = X
	bp = Y
	bq = Z
	br = aa
	bs = ab
	bt = ac
aj:
	db = m.G1
	if db == 0 {
		goto ak
	}
al:
	E = ad
b:
	dd = m.G1
	if dd == 0 {
		goto am
	}
an:
	ay = E
ao:
	df = m.G1
	if df == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + -64
	bG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dw = *(*int64)(unsafe.Add(a, uint32(e)+44))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+52))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+56))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+60))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = bH
	G = bU
	H = bI
	aR = bJ
	aS = bK
	aT = bL
	aU = bM
	I = bN
	J = bO
	aV = bP
	K = bQ
	ae = dw
	L = bR
	N = bS
	O = bT
	goto g
a:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = z
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = v
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = y
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - -64
	m.StepsLeft = b
	return 0
h:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	n = b1
	goto i
j:
	b3 = m.G0
	aW = b3 - 16
	m.G0 = aW
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+60)))
	aY = 0
	az = aY
	c = b4
	P = aX
	ag = base.B2i32(b5&4 == aY)
	j = aW
	goto k
l:
	if ag != 0 {
		ay = az
		goto ao
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ah = base.B2i32(b7 == 0)
	goto m
n:
	if ah != 0 {
		a6 = ah
		aC = P
		aD = ag
		F = ae
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+56))
	ai = base.B2i32(aZ == 0)
	Q = aZ
	goto o
p:
	if ai != 0 {
		ca = *(*int32)(unsafe.Add(a, uint32(d)+24))
		aj = base.B2i32(ca < 5)
		goto q
	}
	dx = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	aA = ai
	af = dx
	goto d
r:
	if aj != 0 {
		a2 = aj
		bA = ae
		goto v
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+48))
	R = cc
	goto s
t:
	a1 = 0
	m.StepsLeft = b - 1
	dy = Fn2351(m, R, a1)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		q = R
		r = P
		s = Q
		t = I
		u = J
		v = K
		A = ae
		w = L
		x = N
		y = O
		z = a1
		goto a
	}
	aQ = dy
	goto u
w:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+52))
	a3 = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	dz = *(*int64)(unsafe.Add(a, uint32(a3)+24))
	a4 = a3
	bB = dz
	goto x
y:
	cj = *(*int32)(unsafe.Add(a, uint32(P)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = cj
	al = ck
	goto z
A:
	m.StepsLeft = b - 1
	cm = Fn3908(m, ak, af, al)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cn = m.G1
	if cn == a5 {
		q = ak
		r = al
		s = Q
		t = I
		u = J
		v = K
		A = af
		w = L
		x = N
		y = O
		z = a5
		goto a
	}
	aB = cm
	goto B
D:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cq != 0 {
		goto aq
	}
ar:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if a8 <= 0 {
		goto as
	}
	cs = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = 0
	ba = a8
	aE = a9
	aF = a9
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aE+cs))))
	if ct == 0 {
		goto au
	}
	aG = ba
av:
	bb = aE + 1
	if bb < aG {
		ba = aG
		aE = bb
		aF = aF + 4
		goto at
	}
	E = 0
	goto b
aw:
	aH = cr
	goto E
aq:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cr = base.B2i32(a7 != 3)
	if a7 != 3 {
		goto aw
	}
	goto ar
as:
	E = 0
	goto b
au:
	cu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aF+cu))) = -1
	cv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = cv
	goto av
F:
	m.StepsLeft = b - 1
	cx = Fn3739(m, d, 0)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		q = aH
		r = aC
		s = aD
		t = I
		u = J
		v = K
		A = F
		w = L
		x = N
		y = O
		z = 2
		goto a
	}
	am = cx
	goto G
H:
	if am != 0 {
		E = am
		goto b
	}
	bc = 0
	bd = bc
	be = bc
	goto I
K:
	cB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if !(cB <= k) {
		cC = *(*int32)(unsafe.Add(a, uint32(c)+24))
		cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC+k))))
		aJ = 0
		aK = cD
		goto L
	}
	E = 0
	goto b
M:
	if aK != 0 {
		ad = aJ
		bp = aI
		bq = p
		br = B
		bs = h
		bt = i
		goto aj
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aL
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(o+cF))) = aL
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aL
	cG = *(*int32)(unsafe.Add(a, uint32(d)+48))
	an = cG
	C = j + 8
	ao = j + 12
	goto N
O:
	m.StepsLeft = b - 1
	cI = Fn3740(m, c, an, k, ao, C)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		q = an
		r = k
		s = o
		t = C
		u = ao
		v = p
		A = F
		w = B
		x = h
		y = i
		z = 3
		goto a
	}
	ap = cI
	goto P
Q:
	if ap != 0 {
		X = ap
		Y = C
		Z = p
		aa = B
		ab = h
		ac = i
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bh != 0 {
		cL = *(*int32)(unsafe.Add(a, uint32(d)+8))
		cM = *(*int32)(unsafe.Add(a, uint32(j)+8))
		cN = *(*int32)(unsafe.Add(a, uint32(c)+76))
		S = cN
		T = cL
		D = bh
		l = cM
		goto R
	}
	X = 0
	Y = C
	Z = p
	aa = B
	ab = h
	ac = i
	goto c
S:
	bi = cO
	goto T
U:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(n == 4) != 0 {
		goto ax
	}
	aq = S
ay:
	cS = m.G1
	if aq != 0 {
		goto az
	}
	bj = 1
aA:
	if bj == 0 {
		X = aq
		Y = T
		Z = p
		aa = l
		ab = h
		ac = i
		goto c
	}
	bk = aq
	goto V
ax:
	m.StepsLeft = b - 1
	cQ = Fn3757(m, c)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		q = S
		r = k
		s = o
		t = T
		u = D
		v = p
		A = F
		w = l
		x = h
		y = i
		z = 4
		goto a
	}
	aq = cQ
	goto ay
az:
	bj = cS
	goto aA
W:
	bl = *(*int32)(unsafe.Add(a, uint32(c)+84))
	U = o + T
	ar = bl
	as = base.B2i32(bl == 0)
	goto X
Y:
	if as != 0 {
		at = U
		bm = ar
		bn = as
		goto ac
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cW = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	V = cW
	W = cV
	goto Z
aa:
	m.StepsLeft = b - 1
	cY = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, W, U, 8, D, l, 1608)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		q = U
		r = k
		s = o
		t = V
		u = D
		v = W
		A = F
		w = l
		x = h
		y = i
		z = 5
		goto a
	}
	aM = cY
	goto ab
ad:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	au = c6
	av = c2
	aw = c3
	ax = c5
	goto ae
af:
	m.StepsLeft = b - 1
	c8 = m.T0[ax].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, au, at, 8, D, l, av, aw, 1608)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		q = at
		r = k
		s = o
		t = au
		u = D
		v = av
		A = F
		w = l
		x = aw
		y = ax
		z = 6
		goto a
	}
	bo = c8
	goto ag
ah:
	*(*int64)(unsafe.Add(a, uint32(c)+100)) = 0
	goto ai
ak:
	dc = base.B2i32(ad == 0)
	if ad == 0 {
		bf = ad
		k = k + 1
		o = o + 4
		aI = bp
		bg = dc
		p = bq
		B = br
		h = bs
		i = bt
		goto J
	}
	goto al
am:
	de = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = de & -5
	goto an
ap:
	if G < 0 {
		goto aB
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dk <= G {
		goto aC
	}
	dl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+G<<2)))
	by = ay
	bz = dm
aD:
	*(*int32)(unsafe.Add(a, uint32(H))) = bz
	aP = by
e:
	m.G0 = j + 16
	m.StepsLeft = b
	return aP
aB:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = aN
	dg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if dg <= aN {
		aP = ay
		goto e
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bu = 0
	aO = dh
	bv = aN
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = *(*int32)(unsafe.Add(a, uint32(aO)))
	bw = bv + di
	*(*int32)(unsafe.Add(a, uint32(H))) = bw
	bx = bu + 1
	dj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bx < dj {
		bu = bx
		aO = aO + 4
		bv = bw
		goto aE
	}
	aP = ay
	goto e
aC:
	by = 25
	bz = 0
	goto aD
}
func Fn3947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	b9 = *(*int32)(unsafe.Add(a, _consts[19]))
	U = base.B2i32(b9 == 0)
	goto x
y:
	if U != 0 {
		bc = U
		goto E
	}
	cb = *(*int32)(unsafe.Add(a, _consts[27]))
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
	cg = 28492568
	ch = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = ch - aw
	ci = 28492604
	cj = *(*int32)(unsafe.Add(a, _consts[29]))
	ba = cj - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = ba
	bb = ba
	goto D
F:
	cl = *(*int32)(unsafe.Add(a, _consts[31]))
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
	cp = *(*int32)(unsafe.Add(a, _consts[34]))
	J = cp
	goto L
M:
	bf = cq
	goto N
O:
	m.StepsLeft = b - 1
	cs = Fn2296(m)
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
	cy = Fn2302(m, aj)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[19]))
	ag = base.B2i32(cJ == 0)
	goto ah
ai:
	if ag != 0 {
		bu = ag
		aH = E
		goto ao
	}
	cL = *(*int32)(unsafe.Add(a, _consts[27]))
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
	cQ = 28492568
	cR = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*int32)(unsafe.Add(a, _consts[23])) = cR - aG
	cS = 28492604
	cT = *(*int32)(unsafe.Add(a, _consts[29]))
	bs = cT - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = bs
	bt = bs
	goto an
ap:
	cV = *(*int32)(unsafe.Add(a, _consts[31]))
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
func Fn4164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, b6, b7, b8, b9, ca, i, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var Q, R, c, S, T, U, be, bf, V, ck, cl, cm, cn, co, cp, cq int32
	var e, cr, cs, bg, H, f, ct, af, cu, ag, bh, ah, aE, cv, bi, aF int32
	var bj, cw, cx, aG, cy, aH, aI, cz, bk, cA, bl, cB, bm, aJ, bn, cC int32
	var cD, ai, aK, cE, bo, bp, bq, br, j, B, g, k, bs, aL, y, cF int32
	var aj, cG, cH, bt, cI, W, z, cJ, cK, cL, bu, cM, ak, cN, cO, cP int32
	var al, cQ, bv, bw, bx, cR, by, aM, aN, cS, bz, C, I, aO, J, K int32
	var aP, cT, cU, L, N, cV, bA, D, cW, cX, cY, bB, cZ, aQ, bC, am int32
	var an, aR, c0, bD, ao, aS, bE, bF, bG, bH, bI, bJ, O, X, l, P int32
	var bK, ap, E, c1, c2, c3, aT, c4, aU, aq, c5, c6, c7, c8, c9, da int32
	var ar, db, dc, dd, de, as, aV, aW, aX, df, dg, dh, di, dj, dk, dl int32
	var dm, bL, bM, dn, do, bN, dp, dq, dr, ds, dt, du, dv, at, dw, dx int32
	var dy, bO, dz, au, dA, dB, av, dC, dD, dE, aY, dF, bP, bQ, dG, aw int32
	var aZ, a0, a1, a2, a3, a4, dH, bR, dI, dJ, dK, dL, dM, a5, dN, dO int32
	var dP, ax, a6, a7, dQ, dR, dS, dT, dU, dV, dW, a8, dX, bS, dY, dZ int32
	var a9, d0, bT, d1, d2, bU, bV, d3, d4, d5, d6, d7, d8, ba, d9, ea int32
	var eb, ec, ed, F, ay, az, aA, aB, aC, aD, ee, ef, bW, bX, bY, bZ int32
	var b0, b1, b2, b3, eg, d, bb, Y, Z, aa, ab, ac, eh, ad, ei, ej int32
	var n, ek, el, em, en, eo, ep, eq, bc, er, ae, es, et, eu, ev, ew int32
	var bd, ex, o, G, ey, b4, ez, eA, b5, h, eB, p, q, r, s, t int32
	var u, v, w, eC, eD, eE, eF, eG, eH, x, eI, eJ, eK int32
	A = 0
	b6 = m.G1
	if b6 == 2 {
		goto i
	}
	Q = l0
	R = l1
	c = l2
	S = A
	T = A
	U = A
	be = A
	bf = A
	V = A
j:
	ck = m.G1
	if ck == 2 {
		goto k
	}
	e = A
l:
	cr = m.G1
	if cr == 0 {
		goto m
	}
	H = be
	f = bf
n:
	ct = m.G1
	if ct == 0 {
		goto o
	}
	af = Q
p:
	cu = m.G1
	if cu == 0 {
		goto q
	}
	ah = af
	aE = R
r:
	cv = m.G1
	bi = 0
	if base.B2i32(cv == bi)|base.B2i32(e == bi) != 0 {
		goto s
	}
	aG = ah
t:
	cy = m.G1
	if cy == 0 {
		h = aG
		goto a
	}
	aH = aG
	aI = aE
e:
	cz = m.G1
	if cz == 0 {
		goto u
	}
	ai = aH
	aK = aI
v:
	cE = m.G1
	if cE == 0 {
		goto w
	}
	bp = ai
	bq = aK
	br = U
	j = H
	B = V
x:
	g = bp
	k = bq
	bs = S
	aL = T
	y = br
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = m.G1
	if cF == 0 {
		goto z
	}
	W = bs
	z = aL
A:
	cJ = m.G1
	if cJ == 0 {
		goto B
	}
C:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 1) != 0 {
		goto D
	}
	ak = W
E:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	al = ak
G:
	cQ = m.G1
	if cQ == 0 {
		goto H
	}
	bw = al
I:
	bx = bw
J:
	cR = m.G1
	if cR != 0 {
		goto K
	}
	by = z
L:
	aM = by
	aN = bx
M:
	cS = m.G1
	if cS == 0 {
		goto N
	}
	bz = aM
	C = k
	I = aN
	aO = z
	J = y
	K = j
	aP = B
O:
	cT = m.G1
	if cT == 0 {
		goto P
	}
	bF = bz
	bG = C
	bH = I
	bI = aO
	bJ = J
	O = K
	X = aP
Q:
	l = bF
	P = bG
	bK = bH
	ap = bI
	E = bJ
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = m.G1
	if c1 == 0 {
		goto S
	}
	aU = bK
	aq = ap
T:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(e == 3) != 0 {
		goto U
	}
	au = aq
V:
	dA = m.G1
	if dA == 0 {
		goto W
	}
	av = aU
X:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(e == 4) != 0 {
		goto Y
	}
	aY = au
Z:
	dF = m.G1
	if dF == 0 {
		goto aa
	}
	aw = l
	aZ = P
	a0 = av
	a1 = aY
	a2 = E
	a3 = O
	a4 = X
ab:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(e == 5) != 0 {
		goto ac
	}
ad:
	ed = m.G1
	if ed == 0 {
		goto ae
	}
	F = aw
	ay = aZ
	az = a0
	aA = a1
	aB = a2
	aC = a3
	aD = a4
d:
	ee = m.G1
	if ee == 0 {
		goto af
	}
	bW = ay
ag:
	bX = F
	bY = bW
	bZ = az
	b0 = aA
	b1 = aB
	b2 = aC
	b3 = aD
ah:
	eg = m.G1
	if eg == 0 {
		goto ai
	}
	d = bX
	bb = bY
	Y = bZ
	Z = b0
	aa = b1
	ab = b2
	ac = b3
f:
	eh = m.G1
	if eh != 0 {
		goto aj
	}
	ad = base.B2i32(d == 0)
ak:
	ei = m.G1
	if ei == 0 {
		goto al
	}
	n = ad
am:
	ek = m.G1
	if ek == 0 {
		goto an
	}
ao:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 6) != 0 {
		goto ap
	}
	bc = d
aq:
	er = m.G1
	if er == 0 {
		h = bc
		goto a
	}
	ae = bc
ar:
	es = m.G1
	if es == 0 {
		goto as
	}
at:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 7) != 0 {
		goto au
	}
	bd = ae
av:
	ex = m.G1
	if ex == 0 {
		h = bd
		goto a
	}
	o = bd
	G = n
c:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(e == 8) != 0 {
		goto aw
	}
	b5 = o
ax:
	h = b5
a:
	eB = m.G1
	if eB == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 36
	ca = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(i)))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Q = cb
	R = cj
	c = cc
	S = cd
	T = ce
	U = cf
	be = cg
	bf = ch
	V = ci
	goto j
b:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = w
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(x))) = p
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = v
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 36
	m.StepsLeft = b
	return 0
k:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	e = cq
	goto l
m:
	cs = m.G0
	bg = cs - 16
	m.G0 = bg
	H = base.B2i32(2 <= uint32(Q))
	f = bg
	goto n
o:
	if H != 0 {
		aw = Q
		aZ = R
		a0 = S
		a1 = T
		a2 = U
		a3 = H
		a4 = V
		goto ab
	}
	af = base.B2i32(Q == 0)
	goto p
q:
	if af != 0 {
		aH = af
		aI = R
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	bh = base.B2i32(ag == 2)
	if ag == 2 {
		aH = ag
		aI = bh
		goto e
	}
	ah = ag
	aE = bh
	goto r
s:
	aF = 0
	bj = 1
	m.StepsLeft = b - 1
	cw = Fn4715(m, c, ah, aF, aF, bj)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == bj {
		p = ah
		q = aE
		r = S
		s = T
		t = U
		u = H
		v = V
		w = aF
		goto b
	}
	aG = cw
	goto t
u:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if bk&8192 != 0 {
		goto az
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bl = cA
aA:
	cB = m.G0
	bm = 16
	aJ = cB - bm
	m.G0 = aJ
	m.StepsLeft = b - 1
	bn = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bn
	cC = *(*int32)(unsafe.Add(a, uint32(bn+8)))
	m.StepsLeft = b - 1
	cD = Fn10862(m, cC)
	a = m.M
	b = m.StepsLeft
	m.G0 = aJ + bm
	ai = base.B2i32(base.B2i32(cD != 0) == 0)
	aK = bl
	goto v
az:
	bl = int32(uint32(bk)>>15) & 127
	goto aA
w:
	if ai != 0 {
		bz = ai
		C = aK
		I = S
		aO = T
		J = U
		K = H
		aP = V
		goto O
	}
	bo = 0
	bp = 10
	bq = bo
	br = bo
	j = c + 12
	B = c + 20
	goto x
z:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&8192 == 0 {
		goto aB
	}
	if uint32(int32(uint32(aj)>>15)&127) <= uint32(k) {
		F = g
		ay = k
		az = aj
		aA = j
		aB = y
		aC = j
		aD = B
		goto d
	}
	bt = j
aC:
	cI = *(*int32)(unsafe.Add(a, uint32(bt+y)))
	W = base.B2i32(g == 10)
	z = cI
	goto A
aB:
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	if cG <= k {
		F = g
		ay = k
		az = aj
		aA = aL
		aB = y
		aC = j
		aD = B
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(B)))
	bt = cH
	goto aC
B:
	if W != 0 {
		bx = W
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	goto C
D:
	m.StepsLeft = b - 1
	cL = Fn11116(m, 2, f)
	a = m.M
	b = m.StepsLeft
	bu = 1
	cM = m.G1
	if cM == bu {
		p = g
		q = k
		r = W
		s = z
		t = y
		u = j
		v = B
		w = bu
		goto b
	}
	ak = cL
	goto E
F:
	m.StepsLeft = b - 1
	cO = Fn4251(m, ak, z, g)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		p = g
		q = k
		r = ak
		s = z
		t = y
		u = j
		v = B
		w = 2
		goto b
	}
	al = cO
	goto G
H:
	bv = base.B2i32(0 <= al)
	if 0 <= al {
		aM = g
		aN = bv
		goto M
	}
	bw = bv
	goto I
K:
	by = g
	goto L
N:
	g = aM
	k = k + 1
	bs = aN
	aL = z
	y = y + 4
	goto y
P:
	cU = base.B2i32(C <= 0)
	if C <= 0 {
		bX = cU
		bY = C
		bZ = I
		b0 = aO
		b1 = J
		b2 = K
		b3 = aP
		goto ah
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	N = L & 8192
	if N != 0 {
		goto aD
	}
	cV = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bA = cV
aE:
	D = *(*int32)(unsafe.Add(a, uint32(bA)))
	cW = base.B2i32(C == 1)
	if C == 1 {
		F = D
		ay = cW
		az = I
		aA = L
		aB = J
		aC = K
		aD = N
		goto d
	}
	cX = base.B2i32(D&1 == 0)
	if D&1 == 0 {
		d = D
		bb = cX
		Y = I
		Z = L
		aa = J
		ab = K
		ac = N
		goto f
	}
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	bB = cY & 1
	if bB != 0 {
		d = D
		bb = bB
		Y = I
		Z = L
		aa = J
		ab = K
		ac = N
		goto f
	}
	if N != 0 {
		goto aF
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aQ = cZ
aG:
	if aQ < 2 {
		h = D
		goto a
	}
	bC = c + 12
	am = D
	an = 4
	aR = 1
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N != 0 {
		goto aI
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bD = c0
aJ:
	ao = *(*int32)(unsafe.Add(a, uint32(bD+an)))
	if ao&1 != 0 {
		goto aK
	}
	bF = am
	bG = an
	bH = ao
	bI = L
	bJ = aR
	O = bC
	X = c + 20
	goto Q
aD:
	bA = c + 12
	goto aE
aF:
	aQ = int32(uint32(L)>>15) & 127
	goto aG
aI:
	bD = bC
	goto aJ
aK:
	if am < ao {
		goto aL
	}
	aS = ao
aM:
	bE = aR + 1
	if aQ != bE {
		am = aS
		an = an + 4
		aR = bE
		goto aH
	}
	h = aS
	goto a
aL:
	aS = am
	goto aM
S:
	if ap&8192 == 0 {
		goto aN
	}
	if uint32(int32(uint32(ap)>>15)&127) <= uint32(E) {
		h = l
		goto a
	}
	aT = O
aO:
	c4 = *(*int32)(unsafe.Add(a, uint32(P+aT)))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c4
	aU = aT
	aq = f + 12
	goto T
aN:
	c2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if c2 <= E {
		h = l
		goto a
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(X)))
	aT = c3
	goto aO
U:
	c6 = m.G1
	if c6 == 2 {
		goto aP
	}
	as = l
	aV = 135
	aW = 1
	aX = aq
aQ:
	df = m.G1
	dg = m.G1
	if dg == 2 {
		goto aR
	}
	bL = 0
aS:
	if base.B2i32(df == 0)|base.B2i32(bL == 0) != 0 {
		goto aT
	}
	bN = as
aU:
	dp = m.G1
	if dp == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dz = m.G1
	if dz == 1 {
		p = l
		q = P
		r = aU
		s = aq
		t = E
		u = O
		v = X
		w = 3
		goto b
	}
	au = bO
	goto V
aP:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 16
	da = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(ar)))
	dc = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	de = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	as = db
	aV = dc
	aW = dd
	aX = de
	goto aQ
aW:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(at))) = as
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = aX
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 16
	bO = 0
	goto g
aR:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bL = dm
	goto aS
aT:
	bM = 1
	m.StepsLeft = b - 1
	dn = Fn10948(m, as, aV, aW, aX, bM)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == bM {
		goto aW
	}
	bN = dn
	goto aU
aV:
	bO = bN
	goto g
W:
	dB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = dB
	goto X
Y:
	m.StepsLeft = b - 1
	dD = Fn4251(m, au, l, av)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		p = l
		q = P
		r = av
		s = au
		t = E
		u = O
		v = X
		w = 4
		goto b
	}
	aY = dD
	goto Z
aa:
	bP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if 0 < aY {
		goto aX
	}
	bQ = l
aY:
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	l = bQ
	P = P + 4
	bK = bP
	ap = dG
	E = E + 1
	goto R
aX:
	bQ = bP
	goto aY
ac:
	bR = 0
	dI = m.G1
	if dI == 2 {
		goto aZ
	}
	ax = aw
	a6 = bR
	a7 = 1
a0:
	dQ = m.G1
	if dQ == 2 {
		goto a1
	}
	a8 = bR
a2:
	dX = m.G1
	bS = 0
	if base.B2i32(dX == bS)|base.B2i32(a8 == bS) != 0 {
		goto a3
	}
	a9 = ax
a4:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(a8 == 1) != 0 {
		goto a5
	}
a6:
	d2 = m.G1
	if d2 == 0 {
		goto a7
	}
a8:
	ec = m.G1
	if ec == 1 {
		p = aw
		q = aZ
		r = a0
		s = a1
		t = a2
		u = a3
		v = a4
		w = 5
		goto b
	}
	goto ad
aZ:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 12
	dM = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(a5)))
	dO = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	ax = dN
	a6 = dO
	a7 = dP
	goto a0
h:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bV
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bU
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(ba)+8)) = a7
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 12
	goto a8
a1:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	a8 = dW
	goto a2
a3:
	m.StepsLeft = b - 1
	dY = Fn10881(m, ax, a6, a7)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		bU = ax
		bV = 0
		goto h
	}
	a9 = dY
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn5273(m, a9)
	a = m.M
	b = m.StepsLeft
	bT = 1
	d1 = m.G1
	if d1 == bT {
		bU = a9
		bV = bT
		goto h
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	ef = base.B2i32(F != 10)
	if F != 10 {
		h = F
		goto a
	}
	bW = ef
	goto ag
ai:
	h = 2
	goto a
aj:
	ad = bb
	goto ak
al:
	if ad != 0 {
		o = d
		G = ad
		goto c
	}
	if d&3 != 0 {
		o = d
		G = ad
		goto c
	}
	ej = *(*int32)(unsafe.Add(a, uint32(d)))
	n = ej&31 - 4
	goto am
an:
	switch n {
	case 0:
		ae = d
		goto ar
	case 1:
	default:
		o = d
		G = n
		goto c
	}
	el = *(*int32)(unsafe.Add(a, uint32(d+4)))
	em = *(*int32)(unsafe.Add(a, _consts[15]))
	if el != em {
		o = d
		G = n
		goto c
	}
	en = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if en&4 != 0 {
		o = d
		G = n
		goto c
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	ep = Fn4204(m, c, d)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		p = d
		q = n
		r = Y
		s = Z
		t = aa
		u = ab
		v = ac
		w = 6
		goto b
	}
	bc = ep
	goto aq
as:
	et = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if et&2 != 0 {
		o = ae
		G = n
		goto c
	}
	goto at
au:
	m.StepsLeft = b - 1
	ev = Fn4205(m, c, ae)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		p = ae
		q = n
		r = Y
		s = Z
		t = aa
		u = ab
		v = ac
		w = 7
		goto b
	}
	bd = ev
	goto av
aw:
	b4 = 1
	m.StepsLeft = b - 1
	ez = Fn4206(m, c, b4, o)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == b4 {
		p = o
		q = G
		r = Y
		s = Z
		t = aa
		u = ab
		v = ac
		w = 8
		goto b
	}
	b5 = ez
	goto ax
ay:
	m.G0 = f + 16
	m.StepsLeft = b
	return h
}
func Fn4720(m *base.Module, l0 int32) {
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
	a8 = *(*int32)(unsafe.Add(a, _consts[36]))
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
	cQ = Fn5645(m, Z)
	a = m.M
	b = m.StepsLeft
	ba = cQ
O:
	m.StepsLeft = b - 1
	Fn5770(m, ba, w)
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
	Y = Fn11174(m)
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
	cP = *(*int32)(unsafe.Add(a, _consts[37]))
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
	bT = 25234845
aF:
	*(*int32)(unsafe.Add(a, uint32(N))) = bT
	if bS&2 != 0 {
		goto aG
	}
	bU = 25404899
aH:
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = bU
	dn = *(*int32)(unsafe.Add(a, _consts[10]))
	ao = dn
	ap = N
	goto ay
aE:
	bT = 25171755
	goto aF
aG:
	bU = 25169873
	goto aH
az:
	m.StepsLeft = b - 1
	Fn5099(m, ao, 25290408, ap)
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
	dM = Fn4066(m, aw, av)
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
func Fn4880(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ef, eg, eh, ei, ej, g, ek, el, em, en, eo, ep, eq, er, es int32
	var et, S, b8, b9, ca, cb, cc, v, cd, w, x, eu, ev, ew, ex, ey int32
	var ez, eA, h, eB, eC, d, eD, eE, eF, ce, eG, eH, ap, a8, cf, cg int32
	var ch, a9, ci, eI, cj, eJ, ba, T, c, bb, aq, K, y, z, eK, ck int32
	var eL, eM, e, eN, eO, cl, eP, eQ, eR, eS, eT, cm, eU, eV, ar, cn int32
	var eW, eX, bc, eY, eZ, e0, e1, e2, e3, e4, e5, co, e6, e7, cp, e8 int32
	var e9, fa, fb, fc, fd, fe, cq, ff, fg, fh, cr, cs, fi, bd, fj, U int32
	var fk, fl, V, fm, W, fn, fo, fp, fq, fr, as, fs, ft, fu, fv, X int32
	var ct, cu, cv, fw, fx, fy, fz, fA, fB, fC, cw, fD, fE, cx, cy, cz int32
	var cA, fF, cB, cC, cD, fG, fH, fI, be, cE, bf, bg, bh, cF, cG, bi int32
	var fJ, cH, fK, fL, fM, fN, fO, fP, fQ, fR, at, fS, fT, fU, cI, fV int32
	var L, fW, fX, bj, fY, cJ, bk, bl, cK, fZ, Y, f0, f1, au, f2, bm int32
	var f3, f4, N, D, cL, f5, bn, Z, av, cM, cN, f6, f7, cO, cP, f8 int32
	var f9, bo, cQ, cR, ga, gb, gc, gd, cS, bp, cT, ge, cU, gf, cV, gg int32
	var bq, gh, gi, gj, br, gk, gl, gm, cW, gn, aa, E, O, aw, ax, F int32
	var G, H, gp, cX, cY, gq, cZ, gr, ay, az, gs, gt, c0, bs, gu, gv int32
	var gw, aA, gx, aB, gy, gz, gA, gB, gC, bt, gD, gE, gF, I, c1, c2 int32
	var gG, gH, gI, gJ, gK, gL, gM, bu, gN, c3, c4, gO, gP, bv, gQ, bw int32
	var ab, c5, gR, gS, gT, aC, gU, c6, bx, gV, c7, gW, gX, gY, by, gZ int32
	var g0, c8, g1, aD, g2, g3, g4, c9, g5, da, db, g6, dc, dd, g7, g8 int32
	var g9, ha, hb, hc, bz, hd, he, hf, de, hg, ac, hh, hi, hj, hk, aE int32
	var ad, hl, aF, hm, hn, ho, hp, hq, A, hr, hs, ht, hu, hv, hw, hx int32
	var hy, ae, P, aG, aH, aI, aJ, bA, df, hz, hA, hB, hC, hD, hE, hF int32
	var bB, hG, hH, aK, dg, hI, hJ, hK, dh, hL, aL, di, dj, hM, dk, dl int32
	var hN, hO, bC, hP, aM, hQ, hR, dm, hS, dn, hT, do, dp, hU, hV, hW int32
	var hX, hY, hZ, B, h0, h1, h2, bD, h3, bE, h4, dq, af, h5, bF, h6 int32
	var dr, bG, bH, ds, h7, ag, h8, h9, aN, ia, dt, j, du, dv, ah, ai int32
	var aj, ak, al, ib, bI, dw, ic, aO, aP, bJ, id, dx, ie, ig, ih, ii int32
	var ij, bK, ik, il, im, aQ, bL, dy, in, io, ip, iq, ir, is, it, dz int32
	var iu, iv, bM, iw, dA, ix, iy, iz, dB, iA, iB, iC, iD, iE, iF, iG int32
	var iH, bN, iI, iJ, iK, iL, iM, bO, am, aR, bP, bQ, bR, bS, bT, bU int32
	var iN, Q, iO, iP, iQ, iR, iS, aS, iT, iU, iV, iW, aT, dC, dD, dE int32
	var iX, iY, iZ, i0, i1, i2, i3, dF, i4, i5, dG, aU, an, bV, dH, dI int32
	var i6, aV, dJ, i7, i8, aW, aX, aY, bW, i9, dK, ja, jb, dL, dM, jc int32
	var jd, je, jf, jg, jh, ji, aZ, jj, jk, jl, dN, jm, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, dW, dX, jn, dY, ao, a0, a1, R, a2, a3, a4, a5 int32
	var a6, jo, jp, bX, jq, dZ, jr, js, jt, ju, jv, bY, jw, jx, jy, C int32
	var bZ, d0, jz, jA, jB, jC, jD, jE, jF, b0, jG, jH, d1, J, jI, jJ int32
	var jK, d2, jL, d3, b1, d4, d5, jM, jN, b2, d6, b3, d7, jO, jP, d8 int32
	var d9, ea, eb, b4, b5, b6, jQ, ec, a7, jR, jS, jT, ed, jU, jV, ee int32
	var jW, jX, jY, jZ, j0, j1, b7, j2, j3, j4, j5, j6, k, l, n, o int32
	var p, q, r, s, t, u, j7, j8, j9, ka, kb, kc, i, kd, ke, kf int32
	_, _ = ix, jR
	f = 0
	ef = m.G1
	if ef == 2 {
		goto v
	}
	S = l0
	b8 = f
	b9 = f
	ca = f
	cb = f
	cc = f
	v = f
	cd = f
	w = f
	x = f
w:
	eu = m.G1
	if eu == 2 {
		goto x
	}
	h = f
y:
	eB = m.G1
	if eB == 0 {
		goto z
	}
	T = S
	c = b8
	bb = b9
	aq = ca
	K = cb
	y = cc
	z = cd
A:
	eK = m.G1
	ck = 0
	if base.B2i32(eK == ck)|base.B2i32(h == ck) != 0 {
		goto B
	}
	e = bb
C:
	eN = m.G1
	if eN == 0 {
		goto D
	}
E:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(h == 1) != 0 {
		goto F
	}
	bd = aq
G:
	fj = m.G1
	if fj != 0 {
		goto H
	}
	U = base.B2i32(bd == 0)
I:
	fk = m.G1
	if fk == 0 {
		goto J
	}
	V = T
K:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	L = U
M:
	fW = m.G1
	if fW == 0 {
		goto N
	}
	D = V
	cL = L
O:
	f5 = m.G1
	if f5 == 0 {
		goto P
	}
	aa = e
	E = cL
	O = K
	aw = y
	ax = v
	F = z
	G = w
	H = x
Q:
	gp = m.G1
	if gp == 0 {
		goto R
	}
	ay = aw
	az = ax
S:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(h == 3) != 0 {
		goto T
	}
U:
	c0 = ay
	bs = az
V:
	gu = m.G1
	if gu == 0 {
		goto W
	}
	aA = c0
X:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(h == 4) != 0 {
		goto Y
	}
	ac = aA
Z:
	hh = m.G1
	if hh == 0 {
		goto aa
	}
	aE = aa
	ad = bs
ab:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(h == 5) != 0 {
		goto ac
	}
	bE = aE
ad:
	h4 = m.G1
	if h4 == 0 {
		goto ae
	}
	dt = D
	j = bE
	du = E
	dv = O
	ah = ac
	ai = ad
	aj = F
	ak = G
	al = H
af:
	ib = m.G1
	if ib == 0 {
		goto ag
	}
	aO = dt
	aP = du
	bJ = dv
ah:
	id = m.G1
	if base.B2i32(id == 0)|base.B2i32(h == 6) != 0 {
		goto ai
	}
aj:
	iM = m.G1
	if iM == 0 {
		goto ak
	}
	bO = aO
	am = j
	aR = aP
	bP = bJ
	bQ = ah
	bR = ai
	bS = aj
	bT = ak
	bU = al
al:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(h == 7) != 0 {
		goto am
	}
	dO = bP
an:
	dP = bO
	dQ = am
	dR = aR
	dS = dO
	dT = bQ
	dU = bR
	dV = bS
	dW = bT
	dX = bU
ao:
	jn = m.G1
	if jn != 0 {
		goto ap
	}
	dY = 1
aq:
	ao = dY
	a0 = dQ
	a1 = dR
	R = dS
	a2 = dT
	a3 = dU
	a4 = dV
	a5 = dW
	a6 = dX
d:
	jo = m.G1
	if jo == 0 {
		goto ar
	}
	bX = a0
as:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(h == 8) != 0 {
		goto at
	}
au:
	j6 = m.G1
	if j6 == 0 {
		goto av
	}
	m.StepsLeft = b
	return
v:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 40
	ej = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(g)))
	el = *(*int32)(unsafe.Add(a, uint32(g)+12))
	em = *(*int32)(unsafe.Add(a, uint32(g)+16))
	en = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eo = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ep = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eq = *(*int32)(unsafe.Add(a, uint32(g)+32))
	er = *(*int32)(unsafe.Add(a, uint32(g)+36))
	es = *(*int32)(unsafe.Add(a, uint32(g)+8))
	et = *(*int32)(unsafe.Add(a, uint32(g)+4))
	S = ek
	b8 = et
	b9 = es
	ca = el
	cb = em
	cc = en
	v = eo
	cd = ep
	w = eq
	x = er
	goto w
a:
	j7 = m.G2
	j8 = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = u
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb + 4
	kc = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = t
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf + 40
	m.StepsLeft = b
	return
x:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	h = eA
	goto y
z:
	eC = m.G0
	d = eC - 96
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = S
	eD = *(*int32)(unsafe.Add(a, uint32(S+76)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = eD
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[38]))))
	if eE&8 != 0 {
		goto aw
	}
ax:
	eH = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ap = *(*int32)(unsafe.Add(a, uint32(eH+24)))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 10
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a8
	cf = 12
	cg = *(*int32)(unsafe.Add(a, uint32(ap+cf)))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ch+16)))
	ci = *(*int32)(unsafe.Add(a, uint32(a9+44)))
	eI = *(*int32)(unsafe.Add(a, uint32(ch+cf)))
	cj = base.B2i32(ci != eI)
	if cj == a8 {
		goto ay
	}
	ba = a8
az:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ba
	T = ap
	c = d
	bb = ba
	aq = cj
	K = cg
	y = ci
	z = a9
	goto A
aw:
	eF = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ce = eF + 248
	eG = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = eG + 1
	goto ax
ay:
	eJ = *(*int32)(unsafe.Add(a, uint32(a9+48)))
	ba = eJ
	goto az
B:
	m.StepsLeft = b - 1
	eL = Fn5838(m, 98328)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		k = T
		l = bb
		n = aq
		o = K
		p = y
		q = v
		r = z
		s = w
		t = x
		u = 0
		goto a
	}
	e = eL
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = e
	goto E
F:
	cl = 0
	eP = m.G1
	if eP == 2 {
		goto aA
	}
	ar = e
	cn = cl
aB:
	eW = m.G0
	eX = m.G1
	if eX != 0 {
		goto aC
	}
	bc = eW
aD:
	eY = m.G1
	eZ = m.G1
	if eZ == 2 {
		goto aE
	}
	co = cl
aF:
	if base.B2i32(eY == 0)|base.B2i32(co == 0) != 0 {
		goto aG
	}
	cp = ar
aH:
	e8 = m.G1
	if e8 == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cs = 1
	fi = m.G1
	if fi == cs {
		k = T
		l = e
		n = aq
		o = K
		p = y
		q = v
		r = z
		s = w
		t = x
		u = cs
		goto a
	}
	bd = cr
	goto G
aJ:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = ar
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = bc
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 8
	cr = 0
	goto j
aA:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 8
	eT = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(cm)))
	eV = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	ar = eU
	cn = eV
	goto aB
aC:
	bc = cn
	goto aD
aE:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	co = e5
	goto aF
aG:
	m.StepsLeft = b - 1
	e6 = Fn12435(m, ar)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		goto aJ
	}
	cp = e6
	goto aH
aI:
	m.G0 = bc
	cr = cp
	goto j
H:
	U = bd
	goto I
J:
	if U != 0 {
		D = T
		cL = U
		goto O
	}
	fl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	V = fl
	goto K
L:
	W = 0
	fn = m.G1
	if fn == 2 {
		goto aK
	}
	X = V
	ct = W
	cu = W
	cv = W
aL:
	fw = m.G1
	if fw == 2 {
		goto aM
	}
	cw = W
aN:
	fD = m.G1
	fE = m.G1
	if fE != 0 {
		goto aO
	}
	cx = 12
	cy = *(*int32)(unsafe.Add(a, uint32(X+cx)))
	cz = 16
	cA = cy + cz
	fF = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(X+28)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+cz)))
	fG = *(*int32)(unsafe.Add(a, uint32(cD+44)))
	fH = *(*int32)(unsafe.Add(a, uint32(cC+cx)))
	if fG == fH {
		goto aP
	}
	be = cB
aQ:
	cE = *(*int32)(unsafe.Add(a, uint32(cy+20)))
	bf = fF
	bg = cE
	bh = be
	cF = base.B2i32(be == cE)
aR:
	if cF != 0 {
		goto aS
	}
	cG = 1
aT:
	bi = 0
	fJ = m.G1
	if base.B2i32(fJ == bi)|base.B2i32(cw == bi) != 0 {
		goto aU
	}
	cH = bi
aV:
	if cH != 0 {
		goto aW
	}
aX:
	fL = m.G1
	if fL == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fV = m.G1
	if fV == 1 {
		k = V
		l = e
		n = U
		o = K
		p = y
		q = v
		r = z
		s = w
		t = x
		u = 2
		goto a
	}
	L = cI
	goto M
aK:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 16
	fr = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = *(*int32)(unsafe.Add(a, uint32(as)))
	ft = *(*int32)(unsafe.Add(a, uint32(as)+4))
	fu = *(*int32)(unsafe.Add(a, uint32(as)+8))
	fv = *(*int32)(unsafe.Add(a, uint32(as)+12))
	X = fs
	ct = fv
	cu = ft
	cv = fu
	goto aL
aZ:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = 0
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(at))) = X
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bf
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 16
	cI = 0
	goto k
aM:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	cw = fC
	goto aN
aO:
	bf = ct
	bg = cu
	bh = cv
	cF = W
	goto aR
aP:
	fI = *(*int32)(unsafe.Add(a, uint32(cD+48)))
	be = fI
	goto aQ
aS:
	cG = fD
	goto aT
aU:
	cH = cG
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn11525(m, X, bg, bh)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		goto aZ
	}
	goto aX
aY:
	cI = bf
	goto k
N:
	*(*int32)(unsafe.Add(a, uint32(V+12))) = K
	fX = m.G0
	bj = fX - 16
	m.G0 = bj
	if e == 0 {
		goto e
	}
	fY = *(*int32)(unsafe.Add(a, _consts[40]))
	if fY != 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn12770(m, e)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = bj + 16
	bm = 1
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3+24)))
	N = *(*int32)(unsafe.Add(a, uint32(f4+76)))
	switch L - 6 {
	case 0:
		ao = bm
		a0 = N
		a1 = L
		R = N
		a2 = y
		a3 = v
		a4 = z
		a5 = w
		a6 = x
		goto d
	default:
		bO = bm
		am = N
		aR = L
		bP = N
		bQ = y
		bR = v
		bS = z
		bT = w
		bU = x
		goto al
	case 2:
		dt = bm
		j = N
		du = L
		dv = N
		ah = y
		ai = v
		aj = z
		ak = w
		al = x
		goto af
	}
a0:
	cJ = *(*int32)(unsafe.Add(a, _consts[36]))
	if cJ == 0 {
		goto a1
	}
	Y = cJ
a2:
	if Y == 0 {
		au = Y
		goto b
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[37]))
	if f0 != 0 {
		au = Y
		goto b
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(Y+328)))
	m.StepsLeft = b - 1
	Fn5763(m, f1, e)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	f2 = Fn5645(m, au)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, f2, e)
	a = m.M
	b = m.StepsLeft
	goto e
a1:
	m.StepsLeft = b - 1
	bk = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = bk
	bl = 0
	if bk == bl {
		au = bl
		goto b
	}
	cK = *(*int32)(unsafe.Add(a, uint32(bk+28)))
	if cK == 0 {
		au = bl
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(cK+12)))
	Y = fZ
	goto a2
P:
	bn = 16
	*(*int32)(unsafe.Add(a, uint32(D+12))) = c + bn
	Z = *(*int32)(unsafe.Add(a, uint32(c)+48))
	av = *(*int32)(unsafe.Add(a, uint32(Z+bn)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = av
	cM = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[41])))
	cN = cM + 20
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(cM+bn))))
	if f6&1 == 0 {
		goto a3
	}
	cO = cN
a4:
	cP = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	if cP < 2 {
		bo = c + 12
		goto l
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+1)))
	if f8&32 != 0 {
		bo = av + 12
		goto l
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(av+20)))
	bo = f9
l:
	cQ = Z + 16
	cR = 2
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	ga = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gb = *(*int32)(unsafe.Add(a, uint32(ga+24)))
	*(*int32)(unsafe.Add(a, uint32(gb+76))) = cR
	gc = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[41])))
	cS = gd
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(cS+20)))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if cT != 3 {
		goto a6
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bp+4)))
	cS = ge
	goto a5
a3:
	f7 = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = f7
	goto a4
m:
	gg = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bq = 24
	gh = *(*int32)(unsafe.Add(a, uint32(gg+bq)))
	*(*int32)(unsafe.Add(a, uint32(gh - -64))) = cV
	gi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gj = *(*int32)(unsafe.Add(a, uint32(gi+bq)))
	br = 0
	*(*int32)(unsafe.Add(a, uint32(gj+68))) = br
	gk = *(*int32)(unsafe.Add(a, uint32(c)+44))
	gl = *(*int32)(unsafe.Add(a, uint32(gk+bq)))
	gm = *(*int32)(unsafe.Add(a, uint32(gl+28)))
	cW = *(*int32)(unsafe.Add(a, uint32(gm+12)))
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(cW+22))))
	aa = Z
	E = cO
	O = br
	aw = cW
	ax = base.B2i32(gn&8 == br)
	F = bo
	G = cP
	H = cQ
	goto Q
n:
	cV = 0
	goto m
a7:
	cU = *(*int32)(unsafe.Add(a, uint32(bp+8)))
	if cU == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	gf = Fn10860(m, cU)
	a = m.M
	b = m.StepsLeft
	cV = gf
	goto m
a6:
	if cT-2 != 0 {
		goto a7
	}
	goto n
R:
	if ax != 0 {
		c0 = aw
		bs = ax
		goto V
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cY = 8
	gq = *(*int32)(unsafe.Add(a, uint32(cX+cY)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cX+24)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cZ
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 524288
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 10
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = 8589934592
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = gq
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 0
	gr = *(*int32)(unsafe.Add(a, uint32(cZ+cY)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gr
	ay = aw + 16
	az = c + 52
	goto S
T:
	m.StepsLeft = b - 1
	Fn11539(m, az, ay, 0)
	a = m.M
	b = m.StepsLeft
	gt = m.G1
	if gt == 1 {
		k = D
		l = aa
		n = E
		o = O
		p = ay
		q = az
		r = F
		s = G
		t = H
		u = 3
		goto a
	}
	goto U
W:
	gv = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[41])))
	aA = gw
	goto X
Y:
	aB = 0
	gy = m.G1
	if gy == 2 {
		goto a8
	}
	I = aA
	c1 = aB
	c2 = aB
a9:
	gG = m.G1
	if gG == 2 {
		goto ba
	}
	bu = aB
bb:
	gN = m.G1
	if gN == 0 {
		goto bc
	}
	bw = c1
	ab = c2
	c5 = aB
bd:
	gR = m.G1
	if gR == 0 {
		goto be
	}
	aC = bw
bf:
	gU = m.G1
	if aC != 0 {
		goto bg
	}
	c6 = 1
bh:
	bx = 0
	gV = m.G1
	if base.B2i32(gV == bx)|base.B2i32(bu == bx) != 0 {
		goto bi
	}
	c7 = bx
bj:
	if c7 != 0 {
		goto bk
	}
bl:
	gX = m.G1
	if gX == 0 {
		goto bm
	}
	by = ab
bn:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(bu == 1) != 0 {
		goto bo
	}
	aD = I
bp:
	g2 = m.G1
	if g2 == 0 {
		goto bq
	}
	da = aC
br:
	db = da
bs:
	g6 = m.G1
	if g6 == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hg = m.G1
	if hg == 1 {
		k = D
		l = aa
		n = E
		o = O
		p = aA
		q = bs
		r = F
		s = G
		t = H
		u = 4
		goto a
	}
	ac = de
	goto Z
a8:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 12
	gC = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(gC)))
	gD = *(*int32)(unsafe.Add(a, uint32(bt)))
	gE = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	I = gD
	c1 = gF
	c2 = gE
	goto a9
p:
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = dd
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 4
	hc = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = I
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = dc
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = aC
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 12
	de = 0
	goto o
ba:
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ - 4
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	bu = gM
	goto bb
bc:
	c3 = I + 20
	c4 = 0
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(I+16))))
	if gO&1 == c4 {
		goto bu
	}
	bv = c3
bv:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+1)))
	bw = c4
	ab = bv
	c5 = base.B2i32(gQ&8 == 0)
	goto bd
bu:
	gP = *(*int32)(unsafe.Add(a, uint32(c3)))
	bv = gP
	goto bv
be:
	if c5 != 0 {
		db = bw
		goto bs
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(gS)+2)))
	aC = gT & 64
	goto bf
bg:
	c6 = gU
	goto bh
bi:
	c7 = c6
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn8118(m, I, ab)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		dc = ab
		dd = 0
		goto p
	}
	goto bl
bm:
	gY = *(*int32)(unsafe.Add(a, _consts[42]))
	by = gY
	goto bn
bo:
	m.StepsLeft = b - 1
	g0 = Fn10726(m, I, by)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	g1 = m.G1
	if g1 == c8 {
		dc = by
		dd = c8
		goto p
	}
	aD = g0
	goto bp
bq:
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+1)))
	if g3&32 != 0 {
		goto bw
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aD+20)))
	c9 = g4
bx:
	g5 = *(*int32)(unsafe.Add(a, uint32(c9+4)))
	da = g5
	goto br
bw:
	c9 = aD + 12
	goto bx
bt:
	de = db
	goto o
aa:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+44))
	hj = *(*int32)(unsafe.Add(a, uint32(hi+24)))
	hk = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	aE = hk
	ad = hj
	goto ab
ac:
	aF = 0
	hm = m.G1
	if hm == 2 {
		goto by
	}
	ae = ad
	P = E
	aG = G
	aH = F
	aI = aE
	aJ = aF
	bA = ac
	df = aF
bz:
	hz = m.G1
	if hz == 2 {
		goto bA
	}
	bB = aF
bB:
	hG = m.G1
	hH = m.G1
	if hH != 0 {
		goto bC
	}
	aK = P
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if dg != 3 {
		goto bE
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ+20)))
	aK = hK
	goto bD
f:
	h3 = m.G1
	if h3 == 1 {
		k = D
		l = aE
		n = E
		o = O
		p = ac
		q = ad
		r = F
		s = G
		t = H
		u = 5
		goto a
	}
	bE = bD
	goto ad
by:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 32
	hq = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hq)))
	hr = *(*int32)(unsafe.Add(a, uint32(A)))
	hs = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(A)+8))
	hu = *(*int32)(unsafe.Add(a, uint32(A)+12))
	hv = *(*int32)(unsafe.Add(a, uint32(A)+16))
	hw = *(*int32)(unsafe.Add(a, uint32(A)+20))
	hx = *(*int32)(unsafe.Add(a, uint32(A)+24))
	hy = *(*int32)(unsafe.Add(a, uint32(A)+28))
	ae = hr
	P = hs
	aG = ht
	aH = hu
	aI = hv
	aJ = hw
	bA = hx
	df = hy
	goto bz
q:
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = dp
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 4
	hZ = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(B))) = do
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aH
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = bA
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = aL
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 32
	bD = 0
	goto f
bA:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 4
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	bB = hF
	goto bB
bC:
	aL = df
	di = aF
bF:
	if di != 0 {
		goto bG
	}
	dj = 1
bH:
	if dj != 0 {
		goto bI
	}
	aM = ae
bJ:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(bB == 1) != 0 {
		goto bK
	}
	dn = aM
bL:
	hT = m.G1
	if hT == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	aL = dh
	di = base.B2i32(hL&1 == 0)
	goto bF
bN:
	dh = 10
	goto r
bE:
	if dg == 2 {
		goto bN
	}
	hI = *(*int32)(unsafe.Add(a, uint32(aK+4)))
	dh = hI
	goto r
bG:
	dj = hG
	goto bH
bI:
	hM = m.G1
	dk = 0
	if base.B2i32(hM == dk)|base.B2i32(bB == dk) != 0 {
		goto bO
	}
	bC = ae
bP:
	hP = m.G1
	if hP == 0 {
		goto bQ
	}
	aM = bC
	goto bJ
bO:
	dl = 0
	m.StepsLeft = b - 1
	hN = Fn11196(m, ae, P, aL, aG, aH, aI, aJ, dl)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		do = ae
		dp = dl
		goto q
	}
	bC = hN
	goto bP
bQ:
	bD = bC
	goto f
bK:
	m.StepsLeft = b - 1
	hR = Fn11197(m, aM, P, aL, aG, aH, aI, aJ, bA)
	a = m.M
	b = m.StepsLeft
	dm = 1
	hS = m.G1
	if hS == dm {
		do = aM
		dp = dm
		goto q
	}
	dn = hR
	goto bL
bM:
	bD = dn
	goto f
ae:
	*(*int32)(unsafe.Add(a, uint32(H))) = bE
	dq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(D+12))) = dq
	af = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h5 = m.G0
	bF = h5 - 16
	m.G0 = bF
	if af == 0 {
		goto g
	}
	h6 = *(*int32)(unsafe.Add(a, _consts[40]))
	if h6 != 0 {
		goto bR
	}
	m.StepsLeft = b - 1
	Fn12770(m, af)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = bF + 16
	dP = af
	dQ = dq
	dR = E
	dS = O
	dT = ac
	dU = ad
	dV = F
	dW = G
	dX = H
	goto ao
bR:
	dr = *(*int32)(unsafe.Add(a, _consts[36]))
	if dr == 0 {
		goto bS
	}
	ag = dr
bT:
	if ag == 0 {
		aN = ag
		goto c
	}
	h8 = *(*int32)(unsafe.Add(a, _consts[37]))
	if h8 != 0 {
		aN = ag
		goto c
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(ag+328)))
	m.StepsLeft = b - 1
	Fn5763(m, h9, af)
	a = m.M
	b = m.StepsLeft
	goto g
c:
	m.StepsLeft = b - 1
	ia = Fn5645(m, aN)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5763(m, ia, af)
	a = m.M
	b = m.StepsLeft
	goto g
bS:
	m.StepsLeft = b - 1
	bG = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = bG
	bH = 0
	if bG == bH {
		aN = bH
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bG+28)))
	if ds == 0 {
		aN = bH
		goto c
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(ds+12)))
	ag = h7
	goto bT
ag:
	bI = 0
	dw = base.B2i32(j == 5)
	if j == 5 {
		ao = bI
		a0 = j
		a1 = dw
		R = bI
		a2 = ah
		a3 = ai
		a4 = aj
		a5 = ak
		a6 = al
		goto d
	}
	ic = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aO = ic
	aP = dw
	bJ = bI
	goto ah
ai:
	dx = 0
	ie = m.G1
	if ie == 2 {
		goto bU
	}
	aQ = aO
	bL = j
	dy = dx
bV:
	in = m.G1
	if in == 2 {
		goto bW
	}
	dz = dx
bX:
	iu = m.G1
	if iu == 0 {
		goto bY
	}
	bM = dy
bZ:
	iw = m.G1
	dA = 0
	if base.B2i32(iw == dA)|base.B2i32(dz == dA) != 0 {
		goto b0
	}
b1:
	iz = m.G1
	if iz == 0 {
		goto b2
	}
s:
	iL = m.G1
	if iL == 1 {
		k = aO
		l = j
		n = aP
		o = bJ
		p = ah
		q = ai
		r = aj
		s = ak
		t = al
		u = 6
		goto a
	}
	goto aj
bU:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 12
	ij = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(ij)))
	ik = *(*int32)(unsafe.Add(a, uint32(bK)))
	il = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	im = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	aQ = ik
	bL = il
	dy = im
	goto bV
b3:
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = 0
	iE = m.G2
	iF = m.G2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iG + 4
	iH = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = bM
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK + 12
	goto s
bW:
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq - 4
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	dz = it
	goto bX
bY:
	iv = *(*int32)(unsafe.Add(a, uint32(aQ+180)))
	bM = iv
	goto bZ
b0:
	m.StepsLeft = b - 1
	ix = Fn4046(m, bM, bL)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		goto b3
	}
	goto b1
b2:
	dB = aQ + 160
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	iB = iA & 127
	*(*uint8)(unsafe.Add(a, uint32(dB))) = uint8(iB)
	goto s
ak:
	ao = 1
	a0 = j
	a1 = aP
	R = j
	a2 = ah
	a3 = ai
	a4 = aj
	a5 = ak
	a6 = al
	goto d
am:
	Q = 0
	iO = m.G1
	if iO == 2 {
		goto b4
	}
	aT = aR
	dC = Q
	dD = Q
	dE = Q
b5:
	iX = m.G1
	if iX == 2 {
		goto b6
	}
	dF = Q
b7:
	i4 = m.G1
	if i4 == 0 {
		goto b8
	}
	aU = dC
	an = dD
	bV = dE
	dH = Q
	dI = Q
b9:
	i6 = m.G1
	if i6 == 0 {
		goto ca
	}
	aY = an
	bW = bV
cb:
	i9 = m.G1
	dK = 0
	if base.B2i32(i9 == dK)|base.B2i32(dF == dK) != 0 {
		goto cc
	}
	dL = aY
cd:
	dM = dL
ce:
	jc = m.G1
	if jc == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	jm = m.G1
	if jm == 1 {
		k = bO
		l = am
		n = aR
		o = bP
		p = bQ
		q = bR
		r = bS
		s = bT
		t = bU
		u = 7
		goto a
	}
	dO = dN
	goto an
b4:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 16
	iS = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(aS)))
	iU = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	aT = iT
	dC = iW
	dD = iU
	dE = iV
	goto b5
cg:
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(je))) = 0
	jf = m.G2
	jg = m.G2
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = jh + 4
	ji = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(ji)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aT
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = bW
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = aU
	jj = m.G2
	jk = m.G2
	jl = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = jl + 16
	dN = 0
	goto t
b6:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	dF = i3
	goto b7
b8:
	i5 = m.G0
	dG = i5 - 16
	m.G0 = dG
	aU = dG
	an = 2
	bV = 25227249
	dH = 25227654
	dI = aT - 1
	goto b9
ca:
	switch dI {
	case 0:
		aV = dH
		goto h
	case 1:
		goto ch
	case 2:
		goto ci
	case 3:
		goto cj
	case 4:
		aW = an
		aX = bV
	default:
		dM = an
		goto ce
	}
i:
	aY = aW
	bW = aX
	goto cb
h:
	if am != 10 {
		goto ck
	}
	dJ = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = dJ
	i7 = *(*int32)(unsafe.Add(a, uint32(dJ+12)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7+4)))
	aW = i8
	aX = aV
	goto i
ch:
	aV = 25245840
	goto h
cj:
	aW = an
	aX = 25262013
	goto i
ci:
	aV = 25174396
	goto h
ck:
	aW = am
	aX = aV
	goto i
cc:
	m.StepsLeft = b - 1
	ja = Fn11213(m, bW, aY, aT)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		goto cg
	}
	dL = ja
	goto cd
cf:
	m.G0 = aU + 16
	dN = dM
	goto t
ap:
	dY = dP
	goto aq
ar:
	jp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bX = jp
	goto as
at:
	dZ = 0
	jr = m.G1
	if jr == 2 {
		goto cl
	}
	C = bX
	bZ = ao
	d0 = dZ
cm:
	jz = m.G1
	if jz == 2 {
		goto cn
	}
	b0 = dZ
co:
	jG = m.G1
	if jG == 0 {
		goto cp
	}
	b4 = C
	b5 = bZ
	b6 = d0
cq:
	jQ = m.G1
	ec = 0
	if base.B2i32(jQ == ec)|base.B2i32(b0 == ec) != 0 {
		goto cr
	}
cs:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(b0 == 1) != 0 {
		goto ct
	}
cu:
	jV = m.G1
	if jV == 0 {
		goto cv
	}
cw:
	j5 = m.G1
	if j5 == 1 {
		k = ao
		l = bX
		n = a1
		o = R
		p = a2
		q = a3
		r = a4
		s = a5
		t = a6
		u = 8
		goto a
	}
	goto au
cl:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 12
	jv = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(bY)))
	jx = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	C = jw
	bZ = jx
	d0 = jy
	goto cm
u:
	jW = m.G2
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = ee
	jY = m.G2
	jZ = m.G2
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = j0 + 4
	j1 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b4
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(b7)+8)) = b6
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 + 12
	goto cw
cn:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	b0 = jF
	goto co
cp:
	jH = m.G0
	d1 = 16
	J = jH - d1
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = R
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[38]))))
	jJ = jI | 3
	*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[38]))) = uint8(jJ)
	jK = *(*int32)(unsafe.Add(a, uint32(C+d1)))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = jK
	m.StepsLeft = b - 1
	Fn11250(m, C+48)
	a = m.M
	b = m.StepsLeft
	d2 = 0
	*(*int32)(unsafe.Add(a, uint32(C+44))) = d2
	*(*int32)(unsafe.Add(a, uint32(C+36))) = d2
	m.StepsLeft = b - 1
	jL = Fn11172(m)
	a = m.M
	b = m.StepsLeft
	d3 = *(*int32)(unsafe.Add(a, uint32(jL+24)))
	b1 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[43])))
	if b1 != 0 {
		goto cx
	}
	m.StepsLeft = b - 1
	d5 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = d5
	jM = *(*int32)(unsafe.Add(a, uint32(d5+28)))
	jN = *(*int32)(unsafe.Add(a, uint32(jM+240)))
	b2 = jN
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[44])))
	if d6 != 0 {
		b2 = d6
		goto cy
	}
	b3 = b2
cz:
	if bZ != 0 {
		goto cA
	}
	d8 = R
cB:
	d9 = d8 & -3
	if d9 != 0 {
		goto cC
	}
	ea = 1
cD:
	if d9 != 0 {
		goto cE
	}
	eb = J + 4
cF:
	b4 = eb
	b5 = ea
	b6 = b3
	goto cq
cx:
	d4 = 0
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[44]))) = d4
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[43]))) = d4
	b3 = b1
	goto cz
cA:
	d7 = b3 - -64
	jO = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = jO | 2
	jP = *(*int32)(unsafe.Add(a, uint32(J)+8))
	d8 = jP
	goto cB
cC:
	ea = -1
	goto cD
cE:
	eb = J + 8
	goto cF
cr:
	a7 = 0
	m.StepsLeft = b - 1
	jR = Fn4883(m, b6, b5, b4, a7, a7, a7)
	a = m.M
	b = m.StepsLeft
	jS = m.G1
	if jS == 1 {
		ee = a7
		goto u
	}
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn5290(m, 0)
	a = m.M
	b = m.StepsLeft
	ed = 1
	jU = m.G1
	if jU == ed {
		ee = ed
		goto u
	}
	goto cu
cv:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, eN, eO, eP, eQ, eR, x, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, F, ak, Q, cB, G, cC, t, q, e, c, e2, e3, e4, e5, e6 int32
	var e7, e8, d, e9, fa, cD, al, y, fb, cE, fc, cF, bh, cG, fd, cH int32
	var cI, am, z, fe, cJ, bi, ff, fg, fh, fi, fj, cK, fk, fl, R, cL int32
	var fm, fn, fo, fp, fq, fr, fs, bj, ft, cM, an, cN, fu, ao, fv, cO int32
	var fw, fx, bk, fy, V, cP, fz, fA, bl, fB, fC, cQ, fD, cR, fE, cS int32
	var cT, cU, fF, fG, fH, fI, fJ, fK, cV, fL, fM, fN, bm, fO, f, fP int32
	var cW, fQ, fR, I, fS, bn, fT, fU, fV, fW, fX, ap, fY, fZ, f0, f1 int32
	var bo, aq, cX, cY, f2, f3, f4, f5, f6, f7, f8, cZ, f9, ga, bp, bq int32
	var ar, gb, c0, gc, gd, c1, ge, gf, c2, gg, gh, gi, gj, gk, gl, as int32
	var gm, gn, gp, c3, c4, gq, J, gr, gs, br, gt, gu, gv, gw, gx, at int32
	var gy, gz, gA, gB, S, au, c5, c6, gC, gD, gE, gF, gG, gH, gI, bs int32
	var gJ, gK, c7, W, K, gL, gM, c8, gN, gO, c9, av, gP, da, gQ, gR int32
	var bt, bu, gS, db, gT, gU, dc, dd, de, df, gV, gW, gX, gY, gZ, g0 int32
	var aw, g1, g2, g3, dg, g4, dh, g5, bv, g6, ax, g7, g8, g9, ha, hb int32
	var bw, hc, hd, he, di, bx, by, hf, ay, hg, hh, hi, hj, hk, hl, hm int32
	var bz, hn, dj, ho, hp, bA, hq, dk, bB, bC, hr, hs, ht, hu, hv, az int32
	var hw, hx, dl, hy, dm, dn, hz, do, dp, dq, dr, hA, hB, hC, hD, hE int32
	var hF, bD, hG, hH, hI, ds, hJ, bE, dt, hK, du, dv, B, hL, hM, X int32
	var hN, dw, hO, hP, hQ, T, hR, hS, hT, bF, dx, dy, aA, Y, hU, bG int32
	var hV, hW, hX, hY, hZ, aB, h0, h1, h2, h3, bH, aC, dz, dA, h4, h5 int32
	var h6, h7, h8, h9, ia, dB, ib, ic, bI, bJ, aD, id, dC, ie, ig, dD int32
	var ih, ii, dE, ij, ik, il, im, in, io, aE, ip, iq, ir, dF, is, Z int32
	var it, dG, iu, aF, aa, iv, iw, ix, U, iy, iz, dH, aG, iA, iB, iC int32
	var aH, bK, iD, iE, iF, ab, dI, bL, bM, bN, iG, dJ, dK, bO, aI, aJ int32
	var bP, dL, iH, aK, iI, aL, iJ, iK, iL, iM, iN, bQ, iO, iP, iQ, dM int32
	var bR, bS, iR, aM, iS, iT, iU, iV, iW, iX, iY, bT, iZ, dN, i0, i1 int32
	var bU, i2, dO, bV, bW, i3, i4, i5, i6, i7, aN, i8, i9, dP, ja, dQ int32
	var dR, jb, dS, dT, dU, dV, jc, jd, je, jf, jg, jh, bX, ji, jj, jk int32
	var dW, jl, aO, dX, jm, bY, jn, aP, jo, jp, jq, jr, js, aQ, jt, ju int32
	var jv, jw, u, dY, bZ, ac, jx, jy, jz, jA, jB, jC, jD, aR, jE, aS int32
	var jF, jG, dZ, aT, aU, jH, d0, jI, jJ, C, jK, aV, jL, jM, d1, aW int32
	var aX, jN, jO, d2, jP, d3, jQ, jR, d4, d5, d6, d7, d8, jS, d9, ea int32
	var eb, ec, jT, jU, b0, jV, jW, jX, b1, b2, b3, b4, b5, jY, jZ, j0 int32
	var j1, j2, j3, aY, j4, j5, j6, ed, j7, ee, aZ, r, L, s, v, j8 int32
	var j9, a0, ka, kb, kc, a1, kd, b6, ke, kf, kg, kh, ki, b7, kj, kk int32
	var kl, a2, b8, ef, km, kn, ko, kp, kq, kr, ks, eg, kt, ku, b9, kv int32
	var eh, ei, kw, kx, ej, ky, kz, kA, kB, kC, kD, kE, ca, kF, kG, kH int32
	var ek, kI, D, kJ, kK, kL, N, kM, kN, ad, ae, kO, el, kP, cb, kQ int32
	var kR, kS, kT, kU, a3, kV, kW, kX, kY, a4, cc, cd, ce, kZ, k0, k1 int32
	var k2, k3, k4, k5, k6, em, en, k7, k8, eo, k9, la, lb, lc, ld, le int32
	var lf, a5, lg, lh, li, ep, lj, cf, lk, a6, ll, a7, lm, eq, ln, lo int32
	var lp, lq, lr, af, ls, lt, lu, lv, lw, a8, cg, ch, ci, cj, lx, ly int32
	var lz, lA, lB, lC, lD, lE, er, lF, lG, es, lH, lI, lJ, lK, lL, lM int32
	var lN, ag, lO, lP, lQ, et, lR, eu, w, ev, lS, ck, ah, lT, lU, ew int32
	var ex, lV, cl, cm, lW, ey, lX, lY, lZ, l3, l4, l5, l6, H, l7, l8 int32
	var l9, ma, mb, mc, md, ez, me, eA, mf, mg, mh, eB, mi, mj, eC, eD int32
	var mk, ml, mm, mn, mo, mp, eE, mq, mr, ms, mt, mu, eF, mv, eG, ai int32
	var mw, mx, my, mz, mA, mB, O, mC, mD, mE, mF, mG, mH, mI, cn, co int32
	var cp, cq, cr, cs, ct, mJ, mK, mL, mM, mN, mO, mP, mQ, eH, eI, mR int32
	var mS, mT, mU, mV, mW, mX, P, mY, mZ, m0, m1, m2, aj, a9, ba, bb int32
	var bc, bd, be, bf, m3, cu, m4, m5, m6, m7, m8, cv, m9, na, nb, bg int32
	var cw, cx, nc, nd, ne, nf, ng, nh, ni, cy, nj, eJ, nk, nl, cz, nm int32
	var eK, nn, no, eL, eM, np, nq, nr, ns, nt, nu, cA, nv, nw, nx, ny int32
	var nz, g, h, i, j, k, l, n, o, p, nA, nB, nC, nD, nE, nF int32
	var A, nG, nH, nI int32
	E = 0
	eN = m.G1
	if eN == 2 {
		goto A
	}
	F = l0
	ak = l1
	Q = l2
	cB = E
	G = E
	cC = E
	t = E
	q = E
	e = E
	c = E
B:
	e2 = m.G1
	if e2 == 2 {
		goto C
	}
	d = E
D:
	e9 = m.G1
	if e9 == 0 {
		goto E
	}
	al = cB
	y = cC
F:
	fb = m.G1
	if fb == 0 {
		goto G
	}
	am = ak
	z = al
H:
	fe = m.G1
	cJ = 0
	if base.B2i32(fe == cJ)|base.B2i32(d == cJ) != 0 {
		goto I
	}
	f = am
J:
	fP = m.G1
	if fP == 0 {
		goto K
	}
	I = F
L:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(d == 1) != 0 {
		goto M
	}
	J = G
N:
	gr = m.G1
	if gr == 0 {
		goto O
	}
P:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(d == 2) != 0 {
		goto Q
	}
	dh = I
R:
	g5 = m.G1
	if g5 == 0 {
		goto S
	}
	bv = dh
T:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(d == 3) != 0 {
		goto U
	}
	bE = bv
V:
	if bE != 0 {
		goto W
	}
	dt = 0
X:
	hK = m.G1
	if hK != 0 {
		goto Y
	}
	du = dt
Z:
	dv = bE
	B = du
aa:
	hL = m.G1
	if hL == 0 {
		goto ab
	}
	X = dv
ac:
	hN = m.G1
	if X != 0 {
		goto ad
	}
	dw = 1
ae:
	if dw != 0 {
		goto af
	}
	aA = X
	Y = z
ag:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(d == 5) != 0 {
		goto ah
	}
	Z = aA
ai:
	it = m.G1
	if it == 0 {
		goto aj
	}
	aF = Z
	aa = t
ak:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(d == 6) != 0 {
		goto al
	}
	U = aF
am:
	iy = m.G1
	if iy == 0 {
		goto an
	}
	aH = U
	bK = Y
ao:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(d == 7) != 0 {
		goto ap
	}
aq:
	iF = m.G1
	if iF == 0 {
		goto ar
	}
	ab = aH
	dI = f
	bL = bK
	bM = B
	bN = aa
as:
	iG = m.G1
	if iG == 0 {
		goto at
	}
	dK = dI
au:
	bO = ab
	aI = dK
	aJ = bL
	bP = bM
	dL = bN
av:
	iH = m.G1
	if iH != 0 {
		goto aw
	}
	aK = 0
ax:
	iI = m.G1
	if base.B2i32(iI == 0)|base.B2i32(d == 8) != 0 {
		goto ay
	}
	aO = bO
az:
	if aO != 0 {
		goto aA
	}
	dX = 0
aB:
	jm = m.G1
	if jm != 0 {
		goto aC
	}
	bY = dX
aD:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(d == 9) != 0 {
		goto aE
	}
	ee = aI
aF:
	aZ = aO
	r = ee
	L = aJ
	s = bY
	v = aK
b:
	j8 = m.G1
	if j8 == 0 {
		goto aG
	}
	a0 = aZ
aH:
	ka = m.G1
	if base.B2i32(ka == 0)|base.B2i32(d == 10) != 0 {
		goto aI
	}
	a1 = a0
aJ:
	kd = m.G1
	if base.B2i32(kd == 0)|base.B2i32(d == 11) != 0 {
		goto aK
	}
	D = q
aL:
	kJ = m.G1
	if base.B2i32(kJ == 0)|base.B2i32(d == 12) != 0 {
		goto aM
	}
	N = e
aN:
	kM = m.G1
	if kM == 0 {
		goto aO
	}
	ad = a1
	ae = L
aP:
	kO = m.G1
	if ae != 0 {
		goto aQ
	}
	el = 1
aR:
	if el != 0 {
		goto aS
	}
	a6 = ad
aT:
	ll = m.G1
	if ll != 0 {
		goto aU
	}
	a7 = y + 12
aV:
	lm = m.G1
	if base.B2i32(lm == 0)|base.B2i32(d == 14) != 0 {
		goto aW
	}
	eu = a6
aX:
	w = eu
	ev = a7
aY:
	lS = m.G1
	if lS == 0 {
		goto aZ
	}
	ck = ev
	ah = c
a0:
	lT = m.G1
	if lT == 0 {
		goto a1
	}
	cm = ck
a2:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(d == 15) != 0 {
		goto a3
	}
	eG = cm
a4:
	ai = eG
g:
	mw = m.G1
	if base.B2i32(mw == 0)|base.B2i32(d == 16) != 0 {
		goto a5
	}
a6:
	m2 = m.G1
	if m2 == 0 {
		goto a7
	}
	aj = w
	a9 = r
	ba = ai
	bb = s
	bc = v
	bd = D
	be = N
	bf = ah
c:
	m3 = m.G1
	if base.B2i32(m3 == 0)|base.B2i32(d == 17) != 0 {
		goto a8
	}
a9:
	nz = m.G1
	if nz == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 40
	eR = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(x)))
	eT = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(x)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(x)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(x)+20))
	eX = *(*int32)(unsafe.Add(a, uint32(x)+24))
	eY = *(*int32)(unsafe.Add(a, uint32(x)+28))
	eZ = *(*int32)(unsafe.Add(a, uint32(x)+32))
	e0 = *(*int32)(unsafe.Add(a, uint32(x)+36))
	e1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	F = eS
	ak = e1
	Q = eT
	cB = eU
	G = eW
	cC = eV
	t = eX
	q = eY
	e = eZ
	c = e0
	goto B
a:
	nA = m.G2
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	*(*int32)(unsafe.Add(a, uint32(nB))) = p
	nC = m.G2
	nD = m.G2
	nE = *(*int32)(unsafe.Add(a, uint32(nD)))
	*(*int32)(unsafe.Add(a, uint32(nC))) = nE + 4
	nF = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(nF)))
	*(*int32)(unsafe.Add(a, uint32(A))) = g
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+36)) = o
	nG = m.G2
	nH = m.G2
	nI = *(*int32)(unsafe.Add(a, uint32(nH)))
	*(*int32)(unsafe.Add(a, uint32(nG))) = nI + 40
	m.StepsLeft = b
	return 0
C:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	d = e8
	goto D
E:
	fa = m.G0
	cD = fa - 16
	m.G0 = cD
	al = base.B2i32(F <= 0)
	y = cD
	goto F
G:
	if al != 0 {
		ab = F
		dI = ak
		bL = al
		bM = G
		bN = t
		goto as
	}
	cE = *(*int32)(unsafe.Add(a, uint32(F<<2+ak-4)))
	fc = m.G0
	cF = 16
	bh = fc - cF
	m.G0 = bh
	m.StepsLeft = b - 1
	cG = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = cG
	fd = *(*int32)(unsafe.Add(a, uint32(cG+8)))
	m.StepsLeft = b - 1
	cH = Fn10861(m, fd)
	a = m.M
	b = m.StepsLeft
	m.G0 = bh + cF
	cI = base.B2i32(cH == 0)
	if cH == 0 {
		aj = F
		a9 = cE
		ba = cI
		bb = G
		bc = t
		bd = q
		be = e
		bf = c
		goto c
	}
	am = cE
	z = cI
	goto H
I:
	bi = 0
	ff = m.G1
	if ff == 2 {
		goto bb
	}
	R = am
	cL = bi
bc:
	fm = m.G1
	if fm == 2 {
		goto bd
	}
	bj = bi
be:
	ft = m.G1
	if ft == 0 {
		goto bf
	}
	an = cL
	cN = bi
bg:
	fu = m.G1
	if fu == 0 {
		goto bh
	}
	ao = an
bi:
	fv = m.G1
	cO = 0
	if base.B2i32(fv == cO)|base.B2i32(bj == cO) != 0 {
		goto bj
	}
	bk = R
bk:
	fy = m.G1
	if fy == 0 {
		goto bl
	}
	V = bk
	cP = ao
bm:
	fz = m.G1
	if fz == 0 {
		goto bn
	}
	bl = cP
bo:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(bj == 1) != 0 {
		goto bp
	}
	cR = V
bq:
	fE = m.G1
	if fE == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fO = m.G1
	if fO == 1 {
		g = F
		h = am
		i = z
		j = G
		k = t
		l = q
		n = e
		o = c
		p = 0
		goto a
	}
	f = bm
	goto J
bb:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 8
	fj = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(cK)))
	fl = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	R = fk
	cL = fl
	goto bc
h:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = cU
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cS
	*(*int32)(unsafe.Add(a, uint32(cV)+4)) = cT
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 8
	bm = 0
	goto d
bd:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	bj = fs
	goto be
bf:
	cM = *(*int32)(unsafe.Add(a, uint32(R)))
	an = cM
	cN = cM & 32768
	goto bg
bh:
	if cN != 0 {
		V = R
		cP = an
		goto bm
	}
	ao = int32(uint32(an)>>16) & 15
	goto bi
bj:
	m.StepsLeft = b - 1
	fw = Fn6033(m, R, ao)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		cS = R
		cT = ao
		cU = 0
		goto h
	}
	bk = fw
	goto bk
bl:
	bm = bk
	goto d
bn:
	fA = *(*int32)(unsafe.Add(a, uint32(V+28)))
	bl = fA
	goto bo
bp:
	m.StepsLeft = b - 1
	fC = Fn6033(m, V, bl)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	fD = m.G1
	if fD == cQ {
		cS = V
		cT = bl
		cU = cQ
		goto h
	}
	cR = fC
	goto bq
br:
	bm = cR
	goto d
K:
	cW = F - 1
	if cW != 0 {
		aj = cW
		a9 = f
		ba = z
		bb = G
		bc = t
		bd = q
		be = e
		bf = c
		goto c
	}
	fQ = base.B2i32(f == 2)
	if f == 2 {
		bO = fQ
		aI = f
		aJ = z
		bP = G
		dL = t
		goto av
	}
	fR = *(*int32)(unsafe.Add(a, _consts[45]))
	I = fR
	goto L
M:
	bn = 0
	fT = m.G1
	if fT == 2 {
		goto bs
	}
	bo = f
	aq = I
	cX = bn
	cY = bn
bt:
	f2 = m.G1
	if f2 == 2 {
		goto bu
	}
	cZ = bn
bv:
	f9 = m.G1
	if f9 == 0 {
		goto bw
	}
	bq = cX
	ar = cY
bx:
	gb = m.G1
	c0 = 0
	if base.B2i32(gb == c0)|base.B2i32(cZ == c0) != 0 {
		goto by
	}
	c1 = aq
bz:
	ge = m.G1
	if ge == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c4 = 1
	gq = m.G1
	if gq == c4 {
		g = I
		h = f
		i = z
		j = G
		k = t
		l = q
		n = e
		o = c
		p = c4
		goto a
	}
	J = c3
	goto N
bs:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 16
	fX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(ap)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	bo = fY
	aq = fZ
	cX = f1
	cY = f0
	goto bt
bB:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = 0
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bo
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bq
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 16
	c3 = 0
	goto i
bu:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	cZ = f8
	goto bv
bw:
	ga = m.G0
	bp = ga - 16
	m.G0 = bp
	bq = bp + 12
	ar = bp
	goto bx
by:
	m.StepsLeft = b - 1
	gc = Fn6050(m, bo, aq, bq)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		goto bB
	}
	c1 = gc
	goto bz
bA:
	gf = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	m.G0 = ar + 16
	if c1 != 0 {
		goto bC
	}
	c2 = 2
bD:
	c3 = c2
	goto i
bC:
	c2 = gf
	goto bD
O:
	switch J {
	case 0, 6:
		dv = I
		B = J
		goto aa
	default:
	case 2:
		bv = I
		goto T
	}
	goto P
Q:
	br = 0
	gt = m.G1
	if gt == 2 {
		goto bE
	}
	S = J
	au = 25183962
	c5 = br
	c6 = br
bF:
	gC = m.G1
	if gC == 2 {
		goto bG
	}
	bs = br
bH:
	gJ = m.G1
	if gJ == 0 {
		goto bI
	}
	W = c5
	K = c6
bJ:
	gL = m.G1
	if gL == 0 {
		goto bK
	}
	gM = m.G1
	c8 = 0
	if base.B2i32(gM == c8)|base.B2i32(bs == c8) != 0 {
		goto bL
	}
bM:
	gO = m.G1
	if gO != 0 {
		goto bN
	}
	c9 = base.B2i32(S != 2)
bO:
	av = c9
j:
	gP = m.G1
	if gP == 0 {
		goto bP
	}
	da = av
bQ:
	gQ = m.G1
	if gQ == 0 {
		goto bR
	}
	bt = S
	bu = au
bS:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(bs == 1) != 0 {
		goto bT
	}
bU:
	gU = m.G1
	if gU == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g4 = m.G1
	if g4 == 1 {
		g = I
		h = f
		i = z
		j = J
		k = t
		l = q
		n = e
		o = c
		p = 2
		goto a
	}
	dh = dg
	goto R
bE:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 16
	gx = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(at)))
	gz = *(*int32)(unsafe.Add(a, uint32(at)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(at)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(at)+12))
	S = gy
	au = gz
	c5 = gB
	c6 = gA
	goto bF
l:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = df
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = dc
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = dd
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = de
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 16
	dg = 0
	goto k
bG:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	bs = gI
	goto bH
bI:
	gK = m.G0
	c7 = gK - 32
	m.G0 = c7
	W = 1
	K = c7
	goto bJ
bK:
	switch S {
	case 0:
		goto bW
	default:
	case 6:
		av = W
		goto j
	}
	da = W
	goto bQ
bW:
	av = 0
	goto j
bL:
	m.StepsLeft = b - 1
	Fn5117(m, 27770480, K)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		dc = S
		dd = au
		de = W
		df = 0
		goto l
	}
	goto bM
bN:
	c9 = W
	goto bO
bP:
	m.G0 = K + 32
	dg = av
	goto k
bR:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = S
	gR = *(*int32)(unsafe.Add(a, _consts[0]))
	bt = gR
	bu = K + 16
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn5099(m, bt, 27770480, bu)
	a = m.M
	b = m.StepsLeft
	db = 1
	gT = m.G1
	if gT == db {
		dc = bt
		dd = bu
		de = da
		df = db
		goto l
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	ax = 0
	g7 = m.G1
	if g7 == 2 {
		goto bX
	}
	di = ax
	bx = ax
	by = ax
bY:
	hf = m.G1
	if hf != 0 {
		goto bZ
	}
	ay = 0
b0:
	hg = m.G1
	if hg == 2 {
		goto b1
	}
	bz = ax
b2:
	hn = m.G1
	dj = 0
	if base.B2i32(hn == dj)|base.B2i32(bz == dj) != 0 {
		goto b3
	}
	bA = bx
b4:
	hq = m.G1
	if hq == 0 {
		goto b5
	}
	bB = bA
	bC = by
b6:
	hr = m.G1
	if hr == 0 {
		goto b7
	}
	az = ay
b8:
	hw = m.G1
	if base.B2i32(hw == 0)|base.B2i32(bz == 1) != 0 {
		goto b9
	}
	dm = az
ca:
	dn = dm
cb:
	hz = m.G1
	if hz == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hJ = m.G1
	if hJ == 1 {
		g = bv
		h = f
		i = z
		j = J
		k = t
		l = q
		n = e
		o = c
		p = 3
		goto a
	}
	bE = ds
	goto V
bX:
	g8 = m.G2
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(g8))) = ha - 12
	hb = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(hb)))
	hc = *(*int32)(unsafe.Add(a, uint32(bw)))
	hd = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	he = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	di = hc
	bx = he
	by = hd
	goto bY
n:
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = dr
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE + 4
	hF = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = do
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = dp
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = dq
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + 12
	ds = 0
	goto m
bZ:
	ay = di
	goto b0
b1:
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 4
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	bz = hm
	goto b2
b3:
	m.StepsLeft = b - 1
	ho = Fn8427(m)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		do = ay
		dp = bx
		dq = by
		dr = 0
		goto n
	}
	bA = ho
	goto b4
b5:
	dk = *(*int32)(unsafe.Add(a, _consts[46]))
	bB = base.B2i32(bA == dk)
	bC = dk
	goto b6
b7:
	if bB == 0 {
		goto cd
	}
ce:
	hu = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	hv = Fn12703(m, hu)
	a = m.M
	b = m.StepsLeft
	az = hv
	goto b8
cd:
	hs = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs+8)))
	if 0 <= ht {
		dn = ay
		goto cb
	}
	goto ce
b9:
	m.StepsLeft = b - 1
	hx = Fn12585(m, az)
	a = m.M
	b = m.StepsLeft
	dl = 1
	hy = m.G1
	if hy == dl {
		do = az
		dp = bB
		dq = bC
		dr = dl
		goto n
	}
	dm = hx
	goto ca
cc:
	ds = dn
	goto m
W:
	dt = 6
	goto X
Y:
	du = J
	goto Z
ab:
	hM = *(*int32)(unsafe.Add(a, _consts[48]))
	X = hM
	goto ac
ad:
	dw = hN
	goto ae
af:
	hO = m.G1
	if base.B2i32(hO == 0)|base.B2i32(d == 4) != 0 {
		goto cf
	}
	T = X
cg:
	hR = m.G1
	if hR == 0 {
		goto ch
	}
	dx = T
	dy = z
ci:
	aA = dx
	Y = dy
	goto ag
cf:
	m.StepsLeft = b - 1
	hP = Fn10027(m, 25219375, 5)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		g = X
		h = f
		i = z
		j = B
		k = t
		l = q
		n = e
		o = c
		p = 4
		goto a
	}
	T = hP
	goto cg
ch:
	hS = base.B2i32(T&1 == 0)
	if T&1 == 0 {
		goto cj
	}
	bF = T<<8 | 14
ck:
	*(*int32)(unsafe.Add(a, _consts[48])) = bF
	dx = bF
	dy = hS
	goto ci
cj:
	m.StepsLeft = b - 1
	hT = Fn10035(m, T)
	a = m.M
	b = m.StepsLeft
	bF = hT
	goto ck
ah:
	bG = 0
	hV = m.G1
	if hV == 2 {
		goto cl
	}
	bH = f
	aC = aA
	dz = bG
	dA = bG
cm:
	h4 = m.G1
	if h4 == 2 {
		goto cn
	}
	dB = bG
co:
	ib = m.G1
	if ib == 0 {
		goto cp
	}
	bJ = dz
	aD = dA
cq:
	id = m.G1
	dC = 0
	if base.B2i32(id == dC)|base.B2i32(dB == dC) != 0 {
		goto cr
	}
	dD = aC
cs:
	ih = m.G1
	if ih == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	is = m.G1
	if is == 1 {
		g = aA
		h = f
		i = Y
		j = B
		k = t
		l = q
		n = e
		o = c
		p = 5
		goto a
	}
	Z = dF
	goto ai
cl:
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 16
	hZ = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	h1 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	bH = h0
	aC = h1
	dz = h3
	dA = h2
	goto cm
cu:
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = 0
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 4
	io = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bH
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bJ
	ip = m.G2
	iq = m.G2
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	*(*int32)(unsafe.Add(a, uint32(ip))) = ir + 16
	dF = 0
	goto o
cn:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 4
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	dB = ia
	goto co
cp:
	ic = m.G0
	bI = ic - 16
	m.G0 = bI
	bJ = bI + 12
	aD = bI
	goto cq
cr:
	m.StepsLeft = b - 1
	ie = Fn6050(m, bH, aC, bJ)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		goto cu
	}
	dD = ie
	goto cs
ct:
	ii = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	m.G0 = aD + 16
	if dD != 0 {
		goto cv
	}
	dE = 2
cw:
	dF = dE
	goto o
cv:
	dE = ii
	goto cw
aj:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = Z
	dG = 0
	iu = base.B2i32(Z == 2)
	if Z == 2 {
		aZ = iu
		r = f
		L = Y
		s = B
		v = dG
		goto b
	}
	aF = y + 8
	aa = dG
	goto ak
al:
	m.StepsLeft = b - 1
	iw = Fn10050(m, aF)
	a = m.M
	b = m.StepsLeft
	ix = m.G1
	if ix == 1 {
		g = aF
		h = f
		i = Y
		j = B
		k = aa
		l = q
		n = e
		o = c
		p = 6
		goto a
	}
	U = iw
	goto am
an:
	iz = *(*int32)(unsafe.Add(a, _consts[49]))
	dH = base.B2i32(iz != U)
	if dH == 0 {
		goto cx
	}
	aG = *(*int32)(unsafe.Add(a, _consts[50]))
	iA = base.B2i32(aG == U)
	if aG == U {
		aZ = iA
		r = f
		L = aG
		s = B
		v = aa
		goto b
	}
	iB = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(y))) = iB
	iC = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = iC
	bK = aG
	goto ao
cx:
	aZ = U
	r = f
	L = dH
	s = B
	v = 6
	goto b
ap:
	m.StepsLeft = b - 1
	Fn5099(m, aH, 25385541, y)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		g = aH
		h = f
		i = bK
		j = B
		k = aa
		l = q
		n = e
		o = c
		p = 7
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	dJ = base.B2i32(ab < 0)
	if ab < 0 {
		aj = ab
		a9 = dJ
		ba = bL
		bb = bM
		bc = bN
		bd = q
		be = e
		bf = c
		goto c
	}
	dK = dJ
	goto au
aw:
	aK = dL
	goto ax
ay:
	aL = 0
	iJ = m.G1
	if iJ == 2 {
		goto cy
	}
	dM = aL
	bR = aL
	bS = aL
cz:
	iR = m.G1
	if iR != 0 {
		goto cA
	}
	aM = 0
cB:
	iS = m.G1
	if iS == 2 {
		goto cC
	}
	bT = aL
cD:
	iZ = m.G1
	dN = 0
	if base.B2i32(iZ == dN)|base.B2i32(bT == dN) != 0 {
		goto cE
	}
	bU = bR
cF:
	i2 = m.G1
	if i2 == 0 {
		goto cG
	}
	bV = bU
	bW = bS
cH:
	i3 = m.G1
	if i3 == 0 {
		goto cI
	}
	aN = aM
cJ:
	i8 = m.G1
	if base.B2i32(i8 == 0)|base.B2i32(bT == 1) != 0 {
		goto cK
	}
	dQ = aN
cL:
	dR = dQ
cM:
	jb = m.G1
	if jb == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jl = m.G1
	if jl == 1 {
		g = bO
		h = aI
		i = aJ
		j = bP
		k = aK
		l = q
		n = e
		o = c
		p = 8
		goto a
	}
	aO = dW
	goto az
cy:
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM - 12
	iN = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(iN)))
	iO = *(*int32)(unsafe.Add(a, uint32(bQ)))
	iP = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	iQ = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	dM = iO
	bR = iQ
	bS = iP
	goto cz
q:
	jc = m.G2
	jd = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = dV
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 4
	jh = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = dS
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = dT
	*(*int32)(unsafe.Add(a, uint32(bX)+8)) = dU
	ji = m.G2
	jj = m.G2
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(ji))) = jk + 12
	dW = 0
	goto p
cA:
	aM = dM
	goto cB
cC:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	bT = iY
	goto cD
cE:
	m.StepsLeft = b - 1
	i0 = Fn8427(m)
	a = m.M
	b = m.StepsLeft
	i1 = m.G1
	if i1 == 1 {
		dS = aM
		dT = bR
		dU = bS
		dV = 0
		goto q
	}
	bU = i0
	goto cF
cG:
	dO = *(*int32)(unsafe.Add(a, _consts[46]))
	bV = base.B2i32(bU == dO)
	bW = dO
	goto cH
cI:
	if bV == 0 {
		goto cO
	}
cP:
	i6 = *(*int32)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	i7 = Fn12703(m, i6)
	a = m.M
	b = m.StepsLeft
	aN = i7
	goto cJ
cO:
	i4 = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4+8)))
	if 0 <= i5 {
		dR = aM
		goto cM
	}
	goto cP
cK:
	m.StepsLeft = b - 1
	i9 = Fn12585(m, aN)
	a = m.M
	b = m.StepsLeft
	dP = 1
	ja = m.G1
	if ja == dP {
		dS = aN
		dT = bV
		dU = bW
		dV = dP
		goto q
	}
	dQ = i9
	goto cL
cN:
	dW = dR
	goto p
aA:
	dX = 6
	goto aB
aC:
	bY = bP
	goto aD
aE:
	aP = 0
	jo = m.G1
	if jo == 2 {
		goto cQ
	}
	u = 1
	dY = aP
	bZ = aP
	ac = aP
cR:
	jx = m.G1
	if jx == 2 {
		goto cS
	}
	aR = aP
cT:
	jE = m.G1
	if jE != 0 {
		goto cU
	}
	aS = base.B2i32(u < 0)
cV:
	jF = m.G1
	if jF == 0 {
		goto cW
	}
	aT = aS
	aU = bZ
cX:
	jH = m.G1
	d0 = 0
	if base.B2i32(jH == d0)|base.B2i32(aR == d0) != 0 {
		goto cY
	}
	C = aT
cZ:
	jK = m.G1
	if jK == 0 {
		goto c0
	}
	aV = aU
c1:
	jL = m.G1
	if jL == 0 {
		goto c2
	}
	aW = aV
	aX = ac
c3:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(aR == 1) != 0 {
		goto c4
	}
	d3 = u
c5:
	jQ = m.G1
	if jQ == 0 {
		goto c6
	}
	d5 = d3
c7:
	d6 = d5
	d7 = aW
	d8 = aX
c8:
	jS = m.G1
	if jS == 0 {
		goto c9
	}
	d9 = d6
	ea = C
	eb = d7
	ec = d8
da:
	jT = m.G1
	if jT == 0 {
		goto db
	}
	b0 = d9
dc:
	jV = m.G1
	if base.B2i32(jV == 0)|base.B2i32(aR == 2) != 0 {
		goto dd
	}
de:
	jX = m.G1
	if jX == 0 {
		goto df
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	j7 = m.G1
	if j7 == 1 {
		g = aO
		h = aI
		i = aJ
		j = bY
		k = aK
		l = q
		n = e
		o = c
		p = 9
		goto a
	}
	ee = ed
	goto aF
cQ:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 16
	js = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = *(*int32)(unsafe.Add(a, uint32(aQ)))
	ju = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	jw = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	u = jt
	dY = jw
	bZ = ju
	ac = jv
	goto cR
e:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = b5
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = b1
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = b4
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 16
	ed = 0
	goto r
cS:
	jy = m.G2
	jz = m.G2
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = jA - 4
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	aR = jD
	goto cT
cU:
	aS = dY
	goto cV
cW:
	if aS != 0 {
		d9 = u
		ea = aS
		eb = bZ
		ec = ac
		goto da
	}
	jG = *(*int32)(unsafe.Add(a, _consts[51]))
	if 4 < uint32(u) {
		goto s
	}
	if uint32(u) <= 2 {
		goto s
	}
	dZ = u<<3 + 20
dg:
	aT = jG
	aU = dZ
	goto cX
s:
	dZ = 40
	goto dg
cY:
	m.StepsLeft = b - 1
	jI = Fn5665(m, aT, 8, aU)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		b1 = u
		b2 = aT
		b3 = aU
		b4 = ac
		b5 = 0
		goto e
	}
	C = jI
	goto cZ
c0:
	*(*int64)(unsafe.Add(a, uint32(C+12))) = 2
	aV = base.B2i32(uint32(u) < 5)
	goto c1
c2:
	if aV != 0 {
		d6 = u
		d7 = aV
		d8 = ac
		goto c8
	}
	jM = *(*int32)(unsafe.Add(a, uint32(C)))
	if jM&16777216 != 0 {
		goto dh
	}
	d1 = 27761744
di:
	aW = C + 16
	aX = d1
	goto c3
dh:
	d1 = 27761632
	goto di
c4:
	m.StepsLeft = b - 1
	jO = Fn9448(m, aW, aX, u)
	a = m.M
	b = m.StepsLeft
	d2 = 1
	jP = m.G1
	if jP == d2 {
		b1 = u
		b2 = C
		b3 = aW
		b4 = aX
		b5 = d2
		goto e
	}
	d3 = jO
	goto c5
c6:
	jR = *(*int32)(unsafe.Add(a, uint32(C)))
	d4 = jR | 32768
	*(*int32)(unsafe.Add(a, uint32(C))) = d4
	d5 = d4
	goto c7
c9:
	ed = C
	goto r
db:
	jU = *(*int32)(unsafe.Add(a, _consts[0]))
	b0 = jU
	goto dc
dd:
	m.StepsLeft = b - 1
	Fn5099(m, b0, 25357537, 0)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		b1 = b0
		b2 = ea
		b3 = eb
		b4 = ec
		b5 = 2
		goto e
	}
	goto de
df:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	j9 = *(*int32)(unsafe.Add(a, _consts[45]))
	a0 = j9
	goto aH
aI:
	m.StepsLeft = b - 1
	kb = Fn6067(m, r, a0, s)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		g = a0
		h = r
		i = L
		j = s
		k = v
		l = q
		n = e
		o = c
		p = 10
		goto a
	}
	a1 = kb
	goto aJ
aK:
	b6 = 0
	ke = m.G1
	if ke == 2 {
		goto dj
	}
	a2 = 25404899
	b8 = b6
	ef = b6
dk:
	km = m.G1
	if km == 2 {
		goto dl
	}
	eg = b6
dm:
	kt = m.G1
	if kt == 0 {
		goto dn
	}
	b9 = ef
do:
	kv = m.G1
	eh = 0
	if base.B2i32(kv == eh)|base.B2i32(eg == eh) != 0 {
		goto dp
	}
	ej = a2
dq:
	ky = m.G1
	if ky == 0 {
		goto dr
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	kI = m.G1
	if kI == 1 {
		g = a1
		h = r
		i = L
		j = s
		k = v
		l = q
		n = e
		o = c
		p = 11
		goto a
	}
	D = ek
	goto aL
dj:
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh - 12
	ki = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(ki)))
	kj = *(*int32)(unsafe.Add(a, uint32(b7)))
	kk = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	kl = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	a2 = kj
	b8 = kk
	ef = kl
	goto dk
ds:
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = ei
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 4
	kE = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = a2
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(ca)+8)) = b9
	kF = m.G2
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	*(*int32)(unsafe.Add(a, uint32(kF))) = kH + 12
	ek = 0
	goto t
dl:
	kn = m.G2
	ko = m.G2
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	*(*int32)(unsafe.Add(a, uint32(kn))) = kp - 4
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)))
	eg = ks
	goto dm
dn:
	ku = *(*int32)(unsafe.Add(a, _consts[15]))
	b9 = ku
	goto do
dp:
	ei = 0
	m.StepsLeft = b - 1
	kw = Fn9585(m, b9, a2, b8, ei)
	a = m.M
	b = m.StepsLeft
	kx = m.G1
	if kx == 1 {
		goto ds
	}
	ej = kw
	goto dq
dr:
	ek = ej
	goto t
aM:
	m.StepsLeft = b - 1
	kK = Fn5150(m, Q)
	a = m.M
	b = m.StepsLeft
	kL = m.G1
	if kL == 1 {
		g = a1
		h = r
		i = L
		j = s
		k = v
		l = D
		n = e
		o = c
		p = 12
		goto a
	}
	N = kK
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = r
	kN = *(*int32)(unsafe.Add(a, _consts[52]))
	ad = kN
	ae = base.B2i32(r != 2)
	goto aP
aQ:
	el = kO
	goto aR
aS:
	kP = m.G1
	if base.B2i32(kP == 0)|base.B2i32(d == 13) != 0 {
		goto dt
	}
	cf = ad
du:
	lk = m.G1
	if lk == 0 {
		w = cf
		ev = ae
		goto aY
	}
	a6 = cf
	goto aT
dt:
	cb = 0
	kQ = m.G1
	if kQ == 2 {
		goto dv
	}
	a4 = Q
	cc = ad
	cd = cb
	ce = cb
dw:
	kZ = m.G1
	k0 = m.G1
	if k0 == 2 {
		goto dx
	}
	em = cb
dy:
	if base.B2i32(kZ == 0)|base.B2i32(em == 0) != 0 {
		goto dz
	}
	eo = a4
dA:
	k9 = m.G1
	if k9 == 0 {
		goto dB
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	lj = m.G1
	if lj == 1 {
		g = ad
		h = r
		i = ae
		j = s
		k = v
		l = D
		n = N
		o = c
		p = 13
		goto a
	}
	cf = ep
	goto du
dv:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 16
	kU = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(kU)))
	kV = *(*int32)(unsafe.Add(a, uint32(a3)))
	kW = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	kY = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = kV
	cc = kW
	cd = kX
	ce = kY
	goto dw
dC:
	la = m.G2
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	*(*int32)(unsafe.Add(a, uint32(lb))) = en
	lc = m.G2
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(lc))) = le + 4
	lf = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(lf)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a4
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = cd
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ce
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 16
	ep = 0
	goto u
dx:
	k1 = m.G2
	k2 = m.G2
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k3 - 4
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	em = k6
	goto dy
dz:
	en = 0
	m.StepsLeft = b - 1
	k7 = Fn10930(m, a4, cc, cd, ce, 10, en)
	a = m.M
	b = m.StepsLeft
	k8 = m.G1
	if k8 == 1 {
		goto dC
	}
	eo = k7
	goto dA
dB:
	ep = eo
	goto u
aU:
	a7 = ae
	goto aV
aW:
	eq = 1
	ln = m.G1
	if ln == 2 {
		goto dD
	}
	a8 = Q
	cg = a6
	ch = eq
	ci = a7
	cj = eq
dE:
	lx = m.G1
	ly = m.G1
	if ly == 2 {
		goto dF
	}
	er = 0
dG:
	if base.B2i32(lx == 0)|base.B2i32(er == 0) != 0 {
		goto dH
	}
	es = a8
dI:
	lH = m.G1
	if lH == 0 {
		goto dJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lR = m.G1
	if lR == 1 {
		g = a6
		h = r
		i = a7
		j = s
		k = v
		l = D
		n = N
		o = c
		p = 14
		goto a
	}
	eu = et
	goto aX
dD:
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq - 20
	lr = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(lr)))
	ls = *(*int32)(unsafe.Add(a, uint32(af)))
	lt = *(*int32)(unsafe.Add(a, uint32(af)+4))
	lu = *(*int32)(unsafe.Add(a, uint32(af)+8))
	lv = *(*int32)(unsafe.Add(a, uint32(af)+12))
	lw = *(*int32)(unsafe.Add(a, uint32(af)+16))
	a8 = ls
	cg = lt
	ch = lu
	ci = lv
	cj = lw
	goto dE
dK:
	lI = m.G2
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = 0
	lK = m.G2
	lL = m.G2
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	*(*int32)(unsafe.Add(a, uint32(lK))) = lM + 4
	lN = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(lN)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a8
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ci
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = cj
	lO = m.G2
	lP = m.G2
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	*(*int32)(unsafe.Add(a, uint32(lO))) = lQ + 20
	et = 0
	goto v
dF:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 4
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	er = lE
	goto dG
dH:
	m.StepsLeft = b - 1
	lF = Fn10930(m, a8, cg, ch, ci, 10, cj)
	a = m.M
	b = m.StepsLeft
	lG = m.G1
	if lG == 1 {
		goto dK
	}
	es = lF
	goto dI
dJ:
	et = es
	goto v
aZ:
	ck = 2
	ah = base.B2i32(w == 10)
	goto a0
a1:
	if ah != 0 {
		ai = ck
		goto g
	}
	lU = base.B2i32(w == 0)
	if w == 0 {
		cl = lU
		goto f
	}
	ew = w & 3
	if ew != 0 {
		cl = ew
		goto f
	}
	ex = *(*int32)(unsafe.Add(a, uint32(w)))
	lV = base.B2i32(ex&31 != 5)
	if ex&31 != 5 {
		cl = lV
		goto f
	}
	ai = w
	goto g
f:
	cm = cl
	goto a2
a3:
	ey = 0
	lX = m.G1
	if lX == 2 {
		goto dL
	}
	H = w
dM:
	l7 = m.G1
	if l7 == 2 {
		goto dN
	}
	ez = ey
dO:
	me = m.G1
	if me != 0 {
		goto dP
	}
	eA = base.B2i32(H == 0)
dQ:
	mf = m.G1
	if mf == 0 {
		goto dR
	}
dS:
	mh = m.G1
	eB = 0
	if base.B2i32(mh == eB)|base.B2i32(ez == eB) != 0 {
		goto dT
	}
	eC = H
dU:
	eD = eC
dV:
	mk = m.G1
	if mk == 0 {
		goto dW
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	mv = m.G1
	if mv == 1 {
		g = w
		h = r
		i = cm
		j = s
		k = v
		l = D
		n = N
		o = ah
		p = 15
		goto a
	}
	eG = eF
	goto a4
dL:
	lY = m.G2
	lZ = m.G2
	l3 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = l3 - 4
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	H = l6
	goto dM
dX:
	ml = m.G2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	*(*int32)(unsafe.Add(a, uint32(mm))) = 0
	mn = m.G2
	mo = m.G2
	mp = *(*int32)(unsafe.Add(a, uint32(mo)))
	eE = 4
	*(*int32)(unsafe.Add(a, uint32(mn))) = mp + eE
	mq = m.G2
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(mr))) = H
	ms = m.G2
	mt = m.G2
	mu = *(*int32)(unsafe.Add(a, uint32(mt)))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mu + eE
	eF = 0
	goto w
dN:
	l8 = m.G2
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(l8))) = ma - 4
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	ez = md
	goto dO
dP:
	eA = ey
	goto dQ
dR:
	if eA != 0 {
		goto x
	}
	if H&3 != 0 {
		goto x
	}
	mg = *(*int32)(unsafe.Add(a, uint32(H)))
	if mg&31 == 5 {
		eD = H
		goto dV
	}
x:
	goto dS
dT:
	m.StepsLeft = b - 1
	mi = Fn7702(m, H, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	mj = m.G1
	if mj == 1 {
		goto dX
	}
	eC = mi
	goto dU
dW:
	eF = eD
	goto w
a5:
	mx = m.G1
	if mx == 2 {
		goto dY
	}
	cn = Q
	co = ai
	cp = N
	cq = D
	cr = r
	cs = s
	ct = v
dZ:
	mJ = m.G1
	mK = m.G1
	if mK == 2 {
		goto d0
	}
	eH = 0
d1:
	if base.B2i32(mJ == 0)|base.B2i32(eH == 0) != 0 {
		goto d2
	}
y:
	m1 = m.G1
	if m1 == 1 {
		g = w
		h = r
		i = ai
		j = s
		k = v
		l = D
		n = N
		o = ah
		p = 16
		goto a
	}
	goto a6
dY:
	my = m.G2
	mz = m.G2
	mA = *(*int32)(unsafe.Add(a, uint32(mz)))
	*(*int32)(unsafe.Add(a, uint32(my))) = mA - 28
	mB = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(mB)))
	mC = *(*int32)(unsafe.Add(a, uint32(O)))
	mD = *(*int32)(unsafe.Add(a, uint32(O)+4))
	mE = *(*int32)(unsafe.Add(a, uint32(O)+8))
	mF = *(*int32)(unsafe.Add(a, uint32(O)+12))
	mG = *(*int32)(unsafe.Add(a, uint32(O)+16))
	mH = *(*int32)(unsafe.Add(a, uint32(O)+20))
	mI = *(*int32)(unsafe.Add(a, uint32(O)+24))
	cn = mC
	co = mD
	cp = mE
	cq = mF
	cr = mG
	cs = mH
	ct = mI
	goto dZ
d3:
	mS = m.G2
	mT = *(*int32)(unsafe.Add(a, uint32(mS)))
	*(*int32)(unsafe.Add(a, uint32(mT))) = eI
	mU = m.G2
	mV = m.G2
	mW = *(*int32)(unsafe.Add(a, uint32(mV)))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mW + 4
	mX = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(mX)))
	*(*int32)(unsafe.Add(a, uint32(P))) = cn
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = cr
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = cs
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = ct
	mY = m.G2
	mZ = m.G2
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)))
	*(*int32)(unsafe.Add(a, uint32(mY))) = m0 + 28
	goto y
d0:
	mL = m.G2
	mM = m.G2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	*(*int32)(unsafe.Add(a, uint32(mL))) = mN - 4
	mO = m.G2
	mP = *(*int32)(unsafe.Add(a, uint32(mO)))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)))
	eH = mQ
	goto d1
d2:
	eI = 0
	m.StepsLeft = b - 1
	Fn5264(m, cn, co, cp, cq, cr, cs, ct, eI)
	a = m.M
	b = m.StepsLeft
	mR = m.G1
	if mR == 1 {
		goto d3
	}
	goto y
a7:
	m.G0 = y + 16
	m.StepsLeft = b
	return D
a8:
	cu = 0
	m4 = m.G1
	if m4 == 2 {
		goto d4
	}
	bg = aj
	cw = cu
	cx = cu
d5:
	nc = m.G1
	if nc == 2 {
		goto d6
	}
	cy = cu
d7:
	nj = m.G1
	eJ = 0
	if base.B2i32(nj == eJ)|base.B2i32(cy == eJ) != 0 {
		goto d8
	}
	cz = bg
d9:
	nm = m.G1
	if base.B2i32(nm == 0)|base.B2i32(cy == 1) != 0 {
		goto ea
	}
eb:
	no = m.G1
	if no == 0 {
		goto ec
	}
ed:
	ny = m.G1
	if ny == 1 {
		g = aj
		h = a9
		i = ba
		j = bb
		k = bc
		l = bd
		n = be
		o = bf
		p = 17
		goto a
	}
	goto a9
d4:
	m5 = m.G2
	m6 = m.G2
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)))
	*(*int32)(unsafe.Add(a, uint32(m5))) = m7 - 12
	m8 = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(m8)))
	m9 = *(*int32)(unsafe.Add(a, uint32(cv)))
	na = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	bg = m9
	cw = na
	cx = nb
	goto d5
z:
	np = m.G2
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	*(*int32)(unsafe.Add(a, uint32(nq))) = eM
	nr = m.G2
	ns = m.G2
	nt = *(*int32)(unsafe.Add(a, uint32(ns)))
	*(*int32)(unsafe.Add(a, uint32(nr))) = nt + 4
	nu = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(nu)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = eL
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = cw
	*(*int32)(unsafe.Add(a, uint32(cA)+8)) = cx
	nv = m.G2
	nw = m.G2
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx + 12
	goto ed
d6:
	nd = m.G2
	ne = m.G2
	nf = *(*int32)(unsafe.Add(a, uint32(ne)))
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf - 4
	ng = m.G2
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = *(*int32)(unsafe.Add(a, uint32(nh)))
	cy = ni
	goto d7
d8:
	m.StepsLeft = b - 1
	nk = Fn10881(m, bg, cw, cx)
	a = m.M
	b = m.StepsLeft
	nl = m.G1
	if nl == 1 {
		eL = bg
		eM = 0
		goto z
	}
	cz = nk
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn5273(m, cz)
	a = m.M
	b = m.StepsLeft
	eK = 1
	nn = m.G1
	if nn == eK {
		eL = cz
		eM = eK
		goto z
	}
	goto eb
ec:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, dt, du, dv, dw, dx, u, dy, dz, dA, dB, dC, dD, dE, bN, d int32
	var C, v, aV, bO, q, dF, dG, dH, dI, dJ, dK, dL, e, dM, dN, aW int32
	var I, n, dO, bP, bQ, bR, dP, dQ, aX, dR, bS, dS, dT, bT, l, dU int32
	var aY, dV, dW, dX, dY, dZ, aZ, d0, d1, d2, r, bU, bV, d3, d4, d5 int32
	var d6, d7, d8, d9, J, ea, eb, bW, ah, D, ec, ed, ee, K, ef, bX int32
	var eg, bY, eh, ei, a0, ej, L, ek, bZ, el, b0, em, a1, en, ai, eo int32
	var ep, eq, b1, er, es, b2, aj, b3, et, eu, ev, b4, ew, ak, al, am int32
	var ex, ey, ez, eA, eB, eC, a2, eD, eE, eF, b5, b6, eG, an, eH, b7 int32
	var eI, ao, eJ, b8, eK, eL, eM, eN, eO, b9, eP, eQ, w, ca, eR, eS int32
	var eT, eU, eV, eW, eX, cb, eY, eZ, a3, e0, e1, a4, e2, cc, cd, e3 int32
	var e4, ce, cf, e5, e6, e7, e8, e9, fa, fb, cg, fc, fd, fe, ch, ff int32
	var c, fg, a5, a6, E, fh, ci, fi, fj, fk, fl, fm, cj, fn, fo, x int32
	var ck, fp, fq, fr, fs, ft, fu, fv, cl, fw, fx, a7, fy, fz, a8, fA int32
	var cm, cn, fB, fC, co, cp, fD, fE, fF, fG, fH, fI, fJ, cq, fK, fL int32
	var fM, cr, fN, a9, fO, F, fP, ap, N, aq, fQ, cs, fR, fS, fT, fU int32
	var ct, ar, fV, cu, cv, y, ba, z, fW, as, bb, bc, fX, fY, fZ, cw int32
	var f0, cx, f1, s, f2, f3, f4, bd, cy, f5, f6, cz, f7, G, o, p int32
	var at, f8, cA, f9, ga, gb, be, gc, bf, gd, au, ge, gf, gg, gh, gi int32
	var av, gj, gk, gl, gm, O, cB, cC, aw, gn, gp, gq, gr, gs, gt, gu int32
	var ax, gv, gw, cD, ay, P, gx, Q, gy, cE, cF, gz, gA, bg, gB, az int32
	var cG, gC, gD, aA, aB, gE, gF, cH, gG, cI, R, cJ, cK, gH, bh, gI int32
	var gJ, bi, gK, gL, gM, cL, cM, gN, bj, bk, bl, bm, gO, gP, gQ, gR int32
	var gS, gT, aC, gU, gV, gW, cN, gX, cO, S, gY, gZ, g0, g1, bn, t int32
	var g2, bo, g3, g4, g5, g6, g7, g8, g9, cP, ha, hb, hc, hd, he, hf int32
	var hg, cQ, hh, cR, cS, T, cT, hi, hj, cU, hk, hl, cV, bp, hm, hn int32
	var ho, hp, hq, hr, cW, hs, ht, hu, hv, hw, cX, hx, bq, hy, aD, hz int32
	var hA, A, hB, cY, hC, hD, hE, aE, hF, aF, hG, aG, hH, hI, hJ, hK int32
	var hL, aH, hM, hN, hO, hP, U, cZ, c0, aI, hQ, hR, hS, hT, hU, hV int32
	var hW, aJ, hX, hY, c1, aK, V, hZ, W, h0, c2, c3, h1, h2, br, h3 int32
	var aL, c4, h4, h5, aM, aN, h6, h7, c5, h8, c6, X, c7, c8, h9, bs int32
	var ia, ib, bt, ic, id, ie, c9, da, ig, bu, bv, bw, bx, ih, ii, ij int32
	var ik, il, im, aO, in, io, ip, db, iq, aP, ir, dc, dd, is, it, de int32
	var by, H, iu, df, dg, dh, bz, bA, iv, aQ, iw, ix, iy, iz, Y, Z int32
	var aa, ab, iA, iB, iC, bB, bC, bD, bE, iD, iE, iF, ac, aR, ad, ae int32
	var iG, iH, di, af, aS, iI, dj, bF, iJ, dk, dl, aT, iK, iL, iM, dm int32
	var dn, do, bG, iN, iO, iP, iQ, iR, iS, iT, bH, iU, iV, iW, aU, bI int32
	var bJ, iX, iY, iZ, i0, i1, i2, i3, bK, i4, dp, i5, i6, bL, i7, dq int32
	var i8, i9, dr, ds, ja, jb, jc, jd, je, jf, bM, jg, jh, ji, jj, jk int32
	var f, g, h, i, j, k, jl, jm, jn, jo, jp, jq, B, jr, js, jt int32
	ag = 0
	dt = m.G1
	if dt == 2 {
		goto u
	}
	bN = l0
	d = l1
	C = l2
	v = l3
	aV = ag
	bO = ag
	q = ag
v:
	dF = m.G1
	if dF == 2 {
		goto w
	}
	e = ag
x:
	dM = m.G1
	if dM == 0 {
		goto y
	}
	I = bN
	n = bO
z:
	dO = m.G1
	if dO|I == 0 {
		goto A
	}
	dR = m.G1
	bS = 0
	if base.B2i32(dR == bS)|base.B2i32(e == bS) != 0 {
		goto B
	}
	bT = aV
C:
	l = bT
D:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
	an = C
F:
	eH = m.G1
	if eH == 0 {
		goto G
	}
	ao = I
H:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	c = v
J:
	fg = m.G1
	if fg == 0 {
		goto K
	}
	a6 = ao
	E = an
L:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
	a9 = a6
N:
	fO = m.G1
	if fO == 0 {
		goto O
	}
	F = a9
P:
	fP = m.G1
	if fP == 0 {
		goto Q
	}
	N = F
	aq = E
R:
	fQ = m.G1
	if N != 0 {
		goto S
	}
	cs = 1
T:
	if cs != 0 {
		goto U
	}
	ar = aq
V:
	fV = m.G1
	if fV == 0 {
		goto W
	}
	y = N
	ba = ar
	z = q
X:
	fW = m.G1
	if fW == 0 {
		goto Y
	}
	bc = ba
Z:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
ab:
	fZ = m.G1
	if fZ == 0 {
		goto ac
	}
	cw = bc
ad:
	f0 = m.G1
	if f0 == 0 {
		goto ae
	}
	G = y
	o = cw
	p = l
	at = z
af:
	f8 = m.G1
	if G != 0 {
		goto ag
	}
	cA = 1
ah:
	if cA != 0 {
		goto ai
	}
	bf = at
aj:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(e == 7) != 0 {
		goto ak
	}
	cO = bf
al:
	S = cO
am:
	gY = m.G1
	if gY == 0 {
		goto an
	}
ao:
	gZ = m.G1
	if gZ == 0 {
		goto ap
	}
	bn = G
	t = S
aq:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(e == 8) != 0 {
		goto ar
	}
	bq = bn
as:
	hy = m.G1
	if hy != 0 {
		goto at
	}
	aD = base.B2i32(bq == 0)
au:
	hz = m.G1
	if hz == 0 {
		goto av
	}
	A = aD
aw:
	hB = m.G1
	if A != 0 {
		goto ax
	}
	cY = 1
ay:
	if cY != 0 {
		goto az
	}
	aF = p
aA:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(e == 10) != 0 {
		goto aB
	}
	aP = aF
aC:
	ir = m.G1
	if ir == 0 {
		goto aD
	}
	dc = A
	dd = aP
aE:
	is = m.G1
	if is == 0 {
		goto aF
	}
	de = dd
aG:
	by = dc
	H = de
i:
	iu = m.G1
	if iu == 0 {
		goto aH
	}
	dg = by
aI:
	dh = dg
	bz = H
	bA = t
aJ:
	iv = m.G1
	if iv == 0 {
		goto aK
	}
	aQ = dh
aL:
	iw = m.G1
	if iw == 0 {
		goto aM
	}
aN:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(e == 11) != 0 {
		goto aO
	}
d:
	iz = m.G1
	if iz == 0 {
		goto aP
	}
	Y = aQ
	Z = o
	aa = bz
	ab = bA
e:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(e == 12) != 0 {
		goto aQ
	}
aR:
	iC = m.G1
	if iC == 0 {
		goto aS
	}
	bB = Y
	bC = Z
	bD = aa
	bE = ab
aT:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(e == 13) != 0 {
		goto aU
	}
aV:
	iF = m.G1
	if iF == 0 {
		goto aW
	}
	ac = bB
	aR = bC
	ad = bD
	ae = bE
f:
	iG = m.G1
	if iG == 0 {
		goto aX
	}
	aT = aR
aY:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(e == 14) != 0 {
		goto aZ
	}
a0:
	iM = m.G1
	if iM == 0 {
		goto a1
	}
	dm = ac
	dn = aT
	do = ad
	bG = ae
a2:
	iN = m.G1
	if iN == 0 {
		goto a3
	}
a4:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(e == 15) != 0 {
		goto a5
	}
a6:
	jk = m.G1
	if jk == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 28
	dx = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(u)))
	dz = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dB = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dD = *(*int32)(unsafe.Add(a, uint32(u)+24))
	dE = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bN = dy
	d = dE
	C = dz
	v = dA
	aV = dB
	bO = dC
	q = dD
	goto v
a:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = k
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = j
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 28
	m.StepsLeft = b
	return 0
w:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	e = dL
	goto x
y:
	dN = m.G0
	aW = dN - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = C
	I = base.B2i32(v != 2)
	n = aW
	goto z
A:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, _consts[53]))
	if bQ < bP {
		aX = bP
		goto j
	}
	bR = bQ & 16777215
	dP = *(*int32)(unsafe.Add(a, _consts[54]))
	if dP <= bR {
		aX = 0
		goto j
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(bR<<4)+uint32(_consts[55])))
	aX = dQ
j:
	l = aX
	goto D
B:
	m.StepsLeft = b - 1
	dS = Fn4627(m, v)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		f = I
		g = C
		h = v
		i = aV
		j = q
		k = 0
		goto a
	}
	bT = dS
	goto C
E:
	aY = 0
	dV = m.G1
	if dV == 2 {
		goto a8
	}
	r = C
	bU = aY
	bV = aY
a9:
	d3 = m.G1
	if d3 == 2 {
		goto ba
	}
	J = aY
bb:
	ea = m.G1
	if ea == 0 {
		goto bc
	}
	ah = bU
	D = bV
bd:
	ec = m.G1
	if ec == 0 {
		goto be
	}
	K = ah
bf:
	ef = m.G1
	if K != 0 {
		goto bg
	}
	bX = 1
bh:
	if bX != 0 {
		goto bi
	}
	L = K
bj:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(J == 1) != 0 {
		goto bk
	}
	a1 = r
bl:
	en = m.G1
	if en == 0 {
		goto bm
	}
	ai = a1
bn:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(J == 2) != 0 {
		goto bo
	}
	b1 = ai
bp:
	er = m.G1
	if er == 0 {
		goto bq
	}
	b2 = b1
br:
	aj = b2
	b3 = L
bs:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(J == 3) != 0 {
		goto bt
	}
	b4 = aj
bu:
	ew = m.G1
	if ew == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	b6 = 1
	eG = m.G1
	if eG == b6 {
		f = I
		g = C
		h = v
		i = l
		j = q
		k = b6
		goto a
	}
	an = b5
	goto F
a8:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 12
	dZ = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	r = d0
	bU = d2
	bV = d1
	goto a9
b:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = am
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ak
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = D
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 12
	b5 = 0
	goto k
ba:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	J = d9
	goto bb
bc:
	eb = m.G0
	bW = eb - 16
	m.G0 = bW
	ah = base.B2i32(r == 0)
	D = bW
	goto bd
be:
	if ah != 0 {
		goto l
	}
	if r&3 != 0 {
		goto l
	}
	ed = *(*int32)(unsafe.Add(a, uint32(r)))
	if ed&31 == 5 {
		aj = r
		b3 = ah
		goto bs
	}
l:
	ee = *(*int32)(unsafe.Add(a, _consts[56]))
	K = ee
	goto bf
bg:
	bX = ef
	goto bh
bi:
	eg = m.G1
	bY = 0
	if base.B2i32(eg == bY)|base.B2i32(J == bY) != 0 {
		goto bw
	}
	a0 = K
bx:
	ej = m.G1
	if ej == 0 {
		goto by
	}
bz:
	L = a0
	goto bj
bw:
	m.StepsLeft = b - 1
	eh = Fn10027(m, 25246887, 7)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		ak = r
		al = K
		am = 0
		goto b
	}
	a0 = eh
	goto bx
by:
	*(*int32)(unsafe.Add(a, _consts[56])) = a0
	goto bz
bk:
	bZ = 0
	m.StepsLeft = b - 1
	el = Fn11096(m, r, L, bZ, bZ, r)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	em = m.G1
	if em == b0 {
		ak = r
		al = L
		am = b0
		goto b
	}
	a1 = el
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = a1
	ai = D + 12
	goto bn
bo:
	m.StepsLeft = b - 1
	ep = Fn9649(m, ai)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		ak = ai
		al = L
		am = 2
		goto b
	}
	b1 = ep
	goto bp
bq:
	es = *(*int32)(unsafe.Add(a, uint32(D)+12))
	b2 = es
	goto br
bt:
	m.StepsLeft = b - 1
	eu = Fn5460(m, aj)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		ak = aj
		al = b3
		am = 3
		goto b
	}
	b4 = eu
	goto bu
bv:
	m.G0 = D + 16
	b5 = b4
	goto k
G:
	b7 = n + 12
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(b7))) = an
	eI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ao = eI
	goto H
I:
	b8 = 0
	eK = m.G1
	if eK == 2 {
		goto bA
	}
	w = ao
	ca = b8
bB:
	eR = m.G1
	if eR == 2 {
		goto bC
	}
	cb = b8
bD:
	eY = m.G1
	if eY == 0 {
		goto bE
	}
	a3 = ca
bF:
	e0 = m.G1
	if e0 == 0 {
		goto bG
	}
	a4 = a3
bH:
	e2 = m.G1
	cc = 0
	if base.B2i32(e2 == cc)|base.B2i32(cb == cc) != 0 {
		goto bI
	}
	ce = w
bJ:
	cf = ce
bK:
	e5 = m.G1
	if e5 == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ff = m.G1
	if ff == 1 {
		f = ao
		g = an
		h = v
		i = l
		j = q
		k = 2
		goto a
	}
	c = ch
	goto J
bA:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 8
	eO = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(b9)))
	eQ = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	w = eP
	ca = eQ
	goto bB
bM:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = 0
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = w
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = a4
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 8
	ch = 0
	goto m
bC:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 4
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	cb = eX
	goto bD
bE:
	eZ = *(*int32)(unsafe.Add(a, uint32(w)))
	a3 = base.B2i32(eZ&18432 == 2048)
	goto bF
bG:
	if a3 != 0 {
		cf = w
		goto bK
	}
	m.StepsLeft = b - 1
	e1 = Fn7656(m, w)
	a = m.M
	b = m.StepsLeft
	a4 = e1
	goto bH
bI:
	cd = 1
	m.StepsLeft = b - 1
	e3 = Fn9561(m, a4, w, cd)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == cd {
		goto bM
	}
	ce = e3
	goto bJ
bL:
	ch = cf
	goto m
K:
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a5
	a6 = a5
	E = a5
	goto L
M:
	ci = 0
	fi = m.G1
	if fi == 2 {
		goto bN
	}
	x = E
	ck = ci
bO:
	fp = m.G1
	if fp == 2 {
		goto bP
	}
	cl = ci
bQ:
	fw = m.G1
	if fw == 0 {
		goto bR
	}
	a7 = ck
bS:
	fy = m.G1
	if fy == 0 {
		goto bT
	}
	a8 = a7
bU:
	fA = m.G1
	cm = 0
	if base.B2i32(fA == cm)|base.B2i32(cl == cm) != 0 {
		goto bV
	}
	co = x
bW:
	cp = co
bX:
	fD = m.G1
	if fD == 0 {
		goto bY
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fN = m.G1
	if fN == 1 {
		f = a6
		g = E
		h = c
		i = l
		j = q
		k = 3
		goto a
	}
	a9 = cr
	goto N
bN:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 8
	fm = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(cj)))
	fo = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	x = fn
	ck = fo
	goto bO
bZ:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = 0
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = x
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = a8
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 8
	cr = 0
	goto n
bP:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	cl = fv
	goto bQ
bR:
	fx = *(*int32)(unsafe.Add(a, uint32(x)))
	a7 = base.B2i32(fx&18432 == 2048)
	goto bS
bT:
	if a7 != 0 {
		cp = x
		goto bX
	}
	m.StepsLeft = b - 1
	fz = Fn7656(m, x)
	a = m.M
	b = m.StepsLeft
	a8 = fz
	goto bU
bV:
	cn = 1
	m.StepsLeft = b - 1
	fB = Fn9561(m, a8, x, cn)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == cn {
		goto bZ
	}
	co = fB
	goto bW
bY:
	cr = cp
	goto n
O:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a9
	F = base.B2i32(d == 0)
	goto P
Q:
	if F != 0 {
		Y = F
		Z = E
		aa = l
		ab = q
		goto e
	}
	if d&3 != 0 {
		Y = F
		Z = E
		aa = l
		ab = q
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap&2048 != 0 {
		Y = F
		Z = ap
		aa = l
		ab = q
		goto e
	}
	N = base.B2i32(ap&16415 != 16389)
	aq = ap
	goto R
S:
	cs = fQ
	goto T
U:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(e == 4) != 0 {
		goto b0
	}
b1:
	fT = m.G1
	if fT != 0 {
		goto b2
	}
	fU = *(*int32)(unsafe.Add(a, uint32(d)))
	ct = fU
b3:
	ar = ct
	goto V
b0:
	m.StepsLeft = b - 1
	Fn9598(m, d)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		f = N
		g = aq
		h = c
		i = l
		j = q
		k = 4
		goto a
	}
	goto b1
b2:
	ct = aq
	goto b3
W:
	if ar&31 != 12 {
		bB = N
		bC = ar
		bD = l
		bE = q
		goto aT
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d+16)))
	cv = cu & -2
	y = cv
	ba = cv
	z = cu
	goto X
Y:
	as = ba
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if as == 27760896 {
		cw = as
		goto ad
	}
	bb = *(*int32)(unsafe.Add(a, uint32(as+52)))
	if bb != 0 {
		as = bb
		goto b4
	}
	bc = bb
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5139(m, y, 27760896)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		f = y
		g = bc
		h = c
		i = l
		j = z
		k = 5
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	cx = d + 20
	if z&1 == 0 {
		goto b5
	}
	s = cx
b6:
	f2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if f2 != 0 {
		ac = y
		aR = s
		ad = l
		ae = z
		goto f
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if f3&-3 != 0 {
		ac = y
		aR = s
		ad = l
		ae = z
		goto f
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if f4 != 0 {
		ac = y
		aR = s
		ad = l
		ae = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s+12))) = l
	bd = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cy = bd + 16
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+1)))
	if f5&32 != 0 {
		goto b7
	}
	cz = cy
b8:
	f7 = *(*int32)(unsafe.Add(a, _consts[57]))
	G = base.B2i32(f7 == 0)
	o = s
	p = cz
	at = bd
	goto af
b5:
	f1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	s = f1
	goto b6
b7:
	f6 = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = f6
	goto b8
ag:
	cA = f8
	goto ah
ai:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(e == 6) != 0 {
		goto b9
	}
	be = at
ca:
	gc = m.G1
	if gc == 0 {
		S = be
		goto am
	}
	bf = be
	goto aj
b9:
	m.StepsLeft = b - 1
	ga = Fn10232(m, 2684, p, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		f = G
		g = o
		h = c
		i = p
		j = at
		k = 6
		goto a
	}
	be = ga
	goto ca
ak:
	au = 0
	ge = m.G1
	if ge == 2 {
		goto cb
	}
	O = p
	cB = au
	cC = au
	aw = au
cc:
	gn = m.G1
	if gn == 2 {
		goto cd
	}
	ax = au
ce:
	gv = m.G1
	if gv == 0 {
		goto cf
	}
	ay = cB
	P = cC
cg:
	gx = m.G1
	if gx == 0 {
		goto ch
	}
	Q = ay
ci:
	gy = m.G1
	cE = 0
	if base.B2i32(gy == cE)|base.B2i32(ax == cE) != 0 {
		goto cj
	}
	bg = O
ck:
	gB = m.G1
	if gB == 0 {
		R = bg
		cJ = Q
		cK = aw
		goto cl
	}
	az = bg
	cG = Q
cm:
	gC = m.G1
	if gC == 0 {
		goto cn
	}
	aA = cG
	aB = aw
co:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(ax == 1) != 0 {
		goto cp
	}
	cI = az
cq:
	R = cI
	cJ = aA
	cK = aB
cl:
	gH = m.G1
	if gH != 0 {
		goto cr
	}
	bh = base.B2i32(R != -1)
cs:
	gI = m.G1
	if gI == 0 {
		goto ct
	}
	bi = bh
cu:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(ax == 2) != 0 {
		goto cv
	}
	cL = R
cw:
	cM = cL
cx:
	gN = m.G1
	if gN == 0 {
		goto cy
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gX = m.G1
	if gX == 1 {
		f = G
		g = o
		h = c
		i = p
		j = bf
		k = 7
		goto a
	}
	cO = cN
	goto al
cb:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 16
	gi = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(av)))
	gk = *(*int32)(unsafe.Add(a, uint32(av)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(av)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(av)+4))
	O = gj
	cB = gm
	cC = gk
	aw = gl
	goto cc
g:
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = bm
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 4
	gT = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bj
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = bl
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 16
	cN = 0
	goto o
cd:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	ax = gu
	goto ce
cf:
	gw = m.G0
	cD = gw - 16
	m.G0 = cD
	ay = 0
	P = cD
	goto cg
ch:
	if ay != 0 {
		az = O
		cG = ay
		goto cm
	}
	Q = P + 12
	goto ci
cj:
	cF = 1
	m.StepsLeft = b - 1
	gz = Fn12579(m, O, Q, 28757652, 28757656, cF)
	a = m.M
	b = m.StepsLeft
	gA = m.G1
	if gA == cF {
		bj = O
		bk = Q
		bl = aw
		bm = 0
		goto g
	}
	bg = gz
	goto ck
cn:
	gD = *(*int32)(unsafe.Add(a, _consts[58]))
	aA = P + 12
	aB = gD
	goto co
cp:
	m.StepsLeft = b - 1
	gF = Fn12606(m, az, aA, 28757652, aB)
	a = m.M
	b = m.StepsLeft
	cH = 1
	gG = m.G1
	if gG == cH {
		bj = az
		bk = aA
		bl = aB
		bm = cH
		goto g
	}
	cI = gF
	goto cq
cr:
	bh = cJ
	goto cs
ct:
	if bh != 0 {
		gJ = *(*int32)(unsafe.Add(a, _consts[59]))
		bi = gJ
		goto cu
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = 44
	cM = 0
	goto cx
cv:
	m.StepsLeft = b - 1
	gL = Fn12564(m, R, bi)
	a = m.M
	b = m.StepsLeft
	gM = m.G1
	if gM == 1 {
		bj = R
		bk = bi
		bl = cK
		bm = 2
		goto g
	}
	cL = gL
	goto cw
cy:
	m.G0 = P + 16
	cN = cM
	goto o
an:
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	goto ao
ap:
	if S != 0 {
		dh = G
		bz = p
		bA = S
		goto aJ
	}
	g0 = 28757620
	g1 = *(*int32)(unsafe.Add(a, _consts[60]))
	bn = g0
	t = g1
	goto aq
ar:
	bo = 0
	g3 = m.G1
	if g3 == 2 {
		goto cz
	}
	cP = bo
cA:
	ha = m.G1
	if ha == 2 {
		goto cB
	}
	cQ = bo
cC:
	hh = m.G1
	if hh == 0 {
		goto cD
	}
	cS = t
	T = cP
	cT = bo
cE:
	hi = m.G1
	if hi == 0 {
		goto cF
	}
cG:
	hj = m.G1
	cU = 0
	if base.B2i32(hj == cU)|base.B2i32(cQ == cU) != 0 {
		goto cH
	}
cI:
	hl = m.G1
	if hl != 0 {
		goto cJ
	}
	cV = 1
cK:
	bp = cV
p:
	hm = m.G1
	if hm == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hx = m.G1
	if hx == 1 {
		f = bn
		g = o
		h = c
		i = p
		j = t
		k = 8
		goto a
	}
	bq = cX
	goto as
cz:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 4
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	cP = g9
	goto cA
cM:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = 0
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	cW = 4
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + cW
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = T
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + cW
	cX = 0
	goto q
cB:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	cQ = hg
	goto cC
cD:
	cR = t - 33
	cS = cR
	T = 0
	cT = base.B2i32(15 < uint32(cR))
	goto cE
cF:
	if cT != 0 {
		bp = T
		goto p
	}
	if int32(1)<<(uint(cS)%32)&33025 == 0 {
		bp = T
		goto p
	}
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn5820(m)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == 1 {
		goto cM
	}
	goto cI
cJ:
	cV = T
	goto cK
cL:
	cX = bp
	goto q
at:
	aD = bq
	goto au
av:
	if aD != 0 {
		dc = aD
		dd = p
		goto aE
	}
	hA = *(*int32)(unsafe.Add(a, _consts[57]))
	A = base.B2i32(hA == 0)
	goto aw
ax:
	cY = hB
	goto ay
az:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(e == 9) != 0 {
		goto cN
	}
	aE = p
cO:
	hF = m.G1
	if hF == 0 {
		goto cP
	}
	aF = aE
	goto aA
cN:
	m.StepsLeft = b - 1
	hD = Fn10232(m, 2684, p, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		f = A
		g = o
		h = c
		i = p
		j = t
		k = 9
		goto a
	}
	aE = hD
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	by = A
	H = aE
	goto i
aB:
	aG = 0
	hH = m.G1
	if hH == 2 {
		goto cQ
	}
	U = aF
	cZ = aG
	c0 = aG
	aI = aG
cR:
	hQ = m.G1
	if hQ == 2 {
		goto cS
	}
	aJ = aG
cT:
	hX = m.G1
	if hX == 0 {
		goto cU
	}
	aK = cZ
	V = c0
cV:
	hZ = m.G1
	if hZ == 0 {
		goto cW
	}
	W = aK
cX:
	h0 = m.G1
	c2 = 0
	if base.B2i32(h0 == c2)|base.B2i32(aJ == c2) != 0 {
		goto cY
	}
	br = U
cZ:
	h3 = m.G1
	if h3 == 0 {
		X = br
		c7 = W
		c8 = aI
		goto c0
	}
	aL = br
	c4 = W
c1:
	h4 = m.G1
	if h4 == 0 {
		goto c2
	}
	aM = c4
	aN = aI
c3:
	h6 = m.G1
	if base.B2i32(h6 == 0)|base.B2i32(aJ == 1) != 0 {
		goto c4
	}
	c6 = aL
c5:
	X = c6
	c7 = aM
	c8 = aN
c0:
	h9 = m.G1
	if h9 != 0 {
		goto c6
	}
	bs = base.B2i32(X != -1)
c7:
	ia = m.G1
	if ia == 0 {
		goto c8
	}
	bt = bs
c9:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(aJ == 2) != 0 {
		goto da
	}
	c9 = X
db:
	da = c9
dc:
	ig = m.G1
	if ig == 0 {
		goto dd
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	iq = m.G1
	if iq == 1 {
		f = A
		g = o
		h = c
		i = aF
		j = t
		k = 10
		goto a
	}
	aP = db
	goto aC
cQ:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 16
	hL = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(hL)))
	hM = *(*int32)(unsafe.Add(a, uint32(aH)))
	hN = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	U = hM
	cZ = hP
	c0 = hN
	aI = hO
	goto cR
h:
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = bx
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il + 4
	im = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bu
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bw
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip + 16
	db = 0
	goto r
cS:
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT - 4
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	aJ = hW
	goto cT
cU:
	hY = m.G0
	c1 = hY - 16
	m.G0 = c1
	aK = 0
	V = c1
	goto cV
cW:
	if aK != 0 {
		aL = U
		c4 = aK
		goto c1
	}
	W = V + 12
	goto cX
cY:
	c3 = 1
	m.StepsLeft = b - 1
	h1 = Fn12579(m, U, W, 28757652, 28757656, c3)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == c3 {
		bu = U
		bv = W
		bw = aI
		bx = 0
		goto h
	}
	br = h1
	goto cZ
c2:
	h5 = *(*int32)(unsafe.Add(a, _consts[58]))
	aM = V + 12
	aN = h5
	goto c3
c4:
	m.StepsLeft = b - 1
	h7 = Fn12606(m, aL, aM, 28757652, aN)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	h8 = m.G1
	if h8 == c5 {
		bu = aL
		bv = aM
		bw = aN
		bx = c5
		goto h
	}
	c6 = h7
	goto c5
c6:
	bs = c7
	goto c7
c8:
	if bs != 0 {
		ib = *(*int32)(unsafe.Add(a, _consts[59]))
		bt = ib
		goto c9
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = 44
	da = 0
	goto dc
da:
	m.StepsLeft = b - 1
	id = Fn12564(m, X, bt)
	a = m.M
	b = m.StepsLeft
	ie = m.G1
	if ie == 1 {
		bu = X
		bv = bt
		bw = c8
		bx = 2
		goto h
	}
	c9 = id
	goto db
dd:
	m.G0 = V + 16
	db = da
	goto r
aD:
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	by = A
	H = aP
	goto i
aF:
	it = *(*int32)(unsafe.Add(a, uint32(o)))
	de = it
	goto aG
aH:
	df = base.B2i32(H == 0)
	if H == 0 {
		dm = df
		dn = o
		do = H
		bG = t
		goto a2
	}
	dg = df
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = c
	aQ = base.B2i32(c == 0)
	goto aL
aM:
	if aQ != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5669(m, d, c)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		f = aQ
		g = o
		h = c
		i = bz
		j = bA
		k = 11
		goto a
	}
	goto d
aP:
	m.G0 = n + 16
	m.StepsLeft = b
	return d
aQ:
	m.StepsLeft = b - 1
	Fn5243(m, d)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		f = Y
		g = Z
		h = c
		i = aa
		j = ab
		k = 12
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.StepsLeft = b - 1
	Fn5140(m, d, 25215107)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		f = bB
		g = bC
		h = c
		i = bD
		j = bE
		k = 13
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	iH = *(*int32)(unsafe.Add(a, _consts[61]))
	if d == 0 {
		goto s
	}
	if d&3 != 0 {
		goto s
	}
	af = d + 4
c:
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	if aS == 0 {
		goto de
	}
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	if iI&8220 != 0 {
		goto df
	}
	dk = aS
dg:
	dl = dk
dh:
	*(*int32)(unsafe.Add(a, uint32(n))) = dl
	aT = iH
	goto aY
s:
	switch d {
	case 0:
		af = 28518452
		goto c
	default:
	case 2:
		goto di
	case 6:
		goto dj
	}
	if d&1 != 0 {
		goto dk
	}
	di = 28520028
dl:
	af = di
	goto c
dj:
	af = 28518448
	goto c
di:
	af = 28518444
	goto c
dk:
	di = 28518380
	goto dl
de:
	dl = 0
	goto dh
df:
	dj = aS
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = *(*int32)(unsafe.Add(a, uint32(dj+20)))
	iJ = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	if iJ&8220 != 0 {
		dj = bF
		goto dm
	}
	dk = bF
	goto dg
aZ:
	m.StepsLeft = b - 1
	Fn5099(m, aT, 25387173, n)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		f = ac
		g = aT
		h = c
		i = ad
		j = ae
		k = 14
		goto a
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	goto a4
a5:
	iP = m.G1
	if iP == 2 {
		goto dn
	}
	aU = 25255480
	bI = bG
	bJ = c
do:
	iX = m.G1
	if iX == 2 {
		goto dp
	}
	bK = 0
dq:
	i4 = m.G1
	dp = 0
	if base.B2i32(i4 == dp)|base.B2i32(bK == dp) != 0 {
		goto dr
	}
	bL = aU
ds:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(bK == 1) != 0 {
		goto dt
	}
du:
	i9 = m.G1
	if i9 == 0 {
		goto dv
	}
dw:
	jj = m.G1
	if jj == 1 {
		f = dm
		g = dn
		h = c
		i = do
		j = bG
		k = 15
		goto a
	}
	goto a6
dn:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 12
	iT = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(iT)))
	iU = *(*int32)(unsafe.Add(a, uint32(bH)))
	iV = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	aU = iU
	bI = iV
	bJ = iW
	goto do
t:
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = ds
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 4
	jf = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = dr
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = bJ
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 12
	goto dw
dp:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	bK = i3
	goto dq
dr:
	m.StepsLeft = b - 1
	i5 = Fn5235(m, aU, bI, bJ)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		dr = aU
		ds = 0
		goto t
	}
	bL = i5
	goto ds
dt:
	m.StepsLeft = b - 1
	Fn5273(m, bL)
	a = m.M
	b = m.StepsLeft
	dq = 1
	i8 = m.G1
	if i8 == dq {
		dr = bL
		ds = dq
		goto t
	}
	goto du
dv:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5979(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, df, dg, dh, di, dj, g, dk, dl, dm, dn, do, dp, dq, c, i int32
	var aH, X, bw, aI, bx, dr, ds, dt, du, dv, dw, dx, r, dy, dz, by int32
	var bz, dA, Y, d, dB, bA, dC, aJ, Z, dD, bB, aa, bC, bD, bE, dE int32
	var bF, aK, ab, aL, v, s, j, bG, dF, bH, aM, dG, aN, dH, bI, aO int32
	var bJ, dI, ac, dJ, aP, dK, dL, bK, dM, ad, ae, aQ, dN, bL, bM, dO int32
	var dP, dQ, dR, dS, af, dT, dU, dV, dW, aR, ag, ah, bN, dX, dY, dZ int32
	var d0, d1, d2, d3, ai, d4, d5, k, d6, w, aj, d7, bO, d8, bP, d9 int32
	var ea, bQ, eb, aS, ec, ed, x, ee, aT, ef, eg, bR, eh, ei, aU, ej int32
	var ek, el, em, aV, aW, aX, en, eo, ep, eq, er, es, ak, et, eu, ev int32
	var ew, ex, y, al, ey, am, l, z, bS, bT, n, ez, bU, A, aY, eA int32
	var bV, eB, B, eC, bW, aZ, eD, a0, eE, bX, a1, bY, eF, an, eG, a2 int32
	var eH, eI, bZ, eJ, b0, ao, ap, eK, b1, eL, eM, eN, eO, eP, aq, eQ int32
	var eR, eS, eT, a3, ar, as, b2, eU, eV, eW, eX, eY, eZ, e0, at, e1 int32
	var e2, o, e3, C, au, e4, b3, e5, b4, e6, e7, b5, e8, a4, e9, fa int32
	var D, fb, a5, fc, fd, b6, fe, ff, a6, fg, fh, fi, fj, a7, a8, a9 int32
	var fk, fl, fm, fn, fo, fp, av, fq, fr, fs, b7, ft, fu, ba, b8, fv int32
	var b9, ca, cb, cc, E, bb, bc, cd, aw, fw, ce, bd, fx, cf, ax, cg int32
	var ch, ay, az, F, aA, aB, fy, t, be, bf, bg, ci, fz, cj, u, bh int32
	var bi, fA, aC, bj, bk, bl, fB, bm, fC, fD, fE, fF, fG, ck, fH, fI int32
	var cl, cm, fJ, fK, fL, fM, fN, fO, fP, bn, fQ, fR, bo, aD, f, fS int32
	var cn, fT, fU, bp, fV, bq, fW, br, fX, co, fY, fZ, cp, cq, f0, f1 int32
	var f2, f3, f4, f5, cr, f6, f7, f8, f9, ga, gb, cs, e, ct, cu, cv int32
	var cw, gc, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, gd, cJ int32
	var ge, cK, cL, cM, gf, cN, gg, cO, cP, cQ, G, H, I, J, K, gh int32
	var gi, gj, cR, cS, cT, cU, cV, gk, cW, gl, gm, gn, gp, gq, cX, gr int32
	var gs, bs, aE, gt, gu, gv, gw, gx, gy, gz, cY, gA, gB, cZ, gC, c0 int32
	var gD, gE, gF, gG, gH, gI, gJ, gK, c1, gL, gM, gN, gO, gP, L, N int32
	var O, P, Q, R, gQ, gR, gS, gT, gU, gV, h, gW, gX, gY int32
	var gZ, S, c2, p, bt, c3, T, bu, aF, bv, g0, c4, g1, c5, g2, c6 int64
	var c7, c8, c9, da, U, g3, aG, db, dc, dd, V, de, W int64
	var g4, g5, g6 float64
	_, _ = ek, fh
	q = 0
	df = m.G1
	if df == 2 {
		goto l
	}
	c = l0
	i = l1
	aH = l2
	X = q
	bw = q
	aI = q
	bx = q
	S = 0
m:
	dr = m.G1
	if dr == 2 {
		goto n
	}
	r = q
o:
	dy = m.G1
	if dy == 0 {
		goto p
	}
	Y = bw
	d = bx
q:
	dB = m.G1
	if dB == 0 {
		goto r
	}
	aJ = Y
	Z = aI
s:
	dD = m.G1
	if dD == 0 {
		goto t
	}
	v = X
	s = aJ
	j = Z
	p = S
	bG = q
u:
	dF = m.G1
	if dF == 0 {
		goto v
	}
	ae = c
	aQ = i
w:
	dN = m.G1
	bL = 0
	if base.B2i32(dN == bL)|base.B2i32(r == bL) != 0 {
		goto x
	}
y:
	ex = m.G1
	if ex == 0 {
		goto z
	}
	y = ae
	al = aQ
A:
	ey = m.G1
	if ey == 0 {
		goto B
	}
	l = y
	z = al
	bS = v
	bT = s
	n = j
	bt = p
C:
	ez = m.G1
	if ez == 0 {
		goto D
	}
	A = bS
	aY = bT
E:
	eA = m.G1
	if eA == 0 {
		goto F
	}
	B = aY
	T = bt
G:
	eC = m.G1
	if eC == 0 {
		goto H
	}
	ao = l
	ap = z
I:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(r == 1) != 0 {
		goto J
	}
K:
	fu = m.G1
	if fu == 0 {
		goto L
	}
	ba = ao
	b8 = ap
M:
	fv = m.G1
	if fv == 0 {
		goto N
	}
	cb = A
	cc = B
O:
	E = ba
	bb = b8
	bc = cb
	cd = cc
	aw = n
	bu = T
P:
	fw = m.G1
	if fw == 0 {
		goto Q
	}
	cg = cd
	ch = aw
R:
	ay = E
	az = bb
	F = bc
	aA = cg
	aB = ch
	aF = bu
f:
	fy = m.G1
	if fy|F == 0 {
		cR = ay
		cS = az
		cT = F
		cU = aA
		cV = aB
		de = aF
		goto S
	}
	t = ay
	be = az
	bf = F
	bg = aA
	ci = aB
	bv = aF
T:
	fz = m.G1
	if fz == 0 {
		goto U
	}
	aC = be
	bj = bf
	bk = bg
	bl = ci
V:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(r == 2) != 0 {
		goto W
	}
	U = bv
X:
	ga = m.G1
	if ga == 0 {
		goto Y
	}
	cs = bk
	dc = U
Z:
	e = t
	ct = aC
	cu = bj
	cv = cs
	cw = bl
	dd = dc
aa:
	gc = m.G1
	if gc == 0 {
		goto ab
	}
	G = e
	H = ct
	I = cu
	J = cv
	K = cw
	V = dd
b:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(r == 3) != 0 {
		goto ac
	}
ad:
	gj = m.G1
	if gj == 0 {
		goto ae
	}
	cR = G
	cS = H
	cT = I
	cU = J
	cV = K
	de = V
S:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(r == 4) != 0 {
		goto af
	}
ag:
	gP = m.G1
	if gP == 0 {
		goto ah
	}
	m.StepsLeft = b
	return
l:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 36
	dj = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(g)))
	dl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(g)+16))
	do = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(g)+24))
	gZ = *(*int64)(unsafe.Add(a, uint32(g)+28))
	dq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = dk
	i = dq
	aH = dl
	X = dm
	bw = dn
	aI = do
	bx = dp
	S = gZ
	goto m
a:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = R
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = W
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 36
	m.StepsLeft = b
	return
n:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	r = dx
	goto o
p:
	dz = m.G0
	by = dz - 32
	m.G0 = by
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(c+768))) = bz
	*(*int32)(unsafe.Add(a, uint32(c+564))) = i
	dA = *(*int32)(unsafe.Add(a, uint32(c+560)))
	Y = base.B2i32(dA == bz)
	d = by
	goto q
r:
	if Y != 0 {
		e = c
		ct = i
		cu = X
		cv = Y
		cw = aI
		dd = S
		goto aa
	}
	bA = c + 588
	dC = *(*int32)(unsafe.Add(a, uint32(bA)))
	aJ = bA
	Z = dC
	goto s
t:
	if Z != 0 {
		l = c
		z = i
		bS = X
		bT = aJ
		n = Z
		bt = S
		goto C
	}
	bB = c + 584
	aa = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = aa + 1
	*(*int32)(unsafe.Add(a, uint32(c+576))) = bC
	*(*int32)(unsafe.Add(a, uint32(bB))) = bC
	bD = c + 568
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bE != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c+580))) = 100
	m.StepsLeft = b - 1
	bF = Fn12768(m, 10400)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF
	aK = bF
	ab = 100
aj:
	if uint32(aa) < uint32(ab) {
		ay = c
		az = i
		F = aK
		aA = aa
		aB = ab
		aF = S
		goto f
	}
	aL = ab + 1000
	*(*int32)(unsafe.Add(a, uint32(c+580))) = aL
	c2 = base.I64_extend_i32_u(aL) * 104
	v = aK
	s = aa
	j = aL
	p = c2
	bG = base.B2i32(int64(uint64(c2)>>32) == 0)
	goto u
ai:
	dE = *(*int32)(unsafe.Add(a, uint32(c+580)))
	aK = bE
	ab = dE
	goto aj
v:
	if bG != 0 {
		y = c
		al = i
		goto A
	}
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	aM = 0
	dG = m.G0
	aN = dG - 16
	m.G0 = aN
	dH = *(*int32)(unsafe.Add(a, _consts[40]))
	if dH != 0 {
		goto ak
	}
	ad = aM
al:
	m.G0 = aN + 16
	if ad != 0 {
		G = bH
		H = ad
		I = v
		J = s
		K = j
		V = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	ae = bH
	aQ = ad
	goto w
ak:
	bI = *(*int32)(unsafe.Add(a, _consts[36]))
	if bI == 0 {
		goto am
	}
	ac = bI
an:
	if ac != 0 {
		goto ao
	}
ap:
	aP = ac
g:
	m.StepsLeft = b - 1
	dK = Fn5645(m, aP)
	a = m.M
	b = m.StepsLeft
	bK = dK
aq:
	dM = int32(*(*uint16)(unsafe.Add(a, uint32(bK+16))))
	ad = int32(uint32(dM)>>6) & 1
	goto al
ar:
	dL = *(*int32)(unsafe.Add(a, uint32(ac+328)))
	bK = dL
	goto aq
am:
	m.StepsLeft = b - 1
	aO = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = aO
	if aO == 0 {
		aP = aM
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aO+28)))
	if bJ == 0 {
		aP = aM
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bJ+12)))
	ac = dI
	goto an
ao:
	dJ = *(*int32)(unsafe.Add(a, _consts[37]))
	if dJ == 0 {
		goto ar
	}
	goto ap
x:
	bM = 0
	dO = m.G1
	if dO == 2 {
		goto as
	}
	aR = ae
	ag = 25172962
	ah = d
	bN = bM
at:
	dX = m.G1
	if dX == 2 {
		goto au
	}
	ai = bM
av:
	d4 = m.G1
	if d4 == 0 {
		goto aw
	}
	w = aR
	aj = bN
ax:
	d7 = m.G1
	if w != 0 {
		goto ay
	}
	bO = 1
az:
	if bO != 0 {
		goto aA
	}
	aS = w
aB:
	ec = m.G1
	if ec == 0 {
		goto aC
	}
	x = ah
aD:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(ai == 1) != 0 {
		goto aE
	}
	bR = aS
aF:
	eh = m.G1
	if eh == 0 {
		goto aG
	}
	aU = bR
aH:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(ai == 2) != 0 {
		goto aI
	}
aJ:
	em = m.G1
	if em == 0 {
		goto aK
	}
aL:
	ew = m.G1
	if ew == 1 {
		L = ae
		N = aQ
		O = v
		P = s
		Q = j
		W = p
		R = 0
		goto a
	}
	goto y
as:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 16
	dS = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(af)))
	dU = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(af)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aR = dT
	ag = dW
	ah = dU
	bN = dV
	goto at
c:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = aX
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aV
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aj
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 16
	goto aL
au:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	ai = d3
	goto av
aw:
	d5 = m.G0
	k = d5 - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 12
	m.StepsLeft = b - 1
	d6 = Fn10355(m)
	a = m.M
	b = m.StepsLeft
	w = base.B2i32(d6 == 0)
	aj = k
	goto ax
ay:
	bO = d7
	goto az
aA:
	d8 = m.G1
	bP = 0
	if base.B2i32(d8 == bP)|base.B2i32(ai == bP) != 0 {
		goto aM
	}
	bQ = w
aN:
	eb = m.G1
	if eb == 0 {
		goto aO
	}
	aS = bQ
	goto aB
aM:
	m.StepsLeft = b - 1
	d9 = Fn10246(m, 2832, aj)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		aV = w
		aW = ah
		aX = 0
		goto c
	}
	bQ = d9
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	ed = *(*int32)(unsafe.Add(a, _consts[47]))
	x = ed
	goto aD
aE:
	aT = 1
	m.StepsLeft = b - 1
	ef = Fn12712(m, 25379189, 8, aT, x)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == aT {
		aV = aS
		aW = x
		aX = aT
		goto c
	}
	bR = ef
	goto aF
aG:
	ei = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	aU = ei
	goto aH
aI:
	m.StepsLeft = b - 1
	ek = Fn12472(m, x, ag, aU)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		aV = aU
		aW = x
		aX = 2
		goto c
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	am = Fn12773(m, v, base.I32_wrap_i64(p))
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		G = y
		H = al
		I = am
		J = s
		K = j
		V = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y+568))) = am
	t = y
	be = al
	bf = am
	bg = s
	ci = j
	bv = p
	goto T
D:
	bU = *(*int32)(unsafe.Add(a, uint32(l+568)))
	A = bU
	aY = base.B2i32(bU == 0)
	goto E
F:
	if aY != 0 {
		*(*int32)(unsafe.Add(a, uint32(l+580))) = n
		c3 = base.I64_extend_i32_u(n) * 104
		B = base.B2i32(int64(uint64(c3)>>32) == 0)
		T = c3
		goto G
	}
	bV = l + 580
	eB = *(*int32)(unsafe.Add(a, uint32(bV)))
	E = l
	bb = z
	bc = A
	cd = bV
	aw = eB
	bu = bt
	goto P
H:
	if B != 0 {
		ba = l
		b8 = z
		goto M
	}
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	aZ = 0
	eD = m.G0
	a0 = eD - 16
	m.G0 = a0
	eE = *(*int32)(unsafe.Add(a, _consts[40]))
	if eE != 0 {
		goto aP
	}
	b0 = aZ
aQ:
	m.G0 = a0 + 16
	if b0 != 0 {
		G = bW
		H = z
		I = A
		J = B
		K = n
		V = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 104
	ao = bW
	ap = d + 16
	goto I
aP:
	bX = *(*int32)(unsafe.Add(a, _consts[36]))
	if bX == 0 {
		goto aR
	}
	an = bX
aS:
	if an != 0 {
		goto aT
	}
aU:
	a2 = an
h:
	m.StepsLeft = b - 1
	eH = Fn5645(m, a2)
	a = m.M
	b = m.StepsLeft
	bZ = eH
aV:
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(bZ+16))))
	b0 = int32(uint32(eJ)>>6) & 1
	goto aQ
aW:
	eI = *(*int32)(unsafe.Add(a, uint32(an+328)))
	bZ = eI
	goto aV
aR:
	m.StepsLeft = b - 1
	a1 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = a1
	if a1 == 0 {
		a2 = aZ
		goto h
	}
	bY = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if bY == 0 {
		a2 = aZ
		goto h
	}
	eF = *(*int32)(unsafe.Add(a, uint32(bY+12)))
	an = eF
	goto aS
aT:
	eG = *(*int32)(unsafe.Add(a, _consts[37]))
	if eG == 0 {
		goto aW
	}
	goto aU
J:
	b1 = 0
	eL = m.G1
	if eL == 2 {
		goto aX
	}
	a3 = ao
	ar = 25172962
	as = ap
	b2 = b1
aY:
	eU = m.G1
	if eU == 2 {
		goto aZ
	}
	at = b1
a0:
	e1 = m.G1
	if e1 == 0 {
		goto a1
	}
	C = a3
	au = b2
a2:
	e4 = m.G1
	if C != 0 {
		goto a3
	}
	b3 = 1
a4:
	if b3 != 0 {
		goto a5
	}
	a4 = C
a6:
	e9 = m.G1
	if e9 == 0 {
		goto a7
	}
	D = as
a8:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(at == 1) != 0 {
		goto a9
	}
	b6 = a4
ba:
	fe = m.G1
	if fe == 0 {
		goto bb
	}
	a6 = b6
bc:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(at == 2) != 0 {
		goto bd
	}
be:
	fj = m.G1
	if fj == 0 {
		goto bf
	}
bg:
	b7 = 1
	ft = m.G1
	if ft == b7 {
		L = ao
		N = ap
		O = A
		P = B
		Q = n
		W = T
		R = b7
		goto a
	}
	goto K
aX:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 16
	eP = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aq)))
	eR = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	a3 = eQ
	ar = eT
	as = eR
	b2 = eS
	goto aY
d:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = a9
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a7
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = au
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 16
	goto bg
aZ:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	at = e0
	goto a0
a1:
	e2 = m.G0
	o = e2 - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 12
	m.StepsLeft = b - 1
	e3 = Fn10355(m)
	a = m.M
	b = m.StepsLeft
	C = base.B2i32(e3 == 0)
	au = o
	goto a2
a3:
	b3 = e4
	goto a4
a5:
	e5 = m.G1
	b4 = 0
	if base.B2i32(e5 == b4)|base.B2i32(at == b4) != 0 {
		goto bh
	}
	b5 = C
bi:
	e8 = m.G1
	if e8 == 0 {
		goto bj
	}
	a4 = b5
	goto a6
bh:
	m.StepsLeft = b - 1
	e6 = Fn10246(m, 2832, au)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		a7 = C
		a8 = as
		a9 = 0
		goto d
	}
	b5 = e6
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	fa = *(*int32)(unsafe.Add(a, _consts[47]))
	D = fa
	goto a8
a9:
	a5 = 1
	m.StepsLeft = b - 1
	fc = Fn12712(m, 25379189, 8, a5, D)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == a5 {
		a7 = a4
		a8 = D
		a9 = a5
		goto d
	}
	b6 = fc
	goto ba
bb:
	ff = *(*int32)(unsafe.Add(a, uint32(au)+12))
	a6 = ff
	goto bc
bd:
	m.StepsLeft = b - 1
	fh = Fn12472(m, D, ar, a6)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		a7 = a6
		a8 = D
		a9 = 2
		goto d
	}
	goto be
bf:
	m.StepsLeft = b - 1
	Fn12559(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	b9 = ba + 568
	m.StepsLeft = b - 1
	ca = Fn12768(m, base.I32_wrap_i64(T))
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b9))) = ca
	cb = ca
	cc = b9
	goto O
Q:
	ce = E + 576
	bd = *(*int32)(unsafe.Add(a, uint32(ce)))
	fx = base.I32_rem_u_s(bd+1, aw)
	*(*int32)(unsafe.Add(a, uint32(ce))) = fx
	cf = E + 584
	ax = *(*int32)(unsafe.Add(a, uint32(cf)))
	if uint32(aw) <= uint32(ax) {
		ay = E
		az = bb
		F = bc
		aA = bd
		aB = ax
		aF = bu
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = ax + 1
	cg = bd
	ch = ax
	goto R
U:
	cj = 104
	u = bf + bg*cj
	*(*int32)(unsafe.Add(a, uint32(t+572))) = u
	base.MemoryFill(m, u, int32(0), cj)
	bh = t + 592
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(u+4))) = bi
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi + 1
	fA = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	*(*int32)(unsafe.Add(a, uint32(u))) = fA<<12 | be
	aC = u + 32
	bj = u
	bk = bi
	bl = bh
	goto V
W:
	bm = 0
	fC = m.G1
	if fC == 2 {
		goto bk
	}
	cl = bm
	cm = bm
bl:
	fJ = m.G1
	if fJ == 2 {
		goto bm
	}
	bn = bm
bn:
	fQ = m.G1
	if fQ == 0 {
		goto bo
	}
	aD = cl
	f = cm
bp:
	fS = m.G1
	cn = 0
	if base.B2i32(fS == cn)|base.B2i32(bn == cn) != 0 {
		goto bq
	}
	bp = aD
br:
	fV = m.G1
	if fV != 0 {
		goto bs
	}
	bq = base.B2i32(bp == 0)
bt:
	fW = m.G1
	if fW == 0 {
		goto bu
	}
	br = bq
bv:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(bn == 1) != 0 {
		goto bw
	}
i:
	fZ = m.G1
	if fZ == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f9 = m.G1
	if f9 == 1 {
		L = t
		N = aC
		O = bj
		P = bk
		Q = bl
		W = bv
		R = 2
		goto a
	}
	U = da
	goto X
bk:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 8
	fG = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(fG)))
	fH = *(*int32)(unsafe.Add(a, uint32(ck)))
	fI = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	cl = fI
	cm = fH
	goto bl
k:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = cq
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = f
	*(*int32)(unsafe.Add(a, uint32(cr)+4)) = cp
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 8
	da = 0
	goto j
bm:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	bn = fP
	goto bn
bo:
	fR = m.G0
	bo = fR - 32
	m.G0 = bo
	aD = bo + 16
	f = bo
	goto bp
bq:
	m.StepsLeft = b - 1
	fT = Fn12506(m, 28457840, aD)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		cp = aD
		cq = 0
		goto k
	}
	bp = fT
	goto br
bs:
	bq = bp
	goto bt
bu:
	if bq != 0 {
		goto i
	}
	br = f + 16
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn10397(m, br)
	a = m.M
	b = m.StepsLeft
	co = 1
	fY = m.G1
	if fY == co {
		cp = br
		cq = co
		goto k
	}
	goto i
bx:
	g0 = *(*int64)(unsafe.Add(a, uint32(f)+16))
	c4 = 0
	m.StepsLeft = b - 1
	Fn12792(m, f, g0, c4, 1000000000, c4)
	a = m.M
	b = m.StepsLeft
	g1 = int64(*(*int32)(unsafe.Add(a, uint32(f)+24)))
	c5 = *(*int64)(unsafe.Add(a, uint32(f)))
	g2 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	m.G0 = f + 32
	c6 = g1 + c5
	c7 = -1
	if uint64(c6) < uint64(c5) {
		goto by
	}
	c8 = c6
bz:
	if g2 != 0 {
		goto bA
	}
	c9 = c8
bB:
	da = c9
	goto j
by:
	c8 = c7
	goto bz
bA:
	c9 = c7
	goto bB
Y:
	g3 = *(*int64)(unsafe.Add(a, uint32(t+608)))
	aG = U - g3
	gb = base.B2i32(uint64(U) < uint64(aG))
	if uint64(U) < uint64(aG) {
		goto bC
	}
	db = aG
bD:
	*(*int64)(unsafe.Add(a, uint32(aC))) = db
	cs = gb
	dc = aG
	goto Z
bC:
	db = 0
	goto bD
ab:
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	cy = e + 8
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	if uint32(cz) < uint32(cx) {
		goto bE
	}
	cD = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(cz), float64(0.98)))
	cE = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(cD) < uint32(cE) {
		goto bF
	}
	cF = cD
bG:
	cG = cF
bH:
	*(*int32)(unsafe.Add(a, uint32(cy))) = cG
	if aH == 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 0
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(e+564))))
	if gf&32 != 0 {
		goto e
	}
	cN = e + 812
	gg = *(*int32)(unsafe.Add(a, uint32(cN)))
	g6 = *(*float64)(unsafe.Add(a, _consts[66]))
	cO = base.I32_trunc_sat_f64_u(base.F64_div(base.F64_convert_i32_u(gg), base.F64_add(base.F64_div(base.F64_add(g6, float64(-1)), float64(10)), float64(1))))
	cP = *(*int32)(unsafe.Add(a, _consts[67]))
	if uint32(cO) < uint32(cP) {
		goto bJ
	}
	cQ = cO
bK:
	*(*int32)(unsafe.Add(a, uint32(cN))) = cQ
e:
	m.G0 = d + 32
	m.StepsLeft = b
	return
bE:
	cA = *(*int32)(unsafe.Add(a, _consts[62]))
	g4 = *(*float64)(unsafe.Add(a, _consts[63]))
	cB = base.I32_trunc_sat_f64_u(base.F64_mul(g4, base.F64_convert_i32_u(cx)))
	if uint32(cA) < uint32(cB) {
		goto bL
	}
	cC = cB
bM:
	cG = cC
	goto bH
bL:
	cC = cA
	goto bM
bF:
	cF = cE
	goto bG
bI:
	cH = e + 812
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	gd = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(gd) <= uint32(cI) {
		goto e
	}
	cJ = e + 784
	ge = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = ge | 32
	cK = *(*int32)(unsafe.Add(a, _consts[65]))
	g5 = *(*float64)(unsafe.Add(a, _consts[66]))
	cL = base.I32_trunc_sat_f64_u(base.F64_mul(g5, base.F64_convert_i32_u(cI)))
	if uint32(cK) < uint32(cL) {
		goto bN
	}
	cM = cL
bO:
	*(*int32)(unsafe.Add(a, uint32(cH))) = cM
	goto e
bN:
	cM = cK
	goto bO
bJ:
	cQ = cP
	goto bK
ac:
	m.StepsLeft = b - 1
	Fn5650(m)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		L = G
		N = H
		O = I
		P = J
		Q = K
		W = V
		R = 3
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	cW = 0
	gl = m.G1
	if gl == 2 {
		goto bP
	}
	bs = 25191637
	aE = cW
bQ:
	gt = m.G1
	if gt == 2 {
		goto bR
	}
	cY = cW
bS:
	gA = m.G1
	if gA == 0 {
		goto bT
	}
bU:
	gC = m.G1
	c0 = 0
	if base.B2i32(gC == c0)|base.B2i32(cY == c0) != 0 {
		goto bV
	}
bW:
	gE = m.G1
	if gE == 0 {
		goto bX
	}
bY:
	gO = m.G1
	if gO == 1 {
		L = cR
		N = cS
		O = cT
		P = cU
		Q = cV
		W = de
		R = 4
		goto a
	}
	goto ag
bP:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 8
	gq = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(cX)))
	gs = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	bs = gr
	aE = gs
	goto bQ
bZ:
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = 0
	gH = m.G2
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = gJ + 4
	gK = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = bs
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = aE
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 8
	goto bY
bR:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	cY = gz
	goto bS
bT:
	gB = m.G0
	cZ = gB - 16
	m.G0 = cZ
	*(*int32)(unsafe.Add(a, uint32(cZ)+12)) = aE
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn5127(m, bs, aE)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		goto bZ
	}
	goto bW
bX:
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
}
func Fn6369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ez = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	eA = Fn4641(m)
	a = m.M
	b = m.StepsLeft
	bg = ez
	bh = eA
	goto aP
aQ:
	m.StepsLeft = b - 1
	eC = Fn9554(m, bg, aH, bf, bh)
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
	eU = Fn9557(m, i, aJ)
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
	e7 = Fn9557(m, i, aL)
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
	fg = Fn9571(m, aR, aQ, v, aS)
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
	cW = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(br)+12)) = cW
	bs = cW
	bt = br
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn10226(m, bs)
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
	fR = *(*int32)(unsafe.Add(a, _consts[69]))
	aV = fR
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5099(m, aV, 27762368, 0)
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
	fW = Fn6357(m, af)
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
	gj = *(*int32)(unsafe.Add(a, _consts[70]))
	aY = gj
	goto bn
bo:
	if aY != 0 {
		a0 = aY
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, _consts[71]))
	if !(0 <= bF) {
		bH = bF
		aZ = 0
		goto bp
	}
	di = bF & 16777215
	gl = *(*int32)(unsafe.Add(a, _consts[54]))
	if di < gl {
		goto bw
	}
	bG = 0
bx:
	*(*int32)(unsafe.Add(a, _consts[70])) = bG
	bJ = bG
	goto g
bw:
	gm = *(*int32)(unsafe.Add(a, uint32(di<<4)+uint32(_consts[55])))
	bG = gm
	goto bx
bq:
	m.StepsLeft = b - 1
	gp = Fn4678(m)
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
	gs = *(*int32)(unsafe.Add(a, _consts[54]))
	if gs <= dk {
		a0 = 0
		goto f
	}
	gt = *(*int32)(unsafe.Add(a, uint32(dk<<4)+uint32(_consts[55])))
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
	gW = Fn4656(m, at, dr)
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
	g2 = Fn4656(m, bL, bM)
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
func Fn6507(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, de, df, dg, dh, di, F, dj, dk, dl, dm, dn, do, n, bX, bY int32
	var S, t, bZ, dp, dq, dr, ds, dt, du, dv, d, dw, dx, b0, b1, ak int32
	var al, z, dy, b2, s, dz, b3, a0, a1, am, l, an, dA, b4, a2, dB int32
	var b5, dC, dD, ao, b6, p, T, ap, dE, dF, aq, dG, dH, dI, dJ, dK int32
	var dL, b7, dM, dN, ar, A, dO, dP, dQ, dR, dS, dT, dU, dV, b8, dW int32
	var dX, a3, dY, a4, dZ, d0, d1, d2, d3, d4, b9, d5, d6, d7, ca, cb int32
	var d8, as, d9, ea, eb, B, c, ec, U, ed, cc, ee, ef, eg, at, eh int32
	var ei, cd, ej, ce, cf, cg, r, ek, a5, a6, a7, C, el, em, en, G int32
	var eo, ep, au, ch, eq, er, ci, a8, cj, es, et, av, V, eu, W, ev int32
	var ew, ex, ey, ez, H, eA, eB, eC, eD, eE, eF, aw, ax, ay, ck, a9 int32
	var cl, eG, eH, eI, eJ, eK, eL, eM, ba, eN, eO, cm, az, aA, eP, cn int32
	var eQ, eR, X, eS, eT, co, cp, eU, eV, cq, eW, aB, eX, cr, eY, cs int32
	var eZ, e0, ct, e1, cu, bb, e2, cv, cw, e3, e4, e5, e6, e7, e8, I int32
	var e9, fa, fb, cx, fc, bc, fd, e, bd, q, o, fe, J, ff, be, aC int32
	var fg, cy, fh, fi, fj, bf, fk, aD, fl, cz, fm, fn, fo, fp, fq, bg int32
	var fr, fs, ft, aE, bh, aF, fu, fv, fw, fx, fy, fz, fA, bi, fB, cA int32
	var fC, fD, fE, cB, fF, fG, cC, fH, fI, fJ, fK, fL, fM, bj, fN, fO int32
	var fP, cD, fQ, cE, bk, K, fR, fS, fT, L, fU, fV, aG, cF, fW, fX int32
	var cG, bl, cH, fY, fZ, aH, aI, f0, Y, f1, f2, f3, f4, f5, N, f6 int32
	var f7, f8, f9, ga, gb, aJ, aK, aL, cI, bm, cJ, gc, gd, ge, gf, gg int32
	var gh, gi, bn, gj, gk, cK, aM, aN, gl, cL, gm, gn, Z, gp, gq, cM int32
	var cN, gr, gs, cO, gt, aO, gu, cP, gv, cQ, gw, gx, cR, gy, cS, bo int32
	var gz, cT, cU, gA, gB, gC, gD, gE, gF, O, gG, gH, gI, cV, gJ, cW int32
	var gK, u, v, w, x, y, gL, cX, bp, bq, br, bs, gM, gN, aP, gO int32
	var gP, gQ, aa, ab, P, ac, ad, gR, gS, gT, cY, bt, bu, bv, bw, gU int32
	var gV, aQ, gW, gX, gY, cZ, bx, by, bz, aR, gZ, g0, aS, g1, g2, g3 int32
	var g4, g5, g6, bA, g7, g8, g9, aT, bB, bC, ha, hb, hc, hd, he, hf int32
	var hg, bD, hh, c0, hi, hj, bE, hk, c1, hl, hm, c2, c3, hn, ho, hp int32
	var hq, hr, hs, bF, ht, hu, hv, hw, hx, bG, aU, bH, bI, bJ, hy, bK int32
	var hz, hA, hB, hC, hD, bL, hE, hF, hG, D, c4, c5, hH, hI, hJ, hK int32
	var hL, hM, hN, aV, hO, hP, hQ, hR, aW, ae, hS, c6, hT, hU, af, hV int32
	var aX, hW, hX, hY, aY, hZ, h0, c7, h1, bM, h2, h3, h4, bN, bO, bP int32
	var bQ, h5, h6, h7, h8, h9, ia, bR, ib, ic, id, ie, ig, c8, bS, bT int32
	var bU, bV, ih, ii, aZ, ij, ik, il, Q, ag, ah, ai, aj, im, in, io int32
	var c9, da, db, dc, dd, ip, iq, bW, ir, is, it, f, g, h, i, j int32
	var k, iu, iv, iw, ix, iy, iz, R, iA, iB, iC int32
	var iD, iE, iF int64
	_, _ = fE, h0
	E = 0
	de = m.G1
	if de == 2 {
		goto r
	}
	n = l0
	bX = E
	bY = E
	S = E
	t = E
	bZ = E
s:
	dp = m.G1
	if dp == 2 {
		goto t
	}
	d = E
u:
	dw = m.G1
	if dw == 0 {
		goto v
	}
	ak = bX
	al = bY
	z = bZ
w:
	dy = m.G1
	if dy == 0 {
		goto x
	}
	am = ak
	l = al
	an = S
y:
	dA = m.G1
	if am != 0 {
		goto z
	}
	b4 = 1
A:
	a2 = 0
	dB = m.G1
	if base.B2i32(dB == a2)|base.B2i32(d == a2) != 0 {
		goto B
	}
	b5 = a2
C:
	if b5 != 0 {
		goto D
	}
E:
	dD = m.G1
	if dD == 0 {
		goto F
	}
	p = am
	T = an
	ap = t
G:
	dE = m.G1
	if dE == 0 {
		goto H
	}
	aq = ap
I:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(d == 1) != 0 {
		goto J
	}
	as = T
K:
	d9 = m.G1
	if d9 == 0 {
		goto L
	}
	B = as
	c = aq
M:
	ec = m.G1
	if ec == 0 {
		goto N
	}
	U = n
O:
	ed = m.G1
	if U != 0 {
		goto P
	}
	cc = 1
Q:
	if cc != 0 {
		goto R
	}
	cg = U
	r = B
S:
	ek = m.G1
	if ek == 0 {
		goto T
	}
	a7 = cg
	C = p
U:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(d == 3) != 0 {
		goto V
	}
	G = l
W:
	eo = m.G1
	if eo == 0 {
		goto X
	}
	av = a7
	V = G
Y:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(d == 4) != 0 {
		goto Z
	}
	bc = av
aa:
	fd = m.G1
	if fd == 0 {
		goto ab
	}
	e = bc
	bd = C
	q = V
	o = r
ac:
	fe = m.G1
	if fe == 0 {
		goto ad
	}
	J = bd
ae:
	ff = m.G1
	if ff == 0 {
		goto af
	}
	aC = J
ag:
	fg = m.G1
	if aC != 0 {
		goto ah
	}
	cy = 1
ai:
	if cy != 0 {
		goto aj
	}
ak:
	fj = m.G1
	if fj == 0 {
		goto al
	}
	aD = aC
am:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(d == 6) != 0 {
		goto an
	}
	cE = e
ao:
	bk = cE
	K = aD
ap:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(d == 7) != 0 {
		goto aq
	}
	L = q
ar:
	fU = m.G1
	if fU == 0 {
		goto as
	}
	aH = bk
	aI = L
at:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(d == 8) != 0 {
		goto au
	}
	cW = aH
av:
	gK = m.G1
	if gK == 0 {
		goto aw
	}
ax:
	u = cW
	v = K
	w = aI
	x = o
	y = c
b:
	gL = m.G1
	if gL == 0 {
		goto ay
	}
	cX = u
	bp = v
	bq = w
	br = x
	bs = y
az:
	gM = m.G1
	if gM == 0 {
		goto aA
	}
	aP = cX
aB:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(d == 9) != 0 {
		goto aC
	}
aD:
	gQ = m.G1
	if gQ == 0 {
		goto aE
	}
	aa = aP
	ab = bp
	P = bq
	ac = br
	ad = bs
d:
	gR = m.G1
	if base.B2i32(gR == 0)|base.B2i32(d == 10) != 0 {
		goto aF
	}
aG:
	gT = m.G1
	if gT == 0 {
		goto aH
	}
	cY = aa
	bt = ab
	bu = P
	bv = ac
	bw = ad
aI:
	gU = m.G1
	if gU == 0 {
		goto aJ
	}
	aQ = cY
aK:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(d == 11) != 0 {
		goto aL
	}
aM:
	gY = m.G1
	if gY == 0 {
		goto aN
	}
	cZ = aQ
	bx = bt
	by = bu
	bz = bv
	aR = bw
aO:
	gZ = m.G1
	if gZ == 0 {
		goto aP
	}
	aS = cZ
aQ:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(d == 12) != 0 {
		goto aR
	}
aS:
	hx = m.G1
	if hx == 0 {
		goto aT
	}
	bG = aS
	aU = bx
	bH = by
	bI = bz
	bJ = aR
aU:
	hy = m.G1
	if base.B2i32(hy == 0)|base.B2i32(d == 13) != 0 {
		goto aV
	}
aW:
	ig = m.G1
	if ig == 0 {
		goto aX
	}
	c8 = bG
	bS = aU
	bT = bH
	bU = bI
	bV = bJ
aY:
	ih = m.G1
	if ih == 0 {
		goto aZ
	}
	aZ = c8
a0:
	ij = m.G1
	if base.B2i32(ij == 0)|base.B2i32(d == 14) != 0 {
		goto a1
	}
a2:
	il = m.G1
	if il == 0 {
		goto a3
	}
	Q = aZ
	ag = bS
	ah = bT
	ai = bU
	aj = bV
e:
	im = m.G1
	if base.B2i32(im == 0)|base.B2i32(d == 15) != 0 {
		goto a4
	}
a5:
	io = m.G1
	if io == 0 {
		goto a6
	}
	c9 = Q
	da = ag
	db = ah
	dc = ai
	dd = aj
a7:
	ip = m.G1
	if ip == 0 {
		goto a8
	}
	bW = c9
a9:
	ir = m.G1
	if base.B2i32(ir == 0)|base.B2i32(d == 16) != 0 {
		goto ba
	}
bb:
	it = m.G1
	if it == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 24
	di = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(di)))
	dj = *(*int32)(unsafe.Add(a, uint32(F)))
	dk = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(F)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(F)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(F)+8))
	do = *(*int32)(unsafe.Add(a, uint32(F)+4))
	n = dj
	bX = do
	bY = dn
	S = dk
	t = dl
	bZ = dm
	goto s
a:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = k
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(R))) = f
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = z
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 24
	m.StepsLeft = b
	return 0
t:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	d = dv
	goto u
v:
	dx = m.G0
	b0 = dx - 144
	m.G0 = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	ak = base.B2i32(b1 == 0)
	al = b1
	z = b0
	goto w
x:
	if ak != 0 {
		cX = n
		bp = ak
		bq = al
		br = S
		bs = t
		goto az
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(al - -64)))
	if b2 != 0 {
		goto bd
	}
	s = n
be:
	dz = base.B2i32(s == 0)
	if s == 0 {
		aa = n
		ab = dz
		P = s
		ac = S
		ad = t
		goto d
	}
	b3 = s & 3
	if b3 != 0 {
		aa = n
		ab = b3
		P = s
		ac = S
		ad = t
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	a1 = a0 & 2048
	if a1 != 0 {
		aa = n
		ab = a0
		P = s
		ac = a1
		ad = t
		goto d
	}
	am = base.B2i32(a0&16415 != 16389)
	l = s
	an = a1
	goto y
bd:
	s = b2
	goto be
z:
	b4 = dA
	goto A
B:
	b5 = b4
	goto C
D:
	m.StepsLeft = b - 1
	Fn9598(m, l)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		f = n
		g = am
		h = l
		i = an
		j = t
		k = 0
		goto a
	}
	goto E
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if ao == 0 {
		cY = n
		bt = ao
		bu = l
		bv = an
		bw = t
		goto aI
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ao+8)))
	p = ao
	T = b6
	ap = base.B2i32(b6 < 0)
	goto G
H:
	if ap != 0 {
		u = n
		v = p
		w = l
		x = T
		y = ap
		goto b
	}
	dF = *(*int32)(unsafe.Add(a, uint32(p+24)))
	aq = dF
	goto I
J:
	dH = m.G1
	if dH == 2 {
		goto bf
	}
	ar = T
	A = z
bg:
	dO = m.G1
	dP = m.G1
	if dP == 2 {
		goto bh
	}
	b8 = 0
bi:
	if base.B2i32(dO == 0)|base.B2i32(b8 == 0) != 0 {
		goto bj
	}
	a3 = ar
bk:
	dY = m.G1
	if dY == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cb = 1
	d8 = m.G1
	if d8 == cb {
		f = n
		g = p
		h = l
		i = T
		j = aq
		k = cb
		goto a
	}
	as = ca
	goto K
bf:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 8
	dL = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(b7)))
	dN = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	ar = dM
	A = dN
	goto bg
bm:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = ar
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = A
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 8
	ca = 0
	goto g
bh:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	b8 = dV
	goto bi
bj:
	m.StepsLeft = b - 1
	dW = Fn12502(m, ar, A)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto bm
	}
	a3 = dW
	goto bk
bl:
	if a3 != 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[72]))
	if a4 == 0 {
		goto c
	}
	iD = *(*int64)(unsafe.Add(a, uint32(A)))
	if iD != 1 {
		goto c
	}
	iE = *(*int64)(unsafe.Add(a, uint32(A)+8))
	iF = *(*int64)(unsafe.Add(a, _consts[73]))
	if uint64(iE) <= uint64(iF) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = a4
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = a4
c:
	ca = a3
	goto g
L:
	if as < 0 {
		cZ = n
		bx = p
		by = l
		bz = as
		aR = aq
		goto aO
	}
	ea = *(*int32)(unsafe.Add(a, uint32(z)+24))
	eb = *(*int32)(unsafe.Add(a, uint32(p+12)))
	B = eb
	c = base.B2i32(ea&61440 != 49152)
	goto M
N:
	if c != 0 {
		e = n
		bd = p
		q = l
		o = B
		goto ac
	}
	U = base.B2i32(B&2 == 0)
	goto O
P:
	cc = ed
	goto Q
R:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 2) != 0 {
		goto bn
	}
	at = U
bo:
	eh = m.G1
	if eh != 0 {
		goto bp
	}
	ei = base.B2i32(at < 0)
	if at < 0 {
		bG = ei
		aU = p
		bH = l
		bI = B
		bJ = c
		goto aU
	}
	cd = p + 12
	ej = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = cd
	cf = ej
bq:
	cg = ce
	r = cf
	goto S
bn:
	m.StepsLeft = b - 1
	ef = Fn6339(m, p)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		f = U
		g = p
		h = l
		i = B
		j = c
		k = 2
		goto a
	}
	at = ef
	goto bo
bp:
	ce = at
	cf = B
	goto bq
T:
	a5 = r & -3
	*(*int32)(unsafe.Add(a, uint32(p+12))) = a5
	a6 = r & 1
	if a6 != 0 {
		u = a6
		v = a5
		w = l
		x = r
		y = c
		goto b
	}
	a7 = a6
	C = a5
	goto U
V:
	m.StepsLeft = b - 1
	em = Fn6385(m, l)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		f = a7
		g = C
		h = l
		i = r
		j = c
		k = 3
		goto a
	}
	G = em
	goto W
X:
	ep = base.B2i32(G == 0)
	if G == 0 {
		u = ep
		v = C
		w = G
		x = r
		y = c
		goto b
	}
	au = G + 16
	ch = *(*int32)(unsafe.Add(a, uint32(au)))
	eq = base.B2i32(ch == 0)
	if ch == 0 {
		u = eq
		v = C
		w = au
		x = r
		y = c
		goto b
	}
	er = m.G0
	ci = 16
	a8 = er - ci
	m.G0 = a8
	m.StepsLeft = b - 1
	cj = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = cj
	es = *(*int32)(unsafe.Add(a, uint32(cj+28)))
	*(*int32)(unsafe.Add(a, uint32(es+144))) = 2
	m.G0 = a8 + ci
	et = *(*int32)(unsafe.Add(a, uint32(au)))
	av = et
	V = au
	goto Y
Z:
	W = 0
	ev = m.G1
	if ev == 2 {
		goto br
	}
	aw = av
	ax = z
	ay = W
	ck = W
	a9 = W
	cl = W
bs:
	eG = m.G1
	if eG == 2 {
		goto bt
	}
	ba = W
bu:
	eN = m.G1
	if eN == 0 {
		goto bv
	}
	az = ck
	aA = cl
bw:
	eP = m.G1
	cn = 0
	if base.B2i32(eP == cn)|base.B2i32(ba == cn) != 0 {
		goto bx
	}
	X = ay
by:
	eS = m.G1
	eT = m.G1
	if eT != 0 {
		goto bz
	}
	co = base.B2i32(X == 2)
bA:
	if co != 0 {
		goto bB
	}
	cp = 1
bC:
	if cp == 0 {
		bb = az
		goto h
	}
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(ba == 1) != 0 {
		goto bD
	}
	aB = a9
bE:
	eX = m.G1
	if eX == 0 {
		goto bF
	}
	cu = az
bG:
	bb = cu
h:
	e2 = m.G1
	if e2 == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fc = m.G1
	if fc == 1 {
		f = av
		g = C
		h = V
		i = r
		j = c
		k = 4
		goto a
	}
	bc = cx
	goto aa
br:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 24
	ez = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(H)))
	eB = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(H)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(H)+16))
	eE = *(*int32)(unsafe.Add(a, uint32(H)+20))
	eF = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aw = eA
	ax = eF
	ay = eB
	ck = eC
	a9 = eE
	cl = eD
	goto bs
j:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = cw
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aw
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = cv
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = a9
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 24
	cx = 0
	goto i
bt:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	ba = eM
	goto bu
bv:
	eO = m.G0
	cm = eO - 16
	m.G0 = cm
	az = 0
	aA = cm
	goto bw
bx:
	m.StepsLeft = b - 1
	eQ = Fn8268(m, aw, ay)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		cv = ay
		cw = 0
		goto j
	}
	X = eQ
	goto by
bz:
	co = aw
	goto bA
bB:
	cp = eS
	goto bC
bD:
	m.StepsLeft = b - 1
	eV = Fn5144(m, X, 27867868)
	a = m.M
	b = m.StepsLeft
	cq = 1
	eW = m.G1
	if eW == cq {
		cv = X
		cw = cq
		goto j
	}
	aB = eV
	goto bE
bF:
	cr = *(*int32)(unsafe.Add(a, uint32(aB)))
	if ax != 0 {
		goto bI
	}
bJ:
	cs = -1
	if cr == cs {
		goto bK
	}
	m.StepsLeft = b - 1
	ct = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = ct
	e1 = *(*int32)(unsafe.Add(a, uint32(ct+28)))
	*(*int32)(unsafe.Add(a, uint32(e1+144))) = X
	cu = cr
	goto bG
bI:
	eY = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = eY
	goto bJ
bK:
	eZ = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	m.StepsLeft = b - 1
	e0 = Fn5365(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e0))) = eZ
	bb = cs
	goto h
bH:
	m.G0 = aA + 16
	cx = bb
	goto i
ab:
	*(*int32)(unsafe.Add(a, uint32(V))) = 0
	u = bc
	v = C
	w = V
	x = r
	y = c
	goto b
ad:
	if o&33 == 1 {
		c8 = e
		bS = bd
		bT = q
		bU = o
		bV = c
		goto aY
	}
	J = base.B2i32(e == q)
	goto ae
af:
	if J != 0 {
		bk = e
		K = J
		goto ap
	}
	if e == 0 {
		Q = e
		ag = J
		ah = q
		ai = o
		aj = c
		goto e
	}
	if e&3 != 0 {
		Q = e
		ag = J
		ah = q
		ai = o
		aj = c
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if be&2048 != 0 {
		Q = e
		ag = be
		ah = q
		ai = o
		aj = c
		goto e
	}
	aC = base.B2i32(be&16415 != 16389)
	goto ag
ah:
	cy = fg
	goto ai
aj:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(d == 5) != 0 {
		goto bL
	}
bM:
	goto ak
bL:
	m.StepsLeft = b - 1
	Fn9598(m, e)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		f = e
		g = aC
		h = q
		i = o
		j = c
		k = 5
		goto a
	}
	goto bM
al:
	bf = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bf == 0 {
		c9 = e
		da = bf
		db = q
		dc = o
		dd = c
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bf - -64))) = 0
	fk = *(*int32)(unsafe.Add(a, _consts[74]))
	aD = fk
	goto am
an:
	cz = 2
	fm = m.G1
	if fm == cz {
		goto bN
	}
	aE = e
	bh = aD
	aF = cz
bO:
	fu = m.G1
	if fu == 2 {
		goto bP
	}
	bi = 0
bQ:
	fB = m.G1
	cA = 0
	if base.B2i32(fB == cA)|base.B2i32(bi == cA) != 0 {
		goto bR
	}
bS:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(bi == 1) != 0 {
		goto bT
	}
bU:
	fG = m.G1
	if fG == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fQ = m.G1
	if fQ == 1 {
		f = e
		g = aD
		h = q
		i = o
		j = c
		k = 6
		goto a
	}
	cE = cD
	goto ao
bN:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 12
	fq = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(bg)))
	fs = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	aE = fr
	bh = fs
	aF = ft
	goto bO
l:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = cC
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = aE
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = aF
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 12
	cD = 0
	goto k
bP:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	bi = fA
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn10739(m, aE)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		cC = 0
		goto l
	}
	goto bS
bT:
	m.StepsLeft = b - 1
	fE = Fn10743(m, aE, bh, aF)
	a = m.M
	b = m.StepsLeft
	cB = 1
	fF = m.G1
	if fF == cB {
		cC = cB
		goto l
	}
	goto bU
bV:
	cD = aF
	goto k
aq:
	m.StepsLeft = b - 1
	fS = Fn6385(m, q)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		f = bk
		g = K
		h = q
		i = o
		j = c
		k = 7
		goto a
	}
	L = fS
	goto ar
as:
	fV = base.B2i32(L == 0)
	if L == 0 {
		u = fV
		v = K
		w = L
		x = o
		y = c
		goto b
	}
	aG = L + 16
	cF = *(*int32)(unsafe.Add(a, uint32(aG)))
	fW = base.B2i32(cF == 0)
	if cF == 0 {
		u = fW
		v = K
		w = aG
		x = o
		y = c
		goto b
	}
	fX = m.G0
	cG = 16
	bl = fX - cG
	m.G0 = bl
	m.StepsLeft = b - 1
	cH = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = cH
	fY = *(*int32)(unsafe.Add(a, uint32(cH+28)))
	*(*int32)(unsafe.Add(a, uint32(fY+144))) = 2
	m.G0 = bl + cG
	fZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = fZ
	aI = aG
	goto at
au:
	Y = 0
	f1 = m.G1
	if f1 == 2 {
		goto bW
	}
	aJ = aH
	aK = z
	aL = Y
	cI = Y
	bm = Y
	cJ = Y
bX:
	gc = m.G1
	if gc == 2 {
		goto bY
	}
	bn = Y
bZ:
	gj = m.G1
	if gj == 0 {
		goto b0
	}
	aM = cI
	aN = cJ
b1:
	gl = m.G1
	cL = 0
	if base.B2i32(gl == cL)|base.B2i32(bn == cL) != 0 {
		goto b2
	}
	Z = aL
b3:
	gp = m.G1
	gq = m.G1
	if gq != 0 {
		goto b4
	}
	cM = base.B2i32(Z == 2)
b5:
	if cM != 0 {
		goto b6
	}
	cN = 1
b7:
	if cN == 0 {
		bo = aM
		goto m
	}
	gr = m.G1
	if base.B2i32(gr == 0)|base.B2i32(bn == 1) != 0 {
		goto b8
	}
	aO = bm
b9:
	gu = m.G1
	if gu == 0 {
		goto ca
	}
	cS = aM
cb:
	bo = cS
m:
	gz = m.G1
	if gz == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gJ = m.G1
	if gJ == 1 {
		f = aH
		g = K
		h = aI
		i = o
		j = c
		k = 8
		goto a
	}
	cW = cV
	goto av
bW:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 24
	f5 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(N)))
	f7 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	ga = *(*int32)(unsafe.Add(a, uint32(N)+20))
	gb = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aJ = f6
	aK = gb
	aL = f7
	cI = f8
	bm = ga
	cJ = f9
	goto bX
o:
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = cU
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 4
	gF = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aJ
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = cT
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = bm
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 24
	cV = 0
	goto n
bY:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 4
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	bn = gi
	goto bZ
b0:
	gk = m.G0
	cK = gk - 16
	m.G0 = cK
	aM = 0
	aN = cK
	goto b1
b2:
	m.StepsLeft = b - 1
	gm = Fn8268(m, aJ, aL)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == 1 {
		cT = aL
		cU = 0
		goto o
	}
	Z = gm
	goto b3
b4:
	cM = aJ
	goto b5
b6:
	cN = gp
	goto b7
b8:
	m.StepsLeft = b - 1
	gs = Fn5144(m, Z, 27867868)
	a = m.M
	b = m.StepsLeft
	cO = 1
	gt = m.G1
	if gt == cO {
		cT = Z
		cU = cO
		goto o
	}
	aO = gs
	goto b9
ca:
	cP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aK != 0 {
		goto cd
	}
ce:
	cQ = -1
	if cP == cQ {
		goto cf
	}
	m.StepsLeft = b - 1
	cR = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = cR
	gy = *(*int32)(unsafe.Add(a, uint32(cR+28)))
	*(*int32)(unsafe.Add(a, uint32(gy+144))) = Z
	cS = cP
	goto cb
cd:
	gv = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = gv
	goto ce
cf:
	gw = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	m.StepsLeft = b - 1
	gx = Fn5365(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(gx))) = gw
	bo = cQ
	goto m
cc:
	m.G0 = aN + 16
	cV = bo
	goto n
aw:
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	goto ax
ay:
	m.G0 = z + 144
	m.StepsLeft = b
	return 2
aA:
	gN = *(*int32)(unsafe.Add(a, _consts[69]))
	aP = gN
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5099(m, aP, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	gP = m.G1
	if gP == 1 {
		f = aP
		g = bp
		h = bq
		i = br
		j = bs
		k = 9
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	m.StepsLeft = b - 1
	Fn5243(m, P)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == 1 {
		f = aa
		g = ab
		h = P
		i = ac
		j = ad
		k = 10
		goto a
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	gV = *(*int32)(unsafe.Add(a, _consts[69]))
	aQ = gV
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5099(m, aQ, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		f = aQ
		g = bt
		h = bu
		i = bv
		j = bw
		k = 11
		goto a
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	g0 = *(*int32)(unsafe.Add(a, _consts[60]))
	aS = g0
	goto aQ
aR:
	g2 = m.G1
	if g2 == 2 {
		goto cg
	}
	aT = 25185441
	bB = aS
	bC = aR
ch:
	ha = m.G1
	if ha == 2 {
		goto ci
	}
	bD = 0
cj:
	hh = m.G1
	c0 = 0
	if base.B2i32(hh == c0)|base.B2i32(bD == c0) != 0 {
		goto ck
	}
	bE = aT
cl:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(bD == 1) != 0 {
		goto cm
	}
cn:
	hm = m.G1
	if hm == 0 {
		goto co
	}
cp:
	hw = m.G1
	if hw == 1 {
		f = aS
		g = bx
		h = by
		i = bz
		j = aR
		k = 12
		goto a
	}
	goto aS
cg:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 12
	g6 = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(bA)))
	g8 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	aT = g7
	bB = g8
	bC = g9
	goto ch
p:
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = c3
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr + 4
	hs = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = c2
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = bC
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 12
	goto cp
ci:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	bD = hg
	goto cj
ck:
	m.StepsLeft = b - 1
	hi = Fn5235(m, aT, bB, bC)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		c2 = aT
		c3 = 0
		goto p
	}
	bE = hi
	goto cl
cm:
	m.StepsLeft = b - 1
	Fn5273(m, bE)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	hl = m.G1
	if hl == c1 {
		c2 = bE
		c3 = c1
		goto p
	}
	goto cn
co:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	bK = 0
	hz = m.G1
	if hz == 2 {
		goto cq
	}
	D = aU
	c4 = bK
	c5 = bK
cr:
	hH = m.G1
	if hH == 2 {
		goto cs
	}
	aV = bK
ct:
	hO = m.G1
	if hO == 0 {
		goto cu
	}
	aW = c4
	ae = c5
cv:
	hS = m.G1
	c6 = 0
	if base.B2i32(hS == c6)|base.B2i32(aV == c6) != 0 {
		goto cw
	}
	af = aW
cx:
	hV = m.G1
	if hV != 0 {
		goto cy
	}
	aX = base.B2i32(ae != 64)
cz:
	hW = m.G1
	if hW == 0 {
		goto cA
	}
	aY = D
cB:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(aV == 1) != 0 {
		goto cC
	}
cD:
	bM = aY
q:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(aV == 2) != 0 {
		goto cE
	}
cF:
	h4 = m.G1
	if h4 == 0 {
		goto cG
	}
cH:
	ie = m.G1
	if ie == 1 {
		f = bG
		g = aU
		h = bH
		i = bI
		j = bJ
		k = 13
		goto a
	}
	goto aW
cq:
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC - 12
	hD = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(hD)))
	hE = *(*int32)(unsafe.Add(a, uint32(bL)))
	hF = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	hG = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	D = hE
	c4 = hG
	c5 = hF
	goto cr
f:
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = bQ
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 + 4
	ia = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(ia)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bN
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bP
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = bO
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 12
	goto cH
cs:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	aV = hN
	goto ct
cu:
	m.StepsLeft = b - 1
	hP = Fn5365(m)
	a = m.M
	b = m.StepsLeft
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(D+24)))
	aW = hR
	ae = hQ
	goto cv
cw:
	m.StepsLeft = b - 1
	hT = Fn5235(m, 25258639, ae, aW)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == 1 {
		bN = D
		bO = aW
		bP = ae
		bQ = 0
		goto f
	}
	af = hT
	goto cx
cy:
	aX = ae
	goto cz
cA:
	if aX != 0 {
		bM = D
		goto q
	}
	hX = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if hX&131072 == 0 {
		bM = D
		goto q
	}
	hY = *(*int32)(unsafe.Add(a, _consts[75]))
	aY = hY
	goto cB
cC:
	m.StepsLeft = b - 1
	h0 = Fn10742(m, af, aY, 27)
	a = m.M
	b = m.StepsLeft
	c7 = 1
	h1 = m.G1
	if h1 == c7 {
		bN = aY
		bO = af
		bP = aX
		bQ = c7
		goto f
	}
	goto cD
cE:
	m.StepsLeft = b - 1
	Fn5273(m, af)
	a = m.M
	b = m.StepsLeft
	h3 = m.G1
	if h3 == 1 {
		bN = bM
		bO = af
		bP = aX
		bQ = 2
		goto f
	}
	goto cF
cG:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	ii = *(*int32)(unsafe.Add(a, _consts[69]))
	aZ = ii
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5099(m, aZ, 25249484, 0)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		f = aZ
		g = bS
		h = bT
		i = bU
		j = bV
		k = 14
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	m.StepsLeft = b - 1
	Fn5243(m, Q)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		f = Q
		g = ag
		h = ah
		i = ai
		j = aj
		k = 15
		goto a
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	iq = *(*int32)(unsafe.Add(a, _consts[69]))
	bW = iq
	goto a9
ba:
	m.StepsLeft = b - 1
	Fn5099(m, bW, 25238697, 0)
	a = m.M
	b = m.StepsLeft
	is = m.G1
	if is == 1 {
		f = bW
		g = da
		h = db
		i = dc
		j = dd
		k = 16
		goto a
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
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
	do = Fn6359(m, D, P, Q)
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
	dN = Fn12538(m, aM, aP, bH, ad)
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
	*(*int32)(unsafe.Add(a, _consts[60])) = bI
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
	*(*int32)(unsafe.Add(a, _consts[60])) = 28
	a2 = -1
	goto i
bu:
	bQ = 1
	m.StepsLeft = b - 1
	ep = Fn12534(m, t, ai, bQ, aJ, aj)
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
	ev = Fn12530(m, t, aZ)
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
	*(*int32)(unsafe.Add(a, _consts[60])) = a1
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
	eO = *(*int32)(unsafe.Add(a, _consts[60]))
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
	e7 = Fn5144(m, an, 27882368)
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
	fH = Fn5144(m, ap, 27882368)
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
	fK = Fn10111(m, a5, a6)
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
	fZ = Fn10246(m, 3347, v)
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
	a8 = *(*int32)(unsafe.Add(a, _consts[60]))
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
	*(*int32)(unsafe.Add(a, uint32(j+60))) = 25294141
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
	f7 = Fn6345(m, at, 3, 2)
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
	gb = Fn7484(m, H)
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
	gz = Fn5144(m, aw, 27882368)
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
	gR = Fn10246(m, 3344, ax)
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
	*(*int32)(unsafe.Add(a, _consts[60])) = 8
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
	*(*int32)(unsafe.Add(a, _consts[60])) = 28
	bk = -1
	goto p
cp:
	cy = 0
	m.StepsLeft = b - 1
	hi = Fn12500(m, aA, aB, aC, aD, y, cy)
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
	hm = Fn12500(m, aA, aB, aC, aD, cz, cz)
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
	hB = *(*int32)(unsafe.Add(a, _consts[60]))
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
	hU = Fn5144(m, aG, 27882368)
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
	ig = Fn10246(m, 3347, V)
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
	iz = Fn5144(m, aI, 27882368)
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
	iC = Fn10111(m, bp, bq)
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
	*(*int32)(unsafe.Add(a, uint32(j+56))) = 25186476
	iR = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(j+44))) = iR
	X = br
	goto c
a3:
	if Y < 0 {
		goto cM
	}
	cU = 25294141
cN:
	*(*int32)(unsafe.Add(a, uint32(j+56))) = cU
	iT = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(j+44))) = iT
	goto a4
cM:
	cU = 25294659
	goto cN
a5:
	m.G0 = k + 4112
	m.StepsLeft = b
	return X
}
func Fn6745(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bX, bY, bZ, b0, b1, v, b2, b3, b4, b5, b6, b7, b8, e, r int32
	var ba, bb, ar, B, C, b9, ca, cb, cc, cd, ce, cf, f, cg, bc, bd int32
	var as, c, ch, be, ci, cj, d, ck, D, cl, cm, bf, bg, at, H, s int32
	var cn, S, au, av, co, bh, cp, cq, aw, cr, bi, cs, T, ct, U, q int32
	var V, w, cu, cv, cw, ax, cx, W, cy, X, cz, cA, cB, Y, cC, cD int32
	var x, cE, ay, cF, E, y, az, aA, bj, bk, bl, bm, u, t, g, cG int32
	var Z, cH, cI, cJ, cK, cL, aa, cM, cN, cO, cP, aB, bn, bo, bp, cQ int32
	var cR, cS, cT, cU, cV, cW, aC, cX, cY, aD, aE, cZ, bq, aF, br, bs int32
	var bt, c0, bu, I, aG, J, ab, aH, ac, c1, c2, bv, c3, c4, c5, bw int32
	var bx, aI, ad, aJ, c6, ae, aK, aL, c7, by, c8, c9, bz, da, bA, aM int32
	var db, aN, bB, dc, bC, af, dd, bD, bE, bF, bG, de, df, dg, dh, di int32
	var dj, ag, dk, dl, dm, K, dn, ah, do, ai, L, dp, dq, dr, aj, ds int32
	var ak, F, dt, du, dv, bH, dw, N, dx, dy, dz, al, dA, am, aO, aP int32
	var bI, bJ, O, dB, dC, aQ, dD, dE, bK, dF, dG, bL, dH, dI, aR, aS int32
	var bM, dJ, dK, dL, dM, G, P, Q, R, dN, dO, dP, aT, aU, aV, aW int32
	var dQ, dR, an, dS, dT, dU, bN, aX, aY, aZ, a0, dV, dW, ao, dX, dY int32
	var dZ, bO, a1, a2, a3, a4, d0, d1, ap, d2, d3, d4, bP, a5, a6, a7 int32
	var a8, d5, d6, aq, d7, d8, d9, bQ, bR, bS, bT, bU, bV, bW, ea, eb int32
	var a9, ec, ed, ee, h, i, j, k, l, n, o, p, ef, eg, eh, ei int32
	var ej, ek, z, el, em, en int32
	A = 0
	bX = m.G1
	if bX == 2 {
		goto h
	}
	e = l0
	r = l1
	ba = A
	bb = A
	ar = A
	B = A
	C = A
i:
	b9 = m.G1
	if b9 == 2 {
		goto j
	}
	f = A
k:
	cg = m.G1
	if cg == 0 {
		goto l
	}
	as = ba
	c = bb
m:
	ch = m.G1
	be = 0
	if base.B2i32(ch == be)|base.B2i32(f == be) != 0 {
		goto n
	}
	d = ar
o:
	ck = m.G1
	if ck != 0 {
		goto p
	}
	D = base.B2i32(r == 0)
q:
	cl = m.G1
	if cl == 0 {
		goto r
	}
	at = D
	H = B
	s = C
s:
	cn = m.G1
	if cn == 0 {
		goto t
	}
	av = at
u:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	cq = m.G1
	if cq == 0 {
		goto x
	}
	aw = av
y:
	cr = m.G1
	if cr == 0 {
		goto z
	}
	q = r
	V = aw
	w = H
A:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	ax = V
C:
	cx = m.G1
	if cx != 0 {
		goto D
	}
	W = base.B2i32(ax == 0)
E:
	cy = m.G1
	if cy == 0 {
		goto F
	}
	X = W
G:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	Y = X
I:
	cC = m.G1
	if cC == 0 {
		goto J
	}
	bk = Y
	bl = w
	bm = s
K:
	u = bk
	t = bl
	g = bm
b:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	ah = u
M:
	do = m.G1
	if do == 0 {
		goto N
	}
	ai = ah
	L = t
O:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
	aj = ai
Q:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	ak = aj
	F = L
S:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 6) != 0 {
		goto T
	}
	bH = ak
U:
	dw = m.G1
	if dw == 0 {
		goto V
	}
	N = bH
W:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
	al = q
Y:
	dA = m.G1
	if dA == 0 {
		goto Z
	}
	G = al
	P = N
	Q = F
	R = g
d:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 8) != 0 {
		goto aa
	}
ab:
	dP = m.G1
	if dP == 0 {
		goto ac
	}
	aT = G
	aU = P
	aV = Q
	aW = R
ad:
	dQ = m.G1
	if dQ == 0 {
		goto ae
	}
	an = e
af:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 9) != 0 {
		goto ag
	}
ah:
	dU = m.G1
	if dU == 0 {
		goto ai
	}
	bN = an
	aX = aT
	aY = aU
	aZ = aV
	a0 = aW
aj:
	dV = m.G1
	if dV == 0 {
		goto ak
	}
	ao = bN
al:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(f == 10) != 0 {
		goto am
	}
an:
	dZ = m.G1
	if dZ == 0 {
		goto ao
	}
	bO = ao
	a1 = aX
	a2 = aY
	a3 = aZ
	a4 = a0
ap:
	d0 = m.G1
	if d0 == 0 {
		goto aq
	}
	ap = bO
ar:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 11) != 0 {
		goto as
	}
at:
	d4 = m.G1
	if d4 == 0 {
		goto au
	}
	bP = ap
	a5 = a1
	a6 = a2
	a7 = a3
	a8 = a4
av:
	d5 = m.G1
	if d5 == 0 {
		goto aw
	}
	aq = bP
ax:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(f == 12) != 0 {
		goto ay
	}
az:
	d9 = m.G1
	if d9 == 0 {
		goto aA
	}
	bQ = aq
	bR = a5
	bS = a6
	bT = c
	bU = d
	bV = a7
	bW = a8
aB:
	ea = m.G1
	if ea == 0 {
		goto aC
	}
	a9 = bQ
aD:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(f == 13) != 0 {
		goto aE
	}
aF:
	ee = m.G1
	if ee == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 28
	b1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	e = b2
	r = b8
	ba = b3
	bb = b4
	ar = b5
	B = b6
	C = b7
	goto i
a:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = p
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = o
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 28
	m.StepsLeft = b
	return 0
j:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	f = cf
	goto k
l:
	bc = m.G0
	bd = bc - 16
	m.G0 = bd
	as = bc
	c = bd
	goto m
n:
	m.StepsLeft = b - 1
	ci = Fn6684(m, e)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		h = e
		i = r
		j = as
		k = c
		l = ar
		n = B
		o = C
		p = 0
		goto a
	}
	d = ci
	goto o
p:
	D = as
	goto q
r:
	if D != 0 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	if r&3 != 0 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)))
	if cm&31 != 12 {
		G = r
		P = D
		Q = B
		R = C
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(r+16)))
	bg = bf & -2
	at = bg
	H = bg
	s = bf
	goto s
t:
	S = at
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 27762592 {
		aw = S
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(S+52)))
	if au != 0 {
		S = au
		goto aH
	}
	av = au
	goto u
v:
	m.StepsLeft = b - 1
	Fn5139(m, H, 27762592)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cp = m.G1
	if cp == bh {
		h = e
		i = r
		j = av
		k = c
		l = d
		n = H
		o = s
		p = bh
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	bi = r + 20
	if s&1 == 0 {
		goto aI
	}
	T = bi
aJ:
	ct = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if ct == 0 {
		aT = T
		aU = aw
		aV = H
		aW = s
		goto ad
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	q = T
	V = c + 12
	w = c + 4
	goto A
aI:
	cs = *(*int32)(unsafe.Add(a, uint32(bi)))
	T = cs
	goto aJ
B:
	m.StepsLeft = b - 1
	cv = Fn6674(m, d, V, w)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		h = e
		i = q
		j = V
		k = c
		l = d
		n = w
		o = s
		p = 2
		goto a
	}
	ax = cv
	goto C
D:
	W = ax
	goto E
F:
	if W != 0 {
		u = W
		t = w
		g = s
		goto b
	}
	X = c + 8
	goto G
H:
	m.StepsLeft = b - 1
	cA = Fn6674(m, q, X, c)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		h = e
		i = q
		j = X
		k = c
		l = d
		n = w
		o = s
		p = 3
		goto a
	}
	Y = cA
	goto I
J:
	cD = base.B2i32(Y == 0)
	if Y == 0 {
		u = cD
		t = w
		g = s
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = base.B2i32(x == 0)
	if x == 0 {
		u = cE
		t = x
		g = s
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	cF = base.B2i32(ay == 0)
	if ay == 0 {
		u = cF
		t = x
		g = s
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == 0 {
		u = E
		t = x
		g = s
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		u = E
		t = x
		g = y
		goto b
	}
	az = base.B2i32(uint32(x) <= uint32(y-E))
	if uint32(y) < uint32(E) {
		goto aK
	}
	aA = az
aL:
	bj = base.B2i32(aA == 0)
	if aA == 0 {
		bN = e
		aX = q
		aY = bj
		aZ = az
		a0 = y
		goto aj
	}
	bk = bj
	bl = az
	bm = y
	goto K
aK:
	aA = base.B2i32(uint32(ay) <= uint32(E-y))
	goto aL
L:
	Z = 0
	cH = m.G1
	if cH == 2 {
		goto aM
	}
	aB = d
	bn = Z
	bo = Z
	bp = Z
aN:
	cQ = m.G1
	if cQ == 2 {
		goto aO
	}
	aC = Z
aP:
	cX = m.G1
	if cX == 0 {
		goto aQ
	}
	aD = bn
	aE = bp
aR:
	cZ = m.G1
	if aE != 0 {
		goto aS
	}
	bq = 1
aT:
	if bq == 0 {
		af = aD
		goto e
	}
	aF = aB
	br = aD
	bs = bo
	bt = aE
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = m.G1
	if c0 == 0 {
		goto aV
	}
	J = aF
	ab = br
	aH = bs
	ac = bt
aW:
	c1 = m.G1
	if c1 == 0 {
		goto aX
	}
aY:
	c2 = m.G1
	bv = 0
	if base.B2i32(c2 == bv)|base.B2i32(aC == bv) != 0 {
		goto aZ
	}
a0:
	c4 = m.G1
	if c4 == 0 {
		goto a1
	}
a2:
	c5 = m.G1
	if c5 == 0 {
		goto a3
	}
	aI = ab
	ad = aH
	aJ = ac
a4:
	c6 = m.G1
	if c6 == 0 {
		goto a5
	}
	aL = aI
a6:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(aC == 1) != 0 {
		goto a7
	}
a8:
	c9 = m.G1
	if c9 == 0 {
		goto a9
	}
	bz = aL
ba:
	da = m.G1
	if da == 0 {
		goto bb
	}
	bC = bz
bc:
	af = bC
e:
	dd = m.G1
	if dd == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dn = m.G1
	if dn == 1 {
		h = e
		i = q
		j = u
		k = c
		l = d
		n = t
		o = g
		p = 4
		goto a
	}
	ah = K
	goto M
aM:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(aa)))
	cN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	aB = cM
	bn = cN
	bo = cP
	bp = cO
	goto aN
f:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bG
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = J
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bE
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 16
	K = 0
	goto c
aO:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aC = cW
	goto aP
aQ:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aB+8))))
	aD = 1
	aE = cY & 128
	goto aR
aS:
	bq = cZ
	goto aT
aV:
	bu = 0
	I = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	if I == 2 {
		af = bu
		goto e
	}
	if I == 0 {
		goto be
	}
	if I&3 != 0 {
		goto bf
	}
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	if aG&2048 != 0 {
		goto bg
	}
	J = I
	ab = bu
	aH = aG
	ac = aG&31 - 5
	goto aW
be:
	K = 1
	goto c
bf:
	K = 1
	goto c
bg:
	K = 1
	goto c
aX:
	switch ac {
	case 0:
		af = ab
		goto e
	default:
	case 7:
		goto a2
	}
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5140(m, J, 25219230)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		bD = ab
		bE = aH
		bF = ac
		bG = 0
		goto f
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	bw = *(*int32)(unsafe.Add(a, uint32(J+16)))
	bx = bw & -2
	aI = bx
	ad = bw
	aJ = bx
	goto a4
a5:
	ae = aI
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 27762592 {
		bz = ae
		goto ba
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if aK != 0 {
		ae = aK
		goto bh
	}
	aL = aK
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5139(m, aJ, 27762592)
	a = m.M
	b = m.StepsLeft
	by = 1
	c8 = m.G1
	if c8 == by {
		bD = aL
		bE = ad
		bF = aJ
		bG = by
		goto f
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	bA = J + 20
	aM = 1
	if ad&aM == 0 {
		goto bi
	}
	aN = bA
bj:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aN+8))))
	dc = base.B2i32(bB&128 == 0)
	if bB&128 == 0 {
		aF = aN
		br = aM
		bs = ad
		bt = dc
		goto aU
	}
	bC = aM
	goto bc
bi:
	db = *(*int32)(unsafe.Add(a, uint32(bA)))
	aN = db
	goto bj
bd:
	K = af
	goto c
N:
	if ah != 0 {
		bO = e
		a1 = q
		a2 = ah
		a3 = t
		a4 = g
		goto ap
	}
	ai = c + 12
	L = c + 8
	goto O
P:
	m.StepsLeft = b - 1
	dq = Fn6674(m, d, ai, L)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		h = e
		i = q
		j = ai
		k = c
		l = d
		n = L
		o = g
		p = 5
		goto a
	}
	aj = dq
	goto Q
R:
	if aj == 0 {
		bP = e
		a5 = q
		a6 = aj
		a7 = L
		a8 = g
		goto av
	}
	ak = c + 8
	F = c + 4
	goto S
T:
	m.StepsLeft = b - 1
	du = Fn6674(m, d, ak, F)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		h = e
		i = q
		j = ak
		k = c
		l = d
		n = F
		o = g
		p = 6
		goto a
	}
	bH = du
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	N = c + 12
	goto W
X:
	m.StepsLeft = b - 1
	dy = Fn6674(m, q, N, c)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		h = e
		i = q
		j = N
		k = c
		l = d
		n = F
		o = g
		p = 7
		goto a
	}
	al = dy
	goto Y
Z:
	if al == 0 {
		bQ = e
		bR = al
		bS = N
		bT = c
		bU = d
		bV = F
		bW = g
		goto aB
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if am == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bJ = 0
	if am != 1 {
		goto bk
	}
	aS = bJ
bl:
	bM = aS + bI
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	dK = base.I32_rem_u_s(aS, aP)
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aO+dK))))
	dM = dJ & dL
	*(*uint8)(unsafe.Add(a, uint32(bM))) = uint8(dM)
g:
	m.G0 = c + 16
	m.StepsLeft = b
	return e
bk:
	O = bJ
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = base.I32_rem_u_s(O, aP)
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(dB+aO))))
	aQ = O + bI
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	dE = dC & dD
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(dE)
	bK = 1
	dF = base.I32_rem_u_s(O+bK, aP)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+aO))))
	bL = aQ + bK
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	dI = dG & dH
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(dI)
	aR = O + 2
	if am&-2 != aR {
		O = aR
		goto bm
	}
	if am&1 == 0 {
		goto g
	}
	aS = aR
	goto bl
aa:
	m.StepsLeft = b - 1
	Fn5140(m, G, 25219230)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		h = e
		i = G
		j = P
		k = c
		l = d
		n = Q
		o = R
		p = 8
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	dR = *(*int32)(unsafe.Add(a, _consts[76]))
	an = dR
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5099(m, an, 25376382, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		h = an
		i = aT
		j = aU
		k = c
		l = d
		n = aV
		o = aW
		p = 9
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	dW = *(*int32)(unsafe.Add(a, _consts[76]))
	ao = dW
	goto al
am:
	m.StepsLeft = b - 1
	Fn5099(m, ao, 25375949, 0)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		h = ao
		i = aX
		j = aY
		k = c
		l = d
		n = aZ
		o = a0
		p = 10
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	d1 = *(*int32)(unsafe.Add(a, _consts[77]))
	ap = d1
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5099(m, ap, 25377206, 0)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		h = ap
		i = a1
		j = a2
		k = c
		l = d
		n = a3
		o = a4
		p = 11
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	d6 = *(*int32)(unsafe.Add(a, _consts[78]))
	aq = d6
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5099(m, aq, 25377502, 0)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		h = aq
		i = a5
		j = a6
		k = c
		l = d
		n = a7
		o = a8
		p = 12
		goto a
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	eb = *(*int32)(unsafe.Add(a, _consts[78]))
	a9 = eb
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5099(m, a9, 25377597, 0)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		h = a9
		i = bR
		j = bS
		k = bT
		l = bU
		n = bV
		o = bW
		p = 13
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	R = 27763312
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
	bz = Fn11174(m)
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
	c4 = Fn5676(m, ay, av, aw, R)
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
	Fn5669(m, u, w)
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
	W = 27763312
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
	bK = Fn11174(m)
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
	dM = Fn5676(m, aF, aC, aD, W)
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
	Fn5669(m, u, t)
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
	bR = 25328643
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
	y = *(*int32)(unsafe.Add(a, _consts[79]))
	aN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, _consts[80]))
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
	ec = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = ec
	goto K
L:
	m.StepsLeft = b - 1
	Fn5099(m, aa, 25187965, 0)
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
	eh = *(*int32)(unsafe.Add(a, _consts[10]))
	ab = eh
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5099(m, ab, 25187965, 0)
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
	em = *(*int32)(unsafe.Add(a, _consts[10]))
	ac = em
	goto W
X:
	m.StepsLeft = b - 1
	Fn5099(m, ac, 25187943, 0)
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
	er = *(*int32)(unsafe.Add(a, _consts[10]))
	ag = er
	ah = e - -64
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5099(m, ag, 25350907, ah)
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
	ew = *(*int32)(unsafe.Add(a, _consts[10]))
	aj = ew
	ak = e + 48
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5099(m, aj, 25300008, ak)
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
	eB = *(*int32)(unsafe.Add(a, _consts[10]))
	am = eB
	an = e + 32
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5099(m, am, 25297221, an)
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
	Fn5099(m, ap, 25173635, aq)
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
	Fn5099(m, bk, 25173694, e)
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
func Fn7026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, am, an, ao, ap, aq, d, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, f, D, o, j, g, T, U, L, N, V, E, aC, aD, aE int32
	var aF, aG, aH, aI, k, aJ, aK, W, X, aL, aM, O, P, F, p, aN int32
	var Y, aO, aP, c, aQ, aR, Z, aa, ab, aS, aT, ac, aU, l, G, i int32
	var aV, aW, ad, aX, n, aY, aZ, ae, af, a0, H, I, q, a1, ag, a2 int32
	var a3, r, a4, Q, ah, a5, a6, J, s, K, a7, ai, a8, a9, t, ba int32
	var aj, R, bb, bc, S, ak, bd, be, bf, u, v, w, x, y, z, A int32
	var B, C, bg, bh, bi, bj, bk, bl, e, bm, bn, bo int32
	var al int64
	h = 0
	am = m.G1
	if am == 2 {
		goto b
	}
	f = l0
	D = l1
	o = l2
	j = l3
	g = l4
	T = h
	U = h
	L = h
	N = h
	V = h
	E = h
c:
	aC = m.G1
	if aC == 2 {
		goto d
	}
	k = h
e:
	aJ = m.G1
	if aJ == 0 {
		goto f
	}
	P = T
	F = U
	p = V
g:
	aN = m.G1
	Y = 0
	if base.B2i32(aN == Y)|base.B2i32(k == Y) != 0 {
		goto h
	}
	c = P
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	l = F
	G = L
	i = N
k:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(k == 1) != 0 {
		goto l
	}
	n = G
m:
	aY = m.G1
	if aY == 0 {
		goto n
	}
	H = o
	I = j
	q = E
o:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(k == 2) != 0 {
		goto p
	}
	r = H
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	J = r
	s = I
	K = g
s:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(k == 3) != 0 {
		goto t
	}
	t = K
u:
	ba = m.G1
	if ba == 0 {
		goto v
	}
	S = J
	ak = t
w:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(k == 4) != 0 {
		goto x
	}
y:
	bf = m.G1
	if bf == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 44
	aq = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+32))
	az = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = ar
	D = aB
	o = as
	j = at
	g = au
	T = av
	U = aw
	L = ax
	N = ay
	V = az
	E = aA
	goto c
a:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = C
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = B
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 44
	m.StepsLeft = b
	return 0
d:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	k = aI
	goto e
f:
	aK = m.G0
	W = 16
	X = aK - W
	m.G0 = X
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if aL&W != 0 {
		goto A
	}
	O = 0
B:
	P = O
	F = O + 44
	p = X
	goto g
A:
	aM = *(*int32)(unsafe.Add(a, uint32(f+8)))
	O = aM
	goto B
h:
	m.StepsLeft = b - 1
	aO = Fn6814(m, F, 36)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		u = o
		v = j
		w = g
		x = P
		y = F
		z = L
		A = N
		B = E
		C = 0
		goto a
	}
	c = aO
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	aR = *(*int32)(unsafe.Add(a, uint32(f+8)))
	Z = aR + 68
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa + 1
	ab = c + 32
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aT = aS & 192
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(aT)
	al = 4294967295
	*(*int64)(unsafe.Add(a, uint32(c+24))) = al
	*(*int64)(unsafe.Add(a, uint32(c+16))) = al
	*(*int32)(unsafe.Add(a, uint32(c+12))) = aa
	ac = j + 20
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	l = ac
	G = aU
	i = j + 4
	goto k
l:
	m.StepsLeft = b - 1
	aW = Fn7010(m, f, G, i, 25349487)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aX = m.G1
	if aX == ad {
		u = o
		v = j
		w = g
		x = c
		y = l
		z = G
		A = i
		B = E
		C = ad
		goto a
	}
	n = aW
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if g != 0 {
		goto C
	}
	ae = -1
D:
	af = g + 20
	a0 = *(*int32)(unsafe.Add(a, uint32(af)))
	H = a0
	I = ae
	q = af
	goto o
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = aZ >> 15
	goto D
p:
	ag = 0
	m.StepsLeft = b - 1
	a2 = Fn6810(m, f, I, H, 18, ag, ag)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		u = H
		v = I
		w = g
		x = c
		y = l
		z = n
		A = i
		B = q
		C = 2
		goto a
	}
	r = a2
	goto q
r:
	Q = D + 12
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(r+8))) = ah
	*(*int32)(unsafe.Add(a, uint32(Q))) = r
	*(*int32)(unsafe.Add(a, uint32(ah+4))) = r
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	J = a5
	s = Q
	K = a6 >> 15
	goto s
t:
	ai = 1
	m.StepsLeft = b - 1
	a8 = Fn6813(m, f, K, J, 82, ai, p)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == ai {
		u = J
		v = s
		w = K
		x = c
		y = l
		z = n
		A = i
		B = q
		C = 3
		goto a
	}
	t = a8
	goto u
v:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(t+8))) = aj
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	*(*int32)(unsafe.Add(a, uint32(aj+4))) = t
	R = c + 28
	bb = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bb + 1
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	S = bc
	ak = R
	goto w
x:
	m.StepsLeft = b - 1
	Fn7011(m, f, D, i, S, 0, 25237107, n)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		u = S
		v = s
		w = ak
		x = c
		y = l
		z = n
		A = i
		B = q
		C = 4
		goto a
	}
	goto y
z:
	m.G0 = p + 16
	m.StepsLeft = b
	return c
}
func Fn7220(m *base.Module, l0 int32, l1 int32) {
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
	ct = *(*int32)(unsafe.Add(a, _consts[81]))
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
	cv = Fn9464(m, N, y, G)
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
	cC = Fn9464(m, R, h, z)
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
	cI = Fn5677(m, bk, 20)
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
	cM = Fn9467(m, T, h, H)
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
	Fn11558(m, U, Y, B)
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
	Fn7221(m, h, 3489, i)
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
	av = 25224632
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
	Fn5127(m, av, V)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		goto ax
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn5130(m)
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
func Fn7330(m *base.Module, l0 int32) int32 {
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
	dv = *(*int32)(unsafe.Add(a, _consts[82]))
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
	dO = Fn10948(m, aq, aR, aS, aT, bI)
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
	ep = *(*int32)(unsafe.Add(a, _consts[83]))
	at = ep
	au = bX ^ T - bX
	goto aQ
aR:
	aZ = 1
	m.StepsLeft = c - 1
	er = Fn4236(m, at, aZ, aZ)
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
	eI = *(*int32)(unsafe.Add(a, _consts[84]))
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
	e1 = Fn10948(m, ay, a2, a3, a4, b8)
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
	fA = Fn7699(m, H, 5, 25251021, 3377)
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
	fT = Fn5861(m, V, A, cq, aF)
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
	f7 = Fn7484(m, o)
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 25294659
	gb = *(*int32)(unsafe.Add(a, _consts[10]))
	aL = gb
	goto ag
ah:
	m.StepsLeft = c - 1
	Fn5099(m, aL, 25202157, g)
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
	Fn5099(m, bn, 25176489, cJ)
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
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 25258284
	gN = *(*int32)(unsafe.Add(a, _consts[10]))
	aM = g + 16
	aN = gN
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn5099(m, aN, 25202157, aM)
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
	g7 = *(*int32)(unsafe.Add(a, _consts[85]))
	bu = g7
	goto bI
bJ:
	cZ = 0
	m.StepsLeft = c - 1
	Fn5099(m, bu, 25293222, cZ)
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
func Fn8467(m *base.Module, l0 int32, l1 int32) int32 {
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
	cS = Fn8442(m, c, 4040, aY, aY)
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
	cZ = Fn9464(m, O, c, 0)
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
	c3 = Fn9467(m, O, c, 0)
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
	dc = Fn8467(m, ak, q)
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
	dh = Fn8467(m, al, q)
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
	if a2 == 27884072 {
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
	do = Fn8469(m, c)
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
	dx = Fn8467(m, aq, q)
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
	dC = Fn8469(m, c)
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
	dY = Fn4257(m, aB)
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
	ef = Fn7484(m, R)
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
	eA = *(*int32)(unsafe.Add(a, _consts[83]))
	aF = eA
	aG = b2 ^ Z - b2
	goto bo
bp:
	bb = 1
	m.StepsLeft = b - 1
	eC = Fn4236(m, aF, bb, bb)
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
	fa = Fn9970(m, L, aI, cc)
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
	Fn9971(m, L, bh)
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
	fv = Fn8467(m, aL, q)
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
	fA = Fn6019(m, c, 4048, q)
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
	fG = Fn8467(m, aR, q)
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
	ac = 4049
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
	f6 = Fn4423(m, cs)
	a = m.M
	b = m.StepsLeft
	if f6 == 0 {
		goto l
	}
d:
	goto bT
b0:
	f4 = *(*int32)(unsafe.Add(a, _consts[36]))
	if f4 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	f5 = Fn8409(m)
	a = m.M
	b = m.StepsLeft
	if f5 != 0 {
		goto d
	}
	goto l
bU:
	co = 1
	m.StepsLeft = b - 1
	Fn10734(m, C, ac, aT, co)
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
	Fn10734(m, C, 5000, bn, bo)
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
func Fn9595(m *base.Module, l0 int32, l1 int32) {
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
	Fn5245(m, b)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[10]))
	ax = cJ
	goto aS
aT:
	a7 = 0
	m.StepsLeft = c - 1
	Fn5099(m, ax, 25292027, a7)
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
	Fn9598(m, x)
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
	Fn5243(m, x)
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
	dD = Fn4623(m, b)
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
	dG = *(*int32)(unsafe.Add(a, _consts[54]))
	if dG <= bp {
		aB = 0
		goto l
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bp<<4)+uint32(_consts[55])))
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
	d9 = Fn4648(m, ak)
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
	eO = Fn4623(m, an)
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
	eR = *(*int32)(unsafe.Add(a, _consts[54]))
	if eR <= bP {
		aM = 0
		goto p
	}
	eS = *(*int32)(unsafe.Add(a, uint32(bP<<4)+uint32(_consts[55])))
	aM = eS
p:
	bR = aM
	goto o
ap:
	S = P
	goto aq
ar:
	m.StepsLeft = c - 1
	e5 = Fn9571(m, Q, F, R, S)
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
	fh = *(*int32)(unsafe.Add(a, _consts[10]))
	as = fh
	goto aE
aF:
	m.StepsLeft = c - 1
	Fn5099(m, as, 25250766, 0)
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
	aV = 25284837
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
	Fn5127(m, aV, au)
	a = m.M
	c = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		goto bX
	}
	goto bU
bV:
	m.StepsLeft = c - 1
	Fn5130(m)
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
func Fn9712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn5245(m, b)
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
	cM = *(*int32)(unsafe.Add(a, _consts[10]))
	az = cM
	goto aH
aI:
	bn = 0
	m.StepsLeft = c - 1
	Fn5099(m, az, 25292027, bn)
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
	Fn9598(m, H)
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
	Fn5243(m, H)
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
	dB = Fn9645(m, b)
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
	dH = Fn7699(m, I, 5, 25251021, 3377)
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
	dL = Fn4661(m, b, P)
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
	dO = Fn9644(m, b, h)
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
	dV = Fn9668(m, V, G, ao, h)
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
	d7 = Fn9668(m, K, S, ap, h)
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
	Fn9713(m, b, ad, ab, aa, 0, ac)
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
	ez = Fn4656(m, ae, bS)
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
	eF = Fn4656(m, ar, aT)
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
	eU = *(*int32)(unsafe.Add(a, _consts[86]))
	at = eU
	goto at
au:
	m.StepsLeft = c - 1
	Fn5099(m, at, 25284951, g)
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
	eZ = *(*int32)(unsafe.Add(a, _consts[86]))
	bc = eZ
	bd = g + 16
	goto ay
az:
	m.StepsLeft = c - 1
	Fn5099(m, bc, 25250352, bd)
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
func Fn10470(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, c8, c9, da, db, dc, w, dd, de, df, dg, dh, di, dj, dk, dl int32
	var c, an, bJ, aV, bK, q, x, p, r, dm, dn, do, dp, dq, dr, ds int32
	var e, dt, bL, aW, aX, t, du, bM, U, dv, dw, dx, dy, dz, V, dA int32
	var dB, dC, dD, dE, y, W, X, bN, bO, dF, dG, dH, dI, dJ, dK, dL int32
	var ao, dM, dN, bP, N, Y, dO, dP, bQ, bR, aY, Z, aa, dQ, ap, aZ int32
	var a0, dR, bS, dS, dT, bT, dU, bU, dV, aq, dW, ab, ac, ad, dX, bV int32
	var dY, dZ, bW, bX, bY, d0, d1, d2, a1, d3, d4, d5, a2, a3, a4, a5 int32
	var d6, d7, d8, d9, ea, eb, ae, ec, ed, ee, bZ, ef, d, eg, b0, ar int32
	var F, eh, O, ei, ej, ek, b1, el, a6, em, a7, en, eo, ep, a8, eq int32
	var a9, er, es, et, b2, as, eu, ev, at, ew, b3, au, z, ex, b4, ey int32
	var b5, b6, ba, ez, eA, eB, av, eC, b7, aw, eD, b8, bb, b9, P, G int32
	var H, eE, eF, eG, eH, bc, eI, bd, eJ, eK, eL, be, eM, bf, eN, eO int32
	var eP, ca, af, I, s, eQ, ax, eR, bg, eS, eT, eU, eV, eW, cb, eX int32
	var eY, ay, cc, eZ, e0, e1, e2, e3, e4, e5, cd, e6, ce, J, cf, e7 int32
	var e8, e9, cg, fa, fb, bh, fc, ch, fd, fe, ff, fg, fh, fi, fj, ci int32
	var fk, fl, fm, cj, fn, ck, fo, fp, az, fq, cl, fr, fs, ft, fu, fv int32
	var cm, fw, fx, aA, cn, fy, bi, fz, fA, fB, fC, fD, fE, fF, fG, co int32
	var fH, fI, bj, fJ, cp, fK, fL, bk, fM, fN, fO, fP, fQ, fR, cq, fS int32
	var fT, fU, cr, fV, K, fW, fX, ag, fY, fZ, f0, aB, f1, cs, f2, f3 int32
	var f4, f5, f6, f7, f8, ah, f9, ga, gb, gc, gd, ge, gf, ct, gg, gh int32
	var gi, cu, cv, bl, gj, cw, bm, gk, gl, cx, gm, gn, gp, gq, gr, gs int32
	var cy, gt, gu, gv, gw, gx, cz, gy, u, gz, cA, gA, gB, cB, gC, gD int32
	var L, A, v, gE, cC, gF, gG, gH, gI, gJ, cD, gK, gL, aC, cE, gM int32
	var bn, gN, gO, gP, gQ, gR, gS, gT, gU, cF, gV, gW, bo, gX, cG, gY int32
	var gZ, bp, g0, g1, g2, g3, g4, g5, cH, g6, g7, g8, cI, g9, B, ha int32
	var cJ, hb, ai, hc, hd, he, hf, hg, aj, hh, hi, hj, hk, hl, ak, Q int32
	var cK, cL, bq, hm, hn, ho, hp, hq, hr, hs, aD, ht, hu, cM, hv, hw int32
	var br, E, hx, aE, hy, cN, hz, hA, aF, hB, hC, aG, hD, hE, cO, hF int32
	var bs, hG, hH, hI, bt, bu, bv, hJ, cP, hK, hL, hM, bw, bx, by, bz int32
	var bA, hN, hO, hP, hQ, hR, hS, al, hT, hU, hV, hW, hX, aH, hY, hZ int32
	var h0, h1, h2, aI, h3, h4, h5, h6, aJ, bB, bC, cQ, h7, h8, h9, ia int32
	var ib, ic, id, cR, ie, ig, ih, bD, bE, ii, cS, ij, ik, cT, il, im int32
	var in, io, ip, iq, ir, aK, is, it, iu, cU, iv, bF, iw, am, ix, iy int32
	var aL, R, S, iz, iA, iB, T, iC, iD, aM, iE, iF, iG, cV, cW, cX int32
	var bG, cY, cZ, iH, bH, aN, aO, aP, aQ, aR, aS, aT, iI, iJ, aU, iK int32
	var iL, iM, c0, c1, c2, c3, c4, c5, c6, c7, iN, iO, iP, bI, iQ, iR int32
	var iS, f, g, h, i, j, k, l, n, o, iT, iU, iV, iW, iX, iY int32
	var C, iZ, i0, i1 int32
	var i2 int64
	_ = hK
	D = 0
	c8 = m.G1
	if c8 == 2 {
		goto t
	}
	c = l0
	an = l1
	bJ = D
	aV = D
	bK = D
	q = D
	x = D
	p = D
	r = D
u:
	dm = m.G1
	if dm == 2 {
		goto v
	}
	e = D
w:
	dt = m.G1
	if dt == 0 {
		goto x
	}
	aX = bJ
	t = bK
y:
	du = m.G1
	bM = 0
	if base.B2i32(du == bM)|base.B2i32(e == bM) != 0 {
		goto z
	}
	d = an
A:
	eg = m.G1
	if eg == 0 {
		goto B
	}
	ar = aX
	F = aV
C:
	eh = m.G1
	if eh == 0 {
		goto D
	}
	O = ar
E:
	ei = m.G1
	if ei == 0 {
		goto F
	}
G:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 1) != 0 {
		goto H
	}
	a6 = O
I:
	em = m.G1
	if em == 0 {
		as = a6
		goto c
	}
	a7 = a6
J:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 2) != 0 {
		goto K
	}
	a8 = a7
L:
	eq = m.G1
	if eq == 0 {
		as = a8
		goto c
	}
	a9 = a8
M:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
	b2 = a9
O:
	as = b2
c:
	eu = m.G1
	if eu == 0 {
		goto P
	}
	at = as
Q:
	ew = m.G1
	if ew == 0 {
		goto R
	}
	au = at
	z = F
S:
	ex = m.G1
	if ex == 0 {
		goto T
	}
	ba = au
U:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
	av = ba
W:
	eC = m.G1
	if av != 0 {
		goto X
	}
	b7 = 1
Y:
	if b7 == 0 {
		af = av
		I = z
		s = x
		goto b
	}
	aw = av
d:
	eD = m.G1
	if eD == 0 {
		goto Z
	}
	P = aw
	G = z
	H = x
aa:
	eE = m.G1
	if eE == 0 {
		goto ab
	}
ac:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(e == 5) != 0 {
		goto ad
	}
	bc = P
ae:
	eI = m.G1
	if eI == 0 {
		af = bc
		I = G
		s = H
		goto b
	}
	bd = bc
af:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(e == 6) != 0 {
		goto ag
	}
	be = bd
ah:
	eM = m.G1
	if eM == 0 {
		af = be
		I = G
		s = H
		goto b
	}
	bf = be
ai:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 7) != 0 {
		goto aj
	}
	ca = bf
ak:
	af = ca
	I = G
	s = H
b:
	eQ = m.G1
	if eQ != 0 {
		goto al
	}
	ax = t + 28
am:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
	ck = ax
ao:
	fo = m.G1
	if fo == 0 {
		goto ap
	}
	az = ck
aq:
	fq = m.G1
	if base.B2i32(fq == 0)|base.B2i32(e == 9) != 0 {
		goto ar
	}
	K = I
as:
	fW = m.G1
	if fW == 0 {
		goto at
	}
	ag = az
au:
	fY = m.G1
	if fY == 0 {
		goto av
	}
	aB = ag
aw:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
	u = K
ay:
	gz = m.G1
	if gz == 0 {
		goto az
	}
	L = aB
	A = q
	v = r
aA:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(e == 11) != 0 {
		goto aB
	}
	B = p
aC:
	ha = m.G1
	if v != 0 {
		goto aD
	}
	cJ = 1
aE:
	if cJ != 0 {
		goto aF
	}
	am = d
aG:
	ix = m.G1
	if ix == 0 {
		goto aH
	}
	aL = am
	R = L
	S = s
aI:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(e == 14) != 0 {
		goto aJ
	}
	T = aL
aK:
	iC = m.G1
	if iC == 0 {
		goto aL
	}
	aM = c
aM:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(e == 15) != 0 {
		goto aN
	}
aO:
	iG = m.G1
	if iG == 0 {
		goto aP
	}
	cW = aM
aQ:
	cX = cW
	bG = T
	cY = R
	cZ = S
aR:
	iH = m.G1
	if iH == 0 {
		goto aS
	}
	bH = cX
	aN = bG
	aO = cY
	aP = u
	aQ = A
	aR = cZ
	aS = B
	aT = v
h:
	iI = m.G1
	if iI == 0 {
		goto aT
	}
	aU = bH
aU:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(e == 16) != 0 {
		goto aV
	}
aW:
	iM = m.G1
	if iM == 0 {
		goto aX
	}
	c0 = aU
	c1 = aN
	c2 = aO
	c3 = aP
	c4 = aQ
	c5 = aR
	c6 = aS
	c7 = aT
aY:
	iN = m.G1
	if iN == 0 {
		goto aZ
	}
	bI = c0
a0:
	iQ = m.G1
	if base.B2i32(iQ == 0)|base.B2i32(e == 17) != 0 {
		goto a1
	}
a2:
	iS = m.G1
	if iS == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 36
	dc = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(w)))
	de = *(*int32)(unsafe.Add(a, uint32(w)+8))
	df = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dg = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(w)+20))
	di = *(*int32)(unsafe.Add(a, uint32(w)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(w)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(w)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = dd
	an = dl
	bJ = de
	aV = df
	bK = dg
	q = dh
	x = di
	p = dk
	r = dj
	goto u
a:
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = o
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 4
	iY = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+32)) = l
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 36
	m.StepsLeft = b
	return 0
v:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	e = ds
	goto w
x:
	bL = m.G0
	aW = bL - 32
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+28)) = an
	aX = bL
	t = aW
	goto y
z:
	U = 0
	dv = m.G1
	if dv == 2 {
		goto a4
	}
	y = c
	W = U
	X = U
	bN = U
	bO = U
a5:
	dF = m.G1
	if dF == 2 {
		goto a6
	}
	ao = U
a7:
	dM = m.G1
	if dM == 0 {
		goto a8
	}
	N = bN
	Y = bO
a9:
	dO = m.G1
	if dO == 0 {
		goto ba
	}
	aY = W
	Z = X
	aa = N
bb:
	dQ = m.G1
	if dQ == 0 {
		goto bc
	}
	a0 = aY
bd:
	dR = m.G1
	bS = 0
	if base.B2i32(dR == bS)|base.B2i32(ao == bS) != 0 {
		goto be
	}
bf:
	dT = m.G1
	if dT == 0 {
		goto bg
	}
	bT = a0
bh:
	dU = m.G1
	if dU == 0 {
		goto bi
	}
	ab = bT
	ac = Z
	ad = aa
e:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(ao == 1) != 0 {
		goto bj
	}
bk:
	dZ = m.G1
	if dZ == 0 {
		goto bl
	}
	bW = ab
	bX = ac
	bY = ad
bm:
	d0 = m.G1
	if d0 == 0 {
		goto bn
	}
	a1 = bW
bo:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(ao == 2) != 0 {
		goto bp
	}
bq:
	d5 = m.G1
	if d5 == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ef = m.G1
	if ef == 1 {
		f = c
		g = an
		h = aX
		i = aV
		j = q
		k = x
		l = p
		n = r
		o = 0
		goto a
	}
	d = bZ
	goto A
a4:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 20
	dz = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(V)))
	dB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(V)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(V)+16))
	y = dA
	W = dB
	X = dE
	bN = dC
	bO = dD
	goto a5
f:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = a5
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = a3
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 20
	bZ = 0
	goto i
a6:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	ao = dL
	goto a7
a8:
	dN = m.G0
	bP = dN - 16
	m.G0 = bP
	N = base.B2i32(y == 0)
	Y = bP
	goto a9
ba:
	if N != 0 {
		ab = W
		ac = X
		ad = N
		goto e
	}
	if y&3 != 0 {
		ab = W
		ac = X
		ad = N
		goto e
	}
	dP = *(*int32)(unsafe.Add(a, uint32(y)))
	if dP&31 != 12 {
		ab = W
		ac = X
		ad = N
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(y+16)))
	bR = bQ & -2
	aY = bR
	Z = bQ
	aa = bR
	goto bb
bc:
	ap = aY
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap == 27878816 {
		bT = ap
		goto bh
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ap+52)))
	if aZ != 0 {
		ap = aZ
		goto bs
	}
	a0 = aZ
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5139(m, aa, 27878816)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		a2 = a0
		a3 = Z
		a4 = aa
		a5 = 0
		goto f
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	bU = y + 20
	if Z&1 == 0 {
		goto bt
	}
	aq = bU
bu:
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(aq+28))))
	if dW&14336 == 6144 {
		bW = aq
		bX = Z
		bY = aa
		goto bm
	}
	m.G0 = Y + 16
	bZ = aq
	goto i
bt:
	dV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aq = dV
	goto bu
bj:
	m.StepsLeft = b - 1
	Fn5140(m, y, 25267674)
	a = m.M
	b = m.StepsLeft
	bV = 1
	dY = m.G1
	if dY == bV {
		a2 = ab
		a3 = ac
		a4 = ad
		a5 = bV
		goto f
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	d1 = *(*int32)(unsafe.Add(a, _consts[61]))
	m.StepsLeft = b - 1
	d2 = Fn7656(m, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y))) = d2
	a1 = d1
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn5099(m, a1, 25387154, Y)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		a2 = a1
		a3 = bX
		a4 = bY
		a5 = 2
		goto f
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(d+28))))
	ar = b0 & 16384
	F = b0
	goto C
D:
	if ar != 0 {
		as = ar
		goto c
	}
	O = int32(uint32(F)>>11)&7 - 1
	goto E
F:
	switch O {
	case 0:
	case 1:
		a7 = O
		goto J
	default:
		a9 = O
		goto M
	}
	goto G
H:
	m.StepsLeft = b - 1
	ek = Fn10403(m, c)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	el = m.G1
	if el == b1 {
		f = c
		g = d
		h = O
		i = F
		j = q
		k = x
		l = p
		n = r
		o = b1
		goto a
	}
	a6 = ek
	goto I
K:
	m.StepsLeft = b - 1
	eo = Fn10421(m, c)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		f = c
		g = d
		h = a7
		i = F
		j = q
		k = x
		l = p
		n = r
		o = 2
		goto a
	}
	a8 = eo
	goto L
N:
	m.StepsLeft = b - 1
	es = Fn10422(m, c)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		f = c
		g = d
		h = a9
		i = F
		j = q
		k = x
		l = p
		n = r
		o = 3
		goto a
	}
	b2 = es
	goto O
P:
	ev = int32(*(*uint16)(unsafe.Add(a, uint32(d+24))))
	at = ev & 511
	goto Q
R:
	if at != 0 {
		af = at
		I = F
		s = x
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	au = base.B2i32(b3 == 2)
	z = b3
	goto S
T:
	if au != 0 {
		aw = au
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[87]))
	ey = base.B2i32(z == b4)
	if z == b4 {
		aw = ey
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[88]))
	b6 = base.B2i32(z == b5)
	if z == b5 {
		aw = b6
		goto d
	}
	ba = b6
	goto U
V:
	m.StepsLeft = b - 1
	eA = Fn10485(m, z, c)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		f = c
		g = d
		h = ba
		i = z
		j = q
		k = x
		l = p
		n = r
		o = 4
		goto a
	}
	av = eA
	goto W
X:
	b7 = eC
	goto Y
Z:
	b8 = d + 28
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	b9 = bb & 49151
	*(*uint16)(unsafe.Add(a, uint32(b8))) = uint16(b9)
	P = int32(uint32(bb)>>11)&7 - 1
	G = bb
	H = b9
	goto aa
ab:
	switch P {
	case 0:
	case 1:
		bd = P
		goto af
	default:
		bf = P
		goto ai
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	eG = Fn10403(m, c)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		f = c
		g = d
		h = P
		i = G
		j = q
		k = H
		l = p
		n = r
		o = 5
		goto a
	}
	bc = eG
	goto ae
ag:
	m.StepsLeft = b - 1
	eK = Fn10421(m, c)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		f = c
		g = d
		h = bd
		i = G
		j = q
		k = H
		l = p
		n = r
		o = 6
		goto a
	}
	be = eK
	goto ah
aj:
	m.StepsLeft = b - 1
	eO = Fn10422(m, c)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		f = c
		g = d
		h = bf
		i = G
		j = q
		k = H
		l = p
		n = r
		o = 7
		goto a
	}
	ca = eO
	goto ak
al:
	ax = af
	goto am
an:
	bg = 0
	eS = m.G1
	if eS == 2 {
		goto bv
	}
	ay = ax
	cc = bg
bw:
	eZ = m.G1
	if eZ == 2 {
		goto bx
	}
	cd = bg
by:
	e6 = m.G1
	if e6 == 0 {
		goto bz
	}
	J = cc
	cf = bg
bA:
	e7 = m.G1
	if e7 == 0 {
		goto bB
	}
bC:
	e9 = m.G1
	cg = 0
	if base.B2i32(e9 == cg)|base.B2i32(cd == cg) != 0 {
		goto bD
	}
	bh = J
bE:
	fc = m.G1
	if fc == 0 {
		goto bF
	}
bG:
	ch = bh
bH:
	fd = m.G1
	if fd == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fn = m.G1
	if fn == 1 {
		f = c
		g = d
		h = ax
		i = I
		j = q
		k = s
		l = p
		n = r
		o = 8
		goto a
	}
	ck = cj
	goto ao
bv:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 8
	eW = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(cb)))
	eY = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	ay = eX
	cc = eY
	goto bw
bJ:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ay
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = J
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 8
	cj = 0
	goto j
bx:
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 - 4
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	cd = e5
	goto by
bz:
	ce = *(*int32)(unsafe.Add(a, uint32(ay)))
	J = ce
	cf = base.B2i32(ce == 0)
	goto bA
bB:
	if cf != 0 {
		goto k
	}
	if J&3 != 0 {
		goto k
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if e8&31 == 5 {
		ch = J
		goto bH
	}
k:
	goto bC
bD:
	m.StepsLeft = b - 1
	fa = Fn7699(m, J, 5, 25251021, 3377)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		goto bJ
	}
	bh = fa
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bh
	goto bG
bI:
	cj = ch
	goto j
ap:
	fp = *(*int32)(unsafe.Add(a, uint32(t)+28))
	az = fp
	goto aq
ar:
	cl = 0
	fr = m.G1
	if fr == 2 {
		goto bK
	}
	aA = az
	cn = cl
bL:
	fy = m.G1
	if fy != 0 {
		goto bM
	}
	bi = 0
bN:
	fz = m.G1
	fA = m.G1
	if fA == 2 {
		goto bO
	}
	co = cl
bP:
	if base.B2i32(fz == 0)|base.B2i32(co == 0) != 0 {
		goto bQ
	}
	bj = aA
bR:
	fJ = m.G1
	if fJ == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fV = m.G1
	if fV == 1 {
		f = c
		g = d
		h = az
		i = I
		j = q
		k = s
		l = p
		n = r
		o = 9
		goto a
	}
	K = cr
	goto as
bT:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = 0
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aA
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = bi
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 8
	cr = 0
	goto l
bK:
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu - 8
	fv = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(fv)))
	fw = *(*int32)(unsafe.Add(a, uint32(cm)))
	fx = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	aA = fw
	cn = fx
	goto bL
bM:
	bi = cn
	goto bN
bO:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	co = fG
	goto bP
bQ:
	m.StepsLeft = b - 1
	fH = Fn4623(m, aA)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		goto bT
	}
	bj = fH
	goto bR
bS:
	if bj < 0 {
		bk = bi
		goto m
	}
	cp = bj & 16777215
	fK = *(*int32)(unsafe.Add(a, _consts[54]))
	if fK <= cp {
		bk = 0
		goto m
	}
	fL = *(*int32)(unsafe.Add(a, uint32(cp<<4)+uint32(_consts[55])))
	bk = fL
m:
	cr = bk
	goto l
at:
	fX = *(*int32)(unsafe.Add(a, uint32(K+12)))
	ag = base.B2i32(fX != 1)
	goto au
av:
	if ag != 0 {
		bH = c
		aN = d
		aO = ag
		aP = K
		aQ = q
		aR = s
		aS = p
		aT = r
		goto h
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(K+71))))
	if fZ&1 != 0 {
		bH = c
		aN = d
		aO = ag
		aP = K
		aQ = q
		aR = s
		aS = p
		aT = r
		goto h
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(t)+28))
	aB = f0
	goto aw
ax:
	cs = 0
	f2 = m.G1
	if f2 == 2 {
		goto bU
	}
	ah = aB
bV:
	f9 = m.G1
	if f9 == 2 {
		goto bW
	}
	ct = cs
bX:
	gg = m.G1
	gh = m.G1
	if gh != 0 {
		goto bY
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	cu = gi & 8
bZ:
	if cu != 0 {
		goto b0
	}
	cv = 1
b1:
	bl = 0
	gj = m.G1
	if base.B2i32(gj == bl)|base.B2i32(ct == bl) != 0 {
		goto b2
	}
	cw = bl
b3:
	if cw != 0 {
		goto b4
	}
	cx = ah
b5:
	gm = m.G1
	if gm == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gy = m.G1
	if gy == 1 {
		f = c
		g = d
		h = aB
		i = K
		j = q
		k = s
		l = p
		n = r
		o = 10
		goto a
	}
	u = cz
	goto ay
bU:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	ah = f8
	goto bV
b7:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = bm
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	cy = 4
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + cy
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = ah
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + cy
	cz = 0
	goto n
bW:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	ct = gf
	goto bX
bY:
	cu = cs
	goto bZ
b0:
	cv = gg
	goto b1
b2:
	cw = cv
	goto b3
b4:
	bm = 0
	m.StepsLeft = b - 1
	gk = Fn9561(m, bm, ah, bm)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		goto b7
	}
	cx = gk
	goto b5
b6:
	cz = cx
	goto n
az:
	cA = u + 16
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if gA&32 != 0 {
		goto b8
	}
	cB = cA
b9:
	gC = *(*int32)(unsafe.Add(a, uint32(u+12)))
	gD = *(*int32)(unsafe.Add(a, uint32(t)+28))
	L = gD
	A = cB
	v = gC
	goto aA
b8:
	gB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = gB
	goto b9
aB:
	cC = 0
	gF = m.G1
	if gF == 2 {
		goto ca
	}
	aC = L
	cE = cC
cb:
	gM = m.G1
	if gM != 0 {
		goto cc
	}
	bn = 0
cd:
	gN = m.G1
	gO = m.G1
	if gO == 2 {
		goto ce
	}
	cF = cC
cf:
	if base.B2i32(gN == 0)|base.B2i32(cF == 0) != 0 {
		goto cg
	}
	bo = aC
ch:
	gX = m.G1
	if gX == 0 {
		goto ci
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g9 = m.G1
	if g9 == 1 {
		f = c
		g = d
		h = L
		i = u
		j = A
		k = s
		l = p
		n = v
		o = 11
		goto a
	}
	B = cI
	goto aC
cj:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = 0
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aC
	*(*int32)(unsafe.Add(a, uint32(cH)+4)) = bn
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 8
	cI = 0
	goto o
ca:
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI - 8
	gJ = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(gJ)))
	gK = *(*int32)(unsafe.Add(a, uint32(cD)))
	gL = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	aC = gK
	cE = gL
	goto cb
cc:
	bn = cE
	goto cd
ce:
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR - 4
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	cF = gU
	goto cf
cg:
	m.StepsLeft = b - 1
	gV = Fn4623(m, aC)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		goto cj
	}
	bo = gV
	goto ch
ci:
	if bo < 0 {
		bp = bn
		goto p
	}
	cG = bo & 16777215
	gY = *(*int32)(unsafe.Add(a, _consts[54]))
	if gY <= cG {
		bp = 0
		goto p
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(cG<<4)+uint32(_consts[55])))
	bp = gZ
p:
	cI = bp
	goto o
aD:
	cJ = ha
	goto aE
aF:
	hb = m.G1
	if base.B2i32(hb == 0)|base.B2i32(e == 12) != 0 {
		goto ck
	}
cl:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(e == 13) != 0 {
		goto cm
	}
	bF = d
cn:
	iw = m.G1
	if iw == 0 {
		cX = c
		bG = bF
		cY = L
		cZ = s
		goto aR
	}
	am = bF
	goto aG
ck:
	ai = 0
	hc = m.G1
	if hc == 2 {
		goto co
	}
	ak = 25249890
	Q = ai
	cK = ai
	cL = ai
	bq = ai
cp:
	hm = m.G1
	if hm == 2 {
		goto cq
	}
	aD = ai
cr:
	ht = m.G1
	if ht == 0 {
		goto cs
	}
	br = cK
	E = cL
ct:
	hx = m.G1
	if hx == 0 {
		goto cu
	}
	aE = br
cv:
	hy = m.G1
	cN = 0
	if base.B2i32(hy == cN)|base.B2i32(aD == cN) != 0 {
		goto cw
	}
	aF = aE
cx:
	hB = m.G1
	if hB == 0 {
		goto cy
	}
	aG = bq
cz:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(aD == 1) != 0 {
		goto cA
	}
	bs = Q
cB:
	hG = m.G1
	if hG == 0 {
		goto cC
	}
	bt = ak
	bu = bs
	bv = aF
cD:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(aD == 2) != 0 {
		goto cE
	}
q:
	hM = m.G1
	if hM == 0 {
		goto cF
	}
r:
	hW = m.G1
	if hW == 1 {
		f = c
		g = d
		h = L
		i = u
		j = A
		k = s
		l = B
		n = v
		o = 12
		goto a
	}
	goto cl
co:
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf - 20
	hg = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(hg)))
	hh = *(*int32)(unsafe.Add(a, uint32(aj)))
	hi = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	hl = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ak = hh
	Q = hl
	cK = hi
	cL = hj
	bq = hk
	goto cp
g:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = bA
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(al))) = bw
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(al)+16)) = bz
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 20
	goto r
cq:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	aD = hs
	goto cr
cs:
	hu = m.G0
	cM = hu - 16
	m.G0 = cM
	m.StepsLeft = b - 1
	hv = Fn11057(m)
	a = m.M
	b = m.StepsLeft
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	br = base.B2i32(hw&-3 == 0)
	E = cM
	goto ct
cu:
	if br != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Q
	aE = E + 8
	goto cv
cw:
	m.StepsLeft = b - 1
	hz = Fn11179(m, aE)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		bw = ak
		bx = Q
		by = aE
		bz = bq
		bA = 0
		goto g
	}
	aF = hz
	goto cx
cy:
	hC = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aG = hC
	goto cz
cA:
	m.StepsLeft = b - 1
	hE = Fn5107(m, 0, aF, aG, ak, Q)
	a = m.M
	b = m.StepsLeft
	cO = 1
	hF = m.G1
	if hF == cO {
		bw = ak
		bx = Q
		by = aF
		bz = aG
		bA = cO
		goto g
	}
	bs = hE
	goto cB
cC:
	hH = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bs
	hI = *(*int32)(unsafe.Add(a, _consts[90]))
	bt = hH
	bu = hI
	bv = E + 12
	goto cD
cE:
	cP = 1
	m.StepsLeft = b - 1
	hK = Fn11034(m, bt, bu, cP, bv)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == cP {
		bw = bt
		bx = bu
		by = bv
		bz = aG
		bA = 2
		goto g
	}
	goto q
cF:
	m.G0 = E + 16
	goto r
cm:
	aH = 0
	hY = m.G1
	if hY == 2 {
		goto cG
	}
	aJ = aH
	bB = aH
	bC = B
	cQ = aH
cH:
	h7 = m.G1
	if h7 == 2 {
		goto cI
	}
	cR = aH
cJ:
	ie = m.G1
	if ie == 0 {
		goto cK
	}
	bD = bC
	bE = cQ
cL:
	ii = m.G1
	cS = 0
	if base.B2i32(ii == cS)|base.B2i32(cR == cS) != 0 {
		goto cM
	}
	cT = aJ
cN:
	il = m.G1
	if il == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	iv = m.G1
	if iv == 1 {
		f = c
		g = d
		h = L
		i = u
		j = A
		k = s
		l = B
		n = v
		o = 13
		goto a
	}
	bF = cU
	goto cn
cG:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 16
	h2 = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	h4 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	aJ = h3
	bB = h4
	bC = h5
	cQ = h6
	goto cH
cP:
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(in))) = 0
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 4
	ir = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = bE
	is = m.G2
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(is))) = iu + 16
	cU = 0
	goto s
cI:
	h8 = m.G2
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(h8))) = ia - 4
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	cR = id
	goto cJ
cK:
	ig = *(*int32)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	ih = Fn4619(m, bC)
	a = m.M
	b = m.StepsLeft
	bD = ih
	bE = ig
	goto cL
cM:
	m.StepsLeft = b - 1
	ij = Fn9585(m, bE, aJ, bB, bD)
	a = m.M
	b = m.StepsLeft
	ik = m.G1
	if ik == 1 {
		goto cP
	}
	cT = ij
	goto cN
cO:
	cU = cT
	goto s
aH:
	iy = int32(*(*uint16)(unsafe.Add(a, uint32(am+28))))
	i2 = *(*int64)(unsafe.Add(a, uint32(am)))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = i2
	aL = base.B2i32(iy&14336 == 2048)
	R = t + 16
	S = am + 8
	goto aI
aJ:
	m.StepsLeft = b - 1
	iA = Fn10490(m, A, v, B, c, S, R, aL)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		f = c
		g = aL
		h = R
		i = u
		j = A
		k = S
		l = B
		n = v
		o = 14
		goto a
	}
	T = iA
	goto aK
aL:
	iD = *(*int32)(unsafe.Add(a, uint32(t)+28))
	aM = iD
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn9614(m, aM, u)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		f = aM
		g = T
		h = R
		i = u
		j = A
		k = S
		l = B
		n = v
		o = 15
		goto a
	}
	goto aO
aP:
	cV = base.B2i32(T == 0)
	if T == 0 {
		c0 = cV
		c1 = T
		c2 = R
		c3 = u
		c4 = A
		c5 = S
		c6 = B
		c7 = v
		goto aY
	}
	cW = cV
	goto aQ
aS:
	m.G0 = t + 32
	m.StepsLeft = b
	return bG
aT:
	iJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = iJ
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5099(m, aU, 25252366, 0)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		f = aU
		g = aN
		h = aO
		i = aP
		j = aQ
		k = aR
		l = aS
		n = aT
		o = 16
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	iO = *(*int32)(unsafe.Add(a, uint32(t)+28))
	*(*int32)(unsafe.Add(a, uint32(t))) = iO
	iP = *(*int32)(unsafe.Add(a, _consts[0]))
	bI = iP
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5099(m, bI, 25387572, t)
	a = m.M
	b = m.StepsLeft
	iR = m.G1
	if iR == 1 {
		f = bI
		g = c1
		h = c2
		i = c3
		j = c4
		k = c5
		l = c6
		n = c7
		o = 17
		goto a
	}
	goto a2
a3:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, eX, eY, eZ, e0, e1, w, e2, e3, e4, e5, e6, e7, e8, e9, fa int32
	var as, cq, cr, cs, ct, cu, cv, cw, cx, fb, fc, fd, fe, ff, fg, fh int32
	var e, fi, fj, cy, bD, z, fk, cz, u, G, Z, at, cA, f, d, c int32
	var fl, au, fm, cB, fn, fo, bE, fp, g, fq, cC, cD, cE, fr, cF, fs int32
	var A, r, ft, fu, cG, fv, H, fw, av, fx, cH, fy, aw, cI, ax, bF int32
	var fz, ay, fA, fB, fC, fD, fE, az, fF, fG, fH, fI, B, N, aa, cJ int32
	var fJ, fK, fL, fM, fN, fO, fP, bG, fQ, O, fR, fS, cK, cL, cM, aA int32
	var aB, fT, bH, cN, fU, cO, fV, fW, fX, cP, fY, cQ, aC, aD, fZ, f0 int32
	var bI, f1, cR, f2, f3, cS, cT, cU, cV, f4, f5, f6, f7, f8, f9, aE int32
	var ga, gb, gc, cW, gd, v, ge, gf, aF, gg, aG, gh, gi, gj, gk, gl int32
	var aH, gm, gn, gp, gq, C, P, ab, cX, gr, gs, gt, gu, gv, gw, gx int32
	var bJ, gy, Q, gz, gA, cY, cZ, c0, aI, aJ, gB, bK, c1, gC, c2, gD int32
	var gE, gF, c3, gG, c4, aK, aL, gH, gI, bL, gJ, c5, gK, gL, c6, c7 int32
	var c8, c9, gM, gN, gO, gP, gQ, gR, aM, gS, gT, gU, da, gV, D, gW int32
	var gX, gY, R, gZ, g0, aN, g1, ac, g2, g3, g4, g5, g6, ad, g7, g8 int32
	var g9, ha, E, ae, db, dc, hb, hc, hd, he, hf, hg, hh, bM, hi, hj int32
	var bN, dd, bO, S, bP, hk, hl, de, df, dg, aO, aP, hm, bQ, dh, hn int32
	var di, ho, hp, hq, dj, hr, dk, dl, aQ, aR, hs, dm, ht, hu, dn, do int32
	var dp, hv, hw, hx, hy, hz, hA, af, hB, hC, hD, dq, hE, aS, hF, hG int32
	var hH, dr, aT, I, T, hI, ds, aU, hJ, dt, hK, hL, hM, hN, hO, du int32
	var hP, hQ, aV, dv, hR, hS, hT, hU, hV, hW, hX, dw, hY, hZ, aW, aX int32
	var h0, dx, h1, h2, dy, h3, h4, h5, h6, h7, h8, h9, dz, ia, ib, ic int32
	var dA, id, bR, ie, aY, ig, bS, ih, ii, ij, ik, il, bT, im, in, io int32
	var ag, dB, dC, ip, iq, ir, is, it, iu, iv, dD, iw, dE, ix, aZ, a0 int32
	var iy, dF, bU, iz, iA, J, iB, bV, dG, iC, dH, dI, iD, iE, iF, iG int32
	var iH, iI, bW, iJ, iK, iL, dJ, iM, a1, iN, dK, iO, iP, iQ, iR, iS int32
	var dL, iT, iU, a2, dM, iV, iW, iX, iY, iZ, i0, i1, dN, i2, i3, a3 int32
	var a4, i4, dO, i5, i6, dP, i7, i8, i9, ja, jb, jc, jd, dQ, je, jf int32
	var jg, dR, jh, bX, ji, a5, bY, bZ, jj, dS, jk, dT, dU, a6, ah, F int32
	var s, jl, jm, ai, dV, jn, U, jo, jp, jq, jr, js, aj, jt, ju, jv int32
	var jw, jx, dW, dX, dY, b0, a7, jy, jz, jA, jB, jC, jD, jE, a8, jF int32
	var jG, dZ, jH, jI, ak, a9, ba, jJ, d0, jK, d1, jL, jM, b1, jN, bb int32
	var jO, d2, bc, jP, jQ, d3, jR, al, jS, d4, d5, b2, b3, jT, jU, jV int32
	var d6, jW, d7, jX, b4, b5, b6, b7, jY, jZ, j0, j1, j2, j3, am, j4 int32
	var j5, j6, d8, j7, b8, j8, d9, j9, ea, bd, V, ka, eb, be, kb, ec int32
	var kc, kd, ke, kf, kg, ed, kh, ki, bf, ee, kj, kk, kl, km, kn, ko int32
	var kp, ef, kq, kr, bg, bh, ks, eg, kt, ku, eh, kv, kw, kx, ky, kz int32
	var kA, kB, ei, kC, kD, kE, ej, kF, b9, kG, bi, kH, ca, kI, kJ, kK int32
	var kL, kM, cb, kN, kO, kP, an, ek, el, kQ, kR, kS, kT, kU, kV, kW int32
	var em, kX, en, kY, bj, bk, kZ, eo, cc, k0, k1, K, k2, cd, ep, k3 int32
	var eq, er, k4, k5, k6, k7, k8, k9, ce, la, lb, lc, es, ld, bl, le int32
	var et, lf, lg, lh, li, lj, eu, lk, ll, bm, ev, lm, ln, lo, lp, lq int32
	var lr, ls, ew, lt, lu, bn, bo, lv, ex, lw, lx, ey, ly, lz, lA, lB int32
	var lC, lD, lE, ez, lF, lG, lH, eA, lI, cf, lJ, t, bp, bq, ao, lK int32
	var lL, cg, lM, eB, ch, eC, br, ci, lN, cj, lO, lP, lQ, lR, lS, eD int32
	var lT, lU, eE, eF, lV, lW, lX, lY, lZ, l4, l5, eG, l6, l7, eH, l8 int32
	var bs, bt, l9, ma, eI, bu, mb, eJ, mc, md, eK, ck, me, mf, mg, mh int32
	var mi, mj, mk, eL, ml, mm, mn, eM, mo, x, mp, mq, eN, mr, eO, W int32
	var bv, ms, cl, mt, mu, bw, ap, aq, mv, mw, mx, eP, my, mz, eQ, bx int32
	var X, by, eR, mA, eS, cm, cn, co, bz, mB, cp, eT, eU, bA, mC, eV int32
	var Y, mD, h, i, j, k, l, n, o, p, q, mE, mF, mG, mH, mI int32
	var mJ, y, mK, mL, mM int32
	var mN, mO, mP, ar, mQ, bB, mR, bC, eW int64
	L = 0
	eX = m.G1
	if eX == 2 {
		goto C
	}
	as = l0
	cq = l1
	cr = l2
	cs = l3
	ct = L
	cu = L
	cv = L
	cw = L
	cx = L
D:
	fb = m.G1
	if fb == 2 {
		goto E
	}
	e = L
F:
	fi = m.G1
	if fi == 0 {
		goto G
	}
	bD = ct
	z = cv
H:
	fk = m.G1
	if bD != 0 {
		goto I
	}
	cz = 1
J:
	if cz == 0 {
		bA = as
		goto c
	}
	u = as
	G = cq
	Z = cr
	at = cs
	cA = bD
	f = cu
	d = cw
	c = cx
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = m.G1
	if fl != 0 {
		goto L
	}
	au = z + 12
M:
	fm = m.G1
	cB = 0
	if base.B2i32(fm == cB)|base.B2i32(e == cB) != 0 {
		goto N
	}
	bE = au
O:
	fp = m.G1
	if fp != 0 {
		goto P
	}
	g = base.B2i32(bE == 0)
Q:
	fq = m.G1
	if fq == 0 {
		goto R
	}
	A = Z
	r = at
S:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(e == 1) != 0 {
		goto T
	}
	H = u
U:
	fw = m.G1
	if fw != 0 {
		goto V
	}
	av = base.B2i32(H == 0)
W:
	fx = m.G1
	if fx == 0 {
		goto X
	}
	ax = H
	bF = av
Y:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(e == 2) != 0 {
		goto Z
	}
	v = ax
aa:
	ge = m.G1
	if ge == 0 {
		goto ab
	}
	aF = bF
ac:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(e == 3) != 0 {
		goto ad
	}
	D = aF
ae:
	gW = m.G1
	if gW == 0 {
		goto af
	}
	R = A
ag:
	gZ = m.G1
	if gZ == 0 {
		goto ah
	}
	aN = D
ai:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(e == 4) != 0 {
		goto aj
	}
	aS = aN
ak:
	hF = m.G1
	if hF == 0 {
		goto al
	}
	aT = v
	I = aS
	T = R
am:
	hI = m.G1
	if hI == 0 {
		goto an
	}
	aU = aT
ao:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(e == 5) != 0 {
		goto ap
	}
	bR = aU
aq:
	ie = m.G1
	if ie == 0 {
		Y = bR
		goto b
	}
	aY = bR
ar:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(e == 6) != 0 {
		goto as
	}
	a1 = aY
at:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(e == 7) != 0 {
		goto au
	}
	bX = a1
av:
	ji = m.G1
	if ji == 0 {
		Y = bX
		goto b
	}
	a5 = bX
	bY = I
	bZ = T
j:
	jj = m.G1
	if jj == 0 {
		goto aw
	}
	dT = a5
	dU = r
ax:
	a6 = dT
	ah = bY
	F = bZ
	s = dU
d:
	jl = m.G1
	jm = m.G1
	if jm != 0 {
		goto ay
	}
	ai = base.B2i32(s != 2)
az:
	if ai != 0 {
		goto aA
	}
	dV = 1
aB:
	if dV != 0 {
		goto aC
	}
	d9 = ai
aD:
	j9 = m.G1
	if j9 == 0 {
		goto aE
	}
	bd = d9
	V = ah
aF:
	ka = m.G1
	if ka == 0 {
		goto aG
	}
	be = bd
aH:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(e == 9) != 0 {
		goto aI
	}
	b9 = be
aJ:
	kG = m.G1
	if kG == 0 {
		Y = b9
		goto b
	}
	bi = b9
aK:
	kH = m.G1
	if base.B2i32(kH == 0)|base.B2i32(e == 10) != 0 {
		goto aL
	}
	bl = bi
aM:
	le = m.G1
	if base.B2i32(le == 0)|base.B2i32(e == 11) != 0 {
		goto aN
	}
	cf = bl
aO:
	lJ = m.G1
	if lJ == 0 {
		Y = cf
		goto b
	}
	t = cf
	bp = V
	bq = F
	ao = s
aP:
	lK = m.G1
	if lK == 0 {
		goto aQ
	}
	cg = g
aR:
	lM = m.G1
	if lM == 0 {
		goto aS
	}
	br = cg
	ci = f
aT:
	lN = m.G1
	if base.B2i32(lN == 0)|base.B2i32(e == 12) != 0 {
		goto aU
	}
	x = ci
aV:
	mp = m.G1
	if mp == 0 {
		goto aW
	}
	W = d
	bv = c
aX:
	ms = m.G1
	if ms == 0 {
		goto aY
	}
	bw = br
	ap = x
	aq = bv
aZ:
	mv = m.G1
	if base.B2i32(mv == 0)|base.B2i32(e == 13) != 0 {
		goto a0
	}
	eP = bw
a1:
	my = m.G1
	if my == 0 {
		goto a2
	}
	eQ = W
a3:
	bx = ap
	X = eQ
	by = aq
e:
	if X != 0 {
		goto a4
	}
	eR = t + 16
a5:
	mA = m.G1
	if mA != 0 {
		goto a6
	}
	eS = eR
a7:
	cm = bx
	cn = X
	co = by
	bz = eS
k:
	mB = m.G1
	if mB == 0 {
		goto a8
	}
	eU = bz
a9:
	bA = eU
c:
	mC = m.G1
	if mC != 0 {
		goto ba
	}
	eV = 2
bb:
	Y = eV
b:
	mD = m.G1
	if mD == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 36
	e1 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(w)))
	e3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	e7 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	e8 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	e9 = *(*int32)(unsafe.Add(a, uint32(w)+32))
	fa = *(*int32)(unsafe.Add(a, uint32(w)+4))
	as = e2
	cq = fa
	cr = e3
	cs = e4
	ct = e5
	cu = e6
	cv = e7
	cw = e8
	cx = e9
	goto D
a:
	mE = m.G2
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	*(*int32)(unsafe.Add(a, uint32(mF))) = q
	mG = m.G2
	mH = m.G2
	mI = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mI + 4
	mJ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(mJ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = p
	mK = m.G2
	mL = m.G2
	mM = *(*int32)(unsafe.Add(a, uint32(mL)))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mM + 36
	m.StepsLeft = b
	return 0
E:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	e = fh
	goto F
G:
	fj = m.G0
	cy = fj - 32
	m.G0 = cy
	bD = base.B2i32(as&-3 == 0)
	z = cy
	goto H
I:
	cz = fk
	goto J
L:
	au = cA
	goto M
N:
	m.StepsLeft = b - 1
	fn = Fn10803(m, u, G, au)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		h = u
		i = G
		j = Z
		k = at
		l = au
		n = f
		o = d
		p = c
		q = 0
		goto a
	}
	bE = fn
	goto O
P:
	g = bE
	goto Q
R:
	if g != 0 {
		t = u
		bp = G
		bq = Z
		ao = at
		goto aP
	}
	cC = 0
	cD = base.B2i32(Z == cC)
	if cD == cC {
		goto bd
	}
	cF = cD
be:
	fs = *(*int32)(unsafe.Add(a, uint32(z)+24))
	A = cF
	r = fs
	goto S
bd:
	cE = *(*int32)(unsafe.Add(a, _consts[91]))
	fr = base.B2i32(cE == u)
	if cE == u {
		bA = u
		goto c
	}
	cF = fr
	goto be
T:
	m.StepsLeft = b - 1
	fu = Fn10774(m, u, G)
	a = m.M
	b = m.StepsLeft
	cG = 1
	fv = m.G1
	if fv == cG {
		h = u
		i = G
		j = A
		k = r
		l = g
		n = f
		o = d
		p = c
		q = cG
		goto a
	}
	H = fu
	goto U
V:
	av = G
	goto W
X:
	if av != 0 {
		a6 = H
		ah = av
		F = A
		s = r
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(H+8)))
	fy = base.B2i32(cH != 10)
	if cH != 10 {
		a6 = H
		ah = fy
		F = A
		s = r
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(H+12)))
	cI = base.B2i32(aw == 0)
	if aw == 0 {
		a6 = aw
		ah = cI
		F = A
		s = r
		goto d
	}
	ax = aw
	bF = cI
	goto Y
Z:
	ay = 0
	fA = m.G1
	if fA == 2 {
		goto bf
	}
	B = ax
	N = 27881688
	aa = ay
	cJ = ay
bg:
	fJ = m.G1
	if fJ == 2 {
		goto bh
	}
	bG = ay
bi:
	fQ = m.G1
	if fQ != 0 {
		goto bj
	}
	O = base.B2i32(B == 0)
bk:
	fR = m.G1
	if fR == 0 {
		goto bl
	}
	cM = ay
	aA = aa
	aB = O
bm:
	fT = m.G1
	if fT == 0 {
		goto bn
	}
bo:
	fU = m.G1
	cO = 0
	if base.B2i32(fU == cO)|base.B2i32(bG == cO) != 0 {
		goto bp
	}
bq:
	fW = m.G1
	if fW == 0 {
		goto br
	}
bs:
	fX = m.G1
	if fX == 0 {
		goto bt
	}
	aC = aA
	aD = aB
f:
	fZ = m.G1
	if fZ == 0 {
		goto bu
	}
	bI = N
bv:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(bG == 1) != 0 {
		goto bw
	}
bx:
	f3 = m.G1
	if f3 == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gd = m.G1
	if gd == 1 {
		h = ax
		i = bF
		j = A
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 2
		goto a
	}
	v = cW
	goto aa
bf:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 16
	fE = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(fE)))
	fF = *(*int32)(unsafe.Add(a, uint32(az)))
	fG = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(az)+12))
	B = fF
	N = fG
	aa = fI
	cJ = fH
	goto bg
m:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = cV
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = B
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = cU
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = cT
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 16
	cW = 0
	goto l
bh:
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM - 4
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	bG = fP
	goto bi
bj:
	O = cJ
	goto bk
bl:
	if O != 0 {
		aC = aa
		aD = O
		goto f
	}
	if B&3 != 0 {
		aC = aa
		aD = O
		goto f
	}
	fS = *(*int32)(unsafe.Add(a, uint32(B)))
	if fS&31 != 12 {
		aC = aa
		aD = O
		goto f
	}
	cK = *(*int32)(unsafe.Add(a, uint32(B+16)))
	cL = cK & -2
	cM = cL
	aA = cK
	aB = cL
	goto bm
bn:
	bH = cM
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if N == bH {
		goto bs
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bH+52)))
	if cN != 0 {
		bH = cN
		goto bz
	}
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn5139(m, aB, N)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == 1 {
		cS = N
		cT = aA
		cU = aB
		cV = 0
		goto m
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	cP = B + 20
	if aA&1 != 0 {
		goto bA
	}
	fY = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = fY
bB:
	cW = cQ
	goto l
bA:
	cQ = cP
	goto bB
bu:
	f0 = *(*int32)(unsafe.Add(a, uint32(N)))
	bI = f0
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn5140(m, B, bI)
	a = m.M
	b = m.StepsLeft
	cR = 1
	f2 = m.G1
	if f2 == cR {
		cS = bI
		cT = aC
		cU = aD
		cV = cR
		goto m
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	gf = *(*int32)(unsafe.Add(a, uint32(v+8)))
	aF = gf
	goto ac
ad:
	aG = 0
	gh = m.G1
	if gh == 2 {
		goto bC
	}
	C = aF
	P = 27881752
	ab = aG
	cX = aG
bD:
	gr = m.G1
	if gr == 2 {
		goto bE
	}
	bJ = aG
bF:
	gy = m.G1
	if gy != 0 {
		goto bG
	}
	Q = base.B2i32(C == 0)
bH:
	gz = m.G1
	if gz == 0 {
		goto bI
	}
	c0 = aG
	aI = ab
	aJ = Q
bJ:
	gB = m.G1
	if gB == 0 {
		goto bK
	}
bL:
	gC = m.G1
	c2 = 0
	if base.B2i32(gC == c2)|base.B2i32(bJ == c2) != 0 {
		goto bM
	}
bN:
	gE = m.G1
	if gE == 0 {
		goto bO
	}
bP:
	gF = m.G1
	if gF == 0 {
		goto bQ
	}
	aK = aI
	aL = aJ
g:
	gH = m.G1
	if gH == 0 {
		goto bR
	}
	bL = P
bS:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(bJ == 1) != 0 {
		goto bT
	}
bU:
	gL = m.G1
	if gL == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gV = m.G1
	if gV == 1 {
		h = v
		i = aF
		j = A
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 3
		goto a
	}
	D = da
	goto ae
bC:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 16
	gl = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gl)))
	gm = *(*int32)(unsafe.Add(a, uint32(aH)))
	gn = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gp = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	C = gm
	P = gn
	ab = gq
	cX = gp
	goto bD
o:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = c9
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = C
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = c6
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = c8
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = c7
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 16
	da = 0
	goto n
bE:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 4
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	bJ = gx
	goto bF
bG:
	Q = cX
	goto bH
bI:
	if Q != 0 {
		aK = ab
		aL = Q
		goto g
	}
	if C&3 != 0 {
		aK = ab
		aL = Q
		goto g
	}
	gA = *(*int32)(unsafe.Add(a, uint32(C)))
	if gA&31 != 12 {
		aK = ab
		aL = Q
		goto g
	}
	cY = *(*int32)(unsafe.Add(a, uint32(C+16)))
	cZ = cY & -2
	c0 = cZ
	aI = cY
	aJ = cZ
	goto bJ
bK:
	bK = c0
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == bK {
		goto bP
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bK+52)))
	if c1 != 0 {
		bK = c1
		goto bW
	}
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn5139(m, aJ, P)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		c6 = P
		c7 = aI
		c8 = aJ
		c9 = 0
		goto o
	}
	goto bN
bO:
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	c3 = C + 20
	if aI&1 != 0 {
		goto bX
	}
	gG = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = gG
bY:
	da = c4
	goto n
bX:
	c4 = c3
	goto bY
bR:
	gI = *(*int32)(unsafe.Add(a, uint32(P)))
	bL = gI
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn5140(m, C, bL)
	a = m.M
	b = m.StepsLeft
	c5 = 1
	gK = m.G1
	if gK == c5 {
		c6 = bL
		c7 = aK
		c8 = aL
		c9 = c5
		goto o
	}
	goto bU
bV:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	if D == 0 {
		goto p
	}
	mN = *(*int64)(unsafe.Add(a, uint32(D+8)))
	gX = *(*int32)(unsafe.Add(a, _consts[40]))
	mO = *(*int64)(unsafe.Add(a, uint32(gX+192)))
	if mN == mO {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(D+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(D+4))) = 2
p:
	gY = *(*int32)(unsafe.Add(a, uint32(v+28)))
	R = base.B2i32(gY == 10)
	goto ag
ah:
	if R != 0 {
		a5 = v
		bY = D
		bZ = R
		goto j
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(D+4)))
	aN = g0
	goto ai
aj:
	ac = 0
	g2 = m.G1
	if g2 == 2 {
		goto bZ
	}
	E = aN
	ae = ac
	db = ac
	dc = ac
	ar = 0
b0:
	hb = m.G1
	if hb == 2 {
		goto b1
	}
	bM = ac
b2:
	hi = m.G1
	if hi == 0 {
		goto b3
	}
	bO = ac
	S = db
	bP = dc
b4:
	hk = m.G1
	if hk == 0 {
		goto b5
	}
	dg = bO
	aO = ae
	aP = S
	bB = ar
b6:
	hm = m.G1
	if hm == 0 {
		goto b7
	}
b8:
	hn = m.G1
	di = 0
	if base.B2i32(hn == di)|base.B2i32(bM == di) != 0 {
		goto b9
	}
ca:
	hp = m.G1
	if hp == 0 {
		goto cb
	}
cc:
	hq = m.G1
	if hq == 0 {
		goto cd
	}
	aQ = aO
	aR = aP
	bC = bB
h:
	hs = m.G1
	if base.B2i32(hs == 0)|base.B2i32(bM == 1) != 0 {
		goto ce
	}
cf:
	hu = m.G1
	if hu == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hE = m.G1
	if hE == 1 {
		h = v
		i = aN
		j = R
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 4
		goto a
	}
	aS = dq
	goto ak
bZ:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 24
	g6 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	g8 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	mP = *(*int64)(unsafe.Add(a, uint32(ad)+12))
	ha = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	E = g7
	ae = ha
	db = g8
	dc = g9
	ar = mP
	goto b0
r:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = dp
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(af))) = E
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = do
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = bP
	*(*int64)(unsafe.Add(a, uint32(af)+12)) = eW
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = dn
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 24
	dq = 0
	goto q
b1:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 4
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	bM = hh
	goto b2
b3:
	hj = m.G0
	bN = hj - 16
	m.G0 = bN
	m.StepsLeft = b - 1
	dd = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = dd
	bO = dd
	S = base.B2i32(E == 0)
	bP = bN
	goto b4
b5:
	if S != 0 {
		aQ = ae
		aR = S
		bC = ar
		goto h
	}
	if E&3 != 0 {
		aQ = ae
		aR = S
		bC = ar
		goto h
	}
	hl = *(*int32)(unsafe.Add(a, uint32(E)))
	if hl&31 != 12 {
		aQ = ae
		aR = S
		bC = ar
		goto h
	}
	mQ = *(*int64)(unsafe.Add(a, uint32(bO+32)))
	de = *(*int32)(unsafe.Add(a, uint32(E+16)))
	df = de & -2
	dg = df
	aO = de
	aP = df
	bB = mQ
	goto b6
b7:
	bQ = dg
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bQ == 27877552 {
		goto cc
	}
	dh = *(*int32)(unsafe.Add(a, uint32(bQ+52)))
	if dh != 0 {
		bQ = dh
		goto ch
	}
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn5139(m, aP, 27877552)
	a = m.M
	b = m.StepsLeft
	ho = m.G1
	if ho == 1 {
		dn = aO
		do = aP
		eW = bB
		dp = 0
		goto r
	}
	goto ca
cb:
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	dj = E + 20
	if aO&1 != 0 {
		goto ci
	}
	hr = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = hr
cj:
	mR = *(*int64)(unsafe.Add(a, uint32(dk)))
	m.G0 = bP + 16
	if bB == mR {
		goto ck
	}
	dl = 0
cl:
	dq = dl
	goto q
ci:
	dk = dj
	goto cj
ck:
	dl = 6
	goto cl
ce:
	m.StepsLeft = b - 1
	Fn5140(m, E, 25171316)
	a = m.M
	b = m.StepsLeft
	dm = 1
	ht = m.G1
	if ht == dm {
		dn = aQ
		do = aR
		eW = bC
		dp = dm
		goto r
	}
	goto cf
cg:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	hG = base.B2i32(aS&-3 == 0)
	if aS&-3 == 0 {
		a5 = v
		bY = hG
		bZ = R
		goto j
	}
	hH = *(*int32)(unsafe.Add(a, uint32(v+36)))
	dr = *(*int32)(unsafe.Add(a, uint32(v+40)))
	aT = dr
	I = hH
	T = base.B2i32(dr+1073741824 < 0)
	goto am
an:
	if T != 0 {
		aY = aT
		goto ar
	}
	ds = 1
	aU = aT<<(uint(ds)%32) | ds
	goto ao
ap:
	dt = 0
	hK = m.G1
	if hK == 2 {
		goto cm
	}
	aV = aU
	dv = dt
cn:
	hR = m.G1
	if hR == 2 {
		goto co
	}
	dw = dt
cp:
	hY = m.G1
	if hY == 0 {
		goto cq
	}
	aX = dv
cr:
	h0 = m.G1
	dx = 0
	if base.B2i32(h0 == dx)|base.B2i32(dw == dx) != 0 {
		goto cs
	}
	dy = aV
ct:
	h3 = m.G1
	if h3 == 0 {
		goto cu
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	id = m.G1
	if id == 1 {
		h = aU
		i = I
		j = T
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 5
		goto a
	}
	bR = dA
	goto aq
cm:
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN - 8
	hO = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(hO)))
	hP = *(*int32)(unsafe.Add(a, uint32(du)))
	hQ = *(*int32)(unsafe.Add(a, uint32(du)+4))
	aV = hP
	dv = hQ
	goto cn
cv:
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = 0
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 + 4
	h9 = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = aV
	*(*int32)(unsafe.Add(a, uint32(dz)+4)) = aX
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic + 8
	dA = 0
	goto s
co:
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU - 4
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	dw = hX
	goto cp
cq:
	hZ = m.G0
	aW = hZ - 16
	m.G0 = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(aW))) = I
	aX = aW
	goto cr
cs:
	m.StepsLeft = b - 1
	h1 = Fn4028(m, 2, aX)
	a = m.M
	b = m.StepsLeft
	h2 = m.G1
	if h2 == 1 {
		goto cv
	}
	dy = h1
	goto ct
cu:
	m.G0 = aX + 16
	dA = dy
	goto s
as:
	bS = 0
	ih = m.G1
	if ih == 2 {
		goto cw
	}
	ag = aY
	dB = bS
	dC = bS
cx:
	ip = m.G1
	if ip == 2 {
		goto cy
	}
	dD = bS
cz:
	iw = m.G1
	if iw == 0 {
		goto cA
	}
	aZ = dB
	a0 = dC
cB:
	iy = m.G1
	dF = 0
	if base.B2i32(iy == dF)|base.B2i32(dD == dF) != 0 {
		goto cC
	}
	J = aZ
cD:
	iB = m.G1
	if iB == 0 {
		goto cE
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	iM = m.G1
	if iM == 1 {
		h = aY
		i = I
		j = T
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 6
		goto a
	}
	a1 = dJ
	goto at
cw:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 12
	il = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(bT)))
	in = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	io = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	ag = im
	dB = in
	dC = io
	goto cx
cF:
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iE))) = 0
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH + 4
	iI = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = ag
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(bW)+8)) = a0
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 12
	dJ = 0
	goto t
cy:
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is - 4
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	dD = iv
	goto cz
cA:
	dE = ag >> 31
	ix = *(*int32)(unsafe.Add(a, _consts[83]))
	aZ = ix
	a0 = dE ^ ag - dE
	goto cB
cC:
	bU = 1
	m.StepsLeft = b - 1
	iz = Fn4236(m, aZ, bU, bU)
	a = m.M
	b = m.StepsLeft
	iA = m.G1
	if iA == bU {
		goto cF
	}
	J = iz
	goto cD
cE:
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	if bV&16384 != 0 {
		goto cG
	}
	iC = *(*int32)(unsafe.Add(a, uint32(J+16)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = a0
	dH = bV
	dI = 1
cH:
	*(*int32)(unsafe.Add(a, uint32(J+12))) = dI
	if ag < 0 {
		goto cI
	}
cJ:
	dJ = J
	goto t
cG:
	dG = bV&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(J))) = dG
	dH = dG
	dI = a0
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(J))) = dH & -8193
	goto cJ
au:
	dK = 0
	iO = m.G1
	if iO == 2 {
		goto cK
	}
	a2 = a1
	dM = dK
cL:
	iV = m.G1
	if iV == 2 {
		goto cM
	}
	dN = dK
cN:
	i2 = m.G1
	if i2 == 0 {
		goto cO
	}
	a4 = dM
cP:
	i4 = m.G1
	dO = 0
	if base.B2i32(i4 == dO)|base.B2i32(dN == dO) != 0 {
		goto cQ
	}
	dP = a2
cR:
	i7 = m.G1
	if i7 == 0 {
		goto cS
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	jh = m.G1
	if jh == 1 {
		h = a1
		i = I
		j = T
		k = r
		l = g
		n = f
		o = d
		p = c
		q = 7
		goto a
	}
	bX = dR
	goto av
cK:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 8
	iS = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(dL)))
	iU = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	a2 = iT
	dM = iU
	goto cL
cT:
	i8 = m.G2
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = 0
	ja = m.G2
	jb = m.G2
	jc = *(*int32)(unsafe.Add(a, uint32(jb)))
	*(*int32)(unsafe.Add(a, uint32(ja))) = jc + 4
	jd = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = a2
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = a4
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg + 8
	dR = 0
	goto u
cM:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 4
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	dN = i1
	goto cN
cO:
	i3 = m.G0
	a3 = i3 - 16
	m.G0 = a3
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(a3))) = I
	a4 = a3
	goto cP
cQ:
	m.StepsLeft = b - 1
	i5 = Fn4028(m, 2, a4)
	a = m.M
	b = m.StepsLeft
	i6 = m.G1
	if i6 == 1 {
		goto cT
	}
	dP = i5
	goto cR
cS:
	m.G0 = a4 + 16
	dR = dP
	goto u
aw:
	dS = a5 + 20
	jk = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = dS
	dU = jk
	goto ax
ay:
	ai = a6
	goto az
aA:
	dV = jl
	goto aB
aC:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(e == 8) != 0 {
		goto cU
	}
	b8 = ai
cV:
	j8 = m.G1
	if j8 == 0 {
		Y = b8
		goto b
	}
	d9 = b8
	goto aD
cU:
	U = 0
	jo = m.G1
	if jo == 2 {
		goto cW
	}
	dW = U
	dX = U
	dY = U
	b0 = U
	a7 = U
cX:
	jy = m.G1
	if jy == 2 {
		goto cY
	}
	a8 = U
cZ:
	jF = m.G1
	if jF == 0 {
		goto c0
	}
	ak = dW
	a9 = dX
	ba = dY
c1:
	jJ = m.G1
	if a9 != 0 {
		goto c2
	}
	d0 = 1
c3:
	if d0 != 0 {
		goto c4
	}
	bb = ak
c5:
	jO = m.G1
	if jO == 0 {
		goto c6
	}
	bc = a9
c7:
	jP = m.G1
	if base.B2i32(jP == 0)|base.B2i32(a8 == 1) != 0 {
		goto c8
	}
	al = bb
c9:
	jS = m.G1
	if jS == 0 {
		goto da
	}
	b2 = bc
	b3 = a7
db:
	jT = m.G1
	if base.B2i32(jT == 0)|base.B2i32(a8 == 2) != 0 {
		goto dc
	}
	d6 = b0
dd:
	jW = m.G1
	if jW == 0 {
		goto de
	}
df:
	d7 = al
dg:
	jX = m.G1
	if jX == 0 {
		goto dh
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	j7 = m.G1
	if j7 == 1 {
		h = ai
		i = ah
		j = F
		k = s
		l = g
		n = f
		o = d
		p = c
		q = 8
		goto a
	}
	b8 = d8
	goto cV
cW:
	jp = m.G2
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jr - 20
	js = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(js)))
	jt = *(*int32)(unsafe.Add(a, uint32(aj)))
	ju = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	jv = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	jw = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	jx = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	dW = jt
	dX = jx
	dY = ju
	b0 = jw
	a7 = jv
	goto cX
i:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = b7
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(am))) = b4
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = b6
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = b0
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 20
	d8 = 0
	goto v
cY:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 4
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	a8 = jE
	goto cZ
c0:
	jG = m.G0
	dZ = jG - 16
	m.G0 = dZ
	jH = *(*int32)(unsafe.Add(a, _consts[92]))
	m.StepsLeft = b - 1
	jI = Fn5818(m, 24)
	a = m.M
	b = m.StepsLeft
	ak = jH
	a9 = base.B2i32(jI == 0)
	ba = dZ
	goto c1
c2:
	d0 = jJ
	goto c3
c4:
	jK = m.G1
	d1 = 0
	if base.B2i32(jK == d1)|base.B2i32(a8 == d1) != 0 {
		goto di
	}
	b1 = ak
dj:
	jN = m.G1
	if jN == 0 {
		d7 = b1
		goto dg
	}
	bb = b1
	goto c5
di:
	m.StepsLeft = b - 1
	jL = Fn5665(m, ak, 8199, 24)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		b4 = ak
		b5 = a9
		b6 = a7
		b7 = 0
		goto i
	}
	b1 = jL
	goto dj
c6:
	m.StepsLeft = b - 1
	d2 = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = d2
	bc = d2
	goto c7
c8:
	m.StepsLeft = b - 1
	jQ = Fn5664(m, bc, bb, 7, 24)
	a = m.M
	b = m.StepsLeft
	d3 = 1
	jR = m.G1
	if jR == d3 {
		b4 = bb
		b5 = bc
		b6 = a7
		b7 = d3
		goto i
	}
	al = jQ
	goto c9
da:
	d4 = al + 20
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = al + 12
	*(*int64)(unsafe.Add(a, uint32(d5))) = 0
	b2 = d4
	b3 = d5
	goto db
dc:
	m.StepsLeft = b - 1
	jU = Fn5762(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		b4 = al
		b5 = b2
		b6 = b3
		b7 = 2
		goto i
	}
	d6 = jU
	goto dd
de:
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	*(*int32)(unsafe.Add(a, uint32(b2))) = d6
	goto df
dh:
	m.G0 = ba + 16
	d8 = d7
	goto v
aE:
	ea = *(*int32)(unsafe.Add(a, uint32(z)+16))
	bd = ea
	V = base.B2i32(ea+1073741824 < 0)
	goto aF
aG:
	if V != 0 {
		bi = bd
		goto aK
	}
	eb = 1
	be = bd<<(uint(eb)%32) | eb
	goto aH
aI:
	ec = 0
	kc = m.G1
	if kc == 2 {
		goto dk
	}
	bf = be
	ee = ec
dl:
	kj = m.G1
	if kj == 2 {
		goto dm
	}
	ef = ec
dn:
	kq = m.G1
	if kq == 0 {
		goto do
	}
	bh = ee
dp:
	ks = m.G1
	eg = 0
	if base.B2i32(ks == eg)|base.B2i32(ef == eg) != 0 {
		goto dq
	}
	eh = bf
dr:
	kv = m.G1
	if kv == 0 {
		goto ds
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	kF = m.G1
	if kF == 1 {
		h = be
		i = V
		j = F
		k = s
		l = g
		n = f
		o = d
		p = c
		q = 9
		goto a
	}
	b9 = ej
	goto aJ
dk:
	kd = m.G2
	ke = m.G2
	kf = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(kd))) = kf - 8
	kg = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(kg)))
	kh = *(*int32)(unsafe.Add(a, uint32(ed)))
	ki = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	bf = kh
	ee = ki
	goto dl
dt:
	kw = m.G2
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = 0
	ky = m.G2
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kA + 4
	kB = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bf
	*(*int32)(unsafe.Add(a, uint32(ei)+4)) = bh
	kC = m.G2
	kD = m.G2
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kE + 8
	ej = 0
	goto w
dm:
	kk = m.G2
	kl = m.G2
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = km - 4
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = *(*int32)(unsafe.Add(a, uint32(ko)))
	ef = kp
	goto dn
do:
	kr = m.G0
	bg = kr - 16
	m.G0 = bg
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bg))) = s
	bh = bg
	goto dp
dq:
	m.StepsLeft = b - 1
	kt = Fn4028(m, 2, bh)
	a = m.M
	b = m.StepsLeft
	ku = m.G1
	if ku == 1 {
		goto dt
	}
	eh = kt
	goto dr
ds:
	m.G0 = bh + 16
	ej = eh
	goto w
aL:
	ca = 0
	kI = m.G1
	if kI == 2 {
		goto du
	}
	an = bi
	ek = ca
	el = ca
dv:
	kQ = m.G1
	if kQ == 2 {
		goto dw
	}
	em = ca
dx:
	kX = m.G1
	if kX == 0 {
		goto dy
	}
	bj = ek
	bk = el
dz:
	kZ = m.G1
	eo = 0
	if base.B2i32(kZ == eo)|base.B2i32(em == eo) != 0 {
		goto dA
	}
	K = bj
dB:
	k2 = m.G1
	if k2 == 0 {
		goto dC
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ld = m.G1
	if ld == 1 {
		h = bi
		i = V
		j = F
		k = s
		l = g
		n = f
		o = d
		p = c
		q = 10
		goto a
	}
	bl = es
	goto aM
du:
	kJ = m.G2
	kK = m.G2
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kL - 12
	kM = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(kM)))
	kN = *(*int32)(unsafe.Add(a, uint32(cb)))
	kO = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	an = kN
	ek = kO
	el = kP
	goto dv
dD:
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = 0
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 4
	k9 = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = an
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(ce)+8)) = bk
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + 12
	es = 0
	goto x
dw:
	kR = m.G2
	kS = m.G2
	kT = *(*int32)(unsafe.Add(a, uint32(kS)))
	*(*int32)(unsafe.Add(a, uint32(kR))) = kT - 4
	kU = m.G2
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	em = kW
	goto dx
dy:
	en = an >> 31
	kY = *(*int32)(unsafe.Add(a, _consts[83]))
	bj = kY
	bk = en ^ an - en
	goto dz
dA:
	cc = 1
	m.StepsLeft = b - 1
	k0 = Fn4236(m, bj, cc, cc)
	a = m.M
	b = m.StepsLeft
	k1 = m.G1
	if k1 == cc {
		goto dD
	}
	K = k0
	goto dB
dC:
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	if cd&16384 != 0 {
		goto dE
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(k3))) = bk
	eq = cd
	er = 1
dF:
	*(*int32)(unsafe.Add(a, uint32(K+12))) = er
	if an < 0 {
		goto dG
	}
dH:
	es = K
	goto x
dE:
	ep = cd&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(K))) = ep
	eq = ep
	er = bk
	goto dF
dG:
	*(*int32)(unsafe.Add(a, uint32(K))) = eq & -8193
	goto dH
aN:
	et = 0
	lf = m.G1
	if lf == 2 {
		goto dI
	}
	bm = bl
	ev = et
dJ:
	lm = m.G1
	if lm == 2 {
		goto dK
	}
	ew = et
dL:
	lt = m.G1
	if lt == 0 {
		goto dM
	}
	bo = ev
dN:
	lv = m.G1
	ex = 0
	if base.B2i32(lv == ex)|base.B2i32(ew == ex) != 0 {
		goto dO
	}
	ey = bm
dP:
	ly = m.G1
	if ly == 0 {
		goto dQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	lI = m.G1
	if lI == 1 {
		h = bl
		i = V
		j = F
		k = s
		l = g
		n = f
		o = d
		p = c
		q = 11
		goto a
	}
	cf = eA
	goto aO
dI:
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li - 8
	lj = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(lj)))
	lk = *(*int32)(unsafe.Add(a, uint32(eu)))
	ll = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	bm = lk
	ev = ll
	goto dJ
dR:
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(lA))) = 0
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD + 4
	lE = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(lE)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bm
	*(*int32)(unsafe.Add(a, uint32(ez)+4)) = bo
	lF = m.G2
	lG = m.G2
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	*(*int32)(unsafe.Add(a, uint32(lF))) = lH + 8
	eA = 0
	goto y
dK:
	ln = m.G2
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = lp - 4
	lq = m.G2
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	ew = ls
	goto dL
dM:
	lu = m.G0
	bn = lu - 16
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(bn))) = s
	bo = bn
	goto dN
dO:
	m.StepsLeft = b - 1
	lw = Fn4028(m, 2, bo)
	a = m.M
	b = m.StepsLeft
	lx = m.G1
	if lx == 1 {
		goto dR
	}
	ey = lw
	goto dP
dQ:
	m.G0 = bo + 16
	eA = ey
	goto y
aQ:
	if ao == 0 {
		bA = t
		goto c
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	cg = base.B2i32(lL&1 == 0)
	goto aR
aS:
	if cg == 0 {
		goto dS
	}
	eC = f
dT:
	cm = eC
	cn = d
	co = c
	bz = t + 16
	goto k
dU:
	br = eB
	ci = ch
	goto aT
dS:
	eB = t + 96
	ch = *(*int32)(unsafe.Add(a, uint32(eB)))
	if ch != 0 {
		goto dU
	}
	eC = ch
	goto dT
aU:
	cj = 0
	lO = m.G1
	if lO == 2 {
		goto dV
	}
	eE = cj
	eF = cj
dW:
	lV = m.G1
	if lV == 2 {
		goto dX
	}
	eG = cj
dY:
	l6 = m.G1
	if l6 == 0 {
		goto dZ
	}
	bs = eE
	bt = eF
d0:
	l9 = m.G1
	if l9 == 0 {
		goto d1
	}
	bu = bs
d2:
	mb = m.G1
	eJ = 0
	if base.B2i32(mb == eJ)|base.B2i32(eG == eJ) != 0 {
		goto d3
	}
	eK = bu
d4:
	ck = eK
z:
	me = m.G1
	if me == 0 {
		goto d5
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	mo = m.G1
	if mo == 1 {
		h = t
		i = bp
		j = bq
		k = ao
		l = br
		n = ci
		o = d
		p = c
		q = 12
		goto a
	}
	x = eM
	goto aV
dV:
	lP = m.G2
	lQ = m.G2
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lR - 8
	lS = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(lS)))
	lT = *(*int32)(unsafe.Add(a, uint32(eD)))
	lU = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	eE = lT
	eF = lU
	goto dW
d6:
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = 0
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 4
	mk = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = bu
	*(*int32)(unsafe.Add(a, uint32(eL)+4)) = bt
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 8
	eM = 0
	goto A
dX:
	lW = m.G2
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lW))) = lY - 4
	lZ = m.G2
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	eG = l5
	goto dY
dZ:
	l7 = m.G0
	eH = l7 - 16
	m.G0 = eH
	l8 = *(*int32)(unsafe.Add(a, _consts[93]))
	bs = l8
	bt = eH
	goto d0
d1:
	if bs == 0 {
		goto d7
	}
	ma = *(*int32)(unsafe.Add(a, _consts[94]))
	if ma == 0 {
		ck = bs
		goto z
	}
	m.StepsLeft = b - 1
	eI = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = eI
	bu = eI
	goto d2
d7:
	ck = 28502544
	goto z
d3:
	m.StepsLeft = b - 1
	mc = Fn11228(m, bu)
	a = m.M
	b = m.StepsLeft
	md = m.G1
	if md == 1 {
		goto d6
	}
	eK = mc
	goto d4
d5:
	m.G0 = bt + 16
	eM = ck
	goto A
aW:
	if x == 0 {
		goto B
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(x+72))))
	if mq != 0 {
		goto B
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(x+73))))
	if eN == 0 {
		cm = x
		cn = eN
		co = c
		bz = t + 16
		goto k
	}
B:
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	eO = 0
	W = eO
	bv = base.B2i32(mr&1 == eO)
	goto aX
aY:
	if bv != 0 {
		bx = x
		X = W
		by = bv
		goto e
	}
	cl = *(*int32)(unsafe.Add(a, uint32(br)))
	mt = base.B2i32(cl == 0)
	if cl == 0 {
		bx = x
		X = W
		by = mt
		goto e
	}
	mu = *(*int32)(unsafe.Add(a, uint32(x)))
	bw = cl
	ap = mu
	aq = z + 28
	goto aZ
a0:
	m.StepsLeft = b - 1
	mw = Fn9464(m, bw, ap, aq)
	a = m.M
	b = m.StepsLeft
	mx = m.G1
	if mx == 1 {
		h = t
		i = bp
		j = bq
		k = ao
		l = bw
		n = ap
		o = W
		p = aq
		q = 13
		goto a
	}
	eP = mw
	goto a1
a2:
	if eP == 0 {
		bx = ap
		X = W
		by = aq
		goto e
	}
	mz = *(*int32)(unsafe.Add(a, uint32(z)+28))
	eQ = mz
	goto a3
a4:
	eR = X
	goto a5
a6:
	eS = t
	goto a7
a8:
	cp = *(*int32)(unsafe.Add(a, uint32(bz+4)))
	eT = cp & -3
	if eT != 0 {
		u = cp
		G = bp
		Z = bq
		at = ao
		cA = eT
		f = cm
		d = cn
		c = co
		goto K
	}
	eU = cp
	goto a9
ba:
	eV = bA
	goto bb
bc:
	m.G0 = z + 32
	m.StepsLeft = b
	return Y
}
func Fn10942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	cC = Fn10935(m, e, w, t, bb)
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
	bE = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = bE
	aB = bE
	goto ao
ap:
	bG = 1
	m.StepsLeft = b - 1
	Fn10873(m, aB, bG)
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
	Fn5099(m, aF, 25350671, aG)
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
	Fn5099(m, aI, 25350671, aJ)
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
func Fn11194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b5 = *(*int32)(unsafe.Add(a, _consts[18]))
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
	Fn5099(m, au, 25357498, ci)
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
	cj = Fn11174(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = cj
	av = cj
	goto a1
a2:
	ck = 0
	m.StepsLeft = b - 1
	es = Fn5661(m, av, ck, 32794, 1610612736, ck, 16)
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
	Fn5671(m, F)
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
	ex = Fn5838(m, U)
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
	e1 = Fn5675(m, cv, 32, 27874028)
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
	fF = Fn7166(m, az, bi, bj, bk, bn, bl, bn, bm, 28484352, 2)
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
	aB = 25331935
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
	cF = 25404899
	if I == 0 {
		aD = cF
		goto m
	}
	br = cF
	goto by
bz:
	m.StepsLeft = b - 1
	Fn5135(m, 25299558, 755, 25209693, 25343082)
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
	gg = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = gg
	gh = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+30)) = uint16(gh)
	aE = g + 4
	goto bD
bE:
	m.StepsLeft = b - 1
	gj = Fn9558(m, aE)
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
	gn = Fn9532(m, 28519984, aF, bt)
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
	gX = Fn9208(m, aa)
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
	g0 = Fn10280(m)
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
	g2 = Fn10359(m)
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
	g4 = Fn10368(m, aH)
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
	g7 = Fn6067(m, P, aG, aI)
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
	ha = Fn7166(m, aa, by, aG, bz, bG, bA, bG, bG, 28484352, 2)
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
	Fn5863(m, hq, hp)
	a = m.M
	b = m.StepsLeft
q:
	bI = aO
	goto V
W:
	m.StepsLeft = b - 1
	Fn11132(m, A, ae, 0, c)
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
	hw = Fn11133(m, A, aP, 0)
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
	Fn5669(m, d, af)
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
	Fn5669(m, d, ah)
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
	hM = Fn10111(m, aU, 0)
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
	Fn5099(m, bS, 25350671, bT)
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
func Fn11298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bU, bV, bW, bX, bY, c, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, d, j, k, a3, a4, a5, ap, aq, ar, as, at int32
	var au, a6, av, cd, ce, cf, cg, ch, ci, cj, t, ck, cl, aw, a7, a8 int32
	var a9, cm, N, O, x, ax, cn, ba, co, cp, P, cq, bb, cr, ay, cs int32
	var az, bc, bd, be, bf, bg, aA, ct, bh, bi, cu, Q, cv, aB, l, q int32
	var e, r, R, S, T, h, i, n, o, cw, bj, cx, bk, cy, bl, U int32
	var bm, bn, cz, cA, bo, p, u, aC, cB, bp, cC, cD, bq, aD, V, aE int32
	var cE, br, cF, cG, y, aF, aG, aH, cH, cI, bs, cJ, bt, aI, W, aJ int32
	var aK, cK, cL, cM, bu, bv, bw, bx, X, cN, Y, by, s, bz, aL, Z int32
	var aa, bA, v, cO, cP, cQ, cR, aM, bB, bC, w, bD, bE, aN, bF, bG int32
	var bH, aO, bI, aP, bJ, bK, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var cS, cT, ab, cU, cV, cW, ac, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, cX, bL, cY, cZ, c0, c1, c2, c3, c4, bM, c5, c6, c7, c8 int32
	var c9, da, db, bN, dc, dd, bO, bP, a0, de, bQ, bR, df, dg, dh, di int32
	var dj, dk, dl, bS, dm, dn, do, dp, dq, dr, ds, z, A, B, C, D int32
	var E, F, G, H, I, J, K, L, dt, du, dv, dw, dx, dy, f, dz int32
	var dA, dB int32
	var dC, dD, a1, bT, a2, ao int64
	g = 0
	bU = m.G1
	if bU == 2 {
		goto d
	}
	d = l0
	j = l1
	k = l2
	a3 = g
	a4 = g
	a5 = g
	ap = g
	aq = g
	ar = g
	as = g
	at = g
	au = g
	a6 = g
	av = g
e:
	cd = m.G1
	if cd == 2 {
		goto f
	}
	t = g
g:
	ck = m.G1
	if ck == 0 {
		goto h
	}
	N = a3
	O = a4
	x = a5
	ax = a6
i:
	cn = m.G1
	if cn == 0 {
		goto j
	}
	l = N
	q = O
	e = x
	r = ap
	R = aq
	S = ar
	T = g
	h = as
	i = at
	n = au
	bT = 0
	o = av
k:
	cw = m.G1
	if cw == 0 {
		goto l
	}
	p = q
	u = R
	aC = S
m:
	cB = m.G1
	bp = 0
	if base.B2i32(cB == bp)|base.B2i32(t == bp) != 0 {
		goto n
	}
o:
	cD = m.G1
	if cD == 0 {
		goto p
	}
	V = r
	aE = aC
q:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(t == 1) != 0 {
		goto r
	}
s:
	cG = m.G1
	if cG == 0 {
		goto t
	}
	y = p
	aF = V
	aG = u
	aH = aE
u:
	cH = m.G1
	if cH == 0 {
		goto v
	}
w:
	aI = y
	W = aF
	aJ = aG
	aK = aH
x:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(t == 2) != 0 {
		goto y
	}
	bu = aK
z:
	bv = aI
	bw = W
	bx = aJ
	X = bu
A:
	cN = m.G1
	if cN == 0 {
		goto B
	}
	aQ = l
	aR = bv
	aS = e
	aT = bw
	aU = bx
	aV = X
	aW = h
	aX = i
	aY = n
	aZ = o
C:
	cS = m.G1
	if cS == 0 {
		goto D
	}
	ab = d
E:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(t == 3) != 0 {
		goto F
	}
G:
	cW = m.G1
	if cW == 0 {
		goto H
	}
	ac = ab
	ad = j
	ae = aQ
	af = aR
	ag = aS
	ah = aT
	ai = aU
	aj = aV
	ak = aW
	al = aX
	am = aY
	an = aZ
b:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(t == 4) != 0 {
		goto I
	}
J:
	ds = m.G1
	if ds == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 56
	bY = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = bZ
	j = cc
	k = b0
	a3 = b1
	a4 = b2
	a5 = b3
	ap = b4
	aq = b5
	ar = b8
	as = b6
	at = b7
	au = b9
	a6 = ca
	av = cb
	goto e
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = L
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = ax
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = K
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 56
	m.StepsLeft = b
	return 0
f:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	t = cj
	goto g
h:
	cl = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aw = 8
	a7 = *(*int32)(unsafe.Add(a, uint32(cl+aw)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+aw)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+aw)))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+1)))
	N = a8
	O = cm & 1
	x = a9
	ax = a7
	goto i
j:
	if O == 0 {
		goto L
	}
M:
	ba = x + 20
	co = int32(*(*uint8)(unsafe.Add(a, uint32(x+16))))
	if co&1 == 0 {
		goto N
	}
	P = ba
O:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cq == 3 {
		goto P
	}
	az = P
Q:
	bc = 16
	bd = *(*int32)(unsafe.Add(a, uint32(k+bc)))
	be = 4
	bf = *(*int32)(unsafe.Add(a, uint32(az+12)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+be)))
	a1 = *(*int64)(unsafe.Add(a, uint32(bg+bc)))
	aA = base.I32_wrap_i64(a1)
	if aA&1 == 0 {
		goto R
	}
	bh = base.I32_wrap_i64(int64(uint64(a1)>>40)) & 255
S:
	bi = *(*int32)(unsafe.Add(a, uint32(j+be)))
	cu = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = *(*int32)(unsafe.Add(a, uint32(cu)))
	if Q&1 != 0 {
		goto T
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	aB = cv
U:
	l = az
	q = bg
	e = bi - bd<<2
	r = Q
	R = base.B2i32(aB&16 == 0)
	S = aB
	T = aA
	h = bf
	i = bh
	n = bd
	bT = a1
	o = bi
	goto k
L:
	dC = *(*int64)(unsafe.Add(a, uint32(N+16)))
	dD = *(*int64)(unsafe.Add(a, uint32(d+40)))
	if dC != dD {
		aQ = N
		aR = O
		aS = x
		aT = ap
		aU = aq
		aV = ar
		aW = as
		aX = at
		aY = au
		aZ = av
		goto C
	}
	goto M
N:
	cp = *(*int32)(unsafe.Add(a, uint32(ba)))
	P = cp
	goto O
P:
	bb = P
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	ay = *(*int32)(unsafe.Add(a, uint32(cr+20)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if cs == 3 {
		bb = ay
		goto V
	}
	az = ay
	goto Q
R:
	ct = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	bh = ct
	goto S
T:
	aB = int32(uint32(Q) >> 4)
	goto U
l:
	if R != 0 {
		y = q
		aF = r
		aG = R
		aH = S
		goto u
	}
	bj = 8
	cx = *(*int32)(unsafe.Add(a, uint32(q+bj)))
	bk = 2
	cy = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bl = 28
	U = *(*int32)(unsafe.Add(a, uint32(d+bj)))
	if uint32(U-bl) <= uint32(cx<<(uint(bk)%32)+e+cy<<(uint(bk)%32)+bl) {
		ac = d
		ad = j
		ae = l
		af = q
		ag = e
		ah = r
		ai = U
		aj = S
		ak = h
		al = i
		am = n
		an = o
		goto b
	}
	a2 = bT & 1
	bm = base.B2i32(a2 == 0)
	if a2 == 0 {
		goto W
	}
	bn = q + 17
X:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(bn))))
	if cz&24958 != 0 {
		aI = q
		W = r
		aJ = U
		aK = bm
		goto x
	}
	if base.I32_wrap_i64(a2) == 0 {
		goto Y
	}
	bo = int32(uint32(T) >> 24)
Z:
	p = bo
	u = U
	aC = bm
	goto m
W:
	bn = T
	goto X
Y:
	cA = *(*int32)(unsafe.Add(a, uint32(T+8)))
	bo = cA
	goto Z
n:
	m.StepsLeft = b - 1
	Fn11293(m, u, k, r, p)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		z = d
		A = j
		B = l
		C = p
		D = e
		E = r
		F = u
		G = aC
		H = h
		I = i
		J = n
		K = o
		L = 0
		goto a
	}
	goto o
p:
	bq = 0
	aD = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if aD == p {
		bv = p
		bw = aD
		bx = u
		X = bq
		goto A
	}
	V = aD
	aE = bq
	goto q
r:
	m.StepsLeft = b - 1
	Fn11330(m, d, h, 0, V, p, p)
	a = m.M
	b = m.StepsLeft
	br = 1
	cF = m.G1
	if cF == br {
		z = d
		A = j
		B = l
		C = p
		D = e
		E = V
		F = u
		G = aE
		H = h
		I = i
		J = n
		K = o
		L = br
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cI = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bs = 2
	cJ = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bt = 28
	if uint32(j-bt) <= uint32(e+cI<<(uint(bs)%32)+cJ<<(uint(bs)%32)+bt) {
		ac = d
		ad = j
		ae = l
		af = y
		ag = e
		ah = aF
		ai = aG
		aj = aH
		ak = h
		al = i
		am = n
		an = o
		goto b
	}
	goto w
y:
	m.StepsLeft = b - 1
	cL = Fn11334(m, d, h, k, W, e, 0)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		z = d
		A = j
		B = l
		C = aI
		D = e
		E = W
		F = aJ
		G = aK
		H = h
		I = i
		J = n
		K = o
		L = 2
		goto a
	}
	bu = cL
	goto z
B:
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(j+Y))) = e - Y
	by = 8
	s = *(*int32)(unsafe.Add(a, uint32(d+by)))
	bz = 28
	aL = s - bz
	Z = *(*int32)(unsafe.Add(a, uint32(h+Y)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+by)))
	bA = 2
	v = e + aa<<(uint(bA)%32)
	cO = *(*int32)(unsafe.Add(a, uint32(Z+Y)))
	if uint32(aL) <= uint32(v+cO<<(uint(bA)%32)+bz) {
		ac = d
		ad = s
		ae = l
		af = Z
		ag = e
		ah = v
		ai = aa
		aj = X
		ak = h
		al = i
		am = n
		an = o
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l+8)))
	cQ = *(*int32)(unsafe.Add(a, uint32(k+12)))
	cR = *(*int32)(unsafe.Add(a, uint32(Z)))
	aM = aa - i
	if aM <= 0 {
		goto c
	}
	bB = aM & 7
	if uint32(i-aa) <= 4294967288 {
		goto aa
	}
	bF = 0
ab:
	bG = 2
	bH = bB
	aO = o + (i<<2 + bF<<(uint(bG)%32) - n<<(uint(bG)%32))
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = 2
	bI = bH - 1
	if bI != 0 {
		bH = bI
		aO = aO + 4
		goto ac
	}
c:
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	aP = 8
	bJ = v + aP
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 572653889
	*(*int32)(unsafe.Add(a, uint32(v+4))) = cP | 1
	*(*int64)(unsafe.Add(a, uint32(s-aP))) = 0
	bK = 12
	*(*int32)(unsafe.Add(a, uint32(s-bK))) = bJ
	*(*int32)(unsafe.Add(a, uint32(s-20))) = h
	*(*int32)(unsafe.Add(a, uint32(s-24))) = v + bK
	*(*int32)(unsafe.Add(a, uint32(aL))) = cR + X<<2
	*(*int32)(unsafe.Add(a, uint32(s-16))) = cQ
	*(*int32)(unsafe.Add(a, uint32(d+aP))) = aL
	m.StepsLeft = b
	return 10
aa:
	bC = 0
	w = e + i<<2
	bD = bC
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = 8589934594
	*(*int64)(unsafe.Add(a, uint32(w))) = ao
	*(*int64)(unsafe.Add(a, uint32(w+24))) = ao
	*(*int64)(unsafe.Add(a, uint32(w+16))) = ao
	bE = 8
	*(*int64)(unsafe.Add(a, uint32(w+bE))) = ao
	aN = bD - bE
	if aN != bC-aM&2147483640 {
		w = w + 32
		bD = aN
		goto ad
	}
	if bB == 0 {
		goto c
	}
	bF = 0 - aN
	goto ab
D:
	cT = *(*int32)(unsafe.Add(a, _consts[10]))
	ab = cT
	goto E
F:
	m.StepsLeft = b - 1
	Fn5099(m, ab, 25210157, 0)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		z = ab
		A = j
		B = aQ
		C = aR
		D = aS
		E = aT
		F = aU
		G = aV
		H = aW
		I = aX
		J = aY
		K = aZ
		L = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bL = 0
	cY = m.G1
	if cY == 2 {
		goto ae
	}
	bM = bL
af:
	c5 = m.G1
	if c5 == 2 {
		goto ag
	}
	bN = bL
ah:
	dc = m.G1
	if dc == 0 {
		goto ai
	}
	a0 = bM
aj:
	de = m.G1
	bQ = 0
	if base.B2i32(de == bQ)|base.B2i32(bN == bQ) != 0 {
		goto ak
	}
al:
	dg = m.G1
	if dg == 0 {
		goto am
	}
an:
	dr = m.G1
	if dr == 1 {
		z = ac
		A = ad
		B = ae
		C = af
		D = ag
		E = ah
		F = ai
		G = aj
		H = ak
		I = al
		J = am
		K = an
		L = 4
		goto a
	}
	goto J
ae:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	bM = c4
	goto af
ao:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = 0
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bS = 4
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + bS
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = a0
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + bS
	goto an
ag:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	bN = db
	goto ah
ai:
	dd = m.G0
	bO = dd - 16
	m.G0 = bO
	bP = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = bP
	a0 = bP
	goto aj
ak:
	bR = 1
	m.StepsLeft = b - 1
	Fn10873(m, a0, bR)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == bR {
		goto ao
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, b8, b9, ca, cb, cc, e, cd, ce, cf, cg, ch, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, cr, cs, ct, d, j, q, k, af, F, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, ag, a8, a9, cu, cv, cw, cx, cy, cz, cA int32
	var l, cB, cC, ba, cD, bb, ah, cE, bc, cF, cG, bd, be, cH, bf, cI int32
	var cJ, bg, cK, L, b, N, h, ai, n, aj, G, H, ak, al, cL, cM int32
	var cN, am, bh, cO, O, P, an, ao, cP, bi, bj, cQ, bk, bl, bm, bn int32
	var cR, bo, ap, bp, bq, br, o, r, i, p, Q, cS, bs, R, S, bt int32
	var bu, T, bv, aq, bw, cT, cU, U, s, ar, I, cV, cW, bx, cX, t int32
	var cY, cZ, as, at, au, c0, by, bz, c1, V, W, J, av, c2, c3, X int32
	var c4, c5, c6, bA, bB, c7, c8, bC, c9, Y, Z, da, db, bD, dc, aw int32
	var bE, aa, ax, ay, ab, az, dd, de, bF, bG, bH, bI, bJ, df, aA, aB int32
	var aC, aD, aE, aF, aG, aH, aI, dg, bK, dh, di, dj, dk, dl, dm, dn int32
	var bL, do, dp, dq, dr, ds, dt, du, bM, dv, dw, bN, bO, aJ, dx, bP int32
	var bQ, dy, dz, dA, dB, dC, dD, dE, bR, dF, dG, dH, dI, dJ, dK, dL int32
	var aK, aL, K, ac, aM, aN, aO, aP, aQ, dM, dN, dO, dP, dQ, dR, aR int32
	var dS, dT, dU, ad, aS, aT, dV, dW, dX, dY, dZ, d0, d1, aU, d2, bS int32
	var d3, d4, aV, d5, bT, d6, d7, bU, bV, d8, d9, ea, eb, ec, ed, aW int32
	var ee, ef, eg, eh, ei, bW, aX, bX, bY, bZ, aY, b0, b1, b2, ej, ek int32
	var el, em, en, eo, ep, b3, eq, er, aZ, ae, es, et, eu, ev, ew, ex int32
	var ey, b4, ez, eA, b5, eB, b6, eC, eD, eE, eF, eG, eH, eI, eJ, b7 int32
	var eK, eL, eM, eN, eO, u, v, w, x, y, z, A, B, C, D, E int32
	var eP, eQ, eR, eS, eT, eU, f, eV, eW, eX int32
	g = 0
	b8 = m.G1
	if b8 == 2 {
		goto c
	}
	d = l0
	j = l1
	q = l2
	k = l3
	af = l4
	F = l5
	a0 = g
	a1 = g
	a2 = g
	a3 = g
	a4 = g
	a5 = g
	a6 = g
	a7 = g
	ag = g
	a8 = g
	a9 = g
d:
	cu = m.G1
	if cu == 2 {
		goto e
	}
	l = g
f:
	cB = m.G1
	if cB == 0 {
		goto g
	}
	L = q
	b = a0
	N = a1
	h = a2
	ai = a3
	n = a4
	aj = a5
	G = a6
	H = a7
	ak = a8
	al = a9
h:
	cL = m.G1
	if cL == 0 {
		goto i
	}
	O = L
	P = N
	an = ai
	ao = aj
j:
	cP = m.G1
	bi = 0
	if base.B2i32(cP == bi)|base.B2i32(l == bi) != 0 {
		goto k
	}
l:
	bk = O
	bl = P
	bm = an
	bn = ao
m:
	cR = m.G1
	if cR == 0 {
		goto n
	}
	o = bk
	r = bl
	i = bm
	p = bn
	Q = ag
o:
	cS = m.G1
	if cS == 0 {
		goto p
	}
	U = o
	s = F
	ar = r
	I = Q
q:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	t = U
s:
	cY = m.G1
	if cY == 0 {
		goto t
	}
	V = j
	W = k
	J = ar
	av = h
u:
	c2 = m.G1
	if c2 == 0 {
		goto v
	}
	X = V
w:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
	bA = X
y:
	bB = bA
z:
	c7 = m.G1
	if c7 == 0 {
		goto A
	}
	Y = bB
	Z = av
B:
	da = m.G1
	if da == 0 {
		goto C
	}
	aa = d
	ax = Y
	ay = W
	ab = Z
	az = i
D:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(l == 3) != 0 {
		goto E
	}
F:
	bF = aa
	bG = ax
	bH = ay
	bI = ab
	bJ = az
G:
	df = m.G1
	if df == 0 {
		goto H
	}
	aA = bF
	aB = bG
	aC = t
	aD = bH
	aE = s
	aF = J
	aG = bI
	aH = bJ
	aI = I
I:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(l == 4) != 0 {
		goto J
	}
K:
	dL = m.G1
	if dL == 0 {
		goto L
	}
	aK = aA
	aL = aB
	K = aC
	ac = aD
	aM = aE
	aN = aF
	aO = aG
	aP = aH
	aQ = aI
M:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(l == 5) != 0 {
		goto N
	}
O:
	ei = m.G1
	if ei == 0 {
		goto P
	}
	bW = aK
	aX = aL
	bX = K
	bY = ac
	bZ = aM
	aY = aN
	b0 = aO
	b1 = aP
	b2 = aQ
Q:
	ej = m.G1
	if ej == 0 {
		goto R
	}
S:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(l == 6) != 0 {
		goto T
	}
U:
	eO = m.G1
	if eO == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 68
	cc = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(e)))
	ce = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+40))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+44))
	co = *(*int32)(unsafe.Add(a, uint32(e)+48))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+52))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+56))
	cr = *(*int32)(unsafe.Add(a, uint32(e)+60))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+64))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = cd
	j = ct
	q = ce
	k = cf
	af = cg
	F = ch
	a0 = ci
	a1 = cj
	a2 = ck
	a3 = cl
	a4 = cm
	a5 = cn
	a6 = co
	a7 = cp
	ag = cq
	a8 = cr
	a9 = cs
	goto d
a:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = E
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = al
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 68
	m.StepsLeft = c
	return 0
e:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	l = cA
	goto f
g:
	cC = m.G0
	ba = cC + -64
	m.G0 = ba
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(q+20))))
	if cD == 1 {
		goto W
	}
	bb = 1431634051
X:
	ah = 8
	cE = *(*int32)(unsafe.Add(a, uint32(q+ah)))
	bc = 12
	cF = *(*int32)(unsafe.Add(a, uint32(q+bc)))
	cG = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bd = *(*int32)(unsafe.Add(a, uint32(cG+ah)))
	be = bd + ah
	cH = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	cI = *(*int32)(unsafe.Add(a, uint32(bf)))
	cJ = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bg = *(*int32)(unsafe.Add(a, uint32(cJ+bc)))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(bg+20))))
	L = bg
	b = ba
	N = base.B2i32(cK&32 == 0)
	h = cH
	ai = be
	n = cI
	aj = bf
	G = bd
	H = cF
	ak = bb
	al = cE
	goto h
W:
	bb = 1431635075
	goto X
i:
	if N != 0 {
		bk = L
		bl = N
		bm = ai
		bn = aj
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if n&1 != 0 {
		goto Y
	}
	cN = *(*int32)(unsafe.Add(a, uint32(n+8)))
	am = cN
Z:
	bh = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cM
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	cO = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cO
	O = L + 16
	P = b + 20
	an = am
	ao = bh
	goto j
Y:
	am = int32(uint32(n) >> 17)
	goto Z
k:
	bj = 0
	m.StepsLeft = c - 1
	Fn11539(m, P, O, bj)
	a = m.M
	c = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		u = d
		v = j
		w = O
		x = k
		y = F
		z = P
		A = h
		B = an
		C = ao
		D = ag
		E = bj
		goto a
	}
	goto l
n:
	bo = d + 8
	ap = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = 28
	bq = ap - bp
	br = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	o = ap
	r = br
	i = bq
	p = bo
	Q = base.B2i32(uint32(bq) <= uint32(br+bp))
	goto o
p:
	if Q != 0 {
		aA = d
		aB = j
		aC = o
		aD = k
		aE = F
		aF = r
		aG = h
		aH = i
		aI = Q
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	bs = 8
	R = r + bs
	*(*int32)(unsafe.Add(a, uint32(R))) = ak
	*(*int32)(unsafe.Add(a, uint32(r+4))) = al
	*(*int64)(unsafe.Add(a, uint32(o-bs))) = 0
	S = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	bt = 12
	*(*int32)(unsafe.Add(a, uint32(o-bt))) = R
	*(*int32)(unsafe.Add(a, uint32(o-20))) = S
	*(*int32)(unsafe.Add(a, uint32(o-24))) = r + bt
	bu = 16
	*(*int32)(unsafe.Add(a, uint32(o-bu))) = H
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	T = *(*int32)(unsafe.Add(a, uint32(h+bu)))
	bv = base.B2i32(T < S)
	if bv == S {
		goto aa
	}
	bw = bv
ab:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = F
	cT = *(*int32)(unsafe.Add(a, uint32(h+12)))
	cU = *(*int32)(unsafe.Add(a, uint32(h+8)))
	U = cU
	s = cT
	ar = bw
	I = R
	goto q
aa:
	aq = base.B2i32(uint32(T) < uint32(k)) | base.B2i32(k < T)
	if aq != 0 {
		aK = d
		aL = j
		K = T
		ac = k
		aM = F
		aN = aq
		aO = h
		aP = i
		aQ = R
		goto M
	}
	bw = aq
	goto ab
r:
	m.StepsLeft = c - 1
	cW = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, k, af, U)
	a = m.M
	c = m.StepsLeft
	bx = 1
	cX = m.G1
	if cX == bx {
		u = d
		v = j
		w = U
		x = k
		y = s
		z = ar
		A = h
		B = i
		C = p
		D = I
		E = bx
		goto a
	}
	t = cW
	goto s
t:
	cZ = *(*int32)(unsafe.Add(a, uint32(d+8)))
	as = cZ + 28
	if j != as {
		goto ac
	}
ad:
	by = *(*int32)(unsafe.Add(a, uint32(d+20)))
	bz = by ^ -1
	c1 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	V = base.B2i32(bz&c1 == 0)
	W = bz
	J = as
	av = by
	goto u
ac:
	at = d + 84
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if au&2 == 0 {
		bW = d
		aX = j
		bX = t
		bY = au
		bZ = s
		aY = as
		b0 = at
		b1 = i
		b2 = I
		goto Q
	}
	c0 = au & 253
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(c0)
	goto ad
v:
	if V != 0 {
		bB = V
		goto z
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	X = c3
	goto w
x:
	m.StepsLeft = c - 1
	c5 = Fn10111(m, X, 0)
	a = m.M
	c = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		u = d
		v = X
		w = t
		x = W
		y = s
		z = J
		A = av
		B = i
		C = p
		D = I
		E = 2
		goto a
	}
	bA = c5
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = J
	c8 = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bC = *(*int32)(unsafe.Add(a, uint32(c8+12)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(bC+20))))
	Y = base.B2i32(c9&64 == 0)
	Z = bC
	goto B
C:
	if Y != 0 {
		bF = d
		bG = Y
		bH = W
		bI = Z
		bJ = i
		goto G
	}
	db = *(*int32)(unsafe.Add(a, uint32(G+8)))
	bD = *(*int32)(unsafe.Add(a, uint32(db+32)))
	if n&1 != 0 {
		goto ae
	}
	dc = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aw = dc
af:
	bE = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 64
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aa = b + 20
	ax = bE
	ay = bD
	ab = Z + 16
	az = aw
	goto D
ae:
	aw = int32(uint32(n) >> 17)
	goto af
E:
	m.StepsLeft = c - 1
	Fn11539(m, aa, ab, 0)
	a = m.M
	c = m.StepsLeft
	de = m.G1
	if de == 1 {
		u = aa
		v = ax
		w = t
		x = ay
		y = s
		z = J
		A = ab
		B = az
		C = p
		D = I
		E = 3
		goto a
	}
	goto F
H:
	m.G0 = b - -64
	m.StepsLeft = c
	return t
J:
	bK = 0
	dh = m.G1
	if dh == 2 {
		goto ag
	}
	bL = bK
ah:
	do = m.G1
	if do == 2 {
		goto ai
	}
	bM = bK
aj:
	dv = m.G1
	if dv == 0 {
		goto ak
	}
	aJ = bL
al:
	dx = m.G1
	bP = 0
	if base.B2i32(dx == bP)|base.B2i32(bM == bP) != 0 {
		goto am
	}
an:
	dz = m.G1
	if dz == 0 {
		goto ao
	}
ap:
	dK = m.G1
	if dK == 1 {
		u = aA
		v = aB
		w = aC
		x = aD
		y = aE
		z = aF
		A = aG
		B = aH
		C = p
		D = aI
		E = 4
		goto a
	}
	goto K
ag:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bL = dn
	goto ah
aq:
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = 0
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bR = 4
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + bR
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = aJ
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + bR
	goto ap
ai:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bM = du
	goto aj
ak:
	dw = m.G0
	bN = dw - 16
	m.G0 = bN
	bO = *(*int32)(unsafe.Add(a, _consts[18]))
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = bO
	aJ = bO
	goto al
am:
	bQ = 1
	m.StepsLeft = c - 1
	Fn10873(m, aJ, bQ)
	a = m.M
	c = m.StepsLeft
	dy = m.G1
	if dy == bQ {
		goto aq
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	dN = m.G1
	if dN == 2 {
		goto ar
	}
	ad = ac
	aS = K
	aT = K
as:
	dV = m.G1
	if dV == 2 {
		goto at
	}
	aU = 0
au:
	d2 = m.G1
	bS = 0
	if base.B2i32(d2 == bS)|base.B2i32(aU == bS) != 0 {
		goto av
	}
	aV = ad
aw:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(aU == 1) != 0 {
		goto ax
	}
ay:
	d7 = m.G1
	if d7 == 0 {
		goto az
	}
aA:
	eh = m.G1
	if eh == 1 {
		u = aK
		v = aL
		w = K
		x = ac
		y = aM
		z = aN
		A = aO
		B = aP
		C = p
		D = aQ
		E = 5
		goto a
	}
	goto O
ar:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(aR)))
	dT = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	ad = dS
	aS = dT
	aT = dU
	goto as
b:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = bV
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = bU
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aT
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 12
	goto aA
at:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	aU = d1
	goto au
av:
	m.StepsLeft = c - 1
	d3 = Fn10881(m, ad, aS, aT)
	a = m.M
	c = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		bU = ad
		bV = 0
		goto b
	}
	aV = d3
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn5273(m, aV)
	a = m.M
	c = m.StepsLeft
	bT = 1
	d6 = m.G1
	if d6 == bT {
		bU = aV
		bV = bT
		goto b
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(b))) = aX
	goto S
T:
	el = m.G1
	if el == 2 {
		goto aB
	}
	aZ = 25355555
	ae = b
aC:
	es = m.G1
	if es == 2 {
		goto aD
	}
	b4 = 0
aE:
	ez = m.G1
	if ez == 0 {
		goto aF
	}
aG:
	eB = m.G1
	b6 = 0
	if base.B2i32(eB == b6)|base.B2i32(b4 == b6) != 0 {
		goto aH
	}
aI:
	eD = m.G1
	if eD == 0 {
		goto aJ
	}
aK:
	eN = m.G1
	if eN == 1 {
		u = bW
		v = aX
		w = bX
		x = bY
		y = bZ
		z = aY
		A = b0
		B = b1
		C = p
		D = b2
		E = 6
		goto a
	}
	goto U
aB:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 8
	ep = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = *(*int32)(unsafe.Add(a, uint32(b3)))
	er = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	aZ = eq
	ae = er
	goto aC
aL:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = ae
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 8
	goto aK
aD:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	b4 = ey
	goto aE
aF:
	eA = m.G0
	b5 = eA - 16
	m.G0 = b5
	*(*int32)(unsafe.Add(a, uint32(b5)+12)) = ae
	goto aG
aH:
	m.StepsLeft = c - 1
	Fn5127(m, aZ, ae)
	a = m.M
	c = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto aL
	}
	goto aI
aJ:
	m.StepsLeft = c - 1
	Fn5130(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn12017(m, c)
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
	bP = *(*int32)(unsafe.Add(a, uint32(bO*12)+uint32(_consts[95])))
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
	Fn12057(m, C, c, j, i, 282, U)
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
	Fn12017(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25232420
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
	Fn11718(m, Z, aa, X, Y, 289, ab)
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
	b6 = *(*int32)(unsafe.Add(a, uint32(b5*12)+uint32(_consts[95])))
	ac = d + 16
	ad = b6
	G = k & 65535
	goto F
G:
	m.StepsLeft = b - 1
	Fn12057(m, ac, c, ad, i, 90, G)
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
	cc = Fn12167(m, c, l, ae, N, 0)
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
	cf = Fn12211(m, c, L, af, 25328976, 2)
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
	cl = Fn12211(m, c, ak, D, 25328976, 2)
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
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 25298723
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 25299486
	*(*int32)(unsafe.Add(a, uint32(H))) = 25374025
	az = H
	goto am
an:
	m.StepsLeft = b - 1
	cQ = Fn12706(m, 28487104, 25402922, az)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		goto ar
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn12559(m)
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
func Fn12282(m *base.Module, l0 int32) int32 {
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
	fK = Fn12287(m, d, aD, aF)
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
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25274043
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
	Fn11718(m, aW, aU, q, aV, 253, aX)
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
	Fn12258(m, aZ, q, a0, 25274043, 31)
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
	gm = Fn12287(m, e, a4, a6)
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
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25274043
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
	Fn11718(m, bl, bk, u, bn, 253, bm)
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
	Fn12258(m, bq, u, br, 25274043, 31)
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
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25274075
	fe = *(*int32)(unsafe.Add(a, uint32(f)))
	hI = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c))) = hI
	bO = fe + 276
	bP = fe + 4
	bQ = bL - Z
	goto az
aA:
	m.StepsLeft = b - 1
	Fn11718(m, bP, bO, Z, bQ, 253, c)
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
	Fn12258(m, bS, Z, dQ, 25274075, 43)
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
