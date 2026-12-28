package p70

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p60"
	"math"
	"unsafe"
)

func Fn77(m *base.Module, l0 int32) int32 {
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
	aZ = base.B2i32(E == 17161200)
	if E == 17161200 {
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
	Fn2371(m, U, 17161200)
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
	cA = Fn89(m, x, X, W)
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
	cN = Fn2500(m, 67, y, ab)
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
	Fn2372(m, z, 16818215)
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
	Fn2345(m, ae, 16779849, 0)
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
	db = Fn5952(m, Q, ak)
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
	Fn2365(m, 16883477, S)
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
	dG = Fn2479(m)
	a = m.M
	c = m.StepsLeft
	aR = dG
	goto aY
aZ:
	m.StepsLeft = c - 1
	Fn2494(m, aR, R)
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
func Fn249(m *base.Module, l0 int32) int32 {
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
	a0 = base.B2i32(J == 17163796)
	if J == 17163796 {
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
	Fn2371(m, I, 17163796)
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
	cp = Fn354(m, c)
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
	cu = Fn354(m, c)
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
	cy = Fn6978(m, X, 45, a9, Y)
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
	cT = Fn5224(m, aD, aa, aC)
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
	du = Fn5224(m, aK, ae, aJ)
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
	dJ = Fn6978(m, u, 43, bu, af)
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
	dS = Fn6978(m, O, P, bI, ah)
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
	eh = Fn5224(m, aQ, am, aP)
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
	ez = Fn6292(m, 16824192, 3)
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
	eF = Fn6978(m, p, an, bS, ao)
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
	eJ = Fn6978(m, n, 43, bU, e)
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
	Fn2372(m, V, 16855314)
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
func Fn272(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var H, dI, dJ, dK, dL, dM, y, dN, dO, dP, dQ, dR, dS, j, P, bs int32
	var Q, bt, u, dT, dU, dV, dW, dX, dY, dZ, i, d0, d1, bu, I, d int32
	var d2, d3, bv, bw, aC, ac, R, d4, ad, aD, aE, d5, bx, d6, d7, aF int32
	var d8, by, bz, d9, bA, b, aG, ea, eb, bB, ec, D, ed, bC, S, v int32
	var ee, bD, ef, aH, eg, aI, z, eh, ei, ej, bE, bF, bG, bH, aJ, bI int32
	var bJ, bK, bL, bM, bN, bO, aK, ek, el, bP, bQ, bR, em, bS, en, eo int32
	var ep, bT, eq, bU, aL, aM, er, ae, es, et, eu, ev, ew, af, ex, ey int32
	var ez, e, bV, bW, eA, eB, eC, eD, eE, eF, eG, bX, eH, eI, bY, bZ int32
	var ag, b0, w, eJ, eK, eL, aN, b1, b2, T, b3, b4, aO, b5, b6, eM int32
	var b7, b8, aP, eN, b9, eO, eP, ca, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, ah, e2, e3, e4, e5, aQ, U, V, e6, E, aR, cb int32
	var e7, e8, cc, cd, W, ai, aj, e9, aS, fa, aT, A, fb, fc, fd, ce int32
	var cf, cg, ch, aU, ci, cj, ck, cl, cm, cn, co, aV, fe, ff, cp, cq int32
	var cr, fg, cs, fh, fi, ct, fj, cu, fk, cv, aW, aX, fl, ak, fm, fn int32
	var fo, fp, fq, al, fr, fs, ft, f, cw, cx, fu, fv, fw, fx, fy, fz int32
	var fA, cy, fB, fC, cz, cA, am, cB, x, fD, fE, fF, aY, cC, cD, X int32
	var cE, cF, aZ, cG, cH, fG, cI, cJ, a0, fH, cK, fI, fJ, cL, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, an, fW, fX, fY, fZ, f0 int32
	var f1, cM, a1, a2, J, F, f2, f3, g, K, f4, cN, f5, f6, f7, f8 int32
	var f9, ga, gb, cO, gc, gd, a3, a4, a5, cP, cQ, ge, gf, a6, a7, ao int32
	var cR, cS, a8, ap, gg, B, aq, ar, cT, cU, gh, gi, gj, gk, gl, gm int32
	var cV, cW, cX, cY, a9, cZ, c0, c1, c2, c3, c4, c5, ba, gn, gp, c6 int32
	var c7, c8, gq, c9, gr, da, db, bb, bc, bd, be, as, gs, Y, at, au int32
	var av, aw, gt, gu, gv, k, l, n, o, p, q, gw, gx, gy, gz, gA int32
	var gB, C, gC, gD, gE int32
	var dc, gF, gG, h, r, gH, L, ax, dd, de, df, dg, dh, di, bf, dj float64
	var dk, bg, gI, bh, gJ, dl, Z, aa, gK, N, ay, dm, dn, do, dp, dq float64
	var dr, bi, ds, dt, bj, gL, bk, gM, du, G, gN, bl, bm, gO, dv, O float64
	var gP, bn, bo, gQ, dw, ab, az, dx, dy, dz, dA, dB, dC, bp, dD, dE float64
	var bq, br, aA, aB, s, t float64
	var dF, dG, dH int64
	H = 0
	dc = float64(0)
	dI = m.G1
	if dI == 2 {
		goto n
	}
	j = l0
	P = H
	bs = H
	Q = H
	bt = H
	u = H
	h = dc
	r = dc
o:
	dT = m.G1
	if dT == 2 {
		goto p
	}
	i = H
q:
	d0 = m.G1
	if d0 == 0 {
		goto r
	}
	I = bs
	d = bt
s:
	d2 = m.G1
	if d2 == 0 {
		goto t
	}
	aC = P
	ac = I
	R = Q
u:
	d4 = m.G1
	if d4 == 0 {
		goto v
	}
	aE = aC
w:
	d5 = m.G1
	bx = 0
	if base.B2i32(d5 == bx)|base.B2i32(i == bx) != 0 {
		goto x
	}
y:
	d7 = m.G1
	if d7 == 0 {
		goto z
	}
	aF = aE
A:
	d8 = m.G1
	if d8 == 0 {
		goto B
	}
	b = j
	aG = ac
C:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(i == 1) != 0 {
		goto D
	}
	D = aF
E:
	ed = m.G1
	if ed == 0 {
		goto F
	}
	S = aG
	v = R
G:
	ee = m.G1
	if D != 0 {
		goto H
	}
	bD = 1
I:
	if bD != 0 {
		goto J
	}
	W = D
	ai = S
	aj = u
	aa = r
K:
	e9 = m.G1
	if e9 == 0 {
		goto L
	}
	aT = ai
	A = aj
M:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(i == 4) != 0 {
		goto N
	}
	N = aa
O:
	fd = m.G1
	if fd == 0 {
		goto P
	}
	aW = aT
	aX = A
	bj = N
Q:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
S:
	f0 = m.G1
	if f0 == 0 {
		goto T
	}
	cM = v
U:
	a1 = W
	a2 = aW
	J = cM
	F = aX
	G = bj
c:
	f2 = m.G1
	if f2 == 0 {
		goto V
	}
	g = a1
	K = a2
W:
	f4 = m.G1
	if K != 0 {
		goto X
	}
	cN = 1
Y:
	if cN != 0 {
		goto Z
	}
	bm = h
aa:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(i == 7) != 0 {
		goto ab
	}
	dv = bm
ac:
	O = dv
ad:
	ga = m.G1
	gb = m.G1
	if gb != 0 {
		goto ae
	}
	if base.F64_eq(O, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto af
	}
	if g < 0 {
		goto ag
	}
	gf = base.I32_div_u_s(g, int32(100))
	a6 = gf
ah:
	a7 = 2
	ao = g * 1461
	if g < 0 {
		goto ai
	}
	cR = int32(uint32(ao) >> (uint(a7) % 32))
aj:
	cS = a6>>(uint(a7)%32) + (cR - a6) + 1721120
	if base.F64_gt(O, base.F64_convert_i32_s(cS)) == 0 {
		a8 = ao
		ap = cS
		goto d
	}
	a8 = ao
	ap = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(g+4716), float64(365.25))), float64(122)), float64(1)), float64(-1524)))
d:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	B = ap - 1
	aq = a8
	ar = ap
	cT = gg & 128
ak:
	if cT != 0 {
		goto al
	}
	cU = 1
am:
	if cU != 0 {
		goto an
	}
	bo = O
ao:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(i == 9) != 0 {
		goto ap
	}
	dw = bo
aq:
	ab = dw
ar:
	gm = m.G1
	if gm != 0 {
		goto as
	}
	cV = d + 12
	cW = d + 8
	cX = d + 4
	az = base.F64_convert_i32_s(B)
	if uint32(B-538000001) < 3392967295 {
		goto e
	}
	if base.B2i32(base.F64_le(ab, az) == 0)&base.F64_ne(ab, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto e
	}
	cY = B << 2
	a9 = cY - 6884477
	if a9 < 0 {
		goto at
	}
	c2 = 146097
	c3 = base.I32_div_u_s(a9, c2)
	c4 = a9 - c3*c2
	c5 = c3
au:
	dH = base.I64_extend_i32_u(c4|3) * 2939745
	ba = base.I32_wrap_i64(dH)
	gn = base.B2i32(3598247879 < uint32(ba))
	*(*int32)(unsafe.Add(a, uint32(cV))) = base.I32_wrap_i64(int64(uint64(dH)>>32)) + c5*100 + gn
	gp = base.I32_div_u_s(ba, int32(11758980))
	c6 = gp*2141 + 197913
	c7 = int32(uint32(c6) >> 16)
	if 3598247879 < uint32(ba) {
		goto av
	}
	c8 = c7
aw:
	*(*int32)(unsafe.Add(a, uint32(cW))) = c8
	gq = base.I32_div_u_s(c6&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(cX))) = gq + 1
ax:
	gr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if gr == 29 {
		goto ay
	}
	da = 0
az:
	db = da
aA:
	bb = B
	bc = aq
	bd = ar
	be = F
	bq = ab
	br = G
	as = db
f:
	gs = m.G1
	if gs == 0 {
		goto aB
	}
	Y = as
	at = bb
	au = bc
	av = bd
	aw = be
	aA = bq
	aB = br
b:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(i == 10) != 0 {
		goto aC
	}
aD:
	gv = m.G1
	if gv == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 40
	dM = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(y)))
	dO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	dR = *(*int32)(unsafe.Add(a, uint32(y)+16))
	dS = *(*int32)(unsafe.Add(a, uint32(y)+28))
	gF = *(*float64)(unsafe.Add(a, uint32(y)+32))
	gG = *(*float64)(unsafe.Add(a, uint32(y)+20))
	j = dN
	P = dO
	bs = dP
	Q = dQ
	bt = dR
	u = dS
	h = gG
	r = gF
	goto o
a:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = q
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = d
	*(*float64)(unsafe.Add(a, uint32(C)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = p
	*(*float64)(unsafe.Add(a, uint32(C)+32)) = t
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 40
	m.StepsLeft = c
	return 0
p:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	i = dZ
	goto q
r:
	d1 = m.G0
	bu = d1 - 16
	m.G0 = bu
	I = base.B2i32(j == 0)
	d = bu
	goto s
t:
	if I != 0 {
		Y = j
		at = P
		au = I
		av = Q
		aw = u
		aA = h
		aB = r
		goto b
	}
	if j&3 != 0 {
		Y = j
		at = P
		au = I
		av = Q
		aw = u
		aA = h
		aB = r
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if d3&31 != 12 {
		Y = j
		at = P
		au = I
		av = Q
		aw = u
		aA = h
		aB = r
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bw = bv & -2
	aC = bw
	ac = bw
	R = bv
	goto u
v:
	ad = aC
aF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ad == 17163796 {
		aF = ad
		goto A
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	if aD != 0 {
		ad = aD
		goto aF
	}
	aE = aD
	goto w
x:
	m.StepsLeft = c - 1
	Fn2371(m, ac, 17163796)
	a = m.M
	c = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		k = j
		l = aE
		n = ac
		o = R
		p = u
		s = h
		t = r
		q = 0
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	by = j + 20
	bz = R & 1
	if bz != 0 {
		goto aG
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = d9
aH:
	b = bA
	aG = bz
	goto C
aG:
	bA = by
	goto aH
D:
	m.StepsLeft = c - 1
	eb = Fn364(m, b)
	a = m.M
	c = m.StepsLeft
	bB = 1
	ec = m.G1
	if ec == bB {
		k = b
		l = aF
		n = aG
		o = R
		p = u
		s = h
		t = r
		q = bB
		goto a
	}
	D = eb
	goto E
F:
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	S = bC & 128
	v = bC
	goto G
H:
	bD = ee
	goto I
J:
	ef = m.G1
	if ef == 0 {
		goto aI
	}
	aI = S
	z = u
aJ:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(i == 2) != 0 {
		goto aK
	}
	L = r
aL:
	ej = m.G1
	if ej == 0 {
		goto aM
	}
	aL = aI
	aM = z
	bg = L
aN:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(i == 3) != 0 {
		goto aO
	}
aP:
	aQ = D
	U = aL
	V = aM
	Z = bg
g:
	e6 = m.G1
	if e6 == 0 {
		goto aQ
	}
	W = aQ
	ai = U
	aj = V
	aa = Z
	goto K
aI:
	if S != 0 {
		aL = S
		aM = u
		bg = r
		goto aN
	}
	aH = v & 4
	if aH != 0 {
		aQ = D
		U = aH
		V = u
		Z = r
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = aH
	z = eg
	goto aJ
aK:
	m.StepsLeft = c - 1
	gH = Fn360(m, b)
	a = m.M
	c = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		k = b
		l = D
		n = aI
		o = v
		p = z
		s = h
		t = r
		q = 2
		goto a
	}
	L = gH
	goto aL
aM:
	bE = d + 12
	bF = d + 8
	bG = d + 4
	ax = base.F64_convert_i32_s(z)
	if uint32(z-538000001) < 3392967295 {
		goto h
	}
	if base.B2i32(base.F64_le(L, ax) == 0)&base.F64_ne(L, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto h
	}
	bH = z << 2
	aJ = bH - 6884477
	if aJ < 0 {
		goto aR
	}
	bL = 146097
	bM = base.I32_div_u_s(aJ, bL)
	bN = aJ - bM*bL
	bO = bM
aS:
	dF = base.I64_extend_i32_u(bN|3) * 2939745
	aK = base.I32_wrap_i64(dF)
	ek = base.B2i32(3598247879 < uint32(aK))
	*(*int32)(unsafe.Add(a, uint32(bE))) = base.I32_wrap_i64(int64(uint64(dF)>>32)) + bO*100 + ek
	el = base.I32_div_u_s(aK, int32(11758980))
	bP = el*2141 + 197913
	bQ = int32(uint32(bP) >> 16)
	if 3598247879 < uint32(aK) {
		goto aT
	}
	bR = bQ
aU:
	*(*int32)(unsafe.Add(a, uint32(bF))) = bR
	em = base.I32_div_u_s(bP&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(bG))) = em + 1
aV:
	en = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = eo | 4
	ep = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = ep << 17
	eq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bU = bT | eq<<22
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bU
	aQ = bT
	U = bU
	V = z
	Z = L
	goto g
h:
	if base.F64_gt(L, ax) != 0 {
		goto aW
	}
	dd = base.F64_floor(base.F64_div(base.F64_add(ax, float64(-1.86721625e+06)), float64(36524.25)))
	de = base.F64_sub(base.F64_add(dd, base.F64_convert_i32_s(z+1)), base.F64_floor(base.F64_mul(dd, float64(0.25))))
aX:
	df = base.F64_add(de, float64(1524))
	dg = float64(365.25)
	dh = base.F64_floor(base.F64_div(base.F64_add(df, float64(-122.1)), dg))
	di = base.F64_sub(df, base.F64_floor(base.F64_mul(dh, dg)))
	bf = base.F64_floor(base.F64_div(di, float64(30.6001)))
	bS = base.F64_le(bf, float64(13))
	if bS != 0 {
		goto aY
	}
	dj = float64(-4715)
aZ:
	*(*int32)(unsafe.Add(a, uint32(bE))) = base.I32_trunc_sat_f64_s(base.F64_add(dh, dj))
	if bS != 0 {
		goto a0
	}
	dk = float64(-13)
a1:
	*(*int32)(unsafe.Add(a, uint32(bF))) = base.I32_trunc_sat_f64_s(base.F64_add(bf, dk))
	*(*int32)(unsafe.Add(a, uint32(bG))) = base.I32_trunc_sat_f64_s(base.F64_sub(di, base.F64_floor(base.F64_mul(bf, float64(30.6001)))))
	goto aV
aR:
	bI = 6884476 - bH
	bJ = 146097
	bK = base.I32_div_u_s(bI, bJ)
	bN = bK*bJ - bI + 146096
	bO = bK ^ -1
	goto aS
aT:
	bR = bQ - 12
	goto aU
aW:
	de = ax
	goto aX
aY:
	dj = float64(-4716)
	goto aZ
a0:
	dk = float64(-1)
	goto a1
aO:
	ae = 0
	es = m.G1
	if es == 2 {
		goto a2
	}
	e = b
	bV = ae
	bW = ae
	bh = float64(0)
a3:
	eA = m.G1
	if eA == 2 {
		goto a4
	}
	bX = ae
a5:
	eH = m.G1
	if eH == 0 {
		goto a6
	}
	ag = bV
	b0 = ae
	w = bW
a7:
	eJ = m.G1
	if eJ == 0 {
		goto a8
	}
	aP = ag
a9:
	eN = m.G1
	b9 = 0
	if base.B2i32(eN == b9)|base.B2i32(bX == b9) != 0 {
		goto ba
	}
	dl = bh
bb:
	eP = m.G1
	if eP == 0 {
		goto bc
	}
i:
	eV = m.G1
	if eV == 0 {
		goto bd
	}
j:
	e5 = m.G1
	if e5 == 1 {
		k = b
		l = D
		n = aL
		o = v
		p = aM
		s = h
		t = bg
		q = 3
		goto a
	}
	goto aP
a2:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 20
	ew = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ew)))
	ex = *(*int32)(unsafe.Add(a, uint32(af)))
	ey = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gI = *(*float64)(unsafe.Add(a, uint32(af)+12))
	e = ex
	bV = ey
	bW = ez
	bh = gI
	goto a3
be:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = e
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aP
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = w
	*(*float64)(unsafe.Add(a, uint32(ah)+12)) = bh
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 20
	goto j
a4:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	bX = eG
	goto a5
a6:
	eI = m.G0
	bY = eI - 16
	m.G0 = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(e)))
	ag = bZ
	b0 = bZ & 4
	w = bY
	goto a7
a8:
	if b0 != 0 {
		goto i
	}
	if ag&2 != 0 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag | 2
	aN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b1 = 63
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	T = aN&b1 - b2 + int32(uint32(aN)>>12)&31*3600 + int32(uint32(aN)>>6)&b1*60
	b3 = 86400
	if 86399 < uint32(T) {
		goto bg
	}
	b4 = T
bh:
	if T < 0 {
		goto bi
	}
	aO = b4
bj:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aO
	b5 = aO
	b6 = b2
bk:
	eM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = b5 + b6
	if b7 < 0 {
		goto bl
	}
	b8 = base.B2i32(86399 < uint32(b7))
bm:
	aP = eM + b8
	goto a9
bf:
	eK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	eL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b5 = eL
	b6 = eK
	goto bk
bg:
	b4 = T - b3
	goto bh
bi:
	aO = T + b3
	goto bj
bl:
	b8 = -1
	goto bm
ba:
	m.StepsLeft = c - 1
	gJ = Fn360(m, e)
	a = m.M
	c = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto be
	}
	dl = gJ
	goto bb
bc:
	ca = 4
	m.StepsLeft = c - 1
	Fn361(m, aP, dl, w+12, w+8, w+ca)
	a = m.M
	c = m.StepsLeft
	eQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = eR | ca
	eS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	eT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = eS&131071 | eT<<22 | eU<<17
	goto i
bd:
	m.G0 = w + 16
	goto j
aQ:
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aR = base.I32_rem_s(E, int32(100))
	if E&3 == 0 {
		goto bn
	}
bo:
	cb = 0
	if E < cb {
		goto bp
	}
	e8 = base.I32_rem_u_s(E, int32(400))
	cc = e8
bq:
	if cc != 0 {
		goto br
	}
	cd = 6
bs:
	bb = E
	bc = U
	bd = aR
	be = V
	bq = h
	br = Z
	as = cd
	goto f
bn:
	if aR != 0 {
		bb = E
		bc = U
		bd = aR
		be = V
		bq = h
		br = Z
		as = 6
		goto f
	}
	goto bo
bp:
	e7 = base.I32_rem_u_s(E^-1, int32(400))
	cc = 399 - e7
	goto bq
br:
	cd = cb
	goto bs
L:
	if ai != 0 {
		aW = ai
		aX = aj
		bj = aa
		goto Q
	}
	aS = v & 4
	if aS != 0 {
		a1 = W
		a2 = aS
		J = v
		F = aj
		G = aa
		goto c
	}
	fa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = aS
	A = fa
	goto M
N:
	m.StepsLeft = c - 1
	gK = Fn360(m, b)
	a = m.M
	c = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		k = b
		l = W
		n = aT
		o = v
		p = A
		s = h
		t = aa
		q = 4
		goto a
	}
	N = gK
	goto O
P:
	ce = d + 12
	cf = d + 8
	cg = d + 4
	ay = base.F64_convert_i32_s(A)
	if uint32(A-538000001) < 3392967295 {
		goto k
	}
	if base.B2i32(base.F64_le(N, ay) == 0)&base.F64_ne(N, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto k
	}
	ch = A << 2
	aU = ch - 6884477
	if aU < 0 {
		goto bt
	}
	cl = 146097
	cm = base.I32_div_u_s(aU, cl)
	cn = aU - cm*cl
	co = cm
bu:
	dG = base.I64_extend_i32_u(cn|3) * 2939745
	aV = base.I32_wrap_i64(dG)
	fe = base.B2i32(3598247879 < uint32(aV))
	*(*int32)(unsafe.Add(a, uint32(ce))) = base.I32_wrap_i64(int64(uint64(dG)>>32)) + co*100 + fe
	ff = base.I32_div_u_s(aV, int32(11758980))
	cp = ff*2141 + 197913
	cq = int32(uint32(cp) >> 16)
	if 3598247879 < uint32(aV) {
		goto bv
	}
	cr = cq
bw:
	*(*int32)(unsafe.Add(a, uint32(cf))) = cr
	fg = base.I32_div_u_s(cp&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(cg))) = fg + 1
bx:
	fh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(b)))
	ct = fi | 4
	*(*int32)(unsafe.Add(a, uint32(b))) = ct
	fj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cu = fj << 17
	fk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cv = cu | fk<<22
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cv
	a1 = cu
	a2 = cv
	J = ct
	F = A
	G = N
	goto c
k:
	if base.F64_gt(N, ay) != 0 {
		goto by
	}
	dm = base.F64_floor(base.F64_div(base.F64_add(ay, float64(-1.86721625e+06)), float64(36524.25)))
	dn = base.F64_sub(base.F64_add(dm, base.F64_convert_i32_s(A+1)), base.F64_floor(base.F64_mul(dm, float64(0.25))))
bz:
	do = base.F64_add(dn, float64(1524))
	dp = float64(365.25)
	dq = base.F64_floor(base.F64_div(base.F64_add(do, float64(-122.1)), dp))
	dr = base.F64_sub(do, base.F64_floor(base.F64_mul(dq, dp)))
	bi = base.F64_floor(base.F64_div(dr, float64(30.6001)))
	cs = base.F64_le(bi, float64(13))
	if cs != 0 {
		goto bA
	}
	ds = float64(-4715)
bB:
	*(*int32)(unsafe.Add(a, uint32(ce))) = base.I32_trunc_sat_f64_s(base.F64_add(dq, ds))
	if cs != 0 {
		goto bC
	}
	dt = float64(-13)
bD:
	*(*int32)(unsafe.Add(a, uint32(cf))) = base.I32_trunc_sat_f64_s(base.F64_add(bi, dt))
	*(*int32)(unsafe.Add(a, uint32(cg))) = base.I32_trunc_sat_f64_s(base.F64_sub(dr, base.F64_floor(base.F64_mul(bi, float64(30.6001)))))
	goto bx
bt:
	ci = 6884476 - ch
	cj = 146097
	ck = base.I32_div_u_s(ci, cj)
	cn = ck*cj - ci + 146096
	co = ck ^ -1
	goto bu
bv:
	cr = cq - 12
	goto bw
by:
	dn = ay
	goto bz
bA:
	ds = float64(-4716)
	goto bB
bC:
	dt = float64(-1)
	goto bD
R:
	ak = 0
	fm = m.G1
	if fm == 2 {
		goto bE
	}
	f = b
	cw = ak
	cx = ak
	bk = float64(0)
bF:
	fu = m.G1
	if fu == 2 {
		goto bG
	}
	cy = ak
bH:
	fB = m.G1
	if fB == 0 {
		goto bI
	}
	am = cw
	cB = ak
	x = cx
bJ:
	fD = m.G1
	if fD == 0 {
		goto bK
	}
	a0 = am
bL:
	fH = m.G1
	cK = 0
	if base.B2i32(fH == cK)|base.B2i32(cy == cK) != 0 {
		goto bM
	}
	du = bk
bN:
	fJ = m.G1
	if fJ == 0 {
		goto bO
	}
l:
	fP = m.G1
	if fP == 0 {
		goto bP
	}
m:
	fZ = m.G1
	if fZ == 1 {
		k = b
		l = W
		n = aW
		o = v
		p = aX
		s = h
		t = bj
		q = 5
		goto a
	}
	goto S
bE:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 20
	fq = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(al)))
	fs = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(al)+8))
	gL = *(*float64)(unsafe.Add(a, uint32(al)+12))
	f = fr
	cw = fs
	cx = ft
	bk = gL
	goto bF
bQ:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(an))) = f
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(an)+12)) = bk
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 20
	goto m
bG:
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx - 4
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	cy = fA
	goto bH
bI:
	fC = m.G0
	cz = fC - 16
	m.G0 = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	am = cA
	cB = cA & 4
	x = cz
	goto bJ
bK:
	if cB != 0 {
		goto l
	}
	if am&2 != 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am | 2
	aY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cC = 63
	cD = *(*int32)(unsafe.Add(a, uint32(f)+28))
	X = aY&cC - cD + int32(uint32(aY)>>12)&31*3600 + int32(uint32(aY)>>6)&cC*60
	cE = 86400
	if 86399 < uint32(X) {
		goto bS
	}
	cF = X
bT:
	if X < 0 {
		goto bU
	}
	aZ = cF
bV:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aZ
	cG = aZ
	cH = cD
bW:
	fG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cI = cG + cH
	if cI < 0 {
		goto bX
	}
	cJ = base.B2i32(86399 < uint32(cI))
bY:
	a0 = fG + cJ
	goto bL
bR:
	fE = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cG = fF
	cH = fE
	goto bW
bS:
	cF = X - cE
	goto bT
bU:
	aZ = X + cE
	goto bV
bX:
	cJ = -1
	goto bY
bM:
	m.StepsLeft = c - 1
	gM = Fn360(m, f)
	a = m.M
	c = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		goto bQ
	}
	du = gM
	goto bN
bO:
	cL = 4
	m.StepsLeft = c - 1
	Fn361(m, a0, du, x+12, x+8, x+cL)
	a = m.M
	c = m.StepsLeft
	fK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = fL | cL
	fM = *(*int32)(unsafe.Add(a, uint32(f)+20))
	fN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = fM&131071 | fN<<22 | fO<<17
	goto l
bP:
	m.G0 = x + 16
	goto m
T:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)))
	cM = f1
	goto U
V:
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	g = f3
	K = J & 128
	goto W
X:
	cN = f4
	goto Y
Z:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(i == 6) != 0 {
		goto bZ
	}
	bl = h
b0:
	f7 = m.G1
	if f7 == 0 {
		O = bl
		goto ad
	}
	bm = bl
	goto aa
bZ:
	m.StepsLeft = c - 1
	gN = Fn360(m, b)
	a = m.M
	c = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		k = b
		l = g
		n = K
		o = J
		p = F
		s = h
		t = G
		q = 6
		goto a
	}
	bl = gN
	goto b0
ab:
	m.StepsLeft = c - 1
	gO = Fn360(m, b)
	a = m.M
	c = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		k = b
		l = g
		n = K
		o = J
		p = F
		s = bm
		t = G
		q = 7
		goto a
	}
	dv = gO
	goto ac
ae:
	B = g
	aq = K
	ar = J
	cT = K
	goto ak
af:
	if g < 0 {
		goto b1
	}
	gd = base.I32_div_u_s(g, int32(100))
	a3 = gd
b2:
	a4 = 2
	a5 = g * 1461
	if g < 0 {
		goto b3
	}
	cP = int32(uint32(a5) >> (uint(a4) % 32))
b4:
	a8 = a5
	ap = a3>>(uint(a4)%32) + (cP - a3) + 1721120
	goto d
b1:
	cO = -1
	gc = base.I32_div_u_s(g^cO, int32(100))
	a3 = gc ^ cO
	goto b2
b3:
	cP = a5 >> (uint(a4) % 32)
	goto b4
ag:
	cQ = -1
	ge = base.I32_div_u_s(g^cQ, int32(100))
	a6 = ge ^ cQ
	goto ah
ai:
	cR = ao >> (uint(a7) % 32)
	goto aj
al:
	cU = ga
	goto am
an:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(i == 8) != 0 {
		goto b5
	}
	bn = O
b6:
	gj = m.G1
	if gj == 0 {
		ab = bn
		goto ar
	}
	bo = bn
	goto ao
b5:
	m.StepsLeft = c - 1
	gP = Fn360(m, b)
	a = m.M
	c = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		k = b
		l = B
		n = aq
		o = ar
		p = F
		s = O
		t = G
		q = 8
		goto a
	}
	bn = gP
	goto b6
ap:
	m.StepsLeft = c - 1
	gQ = Fn360(m, b)
	a = m.M
	c = m.StepsLeft
	gl = m.G1
	if gl == 1 {
		k = b
		l = B
		n = aq
		o = ar
		p = F
		s = bo
		t = G
		q = 9
		goto a
	}
	dw = gQ
	goto aq
as:
	db = b
	goto aA
e:
	if base.F64_gt(ab, az) != 0 {
		goto b7
	}
	dx = base.F64_floor(base.F64_div(base.F64_add(az, float64(-1.86721625e+06)), float64(36524.25)))
	dy = base.F64_sub(base.F64_add(dx, base.F64_convert_i32_s(B+1)), base.F64_floor(base.F64_mul(dx, float64(0.25))))
b8:
	dz = base.F64_add(dy, float64(1524))
	dA = float64(365.25)
	dB = base.F64_floor(base.F64_div(base.F64_add(dz, float64(-122.1)), dA))
	dC = base.F64_sub(dz, base.F64_floor(base.F64_mul(dB, dA)))
	bp = base.F64_floor(base.F64_div(dC, float64(30.6001)))
	c9 = base.F64_le(bp, float64(13))
	if c9 != 0 {
		goto b9
	}
	dD = float64(-4715)
ca:
	*(*int32)(unsafe.Add(a, uint32(cV))) = base.I32_trunc_sat_f64_s(base.F64_add(dB, dD))
	if c9 != 0 {
		goto cb
	}
	dE = float64(-13)
cc:
	*(*int32)(unsafe.Add(a, uint32(cW))) = base.I32_trunc_sat_f64_s(base.F64_add(bp, dE))
	*(*int32)(unsafe.Add(a, uint32(cX))) = base.I32_trunc_sat_f64_s(base.F64_sub(dC, base.F64_floor(base.F64_mul(bp, float64(30.6001)))))
	goto ax
at:
	cZ = 6884476 - cY
	c0 = 146097
	c1 = base.I32_div_u_s(cZ, c0)
	c4 = c1*c0 - cZ + 146096
	c5 = c1 ^ -1
	goto au
av:
	c8 = c7 - 12
	goto aw
b7:
	dy = az
	goto b8
b9:
	dD = float64(-4716)
	goto ca
cb:
	dE = float64(-1)
	goto cc
ay:
	da = 6
	goto az
aB:
	m.G0 = d + 16
	m.StepsLeft = c
	return as
aC:
	m.StepsLeft = c - 1
	Fn2372(m, Y, 16855314)
	a = m.M
	c = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		k = Y
		l = at
		n = au
		o = av
		p = aw
		s = aA
		t = aB
		q = 10
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn339(m *base.Module, l0 int32) int32 {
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
	Y = D
	h = D
	t = D
	H = float64(0)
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
	J = bB
	N = I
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
	a7 = J
	U = bh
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
	aC = R
	aL = bk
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
	ai = aC
	aj = G
	ak = w
	am = aL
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
	aG = ai
	aH = aj
	aI = ak
	aM = am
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
	dk = *(*int32)(unsafe.Add(a, uint32(x)+4))
	dl = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dn = *(*int32)(unsafe.Add(a, uint32(x)+20))
	gf = *(*float64)(unsafe.Add(a, uint32(x)+24))
	do = *(*int32)(unsafe.Add(a, uint32(x)+32))
	dp = *(*int32)(unsafe.Add(a, uint32(x)+36))
	dq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	e = dj
	W = dk
	bm = dq
	bn = dl
	X = dm
	Y = dn
	h = dp
	t = do
	H = gf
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
		ai = Y
		aj = h
		ak = t
		am = H
		goto b
	}
	if e&3 != 0 {
		S = e
		af = W
		ag = O
		ah = X
		ai = Y
		aj = h
		ak = t
		am = H
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	if dB&31 != 12 {
		S = e
		af = W
		ag = O
		ah = X
		ai = Y
		aj = h
		ak = t
		am = H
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
	bq = base.B2i32(Z == 17163796)
	if Z == 17163796 {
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
	Fn2371(m, an, 17163796)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		j = e
		k = aQ
		l = an
		n = v
		o = aR
		p = h
		q = t
		s = H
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
	dJ = Fn364(m, y)
	a = m.M
	b = m.StepsLeft
	bw = 1
	dK = m.G1
	if dK == bw {
		j = e
		k = y
		l = aS
		n = v
		o = E
		p = h
		q = t
		s = H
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
		J = E
		N = H
		goto T
	}
	gg = *(*float64)(unsafe.Add(a, _consts[6]))
	I = gg
	goto G
H:
	m.StepsLeft = b - 1
	dO = Fn366(m, e, I)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = e
		k = y
		l = F
		n = v
		o = E
		p = h
		q = t
		s = I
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
		aG = E
		aH = h
		aI = t
		aM = I
		goto c
	}
	if u&3 != 0 {
		al = u
		aD = y
		aE = F
		aF = v
		aG = E
		aH = h
		aI = t
		aM = I
		goto c
	}
	dR = *(*int32)(unsafe.Add(a, uint32(u)))
	if dR&31 != 12 {
		al = u
		aD = y
		aE = F
		aF = v
		aG = E
		aH = h
		aI = t
		aM = I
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
	bz = base.B2i32(aa == 17163796)
	if aa == 17163796 {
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
	Fn2371(m, ao, 17163796)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		j = u
		k = aW
		l = ao
		n = ap
		o = aX
		p = h
		q = t
		s = I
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
	d3 = Fn6292(m, 16838107, 5)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		j = aq
		k = c
		l = ar
		n = ab
		o = J
		p = h
		q = w
		s = N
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
	d7 = Fn358(m, c)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		j = aq
		k = c
		l = ar
		n = z
		o = J
		p = h
		q = w
		s = N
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
		a7 = J
		U = N
		goto d
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = eb
	goto af
ag:
	m.StepsLeft = b - 1
	gh = Fn360(m, c)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		j = K
		k = c
		l = P
		n = z
		o = J
		p = G
		q = w
		s = N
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
	a7 = b0
	U = T
	goto d
f:
	if base.F64_gt(T, aJ) != 0 {
		goto aY
	}
	cU = base.F64_floor(base.F64_div(base.F64_add(aJ, float64(-1.86721625e+06)), float64(36524.25)))
	cV = base.F64_sub(base.F64_add(cU, base.F64_convert_i32_s(K+1)), base.F64_floor(base.F64_mul(cU, float64(0.25))))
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
	cV = aJ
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
		o = J
		p = G
		q = w
		s = bh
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
	et = *(*int32)(unsafe.Add(a, uint32(au)+4))
	eu = *(*int32)(unsafe.Add(a, uint32(au)+8))
	gi = *(*float64)(unsafe.Add(a, uint32(au)+12))
	f = es
	b3 = et
	b4 = eu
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
	gj = Fn360(m, f)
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
	Fn361(m, a4, c2, A+12, A+8, A+ci)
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
		aC = R
		aL = U
		goto e
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = e4
	goto ap
aq:
	m.StepsLeft = b - 1
	gk = Fn360(m, c)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		j = Q
		k = c
		l = L
		n = z
		o = R
		p = G
		q = w
		s = U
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
	aC = cz
	aL = V
	goto e
i:
	if base.F64_gt(V, aK) != 0 {
		goto bu
	}
	c3 = base.F64_floor(base.F64_div(base.F64_add(aK, float64(-1.86721625e+06)), float64(36524.25)))
	c4 = base.F64_sub(base.F64_add(c3, base.F64_convert_i32_s(L+1)), base.F64_floor(base.F64_mul(c3, float64(0.25))))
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
	c4 = aK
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
		o = R
		p = G
		q = w
		s = bk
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
	fl = *(*int32)(unsafe.Add(a, uint32(az)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(az)+8))
	gl = *(*float64)(unsafe.Add(a, uint32(az)+12))
	g = fk
	cB = fl
	cC = fm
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
	gm = Fn360(m, g)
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
	Fn361(m, bd, db, B+12, B+8, B+cQ)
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
	fX = Fn6978(m, w, z, 3, d)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		j = be
		k = c
		l = ae
		n = z
		o = aC
		p = G
		q = w
		s = aL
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
	Fn2372(m, S, 16855314)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		j = S
		k = af
		l = ag
		n = ah
		o = ai
		p = aj
		q = ak
		s = am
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
	Fn2372(m, al, 16855314)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		j = al
		k = aD
		l = aE
		n = aF
		o = aG
		p = aH
		q = aI
		s = aM
		r = 12
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bF = Fn968(m, b)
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
	bO = Fn8209(m, Y)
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
	bN = Fn8212(m, W, Y)
	a = m.M
	d = m.StepsLeft
	u = bN
	goto ak
r:
	aM = bW
	goto s
u:
	m.StepsLeft = d - 1
	bY = Fn968(m, b)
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
	b6 = Fn968(m, b)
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
	ck = Fn8209(m, am)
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
	cj = Fn8212(m, ak, am)
	a = m.M
	d = m.StepsLeft
	z = cj
	goto ar
M:
	a6 = 0
	m.StepsLeft = d - 1
	cr = Fn707(m, b, c, a6, a6)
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
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 16870156
	*(*int32)(unsafe.Add(a, uint32(b))) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16944621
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
func Fn771(m *base.Module, l0 int32) {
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
	cG = *(*int32)(unsafe.Add(a, _consts[9]))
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
	R = 16841099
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
	c8 = *(*int32)(unsafe.Add(a, _consts[10]))
	aA = c8
	goto aC
aD:
	m.StepsLeft = d - 1
	da = Fn5881(m, aA, R, ay, az)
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
	dq = Fn6978(m, A, v, aC, T)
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
	X = 16784336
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
	dS = *(*int32)(unsafe.Add(a, _consts[10]))
	aL = dS
	goto aN
aO:
	m.StepsLeft = d - 1
	dU = Fn5881(m, aL, X, aJ, aK)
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
	ea = Fn6978(m, C, v, bL, Z)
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
	ad = 16825605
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
	eB = *(*int32)(unsafe.Add(a, _consts[10]))
	aW = eB
	goto aY
aZ:
	m.StepsLeft = d - 1
	eD = Fn5881(m, aW, ad, aU, aV)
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
	eT = Fn6978(m, F, v, bY, af)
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
	am = 16866496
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
	fm = *(*int32)(unsafe.Add(a, _consts[10]))
	a8 = fm
	goto a9
ba:
	m.StepsLeft = d - 1
	fo = Fn5881(m, a8, am, a6, a7)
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
	fE = Fn6978(m, ap, v, cc, e)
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
func Fn831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var C, aJ, aK, aL, aM, aN, n, aO, aP, aQ, aR, aS, aT, aU, aV, b int32
	var k, f, z, ac, P, Q, E, aW, aX, aY, aZ, a0, a1, a2, l, a3 int32
	var a4, F, a5, ad, a6, a7, e, a8, ae, a9, af, ba, bb, G, R, bc int32
	var bd, ag, be, g, bf, ah, ai, bg, aj, ak, bh, bi, H, S, bj, bk int32
	var bl, h, bm, al, bn, bo, am, T, bp, bq, br, x, bs, bt, I, bu int32
	var bv, bw, i, bx, an, by, bz, bA, J, bB, bC, bD, c, bE, ao, ap int32
	var bF, bG, bH, bI, D, bJ, aq, bK, bL, bM, U, bN, V, bO, bP, K int32
	var bQ, bR, bS, j, bT, ar, bU, bV, as, at, au, L, bW, bX, av, W int32
	var bY, bZ, b0, X, b1, b2, b3, N, b4, o, p, q, r, s, t, b5 int32
	var b6, b7, b8, b9, ca, u, cb, cc, cd int32
	var aw, ce, cf, Y, y, ax, cg, ay, Z, az, ch, aA, aa, aB, ci, aC int64
	var O, aD, cj, aE, ab, aF, ck, cl, aG, aH, A, B, aI, cm, cn, co int64
	var v, w int64
	C = 0
	aw = 0
	aJ = m.G1
	if aJ == 2 {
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
	Y = aw
	y = aw
c:
	aW = m.G1
	if aW == 2 {
		goto d
	}
	l = C
e:
	a3 = m.G1
	if a3 == 0 {
		goto f
	}
	F = ac
g:
	a5 = m.G1
	ad = 0
	if base.B2i32(a5 == ad)|base.B2i32(l == ad) != 0 {
		goto h
	}
	e = Q
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	G = F
	R = P
	Z = Y
k:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(l == 1) != 0 {
		goto l
	}
	g = G
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	H = R
	S = E
	aa = Z
o:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(l == 2) != 0 {
		goto p
	}
	h = H
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	T = S
	O = aa
s:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(l == 3) != 0 {
		goto t
	}
	x = T
u:
	bs = m.G1
	if bs == 0 {
		goto v
	}
	I = g
w:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(l == 4) != 0 {
		goto x
	}
	i = h
y:
	bx = m.G1
	if bx == 0 {
		goto z
	}
	J = I
	ab = O
A:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 5) != 0 {
		goto B
	}
	c = J
C:
	bE = m.G1
	if bE == 0 {
		goto D
	}
	D = i
	A = ab
	B = y
E:
	bJ = m.G1
	if D != 0 {
		goto F
	}
	aq = 1
G:
	if aq != 0 {
		goto H
	}
	V = D
I:
	bO = m.G1
	if bO == 0 {
		goto J
	}
	K = k
K:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(l == 7) != 0 {
		goto L
	}
	j = V
M:
	bT = m.G1
	if bT == 0 {
		goto N
	}
	at = K
O:
	au = at
	L = j
P:
	bW = m.G1
	if bW == 0 {
		goto Q
	}
	W = au
R:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(l == 8) != 0 {
		goto S
	}
	X = W
T:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(l == 9) != 0 {
		goto U
	}
	N = b
V:
	b4 = m.G1
	if b4 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 48
	aN = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(n)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ce = *(*int64)(unsafe.Add(a, uint32(n)+32))
	cf = *(*int64)(unsafe.Add(a, uint32(n)+40))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	b = aO
	k = aV
	f = aP
	z = aQ
	ac = aR
	P = aS
	Q = aT
	E = aU
	Y = ce
	y = cf
	goto c
a:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = t
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ca)))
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
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 48
	m.StepsLeft = d
	return 0
d:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	l = a2
	goto e
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	F = a4
	goto g
h:
	m.StepsLeft = d - 1
	a6 = Fn4221(m, F, 48, 28)
	a = m.M
	d = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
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
	e = a6
	goto i
j:
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = ax
	*(*int64)(unsafe.Add(a, uint32(e+12))) = ax
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 12288
	cg = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = cg
	ay = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 42
	ae = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ae + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	af = a9 << 15
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = af | ba&32767
	bb = *(*int32)(unsafe.Add(a, uint32(b)+204))
	G = bb
	R = af
	Z = ay
	goto k
l:
	m.StepsLeft = d - 1
	bd = Fn4221(m, G, 43, 36)
	a = m.M
	d = m.StepsLeft
	ag = 1
	be = m.G1
	if be == ag {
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
	g = bd
	goto m
n:
	az = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = az
	*(*int64)(unsafe.Add(a, uint32(g+12))) = az
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 11008
	ch = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = ch
	aA = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = aA
	ah = *(*int32)(unsafe.Add(a, uint32(b)+208))
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ah + ai
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ai
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ah
	ak = bg << 15
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ak | bh&32767
	bi = *(*int32)(unsafe.Add(a, uint32(b)+204))
	H = bi
	S = ak
	aa = aA
	goto o
p:
	m.StepsLeft = d - 1
	bk = Fn4221(m, H, 48, 28)
	a = m.M
	d = m.StepsLeft
	bl = m.G1
	if bl == 1 {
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
	h = bk
	goto q
r:
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(h+4))) = aB
	*(*int64)(unsafe.Add(a, uint32(h+12))) = aB
	*(*int32)(unsafe.Add(a, uint32(h+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = 12288
	ci = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = ci
	aC = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 134
	al = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = al + 1
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	am = bn&32767 | bo<<15
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	T = am
	O = aC
	goto s
t:
	m.StepsLeft = d - 1
	bq = Fn815(m, b, g, h)
	a = m.M
	d = m.StepsLeft
	br = m.G1
	if br == 1 {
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
	x = bq
	goto u
v:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+204))
	I = bt
	goto w
x:
	m.StepsLeft = d - 1
	bv = Fn4221(m, I, 48, 28)
	a = m.M
	d = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		o = k
		p = I
		q = h
		r = e
		s = x
		v = O
		w = y
		t = 4
		goto a
	}
	i = bv
	goto y
z:
	aD = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = aD
	*(*int64)(unsafe.Add(a, uint32(i+12))) = aD
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 12288
	cj = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = cj
	aE = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = 38
	an = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = an + 1
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(i))) = by&32767 | bz<<15
	bA = *(*int32)(unsafe.Add(a, uint32(b)+204))
	J = bA
	ab = aE
	goto A
B:
	m.StepsLeft = d - 1
	bC = Fn4221(m, J, 79, 52)
	a = m.M
	d = m.StepsLeft
	bD = m.G1
	if bD == 1 {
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
	c = bC
	goto C
D:
	aF = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aF
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aF
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 20224
	ck = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = cl
	ao = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ao
	bF = *(*int32)(unsafe.Add(a, uint32(z)))
	aG = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = aG
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = bG&32767 | bF<<15
	aH = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = aH
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	bI = bH & 254
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(bI)
	D = base.B2i32(k == ap)
	A = aG
	B = aH
	goto E
F:
	aq = bJ
	goto G
H:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(l == 6) != 0 {
		goto X
	}
	U = D
Y:
	bN = m.G1
	if bN == 0 {
		au = k
		L = U
		goto P
	}
	V = U
	goto I
X:
	m.StepsLeft = d - 1
	bL = Fn890(m, b, k, e, z)
	a = m.M
	d = m.StepsLeft
	bM = m.G1
	if bM == 1 {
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
	U = bL
	goto Y
J:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+204))
	K = bP
	goto K
L:
	m.StepsLeft = d - 1
	bR = Fn4221(m, K, 78, 44)
	a = m.M
	d = m.StepsLeft
	bS = m.G1
	if bS == 1 {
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
	j = bR
	goto M
N:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(j+4))) = aI
	*(*int64)(unsafe.Add(a, uint32(j+12))) = aI
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = 19968
	cm = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = cn
	ar = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ar
	bU = *(*int32)(unsafe.Add(a, uint32(j)))
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	as = bU&32767 | bV<<15
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = A
	*(*int64)(unsafe.Add(a, uint32(j)+36)) = B
	at = as
	goto O
Q:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	av = bX | 1
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(av)
	W = av
	goto R
S:
	m.StepsLeft = d - 1
	bZ = Fn828(m, b, x, f)
	a = m.M
	d = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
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
	X = bZ
	goto T
U:
	m.StepsLeft = d - 1
	b2 = Fn829(m, b, L, X, z)
	a = m.M
	d = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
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
	N = b2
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
	co = *(*int64)(unsafe.Add(a, uint32(N)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = co
	goto aa
}
func Fn878(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, dz, dA, dB, dC, dD, u, dE, dF, dG, dH, dI, dJ, dK, d, c int32
	var bV, bW, bX, A, bY, dL, dM, dN, dO, dP, dQ, dR, k, dS, dT, bZ int32
	var b0, b1, U, B, l, g, dU, b2, dV, b3, aK, V, dW, aL, dX, dY int32
	var b4, aM, b5, b6, b7, C, b8, b9, ca, dZ, cb, aN, cc, cd, ce, cf int32
	var aO, aP, cg, aQ, d0, W, D, ch, d1, aR, ci, d2, cj, ck, d3, aS int32
	var cl, d4, cm, aT, d5, cn, co, aU, cp, cq, aV, X, d6, cr, cs, d7 int32
	var ct, aW, d8, cu, d9, aX, aY, Y, aZ, a0, ea, cv, cw, a1, a2, a3 int32
	var Z, cx, eb, cy, ec, ed, E, F, cz, ee, a4, cA, ef, cB, cC, cD int32
	var eg, a5, cE, eh, cF, a6, G, cG, cH, a7, ei, cI, aa, ej, a8, H int32
	var ek, a9, cJ, el, em, ba, cK, en, eo, bb, cL, ep, eq, cM, ab, er int32
	var bc, I, es, cN, et, eu, bd, ev, ac, ew, ad, be, bf, bg, ae, ex int32
	var cO, cP, ey, ez, eA, eB, eC, af, eD, eE, eF, eG, ag, bh, bi, cQ int32
	var eH, eI, eJ, eK, eL, eM, eN, cR, eO, eP, bj, eQ, cS, eR, eS, cT int32
	var eT, eU, eV, eW, eX, eY, eZ, ah, e0, e1, e2, cU, e3, bk, e4, e5 int32
	var e6, ai, aj, ak, al, e7, bl, e8, e9, cV, fa, fb, fc, am, bm, bn int32
	var J, K, fd, fe, cW, L, f, ff, N, fg, fh, fi, an, fj, cX, fk int32
	var fl, x, O, ao, fm, cY, ap, fn, fo, fp, bo, fq, fr, cZ, aq, bp int32
	var c0, fs, c1, c2, c3, c4, c5, c6, bq, br, ft, bs, fu, bt, ar, as int32
	var y, fv, at, fw, fx, fy, i, fz, fA, c7, fB, fC, P, z, au, av int32
	var fD, c8, aw, fE, fF, fG, bu, fH, fI, c9, bv, ax, da, fJ, j, e int32
	var bw, bx, ay, az, fK, aA, by, bz, fL, db, dc, bA, bB, bC, aB, dd int32
	var fM, de, fN, fO, Q, R, df, fP, bD, dg, fQ, dh, di, dj, fR, bE int32
	var dk, fS, dl, bF, aC, fT, dm, aD, fU, bG, S, fV, bH, dn, fW, fX int32
	var bI, do, fY, fZ, bJ, dp, f0, f1, dq, aE, f2, bK, T, f3, dr, f4 int32
	var f5, bL, f6, aF, f7, aG, bM, bN, f8, ds, f9, ga, gb, gc, gd, aH int32
	var ge, gf, gg, gh, aI, bO, bP, dt, gi, gj, gk, gl, gm, gn, gp, du int32
	var gq, gr, bQ, gs, dv, gt, gu, dw, gv, gw, gx, gy, gz, gA, gB, aJ int32
	var gC, gD, gE, dx, gF, bR, gG, gH, gI, bS, bT, bU, gJ, dy, gK, gL int32
	var gM, gN, gO, h, gP, n, o, p, q, r, s, t, gQ, gR, gS, gT int32
	var gU, gV, v, gW, gX, gY int32
	_ = gK
	w = 0
	dz = m.G1
	if dz == 2 {
		goto C
	}
	d = l0
	c = l1
	bV = w
	bW = w
	bX = w
	A = w
	bY = w
D:
	dL = m.G1
	if dL == 2 {
		goto E
	}
	k = w
F:
	dS = m.G1
	if dS == 0 {
		goto G
	}
	U = bV
	B = bW
	l = bX
	g = bY
H:
	dU = m.G1
	if dU == 0 {
		goto I
	}
	aK = U
	V = B
J:
	dW = m.G1
	if dW == 0 {
		goto K
	}
	ad = c
	be = aK
	bf = V
	bg = l
	ae = A
L:
	ex = m.G1
	cO = 0
	if base.B2i32(ex == cO)|base.B2i32(k == cO) != 0 {
		goto M
	}
	bk = ad
N:
	e4 = m.G1
	if e4 == 0 {
		goto O
	}
	ai = bk
	aj = be
	ak = bf
	al = bg
P:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(k == 1) != 0 {
		goto Q
	}
	cV = ai
R:
	fa = m.G1
	if fa == 0 {
		goto S
	}
	am = cV
	bm = aj
	bn = ak
	J = al
	K = ae
l:
	fd = m.G1
	if fd == 0 {
		goto T
	}
	L = bm
	f = bn
U:
	ff = m.G1
	if ff == 0 {
		goto V
	}
	N = am
W:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(k == 2) != 0 {
		goto X
	}
Y:
	fi = m.G1
	if fi == 0 {
		c5 = N
		c6 = L
		bq = J
		br = K
		goto Z
	}
	an = N
aa:
	fj = m.G1
	if fj == 0 {
		goto ab
	}
	x = L
	O = J
	ao = K
ac:
	fm = m.G1
	if fm == 0 {
		goto ad
	}
	ap = ao
ae:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(k == 3) != 0 {
		goto af
	}
	bo = O
ag:
	fq = m.G1
	if fq == 0 {
		goto ah
	}
	cZ = x
ai:
	aq = cZ
	bp = bo
	c0 = ap
aj:
	fs = m.G1
	if fs == 0 {
		goto ak
	}
	c3 = aq
	c4 = c0
al:
	c5 = an
	c6 = c3
	bq = bp
	br = c4
Z:
	ft = m.G1
	if ft == 0 {
		goto am
	}
	ar = c5
	as = c6
	y = f
an:
	fv = m.G1
	if fv == 0 {
		goto ao
	}
	at = ar
ap:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(k == 4) != 0 {
		goto aq
	}
ar:
	fy = m.G1
	if fy == 0 {
		h = y
		goto a
	}
	i = at
as:
	fz = m.G1
	if fz == 0 {
		goto at
	}
	P = d
	z = as
	au = bq
	av = br
au:
	fD = m.G1
	if fD == 0 {
		goto av
	}
	aw = av
aw:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(k == 5) != 0 {
		goto ax
	}
	bu = P
ay:
	fH = m.G1
	if fH == 0 {
		goto az
	}
	c9 = z
aA:
	bv = bu
	ax = c9
	da = aw
aB:
	fJ = m.G1
	if fJ == 0 {
		goto aC
	}
	j = bv
	e = i
	bw = ax
	bx = y
	ay = au
	az = da
m:
	fK = m.G1
	if fK == 0 {
		goto aD
	}
	aG = e
	bM = bw
	bN = bx
aE:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(k == 6) != 0 {
		goto aF
	}
	bR = aG
aG:
	gG = m.G1
	if gG == 0 {
		goto aH
	}
	bS = bR
	bT = bM
	bU = bN
aI:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(k == 7) != 0 {
		goto aJ
	}
aK:
	gM = m.G1
	if gM == 0 {
		goto aL
	}
aM:
	h = bU
a:
	gP = m.G1
	if gP == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 28
	dD = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(u)))
	dF = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(u)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dJ = *(*int32)(unsafe.Add(a, uint32(u)+24))
	dK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = dE
	c = dK
	bV = dF
	bW = dG
	bX = dH
	A = dI
	bY = dJ
	goto D
b:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = t
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = g
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 28
	m.StepsLeft = b
	return 0
E:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	k = dR
	goto F
G:
	dT = m.G0
	bZ = dT + -64
	m.G0 = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	U = base.B2i32(uint32(b1) < 2)
	B = b0
	l = b1
	g = bZ
	goto H
I:
	if U != 0 {
		j = d
		e = c
		bw = U
		bx = B
		ay = l
		az = A
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dV = base.B2i32(b2 == 0)
	if b2 == 0 {
		j = d
		e = c
		bw = dV
		bx = B
		ay = l
		az = A
		goto m
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	aK = base.B2i32(uint32(b3) < 2)
	V = b3
	goto J
K:
	if aK != 0 {
		C = A
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dX = base.B2i32(aL <= 0)
	if aL <= 0 {
		C = dX
		goto n
	}
	dY = *(*int32)(unsafe.Add(a, uint32(V)))
	b4 = aL
	aM = dY
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	b6 = base.B2i32(b5 == c)
	if b5 == c {
		cG = l
		cH = b6
		goto o
	}
	b7 = b4 - 1
	if b7 != 0 {
		b4 = b7
		aM = aM + 4
		goto aO
	}
	C = b6
n:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b9 = 0
	ca = base.B2i32(b8 <= b9)
	if ca == b9 {
		goto aP
	}
	aO = ca
	aP = l
aQ:
	cg = *(*int32)(unsafe.Add(a, uint32(d+128)))
	aQ = *(*int32)(unsafe.Add(a, uint32(cg+4)))
	if 2 <= uint32(aQ) {
		goto aR
	}
	cn = aQ
aS:
	co = 0
	if cn != 1 {
		aY = co
		goto c
	}
	if uint32(c) < 3904 {
		goto p
	}
	if c&14 != 0 {
		goto p
	}
	if 4294967285 < uint32(int32(uint32(c)>>4)-253) {
		aY = co
		goto c
	}
p:
	aU = 0
	cp = *(*int32)(unsafe.Add(a, uint32(d+236)))
	if cp == aU {
		aX = aU
		goto q
	}
	cq = cp
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = 4
	X = *(*int32)(unsafe.Add(a, uint32(cq+aV)))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(X+84))))
	cr = d6 & 31
	if base.B2i32(uint32(aV) <= uint32(cr-aV))&base.B2i32(cr != 2) != 0 {
		aX = aU
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if cs == 0 {
		goto r
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(X+24)))
	ct = cs
	aW = d7
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if c != d8 {
		goto aV
	}
	aX = 1
q:
	Y = aX
s:
	if Y != 0 {
		am = c
		bm = Y
		bn = aO
		J = aP
		K = C
		goto l
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+128))
	ea = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(a0)))
	cw = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	if cw == aZ {
		E = cv
		F = aZ
		goto d
	}
	a1 = cv
	a2 = ea
	a3 = cw
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if 2 <= uint32(Z) {
		goto aX
	}
	if Z != 1 {
		E = a1
		F = a3
		goto d
	}
	ec = *(*int32)(unsafe.Add(a, uint32(d)+236))
	m.StepsLeft = b - 1
	ed = Fn3784(m, c, ec)
	a = m.M
	b = m.StepsLeft
	G = ed
e:
	if G != 0 {
		am = c
		bm = G
		bn = aO
		J = aP
		K = C
		goto l
	}
	h = 1
	goto a
o:
	a7 = 1
	if c == 3889 {
		h = a7
		goto a
	}
	ei = base.B2i32(uint32(c) < 175)
	if uint32(c) < 175 {
		ac = ei
		goto f
	}
	cI = c & 14
	if cI != 0 {
		ac = cI
		goto f
	}
	aa = 0
	ej = m.G0
	a8 = ej - 16
	if 174 < uint32(c) {
		goto aY
	}
	H = c
aZ:
	if H == 0 {
		bc = aa
		goto t
	}
	ek = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(ek) <= uint32(H) {
		bc = aa
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = a9
	cJ = a9 + 20
	el = int32(*(*uint8)(unsafe.Add(a, uint32(a9+16))))
	if el&1 == 0 {
		goto a0
	}
	ba = cJ
a1:
	cK = int32(uint32(H) >> 9)
	en = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(en) <= uint32(cK) {
		ab = aa
		goto u
	}
	eo = *(*int32)(unsafe.Add(a, uint32(ba+4)))
	bb = *(*int32)(unsafe.Add(a, uint32(eo+cK<<2)))
	if bb == 0 {
		ab = aa
		goto u
	}
	cL = bb + 20
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bb+16))))
	if ep&1 != 0 {
		goto a2
	}
	eq = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = eq
a3:
	ab = cM + H&511<<3 + 8
u:
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a8 + 12
	if ab == 0 {
		goto a4
	}
	er = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	bc = er
t:
	I = bc
a5:
	es = base.B2i32(I == 0)
	if I == 0 {
		ac = es
		goto f
	}
	cN = I + 16
	et = int32(*(*uint8)(unsafe.Add(a, uint32(I)+1)))
	if et&32 != 0 {
		goto a6
	}
	bd = cN
a7:
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if ev == 95 {
		h = a7
		goto a
	}
	ac = bd
f:
	ew = *(*int32)(unsafe.Add(a, uint32(d)+156))
	ad = ew
	be = ac
	bf = a7
	bg = cG
	ae = cH
	goto L
aP:
	dZ = *(*int32)(unsafe.Add(a, uint32(l)))
	cb = b8
	aN = dZ
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aN)))
	cd = base.B2i32(cc == c)
	if cc == c {
		cG = cd
		cH = C
		goto o
	}
	ce = aN + 4
	cf = cb - 1
	if cf != 0 {
		cb = cf
		aN = ce
		goto a8
	}
	aO = ce
	aP = cd
	goto aQ
c:
	Y = aY
	goto s
a9:
	aY = 1
	goto c
aR:
	d0 = *(*int32)(unsafe.Add(a, uint32(cg)))
	W = aQ
	D = d0
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(D) < 2 {
		goto v
	}
	ch = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if ch <= 0 {
		goto v
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(D)))
	aR = d1
	ci = ch
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if c == d2 {
		goto bc
	}
	cj = ci - 1
	if cj != 0 {
		aR = aR + 4
		ci = cj
		goto bb
	}
v:
	ck = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if 0 < ck {
		goto bd
	}
be:
	aT = *(*int32)(unsafe.Add(a, uint32(W+12)))
	d5 = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if 1 < uint32(aT) {
		W = aT
		D = d5
		goto ba
	}
	cn = aT
	goto aS
bc:
	Y = 1
	goto s
bd:
	d3 = *(*int32)(unsafe.Add(a, uint32(W)))
	aS = 0
	cl = ck
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(aS+d3)))
	if d4 == c {
		goto a9
	}
	cm = cl - 1
	if cm != 0 {
		aS = aS + 4
		cl = cm
		goto bf
	}
	goto be
r:
	d9 = *(*int32)(unsafe.Add(a, uint32(X+104)))
	cq = d9
	goto aT
aV:
	cu = ct - 1
	if cu != 0 {
		ct = cu
		aW = aW + 4
		goto aU
	}
	goto r
d:
	if uint32(E) < 2 {
		goto w
	}
	cz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if cz <= 0 {
		goto w
	}
	ee = *(*int32)(unsafe.Add(a, uint32(E)))
	a4 = ee
	cA = cz
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = *(*int32)(unsafe.Add(a, uint32(a4)))
	if c == ef {
		goto bh
	}
	cB = cA - 1
	if cB != 0 {
		a4 = a4 + 4
		cA = cB
		goto bg
	}
w:
	cC = 0
	if uint32(F) < 2 {
		a6 = cC
		goto g
	}
	cD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if cD <= 0 {
		a6 = cC
		goto g
	}
	eg = *(*int32)(unsafe.Add(a, uint32(F)))
	a5 = 0
	cE = cD
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = *(*int32)(unsafe.Add(a, uint32(a5+eg)))
	if eh == c {
		goto bj
	}
	cF = cE - 1
	if cF != 0 {
		a5 = a5 + 4
		cE = cF
		goto bi
	}
	G = 0
	goto e
aX:
	cx = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if a2 != 0 {
		goto bk
	}
	cy = 0
bl:
	if Z != 0 {
		a1 = cx
		a2 = cy
		a3 = Z
		goto aW
	}
	E = cx
	F = aZ
	goto d
bk:
	eb = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	cy = eb
	goto bl
bh:
	G = 1
	goto e
g:
	G = a6
	goto e
bj:
	a6 = 1
	goto g
aY:
	H = int32(uint32(c) >> 4)
	goto aZ
a0:
	em = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ba = em
	goto a1
a2:
	cM = cL
	goto a3
a4:
	I = 0
	goto a5
a6:
	eu = *(*int32)(unsafe.Add(a, uint32(cN)))
	bd = eu
	goto a7
M:
	cP = 0
	ey = m.G1
	if ey == 2 {
		goto bm
	}
	ag = 16860120
	bh = 24
	bi = ad
	cQ = cP
bn:
	eH = m.G1
	if eH == 2 {
		goto bo
	}
	cR = cP
bp:
	eO = m.G1
	if eO == 0 {
		goto bq
	}
	bj = cQ
br:
	eQ = m.G1
	cS = 0
	if base.B2i32(eQ == cS)|base.B2i32(cR == cS) != 0 {
		goto bs
	}
	cT = ag
bt:
	eT = m.G1
	if eT == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	e3 = m.G1
	if e3 == 1 {
		n = d
		o = ad
		p = be
		q = bf
		r = bg
		s = ae
		t = 0
		goto b
	}
	bk = cU
	goto N
bm:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 16
	eC = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(af)))
	eE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(af)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = eD
	bh = eE
	bi = eF
	cQ = eG
	goto bn
bv:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = 0
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bj
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 16
	cU = 0
	goto x
bo:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	cR = eN
	goto bp
bq:
	eP = *(*int32)(unsafe.Add(a, _consts[10]))
	bj = eP
	goto br
bs:
	m.StepsLeft = b - 1
	eR = Fn5881(m, bj, ag, bh, bi)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		goto bv
	}
	cT = eR
	goto bt
bu:
	cU = cT
	goto x
O:
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+256))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bk
	e6 = *(*int32)(unsafe.Add(a, _consts[9]))
	ai = e6
	aj = e5
	ak = 1
	al = g + 16
	goto P
Q:
	bl = 1
	m.StepsLeft = b - 1
	e8 = Fn6978(m, aj, ai, bl, al)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == bl {
		n = d
		o = ai
		p = aj
		q = ak
		r = al
		s = ae
		t = bl
		goto b
	}
	cV = e8
	goto R
S:
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(d)+240)))
	fc = fb | 4096
	*(*uint16)(unsafe.Add(a, uint32(d)+240)) = uint16(fc)
	h = ak
	goto a
T:
	fe = *(*int32)(unsafe.Add(a, uint32(d)+128))
	cW = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	L = base.B2i32(1 < uint32(cW))
	f = cW
	goto U
V:
	if L != 0 {
		an = am
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = f
	N = g + 48
	goto W
X:
	m.StepsLeft = b - 1
	Fn4696(m, d, 16934186, N)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		n = d
		o = N
		p = L
		q = f
		r = J
		s = K
		t = 2
		goto b
	}
	goto Y
ab:
	cX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(f)))
	x = cX
	O = fl
	ao = base.B2i32(cX != fk)
	goto ac
ad:
	if ao != 0 {
		aq = x
		bp = O
		c0 = ao
		goto aj
	}
	cY = x << 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cY
	ap = cY
	goto ae
af:
	m.StepsLeft = b - 1
	fo = Fn2965(m, O, ap, 4, x)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		n = d
		o = an
		p = x
		q = f
		r = O
		s = ap
		t = 3
		goto b
	}
	bo = fo
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	fr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cZ = fr
	goto ai
ak:
	c1 = aq + 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c1
	c2 = bp + aq<<2
	*(*int32)(unsafe.Add(a, uint32(c2))) = an
	c3 = c2
	c4 = c1
	goto al
am:
	bs = 0
	fu = *(*int32)(unsafe.Add(a, uint32(d)+128))
	bt = *(*int32)(unsafe.Add(a, uint32(fu)+8))
	if bt == bs {
		h = bs
		goto a
	}
	ar = bt
	as = base.B2i32(1 < uint32(bt))
	y = bs
	goto an
ao:
	if as != 0 {
		i = ar
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ar
	at = g + 32
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4696(m, d, 16934186, at)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		n = d
		o = at
		p = as
		q = y
		r = bq
		s = br
		t = 4
		goto b
	}
	goto ar
at:
	fA = *(*int32)(unsafe.Add(a, uint32(d)+144))
	c7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(i)))
	P = fC
	z = c7
	au = fA | -2147483648
	av = base.B2i32(c7 != fB)
	goto au
av:
	if av != 0 {
		bv = P
		ax = z
		da = av
		goto aB
	}
	c8 = z << 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c8
	aw = c8
	goto aw
ax:
	m.StepsLeft = b - 1
	fF = Fn2965(m, P, aw, 4, z)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		n = P
		o = i
		p = z
		q = y
		r = au
		s = aw
		t = 5
		goto b
	}
	bu = fF
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(i))) = bu
	fI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c9 = fI
	goto aA
aC:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ax + 1
	*(*int32)(unsafe.Add(a, uint32(ax<<2+bv))) = au
	h = y
	goto a
aD:
	aA = 1
	by = 0
	bz = *(*int32)(unsafe.Add(a, uint32(j)+128))
	fL = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	db = *(*int32)(unsafe.Add(a, uint32(bz)))
	dc = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if dc == by {
		Q = db
		R = by
		goto h
	}
	bA = db
	bB = fL
	bC = dc
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	if 2 <= uint32(aB) {
		goto bx
	}
	if aB != 1 {
		Q = bA
		R = bC
		goto h
	}
	fN = *(*int32)(unsafe.Add(a, uint32(j)+236))
	m.StepsLeft = b - 1
	fO = Fn3784(m, e, fN)
	a = m.M
	b = m.StepsLeft
	aC = fO
i:
	if e == 3889 {
		h = aA
		goto a
	}
	if aC == 0 {
		h = aA
		goto a
	}
	fT = base.B2i32(uint32(e) < 175)
	if uint32(e) < 175 {
		aF = fT
		goto j
	}
	dm = e & 14
	if dm != 0 {
		aF = dm
		goto j
	}
	aD = 0
	fU = m.G0
	bG = fU - 16
	if 174 < uint32(e) {
		goto by
	}
	S = e
bz:
	if S == 0 {
		bK = aD
		goto y
	}
	fV = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(fV) <= uint32(S) {
		bK = aD
		goto y
	}
	bH = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = bH
	dn = bH + 20
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(bH+16))))
	if fW&1 == 0 {
		goto bA
	}
	bI = dn
bB:
	do = int32(uint32(S) >> 9)
	fY = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(fY) <= uint32(do) {
		aE = aD
		goto z
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bI+4)))
	bJ = *(*int32)(unsafe.Add(a, uint32(fZ+do<<2)))
	if bJ == 0 {
		aE = aD
		goto z
	}
	dp = bJ + 20
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ+16))))
	if f0&1 != 0 {
		goto bC
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = f1
bD:
	aE = dq + S&511<<3 + 8
z:
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = bG + 12
	if aE == 0 {
		goto bE
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	bK = f2
y:
	T = bK
bF:
	f3 = base.B2i32(T == 0)
	if T == 0 {
		aF = f3
		goto j
	}
	dr = T + 16
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if f4&32 != 0 {
		goto bG
	}
	bL = dr
bH:
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if f6 == 95 {
		h = aA
		goto a
	}
	aF = bL
j:
	f7 = *(*int32)(unsafe.Add(a, uint32(j)+156))
	aG = f7
	bM = aF
	bN = aA
	goto aE
h:
	if uint32(Q) < 2 {
		goto A
	}
	df = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if df <= 0 {
		goto A
	}
	fP = *(*int32)(unsafe.Add(a, uint32(Q)))
	bD = fP
	dg = df
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if e == fQ {
		goto bJ
	}
	dh = dg - 1
	if dh != 0 {
		bD = bD + 4
		dg = dh
		goto bI
	}
A:
	di = 0
	if uint32(R) < 2 {
		bF = di
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if dj <= 0 {
		bF = di
		goto k
	}
	fR = *(*int32)(unsafe.Add(a, uint32(R)))
	bE = 0
	dk = dj
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bE+fR)))
	if fS == e {
		goto bL
	}
	dl = dk - 1
	if dl != 0 {
		bE = bE + 4
		dk = dl
		goto bK
	}
	aC = 0
	goto i
bx:
	dd = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if bB != 0 {
		goto bM
	}
	de = 0
bN:
	if aB != 0 {
		bA = dd
		bB = de
		bC = aB
		goto bw
	}
	Q = dd
	R = by
	goto h
bM:
	fM = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	de = fM
	goto bN
bJ:
	aC = 1
	goto i
k:
	aC = bF
	goto i
bL:
	bF = 1
	goto k
by:
	S = int32(uint32(e) >> 4)
	goto bz
bA:
	fX = *(*int32)(unsafe.Add(a, uint32(dn)))
	bI = fX
	goto bB
bC:
	dq = dp
	goto bD
bE:
	T = 0
	goto bF
bG:
	f5 = *(*int32)(unsafe.Add(a, uint32(dr)))
	bL = f5
	goto bH
aF:
	ds = 0
	f9 = m.G1
	if f9 == 2 {
		goto bO
	}
	aI = 16860120
	bO = 24
	bP = aG
	dt = ds
bP:
	gi = m.G1
	if gi == 2 {
		goto bQ
	}
	du = ds
bR:
	gq = m.G1
	if gq == 0 {
		goto bS
	}
	bQ = dt
bT:
	gs = m.G1
	dv = 0
	if base.B2i32(gs == dv)|base.B2i32(du == dv) != 0 {
		goto bU
	}
	dw = aI
bV:
	gv = m.G1
	if gv == 0 {
		goto bW
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	gF = m.G1
	if gF == 1 {
		n = j
		o = aG
		p = bM
		q = bN
		r = ay
		s = az
		t = 6
		goto b
	}
	bR = dx
	goto aG
bO:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 16
	gd = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(aH)))
	gf = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gg = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	gh = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	aI = ge
	bO = gf
	bP = gg
	dt = gh
	goto bP
bX:
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = 0
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 4
	gB = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = bQ
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE + 16
	dx = 0
	goto B
bQ:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	du = gp
	goto bR
bS:
	gr = *(*int32)(unsafe.Add(a, _consts[10]))
	bQ = gr
	goto bT
bU:
	m.StepsLeft = b - 1
	gt = Fn5881(m, bQ, aI, bO, bP)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		goto bX
	}
	dw = gt
	goto bV
bW:
	dx = dw
	goto B
aH:
	gH = *(*int32)(unsafe.Add(a, uint32(j)+256))
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	gI = *(*int32)(unsafe.Add(a, _consts[9]))
	bS = gI
	bT = gH
	bU = 1
	goto aI
aJ:
	dy = 1
	m.StepsLeft = b - 1
	gK = Fn6978(m, bT, bS, dy, g)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == dy {
		n = j
		o = bS
		p = bT
		q = bU
		r = ay
		s = az
		t = 7
		goto b
	}
	goto aK
aL:
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(j)+240)))
	gO = gN | 4096
	*(*uint16)(unsafe.Add(a, uint32(j)+240)) = uint16(gO)
	goto aM
aN:
	m.G0 = g - -64
	m.StepsLeft = b
	return h
}
func Fn1074(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, da, db, dc, dd, de, E, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var h, bX, aB, aC, aD, bY, aE, aF, aG, do, dp, dq, dr, ds, dt, du int32
	var o, dv, dw, bZ, aH, C, dx, bp, b0, bq, N, b1, T, O, l, I int32
	var dy, aI, U, aJ, dz, b2, br, dA, b3, dB, dC, aK, dD, dE, dF, dG int32
	var dH, aL, dI, dJ, dK, dL, J, V, al, b4, dM, dN, dO, dP, dQ, dR int32
	var dS, bs, dT, W, dU, dV, b5, b6, b7, aM, aN, dW, bt, b8, dX, b9 int32
	var dY, dZ, d0, ca, d1, cb, aO, aP, d2, d3, bu, d4, cc, d5, d6, cd int32
	var ce, cf, cg, d7, d8, d9, ea, eb, ec, aQ, ed, ee, ef, ch, ci, eg int32
	var am, eh, cj, aR, k, p, ei, ck, ej, ek, aS, aT, el, cl, r, F int32
	var n, g, em, en, cm, cn, bv, co, cp, aU, aV, aW, eo, ep, eq, bw int32
	var er, P, Q, X, Y, es, an, et, cq, bx, cr, cs, aX, aY, ao, aZ int32
	var eu, by, ct, cu, a0, a1, a2, ev, ew, ex, bz, ey, G, R, K, S int32
	var ez, eA, cv, cw, a3, ap, eB, a4, bA, a5, a6, a7, eC, eD, eE, bB int32
	var eF, aq, ar, as, a8, eG, bC, eH, eI, eJ, cx, i, j, c, e, d int32
	var f, eK, bD, bE, at, au, eL, cy, eM, eN, eO, a9, eP, eQ, eR, eS int32
	var eT, ba, eU, eV, eW, eX, L, Z, av, cz, eY, eZ, e0, e1, e2, e3 int32
	var e4, bF, e5, aa, e6, e7, cA, cB, cC, bb, bc, e8, bG, cD, e9, cE int32
	var fa, fb, fc, cF, fd, cG, bd, be, fe, ff, bH, fg, cH, fh, fi, cI int32
	var cJ, cK, cL, fj, fk, fl, fm, fn, fo, bf, fp, fq, fr, cM, fs, q int32
	var ft, cN, cO, cP, fu, cQ, cR, fv, fw, bg, fx, aw, fy, fz, fA, bh int32
	var bi, fB, fC, fD, cS, fE, fF, bj, fG, cT, fH, fI, fJ, fK, fL, bI int32
	var fM, fN, fO, B, ax, ay, fP, fQ, fR, fS, fT, fU, fV, ab, fW, bJ int32
	var fX, fY, cU, cV, cW, bK, fZ, cX, f0, f1, f2, cY, f3, ac, f4, f5 int32
	var bk, f6, f7, cZ, c0, f8, ad, f9, ga, gb, c1, gc, gd, bl, ge, gf int32
	var gg, bm, gh, gi, bL, gj, gk, gl, az, aA, gm, gn, gp, gq, gr, gs int32
	var bM, gt, gu, gv, gw, bn, bN, bO, gx, ae, af, ag, ah, ai, aj, ak int32
	var gy, gz, gA, bP, bQ, bR, bS, bT, bU, bV, gB, gC, bo, gD, gE, gF int32
	var c2, c3, c4, c5, c6, c7, c8, c9, gG, gH, bW, gI, gJ, gK, s, t int32
	var u, v, w, x, y, z, A, gL, gM, gN, gO, gP, gQ, H, gR, gS int32
	var gT int32
	var gU int64
	D = 0
	da = m.G1
	if da == 2 {
		goto r
	}
	h = l0
	bX = D
	aB = D
	aC = D
	aD = D
	bY = D
	aE = D
	aF = D
	aG = D
s:
	do = m.G1
	if do == 2 {
		goto t
	}
	o = D
u:
	dv = m.G1
	if dv == 0 {
		goto v
	}
	aH = bX
	C = bY
w:
	dx = m.G1
	if dx == 0 {
		goto x
	}
	b0 = aH
y:
	bq = b0
	N = aB
	b1 = aC
	T = aD
	O = aE
	l = aF
	I = aG
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dy = m.G1
	if dy == 0 {
		goto A
	}
	U = bq
	aJ = b1
B:
	dz = m.G1
	if U != 0 {
		goto C
	}
	b2 = 1
D:
	br = 0
	dA = m.G1
	if base.B2i32(dA == br)|base.B2i32(o == br) != 0 {
		goto E
	}
	b3 = br
F:
	if b3 != 0 {
		goto G
	}
H:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(o == 1) != 0 {
		goto I
	}
	am = aJ
J:
	eh = m.G1
	if eh == 0 {
		goto K
	}
	aR = U
	k = am
	p = T
L:
	ei = m.G1
	if ei == 0 {
		goto M
	}
	r = aR
	F = N
	n = O
	g = I
N:
	em = m.G1
	if em == 0 {
		goto O
	}
	aU = r
	aV = F
	aW = l
P:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(o == 2) != 0 {
		goto Q
	}
	bw = p
R:
	er = m.G1
	if er == 0 {
		i = aU
		j = aV
		c = bw
		e = n
		d = aW
		f = g
		goto a
	}
	P = aU
	Q = aV
	X = bw
	Y = aW
S:
	es = m.G1
	if es == 0 {
		goto T
	}
	aX = P
	aY = Q
	ao = X
	aZ = Y
U:
	eu = m.G1
	if eu == 0 {
		goto V
	}
	a0 = aX
	a1 = aY
	a2 = aZ
W:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(o == 3) != 0 {
		goto X
	}
	bz = ao
Y:
	ey = m.G1
	if ey == 0 {
		i = a0
		j = a1
		c = bz
		e = n
		d = a2
		f = g
		goto a
	}
	G = a0
	R = a1
	K = bz
	S = a2
Z:
	ez = m.G1
	if ez == 0 {
		goto aa
	}
	a3 = R
	ap = n
ab:
	eB = m.G1
	if eB == 0 {
		goto ac
	}
	a5 = G
	a6 = a3
	a7 = S
ad:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(o == 4) != 0 {
		goto ae
	}
	bB = K
af:
	eF = m.G1
	if eF == 0 {
		i = a5
		j = a6
		c = bB
		e = ap
		d = a7
		f = g
		goto a
	}
	aq = a5
	ar = a6
	as = bB
	a8 = a7
e:
	eG = m.G1
	if eG != 0 {
		goto ag
	}
	bC = 2
ah:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(o == 5) != 0 {
		goto ai
	}
	cx = as
aj:
	i = aq
	j = ar
	c = cx
	e = ap
	d = bC
	f = g
a:
	eK = m.G1
	if eK == 0 {
		goto ak
	}
	at = i
	au = j
al:
	eL = m.G1
	if at != 0 {
		goto am
	}
	cy = 1
an:
	if cy != 0 {
		goto ao
	}
ap:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(o == 7) != 0 {
		goto aq
	}
	q = at
ar:
	ft = m.G1
	if ft == 0 {
		goto as
	}
	cP = au
at:
	fu = m.G1
	if fu == 0 {
		goto au
	}
	bh = cP
	bi = e
av:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(o == 8) != 0 {
		goto aw
	}
	cS = k
ax:
	fE = m.G1
	if fE == 0 {
		goto ay
	}
	bj = cS
az:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(o == 9) != 0 {
		goto aA
	}
aB:
	bn = bh
	bN = bj
	bO = bi
j:
	gx = m.G1
	if gx == 0 {
		goto aC
	}
	ae = q
	af = bn
	ag = bN
	ah = c
	ai = bO
	aj = d
	ak = f
d:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(o == 10) != 0 {
		goto aD
	}
aE:
	gA = m.G1
	if gA == 0 {
		goto aF
	}
	bP = ae
	bQ = af
	bR = ag
	bS = ah
	bT = ai
	bU = aj
	bV = ak
aG:
	gB = m.G1
	if gB == 0 {
		goto aH
	}
	bo = h
aI:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(o == 11) != 0 {
		goto aJ
	}
aK:
	gF = m.G1
	if gF == 0 {
		goto aL
	}
	c2 = bo
	c3 = bP
	c4 = bQ
	c5 = bR
	c6 = bS
	c7 = bT
	c8 = bU
	c9 = bV
aM:
	gG = m.G1
	if gG == 0 {
		goto aN
	}
	bW = c2
aO:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(o == 12) != 0 {
		goto aP
	}
aQ:
	gK = m.G1
	if gK == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 36
	de = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(E)))
	dg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(E)+8))
	di = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dj = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(E)+20))
	dl = *(*int32)(unsafe.Add(a, uint32(E)+24))
	dm = *(*int32)(unsafe.Add(a, uint32(E)+32))
	dn = *(*int32)(unsafe.Add(a, uint32(E)+28))
	h = df
	bX = dg
	aB = dh
	aC = di
	aD = dn
	bY = dj
	aE = dk
	aF = dl
	aG = dm
	goto s
b:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = A
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = s
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(H)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(H)+32)) = z
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 36
	m.StepsLeft = b
	return 0
t:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	o = du
	goto u
v:
	dw = m.G0
	bZ = dw - 32
	m.G0 = bZ
	aH = base.B2i32(h == 0)
	C = bZ
	goto w
x:
	if aH != 0 {
		ae = aH
		af = aB
		ag = aC
		ah = aD
		ai = aE
		aj = aF
		ak = aG
		goto d
	}
	bp = h & 3
	if bp != 0 {
		ae = bp
		af = aB
		ag = aC
		ah = aD
		ai = aE
		aj = aF
		ak = aG
		goto d
	}
	b0 = bp
	goto y
A:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if aI&2048 != 0 {
		ae = bq
		af = N
		ag = aI
		ah = T
		ai = O
		aj = l
		ak = I
		goto d
	}
	U = base.B2i32(aI&16415 != 16389)
	aJ = aI
	goto B
C:
	b2 = dz
	goto D
E:
	b3 = b2
	goto F
G:
	m.StepsLeft = b - 1
	Fn5918(m, h)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		s = h
		t = U
		u = N
		v = aJ
		w = T
		x = O
		y = l
		z = I
		A = 0
		goto b
	}
	goto H
I:
	aK = 0
	dD = m.G1
	if dD == 2 {
		goto aS
	}
	J = h
	V = 17279996
	al = aK
	b4 = aK
aT:
	dM = m.G1
	if dM == 2 {
		goto aU
	}
	bs = aK
aV:
	dT = m.G1
	if dT != 0 {
		goto aW
	}
	W = base.B2i32(J == 0)
aX:
	dU = m.G1
	if dU == 0 {
		goto aY
	}
	b7 = aK
	aM = al
	aN = W
aZ:
	dW = m.G1
	if dW == 0 {
		goto a0
	}
a1:
	dX = m.G1
	b9 = 0
	if base.B2i32(dX == b9)|base.B2i32(bs == b9) != 0 {
		goto a2
	}
a3:
	dZ = m.G1
	if dZ == 0 {
		goto a4
	}
a5:
	d0 = m.G1
	if d0 == 0 {
		goto a6
	}
	aO = aM
	aP = aN
f:
	d2 = m.G1
	if d2 == 0 {
		goto a7
	}
	bu = V
a8:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(bs == 1) != 0 {
		goto a9
	}
ba:
	d6 = m.G1
	if d6 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ci = 1
	eg = m.G1
	if eg == ci {
		s = h
		t = U
		u = N
		v = aJ
		w = T
		x = O
		y = l
		z = I
		A = ci
		goto b
	}
	am = ch
	goto J
aS:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 16
	dH = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(aL)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	J = dI
	V = dJ
	al = dL
	b4 = dK
	goto aT
l:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = cg
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = J
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = cf
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = ce
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 16
	ch = 0
	goto k
aU:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bs = dS
	goto aV
aW:
	W = b4
	goto aX
aY:
	if W != 0 {
		aO = al
		aP = W
		goto f
	}
	if J&3 != 0 {
		aO = al
		aP = W
		goto f
	}
	dV = *(*int32)(unsafe.Add(a, uint32(J)))
	if dV&31 != 12 {
		aO = al
		aP = W
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(J+16)))
	b6 = b5 & -2
	b7 = b6
	aM = b5
	aN = b6
	goto aZ
a0:
	bt = b7
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == bt {
		goto a5
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(bt+52)))
	if b8 != 0 {
		bt = b8
		goto bc
	}
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn2371(m, aN, V)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		cd = V
		ce = aM
		cf = aN
		cg = 0
		goto l
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	ca = J + 20
	if aM&1 != 0 {
		goto bd
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = d1
be:
	ch = cb
	goto k
bd:
	cb = ca
	goto be
a7:
	d3 = *(*int32)(unsafe.Add(a, uint32(V)))
	bu = d3
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn2372(m, J, bu)
	a = m.M
	b = m.StepsLeft
	cc = 1
	d5 = m.G1
	if d5 == cc {
		cd = bu
		ce = aO
		cf = aP
		cg = cc
		goto l
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	if am == 0 {
		bP = U
		bQ = N
		bR = am
		bS = T
		bT = O
		bU = l
		bV = I
		goto aG
	}
	cj = *(*int32)(unsafe.Add(a, uint32(am)))
	aR = base.B2i32(cj == 2)
	k = cj
	p = 0
	goto L
M:
	if aR != 0 {
		i = aR
		j = N
		c = p
		e = O
		d = l
		f = I
		goto a
	}
	ck = k + 16
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if ej&32 != 0 {
		goto bf
	}
	aS = ck
bg:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+12))
	el = base.B2i32(aT <= 0)
	if aT <= 0 {
		i = aS
		j = aT
		c = p
		e = el
		d = l
		f = I
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	r = aS
	F = aT
	n = cl
	g = cl - 239
	goto N
bf:
	ek = *(*int32)(unsafe.Add(a, uint32(ck)))
	aS = ek
	goto bg
O:
	switch g {
	case 0:
		P = r
		Q = F
		X = p
		Y = l
		goto S
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		i = r
		j = F
		c = p
		e = n
		d = l
		f = g
		goto a
	case 15:
		aX = r
		aY = F
		ao = p
		aZ = l
		goto U
	case 16:
		G = r
		R = F
		K = p
		S = l
		goto Z
	default:
	}
	if n != 0 {
		i = r
		j = F
		c = p
		e = n
		d = l
		f = g
		goto a
	}
	en = base.B2i32(uint32(F) < 4)
	if uint32(F) < 4 {
		i = r
		j = en
		c = p
		e = n
		d = l
		f = g
		goto a
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if cm != 0 {
		i = r
		j = cm
		c = p
		e = n
		d = l
		f = g
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	bv = base.B2i32(cn != 254)
	if cn != 254 {
		i = r
		j = bv
		c = p
		e = n
		d = l
		f = g
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	cp = base.B2i32(co != 255)
	if co != 255 {
		i = cp
		j = bv
		c = p
		e = n
		d = l
		f = g
		goto a
	}
	aU = cp
	aV = bv
	aW = 4
	goto P
Q:
	m.StepsLeft = b - 1
	ep = Fn1920(m, 16909184)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		s = h
		t = aU
		u = aV
		v = k
		w = p
		x = n
		y = aW
		z = g
		A = 2
		goto b
	}
	bw = ep
	goto R
T:
	an = base.B2i32(Q == 1)
	if Q == 1 {
		i = P
		j = Q
		c = X
		e = an
		d = Y
		f = g
		goto a
	}
	et = base.B2i32(uint32(Q) < 3)
	if uint32(Q) < 3 {
		i = P
		j = et
		c = X
		e = an
		d = Y
		f = g
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(P)+1)))
	bx = base.B2i32(cq != 187)
	if cq != 187 {
		i = P
		j = bx
		c = X
		e = an
		d = Y
		f = g
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	cs = base.B2i32(cr != 191)
	if cr != 191 {
		i = cs
		j = bx
		c = X
		e = an
		d = Y
		f = g
		goto a
	}
	i = cs
	j = bx
	c = 1
	e = an
	d = 3
	f = g
	goto a
V:
	by = base.B2i32(aY == 1)
	if aY == 1 {
		i = aX
		j = by
		c = ao
		e = n
		d = aZ
		f = g
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+1)))
	cu = base.B2i32(ct != 255)
	if ct != 255 {
		i = cu
		j = by
		c = ao
		e = n
		d = aZ
		f = g
		goto a
	}
	a0 = cu
	a1 = by
	a2 = 2
	goto W
X:
	m.StepsLeft = b - 1
	ew = Fn1920(m, 16909167)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		s = h
		t = a0
		u = a1
		v = k
		w = ao
		x = n
		y = a2
		z = g
		A = 3
		goto b
	}
	bz = ew
	goto Y
aa:
	eA = base.B2i32(R == 1)
	if R == 1 {
		i = G
		j = R
		c = K
		e = eA
		d = S
		f = g
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	cw = base.B2i32(cv != 254)
	if cv != 254 {
		i = G
		j = R
		c = K
		e = cw
		d = S
		f = g
		goto a
	}
	a3 = base.B2i32(uint32(R) < 4)
	ap = cw
	goto ab
ac:
	if a3 != 0 {
		aq = G
		ar = a3
		as = K
		a8 = S
		goto e
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if a4 != 0 {
		aq = G
		ar = a4
		as = K
		a8 = S
		goto e
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(G)+3)))
	if bA != 0 {
		aq = bA
		ar = a4
		as = K
		a8 = S
		goto e
	}
	a5 = bA
	a6 = a4
	a7 = 4
	goto ad
ae:
	m.StepsLeft = b - 1
	eD = Fn1920(m, 16904734)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		s = h
		t = a5
		u = a6
		v = k
		w = K
		x = ap
		y = a7
		z = g
		A = 4
		goto b
	}
	bB = eD
	goto af
ag:
	bC = a8
	goto ah
ai:
	m.StepsLeft = b - 1
	eI = Fn1920(m, 16904717)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		s = h
		t = aq
		u = ar
		v = k
		w = as
		x = ap
		y = bC
		z = g
		A = 5
		goto b
	}
	cx = eI
	goto aj
ak:
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	bE = bD & 2048
	if bE != 0 {
		ae = bD
		af = bE
		ag = k
		ah = c
		ai = e
		aj = d
		ak = f
		goto d
	}
	at = base.B2i32(bD&16415 != 16389)
	au = bE
	goto al
am:
	cy = eL
	goto an
ao:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(o == 6) != 0 {
		goto bh
	}
bi:
	goto ap
bh:
	m.StepsLeft = b - 1
	Fn5918(m, h)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		s = h
		t = at
		u = au
		v = k
		w = c
		x = e
		y = d
		z = f
		A = 6
		goto b
	}
	goto bi
aq:
	a9 = 0
	eP = m.G1
	if eP == 2 {
		goto bj
	}
	L = h
	Z = 17279996
	av = a9
	cz = a9
bk:
	eY = m.G1
	if eY == 2 {
		goto bl
	}
	bF = a9
bm:
	e5 = m.G1
	if e5 != 0 {
		goto bn
	}
	aa = base.B2i32(L == 0)
bo:
	e6 = m.G1
	if e6 == 0 {
		goto bp
	}
	cC = a9
	bb = av
	bc = aa
bq:
	e8 = m.G1
	if e8 == 0 {
		goto br
	}
bs:
	e9 = m.G1
	cE = 0
	if base.B2i32(e9 == cE)|base.B2i32(bF == cE) != 0 {
		goto bt
	}
bu:
	fb = m.G1
	if fb == 0 {
		goto bv
	}
bw:
	fc = m.G1
	if fc == 0 {
		goto bx
	}
	bd = bb
	be = bc
g:
	fe = m.G1
	if fe == 0 {
		goto by
	}
	bH = Z
bz:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(bF == 1) != 0 {
		goto bA
	}
bB:
	fi = m.G1
	if fi == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fs = m.G1
	if fs == 1 {
		s = h
		t = at
		u = au
		v = k
		w = c
		x = e
		y = d
		z = f
		A = 7
		goto b
	}
	q = cM
	goto ar
bj:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 16
	eT = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(ba)))
	eV = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(ba)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	L = eU
	Z = eV
	av = eX
	cz = eW
	goto bk
n:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = cL
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = L
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = cJ
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 16
	cM = 0
	goto m
bl:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	bF = e4
	goto bm
bn:
	aa = cz
	goto bo
bp:
	if aa != 0 {
		bd = av
		be = aa
		goto g
	}
	if L&3 != 0 {
		bd = av
		be = aa
		goto g
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if e7&31 != 12 {
		bd = av
		be = aa
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(L+16)))
	cB = cA & -2
	cC = cB
	bb = cA
	bc = cB
	goto bq
br:
	bG = cC
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z == bG {
		goto bw
	}
	cD = *(*int32)(unsafe.Add(a, uint32(bG+52)))
	if cD != 0 {
		bG = cD
		goto bD
	}
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn2371(m, bc, Z)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		cI = Z
		cJ = bb
		cK = bc
		cL = 0
		goto n
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	cF = L + 20
	if bb&1 != 0 {
		goto bE
	}
	fd = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = fd
bF:
	cM = cG
	goto m
bE:
	cG = cF
	goto bF
by:
	ff = *(*int32)(unsafe.Add(a, uint32(Z)))
	bH = ff
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn2372(m, L, bH)
	a = m.M
	b = m.StepsLeft
	cH = 1
	fh = m.G1
	if fh == cH {
		cI = bH
		cJ = bd
		cK = be
		cL = cH
		goto n
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	if q == 0 {
		c2 = h
		c3 = q
		c4 = au
		c5 = k
		c6 = c
		c7 = e
		c8 = d
		c9 = f
		goto aM
	}
	cN = *(*int32)(unsafe.Add(a, uint32(q)))
	cO = base.B2i32(k != cN)
	if k != cN {
		bq = q
		N = cO
		b1 = k
		T = c
		O = e
		l = d
		I = f
		goto z
	}
	cP = cO
	goto at
au:
	if c == 0 {
		goto bG
	}
	cQ = 0
	if c < cQ {
		bg = cQ
		goto o
	}
	cR = c & 16777215
	fv = *(*int32)(unsafe.Add(a, _consts[15]))
	if fv <= cR {
		bg = 0
		goto o
	}
	fw = *(*int32)(unsafe.Add(a, uint32(cR<<4)+uint32(_consts[16])))
	bg = fw
o:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if fx&2 == 0 {
		bn = bg
		bN = k
		bO = e
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = aw
	if aw != 2 {
		goto bH
	}
bI:
	bh = bg
	bi = aw
	goto av
bG:
	bn = 0
	bN = k
	bO = e
	goto j
bH:
	fy = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(aw)))
	fA = int32(uint32(fz)>>14) & 1
	*(*uint8)(unsafe.Add(a, uint32(C)+28)) = uint8(fA)
	goto bI
aw:
	m.StepsLeft = b - 1
	fC = Fn1948(m, k, c)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		s = h
		t = q
		u = bh
		v = k
		w = c
		x = bi
		y = d
		z = f
		A = 8
		goto b
	}
	cS = fC
	goto ax
ay:
	fF = *(*int32)(unsafe.Add(a, uint32(C)+28))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = fF
	gU = *(*int64)(unsafe.Add(a, uint32(C)+20))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = gU
	bj = C + 8
	goto az
aA:
	cT = 0
	fH = m.G1
	if fH == 2 {
		goto bJ
	}
	B = h
	ax = q
	ay = bj
bK:
	fP = m.G1
	if fP == 2 {
		goto bL
	}
	ab = cT
bM:
	fW = m.G1
	if fW != 0 {
		goto bN
	}
	bJ = base.B2i32(B == 0)
bO:
	fX = m.G1
	fY = m.G1
	if fY != 0 {
		goto bP
	}
	if bJ != 0 {
		ad = B
		goto h
	}
	if B&3 != 0 {
		ad = B
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(B)))
	if cU&2048 != 0 {
		ad = B
		goto h
	}
	cV = base.B2i32(cU&16415 != 16389)
bQ:
	if cV != 0 {
		goto bR
	}
	cW = 1
bS:
	bK = 0
	fZ = m.G1
	if base.B2i32(fZ == bK)|base.B2i32(ab == bK) != 0 {
		goto bT
	}
	cX = bK
bU:
	if cX != 0 {
		goto bV
	}
bW:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(ab == 1) != 0 {
		goto bX
	}
	ac = B
bY:
	f4 = m.G1
	if f4 == 0 {
		goto bZ
	}
	ad = ac
h:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(ab == 2) != 0 {
		goto b0
	}
b1:
	gb = m.G1
	if gb == 0 {
		goto b2
	}
	c1 = ad
b3:
	gc = m.G1
	if gc == 0 {
		goto b4
	}
	bl = c1
b5:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(ab == 3) != 0 {
		goto b6
	}
b7:
	gg = m.G1
	if gg == 0 {
		goto b8
	}
	bm = bl
i:
	gh = m.G1
	if gh == 0 {
		goto b9
	}
	bL = bm
ca:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(ab == 4) != 0 {
		goto cb
	}
cc:
	gl = m.G1
	if gl == 0 {
		goto cd
	}
p:
	gw = m.G1
	if gw == 1 {
		s = h
		t = q
		u = bh
		v = bj
		w = c
		x = bi
		y = d
		z = f
		A = 9
		goto b
	}
	goto aB
bJ:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 12
	fL = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(bI)))
	fN = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	B = fM
	ax = fN
	ay = fO
	goto bK
c:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = aA
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = az
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = ay
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 12
	goto p
bL:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	ab = fV
	goto bM
bN:
	bJ = cT
	goto bO
bP:
	cV = bJ
	goto bQ
bR:
	cW = fX
	goto bS
bT:
	cX = cW
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn5918(m, B)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		az = B
		aA = 0
		goto c
	}
	goto bW
bX:
	m.StepsLeft = b - 1
	f2 = Fn2373(m, B, 17279996)
	a = m.M
	b = m.StepsLeft
	cY = 1
	f3 = m.G1
	if f3 == cY {
		az = B
		aA = cY
		goto c
	}
	ac = f2
	goto bY
bZ:
	if ac == 0 {
		c1 = ac
		goto b3
	}
	f5 = base.B2i32(ac != ax)
	if ac != ax {
		bm = f5
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bk == 2 {
		goto q
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if f6 != bk {
		bm = bk
		goto i
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+8)))
	if f7 != 1 {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	f8 = base.B2i32(cZ != c0)
	if cZ != c0 {
		bm = f8
		goto i
	}
q:
	goto p
b0:
	m.StepsLeft = b - 1
	Fn2455(m, ad)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		az = ad
		aA = 2
		goto c
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	gd = *(*int32)(unsafe.Add(a, _consts[17]))
	bl = gd
	goto b5
b6:
	m.StepsLeft = b - 1
	Fn2345(m, bl, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		az = bl
		aA = 3
		goto c
	}
	goto b7
b8:
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	gi = *(*int32)(unsafe.Add(a, _consts[17]))
	bL = gi
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn2345(m, bL, 16880826, 0)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		az = bL
		aA = 4
		goto c
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bn
	m.G0 = C + 32
	m.StepsLeft = b
	return q
aD:
	m.StepsLeft = b - 1
	Fn2455(m, h)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		s = h
		t = ae
		u = af
		v = ag
		w = ah
		x = ai
		y = aj
		z = ak
		A = 10
		goto b
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	gC = *(*int32)(unsafe.Add(a, _consts[17]))
	bo = gC
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2345(m, bo, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		s = bo
		t = bP
		u = bQ
		v = bR
		w = bS
		x = bT
		y = bU
		z = bV
		A = 11
		goto b
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	gH = *(*int32)(unsafe.Add(a, _consts[17]))
	bW = gH
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2345(m, bW, 16834645, 0)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		s = bW
		t = c3
		u = c4
		v = c5
		w = c6
		x = c7
		y = c8
		z = c9
		A = 12
		goto b
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1249(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	if b != 0 {
		goto l
	}
	au = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))))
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = i
	J = e + 65526
	if 10 <= i {
		goto p
	}
	bz = int32(int64(I) | int64(J<<(uint(i)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(bz)
	j = i + 7
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = j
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
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	R = k
	l = a0
x:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	T = int32(int64(a1) | int64(S<<(uint(l)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(T)
	u = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+2)))
	if 16-u < l {
		goto y
	}
	v = l + u
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = v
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
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(W+a3))) = uint8(a4)
	X = 16
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	a5 = int32(uint32(S) >> (uint(X-Y) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(a5)
	v = Y + u - X
	goto z
l:
	if s == b {
		goto A
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))))
	aa = N + b<<2
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	ac = int32(int64(a6) | int64(ab<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(ac)
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aa)+2)))
	if 16-w < c {
		goto B
	}
	x = w + c
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = x
	n = x
	ai = e
D:
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))))
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2748)))
	y = int32(int64(bb) | int64(aj<<(uint(n)%32)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2750)))
	if 16-z < n {
		goto E
	}
	g = z + n
	A = y
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = g
	B = ai + 65533
	if 15 <= g {
		goto G
	}
	bj = int32(int64(A) | int64(B<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(bj)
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
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(af+a8))) = uint8(a9)
	ag = 16
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	ba = int32(uint32(ab) >> (uint(ag-ah) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(ba)
	x = w + ah - ag
	goto C
E:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(y)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	al = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ak + al
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(ak+bc))) = uint8(y)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = am + al
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(am+bd))) = uint8(be)
	an = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	ao = 16
	g = z + an - ao
	A = int32(uint32(aj) >> (uint(ao-an) % 32))
	goto F
G:
	ap = int32(int64(A) | int64(B<<(uint(g)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq + ar
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aq+bf))) = uint8(ap)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as + ar
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(as+bg))) = uint8(bh)
	at = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	bi = int32(uint32(B&65535) >> (uint(16-at) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(bi)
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
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18]))) = h
	F = e + 65534
	if 14 <= h {
		goto J
	}
	br = int32(int64(E) | int64(F<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(br)
	j = h + 3
	goto a
H:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(C)
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw + ax
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aw+bk))) = uint8(C)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ay + ax
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(ay+bl))) = uint8(bm)
	az = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	aA = 16
	h = D + az - aA
	E = int32(uint32(av) >> (uint(aA-az) % 32))
	goto I
J:
	aB = int32(int64(E) | int64(F<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aC + aD
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aC+bn))) = uint8(aB)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aE + aD
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(aE+bo))) = uint8(bp)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	bq = int32(uint32(F&65535) >> (uint(16-aF) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(bq)
	j = aF - 13
	goto a
n:
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(G)
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH + aI
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aH+bs))) = uint8(G)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aJ + aI
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(aJ+bt))) = uint8(bu)
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	aL = 16
	i = H + aK - aL
	I = int32(uint32(aG) >> (uint(aL-aK) % 32))
	goto o
p:
	aM = int32(int64(I) | int64(J<<(uint(i)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(aM)
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aN + aO
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(aN+bv))) = uint8(aM)
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aP + aO
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[20]))))
	*(*uint8)(unsafe.Add(a, uint32(aP+bw))) = uint8(bx)
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[18])))
	by = int32(uint32(J&65535) >> (uint(16-aQ) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[19]))) = uint16(by)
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
func Fn2016(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bN, bO, bP, bQ, bR, o, bS, bT, bU, bV, bW, z, aS, X, aT int32
	var p, bX, bY, bZ, b0, b1, b2, b3, q, b4, b5, Y, aU, b6, Z, aV int32
	var b7, b8, A, r, b9, ca, aa, aW, cb, aX, cc, cd, B, aY, aZ, ce int32
	var a0, C, ab, cf, a1, D, cg, ch, ci, cj, ck, i, cl, cm, cn, co int32
	var cp, cq, E, ac, ad, ae, af, a2, cr, cs, ct, cu, cv, cw, cx, a3 int32
	var cy, cz, ag, cA, a4, cB, cC, a5, cD, cE, cF, cG, cH, cI, cJ, j int32
	var cK, cL, cM, a6, cN, ah, cO, ai, aj, cP, k, cQ, cR, cS, cT, cU int32
	var s, cV, cW, cX, cY, cZ, a7, a8, a9, ak, F, c0, c1, c2, c3, c4 int32
	var c5, c6, G, c7, c8, ba, c9, da, t, H, I, db, bb, dc, bc, dd int32
	var de, al, df, J, dg, bd, K, dh, di, be, dj, u, dk, bf, bg, am int32
	var an, dl, dm, dn, bh, do, bi, dp, ao, ap, aq, ar, dq, dr, ds, dt int32
	var du, dv, v, dw, dx, dy, bj, bk, dz, w, dA, L, dB, dC, dD, dE int32
	var dF, dG, as, dH, dI, dJ, bl, bm, N, dK, dL, dM, dN, dO, dP, dQ int32
	var at, dR, dS, bn, au, bo, dT, O, av, bp, aw, bq, dU, ax, br, bs int32
	var ay, dV, l, d, c, bt, dW, bu, dX, dY, dZ, bv, bw, d0, bx, by int32
	var d1, P, az, d2, bz, d3, d4, aA, d5, bA, d6, d7, aB, d8, bB, d9 int32
	var ea, bC, bD, bE, eb, ec, ed, ee, ef, eg, aC, eh, ei, ej, bF, ek int32
	var aD, el, em, aE, en, eo, ep, eq, er, es, g, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, aF, aG, bG, n, aH, aI, x, aJ, aK, eC, eD, eE int32
	var eF, eG, eH, eI, Q, eJ, eK, bH, f, eL, eM, R, eN, bI, bJ, eO int32
	var eP, S, eQ, eR, eS, bK, eT, aL, eU, bL, aM, aN, eV, eW, eX, eY int32
	var aO, aP, aQ, aR, eZ, e0, e1, e2, e3, e4, h, e5, e6, e7, e8, bM int32
	var e9, T, U, V, W, fa, fb, fc, fd, fe, ff, y, fg, fh, fi int32
	var fj, fk int64
	_ = eW
	e = 0
	bN = m.G1
	if bN == 2 {
		goto l
	}
	z = l0
	aS = e
	X = e
	aT = e
	p = e
m:
	bX = m.G1
	if bX == 2 {
		goto n
	}
	q = e
o:
	b4 = m.G1
	if b4 == 0 {
		goto p
	}
	A = aS
	r = aT
q:
	b9 = m.G1
	if b9 == 0 {
		goto r
	}
	C = A
	ab = X
s:
	cf = m.G1
	a1 = 0
	if base.B2i32(cf == a1)|base.B2i32(q == a1) != 0 {
		goto t
	}
	ah = C
u:
	cO = m.G1
	if cO == 0 {
		bM = ah
		goto v
	}
	ai = ah
	aj = ab
w:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(q == 1) != 0 {
		goto x
	}
	w = ai
y:
	dA = m.G1
	if dA != 0 {
		goto z
	}
	L = r + 12
A:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(q == 2) != 0 {
		goto B
	}
	aD = L
C:
	el = m.G1
	if el == 0 {
		goto D
	}
	aE = p
E:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(q == 3) != 0 {
		goto F
	}
G:
	bM = w
v:
	e9 = m.G1
	if e9 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	bT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	z = bS
	aS = bV
	X = bW
	aT = bT
	p = bU
	goto m
a:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = W
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = V
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 20
	m.StepsLeft = b
	return 0
n:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	q = b3
	goto o
p:
	b5 = m.G0
	Y = 16
	aU = b5 - Y
	m.G0 = aU
	b6 = m.G0
	Z = b6 - Y
	m.G0 = Z
	aV = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aV
	b7 = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	m.StepsLeft = b - 1
	b8 = Fn6941(m, b7)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + Y
	A = base.B2i32(b8 != 0)
	r = aU
	goto q
r:
	if A != 0 {
		ai = A
		aj = X
		goto w
	}
	ca = m.G0
	aa = ca - 16
	m.G0 = aa
	aW = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aW
	cb = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	m.StepsLeft = b - 1
	aX = Fn6958(m, cb)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		goto I
	}
	B = 0
J:
	m.G0 = aa + 16
	aY = 0
	aZ = base.B2i32(B&1 == aY)
	if aZ == aY {
		goto K
	}
	m.StepsLeft = b - 1
	ce = Fn6298(m, B)
	a = m.M
	b = m.StepsLeft
	a0 = ce
L:
	C = a0
	ab = aZ
	goto s
I:
	cc = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+32)))
	B = cd
	goto J
K:
	a0 = B<<8 | 14
	goto L
t:
	D = 0
	cg = m.G1
	if cg == 2 {
		goto M
	}
	E = z
	ac = C
	ad = D
	ae = D
	af = 1288
	a2 = D
N:
	cr = m.G1
	if cr == 2 {
		goto O
	}
	a3 = D
P:
	cy = m.G1
	if cy == 0 {
		goto Q
	}
	ag = a2
R:
	cA = m.G1
	a4 = 0
	if base.B2i32(cA == a4)|base.B2i32(a3 == a4) != 0 {
		goto S
	}
	a5 = E
T:
	cD = m.G1
	if cD == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cN = m.G1
	if cN == 1 {
		T = C
		U = ab
		V = p
		W = 0
		goto a
	}
	ah = a6
	goto u
M:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 24
	ck = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(i)))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	co = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	E = cl
	ac = cm
	ad = cn
	ae = co
	af = cp
	a2 = cq
	goto N
V:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ag
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 24
	a6 = 0
	goto f
O:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	a3 = cx
	goto P
Q:
	m.StepsLeft = b - 1
	cz = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	ag = cz
	goto R
S:
	m.StepsLeft = b - 1
	cB = Fn2194(m, E, ac, ad, ae, af, ag)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		goto V
	}
	a5 = cB
	goto T
U:
	a6 = a5
	goto f
x:
	k = 0
	cQ = m.G1
	if cQ == 2 {
		goto W
	}
	a7 = k
	a8 = k
	a9 = k
	ak = k
	F = k
X:
	c0 = m.G1
	if c0 == 2 {
		goto Y
	}
	G = k
Z:
	c7 = m.G1
	if c7 == 0 {
		goto aa
	}
	t = a7
	H = a8
	I = a9
ab:
	db = m.G1
	if H != 0 {
		goto ac
	}
	bb = 1
ad:
	if bb != 0 {
		goto ae
	}
	J = t
af:
	dg = m.G1
	if dg == 0 {
		goto ag
	}
	K = H
ah:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(G == 1) != 0 {
		goto ai
	}
	u = J
aj:
	dk = m.G1
	if dk == 0 {
		goto ak
	}
	am = K
	an = F
al:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(G == 2) != 0 {
		goto am
	}
	bh = ak
an:
	do = m.G1
	if do == 0 {
		goto ao
	}
ap:
	bi = u
aq:
	dp = m.G1
	if dp == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bk = 1
	dz = m.G1
	if dz == bk {
		T = ai
		U = aj
		V = p
		W = bk
		goto a
	}
	w = bj
	goto y
W:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 20
	cU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(s)))
	cW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	a7 = cV
	a8 = cW
	a9 = cX
	ak = cZ
	F = cY
	goto X
c:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ar
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ak
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 20
	bj = 0
	goto g
Y:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	G = c6
	goto Z
aa:
	c8 = m.G0
	ba = c8 - 16
	m.G0 = ba
	c9 = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	da = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	t = c9
	H = base.B2i32(da == 0)
	I = ba
	goto ab
ac:
	bb = db
	goto ad
ae:
	dc = m.G1
	bc = 0
	if base.B2i32(dc == bc)|base.B2i32(G == bc) != 0 {
		goto as
	}
	al = t
at:
	df = m.G1
	if df == 0 {
		bi = al
		goto aq
	}
	J = al
	goto af
as:
	m.StepsLeft = b - 1
	dd = Fn2815(m, t, 8199, 24)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		ao = t
		ap = H
		aq = F
		ar = 0
		goto c
	}
	al = dd
	goto at
ag:
	bd = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = bd
	K = bd
	goto ah
ai:
	m.StepsLeft = b - 1
	di = Fn2814(m, K, J, 7, 24)
	a = m.M
	b = m.StepsLeft
	be = 1
	dj = m.G1
	if dj == be {
		ao = J
		ap = K
		aq = F
		ar = be
		goto c
	}
	u = di
	goto aj
ak:
	bf = u + 20
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	bg = u + 12
	*(*int64)(unsafe.Add(a, uint32(bg))) = 0
	am = bf
	an = bg
	goto al
am:
	m.StepsLeft = b - 1
	dm = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		ao = u
		ap = am
		aq = an
		ar = 2
		goto c
	}
	bh = dm
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	*(*int32)(unsafe.Add(a, uint32(am))) = bh
	goto ap
ar:
	m.G0 = I + 16
	bj = bi
	goto g
z:
	L = aj
	goto A
B:
	dC = m.G1
	if dC == 2 {
		goto au
	}
	bl = 0
	bm = e
	N = L
av:
	dK = m.G1
	if dK == 2 {
		goto aw
	}
	at = e
ax:
	dR = m.G1
	if dR == 0 {
		goto ay
	}
	d = bl
	c = bm
	bt = e
az:
	dW = m.G1
	if dW == 0 {
		goto aA
	}
	az = d
aB:
	d2 = m.G1
	bz = 0
	if base.B2i32(d2 == bz)|base.B2i32(at == bz) != 0 {
		goto aC
	}
	aA = az
aD:
	d5 = m.G1
	if d5 == 0 {
		goto aE
	}
	bA = aA
aF:
	d6 = m.G1
	if d6 == 0 {
		goto aG
	}
	aB = N
aH:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(at == 1) != 0 {
		goto aI
	}
aJ:
	ea = m.G1
	if ea == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ek = m.G1
	if ek == 1 {
		T = w
		U = L
		V = p
		W = 2
		goto a
	}
	aD = bF
	goto C
au:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 12
	dG = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(as)))
	dI = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bl = dJ
	bm = dI
	N = dH
	goto av
i:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = bE
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bD
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = c
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 12
	bF = 0
	goto h
aw:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	at = dQ
	goto ax
ay:
	dS = m.G0
	bn = 16
	au = dS - bn
	m.G0 = au
	bo = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(au))) = bo
	dT = *(*int32)(unsafe.Add(a, uint32(bo+8)))
	O = 0
	av = *(*int32)(unsafe.Add(a, uint32(dT+bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bp & 2147418113
	if aw == 858980353 {
		l = O
		goto b
	}
	if aw == 1145307137 {
		l = O
		goto b
	}
	if bp&2 == 0 {
		goto aL
	}
	bs = av
	ay = aw
aM:
	if ay == 858980353 {
		l = O
		goto b
	}
	if ay == 1145307137 {
		l = O
		goto b
	}
	dV = *(*int32)(unsafe.Add(a, uint32(bs-4)))
	l = dV
b:
	d = l
	c = au
	bt = base.B2i32(l == 0)
	goto az
aL:
	bq = av
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bq-4)))
	ax = dU & -4
	br = *(*int32)(unsafe.Add(a, uint32(ax)))
	if br&2 == 0 {
		bq = ax
		goto aN
	}
	bs = ax
	ay = br & 2147418113
	goto aM
aA:
	if bt != 0 {
		bA = d
		goto aF
	}
	bu = d & 3
	switch bu - 1 {
	case 0:
		goto aO
	default:
	case 2:
		goto aP
	}
	if d&255 != 14 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	dY = 2
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dY)
	P = d
d:
	az = P
	goto aB
j:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	d1 = 3
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d1)
	P = d
	goto d
aP:
	d0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(d0)
	bx = d & -4
	fk = *(*int64)(unsafe.Add(a, uint32(bx)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = fk
	by = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = by
	P = by
	goto d
aO:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dZ)
	bv = d & -4
	fj = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = fj
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bw
	P = bw
	goto d
aQ:
	if bu != 0 {
		goto j
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d)))
	if dX&31 != 20 {
		goto j
	}
	goto aR
aC:
	m.StepsLeft = b - 1
	d3 = Fn4777(m, c, N)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		bC = az
		bD = N
		bE = 0
		goto i
	}
	aA = d3
	goto aD
aE:
	m.G0 = c + 16
	bF = aA
	goto h
aG:
	d7 = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = d7
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn2345(m, aB, 16832027, 0)
	a = m.M
	b = m.StepsLeft
	bB = 1
	d9 = m.G1
	if d9 == bB {
		bC = bA
		bD = aB
		bE = bB
		goto i
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	em = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aE = em
	goto E
F:
	eo = m.G1
	if eo == 2 {
		goto aS
	}
	aF = aD
	aG = z
	bG = 0
	n = 1302
	aH = aE
	aI = w
	x = 3169
	aJ = e
	aK = e
aT:
	eC = m.G1
	if eC == 2 {
		goto aU
	}
	Q = e
aV:
	eJ = m.G1
	if eJ == 0 {
		goto aW
	}
	f = bG
aX:
	eL = m.G1
	if eL == 0 {
		goto aY
	}
	R = aG
aZ:
	eN = m.G1
	bI = 0
	if base.B2i32(eN == bI)|base.B2i32(Q == bI) != 0 {
		goto a0
	}
a1:
	eP = m.G1
	if eP == 0 {
		goto a2
	}
	S = R
a3:
	eQ = m.G1
	if eQ == 0 {
		goto a4
	}
a5:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(Q == 1) != 0 {
		goto a6
	}
	aL = n
a7:
	eU = m.G1
	if eU == 0 {
		goto a8
	}
	aM = S
	aN = x
a9:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(Q == 2) != 0 {
		goto ba
	}
bb:
	eY = m.G1
	if eY == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 36
	es = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(g)))
	eu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ex = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ey = *(*int32)(unsafe.Add(a, uint32(g)+32))
	ez = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	eB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aF = eA
	aG = et
	bG = ey
	n = eB
	aH = ew
	aI = ex
	x = ez
	aJ = eu
	aK = ev
	goto aT
k:
	e8 = m.G1
	if e8 == 1 {
		T = w
		U = aD
		V = aE
		W = 3
		goto a
	}
	goto G
e:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = aR
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aP
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = f
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 36
	goto k
aU:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	Q = eI
	goto aV
aW:
	eK = m.G0
	bH = eK - 32
	m.G0 = bH
	f = bH
	goto aX
aY:
	if n != 0 {
		S = aG
		goto a3
	}
	eM = *(*int32)(unsafe.Add(a, _consts[0]))
	R = eM
	goto aZ
a0:
	bJ = 0
	m.StepsLeft = b - 1
	Fn2345(m, R, 16827952, bJ)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		aO = R
		aP = n
		aQ = x
		aR = bJ
		goto e
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aJ
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	goto a5
a6:
	m.StepsLeft = b - 1
	eS = Fn4766(m, n, aI, aF, aH)
	a = m.M
	b = m.StepsLeft
	bK = 1
	eT = m.G1
	if eT == bK {
		aO = S
		aP = n
		aQ = x
		aR = bK
		goto e
	}
	aL = eS
	goto a7
a8:
	bL = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = bL
	aM = f + 8
	aN = bL
	goto a9
ba:
	m.StepsLeft = b - 1
	eW = Fn7136(m, 4055, aM, aL, aN)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		aO = aM
		aP = aL
		aQ = aN
		aR = 2
		goto e
	}
	goto bb
bc:
	m.G0 = f + 32
	goto k
H:
	m.G0 = r + 16
	m.StepsLeft = b
	return bM
}
func Fn2595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, cp, cq, cr, cs, ct, u, cu, cv, cw, cx, cy, cz, cA, a9, d int32
	var C, v, av, ba, q, cB, cC, cD, cE, cF, cG, cH, e, cI, cJ, aw int32
	var I, n, cK, bb, bc, bd, cL, cM, ax, cN, be, cO, cP, bf, l, cQ int32
	var ay, cR, cS, cT, cU, cV, az, cW, cX, cY, r, bg, bh, cZ, c0, c1 int32
	var c2, c3, c4, c5, J, c6, c7, bi, Z, D, c8, c9, da, K, db, bj int32
	var dc, bk, dd, de, aA, df, L, dg, bl, dh, bm, di, aB, dj, aa, dk int32
	var dl, dm, bn, dn, do, bo, ab, bp, dp, dq, dr, bq, ds, ac, ad, ae int32
	var dt, du, dv, dw, dx, dy, aC, dz, dA, dB, br, bs, dC, af, dD, bt int32
	var dE, ag, dF, bu, dG, dH, dI, dJ, dK, bv, dL, dM, w, bw, dN, dO int32
	var dP, dQ, dR, dS, dT, bx, dU, dV, aD, dW, dX, aE, dY, by, bz, dZ int32
	var d0, bA, bB, d1, d2, d3, d4, d5, d6, d7, bC, d8, d9, ea, bD, eb int32
	var c, ec, aF, aG, E, ed, bE, ee, ef, eg, eh, ei, bF, ej, ek, x int32
	var bG, el, em, en, eo, ep, eq, er, bH, es, et, aH, eu, ev, aI, ew int32
	var bI, bJ, ex, ey, bK, bL, ez, eA, eB, eC, eD, eE, eF, bM, eG, eH int32
	var eI, bN, eJ, aJ, eK, F, eL, ah, N, ai, eM, bO, eN, eO, eP, eQ int32
	var bP, aj, eR, bQ, bR, y, aK, z, eS, ak, aL, aM, eT, eU, eV, bS int32
	var eW, bT, eX, s, eY, eZ, e0, aN, bU, e1, e2, bV, e3, G, o, p int32
	var al, e4, bW, e5, e6, e7, aO, e8, aP, e9, fa, fb, bX, O, fc, fd int32
	var fe, ff, aQ, t, fg, aR, fh, fi, fj, fk, fl, fm, fn, bY, fo, fp int32
	var fq, fr, fs, ft, fu, bZ, fv, b0, b1, P, b2, fw, fx, b3, fy, fz int32
	var b4, aS, fA, fB, fC, fD, fE, fF, b5, fG, fH, fI, fJ, fK, b6, fL int32
	var aT, fM, am, fN, fO, A, fP, b7, fQ, fR, fS, an, fT, ao, fU, fV int32
	var fW, ap, fX, b8, b9, fY, fZ, ca, aU, H, f0, cb, cc, cd, aV, aW int32
	var f1, aq, f2, f3, f4, f5, Q, R, S, T, f6, f7, f8, aX, aY, aZ int32
	var a0, f9, ga, gb, U, ar, V, W, gc, gd, ce, X, as, ge, cf, a1 int32
	var gf, cg, ch, at, gg, gh, gi, ci, cj, ck, a2, gj, gk, gl, gm, gn int32
	var gp, gq, a3, gr, gs, gt, au, a4, a5, gu, gv, gw, gx, gy, gz, gA int32
	var a6, gB, cl, gC, gD, a7, gE, cm, gF, gG, cn, co, gH, gI, gJ, gK int32
	var gL, gM, a8, gN, gO, gP, gQ, gR, f, g, h, i, j, k, gS, gT int32
	var gU, gV, gW, gX, B, gY, gZ, g0 int32
	Y = 0
	cp = m.G1
	if cp == 2 {
		goto q
	}
	a9 = l0
	d = l1
	C = l2
	v = l3
	av = Y
	ba = Y
	q = Y
r:
	cB = m.G1
	if cB == 2 {
		goto s
	}
	e = Y
t:
	cI = m.G1
	if cI == 0 {
		goto u
	}
	I = a9
	n = ba
v:
	cK = m.G1
	if cK|I == 0 {
		goto w
	}
	cN = m.G1
	be = 0
	if base.B2i32(cN == be)|base.B2i32(e == be) != 0 {
		goto x
	}
	bf = av
y:
	l = bf
z:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	af = C
B:
	dD = m.G1
	if dD == 0 {
		goto C
	}
	ag = I
D:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	c = v
F:
	ec = m.G1
	if ec == 0 {
		goto G
	}
	aG = ag
	E = af
H:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	aJ = aG
J:
	eK = m.G1
	if eK == 0 {
		goto K
	}
	F = aJ
L:
	eL = m.G1
	if eL == 0 {
		goto M
	}
	N = F
	ai = E
N:
	eM = m.G1
	if N != 0 {
		goto O
	}
	bO = 1
P:
	if bO != 0 {
		goto Q
	}
	aj = ai
R:
	eR = m.G1
	if eR == 0 {
		goto S
	}
	y = N
	aK = aj
	z = q
T:
	eS = m.G1
	if eS == 0 {
		goto U
	}
	aM = aK
V:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
X:
	eV = m.G1
	if eV == 0 {
		goto Y
	}
	bS = aM
Z:
	eW = m.G1
	if eW == 0 {
		goto aa
	}
	G = y
	o = bS
	p = l
	al = z
ab:
	e4 = m.G1
	if G != 0 {
		goto ac
	}
	bW = 1
ad:
	if bW != 0 {
		goto ae
	}
	aP = al
af:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(e == 7) != 0 {
		goto ag
	}
	bX = aP
ah:
	O = bX
ai:
	fc = m.G1
	if fc == 0 {
		goto aj
	}
ak:
	fd = m.G1
	if fd == 0 {
		goto al
	}
	aQ = G
	t = O
am:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(e == 8) != 0 {
		goto an
	}
	aT = aQ
ao:
	fM = m.G1
	if fM != 0 {
		goto ap
	}
	am = base.B2i32(aT == 0)
aq:
	fN = m.G1
	if fN == 0 {
		goto ar
	}
	A = am
as:
	fP = m.G1
	if A != 0 {
		goto at
	}
	b7 = 1
au:
	if b7 != 0 {
		goto av
	}
	ao = p
aw:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(e == 10) != 0 {
		goto ax
	}
	ap = ao
ay:
	fX = m.G1
	if fX == 0 {
		goto az
	}
	b8 = A
	b9 = ap
aA:
	fY = m.G1
	if fY == 0 {
		goto aB
	}
	ca = b9
aC:
	aU = b8
	H = ca
g:
	f0 = m.G1
	if f0 == 0 {
		goto aD
	}
	cc = aU
aE:
	cd = cc
	aV = H
	aW = t
aF:
	f1 = m.G1
	if f1 == 0 {
		goto aG
	}
	aq = cd
aH:
	f2 = m.G1
	if f2 == 0 {
		goto aI
	}
aJ:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(e == 11) != 0 {
		goto aK
	}
d:
	f5 = m.G1
	if f5 == 0 {
		goto aL
	}
	Q = aq
	R = o
	S = aV
	T = aW
e:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(e == 12) != 0 {
		goto aM
	}
aN:
	f8 = m.G1
	if f8 == 0 {
		goto aO
	}
	aX = Q
	aY = R
	aZ = S
	a0 = T
aP:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(e == 13) != 0 {
		goto aQ
	}
aR:
	gb = m.G1
	if gb == 0 {
		goto aS
	}
	U = aX
	ar = aY
	V = aZ
	W = a0
f:
	gc = m.G1
	if gc == 0 {
		goto aT
	}
	at = ar
aU:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(e == 14) != 0 {
		goto aV
	}
aW:
	gi = m.G1
	if gi == 0 {
		goto aX
	}
	ci = U
	cj = at
	ck = V
	a2 = W
aY:
	gj = m.G1
	if gj == 0 {
		goto aZ
	}
a0:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 15) != 0 {
		goto a1
	}
a2:
	gR = m.G1
	if gR == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 28
	ct = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(u)))
	cv = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cy = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cz = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a9 = cu
	d = cA
	C = cv
	v = cw
	av = cx
	ba = cy
	q = cz
	goto r
a:
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = k
	gU = m.G2
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = gW + 4
	gX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(B))) = f
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = j
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 28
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
	e = cH
	goto t
u:
	cJ = m.G0
	aw = cJ - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = C
	I = base.B2i32(v != 2)
	n = aw
	goto v
w:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[23]))
	if bc < bb {
		ax = bb
		goto h
	}
	bd = bc & 16777215
	cL = *(*int32)(unsafe.Add(a, _consts[15]))
	if cL <= bd {
		ax = 0
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(bd<<4)+uint32(_consts[16])))
	ax = cM
h:
	l = ax
	goto z
x:
	m.StepsLeft = b - 1
	cO = Fn1923(m, v)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		f = I
		g = C
		h = v
		i = av
		j = q
		k = 0
		goto a
	}
	bf = cO
	goto y
A:
	ay = 0
	cR = m.G1
	if cR == 2 {
		goto a4
	}
	r = C
	bg = ay
	bh = ay
a5:
	cZ = m.G1
	if cZ == 2 {
		goto a6
	}
	J = ay
a7:
	c6 = m.G1
	if c6 == 0 {
		goto a8
	}
	Z = bg
	D = bh
a9:
	c8 = m.G1
	if c8 == 0 {
		goto ba
	}
	K = Z
bb:
	db = m.G1
	if K != 0 {
		goto bc
	}
	bj = 1
bd:
	if bj != 0 {
		goto be
	}
	L = K
bf:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(J == 1) != 0 {
		goto bg
	}
	aB = r
bh:
	dj = m.G1
	if dj == 0 {
		goto bi
	}
	aa = aB
bj:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(J == 2) != 0 {
		goto bk
	}
	bn = aa
bl:
	dn = m.G1
	if dn == 0 {
		goto bm
	}
	bo = bn
bn:
	ab = bo
	bp = L
bo:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(J == 3) != 0 {
		goto bp
	}
	bq = ab
bq:
	ds = m.G1
	if ds == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bs = 1
	dC = m.G1
	if dC == bs {
		f = I
		g = C
		h = v
		i = l
		j = q
		k = bs
		goto a
	}
	af = br
	goto B
a4:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(az)))
	cX = *(*int32)(unsafe.Add(a, uint32(az)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(az)+4))
	r = cW
	bg = cY
	bh = cX
	goto a5
b:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = ae
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = ac
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = D
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 12
	br = 0
	goto i
a6:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	J = c5
	goto a7
a8:
	c7 = m.G0
	bi = c7 - 16
	m.G0 = bi
	Z = base.B2i32(r == 0)
	D = bi
	goto a9
ba:
	if Z != 0 {
		goto j
	}
	if r&3 != 0 {
		goto j
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if c9&31 == 5 {
		ab = r
		bp = Z
		goto bo
	}
j:
	da = *(*int32)(unsafe.Add(a, _consts[24]))
	K = da
	goto bb
bc:
	bj = db
	goto bd
be:
	dc = m.G1
	bk = 0
	if base.B2i32(dc == bk)|base.B2i32(J == bk) != 0 {
		goto bs
	}
	aA = K
bt:
	df = m.G1
	if df == 0 {
		goto bu
	}
bv:
	L = aA
	goto bf
bs:
	m.StepsLeft = b - 1
	dd = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		ac = r
		ad = K
		ae = 0
		goto b
	}
	aA = dd
	goto bt
bu:
	*(*int32)(unsafe.Add(a, _consts[24])) = aA
	goto bv
bg:
	bl = 0
	m.StepsLeft = b - 1
	dh = Fn7116(m, r, L, bl, bl, r)
	a = m.M
	b = m.StepsLeft
	bm = 1
	di = m.G1
	if di == bm {
		ac = r
		ad = L
		ae = bm
		goto b
	}
	aB = dh
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aB
	aa = D + 12
	goto bj
bk:
	m.StepsLeft = b - 1
	dl = Fn5960(m, aa)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		ac = aa
		ad = L
		ae = 2
		goto b
	}
	bn = dl
	goto bl
bm:
	do = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bo = do
	goto bn
bp:
	m.StepsLeft = b - 1
	dq = Fn2635(m, ab)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		ac = ab
		ad = bp
		ae = 3
		goto b
	}
	bq = dq
	goto bq
br:
	m.G0 = D + 16
	br = bq
	goto i
C:
	bt = n + 12
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(bt))) = af
	dE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ag = dE
	goto D
E:
	bu = 0
	dG = m.G1
	if dG == 2 {
		goto bw
	}
	w = ag
	bw = bu
bx:
	dN = m.G1
	if dN == 2 {
		goto by
	}
	bx = bu
bz:
	dU = m.G1
	if dU == 0 {
		goto bA
	}
	aD = bw
bB:
	dW = m.G1
	if dW == 0 {
		goto bC
	}
	aE = aD
bD:
	dY = m.G1
	by = 0
	if base.B2i32(dY == by)|base.B2i32(bx == by) != 0 {
		goto bE
	}
	bA = w
bF:
	bB = bA
bG:
	d1 = m.G1
	if d1 == 0 {
		goto bH
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eb = m.G1
	if eb == 1 {
		f = ag
		g = af
		h = v
		i = l
		j = q
		k = 2
		goto a
	}
	c = bD
	goto F
bw:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 8
	dK = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(bv)))
	dM = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	w = dL
	bw = dM
	goto bx
bI:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = 0
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = w
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = aE
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 8
	bD = 0
	goto k
by:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bx = dT
	goto bz
bA:
	dV = *(*int32)(unsafe.Add(a, uint32(w)))
	aD = base.B2i32(dV&18432 == 2048)
	goto bB
bC:
	if aD != 0 {
		bB = w
		goto bG
	}
	m.StepsLeft = b - 1
	dX = Fn4410(m, w)
	a = m.M
	b = m.StepsLeft
	aE = dX
	goto bD
bE:
	bz = 1
	m.StepsLeft = b - 1
	dZ = Fn5886(m, aE, w, bz)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == bz {
		goto bI
	}
	bA = dZ
	goto bF
bH:
	bD = bB
	goto k
G:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aF
	aG = aF
	E = aF
	goto H
I:
	bE = 0
	ee = m.G1
	if ee == 2 {
		goto bJ
	}
	x = E
	bG = bE
bK:
	el = m.G1
	if el == 2 {
		goto bL
	}
	bH = bE
bM:
	es = m.G1
	if es == 0 {
		goto bN
	}
	aH = bG
bO:
	eu = m.G1
	if eu == 0 {
		goto bP
	}
	aI = aH
bQ:
	ew = m.G1
	bI = 0
	if base.B2i32(ew == bI)|base.B2i32(bH == bI) != 0 {
		goto bR
	}
	bK = x
bS:
	bL = bK
bT:
	ez = m.G1
	if ez == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eJ = m.G1
	if eJ == 1 {
		f = aG
		g = E
		h = c
		i = l
		j = q
		k = 3
		goto a
	}
	aJ = bN
	goto J
bJ:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 8
	ei = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(bF)))
	ek = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	x = ej
	bG = ek
	goto bK
bV:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = 0
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = x
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aI
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 8
	bN = 0
	goto l
bL:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bH = er
	goto bM
bN:
	et = *(*int32)(unsafe.Add(a, uint32(x)))
	aH = base.B2i32(et&18432 == 2048)
	goto bO
bP:
	if aH != 0 {
		bL = x
		goto bT
	}
	m.StepsLeft = b - 1
	ev = Fn4410(m, x)
	a = m.M
	b = m.StepsLeft
	aI = ev
	goto bQ
bR:
	bJ = 1
	m.StepsLeft = b - 1
	ex = Fn5886(m, aI, x, bJ)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == bJ {
		goto bV
	}
	bK = ex
	goto bS
bU:
	bN = bL
	goto l
K:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aJ
	F = base.B2i32(d == 0)
	goto L
M:
	if F != 0 {
		Q = F
		R = E
		S = l
		T = q
		goto e
	}
	if d&3 != 0 {
		Q = F
		R = E
		S = l
		T = q
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if ah&2048 != 0 {
		Q = F
		R = ah
		S = l
		T = q
		goto e
	}
	N = base.B2i32(ah&16415 != 16389)
	ai = ah
	goto N
O:
	bO = eM
	goto P
Q:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 4) != 0 {
		goto bW
	}
bX:
	eP = m.G1
	if eP != 0 {
		goto bY
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d)))
	bP = eQ
bZ:
	aj = bP
	goto R
bW:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		f = N
		g = ai
		h = c
		i = l
		j = q
		k = 4
		goto a
	}
	goto bX
bY:
	bP = ai
	goto bZ
S:
	if aj&31 != 12 {
		aX = N
		aY = aj
		aZ = l
		a0 = q
		goto aP
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bR = bQ & -2
	y = bR
	aK = bR
	z = bQ
	goto T
U:
	ak = aK
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == 17890832 {
		bS = ak
		goto Z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(ak+52)))
	if aL != 0 {
		ak = aL
		goto b0
	}
	aM = aL
	goto V
W:
	m.StepsLeft = b - 1
	Fn2371(m, y, 17890832)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		f = y
		g = aM
		h = c
		i = l
		j = z
		k = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bT = d + 20
	if z&1 == 0 {
		goto b1
	}
	s = bT
b2:
	eY = *(*int32)(unsafe.Add(a, uint32(s)))
	if eY != 0 {
		U = y
		ar = s
		V = l
		W = z
		goto f
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if eZ&-3 != 0 {
		U = y
		ar = s
		V = l
		W = z
		goto f
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if e0 != 0 {
		U = y
		ar = s
		V = l
		W = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s+12))) = l
	aN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bU = aN + 16
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+1)))
	if e1&32 != 0 {
		goto b3
	}
	bV = bU
b4:
	e3 = *(*int32)(unsafe.Add(a, _consts[25]))
	G = base.B2i32(e3 == 0)
	o = s
	p = bV
	al = aN
	goto ab
b1:
	eX = *(*int32)(unsafe.Add(a, uint32(bT)))
	s = eX
	goto b2
b3:
	e2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = e2
	goto b4
ac:
	bW = e4
	goto ad
ae:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(e == 6) != 0 {
		goto b5
	}
	aO = al
b6:
	e8 = m.G1
	if e8 == 0 {
		O = aO
		goto ai
	}
	aP = aO
	goto af
b5:
	m.StepsLeft = b - 1
	e6 = Fn6445(m, 1685, p, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		f = G
		g = o
		h = c
		i = p
		j = al
		k = 6
		goto a
	}
	aO = e6
	goto b6
ag:
	m.StepsLeft = b - 1
	fa = Fn8091(m, p)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		f = G
		g = o
		h = c
		i = p
		j = aP
		k = 7
		goto a
	}
	bX = fa
	goto ah
aj:
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	goto ak
al:
	if O != 0 {
		cd = G
		aV = p
		aW = O
		goto aF
	}
	fe = 18818292
	ff = *(*int32)(unsafe.Add(a, _consts[26]))
	aQ = fe
	t = ff
	goto am
an:
	aR = 0
	fh = m.G1
	if fh == 2 {
		goto b7
	}
	bY = aR
b8:
	fo = m.G1
	if fo == 2 {
		goto b9
	}
	bZ = aR
ca:
	fv = m.G1
	if fv == 0 {
		goto cb
	}
	b1 = t
	P = bY
	b2 = aR
cc:
	fw = m.G1
	if fw == 0 {
		goto cd
	}
ce:
	fx = m.G1
	b3 = 0
	if base.B2i32(fx == b3)|base.B2i32(bZ == b3) != 0 {
		goto cf
	}
cg:
	fz = m.G1
	if fz != 0 {
		goto ch
	}
	b4 = 1
ci:
	aS = b4
m:
	fA = m.G1
	if fA == 0 {
		goto cj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fL = m.G1
	if fL == 1 {
		f = aQ
		g = o
		h = c
		i = p
		j = t
		k = 8
		goto a
	}
	aT = b6
	goto ao
b7:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bY = fn
	goto b8
ck:
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = 0
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	b5 = 4
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + b5
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = P
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + b5
	b6 = 0
	goto n
b9:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	bZ = fu
	goto ca
cb:
	b0 = t - 33
	b1 = b0
	P = 0
	b2 = base.B2i32(15 < uint32(b0))
	goto cc
cd:
	if b2 != 0 {
		aS = P
		goto m
	}
	if int32(1)<<(uint(b1)%32)&33025 == 0 {
		aS = P
		goto m
	}
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn2932(m)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto ck
	}
	goto cg
ch:
	b4 = P
	goto ci
cj:
	b6 = aS
	goto n
ap:
	am = aT
	goto aq
ar:
	if am != 0 {
		b8 = am
		b9 = p
		goto aA
	}
	fO = *(*int32)(unsafe.Add(a, _consts[25]))
	A = base.B2i32(fO == 0)
	goto as
at:
	b7 = fP
	goto au
av:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(e == 9) != 0 {
		goto cl
	}
	an = p
cm:
	fT = m.G1
	if fT == 0 {
		goto cn
	}
	ao = an
	goto aw
cl:
	m.StepsLeft = b - 1
	fR = Fn6445(m, 1685, p, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		f = A
		g = o
		h = c
		i = p
		j = t
		k = 9
		goto a
	}
	an = fR
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	aU = A
	H = an
	goto g
ax:
	m.StepsLeft = b - 1
	fV = Fn8091(m, ao)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		f = A
		g = o
		h = c
		i = ao
		j = t
		k = 10
		goto a
	}
	ap = fV
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	aU = A
	H = ap
	goto g
aB:
	fZ = *(*int32)(unsafe.Add(a, uint32(o)))
	ca = fZ
	goto aC
aD:
	cb = base.B2i32(H == 0)
	if H == 0 {
		ci = cb
		cj = o
		ck = H
		a2 = t
		goto aY
	}
	cc = cb
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = c
	aq = base.B2i32(c == 0)
	goto aH
aI:
	if aq != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn2819(m, d, c)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		f = aq
		g = o
		h = c
		i = aV
		j = aW
		k = 11
		goto a
	}
	goto d
aL:
	m.G0 = n + 16
	m.StepsLeft = b
	return d
aM:
	m.StepsLeft = b - 1
	Fn2455(m, d)
	a = m.M
	b = m.StepsLeft
	f7 = m.G1
	if f7 == 1 {
		f = Q
		g = R
		h = c
		i = S
		j = T
		k = 12
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16815930)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		f = aX
		g = aY
		h = c
		i = aZ
		j = a0
		k = 13
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	gd = *(*int32)(unsafe.Add(a, _consts[27]))
	if d == 0 {
		goto o
	}
	if d&3 != 0 {
		goto o
	}
	X = d + 4
c:
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if as == 0 {
		goto co
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if ge&8220 != 0 {
		goto cp
	}
	cg = as
cq:
	ch = cg
cr:
	*(*int32)(unsafe.Add(a, uint32(n))) = ch
	at = gd
	goto aU
o:
	switch d {
	case 0:
		X = 18652948
		goto c
	default:
	case 2:
		goto cs
	case 6:
		goto ct
	}
	if d&1 != 0 {
		goto cu
	}
	ce = 18654428
cv:
	X = ce
	goto c
ct:
	X = 18652944
	goto c
cs:
	X = 18652940
	goto c
cu:
	ce = 18652876
	goto cv
co:
	ch = 0
	goto cr
cp:
	cf = as
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(cf+20)))
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if gf&8220 != 0 {
		cf = a1
		goto cw
	}
	cg = a1
	goto cq
aV:
	m.StepsLeft = b - 1
	Fn2345(m, at, 16959002, n)
	a = m.M
	b = m.StepsLeft
	gh = m.G1
	if gh == 1 {
		f = U
		g = at
		h = c
		i = V
		j = W
		k = 14
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	goto a0
a1:
	gl = m.G1
	if gl == 2 {
		goto cx
	}
	au = 16849689
	a4 = a2
	a5 = c
cy:
	gu = m.G1
	if gu == 2 {
		goto cz
	}
	a6 = 0
cA:
	gB = m.G1
	cl = 0
	if base.B2i32(gB == cl)|base.B2i32(a6 == cl) != 0 {
		goto cB
	}
	a7 = au
cC:
	gE = m.G1
	if base.B2i32(gE == 0)|base.B2i32(a6 == 1) != 0 {
		goto cD
	}
cE:
	gG = m.G1
	if gG == 0 {
		goto cF
	}
cG:
	gQ = m.G1
	if gQ == 1 {
		f = ci
		g = cj
		h = c
		i = ck
		j = a2
		k = 15
		goto a
	}
	goto a2
cx:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 12
	gq = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(a3)))
	gs = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	au = gr
	a4 = gs
	a5 = gt
	goto cy
p:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = co
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = cn
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = a5
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 12
	goto cG
cz:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	a6 = gA
	goto cA
cB:
	m.StepsLeft = b - 1
	gC = Fn2451(m, au, a4, a5)
	a = m.M
	b = m.StepsLeft
	gD = m.G1
	if gD == 1 {
		cn = au
		co = 0
		goto p
	}
	a7 = gC
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn2474(m, a7)
	a = m.M
	b = m.StepsLeft
	cm = 1
	gF = m.G1
	if gF == cm {
		cn = a7
		co = cm
		goto p
	}
	goto cE
cF:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3057(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, cL, cM, cN, cO, cP, f, cQ, cR, cS, cT, cU, cV, cW, c, h int32
	var aE, W, bm, aF, bn, cX, cY, cZ, c0, c1, c2, c3, q, c4, c5, bo int32
	var bp, c6, X, d, c7, bq, c8, aG, Y, c9, br, Z, bs, bt, bu, da int32
	var bv, bw, aH, aa, aI, u, r, i, bx, db, by, aJ, dc, aK, dd, bz int32
	var aL, bA, de, ab, df, aM, dg, dh, bB, di, ac, ad, aN, dj, bC, bD int32
	var dk, dl, dm, dn, do, ae, dp, dq, dr, ds, aO, af, ag, bE, dt, du int32
	var dv, dw, dx, dy, dz, ah, dA, dB, j, dC, v, ai, dD, bF, dE, bG int32
	var dF, dG, bH, dH, aP, dI, dJ, w, dK, aQ, dL, dM, bI, dN, dO, aR int32
	var dP, dQ, dR, dS, aS, aT, aU, dT, dU, dV, dW, dX, dY, aj, dZ, d0 int32
	var d1, d2, d3, x, ak, d4, al, k, y, bJ, bK, l, d5, bL, z, aV int32
	var d6, bM, d7, A, d8, bN, aW, d9, aX, ea, bO, aY, bP, eb, am, ec int32
	var aZ, ed, ee, bQ, ef, bR, an, ao, eg, bS, eh, ei, ej, ek, el, ap int32
	var em, en, eo, ep, a0, aq, ar, bT, eq, er, es, et, eu, ev, ew, as int32
	var ex, ey, n, ez, B, at, eA, bU, eB, bV, eC, eD, bW, eE, a1, eF int32
	var eG, C, eH, a2, eI, eJ, bX, eK, eL, a3, eM, eN, eO, eP, a4, a5 int32
	var a6, eQ, eR, eS, eT, eU, eV, au, eW, eX, eY, bY, eZ, e0, a7, bZ int32
	var e1, b0, b1, b2, b3, D, a8, a9, b4, av, e2, b5, ba, e3, b6, aw int32
	var b7, b8, ax, ay, E, az, aA, e4, s, bb, bc, bd, b9, e5, ca, t int32
	var be, bf, e6, aB, bg, bh, bi, e7, e8, e9, fa, cb, e, cc, cd, ce int32
	var cf, fb, cg, ch, ci, cj, ck, cl, cm, cn, co, cp, cq, cr, fc, cs int32
	var fd, ct, cu, cv, fe, cw, ff, cx, cy, cz, F, G, H, I, J, fg int32
	var fh, fi, cA, cB, cC, cD, cE, fj, fk, fl, K, L, N, O, P, Q int32
	var fm, fn, fo, fp, fq, fr, g, fs, ft, fu int32
	var fv, R, cF, o, bj, cG, S, bk, aC, bl, fw, T, fx, aD, cH, cI int64
	var cJ, U, cK, V int64
	var fy, fz, fA float64
	_, _ = dQ, eN
	p = 0
	cL = m.G1
	if cL == 2 {
		goto i
	}
	c = l0
	h = l1
	aE = l2
	W = p
	bm = p
	aF = p
	bn = p
	R = 0
j:
	cX = m.G1
	if cX == 2 {
		goto k
	}
	q = p
l:
	c4 = m.G1
	if c4 == 0 {
		goto m
	}
	X = bm
	d = bn
n:
	c7 = m.G1
	if c7 == 0 {
		goto o
	}
	aG = X
	Y = aF
p:
	c9 = m.G1
	if c9 == 0 {
		goto q
	}
	u = W
	r = aG
	i = Y
	bx = p
	o = R
r:
	db = m.G1
	if db == 0 {
		goto s
	}
	ad = c
	aN = h
t:
	dj = m.G1
	bC = 0
	if base.B2i32(dj == bC)|base.B2i32(q == bC) != 0 {
		goto u
	}
v:
	d3 = m.G1
	if d3 == 0 {
		goto w
	}
	x = ad
	ak = aN
x:
	d4 = m.G1
	if d4 == 0 {
		goto y
	}
	k = x
	y = ak
	bJ = u
	bK = r
	l = i
	bj = o
z:
	d5 = m.G1
	if d5 == 0 {
		goto A
	}
	z = bJ
	aV = bK
B:
	d6 = m.G1
	if d6 == 0 {
		goto C
	}
	A = aV
	S = bj
D:
	d8 = m.G1
	if d8 == 0 {
		goto E
	}
	an = k
	ao = y
F:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(q == 1) != 0 {
		goto G
	}
H:
	e0 = m.G1
	if e0 == 0 {
		goto I
	}
	a7 = an
	bZ = ao
J:
	e1 = m.G1
	if e1 == 0 {
		goto K
	}
	b2 = z
	b3 = A
L:
	D = a7
	a8 = bZ
	a9 = b2
	b4 = b3
	av = l
	bk = S
M:
	e2 = m.G1
	if e2 == 0 {
		goto N
	}
	b7 = b4
	b8 = av
O:
	ax = D
	ay = a8
	E = a9
	az = b7
	aA = b8
	aC = bk
f:
	e4 = m.G1
	if e4|E == 0 {
		cA = ax
		cB = ay
		cC = E
		cD = az
		cE = aA
		cK = aC
		goto P
	}
	s = ax
	bb = ay
	bc = E
	bd = az
	b9 = aA
	bl = aC
Q:
	e5 = m.G1
	if e5 == 0 {
		goto R
	}
	aB = bb
	bg = bc
	bh = bd
	bi = b9
S:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(q == 2) != 0 {
		goto T
	}
	T = bl
U:
	e9 = m.G1
	if e9 == 0 {
		goto V
	}
	cb = bh
	cI = T
W:
	e = s
	cc = aB
	cd = bg
	ce = cb
	cf = bi
	cJ = cI
X:
	fb = m.G1
	if fb == 0 {
		goto Y
	}
	F = e
	G = cc
	H = cd
	I = ce
	J = cf
	U = cJ
b:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(q == 3) != 0 {
		goto Z
	}
aa:
	fi = m.G1
	if fi == 0 {
		goto ab
	}
	cA = F
	cB = G
	cC = H
	cD = I
	cE = J
	cK = U
P:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(q == 4) != 0 {
		goto ac
	}
ad:
	fl = m.G1
	if fl == 0 {
		goto ae
	}
	m.StepsLeft = b
	return
i:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 36
	cP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(f)))
	cR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fv = *(*int64)(unsafe.Add(a, uint32(f)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = cQ
	h = cW
	aE = cR
	W = cS
	bm = cT
	aF = cU
	bn = cV
	R = fv
	goto j
a:
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = Q
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 4
	fr = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = V
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 36
	m.StepsLeft = b
	return
k:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	q = c3
	goto l
m:
	c5 = m.G0
	bo = c5 - 32
	m.G0 = bo
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(c+768))) = bp
	*(*int32)(unsafe.Add(a, uint32(c+564))) = h
	c6 = *(*int32)(unsafe.Add(a, uint32(c+560)))
	X = base.B2i32(c6 == bp)
	d = bo
	goto n
o:
	if X != 0 {
		e = c
		cc = h
		cd = W
		ce = X
		cf = aF
		cJ = R
		goto X
	}
	bq = c + 588
	c8 = *(*int32)(unsafe.Add(a, uint32(bq)))
	aG = bq
	Y = c8
	goto p
q:
	if Y != 0 {
		k = c
		y = h
		bJ = W
		bK = aG
		l = Y
		bj = R
		goto z
	}
	br = c + 584
	Z = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = Z + 1
	*(*int32)(unsafe.Add(a, uint32(c+576))) = bs
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	bt = c + 568
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	if bu != 0 {
		goto af
	}
	bv = 100
	*(*int32)(unsafe.Add(a, uint32(c+580))) = bv
	m.StepsLeft = b - 1
	bw = Fn8209(m, 10400)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bt))) = bw
	aH = bw
	aa = bv
ag:
	if uint32(Z) < uint32(aa) {
		ax = c
		ay = h
		E = aH
		az = Z
		aA = aa
		aC = R
		goto f
	}
	aI = aa + 1000
	*(*int32)(unsafe.Add(a, uint32(c+580))) = aI
	cF = base.I64_extend_i32_u(aI) * 104
	u = aH
	r = Z
	i = aI
	bx = base.B2i32(int64(uint64(cF)>>32) == 0)
	o = cF
	goto r
af:
	da = *(*int32)(unsafe.Add(a, uint32(c+580)))
	aH = bu
	aa = da
	goto ag
s:
	if bx != 0 {
		x = c
		ak = h
		goto x
	}
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = 0
	dc = m.G0
	aK = dc - 16
	m.G0 = aK
	dd = *(*int32)(unsafe.Add(a, _consts[34]))
	if dd != 0 {
		goto ah
	}
	ac = aJ
ai:
	m.G0 = aK + 16
	if ac != 0 {
		F = by
		G = ac
		H = u
		I = r
		J = i
		U = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = 104
	ad = by
	aN = ac
	goto t
ah:
	bz = *(*int32)(unsafe.Add(a, _consts[35]))
	if bz == 0 {
		goto aj
	}
	ab = bz
ak:
	if ab != 0 {
		goto al
	}
am:
	aM = ab
g:
	m.StepsLeft = b - 1
	dg = Fn2800(m, aM)
	a = m.M
	b = m.StepsLeft
	bB = dg
an:
	di = int32(*(*uint16)(unsafe.Add(a, uint32(bB+16))))
	ac = int32(uint32(di)>>6) & 1
	goto ai
ao:
	dh = *(*int32)(unsafe.Add(a, uint32(ab+328)))
	bB = dh
	goto an
aj:
	aL = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = aL
	if aL == 0 {
		aM = aJ
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	if bA == 0 {
		aM = aJ
		goto g
	}
	de = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	ab = de
	goto ak
al:
	df = *(*int32)(unsafe.Add(a, _consts[36]))
	if df == 0 {
		goto ao
	}
	goto am
u:
	bD = 0
	dk = m.G1
	if dk == 2 {
		goto ap
	}
	aO = ad
	af = 16783268
	ag = d
	bE = bD
aq:
	dt = m.G1
	if dt == 2 {
		goto ar
	}
	ah = bD
as:
	dA = m.G1
	if dA == 0 {
		goto at
	}
	v = aO
	ai = bE
au:
	dD = m.G1
	if v != 0 {
		goto av
	}
	bF = 1
aw:
	if bF != 0 {
		goto ax
	}
	aP = v
ay:
	dI = m.G1
	if dI == 0 {
		goto az
	}
	w = ag
aA:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(ah == 1) != 0 {
		goto aB
	}
	bI = aP
aC:
	dN = m.G1
	if dN == 0 {
		goto aD
	}
	aR = bI
aE:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(ah == 2) != 0 {
		goto aF
	}
aG:
	dS = m.G1
	if dS == 0 {
		goto aH
	}
aI:
	d2 = m.G1
	if d2 == 1 {
		K = ad
		L = aN
		N = u
		O = r
		P = i
		V = o
		Q = 0
		goto a
	}
	goto v
ap:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 16
	do = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(ae)))
	dq = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aO = dp
	af = ds
	ag = dq
	bE = dr
	goto aq
c:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = aU
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ai
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 16
	goto aI
ar:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	ah = dz
	goto as
at:
	dB = m.G0
	j = dB - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	m.StepsLeft = b - 1
	dC = Fn6543(m)
	a = m.M
	b = m.StepsLeft
	v = base.B2i32(dC == 0)
	ai = j
	goto au
av:
	bF = dD
	goto aw
ax:
	dE = m.G1
	bG = 0
	if base.B2i32(dE == bG)|base.B2i32(ah == bG) != 0 {
		goto aJ
	}
	bH = v
aK:
	dH = m.G1
	if dH == 0 {
		goto aL
	}
	aP = bH
	goto ay
aJ:
	m.StepsLeft = b - 1
	dF = Fn6458(m, 1833, ai)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		aS = v
		aT = ag
		aU = 0
		goto c
	}
	bH = dF
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	dJ = *(*int32)(unsafe.Add(a, _consts[37]))
	w = dJ
	goto aA
aB:
	aQ = 1
	m.StepsLeft = b - 1
	dL = Fn8174(m, 16951607, 8, aQ, w)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == aQ {
		aS = aP
		aT = w
		aU = aQ
		goto c
	}
	bI = dL
	goto aC
aD:
	dO = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	aR = dO
	goto aE
aF:
	m.StepsLeft = b - 1
	dQ = Fn8028(m, w, af, aR)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		aS = aR
		aT = w
		aU = 2
		goto c
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	al = Fn8212(m, u, base.I32_wrap_i64(o))
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		F = x
		G = ak
		H = al
		I = r
		J = i
		U = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(x+568))) = al
	s = x
	bb = ak
	bc = al
	bd = r
	b9 = i
	bl = o
	goto Q
A:
	bL = *(*int32)(unsafe.Add(a, uint32(k+568)))
	z = bL
	aV = base.B2i32(bL == 0)
	goto B
C:
	if aV != 0 {
		*(*int32)(unsafe.Add(a, uint32(k+580))) = l
		cG = base.I64_extend_i32_u(l) * 104
		A = base.B2i32(int64(uint64(cG)>>32) == 0)
		S = cG
		goto D
	}
	bM = k + 580
	d7 = *(*int32)(unsafe.Add(a, uint32(bM)))
	D = k
	a8 = y
	a9 = z
	b4 = bM
	av = d7
	bk = bj
	goto M
E:
	if A != 0 {
		a7 = k
		bZ = y
		goto J
	}
	bN = *(*int32)(unsafe.Add(a, _consts[0]))
	aW = 0
	d9 = m.G0
	aX = d9 - 16
	m.G0 = aX
	ea = *(*int32)(unsafe.Add(a, _consts[34]))
	if ea != 0 {
		goto aM
	}
	bR = aW
aN:
	m.G0 = aX + 16
	if bR != 0 {
		F = bN
		G = y
		H = z
		I = A
		J = l
		U = S
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 104
	an = bN
	ao = d + 16
	goto F
aM:
	bO = *(*int32)(unsafe.Add(a, _consts[35]))
	if bO == 0 {
		goto aO
	}
	am = bO
aP:
	if am != 0 {
		goto aQ
	}
aR:
	aZ = am
h:
	m.StepsLeft = b - 1
	ed = Fn2800(m, aZ)
	a = m.M
	b = m.StepsLeft
	bQ = ed
aS:
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(bQ+16))))
	bR = int32(uint32(ef)>>6) & 1
	goto aN
aT:
	ee = *(*int32)(unsafe.Add(a, uint32(am+328)))
	bQ = ee
	goto aS
aO:
	aY = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = aY
	if aY == 0 {
		aZ = aW
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aY+28)))
	if bP == 0 {
		aZ = aW
		goto h
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bP+12)))
	am = eb
	goto aP
aQ:
	ec = *(*int32)(unsafe.Add(a, _consts[36]))
	if ec == 0 {
		goto aT
	}
	goto aR
G:
	bS = 0
	eh = m.G1
	if eh == 2 {
		goto aU
	}
	a0 = an
	aq = 16783268
	ar = ao
	bT = bS
aV:
	eq = m.G1
	if eq == 2 {
		goto aW
	}
	as = bS
aX:
	ex = m.G1
	if ex == 0 {
		goto aY
	}
	B = a0
	at = bT
aZ:
	eA = m.G1
	if B != 0 {
		goto a0
	}
	bU = 1
a1:
	if bU != 0 {
		goto a2
	}
	a1 = B
a3:
	eF = m.G1
	if eF == 0 {
		goto a4
	}
	C = ar
a5:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(as == 1) != 0 {
		goto a6
	}
	bX = a1
a7:
	eK = m.G1
	if eK == 0 {
		goto a8
	}
	a3 = bX
a9:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(as == 2) != 0 {
		goto ba
	}
bb:
	eP = m.G1
	if eP == 0 {
		goto bc
	}
bd:
	bY = 1
	eZ = m.G1
	if eZ == bY {
		K = an
		L = ao
		N = z
		O = A
		P = l
		V = S
		Q = bY
		goto a
	}
	goto H
aU:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 16
	el = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(ap)))
	en = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ep = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	a0 = em
	aq = ep
	ar = en
	bT = eo
	goto aV
d:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = a6
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(au))) = a4
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = a5
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = at
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 16
	goto bd
aW:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	as = ew
	goto aX
aY:
	ey = m.G0
	n = ey - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(n))) = a0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	m.StepsLeft = b - 1
	ez = Fn6543(m)
	a = m.M
	b = m.StepsLeft
	B = base.B2i32(ez == 0)
	at = n
	goto aZ
a0:
	bU = eA
	goto a1
a2:
	eB = m.G1
	bV = 0
	if base.B2i32(eB == bV)|base.B2i32(as == bV) != 0 {
		goto be
	}
	bW = B
bf:
	eE = m.G1
	if eE == 0 {
		goto bg
	}
	a1 = bW
	goto a3
be:
	m.StepsLeft = b - 1
	eC = Fn6458(m, 1833, at)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		a4 = B
		a5 = ar
		a6 = 0
		goto d
	}
	bW = eC
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	eG = *(*int32)(unsafe.Add(a, _consts[37]))
	C = eG
	goto a5
a6:
	a2 = 1
	m.StepsLeft = b - 1
	eI = Fn8174(m, 16951607, 8, a2, C)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == a2 {
		a4 = a1
		a5 = C
		a6 = a2
		goto d
	}
	bX = eI
	goto a7
a8:
	eL = *(*int32)(unsafe.Add(a, uint32(at)+12))
	a3 = eL
	goto a9
ba:
	m.StepsLeft = b - 1
	eN = Fn8028(m, C, aq, a3)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		a4 = a3
		a5 = C
		a6 = 2
		goto d
	}
	goto bb
bc:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	b0 = a7 + 568
	m.StepsLeft = b - 1
	b1 = Fn8209(m, base.I32_wrap_i64(S))
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	b2 = b1
	b3 = b0
	goto L
N:
	b5 = D + 576
	ba = *(*int32)(unsafe.Add(a, uint32(b5)))
	e3 = base.I32_rem_u_s(ba+1, av)
	*(*int32)(unsafe.Add(a, uint32(b5))) = e3
	b6 = D + 584
	aw = *(*int32)(unsafe.Add(a, uint32(b6)))
	if uint32(av) <= uint32(aw) {
		ax = D
		ay = a8
		E = a9
		az = ba
		aA = aw
		aC = bk
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = aw + 1
	b7 = ba
	b8 = aw
	goto O
R:
	ca = 104
	t = bc + bd*ca
	*(*int32)(unsafe.Add(a, uint32(s+572))) = t
	base.MemoryFill(m, t, int32(0), ca)
	be = s + 592
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(t+4))) = bf
	*(*int32)(unsafe.Add(a, uint32(be))) = bf + 1
	e6 = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	*(*int32)(unsafe.Add(a, uint32(t))) = e6<<12 | bb
	aB = t + 32
	bg = t
	bh = bf
	bi = be
	goto S
T:
	m.StepsLeft = b - 1
	fw = Fn6406(m)
	a = m.M
	b = m.StepsLeft
	e8 = m.G1
	if e8 == 1 {
		K = s
		L = aB
		N = bg
		O = bh
		P = bi
		V = bl
		Q = 2
		goto a
	}
	T = fw
	goto U
V:
	fx = *(*int64)(unsafe.Add(a, uint32(s+608)))
	aD = T - fx
	fa = base.B2i32(uint64(T) < uint64(aD))
	if uint64(T) < uint64(aD) {
		goto bh
	}
	cH = aD
bi:
	*(*int64)(unsafe.Add(a, uint32(aB))) = cH
	cb = fa
	cI = aD
	goto W
bh:
	cH = 0
	goto bi
Y:
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	ch = e + 8
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if uint32(ci) < uint32(cg) {
		goto bj
	}
	cm = base.I32_trunc_sat_f64_u(base.F64_mul(base.F64_convert_i32_u(ci), float64(0.98)))
	cn = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(cm) < uint32(cn) {
		goto bk
	}
	co = cm
bl:
	cp = co
bm:
	*(*int32)(unsafe.Add(a, uint32(ch))) = cp
	if aE == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 0
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(e+564))))
	if fe&32 != 0 {
		goto e
	}
	cw = e + 812
	ff = *(*int32)(unsafe.Add(a, uint32(cw)))
	fA = *(*float64)(unsafe.Add(a, _consts[32]))
	cx = base.I32_trunc_sat_f64_u(base.F64_div(base.F64_convert_i32_u(ff), base.F64_add(base.F64_div(base.F64_add(fA, float64(-1)), float64(10)), float64(1))))
	cy = *(*int32)(unsafe.Add(a, _consts[33]))
	if uint32(cx) < uint32(cy) {
		goto bo
	}
	cz = cx
bp:
	*(*int32)(unsafe.Add(a, uint32(cw))) = cz
e:
	m.G0 = d + 32
	m.StepsLeft = b
	return
bj:
	cj = *(*int32)(unsafe.Add(a, _consts[28]))
	fy = *(*float64)(unsafe.Add(a, _consts[29]))
	ck = base.I32_trunc_sat_f64_u(base.F64_mul(fy, base.F64_convert_i32_u(cg)))
	if uint32(cj) < uint32(ck) {
		goto bq
	}
	cl = ck
br:
	cp = cl
	goto bm
bq:
	cl = cj
	goto br
bk:
	co = cn
	goto bl
bn:
	cq = e + 812
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	fc = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if uint32(fc) <= uint32(cr) {
		goto e
	}
	cs = e + 784
	fd = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = fd | 32
	ct = *(*int32)(unsafe.Add(a, _consts[31]))
	fz = *(*float64)(unsafe.Add(a, _consts[32]))
	cu = base.I32_trunc_sat_f64_u(base.F64_mul(fz, base.F64_convert_i32_u(cr)))
	if uint32(ct) < uint32(cu) {
		goto bs
	}
	cv = cu
bt:
	*(*int32)(unsafe.Add(a, uint32(cq))) = cv
	goto e
bs:
	cv = ct
	goto bt
bo:
	cz = cy
	goto bp
Z:
	m.StepsLeft = b - 1
	Fn2804(m)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		K = F
		L = G
		N = H
		O = I
		P = J
		V = U
		Q = 3
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn2365(m, 16798407, 0)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		K = cA
		L = cB
		N = cC
		O = cD
		P = cE
		V = cK
		Q = 4
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3331(m *base.Module, l0 int32, l1 int32) int32 {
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
	cK = base.B2i32(ao == 17891756)
	if ao == 17891756 {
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
	Fn2371(m, O, 17891756)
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
	if aI == 18003964 {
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
	Fn2371(m, aq, 18003964)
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
	Fn2372(m, ar, 16892669)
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
	gt = *(*int32)(unsafe.Add(a, _consts[22]))
	bK = gt
	goto bj
bk:
	m.StepsLeft = b - 1
	gv = Fn1414(m, bK, aP)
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
	g7 = *(*int32)(unsafe.Add(a, _consts[39]))
	g8 = *(*int32)(unsafe.Add(a, _consts[10]))
	bO = g8
	bP = g7
	goto bt
bu:
	m.StepsLeft = b - 1
	ha = Fn5881(m, bO, aV, bN, bP)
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
	hG = *(*int32)(unsafe.Add(a, _consts[40]))
	aY = hG
	aZ = dz ^ au - dz
	goto bD
bE:
	bS = 1
	m.StepsLeft = b - 1
	hI = Fn1604(m, aY, bS, bS)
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
	ig = *(*int32)(unsafe.Add(a, _consts[40]))
	a1 = ig
	a2 = dL ^ aw - dL
	goto bR
bS:
	bX = 1
	m.StepsLeft = b - 1
	ii = Fn1604(m, a1, bX, bX)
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
	iP = *(*int32)(unsafe.Add(a, _consts[40]))
	a4 = iP
	a5 = dX ^ ay - dX
	goto b5
b6:
	b2 = 1
	m.StepsLeft = b - 1
	iR = Fn1604(m, a4, b2, b2)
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
	jo = *(*int32)(unsafe.Add(a, _consts[40]))
	a6 = jo
	a7 = d9 ^ aA - d9
	goto cj
ck:
	b7 = 1
	m.StepsLeft = b - 1
	jq = Fn1604(m, a6, b7, b7)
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
	jG = Fn1416(m, 4, a8)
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
	j2 = Fn8202(m, aB)
	a = m.M
	b = m.StepsLeft
	j3 = *(*int32)(unsafe.Add(a, _consts[41]))
	cc = j2
	cd = j3
	goto cx
cy:
	el = 0
	m.StepsLeft = b - 1
	j5 = Fn6291(m, aB, cc, cd, el)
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
	kk = Fn6298(m, ah)
	a = m.M
	b = m.StepsLeft
	cf = kk
	goto cD
aC:
	m.StepsLeft = b - 1
	km = Fn1416(m, 4, v)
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
	kp = Fn1428(m, e, ba)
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
	kQ = Fn2965(m, bg, aD, 4, bf)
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
	kU = Fn4430(m, K)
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
	Fn2372(m, aE, 16866328)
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
func Fn3517(m *base.Module, l0 int32) int32 {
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
	Fn5918(m, l)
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
	dz = Fn8043(m, S, z)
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
	dH = Fn3369(m, p)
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
	dO = Fn3409(m, l)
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
	cb = *(*int32)(unsafe.Add(a, _consts[21]))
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
	ei = Fn4887(m, au, aw)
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
	en = Fn2373(m, W, 17997804)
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
	cl = *(*int32)(unsafe.Add(a, _consts[21]))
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
	*(*int32)(unsafe.Add(a, _consts[26])) = er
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
	Fn5918(m, e)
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
	eL = *(*int32)(unsafe.Add(a, _consts[42]))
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
	Fn6851(m, aC)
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
	e5 = Fn6854(m, aC, bd, aD)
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
	fj = Fn3409(m, q)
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
	cz = *(*int32)(unsafe.Add(a, _consts[21]))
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
	fN = Fn4887(m, aH, aJ)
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
	fS = Fn2373(m, Y, 17997804)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[21]))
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
	*(*int32)(unsafe.Add(a, _consts[26])) = fW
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
	gc = *(*int32)(unsafe.Add(a, _consts[17]))
	aN = gc
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2345(m, aN, 16834645, 0)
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
	Fn2455(m, O)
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
	gk = *(*int32)(unsafe.Add(a, _consts[17]))
	aO = gk
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2345(m, aO, 16834645, 0)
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
	gq = *(*int32)(unsafe.Add(a, _consts[26]))
	aQ = gq
	goto aO
aP:
	gs = m.G1
	if gs == 2 {
		goto b6
	}
	aR = 16793579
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
	gI = Fn2451(m, aR, bx, by)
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
	Fn2474(m, bA)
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
	hf = *(*int32)(unsafe.Add(a, _consts[26]))
	hg = *(*int32)(unsafe.Add(a, uint32(C+24)))
	aU = hg
	ad = hf
	goto cl
cm:
	m.StepsLeft = b - 1
	hi = Fn2451(m, 16852249, ad, aU)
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
	hn = *(*int32)(unsafe.Add(a, _consts[43]))
	aW = hn
	goto cr
cs:
	m.StepsLeft = b - 1
	hp = Fn6853(m, ae, aW, 27)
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
	Fn2474(m, ae)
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
	hG = *(*int32)(unsafe.Add(a, _consts[17]))
	aX = hG
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2345(m, aX, 16844383, 0)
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
	Fn2455(m, P)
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
	hO = *(*int32)(unsafe.Add(a, _consts[17]))
	bS = hO
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn2345(m, bS, 16834645, 0)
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
func Fn3652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32 {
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
	cM = Fn3388(m, B, N, O)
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
	db = Fn8062(m, aC, aF, bn, Y)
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
	*(*int32)(unsafe.Add(a, _consts[26])) = bo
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
	dt = Fn8051(m, ac, N, O, T)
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
	dw = *(*int32)(unsafe.Add(a, _consts[26]))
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
	dP = Fn2373(m, ae, 18012304)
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
	ep = Fn2373(m, ag, 18012304)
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
	es = Fn6366(m, aL, aM)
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
	eH = Fn6458(m, 2337, t)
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
	aO = *(*int32)(unsafe.Add(a, _consts[26]))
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
	*(*int32)(unsafe.Add(a, uint32(j+60))) = 16882249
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
	eP = Fn3375(m, ak, 3, 2)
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
	eT = Fn4254(m, F)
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
	fg = Fn2373(m, an, 18012304)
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
	fy = Fn6458(m, 2334, ao)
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
	*(*int32)(unsafe.Add(a, _consts[26])) = 8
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
	*(*int32)(unsafe.Add(a, _consts[26])) = 28
	a0 = -1
	goto l
bU:
	m.StepsLeft = b - 1
	fZ = Fn8041(m, ar, as, at, au, w)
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
	f3 = Fn8041(m, ar, as, at, au, 0)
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
	gi = *(*int32)(unsafe.Add(a, _consts[26]))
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
	gC = Fn2373(m, ax, 18012304)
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
	gX = Fn6458(m, 2337, Q)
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
	hg = Fn2373(m, az, 18012304)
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
	hj = Fn6366(m, a5, a6)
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
	*(*int32)(unsafe.Add(a, uint32(j+56))) = 16794529
	hy = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(j+44))) = hy
	S = a7
	goto c
aZ:
	if T < 0 {
		goto ch
	}
	ci = 16882249
ci:
	*(*int32)(unsafe.Add(a, uint32(j+56))) = ci
	hA = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, uint32(j+44))) = hA
	goto a0
ch:
	ci = 16882767
	goto ci
a1:
	m.G0 = k + 4112
	m.StepsLeft = b
	return S
}
func Fn3739(m *base.Module, l0 int32, l1 int32) int32 {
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
	ci = Fn3686(m, e)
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
	if S == 17892528 {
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
	Fn2371(m, H, 17892528)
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
	cv = Fn3677(m, d, V, w)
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
	cA = Fn3677(m, q, X, c)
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
	Fn2372(m, J, 16819401)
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
	if ae == 17892528 {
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
	Fn2371(m, aJ, 17892528)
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
	dq = Fn3677(m, d, ai, L)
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
	du = Fn3677(m, d, ak, F)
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
	dy = Fn3677(m, q, N, c)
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
	Fn2372(m, G, 16819401)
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
	dR = *(*int32)(unsafe.Add(a, _consts[44]))
	an = dR
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2345(m, an, 16949041, 0)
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
	dW = *(*int32)(unsafe.Add(a, _consts[44]))
	ao = dW
	goto al
am:
	m.StepsLeft = b - 1
	Fn2345(m, ao, 16948608, 0)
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
	d1 = *(*int32)(unsafe.Add(a, _consts[45]))
	ap = d1
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2345(m, ap, 16949865, 0)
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
	d6 = *(*int32)(unsafe.Add(a, _consts[46]))
	aq = d6
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2345(m, aq, 16950161, 0)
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
	eb = *(*int32)(unsafe.Add(a, _consts[46]))
	a9 = eb
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2345(m, a9, 16950256, 0)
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
func Fn3740(m *base.Module, l0 int32, l1 int32) int32 {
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
	ci = Fn3686(m, e)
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
	if S == 17892528 {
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
	Fn2371(m, H, 17892528)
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
	cv = Fn3677(m, d, V, w)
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
	cA = Fn3677(m, q, X, c)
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
	Fn2372(m, J, 16819401)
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
	if ae == 17892528 {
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
	Fn2371(m, aJ, 17892528)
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
	dq = Fn3677(m, d, ai, L)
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
	du = Fn3677(m, d, ak, F)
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
	dy = Fn3677(m, q, N, c)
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
	dM = dJ | dL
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
	dE = dC | dD
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(dE)
	bK = 1
	dF = base.I32_rem_u_s(O+bK, aP)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+aO))))
	bL = aQ + bK
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	dI = dG | dH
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
	Fn2372(m, G, 16819401)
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
	dR = *(*int32)(unsafe.Add(a, _consts[44]))
	an = dR
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2345(m, an, 16949041, 0)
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
	dW = *(*int32)(unsafe.Add(a, _consts[44]))
	ao = dW
	goto al
am:
	m.StepsLeft = b - 1
	Fn2345(m, ao, 16948608, 0)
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
	d1 = *(*int32)(unsafe.Add(a, _consts[45]))
	ap = d1
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2345(m, ap, 16949865, 0)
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
	d6 = *(*int32)(unsafe.Add(a, _consts[46]))
	aq = d6
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2345(m, aq, 16950161, 0)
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
	eb = *(*int32)(unsafe.Add(a, _consts[46]))
	a9 = eb
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2345(m, a9, 16950256, 0)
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
func Fn3741(m *base.Module, l0 int32, l1 int32) int32 {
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
	ci = Fn3686(m, e)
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
	if S == 17892528 {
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
	Fn2371(m, H, 17892528)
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
	cv = Fn3677(m, d, V, w)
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
	cA = Fn3677(m, q, X, c)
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
	Fn2372(m, J, 16819401)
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
	if ae == 17892528 {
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
	Fn2371(m, aJ, 17892528)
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
	dq = Fn3677(m, d, ai, L)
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
	du = Fn3677(m, d, ak, F)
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
	dy = Fn3677(m, q, N, c)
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
	dM = dJ ^ dL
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
	dE = dC ^ dD
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(dE)
	bK = 1
	dF = base.I32_rem_u_s(O+bK, aP)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(dF+aO))))
	bL = aQ + bK
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	dI = dG ^ dH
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
	Fn2372(m, G, 16819401)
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
	dR = *(*int32)(unsafe.Add(a, _consts[44]))
	an = dR
	goto af
ag:
	m.StepsLeft = b - 1
	Fn2345(m, an, 16949041, 0)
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
	dW = *(*int32)(unsafe.Add(a, _consts[44]))
	ao = dW
	goto al
am:
	m.StepsLeft = b - 1
	Fn2345(m, ao, 16948608, 0)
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
	d1 = *(*int32)(unsafe.Add(a, _consts[45]))
	ap = d1
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2345(m, ap, 16949865, 0)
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
	d6 = *(*int32)(unsafe.Add(a, _consts[46]))
	aq = d6
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn2345(m, aq, 16950161, 0)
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
	eb = *(*int32)(unsafe.Add(a, _consts[46]))
	a9 = eb
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn2345(m, a9, 16950256, 0)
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
func Fn3790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	R = 17893248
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
	bz = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bz
	c0 = *(*int32)(unsafe.Add(a, uint32(bz+28)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0+12)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+328)))
	ay = c2
	az = ax
	goto aI
aJ:
	m.StepsLeft = b - 1
	c4 = Fn2826(m, ay, av, aw, R)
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
	Fn2819(m, u, w)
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
	W = 17893248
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
	bK = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bK
	dI = *(*int32)(unsafe.Add(a, uint32(bK+28)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI+12)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+328)))
	aF = dK
	aG = aE
	goto aU
aV:
	m.StepsLeft = b - 1
	dM = Fn2826(m, aF, aC, aD, W)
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
	Fn2819(m, u, t)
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
	bR = 16911137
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
	y = *(*int32)(unsafe.Add(a, _consts[47]))
	aN = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, _consts[48]))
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
	ec = *(*int32)(unsafe.Add(a, _consts[49]))
	aa = ec
	goto K
L:
	m.StepsLeft = b - 1
	Fn2345(m, aa, 16795734, 0)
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
	eh = *(*int32)(unsafe.Add(a, _consts[49]))
	ab = eh
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2345(m, ab, 16795734, 0)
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
	em = *(*int32)(unsafe.Add(a, _consts[49]))
	ac = em
	goto W
X:
	m.StepsLeft = b - 1
	Fn2345(m, ac, 16795712, 0)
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
	er = *(*int32)(unsafe.Add(a, _consts[49]))
	ag = er
	ah = e - -64
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn2345(m, ag, 16930138, ah)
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
	ew = *(*int32)(unsafe.Add(a, _consts[49]))
	aj = ew
	ak = e + 48
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn2345(m, aj, 16886909, ak)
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
	eB = *(*int32)(unsafe.Add(a, _consts[49]))
	am = eB
	an = e + 32
	goto an
ao:
	m.StepsLeft = b - 1
	Fn2345(m, am, 16884273, an)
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
	Fn2345(m, ap, 16783639, aq)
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
	Fn2345(m, bk, 16783698, e)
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
func Fn3843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	d7 = Fn1919(m, az)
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
	ea = *(*int32)(unsafe.Add(a, _consts[15]))
	if ea <= bV {
		bh = 0
		goto g
	}
	eb = *(*int32)(unsafe.Add(a, uint32(bV<<4)+uint32(_consts[16])))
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
	eG = Fn5886(m, bj, ag, bj)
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
	Fn7938(m, eV+8, b8, eY)
	a = m.M
	b = m.StepsLeft
	eZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	m.StepsLeft = b - 1
	e0 = Fn7659(m, 16921333, 3, eZ+40)
	a = m.M
	b = m.StepsLeft
	e1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	ah = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = ah
	e2 = *(*int32)(unsafe.Add(a, uint32(ah+108)))
	if uint32(e2) < 4 {
		aD = -1
		goto c
	}
	b9 = ah + 104
	m.StepsLeft = b - 1
	Fn6444(m, b9)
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
	fr = Fn2944(m, 576)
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
	Fn7714(m, bl, aF, bm, bn, bo)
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
	fI = Fn7721(m, ak)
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
	fL = Fn3844(m, c, aG, L)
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
	fO = *(*int32)(unsafe.Add(a, _consts[50]))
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
	fR = Fn6292(m, 16889992, 14)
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
	*(*int32)(unsafe.Add(a, _consts[50])) = br
	goto bl
S:
	fV = *(*int32)(unsafe.Add(a, _consts[51]))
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
	gi = Fn6901(m, W, an, ap)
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
	gq = Fn6882(m, W, an, 0)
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
	gu = Fn6880(m, W, an)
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
	gL = *(*int32)(unsafe.Add(a, _consts[51]))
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
	g2 = Fn6891(m, aP, bA, cB, bB, bB)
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
	hz = *(*int32)(unsafe.Add(a, _consts[22]))
	bD = hz
	goto bW
bX:
	m.StepsLeft = b - 1
	hB = Fn1414(m, bD, aU)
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
	id = *(*int32)(unsafe.Add(a, _consts[10]))
	bG = id
	goto b6
b7:
	m.StepsLeft = b - 1
	ig = Fn5881(m, bG, aY, bE, bF)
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
	iu = Fn1428(m, R, a0)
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
	iR = *(*int32)(unsafe.Add(a, _consts[10]))
	bL = iR
	goto cg
ch:
	m.StepsLeft = b - 1
	iT = Fn5881(m, bL, ba, bJ, bK)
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
	i7 = Fn1428(m, R, bc)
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
	ja = Fn3127(m, F, X, R)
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
func Fn4036(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, by, bz, bA, bB, bC, c, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, h, i, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, bY, bZ, b0, b1, b2, b3, b4, j, b5, b6, aP, aQ, aR, b7, b8 int32
	var aS, b9, aT, I, ca, aU, aV, g, aW, B, V, J, K, W, X, Y int32
	var Z, aa, ab, ac, aX, f, ad, ae, af, ag, C, cb, cc, cd, ce, cf int32
	var aY, L, cg, ch, D, aZ, ci, a0, a1, a2, ah, a3, a4, ai, a5, a6 int32
	var cj, a7, aj, ck, a8, cl, cm, N, E, F, y, G, cn, a9, co, cp int32
	var O, cq, ba, P, bb, ak, bc, al, cr, bd, be, bf, bg, am, k, l int32
	var n, o, cs, Q, ct, z, R, cu, cv, bh, cw, an, cx, S, cy, cz int32
	var cA, bi, cB, cC, H, cD, T, cE, cF, cG, ao, U, cH, cI, cJ, ap int32
	var cK, bj, bk, bl, bm, bn, cL, aq, cM, bo, ar, as, cN, cO, cP, bp int32
	var bq, at, br, bs, bt, cQ, cR, cS, cT, cU, p, q, r, s, t, u int32
	var v, cV, cW, cX, cY, cZ, c0, d, c1, c2, c3 int32
	var c4, bu, au, bv, c5, c6, c7, c8, av, A, bw, w, bx, x int64
	_ = cF
	e = 0
	by = m.G1
	if by == 2 {
		goto c
	}
	h = l0
	i = l1
	aw = e
	ax = e
	ay = e
	az = e
	aA = e
	aB = e
	aC = e
	aD = e
	aE = e
	aF = e
	aG = e
	aH = e
	aI = e
	aJ = e
	aK = e
	aL = e
	aM = e
	aN = e
	aO = e
	bu = 0
d:
	bY = m.G1
	if bY == 2 {
		goto e
	}
	j = e
f:
	b5 = m.G1
	if b5 == 0 {
		goto g
	}
	aV = ax
	g = aB
	aW = aD
	B = aE
	V = aF
	J = aG
	K = aH
	W = aI
	X = aJ
	Y = aK
	Z = aL
	aa = aM
	ab = aN
	ac = aO
h:
	aX = aw
	f = aV
	ad = ay
	ae = az
	af = aA
	ag = aC
	C = aW
	au = bu
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = m.G1
	if cb == 0 {
		goto j
	}
	L = aX
k:
	cg = m.G1
	if cg == 0 {
		goto l
	}
	N = L
	E = ad
	F = ae
	y = af
	G = ag
	A = au
m:
	cn = m.G1
	a9 = 0
	if base.B2i32(cn == a9)|base.B2i32(j == a9) != 0 {
		goto n
	}
	O = N
o:
	cq = m.G1
	if cq == 0 {
		goto p
	}
	am = O
	k = E
	l = F
	n = y
	o = G
	w = A
q:
	cs = m.G1
	if cs != 0 {
		goto r
	}
	Q = base.B2i32(C <= 0)
s:
	ct = m.G1
	if ct == 0 {
		goto t
	}
	z = am
	R = Q
u:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(j == 1) != 0 {
		goto v
	}
	an = R
w:
	cx = m.G1
	if cx != 0 {
		goto x
	}
	S = base.B2i32(an == 0)
y:
	cy = m.G1
	if S|cy == 0 {
		goto z
	}
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
	H = S
B:
	cD = m.G1
	if cD == 0 {
		goto C
	}
	T = z
D:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(j == 3) != 0 {
		goto E
	}
F:
	ao = T
	U = H
G:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
I:
	cJ = m.G1
	if cJ == 0 {
		goto J
	}
	bk = ao
	bl = U
K:
	bm = bk
	bn = bl
L:
	cL = m.G1
	if cL == 0 {
		goto M
	}
	ar = bm
	as = bn
N:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(j == 5) != 0 {
		goto O
	}
P:
	cP = m.G1
	if cP == 0 {
		goto Q
	}
	bp = ar
	bq = as
	at = k
	br = l
	bs = n
	bt = o
	bx = w
R:
	cQ = m.G1
	if cQ == 0 {
		goto S
	}
T:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(j == 6) != 0 {
		goto U
	}
V:
	cU = m.G1
	if cU == 0 {
		goto W
	}
	m.StepsLeft = b
	return
c:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 92
	bC = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+40))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+76))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+80))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = bD
	i = bX
	aw = bE
	ax = bF
	ay = bG
	az = bH
	aA = bI
	aB = bJ
	aC = bK
	aD = bL
	aE = bM
	aF = bN
	aG = bO
	aH = bP
	aI = bQ
	aJ = bR
	aK = bS
	aL = bT
	aM = bU
	aN = bV
	aO = bW
	bu = c4
	goto d
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = v
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c0)))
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
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ac
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 92
	m.StepsLeft = b
	return
e:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	j = b4
	goto f
g:
	b6 = m.G0
	aP = 16
	aQ = b6 - aP
	m.G0 = aQ
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	b7 = *(*int32)(unsafe.Add(a, uint32(i+aP)))
	b8 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aS = 4
	b9 = *(*int32)(unsafe.Add(a, uint32(i+aS)))
	aT = h + aS
	I = *(*int32)(unsafe.Add(a, uint32(aT)))
	ca = *(*int32)(unsafe.Add(a, uint32(I)))
	aU = 0
	aV = aU
	g = aQ
	aW = aU
	B = b8
	V = I
	J = aR
	K = b7
	W = aR & -2
	X = b9
	Y = aT
	Z = ca
	aa = I + 86
	ab = I + 88
	ac = h + 12
	goto h
j:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if cc&128 == 0 {
		goto X
	}
	ce = *(*int32)(unsafe.Add(a, uint32(V+80)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce+24)))
	aY = cf
Y:
	L = base.B2i32(uint32(aY) <= uint32(f))
	goto k
X:
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	aY = cd & 8191
	goto Y
l:
	if L != 0 {
		am = L
		k = ad
		l = ae
		n = af
		o = ag
		w = au
		goto q
	}
	bv = 0
	ch = *(*int32)(unsafe.Add(a, uint32(Y)))
	D = *(*int32)(unsafe.Add(a, uint32(ch+60)))
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	switch aZ {
	case 0:
		av = bv
		goto b
	case 1:
		goto Z
	default:
	}
	ci = *(*int32)(unsafe.Add(a, uint32(D+4)))
	a0 = (ci+aZ<<3+15)&-8 + D
	if f <= 53 {
		goto aa
	}
	ah = f - 54
	a3 = int32(uint32(ah)>>9)*80 + a0
	a4 = a3 + 48
	ai = int32(uint32(ah)>>6) & 7
	if ai != 0 {
		goto ab
	}
	a6 = 0
ac:
	c7 = *(*int64)(unsafe.Add(a, uint32(ai<<3+a4+16)))
	cj = *(*int32)(unsafe.Add(a, uint32(a4)))
	a7 = base.I32_wrap_i64(base.I64_popcnt(c7<<(uint(base.I64_extend_i32_u(ah^-1))%64))) + (cj + a6)
ad:
	aj = a7<<3 + D
ae:
	if aj == 0 {
		av = bv
		goto b
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(aj)))
	av = c8
b:
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	a8 = Z + f<<2
	cl = *(*int32)(unsafe.Add(a, uint32(a8)))
	cm = *(*int32)(unsafe.Add(a, _consts[52]))
	N = cm
	E = a8
	F = ck
	y = cl
	G = g + 8
	A = av
	goto m
Z:
	aj = D + 8
	goto ae
aa:
	a1 = 9
	a2 = base.I32_div_s(f, a1)
	c5 = *(*int64)(unsafe.Add(a, uint32(a2<<3+a0)))
	a7 = base.I32_wrap_i64(int64(uint64(c5)>>(uint(base.I64_extend_i32_u((f-a2*a1)*7))%64))) & 127
	goto ad
ab:
	c6 = *(*int64)(unsafe.Add(a, uint32(a3+56)))
	a5 = 9
	a6 = base.I32_wrap_i64(int64(uint64(c6)>>(uint(base.I64_extend_i32_u(ai*a5-a5))%64))) & 511
	goto ac
n:
	m.StepsLeft = b - 1
	co = Fn5818(m, N, y, G)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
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
	O = co
	goto o
p:
	if O == 0 {
		bp = O
		bq = f
		at = E
		br = F
		bs = y
		bt = G
		bx = A
		goto R
	}
	if B == base.I32_wrap_i64(A) {
		goto af
	}
	ba = W
ag:
	if B != 0 {
		goto ah
	}
	P = J
ai:
	bb = 12
	bw = int64(uint64(A) >> 32)
	ak = base.I32_wrap_i64(bw)
	if (F|P)&ak&65535 != 0 {
		goto aj
	}
	bc = 8
ak:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(al+12)))
	if cr == y {
		goto al
	}
	bd = bc
am:
	be = *(*int32)(unsafe.Add(a, uint32(al+bd)))
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	bf = base.B2i32(ak&P&65535 != 0)
	bg = *(*int32)(unsafe.Add(a, uint32(al+4)))
	aX = bg
	f = f + bg
	ad = bf
	ae = ak
	af = be
	ag = P
	C = C + bf
	au = bw
	goto i
af:
	ba = J
	goto ag
ah:
	P = ba
	goto ai
aj:
	bc = bb
	goto ak
al:
	bd = bb
	goto am
r:
	Q = f
	goto s
t:
	if Q != 0 {
		bm = am
		bn = Q
		goto L
	}
	z = g + 12
	R = K + 36
	goto u
v:
	m.StepsLeft = b - 1
	cv = Fn5818(m, R, h, z)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cw = m.G1
	if cw == bh {
		p = z
		q = R
		r = k
		s = l
		t = n
		u = o
		x = w
		v = bh
		goto a
	}
	an = cv
	goto w
x:
	S = an
	goto y
z:
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ao = z
	U = cz
	goto G
A:
	bi = 1
	m.StepsLeft = b - 1
	cB = Fn2827(m, bi, 20)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == bi {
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
	H = cB
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 1
	T = K + 36
	goto D
E:
	m.StepsLeft = b - 1
	cF = Fn5821(m, T, h, H)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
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
	Fn7460(m, U, X, B)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		p = ao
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
	ap = h + 8
	cK = *(*int32)(unsafe.Add(a, uint32(ap)))
	bj = cK + 1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bj
	bk = bj
	bl = ap
	goto K
M:
	aq = i + 12
	cM = *(*int32)(unsafe.Add(a, uint32(aq)))
	bo = C + cM
	*(*int32)(unsafe.Add(a, uint32(aq))) = bo
	ar = bo
	as = aq
	goto N
O:
	m.StepsLeft = b - 1
	Fn4037(m, h, 2478, i)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		p = ar
		q = as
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
	cR = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(g))) = cR
	goto T
U:
	m.StepsLeft = b - 1
	Fn2365(m, 16824023, g)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		p = bp
		q = bq
		r = at
		s = br
		t = bs
		u = bt
		x = bx
		v = 6
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4126(m *base.Module, l0 int32) int32 {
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
	dv = *(*int32)(unsafe.Add(a, _consts[53]))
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
	dO = Fn7002(m, aq, aR, aS, aT, bI)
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
	ep = *(*int32)(unsafe.Add(a, _consts[40]))
	at = ep
	au = bX ^ T - bX
	goto aQ
aR:
	aZ = 1
	m.StepsLeft = c - 1
	er = Fn1604(m, at, aZ, aZ)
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
	eI = *(*int32)(unsafe.Add(a, _consts[54]))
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
	e1 = Fn7002(m, ay, a2, a3, a4, b8)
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
	fA = Fn4447(m, H, 5, 16845851, 3377)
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
	fT = Fn2965(m, V, A, cq, aF)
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
	f7 = Fn4254(m, o)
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 16882767
	gb = *(*int32)(unsafe.Add(a, _consts[49]))
	aL = gb
	goto ag
ah:
	m.StepsLeft = c - 1
	Fn2345(m, aL, 16806091, g)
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
	Fn2345(m, bn, 16786119, cJ)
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
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 16851931
	gN = *(*int32)(unsafe.Add(a, _consts[49]))
	aM = g + 16
	aN = gN
	goto ap
aq:
	m.StepsLeft = c - 1
	Fn2345(m, aN, 16806091, aM)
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
	g7 = *(*int32)(unsafe.Add(a, _consts[55]))
	bu = g7
	goto bI
bJ:
	cZ = 0
	m.StepsLeft = c - 1
	Fn2345(m, bu, 16881461, cZ)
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
func Fn4260(m *base.Module, l0 int32, l1 int32) int32 {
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
	b4 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b4
	em = *(*int32)(unsafe.Add(a, _consts[56]))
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
	eR = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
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
	eM = Fn2812(m, az, aw, ax, ca, ay, bh)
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
	Fn2813(m, l)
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
	Fn6784(m, e)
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
		jD = Fn8140(m, base.F64_mul(c, float64(1.8446744073709552e+19)), X)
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
	cu = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cu
	fg = *(*int32)(unsafe.Add(a, _consts[56]))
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
	fL = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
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
	fG = Fn2812(m, aL, aI, aJ, cz, aK, bq)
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
	Fn2813(m, n)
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
	gk = Fn5242(m, aP)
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
	gG = *(*int32)(unsafe.Add(a, _consts[40]))
	aQ = gG
	aR = cW ^ aa - cW
	goto bC
bD:
	bw = 1
	m.StepsLeft = b - 1
	gI = Fn1604(m, aQ, bw, bw)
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
	gX = Fn5241(m, Z, aS, 3179)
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
	jG = Fn4471(m, p)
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
	jH = Fn4471(m, ad)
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
	hs = Fn4241(m, ba)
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
	jI = Fn4295(m, p, af)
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
	hy = Fn4241(m, bT)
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
	hY = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = hY
	m.StepsLeft = b - 1
	jJ = Fn8150(m, float64(10), base.F64_convert_i32_u(A))
	a = m.M
	b = m.StepsLeft
	hZ = *(*int32)(unsafe.Add(a, _consts[56]))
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
	iw = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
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
	ir = Fn2812(m, a2, aZ, a0, dk, a1, bJ)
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
	Fn2813(m, q)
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
	Fn6784(m, ak)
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
	i7 = Fn1649(m, b0)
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
	ja = Fn1619(m, a7)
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
	jp = Fn4261(m, am, al)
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
func Fn4346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cy, cz, cA, cB, cC, w, cD, cE, cF, cG, cH, cI, cJ, cK, ab int32
	var ac, P, bA, bB, d, h, e, cL, cM, cN, cO, cP, cQ, cR, g, cS int32
	var cT, bC, ad, f, cU, Q, bD, cV, ae, af, aK, aL, cW, bE, cX, cY int32
	var x, y, s, ag, cZ, bF, bG, aM, c0, aN, c1, c2, c3, c4, c5, aO int32
	var c6, c7, c8, ah, F, bH, c9, da, db, dc, dd, de, df, bI, dg, dh int32
	var bJ, G, di, bK, dj, dk, z, dl, bL, bM, dm, dn, aP, bN, ai, aQ int32
	var R, aR, bO, bP, do, aS, dp, bQ, aT, dq, dr, ds, dt, du, dv, aU int32
	var dw, dx, dy, bR, bS, dz, aj, dA, bT, aV, dB, bU, dC, dD, dE, dF int32
	var dG, bV, dH, dI, S, aW, dJ, dK, dL, dM, dN, dO, dP, aX, dQ, bW int32
	var dR, dS, T, dT, dU, bX, dV, aY, dW, bY, dX, dY, bZ, b0, b1, dZ int32
	var d0, d1, d2, d3, d4, b2, d5, d6, d7, b3, d8, b4, U, A, c, t int32
	var d9, ak, ea, aZ, b5, b6, eb, ec, a0, al, ed, am, ee, ef, eg, b7 int32
	var eh, ei, V, ej, a1, ek, el, em, en, eo, an, ep, eq, er, es, ao int32
	var a2, b8, b9, et, eu, ev, ew, ex, ey, ez, ca, eA, eB, eC, a3, a4 int32
	var eD, cb, eE, eF, cc, eG, eH, eI, eJ, eK, eL, eM, ap, eN, eO, eP int32
	var cd, eQ, a5, eR, aq, a6, eS, ce, eT, eU, cf, W, eV, eW, ar, eX int32
	var eY, eZ, as, e0, e1, cg, B, at, e2, e3, e4, r, e5, X, e6, e7 int32
	var e8, au, av, e9, fa, fb, u, ch, fc, ci, a7, fd, a8, fe, ff, fg int32
	var fh, fi, aw, fj, fk, fl, fm, ax, a9, ba, cj, fn, fo, fp, fq, fr int32
	var fs, ft, ck, fu, fv, bb, fw, cl, fx, fy, cm, fz, fA, fB, fC, fD int32
	var fE, fF, ay, fG, fH, fI, cn, fJ, v, fK, bc, fL, fM, fN, co, Y int32
	var az, D, fO, fP, fQ, cp, fR, fS, fT, bd, fU, aA, H, fV, fW, fX int32
	var Z, fY, fZ, f0, aB, aC, f1, f2, f3, cq, be, bf, bg, bh, bi, f4 int32
	var aD, f5, bj, f6, f7, f8, f9, ga, aE, gb, gc, gd, ge, aF, bk, cr int32
	var cs, gf, gg, gh, gi, gj, gk, gl, ct, gm, gn, gp, bl, bm, gq, cu int32
	var gr, gs, cv, gt, gu, gv, gw, gx, gy, gz, aG, gA, gB, gC, cw, gD int32
	var cx, bn, aH, bo, bp, bq, br, gE, aa, I, J, K, L, N, O, gF int32
	var gG, aI, gH, gI, gJ, bs, bt, aJ, bu, bv, bw, bx, gK, gL, by, bz int32
	var gM, gN, gO, i, j, k, l, n, o, p, q, gP, gQ, gR, gS, gT int32
	var gU, C, gV, gW, gX int32
	E = 0
	cy = m.G1
	if cy == 2 {
		goto n
	}
	ab = l0
	ac = l1
	P = l2
	bA = E
	bB = E
	d = E
	h = E
	e = E
o:
	cL = m.G1
	if cL == 2 {
		goto p
	}
	g = E
q:
	cS = m.G1
	if cS == 0 {
		goto r
	}
	ad = bA
	f = bB
s:
	cU = m.G1
	if cU == 0 {
		goto t
	}
	ae = ab
	af = ac
	aK = P
	aL = ad
u:
	cW = m.G1
	bE = 0
	if base.B2i32(cW == bE)|base.B2i32(g == bE) != 0 {
		goto v
	}
w:
	cY = m.G1
	if cY == 0 {
		goto x
	}
	x = ae
	y = af
	s = aK
	ag = aL
y:
	cZ = m.G1
	if cZ == 0 {
		goto z
	}
	aM = ag
A:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	aj = aM
C:
	dA = m.G1
	if dA == 0 {
		goto D
	}
	aV = aj
E:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	b4 = s
G:
	U = x
	A = y
	c = b4
	t = aV
H:
	d9 = m.G1
	if d9 == 0 {
		goto I
	}
	ak = U
J:
	ea = m.G1
	if ea == 0 {
		goto K
	}
	am = ak
L:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(g == 3) != 0 {
		goto M
	}
N:
	eg = m.G1
	if eg == 0 {
		goto O
	}
	b7 = am
P:
	eh = m.G1
	if eh == 0 {
		goto Q
	}
	V = b7
R:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(g == 4) != 0 {
		goto S
	}
	a5 = A
T:
	eR = m.G1
	if eR == 0 {
		bn = V
		aH = a5
		bo = t
		bp = d
		bq = h
		br = e
		goto c
	}
	aq = V
	a6 = a5
U:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
W:
	eU = m.G1
	if eU == 0 {
		goto X
	}
	cf = aq
	W = a6
Y:
	eV = m.G1
	if eV == 0 {
		goto Z
	}
	ar = cf
aa:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(g == 6) != 0 {
		goto ab
	}
	as = ar
ac:
	e0 = m.G1
	if e0 == 0 {
		goto ad
	}
	cg = as
ae:
	B = cg
	at = W
d:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(g == 7) != 0 {
		goto af
	}
	r = h
ag:
	e5 = m.G1
	if e5 != 0 {
		goto ah
	}
	X = r + 401
ai:
	e6 = m.G1
	if e6 == 0 {
		goto aj
	}
	au = B
	av = X
ak:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(g == 8) != 0 {
		goto al
	}
am:
	fb = m.G1
	if fb == 0 {
		goto an
	}
	u = au
	ch = av
ao:
	fc = m.G1
	if fc == 0 {
		goto ap
	}
	a7 = ch
aq:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(g == 9) != 0 {
		goto ar
	}
	v = a7
as:
	fK = m.G1
	if fK == 0 {
		goto at
	}
	Y = t
	az = d
	D = e
au:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(g == 10) != 0 {
		goto av
	}
	cp = az
aw:
	fR = m.G1
	if fR == 0 {
		goto ax
	}
	aA = Y
	H = cp
ay:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(g == 11) != 0 {
		goto az
	}
	Z = aA
aA:
	fY = m.G1
	if fY == 0 {
		goto aB
	}
	aB = u
	aC = v
aC:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(g == 12) != 0 {
		goto aD
	}
aE:
	f3 = m.G1
	if f3 == 0 {
		goto aF
	}
	cq = aB
	be = aC
	bf = Z
	bg = H
	bh = r
	bi = D
aG:
	f4 = m.G1
	if f4 != 0 {
		goto aH
	}
	aD = f + 79
aI:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(g == 13) != 0 {
		goto aJ
	}
	cx = be
aK:
	bn = aD
	aH = cx
	bo = bf
	bp = bg
	bq = bh
	br = bi
c:
	gE = m.G1
	if gE == 0 {
		goto aL
	}
	aa = bn
	I = aH
	J = c
	K = bo
	L = bp
	N = bq
	O = br
b:
	gF = m.G1
	if gF == 0 {
		goto aM
	}
	aI = aa
aN:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(g == 14) != 0 {
		goto aO
	}
aP:
	gJ = m.G1
	if gJ == 0 {
		goto aQ
	}
	bs = aI
	bt = I
	aJ = J
	bu = K
	bv = L
	bw = N
	bx = O
e:
	gK = m.G1
	if gK == 0 {
		goto aR
	}
	by = bs
	bz = bt
aS:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(g == 15) != 0 {
		goto aT
	}
aU:
	gO = m.G1
	if gO == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 32
	cC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(w)))
	cE = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(w)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(w)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(w)+24))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+28))
	cK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	ab = cD
	ac = cK
	P = cE
	bA = cG
	bB = cF
	d = cH
	h = cI
	e = cJ
	goto o
a:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = q
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(C)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = p
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 32
	m.StepsLeft = b
	return 0
p:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	g = cR
	goto q
r:
	cT = m.G0
	bC = cT - 80
	m.G0 = bC
	ad = base.B2i32(P&1 == 0)
	f = bC
	goto s
t:
	if ad != 0 {
		x = ab
		y = ac
		s = P
		ag = ad
		goto y
	}
	Q = P >> 1
	bD = base.B2i32(0 <= Q)
	if 0 <= Q {
		U = ab
		A = ac
		c = Q
		t = bD
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = Q
	cV = *(*int32)(unsafe.Add(a, _consts[58]))
	ae = cV
	af = f - -64
	aK = Q
	aL = bD
	goto u
v:
	m.StepsLeft = b - 1
	Fn2345(m, ae, 16865226, af)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		i = ae
		j = af
		k = aK
		l = aL
		n = d
		o = h
		p = e
		q = 0
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if s == 0 {
		aa = x
		I = y
		J = s
		K = ag
		L = d
		N = h
		O = e
		goto b
	}
	if s&2 != 0 {
		aa = x
		I = y
		J = s
		K = ag
		L = d
		N = h
		O = e
		goto b
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	bG = base.B2i32(bF&8223 != 8202)
	if bF&8223 != 8202 {
		aa = x
		I = y
		J = s
		K = bG
		L = d
		N = h
		O = e
		goto b
	}
	aM = bG
	goto A
B:
	aN = 0
	c1 = m.G1
	if c1 == 2 {
		goto aW
	}
	ah = s
	F = aN
	bH = aN
aX:
	c9 = m.G1
	if c9 == 2 {
		goto aY
	}
	bI = aN
aZ:
	dg = m.G1
	if dg == 0 {
		goto a0
	}
	G = bH
a1:
	di = m.G1
	bK = 0
	if base.B2i32(di == bK)|base.B2i32(bI == bK) != 0 {
		goto a2
	}
	z = ah
a3:
	dl = m.G1
	if dl == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bS = 1
	dz = m.G1
	if dz == bS {
		i = x
		j = y
		k = s
		l = aM
		n = d
		o = h
		p = e
		q = bS
		goto a
	}
	aj = bR
	goto C
aW:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 12
	c5 = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(aO)))
	c7 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ah = c6
	F = c8
	bH = c7
	goto aX
a5:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = ah
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = G
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	bR = 0
	goto f
aY:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	bI = df
	goto aZ
a0:
	dh = m.G0
	bJ = dh - 16
	m.G0 = bJ
	G = bJ
	goto a1
a2:
	m.StepsLeft = b - 1
	dj = Fn4451(m, ah)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto a5
	}
	z = dj
	goto a3
a4:
	if z&1 != 0 {
		goto a6
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if bM&16384 == 0 {
		goto a7
	}
	aP = z + 12
	bN = int32(uint32(bM)>>15) & 511
a8:
	ai = aP
	aQ = bN<<2 + aP
a9:
	R = aQ
	aR = ai - aQ
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(R) <= uint32(ai) {
		goto bb
	}
	bO = 4
	bP = R - bO
	do = *(*int32)(unsafe.Add(a, uint32(bP)))
	if do == 0 {
		R = bP
		aR = aR + bO
		goto ba
	}
bb:
	if R == ai {
		goto bc
	}
	dp = *(*int32)(unsafe.Add(a, uint32(R-4)))
	bQ = base.I32_clz(dp)
	if F != 0 {
		goto bd
	}
be:
	aT = 0 - (aR + int32(uint32(bQ)>>3))
g:
	m.G0 = G + 16
	bR = aT
	goto f
a6:
	bL = z >> 31
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = z>>1 ^ bL - bL
	ai = G + 12
	aQ = G + 16
	goto a9
a7:
	dm = *(*int32)(unsafe.Add(a, uint32(z+16)))
	dn = *(*int32)(unsafe.Add(a, uint32(z+12)))
	aP = dm
	bN = dn
	goto a8
bc:
	aS = 0
	if F == aS {
		aT = aS
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	aT = aS
	goto g
bd:
	*(*int32)(unsafe.Add(a, uint32(F))) = bQ & 7
	goto be
D:
	bT = base.B2i32(4 < uint32(aj))
	if 4 < uint32(aj) {
		aa = x
		I = y
		J = s
		K = bT
		L = d
		N = h
		O = e
		goto b
	}
	aV = bT
	goto E
F:
	bU = 0
	dC = m.G1
	if dC == 2 {
		goto bf
	}
	S = s
	aW = bU
bg:
	dJ = m.G1
	if dJ == 2 {
		goto bh
	}
	aX = bU
bi:
	dQ = m.G1
	bW = 0
	if base.B2i32(dQ == bW)|base.B2i32(aX == bW) != 0 {
		goto bj
	}
	T = aW
bk:
	dT = m.G1
	if dT == 0 {
		goto bl
	}
	aY = S
bm:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(aX == 1) != 0 {
		goto bn
	}
bo:
	dY = m.G1
	if dY == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d8 = m.G1
	if d8 == 1 {
		i = x
		j = y
		k = s
		l = aV
		n = d
		o = h
		p = e
		q = 2
		goto a
	}
	b4 = b3
	goto G
bf:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 8
	dG = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(bV)))
	dI = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	S = dH
	aW = dI
	goto bg
i:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = b1
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bZ
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 8
	b3 = 0
	goto h
bh:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aX = dP
	goto bi
bj:
	m.StepsLeft = b - 1
	dR = Fn1646(m, S, 16844207)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bZ = S
		b0 = aW
		b1 = 0
		goto i
	}
	T = dR
	goto bk
bl:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(S)+1)))
	if dU&32 != 0 {
		goto bq
	}
	if 2147483648 < uint32(T) {
		goto br
	}
	bX = 0 - T
bs:
	b3 = bX
	goto h
br:
	dV = *(*int32)(unsafe.Add(a, _consts[58]))
	aY = dV
	goto bm
bq:
	bX = T
	goto bs
bn:
	m.StepsLeft = b - 1
	Fn2345(m, aY, 16844184, 0)
	a = m.M
	b = m.StepsLeft
	bY = 1
	dX = m.G1
	if dX == bY {
		bZ = aY
		b0 = T
		b1 = bY
		goto i
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	switch U {
	case 0:
	case 1:
		cf = U
		W = A
		goto Y
	default:
		aq = U
		a6 = A
		goto U
	}
	ak = base.B2i32(uint32(c) < 256)
	goto J
K:
	if ak != 0 {
		b7 = ak
		goto P
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[59]))
	if aZ != 0 {
		al = aZ
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[60]))
	if b5 < 0 {
		al = aZ
		goto j
	}
	b6 = b5 & 16777215
	eb = *(*int32)(unsafe.Add(a, _consts[15]))
	if b6 < eb {
		goto bt
	}
	a0 = 0
bu:
	*(*int32)(unsafe.Add(a, _consts[59])) = a0
	al = a0
j:
	if al != 0 {
		B = al
		at = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	ed = *(*int32)(unsafe.Add(a, _consts[58]))
	am = ed
	goto L
bt:
	ec = *(*int32)(unsafe.Add(a, uint32(b6<<4)+uint32(_consts[16])))
	a0 = ec
	goto bu
M:
	m.StepsLeft = b - 1
	Fn2345(m, am, 16865180, f)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		i = am
		j = A
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*uint8)(unsafe.Add(a, uint32(f)+79)) = uint8(c)
	ei = base.B2i32(127 < uint32(c))
	if 127 < uint32(c) {
		cq = ei
		be = A
		bf = t
		bg = d
		bh = h
		bi = e
		goto aG
	}
	V = f + 79
	goto R
S:
	a1 = 0
	ek = m.G1
	if ek == 2 {
		goto bv
	}
	ao = V
	a2 = 1
	b8 = a1
	b9 = a1
bw:
	et = m.G1
	if et == 2 {
		goto bx
	}
	ca = a1
by:
	eA = m.G1
	if eA == 0 {
		goto bz
	}
	a3 = b8
	a4 = b9
bA:
	eD = m.G1
	cb = 0
	if base.B2i32(eD == cb)|base.B2i32(ca == cb) != 0 {
		goto bB
	}
	cc = ao
bC:
	eG = m.G1
	if eG == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eQ = m.G1
	if eQ == 1 {
		i = V
		j = A
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 4
		goto a
	}
	a5 = cd
	goto T
bv:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 16
	eo = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(an)))
	eq = *(*int32)(unsafe.Add(a, uint32(an)+4))
	er = *(*int32)(unsafe.Add(a, uint32(an)+8))
	es = *(*int32)(unsafe.Add(a, uint32(an)+12))
	ao = ep
	a2 = eq
	b8 = es
	b9 = er
	goto bw
bE:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = a3
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	cd = 0
	goto k
bx:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	ca = ez
	goto by
bz:
	eB = *(*int32)(unsafe.Add(a, _consts[41]))
	eC = *(*int32)(unsafe.Add(a, _consts[10]))
	a3 = eC
	a4 = eB
	goto bA
bB:
	m.StepsLeft = b - 1
	eE = Fn5881(m, a3, ao, a2, a4)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto bE
	}
	cc = eE
	goto bC
bD:
	cd = cc
	goto k
V:
	ce = 1
	m.StepsLeft = b - 1
	Fn6954(m, aq, 0, ce)
	a = m.M
	b = m.StepsLeft
	eT = m.G1
	if eT == ce {
		i = aq
		j = a6
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	eW = *(*int32)(unsafe.Add(a, uint32(W)))
	ar = eW
	goto aa
ab:
	m.StepsLeft = b - 1
	eY = Fn1923(m, ar)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		i = ar
		j = W
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 6
		goto a
	}
	as = eY
	goto ac
ad:
	if as != 0 {
		B = as
		at = W
		goto d
	}
	e1 = *(*int32)(unsafe.Add(a, _consts[39]))
	cg = e1
	goto ae
af:
	m.StepsLeft = b - 1
	e3 = Fn1963(m, c, B)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		i = B
		j = at
		k = c
		l = t
		n = d
		o = h
		p = e
		q = 7
		goto a
	}
	r = e3
	goto ag
ah:
	X = at
	goto ai
aj:
	switch X {
	case 0:
		bs = B
		bt = X
		aJ = c
		bu = t
		bv = d
		bw = r
		bx = e
		goto e
	case 1:
	default:
		u = B
		ch = X
		goto ao
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(B+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = e7
	e8 = *(*int32)(unsafe.Add(a, _consts[58]))
	au = e8
	av = f + 32
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2345(m, au, 16806833, av)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		i = au
		j = av
		k = c
		l = t
		n = d
		o = r
		p = e
		q = 8
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	ci = base.B2i32(r == 0)
	if r == 0 {
		bs = u
		bt = ci
		aJ = c
		bu = t
		bv = d
		bw = r
		bx = e
		goto e
	}
	a7 = ci
	goto aq
ar:
	a8 = 0
	fe = m.G1
	if fe == 2 {
		goto bF
	}
	ax = a8
	a9 = r
	ba = u
	cj = a8
bG:
	fn = m.G1
	if fn == 2 {
		goto bH
	}
	ck = a8
bI:
	fu = m.G1
	if fu == 0 {
		goto bJ
	}
	bb = cj
bK:
	fw = m.G1
	cl = 0
	if base.B2i32(fw == cl)|base.B2i32(ck == cl) != 0 {
		goto bL
	}
	cm = ax
bM:
	fz = m.G1
	if fz == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fJ = m.G1
	if fJ == 1 {
		i = u
		j = a7
		k = c
		l = t
		n = d
		o = r
		p = e
		q = 9
		goto a
	}
	v = cn
	goto as
bF:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 16
	fi = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(aw)))
	fk = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	fl = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fm = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	ax = fj
	a9 = fk
	ba = fl
	cj = fm
	goto bG
bO:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = a9
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ba
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bb
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 16
	cn = 0
	goto l
bH:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	ck = ft
	goto bI
bJ:
	fv = *(*int32)(unsafe.Add(a, _consts[10]))
	bb = fv
	goto bK
bL:
	m.StepsLeft = b - 1
	fx = Fn5881(m, bb, ax, a9, ba)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto bO
	}
	cm = fx
	goto bM
bN:
	cn = cm
	goto l
at:
	bc = v + 16
	fL = *(*int32)(unsafe.Add(a, uint32(u+28)))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if fM&32 != 0 {
		goto bP
	}
	co = bc
bQ:
	Y = bc
	az = co
	D = fL
	goto au
bP:
	fN = *(*int32)(unsafe.Add(a, uint32(bc)))
	co = fN
	goto bQ
av:
	m.StepsLeft = b - 1
	fP = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, c, az, u)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		i = u
		j = v
		k = c
		l = Y
		n = az
		o = r
		p = D
		q = 10
		goto a
	}
	cp = fP
	goto aw
ax:
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if fS&32 != 0 {
		goto bR
	}
	bd = Y
bS:
	fU = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aA = bd
	H = fU + bd
	goto ay
bR:
	fT = *(*int32)(unsafe.Add(a, uint32(Y)))
	bd = fT
	goto bS
az:
	m.StepsLeft = b - 1
	fW = Fn1960(m, aA, H, u)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		i = u
		j = v
		k = c
		l = aA
		n = H
		o = r
		p = D
		q = 11
		goto a
	}
	Z = fW
	goto aA
aB:
	if Z == r {
		bn = u
		aH = v
		bo = Z
		bp = H
		bq = r
		br = D
		goto c
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(u+4)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = fZ
	f0 = *(*int32)(unsafe.Add(a, _consts[58]))
	aB = f0
	aC = f + 16
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn2345(m, aB, 16806833, aC)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		i = aB
		j = aC
		k = c
		l = Z
		n = H
		o = r
		p = D
		q = 12
		goto a
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	aD = cq
	goto aI
aJ:
	bj = 0
	f6 = m.G1
	if f6 == 2 {
		goto bT
	}
	aF = aD
	bk = 1
	cr = bj
	cs = bj
bU:
	gf = m.G1
	if gf == 2 {
		goto bV
	}
	ct = bj
bW:
	gm = m.G1
	if gm == 0 {
		goto bX
	}
	bl = cr
	bm = cs
bY:
	gq = m.G1
	cu = 0
	if base.B2i32(gq == cu)|base.B2i32(ct == cu) != 0 {
		goto bZ
	}
	cv = aF
b0:
	gt = m.G1
	if gt == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gD = m.G1
	if gD == 1 {
		i = aD
		j = be
		k = c
		l = bf
		n = bg
		o = bh
		p = bi
		q = 13
		goto a
	}
	cx = cw
	goto aK
bT:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 16
	ga = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = *(*int32)(unsafe.Add(a, uint32(aE)))
	gc = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	aF = gb
	bk = gc
	cr = ge
	cs = gd
	goto bU
b2:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = 0
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bl
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 16
	cw = 0
	goto m
bV:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	ct = gl
	goto bW
bX:
	gn = *(*int32)(unsafe.Add(a, _consts[39]))
	gp = *(*int32)(unsafe.Add(a, _consts[10]))
	bl = gp
	bm = gn
	goto bY
bZ:
	m.StepsLeft = b - 1
	gr = Fn5881(m, bl, aF, bk, bm)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		goto b2
	}
	cv = gr
	goto b0
b1:
	cw = cv
	goto m
aL:
	m.G0 = f + 80
	m.StepsLeft = b
	return aH
aM:
	gG = *(*int32)(unsafe.Add(a, _consts[58]))
	aI = gG
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2345(m, aI, 16865201, 0)
	a = m.M
	b = m.StepsLeft
	gI = m.G1
	if gI == 1 {
		i = aI
		j = I
		k = J
		l = K
		n = L
		o = N
		p = O
		q = 14
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = aJ
	gL = *(*int32)(unsafe.Add(a, _consts[58]))
	by = gL
	bz = f + 48
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn2345(m, by, 16865180, bz)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		i = by
		j = bz
		k = aJ
		l = bu
		n = bv
		o = bw
		p = bx
		q = 15
		goto a
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, a3, a4, a5, a6, a7, k, a8, a9, ba, bb, bc, bd, be, h, E int32
	var f, l, X, n, o, bf, bg, bh, bi, bj, bk, bl, j, bm, bn, F int32
	var bo, ak, bp, bq, g, br, al, am, an, ao, ap, aq, bs, bt, b, bu int32
	var bv, p, bw, ar, as, bx, at, au, by, av, bz, G, H, Y, I, bA int32
	var bB, aw, bC, d, bD, Z, ax, ay, az, aA, aB, aC, aD, bE, aE, bF int32
	var bG, J, aF, aG, aa, bH, aH, bI, K, L, bJ, bK, bL, N, bM, aI int32
	var A, aJ, aK, ab, aL, bN, aM, bO, bP, O, y, B, bQ, bR, bS, e int32
	var bT, aN, aO, aP, aQ, ac, aR, bU, bV, aS, ad, ae, bW, bX, bY, P int32
	var bZ, aT, b0, C, Q, aU, R, aV, b1, af, ag, b2, S, T, b3, b4 int32
	var b5, U, b6, aW, V, z, ah, ai, aj, b7, b8, W, b9, ca, cb, i int32
	var cc, aX, aY, cd, ce, q, r, s, t, u, v, w, cf, cg, ch, ci int32
	var cj, ck, x, cl, cm, cn int32
	var aZ, co, cp, a0, cq, cr, cs, ct, a1, cu, cv, cw, cx, a2, cy, cz int64
	D = 0
	a3 = m.G1
	if a3 == 2 {
		goto c
	}
	h = l0
	E = l1
	f = l2
	l = l3
	X = D
	n = D
	o = D
d:
	bf = m.G1
	if bf == 2 {
		goto e
	}
	j = D
f:
	bm = m.G1
	if bm == 0 {
		goto g
	}
	F = E
h:
	bo = m.G1
	ak = 0
	if base.B2i32(bo == ak)|base.B2i32(j == ak) != 0 {
		goto i
	}
	g = F
j:
	br = m.G1
	if br == 0 {
		goto k
	}
	b = g
l:
	bu = m.G1
	if bu == 0 {
		goto m
	}
	p = X
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	G = l
	H = p
	Y = n
	I = o
p:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	d = G
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
	J = d
	aF = H
	aG = Y
	aa = I
t:
	bH = m.G1
	if bH == 0 {
		goto u
	}
	K = aF
	L = aG
v:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	N = f
x:
	bM = m.G1
	if bM == 0 {
		goto y
	}
	A = N
	aJ = J
	aK = K
	ab = L
	aL = aa
z:
	bN = m.G1
	if bN == 0 {
		goto A
	}
	O = aJ
	y = aK
	B = aL
B:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
	e = O
D:
	bT = m.G1
	if bT == 0 {
		goto E
	}
	ad = y
	ae = ab
F:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
	P = A
H:
	bZ = m.G1
	if bZ == 0 {
		goto I
	}
	C = P
	Q = e
	aU = ad
	R = ae
	aV = B
J:
	b1 = m.G1
	if b1 == 0 {
		goto K
	}
	S = aU
	T = aV
L:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(j == 5) != 0 {
		goto M
	}
	U = C
N:
	b6 = m.G1
	if b6 == 0 {
		goto O
	}
	V = U
	z = Q
	ah = S
	ai = R
	aj = T
b:
	b7 = m.G1
	if b7 == 0 {
		goto P
	}
	W = ah
Q:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
	i = W
S:
	cc = m.G1
	if cc == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 28
	a7 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+24))
	be = *(*int32)(unsafe.Add(a, uint32(k)+4))
	h = a8
	E = be
	f = a9
	l = ba
	X = bb
	n = bc
	o = bd
	goto d
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = w
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = v
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 28
	m.StepsLeft = c
	return 0
e:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	j = bl
	goto f
g:
	if E != 0 {
		b = E
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(h+204)))
	F = bn
	goto h
i:
	m.StepsLeft = c - 1
	bp = Fn4221(m, F, 43, 36)
	a = m.M
	c = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		q = F
		r = f
		s = l
		t = X
		u = n
		v = o
		w = 0
		goto a
	}
	g = bp
	goto j
k:
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(g+4))) = aZ
	*(*int64)(unsafe.Add(a, uint32(g+12))) = aZ
	*(*int32)(unsafe.Add(a, uint32(g+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(g))) = 11008
	al = 12
	co = *(*int64)(unsafe.Add(a, uint32(f+al)))
	*(*int64)(unsafe.Add(a, uint32(g+al))) = co
	am = 4
	an = f + am
	cp = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(g+am))) = cp
	ao = h + 208
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap + aq
	*(*int32)(unsafe.Add(a, uint32(g+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+24))) = f
	*(*int32)(unsafe.Add(a, uint32(g+20))) = ap
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	bt = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bs&32767 | bt<<15
	*(*int32)(unsafe.Add(a, uint32(g+28))) = aq
	m.StepsLeft = c
	return g
m:
	bv = *(*int32)(unsafe.Add(a, uint32(b)))
	p = int32(uint32(bv)>>8)&127 - 43
	goto n
o:
	switch p {
	case 0:
	default:
		V = f
		z = l
		ah = p
		ai = n
		aj = o
		goto b
	case 33:
		C = f
		Q = l
		aU = p
		R = n
		aV = o
		goto J
	case 34:
		A = f
		aJ = l
		aK = p
		ab = n
		aL = o
		goto z
	case 36:
		J = l
		aF = p
		aG = n
		aa = o
		goto t
	}
	ar = b + 32
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if as != 0 {
		goto U
	}
	at = b
V:
	au = b + 28
	by = *(*int32)(unsafe.Add(a, uint32(au)))
	av = by + 1
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	bz = *(*int32)(unsafe.Add(a, uint32(h+204)))
	G = bz
	H = at
	Y = av
	I = ar
	goto p
U:
	bx = *(*int32)(unsafe.Add(a, uint32(as+28)))
	at = bx
	goto V
q:
	m.StepsLeft = c - 1
	bB = Fn4221(m, G, 43, 36)
	a = m.M
	c = m.StepsLeft
	aw = 1
	bC = m.G1
	if bC == aw {
		q = b
		r = f
		s = G
		t = H
		u = Y
		v = I
		w = aw
		goto a
	}
	d = bB
	goto r
s:
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(d+4))) = a0
	*(*int64)(unsafe.Add(a, uint32(d+12))) = a0
	*(*int32)(unsafe.Add(a, uint32(d+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 11008
	Z = 12
	ax = f + Z
	cq = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(d+Z))) = cq
	ay = 4
	az = f + ay
	cr = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(d+ay))) = cr
	aA = h + 208
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB + aC
	aD = 32
	*(*int32)(unsafe.Add(a, uint32(d+aD))) = 0
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	aE = 28
	*(*int32)(unsafe.Add(a, uint32(d+aE))) = aC
	*(*int32)(unsafe.Add(a, uint32(H+aD))) = d
	*(*int32)(unsafe.Add(a, uint32(d+24))) = f
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aB
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bF&32767 | bE<<15
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(bG+aE))) = d
	cs = *(*int64)(unsafe.Add(a, uint32(ax)))
	*(*int64)(unsafe.Add(a, uint32(b+Z))) = cs
	m.StepsLeft = c
	return b
u:
	aH = b + 24
	bI = *(*int32)(unsafe.Add(a, uint32(aH)))
	K = aH
	L = bI
	goto v
w:
	m.StepsLeft = c - 1
	bK = Fn4629(m, h, L, f, J)
	a = m.M
	c = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		q = b
		r = f
		s = J
		t = K
		u = L
		v = aa
		w = 2
		goto a
	}
	N = bK
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(K))) = N
	aI = 12
	ct = *(*int64)(unsafe.Add(a, uint32(N+aI)))
	*(*int64)(unsafe.Add(a, uint32(b+aI))) = ct
	m.StepsLeft = c
	return b
A:
	aM = b + 28
	bO = *(*int32)(unsafe.Add(a, uint32(aM)))
	bP = *(*int32)(unsafe.Add(a, uint32(h+204)))
	O = bP
	y = bO
	B = aM
	goto B
C:
	m.StepsLeft = c - 1
	bR = Fn4221(m, O, 43, 36)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		q = b
		r = A
		s = O
		t = y
		u = ab
		v = B
		w = 3
		goto a
	}
	e = bR
	goto D
E:
	a1 = 0
	*(*int64)(unsafe.Add(a, uint32(e+4))) = a1
	*(*int64)(unsafe.Add(a, uint32(e+12))) = a1
	*(*int32)(unsafe.Add(a, uint32(e+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(e))) = 11008
	aN = 12
	cu = *(*int64)(unsafe.Add(a, uint32(y+aN)))
	*(*int64)(unsafe.Add(a, uint32(e+aN))) = cu
	aO = 4
	aP = y + aO
	cv = *(*int64)(unsafe.Add(a, uint32(aP)))
	*(*int64)(unsafe.Add(a, uint32(e+aO))) = cv
	aQ = h + 208
	ac = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ac + aR
	*(*int32)(unsafe.Add(a, uint32(e+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+24))) = y
	*(*int32)(unsafe.Add(a, uint32(e+20))) = ac
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	bV = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bU&32767 | bV<<15
	aS = e + 28
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR
	ad = aS
	ae = ac
	goto F
G:
	m.StepsLeft = c - 1
	bX = Fn4616(m, h, e, A)
	a = m.M
	c = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		q = b
		r = A
		s = e
		t = ad
		u = ae
		v = B
		w = 4
		goto a
	}
	P = bX
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(B))) = P
	aT = 12
	cw = *(*int64)(unsafe.Add(a, uint32(P+aT)))
	*(*int64)(unsafe.Add(a, uint32(b+aT))) = cw
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0&-32513 | 19456
	m.StepsLeft = c
	return b
K:
	af = b + 28
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	b2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if b2&32512 != 11008 {
		V = C
		z = Q
		ah = af
		ai = R
		aj = ag
		goto b
	}
	S = af
	T = ag
	goto L
M:
	m.StepsLeft = c - 1
	b4 = Fn4616(m, h, T, C)
	a = m.M
	c = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		q = b
		r = C
		s = Q
		t = S
		u = R
		v = T
		w = 5
		goto a
	}
	U = b4
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(S))) = U
	aW = 12
	cx = *(*int64)(unsafe.Add(a, uint32(U+aW)))
	*(*int64)(unsafe.Add(a, uint32(b+aW))) = cx
	m.StepsLeft = c
	return b
P:
	b8 = *(*int32)(unsafe.Add(a, uint32(h+204)))
	W = b8
	goto Q
R:
	m.StepsLeft = c - 1
	ca = Fn4221(m, W, 77, 32)
	a = m.M
	c = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		q = b
		r = V
		s = z
		t = W
		u = ai
		v = aj
		w = 6
		goto a
	}
	i = ca
	goto S
T:
	a2 = 0
	*(*int64)(unsafe.Add(a, uint32(i+4))) = a2
	*(*int64)(unsafe.Add(a, uint32(i+12))) = a2
	*(*int32)(unsafe.Add(a, uint32(i+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(i))) = 19712
	cy = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(i+12))) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(i+4))) = cz
	*(*int32)(unsafe.Add(a, uint32(i+28))) = V
	*(*int32)(unsafe.Add(a, uint32(i+24))) = b
	aX = h + 208
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(i+20))) = aY
	*(*int32)(unsafe.Add(a, uint32(aX))) = aY + 1
	cd = *(*int32)(unsafe.Add(a, uint32(i)))
	ce = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(i))) = cd&32767 | ce<<15
	m.StepsLeft = c
	return i
}
func Fn4768(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, k, l, n, o, p, q, r, e, s, t, u, v, w, x, y int32
	var f, z, A, c, B, g, h, C, D, i, E, F, G, H, I, J int32
	var j, K, L, N, O, P int32
	d = 0
	k = m.G1
	if k == 2 {
		goto a
	}
	e = d
b:
	s = m.G1
	if s == 2 {
		goto c
	}
	f = d
d:
	z = m.G1
	if z == 0 {
		goto e
	}
	c = e
f:
	B = m.G1
	g = 0
	if base.B2i32(B == g)|base.B2i32(f == g) != 0 {
		goto g
	}
	i = c
h:
	E = m.G1
	if E == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = m.G2
	n = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o - 4
	p = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	e = r
	goto b
j:
	F = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	H = m.G2
	I = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	j = 4
	*(*int32)(unsafe.Add(a, uint32(H))) = J + j
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + j
	m.StepsLeft = b
	return 0
c:
	t = m.G2
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t))) = v - 4
	w = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = y
	goto d
e:
	A = *(*int32)(unsafe.Add(a, _consts[61]))
	c = A
	goto f
g:
	h = 0
	m.StepsLeft = b - 1
	C = Fn4769(m, c, h)
	a = m.M
	b = m.StepsLeft
	D = m.G1
	if D == 1 {
		goto j
	}
	i = C
	goto h
i:
	m.StepsLeft = b
	return i
}
func Fn5030(m *base.Module, l0 int32, l1 int32) int32 {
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
	cS = Fn5014(m, c, 3028, aY, aY)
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
	cZ = Fn5818(m, O, c, 0)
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
	c3 = Fn5821(m, O, c, 0)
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
	dc = Fn5030(m, ak, q)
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
	dh = Fn5030(m, al, q)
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
	if a2 == 18014008 {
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
	do = Fn5032(m, c)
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
	dx = Fn5030(m, aq, q)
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
	dC = Fn5032(m, c)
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
	dY = Fn1621(m, aB)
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
	ef = Fn4254(m, R)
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
	eA = *(*int32)(unsafe.Add(a, _consts[40]))
	aF = eA
	aG = b2 ^ Z - b2
	goto bo
bp:
	bb = 1
	m.StepsLeft = b - 1
	eC = Fn1604(m, aF, bb, bb)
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
	fa = Fn6245(m, L, aI, cc)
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
	Fn6246(m, L, bh)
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
	fv = Fn5030(m, aL, q)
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
	fA = Fn3085(m, c, 3036, q)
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
	fG = Fn5030(m, aR, q)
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
	ac = 3037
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
	f6 = Fn1751(m, cs)
	a = m.M
	b = m.StepsLeft
	if f6 == 0 {
		goto l
	}
d:
	goto bT
b0:
	f4 = *(*int32)(unsafe.Add(a, _consts[35]))
	if f4 != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	f5 = Fn4992(m)
	a = m.M
	b = m.StepsLeft
	if f5 != 0 {
		goto d
	}
	goto l
bU:
	co = 1
	m.StepsLeft = b - 1
	Fn6846(m, C, ac, aT, co)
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
	Fn6846(m, C, 3984, bn, bo)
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
func Fn5092(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, cN, cO, cP, cQ, cR, o, cS, cT, cU, cV, cW, cX, ai, G, bj int32
	var bk, bl, bm, cY, cZ, c0, c1, c2, c3, c4, d, c5, c6, bn, bo, c7 int32
	var aj, bp, H, bq, br, ak, al, I, J, c, j, l, c8, bs, bt, c9 int32
	var t, K, da, bu, am, db, bv, L, dc, dd, de, df, dg, an, dh, di int32
	var dj, ao, ap, bw, dk, dl, dm, dn, do, dp, dq, aq, dr, ds, bx, N int32
	var dt, by, p, du, dv, dw, dx, dy, u, dz, dA, dB, dC, dD, ar, bz int32
	var as, bA, at, dE, dF, dG, dH, dI, dJ, dK, bB, dL, dM, au, bC, bD int32
	var av, v, bE, dN, aw, ax, ay, dO, az, bF, O, bG, dP, bH, aA, bI int32
	var dQ, bJ, bK, w, aB, aC, aD, dR, bL, dS, dT, dU, dV, bM, bN, dW int32
	var dX, dY, bO, dZ, d0, d1, d2, d3, d4, d5, d6, x, d7, d8, d9, ea int32
	var eb, P, ec, ed, aE, aF, ee, ef, aG, eg, eh, bP, ei, ej, bQ, bR int32
	var bS, ek, el, em, en, eo, ep, aH, eq, er, es, et, eu, bT, bU, aI int32
	var ev, bV, bW, bX, bY, aJ, ew, bZ, b0, aK, y, b1, ex, aL, aM, aN int32
	var e, z, k, ey, aO, ez, eA, eB, eC, eD, eE, eF, b2, eG, eH, eI int32
	var eJ, eK, eL, eM, aP, eN, b3, Q, b4, eO, aQ, b5, aR, eP, b6, q int32
	var b7, eQ, aS, b8, eR, eS, A, b9, ca, cb, eT, cc, aT, eU, cd, ce int32
	var eV, eW, aU, eX, cf, eY, eZ, cg, ch, e0, e1, e2, e3, e4, ci, e5 int32
	var e6, e7, e8, e9, cj, fa, fb, ck, cl, cm, fc, aV, R, fd, fe, ff int32
	var S, fg, fh, fi, fj, fk, cn, co, B, C, cp, cq, fl, aW, fm, fn int32
	var fo, fp, fq, T, fr, fs, ft, fu, aX, aY, U, cr, fv, fw, fx, fy int32
	var fz, fA, fB, cs, fC, fD, D, aZ, a0, fE, ct, a1, fF, fG, cu, fH int32
	var fI, fJ, fK, fL, fM, fN, V, fO, fP, fQ, cv, fR, cw, fS, W, fT int32
	var fU, cx, cy, cz, fV, a2, fW, a3, cA, cB, cC, fX, cD, a4, a5, fY int32
	var fZ, X, f0, f1, f2, cE, a6, a7, f3, f4, Y, f5, f6, f7, cF, a8 int32
	var a9, f8, f9, Z, ga, gb, gc, ba, aa, bb, gd, bc, ge, gf, gg, gh int32
	var gi, ab, gj, gk, gl, gm, bd, be, cG, bf, gn, gp, gq, gr, gs, gt int32
	var gu, E, gv, gw, ac, gx, cH, gy, gz, n, gA, gB, F, gC, cI, gD int32
	var gE, cJ, gF, bg, gG, ad, gH, gI, gJ, gK, gL, gM, ae, af, ag, gN int32
	var gO, gP, gQ, gR, gS, ah, gT, gU, gV, cK, gW, bh, gX, gY, gZ, g0 int32
	var g1, g2, g3, g4, bi, g5, g6, g7, g8, g9, ha, hb, hc, cL, hd, he int32
	var hf, hg, hh, hi, hj, cM, hk, hl, hm, hn, ho, hp, hq, f, g, h int32
	var i, hr, hs, ht, hu, hv, hw, r, hx, hy, hz int32
	_, _, _ = dS, eh, gI
	s = 0
	cN = m.G1
	if cN == 2 {
		goto p
	}
	ai = l0
	G = l1
	bj = s
	bk = s
	bl = s
	bm = s
q:
	cY = m.G1
	if cY == 2 {
		goto r
	}
	d = s
s:
	c5 = m.G1
	if c5 == 0 {
		goto t
	}
	I = ai
	J = bj
	c = bk
	j = bl
	l = bm
u:
	c8 = m.G1
	if c8 == 0 {
		goto v
	}
	t = I
	K = J
w:
	da = m.G1
	if K != 0 {
		goto x
	}
	bu = 1
y:
	if bu != 0 {
		goto z
	}
	bY = t
	aJ = K
A:
	ew = m.G1
	if ew == 0 {
		goto B
	}
	e = bY
	z = aJ
	k = l
C:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(d == 1) != 0 {
		goto D
	}
E:
	fb = m.G1
	if fb == 0 {
		goto F
	}
	R = e
G:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
I:
	ff = m.G1
	if ff != 0 {
		goto J
	}
	S = c + 328
K:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
M:
	fi = m.G1
	fj = m.G1
	if fj != 0 {
		goto N
	}
	fk = *(*int32)(unsafe.Add(a, uint32(c+120)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = fk
	cn = c + 288
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	B = cn
	C = co
	cp = base.B2i32(co == 0)
O:
	if cp != 0 {
		goto P
	}
	cq = 1
Q:
	if cq != 0 {
		goto R
	}
	cy = B
	cz = C
S:
	fV = m.G1
	if fV == 0 {
		goto T
	}
	cD = cy
	a4 = cz
	a5 = k
U:
	fY = m.G1
	if fY == 0 {
		goto V
	}
	X = cD
W:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(d == 5) != 0 {
		goto X
	}
Y:
	f2 = m.G1
	if f2 == 0 {
		goto Z
	}
	cE = X
	a6 = a4
	a7 = a5
aa:
	f3 = m.G1
	if f3 == 0 {
		goto ab
	}
	Y = cE
ac:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(d == 6) != 0 {
		goto ad
	}
ae:
	f7 = m.G1
	if f7 == 0 {
		goto af
	}
	cF = Y
	a8 = a6
	a9 = a7
ag:
	f8 = m.G1
	if f8 == 0 {
		goto ah
	}
	Z = cF
ai:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(d == 7) != 0 {
		goto aj
	}
ak:
	gc = m.G1
	if gc == 0 {
		goto al
	}
	ba = Z
	aa = a8
	bb = a9
am:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(d == 8) != 0 {
		goto an
	}
	bh = ba
ao:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(d == 9) != 0 {
		goto ap
	}
aq:
	hq = m.G1
	if hq == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 24
	cR = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(o)))
	cT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(o)+20))
	cX = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ai = cS
	G = cX
	bj = cT
	bk = cU
	bl = cV
	bm = cW
	goto q
a:
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = i
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv + 4
	hw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = h
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 24
	m.StepsLeft = b
	return 0
r:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	d = c4
	goto s
t:
	c6 = m.G0
	bn = c6 - 16
	m.G0 = bn
	bo = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	if bo != 0 {
		goto as
	}
	aj = 0
at:
	bp = *(*int32)(unsafe.Add(a, uint32(G+20)))
	H = bp + 116
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if bq == 0 {
		goto au
	}
	al = bq
av:
	I = base.B2i32(aj != al)
	J = al
	c = bp
	j = bn
	l = H
	goto u
as:
	c7 = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	aj = c7
	goto at
au:
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if br != 0 {
		goto aw
	}
	ak = aj
ax:
	*(*int32)(unsafe.Add(a, uint32(H))) = ak
	al = ak
	goto av
aw:
	ak = br
	goto ax
v:
	if I != 0 {
		cD = I
		a4 = J
		a5 = l
		goto U
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c+125))))
	if bs != 0 {
		cE = bs
		a6 = J
		a7 = l
		goto aa
	}
	bt = c + 264
	c9 = *(*int32)(unsafe.Add(a, uint32(bt)))
	t = bt
	K = base.B2i32(c9 == 3)
	goto w
x:
	bu = da
	goto y
z:
	am = K
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = m.G1
	bv = 0
	if base.B2i32(db == bv)|base.B2i32(d == bv) != 0 {
		goto az
	}
aA:
	eu = m.G1
	if eu == 0 {
		goto aB
	}
	aI = am
aC:
	ev = m.G1
	if ev == 0 {
		goto aD
	}
	bX = t
aE:
	bY = bX
	aJ = aI
	goto A
az:
	L = 0
	dc = m.G1
	if dc == 2 {
		goto aF
	}
	ao = L
	ap = L
	bw = L
aG:
	dk = m.G1
	if dk == 2 {
		goto aH
	}
	aq = L
aI:
	dr = m.G1
	if dr == 0 {
		goto aJ
	}
	N = bw
aK:
	dt = m.G1
	by = 0
	if base.B2i32(dt == by)|base.B2i32(aq == by) != 0 {
		goto aL
	}
aM:
	eb = m.G1
	if eb == 0 {
		goto aN
	}
	aE = ao
	aF = ap
aO:
	ee = m.G1
	if ee == 0 {
		goto aP
	}
	aG = aF
aQ:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(aq == 1) != 0 {
		goto aR
	}
d:
	ej = m.G1
	if ej == 0 {
		goto aS
	}
e:
	et = m.G1
	if et == 1 {
		f = t
		g = am
		h = l
		i = 0
		goto a
	}
	goto aA
aF:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(an)))
	di = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(an)+8))
	ao = dj
	ap = dh
	bw = di
	goto aG
f:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = bS
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bR
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bQ
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 12
	goto e
aH:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aq = dq
	goto aI
aJ:
	ds = m.G0
	bx = ds - 16
	m.G0 = bx
	N = bx
	goto aK
aL:
	p = 0
	du = m.G1
	if du == 2 {
		goto aT
	}
	ar = p
	bz = p
	as = p
	bA = p
	at = p
aU:
	dE = m.G1
	if dE == 2 {
		goto aV
	}
	bB = p
aW:
	dL = m.G1
	if dL == 0 {
		goto aX
	}
	az = bz
	bF = as
	O = bA
	bG = at
aY:
	dP = m.G1
	if dP == 0 {
		goto aZ
	}
	w = ar
	aB = az
	aC = bF
	aD = bG
a0:
	dR = m.G1
	bL = 0
	if base.B2i32(dR == bL)|base.B2i32(bB == bL) != 0 {
		goto a1
	}
a2:
	dU = m.G1
	if dU == 0 {
		goto a3
	}
b:
	d0 = m.G1
	if d0 == 0 {
		goto a4
	}
g:
	ea = m.G1
	if ea == 1 {
		bQ = ao
		bR = ap
		bS = 0
		goto f
	}
	goto aM
aT:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 20
	dy = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(u)))
	dA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ar = dz
	bz = dA
	as = dD
	bA = dB
	at = dC
	goto aU
a5:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aC
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 20
	goto g
aV:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bB = dK
	goto aW
aX:
	dM = m.G0
	au = dM - 16
	m.G0 = au
	bC = *(*int32)(unsafe.Add(a, _consts[35]))
	if bC != 0 {
		aw = bC
		ax = as
		ay = at
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bD
	av = 0
	v = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	bE = base.B2i32(v == av)
	if v == av {
		aw = av
		ax = v
		ay = bE
		goto h
	}
	dN = *(*int32)(unsafe.Add(a, uint32(v+12)))
	aw = dN
	ax = v
	ay = bE
h:
	m.StepsLeft = b - 1
	dO = Fn4993(m, aw)
	a = m.M
	b = m.StepsLeft
	az = base.B2i32(dO == 1)
	bF = ax
	O = au
	bG = ay
	goto aY
aZ:
	if az != 0 {
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bH
	aA = *(*int32)(unsafe.Add(a, uint32(bH+28)))
	bI = aA + 164
	dQ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if uint32(dQ) < uint32(ar) {
		goto b
	}
	bJ = aA + 24
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[62]))) = 0
	w = bJ
	aB = aA
	aC = bI
	aD = bK + 112
	goto a0
a1:
	m.StepsLeft = b - 1
	dS = Fn8013(m, aD)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto a5
	}
	goto a2
a3:
	dV = *(*int32)(unsafe.Add(a, uint32(w)))
	m.StepsLeft = b - 1
	Fn6444(m, dV+104)
	a = m.M
	b = m.StepsLeft
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(aC))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	dW = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(bN+228))) = dW
	dX = *(*int32)(unsafe.Add(a, uint32(bN+244)))
	if dX == bM {
		goto b
	}
	dY = *(*int32)(unsafe.Add(a, uint32(w)))
	bO = dY + 16
	dZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = dZ | 4
	goto b
a4:
	m.G0 = O + 16
	goto g
aN:
	P = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = P
	ec = *(*int32)(unsafe.Add(a, uint32(P+20)))
	ed = *(*int32)(unsafe.Add(a, uint32(P+16)))
	aE = base.B2i32((ec^-1)&ed == 0)
	aF = P
	goto aO
aP:
	if aE != 0 {
		goto d
	}
	ef = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	aG = ef
	goto aQ
aR:
	m.StepsLeft = b - 1
	eh = Fn6366(m, aG, 0)
	a = m.M
	b = m.StepsLeft
	bP = 1
	ei = m.G1
	if ei == bP {
		bQ = aE
		bR = aG
		bS = bP
		goto f
	}
	goto d
aS:
	m.G0 = N + 16
	goto e
aB:
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	bU = base.B2i32(bT != 3)
	if bT != 3 {
		am = bU
		goto ay
	}
	aI = bU
	goto aC
aD:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c+125))))
	bW = base.B2i32(bV == 1)
	if bV == 1 {
		cF = bW
		a8 = aI
		a9 = l
		goto ag
	}
	bX = bW
	goto aE
B:
	bZ = *(*int32)(unsafe.Add(a, _consts[35]))
	if bZ != 0 {
		aL = bZ
		aM = aJ
		aN = l
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b0
	aK = 0
	y = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	b1 = base.B2i32(y == aK)
	if y == aK {
		aL = aK
		aM = y
		aN = b1
		goto i
	}
	ex = *(*int32)(unsafe.Add(a, uint32(y+12)))
	aL = ex
	aM = y
	aN = b1
i:
	e = aL
	z = aM
	k = aN
	goto C
D:
	aO = 0
	ez = m.G1
	if ez == 2 {
		goto a6
	}
	b2 = aO
a7:
	eG = m.G1
	if eG == 2 {
		goto a8
	}
	aP = aO
a9:
	eN = m.G1
	if eN == 0 {
		goto ba
	}
	Q = b2
	b4 = aO
bb:
	eO = m.G1
	if eO == 0 {
		goto bc
	}
	aT = Q
bd:
	eU = m.G1
	cd = 0
	if base.B2i32(eU == cd)|base.B2i32(aP == cd) != 0 {
		goto be
	}
bf:
	eW = m.G1
	if eW == 0 {
		goto bg
	}
	aU = aT
bh:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(aP == 1) != 0 {
		goto bi
	}
bj:
	eZ = m.G1
	if eZ == 0 {
		goto bk
	}
j:
	cj = 1
	fa = m.G1
	if fa == cj {
		f = e
		g = z
		h = k
		i = cj
		goto a
	}
	goto E
a6:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	b2 = eF
	goto a7
k:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = ch
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	ci = 4
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + ci
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = cg
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + ci
	goto j
a8:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	aP = eM
	goto a9
ba:
	b3 = *(*int32)(unsafe.Add(a, uint32(c+132)))
	Q = b3
	b4 = base.B2i32(b3 == 0)
	goto bb
bc:
	if b4 == 0 {
		goto bl
	}
bm:
	goto j
bn:
	aT = q
	goto bd
bl:
	aQ = *(*int32)(unsafe.Add(a, uint32(e+136)))
	b5 = *(*int32)(unsafe.Add(a, uint32(e+132)))
	aR = b5 + Q
	if uint32(aR) <= uint32(aQ) {
		goto bo
	}
	if aQ != 0 {
		goto bp
	}
	b6 = 64
bq:
	q = b6
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) < uint32(aR) {
		q = q << 1
		goto br
	}
	b7 = e + 128
	eQ = *(*int32)(unsafe.Add(a, uint32(b7)))
	m.StepsLeft = b - 1
	aS = Fn8212(m, eQ, q<<2)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(e+136))) = q
	*(*int32)(unsafe.Add(a, uint32(b7))) = aS
	b8 = 132
	eR = *(*int32)(unsafe.Add(a, uint32(c+b8)))
	eS = *(*int32)(unsafe.Add(a, uint32(e+b8)))
	A = eR
	b9 = aS
	ca = eS
bs:
	if 1073741824 <= uint32(A) {
		aU = A
		goto bh
	}
	if A == 0 {
		goto l
	}
	cb = A << 2
	if cb == 0 {
		goto l
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c+128)))
	base.MemoryCopy(m, ca<<2+b9, eT, cb)
l:
	cc = 132
	*(*int32)(unsafe.Add(a, uint32(e+cc))) = aR
	*(*int32)(unsafe.Add(a, uint32(c+cc))) = 0
	goto bm
bo:
	eP = *(*int32)(unsafe.Add(a, uint32(e+128)))
	A = Q
	b9 = eP
	ca = b5
	goto bs
bp:
	b6 = aQ
	goto bq
be:
	ce = 0
	m.StepsLeft = b - 1
	Fn2365(m, 16778672, ce)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		cg = aT
		ch = ce
		goto k
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	m.StepsLeft = b - 1
	Fn2898(m, 4, aU)
	a = m.M
	b = m.StepsLeft
	cf = 1
	eY = m.G1
	if eY == cf {
		cg = aU
		ch = cf
		goto k
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	ck = *(*int32)(unsafe.Add(a, _consts[35]))
	if ck != 0 {
		aV = ck
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(cl+28)))
	if cm == 0 {
		goto bt
	}
	fc = *(*int32)(unsafe.Add(a, uint32(cm+12)))
	aV = fc
m:
	R = aV
	goto G
bt:
	aV = 0
	goto m
H:
	m.StepsLeft = b - 1
	Fn4978(m, R, c)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		f = R
		g = z
		h = k
		i = 2
		goto a
	}
	goto I
J:
	S = R
	goto K
L:
	m.StepsLeft = b - 1
	Fn2918(m, S)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		f = S
		g = z
		h = k
		i = 3
		goto a
	}
	goto M
N:
	B = S
	C = z
	cp = k
	goto O
P:
	cq = fi
	goto Q
R:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(d == 4) != 0 {
		goto bu
	}
	cw = C
bv:
	fS = m.G1
	if fS == 0 {
		goto bw
	}
	cx = B
bx:
	cy = cx
	cz = cw
	goto S
bu:
	aW = 0
	fm = m.G1
	if fm == 2 {
		goto by
	}
	aX = C
	aY = 3061
	U = aW
	cr = aW
bz:
	fv = m.G1
	if fv == 2 {
		goto bA
	}
	cs = aW
bB:
	fC = m.G1
	if fC == 0 {
		goto bC
	}
	aZ = aY
	a0 = cr
bD:
	fE = m.G1
	ct = 0
	if base.B2i32(fE == ct)|base.B2i32(cs == ct) != 0 {
		goto bE
	}
	cu = U
bF:
	fH = m.G1
	if fH == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fR = m.G1
	if fR == 1 {
		f = B
		g = C
		h = k
		i = 4
		goto a
	}
	cw = cv
	goto bv
by:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 16
	fq = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(T)))
	fs = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ft = *(*int32)(unsafe.Add(a, uint32(T)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aX = fr
	aY = fs
	U = ft
	cr = fu
	goto bz
bH:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = a1
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aX
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = a0
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 16
	cv = 0
	goto n
bA:
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy - 4
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	cs = fB
	goto bB
bC:
	fD = m.G0
	D = fD - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aY
	aZ = D + 8
	a0 = D
	goto bD
bE:
	a1 = 0
	m.StepsLeft = b - 1
	fF = Fn5833(m, aX, 3470, a1, aZ, a1)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		goto bH
	}
	cu = fF
	goto bF
bG:
	m.G0 = a0 + 16
	cv = cu
	goto n
bw:
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	fT = *(*int32)(unsafe.Add(a, uint32(W+20)))
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if !(5 <= uint32(fU)) {
	}
	m.StepsLeft = b - 1
	Fn2967(m, fT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, W)
	a = m.M
	b = m.StepsLeft
	cx = W
	goto bx
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+292)))
	if a2 != 0 {
		goto bI
	}
bJ:
	*(*int64)(unsafe.Add(a, uint32(c+288))) = 0
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(c+125))) = uint8(a3)
	cA = c + 120
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(c+124))))
	fX = base.B2i32(cC == a3)
	if cC == a3 {
		ba = fX
		aa = cB
		bb = k
		goto am
	}
	m.G0 = j + 16
	m.StepsLeft = b
	return cB
bI:
	fW = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	m.StepsLeft = b - 1
	Fn2893(m, fW)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2893(m, a2)
	a = m.M
	b = m.StepsLeft
	goto bJ
V:
	fZ = *(*int32)(unsafe.Add(a, _consts[63]))
	X = fZ
	goto W
X:
	m.StepsLeft = b - 1
	Fn2345(m, X, 16851709, 0)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		f = X
		g = a4
		h = a5
		i = 5
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	f4 = *(*int32)(unsafe.Add(a, _consts[63]))
	Y = f4
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn2345(m, Y, 16833179, 0)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		f = Y
		g = a6
		h = a7
		i = 6
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	f9 = *(*int32)(unsafe.Add(a, _consts[63]))
	Z = f9
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn2345(m, Z, 16833179, 0)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		f = Z
		g = a8
		h = a9
		i = 7
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bc = 0
	ge = m.G1
	if ge == 2 {
		goto bK
	}
	bd = aa
	be = G
	cG = bc
	bf = bc
bL:
	gn = m.G1
	if gn == 2 {
		goto bM
	}
	E = bc
bN:
	gv = m.G1
	if gv == 0 {
		goto bO
	}
	ac = cG
bP:
	gx = m.G1
	cH = 0
	if base.B2i32(gx == cH)|base.B2i32(E == cH) != 0 {
		goto bQ
	}
	n = bf
bR:
	gA = m.G1
	if gA == 0 {
		goto bS
	}
	F = ac
bT:
	gC = m.G1
	if F != 0 {
		goto bU
	}
	cI = 1
bV:
	if cI != 0 {
		goto bW
	}
	ad = F
bX:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(E == 2) != 0 {
		goto bY
	}
bZ:
	gK = m.G1
	if base.B2i32(gK == 0)|base.B2i32(E == 3) != 0 {
		goto b0
	}
b1:
	gM = m.G1
	if gM == 0 {
		goto b2
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gW = m.G1
	if gW == 1 {
		f = ba
		g = aa
		h = bb
		i = 8
		goto a
	}
	bh = cK
	goto ao
bK:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 16
	gi = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(ab)))
	gk = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	gm = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bd = gj
	be = gm
	cG = gk
	bf = gl
	goto bL
c:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = ag
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = bd
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = be
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = af
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 16
	cK = 0
	goto o
bM:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 4
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	E = gu
	goto bN
bO:
	gw = *(*int32)(unsafe.Add(a, _consts[64]))
	ac = gw
	goto bP
bQ:
	m.StepsLeft = b - 1
	gy = Fn2374(m, ac, 16924825, 24)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		ae = ac
		af = bf
		ag = 0
		goto c
	}
	n = gy
	goto bR
bS:
	gB = *(*int32)(unsafe.Add(a, _consts[65]))
	F = gB
	goto bT
bU:
	cI = gC
	goto bV
bW:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(E == 1) != 0 {
		goto b3
	}
	bg = F
b4:
	gG = m.G1
	if gG == 0 {
		goto b5
	}
b6:
	ad = bg
	goto bX
b3:
	m.StepsLeft = b - 1
	gE = Fn6292(m, 16811102, 7)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	gF = m.G1
	if gF == cJ {
		ae = F
		af = n
		ag = cJ
		goto c
	}
	bg = gE
	goto b4
b5:
	*(*int32)(unsafe.Add(a, _consts[65])) = bg
	goto b6
bY:
	m.StepsLeft = b - 1
	gI = Fn6853(m, n, ad, be)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		ae = ad
		af = n
		ag = 2
		goto c
	}
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn2485(m, 0, n, bd)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		ae = ad
		af = n
		ag = 3
		goto c
	}
	goto b1
b2:
	cK = n
	goto o
ap:
	gY = m.G1
	if gY == 2 {
		goto b7
	}
	bi = bh
b8:
	g5 = m.G1
	g6 = m.G1
	if g6 == 2 {
		goto b9
	}
	cL = 0
ca:
	if base.B2i32(g5 == 0)|base.B2i32(cL == 0) != 0 {
		goto cb
	}
cc:
	he = m.G1
	if he == 0 {
		goto cd
	}
ce:
	hp = m.G1
	if hp == 1 {
		f = bh
		g = aa
		h = bb
		i = 9
		goto a
	}
	goto aq
b7:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	bi = g4
	goto b8
cf:
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = 0
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	cM = 4
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + cM
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = bi
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho + cM
	goto ce
b9:
	g7 = m.G2
	g8 = m.G2
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(g7))) = g9 - 4
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	cL = hc
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn2486(m, bi, 6, 10)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		goto cf
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	dR = Fn5131(m, K, Z, 8)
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
	bX = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bX
	ei = *(*int32)(unsafe.Add(a, _consts[56]))
	ac = bX
	ad = ei
	aV = aU
	goto bk
bl:
	m.StepsLeft = b - 1
	ek = Fn2814(m, ac, ad, 4, 20)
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
	Fn6784(m, w)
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
	cc = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = cc
	e6 = *(*int32)(unsafe.Add(a, _consts[56]))
	al = cc
	am = e6
	a4 = a3
	goto by
bz:
	m.StepsLeft = b - 1
	e8 = Fn2814(m, al, am, 4, 20)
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
	Fn6784(m, x)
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
	fL = Fn7115(m, r, 3345, bc, bc)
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
	f1 = Fn5159(m, K, v, k, F, cx)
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
	gm = *(*int32)(unsafe.Add(a, _consts[66]))
	aw = gm
	goto b2
b3:
	m.StepsLeft = b - 1
	gp = Fn4428(m, o, aw)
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
	gt = *(*int32)(unsafe.Add(a, _consts[66]))
	ay = gt
	goto b7
b8:
	m.StepsLeft = b - 1
	gv = Fn4428(m, o, ay)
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
	gB = Fn4449(m, o, 4, 16795689, 3505)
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
	gS = Fn5131(m, K, aB, 8)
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
	cZ = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = cZ
	hw = *(*int32)(unsafe.Add(a, _consts[56]))
	aI = cZ
	aJ = hw
	br = bq
	goto cr
cs:
	m.StepsLeft = b - 1
	hy = Fn2814(m, aI, aJ, 4, 20)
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
	Fn6784(m, z)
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
	hS = Fn5158(m, K, v, k, aL)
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
	Fn6954(m, aM, 0, c7)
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
	ig = *(*int32)(unsafe.Add(a, _consts[67]))
	aN = bz + 12
	bA = ig
	goto cF
cG:
	df = 1
	m.StepsLeft = b - 1
	ii = Fn4440(m, df, aN, bA)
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
	Fn2474(m, bB)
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
func Fn5200(m *base.Module, l0 int32, l1 int32) int32 {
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
	bK = *(*int32)(unsafe.Add(a, _consts[68]))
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
	bM = Fn4428(m, c, T)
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
	bX = Fn5206(m, g, e)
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
	b4 = Fn5206(m, j, g)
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
	cc = Fn5206(m, g, f)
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
	ck = Fn6978(m, f, 135, aX, ac)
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
	co = Fn1615(m, D, f, e)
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
	cs = Fn5206(m, f, e)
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
	ba = *(*int32)(unsafe.Add(a, _consts[27]))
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
	cz = Fn2498(m, 3178, c, 0, 2, w)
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
	cE = Fn5206(m, f, E)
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
	cK = Fn5206(m, F, P)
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
	cR = Fn5206(m, P, f)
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
func Fn5880(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bt, bu, bv, bw, bx, F, by, bz, bA, bB, bC, bD, c, aN, G int32
	var O, B, aO, bE, bF, bG, bH, bI, bJ, bK, e, bL, bM, aP, P, Q int32
	var bN, Y, u, Z, bO, aQ, bP, aa, v, bQ, bR, R, S, bS, aR, bT int32
	var aS, bU, bV, ab, w, x, bW, aT, bX, bY, f, bZ, b0, b1, b2, b3 int32
	var b4, aU, b5, b6, ay, ac, b7, b8, b9, ca, cb, cc, cd, az, ce, aV int32
	var cf, cg, aA, ch, ci, aW, cj, aX, aY, ck, cl, cm, cn, co, cp, aZ int32
	var cq, cr, cs, a0, ct, cu, cv, a1, cw, a2, ad, T, cx, cy, cz, cA int32
	var cB, cC, cD, cE, H, cF, cG, cH, cI, cJ, cK, cL, a3, cM, cN, cO int32
	var a4, cP, cQ, cR, cS, cT, cU, a5, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, c6, ae, c7, c8, c9, da, C, aB, U, a6, db, dc, dd int32
	var de, df, dg, dh, aC, di, dj, af, dk, ag, ah, dl, ai, dm, a7, dn int32
	var do, aD, dp, a8, a9, dq, aE, dr, ds, ba, dt, bb, du, bc, bd, be int32
	var dv, dw, dx, dy, dz, dA, aj, dB, dC, dD, bf, dE, aF, dF, ak, al int32
	var V, aG, am, dG, aH, an, aI, bg, aJ, dH, aK, bh, D, y, bi, bj int32
	var I, dI, E, z, dJ, dK, dL, dM, dN, bk, d, ao, bl, A, p, dO int32
	var J, dP, dQ, ap, dR, dS, dT, bm, dU, dV, bn, aL, dW, bo, aq, dX int32
	var ar, dY, dZ, d0, aM, d1, bp, K, d2, as, d3, d4, d5, L, d6, bq int32
	var d7, d8, d9, W, ea, eb, at, ec, br, ed, ee, ef, bs, o, q, r int32
	var s, t, eg, X, au, av, aw, ax, eh, ei, ej, g, h, i, j, k int32
	var l, ek, el, em, en, eo, ep, N, eq, er, es int32
	_ = ci
	n = 0
	bt = m.G1
	if bt == 2 {
		goto i
	}
	c = l0
	aN = n
	G = n
	O = n
	B = n
	aO = n
j:
	bE = m.G1
	if bE == 2 {
		goto k
	}
	e = n
l:
	bL = m.G1
	if bL == 0 {
		goto m
	}
	P = aN
	Q = aO
n:
	bN = m.G1
	if bN == 0 {
		goto o
	}
	u = P
	Z = O
p:
	bO = m.G1
	if bO == 0 {
		goto q
	}
	aa = G
	v = Z
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	R = aa
	S = B
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
	ab = u
	w = R
	x = S
v:
	bW = m.G1
	aT = 0
	if base.B2i32(bW == aT)|base.B2i32(e == aT) != 0 {
		goto w
	}
	f = ab
x:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
z:
	cu = m.G1
	if cu == 0 {
		goto A
	}
	ad = c
	T = v
B:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
D:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	aF = ad
F:
	dF = m.G1
	if dF == 0 {
		o = aF
		q = f
		r = w
		s = T
		t = x
		goto b
	}
	ak = aF
	al = f
	V = w
	aG = T
	am = x
G:
	dG = m.G1
	if dG == 0 {
		goto H
	}
	aH = ak
	an = al
	aI = V
	bg = aG
	aJ = am
I:
	dH = m.G1
	if dH == 0 {
		goto J
	}
	bh = bg
K:
	D = aH
	y = an
	bi = aI
	bj = bh
	I = aJ
L:
	dI = m.G1
	if dI == 0 {
		goto M
	}
	E = bi
	z = bj
N:
	dJ = m.G1
	if dJ == 0 {
		goto O
	}
P:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 4) != 0 {
		goto Q
	}
R:
	dM = m.G1
	if dM == 0 {
		o = D
		q = y
		r = E
		s = z
		t = I
		goto b
	}
S:
	dN = m.G1
	if dN != 0 {
		goto T
	}
	if z != 0 {
		o = D
		q = y
		r = E
		s = z
		t = I
		goto b
	}
	bk = 0
U:
	d = D
	ao = y
	bl = E
	A = I
	p = bk
V:
	dO = m.G1
	if dO != 0 {
		goto W
	}
	J = ao & 1073760256
X:
	dP = m.G1
	if dP == 0 {
		goto Y
	}
	ap = ao
Z:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(e == 5) != 0 {
		goto aa
	}
	bm = ap
ab:
	dU = m.G1
	if dU == 0 {
		goto ac
	}
	bn = bm
ad:
	aL = bn
ae:
	dW = m.G1
	if dW == 0 {
		goto af
	}
	aq = aL
ag:
	dX = m.G1
	if dX == 0 {
		goto ah
	}
	ar = aq
ai:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(e == 6) != 0 {
		goto aj
	}
	aM = J
ak:
	d1 = m.G1
	if d1 == 0 {
		goto al
	}
am:
	bp = ar
	K = aM
an:
	d2 = m.G1
	if d2 != 0 {
		goto ao
	}
	as = Q + 14
ap:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(e == 7) != 0 {
		goto aq
	}
	L = as
ar:
	d6 = m.G1
	if p != 0 {
		goto as
	}
	bq = 1
at:
	if bq == 0 {
		goto au
	}
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 8) != 0 {
		goto av
	}
	W = L
aw:
	ea = m.G1
	if ea == 0 {
		goto ax
	}
	at = d
ay:
	ec = m.G1
	if at != 0 {
		goto az
	}
	br = 1
aA:
	if br != 0 {
		goto aB
	}
aC:
	ef = m.G1
	if ef != 0 {
		goto aD
	}
	bs = W
aE:
	o = bs
	q = W
	r = K
	s = p
	t = A
b:
	eg = m.G1
	if eg == 0 {
		goto aF
	}
	X = o
	au = q
	av = r
	aw = s
	ax = t
d:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(e == 10) != 0 {
		goto aG
	}
aH:
	ej = m.G1
	if ej == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 24
	bx = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	bz = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(F)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(F)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c = by
	aN = bD
	G = bz
	O = bA
	B = bB
	aO = bC
	goto j
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = l
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(N))) = g
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = Q
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 24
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
	e = bK
	goto l
m:
	bM = m.G0
	aP = bM - 16
	m.G0 = aP
	P = base.B2i32(c == 0)
	Q = aP
	goto n
o:
	if P != 0 {
		X = c
		au = P
		av = G
		aw = O
		ax = B
		goto d
	}
	if c&3 != 0 {
		X = c
		au = P
		av = G
		aw = O
		ax = B
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if Y&31 != 5 {
		X = c
		au = Y
		av = G
		aw = O
		ax = B
		goto d
	}
	u = Y
	Z = Y & 536870912
	goto p
q:
	if Z != 0 {
		o = c
		q = u
		r = G
		s = Z
		t = B
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bP = *(*int32)(unsafe.Add(a, _consts[10]))
	aa = base.B2i32(aQ != bP)
	v = aQ
	goto r
s:
	if aa != 0 {
		aH = c
		an = u
		aI = aa
		bg = v
		aJ = B
		goto I
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+8)))
	R = bR & 67633150
	S = base.B2i32(u&256 == 0)
	goto t
u:
	if S != 0 {
		ak = c
		al = u
		V = R
		aG = v
		am = S
		goto G
	}
	if R != 0 {
		o = c
		q = u
		r = R
		s = v
		t = S
		goto b
	}
	aR = c + 16
	if u&8192 != 0 {
		goto aJ
	}
	aS = aR
aK:
	bU = *(*int32)(unsafe.Add(a, _consts[39]))
	bV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ab = bV
	w = aS
	x = bU
	goto v
aJ:
	bT = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = bT
	goto aK
w:
	m.StepsLeft = b - 1
	bX = Fn5881(m, v, w, ab, x)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		g = c
		h = ab
		i = w
		j = v
		k = x
		l = 0
		goto a
	}
	f = bX
	goto x
y:
	b0 = m.G1
	if b0 == 2 {
		goto aL
	}
	ay = f
	ac = c
aM:
	b7 = m.G1
	if b7 == 2 {
		goto aN
	}
	az = 0
aO:
	ce = m.G1
	aV = 0
	if base.B2i32(ce == aV)|base.B2i32(az == aV) != 0 {
		goto aP
	}
	aA = ac
aQ:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(az == 1) != 0 {
		goto aR
	}
e:
	a0 = 1
	ct = m.G1
	if ct == a0 {
		g = c
		h = f
		i = w
		j = v
		k = x
		l = a0
		goto a
	}
	goto z
aL:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ay = b5
	ac = b6
	goto aM
f:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = aY
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ay
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aX
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 8
	goto e
aN:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	az = cd
	goto aO
aP:
	m.StepsLeft = b - 1
	cf = Fn1919(m, ac)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		aX = ac
		aY = 0
		goto f
	}
	aA = cf
	goto aQ
aR:
	m.StepsLeft = b - 1
	ci = Fn1948(m, ay, aA)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cj = m.G1
	if cj == aW {
		aX = aA
		aY = aW
		goto f
	}
	goto e
A:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	a1 = cv & -3145729
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	a2 = a1 | cw&3145728
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	ad = a2
	T = a1
	goto B
C:
	cy = m.G1
	if cy == 2 {
		goto aS
	}
	H = f
aT:
	cF = m.G1
	if cF == 2 {
		goto aU
	}
	a3 = 0
aV:
	cM = m.G1
	if cM == 0 {
		goto aW
	}
aX:
	cO = m.G1
	a4 = 0
	if base.B2i32(cO == a4)|base.B2i32(a3 == a4) != 0 {
		goto aY
	}
c:
	c0 = m.G1
	if c0 == 1 {
		g = ad
		h = f
		i = w
		j = T
		k = x
		l = 2
		goto a
	}
	goto D
aS:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	H = cE
	goto aT
aZ:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + a5
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = H
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + a5
	goto c
aU:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	a3 = cL
	goto aV
aW:
	if H == 0 {
		goto c
	}
	if H&3 != 0 {
		goto c
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if cN&8 != 0 {
		goto c
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn6784(m, H)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto aZ
	}
	goto c
E:
	c2 = m.G1
	if c2 == 2 {
		goto a0
	}
	C = f
	aB = n
	U = n
	a6 = n
a1:
	db = m.G1
	if db == 2 {
		goto a2
	}
	aC = n
a3:
	di = m.G1
	if di == 0 {
		goto a4
	}
	ag = aB
	ah = a6
a5:
	dl = m.G1
	if dl == 0 {
		goto a6
	}
	ai = ag
a7:
	dm = m.G1
	a7 = 0
	if base.B2i32(dm == a7)|base.B2i32(aC == a7) != 0 {
		goto a8
	}
	aD = U
a9:
	dp = m.G1
	if dp == 0 {
		goto ba
	}
bb:
	a8 = ai
	a9 = aD
bc:
	dq = m.G1
	if dq != 0 {
		goto bd
	}
	aE = ah + 14
be:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(aC == 1) != 0 {
		goto bf
	}
	bb = C
bg:
	du = m.G1
	if du == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dE = m.G1
	if dE == 1 {
		g = ad
		h = f
		i = w
		j = T
		k = x
		l = 3
		goto a
	}
	aF = bf
	goto F
a0:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 16
	c6 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	da = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	C = c7
	aB = c9
	U = da
	a6 = c8
	goto a1
h:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = be
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = C
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ah
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 16
	bf = 0
	goto g
a2:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aC = dh
	goto a3
a4:
	dj = m.G0
	af = dj - 16
	m.G0 = af
	*(*uint8)(unsafe.Add(a, uint32(af)+15)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(af)+14)) = uint8(aB)
	dk = *(*int32)(unsafe.Add(a, uint32(C)))
	ag = base.B2i32(0 <= dk)
	ah = af
	goto a5
a6:
	if ag != 0 {
		a8 = ag
		a9 = U
		goto bc
	}
	ai = C + 20
	goto a7
a8:
	m.StepsLeft = b - 1
	dn = Fn5883(m, C)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		bc = ai
		bd = U
		be = 0
		goto h
	}
	aD = dn
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD
	goto bb
bd:
	aE = a8
	goto be
bf:
	m.StepsLeft = b - 1
	ds = Fn5867(m, 18654384, C, aE)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dt = m.G1
	if dt == ba {
		bc = aE
		bd = a9
		be = ba
		goto h
	}
	bb = ds
	goto bg
bh:
	m.G0 = ah + 16
	bf = bb
	goto g
H:
	if V != 0 {
		D = ak
		y = al
		bi = V
		bj = aG
		I = am
		goto L
	}
	d = ak
	ao = al
	bl = V
	A = am
	p = 1
	goto V
J:
	aK = an & 256
	if aK != 0 {
		o = aH
		q = an
		r = aI
		s = aK
		t = aJ
		goto b
	}
	bh = aK
	goto K
M:
	E = y & 8192
	z = y & 2048
	goto N
O:
	if E != 0 {
		goto S
	}
	if z != 0 {
		o = D
		q = y
		r = E
		s = z
		t = I
		goto b
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn6784(m, D)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == 1 {
		g = D
		h = y
		i = E
		j = z
		k = I
		l = 4
		goto a
	}
	goto R
T:
	bk = z
	goto U
W:
	J = bl
	goto X
Y:
	if J != 0 {
		aL = ao
		goto ae
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ap = dQ
	goto Z
aa:
	m.StepsLeft = b - 1
	dS = Fn5882(m, d, ap)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		g = d
		h = ap
		i = J
		j = p
		k = A
		l = 5
		goto a
	}
	bm = dS
	goto ab
ac:
	dV = *(*int32)(unsafe.Add(a, uint32(d)))
	bn = dV
	goto ad
af:
	bo = 0
	*(*uint16)(unsafe.Add(a, uint32(Q)+14)) = uint16(bo)
	aq = base.B2i32(bo <= aL)
	goto ag
ah:
	if aq != 0 {
		bp = aq
		K = J
		goto an
	}
	ar = d + 20
	goto ai
aj:
	m.StepsLeft = b - 1
	dZ = Fn5883(m, d)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		g = d
		h = ar
		i = J
		j = p
		k = A
		l = 6
		goto a
	}
	aM = dZ
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(ar))) = aM
	goto am
ao:
	as = bp
	goto ap
aq:
	m.StepsLeft = b - 1
	d4 = Fn5867(m, 18654384, d, as)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		g = d
		h = as
		i = K
		j = p
		k = A
		l = 7
		goto a
	}
	L = d4
	goto ar
as:
	bq = d6
	goto at
au:
	o = L
	q = L
	r = K
	s = p
	t = A
	goto b
av:
	m.StepsLeft = b - 1
	d8 = Fn5884(m, d, L)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		g = d
		h = L
		i = K
		j = p
		k = A
		l = 8
		goto a
	}
	W = d8
	goto aw
ax:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	at = eb & 8
	goto ay
az:
	br = ec
	goto aA
aB:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(e == 9) != 0 {
		goto bi
	}
bj:
	goto aC
bi:
	m.StepsLeft = b - 1
	Fn6784(m, W)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		g = at
		h = W
		i = K
		j = p
		k = A
		l = 9
		goto a
	}
	goto bj
aD:
	bs = at
	goto aE
aF:
	m.G0 = Q + 16
	m.StepsLeft = b
	return o
aG:
	m.StepsLeft = b - 1
	Fn2348(m, X, 5)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		g = X
		h = au
		i = av
		j = aw
		k = ax
		l = 10
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5915(m *base.Module, l0 int32, l1 int32) {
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
	Fn2457(m, b)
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
	cC = *(*int32)(unsafe.Add(a, _consts[49]))
	aw = cC
	goto aS
aT:
	a5 = 0
	m.StepsLeft = c - 1
	Fn2345(m, aw, 16880680, a5)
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
	Fn5918(m, x)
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
	Fn2455(m, x)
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
	dw = Fn1919(m, b)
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
	dz = *(*int32)(unsafe.Add(a, _consts[15]))
	if dz <= bn {
		aA = 0
		goto l
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bn<<4)+uint32(_consts[16])))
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
	d2 = Fn1941(m, ak)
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
	eH = Fn1919(m, an)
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
	eK = *(*int32)(unsafe.Add(a, _consts[15]))
	if eK <= bN {
		aL = 0
		goto p
	}
	eL = *(*int32)(unsafe.Add(a, uint32(bN<<4)+uint32(_consts[16])))
	aL = eL
p:
	bP = aL
	goto o
ap:
	S = P
	goto aq
ar:
	m.StepsLeft = c - 1
	eY = Fn5893(m, Q, F, R, S)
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
	fa = *(*int32)(unsafe.Add(a, _consts[49]))
	as = fa
	goto aE
aF:
	m.StepsLeft = c - 1
	Fn2345(m, as, 16845596, 0)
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
	Fn2365(m, 16874817, j)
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
func Fn6006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn2457(m, b)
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
	cM = *(*int32)(unsafe.Add(a, _consts[49]))
	az = cM
	goto aH
aI:
	bn = 0
	m.StepsLeft = c - 1
	Fn2345(m, az, 16880680, bn)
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
	Fn5918(m, H)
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
	Fn2455(m, H)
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
	dB = Fn5956(m, b)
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
	dH = Fn4447(m, I, 5, 16845851, 3377)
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
	dL = Fn1953(m, b, P)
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
	dO = Fn5955(m, b, h)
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
	dV = Fn5973(m, V, G, ao, h)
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
	d7 = Fn5973(m, K, S, ap, h)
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
	Fn6007(m, b, ad, ab, aa, 0, ac)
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
	ez = Fn1948(m, ae, bS)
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
	eF = Fn1948(m, ar, aT)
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
	eU = *(*int32)(unsafe.Add(a, _consts[69]))
	at = eU
	goto at
au:
	m.StepsLeft = c - 1
	Fn2345(m, at, 16874931, g)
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
	eZ = *(*int32)(unsafe.Add(a, _consts[69]))
	bc = eZ
	bd = g + 16
	goto ay
az:
	m.StepsLeft = c - 1
	Fn2345(m, bc, 16845202, bd)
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
func Fn6241(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, c5, c6, c7, c8, c9, k, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, d, g, c, bw, bx, aE, by, V, u, h, i, dl, dm, dn int32
	var do, dp, dq, dr, p, ds, dt, bz, bA, ah, aF, du, bB, a3, dv, bC int32
	var bD, W, l, e, dw, aG, aH, aI, dx, bE, dy, bF, dz, dA, dB, bG int32
	var q, dC, ai, dD, Q, a4, bH, a5, bI, bJ, bK, bL, bM, X, bN, bO int32
	var bP, R, a6, bQ, a7, bR, bS, bT, bU, bV, Y, bW, bX, bY, bZ, dE int32
	var a8, f, dF, S, b0, dG, dH, b1, a9, dI, b2, aJ, dJ, aK, dK, b3 int32
	var aj, Z, b4, dL, dM, K, dN, ba, dO, L, dP, b5, b6, b7, aL, aM int32
	var bb, bc, bd, dQ, b8, b9, dR, dS, ak, r, s, dT, dU, N, dV, ca int32
	var cb, dW, dX, cc, be, cd, dY, ce, cf, dZ, cg, ch, T, aN, bf, U int32
	var d0, d1, aO, ci, bg, cj, ck, cl, cm, cn, aa, co, cp, cq, d2, aP int32
	var O, bh, d3, d4, d5, aQ, cr, d6, bi, ab, ac, d7, cs, d8, d9, ea int32
	var eb, ec, ct, ed, ee, al, cu, ef, eg, eh, ei, ej, ek, el, cv, em int32
	var en, bj, eo, cw, ep, eq, cx, er, es, et, eu, ev, ew, ex, cy, ey int32
	var ez, eA, cz, eB, aR, eC, eD, eE, aS, eF, eG, eH, eI, j, n, P int32
	var v, w, x, eJ, aT, eK, cA, cB, aU, aV, cC, ad, cD, aW, eL, bk int32
	var eM, eN, cE, aX, ae, eO, bl, bm, eP, eQ, aY, eR, cF, bn, cG, cH int32
	var bo, bp, bq, br, bs, bt, eS, eT, eU, cI, cJ, af, cK, bu, cL, cM int32
	var cN, cO, cP, ag, cQ, cR, cS, cT, am, an, ao, ap, aq, ar, as, at int32
	var au, eV, av, aw, ax, ay, az, aA, aB, aC, aD, eW, eX, eY, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, eZ, e0, bv, e1, e2, e3, y int32
	var z, A, B, C, D, E, F, G, H, I, J, e4, e5, e6, e7, e8 int32
	var e9, o, fa, fb, fc int32
	var aZ, a0, a1, a2 int64
	t = 0
	c5 = m.G1
	if c5 == 2 {
		goto p
	}
	d = l0
	g = l1
	c = l2
	bw = t
	bx = t
	aE = t
	by = t
	V = t
	u = t
	h = t
	i = t
q:
	dl = m.G1
	if dl == 2 {
		goto r
	}
	p = t
s:
	ds = m.G1
	if ds == 0 {
		goto t
	}
	W = bw
	l = bx
	e = by
u:
	dw = m.G1
	if dw == 0 {
		goto v
	}
	aH = W
	aI = aE
w:
	dx = m.G1
	if aH != 0 {
		goto x
	}
	bE = 1
y:
	if bE != 0 {
		goto z
	}
	q = aI
A:
	dC = m.G1
	if dC != 0 {
		goto B
	}
	ai = q & 1040384
C:
	dD = m.G1
	if dD == 0 {
		goto D
	}
	a8 = ai
	f = V
E:
	dF = m.G1
	if dF == 0 {
		goto F
	}
	bb = a8
	bc = l
	bd = u
G:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(p == 1) != 0 {
		goto H
	}
I:
	dS = m.G1
	if dS == 0 {
		goto J
	}
	ak = bb
	r = bc
	s = bd
c:
	dT = m.G1
	if dT == 0 {
		goto K
	}
	cg = ak
	ch = q
L:
	T = cg
	aN = r
	bf = ch
	U = s
M:
	d0 = m.G1
	if d0 == 0 {
		goto N
	}
	aP = d
	O = g
	bh = bf
O:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(p == 2) != 0 {
		goto P
	}
Q:
	d5 = m.G1
	if d5 == 0 {
		goto R
	}
	bi = aP
	ab = aN
	ac = bh
S:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(p == 3) != 0 {
		goto T
	}
	aR = bi
U:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(p == 4) != 0 {
		goto V
	}
	aS = aR
W:
	eF = m.G1
	if eF == 0 {
		goto X
	}
Y:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(p == 5) != 0 {
		goto Z
	}
aa:
	eI = m.G1
	if eI == 0 {
		goto ab
	}
	j = aS
	n = O
	P = T
	v = ab
	w = ac
	x = U
b:
	eJ = m.G1
	if eJ == 0 {
		goto ac
	}
	aT = P
ad:
	eK = m.G1
	if eK == 0 {
		goto ae
	}
	cA = v
	cB = x
	aU = h
	aV = i
af:
	cC = aT
	ad = cA
	cD = w
	aW = cB
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = m.G1
	if eL == 0 {
		goto ah
	}
	aX = cC
	ae = cD
ai:
	eO = m.G1
	if eO == 0 {
		goto aj
	}
	bm = aX
ak:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(p == 6) != 0 {
		goto al
	}
am:
	aY = bm
h:
	eR = m.G1
	if eR == 0 {
		goto an
	}
	cG = ad
	cH = aW
ao:
	bo = aY
	bp = cG
	bq = ae
	br = cH
	bs = aU
	bt = aV
ap:
	eS = m.G1
	if eS == 0 {
		goto aq
	}
	cT = j
ar:
	am = cT
	an = n
	ao = bo
	ap = bp
	aq = bq
	ar = f
	as = br
	at = bs
	au = bt
d:
	eV = m.G1
	if eV == 0 {
		goto as
	}
	av = am
	aw = an
	ax = ao
	ay = ap
	az = aq
	aA = ar
	aB = as
	aC = at
	aD = au
f:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(p == 7) != 0 {
		goto at
	}
au:
	eY = m.G1
	if eY == 0 {
		goto av
	}
	cU = av
	cV = aw
	cW = c
	cX = ax
	cY = ay
	cZ = az
	c0 = e
	c1 = aA
	c2 = aB
	c3 = aC
	c4 = aD
aw:
	eZ = m.G1
	if eZ == 0 {
		goto ax
	}
	bv = cU
ay:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(p == 8) != 0 {
		goto az
	}
aA:
	e3 = m.G1
	if e3 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 44
	c9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(k)))
	db = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(k)+16))
	de = *(*int32)(unsafe.Add(a, uint32(k)+20))
	df = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dh = *(*int32)(unsafe.Add(a, uint32(k)+32))
	di = *(*int32)(unsafe.Add(a, uint32(k)+36))
	dj = *(*int32)(unsafe.Add(a, uint32(k)+40))
	dk = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = da
	g = dk
	c = db
	bw = dc
	bx = dd
	aE = de
	by = df
	V = dg
	u = dh
	h = di
	i = dj
	goto q
a:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = J
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = I
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 44
	m.StepsLeft = b
	return 0
r:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	p = dr
	goto s
t:
	dt = m.G0
	bz = dt - 32
	m.G0 = bz
	if c == 0 {
		goto i
	}
	if c&3 != 0 {
		goto i
	}
	ah = c + 4
e:
	aF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aF == 0 {
		goto aC
	}
	du = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if du&8220 != 0 {
		goto aD
	}
	bC = aF
aE:
	bD = bC
aF:
	W = base.B2i32(c == 0)
	l = bD
	e = bz
	goto u
i:
	switch c {
	case 0:
		ah = 18652948
		goto e
	default:
	case 2:
		goto aG
	case 6:
		goto aH
	}
	if c&1 != 0 {
		goto aI
	}
	bA = 18654428
aJ:
	ah = bA
	goto e
aH:
	ah = 18652944
	goto e
aG:
	ah = 18652940
	goto e
aI:
	bA = 18652876
	goto aJ
aC:
	bD = 0
	goto aF
aD:
	bB = aF
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(bB+20)))
	dv = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if dv&8220 != 0 {
		bB = a3
		goto aK
	}
	bC = a3
	goto aE
v:
	if W != 0 {
		av = d
		aw = g
		ax = W
		ay = l
		az = aE
		aA = V
		aB = u
		aC = h
		aD = i
		goto f
	}
	if c&3 != 0 {
		av = d
		aw = g
		ax = W
		ay = l
		az = aE
		aA = V
		aB = u
		aC = h
		aD = i
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG&2048 != 0 {
		av = d
		aw = g
		ax = W
		ay = l
		az = aG
		aA = V
		aB = u
		aC = h
		aD = i
		goto f
	}
	aH = base.B2i32(aG&16415 != 16389)
	aI = aG
	goto w
x:
	bE = dx
	goto y
z:
	dy = m.G1
	bF = 0
	if base.B2i32(dy == bF)|base.B2i32(p == bF) != 0 {
		goto aL
	}
aM:
	dA = m.G1
	if dA != 0 {
		goto aN
	}
	dB = *(*int32)(unsafe.Add(a, uint32(c)))
	bG = dB
aO:
	q = bG
	goto A
aL:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		y = d
		z = g
		A = c
		B = aH
		C = l
		D = aI
		E = e
		F = V
		G = u
		H = h
		I = i
		J = 0
		goto a
	}
	goto aM
aN:
	bG = aI
	goto aO
B:
	ai = aH
	goto C
D:
	if ai == 0 {
		goto aP
	}
	R = int32(uint32(q)>>13) & 127
	if d != 0 {
		bZ = R
		goto j
	}
	a6 = c + 16
	if R == 0 {
		goto k
	}
	bQ = R & 7
	if bQ == 0 {
		goto aQ
	}
	a7 = a6
	bR = bQ
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = 2
	bS = a7 + 4
	bT = bR - 1
	if bT != 0 {
		a7 = bS
		bR = bT
		goto aR
	}
	bU = bS
	bV = R & -8
aS:
	if uint32(R) < 8 {
		goto k
	}
	Y = bU
	bW = bV
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(Y))) = a0
	*(*int64)(unsafe.Add(a, uint32(Y+24))) = a0
	*(*int64)(unsafe.Add(a, uint32(Y+16))) = a0
	bX = 8
	*(*int64)(unsafe.Add(a, uint32(Y+bX))) = a0
	bY = bW - bX
	if bY != 0 {
		Y = Y + 32
		bW = bY
		goto aT
	}
k:
	am = a6
	an = g
	ao = ai
	ap = l
	aq = q
	ar = R
	as = u
	at = h
	au = i
	goto d
j:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l+94))))
	a8 = dE & 32
	f = bZ
	goto E
aP:
	Q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if d != 0 {
		bZ = Q
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if Q == 0 {
		goto l
	}
	bH = Q & 7
	if bH == 0 {
		goto aU
	}
	a5 = a4
	bI = bH
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = 2
	bJ = a5 + 4
	bK = bI - 1
	if bK != 0 {
		a5 = bJ
		bI = bK
		goto aV
	}
	bL = bJ
	bM = Q & -8
aW:
	if uint32(Q) < 8 {
		goto l
	}
	X = bL
	bN = bM
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 8589934594
	*(*int64)(unsafe.Add(a, uint32(X))) = aZ
	*(*int64)(unsafe.Add(a, uint32(X+24))) = aZ
	*(*int64)(unsafe.Add(a, uint32(X+16))) = aZ
	bO = 8
	*(*int64)(unsafe.Add(a, uint32(X+bO))) = aZ
	bP = bN - bO
	if bP != 0 {
		X = X + 32
		bN = bP
		goto aX
	}
l:
	am = a4
	an = g
	ao = ai
	ap = l
	aq = q
	ar = Q
	as = u
	at = h
	au = i
	goto d
aU:
	bL = a4
	bM = Q
	goto aW
aQ:
	bU = a6
	bV = R
	goto aS
F:
	if a8 == 0 {
		goto aY
	}
	aK = l
aZ:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+2)))
	if dK&1 != 0 {
		goto a0
	}
	b3 = 96
a1:
	aj = *(*int32)(unsafe.Add(a, uint32(aK+b3)))
	Z = base.B2i32(aj == 2)
	if aj == 2 {
		ak = aj
		r = aK
		s = Z
		goto c
	}
	b4 = aj + 20
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aj+16))))
	if dL&1 == 0 {
		goto a2
	}
	K = b4
a3:
	dN = base.B2i32(K == 0)
	if K == 0 {
		ak = dN
		r = K
		s = Z
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K+8)))
	switch ba {
	case 0:
		j = d
		n = g
		P = ba
		v = K
		w = q
		x = Z
		goto b
	default:
	case 2:
		ak = ba
		r = K
		s = Z
		goto c
	}
	dO = base.B2i32(1 < d)
	if 1 < d {
		aL = dO
		aM = K
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	dP = base.B2i32(L == 0)
	if L == 0 {
		aL = dP
		aM = L
		goto g
	}
	b5 = L & 3
	if b5 != 0 {
		aL = b5
		aM = L
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(L)))
	b7 = base.B2i32(b6&31 == 8)
	if b6&31 == 8 {
		T = b7
		aN = L
		bf = q
		U = Z
		goto M
	}
	aL = b7
	aM = L
g:
	bb = aL
	bc = aM
	bd = Z
	goto G
aY:
	S = l
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	dG = base.B2i32(b0&8223 != 8194)
	if b0&8223 != 8194 {
		ak = dG
		r = S
		s = u
		goto c
	}
	if S == 0 {
		goto a5
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if dH&8220 != 0 {
		goto a6
	}
	b2 = S
a7:
	aJ = b2
a8:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+94))))
	if dJ&32 == 0 {
		S = aJ
		goto a4
	}
	aK = aJ
	goto aZ
a5:
	aJ = 0
	goto a8
a6:
	b1 = S
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b1+20)))
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if dI&8220 != 0 {
		b1 = a9
		goto a9
	}
	b2 = a9
	goto a7
a0:
	b3 = 104
	goto a1
a2:
	dM = *(*int32)(unsafe.Add(a, uint32(b4)))
	K = dM
	goto a3
H:
	b8 = 0
	m.StepsLeft = b - 1
	Fn6954(m, d, b8, b8)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	dR = m.G1
	if dR == b9 {
		y = d
		z = g
		A = c
		B = bb
		C = bc
		D = q
		E = e
		F = f
		G = bd
		H = h
		I = i
		J = b9
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	dU = base.B2i32(1 < d)
	if 1 < d {
		j = d
		n = g
		P = dU
		v = r
		w = q
		x = s
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	dV = base.B2i32(N == 0)
	if N == 0 {
		j = d
		n = g
		P = dV
		v = r
		w = N
		x = s
		goto b
	}
	ca = N & 3
	if ca != 0 {
		j = d
		n = g
		P = ca
		v = r
		w = N
		x = s
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(N)))
	dW = base.B2i32(cb&31 != 8)
	if cb&31 != 8 {
		j = d
		n = g
		P = dW
		v = r
		w = N
		x = s
		goto b
	}
	dX = m.G0
	cc = 16
	be = dX - cc
	m.G0 = be
	cd = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cd
	dY = *(*int32)(unsafe.Add(a, uint32(cd+8)))
	m.StepsLeft = b - 1
	ce = Fn6940(m, dY)
	a = m.M
	b = m.StepsLeft
	m.G0 = be + cc
	cf = base.B2i32(ce == 0)
	if ce == 0 {
		j = d
		n = g
		P = cf
		v = r
		w = N
		x = s
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)))
	cg = cf
	ch = dZ
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = c
	if bf&1040384 != 0 {
		goto ba
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aO = d1
bb:
	if f == 0 {
		goto m
	}
	ci = f & 7
	if ci == 0 {
		goto bc
	}
	bg = aO
	cj = ci
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = 2
	ck = bg + 4
	cl = cj - 1
	if cl != 0 {
		bg = ck
		cj = cl
		goto bd
	}
	cm = ck
	cn = f & -8
be:
	if uint32(f) < 8 {
		goto m
	}
	aa = cm
	co = cn
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(aa))) = a1
	*(*int64)(unsafe.Add(a, uint32(aa+24))) = a1
	*(*int64)(unsafe.Add(a, uint32(aa+16))) = a1
	cp = 8
	*(*int64)(unsafe.Add(a, uint32(aa+cp))) = a1
	cq = co - cp
	if cq != 0 {
		aa = aa + 32
		co = cq
		goto bf
	}
m:
	d2 = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = d2
	O = e + 16
	bh = aO
	goto O
ba:
	aO = c + 16
	goto bb
bc:
	cm = aO
	cn = f
	goto be
P:
	m.StepsLeft = b - 1
	Fn3086(m, aP, 3658, O)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		y = aP
		z = O
		A = c
		B = T
		C = aN
		D = bh
		E = e
		F = f
		G = U
		H = h
		I = i
		J = 2
		goto a
	}
	goto Q
R:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cr = base.B2i32(aQ == 0)
	if aQ == 0 {
		am = cr
		an = O
		ao = T
		ap = aN
		aq = aQ
		ar = f
		as = U
		at = h
		au = i
		goto d
	}
	d6 = *(*int32)(unsafe.Add(a, _consts[0]))
	bi = cr
	ab = d6
	ac = aQ
	goto S
T:
	cs = 0
	d8 = m.G1
	if d8 == 2 {
		goto bg
	}
	al = 16957001
	cu = cs
bh:
	ef = m.G1
	if ef == 2 {
		goto bi
	}
	cv = cs
bj:
	em = m.G1
	if em == 0 {
		goto bk
	}
	bj = cu
bl:
	eo = m.G1
	cw = 0
	if base.B2i32(eo == cw)|base.B2i32(cv == cw) != 0 {
		goto bm
	}
	cx = al
bn:
	er = m.G1
	if er == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eB = m.G1
	if eB == 1 {
		y = bi
		z = O
		A = c
		B = T
		C = ab
		D = ac
		E = e
		F = f
		G = U
		H = h
		I = i
		J = 3
		goto a
	}
	aR = cz
	goto U
bg:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 8
	ec = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(ct)))
	ee = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	al = ed
	cu = ee
	goto bh
bp:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = 0
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = al
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = bj
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 8
	cz = 0
	goto n
bi:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	cv = el
	goto bj
bk:
	m.StepsLeft = b - 1
	en = Fn8202(m, al)
	a = m.M
	b = m.StepsLeft
	bj = en
	goto bl
bm:
	m.StepsLeft = b - 1
	ep = Fn5905(m, al, bj)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		goto bp
	}
	cx = ep
	goto bn
bo:
	cz = cx
	goto n
V:
	m.StepsLeft = b - 1
	eD = Fn1458(m, ac, aR)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		y = aR
		z = O
		A = c
		B = T
		C = ab
		D = ac
		E = e
		F = f
		G = U
		H = h
		I = i
		J = 4
		goto a
	}
	aS = eD
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2345(m, ab, 16959422, e)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		y = aS
		z = O
		A = c
		B = T
		C = ab
		D = ac
		E = e
		F = f
		G = U
		H = h
		I = i
		J = 5
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	if f < j {
		cU = j
		cV = n
		cW = c
		cX = P
		cY = v
		cZ = w
		c0 = e
		c1 = f
		c2 = x
		c3 = h
		c4 = i
		goto aw
	}
	aT = base.B2i32(j <= 0)
	goto ad
ae:
	if aT != 0 {
		bo = aT
		bp = v
		bq = w
		br = x
		bs = h
		bt = i
		goto ap
	}
	cA = 0
	cB = j
	aU = c + 16
	aV = c + 20
	goto af
ah:
	bk = *(*int32)(unsafe.Add(a, uint32(n+ad)))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if eM&4064 != 0 {
		goto bq
	}
	eN = *(*int32)(unsafe.Add(a, uint32(aV)))
	cE = eN
br:
	*(*int32)(unsafe.Add(a, uint32(cE+ad))) = bk
	aX = base.B2i32(bk == 0)
	ae = bk
	goto ai
bq:
	cE = aU
	goto br
aj:
	if aX != 0 {
		aY = aX
		goto h
	}
	bl = ae & 3
	if bl != 0 {
		aY = bl
		goto h
	}
	bm = bl
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2819(m, c, ae)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		y = j
		z = n
		A = c
		B = bm
		C = ad
		D = ae
		E = e
		F = f
		G = aW
		H = aU
		I = aV
		J = 6
		goto a
	}
	goto am
an:
	cF = ad + 4
	bn = aW - 1
	if bn != 0 {
		cC = aY
		ad = cF
		cD = ae
		aW = bn
		goto ag
	}
	cG = cF
	cH = bn
	goto ao
aq:
	if f <= j {
		am = j
		an = n
		ao = bo
		ap = bp
		aq = bq
		ar = f
		as = br
		at = bs
		au = bt
		goto d
	}
	eT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if eT&4064 != 0 {
		goto bs
	}
	eU = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cI = eU
bt:
	cJ = cI + j<<2
	af = f - j
	if af == 0 {
		goto o
	}
	cK = af & 7
	if cK == 0 {
		goto bu
	}
	bu = cJ
	cL = cK
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = 2
	cM = bu + 4
	cN = cL - 1
	if cN != 0 {
		bu = cM
		cL = cN
		goto bv
	}
	cO = cM
	cP = af & -8
bw:
	if uint32(af) < 8 {
		goto o
	}
	ag = cO
	cQ = cP
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(ag))) = a2
	*(*int64)(unsafe.Add(a, uint32(ag+24))) = a2
	*(*int64)(unsafe.Add(a, uint32(ag+16))) = a2
	cR = 8
	*(*int64)(unsafe.Add(a, uint32(ag+cR))) = a2
	cS = cQ - cR
	if cS != 0 {
		ag = ag + 32
		cQ = cS
		goto bx
	}
o:
	cT = af
	goto ar
bs:
	cI = c + 16
	goto bt
bu:
	cO = cJ
	cP = af
	goto bw
as:
	m.G0 = e + 32
	m.StepsLeft = b
	return 2
at:
	m.StepsLeft = b - 1
	Fn2455(m, c)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		y = av
		z = aw
		A = c
		B = ax
		C = ay
		D = az
		E = e
		F = aA
		G = aB
		H = aC
		I = aD
		J = 7
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	e0 = *(*int32)(unsafe.Add(a, _consts[0]))
	bv = e0
	goto ay
az:
	m.StepsLeft = b - 1
	Fn2345(m, bv, 16800647, 0)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		y = bv
		z = cV
		A = cW
		B = cX
		C = cY
		D = cZ
		E = c0
		F = c1
		G = c2
		H = c3
		I = c4
		J = 8
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, dq, dr, ds, dt, du, x, dv, dw, dx, dy, dz, dA, dB, dC, y int32
	var f, c, b6, b7, V, b8, t, dD, dE, dF, dG, dH, dI, dJ, h, dK int32
	var dL, a7, W, e, g, dM, am, an, ao, dN, b9, dO, ca, dP, dQ, dR int32
	var cb, i, dS, dT, cc, d, dU, dV, a8, ap, dW, cd, dX, dY, C, dZ int32
	var X, ce, cf, cg, a9, z, d0, ba, d1, ch, aq, d2, I, d3, d4, d5 int32
	var d6, d7, D, d8, d9, ea, eb, ec, ed, ee, bb, Y, bc, ci, cj, ar int32
	var as, ef, eg, eh, ei, ej, ek, el, at, em, en, ck, au, av, eo, ep int32
	var aw, eq, cl, cm, er, es, Z, et, cn, ax, eu, co, ev, cp, ew, J int32
	var ex, cq, ey, cr, bd, be, ez, eA, eB, bf, eC, bg, bh, bi, bj, bk int32
	var eD, eE, eF, eG, eH, eI, E, eJ, eK, eL, cs, eM, ct, eN, eO, cu int32
	var ay, bl, eP, cv, cw, u, az, bm, eQ, eR, aA, cx, bn, cy, cz, cA int32
	var cB, cC, K, cD, cE, cF, eS, aB, L, A, eT, eU, eV, eW, aC, eX int32
	var cG, eY, eZ, e0, e1, aD, e2, cH, aa, aE, e3, cI, bo, e4, cJ, aF int32
	var e5, bp, e6, bq, e7, br, cK, e8, cL, bs, cM, e9, fa, bt, fb, bu int32
	var cN, fc, v, aG, fd, cO, fe, ff, fg, fh, fi, cP, fj, fk, aH, cQ int32
	var fl, fm, fn, fo, fp, fq, fr, cR, fs, ft, bv, fu, cS, fv, fw, cT int32
	var fx, fy, fz, fA, fB, fC, fD, cU, fE, fF, fG, cV, fH, F, fI, aI int32
	var fJ, cW, aJ, aK, ab, cX, ac, aL, fK, fL, aM, fM, fN, fO, cY, fP int32
	var aN, fQ, fR, fS, cZ, bw, fT, c0, c1, c2, bx, c3, c4, c5, by, aO int32
	var aP, aQ, aR, aS, fU, fV, fW, aT, fX, fY, fZ, f0, f1, f2, f3, f4 int32
	var bz, f5, f6, f7, f8, f9, ga, gb, gc, c6, gd, ge, gf, gg, gh, gi int32
	var gj, c7, gk, gl, gm, gn, gp, gq, gr, c8, bA, bB, bC, ad, bD, bE int32
	var bF, gs, bG, gt, c9, da, db, gu, bH, dc, bI, bJ, bK, bL, aU, bM int32
	var bN, bO, gv, ae, af, N, ag, ah, ai, aj, ak, gw, gx, gy, dd, aV int32
	var w, aW, aX, aY, aZ, a0, gz, de, al, a1, gA, df, bP, gB, dg, a2 int32
	var gC, bQ, gD, bR, gE, bS, dh, gF, di, bT, dj, gG, gH, bU, gI, bV int32
	var dk, a3, gJ, gK, gL, a4, gM, gN, gO, gP, gQ, gR, gS, gT, bW, gU int32
	var gV, gW, gX, gY, gZ, g0, g1, dl, g2, g3, g4, g5, g6, g7, g8, dm int32
	var g9, ha, hb, hc, hd, he, hf, G, O, P, Q, R, S, T, U, hg int32
	var dn, hh, hi, a5, bX, bY, bZ, b0, b1, b2, b3, hj, hk, hl, b4, hm int32
	var hn, ho, hp, hq, hr, hs, ht, b5, hu, hv, hw, hx, hy, hz, hA, hB int32
	var do, hC, hD, hE, hF, hG, hH, hI, dp, hJ, hK, hL, hM, hN, hO, hP int32
	var j, k, l, n, o, p, q, r, s, hQ, hR, hS, hT, hU, hV, B int32
	var hW, hX, hY int32
	var a6 int64
	H = 0
	dq = m.G1
	if dq == 2 {
		goto q
	}
	y = l0
	f = l1
	c = l2
	b6 = H
	b7 = H
	V = H
	b8 = H
	t = H
r:
	dD = m.G1
	if dD == 2 {
		goto s
	}
	h = H
t:
	dK = m.G1
	if dK == 0 {
		goto u
	}
	W = b6
	e = b7
	g = b8
v:
	dM = m.G1
	if dM == 0 {
		goto w
	}
	an = W
	ao = V
x:
	dN = m.G1
	if ao != 0 {
		goto y
	}
	b9 = 1
z:
	if b9 != 0 {
		goto A
	}
	i = an
B:
	dS = m.G1
	if dS == 0 {
		goto C
	}
	d = ao
D:
	dU = m.G1
	if dU == 0 {
		goto E
	}
	ap = y
F:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(h == 1) != 0 {
		goto G
	}
H:
	dY = m.G1
	if dY == 0 {
		bI = ap
		bJ = f
		bK = c
		bL = i
		aU = e
		bM = d
		bN = g
		bO = t
		goto g
	}
	C = ap
I:
	dZ = m.G1
	if dZ == 0 {
		goto J
	}
	a9 = C
	z = t
K:
	d0 = m.G1
	if d0 == 0 {
		goto L
	}
	ba = a9
M:
	d1 = m.G1
	if d1 == 0 {
		goto N
	}
	aq = ba
O:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(h == 2) != 0 {
		goto P
	}
	ct = aq
Q:
	eN = m.G1
	if eN == 0 {
		goto R
	}
	cu = i
S:
	ay = ct
	bl = cu
T:
	eP = m.G1
	if eP == 0 {
		goto U
	}
	cw = g
V:
	u = ay
	az = bl
	bm = cw
h:
	eQ = m.G1
	if eQ == 0 {
		goto W
	}
	aB = f
	L = az
	A = bm
X:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(h == 3) != 0 {
		goto Y
	}
Z:
	eV = m.G1
	if eV == 0 {
		goto aa
	}
	aC = aB
ab:
	eX = m.G1
	if aC != 0 {
		goto ac
	}
	cG = 1
ad:
	if cG != 0 {
		goto ae
	}
af:
	e0 = m.G1
	if e0 == 0 {
		goto ag
	}
	aD = aC
ah:
	e2 = m.G1
	if e2 == 0 {
		goto ai
	}
	v = aD
	aG = c
aj:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(h == 5) != 0 {
		goto ak
	}
	F = L
al:
	fI = m.G1
	if fI != 0 {
		goto am
	}
	aI = base.B2i32(d <= 0)
an:
	fJ = m.G1
	if fJ == 0 {
		goto ao
	}
	cW = e
	aJ = A
	aK = z
ap:
	ab = u
	cX = aI
	ac = cW
	aL = d
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = m.G1
	if fK == 0 {
		goto ar
	}
	aM = cX
as:
	fM = m.G1
	if fM == 0 {
		goto at
	}
	aN = aM
au:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(h == 6) != 0 {
		goto av
	}
	cZ = aN
aw:
	bw = cZ
ax:
	fT = m.G1
	if fT == 0 {
		goto ay
	}
	c3 = ab
	c4 = ac
	c5 = aL
az:
	by = c3
	aO = bw
	aP = c4
	aQ = c5
	aR = aJ
	aS = aK
aA:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(h == 7) != 0 {
		goto aB
	}
	aT = by
aC:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(h == 8) != 0 {
		goto aD
	}
aE:
	gr = m.G1
	if gr == 0 {
		goto aF
	}
	c8 = aT
	bA = v
	bB = aO
	bC = F
	ad = aP
	bD = aQ
	bE = aR
	bF = aS
aG:
	gs = m.G1
	if gs == 0 {
		goto aH
	}
	dc = c8
aI:
	bI = dc
	bJ = bA
	bK = bB
	bL = bC
	aU = ad
	bM = bD
	bN = bE
	bO = bF
g:
	gv = m.G1
	if gv == 0 {
		goto aJ
	}
	ae = bI
	af = bJ
	N = bK
	ag = bL
	ah = aU
	ai = bM
	aj = bN
	ak = bO
e:
	gw = m.G1
	if base.B2i32(gw == 0)|base.B2i32(h == 9) != 0 {
		goto aK
	}
aL:
	gy = m.G1
	if gy == 0 {
		goto aM
	}
	dd = ae
	aV = af
	w = N
	aW = ag
	aX = ah
	aY = ai
	aZ = aj
	a0 = ak
aN:
	gz = m.G1
	if gz == 0 {
		goto aO
	}
	a3 = dd
aP:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(h == 10) != 0 {
		goto aQ
	}
	a4 = a3
aR:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(h == 11) != 0 {
		goto aS
	}
aT:
	hf = m.G1
	if hf == 0 {
		goto aU
	}
	G = a4
	O = aV
	P = w
	Q = aW
	R = aX
	S = aY
	T = aZ
	U = a0
b:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(h == 12) != 0 {
		goto aV
	}
aW:
	hi = m.G1
	if hi == 0 {
		goto aX
	}
	a5 = G
	bX = O
	bY = P
	bZ = Q
	b0 = R
	b1 = S
	b2 = T
	b3 = U
aY:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(h == 13) != 0 {
		goto aZ
	}
	b4 = a5
a0:
	hm = m.G1
	if base.B2i32(hm == 0)|base.B2i32(h == 14) != 0 {
		goto a1
	}
a2:
	hP = m.G1
	if hP == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 32
	du = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(x)))
	dw = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dy = *(*int32)(unsafe.Add(a, uint32(x)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dA = *(*int32)(unsafe.Add(a, uint32(x)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(x)+28))
	dC = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = dv
	f = dC
	c = dw
	b6 = dx
	b7 = dy
	V = dz
	b8 = dA
	t = dB
	goto r
a:
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = s
	hS = m.G2
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hS))) = hU + 4
	hV = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = r
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY + 32
	m.StepsLeft = b
	return 0
s:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	h = dJ
	goto t
u:
	dL = m.G0
	a7 = dL - 32
	m.G0 = a7
	W = base.B2i32(c == 0)
	e = a7
	g = a7
	goto v
w:
	if W != 0 {
		ae = y
		af = f
		N = c
		ag = W
		ah = e
		ai = V
		aj = g
		ak = t
		goto e
	}
	if c&3 != 0 {
		ae = y
		af = f
		N = c
		ag = W
		ah = e
		ai = V
		aj = g
		ak = t
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if am&2048 != 0 {
		ae = y
		af = f
		N = c
		ag = am
		ah = e
		ai = V
		aj = g
		ak = t
		goto e
	}
	an = am
	ao = base.B2i32(am&16415 != 16389)
	goto x
y:
	b9 = dN
	goto z
A:
	dO = m.G1
	ca = 0
	if base.B2i32(dO == ca)|base.B2i32(h == ca) != 0 {
		goto a4
	}
a5:
	dQ = m.G1
	if dQ != 0 {
		goto a6
	}
	dR = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = dR
a7:
	i = cb
	goto B
a4:
	m.StepsLeft = b - 1
	Fn5918(m, c)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		j = y
		k = f
		l = c
		n = an
		o = e
		p = ao
		q = g
		r = t
		s = 0
		goto a
	}
	goto a5
a6:
	cb = an
	goto a7
C:
	if i&1040384 != 0 {
		goto a8
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cc = dT
a9:
	d = cc
	goto D
a8:
	cc = int32(uint32(i)>>13) & 127
	goto a9
E:
	if y != 0 {
		C = y
		goto I
	}
	dV = base.B2i32(0 < d)
	if 0 < d {
		dd = dV
		aV = f
		w = c
		aW = i
		aX = e
		aY = d
		aZ = g
		a0 = t
		goto aN
	}
	a8 = i & 2048
	if a8 != 0 {
		bI = a8
		bJ = f
		bK = c
		bL = i
		aU = e
		bM = d
		bN = g
		bO = t
		goto g
	}
	ap = a8
	goto F
G:
	m.StepsLeft = b - 1
	Fn6784(m, c)
	a = m.M
	b = m.StepsLeft
	cd = 1
	dX = m.G1
	if dX == cd {
		j = ap
		k = f
		l = c
		n = i
		o = e
		p = d
		q = g
		r = t
		s = cd
		goto a
	}
	goto H
J:
	if 1 < C {
		G = C
		O = f
		P = c
		Q = i
		R = e
		S = d
		T = g
		U = t
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if X == 0 {
		G = C
		O = f
		P = c
		Q = i
		R = e
		S = d
		T = g
		U = X
		goto b
	}
	if X&3 != 0 {
		G = C
		O = f
		P = c
		Q = i
		R = e
		S = d
		T = g
		U = X
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(X)))
	cf = base.B2i32(ce&31 != 8)
	if ce&31 != 8 {
		G = C
		O = f
		P = c
		Q = i
		R = e
		S = d
		T = g
		U = cf
		goto b
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cg
	a9 = base.B2i32(cg < d)
	z = cf
	goto K
L:
	if a9 != 0 {
		ba = base.B2i32(1023 < uint32(d))
		goto M
	}
	u = 0
	az = i
	bm = g
	goto h
N:
	if ba != 0 {
		aq = e + 28
		goto O
	}
	ch = g - (d+15)&-16
	m.G0 = ch
	ay = ch
	bl = i
	goto T
P:
	I = 0
	d3 = m.G1
	if d3 == 2 {
		goto ba
	}
	bb = aq
	Y = d
	bc = I
	ci = I
	cj = I
	ar = I
	as = I
bb:
	ef = m.G1
	if ef == 2 {
		goto bc
	}
	at = I
bd:
	em = m.G1
	if em == 0 {
		goto be
	}
	au = ci
	av = cj
bf:
	eo = m.G1
	if eo == 0 {
		goto bg
	}
	aw = bb
bh:
	eq = m.G1
	cl = 0
	if base.B2i32(eq == cl)|base.B2i32(at == cl) != 0 {
		goto bi
	}
bj:
	es = m.G1
	if es == 0 {
		goto bk
	}
	Z = aw
bl:
	et = m.G1
	if et == 0 {
		goto bm
	}
	ax = au
bn:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(at == 1) != 0 {
		goto bo
	}
	J = ax
bp:
	ex = m.G1
	if ex == 0 {
		goto bq
	}
	bd = ar
	be = as
br:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(at == 2) != 0 {
		goto bs
	}
	bf = Z
bt:
	eC = m.G1
	if eC == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eM = m.G1
	if eM == 1 {
		j = aq
		k = f
		l = c
		n = i
		o = e
		p = d
		q = g
		r = z
		s = 2
		goto a
	}
	ct = cs
	goto Q
ba:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 28
	d7 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(D)))
	d9 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ea = *(*int32)(unsafe.Add(a, uint32(D)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(D)+16))
	ec = *(*int32)(unsafe.Add(a, uint32(D)+20))
	ed = *(*int32)(unsafe.Add(a, uint32(D)+24))
	ee = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bb = d8
	Y = ee
	bc = d9
	ci = ea
	cj = eb
	ar = ec
	as = ed
	goto bb
f:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = bk
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bg
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bh
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = av
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = bi
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = bj
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 28
	cs = 0
	goto i
bc:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	at = el
	goto bd
be:
	en = m.G0
	ck = en - 16
	m.G0 = ck
	au = base.B2i32(0 <= Y)
	av = ck
	goto bf
bg:
	if au != 0 {
		Z = bb
		goto bl
	}
	ep = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = ep
	goto bh
bi:
	cm = 0
	m.StepsLeft = b - 1
	Fn2345(m, aw, 16936162, cm)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		bg = aw
		bh = au
		bi = ar
		bj = as
		bk = cm
		goto f
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	cn = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = cn
	ax = cn
	goto bn
bo:
	co = 0
	m.StepsLeft = b - 1
	ev = Fn2811(m, ax, co, 32794, 1610612736, co, 16)
	a = m.M
	b = m.StepsLeft
	cp = 1
	ew = m.G1
	if ew == cp {
		bg = Z
		bh = ax
		bi = ar
		bj = as
		bk = cp
		goto f
	}
	J = ev
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn2821(m)
	a = m.M
	b = m.StepsLeft
	cq = J + 12
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(ey)
	cr = J + 4
	*(*int64)(unsafe.Add(a, uint32(cr))) = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = J
	bd = cq
	be = cr
	goto br
bs:
	m.StepsLeft = b - 1
	eA = Fn2944(m, Y)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		bg = Z
		bh = J
		bi = bd
		bj = be
		bk = 2
		goto f
	}
	bf = eA
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(J+8))) = Y
	*(*int32)(unsafe.Add(a, uint32(be))) = bf
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(bc)
	m.G0 = av + 16
	cs = bf
	goto i
R:
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	cu = eO
	goto S
U:
	cv = base.B2i32(d == 0)
	if d == 0 {
		u = ay
		az = bl
		bm = cv
		goto h
	}
	base.MemoryFill(m, ay, int32(0), d)
	cw = cv
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	if az&1040384 != 0 {
		goto bv
	}
	eR = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aA = eR
bw:
	if d == 0 {
		goto j
	}
	cx = d & 7
	if cx == 0 {
		goto bx
	}
	bn = aA
	cy = cx
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = 2
	cz = bn + 4
	cA = cy - 1
	if cA != 0 {
		bn = cz
		cy = cA
		goto by
	}
	cB = cz
	cC = d & -8
bz:
	if uint32(d) < 8 {
		goto j
	}
	K = cB
	cD = cC
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 8589934594
	*(*int64)(unsafe.Add(a, uint32(K))) = a6
	*(*int64)(unsafe.Add(a, uint32(K+24))) = a6
	*(*int64)(unsafe.Add(a, uint32(K+16))) = a6
	cE = 8
	*(*int64)(unsafe.Add(a, uint32(K+cE))) = a6
	cF = cD - cE
	if cF != 0 {
		K = K + 32
		cD = cF
		goto bA
	}
j:
	eS = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = eS
	L = aA
	A = e + 12
	goto X
bv:
	aA = c + 16
	goto bw
bx:
	cB = aA
	cC = d
	goto bz
Y:
	m.StepsLeft = b - 1
	Fn3086(m, aB, 3690, A)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		j = u
		k = aB
		l = c
		n = L
		o = e
		p = d
		q = A
		r = z
		s = 3
		goto a
	}
	goto Z
aa:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aC = eW & 8
	goto ab
ac:
	cG = eX
	goto ad
ae:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(h == 4) != 0 {
		goto bB
	}
bC:
	goto af
bB:
	m.StepsLeft = b - 1
	Fn6784(m, c)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		j = u
		k = aC
		l = c
		n = L
		o = e
		p = d
		q = A
		r = z
		s = 4
		goto a
	}
	goto bC
ag:
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aD = base.B2i32(e1 <= 0)
	goto ah
ai:
	if aD != 0 {
		c8 = u
		bA = aD
		bB = c
		bC = L
		ad = e
		bD = d
		bE = A
		bF = z
		goto aG
	}
	if c == 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	aa = c + 4
c:
	aE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aE == 0 {
		goto bD
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	if e3&8220 != 0 {
		goto bE
	}
	cJ = aE
bF:
	aF = cJ
bG:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(aF+94))))
	if e5&32 == 0 {
		goto bH
	}
	br = aF
bI:
	cK = 2
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(br)+2)))
	if e8&1 != 0 {
		goto bJ
	}
	cL = 96
bK:
	bs = *(*int32)(unsafe.Add(a, uint32(br+cL)))
	if bs == 2 {
		bu = cK
		goto l
	}
	cM = bs + 20
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(bs+16))))
	if e9&1 == 0 {
		goto bL
	}
	bt = cM
bM:
	if bt == 0 {
		bu = cK
		goto l
	}
	fb = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = fb
l:
	cN = bu
bN:
	fc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	v = cN
	aG = fc
	goto aj
k:
	switch c {
	case 0:
		aa = 18652948
		goto c
	default:
	case 2:
		goto bO
	case 6:
		goto bP
	}
	if c&1 != 0 {
		goto bQ
	}
	cH = 18654428
bR:
	aa = cH
	goto c
bP:
	aa = 18652944
	goto c
bO:
	aa = 18652940
	goto c
bQ:
	cH = 18652876
	goto bR
bD:
	aF = 0
	goto bG
bE:
	cI = aE
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(cI+20)))
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	if e4&8220 != 0 {
		cI = bo
		goto bS
	}
	cJ = bo
	goto bF
bH:
	bp = aF
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if e6&8223 != 8194 {
		goto bU
	}
	m.StepsLeft = b - 1
	bq = Fn4409(m, bp)
	a = m.M
	b = m.StepsLeft
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(bq+94))))
	if e7&32 == 0 {
		bp = bq
		goto bT
	}
	br = bq
	goto bI
bU:
	cN = 2
	goto bN
bJ:
	cL = 104
	goto bK
bL:
	fa = *(*int32)(unsafe.Add(a, uint32(cM)))
	bt = fa
	goto bM
ak:
	cO = 0
	fe = m.G1
	if fe == 2 {
		goto bV
	}
	aH = aG
	cQ = cO
bW:
	fl = m.G1
	if fl == 2 {
		goto bX
	}
	cR = cO
bY:
	fs = m.G1
	if fs == 0 {
		goto bZ
	}
	bv = cQ
b0:
	fu = m.G1
	cS = 0
	if base.B2i32(fu == cS)|base.B2i32(cR == cS) != 0 {
		goto b1
	}
	cT = aH
b2:
	fx = m.G1
	if fx == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fH = m.G1
	if fH == 1 {
		j = u
		k = v
		l = aG
		n = L
		o = e
		p = d
		q = A
		r = z
		s = 5
		goto a
	}
	F = cV
	goto al
bV:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 8
	fi = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(cP)))
	fk = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	aH = fj
	cQ = fk
	goto bW
b4:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = aH
	*(*int32)(unsafe.Add(a, uint32(cU)+4)) = bv
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 8
	cV = 0
	goto m
bX:
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo - 4
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	cR = fr
	goto bY
bZ:
	ft = *(*int32)(unsafe.Add(a, _consts[22]))
	bv = ft
	goto b0
b1:
	m.StepsLeft = b - 1
	fv = Fn1414(m, bv, aH)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		goto b4
	}
	cT = fv
	goto b2
b3:
	cV = cT
	goto m
am:
	aI = aG
	goto an
ao:
	if aI != 0 {
		by = u
		aO = aI
		aP = e
		aQ = d
		aR = A
		aS = z
		goto aA
	}
	cW = 0
	aJ = v + 12
	aK = v + 20
	goto ap
ar:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aM = fL
	goto as
at:
	if aM != 0 {
		bw = aM
		goto ax
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if fN&32 != 0 {
		goto b5
	}
	fO = *(*int32)(unsafe.Add(a, uint32(aK)))
	cY = fO
b6:
	fP = *(*int32)(unsafe.Add(a, uint32(cY+ac)))
	aN = fP
	goto au
b5:
	cY = aJ
	goto b6
av:
	m.StepsLeft = b - 1
	fR = Fn1428(m, F, aN)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		j = ab
		k = v
		l = aN
		n = F
		o = ac
		p = aL
		q = aJ
		r = aK
		s = 6
		goto a
	}
	cZ = fR
	goto aw
ay:
	c0 = ac + 4
	c1 = 1
	c2 = ab + c1
	bx = aL - c1
	if bx != 0 {
		ab = c2
		cX = bw
		ac = c0
		aL = bx
		goto aq
	}
	c3 = c2
	c4 = c0
	c5 = bx
	goto az
aB:
	m.StepsLeft = b - 1
	fV = Fn1827(m, 16844480, F)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		j = by
		k = v
		l = aO
		n = F
		o = aP
		p = aQ
		q = aR
		r = aS
		s = 7
		goto a
	}
	aT = fV
	goto aC
aD:
	fY = m.G1
	if fY == 2 {
		goto b7
	}
	bz = aT
b8:
	f5 = m.G1
	f6 = m.G1
	if f6 == 2 {
		goto b9
	}
	c6 = 0
ca:
	if base.B2i32(f5 == 0)|base.B2i32(c6 == 0) != 0 {
		goto cb
	}
cc:
	ge = m.G1
	if ge == 0 {
		goto cd
	}
ce:
	gq = m.G1
	if gq == 1 {
		j = aT
		k = v
		l = aO
		n = F
		o = aP
		p = aQ
		q = aR
		r = aS
		s = 8
		goto a
	}
	goto aE
b7:
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 - 4
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	bz = f4
	goto b8
cf:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = 0
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	c7 = 4
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + c7
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = bz
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + c7
	goto ce
b9:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	c6 = gc
	goto ca
cb:
	m.StepsLeft = b - 1
	Fn2486(m, bz, 6, 10)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		goto cf
	}
	goto cc
cd:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	bG = ad + 28
	gt = *(*int32)(unsafe.Add(a, uint32(bG)))
	if gt == 0 {
		goto n
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bG)))
	da = 0
	*(*int32)(unsafe.Add(a, uint32(bG))) = da
	if c9 == da {
		goto n
	}
	db = c9 + 4
	gu = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int64)(unsafe.Add(a, uint32(db))) = 0
	m.StepsLeft = b - 1
	Fn2967(m, gu)
	a = m.M
	b = m.StepsLeft
n:
	bH = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if bH != 0 {
		a5 = bH
		bX = bA
		bY = bB
		bZ = bC
		b0 = ad
		b1 = bD
		b2 = bE
		b3 = bF
		goto aY
	}
	dc = bH
	goto aI
aJ:
	m.G0 = aU + 32
	m.StepsLeft = b
	return 2
aK:
	m.StepsLeft = b - 1
	Fn2455(m, N)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		j = ae
		k = af
		l = N
		n = ag
		o = ah
		p = ai
		q = aj
		r = ak
		s = 9
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	if w == 0 {
		goto o
	}
	if w&3 != 0 {
		goto o
	}
	al = w + 4
d:
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if a1 == 0 {
		goto cg
	}
	gA = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	if gA&8220 != 0 {
		goto ch
	}
	dg = a1
ci:
	a2 = dg
cj:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(a2+94))))
	if gC&32 == 0 {
		goto ck
	}
	bS = a2
cl:
	dh = 2
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+2)))
	if gF&1 != 0 {
		goto cm
	}
	di = 96
cn:
	bT = *(*int32)(unsafe.Add(a, uint32(bS+di)))
	if bT == 2 {
		bV = dh
		goto p
	}
	dj = bT + 20
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(bT+16))))
	if gG&1 == 0 {
		goto co
	}
	bU = dj
cp:
	if bU == 0 {
		bV = dh
		goto p
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = gI
p:
	dk = bV
cq:
	a3 = dk
	goto aP
o:
	switch w {
	case 0:
		al = 18652948
		goto d
	default:
	case 2:
		goto cr
	case 6:
		goto cs
	}
	if w&1 != 0 {
		goto ct
	}
	de = 18654428
cu:
	al = de
	goto d
cs:
	al = 18652944
	goto d
cr:
	al = 18652940
	goto d
ct:
	de = 18652876
	goto cu
cg:
	a2 = 0
	goto cj
ch:
	df = a1
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(df+20)))
	gB = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	if gB&8220 != 0 {
		df = bP
		goto cv
	}
	dg = bP
	goto ci
ck:
	bQ = a2
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if gD&8223 != 8194 {
		goto cx
	}
	m.StepsLeft = b - 1
	bR = Fn4409(m, bQ)
	a = m.M
	b = m.StepsLeft
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(bR+94))))
	if gE&32 == 0 {
		bQ = bR
		goto cw
	}
	bS = bR
	goto cl
cx:
	dk = 2
	goto cq
cm:
	di = 104
	goto cn
co:
	gH = *(*int32)(unsafe.Add(a, uint32(dj)))
	bU = gH
	goto cp
aQ:
	m.StepsLeft = b - 1
	gK = Fn1827(m, 16844480, a3)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		j = a3
		k = aV
		l = w
		n = aW
		o = aX
		p = aY
		q = aZ
		r = a0
		s = 10
		goto a
	}
	a4 = gK
	goto aR
aS:
	gN = m.G1
	if gN == 2 {
		goto cy
	}
	bW = a4
cz:
	gU = m.G1
	gV = m.G1
	if gV == 2 {
		goto cA
	}
	dl = 0
cB:
	if base.B2i32(gU == 0)|base.B2i32(dl == 0) != 0 {
		goto cC
	}
cD:
	g3 = m.G1
	if g3 == 0 {
		goto cE
	}
cF:
	he = m.G1
	if he == 1 {
		j = a4
		k = aV
		l = w
		n = aW
		o = aX
		p = aY
		q = aZ
		r = a0
		s = 11
		goto a
	}
	goto aT
cy:
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ - 4
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	bW = gT
	goto cz
cG:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = 0
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	dm = 4
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + dm
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = bW
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + dm
	goto cF
cA:
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY - 4
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	dl = g1
	goto cB
cC:
	m.StepsLeft = b - 1
	Fn2486(m, bW, 6, 10)
	a = m.M
	b = m.StepsLeft
	g2 = m.G1
	if g2 == 1 {
		goto cG
	}
	goto cD
cE:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	dn = 0
	m.StepsLeft = b - 1
	Fn6954(m, G, dn, dn)
	a = m.M
	b = m.StepsLeft
	hh = m.G1
	if hh == 1 {
		j = G
		k = O
		l = P
		n = Q
		o = R
		p = S
		q = T
		r = U
		s = 12
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	m.StepsLeft = b - 1
	hk = Fn1827(m, 16825688, a5)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		j = a5
		k = bX
		l = bY
		n = bZ
		o = b0
		p = b1
		q = b2
		r = b3
		s = 13
		goto a
	}
	b4 = hk
	goto a0
a1:
	hn = m.G1
	if hn == 2 {
		goto cH
	}
	b5 = b4
cI:
	hu = m.G1
	hv = m.G1
	if hv == 2 {
		goto cJ
	}
	do = 0
cK:
	if base.B2i32(hu == 0)|base.B2i32(do == 0) != 0 {
		goto cL
	}
cM:
	hD = m.G1
	if hD == 0 {
		goto cN
	}
cO:
	hO = m.G1
	if hO == 1 {
		j = b4
		k = bX
		l = bY
		n = bZ
		o = b0
		p = b1
		q = b2
		r = b3
		s = 14
		goto a
	}
	goto a2
cH:
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq - 4
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	b5 = ht
	goto cI
cP:
	hE = m.G2
	hF = *(*int32)(unsafe.Add(a, uint32(hE)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = 0
	hG = m.G2
	hH = m.G2
	hI = *(*int32)(unsafe.Add(a, uint32(hH)))
	dp = 4
	*(*int32)(unsafe.Add(a, uint32(hG))) = hI + dp
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = b5
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + dp
	goto cO
cJ:
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy - 4
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	do = hB
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn2486(m, b5, 6, 10)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		goto cP
	}
	goto cM
cN:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6632(m *base.Module, l0 int32, l1 int32) int32 {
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
	if ap == 18008752 {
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
	Fn2371(m, aa, 18008752)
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
	Fn2372(m, y, 16859712)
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
	d1 = *(*int32)(unsafe.Add(a, _consts[27]))
	m.StepsLeft = b - 1
	d2 = Fn4410(m, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y))) = d2
	a1 = d1
	goto bo
bp:
	m.StepsLeft = b - 1
	Fn2345(m, a1, 16958983, Y)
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
	ek = Fn6568(m, c)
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
	eo = Fn6585(m, c)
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
	es = Fn6586(m, c)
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
	b4 = *(*int32)(unsafe.Add(a, _consts[70]))
	ey = base.B2i32(z == b4)
	if z == b4 {
		aw = ey
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[71]))
	b6 = base.B2i32(z == b5)
	if z == b5 {
		aw = b6
		goto d
	}
	ba = b6
	goto U
V:
	m.StepsLeft = b - 1
	eA = Fn6647(m, z, c)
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
	eG = Fn6568(m, c)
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
	eK = Fn6585(m, c)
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
	eO = Fn6586(m, c)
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
	fa = Fn4447(m, J, 5, 16845851, 3377)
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
	fH = Fn1919(m, aA)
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
	fK = *(*int32)(unsafe.Add(a, _consts[15]))
	if fK <= cp {
		bk = 0
		goto m
	}
	fL = *(*int32)(unsafe.Add(a, uint32(cp<<4)+uint32(_consts[16])))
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
	gk = Fn5886(m, bm, ah, bm)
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
	gV = Fn1919(m, aC)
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
	gY = *(*int32)(unsafe.Add(a, _consts[15]))
	if gY <= cG {
		bp = 0
		goto p
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(cG<<4)+uint32(_consts[16])))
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
	ak = 16844740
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
	hv = Fn7081(m)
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
	hz = Fn7181(m, aE)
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
	hE = Fn2352(m, 0, aF, aG, ak, Q)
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
	hH = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = bs
	hI = *(*int32)(unsafe.Add(a, _consts[73]))
	bt = hH
	bu = hI
	bv = E + 12
	goto cD
cE:
	cP = 1
	m.StepsLeft = b - 1
	hK = Fn7065(m, bt, bu, cP, bv)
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
	ig = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	ih = Fn1915(m, bC)
	a = m.M
	b = m.StepsLeft
	bD = ih
	bE = ig
	goto cL
cM:
	m.StepsLeft = b - 1
	ij = Fn5906(m, bE, aJ, bB, bD)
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
	iA = Fn6652(m, A, v, B, c, S, R, aL)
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
	Fn5932(m, aM, u)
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
	Fn2345(m, aU, 16847012, 0)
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
	Fn2345(m, bI, 16959401, t)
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
func Fn6846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var F, bE, bF, bG, bH, bI, u, bJ, bK, bL, bM, bN, d, n, o, p int32
	var aX, bO, bP, bQ, bR, bS, bT, bU, e, bV, bW, aY, b, ai, bX, aZ int32
	var a0, a1, bY, G, a2, aj, H, q, bZ, I, b0, a3, a4, b1, b2, b3 int32
	var b4, b5, J, b6, b7, b8, b9, ak, al, K, a5, ca, cb, cc, cd, ce int32
	var cf, cg, a6, ch, ci, v, am, an, cj, a7, ao, ck, cl, a8, cm, cn int32
	var co, cp, cq, cr, cs, L, ct, cu, cv, a9, cw, ba, cx, w, cy, N int32
	var cz, cA, bb, cB, bc, cC, l, ap, aq, cD, ar, cE, cF, as, bd, be int32
	var at, O, r, cG, P, cH, bf, cI, cJ, cK, cL, cM, au, cN, cO, cP int32
	var x, av, bg, cQ, cR, cS, cT, cU, cV, cW, aw, cX, cY, s, ax, ay int32
	var cZ, bh, c0, c1, az, c2, aA, c3, c4, aB, c5, bi, c6, c7, c8, bj int32
	var bk, c9, da, db, dc, dd, de, aC, df, dg, dh, di, dj, y, dk, Q int32
	var dl, dm, dn, bl, do, R, S, T, dp, dq, dr, j, ds, aD, aE, bm int32
	var dt, aF, z, U, t, du, V, dv, bn, dw, dx, dy, dz, dA, W, dB int32
	var dC, dD, dE, aG, aH, X, bo, dF, dG, dH, dI, dJ, dK, dL, bp, dM int32
	var dN, A, aI, aJ, dO, bq, aK, dP, dQ, br, dR, dS, dT, dU, dV, dW int32
	var dX, Y, dY, dZ, d0, bs, d1, bt, d2, aL, aM, d3, Z, d4, d5, d6 int32
	var bu, d7, aa, ab, ac, d8, d9, ea, k, eb, aN, aO, bv, ec, aP, B int32
	var ad, C, ed, ae, ee, bw, ef, eg, eh, ei, ej, af, ek, el, em, en int32
	var aQ, aR, ag, bx, eo, ep, eq, er, es, et, eu, by, ev, ew, D, aS int32
	var aT, ex, bz, aU, ey, ez, bA, eA, eB, eC, eD, eE, eF, eG, ah, eH int32
	var eI, eJ, bB, eK, bC, eL, aV, bD, eM, aW, eN, eO, eP, eQ, f, g int32
	var h, i, eR, eS, eT, eU, eV, eW, E, eX, eY, eZ int32
	_ = eO
	F = 0
	bE = m.G1
	if bE == 2 {
		goto j
	}
	d = l0
	n = l1
	o = l2
	p = l3
	aX = F
k:
	bO = m.G1
	if bO == 2 {
		goto l
	}
	e = F
m:
	bV = m.G1
	if bV == 0 {
		goto n
	}
	b = aX
	ai = F
o:
	bX = m.G1
	if bX == 0 {
		goto p
	}
	a0 = F
	a1 = ai
q:
	bY = m.G1
	if bY == 0 {
		goto r
	}
	aj = d
	H = n
	q = p
s:
	bZ = m.G1
	if bZ == 0 {
		goto t
	}
	I = aj
u:
	b0 = m.G1
	a3 = 0
	if base.B2i32(b0 == a3)|base.B2i32(e == a3) != 0 {
		goto v
	}
	ba = I
w:
	cx = m.G1
	if cx == 0 {
		goto a
	}
	w = ba
x:
	cy = m.G1
	if cy == 0 {
		goto y
	}
	N = H
z:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	bc = w
B:
	cC = m.G1
	if cC == 0 {
		goto a
	}
	l = bc
	ap = N
	aq = q
C:
	cD = m.G1
	if cD == 0 {
		goto D
	}
	at = l
	O = ap
	r = aq
E:
	cG = m.G1
	if cG == 0 {
		goto F
	}
	P = at
G:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
I:
	dj = m.G1
	if dj == 0 {
		goto a
	}
	y = P
J:
	dk = m.G1
	if dk == 0 {
		goto K
	}
	Q = O
L:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 3) != 0 {
		goto M
	}
	bl = y
N:
	do = m.G1
	if do == 0 {
		goto a
	}
	R = bl
	S = Q
	T = r
O:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 4) != 0 {
		goto P
	}
	j = R
Q:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	z = j
	U = S
	t = T
S:
	du = m.G1
	if du == 0 {
		goto T
	}
	V = U
U:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(e == 5) != 0 {
		goto V
	}
	bt = z
W:
	d2 = m.G1
	if d2 == 0 {
		goto a
	}
	aL = bt
	aM = V
X:
	d3 = m.G1
	if d3 == 0 {
		goto Y
	}
	Z = aL
Z:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
	bu = Z
ab:
	d7 = m.G1
	if d7 == 0 {
		goto a
	}
	aa = bu
	ab = aM
	ac = t
ac:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
	k = aa
ae:
	eb = m.G1
	if eb == 0 {
		goto af
	}
	B = k
	ad = ab
	C = ac
ag:
	ed = m.G1
	if ed == 0 {
		goto ah
	}
	ae = ad
ai:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(e == 8) != 0 {
		goto aj
	}
	bC = B
ak:
	eL = m.G1
	if eL == 0 {
		goto a
	}
	aV = bC
	bD = ae
al:
	eM = m.G1
	if eM == 0 {
		goto am
	}
	aW = aV
an:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 9) != 0 {
		goto ao
	}
a:
	eQ = m.G1
	if eQ == 0 {
		goto ap
	}
aq:
	m.StepsLeft = c
	return
j:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 20
	bI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	bK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d = bJ
	n = bK
	o = bL
	p = bM
	aX = bN
	goto k
b:
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = i
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV + 4
	eW = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(E))) = f
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = b
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 20
	m.StepsLeft = c
	return
l:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	e = bU
	goto m
n:
	bW = m.G0
	aY = bW - 32
	m.G0 = aY
	b = aY
	ai = base.B2i32(d == 0)
	goto o
p:
	if ai != 0 {
		goto a
	}
	if d&3 != 0 {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	a0 = aZ&31 - 1
	a1 = aZ
	goto q
r:
	switch a0 {
	case 0:
		l = d
		ap = n
		aq = p
		goto C
	case 1, 2:
		R = d
		S = n
		T = p
		goto O
	default:
		aa = d
		ab = n
		ac = p
		goto ac
	case 25:
	}
	if a1&127007 != 53274 {
		goto a
	}
	G = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(G)
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	a2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aj = a2
	H = base.B2i32(a2&67108864 == G)
	q = d + 12
	goto s
t:
	if H != 0 {
		w = aj
		goto x
	}
	I = b + 4
	goto u
v:
	a4 = 0
	b1 = m.G1
	if b1 == 2 {
		goto ar
	}
	ak = q
	al = 3982
	K = I
	a5 = a4
as:
	ca = m.G1
	if ca == 2 {
		goto at
	}
	a6 = a4
au:
	ch = m.G1
	if ch == 0 {
		goto av
	}
	am = al
	an = a5
aw:
	cj = m.G1
	a7 = 0
	if base.B2i32(cj == a7)|base.B2i32(a6 == a7) != 0 {
		goto ax
	}
	a8 = K
ay:
	cm = m.G1
	if cm == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cw = m.G1
	if cw == 1 {
		f = I
		g = H
		h = q
		i = 0
		goto b
	}
	ba = a9
	goto w
ar:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 16
	b5 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	b7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ak = b6
	al = b7
	K = b8
	a5 = b9
	goto as
aA:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ao
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ak
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = an
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	a9 = 0
	goto e
at:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	a6 = cg
	goto au
av:
	ci = m.G0
	v = ci - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = al
	am = v + 8
	an = v
	goto aw
ax:
	ao = 0
	m.StepsLeft = c - 1
	ck = Fn5833(m, ak, 3470, ao, am, ao)
	a = m.M
	c = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto aA
	}
	a8 = ck
	goto ay
az:
	m.G0 = an + 16
	a9 = a8
	goto e
y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	N = b + 4
	goto z
A:
	m.StepsLeft = c - 1
	cA = Fn5766(m, w, 3983, N)
	a = m.M
	c = m.StepsLeft
	bb = 1
	cB = m.G1
	if cB == bb {
		f = w
		g = N
		h = q
		i = bb
		goto b
	}
	bc = cA
	goto B
D:
	ar = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(ar)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(aq)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l+11))))
	if cE&96 != 0 {
		goto aB
	}
	as = l
aC:
	if as != 0 {
		goto aD
	}
	bd = 0
aE:
	be = *(*int32)(unsafe.Add(a, uint32(l+8)))
	at = be
	O = base.B2i32(be&67108864 == 0)
	r = bd
	goto E
aB:
	cF = *(*int32)(unsafe.Add(a, uint32(l+12)))
	as = cF
	goto aC
aD:
	bd = as + 12
	goto aE
F:
	if O != 0 {
		y = at
		goto J
	}
	P = b + 4
	goto G
H:
	bf = 0
	cI = m.G1
	if cI == 2 {
		goto aF
	}
	x = r
	av = 3982
	bg = bf
aG:
	cQ = m.G1
	if cQ == 2 {
		goto aH
	}
	aw = bf
aI:
	cX = m.G1
	if cX == 0 {
		goto aJ
	}
	ax = av
	ay = bg
aK:
	cZ = m.G1
	bh = 0
	if base.B2i32(cZ == bh)|base.B2i32(aw == bh) != 0 {
		goto aL
	}
	az = x
aM:
	c2 = m.G1
	if c2 != 0 {
		goto aN
	}
	aA = base.B2i32(az == 0)
aO:
	c3 = m.G1
	if c3 == 0 {
		goto aP
	}
	aB = aA
aQ:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(aw == 1) != 0 {
		goto aR
	}
aS:
	c7 = m.G1
	if c7 == 0 {
		goto aT
	}
aU:
	c8 = m.G1
	if c8 == 0 {
		goto aV
	}
f:
	di = m.G1
	if di == 1 {
		f = P
		g = O
		h = r
		i = 2
		goto b
	}
	goto I
aF:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 12
	cM = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(au)))
	cO = *(*int32)(unsafe.Add(a, uint32(au)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(au)+8))
	x = cN
	av = cO
	bg = cP
	goto aG
g:
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(da))) = bk
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 4
	de = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bj
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = ay
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 12
	goto f
aH:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aw = cW
	goto aI
aJ:
	cY = m.G0
	s = cY - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = x
	ax = s + 4
	ay = s
	goto aK
aL:
	m.StepsLeft = c - 1
	c0 = Fn5836(m, x, 1928, ax)
	a = m.M
	c = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		bj = x
		bk = 0
		goto g
	}
	az = c0
	goto aM
aN:
	aA = az
	goto aO
aP:
	if aA != 0 {
		goto aU
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[49]))
	aB = c4
	goto aQ
aR:
	m.StepsLeft = c - 1
	Fn2345(m, aB, 16828986, 0)
	a = m.M
	c = m.StepsLeft
	bi = 1
	c6 = m.G1
	if c6 == bi {
		bj = aB
		bk = bi
		goto g
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.G0 = ay + 16
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	Q = b + 4
	goto L
M:
	m.StepsLeft = c - 1
	dm = Fn5766(m, y, 3983, Q)
	a = m.M
	c = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		f = y
		g = Q
		h = r
		i = 3
		goto b
	}
	bl = dm
	goto N
P:
	m.StepsLeft = c - 1
	dq = Fn6831(m, R)
	a = m.M
	c = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		f = R
		g = S
		h = T
		i = 4
		goto b
	}
	j = dq
	goto Q
R:
	if j == 0 {
		goto a
	}
	aD = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(aD)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	if j&3 != 0 {
		goto c
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if aE&31 != 26 {
		goto c
	}
	if aE&127002 == 53274 {
		goto c
	}
	if aE&131072 != 0 {
		goto aW
	}
	bm = 1610612736
aX:
	aF = bm
aY:
	z = j + 12
	U = base.B2i32(aF&67108864 == 0)
	t = aF
	goto S
c:
	dt = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aF = dt
	goto aY
aW:
	bm = 1879048193
	goto aX
T:
	if U != 0 {
		aL = z
		aM = U
		goto X
	}
	V = b + 4
	goto U
V:
	bn = 0
	dw = m.G1
	if dw == 2 {
		goto aZ
	}
	aG = z
	aH = 3982
	X = V
	bo = bn
a0:
	dF = m.G1
	if dF == 2 {
		goto a1
	}
	bp = bn
a2:
	dM = m.G1
	if dM == 0 {
		goto a3
	}
	aI = aH
	aJ = bo
a4:
	dO = m.G1
	bq = 0
	if base.B2i32(dO == bq)|base.B2i32(bp == bq) != 0 {
		goto a5
	}
	br = X
a6:
	dR = m.G1
	if dR == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d1 = m.G1
	if d1 == 1 {
		f = z
		g = V
		h = t
		i = 5
		goto b
	}
	bt = bs
	goto W
aZ:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 16
	dA = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(W)))
	dC = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aG = dB
	aH = dC
	X = dD
	bo = dE
	goto a0
a8:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = aK
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aJ
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	bs = 0
	goto h
a1:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bp = dL
	goto a2
a3:
	dN = m.G0
	A = dN - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aH
	aI = A + 8
	aJ = A
	goto a4
a5:
	aK = 0
	m.StepsLeft = c - 1
	dP = Fn5833(m, aG, 3470, aK, aI, aK)
	a = m.M
	c = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto a8
	}
	br = dP
	goto a6
a7:
	m.G0 = aJ + 16
	bs = br
	goto h
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL
	Z = b + 4
	goto Z
aa:
	m.StepsLeft = c - 1
	d5 = Fn5766(m, t, 3983, Z)
	a = m.M
	c = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		f = Z
		g = aM
		h = t
		i = 6
		goto b
	}
	bu = d5
	goto ab
ad:
	m.StepsLeft = c - 1
	d9 = Fn6831(m, aa)
	a = m.M
	c = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		f = aa
		g = ab
		h = ac
		i = 7
		goto b
	}
	k = d9
	goto ae
af:
	if k == 0 {
		goto a
	}
	aN = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+29)) = uint16(aN)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	if k&3 != 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if aO&31 != 26 {
		goto d
	}
	if aO&127002 == 53274 {
		goto d
	}
	if aO&131072 != 0 {
		goto a9
	}
	bv = 1610612736
ba:
	aP = bv
bb:
	B = k + 12
	ad = base.B2i32(aP&67108864 == 0)
	C = aP
	goto ag
d:
	ec = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aP = ec
	goto bb
a9:
	bv = 1879048193
	goto ba
ah:
	if ad != 0 {
		aV = B
		bD = ad
		goto al
	}
	ae = b + 4
	goto ai
aj:
	bw = 0
	ef = m.G1
	if ef == 2 {
		goto bc
	}
	aQ = B
	aR = 3982
	ag = ae
	bx = bw
bd:
	eo = m.G1
	if eo == 2 {
		goto be
	}
	by = bw
bf:
	ev = m.G1
	if ev == 0 {
		goto bg
	}
	aS = aR
	aT = bx
bh:
	ex = m.G1
	bz = 0
	if base.B2i32(ex == bz)|base.B2i32(by == bz) != 0 {
		goto bi
	}
	bA = ag
bj:
	eA = m.G1
	if eA == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eK = m.G1
	if eK == 1 {
		f = B
		g = ae
		h = C
		i = 8
		goto b
	}
	bC = bB
	goto ak
bc:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 16
	ej = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ej)))
	ek = *(*int32)(unsafe.Add(a, uint32(af)))
	el = *(*int32)(unsafe.Add(a, uint32(af)+4))
	em = *(*int32)(unsafe.Add(a, uint32(af)+8))
	en = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aQ = ek
	aR = el
	ag = em
	bx = en
	goto bd
bl:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = aU
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aQ
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aT
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 16
	bB = 0
	goto i
be:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	by = eu
	goto bf
bg:
	ew = m.G0
	D = ew - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aR
	aS = D + 8
	aT = D
	goto bh
bi:
	aU = 0
	m.StepsLeft = c - 1
	ey = Fn5833(m, aQ, 3470, aU, aS, aU)
	a = m.M
	c = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto bl
	}
	bA = ey
	goto bj
bk:
	m.G0 = aT + 16
	bB = bA
	goto i
am:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV
	aW = b + 4
	goto an
ao:
	m.StepsLeft = c - 1
	eO = Fn5766(m, C, 3983, aW)
	a = m.M
	c = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		f = aW
		g = bD
		h = C
		i = 9
		goto b
	}
	goto a
ap:
	m.G0 = b + 32
	goto aq
}
func Fn6896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	fn = Fn6901(m, u, G, au)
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
	cE = *(*int32)(unsafe.Add(a, _consts[51]))
	fr = base.B2i32(cE == u)
	if cE == u {
		bA = u
		goto c
	}
	cF = fr
	goto be
T:
	m.StepsLeft = b - 1
	fu = Fn6875(m, u, G)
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
	N = 18011624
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
	Fn2371(m, aB, N)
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
	Fn2372(m, B, bI)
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
	P = 18011688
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
	Fn2371(m, aJ, P)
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
	Fn2372(m, C, bL)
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
	gX = *(*int32)(unsafe.Add(a, _consts[34]))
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
	dd = *(*int32)(unsafe.Add(a, _consts[21]))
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
	if bQ == 18007488 {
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
	Fn2371(m, aP, 18007488)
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
	Fn2372(m, E, 16782005)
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
	h1 = Fn1416(m, 2, aX)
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
	ix = *(*int32)(unsafe.Add(a, _consts[40]))
	aZ = ix
	a0 = dE ^ ag - dE
	goto cB
cC:
	bU = 1
	m.StepsLeft = b - 1
	iz = Fn1604(m, aZ, bU, bU)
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
	i5 = Fn1416(m, 2, a4)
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
	ju = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	jw = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	jx = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	dW = jt
	dX = ju
	dY = jv
	b0 = jx
	a7 = jw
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
	jH = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	jI = Fn2931(m, 24)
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
	jL = Fn2815(m, ak, 8199, 24)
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
	d2 = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = d2
	bc = d2
	goto c7
c8:
	m.StepsLeft = b - 1
	jQ = Fn2814(m, bc, bb, 7, 24)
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
	jU = Fn2889(m, 0, 4)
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
	kt = Fn1416(m, 2, bh)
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
	kY = *(*int32)(unsafe.Add(a, _consts[40]))
	bj = kY
	bk = en ^ an - en
	goto dz
dA:
	cc = 1
	m.StepsLeft = b - 1
	k0 = Fn1604(m, bj, cc, cc)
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
	lw = Fn1416(m, 2, bo)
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
	l8 = *(*int32)(unsafe.Add(a, _consts[74]))
	bs = l8
	bt = eH
	goto d0
d1:
	if bs == 0 {
		goto d7
	}
	ma = *(*int32)(unsafe.Add(a, _consts[75]))
	if ma == 0 {
		ck = bs
		goto z
	}
	eI = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(bt)+12)) = eI
	bu = eI
	goto d2
d7:
	ck = 18637072
	goto z
d3:
	m.StepsLeft = b - 1
	mc = Fn7216(m, bu)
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
	mw = Fn5818(m, bw, ap, aq)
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
func Fn6965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a3 = *(*int32)(unsafe.Add(a, _consts[35]))
	if a3 != 0 {
		goto aa
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[21]))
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
	cn = *(*int32)(unsafe.Add(a, _consts[35]))
	if cn != 0 {
		goto n
	}
	co = m.G0
	am = 16
	an = co - am
	m.G0 = an
	a1 = *(*int32)(unsafe.Add(a, _consts[21]))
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
	cO = *(*int32)(unsafe.Add(a, _consts[74]))
	I = cO
	J = bb
	goto ah
ai:
	if I == 0 {
		goto ao
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[75]))
	if cQ == 0 {
		aq = I
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bc
	K = bc
	goto aj
ao:
	aq = 18637072
	goto o
ak:
	m.StepsLeft = b - 1
	cS = Fn7216(m, K)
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
	c8 = Fn1743(m, d, i)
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
	df = *(*int32)(unsafe.Add(a, _consts[76]))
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
	Fn2819(m, c, h)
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
	d1 = *(*int32)(unsafe.Add(a, _consts[74]))
	X = d1
	Y = bE
	goto aT
aU:
	if X == 0 {
		goto a0
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[75]))
	if d3 == 0 {
		aI = X
		goto u
	}
	bF = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bF
	Z = bF
	goto aV
a0:
	aI = 18637072
	goto u
aW:
	m.StepsLeft = b - 1
	d5 = Fn7216(m, Z)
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
	el = Fn1743(m, r, k)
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
	Fn6826(m, aM, l)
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
	eS = Fn6306(m, C)
	a = m.M
	b = m.StepsLeft
	if eS != 0 {
		aW = w
		goto w
	}
	m.StepsLeft = b - 1
	eT = Fn6305(m, C)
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
	Fn2819(m, ad, aV)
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
func Fn6999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	cC = Fn6993(m, e, w, t, bb)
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
	bE = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(bD)+12)) = bE
	aB = bE
	goto ao
ap:
	bG = 1
	m.StepsLeft = b - 1
	Fn6950(m, aB, bG)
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
	Fn2345(m, aF, 16929902, aG)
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
	Fn2345(m, aI, 16929902, aJ)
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
func Fn7260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5918(m, e)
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
	bW = Fn6964(m, e, p, N)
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
	b4 = Fn6965(m, e, p, P)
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
	ca = Fn6966(m, e, g, p, Q)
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
	Fn2457(m, f)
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
	Fn5951(m, f)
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
	cW = *(*int32)(unsafe.Add(a, _consts[77]))
	m.StepsLeft = b - 1
	cX = Fn4410(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E))) = cX
	aq = cW
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn2345(m, aq, 16958893, E)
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
	dw = Fn6854(m, Z, aw, ax)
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
	d3 = Fn6854(m, ab, aC, aD)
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
	Fn2455(m, e)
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
func Fn7264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	o = av
	bT = 0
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
	o = bi
	bT = a1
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
	Fn7259(m, u, k, r, p)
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
	Fn7289(m, d, h, 0, V, p, p)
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
	cL = Fn7293(m, d, h, k, W, e, 0)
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
	cT = *(*int32)(unsafe.Add(a, _consts[49]))
	ab = cT
	goto E
F:
	m.StepsLeft = b - 1
	Fn2345(m, ab, 16811197, 0)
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
	bP = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(bO)+12)) = bP
	a0 = bP
	goto aj
ak:
	bR = 1
	m.StepsLeft = b - 1
	Fn6950(m, a0, bR)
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
func Fn7318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, bQ, bR, bS, bT, bU, e, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, c, j, q, k, ad, F, aR, aS int32
	var aT, aU, aV, aW, aX, aY, ae, aZ, a0, cc, cd, ce, cf, cg, ch, ci int32
	var l, cj, ck, a1, cl, a2, af, cm, a3, cn, co, a4, a5, cp, a6, cq int32
	var cr, a7, cs, L, b, N, h, ag, n, ah, G, H, ai, aj, ct, cu int32
	var cv, ak, a8, cw, O, P, al, am, cx, a9, ba, cy, bb, bc, bd, be int32
	var cz, bf, an, bg, bh, bi, o, r, i, p, Q, cA, bj, R, S, bk int32
	var bl, T, bm, ao, bn, cB, cC, U, s, ap, I, cD, cE, bo, cF, t int32
	var cG, cH, aq, ar, as, cI, bp, bq, cJ, V, W, J, at, cK, cL, X int32
	var cM, cN, cO, br, bs, cP, cQ, bt, cR, Y, Z, cS, cT, bu, cU, au int32
	var bv, aa, av, aw, ab, ax, cV, cW, bw, bx, by, bz, bA, cX, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, cY, bB, cZ, c0, c1, c2, c3, c4, c5 int32
	var bC, c6, c7, c8, c9, da, db, dc, bD, dd, de, bE, bF, aH, df, bG int32
	var bH, dg, dh, di, dj, dk, dl, dm, bI, dn, do, dp, dq, dr, ds, dt int32
	var aI, aJ, K, ac, aK, aL, aM, aN, aO, du, dv, dw, bJ, aP, bK, bL int32
	var bM, aQ, bN, bO, bP, dx, dy, dz, dA, u, v, w, x, y, z, A int32
	var B, C, D, E, dB, dC, dD, dE, dF, dG, f, dH, dI, dJ int32
	g = 0
	bQ = m.G1
	if bQ == 2 {
		goto b
	}
	c = l0
	j = l1
	q = l2
	k = l3
	ad = l4
	F = l5
	aR = g
	aS = g
	aT = g
	aU = g
	aV = g
	aW = g
	aX = g
	aY = g
	ae = g
	aZ = g
	a0 = g
c:
	cc = m.G1
	if cc == 2 {
		goto d
	}
	l = g
e:
	cj = m.G1
	if cj == 0 {
		goto f
	}
	L = q
	b = aR
	N = aS
	h = aT
	ag = aU
	n = aV
	ah = aW
	G = aX
	H = aY
	ai = aZ
	aj = a0
g:
	ct = m.G1
	if ct == 0 {
		goto h
	}
	O = L
	P = N
	al = ag
	am = ah
i:
	cx = m.G1
	a9 = 0
	if base.B2i32(cx == a9)|base.B2i32(l == a9) != 0 {
		goto j
	}
k:
	bb = O
	bc = P
	bd = al
	be = am
l:
	cz = m.G1
	if cz == 0 {
		goto m
	}
	o = bb
	r = bc
	i = bd
	p = be
	Q = ae
n:
	cA = m.G1
	if cA == 0 {
		goto o
	}
	U = o
	s = F
	ap = r
	I = Q
p:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(l == 1) != 0 {
		goto q
	}
	t = U
r:
	cG = m.G1
	if cG == 0 {
		goto s
	}
	V = j
	W = k
	J = ap
	at = h
t:
	cK = m.G1
	if cK == 0 {
		goto u
	}
	X = V
v:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
	br = X
x:
	bs = br
y:
	cP = m.G1
	if cP == 0 {
		goto z
	}
	Y = bs
	Z = at
A:
	cS = m.G1
	if cS == 0 {
		goto B
	}
	aa = c
	av = Y
	aw = W
	ab = Z
	ax = i
C:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
E:
	bw = aa
	bx = av
	by = aw
	bz = ab
	bA = ax
F:
	cX = m.G1
	if cX == 0 {
		goto G
	}
	ay = bw
	az = bx
	aA = t
	aB = by
	aC = s
	aD = J
	aE = bz
	aF = bA
	aG = I
H:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(l == 4) != 0 {
		goto I
	}
J:
	dt = m.G1
	if dt == 0 {
		goto K
	}
	aI = ay
	aJ = az
	K = aA
	ac = aB
	aK = aC
	aL = aD
	aM = aE
	aN = aF
	aO = aG
L:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(l == 5) != 0 {
		goto M
	}
N:
	dw = m.G1
	if dw == 0 {
		goto O
	}
	bJ = aI
	aP = aJ
	bK = K
	bL = ac
	bM = aK
	aQ = aL
	bN = aM
	bO = aN
	bP = aO
P:
	dx = m.G1
	if dx == 0 {
		goto Q
	}
R:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(l == 6) != 0 {
		goto S
	}
T:
	dA = m.G1
	if dA == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 68
	bU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+56))
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	ca = *(*int32)(unsafe.Add(a, uint32(e)+64))
	cb = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = bV
	j = cb
	q = bW
	k = bX
	ad = bY
	F = bZ
	aR = b0
	aS = b1
	aT = b2
	aU = b3
	aV = b4
	aW = b5
	aX = b6
	aY = b7
	ae = b8
	aZ = b9
	a0 = ca
	goto c
a:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = E
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = ad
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
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = ai
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = aj
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 68
	m.StepsLeft = d
	return 0
d:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	l = ci
	goto e
f:
	ck = m.G0
	a1 = ck + -64
	m.G0 = a1
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(q+20))))
	if cl == 1 {
		goto V
	}
	a2 = 1431634051
W:
	af = 8
	cm = *(*int32)(unsafe.Add(a, uint32(q+af)))
	a3 = 12
	cn = *(*int32)(unsafe.Add(a, uint32(q+a3)))
	co = *(*int32)(unsafe.Add(a, uint32(q+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(co+af)))
	a5 = a4 + af
	cp = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(q)))
	cq = *(*int32)(unsafe.Add(a, uint32(a6)))
	cr = *(*int32)(unsafe.Add(a, uint32(c+28)))
	a7 = *(*int32)(unsafe.Add(a, uint32(cr+a3)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a7+20))))
	L = a7
	b = a1
	N = base.B2i32(cs&32 == 0)
	h = cp
	ag = a5
	n = cq
	ah = a6
	G = a4
	H = cn
	ai = a2
	aj = cm
	goto g
V:
	a2 = 1431635075
	goto W
h:
	if N != 0 {
		bb = L
		bc = N
		bd = ag
		be = ah
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if n&1 != 0 {
		goto X
	}
	cv = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ak = cv
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 32
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	cw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cw
	O = L + 16
	P = b + 20
	al = ak
	am = a8
	goto i
X:
	ak = int32(uint32(n) >> 17)
	goto Y
j:
	ba = 0
	m.StepsLeft = d - 1
	Fn7452(m, P, O, ba)
	a = m.M
	d = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		u = c
		v = j
		w = O
		x = k
		y = F
		z = P
		A = h
		B = al
		C = am
		D = ae
		E = ba
		goto a
	}
	goto k
m:
	bf = c + 8
	an = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = 28
	bh = an - bg
	bi = *(*int32)(unsafe.Add(a, uint32(an+4)))
	o = an
	r = bi
	i = bh
	p = bf
	Q = base.B2i32(uint32(bh) <= uint32(bi+bg))
	goto n
o:
	if Q != 0 {
		ay = c
		az = j
		aA = o
		aB = k
		aC = F
		aD = r
		aE = h
		aF = i
		aG = Q
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	bj = 8
	R = r + bj
	*(*int32)(unsafe.Add(a, uint32(R))) = ai
	*(*int32)(unsafe.Add(a, uint32(r+4))) = aj
	*(*int64)(unsafe.Add(a, uint32(o-bj))) = 0
	S = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	bk = 12
	*(*int32)(unsafe.Add(a, uint32(o-bk))) = R
	*(*int32)(unsafe.Add(a, uint32(o-20))) = S
	*(*int32)(unsafe.Add(a, uint32(o-24))) = r + bk
	bl = 16
	*(*int32)(unsafe.Add(a, uint32(o-bl))) = H
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	T = *(*int32)(unsafe.Add(a, uint32(h+bl)))
	bm = base.B2i32(T < S)
	if bm == S {
		goto Z
	}
	bn = bm
aa:
	*(*int32)(unsafe.Add(a, uint32(j+4))) = F
	cB = *(*int32)(unsafe.Add(a, uint32(h+12)))
	cC = *(*int32)(unsafe.Add(a, uint32(h+8)))
	U = cC
	s = cB
	ap = bn
	I = R
	goto p
Z:
	ao = base.B2i32(uint32(T) < uint32(k)) | base.B2i32(k < T)
	if ao != 0 {
		aI = c
		aJ = j
		K = T
		ac = k
		aK = F
		aL = ao
		aM = h
		aN = i
		aO = R
		goto L
	}
	bn = ao
	goto aa
q:
	m.StepsLeft = d - 1
	cE = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, k, ad, U)
	a = m.M
	d = m.StepsLeft
	bo = 1
	cF = m.G1
	if cF == bo {
		u = c
		v = j
		w = U
		x = k
		y = s
		z = ap
		A = h
		B = i
		C = p
		D = I
		E = bo
		goto a
	}
	t = cE
	goto r
s:
	cH = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aq = cH + 28
	if j != aq {
		goto ab
	}
ac:
	bp = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bq = bp ^ -1
	cJ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = base.B2i32(bq&cJ == 0)
	W = bq
	J = aq
	at = bp
	goto t
ab:
	ar = c + 84
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if as&2 == 0 {
		bJ = c
		aP = j
		bK = t
		bL = as
		bM = s
		aQ = aq
		bN = ar
		bO = i
		bP = I
		goto P
	}
	cI = as & 253
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(cI)
	goto ac
u:
	if V != 0 {
		bs = V
		goto y
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c+28)))
	X = cL
	goto v
w:
	m.StepsLeft = d - 1
	cN = Fn6366(m, X, 0)
	a = m.M
	d = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		u = c
		v = X
		w = t
		x = W
		y = s
		z = J
		A = at
		B = i
		C = p
		D = I
		E = 2
		goto a
	}
	br = cN
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = J
	cQ = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bt = *(*int32)(unsafe.Add(a, uint32(cQ+12)))
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(bt+20))))
	Y = base.B2i32(cR&64 == 0)
	Z = bt
	goto A
B:
	if Y != 0 {
		bw = c
		bx = Y
		by = W
		bz = Z
		bA = i
		goto F
	}
	cT = *(*int32)(unsafe.Add(a, uint32(G+8)))
	bu = *(*int32)(unsafe.Add(a, uint32(cT+32)))
	if n&1 != 0 {
		goto ad
	}
	cU = *(*int32)(unsafe.Add(a, uint32(n+8)))
	au = cU
ae:
	bv = *(*int32)(unsafe.Add(a, uint32(G+16)))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bu
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 64
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aa = b + 20
	av = bv
	aw = bu
	ab = Z + 16
	ax = au
	goto C
ad:
	au = int32(uint32(n) >> 17)
	goto ae
D:
	m.StepsLeft = d - 1
	Fn7452(m, aa, ab, 0)
	a = m.M
	d = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		u = aa
		v = av
		w = t
		x = aw
		y = s
		z = J
		A = ab
		B = ax
		C = p
		D = I
		E = 3
		goto a
	}
	goto E
G:
	m.G0 = b - -64
	m.StepsLeft = d
	return t
I:
	bB = 0
	cZ = m.G1
	if cZ == 2 {
		goto af
	}
	bC = bB
ag:
	c6 = m.G1
	if c6 == 2 {
		goto ah
	}
	bD = bB
ai:
	dd = m.G1
	if dd == 0 {
		goto aj
	}
	aH = bC
ak:
	df = m.G1
	bG = 0
	if base.B2i32(df == bG)|base.B2i32(bD == bG) != 0 {
		goto al
	}
am:
	dh = m.G1
	if dh == 0 {
		goto an
	}
ao:
	ds = m.G1
	if ds == 1 {
		u = ay
		v = az
		w = aA
		x = aB
		y = aC
		z = aD
		A = aE
		B = aF
		C = p
		D = aG
		E = 4
		goto a
	}
	goto J
af:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bC = c5
	goto ag
ap:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bI = 4
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + bI
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = aH
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + bI
	goto ao
ah:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	bD = dc
	goto ai
aj:
	de = m.G0
	bE = de - 16
	m.G0 = bE
	bF = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(bE)+12)) = bF
	aH = bF
	goto ak
al:
	bH = 1
	m.StepsLeft = d - 1
	Fn6950(m, aH, bH)
	a = m.M
	d = m.StepsLeft
	dg = m.G1
	if dg == bH {
		goto ap
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = d - 1
	Fn6954(m, ac, K, K)
	a = m.M
	d = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		u = aI
		v = aJ
		w = K
		x = ac
		y = aK
		z = aL
		A = aM
		B = aN
		C = p
		D = aO
		E = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b))) = aP
	goto R
S:
	m.StepsLeft = d - 1
	Fn2365(m, 16934328, b)
	a = m.M
	d = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		u = bJ
		v = aP
		w = bK
		x = bL
		y = bM
		z = aQ
		A = bN
		B = bO
		C = p
		D = bP
		E = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn7702(m, Q, aa, o, g, e)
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
	Fn7697(m, aC, aD, ae, aA, af, ay)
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
	Fn7702(m, d, p, k, g, e)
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
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 16864512
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 16843492
	*(*int32)(unsafe.Add(a, uint32(w))) = 16787091
	a5 = w
	goto aw
ax:
	m.StepsLeft = b - 1
	d8 = Fn8169(m, 18622928, 16974679, a5)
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
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 16802249
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 16886305
	*(*int32)(unsafe.Add(a, uint32(x))) = 16932032
	be = x
	goto aH
aI:
	m.StepsLeft = b - 1
	eF = Fn8169(m, 18622928, 16974679, be)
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
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 16864512
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = 16843492
	*(*int32)(unsafe.Add(a, uint32(y))) = 16787091
	bf = y
	goto aS
aT:
	m.StepsLeft = b - 1
	fc = Fn8169(m, 18622928, 16974679, bf)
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
func Fn7727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	p := m.StepsLeft
	if p < 0 {
		p = base.StepsOut(m, p)
	}
	a := m.M
	var g, ar, as, at, au, av, k, aw, ax, ay, az, aA, aB, aC, l, b int32
	var d, I, J, K, L, aD, aE, aF, aG, aH, aI, aJ, N, aK, aL, e int32
	var O, aM, P, aN, Q, aO, aP, aQ, aR, aS, aT, v, q, R, aU, S int32
	var aV, T, aW, U, V, r, W, f, X, aX, Y, Z, w, aY, aZ, c int32
	var aa, a0, ab, ac, a1, a2, ad, a3, ae, af, x, y, z, s, A, a4 int32
	var ag, a5, a6, a7, a8, a9, i, ba, bb, bc, bd, be, bf, bg, bh, B int32
	var ah, C, D, E, t, F, G, bi, bj, bk, bl, bm, bn, bo, ai, bp int32
	var aj, n, ak, bq, br, H, al, am, u, bs, an, bt, bu, ao, h, bv int32
	var bw, bx, by, bz, bA, bB, bC, j, bD, bE, bF, ap, bG, aq, bH, bI int32
	var bJ, bK, bL, bM, bN, o, bO, bP, bQ int32
	var bR, bS, bT, bU int64
	g = 0
	ar = m.G1
	if ar == 2 {
		goto h
	}
	l = l0
	b = l1
	d = l3
	I = g
	J = g
	K = g
	L = g
i:
	aD = m.G1
	if aD == 2 {
		goto j
	}
	N = g
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	x = l
	y = I
	z = J
	s = K
	A = L
m:
	a4 = m.G1
	ag = 0
	if base.B2i32(a4 == ag)|base.B2i32(N == ag) != 0 {
		goto n
	}
	aq = b
o:
	bH = m.G1
	if bH == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 28
	av = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(k)+8))
	az = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(k)+24))
	l = aw
	b = ax
	d = ay
	I = az
	J = aC
	K = aB
	L = aA
	goto i
q:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = z
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 28
	m.StepsLeft = p
	return 0
j:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	N = aJ
	goto k
l:
	aL = m.G0
	e = aL - 32
	m.G0 = e
	if d != 0 {
		goto r
	}
s:
	if l2 != 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+8)))
	aT = *(*int32)(unsafe.Add(a, uint32(b+12)))
	v = aS + aT
c:
	q = 0
	R = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	switch R - 54 {
	case 0, 12, 30, 46, 69:
		c = q
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87:
		goto u
	case 31:
		goto v
	case 32:
		goto w
	case 33:
		goto x
	case 88:
		goto y
	default:
	}
	switch R - 6 {
	case 0, 2:
		c = q
		goto a
	default:
	}
u:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	r = aU
b:
	W = r & 2
z:
	f = 0
	if d == f {
		c = f
		goto a
	}
	if W == 0 {
		c = f
		goto a
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	switch X - 54 {
	case 0, 12, 30, 46, 69:
		c = f
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68:
		goto A
	case 31:
		goto B
	case 32:
		goto C
	case 33:
		goto D
	default:
	}
	switch X - 6 {
	case 0, 2:
		c = f
		goto a
	default:
	}
A:
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	w = aX
d:
	if w&2 != 0 {
		goto e
	}
	c = f
a:
	aa = l + 28
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = v - ac
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if l2 != 0 {
		goto E
	}
	ae = 0
	af = g
F:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = af
	bR = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = bS
	x = e + 8
	y = ab
	z = a1
	s = e
	A = c
	goto m
r:
	O = 8
	aM = *(*int32)(unsafe.Add(a, uint32(d+O)))
	P = 12
	aN = *(*int32)(unsafe.Add(a, uint32(d+P)))
	Q = aM + aN
	aO = *(*int32)(unsafe.Add(a, uint32(b+O)))
	aP = *(*int32)(unsafe.Add(a, uint32(b+P)))
	if uint32(aO+aP) < uint32(Q) {
		v = Q
		goto c
	}
	goto s
t:
	aQ = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	aR = *(*int32)(unsafe.Add(a, uint32(l+172)))
	v = aQ - aR
	goto c
v:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	if V&8192 != 0 {
		c = q
		goto a
	}
	r = V
	goto b
x:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	if U&4 == 0 {
		r = U
		goto b
	}
	c = q
	goto a
w:
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	W = aW & 16
	goto z
y:
	S = b + 2
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	T = aV | 18
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(T)
	r = T
	goto b
e:
	c = 2
	goto a
C:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if aY&16 == 0 {
		c = f
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l+477))))
	if aZ != 1 {
		c = f
		goto a
	}
	goto e
B:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if Z&8192 != 0 {
		c = f
		goto a
	}
	w = Z
	goto d
D:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(d+2))))
	if Y&4 == 0 {
		w = Y
		goto d
	}
	c = f
	goto a
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	ad = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	a3 = *(*int32)(unsafe.Add(a, uint32(l+172)))
	ae = a2 - ad
	af = ad - a3
	goto F
n:
	a5 = m.G1
	if a5 == 2 {
		goto G
	}
	B = s
	ah = g
	C = x
	D = b
	E = d
	t = z
	F = y
	G = A
H:
	bi = m.G1
	if bi == 2 {
		goto I
	}
	ai = g
J:
	bp = m.G1
	if bp == 0 {
		goto K
	}
	n = ah
	ak = g
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
N:
	bs = m.G1
	an = 0
	if base.B2i32(bs == an)|base.B2i32(ai == an) != 0 {
		goto O
	}
	ao = n
P:
	h = ao
Q:
	bv = m.G1
	if bv == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bG = m.G1
	if bG == 1 {
		goto q
	}
	aq = ap
	goto o
G:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 32
	a9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	bb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	be = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+24))
	B = bh
	ah = bf
	C = bc
	D = bd
	E = be
	t = ba
	F = bg
	G = bb
	goto H
S:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = n
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 32
	ap = 0
	goto f
I:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ai = bo
	goto J
K:
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	n = aj
	ak = base.B2i32(aj == 0)
	goto L
M:
	if ak != 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(n+4)))
	H = *(*int32)(unsafe.Add(a, uint32(n+8)))
	al = br - H
	am = n + H
	u = (-12 - am) & 3
	if uint32(al) < uint32(u) {
		goto g
	}
	if !(uint32(al-u) < 32) {
		*(*int32)(unsafe.Add(a, uint32(n+8))) = u + H + 32
		h = u + (am + 12)
		goto Q
	}
g:
	goto N
O:
	m.StepsLeft = p - 1
	bt = Fn7533(m, t, 32, 4)
	a = m.M
	p = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		goto S
	}
	ao = bt
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(G)
	bw = 8
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(bw)
	bT = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bU
	ap = h
	goto f
p:
	m.G0 = s + 32
	m.StepsLeft = p
	return aq
}
func Fn7916(m *base.Module, l0 int32) int32 {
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
	fK = Fn7920(m, d, aD, aF)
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
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16864909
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
	Fn7582(m, aW, aU, q, aV, 253, aX)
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
	Fn7899(m, aZ, q, a0, 16864909, 31)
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
	gm = Fn7920(m, e, a4, a6)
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
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16864909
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
	Fn7582(m, bl, bk, u, bn, 253, bm)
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
	Fn7899(m, bq, u, br, 16864909, 31)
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
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 16864941
	fe = *(*int32)(unsafe.Add(a, uint32(f)))
	hI = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c))) = hI
	bO = fe + 276
	bP = fe + 4
	bQ = bL - Z
	goto az
aA:
	m.StepsLeft = b - 1
	Fn7582(m, bP, bO, Z, bQ, 253, c)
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
	Fn7899(m, bS, Z, dQ, 16864941, 43)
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
