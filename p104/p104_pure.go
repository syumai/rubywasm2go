package p104

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p94"
	"math"
	"unsafe"
)

func Fn296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bh, bi, bj, bk, bl, t, bm, bn, bo, bp, bq, br, n, o, q int32
	var aC, aD, ai, bs, bt, bu, bv, bw, bx, by, f, bz, bA, aE, J, u int32
	var bB, aF, aG, bC, aH, bD, aI, aj, aJ, bE, bF, aK, ak, e, bG, bH int32
	var al, aL, bI, aM, bJ, bK, aN, bL, D, bM, aO, am, bN, bO, bP, bQ int32
	var bR, v, bS, bT, bU, bV, bW, bX, K, an, ao, ap, aq, aP, bY, bZ int32
	var b0, b1, b2, b3, b4, aQ, b5, b6, ar, b7, aR, b8, b9, aS, ca, cb int32
	var cc, cd, ce, cf, cg, w, ch, ci, cj, aT, ck, as, cl, d, c, cm int32
	var aU, at, cn, aV, aW, aX, co, L, N, cp, cq, cr, cs, ct, cu, O int32
	var cv, cw, cx, cy, P, au, av, aw, cz, cA, cB, cC, cD, cE, cF, cG int32
	var aY, aZ, cH, cI, a0, cJ, cK, cL, cM, cN, cO, cP, Q, cQ, cR, cS int32
	var a1, a2, cT, R, cU, cV, S, cW, cX, cY, a3, a4, E, cZ, c0, r int32
	var a5, c1, c2, c3, T, c4, c5, c6, U, c7, c8, a6, x, ax, c9, da int32
	var db, V, dc, dd, de, p, df, dg, dh, W, di, dj, dk, X, dl, a7 int32
	var ay, dm, Y, y, dn, a8, az, do, dp, dq, Z, dr, ds, dt, aa, du int32
	var dv, a9, z, aA, dw, dx, dy, ab, dz, dA, dB, s, dC, dD, dE, ac int32
	var dF, dG, dH, ad, dI, ba, bb, F, G, A, H, dJ, I, ae, af, ag int32
	var ah, dK, bc, dL, dM, bd, be, aB, bf, bg, dN, dO, dP, dQ, g, h int32
	var i, j, k, l, dR, dS, dT, dU, dV, dW, B, dX, dY, dZ int32
	_ = dO
	C = 0
	bh = m.G1
	if bh == 2 {
		goto h
	}
	n = l0
	o = l1
	q = l2
	aC = C
	aD = C
	ai = C
i:
	bs = m.G1
	if bs == 2 {
		goto j
	}
	f = C
k:
	bz = m.G1
	if bz == 0 {
		goto l
	}
	J = aC
	u = aD
m:
	bB = m.G1
	if bB == 0 {
		goto n
	}
	aK = C
	ak = J
	e = ai
o:
	bG = m.G1
	if bG == 0 {
		goto p
	}
	D = ak
q:
	bM = m.G1
	aO = 0
	if base.B2i32(bM == aO)|base.B2i32(f == aO) != 0 {
		goto r
	}
	as = q
s:
	cl = m.G1
	if cl == 0 {
		F = n
		G = o
		A = as
		H = D
		goto b
	}
	d = as
	c = D
t:
	cm = m.G1
	if cm == 0 {
		goto u
	}
	at = n
v:
	cn = m.G1
	if cn == 0 {
		goto w
	}
	L = at
	N = o
x:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	R = L
z:
	cU = m.G1
	if cU == 0 {
		goto A
	}
	S = N
B:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	a3 = R
D:
	a4 = S
	E = a3
E:
	cZ = m.G1
	c0 = m.G1
	if c0 != 0 {
		goto F
	}
	r = base.B2i32(0 <= E)
G:
	if r != 0 {
		goto H
	}
	a5 = 1
I:
	if a5 != 0 {
		goto J
	}
	Y = E
	y = r
K:
	dn = m.G1
	if dn == 0 {
		goto L
	}
	az = Y
M:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 9) != 0 {
		goto N
	}
	Z = az
O:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(f == 10) != 0 {
		goto P
	}
	aa = Z
Q:
	du = m.G1
	if du == 0 {
		goto R
	}
	a9 = aa
S:
	z = a9
	aA = y
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 11) != 0 {
		goto U
	}
	ab = aA
V:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 12) != 0 {
		goto W
	}
	s = z
X:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 13) != 0 {
		goto Y
	}
	ac = ab
Z:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(f == 14) != 0 {
		goto aa
	}
	ad = ac
ab:
	dI = m.G1
	if dI == 0 {
		goto ac
	}
	bb = ad
ad:
	F = s
	G = bb
	A = d
	H = c
b:
	dJ = m.G1
	if dJ == 0 {
		goto ae
	}
	I = F
	ae = G
	af = A
	ag = H
	ah = e
c:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 15) != 0 {
		goto af
	}
ag:
	dM = m.G1
	if dM == 0 {
		goto ah
	}
	bd = I
	be = ae
	aB = af
	bf = ag
	bg = ah
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 16) != 0 {
		goto ai
	}
e:
	dQ = m.G1
	if dQ == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 24
	bl = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(t)))
	bn = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+16))
	br = *(*int32)(unsafe.Add(a, uint32(t)+20))
	n = bm
	o = bn
	q = bo
	aC = bp
	aD = br
	ai = bq
	goto i
a:
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = l
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 4
	dW = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = u
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 24
	m.StepsLeft = b
	return 0
j:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	f = by
	goto k
l:
	bA = m.G0
	aE = bA - 16
	m.G0 = aE
	J = base.B2i32(n <= 0)
	u = aE
	goto m
n:
	if J != 0 {
		I = n
		ae = o
		af = q
		ag = J
		ah = ai
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	aG = 3
	if n != 1 {
		goto aj
	}
	aH = aG
ak:
	bD = m.G0
	aI = 16
	aj = bD - aI
	m.G0 = aj
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aJ
	bE = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	m.StepsLeft = b - 1
	bF = Fn8588(m, bE)
	a = m.M
	b = m.StepsLeft
	m.G0 = aj + aI
	aK = base.B2i32(bF != 0)
	ak = aF
	e = aH
	goto o
aj:
	if n != 2 {
		I = n
		ae = o
		af = q
		ag = aF
		ah = aG
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aH = bC
	goto ak
p:
	if aK != 0 {
		d = q
		c = ak
		goto t
	}
	bH = m.G0
	al = bH - 16
	m.G0 = al
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = aL
	bI = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	m.StepsLeft = b - 1
	aM = Fn8605(m, bI)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		goto al
	}
	aN = 0
am:
	m.G0 = al + 16
	m.StepsLeft = b - 1
	bL = Fn7945(m, aN)
	a = m.M
	b = m.StepsLeft
	D = bL
	goto q
al:
	bJ = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ+32)))
	aN = bK
	goto am
r:
	am = 0
	bN = m.G1
	if bN == 2 {
		goto an
	}
	K = q
	an = D
	ao = n
	ap = o
	aq = am
	aP = am
ao:
	bY = m.G1
	if bY == 2 {
		goto ap
	}
	aQ = am
aq:
	b5 = m.G1
	if b5 == 0 {
		goto ar
	}
	ar = aP
as:
	b7 = m.G1
	aR = 0
	if base.B2i32(b7 == aR)|base.B2i32(aQ == aR) != 0 {
		goto at
	}
	aS = K
au:
	ca = m.G1
	if ca == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ck = m.G1
	if ck == 1 {
		g = n
		h = o
		i = q
		j = D
		k = e
		l = 0
		goto a
	}
	as = aT
	goto s
an:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 24
	bR = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(v)))
	bT = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(v)+20))
	K = bS
	an = bT
	ao = bU
	ap = bV
	aq = bW
	aP = bX
	goto ao
aw:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = ar
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 24
	aT = 0
	goto f
ap:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aQ = b4
	goto aq
ar:
	m.StepsLeft = b - 1
	b6 = Fn4144(m)
	a = m.M
	b = m.StepsLeft
	ar = b6
	goto as
at:
	m.StepsLeft = b - 1
	b8 = Fn3843(m, K, an, ao, ap, aq, ar)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto aw
	}
	aS = b8
	goto au
av:
	aT = aS
	goto f
u:
	aU = 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aU
	at = base.B2i32(e&aU == 0)
	goto v
w:
	if at != 0 {
		co = *(*int32)(unsafe.Add(a, _consts[1]))
		L = co
		N = u + 12
		goto x
	}
	aV = e >> 1
	aW = 0
	aX = base.B2i32(aW < aV)
	a4 = aX
	E = aX - base.B2i32(aV < aW)
	goto E
y:
	cq = m.G1
	if cq == 2 {
		goto ax
	}
	P = e
	au = L
	av = 1
	aw = N
ay:
	cz = m.G1
	cA = m.G1
	if cA == 2 {
		goto az
	}
	aY = 0
aA:
	if base.B2i32(cz == 0)|base.B2i32(aY == 0) != 0 {
		goto aB
	}
	a0 = P
aC:
	cJ = m.G1
	if cJ == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a2 = 1
	cT = m.G1
	if cT == a2 {
		g = L
		h = N
		i = d
		j = c
		k = e
		l = a2
		goto a
	}
	R = a1
	goto z
ax:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	cw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = cv
	au = cw
	av = cx
	aw = cy
	goto ay
aE:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aw
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	a1 = 0
	goto g
az:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aY = cG
	goto aA
aB:
	aZ = 1
	m.StepsLeft = b - 1
	cH = Fn8649(m, P, au, av, aw, aZ)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == aZ {
		goto aE
	}
	a0 = cH
	goto aC
aD:
	a1 = a0
	goto g
A:
	cV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	S = cV
	goto B
C:
	m.StepsLeft = b - 1
	cX = Fn3263(m, R, e, S)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		g = R
		h = S
		i = d
		j = c
		k = e
		l = 2
		goto a
	}
	a3 = cX
	goto D
F:
	r = a4
	goto G
H:
	a5 = cZ
	goto I
J:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(f == 3) != 0 {
		goto aF
	}
	T = E
aG:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 4) != 0 {
		goto aH
	}
	U = T
aI:
	c7 = m.G1
	if c7 == 0 {
		goto aJ
	}
	a6 = U
aK:
	x = a6
	ax = r
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 5) != 0 {
		goto aM
	}
	V = ax
aN:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 6) != 0 {
		goto aO
	}
	p = x
aP:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 7) != 0 {
		goto aQ
	}
	W = V
aR:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(f == 8) != 0 {
		goto aS
	}
	X = W
aT:
	dl = m.G1
	if dl == 0 {
		goto aU
	}
	ay = X
aV:
	dm = m.G1
	if dm == 0 {
		F = p
		G = ay
		A = d
		H = c
		goto b
	}
	Y = p
	y = ay
	goto K
aF:
	m.StepsLeft = b - 1
	c2 = Fn299(m, d, c)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		g = E
		h = r
		i = d
		j = c
		k = e
		l = 3
		goto a
	}
	T = c2
	goto aG
aH:
	m.StepsLeft = b - 1
	c5 = Fn3263(m, T, d, c)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		g = T
		h = r
		i = d
		j = c
		k = e
		l = 4
		goto a
	}
	U = c5
	goto aI
aJ:
	c8 = base.B2i32(U < 0)
	if U < 0 {
		F = c8
		G = r
		A = d
		H = c
		goto b
	}
	a6 = d
	goto aK
aM:
	m.StepsLeft = b - 1
	da = Fn8777(m, x)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		g = x
		h = ax
		i = d
		j = c
		k = e
		l = 5
		goto a
	}
	V = da
	goto aN
aO:
	m.StepsLeft = b - 1
	dd = Fn285(m, x, e)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		g = x
		h = V
		i = d
		j = c
		k = e
		l = 6
		goto a
	}
	p = dd
	goto aP
aQ:
	m.StepsLeft = b - 1
	dg = Fn299(m, p, c)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		g = p
		h = V
		i = d
		j = c
		k = e
		l = 7
		goto a
	}
	W = dg
	goto aR
aS:
	m.StepsLeft = b - 1
	dj = Fn3263(m, W, p, c)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		g = p
		h = W
		i = d
		j = c
		k = e
		l = 8
		goto a
	}
	X = dj
	goto aT
aU:
	a7 = base.B2i32(0 <= X)
	if 0 <= X {
		x = p
		ax = a7
		goto aL
	}
	ay = a7
	goto aV
L:
	a8 = base.B2i32(Y == 0)
	if Y == 0 {
		bd = a8
		be = y
		aB = d
		bf = c
		bg = e
		goto d
	}
	az = a8
	goto M
N:
	m.StepsLeft = b - 1
	dp = Fn299(m, d, c)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		g = az
		h = y
		i = d
		j = c
		k = e
		l = 9
		goto a
	}
	Z = dp
	goto O
P:
	m.StepsLeft = b - 1
	ds = Fn3263(m, Z, d, c)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		g = Z
		h = y
		i = d
		j = c
		k = e
		l = 10
		goto a
	}
	aa = ds
	goto Q
R:
	dv = base.B2i32(0 < aa)
	if 0 < aa {
		F = dv
		G = y
		A = d
		H = c
		goto b
	}
	a9 = d
	goto S
U:
	m.StepsLeft = b - 1
	dx = Fn8777(m, z)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		g = z
		h = aA
		i = d
		j = c
		k = e
		l = 11
		goto a
	}
	ab = dx
	goto V
W:
	m.StepsLeft = b - 1
	dA = Fn285(m, z, e)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		g = z
		h = ab
		i = d
		j = c
		k = e
		l = 12
		goto a
	}
	s = dA
	goto X
Y:
	m.StepsLeft = b - 1
	dD = Fn299(m, s, c)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		g = s
		h = ab
		i = d
		j = c
		k = e
		l = 13
		goto a
	}
	ac = dD
	goto Z
aa:
	m.StepsLeft = b - 1
	dG = Fn3263(m, ac, s, c)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		g = s
		h = ac
		i = d
		j = c
		k = e
		l = 14
		goto a
	}
	ad = dG
	goto ab
ac:
	ba = base.B2i32(ad <= 0)
	if ad <= 0 {
		z = s
		aA = ba
		goto T
	}
	bb = ba
	goto ad
ae:
	m.G0 = u + 16
	m.StepsLeft = b
	return A
af:
	bc = 1
	m.StepsLeft = b - 1
	Fn8601(m, I, bc, 2)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == bc {
		g = I
		h = ae
		i = af
		j = ag
		k = ah
		l = 15
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	m.StepsLeft = b - 1
	dO = Fn8777(m, aB)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		g = bd
		h = be
		i = aB
		j = bf
		k = bg
		l = 16
		goto a
	}
	goto e
	goto e
}
func Fn375(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, a9, ba, bb, bc, bd, h, be, bf, bg, bh, bi, bj, bk, J, b int32
	var ao, ap, w, aq, X, bl, bm, bn, bo, bp, bq, br, g, bs, bt, ar int32
	var as, K, x, d, bu, L, bv, bw, at, bx, y, t, e, by, au, bz int32
	var bA, Y, av, bB, f, aw, bC, ax, ay, az, aA, bD, bE, Z, aa, bF int32
	var aB, aC, aD, aE, bG, bH, ab, aF, aG, aH, aI, aJ, aK, bI, aL, aM int32
	var aN, aO, aP, aQ, ac, i, bJ, bK, ad, z, bL, N, bM, ae, bN, bO int32
	var aR, bP, bQ, aS, aT, A, B, bR, O, bS, bT, aU, bU, bV, aV, bW int32
	var bX, aW, aX, C, r, bY, P, bZ, af, ag, b0, b1, b2, b3, aY, Q int32
	var ah, b4, ai, aj, R, ak, b5, b6, b7, aZ, b8, al, D, u, b9, S int32
	var ca, a0, cb, cc, a1, cd, ce, a2, a3, T, E, cf, U, cg, V, ch int32
	var a4, ci, cj, a5, ck, cl, a6, a7, F, v, cm, am, cn, co, cp, cq int32
	var cr, a8, an, cs, ct, cu, cv, j, k, l, n, o, cw, cx, cy, cz int32
	var cA, cB, p, cC, cD, cE int32
	var cF, G, cG, W, H, I, q float64
	s = 0
	a9 = m.G1
	if a9 == 2 {
		goto e
	}
	J = l0
	b = l1
	ao = s
	ap = s
	w = s
	aq = s
	X = s
	G = float64(0)
f:
	bl = m.G1
	if bl == 2 {
		goto g
	}
	g = s
h:
	bs = m.G1
	if bs == 0 {
		goto i
	}
	K = ao
	x = ap
	d = aq
j:
	bu = m.G1
	if bu == 0 {
		goto k
	}
	L = K
l:
	bv = m.G1
	if bv == 0 {
		goto m
	}
	y = L
	t = x
	e = X
n:
	by = m.G1
	au = 0
	if base.B2i32(by == au)|base.B2i32(g == au) != 0 {
		goto o
	}
	W = G
p:
	bA = m.G1
	if bA == 0 {
		goto q
	}
	aM = y
	aN = w
	aO = e
r:
	aP = aM
	aQ = t
	ac = aN
	i = aO
	H = W
s:
	bJ = m.G1
	if bJ == 0 {
		goto t
	}
	ad = aP
	z = aQ
u:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	N = ad
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	aR = z
y:
	bP = m.G1
	if bP == 0 {
		goto z
	}
	aT = N
A:
	A = aT
	B = aR
B:
	bR = m.G1
	if bR != 0 {
		goto C
	}
	O = base.B2i32(A < 213447717)
D:
	bS = m.G1
	if bS == 0 {
		goto E
	}
F:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	aV = B
H:
	bW = m.G1
	if bW == 0 {
		goto I
	}
	aX = A
J:
	C = aX
	r = aV
K:
	bY = m.G1
	if bY == 0 {
		goto L
	}
	P = O
M:
	bZ = m.G1
	if bZ == 0 {
		goto N
	}
	ag = P
O:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(g == 3) != 0 {
		goto P
	}
Q:
	b2 = m.G1
	if b2 == 0 {
		goto R
	}
	aY = C
S:
	Q = aY
	ah = ag
c:
	b4 = m.G1
	if b4 == 0 {
		goto T
	}
	ai = Q
	aj = r
	R = ah
	ak = i
	I = H
U:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
W:
	b7 = m.G1
	if b7 == 0 {
		goto X
	}
	al = ai
	D = aj
	u = ak
Y:
	b9 = m.G1
	if b9 == 0 {
		goto Z
	}
	S = al
aa:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(g == 5) != 0 {
		goto ab
	}
	a1 = D
ac:
	cd = m.G1
	if cd == 0 {
		goto ad
	}
	a3 = S
ae:
	T = a3
	E = a1
af:
	cf = m.G1
	if cf != 0 {
		goto ag
	}
	U = base.B2i32(T < 213447717)
ah:
	cg = m.G1
	if cg == 0 {
		goto ai
	}
	V = T
aj:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 6) != 0 {
		goto ak
	}
	a5 = E
al:
	ck = m.G1
	if ck == 0 {
		goto am
	}
	a7 = V
an:
	F = a7
	v = a5
ao:
	cm = m.G1
	if cm == 0 {
		goto ap
	}
	am = U
aq:
	cn = m.G1
	if cn == 0 {
		goto ar
	}
as:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 7) != 0 {
		goto at
	}
au:
	cq = m.G1
	if cq == 0 {
		goto av
	}
	a8 = F
aw:
	an = a8
d:
	cs = m.G1
	if base.B2i32(cs == 0)&base.B2i32(an == u) != 0 {
		goto b
	}
ax:
	ct = m.G1
	if ct == 0 {
		goto ay
	}
b:
	cv = m.G1
	if cv == 0 {
		goto az
	}
aA:
	m.StepsLeft = c
	return
e:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 36
	bd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	bf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cF = *(*float64)(unsafe.Add(a, uint32(h)+28))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	J = be
	b = bk
	ao = bf
	ap = bg
	w = bh
	aq = bi
	X = bj
	G = cF
	goto f
a:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = o
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = n
	*(*float64)(unsafe.Add(a, uint32(p)+28)) = q
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 36
	m.StepsLeft = c
	return
g:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	g = br
	goto h
i:
	bt = m.G0
	ar = bt + -64
	m.G0 = ar
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	K = as & 128
	x = as
	d = ar
	goto j
k:
	if K != 0 {
		ai = K
		aj = x
		R = w
		ak = X
		I = G
		goto U
	}
	L = base.B2i32(x&1 == 0)
	goto l
m:
	if L != 0 {
		at = *(*int32)(unsafe.Add(a, uint32(b)+20))
		bx = *(*int32)(unsafe.Add(a, uint32(b)+16))
		y = bx
		t = int32(uint32(at)>>17) & 31
		e = int32(uint32(at)>>22) & 15
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = L
	aQ = x
	ac = w
	i = bw
	H = G
	goto s
o:
	m.StepsLeft = c - 1
	cG = Fn366(m, b)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = y
		k = t
		l = w
		n = e
		q = G
		o = 0
		goto a
	}
	W = cG
	goto p
q:
	Y = d + 60
	av = d + 56
	bB = base.B2i32(e < 3)
	f = y - bB
	if base.F64_eq(W, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto aB
	}
	if e < 3 {
		goto aC
	}
	aa = e
aD:
	bF = base.I32_div_s(aa*979-2919, int32(32))
	aB = f * 1461
	aC = 2
	if f < 0 {
		goto aE
	}
	aD = int32(uint32(aB) >> (uint(aC) % 32))
aF:
	if f < 0 {
		goto aG
	}
	bH = base.I32_div_u_s(f, int32(100))
	ab = bH
aH:
	aF = t + bF + aD - ab + ab>>2 + 1721119
	if base.F64_lt(base.F64_convert_i32_s(aF), W) != 0 {
		goto aI
	}
	aI = aF
	aJ = 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(av))) = aJ
	*(*int32)(unsafe.Add(a, uint32(Y))) = aI
aK:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	bI = *(*int32)(unsafe.Add(a, uint32(b)))
	aL = bI | 1
	*(*int32)(unsafe.Add(a, uint32(b))) = aL
	aM = aL
	aN = Y
	aO = aK
	goto r
aB:
	if e < 3 {
		goto aL
	}
	aw = e
aM:
	bC = base.I32_div_s(aw*979-2919, int32(32))
	ax = f * 1461
	ay = 2
	if f < 0 {
		goto aN
	}
	az = int32(uint32(ax) >> (uint(ay) % 32))
aO:
	if f < 0 {
		goto aP
	}
	bE = base.I32_div_u_s(f, int32(100))
	Z = bE
aQ:
	*(*int32)(unsafe.Add(a, uint32(Y))) = t + bC + az - Z + Z>>2 + 1721119
	*(*int32)(unsafe.Add(a, uint32(av))) = 1
	goto aK
aL:
	aw = e + 12
	goto aM
aN:
	az = ax >> (uint(ay) % 32)
	goto aO
aP:
	aA = -1
	bD = base.I32_div_u_s(f^aA, int32(100))
	Z = bD ^ aA
	goto aQ
aC:
	aa = e + 12
	goto aD
aE:
	aD = aB >> (uint(aC) % 32)
	goto aF
aG:
	aE = -1
	bG = base.I32_div_u_s(f^aE, int32(100))
	ab = bG ^ aE
	goto aH
aI:
	aG = 0
	if e < 3 {
		goto aR
	}
	aH = aG
aS:
	aI = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_add(base.F64_add(base.F64_floor(base.F64_mul(base.F64_convert_i32_s(y+aH+4716), float64(365.25))), base.F64_floor(base.F64_mul(base.F64_convert_i32_s(aa+1), float64(30.6001)))), base.F64_convert_i32_s(t)), float64(-1524)))
	aJ = aG
	goto aJ
aR:
	aH = -1
	goto aS
t:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = base.B2i32(i < 0)
	z = bK
	goto u
v:
	if ad != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = 3
		N = d + 16
		goto w
	}
	A = i
	B = z
	goto B
x:
	ae = 1
	m.StepsLeft = c - 1
	bN = Fn8625(m, z, 45, ae, N)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == ae {
		j = N
		k = z
		l = ac
		n = i
		q = H
		o = ae
		goto a
	}
	aR = bN
	goto y
z:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aS = bQ + 213447717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	aT = aS
	goto A
C:
	O = ac
	goto D
E:
	if O != 0 {
		C = A
		r = B
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 3
	goto F
G:
	aU = 1
	m.StepsLeft = c - 1
	bU = Fn8625(m, B, 43, aU, d)
	a = m.M
	c = m.StepsLeft
	bV = m.G1
	if bV == aU {
		j = A
		k = B
		l = O
		n = i
		q = H
		o = 2
		goto a
	}
	aV = bU
	goto H
I:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aW = bX - 213447717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aW
	aX = aW
	goto J
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	P = base.B2i32(r == 0)
	goto M
N:
	if P != 0 {
		Q = C
		ah = P
		goto c
	}
	af = r & 3
	if af != 0 {
		Q = C
		ah = af
		goto c
	}
	ag = af
	goto O
P:
	m.StepsLeft = c - 1
	Fn4467(m, J, r)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		j = C
		k = r
		l = ag
		n = i
		q = H
		o = 3
		goto a
	}
	goto Q
R:
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aY = b3
	goto S
T:
	if Q != i {
		goto ax
	}
	goto b
V:
	m.StepsLeft = c - 1
	Fn371(m, b)
	a = m.M
	c = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		j = ai
		k = aj
		l = R
		n = ak
		q = I
		o = 4
		goto a
	}
	goto W
X:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = base.B2i32(aZ < 0)
	D = b8
	u = aZ
	goto Y
Z:
	if al != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+48)) = 3
		S = d + 48
		goto aa
	}
	T = u
	E = D
	goto af
ab:
	a0 = 1
	m.StepsLeft = c - 1
	cb = Fn8625(m, D, 45, a0, S)
	a = m.M
	c = m.StepsLeft
	cc = m.G1
	if cc == a0 {
		j = S
		k = D
		l = R
		n = u
		q = I
		o = 5
		goto a
	}
	a1 = cb
	goto ac
ad:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a2 = ce + 213447717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	a3 = a2
	goto ae
ag:
	U = R
	goto ah
ai:
	if U != 0 {
		F = T
		v = E
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 3
	V = d + 32
	goto aj
ak:
	a4 = 1
	m.StepsLeft = c - 1
	ci = Fn8625(m, E, 43, a4, V)
	a = m.M
	c = m.StepsLeft
	cj = m.G1
	if cj == a4 {
		j = V
		k = E
		l = U
		n = u
		q = I
		o = 6
		goto a
	}
	a5 = ci
	goto al
am:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a6 = cl - 213447717
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	a7 = a6
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	am = base.B2i32(v == 0)
	goto aq
ar:
	if am != 0 {
		an = F
		goto d
	}
	if v&3 != 0 {
		an = F
		goto d
	}
	goto as
at:
	m.StepsLeft = c - 1
	Fn4467(m, J, v)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		j = F
		k = v
		l = am
		n = u
		q = I
		o = 7
		goto a
	}
	goto au
av:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a8 = cr
	goto aw
ay:
	cu = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = cu & -5
	goto b
az:
	m.G0 = d - -64
	goto aA
}
func Fn475(m *base.Module, l0 int32) int32 {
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
	Fn520(m, H, o, as, at)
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
	Fn527(m, p)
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
	bD = Fn476(m, o)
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
	bJ = *(*int32)(unsafe.Add(a, _consts[2]))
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
	bM = Fn7939(m, 16855864, 4)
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
	*(*int32)(unsafe.Add(a, _consts[2])) = Y
	goto ay
A:
	l = w
	goto B
C:
	aG = 0
	m.StepsLeft = b - 1
	bR = Fn8625(m, q, J, aG, aG)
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
	bW = Fn8625(m, A, 42, aH, L)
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
	b0 = *(*int32)(unsafe.Add(a, _consts[3]))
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
	b3 = Fn7939(m, 16958802, 2)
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
	*(*int32)(unsafe.Add(a, _consts[3])) = Z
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
	b8 = Fn8625(m, 21, D, aN, c)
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
	cr = *(*int32)(unsafe.Add(a, _consts[4]))
	ad = cr
	goto aI
aJ:
	aS = 1
	m.StepsLeft = b - 1
	ct = Fn6893(m, ad, O, ac, aS)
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
	cI = *(*int32)(unsafe.Add(a, _consts[5]))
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
	cL = Fn7939(m, 16958802, 2)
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
	*(*int32)(unsafe.Add(a, _consts[5])) = ah
	goto aQ
ah:
	aX = 1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r<<(uint(aX)%32) | aX
	P = c + 32
	goto ai
aj:
	aY = 1
	m.StepsLeft = b - 1
	cQ = Fn8625(m, 21, F, aY, P)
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
	cU = Fn8625(m, n, 42, aZ, Q)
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
	dd = *(*int32)(unsafe.Add(a, _consts[4]))
	am = dd
	goto aW
aX:
	a4 = 1
	m.StepsLeft = b - 1
	df = Fn6893(m, am, R, al, a4)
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
func Fn733(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cn, co, cp, cq, cr, A, cs, ct, cu, cv, cw, cx, d, e, a7 int32
	var a8, L, N, cy, cz, cA, cB, cC, cD, cE, h, cF, cG, aw, ac, l int32
	var cH, a9, ba, cI, bb, bc, ax, ad, ae, cJ, af, ay, az, cK, bd, cL int32
	var cM, be, cN, bf, cO, bg, f, x, n, cP, cQ, cR, B, cS, bh, cT int32
	var cU, cV, cW, cX, aA, cY, cZ, c0, C, aB, aC, c1, c2, c3, c4, c5 int32
	var c6, c7, aD, c8, c9, da, bi, bj, aE, bk, bl, aF, db, bm, dc, dd int32
	var aG, de, df, aH, dg, dh, bn, di, bo, dj, bp, bq, dk, dl, dm, dn int32
	var do, dp, aI, dq, dr, ds, br, bs, dt, O, du, dv, ag, dw, ah, dx int32
	var dy, dz, dA, dB, aJ, dC, dD, dE, P, bt, bu, dF, dG, dH, dI, dJ int32
	var dK, dL, Q, dM, dN, bv, bw, y, bx, R, dO, dP, dQ, by, dR, dS int32
	var aK, dT, ai, dU, S, dV, dW, bz, dX, aj, dY, bA, dZ, ak, d0, d1 int32
	var d2, aL, d3, aM, d4, d5, d6, al, am, an, d7, d8, d9, ea, eb, ec int32
	var aN, ed, ee, ef, bB, eg, bC, aO, z, c, eh, g, ei, ej, ek, el int32
	var em, en, eo, ep, aP, eq, er, bD, bE, es, ao, et, ap, eu, bF, aq int32
	var ev, aQ, D, bG, bH, bI, bJ, aR, bK, bL, bM, aS, bN, bO, ew, T int32
	var aT, aU, i, bP, j, ex, bQ, ey, aV, bR, bS, o, bT, p, U, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, ez, b3, b4, E, F, k, aW, eA int32
	var aX, ar, aY, eB, b5, b6, eC, eD, eE, eF, eG, eH, eI, b7, eJ, eK int32
	var eL, eM, eN, eO, eP, b8, eQ, eR, G, aZ, eS, b9, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, ca, e1, e2, e3, e4, e5, e6, e7, e8, cb, e9, fa int32
	var fb, fc, fd, fe, ff, cc, fg, fh, fi, fj, fk, fl, fm, cd, fn, fo int32
	var H, a0, fp, ce, fq, fr, fs, ft, fu, fv, fw, fx, cf, fy, fz, fA int32
	var fB, fC, cg, fD, fE, ch, fF, fG, fH, fI, fJ, ci, fK, as, fL, at int32
	var fM, fN, fO, au, fP, V, W, X, Y, fQ, fR, fS, I, Z, aa, ab int32
	var fT, fU, fV, a1, a2, a3, a4, fW, fX, av, fY, fZ, f0, cj, ck, a5 int32
	var cl, cm, f1, f2, f3, a6, f4, f5, f6, q, r, s, t, u, v, f7 int32
	var f8, f9, ga, gb, gc, J, gd, ge, gf int32
	var K int64
	_, _, _, _ = ex, ey, eT, fq
	w = 0
	cn = m.G1
	if cn == 2 {
		goto u
	}
	d = l0
	e = l1
	a7 = w
	a8 = w
	L = w
	N = w
v:
	cy = m.G1
	if cy == 2 {
		goto w
	}
	h = w
x:
	cF = m.G1
	if cF == 0 {
		goto y
	}
	ac = a7
	l = a8
z:
	cH = m.G1
	if cH == 0 {
		goto A
	}
	ax = ac
	ad = L
	ae = N
B:
	cJ = m.G1
	if cJ == 0 {
		goto C
	}
	az = ax
D:
	cK = m.G1
	bd = 0
	if base.B2i32(cK == bd)|base.B2i32(h == bd) != 0 {
		goto E
	}
F:
	cM = m.G1
	if cM == 0 {
		goto G
	}
	be = az
H:
	cN = m.G1
	if cN == 0 {
		goto I
	}
	f = be
	x = ad
	n = ae
J:
	cP = m.G1
	if cP == 0 {
		goto K
	}
	B = x
L:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(h == 1) != 0 {
		goto M
	}
	O = e
N:
	du = m.G1
	if du == 0 {
		goto O
	}
	ag = O
P:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(h == 2) != 0 {
		goto Q
	}
	bC = n
R:
	aO = ag
	z = B
	c = bC
j:
	eh = m.G1
	if eh != 0 {
		goto S
	}
	g = l + 4
T:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(h == 3) != 0 {
		goto U
	}
	as = g
V:
	fL = m.G1
	if fL == 0 {
		goto W
	}
	at = as
X:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(h == 4) != 0 {
		goto Y
	}
	au = at
Z:
	fP = m.G1
	if fP == 0 {
		goto aa
	}
	V = au
	W = f
	X = z
	Y = c
g:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(h == 5) != 0 {
		goto ab
	}
ac:
	fS = m.G1
	if fS == 0 {
		goto ad
	}
	I = V
	Z = W
	aa = X
	ab = Y
h:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(h == 6) != 0 {
		goto ae
	}
af:
	fV = m.G1
	if fV == 0 {
		goto ag
	}
	a1 = I
	a2 = Z
	a3 = aa
	a4 = ab
ah:
	fW = m.G1
	if fW == 0 {
		goto ai
	}
	av = d
aj:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(h == 7) != 0 {
		goto ak
	}
al:
	f0 = m.G1
	if f0 == 0 {
		goto am
	}
	cj = av
	ck = a1
	a5 = a2
	cl = a3
	cm = a4
an:
	f1 = m.G1
	if f1 == 0 {
		goto ao
	}
	a6 = cj
ap:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(h == 8) != 0 {
		goto aq
	}
ar:
	f6 = m.G1
	if f6 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 24
	cr = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(A)))
	ct = *(*int32)(unsafe.Add(a, uint32(A)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(A)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = cs
	e = cx
	a7 = ct
	a8 = cu
	L = cv
	N = cw
	goto v
a:
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = v
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 4
	gc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(J))) = q
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = u
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf + 24
	m.StepsLeft = b
	return 0
w:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	h = cE
	goto x
y:
	cG = m.G0
	aw = cG + -64
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+60)) = e
	ac = base.B2i32(d == 0)
	l = aw
	goto z
A:
	if ac != 0 {
		V = e
		W = ac
		X = L
		Y = N
		goto g
	}
	a9 = d & 3
	if a9 != 0 {
		V = e
		W = a9
		X = L
		Y = N
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	cI = base.B2i32(ba&31 != 12)
	if ba&31 != 12 {
		V = e
		W = cI
		X = L
		Y = N
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bc = bb & -2
	ax = bc
	ad = bc
	ae = bb
	goto B
C:
	af = ax
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 17218296 {
		be = af
		goto H
	}
	ay = *(*int32)(unsafe.Add(a, uint32(af)+52))
	if ay != 0 {
		af = ay
		goto at
	}
	az = ay
	goto D
E:
	m.StepsLeft = b - 1
	Fn4019(m, ad, 17218296)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		q = d
		r = e
		s = az
		t = ad
		u = ae
		v = 0
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bf = d + 20
	if ae&1 == 0 {
		goto au
	}
	bg = bf
av:
	f = bg
	x = base.B2i32(e == 2)
	n = 0
	goto J
au:
	cO = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = cO
	goto av
K:
	if x != 0 {
		aO = e
		z = x
		c = n
		goto j
	}
	if e == 0 {
		I = e
		Z = f
		aa = x
		ab = n
		goto h
	}
	if e&3 != 0 {
		I = e
		Z = f
		aa = x
		ab = n
		goto h
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if cQ&31 != 5 {
		I = e
		Z = f
		aa = x
		ab = n
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, _consts[6]))
	B = cR
	goto L
M:
	bh = 0
	cT = m.G1
	if cT == 2 {
		goto aw
	}
	C = e
	aB = B
	aC = bh
ax:
	c1 = m.G1
	if c1 == 2 {
		goto ay
	}
	aD = bh
az:
	c8 = m.G1
	c9 = m.G1
	if c9 != 0 {
		goto aA
	}
	da = *(*int32)(unsafe.Add(a, uint32(C)))
	bi = 127
	bj = int32(uint32(da)>>22) & bi
	aE = bj
	bk = base.B2i32(bj != bi)
aB:
	if bk != 0 {
		goto aC
	}
	bl = 1
aD:
	aF = 0
	db = m.G1
	if base.B2i32(db == aF)|base.B2i32(aD == aF) != 0 {
		goto aE
	}
	bm = aF
aF:
	if bm != 0 {
		goto aG
	}
	aG = aE
aH:
	de = m.G1
	if de == 0 {
		goto aI
	}
	aH = aG
aJ:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(aD == 1) != 0 {
		goto aK
	}
	bo = C
aL:
	dj = m.G1
	if dj == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bs = 1
	dt = m.G1
	if dt == bs {
		q = d
		r = e
		s = f
		t = B
		u = n
		v = bs
		goto a
	}
	O = br
	goto N
aw:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 12
	cX = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(aA)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	C = cY
	aB = c0
	aC = cZ
	goto ax
l:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = bq
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = C
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bp
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	br = 0
	goto k
ay:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aD = c7
	goto az
aA:
	aE = aC
	bk = aC
	goto aB
aC:
	bl = c8
	goto aD
aE:
	bm = bl
	goto aF
aG:
	m.StepsLeft = b - 1
	dc = Fn3568(m, C)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		bp = aE
		bq = 0
		goto l
	}
	aG = dc
	goto aH
aI:
	m.StepsLeft = b - 1
	df = Fn3575(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = df
	goto aJ
aK:
	m.StepsLeft = b - 1
	dh = Fn7556(m, C, aH, aB, 0, 2)
	a = m.M
	b = m.StepsLeft
	bn = 1
	di = m.G1
	if di == bn {
		bp = aH
		bq = bn
		goto l
	}
	bo = dh
	goto aL
aM:
	br = bo
	goto k
O:
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = O
	dv = base.B2i32(O == 2)
	if O == 2 {
		aO = dv
		z = B
		c = n
		goto j
	}
	ag = l + 60
	goto P
Q:
	ah = 0
	dx = m.G1
	if dx == 2 {
		goto aN
	}
	P = ag
	bt = ah
	bu = ah
aO:
	dF = m.G1
	if dF == 2 {
		goto aP
	}
	Q = ah
aQ:
	dM = m.G1
	if dM == 0 {
		goto aR
	}
	y = bt
	bx = ah
	R = bu
aS:
	dO = m.G1
	if dO == 0 {
		goto aT
	}
aU:
	dQ = m.G1
	by = 0
	if base.B2i32(dQ == by)|base.B2i32(Q == by) != 0 {
		goto aV
	}
	aK = y
aW:
	dT = m.G1
	if dT == 0 {
		goto aX
	}
aY:
	ai = aK
aZ:
	dU = m.G1
	if dU != 0 {
		goto a0
	}
	S = R + 12
a1:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(Q == 1) != 0 {
		goto a2
	}
	aj = ai
a3:
	dY = m.G1
	if dY == 0 {
		goto a4
	}
	ak = aj
a5:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(Q == 2) != 0 {
		goto a6
	}
a7:
	d2 = m.G1
	if d2 == 0 {
		goto a8
	}
	aL = ak
a9:
	d3 = m.G1
	if d3 == 0 {
		goto ba
	}
	aM = aL
bb:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(Q == 3) != 0 {
		goto bc
	}
bd:
	d6 = m.G1
	if d6 == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eg = m.G1
	if eg == 1 {
		q = d
		r = ag
		s = f
		t = B
		u = n
		v = 2
		goto a
	}
	bC = bB
	goto R
aN:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 12
	dB = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	dD = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	P = dC
	bt = dD
	bu = dE
	goto aO
d:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = an
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = al
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = R
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 12
	bB = 0
	goto m
aP:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	Q = dL
	goto aQ
aR:
	dN = m.G0
	bv = dN - 16
	m.G0 = bv
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	y = bw
	bx = base.B2i32(bw == 0)
	R = bv
	goto aS
aT:
	if bx != 0 {
		goto n
	}
	if y&3 != 0 {
		goto n
	}
	dP = *(*int32)(unsafe.Add(a, uint32(y)))
	if dP&31 == 5 {
		ai = y
		goto aZ
	}
n:
	goto aU
aV:
	m.StepsLeft = b - 1
	dR = Fn6094(m, y, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		al = P
		am = y
		an = 0
		goto d
	}
	aK = dR
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(P))) = aK
	goto aY
a0:
	S = P
	goto a1
a2:
	m.StepsLeft = b - 1
	dW = Fn7614(m, ai, S)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dX = m.G1
	if dX == bz {
		al = S
		am = ai
		an = bz
		goto d
	}
	aj = dW
	goto a3
a4:
	if aj != 0 {
		aL = aj
		goto a9
	}
	bA = *(*int32)(unsafe.Add(a, _consts[7]))
	dZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if dZ != 0 {
		aM = bA
		goto bb
	}
	ak = bA
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn3993(m, ak, 16868051, 0)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		al = S
		am = ak
		an = 2
		goto d
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	m.G0 = R + 16
	bB = aL
	goto m
bc:
	m.StepsLeft = b - 1
	Fn3993(m, aM, 16831979, 0)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		al = S
		am = aM
		an = 3
		goto d
	}
	goto bd
be:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	g = aO
	goto T
U:
	ej = m.G1
	if ej == 2 {
		goto bf
	}
	aP = w
bg:
	eq = m.G1
	er = m.G1
	if er != 0 {
		goto bh
	}
	bD = g
bi:
	bE = 0
	if eq|base.B2i32(bD == bE) == bE {
		goto bj
	}
	eB = m.G1
	b5 = 0
	if base.B2i32(eB == b5)|base.B2i32(aP == b5) != 0 {
		goto bk
	}
bl:
	e7 = m.G1
	if e7 == 0 {
		goto bm
	}
bn:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(aP == 1) != 0 {
		goto bo
	}
bp:
	fE = m.G1
	if fE == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fK = m.G1
	if fK == 1 {
		q = d
		r = g
		s = f
		t = z
		u = c
		v = 3
		goto a
	}
	as = ci
	goto V
p:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = ch
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	ci = 0
	goto o
bf:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	aP = ep
	goto bg
bh:
	bD = 1
	goto bi
bj:
	if c == 0 {
		goto bn
	}
	if c&3 == 0 {
		D = c
		goto e
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if es == 0 {
		goto br
	}
	ao = c + 1
	if ao&3 == 0 {
		D = ao
		goto e
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	if et == 0 {
		T = ao
		goto f
	}
	ap = c + 2
	if ap&3 == 0 {
		D = ap
		goto e
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if eu == 0 {
		T = ap
		goto f
	}
	bF = 3
	aq = c + bF
	if aq&bF == 0 {
		D = aq
		goto e
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if ev == 0 {
		T = aq
		goto f
	}
	aQ = c + 4
	if aQ&3 != 0 {
		T = aQ
		goto f
	}
	D = aQ
e:
	bG = D - 5
	bH = D - 4
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = 4
	bJ = bG + bI
	aR = bH + bI
	bK = *(*int32)(unsafe.Add(a, uint32(aR)))
	bL = -2139062144
	if (16843008-bK|bK)&bL == bL {
		bG = bJ
		bH = aR
		goto bs
	}
	bM = bJ
	aS = aR
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = 1
	bO = bM + bN
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if ew != 0 {
		bM = bO
		aS = aS + bN
		goto bt
	}
	T = bO
f:
	aT = T - c
bu:
	if aT != 0 {
		goto bv
	}
bw:
	k = 1
b:
	aW = k
q:
	if aW == 0 {
		aY = w
		goto r
	}
	m.StepsLeft = b - 1
	eA = Fn9840(m, c)
	a = m.M
	b = m.StepsLeft
	aX = eA + 1
	m.StepsLeft = b - 1
	ar = Fn9848(m, aX)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto s
	}
	if aX == 0 {
		goto s
	}
	base.MemoryCopy(m, ar, c, aX)
s:
	if ar == 0 {
		aY = w
		goto r
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(g))) = 5
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ar
	aY = 1
r:
	ci = aY
	goto o
br:
	aT = 0
	goto bu
bv:
	aU = c + aT
	i = c
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if bP < 0 {
		goto by
	}
	bU = i + 1
	if uint32(bU) <= uint32(aU) {
		F = bU
		goto c
	}
	aW = 0
	goto q
c:
	if uint32(F) < uint32(aU) {
		i = F
		goto bx
	}
	goto bw
bz:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if bV&192 != 128 {
		k = p
		goto b
	}
	bW = bT << 6
	if o == 2 {
		E = bW
		goto i
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if bX&192 != 128 {
		k = p
		goto b
	}
	bY = (bV&63 | bW) << 6
	if o == 3 {
		E = bY
		goto i
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+3)))
	if bZ&192 != 128 {
		k = p
		goto b
	}
	b0 = (bX&63 | bY) << 6
	if o == 4 {
		E = b0
		goto i
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if b1&192 != 128 {
		k = p
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	if b2&192 != 128 {
		k = p
		goto b
	}
	ez = int32(*(*int8)(unsafe.Add(a, uint32(i)+6)))
	if -65 < ez {
		k = p
		goto b
	}
	b3 = 63
	b4 = 6
	E = (b2&b3 | (b1<<(uint(b4)%32)&4032 | (bZ&b3|b0)<<12)) << (uint(b4) % 32)
i:
	if o != 2 {
		goto t
	}
	if uint32(E) <= 127 {
		goto t
	}
	F = U
	goto c
by:
	j = bP & 255
	if j&224 != 192 {
		goto bA
	}
	o = 2
	bT = j & 31
bB:
	p = 0
	U = i + o
	if uint32(aU) < uint32(U) {
		k = p
		goto b
	}
	if 2 <= uint32(o) {
		goto bz
	}
	F = U
	goto c
bA:
	ex = base.B2i32(j&248 == 240)
	if j&248 == 240 {
		goto bC
	}
	bQ = 0
bD:
	ey = base.B2i32(j&240 == 224)
	if j&240 == 224 {
		goto bE
	}
	aV = bQ
bF:
	if j&240 == 224 {
		goto bG
	}
	if j&248 == 240 {
		goto bH
	}
	bR = 0
bI:
	bS = bR
bJ:
	if aV != 0 {
		o = aV
		bT = bS
		goto bB
	}
	aW = 0
	goto q
bC:
	bQ = 4
	goto bD
bE:
	aV = 3
	goto bF
bG:
	bS = j & 15
	goto bJ
bH:
	bR = j & 7
	goto bI
t:
	if o != 3 {
		goto bK
	}
	if !(uint32(E) <= 2047) {
		F = U
		goto c
	}
bK:
	if o != 4 {
		k = p
		goto b
	}
	if uint32(E) < 65536 {
		k = p
		goto b
	}
	F = U
	goto c
bk:
	b6 = 0
	eC = m.G1
	if eC == 2 {
		goto bL
	}
	b7 = b6
bM:
	eJ = m.G1
	if eJ == 2 {
		goto bN
	}
	b8 = b6
bO:
	eQ = m.G1
	if eQ == 0 {
		goto bP
	}
	aZ = b7
bQ:
	eS = m.G1
	b9 = 0
	if base.B2i32(eS == b9)|base.B2i32(b8 == b9) != 0 {
		goto bR
	}
bS:
	eV = m.G1
	if eV == 0 {
		goto bT
	}
bU:
	e6 = m.G1
	if e6 == 1 {
		ch = 0
		goto p
	}
	goto bl
bL:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 4
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	b7 = eI
	goto bM
bV:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = 0
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	ca = 4
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + ca
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = aZ
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + ca
	goto bU
bN:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	b8 = eP
	goto bO
bP:
	eR = m.G0
	G = eR - 16
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = 802
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 16864949
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 16908871
	*(*int32)(unsafe.Add(a, uint32(G))) = 16789877
	aZ = G
	goto bQ
bR:
	m.StepsLeft = b - 1
	eT = Fn9809(m, 18694048, 17011899, aZ)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto bV
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	cb = 0
	e9 = m.G1
	if e9 == 2 {
		goto bW
	}
	cc = cb
bX:
	fg = m.G1
	if fg == 2 {
		goto bY
	}
	cd = cb
bZ:
	fn = m.G1
	if fn == 0 {
		goto b0
	}
	a0 = cc
b1:
	fp = m.G1
	ce = 0
	if base.B2i32(fp == ce)|base.B2i32(cd == ce) != 0 {
		goto b2
	}
b3:
	fs = m.G1
	if fs == 0 {
		goto b4
	}
b5:
	cg = 1
	fD = m.G1
	if fD == cg {
		ch = cg
		goto p
	}
	goto bp
bW:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	cc = ff
	goto bX
b6:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = 0
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	cf = 4
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + cf
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = a0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + cf
	goto b5
bY:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 4
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	cd = fm
	goto bZ
b0:
	fo = m.G0
	H = fo - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 803
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 16864949
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 16908871
	*(*int32)(unsafe.Add(a, uint32(H))) = 16825610
	a0 = H
	goto b1
b2:
	m.StepsLeft = b - 1
	fq = Fn9809(m, 18694048, 17011899, a0)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto b6
	}
	goto b3
b4:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if as == 0 {
		a1 = as
		a2 = f
		a3 = z
		a4 = c
		goto ah
	}
	at = l + 4
	goto X
Y:
	m.StepsLeft = b - 1
	fN = Fn587(m, f, at)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		q = d
		r = at
		s = f
		t = z
		u = c
		v = 4
		goto a
	}
	au = fN
	goto Z
aa:
	if au == 0 {
		cj = d
		ck = au
		a5 = f
		cl = z
		cm = c
		goto an
	}
	m.G0 = l - -64
	m.StepsLeft = b
	return d
ab:
	m.StepsLeft = b - 1
	Fn4020(m, d, 16826116)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		q = d
		r = V
		s = W
		t = X
		u = Y
		v = 5
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	Fn3996(m, I, 5)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		q = d
		r = I
		s = Z
		t = aa
		u = ab
		v = 6
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fX = *(*int32)(unsafe.Add(a, _consts[8]))
	av = fX
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3993(m, av, 16789659, 0)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		q = av
		r = a1
		s = a2
		t = a3
		u = a4
		v = 7
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	f2 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	*(*int32)(unsafe.Add(a, uint32(l))) = f2
	f3 = *(*int32)(unsafe.Add(a, _consts[8]))
	a6 = f3
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3993(m, a6, 16819710, l)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		q = a6
		r = ck
		s = a5
		t = cl
		u = cm
		v = 8
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn912(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, bw, bx, by, bz, bA, l, bB, bC, bD, bE, bF, bG, bH, bI, b int32
	var aL, aM, R, S, T, aN, U, bJ, bK, bL, bM, bN, bO, bP, r, bQ int32
	var aO, aP, bR, v, ak, p, bS, bT, aQ, aR, bU, bV, al, bW, V, bX int32
	var bY, w, bZ, b0, b1, b2, b3, b4, b5, am, b6, b7, b8, W, an, ao int32
	var b9, ca, cb, cc, cd, ce, cf, cg, aS, aT, ch, ci, aU, cj, ck, cl int32
	var cm, cn, co, cp, ap, cq, cr, cs, aV, aW, ct, aq, cu, aX, cv, ar int32
	var aY, aZ, a0, h, s, i, f, e, j, cw, a1, cx, X, x, cy, cz int32
	var a2, a3, a4, as, at, cA, cB, cC, Y, cD, cE, a5, a6, d, cF, g int32
	var au, cG, cH, a7, n, t, cI, cJ, y, a8, cK, a9, cL, Z, ba, bb int32
	var q, aa, cM, ab, bc, cN, bd, cO, ac, ad, z, cP, cQ, cR, cS, cT int32
	var cU, av, cV, cW, cX, ae, aw, ax, cY, cZ, c0, c1, c2, c3, c4, c5 int32
	var be, bf, c6, c7, bg, c8, c9, da, db, dc, dd, de, ay, df, dg, dh int32
	var bh, di, af, dj, bi, bj, bk, dk, dl, bl, bm, bn, A, B, u, C int32
	var dm, bo, az, aA, dn, do, dp, aB, dq, bp, bq, dr, aC, ds, dt, du int32
	var dv, dw, D, dx, dy, dz, dA, dB, E, ag, F, br, aD, dC, dD, dE int32
	var dF, dG, dH, dI, ah, dJ, dK, aE, G, dL, bs, dM, dN, ai, dO, dP int32
	var dQ, H, aj, dR, bt, dS, dT, bu, dU, aF, dV, aG, dW, dX, bv, dY int32
	var dZ, d0, d1, d2, aH, aI, aJ, aK, d3, d4, d5, d6, d7, d8, I, d9 int32
	var ea, eb, ec, ed, J, K, L, N, O, P, Q, ee, ef, eg, eh, ei int32
	var ej, o, ek, el, em int32
	_ = dY
	k = 0
	bw = m.G1
	if bw == 2 {
		goto k
	}
	b = l0
	aL = k
	aM = k
	R = k
	S = k
	T = k
	aN = k
	U = k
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
	V = al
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
	aZ = T
	a0 = U
H:
	h = V
	s = aY
	i = R
	f = S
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
	X = h
	x = i
J:
	cy = m.G1
	if cy == 0 {
		goto K
	}
	at = X
L:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(r == 2) != 0 {
		goto M
	}
	Y = at
N:
	cD = m.G1
	if cD == 0 {
		goto O
	}
	a5 = x
P:
	a6 = Y
	d = a5
Q:
	cF = m.G1
	if cF == 0 {
		goto R
	}
	ac = a6
	ad = d
	z = f
S:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(r == 3) != 0 {
		goto T
	}
	af = ac
U:
	dj = m.G1
	if dj == 0 {
		goto V
	}
	bi = af
	bj = ad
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
	ed = m.G1
	if ed == 0 {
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
	R = bD
	S = bE
	T = bF
	aN = bG
	U = bH
	goto l
b:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = Q
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = P
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 32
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
		V = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 60
	goto r
s:
	aR = 1
	m.StepsLeft = c - 1
	bU = Fn4537(m, 60, aR)
	a = m.M
	c = m.StepsLeft
	bV = m.G1
	if bV == aR {
		J = v
		K = ak
		L = R
		N = S
		O = T
		P = U
		Q = 0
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
	W = V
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
	aU = W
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
		J = V
		K = w
		L = R
		N = S
		O = T
		P = U
		Q = aW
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
	W = b6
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
	*(*int32)(unsafe.Add(a, uint32(ap))) = W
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
	ch = Fn4613(m, W, an, ao, aT)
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
	X = base.B2i32(uint32(cx) <= uint32(a1))
	x = a1
	goto J
K:
	if X != 0 {
		as = X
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
	cB = Fn905(m, b)
	a = m.M
	c = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		J = at
		K = s
		L = x
		N = f
		O = e
		P = j
		Q = 2
		goto b
	}
	Y = cB
	goto N
O:
	if Y != 0 {
		bi = Y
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
	Z = n - 2
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	bb = base.B2i32(ba != 13)
	if ba != 13 {
		A = Z
		B = bb
		u = y
		C = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Z
	A = Z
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
	aa = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa + 1
	cM = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*uint8)(unsafe.Add(a, uint32(aa+cM))) = uint8(g)
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	cN = base.B2i32(bc < ab)
	if bc < ab {
		h = ab
		i = aa
		f = cN
		goto a
	}
	bd = ab << 1
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bd
	cO = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ac = bd
	ad = aa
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
	ae = z
	aw = ac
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
	bg = ae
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
		J = ac
		K = s
		L = ad
		N = z
		O = e
		P = j
		Q = 3
		goto b
	}
	af = bh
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
	ae = cV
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
	*(*int32)(unsafe.Add(a, uint32(ay))) = ae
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
	c6 = Fn4613(m, ae, aw, ax, bf)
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
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	h = af
	i = ad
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
	bp = 17013876
aK:
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	bq = aB
	goto ac
aJ:
	bp = 16820338
	goto aK
ad:
	aC = 0
	ds = m.G1
	if ds == 2 {
		goto aL
	}
	E = b
	ag = 16811719
	F = p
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
	G = br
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
	H = F
	aj = aD
aU:
	dR = m.G1
	if H != 0 {
		goto aV
	}
	bt = 1
aW:
	if bt != 0 {
		goto aX
	}
	aG = H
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
	ec = m.G1
	if ec == 1 {
		J = bq
		K = aA
		L = u
		N = C
		O = e
		P = j
		Q = 4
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
	E = dx
	ag = dB
	F = dy
	br = dz
	aD = dA
	goto aM
d:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = aK
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(I))) = E
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aJ
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 20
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
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = F
	G = aE
	goto aQ
aR:
	m.StepsLeft = c - 1
	dM = Fn7448(m, ag, F)
	a = m.M
	c = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		aH = ag
		aI = F
		aJ = aD
		aK = 0
		goto d
	}
	ai = dM
	goto aS
aT:
	dP = *(*int32)(unsafe.Add(a, uint32(E)+256))
	dQ = *(*int32)(unsafe.Add(a, _consts[9]))
	H = dQ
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
	aF = H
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
	dT = Fn7939(m, 16824143, 13)
	a = m.M
	c = m.StepsLeft
	bu = 1
	dU = m.G1
	if dU == bu {
		aH = ai
		aI = H
		aJ = aj
		aK = bu
		goto d
	}
	aF = dT
	goto a5
a6:
	*(*int32)(unsafe.Add(a, _consts[9])) = aF
	goto a7
aZ:
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	goto a0
a1:
	bv = 1
	m.StepsLeft = c - 1
	dY = Fn8625(m, aj, aG, bv, G)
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
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(E)+240)))
	d2 = d1 | 4096
	*(*uint16)(unsafe.Add(a, uint32(E)+240)) = uint16(d2)
	m.G0 = G + 16
	goto j
ae:
	m.G0 = p + 16
	m.StepsLeft = c
	return e | (j | u<<8&65280)
}
func Fn1255(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if aG == C {
		goto b
	}
	j = C
c:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[12])))
	D = aI + j
	k = int32(*(*uint8)(unsafe.Add(a, uint32(D+2))))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if f == 0 {
		goto d
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[15]))))
	o = N << 2
	O = l1 + o
	p = int32(*(*uint16)(unsafe.Add(a, uint32(O)+1030)))
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O)+1028)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	r = int32(int64(aO) | int64(P<<(uint(q)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(r)
	if 16-p < q {
		goto e
	}
	g = r
	b = p + q
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))) = b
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
	ah = int32(uint32(ag)>>7) + 17921984
j:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	v = ai << 2
	aj = l2 + v
	w = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+2)))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	x = int32(int64(af) | int64(ak<<(uint(h)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(x)
	if 16-w < h {
		goto k
	}
	y = x
	c = h + w
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))) = c
	if uint32(ai) < 4 {
		ax = c
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[18])))
	z = ag - aZ
	A = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
	if 16-A < c {
		goto n
	}
	a4 = int32(int64(y) | int64(z<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(a4)
	e = c + A
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))) = e
	ax = e
m:
	ay = j + 3
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[10])))
	if uint32(ay) < uint32(a5) {
		j = ay
		goto c
	}
	i = ax
o:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1026)))
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+1024)))
	aA = int32(int64(a6) | int64(az<<(uint(i)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(aA)
	if 16-B < i {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))) = i + B
	m.StepsLeft = d
	return
b:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	i = aH
	goto o
d:
	E = l1 + k<<2
	l = int32(*(*uint16)(unsafe.Add(a, uint32(E)+2)))
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	G = int32(int64(aJ) | int64(F<<(uint(n)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(G)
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
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(J+aL))) = uint8(aM)
	K = 16
	L = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	aN = int32(uint32(F) >> (uint(K-L) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(aN)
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
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(S+aQ))) = uint8(aR)
	T = 16
	U = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	V = int32(uint32(P) >> (uint(T-U) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(V)
	g = V
	b = p + U - T
	goto f
g:
	aS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	s = k - aS
	t = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	if 16-t < b {
		goto q
	}
	ad = int32(int64(g) | int64(s<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(ad)
	ae = ad
	u = b + t
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))) = u
	h = u
	af = ae
	goto h
q:
	W = int32(int64(g) | int64(s<<(uint(b)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(W)
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = X + Y
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(X+aT))) = uint8(W)
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Z + Y
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(Z+aU))) = uint8(aV)
	aa = 16
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	ac = int32(uint32(s&65535) >> (uint(aa-ab) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(ac)
	ae = ac
	u = ab + t - aa
	goto r
i:
	ah = f + 17921727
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
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(an+aX))) = uint8(aY)
	ao = 16
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	aq = int32(uint32(ak) >> (uint(ao-ap) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(aq)
	y = aq
	c = ap + w - ao
	goto l
n:
	ar = int32(int64(y) | int64(z<<(uint(c)%32)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(ar)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = as + at
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*uint8)(unsafe.Add(a, uint32(as+a0))) = uint8(ar)
	au = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = au + at
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(au+a1))) = uint8(a2)
	av = 16
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	a3 = int32(uint32(z&65535) >> (uint(av-aw) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(a3)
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
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(aD+a8))) = uint8(a9)
	aE = 16
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11])))
	ba = int32(uint32(az) >> (uint(aE-aF) % 32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[13]))) = uint16(ba)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[11]))) = aF + B - aE
	m.StepsLeft = d
	return
}
func Fn1333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, do, dp, dq, dr, ds, K, dt, du, dv, dw, dx, dy, z, F, ar int32
	var bz, bA, bB, dz, dA, dB, dC, dD, dE, dF, j, dG, bC, bD, aT, U int32
	var V, dH, bE, as, dI, dJ, dK, dL, dM, aU, dN, dO, dP, u, W, bF int32
	var dQ, dR, dS, dT, dU, dV, dW, X, dX, L, dY, dZ, bG, bH, bI, N int32
	var O, d0, aV, bJ, d1, bK, d2, d3, d4, bL, d5, Y, bM, Z, aa, d6 int32
	var bN, d7, d8, bO, aW, aX, d9, ea, at, eb, ec, ed, bP, bQ, bR, ee int32
	var ef, aY, eg, eh, ei, au, av, aw, ax, ej, ek, el, em, en, eo, aZ int32
	var ep, eq, er, bS, es, c, et, ay, eu, ev, a0, a1, bT, bU, ab, l int32
	var g, a2, ew, ex, ey, bV, ez, bW, h, eA, eB, ac, eC, eD, bX, bY int32
	var eE, bZ, eF, az, eG, eH, eI, eJ, eK, a3, eL, eM, eN, aA, a4, b0 int32
	var eO, eP, eQ, eR, eS, eT, eU, b1, eV, eW, a5, eX, b2, b3, eY, eZ int32
	var b4, e0, e1, e2, e3, e4, e5, e6, a6, e7, e8, e9, b5, fa, a7, fb int32
	var a8, ad, fc, fd, fe, b6, ff, ae, aB, aC, aD, fg, b7, fh, fi, b8 int32
	var a9, ba, aE, fj, fk, aF, fl, fm, fn, af, ag, P, ah, fo, fp, fq int32
	var bb, Q, k, A, fr, fs, b9, bc, ca, cb, cc, ft, bd, cd, ce, cf int32
	var cg, be, fu, fv, fw, bf, ch, aG, fx, aH, fy, fz, aI, ai, fA, ci int32
	var fB, fC, fD, fE, aj, cj, fF, fG, fH, ck, cl, fI, fJ, aJ, fK, fL int32
	var fM, bg, bh, fN, fO, fP, ak, fQ, aK, bi, cm, fR, fS, fT, cn, n int32
	var G, x, aL, fU, fV, bj, co, cp, cq, fW, bk, fX, bl, cr, cs, fY int32
	var fZ, bm, ct, cu, cv, f0, f1, cw, R, H, S, bn, cx, cy, I, cz int32
	var cA, cB, cC, cD, f2, aM, al, i, f3, am, f4, an, f5, ao, ap, f6 int32
	var cE, f7, aN, f8, f9, ga, gb, cF, gc, aO, gd, ge, gf, gg, cG, gh int32
	var aP, gi, gj, gk, gl, cH, gm, aQ, gn, gp, gq, gr, cI, cJ, cK, cL int32
	var J, cM, cN, cO, cP, gs, gt, gu, gv, gw, cQ, d, e, f, gx, cR int32
	var gy, cS, gz, cT, gA, cU, gB, cV, gC, cW, gD, cX, gE, cY, gF, cZ int32
	var gG, c0, gH, c1, gI, c2, gJ, c3, gK, c4, gL, c5, gM, c6, gN, c7 int32
	var gO, c8, gP, c9, gQ, bo, bp, aR, bq, v, da, gR, B, y, gS, w int32
	var db, gT, gU, dc, gV, gW, dd, gX, gY, de, gZ, g0, df, g1, g2, dg int32
	var g3, g4, dh, di, g5, g6, dj, dk, br, aS, C, D, g7, g8, bs, g9 int32
	var dl, ha, bt, hb, hc, bu, hd, he, bv, hf, hg, bw, hh, hi, bx, hj int32
	var hk, E, dm, dn, by, hl, o, p, q, r, s, t, hm, hn, ho, hp int32
	var hq, hr, T, hs, ht, hu int32
	aq = 0
	do = m.G1
	if do == 2 {
		goto p
	}
	z = l0
	F = l1
	ar = l2
	bz = aq
	bA = aq
	bB = aq
q:
	dz = m.G1
	if dz == 2 {
		goto r
	}
	j = aq
s:
	dG = m.G1
	if dG == 0 {
		goto t
	}
	aT = bz
	U = bA
	V = bB
u:
	dH = m.G1
	bE = 0
	if base.B2i32(dH == bE)|base.B2i32(j == bE) != 0 {
		goto v
	}
	c = ar
w:
	et = m.G1
	if et != 0 {
		goto x
	}
	ay = base.B2i32(z <= 0)
y:
	eu = m.G1
	if eu == 0 {
		goto z
	}
	ab = z
	l = F
	g = ay
	a2 = U
A:
	ew = m.G1
	if ew|l == 0 {
		h = ab >> 1
		goto B
	}
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(j == 1) != 0 {
		goto C
	}
	bW = a2
D:
	h = bW
B:
	eA = m.G1
	if eA == 0 {
		goto E
	}
	ac = ab
F:
	eC = m.G1
	if eC == 0 {
		goto G
	}
H:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(j == 2) != 0 {
		goto I
	}
	a7 = g
J:
	fb = m.G1
	if fb == 0 {
		by = a7
		goto g
	}
	a8 = ac
	ad = a7
K:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(j == 3) != 0 {
		goto L
	}
	b6 = a8
M:
	ff = m.G1
	if ff == 0 {
		by = ad
		goto g
	}
	ae = b6
	aB = l
	aC = ad
	aD = h
h:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(j == 4) != 0 {
		goto N
	}
O:
	fi = m.G1
	if fi == 0 {
		goto P
	}
	b8 = ae
	a9 = aB
	ba = aC
	aE = aD
Q:
	fj = m.G1
	if fj == 0 {
		goto R
	}
	aF = b8
S:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(j == 5) != 0 {
		goto T
	}
U:
	fn = m.G1
	if fn == 0 {
		goto V
	}
	af = aF
	ag = a9
	P = ba
	ah = aE
e:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(j == 6) != 0 {
		goto W
	}
X:
	fq = m.G1
	if fq == 0 {
		goto Y
	}
	bb = af
	Q = ag
	k = P
	A = ah
i:
	fr = m.G1
	fs = m.G1
	if fs != 0 {
		goto Z
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = b9
	ca = b9 & 4
aa:
	if ca != 0 {
		goto ab
	}
	cb = 1
ac:
	if cb != 0 {
		goto ad
	}
	aG = bc
ae:
	fx = m.G1
	if fx == 0 {
		goto af
	}
	aI = aG
	ai = Q
ag:
	fA = m.G1
	if aI != 0 {
		goto ah
	}
	ci = 1
ai:
	if ci != 0 {
		goto aj
	}
ak:
	fD = m.G1
	fE = m.G1
	if fE != 0 {
		goto al
	}
	aj = base.B2i32(k == 2)
am:
	if aj != 0 {
		goto an
	}
	cj = 1
ao:
	if cj != 0 {
		goto ap
	}
	cl = aj
aq:
	fI = m.G1
	if fI == 0 {
		goto ar
	}
	aJ = cl
as:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(j == 10) != 0 {
		goto at
	}
au:
	fM = m.G1
	if fM == 0 {
		goto av
	}
	bg = aJ
	bh = ai
j:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(j == 11) != 0 {
		goto aw
	}
	ak = k
ax:
	fQ = m.G1
	if fQ == 0 {
		goto ay
	}
az:
	by = ak
g:
	hl = m.G1
	if hl == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 24
	ds = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(K)))
	du = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dv = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dw = *(*int32)(unsafe.Add(a, uint32(K)+16))
	dx = *(*int32)(unsafe.Add(a, uint32(K)+20))
	dy = *(*int32)(unsafe.Add(a, uint32(K)+4))
	z = dt
	F = dy
	ar = du
	bz = dv
	bA = dw
	bB = dx
	goto q
a:
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = t
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 4
	hr = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(T))) = o
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = V
	hs = m.G2
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hs))) = hu + 24
	m.StepsLeft = b
	return 0
r:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	j = dF
	goto s
t:
	bC = m.G0
	bD = bC - 16
	m.G0 = bD
	aT = bC
	U = 1
	V = bD
	goto u
v:
	as = 0
	dI = m.G1
	if dI == 2 {
		goto aB
	}
	u = ar
	W = as
	bF = as
aC:
	dQ = m.G1
	if dQ == 2 {
		goto aD
	}
	X = as
aE:
	dX = m.G1
	if dX != 0 {
		goto aF
	}
	L = base.B2i32(u == 0)
aG:
	dY = m.G1
	if dY == 0 {
		goto aH
	}
	bI = as
	N = W
	O = L
aI:
	d0 = m.G1
	if d0 == 0 {
		goto aJ
	}
aK:
	d1 = m.G1
	bK = 0
	if base.B2i32(d1 == bK)|base.B2i32(X == bK) != 0 {
		goto aL
	}
aM:
	d3 = m.G1
	if d3 == 0 {
		goto aN
	}
aO:
	d4 = m.G1
	if d4 == 0 {
		goto aP
	}
	Z = N
	aa = O
f:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(X == 1) != 0 {
		goto aQ
	}
aR:
	d8 = m.G1
	if d8 == 0 {
		goto aS
	}
	bO = u
	aW = Z
	aX = aa
aT:
	d9 = m.G1
	if d9 == 0 {
		goto aU
	}
	at = bO
aV:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(X == 2) != 0 {
		goto aW
	}
aX:
	ed = m.G1
	if ed == 0 {
		goto aY
	}
	bP = at
	bQ = aW
	bR = aX
aZ:
	ee = m.G1
	if ee == 0 {
		goto a0
	}
	aY = bP
a1:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(X == 3) != 0 {
		goto a2
	}
a3:
	ei = m.G1
	if ei == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	es = m.G1
	if es == 1 {
		o = z
		p = F
		q = ar
		r = aT
		s = U
		t = 0
		goto a
	}
	c = bS
	goto w
aB:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 12
	dM = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(aU)))
	dO = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	u = dN
	W = dP
	bF = dO
	goto aC
c:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ax
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = au
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = av
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	bS = 0
	goto k
aD:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	X = dW
	goto aE
aF:
	L = bF
	goto aG
aH:
	if L != 0 {
		Z = W
		aa = L
		goto f
	}
	if u&3 != 0 {
		Z = W
		aa = L
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if dZ&31 != 12 {
		Z = W
		aa = L
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bH = bG & -2
	bI = bH
	N = bG
	O = bH
	goto aI
aJ:
	aV = bI
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV == 17924592 {
		goto aO
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aV)+52))
	if bJ != 0 {
		aV = bJ
		goto a5
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4019(m, O, 17924592)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		au = u
		av = N
		aw = O
		ax = 0
		goto c
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bL = u + 20
	if N&1 == 0 {
		goto a6
	}
	Y = bL
a7:
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bM&1 == 0 {
		bO = Y
		aW = N
		aX = O
		goto aT
	}
	if bM&64 != 0 {
		bP = Y
		bQ = N
		bR = O
		goto aZ
	}
	bS = Y
	goto k
a6:
	d5 = *(*int32)(unsafe.Add(a, uint32(bL)))
	Y = d5
	goto a7
aQ:
	m.StepsLeft = b - 1
	Fn4020(m, u, 16879315)
	a = m.M
	b = m.StepsLeft
	bN = 1
	d7 = m.G1
	if d7 == bN {
		au = u
		av = Z
		aw = aa
		ax = bN
		goto c
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	ea = *(*int32)(unsafe.Add(a, _consts[20]))
	at = ea
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn3993(m, at, 16848438, 0)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		au = at
		av = aW
		aw = aX
		ax = 2
		goto c
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	ef = *(*int32)(unsafe.Add(a, _consts[21]))
	aY = ef
	goto a1
a2:
	m.StepsLeft = b - 1
	Fn3993(m, aY, 16802708, 0)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		au = aY
		av = bQ
		aw = bR
		ax = 3
		goto c
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ay = aT
	goto y
z:
	if ay != 0 {
		ae = z
		aB = F
		aC = ay
		aD = U
		goto h
	}
	if z != 1 {
		goto a8
	}
	a0 = 2
	a1 = U
a9:
	bT = base.B2i32(a1 == 0)
	if a1 == 0 {
		ae = z
		aB = F
		aC = a0
		aD = bT
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	ab = bU
	l = base.B2i32(bU&1 == 0)
	g = a0
	a2 = bT
	goto A
a8:
	ev = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a0 = ev
	a1 = base.B2i32(z == 2)
	goto a9
C:
	m.StepsLeft = b - 1
	ey = Fn5901(m, ab)
	a = m.M
	b = m.StepsLeft
	bV = 1
	ez = m.G1
	if ez == bV {
		o = ab
		p = l
		q = c
		r = g
		s = a2
		t = bV
		goto a
	}
	bW = ey
	goto D
E:
	eB = base.B2i32(h < 0)
	if h < 0 {
		b8 = eB
		a9 = l
		ba = g
		aE = h
		goto Q
	}
	ac = base.B2i32(g == 2)
	goto F
G:
	if ac == 0 {
		goto ba
	}
	if h != 0 {
		bb = ac
		Q = l
		k = g
		A = h
		goto i
	}
	goto H
ba:
	eD = base.B2i32(g == 0)
	if g == 0 {
		af = eD
		ag = l
		P = g
		ah = h
		goto e
	}
	bX = g & 3
	if bX != 0 {
		af = bX
		ag = l
		P = g
		ah = h
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	eE = base.B2i32(bY&31 != 5)
	if bY&31 != 5 {
		af = eE
		ag = l
		P = g
		ah = h
		goto e
	}
	bZ = base.B2i32(h == 0)
	if h == 0 {
		a8 = bZ
		ad = g
		goto K
	}
	bb = bZ
	Q = l
	k = g
	A = h
	goto i
I:
	az = 0
	eG = m.G1
	if eG == 2 {
		goto bb
	}
	aA = az
	a4 = az
	b0 = az
bc:
	eO = m.G1
	if eO == 2 {
		goto bd
	}
	b1 = az
be:
	eV = m.G1
	if eV == 0 {
		goto bf
	}
	a5 = b0
bg:
	eX = m.G1
	b2 = 0
	if base.B2i32(eX == b2)|base.B2i32(b1 == b2) != 0 {
		goto bh
	}
	b4 = aA
bi:
	e0 = m.G1
	if e0 == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fa = m.G1
	if fa == 1 {
		o = ac
		p = l
		q = c
		r = g
		s = h
		t = 2
		goto a
	}
	a7 = b5
	goto J
bb:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 12
	eK = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(eK)))
	eL = *(*int32)(unsafe.Add(a, uint32(a3)))
	eM = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	eN = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	aA = eL
	a4 = eM
	b0 = eN
	goto bc
bk:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = b3
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = aA
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a5
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 12
	b5 = 0
	goto l
bd:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	b1 = eU
	goto be
bf:
	eW = *(*int32)(unsafe.Add(a, _consts[22]))
	a5 = eW
	goto bg
bh:
	b3 = 0
	m.StepsLeft = b - 1
	eY = Fn7552(m, a5, aA, a4, b3)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto bk
	}
	b4 = eY
	goto bi
bj:
	b5 = b4
	goto l
L:
	m.StepsLeft = b - 1
	fd = Fn7528(m, ad, 0)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		o = a8
		p = l
		q = c
		r = ad
		s = h
		t = 3
		goto a
	}
	b6 = fd
	goto M
N:
	b7 = 1
	m.StepsLeft = b - 1
	Fn8601(m, ae, b7, 2)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == b7 {
		o = ae
		p = aB
		q = c
		r = aC
		s = aD
		t = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int32)(unsafe.Add(a, uint32(V))) = aE
	fk = *(*int32)(unsafe.Add(a, _consts[7]))
	aF = fk
	goto S
T:
	m.StepsLeft = b - 1
	Fn3993(m, aF, 16845749, V)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		o = aF
		p = a9
		q = c
		r = ba
		s = aE
		t = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	m.StepsLeft = b - 1
	Fn3996(m, P, 5)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		o = af
		p = ag
		q = c
		r = P
		s = ah
		t = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bc = bb
	ca = Q
	goto aa
ab:
	cb = fr
	goto ac
ad:
	cc = bc
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = m.G1
	if ft == 0 {
		goto bm
	}
	be = cc
bn:
	fu = m.G1
	if base.B2i32(fu == 0)|base.B2i32(j == 7) != 0 {
		goto bo
	}
bp:
	fw = m.G1
	if fw == 0 {
		goto bq
	}
	ch = be
br:
	aG = ch
	goto ae
bm:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bd != 2 {
		goto bs
	}
	cg = bd
bt:
	be = cg
	goto bn
bs:
	cd = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cf = base.B2i32(cd != ce)
	if cd != ce {
		bg = cf
		bh = Q
		goto j
	}
	cg = cf
	goto bt
bo:
	m.StepsLeft = b - 1
	Fn1368(m, c, k)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		o = be
		p = Q
		q = c
		r = k
		s = A
		t = 7
		goto a
	}
	goto bp
bq:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if bf&4 == 0 {
		cc = bf
		goto bl
	}
	ch = bf
	goto br
af:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aH != 2 {
		goto bu
	}
bv:
	aI = aG & 512
	ai = aH
	goto ag
bu:
	fy = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fy != fz {
		bg = aG
		bh = aH
		goto j
	}
	goto bv
ah:
	ci = fA
	goto ai
aj:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(j == 8) != 0 {
		goto bw
	}
bx:
	goto ak
bw:
	m.StepsLeft = b - 1
	Fn1378(m, c, k)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		o = aI
		p = ai
		q = c
		r = k
		s = A
		t = 8
		goto a
	}
	goto bx
al:
	aj = aI
	goto am
an:
	cj = fD
	goto ao
ap:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(j == 9) != 0 {
		goto by
	}
	ck = aj
bz:
	cl = ck
	goto aq
by:
	m.StepsLeft = b - 1
	fG = Fn7528(m, k, 0)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		o = aj
		p = ai
		q = c
		r = k
		s = A
		t = 9
		goto a
	}
	ck = fG
	goto bz
ar:
	fJ = *(*int32)(unsafe.Add(a, _consts[23]))
	aJ = fJ
	goto as
at:
	m.StepsLeft = b - 1
	Fn3993(m, aJ, 16902570, 0)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		o = aJ
		p = ai
		q = c
		r = k
		s = A
		t = 10
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	fO = Fn1380(m, c, A, k)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		o = bg
		p = bh
		q = c
		r = k
		s = A
		t = 11
		goto a
	}
	ak = fO
	goto ax
ay:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bi = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if bi <= aK {
		goto bA
	}
	cm = ak + 16
	fR = *(*int32)(unsafe.Add(a, uint32(c)+112))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+1)))
	if fS&32 != 0 {
		goto bB
	}
	cn = cm
bC:
	n = cn + aK
	G = bi - aK
	x = 0
	if n == x {
		goto bD
	}
	aL = fR ^ -1
	if 23 <= uint32(G) {
		goto bE
	}
	bo = aL
	bp = n
	aR = G
bF:
	if 8 <= uint32(aR) {
		goto bG
	}
	aS = bo
	C = bp
	D = aR
bH:
	if D == 0 {
		E = aS
		goto b
	}
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	g8 = *(*int32)(unsafe.Add(a, uint32((g7^aS)&255<<2)+uint32(_consts[24])))
	bs = g8 ^ int32(uint32(aS)>>8)
	if D == 1 {
		E = bs
		goto b
	}
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	dl = 2
	ha = *(*int32)(unsafe.Add(a, uint32((g9^bs)&255<<(uint(dl)%32))+uint32(_consts[24])))
	bt = ha ^ int32(uint32(bs)>>8)
	if D == dl {
		E = bt
		goto b
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	hc = *(*int32)(unsafe.Add(a, uint32((hb^bt)&255<<2)+uint32(_consts[24])))
	bu = hc ^ int32(uint32(bt)>>8)
	if D == 3 {
		E = bu
		goto b
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	he = *(*int32)(unsafe.Add(a, uint32((hd^bu)&255<<2)+uint32(_consts[24])))
	bv = he ^ int32(uint32(bu)>>8)
	if D == 4 {
		E = bv
		goto b
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	hg = *(*int32)(unsafe.Add(a, uint32((hf^bv)&255<<2)+uint32(_consts[24])))
	bw = hg ^ int32(uint32(bv)>>8)
	if D == 5 {
		E = bw
		goto b
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	hi = *(*int32)(unsafe.Add(a, uint32((hh^bw)&255<<2)+uint32(_consts[24])))
	bx = hi ^ int32(uint32(bw)>>8)
	if D == 6 {
		E = bx
		goto b
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(C)+6)))
	hk = *(*int32)(unsafe.Add(a, uint32((hj^bx)&255<<2)+uint32(_consts[24])))
	E = hk ^ int32(uint32(bx)>>8)
b:
	dm = E ^ -1
bI:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dm
	dn = 0
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dn
	goto az
bA:
	dn = aK - bi
	goto bJ
bB:
	fT = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = fT
	goto bC
bD:
	dm = 0
	goto bI
bE:
	if n&3 == 0 {
		R = aL
		H = n
		S = G
		goto d
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	fV = *(*int32)(unsafe.Add(a, uint32((fU^aL)&255<<2)+uint32(_consts[24])))
	bj = fV ^ int32(uint32(aL)>>8)
	co = 1
	cp = n + co
	cq = G - co
	if cq == 0 {
		goto m
	}
	if cp&3 == 0 {
		goto m
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	bk = 2
	fX = *(*int32)(unsafe.Add(a, uint32((fW^bj)&255<<(uint(bk)%32))+uint32(_consts[24])))
	bl = fX ^ int32(uint32(bj)>>8)
	cr = n + bk
	cs = G - bk
	if cs == 0 {
		goto n
	}
	if cr&3 == 0 {
		goto n
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	fZ = *(*int32)(unsafe.Add(a, uint32((fY^bl)&255<<2)+uint32(_consts[24])))
	bm = fZ ^ int32(uint32(bl)>>8)
	ct = 3
	cu = n + ct
	cv = G - ct
	if cv == 0 {
		goto o
	}
	if cu&3 == 0 {
		goto o
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	f1 = *(*int32)(unsafe.Add(a, uint32((f0^bm)&255<<2)+uint32(_consts[24])))
	cw = 4
	R = f1 ^ int32(uint32(bm)>>8)
	H = n + cw
	S = G - cw
d:
	bn = base.I32_div_u_s(S, int32(20))
	cx = bn - 1
	if cx == 0 {
		goto bK
	}
	cy = R
	I = H
	cz = x
	cA = x
	cB = x
	cC = x
	cD = cx
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(I)))
	aM = f2 ^ cy
	al = 22
	i = 1020
	f3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(al)%32))&i)+uint32(_consts[25])))
	am = 14
	f4 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(am)%32))&i)+uint32(_consts[26])))
	an = 6
	f5 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>(uint(an)%32))&i)+uint32(_consts[27])))
	ao = 255
	ap = 2
	f6 = *(*int32)(unsafe.Add(a, uint32(aM&ao<<(uint(ap)%32))+uint32(_consts[28])))
	cE = f3 ^ (f4 ^ (f5 ^ f6))
	f7 = *(*int32)(unsafe.Add(a, uint32(I+16)))
	aN = f7 ^ cC
	f8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(al)%32))&i)+uint32(_consts[25])))
	f9 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(am)%32))&i)+uint32(_consts[26])))
	ga = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>(uint(an)%32))&i)+uint32(_consts[27])))
	gb = *(*int32)(unsafe.Add(a, uint32(aN&ao<<(uint(ap)%32))+uint32(_consts[28])))
	cF = f8 ^ (f9 ^ (ga ^ gb))
	gc = *(*int32)(unsafe.Add(a, uint32(I+12)))
	aO = gc ^ cB
	gd = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(al)%32))&i)+uint32(_consts[25])))
	ge = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(am)%32))&i)+uint32(_consts[26])))
	gf = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aO)>>(uint(an)%32))&i)+uint32(_consts[27])))
	gg = *(*int32)(unsafe.Add(a, uint32(aO&ao<<(uint(ap)%32))+uint32(_consts[28])))
	cG = gd ^ (ge ^ (gf ^ gg))
	gh = *(*int32)(unsafe.Add(a, uint32(I+8)))
	aP = gh ^ cz
	gi = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(al)%32))&i)+uint32(_consts[25])))
	gj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(am)%32))&i)+uint32(_consts[26])))
	gk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(an)%32))&i)+uint32(_consts[27])))
	gl = *(*int32)(unsafe.Add(a, uint32(aP&ao<<(uint(ap)%32))+uint32(_consts[28])))
	cH = gi ^ (gj ^ (gk ^ gl))
	gm = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aQ = gm ^ cA
	gn = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(al)%32))&i)+uint32(_consts[25])))
	gp = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(am)%32))&i)+uint32(_consts[26])))
	gq = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(an)%32))&i)+uint32(_consts[27])))
	gr = *(*int32)(unsafe.Add(a, uint32(aQ&ao<<(uint(ap)%32))+uint32(_consts[28])))
	cI = gn ^ (gp ^ (gq ^ gr))
	cJ = cD - 1
	if cJ != 0 {
		cy = cE
		I = I + 20
		cz = cH
		cA = cI
		cB = cG
		cC = cF
		cD = cJ
		goto bL
	}
	cK = 20
	cL = cE
	J = H + bn*cK - cK
	cM = cH
	cN = cI
	cO = cG
	cP = cF
bM:
	gs = *(*int32)(unsafe.Add(a, uint32(J)+16))
	gt = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gu = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(J)+4))
	gw = *(*int32)(unsafe.Add(a, uint32(J)))
	cQ = gw ^ cL
	d = 8
	e = 255
	f = 2
	gx = *(*int32)(unsafe.Add(a, uint32(cQ&e<<(uint(f)%32))+uint32(_consts[24])))
	cR = int32(uint32(cQ)>>(uint(d)%32)) ^ gx
	gy = *(*int32)(unsafe.Add(a, uint32(cR&e<<(uint(f)%32))+uint32(_consts[24])))
	cS = int32(uint32(cR)>>(uint(d)%32)) ^ gy
	gz = *(*int32)(unsafe.Add(a, uint32(cS&e<<(uint(f)%32))+uint32(_consts[24])))
	cT = int32(uint32(cS)>>(uint(d)%32)) ^ gz
	gA = *(*int32)(unsafe.Add(a, uint32(cT&e<<(uint(f)%32))+uint32(_consts[24])))
	cU = gv ^ (gA ^ cN) ^ int32(uint32(cT)>>(uint(d)%32))
	gB = *(*int32)(unsafe.Add(a, uint32(cU&e<<(uint(f)%32))+uint32(_consts[24])))
	cV = int32(uint32(cU)>>(uint(d)%32)) ^ gB
	gC = *(*int32)(unsafe.Add(a, uint32(cV&e<<(uint(f)%32))+uint32(_consts[24])))
	cW = int32(uint32(cV)>>(uint(d)%32)) ^ gC
	gD = *(*int32)(unsafe.Add(a, uint32(cW&e<<(uint(f)%32))+uint32(_consts[24])))
	cX = int32(uint32(cW)>>(uint(d)%32)) ^ gD
	gE = *(*int32)(unsafe.Add(a, uint32(cX&e<<(uint(f)%32))+uint32(_consts[24])))
	cY = gu ^ (gE ^ cM) ^ int32(uint32(cX)>>(uint(d)%32))
	gF = *(*int32)(unsafe.Add(a, uint32(cY&e<<(uint(f)%32))+uint32(_consts[24])))
	cZ = int32(uint32(cY)>>(uint(d)%32)) ^ gF
	gG = *(*int32)(unsafe.Add(a, uint32(cZ&e<<(uint(f)%32))+uint32(_consts[24])))
	c0 = int32(uint32(cZ)>>(uint(d)%32)) ^ gG
	gH = *(*int32)(unsafe.Add(a, uint32(c0&e<<(uint(f)%32))+uint32(_consts[24])))
	c1 = int32(uint32(c0)>>(uint(d)%32)) ^ gH
	gI = *(*int32)(unsafe.Add(a, uint32(c1&e<<(uint(f)%32))+uint32(_consts[24])))
	c2 = gt ^ (gI ^ cO) ^ int32(uint32(c1)>>(uint(d)%32))
	gJ = *(*int32)(unsafe.Add(a, uint32(c2&e<<(uint(f)%32))+uint32(_consts[24])))
	c3 = int32(uint32(c2)>>(uint(d)%32)) ^ gJ
	gK = *(*int32)(unsafe.Add(a, uint32(c3&e<<(uint(f)%32))+uint32(_consts[24])))
	c4 = int32(uint32(c3)>>(uint(d)%32)) ^ gK
	gL = *(*int32)(unsafe.Add(a, uint32(c4&e<<(uint(f)%32))+uint32(_consts[24])))
	c5 = int32(uint32(c4)>>(uint(d)%32)) ^ gL
	gM = *(*int32)(unsafe.Add(a, uint32(c5&e<<(uint(f)%32))+uint32(_consts[24])))
	c6 = gs ^ (gM ^ cP) ^ int32(uint32(c5)>>(uint(d)%32))
	gN = *(*int32)(unsafe.Add(a, uint32(c6&e<<(uint(f)%32))+uint32(_consts[24])))
	c7 = int32(uint32(c6)>>(uint(d)%32)) ^ gN
	gO = *(*int32)(unsafe.Add(a, uint32(c7&e<<(uint(f)%32))+uint32(_consts[24])))
	c8 = int32(uint32(c7)>>(uint(d)%32)) ^ gO
	gP = *(*int32)(unsafe.Add(a, uint32(c8&e<<(uint(f)%32))+uint32(_consts[24])))
	c9 = int32(uint32(c8)>>(uint(d)%32)) ^ gP
	gQ = *(*int32)(unsafe.Add(a, uint32(c9&e<<(uint(f)%32))+uint32(_consts[24])))
	bo = int32(uint32(c9)>>(uint(d)%32)) ^ gQ
	bp = J + 20
	aR = S + bn*-20
	goto bF
m:
	R = bj
	H = cp
	S = cq
	goto d
n:
	R = bl
	H = cr
	S = cs
	goto d
o:
	R = bm
	H = cu
	S = cv
	goto d
bK:
	cL = R
	J = H
	cM = x
	cN = x
	cO = x
	cP = x
	goto bM
bG:
	bq = bo
	v = bp
	da = aR
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	B = 255
	y = 2
	gS = *(*int32)(unsafe.Add(a, uint32((gR^bq)&B<<(uint(y)%32))+uint32(_consts[24])))
	w = 8
	db = gS ^ int32(uint32(bq)>>(uint(w)%32))
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	gU = *(*int32)(unsafe.Add(a, uint32((gT^db)&B<<(uint(y)%32))+uint32(_consts[24])))
	dc = int32(uint32(db)>>(uint(w)%32)) ^ gU
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(v+y))))
	gW = *(*int32)(unsafe.Add(a, uint32((gV^dc)&B<<(uint(y)%32))+uint32(_consts[24])))
	dd = int32(uint32(dc)>>(uint(w)%32)) ^ gW
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	gY = *(*int32)(unsafe.Add(a, uint32((gX^dd)&B<<(uint(y)%32))+uint32(_consts[24])))
	de = int32(uint32(dd)>>(uint(w)%32)) ^ gY
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(v+4))))
	g0 = *(*int32)(unsafe.Add(a, uint32((gZ^de)&B<<(uint(y)%32))+uint32(_consts[24])))
	df = int32(uint32(de)>>(uint(w)%32)) ^ g0
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(v+5))))
	g2 = *(*int32)(unsafe.Add(a, uint32((g1^df)&B<<(uint(y)%32))+uint32(_consts[24])))
	dg = int32(uint32(df)>>(uint(w)%32)) ^ g2
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	g4 = *(*int32)(unsafe.Add(a, uint32((g3^dg)&B<<(uint(y)%32))+uint32(_consts[24])))
	dh = int32(uint32(dg)>>(uint(w)%32)) ^ g4
	di = 7
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(v+di))))
	g6 = *(*int32)(unsafe.Add(a, uint32((g5^dh)&B<<(uint(y)%32))+uint32(_consts[24])))
	dj = int32(uint32(dh)>>(uint(w)%32)) ^ g6
	dk = v + w
	br = da - w
	if uint32(di) < uint32(br) {
		bq = dj
		v = dk
		da = br
		goto bN
	}
	aS = dj
	C = dk
	D = br
	goto bH
aA:
	m.G0 = V + 16
	m.StepsLeft = b
	return by
}
func Fn1452(m *base.Module, l0 int32) int32 {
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
	ds = Fn1422(m, c, bO, n)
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
	Fn1416(m, aQ)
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
	et = Fn7558(m, b8)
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
	eB = Fn3268(m, z)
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
	eH = Fn8625(m, aq, ap, cd, K)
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
	e2 = Fn1421(m, c, H, L)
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
	e8 = Fn1431(m, c, H, at)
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
	fm = Fn1422(m, c, 0, d)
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
	Fn1416(m, bf)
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
	gp = Fn7558(m, cK)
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
	gx = Fn3268(m, C)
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
	gD = Fn8625(m, aJ, aI, cP, P)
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
	gW = Fn1421(m, c, H, d)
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
	g2 = Fn1431(m, c, H, d)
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
func Fn1506(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bA, bB, bC, bD, bE, v, bF, bG, bH, bI, bJ, bK, c, d, ay int32
	var az, C, aA, bL, bM, bN, bO, bP, bQ, bR, g, bS, bT, aB, bU, bV int32
	var r, D, q, bW, aC, bX, aD, bY, bZ, Q, b0, b1, b2, b3, b4, E int32
	var b5, b6, b7, b8, b9, h, s, aE, aF, aG, ca, cb, cc, cd, ce, cf int32
	var cg, ae, ch, ci, af, aH, cj, F, j, R, ck, aI, cl, aJ, cm, cn int32
	var co, cp, cq, cr, aK, aL, cs, ag, ct, cu, aM, cv, cw, aN, ah, G int32
	var cx, aO, cy, cz, cA, aP, cB, cC, cD, cE, cF, cG, H, cH, cI, cJ int32
	var aQ, cK, cL, cM, cN, aR, aS, cO, S, T, aT, aU, cP, cQ, cR, aV int32
	var aW, e, U, ai, cS, aX, cT, cU, cV, cW, cX, aY, V, aj, cY, aZ int32
	var cZ, a0, c0, c1, a1, c2, c3, a2, ak, I, c4, a3, c5, c6, J, t int32
	var al, c7, u, c8, c9, a4, a5, da, W, X, db, a6, dc, dd, de, df int32
	var dg, a7, dh, di, Y, a8, dj, dk, dl, dm, dn, do, dp, a9, dq, dr int32
	var ba, K, ds, dt, am, bb, du, an, bc, ao, dv, bd, dw, dx, ap, dy int32
	var dz, dA, dB, dC, dD, dE, be, dF, dG, dH, bf, dI, Z, dJ, aa, bg int32
	var dK, dL, dM, dN, dO, w, dP, dQ, dR, dS, dT, dU, L, aq, ab, ar int32
	var bh, bi, dV, dW, dX, dY, dZ, d0, d1, as, d2, d3, x, ac, ad, at int32
	var d4, bj, bk, d5, d6, au, d7, d8, av, d9, ea, bl, eb, bm, ec, bn int32
	var bo, bp, ed, ee, ef, eg, eh, ei, y, ej, ek, el, bq, em, aw, en int32
	var eo, br, f, z, N, ep, eq, er, bs, es, i, O, et, bt, eu, ev int32
	var ew, ex, ey, ez, eA, bu, bv, eB, bw, eC, eD, bx, eE, eF, by, ax int32
	var P, eG, bz, eH, eI, eJ, k, l, n, o, p, eK, eL, eM, eN, eO int32
	var eP, A, eQ, eR, eS int32
	B = 0
	bA = m.G1
	if bA == 2 {
		goto n
	}
	c = l0
	d = l1
	ay = B
	az = B
	C = B
	aA = B
o:
	bL = m.G1
	if bL == 2 {
		goto p
	}
	g = B
q:
	bS = m.G1
	if bS == 0 {
		goto r
	}
	r = ay
	D = az
	q = aA
s:
	bW = m.G1
	if D != 0 {
		goto t
	}
	aC = 1
u:
	if aC != 0 {
		goto v
	}
w:
	cM = m.G1
	cN = m.G1
	if cN != 0 {
		goto x
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = int32(uint32(aR)>>22) & 127
	cO = *(*int32)(unsafe.Add(a, _consts[29]))
	S = aS
	T = aR
	aT = base.B2i32(aS != cO)
y:
	if aT != 0 {
		goto z
	}
	aU = 1
A:
	if aU != 0 {
		goto B
	}
	J = r
	t = S
	al = T
C:
	c7 = m.G1
	if c7 != 0 {
		goto D
	}
	u = base.B2i32(al&3145728 == 1048576)
E:
	c8 = m.G1
	if c8 == 0 {
		goto F
	}
	W = J
	X = t
G:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 5) != 0 {
		goto H
	}
	Z = W
I:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(g == 6) != 0 {
		goto J
	}
	aw = d
K:
	en = m.G1
	if en == 0 {
		goto L
	}
	br = Z
M:
	f = aw
	z = br
	N = X
c:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 7) != 0 {
		goto N
	}
O:
	er = m.G1
	if er == 0 {
		goto P
	}
	i = z
	O = N
Q:
	et = m.G1
	if O != 0 {
		goto R
	}
	bt = 1
S:
	if bt != 0 {
		goto T
	}
U:
	ex = m.G1
	ey = m.G1
	if ey != 0 {
		goto V
	}
	if i == 0 {
		goto b
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = base.B2i32(uint32(i) <= uint32(ez-eA))
W:
	if bu != 0 {
		goto X
	}
	bv = 1
Y:
	if bv != 0 {
		goto Z
	}
aa:
	eD = m.G1
	if eD == 0 {
		goto ab
	}
b:
	eJ = m.G1
	if eJ == 0 {
		goto ac
	}
ad:
	m.StepsLeft = b
	return
n:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 24
	bE = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(v)))
	bG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(v)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = bF
	d = bK
	ay = bG
	az = bH
	C = bI
	aA = bJ
	goto o
a:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = p
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(A))) = c
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = q
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 24
	m.StepsLeft = b
	return
p:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	g = bR
	goto q
r:
	bT = m.G0
	aB = bT - 16
	m.G0 = aB
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+92)))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = bV
	D = base.B2i32(bU != 1)
	q = aB
	goto s
t:
	aC = bW
	goto u
v:
	bX = m.G1
	aD = 0
	if base.B2i32(bX == aD)|base.B2i32(g == aD) != 0 {
		goto ae
	}
af:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 1) != 0 {
		goto ag
	}
ah:
	cL = m.G1
	if cL == 0 {
		goto b
	}
	goto w
ae:
	m.StepsLeft = b - 1
	Fn1467(m, c, r)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		k = d
		l = r
		n = D
		o = C
		p = 0
		goto a
	}
	goto af
ag:
	Q = 0
	b0 = m.G1
	if b0 == 2 {
		goto ai
	}
	h = c
	s = d
	aE = Q
	aF = Q
	aG = Q
aj:
	ca = m.G1
	if ca == 2 {
		goto ak
	}
	ae = Q
al:
	ch = m.G1
	if ch == 0 {
		goto am
	}
	F = aE
	j = aF
	R = aG
an:
	ck = m.G1
	if R != 0 {
		goto ao
	}
	aI = 1
ap:
	if aI != 0 {
		goto aq
	}
ar:
	co = m.G1
	cp = m.G1
	if cp != 0 {
		goto as
	}
	if j == 0 {
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aK = base.B2i32(uint32(j) <= uint32(cq-cr))
at:
	if aK != 0 {
		goto au
	}
	aL = 1
av:
	if aL != 0 {
		goto aw
	}
ax:
	cu = m.G1
	if cu == 0 {
		goto ay
	}
d:
	cA = m.G1
	if cA == 0 {
		goto az
	}
e:
	aQ = 1
	cK = m.G1
	if cK == aQ {
		k = d
		l = r
		n = D
		o = C
		p = aQ
		goto a
	}
	goto ah
ai:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 20
	b4 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	h = b5
	s = b6
	aE = b9
	aF = b7
	aG = b8
	goto aj
f:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aP
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(H))) = h
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = F
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 20
	goto e
ak:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ae = cg
	goto al
am:
	ci = m.G0
	af = ci - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = s
	aH = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+68))
	F = af
	j = aH
	R = base.B2i32(uint32(aH) <= uint32(cj))
	goto an
ao:
	aI = ck
	goto ap
aq:
	cl = m.G1
	aJ = 0
	if base.B2i32(cl == aJ)|base.B2i32(ae == aJ) != 0 {
		goto aA
	}
aB:
	cn = m.G1
	if cn == 0 {
		goto d
	}
	goto ar
aA:
	m.StepsLeft = b - 1
	Fn1426(m, h, s)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		aP = 0
		goto f
	}
	goto aB
as:
	aK = R
	goto at
au:
	aL = co
	goto av
aw:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(ae == 1) != 0 {
		goto aC
	}
aD:
	goto ax
aC:
	ag = 1
	m.StepsLeft = b - 1
	Fn1428(m, h, 0, j, ag)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == ag {
		aP = ag
		goto f
	}
	goto aD
ay:
	aM = s + 16
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if cv&32 != 0 {
		goto aE
	}
	aN = aM
aF:
	ah = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(ah) < uint32(j) {
		goto aG
	}
	G = j
aH:
	if G != 0 {
		goto aI
	}
aJ:
	if uint32(j) <= uint32(ah) {
		goto g
	}
	aO = j - G
	if aO == 0 {
		goto g
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)+12))
	base.MemoryFill(m, cy+G, int32(0), aO)
g:
	cz = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j + cz
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = F + 12
	goto d
aE:
	cw = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = cw
	goto aF
aG:
	G = ah
	goto aH
aI:
	cx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	base.MemoryCopy(m, cx, aN, G)
	goto aJ
az:
	m.G0 = F + 16
	goto e
x:
	S = D
	T = C
	aT = C
	goto y
z:
	aU = cM
	goto A
B:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 2) != 0 {
		goto aK
	}
aL:
	cR = m.G1
	if cR == 0 {
		goto aM
	}
	e = r
	U = S
	ai = T
aN:
	cS = m.G1
	if U != 0 {
		goto aO
	}
	aX = 1
aP:
	if aX != 0 {
		goto aQ
	}
aR:
	cW = m.G1
	if cW == 0 {
		goto aS
	}
	V = U
	aj = ai
aT:
	cY = m.G1
	if V != 0 {
		goto aU
	}
	aZ = 1
aV:
	if aZ != 0 {
		goto aW
	}
aX:
	c1 = m.G1
	if c1 == 0 {
		goto aY
	}
	J = e
	t = V
	al = aj
	goto C
aK:
	m.StepsLeft = b - 1
	Fn1507(m, c, r)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		k = d
		l = r
		n = S
		o = T
		p = 2
		goto a
	}
	goto aL
aM:
	aV = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = aW
	U = base.B2i32(uint32(aW) <= uint32(aV))
	ai = aV
	goto aN
aO:
	aX = cS
	goto aP
aQ:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(g == 3) != 0 {
		goto aZ
	}
a0:
	cV = m.G1
	if cV == 0 {
		goto b
	}
	goto aR
aZ:
	m.StepsLeft = b - 1
	Fn1426(m, c, d)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		k = d
		l = e
		n = U
		o = ai
		p = 3
		goto a
	}
	goto a0
aS:
	if e == 0 {
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = base.B2i32(uint32(e) <= uint32(cX-aY))
	aj = aY
	goto aT
aU:
	aZ = cY
	goto aV
aW:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 4) != 0 {
		goto a1
	}
a2:
	goto aX
a1:
	a0 = 1
	m.StepsLeft = b - 1
	Fn1428(m, c, 0, e, a0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == a0 {
		k = d
		l = e
		n = V
		o = aj
		p = 4
		goto a
	}
	goto a2
aY:
	a1 = d + 16
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if c2&32 != 0 {
		goto a3
	}
	a2 = a1
a4:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(ak) < uint32(e) {
		goto a5
	}
	I = e
a6:
	if I != 0 {
		goto a7
	}
a8:
	if uint32(e) <= uint32(ak) {
		goto h
	}
	a3 = e - I
	if a3 == 0 {
		goto h
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, c5+I, int32(0), a3)
h:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + c6
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = q + 12
	goto b
a3:
	c3 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = c3
	goto a4
a5:
	I = ak
	goto a6
a7:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, c4, a2, I)
	goto a8
D:
	u = al
	goto E
F:
	if u != 0 {
		f = d
		z = J
		N = t
		goto c
	}
	c9 = *(*int32)(unsafe.Add(a, _consts[30]))
	if c9 == t {
		f = d
		z = J
		N = t
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[31]))
	a5 = base.B2i32(a4 == t)
	if a4 == t {
		f = d
		z = J
		N = a5
		goto c
	}
	da = *(*int32)(unsafe.Add(a, _consts[6]))
	W = da
	X = a5
	goto G
H:
	a6 = 0
	dc = m.G1
	if dc == 2 {
		goto a9
	}
	Y = W
	a8 = a6
ba:
	dj = m.G1
	if dj == 2 {
		goto bb
	}
	a9 = a6
bc:
	dq = m.G1
	if dq == 0 {
		goto bd
	}
	K = a8
be:
	ds = m.G1
	if ds == 0 {
		goto bf
	}
	ao = Y
bg:
	dv = m.G1
	bd = 0
	if base.B2i32(dv == bd)|base.B2i32(a9 == bd) != 0 {
		goto bh
	}
bi:
	dx = m.G1
	if dx == 0 {
		goto bj
	}
	ap = ao
i:
	dy = m.G1
	if dy == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dI = m.G1
	if dI == 1 {
		k = d
		l = W
		n = X
		o = u
		p = 5
		goto a
	}
	Z = bf
	goto I
a9:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 8
	dg = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(a7)))
	di = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	Y = dh
	a8 = di
	goto ba
bl:
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 4
	dE = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ao
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = K
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 8
	bf = 0
	goto j
bb:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	a9 = dp
	goto bc
bd:
	dr = m.G0
	ba = dr - 16
	m.G0 = ba
	K = ba
	goto be
bf:
	if Y == 0 {
		goto bm
	}
	dt = *(*int32)(unsafe.Add(a, uint32(Y+68)))
	am = dt & 16777215
	bb = base.B2i32(255 < uint32(am))
	if bb == 0 {
		goto bn
	}
	bc = bb
bo:
	*(*int32)(unsafe.Add(a, uint32(K))) = am
	ao = bc
	goto bg
bm:
	ap = 2
	goto i
bn:
	du = *(*int32)(unsafe.Add(a, _consts[32]))
	m.StepsLeft = b - 1
	an = Fn3087(m, du, am)
	a = m.M
	b = m.StepsLeft
	if an != 2 {
		ap = an
		goto i
	}
	bc = an
	goto bo
bh:
	m.StepsLeft = b - 1
	Fn4013(m, 16795137, K)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto bl
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	m.G0 = K + 16
	bf = ap
	goto j
J:
	aa = 0
	bg = 2
	dK = m.G1
	if dK == bg {
		goto bp
	}
	L = d
	aq = Z
	ab = aa
	ar = bg
	bh = aa
	bi = aa
bq:
	dV = m.G1
	if dV == 2 {
		goto br
	}
	as = aa
bs:
	d2 = m.G1
	if d2 == 0 {
		goto bt
	}
	ac = aq
	ad = bh
	at = bi
bu:
	d4 = m.G1
	bj = 0
	if base.B2i32(d4 == bj)|base.B2i32(as == bj) != 0 {
		goto bv
	}
	au = ac
bw:
	d7 = m.G1
	if d7 == 0 {
		goto bx
	}
	av = ab
by:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(as == 1) != 0 {
		goto bz
	}
	bm = L
bA:
	ec = m.G1
	if ec == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	em = m.G1
	if em == 1 {
		k = d
		l = Z
		n = X
		o = u
		p = 6
		goto a
	}
	aw = bq
	goto K
bp:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 24
	dO = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(w)))
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	dS = *(*int32)(unsafe.Add(a, uint32(w)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	L = dP
	aq = dU
	ab = dQ
	ar = dR
	bh = dS
	bi = dT
	goto bq
l:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bp
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(y))) = L
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = at
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 24
	bq = 0
	goto k
br:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	as = d1
	goto bs
bt:
	d3 = m.G0
	x = d3 - 16
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = L
	ac = x + 12
	ad = x
	at = x + 8
	goto bu
bv:
	bk = 1
	m.StepsLeft = b - 1
	d5 = Fn8362(m, bk, ac, at, ab, ar)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == bk {
		bn = ac
		bo = ab
		bp = 0
		goto l
	}
	au = d5
	goto bw
bx:
	d8 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	av = d8
	goto by
bz:
	m.StepsLeft = b - 1
	ea = Fn8363(m, av, L, au)
	a = m.M
	b = m.StepsLeft
	bl = 1
	eb = m.G1
	if eb == bl {
		bn = au
		bo = av
		bp = bl
		goto l
	}
	bm = ea
	goto bA
bB:
	m.G0 = ad + 16
	bq = bm
	goto k
L:
	eo = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	br = eo
	goto M
N:
	m.StepsLeft = b - 1
	Fn1467(m, c, z)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		k = f
		l = z
		n = N
		o = u
		p = 7
		goto a
	}
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = f
	bs = *(*int32)(unsafe.Add(a, uint32(f)+12))
	es = *(*int32)(unsafe.Add(a, uint32(c)+68))
	i = bs
	O = base.B2i32(uint32(bs) <= uint32(es))
	goto Q
R:
	bt = et
	goto S
T:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(g == 8) != 0 {
		goto bC
	}
bD:
	ew = m.G1
	if ew == 0 {
		goto b
	}
	goto U
bC:
	m.StepsLeft = b - 1
	Fn1426(m, c, f)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		k = f
		l = i
		n = O
		o = u
		p = 8
		goto a
	}
	goto bD
V:
	bu = O
	goto W
X:
	bv = ex
	goto Y
Z:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(g == 9) != 0 {
		goto bE
	}
bF:
	goto aa
bE:
	bw = 1
	m.StepsLeft = b - 1
	Fn1428(m, c, 0, i, bw)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == bw {
		k = f
		l = i
		n = O
		o = u
		p = 9
		goto a
	}
	goto bF
ab:
	bx = f + 16
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if eE&32 != 0 {
		goto bG
	}
	by = bx
bH:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(ax) < uint32(i) {
		goto bI
	}
	P = i
bJ:
	if P != 0 {
		goto bK
	}
bL:
	if uint32(i) <= uint32(ax) {
		goto m
	}
	bz = i - P
	if bz == 0 {
		goto m
	}
	eH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryFill(m, eH+P, int32(0), bz)
m:
	eI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i + eI
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = q + 12
	goto b
bG:
	eF = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = eF
	goto bH
bI:
	P = ax
	goto bJ
bK:
	eG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, eG, by, P)
	goto bL
ac:
	m.G0 = q + 16
	goto ad
}
func Fn1748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aw = k
	ax = k
	ay = k
	a8 = F
	a9 = F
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
	ac = aw
	I = ax
	J = ay
	bf = a8
	G = a9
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
	aw = bv
	ax = bw
	ay = bx
	a8 = cJ
	a9 = cK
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
	ac = u
	I = aB
	J = bN
	bf = be
	G = base.I64_extend_i32_s(u)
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
	bP = *(*int32)(unsafe.Add(a, _consts[33]))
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
	b5 = Fn1753(m, e)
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
	cc = Fn1754(m, e)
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
	cg = Fn1755(m, e)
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
	Fn1719(m, am)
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
func Fn1994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bY = Fn1987(m, c, j, D)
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
	cb = Fn1987(m, c, h, S)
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
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[34]))))
	if z < cg {
		goto ac
	}
ad:
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[35]))))
	if z < ci {
		goto ae
	}
af:
	ba = i + 16388
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[36]))))
	if z < ck {
		goto ag
	}
ah:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[37]))))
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
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[34]))) = uint16(ch)
	goto ad
ae:
	cj = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[35]))) = uint16(cj)
	goto af
ag:
	cl = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[36]))) = uint16(cl)
	goto ah
ai:
	cn = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+uint32(_consts[37]))) = uint16(cn)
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
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 16947300
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 69602
	*(*int32)(unsafe.Add(a, uint32(g))) = 16838181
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
	Fn1658(m, 11, 16913046, g)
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
func Fn2076(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = e
	q = e
	r = e
	s = e
	t = e
	bY = bX
	bZ = bX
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
	p = ci
	q = cj
	r = ck
	s = cl
	t = cm
	bY = dt
	bZ = ds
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
	cF = Fn2076(m, h, H)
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
		at = p
		au = q
		av = r
		aw = s
		ax = t
		aB = C
		aC = az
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
	cK = Fn2136(m, l, y)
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
		at = p
		au = q
		av = r
		aw = s
		ax = t
		aB = C
		aC = aA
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
	cQ = Fn2137(m, j)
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
		at = p
		au = q
		av = r
		aw = s
		ax = t
		aB = D
		aC = a1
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
		at = ac
		au = ad
		av = ae
		aw = af
		ax = ag
		aB = a2
		aC = a3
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
func Fn2395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aG = 18699764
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
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[38]))))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+uint32(_consts[38]))))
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
	af = 18699764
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
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[38]))))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[38]))))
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
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[38]))))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(at)+uint32(_consts[38]))))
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
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[38]))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[38]))))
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
func Fn2397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	az = i
	R = i
	G = i
	S = i
	P = 0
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
	D = G
	E = P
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
	ai = D
	av = E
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
	ar = e
	as = ai
	at = H
	aw = aV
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
	az = b3
	R = b4
	G = b5
	S = b6
	P = dg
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
	ck = Fn2311(m, k, F, aE, aE)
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
		v = aD
		w = R
		x = G
		y = S
		A = P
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
	cp = Fn1684(m, aa, 56)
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
		v = l
		w = R
		x = G
		y = S
		A = P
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
		ar = R
		as = G
		at = S
		aw = P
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
		ai = G
		av = P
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
	D = br
	E = base.I64_extend_i32_u(br)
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
	cB = Fn1684(m, k, E)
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
		v = l
		w = e
		x = D
		y = H
		A = E
		z = 2
		goto a
	}
	aI = cB
	goto ar
F:
	m.StepsLeft = b - 1
	cF = Fn1669(m, E)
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
		v = l
		w = e
		x = D
		y = H
		A = E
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
		ai = D
		av = E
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
	cQ = Fn1684(m, k, Z)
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
		v = l
		w = e
		x = ai
		y = H
		A = Z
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
	cV = Fn2244(m, g, Y, c, l, Y, Y, Y, 131072, Y)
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
		v = l
		w = ar
		x = as
		y = at
		A = aw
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
	c0 = Fn2240(m, g, O, au)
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
		v = l
		w = ar
		x = as
		y = at
		A = aw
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
	Fn2120(m, k, O, bO)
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
		v = l
		w = ar
		x = as
		y = at
		A = aw
		z = 7
		goto a
	}
	goto aB
ah:
	m.G0 = o + 32
	goto ai
}
func Fn2416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bd, be, bf, bg, bh, c, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var br, bs, bt, bu, bv, bw, v, L, ad, au, w, N, av, aw, ax, ay int32
	var az, aA, aB, aC, aD, bx, by, bz, bA, bB, bC, bD, x, bE, bF, aE int32
	var bG, bH, aF, bI, ae, y, f, z, O, bJ, P, bK, aG, af, aH, aI int32
	var aJ, n, A, k, i, aK, o, e, j, h, bL, ag, bM, bN, aL, bO int32
	var bP, Q, B, bQ, aM, aN, aO, bR, bS, l, bT, bU, bV, ah, aP, bW int32
	var R, C, p, bX, aQ, bY, bZ, aR, b0, ai, b1, S, b2, aS, q, aT int32
	var aU, aV, aj, b3, b4, b5, T, b6, b7, b8, aW, aX, b9, ak, D, r int32
	var ca, E, cb, cc, cd, al, ce, cf, aY, aZ, am, U, an, cg, a0, ch int32
	var a1, ci, a2, cj, a3, a4, V, ao, W, ck, a5, ap, cl, cm, s, F int32
	var t, u, cn, a6, co, cp, cq, cr, cs, a7, a8, a9, ba, aq, ar, as int32
	var at, ct, bb, G, H, I, J, K, cu, bc, cv, X, Y, Z, aa, ab int32
	var ac, cw, cx, cy, cz, cA, cB, d, cC, cD, cE int32
	g = 0
	bd = m.G1
	if bd == 2 {
		goto h
	}
	v = l0
	L = l1
	ad = l2
	au = l3
	w = l4
	N = l5
	av = g
	aw = g
	ax = g
	ay = g
	az = g
	aA = g
	aB = g
	aC = g
	aD = g
i:
	bx = m.G1
	if bx == 2 {
		goto j
	}
	x = g
k:
	bE = m.G1
	if bE == 0 {
		goto l
	}
	ae = L
	y = ay
	f = az
	z = aB
	O = aC
m:
	bJ = m.G1
	if bJ == 0 {
		goto n
	}
	aH = ae
	aI = av
	aJ = aA
	n = O
o:
	A = aH
	k = au
	i = aI
	aK = aw
	o = ax
	e = y
	j = aJ
	h = aD
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = m.G1
	if bL != 0 {
		goto q
	}
	ag = base.B2i32(w == 0)
r:
	bM = m.G1
	if bM == 0 {
		goto s
	}
	Q = ag
	B = o
t:
	bQ = m.G1
	aM = 0
	if base.B2i32(bQ == aM)|base.B2i32(x == aM) != 0 {
		goto u
	}
	l = j
v:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	R = i
	C = Q
	p = B
x:
	bX = m.G1
	if C != 0 {
		goto y
	}
	aQ = 1
z:
	if aQ != 0 {
		goto A
	}
	S = R
B:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
	aT = S
	aU = C
D:
	aV = aT
	aj = aU
E:
	b3 = m.G1
	if b3 == 0 {
		goto F
	}
	T = aV
G:
	b6 = m.G1
	if b6 == 0 {
		goto H
	}
	ak = T
	D = aj
	r = p
I:
	ca = m.G1
	if ca == 0 {
		goto J
	}
	E = ak
K:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(x == 2) != 0 {
		goto L
	}
M:
	cd = m.G1
	if cd == 0 {
		am = E
		U = D
		an = r
		goto d
	}
	al = E
N:
	ce = m.G1
	if ce == 0 {
		goto O
	}
	aZ = al
P:
	am = aZ
	U = D
	an = r
d:
	cg = m.G1
	if cg == 0 {
		goto Q
	}
	V = am
	ao = U
	W = an
R:
	ck = m.G1
	if ck == 0 {
		goto S
	}
	s = V
	F = ao
	t = W
	u = h
T:
	cn = m.G1
	if F != 0 {
		goto U
	}
	a6 = 1
V:
	if a6 != 0 {
		goto W
	}
X:
	cr = m.G1
	if cr == 0 {
		goto Y
	}
	a9 = s
	ba = F
Z:
	aq = a9
	ar = ba
	as = t
	at = u
e:
	ct = m.G1
	if ct != 0 {
		goto aa
	}
	bb = e
ab:
	G = bb
	H = ar
	I = as
	J = l
	K = at
a:
	cu = m.G1
	if cu == 0 {
		goto ac
	}
c:
	cv = m.G1
	if cv == 0 {
		goto ad
	}
ae:
	m.StepsLeft = b
	return
h:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 60
	bh = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	br = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = bi
	L = bw
	ad = bj
	au = bk
	w = bl
	N = bm
	av = bn
	aw = bo
	ax = bp
	ay = bq
	az = br
	aA = bs
	aB = bt
	aC = bu
	aD = bv
	goto i
b:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = ac
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ab
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 60
	m.StepsLeft = b
	return
j:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	x = bD
	goto k
l:
	bF = m.G0
	aE = bF - 16
	m.G0 = aE
	bG = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aF = 0
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(L)+28)))
	ae = base.B2i32(bI&128 == aF)
	y = bG
	f = bH
	z = aE
	O = aF
	goto m
n:
	if ae != 0 {
		af = O
		goto f
	}
	if y == 0 {
		goto c
	}
	P = y
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(P)+55)))
	if bK&3 == 2 {
		goto ag
	}
	aG = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if aG != 0 {
		P = aG
		goto af
	}
	af = O
f:
	if y == 0 {
		goto c
	}
	aH = w
	aI = 0
	aJ = -1
	n = af
	goto o
ag:
	af = P
	goto f
q:
	ag = aK
	goto r
s:
	if ag == 0 {
		goto ah
	}
	bO = base.B2i32(e == n)
	if e == n {
		G = i
		H = bO
		I = o
		J = j
		K = h
		goto a
	}
ai:
	bP = base.B2i32(k == N)
	if k == N {
		G = i
		H = bP
		I = o
		J = j
		K = h
		goto a
	}
	Q = z + 12
	B = 0
	goto t
ah:
	bN = base.B2i32(e == n)
	if e == n {
		G = i
		H = bN
		I = o
		J = j
		K = h
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if aL != 0 {
		goto ai
	}
	G = i
	H = aL
	I = o
	J = j
	K = h
	goto a
u:
	aN = 0
	aO = 1
	m.StepsLeft = b - 1
	bR = Fn2439(m, v, e, ad, aN, aO, Q, i, j)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == aO {
		X = i
		Y = Q
		Z = B
		aa = j
		ab = h
		ac = aN
		goto b
	}
	l = bR
	goto v
w:
	if w == 0 {
		ah = B
		goto g
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+55)))
	if bU&2048 == 0 {
		ah = B
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	ah = bV
g:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+108))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+112))
	R = aP
	C = base.B2i32(aP < bW)
	p = ah
	goto x
y:
	aQ = bX
	goto z
A:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(x == 1) != 0 {
		goto aj
	}
	ai = R
ak:
	b1 = m.G1
	if b1 == 0 {
		aV = ai
		aj = C
		goto E
	}
	S = ai
	goto B
aj:
	m.StepsLeft = b - 1
	bZ = Fn1858(m, f, 142, k, l, p)
	a = m.M
	b = m.StepsLeft
	aR = 1
	b0 = m.G1
	if b0 == aR {
		X = R
		Y = C
		Z = p
		aa = l
		ab = h
		ac = aR
		goto b
	}
	ai = bZ
	goto ak
C:
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = S + 1
	aS = *(*int32)(unsafe.Add(a, uint32(f)+104))
	q = aS + S*20
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(q))) = 142
	aT = q
	aU = aS
	goto D
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4)+83)))
	T = b5
	goto G
H:
	if T != 0 {
		am = T
		U = aj
		an = p
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+104))
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	aW = b7 + b8*20
	aX = aW - 19
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	ak = aX
	D = base.B2i32(b9 == 0)
	r = aW
	goto I
J:
	if D != 0 {
		al = ak
		goto N
	}
	E = r - 20
	goto K
L:
	m.StepsLeft = b - 1
	Fn1848(m, f, E, e, -6)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		X = E
		Y = D
		Z = r
		aa = l
		ab = h
		ac = 2
		goto b
	}
	goto M
O:
	cf = 250
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(cf)
	aY = r - 4
	*(*int32)(unsafe.Add(a, uint32(aY))) = e
	aZ = aY
	goto P
Q:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+108))
	if 0 < a0 {
		goto al
	}
	a3 = U
am:
	a4 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	V = base.B2i32(a4 == 0)
	ao = a3
	W = a4
	goto R
al:
	ch = *(*int32)(unsafe.Add(a, uint32(f)+104))
	a1 = ch + a0*20 - 18
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(e)+55)))
	if ci&8 != 0 {
		goto an
	}
	a2 = 52
ao:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(e+a2))))
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(cj)
	a3 = a1
	goto am
an:
	a2 = 50
	goto ao
S:
	if V != 0 {
		aq = V
		ar = ao
		as = W
		at = h
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(ap)+68))
	cm = *(*int32)(unsafe.Add(a, uint32(ap)+64))
	s = W ^ -1
	F = base.B2i32(0 <= cl+cm)
	t = ap
	u = a5
	goto T
U:
	a6 = cn
	goto V
W:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(x == 3) != 0 {
		goto ap
	}
aq:
	cq = m.G1
	if cq == 0 {
		aq = s
		ar = F
		as = t
		at = u
		goto e
	}
	goto X
ap:
	m.StepsLeft = b - 1
	Fn2437(m, t, u, s)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		X = s
		Y = F
		Z = t
		aa = l
		ab = u
		ac = 3
		goto b
	}
	goto aq
Y:
	cs = *(*int32)(unsafe.Add(a, uint32(t)+72))
	a7 = cs + s<<2
	a8 = *(*int32)(unsafe.Add(a, uint32(u)+108))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a8
	a9 = a8
	ba = a7
	goto Z
aa:
	bb = aq
	goto ab
ac:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if bc != 0 {
		A = A + 4
		k = k + 1
		i = G
		aK = H
		o = I
		e = bc
		j = J
		h = K
		goto p
	}
	goto c
ad:
	m.G0 = z + 16
	goto ae
}
func Fn2454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bY = Fn1684(m, d, aD)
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
	b1 = int32(*(*int8)(unsafe.Add(a, uint32(al)+uint32(_consts[39]))))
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
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aY&255)+uint32(_consts[38]))))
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
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[38]))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+uint32(_consts[38]))))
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
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(as)+uint32(_consts[38]))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+uint32(_consts[38]))))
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
	cm = Fn2292(m, i, 26, I, J, H)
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
	Fn1725(m, X, 16816531, E)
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
	Fn1663(m, d, c)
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
	cD = *(*int32)(unsafe.Add(a, _consts[40]))
	ae = base.B2i32(cD == 0)
	goto K
L:
	if ae != 0 {
		bt = ae
		bu = K
		goto R
	}
	cF = *(*int32)(unsafe.Add(a, _consts[41]))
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
	cK = 18699368
	cL = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, _consts[42])) = cL - aB
	cM = 18699404
	cN = *(*int32)(unsafe.Add(a, _consts[43]))
	br = cN - 1
	*(*int32)(unsafe.Add(a, _consts[43])) = br
	bs = br
	goto Q
S:
	cP = *(*int32)(unsafe.Add(a, _consts[44]))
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
func Fn2460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aH = k
	ah = k
	ai = k
	p = k
	F = 0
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
	K = x
	z = p
	aC = F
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
	ax = au
	ay = z
	G = aE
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
	aH = bz
	ah = bA
	ai = bB
	p = bC
	F = cH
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
	bT = Fn1858(m, c, 72, s, i, aO)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		W = r
		X = s
		Y = t
		Z = J
		aa = ah
		ab = ai
		ac = p
		ag = F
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
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[39]))))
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
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+uint32(_consts[39]))))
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
	b4 = Fn9845(m, g, 16946245)
	a = m.M
	b = m.StepsLeft
	aX = b4 & 1073741823
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(g+aX))))
	m.StepsLeft = b - 1
	b6 = Fn1838(m, g, aS, aX+base.B2i32(b5 != 0), 1)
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
		ax = x
		ay = p
		G = ae
		goto c
	}
	if ae != int64(-9223372036854775807-1) {
		av = n
		aw = l
		R = h
		S = w
		ax = x
		ay = p
		G = ae
		goto c
	}
	aB = ae
f:
	if j == 0 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	y = a0
	K = 16783083
	z = base.B2i32(a0 == 0)
	aC = aB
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
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+uint32(_consts[38]))))
	N = b9
	A = a3
g:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+uint32(_consts[38]))))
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
	aq = 17013876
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
	a1 = 16783084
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
	A = 16783084
	goto g
ag:
	aq = 16958676
	goto ah
B:
	m.StepsLeft = b - 1
	Fn1725(m, n, 16917886, f)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cc = m.G1
	if cc == a8 {
		W = n
		X = ar
		Y = h
		Z = as
		aa = at
		ab = j
		ac = z
		ag = aC
		ad = a8
		goto b
	}
	goto C
E:
	m.StepsLeft = b - 1
	cf = Fn1919(m, j, f+24)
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
	cj = Fn1858(m, c, 154, B, i, C)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		W = O
		X = B
		Y = C
		Z = P
		aa = au
		ab = j
		ac = z
		ag = aE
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
	cs = Fn1858(m, c, 73, U, i, V)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		W = T
		X = U
		Y = V
		Z = az
		aa = ax
		ab = j
		ac = ay
		ag = bo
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
func Fn2483(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, az, aA, aB, aC, aD, v, aE, aF, aG, aH, d, f, X, Y, aI int32
	var aJ, aK, aL, aM, aN, aO, i, aP, Z, aa, H, k, c, aQ, aR, aS int32
	var ab, aT, aU, aV, aW, ac, aX, aY, g, w, aZ, ad, a0, a1, ae, a2 int32
	var a3, I, a4, J, a5, a6, af, a7, ag, a8, x, y, K, a9, L, ba int32
	var bb, N, bc, z, O, P, bd, be, bf, ah, bg, l, n, ai, aj, bh int32
	var ak, o, p, bi, al, bj, bk, bl, am, an, bm, ao, bn, bo, A, Q int32
	var bp, bq, br, bs, bt, bu, R, bv, bw, bx, h, B, C, by, bz, bA int32
	var bB, bC, bD, bE, S, bF, bG, bH, ap, bI, bJ, bK, bL, aq, bM, bN int32
	var ar, bO, as, bP, bQ, bR, bS, bT, bU, T, bV, bW, bX, bY, bZ, U int32
	var D, b0, at, au, b1, av, V, b2, E, b3, aw, W, b4, ax, F, b5 int32
	var ay, e, b6, q, r, s, t, u, b7, b8, b9, ca, cb, cc, G, cd int32
	var ce, cf int32
	_, _ = bI, bN
	j = 0
	az = m.G1
	if az == 2 {
		goto g
	}
	d = l0
	f = l1
	X = j
	Y = j
h:
	aI = m.G1
	if aI == 2 {
		goto i
	}
	i = j
j:
	aP = m.G1
	if aP == 0 {
		goto k
	}
	H = j
	k = X
	c = Y
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
	ab = H
n:
	aT = m.G1
	if aT == 0 {
		goto o
	}
	g = f
	w = k
p:
	aZ = m.G1
	ad = 0
	if base.B2i32(aZ == ad)|base.B2i32(i == ad) != 0 {
		goto q
	}
	ae = w
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	J = ae
t:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	ag = d
v:
	a8 = m.G1
	if a8 == 0 {
		goto w
	}
	x = ag
	y = g
	K = J
x:
	a9 = m.G1
	if a9 == 0 {
		goto y
	}
	z = y
	O = K
	P = c
z:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	ah = x
B:
	bg = m.G1
	if bg == 0 {
		goto C
	}
	l = ah
	n = z
	ai = O
	aj = P
D:
	bh = m.G1
	if bh == 0 {
		goto E
	}
	o = ai
	p = aj
F:
	bi = m.G1
	if o != 0 {
		goto G
	}
	al = 1
H:
	if al != 0 {
		goto I
	}
	an = o
J:
	bm = m.G1
	if bm == 0 {
		goto K
	}
	A = n
	Q = an
L:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	bZ = m.G1
	if bZ == 0 {
		goto O
	}
	U = A
	D = p
P:
	b0 = m.G1
	if b0 == 0 {
		goto Q
	}
	ax = D
R:
	F = ax
d:
	b5 = m.G1
	if b5 != 0 {
		goto S
	}
	ay = 0
T:
	e = ay
a:
	b6 = m.G1
	if b6 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	aF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	d = aE
	f = aF
	X = aG
	Y = aH
	goto h
c:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = u
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(G))) = q
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = t
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	m.StepsLeft = b
	return 0
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	i = aO
	goto j
k:
	Z = 1
	aa = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = aa & Z
	k = aa
	c = Z
	goto l
m:
	if H != 0 {
		e = c
		goto a
	}
	if k&2 != 0 {
		goto V
	}
W:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	ab = aS - 43
	goto n
V:
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+22)))
	if aR != 0 {
		e = c
		goto a
	}
	goto W
o:
	switch ab {
	case 0, 1:
	case 2, 3, 8, 9, 115, 129, 132, 134:
		e = c
		goto a
	default:
		F = c
		goto d
	case 6:
		l = d
		n = f
		ai = k
		aj = c
		goto D
	case 7:
		x = d
		y = f
		K = k
		goto x
	case 10, 11, 12, 13, 14, 15:
		U = f
		D = c
		goto P
	case 125:
		goto X
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ac == 0 {
		e = c
		goto a
	}
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	if aX != 0 {
		e = c
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	g = aY
	w = ac
	goto p
X:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aU != aV {
		e = c
		goto a
	}
	aW = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(aW)
	m.StepsLeft = b
	return 2
q:
	m.StepsLeft = b - 1
	a0 = Fn1844(m, d, w)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		q = d
		r = g
		s = w
		t = c
		u = 0
		goto c
	}
	ae = a0
	goto r
s:
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	if a3 == 0 {
		e = c
		goto a
	}
	I = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(I)
	a4 = base.B2i32(g == I)
	if g == I {
		e = c
		goto a
	}
	J = a4
	goto t
u:
	m.StepsLeft = b - 1
	a6 = Fn1844(m, d, g)
	a = m.M
	b = m.StepsLeft
	af = 1
	a7 = m.G1
	if a7 == af {
		q = d
		r = g
		s = J
		t = c
		u = af
		goto c
	}
	ag = a6
	goto v
w:
	m.StepsLeft = b
	return 1
y:
	if K&4096 != 0 {
		e = c
		goto a
	}
	L = 1
	ba = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bb <= 0 {
		e = L
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)+12))
	bc = base.B2i32(N == 0)
	if N == 0 {
		e = L
		goto a
	}
	z = N
	O = bc
	P = L
	goto z
A:
	m.StepsLeft = b - 1
	be = Fn1844(m, x, z)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		q = x
		r = z
		s = O
		t = P
		u = 2
		goto c
	}
	ah = be
	goto B
C:
	m.StepsLeft = b
	return 1
E:
	ak = *(*int32)(unsafe.Add(a, uint32(n)+12))
	o = base.B2i32(ak == 0)
	p = ak
	goto F
G:
	al = bi
	goto H
I:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 3) != 0 {
		goto Y
	}
	am = o
Z:
	an = am
	goto J
Y:
	m.StepsLeft = b - 1
	bk = Fn1844(m, l, p)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		q = l
		r = n
		s = o
		t = p
		u = 3
		goto c
	}
	am = bk
	goto Z
K:
	ao = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	A = bo
	Q = bn
	goto L
M:
	bq = m.G1
	if bq == 2 {
		goto aa
	}
	h = l
	B = A
	C = Q
ab:
	by = m.G1
	if by == 2 {
		goto ac
	}
	S = j
ad:
	bF = m.G1
	if bF == 0 {
		goto ae
	}
af:
	bH = m.G1
	ap = 0
	if base.B2i32(bH == ap)|base.B2i32(S == ap) != 0 {
		goto ag
	}
ah:
	bK = m.G1
	if bK == 0 {
		goto ai
	}
aj:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(S == 1) != 0 {
		goto ak
	}
b:
	bY = m.G1
	if bY == 1 {
		q = l
		r = A
		s = Q
		t = p
		u = 4
		goto c
	}
	goto N
aa:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 12
	bu = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(R)))
	bw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(R)+8))
	h = bv
	B = bx
	C = bw
	goto ab
e:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = as
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(T))) = h
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = B
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 12
	goto b
ac:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	S = bE
	goto ad
ae:
	if C == 0 {
		goto b
	}
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(h)+20)))
	if bG != 0 {
		goto b
	}
	goto af
ag:
	m.StepsLeft = b - 1
	bI = Fn1844(m, h, C)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		as = 0
		goto e
	}
	goto ah
ai:
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(h)+20)))
	if bL == 0 {
		goto b
	}
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+20)) = uint16(aq)
	if B == aq {
		goto b
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	bN = Fn1844(m, h, B)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bO = m.G1
	if bO == ar {
		as = ar
		goto e
	}
	goto b
O:
	m.StepsLeft = b
	return 1
Q:
	at = *(*int32)(unsafe.Add(a, uint32(U)+16))
	au = *(*int32)(unsafe.Add(a, uint32(U)+12))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if b1 != 168 {
		E = D
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(au)+44))
	if av == 0 {
		E = D
		goto f
	}
	V = 1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+43)))
	if b2 == V {
		e = V
		goto a
	}
	E = V
f:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if b3 != 168 {
		F = E
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(at)+44))
	if aw == 0 {
		F = E
		goto d
	}
	W = 1
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+43)))
	if b4 == W {
		e = W
		goto a
	}
	ax = W
	goto R
S:
	ay = F
	goto T
U:
	m.StepsLeft = b
	return e
}
func Fn2788(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	cc = Fn1677(m, w, aV)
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
	cA = Fn1677(m, S, T)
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
	cT = Fn1677(m, x, bd)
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
	dh = Fn1677(m, V, W)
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
	Fn1800(m, C, h, g, bq, -1)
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
	dD = *(*int32)(unsafe.Add(a, _consts[45]))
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
	dG = Fn1668(m)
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
	dL = Fn1669(m, O)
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
	Fn1730(m, L)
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
	Fn1725(m, aE, 16779118, 0)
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
	Fn1800(m, C, F, aH, 0, 1147)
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
func Fn3194(m *base.Module, l0 int32) int32 {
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
	c1 = *(*int32)(unsafe.Add(a, _consts[46]))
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
	c3 = Fn3063(m, as, x)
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
	Fn3067(m, f, 0, x, at, f)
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
	ds = *(*int32)(unsafe.Add(a, _consts[47]))
	av = ds
	goto aC
aD:
	m.StepsLeft = b - 1
	du = Fn4473(m, av, 24, 18081180)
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
	dA = Fn7492(m, a7, 18081252, a4)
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
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = bK
	dP = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	m.StepsLeft = b - 1
	dQ = Fn8588(m, dP)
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
	dT = *(*int32)(unsafe.Add(a, _consts[46]))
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
	dV = Fn3063(m, ax, ay)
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
	d2 = Fn8777(m, B)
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
	if aB == 18081180 {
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
	Fn4019(m, O, 18081180)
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
	ew = Fn7500(m, aC, L)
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
	Fn4467(m, j, L)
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
	Fn4020(m, j, 16796388)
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
	eS = Fn3077(m, z, B)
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
	fg = Fn7303(m, aK)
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
	if aP == 18081180 {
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
	Fn4019(m, V, 18081180)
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
	fZ = Fn7500(m, aQ, T)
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
	Fn4467(m, k, T)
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
	Fn4020(m, k, 16796388)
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
func Fn3342(m *base.Module, l0 int32) int32 {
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
	bu = Fn6098(m, k)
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
	bG = Fn6098(m, k)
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
		bQ = *(*int32)(unsafe.Add(a, _consts[48]))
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
	bS = Fn3252(m, L, ao, ao)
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
	bY = Fn3274(m, aq, 2, 4, 0, 66)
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
func Fn3358(m *base.Module, l0 int32) int32 {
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
	Y = 17965596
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
	ct = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = ct
	fe = *(*int32)(unsafe.Add(a, uint32(ct+28)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe+12)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff+328)))
	a6 = fg
	a7 = a5
	goto aZ
a0:
	m.StepsLeft = b - 1
	fi = Fn4474(m, a6, a3, a4, Y)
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
	fy = *(*int32)(unsafe.Add(a, _consts[49]))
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
	fA = Fn6068(m, aa)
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
	F = 16811245
	a8 = 1786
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
	fV = Fn3433(m, ac, cB, 10)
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
	fY = Fn7940(m, F)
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
	Fn8682(m, ae, ba, a8, a9, cD)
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
	gv = Fn3433(m, ah, cF, 10)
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
	aj = 16797385
	G = 16811245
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
	g0 = Fn7940(m, aj)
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
	g3 = Fn7940(m, G)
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
	Fn8729(m, bf, al, bg)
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
	hi = *(*int32)(unsafe.Add(a, _consts[50]))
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
	hB = *(*int32)(unsafe.Add(a, _consts[46]))
	ao = hB
	t = cO
	goto bB
bJ:
	cO = int32(uint32(cN)>>15) & 127
	goto bK
bC:
	m.StepsLeft = b - 1
	hD = Fn3063(m, ao, t)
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
	Fn3067(m, k, 0, t, bo, k)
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
	hW = *(*int32)(unsafe.Add(a, _consts[51]))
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
	ig = *(*int32)(unsafe.Add(a, _consts[46]))
	aq = ig
	u = cZ
	goto bS
b0:
	cZ = int32(uint32(cY)>>15) & 127
	goto b1
bT:
	m.StepsLeft = b - 1
	ii = Fn3063(m, aq, u)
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
	Fn3067(m, l, 0, u, bv, l)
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
	iI = *(*int32)(unsafe.Add(a, uint32(I)+4))
	iJ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(I)+12))
	iL = *(*int32)(unsafe.Add(a, uint32(I)+16))
	c7 = iH
	c8 = iI
	c9 = iJ
	by = iL
	as = iK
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
	iV = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	iW = Fn4579(m, 24)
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
	iZ = Fn4463(m, J, 8199, 24)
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
	dd = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = dd
	ax = dd
	goto cf
cg:
	m.StepsLeft = b - 1
	i4 = Fn4462(m, ax, aw, 7, 24)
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
	i8 = Fn4537(m, 0, 4)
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
	jn = *(*int32)(unsafe.Add(a, _consts[52]))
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
	jG = *(*int32)(unsafe.Add(a, _consts[46]))
	aA = jG
	w = dn
	goto cx
cF:
	dn = int32(uint32(dm)>>15) & 127
	goto cG
cy:
	m.StepsLeft = b - 1
	jI = Fn3063(m, aA, w)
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
	Fn3067(m, n, 0, w, bK, n)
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
	j8 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	j9 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(O)+12))
	kb = *(*int32)(unsafe.Add(a, uint32(O)+16))
	dv = j7
	dw = j8
	dx = j9
	bN = kb
	aC = ka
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
	kl = *(*int32)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	km = Fn4579(m, 24)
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
	kp = Fn4463(m, P, 8199, 24)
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
	dB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = dB
	aH = dB
	goto cU
cV:
	m.StepsLeft = b - 1
	ku = Fn4462(m, aH, aG, 7, 24)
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
	ky = Fn4537(m, 0, 4)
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
	k3 = Fn4592(m, 48)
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
	k6 = Fn4592(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 18082736
	*(*int64)(unsafe.Add(a, uint32(y))) = 770
	dO = y
	goto t
av:
	*(*int32)(unsafe.Add(a, uint32(c+56))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+48))) = b0
	lk = *(*int32)(unsafe.Add(a, _consts[53]))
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
	lD = Fn4745(m, z, aM)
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
	lJ = Fn4745(m, S, b4)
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
	lX = *(*int32)(unsafe.Add(a, _consts[54]))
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
	mh = Fn4745(m, A, aQ)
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
	mn = Fn4745(m, T, ca)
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
	mR = Fn4592(m, 48)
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
	mU = Fn4592(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = 18082744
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
	no = *(*int32)(unsafe.Add(a, _consts[55]))
	aV = no
	goto d2
d3:
	m.StepsLeft = b - 1
	nq = Fn4463(m, aV, 8, 40)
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
	nV = *(*int32)(unsafe.Add(a, _consts[55]))
	aX = nV
	goto ec
ed:
	m.StepsLeft = b - 1
	nX = Fn4463(m, aX, 8, 40)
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
	os = Fn4592(m, 48)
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
	ov = Fn4592(m, 24)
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
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = 18082736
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
func Fn3495(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, aU, aV, aW, aX, aY, L, aZ, a0, a1, a2, f, ap, x, aq, a3 int32
	var a4, a5, a6, a7, a8, a9, g, ba, ar, y, bb, bc, N, q, bd, as int32
	var at, be, bf, bg, bh, bi, au, bj, bk, d, av, bl, bm, bn, bo, bp int32
	var bq, br, r, bs, z, bt, aw, ax, ac, bu, ay, bv, bw, ad, bx, h int32
	var az, by, bz, j, bA, bB, bC, aA, bD, ae, bE, O, bF, bG, bH, af int32
	var bI, P, bJ, bK, bL, ag, bM, s, Q, bN, aB, bO, bP, aC, bQ, A int32
	var B, C, bR, bS, bT, bU, bV, bW, aD, bX, bY, bZ, t, b0, c, b1 int32
	var b2, R, b3, aE, b4, b5, b6, b7, b8, aF, b9, ca, e, aG, cb, cc int32
	var cd, ce, cf, cg, ch, u, ci, D, cj, aH, aI, ah, ck, aJ, cl, cm int32
	var ai, cn, i, aK, co, cp, k, cq, cr, cs, aL, ct, aj, cu, S, cv int32
	var cw, cx, ak, cy, T, cz, cA, cB, al, cC, v, U, cD, aM, cE, cF int32
	var aN, cG, E, F, G, cH, cI, cJ, cK, cL, cM, aO, cN, cO, cP, w int32
	var aP, cQ, H, cR, aQ, cS, cT, cU, am, cV, I, cW, cX, V, aR, cY int32
	var cZ, c0, an, c1, J, c2, c3, W, c4, aS, c5, c6, c7, ao, c8, X int32
	var c9, da, db, Y, Z, dc, dd, de, aa, df, dg, dh, aT, di, l, n int32
	var o, p, dj, dk, dl, dm, dn, do, ab, dp, dq, dr int32
	K = 0
	aU = m.G1
	if aU == 2 {
		goto j
	}
	f = l0
	ap = K
	x = K
	aq = K
k:
	a3 = m.G1
	if a3 == 2 {
		goto l
	}
	g = K
m:
	ba = m.G1
	if ba == 0 {
		goto n
	}
	N = ap
	q = aq
o:
	bd = m.G1
	as = 0
	if base.B2i32(bd == as)|base.B2i32(g == as) != 0 {
		goto p
	}
	c = N
q:
	b1 = m.G1
	if b1 == 0 {
		goto r
	}
	R = f
s:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	H = R
u:
	cR = m.G1
	if c != 0 {
		goto v
	}
	aQ = 1
w:
	if aQ != 0 {
		goto x
	}
	I = H
y:
	cW = m.G1
	cX = m.G1
	if cX != 0 {
		goto z
	}
	V = base.B2i32(c&3 == 0)
A:
	if V != 0 {
		goto B
	}
	aR = 1
C:
	if aR != 0 {
		goto D
	}
	J = I
E:
	c2 = m.G1
	if c2 == 0 {
		goto F
	}
	W = V
G:
	c4 = m.G1
	if W != 0 {
		goto H
	}
	aS = 1
I:
	if aS != 0 {
		goto J
	}
	X = J
K:
	c9 = m.G1
	if c9 == 0 {
		goto L
	}
	Y = c
	Z = W
M:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
	aa = X
O:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(g == 6) != 0 {
		goto P
	}
	aT = aa
Q:
	di = m.G1
	if di == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 16
	aY = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(L)))
	a0 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	f = aZ
	ap = a2
	x = a0
	aq = a1
	goto k
a:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = p
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = l
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = q
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	m.StepsLeft = b
	return 0
l:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	g = a9
	goto m
n:
	if f == 0 {
		goto i
	}
	if f&3 != 0 {
		goto i
	}
	y = f + 4
f:
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	bc = *(*int32)(unsafe.Add(a, uint32(f+12)))
	N = bc
	q = bb
	goto o
i:
	switch f {
	case 0:
		y = 18725124
		goto f
	default:
	case 2:
		goto S
	case 6:
		goto T
	}
	if f&1 != 0 {
		goto U
	}
	ar = 18726620
V:
	y = ar
	goto f
T:
	y = 18725120
	goto f
S:
	y = 18725116
	goto f
U:
	ar = 18725052
	goto V
p:
	at = 0
	be = m.G1
	if be == 2 {
		goto W
	}
	d = N
	av = at
X:
	bl = m.G1
	if bl == 2 {
		goto Y
	}
	r = at
Z:
	bs = m.G1
	if bs != 0 {
		goto aa
	}
	z = d & 1
ab:
	bt = m.G1
	if z|bt == 0 {
		goto ac
	}
	ac = z
ad:
	bu = m.G1
	ay = 0
	if base.B2i32(bu == ay)|base.B2i32(r == ay) != 0 {
		goto ae
	}
	ad = d
af:
	bx = m.G1
	if bx == 0 {
		goto ag
	}
	h = ad
	az = ac
ah:
	by = m.G1
	if by == 0 {
		goto ai
	}
	j = az
aj:
	bA = m.G1
	if bA == 0 {
		goto ak
	}
al:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(r == 1) != 0 {
		goto am
	}
	ae = h
an:
	bE = m.G1
	if bE == 0 {
		goto ao
	}
	O = ae
ap:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(r == 2) != 0 {
		goto aq
	}
	af = O
ar:
	bI = m.G1
	if bI == 0 {
		goto as
	}
	P = af
at:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(r == 3) != 0 {
		goto au
	}
	ag = P
av:
	bM = m.G1
	if bM == 0 {
		goto aw
	}
	s = ag
	Q = j
g:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(r == 4) != 0 {
		goto ax
	}
	aC = s
ay:
	bQ = m.G1
	if bQ == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b0 = m.G1
	if b0 == 1 {
		l = f
		n = N
		o = x
		p = 0
		goto a
	}
	c = t
	goto q
W:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 8
	bi = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(au)))
	bk = *(*int32)(unsafe.Add(a, uint32(au)+4))
	d = bj
	av = bk
	goto X
d:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = C
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = A
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = B
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	t = 0
	goto b
Y:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	r = br
	goto Z
aa:
	z = av
	goto ab
ac:
	if d == 0 {
		s = d
		Q = z
		goto g
	}
	if d&2 != 0 {
		s = d
		Q = z
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	ax = base.B2i32(aw&31 != 10)
	if aw&31 != 10 {
		h = d
		az = ax
		goto ah
	}
	ac = ax
	goto ad
ae:
	m.StepsLeft = b - 1
	bv = Fn5937(m, d)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		A = d
		B = ac
		C = 0
		goto d
	}
	ad = bv
	goto af
ag:
	t = ad
	goto b
ai:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	j = bz&31 - 4
	goto aj
ak:
	switch j {
	case 0:
	default:
		s = h
		Q = j
		goto g
	case 10:
		P = h
		goto at
	case 11:
		O = h
		goto ap
	}
	goto al
am:
	m.StepsLeft = b - 1
	bC = Fn5889(m, h)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bD = m.G1
	if bD == aA {
		A = h
		B = j
		C = aA
		goto d
	}
	ae = bC
	goto an
ao:
	t = ae
	goto b
aq:
	m.StepsLeft = b - 1
	bG = Fn6869(m, O)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		A = O
		B = j
		C = 2
		goto d
	}
	af = bG
	goto ar
as:
	t = af
	goto b
au:
	m.StepsLeft = b - 1
	bK = Fn3495(m, P)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		A = P
		B = j
		C = 3
		goto d
	}
	ag = bK
	goto av
aw:
	t = ag
	goto b
ax:
	aB = 0
	m.StepsLeft = b - 1
	bO = Fn8625(m, s, 133, aB, aB)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		A = s
		B = Q
		C = 4
		goto d
	}
	aC = bO
	goto ay
az:
	t = aC
	goto b
r:
	b2 = *(*int32)(unsafe.Add(a, uint32(f+16)))
	R = b2
	goto s
t:
	aE = 0
	b4 = m.G1
	if b4 == 2 {
		goto aA
	}
	e = R
	aG = aE
aB:
	cb = m.G1
	if cb == 2 {
		goto aC
	}
	u = aE
aD:
	ci = m.G1
	if ci != 0 {
		goto aE
	}
	D = e & 1
aF:
	cj = m.G1
	if D|cj == 0 {
		goto aG
	}
	ah = D
aH:
	ck = m.G1
	aJ = 0
	if base.B2i32(ck == aJ)|base.B2i32(u == aJ) != 0 {
		goto aI
	}
	ai = e
aJ:
	cn = m.G1
	if cn == 0 {
		goto aK
	}
	i = ai
	aK = ah
aL:
	co = m.G1
	if co == 0 {
		goto aM
	}
	k = aK
aN:
	cq = m.G1
	if cq == 0 {
		goto aO
	}
aP:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(u == 1) != 0 {
		goto aQ
	}
	aj = i
aR:
	cu = m.G1
	if cu == 0 {
		goto aS
	}
	S = aj
aT:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(u == 2) != 0 {
		goto aU
	}
	ak = S
aV:
	cy = m.G1
	if cy == 0 {
		goto aW
	}
	T = ak
aX:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(u == 3) != 0 {
		goto aY
	}
	al = T
aZ:
	cC = m.G1
	if cC == 0 {
		goto a0
	}
	v = al
	U = k
h:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(u == 4) != 0 {
		goto a1
	}
	aN = v
a2:
	cG = m.G1
	if cG == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aP = 1
	cQ = m.G1
	if cQ == aP {
		l = R
		n = c
		o = x
		p = aP
		goto a
	}
	H = w
	goto u
aA:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 8
	b8 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	ca = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	e = b9
	aG = ca
	goto aB
e:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = G
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = E
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = F
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 8
	w = 0
	goto c
aC:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	u = ch
	goto aD
aE:
	D = aG
	goto aF
aG:
	if e == 0 {
		v = e
		U = D
		goto h
	}
	if e&2 != 0 {
		v = e
		U = D
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = base.B2i32(aH&31 != 10)
	if aH&31 != 10 {
		i = e
		aK = aI
		goto aL
	}
	ah = aI
	goto aH
aI:
	m.StepsLeft = b - 1
	cl = Fn5937(m, e)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		E = e
		F = ah
		G = 0
		goto e
	}
	ai = cl
	goto aJ
aK:
	w = ai
	goto c
aM:
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	k = cp&31 - 4
	goto aN
aO:
	switch k {
	case 0:
	default:
		v = i
		U = k
		goto h
	case 10:
		T = i
		goto aX
	case 11:
		S = i
		goto aT
	}
	goto aP
aQ:
	m.StepsLeft = b - 1
	cs = Fn5889(m, i)
	a = m.M
	b = m.StepsLeft
	aL = 1
	ct = m.G1
	if ct == aL {
		E = i
		F = k
		G = aL
		goto e
	}
	aj = cs
	goto aR
aS:
	w = aj
	goto c
aU:
	m.StepsLeft = b - 1
	cw = Fn6869(m, S)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		E = S
		F = k
		G = 2
		goto e
	}
	ak = cw
	goto aV
aW:
	w = ak
	goto c
aY:
	m.StepsLeft = b - 1
	cA = Fn3495(m, T)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		E = T
		F = k
		G = 3
		goto e
	}
	al = cA
	goto aZ
a0:
	w = al
	goto c
a1:
	aM = 0
	m.StepsLeft = b - 1
	cE = Fn8625(m, v, 133, aM, aM)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		E = v
		F = U
		G = 4
		goto e
	}
	aN = cE
	goto a2
a3:
	w = aN
	goto c
v:
	aQ = cR
	goto w
x:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 2) != 0 {
		goto a4
	}
	am = H
a5:
	cV = m.G1
	if cV == 0 {
		goto a6
	}
	I = am
	goto y
a4:
	m.StepsLeft = b - 1
	cT = Fn3491(m, q, c, H)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		l = H
		n = c
		o = x
		p = 2
		goto a
	}
	am = cT
	goto a5
a6:
	m.StepsLeft = b
	return am
z:
	V = x
	goto A
B:
	aR = cW
	goto C
D:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 3) != 0 {
		goto a7
	}
	an = I
a8:
	c1 = m.G1
	if c1 == 0 {
		goto a9
	}
	J = an
	goto E
a7:
	m.StepsLeft = b - 1
	cZ = Fn3491(m, q, c, I)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		l = I
		n = c
		o = V
		p = 3
		goto a
	}
	an = cZ
	goto a8
a9:
	m.StepsLeft = b
	return an
F:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)))
	W = base.B2i32(c3&31 == 14)
	goto G
H:
	aS = c4
	goto I
J:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(g == 4) != 0 {
		goto ba
	}
	ao = J
bb:
	c8 = m.G1
	if c8 == 0 {
		goto bc
	}
	X = ao
	goto K
ba:
	m.StepsLeft = b - 1
	c6 = Fn3491(m, q, c, J)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		l = J
		n = c
		o = W
		p = 4
		goto a
	}
	ao = c6
	goto bb
bc:
	m.StepsLeft = b
	return ao
L:
	da = *(*int32)(unsafe.Add(a, uint32(c+12)))
	db = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = db
	Z = da
	goto M
N:
	m.StepsLeft = b - 1
	dd = Fn3497(m, Y, X)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		l = X
		n = Y
		o = Z
		p = 5
		goto a
	}
	aa = dd
	goto O
P:
	m.StepsLeft = b - 1
	dg = Fn3491(m, q, Z, aa)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		l = aa
		n = Y
		o = Z
		p = 6
		goto a
	}
	aT = dg
	goto Q
R:
	m.StepsLeft = b
	return aT
}
func Fn3496(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aU, aV, aW, aX, aY, aa, aZ, a0, c, ab, a1, a2, a3, a4, a5 int32
	var a6, a7, h, a8, j, a9, ac, ad, D, ba, ae, af, bb, bc, bd, be int32
	var bf, ag, bg, bh, k, ah, bi, bj, bk, bl, bm, bn, bo, E, bp, q int32
	var bq, ai, aj, ak, al, am, F, r, br, an, bs, bt, G, bu, s, ao int32
	var bv, bw, ap, bx, aq, by, ar, as, at, bz, bA, bB, bC, bD, bE, au int32
	var bF, bG, bH, t, bI, H, bJ, e, av, bK, bL, g, bM, bN, I, bO int32
	var bP, bQ, bR, bS, u, bT, bU, bV, J, aw, ax, bW, bX, bY, bZ, b0 int32
	var b1, b2, K, b3, b4, L, ay, b5, v, w, N, b6, az, b7, b8, f int32
	var b9, O, ca, cb, cc, aA, cd, ce, aB, aC, aD, cf, cg, ch, ci, cj int32
	var ck, x, cl, cm, cn, aE, aF, co, P, cp, y, cq, Q, cr, cs, ct int32
	var cu, cv, R, cw, cx, cy, d, aG, aH, cz, cA, cB, cC, cD, cE, cF int32
	var S, cG, aI, l, cH, cI, T, z, cJ, aJ, cK, cL, U, cM, cN, A int32
	var cO, cP, aK, cQ, aL, cR, aM, aN, aO, cS, cT, cU, cV, cW, cX, V int32
	var cY, cZ, c0, aP, c1, W, c2, B, c3, c4, c5, X, c6, i, C, c7 int32
	var aQ, c8, c9, aR, da, n, o, p, db, dc, dd, de, df, dg, aS, dh int32
	var di, dj int32
	var dk, aT, dl, Y float64
	Z = 0
	aU = m.G1
	if aU == 2 {
		goto l
	}
	c = l0
	ab = Z
m:
	a1 = m.G1
	if a1 == 2 {
		goto n
	}
	h = Z
o:
	a8 = m.G1
	if a8 != 0 {
		goto p
	}
	j = c & 1
q:
	a9 = m.G1
	if j|a9 == 0 {
		goto r
	}
	D = j
s:
	ba = m.G1
	ae = 0
	if base.B2i32(ba == ae)|base.B2i32(h == ae) != 0 {
		goto t
	}
	H = c
u:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	e = H
	av = D
w:
	bK = m.G1
	if bK == 0 {
		goto x
	}
	g = av
y:
	bM = m.G1
	if bM == 0 {
		goto z
	}
A:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	P = e
C:
	cp = m.G1
	if cp == 0 {
		goto D
	}
	y = P
E:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	W = y
G:
	c2 = m.G1
	if c2 == 0 {
		goto H
	}
	B = W
I:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 3) != 0 {
		goto J
	}
	X = B
K:
	c6 = m.G1
	if c6 == 0 {
		goto L
	}
	i = X
	C = g
e:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	aR = i
N:
	da = m.G1
	if da == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aa)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	c = aZ
	ab = a0
	goto m
a:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = p
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = n
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = o
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 8
	m.StepsLeft = b
	return 0
n:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	h = a7
	goto o
p:
	j = ab
	goto q
r:
	if c == 0 {
		i = c
		C = j
		goto e
	}
	if c&2 != 0 {
		i = c
		C = j
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = base.B2i32(ac&31 != 10)
	if ac&31 != 10 {
		e = c
		av = ad
		goto w
	}
	D = ad
	goto s
t:
	af = 0
	bb = m.G1
	if bb == 2 {
		goto P
	}
	k = c
	ah = af
Q:
	bi = m.G1
	if bi == 2 {
		goto R
	}
	E = af
S:
	bp = m.G1
	if bp != 0 {
		goto T
	}
	q = base.B2i32(k&1 == 0)
U:
	bq = m.G1
	if bq == 0 {
		goto V
	}
	F = k
	r = q
W:
	br = m.G1
	an = 0
	if base.B2i32(br == an)|base.B2i32(E == an) != 0 {
		goto X
	}
	G = F
Y:
	bu = m.G1
	if bu == 0 {
		goto Z
	}
	s = G
	ao = r
aa:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(E == 1) != 0 {
		goto ab
	}
	aq = s
ac:
	by = m.G1
	if by == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bI = m.G1
	if bI == 1 {
		n = c
		o = D
		p = 0
		goto a
	}
	H = t
	goto u
P:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 8
	bf = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(ag)))
	bh = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	k = bg
	ah = bh
	goto Q
f:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = at
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(au))) = ar
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = as
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 8
	t = 0
	goto b
R:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	E = bo
	goto S
T:
	q = ah
	goto U
V:
	if q != 0 {
		s = k
		ao = q
		goto aa
	}
	ai = 0
	aj = k >> 1
	ak = ai - aj
	al = base.B2i32(aj == -1073741824)
	if al != ai {
		F = al
		r = ak
		goto W
	}
	am = 1
	t = ak<<(uint(am)%32) | am
	goto b
X:
	m.StepsLeft = b - 1
	bs = Fn3269(m, r)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		ar = F
		as = r
		at = 0
		goto f
	}
	G = bs
	goto Y
Z:
	t = G
	goto b
ab:
	m.StepsLeft = b - 1
	bw = Fn3308(m, s)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bx = m.G1
	if bx == ap {
		ar = s
		as = ao
		at = ap
		goto f
	}
	aq = bw
	goto ac
ad:
	t = aq
	goto b
v:
	m.StepsLeft = b
	return H
x:
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	g = bL&31 - 4
	goto y
z:
	switch g {
	case 0:
	default:
		i = e
		C = g
		goto e
	case 10:
		B = e
		goto I
	case 11:
		y = e
		goto E
	}
	goto A
B:
	I = 0
	bO = m.G1
	if bO == 2 {
		goto ae
	}
	J = e
	aw = I
	ax = I
	aT = float64(0)
af:
	bW = m.G1
	if bW == 2 {
		goto ag
	}
	K = I
ah:
	b3 = m.G1
	if b3 == 0 {
		goto ai
	}
	v = J
	w = aw
	N = ax
	Y = aT
aj:
	b6 = m.G1
	az = 0
	if base.B2i32(b6 == az)|base.B2i32(K == az) != 0 {
		goto ak
	}
	f = v
al:
	b9 = m.G1
	if b9 == 0 {
		goto am
	}
	O = w
an:
	ca = m.G1
	if ca == 0 {
		goto ao
	}
ap:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(K == 1) != 0 {
		goto aq
	}
c:
	ce = m.G1
	if ce == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aF = 1
	co = m.G1
	if co == aF {
		n = e
		o = g
		p = aF
		goto a
	}
	P = aE
	goto C
ae:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 20
	bS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	dk = *(*float64)(unsafe.Add(a, uint32(u)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	J = bT
	aw = bV
	ax = bU
	aT = dk
	goto af
h:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = aD
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(x)+12)) = Y
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 20
	aE = 0
	goto g
ag:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	K = b2
	goto ah
ai:
	b4 = m.G0
	L = b4 - 16
	m.G0 = L
	dl = *(*float64)(unsafe.Add(a, uint32(J+12)))
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ay
	b5 = *(*int32)(unsafe.Add(a, _consts[56]))
	v = ay
	w = b5
	N = L
	Y = dl
	goto aj
ak:
	m.StepsLeft = b - 1
	b7 = Fn4462(m, v, w, 4, 20)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aB = v
		aC = w
		aD = 0
		goto h
	}
	f = b7
	goto al
am:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = base.F64_neg(Y)
	O = base.B2i32(f == 0)
	goto an
ao:
	if O != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cb&8 != 0 {
		goto c
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn8431(m, f)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cd = m.G1
	if cd == aA {
		aB = f
		aC = O
		aD = aA
		goto h
	}
	goto c
ar:
	m.G0 = N + 16
	aE = f
	goto g
D:
	m.StepsLeft = b
	return P
F:
	Q = 0
	cr = m.G1
	if cr == 2 {
		goto as
	}
	d = y
	aG = Q
	aH = Q
at:
	cz = m.G1
	if cz == 2 {
		goto au
	}
	S = Q
av:
	cG = m.G1
	if cG == 0 {
		goto aw
	}
	T = aG
	z = aH
ax:
	cJ = m.G1
	aJ = 0
	if base.B2i32(cJ == aJ)|base.B2i32(S == aJ) != 0 {
		goto ay
	}
	U = z
az:
	cM = m.G1
	if cM == 0 {
		goto aA
	}
	A = d
aB:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(S == 1) != 0 {
		goto aC
	}
	aL = A
aD:
	cR = m.G1
	if cR == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c1 = m.G1
	if c1 == 1 {
		n = y
		o = g
		p = 2
		goto a
	}
	W = aP
	goto G
as:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 12
	cv = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(R)))
	cx = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(R)+8))
	d = cw
	aG = cx
	aH = cy
	goto at
j:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aO
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aM
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aN
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	aP = 0
	goto i
au:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	S = cF
	goto av
aw:
	if d == 0 {
		goto k
	}
	if d&3 != 0 {
		goto k
	}
	l = d + 4
d:
	cH = *(*int32)(unsafe.Add(a, uint32(l)))
	cI = *(*int32)(unsafe.Add(a, uint32(d+12)))
	T = cH
	z = cI
	goto ax
k:
	switch d {
	case 0:
		l = 18725124
		goto d
	default:
	case 2:
		goto aF
	case 6:
		goto aG
	}
	if d&1 != 0 {
		goto aH
	}
	aI = 18726620
aI:
	l = aI
	goto d
aG:
	l = 18725120
	goto d
aF:
	l = 18725116
	goto d
aH:
	aI = 18725052
	goto aI
ay:
	m.StepsLeft = b - 1
	cK = Fn5937(m, z)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aM = d
		aN = z
		aO = 0
		goto j
	}
	U = cK
	goto az
aA:
	cN = *(*int32)(unsafe.Add(a, uint32(d+16)))
	A = cN
	goto aB
aC:
	m.StepsLeft = b - 1
	cP = Fn6870(m, T, U, A)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cQ = m.G1
	if cQ == aK {
		aM = A
		aN = U
		aO = aK
		goto j
	}
	aL = cP
	goto aD
aE:
	aP = aL
	goto i
H:
	m.StepsLeft = b
	return W
J:
	m.StepsLeft = b - 1
	c4 = Fn3495(m, B)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		n = B
		o = g
		p = 3
		goto a
	}
	X = c4
	goto K
L:
	m.StepsLeft = b
	return X
M:
	aQ = 0
	m.StepsLeft = b - 1
	c8 = Fn8625(m, i, 133, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		n = i
		o = C
		p = 4
		goto a
	}
	aR = c8
	goto N
O:
	m.StepsLeft = b
	return aR
}
func Fn3750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, cL, cM, cN, cO, cP, y, cQ, cR, cS, cT, cU, cV, cW, K, w int32
	var k, x, bD, t, E, cX, cY, cZ, c0, c1, c2, c3, h, c4, L, c5 int32
	var c6, bE, aJ, c7, c8, c9, da, db, Z, dc, dd, de, df, z, aa, bF int32
	var aK, dg, dh, di, dj, dk, dl, dm, aL, dn, do, ab, dp, bG, dq, dr int32
	var u, ds, aM, dt, du, bH, dv, dw, bI, dx, bJ, bK, bL, dy, dz, dA int32
	var dB, dC, dD, ac, dE, dF, dG, aN, dH, F, dI, bM, ad, dJ, G, dK int32
	var dL, dM, dN, dO, ae, dP, dQ, dR, dS, aO, bN, bO, bP, dT, dU, dV int32
	var dW, dX, dY, dZ, aP, d0, d1, bQ, af, aQ, d2, bR, bS, bT, H, I int32
	var bU, aR, ag, bV, d3, bW, d4, aS, bX, ah, N, aT, aU, O, P, aV int32
	var aW, d5, bY, bZ, d6, d7, ai, b0, d8, aX, d9, aj, aY, ea, eb, b1 int32
	var ec, b2, b3, b4, ed, ee, ef, eg, eh, ei, ak, ej, ek, el, b5, b6 int32
	var em, aZ, en, al, a0, b7, eo, ep, Q, eq, er, es, a1, et, am, an int32
	var ao, eu, v, ev, ew, ex, ey, ez, R, eA, eB, eC, eD, eE, a2, a3 int32
	var b8, b9, ca, eF, eG, eH, eI, eJ, eK, eL, a4, eM, eN, cb, a5, a6 int32
	var eO, cc, cd, ce, cf, J, a7, a8, a9, cg, eP, ch, eQ, ba, ci, ap int32
	var bb, bc, S, bd, eR, cj, ck, eS, eT, aq, eU, ar, eV, cl, eW, cm int32
	var eX, cn, co, eY, eZ, e0, e1, e2, e3, T, e4, e5, e6, cp, e7, cq int32
	var be, c, e, e8, cr, cs, bf, i, U, e9, as, fa, bg, bh, fb, fc int32
	var at, fd, d, fe, bi, ff, fg, fh, V, A, fi, fj, W, fk, B, fl int32
	var fm, ct, fn, fo, bj, au, fp, fq, fr, bk, fs, j, cu, ft, fu, cv int32
	var cw, fv, fw, bl, av, fx, bm, fy, fz, fA, fB, fC, aw, fD, fE, fF int32
	var fG, X, ax, bn, bo, fH, fI, fJ, fK, fL, fM, fN, ay, fO, cx, fP int32
	var fQ, C, fR, az, fS, cy, cz, bp, fT, fU, cA, fV, bq, fW, br, fX int32
	var fY, fZ, bs, bt, bu, bv, f0, f1, f2, f3, f4, f5, aA, f6, f7, f8 int32
	var bw, f9, bx, ga, f, g, gb, gc, gd, ge, gf, gg, aB, gh, gi, gj int32
	var gk, aC, by, bz, bA, gl, gm, gn, gp, gq, gr, gs, gt, cB, cC, gu int32
	var gv, cD, gw, gx, gy, gz, gA, gB, gC, aD, gD, gE, gF, cE, gG, aE int32
	var gH, gI, aF, gJ, gK, gL, cF, Y, bB, gM, gN, cG, cH, bC, aG, gO int32
	var aH, gP, gQ, gR, gS, cI, cJ, cK, gT, gU, gV, l, n, o, p, q int32
	var r, s, gW, gX, gY, gZ, g0, g1, D, g2, g3, g4 int32
	aI = 0
	cL = m.G1
	if cL == 2 {
		goto v
	}
	K = l0
	w = l1
	k = l2
	x = l3
	bD = l4
	t = aI
	E = aI
w:
	cX = m.G1
	if cX == 2 {
		goto x
	}
	h = aI
y:
	c4 = m.G1
	if c4 != 0 {
		goto z
	}
	L = 2
A:
	c5 = m.G1
	if c5 == 0 {
		goto B
	}
C:
	c6 = m.G1
	bE = 0
	if base.B2i32(c6 == bE)|base.B2i32(h == bE) != 0 {
		goto D
	}
	F = L
E:
	dI = m.G1
	if dI == 0 {
		goto F
	}
	ad = K
G:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
	aZ = k
I:
	en = m.G1
	if en == 0 {
		be = ad
		c = aZ
		e = F
		goto k
	}
	al = ad
	a0 = aZ
	b7 = F
J:
	eo = m.G1
	if eo == 0 {
		goto K
	}
	Q = b7
L:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(h == 2) != 0 {
		goto M
	}
	a1 = a0
N:
	et = m.G1
	if et == 0 {
		be = al
		c = a1
		e = Q
		goto k
	}
	am = al
	an = a1
	ao = Q
l:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	cq = an
P:
	be = am
	c = cq
	e = ao
k:
	e8 = m.G1
	if e8 == 0 {
		goto Q
	}
	bf = be
	i = x
	U = E
R:
	e9 = m.G1
	if e9 == 0 {
		goto S
	}
	as = bf
T:
	fa = m.G1
	if fa == 0 {
		goto U
	}
	bh = as
V:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(h == 4) != 0 {
		goto W
	}
X:
	at = bh
m:
	fd = m.G1
	if fd == 0 {
		goto Y
	}
	d = at
Z:
	fe = m.G1
	if fe != 0 {
		goto aa
	}
	bi = base.B2i32(d&c&1 == 0)
ab:
	ff = m.G1
	if ff == 0 {
		goto ac
	}
	V = t
	A = bi
ad:
	fi = m.G1
	if fi == 0 {
		goto ae
	}
	W = V
af:
	fk = m.G1
	if fk == 0 {
		goto ag
	}
	au = W
ah:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(h == 5) != 0 {
		goto ai
	}
	bk = d
aj:
	fs = m.G1
	if fs == 0 {
		Y = bk
		bB = au
		goto n
	}
	j = bk
	cu = au
ak:
	ft = m.G1
	if ft == 0 {
		goto al
	}
	av = cu
am:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(h == 6) != 0 {
		goto an
	}
	bx = j
ao:
	ga = m.G1
	if ga == 0 {
		Y = bx
		bB = av
		goto n
	}
	f = bx
	g = av
a:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(h == 7) != 0 {
		goto ap
	}
	aE = f
aq:
	gH = m.G1
	if gH == 0 {
		goto ar
	}
	aF = g
as:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(h == 8) != 0 {
		goto at
	}
	cF = aE
au:
	Y = cF
	bB = aF
n:
	gM = m.G1
	if gM == 0 {
		goto av
	}
	cG = Y
aw:
	cH = cG
	bC = bB
	aG = A
ax:
	gO = m.G1
	if gO == 0 {
		goto ay
	}
	aH = cH
az:
	gP = m.G1
	if gP == 0 {
		goto aA
	}
aB:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(h == 9) != 0 {
		goto aC
	}
f:
	gS = m.G1
	if gS == 0 {
		goto aD
	}
aE:
	cI = aH
	cJ = bC
	cK = aG
aF:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(h == 10) != 0 {
		goto aG
	}
c:
	gV = m.G1
	if gV == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 28
	cP = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(y)))
	cR = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(y)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(y)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(y)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(y)+4))
	K = cQ
	w = cW
	k = cR
	x = cS
	bD = cT
	t = cU
	E = cV
	goto w
b:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = s
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(D))) = l
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = r
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 28
	m.StepsLeft = b
	return 0
x:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	h = c3
	goto y
z:
	L = bD
	goto A
B:
	switch k {
	case 0:
		am = K
		an = k
		ao = L
		goto l
	case 1:
		al = K
		a0 = k
		b7 = L
		goto J
	default:
	}
	goto C
D:
	aJ = 0
	c7 = m.G1
	if c7 == 2 {
		goto aI
	}
	z = k
	aa = x
	bF = aJ
	aK = aJ
aJ:
	dg = m.G1
	if dg == 2 {
		goto aK
	}
	aL = aJ
aL:
	dn = m.G1
	if dn == 0 {
		goto aM
	}
	ab = bF
aN:
	dp = m.G1
	bG = 0
	if base.B2i32(dp == bG)|base.B2i32(aL == bG) != 0 {
		goto aO
	}
	u = ab
aP:
	ds = m.G1
	if ds != 0 {
		goto aQ
	}
	aM = base.B2i32(z <= 0)
aR:
	dt = m.G1
	if dt == 0 {
		goto aS
	}
aT:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(aL == 1) != 0 {
		goto aU
	}
aV:
	dw = m.G1
	if dw == 0 {
		goto aW
	}
g:
	dx = m.G1
	if dx == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dH = m.G1
	if dH == 1 {
		l = K
		n = k
		o = x
		p = L
		q = t
		r = E
		s = 0
		goto b
	}
	F = aN
	goto E
aI:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(Z)))
	dd = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	de = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	df = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	z = dc
	aa = df
	bF = dd
	aK = de
	goto aJ
o:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = bL
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = z
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bK
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	aN = 0
	goto h
aK:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aL = dm
	goto aL
aM:
	do = *(*int32)(unsafe.Add(a, _consts[46]))
	ab = do
	goto aN
aO:
	m.StepsLeft = b - 1
	dq = Fn3063(m, ab, z)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		bJ = ab
		bK = aK
		bL = 0
		goto o
	}
	u = dq
	goto aP
aQ:
	aM = aK
	goto aR
aS:
	if aM != 0 {
		goto g
	}
	if aa == 0 {
		goto g
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn3067(m, u, 0, z, aa, u)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dv = m.G1
	if dv == bH {
		bJ = u
		bK = aM
		bL = bH
		goto o
	}
	goto aV
aW:
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if bI&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(u+12))) = z
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bI&-4161537 | z<<15
	aN = u
	goto h
aX:
	aN = u
	goto h
F:
	bM = base.B2i32(k < 2)
	if k < 2 {
		am = bM
		an = k
		ao = F
		goto l
	}
	ad = bM
	goto G
H:
	G = 0
	dK = m.G1
	if dK == 2 {
		goto aY
	}
	aO = F
	bN = G
	bO = G
	bP = G
aZ:
	dT = m.G1
	if dT == 2 {
		goto a0
	}
	aP = G
a1:
	d0 = m.G1
	if d0 == 0 {
		goto a2
	}
	H = aO
	I = bN
	bU = G
	aR = bO
	ag = bP
	bV = G
a3:
	d3 = m.G1
	if d3 == 0 {
		goto a4
	}
	aV = H
	aW = I
a5:
	d5 = m.G1
	bY = 0
	if base.B2i32(d5 == bY)|base.B2i32(aP == bY) != 0 {
		goto a6
	}
a7:
	d7 = m.G1
	if d7 == 0 {
		goto a8
	}
	ai = aV
	b0 = aW
a9:
	d8 = m.G1
	if d8 != 0 {
		goto ba
	}
	aX = ag + 12
bb:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aP == 1) != 0 {
		goto bc
	}
	b1 = ai
bd:
	ec = m.G1
	if ec == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	b6 = 1
	em = m.G1
	if em == b6 {
		l = ad
		n = k
		o = x
		p = F
		q = t
		r = E
		s = b6
		goto b
	}
	aZ = b5
	goto I
aY:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 16
	dO = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(ae)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	aO = dP
	bN = dQ
	bO = dS
	bP = dR
	goto aZ
q:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = b4
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = b2
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aR
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 16
	b5 = 0
	goto p
a0:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	aP = dZ
	goto a1
a2:
	d1 = m.G0
	bQ = 16
	af = d1 - bQ
	m.G0 = af
	aQ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aO
	d2 = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	bR = *(*int32)(unsafe.Add(a, uint32(d2+bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = bS & 2147418113
	H = bR
	I = bT
	bU = base.B2i32(bT == 858980353)
	aR = aQ
	ag = af
	bV = bS
	goto a3
a4:
	if bU != 0 {
		O = H
		P = I
		goto d
	}
	if I == 1145307137 {
		O = H
		P = I
		goto d
	}
	if bV&2 == 0 {
		goto bf
	}
	ah = H
	N = I
bg:
	if N == 858980353 {
		O = ah
		P = N
		goto d
	}
	aT = base.B2i32(N == 1145307137)
	if N == 1145307137 {
		O = ah
		P = aT
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ah-4)))
	if aU != 0 {
		ai = aU
		b0 = aT
		goto a9
	}
	O = aU
	P = aT
d:
	aV = O
	aW = P
	goto a5
bf:
	bW = H
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bW-4)))
	aS = d4 & -4
	bX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if bX&2 == 0 {
		bW = aS
		goto bh
	}
	ah = aS
	N = bX & 2147418113
	goto bg
a6:
	bZ = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, bZ)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		b2 = aV
		b3 = aW
		b4 = bZ
		goto q
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	aX = b0
	goto bb
bc:
	aj = 1
	aY = 0
	m.StepsLeft = b - 1
	ea = Fn8776(m, aR, ai, aj, aX, aY, aY, aY, aj)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == aj {
		b2 = ai
		b3 = aX
		b4 = aj
		goto q
	}
	b1 = ea
	goto bd
be:
	m.G0 = ag + 16
	b5 = b1
	goto p
K:
	ep = *(*int32)(unsafe.Add(a, uint32(x)))
	Q = ep
	goto L
M:
	m.StepsLeft = b - 1
	er = Fn8777(m, Q)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		l = al
		n = a0
		o = x
		p = Q
		q = t
		r = E
		s = 2
		goto b
	}
	a1 = er
	goto N
O:
	v = 0
	ev = m.G1
	if ev == 2 {
		goto bi
	}
	a2 = v
	a3 = v
	b8 = v
	b9 = v
	ca = v
bj:
	eF = m.G1
	if eF == 2 {
		goto bk
	}
	a4 = v
bl:
	eM = m.G1
	if eM == 0 {
		goto bm
	}
	cf = v
	J = b8
	a7 = b9
	a8 = v
	a9 = ca
	cg = v
bn:
	eP = m.G1
	if eP == 0 {
		goto bo
	}
	bd = J
bp:
	eR = m.G1
	cj = 0
	if base.B2i32(eR == cj)|base.B2i32(a4 == cj) != 0 {
		goto bq
	}
br:
	eT = m.G1
	if eT == 0 {
		goto bs
	}
	aq = bd
bt:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(a4 == 1) != 0 {
		goto bu
	}
	cm = aq
bv:
	eX = m.G1
	if eX == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	e7 = m.G1
	if e7 == 1 {
		l = am
		n = an
		o = x
		p = ao
		q = t
		r = E
		s = 3
		goto b
	}
	cq = cp
	goto P
bi:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 20
	ez = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(R)))
	eB = *(*int32)(unsafe.Add(a, uint32(R)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(R)+12))
	eE = *(*int32)(unsafe.Add(a, uint32(R)+16))
	a2 = eA
	a3 = eB
	b8 = eC
	b9 = eE
	ca = eD
	goto bj
s:
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = co
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 4
	e3 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(T))) = a2
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = a7
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 20
	cp = 0
	goto r
bk:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	a4 = eL
	goto bl
bm:
	eN = m.G0
	cb = 16
	a5 = eN - cb
	m.G0 = a5
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = a6
	eO = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	cc = *(*int32)(unsafe.Add(a, uint32(eO+cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = cd & 2147418113
	cf = base.B2i32(ce == 858980353)
	J = cc
	a7 = a6
	a8 = ce
	a9 = a5
	cg = cd
	goto bn
bo:
	if cf != 0 {
		S = J
		goto e
	}
	if a8 == 1145307137 {
		S = J
		goto e
	}
	if cg&2 == 0 {
		goto bx
	}
	ap = J
	bb = a8
by:
	if bb == 858980353 {
		S = ap
		goto e
	}
	if bb == 1145307137 {
		S = ap
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ap-4)))
	if bc != 0 {
		aq = bc
		goto bt
	}
	S = bc
e:
	bd = S
	goto bp
bx:
	ch = J
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(ch-4)))
	ba = eQ & -4
	ci = *(*int32)(unsafe.Add(a, uint32(ba)))
	if ci&2 == 0 {
		ch = ba
		goto bz
	}
	ap = ba
	bb = ci & 2147418113
	goto by
bq:
	ck = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, ck)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		cn = bd
		co = ck
		goto s
	}
	goto br
bs:
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	ar = 0
	m.StepsLeft = b - 1
	eV = Fn8776(m, a7, aq, a2, a3, ar, ar, ar, ar)
	a = m.M
	b = m.StepsLeft
	cl = 1
	eW = m.G1
	if eW == cl {
		cn = aq
		co = cl
		goto s
	}
	cm = eV
	goto bv
bw:
	m.G0 = a9 + 16
	cp = cm
	goto r
Q:
	cr = w + 4
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	bf = cs
	i = cr
	U = base.B2i32(cs != 10)
	goto R
S:
	if U != 0 {
		d = bf
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	as = base.B2i32(c == 0)
	goto T
U:
	if as != 0 {
		at = as
		goto m
	}
	bg = c & 3
	if bg != 0 {
		at = bg
		goto m
	}
	bh = bg
	goto V
W:
	m.StepsLeft = b - 1
	Fn4467(m, w, c)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		l = bh
		n = c
		o = i
		p = e
		q = t
		r = U
		s = 4
		goto b
	}
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = e
	if e == 0 {
		goto c
	}
	if e&3 == 0 {
		cI = at
		cJ = t
		cK = U
		goto aF
	}
	goto c
aa:
	bi = U
	goto ab
ac:
	if bi != 0 {
		goto t
	}
	fg = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if fg&1 != 0 {
		goto t
	}
	fh = base.B2i32(c <= d)
	if c <= d {
		goto c
	}
	cH = fh
	bC = t
	aG = c & 3
	goto ax
t:
	V = base.B2i32(c == 0)
	A = c & 3
	goto ad
ae:
	if V != 0 {
		f = d
		g = V
		goto a
	}
	if A != 0 {
		f = d
		g = V
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c)))
	W = fj&31 - 4
	goto af
ag:
	switch W {
	case 0:
		j = d
		cu = W
		goto ak
	case 1:
	default:
		f = d
		g = W
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fl = *(*int32)(unsafe.Add(a, _consts[22]))
	if B != fl {
		f = d
		g = B
		goto a
	}
	if d == 0 {
		f = d
		g = B
		goto a
	}
	if d&3 != 0 {
		f = d
		g = B
		goto a
	}
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	if fm&31 != 5 {
		f = d
		g = B
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(d+4)))
	fn = base.B2i32(ct != B)
	if ct != B {
		f = d
		g = fn
		goto a
	}
	fo = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	bj = fo & 4
	if bj != 0 {
		f = d
		g = bj
		goto a
	}
	au = bj
	goto ah
ai:
	m.StepsLeft = b - 1
	fq = Fn7640(m, c, d)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		l = d
		n = c
		o = i
		p = e
		q = au
		r = A
		s = 5
		goto b
	}
	bk = fq
	goto aj
al:
	fu = base.B2i32(j == 0)
	if j == 0 {
		f = j
		g = fu
		goto a
	}
	cv = j & 3
	if cv != 0 {
		f = j
		g = cv
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(j)))
	fv = base.B2i32(cw&31 != 4)
	if cw&31 != 4 {
		f = j
		g = fv
		goto a
	}
	fw = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	bl = fw & 2
	if bl != 0 {
		f = j
		g = bl
		goto a
	}
	av = bl
	goto am
an:
	bm = 0
	fy = m.G1
	if fy == 2 {
		goto bA
	}
	X = c
	ax = j
	bn = bm
	bo = bm
bB:
	fH = m.G1
	if fH == 2 {
		goto bC
	}
	ay = bm
bD:
	fO = m.G1
	cx = 0
	if base.B2i32(fO == cx)|base.B2i32(ay == cx) != 0 {
		goto bE
	}
	C = bn
bF:
	fR = m.G1
	if fR != 0 {
		goto bG
	}
	az = base.B2i32(C == 2)
bH:
	fS = m.G1
	if fS == 0 {
		goto bI
	}
	bp = X
bJ:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(ay == 1) != 0 {
		goto bK
	}
	bq = bp
bL:
	fW = m.G1
	if fW == 0 {
		goto bM
	}
	br = bq
bN:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(ay == 2) != 0 {
		goto bO
	}
bP:
	fZ = m.G1
	if fZ == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f9 = m.G1
	if f9 == 1 {
		l = j
		n = c
		o = i
		p = e
		q = av
		r = A
		s = 6
		goto b
	}
	bx = bw
	goto ao
bA:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 16
	fC = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(aw)))
	fE = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	X = fD
	ax = fG
	bn = fE
	bo = fF
	goto bB
j:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = bv
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bs
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bu
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 16
	bw = 0
	goto i
bC:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	ay = fN
	goto bD
bE:
	m.StepsLeft = b - 1
	fP = Fn5900(m, X, ax)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		bs = X
		bt = bn
		bu = bo
		bv = 0
		goto j
	}
	C = fP
	goto bF
bG:
	az = bo
	goto bH
bI:
	if az != 0 {
		br = X
		goto bN
	}
	cy = 0
	cz = base.B2i32(C&1 == cy)
	if cz != cy {
		bp = cz
		goto bJ
	}
	bw = C >> 1
	goto i
bK:
	m.StepsLeft = b - 1
	fU = Fn5901(m, C)
	a = m.M
	b = m.StepsLeft
	cA = 1
	fV = m.G1
	if fV == cA {
		bs = bp
		bt = C
		bu = az
		bv = cA
		goto j
	}
	bq = fU
	goto bL
bM:
	bw = bq
	goto i
bO:
	m.StepsLeft = b - 1
	Fn3479(m, br, ax, 16850235)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		bs = br
		bt = C
		bu = az
		bv = 2
		goto j
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	gc = m.G1
	if gc == 2 {
		goto bR
	}
	aC = c
	by = 135
	bz = 1
	bA = i
bS:
	gl = m.G1
	gm = m.G1
	if gm == 2 {
		goto bT
	}
	cB = 0
bU:
	if base.B2i32(gl == 0)|base.B2i32(cB == 0) != 0 {
		goto bV
	}
	cD = aC
bW:
	gw = m.G1
	if gw == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gG = m.G1
	if gG == 1 {
		l = f
		n = c
		o = i
		p = e
		q = g
		r = A
		s = 7
		goto b
	}
	aE = cE
	goto aq
bR:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 16
	gg = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(aB)))
	gi = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	aC = gh
	by = gi
	bz = gj
	bA = gk
	goto bS
bY:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = 0
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bA
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 16
	cE = 0
	goto u
bT:
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq - 4
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	cB = gt
	goto bU
bV:
	cC = 1
	m.StepsLeft = b - 1
	gu = Fn8649(m, aC, by, bz, bA, cC)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == cC {
		goto bY
	}
	cD = gu
	goto bW
bX:
	cE = cD
	goto u
ar:
	gI = *(*int32)(unsafe.Add(a, uint32(i)))
	aF = gI
	goto as
at:
	m.StepsLeft = b - 1
	gK = Fn3263(m, aE, c, aF)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		l = aE
		n = c
		o = i
		p = e
		q = aF
		r = A
		s = 8
		goto b
	}
	cF = gK
	goto au
av:
	gN = base.B2i32(Y <= 0)
	if Y <= 0 {
		goto c
	}
	cG = gN
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	aH = base.B2i32(c == 0)
	goto az
aA:
	if aH != 0 {
		goto f
	}
	if aG != 0 {
		goto f
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn4467(m, w, c)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		l = aH
		n = c
		o = i
		p = e
		q = bC
		r = aG
		s = 9
		goto b
	}
	goto f
aD:
	*(*int32)(unsafe.Add(a, uint32(w+8))) = e
	if e == 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto aE
aG:
	m.StepsLeft = b - 1
	Fn4467(m, w, e)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		l = cI
		n = c
		o = i
		p = e
		q = cJ
		r = cK
		s = 10
		goto b
	}
	goto c
aH:
	m.StepsLeft = b
	return 2
}
func Fn3761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cP, cQ, cR, cS, cT, d, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, bu, L, A, v, aH, N, bv, bw, bx, by, O, P, c6 int32
	var c7, c8, c9, da, db, dc, f, dd, de, aI, df, ac, bz, bA, bB, dg int32
	var aJ, B, aK, Q, R, C, ad, dh, bC, bD, di, dj, dk, dl, dm, bE int32
	var dn, do, ae, bF, dp, dq, dr, ds, dt, du, dv, bG, dw, dx, aL, dy int32
	var bH, dz, dA, bI, dB, dC, dD, dE, dF, dG, dH, bJ, dI, dJ, dK, bK int32
	var dL, c, dM, af, dN, dO, dP, aM, dQ, dR, dS, dT, dU, ag, dV, dW int32
	var dX, dY, w, ah, bL, aN, dZ, d0, d1, d2, d3, d4, d5, aO, d6, d7 int32
	var ai, d8, bM, d9, ea, g, eb, aP, ec, ed, bN, ee, ef, bO, eg, bP int32
	var bQ, bR, eh, ei, ej, ek, el, em, aj, en, eo, ep, aQ, bS, eq, bT int32
	var S, er, aR, es, et, eu, bU, bV, x, y, z, h, T, bW, bX, ev int32
	var bY, aS, D, ew, bZ, ex, ey, b0, b1, b2, ak, E, F, ez, b3, b4 int32
	var eA, aT, U, G, i, eB, b5, eC, H, eD, eE, eF, eG, eH, al, eI int32
	var eJ, eK, eL, aU, b6, b7, b8, eM, eN, eO, eP, eQ, eR, eS, aV, eT int32
	var eU, b9, am, aW, eV, ca, cb, cc, I, J, cd, aX, an, ce, eW, cf int32
	var eX, aY, cg, ao, V, aZ, a0, W, X, a1, a2, eY, ch, ci, eZ, e0 int32
	var ap, cj, e1, a3, e2, aq, a4, e3, e4, ck, e5, cl, cm, cn, e6, e7 int32
	var e8, e9, fa, fb, ar, fc, fd, fe, co, ff, a5, fg, cp, fh, as, fi int32
	var fj, a6, fk, at, au, fl, fm, fn, a7, fo, a8, av, fp, j, fq, fr int32
	var fs, ft, fu, Y, fv, fw, fx, fy, fz, a9, ba, cq, cr, cs, fA, fB int32
	var fC, fD, fE, fF, fG, bb, fH, fI, ct, bc, bd, fJ, cu, cv, cw, cx int32
	var K, be, bf, bg, cy, fK, cz, fL, bh, cA, aw, bi, bj, Z, bk, fM int32
	var cB, cC, fN, fO, ax, fP, ay, fQ, cD, fR, cE, fS, cF, cG, fT, fU int32
	var fV, fW, fX, fY, aa, fZ, f0, f1, cH, f2, bl, f3, bm, bn, bo, f4 int32
	var f5, f6, cI, az, aA, aB, f7, aC, aD, ab, aE, bp, f8, aF, cJ, cK int32
	var cL, bq, f9, cM, cN, ga, br, bs, aG, bt, gb, gc, gd, cO, ge, l int32
	var n, o, p, q, r, s, t, u, gf, gg, gh, gi, gj, gk, e, gl int32
	var gm, gn int32
	k = 0
	cP = m.G1
	if cP == 2 {
		goto p
	}
	bu = l0
	L = l1
	A = l2
	v = l3
	aH = l4
	N = k
	bv = k
	bw = k
	bx = k
	by = k
	O = k
	P = k
q:
	c6 = m.G1
	if c6 == 2 {
		goto r
	}
	f = k
s:
	dd = m.G1
	if dd == 0 {
		goto t
	}
	B = bu
	aK = L
	Q = bv
	R = bw
	C = bx
	ad = by
u:
	dh = m.G1
	bC = 0
	if base.B2i32(dh == bC)|base.B2i32(f == bC) != 0 {
		goto v
	}
	c = aH
w:
	dM = m.G1
	if dM != 0 {
		goto x
	}
	af = 2
y:
	dN = m.G1
	if dN == 0 {
		goto z
	}
A:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	bT = af
C:
	S = bT
g:
	er = m.G1
	if er != 0 {
		goto D
	}
	aR = 0
E:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
G:
	eu = m.G1
	if eu == 0 {
		goto H
	}
	bU = B
	bV = S
	x = O
	y = P
I:
	z = bU
	h = bV
	T = aR
	bW = v
	bX = N
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = m.G1
	if ev == 0 {
		goto K
	}
	aS = bW
	D = bX
L:
	ew = m.G1
	if ew == 0 {
		goto M
	}
	ak = z
	E = aS
	F = D
N:
	ez = m.G1
	if ez == 0 {
		goto O
	}
	U = ak
	G = h
	i = T
P:
	eB = m.G1
	if U != 0 {
		goto Q
	}
	b5 = 1
R:
	if b5 != 0 {
		goto S
	}
	cp = U
T:
	fh = m.G1
	if fh != 0 {
		goto U
	}
	as = base.B2i32(G != 1)
V:
	fi = m.G1
	if fi == 0 {
		goto W
	}
	at = as
	au = G
X:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
	a7 = at
Z:
	fo = m.G1
	if fo == 0 {
		az = a7
		aA = au
		aB = i
		goto d
	}
	a8 = a7
	av = au
aa:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
	bl = a8
ac:
	f3 = m.G1
	if f3 == 0 {
		az = bl
		aA = av
		aB = i
		goto d
	}
	bm = bl
	bn = av
	bo = i
ad:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
	cI = bm
af:
	az = cI
	aA = bn
	aB = bo
d:
	f7 = m.G1
	if f7 == 0 {
		goto ag
	}
	aC = az
	aD = aA
	ab = aB
	aE = E
	bp = F
h:
	f8 = m.G1
	if f8 == 0 {
		goto ah
	}
	aG = aE
	bt = bp
ai:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(f == 7) != 0 {
		goto aj
	}
	cO = aG
ak:
	ge = m.G1
	if ge == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 48
	cT = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(d)))
	cV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c2 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = cU
	L = c5
	A = cV
	v = cW
	aH = cX
	N = cY
	bv = cZ
	bw = c0
	bx = c1
	by = c2
	O = c3
	P = c4
	goto q
a:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = u
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = t
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 48
	m.StepsLeft = b
	return 0
r:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	f = dc
	goto s
t:
	de = m.G0
	aI = de - 16
	m.G0 = aI
	df = *(*int32)(unsafe.Add(a, uint32(L+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(L+8)))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = ac
	bz = L + 12
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA + 1
	bB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if bB&8192 != 0 {
		goto am
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	aJ = dg
an:
	B = aJ + 1
	aK = aJ
	Q = aI
	R = ac
	C = bA
	ad = df
	goto u
am:
	aJ = int32(uint32(bB)>>15) & 127
	goto an
v:
	bD = 0
	di = m.G1
	if di == 2 {
		goto ao
	}
	ae = B
	bF = bD
ap:
	dp = m.G1
	if dp == 2 {
		goto aq
	}
	bG = bD
ar:
	dw = m.G1
	if dw == 0 {
		goto as
	}
	aL = bF
at:
	dy = m.G1
	bH = 0
	if base.B2i32(dy == bH)|base.B2i32(bG == bH) != 0 {
		goto au
	}
	bI = ae
av:
	dB = m.G1
	if dB == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dL = m.G1
	if dL == 1 {
		l = B
		n = aK
		o = A
		p = v
		q = aH
		r = N
		s = O
		t = P
		u = 0
		goto a
	}
	c = bK
	goto w
ao:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 8
	dm = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(dm)))
	dn = *(*int32)(unsafe.Add(a, uint32(bE)))
	do = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	ae = dn
	bF = do
	goto ap
ax:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ae
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aL
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 8
	bK = 0
	goto i
aq:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bG = dv
	goto ar
as:
	dx = *(*int32)(unsafe.Add(a, _consts[46]))
	aL = dx
	goto at
au:
	m.StepsLeft = b - 1
	dz = Fn3063(m, aL, ae)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		goto ax
	}
	bI = dz
	goto av
aw:
	bK = bI
	goto i
x:
	af = aK
	goto y
z:
	switch A {
	case 0:
		S = af
		goto g
	case 1:
		goto ay
	default:
	}
	goto A
ay:
	dO = *(*int32)(unsafe.Add(a, uint32(v)))
	S = dO
	goto g
B:
	aM = 0
	dQ = m.G1
	if dQ == 2 {
		goto az
	}
	w = A
	ah = v
	bL = aM
	aN = aM
aA:
	dZ = m.G1
	if dZ == 2 {
		goto aB
	}
	aO = aM
aC:
	d6 = m.G1
	if d6 == 0 {
		goto aD
	}
	ai = bL
aE:
	d8 = m.G1
	bM = 0
	if base.B2i32(d8 == bM)|base.B2i32(aO == bM) != 0 {
		goto aF
	}
	g = ai
aG:
	eb = m.G1
	if eb != 0 {
		goto aH
	}
	aP = base.B2i32(w <= 0)
aI:
	ec = m.G1
	if ec == 0 {
		goto aJ
	}
aK:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(aO == 1) != 0 {
		goto aL
	}
aM:
	ef = m.G1
	if ef == 0 {
		goto aN
	}
e:
	eg = m.G1
	if eg == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bS = 1
	eq = m.G1
	if eq == bS {
		l = B
		n = af
		o = A
		p = v
		q = c
		r = N
		s = O
		t = P
		u = bS
		goto a
	}
	bT = aQ
	goto C
az:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 16
	dU = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(ag)))
	dW = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	w = dV
	ah = dY
	bL = dW
	aN = dX
	goto aA
j:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bR
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = w
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bQ
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 16
	aQ = 0
	goto f
aB:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aO = d5
	goto aC
aD:
	d7 = *(*int32)(unsafe.Add(a, _consts[46]))
	ai = d7
	goto aE
aF:
	m.StepsLeft = b - 1
	d9 = Fn3063(m, ai, w)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		bP = ai
		bQ = aN
		bR = 0
		goto j
	}
	g = d9
	goto aG
aH:
	aP = aN
	goto aI
aJ:
	if aP != 0 {
		goto e
	}
	if ah == 0 {
		goto e
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3067(m, g, 0, w, ah, g)
	a = m.M
	b = m.StepsLeft
	bN = 1
	ee = m.G1
	if ee == bN {
		bP = g
		bQ = aP
		bR = bN
		goto j
	}
	goto aM
aN:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if bO&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(g+12))) = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bO&-4161537 | w<<15
	aQ = g
	goto f
aO:
	aQ = g
	goto f
D:
	aR = A
	goto E
F:
	m.StepsLeft = b - 1
	Fn3075(m, c, 0, S)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		l = B
		n = S
		o = aR
		p = v
		q = c
		r = N
		s = O
		t = P
		u = 2
		goto a
	}
	goto G
H:
	bU = R + 12
	bV = 0
	x = R + 20
	y = C << 2
	goto I
K:
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	aS = bY & 8192
	D = bY
	goto L
M:
	if aS == 0 {
		goto aP
	}
	b0 = base.B2i32(uint32(h) < uint32(int32(uint32(D)>>15)&127))
	if uint32(h) < uint32(int32(uint32(D)>>15)&127) {
		aC = z
		aD = h
		ab = T
		aE = z
		bp = b0
		goto h
	}
	b1 = z
	b2 = b0
aQ:
	ak = base.B2i32(ad != 2)
	E = b1
	F = b2
	goto N
aP:
	bZ = *(*int32)(unsafe.Add(a, uint32(z)))
	ex = base.B2i32(bZ <= h)
	if bZ <= h {
		b1 = ex
		b2 = D
		goto aQ
	}
	ey = *(*int32)(unsafe.Add(a, uint32(x)))
	aC = z
	aD = h
	ab = T
	aE = ey
	bp = D
	goto h
O:
	if ak != 0 {
		bm = ak
		bn = h
		bo = T
		goto ad
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	b4 = b3 & 8192
	if b4 != 0 {
		goto aR
	}
	eA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aT = eA
aS:
	U = base.B2i32(aT < 2)
	G = aT
	i = b4
	goto P
aR:
	aT = int32(uint32(b3)>>15) & 127
	goto aS
Q:
	b5 = eB
	goto R
S:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 3) != 0 {
		goto aT
	}
	a5 = U
aU:
	fg = m.G1
	if fg == 0 {
		az = a5
		aA = G
		aB = i
		goto d
	}
	cp = a5
	goto T
aT:
	H = 0
	eD = m.G1
	if eD == 2 {
		goto aV
	}
	aU = c
	b6 = H
	b7 = H
	b8 = H
aW:
	eM = m.G1
	if eM == 2 {
		goto aX
	}
	aV = H
aY:
	eT = m.G1
	if eT == 0 {
		goto aZ
	}
	I = aU
	J = b6
	cd = H
	aX = b7
	an = b8
	ce = H
a0:
	eW = m.G1
	if eW == 0 {
		goto a1
	}
	a1 = I
	a2 = J
a2:
	eY = m.G1
	ch = 0
	if base.B2i32(eY == ch)|base.B2i32(aV == ch) != 0 {
		goto a3
	}
a4:
	e0 = m.G1
	if e0 == 0 {
		goto a5
	}
	ap = a1
	cj = a2
a6:
	e1 = m.G1
	if e1 != 0 {
		goto a7
	}
	a3 = an + 12
a8:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aV == 1) != 0 {
		goto a9
	}
	ck = ap
ba:
	e5 = m.G1
	if e5 == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ff = m.G1
	if ff == 1 {
		l = U
		n = G
		o = i
		p = E
		q = c
		r = F
		s = x
		t = y
		u = 3
		goto a
	}
	a5 = co
	goto aU
aV:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 16
	eH = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(al)))
	eJ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(al)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(al)+12))
	aU = eI
	b6 = eJ
	b7 = eL
	b8 = eK
	goto aW
l:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = cn
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = cl
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = aX
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 16
	co = 0
	goto k
aX:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	aV = eS
	goto aY
aZ:
	eU = m.G0
	b9 = 16
	am = eU - b9
	m.G0 = am
	aW = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aU
	eV = *(*int32)(unsafe.Add(a, uint32(aW+8)))
	ca = *(*int32)(unsafe.Add(a, uint32(eV+b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = cb & 2147418113
	I = ca
	J = cc
	cd = base.B2i32(cc == 858980353)
	aX = aW
	an = am
	ce = cb
	goto a0
a1:
	if cd != 0 {
		W = I
		X = J
		goto b
	}
	if J == 1145307137 {
		W = I
		X = J
		goto b
	}
	if ce&2 == 0 {
		goto bc
	}
	ao = I
	V = J
bd:
	if V == 858980353 {
		W = ao
		X = V
		goto b
	}
	aZ = base.B2i32(V == 1145307137)
	if V == 1145307137 {
		W = ao
		X = aZ
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ao-4)))
	if a0 != 0 {
		ap = a0
		cj = aZ
		goto a6
	}
	W = a0
	X = aZ
b:
	a1 = W
	a2 = X
	goto a2
bc:
	cf = I
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = *(*int32)(unsafe.Add(a, uint32(cf-4)))
	aY = eX & -4
	cg = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cg&2 == 0 {
		cf = aY
		goto be
	}
	ao = aY
	V = cg & 2147418113
	goto bd
a3:
	ci = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, ci)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		cl = a1
		cm = a2
		cn = ci
		goto l
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	a3 = cj
	goto a8
a9:
	aq = 1
	a4 = 0
	m.StepsLeft = b - 1
	e3 = Fn8776(m, aX, ap, aq, a3, a4, a4, a4, aq)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == aq {
		cl = ap
		cm = a3
		cn = aq
		goto l
	}
	ck = e3
	goto ba
bb:
	m.G0 = an + 16
	co = ck
	goto k
U:
	as = cp
	goto V
W:
	if as != 0 {
		a8 = as
		av = G
		goto aa
	}
	if i != 0 {
		goto bf
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a6 = fj
bg:
	fk = *(*int32)(unsafe.Add(a, uint32(a6)))
	at = fk
	au = a6
	goto X
bf:
	a6 = c + 12
	goto bg
Y:
	m.StepsLeft = b - 1
	fm = Fn8777(m, at)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		l = at
		n = au
		o = i
		p = E
		q = c
		r = F
		s = x
		t = y
		u = 4
		goto a
	}
	a7 = fm
	goto Z
ab:
	j = 0
	fq = m.G1
	if fq == 2 {
		goto bh
	}
	a9 = j
	ba = j
	cq = j
	cr = j
	cs = j
bi:
	fA = m.G1
	if fA == 2 {
		goto bj
	}
	bb = j
bk:
	fH = m.G1
	if fH == 0 {
		goto bl
	}
	cx = j
	K = cq
	be = cr
	bf = j
	bg = cs
	cy = j
bm:
	fK = m.G1
	if fK == 0 {
		goto bn
	}
	bk = K
bo:
	fM = m.G1
	cB = 0
	if base.B2i32(fM == cB)|base.B2i32(bb == cB) != 0 {
		goto bp
	}
bq:
	fO = m.G1
	if fO == 0 {
		goto br
	}
	ax = bk
bs:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(bb == 1) != 0 {
		goto bt
	}
	cE = ax
bu:
	fS = m.G1
	if fS == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	f2 = m.G1
	if f2 == 1 {
		l = a8
		n = av
		o = i
		p = E
		q = c
		r = F
		s = x
		t = y
		u = 5
		goto a
	}
	bl = cH
	goto ac
bh:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 20
	fu = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(Y)))
	fw = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	a9 = fv
	ba = fw
	cq = fx
	cr = fz
	cs = fy
	goto bi
n:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = cG
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = a9
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = be
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 20
	cH = 0
	goto m
bj:
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD - 4
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	bb = fG
	goto bk
bl:
	fI = m.G0
	ct = 16
	bc = fI - ct
	m.G0 = bc
	bd = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = bd
	fJ = *(*int32)(unsafe.Add(a, uint32(bd+8)))
	cu = *(*int32)(unsafe.Add(a, uint32(fJ+ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = cv & 2147418113
	cx = base.B2i32(cw == 858980353)
	K = cu
	be = bd
	bf = cw
	bg = bc
	cy = cv
	goto bm
bn:
	if cx != 0 {
		Z = K
		goto c
	}
	if bf == 1145307137 {
		Z = K
		goto c
	}
	if cy&2 == 0 {
		goto bw
	}
	aw = K
	bi = bf
bx:
	if bi == 858980353 {
		Z = aw
		goto c
	}
	if bi == 1145307137 {
		Z = aw
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aw-4)))
	if bj != 0 {
		ax = bj
		goto bs
	}
	Z = bj
c:
	bk = Z
	goto bo
bw:
	cz = K
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = *(*int32)(unsafe.Add(a, uint32(cz-4)))
	bh = fL & -4
	cA = *(*int32)(unsafe.Add(a, uint32(bh)))
	if cA&2 == 0 {
		cz = bh
		goto by
	}
	aw = bh
	bi = cA & 2147418113
	goto bx
bp:
	cC = 0
	m.StepsLeft = b - 1
	Fn8614(m, 16845497, 2, cC)
	a = m.M
	b = m.StepsLeft
	fN = m.G1
	if fN == 1 {
		cF = bk
		cG = cC
		goto n
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	ay = 0
	m.StepsLeft = b - 1
	fQ = Fn8776(m, be, ax, a9, ba, ay, ay, ay, ay)
	a = m.M
	b = m.StepsLeft
	cD = 1
	fR = m.G1
	if fR == cD {
		cF = ax
		cG = cD
		goto n
	}
	cE = fQ
	goto bu
bv:
	m.G0 = bg + 16
	cH = cE
	goto m
ae:
	m.StepsLeft = b - 1
	f5 = Fn3077(m, ad, c)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		l = bm
		n = bn
		o = bo
		p = E
		q = c
		r = F
		s = x
		t = y
		u = 6
		goto a
	}
	cI = f5
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = Q + 12
	m.G0 = Q + 16
	m.StepsLeft = b
	return 2
ah:
	aF = *(*int32)(unsafe.Add(a, uint32(ab+aE)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if cJ&8192 == 0 {
		goto bz
	}
	bq = base.B2i32(C < int32(uint32(cJ)>>15)&127)
	if bq == 0 {
		br = bq
		bs = 2
		goto o
	}
	cM = bq
	cN = aF + 12
bA:
	ga = *(*int32)(unsafe.Add(a, uint32(cN+y)))
	br = cM
	bs = ga
o:
	aG = bs
	bt = br
	goto ai
bB:
	f9 = *(*int32)(unsafe.Add(a, uint32(aF+20)))
	cM = cL
	cN = f9
	goto bA
bz:
	cK = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	cL = base.B2i32(C < cK)
	if C < cK {
		goto bB
	}
	br = cL
	bs = 2
	goto o
aj:
	m.StepsLeft = b - 1
	gc = Fn3077(m, c, aG)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		l = aC
		n = aD
		o = ab
		p = aG
		q = c
		r = bt
		s = x
		t = y
		u = 7
		goto a
	}
	cO = gc
	goto ak
al:
	z = aC
	h = aD + 1
	T = ab + 4
	bW = cO
	bX = bt
	goto J
}
func Fn3974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b4 = base.B2i32(T == 17966328)
	if T == 17966328 {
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
	Fn4019(m, C, 17966328)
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
	aZ = Fn3087(m, O, P)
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
	cd = Fn5901(m, I)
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
	cx = *(*int32)(unsafe.Add(a, _consts[46]))
	aE = cx
	goto az
aA:
	m.StepsLeft = b - 1
	cz = Fn3063(m, aE, ad)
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
	cP = Fn3077(m, d, ae)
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
	Fn4467(m, B, d)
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
	Fn3075(m, O, P, aj)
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
	dk = *(*int32)(unsafe.Add(a, _consts[48]))
	al = dk
	am = bw ^ V - bw
	goto aL
aM:
	aK = 1
	m.StepsLeft = b - 1
	dm = Fn3252(m, al, aK, aK)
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
	Fn3075(m, O, P, an)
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
	dF = Fn3087(m, dE, e)
	a = m.M
	b = m.StepsLeft
	ao = dF
	goto ai
aj:
	m.StepsLeft = b - 1
	dH = Fn3077(m, d, ao)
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
	Fn4020(m, Y, 16778307)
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
func Fn4119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, cK, cL, cM, cN, cO, n, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var g, s, ar, as, bp, bq, H, A, w, cY, cZ, c0, c1, c2, c3, c4 int32
	var f, c5, c6, x, br, bs, c7, at, c, c8, bt, I, c9, da, db, dc int32
	var dd, J, de, df, dg, dh, e, bu, au, B, di, dj, dk, dl, dm, dn int32
	var do, K, dp, L, dq, dr, bv, N, O, ds, bw, dt, du, o, dv, P int32
	var dw, dx, bx, Q, R, dy, dz, by, dA, bz, dB, dC, bA, bB, bC, bD int32
	var bE, dD, bF, bG, bH, bI, dE, dF, av, dG, dH, dI, aw, ax, ay, az int32
	var aA, dJ, dK, dL, dM, dN, dO, S, dP, dQ, dR, bJ, dS, T, dT, dU int32
	var U, dV, dW, dX, dY, dZ, aB, d0, d1, d2, bK, aC, aD, d3, V, d4 int32
	var d5, d6, d7, d8, d9, ea, aE, eb, bL, ec, ed, aF, ee, bM, aG, aH int32
	var ef, eg, eh, ei, ej, W, ek, el, bN, em, bO, bP, en, bQ, bR, bS int32
	var bT, eo, ep, eq, er, es, et, aI, eu, ev, ew, bU, bV, ex, aJ, ey int32
	var aK, ez, aL, C, eA, eB, eC, D, eD, eE, bW, eF, X, Y, eG, eH int32
	var eI, bX, eJ, aM, eK, Z, bY, eL, bZ, aN, b0, eM, b1, b2, eN, b3 int32
	var aO, aa, aP, t, u, eO, eP, eQ, r, eR, eS, eT, eU, eV, eW, eX int32
	var b4, eY, eZ, d, b5, e0, e1, aQ, e2, e3, e4, e5, e6, e7, e8, e9 int32
	var b6, fa, b7, fb, aR, fc, b8, fd, fe, ff, fg, fh, fi, fj, b9, fk int32
	var fl, fm, ca, fn, aS, fo, ab, fp, fq, ac, fr, E, fs, ft, fu, fv int32
	var fw, ad, fx, fy, fz, fA, ae, cb, cc, cd, fB, fC, fD, fE, fF, fG int32
	var fH, ce, fI, fJ, cf, cg, ch, ci, fK, cj, ck, cl, fL, fM, fN, aT int32
	var cm, aU, aV, aW, cn, co, aX, fO, cp, fP, fQ, fR, fS, fT, fU, fV int32
	var fW, af, fX, fY, fZ, cq, f0, aY, f1, cr, f2, cs, ct, cu, aZ, a0 int32
	var f3, f4, f5, a1, f6, cv, a2, f7, f8, ag, f9, ga, ah, gb, a3, gc int32
	var gd, ge, gf, gg, ai, gh, gi, gj, gk, y, aj, cw, cx, gl, gm, gn int32
	var gp, gq, gr, gs, ak, gt, gu, a4, gv, F, z, al, gw, cy, gx, cz int32
	var a5, gy, gz, a6, gA, cA, gB, am, gC, an, gD, gE, cB, p, gF, a7 int32
	var a8, gG, gH, cC, cD, gI, a9, ba, gJ, gK, gL, cE, bb, gM, bc, bd int32
	var be, bf, gN, gO, gP, gQ, gR, gS, ao, gT, gU, gV, cF, gW, bg, gX int32
	var cG, gY, gZ, bh, g0, g1, g2, g3, g4, g5, bi, bj, bk, bl, g6, g7 int32
	var g8, g9, ha, ap, hb, bm, hc, cH, bn, bo, cI, hd, G, he, hf, aq int32
	var hg, cJ, hh, hi, hj, hk, h, i, j, k, l, hl, hm, hn, ho, hp int32
	var hq, q, hr, hs, ht int32
	v = 0
	cK = m.G1
	if cK == 2 {
		goto r
	}
	g = l0
	s = l1
	ar = l2
	as = l3
	bp = v
	bq = v
	H = v
	A = v
	w = v
s:
	cY = m.G1
	if cY == 2 {
		goto t
	}
	f = v
u:
	c5 = m.G1
	if c5 == 0 {
		goto v
	}
	at = bp
	c = bq
w:
	c8 = m.G1
	bt = 0
	if base.B2i32(c8 == bt)|base.B2i32(f == bt) != 0 {
		goto x
	}
	T = at
y:
	dT = m.G1
	if dT == 0 {
		goto z
	}
A:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	aJ = T
C:
	ey = m.G1
	if ey == 0 {
		goto D
	}
	aL = aJ
	C = H
E:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	D = aL
G:
	eD = m.G1
	if eD == 0 {
		goto H
	}
	X = D
	Y = A
I:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	bX = X
K:
	eJ = m.G1
	if eJ != 0 {
		goto L
	}
	aM = base.B2i32(s == 2)
M:
	eK = m.G1
	if eK == 0 {
		goto N
	}
	aa = aM
	aP = C
	t = Y
	u = w
O:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
	r = aP
Q:
	eR = m.G1
	if eR == 0 {
		goto R
	}
S:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
	aS = aa
U:
	fo = m.G1
	if fo != 0 {
		goto V
	}
	ab = base.B2i32(aS == 0)
W:
	fp = m.G1
	if fp == 0 {
		goto X
	}
	ac = ab
Y:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
	aY = ac
aa:
	f1 = m.G1
	if f1 == 0 {
		cv = aY
		a2 = r
		goto ab
	}
	cr = aY
ac:
	f2 = m.G1
	if f2 == 0 {
		goto ad
	}
	aZ = cr
	a0 = r
ae:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
	a1 = aZ
ag:
	f6 = m.G1
	if f6 == 0 {
		goto ah
	}
ai:
	cv = a1
	a2 = a0
ab:
	f7 = m.G1
	if f7 == 0 {
		goto aj
	}
	ag = cv
ak:
	f9 = m.G1
	if f9 == 0 {
		goto al
	}
	ah = ag
am:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(f == 8) != 0 {
		goto an
	}
	bg = ah
ao:
	gX = m.G1
	if gX == 0 {
		goto ap
	}
aq:
	cG = bg
ar:
	gY = m.G1
	if gY == 0 {
		goto as
	}
	bh = cG
at:
	g0 = m.G1
	if g0 == 0 {
		goto au
	}
	bi = bh
	bj = a2
	bk = t
	bl = u
av:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(f == 9) != 0 {
		goto aw
	}
h:
	g8 = m.G1
	if g8 == 0 {
		goto ax
	}
i:
	hk = m.G1
	if hk == 0 {
		goto ay
	}
az:
	m.StepsLeft = b
	return
r:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 36
	cO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(n)))
	cQ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(n)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(n)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(n)+32))
	cX = *(*int32)(unsafe.Add(a, uint32(n)+4))
	g = cP
	s = cX
	ar = cQ
	as = cR
	bp = cS
	bq = cT
	H = cU
	A = cV
	w = cW
	goto s
a:
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = l
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 4
	hq = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = k
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 36
	m.StepsLeft = b
	return
t:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	f = c4
	goto u
v:
	c6 = m.G0
	x = c6 + -64
	m.G0 = x
	br = int32(*(*uint8)(unsafe.Add(a, uint32(g+84))))
	*(*uint8)(unsafe.Add(a, uint32(x)+63)) = uint8(br)
	bs = 10
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = bs
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+55)) = uint8(c7)
	*(*int32)(unsafe.Add(a, uint32(x)+48)) = bs
	at = br
	c = x
	goto w
x:
	I = 0
	c9 = m.G1
	if c9 == 2 {
		goto aA
	}
	e = 1
	bu = I
	au = I
	B = I
aB:
	di = m.G1
	if di == 2 {
		goto aC
	}
	K = I
aD:
	dp = m.G1
	if dp != 0 {
		goto aE
	}
	L = base.B2i32(e < 0)
aF:
	dq = m.G1
	if dq == 0 {
		goto aG
	}
	N = L
	O = au
aH:
	ds = m.G1
	bw = 0
	if base.B2i32(ds == bw)|base.B2i32(K == bw) != 0 {
		goto aI
	}
	o = N
aJ:
	dv = m.G1
	if dv == 0 {
		goto aK
	}
	P = O
aL:
	dw = m.G1
	if dw == 0 {
		goto aM
	}
	Q = P
	R = B
aN:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(K == 1) != 0 {
		goto aO
	}
	bz = e
aP:
	dB = m.G1
	if dB == 0 {
		goto aQ
	}
	bB = bz
aR:
	bC = bB
	bD = Q
	bE = R
aS:
	dD = m.G1
	if dD == 0 {
		goto aT
	}
	bF = bC
	bG = o
	bH = bD
	bI = bE
aU:
	dE = m.G1
	if dE == 0 {
		goto aV
	}
	av = bF
aW:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(K == 2) != 0 {
		goto aX
	}
aY:
	dI = m.G1
	if dI == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dS = m.G1
	if dS == 1 {
		h = at
		i = H
		j = A
		k = w
		l = 0
		goto a
	}
	T = bJ
	goto y
aA:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 16
	dd = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(J)))
	df = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(J)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(J)+4))
	e = de
	bu = dh
	au = df
	B = dg
	goto aB
c:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = aA
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aw
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = az
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 16
	bJ = 0
	goto j
aC:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	K = do
	goto aD
aE:
	L = bu
	goto aF
aG:
	if L != 0 {
		bF = e
		bG = L
		bH = au
		bI = B
		goto aU
	}
	dr = *(*int32)(unsafe.Add(a, _consts[55]))
	if 4 < uint32(e) {
		goto k
	}
	if uint32(e) <= 2 {
		goto k
	}
	bv = e<<3 + 20
a0:
	N = dr
	O = bv
	goto aH
k:
	bv = 40
	goto a0
aI:
	m.StepsLeft = b - 1
	dt = Fn4463(m, N, 8, O)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		aw = e
		ax = N
		ay = O
		az = B
		aA = 0
		goto c
	}
	o = dt
	goto aJ
aK:
	*(*int64)(unsafe.Add(a, uint32(o+12))) = 2
	P = base.B2i32(uint32(e) < 5)
	goto aL
aM:
	if P != 0 {
		bC = e
		bD = P
		bE = B
		goto aS
	}
	dx = *(*int32)(unsafe.Add(a, uint32(o)))
	if dx&16777216 != 0 {
		goto a1
	}
	bx = 17968704
a2:
	Q = o + 16
	R = bx
	goto aN
a1:
	bx = 17968592
	goto a2
aO:
	m.StepsLeft = b - 1
	dz = Fn7450(m, Q, R, e)
	a = m.M
	b = m.StepsLeft
	by = 1
	dA = m.G1
	if dA == by {
		aw = e
		ax = o
		ay = Q
		az = R
		aA = by
		goto c
	}
	bz = dz
	goto aP
aQ:
	dC = *(*int32)(unsafe.Add(a, uint32(o)))
	bA = dC | 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	bB = bA
	goto aR
aT:
	bJ = o
	goto j
aV:
	dF = *(*int32)(unsafe.Add(a, _consts[7]))
	av = dF
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn3993(m, av, 16966559, 0)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		aw = av
		ax = bG
		ay = bH
		az = bI
		aA = 2
		goto c
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = T
	goto A
B:
	U = 0
	dV = m.G1
	if dV == 2 {
		goto a3
	}
	bK = U
	aC = U
	aD = U
a4:
	d3 = m.G1
	if d3 != 0 {
		goto a5
	}
	V = 0
a6:
	d4 = m.G1
	if d4 == 2 {
		goto a7
	}
	aE = U
a8:
	eb = m.G1
	bL = 0
	if base.B2i32(eb == bL)|base.B2i32(aE == bL) != 0 {
		goto a9
	}
	aF = aC
ba:
	ee = m.G1
	if ee == 0 {
		goto bb
	}
	aG = aF
	aH = aD
bc:
	ef = m.G1
	if ef == 0 {
		goto bd
	}
	W = V
be:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(aE == 1) != 0 {
		goto bf
	}
	bO = W
bg:
	bP = bO
bh:
	en = m.G1
	if en == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bV = 1
	ex = m.G1
	if ex == bV {
		h = T
		i = H
		j = A
		k = w
		l = bV
		goto a
	}
	aJ = bU
	goto C
a3:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 12
	dZ = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bK = d0
	aC = d2
	aD = d1
	goto a4
m:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = bT
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bQ
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bS
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 12
	bU = 0
	goto l
a5:
	V = bK
	goto a6
a7:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aE = ea
	goto a8
a9:
	m.StepsLeft = b - 1
	ec = Fn6648(m)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		bQ = V
		bR = aC
		bS = aD
		bT = 0
		goto m
	}
	aF = ec
	goto ba
bb:
	bM = *(*int32)(unsafe.Add(a, _consts[58]))
	aG = base.B2i32(aF == bM)
	aH = bM
	goto bc
bd:
	if aG == 0 {
		goto bj
	}
bk:
	ei = *(*int32)(unsafe.Add(a, _consts[59]))
	m.StepsLeft = b - 1
	ej = Fn9806(m, ei)
	a = m.M
	b = m.StepsLeft
	W = ej
	goto be
bj:
	eg = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+8)))
	if 0 <= eh {
		bP = V
		goto bh
	}
	goto bk
bf:
	m.StepsLeft = b - 1
	el = Fn9733(m, W)
	a = m.M
	b = m.StepsLeft
	bN = 1
	em = m.G1
	if em == bN {
		bQ = W
		bR = aG
		bS = aH
		bT = bN
		goto m
	}
	bO = el
	goto bg
bi:
	bU = bP
	goto l
D:
	if aJ != 0 {
		goto bl
	}
	aK = 0
bm:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aK
	ez = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aL = aK
	C = ez
	goto E
bl:
	aK = 6
	goto bm
F:
	m.StepsLeft = b - 1
	eB = Fn7939(m, 16794977, 9)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		h = aL
		i = C
		j = A
		k = w
		l = 2
		goto a
	}
	D = eB
	goto G
H:
	if D&1 != 0 {
		goto bn
	}
	m.StepsLeft = b - 1
	eE = Fn7945(m, D)
	a = m.M
	b = m.StepsLeft
	bW = eE
bo:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	X = bW
	Y = eF
	goto I
bn:
	bW = D<<8 | 14
	goto bo
J:
	m.StepsLeft = b - 1
	eH = Fn4775(m, C, X, Y)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		h = X
		i = C
		j = Y
		k = w
		l = 3
		goto a
	}
	bX = eH
	goto K
L:
	aM = bX
	goto M
N:
	if aM != 0 {
		goto i
	}
	Z = 0
	*(*uint8)(unsafe.Add(a, uint32(g+84))) = uint8(Z)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = Z
	bY = 12
	eL = *(*int32)(unsafe.Add(a, uint32(g+bY)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = eL
	bZ = *(*int32)(unsafe.Add(a, uint32(g+28)))
	aN = *(*int32)(unsafe.Add(a, uint32(bZ+16)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aN+44)))
	eM = *(*int32)(unsafe.Add(a, uint32(bZ+bY)))
	b1 = base.B2i32(b0 != eM)
	if b1 == Z {
		goto bp
	}
	b3 = b1
	aO = Z
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aO
	aa = b3
	aP = aO
	t = aN
	u = b0
	goto O
bp:
	b2 = aN + 48
	eN = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = b2
	aO = eN
	goto bq
P:
	m.StepsLeft = b - 1
	eP = Fn4592(m, 24600)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		h = aa
		i = aP
		j = t
		k = u
		l = 4
		goto a
	}
	r = eP
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[60]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	goto S
T:
	eT = m.G1
	if eT == 2 {
		goto br
	}
	d = r
	b5 = 0
bs:
	e0 = m.G0
	e1 = m.G1
	if e1 != 0 {
		goto bt
	}
	aQ = e0
bu:
	e2 = m.G1
	e3 = m.G1
	if e3 == 2 {
		goto bv
	}
	b6 = 0
bw:
	if base.B2i32(e2 == 0)|base.B2i32(b6 == 0) != 0 {
		goto bx
	}
	b8 = d
by:
	fd = m.G1
	if fd == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fn = m.G1
	if fn == 1 {
		h = aa
		i = r
		j = t
		k = u
		l = 5
		goto a
	}
	aS = ca
	goto U
bA:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = d
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = aQ
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 8
	ca = 0
	goto n
br:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 8
	eX = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(b4)))
	eZ = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	d = eY
	b5 = eZ
	goto bs
bt:
	aQ = b5
	goto bu
bv:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	b6 = e9
	goto bw
bx:
	fa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	switch fa {
	case 0:
		goto bB
	case 1:
		goto bC
	default:
	case 3:
		goto bD
	}
	m.StepsLeft = b - 1
	Fn9753(m, 16982940, 16908789, 108, 16851700)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fc = m.G1
	if fc == 1 {
		goto bA
	}
	b8 = aR
	goto by
bB:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61]))) = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = d
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 24584
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 8
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[63]))) = 4294967296
	*(*int32)(unsafe.Add(a, _consts[64])) = d
	m.StepsLeft = b - 1
	Fn9862(m, d)
	a = m.M
	b = m.StepsLeft
	aR = -1
	goto d
bD:
	m.StepsLeft = b - 1
	Fn9863(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60]))) = 2
	*(*int32)(unsafe.Add(a, _consts[62])) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	aR = fb
	goto d
bC:
	m.StepsLeft = b - 1
	Fn9863(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60]))) = 2
	b7 = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = b7
	aR = b7
	goto d
bz:
	m.G0 = aQ
	ca = b8
	goto n
V:
	ab = aS
	goto W
X:
	if ab != 0 {
		cr = ab
		goto ac
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ac = fq
	goto Y
Z:
	E = 0
	fs = m.G1
	if fs == 2 {
		goto bE
	}
	ae = ac
	cb = E
	cc = E
	cd = E
bF:
	fB = m.G1
	if fB == 2 {
		goto bG
	}
	ce = E
bH:
	fI = m.G1
	fJ = m.G1
	if fJ != 0 {
		goto bI
	}
	cf = 12
	cg = *(*int32)(unsafe.Add(a, uint32(ae+cf)))
	ch = 16
	ci = cg + ch
	fK = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+ch)))
	fL = *(*int32)(unsafe.Add(a, uint32(cl+44)))
	fM = *(*int32)(unsafe.Add(a, uint32(ck+cf)))
	if fL == fM {
		goto bJ
	}
	aT = cj
bK:
	cm = *(*int32)(unsafe.Add(a, uint32(cg+20)))
	aU = fK
	aV = cm
	aW = aT
	cn = base.B2i32(aT == cm)
bL:
	if cn != 0 {
		goto bM
	}
	co = 1
bN:
	aX = 0
	fO = m.G1
	if base.B2i32(fO == aX)|base.B2i32(ce == aX) != 0 {
		goto bO
	}
	cp = aX
bP:
	if cp != 0 {
		goto bQ
	}
bR:
	fQ = m.G1
	if fQ == 0 {
		goto bS
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	f0 = m.G1
	if f0 == 1 {
		h = ac
		i = r
		j = t
		k = u
		l = 6
		goto a
	}
	aY = cq
	goto aa
bE:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 16
	fw = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(ad)))
	fy = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fz = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fA = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = fx
	cb = fA
	cc = fy
	cd = fz
	goto bF
bT:
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = 0
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 4
	fW = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aU
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 16
	cq = 0
	goto o
bG:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 4
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	ce = fH
	goto bH
bI:
	aU = cb
	aV = cc
	aW = cd
	cn = E
	goto bL
bJ:
	fN = *(*int32)(unsafe.Add(a, uint32(cl+48)))
	aT = fN
	goto bK
bM:
	co = fI
	goto bN
bO:
	cp = co
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn9092(m, aV, aW)
	a = m.M
	b = m.StepsLeft
	fP = m.G1
	if fP == 1 {
		goto bT
	}
	goto bR
bS:
	cq = aU
	goto o
ad:
	cs = 12
	ct = g + cs
	cu = c + cs
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	aZ = ct
	a0 = cu
	goto ae
af:
	m.StepsLeft = b - 1
	f4 = Fn4026(m, s)
	a = m.M
	b = m.StepsLeft
	f5 = m.G1
	if f5 == 1 {
		h = aZ
		i = a0
		j = t
		k = u
		l = 7
		goto a
	}
	a1 = f4
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = a1
	goto ai
aj:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ag = base.B2i32(f8 != 10)
	goto ak
al:
	if ag != 0 {
		cG = ag
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	ga = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ah = ga
	goto am
an:
	a3 = 0
	gc = m.G1
	if gc == 2 {
		goto bU
	}
	y = s
	aj = ah
	cw = a3
	cx = a3
bV:
	gl = m.G1
	if gl == 2 {
		goto bW
	}
	ak = a3
bX:
	gt = m.G1
	if gt == 0 {
		goto bY
	}
	F = aj
	z = cw
	al = cx
bZ:
	gw = m.G1
	if F != 0 {
		goto b0
	}
	cy = 1
b1:
	if cy != 0 {
		goto b2
	}
	cA = F
b3:
	gB = m.G1
	if gB != 0 {
		goto b4
	}
	am = al + 12
b5:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(ak == 1) != 0 {
		goto b6
	}
	cB = am
b7:
	p = cB
b8:
	gF = m.G1
	if gF == 0 {
		goto b9
	}
	a7 = y
	a8 = z
ca:
	gG = m.G1
	if gG == 0 {
		goto cb
	}
	ba = a7
cc:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(ak == 2) != 0 {
		goto cd
	}
	cE = ba
ce:
	bb = cE
p:
	gM = m.G1
	if gM == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	gW = m.G1
	if gW == 1 {
		h = ah
		i = a2
		j = t
		k = u
		l = 8
		goto a
	}
	bg = cF
	goto ao
bU:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 16
	gg = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(ai)))
	gi = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	gk = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	y = gh
	aj = gk
	cw = gi
	cx = gj
	goto bV
e:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = bf
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bc
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = be
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = al
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 16
	cF = 0
	goto q
bW:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	ak = gs
	goto bX
bY:
	gu = m.G0
	a4 = gu - 16
	m.G0 = a4
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = aj
	gv = *(*int32)(unsafe.Add(a, _consts[65]))
	F = base.B2i32(aj != 2)
	z = gv
	al = a4
	goto bZ
b0:
	cy = gw
	goto b1
b2:
	gx = m.G1
	cz = 0
	if base.B2i32(gx == cz)|base.B2i32(ak == cz) != 0 {
		goto cg
	}
	a6 = F
ch:
	gA = m.G1
	if gA == 0 {
		p = a6
		goto b8
	}
	cA = a6
	goto b3
cg:
	a5 = 0
	m.StepsLeft = b - 1
	gy = Fn8762(m, y, z, a5, a5)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		bc = y
		bd = F
		be = z
		bf = a5
		goto e
	}
	a6 = gy
	goto ch
b4:
	am = cA
	goto b5
b6:
	an = 1
	m.StepsLeft = b - 1
	gD = Fn8759(m, y, z, an, am, an)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == an {
		bc = y
		bd = am
		be = z
		bf = an
		goto e
	}
	cB = gD
	goto b7
b9:
	a7 = 2
	a8 = base.B2i32(p == 10)
	goto ca
cb:
	if a8 != 0 {
		bb = a7
		goto p
	}
	gH = base.B2i32(p == 0)
	if p == 0 {
		a9 = gH
		goto f
	}
	cC = p & 3
	if cC != 0 {
		a9 = cC
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	gI = base.B2i32(cD&31 != 5)
	if cD&31 != 5 {
		a9 = gI
		goto f
	}
	bb = p
	goto p
f:
	ba = a9
	goto cc
cd:
	m.StepsLeft = b - 1
	gK = Fn7618(m, p)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		bc = ba
		bd = p
		be = a8
		bf = 2
		goto e
	}
	cE = gK
	goto ce
cf:
	m.G0 = al + 16
	cF = bb
	goto q
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bg
	goto aq
as:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	bh = gZ
	goto at
au:
	if bh != 0 {
		goto h
	}
	g1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+55)) = uint8(g1)
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bi = g5
	bj = g2
	bk = g3
	bl = g4
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4114(m, s, bi, bj, ar, bk, bl, 0, as)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		h = bi
		i = bj
		j = bk
		k = bl
		l = 9
		goto a
	}
	goto h
ax:
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ha = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(g9+12))) = ha
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hb = m.G0
	bm = hb - 16
	m.G0 = bm
	if ap == 0 {
		goto g
	}
	hc = *(*int32)(unsafe.Add(a, _consts[66]))
	if hc != 0 {
		goto ci
	}
	m.StepsLeft = b - 1
	Fn9849(m, ap)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = bm + 16
	*(*int32)(unsafe.Add(a, uint32(g+76))) = s
	cJ = g + 84
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(cJ))))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	hj = hh | hi
	*(*uint8)(unsafe.Add(a, uint32(cJ))) = uint8(hj)
	goto i
ci:
	cH = *(*int32)(unsafe.Add(a, _consts[67]))
	if cH == 0 {
		goto cj
	}
	G = cH
ck:
	if G == 0 {
		aq = G
		goto b
	}
	he = *(*int32)(unsafe.Add(a, _consts[68]))
	if he != 0 {
		aq = G
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, uint32(G+328)))
	m.StepsLeft = b - 1
	Fn4538(m, hf, ap)
	a = m.M
	b = m.StepsLeft
	goto g
b:
	m.StepsLeft = b - 1
	hg = Fn4448(m, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4538(m, hg, ap)
	a = m.M
	b = m.StepsLeft
	goto g
cj:
	bn = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = bn
	bo = 0
	if bn == bo {
		aq = bo
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bn+28)))
	if cI == 0 {
		aq = bo
		goto b
	}
	hd = *(*int32)(unsafe.Add(a, uint32(cI+12)))
	G = hd
	goto ck
ay:
	m.G0 = c - -64
	goto az
}
func Fn4199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	var aG, q, aH, r, bu, bv, s, u, ew, cz, l, aI, ex, aJ, ey, ez int32
	var cA, aK, eA, aL, eB, aM, eC, cB, aN, eD, bw, I, cC, cD, cE, cF int32
	var bx, cG, cH, cI, by, cJ, cK, eE, ae, cL, bz, af, ag, eF, bA, cM int32
	var cN, ah, eG, cO, bB, cP, v, cQ, z, w, g, A, cR, cS, ai, aO int32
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
	aH = cc
	r = b7
	bu = ct
	bv = cu
	s = ca
	u = cb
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
	g = s
	A = u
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
	aB = g
	aC = A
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
	ca = eg
	cb = ef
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
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = bk
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = bj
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
		dQ = s
		dR = u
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
		aB = s
		aC = u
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
		aa = s
		ab = u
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
	af = Fn9848(m, bz)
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
		dJ = s
		dK = bz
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
	g = d + 1
	A = bz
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
		aa = s
		ab = u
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
		aa = s
		ab = u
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
		aB = s
		aC = u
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
	aa = s
	ab = u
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
	Fn9849(m, v)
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
	a8 = g
	a9 = A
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
	eL = Fn3608(m, aj, bv, ad)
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
		bj = g
		bk = A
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
	eS = Fn9840(m, dv)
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
	eU = Fn4199(m, v, cv, bs, bt, ad, cw)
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
		bj = g
		bk = A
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
	Fn9849(m, v)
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
	a8 = g
	a9 = A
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
	e7 = Fn3608(m, G, bv, ad)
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
	s = aa
	u = ab
	goto y
}
func Fn4219(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bP, bQ, bR, bS, bT, x, bU, bV, bW, bX, bY, bZ, b0, c, A int32
	var u, t, a0, a1, ap, b1, b2, b3, b4, b5, b6, b7, g, b8, b9, a2 int32
	var B, d, ca, cb, a3, cc, cd, a4, r, ce, V, cf, a5, aq, ar, F int32
	var G, cg, a6, ch, a7, ci, cj, W, ck, cl, cm, cn, co, X, cp, cq int32
	var cr, cs, v, C, H, a8, ct, cu, cv, cw, cx, cy, cz, as, cA, D int32
	var cB, cC, a9, ba, bb, Y, Z, cD, at, bc, cE, bd, cF, cG, cH, be int32
	var cI, bf, aa, ab, cJ, cK, au, cL, bg, cM, cN, bh, bi, bj, bk, cO int32
	var cP, cQ, cR, cS, cT, ac, cU, cV, cW, bl, cX, h, cY, bm, cZ, c0 int32
	var bn, av, bo, c1, bp, aw, ax, bq, e, f, ay, c2, c3, az, ad, c4 int32
	var c5, c6, br, c7, aA, bs, aB, bt, ae, aC, af, aD, c8, c9, da, E int32
	var I, J, K, L, db, dc, dd, aE, aF, aG, aH, aI, de, bu, df, dg int32
	var dh, di, dj, dk, dl, bv, dm, dn, do, dp, dq, dr, ds, bw, dt, du int32
	var aJ, dv, bx, by, dw, dx, dy, dz, dA, dB, dC, bz, dD, dE, dF, dG int32
	var dH, dI, dJ, aK, ag, N, ah, aL, dK, ai, dL, aM, O, dM, aN, bA int32
	var dN, dO, aO, bB, dP, dQ, aP, bC, dR, dS, bD, aj, dT, aQ, aR, ak int32
	var aS, dU, dV, dW, s, i, w, P, Q, dX, bE, bF, dY, aT, bG, dZ int32
	var bH, d0, d1, bI, al, bJ, d2, bK, aU, bL, d3, aV, bM, R, d4, bN int32
	var S, T, U, am, d5, an, d6, d7, d8, d9, aW, ea, eb, ao, ec, ed int32
	var ee, aX, bO, ef, eg, aY, aZ, eh, ei, ej, j, k, l, n, o, p int32
	var q, ek, el, em, en, eo, ep, y, eq, er, es int32
	z = 0
	bP = m.G1
	if bP == 2 {
		goto j
	}
	c = l0
	A = l1
	u = z
	t = z
	a0 = z
	a1 = z
	ap = z
k:
	b1 = m.G1
	if b1 == 2 {
		goto l
	}
	g = z
m:
	b8 = m.G1
	if b8 == 0 {
		goto n
	}
	B = a0
	d = a1
o:
	ca = m.G1
	if ca|B != 0 {
		goto p
	}
	r = A >> 1
q:
	ce = m.G1
	if ce != 0 {
		goto r
	}
	V = base.B2i32(c == 0)
s:
	cf = m.G1
	if cf == 0 {
		goto t
	}
	F = V
	G = B
u:
	cg = m.G1
	if F != 0 {
		goto v
	}
	a6 = 1
w:
	if a6 != 0 {
		goto x
	}
y:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	h = u
A:
	cY = m.G1
	if cY == 0 {
		goto B
	}
	e = F
	f = t
	ay = G
C:
	c2 = m.G1
	if c2 == 0 {
		goto D
	}
	ad = ay
E:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
G:
	c6 = m.G1
	if c6 == 0 {
		s = c
		i = e
		w = h
		P = f
		Q = ad
		goto b
	}
	br = ad
H:
	c7 = m.G1
	if c7 == 0 {
		goto I
	}
	ae = c
	aC = h
	af = f
	aD = br
J:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
L:
	da = m.G1
	if da == 0 {
		goto M
	}
	E = ae
	I = e
	J = aC
	K = af
	L = aD
c:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
O:
	dd = m.G1
	if dd == 0 {
		goto P
	}
	aE = E
	aF = I
	aG = J
	aH = K
	aI = L
Q:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 6) != 0 {
		goto R
	}
S:
	dJ = m.G1
	if dJ == 0 {
		goto T
	}
	aK = aE
	ag = aF
	N = aG
	ah = aH
	aL = aI
U:
	dK = m.G1
	if dK == 0 {
		goto V
	}
	ak = aK
	aS = N
W:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(g == 7) != 0 {
		goto X
	}
Y:
	dW = m.G1
	if dW == 0 {
		goto Z
	}
	s = ak
	i = ag
	w = aS
	P = ah
	Q = aL
b:
	dX = m.G1
	if dX == 0 {
		goto aa
	}
	S = w
	T = P
	U = Q
	am = r
ab:
	d5 = m.G1
	if d5 == 0 {
		goto ac
	}
	an = U
ad:
	d6 = m.G1
	if d6 == 0 {
		goto ae
	}
af:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(g == 8) != 0 {
		goto ag
	}
d:
	d9 = m.G1
	if d9 == 0 {
		goto ah
	}
	aW = an
ai:
	ea = m.G1
	if ea == 0 {
		goto aj
	}
	ao = s
ak:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(g == 9) != 0 {
		goto al
	}
am:
	ee = m.G1
	if ee == 0 {
		goto an
	}
	aX = ao
	bO = aW
ao:
	ef = m.G1
	if ef == 0 {
		goto ap
	}
	aY = aX
	aZ = i
aq:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(g == 10) != 0 {
		goto ar
	}
as:
	ej = m.G1
	if ej == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 28
	bT = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	bV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(x)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(x)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = bU
	A = b0
	u = bV
	t = bW
	a0 = bX
	a1 = bY
	ap = bZ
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
	y = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = p
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 28
	m.StepsLeft = b
	return 0
l:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	g = b7
	goto m
n:
	b9 = m.G0
	a2 = b9 + -64
	m.G0 = a2
	B = base.B2i32(A&1 == 0)
	d = a2
	goto o
p:
	cb = m.G1
	a3 = 0
	if base.B2i32(cb == a3)|base.B2i32(g == a3) != 0 {
		goto au
	}
	a4 = ap
av:
	r = a4
	goto q
au:
	m.StepsLeft = b - 1
	cc = Fn5901(m, A)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		j = c
		k = A
		l = u
		n = t
		o = B
		p = ap
		q = 0
		goto a
	}
	a4 = cc
	goto av
r:
	V = A
	goto s
t:
	if V != 0 {
		E = c
		I = V
		J = u
		K = t
		L = B
		goto c
	}
	a5 = c & 3
	if a5 != 0 {
		E = c
		I = a5
		J = u
		K = t
		L = B
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = aq & 2048
	if ar != 0 {
		E = c
		I = aq
		J = u
		K = t
		L = ar
		goto c
	}
	F = base.B2i32(aq&16415 != 16389)
	G = ar
	goto u
v:
	a6 = cg
	goto w
x:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 1) != 0 {
		goto aw
	}
ax:
	goto y
aw:
	m.StepsLeft = b - 1
	Fn7564(m, c)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	ci = m.G1
	if ci == a7 {
		j = c
		k = F
		l = u
		n = t
		o = G
		p = r
		q = a7
		goto a
	}
	goto ax
z:
	W = 0
	ck = m.G1
	if ck == 2 {
		goto ay
	}
	v = c
	C = 17967856
	H = W
	a8 = W
az:
	ct = m.G1
	if ct == 2 {
		goto aA
	}
	as = W
aB:
	cA = m.G1
	if cA != 0 {
		goto aC
	}
	D = base.B2i32(v == 0)
aD:
	cB = m.G1
	if cB == 0 {
		goto aE
	}
	bb = W
	Y = H
	Z = D
aF:
	cD = m.G1
	if cD == 0 {
		goto aG
	}
aH:
	cE = m.G1
	bd = 0
	if base.B2i32(cE == bd)|base.B2i32(as == bd) != 0 {
		goto aI
	}
aJ:
	cG = m.G1
	if cG == 0 {
		goto aK
	}
aL:
	cH = m.G1
	if cH == 0 {
		goto aM
	}
	aa = Y
	ab = Z
e:
	cJ = m.G1
	if cJ == 0 {
		goto aN
	}
	au = C
aO:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(as == 1) != 0 {
		goto aP
	}
aQ:
	cN = m.G1
	if cN == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cX = m.G1
	if cX == 1 {
		j = c
		k = F
		l = u
		n = t
		o = G
		p = r
		q = 2
		goto a
	}
	h = bl
	goto A
ay:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 16
	co = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(X)))
	cq = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(X)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(X)+12))
	v = cp
	C = cq
	H = cs
	a8 = cr
	goto az
g:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = bk
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = v
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bi
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 16
	bl = 0
	goto f
aA:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	as = cz
	goto aB
aC:
	D = a8
	goto aD
aE:
	if D != 0 {
		aa = H
		ab = D
		goto e
	}
	if v&3 != 0 {
		aa = H
		ab = D
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(v)))
	if cC&31 != 12 {
		aa = H
		ab = D
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v+16)))
	ba = a9 & -2
	bb = ba
	Y = a9
	Z = ba
	goto aF
aG:
	at = bb
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == at {
		goto aL
	}
	bc = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if bc != 0 {
		at = bc
		goto aS
	}
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4019(m, Z, C)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		bh = C
		bi = Y
		bj = Z
		bk = 0
		goto g
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	be = v + 20
	if Y&1 != 0 {
		goto aT
	}
	cI = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = cI
aU:
	bl = bf
	goto f
aT:
	bf = be
	goto aU
aN:
	cK = *(*int32)(unsafe.Add(a, uint32(C)))
	au = cK
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn4020(m, v, au)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cM = m.G1
	if cM == bg {
		bh = au
		bi = aa
		bj = ab
		bk = bg
		goto g
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	cZ = base.B2i32(bm == 0)
	if bm == 0 {
		aE = c
		aF = cZ
		aG = h
		aH = t
		aI = G
		goto Q
	}
	c0 = m.G0
	bn = 16
	av = c0 - bn
	m.G0 = av
	bo = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = bo
	c1 = *(*int32)(unsafe.Add(a, uint32(bo+28)))
	bp = *(*int32)(unsafe.Add(a, uint32(c1+8)))
	m.G0 = av + bn
	aw = h + 8
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax != 0 {
		goto aV
	}
	bq = bp
aW:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bq
	e = ax
	f = bp
	ay = aw
	goto C
aV:
	bq = ax
	goto aW
D:
	if e != 0 {
		br = ay
		goto H
	}
	c3 = base.B2i32(f == 0)
	if f == 0 {
		s = c
		i = e
		w = h
		P = f
		Q = c3
		goto b
	}
	az = f & 3
	if az != 0 {
		s = c
		i = e
		w = h
		P = f
		Q = az
		goto b
	}
	ad = az
	goto E
F:
	m.StepsLeft = b - 1
	Fn4467(m, c, f)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		j = c
		k = e
		l = h
		n = f
		o = ad
		p = r
		q = 3
		goto a
	}
	goto G
I:
	aA = base.B2i32(e == f)
	if e == f {
		s = c
		i = e
		w = h
		P = f
		Q = aA
		goto b
	}
	bs = h + 16
	aB = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = *(*int32)(unsafe.Add(a, _consts[69]))
	if aB != 0 {
		aK = c
		ag = e
		N = aB
		ah = bt
		aL = aA
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c
	ae = d + 32
	aC = aB
	af = bt
	aD = aA
	goto J
K:
	m.StepsLeft = b - 1
	Fn3993(m, af, 16995078, ae)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		j = ae
		k = e
		l = aC
		n = af
		o = aD
		p = r
		q = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn4103(m, E)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		j = E
		k = I
		l = J
		n = K
		o = L
		p = r
		q = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	bu = 0
	df = m.G1
	if df == 2 {
		goto aX
	}
	bv = bu
aY:
	dm = m.G1
	if dm == 2 {
		goto aZ
	}
	bw = bu
a0:
	dt = m.G1
	if dt == 0 {
		goto a1
	}
	aJ = bv
a2:
	dv = m.G1
	bx = 0
	if base.B2i32(dv == bx)|base.B2i32(bw == bx) != 0 {
		goto a3
	}
a4:
	dx = m.G1
	if dx == 0 {
		goto a5
	}
a6:
	dI = m.G1
	if dI == 1 {
		j = aE
		k = aF
		l = aG
		n = aH
		o = aI
		p = r
		q = 6
		goto a
	}
	goto S
aX:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bv = dl
	goto aY
a7:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = by
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	bz = 4
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + bz
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = aJ
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + bz
	goto a6
aZ:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	bw = ds
	goto a0
a1:
	du = *(*int32)(unsafe.Add(a, _consts[69]))
	aJ = du
	goto a2
a3:
	by = 0
	m.StepsLeft = b - 1
	Fn3993(m, aJ, 16778589, by)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto a7
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ai = 0
	dL = m.G0
	aM = dL - 16
	if 174 < uint32(N) {
		goto a8
	}
	O = N
a9:
	if O == 0 {
		aQ = ai
		goto h
	}
	dM = *(*int32)(unsafe.Add(a, _consts[70]))
	if uint32(dM) <= uint32(O) {
		aQ = ai
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, _consts[71]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = aN
	bA = aN + 20
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(aN+16))))
	if dN&1 == 0 {
		goto ba
	}
	aO = bA
bb:
	bB = int32(uint32(O) >> 9)
	dP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if uint32(dP) <= uint32(bB) {
		aj = ai
		goto i
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	aP = *(*int32)(unsafe.Add(a, uint32(dQ+bB<<2)))
	if aP == 0 {
		aj = ai
		goto i
	}
	bC = aP + 20
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(aP+16))))
	if dR&1 != 0 {
		goto bc
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = dS
bd:
	aj = bD + O&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aM + 12
	if aj == 0 {
		goto be
	}
	dT = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	aQ = dT
h:
	aR = aQ
bf:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aK
	ak = d + 48
	aS = aR
	goto W
a8:
	O = int32(uint32(N) >> 4)
	goto a9
ba:
	dO = *(*int32)(unsafe.Add(a, uint32(bA)))
	aO = dO
	goto bb
bc:
	bD = bC
	goto bd
be:
	aR = 0
	goto bf
X:
	m.StepsLeft = b - 1
	Fn3993(m, ah, 16995226, ak)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		j = ak
		k = ag
		l = aS
		n = ah
		o = aL
		p = r
		q = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bE = 16
	bF = w + bE
	dY = m.G0
	aT = dY - bE
	m.G0 = aT
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = bG
	dZ = *(*int32)(unsafe.Add(a, uint32(bG+8)))
	m.StepsLeft = b - 1
	bH = Fn8605(m, dZ)
	a = m.M
	b = m.StepsLeft
	if bH != 0 {
		goto bg
	}
	bI = 0
bh:
	m.G0 = aT + 16
	*(*int32)(unsafe.Add(a, uint32(bF))) = bI
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(al)+8)) = base.I64_extend_i32_u(r)
	bJ = *(*int32)(unsafe.Add(a, uint32(al)+24))
	*(*int32)(unsafe.Add(a, uint32(al)+28)) = bJ
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = bJ
	d2 = m.G0
	bK = 16
	aU = d2 - bK
	m.G0 = aU
	bL = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = bL
	d3 = *(*int32)(unsafe.Add(a, uint32(bL+28)))
	aV = *(*int32)(unsafe.Add(a, uint32(d3+8)))
	m.G0 = aU + bK
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bM = w + 8
	R = *(*int32)(unsafe.Add(a, uint32(bM)))
	d4 = base.B2i32(aV == R)
	if aV == R {
		goto bi
	}
	bN = R
bj:
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	S = R
	T = d4
	U = base.B2i32(R == 0)
	am = aV
	goto ab
bg:
	d0 = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+32)))
	bI = d1
	goto bh
bi:
	bN = i
	goto bj
ac:
	if U != 0 {
		aW = U
		goto ai
	}
	if T == 0 {
		aX = s
		bO = U
		goto ao
	}
	an = base.B2i32(i == 0)
	goto ad
ae:
	if an != 0 {
		goto d
	}
	if i&3 != 0 {
		goto d
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4467(m, s, i)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		j = s
		k = i
		l = S
		n = T
		o = an
		p = am
		q = 8
		goto a
	}
	goto d
ah:
	m.G0 = d - -64
	m.StepsLeft = b
	return s
aj:
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	eb = *(*int32)(unsafe.Add(a, _consts[69]))
	ao = eb
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3993(m, ao, 16872264, d)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		j = ao
		k = i
		l = S
		n = T
		o = aW
		p = am
		q = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = S
	eg = *(*int32)(unsafe.Add(a, _consts[69]))
	aY = d + 16
	aZ = eg
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3993(m, aZ, 16995110, aY)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		j = aY
		k = aZ
		l = S
		n = T
		o = bO
		p = am
		q = 10
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4502(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, cv, cw, cx, cy, cz, j, cA, cB, cC, cD, cE, c, a5, a6, a7 int32
	var H, cF, cG, cH, cI, cJ, cK, cL, g, cM, cN, a8, at, e, cO, au int32
	var I, a9, av, cP, J, aw, ax, ba, ay, az, aA, aB, aC, K, aD, aE int32
	var cQ, bb, y, cR, cS, cT, cU, cV, z, cW, cX, cY, cZ, c0, k, bc int32
	var bd, be, bf, c1, c2, c3, c4, c5, c6, c7, bg, c8, c9, bh, bi, bj int32
	var da, bk, db, bl, aF, A, L, dc, dd, aG, aH, de, bm, bn, df, dg int32
	var N, dh, bo, bp, di, bq, dj, dk, dl, br, bs, dm, dn, do, dp, dq int32
	var dr, ds, B, dt, du, dv, bt, dw, l, dx, bu, dy, O, P, dz, Q int32
	var dA, C, dB, dC, dD, dE, dF, R, dG, dH, dI, dJ, S, bv, bw, bx int32
	var dK, dL, dM, dN, dO, dP, dQ, by, dR, dS, aI, bz, bA, bB, bC, bD int32
	var dT, T, dU, bE, U, bF, V, dV, bG, dW, bH, bI, bJ, bK, bL, dX int32
	var aJ, aK, dY, bM, dZ, d0, d1, d2, d3, d4, d5, d6, W, d7, d8, d9 int32
	var bN, ea, eb, ec, bO, bP, X, ed, ee, Y, bQ, ef, eg, eh, ei, bR int32
	var D, ej, bS, bT, Z, ek, el, aL, em, bU, en, bV, aM, eo, ep, eq int32
	var er, es, et, aa, eu, ev, ew, ex, h, ab, ac, ad, ey, ez, eA, eB int32
	var eC, eD, eE, ae, eF, eG, bW, eH, eI, bX, eJ, eK, aN, eL, aO, eM int32
	var bY, eN, eO, af, eP, eQ, eR, bZ, eS, aP, aQ, eT, eU, eV, eW, eX int32
	var eY, ag, eZ, e0, e1, aR, e2, b0, e3, n, f, ah, ai, e4, aj, ak int32
	var e5, b1, e6, al, e7, e8, e9, fa, fb, b2, fc, fd, am, b3, fe, ff int32
	var fg, fh, fi, fj, fk, b4, fl, fm, b5, b6, fn, b7, b8, b9, fo, aS int32
	var fp, aT, fq, ca, cb, fr, fs, cc, ft, fu, fv, fw, fx, fy, fz, cd int32
	var fA, fB, fC, ce, fD, cf, aU, fE, aV, fF, fG, fH, fI, fJ, an, fK int32
	var fL, fM, fN, ao, o, aW, cg, fO, fP, fQ, fR, fS, fT, fU, ap, fV int32
	var fW, ch, p, fX, ci, fY, fZ, E, f0, aX, f1, cj, f2, ck, F, aq int32
	var aY, f3, f4, cl, f5, ar, f6, aZ, f7, f8, f9, cm, ga, gb, cn, a0 int32
	var gc, gd, ge, gf, co, cp, gg, a1, a2, a3, a4, gh, gi, gj, gk, gl int32
	var gm, as, gn, gp, gq, cq, gr, cr, cs, gs, q, r, s, t, u, gt int32
	var gu, gv, gw, gx, gy, v, gz, gA, gB int32
	var gC, i, gD, ct, cu, w, G, x int64
	_ = ee
	d = 0
	cv = m.G1
	if cv == 2 {
		goto o
	}
	c = l0
	a5 = d
	a6 = d
	a7 = d
	H = d
	i = 0
p:
	cF = m.G1
	if cF == 2 {
		goto q
	}
	g = d
r:
	cM = m.G1
	if cM == 0 {
		goto s
	}
	at = a5
	e = a7
t:
	cO = m.G1
	if cO == 0 {
		goto u
	}
	K = at
	aD = a6
	aE = H
v:
	cQ = m.G1
	bb = 0
	if base.B2i32(cQ == bb)|base.B2i32(g == bb) != 0 {
		goto w
	}
	l = aE
x:
	dx = m.G1
	if dx == 0 {
		goto y
	}
	O = K
	P = aD
z:
	dz = m.G1
	if dz == 0 {
		goto A
	}
	Q = O
B:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
D:
	eb = m.G1
	if eb == 0 {
		goto E
	}
	bO = P
F:
	bP = Q
	X = bO
G:
	ed = m.G1
	if ed == 0 {
		goto H
	}
	Y = bP
	w = i
I:
	bQ = 1
	ef = m.G1
	if ef|Y == 0 {
		D = base.I32_wrap_i64(w)<<(uint(bQ)%32) | bQ
		goto J
	}
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(g == 2) != 0 {
		goto K
	}
	bR = Y
L:
	D = bR
J:
	ej = m.G1
	if ej == 0 {
		goto M
	}
	aM = X
N:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
	b0 = c
P:
	e3 = m.G1
	if e3 == 0 {
		cs = D
		goto Q
	}
	n = b0
	f = D
	ah = aM
	ai = l
	G = w
b:
	e4 = m.G1
	if e4 == 0 {
		goto R
	}
	aj = ah
	ak = ai
S:
	e5 = m.G1
	if ak != 0 {
		goto T
	}
	b1 = 1
U:
	if b1 != 0 {
		goto V
	}
	aU = aj
W:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(g == 5) != 0 {
		goto X
	}
	cr = f
Y:
	cs = cr
Q:
	gs = m.G1
	if gs == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 28
	cz = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(j)))
	cB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	gC = *(*int64)(unsafe.Add(a, uint32(j)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = cA
	a5 = cE
	a6 = cB
	a7 = cC
	H = cD
	i = gC
	goto p
a:
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = u
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx + 4
	gy = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(v)+20)) = x
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 28
	m.StepsLeft = b
	return 0
q:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	g = cL
	goto r
s:
	cN = m.G0
	a8 = cN - 16
	m.G0 = a8
	at = base.B2i32(c == 0)
	e = a8
	goto t
u:
	if at != 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if base.B2i32(au&31 == 26)&base.B2i32(au&127002 != 53274) == 0 {
		goto aa
	}
	J = au & 131072
	if J != 0 {
		goto ab
	}
	aw = 1610612736
ac:
	ax = aw & 268435456
	if ax != 0 {
		n = c
		f = aw
		ah = J
		ai = ax
		G = i
		goto b
	}
	if J != 0 {
		goto ad
	}
	ba = 1610612736
ae:
	aA = ba
	aB = J
	aC = ax
g:
	K = aA
	aD = aB
	aE = aC
	goto v
f:
	ay = *(*int32)(unsafe.Add(a, uint32(c+8)))
	az = ay & 268435456
	if az != 0 {
		n = c
		f = ay
		ah = az
		ai = H
		G = i
		goto b
	}
	aA = ay
	aB = az
	aC = H
	goto g
aa:
	I = c + 8
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	av = a9 & 268435456
	if av != 0 {
		n = c
		f = a9
		ah = I
		ai = av
		G = i
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	aA = cP
	aB = I
	aC = av
	goto g
ab:
	aw = 1879048193
	goto ac
ad:
	ba = 1879048193
	goto ae
w:
	y = 0
	cR = m.G1
	if cR == 2 {
		goto af
	}
	k = K
	bc = y
	bd = y
	be = y
	bf = y
ag:
	c1 = m.G1
	if c1 == 2 {
		goto ah
	}
	bg = y
ai:
	c8 = m.G1
	if c8 == 0 {
		goto aj
	}
	bl = bc
	aF = bd
	A = be
	L = bf
ak:
	dc = m.G1
	if dc == 0 {
		goto al
	}
	aG = bl
	aH = aF
am:
	de = m.G1
	bm = 0
	if base.B2i32(de == bm)|base.B2i32(bg == bm) != 0 {
		goto an
	}
	N = A
ao:
	dh = m.G1
	if N != 0 {
		goto ap
	}
	bo = 1
aq:
	if bo == 0 {
		bq = N
		goto ar
	}
	bp = N
as:
	di = m.G1
	if di == 0 {
		bs = k&1811415040 | 335544321
		goto at
	}
	bq = bp
ar:
	dj = m.G1
	if dj != 0 {
		goto au
	}
	dk = *(*int32)(unsafe.Add(a, _consts[72]))
	dl = base.I32_div_s(bq-dk, int32(20))
	br = dl | k&1878523904 | 268435456
av:
	bs = br
at:
	dm = m.G1
	if dm == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dw = m.G1
	if dw == 1 {
		q = c
		r = K
		s = aD
		t = aE
		x = i
		u = 0
		goto a
	}
	l = bt
	goto x
af:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 20
	cV = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(z)))
	cX = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(z)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	k = cW
	bc = c0
	bd = cX
	be = cY
	bf = cZ
	goto ag
ax:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aG
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 20
	bt = 0
	goto h
ah:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bg = c7
	goto ai
aj:
	c9 = m.G0
	bh = 16
	bi = c9 - bh
	m.G0 = bi
	bj = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	da = *(*int32)(unsafe.Add(a, _consts[72]))
	bk = da + k&524287*20
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bk+bh))))
	bl = bj
	aF = base.B2i32(uint32(bj) <= uint32(db))
	A = bk
	L = bi
	goto ak
al:
	if aF != 0 {
		bp = A
		goto as
	}
	dd = *(*int32)(unsafe.Add(a, _consts[74]))
	aG = L + 15
	aH = dd
	goto am
an:
	bn = 1
	m.StepsLeft = b - 1
	df = Fn7401(m, A, aH, 2, aG, bn)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == bn {
		goto ax
	}
	N = df
	goto ao
ap:
	bo = dh
	goto aq
au:
	br = k
	goto av
aw:
	m.G0 = L + 16
	bt = bs
	goto h
y:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bu
	dy = *(*int32)(unsafe.Add(a, _consts[67]))
	O = dy
	P = bu
	goto z
A:
	if O != 0 {
		bP = O
		X = P
		goto G
	}
	Q = e + 8
	goto B
C:
	C = 0
	dB = m.G1
	if dB == 2 {
		goto ay
	}
	S = Q
	bv = C
	bw = C
	bx = C
az:
	dK = m.G1
	if dK == 2 {
		goto aA
	}
	by = C
aB:
	dR = m.G1
	if dR == 0 {
		goto aC
	}
	bE = C
	U = bv
	bF = bw
	V = bx
aD:
	dV = m.G1
	if dV == 0 {
		goto aE
	}
	aK = bF
aF:
	dY = m.G1
	bM = 0
	if base.B2i32(dY == bM)|base.B2i32(by == bM) != 0 {
		goto aG
	}
i:
	d0 = m.G1
	if d0 == 0 {
		goto aH
	}
j:
	bN = 1
	ea = m.G1
	if ea == bN {
		q = c
		r = Q
		s = P
		t = l
		x = i
		u = bN
		goto a
	}
	goto D
ay:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 16
	dF = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(R)))
	dH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	dI = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	S = dG
	bv = dJ
	bw = dH
	bx = dI
	goto az
aI:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(W))) = S
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = U
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	goto j
aA:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	by = dQ
	goto aB
aC:
	dS = m.G0
	aI = dS - 16
	m.G0 = aI
	bz = *(*int32)(unsafe.Add(a, _consts[66]))
	bA = *(*int32)(unsafe.Add(a, _consts[67]))
	if bA != 0 {
		T = bA
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = bB
	bC = 0
	bD = *(*int32)(unsafe.Add(a, uint32(bB+28)))
	if bD == bC {
		T = bC
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bD+12)))
	T = dT
k:
	dU = *(*int32)(unsafe.Add(a, uint32(bz+44)))
	bE = base.B2i32(T != dU)
	U = aI
	bF = T
	V = bz
	goto aD
aE:
	if bE == 0 {
		goto aJ
	}
	bI = *(*int32)(unsafe.Add(a, _consts[67]))
	if bI != 0 {
		aJ = bI
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bJ
	bK = 0
	bL = *(*int32)(unsafe.Add(a, uint32(bJ+28)))
	if bL == bK {
		aJ = bK
		goto l
	}
	dX = *(*int32)(unsafe.Add(a, uint32(bL+12)))
	aJ = dX
l:
	aK = aJ
	goto aF
aJ:
	bG = V + 48
	dW = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = dW + 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	goto i
aG:
	m.StepsLeft = b - 1
	Fn9086(m, aK, V, S)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto aI
	}
	goto i
aH:
	m.G0 = U + 16
	goto j
E:
	ec = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bO = ec
	goto F
H:
	ee = 18691280
	gD = *(*int64)(unsafe.Add(a, _consts[75]))
	ct = gD + 1
	*(*int64)(unsafe.Add(a, _consts[75])) = ct
	cu = ct << 2
	Y = base.B2i32(1073741823 < uint64(cu))
	w = cu
	goto I
K:
	m.StepsLeft = b - 1
	eh = Fn3288(m, w)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		q = c
		r = Y
		s = X
		t = l
		x = w
		u = 2
		goto a
	}
	bR = eh
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = X
	bS = *(*int32)(unsafe.Add(a, _consts[67]))
	if bS == 0 {
		goto aK
	}
	bV = bS
aL:
	aM = bV
	goto N
aK:
	bT = e + 12
	Z = *(*int32)(unsafe.Add(a, _consts[66]))
	ek = *(*int32)(unsafe.Add(a, uint32(Z+184)))
	el = *(*int32)(unsafe.Add(a, uint32(Z+44)))
	if ek == el {
	}
	aL = Z + 48
	em = *(*int32)(unsafe.Add(a, uint32(aL)))
	bU = em - 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = bU
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	en = *(*int32)(unsafe.Add(a, uint32(aL)))
	if en == 0 {
		goto aM
	}
aN:
	bV = bT
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(Z+44))) = 0
	goto aN
O:
	ep = m.G1
	if ep == 2 {
		goto aO
	}
	h = c
	ab = D
	ac = l
	ad = d
aP:
	ey = m.G1
	if ey == 2 {
		goto aQ
	}
	ae = d
aR:
	eF = m.G1
	if eF == 0 {
		goto aS
	}
	bW = d
aT:
	eH = m.G1
	if eH == 0 {
		goto aU
	}
aV:
	eI = m.G1
	bX = 0
	if base.B2i32(eI == bX)|base.B2i32(ae == bX) != 0 {
		goto aW
	}
	aN = h
aX:
	eL = m.G1
	if eL == 0 {
		aR = aN
		goto c
	}
	aO = aN
aY:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(ae == 1) != 0 {
		goto aZ
	}
a0:
	eO = m.G1
	if eO == 0 {
		goto a1
	}
	af = aO
a2:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(ae == 2) != 0 {
		goto a3
	}
	bZ = af
a4:
	eS = m.G1
	if eS == 0 {
		aR = bZ
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e2 = m.G1
	if e2 == 1 {
		q = c
		r = D
		s = aM
		t = l
		x = w
		u = 3
		goto a
	}
	b0 = aR
	goto P
aO:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 16
	et = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(aa)))
	ev = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	h = eu
	ab = ex
	ac = ev
	ad = ew
	goto aP
d:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = aQ
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ab
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 16
	aR = 0
	goto c
aQ:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	ae = eE
	goto aR
aS:
	eG = *(*int32)(unsafe.Add(a, uint32(h)))
	bW = eG&31 - 1
	goto aT
aU:
	switch bW {
	case 0:
	case 1, 2:
		aO = h
		goto aY
	default:
		af = h
		goto a2
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	eJ = Fn8499(m, h, ac, ad, ab)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		aP = h
		aQ = 0
		goto d
	}
	aN = eJ
	goto aX
aZ:
	m.StepsLeft = b - 1
	Fn4013(m, 16882726, 0)
	a = m.M
	b = m.StepsLeft
	bY = 1
	eN = m.G1
	if eN == bY {
		aP = aO
		aQ = bY
		goto d
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.StepsLeft = b - 1
	eQ = Fn8503(m, af, ac, ad, ab)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		aP = af
		aQ = 2
		goto d
	}
	bZ = eQ
	goto a4
R:
	aj = 335544321
	ak = f & 67108864
	goto S
T:
	b1 = e5
	goto U
V:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(g == 4) != 0 {
		goto a5
	}
	cf = aj
a6:
	aU = cf
	goto W
a5:
	al = 0
	e7 = m.G1
	if e7 == 2 {
		goto a7
	}
	am = f
	b3 = al
a8:
	fe = m.G1
	if fe == 2 {
		goto a9
	}
	b4 = al
ba:
	fl = m.G1
	if fl == 0 {
		goto bb
	}
	b5 = al
	b6 = al
bc:
	fn = m.G1
	if fn == 0 {
		goto bd
	}
	aT = b3
be:
	fq = m.G1
	ca = 0
	if base.B2i32(fq == ca)|base.B2i32(b4 == ca) != 0 {
		goto bf
	}
bg:
	fs = m.G1
	if fs == 0 {
		goto bh
	}
	cc = aT
bi:
	ft = m.G1
	if ft == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fD = m.G1
	if fD == 1 {
		q = n
		r = f
		s = aj
		t = ak
		x = G
		u = 4
		goto a
	}
	cf = ce
	goto a6
a7:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 8
	fb = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(b2)))
	fd = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	am = fc
	b3 = fd
	goto a8
bk:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = cb
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = am
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = aT
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 8
	ce = 0
	goto m
a9:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	b4 = fk
	goto ba
bb:
	fm = *(*int32)(unsafe.Add(a, _consts[72]))
	b5 = am
	b6 = fm
	goto bc
bd:
	b7 = b5
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = b7 & 524287
	b9 = b6 + b8*20
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(b9+18))))
	if fo == 2 {
		cc = b8
		goto bi
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b9+12)))
	fp = base.B2i32(aS != 524287)
	if aS != 524287 {
		b7 = aS
		goto bl
	}
	aT = fp
	goto be
bf:
	cb = 0
	m.StepsLeft = b - 1
	Fn4013(m, 16885079, cb)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto bk
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	ce = cc | am&1878523904 | 268435456
	goto m
X:
	aV = 0
	fF = m.G1
	if fF == 2 {
		goto bm
	}
	ao = n
	o = aU
	aW = aV
	cg = aV
bn:
	fO = m.G1
	if fO == 2 {
		goto bo
	}
	ap = aV
bp:
	fV = m.G1
	if fV == 0 {
		goto bq
	}
	p = cg
br:
	fX = m.G1
	ci = 0
	if base.B2i32(fX == ci)|base.B2i32(ap == ci) != 0 {
		goto bs
	}
	E = ao
bt:
	f0 = m.G1
	if f0 != 0 {
		goto bu
	}
	aX = base.B2i32(o&67108864 == 0)
bv:
	f1 = m.G1
	if f1 == 0 {
		goto bw
	}
	F = E
	aq = o
	aY = aX
bx:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(ap == 1) != 0 {
		goto by
	}
	ar = aq
bz:
	f6 = m.G1
	if f6 != 0 {
		goto bA
	}
	aZ = p + 12
bB:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(ap == 2) != 0 {
		goto bC
	}
	cm = F
bD:
	ga = m.G1
	if ga == 0 {
		goto bE
	}
	cn = cm
	a0 = ar
bF:
	gc = m.G1
	if gc != 0 {
		goto bG
	}
	gd = *(*int32)(unsafe.Add(a, _consts[72]))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(gd+a0&524287*20+16))))
	gf = *(*int32)(unsafe.Add(a, uint32((ge-1)&255<<2+cn+12)))
	co = gf
bH:
	cp = co
bI:
	gg = m.G1
	if gg == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gr = m.G1
	if gr == 1 {
		q = n
		r = f
		s = aU
		t = ak
		x = G
		u = 5
		goto a
	}
	cr = cq
	goto Y
bm:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 16
	fJ = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(an)))
	fL = *(*int32)(unsafe.Add(a, uint32(an)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(an)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = fK
	o = fN
	aW = fL
	cg = fM
	goto bn
e:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = a4
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(as))) = a1
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = p
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 16
	cq = 0
	goto n
bo:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	ap = fU
	goto bp
bq:
	fW = m.G0
	ch = fW - 16
	m.G0 = ch
	p = ch
	goto br
bs:
	m.StepsLeft = b - 1
	fY = Fn8478(m, ao)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		a1 = ao
		a2 = o
		a3 = aW
		a4 = 0
		goto e
	}
	E = fY
	goto bt
bu:
	aX = aW
	goto bv
bw:
	if aX != 0 {
		cn = E
		a0 = o
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 10
	cj = *(*int32)(unsafe.Add(a, _consts[72]))
	f2 = *(*int32)(unsafe.Add(a, uint32(cj+o&524287*20+4)))
	if E != 0 {
		goto bK
	}
	ck = 0
bL:
	F = ck
	aq = f2
	aY = cj
	goto bx
bK:
	ck = E + 12
	goto bL
by:
	m.StepsLeft = b - 1
	f4 = Fn7936(m, aq)
	a = m.M
	b = m.StepsLeft
	cl = 1
	f5 = m.G1
	if f5 == cl {
		a1 = F
		a2 = aq
		a3 = aY
		a4 = cl
		goto e
	}
	ar = f4
	goto bz
bA:
	aZ = aY
	goto bB
bC:
	m.StepsLeft = b - 1
	f8 = Fn7464(m, F, ar, aZ)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == 1 {
		a1 = F
		a2 = ar
		a3 = aZ
		a4 = 2
		goto e
	}
	cm = f8
	goto bD
bE:
	gb = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cp = gb
	goto bI
bG:
	co = a0
	goto bH
bJ:
	m.G0 = p + 16
	cq = cp
	goto n
Z:
	m.G0 = e + 16
	m.StepsLeft = b
	return cs
}
func Fn4724(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bu, bv, bw, bx, by, A, bz, bA, bB, bC, bD, c, aJ, aK, aL int32
	var n, bE, bF, bG, bH, bI, bJ, bK, i, bL, bM, aM, aN, B, aO, C int32
	var L, o, bN, bO, p, bP, aP, aQ, bQ, bR, bS, bT, bU, ae, bV, bW int32
	var bX, af, N, aR, bY, O, bZ, b0, b1, b2, b3, b4, b5, b6, aS, aT int32
	var b7, b8, P, b9, aU, ca, aV, ag, cb, cc, cd, ce, cf, cg, ah, ch int32
	var ci, cj, aW, ck, d, cl, cm, aX, cn, Q, q, co, aY, aZ, R, cp int32
	var cq, a0, cr, S, cs, ai, a1, j, T, ct, a2, cu, cv, cw, a3, cx int32
	var D, E, cy, aj, cz, cA, U, cB, F, r, s, cC, cD, V, cE, cF int32
	var cG, cH, cI, cJ, W, cK, cL, cM, cN, ak, X, al, am, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, a4, a5, a6, cW, cX, a7, cY, cZ, c0, c1, c2 int32
	var c3, c4, Y, c5, c6, c7, a8, c8, a9, an, G, Z, aa, c9, ba, da int32
	var ao, bb, bc, e, db, t, dc, dd, ab, de, H, df, dg, dh, di, dj int32
	var f, dk, dl, dm, dn, do, dp, dq, dr, ds, I, ap, aq, ar, as, at int32
	var bd, au, av, dt, du, dv, dw, dx, dy, dz, aw, dA, dB, ax, h, dC int32
	var be, dD, dE, ay, dF, bf, bg, k, bh, az, aA, aB, dG, dH, aC, aD int32
	var aE, ac, aF, aG, dI, dJ, bi, dK, bj, dL, bk, bl, bm, bn, dM, dN int32
	var dO, dP, dQ, dR, g, dS, dT, dU, bo, dV, aH, dW, dX, bp, aI, bq int32
	var br, bs, ad, u, dY, dZ, d0, J, d1, d2, bt, d3, v, w, x, y int32
	var z, d4, d5, d6, d7, d8, d9, K, ea, eb, ec int32
	l = 0
	bu = m.G1
	if bu == 2 {
		goto n
	}
	c = l0
	aJ = l
	aK = l
	aL = l
	n = l
o:
	bE = m.G1
	if bE == 2 {
		goto p
	}
	i = l
q:
	bL = m.G1
	if bL == 0 {
		goto r
	}
	C = aJ
	L = aK
	o = aL
s:
	bN = m.G1
	if bN == 0 {
		goto t
	}
	p = L
u:
	bP = m.G1
	aP = 0
	if base.B2i32(bP == aP)|base.B2i32(i == aP) != 0 {
		goto v
	}
	d = C
w:
	cl = m.G1
	if cl == 0 {
		goto x
	}
	Q = p
	q = n
y:
	co = m.G1
	if co == 0 {
		goto z
	}
	R = Q
A:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(i == 1) != 0 {
		goto B
	}
	S = d
C:
	cs = m.G1
	if cs == 0 {
		goto D
	}
	j = S
	T = R
e:
	ct = m.G1
	if ct == 0 {
		goto E
	}
	D = T
	E = q
F:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 2) != 0 {
		goto G
	}
	U = j
H:
	cB = m.G1
	if base.B2i32(cB == 0)&base.B2i32(U != 10) != 0 {
		an = c
		G = U
		Z = D
		aa = E
		goto f
	}
	F = U
	r = D
	s = E
b:
	cC = m.G1
	if cC == 0 {
		goto I
	}
	V = F
J:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
	a9 = V
L:
	an = c
	G = a9
	Z = r
	aa = s
f:
	c9 = m.G1
	ba = 1
	da = m.G1
	if da != 0 {
		goto M
	}
	ao = G & ba
N:
	if ao != 0 {
		goto O
	}
	bb = ba
P:
	if bb != 0 {
		goto Q
	}
	bt = G
R:
	d3 = m.G1
	if d3 == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 20
	by = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	bA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = bz
	aJ = bD
	aK = bA
	aL = bB
	n = bC
	goto o
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = z
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(K))) = v
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = y
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 20
	m.StepsLeft = b
	return 0
p:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	i = bK
	goto q
r:
	bM = m.G0
	aM = bM - 16
	m.G0 = aM
	if c == 0 {
		goto g
	}
	if c&3 != 0 {
		goto g
	}
	B = c + 4
c:
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	C = aO
	L = base.B2i32(aO == 0)
	o = aM
	goto s
g:
	switch c {
	case 0:
		B = 18725124
		goto c
	default:
	case 2:
		goto T
	case 6:
		goto U
	}
	if c&1 != 0 {
		goto V
	}
	aN = 18726620
W:
	B = aN
	goto c
U:
	B = 18725120
	goto c
T:
	B = 18725116
	goto c
V:
	aN = 18725052
	goto W
t:
	if L != 0 {
		F = C
		r = L
		s = n
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, _consts[76]))
	p = bO
	goto u
v:
	aQ = 0
	bQ = m.G1
	if bQ == 2 {
		goto X
	}
	af = C
	N = p
	aR = aQ
Y:
	bY = m.G1
	if bY != 0 {
		goto Z
	}
	O = 0
aa:
	bZ = m.G1
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	aS = aQ
ac:
	if base.B2i32(bZ == 0)|base.B2i32(aS == 0) != 0 {
		goto ad
	}
	P = N
ae:
	b9 = m.G1
	if b9 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ck = m.G1
	if ck == 1 {
		v = c
		w = C
		x = p
		y = n
		z = 0
		goto a
	}
	d = aW
	goto w
ag:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aT
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = O
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 12
	aW = 0
	goto h
X:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 12
	bU = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(ae)))
	bW = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = bV
	N = bW
	aR = bX
	goto Y
Z:
	O = aR
	goto aa
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aS = b6
	goto ac
ad:
	aT = 0
	m.StepsLeft = b - 1
	b7 = Fn8618(m, af, N, aT)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto ag
	}
	P = b7
	goto ae
af:
	if P == 0 {
		ag = O
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(P+8)))
	if aU == 0 {
		ag = O
		goto i
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if ca&15 != 7 {
		goto ah
	}
	aV = 0
ai:
	ag = aV
i:
	aW = ag
	goto h
ah:
	aV = P
	goto ai
x:
	if d == 0 {
		F = d
		r = p
		s = n
		goto b
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if cm&16 == 0 {
		F = d
		r = p
		s = n
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	Q = aX
	q = base.B2i32(cn&15 != 1)
	goto y
z:
	if q != 0 {
		j = d
		T = Q
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	aZ = base.B2i32(aY != 2613)
	if aY != 2613 {
		j = d
		T = aZ
		goto e
	}
	R = aZ
	goto A
B:
	m.StepsLeft = b - 1
	cq = Fn4725(m, c, 2614)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cr = m.G1
	if cr == a0 {
		v = c
		w = d
		x = R
		y = q
		z = a0
		goto a
	}
	S = cq
	goto C
D:
	ai = 1
	a1 = (int32(uint32(S)>>(uint(ai)%32))&1073741824 | S&1073741823) << (uint(ai) % 32)
	an = a1
	G = a1 | ai
	Z = R
	aa = q
	goto f
E:
	a2 = 4
	cu = *(*int32)(unsafe.Add(a, uint32(j+a2)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+a2)))
	cw = *(*int32)(unsafe.Add(a, _consts[77]))
	if cv != cw {
		F = j
		r = T
		s = q
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a3
	cx = *(*int32)(unsafe.Add(a, _consts[76]))
	D = a3
	E = cx
	goto F
G:
	aj = 0
	m.StepsLeft = b - 1
	cz = Fn8643(m, D, c, E, aj, aj, j, aj)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		v = c
		w = j
		x = D
		y = E
		z = 2
		goto a
	}
	U = cz
	goto H
I:
	cD = *(*int32)(unsafe.Add(a, _consts[76]))
	V = cD
	goto J
K:
	cF = m.G1
	if cF == 2 {
		goto aj
	}
	ak = V
	X = 2615
	al = c
	am = l
ak:
	cO = m.G1
	cP = m.G1
	if cP == 2 {
		goto al
	}
	a4 = 0
am:
	if base.B2i32(cO == 0)|base.B2i32(a4 == 0) != 0 {
		goto an
	}
	a7 = X
ao:
	cY = m.G1
	if cY == 0 {
		a8 = a7
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c8 = m.G1
	if c8 == 1 {
		v = c
		w = V
		x = r
		y = s
		z = 3
		goto a
	}
	a9 = a8
	goto L
aj:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 16
	cJ = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(W)))
	cL = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cM = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ak = cN
	X = cK
	al = cL
	am = cM
	goto ak
ap:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = a5
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = ak
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	a8 = 0
	goto j
al:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	a4 = cV
	goto am
an:
	a5 = 0
	a6 = 1
	m.StepsLeft = b - 1
	cW = Fn8127(m, X, al, a5, am, a6, ak)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == a6 {
		goto ap
	}
	a7 = cW
	goto ao
M:
	ao = an
	goto N
O:
	bb = c9
	goto P
Q:
	bc = ao
	e = G
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = m.G1
	if db != 0 {
		goto ar
	}
	t = base.B2i32(e == 0)
as:
	dc = m.G1
	if dc == 0 {
		goto at
	}
	ab = t
au:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(i == 4) != 0 {
		goto av
	}
	aH = e
aw:
	dW = m.G1
	if dW == 0 {
		goto ax
	}
	br = ab
	bs = aH
ay:
	ad = br
	u = bs
d:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(i == 5) != 0 {
		goto az
	}
	J = u
aA:
	d1 = m.G1
	if d1 == 0 {
		goto aB
	}
aC:
	bt = J
	goto R
ar:
	t = bc
	goto as
at:
	if t != 0 {
		ad = t
		u = e
		goto d
	}
	if e&2 != 0 {
		ad = t
		u = e
		goto d
	}
	dd = *(*int32)(unsafe.Add(a, uint32(e)))
	if dd&31 != 10 {
		ad = t
		u = e
		goto d
	}
	ab = o + 8
	goto au
av:
	H = 0
	df = m.G1
	if df == 2 {
		goto aD
	}
	I = e
	ap = ab
	aq = 1
	ar = 4
	as = H
	at = 64
	bd = H
	au = H
	av = H
aE:
	dt = m.G1
	if dt == 2 {
		goto aF
	}
	aw = H
aG:
	dA = m.G1
	if dA == 0 {
		goto aH
	}
	h = bd
aI:
	dC = m.G1
	be = 0
	if base.B2i32(dC == be)|base.B2i32(aw == be) != 0 {
		goto aJ
	}
	ay = I
aK:
	dF = m.G1
	if dF == 0 {
		goto aL
	}
	ac = ay
	aF = au
	aG = av
aM:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(aw == 1) != 0 {
		goto aN
	}
	bj = ac
aO:
	dL = m.G1
	if dL == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dV = m.G1
	if dV == 1 {
		v = ab
		w = e
		x = Z
		y = aa
		z = 4
		goto a
	}
	aH = bo
	goto aw
aD:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 36
	dj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(f)))
	dl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	do = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(f)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dr = *(*int32)(unsafe.Add(a, uint32(f)+32))
	ds = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = dk
	ap = ds
	aq = dl
	ar = dm
	as = dn
	at = do
	bd = dp
	au = dq
	av = dr
	goto aE
l:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = bn
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = bl
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bm
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 36
	bo = 0
	goto k
aF:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	aw = dz
	goto aG
aH:
	dB = m.G0
	ax = dB - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = I
	h = ax
	goto aI
aJ:
	m.StepsLeft = b - 1
	dD = Fn6098(m, I)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		bk = I
		bl = au
		bm = av
		bn = 0
		goto l
	}
	ay = dD
	goto aK
aL:
	bf = h + 12
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(bf))) = ay
	bg = 1
	k = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if k&bg != 0 {
		goto aQ
	}
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if aA&8192 != 0 {
		goto aR
	}
	aB = -1
aS:
	if aA&16384 == 0 {
		goto aT
	}
	aC = int32(uint32(aA)>>15) & 511
	aD = aB
	aE = k + 12
m:
	ac = aE
	aF = aC
	aG = aD
	goto aM
aQ:
	bh = 1
	az = k >> 31
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k>>(uint(bh)%32) ^ az - az
	aC = bg
	aD = az | bh
	aE = h + 8
	goto m
aR:
	aB = 1
	goto aS
aT:
	dG = *(*int32)(unsafe.Add(a, uint32(k+12)))
	dH = *(*int32)(unsafe.Add(a, uint32(k+16)))
	aC = dG
	aD = aB
	aE = dH
	goto m
aN:
	m.StepsLeft = b - 1
	dJ = Fn3272(m, aG, ac, aF, ap, aq, ar, as, at)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dK = m.G1
	if dK == bi {
		bk = ac
		bl = aF
		bm = aG
		bn = bi
		goto l
	}
	bj = dJ
	goto aO
aP:
	m.G0 = h + 16
	bo = bj
	goto k
ax:
	dX = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bp = 1
	aI = dX << (uint(bp) % 32)
	if aH < 0 {
		goto aU
	}
	bq = aI&2147483646 | bp
aV:
	br = aI
	bs = bq
	goto ay
aU:
	bq = aI | -2147483647
	goto aV
az:
	m.StepsLeft = b - 1
	dZ = Fn6098(m, u)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		v = ad
		w = u
		x = Z
		y = aa
		z = 5
		goto a
	}
	J = dZ
	goto aA
aB:
	d2 = base.B2i32(J&1 == 0)
	if J&1 == 0 {
		bc = d2
		e = J
		goto aq
	}
	goto aC
S:
	m.G0 = o + 16
	m.StepsLeft = b
	return bt >> 1
}
func Fn4735(m *base.Module, l0 int32) int32 {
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
	c4 = Fn4737(m, o, c, d, ag)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[8]))
	aD = c7
	a9 = bZ
	goto D
E:
	m.StepsLeft = b - 1
	Fn3993(m, aD, 16841877, 0)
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
	bk = 2619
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
	dy = Fn7479(m, aO, bk, cf, bl, cg)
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
	dO = *(*int32)(unsafe.Add(a, _consts[8]))
	aQ = dO
	goto W
X:
	m.StepsLeft = b - 1
	Fn3993(m, aQ, 16841877, 0)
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
	dT = *(*int32)(unsafe.Add(a, _consts[8]))
	by = dT
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3993(m, by, 16841837, ac)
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
func Fn4964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, bN, bO, bP, bQ, bR, g, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, aw, j, w, c, ax, ay, ab, aS, aT, d, e, b3, b4, b5 int32
	var b6, b7, b8, b9, h, ca, aU, ac, ad, K, z, cb, aV, az, cc, cd int32
	var ce, cf, cg, aW, ch, ci, ae, aX, cj, ck, cl, cm, cn, co, cp, aY int32
	var cq, aZ, B, a0, cr, cs, ct, a1, cu, cv, aA, cw, a2, cx, cy, cz int32
	var cA, cB, cC, cD, a3, cE, cF, cG, a4, cH, aB, cI, cJ, a5, cK, af int32
	var cL, E, cM, cN, cO, cP, cQ, L, cR, cS, cT, cU, cV, x, aC, aD int32
	var N, a6, cW, cX, cY, cZ, c0, c1, c2, aE, c3, F, c4, c5, a7, a8 int32
	var a9, ag, ah, c6, aF, ba, c7, bb, c8, c9, da, bc, db, bd, be, bf int32
	var ai, aj, dc, bg, dd, de, bh, bi, bj, df, dg, dh, di, dj, dk, O int32
	var dl, dm, dn, bk, do, ak, dp, dq, k, dr, ds, dt, al, du, dv, dw int32
	var am, dx, dy, dz, dA, C, dB, an, dC, y, dD, bl, bm, dE, bn, bo int32
	var ao, aG, ap, A, dF, P, bp, aH, aI, aJ, dG, dH, dI, bq, G, dJ int32
	var br, dK, bs, dL, bt, l, f, D, dM, dN, bu, bv, aK, Q, R, dO int32
	var aq, aL, aM, dP, dQ, dR, aN, dS, bw, dT, bx, S, dU, dV, by, bz int32
	var bA, n, aO, aP, aQ, aR, dW, dX, T, dY, bB, H, U, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, dZ, I, V, W, X, Y, Z, d0 int32
	var d1, d2, ar, aa, as, at, au, av, d3, d4, d5, o, p, q, r, s int32
	var t, u, v, d6, d7, d8, d9, ea, eb, i, ec, ed, ee int32
	var ef, eg int64
	J = 0
	bN = m.G1
	if bN == 2 {
		goto k
	}
	aw = l0
	j = l1
	w = l2
	c = l3
	ax = l4
	ay = l5
	ab = l6
	aS = J
	aT = J
	d = J
	e = J
l:
	b3 = m.G1
	if b3 == 2 {
		goto m
	}
	h = J
n:
	ca = m.G1
	if ca == 0 {
		goto o
	}
	ad = aw
	K = aS
	z = aT
p:
	cb = m.G1
	aV = 0
	if base.B2i32(cb == aV)|base.B2i32(h == aV) != 0 {
		goto q
	}
	aB = ad
r:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(h == 1) != 0 {
		goto s
	}
	af = aB
t:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
	ak = af
v:
	dp = m.G1
	if dp == 0 {
		goto w
	}
	k = K
x:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 3) != 0 {
		goto y
	}
	al = ak
z:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 4) != 0 {
		goto A
	}
	am = al
B:
	dx = m.G1
	if dx == 0 {
		goto C
	}
D:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(h == 5) != 0 {
		goto E
	}
	C = w
F:
	dB = m.G1
	if dB != 0 {
		goto G
	}
	an = base.B2i32(C == 0)
H:
	dC = m.G1
	if dC == 0 {
		goto I
	}
	ao = an
	aG = j
	ap = k
	A = d
J:
	dF = m.G1
	if dF == 0 {
		goto K
	}
	aI = aG
	aJ = e
L:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(h == 6) != 0 {
		goto M
	}
N:
	dI = m.G1
	if dI == 0 {
		goto O
	}
	bq = aI
	G = aJ
P:
	dJ = m.G1
	if dJ == 0 {
		goto Q
	}
	l = ao
	f = bq
	D = ap
R:
	dM = m.G1
	if dM == 0 {
		goto S
	}
	aK = D
	Q = A
	R = G
T:
	dO = m.G1
	if dO == 0 {
		goto U
	}
	aM = aK
V:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(h == 7) != 0 {
		goto W
	}
X:
	dR = m.G1
	if dR == 0 {
		goto Y
	}
	aN = aM
Z:
	dS = m.G1
	if dS == 0 {
		goto aa
	}
	bz = l
	bA = f
ab:
	n = bz
	aO = bA
	aP = aN
	aQ = Q
	aR = R
f:
	dW = m.G1
	if dW == 0 {
		goto ac
	}
	bE = n
	bF = aO
	bG = c
ad:
	bH = bE
	bI = bF
	bJ = bG
	bK = aP
	bL = aQ
	bM = aR
ae:
	dZ = m.G1
	if dZ == 0 {
		goto af
	}
	I = bH
	V = bI
	W = bJ
	X = bK
	Y = bL
	Z = bM
c:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(h == 8) != 0 {
		goto ag
	}
ah:
	d2 = m.G1
	if d2 == 0 {
		goto ai
	}
	ar = I
	aa = V
	as = W
	at = X
	au = Y
	av = Z
d:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(h == 9) != 0 {
		goto aj
	}
ak:
	d5 = m.G1
	if d5 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 44
	bR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+40))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = bS
	j = b2
	w = bT
	c = bU
	ax = bV
	ay = bW
	ab = bX
	aS = bY
	aT = bZ
	d = b0
	e = b1
	goto l
a:
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = v
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 4
	eb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = u
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee + 44
	m.StepsLeft = b
	return 0
m:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	h = b9
	goto n
o:
	aU = m.G0
	ac = aU - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aw
	ad = ac + 12
	K = aU
	z = ac
	goto p
q:
	az = 0
	cc = m.G1
	if cc == 2 {
		goto am
	}
	ae = ad
	aX = az
an:
	cj = m.G1
	if cj == 2 {
		goto ao
	}
	aY = az
ap:
	cq = m.G1
	if cq == 0 {
		goto aq
	}
	B = aX
	a0 = az
ar:
	cr = m.G1
	if cr == 0 {
		goto as
	}
at:
	ct = m.G1
	a1 = 0
	if base.B2i32(ct == a1)|base.B2i32(aY == a1) != 0 {
		goto au
	}
	aA = B
av:
	cw = m.G1
	if cw == 0 {
		goto aw
	}
ax:
	a2 = aA
ay:
	cx = m.G1
	if cx == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cH = m.G1
	if cH == 1 {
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
	aB = a4
	goto r
am:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 8
	cg = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(aW)))
	ci = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ae = ch
	aX = ci
	goto an
aA:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = ae
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = B
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 8
	a4 = 0
	goto g
ao:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	aY = cp
	goto ap
aq:
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	B = aZ
	a0 = base.B2i32(aZ == 0)
	goto ar
as:
	if a0 != 0 {
		goto h
	}
	if B&3 != 0 {
		goto h
	}
	cs = *(*int32)(unsafe.Add(a, uint32(B)))
	if cs&31 == 5 {
		a2 = B
		goto ay
	}
h:
	goto at
au:
	m.StepsLeft = b - 1
	cu = Fn6094(m, B, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		goto aA
	}
	aA = cu
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aA
	goto ax
az:
	a4 = a2
	goto g
s:
	m.StepsLeft = b - 1
	cJ = Fn7234(m)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cK = m.G1
	if cK == a5 {
		o = aB
		p = j
		q = w
		r = c
		s = K
		t = d
		u = e
		v = a5
		goto a
	}
	af = cJ
	goto t
u:
	E = 0
	cM = m.G1
	if cM == 2 {
		goto aB
	}
	x = af
	aC = E
	aD = E
	N = E
	a6 = E
aC:
	cW = m.G1
	if cW == 2 {
		goto aD
	}
	aE = E
aE:
	c3 = m.G1
	if c3 != 0 {
		goto aF
	}
	F = base.B2i32(x == 0)
aG:
	c4 = m.G1
	if c4 == 0 {
		goto aH
	}
	a9 = E
	ag = N
	ah = F
aI:
	c6 = m.G1
	if c6 == 0 {
		goto aJ
	}
aK:
	c7 = m.G1
	bb = 0
	if base.B2i32(c7 == bb)|base.B2i32(aE == bb) != 0 {
		goto aL
	}
aM:
	c9 = m.G1
	if c9 == 0 {
		goto aN
	}
aO:
	da = m.G1
	if da == 0 {
		goto aP
	}
	ai = ag
	aj = ah
e:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(aE == 1) != 0 {
		goto aQ
	}
aR:
	de = m.G1
	if de == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	do = m.G1
	if do == 1 {
		o = af
		p = j
		q = w
		r = c
		s = K
		t = d
		u = e
		v = 2
		goto a
	}
	ak = bk
	goto v
aB:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 20
	cQ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(L)))
	cS = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(L)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(L)+16))
	x = cR
	aC = cS
	aD = cT
	N = cV
	a6 = cU
	goto aC
j:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = bj
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(O))) = x
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = bh
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	bk = 0
	goto i
aD:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aE = c2
	goto aE
aF:
	F = a6
	goto aG
aH:
	if F != 0 {
		ai = N
		aj = F
		goto e
	}
	if x&3 != 0 {
		ai = N
		aj = F
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if c5&31 != 12 {
		ai = N
		aj = F
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x+16)))
	a8 = a7 & -2
	a9 = a8
	ag = a7
	ah = a8
	goto aI
aJ:
	aF = a9
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF == 18080924 {
		goto aO
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aF+52)))
	if ba != 0 {
		aF = ba
		goto aT
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4019(m, ah, 18080924)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		bh = ag
		bi = ah
		bj = 0
		goto j
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bc = x + 20
	if ag&1 != 0 {
		goto aU
	}
	db = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = db
aV:
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be+236))) = aC
	if aD != 0 {
		goto aW
	}
	bf = 2
aX:
	*(*int32)(unsafe.Add(a, uint32(be+260))) = bf
	bk = x
	goto i
aU:
	bd = bc
	goto aV
aW:
	bf = 0
	goto aX
aQ:
	m.StepsLeft = b - 1
	Fn4020(m, x, 16828281)
	a = m.M
	b = m.StepsLeft
	bg = 1
	dd = m.G1
	if dd == bg {
		bh = ai
		bi = aj
		bj = bg
		goto j
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	dq = *(*int32)(unsafe.Add(a, uint32(z)+12))
	k = dq
	goto x
y:
	m.StepsLeft = b - 1
	ds = Fn7245(m, ak, j, k, w)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		o = ak
		p = j
		q = w
		r = c
		s = k
		t = d
		u = e
		v = 3
		goto a
	}
	al = ds
	goto z
A:
	m.StepsLeft = b - 1
	dv = Fn4965(m, al)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		o = al
		p = j
		q = w
		r = c
		s = k
		t = d
		u = e
		v = 4
		goto a
	}
	am = dv
	goto B
C:
	*(*int64)(unsafe.Add(a, uint32(z))) = 8589934594
	goto D
E:
	m.StepsLeft = b - 1
	dz = Fn4966(m, am, 2, c, z)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		o = am
		p = j
		q = w
		r = c
		s = k
		t = d
		u = e
		v = 5
		goto a
	}
	C = dz
	goto F
G:
	an = am
	goto H
I:
	if an != 0 {
		bH = an
		bI = j
		bJ = c
		bK = k
		bL = d
		bM = e
		goto ae
	}
	y = *(*int32)(unsafe.Add(a, uint32(z)))
	dD = base.B2i32(y == 0)
	if y == 0 {
		I = y
		V = dD
		W = c
		X = k
		Y = d
		Z = e
		goto c
	}
	bl = y & 3
	if bl != 0 {
		I = y
		V = bl
		W = c
		X = k
		Y = d
		Z = e
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(y)))
	dE = base.B2i32(bm&31 != 12)
	if bm&31 != 12 {
		I = y
		V = dE
		W = c
		X = k
		Y = d
		Z = e
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y+16)))
	bo = bn & -2
	ao = y
	aG = bo
	ap = bn
	A = bo
	goto J
K:
	P = aG
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = base.B2i32(P == 17968780)
	if P == 17968780 {
		bq = P
		G = bp
		goto P
	}
	aH = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if aH != 0 {
		P = aH
		goto aY
	}
	aI = aH
	aJ = bp
	goto L
M:
	m.StepsLeft = b - 1
	Fn4019(m, A, 17968780)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		o = ao
		p = aI
		q = C
		r = c
		s = ap
		t = A
		u = aJ
		v = 6
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	br = ao + 20
	if ap&1 != 0 {
		goto aZ
	}
	dK = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = dK
a0:
	dL = *(*int32)(unsafe.Add(a, uint32(bs+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(z)+4))
	l = dL
	f = bt
	D = base.B2i32(bt == 2)
	goto R
aZ:
	bs = br
	goto a0
S:
	if D != 0 {
		n = l
		aO = f
		aP = D
		aQ = A
		aR = G
		goto f
	}
	if f == 0 {
		ar = l
		aa = f
		as = c
		at = D
		au = A
		av = G
		goto d
	}
	if f&3 != 0 {
		ar = l
		aa = f
		as = c
		at = D
		au = A
		av = G
		goto d
	}
	dN = *(*int32)(unsafe.Add(a, uint32(f)))
	if dN&31 != 12 {
		ar = l
		aa = f
		as = c
		at = D
		au = A
		av = G
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bv = bu & -2
	aK = bv
	Q = bu
	R = bv
	goto T
U:
	aq = aK
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aq == 17968780 {
		aN = aq
		goto Z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aq+52)))
	if aL != 0 {
		aq = aL
		goto a1
	}
	aM = aL
	goto V
W:
	m.StepsLeft = b - 1
	Fn4019(m, R, 17968780)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		o = l
		p = f
		q = C
		r = c
		s = aM
		t = Q
		u = R
		v = 7
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	bw = f + 20
	if Q&1 != 0 {
		goto a2
	}
	dT = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = dT
a3:
	S = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	dU = *(*int32)(unsafe.Add(a, uint32(S)))
	if dU&32512 != 2816 {
		n = l
		aO = S
		aP = aN
		aQ = Q
		aR = R
		goto f
	}
	dV = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if dV == l {
		goto a4
	}
	by = l
a5:
	bz = by
	bA = S
	goto ab
a2:
	bx = bw
	goto a3
a4:
	by = S
	goto a5
ac:
	if ax == 0 {
		H = n
		U = c
		goto b
	}
	if c != ay {
		H = n
		U = c
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(n)))
	if dX&32512 != 2816 {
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
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if dY&127 != 0 {
		goto a6
	}
	bB = T
a7:
	H = bB
	U = T
b:
	bC = H + 12
	ef = *(*int64)(unsafe.Add(a, uint32(bC)))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = ef
	bD = H + 4
	eg = *(*int64)(unsafe.Add(a, uint32(bD)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = eg
	bE = bD
	bF = bC
	bG = U
	goto ad
a6:
	bB = n
	goto a7
af:
	m.G0 = z + 16
	m.StepsLeft = b
	return C
ag:
	m.StepsLeft = b - 1
	Fn4020(m, I, 16885251)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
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
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn4020(m, aa, 16885251)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		o = ar
		p = aa
		q = C
		r = as
		s = at
		t = au
		u = av
		v = 9
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5110(m *base.Module, l0 int32, l1 int32) int32 {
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
	var I, fk, fl, bZ, b0, fm, fn, b1, fo, ap, fp, fq, fr, fs, b2, ft int32
	var fu, b3, b4, fv, fw, fx, fy, fz, fA, y, fB, fC, fD, fE, fF, aq int32
	var ar, as, fG, fH, fI, b5, fJ, b6, b7, b8, aW, b9, ca, fK, aX, aY int32
	var aZ, a0, a1, fL, fM, at, fN, fO, fP, J, z, K, L, N, O, fQ int32
	var fR, fS, cb, a2, a3, a4, a5, a6, fT, fU, au, fV, fW, fX, a7, a8 int32
	var a9, ba, bb, bc, fY, bd, fZ, f0, f1, f2, f3, cc, f4, f5, cd, ce int32
	var f6, f7, f8, f9, ga, gb, gc, cf, gd, ge, be, cg, bf, bg, gf, ch int32
	var gg, gh, gi, gj, gk, gl, gm, gn, ci, gp, gq, gr, gs, gt, gu, bh int32
	var gv, gw, gx, h, i, j, k, l, n, o, gy, gz, gA, gB, gC, gD int32
	var A, gE, gF, gG int32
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
	fF = m.G1
	if fF == 0 {
		goto ad
	}
ae:
	aq = ai
	ar = aj
	as = ak
e:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(g == 9) != 0 {
		goto af
	}
ag:
	fI = m.G1
	if fI == 0 {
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
	fK = m.G1
	if fK == 0 {
		goto ak
	}
	aX = b7
	aY = b8
	aZ = aW
	a0 = b9
	a1 = ca
al:
	fL = m.G1
	if fL == 0 {
		goto am
	}
	at = c
an:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(g == 10) != 0 {
		goto ao
	}
ap:
	fP = m.G1
	if fP == 0 {
		goto aq
	}
	J = at
	z = aX
	K = aY
	L = aZ
	N = a0
	O = a1
b:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(g == 11) != 0 {
		goto ar
	}
as:
	fS = m.G1
	if fS == 0 {
		goto at
	}
	cb = J
	a2 = z
	a3 = K
	a4 = L
	a5 = N
	a6 = O
au:
	fT = m.G1
	if fT == 0 {
		goto av
	}
	au = cb
aw:
	fV = m.G1
	if base.B2i32(fV == 0)|base.B2i32(g == 12) != 0 {
		goto ax
	}
ay:
	fX = m.G1
	if fX == 0 {
		goto az
	}
	a7 = au
	a8 = a2
	a9 = a3
	ba = a4
	bb = a5
	bc = a6
aA:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(g == 13) != 0 {
		goto aB
	}
aC:
	gt = m.G1
	if gt == 0 {
		goto aD
	}
	bh = a7
aE:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(g == 14) != 0 {
		goto aF
	}
aG:
	gx = m.G1
	if gx == 0 {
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
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = o
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 24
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
	cW = Fn6094(m, r, 5, 16860765, 3377)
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
	bv = *(*int32)(unsafe.Add(a, _consts[0]))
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
	s = aE
a6:
	dE = m.G1
	if dE == 0 {
		goto a7
	}
	Z = aD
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
	aD = dr
	aE = ds
	aF = dq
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
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aF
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
	dC = Fn4473(m, bB, 96, 18074892)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		aH = C
		aI = aD
		aJ = aE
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
	Fn6545(m, C, aB, aC, s)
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
	if aF != 0 {
		goto h
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(Z+33))))
	if dK&32 == 0 {
		goto h
	}
	dL = *(*int32)(unsafe.Add(a, _consts[7]))
	aG = dL
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn3993(m, aG, 16896338, 0)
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
	d1 = Fn5073(m, aa, 16832104, bH, 0)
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
	em = *(*int32)(unsafe.Add(a, _consts[22]))
	aN = em
	goto bq
br:
	bM = 0
	m.StepsLeft = b - 1
	eo = Fn7552(m, aN, ac, aM, bM)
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
	Fn7564(m, d)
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
	eI = Fn5239(m, p)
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
	eL = Fn5044(m, p, ag, 2)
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
	eO = Fn5057(m, d)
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
	bT = *(*int32)(unsafe.Add(a, _consts[0]))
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
	fu = m.G1
	if fu == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fE = m.G1
	if fE == 1 {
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
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = b4
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(y))) = al
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aU
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 24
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
	fi = Fn6534(m, al, an)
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
	fn = Fn4021(m, I, 18074828)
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
	b2 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = b2
	ft = *(*int32)(unsafe.Add(a, uint32(b2+28)))
	*(*int32)(unsafe.Add(a, uint32(ft+144))) = I
	goto d
bN:
	fr = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	*(*int32)(unsafe.Add(a, uint32(am))) = fr
	goto bO
bP:
	fs = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	*(*int32)(unsafe.Add(a, _consts[79])) = fs
	goto d
bM:
	m.G0 = ao + 16
	goto k
ad:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5054(m, p)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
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
	fJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = fJ
	goto ai
ak:
	m.G0 = c + 16
	m.StepsLeft = b
	return aW
am:
	fM = *(*int32)(unsafe.Add(a, _consts[78]))
	at = fM
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3993(m, at, 16876812, 0)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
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
	Fn4103(m, z)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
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
	fU = *(*int32)(unsafe.Add(a, _consts[69]))
	au = fU
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3993(m, au, 16848498, 0)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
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
	fZ = m.G1
	if fZ == 2 {
		goto bQ
	}
	cd = bd
	ce = bd
bR:
	f6 = m.G1
	if f6 == 2 {
		goto bS
	}
	cf = bd
bT:
	gd = m.G1
	if gd == 0 {
		goto bU
	}
	bf = cd
	bg = ce
bV:
	gf = m.G1
	ch = 0
	if base.B2i32(gf == ch)|base.B2i32(cf == ch) != 0 {
		goto bW
	}
bX:
	gh = m.G1
	if gh == 0 {
		goto bY
	}
m:
	gs = m.G1
	if gs == 1 {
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
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 8
	f3 = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(f3)))
	f4 = *(*int32)(unsafe.Add(a, uint32(cc)))
	f5 = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	cd = f5
	ce = f4
	goto bR
bZ:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = 0
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = bg
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = bf
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 8
	goto m
bS:
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 - 4
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	cf = gc
	goto bT
bU:
	ge = m.G0
	be = ge - 16
	m.G0 = be
	cg = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = cg
	bf = cg
	bg = be
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn8087(m, bf)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		goto bZ
	}
	goto bX
bY:
	m.G0 = bg + 16
	goto m
aD:
	gu = *(*int32)(unsafe.Add(a, _consts[69]))
	bh = gu
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn3993(m, bh, 17969328, 0)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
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
func Fn5118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, b5, b6, b7, b8, b9, t, ca, cb, cc, cd, ce, cf, cg, ch, u int32
	var e, r, a2, a3, G, P, aw, ci, cj, ck, cl, cm, cn, co, f, cp int32
	var cq, a4, ae, c, cr, cs, ct, a5, ax, a6, cu, cv, Q, af, cw, cx int32
	var a7, ay, cy, cz, cA, cB, cC, a8, cD, cE, H, a9, cF, cG, cH, cI int32
	var cJ, cK, cL, az, cM, ba, ag, bb, cN, ah, cO, bc, cP, cQ, aA, cR int32
	var R, bd, cS, cT, aB, cU, cV, be, cW, bf, cX, bg, bh, bi, cY, cZ int32
	var c0, c1, c2, c3, bj, c4, c5, c6, aC, c7, ai, c8, bk, d, s, c9 int32
	var bl, aj, aD, da, ak, S, db, aE, aF, T, U, dc, bm, dd, de, df int32
	var dg, dh, di, dj, v, dk, dl, dm, dn, do, dp, dq, bn, dr, bo, ds int32
	var dt, du, bp, dv, dw, bq, br, dx, dy, dz, dA, dB, dC, bs, dD, dE int32
	var dF, dG, dH, bt, bu, dI, al, dJ, bv, dK, I, V, W, X, Y, dL int32
	var bw, dM, dN, J, bx, aG, am, Z, dO, aH, an, by, dP, ao, aI, aJ int32
	var dQ, aK, dR, dS, dT, dU, dV, bz, dW, dX, ap, bA, dY, dZ, d0, d1 int32
	var d2, d3, d4, bB, d5, bC, B, bD, d6, d7, d8, bE, d9, ea, aL, eb int32
	var bF, ec, ed, ee, ef, eg, eh, ei, bG, ej, ek, el, bH, em, bI, en int32
	var eo, bJ, C, aM, g, w, D, ep, bK, bL, aN, eq, er, es, aO, et int32
	var aq, aa, ar, as, at, eu, bM, K, ab, x, y, h, ev, E, ew, ex int32
	var ey, bN, bO, aP, z, aQ, ez, aR, L, eA, eB, ac, eC, bP, eD, eE int32
	var eF, aS, eG, bQ, eH, au, eI, eJ, eK, bR, eL, bS, bT, bU, bV, aT int32
	var aU, eM, ad, eN, eO, eP, aV, eQ, eR, eS, eT, eU, N, eV, eW, eX int32
	var eY, eZ, e0, aW, aX, aY, av, bW, bX, e1, e2, e3, e4, e5, e6, e7 int32
	var bY, e8, e9, aZ, bZ, a0, a1, fa, b0, fb, fc, b1, fd, fe, ff, fg int32
	var fh, fi, fj, O, fk, fl, fm, b2, fn, b3, b4, fo, i, j, k, l int32
	var n, o, p, q, fp, fq, fr, fs, ft, fu, A, fv, fw, fx int32
	F = 0
	b5 = m.G1
	if b5 == 2 {
		goto n
	}
	u = l0
	e = l1
	r = l2
	a2 = F
	a3 = F
	G = F
	P = F
	aw = F
o:
	ci = m.G1
	if ci == 2 {
		goto p
	}
	f = F
q:
	cp = m.G1
	if cp == 0 {
		goto r
	}
	ae = a2
	c = a3
s:
	cr = m.G1
	if cr == 0 {
		goto t
	}
	Q = ae
	af = aw
u:
	cw = m.G1
	if cw|Q == 0 {
		goto v
	}
	cx = m.G1
	a7 = 0
	if base.B2i32(cx == a7)|base.B2i32(f == a7) != 0 {
		goto w
	}
	ai = af
x:
	c8 = m.G1
	if c8 == 0 {
		goto y
	}
	d = u
	s = ai
f:
	c9 = m.G1
	if c9 == 0 {
		goto z
	}
	aF = Q
	T = G
	U = P
A:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	al = aF
C:
	dJ = m.G1
	if dJ == 0 {
		goto D
	}
	I = d
	V = al
	W = T
	X = U
	Y = s
b:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
F:
	dN = m.G1
	if dN == 0 {
		goto G
	}
	J = I
	bx = V
	aG = W
	am = X
	Z = Y
H:
	dO = m.G1
	if dO == 0 {
		goto I
	}
	ao = bx
	aI = aG
	aJ = am
J:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	bI = ao
L:
	en = m.G1
	if en == 0 {
		goto M
	}
	bJ = aJ
N:
	C = J
	aM = bI
	g = aI
	w = bJ
	D = Z
g:
	ep = m.G1
	if ep == 0 {
		goto O
	}
	aN = aM
P:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(f == 4) != 0 {
		goto Q
	}
	aO = aN
R:
	et = m.G1
	if et == 0 {
		K = C
		ab = aO
		x = g
		y = w
		h = D
		goto c
	}
	aq = C
	aa = aO
	ar = g
	as = w
	at = D
d:
	eu = m.G1
	if eu == 0 {
		goto S
	}
	bM = aa
T:
	K = aq
	ab = bM
	x = ar
	y = as
	h = at
c:
	ev = m.G1
	if ev == 0 {
		goto U
	}
	E = ab
V:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
X:
	ey = m.G1
	if ey == 0 {
		goto Y
	}
	aP = K
	z = e
	aQ = r
Z:
	ez = m.G1
	if ez == 0 {
		goto aa
	}
	aR = aP
	L = aQ
ab:
	eA = m.G1
	if eA == 0 {
		goto ac
	}
	ac = aR
ad:
	eC = m.G1
	if ac != 0 {
		goto ae
	}
	bP = 1
af:
	if bP != 0 {
		goto ag
	}
	bQ = ac
ah:
	eH = m.G1
	if eH != 0 {
		goto ai
	}
	au = c + 28
aj:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(f == 7) != 0 {
		goto ak
	}
	bR = au
al:
	eL = m.G1
	if eL == 0 {
		goto am
	}
	bU = bR
	bV = L
an:
	aT = bU
	aU = bV
ao:
	eM = m.G1
	if eM == 0 {
		goto ap
	}
	ad = aT
aq:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(f == 8) != 0 {
		goto ar
	}
as:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(f == 9) != 0 {
		goto at
	}
	b3 = ad
au:
	b4 = b3
av:
	fo = m.G1
	if fo == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 32
	b9 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	cb = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(t)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cg = *(*int32)(unsafe.Add(a, uint32(t)+28))
	ch = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = ca
	e = ch
	r = cb
	a2 = cc
	a3 = cd
	G = ce
	P = cf
	aw = cg
	goto o
a:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = q
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = p
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 32
	m.StepsLeft = b
	return 0
p:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	f = co
	goto q
r:
	cq = m.G0
	a4 = cq - 32
	m.G0 = a4
	ae = base.B2i32(u <= 0)
	c = a4
	goto s
t:
	if ae != 0 {
		I = u
		V = ae
		W = G
		X = P
		Y = aw
		goto b
	}
	cs = *(*int32)(unsafe.Add(a, uint32(u<<2+e-4)))
	ct = m.G0
	a5 = 16
	ax = ct - a5
	m.G0 = ax
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = a6
	cu = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	m.StepsLeft = b - 1
	cv = Fn8587(m, cu)
	a = m.M
	b = m.StepsLeft
	m.G0 = ax + a5
	Q = cv
	af = cs
	goto u
v:
	d = u
	s = 2
	goto f
w:
	ay = 0
	cy = m.G1
	if cy == 2 {
		goto ax
	}
	H = af
	a9 = ay
ay:
	cF = m.G1
	if cF == 2 {
		goto az
	}
	az = ay
aA:
	cM = m.G1
	if cM == 0 {
		goto aB
	}
	ag = a9
	bb = ay
aC:
	cN = m.G1
	if cN == 0 {
		goto aD
	}
	ah = ag
aE:
	cO = m.G1
	bc = 0
	if base.B2i32(cO == bc)|base.B2i32(az == bc) != 0 {
		goto aF
	}
	aA = H
aG:
	cR = m.G1
	if cR == 0 {
		goto aH
	}
	R = aA
	bd = ah
aI:
	cS = m.G1
	if cS == 0 {
		goto aJ
	}
	aB = bd
aK:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(az == 1) != 0 {
		goto aL
	}
	bf = R
aM:
	cX = m.G1
	if cX == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c7 = m.G1
	if c7 == 1 {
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
	ai = aC
	goto x
ax:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 8
	cC = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(a8)))
	cE = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	H = cD
	a9 = cE
	goto ay
h:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bi
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bg
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = bh
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 8
	aC = 0
	goto e
az:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	az = cL
	goto aA
aB:
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	ag = ba
	bb = ba & 32768
	goto aC
aD:
	if bb != 0 {
		R = H
		bd = ag
		goto aI
	}
	ah = int32(uint32(ag)>>16) & 15
	goto aE
aF:
	m.StepsLeft = b - 1
	cP = Fn4745(m, H, ah)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		bg = H
		bh = ah
		bi = 0
		goto h
	}
	aA = cP
	goto aG
aH:
	aC = aA
	goto e
aJ:
	cT = *(*int32)(unsafe.Add(a, uint32(R+28)))
	aB = cT
	goto aK
aL:
	m.StepsLeft = b - 1
	cV = Fn4745(m, R, aB)
	a = m.M
	b = m.StepsLeft
	be = 1
	cW = m.G1
	if cW == be {
		bg = R
		bh = aB
		bi = be
		goto h
	}
	bf = cV
	goto aM
aN:
	aC = bf
	goto e
y:
	bk = u - 1
	if bk != 0 {
		d = bk
		s = ai
		goto f
	}
	I = 0
	V = Q
	W = G
	X = P
	Y = ai
	goto b
z:
	bl = 1
	if uint32(bl) < uint32(d) {
		goto aO
	}
	aj = bl
aP:
	aD = base.B2i32(uint32(aj) < uint32(d))
	da = base.B2i32(aj+aD != d)
	if aj+aD != d {
		I = d
		V = da
		W = G
		X = aD
		Y = s
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ak
	S = 2
	db = base.B2i32(d != S)
	if d != S {
		J = d
		bx = S
		aG = db
		am = ak
		Z = s
		goto H
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aE == 2 {
		aq = d
		aa = S
		ar = aE
		as = ak
		at = s
		goto d
	}
	aF = S
	T = aE
	U = ak
	goto A
aO:
	aj = 2
	goto aP
B:
	bm = 0
	dd = m.G1
	if dd == 2 {
		goto aQ
	}
	v = T
aR:
	dk = m.G1
	if dk == 2 {
		goto aS
	}
	bn = bm
aT:
	dr = m.G1
	if dr != 0 {
		goto aU
	}
	bo = base.B2i32(v == 0)
aV:
	ds = m.G1
	if ds == 0 {
		goto aW
	}
aX:
	du = m.G1
	bp = 0
	if base.B2i32(du == bp)|base.B2i32(bn == bp) != 0 {
		goto aY
	}
	bq = v
aZ:
	br = bq
a0:
	dx = m.G1
	if dx == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bu = 1
	dI = m.G1
	if dI == bu {
		i = d
		j = e
		k = r
		l = aF
		n = T
		o = U
		p = s
		q = bu
		goto a
	}
	al = bt
	goto C
aQ:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	v = dj
	goto aR
a2:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = 0
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	bs = 4
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + bs
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = v
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + bs
	bt = 0
	goto i
aS:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	bn = dq
	goto aT
aU:
	bo = bm
	goto aV
aW:
	if bo != 0 {
		goto j
	}
	if v&3 != 0 {
		goto j
	}
	dt = *(*int32)(unsafe.Add(a, uint32(v)))
	if dt&31 == 5 {
		br = v
		goto a0
	}
j:
	goto aX
aY:
	m.StepsLeft = b - 1
	dv = Fn6096(m, v, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto a2
	}
	bq = dv
	goto aZ
a1:
	bt = br
	goto i
D:
	if al != 2 {
		aq = d
		aa = al
		ar = T
		as = U
		at = s
		goto d
	}
	bv = e + 4
	dK = *(*int32)(unsafe.Add(a, uint32(bv)))
	C = d
	aM = bv
	g = dK
	w = U
	D = s
	goto g
E:
	bw = 1
	m.StepsLeft = b - 1
	Fn8601(m, I, bw, 3)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == bw {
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
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	if uint32(J) < 3 {
		aq = J
		aa = am
		ar = aG
		as = am
		at = Z
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aH
	an = 2
	by = *(*int32)(unsafe.Add(a, uint32(e+8)))
	dP = base.B2i32(aH == an)
	if aH == an {
		C = J
		aM = dP
		g = by
		w = an
		D = Z
		goto g
	}
	ao = c + 16
	aI = by
	aJ = an
	goto J
K:
	aK = 0
	dR = m.G1
	if dR == 2 {
		goto a3
	}
	ap = ao
	bA = aK
a4:
	dY = m.G1
	if dY == 2 {
		goto a5
	}
	bB = aK
a6:
	d5 = m.G1
	if d5 == 0 {
		goto a7
	}
	B = bA
	bD = aK
a8:
	d6 = m.G1
	if d6 == 0 {
		goto a9
	}
ba:
	d8 = m.G1
	bE = 0
	if base.B2i32(d8 == bE)|base.B2i32(bB == bE) != 0 {
		goto bb
	}
	aL = B
bc:
	eb = m.G1
	if eb == 0 {
		goto bd
	}
be:
	bF = aL
bf:
	ec = m.G1
	if ec == 0 {
		goto bg
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	em = m.G1
	if em == 1 {
		i = J
		j = e
		k = r
		l = ao
		n = aI
		o = aJ
		p = Z
		q = 3
		goto a
	}
	bI = bH
	goto L
a3:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 8
	dV = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(bz)))
	dX = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	ap = dW
	bA = dX
	goto a4
bh:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = ap
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = B
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 8
	bH = 0
	goto k
a5:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bB = d4
	goto a6
a7:
	bC = *(*int32)(unsafe.Add(a, uint32(ap)))
	B = bC
	bD = base.B2i32(bC == 0)
	goto a8
a9:
	if bD != 0 {
		goto l
	}
	if B&3 != 0 {
		goto l
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if d7&31 == 5 {
		bF = B
		goto bf
	}
l:
	goto ba
bb:
	m.StepsLeft = b - 1
	d9 = Fn6094(m, B, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		goto bh
	}
	aL = d9
	goto bc
bd:
	*(*int32)(unsafe.Add(a, uint32(ap))) = aL
	goto be
bg:
	bH = bF
	goto k
M:
	eo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bJ = eo
	goto N
O:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = w
	if g == 2 {
		K = C
		ab = -1
		x = g
		y = w
		h = D
		goto c
	}
	bK = 0
	bL = base.B2i32(g&1 == bK)
	if bL != bK {
		aN = bL
		goto P
	}
	K = C
	ab = g >> 1
	x = g
	y = w
	h = D
	goto c
Q:
	m.StepsLeft = b - 1
	er = Fn5901(m, g)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		i = C
		j = e
		k = r
		l = aN
		n = g
		o = w
		p = D
		q = 4
		goto a
	}
	aO = er
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	bM = -1
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	E = c + 16
	goto V
W:
	m.StepsLeft = b - 1
	Fn5242(m, r, K, e, h, E)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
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
	goto X
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bO = 2
	aP = bO
	z = bN
	aQ = base.B2i32(bN == bO)
	goto Z
aa:
	if aQ != 0 {
		b4 = aP
		goto av
	}
	aR = 0
	L = base.B2i32(h == 2)
	goto ab
ac:
	if L != 0 {
		aT = aR
		aU = L
		goto ao
	}
	eB = *(*int32)(unsafe.Add(a, _consts[81]))
	ac = eB
	goto ad
ae:
	bP = eC
	goto af
ag:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(f == 6) != 0 {
		goto bi
	}
	aS = ac
bj:
	eG = m.G1
	if eG == 0 {
		goto bk
	}
bl:
	bQ = aS
	goto ah
bi:
	m.StepsLeft = b - 1
	eE = Fn7939(m, 16833669, 5)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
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
	aS = eE
	goto bj
bk:
	*(*int32)(unsafe.Add(a, _consts[81])) = aS
	goto bl
ai:
	au = bQ
	goto aj
ak:
	m.StepsLeft = b - 1
	eJ = Fn3477(m, h, 18721808, -2, au)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		i = au
		j = z
		k = L
		l = E
		n = x
		o = y
		p = h
		q = 7
		goto a
	}
	bR = eJ
	goto al
am:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bT = base.B2i32(bS != 10)
	bU = bT & base.B2i32(bS&-3 != 0)
	bV = bT
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aT)
	ad = c + 4
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5243(m, ad, z)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		i = ad
		j = z
		k = aU
		l = E
		n = x
		o = y
		p = h
		q = 8
		goto a
	}
	goto as
at:
	aV = 0
	eQ = m.G1
	if eQ == 2 {
		goto bm
	}
	aW = 2993
	aX = c
	aY = 2992
	av = z
	bW = aV
	bX = aV
bn:
	e1 = m.G1
	if e1 == 2 {
		goto bo
	}
	bY = aV
bp:
	e8 = m.G1
	if e8 == 0 {
		goto bq
	}
	a0 = bW
	a1 = bX
br:
	fa = m.G1
	b0 = 0
	if base.B2i32(fa == b0)|base.B2i32(bY == b0) != 0 {
		goto bs
	}
	b1 = av
bt:
	fd = m.G1
	if fd == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fn = m.G1
	if fn == 1 {
		i = ad
		j = z
		k = aU
		l = E
		n = x
		o = y
		p = h
		q = 9
		goto a
	}
	b3 = b2
	goto au
bm:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 24
	eU = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(N)))
	eW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(N)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(N)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	aW = eV
	aX = eW
	aY = eX
	av = eY
	bW = e0
	bX = eZ
	goto bn
bv:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = 0
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aW
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = a0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 24
	b2 = 0
	goto m
bo:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	bY = e7
	goto bp
bq:
	e9 = m.G0
	aZ = e9 - 16
	m.G0 = aZ
	bZ = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = bZ
	a0 = bZ
	a1 = aZ
	goto br
bs:
	m.StepsLeft = b - 1
	fb = Fn4149(m, a0, aW, aX, aY, av)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		goto bv
	}
	b1 = fb
	goto bt
bu:
	m.G0 = a1 + 16
	b2 = b1
	goto m
aw:
	m.G0 = c + 32
	m.StepsLeft = b
	return b4
}
func Fn5390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bi, bj, bk, bl, bm, u, bn, bo, bp, bq, br, bs, bt, y, E int32
	var F, aD, aE, H, I, bu, bv, bw, bx, by, bz, bA, j, bB, bC, aF int32
	var c, J, bD, g, bE, aG, bF, bG, i, bH, bI, bJ, K, G, d, f int32
	var bK, bL, aH, bM, z, bN, L, bO, v, A, bP, bQ, bR, N, bS, aI int32
	var aJ, bT, aK, O, ad, ae, P, B, aL, aM, af, ag, aN, aO, ah, aP int32
	var aQ, aR, ai, aj, Q, w, e, bU, aS, bV, aT, bW, aU, bX, aV, bY int32
	var aW, bZ, aX, b0, k, h, aY, aZ, ak, al, R, am, b1, a0, b2, b3 int32
	var b4, b5, b6, a1, b7, b8, S, a2, b9, ca, cb, cc, cd, ce, cf, a3 int32
	var cg, ch, T, ci, a4, an, cj, ck, C, cl, a5, cm, a6, cn, co, cp int32
	var cq, cr, cs, a7, ct, cu, cv, a8, cw, a9, ao, ap, aq, U, cx, V int32
	var ar, as, at, au, av, cy, cz, cA, ba, aw, ax, ay, az, aA, cB, cC int32
	var W, cD, cE, cF, aB, X, Y, Z, aa, ab, cG, cH, ac, cI, cJ, cK int32
	var bb, bc, bd, be, bf, bg, bh, cL, cM, aC, cN, cO, cP, l, n, o int32
	var p, q, r, s, t, cQ, cR, cS, cT, cU, cV, x, cW, cX, cY int32
	var cZ, c0, c1, c2, c3 int64
	D = 0
	bi = m.G1
	if bi == 2 {
		goto g
	}
	y = l0
	E = l1
	F = l2
	aD = D
	aE = D
	H = D
	I = D
h:
	bu = m.G1
	if bu == 2 {
		goto i
	}
	j = D
j:
	bB = m.G1
	if bB == 0 {
		goto k
	}
	c = aD
	J = aE
l:
	bD = m.G1
	if bD == 0 {
		goto m
	}
	g = J
n:
	bE = m.G1
	aG = 0
	if base.B2i32(bE == aG)|base.B2i32(j == aG) != 0 {
		goto o
	}
	i = y
p:
	bH = m.G1
	if bH == 0 {
		goto q
	}
	K = E
	G = F
	d = H
	f = I
r:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	z = K
t:
	bN = m.G1
	if bN == 0 {
		goto u
	}
	v = z
	A = G
v:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	N = i
x:
	bS = m.G1
	if bS == 0 {
		goto y
	}
	aJ = N
z:
	bT = m.G1
	if bT == 0 {
		goto A
	}
	ak = aJ
	al = v
	R = A
	am = g
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
	a9 = ak
D:
	ao = al
	ap = R
	aq = am
	U = a9
c:
	cx = m.G1
	if cx == 0 {
		goto E
	}
	V = U
	ar = ao
	as = ap
	at = aq
	au = d
	av = f
F:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
H:
	cA = m.G1
	if cA == 0 {
		goto I
	}
	ba = V
	aw = ar
	ax = as
	ay = at
	az = au
	aA = av
J:
	cB = m.G1
	if cB == 0 {
		goto K
	}
	W = ba
L:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(j == 5) != 0 {
		goto M
	}
N:
	cF = m.G1
	if cF == 0 {
		goto O
	}
	aB = W
	X = aw
	Y = ax
	Z = ay
	aa = az
	ab = aA
d:
	cG = m.G1
	if cG == 0 {
		goto P
	}
	ac = aB
Q:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
S:
	cK = m.G1
	if cK == 0 {
		goto T
	}
	bb = ac
	bc = X
	bd = Y
	be = c
	bf = Z
	bg = aa
	bh = ab
U:
	cL = m.G1
	if cL == 0 {
		goto V
	}
	aC = bb
W:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(j == 7) != 0 {
		goto X
	}
Y:
	cP = m.G1
	if cP == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 28
	bm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	bo = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(u)+16))
	br = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+4))
	y = bn
	E = bt
	F = bo
	aD = bp
	aE = bq
	H = br
	I = bs
	goto h
a:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = t
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = s
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 28
	m.StepsLeft = b
	return 0
i:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	j = bA
	goto j
k:
	bC = m.G0
	aF = bC - 16
	m.G0 = aF
	c = aF
	J = base.B2i32(3 <= uint32(y))
	goto l
m:
	if J != 0 {
		V = y
		ar = E
		as = F
		at = J
		au = H
		av = I
		goto F
	}
	g = c + 4
	goto n
o:
	m.StepsLeft = b - 1
	bF = Fn5395(m, F, y, E, g, c)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		l = y
		n = E
		o = F
		p = c
		q = g
		r = H
		s = I
		t = 0
		goto a
	}
	i = bF
	goto p
q:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = c + 12
	G = c + 8
	d = bI
	f = bJ
	goto r
s:
	m.StepsLeft = b - 1
	bL = Fn5324(m, i, K, G)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bM = m.G1
	if bM == aH {
		l = i
		n = K
		o = G
		p = c
		q = g
		r = d
		s = f
		t = aH
		goto a
	}
	z = bL
	goto t
u:
	if z == 0 {
		ba = i
		aw = z
		ax = G
		ay = g
		az = d
		aA = f
		goto J
	}
	L = d + f
	if uint32(L) < uint32(f) {
		aB = i
		X = z
		Y = L
		Z = g
		aa = d
		ab = f
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(bO) < uint32(L) {
		aB = i
		X = z
		Y = L
		Z = g
		aa = d
		ab = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	v = c + 12
	A = c + 8
	goto v
w:
	m.StepsLeft = b - 1
	bQ = Fn5324(m, i, v, A)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		l = i
		n = v
		o = A
		p = c
		q = g
		r = d
		s = f
		t = 2
		goto a
	}
	N = bQ
	goto x
y:
	aI = base.B2i32(N == 0)
	if N == 0 {
		bb = aI
		bc = v
		bd = A
		be = c
		bf = g
		bg = d
		bh = f
		goto U
	}
	aJ = aI
	goto z
A:
	if d == 0 {
		ao = v
		ap = A
		aq = g
		U = 1
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = aK + f
	ad = int32(uint32(d) >> 3)
	if ad == 0 {
		goto aa
	}
	ae = ad & 3
	P = 0
	if 32 <= uint32(d) {
		goto ab
	}
	aN = P
	aO = P
ac:
	ah = aK + (f + aO<<3)
	aP = ae
	aQ = aN
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(ah)))
	aR = base.I32_wrap_i64(base.I64_popcnt(c3)) + aQ
	ai = aP - 1
	if ai != 0 {
		ah = ah + 8
		aP = ai
		aQ = aR
		goto ad
	}
	aj = ai
	Q = aR
e:
	w = d & 7
	if w == 0 {
		k = aj
		h = Q
		goto b
	}
	e = O + d&-8
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aS = base.I32_popcnt(bU) + Q
	if w == 1 {
		k = e
		h = aS
		goto b
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	aT = base.I32_popcnt(bV) + aS
	if w == 2 {
		k = e
		h = aT
		goto b
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	aU = base.I32_popcnt(bW) + aT
	if w == 3 {
		k = e
		h = aU
		goto b
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	aV = base.I32_popcnt(bX) + aU
	if w == 4 {
		k = e
		h = aV
		goto b
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	aW = base.I32_popcnt(bY) + aV
	if w == 5 {
		k = e
		h = aW
		goto b
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	aX = base.I32_popcnt(bZ) + aW
	if w == 6 {
		k = e
		h = aX
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	k = e
	h = aX + base.I32_popcnt(b0)
b:
	aY = 1
	aZ = base.B2i32(1073741823 < uint32(h))
	if aZ == 0 {
		ao = k
		ap = h
		aq = O
		U = h<<(uint(aY)%32) | aY
		goto c
	}
	ak = aZ
	al = k
	R = h
	am = O
	goto B
aa:
	aj = v
	Q = 0
	goto e
ab:
	B = O
	aL = P
	aM = P
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = *(*int64)(unsafe.Add(a, uint32(B+24)))
	c0 = *(*int64)(unsafe.Add(a, uint32(B+16)))
	c1 = *(*int64)(unsafe.Add(a, uint32(B+8)))
	c2 = *(*int64)(unsafe.Add(a, uint32(B)))
	af = base.I32_wrap_i64(base.I64_popcnt(cZ)) + (base.I32_wrap_i64(base.I64_popcnt(c0)) + (base.I32_wrap_i64(base.I64_popcnt(c1)) + (base.I32_wrap_i64(base.I64_popcnt(c2)) + aL)))
	ag = aM + 4
	if ad&536870908 != ag {
		B = B + 32
		aL = af
		aM = ag
		goto ae
	}
	if ae == 0 {
		aj = ae
		Q = af
		goto e
	}
	aN = af
	aO = ag
	goto ac
C:
	a0 = 0
	b2 = m.G1
	if b2 == 2 {
		goto af
	}
	S = R
	a2 = a0
ag:
	b9 = m.G1
	if b9 == 2 {
		goto ah
	}
	a3 = a0
ai:
	cg = m.G1
	if cg == 0 {
		goto aj
	}
	T = a2
ak:
	ci = m.G1
	a4 = 0
	if base.B2i32(ci == a4)|base.B2i32(a3 == a4) != 0 {
		goto al
	}
	C = T
am:
	cl = m.G1
	if cl == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cw = m.G1
	if cw == 1 {
		l = ak
		n = al
		o = R
		p = c
		q = am
		r = d
		s = f
		t = 3
		goto a
	}
	a9 = a8
	goto D
af:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 8
	b6 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(a1)))
	b8 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	S = b7
	a2 = b8
	goto ag
ao:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = S
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = T
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 8
	a8 = 0
	goto f
ah:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	a3 = cf
	goto ai
aj:
	ch = *(*int32)(unsafe.Add(a, _consts[48]))
	T = ch
	goto ak
al:
	an = 1
	m.StepsLeft = b - 1
	cj = Fn3252(m, T, an, an)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == an {
		goto ao
	}
	C = cj
	goto am
an:
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if a5&16384 != 0 {
		goto ap
	}
	cm = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = S
	a6 = 1
aq:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = a6
	a8 = C
	goto f
ap:
	*(*int32)(unsafe.Add(a, uint32(C))) = a5&-16744449 | 32768
	a6 = S
	goto aq
E:
	m.G0 = c + 16
	m.StepsLeft = b
	return U
G:
	m.StepsLeft = b - 1
	Fn8601(m, V, 0, 2)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		l = V
		n = ar
		o = as
		p = c
		q = at
		r = au
		s = av
		t = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cC = *(*int32)(unsafe.Add(a, _consts[82]))
	W = cC
	goto L
M:
	m.StepsLeft = b - 1
	Fn3993(m, W, 16986619, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		l = W
		n = aw
		o = ax
		p = c
		q = ay
		r = az
		s = aA
		t = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cH = *(*int32)(unsafe.Add(a, _consts[7]))
	ac = cH
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3993(m, ac, 16985702, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		l = ac
		n = X
		o = Y
		p = c
		q = Z
		r = aa
		s = ab
		t = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cM = *(*int32)(unsafe.Add(a, _consts[82]))
	aC = cM
	goto W
X:
	m.StepsLeft = b - 1
	Fn3993(m, aC, 16986619, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		l = aC
		n = bc
		o = bd
		p = be
		q = bf
		r = bg
		s = bh
		t = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5568(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bz, bA, bB, bC, bD, j, bE, bF, bG, bH, bI, bJ, bK, bL, f int32
	var e, aH, af, ag, aI, B, K, bM, bN, bO, bP, bQ, bR, bS, g, bT int32
	var aJ, aK, ah, c, bU, aL, bV, bW, y, bX, aM, L, E, bY, aN, bZ int32
	var N, b0, b1, b2, b3, b4, O, b5, b6, b7, b8, h, aO, aP, ai, b9 int32
	var ca, cb, cc, cd, ce, cf, aj, cg, ch, aQ, aR, P, ak, ci, aS, al int32
	var cj, aT, ck, cl, am, cm, aU, cn, co, cp, cq, aV, Q, an, ao, cr int32
	var cs, aW, ct, ap, cu, cv, aX, aY, aZ, a0, cw, cx, cy, cz, cA, cB int32
	var R, cC, cD, cE, a1, a2, cF, a3, cG, cH, a4, aq, C, cI, a5, cJ int32
	var a6, cK, d, F, k, cL, a7, a8, cM, cN, ar, cO, S, cP, T, cQ int32
	var cR, cS, cT, cU, U, cV, cW, cX, cY, V, as, at, au, cZ, c0, c1 int32
	var c2, c3, c4, c5, av, c6, c7, W, c8, a9, ba, c9, da, G, db, dc int32
	var dd, de, aw, ax, ay, df, dg, bb, dh, bc, di, bd, be, bf, bg, bh int32
	var dj, dk, dl, dm, dn, do, X, dp, dq, dr, bi, ds, z, dt, du, bj int32
	var dv, az, A, dw, dx, dy, aA, dz, aB, dA, bk, dB, Y, dC, dD, dE int32
	var bl, aC, bm, dF, bn, aD, bo, bp, dG, dH, i, bq, br, bs, H, l int32
	var aE, dI, bt, dJ, dK, Z, aa, ab, D, I, dL, dM, dN, bu, dO, bv int32
	var bw, bx, J, n, aF, dP, dQ, dR, ac, ad, ae, dS, dT, dU, by, dV int32
	var dW, dX, aG, dY, dZ, d0, d1, o, p, q, r, s, t, u, v, d2 int32
	var d3, d4, d5, d6, d7, w, d8, d9, ea int32
	_ = dZ
	x = 0
	bz = m.G1
	if bz == 2 {
		goto i
	}
	f = l0
	e = l1
	aH = x
	af = x
	ag = x
	aI = x
	B = x
	K = x
j:
	bM = m.G1
	if bM == 2 {
		goto k
	}
	g = x
l:
	bT = m.G1
	if bT == 0 {
		goto m
	}
	ah = aH
	c = aI
n:
	bU = m.G1
	aL = 0
	if base.B2i32(bU == aL)|base.B2i32(g == aL) != 0 {
		goto o
	}
	y = ah
p:
	bX = m.G1
	if bX == 0 {
		goto q
	}
	L = af
	E = ag
r:
	bY = m.G1
	if E != 0 {
		goto s
	}
	aN = 1
t:
	if aN != 0 {
		goto u
	}
	aq = L
	C = E
v:
	cI = m.G1
	if cI == 0 {
		goto w
	}
	d = e
	F = aq
	k = K
x:
	cL = m.G1
	if cL == 0 {
		goto y
	}
	S = y
z:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	z = F
B:
	dt = m.G1
	if dt == 0 {
		goto C
	}
	az = S
	A = B
D:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	aA = az
F:
	dz = m.G1
	if dz != 0 {
		goto G
	}
	aB = base.B2i32(aA == 0)
H:
	dA = m.G1
	if dA == 0 {
		goto I
	}
	Y = aB
J:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
	bl = z
L:
	aC = Y
	bm = bl
M:
	dF = m.G1
	if dF != 0 {
		goto N
	}
	bn = aC + 12
O:
	aD = bn
	bo = bm
	bp = A
P:
	dG = m.G1
	if dG == 0 {
		goto Q
	}
	Z = f
	aa = aD
	ab = bo
	D = C
	I = bp
R:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
	bu = Z
T:
	dO = m.G1
	if dO == 0 {
		goto U
	}
	ac = bu
	ad = aa
	ae = ab
V:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 6) != 0 {
		goto W
	}
	by = ac
X:
	dV = m.G1
	if dV == 0 {
		goto Y
	}
	aG = by
Z:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(g == 7) != 0 {
		goto aa
	}
ab:
	d1 = m.G1
	if d1 == 0 {
		goto ac
	}
ad:
	m.StepsLeft = b
	return
i:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 32
	bD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	bF = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bK = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	f = bE
	e = bL
	aH = bF
	af = bG
	ag = bI
	aI = bH
	B = bJ
	K = bK
	goto j
a:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = v
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = u
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 32
	m.StepsLeft = b
	return
k:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	g = bS
	goto l
m:
	aJ = m.G0
	aK = aJ - 16
	m.G0 = aK
	ah = aJ
	c = aK
	goto n
o:
	m.StepsLeft = b - 1
	bV = Fn3568(m, e)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		o = f
		p = e
		q = ah
		r = af
		s = ag
		t = B
		u = K
		v = 0
		goto a
	}
	y = bV
	goto p
q:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	L = aM
	E = aM & 3145728
	goto r
s:
	aN = bY
	goto t
u:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 1) != 0 {
		goto ae
	}
	a3 = E
af:
	cG = m.G1
	if cG != 0 {
		goto ag
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	a4 = cH
ah:
	aq = a4
	C = a3
	goto v
ae:
	N = 0
	b0 = m.G1
	if b0 == 2 {
		goto ai
	}
	h = e
	aO = N
	aP = N
	ai = N
aj:
	b9 = m.G1
	if b9 == 2 {
		goto ak
	}
	aj = N
al:
	cg = m.G1
	if cg == 0 {
		goto am
	}
	P = aO
	ak = aP
an:
	ci = m.G1
	if P != 0 {
		goto ao
	}
	aS = 1
ap:
	al = 0
	cj = m.G1
	if base.B2i32(cj == al)|base.B2i32(aj == al) != 0 {
		goto aq
	}
	aT = al
ar:
	if aT != 0 {
		goto as
	}
	am = ak
at:
	cm = m.G1
	if cm == 0 {
		goto au
	}
	Q = P
	an = am
	ao = ai
av:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(aj == 1) != 0 {
		goto aw
	}
	ap = Q
ax:
	cu = m.G1
	if cu == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a2 = 1
	cF = m.G1
	if cF == a2 {
		o = f
		p = e
		q = y
		r = L
		s = E
		t = B
		u = K
		v = a2
		goto a
	}
	a3 = a1
	goto af
ai:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 16
	b4 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	b6 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	h = b5
	aO = b8
	aP = b6
	ai = b7
	goto aj
e:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = a0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(R))) = h
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aZ
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 16
	a1 = 0
	goto d
ak:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aj = cf
	goto al
am:
	ch = *(*int32)(unsafe.Add(a, uint32(h)))
	aQ = 127
	aR = int32(uint32(ch)>>22) & aQ
	P = base.B2i32(aR != aQ)
	ak = aR
	goto an
ao:
	aS = ci
	goto ap
aq:
	aT = aS
	goto ar
as:
	m.StepsLeft = b - 1
	ck = Fn3568(m, h)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		aX = P
		aY = ak
		aZ = ai
		a0 = 0
		goto e
	}
	am = ck
	goto at
au:
	aU = h + 16
	m.StepsLeft = b - 1
	cn = Fn3575(m, am)
	a = m.M
	b = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(h+12)))
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if cp&32 != 0 {
		goto az
	}
	aV = aU
aA:
	Q = aV
	an = cn
	ao = co
	goto av
az:
	cq = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cq
	goto aA
aw:
	m.StepsLeft = b - 1
	cs = Fn7540(m, Q, ao, an)
	a = m.M
	b = m.StepsLeft
	aW = 1
	ct = m.G1
	if ct == aW {
		aX = Q
		aY = an
		aZ = ao
		a0 = aW
		goto e
	}
	ap = cs
	goto ax
ay:
	cv = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = cv&-3145729 | ap
	a1 = ap
	goto d
ag:
	a4 = L
	goto ah
w:
	a5 = e + 16
	if aq&8192 != 0 {
		goto aB
	}
	a6 = a5
aC:
	cK = *(*int32)(unsafe.Add(a, uint32(e+12)))
	d = cK
	F = base.B2i32(y < 13)
	k = a6
	goto x
aB:
	cJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = cJ
	goto aC
y:
	if F != 0 {
		aD = y
		bo = F
		bp = B
		goto P
	}
	a7 = 0
	if y < a7 {
		ar = a7
		goto f
	}
	a8 = y & 16777215
	cM = *(*int32)(unsafe.Add(a, _consts[83]))
	if cM <= a8 {
		ar = 0
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(a8<<4)+uint32(_consts[84])))
	ar = cN
f:
	cO = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	S = cO
	goto z
A:
	T = 0
	cQ = m.G1
	if cQ == 2 {
		goto aD
	}
	V = S
	as = T
	at = T
	au = T
aE:
	cZ = m.G1
	if cZ == 2 {
		goto aF
	}
	av = T
aG:
	c6 = m.G1
	if c6 == 0 {
		goto aH
	}
	W = V
aI:
	c8 = m.G1
	a9 = 0
	if base.B2i32(c8 == a9)|base.B2i32(av == a9) != 0 {
		goto aJ
	}
aK:
	da = m.G1
	if da == 0 {
		goto aL
	}
	G = W
aM:
	db = m.G1
	if db == 0 {
		goto aN
	}
	aw = as
	ax = at
	ay = au
aO:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(av == 1) != 0 {
		goto aP
	}
	bc = G
aQ:
	di = m.G1
	if di == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ds = m.G1
	if ds == 1 {
		o = f
		p = d
		q = S
		r = F
		s = C
		t = B
		u = k
		v = 2
		goto a
	}
	z = bi
	goto B
aD:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(U)))
	cW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = cV
	as = cY
	at = cW
	au = cX
	goto aE
h:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = bh
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bd
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = be
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	bi = 0
	goto g
aF:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	av = c5
	goto aG
aH:
	if V != 0 {
		G = V
		goto aM
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[7]))
	W = c7
	goto aI
aJ:
	ba = 0
	m.StepsLeft = b - 1
	Fn3993(m, W, 16845420, ba)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		bd = W
		be = as
		bf = at
		bg = au
		bh = ba
		goto h
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	dc = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	dd = Fn9840(m, G)
	a = m.M
	b = m.StepsLeft
	de = *(*int32)(unsafe.Add(a, _consts[85]))
	aw = dd
	ax = de
	ay = dc
	goto aO
aP:
	m.StepsLeft = b - 1
	dg = Fn7527(m, ay, G, aw, ax)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dh = m.G1
	if dh == bb {
		bd = G
		be = aw
		bf = ax
		bg = ay
		bh = bb
		goto h
	}
	bc = dg
	goto aQ
aR:
	bi = bc
	goto g
C:
	du = *(*int32)(unsafe.Add(a, uint32(f+12)))
	bj = du + 4
	dv = *(*int32)(unsafe.Add(a, uint32(bj)))
	az = bj
	A = dv
	goto D
E:
	m.StepsLeft = b - 1
	dx = Fn7464(m, A, z, c)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		o = f
		p = d
		q = az
		r = z
		s = C
		t = A
		u = k
		v = 3
		goto a
	}
	aA = dx
	goto F
G:
	aB = aA
	goto H
I:
	if aB == 0 {
		goto aS
	}
aT:
	dB = *(*int32)(unsafe.Add(a, uint32(A+12)))
	Y = dB
	goto J
aS:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 0 <= bk {
		aC = bk
		bm = z
		goto M
	}
	goto aT
K:
	m.StepsLeft = b - 1
	dD = Fn7467(m, A, z, Y)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		o = f
		p = d
		q = Y
		r = z
		s = C
		t = A
		u = k
		v = 4
		goto a
	}
	bl = dD
	goto L
N:
	bn = aC
	goto O
Q:
	dH = base.I32_div_s(C, int32(1048576))
	i = dH | aD<<2
	if uint32(i) < 128 {
		goto aU
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+10)) = uint8(i)
	bq = int32(uint32(i) >> 8)
	if uint32(i) < 16384 {
		H = bq
		l = 1
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(bq)
	br = int32(uint32(i) >> 16)
	if uint32(i) < 2097152 {
		H = br
		l = 2
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(br)
	bs = int32(uint32(i) >> 24)
	if uint32(i) < 268435456 {
		H = bs
		l = 3
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(bs)
	H = 0
	l = 4
b:
	aE = 1
	dI = (H<<(uint(aE)%32) | aE) << (uint(l) % 32)
	*(*uint8)(unsafe.Add(a, uint32(c-l+10))) = uint8(dI)
	bt = f + 12
	dJ = *(*int32)(unsafe.Add(a, uint32(bt)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	Z = dK
	aa = l + aE
	ab = 0
	D = bt
	I = c + (l ^ -1) + 11
	goto R
aU:
	H = i
	l = 0
	goto b
S:
	m.StepsLeft = b - 1
	dM = Fn7565(m, Z, I, aa)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		o = Z
		p = d
		q = aa
		r = ab
		s = D
		t = I
		u = k
		v = 5
		goto a
	}
	bu = dM
	goto T
U:
	if uint32(d) < 128 {
		J = d
		n = ab
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(d)
	bv = int32(uint32(d) >> 8)
	if uint32(d) < 16384 {
		goto aV
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+14)) = uint8(bv)
	bw = int32(uint32(d) >> 16)
	if uint32(d) < 2097152 {
		goto aW
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(bw)
	bx = int32(uint32(d) >> 24)
	if uint32(d) < 268435456 {
		goto aX
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(bx)
	J = 0
	n = 4
c:
	aF = 1
	dP = (J<<(uint(aF)%32) | aF) << (uint(n) % 32)
	*(*uint8)(unsafe.Add(a, uint32(c-n+15))) = uint8(dP)
	dQ = *(*int32)(unsafe.Add(a, uint32(D)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	ac = dR
	ad = c + (n ^ -1) + 16
	ae = n + aF
	goto V
aV:
	J = bv
	n = 1
	goto c
aW:
	J = bw
	n = 2
	goto c
aX:
	J = bx
	n = 3
	goto c
W:
	m.StepsLeft = b - 1
	dT = Fn7565(m, ac, ad, ae)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		o = ac
		p = d
		q = ad
		r = ae
		s = D
		t = I
		u = k
		v = 6
		goto a
	}
	by = dT
	goto X
Y:
	dW = *(*int32)(unsafe.Add(a, uint32(D)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	aG = dX
	goto Z
aa:
	m.StepsLeft = b - 1
	dZ = Fn7565(m, aG, k, d)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		o = aG
		p = d
		q = ad
		r = ae
		s = D
		t = I
		u = k
		v = 7
		goto a
	}
	goto ab
ac:
	m.G0 = c + 16
	goto ad
}
func Fn6076(m *base.Module, l0 int32, l1 int32) int32 {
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
	cV = *(*int32)(unsafe.Add(a, _consts[86]))
	ab = cV
	ac = bl
	goto aN
aO:
	if ab == 0 {
		goto aU
	}
	cX = *(*int32)(unsafe.Add(a, _consts[87]))
	if cX == 0 {
		aO = ab
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bm
	ad = bm
	goto aP
aU:
	aO = 18709248
	goto i
aQ:
	m.StepsLeft = b - 1
	cZ = Fn8865(m, ad)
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
	dk = Fn7464(m, P, Q, ag)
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
	dK = *(*int32)(unsafe.Add(a, _consts[86]))
	an = dK
	ao = bG
	goto a0
a1:
	if an == 0 {
		goto a7
	}
	dM = *(*int32)(unsafe.Add(a, _consts[87]))
	if dM == 0 {
		aU = an
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bH
	ap = bH
	goto a2
a7:
	aU = 18709248
	goto l
a3:
	m.StepsLeft = b - 1
	dO = Fn8865(m, ap)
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
	d9 = Fn7464(m, S, R, as)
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
	ez = *(*int32)(unsafe.Add(a, _consts[86]))
	ax = ez
	ay = bZ
	goto bg
bh:
	if ax == 0 {
		goto bn
	}
	eB = *(*int32)(unsafe.Add(a, _consts[87]))
	if eB == 0 {
		aZ = ax
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = b0
	az = b0
	goto bi
bn:
	aZ = 18709248
	goto o
bj:
	m.StepsLeft = b - 1
	eD = Fn8865(m, az)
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
	eY = Fn7464(m, V, W, aC)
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
func Fn6499(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bT, bU, bV, bW, bX, g, bY, bZ, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, l, n, e, a5, a6, ax, Y, Z, A, B, b8, b9, ca, cb, cc int32
	var cd, ce, h, cf, cg, a7, aa, o, ch, ci, cj, a8, ay, a9, ck, cl int32
	var ab, c, cm, cn, ac, co, ba, bb, cp, cq, bc, K, d, cr, L, cs int32
	var bd, be, az, ad, ae, f, i, j, ct, af, aA, aB, cu, bf, cv, cw int32
	var bg, cx, bh, cy, aC, bi, N, cz, bj, cA, cB, ag, ah, ai, H, cC int32
	var bk, cD, cE, cF, cG, cH, aD, cI, cJ, cK, aE, aj, bl, cL, ak, cM int32
	var cN, cO, cP, cQ, cR, cS, cT, bm, bn, cU, cV, al, cW, bo, cX, bp int32
	var aF, cY, cZ, c0, c1, c2, c3, aG, c4, c5, c6, bq, c7, C, c8, c9 int32
	var am, da, br, db, dc, bs, aH, bt, dd, de, O, an, df, dg, dh, di int32
	var dj, dk, D, dl, dm, dn, do, dp, dq, dr, ao, aI, aJ, aK, aL, aM int32
	var aN, ds, dt, du, dv, dw, dx, dy, dz, bu, dA, dB, bv, dC, dD, dE int32
	var dF, dG, dH, dI, E, dJ, dK, dL, bw, dM, aO, dN, bx, ap, dO, aq int32
	var P, I, dP, dQ, dR, ar, dS, by, aP, bz, dT, bA, bB, dU, dV, as int32
	var at, au, dW, dX, dY, dZ, d0, d1, F, d2, d3, d4, d5, d6, d7, d8 int32
	var av, aQ, aR, aS, aT, aU, aV, d9, ea, eb, ec, ed, ee, ef, eg, bC int32
	var eh, ei, bD, ej, ek, el, em, en, eo, ep, G, eq, er, es, bE, et int32
	var bF, bG, bH, aW, bI, eu, aw, aX, aY, aZ, a0, a1, a2, a3, a4, ev int32
	var bJ, ew, ex, Q, R, J, S, T, U, V, W, X, ey, ez, eA, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, bS, eB, eC, eD, p, q, r, s, t int32
	var u, v, w, x, y, eE, eF, eG, eH, eI, eJ, k, eK, eL, eM int32
	z = 0
	bT = m.G1
	if bT == 2 {
		goto i
	}
	l = l0
	n = l1
	e = l2
	a5 = z
	a6 = z
	ax = z
	Y = z
	Z = z
	A = z
	B = z
j:
	b8 = m.G1
	if b8 == 2 {
		goto k
	}
	h = z
l:
	cf = m.G1
	if cf == 0 {
		goto m
	}
	aa = a5
	o = a6
n:
	ch = m.G1
	if ch == 0 {
		goto o
	}
	ab = aa
	c = ax
p:
	cm = m.G1
	if cm == 0 {
		goto q
	}
	ac = ab
r:
	co = m.G1
	ba = 0
	if base.B2i32(co == ba)|base.B2i32(h == ba) != 0 {
		goto s
	}
	bc = Y
t:
	K = ac
	d = bc
u:
	cr = m.G1
	if cr == 0 {
		goto v
	}
	az = l
	ad = n
	ae = K
	f = Z
	i = A
	j = B
w:
	ct = m.G1
	if ct == 0 {
		goto x
	}
	aB = az
y:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 1) != 0 {
		goto z
	}
A:
	cw = m.G1
	if cw == 0 {
		goto B
	}
	bg = aB
C:
	cx = m.G1
	if cx == 0 {
		goto D
	}
	ag = bg
	ah = ad
	ai = e
	H = ae
E:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(h == 2) != 0 {
		goto F
	}
	C = ah
G:
	c8 = m.G1
	if c8 == 0 {
		goto H
	}
	am = ag
I:
	da = m.G1
	if da == 0 {
		goto J
	}
	O = am
	an = ai
K:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(h == 3) != 0 {
		goto L
	}
	aO = an
M:
	dN = m.G1
	if dN == 0 {
		bG = O
		bH = C
		aW = aO
		bI = H
		goto N
	}
	bx = O
	ap = aO
O:
	dO = m.G1
	if dO == 0 {
		goto P
	}
	aq = bx
	P = C
	I = H
Q:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
S:
	dR = m.G1
	if dR == 0 {
		goto T
	}
	as = aq
	at = P
	au = ap
U:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(h == 5) != 0 {
		goto V
	}
	bF = au
W:
	bG = as
	bH = at
	aW = bF
	bI = I
N:
	eu = m.G1
	if eu == 0 {
		goto X
	}
	aw = bG
	aX = bH
	aY = aW
	aZ = bI
	a0 = c
	a1 = d
	a2 = f
	a3 = i
	a4 = j
Y:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(h == 6) != 0 {
		goto Z
	}
aa:
	ex = m.G1
	if ex == 0 {
		goto ab
	}
	Q = aw
	R = aX
	J = aY
	S = aZ
	T = a0
	U = a1
	V = a2
	W = a3
	X = a4
c:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(h == 7) != 0 {
		goto ac
	}
ad:
	eA = m.G1
	if eA == 0 {
		goto ae
	}
	bK = Q
	bL = R
	bM = J
	bN = S
	bO = T
	bP = U
	bQ = V
	bR = W
	bS = X
af:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(h == 8) != 0 {
		goto ag
	}
ah:
	eD = m.G1
	if eD == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 40
	bX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = bY
	n = b7
	e = bZ
	a5 = b0
	a6 = b1
	ax = b2
	Y = b3
	Z = b4
	A = b5
	B = b6
	goto j
a:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = y
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(eJ)))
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
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 40
	m.StepsLeft = b
	return 0
k:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	h = ce
	goto l
m:
	cg = m.G0
	a7 = cg - 16
	m.G0 = a7
	aa = base.B2i32(l <= 0)
	o = a7
	goto n
o:
	if aa != 0 {
		aw = l
		aX = n
		aY = e
		aZ = aa
		a0 = ax
		a1 = Y
		a2 = Z
		a3 = A
		a4 = B
		goto Y
	}
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	cj = m.G0
	a8 = 16
	ay = cj - a8
	m.G0 = ay
	a9 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = a9
	ck = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	m.StepsLeft = b - 1
	cl = Fn8588(m, ck)
	a = m.M
	b = m.StepsLeft
	m.G0 = ay + a8
	ab = base.B2i32(cl != 0)
	c = ci
	goto p
q:
	if ab == 0 {
		K = ab
		d = 2
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, _consts[88]))
	ac = cn
	goto r
s:
	bb = 0
	m.StepsLeft = b - 1
	cp = Fn6416(m, ac, bb)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		p = l
		q = n
		r = e
		s = ac
		t = c
		u = Y
		v = Z
		w = A
		x = B
		y = bb
		goto a
	}
	bc = cp
	goto t
v:
	L = *(*int32)(unsafe.Add(a, _consts[0]))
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
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if cs&31 != 12 {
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
	bd = *(*int32)(unsafe.Add(a, uint32(e+16)))
	be = bd & -2
	az = be
	ad = bd
	ae = be
	f = L
	i = n + 4
	j = l - 1
	goto w
x:
	af = az
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 18074624 {
		bg = af
		goto C
	}
	aA = *(*int32)(unsafe.Add(a, uint32(af+52)))
	if aA != 0 {
		af = aA
		goto aj
	}
	aB = aA
	goto y
z:
	m.StepsLeft = b - 1
	Fn4019(m, ae, 18074624)
	a = m.M
	b = m.StepsLeft
	bf = 1
	cv = m.G1
	if cv == bf {
		p = aB
		q = ad
		r = e
		s = ae
		t = c
		u = d
		v = f
		w = i
		x = j
		y = bf
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bh = e + 20
	if ad&1 == 0 {
		goto ak
	}
	aC = bh
al:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	N = c + 4
b:
	cz = *(*int32)(unsafe.Add(a, uint32(N)))
	bj = aC + 16
	cA = *(*int32)(unsafe.Add(a, uint32(bj)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+12)))
	ag = bj
	ah = cz
	ai = aC
	H = cB
	goto E
ak:
	cy = *(*int32)(unsafe.Add(a, uint32(bh)))
	aC = cy
	goto al
d:
	switch c {
	case 0:
		N = 18725124
		goto b
	default:
	case 2:
		goto am
	case 6:
		goto an
	}
	if c&1 != 0 {
		goto ao
	}
	bi = 18726620
ap:
	N = bi
	goto b
an:
	N = 18725120
	goto b
am:
	N = 18725116
	goto b
ao:
	bi = 18725052
	goto ap
F:
	bk = 0
	cD = m.G1
	if cD == 2 {
		goto aq
	}
	aE = ah
	aj = H
	bl = bk
ar:
	cL = m.G1
	if cL != 0 {
		goto as
	}
	ak = 0
at:
	cM = m.G1
	cN = m.G1
	if cN == 2 {
		goto au
	}
	bm = bk
av:
	if base.B2i32(cM == 0)|base.B2i32(bm == 0) != 0 {
		goto aw
	}
	al = aj
ax:
	cW = m.G1
	if cW == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c7 = m.G1
	if c7 == 1 {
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
	C = bq
	goto G
az:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = bn
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aE
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = ak
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 12
	bq = 0
	goto e
aq:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 12
	cH = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(aD)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aE = cI
	aj = cJ
	bl = cK
	goto ar
as:
	ak = bl
	goto at
au:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	bm = cT
	goto av
aw:
	bn = 0
	m.StepsLeft = b - 1
	cU = Fn8618(m, aE, aj, bn)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto az
	}
	al = cU
	goto ax
ay:
	if al == 0 {
		aF = ak
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(al+8)))
	if bo == 0 {
		aF = ak
		goto f
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	if cX&15 != 7 {
		goto aA
	}
	bp = 0
aB:
	aF = bp
f:
	bq = aF
	goto e
aA:
	bp = al
	goto aB
H:
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)))
	am = base.B2i32(C != c9)
	goto I
J:
	if am != 0 {
		bx = am
		ap = ai
		goto O
	}
	if d != 2 {
		goto aC
	}
	br = 0
aD:
	*(*int32)(unsafe.Add(a, uint32(f+80))) = br
	db = *(*int32)(unsafe.Add(a, uint32(C+12)))
	dc = m.G0
	bs = 16
	aH = dc - bs
	m.G0 = aH
	bt = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bt
	dd = *(*int32)(unsafe.Add(a, uint32(bt+8)))
	m.StepsLeft = b - 1
	de = Fn8587(m, dd)
	a = m.M
	b = m.StepsLeft
	m.G0 = aH + bs
	O = db
	an = base.B2i32(de != 0)
	goto K
aC:
	br = d
	goto aD
L:
	dg = m.G1
	if dg == 2 {
		goto aE
	}
	ao = f
	aI = c
	aJ = O
	aK = j
	aL = i
	aM = C
	aN = an
aF:
	ds = m.G1
	dt = m.G1
	if dt == 2 {
		goto aG
	}
	bu = 0
aH:
	if base.B2i32(ds == 0)|base.B2i32(bu == 0) != 0 {
		goto aI
	}
	bv = ao
aJ:
	dC = m.G1
	if dC == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dM = m.G1
	if dM == 1 {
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
	aO = bw
	goto M
aE:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 28
	dk = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(D)))
	dm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(D)+8))
	do = *(*int32)(unsafe.Add(a, uint32(D)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(D)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(D)+20))
	dr = *(*int32)(unsafe.Add(a, uint32(D)+24))
	ao = dl
	aI = dm
	aJ = dn
	aK = do
	aL = dp
	aM = dq
	aN = dr
	goto aF
aL:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ao
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = aN
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 28
	bw = 0
	goto g
aG:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	bu = dz
	goto aH
aI:
	m.StepsLeft = b - 1
	dA = Fn8643(m, ao, aI, aJ, aK, aL, aM, aN)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aL
	}
	bv = dA
	goto aJ
aK:
	bw = bv
	goto g
P:
	aq = o + 12
	P = o + 8
	I = o + 4
	goto Q
R:
	m.StepsLeft = b - 1
	Fn6511(m, ap, c, aq, P, I, o, 0)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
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
	goto S
T:
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	dS = m.G0
	by = 16
	aP = dS - by
	m.G0 = aP
	bz = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = bz
	dT = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	m.StepsLeft = b - 1
	bA = Fn8587(m, dT)
	a = m.M
	b = m.StepsLeft
	m.G0 = aP + by
	if d != 2 {
		goto aM
	}
	bB = 0
aN:
	*(*int32)(unsafe.Add(a, uint32(f+80))) = bB
	dU = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if dU == 0 {
		bK = bA
		bL = P
		bM = ar
		bN = I
		bO = c
		bP = d
		bQ = f
		bR = i
		bS = j
		goto af
	}
	dV = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	as = base.B2i32(bA != 0)
	at = dV
	au = ar
	goto U
aM:
	bB = d
	goto aN
V:
	dX = m.G1
	if dX == 2 {
		goto aO
	}
	av = f
	aQ = c
	aR = at
	aS = j
	aT = i
	aU = au
	aV = as
aP:
	d9 = m.G1
	ea = m.G1
	if ea == 2 {
		goto aQ
	}
	bC = 0
aR:
	if base.B2i32(d9 == 0)|base.B2i32(bC == 0) != 0 {
		goto aS
	}
	bD = av
aT:
	ej = m.G1
	if ej == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	et = m.G1
	if et == 1 {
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
	bF = bE
	goto W
aO:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 28
	d1 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(F)))
	d3 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	d7 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	d8 = *(*int32)(unsafe.Add(a, uint32(F)+24))
	av = d2
	aQ = d3
	aR = d4
	aS = d5
	aT = d6
	aU = d7
	aV = d8
	goto aP
aV:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(G))) = av
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = aV
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 28
	bE = 0
	goto h
aQ:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bC = eg
	goto aR
aS:
	m.StepsLeft = b - 1
	eh = Fn8643(m, av, aQ, aR, aS, aT, aU, aV)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto aV
	}
	bD = eh
	goto aT
aU:
	bE = bD
	goto h
X:
	m.G0 = o + 16
	m.StepsLeft = b
	return aW
Z:
	bJ = 1
	m.StepsLeft = b - 1
	Fn8601(m, aw, bJ, -1)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == bJ {
		p = aw
		q = aX
		r = aY
		s = aZ
		t = a0
		u = a1
		v = a2
		w = a3
		x = a4
		y = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn4020(m, J, 16892237)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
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
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn4013(m, 16955806, 0)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		p = bK
		q = bL
		r = bM
		s = bN
		t = bO
		u = bP
		v = bQ
		w = bR
		x = bS
		y = 8
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ci, cj, ck, cl, cm, t, cn, co, cp, cq, cr, x, c, aX, al int32
	var am, cs, ct, cu, cv, cw, cx, cy, d, cz, cA, aY, e, cB, aZ, H int32
	var cC, cD, cE, cF, cG, an, cH, cI, cJ, I, a0, a1, cK, cL, cM, cN int32
	var cO, cP, cQ, a2, cR, cS, J, ao, K, cT, a3, a4, cU, cV, cW, cX int32
	var cY, cZ, c0, c1, c2, ap, c3, c4, c5, c6, c7, c8, aq, a5, a6, c9 int32
	var da, ar, f, g, db, a7, dc, dd, de, df, dg, dh, L, di, dj, dk int32
	var dl, N, as, at, a8, dm, dn, do, dp, dq, dr, ds, a9, dt, du, au int32
	var dv, ba, dw, dx, dy, dz, dA, O, dB, dC, dD, dE, P, av, aw, ax int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, bb, bc, dN, dO, bd, dP, dQ, dR int32
	var dS, dT, dU, dV, Q, dW, dX, dY, be, dZ, bf, d0, d1, d2, d3, d4 int32
	var d5, d6, R, d7, d8, d9, bg, bh, ea, ay, eb, A, ec, S, bi, bj int32
	var bk, T, U, ed, az, ee, ef, eg, eh, ei, bl, ej, ek, bm, bn, el int32
	var em, en, eo, ep, eq, er, bo, es, et, aA, bp, eu, aB, aC, ev, bq int32
	var ew, ex, ey, ez, eA, eB, eC, eD, br, eE, eF, eG, eH, eI, V, aD int32
	var eJ, bs, eK, eL, B, bt, eM, C, eN, bu, eO, eP, eQ, eR, eS, aE int32
	var eT, eU, eV, W, aF, bv, eW, eX, eY, eZ, e0, e1, e2, bw, e3, e4 int32
	var bx, y, e5, by, bz, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, aG int32
	var fg, fh, fi, fj, fk, fl, bA, fm, fn, fo, fp, fq, D, fr, fs, X int32
	var bB, ft, fu, fv, fw, fx, fy, fz, aH, fA, fB, u, bC, fC, aI, E int32
	var fD, bD, fE, fF, fG, fH, bE, fI, fJ, bF, fK, fL, fM, fN, fO, fP int32
	var F, fQ, fR, fS, fT, Y, Z, fU, aa, fV, fW, fX, fY, fZ, aJ, f0 int32
	var f1, f2, ab, bG, bH, f3, f4, f5, f6, f7, f8, f9, bI, ga, gb, ac int32
	var aK, ad, gc, bJ, bK, gd, ge, gf, gg, gh, gi, gj, gk, gl, aL, gm int32
	var gn, gp, gq, gr, ae, bL, gs, gt, bM, gu, gv, gw, gx, gy, aM, gz int32
	var bN, gA, gB, gC, gD, gE, gF, gG, bO, gH, bP, gI, af, gJ, bQ, bR int32
	var gK, gL, h, gM, bS, bT, bU, gN, bV, gO, gP, gQ, gR, gS, gT, gU int32
	var aN, gV, gW, gX, aO, gY, bW, bX, gZ, k, l, n, o, p, g0, g1 int32
	var g2, g3, g4, g5, v, g6, g7, g8 int32
	var bY, g9, ha, aP, i, hb, bZ, b0, j, hc, hd, b1, aQ, aR, he, hf int64
	var hg, b2, aS, b3, hh, ag, hi, hj, hk, G, ah, hl, ai, aT, b4, b5 int64
	var aU, b6, hm, b7, hn, b8, aV, b9, ca, cb, cc, aj, ho, cd, ce, aW int64
	var cf, ak, hp, hq, w, cg, ch, q, r, s int64
	_, _, _ = cU, fH, gd
	z = 0
	bY = 0
	ci = m.G1
	if ci == 2 {
		goto l
	}
	x = l0
	c = l1
	aX = l2
	al = z
	am = z
	aP = bY
	i = bY
m:
	cs = m.G1
	if cs == 2 {
		goto n
	}
	d = z
o:
	cz = m.G1
	if cz == 0 {
		goto p
	}
	e = aX
q:
	cB = m.G1
	aZ = 0
	if base.B2i32(cB == aZ)|base.B2i32(d == aZ) != 0 {
		goto r
	}
	j = aP
s:
	c7 = m.G1
	if c7 == 0 {
		goto t
	}
	f = al
	g = am
u:
	db = m.G1
	a7 = 0
	if f&base.B2i32(db == a7) == a7 {
		goto v
	}
	A = x
w:
	ec = m.G1
	if ec == 0 {
		goto x
	}
	T = A
	U = c
y:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
A:
	eI = m.G1
	if eI == 0 {
		Y = T
		Z = U
		aj = i
		goto c
	}
	V = T
	aD = U
B:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
D:
	eL = m.G1
	if eL == 0 {
		goto E
	}
	B = V
	bt = aD
F:
	eM = m.G1
	if eM != 0 {
		goto G
	}
	C = e + 16
H:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
J:
	fk = m.G1
	if fk == 0 {
		goto K
	}
	aQ = i
L:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(d == 5) != 0 {
		goto M
	}
N:
	Y = B
	Z = C
	aj = aQ
c:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(d == 6) != 0 {
		goto O
	}
	aW = aj
P:
	gr = m.G1
	if gr == 0 {
		goto Q
	}
	ae = Y
	ak = j
R:
	bL = 1
	gs = m.G1
	if gs|ae == 0 {
		bX = base.I32_wrap_i64(ak)<<(uint(bL)%32) | bL
		goto S
	}
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(d == 7) != 0 {
		goto T
	}
	bW = ae
U:
	bX = bW
S:
	gZ = m.G1
	if gZ == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 36
	cm = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(t)))
	co = *(*int32)(unsafe.Add(a, uint32(t)+8))
	g9 = *(*int64)(unsafe.Add(a, uint32(t)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ha = *(*int64)(unsafe.Add(a, uint32(t)+24))
	cq = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cr = *(*int32)(unsafe.Add(a, uint32(t)+4))
	x = cn
	c = cr
	aX = co
	al = cp
	am = cq
	aP = g9
	i = ha
	goto m
a:
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = p
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 4
	g5 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = o
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 36
	m.StepsLeft = b
	return 0
n:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	d = cy
	goto o
p:
	cA = m.G0
	aY = cA - 32
	m.G0 = aY
	e = aY
	goto q
r:
	H = 0
	cC = m.G1
	if cC == 2 {
		goto W
	}
	I = H
	a0 = H
	a1 = H
X:
	cK = m.G1
	if cK == 2 {
		goto Y
	}
	a2 = H
Z:
	cR = m.G1
	if cR == 0 {
		goto aa
	}
	ao = a0
	K = a1
ab:
	cT = m.G1
	a3 = 0
	if base.B2i32(cT == a3)|base.B2i32(a2 == a3) != 0 {
		goto ac
	}
ad:
	cW = m.G1
	if cW == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c6 = m.G1
	if c6 == 1 {
		k = x
		l = c
		n = al
		o = am
		r = aP
		s = i
		p = 0
		goto a
	}
	j = b0
	goto s
W:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 12
	cG = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(an)))
	cI = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	I = cH
	a0 = cJ
	a1 = cI
	goto X
af:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = a4
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = I
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 12
	b0 = 0
	goto d
Y:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	a2 = cQ
	goto Z
aa:
	cS = m.G0
	J = cS - 16
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 0
	ao = J + 8
	K = J
	goto ab
ac:
	a4 = 0
	m.StepsLeft = b - 1
	cU = Fn9710(m, a4, 1000000000, ao)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto af
	}
	goto ad
ae:
	hb = *(*int64)(unsafe.Add(a, uint32(K)+8))
	bZ = base.I64_div_u_s(hb, int64(1000000000))
	if I != 0 {
		goto ag
	}
ah:
	m.G0 = K + 16
	b0 = bZ
	goto d
ag:
	*(*int64)(unsafe.Add(a, uint32(I))) = bZ
	goto ah
t:
	c8 = m.G0
	aq = c8 - 16
	m.G0 = aq
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+28)))
	c9 = *(*int32)(unsafe.Add(a, uint32(a6+248)))
	if c9 == 0 {
		goto ai
	}
	ar = 2
aj:
	m.G0 = aq + 16
	f = base.B2i32(ar == 2)
	g = ar
	goto u
ai:
	da = *(*int32)(unsafe.Add(a, uint32(a6+244)))
	ar = da
	goto aj
v:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(d == 1) != 0 {
		goto ak
	}
	ay = x
al:
	eb = m.G1
	if eb == 0 {
		Y = ay
		Z = c
		aj = i
		goto c
	}
	A = ay
	goto w
ak:
	dd = m.G1
	if dd == 2 {
		goto am
	}
	N = g
	as = x
	at = c
	a8 = z
an:
	dm = m.G1
	if dm == 2 {
		goto ao
	}
	a9 = z
ap:
	dt = m.G1
	if dt == 0 {
		goto aq
	}
	au = a8
ar:
	dv = m.G1
	ba = 0
	if base.B2i32(dv == ba)|base.B2i32(a9 == ba) != 0 {
		goto as
	}
	bf = N
at:
	d0 = m.G1
	if d0 == 0 {
		bg = bf
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bh = 1
	ea = m.G1
	if ea == bh {
		k = x
		l = c
		n = f
		o = g
		r = j
		s = i
		p = bh
		goto a
	}
	ay = bg
	goto al
am:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 16
	dh = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(L)))
	dj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = di
	as = dj
	at = dk
	a8 = dl
	goto an
au:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(R))) = N
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = au
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	bg = 0
	goto e
ao:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	a9 = ds
	goto ap
aq:
	du = *(*int32)(unsafe.Add(a, _consts[89]))
	au = du
	goto ar
as:
	dw = m.G1
	if dw == 2 {
		goto av
	}
	P = N
	av = au
	aw = as
	ax = at
aw:
	dF = m.G1
	dG = m.G1
	if dG == 2 {
		goto ax
	}
	bb = 0
ay:
	if base.B2i32(dF == 0)|base.B2i32(bb == 0) != 0 {
		goto az
	}
	bd = P
aA:
	dP = m.G1
	if dP == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dZ = m.G1
	if dZ == 1 {
		goto au
	}
	bf = be
	goto at
av:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 16
	dA = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(O)))
	dC = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = dB
	av = dC
	aw = dD
	ax = dE
	goto aw
aC:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = 0
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ax
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 16
	be = 0
	goto f
ax:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	bb = dM
	goto ay
az:
	bc = 1
	m.StepsLeft = b - 1
	dN = Fn8649(m, P, av, aw, ax, bc)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == bc {
		goto aC
	}
	bd = dN
	goto aA
aB:
	be = bd
	goto f
x:
	switch A {
	case 0:
		bj = A
		bk = c
	case 1:
		goto aD
	default:
		V = A
		aD = c
		goto B
	}
aE:
	T = bj
	U = bk
	goto y
aD:
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = base.B2i32(S != 2)
	if S != 2 {
		B = S
		bt = bi
		goto F
	}
	bj = S
	bk = bi
	goto aE
z:
	az = 0
	ee = m.G1
	if ee == 2 {
		goto aF
	}
	bm = az
	bn = az
aG:
	el = m.G1
	if el == 2 {
		goto aH
	}
	bo = az
aI:
	es = m.G1
	if es == 0 {
		goto aJ
	}
	aB = bm
	aC = bn
aK:
	ev = m.G1
	bq = 0
	if base.B2i32(ev == bq)|base.B2i32(bo == bq) != 0 {
		goto aL
	}
aM:
	ex = m.G1
	if ex == 0 {
		goto aN
	}
g:
	eH = m.G1
	if eH == 1 {
		k = T
		l = U
		n = f
		o = g
		r = j
		s = i
		p = 2
		goto a
	}
	goto A
aF:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 8
	ei = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(bl)))
	ek = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bm = ej
	bn = ek
	goto aG
aO:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = 0
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(br))) = aB
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = aC
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 8
	goto g
aH:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bo = er
	goto aI
aJ:
	et = m.G0
	aA = et - 16
	m.G0 = aA
	bp = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = bp
	eu = *(*int32)(unsafe.Add(a, uint32(bp+28)))
	aB = aA
	aC = eu
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn8084(m, aC, 2)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto aO
	}
	goto aM
aN:
	m.G0 = aB + 16
	goto g
C:
	bs = 1
	m.StepsLeft = b - 1
	Fn8601(m, V, 0, bs)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == bs {
		k = V
		l = aD
		n = f
		o = g
		r = j
		s = i
		p = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	C = bt
	goto H
I:
	bu = 0
	eO = m.G1
	if eO == 2 {
		goto aP
	}
	W = C
	aF = B
	bv = bu
aQ:
	eW = m.G1
	if eW == 2 {
		goto aR
	}
	bw = bu
aS:
	e3 = m.G1
	if e3 == 0 {
		goto aT
	}
	y = bv
aU:
	e5 = m.G1
	by = 0
	if base.B2i32(e5 == by)|base.B2i32(bw == by) != 0 {
		goto aV
	}
aW:
	e7 = m.G1
	if e7 == 0 {
		goto aX
	}
h:
	fj = m.G1
	if fj == 1 {
		k = B
		l = C
		n = f
		o = g
		r = j
		s = i
		p = 4
		goto a
	}
	goto J
aP:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 12
	eS = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(aE)))
	eU = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	eV = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	W = eT
	aF = eU
	bv = eV
	goto aQ
aY:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = 0
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = W
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = y
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 12
	goto h
aR:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	bw = e2
	goto aS
aT:
	e4 = m.G0
	bx = e4 - 16
	m.G0 = bx
	y = bx
	goto aU
aV:
	bz = 1
	m.StepsLeft = b - 1
	Fn8228(m, y, aF, bz)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == bz {
		goto aY
	}
	goto aW
aX:
	e8 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hc = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(W))) = hc
	e9 = base.I32_div_s(e8, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = base.I64_extend_i32_s(e9)
	m.G0 = y + 16
	goto h
K:
	hd = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = hd
	b1 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = b1
	aQ = b1
	goto L
M:
	bA = 0
	aR = 0
	fm = m.G1
	if fm == 2 {
		goto aZ
	}
	X = e
	bB = bA
	b2 = aR
	aS = aR
	b3 = aR
a0:
	ft = m.G1
	if ft == 2 {
		goto a1
	}
	aH = bA
a2:
	fA = m.G1
	if fA == 0 {
		goto a3
	}
	aI = X
	E = bB
	G = b2
	ah = b3
a4:
	fD = m.G1
	bD = 0
	if base.B2i32(fD == bD)|base.B2i32(aH == bD) != 0 {
		goto a5
	}
	ai = aS
a6:
	fF = m.G1
	if fF == 0 {
		goto a7
	}
	aV = G
	b9 = ah
a8:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(aH == 1) != 0 {
		goto a9
	}
ba:
	fJ = m.G1
	if fJ == 0 {
		goto bb
	}
i:
	fT = m.G1
	if fT == 1 {
		k = B
		l = C
		n = f
		o = g
		r = j
		s = aQ
		p = 5
		goto a
	}
	goto N
aZ:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 32
	fq = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(D)))
	fs = *(*int32)(unsafe.Add(a, uint32(D)+4))
	he = *(*int64)(unsafe.Add(a, uint32(D)+8))
	hf = *(*int64)(unsafe.Add(a, uint32(D)+16))
	hg = *(*int64)(unsafe.Add(a, uint32(D)+24))
	X = fr
	bB = fs
	b2 = he
	aS = hg
	b3 = hf
	goto a0
j:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = bF
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aI
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = E
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = ca
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = cc
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = cb
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 32
	goto i
a1:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	aH = fz
	goto a2
a3:
	fB = m.G0
	u = fB - 48
	m.G0 = u
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = bC
	hh = *(*int64)(unsafe.Add(a, uint32(X)))
	ag = 0
	m.StepsLeft = b - 1
	Fn9861(m, u+16, hh, ag, 1000000000, ag)
	a = m.M
	b = m.StepsLeft
	hi = *(*int64)(unsafe.Add(a, uint32(X)+8))
	m.StepsLeft = b - 1
	Fn9861(m, u, hi, ag, 1000, ag)
	a = m.M
	b = m.StepsLeft
	hj = *(*int64)(unsafe.Add(a, uint32(u)))
	hk = *(*int64)(unsafe.Add(a, uint32(u)+16))
	fC = *(*int32)(unsafe.Add(a, uint32(bC+28)))
	aI = fC
	E = u
	G = hk
	ah = hj
	goto a4
a5:
	m.StepsLeft = b - 1
	hl = Fn8053(m)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		ca = G
		cb = aS
		cc = ah
		bF = 0
		goto j
	}
	ai = hl
	goto a6
a7:
	aT = G + ah
	if uint64(aT) < uint64(G) {
		goto bc
	}
	b4 = aT
bd:
	b5 = ai + b4
	aU = -1
	if uint64(b5) < uint64(ai) {
		goto be
	}
	b6 = b5
bf:
	hm = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if hm != 0 {
		goto bg
	}
	b7 = b6
bh:
	hn = *(*int64)(unsafe.Add(a, uint32(E)+24))
	if hn != 0 {
		goto bi
	}
	b8 = b7
bj:
	aV = b8
	b9 = aT
	goto a8
bc:
	b4 = -1
	goto bd
be:
	b6 = aU
	goto bf
bg:
	b7 = aU
	goto bh
bi:
	b8 = aU
	goto bj
a9:
	m.StepsLeft = b - 1
	fH = Fn8086(m, aI, aV, 2)
	a = m.M
	b = m.StepsLeft
	bE = 1
	fI = m.G1
	if fI == bE {
		ca = aV
		cb = ai
		cc = b9
		bF = bE
		goto j
	}
	goto ba
bb:
	m.G0 = E + 48
	goto i
O:
	aa = 0
	fV = m.G1
	if fV == 2 {
		goto bk
	}
	ab = aa
	bG = aa
	bH = aa
bl:
	f3 = m.G1
	if f3 == 2 {
		goto bm
	}
	bI = aa
bn:
	ga = m.G1
	if ga == 0 {
		goto bo
	}
	aK = bG
	ad = bH
bp:
	gc = m.G1
	bJ = 0
	if base.B2i32(gc == bJ)|base.B2i32(bI == bJ) != 0 {
		goto bq
	}
br:
	gf = m.G1
	if gf == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	gq = m.G1
	if gq == 1 {
		k = Y
		l = Z
		n = f
		o = g
		r = j
		s = aj
		p = 6
		goto a
	}
	aW = ce
	goto P
bk:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 12
	fZ = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	f2 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	ab = f0
	bG = f2
	bH = f1
	goto bl
bt:
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = bK
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk + 4
	gl = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ab
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aK
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp + 12
	ce = 0
	goto k
bm:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	bI = f9
	goto bn
bo:
	gb = m.G0
	ac = gb - 16
	m.G0 = ac
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = 0
	aK = ac + 8
	ad = ac
	goto bp
bq:
	bK = 0
	m.StepsLeft = b - 1
	gd = Fn9710(m, bK, 1000000000, aK)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		goto bt
	}
	goto br
bs:
	ho = *(*int64)(unsafe.Add(a, uint32(ad)+8))
	cd = base.I64_div_u_s(ho, int64(1000000000))
	if ab != 0 {
		goto bu
	}
bv:
	m.G0 = ad + 16
	ce = cd
	goto k
bu:
	*(*int64)(unsafe.Add(a, uint32(ab))) = cd
	goto bv
Q:
	cf = aW - j
	ae = base.B2i32(2147483647 < uint64(cf+1073741824))
	ak = cf
	goto R
T:
	bM = 0
	gu = m.G1
	if gu == 2 {
		goto bw
	}
	w = ak
	bN = bM
	cg = 0
bx:
	gA = m.G1
	if gA == 2 {
		goto by
	}
	bO = bM
bz:
	gH = m.G1
	if gH == 0 {
		goto bA
	}
	af = bN
	q = cg
bB:
	gJ = m.G1
	bQ = 0
	if base.B2i32(gJ == bQ)|base.B2i32(bO == bQ) != 0 {
		goto bC
	}
	h = af
bD:
	gM = m.G1
	if gM == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	gY = m.G1
	if gY == 1 {
		k = ae
		l = Z
		n = f
		o = g
		r = ak
		s = aW
		p = 7
		goto a
	}
	bW = aO
	goto U
bw:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 20
	gy = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(gy)))
	hp = *(*int64)(unsafe.Add(a, uint32(aM)))
	hq = *(*int64)(unsafe.Add(a, uint32(aM)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	w = hp
	bN = gz
	cg = hq
	goto bx
bF:
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = 0
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 4
	gU = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int64)(unsafe.Add(a, uint32(aN))) = w
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = af
	*(*int64)(unsafe.Add(a, uint32(aN)+12)) = q
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 20
	aO = 0
	goto b
by:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 4
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	bO = gG
	goto bz
bA:
	if !(uint64(w+1073741824) <= 2147483647) {
		ch = w >> 63
		gI = *(*int32)(unsafe.Add(a, _consts[48]))
		af = gI
		q = ch ^ w - ch
		goto bB
	}
	bP = 1
	aO = base.I32_wrap_i64(w)<<(uint(bP)%32) | bP
	goto b
bC:
	bR = 1
	m.StepsLeft = b - 1
	gK = Fn3252(m, af, 2, bR)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == bR {
		goto bF
	}
	h = gK
	goto bD
bE:
	bS = *(*int32)(unsafe.Add(a, uint32(h)))
	if bS&16384 != 0 {
		goto bG
	}
	gN = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int64)(unsafe.Add(a, uint32(gN))) = q
	if 4294967296 <= uint64(q) {
		goto bH
	}
	bV = base.B2i32(base.I32_wrap_i64(q) != 0)
bI:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bV
bJ:
	if w < 0 {
		goto bK
	}
bL:
	aO = h
	goto b
bG:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = q
	if base.I32_wrap_i64(q) != 0 {
		goto bM
	}
	bT = 0
bN:
	if 4294967296 <= uint64(q) {
		goto bO
	}
	bU = bT
bP:
	*(*int32)(unsafe.Add(a, uint32(h))) = bS&-16744449 | bU
	goto bJ
bM:
	bT = 32768
	goto bN
bO:
	bU = 65536
	goto bP
bH:
	bV = 2
	goto bI
bK:
	gO = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = gO & -8193
	goto bL
V:
	m.G0 = e + 32
	m.StepsLeft = b
	return bX
}
func Fn6746(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c6, c7, c8, c9, da, e, db, dc, dd, de, df, dg, dh, di, dj int32
	var dk, dl, d, i, bD, bE, aL, aM, bF, bG, aN, aO, bH, dm, dn, do int32
	var dp, dq, dr, ds, F, dt, du, aP, bI, dv, dw, dx, aQ, bJ, aR, X int32
	var f, o, bK, dy, r, c, bL, bM, bN, aS, dz, bO, bP, Y, aT, dA int32
	var dB, dC, Z, s, G, aa, dD, bQ, dE, dF, bR, dG, p, dH, bS, bT int32
	var bU, aU, bV, ab, ac, bW, bX, bY, bZ, b0, aV, aW, aX, j, H, I int32
	var dI, dJ, dK, dL, ad, J, K, dM, dN, b1, dO, aY, dP, ae, dQ, aZ int32
	var a0, dR, dS, dT, af, L, t, dU, dV, ag, dW, N, dX, dY, dZ, d0 int32
	var d1, u, d2, d3, d4, d5, d6, d7, a1, a2, b2, b3, a3, a4, d8, d9 int32
	var ea, eb, ec, ed, ee, a5, ef, eg, O, eh, ah, ai, aj, ak, ei, b4 int32
	var ej, ek, a6, el, a7, em, a8, b5, b6, a9, P, en, b7, k, b8, b9 int32
	var ca, eo, ba, cb, cc, bb, ep, Q, al, am, bc, eq, bd, be, an, ao int32
	var er, cd, es, et, bf, bg, eu, ev, ew, ex, ce, cf, cg, ch, ci, cj int32
	var ey, ez, eA, eB, eC, eD, v, eE, eF, eG, eH, q, eI, bh, eJ, eK int32
	var eL, ck, eM, eN, eO, l, w, cl, cm, ap, aq, R, bi, S, cn, co int32
	var ar, as, bj, cp, cq, cr, cs, ct, x, y, z, A, B, C, eP, bk int32
	var cu, cv, eQ, eR, cw, eS, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG int32
	var eT, bl, cH, cI, cJ, cK, bm, cL, cM, cN, eU, T, eV, eW, eX, eY int32
	var eZ, D, e0, e1, e2, e3, e4, e5, bn, bo, cO, cP, bp, bq, e6, e7 int32
	var e8, e9, fa, fb, fc, br, fd, fe, U, ff, at, au, av, aw, fg, cQ int32
	var fh, fi, bs, fj, bt, fk, bu, cR, cS, bv, V, fl, cT, n, cU, cV int32
	var cW, fm, bw, cX, cY, bx, fn, W, ax, ay, by, fo, bz, bA, az, aA int32
	var fp, cZ, fq, fr, bB, bC, fs, ft, fu, fv, c0, c1, c2, c3, c4, c5 int32
	var fw, fx, fy, fz, fA, fB, E, fC, fD, fE, fF, fG, aB, aC, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, fH, fI, fJ, fK, fL, fM, g, fN, fO, fP int32
	h = 0
	c6 = m.G1
	if c6 == 2 {
		goto l
	}
	d = l0
	i = l1
	bD = h
	bE = h
	aL = h
	aM = h
	bF = h
	bG = h
	aN = h
	aO = h
	bH = h
m:
	dm = m.G1
	if dm == 2 {
		goto n
	}
	F = h
o:
	dt = m.G1
	if dt == 0 {
		goto p
	}
	aR = bD
	X = bE
	f = bF
	o = bG
	bK = bH
q:
	dy = m.G1
	if dy == 0 {
		goto r
	}
	r = aO
s:
	c = aR
	bL = X
	bM = aL
	bN = aM
	aS = aN
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = m.G1
	if dz == 0 {
		goto u
	}
	Z = bL
	s = bM
	G = bN
	aa = aS
v:
	dD = m.G1
	bQ = 0
	if base.B2i32(dD == bQ)|base.B2i32(F == bQ) != 0 {
		goto w
	}
	bR = Z
x:
	dG = m.G1
	if dG == 0 {
		goto y
	}
	bX = c
	bY = bR
	bZ = G
	b0 = aa
z:
	aV = bX
	aW = bY
	aX = s
	j = bZ
	H = b0
	I = r
c:
	dI = m.G1
	if dI == 0 {
		goto A
	}
	ad = aV
	J = aW
	K = aX
B:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(F == 1) != 0 {
		goto C
	}
	aY = ad
D:
	dP = m.G1
	if dP != 0 {
		goto E
	}
	ae = base.B2i32(aY == 0)
F:
	dQ = m.G1
	if dQ == 0 {
		goto G
	}
	af = ae
	L = J
	t = K
H:
	dU = m.G1
	if dU == 0 {
		goto I
	}
	ag = i
J:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(F == 2) != 0 {
		goto K
	}
L:
	q = ag
M:
	eI = m.G1
	if eI == 0 {
		goto N
	}
	cp = af
	cq = L
	cr = t
	cs = j
	ct = f
O:
	x = q
	y = cp
	z = cq
	A = cr
	B = cs
	C = ct
a:
	eP = m.G1
	if eP == 0 {
		goto P
	}
	cy = d
	cz = y
Q:
	cA = cy
	cB = x
	cC = cz
	cD = z
	cE = A
	cF = B
	cG = C
R:
	eT = m.G1
	if eT == 0 {
		goto S
	}
	bl = cA
	cH = cB
	cI = cC
	cJ = cD
	cK = cE
	bm = cF
	cL = cG
	cM = H
	cN = I
T:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(F == 3) != 0 {
		goto U
	}
V:
	fG = m.G1
	if fG == 0 {
		goto W
	}
	m.StepsLeft = b
	return
l:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 44
	da = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(e)))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+12))
	de = *(*int32)(unsafe.Add(a, uint32(e)+16))
	df = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dg = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+28))
	di = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = db
	i = dl
	bD = dc
	bE = dd
	aL = de
	aM = df
	bF = dg
	bG = dh
	aN = dj
	aO = dk
	bH = di
	goto m
b:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = aK
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = aH
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = bK
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = aI
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aJ
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 44
	m.StepsLeft = b
	return
n:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	F = ds
	goto o
p:
	du = m.G0
	aP = du - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = 0
	bI = *(*int32)(unsafe.Add(a, _consts[0]))
	if bI != 0 {
		goto X
	}
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(d+68)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = bJ
	X = base.B2i32(bJ == aQ)
	f = aQ
	o = aP
	bK = d - -64
	goto q
X:
	dv = *(*int32)(unsafe.Add(a, uint32(bI+28)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv+12)))
	dx = 1
	*(*uint8)(unsafe.Add(a, uint32(dw+320))) = uint8(dx)
	goto Y
r:
	if X != 0 {
		aV = aR
		aW = X
		aX = aL
		j = aM
		H = aN
		I = aO
		goto c
	}
	r = d + 84
	goto s
u:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	bP = 4
	Y = c + bP
	aT = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(bO+bP))) = aT
	*(*int32)(unsafe.Add(a, uint32(aT))) = bO
	dA = base.B2i32(c == 12)
	if c == 12 {
		aV = c
		aW = dA
		aX = Y
		j = aT
		H = aS
		I = r
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	dB = *(*int32)(unsafe.Add(a, uint32(c-8)))
	dC = *(*int32)(unsafe.Add(a, uint32(r)))
	Z = dC
	s = Y
	G = dB
	aa = o + 12
	goto v
w:
	m.StepsLeft = b - 1
	dE = Fn7464(m, Z, G, aa)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		aB = d
		aC = i
		aD = c
		aE = Z
		aF = s
		aG = G
		aH = f
		aI = aa
		aJ = r
		aK = 0
		goto b
	}
	bR = dE
	goto x
y:
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	bS = base.B2i32(dH != 1)
	if bS == 0 {
		goto Z
	}
	aU = bS
aa:
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	bV = p + 4
	ab = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ab
	*(*int32)(unsafe.Add(a, uint32(ab))) = c
	*(*int32)(unsafe.Add(a, uint32(bV))) = c
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	bW = base.B2i32(f != ac)
	if f != ac {
		c = ac
		bL = bW
		bM = s
		bN = ab
		aS = aU
		goto t
	}
	bX = ac
	bY = bW
	bZ = ab
	b0 = aU
	goto z
Z:
	bT = *(*int32)(unsafe.Add(a, uint32(p)))
	bU = base.B2i32(bT == p)
	if bT == p {
		bl = d
		cH = i
		cI = c
		cJ = p
		cK = s
		bm = G
		cL = f
		cM = bU
		cN = r
		goto T
	}
	aU = bU
	goto aa
A:
	dJ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	dK = *(*int32)(unsafe.Add(a, uint32(i)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+84)))
	ad = dL
	J = dJ
	K = o + 8
	goto B
C:
	m.StepsLeft = b - 1
	dN = Fn7464(m, ad, J, K)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	dO = m.G1
	if dO == b1 {
		aB = d
		aC = i
		aD = ad
		aE = J
		aF = K
		aG = j
		aH = f
		aI = H
		aJ = I
		aK = b1
		goto b
	}
	aY = dN
	goto D
E:
	ae = aY
	goto F
G:
	if ae != 0 {
		x = i
		y = ae
		z = J
		A = K
		B = j
		C = f
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a0 = aZ + 8
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	dS = 1
	*(*uint8)(unsafe.Add(a, uint32(a0))) = uint8(dS)
	dT = *(*int32)(unsafe.Add(a, uint32(aZ)))
	af = base.B2i32(dT != aZ)
	L = a0
	t = dR
	goto H
I:
	if af != 0 {
		q = i
		goto M
	}
	dV = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ag = dV
	goto J
K:
	N = 0
	dX = m.G1
	if dX == 2 {
		goto ab
	}
	a1 = d
	a2 = ag
	b2 = N
	b3 = N
	a3 = N
	a4 = N
ac:
	d8 = m.G1
	if d8 == 2 {
		goto ad
	}
	a5 = N
ae:
	ef = m.G1
	if ef == 0 {
		goto af
	}
	ah = a1
	ai = a2
	aj = b2
	ak = b3
ag:
	ei = m.G1
	b4 = 0
	if base.B2i32(ei == b4)|base.B2i32(a5 == b4) != 0 {
		goto ah
	}
	a6 = ah
ai:
	el = m.G1
	if el != 0 {
		goto aj
	}
	a7 = base.B2i32(a6 == 0)
ak:
	em = m.G1
	if em == 0 {
		goto al
	}
	b6 = a7
	a9 = ai
	P = a3
am:
	en = m.G1
	if a9 != 0 {
		goto an
	}
	b7 = 1
ao:
	if b7 != 0 {
		goto ap
	}
aq:
	ew = m.G1
	if ew == 0 {
		goto ar
	}
d:
	ex = m.G1
	if ex == 0 {
		goto as
	}
e:
	eH = m.G1
	if eH == 1 {
		aB = d
		aC = ag
		aD = af
		aE = L
		aF = t
		aG = j
		aH = f
		aI = H
		aJ = I
		aK = 2
		goto b
	}
	goto L
ab:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 24
	d1 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = *(*int32)(unsafe.Add(a, uint32(u)))
	d3 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	d4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d5 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	d6 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	d7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a1 = d2
	a2 = d7
	b2 = d3
	b3 = d4
	a3 = d5
	a4 = d6
	goto ac
f:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = cj
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ce
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cg
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = ch
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = ci
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 24
	goto e
ad:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	a5 = ee
	goto ae
af:
	eg = m.G0
	O = eg - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = a2
	eh = *(*int32)(unsafe.Add(a, uint32(a1+84)))
	ah = eh
	ai = O + 12
	aj = O + 8
	ak = O
	goto ag
ah:
	m.StepsLeft = b - 1
	ej = Fn7475(m, ah, ai, aj)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		ce = ah
		cf = ai
		cg = aj
		ch = a3
		ci = a4
		cj = 0
		goto f
	}
	a6 = ej
	goto ai
aj:
	a7 = a6
	goto ak
al:
	if a7 != 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	b6 = b5
	a9 = base.B2i32(b5 == a8)
	P = a8
	goto am
an:
	b7 = en
	goto ao
ap:
	k = b6
	b8 = a9
	b9 = aj
	ca = a4
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = m.G1
	if eo == 0 {
		goto au
	}
	Q = k
	al = b8
	am = b9
	bc = ca
av:
	eq = m.G1
	if eq == 0 {
		goto aw
	}
	an = am
	ao = bc
ax:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(a5 == 1) != 0 {
		goto ay
	}
az:
	et = m.G1
	if et == 0 {
		goto aA
	}
aB:
	bf = an
	bg = ao
g:
	eu = m.G1
	if eu == 0 {
		goto aC
	}
aD:
	goto aq
au:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	cb = 4
	cc = k + cb
	bb = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(ba+cb))) = bb
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba
	*(*int32)(unsafe.Add(a, uint32(cc))) = k
	*(*int32)(unsafe.Add(a, uint32(k))) = k
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(k+9))))
	Q = ba
	al = k
	am = base.B2i32(ep != 1)
	bc = bb
	goto av
aw:
	if am != 0 {
		bf = am
		bg = bc
		goto g
	}
	bd = al - 4
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	if be == 0 {
		bf = bd
		bg = be
		goto g
	}
	an = bd
	ao = be
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn6628(m, ao)
	a = m.M
	b = m.StepsLeft
	cd = 1
	es = m.G1
	if es == cd {
		ce = Q
		cf = al
		cg = an
		ch = P
		ci = ao
		cj = cd
		goto f
	}
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn4615(m, al-12)
	a = m.M
	b = m.StepsLeft
	ev = base.B2i32(Q != P)
	if Q != P {
		k = Q
		b8 = ev
		b9 = bf
		ca = bg
		goto at
	}
	goto aD
ar:
	m.StepsLeft = b - 1
	Fn4615(m, P)
	a = m.M
	b = m.StepsLeft
	goto d
as:
	m.G0 = ak + 16
	goto e
N:
	bh = *(*int32)(unsafe.Add(a, _consts[0]))
	if bh != 0 {
		goto aE
	}
aF:
	if t&1 != 0 {
		cA = d
		cB = q
		cC = bh
		cD = L
		cE = t
		cF = j
		cG = f
		goto R
	}
	ck = *(*int32)(unsafe.Add(a, _consts[0]))
	if ck != 0 {
		goto aG
	}
aH:
	l = d + 72
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if w == l {
		x = q
		y = w
		z = L
		A = t
		B = j
		C = l
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(w)))
	cm = 4
	ap = *(*int32)(unsafe.Add(a, uint32(w+cm)))
	*(*int32)(unsafe.Add(a, uint32(cl+cm))) = ap
	*(*int32)(unsafe.Add(a, uint32(ap))) = cl
	aq = w - 8
	if aq == 0 {
		x = q
		y = w
		z = aq
		A = ap
		B = j
		C = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = 3
	R = d + 72
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if l == bi {
		x = q
		y = bi
		z = aq
		A = ap
		B = R
		C = l
		goto a
	}
	S = bi
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(S)))
	co = 4
	ar = *(*int32)(unsafe.Add(a, uint32(S+co)))
	*(*int32)(unsafe.Add(a, uint32(cn+co))) = ar
	*(*int32)(unsafe.Add(a, uint32(ar))) = cn
	as = S - 8
	if as == 0 {
		x = q
		y = S
		z = as
		A = ar
		B = R
		C = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 3
	bj = *(*int32)(unsafe.Add(a, uint32(R)))
	if l != bj {
		S = bj
		goto aI
	}
	cp = bj
	cq = as
	cr = ar
	cs = R
	ct = l
	goto O
aE:
	eJ = *(*int32)(unsafe.Add(a, uint32(bh+28)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+12)))
	eL = 0
	*(*uint8)(unsafe.Add(a, uint32(eK+320))) = uint8(eL)
	goto aF
aG:
	eM = *(*int32)(unsafe.Add(a, uint32(ck+28)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM+12)))
	eO = 1
	*(*uint8)(unsafe.Add(a, uint32(eN+320))) = uint8(eO)
	goto aH
P:
	bk = *(*int32)(unsafe.Add(a, _consts[0]))
	cu = 0
	cv = base.B2i32(bk == cu)
	if cv == cu {
		goto aJ
	}
	cx = cv
aK:
	cy = cx
	cz = bk
	goto Q
aJ:
	eQ = *(*int32)(unsafe.Add(a, uint32(bk+28)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ+12)))
	cw = eR + 320
	eS = 0
	*(*uint8)(unsafe.Add(a, uint32(cw))) = uint8(eS)
	cx = cw
	goto aK
S:
	m.G0 = o + 16
	m.StepsLeft = b
	return
U:
	T = 0
	eV = m.G1
	if eV == 2 {
		goto aL
	}
	bn = bl
	bo = bm
	cO = T
	cP = T
	bp = T
	bq = T
aM:
	e6 = m.G1
	if e6 == 2 {
		goto aN
	}
	br = T
aO:
	fd = m.G1
	if fd == 0 {
		goto aP
	}
	at = bn
	au = bo
	av = cO
	aw = cP
aQ:
	fg = m.G1
	cQ = 0
	if base.B2i32(fg == cQ)|base.B2i32(br == cQ) != 0 {
		goto aR
	}
	bs = at
aS:
	fj = m.G1
	if fj != 0 {
		goto aT
	}
	bt = base.B2i32(bs == 0)
aU:
	fk = m.G1
	if fk == 0 {
		goto aV
	}
	cS = bt
	bv = au
	V = bp
aW:
	fl = m.G1
	if bv != 0 {
		goto aX
	}
	cT = 1
aY:
	if cT != 0 {
		goto aZ
	}
a0:
	fu = m.G1
	if fu == 0 {
		goto a1
	}
h:
	fv = m.G1
	if fv == 0 {
		goto a2
	}
i:
	fF = m.G1
	if fF == 1 {
		aB = bl
		aC = cH
		aD = cI
		aE = cJ
		aF = cK
		aG = bm
		aH = cL
		aI = cM
		aJ = cN
		aK = 3
		goto b
	}
	goto V
aL:
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY - 24
	eZ = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e0 = *(*int32)(unsafe.Add(a, uint32(D)))
	e1 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(D)+16))
	e4 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	e5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bn = e0
	bo = e5
	cO = e1
	cP = e2
	bp = e3
	bq = e4
	goto aM
j:
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = c5
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + 4
	fB = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(E))) = c0
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = c1
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = c3
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = c4
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 24
	goto i
aN:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	br = fc
	goto aO
aP:
	fe = m.G0
	U = fe - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bo
	ff = *(*int32)(unsafe.Add(a, uint32(bn+84)))
	at = ff
	au = U + 12
	av = U + 8
	aw = U
	goto aQ
aR:
	m.StepsLeft = b - 1
	fh = Fn7475(m, at, au, av)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		c0 = at
		c1 = au
		c2 = av
		c3 = bp
		c4 = bq
		c5 = 0
		goto j
	}
	bs = fh
	goto aS
aT:
	bt = bs
	goto aU
aV:
	if bt != 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(bu)))
	cS = cR
	bv = base.B2i32(cR == bu)
	V = bu
	goto aW
aX:
	cT = fl
	goto aY
aZ:
	n = cS
	cU = bv
	cV = av
	cW = bq
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = m.G1
	if fm == 0 {
		goto a4
	}
	W = n
	ax = cU
	ay = cV
	by = cW
a5:
	fo = m.G1
	if fo == 0 {
		goto a6
	}
	az = ay
	aA = by
a7:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(br == 1) != 0 {
		goto a8
	}
a9:
	fr = m.G1
	if fr == 0 {
		goto ba
	}
bb:
	bB = az
	bC = aA
k:
	fs = m.G1
	if fs == 0 {
		goto bc
	}
bd:
	goto a0
a4:
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	cX = 4
	cY = n + cX
	bx = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(bw+cX))) = bx
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw
	*(*int32)(unsafe.Add(a, uint32(cY))) = n
	*(*int32)(unsafe.Add(a, uint32(n))) = n
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(n+9))))
	W = bw
	ax = n
	ay = base.B2i32(fn != 1)
	by = bx
	goto a5
a6:
	if ay != 0 {
		bB = ay
		bC = by
		goto k
	}
	bz = ax - 4
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if bA == 0 {
		bB = bz
		bC = bA
		goto k
	}
	az = bz
	aA = bA
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn6628(m, aA)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	fq = m.G1
	if fq == cZ {
		c0 = W
		c1 = ax
		c2 = az
		c3 = V
		c4 = aA
		c5 = cZ
		goto j
	}
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(az))) = 0
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn4615(m, ax-12)
	a = m.M
	b = m.StepsLeft
	ft = base.B2i32(W != V)
	if W != V {
		n = W
		cU = ft
		cV = bB
		cW = bC
		goto a3
	}
	goto bd
a1:
	m.StepsLeft = b - 1
	Fn4615(m, V)
	a = m.M
	b = m.StepsLeft
	goto h
a2:
	m.G0 = aw + 16
	goto i
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6779(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bK, bL, bM, bN, bO, u, bP, bQ, bR, bS, bT, bU, e, d, aX int32
	var N, aY, ar, bV, bW, bX, bY, bZ, b0, b1, f, b2, b3, aZ, b4, D int32
	var c, b5, O, b6, a0, b7, b8, as, b9, E, F, ca, cb, cc, G, at int32
	var au, P, cd, a1, a2, Q, a3, a4, av, R, aw, ce, ax, cf, cg, ch int32
	var ci, cj, S, ck, cl, cm, cn, v, T, a5, a6, co, cp, cq, cr, cs int32
	var ct, cu, H, cv, cw, a7, cx, U, s, cy, a8, cz, a9, cA, cB, ba int32
	var cC, cD, bb, V, cE, cF, bc, cG, W, cH, cI, cJ, cK, z, cL, cM int32
	var cN, cO, X, Y, cP, cQ, cR, cS, cT, cU, Z, cV, cW, cX, bd, be int32
	var cY, bf, I, J, K, cZ, ay, az, aA, c0, c1, c2, bg, bh, q, aB int32
	var c3, c4, w, L, c5, c6, c7, c8, c9, da, aa, db, dc, dd, de, ab int32
	var aC, aD, aE, df, dg, dh, di, dj, dk, dl, dm, bi, bj, dn, do, bk int32
	var dp, dq, dr, ds, dt, du, dv, ac, dw, dx, dy, bl, dz, ad, dA, dB int32
	var dC, g, bm, dD, ae, dE, dF, dG, dH, dI, dJ, dK, dL, dM, af, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, bn, bo, dV, dW, bp, dX, dY, dZ, d0 int32
	var d1, d2, bq, d3, d4, d5, d6, d7, br, d8, bs, t, d9, ea, eb, A int32
	var ec, bt, ed, ag, aF, ee, ef, eg, bu, B, bv, ah, aG, eh, bw, bx int32
	var by, aH, bz, bA, ai, aj, bB, ei, ej, ak, ek, el, em, aI, en, aJ int32
	var bC, al, aK, aL, aM, aN, eo, bD, bE, am, aO, aP, ep, eq, er, an int32
	var ao, es, et, eu, aQ, bF, bG, bH, ap, bI, ev, ew, aR, aS, ex, ey int32
	var ez, h, i, j, k, l, n, o, eA, eB, eC, eD, eE, eF, x, eG int32
	var eH, eI int32
	var eJ, y, aT, aq, r, aU, aV, aW, bJ, p int64
	C = 0
	bK = m.G1
	if bK == 2 {
		goto j
	}
	e = l0
	d = l1
	aX = C
	N = C
	aY = C
	ar = C
	y = 0
k:
	bV = m.G1
	if bV == 2 {
		goto l
	}
	f = C
m:
	b2 = m.G1
	if b2 == 0 {
		goto n
	}
	D = aX
	c = aY
o:
	b5 = m.G1
	if b5 == 0 {
		goto p
	}
	O = ar
q:
	b6 = m.G1
	a0 = 0
	if base.B2i32(b6 == a0)|base.B2i32(f == a0) != 0 {
		goto r
	}
	as = N
s:
	b9 = m.G1
	if b9 == 0 {
		I = D
		J = as
		K = O
		goto e
	}
	E = as
	F = O
t:
	ca = m.G1
	if ca == 0 {
		goto u
	}
	av = D
	R = E
	aw = F
v:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 1) != 0 {
		goto w
	}
	bf = R
x:
	I = av
	J = bf
	K = aw
e:
	cZ = m.G1
	if cZ == 0 {
		goto y
	}
	ay = I
	az = J
	aA = K
	aq = y
z:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	bg = az
B:
	bh = ay
	q = aA
	r = aq
	aB = bg
C:
	c3 = m.G1
	if c3 == 0 {
		goto D
	}
	w = bh
	L = aB
E:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	ad = e
G:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	g = L
I:
	bm = 1
	dD = m.G1
	if dD != 0 {
		goto J
	}
	ae = base.B2i32(g&bm == 0)
K:
	dE = m.G1
	if ae|dE == 0 {
		t = g >> (uint(bm) % 32)
		goto L
	}
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
	bs = ae
N:
	t = bs
L:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 6) != 0 {
		goto O
	}
	A = w
P:
	ec = m.G1
	if ec == 0 {
		goto Q
	}
	ag = t
	aF = d
R:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 7) != 0 {
		goto S
	}
T:
	eg = m.G1
	if eg == 0 {
		goto U
	}
	bu = ag
	B = aF
	bv = A
	ah = g
	aG = q
	aU = r
V:
	eh = m.G1
	if eh == 0 {
		goto W
	}
	bA = bu
	ai = bv
	aj = aG
X:
	bB = bA
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = m.G1
	if ei == 0 {
		goto Z
	}
	ak = bB
aa:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(f == 8) != 0 {
		goto ab
	}
	aI = ak
ac:
	en = m.G1
	if en == 0 {
		goto ad
	}
	bC = aI
ae:
	al = bC
	aK = B
	aL = ai
	aM = ah
	aN = aj
	aV = aU
f:
	eo = m.G1
	if eo == 0 {
		goto af
	}
	bD = al
	bE = aK
	am = aL
	aO = aM
	aP = aN
	aW = aV
ag:
	ep = m.G1
	if ep == 0 {
		goto ah
	}
	an = bD
	ao = bE
ai:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 9) != 0 {
		goto aj
	}
ak:
	eu = m.G1
	if eu == 0 {
		goto al
	}
	aQ = an
	bF = ao
	bG = am
	bH = aO
	ap = c
	bI = aP
	bJ = aW
am:
	ev = m.G1
	if ev == 0 {
		goto an
	}
	aR = aQ
	aS = bF
ao:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(f == 10) != 0 {
		goto ap
	}
aq:
	ez = m.G1
	if ez == 0 {
		goto ar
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
	u = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(u)+20))
	eJ = *(*int64)(unsafe.Add(a, uint32(u)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = bP
	d = bU
	aX = bQ
	N = bR
	aY = bS
	ar = bT
	y = eJ
	goto k
a:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = o
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = n
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = p
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 32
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
	f = b1
	goto m
n:
	b3 = m.G0
	aZ = b3 - 48
	m.G0 = aZ
	b4 = *(*int32)(unsafe.Add(a, _consts[90]))
	D = base.B2i32(b4 != e)
	c = aZ
	goto o
p:
	if D != 0 {
		E = N
		F = ar
		goto t
	}
	O = 18076100
	goto q
r:
	m.StepsLeft = b - 1
	b7 = Fn6773(m)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		h = e
		i = d
		j = D
		k = N
		l = c
		n = O
		p = y
		o = 0
		goto a
	}
	as = b7
	goto s
u:
	if e == 0 {
		P = E
		goto d
	}
	if e&3 != 0 {
		P = E
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if cb&31 != 12 {
		P = E
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(e+16)))
	G = cc & -2
	at = G
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if at == 18076036 {
		goto at
	}
	au = *(*int32)(unsafe.Add(a, uint32(at+52)))
	if au != 0 {
		at = au
		goto as
	}
	P = au
d:
	aT = base.I64_extend_i32_u(d) + 1
	cd = base.B2i32(1073741822 < uint32(d))
	if 1073741822 < uint32(d) {
		ay = cd
		az = P
		aA = F
		aq = aT
		goto z
	}
	a1 = 1
	a2 = base.I32_wrap_i64(aT) << (uint(a1) % 32)
	bh = a2
	q = F
	r = aT
	aB = a2 | a1
	goto C
at:
	Q = *(*int32)(unsafe.Add(a, uint32(e+20)))
	if Q == 0 {
		bD = e
		bE = d
		am = G
		aO = Q
		aP = F
		aW = y
		goto ag
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(G+56)))
	a4 = base.B2i32(G != 18076136)
	if G != 18076136 {
		I = a4
		J = Q
		K = a3
		goto e
	}
	av = a4
	R = Q
	aw = a3
	goto v
w:
	ax = 0
	cf = m.G1
	if cf == 2 {
		goto au
	}
	v = R
	T = e
	a5 = ax
	a6 = ax
av:
	co = m.G1
	if co == 2 {
		goto aw
	}
	H = ax
ax:
	cv = m.G1
	if cv == 0 {
		goto ay
	}
	U = a5
	s = a6
az:
	cy = m.G1
	if U != 0 {
		goto aA
	}
	a8 = 1
aB:
	if a8 == 0 {
		goto b
	}
	cz = m.G1
	a9 = 0
	if base.B2i32(cz == a9)|base.B2i32(H == a9) != 0 {
		goto aC
	}
	ba = U
aD:
	cC = m.G1
	if cC == 0 {
		goto aE
	}
	V = ba
aF:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(H == 1) != 0 {
		goto aG
	}
	W = V
aH:
	cH = m.G1
	if cH == 0 {
		goto aI
	}
aJ:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(H == 2) != 0 {
		goto aK
	}
	z = W
aL:
	cL = m.G1
	if cL == 0 {
		goto aM
	}
aN:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(H == 3) != 0 {
		goto aO
	}
b:
	cO = m.G1
	if cO == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	be = 1
	cY = m.G1
	if cY == be {
		h = e
		i = d
		j = av
		k = R
		l = c
		n = aw
		p = y
		o = be
		goto a
	}
	bf = bd
	goto x
au:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(S)))
	cl = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cn = *(*int32)(unsafe.Add(a, uint32(S)+4))
	v = ck
	T = cn
	a5 = cl
	a6 = cm
	goto av
c:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = Y
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = v
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = s
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 16
	bd = 0
	goto g
aw:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	H = cu
	goto ax
ay:
	cw = m.G0
	a7 = cw - 32
	m.G0 = a7
	cx = *(*int32)(unsafe.Add(a, uint32(v+2500)))
	U = cx
	s = a7
	goto az
aA:
	a8 = cy
	goto aB
aC:
	m.StepsLeft = b - 1
	cA = Fn6775(m, s, 16, v)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		X = U
		Y = 0
		goto c
	}
	ba = cA
	goto aD
aE:
	cD = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if uint32(cD) <= 1 {
		goto aQ
	}
	bb = 4
aR:
	V = bb
	goto aF
aQ:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = 1
	bb = 5
	goto aR
aG:
	m.StepsLeft = b - 1
	cF = Fn3274(m, s, V, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	bc = 1
	cG = m.G1
	if cG == bc {
		X = V
		Y = bc
		goto c
	}
	W = cF
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn9829(m, s, 16)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	m.StepsLeft = b - 1
	cJ = Fn6776(m, 18076100, v, W)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		X = W
		Y = 2
		goto c
	}
	z = cJ
	goto aL
aM:
	*(*int32)(unsafe.Add(a, uint32(v))) = z
	if T == 0 {
		goto b
	}
	if z == 0 {
		goto b
	}
	if z&3 != 0 {
		goto b
	}
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn4467(m, T, z)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		X = z
		Y = 3
		goto c
	}
	goto b
aP:
	m.G0 = s + 32
	bd = v
	goto g
y:
	if d != 0 {
		bu = e
		B = d
		bv = I
		ah = J
		aG = K
		aU = y
		goto V
	}
	al = 0
	aK = d
	aL = I
	aM = J
	aN = K
	aV = y
	goto f
A:
	m.StepsLeft = b - 1
	c1 = Fn3288(m, aq)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		h = e
		i = d
		j = ay
		k = az
		l = c
		n = aA
		p = aq
		o = 2
		goto a
	}
	bg = c1
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aB
	c4 = *(*int32)(unsafe.Add(a, _consts[91]))
	w = c + 44
	L = c4
	goto E
F:
	c6 = m.G1
	if c6 == 2 {
		goto aS
	}
	ab = e
	aC = L
	aD = 1
	aE = w
aT:
	df = m.G1
	dg = m.G1
	if dg == 2 {
		goto aU
	}
	bi = 0
aV:
	if base.B2i32(df == 0)|base.B2i32(bi == 0) != 0 {
		goto aW
	}
	bk = ab
aX:
	dp = m.G1
	if dp == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dz = m.G1
	if dz == 1 {
		h = e
		i = d
		j = w
		k = L
		l = c
		n = q
		p = r
		o = 3
		goto a
	}
	ad = bl
	goto G
aS:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 16
	da = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(aa)))
	dc = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	de = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ab = db
	aC = dc
	aD = dd
	aE = de
	goto aT
aZ:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bj
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aE
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 16
	bl = 0
	goto h
aU:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bi = dm
	goto aV
aW:
	bj = 0
	m.StepsLeft = b - 1
	dn = Fn8649(m, ab, aC, aD, aE, bj)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aZ
	}
	bk = dn
	goto aX
aY:
	bl = bk
	goto h
H:
	m.StepsLeft = b - 1
	dB = Fn6098(m, ad)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		h = ad
		i = d
		j = w
		k = L
		l = c
		n = q
		p = r
		o = 4
		goto a
	}
	g = dB
	goto I
J:
	ae = ad
	goto K
M:
	dG = m.G1
	if dG == 2 {
		goto a0
	}
	af = g
a1:
	dN = m.G1
	dO = m.G1
	if dO == 2 {
		goto a2
	}
	bn = 0
a3:
	if base.B2i32(dN == 0)|base.B2i32(bn == 0) != 0 {
		goto a4
	}
	bp = af
a5:
	dX = m.G1
	if dX == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d8 = m.G1
	if d8 == 1 {
		h = ae
		i = d
		j = w
		k = g
		l = c
		n = q
		p = r
		o = 5
		goto a
	}
	bs = br
	goto N
a0:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	af = dM
	goto a1
a7:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bo
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	bq = 4
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + bq
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = af
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + bq
	br = 0
	goto i
a2:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	bn = dU
	goto a3
a4:
	bo = 0
	m.StepsLeft = b - 1
	dV = Fn5926(m, af, bo)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto a7
	}
	bp = dV
	goto a5
a6:
	br = bp
	goto i
O:
	m.StepsLeft = b - 1
	ea = Fn5881(m, g)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		h = t
		i = d
		j = w
		k = g
		l = c
		n = q
		p = r
		o = 6
		goto a
	}
	A = ea
	goto P
Q:
	if A != 0 {
		aQ = t
		bF = d
		bG = A
		bH = g
		ap = c
		bI = q
		bJ = r
		goto am
	}
	bt = base.B2i32(uint32(t) <= uint32(d))
	if uint32(t) <= uint32(d) {
		al = t
		aK = bt
		aL = A
		aM = g
		aN = q
		aV = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	ed = *(*int32)(unsafe.Add(a, _consts[92]))
	ag = ed
	aF = bt
	goto R
S:
	m.StepsLeft = b - 1
	Fn3993(m, ag, 16894453, c)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		h = ag
		i = aF
		j = A
		k = g
		l = c
		n = q
		p = r
		o = 7
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bw = B | int32(uint32(B)>>1)
	bx = bw | int32(uint32(bw)>>2)
	by = bx | int32(uint32(bx)>>4)
	aH = by | int32(uint32(by)>>8)
	bz = 16
	bA = aH
	ai = aH | int32(uint32(aH)>>(uint(bz)%32))
	aj = aG + bz
	goto X
Z:
	ej = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = ej
	goto aa
ab:
	m.StepsLeft = b - 1
	el = m.T0[ak].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		h = ak
		i = B
		j = ai
		k = ah
		l = c
		n = aj
		p = aU
		o = 8
		goto a
	}
	aI = el
	goto ac
ad:
	aJ = aI & ai
	if uint32(B) < uint32(aJ) {
		bB = aJ
		goto Y
	}
	bC = aJ
	goto ae
af:
	m.G0 = c + 48
	m.StepsLeft = b
	return al
ah:
	eq = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eq
	er = *(*int32)(unsafe.Add(a, _consts[7]))
	an = c + 32
	ao = er
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3993(m, ao, 16816607, an)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		h = an
		i = ao
		j = am
		k = aO
		l = c
		n = aP
		p = aW
		o = 9
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = aQ
	ew = *(*int32)(unsafe.Add(a, _consts[92]))
	aR = ap + 16
	aS = ew
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn3993(m, aS, 16894356, aR)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		h = aR
		i = aS
		j = bG
		k = bH
		l = ap
		n = bI
		p = bJ
		o = 10
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6792(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, bE, bF, bG, bH, bI, A, bJ, bK, bL, bM, bN, bO, d, c, P int32
	var B, ah, u, bP, bQ, bR, bS, bT, bU, bV, f, bW, aM, Q, bX, bY int32
	var bZ, b0, b1, R, b2, b3, b4, b5, q, C, I, aN, b6, b7, b8, b9 int32
	var ca, cb, cc, ai, cd, D, ce, cf, aO, aP, aQ, S, T, cg, aj, aR int32
	var ch, aS, ci, cj, ck, aT, cl, aU, U, V, cm, cn, ak, co, aV, cp int32
	var cq, aW, aX, aY, aZ, cr, cs, ct, cu, cv, cw, W, cx, cy, cz, a0 int32
	var cA, e, cB, cC, cD, cE, cF, cG, cH, cI, v, cJ, cK, cL, cM, cN int32
	var cO, cP, al, cQ, a1, cR, a2, cS, a3, cT, cU, cV, a4, cW, cX, a5 int32
	var cY, cZ, c0, c1, c2, a6, c3, c4, c5, c6, c7, a7, c8, c9, E, da int32
	var X, Y, db, Z, a8, am, dc, a9, dd, ba, de, bb, df, bc, bd, dg int32
	var be, dh, aa, w, r, s, di, J, dj, dk, dl, dm, dn, g, do, dp int32
	var dq, dr, ds, dt, du, dv, dw, K, an, ao, ap, aq, ar, bf, as, at int32
	var dx, dy, dz, dA, dB, dC, dD, au, dE, dF, av, t, dG, bg, dH, dI int32
	var aw, dJ, bh, bi, x, bj, ax, ay, az, dK, dL, aA, aB, aC, ab, aD int32
	var aE, dM, dN, bk, dO, bl, dP, bm, bn, bo, bp, dQ, dR, dS, dT, dU int32
	var dV, h, dW, dX, dY, bq, dZ, br, d0, ac, d1, d2, d3, d4, d5, d6 int32
	var d7, d8, d9, ad, ea, eb, ec, ed, ee, ef, eg, eh, bs, bt, ei, ej int32
	var bu, ek, el, em, en, eo, ep, bv, eq, er, es, et, eu, bw, ev, bx int32
	var F, ew, aF, by, aG, ae, ex, ey, ez, y, eA, af, eB, eC, eD, eE int32
	var G, L, N, O, eF, eG, eH, aH, aI, aJ, aK, eI, eJ, ag, eK, eL int32
	var eM, bz, bA, bB, bC, bD, eN, eO, aL, eP, eQ, eR, i, j, k, l int32
	var n, o, p, eS, eT, eU, eV, eW, eX, H, eY, eZ, e0 int32
	z = 0
	bE = m.G1
	if bE == 2 {
		goto p
	}
	d = l0
	c = l1
	P = z
	B = z
	ah = z
	u = z
q:
	bP = m.G1
	if bP == 2 {
		goto r
	}
	f = z
s:
	bW = m.G1
	aM = 0
	if base.B2i32(bW == aM)|base.B2i32(f == aM) != 0 {
		goto t
	}
	e = ah
u:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	c9 = m.G1
	if c9 != 0 {
		goto x
	}
	E = base.B2i32(c == 0)
y:
	da = m.G1
	if da == 0 {
		goto z
	}
	aa = c
	w = E
	r = B
	s = u
A:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	br = aa
C:
	d0 = m.G1
	if d0 != 0 {
		goto D
	}
	ac = base.B2i32(r&1 == 0)
E:
	d1 = m.G1
	if ac|d1 != 0 {
		goto F
	}
	F = r >> 1
G:
	ew = m.G1
	if ew == 0 {
		goto H
	}
	aG = F
	ae = r
I:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
	y = aG
K:
	eA = m.G1
	if eA == 0 {
		goto L
	}
	af = w
M:
	eB = m.G1
	if eB == 0 {
		goto N
	}
O:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
c:
	eE = m.G1
	if eE == 0 {
		goto Q
	}
	G = y
	L = af
	N = ae
	O = s
d:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(f == 6) != 0 {
		goto R
	}
S:
	eH = m.G1
	if eH == 0 {
		goto T
	}
	aH = G
	aI = L
	aJ = N
	aK = O
U:
	eI = m.G1
	if eI == 0 {
		goto V
	}
	ag = d
W:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
Y:
	eM = m.G1
	if eM == 0 {
		goto Z
	}
	bz = ag
	bA = aH
	bB = aI
	bC = aJ
	bD = aK
aa:
	eN = m.G1
	if eN == 0 {
		goto ab
	}
	aL = bz
ac:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(f == 8) != 0 {
		goto ad
	}
ae:
	eR = m.G1
	if eR == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 24
	bI = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	bK = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(A)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(A)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(A)+4))
	d = bJ
	c = bO
	P = bK
	B = bL
	ah = bM
	u = bN
	goto q
a:
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = p
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 4
	eX = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = o
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 24
	m.StepsLeft = b
	return 0
r:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	f = bV
	goto s
t:
	Q = 0
	bX = m.G1
	if bX == 2 {
		goto ag
	}
	q = d
	C = 18076136
	I = Q
	aN = Q
ah:
	b6 = m.G1
	if b6 == 2 {
		goto ai
	}
	ai = Q
aj:
	cd = m.G1
	if cd != 0 {
		goto ak
	}
	D = base.B2i32(q == 0)
al:
	ce = m.G1
	if ce == 0 {
		goto am
	}
	aQ = Q
	S = I
	T = D
an:
	cg = m.G1
	if cg == 0 {
		goto ao
	}
ap:
	ch = m.G1
	aS = 0
	if base.B2i32(ch == aS)|base.B2i32(ai == aS) != 0 {
		goto aq
	}
ar:
	cj = m.G1
	if cj == 0 {
		goto as
	}
at:
	ck = m.G1
	if ck == 0 {
		goto au
	}
	U = S
	V = T
e:
	cm = m.G1
	if cm == 0 {
		goto av
	}
	ak = C
aw:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(ai == 1) != 0 {
		goto ax
	}
ay:
	cq = m.G1
	if cq == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cA = m.G1
	if cA == 1 {
		i = d
		j = c
		k = P
		l = B
		n = ah
		o = u
		p = 0
		goto a
	}
	e = a0
	goto u
ag:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 16
	b1 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	b3 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	q = b2
	C = b3
	I = b5
	aN = b4
	goto ah
g:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = aZ
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(W))) = q
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aX
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	a0 = 0
	goto f
ai:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	ai = cc
	goto aj
ak:
	D = aN
	goto al
am:
	if D != 0 {
		U = I
		V = D
		goto e
	}
	if q&3 != 0 {
		U = I
		V = D
		goto e
	}
	cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if cf&31 != 12 {
		U = I
		V = D
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q+16)))
	aP = aO & -2
	aQ = aP
	S = aO
	T = aP
	goto an
ao:
	aj = aQ
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == aj {
		goto at
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aj+52)))
	if aR != 0 {
		aj = aR
		goto aA
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4019(m, T, C)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		aW = C
		aX = S
		aY = T
		aZ = 0
		goto g
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	aT = q + 20
	if S&1 != 0 {
		goto aB
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = cl
aC:
	a0 = aU
	goto f
aB:
	aU = aT
	goto aC
av:
	cn = *(*int32)(unsafe.Add(a, uint32(C)))
	ak = cn
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4020(m, q, ak)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cp = m.G1
	if cp == aV {
		aW = ak
		aX = U
		aY = V
		aZ = aV
		goto g
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	cC = m.G1
	if cC == 2 {
		goto aD
	}
	v = d
aE:
	cJ = m.G1
	if cJ == 2 {
		goto aF
	}
	al = z
aG:
	cQ = m.G1
	if cQ != 0 {
		goto aH
	}
	a1 = base.B2i32(v == 0)
aI:
	cR = m.G1
	if cR == 0 {
		goto aJ
	}
aK:
	cS = m.G1
	a3 = 0
	if base.B2i32(cS == a3)|base.B2i32(al == a3) != 0 {
		goto aL
	}
b:
	cU = m.G1
	if cU == 0 {
		goto h
	}
aM:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(al == 1) != 0 {
		goto aN
	}
aO:
	cX = m.G1
	if cX == 0 {
		goto aP
	}
h:
	a7 = 1
	c8 = m.G1
	if c8 == a7 {
		i = d
		j = c
		k = P
		l = B
		n = e
		o = u
		p = a7
		goto a
	}
	goto w
aD:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	v = cI
	goto aE
i:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = a5
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + a6
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = v
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + a6
	goto h
aF:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	al = cP
	goto aG
aH:
	a1 = c
	goto aI
aJ:
	if a1 != 0 {
		goto b
	}
	if v&3 != 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a2&2048 != 0 {
		goto aM
	}
	if a2&16415 != 16389 {
		goto b
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn7564(m, v)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		a5 = 0
		goto i
	}
	goto b
aN:
	m.StepsLeft = b - 1
	Fn4103(m, v)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cW = m.G1
	if cW == a4 {
		a5 = a4
		goto i
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	E = P
	goto y
z:
	if E != 0 {
		G = c
		L = E
		N = B
		O = u
		goto d
	}
	if c&3 != 0 {
		G = c
		L = E
		N = B
		O = u
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if X&31 != 7 {
		G = c
		L = E
		N = X
		O = u
		goto d
	}
	Y = X & 8192
	if Y != 0 {
		goto aQ
	}
	db = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Z = db
aR:
	a8 = 3
	am = 1
	switch Z - am {
	case 0:
		bc = Z
		bd = a8
		goto j
	case 1:
		ba = am
		goto k
	case 2:
		goto aS
	default:
		aH = c
		aI = Z
		aJ = a8
		aK = am
		goto U
	}
aQ:
	Z = int32(uint32(X)>>15) & 127
	goto aR
j:
	if Y != 0 {
		goto aT
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c+20)))
	be = dg
aU:
	dh = *(*int32)(unsafe.Add(a, uint32(be)))
	aa = dh
	w = bc
	r = bd
	s = e + 4
	goto A
k:
	if Y != 0 {
		goto aV
	}
	de = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bb = de
aW:
	df = *(*int32)(unsafe.Add(a, uint32(bb+4)))
	bc = ba
	bd = df
	goto j
aS:
	if Y != 0 {
		goto aX
	}
	dc = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a9 = dc
aY:
	dd = *(*int32)(unsafe.Add(a, uint32(a9+8)))
	ba = dd
	goto k
aX:
	a9 = c + 12
	goto aY
aV:
	bb = c + 12
	goto aW
aT:
	be = c + 12
	goto aU
B:
	J = 0
	dj = m.G1
	if dj == 2 {
		goto aZ
	}
	K = aa
	an = s
	ao = 624
	ap = 4
	aq = J
	ar = 66
	bf = J
	as = J
	at = J
a0:
	dx = m.G1
	if dx == 2 {
		goto a1
	}
	au = J
a2:
	dE = m.G1
	if dE == 0 {
		goto a3
	}
	t = bf
a4:
	dG = m.G1
	bg = 0
	if base.B2i32(dG == bg)|base.B2i32(au == bg) != 0 {
		goto a5
	}
	aw = K
a6:
	dJ = m.G1
	if dJ == 0 {
		goto a7
	}
	ab = aw
	aD = as
	aE = at
a8:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(au == 1) != 0 {
		goto a9
	}
	bl = ab
ba:
	dP = m.G1
	if dP == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dZ = m.G1
	if dZ == 1 {
		i = d
		j = aa
		k = w
		l = r
		n = e
		o = s
		p = 2
		goto a
	}
	br = bq
	goto C
aZ:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 36
	dn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(g)))
	dp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	dr = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(g)+20))
	dt = *(*int32)(unsafe.Add(a, uint32(g)+24))
	du = *(*int32)(unsafe.Add(a, uint32(g)+28))
	dv = *(*int32)(unsafe.Add(a, uint32(g)+32))
	dw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = do
	an = dw
	ao = dp
	ap = dq
	aq = dr
	ar = ds
	bf = dt
	as = du
	at = dv
	goto a0
m:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bp
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bn
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bo
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 36
	bq = 0
	goto l
a1:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	au = dD
	goto a2
a3:
	dF = m.G0
	av = dF - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = K
	t = av
	goto a4
a5:
	m.StepsLeft = b - 1
	dH = Fn6098(m, K)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		bm = K
		bn = as
		bo = at
		bp = 0
		goto m
	}
	aw = dH
	goto a6
a7:
	bh = t + 12
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(bh))) = aw
	bi = 1
	x = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if x&bi != 0 {
		goto bc
	}
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if ay&8192 != 0 {
		goto bd
	}
	az = -1
be:
	if ay&16384 == 0 {
		goto bf
	}
	aA = int32(uint32(ay)>>15) & 511
	aB = az
	aC = x + 12
n:
	ab = aC
	aD = aA
	aE = aB
	goto a8
bc:
	bj = 1
	ax = x >> 31
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = x>>(uint(bj)%32) ^ ax - ax
	aA = bi
	aB = ax | bj
	aC = t + 8
	goto n
bd:
	az = 1
	goto be
bf:
	dK = *(*int32)(unsafe.Add(a, uint32(x+12)))
	dL = *(*int32)(unsafe.Add(a, uint32(x+16)))
	aA = dK
	aB = az
	aC = dL
	goto n
a9:
	m.StepsLeft = b - 1
	dN = Fn3272(m, aE, ab, aD, an, ao, ap, aq, ar)
	a = m.M
	b = m.StepsLeft
	bk = 1
	dO = m.G1
	if dO == bk {
		bm = ab
		bn = aD
		bo = aE
		bp = bk
		goto m
	}
	bl = dN
	goto ba
bb:
	m.G0 = t + 16
	bq = bl
	goto l
D:
	ac = br
	goto E
F:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 3) != 0 {
		goto bg
	}
	bx = ac
bh:
	F = bx
	goto G
bg:
	d3 = m.G1
	if d3 == 2 {
		goto bi
	}
	ad = r
bj:
	ea = m.G1
	eb = m.G1
	if eb == 2 {
		goto bk
	}
	bs = 0
bl:
	if base.B2i32(ea == 0)|base.B2i32(bs == 0) != 0 {
		goto bm
	}
	bu = ad
bn:
	ek = m.G1
	if ek == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ev = m.G1
	if ev == 1 {
		i = d
		j = ac
		k = w
		l = r
		n = e
		o = s
		p = 3
		goto a
	}
	bx = bw
	goto bh
bi:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ad = d9
	goto bj
bp:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bt
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bv = 4
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + bv
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = ad
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + bv
	bw = 0
	goto o
bk:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bs = eh
	goto bl
bm:
	bt = 0
	m.StepsLeft = b - 1
	ei = Fn5926(m, ad, bt)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		goto bp
	}
	bu = ei
	goto bn
bo:
	bw = bu
	goto o
H:
	if uint32(F-625) < 4294966672 {
		bz = d
		bA = F
		bB = w
		bC = r
		bD = s
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e+2504))) = F
	aF = e + 2500
	by = aF - F<<2 + 4
	*(*int32)(unsafe.Add(a, uint32(aF))) = by
	aG = by
	ae = aF
	goto I
J:
	m.StepsLeft = b - 1
	ey = Fn6098(m, w)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		i = d
		j = aG
		k = w
		l = ae
		n = e
		o = s
		p = 4
		goto a
	}
	y = ey
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	af = base.B2i32(y == 0)
	goto M
N:
	if af != 0 {
		goto c
	}
	if y&3 != 0 {
		goto c
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn4467(m, d, y)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		i = d
		j = y
		k = af
		l = ae
		n = e
		o = s
		p = 5
		goto a
	}
	goto c
Q:
	m.StepsLeft = b
	return d
R:
	m.StepsLeft = b - 1
	Fn3996(m, G, 7)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		i = d
		j = G
		k = L
		l = N
		n = e
		o = O
		p = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	eJ = *(*int32)(unsafe.Add(a, _consts[7]))
	ag = eJ
	goto W
X:
	m.StepsLeft = b - 1
	Fn3993(m, ag, 16910027, 0)
	a = m.M
	b = m.StepsLeft
	eL = m.G1
	if eL == 1 {
		i = ag
		j = aH
		k = aI
		l = aJ
		n = e
		o = aK
		p = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	eO = *(*int32)(unsafe.Add(a, _consts[7]))
	aL = eO
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3993(m, aL, 16867569, 0)
	a = m.M
	b = m.StepsLeft
	eQ = m.G1
	if eQ == 1 {
		i = aL
		j = bA
		k = bB
		l = bC
		n = e
		o = bD
		p = 8
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7065(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, d, v, j, h, e, w, k, x, l, R, n, S, T, U, V int32
	var y, z, W, X, Y, A, Z, B, aa, C, o, ab, i, f, D, p int32
	var E, q, ac, r, ad, ae, af, ag, F, G, ah, ai, aj, H, ak, I int32
	var al, s, am, an, ao, ap, J, K, aq, ar, as, L, at, N, c, O int32
	var au, t, av, P, u, aw, ax, ay, az, aA, Q, aB int32
	g = l0
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v != 6 {
		goto n
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if an != 1 {
		goto f
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	if ao&4 != 0 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if as == 0 {
		goto f
	}
	L = d + 24
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	N = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	if d == N {
		goto k
	}
	c = d
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 <= uint32(O-8) {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+4)))
	m.StepsLeft = b - 1
	Fn7158(m, av)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn9849(m, c)
	a = m.M
	b = m.StepsLeft
	if P != 0 {
		c = P
		goto p
	}
k:
	goto e
f:
	g = d + 24
	goto e
b:
	m.StepsLeft = b
	return
r:
	Q = d + 8
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if aB != 0 {
		g = Q
		goto e
	}
	goto b
n:
	switch v - 5 {
	case 0:
	default:
		goto b
	case 2:
		goto r
	case 3, 4:
		goto s
	}
	o = d + 8
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	i = o
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if D != 6 {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ae != 1 {
		goto h
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	if af&4 != 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if aj == 0 {
		goto h
	}
	H = f + 24
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	m.StepsLeft = b - 1
	Fn7158(m, f)
	a = m.M
	b = m.StepsLeft
	goto g
s:
	j = d
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = j + 4
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w != 6 {
		goto w
	}
	T = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if T != 1 {
		goto j
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	if U&4 != 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if Y == 0 {
		goto j
	}
	A = e + 24
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	m.StepsLeft = b - 1
	Fn7158(m, e)
	a = m.M
	b = m.StepsLeft
	goto i
l:
	C = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if C != 0 {
		j = C
		goto v
	}
	goto b
j:
	h = e + 24
	goto i
c:
	goto l
y:
	B = e + 8
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if aa != 0 {
		h = B
		goto i
	}
	goto c
w:
	switch w - 5 {
	case 0:
	default:
		goto c
	case 2:
		goto y
	case 3, 4:
		goto z
	}
	l = e + 8
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn7065(m, l, l1, l2)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if R == n {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S != 5 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn7167(m, e, n)
	a = m.M
	b = m.StepsLeft
	goto l
z:
	k = e
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn7065(m, k+4, l1, l2)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if x != 0 {
		k = x
		goto A
	}
	goto c
x:
	V = *(*int32)(unsafe.Add(a, uint32(l2)))
	y = V + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = y
	z = e + 12
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(l1+W<<2))) = y
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(z))) = X
	goto j
m:
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if ab == s {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if am != 5 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn7167(m, d, s)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
h:
	i = f + 24
	goto g
d:
	goto m
B:
	I = f + 8
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	if al != 0 {
		i = I
		goto g
	}
	goto d
t:
	switch D - 5 {
	case 0:
	default:
		goto d
	case 2:
		goto B
	case 3, 4:
		goto C
	}
	q = f + 8
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn7065(m, q, l1, l2)
	a = m.M
	b = m.StepsLeft
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if ac == r {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if ad != 5 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn7167(m, f, r)
	a = m.M
	b = m.StepsLeft
	goto m
C:
	p = f
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn7065(m, p+4, l1, l2)
	a = m.M
	b = m.StepsLeft
	E = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if E != 0 {
		p = E
		goto D
	}
	goto d
u:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = ag + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = F
	G = f + 12
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(l1+ah<<2))) = F
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	goto h
o:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = ap + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	K = d + 12
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(l1+aq<<2))) = J
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ar
	goto f
a:
	m.StepsLeft = b - 1
	Fn9849(m, c)
	a = m.M
	b = m.StepsLeft
	goto k
E:
	aA = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn7158(m, aA)
	a = m.M
	b = m.StepsLeft
	goto a
F:
	az = *(*int32)(unsafe.Add(a, uint32(c+36)))
	m.StepsLeft = b - 1
	Fn9849(m, az)
	a = m.M
	b = m.StepsLeft
	goto a
G:
	ay = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.StepsLeft = b - 1
	Fn7158(m, ay)
	a = m.M
	b = m.StepsLeft
	goto a
H:
	ax = *(*int32)(unsafe.Add(a, uint32(c+8)))
	m.StepsLeft = b - 1
	Fn7158(m, ax)
	a = m.M
	b = m.StepsLeft
	goto a
I:
	u = *(*int32)(unsafe.Add(a, uint32(c+40)))
	if u == 0 {
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = b - 1
	Fn9849(m, aw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9849(m, u)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	switch O {
	case 0:
	case 1:
		goto I
	default:
		goto a
	case 4:
		goto F
	case 5:
		goto H
	case 6:
		goto G
	case 7:
		goto E
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if au == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if t == 0 {
		goto a
	}
	if t == c+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9849(m, t)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn7672(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bK, bL, bM, bN, bO, i, bP, bQ, bR, bS, bT, bU, bV, bW, c int32
	var aQ, aj, ak, G, H, I, w, bX, bY, bZ, b0, b1, b2, b3, f, b4 int32
	var al, aR, aS, b5, b6, am, an, J, b7, aT, ao, b8, aU, ap, b9, ca int32
	var cb, cc, cd, aV, ce, cf, aW, aX, cg, ch, ci, cj, ck, cl, cm, aY int32
	var cn, co, K, cp, aq, aZ, cq, cr, ar, as, L, cs, a0, ct, cu, at int32
	var cv, a1, cw, cx, a2, N, cy, cz, cA, cB, cC, cD, cE, a3, cF, cG int32
	var cH, au, cI, O, cJ, cK, a4, a5, P, Q, cL, a6, cM, cN, a7, cO int32
	var a8, R, cP, a9, ba, cQ, cR, S, av, bb, cS, bc, cT, T, d, x int32
	var g, z, e, cU, U, cV, bd, be, V, W, cW, bf, cX, cY, cZ, bg int32
	var X, c0, bh, bi, c1, c2, aw, c3, c4, c5, bj, Y, Z, aa, c6, c7 int32
	var c8, ax, c9, da, bk, bl, ab, bm, bn, db, bo, dc, bp, bq, br, ay int32
	var az, aA, bs, dd, aB, de, ac, df, ad, dg, bt, ae, dh, aC, A, bu int32
	var bv, bw, bx, aD, by, bz, bA, aE, bB, bC, di, B, aF, dj, aG, j int32
	var dk, dl, dm, dn, do, dp, aH, dq, dr, ds, af, aI, aJ, dt, du, dv int32
	var dw, dx, dy, dz, dA, bD, dB, dC, bE, dD, dE, dF, dG, dH, dI, dJ int32
	var aK, dK, dL, dM, bF, dN, aL, dO, y, C, D, bG, k, aM, dP, bH int32
	var aN, dQ, dR, dS, E, dT, dU, ag, dV, dW, dX, ah, dY, dZ, ai, aO int32
	var d0, bI, d1, d2, aP, d3, bJ, F, d4, l, n, o, p, q, r, s int32
	var t, u, d5, d6, d7, d8, d9, ea, v, eb, ec, ed int32
	h = 0
	bK = m.G1
	if bK == 2 {
		goto k
	}
	c = l0
	aQ = h
	aj = h
	ak = h
	G = h
	H = h
	I = h
	w = h
l:
	bX = m.G1
	if bX == 2 {
		goto m
	}
	f = h
n:
	b4 = m.G1
	if b4 == 0 {
		goto o
	}
	J = aQ
p:
	b7 = m.G1
	if J != 0 {
		goto q
	}
	aT = 1
r:
	ao = 0
	b8 = m.G1
	if base.B2i32(b8 == ao)|base.B2i32(f == ao) != 0 {
		goto s
	}
	aU = ao
t:
	if aU != 0 {
		goto u
	}
	O = J
v:
	cJ = m.G1
	if cJ == 0 {
		goto w
	}
	P = aj
	Q = ak
x:
	cL = m.G1
	if Q != 0 {
		goto y
	}
	a6 = 1
z:
	if a6 != 0 {
		goto A
	}
	R = P
B:
	cP = m.G1
	if cP == 0 {
		goto C
	}
	T = O
	d = R
	x = Q
	g = G
	z = H
	e = I
D:
	cU = m.G1
	if cU == 0 {
		goto E
	}
	U = T
F:
	cV = m.G1
	if cV == 0 {
		goto G
	}
	V = U
	W = z
H:
	cW = m.G1
	if W != 0 {
		goto I
	}
	bf = 1
J:
	if bf != 0 {
		goto K
	}
	X = V
L:
	c0 = m.G1
	if c0 == 0 {
		goto M
	}
	Y = X
	Z = x
	aa = W
N:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	ax = Y
P:
	c9 = m.G1
	if c9 == 0 {
		goto Q
	}
	bl = Z
R:
	ab = ax
	bm = bl
	bn = aa
S:
	db = m.G1
	if db == 0 {
		goto T
	}
	bp = c
	bq = w
U:
	br = bp
	ay = ab
	az = bm
	aA = bn
	bs = bq
V:
	dd = m.G1
	if dd == 0 {
		goto W
	}
	aG = br
	j = bs
X:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
	aL = aG
Z:
	dO = m.G1
	if dO == 0 {
		goto aa
	}
	y = aL
	C = az
	D = aA
ab:
	bG = ay
	k = d
	aM = g
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dP = m.G1
	if dP == 0 {
		goto ad
	}
	aN = bG
ae:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 5) != 0 {
		goto af
	}
	E = aN
ag:
	dT = m.G1
	if dT == 0 {
		goto ah
	}
	ag = aM
ai:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 6) != 0 {
		goto aj
	}
	ah = ag
ak:
	dY = m.G1
	if dY == 0 {
		goto al
	}
	ai = E
	aO = k
am:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(f == 7) != 0 {
		goto an
	}
	aP = ai
ao:
	d3 = m.G1
	if aP != 0 {
		goto ap
	}
	bJ = 1
aq:
	if bJ == 0 {
		bG = aP
		k = aO
		aM = ah
		goto ac
	}
	F = j
b:
	d4 = m.G1
	if d4 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 32
	bO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = bP
	aQ = bW
	aj = bQ
	ak = bR
	G = bT
	H = bS
	I = bU
	w = bV
	goto l
a:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = u
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = t
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 32
	m.StepsLeft = b
	return 0
m:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	f = b3
	goto n
o:
	al = *(*int32)(unsafe.Add(a, _consts[93]))
	if al != 0 {
		an = al
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, _consts[94]))
	if aR < 0 {
		an = al
		goto g
	}
	aS = aR & 16777215
	b5 = *(*int32)(unsafe.Add(a, _consts[83]))
	if aS < b5 {
		goto as
	}
	am = 0
at:
	*(*int32)(unsafe.Add(a, _consts[93])) = am
	an = am
g:
	J = an
	goto p
as:
	b6 = *(*int32)(unsafe.Add(a, uint32(aS<<4)+uint32(_consts[84])))
	am = b6
	goto at
q:
	aT = b7
	goto r
s:
	aU = aT
	goto t
u:
	ap = 0
	b9 = m.G1
	if b9 == 2 {
		goto au
	}
	aW = ap
	aX = ap
av:
	cg = m.G1
	if cg == 2 {
		goto aw
	}
	aY = ap
ax:
	cn = m.G1
	if cn == 0 {
		goto ay
	}
	K = aX
az:
	cp = m.G1
	if cp == 0 {
		goto aA
	}
	as = aW
	L = K
aB:
	cs = m.G1
	a0 = 0
	if base.B2i32(cs == a0)|base.B2i32(aY == a0) != 0 {
		goto aC
	}
	at = as
aD:
	cv = m.G1
	if cv == 0 {
		goto aE
	}
	a2 = L
aF:
	N = a2
e:
	cy = m.G1
	if cy == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cI = m.G1
	if cI == 1 {
		l = c
		n = J
		o = aj
		p = ak
		q = G
		r = H
		s = I
		t = w
		u = 0
		goto a
	}
	O = au
	goto v
au:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aV)))
	cf = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aW = cf
	aX = ce
	goto av
aH:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = L
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = as
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 8
	au = 0
	goto f
aw:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aY = cm
	goto ax
ay:
	co = *(*int32)(unsafe.Add(a, _consts[95]))
	K = co
	goto az
aA:
	if K != 0 {
		N = K
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, _consts[96]))
	if !(0 <= aq) {
		as = aq
		L = 0
		goto aB
	}
	aZ = aq & 16777215
	cq = *(*int32)(unsafe.Add(a, _consts[83]))
	if aZ < cq {
		goto aI
	}
	ar = 0
aJ:
	*(*int32)(unsafe.Add(a, _consts[95])) = ar
	au = ar
	goto f
aI:
	cr = *(*int32)(unsafe.Add(a, uint32(aZ<<4)+uint32(_consts[84])))
	ar = cr
	goto aJ
aC:
	m.StepsLeft = b - 1
	ct = Fn3614(m)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto aH
	}
	at = ct
	goto aD
aE:
	if at < 0 {
		N = L
		goto e
	}
	a1 = at & 16777215
	cw = *(*int32)(unsafe.Add(a, _consts[83]))
	if cw <= a1 {
		N = 0
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(a1<<4)+uint32(_consts[84])))
	a2 = cx
	goto aF
aG:
	au = N
	goto f
w:
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = 127
	a5 = int32(uint32(cK)>>22) & a4
	P = a5
	Q = base.B2i32(a5 != a4)
	goto x
y:
	a6 = cL
	goto z
A:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(f == 1) != 0 {
		goto aK
	}
	a8 = P
aL:
	R = a8
	goto B
aK:
	m.StepsLeft = b - 1
	cN = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cO = m.G1
	if cO == a7 {
		l = c
		n = O
		o = P
		p = Q
		q = G
		r = H
		s = I
		t = w
		u = a7
		goto a
	}
	a8 = cN
	goto aL
C:
	a9 = 0
	if R < a9 {
		S = a9
		goto h
	}
	ba = R & 16777215
	cQ = *(*int32)(unsafe.Add(a, _consts[83]))
	if cQ <= ba {
		S = 0
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(ba<<4)+uint32(_consts[84])))
	S = cR
h:
	av = c + 16
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb&8192 != 0 {
		goto aM
	}
	bc = av
aN:
	cT = *(*int32)(unsafe.Add(a, uint32(c+12)))
	T = base.B2i32(O == S)
	d = bc
	x = av
	g = cT
	z = bb
	e = S
	goto D
aM:
	cS = *(*int32)(unsafe.Add(a, uint32(av)))
	bc = cS
	goto aN
E:
	if T != 0 {
		br = c
		ay = T
		az = x
		aA = z
		bs = w
		goto V
	}
	U = z & 3145728
	goto F
G:
	if U != 0 {
		ab = U
		bm = x
		bn = z
		goto S
	}
	bd = 127
	be = int32(uint32(z)>>22) & bd
	V = be
	W = base.B2i32(be != bd)
	goto H
I:
	bf = cW
	goto J
K:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 2) != 0 {
		goto aO
	}
	bg = V
aP:
	X = bg
	goto L
aO:
	m.StepsLeft = b - 1
	cY = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		l = c
		n = V
		o = d
		p = x
		q = g
		r = W
		s = e
		t = w
		u = 2
		goto a
	}
	bg = cY
	goto aP
M:
	bh = 0
	if X < bh {
		aw = bh
		goto i
	}
	bi = X & 16777215
	c1 = *(*int32)(unsafe.Add(a, _consts[83]))
	if c1 <= bi {
		aw = 0
		goto i
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bi<<4)+uint32(_consts[84])))
	aw = c2
i:
	c3 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c4&32 != 0 {
		goto aQ
	}
	bj = x
aR:
	Y = aw
	Z = bj
	aa = c3
	goto N
aQ:
	c5 = *(*int32)(unsafe.Add(a, uint32(x)))
	bj = c5
	goto aR
O:
	m.StepsLeft = b - 1
	c7 = Fn7540(m, Z, aa, Y)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		l = c
		n = Y
		o = d
		p = Z
		q = g
		r = aa
		s = e
		t = w
		u = 3
		goto a
	}
	ax = c7
	goto P
Q:
	da = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = da&-3145729 | ax
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	bl = bk
	goto R
T:
	bo = 0
	dc = base.B2i32(ab != 1048576)
	if ab != 1048576 {
		F = bo
		goto b
	}
	bp = dc
	bq = bo
	goto U
W:
	aB = 0
	if d&3 == aB {
		A = d
		goto c
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if de == 0 {
		goto aS
	}
	ac = d + 1
	if ac&3 == 0 {
		A = ac
		goto c
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if df == 0 {
		B = ac
		goto d
	}
	ad = d + 2
	if ad&3 == 0 {
		A = ad
		goto c
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if dg == 0 {
		B = ad
		goto d
	}
	bt = 3
	ae = d + bt
	if ae&bt == 0 {
		A = ae
		goto c
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if dh == 0 {
		B = ae
		goto d
	}
	aC = d + 4
	if aC&3 != 0 {
		B = aC
		goto d
	}
	A = aC
c:
	bu = A - 5
	bv = A - 4
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = 4
	bx = bu + bw
	aD = bv + bw
	by = *(*int32)(unsafe.Add(a, uint32(aD)))
	bz = -2139062144
	if (16843008-by|by)&bz == bz {
		bu = bx
		bv = aD
		goto aT
	}
	bA = bx
	aE = aD
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = 1
	bC = bA + bB
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if di != 0 {
		bA = bC
		aE = aE + bB
		goto aU
	}
	B = bC
d:
	aF = B - d
aV:
	dj = base.B2i32(aF != g)
	if aF != g {
		F = aB
		goto b
	}
	aG = dj
	j = aB
	goto X
aS:
	aF = 0
	goto aV
Y:
	dl = m.G1
	if dl == 2 {
		goto aW
	}
	af = d
	aI = e
	aJ = g
aX:
	dt = m.G1
	du = m.G1
	if du == 2 {
		goto aY
	}
	bD = 0
aZ:
	if base.B2i32(dt == 0)|base.B2i32(bD == 0) != 0 {
		goto a0
	}
	bE = af
a1:
	dD = m.G1
	if dD == 0 {
		bF = base.B2i32(bE != -1)
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dN = m.G1
	if dN == 1 {
		l = aG
		n = ay
		o = d
		p = az
		q = g
		r = aA
		s = e
		t = j
		u = 4
		goto a
	}
	aL = bF
	goto Z
aW:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 12
	dp = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(dp)))
	dq = *(*int32)(unsafe.Add(a, uint32(aH)))
	dr = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	ds = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	af = dq
	aI = ds
	aJ = dr
	goto aX
a2:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = 0
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = af
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aI
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 12
	bF = 0
	goto j
aY:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bD = dA
	goto aZ
a0:
	m.StepsLeft = b - 1
	dB = Fn7935(m, af, aJ, aI, 1025)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto a2
	}
	bE = dB
	goto a1
aa:
	if aL == 0 {
		F = j
		goto b
	}
	y = d + g
	C = e + 48
	D = e + 20
	goto ab
ad:
	bH = base.B2i32(uint32(k) < uint32(y))
	if bH != 0 {
		aN = bH
		goto ae
	}
	m.StepsLeft = b
	return 1
af:
	m.StepsLeft = b - 1
	dR = Fn3609(m, k, y, e)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		l = y
		n = aN
		o = k
		p = C
		q = aM
		r = D
		s = e
		t = j
		u = 5
		goto a
	}
	E = dR
	goto ag
ah:
	if E <= 0 {
		F = j
		goto b
	}
	dU = *(*int32)(unsafe.Add(a, uint32(D)))
	ag = dU
	goto ai
aj:
	m.StepsLeft = b - 1
	dW = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, k, y, e)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		l = y
		n = E
		o = k
		p = C
		q = ag
		r = D
		s = e
		t = j
		u = 6
		goto a
	}
	ah = dW
	goto ak
al:
	dZ = *(*int32)(unsafe.Add(a, uint32(C)))
	ai = dZ
	aO = E + k
	goto am
an:
	bI = 7
	m.StepsLeft = b - 1
	d1 = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, ah, bI, e)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		l = y
		n = ai
		o = aO
		p = C
		q = ah
		r = D
		s = e
		t = j
		u = bI
		goto a
	}
	aP = d1
	goto ao
ap:
	bJ = d3
	goto aq
ar:
	m.StepsLeft = b
	return F
}
func Fn7765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, b9, ca, cb, cc, cd, e, ce, cf, cg, ch, ci, cj, ck, cl, cm int32
	var cn, co, cp, u, aH, c, ba, bb, bc, bd, be, aI, aJ, aK, aL, cq int32
	var cr, cs, ct, cu, cv, cw, g, cx, cy, bf, aM, bg, cz, bh, aN, aO int32
	var d, aa, y, cA, aP, bi, A, bj, B, bk, aQ, aR, aS, aT, cB, aU int32
	var C, ab, cC, bl, bm, bn, aV, aW, cD, bo, cE, cF, aX, cG, F, aY int32
	var cH, D, v, w, x, cI, cJ, bp, cK, G, cL, cM, cN, bq, ac, br int32
	var bs, bt, bu, cO, bv, cP, aZ, bw, bx, by, ad, P, ae, H, I, cQ int32
	var bz, cR, cS, cT, bA, af, cU, bB, bC, cV, cW, a0, cX, cY, Q, ag int32
	var R, S, cZ, c0, c1, a1, c2, bD, bE, J, a2, ah, bF, ai, aj, ak int32
	var al, c3, bG, bH, bI, T, am, an, ao, c4, bJ, c5, c6, c7, bK, U int32
	var c8, bL, bM, c9, da, a3, ap, db, aq, dc, dd, de, df, dg, K, dh int32
	var di, dj, dk, dl, dm, ar, E, z, a4, bN, bO, dn, do, dp, dq, dr int32
	var ds, dt, a5, du, dv, bP, bQ, L, bR, V, dw, dx, bS, dy, dz, a6 int32
	var dA, bT, bU, N, dB, as, dC, dD, bV, dE, at, dF, dG, au, dH, a7 int32
	var dI, bW, dJ, av, bX, dK, bY, bZ, W, dL, b0, a8, dM, b1, b2, b3 int32
	var dN, dO, dP, dQ, dR, dS, O, dT, dU, dV, b4, dW, b5, b6, X, Y int32
	var aw, ax, ay, az, aA, aB, aC, dX, aD, dY, dZ, aE, d0, d1, d2, a9 int32
	var d3, b7, Z, d4, aF, d5, d6, d7, aG, d8, d9, b8, ea, i, j, k int32
	var l, n, o, p, q, r, s, t, eb, ec, ed, ee, ef, eg, f, eh int32
	var ei, ej int32
	h = 0
	b9 = m.G1
	if b9 == 2 {
		goto j
	}
	u = l0
	aH = l1
	c = l2
	ba = h
	bb = h
	bc = h
	bd = h
	be = h
	aI = h
	aJ = h
	aK = h
	aL = h
k:
	cq = m.G1
	if cq == 2 {
		goto l
	}
	g = h
m:
	cx = m.G1
	if cx == 0 {
		goto n
	}
	aN = ba
	aO = bb
	d = bc
	aa = bd
	y = be
o:
	cA = m.G1
	if cA == 0 {
		goto p
	}
	bi = aO
q:
	A = aH
	bj = aN
	B = bi
	bk = aa
	aQ = aI
	aR = aJ
	aS = aK
	aT = aL
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = m.G1
	if cB == 0 {
		goto s
	}
	C = bj
	ab = bk
t:
	cC = m.G1
	if cC == 0 {
		goto u
	}
	aW = ab
v:
	cD = m.G1
	bo = 0
	if base.B2i32(cD == bo)|base.B2i32(g == bo) != 0 {
		goto w
	}
	aX = C
x:
	cG = m.G1
	if cG == 0 {
		goto y
	}
z:
	F = aX
	aY = aW
A:
	cH = m.G1
	if cH == 0 {
		goto B
	}
	D = aQ
	v = aR
	w = aS
	x = aT
C:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
	G = aY
E:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	cN = m.G1
	if cN == 0 {
		goto H
	}
	bs = A
	bt = F
	bu = B
I:
	cO = m.G1
	if cO == 0 {
		goto J
	}
	ad = u
	P = bs
	ae = bt
	H = bu
	I = y
K:
	cQ = m.G1
	if ad != 0 {
		goto L
	}
	bz = 1
M:
	if bz != 0 {
		goto N
	}
	af = ae
O:
	cU = m.G1
	if cU == 0 {
		goto P
	}
	Q = ad
	ag = af
	R = G
	S = D
Q:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
	a1 = ag
S:
	c2 = m.G1
	if c2 == 0 {
		b6 = Q
		X = P
		Y = a1
		aw = H
		ax = R
		ay = I
		az = S
		aA = v
		aB = w
		aC = x
		goto T
	}
	bD = Q
	bE = P
	J = a1
	a2 = H
	ah = R
	bF = I
	ai = S
	aj = v
	ak = w
	al = x
U:
	c3 = m.G1
	if c3 == 0 {
		goto V
	}
	T = bD
	am = bE
	an = a2
	ao = bF
W:
	c4 = m.G1
	if ao != 0 {
		goto X
	}
	bJ = 1
Y:
	if bJ != 0 {
		goto Z
	}
	U = an
aa:
	c8 = m.G1
	if c8 == 0 {
		goto ab
	}
	ap = ao
ac:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 6) != 0 {
		goto ad
	}
	b5 = J
ae:
	b6 = T
	X = am
	Y = b5
	aw = U
	ax = ah
	ay = ap
	az = ai
	aA = aj
	aB = ak
	aC = al
T:
	dX = m.G1
	if dX != 0 {
		goto af
	}
	aD = base.B2i32(0 < Y)
ag:
	dY = m.G1
	if dY == 0 {
		goto ah
	}
	aE = aD
ai:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(g == 7) != 0 {
		goto aj
	}
	a9 = Y
ak:
	d3 = m.G1
	if d3 == 0 {
		b8 = a9
		goto al
	}
	b7 = aE
	Z = a9
am:
	d4 = m.G1
	if d4 != 0 {
		goto an
	}
	aF = X - Z
ao:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 8) != 0 {
		goto ap
	}
	aG = Z
aq:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(g == 9) != 0 {
		goto ar
	}
as:
	b8 = aG
al:
	ea = m.G1
	if ea == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 48
	cd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(e)))
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ck = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+40))
	co = *(*int32)(unsafe.Add(a, uint32(e)+44))
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = ce
	aH = cp
	c = cf
	ba = cg
	bb = ci
	bc = ch
	bd = cj
	be = ck
	aI = cl
	aJ = cm
	aK = cn
	aL = co
	goto k
a:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = t
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = s
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 48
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
	g = cw
	goto m
n:
	cy = m.G0
	bf = cy - 288
	m.G0 = bf
	aM = c + 16
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg&8192 != 0 {
		goto au
	}
	bh = aM
av:
	aN = bh
	aO = bg
	d = bf
	aa = base.B2i32(u <= 0)
	y = aM
	goto o
au:
	cz = *(*int32)(unsafe.Add(a, uint32(aM)))
	bh = cz
	goto av
p:
	if aa != 0 {
		bD = u
		bE = aH
		J = aN
		a2 = aO
		ah = aa
		bF = y
		ai = aI
		aj = aJ
		ak = aK
		al = aL
		goto U
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP
	bi = aP
	goto q
s:
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = aU
	C = aU
	ab = base.B2i32(aU == 0)
	goto t
u:
	if ab != 0 {
		aV = ab
		goto c
	}
	bl = C & 3
	if bl != 0 {
		aV = bl
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	bn = base.B2i32(bm&31 == 5)
	if bm&31 == 5 {
		F = C
		aY = bn
		goto A
	}
	aV = bn
c:
	aW = aV
	goto v
w:
	m.StepsLeft = b - 1
	cE = Fn6094(m, C, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		i = u
		j = A
		k = C
		l = B
		n = aW
		o = y
		p = aQ
		q = aR
		r = aS
		s = aT
		t = 0
		goto a
	}
	aX = cE
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = aX
	goto z
B:
	D = d + 8
	v = d + 16
	w = base.B2i32(B == 0)
	x = d + 12
	goto C
D:
	m.StepsLeft = b - 1
	cJ = Fn3602(m, c, F)
	a = m.M
	b = m.StepsLeft
	bp = 1
	cK = m.G1
	if cK == bp {
		i = u
		j = A
		k = F
		l = B
		n = aY
		o = y
		p = D
		q = v
		r = w
		s = x
		t = bp
		goto a
	}
	G = cJ
	goto E
F:
	m.StepsLeft = b - 1
	Fn7844(m, F, v, w, x, D, G)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		i = u
		j = A
		k = F
		l = B
		n = G
		o = y
		p = D
		q = v
		r = w
		s = x
		t = 2
		goto a
	}
	goto G
H:
	bq = A + 4
	ac = B + 1
	br = base.B2i32(ac != u)
	if ac != u {
		A = bq
		bj = br
		B = ac
		bk = G
		aQ = D
		aR = v
		aS = w
		aT = x
		goto r
	}
	bs = bq
	bt = br
	bu = ac
	goto I
J:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if bv&8192 != 0 {
		goto aw
	}
	aZ = y
ax:
	bw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bx = 127
	by = int32(uint32(bv)>>22) & bx
	ad = base.B2i32(by != bx)
	P = bw
	ae = by
	H = aZ + bw
	I = aZ
	goto K
aw:
	cP = *(*int32)(unsafe.Add(a, uint32(y)))
	aZ = cP
	goto ax
L:
	bz = cQ
	goto M
N:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 3) != 0 {
		goto ay
	}
	bA = ae
az:
	af = bA
	goto O
ay:
	m.StepsLeft = b - 1
	cS = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		i = ad
		j = P
		k = ae
		l = H
		n = G
		o = I
		p = D
		q = v
		r = w
		s = x
		t = 3
		goto a
	}
	bA = cS
	goto az
P:
	bB = 0
	if af < bB {
		a0 = bB
		goto d
	}
	bC = af & 16777215
	cV = *(*int32)(unsafe.Add(a, _consts[83]))
	if cV <= bC {
		a0 = 0
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bC<<4)+uint32(_consts[84])))
	a0 = cW
d:
	cX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = cY
	ag = cX
	R = d + 16
	S = a0
	goto Q
R:
	m.StepsLeft = b - 1
	c0 = Fn7845(m, I, H, S, R, ag, Q)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		i = Q
		j = P
		k = ag
		l = H
		n = R
		o = I
		p = S
		q = v
		r = w
		s = x
		t = 4
		goto a
	}
	a1 = c0
	goto S
V:
	bG = 127
	bH = int32(uint32(a2)>>22) & bG
	bI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	T = J + bI
	am = bI
	an = bH
	ao = base.B2i32(bH != bG)
	goto W
X:
	bJ = c4
	goto Y
Z:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(g == 5) != 0 {
		goto aA
	}
	bK = an
aB:
	U = bK
	goto aa
aA:
	m.StepsLeft = b - 1
	c6 = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		i = T
		j = am
		k = J
		l = an
		n = ah
		o = ao
		p = ai
		q = aj
		r = ak
		s = al
		t = 5
		goto a
	}
	bK = c6
	goto aB
ab:
	bL = 0
	if U < bL {
		a3 = bL
		goto e
	}
	bM = U & 16777215
	c9 = *(*int32)(unsafe.Add(a, _consts[83]))
	if c9 <= bM {
		a3 = 0
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(bM<<4)+uint32(_consts[84])))
	a3 = da
e:
	ap = a3
	goto ac
ad:
	aq = 0
	dc = m.G1
	if dc == 2 {
		goto aC
	}
	ar = c
	E = J
	z = T
	a4 = ap
	bN = aq
	bO = aq
aD:
	dn = m.G1
	if dn == 2 {
		goto aE
	}
	a5 = aq
aF:
	du = m.G1
	if du == 0 {
		goto aG
	}
	L = bN
	bR = aq
	V = bO
aH:
	dw = m.G1
	if dw == 0 {
		goto aI
	}
aJ:
	dx = m.G1
	bS = 0
	if base.B2i32(dx == bS)|base.B2i32(a5 == bS) != 0 {
		goto aK
	}
	a6 = ar
aL:
	dA = m.G1
	if dA == 0 {
		goto aM
	}
	bT = L
aN:
	bU = a6
	N = bT
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = m.G1
	if dB != 0 {
		goto aP
	}
	as = V + 12
aQ:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(a5 == 1) != 0 {
		goto aR
	}
	at = as
aS:
	dF = m.G1
	if dF == 0 {
		goto aT
	}
	a7 = N
aU:
	dI = m.G1
	if dI == 0 {
		W = a7
		goto b
	}
	bW = a7
aV:
	dJ = m.G1
	if dJ == 0 {
		goto aW
	}
	bZ = bW
aX:
	W = bZ
b:
	dL = m.G1
	if dL != 0 {
		goto aY
	}
	b0 = W - E
aZ:
	a8 = b0
f:
	dM = m.G1
	if dM == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dW = m.G1
	if dW == 1 {
		i = T
		j = am
		k = J
		l = U
		n = ah
		o = ap
		p = ai
		q = aj
		r = ak
		s = al
		t = 6
		goto a
	}
	b5 = b4
	goto ae
aC:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 24
	dg = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(K)))
	di = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(K)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(K)+20))
	ar = dh
	E = di
	z = dj
	a4 = dk
	bN = dl
	bO = dm
	goto aD
h:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = b3
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b1
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = V
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 24
	b4 = 0
	goto g
aE:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	a5 = dt
	goto aF
aG:
	dv = m.G0
	bP = dv - 16
	m.G0 = bP
	bQ = 0
	L = bQ
	bR = base.B2i32(E == bQ)
	V = bP
	goto aH
aI:
	if bR != 0 {
		a8 = L
		goto f
	}
	if uint32(z) <= uint32(E) {
		a8 = L
		goto f
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	dy = Fn7602(m, ar)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		b1 = ar
		b2 = L
		b3 = 0
		goto h
	}
	a6 = dy
	goto aL
aM:
	if a6 != 0 {
		bW = L
		goto aV
	}
	bT = E
	goto aN
aP:
	as = bU
	goto aQ
aR:
	m.StepsLeft = b - 1
	dD = Fn3611(m, N, z, as, a4)
	a = m.M
	b = m.StepsLeft
	bV = 1
	dE = m.G1
	if dE == bV {
		b1 = as
		b2 = N
		b3 = bV
		goto h
	}
	at = dD
	goto aS
aT:
	if uint32(at-9) < 5 {
		goto i
	}
	if at == 0 {
		goto i
	}
	if at != 32 {
		W = N
		goto b
	}
i:
	dG = *(*int32)(unsafe.Add(a, uint32(V)+12))
	au = N + dG
	dH = base.B2i32(uint32(au) < uint32(z))
	if uint32(au) < uint32(z) {
		bU = dH
		N = au
		goto aO
	}
	a7 = au
	goto aU
aW:
	av = E
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if bX != 0 {
		goto a2
	}
a3:
	bY = av + 1
	if bY != z {
		av = bY
		goto a1
	}
	bZ = z
	goto aX
a2:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[97]))))
	if dK == 0 {
		W = av
		goto b
	}
	goto a3
aY:
	b0 = W
	goto aZ
a0:
	m.G0 = V + 16
	b4 = a8
	goto g
af:
	aD = b6
	goto ag
ah:
	if aD != 0 {
		b7 = aD
		Z = Y
		goto am
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[22]))
	aE = dZ
	goto ai
aj:
	m.StepsLeft = b - 1
	d1 = Fn7557(m, aE, c)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		i = aE
		j = X
		k = Y
		l = aw
		n = ax
		o = ay
		p = az
		q = aA
		r = aB
		s = aC
		t = 7
		goto a
	}
	a9 = d1
	goto ak
an:
	aF = b7
	goto ao
ap:
	m.StepsLeft = b - 1
	d6 = Fn7622(m, c, Z, aF)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		i = aF
		j = X
		k = Z
		l = aw
		n = ax
		o = ay
		p = az
		q = aA
		r = aB
		s = aC
		t = 8
		goto a
	}
	aG = d6
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn7608(m, aG, c)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		i = aF
		j = X
		k = aG
		l = aw
		n = ax
		o = ay
		p = az
		q = aA
		r = aB
		s = aC
		t = 9
		goto a
	}
	goto as
at:
	m.G0 = d + 288
	m.StepsLeft = b
	return b8
}
func Fn7766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bv, bw, bx, by, bz, e, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, i, P, c, aW, aX, as, aY, at, Q, R, S, T, bM int32
	var bN, bO, bP, bQ, bR, bS, g, bT, bU, aZ, bV, a0, a1, au, d, U int32
	var bW, a2, av, bX, a3, bY, bZ, V, b0, a4, a5, b1, b2, aw, ax, b3 int32
	var b4, a6, ay, W, v, az, b5, aA, a7, y, a8, a9, z, aB, aC, aD int32
	var aE, b6, aF, A, X, b7, ba, bb, bc, aG, aH, b8, b9, bd, ca, aI int32
	var cb, D, aJ, cc, B, C, w, x, cd, ce, cf, E, cg, ch, ci, be int32
	var Y, bf, aK, bg, F, cj, ck, bh, bi, Z, aa, cl, bj, cm, cn, co int32
	var bk, ab, cp, bl, bm, cq, cr, aL, cs, ct, aM, bn, cu, cv, G, ac int32
	var ad, H, I, J, K, cw, cx, cy, aN, cz, bo, bp, L, aO, aP, ae int32
	var aQ, aR, aS, aT, cA, bq, af, aU, cB, cC, cD, br, bs, N, O, ag int32
	var ah, ai, aj, ak, al, am, cE, an, cF, cG, ao, cH, cI, cJ, aV, cK int32
	var bt, ap, cL, aq, cM, cN, cO, ar, cP, cQ, bu, cR, j, k, l, n int32
	var o, p, q, r, s, t, u, cS, cT, cU, cV, cW, cX, f, cY, cZ int32
	var c0 int32
	h = 0
	bv = m.G1
	if bv == 2 {
		goto e
	}
	i = l0
	P = l1
	c = l2
	aW = h
	aX = h
	as = h
	aY = h
	at = h
	Q = h
	R = h
	S = h
	T = h
f:
	bM = m.G1
	if bM == 2 {
		goto g
	}
	g = h
h:
	bT = m.G1
	if bT == 0 {
		goto i
	}
	au = aW
	d = aX
	U = aY
j:
	bW = m.G1
	if U != 0 {
		goto k
	}
	a2 = 1
l:
	av = 0
	bX = m.G1
	if base.B2i32(bX == av)|base.B2i32(g == av) != 0 {
		goto m
	}
	a3 = av
n:
	if a3 != 0 {
		goto o
	}
	V = au
p:
	b0 = m.G1
	if b0 == 0 {
		goto q
	}
	ay = V
	W = as
	v = U
	az = at
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	a7 = az
t:
	y = P
	a8 = ay
	a9 = W
	z = a7
	aB = Q
	aC = R
	aD = S
	aE = T
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = m.G1
	if b6 == 0 {
		goto v
	}
	A = a8
	X = a9
w:
	b7 = m.G1
	if b7 == 0 {
		goto x
	}
	aH = X
y:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	aI = A
A:
	cb = m.G1
	if cb == 0 {
		goto B
	}
C:
	D = aI
	aJ = aH
D:
	cc = m.G1
	if cc == 0 {
		goto E
	}
	B = aB
	C = aC
	w = aD
	x = aE
F:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 2) != 0 {
		goto G
	}
	E = aJ
H:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 3) != 0 {
		goto I
	}
J:
	ci = m.G1
	if ci == 0 {
		goto K
	}
	aK = y
	bg = D
	F = z
L:
	cj = m.G1
	if cj == 0 {
		goto M
	}
	Z = i
	aa = bg
N:
	cl = m.G1
	if Z != 0 {
		goto O
	}
	bj = 1
P:
	if bj != 0 {
		goto Q
	}
	ab = aa
R:
	cp = m.G1
	if cp == 0 {
		goto S
	}
	G = Z
	ac = aK
	ad = ab
	H = E
	I = v
	J = B
	K = C
T:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 5) != 0 {
		goto U
	}
	aN = ad
V:
	cz = m.G1
	if cz == 0 {
		bs = G
		N = ac
		O = aN
		ag = H
		ah = I
		ai = F
		aj = J
		ak = K
		al = w
		am = x
		goto W
	}
	bo = G
	bp = ac
	L = aN
	aO = H
	aP = I
	ae = F
	aQ = J
	aR = K
	aS = w
	aT = x
X:
	cA = m.G1
	if cA == 0 {
		goto Y
	}
	af = bo
	aU = bp
Z:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(g == 6) != 0 {
		goto aa
	}
	br = L
ab:
	bs = af
	N = aU
	O = br
	ag = aO
	ah = aP
	ai = ae
	aj = aQ
	ak = aR
	al = aS
	am = aT
W:
	cE = m.G1
	if cE != 0 {
		goto ac
	}
	an = base.B2i32(0 < O)
ad:
	cF = m.G1
	if cF == 0 {
		goto ae
	}
	ao = an
af:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 7) != 0 {
		goto ag
	}
	aV = O
ah:
	cK = m.G1
	if cK == 0 {
		bu = aV
		goto ai
	}
	bt = ao
	ap = aV
aj:
	cL = m.G1
	if cL != 0 {
		goto ak
	}
	aq = N - ap
al:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 8) != 0 {
		goto am
	}
	ar = ap
an:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 9) != 0 {
		goto ao
	}
ap:
	bu = ar
ai:
	cR = m.G1
	if cR == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 48
	bz = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+44))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = bA
	P = bL
	c = bB
	aW = bC
	aX = bD
	as = bE
	aY = bF
	at = bG
	Q = bH
	R = bI
	S = bJ
	T = bK
	goto f
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = u
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = t
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 48
	m.StepsLeft = b
	return 0
g:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	g = bS
	goto h
i:
	bU = m.G0
	aZ = bU - 288
	m.G0 = aZ
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = 127
	a1 = int32(uint32(bV)>>22) & a0
	au = a1
	d = aZ
	U = base.B2i32(a1 != a0)
	goto j
k:
	a2 = bW
	goto l
m:
	a3 = a2
	goto n
o:
	m.StepsLeft = b - 1
	bY = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		j = i
		k = P
		l = au
		n = as
		o = U
		p = at
		q = Q
		r = R
		s = S
		t = T
		u = 0
		goto a
	}
	V = bY
	goto p
q:
	a4 = 0
	if V < a4 {
		aw = a4
		goto b
	}
	a5 = V & 16777215
	b1 = *(*int32)(unsafe.Add(a, _consts[83]))
	if b1 <= a5 {
		aw = 0
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(a5<<4)+uint32(_consts[84])))
	aw = b2
b:
	ax = c + 16
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b3&32 != 0 {
		goto ar
	}
	a6 = ax
as:
	ay = a6
	W = base.B2i32(i <= 0)
	v = ax
	az = aw
	goto r
ar:
	b4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	a6 = b4
	goto as
s:
	if W != 0 {
		bo = i
		bp = P
		L = ay
		aO = W
		aP = v
		ae = az
		aQ = Q
		aR = R
		aS = S
		aT = T
		goto X
	}
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	a7 = aA
	goto t
v:
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = aF
	A = aF
	X = base.B2i32(aF == 0)
	goto w
x:
	if X != 0 {
		aG = X
		goto c
	}
	ba = A & 3
	if ba != 0 {
		aG = ba
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	bc = base.B2i32(bb&31 == 5)
	if bb&31 == 5 {
		D = A
		aJ = bc
		goto D
	}
	aG = bc
c:
	aH = aG
	goto y
z:
	m.StepsLeft = b - 1
	b9 = Fn6094(m, A, 5, 16860765, 3377)
	a = m.M
	b = m.StepsLeft
	bd = 1
	ca = m.G1
	if ca == bd {
		j = i
		k = y
		l = A
		n = aH
		o = v
		p = z
		q = aB
		r = aC
		s = aD
		t = aE
		u = bd
		goto a
	}
	aI = b9
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d)+284)) = aI
	goto C
E:
	B = d + 12
	C = d + 8
	w = d + 16
	x = base.B2i32(z == 0)
	goto F
G:
	m.StepsLeft = b - 1
	ce = Fn3602(m, c, D)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		j = i
		k = y
		l = D
		n = aJ
		o = v
		p = z
		q = B
		r = C
		s = w
		t = x
		u = 2
		goto a
	}
	E = ce
	goto H
I:
	m.StepsLeft = b - 1
	Fn7844(m, D, w, x, B, C, E)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		j = i
		k = y
		l = D
		n = E
		o = v
		p = z
		q = B
		r = C
		s = w
		t = x
		u = 3
		goto a
	}
	goto J
K:
	be = y + 4
	Y = z + 1
	bf = base.B2i32(Y != i)
	if Y != i {
		y = be
		a8 = bf
		a9 = E
		z = Y
		aB = B
		aC = C
		aD = w
		aE = x
		goto u
	}
	aK = be
	bg = bf
	F = Y
	goto L
M:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = 127
	bi = int32(uint32(ck)>>22) & bh
	Z = base.B2i32(bi != bh)
	aa = bi
	goto N
O:
	bj = cl
	goto P
Q:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 4) != 0 {
		goto at
	}
	bk = aa
au:
	ab = bk
	goto R
at:
	m.StepsLeft = b - 1
	cn = Fn3568(m, c)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		j = Z
		k = aK
		l = aa
		n = E
		o = v
		p = F
		q = B
		r = C
		s = w
		t = x
		u = 4
		goto a
	}
	bk = cn
	goto au
S:
	bl = 0
	if ab < bl {
		aL = bl
		goto d
	}
	bm = ab & 16777215
	cq = *(*int32)(unsafe.Add(a, _consts[83]))
	if cq <= bm {
		aL = 0
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bm<<4)+uint32(_consts[84])))
	aL = cr
d:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cs&32 != 0 {
		goto av
	}
	aM = v
aw:
	bn = *(*int32)(unsafe.Add(a, uint32(c+12)))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = cv
	ac = bn
	ad = aL
	H = cu
	I = aM
	J = aM + bn
	K = d + 16
	goto T
av:
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	aM = ct
	goto aw
U:
	m.StepsLeft = b - 1
	cx = Fn7846(m, c, I, J, ad, K, H, G)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		j = G
		k = ac
		l = ad
		n = H
		o = I
		p = F
		q = J
		r = K
		s = w
		t = x
		u = 5
		goto a
	}
	aN = cx
	goto V
Y:
	bq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	af = L + bq
	aU = bq
	goto Z
aa:
	m.StepsLeft = b - 1
	cC = Fn7848(m, c, L, af, ae)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		j = af
		k = aU
		l = L
		n = aO
		o = aP
		p = ae
		q = aQ
		r = aR
		s = aS
		t = aT
		u = 6
		goto a
	}
	br = cC
	goto ab
ac:
	an = bs
	goto ad
ae:
	if an != 0 {
		bt = an
		ap = O
		goto aj
	}
	cG = *(*int32)(unsafe.Add(a, _consts[22]))
	ao = cG
	goto af
ag:
	m.StepsLeft = b - 1
	cI = Fn7557(m, ao, c)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		j = ao
		k = N
		l = O
		n = ag
		o = ah
		p = ai
		q = aj
		r = ak
		s = al
		t = am
		u = 7
		goto a
	}
	aV = cI
	goto ah
ak:
	aq = bt
	goto al
am:
	m.StepsLeft = b - 1
	cN = Fn7622(m, c, 0, aq)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		j = aq
		k = N
		l = ap
		n = ag
		o = ah
		p = ai
		q = aj
		r = ak
		s = al
		t = am
		u = 8
		goto a
	}
	ar = cN
	goto an
ao:
	m.StepsLeft = b - 1
	Fn7608(m, ar, c)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		j = aq
		k = N
		l = ar
		n = ag
		o = ah
		p = ai
		q = aj
		r = ak
		s = al
		t = am
		u = 9
		goto a
	}
	goto ap
aq:
	m.G0 = d + 288
	m.StepsLeft = b
	return bu
}
func Fn7876(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bg, bh, bi, bj, bk, h, bl, bm, bn, bo, bp, bq, br, bs, d int32
	var p, aI, aJ, ae, x, y, aK, bt, bu, bv, bw, bx, by, bz, z, bA int32
	var bB, aL, aM, A, K, bC, aN, af, bD, aO, ag, bE, L, ah, f, bF int32
	var l, aP, bG, bH, aQ, ai, bI, aR, N, bJ, O, bK, aS, q, bL, aT int32
	var bM, bN, B, bO, aj, aU, aV, bP, ak, aW, P, al, e, c, i, am int32
	var bQ, bR, C, bS, aX, bT, an, aY, Q, R, bU, aZ, bV, a0, ao, bW int32
	var j, a1, bX, bY, ap, a2, bZ, aq, a3, a4, D, ar, as, n, b0, a5 int32
	var b1, b2, at, b3, b4, au, a6, r, a7, av, aw, a8, a9, ba, ax, S int32
	var bb, ay, az, b5, b6, bc, b7, aA, aB, T, b8, bd, b9, ca, U, E int32
	var F, G, H, I, cb, cc, V, cd, ce, cf, s, t, o, u, v, w int32
	var cg, J, aC, aD, aE, aF, W, ch, ci, be, cj, bf, aG, aH, ck, cl int32
	var cm, X, Y, Z, aa, ab, ac, ad, cn, co, cp, cq, cr, cs, k, ct int32
	var cu, cv int32
	g = 0
	bg = m.G1
	if bg == 2 {
		goto h
	}
	d = l0
	p = l1
	aI = g
	aJ = g
	ae = g
	x = g
	y = g
	aK = g
i:
	bt = m.G1
	if bt == 2 {
		goto j
	}
	z = g
k:
	bA = m.G1
	if bA == 0 {
		goto l
	}
	L = aI
	ah = aJ
	f = aK
m:
	bF = m.G1
	if bF == 0 {
		goto n
	}
	P = L
	al = ah
	e = ae
	c = x
	i = y
	am = g
o:
	bQ = m.G1
	if bQ == 0 {
		goto p
	}
	D = d
	ar = P
	as = al
	n = i
q:
	b0 = m.G1
	a5 = 0
	if base.B2i32(b0 == a5)|base.B2i32(z == a5) != 0 {
		goto r
	}
	at = as
s:
	b3 = m.G1
	if b3 == 0 {
		goto t
	}
	S = D
	bb = ar
	ay = at
	az = n
u:
	b5 = m.G1
	if b5 == 0 {
		goto v
	}
	aB = S
	T = bb
w:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(z == 1) != 0 {
		goto x
	}
y:
	ca = m.G1
	if ca == 0 {
		goto z
	}
	U = aB
	E = T
	F = ay
	G = e
	H = c
	I = az
d:
	cb = m.G1
	if cb == 0 {
		goto A
	}
	V = U
B:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(z == 2) != 0 {
		goto C
	}
D:
	cf = m.G1
	if cf == 0 {
		goto E
	}
	s = V
	t = E
	o = F
	u = G
	v = H
	w = I
a:
	cg = m.G1
	if cg == 0 {
		goto F
	}
	J = s
	aC = t
	aD = o
	aE = u
	aF = v
	W = w
e:
	ch = m.G1
	if ch == 0 {
		goto G
	}
	aG = J
	aH = aC
H:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(z == 3) != 0 {
		goto I
	}
J:
	cm = m.G1
	if cm == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 32
	bk = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+24))
	br = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = bl
	p = bs
	aI = bm
	aJ = bn
	ae = bo
	x = bp
	y = bq
	aK = br
	goto i
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = ad
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = f
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 32
	m.StepsLeft = b
	return 0
j:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	z = bz
	goto k
l:
	bB = m.G0
	aL = bB - 32
	m.G0 = aL
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	A = d + 4
c:
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	if K == 0 {
		goto L
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if bC&8220 != 0 {
		goto M
	}
	aO = K
N:
	ag = aO
O:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(ag+94))))
	L = ag
	ah = bE & 32
	f = aL
	goto m
f:
	switch d {
	case 0:
		A = 18725124
		goto c
	default:
	case 2:
		goto P
	case 6:
		goto Q
	}
	if d&1 != 0 {
		goto R
	}
	aM = 18726620
S:
	A = aM
	goto c
Q:
	A = 18725120
	goto c
P:
	A = 18725116
	goto c
R:
	aM = 18725052
	goto S
L:
	ag = 0
	goto O
M:
	aN = K
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(aN+20)))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if bD&8220 != 0 {
		aN = af
		goto T
	}
	aO = af
	goto N
n:
	if ah == 0 {
		goto U
	}
	O = L
V:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	if bK&1 != 0 {
		goto W
	}
	aS = 96
X:
	q = *(*int32)(unsafe.Add(a, uint32(O+aS)))
	bL = base.B2i32(q == 2)
	if q == 2 {
		U = d
		E = O
		F = bL
		G = q
		H = x
		I = y
		goto d
	}
	aT = q + 20
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if bM&1 == 0 {
		goto Y
	}
	B = aT
Z:
	bO = base.B2i32(B == 0)
	if B == 0 {
		U = d
		E = B
		F = bO
		G = q
		H = x
		I = y
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(B+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	aV = aU & 8192
	if aV != 0 {
		goto aa
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	ak = bP
ab:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	P = aW & 1040384
	al = base.B2i32(10 < ak)
	e = aj
	c = ak
	i = aV
	am = aW
	goto o
U:
	l = L
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	bG = base.B2i32(aP&8223 != 8194)
	if aP&8223 != 8194 {
		U = d
		E = l
		F = bG
		G = ae
		H = x
		I = y
		goto d
	}
	if l == 0 {
		goto ad
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if bH&8220 != 0 {
		goto ae
	}
	aR = l
af:
	N = aR
ag:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(N+94))))
	if bJ&32 == 0 {
		l = N
		goto ac
	}
	O = N
	goto V
ad:
	N = 0
	goto ag
ae:
	aQ = l
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(aQ+20)))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if bI&8220 != 0 {
		aQ = ai
		goto ah
	}
	aR = ai
	goto af
W:
	aS = 104
	goto X
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(aT)))
	B = bN
	goto Z
aa:
	ak = int32(uint32(aU)>>15) & 127
	goto ab
p:
	if al == 0 {
		goto ai
	}
	if P != 0 {
		goto aj
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d+16)))
	j = bW
ak:
	a1 = c - 1
	if i == 0 {
		goto al
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(e+a1<<2+12)))
	aq = bZ >> 1
	a3 = base.B2i32(aq != j)
	if aq != j {
		J = d
		aC = j
		aD = a3
		aE = e
		aF = c
		W = aq
		goto e
	}
	a4 = a3
am:
	D = c - 3
	ar = j
	as = a4
	n = e + 12
	goto q
ai:
	if P != 0 {
		goto an
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d+16)))
	C = bR
ao:
	bS = base.B2i32(c != C)
	if c != C {
		S = d
		bb = C
		ay = bS
		az = i
		goto u
	}
	aX = -1
	bT = base.B2i32(c <= 0)
	if c <= 0 {
		s = bT
		t = C
		o = aX
		u = e
		v = c
		w = i
		goto a
	}
	an = e + 12
	aY = 0
	Q = aY
	R = aY
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i != 0 {
		goto aq
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e+20)))
	aZ = bU
ar:
	bV = *(*int32)(unsafe.Add(a, uint32(aZ+R)))
	if p == bV {
		goto as
	}
	a0 = R + 4
	ao = Q + 1
	if c != ao {
		Q = ao
		R = a0
		goto ap
	}
	s = ao
	t = a0
	o = aX
	u = an
	v = c
	w = i
	goto a
an:
	C = int32(uint32(am)>>13) & 127
	goto ao
aq:
	aZ = an
	goto ar
as:
	s = Q
	t = R
	o = Q
	u = an
	v = c
	w = i
	goto a
aj:
	j = int32(uint32(am)>>13) & 127
	goto ak
al:
	bX = *(*int32)(unsafe.Add(a, uint32(e+20)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+a1<<2)))
	ap = bY >> 1
	a2 = base.B2i32(ap == j)
	if ap == j {
		a4 = a2
		goto am
	}
	J = d
	aC = j
	aD = a2
	aE = e
	aF = c
	W = ap
	goto e
r:
	m.StepsLeft = b - 1
	b1 = Fn7932(m, p)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		X = D
		Y = ar
		Z = as
		aa = e
		ab = c
		ac = n
		ad = 0
		goto b
	}
	at = b1
	goto s
t:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	au = b4 & 8192
	a6 = int32(uint32(at) >> 3)
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = D & a6
	if au == 0 {
		goto au
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n+r<<2)))
	if aw != p {
		ax = aw
		goto g
	}
	a8 = n
	a9 = aw
av:
	ba = *(*int32)(unsafe.Add(a, uint32(a8+r<<2+4)))
	s = ba
	t = r
	o = ba >> 1
	u = a9
	v = au
	w = n
	goto a
g:
	if ax&-3 != 0 {
		goto aw
	}
	s = D
	t = r
	o = -1
	u = ax
	v = au
	w = n
	goto a
au:
	a7 = *(*int32)(unsafe.Add(a, uint32(e+20)))
	av = *(*int32)(unsafe.Add(a, uint32(a7+r<<2)))
	if av == p {
		a8 = a7
		a9 = av
		goto av
	}
	ax = av
	goto g
aw:
	a6 = r*5 + 2
	goto at
v:
	b6 = *(*int32)(unsafe.Add(a, _consts[98]))
	bc = *(*int32)(unsafe.Add(a, uint32(S)))
	if bc&1040384 != 0 {
		goto ax
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(S+16)))
	aA = b7
ay:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	aB = aA
	T = b6
	goto w
ax:
	aA = int32(uint32(bc)>>13) & 127
	goto ay
x:
	m.StepsLeft = b - 1
	Fn3993(m, T, 16965048, f)
	a = m.M
	b = m.StepsLeft
	bd = 1
	b9 = m.G1
	if b9 == bd {
		X = aB
		Y = T
		Z = ay
		aa = e
		ab = c
		ac = az
		ad = bd
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cc = *(*int32)(unsafe.Add(a, _consts[98]))
	V = cc
	goto B
C:
	m.StepsLeft = b - 1
	Fn3993(m, V, 16797055, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		X = V
		Y = E
		Z = F
		aa = G
		ab = H
		ac = I
		ad = 2
		goto b
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = f + 32
	m.StepsLeft = b
	return o
G:
	ci = *(*int32)(unsafe.Add(a, _consts[98]))
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if be&1040384 != 0 {
		goto az
	}
	cj = *(*int32)(unsafe.Add(a, uint32(J+16)))
	bf = cj
aA:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bf
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = W
	aG = f + 16
	aH = ci
	goto H
az:
	bf = int32(uint32(be)>>13) & 127
	goto aA
I:
	m.StepsLeft = b - 1
	Fn3993(m, aH, 16965093, aG)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		X = aG
		Y = aH
		Z = aD
		aa = aE
		ab = aF
		ac = W
		ad = 3
		goto b
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7933(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bM, bN, bO, bP, bQ, d, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, Y, G, H, aS, aT, c, aU, am, Z, aV, aa, ab, b3 int32
	var b4, b5, b6, b7, b8, b9, g, ca, aW, aX, aY, cb, cc, an, aZ, ao int32
	var N, h, w, cd, a0, O, a1, ce, ap, A, aq, cf, a2, ac, cg, ch int32
	var ci, cj, ck, P, cl, cm, cn, co, cp, ar, as, ad, a3, a4, cq, cr int32
	var cs, ct, cu, cv, cw, a5, cx, cy, at, a6, cz, cA, cB, au, av, cC int32
	var a7, cD, cE, a8, cF, cG, cH, cI, cJ, cK, cL, Q, cM, cN, cO, a9 int32
	var cP, i, cQ, aw, ba, cR, bb, cS, bc, I, B, ax, J, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, ae, c1, c2, c3, c4, c5, c6, c7, c8, bd, c9 int32
	var da, db, dc, dd, de, df, be, dg, dh, di, dj, dk, bf, bg, dl, ay int32
	var dm, dn, do, af, dp, dq, dr, az, ds, ag, bh, dt, bi, aA, aB, aC int32
	var aD, du, dv, dw, bj, bk, aE, bl, bm, C, D, E, F, dx, bn, bo int32
	var dy, bp, dz, ah, K, x, y, dA, bq, dB, br, dC, dD, j, dE, dF int32
	var R, dG, dH, dI, dJ, dK, S, dL, dM, dN, dO, dP, aF, aG, T, bs int32
	var bt, dQ, dR, dS, dT, dU, dV, dW, aH, dX, dY, aI, bu, dZ, aJ, bv int32
	var ai, d0, d1, aj, d2, bw, bx, d3, d4, aK, d5, d6, d7, d8, aL, d9 int32
	var ea, by, eb, bz, ec, bA, bB, bC, ed, ee, ef, eg, eh, ei, U, ej int32
	var ek, el, bD, em, e, en, eo, ep, eq, er, es, et, eu, aM, ev, ew int32
	var ex, ey, ez, eA, eB, eC, bE, eD, eE, eF, eG, eH, eI, eJ, bF, eK int32
	var eL, eM, eN, eO, eP, eQ, eR, eS, V, eT, eU, eV, bG, W, bH, eW int32
	var bI, eX, aN, eY, bJ, bK, L, z, X, eZ, bL, ak, al, e0, aO, aP int32
	var e1, e2, aQ, e3, aR, e4, e5, e6, k, l, n, o, p, q, r, s int32
	var t, u, e7, e8, e9, fa, fb, fc, f, fd, fe, ff int32
	v = 0
	bM = m.G1
	if bM == 2 {
		goto k
	}
	Y = l0
	G = l1
	H = l2
	aS = v
	aT = v
	c = 18691684
	aU = v
	am = v
	Z = v
	aV = v
	aa = v
	ab = v
l:
	b3 = m.G1
	if b3 == 2 {
		goto m
	}
	g = v
n:
	ca = m.G1
	if ca == 0 {
		goto o
	}
	ao = aS
	N = aT
	h = aU
	w = aV
p:
	cd = m.G1
	if cd == 0 {
		goto q
	}
	ap = ao
	A = N
	aq = am
r:
	cf = m.G1
	a2 = 0
	if base.B2i32(cf == a2)|base.B2i32(g == a2) != 0 {
		goto s
	}
	i = Z
t:
	cQ = m.G1
	if cQ == 0 {
		goto u
	}
	I = ap
	B = aq
	ax = aa
	J = ab
v:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	ay = ax
x:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	af = ay
z:
	dp = m.G1
	if dp == 0 {
		goto A
	}
	aB = I
	aC = A
	aD = h
B:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	dw = m.G1
	if dw == 0 {
		goto E
	}
	bk = aC
F:
	aE = aB
	bl = bk
	bm = aD
	C = B
	D = i
	E = af
	F = J
G:
	dx = m.G1
	if dx == 0 {
		goto H
	}
	ah = aE
	K = bl
	x = bm
	y = w
I:
	dA = m.G1
	if K != 0 {
		goto J
	}
	bq = 1
K:
	if bq != 0 {
		goto L
	}
	bG = ah
	W = K
	bH = c
M:
	eW = m.G1
	if eW == 0 {
		goto N
	}
	bJ = bG
	bK = bH
O:
	L = bJ
	z = W
	X = bK
b:
	eZ = m.G1
	if eZ == 0 {
		goto P
	}
	ak = L
	al = X
Q:
	e0 = m.G1
	if e0 == 0 {
		goto R
	}
	aP = al
S:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(g == 8) != 0 {
		goto T
	}
U:
	aQ = aP
d:
	e3 = m.G1
	if e3 == 0 {
		goto V
	}
	aR = aQ
W:
	e4 = m.G1
	if e4 == 0 {
		goto X
	}
Y:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(g == 9) != 0 {
		goto Z
	}
c:
	m.StepsLeft = b
	return
k:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 48
	bQ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bY = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Y = b2
	G = bS
	H = bT
	aS = bU
	aT = bV
	c = bR
	aU = bW
	am = bX
	Z = bZ
	aV = bY
	aa = b0
	ab = b1
	goto l
a:
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = u
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 4
	fc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = t
	fd = m.G2
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = ff + 48
	m.StepsLeft = b
	return
m:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	g = b9
	goto n
o:
	aW = int32(uint32(Y) >> 9)
	aX = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aY = aX + 20
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aX+16))))
	if cb&1 == 0 {
		goto aa
	}
	an = aY
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = base.B2i32(uint32(aZ) <= uint32(aW))
	N = aZ
	h = an
	w = aW
	goto p
aa:
	cc = *(*int32)(unsafe.Add(a, uint32(aY)))
	an = cc
	goto ab
q:
	if ao == 0 {
		goto ac
	}
	if N != 0 {
		goto ad
	}
	a0 = 16
ae:
	O = a0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = O << 1
	ce = base.B2i32(uint32(O) <= uint32(w))
	if uint32(O) <= uint32(w) {
		O = a1
		goto af
	}
	ap = a1
	A = O
	aq = ce
	goto r
ac:
	aE = h
	bl = N
	bm = h
	C = am
	D = Z
	E = aa
	F = ab
	goto G
ad:
	a0 = N << 1
	goto ae
s:
	ac = 0
	cg = m.G1
	if cg == 2 {
		goto ag
	}
	ar = ac
	as = 8
	ad = 18084240
	a3 = ac
	a4 = ac
ah:
	cq = m.G1
	if cq == 2 {
		goto ai
	}
	a5 = ac
aj:
	cx = m.G1
	if cx == 0 {
		goto ak
	}
	au = a3
	av = a4
al:
	cC = m.G1
	a7 = 0
	if base.B2i32(cC == a7)|base.B2i32(a5 == a7) != 0 {
		goto am
	}
	a8 = ad
an:
	cF = m.G1
	if cF == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cP = m.G1
	if cP == 1 {
		k = ap
		l = A
		n = c
		o = h
		p = aq
		q = Z
		r = w
		s = aa
		t = ab
		u = 0
		goto a
	}
	i = a9
	goto t
ag:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 20
	ck = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(P)))
	cm = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(P)+8))
	co = *(*int32)(unsafe.Add(a, uint32(P)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(P)+16))
	ar = cl
	as = cm
	ad = cn
	a3 = cp
	a4 = co
	goto ah
ap:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = au
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	a9 = 0
	goto e
ai:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	a5 = cw
	goto aj
ak:
	cy = m.G0
	at = cy - 16
	m.G0 = at
	a6 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = a6
	cz = *(*int32)(unsafe.Add(a, uint32(a6+28)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+12)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+328)))
	au = cB
	av = at
	goto al
am:
	m.StepsLeft = b - 1
	cD = Fn4474(m, au, ar, as, ad)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto ap
	}
	a8 = cD
	goto an
ao:
	m.G0 = av + 16
	a9 = a8
	goto e
u:
	aw = i + 20
	ba = i + 16
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	bb = cR & 1
	if bb != 0 {
		goto aq
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aw)))
	bc = cS
ar:
	I = aw
	B = bc
	ax = bb
	J = ba
	goto v
aq:
	bc = aw
	goto ar
w:
	cU = m.G1
	if cU == 2 {
		goto as
	}
	ae = i
at:
	c1 = m.G1
	c2 = m.G1
	if c2 == 2 {
		goto au
	}
	bd = 0
av:
	if base.B2i32(c1 == 0)|base.B2i32(bd == 0) != 0 {
		goto aw
	}
ax:
	da = m.G1
	if da == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bg = 1
	dl = m.G1
	if dl == bg {
		k = I
		l = A
		n = c
		o = h
		p = B
		q = i
		r = w
		s = ax
		t = J
		u = bg
		goto a
	}
	ay = bf
	goto x
as:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	ae = c0
	goto at
az:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + be
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = ae
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + be
	bf = 0
	goto f
au:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bd = c8
	goto av
aw:
	m.StepsLeft = b - 1
	Fn6630(m, ae)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto az
	}
	goto ax
ay:
	bf = ae
	goto f
y:
	m.StepsLeft = b - 1
	dn = Fn4475(m, A, 4)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		k = I
		l = A
		n = c
		o = h
		p = B
		q = i
		r = w
		s = ay
		t = J
		u = 2
		goto a
	}
	af = dn
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	*(*int32)(unsafe.Add(a, uint32(B+4))) = af
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dq&1 == 0 {
		goto aA
	}
	az = I
aB:
	ds = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = ds << 2
	if ag == 0 {
		aA = h
		goto g
	}
	if ag == 0 {
		aA = h
		goto g
	}
	bh = 4
	dt = *(*int32)(unsafe.Add(a, uint32(az+bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(h+bh)))
	base.MemoryCopy(m, dt, bi, ag)
	aA = bi
g:
	aB = az
	aC = ag
	aD = aA
	goto B
aA:
	dr = *(*int32)(unsafe.Add(a, uint32(I)))
	az = dr
	goto aB
C:
	m.StepsLeft = b - 1
	Fn4544(m, i)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		k = aB
		l = aC
		n = c
		o = aD
		p = B
		q = i
		r = w
		s = af
		t = J
		u = 3
		goto a
	}
	goto D
E:
	bj = c + 8
	*(*int32)(unsafe.Add(a, uint32(bj))) = i
	bk = bj
	goto F
H:
	bn = w << 2
	bo = aE + 4
	dy = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = bn + dy
	dz = *(*int32)(unsafe.Add(a, uint32(bp)))
	ah = bp
	K = dz
	x = bo
	y = bn
	goto I
J:
	bq = dA
	goto K
L:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(g == 4) != 0 {
		goto aC
	}
	j = ah
aD:
	dE = m.G1
	if dE == 0 {
		goto aE
	}
aF:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(g == 5) != 0 {
		goto aG
	}
	e = K
aH:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(g == 6) != 0 {
		goto aI
	}
aJ:
	eQ = m.G1
	if eQ == 0 {
		goto aK
	}
	V = c
aL:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(g == 7) != 0 {
		goto aM
	}
aN:
	eV = m.G1
	if eV == 0 {
		L = j
		z = e
		X = V
		goto b
	}
	bG = j
	W = e
	bH = V
	goto M
aC:
	br = 1
	m.StepsLeft = b - 1
	dC = Fn4475(m, br, 4104)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == br {
		k = ah
		l = K
		n = c
		o = x
		p = C
		q = D
		r = y
		s = E
		t = F
		u = 4
		goto a
	}
	j = dC
	goto aD
aE:
	*(*int64)(unsafe.Add(a, uint32(j))) = 2199023256064
	goto aF
aG:
	R = 0
	dG = m.G1
	if dG == 2 {
		goto aO
	}
	aF = R
	aG = j
	T = 18084448
	bs = R
	bt = R
aP:
	dQ = m.G1
	if dQ == 2 {
		goto aQ
	}
	aH = R
aR:
	dX = m.G1
	if dX == 0 {
		goto aS
	}
	aJ = bs
	bv = R
	ai = bt
aT:
	d0 = m.G1
	if d0 == 0 {
		goto aU
	}
	aj = aF
aV:
	d2 = m.G1
	bw = 0
	if base.B2i32(d2 == bw)|base.B2i32(aH == bw) != 0 {
		goto aW
	}
aX:
	d4 = m.G1
	if d4 == 0 {
		goto aY
	}
	aK = aj
aZ:
	d5 = m.G1
	if d5 == 0 {
		goto a0
	}
	aL = ai
a1:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aH == 1) != 0 {
		goto a2
	}
	bz = T
a3:
	ec = m.G1
	if ec == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	em = m.G1
	if em == 1 {
		k = j
		l = K
		n = c
		o = x
		p = C
		q = D
		r = y
		s = E
		t = F
		u = 5
		goto a
	}
	e = bD
	goto aH
aO:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 20
	dK = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(S)))
	dM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(S)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(S)+16))
	aF = dL
	aG = dM
	T = dN
	bs = dP
	bt = dO
	goto aP
i:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = bC
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(U))) = bA
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = aJ
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 20
	bD = 0
	goto h
aQ:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	aH = dW
	goto aR
aS:
	dY = m.G0
	aI = dY - 16
	m.G0 = aI
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bu
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(T+60))))
	aJ = aI
	bv = base.B2i32(dZ&2 == 0)
	ai = bu
	goto aT
aU:
	if bv != 0 {
		aK = aF
		goto aZ
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[98]))
	aj = d1
	goto aV
aW:
	bx = 0
	m.StepsLeft = b - 1
	Fn3993(m, aj, 16910086, bx)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		bA = aj
		bB = ai
		bC = bx
		goto i
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	d6 = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6+12)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+328)))
	aL = d8
	goto a1
a2:
	m.StepsLeft = b - 1
	ea = Fn4471(m, aL, aK, 0, aG, T, 24)
	a = m.M
	b = m.StepsLeft
	by = 1
	eb = m.G1
	if eb == by {
		bA = aK
		bB = aL
		bC = by
		goto i
	}
	bz = ea
	goto a3
a4:
	m.G0 = aJ + 16
	bD = bz
	goto h
aI:
	eo = m.G1
	if eo == 2 {
		goto a5
	}
	aM = e
a6:
	ev = m.G1
	ew = m.G1
	if ew == 2 {
		goto a7
	}
	bE = 0
a8:
	if base.B2i32(ev == 0)|base.B2i32(bE == 0) != 0 {
		goto a9
	}
ba:
	eE = m.G1
	if eE == 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eP = m.G1
	if eP == 1 {
		k = j
		l = e
		n = c
		o = x
		p = C
		q = D
		r = y
		s = E
		t = F
		u = 6
		goto a
	}
	goto aJ
a5:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	aM = eu
	goto a6
bb:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bF = 4
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + bF
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = aM
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + bF
	goto j
a7:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bE = eC
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn6630(m, aM)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto bb
	}
	goto ba
aK:
	eR = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y+eR))) = e
	if e == 0 {
		L = j
		z = e
		X = c
		goto b
	}
	if e&3 != 0 {
		L = j
		z = e
		X = c
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c+8)))
	V = eS
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn4467(m, V, e)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		k = j
		l = e
		n = V
		o = x
		p = C
		q = D
		r = y
		s = E
		t = F
		u = 7
		goto a
	}
	goto aN
N:
	bI = W + 20
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(W+16))))
	aN = eX & 1
	if aN != 0 {
		L = bI
		z = W
		X = aN
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = eY
	bK = aN
	goto O
P:
	bL = L + Y&511<<3
	*(*int32)(unsafe.Add(a, uint32(bL+12))) = G
	ak = bL + 8
	al = base.B2i32(G == 0)
	goto Q
R:
	if al != 0 {
		aQ = al
		goto d
	}
	aO = G & 3
	if aO != 0 {
		aQ = aO
		goto d
	}
	aP = aO
	goto S
T:
	m.StepsLeft = b - 1
	Fn4467(m, z, G)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		k = ak
		l = z
		n = aP
		o = x
		p = C
		q = D
		r = y
		s = E
		t = F
		u = 8
		goto a
	}
	goto U
V:
	*(*int32)(unsafe.Add(a, uint32(ak))) = H
	aR = base.B2i32(H == 0)
	goto W
X:
	if aR != 0 {
		goto c
	}
	if H&3 != 0 {
		goto c
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4467(m, z, H)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		k = ak
		l = z
		n = aR
		o = x
		p = C
		q = D
		r = y
		s = E
		t = F
		u = 9
		goto a
	}
	goto c
	goto c
}
func Fn8042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bh, bi, bj, bk, bl, e, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var d, f, k, H, ap, I, aq, t, ar, bv, bw, bx, by, bz, bA, bB int32
	var l, bC, bD, as, at, u, v, n, bE, bF, bG, au, av, aw, ax, o int32
	var J, K, j, ay, az, bH, aA, bI, bJ, bK, bL, bM, p, bN, bO, bP int32
	var bQ, bR, bS, aB, i, aC, V, w, W, bT, bU, bV, bW, bX, bY, bZ int32
	var L, b0, aD, b1, N, O, b2, aE, b3, b4, q, b5, aF, aG, aH, g int32
	var r, P, aI, b6, Q, aJ, aK, aL, b7, b8, aM, b9, ca, cb, cc, cd int32
	var aN, ce, cf, X, aO, cg, ch, ci, cj, ck, cl, cm, aP, cn, co, R int32
	var cp, Y, Z, cq, aQ, cr, cs, ct, cu, cv, cw, cx, cy, aR, cz, cA int32
	var cB, aS, cC, cD, aT, cE, aU, cF, cG, cH, cI, cJ, aV, cK, cL, aa int32
	var aW, cM, cN, cO, cP, cQ, cR, cS, aX, cT, cU, S, cV, ab, ac, cW int32
	var aY, cX, cY, cZ, c0, c1, c2, c3, c4, aZ, c5, c6, c7, c8, c9, ad int32
	var ae, af, ag, ah, ai, da, db, dc, dd, de, df, s, dg, dh, di, dj int32
	var dk, dl, dm, dn, a0, a1, a2, T, x, y, do, dp, dq, z, dr, ds int32
	var a3, dt, du, a4, dv, dw, aj, ak, al, am, an, dx, dy, U, dz, dA int32
	var dB, a5, a6, a7, a8, a9, ba, dC, bb, dD, dE, dF, dG, dH, dI, dJ int32
	var bc, dK, dL, dM, dN, dO, dP, dQ, bd, dR, dS, ao, dT, be, bf, dU int32
	var dV, dW, dX, dY, dZ, d0, bg, d1, d2, d3, d4, d5, d6, d7, A, B int32
	var C, D, E, F, G, d8, d9, ea, eb, ec, ed, h, ee, ef, eg int32
	c = 0
	bh = m.G1
	if bh == 2 {
		goto g
	}
	d = l0
	f = l1
	k = l2
	H = c
	ap = c
	I = c
	aq = c
	t = c
	ar = c
h:
	bv = m.G1
	if bv == 2 {
		goto i
	}
	l = c
j:
	bC = m.G1
	if bC == 0 {
		goto k
	}
	u = ap
	v = aq
	n = ar
l:
	bE = m.G1
	bF = m.G1
	if bF != 0 {
		goto m
	}
	if u != 0 {
		aj = H
		ak = u
		al = I
		am = t
		an = n
		goto n
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if bG&2 != 0 {
		a5 = d
		a6 = H
		a7 = u
		a8 = I
		a9 = t
		ba = n
		goto o
	}
	au = f + 20
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = f + 16
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	o = aw
	J = av
	K = ax
	j = au
	ay = base.B2i32(av < ax)
p:
	if ay != 0 {
		goto q
	}
	az = 1
r:
	if az != 0 {
		goto s
	}
	T = J
	x = K
	y = n
t:
	do = m.G1
	if do == 0 {
		goto u
	}
	z = T
v:
	dr = m.G1
	if dr == 0 {
		goto w
	}
x:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
b:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
A:
	dw = m.G1
	if dw == 0 {
		goto B
	}
	aj = o
	ak = z
	al = x
	am = j
	an = y
n:
	dx = m.G1
	if dx == 0 {
		goto C
	}
	U = d
D:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(l == 3) != 0 {
		goto E
	}
F:
	dB = m.G1
	if dB == 0 {
		goto G
	}
	a5 = U
	a6 = aj
	a7 = ak
	a8 = al
	a9 = am
	ba = an
o:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(l == 4) != 0 {
		goto H
	}
I:
	d7 = m.G1
	if d7 == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 36
	bl = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(e)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	br = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+32))
	d = bm
	f = bn
	k = bo
	H = bu
	ap = bp
	I = bt
	aq = bq
	t = br
	ar = bs
	goto h
a:
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = G
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 4
	ed = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = B
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + 36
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
	l = bB
	goto j
k:
	bD = m.G0
	as = bD - 16
	m.G0 = as
	at = *(*int32)(unsafe.Add(a, uint32(f+28)))
	u = base.B2i32(at == 0)
	v = as
	n = at
	goto l
m:
	o = H
	J = u
	K = I
	j = t
	ay = t
	goto p
q:
	az = bE
	goto r
s:
	bH = m.G1
	aA = 0
	if base.B2i32(bH == aA)|base.B2i32(l == aA) != 0 {
		goto K
	}
L:
	dk = m.G1
	if dk != 0 {
		goto M
	}
	dl = *(*int32)(unsafe.Add(a, uint32(f+28)))
	dm = *(*int32)(unsafe.Add(a, uint32(j)))
	dn = *(*int32)(unsafe.Add(a, uint32(o)))
	a0 = dm
	a1 = dl
	a2 = dn
N:
	T = a0
	x = a2
	y = a1
	goto t
K:
	bI = m.G1
	if bI == 2 {
		goto O
	}
	aB = c
	i = f
	aC = c
	V = c
	w = c
	W = c
P:
	bT = m.G1
	if bT == 2 {
		goto Q
	}
	L = c
R:
	b0 = m.G1
	if b0 == 0 {
		goto S
	}
	N = aB
	O = aC
T:
	b2 = m.G1
	aE = 0
	if base.B2i32(b2 == aE)|base.B2i32(L == aE) != 0 {
		goto U
	}
	q = V
V:
	b5 = m.G1
	if b5 != 0 {
		goto W
	}
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	aG = *(*int32)(unsafe.Add(a, uint32(i+24)))
	aH = aF - aG
	g = aG
	r = aH
	P = aF
	aI = base.B2i32(1073741824 <= uint32(aH))
X:
	b6 = m.G1
	if aI|b6 == 0 {
		goto Y
	}
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(L == 1) != 0 {
		goto Z
	}
aa:
	cD = m.G1
	if cD == 0 {
		goto ab
	}
	aT = w
ac:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(L == 2) != 0 {
		goto ad
	}
ae:
	c9 = m.G1
	if c9 == 0 {
		goto af
	}
d:
	dj = m.G1
	if dj == 1 {
		A = d
		B = o
		C = J
		D = K
		E = j
		F = n
		G = 0
		goto a
	}
	goto L
O:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 24
	bM = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(p)))
	bO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aB = bO
	i = bN
	aC = bP
	V = bS
	w = bQ
	W = bR
	goto P
c:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = ai
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = ah
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 24
	goto d
Q:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	L = bZ
	goto R
S:
	aD = i + 16
	b1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	N = aD
	O = b1 << 1
	goto T
U:
	m.StepsLeft = b - 1
	b3 = Fn4537(m, O, 4)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		ad = N
		ae = O
		af = V
		ag = w
		ah = W
		ai = 0
		goto c
	}
	q = b3
	goto V
W:
	g = N
	r = O
	P = W
	aI = w
	goto X
Y:
	Q = *(*int32)(unsafe.Add(a, uint32(i+28)))
	if g == P {
		goto e
	}
	aJ = r << 2
	if aJ == 0 {
		goto e
	}
	base.MemoryCopy(m, q, g<<2+Q, aJ)
e:
	if 1073741824 <= uint32(g) {
		aT = Q
		goto ac
	}
	if g == 0 {
		goto f
	}
	aK = g << 2
	if aK == 0 {
		goto f
	}
	base.MemoryCopy(m, q+r<<2, Q, aK)
f:
	*(*int32)(unsafe.Add(a, uint32(i+24))) = 0
	*(*int32)(unsafe.Add(a, uint32(i+28))) = q
	m.StepsLeft = b - 1
	Fn4615(m, Q)
	a = m.M
	b = m.StepsLeft
	aL = i + 16
	b7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = b7 << 1
	goto d
Z:
	aM = 0
	b9 = m.G1
	if b9 == 2 {
		goto ag
	}
	X = 4
	aO = aM
ah:
	cg = m.G1
	if cg == 2 {
		goto ai
	}
	aP = aM
aj:
	cn = m.G1
	if cn == 0 {
		goto ak
	}
	Y = X
	Z = aO
al:
	cq = m.G1
	aQ = 0
	if base.B2i32(cq == aQ)|base.B2i32(aP == aQ) != 0 {
		goto am
	}
an:
	cs = m.G1
	if cs == 0 {
		goto ao
	}
ap:
	aS = 1
	cC = m.G1
	if cC == aS {
		ad = g
		ae = r
		af = q
		ag = w
		ah = P
		ai = aS
		goto c
	}
	goto aa
ag:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aN)))
	cf = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	X = ce
	aO = cf
	goto ah
aq:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = Y
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = Z
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 8
	goto ap
ai:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aP = cm
	goto aj
ak:
	co = m.G0
	R = co - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R))) = X
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = r
	cp = *(*int32)(unsafe.Add(a, _consts[7]))
	Y = cp
	Z = R
	goto al
am:
	m.StepsLeft = b - 1
	Fn3993(m, Y, 16959708, Z)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto aq
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aU = 0
	cF = m.G1
	if cF == 2 {
		goto ar
	}
	aa = 4
	aW = aU
as:
	cM = m.G1
	if cM == 2 {
		goto at
	}
	aX = aU
au:
	cT = m.G1
	if cT == 0 {
		goto av
	}
	ab = aa
	ac = aW
aw:
	cW = m.G1
	aY = 0
	if base.B2i32(cW == aY)|base.B2i32(aX == aY) != 0 {
		goto ax
	}
ay:
	cY = m.G1
	if cY == 0 {
		goto az
	}
aA:
	c8 = m.G1
	if c8 == 1 {
		ad = g
		ae = r
		af = q
		ag = aT
		ah = P
		ai = 2
		goto c
	}
	goto ae
ar:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 8
	cJ = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(aV)))
	cL = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	aa = cK
	aW = cL
	goto as
aB:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ab
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = ac
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 8
	goto aA
at:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aX = cS
	goto au
av:
	cU = m.G0
	S = cU - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S))) = aa
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = g
	cV = *(*int32)(unsafe.Add(a, _consts[7]))
	ab = cV
	ac = S
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn3993(m, ab, 16959708, ac)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto aB
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	a0 = J
	a1 = n
	a2 = K
	goto N
u:
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
	dp = *(*int32)(unsafe.Add(a, uint32(f+24)))
	dq = base.I32_rem_s(dp+T, x)
	*(*int32)(unsafe.Add(a, uint32(y+dq<<2))) = k
	z = base.B2i32(k == 0)
	goto v
w:
	if z != 0 {
		goto b
	}
	if k&3 != 0 {
		goto b
	}
	goto x
y:
	m.StepsLeft = b - 1
	Fn4467(m, d, k)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	dt = m.G1
	if dt == a3 {
		A = d
		B = o
		C = z
		D = x
		E = j
		F = y
		G = a3
		goto a
	}
	goto b
z:
	a4 = 1
	m.StepsLeft = b - 1
	Fn8044(m, f, a4)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == a4 {
		A = d
		B = o
		C = z
		D = x
		E = j
		F = y
		G = 2
		goto a
	}
	goto A
B:
	m.G0 = v + 16
	m.StepsLeft = b
	return d
C:
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	dy = *(*int32)(unsafe.Add(a, _consts[98]))
	U = dy
	goto D
E:
	m.StepsLeft = b - 1
	Fn3993(m, U, 16895963, v)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		A = U
		B = aj
		C = ak
		D = al
		E = am
		F = an
		G = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	bb = 0
	dD = m.G1
	if dD == 2 {
		goto aC
	}
	bc = bb
aD:
	dK = m.G1
	if dK == 2 {
		goto aE
	}
	bd = bb
aF:
	dR = m.G1
	if dR == 0 {
		goto aG
	}
	ao = bc
aH:
	dT = m.G1
	be = 0
	if base.B2i32(dT == be)|base.B2i32(bd == be) != 0 {
		goto aI
	}
aJ:
	dV = m.G1
	if dV == 0 {
		goto aK
	}
aL:
	d6 = m.G1
	if d6 == 1 {
		A = a5
		B = a6
		C = a7
		D = a8
		E = a9
		F = ba
		G = 4
		goto a
	}
	goto I
aC:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bc = dJ
	goto aD
aM:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = bf
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	bg = 4
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + bg
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = ao
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + bg
	goto aL
aE:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bd = dQ
	goto aF
aG:
	dS = *(*int32)(unsafe.Add(a, _consts[99]))
	ao = dS
	goto aH
aI:
	bf = 0
	m.StepsLeft = b - 1
	Fn3993(m, ao, 16898918, bf)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		goto aM
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8230(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bF, bG, bH, bI, bJ, am, bK, bL, bM, T, d, aM, bN, bO, bP int32
	var bQ, bR, bS, bT, U, bU, bV, aN, aO, C, bW, bX, bY, an, aP, bZ int32
	var aQ, aR, b0, b1, b2, D, b3, b4, b5, b6, b7, E, b8, b9, ca, cb int32
	var cc, e, F, G, aS, aT, cd, ce, cf, cg, ch, ci, cj, V, ck, cl int32
	var aU, s, H, cm, cn, aV, aW, ao, I, J, co, W, ap, aq, cp, aX int32
	var cq, cr, aY, cs, aZ, ct, X, cu, K, L, N, cv, a0, cw, cx, a1 int32
	var a2, a3, cy, cz, cA, ar, cB, cC, cD, as, at, au, av, cE, cF, cG int32
	var cH, cI, cJ, O, cK, cL, cM, a4, a5, cN, aw, cO, ax, cP, cQ, cR int32
	var cS, cT, cU, i, cV, cW, cX, cY, cZ, c0, t, a6, a7, f, Y, Z int32
	var c1, c2, c3, c4, c5, c6, c7, n, c8, a8, ay, aa, c, c9, a9, da int32
	var db, ab, dc, ac, P, o, p, dd, ba, de, df, ad, dg, bb, bc, az int32
	var dh, bd, di, dj, dk, dl, dm, aA, dn, be, do, dp, dq, dr, ds, dt int32
	var du, bf, dv, bg, dw, ae, dx, bh, bi, dy, dz, g, dA, bj, bk, bl int32
	var dB, bm, dC, dD, dE, dF, dG, dH, dI, aB, dJ, dK, dL, aC, dM, aD int32
	var dN, bn, dO, bo, j, dP, af, dQ, ag, dR, dS, ah, dT, bp, dU, dV int32
	var dW, dX, bq, aE, dY, br, bs, bt, bu, dZ, d0, aF, d1, d2, d3, u int32
	var v, w, x, y, z, d4, d5, d6, d7, d8, d9, k, ea, eb, ec, ed int32
	var ee, aG, aH, ef, eg, eh, ei, ej, ek, aI, el, em, en int32
	var bv, eo, ep, eq, bw, Q, bx, ai, aJ, by, aK, er, bz, q, aj, ak int64
	var R, es, et, r, bA, bB, l, aL, S, eu, bC, al, bD, bE, A, B int64
	h = 0
	bv = 0
	bF = m.G1
	if bF == 2 {
		goto k
	}
	T = l0
	d = l1
	aM = h
l:
	bN = m.G1
	if bN == 2 {
		goto m
	}
	U = h
n:
	bU = m.G1
	if bU == 0 {
		goto o
	}
	aO = h
	C = aM
p:
	bW = m.G1
	if bW == 0 {
		goto q
	}
r:
	bZ = m.G1
	aQ = 0
	if base.B2i32(bZ == aQ)|base.B2i32(U == aQ) != 0 {
		goto s
	}
t:
	b1 = m.G1
	if b1 == 0 {
		goto g
	}
u:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(U == 1) != 0 {
		goto v
	}
	aw = d
w:
	cO = m.G1
	if cO == 0 {
		goto x
	}
	ax = aw
y:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(U == 2) != 0 {
		goto z
	}
g:
	ee = m.G1
	if ee == 0 {
		goto A
	}
B:
	m.StepsLeft = b
	return
k:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 12
	bJ = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(am)))
	bL = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(am)+8))
	T = bK
	d = bL
	aM = bM
	goto l
b:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = aH
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = T
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = C
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 12
	m.StepsLeft = b
	return
m:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	U = bT
	goto n
o:
	bV = m.G0
	aN = bV - 16
	m.G0 = aN
	aO = base.B2i32(d == 0)
	C = aN
	goto p
q:
	if aO != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if bX&31 != 12 {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d+16)))
	an = bY & -2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an == 18085776 {
		goto u
	}
	aP = *(*int32)(unsafe.Add(a, uint32(an+52)))
	if aP != 0 {
		an = aP
		goto C
	}
c:
	goto r
s:
	aR = 0
	m.StepsLeft = b - 1
	Fn8228(m, T, d, aR)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		aG = d
		aH = aR
		goto b
	}
	goto t
v:
	D = 0
	b3 = m.G1
	if b3 == 2 {
		goto D
	}
	e = d
	F = D
	G = D
	aS = D
	aT = D
E:
	cd = m.G1
	if cd == 2 {
		goto F
	}
	V = D
G:
	ck = m.G1
	if ck == 0 {
		goto H
	}
	s = aS
	H = aT
I:
	cm = m.G1
	if cm == 0 {
		goto J
	}
	ao = F
	I = G
	J = s
K:
	co = m.G1
	if co == 0 {
		goto L
	}
	aq = ao
M:
	cp = m.G1
	aX = 0
	if base.B2i32(cp == aX)|base.B2i32(V == aX) != 0 {
		goto N
	}
O:
	cr = m.G1
	if cr == 0 {
		goto P
	}
	aY = aq
Q:
	cs = m.G1
	if cs == 0 {
		goto R
	}
	K = aY
	L = I
	N = J
d:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(V == 1) != 0 {
		goto S
	}
T:
	cx = m.G1
	if cx == 0 {
		goto U
	}
	a1 = K
	a2 = L
	a3 = N
V:
	cy = m.G1
	if cy == 0 {
		goto W
	}
	ar = a1
X:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(V == 2) != 0 {
		goto Y
	}
Z:
	cD = m.G1
	if cD == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a5 = 1
	cN = m.G1
	if cN == a5 {
		aG = d
		aH = a5
		goto b
	}
	aw = a4
	goto w
D:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 20
	b7 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(E)))
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(E)+16))
	e = b8
	F = b9
	G = cc
	aS = ca
	aT = cb
	goto E
e:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = av
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(O))) = e
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = at
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 20
	a4 = 0
	goto h
F:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	V = cj
	goto G
H:
	cl = m.G0
	aU = cl - 16
	m.G0 = aU
	s = base.B2i32(e == 0)
	H = aU
	goto I
J:
	if s != 0 {
		K = F
		L = G
		N = s
		goto d
	}
	if e&3 != 0 {
		K = F
		L = G
		N = s
		goto d
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)))
	if cn&31 != 12 {
		K = F
		L = G
		N = s
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aW = aV & -2
	ao = aW
	I = aV
	J = aW
	goto K
L:
	W = ao
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == 18085776 {
		aY = W
		goto Q
	}
	ap = *(*int32)(unsafe.Add(a, uint32(W+52)))
	if ap != 0 {
		W = ap
		goto ab
	}
	aq = ap
	goto M
N:
	m.StepsLeft = b - 1
	Fn4019(m, J, 18085776)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		as = aq
		at = I
		au = J
		av = 0
		goto e
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aZ = e + 20
	if I&1 == 0 {
		goto ac
	}
	X = aZ
ad:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(X+28))))
	if cu&14336 == 6144 {
		a1 = X
		a2 = I
		a3 = J
		goto V
	}
	m.G0 = H + 16
	a4 = X
	goto h
ac:
	ct = *(*int32)(unsafe.Add(a, uint32(aZ)))
	X = ct
	goto ad
S:
	m.StepsLeft = b - 1
	Fn4020(m, e, 16877298)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cw = m.G1
	if cw == a0 {
		as = K
		at = L
		au = N
		av = a0
		goto e
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	cz = *(*int32)(unsafe.Add(a, _consts[98]))
	m.StepsLeft = b - 1
	cA = Fn6057(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H))) = cA
	ar = cz
	goto X
Y:
	m.StepsLeft = b - 1
	Fn3993(m, ar, 16996176, H)
	a = m.M
	b = m.StepsLeft
	cC = m.G1
	if cC == 1 {
		as = ar
		at = a2
		au = a3
		av = 2
		goto e
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	eo = *(*int64)(unsafe.Add(a, uint32(aw)))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = eo
	ax = C + 8
	goto y
z:
	cQ = m.G1
	if cQ == 2 {
		goto ae
	}
	t = ax
	a6 = h
	a7 = h
	f = T
	Y = h
	Z = h
	bw = bv
	Q = bv
af:
	c1 = m.G1
	if c1 == 2 {
		goto ag
	}
	n = h
ah:
	c8 = m.G1
	if c8 == 0 {
		goto ai
	}
	aa = a6
	c = a7
	ai = bw
aj:
	c9 = m.G1
	a9 = 0
	if base.B2i32(c9 == a9)|base.B2i32(n == a9) != 0 {
		goto ak
	}
	ab = aa
al:
	dc = m.G1
	if dc == 0 {
		goto am
	}
	ac = t
	P = ab
	o = Y
	p = Z
	aK = ai
an:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(n == 1) != 0 {
		goto ao
	}
ap:
	df = m.G1
	if df == 0 {
		goto aq
	}
	ad = ac
	q = aK
	aj = Q
ar:
	dg = m.G1
	if dg == 0 {
		goto as
	}
	az = ad
	R = aj
at:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(n == 2) != 0 {
		goto au
	}
	aD = az
av:
	dN = m.G1
	if dN == 0 {
		j = aD
		S = R
		goto i
	}
	bn = aD
	aL = R
aw:
	dO = m.G1
	if dO != 0 {
		goto ax
	}
	bo = base.I32_wrap_i64(aL)
ay:
	j = bo
	S = aL
i:
	dP = m.G1
	if dP != 0 {
		goto az
	}
	af = base.B2i32(q&1 == 0)
aA:
	dQ = m.G1
	if dQ == 0 {
		goto aB
	}
	ag = af
aC:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(n == 3) != 0 {
		goto aD
	}
	bC = q
aE:
	ah = ag
	al = bC
aF:
	dT = m.G1
	if dT != 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = al
	bp = base.B2i32(j&1 == 0)
aH:
	dU = m.G1
	if bp|dU != 0 {
		goto aI
	}
	aE = j >> 1
aJ:
	dY = m.G1
	if dY == 0 {
		goto aK
	}
	br = aE
	bs = ah
	bt = o
	bu = p
	bD = al
	bE = S
aL:
	dZ = m.G1
	if dZ == 0 {
		goto aM
	}
	aF = f
aN:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(n == 5) != 0 {
		goto aO
	}
aP:
	d3 = m.G1
	if d3 == 0 {
		goto aQ
	}
j:
	ed = m.G1
	if ed == 1 {
		aG = ax
		aH = 2
		goto b
	}
	goto g
ae:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 40
	cU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	cW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ep = *(*int64)(unsafe.Add(a, uint32(i)+16))
	eq = *(*int64)(unsafe.Add(a, uint32(i)+24))
	cY = *(*int32)(unsafe.Add(a, uint32(i)+32))
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+36))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t = c0
	a6 = cX
	a7 = cW
	f = cV
	Y = cY
	Z = cZ
	bw = ep
	Q = eq
	goto af
a:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = z
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = y
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 40
	goto j
ag:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	n = c7
	goto ah
ai:
	a8 = m.G0
	ay = a8 + -64
	m.G0 = ay
	bx = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(ay)+24)) = bx
	aa = a8 + -40
	c = ay
	ai = bx
	goto aj
ak:
	m.StepsLeft = b - 1
	da = Fn8229(m, aa)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		u = t
		v = aa
		w = f
		x = Y
		y = Z
		A = ai
		B = Q
		z = 0
		goto a
	}
	ab = da
	goto al
am:
	if ab != 0 {
		br = t
		bs = ab
		bt = Y
		bu = Z
		bD = ai
		bE = Q
		goto aL
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aJ
	by = 2000000001
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = by
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aJ
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = by
	ac = c + 16
	P = c + 8
	o = c + 56
	p = c + 48
	aK = aJ
	goto an
ao:
	m.StepsLeft = b - 1
	Fn8223(m, ac, P, o, p)
	a = m.M
	b = m.StepsLeft
	ba = 1
	de = m.G1
	if de == ba {
		u = ac
		v = P
		w = f
		x = o
		y = p
		A = aK
		B = Q
		z = ba
		goto a
	}
	goto ap
aq:
	er = *(*int64)(unsafe.Add(a, uint32(c)+56))
	bz = *(*int64)(unsafe.Add(a, uint32(c)+48))
	ad = base.B2i32(bz&1 == 0)
	q = er
	aj = bz
	goto ar
as:
	if ad != 0 {
		bn = ad
		aL = aj
		goto aw
	}
	ak = aj >> 1
	bb = base.B2i32(2147483647 < uint64(ak+1073741824))
	if bb != 0 {
		az = bb
		R = ak
		goto at
	}
	bc = 1
	j = base.I32_wrap_i64(ak)<<(uint(bc)%32) | bc
	S = ak
	goto i
au:
	bd = 0
	di = m.G1
	if di == 2 {
		goto aR
	}
	r = R
	be = bd
	bA = 0
aS:
	do = m.G1
	if do == 2 {
		goto aT
	}
	bf = bd
aU:
	dv = m.G1
	if dv == 0 {
		goto aV
	}
	ae = be
	l = bA
aW:
	dx = m.G1
	bh = 0
	if base.B2i32(dx == bh)|base.B2i32(bf == bh) != 0 {
		goto aX
	}
	g = ae
aY:
	dA = m.G1
	if dA == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dM = m.G1
	if dM == 1 {
		u = az
		v = P
		w = f
		x = o
		y = p
		A = q
		B = R
		z = 2
		goto a
	}
	aD = aC
	goto av
aR:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 20
	dm = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dm)))
	es = *(*int64)(unsafe.Add(a, uint32(aA)))
	et = *(*int64)(unsafe.Add(a, uint32(aA)+12))
	dn = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	r = es
	be = dn
	bA = et
	goto aS
a0:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int64)(unsafe.Add(a, uint32(aB))) = r
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ae
	*(*int64)(unsafe.Add(a, uint32(aB)+12)) = l
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 20
	aC = 0
	goto f
aT:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bf = du
	goto aU
aV:
	if !(uint64(r+1073741824) <= 2147483647) {
		bB = r >> 63
		dw = *(*int32)(unsafe.Add(a, _consts[48]))
		ae = dw
		l = bB ^ r - bB
		goto aW
	}
	bg = 1
	aC = base.I32_wrap_i64(r)<<(uint(bg)%32) | bg
	goto f
aX:
	bi = 1
	m.StepsLeft = b - 1
	dy = Fn3252(m, ae, 2, bi)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == bi {
		goto a0
	}
	g = dy
	goto aY
aZ:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if bj&16384 != 0 {
		goto a1
	}
	dB = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int64)(unsafe.Add(a, uint32(dB))) = l
	if 4294967296 <= uint64(l) {
		goto a2
	}
	bm = base.B2i32(base.I32_wrap_i64(l) != 0)
a3:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bm
a4:
	if r < 0 {
		goto a5
	}
a6:
	aC = g
	goto f
a1:
	*(*int64)(unsafe.Add(a, uint32(g+12))) = l
	if base.I32_wrap_i64(l) != 0 {
		goto a7
	}
	bk = 0
a8:
	if 4294967296 <= uint64(l) {
		goto a9
	}
	bl = bk
ba:
	*(*int32)(unsafe.Add(a, uint32(g))) = bj&-16744449 | bl
	goto a4
a7:
	bk = 32768
	goto a8
a9:
	bl = 65536
	goto ba
a2:
	bm = 2
	goto a3
a5:
	dC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dC & -8193
	goto a6
ax:
	bo = bn
	goto ay
az:
	af = P
	goto aA
aB:
	if af == 0 {
		ah = af
		al = q >> 1
		goto aF
	}
	ag = base.I32_wrap_i64(q)
	goto aC
aD:
	m.StepsLeft = b - 1
	eu = Fn5928(m, ag)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		u = j
		v = ag
		w = f
		x = o
		y = p
		A = q
		B = S
		z = 3
		goto a
	}
	bC = eu
	goto aE
aG:
	bp = ah
	goto aH
aI:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(n == 4) != 0 {
		goto bb
	}
	bq = j
bc:
	aE = bq
	goto aJ
bb:
	m.StepsLeft = b - 1
	dW = Fn5901(m, j)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		u = j
		v = ah
		w = f
		x = o
		y = p
		A = al
		B = S
		z = 4
		goto a
	}
	bq = dW
	goto bc
aK:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aE
	m.G0 = c - -64
	goto j
aM:
	d0 = *(*int32)(unsafe.Add(a, _consts[7]))
	aF = d0
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn3993(m, aF, 16883940, 0)
	a = m.M
	b = m.StepsLeft
	d2 = m.G1
	if d2 == 1 {
		u = br
		v = bs
		w = aF
		x = bt
		y = bu
		A = bD
		B = bE
		z = 5
		goto a
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.G0 = C + 16
	goto B
}
func Fn8825(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, d0, d1, d2, d3, d4, A, d5, d6, d7, d8, d9, ea, eb, ec, u int32
	var e, d, ar, c, cv, cw, a9, ed, ee, ef, eg, eh, ei, ej, f, ek int32
	var el, cx, as, v, em, V, F, en, eo, cy, cz, ba, bb, cA, cB, cC int32
	var W, cD, X, Q, x, ep, cE, eq, cF, cG, er, es, et, eu, ev, bc int32
	var ew, ex, ey, at, G, cH, ez, eA, eB, eC, eD, eE, eF, au, eG, eH int32
	var bd, g, eI, cI, be, eJ, cJ, eK, eL, av, eM, eN, eO, aw, eP, eQ int32
	var cK, eR, bf, eS, ax, bg, eT, eU, eV, cL, eW, bh, bi, bj, eX, eY int32
	var eZ, e0, e1, e2, bk, e3, e4, e5, cM, e6, bl, e7, cN, e8, e9, Y int32
	var cO, fa, cP, fb, fc, fd, fe, ff, bm, fg, fh, fi, ay, H, cQ, fj int32
	var fk, fl, fm, fn, fo, fp, az, fq, fr, bn, h, fs, cR, bo, ft, cS int32
	var fu, fv, aA, fw, fx, fy, aB, fz, fA, cT, fB, bp, fC, aC, bq, fD int32
	var fE, fF, cU, fG, br, bs, bt, fH, fI, fJ, fK, fL, fM, bu, fN, fO int32
	var fP, cV, cW, fQ, bv, fR, cX, fS, fT, Z, cY, fU, cZ, fV, fW, fX int32
	var fY, fZ, bw, f0, f1, f2, aD, I, c0, f3, f4, f5, f6, f7, f8, f9 int32
	var aE, ga, gb, bx, i, gc, c1, by, gd, c2, ge, gf, aF, gg, gh, gi int32
	var aG, gj, gk, c3, gl, bz, gm, aH, bA, gn, gp, gq, c4, gr, bB, bC int32
	var bD, gs, gt, gu, gv, gw, gx, bE, gy, gz, gA, c5, gB, bF, gC, gD int32
	var c6, gE, bG, gF, bH, gG, c7, gH, gI, gJ, gK, gL, bI, gM, gN, gO int32
	var aI, J, c8, gP, gQ, gR, gS, gT, gU, gV, aJ, gW, gX, bJ, j, gY int32
	var c9, bK, gZ, da, g0, g1, aK, g2, g3, g4, aL, g5, g6, db, g7, bL int32
	var g8, aM, bM, g9, ha, hb, dc, hc, bN, bO, bP, hd, he, hf, hg, hh int32
	var hi, bQ, hj, hk, hl, dd, hm, de, R, aa, hn, df, dg, dh, di, bR int32
	var bS, bT, bU, ho, dj, hp, hq, hr, hs, ht, bV, hu, hv, hw, aN, K int32
	var dk, hx, hy, hz, hA, hB, hC, hD, aO, hE, hF, bW, k, hG, dl, bX int32
	var hH, dm, hI, hJ, aP, hK, hL, hM, aQ, hN, hO, dn, hP, bY, hQ, aR int32
	var bZ, hR, hS, hT, do, hU, b0, b1, b2, hV, hW, hX, hY, hZ, h0, b3 int32
	var h1, h2, h3, dp, h4, dq, L, y, B, b4, h5, h6, C, h7, aS, ab int32
	var h8, b5, h9, ia, ib, ic, id, aT, ie, ig, ih, ii, N, aU, dr, b6 int32
	var ij, ik, il, im, in, io, ip, b7, iq, ir, aV, is, ds, it, iu, z int32
	var iv, b8, iw, ix, dt, iy, iz, du, iA, dv, dw, dx, iB, iC, iD, iE int32
	var iF, iG, aW, iH, iI, iJ, b9, iK, ac, iL, iM, iN, ca, iO, cb, cc int32
	var iP, cd, iQ, iR, iS, iT, iU, ad, iV, iW, iX, iY, iZ, ae, aX, aY int32
	var dy, ce, i0, i1, i2, i3, i4, i5, i6, S, i7, i8, aZ, i9, dz, ja int32
	var jb, D, jc, jd, T, je, jf, dA, jg, a0, jh, ji, jj, cf, jk, jl int32
	var jm, cg, jn, jo, jp, dB, jq, af, ag, ah, ai, jr, js, jt, ju, jv int32
	var jw, aj, jx, jy, jz, dC, jA, dD, a1, ak, jB, jC, al, dE, jD, jE int32
	var jF, jG, jH, jI, jJ, jK, jL, jM, ch, jN, jO, jP, jQ, jR, jS, jT int32
	var jU, dF, jV, jW, jX, jY, jZ, j0, j1, dG, j2, j3, j4, j5, j6, j7 int32
	var j8, dH, ci, cj, ck, cl, cm, j9, ka, a2, kb, kc, kd, a3, am, an int32
	var w, O, ao, ke, kf, dI, ap, a4, kg, dJ, cn, kh, dK, co, cp, a5 int32
	var ki, kj, kk, a6, dL, dM, dN, dO, dP, dQ, kl, cq, km, dR, dS, dT int32
	var kn, cr, ko, kp, kq, kr, ks, dU, kt, ku, P, U, kv, kw, kx, ky int32
	var kz, kA, kB, a7, kC, kD, dV, kE, a8, kF, dW, kG, kH, cs, kI, dX int32
	var kJ, kK, dY, kL, kM, kN, kO, kP, kQ, kR, kS, ct, cu, kT, kU, kV int32
	var kW, kX, kY, dZ, kZ, k0, k1, k2, k3, l, n, o, p, q, r, s int32
	var t, k4, k5, k6, k7, k8, k9, E, la, lb, lc int32
	aq = 0
	d0 = m.G1
	if d0 == 2 {
		goto B
	}
	u = l0
	e = l1
	d = l2
	ar = l3
	c = l4
	cv = aq
	cw = aq
	a9 = aq
C:
	ed = m.G1
	if ed == 2 {
		goto D
	}
	f = aq
E:
	ek = m.G1
	if ek == 0 {
		goto F
	}
	as = cv
	v = cw
G:
	em = m.G1
	if em == 0 {
		goto H
	}
	X = u
	Q = as
	x = a9
I:
	ep = m.G1
	if X != 0 {
		goto J
	}
	cE = 1
K:
	if cE != 0 {
		goto L
	}
	cN = X
M:
	e8 = m.G1
	e9 = m.G1
	if e9 != 0 {
		goto N
	}
	Y = base.B2i32(c&2 == 0)
O:
	if Y != 0 {
		goto P
	}
	cO = 1
Q:
	if cO != 0 {
		goto R
	}
	cX = Y
S:
	fS = m.G1
	fT = m.G1
	if fT != 0 {
		goto T
	}
	Z = base.B2i32(c&8 == 0)
U:
	if Z != 0 {
		goto V
	}
	cY = 1
W:
	if cY != 0 {
		goto X
	}
	c6 = Z
Y:
	gE = m.G1
	if gE == 0 {
		goto Z
	}
	bH = c6
aa:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(f == 3) != 0 {
		goto ab
	}
	de = bH
ac:
	R = de
	aa = x
d:
	hn = m.G1
	if hn == 0 {
		goto ad
	}
	dh = Q
	di = v
ae:
	bR = R
	bS = dh
	bT = di
	bU = aa
af:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(f == 4) != 0 {
		goto ag
	}
	dq = bR
ah:
	L = dq
	y = bS
	B = bT
	b4 = bU
ai:
	h5 = m.G1
	if h5 == 0 {
		goto aj
	}
	C = b4
ak:
	h7 = m.G1
	if h7 == 0 {
		goto al
	}
	aS = e
	ab = d
am:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(f == 5) != 0 {
		goto an
	}
	ac = aS
ao:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(f == 6) != 0 {
		goto ap
	}
	ca = ab
aq:
	iO = m.G1
	if iO == 0 {
		a1 = ac
		ak = ca
		goto ar
	}
	cb = ac
	cc = ca
as:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(f == 7) != 0 {
		goto at
	}
	dD = cc
au:
	a1 = cb
	ak = dD
ar:
	jB = m.G1
	jC = m.G1
	if jC != 0 {
		goto av
	}
	al = c & 32
aw:
	if al != 0 {
		goto ax
	}
	dE = 1
ay:
	if dE != 0 {
		goto az
	}
aA:
	jF = m.G1
	if base.B2i32(jF == 0)|base.B2i32(f == 9) != 0 {
		goto aB
	}
aC:
	j8 = m.G1
	if j8 == 0 {
		goto aD
	}
	dH = al
	ci = a1
	cj = ak
	ck = y
	cl = B
	cm = C
aE:
	j9 = m.G1
	if j9 == 0 {
		goto aF
	}
	a2 = dH
aG:
	kb = m.G1
	if base.B2i32(kb == 0)|base.B2i32(f == 10) != 0 {
		goto aH
	}
aI:
	kd = m.G1
	if kd == 0 {
		goto aJ
	}
	a3 = a2
	am = ci
	an = cj
	w = ck
	O = cl
	ao = cm
e:
	ke = m.G1
	if ke == 0 {
		goto aK
	}
	cp = a3
	a5 = c
aL:
	ki = m.G1
	if base.B2i32(ki == 0)|base.B2i32(f == 11) != 0 {
		goto aM
	}
aN:
	kk = m.G1
	if kk == 0 {
		goto aO
	}
	a6 = cp
	dL = am
	dM = an
	dN = a5
	dO = w
	dP = O
	dQ = ao
aP:
	kl = m.G1
	if kl == 0 {
		goto aQ
	}
	dS = dL
	dT = dN
aR:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(f == 12) != 0 {
		goto aS
	}
aT:
	k3 = m.G1
	if k3 == 0 {
		goto aU
	}
	m.StepsLeft = b
	return
B:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 32
	d4 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(d4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(A)))
	d6 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ea = *(*int32)(unsafe.Add(a, uint32(A)+24))
	eb = *(*int32)(unsafe.Add(a, uint32(A)+28))
	ec = *(*int32)(unsafe.Add(a, uint32(A)+4))
	u = d5
	e = ec
	d = d6
	ar = d7
	c = d8
	cv = d9
	cw = ea
	a9 = eb
	goto C
a:
	k4 = m.G2
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = t
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 4
	k9 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(k9)))
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = s
	la = m.G2
	lb = m.G2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	*(*int32)(unsafe.Add(a, uint32(la))) = lc + 32
	m.StepsLeft = b
	return
D:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	f = ej
	goto E
F:
	el = m.G0
	cx = el - 16
	m.G0 = cx
	as = base.B2i32(e == 0)
	v = cx
	goto G
H:
	if as != 0 {
		dH = u
		ci = e
		cj = d
		ck = as
		cl = v
		cm = a9
		goto aE
	}
	V = *(*int32)(unsafe.Add(a, _consts[100]))
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F&255 != 14 {
		goto aV
	}
aW:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(u+84))))
	cy = eo & 2
	if cy == 0 {
		goto aX
	}
	cD = cy
aY:
	X = base.B2i32(c&1 == 0)
	Q = cD
	x = V
	goto I
aV:
	if F == 0 {
		a3 = u
		am = e
		an = d
		w = F
		O = v
		ao = V
		goto e
	}
	if F&3 != 0 {
		a3 = u
		am = e
		an = d
		w = F
		O = v
		ao = V
		goto e
	}
	en = *(*int32)(unsafe.Add(a, uint32(F)))
	if en&31 != 20 {
		a3 = u
		am = e
		an = d
		w = F
		O = v
		ao = V
		goto e
	}
	goto aW
aX:
	cz = u + 104
	m.StepsLeft = b - 1
	Fn8091(m, cz)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(cz)))
	bb = *(*int32)(unsafe.Add(a, uint32(u+100)))
	if uint32(ba) < uint32(bb) {
		goto aZ
	}
	cA = (ba-bb)>>2 + 1
a0:
	cB = *(*int32)(unsafe.Add(a, uint32(u+108)))
	cC = int32(uint32(cB) >> 2)
	if cC == 0 {
		goto a1
	}
	if uint32(cB) < 8196 {
		goto a2
	}
	W = base.B2i32(uint32(cC-2048) < uint32(cA))
n:
	if W != 0 {
		a6 = u
		dL = e
		dM = d
		dN = c
		dO = W
		dP = v
		dQ = V
		goto aP
	}
	cD = W
	goto aY
aZ:
	cA = (bb - ba) >> 2
	goto a0
a1:
	W = 0
	goto n
a2:
	W = 1
	goto n
J:
	cE = ep
	goto K
L:
	eq = m.G1
	cF = 0
	if base.B2i32(eq == cF)|base.B2i32(f == cF) != 0 {
		goto a3
	}
	bl = X
a4:
	e7 = m.G1
	if e7 == 0 {
		R = bl
		aa = x
		goto d
	}
	cN = bl
	goto M
a3:
	cG = 0
	er = m.G1
	if er == 2 {
		goto a5
	}
	at = 16819713
	G = 41
	cH = cG
a6:
	ez = m.G1
	if ez == 2 {
		goto a7
	}
	au = cG
a8:
	eG = m.G1
	if eG == 0 {
		goto a9
	}
	g = cH
ba:
	eI = m.G1
	if eI == 0 {
		goto bb
	}
	be = at
bc:
	eJ = m.G1
	cJ = 0
	if base.B2i32(eJ == cJ)|base.B2i32(au == cJ) != 0 {
		goto bd
	}
be:
	eL = m.G1
	if eL == 0 {
		goto bf
	}
	av = be
o:
	eM = m.G1
	if eM == 0 {
		goto bg
	}
	aw = av
bh:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(au == 1) != 0 {
		goto bi
	}
	bf = aw
bj:
	eS = m.G1
	if eS == 0 {
		goto bk
	}
	ax = bf
	bg = G
bl:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(au == 2) != 0 {
		goto bm
	}
	cL = ax
bn:
	eW = m.G1
	if eW == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	e6 = m.G1
	if e6 == 1 {
		l = X
		n = e
		o = d
		p = c
		q = Q
		r = v
		s = x
		t = 0
		goto a
	}
	bl = cM
	goto a4
a5:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 12
	ev = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bc)))
	ex = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	ey = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	at = ew
	G = ey
	cH = ex
	goto a6
f:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = bj
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bh
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = g
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 12
	cM = 0
	goto p
a7:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	au = eF
	goto a8
a9:
	eH = m.G0
	bd = eH - 32
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = 1610612736
	g = bd
	goto ba
bb:
	if at != 0 {
		av = at
		goto o
	}
	cI = 17013876
	if G == 0 {
		av = cI
		goto o
	}
	be = cI
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == 1 {
		bh = be
		bi = G
		bj = 0
		goto f
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = G
	eN = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = eN
	eO = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+30)) = uint16(eO)
	aw = g + 4
	goto bh
bi:
	m.StepsLeft = b - 1
	eQ = Fn7529(m, aw)
	a = m.M
	b = m.StepsLeft
	cK = 1
	eR = m.G1
	if eR == cK {
		bh = aw
		bi = G
		bj = cK
		goto f
	}
	bf = eQ
	goto bj
bk:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bf
	ax = g + 4
	bg = g + 30
	goto bl
bm:
	m.StepsLeft = b - 1
	eU = Fn7513(m, 18726576, ax, bg)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		bh = ax
		bi = bg
		bj = 2
		goto f
	}
	cL = eU
	goto bn
bo:
	m.G0 = g + 32
	cM = cL
	goto p
N:
	Y = cN
	goto O
P:
	cO = e8
	goto Q
R:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(f == 1) != 0 {
		goto bp
	}
	bv = Y
bq:
	fR = m.G1
	if fR == 0 {
		R = bv
		aa = x
		goto d
	}
	cX = bv
	goto S
bp:
	cP = 0
	fb = m.G1
	if fb == 2 {
		goto br
	}
	ay = 16819755
	H = 43
	cQ = cP
bs:
	fj = m.G1
	if fj == 2 {
		goto bt
	}
	az = cP
bu:
	fq = m.G1
	if fq == 0 {
		goto bv
	}
	h = cQ
bw:
	fs = m.G1
	if fs == 0 {
		goto bx
	}
	bo = ay
by:
	ft = m.G1
	cS = 0
	if base.B2i32(ft == cS)|base.B2i32(az == cS) != 0 {
		goto bz
	}
bA:
	fv = m.G1
	if fv == 0 {
		goto bB
	}
	aA = bo
q:
	fw = m.G1
	if fw == 0 {
		goto bC
	}
	aB = aA
bD:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(az == 1) != 0 {
		goto bE
	}
	bp = aB
bF:
	fC = m.G1
	if fC == 0 {
		goto bG
	}
	aC = bp
	bq = H
bH:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(az == 2) != 0 {
		goto bI
	}
	cU = aC
bJ:
	fG = m.G1
	if fG == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cW = 1
	fQ = m.G1
	if fQ == cW {
		l = Y
		n = e
		o = d
		p = c
		q = Q
		r = v
		s = x
		t = cW
		goto a
	}
	bv = cV
	goto bq
br:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 12
	ff = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(bm)))
	fh = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	ay = fg
	H = fi
	cQ = fh
	goto bs
g:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = bt
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = br
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = h
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 12
	cV = 0
	goto r
bt:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	az = fp
	goto bu
bv:
	fr = m.G0
	bn = fr - 32
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = 1610612736
	h = bn
	goto bw
bx:
	if ay != 0 {
		aA = ay
		goto q
	}
	cR = 17013876
	if H == 0 {
		aA = cR
		goto q
	}
	bo = cR
	goto by
bz:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		br = bo
		bs = H
		bt = 0
		goto g
	}
	goto bA
bB:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aA
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	fx = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = fx
	fy = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+30)) = uint16(fy)
	aB = h + 4
	goto bD
bE:
	m.StepsLeft = b - 1
	fA = Fn7529(m, aB)
	a = m.M
	b = m.StepsLeft
	cT = 1
	fB = m.G1
	if fB == cT {
		br = aB
		bs = H
		bt = cT
		goto g
	}
	bp = fA
	goto bF
bG:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = bp
	aC = h + 4
	bq = h + 30
	goto bH
bI:
	m.StepsLeft = b - 1
	fE = Fn7513(m, 18726576, aC, bq)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		br = aC
		bs = bq
		bt = 2
		goto g
	}
	cU = fE
	goto bJ
bK:
	m.G0 = h + 32
	cV = cU
	goto r
T:
	Z = cX
	goto U
V:
	cY = fS
	goto W
X:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(f == 2) != 0 {
		goto bL
	}
	bF = Z
bM:
	gC = m.G1
	if gC == 0 {
		goto bN
	}
	c6 = bF
	goto Y
bL:
	cZ = 0
	fV = m.G1
	if fV == 2 {
		goto bO
	}
	aD = 16819847
	I = 54
	c0 = cZ
bP:
	f3 = m.G1
	if f3 == 2 {
		goto bQ
	}
	aE = cZ
bR:
	ga = m.G1
	if ga == 0 {
		goto bS
	}
	i = c0
bT:
	gc = m.G1
	if gc == 0 {
		goto bU
	}
	by = aD
bV:
	gd = m.G1
	c2 = 0
	if base.B2i32(gd == c2)|base.B2i32(aE == c2) != 0 {
		goto bW
	}
bX:
	gf = m.G1
	if gf == 0 {
		goto bY
	}
	aF = by
s:
	gg = m.G1
	if gg == 0 {
		goto bZ
	}
	aG = aF
b0:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(aE == 1) != 0 {
		goto b1
	}
	bz = aG
b2:
	gm = m.G1
	if gm == 0 {
		goto b3
	}
	aH = bz
	bA = I
b4:
	gn = m.G1
	if base.B2i32(gn == 0)|base.B2i32(aE == 2) != 0 {
		goto b5
	}
	c4 = aH
b6:
	gr = m.G1
	if gr == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gB = m.G1
	if gB == 1 {
		l = Z
		n = e
		o = d
		p = c
		q = Q
		r = v
		s = x
		t = 2
		goto a
	}
	bF = c5
	goto bM
bO:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 12
	fZ = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(bw)))
	f1 = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	aD = f0
	I = f2
	c0 = f1
	goto bP
h:
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = bD
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 4
	gx = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bB
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(bE)+8)) = i
	gy = m.G2
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = gA + 12
	c5 = 0
	goto t
bQ:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	aE = f9
	goto bR
bS:
	gb = m.G0
	bx = gb - 32
	m.G0 = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = 1610612736
	i = bx
	goto bT
bU:
	if aD != 0 {
		aF = aD
		goto s
	}
	c1 = 17013876
	if I == 0 {
		aF = c1
		goto s
	}
	by = c1
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		bB = by
		bC = I
		bD = 0
		goto h
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = I
	gh = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = gh
	gi = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+30)) = uint16(gi)
	aG = i + 4
	goto b0
b1:
	m.StepsLeft = b - 1
	gk = Fn7529(m, aG)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	gl = m.G1
	if gl == c3 {
		bB = aG
		bC = I
		bD = c3
		goto h
	}
	bz = gk
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = bz
	aH = i + 4
	bA = i + 30
	goto b4
b5:
	m.StepsLeft = b - 1
	gp = Fn7513(m, 18726576, aH, bA)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		bB = aH
		bC = bA
		bD = 2
		goto h
	}
	c4 = gp
	goto b6
b7:
	m.G0 = i + 32
	c5 = c4
	goto t
bN:
	gD = *(*int32)(unsafe.Add(a, _consts[101]))
	R = bF
	aa = gD
	goto d
Z:
	bG = c & 16
	if bG != 0 {
		bH = bG
		goto aa
	}
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	bR = bG
	bS = gF
	bT = c & 4
	bU = x
	goto af
ab:
	c7 = 0
	gH = m.G1
	if gH == 2 {
		goto b8
	}
	aI = 16819799
	J = 47
	c8 = c7
b9:
	gP = m.G1
	if gP == 2 {
		goto ca
	}
	aJ = c7
cb:
	gW = m.G1
	if gW == 0 {
		goto cc
	}
	j = c8
cd:
	gY = m.G1
	if gY == 0 {
		goto ce
	}
	bK = aI
cf:
	gZ = m.G1
	da = 0
	if base.B2i32(gZ == da)|base.B2i32(aJ == da) != 0 {
		goto cg
	}
ch:
	g1 = m.G1
	if g1 == 0 {
		goto ci
	}
	aK = bK
u:
	g2 = m.G1
	if g2 == 0 {
		goto cj
	}
	aL = aK
ck:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(aJ == 1) != 0 {
		goto cl
	}
	bL = aL
cm:
	g8 = m.G1
	if g8 == 0 {
		goto cn
	}
	aM = bL
	bM = J
co:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(aJ == 2) != 0 {
		goto cp
	}
	dc = aM
cq:
	hc = m.G1
	if hc == 0 {
		goto cr
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hm = m.G1
	if hm == 1 {
		l = bH
		n = e
		o = d
		p = c
		q = Q
		r = v
		s = x
		t = 3
		goto a
	}
	de = dd
	goto ac
b8:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 12
	gL = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(gL)))
	gM = *(*int32)(unsafe.Add(a, uint32(bI)))
	gN = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	gO = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	aI = gM
	J = gO
	c8 = gN
	goto b9
i:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = bP
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bN
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = j
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 12
	dd = 0
	goto v
ca:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 4
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	aJ = gV
	goto cb
cc:
	gX = m.G0
	bJ = gX - 32
	m.G0 = bJ
	*(*int32)(unsafe.Add(a, uint32(bJ)+12)) = 1610612736
	j = bJ
	goto cd
ce:
	if aI != 0 {
		aK = aI
		goto u
	}
	c9 = 17013876
	if J == 0 {
		aK = c9
		goto u
	}
	bK = c9
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	g0 = m.G1
	if g0 == 1 {
		bN = bK
		bO = J
		bP = 0
		goto i
	}
	goto ch
ci:
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aK
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = J
	g3 = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g3
	g4 = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+30)) = uint16(g4)
	aL = j + 4
	goto ck
cl:
	m.StepsLeft = b - 1
	g6 = Fn7529(m, aL)
	a = m.M
	b = m.StepsLeft
	db = 1
	g7 = m.G1
	if g7 == db {
		bN = aL
		bO = J
		bP = db
		goto i
	}
	bL = g6
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bL
	aM = j + 4
	bM = j + 30
	goto co
cp:
	m.StepsLeft = b - 1
	ha = Fn7513(m, 18726576, aM, bM)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		bN = aM
		bO = bM
		bP = 2
		goto i
	}
	dc = ha
	goto cq
cr:
	m.G0 = j + 32
	dd = dc
	goto v
ad:
	df = c & 12
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	if R != 0 {
		L = R
		y = dg
		B = df
		b4 = aa
		goto ai
	}
	dh = dg
	di = df
	goto ae
ag:
	dj = 0
	hp = m.G1
	if hp == 2 {
		goto cs
	}
	aN = 16819902
	K = 36
	dk = dj
ct:
	hx = m.G1
	if hx == 2 {
		goto cu
	}
	aO = dj
cv:
	hE = m.G1
	if hE == 0 {
		goto cw
	}
	k = dk
cx:
	hG = m.G1
	if hG == 0 {
		goto cy
	}
	bX = aN
cz:
	hH = m.G1
	dm = 0
	if base.B2i32(hH == dm)|base.B2i32(aO == dm) != 0 {
		goto cA
	}
cB:
	hJ = m.G1
	if hJ == 0 {
		goto cC
	}
	aP = bX
w:
	hK = m.G1
	if hK == 0 {
		goto cD
	}
	aQ = aP
cE:
	hN = m.G1
	if base.B2i32(hN == 0)|base.B2i32(aO == 1) != 0 {
		goto cF
	}
	bY = aQ
cG:
	hQ = m.G1
	if hQ == 0 {
		goto cH
	}
	aR = bY
	bZ = K
cI:
	hR = m.G1
	if base.B2i32(hR == 0)|base.B2i32(aO == 2) != 0 {
		goto cJ
	}
	do = aR
cK:
	hU = m.G1
	if hU == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	h4 = m.G1
	if h4 == 1 {
		l = bR
		n = e
		o = d
		p = c
		q = bS
		r = bT
		s = bU
		t = 4
		goto a
	}
	dq = dp
	goto ah
cs:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 12
	ht = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(bV)))
	hv = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	aN = hu
	K = hw
	dk = hv
	goto ct
j:
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = b2
	hX = m.G2
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = hZ + 4
	h0 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b0
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(b3)+8)) = k
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 + 12
	dp = 0
	goto x
cu:
	hy = m.G2
	hz = m.G2
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hy))) = hA - 4
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	aO = hD
	goto cv
cw:
	hF = m.G0
	bW = hF - 32
	m.G0 = bW
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = 1610612736
	k = bW
	goto cx
cy:
	if aN != 0 {
		aP = aN
		goto w
	}
	dl = 17013876
	if K == 0 {
		aP = dl
		goto w
	}
	bX = dl
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn4017(m, 16908895, 755, 16820388, 16952126)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		b0 = bX
		b1 = K
		b2 = 0
		goto j
	}
	goto cB
cC:
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = -1065345019
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aP
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = K
	hL = *(*int32)(unsafe.Add(a, _consts[22]))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = hL
	hM = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+30)) = uint16(hM)
	aQ = k + 4
	goto cE
cF:
	m.StepsLeft = b - 1
	hO = Fn7529(m, aQ)
	a = m.M
	b = m.StepsLeft
	dn = 1
	hP = m.G1
	if hP == dn {
		b0 = aQ
		b1 = K
		b2 = dn
		goto j
	}
	bY = hO
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = bY
	aR = k + 4
	bZ = k + 30
	goto cI
cJ:
	m.StepsLeft = b - 1
	hS = Fn7513(m, 18726576, aR, bZ)
	a = m.M
	b = m.StepsLeft
	hT = m.G1
	if hT == 1 {
		b0 = aR
		b1 = bZ
		b2 = 2
		goto j
	}
	do = hS
	goto cK
cL:
	m.G0 = k + 32
	dp = do
	goto x
aj:
	h6 = *(*int32)(unsafe.Add(a, _consts[100]))
	C = base.B2i32(b4 != h6)
	goto ak
al:
	if C != 0 {
		cb = e
		cc = d
		goto as
	}
	aS = e - 1
	ab = d + 4
	goto am
an:
	b5 = 0
	h9 = m.G1
	if h9 == 2 {
		goto cM
	}
	N = aS
	aU = ab
	dr = b5
	b6 = b5
cN:
	ij = m.G1
	if ij == 2 {
		goto cO
	}
	b7 = b5
cP:
	iq = m.G1
	if iq == 0 {
		goto cQ
	}
	aV = dr
cR:
	is = m.G1
	ds = 0
	if base.B2i32(is == ds)|base.B2i32(b7 == ds) != 0 {
		goto cS
	}
	z = aV
cT:
	iv = m.G1
	if iv != 0 {
		goto cU
	}
	b8 = base.B2i32(N <= 0)
cV:
	iw = m.G1
	if iw == 0 {
		goto cW
	}
cX:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(b7 == 1) != 0 {
		goto cY
	}
cZ:
	iz = m.G1
	if iz == 0 {
		goto c0
	}
k:
	iA = m.G1
	if iA == 0 {
		goto c1
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	iK = m.G1
	if iK == 1 {
		l = L
		n = aS
		o = ab
		p = c
		q = y
		r = B
		s = C
		t = 5
		goto a
	}
	ac = b9
	goto ao
cM:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 16
	id = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(aT)))
	ig = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	ii = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	N = ie
	aU = ii
	dr = ig
	b6 = ih
	goto cN
y:
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = dx
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 4
	iG = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = N
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = dv
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = dw
	iH = m.G2
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iJ + 16
	b9 = 0
	goto l
cO:
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im - 4
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	b7 = ip
	goto cP
cQ:
	ir = *(*int32)(unsafe.Add(a, _consts[46]))
	aV = ir
	goto cR
cS:
	m.StepsLeft = b - 1
	it = Fn3063(m, aV, N)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
		dv = aV
		dw = b6
		dx = 0
		goto y
	}
	z = it
	goto cT
cU:
	b8 = b6
	goto cV
cW:
	if b8 != 0 {
		goto k
	}
	if aU == 0 {
		goto k
	}
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn3067(m, z, 0, N, aU, z)
	a = m.M
	b = m.StepsLeft
	dt = 1
	iy = m.G1
	if iy == dt {
		dv = z
		dw = b8
		dx = dt
		goto y
	}
	goto cZ
c0:
	du = *(*int32)(unsafe.Add(a, uint32(z)))
	if du&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(z+12))) = N
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = du&-4161537 | N<<15
	b9 = z
	goto l
c1:
	b9 = z
	goto l
ap:
	m.StepsLeft = b - 1
	iM = Fn4035(m, L, ar, y, ac, B)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		l = L
		n = ac
		o = ab
		p = c
		q = y
		r = B
		s = C
		t = 6
		goto a
	}
	ca = iM
	goto aq
at:
	cd = 0
	iQ = m.G1
	if iQ == 2 {
		goto c2
	}
	ae = L
	aX = ar
	aY = y
	dy = cd
	ce = cd
c3:
	i0 = m.G1
	if i0 == 2 {
		goto c4
	}
	S = cd
c5:
	i7 = m.G1
	if i7 == 0 {
		goto c6
	}
	aZ = dy
c7:
	i9 = m.G1
	dz = 0
	if base.B2i32(i9 == dz)|base.B2i32(S == dz) != 0 {
		goto c8
	}
	D = aZ
c9:
	jc = m.G1
	if jc == 0 {
		goto da
	}
	T = ce
db:
	je = m.G1
	if base.B2i32(je == 0)|base.B2i32(S == 1) != 0 {
		goto dc
	}
	a0 = ae
dd:
	jh = m.G1
	if base.B2i32(jh == 0)|base.B2i32(S == 2) != 0 {
		goto de
	}
	cf = a0
df:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(S == 3) != 0 {
		goto dg
	}
	cg = cf
dh:
	jn = m.G1
	if base.B2i32(jn == 0)|base.B2i32(S == 4) != 0 {
		goto di
	}
	dB = cg
dj:
	jq = m.G1
	if jq == 0 {
		goto dk
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	jA = m.G1
	if jA == 1 {
		l = L
		n = cb
		o = cc
		p = c
		q = y
		r = B
		s = C
		t = 7
		goto a
	}
	dD = dC
	goto au
c2:
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT - 20
	iU = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(iU)))
	iV = *(*int32)(unsafe.Add(a, uint32(ad)))
	iW = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	iX = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	iY = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ae = iV
	aX = iZ
	aY = iW
	dy = iX
	ce = iY
	goto c3
b:
	jr = m.G2
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ai
	jt = m.G2
	ju = m.G2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	*(*int32)(unsafe.Add(a, uint32(jt))) = jv + 4
	jw = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(jw)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = af
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = ah
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 20
	dC = 0
	goto z
c4:
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 - 4
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	S = i6
	goto c5
c6:
	i8 = *(*int32)(unsafe.Add(a, _consts[101]))
	aZ = i8
	goto c7
c8:
	m.StepsLeft = b - 1
	ja = Fn6068(m, aZ)
	a = m.M
	b = m.StepsLeft
	jb = m.G1
	if jb == 1 {
		af = ae
		ag = aZ
		ah = ce
		ai = 0
		goto b
	}
	D = ja
	goto c9
da:
	jd = *(*int32)(unsafe.Add(a, _consts[102]))
	T = jd
	goto db
dc:
	m.StepsLeft = b - 1
	jf = Fn4033(m, T, ae, aX, aY)
	a = m.M
	b = m.StepsLeft
	dA = 1
	jg = m.G1
	if jg == dA {
		af = ae
		ag = D
		ah = T
		ai = dA
		goto b
	}
	a0 = jf
	goto dd
de:
	m.StepsLeft = b - 1
	ji = Fn8500(m, D, 3601, a0)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == 1 {
		af = a0
		ag = D
		ah = T
		ai = 2
		goto b
	}
	cf = ji
	goto df
dg:
	m.StepsLeft = b - 1
	jl = Fn8500(m, D, 3537, 2)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		af = cf
		ag = D
		ah = T
		ai = 3
		goto b
	}
	cg = jl
	goto dh
di:
	m.StepsLeft = b - 1
	jo = Fn4034(m, D, aX, aY)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		af = cg
		ag = D
		ah = T
		ai = 4
		goto b
	}
	dB = jo
	goto dj
dk:
	dC = dB
	goto z
av:
	al = L
	goto aw
ax:
	dE = jB
	goto ay
az:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(f == 8) != 0 {
		goto dl
	}
dm:
	goto aA
dl:
	m.StepsLeft = b - 1
	Fn8787(m)
	a = m.M
	b = m.StepsLeft
	jE = m.G1
	if jE == 1 {
		l = al
		n = a1
		o = ak
		p = c
		q = y
		r = B
		s = C
		t = 8
		goto a
	}
	goto dm
aB:
	jG = m.G1
	if jG == 2 {
		goto dn
	}
	ch = ak
do:
	jN = m.G1
	jO = m.G1
	if jO == 2 {
		goto dp
	}
	dF = 0
dq:
	if base.B2i32(jN == 0)|base.B2i32(dF == 0) != 0 {
		goto dr
	}
ds:
	jW = m.G1
	if jW == 0 {
		goto dt
	}
du:
	j7 = m.G1
	if j7 == 1 {
		l = al
		n = a1
		o = ak
		p = c
		q = y
		r = B
		s = C
		t = 9
		goto a
	}
	goto aC
dn:
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ - 4
	jK = m.G2
	jL = *(*int32)(unsafe.Add(a, uint32(jK)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	ch = jM
	goto do
dv:
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jY))) = 0
	jZ = m.G2
	j0 = m.G2
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)))
	dG = 4
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j1 + dG
	j2 = m.G2
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)))
	*(*int32)(unsafe.Add(a, uint32(j3))) = ch
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + dG
	goto du
dp:
	jP = m.G2
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jR - 4
	jS = m.G2
	jT = *(*int32)(unsafe.Add(a, uint32(jS)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	dF = jU
	goto dq
dr:
	m.StepsLeft = b - 1
	Fn4134(m, ch, 6, 10)
	a = m.M
	b = m.StepsLeft
	jV = m.G1
	if jV == 1 {
		goto dv
	}
	goto ds
dt:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	ka = *(*int32)(unsafe.Add(a, _consts[7]))
	a2 = ka
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3993(m, a2, 16845667, 0)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == 1 {
		l = a2
		n = ci
		o = cj
		p = c
		q = ck
		r = cl
		s = cm
		t = 10
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	kf = *(*int32)(unsafe.Add(a, _consts[7]))
	if w == 0 {
		goto A
	}
	if w&3 != 0 {
		goto A
	}
	ap = w + 4
c:
	a4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if a4 == 0 {
		goto dw
	}
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if kg&8220 != 0 {
		goto dx
	}
	dK = a4
dy:
	co = dK
dz:
	*(*int32)(unsafe.Add(a, uint32(O))) = co
	cp = co
	a5 = kf
	goto aL
A:
	switch w {
	case 0:
		ap = 18725124
		goto c
	default:
	case 2:
		goto dA
	case 6:
		goto dB
	}
	if w&1 != 0 {
		goto dC
	}
	dI = 18726620
dD:
	ap = dI
	goto c
dB:
	ap = 18725120
	goto c
dA:
	ap = 18725116
	goto c
dC:
	dI = 18725052
	goto dD
dw:
	co = 0
	goto dz
dx:
	dJ = a4
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(dJ+20)))
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(cn))))
	if kh&8220 != 0 {
		dJ = cn
		goto dE
	}
	dK = cn
	goto dy
aM:
	m.StepsLeft = b - 1
	Fn3993(m, a5, 16845355, O)
	a = m.M
	b = m.StepsLeft
	kj = m.G1
	if kj == 1 {
		l = cp
		n = am
		o = an
		p = a5
		q = w
		r = O
		s = ao
		t = 11
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	cq = a6 + 84
	km = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	dR = km | 2
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(dR)
	dS = dR
	dT = cq
	goto aR
aS:
	cr = 0
	ko = m.G1
	if ko == 2 {
		goto dF
	}
	P = a6
	U = cr
dG:
	kv = m.G1
	if kv == 2 {
		goto dH
	}
	a7 = cr
dI:
	kC = m.G1
	if kC == 0 {
		goto dJ
	}
	dV = cr
dK:
	kE = m.G1
	if kE == 0 {
		goto dL
	}
	a8 = U
dM:
	kF = m.G1
	dW = 0
	if base.B2i32(kF == dW)|base.B2i32(a7 == dW) != 0 {
		goto dN
	}
dO:
	kH = m.G1
	if kH == 0 {
		goto dP
	}
	cs = a8
dQ:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(a7 == 1) != 0 {
		goto dR
	}
dS:
	kK = m.G1
	if kK == 0 {
		goto dT
	}
	dY = cs
dU:
	kL = m.G1
	if kL == 0 {
		goto dV
	}
dW:
	kQ = m.G1
	if base.B2i32(kQ == 0)|base.B2i32(a7 == 2) != 0 {
		goto dX
	}
dY:
	kS = m.G1
	if kS == 0 {
		goto dZ
	}
d0:
	k2 = m.G1
	if k2 == 1 {
		l = a6
		n = dS
		o = dM
		p = dT
		q = dO
		r = dP
		s = dQ
		t = 12
		goto a
	}
	goto aT
dF:
	kp = m.G2
	kq = m.G2
	kr = *(*int32)(unsafe.Add(a, uint32(kq)))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr - 8
	ks = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(ks)))
	kt = *(*int32)(unsafe.Add(a, uint32(dU)))
	ku = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	P = kt
	U = ku
	goto dG
m:
	kT = m.G2
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	*(*int32)(unsafe.Add(a, uint32(kU))) = cu
	kV = m.G2
	kW = m.G2
	kX = *(*int32)(unsafe.Add(a, uint32(kW)))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kX + 4
	kY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = P
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = ct
	kZ = m.G2
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k1 + 8
	goto d0
dH:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 4
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	a7 = kB
	goto dI
dJ:
	m.StepsLeft = b - 1
	kD = Fn4450(m)
	a = m.M
	b = m.StepsLeft
	dV = kD
	goto dK
dL:
	if dV != 0 {
		cs = U
		goto dQ
	}
	if 2 <= uint32(U) {
		dY = U
		goto dU
	}
	a8 = U ^ 1
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn8597(m, P, a8)
	a = m.M
	b = m.StepsLeft
	kG = m.G1
	if kG == 1 {
		ct = a8
		cu = 0
		goto m
	}
	goto dO
dP:
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	m.StepsLeft = b - 1
	Fn4013(m, 16939024, 0)
	a = m.M
	b = m.StepsLeft
	dX = 1
	kJ = m.G1
	if kJ == dX {
		ct = cs
		cu = dX
		goto m
	}
	goto dS
dT:
	base.Wasm_trap_unreachable()
	for {
	}
dV:
	kM = 2
	*(*uint8)(unsafe.Add(a, uint32(P+84))) = uint8(kM)
	kN = *(*int32)(unsafe.Add(a, uint32(P+28)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN+16)))
	kP = *(*int32)(unsafe.Add(a, uint32(kO+216)))
	*(*int32)(unsafe.Add(a, uint32(P+76))) = kP
	goto dW
dX:
	m.StepsLeft = b - 1
	Fn4142(m, P, 6)
	a = m.M
	b = m.StepsLeft
	kR = m.G1
	if kR == 1 {
		ct = dY
		cu = 2
		goto m
	}
	goto dY
dZ:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9124(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, b8, b9, ca, cb, cc, aY, cd, ce, aZ, a0, cf, cg, ch, ci, cj int32
	var ck, cl, al, cm, cn, am, a1, co, an, s, cp, cq, I, cr, a2, a3 int32
	var cs, ct, ao, cu, cv, cw, cx, cy, cz, t, cA, cB, cC, cD, cE, u int32
	var a4, a5, a6, a7, cF, cG, cH, cI, cJ, cK, cL, f, cM, cN, a8, a9 int32
	var d, ap, h, aq, cO, ar, ba, bb, v, J, cP, as, cQ, K, at, cR int32
	var bc, bd, cS, cT, L, au, cU, be, bf, bg, cV, cW, bh, N, cX, cY int32
	var bi, O, bj, cZ, c0, bk, bl, P, av, Q, c1, c2, bm, c3, aw, c4 int32
	var c, R, bn, bo, c5, S, ax, c6, c7, bp, bq, br, ay, c8, az, aA int32
	var c9, da, aB, db, bs, T, dc, aC, dd, w, de, df, dg, dh, bt, i int32
	var di, dj, aD, aE, aF, dk, dl, U, x, j, dm, bu, dn, do, dp, dq int32
	var dr, V, ds, dt, du, dv, W, X, Y, bv, dw, y, dx, dy, dz, dA int32
	var dB, dC, dD, aG, dE, bw, bx, dF, dG, k, dH, aH, dI, by, dJ, aI int32
	var z, dK, dL, dM, bz, dN, A, dO, bA, dP, bB, dQ, bC, B, dR, bD int32
	var bE, bF, bG, dS, dT, dU, dV, dW, dX, Z, dY, dZ, d0, aJ, d1, aa int32
	var d2, d3, d4, ab, ac, ad, d5, bH, d6, d7, d8, d9, ea, ae, eb, ec int32
	var ed, ee, af, ag, ah, bI, ef, C, eg, eh, ei, ej, ek, el, em, aK int32
	var en, bJ, bK, eo, ep, l, eq, aL, er, bL, es, aM, D, et, eu, ev int32
	var bM, ew, E, ex, bN, ey, bO, ez, bP, F, eA, bQ, bR, bS, bT, eB int32
	var eC, eD, eE, eF, eG, ai, eH, eI, eJ, aN, eK, bU, aO, G, aP, eL int32
	var aQ, eM, eN, eO, eP, eQ, aR, eR, eS, eT, aS, bV, bW, eU, eV, eW int32
	var eX, eY, eZ, e0, bX, e1, e2, aT, e3, aj, aU, ak, e4, bY, e5, e6 int32
	var aV, e7, e8, bZ, e9, fa, fb, fc, fd, fe, aW, ff, fg, fh, b0, fi int32
	var aX, fj, fk, fl, b1, e, fm, n, o, p, q, r, fn, fo, fp, fq int32
	var fr, fs, H, ft, fu, fv, b2, b3, fw, b4, fx, b5, b6, fy, fz, fA int32
	var fB, fC, fD, b7, fE, fF, fG int32
	g = 0
	b8 = m.G1
	if b8 == 2 {
		goto r
	}
	aZ = l0
	a0 = l1
s:
	cf = m.G1
	if cf == 2 {
		goto t
	}
	al = g
u:
	cm = m.G1
	if cm == 0 {
		goto v
	}
	an = aZ
	s = a0
w:
	cp = m.G1
	if cp == 0 {
		goto x
	}
	I = an
y:
	cr = m.G1
	a2 = 0
	if base.B2i32(cr == a2)|base.B2i32(al == a2) != 0 {
		goto z
	}
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	ao = I
C:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(al == 1) != 0 {
		goto D
	}
	b4 = s
E:
	fx = m.G1
	if fx == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 8
	cc = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(aY)))
	ce = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aZ = cd
	a0 = ce
	goto s
i:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = b6
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b5
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = s
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 8
	m.StepsLeft = b
	return 0
t:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	al = cl
	goto u
v:
	cn = m.G0
	am = cn - 16
	m.G0 = am
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = a1
	co = *(*int32)(unsafe.Add(a, uint32(a1+72)))
	an = am
	s = co
	goto w
x:
	if s != 0 {
		ao = an
		goto C
	}
	cq = *(*int32)(unsafe.Add(a, _consts[8]))
	I = cq
	goto y
z:
	a3 = 0
	m.StepsLeft = b - 1
	Fn3993(m, I, 16888673, a3)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		b5 = I
		b6 = a3
		goto i
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	cv = m.G1
	if cv == 2 {
		goto G
	}
	u = s
	a4 = g
	a5 = g
	a6 = g
	a7 = g
H:
	cF = m.G1
	if cF == 2 {
		goto I
	}
	f = g
J:
	cM = m.G1
	if cM == 0 {
		goto K
	}
	d = a4
	ap = a5
	h = a6
	aq = a7
L:
	cO = m.G1
	if cO == 0 {
		goto M
	}
	bb = 0
	v = ap
	J = aq
N:
	cP = m.G1
	if cP == 0 {
		goto O
	}
	K = u
	at = J
P:
	cR = m.G1
	bc = 0
	if base.B2i32(cR == bc)|base.B2i32(f == bc) != 0 {
		goto Q
	}
R:
	cT = m.G1
	if cT == 0 {
		goto S
	}
	L = K
	au = at
T:
	cU = m.G1
	if cU == 0 {
		goto U
	}
	P = L
	av = d
	Q = v
V:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(f == 1) != 0 {
		goto W
	}
	aw = av
X:
	c4 = m.G1
	if c4 == 0 {
		e = aw
		goto a
	}
	c = P
	R = aw
	bn = Q
	bo = au
Y:
	c5 = m.G1
	if c5 == 0 {
		goto Z
	}
	U = R
	x = bn
	j = bo
aa:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(f == 2) != 0 {
		goto ab
	}
	aa = U
ac:
	d2 = m.G1
	if d2 == 0 {
		goto ad
	}
	ab = c
	ac = aa
	ad = x
ae:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(f == 3) != 0 {
		goto af
	}
	bU = ac
ag:
	aO = ab
	G = bU
	aP = ad
ah:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 4) != 0 {
		goto ai
	}
	aX = aO
aj:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(f == 5) != 0 {
		goto ak
	}
	b1 = G
al:
	e = b1
a:
	fm = m.G1
	if fm == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b3 = 1
	fw = m.G1
	if fw == b3 {
		b5 = ao
		b6 = b3
		goto i
	}
	b4 = b2
	goto E
G:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 20
	cz = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	cB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(t)+16))
	u = cA
	a4 = cC
	a5 = cB
	a6 = cE
	a7 = cD
	goto H
b:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = r
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(H))) = n
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = h
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 20
	b2 = 0
	goto j
I:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	f = cL
	goto J
K:
	cN = m.G0
	a8 = cN - 16
	m.G0 = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	d = 2
	ap = a9
	h = a8
	aq = base.B2i32(base.I32_popcnt(a9) != 1)
	goto L
M:
	if aq != 0 {
		e = d
		goto a
	}
	ar = base.I32_ctz(ap)
	if 20 < uint32(ar) {
		e = d
		goto a
	}
	ba = int32(1) << (uint(ar) % 32)
	bb = ba & 792
	v = ar
	J = ba
	goto N
O:
	if bb != 0 {
		L = u
		au = J
		goto T
	}
	as = J & 96
	if as != 0 {
		c = u
		R = d
		bn = v
		bo = as
		goto Y
	}
	if int32(1)<<(uint(v)%32)&1130503 == 0 {
		e = d
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[8]))
	K = cQ
	at = as
	goto P
Q:
	bd = 0
	m.StepsLeft = b - 1
	Fn3993(m, K, 16789631, bd)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		n = K
		o = d
		p = v
		q = at
		r = bd
		goto b
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	be = 4
	bf = *(*int32)(unsafe.Add(a, uint32(L+be)))
	bg = *(*int32)(unsafe.Add(a, uint32(L+8)))
	cV = *(*int32)(unsafe.Add(a, uint32(bf)))
	cW = *(*int32)(unsafe.Add(a, uint32(bf+be)))
	bh = cV + cW<<2
	if uint32(bg) < uint32(bh) {
		goto an
	}
ao:
	O = 0
ap:
	if O == 0 {
		e = d
		goto a
	}
	bj = 8
	cZ = *(*int32)(unsafe.Add(a, uint32(O+bj)))
	c0 = *(*int32)(unsafe.Add(a, uint32(O+16)))
	bk = *(*int32)(unsafe.Add(a, uint32(c0)))
	bl = base.B2i32(bk&2147418113 == 572653569)
	P = bl & int32(uint32(bk^-1)>>(uint(bj)%32))
	av = bl
	Q = cZ
	goto V
an:
	N = bg
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = *(*int32)(unsafe.Add(a, uint32(N+16)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if cY&128 == 0 {
		goto ar
	}
	bi = N + 28
	if uint32(bi) < uint32(bh) {
		N = bi
		goto aq
	}
	goto ao
ar:
	O = N
	goto ap
W:
	m.StepsLeft = b - 1
	c2 = Fn5682(m, Q, P)
	a = m.M
	b = m.StepsLeft
	bm = 1
	c3 = m.G1
	if c3 == bm {
		n = P
		o = av
		p = Q
		q = au
		r = bm
		goto b
	}
	aw = c2
	goto X
Z:
	S = c + 24
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if c6 == 0 {
		goto as
	}
	aF = ax
at:
	if aF == 0 {
		e = R
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if dk == 0 {
		e = R
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 2
	dl = *(*int32)(unsafe.Add(a, uint32(c+20)))
	U = dl
	x = aF
	j = h + 12
	goto aa
as:
	if ax != 0 {
		i = ax
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bp = 16
	bq = c + bp
	br = c + 20
	ay = *(*int32)(unsafe.Add(a, uint32(c7+bp)))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if c8&2 == 0 {
		goto au
	}
	bs = ay
av:
	T = *(*int32)(unsafe.Add(a, uint32(bs-8)))
	if T == 0 {
		goto c
	}
	dc = *(*int32)(unsafe.Add(a, uint32(T)))
	switch int32(uint32(dc)>>12)&31 - 2 {
	case 0:
		goto aw
	default:
	case 4:
		w = T
		goto f
	}
c:
	bt = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if bt != 0 {
		i = bt
		goto k
	}
	aD = 2
ax:
	*(*int32)(unsafe.Add(a, uint32(S))) = aD
	aE = aD
l:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 1
	aF = aE
	goto at
k:
	if i&3 != 0 {
		aE = i
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	if di&31 != 28 {
		aE = i
		goto l
	}
	dj = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aD = dj
	goto ax
f:
	if bq != 0 {
		goto ay
	}
az:
	if br != 0 {
		goto aA
	}
aB:
	if S == 0 {
		goto c
	}
	dh = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*int32)(unsafe.Add(a, uint32(S))) = dh
	goto c
au:
	az = ay
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az-8)))
	if aA != 0 {
		goto aD
	}
aE:
	da = *(*int32)(unsafe.Add(a, uint32(az-4)))
	aB = da & -4
	db = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if db&2 == 0 {
		az = aB
		goto aC
	}
	bs = aB
	goto av
aD:
	c9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if c9&126976 == 24576 {
		w = aA
		goto f
	}
	goto aE
aw:
	aC = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if aC == 0 {
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dd&126976 != 24576 {
		goto c
	}
	w = aC
	goto f
ay:
	de = *(*int32)(unsafe.Add(a, uint32(w+8)))
	df = *(*int32)(unsafe.Add(a, uint32(de+32)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = df
	goto az
aA:
	dg = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*int32)(unsafe.Add(a, uint32(br))) = dg
	goto aB
ab:
	bu = 0
	dn = m.G1
	if dn == 2 {
		goto aF
	}
	W = x
	X = U
	Y = j
	bv = bu
aG:
	dw = m.G1
	if dw != 0 {
		goto aH
	}
	y = 0
aI:
	dx = m.G1
	if dx == 2 {
		goto aJ
	}
	aG = bu
aK:
	dE = m.G1
	bw = 0
	if base.B2i32(dE == bw)|base.B2i32(aG == bw) != 0 {
		goto aL
	}
	k = X
aM:
	dH = m.G1
	if dH != 0 {
		goto aN
	}
	aH = base.B2i32(k == 0)
aO:
	dI = m.G1
	if dI == 0 {
		goto aP
	}
	aI = aH
	z = y
aQ:
	dK = m.G1
	if dK == 0 {
		goto aR
	}
aS:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(aG == 1) != 0 {
		goto aT
	}
	A = z
aU:
	dO = m.G1
	if dO == 0 {
		goto aV
	}
	bB = A
aW:
	dQ = m.G1
	if dQ != 0 {
		goto aX
	}
	bC = k
aY:
	B = bC
d:
	dR = m.G1
	if dR == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d1 = m.G1
	if d1 == 1 {
		n = c
		o = U
		p = x
		q = j
		r = 2
		goto b
	}
	aa = aJ
	goto ac
aF:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 16
	dr = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(V)))
	dt = *(*int32)(unsafe.Add(a, uint32(V)+8))
	du = *(*int32)(unsafe.Add(a, uint32(V)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(V)+4))
	W = ds
	X = dv
	Y = dt
	bv = du
	goto aG
m:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bG
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bD
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bF
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	aJ = 0
	goto g
aH:
	y = bv
	goto aI
aJ:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	aG = dD
	goto aK
aL:
	bx = 0
	m.StepsLeft = b - 1
	dF = Fn8669(m, W, X, Y, bx)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		bD = W
		bE = X
		bF = y
		bG = bx
		goto m
	}
	k = dF
	goto aM
aN:
	aH = W
	goto aO
aP:
	if aH != 0 {
		B = y
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if by == 0 {
		B = y
		goto d
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	aI = dJ&15 - 7
	z = 0
	goto aQ
aR:
	switch aI {
	case 0:
		B = z
		goto d
	default:
		bB = z
		goto aW
	case 4:
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	dM = Fn8716(m, 2, k, Y)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dN = m.G1
	if dN == bz {
		bD = aI
		bE = k
		bF = z
		bG = bz
		goto m
	}
	A = dM
	goto aU
aV:
	if A == 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if bA == 0 {
		goto n
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if dP&15 != 7 {
		B = A
		goto d
	}
n:
	aJ = 0
	goto g
aX:
	bC = bB
	goto aY
aZ:
	aJ = B
	goto g
ad:
	if aa != 0 {
		aO = c
		G = aa
		aP = x
		goto ah
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	d4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ab = d4
	ac = h + 12
	ad = d3
	goto ae
af:
	bH = 0
	d6 = m.G1
	if d6 == 2 {
		goto a0
	}
	af = ad
	ag = ab
	ah = ac
	bI = bH
a1:
	ef = m.G1
	if ef != 0 {
		goto a2
	}
	C = 0
a3:
	eg = m.G1
	if eg == 2 {
		goto a4
	}
	aK = bH
a5:
	en = m.G1
	bJ = 0
	if base.B2i32(en == bJ)|base.B2i32(aK == bJ) != 0 {
		goto a6
	}
	l = ag
a7:
	eq = m.G1
	if eq != 0 {
		goto a8
	}
	aL = base.B2i32(l == 0)
a9:
	er = m.G1
	if er == 0 {
		goto ba
	}
	aM = aL
	D = C
bb:
	et = m.G1
	if et == 0 {
		goto bc
	}
bd:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(aK == 1) != 0 {
		goto be
	}
	E = D
bf:
	ex = m.G1
	if ex == 0 {
		goto bg
	}
	bO = E
bh:
	ez = m.G1
	if ez != 0 {
		goto bi
	}
	bP = l
bj:
	F = bP
e:
	eA = m.G1
	if eA == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eK = m.G1
	if eK == 1 {
		n = ab
		o = ac
		p = ad
		q = j
		r = 3
		goto b
	}
	bU = aN
	goto ag
a0:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 16
	ea = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(ae)))
	ec = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	af = eb
	ag = ee
	ah = ec
	bI = ed
	goto a1
o:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = bT
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = bQ
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bR
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = bS
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 16
	aN = 0
	goto h
a2:
	C = bI
	goto a3
a4:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	aK = em
	goto a5
a6:
	bK = 0
	m.StepsLeft = b - 1
	eo = Fn8669(m, af, ag, ah, bK)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		bQ = af
		bR = ag
		bS = C
		bT = bK
		goto o
	}
	l = eo
	goto a7
a8:
	aL = af
	goto a9
ba:
	if aL != 0 {
		F = C
		goto e
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bL == 0 {
		F = C
		goto e
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	aM = es&15 - 7
	D = 0
	goto bb
bc:
	switch aM {
	case 0:
		F = D
		goto e
	default:
		bO = D
		goto bh
	case 4:
	}
	goto bd
be:
	m.StepsLeft = b - 1
	ev = Fn8716(m, 2, l, ah)
	a = m.M
	b = m.StepsLeft
	bM = 1
	ew = m.G1
	if ew == bM {
		bQ = aM
		bR = l
		bS = D
		bT = bM
		goto o
	}
	E = ev
	goto bf
bg:
	if E == 0 {
		goto p
	}
	bN = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if bN == 0 {
		goto p
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if ey&15 != 7 {
		F = E
		goto e
	}
p:
	aN = 0
	goto h
bi:
	bP = bO
	goto bj
bk:
	aN = F
	goto h
ai:
	aQ = 0
	eM = m.G1
	if eM == 2 {
		goto bl
	}
	aS = G
	bV = aQ
	bW = aQ
bm:
	eU = m.G1
	if eU == 2 {
		goto bn
	}
	bX = aQ
bo:
	e1 = m.G1
	if e1 == 0 {
		goto bp
	}
	aj = aS
	aU = bV
	ak = bW
bq:
	e4 = m.G1
	bY = 0
	if base.B2i32(e4 == bY)|base.B2i32(bX == bY) != 0 {
		goto br
	}
	aV = aj
bs:
	e7 = m.G1
	if e7 == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	fi = m.G1
	if fi == 1 {
		n = aO
		o = G
		p = aP
		q = j
		r = 4
		goto b
	}
	aX = b0
	goto aj
bl:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 12
	eQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(aR)))
	eS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	aS = eR
	bV = eT
	bW = eS
	goto bm
bu:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = 0
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aj
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aU
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 12
	b0 = 0
	goto q
bn:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bX = e0
	goto bo
bp:
	e2 = m.G0
	aT = e2 - 16
	m.G0 = aT
	e3 = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	aj = e3
	aU = aT + 12
	ak = aT
	goto bq
br:
	m.StepsLeft = b - 1
	e5 = Fn6426(m, aj, aU)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto bu
	}
	aV = e5
	goto bs
bt:
	e8 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	m.G0 = ak + 16
	if aV != e8 {
		goto bv
	}
	bZ = 0
bw:
	b0 = bZ ^ aV
	goto q
bv:
	bZ = -1
	goto bw
ak:
	m.StepsLeft = b - 1
	fk = Fn6434(m, aX)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		n = aX
		o = G
		p = aP
		q = j
		r = 5
		goto b
	}
	b1 = fk
	goto al
am:
	m.G0 = h + 16
	b2 = e
	goto j
F:
	m.G0 = ao + 16
	m.StepsLeft = b
	return b4
}
func Fn9374(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bV, bW, bX, bY, bZ, c, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, cg, f, w, J, aW, aX, aY, aZ, a0 int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, ch, ci, cj, ck, cl, cm, cn int32
	var x, co, cp, a1, a2, cq, cr, a3, cs, K, L, j, n, N, ct, a4 int32
	var O, cu, cv, cw, cx, cy, P, cz, cA, cB, cC, o, Q, p, R, cD int32
	var cE, cF, cG, cH, cI, cJ, aI, cK, a5, a6, g, y, cL, cM, aJ, a7 int32
	var a8, S, cN, a9, cO, cP, ba, T, cQ, U, aK, cR, bb, bc, cS, bd int32
	var cT, cU, be, bf, bg, cV, cW, cX, cY, cZ, c0, V, c1, c2, c3, c4 int32
	var c5, c6, c7, aL, c8, aM, z, c9, bh, bi, A, B, C, q, D, E int32
	var F, k, r, bj, bk, l, h, da, db, bl, dc, W, i, dd, de, df int32
	var dg, dh, di, dj, dk, aN, dl, dm, bm, dn, do, bn, dp, dq, bo, bp int32
	var dr, ds, dt, du, dv, dw, dx, bq, dy, dz, dA, dB, dC, dD, dE, br int32
	var dF, dG, s, aO, dH, bs, dI, dJ, dK, dL, dM, dN, dO, dP, bt, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, bu, dY, dZ, d0, d1, d2, d3, d4, bv int32
	var d5, d6, d7, d8, d9, ea, eb, bw, ec, ed, t, aP, ee, bx, ef, eg int32
	var eh, ei, ej, ek, el, em, by, en, eo, ep, eq, er, bz, es, et, bA int32
	var eu, ev, ew, ex, ey, bB, ez, eA, aQ, eB, eC, bC, X, eD, eE, Y int32
	var aR, Z, aa, eF, ab, aS, bD, eG, ac, eH, bE, eI, eJ, eK, eL, eM int32
	var bF, eN, eO, ad, G, eP, eQ, eR, eS, eT, eU, eV, bG, eW, eX, bH int32
	var eY, eZ, bI, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, bJ, fa, fb int32
	var fc, bK, fd, ae, fe, af, ff, H, bL, fg, fh, fi, bM, ag, I, bN int32
	var aT, bO, fj, bP, ah, bQ, bR, bS, ai, aj, fk, fl, u, v, fm, aU int32
	var aV, fn, fo, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, fp, fq, fr, fs, ft, fu, d, fv, fw, fx int32
	var fy, bT, bU, fz int64
	_, _, _ = dI, ef, eF
	e = 0
	bV = m.G1
	if bV == 2 {
		goto l
	}
	f = l0
	w = l1
	J = l2
	aW = e
	aX = e
	aY = e
	aZ = e
	a0 = e
	az = e
	aA = e
	aB = e
	aC = e
	aD = e
	aE = e
	aF = e
	aG = e
	aH = e
m:
	ch = m.G1
	if ch == 2 {
		goto n
	}
	x = e
o:
	co = m.G1
	if co == 0 {
		goto p
	}
	K = aW
	L = aX
	j = aY
	n = aZ
	N = a0
q:
	ct = m.G1
	a4 = 0
	if base.B2i32(ct == a4)|base.B2i32(x == a4) != 0 {
		goto r
	}
s:
	c5 = m.G1
	if c5 == 0 {
		goto t
	}
	aM = J
	z = N
u:
	c9 = m.G1
	if c9 == 0 {
		goto v
	}
	bh = f
	bi = aM
	A = aA
	B = aB
	C = aC
	q = aD
	D = aE
	E = aF
	F = aG
w:
	k = bh
	r = bi
	bj = K
	bk = L
	l = az
	h = aH
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = m.G1
	if da == 0 {
		goto y
	}
	W = bj
	i = bk
z:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(x == 1) != 0 {
		goto A
	}
B:
	eA = m.G1
	if eA != 0 {
		goto C
	}
	aQ = base.B2i32(z == 0)
D:
	eB = m.G1
	if eB == 0 {
		goto E
	}
	ac = aQ
F:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(x == 2) != 0 {
		goto G
	}
	ae = ac
H:
	fe = m.G1
	if fe == 0 {
		goto I
	}
	bR = ae
	bS = i
	ai = l
	aj = h
J:
	fk = m.G1
	if base.B2i32(fk == 0)|base.B2i32(x == 3) != 0 {
		goto K
	}
L:
	u = ai
	v = aj
a:
	fm = m.G1
	if fm == 0 {
		goto M
	}
c:
	fo = m.G1
	if fo == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
l:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 68
	bZ = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(c)))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = b0
	w = cg
	J = b1
	aW = b2
	aX = b3
	aY = b4
	aZ = b5
	a0 = b6
	az = b7
	aA = b8
	aB = b9
	aC = ca
	aD = cb
	aE = cc
	aF = cd
	aG = ce
	aH = cf
	goto m
b:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = ay
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ax
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 68
	m.StepsLeft = b
	return
n:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	x = cn
	goto o
p:
	cp = m.G0
	a1 = cp - 16
	m.G0 = a1
	a2 = f + 296
	cq = *(*int32)(unsafe.Add(a, uint32(a2)))
	cr = *(*int32)(unsafe.Add(a, uint32(f+288)))
	a3 = *(*int32)(unsafe.Add(a, uint32(cr+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(f)))
	K = cs
	L = a2
	j = a1
	n = a3
	N = cq - a3
	goto q
r:
	O = 0
	cu = m.G1
	if cu == 2 {
		goto P
	}
	o = K
	Q = w
	p = N
	R = O
Q:
	cD = m.G1
	if cD == 2 {
		goto R
	}
	aI = O
S:
	cK = m.G1
	if cK == 0 {
		goto T
	}
	a6 = O
	g = R
	y = O
U:
	cL = m.G1
	if cL == 0 {
		goto V
	}
W:
	cN = m.G1
	a9 = 0
	if base.B2i32(cN == a9)|base.B2i32(aI == a9) != 0 {
		goto X
	}
	ba = o
Y:
	T = ba
Z:
	cQ = m.G1
	if cQ == 0 {
		goto aa
	}
ab:
	U = T
	aK = g
d:
	cR = m.G1
	if cR == 0 {
		goto ac
	}
	bb = U
	bc = aK
ad:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(aI == 1) != 0 {
		goto ae
	}
af:
	cU = m.G1
	if cU == 0 {
		goto ag
	}
e:
	c4 = m.G1
	if c4 == 1 {
		ak = f
		al = J
		am = K
		an = L
		ao = N
		ap = az
		aq = aA
		ar = aB
		as = aC
		at = aD
		au = aE
		av = aF
		aw = aG
		ax = aH
		ay = 0
		goto b
	}
	goto s
P:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(P)))
	cA = *(*int32)(unsafe.Add(a, uint32(P)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(P)+12))
	o = cz
	Q = cA
	p = cB
	R = cC
	goto Q
f:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = bg
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(V))) = be
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bf
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	goto e
R:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aI = cJ
	goto S
T:
	if p == 0 {
		goto ah
	}
	if 1073741824 <= uint32(p) {
		bb = o
		bc = R
		goto ad
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	a6 = base.B2i32(a5 == 0)
	g = p << 2
	y = a5
	goto U
ah:
	U = 0
	aK = R
	goto d
V:
	if a6 != 0 {
		goto g
	}
	cM = *(*int32)(unsafe.Add(a, uint32(y+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(y+8)))
	a7 = cM - aJ
	a8 = y + aJ
	S = (-12 - a8) & 3
	if uint32(a7) < uint32(S) {
		goto g
	}
	if !(uint32(a7-S) < uint32(g)) {
		*(*int32)(unsafe.Add(a, uint32(y+8))) = g + aJ + S
		T = S + (a8 + 12)
		goto Z
	}
g:
	goto W
X:
	m.StepsLeft = b - 1
	cO = Fn9182(m, o, g, 4)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		be = o
		bf = g
		bg = 0
		goto f
	}
	ba = cO
	goto Y
aa:
	if g == 0 {
		U = T
		aK = g
		goto d
	}
	base.MemoryFill(m, T, int32(0), g)
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(Q))) = p
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = U
	goto e
ae:
	m.StepsLeft = b - 1
	Fn9181(m)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cT = m.G1
	if cT == bd {
		be = bb
		bf = bc
		bg = bd
		goto f
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	if J == 0 {
		aL = 1
		goto h
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(f+478))))
	if c6 != 0 {
		aL = 0
		goto h
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(f+476))))
	aL = base.B2i32(c7&2 == 0)
h:
	c8 = *(*int32)(unsafe.Add(a, uint32(L)))
	aM = base.B2i32(uint32(c8) <= uint32(n))
	z = aL
	goto u
v:
	if aM != 0 {
		goto c
	}
	bh = 0
	bi = n * 24
	A = f + 264
	B = f + 4
	C = f + 364
	q = f + 380
	D = f + 292
	E = f + 452
	F = f + 296
	goto w
y:
	db = *(*int32)(unsafe.Add(a, uint32(D)))
	bl = db + r
	dc = *(*int32)(unsafe.Add(a, uint32(bl)))
	W = dc
	i = bl
	goto z
A:
	de = m.G1
	if de == 2 {
		goto ai
	}
	aN = 0
aj:
	dl = m.G1
	if dl != 0 {
		goto ak
	}
	dm = *(*int32)(unsafe.Add(a, uint32(w)))
	bm = base.B2i32(uint32(dm) <= uint32(k))
al:
	dn = m.G1
	if bm|dn == 0 {
		goto am
	}
	dq = m.G1
	bo = 0
	if base.B2i32(dq == bo)|base.B2i32(aN == bo) != 0 {
		goto an
	}
ao:
	dW = m.G1
	if dW == 0 {
		goto ap
	}
aq:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(aN == 1) != 0 {
		goto ar
	}
as:
	et = m.G1
	if et == 0 {
		goto at
	}
i:
	bB = 1
	ez = m.G1
	if ez == bB {
		ak = k
		al = r
		am = W
		an = i
		ao = z
		ap = l
		aq = A
		ar = B
		as = C
		at = q
		au = D
		av = E
		aw = F
		ax = h
		ay = bB
		goto b
	}
	goto B
j:
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = bA
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 4
	goto i
ai:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	aN = dk
	goto aj
ak:
	bm = 0
	goto al
am:
	do = *(*int32)(unsafe.Add(a, uint32(w+4)))
	bn = do + k<<2
	dp = *(*int32)(unsafe.Add(a, uint32(bn)))
	if dp != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = W
	goto i
an:
	bp = 0
	dr = m.G1
	if dr == 2 {
		goto au
	}
	bq = bp
av:
	dy = m.G1
	if dy == 2 {
		goto aw
	}
	br = bp
ax:
	dF = m.G1
	if dF == 0 {
		goto ay
	}
	aO = bq
az:
	dH = m.G1
	bs = 0
	if base.B2i32(dH == bs)|base.B2i32(br == bs) != 0 {
		goto aA
	}
aB:
	dK = m.G1
	if dK == 0 {
		goto aC
	}
aD:
	dV = m.G1
	if dV == 1 {
		bA = 0
		goto j
	}
	goto ao
au:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bq = dx
	goto av
aE:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bt = 4
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + bt
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = aO
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + bt
	goto aD
aw:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	br = dE
	goto ax
ay:
	dG = m.G0
	s = dG - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 53
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 16787871
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 16908837
	*(*int32)(unsafe.Add(a, uint32(s))) = 16864282
	aO = s
	goto az
aA:
	m.StepsLeft = b - 1
	dI = Fn9809(m, 18694048, 17011899, aO)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto aE
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	bu = 0
	dY = m.G1
	if dY == 2 {
		goto aF
	}
	bv = bu
aG:
	d5 = m.G1
	if d5 == 2 {
		goto aH
	}
	bw = bu
aI:
	ec = m.G1
	if ec == 0 {
		goto aJ
	}
	aP = bv
aK:
	ee = m.G1
	bx = 0
	if base.B2i32(ee == bx)|base.B2i32(bw == bx) != 0 {
		goto aL
	}
aM:
	eh = m.G1
	if eh == 0 {
		goto aN
	}
aO:
	bz = 1
	es = m.G1
	if es == bz {
		bA = bz
		goto j
	}
	goto as
aF:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	bv = d4
	goto aG
aP:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = 0
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	by = 4
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + by
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = aP
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + by
	goto aO
aH:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	bw = eb
	goto aI
aJ:
	ed = m.G0
	t = ed - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 54
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 16787871
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 16908837
	*(*int32)(unsafe.Add(a, uint32(t))) = 16952481
	aP = t
	goto aK
aL:
	m.StepsLeft = b - 1
	ef = Fn9809(m, 18694048, 17011899, aP)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		goto aP
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aQ = W
	goto D
E:
	if aQ != 0 {
		u = l
		v = h
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if eC != 0 {
		u = l
		v = h
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	if bC < 0 {
		goto aQ
	}
aR:
	eG = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = eG
	goto F
aQ:
	X = *(*int32)(unsafe.Add(a, uint32(i+4)))
	eD = *(*int32)(unsafe.Add(a, uint32(q)))
	eE = *(*int32)(unsafe.Add(a, uint32(q+8)))
	Y = 0
	aR = eD - 1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(uint32(aR-Y)>>1) + Y
	aa = *(*int32)(unsafe.Add(a, uint32(eE+Z<<2)))
	if aa == X {
		bD = Z
		goto aT
	}
	eF = base.B2i32(uint32(aa) < uint32(X))
	if uint32(aa) < uint32(X) {
		goto aU
	}
	ab = Y
aV:
	if uint32(aa) < uint32(X) {
		goto aW
	}
	aS = Z - 1
aX:
	if uint32(ab) <= uint32(aS) {
		Y = ab
		aR = aS
		goto aS
	}
	bD = ab - 1
aT:
	if bC+bD < 0 {
		u = l
		v = h
		goto a
	}
	goto aR
aU:
	ab = Z + 1
	goto aV
aW:
	aS = aR
	goto aX
G:
	bE = 0
	eI = m.G1
	if eI == 2 {
		goto aY
	}
	ad = C
	G = ac
aZ:
	eP = m.G1
	if eP == 2 {
		goto a0
	}
	bG = bE
a1:
	eW = m.G1
	eX = m.G1
	if eX != 0 {
		goto a2
	}
	bH = base.B2i32(G == 0)
a3:
	if eW|bH == 0 {
		goto a4
	}
a5:
	eZ = m.G1
	bI = 0
	if base.B2i32(eZ == bI)|base.B2i32(bG == bI) != 0 {
		goto a6
	}
a7:
	e1 = m.G1
	if e1 == 0 {
		goto a8
	}
a9:
	e2 = m.G1
	if e2 == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fd = m.G1
	if fd == 1 {
		ak = k
		al = r
		am = ac
		an = i
		ao = z
		ap = l
		aq = A
		ar = B
		as = C
		at = q
		au = D
		av = E
		aw = F
		ax = h
		ay = 2
		goto b
	}
	ae = bK
	goto H
aY:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 8
	eM = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(bF)))
	eO = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	ad = eN
	G = eO
	goto aZ
bb:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ad
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = G
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 8
	bK = 0
	goto k
a0:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bG = eV
	goto a1
a2:
	bH = bE
	goto a3
a4:
	eY = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	if uint32(G) <= uint32(eY) {
		goto a9
	}
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn9753(m, 16864301, 16908837, 310, 16793404)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		goto bb
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	e3 = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	bK = e3 + G<<3 - 8
	goto k
I:
	af = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	ff = base.B2i32(af == 0)
	if af == 0 {
		u = ff
		v = h
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(ae)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	fg = base.B2i32(bL == 95)
	if bL == 95 {
		u = fg
		v = h
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(i+8)))
	fi = *(*int32)(unsafe.Add(a, uint32(i+4)))
	bM = 0
	ag = H
	I = af
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(I) < 8 {
		goto bd
	}
	bN = 8
	fy = *(*int64)(unsafe.Add(a, uint32(ag)))
	bT = fy ^ base.I64_extend_i32_u(bM)*72340172838076673
	bU = -9187201950435737472
	if (72340172838076672-bT|bT)&bU == bU {
		ag = ag + bN
		I = I - bN
		goto bc
	}
be:
	aT = 0
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = aT + ag
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	if fj == bM {
		ah = bO
		goto bg
	}
	bP = aT + 1
	if I != bP {
		aT = bP
		goto bf
	}
bh:
	ah = 0
bg:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = H
	if ah != 0 {
		goto bi
	}
	bQ = af
bj:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bQ
	fz = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = fz
	bR = H
	bS = ah
	ai = fh
	aj = fi
	goto J
bd:
	if I == 0 {
		goto bh
	}
	goto be
bi:
	bQ = ah - H
	goto bj
K:
	m.StepsLeft = b - 1
	Fn9231(m, B, A, aj, ai, 329, j)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		ak = k
		al = r
		am = bR
		an = bS
		ao = z
		ap = ai
		aq = A
		ar = B
		as = C
		at = q
		au = D
		av = E
		aw = F
		ax = aj
		ay = 3
		goto b
	}
	goto L
M:
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	aV = k + 1
	fn = base.B2i32(uint32(n+aV) < uint32(aU))
	if uint32(n+aV) < uint32(aU) {
		k = aV
		r = r + 24
		bj = aU
		bk = fn
		l = u
		h = v
		goto x
	}
	goto c
N:
	m.G0 = j + 16
	goto O
}
func Fn9465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, aM, aN, aO, aP, aQ, g, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var j, l, k, s, H, I, ac, ad, ae, a0, a1, a2, a3, a4, a5, a6 int32
	var t, a7, a8, af, ag, b, o, p, a9, ba, ah, bb, ai, u, aj, ak int32
	var bc, bd, be, al, bf, bg, v, w, x, y, z, bh, am, bi, bj, bk int32
	var bl, bm, e, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, A, an, J int32
	var K, L, N, O, P, Q, R, bx, by, bz, bA, bB, bC, bD, ao, bE int32
	var ap, n, aq, bF, bG, S, ar, as, B, bH, at, bI, bJ, au, c, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, f, bS, bT, bU, av, bV, T, bW, C int32
	var D, E, F, G, bX, aw, bY, bZ, b0, b1, b2, b3, b4, ax, b5, b6 int32
	var b7, b8, b9, ca, cb, ay, cc, cd, q, U, ce, az, cf, cg, ch, ci int32
	var cj, ck, cl, cm, aA, cn, co, cp, cq, cr, aB, cs, ct, aC, aD, aE int32
	var aF, aG, cu, aH, cv, cw, cx, cy, cz, cA, cB, aI, cC, cD, cE, cF int32
	var cG, cH, cI, aJ, cJ, cK, r, V, cL, aK, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, aL, cU, cV, cW, cX, cY, cZ, c0, W, X, Y, Z, aa, ab int32
	var c1, c2, c3, c4, c5, c6, h, c7, c8, c9 int32
	var da, db, dc, dd, de, df int64
	_, _ = cf, cM
	i = 0
	aM = m.G1
	if aM == 2 {
		goto e
	}
	j = l0
	l = l1
	k = l2
	s = l3
	H = l4
	I = l5
	ac = i
	ad = i
	ae = i
f:
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	t = i
h:
	a7 = m.G1
	if a7 == 0 {
		goto i
	}
	b = ac
	o = ad
	p = ae
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	v = j
	w = l
	x = k
	y = o
	z = p
l:
	bh = m.G1
	am = 0
	if base.B2i32(bh == am)|base.B2i32(t == am) != 0 {
		goto m
	}
	T = x
n:
	bW = m.G1
	if bW == 0 {
		goto o
	}
	C = v
	D = w
	E = T
	F = y
	G = z
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(t == 1) != 0 {
		goto p
	}
q:
	ct = m.G1
	if ct == 0 {
		goto r
	}
	aC = C
	aD = D
	aE = E
	aF = F
	aG = G
s:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(t == 2) != 0 {
		goto t
	}
u:
	c0 = m.G1
	if c0 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 36
	aQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = aR
	l = aZ
	k = aS
	s = aT
	H = aU
	I = aV
	ac = aW
	ad = aX
	ae = aY
	goto f
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = ab
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aa
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 36
	m.StepsLeft = d
	return 0
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	t = a6
	goto h
i:
	a8 = m.G0
	af = a8 - 48
	m.G0 = af
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	b = af
	o = ag - 89
	p = ag
	goto j
k:
	switch o {
	case 0, 8:
		goto w
	case 1, 2, 3, 4, 5, 6, 7:
		C = j
		D = l
		E = k
		F = o
		G = p
		goto b
	default:
	}
	if p != 19 {
		C = j
		D = l
		E = k
		F = o
		G = p
		goto b
	}
w:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if ba != 22 {
		aC = j
		aD = l
		aE = k
		aF = o
		aG = p
		goto s
	}
	ah = j + 28
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bb + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	u = 8
	aj = l + u
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	bc = *(*int32)(unsafe.Add(a, uint32(s+12)))
	bd = *(*int32)(unsafe.Add(a, uint32(s+u)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc + (bd - ak)
	be = *(*int32)(unsafe.Add(a, uint32(k+u)))
	al = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be - al
	bf = *(*int32)(unsafe.Add(a, uint32(j+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al - bf
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	da = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(aj)))
	dc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = db
	v = b + 24
	w = b + 16
	x = bg
	y = b + u
	z = ai
	goto l
m:
	bi = m.G1
	if bi == 2 {
		goto x
	}
	A = x
	an = i
	J = z
	K = v
	L = w
	N = y
	O = s
	P = H
	Q = I
	R = i
y:
	bx = m.G1
	if bx == 2 {
		goto z
	}
	ao = i
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	n = an
	aq = i
C:
	bF = m.G1
	if bF == 0 {
		goto D
	}
E:
	bH = m.G1
	at = 0
	if base.B2i32(bH == at)|base.B2i32(ao == at) != 0 {
		goto F
	}
	au = n
G:
	c = au
H:
	bK = m.G1
	if bK == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bV = m.G1
	if bV == 1 {
		W = v
		X = w
		Y = x
		Z = y
		aa = z
		ab = 0
		goto a
	}
	T = av
	goto n
x:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 40
	bm = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	br = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = bn
	an = bv
	J = bw
	K = bp
	L = bq
	N = br
	O = bs
	P = bt
	Q = bu
	R = bo
	goto y
J:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = n
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 40
	av = 0
	goto c
z:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ao = bD
	goto A
B:
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	n = ap
	aq = base.B2i32(ap == 0)
	goto C
D:
	if aq != 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n+4)))
	S = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ar = bG - S
	as = n + S
	B = (-12 - as) & 3
	if uint32(ar) < uint32(B) {
		goto d
	}
	if !(uint32(ar-B) < 44) {
		*(*int32)(unsafe.Add(a, uint32(n+8))) = B + S + 44
		c = B + (as + 12)
		goto H
	}
d:
	goto E
F:
	m.StepsLeft = d - 1
	bI = Fn9182(m, A, 44, 4)
	a = m.M
	d = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto J
	}
	au = bI
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(R)
	bL = 94
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bL)
	dd = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = de
	df = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = df
	av = c
	goto c
o:
	m.G0 = b + 48
	m.StepsLeft = d
	return T
p:
	aw = 0
	bY = m.G1
	if bY == 2 {
		goto K
	}
	ax = aw
L:
	b5 = m.G1
	if b5 == 2 {
		goto M
	}
	ay = aw
N:
	cc = m.G1
	if cc == 0 {
		goto O
	}
	U = ax
P:
	ce = m.G1
	az = 0
	if base.B2i32(ce == az)|base.B2i32(ay == az) != 0 {
		goto Q
	}
R:
	ch = m.G1
	if ch == 0 {
		goto S
	}
T:
	aB = 1
	cs = m.G1
	if cs == aB {
		W = C
		X = D
		Y = E
		Z = F
		aa = G
		ab = aB
		goto a
	}
	goto q
K:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ax = b4
	goto L
U:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + aA
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = U
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + aA
	goto T
M:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ay = cb
	goto N
O:
	cd = m.G0
	q = cd - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 5423
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16870550
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(q))) = 16973257
	U = q
	goto P
Q:
	m.StepsLeft = d - 1
	cf = Fn9809(m, 18694048, 17011899, U)
	a = m.M
	d = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto U
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aH = 0
	cv = m.G1
	if cv == 2 {
		goto V
	}
	aI = aH
W:
	cC = m.G1
	if cC == 2 {
		goto X
	}
	aJ = aH
Y:
	cJ = m.G1
	if cJ == 0 {
		goto Z
	}
	V = aI
aa:
	cL = m.G1
	aK = 0
	if base.B2i32(cL == aK)|base.B2i32(aJ == aK) != 0 {
		goto ab
	}
ac:
	cO = m.G1
	if cO == 0 {
		goto ad
	}
ae:
	cZ = m.G1
	if cZ == 1 {
		W = aC
		X = aD
		Y = aE
		Z = aF
		aa = aG
		ab = 2
		goto a
	}
	goto u
V:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aI = cB
	goto W
af:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + aL
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = V
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + aL
	goto ae
X:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aJ = cI
	goto Y
Z:
	cK = m.G0
	r = cK - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 5424
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 16870550
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(r))) = 16926557
	V = r
	goto aa
ab:
	m.StepsLeft = d - 1
	cM = Fn9809(m, 18694048, 17011899, V)
	a = m.M
	d = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto af
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, aM, aN, aO, aP, aQ, g, aR, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var j, l, k, s, H, I, ac, ad, ae, a0, a1, a2, a3, a4, a5, a6 int32
	var t, a7, a8, af, ag, b, o, p, a9, ba, ah, bb, ai, u, aj, ak int32
	var bc, bd, be, al, bf, bg, v, w, x, y, z, bh, am, bi, bj, bk int32
	var bl, bm, e, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, A, an, J int32
	var K, L, N, O, P, Q, R, bx, by, bz, bA, bB, bC, bD, ao, bE int32
	var ap, n, aq, bF, bG, S, ar, as, B, bH, at, bI, bJ, au, c, bK int32
	var bL, bM, bN, bO, bP, bQ, bR, f, bS, bT, bU, av, bV, T, bW, C int32
	var D, E, F, G, bX, aw, bY, bZ, b0, b1, b2, b3, b4, ax, b5, b6 int32
	var b7, b8, b9, ca, cb, ay, cc, cd, q, U, ce, az, cf, cg, ch, ci int32
	var cj, ck, cl, cm, aA, cn, co, cp, cq, cr, aB, cs, ct, aC, aD, aE int32
	var aF, aG, cu, aH, cv, cw, cx, cy, cz, cA, cB, aI, cC, cD, cE, cF int32
	var cG, cH, cI, aJ, cJ, cK, r, V, cL, aK, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, aL, cU, cV, cW, cX, cY, cZ, c0, W, X, Y, Z, aa, ab int32
	var c1, c2, c3, c4, c5, c6, h, c7, c8, c9 int32
	var da, db, dc, dd, de, df int64
	_, _ = cf, cM
	i = 0
	aM = m.G1
	if aM == 2 {
		goto e
	}
	j = l0
	l = l1
	k = l2
	s = l3
	H = l4
	I = l5
	ac = i
	ad = i
	ae = i
f:
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	t = i
h:
	a7 = m.G1
	if a7 == 0 {
		goto i
	}
	b = ac
	o = ad
	p = ae
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	v = j
	w = l
	x = k
	y = o
	z = p
l:
	bh = m.G1
	am = 0
	if base.B2i32(bh == am)|base.B2i32(t == am) != 0 {
		goto m
	}
	T = x
n:
	bW = m.G1
	if bW == 0 {
		goto o
	}
	C = v
	D = w
	E = T
	F = y
	G = z
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(t == 1) != 0 {
		goto p
	}
q:
	ct = m.G1
	if ct == 0 {
		goto r
	}
	aC = C
	aD = D
	aE = E
	aF = F
	aG = G
s:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(t == 2) != 0 {
		goto t
	}
u:
	c0 = m.G1
	if c0 == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 36
	aQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+28))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+32))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = aR
	l = aZ
	k = aS
	s = aT
	H = aU
	I = aV
	ac = aW
	ad = aX
	ae = aY
	goto f
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = ab
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(h))) = W
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = aa
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 36
	m.StepsLeft = d
	return 0
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	t = a6
	goto h
i:
	a8 = m.G0
	af = a8 - 48
	m.G0 = af
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	b = af
	o = ag - 89
	p = ag
	goto j
k:
	switch o {
	case 0, 8:
		goto w
	case 1, 2, 3, 4, 5, 6, 7:
		C = j
		D = l
		E = k
		F = o
		G = p
		goto b
	default:
	}
	if p != 19 {
		C = j
		D = l
		E = k
		F = o
		G = p
		goto b
	}
w:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if ba != 141 {
		aC = j
		aD = l
		aE = k
		aF = o
		aG = p
		goto s
	}
	ah = j + 28
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = bb + 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	u = 8
	aj = l + u
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	bc = *(*int32)(unsafe.Add(a, uint32(s+12)))
	bd = *(*int32)(unsafe.Add(a, uint32(s+u)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bc + (bd - ak)
	be = *(*int32)(unsafe.Add(a, uint32(k+u)))
	al = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be - al
	bf = *(*int32)(unsafe.Add(a, uint32(j+172)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al - bf
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	da = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = da
	db = *(*int64)(unsafe.Add(a, uint32(aj)))
	dc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = db
	v = b + 24
	w = b + 16
	x = bg
	y = b + u
	z = ai
	goto l
m:
	bi = m.G1
	if bi == 2 {
		goto x
	}
	A = x
	an = i
	J = z
	K = v
	L = w
	N = y
	O = s
	P = H
	Q = I
	R = i
y:
	bx = m.G1
	if bx == 2 {
		goto z
	}
	ao = i
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	n = an
	aq = i
C:
	bF = m.G1
	if bF == 0 {
		goto D
	}
E:
	bH = m.G1
	at = 0
	if base.B2i32(bH == at)|base.B2i32(ao == at) != 0 {
		goto F
	}
	au = n
G:
	c = au
H:
	bK = m.G1
	if bK == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bV = m.G1
	if bV == 1 {
		W = v
		X = w
		Y = x
		Z = y
		aa = z
		ab = 0
		goto a
	}
	T = av
	goto n
x:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 40
	bm = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	br = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bt = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	A = bn
	an = bv
	J = bw
	K = bp
	L = bq
	N = br
	O = bs
	P = bt
	Q = bu
	R = bo
	goto y
J:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = n
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 40
	av = 0
	goto c
z:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ao = bD
	goto A
B:
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	n = ap
	aq = base.B2i32(ap == 0)
	goto C
D:
	if aq != 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(n+4)))
	S = *(*int32)(unsafe.Add(a, uint32(n+8)))
	ar = bG - S
	as = n + S
	B = (-12 - as) & 3
	if uint32(ar) < uint32(B) {
		goto d
	}
	if !(uint32(ar-B) < 44) {
		*(*int32)(unsafe.Add(a, uint32(n+8))) = B + S + 44
		c = B + (as + 12)
		goto H
	}
d:
	goto E
F:
	m.StepsLeft = d - 1
	bI = Fn9182(m, A, 44, 4)
	a = m.M
	d = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto J
	}
	au = bI
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(R)
	bL = 96
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bL)
	dd = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(L)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = de
	df = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = df
	av = c
	goto c
o:
	m.G0 = b + 48
	m.StepsLeft = d
	return T
p:
	aw = 0
	bY = m.G1
	if bY == 2 {
		goto K
	}
	ax = aw
L:
	b5 = m.G1
	if b5 == 2 {
		goto M
	}
	ay = aw
N:
	cc = m.G1
	if cc == 0 {
		goto O
	}
	U = ax
P:
	ce = m.G1
	az = 0
	if base.B2i32(ce == az)|base.B2i32(ay == az) != 0 {
		goto Q
	}
R:
	ch = m.G1
	if ch == 0 {
		goto S
	}
T:
	aB = 1
	cs = m.G1
	if cs == aB {
		W = C
		X = D
		Y = E
		Z = F
		aa = G
		ab = aB
		goto a
	}
	goto q
K:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ax = b4
	goto L
U:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = 0
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + aA
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = U
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + aA
	goto T
M:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ay = cb
	goto N
O:
	cd = m.G0
	q = cd - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 5463
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 16870255
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(q))) = 16973257
	U = q
	goto P
Q:
	m.StepsLeft = d - 1
	cf = Fn9809(m, 18694048, 17011899, U)
	a = m.M
	d = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto U
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aH = 0
	cv = m.G1
	if cv == 2 {
		goto V
	}
	aI = aH
W:
	cC = m.G1
	if cC == 2 {
		goto X
	}
	aJ = aH
Y:
	cJ = m.G1
	if cJ == 0 {
		goto Z
	}
	V = aI
aa:
	cL = m.G1
	aK = 0
	if base.B2i32(cL == aK)|base.B2i32(aJ == aK) != 0 {
		goto ab
	}
ac:
	cO = m.G1
	if cO == 0 {
		goto ad
	}
ae:
	cZ = m.G1
	if cZ == 1 {
		W = aC
		X = aD
		Y = aE
		Z = aF
		aa = aG
		ab = 2
		goto a
	}
	goto u
V:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	aI = cB
	goto W
af:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + aL
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = V
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + aL
	goto ae
X:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aJ = cI
	goto Y
Z:
	cK = m.G0
	r = cK - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 5464
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 16870255
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 16908823
	*(*int32)(unsafe.Add(a, uint32(r))) = 16926514
	V = r
	goto aa
ab:
	m.StepsLeft = d - 1
	cM = Fn9809(m, 18694048, 17011899, V)
	a = m.M
	d = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto af
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	var ak, g7, g8, g9, cN, ha, v, hb, hc, z, d, hd, he, al, hf, cO int32
	var hg, hh, hi, hj, hk, be, hl, hm, hn, bf, bg, cP, ho, hp, hq, hr int32
	var hs, ht, hu, bh, hv, hw, O, hx, am, an, hy, cQ, hz, hA, cR, hB int32
	var ao, hC, bi, hD, hE, cS, hF, cT, cU, hG, hH, hI, hJ, hK, hL, bj int32
	var hM, hN, hO, cV, hP, A, hQ, hR, cW, hS, hT, ap, P, D, hU, cX int32
	var hV, hW, hX, hY, hZ, aq, h0, h1, h2, h3, ar, bk, bl, cY, h4, h5 int32
	var h6, h7, h8, h9, ia, cZ, ib, ic, bm, id, c0, ie, ig, c1, ih, ii int32
	var ij, ik, il, im, in, as, io, ip, iq, c2, ir, Q, is, it, iu, at int32
	var iv, iw, ix, iy, iz, iA, bn, iB, iC, iD, au, bo, av, iE, iF, iG int32
	var iH, iI, iJ, iK, bp, iL, c3, iM, iN, iO, c4, iP, iQ, c5, iR, iS int32
	var iT, iU, iV, iW, bq, iX, iY, iZ, c6, i0, c7, i1, aw, c8, br, bs int32
	var i2, i3, ax, i4, c9, i5, i6, i7, i8, i9, bt, ja, jb, jc, bu, bv int32
	var da, jd, je, jf, jg, jh, ji, jj, bw, jk, jl, R, jm, ay, az, jn int32
	var db, jo, jp, dc, jq, aA, jr, bx, js, jt, dd, ju, de, df, jv, jw int32
	var jx, jy, jz, jA, by, jB, jC, jD, dg, jE, bz, jF, S, dh, T, bA int32
	var jG, jH, E, jI, di, jJ, jK, jL, jM, jN, bB, jO, jP, jQ, bC, bD int32
	var dj, jR, jS, jT, jU, jV, jW, jX, bE, jY, jZ, U, j0, aB, aC, j1 int32
	var dk, j2, j3, dl, j4, aD, j5, bF, j6, j7, dm, j8, dn, do, j9, ka int32
	var kb, kc, kd, ke, bG, kf, kg, kh, dp, ki, F, kj, kk, kl, aE, km int32
	var dq, kn, ko, kp, kq, kr, bH, ks, kt, ku, aF, bI, aG, kv, kw, kx int32
	var ky, kz, kA, kB, bJ, kC, dr, kD, kE, kF, ds, kG, kH, dt, kI, kJ int32
	var kK, kL, kM, kN, bK, kO, kP, kQ, du, kR, dv, kS, aH, dw, bL, bM int32
	var kT, kU, aI, kV, dx, kW, kX, kY, kZ, k0, bN, k1, k2, k3, bO, bP int32
	var dy, k4, k5, k6, k7, k8, k9, la, bQ, lb, lc, V, ld, aJ, aK, le int32
	var dz, lf, lg, dA, lh, aL, li, bR, lj, lk, dB, ll, dC, dD, lm, ln int32
	var lo, lp, lq, lr, bS, ls, lt, lu, dE, lv, bT, lw, bU, dF, dG, bV int32
	var lx, ly, bW, lz, dH, lA, lB, lC, lD, lE, bX, lF, lG, lH, bY, bZ int32
	var dI, lI, lJ, lK, lL, lM, lN, lO, b0, lP, lQ, W, lR, aM, aN, lS int32
	var dJ, lT, lU, dK, lV, aO, lW, b1, lX, lY, dL, lZ, dM, dN, l4, l5 int32
	var l6, l7, l8, l9, b2, ma, mb, mc, dO, md, dP, s, t, me, g, h int32
	var i, j, k, l, n, o, mf, mg, mh, mi, mj, mk, w, ml, mm, mn int32
	_, _ = iO, kF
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
	hd = m.G1
	if hd == 0 {
		goto ah
	}
	al = z
ai:
	hf = m.G1
	if base.B2i32(hf == 0)|base.B2i32(c == 6) != 0 {
		goto aj
	}
	A = al
ak:
	hQ = m.G1
	if hQ == 0 {
		goto al
	}
	ap = v
	P = e
	D = p
am:
	hU = m.G1
	if base.B2i32(hU == 0)|base.B2i32(c == 7) != 0 {
		goto an
	}
	Q = ap
ao:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(c == 8) != 0 {
		goto ap
	}
	at = P
aq:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(c == 9) != 0 {
		goto ar
	}
	c7 = Q
as:
	i1 = m.G1
	if i1 == 0 {
		s = A
		t = d
		goto b
	}
	aw = c7
	c8 = at
	br = D
	bs = A
at:
	i2 = m.G1
	if i2 == 0 {
		goto au
	}
	ax = c8
av:
	i4 = m.G1
	if base.B2i32(i4 == 0)|base.B2i32(c == 10) != 0 {
		goto aw
	}
	bz = bs
ax:
	jF = m.G1
	if jF == 0 {
		s = bz
		t = d
		goto b
	}
	S = aw
	dh = ax
	T = br
	bA = bz
ay:
	jG = m.G1
	if jG == 0 {
		goto az
	}
	E = dh
aA:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(c == 11) != 0 {
		goto aB
	}
	F = bA
aC:
	kj = m.G1
	if base.B2i32(kj == 0)|base.B2i32(c == 12) != 0 {
		goto aD
	}
	aE = S
aE:
	km = m.G1
	if base.B2i32(km == 0)|base.B2i32(c == 13) != 0 {
		goto aF
	}
	dv = aE
aG:
	kS = m.G1
	if kS == 0 {
		s = F
		t = d
		goto b
	}
	aH = dv
	dw = E
	bL = T
	bM = F
aH:
	kT = m.G1
	if kT == 0 {
		goto aI
	}
	aI = dw
aJ:
	kV = m.G1
	if base.B2i32(kV == 0)|base.B2i32(c == 14) != 0 {
		goto aK
	}
	bT = bM
aL:
	lw = m.G1
	if lw == 0 {
		s = bT
		t = d
		goto b
	}
	bU = aH
	dF = aI
	dG = bL
	bV = bT
aM:
	lx = m.G1
	if lx == 0 {
		goto aN
	}
	bW = dF
aO:
	lz = m.G1
	if base.B2i32(lz == 0)|base.B2i32(c == 15) != 0 {
		goto aP
	}
	dP = bV
aQ:
	s = dP
	t = d
b:
	me = m.G1
	if me == 0 {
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
	mf = m.G2
	mg = *(*int32)(unsafe.Add(a, uint32(mf)))
	*(*int32)(unsafe.Add(a, uint32(mg))) = o
	mh = m.G2
	mi = m.G2
	mj = *(*int32)(unsafe.Add(a, uint32(mi)))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mj + 4
	mk = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(mk)))
	*(*int32)(unsafe.Add(a, uint32(w))) = X
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	ml = m.G2
	mm = m.G2
	mn = *(*int32)(unsafe.Add(a, uint32(mm)))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mn + 32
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
	eu = Fn4592(m, 12)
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
	ey = Fn4592(m, 1024)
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
	eM = *(*int32)(unsafe.Add(a, _consts[103]))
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
	ab = 16779170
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
	e7 = Fn7543(m, ab, ac)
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
	fb = Fn6087(m, aZ, aY, aV)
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
	fq = Fn9242(m, y, r, C)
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
	fL = Fn3614(m)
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
	fO = *(*int32)(unsafe.Add(a, _consts[83]))
	if fO <= ct {
		a6 = 0
		goto h
	}
	fP = *(*int32)(unsafe.Add(a, uint32(ct<<4)+uint32(_consts[84])))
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
	gl = Fn3569(m, af)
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
	gp = *(*int32)(unsafe.Add(a, _consts[83]))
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
	gq = *(*int32)(unsafe.Add(a, uint32(cC<<4)+uint32(_consts[84])))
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
	gW = *(*int32)(unsafe.Add(a, _consts[22]))
	bd = gW
	goto bM
bN:
	m.StepsLeft = b - 1
	gY = Fn7527(m, bd, aj, bb, bc)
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
	m.StepsLeft = b - 1
	Fn4615(m, hc)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4615(m, r)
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
	he = *(*int32)(unsafe.Add(a, _consts[104]))
	al = he
	goto ai
aj:
	cO = 0
	hg = m.G1
	if hg == 2 {
		goto bR
	}
	bf = al
	bg = v
	cP = cO
bS:
	ho = m.G1
	if ho == 2 {
		goto bT
	}
	bh = cO
bU:
	hv = m.G1
	if hv == 0 {
		goto bV
	}
	am = bg
	an = cP
bW:
	hy = m.G1
	cQ = 0
	if base.B2i32(hy == cQ)|base.B2i32(bh == cQ) != 0 {
		goto bX
	}
	cR = am
bY:
	hB = m.G1
	if hB != 0 {
		goto bZ
	}
	ao = an + 8
b0:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(bh == 1) != 0 {
		goto b1
	}
	cS = ao
b2:
	hF = m.G1
	if hF == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hP = m.G1
	if hP == 1 {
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
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj - 12
	hk = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = *(*int32)(unsafe.Add(a, uint32(be)))
	hm = *(*int32)(unsafe.Add(a, uint32(be)+8))
	hn = *(*int32)(unsafe.Add(a, uint32(be)+4))
	bf = hl
	bg = hn
	cP = hm
	goto bS
l:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = cU
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bf
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(bj)+8)) = an
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 12
	cV = 0
	goto k
bT:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	bh = hu
	goto bU
bV:
	hw = m.G0
	O = hw - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bg
	hx = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = hx
	am = O + 8
	an = O
	goto bW
bX:
	m.StepsLeft = b - 1
	hz = Fn7606(m, am)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		cT = am
		cU = 0
		goto l
	}
	cR = hz
	goto bY
bZ:
	ao = cR
	goto b0
b1:
	bi = 1
	m.StepsLeft = b - 1
	hD = Fn6087(m, bi, ao, bf)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == bi {
		cT = ao
		cU = bi
		goto l
	}
	cS = hD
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
	hS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	hT = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ap = hS
	P = hT
	D = cW
	goto am
b4:
	hR = *(*int32)(unsafe.Add(a, _consts[6]))
	cW = hR
	goto b5
an:
	cX = 0
	hV = m.G1
	if hV == 2 {
		goto b6
	}
	ar = ap
	bk = P
	bl = D
	cY = cX
b7:
	h4 = m.G1
	if h4 == 2 {
		goto b8
	}
	cZ = cX
b9:
	ib = m.G1
	if ib == 0 {
		goto ca
	}
	bm = cY
cb:
	id = m.G1
	c0 = 0
	if base.B2i32(id == c0)|base.B2i32(cZ == c0) != 0 {
		goto cc
	}
	c1 = ar
cd:
	ih = m.G1
	if ih == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ir = m.G1
	if ir == 1 {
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
	hW = m.G2
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hY - 16
	hZ = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h0 = *(*int32)(unsafe.Add(a, uint32(aq)))
	h1 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	h2 = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	h3 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = h0
	bk = h1
	bl = h2
	cY = h3
	goto b7
cf:
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = 0
	ik = m.G2
	il = m.G2
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(ik))) = im + 4
	in = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bm
	io = m.G2
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(io))) = iq + 16
	c2 = 0
	goto m
b8:
	h5 = m.G2
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	*(*int32)(unsafe.Add(a, uint32(h5))) = h7 - 4
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	cZ = ia
	goto b9
ca:
	ic = *(*int32)(unsafe.Add(a, _consts[22]))
	bm = ic
	goto cb
cc:
	m.StepsLeft = b - 1
	ie = Fn7527(m, bm, ar, bk, bl)
	a = m.M
	b = m.StepsLeft
	ig = m.G1
	if ig == 1 {
		goto cf
	}
	c1 = ie
	goto cd
ce:
	c2 = c1
	goto m
ap:
	m.StepsLeft = b - 1
	it = Fn7939(m, 16856718, 5)
	a = m.M
	b = m.StepsLeft
	iu = m.G1
	if iu == 1 {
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
	at = it
	goto aq
ar:
	iw = m.G1
	if iw == 2 {
		goto cg
	}
	au = A
	bo = at
	av = Q
ch:
	iE = m.G1
	if iE == 2 {
		goto ci
	}
	bp = 0
cj:
	iL = m.G1
	c3 = 0
	if base.B2i32(iL == c3)|base.B2i32(bp == c3) != 0 {
		goto ck
	}
cl:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(bp == 1) != 0 {
		goto cm
	}
cn:
	iQ = m.G1
	if iQ == 0 {
		goto co
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	i0 = m.G1
	if i0 == 1 {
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
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 12
	iA = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = *(*int32)(unsafe.Add(a, uint32(bn)))
	iC = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	au = iB
	bo = iC
	av = iD
	goto ch
o:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = c5
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + 4
	iW = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = au
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = av
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 12
	c6 = 0
	goto n
ci:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 4
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	bp = iK
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn8498(m, au)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		c5 = 0
		goto o
	}
	goto cl
cm:
	m.StepsLeft = b - 1
	iO = Fn8501(m, au, bo, av)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	iP = m.G1
	if iP == c4 {
		c5 = c4
		goto o
	}
	goto cn
co:
	c6 = av
	goto n
au:
	i3 = *(*int32)(unsafe.Add(a, _consts[7]))
	ax = i3
	goto av
aw:
	c9 = 0
	i5 = m.G1
	if i5 == 2 {
		goto cp
	}
	bu = ax
	bv = aw
	da = c9
cq:
	jd = m.G1
	if jd == 2 {
		goto cr
	}
	bw = c9
cs:
	jk = m.G1
	if jk == 0 {
		goto ct
	}
	ay = bv
	az = da
cu:
	jn = m.G1
	db = 0
	if base.B2i32(jn == db)|base.B2i32(bw == db) != 0 {
		goto cv
	}
	dc = ay
cw:
	jq = m.G1
	if jq != 0 {
		goto cx
	}
	aA = az + 8
cy:
	jr = m.G1
	if base.B2i32(jr == 0)|base.B2i32(bw == 1) != 0 {
		goto cz
	}
	dd = aA
cA:
	ju = m.G1
	if ju == 0 {
		goto cB
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	jE = m.G1
	if jE == 1 {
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
	i6 = m.G2
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i6))) = i8 - 12
	i9 = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(i9)))
	ja = *(*int32)(unsafe.Add(a, uint32(bt)))
	jb = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	bu = ja
	bv = jc
	da = jb
	goto cq
q:
	jv = m.G2
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	*(*int32)(unsafe.Add(a, uint32(jw))) = df
	jx = m.G2
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jx))) = jz + 4
	jA = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bu
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = de
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = az
	jB = m.G2
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(jB))) = jD + 12
	dg = 0
	goto p
cr:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 4
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	bw = jj
	goto cs
ct:
	jl = m.G0
	R = jl - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bv
	jm = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = jm
	ay = R + 8
	az = R
	goto cu
cv:
	m.StepsLeft = b - 1
	jo = Fn7606(m, ay)
	a = m.M
	b = m.StepsLeft
	jp = m.G1
	if jp == 1 {
		de = ay
		df = 0
		goto q
	}
	dc = jo
	goto cw
cx:
	aA = dc
	goto cy
cz:
	bx = 1
	m.StepsLeft = b - 1
	js = Fn6087(m, bx, aA, bu)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == bx {
		de = aA
		df = bx
		goto q
	}
	dd = js
	goto cA
cB:
	m.G0 = az + 16
	dg = dd
	goto p
az:
	jH = *(*int32)(unsafe.Add(a, _consts[105]))
	E = jH
	goto aA
aB:
	di = 0
	jJ = m.G1
	if jJ == 2 {
		goto cC
	}
	bC = E
	bD = S
	dj = di
cD:
	jR = m.G1
	if jR == 2 {
		goto cE
	}
	bE = di
cF:
	jY = m.G1
	if jY == 0 {
		goto cG
	}
	aB = bD
	aC = dj
cH:
	j1 = m.G1
	dk = 0
	if base.B2i32(j1 == dk)|base.B2i32(bE == dk) != 0 {
		goto cI
	}
	dl = aB
cJ:
	j4 = m.G1
	if j4 != 0 {
		goto cK
	}
	aD = aC + 8
cL:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(bE == 1) != 0 {
		goto cM
	}
	dm = aD
cN:
	j8 = m.G1
	if j8 == 0 {
		goto cO
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ki = m.G1
	if ki == 1 {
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
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM - 12
	jN = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(jN)))
	jO = *(*int32)(unsafe.Add(a, uint32(bB)))
	jP = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	bC = jO
	bD = jQ
	dj = jP
	goto cD
s:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = do
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bC
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = aC
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 12
	dp = 0
	goto r
cE:
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU - 4
	jV = m.G2
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	bE = jX
	goto cF
cG:
	jZ = m.G0
	U = jZ - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = bD
	j0 = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = j0
	aB = U + 8
	aC = U
	goto cH
cI:
	m.StepsLeft = b - 1
	j2 = Fn7606(m, aB)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		dn = aB
		do = 0
		goto s
	}
	dl = j2
	goto cJ
cK:
	aD = dl
	goto cL
cM:
	bF = 1
	m.StepsLeft = b - 1
	j6 = Fn6087(m, bF, aD, bC)
	a = m.M
	b = m.StepsLeft
	j7 = m.G1
	if j7 == bF {
		dn = aD
		do = bF
		goto s
	}
	dm = j6
	goto cN
cO:
	m.G0 = aC + 16
	dp = dm
	goto r
aD:
	m.StepsLeft = b - 1
	kk = Fn7939(m, 16856718, 5)
	a = m.M
	b = m.StepsLeft
	kl = m.G1
	if kl == 1 {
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
	aE = kk
	goto aE
aF:
	dq = 2
	kn = m.G1
	if kn == dq {
		goto cP
	}
	aF = F
	bI = aE
	aG = dq
cQ:
	kv = m.G1
	if kv == 2 {
		goto cR
	}
	bJ = 0
cS:
	kC = m.G1
	dr = 0
	if base.B2i32(kC == dr)|base.B2i32(bJ == dr) != 0 {
		goto cT
	}
cU:
	kE = m.G1
	if base.B2i32(kE == 0)|base.B2i32(bJ == 1) != 0 {
		goto cV
	}
cW:
	kH = m.G1
	if kH == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	kR = m.G1
	if kR == 1 {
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
	ko = m.G2
	kp = m.G2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kq - 12
	kr = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = *(*int32)(unsafe.Add(a, uint32(bH)))
	kt = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	aF = ks
	bI = kt
	aG = ku
	goto cQ
u:
	kI = m.G2
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = dt
	kK = m.G2
	kL = m.G2
	kM = *(*int32)(unsafe.Add(a, uint32(kL)))
	*(*int32)(unsafe.Add(a, uint32(kK))) = kM + 4
	kN = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(kN)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aF
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bI
	*(*int32)(unsafe.Add(a, uint32(bK)+8)) = aG
	kO = m.G2
	kP = m.G2
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	*(*int32)(unsafe.Add(a, uint32(kO))) = kQ + 12
	du = 0
	goto t
cR:
	kw = m.G2
	kx = m.G2
	ky = *(*int32)(unsafe.Add(a, uint32(kx)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = ky - 4
	kz = m.G2
	kA = *(*int32)(unsafe.Add(a, uint32(kz)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	bJ = kB
	goto cS
cT:
	m.StepsLeft = b - 1
	Fn8498(m, aF)
	a = m.M
	b = m.StepsLeft
	kD = m.G1
	if kD == 1 {
		dt = 0
		goto u
	}
	goto cU
cV:
	m.StepsLeft = b - 1
	kF = Fn8501(m, aF, bI, aG)
	a = m.M
	b = m.StepsLeft
	ds = 1
	kG = m.G1
	if kG == ds {
		dt = ds
		goto u
	}
	goto cW
cX:
	du = aG
	goto t
aI:
	kU = *(*int32)(unsafe.Add(a, _consts[106]))
	aI = kU
	goto aJ
aK:
	dx = 0
	kW = m.G1
	if kW == 2 {
		goto cY
	}
	bO = aI
	bP = aH
	dy = dx
cZ:
	k4 = m.G1
	if k4 == 2 {
		goto c0
	}
	bQ = dx
c1:
	lb = m.G1
	if lb == 0 {
		goto c2
	}
	aJ = bP
	aK = dy
c3:
	le = m.G1
	dz = 0
	if base.B2i32(le == dz)|base.B2i32(bQ == dz) != 0 {
		goto c4
	}
	dA = aJ
c5:
	lh = m.G1
	if lh != 0 {
		goto c6
	}
	aL = aK + 8
c7:
	li = m.G1
	if base.B2i32(li == 0)|base.B2i32(bQ == 1) != 0 {
		goto c8
	}
	dB = aL
c9:
	ll = m.G1
	if ll == 0 {
		goto da
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lv = m.G1
	if lv == 1 {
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
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 12
	k0 = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(k0)))
	k1 = *(*int32)(unsafe.Add(a, uint32(bN)))
	k2 = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	k3 = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	bO = k1
	bP = k3
	dy = k2
	goto cZ
w:
	lm = m.G2
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	*(*int32)(unsafe.Add(a, uint32(ln))) = dD
	lo = m.G2
	lp = m.G2
	lq = *(*int32)(unsafe.Add(a, uint32(lp)))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lq + 4
	lr = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bO
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = dC
	*(*int32)(unsafe.Add(a, uint32(bS)+8)) = aK
	ls = m.G2
	lt = m.G2
	lu = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lu + 12
	dE = 0
	goto v
c0:
	k5 = m.G2
	k6 = m.G2
	k7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	*(*int32)(unsafe.Add(a, uint32(k5))) = k7 - 4
	k8 = m.G2
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = *(*int32)(unsafe.Add(a, uint32(k9)))
	bQ = la
	goto c1
c2:
	lc = m.G0
	V = lc - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bP
	ld = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ld
	aJ = V + 8
	aK = V
	goto c3
c4:
	m.StepsLeft = b - 1
	lf = Fn7606(m, aJ)
	a = m.M
	b = m.StepsLeft
	lg = m.G1
	if lg == 1 {
		dC = aJ
		dD = 0
		goto w
	}
	dA = lf
	goto c5
c6:
	aL = dA
	goto c7
c8:
	bR = 1
	m.StepsLeft = b - 1
	lj = Fn6087(m, bR, aL, bO)
	a = m.M
	b = m.StepsLeft
	lk = m.G1
	if lk == bR {
		dC = aL
		dD = bR
		goto w
	}
	dB = lj
	goto c9
da:
	m.G0 = aK + 16
	dE = dB
	goto v
aN:
	ly = *(*int32)(unsafe.Add(a, _consts[107]))
	bW = ly
	goto aO
aP:
	dH = 0
	lA = m.G1
	if lA == 2 {
		goto db
	}
	bY = bW
	bZ = bU
	dI = dH
dc:
	lI = m.G1
	if lI == 2 {
		goto dd
	}
	b0 = dH
de:
	lP = m.G1
	if lP == 0 {
		goto df
	}
	aM = bZ
	aN = dI
dg:
	lS = m.G1
	dJ = 0
	if base.B2i32(lS == dJ)|base.B2i32(b0 == dJ) != 0 {
		goto dh
	}
	dK = aM
di:
	lV = m.G1
	if lV != 0 {
		goto dj
	}
	aO = aN + 8
dk:
	lW = m.G1
	if base.B2i32(lW == 0)|base.B2i32(b0 == 1) != 0 {
		goto dl
	}
	dL = aO
dm:
	lZ = m.G1
	if lZ == 0 {
		goto dn
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	md = m.G1
	if md == 1 {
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
	lB = m.G2
	lC = m.G2
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	*(*int32)(unsafe.Add(a, uint32(lB))) = lD - 12
	lE = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(lE)))
	lF = *(*int32)(unsafe.Add(a, uint32(bX)))
	lG = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bY = lF
	bZ = lH
	dI = lG
	goto dc
y:
	l4 = m.G2
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = dN
	l6 = m.G2
	l7 = m.G2
	l8 = *(*int32)(unsafe.Add(a, uint32(l7)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = l8 + 4
	l9 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = bY
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = dM
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = aN
	ma = m.G2
	mb = m.G2
	mc = *(*int32)(unsafe.Add(a, uint32(mb)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = mc + 12
	dO = 0
	goto x
dd:
	lJ = m.G2
	lK = m.G2
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	*(*int32)(unsafe.Add(a, uint32(lJ))) = lL - 4
	lM = m.G2
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	b0 = lO
	goto de
df:
	lQ = m.G0
	W = lQ - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bZ
	lR = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = lR
	aM = W + 8
	aN = W
	goto dg
dh:
	m.StepsLeft = b - 1
	lT = Fn7606(m, aM)
	a = m.M
	b = m.StepsLeft
	lU = m.G1
	if lU == 1 {
		dM = aM
		dN = 0
		goto y
	}
	dK = lT
	goto di
dj:
	aO = dK
	goto dk
dl:
	b1 = 1
	m.StepsLeft = b - 1
	lX = Fn6087(m, b1, aO, bY)
	a = m.M
	b = m.StepsLeft
	lY = m.G1
	if lY == b1 {
		dM = aO
		dN = b1
		goto y
	}
	dL = lX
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
func Fn9745(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bX, bY, bZ, b0, b1, g, b2, b3, b4, b5, b6, b7, b8, r, f int32
	var s, aY, t, J, K, b9, ca, cb, cc, cd, ce, cf, i, cg, ch, aZ int32
	var j, ci, cj, a0, a1, ck, cl, cm, cn, co, u, cp, cq, cr, cs, ct int32
	var L, N, O, aq, a2, cu, cv, cw, cx, cy, cz, cA, ar, cB, cC, as int32
	var P, Q, cD, R, cE, a3, a4, cF, cG, at, cH, au, cI, cJ, a5, cK int32
	var a6, a7, cL, a8, a9, cM, cN, cO, cP, cQ, cR, v, cS, cT, cU, ba int32
	var cV, k, cW, cX, cY, cZ, S, T, U, w, c0, bb, c1, c2, c3, c4 int32
	var c5, x, c6, c7, c8, c9, da, V, W, X, av, bc, db, dc, dd, de int32
	var df, dg, dh, aw, di, dj, ax, Y, Z, dk, aa, dl, bd, be, dm, dn int32
	var ay, do, az, dp, dq, bf, dr, bg, bh, ds, bi, bj, dt, du, dv, dw int32
	var dx, dy, y, dz, dA, dB, bk, bl, dC, aA, dD, ab, bm, aB, aC, ac int32
	var dE, ad, dF, bn, dG, dH, z, dI, dJ, dK, ae, aD, aE, dL, bo, dM int32
	var dN, bp, l, aF, aG, aH, bq, dO, dP, aI, dQ, dR, dS, dT, dU, dV int32
	var af, dW, dX, dY, dZ, ag, aJ, aK, aL, d0, d1, d2, d3, d4, d5, d6 int32
	var d7, br, d8, d9, ea, eb, ec, n, ed, ee, ef, eg, eh, ei, ah, bs int32
	var bt, c, d, aM, ej, ek, el, em, en, eo, ep, bu, eq, er, ai, es int32
	var aj, et, bv, ak, eu, aN, o, bw, bx, by, bz, aO, bA, bB, bC, aP int32
	var bD, bE, ev, A, bF, ew, al, ex, am, ey, bG, an, ez, aQ, p, bH int32
	var bI, bJ, bK, aR, bL, bM, bN, aS, bO, bP, eA, B, bQ, aT, aU, eB int32
	var bR, eC, eD, bS, eE, eF, eG, eH, eI, eJ, eK, q, eL, eM, eN, bT int32
	var eO, aV, eP, bU, eQ, eR, eS, eT, eU, eV, ao, eW, eX, eY, aW, eZ int32
	var aX, e0, ap, e1, bV, bW, e2, C, D, E, F, G, H, I, e3, e4 int32
	var e5, e6, e7, e8, h, e9, fa, fb int32
	e = 0
	bX = m.G1
	if bX == 2 {
		goto m
	}
	r = l0
	f = l1
	s = e
	aY = e
	t = e
	J = e
	K = e
n:
	b9 = m.G1
	if b9 == 2 {
		goto o
	}
	i = e
p:
	cg = m.G1
	if cg == 0 {
		goto q
	}
	j = aY
r:
	ci = m.G1
	if ci != 0 {
		goto s
	}
	ab = r
	bm = s
	aB = t
	aC = J
	ac = K
t:
	dE = m.G1
	if dE != 0 {
		goto u
	}
	ad = j + 8
v:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
	z = ad
x:
	dI = m.G1
	if dI == 0 {
		goto y
	}
	ae = ab
	aD = aB
	aE = aC
z:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
	bp = ae
B:
	l = bp
	aF = z
	aG = aD
	aH = aE
	bq = ac
C:
	dO = m.G1
	if dO == 0 {
		goto D
	}
	aI = f
E:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(i == 4) != 0 {
		goto F
	}
	aX = l
G:
	e0 = m.G1
	if e0 == 0 {
		bW = aX
		goto H
	}
	ap = aX
f:
	e1 = m.G1
	if e1 == 0 {
		goto I
	}
	bV = ap
J:
	bW = bV
H:
	e2 = m.G1
	if e2 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 28
	b1 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = b2
	f = b8
	s = b3
	aY = b4
	t = b5
	J = b6
	K = b7
	goto n
a:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = I
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = H
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 28
	m.StepsLeft = b
	return 0
o:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	i = cf
	goto p
q:
	ch = m.G0
	aZ = ch - 16
	m.G0 = aZ
	j = aZ
	goto r
s:
	cj = m.G1
	a0 = 0
	if base.B2i32(cj == a0)|base.B2i32(i == a0) != 0 {
		goto L
	}
	k = s
M:
	cW = m.G1
	if cW == 0 {
		goto N
	}
	S = r
	T = t
	U = J
	w = K
O:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(i == 1) != 0 {
		goto P
	}
	aA = S
Q:
	dD = m.G1
	if dD == 0 {
		l = aA
		aF = k
		aG = T
		aH = U
		bq = w
		goto C
	}
	ab = aA
	bm = k
	aB = T
	aC = U
	ac = w
	goto t
L:
	a1 = 0
	ck = m.G1
	if ck == 2 {
		goto R
	}
	L = r
	N = s
	O = 18890524
	aq = t
	a2 = a1
S:
	cu = m.G1
	if cu == 2 {
		goto T
	}
	ar = a1
U:
	cB = m.G1
	if cB == 0 {
		goto V
	}
	P = aq
	Q = a2
W:
	cD = m.G1
	if cD == 0 {
		goto X
	}
	R = P
Y:
	cE = m.G1
	a3 = 0
	if base.B2i32(cE == a3)|base.B2i32(ar == a3) != 0 {
		goto Z
	}
	at = R
aa:
	cH = m.G1
	if cH == 0 {
		a7 = at
		goto ab
	}
	au = at
ac:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(ar == 1) != 0 {
		goto ad
	}
	a6 = au
ae:
	a7 = a6
ab:
	cL = m.G1
	if cL == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cV = m.G1
	if cV == 1 {
		C = r
		D = f
		E = s
		F = t
		G = J
		H = K
		I = 0
		goto a
	}
	k = ba
	goto M
R:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 20
	co = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(u)))
	cq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(u)+16))
	ct = *(*int32)(unsafe.Add(a, uint32(u)+4))
	L = cp
	N = ct
	O = cq
	aq = cr
	a2 = cs
	goto S
i:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = a9
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(v))) = L
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Q
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 20
	ba = 0
	goto h
T:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	ar = cA
	goto U
V:
	cC = m.G0
	as = cC - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aq
	P = 0
	Q = as
	goto W
X:
	if P != 0 {
		au = P
		goto ac
	}
	R = Q + 12
	goto Y
Z:
	a4 = 0
	m.StepsLeft = b - 1
	cF = Fn9729(m, L, N, O, R, a4)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		a8 = R
		a9 = a4
		goto i
	}
	at = cF
	goto aa
ad:
	m.StepsLeft = b - 1
	cJ = Fn9749(m, L, N, O)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	cK = m.G1
	if cK == a5 {
		a8 = au
		a9 = a5
		goto i
	}
	a6 = cJ
	goto ae
af:
	m.G0 = Q + 16
	ba = a7
	goto h
N:
	cX = base.B2i32(k == -1)
	if k == -1 {
		ap = cX
		goto f
	}
	cY = *(*int32)(unsafe.Add(a, _consts[108]))
	cZ = *(*int32)(unsafe.Add(a, _consts[109]))
	S = j + 12
	T = cY
	U = 18890516
	w = cZ
	goto O
P:
	bb = 0
	c1 = m.G1
	if c1 == 2 {
		goto ag
	}
	V = f
	W = S
	X = 18890516
	av = w
	bc = bb
ah:
	db = m.G1
	if db == 2 {
		goto ai
	}
	aw = bb
aj:
	di = m.G1
	if di == 0 {
		goto ak
	}
	Y = av
	Z = bc
al:
	dk = m.G1
	if dk == 0 {
		goto am
	}
	aa = Y
an:
	dl = m.G1
	bd = 0
	if base.B2i32(dl == bd)|base.B2i32(aw == bd) != 0 {
		goto ao
	}
	ay = aa
ap:
	do = m.G1
	if do == 0 {
		bh = ay
		goto aq
	}
	az = ay
ar:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(aw == 1) != 0 {
		goto as
	}
	bg = az
at:
	bh = bg
aq:
	ds = m.G1
	if ds == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bl = 1
	dC = m.G1
	if dC == bl {
		C = S
		D = f
		E = k
		F = T
		G = U
		H = w
		I = bl
		goto a
	}
	aA = bk
	goto Q
ag:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 20
	c5 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(x)))
	c7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	da = *(*int32)(unsafe.Add(a, uint32(x)+4))
	V = c6
	W = da
	X = c7
	av = c8
	bc = c9
	goto ah
k:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = bj
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = Z
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 20
	bk = 0
	goto j
ai:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aw = dh
	goto aj
ak:
	dj = m.G0
	ax = dj - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = av
	Y = 0
	Z = ax
	goto al
am:
	if Y != 0 {
		az = Y
		goto ar
	}
	aa = Z + 12
	goto an
ao:
	be = 0
	m.StepsLeft = b - 1
	dm = Fn9729(m, V, W, X, aa, be)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		bi = aa
		bj = be
		goto k
	}
	ay = dm
	goto ap
as:
	m.StepsLeft = b - 1
	dq = Fn9749(m, V, W, X)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dr = m.G1
	if dr == bf {
		bi = az
		bj = bf
		goto k
	}
	bg = dq
	goto at
au:
	m.G0 = Z + 16
	bk = bh
	goto j
u:
	ad = bm
	goto v
w:
	bn = 1
	m.StepsLeft = b - 1
	dG = Fn9729(m, ab, ad, 18890524, 18890528, bn)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == bn {
		C = ab
		D = f
		E = ad
		F = aB
		G = aC
		H = ac
		I = 2
		goto a
	}
	z = dG
	goto x
y:
	dJ = base.B2i32(z == -1)
	if z == -1 {
		ap = dJ
		goto f
	}
	dK = *(*int32)(unsafe.Add(a, _consts[108]))
	ae = j + 12
	aD = dK
	aE = 18890516
	goto z
A:
	bo = 1
	m.StepsLeft = b - 1
	dM = Fn9729(m, f, ae, 18890516, 18890520, bo)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == bo {
		C = ae
		D = f
		E = z
		F = aD
		G = aE
		H = ac
		I = 3
		goto a
	}
	bp = dM
	goto B
D:
	if l == -1 {
		ap = l
		goto f
	}
	dP = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = dP
	goto E
F:
	dR = m.G1
	if dR == 2 {
		goto av
	}
	ag = aI
	aJ = aF
	aK = aG
	aL = l
aw:
	d0 = m.G1
	d1 = m.G1
	if d1 == 2 {
		goto ax
	}
	br = 0
ay:
	if base.B2i32(d0 == 0)|base.B2i32(br == 0) != 0 {
		goto az
	}
	aV = ag
aA:
	eP = m.G1
	if eP == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eZ = m.G1
	if eZ == 1 {
		C = l
		D = aI
		E = aF
		F = aG
		G = aH
		H = bq
		I = 4
		goto a
	}
	aX = aW
	goto G
av:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 16
	dV = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(af)))
	dX = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	ag = dZ
	aJ = dW
	aK = dX
	aL = dY
	goto aw
aC:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = ag
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 16
	aW = 0
	goto g
ax:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	br = d7
	goto ay
az:
	d8 = m.G1
	if d8 == 2 {
		goto aD
	}
	ah = aJ
	bs = e
	bt = e
	c = aK
	d = ag
	aM = aL
aE:
	ej = m.G1
	if ej == 2 {
		goto aF
	}
	bu = e
aG:
	eq = m.G1
	if eq == 0 {
		goto aH
	}
	aT = bs
	aU = bt
aI:
	eB = m.G1
	bR = 0
	if base.B2i32(eB == bR)|base.B2i32(bu == bR) != 0 {
		goto aJ
	}
	bS = ah
aK:
	eE = m.G1
	if eE == 0 {
		bT = bS & 65535
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eO = m.G1
	if eO == 1 {
		goto aC
	}
	aV = bT
	goto aA
aD:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 24
	ec = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(n)))
	ee = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(n)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ah = ed
	bs = ei
	bt = eh
	c = ee
	d = eg
	aM = ef
	goto aE
aL:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = aU
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = aT
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 24
	bT = 0
	goto l
aF:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	bu = ep
	goto aG
aH:
	if c&3 == 0 {
		o = c
		goto b
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if er == 0 {
		goto aM
	}
	ai = c + 1
	if ai&3 == 0 {
		o = ai
		goto b
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if es == 0 {
		A = ai
		goto c
	}
	aj = c + 2
	if aj&3 == 0 {
		o = aj
		goto b
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if et == 0 {
		A = aj
		goto c
	}
	bv = 3
	ak = c + bv
	if ak&bv == 0 {
		o = ak
		goto b
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if eu == 0 {
		A = ak
		goto c
	}
	aN = c + 4
	if aN&3 != 0 {
		A = aN
		goto c
	}
	o = aN
b:
	bw = o - 5
	bx = o - 4
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = 4
	bz = bw + by
	aO = bx + by
	bA = *(*int32)(unsafe.Add(a, uint32(aO)))
	bB = -2139062144
	if (16843008-bA|bA)&bB == bB {
		bw = bz
		bx = aO
		goto aN
	}
	bC = bz
	aP = aO
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = 1
	bE = bC + bD
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if ev != 0 {
		bC = bE
		aP = aP + bD
		goto aO
	}
	A = bE
c:
	bF = A - c
aP:
	if d&3 == 0 {
		p = d
		goto d
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ew == 0 {
		goto aQ
	}
	al = d + 1
	if al&3 == 0 {
		p = al
		goto d
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if ex == 0 {
		B = al
		goto e
	}
	am = d + 2
	if am&3 == 0 {
		p = am
		goto d
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if ey == 0 {
		B = am
		goto e
	}
	bG = 3
	an = d + bG
	if an&bG == 0 {
		p = an
		goto d
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if ez == 0 {
		B = an
		goto e
	}
	aQ = d + 4
	if aQ&3 != 0 {
		B = aQ
		goto e
	}
	p = aQ
d:
	bH = p - 5
	bI = p - 4
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = 4
	bK = bH + bJ
	aR = bI + bJ
	bL = *(*int32)(unsafe.Add(a, uint32(aR)))
	bM = -2139062144
	if (16843008-bL|bL)&bM == bM {
		bH = bK
		bI = aR
		goto aR
	}
	bN = bK
	aS = aR
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = 1
	bP = bN + bO
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if eA != 0 {
		bN = bP
		aS = aS + bO
		goto aS
	}
	B = bP
e:
	bQ = B - d
aT:
	aT = bF
	aU = bQ
	goto aI
aM:
	bF = 0
	goto aP
aQ:
	bQ = 0
	goto aT
aJ:
	m.StepsLeft = b - 1
	eC = m.Wasi_snapshot_preview1.Path_rename(m, ah, c, aT, aM, d, aU)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto aL
	}
	bS = eC
	goto aK
aB:
	bU = 0
	if aV == bU {
		aW = bU
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = aV
	aW = -1
	goto g
I:
	*(*int32)(unsafe.Add(a, _consts[79])) = 44
	bV = -1
	goto J
K:
	m.G0 = j + 16
	m.StepsLeft = b
	return bW
}
func Fn9747(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ax, ay, az, aA, aB, n, aC, aD, aE, aF, U, V, W, X, aG int32
	var aH, aI, aJ, aK, aL, aM, j, aN, aO, Y, aP, D, e, aQ, aR, Z int32
	var aa, ab, E, ac, f, aS, o, aT, ad, aU, aV, aW, aX, aY, ae, aZ int32
	var a0, p, F, a1, a2, a3, a4, a5, a6, a7, a8, af, a9, ba, ag, bb int32
	var bc, bd, be, bf, bg, bh, ah, bi, bj, bk, ai, bl, k, bm, aj, G int32
	var bn, bo, H, q, bp, I, J, r, d, bq, br, bs, bt, bu, bv, K int32
	var bw, bx, by, s, L, N, bz, bA, bB, bC, bD, bE, bF, bG, ak, bH int32
	var bI, al, bJ, bK, bL, bM, bN, bO, bP, O, bQ, bR, bS, am, an, bT int32
	var t, bU, bV, bW, g, bX, ao, ap, u, aq, ar, v, h, bY, as, c int32
	var bZ, at, b0, P, w, b1, au, l, av, Q, R, b2, x, y, b3, b4 int32
	var b5, S, T, b6, b7, b8, b9, z, A, B, ca, cb, cc, cd, ce, cf int32
	var C, cg, ch, ci int32
	var aw int64
	i = 0
	ax = m.G1
	if ax == 2 {
		goto k
	}
	U = i
	V = i
	W = i
	X = i
l:
	aG = m.G1
	if aG == 2 {
		goto m
	}
	j = i
n:
	aN = m.G1
	if aN == 0 {
		goto o
	}
	D = V
	e = X
p:
	aQ = m.G1
	if aQ == 0 {
		goto q
	}
	aa = D
	ab = W
r:
	E = U
	ac = aa
	f = ab
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = m.G1
	if aS != 0 {
		goto t
	}
	o = e + 8
u:
	aT = m.G1
	ad = 0
	if base.B2i32(aT == ad)|base.B2i32(j == ad) != 0 {
		goto v
	}
	k = o
w:
	bm = m.G1
	if bm == 0 {
		goto x
	}
	H = E
	q = k
y:
	bp = m.G1
	if bp == 0 {
		goto z
	}
	r = H
	d = q
A:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 1) != 0 {
		goto B
	}
	t = r
C:
	bU = m.G1
	if bU == 0 {
		goto D
	}
	av = t
E:
	Q = av
	R = d
F:
	b2 = m.G1
	if b2 == 0 {
		goto G
	}
	x = Q
	y = R
e:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(j == 2) != 0 {
		goto H
	}
I:
	b5 = m.G1
	if b5 == 0 {
		goto J
	}
	S = x
	T = y
f:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(j == 3) != 0 {
		goto K
	}
L:
	b8 = m.G1
	if b8 == 0 {
		goto M
	}
b:
	b9 = m.G1
	if b9 == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
k:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 16
	aB = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	U = aF
	V = aC
	W = aE
	X = aD
	goto l
a:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = B
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(C))) = A
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = e
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 16
	m.StepsLeft = b
	return
m:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	j = aM
	goto n
o:
	aO = m.G0
	Y = aO - 16
	m.G0 = Y
	aP = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	D = aP & 1
	e = Y
	goto p
q:
	if D != 0 {
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	Z = aR & 1
	if Z != 0 {
		goto b
	}
	aa = Z
	ab = 3
	goto r
t:
	o = ac
	goto u
v:
	aU = m.G1
	if aU == 2 {
		goto P
	}
	p = f
	F = o
Q:
	a1 = m.G1
	a2 = m.G1
	if a2 == 2 {
		goto R
	}
	af = 0
S:
	if base.B2i32(a1 == 0)|base.B2i32(af == 0) != 0 {
		goto T
	}
	ag = p
U:
	bb = m.G1
	if bb == 0 {
		ai = ag & 65535
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bl = m.G1
	if bl == 1 {
		z = E
		A = o
		B = 0
		goto a
	}
	k = ai
	goto w
P:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 8
	aY = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	p = aZ
	F = a0
	goto Q
V:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = p
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = F
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 8
	ai = 0
	goto g
R:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	af = a8
	goto S
T:
	m.StepsLeft = b - 1
	a9 = m.Wasi_snapshot_preview1.Fd_prestat_get(m, p, F)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		goto V
	}
	ag = a9
	goto U
x:
	aj = 0
	G = base.B2i32(k == aj)
	if G != aj {
		bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
		H = G
		q = bo
		goto y
	}
	if k != 8 {
		x = G
		y = k
		goto e
	}
	bn = 1
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(bn)
	goto b
z:
	if q != 0 {
		Q = H
		R = q
		goto F
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.StepsLeft = b - 1
	J = Fn9848(m, I+1)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		S = I
		T = J
		goto f
	}
	r = I
	d = J
	goto A
B:
	br = m.G1
	if br == 2 {
		goto W
	}
	s = f
	L = r
	N = d
X:
	bz = m.G1
	bA = m.G1
	if bA == 2 {
		goto Y
	}
	ak = 0
Z:
	if base.B2i32(bz == 0)|base.B2i32(ak == 0) != 0 {
		goto aa
	}
	al = s
ab:
	bJ = m.G1
	if bJ == 0 {
		am = al & 65535
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	an = 1
	bT = m.G1
	if bT == an {
		z = r
		A = d
		B = an
		goto a
	}
	t = am
	goto C
W:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 12
	bv = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	bx = *(*int32)(unsafe.Add(a, uint32(K)+4))
	by = *(*int32)(unsafe.Add(a, uint32(K)+8))
	s = bw
	L = by
	N = bx
	goto X
ac:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(O))) = s
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = L
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 12
	am = 0
	goto h
Y:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ak = bG
	goto Z
aa:
	m.StepsLeft = b - 1
	bH = m.Wasi_snapshot_preview1.Fd_prestat_dir_name(m, s, N, L)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto ac
	}
	al = bH
	goto ab
D:
	if t != 0 {
		x = t
		y = d
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(bV+d))) = uint8(bW)
	g = *(*int32)(unsafe.Add(a, _consts[111]))
	bX = *(*int32)(unsafe.Add(a, _consts[112]))
	if g == bX {
		goto ad
	}
ae:
	c = d
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch bZ - 46 {
	case 0:
		goto af
	case 1:
		goto ag
	default:
	}
ah:
	m.StepsLeft = b - 1
	b0 = Fn9840(m, c)
	a = m.M
	b = m.StepsLeft
	P = b0 + 1
	m.StepsLeft = b - 1
	w = Fn9848(m, P)
	a = m.M
	b = m.StepsLeft
	if w == 0 {
		goto i
	}
	if P == 0 {
		goto i
	}
	base.MemoryCopy(m, w, c, P)
i:
	if w == 0 {
		l = -1
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = g + 1
	b1 = *(*int32)(unsafe.Add(a, _consts[113]))
	au = b1 + g<<3
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(au))) = w
	l = 0
j:
	m.StepsLeft = b - 1
	Fn9849(m, d)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		S = l
		T = d
		goto f
	}
	av = l
	goto E
ad:
	ao = *(*int32)(unsafe.Add(a, _consts[113]))
	ap = 8
	if g != 0 {
		goto ai
	}
	u = 4
aj:
	aw = base.I64_extend_i32_u(ap) * base.I64_extend_i32_u(u)
	aq = base.I32_wrap_i64(aw)
	if uint32(ap|u) < 65536 {
		v = aq
		goto ak
	}
	if base.I32_wrap_i64(int64(uint64(aw)>>32)) != 0 {
		goto al
	}
	ar = aq
am:
	v = ar
ak:
	m.StepsLeft = b - 1
	h = Fn9848(m, v)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto d
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(h-4))))
	if bY&3 == 0 {
		goto d
	}
	if v == 0 {
		goto d
	}
	base.MemoryFill(m, h, int32(0), v)
d:
	if h == 0 {
		l = -1
		goto j
	}
	as = g << 3
	if as != 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, _consts[112])) = u
	*(*int32)(unsafe.Add(a, _consts[113])) = h
	m.StepsLeft = b - 1
	Fn9849(m, ao)
	a = m.M
	b = m.StepsLeft
	goto ae
ai:
	u = g << 1
	goto aj
al:
	ar = -1
	goto am
an:
	base.MemoryCopy(m, h, ao, as)
	goto ao
af:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if at == 0 {
		c = c + 1
		goto c
	}
	if at != 47 {
		goto ah
	}
	c = c + 2
	goto c
ag:
	c = c + 1
	goto c
G:
	E = Q
	ac = R
	f = f + 1
	goto s
H:
	m.StepsLeft = b - 1
	Fn9688(m, 71)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		z = x
		A = y
		B = 2
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn9688(m, 70)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		z = S
		A = T
		B = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.G0 = e + 16
	goto O
}
