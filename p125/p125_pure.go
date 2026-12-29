package p125

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p115"
	"math"
	"unsafe"
)

func Fn54(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aX, aY, aZ, a0, a1, i, a2, a3, a4, a5, a6, a7, ak, al, I int32
	var am, t, d, a8, a9, ba, bb, bc, bd, be, e, bf, bg, w, an, c int32
	var x, J, bh, ao, bi, bj, y, bk, bl, K, bm, bn, ap, L, aq, bo int32
	var bp, f, z, bq, br, ar, bs, j, bt, as, N, bu, bv, bw, bx, by int32
	var O, bz, bA, bB, g, at, au, bC, bD, bE, bF, bG, bH, bI, P, bJ int32
	var bK, av, Q, A, bL, bM, B, bN, aw, bO, bP, R, bQ, bR, C, bS int32
	var ax, bT, bU, S, bV, ay, az, aA, aB, bW, bX, bY, bZ, b0, b1, T int32
	var b2, b3, b4, b5, b6, u, b7, b8, b9, k, ca, cb, aC, U, cc, cd int32
	var ce, cf, cg, V, ch, ci, cj, h, aD, aE, ck, cl, cm, cn, co, cp int32
	var cq, W, cr, cs, aF, X, D, ct, cu, E, cv, aG, cw, cx, Y, cy int32
	var cz, F, cA, aH, cB, cC, Z, cD, aI, aJ, aK, aL, cE, cF, cG, cH int32
	var cI, cJ, aa, cK, cL, cM, cN, cO, ab, cP, ac, cQ, aM, cR, cS, cT int32
	var cU, cV, ad, cW, cX, cY, G, ae, aN, cZ, c0, c1, c2, c3, c4, c5 int32
	var aO, c6, c7, af, c8, aP, aQ, c9, da, aR, db, dc, dd, de, df, dg int32
	var dh, ag, di, dj, dk, aS, dl, ah, dm, v, ai, dn, aj, aT, H, aU int32
	var do, dp, aV, aW, l, n, o, p, q, dq, dr, ds, dt, du, dv, r int32
	var dw, dx, dy int32
	s = 0
	aX = m.G1
	if aX == 2 {
		goto j
	}
	ak = l0
	al = l1
	I = s
	am = s
	t = s
	d = s
k:
	a8 = m.G1
	if a8 == 2 {
		goto l
	}
	e = s
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	c = ak
	x = al
	J = am
o:
	bh = m.G1
	ao = 0
	if base.B2i32(bh == ao)|base.B2i32(e == ao) != 0 {
		goto p
	}
	y = x
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	K = I
s:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	f = y
	z = K
u:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	j = z
w:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	b6 = m.G1
	if b6 != 0 {
		goto z
	}
	u = c + 12
A:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	k = f
C:
	ca = m.G1
	if ca == 0 {
		goto D
	}
E:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	cO = m.G1
	if cO == 0 {
		goto H
	}
	ac = d
I:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
	ah = k
K:
	dm = m.G1
	if dm == 0 {
		goto L
	}
M:
	v = ah
	ai = ac
b:
	dn = m.G1
	if dn == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 24
	a1 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ak = a2
	al = a7
	I = a3
	am = a4
	t = a5
	d = a6
	goto k
a:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = q
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(r))) = c
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = p
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 24
	m.StepsLeft = b
	return 0
l:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	e = be
	goto m
n:
	bg = m.G0
	w = bg - 16
	m.G0 = w
	an = 0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = an
	c = w
	x = w + 12
	J = an
	goto o
p:
	m.StepsLeft = b - 1
	bi = Fn4147(m, 7, 2, x)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		l = x
		n = I
		o = t
		p = d
		q = 0
		goto a
	}
	y = bi
	goto q
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = bl
	goto s
t:
	if K != 0 {
		bn = m.G0
		ap = 16
		L = bn - ap
		m.G0 = L
		aq = *(*int32)(unsafe.Add(a, _consts[2]))
		*(*int32)(unsafe.Add(a, uint32(L)+12)) = aq
		bo = *(*int32)(unsafe.Add(a, uint32(aq+76)))
		m.G0 = L + ap
		bp = *(*int32)(unsafe.Add(a, _consts[3]))
		f = bo
		z = bp
		goto u
	}
	v = y
	ai = 118
	goto b
v:
	m.StepsLeft = b - 1
	br = Fn6074(m, f, z)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bs = m.G1
	if bs == ar {
		l = f
		n = z
		o = t
		p = d
		q = ar
		goto a
	}
	j = br
	goto w
x:
	as = 2
	N = 0
	bu = m.G1
	if bu == as {
		goto O
	}
	g = as
	at = N
	au = N
P:
	bC = m.G1
	if bC == 2 {
		goto Q
	}
	P = N
R:
	bJ = m.G1
	if bJ == 0 {
		goto S
	}
	Q = at
	A = au
T:
	bL = m.G1
	if bL == 0 {
		goto U
	}
	B = Q
V:
	bN = m.G1
	aw = 0
	if base.B2i32(bN == aw)|base.B2i32(P == aw) != 0 {
		goto W
	}
	R = B
X:
	bQ = m.G1
	if bQ == 0 {
		goto Y
	}
	C = g
Z:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(P == 1) != 0 {
		goto aa
	}
ab:
	bU = m.G1
	if bU == 0 {
		goto ac
	}
	S = C
c:
	bV = m.G1
	if bV == 0 {
		goto ad
	}
d:
	b5 = m.G1
	if b5 == 1 {
		l = f
		n = j
		o = t
		p = d
		q = 2
		goto a
	}
	goto y
O:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 12
	by = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	bA = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(O)+4))
	g = bz
	at = bB
	au = bA
	goto P
e:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aB
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(T))) = az
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = A
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	goto d
Q:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	P = bI
	goto R
S:
	bK = m.G0
	av = bK - 16
	m.G0 = av
	Q = base.B2i32(g == 2)
	A = av
	goto T
U:
	if Q != 0 {
		S = g
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, _consts[4]))
	B = bM
	goto V
W:
	m.StepsLeft = b - 1
	bO = Fn6074(m, g, B)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		az = g
		aA = B
		aB = 0
		goto e
	}
	R = bO
	goto X
Y:
	if R != 0 {
		S = g
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, _consts[5]))
	C = bR
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3992(m, C, 16985932, 0)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bT = m.G1
	if bT == ax {
		az = C
		aA = R
		aB = ax
		goto e
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(ay+76))) = S
	m.G0 = A + 16
	goto d
z:
	u = t
	goto A
B:
	m.StepsLeft = b - 1
	b8 = Fn4147(m, 8, f, u)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		l = f
		n = j
		o = u
		p = d
		q = 3
		goto a
	}
	k = b8
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto E
F:
	aC = 2
	U = 0
	cc = m.G1
	if cc == aC {
		goto ae
	}
	h = aC
	aD = U
	aE = U
af:
	ck = m.G1
	if ck == 2 {
		goto ag
	}
	W = U
ah:
	cr = m.G1
	if cr == 0 {
		goto ai
	}
	X = aD
	D = aE
aj:
	ct = m.G1
	if ct == 0 {
		goto ak
	}
	E = X
al:
	cv = m.G1
	aG = 0
	if base.B2i32(cv == aG)|base.B2i32(W == aG) != 0 {
		goto am
	}
	Y = E
an:
	cy = m.G1
	if cy == 0 {
		goto ao
	}
	F = h
ap:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(W == 1) != 0 {
		goto aq
	}
ar:
	cC = m.G1
	if cC == 0 {
		goto as
	}
	Z = F
f:
	cD = m.G1
	if cD == 0 {
		goto at
	}
g:
	cN = m.G1
	if cN == 1 {
		l = k
		n = j
		o = u
		p = d
		q = 4
		goto a
	}
	goto G
ae:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 12
	cg = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(V)))
	ci = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(V)+4))
	h = ch
	aD = cj
	aE = ci
	goto af
h:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aL
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = D
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
	goto g
ag:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	W = cq
	goto ah
ai:
	cs = m.G0
	aF = cs - 16
	m.G0 = aF
	X = base.B2i32(h == 2)
	D = aF
	goto aj
ak:
	if X != 0 {
		Z = h
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, _consts[4]))
	E = cu
	goto al
am:
	m.StepsLeft = b - 1
	cw = Fn6074(m, h, E)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		aJ = h
		aK = E
		aL = 0
		goto h
	}
	Y = cw
	goto an
ao:
	if Y != 0 {
		Z = h
		goto f
	}
	cz = *(*int32)(unsafe.Add(a, _consts[5]))
	F = cz
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3992(m, F, 16985932, 0)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cB = m.G1
	if cB == aH {
		aJ = F
		aK = Y
		aL = aH
		goto h
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(aI+76))) = Z
	m.G0 = D + 16
	goto g
H:
	if j != 0 {
		goto au
	}
	ab = 101
av:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cP == 0 {
		v = k
		ai = ab
		goto b
	}
	ac = ab
	goto I
au:
	ab = 120
	goto av
J:
	aM = 0
	cR = m.G1
	if cR == 2 {
		goto aw
	}
	G = 16838386
	ae = 14
	aN = aM
ax:
	cZ = m.G1
	if cZ == 2 {
		goto ay
	}
	aO = aM
az:
	c6 = m.G1
	if c6 == 0 {
		goto aA
	}
	af = aN
aB:
	c8 = m.G1
	aP = 0
	if base.B2i32(c8 == aP)|base.B2i32(aO == aP) != 0 {
		goto aC
	}
	aR = G
aD:
	db = m.G1
	if db == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dl = m.G1
	if dl == 1 {
		l = k
		n = j
		o = u
		p = ac
		q = 5
		goto a
	}
	ah = aS
	goto K
aw:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(ad)))
	cX = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	G = cW
	ae = cX
	aN = cY
	goto ax
aF:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aQ
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = G
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = af
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	aS = 0
	goto i
ay:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aO = c5
	goto az
aA:
	c7 = *(*int32)(unsafe.Add(a, _consts[6]))
	af = c7
	goto aB
aC:
	aQ = 0
	m.StepsLeft = b - 1
	c9 = Fn7551(m, af, G, ae, aQ)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aF
	}
	aR = c9
	goto aD
aE:
	aS = aR
	goto i
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	goto M
N:
	aj = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aT = aj + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = aT
	m.StepsLeft = b - 1
	H = Fn9847(m, aT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = H
	if H != 0 {
		goto aG
	}
	aW = J
aH:
	m.G0 = c + 16
	m.StepsLeft = b
	return aW
aG:
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ai)
	aU = v + 16
	do = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if do&32 != 0 {
		goto aI
	}
	aV = aU
aJ:
	if aj != 0 {
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	aW = 1
	goto aH
aI:
	dp = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = dp
	goto aJ
aK:
	base.MemoryCopy(m, H+1, aV, aj)
	goto aL
}
func Fn92(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, L, af, ag, ah, ai, aj, t, ak, al, am, an, k, c, d, N int32
	var ao, ap, aq, ar, as, at, au, h, av, aw, f, H, g, e, ax, ay int32
	var O, az, P, u, aA, Q, aB, aC, r, aD, R, i, v, j, aE, S int32
	var T, aF, U, V, W, aG, aH, w, I, aI, X, aJ, aK, l, x, aL int32
	var Y, aM, aN, aO, aP, aQ, aR, aS, J, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, Z, a1, a2, aa, a3, a4, a5, a6, a7, a8, ab, a9, ba, bb, bc int32
	var bd, ac, be, y, bf, bg, bh, K, bi, bj, z, A, bk, bl, bm, B int32
	var C, D, bn, E, s, F, bo, bp, bq, n, o, p, q, br, bs, bt int32
	var bu, bv, bw, G, bx, by, bz int32
	var ad int64
	ae = l3
	L = 0
	af = m.G1
	if af == 2 {
		goto f
	}
	k = l0
	c = l1
	d = l2
	N = L
g:
	ao = m.G1
	if ao == 2 {
		goto h
	}
	h = L
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	g = k
	e = N
k:
	ax = m.G1
	if ax == 0 {
		goto l
	}
	u = g
m:
	aA = m.G1
	Q = 0
	if base.B2i32(aA == Q)|base.B2i32(h == Q) != 0 {
		goto n
	}
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
	i = u
	v = c
	j = d
q:
	aE = m.G1
	if aE == 0 {
		goto r
	}
	w = i
	I = v
s:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
u:
	aK = m.G1
	if aK == 0 {
		goto v
	}
	l = w
	x = I
d:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(h == 2) != 0 {
		goto w
	}
	y = x
x:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 3) != 0 {
		goto y
	}
	K = l
z:
	bi = m.G1
	if bi == 0 {
		goto A
	}
	z = K
	A = y
B:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(h == 4) != 0 {
		goto C
	}
D:
	bm = m.G1
	if bm == 0 {
		goto E
	}
	B = z
	C = A
	D = j
b:
	bn = m.G1
	if bn == 0 {
		goto F
	}
	E = B
	s = C
	F = D
c:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 5) != 0 {
		goto G
	}
H:
	bq = m.G1
	if bq == 0 {
		goto I
	}
	m.StepsLeft = b
	return
f:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 16
	aj = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	al = *(*int32)(unsafe.Add(a, uint32(t)+4))
	am = *(*int32)(unsafe.Add(a, uint32(t)+8))
	an = *(*int32)(unsafe.Add(a, uint32(t)+12))
	k = ak
	c = al
	d = am
	N = an
	goto g
a:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = q
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(G))) = n
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = e
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	m.StepsLeft = b
	return
h:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	h = au
	goto i
j:
	aw = m.G0
	f = aw - 48
	m.G0 = f
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ad
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 429496729600
	*(*int64)(unsafe.Add(a, uint32(k))) = ad
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(f)+45)) = uint16(H)
	*(*uint8)(unsafe.Add(a, uint32(f)+44)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = k
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(H)
	g = base.B2i32(c == 2)
	e = f
	goto k
l:
	if g != 0 {
		B = g
		C = c
		D = d
		goto b
	}
	if c == 0 {
		E = g
		s = c
		F = d
		goto c
	}
	if c&3 != 0 {
		E = g
		s = c
		F = d
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 != 8 {
		E = g
		s = c
		F = d
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if O&32768 == 0 {
		goto J
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+28)))
	P = az
K:
	if P == 0 {
		B = g
		C = c
		D = d
		goto b
	}
	u = e + 32
	goto m
J:
	P = int32(uint32(O)>>16) & 15
	goto K
n:
	m.StepsLeft = b - 1
	Fn4733(m, c, 79, u)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		n = u
		o = c
		p = d
		q = 0
		goto a
	}
	goto o
p:
	r = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aD = base.B2i32(r == 0)
	if r == 0 {
		B = r
		C = aD
		D = d
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	i = r
	v = R
	j = R & 8192
	goto q
r:
	if j == 0 {
		goto L
	}
	U = base.B2i32(v&4161536 != 32768)
	if v&4161536 != 32768 {
		l = i
		x = U
		goto d
	}
	V = U
	W = i + 12
M:
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	w = aH
	I = V
	goto s
L:
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	T = base.B2i32(S != 1)
	if S != 1 {
		l = i
		x = T
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(i)+20))
	V = T
	W = aF
	goto M
t:
	m.StepsLeft = b - 1
	Fn3992(m, w, 16996264, e)
	a = m.M
	b = m.StepsLeft
	X = 1
	aJ = m.G1
	if aJ == X {
		n = w
		o = I
		p = j
		q = X
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Y = 0
	aM = m.G1
	if aM == 2 {
		goto N
	}
	J = Y
O:
	aT = m.G1
	aU = m.G1
	if aU == 2 {
		goto P
	}
	Z = Y
Q:
	if base.B2i32(aT == 0)|base.B2i32(Z == 0) != 0 {
		goto R
	}
	aa = J
S:
	a3 = m.G1
	if a3 == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	be = m.G1
	if be == 1 {
		n = l
		o = x
		p = j
		q = 2
		goto a
	}
	y = ac
	goto x
N:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	J = aS
	goto O
U:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = 0
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + ab
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = J
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + ab
	ac = 0
	goto e
P:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Z = a0
	goto Q
R:
	m.StepsLeft = b - 1
	a1 = Fn7553(m, 16993136, 2)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto U
	}
	aa = a1
	goto S
T:
	ac = aa
	goto e
y:
	m.StepsLeft = b - 1
	bg = Fn3106(m, l, y)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		n = l
		o = y
		p = j
		q = 3
		goto a
	}
	K = bg
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = K
	bj = *(*int32)(unsafe.Add(a, _consts[7]))
	z = bj
	A = e + 16
	goto B
C:
	m.StepsLeft = b - 1
	Fn3992(m, z, 16995564, A)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		n = z
		o = A
		p = j
		q = 4
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	m.G0 = e + 48
	m.StepsLeft = b
	return
G:
	m.StepsLeft = b - 1
	Fn3995(m, s, 8)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		n = E
		o = s
		p = F
		q = 5
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn542(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, an, ao, ap, aq, ar, d, as, at, au, av, aw, c, h, G, H int32
	var I, ax, ay, az, aA, aB, aC, aD, r, aE, aF, s, t, u, i, aG int32
	var e, J, j, aH, K, v, L, N, O, k, P, w, x, y, aI, Q int32
	var R, aJ, aK, z, aL, S, l, T, U, aM, aN, V, n, W, X, aO int32
	var Y, aP, A, Z, B, aQ, o, C, aR, aa, ab, p, D, aS, ac, E int32
	var F, q, aT, aU, ad, aV, ae, aW, aX, af, ag, aY, ah, ai, aZ, aj int32
	var ak, al, am, a0, a1, a2, a3, a4, a5, f, a6, a7, a8 int32
	g = 0
	an = m.G1
	if an == 2 {
		goto d
	}
	c = l0
	h = l1
	G = g
	H = g
	I = g
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	r = g
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	t = h
	u = G
	i = I
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	w = t
	x = u
	y = H
k:
	aI = m.G1
	Q = 0
	if base.B2i32(aI == Q)|base.B2i32(r == Q) != 0 {
		goto l
	}
	z = w
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	l = z
	T = x
	U = y
o:
	aM = m.G1
	if aM == 0 {
		goto p
	}
	V = T
q:
	n = l
	W = V
	X = U
r:
	aO = m.G1
	if aO == 0 {
		goto s
	}
	A = n
	Z = W
	B = X
t:
	aQ = m.G1
	if aQ == 0 {
		goto u
	}
	E = A
	F = Z
	q = B
v:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(r == 1) != 0 {
		goto w
	}
	ae = E
x:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	ag = q
z:
	aY = m.G1
	if aY == 0 {
		goto A
	}
b:
	aZ = m.G1
	if aZ == 0 {
		goto B
	}
a:
	m.StepsLeft = b
	return
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 20
	ar = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = as
	h = aw
	G = at
	H = au
	I = av
	goto e
c:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = am
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 20
	m.StepsLeft = b
	return
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	r = aD
	goto g
h:
	if h == 0 {
		goto C
	}
	s = h
D:
	t = s<<2 + c + 12
	u = s + 1
	i = c + 16
	goto i
C:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = aF
	goto D
j:
	e = t
	J = u
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = J - 1
	aH = base.B2i32(j == 0)
	if j == 0 {
		goto F
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	v = K + 1
	L = base.B2i32(uint32(v) < 1000000000)
	if uint32(v) < 1000000000 {
		goto G
	}
	N = K - 999999999
H:
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	O = base.B2i32(L == 0)
	if L == 0 {
		e = e - 4
		J = j
		goto E
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	P = base.B2i32(uint32(k) <= 3)
	if uint32(k) <= 3 {
		l = k
		T = P
		U = O
		goto o
	}
	n = k
	W = P
	X = O
	goto r
F:
	w = e
	x = j
	y = aH
	goto k
G:
	N = v
	goto H
l:
	R = 1
	m.StepsLeft = b - 1
	aJ = Fn531(m, c, R)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == R {
		aj = w
		ak = x
		al = y
		am = 0
		goto c
	}
	z = aJ
	goto m
n:
	if z == 0 {
		goto a
	}
	S = 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	m.StepsLeft = b
	return
p:
	aN = base.B2i32(l != 2)
	if l != 2 {
		goto b
	}
	V = aN
	goto q
s:
	Y = n - 65533
	switch Y {
	case 0, 2:
		goto b
	default:
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = aP
	Z = Y
	B = base.I32_extend16_s(n)
	goto t
u:
	o = A
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if o == 0 {
		ag = B
		goto z
	}
	C = o - 1
	aR = *(*int32)(unsafe.Add(a, uint32(i+C<<2)))
	if aR == 0 {
		o = C
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	aa = 1
	ab = c + 12
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = aa - 1
	D = ab + 4
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if aS == 0 {
		aa = p
		ab = D
		goto J
	}
	if p == 0 {
		goto a
	}
	ac = C + p + 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	E = ac
	F = p
	q = D
	goto v
w:
	m.StepsLeft = b - 1
	aU = Fn531(m, c, F)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aV = m.G1
	if aV == ad {
		aj = E
		ak = F
		al = q
		am = ad
		goto c
	}
	ae = aU
	goto x
y:
	if ae == 0 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = aX << 2
	if af == 0 {
		goto a
	}
	base.MemoryCopy(m, i, q, af)
	m.StepsLeft = b
	return
A:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	if ag <= ah {
		goto K
	}
	ai = 1
L:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(ai)
	m.StepsLeft = b
	return
K:
	ai = -1
	goto L
B:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	goto a
}
func Fn561(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aE, aF, aG, aH, aI, f, aJ, aK, aL, aM, aN, T, x, y, z int32
	var g, aO, aP, aQ, aR, aS, aT, aU, l, aV, aW, n, c, o, aX, U int32
	var A, aY, aZ, a0, a1, a2, V, a3, a4, p, W, a5, a6, a7, a8, a9 int32
	var ba, bb, X, bc, Y, e, Z, bd, be, bf, aa, bg, bh, B, bi, ab int32
	var bj, bk, bl, bm, bn, bo, bp, ac, bq, br, bs, ad, bt, ae, bu, C int32
	var af, bv, bw, ag, ah, d, q, h, bx, r, by, s, bz, bA, bB, bC int32
	var bD, t, bE, bF, bG, bH, u, D, ai, aj, bI, bJ, bK, bL, bM, bN int32
	var bO, ak, bP, bQ, bR, E, F, bS, al, bT, bU, am, bV, bW, bX, bY int32
	var bZ, b0, b1, v, b2, b3, b4, an, ao, b5, i, b6, ap, b7, b8, G int32
	var aq, ar, H, I, w, as, at, au, av, b9, J, ca, aw, cb, ax, cc int32
	var ay, az, K, aA, aB, cd, ce, aC, aD, cf, cg, L, ch, ci, cj, N int32
	var O, P, Q, R, S, ck, cl, cm, cn, co, cp, j, cq, cr, cs int32
	k = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	T = l0
	x = l1
	y = k
	z = k
	g = k
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	l = k
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	c = T
	o = x
k:
	aX = m.G1
	U = 0
	if base.B2i32(aX == U)|base.B2i32(l == U) != 0 {
		goto l
	}
	ae = o
m:
	bu = m.G1
	if bu == 0 {
		goto n
	}
	d = ae
	q = y
	h = z
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	r = q
q:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(l == 1) != 0 {
		goto r
	}
	i = g
s:
	b6 = m.G1
	if b6 == 0 {
		goto t
	}
	aC = r
	aD = i
u:
	cf = m.G1
	if cf == 0 {
		goto v
	}
	L = c
w:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
y:
	cj = m.G1
	if cj == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = aJ
	x = aN
	y = aK
	z = aL
	g = aM
	goto g
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = S
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(j))) = N
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = R
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
	m.StepsLeft = b
	return 0
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	l = aU
	goto i
j:
	aW = m.G0
	n = aW - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = x
	c = n
	o = n + 12
	goto k
l:
	A = 0
	aY = m.G1
	if aY == 2 {
		goto A
	}
	p = o
	W = A
B:
	a5 = m.G1
	if a5 == 2 {
		goto C
	}
	X = A
D:
	bc = m.G1
	if bc == 0 {
		goto E
	}
	e = W
	Z = A
F:
	bd = m.G1
	if bd == 0 {
		goto G
	}
H:
	bf = m.G1
	aa = 0
	if base.B2i32(bf == aa)|base.B2i32(X == aa) != 0 {
		goto I
	}
	B = e
J:
	bi = m.G1
	if bi == 0 {
		goto K
	}
L:
	ab = B
M:
	bj = m.G1
	if bj == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bt = m.G1
	if bt == 1 {
		N = c
		O = o
		P = y
		Q = z
		R = g
		S = 0
		goto a
	}
	ae = ad
	goto m
A:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(V)))
	a4 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	p = a3
	W = a4
	goto B
O:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = p
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = e
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 8
	ad = 0
	goto b
C:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	X = bb
	goto D
E:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	e = Y
	Z = base.B2i32(Y == 0)
	goto F
G:
	if Z != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if be&31 == 5 {
		ab = e
		goto M
	}
c:
	goto H
I:
	m.StepsLeft = b - 1
	bg = Fn6093(m, e, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto O
	}
	B = bg
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	goto L
N:
	ad = ab
	goto b
n:
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = C + 16
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if bv&32 != 0 {
		goto P
	}
	ag = af
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d = ah
	q = base.B2i32(1073741824 <= uint32(ah))
	h = ag
	goto o
P:
	bw = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = bw
	goto Q
p:
	if q != 0 {
		aC = q
		aD = g
		goto u
	}
	r = d << 1
	goto q
r:
	s = 0
	bz = m.G1
	if bz == 2 {
		goto R
	}
	u = s
	D = r
	ai = s
	aj = s
S:
	bI = m.G1
	if bI == 2 {
		goto T
	}
	ak = s
U:
	bP = m.G1
	if bP == 0 {
		goto V
	}
	E = ai
	F = aj
W:
	bS = m.G1
	al = 0
	if base.B2i32(bS == al)|base.B2i32(ak == al) != 0 {
		goto X
	}
	am = u
Y:
	bV = m.G1
	if bV == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = 1
	b5 = m.G1
	if b5 == ao {
		N = c
		O = d
		P = r
		Q = h
		R = g
		S = ao
		goto a
	}
	i = an
	goto s
R:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bE
	D = bF
	ai = bH
	aj = bG
	goto S
aa:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = E
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 16
	an = 0
	goto d
T:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	ak = bO
	goto U
V:
	bQ = *(*int32)(unsafe.Add(a, _consts[9]))
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	E = bR
	F = bQ
	goto W
X:
	m.StepsLeft = b - 1
	bT = Fn7526(m, E, u, D, F)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto aa
	}
	am = bT
	goto Y
Z:
	an = am
	goto d
t:
	ap = i + 16
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if b7&32 != 0 {
		goto ab
	}
	G = ap
ac:
	if d == 0 {
		goto e
	}
	aq = 0
	if d != 1 {
		goto ad
	}
	K = aq
ae:
	aA = G + K<<1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(K+h))))
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aB&15)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(aA)+1)) = uint8(cd)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aB)>>4))+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(ce)
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	m.G0 = c + 16
	m.StepsLeft = b
	return i
ab:
	b8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	G = b8
	goto ac
ad:
	ar = 1
	H = aq
	I = 0
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = G + I
	as = 1
	at = H + h
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	av = 15
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(au&av)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(w+as))) = uint8(b9)
	J = 4
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(J)%32)))+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ca)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(at+as))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aw&av)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(w+3))) = uint8(cb)
	ax = 2
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(J)%32)))+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(w+ax))) = uint8(cc)
	ay = H + ax
	az = I + J
	if d<<(uint(ar)%32)&2147483644 != az {
		H = ay
		I = az
		goto af
	}
	if d&ar == 0 {
		goto e
	}
	K = ay
	goto ae
v:
	cg = *(*int32)(unsafe.Add(a, _consts[8]))
	L = cg
	goto w
x:
	m.StepsLeft = b - 1
	Fn3992(m, L, 16858695, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		N = L
		O = d
		P = aC
		Q = h
		R = aD
		S = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn582(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aw, ax, ay, az, aA, u, aB, aC, aD, aE, aF, c, Y, o, p int32
	var O, aG, aH, aI, aJ, aK, aL, aM, e, aN, Z, v, C, aO, aa, P int32
	var aP, ab, ac, D, aQ, ad, aR, aS, d, aT, q, aU, aV, ae, af, E int32
	var Q, w, aW, F, R, S, aX, ag, aY, aZ, T, a0, ah, a1, a2, ai int32
	var g, G, a3, H, a4, a5, a6, a7, a8, I, a9, ba, bb, bc, J, U int32
	var aj, ak, bd, be, bf, bg, bh, bi, bj, al, bk, bl, bm, V, W, bn int32
	var am, bo, bp, an, bq, br, bs, bt, bu, bv, bw, K, bx, by, bz, ao int32
	var bA, f, bB, ap, bC, bD, bE, aq, L, r, bF, bG, bH, ar, bI, bJ int32
	var x, bK, bL, bM, N, bN, bO, s, y, z, A, bP, bQ, bR, as, at int32
	var au, av, bS, bT, X, bU, bV, bW, h, i, j, k, l, n, bX, bY int32
	var bZ, b0, b1, b2, B, b3, b4, b5 int32
	t = 0
	aw = m.G1
	if aw == 2 {
		goto f
	}
	c = l0
	Y = t
	o = t
	p = t
	O = t
g:
	aG = m.G1
	if aG == 2 {
		goto h
	}
	e = t
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	D = Y
k:
	aQ = m.G1
	ad = 0
	if base.B2i32(aQ == ad)|base.B2i32(e == ad) != 0 {
		goto l
	}
	d = O
m:
	aT = m.G1
	if aT != 0 {
		goto n
	}
	q = base.B2i32(c == 0)
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	E = q
	Q = o
	w = p
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
	S = Q
s:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	T = S
w:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
	g = c
	G = E
y:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	f = w
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
	L = G
	r = T
C:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	ar = L
E:
	bI = m.G1
	if bI == 0 {
		goto F
	}
	x = ar
G:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
	N = g
I:
	bN = m.G1
	if bN == 0 {
		goto J
	}
	s = N
	y = x
	z = r
	A = f
c:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 5) != 0 {
		goto K
	}
L:
	bR = m.G1
	if bR == 0 {
		goto M
	}
	as = s
	at = y
	au = z
	av = A
N:
	bS = m.G1
	if bS == 0 {
		goto O
	}
	X = as
P:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	bW = m.G1
	if bW == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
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
	c = aB
	Y = aF
	o = aC
	p = aD
	O = aE
	goto g
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = n
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = l
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 20
	m.StepsLeft = b
	return 0
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	e = aM
	goto i
j:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	v = c + 4
b:
	C = *(*int32)(unsafe.Add(a, uint32(v)))
	if C == 0 {
		goto T
	}
	aO = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if aO&8220 != 0 {
		goto U
	}
	ab = C
V:
	ac = ab
W:
	D = ac
	goto k
d:
	switch c {
	case 0:
		v = 18723972
		goto b
	default:
	case 2:
		goto X
	case 6:
		goto Y
	}
	if c&1 != 0 {
		goto Z
	}
	Z = 18725468
aa:
	v = Z
	goto b
Y:
	v = 18723968
	goto b
X:
	v = 18723964
	goto b
Z:
	Z = 18723900
	goto aa
T:
	ac = 0
	goto W
U:
	aa = C
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(aa+20)))
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if aP&8220 != 0 {
		aa = P
		goto ab
	}
	ab = P
	goto V
l:
	m.StepsLeft = b - 1
	aR = Fn586(m, D)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		h = c
		i = D
		j = o
		k = p
		l = O
		n = 0
		goto a
	}
	d = aR
	goto m
n:
	q = D
	goto o
p:
	if q != 0 {
		s = c
		y = q
		z = o
		A = p
		goto c
	}
	if c&3 != 0 {
		s = c
		y = q
		z = o
		A = p
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 12 {
		s = c
		y = q
		z = o
		A = p
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	af = ae & -2
	E = af
	Q = af
	w = ae
	goto q
r:
	F = Q
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 17212224 {
		T = F
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if R != 0 {
		F = R
		goto ac
	}
	S = R
	goto s
t:
	m.StepsLeft = b - 1
	Fn4018(m, E, 17212224)
	a = m.M
	b = m.StepsLeft
	ag = 1
	aY = m.G1
	if aY == ag {
		h = c
		i = E
		j = S
		k = w
		l = d
		n = ag
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ah = c + 20
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w&1 != 0 {
		goto ad
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = a2
ae:
	g = ai
	G = a1
	goto y
ad:
	ai = ah
	goto ae
z:
	H = 0
	a4 = m.G1
	if a4 == 2 {
		goto af
	}
	J = H
	U = G
	aj = H
	ak = H
ag:
	bd = m.G1
	if bd == 2 {
		goto ah
	}
	al = H
ai:
	bk = m.G1
	if bk == 0 {
		goto aj
	}
	V = aj
	W = ak
ak:
	bn = m.G1
	am = 0
	if base.B2i32(bn == am)|base.B2i32(al == am) != 0 {
		goto al
	}
	an = J
am:
	bq = m.G1
	if bq == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bA = m.G1
	if bA == 1 {
		h = g
		i = G
		j = T
		k = w
		l = d
		n = 2
		goto a
	}
	f = ao
	goto A
af:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 16
	a8 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)))
	ba = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = a9
	U = ba
	aj = bc
	ak = bb
	goto ag
ao:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = V
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	ao = 0
	goto e
ah:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	al = bj
	goto ai
aj:
	bl = *(*int32)(unsafe.Add(a, _consts[11]))
	bm = *(*int32)(unsafe.Add(a, _consts[6]))
	V = bm
	W = bl
	goto ak
al:
	m.StepsLeft = b - 1
	bo = Fn7526(m, V, J, U, W)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		goto ao
	}
	an = bo
	goto am
an:
	ao = an
	goto e
B:
	ap = f + 16
	bC = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bD&32 != 0 {
		goto ap
	}
	aq = ap
aq:
	L = bC
	r = aq
	goto C
ap:
	bE = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = bE
	goto aq
D:
	m.StepsLeft = b - 1
	bG = m.T0[L].(func(*base.Module, int32, int32) int32)(m, g, r)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		h = g
		i = L
		j = r
		k = f
		l = d
		n = 3
		goto a
	}
	ar = bG
	goto E
F:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	x = bJ
	goto G
H:
	m.StepsLeft = b - 1
	bL = m.T0[x].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		h = g
		i = x
		j = r
		k = f
		l = d
		n = 4
		goto a
	}
	N = bL
	goto I
J:
	bO = base.B2i32(N != 1)
	if N != 1 {
		as = bO
		at = x
		au = r
		av = f
		goto N
	}
	m.StepsLeft = b
	return f
K:
	m.StepsLeft = b - 1
	Fn4019(m, s, 16787299)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		h = s
		i = y
		j = z
		k = A
		l = d
		n = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bT = *(*int32)(unsafe.Add(a, _consts[8]))
	X = bT
	goto P
Q:
	m.StepsLeft = b - 1
	Fn3992(m, X, 16955815, 0)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		h = X
		i = at
		j = au
		k = av
		l = d
		n = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var U, ar, as, at, au, av, g, aw, ax, ay, az, b, h, r, s, aA int32
	var aB, aC, aD, aE, aF, aG, i, aH, t, aI, aJ, aK, V, W, aL, j int32
	var u, v, X, aM, w, Y, x, Z, y, aN, aO, d, aP, aQ, aa, aR int32
	var aS, z, aT, A, e, ab, aU, ac, B, aV, ad, aW, ae, af, aX, aY int32
	var ag, aZ, C, k, a0, ah, a1, a2, l, a3, a4, n, a5, a6, D, a7 int32
	var E, a8, ai, a9, F, G, ba, o, H, I, aj, bb, J, ak, K, al int32
	var L, bc, bd, f, be, bf, am, bg, bh, N, bi, p, an, bj, O, ao int32
	var bk, bl, P, bm, Q, bn, ap, bo, aq, bp, R, S, T, bq, br, bs int32
	var bt, bu, bv, q, bw, bx, by int32
	U = 0
	ar = m.G1
	if ar == 2 {
		goto e
	}
	b = l0
	h = l1
	r = l2
	s = U
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	i = U
h:
	aH = m.G1
	if aH != 0 {
		goto i
	}
	t = base.B2i32(r == 0)
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	C = t
	k = s
l:
	a0 = m.G1
	ah = 0
	if base.B2i32(a0 == ah)|base.B2i32(i == ah) != 0 {
		goto m
	}
	l = C
n:
	a3 = m.G1
	if a3|l == 0 {
		goto o
	}
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(i == 1) != 0 {
		goto p
	}
	D = l
q:
	a7 = m.G1
	if a7 != 0 {
		goto r
	}
	E = base.B2i32(D == 0)
s:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
	F = E
	G = k
u:
	ba = m.G1
	if ba == 0 {
		goto v
	}
	an = F
w:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	P = b
y:
	bm = m.G1
	if bm == 0 {
		goto z
	}
	Q = P
A:
	bn = m.G1
	if bn == 0 {
		goto B
	}
C:
	ap = Q
D:
	bo = m.G1
	if bo == 0 {
		goto E
	}
	aq = ap
F:
	bp = m.G1
	if bp == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 16
	av = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = aw
	h = az
	r = ax
	s = ay
	goto f
a:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = T
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(q))) = b
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = S
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 16
	m.StepsLeft = c
	return 0
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	i = aG
	goto h
i:
	t = r
	goto j
k:
	if t != 0 {
		B = s
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aJ != 0 {
		goto H
	}
	V = 1
I:
	W = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == aL {
		goto J
	}
	A = W
K:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = A + 4
	e = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(A))) = e
	ab = 0
	if ab <= e {
		goto L
	}
	ac = ab
M:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ac
	B = e
b:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	ad = base.B2i32(aV != 8)
	if ad == 0 {
		goto N
	}
	C = ad
	k = B
	goto l
H:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+176))
	V = base.B2i32(aK != 0)
	goto I
J:
	j = b + 116
	u = b + 124
	v = b + 120
	X = 0
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	Y = aM - w
	if 1073741822 < Y {
		z = X
		goto c
	}
	x = 1
	Z = Y << (uint(x) % 32)
	if uint32(Z) <= uint32(x) {
		goto O
	}
	y = Z
P:
	if w != 0 {
		goto Q
	}
	m.StepsLeft = c - 1
	aO = Fn9847(m, y)
	a = m.M
	c = m.StepsLeft
	d = aO
R:
	if d == 0 {
		z = X
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d + (aP - aQ)
	aa = 1
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d + (aR-aS)<<(uint(aa)%32)
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	z = aa
c:
	if z == 0 {
		aq = b
		goto F
	}
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	A = aT
	goto K
O:
	y = x
	goto P
Q:
	m.StepsLeft = c - 1
	aN = Fn9850(m, w, y)
	a = m.M
	c = m.StepsLeft
	d = aN
	goto R
L:
	if V == 0 {
		B = e
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ac = e + aU
	goto M
N:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ae = 4
	af = aW - ae
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	aY = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ag = aY - ae
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	m.StepsLeft = c
	return 1
m:
	m.StepsLeft = c - 1
	a1 = Fn591(m, b)
	a = m.M
	c = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		R = C
		S = k
		T = 0
		goto a
	}
	l = a1
	goto n
o:
	m.StepsLeft = c
	return 0
p:
	n = 1
	m.StepsLeft = c - 1
	a5 = Fn592(m, b, 16957631, n, 0, n)
	a = m.M
	c = m.StepsLeft
	a6 = m.G1
	if a6 == n {
		R = l
		S = k
		T = n
		goto a
	}
	D = a5
	goto q
r:
	E = D
	goto s
t:
	if E != 0 {
		ap = b
		goto D
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	F = ai
	G = base.B2i32(ai != a9)
	goto u
v:
	if G == 0 {
		goto S
	}
	p = F
T:
	*(*int32)(unsafe.Add(a, uint32(p))) = 12
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p + 4
	an = p
	goto w
S:
	o = b + 84
	H = b + 92
	I = b + 88
	aj = 0
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = bb - J
	if 1073741822 < ak {
		N = aj
		goto d
	}
	K = 1
	al = ak << (uint(K) % 32)
	if uint32(al) <= uint32(K) {
		goto U
	}
	L = al
V:
	if J != 0 {
		goto W
	}
	m.StepsLeft = c - 1
	bd = Fn9847(m, L)
	a = m.M
	c = m.StepsLeft
	f = bd
X:
	if f == 0 {
		N = aj
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(H))) = f + (be - bf)
	am = 1
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f + (bg-bh)<<(uint(am)%32)
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	N = am
d:
	if N == 0 {
		Q = b
		goto A
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	p = bi
	goto T
U:
	L = K
	goto V
W:
	m.StepsLeft = c - 1
	bc = Fn9850(m, J, L)
	a = m.M
	c = m.StepsLeft
	f = bc
	goto X
x:
	O = 0
	ao = 1
	m.StepsLeft = c - 1
	bk = Fn590(m, b, h, O, ao, O, O)
	a = m.M
	c = m.StepsLeft
	bl = m.G1
	if bl == ao {
		R = an
		S = G
		T = 2
		goto a
	}
	P = bk
	goto y
z:
	m.StepsLeft = c
	return P
B:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 1
	goto C
E:
	m.StepsLeft = c
	return 0
G:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 1
	m.StepsLeft = c
	return 0
}
func Fn685(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, bL, bM, bN, bO, bP, s, bQ, bR, bS, bT, bU, n, c, d, aM int32
	var t, bV, bW, bX, bY, bZ, b0, b1, e, b2, b3, u, b4, b5, b6, aN int32
	var G, b7, b8, b9, ca, cb, H, cc, cd, ce, cf, I, ah, ai, aj, cg int32
	var ch, ci, cj, ck, cl, cm, ak, cn, co, J, cp, aO, aP, cq, cr, v int32
	var cs, ct, cu, cv, al, am, an, cw, cx, aQ, cy, aR, cz, aS, aT, aU int32
	var aV, aW, cA, cB, cC, cD, cE, cF, K, cG, cH, cI, aX, cJ, f, cK int32
	var cL, ao, cM, cN, cO, cP, cQ, aY, cR, cS, aZ, ap, cT, cU, cV, cW int32
	var cX, cY, cZ, aq, c0, c1, L, c2, a0, c3, c4, g, c5, c6, ar, c7 int32
	var c8, a1, c9, da, db, a2, a3, a4, dc, dd, de, df, dg, dh, a5, di int32
	var dj, dk, a6, a7, dl, o, dm, dn, N, do, as, dp, dq, dr, ds, dt int32
	var O, du, dv, dw, dx, at, P, a8, a9, dy, dz, dA, dB, dC, dD, dE int32
	var ba, dF, dG, au, av, Q, dH, bb, dI, dJ, bc, dK, dL, bd, dM, dN int32
	var dO, dP, dQ, dR, R, dS, dT, dU, be, dV, S, dW, dX, T, dY, dZ int32
	var d0, bf, bg, p, w, d1, x, d2, aw, bh, ax, bi, d3, U, d4, ay int32
	var d5, d6, bj, bk, d7, d8, d9, V, q, ea, eb, y, ec, az, bl, aA int32
	var bm, ed, W, ee, aB, ef, eg, X, Y, eh, ei, ej, ek, el, Z, em int32
	var en, bn, eo, r, ep, bo, bp, aC, eq, er, es, et, eu, ev, ew, ex int32
	var aa, ey, ez, eA, eB, eC, eD, eE, eF, bq, eG, eH, br, eI, eJ, eK int32
	var eL, eM, eN, bs, eO, eP, eQ, eR, eS, bt, eT, aD, eU, ab, eV, eW int32
	var ac, eX, ad, eY, eZ, e0, e1, e2, z, e3, e4, e5, e6, e7, aE, aF int32
	var A, bu, bv, e8, e9, fa, fb, fc, fd, fe, aG, ff, fg, aH, bw, fh int32
	var aI, bx, ae, fi, fj, af, fk, by, bz, fl, fm, aJ, fn, fo, fp, fq int32
	var aK, fr, fs, bA, ft, bB, fu, bC, bD, bE, fv, fw, fx, fy, fz, fA int32
	var B, fB, fC, fD, bF, fE, bG, aL, C, fF, fG, fH, D, E, fI, bH int32
	var bI, bJ, bK, fJ, fK, fL, h, i, j, k, l, fM, fN, fO, fP, fQ int32
	var fR, F, fS, fT, fU int32
	var fV int64
	_, _ = c8, fG
	ag = 0
	bL = m.G1
	if bL == 2 {
		goto p
	}
	n = l0
	c = l1
	d = l2
	aM = ag
	t = ag
q:
	bV = m.G1
	if bV == 2 {
		goto r
	}
	e = ag
s:
	b2 = m.G1
	if b2 == 0 {
		goto t
	}
	u = aM
u:
	b4 = m.G1
	if b4 == 0 {
		goto v
	}
w:
	b6 = m.G1
	aN = 0
	if base.B2i32(b6 == aN)|base.B2i32(e == aN) != 0 {
		goto x
	}
	f = n
y:
	cK = m.G1
	if cK == 0 {
		goto z
	}
A:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
	o = u
C:
	dm = m.G1
	if dm == 0 {
		goto D
	}
	N = t
E:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	S = N
G:
	dW = m.G1
	if dW == 0 {
		goto H
	}
	T = S
I:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	bf = f
K:
	bg = bf
	p = o
	w = T
L:
	d1 = m.G1
	if d1 == 0 {
		goto M
	}
	q = bg
N:
	ea = m.G1
	if ea == 0 {
		goto O
	}
	aC = q
P:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(e == 4) != 0 {
		goto Q
	}
	aD = aC
R:
	eU = m.G1
	if eU != 0 {
		goto S
	}
	ab = base.B2i32(aD == 0)
T:
	eV = m.G1
	if eV == 0 {
		goto U
	}
	ac = ab
V:
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(e == 5) != 0 {
		goto W
	}
	bG = c
X:
	aL = ac
	C = bG
Y:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
aa:
	D = aL
	E = C
c:
	fI = m.G1
	if fI == 0 {
		goto ab
	}
	bH = D
	bI = E
	bJ = p
	bK = w
ac:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(e == 7) != 0 {
		goto ad
	}
ae:
	fL = m.G1
	if fL == 0 {
		goto af
	}
	m.StepsLeft = b
	return
p:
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
	n = bQ
	c = bU
	d = bR
	aM = bS
	t = bT
	goto q
a:
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = l
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 4
	fR = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(F))) = h
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = k
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 20
	m.StepsLeft = b
	return
r:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	e = b1
	goto s
t:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = base.B2i32(b3 != n)
	goto u
v:
	if u != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
		goto w
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = n
	p = b5
	w = t
	goto L
x:
	G = 0
	b7 = m.G1
	if b7 == 2 {
		goto ag
	}
	I = n
	ah = G
	ai = G
	aj = G
ah:
	cg = m.G1
	if cg == 2 {
		goto ai
	}
	ak = G
aj:
	cn = m.G1
	if cn == 0 {
		goto ak
	}
	J = I
al:
	cp = m.G1
	aO = 0
	if base.B2i32(cp == aO)|base.B2i32(ak == aO) != 0 {
		goto am
	}
an:
	cr = m.G1
	if cr == 0 {
		goto ao
	}
	v = J
ap:
	cs = m.G1
	if cs == 0 {
		goto aq
	}
	al = ah
	am = ai
	an = aj
ar:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(ak == 1) != 0 {
		goto as
	}
	aR = v
at:
	cz = m.G1
	if cz == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cJ = m.G1
	if cJ == 1 {
		h = n
		i = c
		j = u
		k = t
		l = 0
		goto a
	}
	f = aX
	goto y
ag:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 16
	cb = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(H)))
	cd = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = cc
	ah = cf
	ai = cd
	aj = ce
	goto ah
f:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aW
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aS
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = aT
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	aX = 0
	goto e
ai:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	ak = cm
	goto aj
ak:
	if I != 0 {
		v = I
		goto ap
	}
	co = *(*int32)(unsafe.Add(a, _consts[7]))
	J = co
	goto al
am:
	aP = 0
	m.StepsLeft = b - 1
	Fn3992(m, J, 16845264, aP)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		aS = J
		aT = ah
		aU = ai
		aV = aj
		aW = aP
		goto f
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	ct = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	cu = Fn9839(m, v)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, _consts[11]))
	al = cu
	am = cv
	an = ct
	goto ar
as:
	m.StepsLeft = b - 1
	cx = Fn7526(m, an, v, al, am)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cy = m.G1
	if cy == aQ {
		aS = v
		aT = al
		aU = am
		aV = an
		aW = aQ
		goto f
	}
	aR = cx
	goto at
au:
	aX = aR
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	goto A
B:
	ao = 0
	cM = m.G1
	if cM == 2 {
		goto av
	}
	aZ = ao
	ap = ao
aw:
	cT = m.G1
	if cT == 2 {
		goto ax
	}
	aq = ao
ay:
	c0 = m.G1
	if c0 == 0 {
		goto az
	}
	L = aZ
aA:
	c2 = m.G1
	a0 = 0
	if base.B2i32(c2 == a0)|base.B2i32(aq == a0) != 0 {
		goto aB
	}
	g = L
aC:
	c5 = m.G1
	if c5 == 0 {
		goto aD
	}
	ar = ap
aE:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(aq == 1) != 0 {
		goto aF
	}
aG:
	da = m.G1
	if da == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a7 = 1
	dl = m.G1
	if dl == a7 {
		h = f
		i = c
		j = u
		k = t
		l = a7
		goto a
	}
	o = a6
	goto C
av:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 8
	cQ = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(aY)))
	cS = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	aZ = cR
	ap = cS
	goto aw
h:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = a4
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a2
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = a3
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	a6 = 0
	goto g
ax:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	aq = cZ
	goto ay
az:
	c1 = *(*int32)(unsafe.Add(a, _consts[13]))
	L = c1
	goto aA
aB:
	m.StepsLeft = b - 1
	c3 = Fn4462(m, L, 8, 40)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		a2 = L
		a3 = ap
		a4 = 0
		goto h
	}
	g = c3
	goto aC
aD:
	*(*int64)(unsafe.Add(a, uint32(g+12))) = 2
	c6 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c6 | 16777216
	ar = g + 16
	goto aE
aF:
	m.StepsLeft = b - 1
	c8 = Fn7449(m, ar, 17967536, 0)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	c9 = m.G1
	if c9 == a1 {
		a2 = g
		a3 = ar
		a4 = a1
		goto h
	}
	goto aG
aH:
	db = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = db | 32768
	m.StepsLeft = b - 1
	Fn4468(m)
	a = m.M
	b = m.StepsLeft
	a6 = g
	goto g
D:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	dn = *(*int32)(unsafe.Add(a, uint32(d)))
	N = dn
	goto E
F:
	as = 0
	dp = m.G1
	if dp == 2 {
		goto aI
	}
	at = N
	P = f
	a8 = as
	a9 = as
aJ:
	dy = m.G1
	if dy == 2 {
		goto aK
	}
	ba = as
aL:
	dF = m.G1
	if dF == 0 {
		goto aM
	}
	av = a8
	Q = a9
aN:
	dH = m.G1
	bb = 0
	if base.B2i32(dH == bb)|base.B2i32(ba == bb) != 0 {
		goto aO
	}
	bc = P
aP:
	dK = m.G1
	if dK == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dV = m.G1
	if dV == 1 {
		h = f
		i = c
		j = o
		k = N
		l = 2
		goto a
	}
	S = be
	goto G
aI:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(O)))
	dv = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	at = du
	P = dv
	a8 = dx
	a9 = dw
	goto aJ
aR:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(R))) = at
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = av
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 16
	be = 0
	goto i
aK:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	ba = dE
	goto aL
aM:
	dG = m.G0
	au = dG - 16
	m.G0 = au
	av = au + 12
	Q = au
	goto aN
aO:
	m.StepsLeft = b - 1
	dI = Fn4758(m, at, P, av)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto aR
	}
	bc = dI
	goto aP
aQ:
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	m.G0 = Q + 16
	if bc != 0 {
		goto aS
	}
	bd = 2
aT:
	be = bd
	goto i
aS:
	bd = dL
	goto aT
H:
	if S != 2 {
		bH = f
		bI = c
		bJ = o
		bK = S
		goto ac
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d)))
	T = dX
	goto I
J:
	m.StepsLeft = b - 1
	dZ = Fn4774(m, T, f, o)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		h = f
		i = c
		j = o
		k = T
		l = 3
		goto a
	}
	bf = dZ
	goto K
M:
	x = 0
	d2 = m.G0
	aw = d2 - 16
	m.G0 = aw
	if c == x {
		V = x
		goto d
	}
	if c&3 != 0 {
		V = x
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, _consts[12]))
	if bh == 0 {
		goto aU
	}
	U = bh
aV:
	if U != 0 {
		goto aW
	}
aX:
	ay = U
j:
	m.StepsLeft = b - 1
	d5 = Fn4447(m, ay)
	a = m.M
	b = m.StepsLeft
	bj = d5
aY:
	bk = 0
	d7 = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if d7 == bk {
		V = bk
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8+36)))
	V = base.B2i32(bj != d9)
d:
	m.G0 = aw + 16
	q = base.B2i32(V == 0)
	goto N
aZ:
	d6 = *(*int32)(unsafe.Add(a, uint32(U+328)))
	bj = d6
	goto aY
aU:
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = ax
	if ax == 0 {
		ay = x
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(ax+28)))
	if bi == 0 {
		ay = x
		goto j
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bi+12)))
	U = d3
	goto aV
aW:
	d4 = *(*int32)(unsafe.Add(a, _consts[15]))
	if d4 == 0 {
		goto aZ
	}
	goto aX
O:
	if q == 0 {
		goto a0
	}
a1:
	y = 0
	ec = m.G0
	az = ec - 16
	m.G0 = az
	if c == y {
		r = y
		goto b
	}
	if c&3 != 0 {
		r = y
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, _consts[12]))
	if bl == 0 {
		goto a2
	}
	W = bl
a3:
	if W != 0 {
		goto a4
	}
a5:
	aB = W
k:
	m.StepsLeft = b - 1
	ef = Fn4447(m, aB)
	a = m.M
	b = m.StepsLeft
	X = ef
a6:
	Y = 0
	eh = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if eh == Y {
		goto l
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei+36)))
	if ej == X {
		goto l
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(X+16))))
	if ek&128 == 0 {
		r = Y
		goto b
	}
l:
	el = *(*int32)(unsafe.Add(a, uint32(X+1340)))
	if el == 0 {
		r = Y
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(Z+28))))
	if em&1 == 0 {
		r = Y
		goto b
	}
	fV = *(*int64)(unsafe.Add(a, uint32(Z+8)))
	en = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	bn = base.I32_wrap_i64(int64(uint64(fV*base.I64_extend_i32_u(c-en)) >> 48))
	eo = *(*int32)(unsafe.Add(a, uint32(Z+int32(uint32(bn)>>3)&8188+316)))
	r = int32(uint32(eo^-1)>>(uint(bn)%32)) & 1
b:
	m.G0 = az + 16
	if r != 0 {
		D = q
		E = c
		goto c
	}
	ep = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == ep {
		D = q
		E = c
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = base.B2i32(c == bo)
	if c == bo {
		D = bp
		E = c
		goto c
	}
	aC = bp
	goto P
a0:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if eb&1 == 0 {
		D = q
		E = c
		goto c
	}
	goto a1
a7:
	eg = *(*int32)(unsafe.Add(a, uint32(W+328)))
	X = eg
	goto a6
a2:
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	if aA == 0 {
		aB = y
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(aA+28)))
	if bm == 0 {
		aB = y
		goto k
	}
	ed = *(*int32)(unsafe.Add(a, uint32(bm+12)))
	W = ed
	goto a3
a4:
	ee = *(*int32)(unsafe.Add(a, _consts[15]))
	if ee == 0 {
		goto a7
	}
	goto a5
Q:
	er = m.G1
	if er == 2 {
		goto a8
	}
	aa = c
a9:
	ey = m.G1
	ez = m.G1
	if ez == 2 {
		goto ba
	}
	bq = 0
bb:
	if base.B2i32(ey == 0)|base.B2i32(bq == 0) != 0 {
		goto bc
	}
	br = aa
bd:
	eI = m.G1
	if eI == 0 {
		goto be
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eT = m.G1
	if eT == 1 {
		h = aC
		i = c
		j = p
		k = w
		l = 4
		goto a
	}
	aD = bt
	goto R
a8:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 4
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	aa = ex
	goto a9
bf:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = 0
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bs = 4
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + bs
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = aa
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + bs
	bt = 0
	goto m
ba:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	bq = eF
	goto bb
bc:
	m.StepsLeft = b - 1
	eG = Fn4479(m, aa)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto bf
	}
	br = eG
	goto bd
be:
	bt = br
	goto m
S:
	ab = aD
	goto T
U:
	if ab != 0 {
		aL = ab
		C = c
		goto Y
	}
	eW = *(*int32)(unsafe.Add(a, _consts[16]))
	ac = eW
	goto V
W:
	ad = 0
	eY = m.G1
	if eY == 2 {
		goto bg
	}
	aE = ac
	aF = c
	A = 17217020
	bu = ad
	bv = ad
bh:
	e8 = m.G1
	if e8 == 2 {
		goto bi
	}
	aG = ad
bj:
	ff = m.G1
	if ff == 0 {
		goto bk
	}
	aI = bu
	bx = ad
	ae = bv
bl:
	fi = m.G1
	if fi == 0 {
		goto bm
	}
	af = aE
bn:
	fk = m.G1
	by = 0
	if base.B2i32(fk == by)|base.B2i32(aG == by) != 0 {
		goto bo
	}
bp:
	fm = m.G1
	if fm == 0 {
		goto bq
	}
	aJ = af
br:
	fn = m.G1
	if fn == 0 {
		goto bs
	}
	aK = ae
bt:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(aG == 1) != 0 {
		goto bu
	}
	bB = A
bv:
	fu = m.G1
	if fu == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fE = m.G1
	if fE == 1 {
		h = ac
		i = c
		j = p
		k = w
		l = 5
		goto a
	}
	bG = bF
	goto X
bg:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 20
	e2 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(e2)))
	e3 = *(*int32)(unsafe.Add(a, uint32(z)))
	e4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	e6 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	e7 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	aE = e3
	aF = e4
	A = e5
	bu = e7
	bv = e6
	goto bh
o:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = bE
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bC
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = aI
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 20
	bF = 0
	goto n
bi:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	aG = fe
	goto bj
bk:
	fg = m.G0
	aH = fg - 16
	m.G0 = aH
	bw = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = bw
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(A+60))))
	aI = aH
	bx = base.B2i32(fh&2 == 0)
	ae = bw
	goto bl
bm:
	if bx != 0 {
		aJ = aE
		goto br
	}
	fj = *(*int32)(unsafe.Add(a, _consts[5]))
	af = fj
	goto bn
bo:
	bz = 0
	m.StepsLeft = b - 1
	Fn3992(m, af, 16909914, bz)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		bC = af
		bD = ae
		bE = bz
		goto o
	}
	goto bp
bq:
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	fo = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo+12)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp+328)))
	aK = fq
	goto bt
bu:
	m.StepsLeft = b - 1
	fs = Fn4470(m, aK, aJ, 0, aF, A, 24)
	a = m.M
	b = m.StepsLeft
	bA = 1
	ft = m.G1
	if ft == bA {
		bC = aJ
		bD = aK
		bE = bA
		goto o
	}
	bB = fs
	goto bv
bw:
	m.G0 = aI + 16
	bF = bB
	goto n
Z:
	m.StepsLeft = b - 1
	fG = Fn4774(m, p, C, C)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		h = aL
		i = C
		j = p
		k = w
		l = 6
		goto a
	}
	goto aa
ab:
	m.StepsLeft = b
	return
ad:
	m.StepsLeft = b - 1
	Fn4012(m, 16888822, 0)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		h = bH
		i = bI
		j = bJ
		k = bK
		l = 7
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aN, aO, aP, aQ, aR, e, aS, aT, aU, aV, aW, aX, aY, aZ, c int32
	var h, R, S, x, al, am, y, a0, a1, a2, a3, a4, a5, a6, g, a7 int32
	var a8, an, d, i, a9, ba, ao, ap, T, j, k, bb, D, U, V, bc int32
	var aq, bd, be, ar, bf, as, bg, l, bh, E, F, bi, W, bj, bk, bl int32
	var bm, bn, n, bo, bp, bq, br, bs, bt, X, Y, Z, G, at, au, bu int32
	var bv, bw, bx, by, bz, bA, av, bB, bC, aa, aw, ab, ac, bD, ax, bE int32
	var bF, ay, bG, bH, bI, bJ, bK, bL, bM, o, bN, bO, bP, az, aA, bQ int32
	var ad, bR, p, z, A, B, bS, bT, bU, ae, H, I, J, bV, bW, C int32
	var bX, aB, bY, bZ, b0, b1, b2, af, b3, b4, b5, K, L, aC, b6, b7 int32
	var b8, b9, ca, cb, cc, aD, cd, ce, N, cf, cg, O, ch, aE, ci, cj int32
	var ag, ck, aF, cl, cm, cn, co, cp, cq, cr, ah, cs, ct, cu, aG, cv int32
	var P, cw, cx, cy, cz, cA, cB, aH, cC, cD, Q, ai, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, aI, aj, aJ, cM, cN, aK, cO, cP, cQ, cR, cS, cT int32
	var cU, aL, cV, cW, cX, aM, cY, ak, cZ, c0, c1, q, r, s, t, u int32
	var v, c2, c3, c4, c5, c6, c7, f, c8, c9, da int32
	w = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	c = l0
	h = l1
	R = l2
	S = l3
	x = w
	al = w
	am = w
	y = w
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	g = w
i:
	a7 = m.G1
	if a7 == 0 {
		goto j
	}
	d = al
	i = am
k:
	a9 = m.G1
	if a9 == 0 {
		goto l
	}
	T = x
	j = i
	k = y
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	V = T
o:
	bc = m.G1
	aq = 0
	if base.B2i32(bc == aq)|base.B2i32(g == aq) != 0 {
		goto p
	}
q:
	be = m.G1
	if be == 0 {
		goto r
	}
	ar = V
s:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	E = c
	F = ar
u:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	ad = E
w:
	bR = m.G1
	if bR == 0 {
		goto x
	}
	p = ad
	z = F
	A = j
	B = k
b:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	bU = m.G1
	if bU == 0 {
		goto A
	}
	ae = p
	H = z
	I = A
	J = B
B:
	bV = m.G1
	if bV == 0 {
		goto C
	}
	C = h
D:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	P = ae
F:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
	ak = P
H:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 5) != 0 {
		goto I
	}
J:
	c1 = m.G1
	if c1 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 32
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aS
	h = aZ
	R = aT
	S = aU
	x = aV
	al = aW
	am = aX
	y = aY
	goto g
a:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = v
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = u
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 32
	m.StepsLeft = b
	return 0
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	g = a6
	goto i
j:
	a8 = m.G0
	an = a8 - 32
	m.G0 = an
	d = an
	i = base.B2i32(c == 0)
	goto k
l:
	if i != 0 {
		p = c
		z = x
		A = i
		B = y
		goto b
	}
	if c&3 != 0 {
		p = c
		z = x
		A = i
		B = y
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba&31 != 12 {
		p = c
		z = x
		A = i
		B = y
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ap = ao & -2
	T = ap
	j = ap
	k = ao
	goto m
n:
	D = T
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 17217304 {
		ar = D
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if U != 0 {
		D = U
		goto L
	}
	V = U
	goto o
p:
	m.StepsLeft = b - 1
	Fn4018(m, j, 17217304)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		q = c
		r = h
		s = V
		t = j
		u = k
		v = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	as = c + 20
	if k&1 == 0 {
		goto M
	}
	l = as
N:
	bh = *(*int32)(unsafe.Add(a, uint32(l)+248))
	if bh != 0 {
		ae = c
		H = l
		I = j
		J = k
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l)+248)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	E = d + 12
	F = l
	goto u
M:
	bg = *(*int32)(unsafe.Add(a, uint32(as)))
	l = bg
	goto N
v:
	W = 0
	bj = m.G1
	if bj == 2 {
		goto O
	}
	X = 542
	Y = E
	Z = 543
	G = F
	at = W
	au = W
P:
	bu = m.G1
	if bu == 2 {
		goto Q
	}
	av = W
R:
	bB = m.G1
	if bB == 0 {
		goto S
	}
	ab = at
	ac = au
T:
	bD = m.G1
	ax = 0
	if base.B2i32(bD == ax)|base.B2i32(av == ax) != 0 {
		goto U
	}
	ay = G
V:
	bG = m.G1
	if bG == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aA = 1
	bQ = m.G1
	if bQ == aA {
		q = E
		r = h
		s = F
		t = j
		u = k
		v = aA
		goto a
	}
	ad = az
	goto w
O:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 24
	bn = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	br = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(n)+20))
	X = bo
	Y = bp
	Z = bq
	G = br
	at = bt
	au = bs
	goto P
X:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ab
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 24
	az = 0
	goto c
Q:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	av = bA
	goto R
S:
	bC = m.G0
	aa = bC - 16
	m.G0 = aa
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aw
	ab = aw
	ac = aa
	goto T
U:
	m.StepsLeft = b - 1
	bE = Fn4148(m, ab, X, Y, Z, G)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto X
	}
	ay = bE
	goto V
W:
	m.G0 = ac + 16
	az = ay
	goto c
x:
	m.G0 = d + 32
	m.StepsLeft = b
	return ad
y:
	m.StepsLeft = b - 1
	Fn4019(m, p, 16828081)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		q = p
		r = h
		s = z
		t = A
		u = B
		v = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bW = *(*int32)(unsafe.Add(a, _consts[17]))
	C = bW
	goto D
E:
	aB = 0
	bY = m.G1
	if bY == 2 {
		goto Y
	}
	K = 18697556
	L = 16839131
	aC = aB
Z:
	b6 = m.G1
	if b6 == 2 {
		goto aa
	}
	aD = aB
ab:
	cd = m.G1
	if cd == 0 {
		goto ac
	}
	N = aC
ad:
	cf = m.G1
	if cf == 0 {
		goto ae
	}
	O = N
af:
	ch = m.G1
	aE = 0
	if base.B2i32(ch == aE)|base.B2i32(aD == aE) != 0 {
		goto ag
	}
	ag = O
ah:
	ck = m.G1
	if ck == 0 {
		goto ai
	}
aj:
	aF = ag
ak:
	cl = m.G1
	if cl == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cv = m.G1
	if cv == 1 {
		q = ae
		r = C
		s = H
		t = I
		u = J
		v = 3
		goto a
	}
	P = aG
	goto F
Y:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 12
	b2 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(af)))
	b4 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	K = b3
	L = b4
	aC = b5
	goto Z
am:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = K
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = O
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 12
	aG = 0
	goto d
aa:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aD = cc
	goto ab
ac:
	ce = *(*int32)(unsafe.Add(a, uint32(K)))
	N = ce
	goto ad
ae:
	if N != 0 {
		aF = N
		goto ak
	}
	m.StepsLeft = b - 1
	cg = Fn9839(m, L)
	a = m.M
	b = m.StepsLeft
	O = cg
	goto af
ag:
	m.StepsLeft = b - 1
	ci = Fn7938(m, L, O)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto am
	}
	ag = ci
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(K))) = ag
	goto aj
al:
	aG = aF
	goto d
G:
	cx = m.G1
	if cx == 2 {
		goto an
	}
	Q = C
	ai = P
ao:
	cE = m.G1
	cF = m.G1
	if cF == 2 {
		goto ap
	}
	aI = 0
aq:
	if base.B2i32(cE == 0)|base.B2i32(aI == 0) != 0 {
		goto ar
	}
	aK = Q
as:
	cO = m.G1
	if cO == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cY = m.G1
	if cY == 1 {
		q = P
		r = C
		s = H
		t = I
		u = J
		v = 4
		goto a
	}
	ak = aM
	goto H
an:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 8
	cB = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(aH)))
	cD = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	Q = cC
	ai = cD
	goto ao
au:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aj
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = Q
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = ai
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 8
	aM = 0
	goto e
ap:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	aI = cL
	goto aq
ar:
	aj = 0
	aJ = 1
	m.StepsLeft = b - 1
	cM = Fn8537(m, Q, ai, aj, aJ, aj)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == aJ {
		goto au
	}
	aK = cM
	goto as
at:
	aM = aK
	goto e
I:
	m.StepsLeft = b - 1
	Fn3992(m, ak, 16855149, 0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		q = ak
		r = C
		s = H
		t = I
		u = J
		v = 5
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn916(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, by, bz, bA, bB, bC, f, bD, bE, bF, bG, bH, bI, bJ, b, j int32
	var J, ay, az, aA, aB, bK, bL, bM, bN, bO, bP, bQ, k, bR, bS, aC int32
	var bT, aD, aE, t, K, l, L, bU, bV, aF, aG, u, v, aH, aI, bW int32
	var aJ, ae, bX, bY, bZ, af, b0, N, aK, aL, aM, aN, aO, aP, O, b1 int32
	var b2, b3, aQ, b4, aR, ag, n, P, b5, ah, b6, b7, b8, b9, ca, ai int32
	var cb, cc, cd, w, aS, aT, ce, cf, cg, ch, ci, cj, ck, aU, cl, cm int32
	var cn, co, Q, aj, ak, cp, aV, cq, cr, aW, cs, ct, cu, cv, cw, cx int32
	var cy, al, cz, cA, cB, aX, aY, cC, x, cD, R, cE, am, cF, an, cG int32
	var cH, cI, cJ, cK, ao, cL, cM, cN, o, aZ, a0, cO, cP, cQ, cR, cS int32
	var cT, cU, a1, cV, cW, a2, y, ap, cX, a3, a4, cY, aq, ar, cZ, a5 int32
	var c0, c1, as, c2, c3, c4, c5, c6, c7, c8, c9, at, da, db, dc, a6 int32
	var dd, S, de, df, T, dg, a7, dh, di, au, dj, dk, a8, a9, av, ba int32
	var bb, dl, bc, bd, be, bf, dm, z, dn, do, dp, dq, dr, p, ds, dt int32
	var du, dv, dw, dx, d, g, bg, bh, bi, bj, dy, dz, dA, dB, dC, dD int32
	var dE, A, dF, dG, bk, bl, bm, e, q, U, B, dH, V, dI, dJ, C int32
	var r, dK, bn, dL, dM, D, dN, dO, bo, dP, W, dQ, dR, X, dS, bp int32
	var dT, dU, aw, dV, dW, dX, dY, bq, br, bs, bt, dZ, bu, bv, bw, bx int32
	var d0, d1, ax, d2, d3, d4, Y, Z, aa, ab, ac, ad, d5, d6, d7, d8 int32
	var d9, ea, s, eb, ec, ed, ee, ef, eg, E, F, G, H, I, eh, ei int32
	var ej, ek, el, em, h, en, eo, ep int32
	_ = dX
	i = 0
	by = m.G1
	if by == 2 {
		goto g
	}
	b = l0
	j = l1
	J = l2
	ay = i
	az = i
	aA = i
	aB = i
h:
	bK = m.G1
	if bK == 2 {
		goto i
	}
	k = i
j:
	bR = m.G1
	if bR == 0 {
		goto k
	}
	t = ay
	K = az
	l = aA
	L = aB
l:
	bU = m.G1
	bV = m.G1
	if bV != 0 {
		goto m
	}
	if L != 0 {
		bc = j
		bd = K
		be = l
		bf = L
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	aG = K - aF
	u = aG
	v = aF
	aH = base.B2i32(aG <= 0)
o:
	if aH != 0 {
		goto p
	}
	aI = 1
q:
	if aI != 0 {
		goto r
	}
	aO = j
	aP = u
	O = l
s:
	b1 = m.G1
	if b1 == 0 {
		goto t
	}
	ag = aO
	n = aP
	P = v
u:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(k == 1) != 0 {
		goto v
	}
	x = O
w:
	cD = m.G1
	if cD == 0 {
		goto x
	}
	am = ag
y:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(k == 2) != 0 {
		goto z
	}
	S = am
A:
	de = m.G1
	if de == 0 {
		goto B
	}
	T = P
C:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
	au = x
E:
	dj = m.G1
	if dj == 0 {
		goto F
	}
	a8 = n
G:
	a9 = S
	av = a8
	ba = au
	bb = T
H:
	dl = m.G1
	if dl == 0 {
		goto I
	}
J:
	bc = a9
	bd = av
	be = ba
	bf = bb
n:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(k == 4) != 0 {
		goto K
	}
L:
	ef = m.G1
	if ef == 0 {
		goto M
	}
N:
	m.StepsLeft = c
	return
g:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 28
	bC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b = bD
	j = bE
	J = bF
	ay = bJ
	az = bG
	aA = bH
	aB = bI
	goto h
a:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = I
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = t
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 28
	m.StepsLeft = c
	return
i:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	k = bQ
	goto j
k:
	bS = m.G0
	aC = bS - 16
	m.G0 = aC
	bT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aD = bT - J
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(b)+184))
	t = aC
	K = aD
	l = aE
	L = base.B2i32(aE == 0)
	goto l
m:
	u = K
	v = L
	aH = i
	goto o
p:
	aI = bU
	goto q
r:
	bW = m.G1
	aJ = 0
	if base.B2i32(bW == aJ)|base.B2i32(k == aJ) != 0 {
		goto O
	}
P:
	bY = m.G1
	if bY == 0 {
		goto Q
	}
	aL = j
	aM = u
	aN = l
R:
	aO = aL
	aP = aM
	O = aN
	goto s
O:
	ae = 0
	m.StepsLeft = c - 1
	Fn909(m, b, l, v, u, j, ae, ae)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		E = j
		F = u
		G = l
		H = v
		I = ae
		goto a
	}
	goto P
Q:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bZ
	af = *(*int32)(unsafe.Add(a, uint32(b)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = af - b0
	N = *(*int32)(unsafe.Add(a, uint32(b)+184))
	aK = base.B2i32(N == 0)
	if N == 0 {
		a9 = aK
		av = af
		ba = N
		bb = v
		goto H
	}
	aL = aK
	aM = af
	aN = N
	goto R
t:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = b3
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aR = aQ + b4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aR
	ag = aR
	n = b2
	P = aQ
	goto u
v:
	ah = 0
	b6 = m.G1
	if b6 == 2 {
		goto S
	}
	w = O
	aS = ah
	aT = ah
T:
	ce = m.G1
	if ce == 2 {
		goto U
	}
	aU = ah
V:
	cl = m.G1
	if cl == 0 {
		goto W
	}
	Q = w
	aj = aS
	ak = aT
X:
	cp = m.G1
	aV = 0
	if base.B2i32(cp == aV)|base.B2i32(aU == aV) != 0 {
		goto Y
	}
	aW = Q
Z:
	cs = m.G1
	if cs == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aY = 1
	cC = m.G1
	if cC == aY {
		E = ag
		F = n
		G = O
		H = P
		I = aY
		goto a
	}
	x = aX
	goto w
S:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 12
	ca = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(ai)))
	cc = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	w = cb
	aS = cd
	aT = cc
	goto T
ab:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(al))) = Q
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aj
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 12
	aX = 0
	goto c
U:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 4
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aU = ck
	goto V
W:
	cm = *(*int32)(unsafe.Add(a, uint32(w+12)))
	cn = *(*int32)(unsafe.Add(a, uint32(w+8)))
	co = *(*int32)(unsafe.Add(a, uint32(w+4)))
	Q = co
	aj = cn
	ak = cm
	goto X
Y:
	m.StepsLeft = c - 1
	cq = Fn7545(m, ak, aj, Q)
	a = m.M
	c = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto ab
	}
	aW = cq
	goto Z
aa:
	aX = aW
	goto c
x:
	R = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if R != 0 {
		goto ac
	}
ad:
	am = R
	goto y
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(R+12)))
	m.StepsLeft = c - 1
	Fn4540(m, cE)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4540(m, R)
	a = m.M
	c = m.StepsLeft
	goto ad
z:
	an = 0
	cG = m.G1
	if cG == 2 {
		goto ae
	}
	o = 321
	aZ = an
	a0 = an
af:
	cO = m.G1
	if cO == 2 {
		goto ag
	}
	a1 = an
ah:
	cV = m.G1
	if cV == 0 {
		goto ai
	}
	y = aZ
	ap = a0
aj:
	cX = m.G1
	if cX == 0 {
		goto ak
	}
	aq = o
	ar = ap
al:
	cZ = m.G1
	a5 = 0
	if base.B2i32(cZ == a5)|base.B2i32(a1 == a5) != 0 {
		goto am
	}
an:
	c1 = m.G1
	if c1 == 0 {
		goto ao
	}
	as = ar
d:
	c2 = m.G1
	if c2 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dd = m.G1
	if dd == 1 {
		E = am
		F = n
		G = x
		H = P
		I = 2
		goto a
	}
	S = a6
	goto A
ae:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 12
	cK = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(ao)))
	cM = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	o = cL
	aZ = cN
	a0 = cM
	goto af
aq:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(at))) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = y
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	a6 = 0
	goto e
ag:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	a1 = cU
	goto ah
ai:
	cW = m.G0
	a2 = cW - 16
	m.G0 = a2
	y = a2
	ap = base.B2i32(360 < uint32(o))
	goto aj
ak:
	if ap != 0 {
		goto ar
	}
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[18]))))
	if a3 != 0 {
		as = a3 + 18696987
		goto d
	}
ar:
	a4 = 18697188
	if o < 128 {
		as = a4
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = o
	cY = *(*int32)(unsafe.Add(a, _consts[8]))
	aq = cY
	ar = a4
	goto al
am:
	m.StepsLeft = c - 1
	Fn3992(m, aq, 16905314, y)
	a = m.M
	c = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aq
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	c3 = *(*int32)(unsafe.Add(a, uint32(as)))
	m.G0 = y + 16
	a6 = c3
	goto e
B:
	df = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(t))) = x
	T = df
	goto C
D:
	a7 = 1
	m.StepsLeft = c - 1
	dh = Fn8624(m, T, S, a7, t)
	a = m.M
	c = m.StepsLeft
	di = m.G1
	if di == a7 {
		E = S
		F = n
		G = x
		H = T
		I = 3
		goto a
	}
	au = dh
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	dk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8 = dk
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = av
	goto J
K:
	z = 0
	dn = m.G1
	if dn == 2 {
		goto as
	}
	d = b
	g = 321
	bg = z
	bh = z
	bi = z
	bj = z
at:
	dy = m.G1
	if dy == 2 {
		goto au
	}
	A = z
av:
	dF = m.G1
	if dF == 0 {
		goto aw
	}
	e = bg
	q = bh
	U = bi
	B = bj
ax:
	dH = m.G1
	if dH == 0 {
		goto ay
	}
	V = U
az:
	dI = m.G1
	if dI == 0 {
		goto aA
	}
	C = q
	r = V
aB:
	dK = m.G1
	bn = 0
	if base.B2i32(dK == bn)|base.B2i32(A == bn) != 0 {
		goto aC
	}
	D = e
aD:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(A == 1) != 0 {
		goto aE
	}
	W = C
aF:
	dQ = m.G1
	if dQ == 0 {
		goto aG
	}
	X = g
aH:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(A == 2) != 0 {
		goto aI
	}
	aw = D
aJ:
	dV = m.G1
	if dV == 0 {
		goto aK
	}
aL:
	bq = X
	br = aw
	bs = W
	bt = r
aM:
	dZ = m.G1
	if dZ == 0 {
		goto aN
	}
	bu = bq
	bv = br
	bw = bs
	bx = bt
aO:
	d0 = m.G1
	if d0 == 0 {
		goto aP
	}
	ax = d
aQ:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(A == 3) != 0 {
		goto aR
	}
aS:
	d4 = m.G1
	if d4 == 0 {
		goto aT
	}
f:
	ee = m.G1
	if ee == 1 {
		E = bc
		F = bd
		G = be
		H = bf
		I = 4
		goto a
	}
	goto L
as:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 24
	dr = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(p)))
	dt = *(*int32)(unsafe.Add(a, uint32(p)+8))
	du = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dw = *(*int32)(unsafe.Add(a, uint32(p)+20))
	dx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d = ds
	g = dx
	bg = dt
	bh = du
	bi = dv
	bj = dw
	goto at
b:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = ad
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(s))) = Y
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = B
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 24
	goto f
au:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	A = dE
	goto av
aw:
	dG = m.G0
	bk = dG - 16
	m.G0 = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+40))
	e = bl
	q = bm
	U = base.B2i32(uint32(bm) < uint32(bl))
	B = bk
	goto ax
ay:
	if U != 0 {
		bu = g
		bv = e
		bw = q
		bx = U
		goto aO
	}
	V = base.B2i32(uint32(q) <= uint32(e))
	goto az
aA:
	if V != 0 {
		bq = g
		br = e
		bs = q
		bt = V
		goto aM
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+156))
	C = q - e
	r = dJ
	goto aB
aC:
	m.StepsLeft = c - 1
	dL = Fn7545(m, e, C, r)
	a = m.M
	c = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		Y = d
		Z = g
		aa = e
		ab = C
		ac = r
		ad = 0
		goto b
	}
	D = dL
	goto aD
aE:
	m.StepsLeft = c - 1
	dO = Fn625(m, g)
	a = m.M
	c = m.StepsLeft
	bo = 1
	dP = m.G1
	if dP == bo {
		Y = d
		Z = g
		aa = D
		ab = C
		ac = r
		ad = bo
		goto b
	}
	W = dO
	goto aF
aG:
	dR = *(*int32)(unsafe.Add(a, uint32(d)+256))
	*(*int32)(unsafe.Add(a, uint32(B))) = D
	X = dR
	goto aH
aI:
	bp = 1
	m.StepsLeft = c - 1
	dT = Fn8624(m, X, W, bp, B)
	a = m.M
	c = m.StepsLeft
	dU = m.G1
	if dU == bp {
		Y = d
		Z = X
		aa = D
		ab = W
		ac = r
		ad = 2
		goto b
	}
	aw = dT
	goto aJ
aK:
	dW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	m.StepsLeft = c - 1
	dX = Fn6355(m, d, dW)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+268)) = aw
	dY = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dY
	goto aL
aN:
	m.G0 = B + 16
	goto f
aP:
	d1 = *(*int32)(unsafe.Add(a, _consts[8]))
	ax = d1
	goto aQ
aR:
	m.StepsLeft = c - 1
	Fn3992(m, ax, 16852397, 0)
	a = m.M
	c = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		Y = ax
		Z = bu
		aa = bv
		ab = bw
		ac = bx
		ad = 3
		goto b
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J + eg
	m.G0 = t + 16
	goto N
}
func Fn995(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var q, i, v, S, w, x, h, y, r, s, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, t, z, ad, A, j, B, ae, C int64
	var d, D, k, E, l, F, e, G, c, af, ag, ah, ai, aj, ak, al int64
	var am, aw, an, ao, ap, u, H, n, I, aq, J, f, K, o, L, g int64
	var N, p, O, ar, P, ax, ay, Q, R, as, az, at, au, av int64
	q = l0 + 80
	V = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	W = *(*int64)(unsafe.Add(a, uint32(l0)+32))
	X = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	Y = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+56))
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ab = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ac = *(*int64)(unsafe.Add(a, uint32(l0)))
	z = X
	A = Z
	B = ab
	C = V
	D = W
	E = Y
	F = aa
	G = ac
	v = 0
	t = z
	ad = A
	j = B
	ae = C
	d = D
	k = E
	l = F
	e = G
	i = v
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		c = *(*int64)(unsafe.Add(a, uint32(l1+i)))
		af = 56
		ag = 65280
		ah = 40
		ai = 16711680
		aj = 24
		ak = 4278190080
		al = 8
		am = c<<(uint(af)%64) | c&ag<<(uint(ah)%64) | (c&ai<<(uint(aj)%64) | c&ak<<(uint(al)%64)) | (int64(uint64(c)>>(uint(al)%64))&ak | int64(uint64(c)>>(uint(aj)%64))&ai | (int64(uint64(c)>>(uint(ah)%64))&ag | int64(uint64(c)>>(uint(af)%64))))
		*(*int64)(unsafe.Add(a, uint32(l0+i+80))) = am
		aw = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
		an = aw + (am + (ad + (base.I64_rotl(d, int64(50)) ^ base.I64_rotl(d, int64(46)) ^ base.I64_rotl(d, int64(23))) + (k ^ (k^t)&d)))
		ao = an + (base.I64_rotl(e, int64(36)) ^ base.I64_rotl(e, int64(30)) ^ base.I64_rotl(e, int64(25)) + (e&(j^l) ^ j&l))
		ap = ae + an
		S = i + 8
		if S != 128 {
			z = d
			A = k
			B = e
			C = l
			D = ap
			E = t
			F = j
			G = ao
			v = S
			t = z
			ad = A
			j = B
			ae = C
			d = D
			k = E
			l = F
			e = G
			i = v
			continue
		}
		break
		break
	}
	x = 17312560
	H = d
	I = e
	J = k
	K = ap
	L = t
	N = ao
	O = j
	P = l
	y = 30
	w = x
	u = H
	n = I
	aq = J
	f = K
	o = L
	g = N
	p = O
	ar = P
	h = y
	for {
		b--
		if b < 0 {
			b = base.StepsOut(m, b)
		}
		r = 15
		s = 3
		T = q + (h-14)&r<<(uint(s)%32)
		ax = *(*int64)(unsafe.Add(a, uint32(T)))
		ay = *(*int64)(unsafe.Add(a, uint32(q+(h-5)&r<<(uint(s)%32))))
		Q = *(*int64)(unsafe.Add(a, uint32(q+(h-13)&r<<(uint(s)%32))))
		R = *(*int64)(unsafe.Add(a, uint32(q+h&r<<(uint(s)%32))))
		as = ax + (ay + (base.I64_rotl(Q, int64(63)) ^ base.I64_rotl(Q, int64(56)) ^ int64(uint64(Q)>>7)) + (base.I64_rotl(R, int64(45)) ^ base.I64_rotl(R, int64(3)) ^ int64(uint64(R)>>6)))
		*(*int64)(unsafe.Add(a, uint32(T))) = as
		az = *(*int64)(unsafe.Add(a, uint32(w)))
		at = as + (az + (aq + (base.I64_rotl(f, int64(50)) ^ base.I64_rotl(f, int64(46)) ^ base.I64_rotl(f, int64(23))) + (o ^ (o^u)&f)))
		au = base.I64_rotl(g, int64(36)) ^ base.I64_rotl(g, int64(30)) ^ base.I64_rotl(g, int64(25)) + (g&(n^p) ^ n&p) + at
		av = at + ar
		U = h + 1
		if U != 94 {
			x = w + 8
			H = f
			I = g
			J = o
			K = av
			L = u
			N = au
			O = n
			P = p
			y = U
			w = x
			u = H
			n = I
			aq = J
			f = K
			o = L
			g = N
			p = O
			ar = P
			h = y
			continue
		}
		break
		break
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = o + Z
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = u + Y
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = f + X
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = av + W
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p + V
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n + aa
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g + ab
	*(*int64)(unsafe.Add(a, uint32(l0))) = au + ac
	m.StepsLeft = b
	return
}
func Fn1544(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aC, aD, aE, aF, aG, t, aH, aI, aJ, aK, aL, c, aa, u, v int32
	var ab, aM, aN, aO, aP, aQ, aR, aS, d, aT, aU, ac, f, g, aV, aW int32
	var ad, ae, w, e, I, aX, D, J, K, aY, af, aZ, a0, ag, a1, ah int32
	var L, ai, a2, aj, N, ak, a3, a4, E, h, a5, a6, O, al, a7, am int32
	var a8, a9, an, ba, x, bb, y, bc, bd, be, bf, bg, i, bh, bi, bj int32
	var bk, bl, bm, F, P, Q, R, S, ao, bn, bo, bp, bq, br, bs, bt int32
	var ap, bu, bv, T, bw, aq, bx, by, ar, bz, bA, bB, bC, bD, bE, bF int32
	var j, bG, bH, bI, as, at, bJ, U, bK, au, av, bL, bM, aw, k, G int32
	var bN, bO, bP, bQ, bR, V, bS, W, bT, bU, bV, ax, X, Y, H, bW int32
	var l, z, A, B, bX, bY, bZ, ay, az, aA, aB, b0, b1, Z, b2, b3 int32
	var b4, n, o, p, q, r, b5, b6, b7, b8, b9, ca, C, cb, cc, cd int32
	s = 0
	aC = m.G1
	if aC == 2 {
		goto e
	}
	c = l0
	aa = s
	u = s
	v = s
	ab = s
f:
	aM = m.G1
	if aM == 2 {
		goto g
	}
	d = s
h:
	aT = m.G1
	if aT == 0 {
		goto i
	}
	f = aa
	g = ab
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	w = f
	e = u
	I = v
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	K = I
n:
	aY = m.G1
	af = 0
	if base.B2i32(aY == af)|base.B2i32(d == af) != 0 {
		goto o
	}
p:
	a0 = m.G1
	if a0 == 0 {
		goto q
	}
	ag = K
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	E = w
	h = ag
t:
	a5 = m.G1
	if a5 == 0 {
		goto u
	}
	x = E
v:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	U = e
x:
	bK = m.G1
	if bK == 0 {
		X = c
		Y = x
		H = U
		goto c
	}
	au = x
	av = U
y:
	bL = m.G1
	if bL == 0 {
		goto z
	}
	k = au
	G = av
A:
	bN = m.G1
	if bN == 0 {
		goto B
	}
C:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(d == 2) != 0 {
		goto D
	}
	V = G
E:
	bS = m.G1
	if bS == 0 {
		X = c
		Y = k
		H = V
		goto c
	}
	W = V
F:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
	ax = c
H:
	X = ax
	Y = k
	H = W
c:
	bW = m.G1
	if bW == 0 {
		goto I
	}
	l = X
	z = Y
	A = H
	B = h
b:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
K:
	bZ = m.G1
	if bZ == 0 {
		goto L
	}
	ay = l
	az = z
	aA = A
	aB = B
M:
	b0 = m.G1
	if b0 == 0 {
		goto N
	}
	Z = ay
O:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(d == 5) != 0 {
		goto P
	}
Q:
	b4 = m.G1
	if b4 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	aI = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c = aH
	aa = aI
	u = aL
	v = aJ
	ab = aK
	goto f
a:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = r
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(C))) = n
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = g
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	m.StepsLeft = b
	return 0
g:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	d = aS
	goto h
i:
	aU = m.G0
	ac = aU - 16
	m.G0 = ac
	f = base.B2i32(c == 0)
	g = ac
	goto j
k:
	if f != 0 {
		l = c
		z = f
		A = u
		B = v
		goto b
	}
	if c&3 != 0 {
		l = c
		z = f
		A = u
		B = v
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW&31 != 12 {
		l = c
		z = f
		A = u
		B = v
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = ad & -2
	w = ae
	e = ad
	I = ae
	goto l
m:
	D = I
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 17923924 {
		ag = D
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if J != 0 {
		D = J
		goto S
	}
	K = J
	goto n
o:
	m.StepsLeft = b - 1
	Fn4018(m, w, 17923924)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		n = c
		o = w
		p = e
		q = K
		r = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ah = c + 20
	if e&1 == 0 {
		goto T
	}
	ai = ah
U:
	a2 = m.G0
	aj = 16
	N = a2 - aj
	m.G0 = N
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ak
	a3 = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	m.StepsLeft = b - 1
	a4 = Fn8587(m, a3)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + aj
	E = base.B2i32(a4 != 0)
	h = ai
	goto t
T:
	L = *(*int32)(unsafe.Add(a, uint32(ah)))
	if L == 0 {
		ay = c
		az = w
		aA = e
		aB = L
		goto M
	}
	ai = L
	goto U
u:
	if E != 0 {
		au = E
		av = e
		goto y
	}
	a6 = m.G0
	O = a6 - 16
	m.G0 = O
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = al
	a7 = *(*int32)(unsafe.Add(a, uint32(al+8)))
	m.StepsLeft = b - 1
	am = Fn8604(m, a7)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto V
	}
	an = 0
W:
	m.G0 = O + 16
	m.StepsLeft = b - 1
	ba = Fn7944(m, an)
	a = m.M
	b = m.StepsLeft
	x = ba
	goto v
V:
	a8 = *(*int32)(unsafe.Add(a, uint32(am+8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+32)))
	an = a9
	goto W
w:
	y = 0
	bc = m.G1
	if bc == 2 {
		goto X
	}
	F = c
	P = x
	Q = y
	R = y
	S = y
	ao = y
Y:
	bn = m.G1
	if bn == 2 {
		goto Z
	}
	ap = y
aa:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
	T = ao
ac:
	bw = m.G1
	aq = 0
	if base.B2i32(bw == aq)|base.B2i32(ap == aq) != 0 {
		goto ad
	}
	ar = F
ae:
	bz = m.G1
	if bz == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = 1
	bJ = m.G1
	if bJ == at {
		n = c
		o = x
		p = e
		q = h
		r = at
		goto a
	}
	U = as
	goto x
X:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 24
	bg = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(i)+20))
	F = bh
	P = bi
	Q = bj
	R = bk
	S = bl
	ao = bm
	goto Y
ag:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = T
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 24
	as = 0
	goto d
Z:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ap = bt
	goto aa
ab:
	m.StepsLeft = b - 1
	bv = Fn4143(m)
	a = m.M
	b = m.StepsLeft
	T = bv
	goto ac
ad:
	m.StepsLeft = b - 1
	bx = Fn3842(m, F, P, Q, R, S, T)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto ag
	}
	ar = bx
	goto ae
af:
	as = ar
	goto d
z:
	bM = *(*int32)(unsafe.Add(a, uint32(h)+52))
	aw = 2
	k = base.B2i32(bM == aw)
	G = aw
	goto A
B:
	if k != 0 {
		W = G
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	bO = *(*int32)(unsafe.Add(a, _consts[20]))
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	goto C
D:
	m.StepsLeft = b - 1
	bQ = Fn4145(m, 1050, c, 1051, c, g)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		n = c
		o = k
		p = G
		q = h
		r = 2
		goto a
	}
	V = bQ
	goto E
G:
	m.StepsLeft = b - 1
	bU = Fn1551(m, c)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		n = c
		o = k
		p = W
		q = h
		r = 3
		goto a
	}
	ax = bU
	goto H
I:
	m.G0 = g + 16
	m.StepsLeft = b
	return H
J:
	m.StepsLeft = b - 1
	Fn4019(m, l, 16828638)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		n = l
		o = z
		p = A
		q = B
		r = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	b1 = *(*int32)(unsafe.Add(a, _consts[7]))
	Z = b1
	goto O
P:
	m.StepsLeft = b - 1
	Fn3992(m, Z, 16797801, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		n = Z
		o = az
		p = aA
		q = aB
		r = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1571(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aD, aE, aF, aG, aH, x, aI, aJ, aK, aL, c, o, ae, p, aM int32
	var aN, aO, aP, aQ, aR, aS, e, aT, k, aU, aV, af, ag, O, y, l int32
	var aW, z, P, Q, aX, ah, aY, aZ, ai, a0, aj, a1, d, q, a2, ak int32
	var A, B, r, C, al, R, a3, S, T, U, s, D, V, a4, a5, am int32
	var a6, an, a7, ao, n, t, u, v, a8, a9, ba, W, E, F, G, bb int32
	var bc, bd, be, bf, bg, bh, bi, H, bj, bk, bl, bm, bn, bo, bp, X int32
	var bq, ap, br, bs, I, bt, bu, aq, bv, ar, bw, as, at, bx, by, bz int32
	var bA, bB, au, bC, bD, bE, bF, bG, av, bH, J, bI, bJ, bK, Y, Z int32
	var aa, ab, bL, bM, bN, bO, bP, bQ, bR, bS, K, bT, bU, bV, bW, bX int32
	var bY, bZ, ac, b0, aw, b1, b2, L, b3, b4, ax, b5, ay, b6, az, aA int32
	var b7, b8, b9, ca, cb, aB, cc, cd, ce, cf, cg, aC, ch, ad, ci, cj int32
	var ck, f, g, h, i, j, cl, cm, cn, co, cp, cq, N, cr, cs, ct int32
	w = 0
	aD = m.G1
	if aD == 2 {
		goto h
	}
	c = l0
	o = w
	ae = w
	p = w
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	e = w
k:
	aT = m.G1
	if aT != 0 {
		goto l
	}
	k = base.B2i32(c == 0)
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	O = o
	y = k
	l = p
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	Q = O
q:
	aX = m.G1
	ah = 0
	if base.B2i32(aX == ah)|base.B2i32(e == ah) != 0 {
		goto r
	}
s:
	aZ = m.G1
	if aZ == 0 {
		goto t
	}
	ai = Q
u:
	a0 = m.G1
	if a0 == 0 {
		goto v
	}
	U = c
	s = ai
	D = y
	V = l
w:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	an = U
y:
	a7 = m.G1
	if a7 == 0 {
		goto z
	}
	n = an
	t = s
	u = D
	v = V
b:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	ba = m.G1
	if ba == 0 {
		goto C
	}
	W = n
	E = t
	F = u
	G = v
D:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	J = W
F:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
H:
	bK = m.G1
	if bK == 0 {
		goto I
	}
	Y = J
	Z = E
	aa = F
	ab = G
J:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(e == 5) != 0 {
		goto K
	}
	ad = Y
L:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(e == 6) != 0 {
		goto M
	}
N:
	ck = m.G1
	if ck == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c = aI
	o = aJ
	ae = aK
	p = aL
	goto i
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = j
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(N))) = f
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = i
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	m.StepsLeft = b
	return 0
j:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	e = aS
	goto k
l:
	k = ae
	goto m
n:
	if k != 0 {
		n = c
		t = o
		u = k
		v = p
		goto b
	}
	if c&3 != 0 {
		n = c
		t = o
		u = k
		v = p
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 12 {
		n = c
		t = o
		u = k
		v = p
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = af & -2
	O = ag
	y = ag
	l = af
	goto o
p:
	z = O
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 17924052 {
		ai = z
		goto u
	}
	P = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if P != 0 {
		z = P
		goto P
	}
	Q = P
	goto q
r:
	m.StepsLeft = b - 1
	Fn4018(m, y, 17924052)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		f = c
		g = Q
		h = y
		i = l
		j = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aj = c + 20
	if l&1 == 0 {
		goto Q
	}
	d = aj
R:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	a2 = base.B2i32(q == 0)
	if q == 0 {
		W = a2
		E = d
		F = q
		G = l
		goto D
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if ak != 0 {
		Y = ak
		Z = d
		aa = q
		ab = l
		goto J
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(A)+60))
	if B == 0 {
		S = B
		T = A
		goto c
	}
	if B == d {
		goto S
	}
	r = B
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if C == 0 {
		S = C
		T = r
		goto c
	}
	if C != d {
		r = C
		goto T
	}
	al = r
	R = r + 16
U:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(R))) = a3
	S = R
	T = al
c:
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	U = S
	s = d
	D = q
	V = T
	goto w
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	d = a1
	goto R
S:
	al = A
	R = A + 60
	goto U
x:
	m.StepsLeft = b - 1
	a5 = Fn1777(m, D)
	a = m.M
	b = m.StepsLeft
	am = 1
	a6 = m.G1
	if a6 == am {
		f = U
		g = s
		h = D
		i = V
		j = am
		goto a
	}
	an = a5
	goto y
z:
	ao = 2
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(s))) = 8589934592
	m.StepsLeft = b
	return ao
A:
	m.StepsLeft = b - 1
	Fn4019(m, n, 16832700)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		f = n
		g = t
		h = u
		i = v
		j = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bc = m.G1
	if bc == 2 {
		goto V
	}
	H = 16839122
W:
	bj = m.G1
	if bj == 2 {
		goto X
	}
	X = 0
Y:
	bq = m.G1
	ap = 0
	if base.B2i32(bq == ap)|base.B2i32(X == ap) != 0 {
		goto Z
	}
	I = H
aa:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(X == 1) != 0 {
		goto ab
	}
	ar = I
ac:
	bw = m.G1
	if bw == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bH = m.G1
	if bH == 1 {
		f = W
		g = E
		h = F
		i = G
		j = 3
		goto a
	}
	J = av
	goto F
V:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	H = bi
	goto W
e:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = at
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + au
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = as
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + au
	av = 0
	goto d
X:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	X = bp
	goto Y
Z:
	m.StepsLeft = b - 1
	br = Fn7546(m, H)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		as = H
		at = 0
		goto e
	}
	I = br
	goto aa
ab:
	m.StepsLeft = b - 1
	bu = Fn8434(m, I)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bv = m.G1
	if bv == aq {
		as = I
		at = aq
		goto e
	}
	ar = bu
	goto ac
ad:
	av = ar
	goto d
G:
	m.StepsLeft = b - 1
	Fn3992(m, J, 16832673, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		f = J
		g = E
		h = F
		i = G
		j = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bM = m.G1
	if bM == 2 {
		goto ae
	}
	K = 16839122
af:
	bT = m.G1
	if bT == 2 {
		goto ag
	}
	ac = 0
ah:
	b0 = m.G1
	aw = 0
	if base.B2i32(b0 == aw)|base.B2i32(ac == aw) != 0 {
		goto ai
	}
	L = K
aj:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(ac == 1) != 0 {
		goto ak
	}
	ay = L
al:
	b6 = m.G1
	if b6 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ch = m.G1
	if ch == 1 {
		f = Y
		g = Z
		h = aa
		i = ab
		j = 5
		goto a
	}
	ad = aC
	goto L
ae:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	K = bS
	goto af
g:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aA
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + aB
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = az
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + aB
	aC = 0
	goto f
ag:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	ac = bZ
	goto ah
ai:
	m.StepsLeft = b - 1
	b1 = Fn7546(m, K)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		az = K
		aA = 0
		goto g
	}
	L = b1
	goto aj
ak:
	m.StepsLeft = b - 1
	b4 = Fn8434(m, L)
	a = m.M
	b = m.StepsLeft
	ax = 1
	b5 = m.G1
	if b5 == ax {
		az = L
		aA = ax
		goto g
	}
	ay = b4
	goto al
am:
	aC = ay
	goto f
M:
	m.StepsLeft = b - 1
	Fn3992(m, ad, 16833735, 0)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		f = ad
		g = Z
		h = aa
		i = ab
		j = 6
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1668(m *base.Module, l0 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, U, V, W, X, Y, k, Z, aa, ab, J, K, l, ac, ad, ae int32
	var af, ag, ah, ai, f, aj, C, n, ak, al, o, am, an, d, p, ao int32
	var L, ap, aq, g, ar, as, at, q, h, au, av, N, aw, c, ax, ay int32
	var r, az, aA, aB, D, aC, aD, aE, E, aF, aG, aH, F, aI, O, P int32
	var Q, aJ, aK, s, G, aL, aM, aN, R, t, aO, u, v, w, x, aP int32
	var aQ, aR, aS, aT, aU, y, aV, aW, aX int32
	var aY, e, H, S, i, T, z, A, I, B int64
	_, _ = aD, aG
	j = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	e = l0
	J = j
	K = j
	l = j
e:
	ac = m.G1
	if ac == 2 {
		goto f
	}
	f = j
g:
	aj = m.G1
	if aj == 0 {
		goto h
	}
	C = J
	n = K
i:
	ak = m.G1
	if ak == 0 {
		goto j
	}
	o = C
k:
	am = m.G1
	if am == 0 {
		goto l
	}
	d = o
	p = n
m:
	ao = m.G1
	L = 0
	if base.B2i32(ao == L)|base.B2i32(f == L) != 0 {
		goto n
	}
	g = p
o:
	ar = m.G1
	if ar == 0 {
		goto p
	}
	A = e
	q = d
	h = l
q:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
	c = g
s:
	ax = m.G1
	if ax == 0 {
		goto t
	}
	r = q
u:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
	D = r
w:
	aC = m.G1
	if aC == 0 {
		goto x
	}
	I = A
	O = D
	P = c
	Q = h
y:
	aJ = m.G1
	if aJ == 0 {
		goto z
	}
	s = O
	G = P
A:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(f == 3) != 0 {
		goto B
	}
	R = s
C:
	t = R
b:
	aO = m.G1
	if aO == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	aY = *(*int64)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e = aY
	J = ab
	K = Z
	l = aa
	goto e
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = x
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int64)(unsafe.Add(a, uint32(y))) = B
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = w
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 20
	m.StepsLeft = b
	return 0
f:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	f = ai
	goto g
h:
	C = 0
	n = base.B2i32(uint64(e-2147483392) < 18446744071562068225)
	goto i
j:
	if n != 0 {
		t = C
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[21]))
	o = base.B2i32(al == 0)
	goto k
l:
	if o != 0 {
		I = e
		O = o
		P = n
		Q = l
		goto y
	}
	an = *(*int32)(unsafe.Add(a, _consts[23]))
	d = base.I32_wrap_i64(e)
	p = an
	goto m
n:
	m.StepsLeft = b - 1
	ap = m.T0[p].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		B = e
		u = d
		v = p
		w = l
		x = 0
		goto a
	}
	g = ap
	goto o
p:
	as = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(as) < uint32(d) {
		goto E
	}
F:
	H = *(*int64)(unsafe.Add(a, _consts[25]))
	if H <= 0 {
		z = H
		goto c
	}
	S = base.I64_extend_i32_s(g)
	i = int64(*(*uint32)(unsafe.Add(a, _consts[26])))
	if H-S <= i {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 0
	z = i
c:
	at = *(*int32)(unsafe.Add(a, _consts[22]))
	A = z
	q = 0
	h = at
	goto q
E:
	*(*int32)(unsafe.Add(a, _consts[24])) = d
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[27])) = 1
	T = *(*int64)(unsafe.Add(a, _consts[28]))
	if T == 0 {
		z = i
		goto c
	}
	if i < T-S {
		z = i
		goto c
	}
	t = 0
	goto b
r:
	m.StepsLeft = b - 1
	av = m.T0[h].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	N = 1
	aw = m.G1
	if aw == N {
		B = A
		u = q
		v = g
		w = h
		x = N
		goto a
	}
	c = av
	goto s
t:
	if c == 0 {
		t = q
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, _consts[29]))
	r = ay
	goto u
v:
	m.StepsLeft = b - 1
	aA = m.T0[r].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		B = A
		u = r
		v = c
		w = h
		x = 2
		goto a
	}
	D = aA
	goto w
x:
	aD = 18698216
	aE = *(*int32)(unsafe.Add(a, _consts[26]))
	E = aE + D
	*(*int32)(unsafe.Add(a, _consts[26])) = E
	aF = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(aF) < uint32(E) {
		goto H
	}
I:
	aG = 18698252
	aH = *(*int32)(unsafe.Add(a, _consts[31]))
	F = aH + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = F
	aI = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(F) <= uint32(aI) {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = F
	m.StepsLeft = b
	return c
H:
	*(*int32)(unsafe.Add(a, _consts[30])) = E
	goto I
J:
	m.StepsLeft = b
	return c
z:
	aK = *(*int32)(unsafe.Add(a, _consts[22]))
	s = base.I32_wrap_i64(I)
	G = aK
	goto A
B:
	m.StepsLeft = b - 1
	aM = m.T0[G].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		B = I
		u = s
		v = G
		w = Q
		x = 3
		goto a
	}
	R = aM
	goto C
D:
	m.StepsLeft = b
	return t
}
func Fn1721(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, an, ao, ap, aq, ar, e, as, at, au, av, aw, ax, c, h, T int32
	var U, V, F, ay, az, aA, aB, aC, aD, aE, k, aF, aG, W, X, aH int32
	var f, n, d, aI, o, Y, l, p, aJ, Z, aK, aL, G, aM, i, H int32
	var I, aN, aO, q, r, aP, aQ, aa, aR, ab, aS, ac, ad, ae, J, K int32
	var af, ag, ah, L, aT, ai, s, t, aU, aV, aW, u, v, aX, aY, aj int32
	var ak, aZ, a0, N, a1, a2, a3, O, P, Q, a4, a5, a6, a7, w, x int32
	var y, z, A, a8, a9, ba, bb, bc, bd, g, be, bf, bg int32
	var bh, B, bi, C, al, R, bj, am, D, E int64
	var bk, S float64
	_ = a5
	j = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	c = l0
	h = l1
	T = j
	U = j
	V = j
	F = j
	B = 0
f:
	ay = m.G1
	if ay == 2 {
		goto g
	}
	k = j
h:
	aF = m.G1
	if aF == 0 {
		goto i
	}
	f = T
	n = U
	d = V
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	l = n
	p = F
l:
	aJ = m.G1
	Z = 0
	if base.B2i32(aJ == Z)|base.B2i32(k == Z) != 0 {
		goto m
	}
	G = f
n:
	aM = m.G1
	if aM == 0 {
		goto o
	}
	i = G
	H = l
	I = p
b:
	aN = m.G1
	if aN == 0 {
		goto p
	}
	q = H
	r = I
q:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	ab = i
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	af = ab
	al = B
u:
	ag = af
	ah = q
	L = r
	R = al
v:
	aT = m.G1
	if aT == 0 {
		goto w
	}
	s = ag
	t = ah
	D = R
x:
	aU = m.G1
	if aU == 0 {
		goto y
	}
	u = t
	v = L
z:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
B:
	aj = u
	ak = v
C:
	aZ = m.G1
	if aZ == 0 {
		goto D
	}
	N = s
E:
	a1 = m.G1
	if a1 == 0 {
		goto F
	}
	O = c
	P = N
	Q = aj
G:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(k == 3) != 0 {
		goto H
	}
c:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
J:
	m.StepsLeft = b
	return
e:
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
	bh = *(*int64)(unsafe.Add(a, uint32(e)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = as
	h = ax
	T = at
	U = au
	V = av
	F = aw
	B = bh
	goto f
a:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = A
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = z
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = E
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 32
	m.StepsLeft = b
	return
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	k = aE
	goto h
i:
	aG = m.G0
	W = aG - 16
	m.G0 = W
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(X)))
	f = X
	n = base.B2i32(aH < 2)
	d = W
	goto j
k:
	if n != 0 {
		i = f
		H = n
		I = F
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+72))
	Y = base.B2i32(o == 0)
	if o == 0 {
		i = f
		H = o
		I = Y
		goto b
	}
	l = o
	p = Y
	goto l
m:
	m.StepsLeft = b - 1
	aK = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		w = c
		x = f
		y = l
		z = p
		E = B
		A = 0
		goto a
	}
	G = aK
	goto n
o:
	bi = *(*int64)(unsafe.Add(a, uint32(d)))
	ag = G
	ah = l
	L = p
	R = bi
	goto v
p:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+64))
	q = d + 8
	r = aO
	goto q
r:
	m.StepsLeft = b - 1
	aQ = m.T0[r].(func(*base.Module, int32, int32) int32)(m, i, q)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aR = m.G1
	if aR == aa {
		w = c
		x = i
		y = q
		z = r
		E = B
		A = aa
		goto a
	}
	ab = aQ
	goto s
t:
	bk = *(*float64)(unsafe.Add(a, uint32(d)+8))
	S = base.F64_mul(bk, float64(8.64e+07))
	ac = 0
	ad = base.B2i32(base.F64_lt(S, float64(-9.223372036854775e+18)) == ac)
	if ad == ac {
		K = ad
		C = int64(-9223372036854775807 - 1)
		goto d
	}
	ae = 0
	J = base.B2i32(base.F64_gt(S, float64(9.223372036854775e+18)) == ae)
	if J == ae {
		K = J
		C = 9223372036854775807
		goto d
	}
	K = J
	C = base.I64_trunc_sat_f64_s(S)
d:
	*(*int64)(unsafe.Add(a, uint32(d))) = C
	af = K
	al = C
	goto u
w:
	bj = *(*int64)(unsafe.Add(a, uint32(h)+136))
	am = (R - bj) * 1000000
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = am
	ai = *(*int32)(unsafe.Add(a, uint32(c)+244))
	s = ai
	t = base.B2i32(ai == 0)
	D = am
	goto x
y:
	if t != 0 {
		aj = t
		ak = L
		goto C
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+248))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+200))
	u = aV
	v = aW
	goto z
A:
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32, int32, int64))(m, u, v, D)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		w = c
		x = s
		y = u
		z = v
		E = D
		A = 2
		goto a
	}
	goto B
D:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+90)))
	N = base.B2i32(a0&2 == 0)
	goto E
F:
	if N != 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+240))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+236))
	O = a3
	P = a2
	Q = d + 8
	goto G
H:
	m.StepsLeft = b - 1
	a5 = m.T0[O].(func(*base.Module, int32, int32, int32, int32) int32)(m, 2, P, h, Q)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		w = O
		x = P
		y = Q
		z = ak
		E = D
		A = 3
		goto a
	}
	goto c
I:
	*(*int64)(unsafe.Add(a, uint32(h)+136)) = 0
	m.G0 = d + 16
	goto J
}
func Fn1847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var Q, aC, aD, aE, aF, aG, h, aH, aI, aJ, aK, aL, e, f, b, d int32
	var R, aM, aN, aO, aP, aQ, aR, aS, F, aT, aU, S, l, aV, T, aW int32
	var U, V, aX, aY, W, G, aZ, n, X, Y, a0, Z, aa, a1, a2, ab int32
	var H, a3, o, a4, a5, a6, a7, u, a8, v, a9, ac, w, ba, I, i int32
	var ad, ae, af, ag, J, ah, ai, aj, K, ak, al, bb, p, am, L, an int32
	var bc, x, g, y, bd, ao, be, bf, q, bg, ap, aq, ar, bh, as, at int32
	var r, z, A, B, bi, bj, N, O, C, s, D, bk, bl, au, bm, av int32
	var aw, ax, ay, az, aA, bn, bo, bp, bq, br, bs, j, bt, bu, bv int32
	var bw, k, t, E, P, aB int64
	Q = 0
	aC = m.G1
	if aC == 2 {
		goto h
	}
	e = l0
	f = l1
	b = l2
	d = l3
	R = Q
	k = 0
i:
	aM = m.G1
	if aM == 2 {
		goto j
	}
	F = Q
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	l = R
m:
	aV = m.G1
	if aV|l == 0 {
		goto n
	}
	a6 = m.G1
	if a6 == 0 {
		goto o
	}
	x = e
	g = d
	y = l
	t = k
p:
	bd = m.G1
	ao = 0
	if base.B2i32(bd == ao)|base.B2i32(F == ao) != 0 {
		goto q
	}
	q = x
r:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	as = b
	at = y
t:
	r = q
	z = as
	A = g
	B = at
	E = t
d:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	N = r
	O = f
	C = z
	s = A
	D = B
	P = E
e:
	bk = m.G1
	if base.B2i32(bk == 0)&base.B2i32(s == -12) != 0 {
		goto a
	}
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(F == 1) != 0 {
		goto v
	}
a:
	m.StepsLeft = c
	return
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 28
	aG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bw = *(*int64)(unsafe.Add(a, uint32(h)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = aH
	f = aL
	b = aI
	d = aJ
	R = aK
	k = bw
	goto i
f:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = aA
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = az
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = aB
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 28
	m.StepsLeft = c
	return
j:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	F = aS
	goto k
l:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if aU != 0 {
		goto w
	}
x:
	l = base.B2i32(0 <= d)
	goto m
w:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = S
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(S)
	goto x
n:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(T)+83)))
	if aW != 0 {
		N = e
		O = f
		C = b
		s = d
		D = T
		P = k
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+104))
	V = f - U
	aX = base.I32_div_u_s(V, int32(20))
	if V < 0 {
		goto y
	}
	W = aX
z:
	G = U + W*20
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if aZ != 0 {
		goto A
	}
	o = G
B:
	if d == -3 {
		goto C
	}
	if b == 0 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b
	if d != -12 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a5 + 1
	m.StepsLeft = c
	return
y:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+108))
	W = aY - 1
	goto z
A:
	n = G
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = X
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+83)))
	if a0 != 0 {
		N = e
		O = n
		C = b
		s = d
		D = Y
		P = k
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(e)+104))
	aa = n - Z
	a1 = base.I32_div_u_s(aa, int32(20))
	if aa < 0 {
		goto E
	}
	ab = a1
F:
	H = Z + ab*20
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if a3 != 0 {
		n = H
		goto D
	}
	o = H
	goto B
E:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)+108))
	ab = a2 - 1
	goto F
C:
	a4 = 253
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = b
	m.StepsLeft = c
	return
o:
	if d == 0 {
		goto G
	}
	if b != 0 {
		L = d
		goto g
	}
	r = 0
	z = b
	A = d
	B = l
	E = k
	goto d
g:
	an = L + 1
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	x = bc
	g = L
	y = an
	t = base.I64_extend_i32_u(an)
	goto p
H:
	if b&3 == 0 {
		i = b
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if a7 == 0 {
		goto I
	}
	u = b + 1
	if u&3 == 0 {
		i = u
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if a8 == 0 {
		p = u
		goto c
	}
	v = b + 2
	if v&3 == 0 {
		i = v
		goto b
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a9 == 0 {
		p = v
		goto c
	}
	ac = 3
	w = b + ac
	if w&ac == 0 {
		i = w
		goto b
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if ba == 0 {
		p = w
		goto c
	}
	I = b + 4
	if I&3 != 0 {
		p = I
		goto c
	}
	i = I
b:
	ad = i - 5
	ae = i - 4
J:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = 4
	ag = ad + af
	J = ae + af
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	ai = -2139062144
	if (16843008-ah|ah)&ai == ai {
		ad = ag
		ae = J
		goto J
	}
	aj = ag
	K = J
K:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ak = 1
	al = aj + ak
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bb != 0 {
		aj = al
		K = K + ak
		goto K
	}
	p = al
c:
	am = p - b
L:
	L = am & 1073741823
	goto g
G:
	if b != 0 {
		goto H
	}
	r = 0
	z = b
	A = d
	B = l
	E = k
	goto d
I:
	am = 0
	goto L
q:
	m.StepsLeft = c - 1
	be = Fn1683(m, x, t)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		av = x
		aw = f
		ax = b
		ay = g
		az = y
		aB = t
		aA = 0
		goto f
	}
	q = be
	goto r
s:
	if q == 0 {
		goto M
	}
	ap = 0
	aq = base.B2i32(g == ap)
	if aq == ap {
		goto N
	}
O:
	ar = q + g
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bh)
	as = ar
	at = aq
	goto t
M:
	r = 0
	z = b
	A = g
	B = y
	E = t
	goto d
N:
	base.MemoryCopy(m, q, b, g)
	goto O
u:
	bj = 249
	*(*uint8)(unsafe.Add(a, uint32(f)+1)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = r
	goto a
v:
	m.StepsLeft = c - 1
	Fn1861(m, D, s, C)
	a = m.M
	c = m.StepsLeft
	au = 1
	bm = m.G1
	if bm == au {
		av = N
		aw = O
		ax = C
		ay = s
		az = D
		aB = P
		aA = au
		goto f
	}
	goto a
	goto a
}
func Fn1864(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, J, K, L, N, O, r, P, Q, R, d, z, A, S, T, U int32
	var V, W, X, Y, e, Z, aa, B, c, s, l, ab, ac, t, ad, ae int32
	var C, af, ag, ah, D, ai, aj, u, ak, g, al, am, an, ao, ap, E int32
	var aq, v, ar, h, as, at, au, av, aw, ax, ay, w, az, f, aA, aB int32
	var o, aC, aD, p, aE, aF, aG, x, aH, aI, aJ, aK, aL, F, G, H int32
	var aM, aN, q, aO, aP, aQ, aR, aS, I, aT, i, j, k, aU, aV, aW int32
	var aX, aY, aZ, y, a0, a1, a2 int32
	_, _ = aI, aK
	n = 0
	J = m.G1
	if J == 2 {
		goto d
	}
	d = l0
	z = n
	A = n
e:
	S = m.G1
	if S == 2 {
		goto f
	}
	e = n
g:
	Z = m.G1
	if Z == 0 {
		goto h
	}
	c = z
	s = n
	l = A
i:
	ab = m.G1
	if ab == 0 {
		goto j
	}
	t = s
k:
	ad = m.G1
	if ad == 0 {
		goto l
	}
	C = t
m:
	af = m.G1
	if af == 0 {
		goto n
	}
o:
	ah = m.G1
	D = 0
	if base.B2i32(ah == D)|base.B2i32(e == D) != 0 {
		goto p
	}
	u = d
q:
	ak = m.G1
	if ak == 0 {
		goto r
	}
	g = u
s:
	al = m.G1
	if al == 0 {
		goto t
	}
u:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
	v = g
w:
	ar = m.G1
	if ar == 0 {
		goto x
	}
	h = v
b:
	as = m.G1
	if as == 0 {
		goto y
	}
z:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
	w = h
D:
	az = m.G1
	if az == 0 {
		goto E
	}
	f = w
c:
	aA = m.G1
	if aA == 0 {
		goto F
	}
	o = c
G:
	aC = m.G1
	if aC == 0 {
		goto H
	}
	p = o
I:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
	x = p
K:
	aH = m.G1
	if aH == 0 {
		goto L
	}
	G = x
M:
	H = G
N:
	aM = m.G1
	if aM == 0 {
		goto O
	}
	q = H
P:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 5) != 0 {
		goto Q
	}
R:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 6) != 0 {
		goto S
	}
	I = f
T:
	aT = m.G1
	if aT == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 12
	O = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+4))
	R = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d = P
	z = Q
	A = R
	goto e
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = k
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = l
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 12
	m.StepsLeft = b
	return 0
f:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	e = Y
	goto g
h:
	if d != 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
		B = *(*int32)(unsafe.Add(a, uint32(d)+20))
		c = B
		s = base.B2i32(B == 0)
		l = aa
		goto i
	}
	m.StepsLeft = b
	return 0
j:
	if s != 0 {
		f = d
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+380))
	t = base.B2i32(uint32(ac) <= uint32(d))
	goto k
l:
	if t != 0 {
		h = d
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+372))
	C = base.B2i32(uint32(d) < uint32(ae))
	goto m
n:
	if C != 0 {
		g = d
		goto s
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	goto o
p:
	m.StepsLeft = b - 1
	ai = Fn1719(m, l)
	a = m.M
	b = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		i = d
		j = c
		k = 0
		goto a
	}
	u = ai
	goto q
r:
	m.StepsLeft = b
	return u
t:
	am = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if uint32(g) < uint32(am) {
		h = g
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+360))
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	*(*int32)(unsafe.Add(a, uint32(c)+360)) = g
	goto u
v:
	m.StepsLeft = b - 1
	ap = Fn1719(m, l)
	a = m.M
	b = m.StepsLeft
	E = 1
	aq = m.G1
	if aq == E {
		i = g
		j = c
		k = E
		goto a
	}
	v = ap
	goto w
x:
	m.StepsLeft = b
	return v
y:
	at = *(*int32)(unsafe.Add(a, uint32(c)+552))
	if at == 0 {
		f = h
		goto c
	}
	goto z
A:
	m.StepsLeft = b - 1
	Fn1662(m, c, h)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		i = h
		j = c
		k = 2
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	ax = Fn1719(m, l)
	a = m.M
	b = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		i = h
		j = c
		k = 3
		goto a
	}
	w = ax
	goto D
E:
	m.StepsLeft = b
	return w
F:
	aB = *(*int32)(unsafe.Add(a, _consts[21]))
	o = base.B2i32(aB == 0)
	goto G
H:
	if o != 0 {
		H = o
		goto N
	}
	aD = *(*int32)(unsafe.Add(a, _consts[29]))
	p = aD
	goto I
J:
	m.StepsLeft = b - 1
	aF = m.T0[p].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		i = f
		j = p
		k = 4
		goto a
	}
	x = aF
	goto K
L:
	aI = 18698216
	aJ = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = aJ - x
	aK = 18698252
	aL = *(*int32)(unsafe.Add(a, _consts[31]))
	F = aL - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = F
	G = F
	goto M
O:
	aN = *(*int32)(unsafe.Add(a, _consts[33]))
	q = aN
	goto P
Q:
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, f)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		i = f
		j = q
		k = 5
		goto a
	}
	goto R
S:
	m.StepsLeft = b - 1
	aR = Fn1719(m, l)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		i = f
		j = q
		k = 6
		goto a
	}
	I = aR
	goto T
U:
	m.StepsLeft = b
	return I
}
func Fn1915(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, al, am, an, ao, ap, h, aq, ar, as, at, au, av, d, i, Y int32
	var Z, F, G, aw, ax, ay, az, aA, aB, aC, s, aD, aE, aa, t, H int32
	var aF, ab, ac, n, I, ad, aG, aH, aI, c, e, u, aJ, f, g, aK int32
	var aL, aM, aN, aO, ae, aP, aQ, aR, aS, v, w, x, aT, af, ag, aU int32
	var o, p, q, aV, ah, y, z, J, K, aW, aX, aY, A, B, C, aZ int32
	var L, a0, a1, j, a2, a3, N, a4, ai, aj, r, D, E, a5, a6, a7 int32
	var O, P, Q, a8, a9, R, S, T, U, V, W, X, ba, bb, bc, bd int32
	var be, bf, k, bg, bh, bi int32
	var ak, bj int64
	l = 0
	al = m.G1
	if al == 2 {
		goto g
	}
	d = l0
	i = l1
	Y = l
	Z = l
	F = l
	G = l
h:
	aw = m.G1
	if aw == 2 {
		goto i
	}
	s = l
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	t = Y
	H = Z
l:
	aF = m.G1
	if t != 0 {
		goto m
	}
	ab = 1
n:
	if ab != 0 {
		goto o
	}
	y = t
	z = H
	J = F
	K = G
p:
	aW = m.G1
	if aW == 0 {
		goto q
	}
	A = i
	B = y
	C = z
r:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	j = B
t:
	a2 = m.G1
	if a2 == 0 {
		goto u
	}
	ai = A
	aj = C
v:
	r = ai
	D = j
	E = aj
a:
	a5 = m.G1
	if a5 == 0 {
		goto w
	}
	O = d
	P = r
	Q = E
x:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(s == 2) != 0 {
		goto y
	}
b:
	m.StepsLeft = b
	return
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 24
	ap = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+8))
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	at = *(*int32)(unsafe.Add(a, uint32(h)+16))
	au = *(*int32)(unsafe.Add(a, uint32(h)+20))
	av = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aq
	i = av
	Y = ar
	Z = as
	F = at
	G = au
	goto h
c:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = X
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	bf = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = W
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 24
	m.StepsLeft = b
	return
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	s = aC
	goto j
k:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if aE == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	t = base.B2i32(aa == 0)
	H = aa
	goto l
m:
	ab = aF
	goto n
o:
	ac = t
	n = H
	I = F
	ad = G
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = m.G1
	if aG == 0 {
		goto A
	}
	c = ac
	e = n
	u = ad
B:
	aJ = m.G1
	if aJ == 0 {
		goto C
	}
	v = c
	w = I
	x = u
D:
	aT = m.G1
	af = 0
	if base.B2i32(aT == af)|base.B2i32(s == af) != 0 {
		goto E
	}
F:
	o = v
	p = w
	q = x
d:
	aV = m.G1
	if e != 0 {
		goto G
	}
	ah = 1
H:
	if ah == 0 {
		ac = o
		n = e
		I = p
		ad = q
		goto z
	}
	y = o
	z = e
	J = p
	K = q
	goto p
A:
	aH = *(*int32)(unsafe.Add(a, uint32(n)+40))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+24))
	c = n
	e = aH
	u = base.B2i32(uint32(aI) <= uint32(i))
	goto B
C:
	if u != 0 {
		o = c
		p = I
		q = u
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+44))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if aK == c {
		goto I
	}
J:
	if e == 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = f
	if f != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e
f:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(c)+28)))
	aN = aM&65520 | 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(aN)
	ak = *(*int64)(unsafe.Add(a, uint32(c)+32))
	aO = base.B2i32(ak != 0)
	if ak != 0 {
		o = c
		p = f
		q = aO
		goto d
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g)+40)))
	aP = base.B2i32(ae == 0)
	if ae == 0 {
		o = c
		p = f
		q = aP
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+52))
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	aS = *(*int32)(unsafe.Add(a, _consts[34]))
	v = aS
	w = aQ
	x = aR
	goto D
I:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = f
	goto J
e:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = e
	goto f
L:
	aL = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+41)) = uint8(aL)
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto f
K:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	if f == 0 {
		goto L
	}
	goto e
E:
	ag = 0
	m.StepsLeft = b - 1
	m.T0[v].(func(*base.Module, int32, int32, int32))(m, w, x, ag)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		R = d
		S = i
		T = v
		U = e
		V = w
		W = x
		X = ag
		goto c
	}
	goto F
G:
	ah = aV
	goto H
q:
	if i != 0 {
		r = i
		D = y
		E = z
		goto a
	}
	bj = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if bj != 0 {
		aX = *(*int32)(unsafe.Add(a, uint32(d)+52))
		aY = *(*int32)(unsafe.Add(a, _consts[35]))
		A = 0
		B = aX
		C = aY
		goto r
	}
	r = 0
	D = y
	E = z
	goto a
s:
	L = 1
	m.StepsLeft = b - 1
	a0 = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, B, L, 0)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == L {
		R = d
		S = A
		T = B
		U = C
		V = J
		W = K
		X = L
		goto c
	}
	j = a0
	goto t
u:
	a3 = base.B2i32(j == 0)
	if j == 0 {
		r = A
		D = j
		E = a3
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if N != 0 {
		goto M
	}
N:
	ai = 1
	aj = N
	goto v
M:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	base.MemoryFill(m, a4, int32(0), N)
	goto N
w:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	a7 = *(*int32)(unsafe.Add(a, _consts[36]))
	O = a7
	P = r + 1
	Q = a6
	goto x
y:
	m.StepsLeft = b - 1
	m.T0[O].(func(*base.Module, int32, int32))(m, Q, P)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		R = O
		S = P
		T = D
		U = Q
		V = J
		W = K
		X = 2
		goto c
	}
	goto b
	goto b
}
func Fn1916(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, S, T, U, V, W, i, X, Y, Z, aa, z, F, G, j, ab int32
	var ac, ad, ae, af, ag, ah, d, ai, H, aj, k, l, ak, al, n, am int32
	var I, an, ao, e, ap, aq, ar, o, p, as, at, J, au, c, av, aw int32
	var ax, q, A, ay, az, aA, B, aB, aC, aD, C, aE, aF, aG, f, aH int32
	var K, r, L, aI, aJ, s, aK, aL, aM, D, aN, g, E, aO, N, t int32
	var aP, u, v, w, x, aQ, aR, aS, aT, aU, aV, y, aW, aX, aY int32
	var O, P, Q, R int64
	_, _ = aC, aF
	h = 0
	S = m.G1
	if S == 2 {
		goto e
	}
	z = l0
	F = h
	G = h
	j = h
f:
	ab = m.G1
	if ab == 2 {
		goto g
	}
	d = h
h:
	ai = m.G1
	if ai == 0 {
		goto i
	}
	k = F
	l = G
j:
	ak = m.G1
	if ak == 0 {
		goto k
	}
	n = k
l:
	am = m.G1
	I = 0
	if base.B2i32(am == I)|base.B2i32(d == I) != 0 {
		goto m
	}
	e = n
n:
	ap = m.G1
	if ap == 0 {
		goto o
	}
	o = l
	p = j
p:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(d == 1) != 0 {
		goto q
	}
	c = e
r:
	av = m.G1
	if av == 0 {
		goto s
	}
	q = o
	A = p
t:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(d == 2) != 0 {
		goto u
	}
	B = A
v:
	aB = m.G1
	if aB == 0 {
		goto w
	}
	K = c
	r = q
	L = B
x:
	aI = m.G1
	if aI == 0 {
		goto y
	}
	s = K
z:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
	D = s
B:
	aN = m.G1
	if aN|D == 0 {
		t = r
		goto b
	}
	g = D
	E = r
d:
	aO = m.G1
	if aO == 0 {
		goto C
	}
	N = E
D:
	t = N
b:
	aP = m.G1
	if aP == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 16
	W = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	z = X
	F = aa
	G = Y
	j = Z
	goto f
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = x
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = w
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 16
	m.StepsLeft = b
	return 0
g:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	d = ah
	goto h
i:
	H = 0
	aj = *(*int32)(unsafe.Add(a, _consts[21]))
	k = base.B2i32(aj == H)
	l = H
	goto j
k:
	if k != 0 {
		K = k
		r = l
		L = j
		goto x
	}
	al = *(*int32)(unsafe.Add(a, _consts[23]))
	n = al
	goto l
m:
	m.StepsLeft = b - 1
	an = m.T0[n].(func(*base.Module, int32) int32)(m, 512)
	a = m.M
	b = m.StepsLeft
	ao = m.G1
	if ao == 1 {
		u = n
		v = l
		w = j
		x = 0
		goto a
	}
	e = an
	goto n
o:
	aq = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(aq) <= 511 {
		goto F
	}
G:
	O = *(*int64)(unsafe.Add(a, _consts[25]))
	if O <= 0 {
		goto c
	}
	P = base.I64_extend_i32_s(e)
	Q = int64(*(*uint32)(unsafe.Add(a, _consts[26])))
	if O-P <= Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = 0
c:
	ar = *(*int32)(unsafe.Add(a, _consts[22]))
	o = 0
	p = ar
	goto p
F:
	*(*int32)(unsafe.Add(a, _consts[24])) = 512
	goto G
H:
	*(*int32)(unsafe.Add(a, _consts[27])) = 1
	R = *(*int64)(unsafe.Add(a, _consts[28]))
	if R == 0 {
		goto c
	}
	if Q < R-P {
		goto c
	}
	t = 0
	goto b
q:
	m.StepsLeft = b - 1
	at = m.T0[p].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	J = 1
	au = m.G1
	if au == J {
		u = e
		v = o
		w = p
		x = J
		goto a
	}
	c = at
	goto r
s:
	aw = base.B2i32(c == 0)
	if c == 0 {
		t = o
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[29]))
	q = ax
	A = aw
	goto t
u:
	m.StepsLeft = b - 1
	az = m.T0[q].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		u = c
		v = q
		w = A
		x = 2
		goto a
	}
	B = az
	goto v
w:
	aC = 18698216
	aD = *(*int32)(unsafe.Add(a, _consts[26]))
	C = B + aD
	*(*int32)(unsafe.Add(a, _consts[26])) = C
	aE = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(aE) < uint32(C) {
		goto I
	}
J:
	aF = 18698252
	aG = *(*int32)(unsafe.Add(a, _consts[31]))
	f = aG + 1
	*(*int32)(unsafe.Add(a, _consts[31])) = f
	aH = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(f) <= uint32(aH) {
		g = c
		E = f
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = f
	g = c
	E = f
	goto d
I:
	*(*int32)(unsafe.Add(a, _consts[30])) = C
	goto J
y:
	aJ = *(*int32)(unsafe.Add(a, _consts[22]))
	s = aJ
	goto z
A:
	m.StepsLeft = b - 1
	aL = m.T0[s].(func(*base.Module, int32) int32)(m, 512)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		u = s
		v = r
		w = L
		x = 3
		goto a
	}
	D = aL
	goto B
C:
	base.MemoryFill(m, g, int32(0), int32(512))
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	N = g
	goto D
E:
	m.StepsLeft = b
	return t
}
func Fn1926(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ae, af, ag, ah, ai, e, aj, ak, al, am, an, ao, ap, aq, k int32
	var F, G, H, I, J, K, L, ar, as, at, au, av, aw, ax, h, ay int32
	var az, N, O, P, c, Q, w, x, aA, y, R, g, S, T, aB, aC int32
	var aD, aE, l, i, j, aF, U, aG, aH, z, aI, n, aJ, V, o, aK int32
	var W, aL, A, B, C, aM, X, aN, Y, p, aO, aP, q, aQ, aR, r int32
	var aS, aT, aU, D, aV, aW, Z, aX, aY, aa, ab, ac, ad, E, aZ, a0 int32
	var s, a1, a2, a3, a4, t, u, v, a5, a6, a7, a8, a9, ba, f, bb int32
	var bc, bd int32
	_, _ = aW, aX
	d = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	k = l0
	F = d
	G = d
	H = d
	I = d
	J = d
	K = d
	L = d
d:
	ar = m.G1
	if ar == 2 {
		goto e
	}
	h = d
f:
	ay = m.G1
	if ay == 0 {
		goto g
	}
	c = G
	Q = H
	w = I
	x = L
h:
	aA = m.G1
	if aA == 0 {
		goto i
	}
	y = K
j:
	R = F
	g = Q
	S = w
	T = J
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = m.G1
	if aB == 0 {
		goto l
	}
	l = R
	i = S
	j = T
m:
	aF = m.G1
	U = 0
	if base.B2i32(aF == U)|base.B2i32(h == U) != 0 {
		goto n
	}
	z = l
o:
	aI = m.G1
	if aI != 0 {
		goto p
	}
	n = base.B2i32(z == 0)
q:
	aJ = m.G1
	if aJ == 0 {
		goto r
	}
	B = n
	C = j
s:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(h == 1) != 0 {
		goto t
	}
u:
	Y = B
	p = C
v:
	aO = m.G1
	if aO == 0 {
		goto w
	}
	q = Y
x:
	aQ = m.G1
	if aQ == 0 {
		goto y
	}
	r = q
z:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	D = r
B:
	aV = m.G1
	if aV == 0 {
		goto C
	}
	ab = D
	ac = p
D:
	ad = ab
	E = ac
E:
	aZ = m.G1
	if aZ == 0 {
		goto F
	}
	s = ad
G:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
I:
	a3 = m.G1
	if a3 == 0 {
		goto J
	}
b:
	a4 = m.G1
	if a4 == 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return
c:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 32
	ai = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	k = aj
	F = aq
	G = ak
	H = al
	I = am
	J = an
	K = ao
	L = ap
	goto d
a:
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = v
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 4
	ba = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = x
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 32
	m.StepsLeft = b
	return
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	h = ax
	goto f
g:
	az = m.G0
	N = az - 32
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, uint32(k)+8))
	P = *(*int32)(unsafe.Add(a, uint32(O)+32))
	c = N
	Q = P
	w = base.B2i32(P == 0)
	x = O
	goto h
i:
	if w != 0 {
		goto b
	}
	y = c + 16
	goto j
l:
	aC = *(*int32)(unsafe.Add(a, _consts[37]))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	l = aE
	i = aD
	j = aC
	goto m
n:
	m.StepsLeft = b - 1
	aG = m.T0[j].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		t = l
		u = j
		v = 0
		goto a
	}
	z = aG
	goto o
p:
	n = z
	goto q
r:
	if n != 0 {
		Y = n
		p = j
		goto v
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+32))
	o = *(*int32)(unsafe.Add(a, _consts[38]))
	aK = *(*int32)(unsafe.Add(a, _consts[39]))
	if aK != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[39])) = 18889412
M:
	if uint32(o) <= 76 {
		goto N
	}
	W = 0
O:
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[40]))))
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 18663824
	if V != 0 {
		goto P
	}
	A = 17012825
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16872333
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = 43395
	B = A
	C = o
	goto s
N:
	W = o
	goto O
P:
	A = V
	goto Q
t:
	m.StepsLeft = b - 1
	Fn1657(m, 4106, 16819377, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	aN = m.G1
	if aN == X {
		t = B
		u = C
		v = X
		goto a
	}
	goto u
w:
	aP = *(*int32)(unsafe.Add(a, _consts[21]))
	q = base.B2i32(aP == 0)
	goto x
y:
	if q != 0 {
		ad = q
		E = p
		goto E
	}
	aR = *(*int32)(unsafe.Add(a, _consts[29]))
	r = aR
	goto z
A:
	m.StepsLeft = b - 1
	aT = m.T0[r].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		t = r
		u = p
		v = 2
		goto a
	}
	D = aT
	goto B
C:
	aW = 18698216
	Z = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = Z - D
	aX = 18698252
	aY = *(*int32)(unsafe.Add(a, _consts[31]))
	aa = aY - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = aa
	ab = aa
	ac = Z
	goto D
F:
	a0 = *(*int32)(unsafe.Add(a, _consts[33]))
	s = a0
	goto G
H:
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		t = s
		u = E
		v = 3
		goto a
	}
	goto I
J:
	if i != 0 {
		R = s
		g = i
		S = i
		T = E
		goto k
	}
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = 0
	m.G0 = c + 32
	goto L
}
func Fn1994(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, H, I, J, K, L, g, N, O, P, Q, R, b, h, u, v int32
	var w, S, T, U, V, W, X, Y, n, Z, aa, x, y, ab, e, k int32
	var c, ac, ad, o, z, ae, af, ag, ah, ai, p, l, aj, A, ak, al int32
	var q, B, am, r, an, ao, ap, aq, ar, as, s, t, at, C, au, f int32
	var av, D, E, F, G, aw, ax, ay, az, aA, aB, i, aC, aD, aE int32
	j = 0
	H = m.G1
	if H == 2 {
		goto c
	}
	b = l0
	h = l1
	u = j
	v = j
	w = j
d:
	S = m.G1
	if S == 2 {
		goto e
	}
	n = j
f:
	Z = m.G1
	if Z == 0 {
		goto g
	}
	e = u
	k = v
	c = w
h:
	ac = m.G1
	if ac == 0 {
		goto i
	}
	p = h
	l = k
j:
	aj = m.G1
	A = 0
	if base.B2i32(aj == A)|base.B2i32(n == A) != 0 {
		goto k
	}
l:
	al = m.G1
	if al == 0 {
		f = l
		goto a
	}
	q = p
	B = l
m:
	am = m.G1
	if am == 0 {
		goto n
	}
	s = b
	t = B
o:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(n == 1) != 0 {
		goto p
	}
q:
	f = t
a:
	av = m.G1
	if av == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 20
	L = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	R = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b = N
	h = O
	u = R
	v = P
	w = Q
	goto d
b:
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = G
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA + 4
	aB = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE + 20
	m.StepsLeft = d
	return 0
e:
	T = m.G2
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(T))) = V - 4
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	n = Y
	goto f
g:
	aa = m.G0
	x = aa - 32
	m.G0 = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(y)+21)))
	*(*uint8)(unsafe.Add(a, uint32(b)+11)) = uint8(ab)
	e = y
	k = base.B2i32(uint32(h) < 10)
	c = x
	goto h
i:
	if k != 0 {
		q = h
		B = k
		goto m
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(ad)
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(o)
	z = h - 10
	switch z {
	case 0:
		goto s
	default:
	case 3:
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1169
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1170
	ai = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16946255
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 76214
	*(*int32)(unsafe.Add(a, uint32(c))) = 16838025
	p = z
	l = 11
	goto j
s:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1169
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1170
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(e)+26))
	*(*int32)(unsafe.Add(a, uint32(b)+14)) = ah
	f = o
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1152
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1153
	ae = 257
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ae)
	af = *(*int32)(unsafe.Add(a, uint32(e)+30))
	*(*int32)(unsafe.Add(a, uint32(b)+14)) = af
	f = o
	goto a
k:
	m.StepsLeft = d - 1
	Fn1657(m, 11, 16912874, c)
	a = m.M
	d = m.StepsLeft
	ak = m.G1
	if ak == 1 {
		D = b
		E = p
		F = l
		G = 0
		goto b
	}
	goto l
n:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(r)
	an = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+10)) = uint8(an)
	switch q - 2 {
	case 0:
		goto u
	default:
	case 3:
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1169
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1171
	as = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(as)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 16946255
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 76238
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16838025
	s = c + 16
	t = 11
	goto o
v:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1172
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1173
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(e)+30))
	*(*int32)(unsafe.Add(a, uint32(b)+14)) = ar
	f = r
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 1169
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 1171
	ao = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(ao)
	ap = *(*int32)(unsafe.Add(a, uint32(e)+26))
	*(*int32)(unsafe.Add(a, uint32(b)+14)) = ap
	f = r
	goto a
p:
	m.StepsLeft = d - 1
	Fn1657(m, 11, 16912874, s)
	a = m.M
	d = m.StepsLeft
	C = 1
	au = m.G1
	if au == C {
		D = s
		E = q
		F = t
		G = C
		goto b
	}
	goto q
r:
	m.G0 = c + 32
	m.StepsLeft = d
	return f
}
func Fn2002(m *base.Module, l0 int32, l1 int32) {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var j, P, Q, R, S, T, h, U, V, W, X, Y, b, k, t, u int32
	var v, Z, aa, ab, ac, ad, ae, af, w, ag, n, x, ah, y, l, z int32
	var A, B, C, D, ai, f, E, aj, ak, F, G, H, al, am, I, J int32
	var an, K, L, ao, c, d, o, e, ap, N, aq, ar, p, q, as, O int32
	var at, au, r, s, av, aw, ax, ay, az, aA, i, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	j = 0
	P = m.G1
	if P == 2 {
		goto b
	}
	b = l0
	k = l1
	t = j
	u = j
	v = j
c:
	Z = m.G1
	if Z == 2 {
		goto d
	}
	w = j
e:
	ag = m.G1
	if ag == 0 {
		goto f
	}
	c = k
	d = t
	o = u
	e = v
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	p = b
	q = o
i:
	as = m.G1
	O = 0
	if base.B2i32(as == O)|base.B2i32(w == O) != 0 {
		goto j
	}
a:
	au = m.G1
	if au == 0 {
		goto k
	}
l:
	m.StepsLeft = g
	return
b:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 20
	T = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(h)+8))
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b = U
	k = V
	t = W
	u = X
	v = Y
	goto c
m:
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = 0
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az + 4
	aA = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + 20
	m.StepsLeft = g
	return
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	w = af
	goto e
f:
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(n)
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	l = 16711935
	z = 8
	A = 24
	B = base.I32_rotr(y&l, z) | base.I32_rotr(y, A)&l + n
	C = base.I32_rotr(B&l, z) | base.I32_rotr(B, A)&l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	D = 3007000
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	ai = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ai + n
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	F = ak + E + 6014000
	G = E + aj + F + D
	H = F + G
	al = *(*int32)(unsafe.Add(a, uint32(b)+76))
	am = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = am + G + H
	J = H + al + I
	an = *(*int32)(unsafe.Add(a, uint32(b)+80))
	K = J + (an + I)
	L = J + C + K
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L + (k + K)
	aE = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+60))
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+76))
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = aJ
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b)+43)))
	c = b + 52
	d = f
	o = base.B2i32(ao == 2)
	e = ah
	goto g
h:
	if o != 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+60))
	p = N
	q = ar
	goto i
j:
	m.StepsLeft = g - 1
	m.T0[q].(func(*base.Module, int32))(m, p)
	a = m.M
	g = m.StepsLeft
	at = m.G1
	if at == 1 {
		goto m
	}
	goto a
k:
	aK = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aP
	r = 0
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = r
	s = -1
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+116)) = s
	goto l
}
func Fn2035(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, K, L, N, O, P, l, Q, R, S, e, b, y, T, U, V int32
	var W, X, Y, Z, g, aa, n, ab, z, ac, ad, ae, A, af, ag, ah int32
	var B, ai, aj, u, ak, d, h, al, am, C, an, o, ao, ap, aq, ar int32
	var as, at, au, p, av, D, aw, ax, ay, az, E, aA, q, r, aB, aC int32
	var s, aD, aE, aF, v, aG, aH, aI, aJ, aK, F, G, H, aL, aM, w int32
	var aN, aO, I, aP, i, j, k, aQ, aR, aS, aT, aU, aV, t, aW, aX int32
	var aY int32
	var aZ, f, J int64
	_, _ = aH, aJ
	x = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	e = l0
	b = l1
	f = l2
	y = x
d:
	T = m.G1
	if T == 2 {
		goto e
	}
	g = x
f:
	aa = m.G1
	if aa != 0 {
		goto g
	}
	n = base.B2i32(b == 0)
h:
	ab = m.G1
	if n|ab == 0 {
		goto i
	}
	ah = m.G1
	B = 0
	if base.B2i32(ah == B)|base.B2i32(g == B) != 0 {
		goto j
	}
	u = e
k:
	ak = m.G1
	if ak == 0 {
		goto l
	}
	d = u
	h = n
b:
	al = m.G1
	if base.B2i32(al == 0)|base.B2i32(g == 1) != 0 {
		goto m
	}
	o = h
n:
	ao = m.G1
	if ao == 0 {
		goto o
	}
	p = o
p:
	av = m.G1
	if p != 0 {
		goto q
	}
	D = 1
r:
	if D != 0 {
		goto s
	}
t:
	az = m.G1
	if az == 0 {
		goto u
	}
	q = d
	r = p
v:
	aB = m.G1
	if aB == 0 {
		goto w
	}
	s = q
x:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	v = s
z:
	aG = m.G1
	if aG == 0 {
		goto A
	}
	G = v
B:
	H = G
C:
	aL = m.G1
	if aL == 0 {
		goto D
	}
	w = H
E:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
G:
	I = r
H:
	aP = m.G1
	if aP == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 20
	P = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	aZ = *(*int64)(unsafe.Add(a, uint32(l)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l)+16))
	S = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = Q
	b = S
	f = aZ
	y = R
	goto d
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = k
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = j
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 20
	m.StepsLeft = c
	return 0
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	g = Z
	goto f
g:
	n = y
	goto h
i:
	z = *(*int32)(unsafe.Add(a, uint32(e)+380))
	ac = base.B2i32(uint32(z) <= uint32(b))
	if uint32(z) <= uint32(b) {
		d = e
		h = ac
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+372))
	if uint32(ad) <= uint32(b) {
		goto J
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+376))
	af = base.B2i32(uint32(b) < uint32(A))
	if uint32(b) < uint32(A) {
		d = e
		h = af
		goto b
	}
	J = int64(*(*uint16)(unsafe.Add(a, uint32(e)+334)))
	ag = base.B2i32(uint64(J) < uint64(f))
	if uint64(J) < uint64(f) {
		d = e
		h = ag
		goto b
	}
	m.StepsLeft = c
	return b
J:
	ae = base.B2i32(129 <= uint64(f))
	if 129 <= uint64(f) {
		d = e
		h = ae
		goto b
	}
	m.StepsLeft = c
	return b
j:
	m.StepsLeft = c - 1
	ai = Fn1683(m, e, f)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		i = e
		j = n
		k = 0
		goto a
	}
	u = ai
	goto k
l:
	m.StepsLeft = c
	return u
m:
	m.StepsLeft = c - 1
	am = Fn1684(m, d, b, f)
	a = m.M
	c = m.StepsLeft
	C = 1
	an = m.G1
	if an == C {
		i = d
		j = h
		k = C
		goto a
	}
	o = am
	goto n
o:
	if o != 0 {
		I = o
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+380))
	if uint32(ap) <= uint32(b) {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+372))
	if uint32(aq) <= uint32(b) {
		goto L
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+376))
	if !(uint32(b) < uint32(as)) {
		at = *(*int32)(unsafe.Add(a, uint32(d)+360))
		*(*int32)(unsafe.Add(a, uint32(b))) = at
		*(*int32)(unsafe.Add(a, uint32(d)+360)) = b
		m.StepsLeft = c
		return 0
	}
K:
	au = *(*int32)(unsafe.Add(a, uint32(d)+552))
	p = base.B2i32(au == 0)
	goto p
L:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+368))
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = b
	m.StepsLeft = c
	return 0
q:
	D = av
	goto r
s:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(g == 2) != 0 {
		goto M
	}
N:
	ay = m.G1
	if ay == 0 {
		goto O
	}
	goto t
M:
	m.StepsLeft = c - 1
	Fn1662(m, d, b)
	a = m.M
	c = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		i = d
		j = p
		k = 2
		goto a
	}
	goto N
O:
	m.StepsLeft = c
	return 0
u:
	E = 0
	aA = *(*int32)(unsafe.Add(a, _consts[21]))
	q = base.B2i32(aA == E)
	r = E
	goto v
w:
	if q != 0 {
		H = q
		goto C
	}
	aC = *(*int32)(unsafe.Add(a, _consts[29]))
	s = aC
	goto x
y:
	m.StepsLeft = c - 1
	aE = m.T0[s].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		i = s
		j = r
		k = 3
		goto a
	}
	v = aE
	goto z
A:
	aH = 18698216
	aI = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = aI - v
	aJ = 18698252
	aK = *(*int32)(unsafe.Add(a, _consts[31]))
	F = aK - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = F
	G = F
	goto B
D:
	aM = *(*int32)(unsafe.Add(a, _consts[33]))
	w = aM
	goto E
F:
	m.StepsLeft = c - 1
	m.T0[w].(func(*base.Module, int32))(m, b)
	a = m.M
	c = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		i = w
		j = r
		k = 4
		goto a
	}
	goto G
I:
	m.StepsLeft = c
	return I
}
func Fn2400(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Y, Z, aa, ab, ac, e, ad, ae, af, ag, ah, ai, d, c, n int32
	var o, p, C, aj, ak, al, am, an, ao, ap, q, aq, ar, r, as, D int32
	var at, au, i, av, s, aw, E, ax, t, u, v, ay, w, az, aA, aB int32
	var aC, aD, x, F, G, y, H, aE, I, z, aF, aG, J, K, aH, aI int32
	var k, aJ, aK, aL, aM, L, aN, N, A, l, aO, O, aP, aQ, P, Q int32
	var j, aR, R, g, aS, S, T, U, V, W, aT, aU, aV, aW, aX, aY int32
	var f, aZ, a0, a1 int32
	var a2, X, a3, B int64
	h = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	d = l0
	c = l1
	n = h
	o = h
	p = h
	C = h
	X = 0
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	q = h
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	r = C
	B = X
i:
	as = m.G1
	D = 0
	if base.B2i32(as == D)|base.B2i32(q == D) != 0 {
		goto j
	}
	i = o
k:
	av = m.G1
	if av == 0 {
		goto l
	}
	s = p
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	A = c
	l = n
o:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(q == 1) != 0 {
		goto p
	}
q:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
s:
	g = l
a:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 32
	ac = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a2 = *(*int64)(unsafe.Add(a, uint32(e)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = ad
	c = ai
	n = ae
	o = af
	p = ag
	C = ah
	X = a2
	goto e
b:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = W
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = r
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 32
	m.StepsLeft = b
	return 0
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	q = ap
	goto g
h:
	a3 = int64(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = ar
	B = a3 + 1
	goto i
j:
	m.StepsLeft = b - 1
	at = Fn1668(m, B)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		S = c
		T = n
		U = o
		V = p
		W = 0
		goto b
	}
	i = at
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	s = base.B2i32(i == 0)
	goto m
n:
	if s == 0 {
		goto u
	}
	k = 0
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	if aJ != 0 {
		g = k
		goto a
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+84)))
	if aK != 0 {
		g = k
		goto a
	}
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if 0 < aM {
		goto v
	}
w:
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(L)
	aN = *(*int32)(unsafe.Add(a, uint32(d)+328))
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = aN + 1
	N = *(*int32)(unsafe.Add(a, uint32(d)+288))
	if N == L {
		g = k
		goto a
	}
	A = N
	l = k
	goto o
u:
	E = 0
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	if ax != 0 {
		goto x
	}
	J = E
	K = i
y:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(J+K))) = uint8(aH)
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g = aI
	goto a
x:
	t = 8
	u = E
	v = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = int32(*(*int16)(unsafe.Add(a, uint32(v+ay))))
	if 0 <= w {
		goto A
	}
	if w == -1 {
		x = 68
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+t)))
	m.StepsLeft = b - 1
	aD = Fn2391(m, aC)
	a = m.M
	b = m.StepsLeft
	x = aD
c:
	F = base.I32_extend8_s(x)
	G = 65
	if G < F {
		goto B
	}
	y = G
C:
	H = 67
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if y < H {
		goto D
	}
	I = H
E:
	*(*uint8)(unsafe.Add(a, uint32(aE+u))) = uint8(I)
	z = u + 1
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+52)))
	if uint32(z) < uint32(aF) {
		t = t + 16
		u = z
		v = v + 2
		goto z
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	J = z
	K = aG
	goto y
A:
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+w*12)+5)))
	x = aA
	goto c
B:
	y = F
	goto C
D:
	I = y
	goto E
v:
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = 1
	goto w
p:
	m.StepsLeft = b - 1
	Fn1724(m, A, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	O = 1
	aP = m.G1
	if aP == O {
		S = A
		T = l
		U = i
		V = s
		W = O
		goto b
	}
	goto q
r:
	P = *(*int32)(unsafe.Add(a, uint32(d)+288))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 7
	Q = *(*int32)(unsafe.Add(a, uint32(P)+164))
	if Q == 0 {
		g = l
		goto a
	}
	j = Q
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 7
	aR = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = aR + 1
	R = *(*int32)(unsafe.Add(a, uint32(j)+164))
	if R != 0 {
		j = R
		goto F
	}
	goto s
t:
	m.StepsLeft = b
	return g
}
func Fn2511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aj, ak, al, am, an, c, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, g, p, k, q, B, O, P, Q, R, C, ay, az, aA, aB, aC int32
	var aD, aE, r, aF, aG, S, T, D, h, e, aH, U, aI, aJ, V, aK int32
	var s, t, aL, aM, W, aN, aO, aP, aQ, X, n, Y, o, i, Z, E int32
	var aa, aR, ab, l, F, aS, ac, u, v, aT, w, aU, ad, aV, aW, x int32
	var aX, aY, y, z, aZ, a0, a1, a2, ae, af, ag, A, a3, a4, ah, ai int32
	var j, a5, G, H, I, J, K, L, N, a6, a7, a8, a9, ba, bb, d int32
	var bc, bd, be int32
	f = 0
	aj = m.G1
	if aj == 2 {
		goto c
	}
	g = l0
	p = l1
	k = l2
	q = l3
	B = f
	O = f
	P = f
	Q = f
	R = f
	C = f
d:
	ay = m.G1
	if ay == 2 {
		goto e
	}
	r = f
f:
	aF = m.G1
	if aF == 0 {
		goto g
	}
	D = O
	h = P
	e = R
h:
	aH = m.G1
	if aH == 0 {
		goto i
	}
	s = D
	t = Q
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
l:
	aM = m.G1
	W = 0
	if base.B2i32(aM == W)|base.B2i32(r == W) != 0 {
		goto m
	}
n:
	aO = m.G1
	if aO == 0 {
		goto o
	}
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	X = p
	n = B
	Y = s
r:
	o = X
	i = Y
	Z = h
	E = t
	aa = C
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = m.G1
	if aR == 0 {
		goto t
	}
	l = Z
	F = aa
u:
	aS = m.G1
	if aS == 0 {
		goto v
	}
	u = E
	v = F
w:
	aT = m.G1
	if aT == 0 {
		goto x
	}
	w = o
y:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(r == 1) != 0 {
		goto z
	}
A:
	aW = m.G1
	if aW == 0 {
		goto B
	}
	x = w
C:
	aX = m.G1
	if aX == 0 {
		goto D
	}
	y = l
	z = u
E:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(r == 2) != 0 {
		goto F
	}
G:
	a1 = m.G1
	if a1 == 0 {
		goto H
	}
	ae = z
I:
	af = x
	ag = y
	A = ae
J:
	a3 = m.G1
	if a3 == 0 {
		goto K
	}
	ai = ag
L:
	j = ai
a:
	a5 = m.G1
	if a5 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 40
	an = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	au = *(*int32)(unsafe.Add(a, uint32(c)+24))
	av = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+36))
	g = ao
	p = ap
	k = aq
	q = ar
	B = ax
	O = as
	P = au
	Q = at
	R = av
	C = aw
	goto d
b:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = N
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = H
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 40
	m.StepsLeft = b
	return 0
e:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	r = aE
	goto f
g:
	aG = m.G0
	S = aG - 32
	m.G0 = S
	T = 0
	D = base.B2i32(k == T)
	h = T
	e = S
	goto h
i:
	if D != 0 {
		j = h
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(U)+83)))
	if aI != 0 {
		j = h
		goto a
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+242)))
	if 1 < uint32(aJ) {
		j = h
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = *(*int32)(unsafe.Add(a, uint32(U)+136))
	s = base.B2i32(V <= aK)
	t = V
	goto j
k:
	if s != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	goto l
m:
	m.StepsLeft = b - 1
	Fn1724(m, g, 16871759, e)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		G = p
		H = B
		I = s
		J = h
		K = t
		L = C
		N = 0
		goto b
	}
	goto n
o:
	j = 1
	goto a
q:
	if t <= 0 {
		j = h
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	X = k + 20
	n = aQ
	Y = 1
	goto r
t:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	l = ab
	F = base.B2i32(ab == 0)
	goto u
v:
	if F != 0 {
		af = o
		ag = l
		A = E
		goto J
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	u = base.B2i32(l <= ac)
	v = ac
	goto w
x:
	if u != 0 {
		x = o
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	w = e + 16
	goto y
z:
	m.StepsLeft = b - 1
	Fn1724(m, g, 16905709, w)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aV = m.G1
	if aV == ad {
		G = w
		H = n
		I = i
		J = l
		K = u
		L = v
		N = ad
		goto b
	}
	goto A
B:
	j = 1
	goto a
D:
	aY = *(*int32)(unsafe.Add(a, uint32(x-12)))
	y = l - 1
	z = aY
	goto E
F:
	m.StepsLeft = b - 1
	Fn2501(m, g, n, y, z, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		G = x
		H = n
		I = i
		J = y
		K = z
		L = v
		N = 2
		goto b
	}
	goto G
H:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	ae = a2
	goto I
K:
	a4 = base.B2i32(i < A)
	ah = 0
	if i < A {
		o = af + 16
		i = i + 1
		Z = ah
		E = A
		aa = a4
		goto s
	}
	ai = ah
	goto L
M:
	m.G0 = e + 32
	m.StepsLeft = b
	return j
}
func Fn2517(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aa, ab, ac, ad, ae, h, af, ag, ah, ai, aj, ak, g, x, F int32
	var G, H, I, al, am, an, ao, ap, aq, ar, i, as, at, J, c, y int32
	var au, K, e, z, L, N, av, aw, ax, O, q, r, ay, az, P, aA int32
	var s, d, f, aB, aC, aD, t, aE, u, aF, Q, aG, aH, R, aI, S int32
	var T, U, A, aJ, V, aK, B, aL, aM, aN, aO, v, aP, aQ, aR, W int32
	var aS, X, aT, C, aU, aV, aW, D, Y, E, aX, aY, w, aZ, a0, a1 int32
	var Z, a2, l, n, o, p, a3, a4, a5, a6, a7, a8, j, a9, ba, bb int32
	k = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	g = l0
	x = l1
	F = k
	G = k
	H = k
	I = k
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	i = k
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	c = G
	y = H
i:
	au = m.G1
	if y != 0 {
		goto j
	}
	K = 1
k:
	if K == 0 {
		goto a
	}
	e = x
	z = F
	L = y
	N = I
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = m.G1
	if av == 0 {
		goto m
	}
	q = L
	r = N
n:
	ay = m.G1
	if ay == 0 {
		goto o
	}
	s = z
	d = q
	f = r
p:
	aB = m.G1
	if aB == 0 {
		goto q
	}
	t = s
r:
	aE = m.G1
	if aE == 0 {
		goto s
	}
	u = t
t:
	aF = m.G1
	Q = 0
	if base.B2i32(aF == Q)|base.B2i32(i == Q) != 0 {
		goto u
	}
	R = u
v:
	aI = m.G1
	if aI == 0 {
		goto w
	}
	U = R
x:
	A = U
y:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(i == 1) != 0 {
		goto z
	}
A:
	B = A
c:
	aL = m.G1
	if aL == 0 {
		goto B
	}
	v = B
C:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(i == 2) != 0 {
		goto D
	}
	W = v
E:
	aS = m.G1
	if aS == 0 {
		goto F
	}
	C = W
G:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
I:
	aW = m.G1
	if aW == 0 {
		goto a
	}
	D = C
	Y = d
	E = f
J:
	aX = m.G1
	if aX == 0 {
		goto K
	}
	w = Y
L:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	a1 = m.G1
	if a1 == 0 {
		goto O
	}
a:
	a2 = m.G1
	if a2 == 0 {
		goto P
	}
Q:
	m.StepsLeft = b
	return
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 24
	ae = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = af
	x = ak
	F = ag
	G = ah
	H = ai
	I = aj
	goto e
b:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = p
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = o
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 24
	m.StepsLeft = b
	return
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	i = ar
	goto g
h:
	at = m.G0
	J = at - 32
	m.G0 = J
	c = J
	y = base.B2i32(x == 0)
	goto i
j:
	K = au
	goto k
m:
	aw = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aw&ax != 0 {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	q = O
	r = base.B2i32(O == 44)
	goto n
o:
	if r != 0 {
		D = z
		Y = q
		E = r
		goto J
	}
	if q != 54 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	s = base.B2i32(aA != 168)
	d = az
	f = P
	goto p
q:
	if s != 0 {
		B = s
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1160
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1161
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aC
	aD = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(aD)
	t = base.B2i32(d == 0)
	goto r
s:
	if t != 0 {
		A = t
		goto y
	}
	u = c + 4
	goto t
u:
	m.StepsLeft = b - 1
	aG = Fn1843(m, u, d)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		l = u
		n = d
		o = f
		p = 0
		goto b
	}
	R = aG
	goto v
w:
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	T = base.B2i32(S == 0)
	if S == 0 {
		B = T
		goto c
	}
	U = T
	goto x
z:
	m.StepsLeft = b - 1
	Fn2549(m, g, f, d, e)
	a = m.M
	b = m.StepsLeft
	V = 1
	aK = m.G1
	if aK == V {
		l = A
		n = d
		o = f
		p = V
		goto b
	}
	goto A
B:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aM != 168 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1160
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1161
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	aO = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(aO)
	v = c + 4
	goto C
D:
	m.StepsLeft = b - 1
	aQ = Fn1843(m, v, f)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		l = v
		n = d
		o = f
		p = 2
		goto b
	}
	W = aQ
	goto E
F:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(c)+24)))
	aT = base.B2i32(X == 0)
	if X == 0 {
		goto a
	}
	C = aT
	goto G
H:
	m.StepsLeft = b - 1
	Fn2549(m, g, d, f, e)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		l = C
		n = d
		o = f
		p = 3
		goto b
	}
	goto I
K:
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	w = aY
	goto L
M:
	m.StepsLeft = b - 1
	Fn2517(m, g, w)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		l = D
		n = w
		o = E
		p = 4
		goto b
	}
	goto N
O:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if Z != 0 {
		e = Z
		z = D
		L = w
		N = E
		goto l
	}
	goto a
P:
	m.G0 = c + 32
	goto Q
}
func Fn2685(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aa, ab, ac, ad, ae, l, af, ag, ah, ai, d, I, n, J, aj int32
	var ak, al, am, an, ao, ap, r, aq, K, L, o, e, N, ar, O, P int32
	var as, at, au, Q, R, av, aw, S, h, ax, f, s, ay, az, T, p int32
	var aA, aB, aC, aD, aE, t, w, aF, x, aG, aH, U, aI, y, V, aJ int32
	var aK, z, c, aL, W, i, aM, j, k, A, X, aN, Y, aO, B, C int32
	var D, E, aP, aQ, aR, aS, aT, aU, q, aV, aW, aX int32
	var aY, F, aZ, Z, a0, g, u, G int64
	var H float64
	_ = aD
	v = 0
	aa = m.G1
	if aa == 2 {
		goto f
	}
	d = l0
	I = l1
	n = l2
	J = v
	F = 0
g:
	aj = m.G1
	if aj == 2 {
		goto h
	}
	r = v
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	o = I
	e = J
	N = v
k:
	ar = m.G1
	if ar == 0 {
		goto l
	}
m:
	au = m.G1
	Q = 0
	if base.B2i32(au == Q)|base.B2i32(r == Q) != 0 {
		goto n
	}
	S = o
o:
	h = S
c:
	ax = m.G1
	if ax == 0 {
		goto p
	}
	t = n
	w = e
	u = F
q:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(r == 1) != 0 {
		goto r
	}
	U = h
s:
	aI = m.G1
	if aI == 0 {
		goto t
	}
	z = U
	c = t
u:
	aL = m.G1
	if aL == 0 {
		goto v
	}
	A = z
	X = c
w:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(r == 2) != 0 {
		goto x
	}
d:
	m.StepsLeft = b
	return
f:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 24
	ae = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	ag = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aY = *(*int64)(unsafe.Add(a, uint32(l)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = af
	I = ai
	n = ag
	J = ah
	F = aY
	goto g
e:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = E
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = D
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = G
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 24
	m.StepsLeft = b
	return
h:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	r = ap
	goto i
j:
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	L = 0
	o = L
	e = K
	N = base.B2i32(K == L)
	goto k
l:
	if N != 0 {
		h = o
		goto c
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(e)+16)))
	P = 514
	if O&P != P {
		goto y
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e)+18)))
	if as == 1 {
		at = *(*int32)(unsafe.Add(a, uint32(e)+8))
		h = at
		goto c
	}
y:
	if O&1 != 0 {
		h = o
		goto c
	}
	goto m
n:
	R = 1
	m.StepsLeft = b - 1
	av = Fn1676(m, e, R)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == R {
		B = o
		C = n
		D = e
		G = F
		E = 0
		goto e
	}
	S = av
	goto o
p:
	f = *(*int32)(unsafe.Add(a, uint32(n)+4))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(f)+16)))
	if s&36 != 0 {
		goto z
	}
	if s&8 != 0 {
		goto A
	}
	Z = 0
	if s&18 == 0 {
		g = Z
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ay == 0 {
		g = Z
		goto a
	}
	az = m.G0
	T = 16
	p = az - T
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	aA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	m.StepsLeft = b - 1
	aD = Fn1837(m, aA, p+8, aB, aC)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	m.G0 = p + T
	g = a0
a:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 1
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	t = aE
	w = s
	u = g
	goto q
z:
	aZ = *(*int64)(unsafe.Add(a, uint32(f)))
	g = aZ
	goto a
A:
	H = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(H, float64(-9.223372036854775e+18)) != 0 {
		goto B
	}
	if base.F64_gt(H, float64(9.223372036854775e+18)) != 0 {
		goto C
	}
	g = base.I64_trunc_sat_f64_s(H)
	goto a
B:
	g = int64(-9223372036854775807 - 1)
	goto a
C:
	g = 9223372036854775807
	goto a
r:
	x = 1
	m.StepsLeft = b - 1
	aG = Fn1728(m, t, h, -1, x, -1)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == x {
		B = h
		C = t
		D = w
		G = u
		E = x
		goto e
	}
	U = aG
	goto s
t:
	y = base.I32_wrap_i64(u)
	if y != 0 {
		goto D
	}
	V = -1
E:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = V
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+16)))
	z = base.B2i32(aK&1 == 0)
	c = y
	goto u
D:
	V = y
	goto E
v:
	if z != 0 {
		goto d
	}
	switch c - 100 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	if c == 516 {
		j = 16926176
		k = c
		goto b
	}
	W = 16824154
	i = c & 255
	if 28 < uint32(i) {
		j = W
		k = i
		goto b
	}
	if int32(1)<<(uint(i)%32)&21037060 != 0 {
		j = W
		k = i
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[41])))
	j = aM
	k = i
b:
	A = j
	X = k
	goto w
G:
	j = 16881333
	k = c
	goto b
F:
	j = 16881311
	k = c
	goto b
x:
	Y = 1
	m.StepsLeft = b - 1
	Fn1799(m, d, A, -1, Y, 0)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == Y {
		B = A
		C = X
		D = w
		G = u
		E = 2
		goto e
	}
	goto d
	goto d
}
func Fn2740(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, as, at, au, av, aw, n, ax, ay, az, aA, aB, o, g, e, U int32
	var V, aC, aD, aE, aF, aG, aH, aI, h, aJ, aK, z, aL, c, A, aM int32
	var W, X, aN, aO, B, aP, i, aQ, Y, C, aR, D, Z, aa, f, j int32
	var k, aS, aT, aU, aV, O, aW, aX, ab, p, aY, E, q, r, aZ, d int32
	var ac, ad, a0, a1, F, a2, G, a3, ae, H, a4, P, l, af, ag, ah int32
	var ai, Q, aj, ak, al, R, am, an, a5, s, ao, ap, I, J, S, a6 int32
	var K, a7, a8, a9, aq, ba, L, bb, ar, bc, bd, be, T, bf, bg, bh int32
	var t, u, v, w, x, bi, bj, bk, bl, bm, bn, y, bo, bp, bq int32
	N = 0
	as = m.G1
	if as == 2 {
		goto f
	}
	o = l0
	g = l1
	e = l2
	U = N
	V = N
g:
	aC = m.G1
	if aC == 2 {
		goto h
	}
	h = N
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	c = U
	A = V
k:
	aM = m.G1
	W = 0
	if base.B2i32(aM == W)|base.B2i32(h == W) != 0 {
		goto l
	}
	B = A
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	i = B
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	C = o
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	f = C
	j = g
	k = e
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
u:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	ab = f
w:
	p = ab
x:
	aY = m.G1
	if aY == 0 {
		goto y
	}
z:
	E = p
	q = j
	r = k
d:
	aZ = m.G1
	if aZ == 0 {
		goto A
	}
	d = E
	ac = q
	ad = r
B:
	a0 = m.G1
	if a0 != 0 {
		goto C
	}
	if d&3 == 0 {
		l = d
		goto b
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if a1 == 0 {
		goto D
	}
	F = d + 1
	if F&3 == 0 {
		l = F
		goto b
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if a2 == 0 {
		s = F
		goto c
	}
	G = d + 2
	if G&3 == 0 {
		l = G
		goto b
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if a3 == 0 {
		s = G
		goto c
	}
	ae = 3
	H = d + ae
	if H&ae == 0 {
		l = H
		goto b
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if a4 == 0 {
		s = H
		goto c
	}
	P = d + 4
	if P&3 != 0 {
		s = P
		goto c
	}
	l = P
b:
	af = l - 5
	ag = l - 4
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 4
	ai = af + ah
	Q = ag + ah
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	ak = -2139062144
	if (16843008-aj|aj)&ak == ak {
		af = ai
		ag = Q
		goto E
	}
	al = ai
	R = Q
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 1
	an = al + am
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if a5 != 0 {
		al = an
		R = R + am
		goto F
	}
	s = an
c:
	ao = s - d
G:
	ap = ao
H:
	I = ac
	J = ad
	S = ap
I:
	a6 = m.G1
	if a6 == 0 {
		goto J
	}
	K = S
K:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	aq = K
M:
	ba = m.G1
	if ba != 0 {
		goto N
	}
	L = c + 32
O:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(h == 3) != 0 {
		goto P
	}
Q:
	bd = m.G1
	if bd == 0 {
		goto R
	}
	T = L
S:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
e:
	bh = m.G1
	if bh == 0 {
		goto U
	}
V:
	m.StepsLeft = b
	return
f:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+8))
	az = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	o = ax
	g = aB
	e = ay
	U = az
	V = aA
	goto g
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = x
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(y))) = t
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = w
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 20
	m.StepsLeft = b
	return
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	h = aI
	goto i
j:
	aK = m.G0
	z = aK - 160
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(z)+20)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	c = z
	A = aL
	goto k
l:
	X = 0
	m.StepsLeft = b - 1
	aN = Fn2728(m, o, A, X)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		t = o
		u = g
		v = e
		w = A
		x = X
		goto a
	}
	B = aN
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	i = base.B2i32(B == 0)
	goto o
p:
	if i != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 100
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 58
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 32
	C = base.B2i32(g == Y)
	goto q
r:
	if C != 0 {
		E = C
		q = g
		r = e
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D == 0 {
		E = D
		q = g
		r = e
		goto d
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(D)+16)))
	aa = 514
	f = D
	j = base.B2i32(Z&aa != aa)
	k = Z
	goto s
t:
	if j != 0 {
		goto W
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+18)))
	if aT == 1 {
		aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
		p = aU
		goto x
	}
W:
	if k&1 != 0 {
		E = f
		q = j
		r = k
		goto d
	}
	goto u
v:
	O = 1
	m.StepsLeft = b - 1
	aW = Fn1676(m, f, O)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == O {
		t = f
		u = j
		v = k
		w = i
		x = O
		goto a
	}
	ab = aW
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	if p != 0 {
		d = p
		ac = j
		ad = k
		goto B
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 16993166
	I = q
	J = r
	S = 4
	goto I
C:
	ap = d
	goto H
D:
	ao = 0
	goto G
J:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = S
	K = c + 12
	goto K
L:
	m.StepsLeft = b - 1
	a8 = Fn2741(m, K, 0)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		t = K
		u = I
		v = J
		w = i
		x = 2
		goto a
	}
	aq = a8
	goto M
N:
	L = aq
	goto O
P:
	ar = 0
	m.StepsLeft = b - 1
	Fn2215(m, L, ar, ar)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		t = L
		u = I
		v = J
		w = i
		x = 3
		goto a
	}
	goto Q
R:
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = be
	goto S
T:
	m.StepsLeft = b - 1
	Fn2221(m, T)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		t = T
		u = I
		v = J
		w = i
		x = 4
		goto a
	}
	goto e
U:
	m.G0 = c + 160
	goto V
}
func Fn3032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bN, bO, bP, bQ, bR, z, bS, bT, bU, bV, aD, A, d, q, bW, bX int32
	var bY, bZ, b0, b1, b2, e, b3, b4, aE, c, b5, aF, aG, b6, b7, b8 int32
	var b9, ca, aH, cb, cc, f, aI, cd, ce, cf, cg, ch, ci, cj, aJ, ck int32
	var cl, ac, cm, cn, ad, co, aK, aL, cp, cq, aM, aN, cr, cs, ct, cu int32
	var cv, cw, cx, aO, cy, cz, cA, aP, cB, B, cC, cD, aQ, cE, cF, cG int32
	var cH, cI, aR, cJ, cK, g, aS, cL, cM, cN, cO, cP, cQ, cR, aT, cS int32
	var cT, ae, cU, cV, af, cW, aU, aV, cX, cY, aW, aX, cZ, c0, c1, c2 int32
	var c3, c4, c5, aY, c6, c7, c8, aZ, a0, c9, p, da, C, db, D, dc int32
	var dd, de, df, dg, ag, dh, di, dj, r, a1, a2, dk, dl, dm, dn, do int32
	var dp, dq, s, dr, ds, a3, a4, h, a5, t, dt, du, dv, a6, dw, dx int32
	var ah, dy, E, dz, u, dA, dB, a7, dC, F, dD, a8, dE, G, dF, dG int32
	var dH, ai, dI, aj, dJ, dK, dL, H, I, J, dM, dN, dO, dP, dQ, dR int32
	var ak, dS, dT, dU, a9, dV, i, dW, ba, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, K, d6, d7, d8, d9, ea, eb, ec, ed, bb, bc, ee, ef, bd int32
	var eg, eh, ei, ej, ek, el, be, em, en, eo, ep, eq, bf, er, bg, L int32
	var es, N, et, bh, O, eu, al, ev, ew, ex, ey, ez, am, eA, eB, eC int32
	var P, bi, bj, eD, eE, eF, eG, eH, eI, eJ, bk, eK, bl, Q, j, eL int32
	var bm, an, ao, ap, eM, bn, eN, eO, R, eP, eQ, bo, bp, bq, eR, br int32
	var eS, bs, eT, eU, eV, eW, eX, eY, aq, eZ, e0, e1, bt, e2, ar, e3 int32
	var S, e4, bu, bv, as, v, e5, w, e6, bw, e7, e8, e9, fa, fb, T int32
	var fc, fd, fe, ff, U, at, au, av, fg, fh, fi, fj, fk, fl, fm, fn int32
	var bx, by, fo, fp, bz, fq, fr, fs, ft, fu, fv, fw, V, fx, fy, fz int32
	var bA, fA, x, fB, fC, W, fD, fE, fF, fG, fH, X, fI, fJ, fK, fL int32
	var Y, aw, ax, ay, fM, fN, fO, fP, fQ, fR, fS, az, fT, fU, Z, fV int32
	var bB, bC, fW, fX, y, fY, fZ, f0, f1, aA, aB, aC, f2, f3, bD, f4 int32
	var bE, f5, bF, bG, bH, bI, bJ, f6, f7, f8, f9, ga, gb, aa, gc, gd int32
	var ge, bK, gf, bL, gg, bM, gh, k, l, n, o, gi, gj, gk, gl, gm int32
	var gn, ab, gp, gq, gr int32
	bN = m.G1
	if bN == 2 {
		goto n
	}
	aD = l0
	A = l1
	d = l2
	q = l3
o:
	bW = m.G1
	if bW == 2 {
		goto p
	}
	e = 0
q:
	b3 = m.G1
	if b3 == 0 {
		goto r
	}
	c = aD
s:
	b5 = m.G1
	aF = 0
	if base.B2i32(b5 == aF)|base.B2i32(e == aF) != 0 {
		goto t
	}
	B = A
u:
	cC = m.G1
	if cC == 0 {
		goto v
	}
w:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	p = B
y:
	da = m.G1
	if da == 0 {
		goto z
	}
	C = q
A:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	i = C
C:
	dW = m.G1
	if dW != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	ba = base.B2i32(d&1 == 0)
E:
	dX = m.G1
	if ba|dX != 0 {
		goto F
	}
	L = d >> 1
G:
	es = m.G1
	if es == 0 {
		goto H
	}
	N = p
I:
	et = m.G1
	if et == 0 {
		goto J
	}
	O = N
K:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	ar = O
M:
	e3 = m.G1
	if e3 != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ar
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if S == 2 {
		as = S
		v = 0
		goto c
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	bu = S
	bv = e4
O:
	as = bu
	v = bv
c:
	e5 = m.G1
	if e5 == 0 {
		goto P
	}
	w = as
Q:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(e == 5) != 0 {
		goto R
	}
	x = v
S:
	fB = m.G1
	if fB|x == 0 {
		goto T
	}
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
	bL = w
V:
	gg = m.G1
	if gg == 0 {
		goto W
	}
X:
	bM = bL
Y:
	gh = m.G1
	if gh == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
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
	aD = bS
	A = bT
	d = bU
	q = bV
	goto o
a:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = o
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = c
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = n
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 16
	m.StepsLeft = b
	return 0
p:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	e = b2
	goto q
r:
	b4 = m.G0
	aE = b4 - 32
	m.G0 = aE
	c = aE
	goto s
t:
	aG = 0
	b6 = m.G1
	if b6 == 2 {
		goto aa
	}
	f = A
	aI = aG
ab:
	cd = m.G1
	if cd == 2 {
		goto ac
	}
	aJ = aG
ad:
	ck = m.G1
	if ck == 0 {
		goto ae
	}
	ac = aI
af:
	cm = m.G1
	if cm == 0 {
		goto ag
	}
	ad = ac
ah:
	co = m.G1
	aK = 0
	if base.B2i32(co == aK)|base.B2i32(aJ == aK) != 0 {
		goto ai
	}
	aM = f
aj:
	aN = aM
ak:
	cr = m.G1
	if cr == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cB = m.G1
	if cB == 1 {
		k = A
		l = d
		n = q
		o = 0
		goto a
	}
	B = aP
	goto u
aa:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aH)))
	cc = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	f = cb
	aI = cc
	goto ab
am:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = f
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = ad
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 8
	aP = 0
	goto d
ac:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aJ = cj
	goto ad
ae:
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = base.B2i32(cl&18432 == 2048)
	goto af
ag:
	if ac != 0 {
		aN = f
		goto ak
	}
	m.StepsLeft = b - 1
	cn = Fn6056(m, f)
	a = m.M
	b = m.StepsLeft
	ad = cn
	goto ah
ai:
	aL = 1
	m.StepsLeft = b - 1
	cp = Fn7531(m, ad, f, aL)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == aL {
		goto am
	}
	aM = cp
	goto aj
al:
	aP = aN
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	goto w
x:
	aQ = 0
	cE = m.G1
	if cE == 2 {
		goto an
	}
	g = q
	aS = aQ
ao:
	cL = m.G1
	if cL == 2 {
		goto ap
	}
	aT = aQ
aq:
	cS = m.G1
	if cS == 0 {
		goto ar
	}
	ae = aS
as:
	cU = m.G1
	if cU == 0 {
		goto at
	}
	af = ae
au:
	cW = m.G1
	aU = 0
	if base.B2i32(cW == aU)|base.B2i32(aT == aU) != 0 {
		goto av
	}
	aW = g
aw:
	aX = aW
ax:
	cZ = m.G1
	if cZ == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a0 = 1
	c9 = m.G1
	if c9 == a0 {
		k = B
		l = d
		n = q
		o = a0
		goto a
	}
	p = aZ
	goto y
an:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 8
	cI = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aR)))
	cK = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	g = cJ
	aS = cK
	goto ao
az:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = g
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = af
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 8
	aZ = 0
	goto e
ap:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aT = cR
	goto aq
ar:
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = base.B2i32(cT&18432 == 2048)
	goto as
at:
	if ae != 0 {
		aX = g
		goto ax
	}
	m.StepsLeft = b - 1
	cV = Fn6056(m, g)
	a = m.M
	b = m.StepsLeft
	af = cV
	goto au
av:
	aV = 1
	m.StepsLeft = b - 1
	cX = Fn7531(m, af, g, aV)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == aV {
		goto az
	}
	aW = cX
	goto aw
ay:
	aZ = aX
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	C = c + 28
	goto A
B:
	D = 0
	dc = m.G1
	if dc == 2 {
		goto aA
	}
	r = C
	a1 = D
	a2 = D
aB:
	dk = m.G1
	if dk == 2 {
		goto aC
	}
	s = D
aD:
	dr = m.G1
	if dr == 0 {
		goto aE
	}
	h = a1
	a5 = D
	t = a2
aF:
	dt = m.G1
	if dt == 0 {
		goto aG
	}
aH:
	dv = m.G1
	a6 = 0
	if base.B2i32(dv == a6)|base.B2i32(s == a6) != 0 {
		goto aI
	}
	ah = h
aJ:
	dy = m.G1
	if dy == 0 {
		goto aK
	}
aL:
	E = ah
aM:
	dz = m.G1
	if dz != 0 {
		goto aN
	}
	u = t + 12
aO:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(s == 1) != 0 {
		goto aP
	}
	F = E
aQ:
	dD = m.G1
	if dD == 0 {
		goto aR
	}
	G = F
aS:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(s == 2) != 0 {
		goto aT
	}
aU:
	dH = m.G1
	if dH == 0 {
		goto aV
	}
	ai = G
aW:
	dI = m.G1
	if dI == 0 {
		goto aX
	}
	aj = ai
aY:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(s == 3) != 0 {
		goto aZ
	}
a0:
	dL = m.G1
	if dL == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dV = m.G1
	if dV == 1 {
		k = p
		l = d
		n = C
		o = 2
		goto a
	}
	i = a9
	goto C
aA:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 12
	dg = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dg)))
	dh = *(*int32)(unsafe.Add(a, uint32(ag)))
	di = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	r = dh
	a1 = di
	a2 = dj
	goto aB
b:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = J
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = H
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = t
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 12
	a9 = 0
	goto f
aC:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	s = dq
	goto aD
aE:
	ds = m.G0
	a3 = ds - 16
	m.G0 = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	h = a4
	a5 = base.B2i32(a4 == 0)
	t = a3
	goto aF
aG:
	if a5 != 0 {
		goto g
	}
	if h&3 != 0 {
		goto g
	}
	du = *(*int32)(unsafe.Add(a, uint32(h)))
	if du&31 == 5 {
		E = h
		goto aM
	}
g:
	goto aH
aI:
	m.StepsLeft = b - 1
	dw = Fn6093(m, h, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		H = r
		I = h
		J = 0
		goto b
	}
	ah = dw
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(r))) = ah
	goto aL
aN:
	u = r
	goto aO
aP:
	m.StepsLeft = b - 1
	dB = Fn7613(m, E, u)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dC = m.G1
	if dC == a7 {
		H = u
		I = E
		J = a7
		goto b
	}
	F = dB
	goto aQ
aR:
	if F != 0 {
		ai = F
		goto aW
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[7]))
	dE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if dE != 0 {
		aj = a8
		goto aY
	}
	G = a8
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn3992(m, G, 16867886, 0)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		H = u
		I = G
		J = 2
		goto b
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.G0 = t + 16
	a9 = ai
	goto f
aZ:
	m.StepsLeft = b - 1
	Fn3992(m, aj, 16831842, 0)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		H = u
		I = aj
		J = 3
		goto b
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ba = i
	goto E
F:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(e == 3) != 0 {
		goto a2
	}
	bg = d
a3:
	L = bg
	goto G
a2:
	dZ = m.G1
	if dZ == 2 {
		goto a4
	}
	K = d
a5:
	d6 = m.G1
	d7 = m.G1
	if d7 == 2 {
		goto a6
	}
	bb = 0
a7:
	if base.B2i32(d6 == 0)|base.B2i32(bb == 0) != 0 {
		goto a8
	}
	bd = K
a9:
	eg = m.G1
	if eg == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	er = m.G1
	if er == 1 {
		k = p
		l = d
		n = i
		o = 3
		goto a
	}
	bg = bf
	goto a3
a4:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	K = d5
	goto a5
bb:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bc
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + be
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = K
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + be
	bf = 0
	goto h
a6:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bb = ed
	goto a7
a8:
	bc = 0
	m.StepsLeft = b - 1
	ee = Fn5925(m, K, bc)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto bb
	}
	bd = ee
	goto a9
ba:
	bf = bd
	goto h
H:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	N = base.B2i32(p != 2)
	goto I
J:
	if N != 0 {
		O = c + 24
		goto K
	}
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bh
	as = N
	v = bh
	goto c
L:
	al = 0
	ev = m.G1
	if ev == 2 {
		goto bc
	}
	P = O
	bi = al
	bj = al
bd:
	eD = m.G1
	if eD == 2 {
		goto be
	}
	bk = al
bf:
	eK = m.G1
	if eK == 0 {
		goto bg
	}
	Q = bi
	j = bj
bh:
	eL = m.G1
	if eL == 0 {
		goto bi
	}
	ap = Q
bj:
	eM = m.G1
	bn = 0
	if base.B2i32(eM == bn)|base.B2i32(bk == bn) != 0 {
		goto bk
	}
	R = j
bl:
	eP = m.G1
	if eP == 0 {
		goto bm
	}
	bo = ap
bn:
	bp = bo
	bq = R
bo:
	eR = m.G1
	if eR == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e2 = m.G1
	if e2 == 1 {
		k = O
		l = L
		n = i
		o = 4
		goto a
	}
	ar = bt
	goto M
bc:
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey - 12
	ez = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(ez)))
	eA = *(*int32)(unsafe.Add(a, uint32(am)))
	eB = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(am)+8))
	P = eA
	bi = eC
	bj = eB
	goto bd
bq:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = P
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 12
	bt = 0
	goto i
be:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bk = eJ
	goto bf
bg:
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = base.B2i32(bl == 0)
	j = bl
	goto bh
bi:
	if Q != 0 {
		ao = Q
		goto j
	}
	bm = j & 3
	if bm != 0 {
		ao = bm
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if an&31 == 5 {
		bp = an
		bq = j
		goto bo
	}
	ao = an
j:
	ap = ao
	goto bj
bk:
	m.StepsLeft = b - 1
	eN = Fn6093(m, j, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bq
	}
	R = eN
	goto bl
bm:
	*(*int32)(unsafe.Add(a, uint32(P))) = R
	eQ = *(*int32)(unsafe.Add(a, uint32(R)))
	bo = eQ
	goto bn
bp:
	br = bq + 16
	if bp&8192 != 0 {
		goto br
	}
	bs = br
bs:
	bt = bs
	goto i
br:
	eS = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = eS
	goto bs
N:
	bu = ar
	bv = L
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	w = c + 8
	goto Q
R:
	bw = 0
	e7 = m.G1
	if e7 == 2 {
		goto bt
	}
	U = 1624
	at = w
	au = bw
	av = bw
bu:
	fg = m.G1
	fh = m.G1
	if fh == 2 {
		goto bv
	}
	bx = 0
bw:
	if base.B2i32(fg == 0)|base.B2i32(bx == 0) != 0 {
		goto bx
	}
	bz = U
by:
	fq = m.G1
	if fq == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fA = m.G1
	if fA == 1 {
		k = w
		l = v
		n = i
		o = 5
		goto a
	}
	x = bA
	goto S
bt:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 16
	fb = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(T)))
	fd = *(*int32)(unsafe.Add(a, uint32(T)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(T)+12))
	U = fc
	at = fd
	au = fe
	av = ff
	goto bu
bA:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = by
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(V))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = av
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 16
	bA = 0
	goto k
bv:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bx = fn
	goto bw
bx:
	by = 0
	m.StepsLeft = b - 1
	fo = Fn8091(m, U, at, au, av, by)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto bA
	}
	bz = fo
	goto by
bz:
	bA = bz
	goto k
T:
	bM = 2
	goto Y
U:
	W = 0
	fD = m.G1
	if fD == 2 {
		goto bB
	}
	Y = x
	aw = W
	ax = W
	ay = W
bC:
	fM = m.G1
	if fM == 2 {
		goto bD
	}
	az = W
bE:
	fT = m.G1
	if fT == 0 {
		goto bF
	}
	Z = Y
bG:
	fV = m.G1
	bB = 0
	if base.B2i32(fV == bB)|base.B2i32(az == bB) != 0 {
		goto bH
	}
bI:
	fX = m.G1
	if fX == 0 {
		goto bJ
	}
	y = Z
bK:
	fY = m.G1
	if fY == 0 {
		goto bL
	}
	aA = aw
	aB = ax
	aC = ay
bM:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(az == 1) != 0 {
		goto bN
	}
	bE = y
bO:
	f5 = m.G1
	if f5 == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gf = m.G1
	if gf == 1 {
		k = w
		l = x
		n = i
		o = 6
		goto a
	}
	bL = bK
	goto V
bB:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 16
	fH = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(X)))
	fJ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(X)+12))
	Y = fI
	aw = fL
	ax = fJ
	ay = fK
	goto bC
m:
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = bJ
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 4
	gb = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bF
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = bG
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge + 16
	bK = 0
	goto l
bD:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	az = fS
	goto bE
bF:
	if Y != 0 {
		y = Y
		goto bK
	}
	fU = *(*int32)(unsafe.Add(a, _consts[7]))
	Z = fU
	goto bG
bH:
	bC = 0
	m.StepsLeft = b - 1
	Fn3992(m, Z, 16845264, bC)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		bF = Z
		bG = aw
		bH = ax
		bI = ay
		bJ = bC
		goto m
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	fZ = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	f0 = Fn9839(m, y)
	a = m.M
	b = m.StepsLeft
	f1 = *(*int32)(unsafe.Add(a, _consts[11]))
	aA = f0
	aB = f1
	aC = fZ
	goto bM
bN:
	m.StepsLeft = b - 1
	f3 = Fn7526(m, aC, y, aA, aB)
	a = m.M
	b = m.StepsLeft
	bD = 1
	f4 = m.G1
	if f4 == bD {
		bF = y
		bG = aA
		bH = aB
		bI = aC
		bJ = bD
		goto m
	}
	bE = f3
	goto bO
bP:
	bK = bE
	goto l
W:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 24
	m.StepsLeft = b - 1
	Fn9848(m, x)
	a = m.M
	b = m.StepsLeft
	goto X
Z:
	m.G0 = c + 32
	m.StepsLeft = b
	return bM
}
func Fn3095(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, U, V, W, X, Y, n, Z, aa, ab, ac, b, d, F, G, ad int32
	var ae, af, ag, ah, ai, aj, f, ak, v, al, H, e, o, w, am, an int32
	var I, J, ao, K, ap, aq, ar, L, g, as, N, at, x, O, au, av int32
	var P, aw, ax, y, Q, p, q, ay, R, az, S, aA, aB, z, A, aC int32
	var aD, r, aE, aF, aG, T, B, C, aH, aI, s, aJ, aK, aL, t, D int32
	var E, aM, aN, aO, h, i, j, k, aP, aQ, aR, aS, aT, aU, u, aV int32
	var aW, aX int32
	l = 0
	U = m.G1
	if U == 2 {
		goto d
	}
	b = l0
	d = l1
	F = l
	G = l
e:
	ad = m.G1
	if ad == 2 {
		goto f
	}
	f = l
g:
	ak = m.G1
	if ak == 0 {
		goto h
	}
	e = F
	o = G
	w = l
i:
	am = m.G1
	an = m.G1
	if an != 0 {
		goto j
	}
	if w != 0 {
		z = d
		A = e
		goto k
	}
	if 536870911-o <= d {
		T = b
		B = d
		C = e
		goto l
	}
	if b == 0 {
		t = b
		D = d
		E = e
		goto b
	}
	if e&2048|b&3 != 0 {
		t = b
		D = d
		E = e
		goto b
	}
	I = base.B2i32(e&16415 != 16389)
m:
	if I != 0 {
		goto n
	}
	J = 1
o:
	if J != 0 {
		goto p
	}
	g = e
q:
	as = m.G1
	if as == 0 {
		goto r
	}
	p = d
	q = g
s:
	ay = m.G1
	if q != 0 {
		goto t
	}
	R = 1
u:
	if R != 0 {
		goto v
	}
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	z = p
	A = q
k:
	aC = m.G1
	if aC == 0 {
		goto y
	}
	r = b
z:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
B:
	aG = m.G1
	if aG == 0 {
		goto C
	}
	T = r
	B = z
	C = A
l:
	aH = m.G1
	if aH == 0 {
		goto D
	}
	s = T
E:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	aL = m.G1
	if aL == 0 {
		goto H
	}
	t = s
	D = B
	E = C
b:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
J:
	aO = m.G1
	if aO == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 16
	Y = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b = Z
	d = aa
	F = ab
	G = ac
	goto e
a:
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = k
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 4
	aU = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = o
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 16
	m.StepsLeft = c
	return 0
f:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 4
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	f = aj
	goto g
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v&8192 != 0 {
		goto L
	}
	al = *(*int32)(unsafe.Add(a, uint32(b+12)))
	H = al
M:
	e = v
	o = H
	w = base.B2i32(d < 0)
	goto i
L:
	H = int32(uint32(v)>>15) & 127
	goto M
j:
	I = w
	goto m
n:
	J = am
	goto o
p:
	ao = m.G1
	K = 0
	if base.B2i32(ao == K)|base.B2i32(f == K) != 0 {
		goto N
	}
O:
	aq = m.G1
	if aq != 0 {
		goto P
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)))
	L = ar
Q:
	g = L
	goto q
N:
	m.StepsLeft = c - 1
	Fn7563(m, b)
	a = m.M
	c = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		h = b
		i = d
		j = e
		k = 0
		goto a
	}
	goto O
P:
	L = e
	goto Q
r:
	if g&8192 != 0 {
		goto R
	}
	if g&16777216 != 0 {
		goto S
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b+16)))
	y = ax
c:
	Q = d + o
	p = Q
	q = base.B2i32(Q <= y)
	goto s
R:
	if g&31 == 26 {
		goto T
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+8)))
	x = at
U:
	O = 66584576
	if x&O != O {
		goto V
	}
	au = *(*int32)(unsafe.Add(a, uint32(b&-65536)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au+16))))
	P = av - 12
W:
	y = int32(uint32(P) >> 2)
	goto c
T:
	if g&131072 != 0 {
		goto X
	}
	N = 1610612736
Y:
	x = N
	goto U
X:
	N = 1879048193
	goto Y
V:
	P = int32(uint32(x)>>17) & 508
	goto W
S:
	aw = *(*int32)(unsafe.Add(a, uint32(b+12)))
	y = aw
	goto c
t:
	R = ay
	goto u
v:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(f == 1) != 0 {
		goto Z
	}
aa:
	goto w
Z:
	m.StepsLeft = c - 1
	Fn3075(m, b, p)
	a = m.M
	c = m.StepsLeft
	S = 1
	aA = m.G1
	if aA == S {
		h = b
		i = p
		j = q
		k = S
		goto a
	}
	goto aa
x:
	m.StepsLeft = c
	return b
y:
	aD = *(*int32)(unsafe.Add(a, _consts[7]))
	r = aD
	goto z
A:
	m.StepsLeft = c - 1
	Fn3992(m, r, 16864251, 0)
	a = m.M
	c = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		h = r
		i = z
		j = A
		k = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aI = *(*int32)(unsafe.Add(a, _consts[7]))
	s = aI
	goto E
F:
	m.StepsLeft = c - 1
	Fn3992(m, s, 16862505, 0)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		h = s
		i = B
		j = C
		k = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = c - 1
	Fn4102(m, t)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		h = t
		i = D
		j = E
		k = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, be, bf, bg, bh, bi, f, bj, bk, bl, bm, bn, bo, bp, c, h int32
	var d, t, ax, ay, o, bq, br, bs, bt, bu, bv, bw, p, bx, az, u int32
	var v, by, bz, aA, bA, aB, U, aC, bB, bC, w, e, bD, bE, V, aD int32
	var bF, aE, bG, bH, x, aF, aG, aH, bI, aI, aJ, y, W, bJ, aK, X int32
	var bK, bL, bM, bN, bO, i, bP, bQ, bR, bS, bT, bU, z, Y, Z, aa int32
	var ab, aL, bV, bW, bX, bY, bZ, b0, b1, aM, b2, b3, ac, b4, aN, b5 int32
	var b6, aO, b7, b8, b9, ca, cb, cc, cd, j, ce, cf, cg, aP, ch, ad int32
	var ci, aQ, aR, ae, cj, af, ck, ag, ah, A, ai, cl, k, q, aj, aS int32
	var ak, cm, cn, aT, aU, aV, co, l, r, al, cp, cq, aW, cr, B, cs int32
	var C, ct, s, D, aX, aY, aZ, a0, a1, E, F, G, cu, H, a2, am int32
	var an, cv, ao, cw, cx, cy, cz, cA, I, cB, cC, cD, cE, J, ap, aq int32
	var ar, cF, cG, cH, cI, cJ, cK, cL, cM, a3, a4, cN, cO, a5, cP, cQ int32
	var cR, cS, cT, cU, cV, K, cW, cX, cY, a6, cZ, a7, as, L, at, au int32
	var av, c0, aw, a8, a9, ba, bb, bc, c1, bd, c2, c3, N, O, P, Q int32
	var R, S, T, c4, c5, c6, c7, c8, c9, g, da, db, dc int32
	n = 0
	be = m.G1
	if be == 2 {
		goto e
	}
	c = l0
	h = l1
	d = l2
	t = n
	ax = n
	ay = n
	o = n
f:
	bq = m.G1
	if bq == 2 {
		goto g
	}
	p = n
h:
	bx = m.G1
	if bx == 0 {
		goto i
	}
	u = ax
	v = ay
j:
	by = m.G1
	if by == 0 {
		goto k
	}
	w = u
	e = v
l:
	bD = m.G1
	if bD == 0 {
		goto m
	}
	y = t
	W = w
n:
	bJ = m.G1
	aK = 0
	if base.B2i32(bJ == aK)|base.B2i32(p == aK) != 0 {
		goto o
	}
	ad = c
p:
	ci = m.G1
	if ci == 0 {
		goto q
	}
	aQ = ad
	aR = y
	ae = W
r:
	cj = m.G1
	if cj == 0 {
		goto s
	}
	ah = aQ
	A = h
	ai = aR
t:
	cl = m.G1
	if cl == 0 {
		goto u
	}
	k = ae
	q = o
v:
	aj = ah
	aS = A
	ak = ai
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cm = m.G1
	if cm == 0 {
		goto x
	}
	l = aj
	r = aS
	al = ak
y:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(p == 1) != 0 {
		goto z
	}
	B = al
A:
	cs = m.G1
	if cs == 0 {
		goto B
	}
	aX = l
	aY = r
	aZ = B
C:
	a0 = aX
	a1 = aY
	E = aZ
	F = k
	G = q
D:
	cu = m.G1
	if cu == 0 {
		goto E
	}
	am = a0
	an = a1
F:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(p == 2) != 0 {
		goto G
	}
	a7 = an
H:
	as = am
	L = a7
	at = E
	au = F
	av = G
b:
	c0 = m.G1
	if c0 == 0 {
		goto I
	}
	aw = as
	a8 = L
	a9 = at
	ba = au
	bb = e
	bc = av
J:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(p == 3) != 0 {
		goto K
	}
L:
	c3 = m.G1
	if c3 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 28
	bi = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bj
	h = bp
	d = bk
	t = bl
	ax = bm
	ay = bn
	o = bo
	goto f
a:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = T
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = S
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 28
	m.StepsLeft = b
	return 0
g:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	p = bw
	goto h
i:
	az = 2
	u = base.B2i32(uint32(az) <= uint32(c))
	v = az
	goto j
k:
	if u != 0 {
		aw = c
		a8 = h
		a9 = t
		ba = u
		bb = v
		bc = o
		goto J
	}
	if c != 0 {
		goto N
	}
	aA = v
O:
	bA = m.G0
	aB = 16
	U = bA - aB
	m.G0 = U
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aC
	bB = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	m.StepsLeft = b - 1
	bC = Fn8587(m, bB)
	a = m.M
	b = m.StepsLeft
	m.G0 = U + aB
	w = base.B2i32(bC != 0)
	e = aA
	goto l
N:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	aA = bz
	goto O
m:
	if w != 0 {
		aQ = c
		aR = t
		ae = w
		goto r
	}
	bE = m.G0
	V = bE - 16
	m.G0 = V
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aD
	bF = *(*int32)(unsafe.Add(a, uint32(aD+8)))
	m.StepsLeft = b - 1
	aE = Fn8604(m, bF)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto P
	}
	x = 0
Q:
	m.G0 = V + 16
	aF = 0
	aG = base.B2i32(x&1 == aF)
	if aG == aF {
		goto R
	}
	m.StepsLeft = b - 1
	bI = Fn7944(m, x)
	a = m.M
	b = m.StepsLeft
	aI = aG
	aJ = bI
S:
	y = aJ
	W = aI
	goto n
P:
	bG = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+32)))
	x = bH
	goto Q
R:
	aH = x << 8
	aI = aH
	aJ = aH | 14
	goto S
o:
	X = 0
	bK = m.G1
	if bK == 2 {
		goto T
	}
	z = d
	Y = y
	Z = c
	aa = h
	ab = X
	aL = X
U:
	bV = m.G1
	if bV == 2 {
		goto V
	}
	aM = X
W:
	b2 = m.G1
	if b2 == 0 {
		goto X
	}
	ac = aL
Y:
	b4 = m.G1
	aN = 0
	if base.B2i32(b4 == aN)|base.B2i32(aM == aN) != 0 {
		goto Z
	}
	aO = z
aa:
	b7 = m.G1
	if b7 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ch = m.G1
	if ch == 1 {
		N = c
		O = h
		P = y
		Q = W
		R = e
		S = o
		T = 0
		goto a
	}
	ad = aP
	goto p
T:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 24
	bO = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(i)))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+20))
	z = bP
	Y = bQ
	Z = bR
	aa = bS
	ab = bT
	aL = bU
	goto U
ac:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ac
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 24
	aP = 0
	goto c
V:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	aM = b1
	goto W
X:
	m.StepsLeft = b - 1
	b3 = Fn4143(m)
	a = m.M
	b = m.StepsLeft
	ac = b3
	goto Y
Z:
	m.StepsLeft = b - 1
	b5 = Fn3842(m, z, Y, Z, aa, ab, ac)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ac
	}
	aO = b5
	goto aa
ab:
	aP = aO
	goto c
q:
	m.StepsLeft = b
	return ad
s:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af&8192 != 0 {
		goto ad
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ag = ck
ae:
	ah = ag
	A = base.B2i32(ag == 0)
	ai = af
	goto t
ad:
	ag = int32(uint32(af)>>15) & 127
	goto ae
u:
	if A != 0 {
		a0 = ah
		a1 = A
		E = ai
		F = ae
		G = o
		goto D
	}
	k = d + 12
	q = d + 20
	goto v
x:
	if ak&8192 != 0 {
		goto af
	}
	cn = *(*int32)(unsafe.Add(a, uint32(q)))
	aT = cn
ag:
	aU = aj - 1
	aV = aU << 2
	co = *(*int32)(unsafe.Add(a, uint32(aT+aV)))
	l = aU
	r = co
	al = aV
	goto y
af:
	aT = k
	goto ag
z:
	m.StepsLeft = b - 1
	cq = Fn8776(m, r)
	a = m.M
	b = m.StepsLeft
	aW = 1
	cr = m.G1
	if cr == aW {
		N = l
		O = r
		P = al
		Q = k
		R = e
		S = q
		T = aW
		goto a
	}
	B = cq
	goto A
B:
	if B&-3 != 0 {
		as = l
		L = r
		at = B
		au = k
		av = q
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&8192 != 0 {
		goto ah
	}
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	s = ct
ai:
	if l < s {
		goto aj
	}
	D = s
ak:
	if D != 0 {
		aj = D
		aS = s
		ak = C
		goto w
	}
	aX = D
	aY = s
	aZ = C
	goto C
ah:
	s = int32(uint32(C)>>15) & 127
	goto ai
aj:
	D = l
	goto ak
E:
	H = 2
	a2 = base.B2i32(e == H)
	if e == H {
		as = a2
		L = H
		at = E
		au = F
		av = G
		goto b
	}
	am = a2
	an = H
	goto F
G:
	ao = 0
	cw = m.G1
	if cw == 2 {
		goto al
	}
	J = e
	ap = 3569
	aq = ao
	ar = ao
am:
	cF = m.G1
	cG = m.G1
	if cG == 2 {
		goto an
	}
	a3 = ao
ao:
	if base.B2i32(cF == 0)|base.B2i32(a3 == 0) != 0 {
		goto ap
	}
	a5 = J
aq:
	cP = m.G1
	if cP == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cZ = m.G1
	if cZ == 1 {
		N = am
		O = an
		P = E
		Q = F
		R = e
		S = G
		T = 2
		goto a
	}
	a7 = a6
	goto H
al:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(I)))
	cC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = cB
	ap = cC
	aq = cD
	ar = cE
	goto am
as:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = 0
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ar
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	a6 = 0
	goto d
an:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	a3 = cM
	goto ao
ap:
	a4 = 1
	m.StepsLeft = b - 1
	cN = Fn8648(m, J, ap, aq, ar, a4)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == a4 {
		goto as
	}
	a5 = cN
	goto aq
ar:
	a6 = a5
	goto d
I:
	m.StepsLeft = b
	return L
K:
	bd = 1
	m.StepsLeft = b - 1
	Fn8600(m, aw, 0, bd)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == bd {
		N = aw
		O = a8
		P = a9
		Q = ba
		R = bb
		S = bc
		T = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3207(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bs, bt, bu, bv, bw, w, bx, by, bz, bA, bB, c, i, as, at int32
	var D, bC, bD, bE, bF, bG, bH, bI, h, bJ, bK, au, E, F, bL, bM int32
	var av, bN, bO, aw, j, bP, G, bQ, ax, ay, az, bR, aA, d, e, bS int32
	var bT, aB, bU, H, bV, I, bW, bX, x, y, bY, aC, bZ, J, b0, b1 int32
	var b2, b3, b4, k, b5, b6, b7, b8, b9, ca, l, K, L, aD, aE, aF int32
	var cb, cc, cd, ce, cf, cg, ch, ac, ci, cj, N, aG, aH, ck, cl, cm int32
	var O, z, ad, cn, aI, aJ, co, cp, f, cq, cr, aK, n, ae, P, af int32
	var cs, aL, aM, aN, aO, ct, aP, aQ, aR, aS, aT, cu, aU, cv, cw, aV int32
	var aW, aX, aY, aZ, cx, cy, cz, cA, cB, cC, o, cD, cE, cF, a0, cG int32
	var ag, cH, Q, cI, a1, R, cJ, ah, cK, cL, cM, cN, cO, p, cP, cQ int32
	var cR, cS, cT, cU, ai, S, T, U, a2, a3, cV, cW, cX, cY, cZ, c0 int32
	var c1, aj, c2, c3, ak, a4, c4, c5, c6, V, W, al, c7, a5, a6, c8 int32
	var c9, g, da, db, a7, X, Y, am, dc, a8, a9, ba, dd, bb, bc, bd int32
	var be, de, bf, df, dg, bg, bh, bi, bj, dh, di, dj, dk, dl, dm, q int32
	var dn, do, dp, bk, dq, A, dr, bl, bm, Z, aa, ds, bn, dt, du, an int32
	var dv, ab, ao, ap, aq, dw, bo, bp, bq, br, dx, dy, ar, dz, dA, dB int32
	var r, s, t, u, v, dC, dD, dE, dF, dG, dH, B, dI, dJ, dK int32
	C = 0
	bs = m.G1
	if bs == 2 {
		goto i
	}
	c = l0
	i = l1
	as = C
	at = C
	D = C
j:
	bC = m.G1
	if bC == 2 {
		goto k
	}
	h = C
l:
	bJ = m.G1
	if bJ == 0 {
		goto m
	}
	E = as
	F = at
n:
	bL = m.G1
	if bL|E != 0 {
		goto o
	}
	j = i >> 1
p:
	bP = m.G1
	if bP != 0 {
		goto q
	}
	G = base.B2i32(j < 0)
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	d = G
	e = D
t:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	H = c
v:
	bV = m.G1
	if bV != 0 {
		goto w
	}
	I = base.B2i32(H != 2)
x:
	bW = m.G1
	if bW == 0 {
		goto y
	}
	x = H
	y = I
z:
	bY = m.G1
	if y != 0 {
		goto A
	}
	aC = 1
B:
	if aC != 0 {
		goto C
	}
	Q = x
D:
	cI = m.G1
	if cI == 0 {
		goto E
	}
	R = y
F:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	A = Q
H:
	dr = m.G1
	if dr == 0 {
		goto I
	}
	Z = R
	aa = d
J:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	an = e
L:
	dv = m.G1
	if dv == 0 {
		goto M
	}
N:
	ab = A
	ao = Z
	ap = aa
	aq = an
d:
	dw = m.G1
	if dw == 0 {
		goto O
	}
	bo = ab
	bp = ao
	bq = ap
	br = aq
P:
	dx = m.G1
	if dx == 0 {
		goto Q
	}
	ar = bo
R:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
T:
	dB = m.G1
	if dB == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 20
	bw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	by = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = bx
	i = bB
	as = by
	at = bz
	D = bA
	goto j
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = v
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(B))) = r
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = u
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 20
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
	h = bI
	goto l
m:
	bK = m.G0
	au = bK - 16
	m.G0 = au
	E = base.B2i32(i&1 == 0)
	F = au
	goto n
o:
	bM = m.G1
	av = 0
	if base.B2i32(bM == av)|base.B2i32(h == av) != 0 {
		goto V
	}
	aw = i
W:
	j = aw
	goto p
V:
	m.StepsLeft = b - 1
	bN = Fn5900(m, i)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		r = c
		s = i
		t = E
		u = D
		v = 0
		goto a
	}
	aw = bN
	goto W
q:
	G = E
	goto r
s:
	if G != 0 {
		bo = c
		bp = j
		bq = G
		br = D
		goto P
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = 0
	az = base.B2i32(ax&8192 == ay)
	if az == ay {
		goto X
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aA = bR
Y:
	d = aA
	e = az
	goto t
X:
	aA = int32(uint32(ax)>>15) & 127
	goto Y
u:
	m.StepsLeft = b - 1
	bT = Fn3087(m, c, j, d)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bU = m.G1
	if bU == aB {
		r = c
		s = j
		t = d
		u = e
		v = aB
		goto a
	}
	H = bT
	goto v
w:
	I = j
	goto x
y:
	if I != 0 {
		ab = H
		ao = I
		ap = d
		aq = e
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, _consts[42]))
	x = bX
	y = 0
	goto z
A:
	aC = bY
	goto B
C:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(h == 2) != 0 {
		goto Z
	}
	ag = x
aa:
	cH = m.G1
	if cH == 0 {
		ab = ag
		ao = y
		ap = d
		aq = e
		goto d
	}
	Q = ag
	goto D
Z:
	J = 0
	b0 = m.G1
	if b0 == 2 {
		goto ab
	}
	l = x
	K = 8199
	L = 24
	aD = J
	aE = J
	aF = J
ac:
	cb = m.G1
	if cb == 2 {
		goto ad
	}
	ac = J
ae:
	ci = m.G1
	if ci == 0 {
		goto af
	}
	O = aD
	z = aE
	ad = aF
ag:
	cn = m.G1
	aI = 0
	if base.B2i32(cn == aI)|base.B2i32(ac == aI) != 0 {
		goto ah
	}
	f = L
ai:
	cq = m.G1
	cr = m.G1
	if cr != 0 {
		goto aj
	}
	aK = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if f&3 != 0 {
		ae = l
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n&31 != 26 {
		ae = n
		goto b
	}
	if n&127002 == 53274 {
		ae = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n & -131078
	aM = n
	aN = aK
	aO = z
ak:
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	aP = aM
	aQ = aN
	aR = aO
	aS = base.B2i32(ct&64 == 0)
al:
	if aS != 0 {
		goto am
	}
	aT = 1
an:
	if aT != 0 {
		goto ao
	}
ap:
	cw = m.G1
	if cw == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cG = m.G1
	if cG == 1 {
		r = x
		s = y
		t = d
		u = e
		v = 2
		goto a
	}
	ag = a0
	goto aa
ab:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 24
	b4 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = b5
	K = ca
	L = b6
	aD = b7
	aE = b8
	aF = b9
	goto ac
f:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aZ
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aY
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ad
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 24
	a0 = 0
	goto e
ad:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ac = ch
	goto ae
af:
	cj = m.G0
	N = cj - 16
	m.G0 = N
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aG
	aH = 12
	ck = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+aH)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl+328)))
	O = N
	z = cm
	ad = N + aH
	goto ag
ah:
	aJ = 1
	m.StepsLeft = b - 1
	co = Fn4459(m, z, l, K, aJ, L, ad)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == aJ {
		aV = l
		aW = K
		aX = L
		aY = z
		aZ = 0
		goto f
	}
	f = co
	goto ai
aj:
	aP = l
	aQ = K
	aR = z
	aS = l
	goto al
b:
	P = int32(uint32(aK-12) >> 2)
	af = 127
	cs = base.B2i32(uint32(P) < uint32(af))
	if uint32(P) < uint32(af) {
		goto ar
	}
	aL = af
as:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aL<<19 | 1610612736
	aM = ae
	aN = P
	aO = cs
	goto ak
ar:
	aL = P
	goto as
am:
	aT = cq
	goto an
ao:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(ac == 1) != 0 {
		goto at
	}
au:
	goto ap
at:
	m.StepsLeft = b - 1
	Fn4460(m, f)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cv = m.G1
	if cv == aU {
		aV = aP
		aW = aQ
		aX = f
		aY = aR
		aZ = aU
		goto f
	}
	goto au
aq:
	m.G0 = O + 16
	a0 = f
	goto e
E:
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = a1
	R = a1
	goto F
G:
	ah = 0
	cK = m.G1
	if cK == 2 {
		goto av
	}
	ai = R
	S = Q
	T = 7
	U = 24
	a2 = ah
	a3 = ah
aw:
	cV = m.G1
	if cV == 2 {
		goto ax
	}
	aj = ah
ay:
	c2 = m.G1
	if c2 == 0 {
		goto az
	}
	V = ai
	W = a2
	al = a3
aA:
	c7 = m.G1
	a5 = 0
	if base.B2i32(c7 == a5)|base.B2i32(aj == a5) != 0 {
		goto aB
	}
	g = V
aC:
	da = m.G1
	db = m.G1
	if db != 0 {
		goto aD
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if g&3 != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if X&31 != 26 {
		goto c
	}
	if X&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = X & -131078
	a9 = X
	ba = a7
aE:
	dd = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	bb = a9
	bc = ba
	bd = base.B2i32(dd&64 == 0)
aF:
	if bd != 0 {
		goto aG
	}
	be = 1
aH:
	if be != 0 {
		goto aI
	}
aJ:
	dg = m.G1
	if dg == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dq = m.G1
	if dq == 1 {
		r = Q
		s = R
		t = d
		u = e
		v = 3
		goto a
	}
	A = bk
	goto H
av:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 24
	cO = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(p)))
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ai = cP
	S = cU
	T = cQ
	U = cR
	a2 = cS
	a3 = cT
	goto aw
h:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = bj
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = bh
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bi
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = al
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 24
	bk = 0
	goto g
ax:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aj = c1
	goto ay
az:
	c3 = m.G0
	ak = c3 - 16
	m.G0 = ak
	a4 = 12
	c4 = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4+a4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5+328)))
	V = c6
	W = ak
	al = ak + a4
	goto aA
aB:
	a6 = 1
	m.StepsLeft = b - 1
	c8 = Fn4459(m, V, S, T, a6, U, al)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == a6 {
		bg = V
		bh = T
		bi = U
		bj = 0
		goto h
	}
	g = c8
	goto aC
aD:
	bb = T
	bc = U
	bd = S
	goto aF
c:
	Y = int32(uint32(a7-12) >> 2)
	am = 127
	dc = base.B2i32(uint32(Y) < uint32(am))
	if uint32(Y) < uint32(am) {
		goto aL
	}
	a8 = am
aM:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = a8<<19 | 1610612736
	a9 = dc
	ba = Y
	goto aE
aL:
	a8 = Y
	goto aM
aG:
	be = da
	goto aH
aI:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(aj == 1) != 0 {
		goto aN
	}
aO:
	goto aJ
aN:
	m.StepsLeft = b - 1
	Fn4460(m, g)
	a = m.M
	b = m.StepsLeft
	bf = 1
	df = m.G1
	if df == bf {
		bg = g
		bh = bb
		bi = bc
		bj = bf
		goto h
	}
	goto aO
aK:
	m.G0 = W + 16
	bk = g
	goto g
I:
	bl = A + 20
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = A + 12
	*(*int64)(unsafe.Add(a, uint32(bm))) = 0
	Z = bl
	aa = bm
	goto J
K:
	bn = 4
	m.StepsLeft = b - 1
	dt = Fn4536(m, 0, bn)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		r = A
		s = Z
		t = aa
		u = e
		v = bn
		goto a
	}
	an = dt
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(aa))) = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = an
	goto N
O:
	m.G0 = F + 16
	m.StepsLeft = b
	return ab
Q:
	dy = *(*int32)(unsafe.Add(a, _consts[7]))
	ar = dy
	goto R
S:
	m.StepsLeft = b - 1
	Fn3992(m, ar, 16864412, 0)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		r = ar
		s = bp
		t = bq
		u = br
		v = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var d, au, av, aw, ax, ay, b, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, f, g, w, K, x, L, N, O, P, Q, R, S, aL int32
	var aM, aN, aO, aP, aQ, aR, T, aS, U, V, aT, y, aU, aV, W, aW int32
	var z, X, Y, Z, A, aa, ab, ac, o, p, ad, h, ae, q, i, r int32
	var af, ag, B, aX, ah, ai, aj, j, k, aY, l, aZ, ak, a0, a1, C int32
	var a2, al, s, a3, t, am, u, a4, an, a5, D, a6, ao, ap, aq, ar int32
	var as, v, E, n, F, G, a7, H, a8, I, a9, at, J, ba, bb, bc int32
	var bd, be, bf, bg, c, bh, bi, bj int32
	d = 0
	au = m.G1
	if au == 2 {
		goto d
	}
	f = l0
	g = l1
	w = l2
	K = d
	x = d
	L = d
	N = d
	O = d
	P = d
	Q = d
	R = d
	S = d
e:
	aL = m.G1
	if aL == 2 {
		goto f
	}
	T = d
g:
	aS = m.G1
	if aS == 0 {
		goto h
	}
	Z = w
	A = K
	aa = x
	ab = L
	ac = N
	o = Q
	p = R
	ad = S
i:
	h = Z
	ae = d
	q = aa
	i = ab
	r = ac
	af = O
	ag = P
	B = ad
j:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aX = m.G1
	if aX == 0 {
		goto k
	}
	aj = ae
	j = af
	k = ag
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	l = q
n:
	aZ = m.G1
	ak = 0
	if base.B2i32(aZ == ak)|base.B2i32(T == ak) != 0 {
		goto o
	}
	C = i
p:
	a2 = m.G1
	if a2 == 0 {
		goto q
	}
	ao = l
	ap = C
	aq = r
	ar = j
	as = k
r:
	v = ao
	E = ap
	n = aq
	F = ar
	G = as
a:
	a7 = m.G1
	if a7 == 0 {
		goto s
	}
t:
	I = v
b:
	a9 = m.G1
	if a9 != 0 {
		goto u
	}
	at = 6
v:
	J = at
c:
	ba = m.G1
	if ba == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 48
	ay = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	f = az
	g = aA
	w = aB
	K = aK
	x = aC
	L = aD
	N = aE
	O = aF
	P = aG
	Q = aH
	R = aI
	S = aJ
	goto e
x:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = A
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 48
	m.StepsLeft = e
	return 0
f:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	T = aR
	goto g
h:
	if w != 0 {
		I = x
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	V = U & 8192
	if V != 0 {
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f+20)))
	y = aT
z:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if aU&32 != 0 {
		goto A
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g+20)))
	W = aV
B:
	if V != 0 {
		goto C
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f+12)))
	z = aW
D:
	if z <= 0 {
		I = y
		goto b
	}
	X = 12
	Y = 0
	Z = Y
	A = f + 20
	aa = y
	ab = W
	ac = z
	o = g + X
	p = f + X
	ad = Y
	goto i
y:
	y = f + 12
	goto z
A:
	W = g + 12
	goto B
C:
	z = int32(uint32(U)>>15) & 127
	goto D
k:
	ah = *(*int32)(unsafe.Add(a, uint32(h+q)))
	ai = *(*int32)(unsafe.Add(a, uint32(h+i)))
	aj = base.B2i32(ah == ai)
	j = ah
	k = ai
	goto l
m:
	if aj != 0 {
		v = q
		E = i
		n = r
		F = j
		G = k
		goto a
	}
	l = 0
	goto n
o:
	m.StepsLeft = e - 1
	a0 = Fn3137(m, j, k)
	a = m.M
	e = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto x
	}
	C = a0
	goto p
q:
	if C == 0 {
		J = l
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	s = al & 8192
	if s != 0 {
		goto E
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	t = a3
F:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	u = am & 8192
	if u != 0 {
		goto G
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	an = a4
H:
	if an != t {
		J = l
		goto c
	}
	if s == 0 {
		goto I
	}
	D = p
J:
	if u != 0 {
		goto K
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	ao = D
	ap = a6
	aq = t
	ar = s
	as = u
	goto r
E:
	t = int32(uint32(al)>>15) & 127
	goto F
G:
	an = int32(uint32(am)>>15) & 127
	goto H
I:
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	D = a5
	goto J
K:
	v = D
	E = o
	n = t
	F = s
	G = u
	goto a
s:
	H = B + 1
	a8 = base.B2i32(H < n)
	if H < n {
		h = h + 4
		ae = a8
		q = v
		i = E
		r = n
		af = F
		ag = G
		B = H
		goto j
	}
	goto t
u:
	at = I
	goto v
w:
	m.StepsLeft = e
	return J
}
func Fn3223(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ao, ap, aq, ar, as, h, at, au, av, aw, ax, ay, l, O, P int32
	var Q, R, S, az, aA, aB, aC, aD, aE, aF, n, aG, aH, T, E, F int32
	var aI, G, aJ, U, d, b, f, i, e, j, V, aK, o, aL, W, H int32
	var aM, X, aN, aO, Y, aP, aQ, p, aR, aS, q, Z, aa, ab, r, s int32
	var ac, I, ad, ae, af, t, u, v, aT, w, x, y, aU, aV, aW, ag int32
	var J, ah, aX, ai, aY, aZ, a0, a1, a2, aj, a3, a4, K, ak, a5, a6 int32
	var a7, a8, a9, ba, bb, al, bc, bd, z, be, L, N, bf, am, bg, bh int32
	var bi, bj, bk, bl, bm, bn, an, bo, bp, bq, br, bs, A, B, C, D int32
	var bt, bu, bv, bw, bx, by, k, bz, bA, bB int32
	g = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	l = l0
	O = g
	P = g
	Q = g
	R = g
	S = g
e:
	az = m.G1
	if az == 2 {
		goto f
	}
	n = g
g:
	aG = m.G1
	if aG == 0 {
		goto h
	}
	d = l
	b = O
	f = P
	i = Q
	e = R
	j = S
	V = g
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	o = f
k:
	aL = m.G1
	if o != 0 {
		goto l
	}
	W = 1
m:
	H = 0
	aM = m.G1
	if base.B2i32(aM == H)|base.B2i32(n == H) != 0 {
		goto n
	}
	X = H
o:
	if X != 0 {
		goto p
	}
q:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	aQ = m.G1
	if aQ == 0 {
		goto t
	}
	ad = d
	ae = o
	af = e
u:
	t = ad
	u = ae
	v = af
b:
	aT = m.G1
	if aT == 0 {
		goto v
	}
	w = t
	x = u
	y = v
c:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(n == 2) != 0 {
		goto w
	}
x:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	ag = w
	J = x
	ah = y
z:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(n == 3) != 0 {
		goto A
	}
B:
	bs = m.G1
	if bs == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 24
	as = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+20))
	l = at
	O = au
	P = av
	Q = ay
	R = aw
	S = ax
	goto e
a:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = D
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = i
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 24
	m.StepsLeft = c
	return 0
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	n = aF
	goto g
h:
	aH = m.G0
	T = aH - 16
	m.G0 = T
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F&8192 != 0 {
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E+12)))
	G = aI
E:
	aJ = *(*int32)(unsafe.Add(a, uint32(l+4)))
	U = *(*int32)(unsafe.Add(a, uint32(l+8)))
	d = U
	b = E
	f = F
	i = aJ
	e = G
	j = T
	V = base.B2i32(G <= U)
	goto i
D:
	G = int32(uint32(F)>>15) & 127
	goto E
j:
	if V != 0 {
		t = d
		u = f
		v = e
		goto b
	}
	if i <= d {
		t = d
		u = f
		v = e
		goto b
	}
	if b == 0 {
		w = d
		x = f
		y = e
		goto c
	}
	if f&2048|b&3 != 0 {
		w = d
		x = f
		y = e
		goto c
	}
	o = base.B2i32(f&16415 != 16389)
	goto k
l:
	W = aL
	goto m
n:
	X = W
	goto o
p:
	m.StepsLeft = c - 1
	Fn7563(m, b)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		A = d
		B = o
		C = e
		D = 0
		goto a
	}
	goto q
r:
	m.StepsLeft = c - 1
	Fn3057(m, b)
	a = m.M
	c = m.StepsLeft
	Y = 1
	aP = m.G1
	if aP == Y {
		A = d
		B = o
		C = e
		D = Y
		goto a
	}
	goto s
t:
	if i < e {
		goto F
	}
	ab = 0
G:
	r = d + ab
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = 0
	I = base.B2i32(s&8192 == ac)
	if I == ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = r
	ad = r
	ae = I
	af = s
	goto u
F:
	p = e - i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aR&32 != 0 {
		goto I
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b+20)))
	q = aS
J:
	if 1073741824 <= uint32(p) {
		ag = d
		J = p
		ah = q
		goto z
	}
	Z = p << 2
	if Z != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	ab = p
	goto G
I:
	q = b + 12
	goto J
K:
	aa = 2
	base.MemoryCopy(m, d<<(uint(aa)%32)+q, i<<(uint(aa)%32)+q, Z)
	goto L
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = s&-4161537 | r<<15
	t = r
	u = I
	v = s
	goto b
v:
	m.G0 = j + 16
	m.StepsLeft = c
	return b
w:
	m.StepsLeft = c - 1
	Fn4102(m, b)
	a = m.M
	c = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		A = w
		B = x
		C = y
		D = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ai = 0
	aY = m.G1
	if aY == 2 {
		goto M
	}
	K = 4
	ak = ai
N:
	a5 = m.G1
	if a5 == 2 {
		goto O
	}
	al = ai
P:
	bc = m.G1
	if bc == 0 {
		goto Q
	}
	L = K
	N = ak
R:
	bf = m.G1
	am = 0
	if base.B2i32(bf == am)|base.B2i32(al == am) != 0 {
		goto S
	}
T:
	bh = m.G1
	if bh == 0 {
		goto U
	}
V:
	br = m.G1
	if br == 1 {
		A = ag
		B = J
		C = ah
		D = 3
		goto a
	}
	goto B
M:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	K = a3
	ak = a4
	goto N
W:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = 0
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(an))) = L
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = N
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 8
	goto V
O:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	al = bb
	goto P
Q:
	bd = m.G0
	z = bd - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z))) = K
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = J
	be = *(*int32)(unsafe.Add(a, _consts[7]))
	L = be
	N = z
	goto R
S:
	m.StepsLeft = c - 1
	Fn3992(m, L, 16958657, N)
	a = m.M
	c = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		goto W
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, a6, a7, a8, a9, ba, x, bb, bc, bd, be, j, e, ai, aj, bf int32
	var bg, bh, bi, bj, bk, bl, k, bm, N, ak, bn, bo, al, bp, l, am int32
	var an, ao, bq, ap, y, f, z, br, aq, bs, ar, A, bt, bu, bv, bw int32
	var bx, B, by, bz, bA, as, at, au, bB, bC, bD, bE, bF, bG, bH, O int32
	var bI, bJ, P, av, bK, C, D, Q, bL, aw, bM, bN, c, bO, R, bP int32
	var bQ, bR, ax, bS, bT, ay, az, aA, bU, bV, bW, bX, bY, bZ, E, b0 int32
	var b1, b2, aB, b3, S, b4, d, b5, F, b6, b7, b8, aC, b9, aD, g int32
	var ca, T, n, cb, G, cc, aE, aF, cd, U, ce, cf, cg, ch, ci, V int32
	var cj, ck, cl, o, aG, aH, cm, cn, co, cp, cq, cr, cs, aI, ct, aJ int32
	var cu, H, I, cv, aK, W, cw, cx, h, cy, X, aL, cz, aM, aN, cA int32
	var cB, cC, cD, cE, cF, Y, cG, cH, cI, aO, cJ, aP, aQ, p, cK, aR int32
	var cL, Z, q, aS, cM, aT, cN, aa, cO, cP, cQ, cR, cS, ab, cT, cU int32
	var cV, r, aU, aV, cW, cX, cY, cZ, c0, c1, c2, aW, c3, aX, c4, J int32
	var K, c5, aY, ac, c6, c7, i, c8, ad, aZ, c9, a0, a1, da, db, dc int32
	var dd, de, df, ae, dg, dh, di, a2, dj, a3, af, dk, dl, dm, a4, a5 int32
	var dn, s, t, u, v, w, do, dp, dq, dr, ds, dt, L, du, dv, dw int32
	var dx, ag float64
	ah = 0
	a6 = m.G1
	if a6 == 2 {
		goto h
	}
	j = l0
	e = l1
	ai = l2
	aj = ah
i:
	bf = m.G1
	if bf == 2 {
		goto j
	}
	k = ah
k:
	bm = m.G1
	if bm == 0 {
		goto l
	}
	y = e
	f = ai
	z = aj
m:
	br = m.G1
	if y != 0 {
		goto n
	}
	aq = 1
o:
	if aq != 0 {
		goto p
	}
	d = j
q:
	b5 = m.G1
	if b5 != 0 {
		goto r
	}
	F = base.B2i32(f&1 == 0)
s:
	b6 = m.G1
	if F|b6 != 0 {
		goto t
	}
	g = f >> 1
u:
	ca = m.G1
	if ca == 0 {
		goto v
	}
	T = f
	n = z
w:
	cb = m.G1
	if cb == 0 {
		goto x
	}
	G = T
y:
	cc = m.G1
	if cc|G == 0 {
		goto z
	}
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	aP = G
B:
	aQ = g
	p = aP
C:
	cK = m.G1
	if cK != 0 {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if aR&8192 != 0 {
		goto E
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d+12)))
	Z = cL
F:
	q = Z
	aS = base.B2i32(Z+1073741824 < 0)
G:
	cM = m.G1
	if aS|cM == 0 {
		goto H
	}
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(k == 3) != 0 {
		goto I
	}
	a3 = q
J:
	af = a3
K:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(k == 4) != 0 {
		goto L
	}
	a4 = p
M:
	a5 = a4
N:
	dn = m.G1
	if dn == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(x)+12))
	be = *(*int32)(unsafe.Add(a, uint32(x)+4))
	j = bb
	e = be
	ai = bc
	aj = bd
	goto i
a:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = w
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(L))) = s
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = v
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 16
	m.StepsLeft = b
	return 0
j:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	k = bl
	goto k
l:
	N = 2
	if e == 0 {
		l = N
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if ak&8192 == 0 {
		goto P
	}
	if ak&4161536 == 0 {
		l = N
		goto c
	}
	al = e + 12
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	l = bp
c:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = 0
	ao = base.B2i32(am&8192 == an)
	if ao == an {
		goto R
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j+12)))
	ap = bq
S:
	if ap == 0 {
		goto T
	}
	y = base.B2i32(l != 2)
	f = l
	z = ao
	goto m
P:
	bn = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bn <= 0 {
		l = N
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e+20)))
	al = bo
	goto Q
R:
	ap = int32(uint32(am)>>15) & 127
	goto S
T:
	m.StepsLeft = b
	return 1
n:
	aq = br
	goto o
p:
	bs = m.G1
	ar = 0
	if base.B2i32(bs == ar)|base.B2i32(k == ar) != 0 {
		goto U
	}
	S = j
V:
	b4 = m.G1
	if b4 == 0 {
		goto W
	}
	d = S
	goto q
U:
	A = 0
	bt = m.G1
	if bt == 2 {
		goto X
	}
	ag = math.Float64frombits(uint64(0x7ff0000000000000))
	as = A
	at = A
	au = A
Y:
	bB = m.G1
	if bB == 2 {
		goto Z
	}
	O = A
aa:
	bI = m.G1
	if bI == 0 {
		goto ab
	}
	C = as
	D = at
	Q = au
ac:
	bL = m.G1
	aw = 0
	if base.B2i32(bL == aw)|base.B2i32(O == aw) != 0 {
		goto ad
	}
	c = C
ae:
	bO = m.G1
	if bO == 0 {
		goto af
	}
	R = D
ag:
	bP = m.G1
	if bP == 0 {
		goto ah
	}
ai:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(O == 1) != 0 {
		goto aj
	}
b:
	bT = m.G1
	if bT == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b3 = m.G1
	if b3 == 1 {
		s = j
		t = y
		u = f
		v = z
		w = 0
		goto a
	}
	S = aB
	goto V
X:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bx)))
	dx = *(*float64)(unsafe.Add(a, uint32(B)))
	by = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(B)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ag = dx
	as = bA
	at = by
	au = bz
	goto Y
e:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aA
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*float64)(unsafe.Add(a, uint32(E))) = ag
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = Q
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 20
	aB = 0
	goto d
Z:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	O = bH
	goto aa
ab:
	bJ = m.G0
	P = bJ - 16
	m.G0 = P
	av = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = av
	bK = *(*int32)(unsafe.Add(a, _consts[44]))
	C = av
	D = bK
	Q = P
	goto ac
ad:
	m.StepsLeft = b - 1
	bM = Fn4461(m, C, D, 4, 20)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		ay = C
		az = D
		aA = 0
		goto e
	}
	c = bM
	goto ae
af:
	*(*float64)(unsafe.Add(a, uint32(c+12))) = ag
	R = base.B2i32(c == 0)
	goto ag
ah:
	if R != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bQ&8 != 0 {
		goto b
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn8430(m, c)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bS = m.G1
	if bS == ax {
		ay = c
		az = R
		aA = ax
		goto e
	}
	goto b
ak:
	m.G0 = Q + 16
	aB = c
	goto d
W:
	m.StepsLeft = b
	return S
r:
	F = y
	goto s
t:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(k == 1) != 0 {
		goto al
	}
	aD = F
am:
	g = aD
	goto u
al:
	m.StepsLeft = b - 1
	b8 = Fn5900(m, f)
	a = m.M
	b = m.StepsLeft
	aC = 1
	b9 = m.G1
	if b9 == aC {
		s = d
		t = F
		u = f
		v = z
		w = aC
		goto a
	}
	aD = b8
	goto am
v:
	T = 1
	n = base.B2i32(g <= 0)
	goto w
x:
	if n != 0 {
		a5 = T
		goto N
	}
	G = base.B2i32(1073741823 < uint32(g))
	goto y
z:
	aE = 1
	aF = g << (uint(aE) % 32)
	aQ = aF
	p = aF | aE
	goto C
A:
	U = 0
	ce = m.G1
	if ce == 2 {
		goto an
	}
	o = g
	aG = U
	aH = U
ao:
	cm = m.G1
	if cm == 2 {
		goto ap
	}
	aI = U
aq:
	ct = m.G1
	if ct == 0 {
		goto ar
	}
	H = aG
	I = aH
as:
	cv = m.G1
	aK = 0
	if base.B2i32(cv == aK)|base.B2i32(aI == aK) != 0 {
		goto at
	}
	h = H
au:
	cy = m.G1
	if cy == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cJ = m.G1
	if cJ == 1 {
		s = d
		t = g
		u = G
		v = n
		w = 2
		goto a
	}
	aP = aO
	goto B
an:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	ck = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(V)+8))
	o = cj
	aG = ck
	aH = cl
	goto ao
aw:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = o
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = I
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	aO = 0
	goto f
ap:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aI = cs
	goto aq
ar:
	aJ = o >> 31
	cu = *(*int32)(unsafe.Add(a, _consts[45]))
	H = cu
	I = aJ ^ o - aJ
	goto as
at:
	W = 1
	m.StepsLeft = b - 1
	cw = Fn3251(m, H, W, W)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == W {
		goto aw
	}
	h = cw
	goto au
av:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if X&16384 != 0 {
		goto ax
	}
	cz = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = I
	aM = X
	aN = 1
ay:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = aN
	if o < 0 {
		goto az
	}
aA:
	aO = h
	goto f
ax:
	aL = X&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	aM = aL
	aN = I
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(h))) = aM & -8193
	goto aA
D:
	q = aQ
	aS = d
	goto G
E:
	Z = int32(uint32(aR)>>15) & 127
	goto F
H:
	aT = 1
	af = q<<(uint(aT)%32) | aT
	goto K
I:
	aa = 0
	cO = m.G1
	if cO == 2 {
		goto aB
	}
	r = q
	aU = aa
	aV = aa
aC:
	cW = m.G1
	if cW == 2 {
		goto aD
	}
	aW = aa
aE:
	c3 = m.G1
	if c3 == 0 {
		goto aF
	}
	J = aU
	K = aV
aG:
	c5 = m.G1
	aY = 0
	if base.B2i32(c5 == aY)|base.B2i32(aW == aY) != 0 {
		goto aH
	}
	i = J
aI:
	c8 = m.G1
	if c8 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dj = m.G1
	if dj == 1 {
		s = d
		t = q
		u = p
		v = n
		w = 3
		goto a
	}
	a3 = a2
	goto J
aB:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 12
	cS = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(ab)))
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	r = cT
	aU = cU
	aV = cV
	goto aC
aK:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = r
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = K
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 12
	a2 = 0
	goto g
aD:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aW = c2
	goto aE
aF:
	aX = r >> 31
	c4 = *(*int32)(unsafe.Add(a, _consts[45]))
	J = c4
	K = aX ^ r - aX
	goto aG
aH:
	ac = 1
	m.StepsLeft = b - 1
	c6 = Fn3251(m, J, ac, ac)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == ac {
		goto aK
	}
	i = c6
	goto aI
aJ:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if ad&16384 != 0 {
		goto aL
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = K
	a0 = ad
	a1 = 1
aM:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = a1
	if r < 0 {
		goto aN
	}
aO:
	a2 = i
	goto g
aL:
	aZ = ad&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	a0 = aZ
	a1 = K
	goto aM
aN:
	*(*int32)(unsafe.Add(a, uint32(i))) = a0 & -8193
	goto aO
L:
	m.StepsLeft = b - 1
	dl = Fn5912(m, af, p)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		s = d
		t = af
		u = p
		v = n
		w = 4
		goto a
	}
	a4 = dl
	goto M
O:
	m.StepsLeft = b
	return a5
}
func Fn3250(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bF, bG, bH, bI, bJ, e, bK, bL, bM, bN, bO, bP, bQ, bR, q int32
	var d, aO, aP, ad, ae, af, ag, bS, bT, bU, bV, bW, bX, bY, r, bZ int32
	var ah, b0, N, O, ai, u, b1, aQ, aR, b2, aS, aj, b3, b4, b5, b6 int32
	var b7, ak, b8, b9, ca, v, aT, aU, cb, cc, cd, ce, cf, cg, ch, aV int32
	var ci, aW, cj, P, Q, ck, aX, al, cl, cm, j, cn, am, aY, co, aZ int32
	var a0, cp, cq, cr, cs, ct, cu, an, cv, cw, cx, a1, cy, a2, a3, ao int32
	var cz, ap, cA, R, a4, a5, a6, a7, k, f, g, a8, l, w, n, a9 int32
	var cB, S, x, cC, ba, cD, aq, cE, cF, cG, cH, cI, ar, cJ, cK, cL int32
	var y, bb, bc, cM, cN, cO, cP, cQ, cR, cS, bd, cT, be, cU, T, U int32
	var cV, bf, as, cW, cX, o, cY, at, bg, cZ, bh, bi, c0, c1, c2, c3 int32
	var c4, c5, au, c6, c7, c8, bj, bk, c9, bl, V, da, db, dc, z, dd int32
	var av, A, de, W, df, aw, dg, dh, di, dj, dk, ax, dl, dm, dn, B int32
	var bm, bn, do, dp, dq, dr, ds, dt, du, bo, dv, bp, dw, X, Y, dx int32
	var bq, ay, dy, dz, p, dA, az, br, dB, bs, bt, dC, dD, dE, dF, dG int32
	var dH, aA, dI, dJ, dK, bu, dL, bv, aB, dM, bw, aC, aD, aE, dN, bx int32
	var dO, dP, dQ, dR, dS, aF, dT, dU, dV, s, C, by, dW, dX, dY, dZ int32
	var d0, d1, d2, Z, d3, bz, d4, aa, bA, d5, bB, d6, d7, aG, d8, c int32
	var d9, ab, ea, eb, ec, ed, bC, ee, aH, ef, t, eg, eh, ei, bD, ej int32
	var aI, aJ, aK, ek, el, em, en, eo, ep, aL, eq, er, es, ac, et, aM int32
	var eu, aN, ev, bE, ew, D, E, F, G, H, I, J, K, L, ex, ey int32
	var ez, eA, eB, eC, h, eD, eE, eF int32
	i = 0
	bF = m.G1
	if bF == 2 {
		goto h
	}
	q = l0
	d = l1
	aO = i
	aP = i
	ad = i
	ae = i
	af = i
	ag = i
i:
	bS = m.G1
	if bS == 2 {
		goto j
	}
	r = i
k:
	bZ = m.G1
	if bZ == 0 {
		goto l
	}
	O = q
	ai = aO
	u = aP
m:
	b1 = m.G1
	if b1|O == 0 {
		goto n
	}
	b2 = m.G1
	aS = 0
	if base.B2i32(b2 == aS)|base.B2i32(r == aS) != 0 {
		goto o
	}
	a2 = ad
p:
	a3 = O
	ao = a2
q:
	cz = m.G1
	if cz != 0 {
		goto r
	}
	ap = base.B2i32(u == 1)
s:
	cA = m.G1
	if cA == 0 {
		goto t
	}
	a4 = ap
	a5 = d
	a6 = u
	a7 = ae
	k = ag
u:
	f = a4
	g = a5
	a8 = ai
	l = a6
	w = ao
	n = a7
	a9 = af
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = m.G1
	if cB == 0 {
		goto w
	}
	S = a8
	x = a9
x:
	cC = m.G1
	ba = 0
	if x&base.B2i32(cC == ba) == ba {
		goto y
	}
	V = S
z:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(r == 2) != 0 {
		goto A
	}
	z = w
B:
	dd = m.G1
	if dd == 0 {
		goto C
	}
	av = V
	A = x
D:
	de = m.G1
	if de == 0 {
		goto E
	}
	W = av
F:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(r == 3) != 0 {
		goto G
	}
	bv = W
H:
	aB = bv
I:
	dM = m.G1
	if dM == 0 {
		goto J
	}
	aC = f
	aD = l
	aE = n
K:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(r == 4) != 0 {
		goto L
	}
	aM = z
M:
	eu = m.G1
	if eu == 0 {
		goto N
	}
O:
	bE = aM
P:
	ew = m.G1
	if ew == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 32
	bJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = bK
	d = bR
	aO = bL
	aP = bM
	ad = bN
	ae = bO
	af = bP
	ag = bQ
	goto i
a:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = L
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(h))) = D
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = K
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 32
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
	r = bY
	goto k
l:
	ah = d - q
	b0 = base.B2i32(q < ah)
	if q < ah {
		goto R
	}
	N = ah
S:
	if N < 0 {
		goto T
	}
	if N == 0 {
		goto U
	}
	O = base.B2i32(d+1073741824 < 0)
	ai = b0
	u = N
	goto m
R:
	N = q
	goto S
T:
	m.StepsLeft = b
	return 1
U:
	m.StepsLeft = b
	return 3
n:
	aQ = 1
	aR = d << (uint(aQ) % 32)
	a3 = aR
	ao = aR | aQ
	goto q
o:
	aj = 0
	b3 = m.G1
	if b3 == 2 {
		goto V
	}
	v = d
	aT = aj
	aU = aj
W:
	cb = m.G1
	if cb == 2 {
		goto X
	}
	aV = aj
Y:
	ci = m.G1
	if ci == 0 {
		goto Z
	}
	P = aT
	Q = aU
aa:
	ck = m.G1
	aX = 0
	if base.B2i32(ck == aX)|base.B2i32(aV == aX) != 0 {
		goto ab
	}
	j = P
ac:
	cn = m.G1
	if cn == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cy = m.G1
	if cy == 1 {
		D = O
		E = d
		F = ai
		G = u
		H = ad
		I = ae
		J = af
		K = ag
		L = 0
		goto a
	}
	a2 = a1
	goto p
V:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 12
	b7 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	v = b8
	aT = b9
	aU = ca
	goto W
ae:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(an))) = v
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = Q
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	a1 = 0
	goto e
X:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aV = ch
	goto Y
Z:
	aW = v >> 31
	cj = *(*int32)(unsafe.Add(a, _consts[45]))
	P = cj
	Q = aW ^ v - aW
	goto aa
ab:
	al = 1
	m.StepsLeft = b - 1
	cl = Fn3251(m, P, al, al)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == al {
		goto ae
	}
	j = cl
	goto ac
ad:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if am&16384 != 0 {
		goto af
	}
	co = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(co))) = Q
	aZ = am
	a0 = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = a0
	if v < 0 {
		goto ah
	}
ai:
	a1 = j
	goto e
af:
	aY = am&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	aZ = aY
	a0 = Q
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ & -8193
	goto ai
r:
	ap = a3
	goto s
t:
	if ap != 0 {
		bE = ao
		goto P
	}
	R = 1
	a4 = d - R
	a5 = 0
	a6 = d<<(uint(R)%32) - R
	a7 = 5
	k = u - R
	goto u
w:
	S = l
	x = base.B2i32(0 <= f+1073741824)
	goto x
y:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(r == 1) != 0 {
		goto aj
	}
	bl = S
ak:
	V = bl
	goto z
aj:
	aq = 0
	cE = m.G1
	if cE == 2 {
		goto al
	}
	y = f
	bb = aq
	bc = aq
am:
	cM = m.G1
	if cM == 2 {
		goto an
	}
	bd = aq
ao:
	cT = m.G1
	if cT == 0 {
		goto ap
	}
	T = bb
	U = bc
aq:
	cV = m.G1
	bf = 0
	if base.B2i32(cV == bf)|base.B2i32(bd == bf) != 0 {
		goto ar
	}
	o = T
as:
	cY = m.G1
	if cY == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bk = 1
	c9 = m.G1
	if c9 == bk {
		D = f
		E = g
		F = S
		G = l
		H = w
		I = n
		J = x
		K = k
		L = bk
		goto a
	}
	bl = bj
	goto ak
al:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 12
	cI = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(ar)))
	cK = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	y = cJ
	bb = cK
	bc = cL
	goto am
au:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(au))) = y
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = U
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 12
	bj = 0
	goto f
an:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	bd = cS
	goto ao
ap:
	be = y >> 31
	cU = *(*int32)(unsafe.Add(a, _consts[45]))
	T = cU
	U = be ^ y - be
	goto aq
ar:
	as = 1
	m.StepsLeft = b - 1
	cW = Fn3251(m, T, as, as)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == as {
		goto au
	}
	o = cW
	goto as
at:
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if at&16384 != 0 {
		goto av
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = U
	bh = at
	bi = 1
aw:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bi
	if y < 0 {
		goto ax
	}
ay:
	bj = o
	goto f
av:
	bg = at&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	bh = bg
	bi = U
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(o))) = bh & -8193
	goto ay
A:
	m.StepsLeft = b - 1
	db = Fn5912(m, w, V)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		D = f
		E = g
		F = V
		G = l
		H = w
		I = n
		J = x
		K = k
		L = 2
		goto a
	}
	z = db
	goto B
C:
	av = n
	A = base.B2i32(0 <= g+1073741826)
	goto D
E:
	if A != 0 {
		aB = av
		goto I
	}
	W = g + 2
	goto F
G:
	aw = 0
	dg = m.G1
	if dg == 2 {
		goto az
	}
	B = W
	bm = aw
	bn = aw
aA:
	do = m.G1
	if do == 2 {
		goto aB
	}
	bo = aw
aC:
	dv = m.G1
	if dv == 0 {
		goto aD
	}
	X = bm
	Y = bn
aE:
	dx = m.G1
	bq = 0
	if base.B2i32(dx == bq)|base.B2i32(bo == bq) != 0 {
		goto aF
	}
	p = X
aG:
	dA = m.G1
	if dA == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dL = m.G1
	if dL == 1 {
		D = f
		E = g
		F = W
		G = l
		H = z
		I = n
		J = A
		K = k
		L = 3
		goto a
	}
	bv = bu
	goto H
az:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(ax)))
	dm = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	B = dl
	bm = dm
	bn = dn
	goto aA
aI:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = B
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = Y
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	bu = 0
	goto g
aB:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	bo = du
	goto aC
aD:
	bp = B >> 31
	dw = *(*int32)(unsafe.Add(a, _consts[45]))
	X = dw
	Y = bp ^ B - bp
	goto aE
aF:
	ay = 1
	m.StepsLeft = b - 1
	dy = Fn3251(m, X, ay, ay)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == ay {
		goto aI
	}
	p = dy
	goto aG
aH:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if az&16384 != 0 {
		goto aJ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(p+16)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = Y
	bs = az
	bt = 1
aK:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = bt
	if B < 0 {
		goto aL
	}
aM:
	bu = p
	goto g
aJ:
	br = az&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	bs = br
	bt = Y
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(p))) = bs & -8193
	goto aM
J:
	bw = 2
	aC = f - 1
	aD = l - bw
	aE = n + bw
	goto K
L:
	bx = 0
	dO = m.G1
	if dO == 2 {
		goto aN
	}
	s = z
	C = aB
	by = bx
aO:
	dW = m.G1
	if dW == 2 {
		goto aP
	}
	Z = bx
aQ:
	d3 = m.G1
	bz = 1
	d4 = m.G1
	if d4 != 0 {
		goto aR
	}
	aa = base.B2i32(s&bz == 0)
aS:
	if aa != 0 {
		goto aT
	}
	bA = bz
aU:
	if bA != 0 {
		goto aV
	}
	c = s
aW:
	d9 = m.G1
	if d9 != 0 {
		goto aX
	}
	ab = base.B2i32(c == 0)
aY:
	ea = m.G1
	if ea == 0 {
		goto aZ
	}
a0:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(Z == 1) != 0 {
		goto a1
	}
	aH = c
a2:
	ef = m.G1
	if ef == 0 {
		goto a3
	}
	t = aH
c:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(Z == 2) != 0 {
		goto a4
	}
	bD = t
a5:
	ej = m.G1
	if ej == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	et = m.G1
	if et == 1 {
		D = aC
		E = g
		F = aB
		G = aD
		H = z
		I = aE
		J = A
		K = k
		L = 4
		goto a
	}
	aM = ac
	goto M
aN:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 12
	dS = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(aF)))
	dU = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	s = dT
	C = dV
	by = dU
	goto aO
d:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = aK
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aJ
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 12
	ac = 0
	goto b
aP:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	Z = d2
	goto aQ
aR:
	aa = by
	goto aS
aT:
	bA = d3
	goto aU
aV:
	d5 = m.G1
	bB = 0
	if base.B2i32(d5 == bB)|base.B2i32(Z == bB) != 0 {
		goto a7
	}
	aG = s
a8:
	d8 = m.G1
	if d8 == 0 {
		goto a9
	}
	c = aG
	goto aW
a7:
	m.StepsLeft = b - 1
	d6 = Fn5911(m, s, C, 3697)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		aI = s
		aJ = aa
		aK = 0
		goto d
	}
	aG = d6
	goto a8
a9:
	ac = aG
	goto b
aX:
	ab = aa
	goto aY
aZ:
	if ab != 0 {
		t = c
		goto c
	}
	if c&2 != 0 {
		t = c
		goto c
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)))
	if eb&31 != 10 {
		t = c
		goto c
	}
	goto a0
a1:
	m.StepsLeft = b - 1
	ed = Fn3320(m, c, C)
	a = m.M
	b = m.StepsLeft
	bC = 1
	ee = m.G1
	if ee == bC {
		aI = c
		aJ = ab
		aK = bC
		goto d
	}
	aH = ed
	goto a2
a3:
	ac = aH
	goto b
a4:
	m.StepsLeft = b - 1
	eh = Fn5942(m, t, C)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		aI = t
		aJ = ab
		aK = 2
		goto d
	}
	bD = eh
	goto a5
a6:
	ac = bD
	goto b
N:
	aN = g + 1
	ev = base.B2i32(k != aN)
	if k != aN {
		f = aC
		g = aN
		a8 = ev
		l = aD
		w = aM
		n = aE
		a9 = A
		goto v
	}
	goto O
Q:
	m.StepsLeft = b
	return bE
}
func Fn3565(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, au, av, aw, ax, ay, y, az, aA, aB, aC, c, V, p, k, aD int32
	var aE, aF, aG, aH, aI, aJ, l, aK, z, aL, W, X, aM, A, aN, Y int32
	var aO, e, Z, aP, n, aQ, aR, I, aS, aT, aa, J, B, K, aU, ab int32
	var aV, aW, q, aX, aY, ac, o, h, f, aZ, d, a0, ad, a1, a2, a3 int32
	var a4, a5, a6, a7, g, a8, a9, ba, bb, bc, bd, be, ae, bf, af, bg int32
	var bh, bi, ag, bj, bk, ah, ai, bl, bm, bn, bo, bp, bq, aj, br, bs int32
	var bt, bu, bv, ak, al, bw, i, bx, C, by, bz, bA, r, bB, D, bC int32
	var bD, E, L, bE, bF, am, N, O, bG, P, bH, bI, bJ, bK, bL, Q int32
	var bM, bN, bO, F, an, ao, bP, bQ, bR, bS, bT, bU, bV, ap, bW, bX int32
	var R, S, T, bY, aq, bZ, b0, ar, b1, b2, b3, b4, b5, b6, b7, U int32
	var b8, b9, ca, as, cb, G, cc, cd, ce, cf, at, j, cg, s, t, u int32
	var v, w, ch, ci, cj, ck, cl, cm, H, cn, co, cp int32
	x = 0
	au = m.G1
	if au == 2 {
		goto h
	}
	c = l0
	V = x
	p = x
	k = x
i:
	aD = m.G1
	if aD == 2 {
		goto j
	}
	l = x
k:
	aK = m.G1
	if aK != 0 {
		goto l
	}
	z = base.B2i32(c == 0)
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	J = z
	B = p
	K = k
o:
	aU = m.G1
	ab = 0
	if base.B2i32(aU == ab)|base.B2i32(l == ab) != 0 {
		goto p
	}
	q = J
q:
	aX = m.G1
	if aX == 0 {
		goto r
	}
	ac = B
s:
	o = q
	h = ac
	f = K
b:
	aZ = m.G1
	if aZ != 0 {
		goto t
	}
	d = -1
u:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(l == 1) != 0 {
		goto v
	}
	i = h
w:
	bx = m.G1
	if bx == 0 {
		goto x
	}
	C = c
y:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(l == 2) != 0 {
		goto z
	}
	r = f
A:
	bB = m.G1
	if bB == 0 {
		goto B
	}
	N = C
	O = r
C:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
	G = N
E:
	cc = m.G1
	if cc|G == 0 {
		j = d
		goto a
	}
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(l == 4) != 0 {
		goto F
	}
	at = d
G:
	j = at
a:
	cg = m.G1
	if cg == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	aA = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c = az
	V = aC
	p = aA
	k = aB
	goto i
c:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = w
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(H))) = s
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = v
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 16
	m.StepsLeft = b
	return 0
j:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	l = aJ
	goto k
l:
	z = V
	goto m
n:
	if z != 0 {
		o = z
		h = p
		f = k
		goto b
	}
	W = c & 3
	if W != 0 {
		o = W
		h = p
		f = k
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	aM = base.B2i32(X&31 != 12)
	if X&31 != 12 {
		o = aM
		h = p
		f = k
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aN = base.B2i32(A&-2 != 17964816)
	if A&-2 != 17964816 {
		o = A
		h = aN
		f = k
		goto b
	}
	Y = c + 20
	if A&1 == 0 {
		goto I
	}
	e = Y
J:
	Z = 0
	if e != 0 {
		goto K
	}
	n = Z
L:
	aQ = *(*int32)(unsafe.Add(a, _consts[46]))
	if n < aQ {
		goto M
	}
	I = Z
N:
	aS = base.B2i32(I != e)
	if I != e {
		o = n
		h = e
		f = aS
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e+68)))
	aa = *(*int32)(unsafe.Add(a, uint32(aT&16777215<<4)+uint32(_consts[47])))
	if aa != 0 {
		j = n
		goto a
	}
	J = n
	B = e
	K = aa
	goto o
I:
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = aO
	goto J
K:
	aP = *(*int32)(unsafe.Add(a, uint32(e+68)))
	n = aP & 16777215
	goto L
M:
	aR = *(*int32)(unsafe.Add(a, uint32(n<<4)+uint32(_consts[48])))
	I = aR
	goto N
p:
	m.StepsLeft = b - 1
	aV = Fn3566(m, B)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		s = c
		t = J
		u = B
		v = K
		w = 0
		goto c
	}
	q = aV
	goto q
r:
	aY = base.B2i32(0 <= q)
	if 0 <= q {
		j = q
		goto a
	}
	ac = aY
	goto s
t:
	d = o
	goto u
v:
	ad = 0
	a1 = m.G1
	if a1 == 2 {
		goto O
	}
	g = c
P:
	a8 = m.G1
	if a8 == 2 {
		goto Q
	}
	ae = ad
R:
	bf = m.G1
	if bf != 0 {
		goto S
	}
	af = base.B2i32(g == 0)
T:
	bg = m.G1
	if bg == 0 {
		goto U
	}
V:
	bi = m.G1
	ag = 0
	if base.B2i32(bi == ag)|base.B2i32(ae == ag) != 0 {
		goto W
	}
	ah = g
X:
	ai = ah
Y:
	bl = m.G1
	if bl == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = 1
	bw = m.G1
	if bw == al {
		s = c
		t = d
		u = h
		v = f
		w = al
		goto c
	}
	i = ak
	goto w
O:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	g = a7
	goto P
aa:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + aj
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = g
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + aj
	ak = 0
	goto d
Q:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ae = be
	goto R
S:
	af = ad
	goto T
U:
	if af != 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)))
	if bh&31 == 5 {
		ai = g
		goto Y
	}
e:
	goto V
W:
	m.StepsLeft = b - 1
	bj = Fn6095(m, g, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto aa
	}
	ah = bj
	goto X
Z:
	ak = ai
	goto d
x:
	if i == 2 {
		j = d
		goto a
	}
	C = 0
	goto y
z:
	m.StepsLeft = b - 1
	bz = Fn3567(m, i)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		s = C
		t = d
		u = i
		v = f
		w = 2
		goto c
	}
	r = bz
	goto A
B:
	if r < 0 {
		E = C
		L = r
		goto f
	}
	D = r & 16777215
	bC = *(*int32)(unsafe.Add(a, _consts[46]))
	if bC <= D {
		E = 0
		L = D
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(D<<4)+uint32(_consts[48])))
	E = bD
	L = D
f:
	bE = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if bE != 1 {
		j = d
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(E+71))))
	am = bF & 1
	if am != 0 {
		j = d
		goto a
	}
	N = am
	O = L
	goto C
D:
	P = 0
	bH = m.G1
	if bH == 2 {
		goto ab
	}
	F = i
	an = P
	ao = P
ac:
	bP = m.G1
	if bP == 2 {
		goto ad
	}
	ap = P
ae:
	bW = m.G1
	if bW == 0 {
		goto af
	}
	S = an
	T = ao
ag:
	bY = m.G1
	aq = 0
	if base.B2i32(bY == aq)|base.B2i32(ap == aq) != 0 {
		goto ah
	}
	ar = F
ai:
	b1 = m.G1
	if b1 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cb = m.G1
	if cb == 1 {
		s = N
		t = d
		u = i
		v = O
		w = 3
		goto c
	}
	G = as
	goto E
ab:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 12
	bL = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(Q)))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	F = bM
	an = bO
	ao = bN
	goto ac
ak:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(U))) = F
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = S
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 12
	as = 0
	goto g
ad:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ap = bV
	goto ae
af:
	bX = m.G0
	R = bX - 16
	m.G0 = R
	S = R + 12
	T = R
	goto ag
ah:
	m.StepsLeft = b - 1
	bZ = Fn7613(m, F, S)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ak
	}
	ar = bZ
	goto ai
aj:
	m.G0 = T + 16
	as = ar
	goto g
F:
	m.StepsLeft = b - 1
	ce = Fn3568(m, G)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		s = G
		t = d
		u = i
		v = O
		w = 4
		goto c
	}
	at = ce
	goto G
H:
	m.StepsLeft = b
	return j
}
func Fn3842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, aA, aB, aC, aD, aE, d, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var c, I, J, K, L, N, ac, ad, f, aO, aP, aQ, aR, aS, aT, aU int32
	var g, aV, aW, aX, x, h, aY, ae, aZ, a0, O, a1, y, a2, a3, a4 int32
	var z, a5, a6, af, a7, A, a8, a9, B, ba, P, bb, bc, bd, be, bf int32
	var q, bg, bh, bi, bj, bk, Q, R, C, ag, ah, bl, bm, bn, bo, bp int32
	var bq, br, ai, bs, bt, S, aj, bu, bv, bw, T, U, bx, ak, by, bz int32
	var al, bA, bB, bC, bD, bE, bF, bG, r, bH, bI, bJ, am, bK, i, bL int32
	var an, bM, bN, ao, bO, D, bP, E, bQ, bR, ap, j, F, s, G, bS int32
	var V, bT, bU, bV, bW, bX, t, bY, bZ, b0, b1, b2, W, X, H, aq int32
	var ar, b3, b4, b5, b6, b7, b8, b9, as, ca, cb, Y, at, cc, cd, ce int32
	var Z, aa, cf, au, cg, ch, av, ci, cj, ck, cl, cm, cn, co, u, cp int32
	var cq, cr, aw, cs, v, ct, ab, cu, cv, ax, ay, cw, cx, cy, az, cz int32
	var k, l, n, o, p, cA, cB, cC, cD, cE, cF, e, cG, cH, cI int32
	w = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	c = l0
	I = l1
	J = l2
	K = l3
	L = l4
	N = l5
	ac = w
	ad = w
	f = w
f:
	aO = m.G1
	if aO == 2 {
		goto g
	}
	g = w
h:
	aV = m.G1
	if aV == 0 {
		goto i
	}
	x = ac
	h = ad
j:
	aY = m.G1
	ae = 0
	if base.B2i32(aY == ae)|base.B2i32(g == ae) != 0 {
		goto k
	}
	O = x
l:
	a1 = m.G1
	if a1 != 0 {
		goto m
	}
	y = base.B2i32(O&-3 == 0)
n:
	a2 = m.G1
	if a2 == 0 {
		goto o
	}
	z = y
p:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	A = z
r:
	a8 = m.G1
	if a8 == 0 {
		goto s
	}
	B = A
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(g == 2) != 0 {
		goto u
	}
	i = B
v:
	bL = m.G1
	if bL == 0 {
		goto w
	}
	D = f
x:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
	ap = c
z:
	j = ap
	F = i
	s = h
	G = D
b:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(g == 4) != 0 {
		goto A
	}
	v = s
B:
	ct = m.G1
	if ct == 0 {
		goto C
	}
	ay = F
D:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(g == 5) != 0 {
		goto E
	}
	az = j
F:
	cz = m.G1
	if cz == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 36
	aE = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aF
	I = aN
	J = aG
	K = aH
	L = aI
	N = aJ
	ac = aK
	ad = aL
	f = aM
	goto f
a:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = p
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = o
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 36
	m.StepsLeft = b
	return 0
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	g = aU
	goto h
i:
	aW = *(*int32)(unsafe.Add(a, _consts[49]))
	aX = *(*int32)(unsafe.Add(a, _consts[50]))
	x = aX
	h = aW
	goto j
k:
	m.StepsLeft = b - 1
	aZ = Fn6074(m, c, x)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		k = c
		l = x
		n = h
		o = f
		p = 0
		goto a
	}
	O = aZ
	goto l
m:
	y = O
	goto n
o:
	if y != 0 {
		a4 = *(*int32)(unsafe.Add(a, _consts[51]))
		z = a4
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[50]))
	j = c
	F = y
	s = a3
	G = f
	goto b
q:
	m.StepsLeft = b - 1
	a6 = Fn6074(m, c, z)
	a = m.M
	b = m.StepsLeft
	af = 1
	a7 = m.G1
	if a7 == af {
		k = c
		l = z
		n = h
		o = f
		p = af
		goto a
	}
	A = a6
	goto r
s:
	if A&-3 == 0 {
		j = c
		F = A
		s = h
		G = f
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[49]))
	B = a9
	goto t
u:
	P = 0
	bb = m.G1
	if bb == 2 {
		goto H
	}
	Q = B
	R = 48
	C = 17964976
	ag = P
	ah = P
I:
	bl = m.G1
	if bl == 2 {
		goto J
	}
	ai = P
K:
	bs = m.G1
	if bs == 0 {
		goto L
	}
	T = ag
	U = ah
M:
	bx = m.G1
	ak = 0
	if base.B2i32(bx == ak)|base.B2i32(ai == ak) != 0 {
		goto N
	}
	al = C
O:
	bA = m.G1
	if bA == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bK = m.G1
	if bK == 1 {
		k = c
		l = B
		n = h
		o = f
		p = 2
		goto a
	}
	i = am
	goto v
H:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 20
	bf = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	bh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+16))
	Q = bg
	R = bh
	C = bi
	ag = bk
	ah = bj
	goto I
Q:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Q
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = T
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 20
	am = 0
	goto c
J:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ai = br
	goto K
L:
	bt = m.G0
	S = bt - 16
	m.G0 = S
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aj
	bu = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+328)))
	T = bw
	U = S
	goto M
N:
	m.StepsLeft = b - 1
	by = Fn4473(m, T, Q, R, C)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto Q
	}
	al = by
	goto O
P:
	m.G0 = U + 16
	am = al
	goto c
w:
	an = i + 20
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if bM&1 != 0 {
		goto R
	}
	bN = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = bN
S:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 10
	bO = *(*int32)(unsafe.Add(a, _consts[52]))
	D = bO
	goto x
R:
	ao = an
	goto S
y:
	E = 0
	m.StepsLeft = b - 1
	bQ = Fn3844(m, i, c, D, E, E, E, 2, E)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		k = c
		l = i
		n = h
		o = D
		p = 3
		goto a
	}
	ap = bQ
	goto z
A:
	V = 0
	bT = m.G1
	if bT == 2 {
		goto T
	}
	W = s
	X = 48
	H = 17964976
	aq = V
	ar = V
U:
	b3 = m.G1
	if b3 == 2 {
		goto V
	}
	as = V
W:
	ca = m.G1
	if ca == 0 {
		goto X
	}
	Z = aq
	aa = ar
Y:
	cf = m.G1
	au = 0
	if base.B2i32(cf == au)|base.B2i32(as == au) != 0 {
		goto Z
	}
	av = H
aa:
	ci = m.G1
	if ci == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cs = m.G1
	if cs == 1 {
		k = j
		l = F
		n = s
		o = G
		p = 4
		goto a
	}
	v = aw
	goto B
T:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 20
	bX = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	W = bY
	X = bZ
	H = b0
	aq = b2
	ar = b1
	goto U
ac:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = Z
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 20
	aw = 0
	goto d
V:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	as = b9
	goto W
X:
	cb = m.G0
	Y = cb - 16
	m.G0 = Y
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = at
	cc = *(*int32)(unsafe.Add(a, uint32(at+28)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+12)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+328)))
	Z = ce
	aa = Y
	goto Y
Z:
	m.StepsLeft = b - 1
	cg = Fn4473(m, Z, W, X, H)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto ac
	}
	av = cg
	goto aa
ab:
	m.G0 = aa + 16
	aw = av
	goto d
C:
	ab = v + 20
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(v+16))))
	if cu&1 != 0 {
		goto ad
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ab)))
	ax = cv
ae:
	*(*int32)(unsafe.Add(a, uint32(ax))) = 10
	ay = ab
	goto D
ad:
	ax = ab
	goto ae
E:
	m.StepsLeft = b - 1
	cx = Fn3844(m, v, j, I, J, K, L, 2, N)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		k = j
		l = ay
		n = v
		o = G
		p = 5
		goto a
	}
	az = cx
	goto F
G:
	m.StepsLeft = b
	return az
}
func Fn3851(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aM, aN, aO, aP, aQ, o, aR, aS, aT, aU, aV, aW, d, e, P int32
	var Q, B, R, aX, aY, aZ, a0, a1, a2, a3, f, a4, ag, ah, a5, a6 int32
	var a7, a8, a9, ba, bb, ai, bc, bd, be, bf, bg, bh, bi, aj, bj, bk int32
	var C, bl, ak, al, bm, bn, am, bo, bp, bq, br, bs, bt, an, bu, bv int32
	var bw, bx, by, ao, bz, v, bA, bB, D, bC, S, bD, bE, bF, bG, bH int32
	var w, bI, bJ, bK, bL, bM, T, U, E, ap, aq, bN, bO, bP, bQ, bR int32
	var bS, bT, ar, bU, bV, V, as, bW, bX, bY, W, X, bZ, at, b0, b1 int32
	var au, b2, b3, b4, b5, b6, b7, b8, x, b9, ca, cb, av, aw, cc, p int32
	var cd, ax, ce, cf, ay, y, cg, ch, ci, q, cj, r, ck, F, cl, G int32
	var H, az, c, Y, I, cm, Z, cn, co, cp, cq, cr, J, cs, ct, cu int32
	var cv, aa, K, aA, aB, cw, cx, cy, cz, cA, cB, cC, aC, cD, cE, ab int32
	var aD, ac, ad, cF, aE, aF, cG, cH, aG, cI, cJ, cK, cL, cM, cN, cO int32
	var L, cP, cQ, cR, aH, cS, s, cT, cU, cV, cW, cX, aI, z, t, g int32
	var cY, cZ, N, c0, O, c1, c2, ae, c3, af, aJ, aK, c4, aL, c5, c6 int32
	var h, i, j, k, l, n, c7, c8, c9, da, db, dc, u, dd, de, df int32
	var dg float64
	A = 0
	aM = m.G1
	if aM == 2 {
		goto g
	}
	d = l0
	e = l1
	P = l2
	Q = A
	B = A
	R = A
h:
	aX = m.G1
	if aX == 2 {
		goto i
	}
	f = A
j:
	a4 = m.G1
	ag = 0
	if base.B2i32(a4 == ag)|base.B2i32(f == ag) != 0 {
		goto k
	}
	v = R
l:
	bA = m.G1
	if bA == 0 {
		goto m
	}
	D = Q
n:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(f == 1) != 0 {
		goto o
	}
	p = B
p:
	cd = m.G1
	if cd == 0 {
		goto q
	}
	y = D
r:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 2) != 0 {
		goto s
	}
	q = p
t:
	cj = m.G1
	if cj != 0 {
		goto u
	}
	r = base.B2i32(2 <= uint32(d))
v:
	ck = m.G1
	if ck == 0 {
		goto w
	}
	F = d
x:
	cl = m.G1
	if cl == 0 {
		goto y
	}
	c = F
	Y = e
	I = y
z:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
	s = Y
B:
	cT = m.G1
	if cT == 0 {
		goto C
	}
D:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
	aI = I
F:
	z = c
	t = s
	g = aI
b:
	cY = m.G1
	if cY == 0 {
		goto G
	}
	N = z
H:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
	ae = N
J:
	c3 = m.G1
	if c3 == 0 {
		goto K
	}
	af = ae
	aJ = t
	aK = g
L:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(f == 6) != 0 {
		goto M
	}
N:
	c6 = m.G1
	if c6 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 24
	aQ = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aV = *(*int32)(unsafe.Add(a, uint32(o)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = aR
	e = aW
	P = aS
	Q = aT
	B = aU
	R = aV
	goto h
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = n
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 24
	m.StepsLeft = b
	return 0
i:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	f = a3
	goto j
k:
	ah = 0
	a5 = m.G1
	if a5 == 2 {
		goto P
	}
	ai = ah
Q:
	bc = m.G1
	if bc == 2 {
		goto R
	}
	aj = ah
S:
	bj = m.G1
	if bj == 0 {
		goto T
	}
	C = ai
U:
	bl = m.G1
	ak = 0
	if base.B2i32(bl == ak)|base.B2i32(aj == ak) != 0 {
		goto V
	}
	am = C
W:
	bo = m.G1
	if bo == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bz = m.G1
	if bz == 1 {
		h = d
		i = e
		j = Q
		k = B
		l = R
		n = 0
		goto a
	}
	v = ao
	goto l
P:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ai = bb
	goto Q
Y:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = al
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + an
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = C
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + an
	ao = 0
	goto d
R:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	aj = bi
	goto S
T:
	bk = *(*int32)(unsafe.Add(a, _consts[53]))
	C = bk
	goto U
V:
	al = 0
	m.StepsLeft = b - 1
	bm = Fn6415(m, C, al)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto Y
	}
	am = bm
	goto W
X:
	ao = am
	goto d
m:
	bB = *(*int32)(unsafe.Add(a, _consts[54]))
	D = bB
	goto n
o:
	S = 0
	bD = m.G1
	if bD == 2 {
		goto Z
	}
	T = D
	U = 8
	E = 17965208
	ap = S
	aq = S
aa:
	bN = m.G1
	if bN == 2 {
		goto ab
	}
	ar = S
ac:
	bU = m.G1
	if bU == 0 {
		goto ad
	}
	W = ap
	X = aq
ae:
	bZ = m.G1
	at = 0
	if base.B2i32(bZ == at)|base.B2i32(ar == at) != 0 {
		goto af
	}
	au = E
ag:
	b2 = m.G1
	if b2 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aw = 1
	cc = m.G1
	if cc == aw {
		h = d
		i = e
		j = D
		k = B
		l = v
		n = aw
		goto a
	}
	p = av
	goto p
Z:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 20
	bH = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(w)))
	bJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(w)+16))
	T = bI
	U = bJ
	E = bK
	ap = bM
	aq = bL
	goto aa
ai:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(x))) = T
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = W
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 20
	av = 0
	goto e
ab:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	ar = bT
	goto ac
ad:
	bV = m.G0
	V = bV - 16
	m.G0 = V
	as = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = as
	bW = *(*int32)(unsafe.Add(a, uint32(as+28)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+12)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+328)))
	W = bY
	X = V
	goto ae
af:
	m.StepsLeft = b - 1
	b0 = Fn4473(m, W, T, U, E)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto ai
	}
	au = b0
	goto ag
ah:
	m.G0 = X + 16
	av = au
	goto e
q:
	ax = p + 20
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(p+16))))
	if ce&1 != 0 {
		goto aj
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = cf
ak:
	*(*int32)(unsafe.Add(a, uint32(ay))) = 10
	y = 2
	goto r
aj:
	ay = ax
	goto ak
s:
	m.StepsLeft = b - 1
	ch = Fn3925(m, p, v)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		h = d
		i = e
		j = y
		k = p
		l = v
		n = 2
		goto a
	}
	q = ch
	goto t
u:
	r = v
	goto v
w:
	if r != 0 {
		af = d
		aJ = e
		aK = y
		goto L
	}
	F = base.B2i32(d == 0)
	goto x
y:
	if F != 0 {
		z = F
		t = e
		g = y
		goto b
	}
	G = 2
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	az = base.B2i32(H == G)
	if H == G {
		z = H
		t = az
		g = G
		goto b
	}
	c = H
	Y = az
	I = G
	goto z
A:
	Z = 0
	cn = m.G1
	if cn == 2 {
		goto al
	}
	aa = c
	K = 3569
	aA = Z
	aB = Z
am:
	cw = m.G1
	if cw == 2 {
		goto an
	}
	aC = Z
ao:
	cD = m.G1
	if cD == 0 {
		goto ap
	}
	ac = aA
	ad = aB
aq:
	cF = m.G1
	aE = 0
	if base.B2i32(cF == aE)|base.B2i32(aC == aE) != 0 {
		goto ar
	}
	aG = K
as:
	cI = m.G1
	if cI == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cS = m.G1
	if cS == 1 {
		h = c
		i = Y
		j = I
		k = q
		l = r
		n = 3
		goto a
	}
	s = aH
	goto B
al:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 16
	cr = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(J)))
	ct = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aa = cs
	K = ct
	aA = cv
	aB = cu
	goto am
au:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = aF
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aa
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ac
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 16
	aH = 0
	goto f
an:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	aC = cC
	goto ao
ap:
	cE = m.G0
	ab = cE - 16
	m.G0 = ab
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aD
	ac = aD
	ad = ab
	goto aq
ar:
	aF = 0
	m.StepsLeft = b - 1
	cG = Fn8634(m, ac, aa, K, aF)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto au
	}
	aG = cG
	goto as
at:
	m.G0 = ad + 16
	aH = aG
	goto f
C:
	if s != 0 {
		goto av
	}
	if c == 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(c)))
	if cU&31 != 4 {
		goto c
	}
	dg = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if base.F64_ne(dg, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto c
	}
	z = c
	t = s
	g = c
	goto b
av:
	z = c
	t = s
	g = c
	goto b
c:
	goto D
E:
	m.StepsLeft = b - 1
	cW = Fn6097(m, c)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		h = c
		i = s
		j = I
		k = q
		l = r
		n = 4
		goto a
	}
	aI = cW
	goto F
G:
	cZ = *(*int32)(unsafe.Add(a, _consts[52]))
	N = cZ
	goto H
I:
	O = 0
	m.StepsLeft = b - 1
	c1 = Fn3844(m, P, q, N, O, O, O, g, O)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		h = N
		i = t
		j = g
		k = q
		l = r
		n = 5
		goto a
	}
	ae = c1
	goto J
K:
	m.StepsLeft = b
	return ae
M:
	aL = 1
	m.StepsLeft = b - 1
	Fn8600(m, af, 0, aL)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == aL {
		h = af
		i = aJ
		j = aK
		k = q
		l = r
		n = 6
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4070(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, a9, ba, bb, bc, bd, f, be, bf, bg, bh, bi, bj, d, e, p int32
	var ap, O, P, bk, bl, bm, bn, bo, bp, bq, g, br, z, bs, bt, bu int32
	var aq, Q, ar, bv, bw, A, B, q, bx, R, by, as, S, bz, bA, bB int32
	var bC, bD, at, bE, bF, h, au, bG, bH, bI, bJ, bK, bL, bM, T, bN int32
	var av, C, aw, bO, D, bP, ax, bQ, bR, U, bS, r, ay, bT, bU, V int32
	var bV, bW, az, bX, aA, bY, aB, aC, aD, bZ, b0, b1, b2, b3, b4, aE int32
	var b5, b6, b7, W, b8, aF, c, E, b9, ca, cb, aG, i, aH, aI, aJ int32
	var cc, s, aK, X, Y, Z, cd, aL, ce, cf, F, aa, aM, aN, cg, aO int32
	var aP, aQ, aR, aS, aT, G, aU, ch, ci, aV, aW, j, H, ab, ac, cj int32
	var aX, ad, k, l, n, ck, cl, aY, ae, aZ, cm, cn, I, co, cp, cq int32
	var a0, cr, cs, J, ct, cu, cv, cw, cx, cy, af, cz, cA, cB, K, ag int32
	var L, cC, cD, cE, cF, cG, cH, cI, ah, cJ, a1, cK, cL, cM, a2, cN int32
	var cO, a3, cP, cQ, cR, cS, cT, cU, ai, cV, cW, cX, a4, cY, a5, cZ int32
	var c0, aj, c1, c2, c3, c4, c5, c6, ak, c7, c8, c9, N, al, am, da int32
	var db, dc, dd, de, df, dg, an, dh, a6, di, dj, dk, a7, dl, dm, a8 int32
	var dn, do, dp, dq, dr, ds, ao, dt, du, dv, dw, dx, t, u, v, w int32
	var x, dy, dz, dA, dB, dC, dD, o, dE, dF, dG int32
	_, _ = cM, dk
	y = 0
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	d = l0
	e = l1
	p = l2
	ap = y
	O = y
	P = y
j:
	bk = m.G1
	if bk == 2 {
		goto k
	}
	g = y
l:
	br = m.G1
	if br != 0 {
		goto m
	}
	z = base.B2i32(d <= 0)
n:
	bs = m.G1
	if bs == 0 {
		goto o
	}
	A = z
	B = O
	q = P
p:
	bx = m.G1
	if bx == 0 {
		goto q
	}
	R = d
r:
	by = m.G1
	as = 0
	if base.B2i32(by == as)|base.B2i32(g == as) != 0 {
		goto s
	}
	aF = A
t:
	c = R
	E = aF
u:
	b9 = m.G1
	if b9 == 0 {
		goto v
	}
	i = c
	aH = E
	aI = B
	aJ = q
w:
	cc = m.G1
	if cc == 0 {
		goto x
	}
	X = aH
	Y = aI
	Z = aJ
y:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
A:
	cf = m.G1
	if cf == 0 {
		goto B
	}
	F = i
	aa = X
	aM = Y
	aN = Z
C:
	cg = m.G1
	if cg == 0 {
		goto D
	}
	aQ = aM
	aR = aN
E:
	aS = F
	aT = aa
	G = aQ
	aU = aR
F:
	ch = m.G1
	if ch != 0 {
		goto G
	}
	ci = *(*int32)(unsafe.Add(a, uint32(G<<2+e)))
	aV = G
	aW = ci
H:
	j = aV
	H = aT
	ab = aU
	ac = aW
I:
	cj = m.G1
	if cj != 0 {
		goto J
	}
	if H == 2 {
		ad = j
		k = ac
		l = ab
		n = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j<<2+e))) = H
	aX = j + 1
K:
	ad = j
	k = ac
	l = ab
	n = aX
c:
	ck = m.G1
	if ck == 0 {
		goto L
	}
	I = ad
M:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
	a0 = I
O:
	cr = m.G1
	if cr == 0 {
		goto P
	}
	J = a0
Q:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
	a5 = J
S:
	cZ = m.G1
	if cZ == 0 {
		goto T
	}
	aj = a5
U:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
W:
	dx = m.G1
	if dx == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 24
	bd = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = be
	e = bj
	p = bf
	ap = bg
	O = bh
	P = bi
	goto j
a:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = x
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = w
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 24
	m.StepsLeft = b
	return 0
k:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	g = bq
	goto l
m:
	z = ap
	goto n
o:
	if z != 0 {
		i = d
		aH = z
		aI = O
		aJ = P
		goto w
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d<<2+e-4)))
	bu = m.G0
	aq = 16
	Q = bu - aq
	m.G0 = Q
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ar
	bv = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	m.StepsLeft = b - 1
	bw = Fn8586(m, bv)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + aq
	A = 2
	B = bt
	q = base.B2i32(bw == 0)
	goto p
q:
	if q != 0 {
		c = d
		E = A
		goto u
	}
	R = d - 1
	goto r
s:
	S = 0
	bz = m.G1
	if bz == 2 {
		goto Y
	}
	h = B
	au = S
Z:
	bG = m.G1
	if bG == 2 {
		goto aa
	}
	T = S
ab:
	bN = m.G1
	if bN == 0 {
		goto ac
	}
	C = au
	aw = S
ad:
	bO = m.G1
	if bO == 0 {
		goto ae
	}
	D = C
af:
	bP = m.G1
	ax = 0
	if base.B2i32(bP == ax)|base.B2i32(T == ax) != 0 {
		goto ag
	}
	U = h
ah:
	bS = m.G1
	if bS == 0 {
		goto ai
	}
	r = U
	ay = D
aj:
	bT = m.G1
	if bT == 0 {
		goto ak
	}
	V = ay
al:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(T == 1) != 0 {
		goto am
	}
	aA = r
an:
	bY = m.G1
	if bY == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b8 = m.G1
	if b8 == 1 {
		t = R
		u = A
		v = B
		w = q
		x = 0
		goto a
	}
	aF = W
	goto t
Y:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 8
	bD = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(at)))
	bF = *(*int32)(unsafe.Add(a, uint32(at)+4))
	h = bE
	au = bF
	goto Z
d:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aD
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 8
	W = 0
	goto b
aa:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	T = bM
	goto ab
ac:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	C = av
	aw = av & 32768
	goto ad
ae:
	if aw != 0 {
		r = h
		ay = C
		goto aj
	}
	D = int32(uint32(C)>>16) & 15
	goto af
ag:
	m.StepsLeft = b - 1
	bQ = Fn4744(m, h, D)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		aB = h
		aC = D
		aD = 0
		goto d
	}
	U = bQ
	goto ah
ai:
	W = U
	goto b
ak:
	bU = *(*int32)(unsafe.Add(a, uint32(r+28)))
	V = bU
	goto al
am:
	m.StepsLeft = b - 1
	bW = Fn4744(m, r, V)
	a = m.M
	b = m.StepsLeft
	az = 1
	bX = m.G1
	if bX == az {
		aB = r
		aC = V
		aD = az
		goto d
	}
	aA = bW
	goto an
ao:
	W = aA
	goto b
v:
	ca = base.B2i32(uint32(c) < 4)
	if uint32(c) < 4 {
		F = c
		aa = E
		aM = ca
		aN = q
		goto C
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c<<2+e-4)))
	if cb&-3 != 0 {
		goto ap
	}
	aG = 0
aq:
	aS = c
	aT = E
	G = c - 2
	aU = aG
	goto F
ap:
	aG = 6
	goto aq
x:
	s = 0
	aK = 2
	if s <= i {
		ad = i
		k = aK
		l = s
		n = s
		goto c
	}
	X = s
	Y = aK
	Z = s
	goto y
z:
	m.StepsLeft = b - 1
	Fn8600(m, i, 0, -1)
	a = m.M
	b = m.StepsLeft
	aL = 1
	ce = m.G1
	if ce == aL {
		t = i
		u = X
		v = Y
		w = Z
		x = aL
		goto a
	}
	goto A
B:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aO = 0
	aP = 2
	if F != 3 {
		j = F
		H = aa
		ab = aO
		ac = aP
		goto I
	}
	aQ = aP
	aR = aO
	goto E
G:
	aV = aS
	aW = G
	goto H
J:
	aX = H
	goto K
L:
	cl = m.G0
	aY = 16
	ae = cl - aY
	m.G0 = ae
	aZ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aZ
	cm = *(*int32)(unsafe.Add(a, uint32(aZ+8)))
	m.StepsLeft = b - 1
	cn = Fn8586(m, cm)
	a = m.M
	b = m.StepsLeft
	m.G0 = ae + aY
	I = base.B2i32(cn != 0)
	goto M
N:
	m.StepsLeft = b - 1
	cp = Fn8696(m, n, e, I)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		t = I
		u = n
		v = k
		w = l
		x = 2
		goto a
	}
	a0 = cp
	goto O
P:
	cs = *(*int32)(unsafe.Add(a, _consts[55]))
	J = cs
	goto Q
R:
	cu = m.G1
	if cu == 2 {
		goto ar
	}
	K = p
	ag = J
	L = k
as:
	cC = m.G1
	if cC == 2 {
		goto at
	}
	ah = 0
au:
	cJ = m.G1
	a1 = 0
	if base.B2i32(cJ == a1)|base.B2i32(ah == a1) != 0 {
		goto av
	}
aw:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(ah == 1) != 0 {
		goto ax
	}
ay:
	cO = m.G1
	if cO == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cY = m.G1
	if cY == 1 {
		t = J
		u = n
		v = k
		w = l
		x = 3
		goto a
	}
	a5 = a4
	goto S
ar:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 12
	cy = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(af)))
	cA = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(af)+8))
	K = cz
	ag = cA
	L = cB
	goto as
f:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = a3
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = K
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = L
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 12
	a4 = 0
	goto e
at:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	ah = cI
	goto au
av:
	m.StepsLeft = b - 1
	Fn8497(m, K)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		a3 = 0
		goto f
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	cM = Fn8500(m, K, ag, L)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cN = m.G1
	if cN == a2 {
		a3 = a2
		goto f
	}
	goto ay
az:
	a4 = L
	goto e
T:
	c0 = *(*int32)(unsafe.Add(a, _consts[56]))
	aj = c0
	goto U
V:
	c2 = m.G1
	if c2 == 2 {
		goto aA
	}
	N = p
	al = aj
	am = l
aB:
	da = m.G1
	if da == 2 {
		goto aC
	}
	an = 0
aD:
	dh = m.G1
	a6 = 0
	if base.B2i32(dh == a6)|base.B2i32(an == a6) != 0 {
		goto aE
	}
aF:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(an == 1) != 0 {
		goto aG
	}
aH:
	dm = m.G1
	if dm == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dw = m.G1
	if dw == 1 {
		t = aj
		u = n
		v = k
		w = l
		x = 4
		goto a
	}
	goto W
aA:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 12
	c6 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	c8 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	N = c7
	al = c8
	am = c9
	goto aB
h:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = a8
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = N
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = am
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	goto g
aC:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	an = dg
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn8497(m, N)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		a8 = 0
		goto h
	}
	goto aF
aG:
	m.StepsLeft = b - 1
	dk = Fn8500(m, N, al, am)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dl = m.G1
	if dl == a7 {
		a8 = a7
		goto h
	}
	goto aH
X:
	m.StepsLeft = b
	return p
}
func Fn4082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, b1, b2, b3, b4, b5, R, b6, b7, b8, b9, e, d, bc, bd, ca int32
	var cb, cc, cd, ce, cf, cg, h, ch, ci, aw, x, S, cj, ck, cl, be int32
	var ax, bf, cm, cn, y, bg, co, bh, cp, bi, ay, cq, cr, cs, ct, cu int32
	var bj, cv, cw, s, bk, cx, cy, cz, cA, cB, cC, cD, az, cE, bl, T int32
	var bm, cF, U, cG, bn, cH, cI, aA, cJ, z, bo, cK, cL, aB, cM, cN int32
	var bp, cO, bq, cP, br, bs, bt, cQ, cR, cS, cT, cU, cV, bu, cW, cX int32
	var cY, aC, cZ, V, c0, bv, bw, c1, bx, c2, W, i, c3, by, c4, aD int32
	var X, c5, aE, c6, c7, bz, c, aF, j, c8, A, c9, bA, bB, aG, da int32
	var aH, db, dc, dd, de, df, aI, dg, dh, di, Y, bC, aJ, dj, dk, dl int32
	var dm, dn, do, dp, Z, dq, dr, bD, B, ds, bE, dt, du, C, dv, aa int32
	var dw, ab, dx, dy, dz, ac, dA, bF, dB, dC, ad, dD, dE, dF, aK, dG int32
	var dH, dI, aL, aM, aN, dJ, dK, dL, dM, dN, dO, aO, dP, dQ, dR, dS int32
	var dT, dU, bG, D, bH, bI, dV, ae, dW, dX, dY, dZ, d0, af, d1, d2 int32
	var d3, d4, f, bJ, bK, l, d5, d6, d7, d8, d9, ea, eb, E, ec, ed int32
	var aP, g, t, ee, bL, bM, bN, ag, ah, ef, bO, eg, eh, u, ei, ej int32
	var F, G, ek, el, bP, em, ai, en, eo, ep, v, H, I, eq, er, es int32
	var aQ, aR, aS, et, eu, ev, aT, ew, ex, ey, aj, ak, al, am, ez, eA int32
	var eB, eC, eD, eE, an, eF, eG, eH, bQ, eI, ao, eJ, eK, aU, eL, J int32
	var eM, eN, eO, eP, eQ, K, eR, eS, eT, eU, eV, k, aV, bR, aW, aX int32
	var eW, eX, eY, eZ, e0, e1, e2, ap, e3, e4, aY, n, e5, bS, e6, e7 int32
	var aq, e8, bT, aZ, ar, e9, fa, bU, fb, bV, fc, fd, fe, bW, ff, as int32
	var at, L, fg, a0, fh, fi, a1, fj, a2, a3, bX, fk, fl, a4, a5, fm int32
	var bY, fn, fo, fp, a6, a7, a8, a9, ba, fq, fr, fs, ft, fu, fv, N int32
	var fw, fx, fy, fz, bZ, fA, O, fB, b0, fC, fD, w, P, Q, fE, bb int32
	var fF, fG, o, p, q, r, fH, fI, fJ, fK, fL, fM, au, fN, fO, fP int32
	_ = fn
	av = 0
	b1 = m.G1
	if b1 == 2 {
		goto q
	}
	e = l0
	d = l1
	bc = l2
	bd = av
r:
	ca = m.G1
	if ca == 2 {
		goto s
	}
	h = av
t:
	ch = m.G1
	if ch == 0 {
		goto u
	}
	x = bc
	S = bd
v:
	cj = m.G1
	if cj == 0 {
		goto w
	}
	y = S
	bg = av
x:
	co = m.G1
	bh = 0
	if bg&base.B2i32(co == bh) == bh {
		goto y
	}
	bw = y
z:
	c1 = m.G1
	if c1 == 0 {
		goto A
	}
	W = e
	i = bw
B:
	c3 = m.G1
	if c3 == 0 {
		goto C
	}
	aD = W
	X = d
D:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	bz = X
F:
	c = aD
	aF = bz
	j = i
j:
	c8 = m.G1
	if c8 != 0 {
		goto G
	}
	A = base.B2i32(c == 0)
H:
	c9 = m.G1
	if c9 == 0 {
		goto I
	}
	aG = A
J:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(h == 2) != 0 {
		goto K
	}
L:
	dT = m.G1
	dU = m.G1
	if dU != 0 {
		goto M
	}
	bG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	D = bG
	bH = base.B2i32(bG == 2)
N:
	if bH != 0 {
		goto O
	}
	bI = 1
P:
	if bI != 0 {
		goto Q
	}
	aU = D
R:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(h == 4) != 0 {
		goto S
	}
T:
	bZ = aU
U:
	fA = m.G1
	if fA == 0 {
		goto V
	}
	O = bZ
d:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(h == 5) != 0 {
		goto W
	}
X:
	fD = m.G1
	if fD == 0 {
		goto Y
	}
	w = c
	P = O
	Q = j
b:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(h == 6) != 0 {
		goto Z
	}
aa:
	fG = m.G1
	if fG == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 16
	b5 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(R)))
	b7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	e = b6
	d = b7
	bc = b8
	bd = b9
	goto r
a:
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = r
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 4
	fM = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(au))) = o
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = q
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 16
	m.StepsLeft = b
	return 0
s:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	h = cg
	goto t
u:
	ci = m.G0
	aw = ci - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = 2
	x = aw
	S = base.B2i32(e <= 0)
	goto v
w:
	if S != 0 {
		w = e
		P = d
		Q = S
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(e<<2+d-4)))
	cl = m.G0
	be = 16
	ax = cl - be
	m.G0 = ax
	bf = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bf
	cm = *(*int32)(unsafe.Add(a, uint32(bf+8)))
	m.StepsLeft = b - 1
	cn = Fn8586(m, cm)
	a = m.M
	b = m.StepsLeft
	m.G0 = ax + be
	y = ck
	bg = base.B2i32(cn == 0)
	goto x
y:
	cp = m.G1
	bi = 0
	if base.B2i32(cp == bi)|base.B2i32(h == bi) != 0 {
		goto ac
	}
	V = y
ad:
	c0 = m.G1
	if c0 == 0 {
		goto ae
	}
	bw = V
	goto z
ac:
	ay = 0
	cq = m.G1
	if cq == 2 {
		goto af
	}
	s = y
	bk = ay
ag:
	cx = m.G1
	if cx == 2 {
		goto ah
	}
	az = ay
ai:
	cE = m.G1
	if cE == 0 {
		goto aj
	}
	T = bk
	bm = ay
ak:
	cF = m.G1
	if cF == 0 {
		goto al
	}
	U = T
am:
	cG = m.G1
	bn = 0
	if base.B2i32(cG == bn)|base.B2i32(az == bn) != 0 {
		goto an
	}
	aA = s
ao:
	cJ = m.G1
	if cJ == 0 {
		goto ap
	}
	z = aA
	bo = U
aq:
	cK = m.G1
	if cK == 0 {
		goto ar
	}
	aB = bo
as:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(az == 1) != 0 {
		goto at
	}
	bq = z
au:
	cP = m.G1
	if cP == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cZ = m.G1
	if cZ == 1 {
		o = e
		p = d
		q = y
		r = 0
		goto a
	}
	V = aC
	goto ad
af:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 8
	cu = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(bj)))
	cw = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	s = cv
	bk = cw
	goto ag
k:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = bt
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = br
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = bs
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 8
	aC = 0
	goto e
ah:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	az = cD
	goto ai
aj:
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	T = bl
	bm = bl & 32768
	goto ak
al:
	if bm != 0 {
		z = s
		bo = T
		goto aq
	}
	U = int32(uint32(T)>>16) & 15
	goto am
an:
	m.StepsLeft = b - 1
	cH = Fn4744(m, s, U)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		br = s
		bs = U
		bt = 0
		goto k
	}
	aA = cH
	goto ao
ap:
	aC = aA
	goto e
ar:
	cL = *(*int32)(unsafe.Add(a, uint32(z+28)))
	aB = cL
	goto as
at:
	m.StepsLeft = b - 1
	cN = Fn4744(m, z, aB)
	a = m.M
	b = m.StepsLeft
	bp = 1
	cO = m.G1
	if cO == bp {
		br = z
		bs = aB
		bt = bp
		goto k
	}
	bq = cN
	goto au
av:
	aC = bq
	goto e
ae:
	bv = e - 1
	if bv != 0 {
		W = bv
		i = V
		goto B
	}
	w = 0
	P = d
	Q = V
	goto b
A:
	bx = base.B2i32(e != 1)
	if e != 1 {
		w = e
		P = d
		Q = bx
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	c = c2
	aF = d
	j = bx
	goto j
C:
	if W != 1 {
		w = W
		P = d
		Q = i
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	c4 = base.B2i32(i == 2)
	if i == 2 {
		c = by
		aF = c4
		j = i
		goto j
	}
	aD = by
	X = x + 12
	goto D
E:
	aE = 1
	m.StepsLeft = b - 1
	c6 = Fn3476(m, i, 18719044, aE, X)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == aE {
		o = aD
		p = X
		q = i
		r = aE
		goto a
	}
	bz = c6
	goto F
G:
	A = aF
	goto H
I:
	if A != 0 {
		O = A
		goto d
	}
	if c&3 != 0 {
		O = A
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	bB = base.B2i32(bA&31 != 5)
	if bA&31 != 5 {
		O = bB
		goto d
	}
	aG = bB
	goto J
K:
	aH = 0
	db = m.G1
	if db == 2 {
		goto aw
	}
	Y = c
	bC = aH
	aJ = aH
ax:
	dj = m.G1
	if dj == 2 {
		goto ay
	}
	Z = aH
az:
	dq = m.G1
	if dq == 0 {
		goto aA
	}
	B = bC
aB:
	ds = m.G1
	bE = 0
	if base.B2i32(ds == bE)|base.B2i32(Z == bE) != 0 {
		goto aC
	}
	C = Y
aD:
	dv = m.G1
	if dv != 0 {
		goto aE
	}
	aa = base.B2i32(C == -1)
aF:
	dw = m.G1
	if dw == 0 {
		goto aG
	}
	ac = C
aH:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(Z == 1) != 0 {
		goto aI
	}
aJ:
	dC = m.G1
	if dC == 0 {
		goto aK
	}
	ad = ac
l:
	dD = m.G1
	if dD == 0 {
		goto aL
	}
	aK = ad
aM:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(Z == 2) != 0 {
		goto aN
	}
aO:
	dI = m.G1
	if dI == 0 {
		goto aP
	}
m:
	dS = m.G1
	if dS == 1 {
		o = c
		p = aG
		q = j
		r = 2
		goto a
	}
	goto L
aw:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 12
	df = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(aI)))
	dh = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	di = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	Y = dg
	bC = di
	aJ = dh
	goto ax
f:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = aN
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = aM
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 12
	goto m
ay:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	Z = dp
	goto az
aA:
	dr = m.G0
	bD = dr - 16
	m.G0 = bD
	B = bD
	goto aB
aC:
	m.StepsLeft = b - 1
	dt = Fn3567(m, Y)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		aL = Y
		aM = aJ
		aN = 0
		goto f
	}
	C = dt
	goto aD
aE:
	aa = aJ
	goto aF
aG:
	if aa != 0 {
		dz = *(*int32)(unsafe.Add(a, _consts[5]))
		ac = dz
		goto aH
	}
	if 3 <= uint32(C) {
		goto aQ
	}
aR:
	m.G0 = B + 16
	goto m
aQ:
	m.StepsLeft = b - 1
	ab = Fn3574(m, C)
	a = m.M
	b = m.StepsLeft
	dx = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if dx != 1 {
		ad = ab
		goto l
	}
	m.StepsLeft = b - 1
	dy = Fn3564(m, ab)
	a = m.M
	b = m.StepsLeft
	if dy != 0 {
		ad = ab
		goto l
	}
	goto aR
aI:
	m.StepsLeft = b - 1
	Fn3992(m, ac, 16798089, 0)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dB = m.G1
	if dB == bF {
		aL = ac
		aM = aa
		aN = bF
		goto f
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	dE = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	*(*int32)(unsafe.Add(a, uint32(B))) = dE
	dF = *(*int32)(unsafe.Add(a, _consts[57]))
	aK = dF
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn3992(m, aK, 16816847, B)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		aL = aK
		aM = aa
		aN = 2
		goto f
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	D = aG
	bH = j
	goto N
O:
	bI = dT
	goto P
Q:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(h == 3) != 0 {
		goto aS
	}
	ao = D
aT:
	eJ = m.G1
	if eJ == 0 {
		goto aU
	}
aV:
	aU = ao
	goto R
aS:
	ae = 0
	dW = m.G1
	if dW == 2 {
		goto aW
	}
	f = D
	bJ = ae
	bK = ae
	l = ae
aX:
	d5 = m.G1
	if d5 == 2 {
		goto aY
	}
	E = ae
aZ:
	ec = m.G1
	if ec == 0 {
		goto a0
	}
	g = bJ
	t = bK
a1:
	ee = m.G1
	if ee == 0 {
		goto a2
	}
	ag = f
	ah = t
a3:
	ef = m.G1
	bO = 0
	if base.B2i32(ef == bO)|base.B2i32(E == bO) != 0 {
		goto a4
	}
	u = ag
a5:
	ei = m.G1
	if ei == 0 {
		goto a6
	}
	F = ah
	G = l
a7:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(E == 1) != 0 {
		goto a8
	}
	ai = u
a9:
	en = m.G1
	if en == 0 {
		goto ba
	}
	v = ai
	H = F
	I = G
g:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(E == 2) != 0 {
		goto bb
	}
bc:
	es = m.G1
	if es == 0 {
		goto bd
	}
	aQ = v
	aR = H
	aS = I
n:
	et = m.G1
	if et == 0 {
		goto be
	}
	aT = aQ
bf:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(E == 3) != 0 {
		goto bg
	}
bh:
	ey = m.G1
	if ey == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eI = m.G1
	if eI == 1 {
		o = c
		p = D
		q = j
		r = 3
		goto a
	}
	ao = bQ
	goto aT
aW:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 16
	d0 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(af)))
	d2 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	d4 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	f = d1
	bJ = d4
	bK = d2
	l = d3
	goto aX
c:
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = am
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD + 4
	eE = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aj
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = al
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 16
	bQ = 0
	goto o
aY:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	E = eb
	goto aZ
a0:
	ed = m.G0
	aP = ed - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = f
	g = aP
	t = base.B2i32(f&255 == 14)
	goto a1
a2:
	if t == 0 {
		goto bj
	}
	bN = t
bk:
	ag = g + 12
	ah = bN
	goto a3
bj:
	if f == 0 {
		v = f
		H = t
		I = l
		goto g
	}
	if f&3 != 0 {
		v = f
		H = t
		I = l
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	bM = base.B2i32(bL&31 != 20)
	if bL&31 != 20 {
		v = f
		H = bM
		I = l
		goto g
	}
	bN = bM
	goto bk
a4:
	m.StepsLeft = b - 1
	eg = Fn7956(m, ag)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		aj = ag
		ak = ah
		al = l
		am = 0
		goto c
	}
	u = eg
	goto a5
a6:
	if u == 0 {
		aQ = u
		aR = ah
		aS = l
		goto n
	}
	ej = *(*int32)(unsafe.Add(a, _consts[58]))
	F = ej
	G = g + 8
	goto a7
a8:
	m.StepsLeft = b - 1
	el = Fn7463(m, F, u, G)
	a = m.M
	b = m.StepsLeft
	bP = 1
	em = m.G1
	if em == bP {
		aj = u
		ak = F
		al = G
		am = bP
		goto c
	}
	ai = el
	goto a9
ba:
	eo = base.B2i32(ai == 0)
	if ai == 0 {
		aQ = eo
		aR = F
		aS = G
		goto n
	}
	ep = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.G0 = g + 16
	bQ = ep
	goto o
bb:
	m.StepsLeft = b - 1
	Fn3995(m, v, 20)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		aj = v
		ak = H
		al = I
		am = 2
		goto c
	}
	goto bc
bd:
	base.Wasm_trap_unreachable()
	for {
	}
be:
	eu = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = eu
	ev = *(*int32)(unsafe.Add(a, _consts[7]))
	aT = ev
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn3992(m, aT, 16995324, g)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		aj = aT
		ak = aR
		al = aS
		am = 3
		goto c
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	eK = *(*int32)(unsafe.Add(a, _consts[59]))
	if int32(uint32(eK)>>(uint(ao)%32))&1 != 0 {
		bZ = ao
		goto U
	}
	goto aV
S:
	J = 0
	eM = m.G1
	if eM == 2 {
		goto bl
	}
	k = c
	aV = J
	bR = J
	aW = J
	aX = J
bm:
	eW = m.G1
	if eW == 2 {
		goto bn
	}
	ap = J
bo:
	e3 = m.G1
	if e3 == 0 {
		goto bp
	}
	n = bR
bq:
	e5 = m.G1
	bS = 0
	if base.B2i32(e5 == bS)|base.B2i32(ap == bS) != 0 {
		goto br
	}
	aq = aV
bs:
	e8 = m.G1
	if e8 == 0 {
		goto bt
	}
	aZ = aW
	ar = aX
bu:
	e9 = m.G1
	if e9 == 0 {
		goto bv
	}
	as = k
	at = aq
	L = aZ
bw:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(ap == 1) != 0 {
		goto bx
	}
	a1 = as
by:
	fj = m.G1
	if fj == 0 {
		goto bz
	}
	a2 = a1
	a3 = at
	bX = L
bA:
	fk = m.G1
	if fk == 0 {
		goto bB
	}
	a4 = a2
	a5 = bX
bC:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(ap == 2) != 0 {
		goto bD
	}
h:
	fp = m.G1
	if fp == 0 {
		goto bE
	}
p:
	fz = m.G1
	if fz == 1 {
		o = c
		p = aU
		q = j
		r = 4
		goto a
	}
	goto T
bl:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 20
	eQ = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = *(*int32)(unsafe.Add(a, uint32(K)))
	eS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	eT = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(K)+16))
	eV = *(*int32)(unsafe.Add(a, uint32(K)+8))
	k = eR
	aV = eV
	bR = eS
	aW = eT
	aX = eU
	goto bm
i:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ba
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(N))) = a6
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = a9
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 20
	goto p
bn:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	ap = e2
	goto bo
bp:
	e4 = m.G0
	aY = e4 - 16
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = k
	n = aY
	goto bq
br:
	m.StepsLeft = b - 1
	e6 = Fn6647(m)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		a6 = k
		a7 = aV
		a8 = aW
		a9 = aX
		ba = 0
		goto i
	}
	aq = e6
	goto bs
bt:
	bT = *(*int32)(unsafe.Add(a, _consts[60]))
	aZ = bT
	ar = base.B2i32(aq == bT)
	goto bu
bv:
	if ar == 0 {
		goto bF
	}
bG:
	bV = k + 16
	fc = *(*int32)(unsafe.Add(a, uint32(k+12)))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if fd&32 != 0 {
		goto bH
	}
	bW = bV
bI:
	ff = *(*int32)(unsafe.Add(a, _consts[61]))
	as = ff
	at = bW
	L = fc
	goto bw
bF:
	fa = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	bU = *(*int32)(unsafe.Add(a, uint32(fa+8)))
	fb = base.B2i32(0 <= bU)
	if 0 <= bU {
		a2 = k
		a3 = aq
		bX = fb
		goto bA
	}
	goto bG
bH:
	fe = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = fe
	goto bI
bx:
	a0 = 1
	m.StepsLeft = b - 1
	fh = Fn9813(m, at, a0, L, as)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == a0 {
		a6 = as
		a7 = at
		a8 = L
		a9 = ar
		ba = a0
		goto i
	}
	a1 = fh
	goto by
bz:
	if uint32(L) <= uint32(a1) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 8
	goto h
bB:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = a2
	fl = *(*int32)(unsafe.Add(a, _consts[62]))
	a4 = fl
	a5 = n + 12
	goto bC
bD:
	bY = 1
	m.StepsLeft = b - 1
	fn = Fn8711(m, a3, a4, bY, a5)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == bY {
		a6 = a4
		a7 = a3
		a8 = a5
		a9 = ar
		ba = 2
		goto i
	}
	goto h
bE:
	m.G0 = n + 16
	goto p
V:
	m.G0 = x + 16
	m.StepsLeft = b
	return 2
W:
	b0 = 5
	m.StepsLeft = b - 1
	Fn3995(m, c, b0)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		o = c
		p = O
		q = j
		r = b0
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bb = 1
	m.StepsLeft = b - 1
	Fn8600(m, w, bb, bb)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == bb {
		o = w
		p = P
		q = Q
		r = 6
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4137(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aQ, aR, aS, aT, aU, s, aV, aW, aX, aY, aZ, e, p, am, t int32
	var q, a0, a1, a2, a3, a4, a5, a6, f, a7, u, a8, z, an, A, R int32
	var a9, ao, ap, ba, bb, bc, bd, be, bf, bg, h, bh, bi, bj, bk, bl int32
	var bm, bn, aq, bo, ar, bp, bq, br, as, bs, bt, at, au, bu, bv, bw int32
	var bx, by, bz, av, bA, bB, bC, bD, bE, aw, bF, o, bG, ax, bH, B int32
	var S, bI, ay, bJ, bK, bL, bM, bN, T, bO, bP, bQ, U, V, az, bR int32
	var bS, bT, bU, bV, bW, bX, W, bY, bZ, v, b0, C, D, b1, aA, b2 int32
	var b3, aB, b4, E, b5, X, b6, b7, aC, b8, aD, aE, b9, ca, cb, cc int32
	var cd, ce, Y, cf, cg, ch, aF, aG, ci, Z, cj, F, aa, ab, ck, cl int32
	var cm, c, G, H, cn, co, I, w, g, cp, cq, cr, cs, ct, cu, J int32
	var cv, cw, cx, cy, K, ac, ad, ae, cz, cA, cB, cC, cD, cE, cF, cG int32
	var aH, aI, cH, cI, aJ, cJ, cK, cL, cM, cN, cO, cP, L, cQ, cR, cS int32
	var aK, cT, d, cU, cV, N, cW, cX, cY, r, cZ, c0, c1, O, c2, c3 int32
	var af, P, ag, ah, c4, aL, ai, aj, ak, c5, c6, Q, c7, c8, c9, aM int32
	var aN, aO, aP, da, db, al, dc, dd, de, i, j, k, l, n, df, dg int32
	var dh, di, dj, dk, x, dl, dm, dn int32
	y = 0
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	e = l0
	p = l1
	am = y
	t = y
	q = y
j:
	a0 = m.G1
	if a0 == 2 {
		goto k
	}
	f = y
l:
	a7 = m.G1
	if a7 != 0 {
		goto m
	}
	u = 2
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	A = u
	R = t
p:
	a9 = m.G1
	ao = 0
	if base.B2i32(a9 == ao)|base.B2i32(f == ao) != 0 {
		goto q
	}
	o = A
r:
	bG = m.G1
	if bG == 0 {
		goto s
	}
	B = e
	S = R
t:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	Z = B
v:
	cj = m.G1
	if cj == 0 {
		goto w
	}
	F = Z
	aa = o
	ab = S
x:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
z:
	cm = m.G1
	if cm == 0 {
		goto A
	}
	c = F
	G = aa
	H = ab
b:
	cn = m.G1
	if cn == 0 {
		goto B
	}
	I = G
	w = H
	g = q
C:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	d = I
E:
	cU = m.G1
	if cU == 0 {
		goto F
	}
	N = w
G:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	r = N
I:
	cZ = m.G1
	if cZ == 0 {
		goto J
	}
	O = c
K:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	af = O
	P = d
	ag = r
	ah = g
c:
	c4 = m.G1
	if c4 == 0 {
		goto N
	}
	aL = af
	ai = P
	aj = ag
	ak = ah
O:
	c5 = m.G1
	if c5 == 0 {
		goto P
	}
	Q = aL
Q:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 6) != 0 {
		goto R
	}
S:
	c9 = m.G1
	if c9 == 0 {
		goto T
	}
	aM = Q
	aN = ai
	aO = aj
	aP = ak
U:
	da = m.G1
	if da == 0 {
		goto V
	}
	al = aM
W:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 7) != 0 {
		goto X
	}
Y:
	de = m.G1
	if de == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = aV
	p = aZ
	am = aW
	t = aX
	q = aY
	goto j
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = n
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = l
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	m.StepsLeft = b
	return 0
k:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	f = a6
	goto l
m:
	u = am
	goto n
o:
	switch e {
	case 0:
		af = e
		P = u
		ag = t
		ah = q
		goto c
	case 1:
	case 2, 3:
		c = e
		G = u
		H = t
		goto b
	default:
		F = e
		aa = u
		ab = t
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	an = base.B2i32(z == 2)
	if z == 2 {
		c = e
		G = z
		H = an
		goto b
	}
	A = z
	R = an
	goto p
q:
	ap = 0
	ba = m.G1
	if ba == 2 {
		goto aa
	}
	h = A
ab:
	bh = m.G1
	if bh == 2 {
		goto ac
	}
	aq = ap
ad:
	bo = m.G1
	if bo != 0 {
		goto ae
	}
	ar = base.B2i32(h == 0)
af:
	bp = m.G1
	if bp == 0 {
		goto ag
	}
ah:
	br = m.G1
	as = 0
	if base.B2i32(br == as)|base.B2i32(aq == as) != 0 {
		goto ai
	}
	at = h
aj:
	au = at
ak:
	bu = m.G1
	if bu == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bF = m.G1
	if bF == 1 {
		i = e
		j = A
		k = R
		l = q
		n = 0
		goto a
	}
	o = aw
	goto r
aa:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	h = bg
	goto ab
am:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	av = 4
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + av
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = h
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + av
	aw = 0
	goto d
ac:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	aq = bn
	goto ad
ae:
	ar = ap
	goto af
ag:
	if ar != 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if bq&31 == 5 {
		au = h
		goto ak
	}
e:
	goto ah
ai:
	m.StepsLeft = b - 1
	bs = Fn6095(m, h, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		goto am
	}
	at = bs
	goto aj
al:
	aw = au
	goto d
s:
	ax = base.B2i32(o == 2)
	if o == 2 {
		c = e
		G = o
		H = ax
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, _consts[8]))
	B = bH
	S = ax
	goto t
u:
	ay = 0
	bJ = m.G1
	if bJ == 2 {
		goto an
	}
	U = B
	V = o
	az = ay
ao:
	bR = m.G1
	if bR == 2 {
		goto ap
	}
	W = ay
aq:
	bY = m.G1
	if bY == 0 {
		goto ar
	}
	C = V
	D = az
as:
	b1 = m.G1
	aA = 0
	if base.B2i32(b1 == aA)|base.B2i32(W == aA) != 0 {
		goto at
	}
	aB = C
au:
	b4 = m.G1
	if b4 != 0 {
		goto av
	}
	E = D + 8
aw:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(W == 1) != 0 {
		goto ax
	}
	aC = E
ay:
	b8 = m.G1
	if b8 == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = 1
	ci = m.G1
	if ci == aG {
		i = B
		j = o
		k = S
		l = q
		n = aG
		goto a
	}
	Z = aF
	goto v
an:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 12
	bN = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(T)))
	bP = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = bO
	V = bQ
	az = bP
	goto ao
g:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aE
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = U
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = D
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 12
	aF = 0
	goto f
ap:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	W = bX
	goto aq
ar:
	bZ = m.G0
	v = bZ - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = V
	b0 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = b0
	C = v + 8
	D = v
	goto as
at:
	m.StepsLeft = b - 1
	b2 = Fn7605(m, C)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		aD = C
		aE = 0
		goto g
	}
	aB = b2
	goto au
av:
	E = aB
	goto aw
ax:
	X = 1
	m.StepsLeft = b - 1
	b6 = Fn6086(m, X, E, U)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == X {
		aD = E
		aE = X
		goto g
	}
	aC = b6
	goto ay
az:
	m.G0 = D + 16
	aF = aC
	goto f
w:
	m.StepsLeft = b
	return Z
y:
	m.StepsLeft = b - 1
	Fn8600(m, F, 0, 3)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		i = F
		j = aa
		k = ab
		l = q
		n = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	I = co
	w = base.B2i32(c != 1)
	g = p + 4
	goto C
D:
	cq = m.G1
	if cq == 2 {
		goto aA
	}
	K = I
	ac = 3617
	ad = w
	ae = g
aB:
	cz = m.G1
	cA = m.G1
	if cA == 2 {
		goto aC
	}
	aH = 0
aD:
	if base.B2i32(cz == 0)|base.B2i32(aH == 0) != 0 {
		goto aE
	}
	aJ = K
aF:
	cJ = m.G1
	if cJ == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cT = m.G1
	if cT == 1 {
		i = c
		j = I
		k = w
		l = g
		n = 3
		goto a
	}
	d = aK
	goto E
aA:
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
	K = cv
	ac = cw
	ad = cx
	ae = cy
	goto aB
aH:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = aI
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ae
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	aK = 0
	goto h
aC:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aH = cG
	goto aD
aE:
	aI = 0
	m.StepsLeft = b - 1
	cH = Fn8636(m, K, ac, ad, ae, 10, aI)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aH
	}
	aJ = cH
	goto aF
aG:
	aK = aJ
	goto h
F:
	if d == 10 {
		aL = c
		ai = d
		aj = w
		ak = g
		goto O
	}
	cV = *(*int32)(unsafe.Add(a, _consts[4]))
	N = cV
	goto G
H:
	m.StepsLeft = b - 1
	cX = Fn6074(m, d, N)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		i = c
		j = d
		k = N
		l = g
		n = 4
		goto a
	}
	r = cX
	goto I
J:
	if r == 0 {
		aM = c
		aN = d
		aO = r
		aP = g
		goto U
	}
	c0 = base.B2i32(c != 3)
	if c != 3 {
		af = c0
		P = d
		ag = r
		ah = g
		goto c
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	O = c1
	goto K
L:
	m.StepsLeft = b - 1
	Fn4138(m, d, O)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		i = O
		j = d
		k = r
		l = g
		n = 5
		goto a
	}
	goto M
N:
	m.StepsLeft = b
	return P
P:
	c6 = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = c6
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3992(m, Q, 16897583, 0)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = Q
		j = ai
		k = aj
		l = ak
		n = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	db = *(*int32)(unsafe.Add(a, _consts[5]))
	al = db
	goto W
X:
	m.StepsLeft = b - 1
	Fn3992(m, al, 16897615, 0)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		i = al
		j = aN
		k = aO
		l = aP
		n = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4517(m *base.Module, l0 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var g, y, z, A, B, C, h, D, E, F, G, b, q, r, s, H int32
	var I, J, K, L, N, O, t, P, l, f, Q, R, S, T, U, i int32
	var n, d, V, u, W, X, o, Y, j, v, p, Z, w, c, aa, ab int32
	var ac, ad, ae, af, ag, k, ah, ai, aj int32
	var x int64
	g = 0
	y = m.G1
	if y == 2 {
		goto b
	}
	b = l0
	q = g
	r = g
	s = g
c:
	H = m.G1
	if H == 2 {
		goto d
	}
	t = g
e:
	P = m.G1
	if P == 0 {
		goto f
	}
	l = q
	f = s
g:
	Q = m.G1
	if Q == 0 {
		goto h
	}
	i = l
	n = r
	d = f
i:
	V = m.G1
	u = 0
	if base.B2i32(V == u)|base.B2i32(t == u) != 0 {
		goto j
	}
	o = i
k:
	Y = m.G1
	if Y == 0 {
		goto l
	}
	w = d
m:
	c = w
a:
	aa = m.G1
	if aa == 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G2
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(z))) = B - 16
	C = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b = D
	q = E
	r = G
	s = F
	goto c
o:
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = 0
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af + 4
	ag = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(k))) = b
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = n
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj + 16
	m.StepsLeft = e
	return 0
d:
	I = m.G2
	J = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(I))) = K - 4
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	t = O
	goto e
f:
	l = b & 3
	f = 0
	goto g
h:
	if l != 0 {
		c = f
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(b) < uint32(R) {
		c = f
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[64]))
	if uint32(S) < uint32(b) {
		c = f
		goto a
	}
	T = *(*int32)(unsafe.Add(a, _consts[65]))
	U = *(*int32)(unsafe.Add(a, _consts[66]))
	i = U
	n = T
	d = 0
	goto i
j:
	m.StepsLeft = e - 1
	W = Fn9820(m, b, i, n, 4, 2527)
	a = m.M
	e = m.StepsLeft
	X = m.G1
	if X == 1 {
		goto o
	}
	o = W
	goto k
l:
	if o == 0 {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(o)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(j+18))))
	if v == 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if uint32(b) < uint32(p) {
		c = d
		goto a
	}
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(j+16))))
	if uint32(Z*v+p) <= uint32(b) {
		c = d
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(j+8)))
	w = base.B2i32(uint64(x*base.I64_extend_i32_u(b-p)&281474976710655) < uint64(x))
	goto m
n:
	m.StepsLeft = e
	return c
}
func Fn4581(m *base.Module) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP, W, j, X int32
	var k, l, Y, aQ, aR, aS, aT, aU, aV, aW, n, aX, aY, D, Z, aZ int32
	var o, b, p, a0, q, a1, aa, g, a2, a3, a4, a5, a6, r, a7, a8 int32
	var a9, ba, s, ab, ac, ad, bb, bc, bd, be, bf, bg, bh, ae, bi, bj int32
	var E, af, ag, ah, ai, aj, bk, t, bl, ak, u, al, v, bm, am, bn int32
	var an, ao, ap, aq, ar, bo, F, G, bp, as, bq, br, bs, bt, bu, bv int32
	var bw, bx, w, by, bz, bA, bB, bC, bD, at, au, h, bE, bF, x, bG int32
	var bH, y, bI, bJ, H, bK, av, bL, bM, bN, aw, bO, bP, I, ax, J int32
	var ay, bQ, z, bR, A, bS, bT, az, bU, bV, bW, bX, aA, bY, aB, bZ int32
	var K, i, aC, b0, aD, b1, b2, b3, b4, L, B, N, O, b5, b6, b7 int32
	var b8, b9, ca, C, cb, cc, P, cd, aE, ce, cf, Q, R, S, T, U int32
	var V, cg, ch, ci, cj, ck, cl, f, cm, cn, co int32
	d = 0
	aF = m.G1
	if aF == 2 {
		goto h
	}
	W = d
	j = d
	X = d
	k = d
	l = d
	Y = d
i:
	aQ = m.G1
	if aQ == 2 {
		goto j
	}
	n = d
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	o = W
	b = X
	p = Y
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	q = o
o:
	a1 = m.G1
	aa = 0
	if base.B2i32(a1 == aa)|base.B2i32(n == aa) != 0 {
		goto p
	}
q:
	bC = m.G1
	if bC == 0 {
		goto r
	}
	at = p
s:
	au = q
	h = at
t:
	bE = m.G1
	if bE == 0 {
		goto u
	}
	x = au
v:
	bG = m.G1
	if bG == 0 {
		goto w
	}
x:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
z:
	bP = m.G1
	if bP == 0 {
		goto A
	}
	L = x
	B = j
	N = k
	O = l
B:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(n == 2) != 0 {
		goto C
	}
D:
	b7 = m.G1
	if b7 == 0 {
		goto E
	}
a:
	cf = m.G1
	if cf == 0 {
		goto F
	}
G:
	m.StepsLeft = c
	return
h:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 24
	aJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	W = aK
	j = aL
	X = aM
	k = aP
	l = aN
	Y = aO
	goto i
b:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = V
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = S
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 24
	m.StepsLeft = c
	return
j:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	n = aW
	goto k
l:
	aY = m.G0
	D = aY - 16
	m.G0 = D
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = Z
	aZ = *(*int32)(unsafe.Add(a, _consts[12]))
	o = aZ
	b = D
	p = Z
	goto m
n:
	if o != 0 {
		au = o
		h = p
		goto t
	}
	q = b + 12
	goto o
p:
	g = 0
	a2 = m.G1
	if a2 == 2 {
		goto H
	}
	s = q
	ab = g
	ac = g
	ad = g
I:
	bb = m.G1
	if bb == 2 {
		goto J
	}
	ae = g
K:
	bi = m.G1
	if bi == 0 {
		goto L
	}
	ak = g
	u = ab
	al = ac
	v = ad
M:
	bm = m.G1
	if bm == 0 {
		goto N
	}
	G = al
O:
	bp = m.G1
	as = 0
	if base.B2i32(bp == as)|base.B2i32(ae == as) != 0 {
		goto P
	}
c:
	br = m.G1
	if br == 0 {
		goto Q
	}
d:
	bB = m.G1
	if bB == 1 {
		Q = q
		R = j
		S = k
		T = l
		U = p
		V = 0
		goto b
	}
	goto q
H:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 16
	a6 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(r)+12))
	s = a7
	ab = ba
	ac = a8
	ad = a9
	goto I
R:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(w))) = s
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 16
	goto d
J:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ae = bh
	goto K
L:
	bj = m.G0
	E = bj - 16
	m.G0 = E
	af = *(*int32)(unsafe.Add(a, _consts[68]))
	ag = *(*int32)(unsafe.Add(a, _consts[12]))
	if ag != 0 {
		t = ag
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ah
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	if aj == ai {
		t = ai
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	t = bk
e:
	bl = *(*int32)(unsafe.Add(a, uint32(af+44)))
	ak = base.B2i32(t != bl)
	u = E
	al = t
	v = af
	goto M
N:
	if ak == 0 {
		goto S
	}
	ao = *(*int32)(unsafe.Add(a, _consts[12]))
	if ao != 0 {
		F = ao
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ap
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(ap+28)))
	if ar == aq {
		F = aq
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	F = bo
f:
	G = F
	goto O
S:
	am = v + 48
	bn = *(*int32)(unsafe.Add(a, uint32(am)))
	an = bn + 1
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	*(*int32)(unsafe.Add(a, uint32(s))) = an
	goto c
P:
	m.StepsLeft = c - 1
	Fn9085(m, G, v, s)
	a = m.M
	c = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto R
	}
	goto c
Q:
	m.G0 = u + 16
	goto d
r:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	at = bD
	goto s
u:
	bF = *(*int32)(unsafe.Add(a, _consts[67]))
	x = bF
	goto v
w:
	if x != 0 {
		bM = *(*int32)(unsafe.Add(a, _consts[12]))
		if bM == 0 {
		}
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	bH = *(*int32)(unsafe.Add(a, _consts[12]))
	if bH != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[68]))
	bI = *(*int32)(unsafe.Add(a, uint32(y+184)))
	bJ = *(*int32)(unsafe.Add(a, uint32(y+44)))
	if bI == bJ {
	}
	H = y + 48
	bK = *(*int32)(unsafe.Add(a, uint32(H)))
	av = bK - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = av
	*(*int32)(unsafe.Add(a, uint32(b+12))) = av
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	if bL == 0 {
		goto T
	}
U:
	goto a
T:
	*(*int32)(unsafe.Add(a, uint32(y+44))) = 0
	goto U
y:
	m.StepsLeft = c - 1
	Fn4660(m)
	a = m.M
	c = m.StepsLeft
	aw = 1
	bO = m.G1
	if bO == aw {
		Q = x
		R = j
		S = k
		T = l
		U = h
		V = aw
		goto b
	}
	goto z
A:
	I = 0
	ax = *(*int32)(unsafe.Add(a, _consts[12]))
	if ax == I {
		goto V
	}
	z = ax
W:
	if z != 0 {
		goto X
	}
Y:
	A = z
g:
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if bS == 1 {
		goto Z
	}
aa:
	if A == 0 {
		goto ab
	}
	aA = A + 328
ac:
	bY = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bY
ad:
	K = aB
ae:
	i = K + 16
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	b0 = aC | 8
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(b0)
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	b2 = b1 | 64
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(b2)
	*(*int32)(unsafe.Add(a, uint32(K+1348))) = aD
	b3 = *(*int32)(unsafe.Add(a, _consts[70]))
	b4 = *(*int32)(unsafe.Add(a, _consts[71]))
	L = b4
	B = i
	N = aC
	O = b3
	goto B
af:
	bZ = *(*int32)(unsafe.Add(a, uint32(z+328)))
	K = bZ
	goto ae
V:
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J
	if J == 0 {
		A = I
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(J+28)))
	if ay == 0 {
		A = I
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	z = bQ
	goto W
X:
	bR = *(*int32)(unsafe.Add(a, _consts[15]))
	if bR == 0 {
		goto af
	}
	goto Y
Z:
	bT = *(*int32)(unsafe.Add(a, _consts[68]))
	az = bT + 616
	bU = *(*int32)(unsafe.Add(a, uint32(az)))
	if bU != 0 {
		aA = az
		goto ac
	}
	goto aa
ab:
	bV = *(*int32)(unsafe.Add(a, _consts[68]))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+32)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+328)))
	aB = bX
	goto ad
C:
	m.StepsLeft = c - 1
	Fn4483(m, O, L)
	a = m.M
	c = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		Q = L
		R = B
		S = N
		T = O
		U = h
		V = 2
		goto b
	}
	goto D
E:
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	b9 = N&64 | b8&65463
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(b9)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	ca = *(*int32)(unsafe.Add(a, _consts[12]))
	if ca != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[68]))
	cb = *(*int32)(unsafe.Add(a, uint32(C+184)))
	cc = *(*int32)(unsafe.Add(a, uint32(C+44)))
	if cb == cc {
	}
	P = C + 48
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	aE = cd - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = aE
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aE
	ce = *(*int32)(unsafe.Add(a, uint32(P)))
	if ce == 0 {
		goto ag
	}
ah:
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(C+44))) = 0
	goto ah
F:
	m.G0 = b + 16
	goto G
}
func Fn4597(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ah, ai, aj, ak, al, d, am, an, ao, ap, aq, j, k, D, E int32
	var F, ar, as, at, au, av, aw, ax, t, ay, az, u, v, G, w, H int32
	var aA, l, aB, n, aC, aD, I, aE, aF, aG, aH, J, aI, K, aJ, x int32
	var aK, o, b, y, aL, L, z, A, N, aM, e, O, aN, P, Q, B int32
	var C, R, aO, f, aP, aQ, g, aR, aS, S, aT, aU, aV, aW, T, aX int32
	var U, V, p, q, r, s, aY, W, aZ, a0, X, Y, Z, aa, a1, ab int32
	var a2, a3, ac, ad, ae, af, ag, a4, a5, a6, a7, a8, a9, h, ba, bb int32
	var bc int32
	i = 0
	ah = m.G1
	if ah == 2 {
		goto e
	}
	j = l0
	k = l1
	D = i
	E = i
	F = i
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	t = i
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	o = D
	b = E
	y = F
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	p = j
	q = k
	r = o
	s = y
l:
	aY = m.G1
	W = 0
	if base.B2i32(aY == W)|base.B2i32(t == W) != 0 {
		goto m
	}
n:
	a0 = m.G1
	if a0 == 0 {
		goto o
	}
	X = p
	Y = q
	Z = r
	aa = s
p:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(t == 1) != 0 {
		goto q
	}
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	m.StepsLeft = c
	return
e:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 20
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	j = am
	k = an
	D = aq
	E = ao
	F = ap
	goto f
c:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ag
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ae
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 20
	m.StepsLeft = c
	return
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	t = ax
	goto h
i:
	az = m.G0
	u = az - 32
	m.G0 = u
	v = 0
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	if G == v {
		goto t
	}
	l = G
u:
	if l != 0 {
		goto v
	}
w:
	n = l
d:
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if aC == 1 {
		goto x
	}
y:
	if n == 0 {
		goto z
	}
	J = n + 328
A:
	aI = *(*int32)(unsafe.Add(a, uint32(J)))
	K = aI
B:
	x = K
C:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(x+16))))
	o = aK & 64
	b = u
	y = x
	goto j
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(l+328)))
	x = aJ
	goto C
t:
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = w
	if w == 0 {
		n = v
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(w+28)))
	if H == 0 {
		n = v
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(H+12)))
	l = aA
	goto u
v:
	aB = *(*int32)(unsafe.Add(a, _consts[15]))
	if aB == 0 {
		goto D
	}
	goto w
x:
	aD = *(*int32)(unsafe.Add(a, _consts[68]))
	I = aD + 616
	aE = *(*int32)(unsafe.Add(a, uint32(I)))
	if aE != 0 {
		J = I
		goto A
	}
	goto y
z:
	aF = *(*int32)(unsafe.Add(a, _consts[68]))
	aG = *(*int32)(unsafe.Add(a, uint32(aF+32)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG+328)))
	K = aH
	goto B
k:
	if o != 0 {
		X = j
		Y = k
		Z = o
		aa = y
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	if L != 0 {
		e = L
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	A = 0
	if z == A {
		e = A
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(z+28)))
	if N == 0 {
		e = A
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(N+12)))
	e = aM
b:
	O = e + 156
	aN = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2556
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(O))) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 16
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	if Q == P {
		goto E
	}
	f = Q
F:
	if f == 0 {
		g = f
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, _consts[15]))
	if aP != 0 {
		g = f
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f+328)))
	V = aQ
G:
	p = aN
	q = V
	r = b + 16
	s = e
	goto l
a:
	aR = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if aR == 1 {
		goto H
	}
I:
	if g == 0 {
		goto J
	}
	T = g + 328
K:
	aX = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aX
L:
	V = U
	goto G
E:
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	C = 0
	if B == C {
		g = C
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(B+28)))
	if R == 0 {
		g = C
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(R+12)))
	f = aO
	goto F
H:
	aS = *(*int32)(unsafe.Add(a, _consts[68]))
	S = aS + 616
	aT = *(*int32)(unsafe.Add(a, uint32(S)))
	if aT != 0 {
		T = S
		goto K
	}
	goto I
J:
	aU = *(*int32)(unsafe.Add(a, _consts[68]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+32)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+328)))
	U = aW
	goto L
m:
	m.StepsLeft = c - 1
	Fn4599(m, q, r)
	a = m.M
	c = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		ac = p
		ad = q
		ae = r
		af = s
		ag = 0
		goto c
	}
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(s+156))) = p
	m.G0 = b + 32
	m.StepsLeft = c
	return
q:
	m.StepsLeft = c - 1
	Fn4012(m, 16936550, 0)
	a = m.M
	c = m.StepsLeft
	ab = 1
	a2 = m.G1
	if a2 == ab {
		ac = X
		ad = Y
		ae = Z
		af = aa
		ag = ab
		goto c
	}
	goto r
s:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var I, J, K, L, N, n, O, P, Q, b, t, o, R, S, T, U int32
	var V, W, X, u, Y, Z, v, p, e, aa, ab, ac, ad, ae, af, w int32
	var x, c, q, y, z, r, ag, A, ah, ai, f, aj, ak, al, am, an int32
	var ao, B, g, ap, aq, ar, as, at, au, C, h, av, aw, ax, ay, az int32
	var aA, D, i, aB, aC, aD, aE, aF, aG, E, j, aH, aI, aJ, aK, aL int32
	var aM, F, k, aN, aO, aP, aQ, aR, aS, G, l, aT, aU, aV, aW, aX int32
	var aY, H, aZ, a0, a1, a2, a3, a4, s, a5, a6, a7 int32
	I = m.G1
	if I == 2 {
		goto r
	}
	b = l0
	t = l1
	o = l3
s:
	R = m.G1
	if R == 2 {
		goto t
	}
	u = 0
u:
	Y = m.G1
	Z = m.G1
	if Z != 0 {
		goto v
	}
	v = 4
	p = *(*int32)(unsafe.Add(a, uint32(o+v)))
	e = *(*int32)(unsafe.Add(a, uint32(b+v)))
	if e == 0 {
		goto a
	}
	if e&3 != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if aa&31 != 30 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if ab == 0 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e&-65536)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+36)))
	if ad == p {
		goto i
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p+16))))
	if ae&128 == 0 {
		w = e
		goto w
	}
i:
	af = *(*int32)(unsafe.Add(a, uint32(e+8)))
	w = af
w:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = w
a:
	x = *(*int32)(unsafe.Add(a, uint32(b+16)))
	c = p
	q = x
	y = base.B2i32(x == 0)
x:
	if y != 0 {
		goto y
	}
	z = 1
z:
	r = 0
	ag = m.G1
	if base.B2i32(ag == r)|base.B2i32(u == r) != 0 {
		goto A
	}
	A = r
B:
	if A != 0 {
		goto C
	}
D:
	ai = m.G1
	if ai == 0 {
		goto E
	}
j:
	m.StepsLeft = d
	return
r:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(n)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(n)+8))
	b = O
	t = P
	o = Q
	goto s
F:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 12
	m.StepsLeft = d
	return
t:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	u = X
	goto u
v:
	c = t
	q = o
	y = l2
	goto x
y:
	z = Y
	goto z
A:
	A = z
	goto B
C:
	m.StepsLeft = d - 1
	Fn7979(m, q, c)
	a = m.M
	d = m.StepsLeft
	ah = m.G1
	if ah == 1 {
		goto F
	}
	goto D
E:
	f = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if f == 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj&31 != 30 {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if ak == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	am = *(*int32)(unsafe.Add(a, uint32(al+36)))
	if am == c {
		goto k
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if an&128 == 0 {
		B = f
		goto G
	}
k:
	ao = *(*int32)(unsafe.Add(a, uint32(f+8)))
	B = ao
G:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = B
b:
	g = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if g == 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if ap&31 != 30 {
		goto c
	}
	aq = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if aq == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g&-65536)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+36)))
	if as == c {
		goto l
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if at&128 == 0 {
		C = g
		goto H
	}
l:
	au = *(*int32)(unsafe.Add(a, uint32(g+8)))
	C = au
H:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = C
c:
	h = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if h == 0 {
		goto d
	}
	if h&3 != 0 {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if av&31 != 30 {
		goto d
	}
	aw = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if aw == 0 {
		goto m
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h&-65536)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+36)))
	if ay == c {
		goto m
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if az&128 == 0 {
		D = h
		goto I
	}
m:
	aA = *(*int32)(unsafe.Add(a, uint32(h+8)))
	D = aA
I:
	*(*int32)(unsafe.Add(a, uint32(b+40))) = D
d:
	i = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if i == 0 {
		goto e
	}
	if i&3 != 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if aB&31 != 30 {
		goto e
	}
	aC = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if aC == 0 {
		goto n
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i&-65536)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+36)))
	if aE == c {
		goto n
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aF&128 == 0 {
		E = i
		goto J
	}
n:
	aG = *(*int32)(unsafe.Add(a, uint32(i+8)))
	E = aG
J:
	*(*int32)(unsafe.Add(a, uint32(b+44))) = E
e:
	j = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if j == 0 {
		goto f
	}
	if j&3 != 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if aH&31 != 30 {
		goto f
	}
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if aI == 0 {
		goto o
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j&-65536)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ+36)))
	if aK == c {
		goto o
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aL&128 == 0 {
		F = j
		goto K
	}
o:
	aM = *(*int32)(unsafe.Add(a, uint32(j+8)))
	F = aM
K:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
f:
	k = *(*int32)(unsafe.Add(a, uint32(b+56)))
	if k == 0 {
		goto g
	}
	if k&3 != 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(k)))
	if aN&31 != 30 {
		goto g
	}
	aO = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if aO == 0 {
		goto p
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k&-65536)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP+36)))
	if aQ == c {
		goto p
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aR&128 == 0 {
		G = k
		goto L
	}
p:
	aS = *(*int32)(unsafe.Add(a, uint32(k+8)))
	G = aS
L:
	*(*int32)(unsafe.Add(a, uint32(b+56))) = G
g:
	l = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if l == 0 {
		goto h
	}
	if l&3 != 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if aT&31 != 30 {
		goto h
	}
	aU = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	if aU == 0 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l&-65536)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV+36)))
	if aW == c {
		goto q
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if aX&128 == 0 {
		H = l
		goto M
	}
q:
	aY = *(*int32)(unsafe.Add(a, uint32(l+8)))
	H = aY
M:
	*(*int32)(unsafe.Add(a, uint32(b+52))) = H
h:
	goto j
	goto j
}
func Fn4733(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aQ, aR, aS, aT, aU, f, aV, aW, aX, aY, aZ, a0, c, I, u int32
	var ag, ah, ai, a1, a2, a3, a4, a5, a6, a7, g, a8, a9, aj, J, ba int32
	var ak, d, e, h, bb, v, bc, w, al, am, an, x, K, L, bd, ao int32
	var be, bf, ap, bg, i, aq, n, bh, y, bi, bj, z, bk, bl, bm, bn int32
	var bo, bp, ar, bq, br, A, N, bs, bt, bu, bv, bw, bx, by, bz, as int32
	var bA, bB, at, bC, bD, bE, bF, bG, bH, bI, au, bJ, bK, bL, av, aw int32
	var bM, O, bN, ax, B, ay, bO, C, P, Q, bP, bQ, bR, D, az, aA int32
	var bS, aB, aC, aD, aE, E, aF, F, bT, aG, bU, G, H, bV, bW, bX int32
	var bY, bZ, b0, R, b1, b2, b3, S, T, U, b4, b5, b6, b7, b8, b9 int32
	var ca, cb, aH, cc, cd, ce, cf, cg, ch, ci, cj, V, ck, cl, cm, cn int32
	var W, aI, aJ, aK, co, X, cp, Y, cq, cr, cs, ct, cu, j, cv, cw int32
	var cx, cy, cz, cA, Z, aa, ab, ac, aL, aM, cB, cC, cD, cE, cF, cG int32
	var cH, aN, cI, cJ, ad, aO, ae, af, cK, aP, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, k, cU, cV, cW, cX, cY, o, p, q, r, s, cZ, c0 int32
	var c1, c2, c3, c4, l, c5, c6, c7 int32
	_, _ = cc, cL
	t = 0
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	c = l0
	I = l1
	u = l2
	ag = t
	ah = t
	ai = t
g:
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	g = t
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	d = ag
	e = ah
	h = ai
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	v = I
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	x = c
	K = v
	L = u
o:
	bd = m.G1
	ao = 0
	if base.B2i32(bd == ao)|base.B2i32(g == ao) != 0 {
		goto p
	}
	ap = x
q:
	bg = m.G1
	if bg == 0 {
		goto b
	}
	i = ap
	aq = K
	n = L
r:
	bh = m.G1
	if bh != 0 {
		goto s
	}
	y = base.B2i32(uint32(e) < 4261412864)
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	z = y
v:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	O = z
x:
	bN = m.G1
	if bN == 0 {
		goto y
	}
	C = i
	P = O
	Q = h
z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
B:
	bR = m.G1
	if bR == 0 {
		goto C
	}
	D = C
	az = P
	aA = Q
D:
	bS = m.G1
	if bS == 0 {
		goto E
	}
	aD = az
	aE = aA
F:
	E = D
	aF = aD
	F = aE
G:
	bT = m.G1
	if bT == 0 {
		goto H
	}
	G = aF
	H = n
I:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
K:
	W = E
	aI = G
	aJ = H
	aK = F
L:
	co = m.G1
	if co != 0 {
		goto M
	}
	X = d + 4
N:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
b:
	cY = m.G1
	if cY == 0 {
		goto P
	}
Q:
	m.StepsLeft = b
	return
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aV
	I = a0
	u = aW
	ag = aX
	ah = aY
	ai = aZ
	goto g
a:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = s
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = r
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 24
	m.StepsLeft = b
	return
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	g = a7
	goto i
j:
	a9 = m.G0
	aj = a9 - 16
	m.G0 = aj
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J&32768 == 0 {
		goto R
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ak = ba
S:
	d = aj
	e = J
	h = base.B2i32(ak == 0)
	goto k
R:
	ak = int32(uint32(J)>>16) & 15
	goto S
l:
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	v = base.B2i32(c == 0)
	goto m
n:
	if v == 0 {
		goto T
	}
	am = v
	an = u
U:
	x = d + 4
	K = am
	L = an
	goto o
T:
	w = c & 3
	al = base.B2i32(w|e&2048 == 0)
	if w|e&2048 == 0 {
		i = c
		aq = al
		n = w
		goto r
	}
	am = al
	an = w
	goto U
p:
	m.StepsLeft = b - 1
	be = Fn4734(m, x)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		o = x
		p = K
		q = L
		r = h
		s = 0
		goto a
	}
	ap = be
	goto q
s:
	y = aq
	goto t
u:
	if y != 0 {
		D = i
		az = y
		aA = h
		goto D
	}
	bj = *(*int32)(unsafe.Add(a, _consts[72]))
	z = bj
	goto v
w:
	bl = m.G1
	if bl == 2 {
		goto V
	}
	A = i
	N = z
W:
	bs = m.G1
	bt = m.G1
	if bt == 2 {
		goto X
	}
	as = 0
Y:
	if base.B2i32(bs == 0)|base.B2i32(as == 0) != 0 {
		goto Z
	}
	at = A
aa:
	bC = m.G1
	if bC == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = 1
	bM = m.G1
	if bM == aw {
		o = i
		p = z
		q = n
		r = h
		s = aw
		goto a
	}
	O = av
	goto x
V:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(ar)))
	br = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	A = bq
	N = br
	goto W
ac:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(au))) = A
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = N
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	av = 0
	goto c
X:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	as = bz
	goto Y
Z:
	m.StepsLeft = b - 1
	bA = Fn8484(m, A, N, 2)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto ac
	}
	at = bA
	goto aa
ab:
	av = at
	goto c
y:
	ax = 1
	B = O>>(uint(ax)%32) + ax
	ay = base.B2i32(uint32(B) < 1073741824)
	if uint32(B) < 1073741824 {
		E = i
		aF = ay
		F = B
		goto G
	}
	bO = *(*int32)(unsafe.Add(a, _consts[8]))
	C = bO
	P = ay
	Q = B
	goto z
A:
	m.StepsLeft = b - 1
	Fn3992(m, C, 16805980, 0)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		o = C
		p = P
		q = n
		r = Q
		s = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, uint32(D))) = e + 33554432
	aB = 127
	aC = base.B2i32(uint32(e) < 4227858432)
	if uint32(e) < 4227858432 {
		W = D
		aI = aC
		aJ = n
		aK = aB
		goto L
	}
	aD = aC
	aE = aB
	goto F
H:
	aG = 1
	bU = *(*int32)(unsafe.Add(a, _consts[72]))
	G = bU
	H = F<<(uint(aG)%32) | aG
	goto I
J:
	bW = m.G1
	if bW == 2 {
		goto ad
	}
	S = E
	T = G
	U = H
ae:
	b4 = m.G1
	b5 = m.G1
	if b5 == 2 {
		goto af
	}
	aH = 0
ag:
	if base.B2i32(b4 == 0)|base.B2i32(aH == 0) != 0 {
		goto ah
	}
d:
	cn = m.G1
	if cn == 1 {
		o = E
		p = G
		q = H
		r = F
		s = 3
		goto a
	}
	goto K
ad:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 12
	b0 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(R)))
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	S = b1
	T = b2
	U = b3
	goto ae
ai:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(V))) = S
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 12
	goto d
af:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	aH = cb
	goto ag
ah:
	m.StepsLeft = b - 1
	cc = Fn8500(m, S, T, U)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto ai
	}
	goto d
M:
	X = aI
	goto N
O:
	Y = 0
	cq = m.G1
	if cq == 2 {
		goto aj
	}
	Z = 2616
	aa = X
	ab = 2617
	ac = W
	aL = Y
	aM = Y
ak:
	cB = m.G1
	if cB == 2 {
		goto al
	}
	aN = Y
am:
	cI = m.G1
	if cI == 0 {
		goto an
	}
	ae = aL
	af = aM
ao:
	cK = m.G1
	aP = 0
	if base.B2i32(cK == aP)|base.B2i32(aN == aP) != 0 {
		goto ap
	}
aq:
	cN = m.G1
	if cN == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cX = m.G1
	if cX == 1 {
		o = W
		p = X
		q = aJ
		r = aK
		s = 4
		goto a
	}
	goto b
aj:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 24
	cu = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(j)))
	cw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(j)+20))
	Z = cv
	aa = cw
	ab = cx
	ac = cy
	aL = cA
	aM = cz
	goto ak
as:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ae
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 24
	goto e
al:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aN = cH
	goto am
an:
	cJ = m.G0
	ad = cJ - 16
	m.G0 = ad
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aO
	ae = aO
	af = ad
	goto ao
ap:
	m.StepsLeft = b - 1
	cL = Fn4148(m, ae, Z, aa, ab, ac)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto as
	}
	goto aq
ar:
	m.G0 = af + 16
	goto e
P:
	m.G0 = d + 16
	goto Q
}
func Fn4826(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bO, bP, bQ, bR, bS, B, bT, bU, bV, bW, p, aH, af, ag, bX int32
	var bY, bZ, b0, b1, b2, b3, g, b4, b5, aI, ah, aJ, b6, b7, C, b8 int32
	var b9, ai, aK, ca, aL, cb, cc, D, aM, aN, cd, aO, E, aj, ce, aP int32
	var F, cf, cg, ch, ci, cj, h, ck, cl, cm, cn, co, cp, G, ak, al int32
	var am, an, aQ, cq, cr, cs, ct, cu, cv, cw, aR, cx, cy, ao, cz, aS int32
	var cA, cB, aT, cC, cD, cE, cF, cG, cH, cI, i, cJ, cK, cL, aU, cM int32
	var ap, cN, d, aV, aW, cO, cP, aX, cQ, j, cR, aY, aZ, a0, a1, H int32
	var I, aq, cS, J, cT, cU, cV, cW, cX, k, cY, cZ, c0, c1, c2, c3 int32
	var l, K, L, a2, a3, a4, c4, c5, c6, c7, c8, c9, da, ar, db, dc int32
	var N, a5, a6, dd, de, df, O, q, as, dg, a7, a8, dh, di, e, dj int32
	var dk, a9, n, at, P, au, dl, ba, bb, bc, bd, dm, be, bf, bg, bh int32
	var bi, dn, bj, do, dp, bk, bl, bm, bn, bo, dq, dr, ds, dt, du, dv int32
	var o, dw, dx, dy, bp, bq, dz, c, dA, br, dB, bs, bt, dC, bu, bv int32
	var av, Q, dD, dE, dF, r, dG, dH, aw, dI, bw, R, ax, dJ, bx, dK int32
	var ay, dL, dM, dN, dO, dP, az, dQ, dR, dS, f, by, bz, dT, dU, dV int32
	var dW, dX, dY, dZ, s, d0, bA, aA, t, d1, d2, S, d3, bB, d4, d5 int32
	var aB, d6, bC, T, bD, d7, U, aC, aD, d8, bE, d9, ea, V, u, bF int32
	var eb, bG, bH, bI, bJ, W, bK, aE, ec, bL, ed, X, Y, ee, ef, Z int32
	var bM, bN, eg, eh, ei, aa, ab, ac, ad, ej, ek, el, em, en, eo, aF int32
	var ep, eq, er, es, et, eu, aG, ev, ew, ex, v, w, x, y, z, ey int32
	var ez, eA, eB, eC, eD, ae, eE, eF, eG int32
	_ = eh
	A = 0
	bO = m.G1
	if bO == 2 {
		goto j
	}
	p = l0
	aH = A
	af = A
	ag = A
k:
	bX = m.G1
	if bX == 2 {
		goto l
	}
	g = A
m:
	b4 = m.G1
	if b4 == 0 {
		goto n
	}
	C = aH
o:
	b8 = m.G1
	if b8 == 0 {
		goto p
	}
	E = C
	aj = ag
q:
	ce = m.G1
	aP = 0
	if base.B2i32(ce == aP)|base.B2i32(g == aP) != 0 {
		goto r
	}
	ap = p
s:
	cN = m.G1
	if cN == 0 {
		goto t
	}
	d = ap
	aV = E
	aW = aj
u:
	cO = m.G1
	if cO == 0 {
		goto v
	}
	H = aV
	I = af
	aq = aW
w:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 1) != 0 {
		goto x
	}
	c = H
y:
	dA = m.G1
	if dA == 0 {
		goto z
	}
	av = I
	Q = aq
A:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	r = av
C:
	dG = m.G1
	if dG == 0 {
		goto D
	}
	R = d
	ax = Q
E:
	dJ = m.G1
	if R != 0 {
		goto F
	}
	bx = 1
G:
	if bx == 0 {
		goto c
	}
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
I:
	et = m.G1
	if et == 0 {
		goto J
	}
	aG = R
K:
	ev = m.G1
	if base.B2i32(ev == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
c:
	ex = m.G1
	if ex == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	bU = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(B)+4))
	p = bT
	aH = bW
	af = bV
	ag = bU
	goto k
a:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = z
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = v
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = x
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
	m.StepsLeft = b
	return 0
l:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	g = b3
	goto m
n:
	b5 = m.G0
	aI = 16
	ah = b5 - aI
	m.G0 = ah
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aJ
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	m.StepsLeft = b - 1
	b7 = Fn8587(m, b6)
	a = m.M
	b = m.StepsLeft
	m.G0 = ah + aI
	C = base.B2i32(b7 != 0)
	goto o
p:
	if C != 0 {
		d = p
		aV = C
		aW = ag
		goto u
	}
	b9 = m.G0
	ai = b9 - 16
	m.G0 = ai
	aK = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aK
	ca = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	m.StepsLeft = b - 1
	aL = Fn8604(m, ca)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto N
	}
	D = 0
O:
	m.G0 = ai + 16
	aM = 0
	aN = base.B2i32(D&1 == aM)
	if aN == aM {
		goto P
	}
	m.StepsLeft = b - 1
	cd = Fn7944(m, D)
	a = m.M
	b = m.StepsLeft
	aO = cd
Q:
	E = aO
	aj = aN
	goto q
N:
	cb = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+32)))
	D = cc
	goto O
P:
	aO = D<<8 | 14
	goto Q
r:
	F = 0
	cf = m.G1
	if cf == 2 {
		goto R
	}
	G = p
	ak = E
	al = F
	am = F
	an = 2621
	aQ = F
S:
	cq = m.G1
	if cq == 2 {
		goto T
	}
	aR = F
U:
	cx = m.G1
	if cx == 0 {
		goto V
	}
	ao = aQ
W:
	cz = m.G1
	aS = 0
	if base.B2i32(cz == aS)|base.B2i32(aR == aS) != 0 {
		goto X
	}
	aT = G
Y:
	cC = m.G1
	if cC == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cM = m.G1
	if cM == 1 {
		v = p
		w = E
		x = af
		y = aj
		z = 0
		goto a
	}
	ap = aU
	goto s
R:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 24
	cj = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	cl = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(h)+12))
	co = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cp = *(*int32)(unsafe.Add(a, uint32(h)+20))
	G = ck
	ak = cl
	al = cm
	am = cn
	an = co
	aQ = cp
	goto S
aa:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = an
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ao
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 24
	aU = 0
	goto e
T:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aR = cw
	goto U
V:
	m.StepsLeft = b - 1
	cy = Fn4143(m)
	a = m.M
	b = m.StepsLeft
	ao = cy
	goto W
X:
	m.StepsLeft = b - 1
	cA = Fn3842(m, G, ak, al, am, an, ao)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto aa
	}
	aT = cA
	goto Y
Z:
	aU = aT
	goto e
t:
	m.StepsLeft = b
	return ap
v:
	cP = *(*int32)(unsafe.Add(a, _consts[13]))
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if aX&32768 == 0 {
		goto ab
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(d+28)))
	j = cQ
ac:
	cR = base.B2i32(4 < uint32(j))
	if 4 < uint32(j) {
		aZ = cR
		goto f
	}
	aY = base.B2i32(uint32(j) <= 2)
	if uint32(j) <= 2 {
		aZ = aY
		goto f
	}
	a0 = aY
	a1 = j<<3 + 20
ad:
	H = a1
	I = cP
	aq = a0
	goto w
f:
	a0 = aZ
	a1 = 40
	goto ad
ab:
	j = int32(uint32(aX)>>16) & 15
	goto ac
x:
	J = 0
	cT = m.G1
	if cT == 2 {
		goto ae
	}
	l = I
	K = 8
	L = H
	a2 = J
	a3 = J
	a4 = J
af:
	c4 = m.G1
	if c4 == 2 {
		goto ag
	}
	ar = J
ah:
	db = m.G1
	if db == 0 {
		goto ai
	}
	O = a2
	q = a3
	as = a4
aj:
	dg = m.G1
	a7 = 0
	if base.B2i32(dg == a7)|base.B2i32(ar == a7) != 0 {
		goto ak
	}
	e = L
al:
	dj = m.G1
	dk = m.G1
	if dk != 0 {
		goto am
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if e&3 != 0 {
		at = l
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n&31 != 26 {
		at = n
		goto d
	}
	if n&127002 == 53274 {
		at = n
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n & -131078
	bb = n
	bc = a9
	bd = q
an:
	dm = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	be = bb
	bf = bc
	bg = bd
	bh = base.B2i32(dm&64 == 0)
ao:
	if bh != 0 {
		goto ap
	}
	bi = 1
aq:
	if bi != 0 {
		goto ar
	}
as:
	dp = m.G1
	if dp == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bq = 1
	dz = m.G1
	if dz == bq {
		v = d
		w = H
		x = I
		y = aq
		z = bq
		goto a
	}
	c = bp
	goto y
ae:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 24
	cX = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(k)))
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = cY
	K = c3
	L = cZ
	a2 = c0
	a3 = c1
	a4 = c2
	goto af
h:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = bo
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = as
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 24
	bp = 0
	goto g
ag:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	ar = da
	goto ah
ai:
	dc = m.G0
	N = dc - 16
	m.G0 = N
	a5 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = a5
	a6 = 12
	dd = *(*int32)(unsafe.Add(a, uint32(a5+28)))
	de = *(*int32)(unsafe.Add(a, uint32(dd+a6)))
	df = *(*int32)(unsafe.Add(a, uint32(de+328)))
	O = N
	q = df
	as = N + a6
	goto aj
ak:
	a8 = 1
	m.StepsLeft = b - 1
	dh = Fn4459(m, q, l, K, a8, L, as)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == a8 {
		bk = l
		bl = K
		bm = L
		bn = q
		bo = 0
		goto h
	}
	e = dh
	goto al
am:
	be = l
	bf = K
	bg = q
	bh = l
	goto ao
d:
	P = int32(uint32(a9-12) >> 2)
	au = 127
	dl = base.B2i32(uint32(P) < uint32(au))
	if uint32(P) < uint32(au) {
		goto au
	}
	ba = au
av:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ba<<19 | 1610612736
	bb = at
	bc = P
	bd = dl
	goto an
au:
	ba = P
	goto av
ap:
	bi = dj
	goto aq
ar:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(ar == 1) != 0 {
		goto aw
	}
ax:
	goto as
aw:
	m.StepsLeft = b - 1
	Fn4460(m, e)
	a = m.M
	b = m.StepsLeft
	bj = 1
	do = m.G1
	if do == bj {
		bk = be
		bl = bf
		bm = e
		bn = bg
		bo = bj
		goto h
	}
	goto ax
at:
	m.G0 = O + 16
	bp = e
	goto g
z:
	br = c + 12
	*(*int64)(unsafe.Add(a, uint32(br))) = 2
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bs = 0
	bt = base.B2i32(dB&128 == bs)
	if bt == bs {
		goto ay
	}
	bv = bt
az:
	av = bv
	Q = br
	goto A
ay:
	dC = *(*int32)(unsafe.Add(a, uint32(c)))
	bu = dC | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	bv = bu
	goto az
B:
	m.StepsLeft = b - 1
	dE = Fn4745(m, c, d)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		v = d
		w = c
		x = av
		y = Q
		z = 2
		goto a
	}
	r = dE
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(Q))) = 2
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = dH & -16385
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw&32768 == 0 {
		goto aA
	}
	dI = *(*int32)(unsafe.Add(a, uint32(d+28)))
	bw = dI
aB:
	R = base.B2i32(bw == 0)
	ax = aw
	goto E
aA:
	bw = int32(uint32(aw)>>16) & 15
	goto aB
F:
	bx = dJ
	goto G
H:
	ay = 0
	dL = m.G1
	if dL == 2 {
		goto aC
	}
	f = r
	by = ay
	bz = ay
aD:
	dT = m.G1
	if dT == 2 {
		goto aE
	}
	s = ay
aF:
	d0 = m.G1
	if d0 == 0 {
		goto aG
	}
	aA = by
	t = bz
aH:
	d1 = m.G1
	if d1 == 0 {
		goto aI
	}
	S = aA
aJ:
	d3 = m.G1
	bB = 0
	if base.B2i32(d3 == bB)|base.B2i32(s == bB) != 0 {
		goto aK
	}
	aB = S
aL:
	d6 = m.G1
	if d6 == 0 {
		goto aM
	}
	U = f
	aC = aB
	aD = t
aN:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(s == 1) != 0 {
		goto aO
	}
aP:
	ea = m.G1
	if ea == 0 {
		goto aQ
	}
	V = U
	u = aC
	bF = aD
aR:
	eb = m.G1
	if eb == 0 {
		goto aS
	}
	bI = u
	bJ = bF
aT:
	W = V
	bK = bI
	aE = bJ
aU:
	ec = m.G1
	if ec == 0 {
		goto aV
	}
	X = bK
	Y = aE
aW:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(s == 2) != 0 {
		goto aX
	}
aY:
	Z = W
	bM = X
	bN = Y
aZ:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(s == 3) != 0 {
		goto a0
	}
i:
	es = m.G1
	if es == 1 {
		v = R
		w = c
		x = r
		y = ax
		z = 3
		goto a
	}
	goto I
aC:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 12
	dP = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(az)))
	dR = *(*int32)(unsafe.Add(a, uint32(az)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(az)+4))
	f = dQ
	by = dS
	bz = dR
	goto aD
b:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = ad
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aa
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = ac
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 12
	goto i
aE:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	s = dZ
	goto aF
aG:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	aA = bA
	t = base.B2i32(uint32(bA) < 4261412864)
	goto aH
aI:
	if t != 0 {
		V = f
		u = aA
		bF = t
		goto aR
	}
	d2 = *(*int32)(unsafe.Add(a, _consts[72]))
	S = d2
	goto aJ
aK:
	m.StepsLeft = b - 1
	d4 = Fn8486(m, f, S)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		aa = f
		ab = S
		ac = t
		ad = 0
		goto b
	}
	aB = d4
	goto aL
aM:
	bC = 1
	T = aB>>(uint(bC)%32) + bC
	bD = base.B2i32(uint32(T) < 1073741824)
	if uint32(T) < 1073741824 {
		W = f
		bK = bD
		aE = T
		goto aU
	}
	d7 = *(*int32)(unsafe.Add(a, _consts[8]))
	U = d7
	aC = bD
	aD = T
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn3992(m, U, 16805980, 0)
	a = m.M
	b = m.StepsLeft
	bE = 1
	d9 = m.G1
	if d9 == bE {
		aa = U
		ab = aC
		ac = aD
		ad = bE
		goto b
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, uint32(V))) = u + 33554432
	bG = 127
	bH = base.B2i32(uint32(u) < 4227858432)
	if uint32(u) < 4227858432 {
		Z = V
		bM = bH
		bN = bG
		goto aZ
	}
	bI = bH
	bJ = bG
	goto aT
aV:
	bL = 1
	ed = *(*int32)(unsafe.Add(a, _consts[72]))
	X = ed
	Y = aE<<(uint(bL)%32) | bL
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn8504(m, W, X, Y)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		aa = W
		ab = X
		ac = Y
		ad = 2
		goto b
	}
	goto aY
a0:
	m.StepsLeft = b - 1
	eh = Fn4149(m, 2776, Z, 2617, Z)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		aa = Z
		ab = bM
		ac = bN
		ad = 3
		goto b
	}
	goto i
J:
	eu = *(*int32)(unsafe.Add(a, uint32(c)))
	if eu&-33521664 != 32768 {
		goto c
	}
	aG = c + 16
	goto K
L:
	m.StepsLeft = b - 1
	Fn7490(m, aG)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		v = aG
		w = c
		x = r
		y = ax
		z = 4
		goto a
	}
	goto c
M:
	m.StepsLeft = b
	return r
}
func Fn4893(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, b4, b5, b6, b7, b8, c, b9, ca, cb, cc, cd, ce, cf, cg, ch int32
	var aQ, p, A, aq, aR, B, aS, C, D, ci, cj, ck, cl, cm, cn, co int32
	var q, cp, aT, aU, ar, r, s, cq, aV, aW, cr, cs, ct, cu, cv, cw int32
	var cx, g, cy, cz, cA, cB, cC, cD, cE, aX, cF, aY, cG, cH, cI, aZ int32
	var cJ, cK, a0, a1, cL, cM, cN, cO, cP, cQ, a2, cR, cS, cT, cU, cV int32
	var a3, cW, d, cX, as, cY, cZ, E, c0, F, c1, t, c2, c3, c4, c5 int32
	var c6, G, c7, c8, c9, da, H, a4, a5, a6, db, dc, dd, de, df, dg int32
	var dh, a7, di, dj, at, a8, a9, ba, bb, bc, dk, I, dl, bd, J, be int32
	var K, dm, bf, dn, bg, bh, bi, bj, bk, do, au, av, dp, bl, dq, dr int32
	var ds, dt, du, dv, dw, dx, L, dy, dz, dA, bm, dB, bn, dC, bo, bp int32
	var aw, ax, ay, bq, dD, br, u, N, az, bs, bt, i, j, dE, bu, bv int32
	var dF, aA, h, v, O, dG, bw, k, dH, P, dI, Q, dJ, R, dK, aB int32
	var l, bx, by, bz, bA, aC, bB, bC, bD, aD, bE, bF, dL, w, x, dM int32
	var dN, dO, aE, bG, aF, n, aG, y, bH, aH, bI, bJ, S, T, bK, bL int32
	var dP, U, bM, V, W, X, dQ, aI, dR, dS, dT, dU, dV, Y, dW, dX int32
	var dY, dZ, Z, aJ, bN, bO, d0, d1, d2, d3, d4, d5, d6, bP, d7, d8 int32
	var d9, aK, aL, ea, bQ, eb, ec, bR, ed, ee, ef, eg, eh, ei, ej, aa int32
	var ek, el, em, bS, en, aM, eo, bT, ep, eq, er, es, et, bU, eu, ev int32
	var ab, bV, ew, ex, ey, ez, eA, eB, eC, bW, eD, eE, ac, ad, eF, bX int32
	var eG, eH, bY, eI, eJ, eK, eL, eM, eN, eO, bZ, eP, eQ, eR, b0, eS int32
	var aN, eT, o, ae, z, eU, b1, af, eV, eW, ag, eX, eY, aO, eZ, b2 int32
	var e0, aP, e1, ah, ai, aj, ak, al, am, an, ao, ap, e2, e3, e4, e5 int32
	var e6, e7, e, e8, e9, fa, b3 int32
	f = 0
	b4 = m.G1
	if b4 == 2 {
		goto p
	}
	aQ = l0
	p = l1
	A = f
	aq = f
	aR = f
	B = f
	aS = f
	C = f
	D = f
q:
	ci = m.G1
	if ci == 2 {
		goto r
	}
	q = f
s:
	cp = m.G1
	if cp == 0 {
		goto t
	}
	ar = aQ
	r = aR
	s = aS
u:
	cq = m.G1
	aV = 0
	if base.B2i32(cq == aV)|base.B2i32(q == aV) != 0 {
		goto v
	}
	d = aq
w:
	cX = m.G1
	if cX != 0 {
		goto x
	}
	as = base.B2i32(d == 2)
y:
	cY = m.G1
	if cY == 0 {
		goto z
	}
	E = as
A:
	c0 = m.G1
	if c0 == 0 {
		goto B
	}
	F = E
C:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(q == 1) != 0 {
		goto D
	}
E:
	bn = F
F:
	dC = m.G1
	if dC == 0 {
		goto G
	}
	aw = bn
	ax = p
	ay = r
	bq = B
H:
	dD = m.G1
	if dD == 0 {
		goto I
	}
	br = aw
	u = C
	N = D
J:
	az = br
	bs = ax
	bt = A
	i = ay
	j = bq
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dE = m.G1
	if dE == 0 {
		goto L
	}
	h = az
	v = bs
	O = bt
M:
	dG = m.G1
	if dG == 0 {
		goto N
	}
	V = h
	W = v
	X = O
O:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(q == 2) != 0 {
		goto P
	}
	aM = V
Q:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(q == 3) != 0 {
		goto R
	}
	aN = i
S:
	eT = m.G1
	if eT == 0 {
		af = aN
		goto f
	}
	o = W
	ae = X
	z = aN
d:
	eU = m.G1
	if eU == 0 {
		goto T
	}
U:
	af = z
f:
	eV = m.G1
	if eV == 0 {
		goto V
	}
W:
	aP = af
g:
	e1 = m.G1
	if e1 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 36
	b8 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = b9
	p = ch
	A = ca
	aq = cb
	aR = cc
	B = cd
	aS = ce
	C = cf
	D = cg
	goto q
a:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = ap
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ao
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 36
	m.StepsLeft = b
	return 0
r:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	q = co
	goto s
t:
	aT = m.G0
	aU = aT - 16
	m.G0 = aU
	ar = aT
	r = 2
	s = aU
	goto u
v:
	aW = 0
	cr = m.G1
	if cr == 2 {
		goto Y
	}
	g = p
Z:
	cy = m.G1
	if cy == 2 {
		goto aa
	}
	aX = aW
ab:
	cF = m.G1
	if cF != 0 {
		goto ac
	}
	aY = base.B2i32(g == 0)
ad:
	cG = m.G1
	if cG == 0 {
		goto ae
	}
af:
	cI = m.G1
	aZ = 0
	if base.B2i32(cI == aZ)|base.B2i32(aX == aZ) != 0 {
		goto ag
	}
	a0 = g
ah:
	a1 = a0
ai:
	cL = m.G1
	if cL == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cW = m.G1
	if cW == 1 {
		ah = ar
		ai = p
		aj = A
		ak = aq
		al = r
		am = B
		an = C
		ao = D
		ap = 0
		goto a
	}
	d = a3
	goto w
Y:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	g = cx
	goto Z
ak:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + a2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = g
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + a2
	a3 = 0
	goto h
aa:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aX = cE
	goto ab
ac:
	aY = aW
	goto ad
ae:
	if aY != 0 {
		goto i
	}
	if g&3 != 0 {
		goto i
	}
	cH = *(*int32)(unsafe.Add(a, uint32(g)))
	if cH&31 == 5 {
		a1 = g
		goto ai
	}
i:
	goto af
ag:
	m.StepsLeft = b - 1
	cJ = Fn6095(m, g, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto ak
	}
	a0 = cJ
	goto ah
aj:
	a3 = a1
	goto h
x:
	as = ar
	goto y
z:
	if as != 0 {
		aP = r
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, _consts[12]))
	E = cZ
	goto A
B:
	if E != 0 {
		bn = E
		goto F
	}
	F = s + 12
	goto C
D:
	t = 0
	c2 = m.G1
	if c2 == 2 {
		goto al
	}
	H = F
	a4 = t
	a5 = t
	a6 = t
am:
	db = m.G1
	if db == 2 {
		goto an
	}
	a7 = t
ao:
	di = m.G1
	if di == 0 {
		goto ap
	}
	bd = t
	J = a4
	be = a5
	K = a6
aq:
	dm = m.G1
	if dm == 0 {
		goto ar
	}
	av = be
as:
	dp = m.G1
	bl = 0
	if base.B2i32(dp == bl)|base.B2i32(a7 == bl) != 0 {
		goto at
	}
j:
	dr = m.G1
	if dr == 0 {
		goto au
	}
k:
	bm = 1
	dB = m.G1
	if dB == bm {
		ah = F
		ai = p
		aj = A
		ak = d
		al = r
		am = B
		an = C
		ao = D
		ap = bm
		goto a
	}
	goto E
al:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 16
	c6 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(G)))
	c8 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	da = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = c7
	a4 = da
	a5 = c8
	a6 = c9
	goto am
av:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(L))) = H
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = J
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	goto k
an:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	a7 = dh
	goto ao
ap:
	dj = m.G0
	at = dj - 16
	m.G0 = at
	a8 = *(*int32)(unsafe.Add(a, _consts[68]))
	a9 = *(*int32)(unsafe.Add(a, _consts[12]))
	if a9 != 0 {
		I = a9
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ba
	bb = 0
	bc = *(*int32)(unsafe.Add(a, uint32(ba+28)))
	if bc == bb {
		I = bb
		goto l
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	I = dk
l:
	dl = *(*int32)(unsafe.Add(a, uint32(a8+44)))
	bd = base.B2i32(I != dl)
	J = at
	be = I
	K = a8
	goto aq
ar:
	if bd == 0 {
		goto aw
	}
	bh = *(*int32)(unsafe.Add(a, _consts[12]))
	if bh != 0 {
		au = bh
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bi
	bj = 0
	bk = *(*int32)(unsafe.Add(a, uint32(bi+28)))
	if bk == bj {
		au = bj
		goto m
	}
	do = *(*int32)(unsafe.Add(a, uint32(bk+12)))
	au = do
m:
	av = au
	goto as
aw:
	bf = K + 48
	dn = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = dn + 1
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	goto j
at:
	m.StepsLeft = b - 1
	Fn9085(m, av, K, H)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		goto av
	}
	goto j
au:
	m.G0 = J + 16
	goto k
G:
	bo = *(*int32)(unsafe.Add(a, _consts[73]))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	aw = base.B2i32(bp == 0)
	ax = bo
	ay = 2
	bq = bp
	goto H
I:
	if aw != 0 {
		af = ay
		goto f
	}
	br = ax + 4
	u = d + 16
	N = d + 12
	goto J
L:
	bu = 61
	m.StepsLeft = b - 1
	bv = Fn9833(m, j, bu)
	a = m.M
	b = m.StepsLeft
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	if dF == bu {
		goto ax
	}
	aA = 0
ay:
	h = aA
	v = az
	O = base.B2i32(aA == 0)
	goto M
ax:
	aA = bv
	goto ay
N:
	if O != 0 {
		o = v
		ae = O
		z = i
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	k = h + 1
	if k&3 == 0 {
		l = k
		goto b
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if dH == 0 {
		goto az
	}
	P = h + 2
	if P&3 == 0 {
		l = P
		goto b
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if dI == 0 {
		w = P
		goto c
	}
	b3 = 3
	Q = h + b3
	if Q&b3 == 0 {
		l = Q
		goto b
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dJ == 0 {
		w = Q
		goto c
	}
	R = h + 4
	if R&3 == 0 {
		l = R
		goto b
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if dK == 0 {
		w = R
		goto c
	}
	aB = h + 5
	if aB&3 != 0 {
		w = aB
		goto c
	}
	l = aB
b:
	bx = l - 5
	by = l - 4
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = 4
	bA = bx + bz
	aC = by + bz
	bB = *(*int32)(unsafe.Add(a, uint32(aC)))
	bC = -2139062144
	if (16843008-bB|bB)&bC == bC {
		bx = bA
		by = aC
		goto aA
	}
	bD = bA
	aD = aC
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = 1
	bF = bD + bE
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if dL != 0 {
		bD = bF
		aD = aD + bE
		goto aB
	}
	w = bF
c:
	x = w - k
aC:
	dM = base.B2i32(bw != x)
	if bw != x {
		o = v
		ae = dM
		z = i
		goto d
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dN&32 != 0 {
		goto aD
	}
	aE = u
aE:
	if x == 0 {
		goto aF
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bG == 0 {
		goto aG
	}
	aF = h + 2
	n = aE
	aG = x - 1
	y = bG
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if y != bH {
		S = n
		T = y
		goto e
	}
	if bH == 0 {
		S = n
		T = y
		goto e
	}
	if aG == 0 {
		S = n
		T = y
		goto e
	}
	aH = 1
	bI = n + aH
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if bJ != 0 {
		aF = aF + aH
		n = bI
		aG = aG - aH
		y = bJ
		goto aH
	}
	S = bI
	T = 0
e:
	bK = S
	bL = T
aI:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	U = bL - dP
aJ:
	if U != 0 {
		o = v
		ae = U
		z = i
		goto d
	}
	bM = j ^ -1
	V = bM + k
	W = bM
	X = U
	goto O
az:
	x = 0
	goto aC
aD:
	dO = *(*int32)(unsafe.Add(a, uint32(u)))
	aE = dO
	goto aE
aF:
	U = 0
	goto aJ
aG:
	bK = aE
	bL = 0
	goto aI
P:
	aI = 0
	dR = m.G1
	if dR == 2 {
		goto aK
	}
	Z = j
	aJ = V
	bN = aI
	bO = aI
aL:
	d0 = m.G1
	if d0 == 2 {
		goto aM
	}
	bP = aI
aN:
	d7 = m.G1
	if d7 == 0 {
		goto aO
	}
	aK = bN
	aL = bO
aP:
	ea = m.G1
	bQ = 0
	if base.B2i32(ea == bQ)|base.B2i32(bP == bQ) != 0 {
		goto aQ
	}
	bR = Z
aR:
	ed = m.G1
	if ed == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	en = m.G1
	if en == 1 {
		ah = V
		ai = W
		aj = X
		ak = d
		al = i
		am = j
		an = u
		ao = N
		ap = 2
		goto a
	}
	aM = bS
	goto Q
aK:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 16
	dV = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(Y)))
	dX = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = dW
	aJ = dX
	bN = dZ
	bO = dY
	goto aL
aT:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aK
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 16
	bS = 0
	goto n
aM:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	bP = d6
	goto aN
aO:
	d8 = *(*int32)(unsafe.Add(a, _consts[11]))
	d9 = *(*int32)(unsafe.Add(a, _consts[6]))
	aK = d9
	aL = d8
	goto aP
aQ:
	m.StepsLeft = b - 1
	eb = Fn7526(m, aK, Z, aJ, aL)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto aT
	}
	bR = eb
	goto aR
aS:
	bS = bR
	goto n
R:
	bT = 0
	ep = m.G1
	if ep == 2 {
		goto aU
	}
	ab = d
	bV = bT
aV:
	ew = m.G1
	if ew == 2 {
		goto aW
	}
	bW = bT
aX:
	eD = m.G1
	if eD == 0 {
		goto aY
	}
	ad = bV
aZ:
	eF = m.G1
	bX = 0
	if base.B2i32(eF == bX)|base.B2i32(bW == bX) != 0 {
		goto a0
	}
	bY = ab
a1:
	eI = m.G1
	if eI == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eS = m.G1
	if eS == 1 {
		ah = aM
		ai = W
		aj = X
		ak = d
		al = i
		am = j
		an = u
		ao = N
		ap = 3
		goto a
	}
	aN = b0
	goto S
aU:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 8
	et = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(bU)))
	ev = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	ab = eu
	bV = ev
	goto aV
a3:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = 0
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ab
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = ad
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 8
	b0 = 0
	goto o
aW:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bW = eC
	goto aX
aY:
	eE = m.G0
	ac = eE - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ac))) = aM
	ad = ac
	goto aZ
a0:
	m.StepsLeft = b - 1
	eG = Fn3064(m, 2, ad)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		goto a3
	}
	bY = eG
	goto a1
a2:
	m.G0 = ad + 16
	b0 = bY
	goto o
T:
	b1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if b1 != 0 {
		az = o + 4
		bs = o
		bt = ae
		i = z
		j = b1
		goto K
	}
	goto U
V:
	eW = *(*int32)(unsafe.Add(a, _consts[12]))
	if eW != 0 {
		aP = af
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, _consts[68]))
	eX = *(*int32)(unsafe.Add(a, uint32(ag+184)))
	eY = *(*int32)(unsafe.Add(a, uint32(ag+44)))
	if eX == eY {
	}
	aO = ag + 48
	eZ = *(*int32)(unsafe.Add(a, uint32(aO)))
	b2 = eZ - 1
	*(*int32)(unsafe.Add(a, uint32(aO))) = b2
	*(*int32)(unsafe.Add(a, uint32(s+12))) = b2
	e0 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if e0 == 0 {
		goto a4
	}
a5:
	goto W
a4:
	*(*int32)(unsafe.Add(a, uint32(ag+44))) = 0
	goto a5
X:
	m.G0 = s + 16
	m.StepsLeft = b
	return aP
}
func Fn4900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aQ, aR, aS, aT, aU, f, aV, aW, aX, aY, aZ, a0, a1, e, c int32
	var n, ag, ah, ai, v, a2, a3, a4, a5, a6, a7, a8, o, a9, ba, aj int32
	var L, g, i, bb, w, bc, ak, x, al, N, O, P, p, bd, am, Q int32
	var be, bf, bg, bh, bi, y, bj, bk, bl, bm, R, z, an, ao, bn, bo int32
	var bp, bq, br, bs, bt, ap, bu, bv, S, aq, T, U, bw, ar, as, bx int32
	var by, at, bz, bA, bB, bC, bD, bE, bF, A, bG, bH, bI, au, bJ, q int32
	var bK, r, bL, av, bM, bN, aw, bO, V, bP, ax, B, bQ, bR, bS, W int32
	var bT, j, X, ay, C, k, bU, s, az, bV, aA, aB, bW, aC, bX, aD int32
	var bY, aE, aF, Y, aG, Z, bZ, aH, b0, b1, b2, b3, b4, t, b5, b6 int32
	var b7, b8, b9, D, aa, E, ab, ac, ca, cb, cc, cd, ce, cf, cg, ad int32
	var ch, aI, ci, cj, ae, ck, cl, af, cm, cn, aJ, co, aK, cp, aL, aM int32
	var aN, cq, cr, cs, ct, cu, cv, u, cw, cx, cy, aO, cz, aP, d, cA int32
	var F, G, H, I, J, K, cB, cC, cD, cE, cF, cG, h, cH, cI, cJ int32
	l = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	e = l0
	c = l1
	n = l2
	ag = l
	ah = l
	ai = l
	v = l
h:
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	o = l
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	L = ag
	g = ah
	i = ai
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	w = L
n:
	bc = m.G1
	if bc == 0 {
		goto o
	}
	P = w
	p = v
p:
	bd = m.G1
	am = 0
	if base.B2i32(bd == am)|base.B2i32(o == am) != 0 {
		goto q
	}
	q = P
r:
	bK = m.G1
	if bK == 0 {
		goto s
	}
	r = n
t:
	bL = m.G1
	if r != 0 {
		goto u
	}
	av = 1
v:
	if av != 0 {
		goto w
	}
	B = e
x:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(o == 2) != 0 {
		goto y
	}
	W = g
z:
	bT = m.G1
	if bT == 0 {
		d = W
		goto a
	}
	j = B
	X = r
	ay = q
	C = W
	k = p
A:
	bU = m.G1
	if bU == 0 {
		goto B
	}
	Y = X
	aG = ay
	Z = C
C:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(o == 3) != 0 {
		goto D
	}
	aP = Z
E:
	d = aP
a:
	cA = m.G1
	if cA == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = aV
	c = a1
	n = aW
	ag = aX
	ah = aY
	ai = aZ
	v = a0
	goto h
b:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = K
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = J
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 28
	m.StepsLeft = b
	return 0
i:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	o = a8
	goto j
k:
	ba = m.G0
	aj = ba - 16
	m.G0 = aj
	L = base.B2i32(e == c)
	g = 6
	i = aj
	goto l
m:
	if L != 0 {
		d = g
		goto a
	}
	w = base.B2i32(c == 0)
	goto n
o:
	if w != 0 {
		N = w
		O = v
		goto c
	}
	ak = c & 3
	if ak != 0 {
		N = ak
		O = v
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	al = base.B2i32(x&31 == 8)
	if x&31 == 8 {
		j = e
		X = n
		ay = al
		C = g
		k = x
		goto A
	}
	N = al
	O = x
c:
	P = N
	p = O
	goto p
q:
	Q = 0
	be = m.G1
	if be == 2 {
		goto G
	}
	R = c
	z = 3409
	an = Q
	ao = Q
H:
	bn = m.G1
	if bn == 2 {
		goto I
	}
	ap = Q
J:
	bu = m.G1
	if bu == 0 {
		goto K
	}
	T = an
	U = ao
L:
	bw = m.G1
	ar = 0
	if base.B2i32(bw == ar)|base.B2i32(ap == ar) != 0 {
		goto M
	}
	at = z
N:
	bz = m.G1
	if bz == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bJ = m.G1
	if bJ == 1 {
		F = e
		G = n
		H = P
		I = g
		J = p
		K = 0
		goto b
	}
	q = au
	goto r
G:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 16
	bi = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	bk = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(y)+12))
	R = bj
	z = bk
	an = bm
	ao = bl
	goto H
P:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = as
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(A))) = R
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = T
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 16
	au = 0
	goto d
I:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ap = bt
	goto J
K:
	bv = m.G0
	S = bv - 16
	m.G0 = S
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aq
	T = aq
	U = S
	goto L
M:
	as = 0
	m.StepsLeft = b - 1
	bx = Fn8634(m, T, R, z, as)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto P
	}
	at = bx
	goto N
O:
	m.G0 = U + 16
	au = at
	goto d
s:
	if q != 0 {
		r = base.B2i32(n == 0)
		goto t
	}
	d = 0
	goto a
u:
	av = bL
	goto v
w:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(o == 1) != 0 {
		goto Q
	}
	V = e
R:
	bP = m.G1
	if bP == 0 {
		goto S
	}
	B = V
	goto x
Q:
	m.StepsLeft = b - 1
	bN = Fn3137(m, c, e)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bO = m.G1
	if bO == aw {
		F = e
		G = r
		H = q
		I = g
		J = p
		K = aw
		goto b
	}
	V = bN
	goto R
S:
	if V != 0 {
		goto T
	}
	ax = 0
U:
	d = ax
	goto a
T:
	ax = 6
	goto U
y:
	m.StepsLeft = b - 1
	bR = Fn3122(m, c, B)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		F = B
		G = r
		H = q
		I = g
		J = p
		K = 2
		goto b
	}
	W = bR
	goto z
B:
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	az = s & 32768
	if az == 0 {
		goto V
	}
	bV = *(*int32)(unsafe.Add(a, uint32(j+28)))
	aA = bV
W:
	aB = k & 32768
	if aB != 0 {
		goto X
	}
	aC = int32(uint32(k)>>16) & 15
Y:
	if aA != aC {
		goto Z
	}
	if az != 0 {
		goto aa
	}
	aD = int32(uint32(s)>>16) & 15
ab:
	if aD == 0 {
		d = C
		goto a
	}
	if aB != 0 {
		goto ac
	}
	aE = int32(uint32(k)>>16) & 15
ad:
	if aE == 0 {
		d = C
		goto a
	}
	aF = 0
	if (s^k)&16777216 != 0 {
		d = aF
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	Y = i + 4
	aG = s
	Z = aF
	goto C
V:
	aA = int32(uint32(s)>>16) & 15
	goto W
X:
	bW = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aC = bW
	goto Y
Z:
	d = 0
	goto a
aa:
	bX = *(*int32)(unsafe.Add(a, uint32(j+28)))
	aD = bX
	goto ab
ac:
	bY = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aE = bY
	goto ad
D:
	aH = 0
	b0 = m.G1
	if b0 == 2 {
		goto ae
	}
	D = 2775
	aa = j
	E = c
	ab = Y
	ac = aH
af:
	ca = m.G1
	if ca == 2 {
		goto ag
	}
	ad = aH
ah:
	ch = m.G1
	aI = 0
	if base.B2i32(ch == aI)|base.B2i32(ad == aI) != 0 {
		goto ai
	}
	ae = E
aj:
	ck = m.G1
	if ck == 0 {
		goto ak
	}
	af = ac
al:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(ad == 1) != 0 {
		goto am
	}
	aK = D
an:
	cp = m.G1
	if cp == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cz = m.G1
	if cz == 1 {
		F = j
		G = Y
		H = aG
		I = Z
		J = k
		K = 3
		goto b
	}
	aP = aO
	goto E
ae:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 20
	b4 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	D = b5
	aa = b9
	E = b6
	ab = b7
	ac = b8
	goto af
f:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = aN
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(u))) = D
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aM
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	aO = 0
	goto e
ag:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ad = cg
	goto ah
ai:
	m.StepsLeft = b - 1
	ci = Fn4499(m, E)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		aL = E
		aM = ac
		aN = 0
		goto f
	}
	ae = ci
	goto aj
ak:
	m.StepsLeft = b - 1
	cl = Fn4152(m)
	a = m.M
	b = m.StepsLeft
	af = cl
	goto al
am:
	m.StepsLeft = b - 1
	cn = Fn8126(m, D, aa, ae, ab, 0, af)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	co = m.G1
	if co == aJ {
		aL = ae
		aM = af
		aN = aJ
		goto f
	}
	aK = cn
	goto an
ao:
	aO = aK
	goto e
F:
	m.G0 = i + 16
	m.StepsLeft = b
	return d
}
func Fn4931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, be, bf, bg, bh, bi, e, bj, bk, bl, bm, bn, bo, bp, bq, br int32
	var ab, j, k, aw, p, q, ax, r, s, bs, bt, bu, bv, bw, bx, by int32
	var t, bz, ay, B, C, l, u, bA, az, ac, bB, bC, bD, bE, bF, aA int32
	var bG, bH, D, aB, bI, bJ, bK, bL, bM, bN, bO, aC, bP, aD, i, aE int32
	var bQ, bR, bS, aF, bT, bU, ad, bV, aG, bW, bX, bY, bZ, b0, b1, b2 int32
	var aH, b3, b4, b5, aI, b6, aJ, b7, b8, E, b9, F, ca, cb, cc, cd int32
	var ce, v, cf, cg, ch, ci, cj, c, n, ae, aK, af, ck, cl, cm, cn int32
	var co, cp, cq, w, cr, cs, aL, g, ct, aM, cu, cv, o, cw, cx, x int32
	var cy, cz, aN, cA, cB, aO, cC, ag, ah, cD, cE, aP, cF, ai, cG, aj int32
	var y, cH, cI, cJ, G, H, cK, cL, cM, aQ, ak, aR, cN, cO, al, cP int32
	var cQ, cR, I, J, K, L, N, cS, cT, cU, cV, cW, cX, z, cY, cZ int32
	var c0, aS, aT, c1, aU, c2, c3, O, c4, c5, c6, aV, c7, am, aW, c8 int32
	var aX, aY, c9, aZ, a0, da, a1, a2, an, P, A, ao, d, a3, a4, db int32
	var a5, dc, dd, a6, ap, a7, de, df, a8, dg, Q, R, dh, aq, ar, a9 int32
	var di, dj, ba, as, bb, S, at, dk, dl, dm, bc, dn, bd, au, av, do int32
	var T, U, V, W, X, Y, Z, aa, dp, dq, dr, ds, dt, du, f, dv int32
	var dw, dx int32
	h = 0
	be = m.G1
	if be == 2 {
		goto i
	}
	ab = l0
	j = l1
	k = l2
	aw = h
	p = h
	q = h
	ax = h
	r = h
	s = h
j:
	bs = m.G1
	if bs == 2 {
		goto k
	}
	t = h
l:
	bz = m.G1
	if bz == 0 {
		goto m
	}
	C = ab
	l = aw
	u = ax
n:
	bA = m.G1
	az = 0
	if base.B2i32(bA == az)|base.B2i32(t == az) != 0 {
		goto o
	}
	aJ = C
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	E = aJ
r:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(t == 1) != 0 {
		goto s
	}
	aU = E
t:
	c2 = m.G1
	if c2 == 0 {
		goto u
	}
	O = aU
v:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(t == 2) != 0 {
		goto w
	}
	aV = O
x:
	c7 = m.G1
	if c7 == 0 {
		goto y
	}
	a1 = aV
	a2 = j
	an = q
	P = u
	A = r
	ao = s
z:
	d = a1
	a3 = a2
	a4 = p
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = m.G1
	if db == 0 {
		goto B
	}
	Q = a3
	R = a4
C:
	dh = m.G1
	if dh == 0 {
		goto D
	}
	at = Q
E:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(t == 3) != 0 {
		goto F
	}
	bc = at
G:
	dn = m.G1
	if dn != 0 {
		goto H
	}
	bd = d - 1
I:
	au = bd
	av = bc
c:
	do = m.G1
	if do == 0 {
		goto J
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
	e = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+32))
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = bj
	j = br
	k = bk
	aw = bl
	p = bm
	q = bn
	ax = bo
	r = bp
	s = bq
	goto j
a:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = aa
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = Z
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 36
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
	t = by
	goto l
m:
	ay = m.G0
	B = ay - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ab
	C = B + 12
	l = B
	u = ay
	goto n
o:
	ac = 0
	bB = m.G1
	if bB == 2 {
		goto K
	}
	D = C
	aB = ac
L:
	bI = m.G1
	if bI == 2 {
		goto M
	}
	aC = ac
N:
	bP = m.G1
	if bP == 0 {
		goto O
	}
	i = aB
	aE = ac
P:
	bQ = m.G1
	if bQ == 0 {
		goto Q
	}
R:
	bS = m.G1
	aF = 0
	if base.B2i32(bS == aF)|base.B2i32(aC == aF) != 0 {
		goto S
	}
	ad = i
T:
	bV = m.G1
	if bV == 0 {
		goto U
	}
V:
	aG = ad
W:
	bW = m.G1
	if bW == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b6 = m.G1
	if b6 == 1 {
		T = C
		U = j
		V = p
		W = q
		X = u
		Y = r
		Z = s
		aa = 0
		goto a
	}
	aJ = aI
	goto p
K:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 8
	bF = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(aA)))
	bH = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	D = bG
	aB = bH
	goto L
Y:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = D
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = i
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	aI = 0
	goto d
M:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aC = bO
	goto N
O:
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	i = aD
	aE = base.B2i32(aD == 0)
	goto P
Q:
	if aE != 0 {
		goto e
	}
	if i&3 != 0 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if bR&31 == 5 {
		aG = i
		goto W
	}
e:
	goto R
S:
	m.StepsLeft = b - 1
	bT = Fn6093(m, i, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto Y
	}
	ad = bT
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	goto V
X:
	aI = aG
	goto d
q:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	E = b8
	goto r
s:
	F = 0
	ca = m.G1
	if ca == 2 {
		goto Z
	}
	c = E
	n = 16878668
	ae = F
	aK = F
	af = F
aa:
	ck = m.G1
	if ck == 2 {
		goto ab
	}
	w = F
ac:
	cr = m.G1
	if cr == 0 {
		goto ad
	}
	g = aK
ae:
	ct = m.G1
	aM = 0
	if base.B2i32(ct == aM)|base.B2i32(w == aM) != 0 {
		goto af
	}
	o = ae
ag:
	cw = m.G1
	if cw == 0 {
		goto ah
	}
	x = af
ai:
	cy = m.G1
	if cy == 0 {
		goto aj
	}
	ah = o
ak:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(w == 1) != 0 {
		goto al
	}
	ai = c
am:
	cG = m.G1
	if cG == 0 {
		goto an
	}
	aj = ai
	y = ah
f:
	cH = m.G1
	if cH == 0 {
		goto ao
	}
	G = aj
	H = n
ap:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(w == 2) != 0 {
		goto aq
	}
ar:
	cM = m.G1
	if cM == 0 {
		goto as
	}
	aQ = G
	ak = H
	aR = y
at:
	cN = m.G1
	if cN == 0 {
		goto au
	}
	al = aQ
av:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(w == 3) != 0 {
		goto aw
	}
ax:
	cR = m.G1
	if cR == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aT = 1
	c1 = m.G1
	if c1 == aT {
		T = E
		U = j
		V = p
		W = q
		X = u
		Y = r
		Z = s
		aa = aT
		goto a
	}
	aU = aS
	goto t
Z:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 20
	ce = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	cg = *(*int32)(unsafe.Add(a, uint32(v)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(v)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = cf
	n = cj
	ae = cg
	aK = ch
	af = ci
	goto aa
b:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = N
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(z))) = I
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = L
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 20
	aS = 0
	goto g
ab:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	w = cq
	goto ac
ad:
	cs = m.G0
	aL = cs - 32
	m.G0 = aL
	g = aL
	goto ae
af:
	m.StepsLeft = b - 1
	cu = Fn3569(m, c)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		I = c
		J = n
		K = ae
		L = af
		N = 0
		goto b
	}
	o = cu
	goto ag
ah:
	cx = *(*int32)(unsafe.Add(a, uint32(o+12)))
	x = base.B2i32(cx != 1)
	goto ai
aj:
	if x != 0 {
		aj = c
		y = o
		goto f
	}
	m.StepsLeft = b - 1
	cz = Fn3564(m, o)
	a = m.M
	b = m.StepsLeft
	if cz != 0 {
		aj = c
		y = o
		goto f
	}
	aN = c + 16
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cA&32 != 0 {
		goto az
	}
	aO = aN
aA:
	cC = *(*int32)(unsafe.Add(a, uint32(c+12)))
	m.StepsLeft = b - 1
	ag = Fn9829(m, aO, 0, cC)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		aQ = c
		ak = n
		aR = ag
		goto at
	}
	ah = ag
	goto ak
az:
	cB = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = cB
	goto aA
al:
	m.StepsLeft = b - 1
	cE = Fn7616(m, c)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cF = m.G1
	if cF == aP {
		I = c
		J = n
		K = ah
		L = x
		N = aP
		goto b
	}
	ai = cE
	goto am
an:
	m.G0 = g + 32
	aS = ai
	goto g
ao:
	cI = *(*int32)(unsafe.Add(a, uint32(y+4)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = cI
	cJ = *(*int32)(unsafe.Add(a, _consts[7]))
	G = cJ
	H = g + 16
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn3992(m, G, 16816818, H)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		I = G
		J = H
		K = y
		L = x
		N = 2
		goto b
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	cO = *(*int32)(unsafe.Add(a, _consts[7]))
	al = cO
	goto av
aw:
	m.StepsLeft = b - 1
	Fn3992(m, al, 16867941, g)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		I = al
		J = ak
		K = aR
		L = x
		N = 3
		goto b
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	c3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	O = c3
	goto v
w:
	m.StepsLeft = b - 1
	c5 = Fn4927(m, O, j)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		T = O
		U = j
		V = p
		W = q
		X = u
		Y = r
		Z = s
		aa = 2
		goto a
	}
	aV = c5
	goto x
y:
	am = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aW = am + 16
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	aX = 0
	aY = base.B2i32(c8&32 == aX)
	if aY == aX {
		goto aB
	}
	aZ = aW
aC:
	a0 = 12
	da = *(*int32)(unsafe.Add(a, uint32(am+a0)))
	a1 = 0
	a2 = aY
	an = aZ
	P = k + a0
	A = da
	ao = k + 20
	goto z
aB:
	c9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aZ = c9
	goto aC
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a5&8192 == 0 {
		goto aD
	}
	if d < int32(uint32(a5)>>15)&127 {
		a6 = P
		goto h
	}
aE:
	m.G0 = l + 16
	m.StepsLeft = b
	return 0
h:
	ap = *(*int32)(unsafe.Add(a, uint32(d<<2+a6)))
	a7 = ap + 16
	de = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if de&32 != 0 {
		goto aF
	}
	a8 = a7
aG:
	dg = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	Q = base.B2i32(A != dg)
	R = a8
	goto C
aD:
	dc = *(*int32)(unsafe.Add(a, uint32(P)))
	if dc <= d {
		goto aE
	}
	dd = *(*int32)(unsafe.Add(a, uint32(ao)))
	a6 = dd
	goto h
aF:
	df = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = df
	goto aG
D:
	if Q != 0 {
		au = d
		av = Q
		goto c
	}
	if A != 0 {
		goto aH
	}
aI:
	S = 0
aJ:
	if S != 0 {
		au = d
		av = S
		goto c
	}
	at = S
	goto E
aH:
	aq = an
	ar = R
	a9 = A
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	ba = di - dj
	if ba != 0 {
		S = ba
		goto aJ
	}
	as = 1
	bb = a9 - as
	if bb != 0 {
		aq = aq + as
		ar = ar + as
		a9 = bb
		goto aK
	}
	goto aI
F:
	m.StepsLeft = b - 1
	dl = Fn3123(m, k, d)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		T = d
		U = at
		V = R
		W = an
		X = P
		Y = A
		Z = ao
		aa = 3
		goto a
	}
	bc = dl
	goto G
H:
	bd = d
	goto I
J:
	d = au + 1
	a3 = av
	a4 = R
	goto A
}
func Fn4980(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bu, bv, bw, bx, by, r, bz, bA, bB, bC, bD, ay, c, s, t int32
	var az, bE, bF, bG, bH, bI, bJ, bK, e, bL, bM, aA, o, g, bN, bO int32
	var aB, aC, Z, C, u, bP, D, aa, ab, bQ, aD, bR, bS, aE, bT, aF int32
	var aG, bU, aH, aI, v, E, bV, aJ, ac, bW, aK, aL, p, w, x, bX int32
	var F, bY, bZ, b0, b1, b2, G, b3, b4, b5, b6, H, aM, aN, aO, b7 int32
	var b8, b9, ca, cb, cc, cd, ad, ce, cf, ae, I, J, af, cg, aP, ch int32
	var ci, K, cj, ck, aQ, aR, cl, cm, aS, cn, aT, aU, co, aV, aW, cp int32
	var cq, cr, cs, ct, cu, L, cv, cw, cx, aX, aY, cy, q, cz, aZ, a0 int32
	var cA, cB, cC, cD, cE, ag, cF, cG, cH, N, ah, a1, cI, cJ, cK, cL int32
	var cM, cN, cO, a2, cP, cQ, ai, cR, a3, a4, cS, cT, a5, cU, cV, cW int32
	var cX, cY, cZ, c0, aj, c1, c2, c3, a6, c4, f, c5, ak, c6, c7, c8 int32
	var c9, da, al, db, dc, dd, am, d, a7, de, df, dg, dh, di, dj, dk int32
	var an, dl, dm, ao, a8, O, dn, do, dp, a9, dq, dr, ap, ds, P, dt int32
	var du, ba, dv, bb, dw, bc, bd, dx, dy, dz, dA, dB, dC, aq, dD, dE int32
	var dF, be, dG, bf, dH, bg, dI, dJ, Q, h, dK, ar, dL, dM, dN, dO int32
	var dP, bh, dQ, dR, bi, bj, dS, dT, dU, dV, dW, dX, dY, bk, dZ, d0 int32
	var bl, d1, bm, R, y, d2, d3, bn, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ec, bo, ed, ee, ef, bp, eg, S, eh, as, at, ei, bq, ej, ek, el int32
	var em, en, T, eo, ep, eq, er, au, av, U, br, es, et, eu, ev, ew int32
	var ex, ey, bs, ez, eA, aw, ax, eB, bt, eC, eD, eE, eF, eG, eH, eI int32
	var eJ, eK, V, eL, eM, eN, eO, eP, W, z, X, Y, eQ, eR, eS, i int32
	var j, k, l, n, eT, eU, eV, eW, eX, eY, A, eZ, e0, e1 int32
	var e2, e3 int64
	_ = eC
	B = 0
	bu = m.G1
	if bu == 2 {
		goto m
	}
	ay = l0
	c = l1
	s = B
	t = B
	az = B
n:
	bE = m.G1
	if bE == 2 {
		goto o
	}
	e = B
p:
	bL = m.G1
	if bL == 0 {
		goto q
	}
	o = ay
	g = az
r:
	bN = m.G1
	if bN == 0 {
		goto s
	}
	Z = o
	C = s
	u = t
t:
	bP = m.G1
	if bP == 0 {
		goto u
	}
	ab = Z
v:
	bQ = m.G1
	aD = 0
	if base.B2i32(bQ == aD)|base.B2i32(e == aD) != 0 {
		goto w
	}
x:
	bS = m.G1
	if bS == 0 {
		goto y
	}
	aE = ab
z:
	bT = m.G1
	if bT == 0 {
		goto A
	}
	p = aE
	w = c
	x = C
B:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(e == 1) != 0 {
		goto C
	}
	q = u
D:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	f = w
F:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	bf = x
H:
	dH = m.G1
	if dH == 0 {
		goto I
	}
	Q = p
	h = bf
J:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
	S = q
L:
	eh = m.G1
	if eh == 0 {
		goto M
	}
	at = Q
N:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
P:
	eP = m.G1
	if eP == 0 {
		goto Q
	}
	W = at
	z = f
	X = h
	Y = S
c:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
S:
	eS = m.G1
	if eS == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 20
	by = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(r)))
	bA = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ay = bz
	c = bD
	s = bA
	t = bC
	az = bB
	goto n
a:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = n
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = l
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 20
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
	e = bK
	goto p
q:
	bM = m.G0
	aA = bM - 32
	m.G0 = aA
	o = base.B2i32(c == 0)
	g = aA
	goto r
s:
	if o != 0 {
		W = o
		z = c
		X = s
		Y = t
		goto c
	}
	if c&3 != 0 {
		W = o
		z = c
		X = s
		Y = t
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if bO&31 != 12 {
		W = o
		z = c
		X = s
		Y = t
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aC = aB & -2
	Z = aC
	C = aC
	u = aB
	goto t
u:
	D = Z
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 17967724 {
		aE = D
		goto z
	}
	aa = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if aa != 0 {
		D = aa
		goto U
	}
	ab = aa
	goto v
w:
	m.StepsLeft = b - 1
	Fn4018(m, C, 17967724)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		i = ab
		j = c
		k = C
		l = u
		n = 0
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aF = c + 20
	aG = u & 1
	if aG == 0 {
		goto V
	}
	aH = aF
W:
	if c == 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	v = c + 4
b:
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if E == 0 {
		goto X
	}
	bV = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if bV&8220 != 0 {
		goto Y
	}
	aK = E
Z:
	aL = aK
aa:
	p = aH
	w = aL
	x = aG
	goto B
V:
	bU = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = bU
	goto W
d:
	switch c {
	case 0:
		v = 18723972
		goto b
	default:
	case 2:
		goto ab
	case 6:
		goto ac
	}
	if c&1 != 0 {
		goto ad
	}
	aI = 18725468
ae:
	v = aI
	goto b
ac:
	v = 18723968
	goto b
ab:
	v = 18723964
	goto b
ad:
	aI = 18723900
	goto ae
X:
	aL = 0
	goto aa
Y:
	aJ = E
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(aJ+20)))
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(ac))))
	if bW&8220 != 0 {
		aJ = ac
		goto af
	}
	aK = ac
	goto Z
C:
	F = 0
	bY = m.G1
	if bY == 2 {
		goto ag
	}
	H = w
	aM = F
	aN = F
	aO = F
ah:
	b7 = m.G1
	if b7 == 2 {
		goto ai
	}
	ad = F
aj:
	ce = m.G1
	if ce == 0 {
		goto ak
	}
	I = aM
	J = aN
	af = aO
al:
	cg = m.G1
	aP = 0
	if base.B2i32(cg == aP)|base.B2i32(ad == aP) != 0 {
		goto am
	}
	K = H
an:
	cj = m.G1
	ck = m.G1
	if ck != 0 {
		goto ao
	}
	aQ = base.B2i32(K == 2)
ap:
	if aQ != 0 {
		goto aq
	}
	aR = 1
ar:
	if aR != 0 {
		goto as
	}
	aU = I
at:
	co = m.G1
	if co == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aY = 1
	cy = m.G1
	if cy == aY {
		i = p
		j = w
		k = x
		l = u
		n = aY
		goto a
	}
	q = aX
	goto D
ag:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 16
	b2 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	b4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = b3
	aM = b6
	aN = b4
	aO = b5
	goto ah
f:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aW
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aV
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = I
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	aX = 0
	goto e
ai:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ad = cd
	goto aj
ak:
	cf = m.G0
	ae = cf - 16
	m.G0 = ae
	I = 2
	J = ae + 15
	af = ae
	goto al
am:
	m.StepsLeft = b - 1
	ch = Fn8429(m, H, J, 4643)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		aV = H
		aW = 0
		goto f
	}
	K = ch
	goto an
ao:
	aQ = J
	goto ap
aq:
	aR = cj
	goto ar
as:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(ad == 1) != 0 {
		goto av
	}
	aT = I
aw:
	aU = aT
	goto at
av:
	m.StepsLeft = b - 1
	cm = Fn7559(m, K)
	a = m.M
	b = m.StepsLeft
	aS = 1
	cn = m.G1
	if cn == aS {
		aV = K
		aW = aS
		goto f
	}
	aT = cm
	goto aw
au:
	m.G0 = af + 16
	aX = aU
	goto e
E:
	aZ = 2
	a0 = 0
	cA = m.G1
	if cA == aZ {
		goto ax
	}
	N = 16941830
	ah = aZ
	a1 = a0
ay:
	cI = m.G1
	if cI == 2 {
		goto az
	}
	a2 = a0
aA:
	cP = m.G1
	if cP == 0 {
		goto aB
	}
	ai = a1
aC:
	cR = m.G1
	a3 = 0
	if base.B2i32(cR == a3)|base.B2i32(a2 == a3) != 0 {
		goto aD
	}
	a5 = N
aE:
	cU = m.G1
	if cU == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c4 = m.G1
	if c4 == 1 {
		i = p
		j = w
		k = x
		l = q
		n = 2
		goto a
	}
	f = a6
	goto F
ax:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 12
	cE = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(ag)))
	cG = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	N = cF
	ah = cG
	a1 = cH
	goto ay
aG:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = a4
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = N
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ai
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 12
	a6 = 0
	goto g
az:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	a2 = cO
	goto aA
aB:
	cQ = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = cQ
	goto aC
aD:
	a4 = 0
	m.StepsLeft = b - 1
	cS = Fn7551(m, ai, N, ah, a4)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto aG
	}
	a5 = cS
	goto aE
aF:
	a6 = a5
	goto g
G:
	ak = 0
	c6 = m.G1
	if c6 == 2 {
		goto aH
	}
	am = f
	d = q
	a7 = ak
aI:
	de = m.G1
	if de == 2 {
		goto aJ
	}
	an = ak
aK:
	dl = m.G1
	if dl == 0 {
		goto aL
	}
	a8 = ak
	O = a7
aM:
	dn = m.G1
	if dn == 0 {
		goto aN
	}
aO:
	dp = m.G1
	a9 = 0
	if base.B2i32(dp == a9)|base.B2i32(an == a9) != 0 {
		goto aP
	}
	ap = d
aQ:
	ds = m.G1
	if ds == 0 {
		goto aR
	}
aS:
	P = ap
aT:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(an == 1) != 0 {
		goto aU
	}
	bb = P
aV:
	dw = m.G1
	if dw == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dG = m.G1
	if dG == 1 {
		i = p
		j = f
		k = x
		l = q
		n = 3
		goto a
	}
	bf = be
	goto H
aH:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 12
	da = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(al)))
	dc = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(al)+8))
	am = db
	d = dc
	a7 = dd
	goto aI
i:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = bd
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = am
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = O
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 12
	be = 0
	goto h
aJ:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	an = dk
	goto aK
aL:
	dm = m.G0
	ao = dm - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = d
	a8 = base.B2i32(d == 0)
	O = ao
	goto aM
aN:
	if a8 != 0 {
		goto j
	}
	if d&3 != 0 {
		goto j
	}
	do = *(*int32)(unsafe.Add(a, uint32(d)))
	if do&31 == 5 {
		P = d
		goto aT
	}
j:
	goto aO
aP:
	m.StepsLeft = b - 1
	dq = Fn6093(m, d, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		bc = d
		bd = 0
		goto i
	}
	ap = dq
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ap
	goto aS
aU:
	m.StepsLeft = b - 1
	du = Fn7632(m, am, P)
	a = m.M
	b = m.StepsLeft
	ba = 1
	dv = m.G1
	if dv == ba {
		bc = P
		bd = ba
		goto i
	}
	bb = du
	goto aV
aW:
	m.G0 = O + 16
	be = bb
	goto h
I:
	bg = p + 4
	dI = *(*int32)(unsafe.Add(a, uint32(bg)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	Q = bg
	h = int32(uint32(dJ)>>8) & 127
	goto J
K:
	ar = 0
	dL = m.G1
	if dL == 2 {
		goto aX
	}
	bi = ar
	bj = ar
aY:
	dS = m.G1
	if dS == 2 {
		goto aZ
	}
	bk = ar
a0:
	dZ = m.G1
	if dZ == 0 {
		goto a1
	}
	R = bi
	y = bj
a2:
	d2 = m.G1
	if d2 == 0 {
		goto a3
	}
a4:
	d3 = m.G1
	bn = 0
	if base.B2i32(d3 == bn)|base.B2i32(bk == bn) != 0 {
		goto a5
	}
a6:
	d5 = m.G1
	if d5 == 0 {
		goto a7
	}
a8:
	d6 = m.G1
	if d6 == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eg = m.G1
	if eg == 1 {
		i = Q
		j = f
		k = h
		l = q
		n = 4
		goto a
	}
	S = bp
	goto L
aX:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 8
	dP = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(bh)))
	dR = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	bi = dR
	bj = dQ
	goto aY
ba:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = 0
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = y
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = R
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 8
	bp = 0
	goto k
aZ:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bk = dY
	goto a0
a1:
	d0 = m.G0
	bl = d0 - 16
	m.G0 = bl
	if uint32(h) <= 111 {
		goto bb
	}
	bm = 0
bc:
	R = bm
	y = bl
	goto a2
bb:
	d1 = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[74])))
	bm = d1
	goto bc
a3:
	if R != 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn4012(m, 16906891, y)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		goto ba
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	m.G0 = y + 16
	bp = R
	goto k
M:
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	e2 = *(*int64)(unsafe.Add(a, uint32(as+4)))
	e3 = *(*int64)(unsafe.Add(a, uint32(as+12)))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = e3
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 5
	at = as
	goto N
O:
	bq = 0
	ej = m.G1
	if ej == 2 {
		goto bd
	}
	au = f
	av = 16940326
	U = g
	br = bq
be:
	es = m.G1
	if es == 2 {
		goto bf
	}
	bs = bq
bg:
	ez = m.G1
	if ez == 0 {
		goto bh
	}
	ax = br
bi:
	eB = m.G1
	bt = 0
	if base.B2i32(eB == bt)|base.B2i32(bs == bt) != 0 {
		goto bj
	}
bk:
	eE = m.G1
	if eE == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eO = m.G1
	if eO == 1 {
		i = at
		j = f
		k = h
		l = S
		n = 5
		goto a
	}
	goto P
bd:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 16
	en = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(T)))
	ep = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eq = *(*int32)(unsafe.Add(a, uint32(T)+8))
	er = *(*int32)(unsafe.Add(a, uint32(T)+12))
	au = eo
	av = ep
	U = eq
	br = er
	goto be
bm:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(V))) = au
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = ax
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 16
	goto l
bf:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bs = ey
	goto bg
bh:
	eA = m.G0
	aw = eA - 16
	m.G0 = aw
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = U
	ax = aw
	goto bi
bj:
	m.StepsLeft = b - 1
	eC = Fn7439(m, au, av, U)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		goto bm
	}
	goto bk
bl:
	m.G0 = ax + 16
	goto l
Q:
	m.G0 = g + 32
	m.StepsLeft = b
	return f
R:
	m.StepsLeft = b - 1
	Fn4019(m, z, 16885079)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		i = W
		j = z
		k = X
		l = Y
		n = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, a9, ba, bb, bc, bd, c, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, N, l, W, X, f, Y, at, au, av, aw, ax, bp, bq, br int32
	var bs, bt, bu, bv, g, bw, bx, O, ay, by, bz, bA, x, P, y, z int32
	var A, Z, bB, az, aa, bC, bD, bE, bF, bG, B, bH, bI, bJ, bK, bL int32
	var h, C, n, aA, aB, bM, bN, bO, bP, bQ, bR, bS, Q, bT, aC, R int32
	var D, bU, bV, aD, ab, bW, aE, bX, bY, E, bZ, b0, aF, aG, b1, S int32
	var ac, b2, aH, b3, b4, F, ad, b5, ae, aI, T, G, b6, aJ, aK, aL int32
	var b7, b8, af, b9, ca, cb, ag, ah, ai, cc, cd, ce, cf, cg, ch, H int32
	var ci, cj, ck, cl, cm, cn, aM, co, d, cp, aN, aO, aP, aj, o, i int32
	var p, cq, aQ, cr, cs, ct, cu, cv, aR, cw, cx, j, aS, cy, cz, cA int32
	var cB, cC, cD, cE, aT, cF, cG, ak, cH, cI, al, cJ, aU, aV, cK, cL int32
	var aW, aX, cM, cN, cO, cP, cQ, cR, cS, aY, cT, cU, cV, aZ, cW, I int32
	var cX, J, cY, cZ, c0, K, c1, c2, am, c3, c4, c5, c6, c7, an, c8 int32
	var c9, da, U, a0, a1, db, dc, dd, de, df, dg, dh, a2, di, dj, ao int32
	var ap, L, dk, a3, dl, dm, aq, dn, a4, do, dp, ar, a5, dq, dr, ds int32
	var dt, du, dv, as, dw, dx, dy, a6, dz, V, dA, dB, dC, a7, a8, dD int32
	var dE, dF, dG, q, r, s, t, u, v, w, dH, dI, dJ, dK, dL, dM int32
	var e, dN, dO, dP int32
	var dQ, dR int64
	_ = dE
	k = 0
	a9 = m.G1
	if a9 == 2 {
		goto k
	}
	N = l0
	l = l1
	W = l2
	X = l3
	f = l4
	Y = l5
	at = k
	au = k
	av = k
	aw = k
	ax = k
l:
	bp = m.G1
	if bp == 2 {
		goto m
	}
	g = k
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	x = X
	P = at
	y = au
	z = av
	A = aw
	Z = ax
p:
	bB = m.G1
	az = 0
	if base.B2i32(bB == az)|base.B2i32(g == az) != 0 {
		goto q
	}
r:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	d = x
t:
	cp = m.G1
	if cp == 0 {
		goto u
	}
	aj = f
	o = y
	i = z
	p = A
v:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	I = aj
x:
	cX = m.G1
	if cX == 0 {
		goto y
	}
	J = l
z:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 3) != 0 {
		goto A
	}
	K = I
B:
	c1 = m.G1
	if c1 == 0 {
		goto C
	}
D:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(g == 4) != 0 {
		goto E
	}
	V = J
F:
	dA = m.G1
	dB = m.G1
	if dB != 0 {
		goto G
	}
	if V != 0 {
		goto H
	}
I:
	a7 = base.B2i32(p&1048576 == 0)
J:
	if a7 != 0 {
		goto K
	}
	a8 = 1
L:
	if a8 != 0 {
		goto M
	}
N:
	dG = m.G1
	if dG == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 44
	bd = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = be
	l = bo
	W = bf
	X = bg
	f = bh
	Y = bi
	at = bj
	au = bk
	av = bl
	aw = bm
	ax = bn
	goto l
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = w
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = Z
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 44
	m.StepsLeft = b
	return 0
m:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	g = bv
	goto n
o:
	bx = m.G0
	O = bx - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = X
	ay = f + 8
	by = *(*int32)(unsafe.Add(a, uint32(ay)))
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	bA = *(*int32)(unsafe.Add(a, uint32(f+4)))
	x = O + 12
	P = O
	y = ay
	z = by
	A = bz
	Z = bA
	goto p
q:
	aa = 0
	bC = m.G1
	if bC == 2 {
		goto P
	}
	h = x
	C = z
	n = A
	aA = aa
	aB = aa
Q:
	bM = m.G1
	if bM == 2 {
		goto R
	}
	Q = aa
S:
	bT = m.G1
	if bT == 0 {
		goto T
	}
	R = aA
	D = aB
U:
	bU = m.G1
	if bU == 0 {
		goto V
	}
W:
	bV = m.G1
	if n != 0 {
		goto X
	}
	aD = 1
Y:
	ab = 0
	bW = m.G1
	if base.B2i32(bW == ab)|base.B2i32(Q == ab) != 0 {
		goto Z
	}
	aE = ab
aa:
	if aE != 0 {
		goto ab
	}
	E = n
ac:
	bZ = m.G1
	if bZ == 0 {
		goto ad
	}
	S = h
	ac = E
ae:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(Q == 1) != 0 {
		goto af
	}
ag:
	b4 = m.G1
	if b4 == 0 {
		goto ah
	}
	F = S
	ad = ac
d:
	b5 = m.G1
	if b5 == 0 {
		goto ai
	}
	aI = ad
aj:
	T = F
	G = aI
e:
	b6 = m.G1
	if b6 == 0 {
		goto ak
	}
	aK = T
	aL = G
al:
	b7 = m.G1
	if b7 == 0 {
		goto am
	}
	af = aK
an:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(Q == 2) != 0 {
		goto ao
	}
ap:
	cb = m.G1
	if cb == 0 {
		goto aq
	}
f:
	cl = m.G1
	if cl == 1 {
		q = l
		r = x
		s = f
		t = y
		u = z
		v = A
		w = 0
		goto a
	}
	goto r
P:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 20
	bG = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(B)))
	bI = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(B)+16))
	h = bH
	C = bI
	n = bJ
	aA = bL
	aB = bK
	goto Q
b:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ai
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ag
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = R
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 20
	goto f
R:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	Q = bS
	goto S
T:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	R = aC & 4
	D = aC
	goto U
V:
	if Z != 0 {
		F = h
		ad = n
		goto d
	}
	if D&5 != 1 {
		F = h
		ad = n
		goto d
	}
	goto W
X:
	aD = bV
	goto Y
Z:
	aE = aD
	goto aa
ab:
	m.StepsLeft = b - 1
	bX = Fn3616(m)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		ag = h
		ah = n
		ai = 0
		goto b
	}
	E = bX
	goto ac
ad:
	b0 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	if b0 != 1 {
		aG = E
		goto g
	}
	m.StepsLeft = b - 1
	aF = Fn3564(m, E)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		aG = aF
		goto g
	}
	T = h
	G = base.B2i32(C&32512 == 0)
	goto e
g:
	b1 = *(*int32)(unsafe.Add(a, _consts[7]))
	S = b1
	ac = aG
	goto ae
af:
	m.StepsLeft = b - 1
	Fn3992(m, S, 16885293, 0)
	a = m.M
	b = m.StepsLeft
	aH = 1
	b3 = m.G1
	if b3 == aH {
		ag = S
		ah = ac
		ai = aH
		goto b
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	ae = base.B2i32(C&32512 == 0)
	if C&32512 == 0 {
		T = F
		G = ae
		goto e
	}
	if R != 0 {
		aK = F
		aL = ae
		goto al
	}
	aI = ae
	goto aj
ak:
	if G != 0 {
		goto h
	}
	if R != 0 {
		goto h
	}
	aJ = D | 4096
ar:
	*(*int32)(unsafe.Add(a, uint32(T))) = aJ
as:
	goto f
h:
	if G == 0 {
		goto as
	}
	aJ = D & -4097
	goto ar
am:
	b8 = *(*int32)(unsafe.Add(a, _consts[7]))
	af = b8
	goto an
ao:
	m.StepsLeft = b - 1
	Fn3992(m, af, 16885502, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		ag = af
		ah = aL
		ai = 2
		goto b
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	cn = Fn5073(m, N)
	a = m.M
	b = m.StepsLeft
	aM = 1
	co = m.G1
	if co == aM {
		q = l
		r = x
		s = f
		t = y
		u = z
		v = A
		w = aM
		goto a
	}
	d = cn
	goto t
u:
	aN = d + 12
	aO = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	dQ = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(d+68))) = dQ
	aP = d + 76
	dR = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(aP))) = dR
	aj = aP
	o = d + 24
	i = aN
	p = aO
	goto v
w:
	aQ = 0
	cr = m.G1
	if cr == 2 {
		goto at
	}
	j = l
	aS = aQ
au:
	cy = m.G1
	if cy == 2 {
		goto av
	}
	aT = aQ
aw:
	cF = m.G1
	if cF == 0 {
		goto ax
	}
	ak = aS
ay:
	cH = m.G1
	if cH == 0 {
		goto az
	}
	al = ak
aA:
	cJ = m.G1
	aU = 0
	if base.B2i32(cJ == aU)|base.B2i32(aT == aU) != 0 {
		goto aB
	}
	aW = j
aC:
	aX = aW
aD:
	cM = m.G1
	if cM == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cW = m.G1
	if cW == 1 {
		q = l
		r = d
		s = aj
		t = o
		u = i
		v = p
		w = 2
		goto a
	}
	I = aZ
	goto x
at:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 8
	cv = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(aR)))
	cx = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	j = cw
	aS = cx
	goto au
aF:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = j
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = al
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 8
	aZ = 0
	goto i
av:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aT = cE
	goto aw
ax:
	cG = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = base.B2i32(cG&18432 == 2048)
	goto ay
az:
	if ak != 0 {
		aX = j
		goto aD
	}
	m.StepsLeft = b - 1
	cI = Fn6056(m, j)
	a = m.M
	b = m.StepsLeft
	al = cI
	goto aA
aB:
	aV = 1
	m.StepsLeft = b - 1
	cK = Fn7531(m, al, j, aV)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == aV {
		goto aF
	}
	aW = cK
	goto aC
aE:
	aZ = aX
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(o))) = I
	J = d + 8
	goto z
A:
	m.StepsLeft = b - 1
	cZ = Fn5096(m, I, W, Y)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		q = J
		r = d
		s = I
		t = o
		u = i
		v = p
		w = 3
		goto a
	}
	K = cZ
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	goto D
E:
	am = 0
	c3 = m.G1
	if c3 == 2 {
		goto aG
	}
	U = K
	a0 = am
	a1 = am
aH:
	db = m.G1
	if db == 2 {
		goto aI
	}
	a2 = am
aJ:
	di = m.G1
	if di == 0 {
		goto aK
	}
	ap = a0
	L = a1
aL:
	dk = m.G1
	a3 = 0
	if base.B2i32(dk == a3)|base.B2i32(a2 == a3) != 0 {
		goto aM
	}
	aq = U
aN:
	dn = m.G1
	if dn == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dz = m.G1
	if dz == 1 {
		q = J
		r = d
		s = K
		t = o
		u = i
		v = p
		w = 4
		goto a
	}
	V = a6
	goto F
aG:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 12
	c7 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(an)))
	c9 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	da = *(*int32)(unsafe.Add(a, uint32(an)+8))
	U = c8
	a0 = da
	a1 = c9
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
	as = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(as))) = U
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = ap
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	a6 = 0
	goto j
aI:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	a2 = dh
	goto aJ
aK:
	dj = m.G0
	ao = dj - 32
	m.G0 = ao
	ap = ao + 8
	L = ao
	goto aL
aM:
	m.StepsLeft = b - 1
	dl = Fn9710(m, U, ap)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto aP
	}
	aq = dl
	goto aN
aO:
	if aq != 0 {
		ar = aq
		goto c
	}
	a4 = 59
	do = int32(*(*uint8)(unsafe.Add(a, uint32(L)+8)))
	if do != 2 {
		ar = a4
		goto c
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if dp&36 != 0 {
		ar = a4
		goto c
	}
	a5 = 1
aQ:
	m.G0 = L + 32
	a6 = a5
	goto j
c:
	*(*int32)(unsafe.Add(a, _consts[38])) = ar
	a5 = 0
	goto aQ
G:
	a7 = V
	goto J
H:
	dC = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dC | 48
	goto I
K:
	a8 = dA
	goto L
M:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(g == 5) != 0 {
		goto aR
	}
aS:
	goto N
aR:
	m.StepsLeft = b - 1
	dE = Fn5273(m, d)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		q = V
		r = d
		s = K
		t = o
		u = i
		v = p
		w = 5
		goto a
	}
	goto aS
O:
	m.G0 = P + 16
	m.StepsLeft = b
	return N
}
func Fn5095(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, av, aw, ax, ay, az, j, aA, aB, aC, aD, aE, c, S, T, U int32
	var e, aF, aG, aH, aI, aJ, aK, aL, g, aM, aN, V, aO, W, aP, t int32
	var d, h, aQ, u, aR, X, Y, aS, E, Z, v, F, aT, aU, w, G int32
	var aV, aa, ab, aW, aX, aY, aZ, a0, H, a1, a2, a3, x, I, y, a4 int32
	var a5, a6, a7, a8, a9, ba, J, bb, ac, bc, bd, be, ad, bf, bg, ae int32
	var bh, bi, bj, bk, bl, bm, K, bn, bo, bp, af, bq, ag, k, f, br int32
	var bs, l, bt, ah, bu, bv, ai, bw, L, bx, z, by, N, bz, bA, bB int32
	var bC, bD, A, bE, bF, bG, bH, B, O, P, Q, bI, bJ, bK, bL, bM int32
	var bN, bO, bP, aj, ak, bQ, bR, al, bS, bT, bU, bV, bW, bX, bY, C int32
	var bZ, b0, b1, am, b2, n, b3, D, b4, b5, b6, b7, b8, b9, ca, an int32
	var cb, ao, ap, aq, ar, cc, as, at, au, cd, ce, R, cf, cg, ch, o int32
	var p, q, r, ci, cj, ck, cl, cm, cn, s, co, cp, cq int32
	_, _ = be, b7
	i = 0
	av = m.G1
	if av == 2 {
		goto g
	}
	c = l0
	S = i
	T = i
	U = i
	e = i
h:
	aF = m.G1
	if aF == 2 {
		goto i
	}
	g = i
j:
	aM = m.G1
	if aM == 0 {
		goto k
	}
	t = S
	d = T
	h = U
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
	u = t
n:
	aR = m.G1
	if aR == 0 {
		goto o
	}
	w = u
	G = e
p:
	aV = m.G1
	aa = 0
	if base.B2i32(aV == aa)|base.B2i32(g == aa) != 0 {
		goto q
	}
	ag = w
r:
	k = ag
	f = G
b:
	br = m.G1
	if br == 0 {
		goto s
	}
	l = k
t:
	bt = m.G1
	if l != 0 {
		goto u
	}
	ah = 1
v:
	if ah != 0 {
		goto w
	}
	z = l
x:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	n = z
z:
	b3 = m.G1
	if b3 != 0 {
		goto A
	}
	D = base.B2i32(10 < uint32(n))
B:
	b4 = m.G1
	if b4 == 0 {
		goto C
	}
D:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
c:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
	ao = c
G:
	ap = ao
	aq = n
	ar = D
H:
	cc = m.G1
	if cc == 0 {
		goto I
	}
	as = ap
	at = aq
	au = ar
J:
	cd = m.G1
	if cd == 0 {
		goto K
	}
	R = as
L:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	ch = m.G1
	if ch == 0 {
		goto O
	}
	m.StepsLeft = b
	return
g:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 20
	az = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = aA
	S = aE
	T = aB
	U = aC
	e = aD
	goto h
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = r
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	m.StepsLeft = b
	return
i:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 4
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	g = aL
	goto j
k:
	aN = m.G0
	V = aN - 16
	m.G0 = V
	aO = *(*int32)(unsafe.Add(a, uint32(c+20)))
	W = *(*int32)(unsafe.Add(a, uint32(aO+4)))
	aP = *(*int32)(unsafe.Add(a, _consts[75]))
	t = base.B2i32(W == aP)
	d = W
	h = V
	goto l
m:
	if t != 0 {
		ap = c
		aq = t
		ar = e
		goto H
	}
	u = base.B2i32(d == 0)
	goto n
o:
	if u != 0 {
		k = u
		f = e
		goto b
	}
	X = d & 3
	if X != 0 {
		k = X
		f = e
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = base.B2i32(Y&31 != 11)
	if Y&31 != 11 {
		k = aS
		f = e
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if E == 0 {
		as = c
		at = E
		au = e
		goto J
	}
	Z = E - -64
	v = *(*int32)(unsafe.Add(a, uint32(Z)))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(Z))) = F
	aT = base.B2i32(v == F)
	if v == F {
		k = aT
		f = v
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, _consts[77]))
	w = aU
	G = v
	goto p
q:
	ab = 0
	aW = m.G1
	if aW == 2 {
		goto P
	}
	x = d
	I = w
	y = ab
Q:
	a4 = m.G1
	if a4 == 2 {
		goto R
	}
	J = ab
S:
	bb = m.G1
	ac = 0
	if base.B2i32(bb == ac)|base.B2i32(J == ac) != 0 {
		goto T
	}
U:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(J == 1) != 0 {
		goto V
	}
W:
	bg = m.G1
	if bg == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bq = m.G1
	if bq == 1 {
		o = c
		p = w
		q = G
		r = 0
		goto a
	}
	ag = af
	goto r
P:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 12
	a0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	x = a1
	I = a2
	y = a3
	goto Q
e:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ae
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(K))) = x
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = y
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 12
	af = 0
	goto d
R:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	J = ba
	goto S
T:
	m.StepsLeft = b - 1
	Fn8497(m, x)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		ae = 0
		goto e
	}
	goto U
V:
	m.StepsLeft = b - 1
	be = Fn8500(m, x, I, y)
	a = m.M
	b = m.StepsLeft
	ad = 1
	bf = m.G1
	if bf == ad {
		ae = ad
		goto e
	}
	goto W
X:
	af = y
	goto d
s:
	bs = *(*int32)(unsafe.Add(a, _consts[78]))
	l = bs
	goto t
u:
	ah = bt
	goto v
w:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(g == 1) != 0 {
		goto Y
	}
	L = l
Z:
	bx = m.G1
	if bx == 0 {
		goto aa
	}
ab:
	z = L
	goto x
Y:
	m.StepsLeft = b - 1
	bv = Fn7938(m, 16939141, 7)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bw = m.G1
	if bw == ai {
		o = c
		p = l
		q = f
		r = ai
		goto a
	}
	L = bv
	goto Z
aa:
	*(*int32)(unsafe.Add(a, _consts[78])) = L
	goto ab
y:
	N = 0
	bz = m.G1
	if bz == 2 {
		goto ac
	}
	B = d
	O = z
	P = N
	Q = N
ad:
	bI = m.G1
	bJ = m.G1
	if bJ == 2 {
		goto ae
	}
	aj = N
af:
	if base.B2i32(bI == 0)|base.B2i32(aj == 0) != 0 {
		goto ag
	}
	al = B
ah:
	bS = m.G1
	if bS == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b2 = m.G1
	if b2 == 1 {
		o = c
		p = z
		q = f
		r = 2
		goto a
	}
	n = am
	goto z
ac:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	bF = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	B = bE
	O = bF
	P = bG
	Q = bH
	goto ad
aj:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = ak
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Q
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 16
	am = 0
	goto f
ae:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	aj = bP
	goto af
ag:
	ak = 0
	m.StepsLeft = b - 1
	bQ = Fn8636(m, B, O, P, Q, 10, ak)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto aj
	}
	al = bQ
	goto ah
ai:
	am = al
	goto f
A:
	D = f
	goto B
C:
	if D != 0 {
		goto c
	}
	if int32(1)<<(uint(n)%32)&1029 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	goto D
E:
	m.StepsLeft = b - 1
	b7 = Fn4145(m, 2830, d, 2831, d, h)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		o = c
		p = n
		q = D
		r = 3
		goto a
	}
	goto c
F:
	ca = *(*int32)(unsafe.Add(a, uint32(c+20)))
	an = ca + 40
	cb = 255
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(cb)
	ao = an
	goto G
I:
	m.G0 = h + 16
	m.StepsLeft = b
	return
K:
	ce = *(*int32)(unsafe.Add(a, _consts[76]))
	R = ce
	goto L
M:
	m.StepsLeft = b - 1
	Fn3992(m, R, 16848342, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		o = R
		p = at
		q = au
		r = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5471(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, bk, bl, bm, bn, bo, B, bp, bq, br, ad, aC, aD, bs, bt, bu int32
	var bv, bw, bx, by, d, bz, bA, aE, aF, aG, aH, o, i, r, aI, bB int32
	var aJ, ae, bC, aK, C, bD, bE, bF, bG, bH, D, bI, bJ, bK, aL, aM int32
	var aN, bL, bM, bN, bO, bP, bQ, bR, af, bS, bT, ag, aO, bU, E, F int32
	var ah, bV, aP, bW, bX, j, bY, ai, bZ, b0, b1, aQ, b2, b3, aR, aS int32
	var aT, b4, b5, b6, b7, b8, b9, G, ca, cb, cc, aU, cd, s, ce, cf int32
	var cg, ch, ci, cj, ck, cl, H, cm, cn, co, cp, cq, cr, cs, ct, aV int32
	var cu, cv, cw, cx, cy, cz, cA, aW, cB, cC, cD, cE, cF, aX, aY, cG int32
	var aj, cH, t, aZ, cI, I, cJ, cK, cL, l, cM, J, cN, cO, cP, K int32
	var cQ, a0, cR, cS, cT, cU, cV, ak, cW, cX, cY, L, al, a1, cZ, c0 int32
	var c1, c2, c3, c4, c5, a2, c6, c7, am, c8, a3, c9, da, a4, db, dc int32
	var dd, de, df, dg, dh, an, di, dj, dk, a5, dl, N, dm, dn, do, ao int32
	var dp, a6, O, dq, a7, dr, ap, aq, ds, dt, du, ar, as, dv, P, dw int32
	var dx, dy, a8, u, Q, dz, R, dA, dB, dC, dD, dE, v, dF, dG, dH int32
	var dI, dJ, p, a9, k, ba, bb, dK, dL, dM, dN, dO, dP, dQ, w, dR int32
	var dS, at, dT, bc, S, T, au, dU, bd, dV, dW, c, dX, x, dY, dZ int32
	var be, d0, d1, U, d2, av, aw, d3, d4, ax, d5, ay, d6, d7, d8, d9 int32
	var ea, V, W, X, Y, eb, ec, ed, ee, ef, eg, y, eh, ei, ej, bf int32
	var ek, Z, el, em, en, eo, ep, eq, er, es, aa, et, eu, ev, ew, ex int32
	var ey, ez, eA, bg, eB, eC, eD, eE, eF, eG, eH, bh, eI, eJ, eK, eL int32
	var eM, bi, eN, bj, eO, e, f, g, eP, eQ, eR, eS, eT, eU, ab, eV int32
	var eW, eX int32
	var eY, z, eZ, q, e0, az, n, aA, aB, ac, h float64
	A = 0
	bk = m.G1
	if bk == 2 {
		goto n
	}
	ad = l0
	aC = A
	aD = A
	z = float64(0)
o:
	bs = m.G1
	if bs == 2 {
		goto p
	}
	d = A
q:
	bz = m.G1
	if bz == 0 {
		goto r
	}
	o = ad
	i = aC
	r = aD
	aI = A
s:
	bB = m.G1
	if bB == 0 {
		goto t
	}
	ae = o
	q = z
u:
	bC = m.G1
	aK = 0
	if base.B2i32(bC == aK)|base.B2i32(d == aK) != 0 {
		goto v
	}
	s = ae
w:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	aj = i
y:
	cH = m.G1
	if cH == 0 {
		u = s
		Q = aj
		ac = q
		goto f
	}
	t = s
	aZ = aj
	n = q
z:
	cI = m.G1
	if cI != 0 {
		goto A
	}
	I = t + 16
B:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	l = I
D:
	cM = m.G1
	if cM != 0 {
		goto E
	}
	J = t + 32
F:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(d == 3) != 0 {
		goto G
	}
	K = J
H:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
	N = K
J:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(d == 5) != 0 {
		goto K
	}
	ao = N
L:
	dp = m.G1
	if dp == 0 {
		u = ao
		Q = l
		ac = n
		goto f
	}
	a6 = ao
	O = l
	aA = n
M:
	dq = m.G1
	if dq == 0 {
		goto N
	}
	aq = a6
O:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(d == 6) != 0 {
		goto P
	}
Q:
	du = m.G1
	if du == 0 {
		goto R
	}
	ar = aq
	as = O
	aB = aA
S:
	dv = m.G1
	if dv != 0 {
		goto T
	}
	P = ar + 16
U:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(d == 7) != 0 {
		goto V
	}
	a8 = P
W:
	u = a8
	Q = as
	ac = aB
f:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(d == 8) != 0 {
		goto X
	}
	Z = u
Y:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(d == 9) != 0 {
		goto Z
	}
	bj = Z
aa:
	eO = m.G1
	if eO == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	bq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eY = *(*float64)(unsafe.Add(a, uint32(B)+12))
	br = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ad = bp
	aC = br
	aD = bq
	z = eY
	goto o
a:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = g
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = e
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = r
	*(*float64)(unsafe.Add(a, uint32(ab)+12)) = h
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 20
	m.StepsLeft = b
	return 0
p:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	d = by
	goto q
r:
	bA = m.G0
	aE = 16
	aF = bA - aE
	m.G0 = aF
	aG = *(*int32)(unsafe.Add(a, uint32(ad+aE)))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	o = aG
	i = aH
	r = aF
	aI = base.B2i32(aH == 124)
	goto s
t:
	if aI != 0 {
		t = o
		aZ = i
		n = z
		goto z
	}
	if i == 83 {
		ar = o
		as = i
		aB = z
		goto S
	}
	if i != 55 {
		a6 = o
		O = i
		aA = z
		goto M
	}
	aJ = o + 16
	eZ = *(*float64)(unsafe.Add(a, uint32(aJ)))
	ae = aJ
	q = eZ
	goto u
v:
	C = 0
	bD = m.G1
	if bD == 2 {
		goto ac
	}
	az = q
	aL = C
	aM = C
	aN = C
ad:
	bL = m.G1
	if bL == 2 {
		goto ae
	}
	af = C
af:
	bS = m.G1
	if bS == 0 {
		goto ag
	}
	E = aL
	F = aM
	ah = aN
ah:
	bV = m.G1
	aP = 0
	if base.B2i32(bV == aP)|base.B2i32(af == aP) != 0 {
		goto ai
	}
	j = E
aj:
	bY = m.G1
	if bY == 0 {
		goto ak
	}
	ai = F
al:
	bZ = m.G1
	if bZ == 0 {
		goto am
	}
an:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(af == 1) != 0 {
		goto ao
	}
b:
	b3 = m.G1
	if b3 == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cd = m.G1
	if cd == 1 {
		e = ae
		f = i
		h = q
		g = 0
		goto a
	}
	s = aU
	goto w
ac:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 20
	bH = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bH)))
	e0 = *(*float64)(unsafe.Add(a, uint32(D)))
	bI = *(*int32)(unsafe.Add(a, uint32(D)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(D)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(D)+8))
	az = e0
	aL = bK
	aM = bI
	aN = bJ
	goto ad
h:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = aT
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*float64)(unsafe.Add(a, uint32(G))) = az
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = ah
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 20
	aU = 0
	goto g
ae:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	af = bR
	goto af
ag:
	bT = m.G0
	ag = bT - 16
	m.G0 = ag
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aO
	bU = *(*int32)(unsafe.Add(a, _consts[44]))
	E = aO
	F = bU
	ah = ag
	goto ah
ai:
	m.StepsLeft = b - 1
	bW = Fn4461(m, E, F, 4, 20)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		aR = E
		aS = F
		aT = 0
		goto h
	}
	j = bW
	goto aj
ak:
	*(*float64)(unsafe.Add(a, uint32(j+12))) = az
	ai = base.B2i32(j == 0)
	goto al
am:
	if ai != 0 {
		goto b
	}
	if j&3 != 0 {
		goto b
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if b0&8 != 0 {
		goto b
	}
	goto an
ao:
	m.StepsLeft = b - 1
	Fn8430(m, j)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	b2 = m.G1
	if b2 == aQ {
		aR = j
		aS = ai
		aT = aQ
		goto h
	}
	goto b
ap:
	m.G0 = ah + 16
	aU = j
	goto g
x:
	cf = m.G1
	if cf == 2 {
		goto aq
	}
	H = s
ar:
	cm = m.G1
	cn = m.G1
	if cn == 2 {
		goto as
	}
	aV = 0
at:
	if base.B2i32(cm == 0)|base.B2i32(aV == 0) != 0 {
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
i:
	aY = 1
	cG = m.G1
	if cG == aY {
		e = s
		f = i
		h = q
		g = aY
		goto a
	}
	aj = aX
	goto y
aq:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	H = cl
	goto ar
ax:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + aW
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = H
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + aW
	aX = 0
	goto i
as:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aV = ct
	goto at
au:
	m.StepsLeft = b - 1
	Fn6629(m, H)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto ax
	}
	goto av
aw:
	aX = H
	goto i
A:
	I = aZ
	goto B
C:
	m.StepsLeft = b - 1
	cK = Fn5473(m, I)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		e = t
		f = I
		h = n
		g = 2
		goto a
	}
	l = cK
	goto D
E:
	J = t
	goto F
G:
	m.StepsLeft = b - 1
	cO = Fn5473(m, J)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		e = J
		f = l
		h = n
		g = 3
		goto a
	}
	K = cO
	goto H
I:
	a0 = 0
	cR = m.G1
	if cR == 2 {
		goto ay
	}
	L = l
	al = K
	a1 = a0
az:
	cZ = m.G1
	if cZ == 2 {
		goto aA
	}
	a2 = a0
aB:
	c6 = m.G1
	if c6 == 0 {
		goto aC
	}
	am = a1
aD:
	c8 = m.G1
	a3 = 0
	if base.B2i32(c8 == a3)|base.B2i32(a2 == a3) != 0 {
		goto aE
	}
	a4 = L
aF:
	db = m.G1
	if db == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dl = m.G1
	if dl == 1 {
		e = K
		f = l
		h = n
		g = 4
		goto a
	}
	N = a5
	goto J
ay:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(ak)))
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	L = cW
	al = cX
	a1 = cY
	goto az
aH:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(an))) = L
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = am
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	a5 = 0
	goto j
aA:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	a2 = c5
	goto aB
aC:
	c7 = *(*int32)(unsafe.Add(a, _consts[79]))
	am = c7
	goto aD
aE:
	m.StepsLeft = b - 1
	c9 = Fn6869(m, am, L, al)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aH
	}
	a4 = c9
	goto aF
aG:
	a5 = a4
	goto j
K:
	m.StepsLeft = b - 1
	dn = Fn6657(m, N)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		e = N
		f = l
		h = n
		g = 5
		goto a
	}
	ao = dn
	goto L
N:
	a7 = (O - 1) & 65535
	if uint32(a7) <= 151 {
		goto aI
	}
	ap = 17012825
aJ:
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	aq = ap
	goto O
aI:
	dr = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[80])))
	ap = dr
	goto aJ
P:
	m.StepsLeft = b - 1
	Fn4012(m, 16999111, r)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		e = aq
		f = O
		h = aA
		g = 6
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	P = ar
	goto U
V:
	m.StepsLeft = b - 1
	dx = Fn5473(m, P)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		e = P
		f = as
		h = aB
		g = 7
		goto a
	}
	a8 = dx
	goto W
X:
	R = 0
	dA = m.G1
	if dA == 2 {
		goto aK
	}
	p = u
	a9 = R
	k = 1
	ba = R
	bb = R
aL:
	dK = m.G1
	if dK == 2 {
		goto aM
	}
	w = R
aN:
	dR = m.G1
	if dR == 0 {
		goto aO
	}
	S = a9
	T = ba
	au = bb
aP:
	dU = m.G1
	bd = 0
	if base.B2i32(dU == bd)|base.B2i32(w == bd) != 0 {
		goto aQ
	}
	c = S
aR:
	dX = m.G1
	if dX == 0 {
		goto aS
	}
	x = T
aT:
	dY = m.G1
	if dY == 0 {
		goto aU
	}
aV:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(w == 1) != 0 {
		goto aW
	}
e:
	d1 = m.G1
	if d1 == 0 {
		goto aX
	}
	U = k
aY:
	d2 = m.G1
	if d2 == 0 {
		goto aZ
	}
	aw = U
a0:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(w == 2) != 0 {
		goto a1
	}
a2:
	ax = aw
k:
	d5 = m.G1
	if d5 != 0 {
		goto a3
	}
	ay = base.B2i32(c == 0)
a4:
	d6 = m.G1
	if d6 == 0 {
		goto a5
	}
a6:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(w == 3) != 0 {
		goto a7
	}
c:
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
		e = u
		f = Q
		h = ac
		g = 8
		goto a
	}
	Z = bf
	goto Y
aK:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 20
	dE = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(v)))
	dG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dI = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	p = dJ
	a9 = dG
	k = dF
	ba = dH
	bb = dI
	goto aL
d:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = Y
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(y))) = W
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = au
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 20
	bf = 0
	goto l
aM:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	w = dQ
	goto aN
aO:
	dS = m.G0
	at = dS - 16
	m.G0 = at
	dT = *(*int32)(unsafe.Add(a, _consts[81]))
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bc
	S = dT
	T = bc
	au = at
	goto aP
aQ:
	m.StepsLeft = b - 1
	dV = Fn4461(m, T, S, 14, 20)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		V = S
		W = k
		X = T
		Y = 0
		goto d
	}
	c = dV
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = k
	x = base.B2i32(k == 0)
	goto aT
aU:
	if x != 0 {
		goto e
	}
	if k&3 != 0 {
		goto e
	}
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn4466(m, c, k)
	a = m.M
	b = m.StepsLeft
	be = 1
	d0 = m.G1
	if d0 == be {
		V = c
		W = k
		X = x
		Y = be
		goto d
	}
	goto e
aX:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = p
	U = base.B2i32(p == 0)
	goto aY
aZ:
	if U != 0 {
		ax = U
		goto k
	}
	av = p & 3
	if av != 0 {
		ax = av
		goto k
	}
	aw = av
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn4466(m, c, p)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		V = c
		W = aw
		X = x
		Y = 2
		goto d
	}
	goto a2
a3:
	ay = ax
	goto a4
a5:
	if ay != 0 {
		goto c
	}
	if c&3 != 0 {
		goto c
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if d7&8 != 0 {
		goto c
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn8430(m, c)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		V = c
		W = ay
		X = x
		Y = 3
		goto d
	}
	goto c
a8:
	m.G0 = au + 16
	bf = c
	goto l
Z:
	em = m.G1
	if em == 2 {
		goto a9
	}
	aa = Z
ba:
	et = m.G1
	eu = m.G1
	if eu == 2 {
		goto bb
	}
	bg = 0
bc:
	if base.B2i32(et == 0)|base.B2i32(bg == 0) != 0 {
		goto bd
	}
be:
	eC = m.G1
	if eC == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eN = m.G1
	if eN == 1 {
		e = Z
		f = Q
		h = ac
		g = 9
		goto a
	}
	bj = bi
	goto aa
a9:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	aa = es
	goto ba
bg:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = 0
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	bh = 4
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + bh
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = aa
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + bh
	bi = 0
	goto m
bb:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 4
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	bg = eA
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn6629(m, aa)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		goto bg
	}
	goto be
bf:
	bi = aa
	goto m
ab:
	m.G0 = r + 16
	m.StepsLeft = b
	return bj
}
func Fn5508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ak, al, am, an, ao, d, ap, aq, ar, as, at, au, av, c, j int32
	var g, R, S, T, U, aw, ax, ay, az, aA, aB, aC, q, aD, aE, V int32
	var W, X, k, l, e, n, aF, aG, aH, r, s, t, aI, Y, Z, aJ int32
	var aK, o, aL, aa, ab, p, ac, u, aM, E, F, v, w, aN, aO, ad int32
	var aP, ae, aQ, aR, G, x, aS, H, af, y, z, I, J, A, aT, aU int32
	var B, C, aV, ag, aW, aX, D, aY, ah, ai, aj, h, aZ, K, L, N int32
	var O, P, Q, a0, a1, a2, a3, a4, a5, f, a6, a7, a8 int32
	i = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	c = l0
	j = l1
	g = l2
	R = i
	S = i
	T = i
	U = i
e:
	aw = m.G1
	if aw == 2 {
		goto f
	}
	q = i
g:
	aD = m.G1
	if aD == 0 {
		goto h
	}
	k = R
	l = S
	e = T
	n = U
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	r = g
	s = l
	t = n
k:
	aI = m.G1
	Y = 0
	if base.B2i32(aI == Y)|base.B2i32(q == Y) != 0 {
		goto l
	}
	o = r
m:
	aL = m.G1
	if aL == 0 {
		goto n
	}
	p = o
	ac = s
	u = t
o:
	aM = m.G1
	if aM == 0 {
		goto p
	}
	v = k
	w = ac
q:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
	ae = c
s:
	aQ = m.G1
	if aQ == 0 {
		goto t
	}
	y = ae
	z = p
	I = v
	J = w
	A = u
c:
	aT = m.G1
	if aT == 0 {
		goto u
	}
	B = z
	C = I
v:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(q == 2) != 0 {
		goto w
	}
	D = B
x:
	aY = m.G1
	if aY == 0 {
		goto y
	}
	aj = C
z:
	h = aj
a:
	aZ = m.G1
	if aZ == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 28
	ao = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	at = *(*int32)(unsafe.Add(a, uint32(d)+20))
	au = *(*int32)(unsafe.Add(a, uint32(d)+24))
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = ap
	j = av
	g = aq
	R = ar
	S = as
	T = at
	U = au
	goto e
b:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = Q
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	a5 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 28
	m.StepsLeft = b
	return 0
f:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	q = aC
	goto g
h:
	aE = m.G0
	V = aE - 32
	m.G0 = V
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = 8
	k = X
	l = int32(uint32(W)>>(uint(X)%32))&127 - 88
	e = V
	n = W
	goto i
j:
	switch l {
	case 0:
		p = g
		ac = l
		u = n
		goto o
	case 1:
	default:
		y = c
		z = g
		I = k
		J = l
		A = n
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aH = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aH
	r = aG
	s = e + 16
	t = n >> 15
	goto k
l:
	Z = 1
	m.StepsLeft = b - 1
	aJ = Fn5416(m, j, t, r, 7, Z, s)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == Z {
		K = c
		L = r
		N = k
		O = s
		P = t
		Q = 0
		goto b
	}
	o = aJ
	goto m
n:
	aa = c + 12
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(o+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(aa))) = o
	*(*int32)(unsafe.Add(a, uint32(ab+4))) = o
	h = k
	goto a
p:
	E = p + 24
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		y = c
		z = p
		I = E
		J = F
		A = u
		goto c
	}
	v = E
	w = F
	goto q
r:
	m.StepsLeft = b - 1
	aO = Fn5420(m, j, c, w, 0)
	a = m.M
	b = m.StepsLeft
	ad = 1
	aP = m.G1
	if aP == ad {
		K = c
		L = p
		N = v
		O = w
		P = u
		Q = ad
		goto b
	}
	ae = aO
	goto s
t:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	G = aR
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = 8
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	H = int32(uint32(aS)>>(uint(x)%32)) & 127
	if H != 88 {
		goto C
	}
	af = *(*int32)(unsafe.Add(a, uint32(G+24)))
	if af != 0 {
		G = af
		goto B
	}
	h = x
	goto a
C:
	if H == 52 {
		h = x
		goto a
	}
	if H == 89 {
		h = x
		goto a
	}
	h = 40
	goto a
u:
	aU = *(*int32)(unsafe.Add(a, uint32(z+20)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 7
	B = aU
	C = A >> 15
	goto v
w:
	ag = 1
	m.StepsLeft = b - 1
	aW = Fn5416(m, j, C, B, 16, ag, e)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == ag {
		K = y
		L = B
		N = C
		O = J
		P = A
		Q = 2
		goto b
	}
	D = aW
	goto x
y:
	ah = y + 12
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(D+8))) = ai
	*(*int32)(unsafe.Add(a, uint32(ah))) = D
	*(*int32)(unsafe.Add(a, uint32(ai+4))) = D
	aj = 0
	goto z
A:
	m.G0 = e + 32
	m.StepsLeft = b
	return h
}
func Fn5658(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aA, aB, aC, aD, aE, p, aF, aG, aH, aI, aJ, f, Z, aa, ab int32
	var q, aK, aL, aM, aN, aO, aP, aQ, g, aR, aS, ac, aT, aU, r, s int32
	var t, aV, ad, aW, ae, aX, aY, N, aZ, u, a0, O, a1, a2, a3, a4 int32
	var a5, A, a6, a7, a8, a9, P, B, af, ag, ba, bb, bc, bd, be, bf int32
	var bg, ah, bh, bi, Q, ai, R, S, bj, aj, ak, bk, bl, al, bm, bn int32
	var bo, bp, bq, br, bs, C, bt, bu, bv, am, an, bw, T, bx, by, D int32
	var ao, bz, U, bA, bB, bC, bD, bE, V, bF, bG, bH, e, ap, W, bI int32
	var bJ, bK, bL, bM, bN, bO, v, bP, bQ, E, bR, aq, bS, bT, c, bU int32
	var ar, bV, bW, as, w, bX, bY, at, bZ, b0, F, b1, b2, b3, b4, b5 int32
	var b6, b7, b8, G, H, I, J, b9, ca, cb, cc, cd, ce, X, cf, cg int32
	var ch, au, ci, h, cj, ck, cl, x, y, cm, av, cn, co, cp, Y, cq int32
	var K, cr, cs, aw, ct, cu, d, cv, ax, i, cw, cx, ay, cy, cz, cA int32
	var az, L, cB, j, k, l, n, cC, cD, cE, cF, cG, cH, z, cI, cJ int32
	var cK int32
	_ = b6
	o = 0
	aA = m.G1
	if aA == 2 {
		goto j
	}
	f = l0
	Z = o
	aa = o
	ab = o
	q = o
k:
	aK = m.G1
	if aK == 2 {
		goto l
	}
	g = o
m:
	aR = m.G1
	if aR == 0 {
		goto n
	}
	r = Z
	s = aa
	t = ab
o:
	aV = m.G1
	if s != 0 {
		goto p
	}
	ad = 1
q:
	if ad != 0 {
		goto r
	}
	u = s
s:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	T = r
u:
	bx = m.G1
	by = m.G1
	if by != 0 {
		goto v
	}
	D = base.B2i32(T == 0)
w:
	if D != 0 {
		goto x
	}
	ao = 1
y:
	if ao == 0 {
		L = f
		goto e
	}
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	h = u
A:
	cj = m.G1
	if cj == 0 {
		goto B
	}
	x = D
	y = q
C:
	cm = m.G1
	if x != 0 {
		goto D
	}
	av = 1
E:
	if av != 0 {
		goto F
	}
	K = x
G:
	cr = m.G1
	if cr == 0 {
		goto H
	}
I:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
	d = K
K:
	cv = m.G1
	if cv == 0 {
		goto L
	}
	ay = h
M:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
	az = f
O:
	L = az
e:
	cB = m.G1
	if cB == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	aG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = aF
	Z = aJ
	aa = aG
	ab = aH
	q = aI
	goto k
a:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = n
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = l
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 20
	m.StepsLeft = b
	return 0
l:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	g = aQ
	goto m
n:
	aS = m.G0
	ac = aS - 16
	m.G0 = ac
	aT = *(*int32)(unsafe.Add(a, _consts[83]))
	aU = *(*int32)(unsafe.Add(a, _consts[84]))
	r = aU
	s = aT
	t = ac
	goto o
p:
	ad = aV
	goto q
r:
	aW = m.G1
	ae = 0
	if base.B2i32(aW == ae)|base.B2i32(g == ae) != 0 {
		goto Q
	}
	N = s
R:
	aZ = m.G1
	if aZ == 0 {
		goto S
	}
T:
	u = N
	goto s
Q:
	m.StepsLeft = b - 1
	aX = Fn7938(m, 16868691, 9)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		j = r
		k = s
		l = q
		n = 0
		goto a
	}
	N = aX
	goto R
S:
	*(*int32)(unsafe.Add(a, _consts[83])) = N
	goto T
t:
	O = 0
	a1 = m.G1
	if a1 == 2 {
		goto U
	}
	P = r
	B = u
	af = O
	ag = O
V:
	ba = m.G1
	if ba == 2 {
		goto W
	}
	ah = O
X:
	bh = m.G1
	if bh == 0 {
		goto Y
	}
	R = af
	S = ag
Z:
	bj = m.G1
	aj = 0
	if base.B2i32(bj == aj)|base.B2i32(ah == aj) != 0 {
		goto aa
	}
	al = B
ab:
	bm = m.G1
	if bm == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	an = 1
	bw = m.G1
	if bw == an {
		j = r
		k = u
		l = q
		n = an
		goto a
	}
	T = am
	goto u
U:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 16
	a5 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	a7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	P = a6
	B = a7
	af = a9
	ag = a8
	goto V
ad:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ak
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(C))) = P
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = R
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 16
	am = 0
	goto g
W:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ah = bg
	goto X
Y:
	bi = m.G0
	Q = bi - 16
	m.G0 = Q
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ai
	R = ai
	S = Q
	goto Z
aa:
	ak = 0
	m.StepsLeft = b - 1
	bk = Fn8634(m, R, P, B, ak)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		goto ad
	}
	al = bk
	goto ab
ac:
	m.G0 = S + 16
	am = al
	goto g
v:
	D = T
	goto w
x:
	ao = bx
	goto y
z:
	U = 0
	bA = m.G1
	if bA == 2 {
		goto ae
	}
	e = f
	ap = U
	W = U
af:
	bI = m.G1
	if bI == 2 {
		goto ag
	}
	v = U
ah:
	bP = m.G1
	if bP == 0 {
		goto ai
	}
	E = ap
aj:
	bR = m.G1
	aq = 0
	if base.B2i32(bR == aq)|base.B2i32(v == aq) != 0 {
		goto ak
	}
	c = E
al:
	bU = m.G1
	if bU == 0 {
		goto am
	}
	w = W
an:
	bX = m.G1
	if bX == 0 {
		goto ao
	}
ap:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(v == 1) != 0 {
		goto aq
	}
f:
	b0 = m.G1
	if b0 != 0 {
		goto ar
	}
	F = base.B2i32(c == 0)
as:
	b1 = m.G1
	if b1 == 0 {
		goto at
	}
au:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(v == 2) != 0 {
		goto av
	}
b:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(v == 3) != 0 {
		goto aw
	}
ax:
	b8 = m.G1
	if b8 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ci = m.G1
	if ci == 1 {
		j = D
		k = u
		l = q
		n = 2
		goto a
	}
	h = au
	goto A
ae:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(V)))
	bG = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(V)+4))
	e = bF
	ap = bH
	W = bG
	goto af
c:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = J
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(X))) = G
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = I
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 12
	au = 0
	goto h
ag:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	v = bO
	goto ah
ai:
	bQ = *(*int32)(unsafe.Add(a, _consts[84]))
	E = bQ
	goto aj
ak:
	m.StepsLeft = b - 1
	bS = Fn4472(m, E, 4, 17974708)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		G = e
		H = E
		I = W
		J = 0
		goto c
	}
	c = bS
	goto al
am:
	ar = c + 20
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c+16))))
	if bV&1 != 0 {
		goto az
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bW
aA:
	*(*int32)(unsafe.Add(a, uint32(as))) = e
	w = base.B2i32(e == 0)
	goto an
az:
	as = ar
	goto aA
ao:
	if w != 0 {
		goto f
	}
	if e&3 != 0 {
		goto f
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4466(m, c, e)
	a = m.M
	b = m.StepsLeft
	at = 1
	bZ = m.G1
	if bZ == at {
		G = e
		H = c
		I = w
		J = at
		goto c
	}
	goto f
ar:
	F = e
	goto as
at:
	if F != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b2&8 != 0 {
		goto b
	}
	goto au
av:
	m.StepsLeft = b - 1
	Fn8430(m, c)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		G = F
		H = c
		I = w
		J = 2
		goto c
	}
	goto b
aw:
	m.StepsLeft = b - 1
	b6 = Fn6630(m, c)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		G = F
		H = c
		I = w
		J = 3
		goto c
	}
	goto ax
ay:
	au = c
	goto h
B:
	ck = *(*int32)(unsafe.Add(a, _consts[84]))
	cl = *(*int32)(unsafe.Add(a, _consts[85]))
	x = cl
	y = ck
	goto C
D:
	av = cm
	goto E
F:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(g == 3) != 0 {
		goto aB
	}
	Y = x
aC:
	cq = m.G1
	if cq == 0 {
		goto aD
	}
aE:
	K = Y
	goto G
aB:
	m.StepsLeft = b - 1
	co = Fn7938(m, 16868691, 9)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		j = x
		k = h
		l = y
		n = 3
		goto a
	}
	Y = co
	goto aC
aD:
	*(*int32)(unsafe.Add(a, _consts[85])) = Y
	goto aE
H:
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	goto I
J:
	aw = 1
	m.StepsLeft = b - 1
	ct = Fn8624(m, y, K, aw, t)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == aw {
		j = K
		k = h
		l = y
		n = 4
		goto a
	}
	d = ct
	goto K
L:
	if d == h {
		L = f
		goto e
	}
	if d == 0 {
		goto i
	}
	if d&3 != 0 {
		goto i
	}
	i = d + 4
d:
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	cx = *(*int32)(unsafe.Add(a, _consts[84]))
	if cw != cx {
		L = f
		goto e
	}
	ay = i
	goto M
i:
	switch d {
	case 0:
		i = 18723972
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
	ax = 18725468
aI:
	i = ax
	goto d
aG:
	i = 18723968
	goto d
aF:
	i = 18723964
	goto d
aH:
	ax = 18723900
	goto aI
N:
	m.StepsLeft = b - 1
	cz = Fn5662(m, d)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		j = d
		k = ay
		l = y
		n = 5
		goto a
	}
	az = cz
	goto O
P:
	m.G0 = t + 16
	m.StepsLeft = b
	return L
}
func Fn5729(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, by, bz, bA, bB, bC, r, bD, bE, bF, bG, bH, c, e, ay, az int32
	var aA, bI, bJ, bK, bL, bM, bN, bO, f, bP, bQ, aB, aC, s, d, t int32
	var bR, bS, V, W, bT, aD, bU, bV, g, bW, X, Y, bX, bY, aE, bZ int32
	var b0, aF, b1, b2, aG, h, b3, b4, aH, b5, Z, b6, b7, u, b8, b9 int32
	var ca, cb, cc, y, cd, ce, cf, cg, z, aI, aJ, aK, ch, ci, cj, ck int32
	var cl, cm, cn, aL, co, cp, aa, aM, aN, aO, aP, aQ, cq, A, cr, aR int32
	var B, aS, C, cs, aT, ct, aU, aV, aW, aX, aY, cu, ab, ac, cv, aZ int32
	var cw, cx, cy, cz, cA, cB, cC, cD, D, cE, cF, cG, a0, cH, cI, E int32
	var cJ, cK, F, cL, cM, ad, cN, a1, cO, a2, G, cP, ae, cQ, cR, cS int32
	var cT, cU, i, cV, cW, cX, cY, cZ, c0, af, ag, ah, ai, a3, a4, c1 int32
	var c2, c3, c4, c5, c6, c7, a5, c8, c9, aj, a6, ak, al, da, a7, db int32
	var dc, dd, de, df, dg, dh, di, dj, j, dk, dl, dm, dn, H, do, dp int32
	var I, dq, J, dr, v, ds, dt, du, dv, dw, K, dx, dy, dz, dA, L int32
	var a8, a9, ba, dB, dC, dD, dE, dF, dG, dH, bb, dI, dJ, am, bc, bd int32
	var be, bf, bg, dK, N, dL, bh, O, bi, P, dM, bj, dN, bk, bl, bm int32
	var bn, bo, dO, an, ao, dP, bp, dQ, dR, dS, dT, dU, dV, dW, dX, Q int32
	var dY, dZ, d0, d1, ap, d2, aq, d3, d4, d5, d6, d7, k, d8, d9, ea int32
	var eb, ec, ed, ar, as, at, R, bq, br, ee, ef, eg, eh, ei, ej, ek int32
	var bs, el, em, au, bt, av, aw, en, bu, eo, ep, bv, eq, er, es, et int32
	var eu, ev, ew, l, ex, ey, ez, bw, eA, bx, eB, S, T, U, eC, eD int32
	var ax, eE, eF, eG, n, o, p, q, eH, eI, eJ, eK, eL, eM, w, eN int32
	var eO, eP int32
	_ = db
	x = 0
	by = m.G1
	if by == 2 {
		goto o
	}
	c = l0
	e = l1
	ay = x
	az = x
	aA = x
p:
	bI = m.G1
	if bI == 2 {
		goto q
	}
	f = x
r:
	bP = m.G1
	if bP == 0 {
		goto s
	}
	s = ay
	d = az
	t = aA
t:
	bR = m.G1
	if bR == 0 {
		goto u
	}
	W = s
v:
	bT = m.G1
	aD = 0
	if base.B2i32(bT == aD)|base.B2i32(f == aD) != 0 {
		goto w
	}
	g = e
x:
	bW = m.G1
	if bW == 0 {
		goto y
	}
	h = W
z:
	b3 = m.G1
	if b3 != 0 {
		goto A
	}
	if h != 0 {
		H = h
		goto B
	}
	b4 = *(*int32)(unsafe.Add(a, _consts[12]))
	aH = base.B2i32(b4 == 0)
C:
	b5 = m.G1
	if aH|b5 == 0 {
		goto D
	}
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
F:
	cI = m.G1
	if cI == 0 {
		goto G
	}
	a2 = h
H:
	G = a2
d:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
J:
	H = G
B:
	do = m.G1
	if do == 0 {
		goto K
	}
	I = c
L:
	dq = m.G1
	if dq == 0 {
		goto M
	}
	J = I
N:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
P:
	ap = J
Q:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(f == 4) != 0 {
		goto R
	}
	bx = ap
S:
	eB = m.G1
	if eB == 0 {
		goto T
	}
	S = bx
	T = g
	U = H
b:
	eC = m.G1
	if eC == 0 {
		goto U
	}
	ax = S
V:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
X:
	eG = m.G1
	if eG == 0 {
		goto Y
	}
	m.StepsLeft = b
	return
o:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	bE = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bD
	e = bH
	ay = bE
	az = bF
	aA = bG
	goto p
a:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = q
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(w))) = n
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = t
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 20
	m.StepsLeft = b
	return
q:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	f = bO
	goto r
s:
	bQ = m.G0
	aB = bQ - 16
	m.G0 = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c+32)))
	s = base.B2i32(aC == 0)
	d = aB
	t = aC
	goto t
u:
	if s != 0 {
		S = c
		T = e
		U = s
		goto b
	}
	if t&3 != 0 {
		S = c
		T = e
		U = s
		goto b
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	V = bS & 8
	if V != 0 {
		S = c
		T = e
		U = V
		goto b
	}
	W = V
	goto v
w:
	m.StepsLeft = b - 1
	bU = Fn7525(m, e)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		n = c
		o = e
		p = W
		q = 0
		goto a
	}
	g = bU
	goto x
y:
	X = *(*int32)(unsafe.Add(a, uint32(c+36)))
	Y = *(*int32)(unsafe.Add(a, uint32(c+32)))
	bX = *(*int32)(unsafe.Add(a, uint32(X)))
	if bX&12288 != 4096 {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bY&12288 != 4096 {
		goto c
	}
	aE = 16
	bZ = *(*int32)(unsafe.Add(a, uint32(X+aE)))
	b0 = *(*int32)(unsafe.Add(a, uint32(Y+aE)))
	if bZ != b0 {
		goto c
	}
	aF = 12
	b1 = *(*int32)(unsafe.Add(a, uint32(X+aF)))
	b2 = *(*int32)(unsafe.Add(a, uint32(Y+aF)))
	if b1 == b2 {
		aG = 6
		goto Z
	}
c:
	aG = 0
Z:
	h = aG
	goto z
A:
	aH = h
	goto C
D:
	Z = c + 56
	b6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = b6 + 1
	G = Z
	goto d
E:
	u = 0
	b8 = m.G1
	if b8 == 2 {
		goto aa
	}
	z = d
	aI = u
	aJ = u
	aK = u
ab:
	ch = m.G1
	if ch == 2 {
		goto ac
	}
	aL = u
ad:
	co = m.G1
	if co == 0 {
		goto ae
	}
	aR = u
	B = aI
	aS = aJ
	C = aK
af:
	cs = m.G1
	if cs == 0 {
		goto ag
	}
	ac = aS
ah:
	cv = m.G1
	aZ = 0
	if base.B2i32(cv == aZ)|base.B2i32(aL == aZ) != 0 {
		goto ai
	}
e:
	cx = m.G1
	if cx == 0 {
		goto aj
	}
f:
	a0 = 1
	cH = m.G1
	if cH == a0 {
		n = c
		o = g
		p = h
		q = a0
		goto a
	}
	goto F
aa:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(y)))
	ce = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = cd
	aI = cg
	aJ = ce
	aK = cf
	goto ab
ak:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(D))) = z
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 16
	goto f
ac:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aL = cn
	goto ad
ae:
	cp = m.G0
	aa = cp - 16
	m.G0 = aa
	aM = *(*int32)(unsafe.Add(a, _consts[68]))
	aN = *(*int32)(unsafe.Add(a, _consts[12]))
	if aN != 0 {
		A = aN
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aO
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(aO+28)))
	if aQ == aP {
		A = aP
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(aQ+12)))
	A = cq
g:
	cr = *(*int32)(unsafe.Add(a, uint32(aM+44)))
	aR = base.B2i32(A != cr)
	B = aa
	aS = A
	C = aM
	goto af
ag:
	if aR == 0 {
		goto al
	}
	aV = *(*int32)(unsafe.Add(a, _consts[12]))
	if aV != 0 {
		ab = aV
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aW
	aX = 0
	aY = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	if aY == aX {
		ab = aX
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aY+12)))
	ab = cu
h:
	ac = ab
	goto ah
al:
	aT = C + 48
	ct = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = ct + 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	goto e
ai:
	m.StepsLeft = b - 1
	Fn9085(m, ac, C, z)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto ak
	}
	goto e
aj:
	m.G0 = B + 16
	goto f
G:
	E = c + 56
	cJ = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = cJ + 1
	cK = *(*int32)(unsafe.Add(a, _consts[12]))
	if cK != 0 {
		G = E
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[68]))
	cL = *(*int32)(unsafe.Add(a, uint32(F+184)))
	cM = *(*int32)(unsafe.Add(a, uint32(F+44)))
	if cL == cM {
	}
	ad = F + 48
	cN = *(*int32)(unsafe.Add(a, uint32(ad)))
	a1 = cN - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	cO = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cO == 0 {
		goto am
	}
an:
	a2 = E
	goto H
am:
	*(*int32)(unsafe.Add(a, uint32(F+44))) = 0
	goto an
I:
	ae = 0
	cQ = m.G1
	if cQ == 2 {
		goto ao
	}
	af = 3207
	ag = c
	ah = 3206
	ai = c
	a3 = ae
	a4 = ae
ap:
	c1 = m.G1
	if c1 == 2 {
		goto aq
	}
	a5 = ae
ar:
	c8 = m.G1
	if c8 == 0 {
		goto as
	}
	ak = a3
	al = a4
at:
	da = m.G1
	a7 = 0
	if base.B2i32(da == a7)|base.B2i32(a5 == a7) != 0 {
		goto au
	}
av:
	dd = m.G1
	if dd == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dn = m.G1
	if dn == 1 {
		n = c
		o = g
		p = G
		q = 2
		goto a
	}
	goto J
ao:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 24
	cU = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(i)))
	cW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	af = cV
	ag = cW
	ah = cX
	ai = cY
	a3 = c0
	a4 = cZ
	goto ap
ax:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ak
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 24
	goto i
aq:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	a5 = c7
	goto ar
as:
	c9 = m.G0
	aj = c9 - 16
	m.G0 = aj
	a6 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = a6
	ak = a6
	al = aj
	goto at
au:
	m.StepsLeft = b - 1
	db = Fn4148(m, ak, af, ag, ah, ai)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto ax
	}
	goto av
aw:
	m.G0 = al + 16
	goto i
K:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	dp = *(*int32)(unsafe.Add(a, _consts[12]))
	I = dp
	goto L
M:
	if I != 0 {
		ap = I
		goto Q
	}
	J = d + 12
	goto N
O:
	v = 0
	ds = m.G1
	if ds == 2 {
		goto ay
	}
	L = J
	a8 = v
	a9 = v
	ba = v
az:
	dB = m.G1
	if dB == 2 {
		goto aA
	}
	bb = v
aB:
	dI = m.G1
	if dI == 0 {
		goto aC
	}
	bh = v
	O = a8
	bi = a9
	P = ba
aD:
	dM = m.G1
	if dM == 0 {
		goto aE
	}
	ao = bi
aF:
	dP = m.G1
	bp = 0
	if base.B2i32(dP == bp)|base.B2i32(bb == bp) != 0 {
		goto aG
	}
j:
	dR = m.G1
	if dR == 0 {
		goto aH
	}
k:
	d1 = m.G1
	if d1 == 1 {
		n = J
		o = g
		p = H
		q = 3
		goto a
	}
	goto P
ay:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 16
	dw = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(K)))
	dy = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = dx
	a8 = dA
	a9 = dy
	ba = dz
	goto az
aI:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 16
	goto k
aA:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	bb = dH
	goto aB
aC:
	dJ = m.G0
	am = dJ - 16
	m.G0 = am
	bc = *(*int32)(unsafe.Add(a, _consts[68]))
	bd = *(*int32)(unsafe.Add(a, _consts[12]))
	if bd != 0 {
		N = bd
		goto l
	}
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = be
	bf = 0
	bg = *(*int32)(unsafe.Add(a, uint32(be+28)))
	if bg == bf {
		N = bf
		goto l
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bg+12)))
	N = dK
l:
	dL = *(*int32)(unsafe.Add(a, uint32(bc+44)))
	bh = base.B2i32(N != dL)
	O = am
	bi = N
	P = bc
	goto aD
aE:
	if bh == 0 {
		goto aJ
	}
	bl = *(*int32)(unsafe.Add(a, _consts[12]))
	if bl != 0 {
		an = bl
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bm
	bn = 0
	bo = *(*int32)(unsafe.Add(a, uint32(bm+28)))
	if bo == bn {
		an = bn
		goto m
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bo+12)))
	an = dO
m:
	ao = an
	goto aF
aJ:
	bj = P + 48
	dN = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = dN + 1
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	*(*int32)(unsafe.Add(a, uint32(L))) = bk
	goto j
aG:
	m.StepsLeft = b - 1
	Fn9085(m, ao, P, L)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto aI
	}
	goto j
aH:
	m.G0 = O + 16
	goto k
R:
	aq = 0
	d3 = m.G1
	if d3 == 2 {
		goto aK
	}
	ar = 3209
	as = d
	at = 3210
	R = d
	bq = aq
	br = aq
aL:
	ee = m.G1
	if ee == 2 {
		goto aM
	}
	bs = aq
aN:
	el = m.G1
	if el == 0 {
		goto aO
	}
	av = bq
	aw = br
aP:
	en = m.G1
	bu = 0
	if base.B2i32(en == bu)|base.B2i32(bs == bu) != 0 {
		goto aQ
	}
	bv = R
aR:
	eq = m.G1
	if eq == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	eA = m.G1
	if eA == 1 {
		n = ap
		o = g
		p = H
		q = 4
		goto a
	}
	bx = bw
	goto S
aK:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 24
	d7 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(k)))
	d9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(k)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ed = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ar = d8
	as = d9
	at = ea
	R = eb
	bq = ed
	br = ec
	goto aL
aT:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = 0
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 4
	ew = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = av
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + 24
	bw = 0
	goto n
aM:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bs = ek
	goto aN
aO:
	em = m.G0
	au = em - 16
	m.G0 = au
	bt = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(au)+12)) = bt
	av = bt
	aw = au
	goto aP
aQ:
	m.StepsLeft = b - 1
	eo = Fn4148(m, av, ar, as, at, R)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		goto aT
	}
	bv = eo
	goto aR
aS:
	m.G0 = aw + 16
	bw = bv
	goto n
T:
	m.G0 = d + 16
	m.StepsLeft = b
	return
U:
	eD = *(*int32)(unsafe.Add(a, _consts[8]))
	ax = eD
	goto V
W:
	m.StepsLeft = b - 1
	Fn3992(m, ax, 16873866, 0)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		n = ax
		o = T
		p = U
		q = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5816(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aE, aF, aG, aH, aI, q, aJ, aK, aL, aM, aN, e, O, B, l int32
	var n, aO, aP, aQ, aR, aS, aT, aU, d, aV, ah, aW, aX, r, aY, ai int32
	var aZ, a0, aj, a1, P, a2, c, a3, ak, s, t, a4, al, am, an, u int32
	var C, Q, D, a5, a6, a7, R, a8, S, ao, ap, T, U, V, W, X int32
	var a9, aq, v, E, Y, ba, w, bb, F, bc, bd, be, Z, bf, x, G int32
	var bg, ar, as, at, o, H, aa, I, bh, bi, bj, ab, bk, ac, au, av int32
	var ad, aw, ax, ay, az, y, J, K, L, z, bl, bm, bn, ae, bo, N int32
	var aA, af, aB, aC, bp, ag, bq, br, bs, aD, bt, f, g, h, i, j int32
	var k, bu, bv, bw, bx, by, bz, A, bA, bB, bC int32
	p = 0
	aE = m.G1
	if aE == 2 {
		goto c
	}
	e = l0
	O = p
	B = p
	l = p
	n = p
d:
	aO = m.G1
	if aO == 2 {
		goto e
	}
	d = p
f:
	aV = m.G1
	ah = 0
	if base.B2i32(aV == ah)|base.B2i32(d == ah) != 0 {
		goto g
	}
	r = O
h:
	aY = m.G1
	if r != 0 {
		goto i
	}
	ai = 1
j:
	if ai != 0 {
		goto k
	}
	c = e
l:
	a3 = m.G1
	if a3 == 0 {
		goto m
	}
	s = r
	t = B
n:
	a4 = m.G1
	if a4 == 0 {
		goto o
	}
	am = s
	an = n
p:
	u = am
	C = t
	Q = l
	D = an
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(d == 2) != 0 {
		goto r
	}
	R = Q
s:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
	U = u
	V = C
	W = R
	X = D
u:
	a9 = m.G1
	if a9 == 0 {
		y = c
		J = U
		K = V
		L = W
		z = X
		goto b
	}
	aq = U
	v = V
	E = W
	Y = X
v:
	ba = m.G1
	if ba != 0 {
		goto w
	}
	w = base.B2i32(-5 < v)
x:
	bb = m.G1
	if bb == 0 {
		goto y
	}
	F = v
z:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(d == 3) != 0 {
		goto A
	}
	Z = c
B:
	bf = m.G1
	if bf == 0 {
		goto C
	}
	x = Z
	G = F
D:
	bg = m.G1
	if bg == 0 {
		goto E
	}
	as = w
	at = Y
F:
	o = as
	H = G
	aa = E
	I = at
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	ab = aa
I:
	bk = m.G1
	if bk == 0 {
		goto J
	}
	aw = o
	ax = H
	ay = ab
	az = I
K:
	y = x
	J = aw
	K = ax
	L = ay
	z = az
b:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
	ae = y
M:
	bo = m.G1
	if bo == 0 {
		goto N
	}
	N = ae
	aA = J
	af = K
	aB = L
	aC = z
O:
	bp = m.G1
	if bp != 0 {
		goto P
	}
	ag = af - 5
Q:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(d == 6) != 0 {
		goto R
	}
	aD = N
S:
	bt = m.G1
	if bt == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 20
	aI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+16))
	e = aJ
	O = aK
	B = aL
	l = aN
	n = aM
	goto d
a:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = k
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(A))) = f
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = i
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 20
	m.StepsLeft = b
	return 0
e:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	d = aU
	goto f
g:
	m.StepsLeft = b - 1
	aW = Fn5772(m, e)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		f = e
		g = O
		h = B
		i = l
		j = n
		k = 0
		goto a
	}
	r = aW
	goto h
i:
	ai = aY
	goto j
k:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(d == 1) != 0 {
		goto U
	}
	P = e
V:
	a2 = m.G1
	if a2 == 0 {
		goto W
	}
	c = P
	goto l
U:
	m.StepsLeft = b - 1
	a0 = Fn5815(m, 0, e)
	a = m.M
	b = m.StepsLeft
	aj = 1
	a1 = m.G1
	if a1 == aj {
		f = e
		g = r
		h = B
		i = l
		j = n
		k = aj
		goto a
	}
	P = a0
	goto V
W:
	m.StepsLeft = b
	return P
m:
	ak = base.I32_extend8_s(r)
	s = base.B2i32(ak <= 0)
	t = ak
	goto n
o:
	if s != 0 {
		aq = s
		v = t
		E = l
		Y = n
		goto v
	}
	if 4 < uint32(t) {
		N = c
		aA = s
		af = t
		aB = l
		aC = n
		goto O
	}
	al = 0
	am = al
	an = al
	goto p
r:
	m.StepsLeft = b - 1
	a6 = Fn5772(m, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		f = c
		g = u
		h = C
		i = Q
		j = D
		k = 2
		goto a
	}
	R = a6
	goto s
t:
	S = R << (uint(u) % 32)
	ao = int32(int64(S) | int64(D))
	ap = u + 8
	T = C - 1
	if T != 0 {
		u = ap
		C = T
		Q = S
		D = ao
		goto q
	}
	U = ap
	V = T
	W = S
	X = ao
	goto u
w:
	w = aq
	goto x
y:
	if w != 0 {
		x = c
		G = v
		goto D
	}
	F = v + 5
	goto z
A:
	m.StepsLeft = b - 1
	bd = Fn5815(m, F, c)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		f = c
		g = w
		h = F
		i = E
		j = Y
		k = 3
		goto a
	}
	Z = bd
	goto B
C:
	m.StepsLeft = b
	return Z
E:
	ar = -1
	if 0 <= G {
		y = x
		J = w
		K = G
		L = E
		z = ar
		goto b
	}
	as = 0
	at = ar
	goto F
H:
	m.StepsLeft = b - 1
	bi = Fn5772(m, x)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		f = x
		g = o
		h = H
		i = aa
		j = I
		k = 4
		goto a
	}
	ab = bi
	goto I
J:
	ac = ab << (uint(o) % 32)
	au = int32(int64(ac) | int64(int32(int64(int32(255)<<(uint(o)%32))^int64(int32(-1)))&I))
	av = o + 8
	ad = H + 1
	if ad != 0 {
		o = av
		H = ad
		aa = ac
		I = au
		goto G
	}
	aw = av
	ax = ad
	ay = ac
	az = au
	goto K
L:
	m.StepsLeft = b - 1
	bm = Fn5815(m, z, y)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		f = y
		g = J
		h = K
		i = L
		j = z
		k = 5
		goto a
	}
	ae = bm
	goto M
N:
	m.StepsLeft = b
	return ae
P:
	ag = af
	goto Q
R:
	m.StepsLeft = b - 1
	br = Fn5815(m, ag, N)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		f = N
		g = aA
		h = ag
		i = aB
		j = aC
		k = 6
		goto a
	}
	aD = br
	goto S
T:
	m.StepsLeft = b
	return aD
}
func Fn5851(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aF, bt, bu, bv, bw, bx, o, by, bz, bA, am, c, h, bB, bC, bD int32
	var bE, bF, bG, bH, i, bI, aG, aH, bJ, an, ao, bK, aI, aJ, aK, bL int32
	var bM, D, bN, aL, j, O, aM, bO, bP, aN, bQ, bR, bS, bT, bU, aO int32
	var bV, bW, P, aP, bX, bY, bZ, b0, b1, b2, b3, aQ, b4, b5, Q, b6 int32
	var aR, ap, b7, b8, p, b9, aS, ca, aT, cb, cc, cd, ce, cf, cg, aU int32
	var ch, ci, cj, aV, aW, ck, aX, R, cl, cm, aq, cn, co, cp, cq, cr int32
	var S, cs, ct, cu, cv, ar, T, aY, E, cw, cx, cy, cz, cA, cB, cC int32
	var q, cD, aZ, cE, U, a0, k, d, a1, cF, V, cG, a2, a3, a4, W int32
	var cH, a5, a6, cI, cJ, X, cK, cL, a7, cM, as, cN, r, F, cO, cP int32
	var cQ, G, cR, a8, a9, Y, H, ba, cS, at, bb, bc, Z, aa, ab, cT int32
	var cU, cV, ac, cW, cX, cY, bd, cZ, I, J, K, L, N, c0, c1, c2 int32
	var c3, c4, c5, ad, c6, c7, c8, au, c9, be, s, e, l, da, db, dc int32
	var ae, dd, bf, av, de, af, df, dg, dh, di, dj, ag, dk, dl, dm, bg int32
	var bh, bi, dn, do, dp, dq, dr, ds, dt, aw, du, dv, ax, bj, dw, ah int32
	var ai, ay, dx, bk, dy, dz, f, dA, az, dB, dC, dD, bl, dE, dF, bm int32
	var bn, bo, dG, dH, dI, dJ, dK, dL, aj, dM, dN, dO, bp, dP, aA, dQ int32
	var bq, dR, dS, aB, dT, dU, dV, t, u, v, w, dW, dX, dY, dZ, d0 int32
	var d1, x, d2, d3, d4 int32
	var aC, d5, d6, d7, ak, n, y, aD, g, d8, z, d9, br, al, ea, aE float64
	var bs, A, B, C float64
	aF = 0
	aC = float64(0)
	bt = m.G1
	if bt == 2 {
		goto j
	}
	am = l0
	c = l1
	h = aF
	ak = aC
	n = aC
	y = aC
k:
	bB = m.G1
	if bB == 2 {
		goto l
	}
	i = aF
m:
	bI = m.G1
	if bI == 0 {
		goto n
	}
	ao = am
o:
	bK = m.G1
	aI = 0
	if base.B2i32(bK == aI)|base.B2i32(i == aI) != 0 {
		goto p
	}
	D = ao
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	j = D
	O = h
s:
	aM = 1
	bO = m.G1
	if bO|O == 0 {
		R = j<<(uint(aM)%32) | aM
		goto t
	}
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	aX = O
v:
	R = aX
t:
	cl = m.G1
	if cl != 0 {
		goto w
	}
	aD = base.F64_convert_i32_u(j)
x:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
	be = c
z:
	s = j
	e = be
	l = R
	g = aD
c:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(i == 3) != 0 {
		goto A
	}
	z = y
B:
	dc = m.G1
	if dc != 0 {
		goto C
	}
	ae = base.F64_lt(z, float64(0))
D:
	dd = m.G1
	if dd == 0 {
		goto E
	}
	av = ae
	al = n
F:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(i == 4) != 0 {
		goto G
	}
	aA = av
H:
	dQ = m.G1
	if dQ == 0 {
		goto I
	}
	bq = aA
	bs = al
J:
	dR = m.G1
	if dR == 0 {
		goto K
	}
	aB = bq
L:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(i == 5) != 0 {
		goto M
	}
N:
	dV = m.G1
	if dV == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 36
	bx = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	d5 = *(*float64)(unsafe.Add(a, uint32(o)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(o)+16))
	d6 = *(*float64)(unsafe.Add(a, uint32(o)+20))
	d7 = *(*float64)(unsafe.Add(a, uint32(o)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+4))
	am = by
	c = bA
	h = bz
	ak = d5
	n = d6
	y = d7
	goto k
a:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = w
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(x))) = t
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = u
	*(*float64)(unsafe.Add(a, uint32(x)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = v
	*(*float64)(unsafe.Add(a, uint32(x)+20)) = B
	*(*float64)(unsafe.Add(a, uint32(x)+28)) = C
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 36
	m.StepsLeft = b
	return 0
l:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	i = bH
	goto m
n:
	if c == 0 {
		goto P
	}
	aG = 0
	aH = base.B2i32(c&3 == aG)
	if aH == aG {
		goto Q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	an = base.B2i32(bJ&8223 == 8202)
	if an == 0 {
		goto R
	}
	ao = an
	goto o
P:
	s = am
	e = c
	l = h
	g = float64(0)
	goto c
Q:
	s = aH
	e = c
	l = h
	g = float64(0)
	goto c
R:
	s = an
	e = c
	l = h
	g = float64(0)
	goto c
p:
	aJ = 1
	aK = 0
	m.StepsLeft = b - 1
	bL = Fn3277(m, c, aJ, aK)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == aJ {
		t = ao
		u = c
		v = h
		A = ak
		B = n
		C = y
		w = aK
		goto a
	}
	D = bL
	goto q
r:
	if !(uint32(D) < 1024) {
		aL = D - 53
		j = aL
		O = base.B2i32(1073741823 < uint32(aL))
		goto s
	}
	s = D
	e = c
	l = h
	g = float64(0)
	goto c
u:
	aN = 0
	bQ = m.G1
	if bQ == 2 {
		goto S
	}
	P = j
	aP = aN
T:
	bX = m.G1
	if bX == 2 {
		goto U
	}
	aQ = aN
V:
	b4 = m.G1
	if b4 == 0 {
		goto W
	}
	Q = aP
X:
	b6 = m.G1
	aR = 0
	if base.B2i32(b6 == aR)|base.B2i32(aQ == aR) != 0 {
		goto Y
	}
	p = Q
Z:
	b9 = m.G1
	if b9 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aW = 1
	ck = m.G1
	if ck == aW {
		t = j
		u = c
		v = O
		A = ak
		B = n
		C = y
		w = aW
		goto a
	}
	aX = aV
	goto v
S:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 8
	bU = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(aO)))
	bW = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	P = bV
	aP = bW
	goto T
ab:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = P
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = Q
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 8
	aV = 0
	goto g
U:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aQ = b3
	goto V
W:
	b5 = *(*int32)(unsafe.Add(a, _consts[45]))
	Q = b5
	goto X
Y:
	ap = 1
	m.StepsLeft = b - 1
	b7 = Fn3251(m, Q, ap, ap)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == ap {
		goto ab
	}
	p = b7
	goto Z
aa:
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if aS&16384 != 0 {
		goto ac
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p+16)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = P
	aT = 1
ad:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = aT
	aV = p
	goto g
ac:
	*(*int32)(unsafe.Add(a, uint32(p))) = aS&-16744449 | 32768
	aT = P
	goto ad
w:
	aD = ak
	goto x
y:
	aq = 0
	cn = m.G1
	if cn == 2 {
		goto ae
	}
	ar = c
	T = R
	aY = aq
	E = aq
af:
	cw = m.G1
	if cw == 2 {
		goto ag
	}
	q = aq
ah:
	cD = m.G1
	aZ = 1
	cE = m.G1
	if cE != 0 {
		goto ai
	}
	U = T & aZ
aj:
	if U != 0 {
		goto ak
	}
	a0 = aZ
al:
	if a0 != 0 {
		goto am
	}
	Y = ar
	H = T
	ba = U
an:
	cS = m.G1
	if cS == 0 {
		goto ao
	}
	Z = H
	aa = ba
	ab = E
ap:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(q == 3) != 0 {
		goto aq
	}
	ac = Y
ar:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(q == 4) != 0 {
		goto as
	}
	bd = ac
at:
	cZ = m.G1
	if cZ == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c9 = m.G1
	if c9 == 1 {
		t = j
		u = c
		v = R
		A = aD
		B = n
		C = y
		w = 2
		goto a
	}
	be = au
	goto z
ae:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 16
	cr = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(S)))
	ct = *(*int32)(unsafe.Add(a, uint32(S)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(S)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ar = cs
	T = cv
	aY = ct
	E = cu
	goto af
b:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = N
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = I
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = L
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 16
	au = 0
	goto e
ag:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	q = cC
	goto ah
ai:
	U = aY
	goto aj
ak:
	a0 = cD
	goto al
am:
	k = ar
	d = T
	a1 = U
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = m.G1
	if cF != 0 {
		goto aw
	}
	V = base.B2i32(d == 0)
ax:
	cG = m.G1
	if cG == 0 {
		goto ay
	}
	W = V
az:
	cH = m.G1
	a5 = 0
	if base.B2i32(cH == a5)|base.B2i32(q == a5) != 0 {
		goto aA
	}
	X = k
aB:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(q == 1) != 0 {
		goto aC
	}
	as = X
aD:
	cN = m.G1
	if cN == 0 {
		goto aE
	}
	r = as
	F = W
f:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(q == 2) != 0 {
		goto aF
	}
	G = d
aG:
	cR = m.G1
	if cR == 0 {
		goto aH
	}
	a9 = F
aI:
	Y = r
	H = G
	ba = a9
	goto an
aw:
	V = a1
	goto ax
ay:
	if V != 0 {
		r = k
		F = V
		goto f
	}
	a2 = d & 2
	if a2 != 0 {
		r = k
		F = a2
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = base.B2i32(a3&31 != 10)
	if a3&31 != 10 {
		r = k
		F = a4
		goto f
	}
	W = a4
	goto az
aA:
	a6 = 0
	m.StepsLeft = b - 1
	cI = Fn3334(m, k, a6, d)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		I = k
		J = d
		K = W
		L = E
		N = a6
		goto b
	}
	X = cI
	goto aB
aC:
	m.StepsLeft = b - 1
	cL = Fn3266(m, X)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cM = m.G1
	if cM == a7 {
		I = X
		J = d
		K = W
		L = E
		N = a7
		goto b
	}
	as = cL
	goto aD
aE:
	au = as
	goto e
aF:
	m.StepsLeft = b - 1
	cP = Fn6097(m, d)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		I = r
		J = d
		K = F
		L = E
		N = 2
		goto b
	}
	G = cP
	goto aG
aH:
	a8 = base.B2i32(G&1 == 0)
	if G&1 == 0 {
		k = r
		d = G
		a1 = a8
		goto av
	}
	a9 = a8
	goto aI
ao:
	at = 31
	bb = H >> (uint(at) % 32)
	bc = H>>1 ^ bb - bb
	Z = bc & at
	aa = int32(uint32(H) >> (uint(at) % 32))
	ab = int32(uint32(bc) >> 5)
	goto ap
aq:
	m.StepsLeft = b - 1
	cU = Fn3327(m, Y, aa, ab, Z)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		I = Y
		J = Z
		K = aa
		L = ab
		N = 3
		goto b
	}
	ac = cU
	goto ar
as:
	m.StepsLeft = b - 1
	cX = Fn3266(m, ac)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		I = ac
		J = Z
		K = aa
		L = ab
		N = 4
		goto b
	}
	bd = cX
	goto at
au:
	au = bd
	goto e
A:
	m.StepsLeft = b - 1
	d8 = Fn6116(m, e)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		t = s
		u = e
		v = l
		A = g
		B = n
		C = y
		w = 3
		goto a
	}
	z = d8
	goto B
C:
	ae = s
	goto D
E:
	if ae != 0 {
		bq = ae
		bs = n
		goto J
	}
	bf = base.F64_eq(z, float64(0))
	if bf != 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	d9 = Fn9786(m, z)
	a = m.M
	b = m.StepsLeft
	br = base.F64_add(g, d9)
aK:
	av = bf
	al = br
	goto F
aJ:
	br = math.Float64frombits(uint64(0xfff0000000000000))
	goto aK
G:
	af = 0
	df = m.G1
	if df == 2 {
		goto aL
	}
	aE = al
	bg = af
	bh = af
	bi = af
aM:
	dn = m.G1
	if dn == 2 {
		goto aN
	}
	aw = af
aO:
	du = m.G1
	if du == 0 {
		goto aP
	}
	ah = bg
	ai = bh
	ay = bi
aQ:
	dx = m.G1
	bk = 0
	if base.B2i32(dx == bk)|base.B2i32(aw == bk) != 0 {
		goto aR
	}
	f = ah
aS:
	dA = m.G1
	if dA == 0 {
		goto aT
	}
	az = ai
aU:
	dB = m.G1
	if dB == 0 {
		goto aV
	}
aW:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(aw == 1) != 0 {
		goto aX
	}
d:
	dF = m.G1
	if dF == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dP = m.G1
	if dP == 1 {
		t = av
		u = e
		v = l
		A = g
		B = al
		C = z
		w = 4
		goto a
	}
	aA = bp
	goto H
aL:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 20
	dj = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dj)))
	ea = *(*float64)(unsafe.Add(a, uint32(ag)))
	dk = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	aE = ea
	bg = dm
	bh = dk
	bi = dl
	goto aM
i:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = bo
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*float64)(unsafe.Add(a, uint32(aj))) = aE
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(aj)+16)) = ay
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 20
	bp = 0
	goto h
aN:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aw = dt
	goto aO
aP:
	dv = m.G0
	ax = dv - 16
	m.G0 = ax
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bj
	dw = *(*int32)(unsafe.Add(a, _consts[44]))
	ah = bj
	ai = dw
	ay = ax
	goto aQ
aR:
	m.StepsLeft = b - 1
	dy = Fn4461(m, ah, ai, 4, 20)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		bm = ah
		bn = ai
		bo = 0
		goto i
	}
	f = dy
	goto aS
aT:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = aE
	az = base.B2i32(f == 0)
	goto aU
aV:
	if az != 0 {
		goto d
	}
	if f&3 != 0 {
		goto d
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if dC&8 != 0 {
		goto d
	}
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn8430(m, f)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dE = m.G1
	if dE == bl {
		bm = f
		bn = az
		bo = bl
		goto i
	}
	goto d
aY:
	m.G0 = ay + 16
	bp = f
	goto h
I:
	m.StepsLeft = b
	return aA
K:
	dS = *(*int32)(unsafe.Add(a, _consts[86]))
	aB = dS
	goto L
M:
	m.StepsLeft = b - 1
	Fn3992(m, aB, 16947655, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		t = aB
		u = e
		v = l
		A = g
		B = bs
		C = z
		w = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5852(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, bP, bQ, bR, bS, bT, q, bU, bV, bW, aq, c, i, bX, bY, bZ int32
	var b0, b1, b2, b3, j, b4, aR, aS, b5, ar, as, b6, aT, aU, aV, b7 int32
	var b8, G, b9, aW, k, R, aX, ca, cb, aY, cc, cd, ce, cf, cg, aZ int32
	var ch, ci, S, a0, cj, ck, cl, cm, cn, co, cp, a1, cq, cr, T, cs int32
	var a2, at, ct, cu, r, cv, a3, cw, a4, cx, cy, cz, cA, cB, cC, a5 int32
	var cD, cE, cF, a6, a7, cG, a8, U, cH, cI, au, cJ, cK, cL, cM, cN int32
	var V, cO, cP, cQ, cR, av, W, a9, H, cS, cT, cU, cV, cW, cX, cY int32
	var s, cZ, ba, c0, X, bb, l, e, bc, c1, Y, c2, bd, be, bf, Z int32
	var c3, bg, bh, c4, c5, aa, c6, c7, bi, c8, aw, c9, t, I, da, db int32
	var dc, J, dd, bj, bk, ab, K, bl, de, ax, bm, bn, ac, ad, ae, df int32
	var dg, dh, af, di, dj, dk, bo, dl, L, N, O, P, Q, dm, dn, do int32
	var dp, dq, dr, ag, ds, dt, du, ay, dv, bp, u, f, n, dw, dx, dy int32
	var ah, dz, bq, br, az, aA, bs, aB, dA, ai, dB, dC, dD, dE, dF, aj int32
	var dG, dH, dI, bt, bu, bv, dJ, dK, dL, dM, dN, dO, dP, aC, dQ, dR int32
	var aD, bw, dS, ak, al, aE, dT, bx, dU, dV, g, dW, aF, dX, dY, dZ int32
	var by, d0, d1, bz, bA, bB, d2, d3, d4, d5, d6, d7, am, d8, d9, ea int32
	var bC, eb, aG, ec, bD, ed, ee, aH, ef, eg, eh, v, w, x, y, ei int32
	var ej, ek, el, em, en, z, eo, ep, eq int32
	var aI, er, es, et, an, o, A, aJ, h, eu, d, bE, bF, B, aK, aL float64
	var bG, bH, bI, aM, aN, C, bJ, bK, ao, bL, ap, ev, aO, bM, D, E float64
	var F float64
	var p, bN, bO, aP int64
	aQ = 0
	aI = float64(0)
	bP = m.G1
	if bP == 2 {
		goto m
	}
	aq = l0
	c = l1
	i = aQ
	an = aI
	o = aI
	A = aI
n:
	bX = m.G1
	if bX == 2 {
		goto o
	}
	j = aQ
p:
	b4 = m.G1
	if b4 == 0 {
		goto q
	}
	as = aq
r:
	b6 = m.G1
	aT = 0
	if base.B2i32(b6 == aT)|base.B2i32(j == aT) != 0 {
		goto s
	}
	G = as
t:
	b9 = m.G1
	if b9 == 0 {
		goto u
	}
	k = G
	R = i
v:
	aX = 1
	ca = m.G1
	if ca|R == 0 {
		U = k<<(uint(aX)%32) | aX
		goto w
	}
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(j == 1) != 0 {
		goto x
	}
	a8 = R
y:
	U = a8
w:
	cH = m.G1
	if cH != 0 {
		goto z
	}
	aJ = base.F64_convert_i32_u(k)
A:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	bp = c
C:
	u = k
	f = bp
	n = U
	h = aJ
c:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
	d = A
E:
	dy = m.G1
	if dy != 0 {
		goto F
	}
	ah = base.F64_lt(d, float64(0))
G:
	dz = m.G1
	if dz == 0 {
		goto H
	}
	aB = ah
	ap = o
I:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(j == 4) != 0 {
		goto J
	}
	aG = aB
K:
	ec = m.G1
	if ec == 0 {
		goto L
	}
	bD = aG
	bM = ap
M:
	ed = m.G1
	if ed == 0 {
		goto N
	}
	aH = bD
O:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(j == 5) != 0 {
		goto P
	}
Q:
	eh = m.G1
	if eh == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 36
	bT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	er = *(*float64)(unsafe.Add(a, uint32(q)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	es = *(*float64)(unsafe.Add(a, uint32(q)+20))
	et = *(*float64)(unsafe.Add(a, uint32(q)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aq = bU
	c = bW
	i = bV
	an = er
	o = es
	A = et
	goto n
a:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = y
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = w
	*(*float64)(unsafe.Add(a, uint32(z)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = x
	*(*float64)(unsafe.Add(a, uint32(z)+20)) = E
	*(*float64)(unsafe.Add(a, uint32(z)+28)) = F
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 36
	m.StepsLeft = b
	return 0
o:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	j = b3
	goto p
q:
	if c == 0 {
		goto S
	}
	aR = 0
	aS = base.B2i32(c&3 == aR)
	if aS == aR {
		goto T
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	ar = base.B2i32(b5&8223 == 8202)
	if ar == 0 {
		goto U
	}
	as = ar
	goto r
S:
	u = aq
	f = c
	n = i
	h = float64(0)
	goto c
T:
	u = aS
	f = c
	n = i
	h = float64(0)
	goto c
U:
	u = ar
	f = c
	n = i
	h = float64(0)
	goto c
s:
	aU = 1
	aV = 0
	m.StepsLeft = b - 1
	b7 = Fn3277(m, c, aU, aV)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == aU {
		v = as
		w = c
		x = i
		D = an
		E = o
		F = A
		y = aV
		goto a
	}
	G = b7
	goto t
u:
	if !(uint32(G) < 1024) {
		aW = G - 53
		k = aW
		R = base.B2i32(1073741823 < uint32(aW))
		goto v
	}
	u = G
	f = c
	n = i
	h = float64(0)
	goto c
x:
	aY = 0
	cc = m.G1
	if cc == 2 {
		goto V
	}
	S = k
	a0 = aY
W:
	cj = m.G1
	if cj == 2 {
		goto X
	}
	a1 = aY
Y:
	cq = m.G1
	if cq == 0 {
		goto Z
	}
	T = a0
aa:
	cs = m.G1
	a2 = 0
	if base.B2i32(cs == a2)|base.B2i32(a1 == a2) != 0 {
		goto ab
	}
	r = T
ac:
	cv = m.G1
	if cv == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a7 = 1
	cG = m.G1
	if cG == a7 {
		v = k
		w = c
		x = R
		D = an
		E = o
		F = A
		y = a7
		goto a
	}
	a8 = a6
	goto y
V:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 8
	cg = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ci = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	S = ch
	a0 = ci
	goto W
ae:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = 0
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = S
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = T
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 8
	a6 = 0
	goto i
X:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	a1 = cp
	goto Y
Z:
	cr = *(*int32)(unsafe.Add(a, _consts[45]))
	T = cr
	goto aa
ab:
	at = 1
	m.StepsLeft = b - 1
	ct = Fn3251(m, T, at, at)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == at {
		goto ae
	}
	r = ct
	goto ac
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if a3&16384 != 0 {
		goto af
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r+16)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = S
	a4 = 1
ag:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = a4
	a6 = r
	goto i
af:
	*(*int32)(unsafe.Add(a, uint32(r))) = a3&-16744449 | 32768
	a4 = S
	goto ag
z:
	aJ = an
	goto A
B:
	au = 0
	cJ = m.G1
	if cJ == 2 {
		goto ah
	}
	av = c
	W = U
	a9 = au
	H = au
ai:
	cS = m.G1
	if cS == 2 {
		goto aj
	}
	s = au
ak:
	cZ = m.G1
	ba = 1
	c0 = m.G1
	if c0 != 0 {
		goto al
	}
	X = W & ba
am:
	if X != 0 {
		goto an
	}
	bb = ba
ao:
	if bb != 0 {
		goto ap
	}
	ab = av
	K = W
	bl = X
aq:
	de = m.G1
	if de == 0 {
		goto ar
	}
	ac = K
	ad = bl
	ae = H
as:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(s == 3) != 0 {
		goto at
	}
	af = ab
au:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(s == 4) != 0 {
		goto av
	}
	bo = af
aw:
	dl = m.G1
	if dl == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dv = m.G1
	if dv == 1 {
		v = k
		w = c
		x = U
		D = aJ
		E = o
		F = A
		y = 2
		goto a
	}
	bp = ay
	goto C
ah:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 16
	cN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(V)))
	cP = *(*int32)(unsafe.Add(a, uint32(V)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(V)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	av = cO
	W = cR
	a9 = cP
	H = cQ
	goto ai
b:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = Q
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = L
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = P
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 16
	ay = 0
	goto e
aj:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	s = cY
	goto ak
al:
	X = a9
	goto am
an:
	bb = cZ
	goto ao
ap:
	l = av
	e = W
	bc = X
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = m.G1
	if c1 != 0 {
		goto az
	}
	Y = base.B2i32(e == 0)
aA:
	c2 = m.G1
	if c2 == 0 {
		goto aB
	}
	Z = Y
aC:
	c3 = m.G1
	bg = 0
	if base.B2i32(c3 == bg)|base.B2i32(s == bg) != 0 {
		goto aD
	}
	aa = l
aE:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(s == 1) != 0 {
		goto aF
	}
	aw = aa
aG:
	c9 = m.G1
	if c9 == 0 {
		goto aH
	}
	t = aw
	I = Z
f:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(s == 2) != 0 {
		goto aI
	}
	J = e
aJ:
	dd = m.G1
	if dd == 0 {
		goto aK
	}
	bk = I
aL:
	ab = t
	K = J
	bl = bk
	goto aq
az:
	Y = bc
	goto aA
aB:
	if Y != 0 {
		t = l
		I = Y
		goto f
	}
	bd = e & 2
	if bd != 0 {
		t = l
		I = bd
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = base.B2i32(be&31 != 10)
	if be&31 != 10 {
		t = l
		I = bf
		goto f
	}
	Z = bf
	goto aC
aD:
	bh = 0
	m.StepsLeft = b - 1
	c4 = Fn3334(m, l, bh, e)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		L = l
		N = e
		O = Z
		P = H
		Q = bh
		goto b
	}
	aa = c4
	goto aE
aF:
	m.StepsLeft = b - 1
	c7 = Fn3266(m, aa)
	a = m.M
	b = m.StepsLeft
	bi = 1
	c8 = m.G1
	if c8 == bi {
		L = aa
		N = e
		O = Z
		P = H
		Q = bi
		goto b
	}
	aw = c7
	goto aG
aH:
	ay = aw
	goto e
aI:
	m.StepsLeft = b - 1
	db = Fn6097(m, e)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		L = t
		N = e
		O = I
		P = H
		Q = 2
		goto b
	}
	J = db
	goto aJ
aK:
	bj = base.B2i32(J&1 == 0)
	if J&1 == 0 {
		l = t
		e = J
		bc = bj
		goto ay
	}
	bk = bj
	goto aL
ar:
	ax = 31
	bm = K >> (uint(ax) % 32)
	bn = K>>1 ^ bm - bm
	ac = bn & ax
	ad = int32(uint32(K) >> (uint(ax) % 32))
	ae = int32(uint32(bn) >> 5)
	goto as
at:
	m.StepsLeft = b - 1
	dg = Fn3327(m, ab, ad, ae, ac)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		L = ab
		N = ac
		O = ad
		P = ae
		Q = 3
		goto b
	}
	af = dg
	goto au
av:
	m.StepsLeft = b - 1
	dj = Fn3266(m, af)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		L = af
		N = ac
		O = ad
		P = ae
		Q = 4
		goto b
	}
	bo = dj
	goto aw
ax:
	ay = bo
	goto e
D:
	m.StepsLeft = b - 1
	eu = Fn6116(m, f)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		v = u
		w = f
		x = n
		D = h
		E = o
		F = A
		y = 3
		goto a
	}
	d = eu
	goto E
F:
	ah = u
	goto G
H:
	if ah != 0 {
		bD = ah
		bM = o
		goto M
	}
	bq = base.F64_eq(d, float64(0))
	if bq != 0 {
		goto aM
	}
	p = base.I64_reinterpret_f64(d)
	if p <= 4503599627370495 {
		goto aN
	}
	if 9218868437227405311 < uint64(p) {
		bK = d
		goto j
	}
	br = -1023
	bN = int64(uint64(p) >> 32)
	if bN != 1072693248 {
		goto aO
	}
	if base.I32_wrap_i64(p) != 0 {
		aP = p
		az = br
		aA = 1072693248
		goto g
	}
	ao = float64(0)
h:
	bL = base.F64_add(base.F64_mul(h, float64(0.3010299956639812)), ao)
aP:
	aB = bq
	ap = bL
	goto I
aM:
	bL = math.Float64frombits(uint64(0xfff0000000000000))
	goto aP
j:
	ao = bK
	goto h
g:
	bs = aA + 614242
	bE = base.F64_convert_i32_s(int32(uint32(bs)>>20) + az)
	bF = base.F64_mul(bE, float64(0.30102999566361177))
	B = base.F64_add(base.F64_reinterpret_i64(aP&4294967295|base.I64_extend_i32_u(bs&1048575+1072079006)<<32), float64(-1))
	aK = base.F64_mul(B, base.F64_mul(B, float64(0.5)))
	aL = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(B, aK)) & -4294967296)
	bG = float64(0.4342944818781689)
	bH = base.F64_mul(aL, bG)
	bI = base.F64_add(bF, bH)
	aM = base.F64_div(B, base.F64_add(B, float64(2)))
	aN = base.F64_mul(aM, aM)
	C = base.F64_mul(aN, aN)
	bJ = base.F64_add(base.F64_mul(aM, base.F64_add(aK, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(aN, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, base.F64_add(base.F64_mul(C, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(B, aL), aK))
	bK = base.F64_add(bI, base.F64_add(base.F64_add(bH, base.F64_sub(bF, bI)), base.F64_add(base.F64_mul(bJ, bG), base.F64_add(base.F64_mul(bE, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(bJ, aL), float64(2.5082946711645275e-11))))))
	goto j
aQ:
	bO = base.I64_reinterpret_f64(base.F64_mul(d, float64(1.8014398509481984e+16)))
	aP = bO
	az = -1077
	aA = base.I32_wrap_i64(int64(uint64(bO) >> 32))
	goto g
aN:
	if base.F64_eq(d, float64(0)) != 0 {
		goto aR
	}
	if 0 <= p {
		goto aQ
	}
	ao = base.F64_div(base.F64_sub(d, d), float64(0))
	goto h
aR:
	ao = base.F64_div(float64(-1), base.F64_mul(d, d))
	goto h
aO:
	aP = p
	az = br
	aA = base.I32_wrap_i64(bN)
	goto g
J:
	ai = 0
	dB = m.G1
	if dB == 2 {
		goto aS
	}
	aO = ap
	bt = ai
	bu = ai
	bv = ai
aT:
	dJ = m.G1
	if dJ == 2 {
		goto aU
	}
	aC = ai
aV:
	dQ = m.G1
	if dQ == 0 {
		goto aW
	}
	ak = bt
	al = bu
	aE = bv
aX:
	dT = m.G1
	bx = 0
	if base.B2i32(dT == bx)|base.B2i32(aC == bx) != 0 {
		goto aY
	}
	g = ak
aZ:
	dW = m.G1
	if dW == 0 {
		goto a0
	}
	aF = al
a1:
	dX = m.G1
	if dX == 0 {
		goto a2
	}
a3:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(aC == 1) != 0 {
		goto a4
	}
d:
	d1 = m.G1
	if d1 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eb = m.G1
	if eb == 1 {
		v = aB
		w = f
		x = n
		D = h
		E = ap
		F = d
		y = 4
		goto a
	}
	aG = bC
	goto K
aS:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 20
	dF = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(dF)))
	ev = *(*float64)(unsafe.Add(a, uint32(aj)))
	dG = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	aO = ev
	bt = dI
	bu = dG
	bv = dH
	goto aT
l:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = bB
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*float64)(unsafe.Add(a, uint32(am))) = aO
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = aE
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 20
	bC = 0
	goto k
aU:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	aC = dP
	goto aV
aW:
	dR = m.G0
	aD = dR - 16
	m.G0 = aD
	bw = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bw
	dS = *(*int32)(unsafe.Add(a, _consts[44]))
	ak = bw
	al = dS
	aE = aD
	goto aX
aY:
	m.StepsLeft = b - 1
	dU = Fn4461(m, ak, al, 4, 20)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		bz = ak
		bA = al
		bB = 0
		goto l
	}
	g = dU
	goto aZ
a0:
	*(*float64)(unsafe.Add(a, uint32(g+12))) = aO
	aF = base.B2i32(g == 0)
	goto a1
a2:
	if aF != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if dY&8 != 0 {
		goto d
	}
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn8430(m, g)
	a = m.M
	b = m.StepsLeft
	by = 1
	d0 = m.G1
	if d0 == by {
		bz = g
		bA = aF
		bB = by
		goto l
	}
	goto d
a5:
	m.G0 = aE + 16
	bC = g
	goto k
L:
	m.StepsLeft = b
	return aG
N:
	ee = *(*int32)(unsafe.Add(a, _consts[86]))
	aH = ee
	goto O
P:
	m.StepsLeft = b - 1
	Fn3992(m, aH, 16950013, 0)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		v = aH
		w = f
		x = n
		D = h
		E = bM
		F = d
		y = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, ab, ac, ad, ae, af, g, ag, ah, ai, aj, ak, al, d, n, C int32
	var K, L, N, am, an, ao, ap, aq, ar, as, h, at, au, v, av, w int32
	var x, i, aw, O, ax, ay, az, aA, aB, y, aC, aD, aE, aF, z, D int32
	var E, F, aG, aH, aI, aJ, aK, aL, aM, aN, P, Q, aO, aP, R, aQ int32
	var aR, aS, aT, aU, aV, aW, A, aX, aY, aZ, S, a0, b, a1, j, a2 int32
	var k, a3, a4, T, G, a5, a6, U, a7, a8, V, a9, ba, W, o, H int32
	var bb, X, I, bc, Y, bd, be, p, bf, e, f, bg, bh, B, bi, bj int32
	var bk, J, Z, aa, bl, bm, bn, q, r, s, t, bo, bp, bq, br, bs int32
	var bt, l, bu, bv, bw int32
	u = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	d = l0
	n = l1
	C = l2
	K = u
	L = u
	N = u
e:
	am = m.G1
	if am == 2 {
		goto f
	}
	h = u
g:
	at = m.G1
	if at == 0 {
		goto h
	}
	w = K
	x = L
	i = N
i:
	aw = m.G1
	O = 0
	if base.B2i32(aw == O)|base.B2i32(h == O) != 0 {
		goto j
	}
	b = w
k:
	a1 = m.G1
	if a1 != 0 {
		goto l
	}
	j = b - 2
m:
	a2 = m.G1
	if a2 == 0 {
		goto n
	}
o:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(h == 1) != 0 {
		goto p
	}
q:
	a8 = m.G1
	if a8 == 0 {
		goto r
	}
	V = j
s:
	a9 = m.G1
	if a9 != 0 {
		goto t
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+20)))
	W = ba
u:
	o = V
	H = W
v:
	bb = m.G1
	if bb == 0 {
		goto w
	}
	I = H
x:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	p = I
z:
	bf = m.G1
	if bf == 0 {
		goto A
	}
	e = p
	f = o
a:
	bg = m.G1
	if bg == 0 {
		goto B
	}
	B = d
C:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	bk = m.G1
	if bk == 0 {
		goto F
	}
	J = B
	Z = e
	aa = f
G:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(h == 4) != 0 {
		goto H
	}
I:
	bn = m.G1
	if bn == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 24
	af = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+20))
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ag
	n = al
	C = ah
	K = ai
	L = aj
	N = ak
	goto e
b:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = t
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = i
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 24
	m.StepsLeft = c
	return 0
f:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	h = as
	goto g
h:
	au = m.G0
	v = au - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d
	av = *(*int32)(unsafe.Add(a, _consts[87]))
	w = av
	x = v + 12
	i = v
	goto i
j:
	ax = m.G1
	if ax == 2 {
		goto K
	}
	z = n
	D = w
	E = 1
	F = x
L:
	aG = m.G1
	aH = m.G1
	if aH == 2 {
		goto M
	}
	P = 0
N:
	if base.B2i32(aG == 0)|base.B2i32(P == 0) != 0 {
		goto O
	}
	R = z
P:
	aQ = m.G1
	if aQ == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a0 = m.G1
	if a0 == 1 {
		q = d
		r = w
		s = x
		t = 0
		goto b
	}
	b = S
	goto k
K:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 16
	aB = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	aD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = aC
	D = aD
	E = aE
	F = aF
	goto L
R:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = Q
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = F
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 16
	S = 0
	goto c
M:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	P = aN
	goto N
O:
	Q = 0
	m.StepsLeft = c - 1
	aO = Fn8636(m, z, D, E, F, 10, Q)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		goto R
	}
	R = aO
	goto P
Q:
	S = R
	goto c
l:
	j = x
	goto m
n:
	switch j {
	case 0, 8:
		goto o
	default:
	}
	if b == 0 {
		e = b
		f = j
		goto a
	}
	if b&3 != 0 {
		e = b
		f = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k&31 != 7 {
		e = b
		f = k
		goto a
	}
	if k&8192 == 0 {
		goto S
	}
	if k&4161536 != 65536 {
		e = b
		f = k
		goto a
	}
	T = b + 12
T:
	G = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if a5&32 == 0 {
		V = G
		goto s
	}
	o = G
	H = b + 12
	goto v
S:
	a3 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if a3 != 2 {
		e = b
		f = k
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	T = a4
	goto T
p:
	m.StepsLeft = c - 1
	Fn3478(m, d, n, 16880000)
	a = m.M
	c = m.StepsLeft
	U = 1
	a7 = m.G1
	if a7 == U {
		q = d
		r = b
		s = j
		t = U
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	W = b
	goto u
w:
	X = *(*int32)(unsafe.Add(a, uint32(H+4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	I = X
	goto x
y:
	Y = 1
	m.StepsLeft = c - 1
	bd = Fn8624(m, o, C, Y, i)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == Y {
		q = d
		r = I
		s = o
		t = 2
		goto b
	}
	p = bd
	goto z
A:
	if p == 2 {
		J = d
		Z = p
		aa = o
		goto G
	}
	m.G0 = i + 16
	m.StepsLeft = c
	return p
B:
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	B = bh
	goto C
D:
	m.StepsLeft = c - 1
	Fn3992(m, B, 16912841, 0)
	a = m.M
	c = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		q = B
		r = e
		s = f
		t = 3
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = c - 1
	Fn3478(m, J, n, 16850079)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		q = J
		r = Z
		s = aa
		t = 4
		goto b
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5925(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aC, aD, aE, aF, aG, z, aH, aI, aJ, aK, A, I, T, U, aL int32
	var aM, aN, aO, aP, aQ, aR, e, aS, aT, V, B, f, aU, W, c, d int32
	var X, aV, J, C, aW, Y, aX, k, aY, Z, aZ, l, n, a0, aa, ab int32
	var a1, a2, a3, a4, a5, ac, a6, a7, o, ad, a8, a9, ba, bb, bc, bd int32
	var be, ae, bf, bg, K, D, bh, af, bi, bj, bk, ag, bl, bm, bn, bo int32
	var bp, bq, br, ah, bs, bt, bu, ai, bv, E, bw, bx, aj, by, bz, p int32
	var q, L, bA, ak, bB, bC, bD, bE, bF, al, bG, bH, r, N, bI, bJ int32
	var bK, bL, bM, bN, bO, O, bP, am, bQ, bR, s, bS, bT, an, bU, P int32
	var bV, ao, bW, bX, ap, aq, ar, bY, bZ, b0, b1, b2, b3, as, b4, b5 int32
	var b6, at, b7, F, b8, b9, g, h, t, ca, cb, cc, u, cd, au, av int32
	var aw, ax, Q, ce, ay, cf, cg, ch, ci, cj, az, ck, cl, R, S, cm int32
	var cn, co, cp, cq, cr, cs, ct, aA, cu, cv, cw, cx, cy, cz, cA, cB int32
	var aB, cC, cD, cE, cF, cG, i, cH, v, w, x, y, cI, cJ, cK, cL int32
	var cM, cN, G, cO, cP, cQ int32
	var j, cR float64
	_ = bi
	H = 0
	aC = m.G1
	if aC == 2 {
		goto h
	}
	A = l0
	I = l1
	T = H
	U = H
i:
	aL = m.G1
	if aL == 2 {
		goto j
	}
	e = H
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	B = T
	f = U
m:
	aU = m.G1
	if B != 0 {
		goto n
	}
	W = 1
o:
	if W != 0 {
		goto p
	}
	aw = A
	ax = I
	Q = B
q:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(e == 4) != 0 {
		goto r
	}
s:
	cG = m.G1
	if cG == 0 {
		goto t
	}
	i = Q
a:
	cH = m.G1
	if cH == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(z)))
	aI = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = aH
	I = aK
	T = aI
	U = aJ
	goto i
b:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = y
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(G))) = v
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = f
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 16
	m.StepsLeft = b
	return 0
j:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	e = aR
	goto k
l:
	aT = m.G0
	V = aT - 48
	m.G0 = V
	B = base.B2i32(A == 2)
	f = V
	goto m
n:
	W = aU
	goto o
p:
	c = A
	d = I
	X = B
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = m.G1
	if aV == 0 {
		goto w
	}
	C = X
x:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	k = C
z:
	aY = m.G1
	if aY == 0 {
		goto A
	}
	l = d
	n = k
B:
	a0 = m.G1
	aa = 0
	if base.B2i32(a0 == aa)|base.B2i32(e == aa) != 0 {
		goto C
	}
	E = c
D:
	bw = m.G1
	if bw == 0 {
		goto E
	}
F:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(e == 1) != 0 {
		goto G
	}
H:
	bz = m.G1
	if bz == 0 {
		goto I
	}
	p = E
	q = l
	L = n
J:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(e == 2) != 0 {
		goto K
	}
	F = L
L:
	b8 = m.G1
	if b8 == 0 {
		goto M
	}
	g = p
	h = q
	t = F
c:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(e == 3) != 0 {
		goto N
	}
	u = g
O:
	cd = m.G1
	if cd == 0 {
		goto P
	}
	av = t
Q:
	aw = u
	ax = h
	Q = av
	goto q
w:
	if c&1 == 0 {
		C = base.B2i32(c == 0)
		goto x
	}
	J = c >> 1
	if d == 0 {
		i = J
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(uint32(J) >> 31)
	i = J
	goto a
y:
	if C != 0 {
		g = c
		h = d
		t = C
		goto c
	}
	Y = c & 2
	if Y != 0 {
		g = c
		h = d
		t = Y
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	k = aX&31 - 4
	goto z
A:
	switch k {
	case 0:
	default:
		g = c
		h = d
		t = k
		goto c
	case 6:
		p = c
		q = d
		L = k
		goto J
	}
	j = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if base.F64_lt(j, float64(4.294967296e+09)) == 0 {
		goto d
	}
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if d != 0 {
		goto R
	}
S:
	if base.F64_ge(j, float64(0)) != 0 {
		goto T
	}
	Z = base.I32_trunc_sat_f64_s(j)
U:
	i = Z
	goto a
d:
	aZ = *(*int32)(unsafe.Add(a, _consts[88]))
	l = aZ
	n = f + 16
	goto B
R:
	*(*int32)(unsafe.Add(a, uint32(d))) = base.F64_le(j, float64(-1))
	goto S
T:
	Z = base.I32_trunc_sat_f64_u(j)
	goto U
C:
	ab = 0
	a1 = m.G1
	if a1 == 2 {
		goto V
	}
	o = n
	ad = ab
W:
	a8 = m.G1
	if a8 == 2 {
		goto X
	}
	ae = ab
Y:
	bf = m.G1
	if bf == 0 {
		goto Z
	}
	D = ad
aa:
	bh = m.G1
	af = 0
	if base.B2i32(bh == af)|base.B2i32(ae == af) != 0 {
		goto ab
	}
ac:
	bk = m.G1
	if bk == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bv = m.G1
	if bv == 1 {
		v = c
		w = l
		x = n
		y = 0
		goto b
	}
	E = ai
	goto D
V:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 8
	a5 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	o = a6
	ad = a7
	goto W
ae:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = o
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = D
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 8
	ai = 0
	goto e
X:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ae = be
	goto Y
Z:
	bg = m.G0
	K = bg - 16
	m.G0 = K
	cR = *(*float64)(unsafe.Add(a, uint32(c+12)))
	*(*float64)(unsafe.Add(a, uint32(K))) = cR
	D = K
	goto aa
ab:
	m.StepsLeft = b - 1
	bi = Fn7443(m, o, 24, 16862891, D)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto ae
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	ag = Fn9832(m, o, 32)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto af
	}
ag:
	m.G0 = D + 16
	ai = o
	goto e
af:
	bl = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(bl)
	goto ag
E:
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	goto F
G:
	m.StepsLeft = b - 1
	Fn3992(m, l, 16829252, f)
	a = m.M
	b = m.StepsLeft
	aj = 1
	by = m.G1
	if by == aj {
		v = E
		w = l
		x = n
		y = aj
		goto b
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ak = 0
	bB = m.G1
	if bB == 2 {
		goto ah
	}
	r = p
	N = ak
ai:
	bI = m.G1
	if bI == 2 {
		goto aj
	}
	O = ak
ak:
	bP = m.G1
	am = 0
	if base.B2i32(bP == am)|base.B2i32(O == am) != 0 {
		goto al
	}
	s = N
am:
	bS = m.G1
	if bS == 0 {
		goto an
	}
	P = r
ao:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(O == 1) != 0 {
		goto ap
	}
aq:
	bX = m.G1
	if bX == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b7 = m.G1
	if b7 == 1 {
		v = p
		w = q
		x = L
		y = 2
		goto b
	}
	F = at
	goto L
ah:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 8
	bF = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bF)))
	bG = *(*int32)(unsafe.Add(a, uint32(al)))
	bH = *(*int32)(unsafe.Add(a, uint32(al)+4))
	r = bG
	N = bH
	goto ai
g:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ar
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ap
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aq
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	at = 0
	goto f
aj:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	O = bO
	goto ak
al:
	m.StepsLeft = b - 1
	bQ = Fn3293(m, r, 16858862)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		ap = r
		aq = N
		ar = 0
		goto g
	}
	s = bQ
	goto am
an:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	if bT&32 != 0 {
		goto as
	}
	if 2147483648 < uint32(s) {
		goto at
	}
	an = 0 - s
au:
	at = an
	goto f
at:
	bU = *(*int32)(unsafe.Add(a, _consts[88]))
	P = bU
	goto ao
as:
	an = s
	goto au
ap:
	m.StepsLeft = b - 1
	Fn3992(m, P, 16858839, 0)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bW = m.G1
	if bW == ao {
		ap = P
		aq = s
		ar = ao
		goto g
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	if q == 0 {
		i = F
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(q))) = int32(uint32(b9^-1)>>13) & 1
	i = F
	goto a
N:
	m.StepsLeft = b - 1
	cb = Fn6097(m, g)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		v = g
		w = h
		x = t
		y = 3
		goto b
	}
	u = cb
	goto O
P:
	au = base.B2i32(u != 2)
	if u != 2 {
		c = u
		d = h
		X = au
		goto v
	}
	av = au
	goto Q
r:
	ay = 2
	cf = m.G1
	if cf == ay {
		goto av
	}
	R = ay
	S = 16829624
aw:
	cm = m.G1
	cn = m.G1
	if cn == 2 {
		goto ax
	}
	aA = 0
ay:
	if base.B2i32(cm == 0)|base.B2i32(aA == 0) != 0 {
		goto az
	}
aA:
	cv = m.G1
	if cv == 0 {
		goto aB
	}
aC:
	cF = m.G1
	if cF == 1 {
		v = aw
		w = ax
		x = Q
		y = 4
		goto b
	}
	goto s
av:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(az)))
	cl = *(*int32)(unsafe.Add(a, uint32(az)+4))
	R = ck
	S = cl
	goto aw
aD:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = 0
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = R
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = S
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 8
	goto aC
ax:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aA = ct
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4036(m, R, S, 16863103)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto aD
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = f + 48
	m.StepsLeft = b
	return i
}
func Fn5929(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, X, Y, Z, aa, ab, ac, ad, c, ae, af, ag, ah, ai, aj, ak int32
	var e, al, y, am, z, g, A, an, B, d, q, C, D, E, F, r int32
	var G, H, s, I, J, ao, h, ap, K, L, aq, ar, N, as, at, i int32
	var au, O, av, aw, t, ax, ay, j, az, aA, aB, k, aC, aD, u, aE int32
	var aF, aG, l, n, aH, aI, aJ, aK, aL, P, aM, aN, aO, aP, aQ int32
	var f, Q, R, S, T, v, U, w, V, aR, W, o, p int64
	x = 0
	f = 0
	X = m.G1
	if X == 2 {
		goto e
	}
	c = l0
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	e = x
h:
	al = m.G1
	if al != 0 {
		goto i
	}
	y = base.B2i32(l1&1 == 0)
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	h = c
l:
	ap = m.G1
	K = 0
	if base.B2i32(ap == K)|base.B2i32(e == K) != 0 {
		goto m
	}
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	N = h
p:
	as = m.G1
	if as == 0 {
		goto q
	}
	i = N
r:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
t:
	aw = m.G1
	if aw == 0 {
		goto u
	}
	t = i
d:
	ax = m.G1
	if ax == 0 {
		goto v
	}
	j = t
w:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	aB = m.G1
	if aB == 0 {
		goto z
	}
	k = j
b:
	aC = m.G1
	if aC == 0 {
		goto A
	}
	u = k
B:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	aG = m.G1
	if aG == 0 {
		goto E
	}
	m.StepsLeft = b
	return
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	c = ad
	goto f
a:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = n
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + P
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = l
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + P
	m.StepsLeft = b
	return
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	e = ak
	goto h
i:
	y = x
	goto j
k:
	if y == 0 {
		goto F
	}
	if l1 == 0 {
		k = c
		goto b
	}
	if l1&2 != 0 {
		k = c
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g&31 != 10 {
		k = c
		goto b
	}
	if g&8192 == 0 {
		N = c
		goto p
	}
	if g&16384 == 0 {
		goto G
	}
	B = int32(uint32(g)>>15) & 511
	if 5 <= uint32(B) {
		t = c
		goto d
	}
	d = B
	q = l1 + 12
H:
	if d == 0 {
		goto I
	}
	C = d & 3
	if uint32(d) < 4 {
		goto J
	}
	D = d
	E = 0
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = D - 4
	r = E - 16
	if d<<2&16+r != 0 {
		D = F
		E = r
		goto K
	}
	G = r + (q + d<<2)
	Q = *(*int64)(unsafe.Add(a, uint32(G)))
	R = *(*int64)(unsafe.Add(a, uint32(G+8)))
	if C == 0 {
		o = Q
		p = R
		goto c
	}
	H = F
	S = Q
	T = R
L:
	s = q + H<<2 - 4
	I = C
	v = S
	U = T
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = 32
	V = U<<(uint(w)%64) | int64(uint64(v)>>(uint(w)%64))
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(s))))
	W = aR | v<<(uint(w)%64)
	J = I - 1
	if J != 0 {
		s = s - 4
		I = J
		v = W
		U = V
		goto M
	}
	o = W
	p = V
c:
	*(*int64)(unsafe.Add(a, uint32(c))) = o
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	m.StepsLeft = b
	return
N:
	ao = *(*int32)(unsafe.Add(a, _consts[88]))
	h = ao
	goto l
F:
	z = l1 >> 1
	if z < 0 {
		goto N
	}
	o = base.I64_extend_i32_u(z)
	p = f
	goto c
G:
	A = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if 4 < uint32(A) {
		t = c
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	d = A
	q = an
	goto H
I:
	o = f
	p = f
	goto c
J:
	H = d
	S = f
	T = f
	goto L
m:
	L = 0
	m.StepsLeft = b - 1
	Fn3992(m, h, 16829068, L)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		l = h
		n = L
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	at = *(*int32)(unsafe.Add(a, _consts[88]))
	i = at
	goto r
s:
	m.StepsLeft = b - 1
	Fn3992(m, i, 16829068, 0)
	a = m.M
	b = m.StepsLeft
	O = 1
	av = m.G1
	if av == O {
		l = i
		n = O
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ay = *(*int32)(unsafe.Add(a, _consts[88]))
	j = ay
	goto w
x:
	m.StepsLeft = b - 1
	Fn3992(m, j, 16977179, 0)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		l = j
		n = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aD = *(*int32)(unsafe.Add(a, _consts[5]))
	u = aD
	goto B
C:
	m.StepsLeft = b - 1
	Fn3992(m, u, 16829205, 0)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		l = u
		n = 3
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5953(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, a2, a3, a4, a5, a6, C, a7, a8, a9, ba, d, c, am, an, bb int32
	var bc, bd, be, bf, bg, bh, g, bi, bj, ao, ap, D, aq, r, bk, ar int32
	var as, E, bl, at, bm, s, bn, t, bo, au, bp, bq, F, br, G, U int32
	var bs, av, bt, bu, bv, bw, bx, u, by, bz, bA, v, V, aw, bB, bC int32
	var bD, bE, bF, bG, bH, H, bI, bJ, ax, W, w, bK, ay, az, aA, aB int32
	var aC, aD, X, bL, aE, bM, bN, I, bO, bP, aF, bQ, J, bR, bS, bT int32
	var x, bU, aG, aH, j, bV, Y, Z, bW, bX, bY, bZ, b0, b1, y, b2 int32
	var b3, b4, aI, aJ, b5, aa, b6, k, z, b7, b8, b9, ab, ca, e, aK int32
	var cb, K, cc, aL, aM, aN, ac, cd, ce, cf, ad, cg, l, ch, ci, L int32
	var cj, N, ck, cl, cm, cn, co, O, cp, cq, cr, cs, h, aO, aP, aQ int32
	var ct, cu, cv, cw, cx, cy, cz, aR, cA, cB, ae, aS, A, cC, cD, af int32
	var P, ag, ah, cE, aT, cF, cG, Q, cH, aU, cI, cJ, ai, cK, cL, cM int32
	var cN, cO, cP, R, cQ, cR, cS, aV, cT, aj, cU, cV, cW, cX, aW, cY int32
	var aX, f, cZ, n, o, p, q, c0, c1, c2, c3, c4, c5, S, c6, c7 int32
	var c8 int32
	var aY, c9, da, aZ, a0, ak, i, db, a1, dc, al, T float64
	B = 0
	a2 = m.G1
	if a2 == 2 {
		goto l
	}
	d = l0
	c = l1
	am = B
	an = B
m:
	bb = m.G1
	if bb == 2 {
		goto n
	}
	g = B
o:
	bi = m.G1
	if bi == 0 {
		goto p
	}
	D = am
	aq = B
	r = an
q:
	bk = m.G1
	if bk == 0 {
		goto r
	}
	E = D
s:
	bl = m.G1
	if bl == 0 {
		goto t
	}
	s = E
u:
	bn = m.G1
	if bn == 0 {
		goto v
	}
	t = s
w:
	bo = m.G1
	au = 0
	if base.B2i32(bo == au)|base.B2i32(g == au) != 0 {
		goto x
	}
	F = d
y:
	br = m.G1
	if br == 0 {
		goto z
	}
	G = F
	U = t
A:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
	aa = U
C:
	b6 = m.G1
	if b6 == 0 {
		f = aa
		goto a
	}
	k = G
	z = aa
e:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	ab = z
E:
	ca = m.G1
	if ca == 0 {
		f = ab
		goto a
	}
	e = k
	aK = ab
F:
	cb = m.G1
	if cb != 0 {
		goto G
	}
	K = base.B2i32(e == 0)
H:
	cc = m.G1
	if cc == 0 {
		goto I
	}
	ac = K
J:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
	ad = ac
L:
	cg = m.G1
	if cg == 0 {
		f = ad
		goto a
	}
	l = ad
f:
	ch = m.G1
	if ch == 0 {
		goto M
	}
	L = c
N:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 4) != 0 {
		goto O
	}
	aj = e
P:
	cU = m.G1
	if cU == 0 {
		goto Q
	}
R:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(g == 5) != 0 {
		goto S
	}
T:
	cX = m.G1
	if cX == 0 {
		goto U
	}
	aW = l
V:
	cY = m.G1
	if cY != 0 {
		goto W
	}
	aX = 3
X:
	f = aX
a:
	cZ = m.G1
	if cZ == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 16
	a6 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d = a7
	c = a8
	am = a9
	an = ba
	goto m
b:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = q
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(S))) = n
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = r
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 16
	m.StepsLeft = b
	return 0
n:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	g = bh
	goto o
p:
	bj = m.G0
	ao = bj - 16
	m.G0 = ao
	ap = 1
	D = ap
	aq = base.B2i32(d&ap == 0)
	r = ao
	goto q
r:
	if aq != 0 {
		e = d
		aK = D
		goto F
	}
	if d == c {
		f = D
		goto a
	}
	if c&1 == 0 {
		E = base.B2i32(c == 0)
		goto s
	}
	ar = 1
	if c>>(uint(ar)%32) < d>>(uint(ar)%32) {
		goto Z
	}
	as = -1
aa:
	f = as
	goto a
Z:
	as = 3
	goto aa
t:
	if E != 0 {
		k = d
		z = E
		goto e
	}
	at = c & 2
	if at != 0 {
		k = d
		z = at
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	s = bm&31 - 4
	goto u
v:
	switch s {
	case 0:
		G = d
		U = s
		goto A
	default:
		k = d
		z = s
		goto e
	case 6:
	}
	t = -1
	goto w
x:
	m.StepsLeft = b - 1
	bp = Fn3302(m, c, d)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		n = d
		o = c
		p = t
		q = 0
		goto b
	}
	F = bp
	goto y
z:
	switch F + 1 {
	case 0:
		aW = t
		goto V
	default:
	case 4:
		f = t
		goto a
	}
	f = F
	goto a
B:
	av = 0
	aY = float64(0)
	bt = m.G1
	if bt == 2 {
		goto ab
	}
	v = G
	V = c
	aw = av
	aZ = aY
	a0 = aY
ac:
	bB = m.G1
	if bB == 2 {
		goto ad
	}
	H = av
ae:
	bI = m.G1
	if bI == 0 {
		goto af
	}
	W = V
	w = aw
	i = aZ
ag:
	bK = m.G1
	if bK == 0 {
		goto ah
	}
	X = W
	al = i
	T = a0
ai:
	bL = m.G1
	aE = 0
	if base.B2i32(bL == aE)|base.B2i32(H == aE) != 0 {
		goto aj
	}
	I = X
ak:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(H == 1) != 0 {
		goto al
	}
	J = I
am:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(H == 2) != 0 {
		goto an
	}
	x = J
ao:
	bU = m.G1
	if bU == 0 {
		goto ap
	}
	aH = x
aq:
	j = aH
c:
	bV = m.G1
	if bV == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aJ = 1
	b5 = m.G1
	if b5 == aJ {
		n = G
		o = c
		p = U
		q = aJ
		goto b
	}
	aa = aI
	goto C
ab:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 28
	bx = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	c9 = *(*float64)(unsafe.Add(a, uint32(u)+8))
	da = *(*float64)(unsafe.Add(a, uint32(u)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = by
	V = bA
	aw = bz
	aZ = c9
	a0 = da
	goto ac
g:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = Z
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(y))) = v
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = Y
	*(*float64)(unsafe.Add(a, uint32(y)+8)) = al
	*(*float64)(unsafe.Add(a, uint32(y)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = w
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 28
	aI = 0
	goto h
ad:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	H = bH
	goto ae
af:
	bJ = m.G0
	ax = bJ - 16
	m.G0 = ax
	ak = *(*float64)(unsafe.Add(a, uint32(V+12)))
	W = base.F64_eq(ak, ak)
	w = ax
	i = ak
	goto ag
ah:
	if W == 0 {
		goto as
	}
	if base.F64_eq(base.F64_abs(i), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	db = Fn9787(m, i, w+8)
	a = m.M
	b = m.StepsLeft
	az = 0
	aA = base.B2i32(v&1 == az)
	if aA == az {
		goto au
	}
	dc = *(*float64)(unsafe.Add(a, uint32(w)+8))
	X = aA
	al = dc
	T = db
	goto ai
as:
	j = 2
	goto c
at:
	if base.F64_gt(i, float64(0)) != 0 {
		goto av
	}
	ay = 3
aw:
	j = ay
	goto c
av:
	ay = -1
	goto aw
au:
	aB = 1
	a1 = base.F64_convert_i32_s(v >> (uint(aB) % 32))
	if base.F64_gt(a1, i) != 0 {
		goto ax
	}
	aC = aB
ay:
	if base.F64_gt(i, a1) != 0 {
		goto az
	}
	aD = aC
aA:
	j = aD
	goto c
ax:
	aC = 3
	goto ay
az:
	aD = -1
	goto aA
aj:
	m.StepsLeft = b - 1
	bM = Fn3298(m, al)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		Y = X
		Z = 0
		goto g
	}
	I = bM
	goto ak
al:
	m.StepsLeft = b - 1
	bP = Fn3266(m, I)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bQ = m.G1
	if bQ == aF {
		Y = I
		Z = aF
		goto g
	}
	J = bP
	goto am
an:
	m.StepsLeft = b - 1
	bS = Fn3302(m, v, J)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		Y = J
		Z = 2
		goto g
	}
	x = bS
	goto ao
ap:
	if base.F64_eq(T, float64(0)) != 0 {
		j = x
		goto c
	}
	if x != 1 {
		j = x
		goto c
	}
	if base.F64_lt(T, float64(0)) != 0 {
		goto aB
	}
	aG = -1
aC:
	aH = aG
	goto aq
aB:
	aG = 3
	goto aC
ar:
	m.G0 = w + 16
	aI = j
	goto h
D:
	m.StepsLeft = b - 1
	b8 = Fn5884(m, k, c, 135)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		n = k
		o = c
		p = z
		q = 2
		goto b
	}
	ab = b8
	goto E
G:
	K = aK
	goto H
I:
	if K != 0 {
		l = K
		goto f
	}
	aL = e & 2
	if aL != 0 {
		l = aL
		goto f
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	aN = base.B2i32(aM&31 != 10)
	if aM&31 != 10 {
		l = aN
		goto f
	}
	ac = aN
	goto J
K:
	m.StepsLeft = b - 1
	ce = Fn3302(m, e, c)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		n = e
		o = c
		p = ac
		q = 3
		goto b
	}
	ad = ce
	goto L
M:
	ci = *(*int32)(unsafe.Add(a, _consts[89]))
	L = ci
	goto N
O:
	N = 0
	ck = m.G1
	if ck == 2 {
		goto aD
	}
	h = e
	aO = N
	aP = N
	aQ = N
aE:
	ct = m.G1
	if ct == 2 {
		goto aF
	}
	aR = N
aG:
	cA = m.G1
	if cA == 0 {
		goto aH
	}
	af = h
	P = aO
	ag = aP
	ah = aQ
aI:
	cE = m.G1
	aT = 0
	if base.B2i32(cE == aT)|base.B2i32(aR == aT) != 0 {
		goto aJ
	}
	Q = P
aK:
	cH = m.G1
	if cH == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cT = m.G1
	if cT == 1 {
		n = e
		o = L
		p = l
		q = 4
		goto b
	}
	aj = aV
	goto P
aD:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 16
	co = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(O)))
	cq = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(O)+12))
	h = cp
	aO = cq
	aP = cs
	aQ = cr
	goto aE
aM:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = 0
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(R))) = af
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ag
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 16
	aV = 0
	goto i
aF:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aR = cz
	goto aG
aH:
	cB = m.G0
	ae = cB - 16
	m.G0 = ae
	if h == 0 {
		goto j
	}
	if h&3 != 0 {
		goto j
	}
	A = h + 4
d:
	cC = *(*int32)(unsafe.Add(a, uint32(A)))
	m.StepsLeft = b - 1
	cD = Fn6055(m, cC)
	a = m.M
	b = m.StepsLeft
	af = 0
	P = cD
	ag = ae + 15
	ah = ae
	goto aI
j:
	switch h {
	case 0:
		A = 18723972
		goto d
	default:
	case 2:
		goto aN
	case 6:
		goto aO
	}
	if h&1 != 0 {
		goto aP
	}
	aS = 18725468
aQ:
	A = aS
	goto d
aO:
	A = 18723968
	goto d
aN:
	A = 18723964
	goto d
aP:
	aS = 18723900
	goto aQ
aJ:
	m.StepsLeft = b - 1
	cF = Fn8429(m, P, ag, 4643)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto aM
	}
	Q = cF
	goto aK
aL:
	if Q == 2 {
		ai = af
		goto k
	}
	aU = Q + 16
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if cI&32 == 0 {
		ai = aU
		goto k
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aU)))
	ai = cJ
k:
	m.G0 = ah + 16
	aV = ai
	goto i
Q:
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	goto R
S:
	m.StepsLeft = b - 1
	Fn3992(m, L, 16813837, r)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		n = aj
		o = L
		p = l
		q = 5
		goto b
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	aX = aW
	goto X
Y:
	m.G0 = r + 16
	m.StepsLeft = b
	return f
}
func Fn5961(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bc, dn, do, dp, dq, dr, al, ds, dt, du, dv, E, c, bR, v, dw int32
	var dx, dy, dz, dA, dB, dC, h, dD, F, dE, G, dF, bS, dG, bT, dH int32
	var dI, bU, dJ, H, dK, bV, dL, I, bW, dM, bd, dN, dO, dP, dQ, dR int32
	var be, dS, dT, dU, J, bX, bY, dV, dW, dX, dY, dZ, d0, d1, bZ, d2 int32
	var b0, d3, am, an, d4, b1, bf, d5, d6, j, d7, bg, b2, d8, b3, b4 int32
	var d9, ea, eb, ec, ed, ee, bh, ef, eg, eh, b5, b6, ei, ao, ej, bi int32
	var ek, el, em, en, eo, ap, ep, eq, er, es, bj, aq, b7, K, et, eu int32
	var ev, ew, ex, ey, ez, w, eA, b8, eB, ar, b9, k, d, ca, eC, as int32
	var eD, cb, cc, cd, at, eE, ce, cf, eF, eG, au, eH, eI, cg, eJ, bk int32
	var eK, x, L, eL, eM, eN, N, eO, ch, ci, av, aw, cj, eP, ck, bl int32
	var cl, cm, ax, ay, az, eQ, eR, eS, aA, eT, eU, eV, cn, eW, O, P int32
	var Q, R, S, eX, eY, eZ, e0, e1, e2, aB, e3, e4, e5, bm, e6, bn int32
	var e7, g, e8, aC, co, cp, i, bo, e9, cq, aD, fa, bp, fb, fc, fd int32
	var fe, ff, bq, fg, fh, fi, T, cr, cs, fj, fk, fl, fm, fn, fo, fp int32
	var ct, fq, cu, fr, aE, aF, fs, cv, br, ft, fu, l, fv, bs, cw, fw int32
	var cx, cy, fx, fy, fz, fA, fB, fC, bt, fD, fE, fF, cz, fG, aG, fH int32
	var bu, fI, fJ, fK, fL, fM, aH, fN, fO, fP, fQ, bv, aI, cA, U, fR int32
	var fS, fT, fU, fV, fW, fX, y, fY, cB, fZ, aJ, cC, n, e, cD, f0 int32
	var aK, f1, cE, cF, cG, aL, f2, cH, cI, f3, f4, aM, f5, f6, cJ, f7 int32
	var bw, f8, z, V, f9, ga, gb, W, gc, cK, cL, aN, aO, cM, gd, cN int32
	var bx, cO, cP, aP, aQ, aR, ge, gf, gg, aS, gh, gi, gj, cQ, gk, X int32
	var Y, Z, aa, ab, gl, gm, gn, gp, gq, gr, aT, gs, gt, gu, by, gv int32
	var bz, gw, bA, bB, gx, bC, cR, cS, cT, aU, bD, gy, bE, gz, gA, gB int32
	var gC, gD, bF, gE, gF, gG, ac, cU, cV, gH, gI, gJ, gK, gL, gM, gN int32
	var cW, gO, cX, gP, aV, aW, gQ, cY, bG, gR, gS, o, gT, bH, cZ, gU int32
	var c0, c1, gV, gW, gX, gY, gZ, g0, bI, g1, g2, g3, c2, g4, bJ, g5 int32
	var A, bK, c3, c4, g6, B, bL, g7, g8, g9, bM, ha, hb, hc, hd, he int32
	var aX, hf, hg, hh, hi, bN, aY, c5, ad, hj, hk, hl, hm, hn, ho, hp int32
	var C, hq, c6, hr, aZ, c7, p, f, c8, hs, a0, ht, c9, da, db, a1 int32
	var hu, dc, dd, hv, hw, a2, hx, hy, de, hz, bO, hA, D, ae, hB, hC int32
	var hD, af, hE, df, dg, a3, a4, dh, hF, di, bP, dj, dk, a5, a6, a7 int32
	var hG, hH, hI, a8, hJ, hK, hL, dl, hM, ag, ah, ai, aj, ak, hN, hO int32
	var hP, hQ, hR, hS, a9, hT, hU, hV, bQ, hW, dm, ba, hX, q, r, s int32
	var t, u, hY, hZ, h0, h1, h2, h3, bb, h4, h5, h6 int32
	bc = 0
	dn = m.G1
	if dn == 2 {
		goto o
	}
	E = l0
	c = l1
	bR = bc
	v = bc
p:
	dw = m.G1
	if dw == 2 {
		goto q
	}
	h = bc
r:
	dD = m.G1
	if dD != 0 {
		goto s
	}
	F = base.B2i32(E&1 == 0)
t:
	dE = m.G1
	if dE == 0 {
		goto u
	}
	G = E
v:
	dF = m.G1
	if G != 0 {
		goto w
	}
	bS = 1
x:
	if bS != 0 {
		goto y
	}
	H = G
z:
	dK = m.G1
	bV = 1
	dL = m.G1
	if dL != 0 {
		goto A
	}
	I = c & bV
B:
	if I != 0 {
		goto C
	}
	bW = bV
D:
	if bW != 0 {
		goto E
	}
	g = H
F:
	e8 = m.G1
	if e8 == 0 {
		goto G
	}
	i = I
	bo = v
H:
	e9 = m.G1
	if e9|bo == 0 {
		goto I
	}
	aD = bo
J:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(h == 3) != 0 {
		goto K
	}
	aG = g
L:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	bz = aG
N:
	gw = m.G1
	if gw == 0 {
		goto O
	}
	bA = bz
	bB = aD
P:
	gx = m.G1
	if gx == 0 {
		goto Q
	}
	aU = bA
	bD = c
R:
	gy = m.G1
	if base.B2i32(gy == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
	bJ = aU
T:
	g5 = m.G1
	if g5 == 0 {
		goto U
	}
	A = bJ
	bK = bD
	c3 = i
	c4 = bB
V:
	g6 = m.G1
	if g6 == 0 {
		goto W
	}
	B = c3
	bL = c4
X:
	g7 = m.G1
	if g7 == 0 {
		goto Y
	}
Z:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
	dm = B
ab:
	ba = dm
e:
	hX = m.G1
	if hX == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 16
	dr = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dr)))
	ds = *(*int32)(unsafe.Add(a, uint32(al)))
	dt = *(*int32)(unsafe.Add(a, uint32(al)+8))
	du = *(*int32)(unsafe.Add(a, uint32(al)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(al)+4))
	E = ds
	c = dv
	bR = dt
	v = du
	goto p
a:
	hY = m.G2
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = u
	h0 = m.G2
	h1 = m.G2
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h2 + 4
	h3 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = q
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(bb)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = t
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 + 16
	m.StepsLeft = b
	return 0
q:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	h = dC
	goto r
s:
	F = bR
	goto t
u:
	if F != 0 {
		A = E
		bK = c
		c3 = F
		c4 = v
		goto V
	}
	G = E >> 1
	goto v
w:
	bS = dF
	goto x
y:
	dG = m.G1
	bT = 0
	if base.B2i32(dG == bT)|base.B2i32(h == bT) != 0 {
		goto ad
	}
	bU = G
ae:
	dJ = m.G1
	if dJ == 0 {
		goto af
	}
	H = bU
	goto z
ad:
	m.StepsLeft = b - 1
	dH = Fn6097(m, c)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		q = G
		r = c
		s = F
		t = v
		u = 0
		goto a
	}
	bU = dH
	goto ae
af:
	m.StepsLeft = b
	return 1
A:
	I = F
	goto B
C:
	bW = dK
	goto D
E:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(h == 1) != 0 {
		goto ag
	}
	ao = H
ah:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(h == 2) != 0 {
		goto ai
	}
	bn = ao
aj:
	e7 = m.G1
	if e7 == 0 {
		goto ak
	}
	g = bn
	goto F
ag:
	bd = 0
	dN = m.G1
	if dN == 2 {
		goto al
	}
	J = H
	bX = bd
	bY = bd
am:
	dV = m.G1
	if dV == 2 {
		goto an
	}
	bZ = bd
ao:
	d2 = m.G1
	if d2 == 0 {
		goto ap
	}
	am = bX
	an = bY
aq:
	d4 = m.G1
	b1 = 0
	if base.B2i32(d4 == b1)|base.B2i32(bZ == b1) != 0 {
		goto ar
	}
	j = am
as:
	d7 = m.G1
	if d7 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	b6 = 1
	ei = m.G1
	if ei == b6 {
		q = H
		r = c
		s = I
		t = v
		u = b6
		goto a
	}
	ao = b5
	goto ah
al:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 12
	dR = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(be)))
	dT = *(*int32)(unsafe.Add(a, uint32(be)+4))
	dU = *(*int32)(unsafe.Add(a, uint32(be)+8))
	J = dS
	bX = dT
	bY = dU
	goto am
au:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = J
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = an
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 12
	b5 = 0
	goto l
an:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	bZ = d1
	goto ao
ap:
	b0 = J >> 31
	d3 = *(*int32)(unsafe.Add(a, _consts[45]))
	am = d3
	an = b0 ^ J - b0
	goto aq
ar:
	bf = 1
	m.StepsLeft = b - 1
	d5 = Fn3251(m, am, bf, bf)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == bf {
		goto au
	}
	j = d5
	goto as
at:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if bg&16384 != 0 {
		goto av
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = an
	b3 = bg
	b4 = 1
aw:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = b4
	if J < 0 {
		goto ax
	}
ay:
	b5 = j
	goto l
av:
	b2 = bg&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(j))) = b2
	b3 = b2
	b4 = an
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(j))) = b3 & -8193
	goto ay
ai:
	bi = 0
	ek = m.G1
	if ek == 2 {
		goto az
	}
	bj = ao
	aq = c
	b7 = bi
	K = bi
aA:
	et = m.G1
	if et == 2 {
		goto aB
	}
	w = bi
aC:
	eA = m.G1
	b8 = 1
	eB = m.G1
	if eB != 0 {
		goto aD
	}
	ar = aq & b8
aE:
	if ar != 0 {
		goto aF
	}
	b9 = b8
aG:
	if b9 != 0 {
		goto aH
	}
	av = bj
	aw = aq
	cj = ar
aI:
	eP = m.G1
	if eP == 0 {
		goto aJ
	}
	ax = aw
	ay = cj
	az = K
aK:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(w == 3) != 0 {
		goto aL
	}
	aA = av
aM:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(w == 4) != 0 {
		goto aN
	}
	cn = aA
aO:
	eW = m.G1
	if eW == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e6 = m.G1
	if e6 == 1 {
		q = ao
		r = c
		s = I
		t = v
		u = 2
		goto a
	}
	bn = bm
	goto aj
az:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 16
	eo = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(ap)))
	eq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	er = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	es = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bj = ep
	aq = es
	b7 = eq
	K = er
	goto aA
b:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = S
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = O
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = R
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 16
	bm = 0
	goto f
aB:
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew - 4
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	w = ez
	goto aC
aD:
	ar = b7
	goto aE
aF:
	b9 = eA
	goto aG
aH:
	k = bj
	d = aq
	ca = ar
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = m.G1
	if eC != 0 {
		goto aR
	}
	as = base.B2i32(d == 0)
aS:
	eD = m.G1
	if eD == 0 {
		goto aT
	}
	at = as
aU:
	eE = m.G1
	ce = 0
	if base.B2i32(eE == ce)|base.B2i32(w == ce) != 0 {
		goto aV
	}
	au = k
aW:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(w == 1) != 0 {
		goto aX
	}
	bk = au
aY:
	eK = m.G1
	if eK == 0 {
		goto aZ
	}
	x = bk
	L = at
g:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(w == 2) != 0 {
		goto a0
	}
	N = d
a1:
	eO = m.G1
	if eO == 0 {
		goto a2
	}
	ci = L
a3:
	av = x
	aw = N
	cj = ci
	goto aI
aR:
	as = ca
	goto aS
aT:
	if as != 0 {
		x = k
		L = as
		goto g
	}
	cb = d & 2
	if cb != 0 {
		x = k
		L = cb
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	cd = base.B2i32(cc&31 != 10)
	if cc&31 != 10 {
		x = k
		L = cd
		goto g
	}
	at = cd
	goto aU
aV:
	cf = 1
	m.StepsLeft = b - 1
	eF = Fn3334(m, k, cf, d)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == cf {
		O = k
		P = d
		Q = at
		R = K
		S = 0
		goto b
	}
	au = eF
	goto aW
aX:
	m.StepsLeft = b - 1
	eI = Fn3266(m, au)
	a = m.M
	b = m.StepsLeft
	cg = 1
	eJ = m.G1
	if eJ == cg {
		O = au
		P = d
		Q = at
		R = K
		S = cg
		goto b
	}
	bk = eI
	goto aY
aZ:
	bm = bk
	goto f
a0:
	m.StepsLeft = b - 1
	eM = Fn6097(m, d)
	a = m.M
	b = m.StepsLeft
	eN = m.G1
	if eN == 1 {
		O = x
		P = d
		Q = L
		R = K
		S = 2
		goto b
	}
	N = eM
	goto a1
a2:
	ch = base.B2i32(N&1 == 0)
	if N&1 == 0 {
		k = x
		d = N
		ca = ch
		goto aQ
	}
	ci = ch
	goto a3
aJ:
	ck = aw >> 1
	bl = 31
	cl = aw >> (uint(bl) % 32)
	cm = ck ^ cl - cl
	ax = cm & bl
	ay = int32(uint32(cm) >> 5)
	az = int32(uint32(ck^-1) >> (uint(bl) % 32))
	goto aK
aL:
	m.StepsLeft = b - 1
	eR = Fn3327(m, av, az, ay, ax)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		O = av
		P = ax
		Q = ay
		R = az
		S = 3
		goto b
	}
	aA = eR
	goto aM
aN:
	m.StepsLeft = b - 1
	eU = Fn3266(m, aA)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		O = aA
		P = ax
		Q = ay
		R = az
		S = 4
		goto b
	}
	cn = eU
	goto aO
aP:
	bm = cn
	goto f
ak:
	m.StepsLeft = b
	return bn
G:
	aC = c >> 1
	if !(aC < 0) {
		i = aC
		bo = base.B2i32(31 < uint32(aC))
		goto H
	}
	co = 0 - aC
	if !(31 <= uint32(co)) {
		cp = 1
		m.StepsLeft = b
		return g>>(uint(co)%32)<<(uint(cp)%32) | cp
	}
	m.StepsLeft = b
	return g>>31 | 1
I:
	cq = base.B2i32(int32(uint32(g)>>(uint(31-i)%32)) == 0)
	if int32(uint32(g)>>(uint(31-i)%32)) == 0 {
		bA = g
		bB = cq
		goto P
	}
	aD = cq
	goto J
K:
	bp = 0
	fb = m.G1
	if fb == 2 {
		goto a4
	}
	T = g
	cr = bp
	cs = bp
a5:
	fj = m.G1
	if fj == 2 {
		goto a6
	}
	ct = bp
a7:
	fq = m.G1
	if fq == 0 {
		goto a8
	}
	aE = cr
	aF = cs
a9:
	fs = m.G1
	cv = 0
	if base.B2i32(fs == cv)|base.B2i32(ct == cv) != 0 {
		goto ba
	}
	l = aE
bb:
	fv = m.G1
	if fv == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fG = m.G1
	if fG == 1 {
		q = g
		r = c
		s = i
		t = aD
		u = 3
		goto a
	}
	aG = cz
	goto L
a4:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 12
	ff = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(bq)))
	fh = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	fi = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	T = fg
	cr = fh
	cs = fi
	goto a5
bd:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = 0
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = T
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = aF
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 12
	cz = 0
	goto m
a6:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	ct = fp
	goto a7
a8:
	cu = T >> 31
	fr = *(*int32)(unsafe.Add(a, _consts[45]))
	aE = fr
	aF = cu ^ T - cu
	goto a9
ba:
	br = 1
	m.StepsLeft = b - 1
	ft = Fn3251(m, aE, br, br)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == br {
		goto bd
	}
	l = ft
	goto bb
bc:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if bs&16384 != 0 {
		goto be
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l+16)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = aF
	cx = bs
	cy = 1
bf:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = cy
	if T < 0 {
		goto bg
	}
bh:
	cz = l
	goto m
be:
	cw = bs&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(l))) = cw
	cx = cw
	cy = aF
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(l))) = cx & -8193
	goto bh
M:
	bu = 0
	fI = m.G1
	if fI == 2 {
		goto bi
	}
	bv = aG
	aI = c
	cA = bu
	U = bu
bj:
	fR = m.G1
	if fR == 2 {
		goto bk
	}
	y = bu
bl:
	fY = m.G1
	cB = 1
	fZ = m.G1
	if fZ != 0 {
		goto bm
	}
	aJ = aI & cB
bn:
	if aJ != 0 {
		goto bo
	}
	cC = cB
bp:
	if cC != 0 {
		goto bq
	}
	aN = bv
	aO = aI
	cM = aJ
br:
	gd = m.G1
	if gd == 0 {
		goto bs
	}
	aP = aO
	aQ = cM
	aR = U
bt:
	ge = m.G1
	if base.B2i32(ge == 0)|base.B2i32(y == 3) != 0 {
		goto bu
	}
	aS = aN
bv:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(y == 4) != 0 {
		goto bw
	}
	cQ = aS
bx:
	gk = m.G1
	if gk == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	gv = m.G1
	if gv == 1 {
		q = aG
		r = c
		s = i
		t = aD
		u = 4
		goto a
	}
	bz = by
	goto N
bi:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 16
	fM = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(aH)))
	fO = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	fQ = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	bv = fN
	aI = fQ
	cA = fO
	U = fP
	goto bj
c:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = ab
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = X
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = aa
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 16
	by = 0
	goto h
bk:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	y = fX
	goto bl
bm:
	aJ = cA
	goto bn
bo:
	cC = fY
	goto bp
bq:
	n = bv
	e = aI
	cD = aJ
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f0 = m.G1
	if f0 != 0 {
		goto bA
	}
	aK = base.B2i32(e == 0)
bB:
	f1 = m.G1
	if f1 == 0 {
		goto bC
	}
	aL = aK
bD:
	f2 = m.G1
	cH = 0
	if base.B2i32(f2 == cH)|base.B2i32(y == cH) != 0 {
		goto bE
	}
	aM = n
bF:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(y == 1) != 0 {
		goto bG
	}
	bw = aM
bH:
	f8 = m.G1
	if f8 == 0 {
		goto bI
	}
	z = bw
	V = aL
i:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(y == 2) != 0 {
		goto bJ
	}
	W = e
bK:
	gc = m.G1
	if gc == 0 {
		goto bL
	}
	cL = V
bM:
	aN = z
	aO = W
	cM = cL
	goto br
bA:
	aK = cD
	goto bB
bC:
	if aK != 0 {
		z = n
		V = aK
		goto i
	}
	cE = e & 2
	if cE != 0 {
		z = n
		V = cE
		goto i
	}
	cF = *(*int32)(unsafe.Add(a, uint32(e)))
	cG = base.B2i32(cF&31 != 10)
	if cF&31 != 10 {
		z = n
		V = cG
		goto i
	}
	aL = cG
	goto bD
bE:
	cI = 1
	m.StepsLeft = b - 1
	f3 = Fn3334(m, n, cI, e)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == cI {
		X = n
		Y = e
		Z = aL
		aa = U
		ab = 0
		goto c
	}
	aM = f3
	goto bF
bG:
	m.StepsLeft = b - 1
	f6 = Fn3266(m, aM)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	f7 = m.G1
	if f7 == cJ {
		X = aM
		Y = e
		Z = aL
		aa = U
		ab = cJ
		goto c
	}
	bw = f6
	goto bH
bI:
	by = bw
	goto h
bJ:
	m.StepsLeft = b - 1
	ga = Fn6097(m, e)
	a = m.M
	b = m.StepsLeft
	gb = m.G1
	if gb == 1 {
		X = z
		Y = e
		Z = V
		aa = U
		ab = 2
		goto c
	}
	W = ga
	goto bK
bL:
	cK = base.B2i32(W&1 == 0)
	if W&1 == 0 {
		n = z
		e = W
		cD = cK
		goto bz
	}
	cL = cK
	goto bM
bs:
	cN = aO >> 1
	bx = 31
	cO = aO >> (uint(bx) % 32)
	cP = cN ^ cO - cO
	aP = cP & bx
	aQ = int32(uint32(cP) >> 5)
	aR = int32(uint32(cN^-1) >> (uint(bx) % 32))
	goto bt
bu:
	m.StepsLeft = b - 1
	gf = Fn3327(m, aN, aR, aQ, aP)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		X = aN
		Y = aP
		Z = aQ
		aa = aR
		ab = 3
		goto c
	}
	aS = gf
	goto bv
bw:
	m.StepsLeft = b - 1
	gi = Fn3266(m, aS)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		X = aS
		Y = aP
		Z = aQ
		aa = aR
		ab = 4
		goto c
	}
	cQ = gi
	goto bx
by:
	by = cQ
	goto h
O:
	m.StepsLeft = b
	return bz
Q:
	bC = bA << (uint(i) % 32)
	cR = 0
	cS = base.B2i32(int32(int64(bC)+int64(int32(1073741824))) < cR)
	if cS != cR {
		aU = bC
		bD = cS
		goto R
	}
	cT = 1
	m.StepsLeft = b
	return bC<<(uint(cT)%32) | cT
S:
	bE = 0
	gz = m.G1
	if gz == 2 {
		goto bN
	}
	ac = aU
	cU = bE
	cV = bE
bO:
	gH = m.G1
	if gH == 2 {
		goto bP
	}
	cW = bE
bQ:
	gO = m.G1
	if gO == 0 {
		goto bR
	}
	aV = cU
	aW = cV
bS:
	gQ = m.G1
	cY = 0
	if base.B2i32(gQ == cY)|base.B2i32(cW == cY) != 0 {
		goto bT
	}
	o = aV
bU:
	gT = m.G1
	if gT == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	g4 = m.G1
	if g4 == 1 {
		q = aU
		r = bD
		s = i
		t = bB
		u = 5
		goto a
	}
	bJ = c2
	goto T
bN:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 12
	gD = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = *(*int32)(unsafe.Add(a, uint32(bF)))
	gF = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	ac = gE
	cU = gF
	cV = gG
	goto bO
bW:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = 0
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ac
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = aW
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 12
	c2 = 0
	goto n
bP:
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK - 4
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	cW = gN
	goto bQ
bR:
	cX = ac >> 31
	gP = *(*int32)(unsafe.Add(a, _consts[45]))
	aV = gP
	aW = cX ^ ac - cX
	goto bS
bT:
	bG = 1
	m.StepsLeft = b - 1
	gR = Fn3251(m, aV, bG, bG)
	a = m.M
	b = m.StepsLeft
	gS = m.G1
	if gS == bG {
		goto bW
	}
	o = gR
	goto bU
bV:
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if bH&16384 != 0 {
		goto bX
	}
	gU = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = aW
	c0 = bH
	c1 = 1
bY:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = c1
	if ac < 0 {
		goto bZ
	}
b0:
	c2 = o
	goto n
bX:
	cZ = bH&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = cZ
	c0 = cZ
	c1 = aW
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(o))) = c0 & -8193
	goto b0
U:
	m.StepsLeft = b
	return bJ
W:
	B = 2
	bL = base.B2i32(A == 0)
	goto X
Y:
	if bL != 0 {
		ba = B
		goto e
	}
	if A&2 != 0 {
		ba = B
		goto e
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if g8&31 != 10 {
		ba = B
		goto e
	}
	goto Z
aa:
	bM = 0
	ha = m.G1
	if ha == 2 {
		goto b1
	}
	bN = A
	aY = bK
	c5 = bM
	ad = bM
b2:
	hj = m.G1
	if hj == 2 {
		goto b3
	}
	C = bM
b4:
	hq = m.G1
	c6 = 1
	hr = m.G1
	if hr != 0 {
		goto b5
	}
	aZ = aY & c6
b6:
	if aZ != 0 {
		goto b7
	}
	c7 = c6
b8:
	if c7 != 0 {
		goto b9
	}
	a3 = bN
	a4 = aY
	dh = aZ
ca:
	hF = m.G1
	if hF == 0 {
		goto cb
	}
	a5 = a4
	a6 = dh
	a7 = ad
cc:
	hG = m.G1
	if base.B2i32(hG == 0)|base.B2i32(C == 3) != 0 {
		goto cd
	}
	a8 = a3
ce:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(C == 4) != 0 {
		goto cf
	}
	dl = a8
cg:
	hM = m.G1
	if hM == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hW = m.G1
	if hW == 1 {
		q = A
		r = bK
		s = B
		t = bL
		u = 6
		goto a
	}
	dm = bQ
	goto ab
b1:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 16
	he = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = *(*int32)(unsafe.Add(a, uint32(aX)))
	hg = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	hi = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	bN = hf
	aY = hi
	c5 = hg
	ad = hh
	goto b2
d:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = ak
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ag
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = aj
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 16
	bQ = 0
	goto j
b3:
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm - 4
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	C = hp
	goto b4
b5:
	aZ = c5
	goto b6
b7:
	c7 = hq
	goto b8
b9:
	p = bN
	f = aY
	c8 = aZ
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = m.G1
	if hs != 0 {
		goto cj
	}
	a0 = base.B2i32(f == 0)
ck:
	ht = m.G1
	if ht == 0 {
		goto cl
	}
	a1 = a0
cm:
	hu = m.G1
	dc = 0
	if base.B2i32(hu == dc)|base.B2i32(C == dc) != 0 {
		goto cn
	}
	a2 = p
co:
	hx = m.G1
	if base.B2i32(hx == 0)|base.B2i32(C == 1) != 0 {
		goto cp
	}
	bO = a2
cq:
	hA = m.G1
	if hA == 0 {
		goto cr
	}
	D = bO
	ae = a1
k:
	hB = m.G1
	if base.B2i32(hB == 0)|base.B2i32(C == 2) != 0 {
		goto cs
	}
	af = f
ct:
	hE = m.G1
	if hE == 0 {
		goto cu
	}
	dg = ae
cv:
	a3 = D
	a4 = af
	dh = dg
	goto ca
cj:
	a0 = c8
	goto ck
cl:
	if a0 != 0 {
		D = p
		ae = a0
		goto k
	}
	c9 = f & 2
	if c9 != 0 {
		D = p
		ae = c9
		goto k
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	db = base.B2i32(da&31 != 10)
	if da&31 != 10 {
		D = p
		ae = db
		goto k
	}
	a1 = db
	goto cm
cn:
	dd = 1
	m.StepsLeft = b - 1
	hv = Fn3334(m, p, dd, f)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == dd {
		ag = p
		ah = f
		ai = a1
		aj = ad
		ak = 0
		goto d
	}
	a2 = hv
	goto co
cp:
	m.StepsLeft = b - 1
	hy = Fn3266(m, a2)
	a = m.M
	b = m.StepsLeft
	de = 1
	hz = m.G1
	if hz == de {
		ag = a2
		ah = f
		ai = a1
		aj = ad
		ak = de
		goto d
	}
	bO = hy
	goto cq
cr:
	bQ = bO
	goto j
cs:
	m.StepsLeft = b - 1
	hC = Fn6097(m, f)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		ag = D
		ah = f
		ai = ae
		aj = ad
		ak = 2
		goto d
	}
	af = hC
	goto ct
cu:
	df = base.B2i32(af&1 == 0)
	if af&1 == 0 {
		p = D
		f = af
		c8 = df
		goto ci
	}
	dg = df
	goto cv
cb:
	di = a4 >> 1
	bP = 31
	dj = a4 >> (uint(bP) % 32)
	dk = di ^ dj - dj
	a5 = dk & bP
	a6 = int32(uint32(dk) >> 5)
	a7 = int32(uint32(di^-1) >> (uint(bP) % 32))
	goto cc
cd:
	m.StepsLeft = b - 1
	hH = Fn3327(m, a3, a7, a6, a5)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		ag = a3
		ah = a5
		ai = a6
		aj = a7
		ak = 3
		goto d
	}
	a8 = hH
	goto ce
cf:
	m.StepsLeft = b - 1
	hK = Fn3266(m, a8)
	a = m.M
	b = m.StepsLeft
	hL = m.G1
	if hL == 1 {
		ag = a8
		ah = a5
		ai = a6
		aj = a7
		ak = 4
		goto d
	}
	dl = hK
	goto cg
ch:
	bQ = dl
	goto j
ac:
	m.StepsLeft = b
	return ba
}
func Fn5990(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aJ, aK, aL, aM, aN, p, aO, aP, aQ, aR, aS, q, C, ah, r int32
	var ai, aT, aU, aV, aW, aX, aY, aZ, f, a0, a1, P, a2, aj, Q, ak int32
	var a3, a4, D, e, a5, a6, R, al, a7, am, a8, a9, E, ba, an, s int32
	var t, bb, ao, ap, bc, bd, be, bf, bg, h, bh, bi, bj, bk, bl, bm int32
	var F, S, T, U, V, aq, bn, bo, bp, bq, br, bs, bt, ar, bu, bv int32
	var W, bw, as, bx, by, at, bz, bA, bB, bC, bD, bE, bF, i, bG, bH int32
	var bI, au, bJ, X, bK, c, u, av, bL, Y, bM, aw, v, G, bN, Z int32
	var ax, ay, w, H, x, bO, bP, az, bQ, bR, aA, aa, ab, ac, bS, g int32
	var aB, aC, d, aD, bT, I, bU, aE, bV, bW, y, bX, aF, bY, bZ, b0 int32
	var J, b1, b2, aG, b3, b4, ad, b5, ae, K, b6, z, L, N, O, b7 int32
	var aH, af, ag, aI, b8, b9, ca, j, k, l, n, o, cb, cc, cd, ce int32
	var cf, cg, A, ch, ci, cj int32
	_ = bP
	B = 0
	aJ = m.G1
	if aJ == 2 {
		goto d
	}
	q = l0
	C = l1
	ah = B
	r = B
	ai = B
e:
	aT = m.G1
	if aT == 2 {
		goto f
	}
	f = B
g:
	a0 = m.G1
	if a0 == 0 {
		goto h
	}
	D = ah
	e = ai
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	s = C
	t = D
k:
	bb = m.G1
	ao = 0
	if base.B2i32(bb == ao)|base.B2i32(f == ao) != 0 {
		goto l
	}
	X = q
m:
	bK = m.G1
	if bK == 0 {
		z = X
		L = s
		N = t
		O = r
		goto b
	}
	c = X
	u = s
	av = t
n:
	bL = m.G1
	if bL != 0 {
		goto o
	}
	Y = c & u & 1
p:
	bM = m.G1
	if bM == 0 {
		goto q
	}
	ax = u
	ay = Y
	w = r
r:
	H = ax
	x = ay
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
u:
	bR = m.G1
	if bR == 0 {
		goto v
	}
	ab = H
	ac = x
w:
	bS = m.G1
	if bS == 0 {
		z = c
		L = ab
		N = ac
		O = w
		goto b
	}
	g = ab
	aB = ac
	aC = w
x:
	d = aB
	aD = aC
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = m.G1
	if bT == 0 {
		goto z
	}
	I = aD
A:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	y = I
C:
	bX = m.G1
	if y != 0 {
		goto D
	}
	aF = 1
E:
	if aF == 0 {
		ae = d
		K = y
		goto F
	}
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	J = y
H:
	b1 = m.G1
	if b1 == 0 {
		goto I
	}
J:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
	ad = d
L:
	b5 = m.G1
	if b5 == 0 {
		d = ad
		aD = J
		goto y
	}
	ae = ad
	K = J
F:
	b6 = m.G1
	if base.B2i32(b6 == 0)&base.B2i32(K == 2) != 0 {
		aH = c
		af = g
		ag = ae
		aI = K
		goto M
	}
	z = c
	L = g
	N = ae
	O = K
b:
	b7 = m.G1
	if b7 == 0 {
		goto N
	}
	aH = z
	af = L
	ag = N
	aI = O
M:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	ca = m.G1
	if ca == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 20
	aN = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	aP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	q = aO
	C = aS
	ah = aP
	r = aQ
	ai = aR
	goto e
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = o
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(A))) = j
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = e
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
	m.StepsLeft = b
	return 0
f:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	f = aZ
	goto g
h:
	a1 = m.G0
	P = a1 - 32
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+28)) = C
	a2 = m.G0
	aj = 16
	Q = a2 - aj
	m.G0 = Q
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ak
	a3 = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	m.StepsLeft = b - 1
	a4 = Fn8587(m, a3)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + aj
	D = base.B2i32(a4 != 0)
	e = P
	goto i
j:
	if D != 0 {
		c = q
		u = C
		av = D
		goto n
	}
	a6 = m.G0
	R = a6 - 16
	m.G0 = R
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = al
	a7 = *(*int32)(unsafe.Add(a, uint32(al+8)))
	m.StepsLeft = b - 1
	am = Fn8604(m, a7)
	a = m.M
	b = m.StepsLeft
	if am != 0 {
		goto R
	}
	E = 0
S:
	m.G0 = R + 16
	if E&1 != 0 {
		goto T
	}
	m.StepsLeft = b - 1
	ba = Fn7944(m, E)
	a = m.M
	b = m.StepsLeft
	an = ba
U:
	s = e + 28
	t = an
	goto k
R:
	a8 = *(*int32)(unsafe.Add(a, uint32(am+8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8+32)))
	E = a9
	goto S
T:
	an = E<<8 | 14
	goto U
l:
	ap = 0
	bc = m.G1
	if bc == 2 {
		goto V
	}
	F = q
	S = t
	T = 1
	U = s
	V = 3378
	aq = ap
W:
	bn = m.G1
	if bn == 2 {
		goto X
	}
	ar = ap
Y:
	bu = m.G1
	if bu == 0 {
		goto Z
	}
	W = aq
aa:
	bw = m.G1
	as = 0
	if base.B2i32(bw == as)|base.B2i32(ar == as) != 0 {
		goto ab
	}
	at = F
ac:
	bz = m.G1
	if bz == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bJ = m.G1
	if bJ == 1 {
		j = q
		k = s
		l = t
		n = r
		o = 0
		goto a
	}
	X = au
	goto m
V:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 24
	bg = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	bi = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+20))
	F = bh
	S = bi
	T = bj
	U = bk
	V = bl
	aq = bm
	goto W
ae:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = W
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 24
	au = 0
	goto c
X:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ar = bt
	goto Y
Z:
	m.StepsLeft = b - 1
	bv = Fn4143(m)
	a = m.M
	b = m.StepsLeft
	W = bv
	goto aa
ab:
	m.StepsLeft = b - 1
	bx = Fn3842(m, F, S, T, U, V, W)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto ae
	}
	at = bx
	goto ac
ad:
	au = at
	goto c
o:
	Y = av
	goto p
q:
	if Y == 0 {
		goto af
	}
	aw = 1
	v = c >> (uint(aw) % 32)
	G = u >> (uint(aw) % 32)
	bN = base.B2i32(v < G)
	if v < G {
		z = c
		L = bN
		N = v
		O = G
		goto b
	}
	Z = 1
	ax = v + Z
	ay = v<<(uint(Z)%32) | Z
	w = G
	goto r
af:
	g = u
	aB = c
	aC = r
	goto x
t:
	m.StepsLeft = b - 1
	bP = Fn8776(m, x)
	a = m.M
	b = m.StepsLeft
	az = 1
	bQ = m.G1
	if bQ == az {
		j = c
		k = H
		l = x
		n = w
		o = az
		goto a
	}
	goto u
v:
	aA = x - 2
	aa = H - 1
	if w < aa {
		H = aa
		x = aA
		goto s
	}
	ab = aa
	ac = aA
	goto w
z:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	I = e + 16
	goto A
B:
	aE = 1
	m.StepsLeft = b - 1
	bV = Fn8624(m, d, 60, aE, I)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == aE {
		j = c
		k = g
		l = d
		n = I
		o = 2
		goto a
	}
	y = bV
	goto C
D:
	aF = bX
	goto E
G:
	m.StepsLeft = b - 1
	bZ = Fn8776(m, d)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		j = c
		k = g
		l = d
		n = y
		o = 3
		goto a
	}
	J = bZ
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	goto J
K:
	aG = 1
	m.StepsLeft = b - 1
	b3 = Fn8624(m, d, 45, aG, e)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == aG {
		j = c
		k = g
		l = d
		n = J
		o = 4
		goto a
	}
	ad = b3
	goto L
N:
	m.G0 = e + 32
	m.StepsLeft = b
	return z
O:
	m.StepsLeft = b - 1
	Fn3478(m, ag, af, 16850079)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		j = aH
		k = af
		l = ag
		n = aI
		o = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6069(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, X, Y, Z, aa, ab, r, ac, ad, ae, d, c, G, af, ag, ah int32
	var ai, aj, ak, al, k, am, e, an, ao, l, n, H, I, ap, J, aq int32
	var ar, as, K, s, at, L, t, N, au, O, u, av, v, o, aw, P int32
	var w, ax, f, Q, g, p, ay, R, x, az, h, S, T, U, V, aA int32
	var i, j, aB, W, aC, aD, y, z, aE, aF, A, aG, aH, aI, B, C int32
	var D, E, aJ, aK, aL, aM, aN, aO, F, aP, aQ, aR int32
	q = 0
	X = m.G1
	if X == 2 {
		goto h
	}
	d = l0
	c = l1
	G = q
i:
	af = m.G1
	if af == 2 {
		goto j
	}
	k = q
k:
	am = m.G1
	if am != 0 {
		goto l
	}
	e = base.B2i32(d == c)
m:
	an = m.G1
	ao = m.G1
	if ao != 0 {
		goto n
	}
	if e != 0 {
		U = c
		V = e
		goto o
	}
	if d == 0 {
		i = c
		j = e
		goto b
	}
	if d&3 != 0 {
		i = c
		j = e
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l&2048 != 0 {
		i = c
		j = l
		goto b
	}
	n = l
	H = base.B2i32(l&16415 != 16389)
p:
	if H != 0 {
		goto q
	}
	I = 1
r:
	if I != 0 {
		goto s
	}
	s = n
t:
	at = m.G1
	if at == 0 {
		goto u
	}
	S = c
	T = s
v:
	U = S
	V = T
o:
	aA = m.G1
	if aA == 0 {
		goto w
	}
	i = U
	j = V
b:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(k == 1) != 0 {
		goto x
	}
y:
	aD = m.G1
	if aD == 0 {
		goto z
	}
	y = i
	z = j
d:
	aE = m.G1
	if aE == 0 {
		goto A
	}
	A = d
B:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
D:
	aI = m.G1
	if aI == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 12
	ab = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(r)+8))
	d = ac
	c = ad
	G = ae
	goto i
c:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = E
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(F))) = B
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = D
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 12
	m.StepsLeft = b
	return 0
j:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	k = al
	goto k
l:
	e = G
	goto m
n:
	n = e
	H = q
	goto p
q:
	I = an
	goto r
s:
	ap = m.G1
	J = 0
	if base.B2i32(ap == J)|base.B2i32(k == J) != 0 {
		goto F
	}
G:
	ar = m.G1
	if ar != 0 {
		goto H
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	K = as
I:
	s = K
	goto t
F:
	m.StepsLeft = b - 1
	Fn7563(m, d)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		B = d
		C = c
		D = n
		E = 0
		goto c
	}
	goto G
H:
	K = n
	goto I
u:
	L = s & 31
	t = 0
	N = base.B2i32(c == t) | base.B2i32(c&3 != t)
	if N == t {
		goto J
	}
	O = 1
	u = base.I32_rotl(c, int32(31))
	if base.B2i32(uint32(u) <= 5)&(int32(base.Ui32(int32(43))>>(uint(u)%32))&O) == 0 {
		v = c&O | 20
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(u<<2)+uint32(_consts[90])))
	v = av
e:
	if v != L {
		y = c
		z = L
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if o == 0 {
		goto K
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	if aw&8220 == 0 {
		f = o
		goto f
	}
	P = o
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(P+20)))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if ax&8220 != 0 {
		P = w
		goto L
	}
	f = w
f:
	if N == 0 {
		goto M
	}
	switch c {
	case 0:
		g = 18723972
		goto a
	default:
	case 2:
		goto N
	case 6:
		goto O
	}
	if c&1 != 0 {
		goto P
	}
	Q = 18725468
Q:
	g = Q
a:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p == 0 {
		goto R
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	if ay&8220 == 0 {
		h = p
		goto g
	}
	R = p
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(R+20)))
	az = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if az&8220 != 0 {
		R = x
		goto S
	}
	h = x
g:
	if h != f {
		y = h
		z = f
		goto d
	}
	S = h
	T = f
	goto v
J:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	v = au & 31
	goto e
K:
	f = 0
	goto f
M:
	g = c + 4
	goto a
O:
	g = 18723968
	goto a
N:
	g = 18723964
	goto a
P:
	Q = 18723900
	goto Q
R:
	h = 0
	goto g
w:
	m.StepsLeft = b
	return d
x:
	m.StepsLeft = b - 1
	Fn4102(m, d)
	a = m.M
	b = m.StepsLeft
	W = 1
	aC = m.G1
	if aC == W {
		B = d
		C = i
		D = j
		E = W
		goto c
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	A = aF
	goto B
C:
	m.StepsLeft = b - 1
	Fn3992(m, A, 16797720, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		B = A
		C = y
		D = z
		E = 2
		goto c
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6212(m *base.Module, l0 int32, l1 int32) {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var o, as, at, au, av, aw, v, ax, ay, az, w, g, R, aA, aB, aC int32
	var aD, aE, aF, aG, S, aH, aI, T, U, aJ, V, W, X, Y, aK, x int32
	var Z, i, aa, aL, aM, ab, y, aN, z, b, p, q, aO, A, j, aP int32
	var B, ac, aQ, aR, C, ad, aS, aT, D, ae, aU, aV, af, r, E, F int32
	var ag, aW, aX, f, aY, c, d, aZ, G, H, a0, ah, I, a1, a2, a3 int32
	var a4, a5, k, a6, a7, a8, a9, ba, s, t, u, l, ai, bb, bc, bd int32
	var be, bf, bg, bh, J, bi, bj, aj, bk, bl, h, ak, bm, bn, al, am int32
	var bo, bp, K, bq, br, bs, L, N, O, bt, P, bu, bv, bw, an, ao int32
	var ap, aq, ar, bx, by, bz, bA, bB, bC, n, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, Q, bO, bP, bQ int32
	_ = bu
	o = 0
	as = m.G1
	if as == 2 {
		goto i
	}
	w = l0
	g = l1
	R = o
j:
	aA = m.G1
	if aA == 2 {
		goto k
	}
	S = o
l:
	aH = m.G1
	if aH == 0 {
		goto m
	}
	Z = o
	i = R
	aa = o
n:
	aL = m.G1
	if aL == 0 {
		goto o
	}
	G = w
	H = g
p:
	a0 = m.G1
	ah = 0
	if base.B2i32(a0 == ah)|base.B2i32(S == ah) != 0 {
		goto q
	}
b:
	bH = m.G1
	if bH == 0 {
		goto r
	}
s:
	m.StepsLeft = e
	return
i:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 12
	aw = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+4))
	az = *(*int32)(unsafe.Add(a, uint32(v)+8))
	w = ax
	g = ay
	R = az
	goto j
t:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 0
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = G
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = i
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 12
	m.StepsLeft = e
	return
k:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	S = aG
	goto l
m:
	aI = m.G0
	T = 16
	U = aI - T
	m.G0 = U
	aJ = m.G0
	V = *(*int32)(unsafe.Add(a, _consts[12]))
	if V != 0 {
		x = V
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aJ-T)+12)) = W
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(W+28)))
	if Y == X {
		x = X
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	x = aK
d:
	Z = base.B2i32(g == 0)
	i = U
	aa = x + 312
	goto n
o:
	if Z != 0 {
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aM&-3 == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if ab&32512 == 17920 {
		goto u
	}
	z = g
	b = ab
v:
	switch int32(uint32(b)>>8)&127 - 37 {
	case 0:
		goto w
	default:
		goto b
	case 11, 12, 13, 14, 16, 17, 18:
		c = 16882127
		d = b
		goto a
	case 15:
		goto x
	case 22, 23, 24, 25, 26, 27, 31, 32, 64, 72, 73, 74:
		goto y
	case 51, 52:
		goto z
	case 53:
		goto A
	case 54:
		goto B
	case 57:
		goto C
	case 58:
		goto D
	case 59:
		goto E
	case 60:
		goto F
	case 62:
		goto G
	}
u:
	y = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if y == 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	z = y
	b = aN
	goto v
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(w+148)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	G = d >> 15
	H = aZ
	goto p
H:
	q = 0
	aO = m.G0
	A = aO - 16
	if 174 < uint32(p) {
		goto I
	}
	j = p
J:
	if j == 0 {
		f = q
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, _consts[91]))
	if uint32(aP) <= uint32(j) {
		f = q
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[92]))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = B
	ac = B + 20
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(B+16))))
	if aQ&1 == 0 {
		goto K
	}
	C = ac
L:
	ad = int32(uint32(j) >> 9)
	aS = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(aS) <= uint32(ad) {
		r = q
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = *(*int32)(unsafe.Add(a, uint32(aT+ad<<2)))
	if D == 0 {
		r = q
		goto e
	}
	ae = D + 20
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if aU&1 != 0 {
		goto M
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = aV
N:
	r = af + j&511<<3 + 8
e:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = A + 12
	E = 0
	if r == E {
		f = E
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if F == 0 {
		f = E
		goto c
	}
	ag = F + 16
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if aW&32 == 0 {
		f = ag
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ag)))
	f = aX
c:
	if f == 0 {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	c = f
	d = aY
	goto a
G:
	c = 16939380
	d = b
	goto a
F:
	c = 16872704
	d = b
	goto a
E:
	c = 16866535
	d = b
	goto a
D:
	c = 16850099
	d = b
	goto a
C:
	c = 16863292
	d = b
	goto a
B:
	c = 16956693
	d = b
	goto a
A:
	c = 16956694
	d = b
	goto a
z:
	c = 16944371
	d = b
	goto a
y:
	c = 16851385
	d = b
	goto a
x:
	c = 16793729
	d = b
	goto a
w:
	p = *(*int32)(unsafe.Add(a, uint32(z+28)))
	switch p - 37 {
	case 0, 1, 5, 6, 8, 10, 23, 25, 57, 87, 95, 96, 97, 98, 101, 102, 103, 105:
		goto H
	default:
		goto b
	}
I:
	j = int32(uint32(p) >> 4)
	goto J
K:
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	C = aR
	goto L
M:
	af = ae
	goto N
q:
	I = 0
	a1 = m.G1
	if a1 == 2 {
		goto O
	}
	s = H
	t = G
	u = 16785395
	l = i
	ai = I
P:
	bb = m.G1
	if bb == 2 {
		goto Q
	}
	J = I
R:
	bi = m.G1
	if bi == 0 {
		goto S
	}
	h = ai
	ak = I
T:
	bm = m.G1
	if bm == 0 {
		goto U
	}
V:
	bn = m.G1
	al = 0
	if base.B2i32(bn == al)|base.B2i32(J == al) != 0 {
		goto W
	}
	K = l
X:
	bq = m.G1
	if bq == 0 {
		goto Y
	}
	L = s
	N = t
	O = u
Z:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(J == 1) != 0 {
		goto aa
	}
f:
	bw = m.G1
	if bw == 0 {
		goto ab
	}
g:
	bG = m.G1
	if bG == 1 {
		goto t
	}
	goto b
O:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 20
	a5 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	a7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+16))
	s = a6
	t = a7
	u = a8
	l = a9
	ai = ba
	goto P
h:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = ar
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = h
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 20
	goto g
Q:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	J = bh
	goto R
S:
	bj = m.G0
	aj = bj - 16
	m.G0 = aj
	m.StepsLeft = e - 1
	bk = Fn8727(m)
	a = m.M
	e = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	h = aj
	ak = base.B2i32(bl == 2)
	goto T
U:
	if ak != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l
	goto V
W:
	am = 0
	m.StepsLeft = e - 1
	bo = Fn3999(m, am, s, t, u, l)
	a = m.M
	e = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		an = s
		ao = t
		ap = u
		aq = l
		ar = am
		goto h
	}
	K = bo
	goto X
Y:
	br = *(*int32)(unsafe.Add(a, _consts[93]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
	bs = *(*int32)(unsafe.Add(a, _consts[94]))
	L = bs
	N = h + 12
	O = br
	goto Z
aa:
	P = 1
	m.StepsLeft = e - 1
	bu = Fn8711(m, O, L, P, N)
	a = m.M
	e = m.StepsLeft
	bv = m.G1
	if bv == P {
		an = L
		ao = N
		ap = O
		aq = K
		ar = P
		goto h
	}
	goto f
ab:
	m.G0 = h + 16
	goto g
r:
	m.G0 = i + 16
	goto s
}
func Fn6218(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, b4, b5, b6, b7, b8, p, b9, ca, cb, cc, cd, ce, cf, g, o int32
	var q, aV, E, aj, aW, cg, ch, ci, cj, ck, cl, cm, x, cn, aX, ak int32
	var c, F, co, aY, s, cp, cq, cr, cs, ct, h, cu, cv, cw, cx, cy int32
	var cz, cA, cB, cC, d, y, al, G, am, aZ, a0, a1, an, cD, cE, cF int32
	var cG, cH, cI, cJ, ao, cK, cL, a2, cM, cN, cO, a3, a4, cP, cQ, H int32
	var I, ap, aq, cR, a5, cS, cT, a6, cU, a7, cV, cW, a8, cX, cY, cZ int32
	var J, ar, as, at, c0, c1, a9, c2, ba, c3, bb, bc, bd, be, bf, c4 int32
	var c5, c6, c7, c8, c9, i, da, db, dc, dd, de, bg, df, K, L, dg int32
	var dh, di, N, O, dj, bh, dk, au, bi, dl, dm, av, dn, bj, bk, bl int32
	var aw, t, ax, z, bm, ay, bn, bo, P, Q, bp, bq, do, A, br, bs int32
	var bt, B, az, R, S, dp, dq, T, U, dr, u, ds, dt, du, dv, dw int32
	var j, dx, dy, dz, dA, dB, dC, dD, dE, dF, e, C, aA, V, aB, bu int32
	var bv, bw, aC, dG, dH, dI, dJ, dK, dL, dM, aD, dN, dO, bx, dP, dQ int32
	var dR, by, bz, dS, dT, W, X, aE, aF, dU, bA, dV, dW, bB, dX, bC int32
	var dY, dZ, bD, d0, d1, d2, Y, aG, aH, aI, d3, d4, bE, d5, bF, d6 int32
	var bG, bH, bI, bJ, bK, d7, d8, d9, ea, eb, ec, k, ed, ee, ef, eg int32
	var eh, aJ, aK, ei, aL, ej, v, ek, el, em, en, eo, l, ep, eq, er int32
	var es, et, eu, ev, ew, ex, f, D, aM, Z, aN, bL, bM, bN, aO, ey int32
	var ez, eA, eB, eC, eD, eE, aP, eF, eG, bO, eH, eI, eJ, bP, bQ, eK int32
	var eL, aa, ab, aQ, aR, eM, bR, eN, eO, bS, eP, bT, eQ, eR, bU, eS int32
	var eT, eU, ac, aS, aT, aU, eV, eW, bV, eX, bW, eY, bX, bY, bZ, b0 int32
	var b1, eZ, e0, e1, e2, e3, e4, n, e5, e6, e7, e8, e9, ad, ae, af int32
	var ag, ah, ai, fa, fb, fc, fd, fe, ff, r, fg, fh, fi int32
	var b2, b3 int64
	w = 0
	b4 = m.G1
	if b4 == 2 {
		goto j
	}
	g = l0
	o = l1
	q = l2
	aV = w
	E = w
	aj = w
	aW = w
k:
	cg = m.G1
	if cg == 2 {
		goto l
	}
	x = w
m:
	cn = m.G1
	if cn == 0 {
		goto n
	}
	c = aV
	F = aW
o:
	co = m.G1
	aY = 0
	if base.B2i32(co == aY)|base.B2i32(x == aY) != 0 {
		goto p
	}
q:
	de = m.G1
	if de == 0 {
		goto r
	}
	K = aj
	L = F
s:
	dg = m.G1
	if dg == 0 {
		goto t
	}
	N = E
	O = K
u:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(x == 1) != 0 {
		goto v
	}
w:
	au = N
	bi = O
x:
	dl = m.G1
	if dl == 0 {
		goto y
	}
	av = o
z:
	dn = m.G1
	if dn == 0 {
		goto A
	}
	B = av
	az = q
	R = bi
	S = L
B:
	dp = m.G1
	if dp == 0 {
		goto C
	}
	T = B
	U = az
D:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(x == 2) != 0 {
		goto E
	}
F:
	eh = m.G1
	if eh == 0 {
		goto a
	}
	aJ = T
	aK = U
G:
	ei = m.G1
	if ei == 0 {
		goto H
	}
	aL = aJ
I:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(x == 3) != 0 {
		goto J
	}
a:
	e9 = m.G1
	if e9 == 0 {
		goto K
	}
L:
	m.StepsLeft = b
	return
j:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 28
	b8 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	ca = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cd = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+24))
	g = b9
	o = ca
	q = cb
	aV = cc
	E = cf
	aj = cd
	aW = ce
	goto k
b:
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = ai
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 4
	ff = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = af
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 28
	m.StepsLeft = b
	return
l:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	x = cm
	goto m
n:
	aX = m.G0
	ak = aX + -64
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+32)) = q
	c = ak
	F = aX + -32
	goto o
p:
	s = 0
	cp = m.G1
	if cp == 2 {
		goto M
	}
	d = g
	y = o
	al = 16819573
	G = F
	am = s
	aZ = s
	a0 = s
	a1 = s
	an = s
N:
	cD = m.G1
	if cD == 2 {
		goto O
	}
	ao = s
P:
	cK = m.G1
	if cK == 0 {
		goto Q
	}
	H = y
	I = aZ
	ap = a0
	aq = a1
R:
	cR = m.G1
	a5 = 0
	if base.B2i32(cR == a5)|base.B2i32(ao == a5) != 0 {
		goto S
	}
	a6 = H
T:
	cU = m.G1
	if cU == 0 {
		goto U
	}
	J = d
	ar = a6
	as = am
	at = an
V:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(ao == 1) != 0 {
		goto W
	}
	ba = J
X:
	c3 = m.G1
	if c3 == 0 {
		goto Y
	}
d:
	dd = m.G1
	if dd == 1 {
		ad = o
		ae = q
		af = E
		ag = aj
		ah = F
		ai = 0
		goto b
	}
	goto q
M:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 36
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
	cC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = cu
	y = cC
	al = cv
	G = cw
	am = cx
	aZ = cy
	a0 = cz
	a1 = cA
	an = cB
	goto N
e:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = bf
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aq
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = be
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 36
	goto d
O:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	ao = cJ
	goto P
Q:
	cL = m.G0
	a2 = cL - 16
	m.G0 = a2
	if y != 0 {
		goto Z
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d+40)))
	cO = *(*int32)(unsafe.Add(a, uint32(d+36)))
	a3 = cN - cO
	a4 = d + 144
aa:
	cP = *(*int32)(unsafe.Add(a, uint32(a4)))
	cQ = *(*int32)(unsafe.Add(a, uint32(d+180)))
	H = cQ
	I = a2
	ap = a3
	aq = cP
	goto R
Z:
	cM = *(*int32)(unsafe.Add(a, uint32(y+12)))
	a3 = cM
	a4 = y + 8
	goto aa
S:
	m.StepsLeft = b - 1
	cS = Fn5031(m, H)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		bb = d
		bc = H
		bd = am
		be = an
		bf = 0
		goto e
	}
	a6 = cS
	goto T
U:
	a7 = d + 240
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	cW = cV | 4096
	*(*uint16)(unsafe.Add(a, uint32(a7))) = uint16(cW)
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = G
	a8 = d + 260
	cX = *(*int32)(unsafe.Add(a, uint32(a8)))
	cY = *(*int32)(unsafe.Add(a, uint32(d+152)))
	cZ = *(*int32)(unsafe.Add(a, uint32(d+156)))
	J = cZ
	ar = a8
	as = cX
	at = cY
	goto V
W:
	m.StepsLeft = b - 1
	c1 = Fn3991(m, as, at, aq, ap, J, al, G)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	c2 = m.G1
	if c2 == a9 {
		bb = J
		bc = ar
		bd = as
		be = at
		bf = a9
		goto e
	}
	ba = c1
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(ar))) = ba
	m.G0 = I + 16
	goto d
r:
	bg = *(*int32)(unsafe.Add(a, uint32(g+144)))
	df = *(*int32)(unsafe.Add(a, uint32(o)))
	K = base.B2i32(bg != df)
	L = bg
	goto s
t:
	if K != 0 {
		au = E
		bi = K
		goto x
	}
	dh = *(*int32)(unsafe.Add(a, uint32(g+260)))
	di = *(*int32)(unsafe.Add(a, uint32(g+28)))
	N = di
	O = dh
	goto u
v:
	m.StepsLeft = b - 1
	Fn6333(m, o, O, o, L, N)
	a = m.M
	b = m.StepsLeft
	bh = 1
	dk = m.G1
	if dk == bh {
		ad = o
		ae = q
		af = N
		ag = O
		ah = L
		ai = bh
		goto b
	}
	goto w
y:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(g+240))))
	av = base.B2i32(dm&64 == 0)
	goto z
A:
	if av != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g+160)))
	if bj == 0 {
		goto a
	}
	bk = 18063520
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bl == 0 {
		goto ab
	}
	aw = q + 1
	t = bk
	ax = 36
	z = bl
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if z != bm {
		P = t
		Q = z
		goto c
	}
	if bm == 0 {
		P = t
		Q = z
		goto c
	}
	if ax == 0 {
		P = t
		Q = z
		goto c
	}
	ay = 1
	bn = t + ay
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bo != 0 {
		aw = aw + ay
		t = bn
		ax = ax - ay
		z = bo
		goto ac
	}
	P = bn
	Q = 0
c:
	bp = P
	bq = Q
ad:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if bq-do != 0 {
		goto a
	}
	A = bj
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = *(*int32)(unsafe.Add(a, uint32(A+24)))
	if br != 0 {
		goto af
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A+20)))
	if bs != 0 {
		A = bs
		goto ae
	}
	goto a
ab:
	bp = bk
	bq = 0
	goto ad
af:
	bt = *(*int32)(unsafe.Add(a, uint32(A+40)))
	B = A
	az = br
	R = base.B2i32(bt == 0)
	S = bt
	goto B
C:
	if R != 0 {
		aJ = B
		aK = az
		goto G
	}
	b2 = *(*int64)(unsafe.Add(a, uint32(B+44)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = b2
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b2
	dq = *(*int32)(unsafe.Add(a, uint32(B+52)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dq
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	T = c + 48
	U = c + 16
	goto D
E:
	u = 0
	ds = m.G1
	if ds == 2 {
		goto ag
	}
	e = g
	C = T
	aA = 16802867
	V = U
	aB = u
	bu = u
	bv = u
	bw = u
	aC = u
ah:
	dG = m.G1
	if dG == 2 {
		goto ai
	}
	aD = u
aj:
	dN = m.G1
	if dN == 0 {
		goto ak
	}
	W = C
	X = bu
	aE = bv
	aF = bw
al:
	dU = m.G1
	bA = 0
	if base.B2i32(dU == bA)|base.B2i32(aD == bA) != 0 {
		goto am
	}
	bB = W
an:
	dX = m.G1
	if dX == 0 {
		goto ao
	}
	Y = e
	aG = bB
	aH = aB
	aI = aC
ap:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(aD == 1) != 0 {
		goto aq
	}
	bF = Y
ar:
	d6 = m.G1
	if d6 == 0 {
		goto as
	}
f:
	eg = m.G1
	if eg == 1 {
		ad = T
		ae = U
		af = au
		ag = R
		ah = S
		ai = 2
		goto b
	}
	goto F
ag:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 36
	dw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(j)))
	dy = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dC = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dD = *(*int32)(unsafe.Add(a, uint32(j)+28))
	dE = *(*int32)(unsafe.Add(a, uint32(j)+32))
	dF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = dx
	C = dF
	aA = dy
	V = dz
	aB = dA
	bu = dB
	bv = dC
	bw = dD
	aC = dE
	goto ah
g:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = bK
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bI
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = bJ
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 36
	goto f
ai:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	aD = dM
	goto aj
ak:
	dO = m.G0
	bx = dO - 16
	m.G0 = bx
	if C != 0 {
		goto at
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(e+40)))
	dR = *(*int32)(unsafe.Add(a, uint32(e+36)))
	by = dQ - dR
	bz = e + 144
au:
	dS = *(*int32)(unsafe.Add(a, uint32(bz)))
	dT = *(*int32)(unsafe.Add(a, uint32(e+180)))
	W = dT
	X = bx
	aE = by
	aF = dS
	goto al
at:
	dP = *(*int32)(unsafe.Add(a, uint32(C+12)))
	by = dP
	bz = C + 8
	goto au
am:
	m.StepsLeft = b - 1
	dV = Fn5031(m, W)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		bG = e
		bH = W
		bI = aB
		bJ = aC
		bK = 0
		goto g
	}
	bB = dV
	goto an
ao:
	bC = e + 240
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(bC))))
	dZ = dY | 4096
	*(*uint16)(unsafe.Add(a, uint32(bC))) = uint16(dZ)
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = V
	bD = e + 260
	d0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	d1 = *(*int32)(unsafe.Add(a, uint32(e+152)))
	d2 = *(*int32)(unsafe.Add(a, uint32(e+156)))
	Y = d2
	aG = bD
	aH = d0
	aI = d1
	goto ap
aq:
	m.StepsLeft = b - 1
	d4 = Fn3991(m, aH, aI, aF, aE, Y, aA, V)
	a = m.M
	b = m.StepsLeft
	bE = 1
	d5 = m.G1
	if d5 == bE {
		bG = Y
		bH = aG
		bI = aH
		bJ = aI
		bK = bE
		goto g
	}
	bF = d4
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(aG))) = bF
	m.G0 = X + 16
	goto f
H:
	b3 = *(*int64)(unsafe.Add(a, uint32(aJ+28)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = b3
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = b3
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	aL = c + 48
	goto I
J:
	v = 0
	ek = m.G1
	if ek == 2 {
		goto av
	}
	f = g
	D = aL
	aM = 16879676
	Z = c
	aN = v
	bL = v
	bM = v
	bN = v
	aO = v
aw:
	ey = m.G1
	if ey == 2 {
		goto ax
	}
	aP = v
ay:
	eF = m.G1
	if eF == 0 {
		goto az
	}
	aa = D
	ab = bL
	aQ = bM
	aR = bN
aA:
	eM = m.G1
	bR = 0
	if base.B2i32(eM == bR)|base.B2i32(aP == bR) != 0 {
		goto aB
	}
	bS = aa
aC:
	eP = m.G1
	if eP == 0 {
		goto aD
	}
	ac = f
	aS = bS
	aT = aN
	aU = aO
aE:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(aP == 1) != 0 {
		goto aF
	}
	bW = ac
aG:
	eY = m.G1
	if eY == 0 {
		goto aH
	}
h:
	e8 = m.G1
	if e8 == 1 {
		ad = aL
		ae = aK
		af = au
		ag = R
		ah = S
		ai = 3
		goto b
	}
	goto a
av:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 36
	eo = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(l)))
	eq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	er = *(*int32)(unsafe.Add(a, uint32(l)+12))
	es = *(*int32)(unsafe.Add(a, uint32(l)+16))
	et = *(*int32)(unsafe.Add(a, uint32(l)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(l)+24))
	ev = *(*int32)(unsafe.Add(a, uint32(l)+28))
	ew = *(*int32)(unsafe.Add(a, uint32(l)+32))
	ex = *(*int32)(unsafe.Add(a, uint32(l)+4))
	f = ep
	D = ex
	aM = eq
	Z = er
	aN = es
	bL = et
	bM = eu
	bN = ev
	aO = ew
	goto aw
i:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = b1
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bX
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bZ
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = aQ
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = aR
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = b0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 36
	goto h
ax:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	aP = eE
	goto ay
az:
	eG = m.G0
	bO = eG - 16
	m.G0 = bO
	if D != 0 {
		goto aI
	}
	eI = *(*int32)(unsafe.Add(a, uint32(f+40)))
	eJ = *(*int32)(unsafe.Add(a, uint32(f+36)))
	bP = eI - eJ
	bQ = f + 144
aJ:
	eK = *(*int32)(unsafe.Add(a, uint32(bQ)))
	eL = *(*int32)(unsafe.Add(a, uint32(f+180)))
	aa = eL
	ab = bO
	aQ = bP
	aR = eK
	goto aA
aI:
	eH = *(*int32)(unsafe.Add(a, uint32(D+12)))
	bP = eH
	bQ = D + 8
	goto aJ
aB:
	m.StepsLeft = b - 1
	eN = Fn5031(m, aa)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		bX = f
		bY = aa
		bZ = aN
		b0 = aO
		b1 = 0
		goto i
	}
	bS = eN
	goto aC
aD:
	bT = f + 240
	eQ = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	eR = eQ | 4096
	*(*uint16)(unsafe.Add(a, uint32(bT))) = uint16(eR)
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Z
	bU = f + 260
	eS = *(*int32)(unsafe.Add(a, uint32(bU)))
	eT = *(*int32)(unsafe.Add(a, uint32(f+152)))
	eU = *(*int32)(unsafe.Add(a, uint32(f+156)))
	ac = eU
	aS = bU
	aT = eS
	aU = eT
	goto aE
aF:
	m.StepsLeft = b - 1
	eW = Fn3991(m, aT, aU, aR, aQ, ac, aM, Z)
	a = m.M
	b = m.StepsLeft
	bV = 1
	eX = m.G1
	if eX == bV {
		bX = ac
		bY = aS
		bZ = aT
		b0 = aU
		b1 = bV
		goto i
	}
	bW = eW
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(aS))) = bW
	m.G0 = ab + 16
	goto h
K:
	m.G0 = c - -64
	goto L
}
func Fn6412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, Z, aa, ab, ac, ad, e, ae, af, ag, ah, ai, aj, h, i, j int32
	var k, J, K, ak, al, am, an, ao, ap, aq, n, ar, as, L, l, c int32
	var at, o, au, d, av, aw, ax, ay, az, aA, N, aB, aC, t, aD, O int32
	var aE, u, aF, P, v, p, aG, Q, aH, aI, aJ, aK, aL, w, aM, aN int32
	var aO, x, y, z, aP, aQ, aR, aS, aT, aU, aV, R, aW, q, aX, S int32
	var aY, aZ, T, a0, a1, a2, a3, a4, a5, a6, A, a7, a8, a9, U, ba int32
	var f, bb, bc, B, bd, be, V, C, bf, bg, r, bh, W, bi, bj, X int32
	var Y, bk, bl, D, E, bm, bn, bo, F, G, H, I, bp, bq, br, bs int32
	var bt, bu, g, bv, bw, bx int32
	s = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	h = l0
	i = l1
	j = l2
	k = l3
	J = s
	K = s
e:
	ak = m.G1
	if ak == 2 {
		goto f
	}
	n = s
g:
	ar = m.G1
	if ar == 0 {
		goto h
	}
	l = J
	c = K
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	p = l
k:
	aG = m.G1
	Q = 0
	if base.B2i32(aG == Q)|base.B2i32(n == Q) != 0 {
		goto l
	}
	f = p
m:
	bb = m.G1
	if bb == 0 {
		goto n
	}
	C = f
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	r = h
q:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(n == 1) != 0 {
		goto r
	}
s:
	bj = m.G1
	if bj == 0 {
		goto t
	}
	X = r
	Y = C
u:
	bk = m.G1
	if bk == 0 {
		goto v
	}
	D = X
	E = i
w:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(n == 2) != 0 {
		goto x
	}
y:
	bo = m.G1
	if bo == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 24
	ad = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = ae
	i = aj
	j = af
	k = ag
	J = ah
	K = ai
	goto e
a:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = I
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 24
	m.StepsLeft = b
	return 0
f:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 4
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	n = aq
	goto g
h:
	as = m.G0
	L = as - 32
	m.G0 = L
	l = base.B2i32(uint32(j-65536) <= 4294901758)
	c = L
	goto i
j:
	if l != 0 {
		C = l
		goto o
	}
	if uint32(k-65536) <= 4294901758 {
		X = h
		Y = l
		goto u
	}
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	au = *(*int32)(unsafe.Add(a, uint32(o+8)))
	d = au
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if av != 0 {
		goto B
	}
C:
	ax = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay&2147418113 == 1717960705 {
		goto D
	}
	N = d + 28
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	aC = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if uint32(N) < uint32(aB+aC<<2) {
		d = N
		goto A
	}
	v = 0
b:
	p = v
	goto k
E:
	t = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aD&2 == 0 {
		goto F
	}
	P = t
G:
	v = P
	goto b
B:
	aw = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if aw != 0 {
		goto E
	}
	goto C
D:
	az = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+4)))
	v = aA
	goto b
F:
	O = t
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = *(*int32)(unsafe.Add(a, uint32(O-4)))
	u = aE & -4
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aF&2 == 0 {
		O = u
		goto H
	}
	P = u
	goto G
l:
	aH = m.G1
	if aH == 2 {
		goto I
	}
	x = 4
	y = p
	z = 20
J:
	aP = m.G1
	if aP == 2 {
		goto K
	}
	R = 0
L:
	aW = m.G1
	if aW == 0 {
		goto M
	}
	q = x
N:
	aX = m.G1
	S = 0
	if base.B2i32(aX == S)|base.B2i32(R == S) != 0 {
		goto O
	}
	T = q
P:
	a0 = m.G1
	if a0 == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ba = m.G1
	if ba == 1 {
		F = h
		G = i
		H = p
		I = 0
		goto a
	}
	f = U
	goto m
I:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 12
	aL = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	aN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(w)+8))
	x = aM
	y = aN
	z = aO
	goto J
R:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = z
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 12
	U = 0
	goto c
K:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	R = aV
	goto L
M:
	q = x<<12 | 0 | 26
	goto N
O:
	m.StepsLeft = b - 1
	aY = Fn4462(m, y, q, z)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto R
	}
	T = aY
	goto P
Q:
	U = T
	goto c
n:
	bc = m.G0
	B = bc - 16
	m.G0 = B
	bd = *(*int32)(unsafe.Add(a, _consts[12]))
	if bd == 0 {
		goto S
	}
T:
	m.G0 = B + 16
	V = 16
	*(*int32)(unsafe.Add(a, uint32(f+V))) = j&65535 | k<<(uint(V)%32)
	*(*int32)(unsafe.Add(a, uint32(f+12))) = i
	*(*int32)(unsafe.Add(a, uint32(f+8))) = h
	m.G0 = c + 32
	m.StepsLeft = b
	return f
S:
	be = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = be
	goto T
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	bg = *(*int32)(unsafe.Add(a, _consts[88]))
	r = bg
	goto q
r:
	m.StepsLeft = b - 1
	Fn3992(m, r, 16906850, c)
	a = m.M
	b = m.StepsLeft
	W = 1
	bi = m.G1
	if bi == W {
		F = r
		G = i
		H = C
		I = W
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
	bl = *(*int32)(unsafe.Add(a, _consts[88]))
	D = bl
	E = c + 16
	goto w
x:
	m.StepsLeft = b - 1
	Fn3992(m, D, 16906809, E)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		F = D
		G = E
		H = Y
		I = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6607(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, a9, ba, bb, bc, bd, e, be, bf, bg, bh, bi, bj, bk, d, i int32
	var aA, aB, R, S, aC, bl, bm, bn, bo, bp, bq, br, j, bs, bt, aD int32
	var aE, w, b, T, bu, U, bv, V, x, k, l, bw, y, bx, aF, aG int32
	var by, bz, bA, bB, bC, z, bD, bE, bF, bG, W, X, p, aH, bH, bI int32
	var bJ, bK, bL, bM, bN, aI, bO, bP, Y, Z, bQ, aJ, bR, bS, aK, bT int32
	var bU, bV, bW, bX, bY, bZ, A, b0, b1, b2, aL, b3, aa, b4, ab, b5 int32
	var B, b6, aM, b7, b8, b9, ca, cb, C, cc, cd, ce, cf, ac, ad, q int32
	var aN, cg, ch, ci, cj, ck, cl, cm, aO, cn, co, ae, af, cp, aP, cq int32
	var cr, aQ, cs, ct, cu, cv, cw, cx, cy, D, cz, cA, cB, aR, aS, cC int32
	var aT, ag, ah, E, cD, aU, f, F, cE, cF, ai, n, o, cG, G, cH int32
	var aV, cI, cJ, cK, cL, cM, H, cN, cO, cP, cQ, aj, ak, r, aW, cR int32
	var cS, cT, cU, cV, cW, cX, aX, cY, cZ, al, am, c0, aY, c1, c2, aZ int32
	var c3, c4, c5, c6, c7, c8, c9, I, da, db, dc, a0, dd, an, de, ao int32
	var df, J, dg, a1, dh, di, dj, dk, dl, K, dm, dn, do, dp, ap, aq int32
	var L, a2, dq, dr, ds, dt, du, dv, dw, a3, dx, dy, ar, as, dz, a4 int32
	var dA, dB, dC, dD, dE, dF, dG, dH, dI, N, dJ, dK, dL, dM, at, au int32
	var av, dN, dO, a5, dP, dQ, dR, dS, dT, O, dU, dV, dW, dX, aw, ax int32
	var P, a6, dY, dZ, d0, d1, d2, d3, d4, a7, d5, d6, ay, az, d7, a8 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, Q, eh, ei, ej, ek, el, s int32
	var t, u, v, em, en, eo, ep, eq, er, g, es, et, eu int32
	_, _ = dA, d8
	h = 0
	a9 = m.G1
	if a9 == 2 {
		goto j
	}
	d = l0
	i = l1
	aA = h
	aB = h
	R = h
	S = h
	aC = h
k:
	bl = m.G1
	if bl == 2 {
		goto l
	}
	j = h
m:
	bs = m.G1
	if bs == 0 {
		goto n
	}
	w = aA
	b = aB
	T = aC
o:
	bu = m.G1
	if bu == 0 {
		goto p
	}
	x = w
	k = R
	l = S
q:
	bw = m.G1
	if bw == 0 {
		goto r
	}
	y = x
s:
	bx = m.G1
	aF = 0
	if base.B2i32(bx == aF)|base.B2i32(j == aF) != 0 {
		goto t
	}
	aa = y
u:
	b4 = m.G1
	if b4 == 0 {
		ag = aa
		ah = k
		E = l
		goto b
	}
	ab = aa
v:
	b5 = m.G1
	if b5 == 0 {
		goto w
	}
	B = ab
x:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
	aT = B
z:
	ag = aT
	ah = k
	E = l
b:
	cD = m.G1
	if cD == 0 {
		goto A
	}
	f = ag
	F = ah
B:
	cE = m.G1
	if cE == 0 {
		goto C
	}
	n = F
	o = E
D:
	cG = m.G1
	if cG == 0 {
		goto E
	}
	G = f
F:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	an = G
H:
	de = m.G1
	if de == 0 {
		at = an
		au = n
		av = o
		goto c
	}
	ao = an
I:
	df = m.G1
	if df == 0 {
		goto J
	}
	J = ao
K:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(j == 3) != 0 {
		goto L
	}
M:
	at = J
	au = n
	av = o
c:
	dN = m.G1
	if dN == 0 {
		goto N
	}
O:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(j == 4) != 0 {
		goto P
	}
d:
	el = m.G1
	if el == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 28
	bd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = be
	i = bk
	aA = bf
	aB = bg
	R = bh
	S = bi
	aC = bj
	goto k
a:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = v
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = T
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 28
	m.StepsLeft = c
	return 0
l:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	j = br
	goto m
n:
	bt = m.G0
	aD = bt - 80
	m.G0 = aD
	aE = i & 255
	w = base.B2i32(aE != 127)
	b = aD
	T = aE
	goto o
p:
	if w != 0 {
		ag = w
		ah = R
		E = S
		goto b
	}
	U = int32(uint32(i)>>8) & 255
	if uint32(U) <= 31 {
		goto R
	}
	V = 0
S:
	x = U
	k = V
	l = base.B2i32(V == 0)
	goto q
R:
	bv = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[95])))
	V = bv
	goto S
r:
	if l != 0 {
		ab = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	y = b - -64
	goto s
t:
	aG = 0
	by = m.G1
	if by == 2 {
		goto T
	}
	W = d
	X = 16968923
	p = y
	aH = aG
U:
	bH = m.G1
	if bH == 2 {
		goto V
	}
	aI = aG
W:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	Z = aH
Y:
	bQ = m.G1
	aJ = 0
	if base.B2i32(bQ == aJ)|base.B2i32(aI == aJ) != 0 {
		goto Z
	}
	aK = p
aa:
	bT = m.G1
	if bT == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b3 = m.G1
	if b3 == 1 {
		s = y
		t = k
		u = l
		v = 0
		goto a
	}
	aa = aL
	goto u
T:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(z)))
	bE = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(z)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(z)+12))
	W = bD
	X = bE
	p = bF
	aH = bG
	goto U
ac:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = 0
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(A))) = W
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = Z
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 16
	aL = 0
	goto e
V:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aI = bN
	goto W
X:
	bP = m.G0
	Y = bP - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = p
	Z = Y
	goto Y
Z:
	m.StepsLeft = c - 1
	bR = Fn7439(m, W, X, p)
	a = m.M
	c = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto ac
	}
	aK = bR
	goto aa
ab:
	m.G0 = Z + 16
	aL = aK
	goto e
w:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ab
	B = b + 48
	goto x
y:
	aM = 0
	b7 = m.G1
	if b7 == 2 {
		goto ad
	}
	ac = d
	ad = 16905416
	q = B
	aN = aM
ae:
	cg = m.G1
	if cg == 2 {
		goto af
	}
	aO = aM
ag:
	cn = m.G1
	if cn == 0 {
		goto ah
	}
	af = aN
ai:
	cp = m.G1
	aP = 0
	if base.B2i32(cp == aP)|base.B2i32(aO == aP) != 0 {
		goto aj
	}
	aQ = q
ak:
	cs = m.G1
	if cs == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = 1
	cC = m.G1
	if cC == aS {
		s = B
		t = k
		u = l
		v = aS
		goto a
	}
	aT = aR
	goto z
ad:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 16
	cb = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = *(*int32)(unsafe.Add(a, uint32(C)))
	cd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(C)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ac = cc
	ad = cd
	q = ce
	aN = cf
	goto ae
am:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ac
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = af
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 16
	aR = 0
	goto f
af:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aO = cm
	goto ag
ah:
	co = m.G0
	ae = co - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = q
	af = ae
	goto ai
aj:
	m.StepsLeft = c - 1
	cq = Fn7439(m, ac, ad, q)
	a = m.M
	c = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto am
	}
	aQ = cq
	goto ak
al:
	m.G0 = af + 16
	aR = aQ
	goto f
A:
	aU = i & 127
	f = aU
	F = base.B2i32(125 < uint32(aU-1))
	goto B
C:
	if F != 0 {
		at = f
		au = F
		av = E
		goto c
	}
	if uint32(f) <= 31 {
		goto an
	}
	ai = 0
ao:
	n = ai
	o = base.B2i32(ai == 0)
	goto D
an:
	cF = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[95])))
	ai = cF
	goto ao
E:
	if o != 0 {
		ao = f
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	G = b + 32
	goto F
G:
	aV = 0
	cI = m.G1
	if cI == 2 {
		goto ap
	}
	aj = d
	ak = 16968931
	r = G
	aW = aV
aq:
	cR = m.G1
	if cR == 2 {
		goto ar
	}
	aX = aV
as:
	cY = m.G1
	if cY == 0 {
		goto at
	}
	am = aW
au:
	c0 = m.G1
	aY = 0
	if base.B2i32(c0 == aY)|base.B2i32(aX == aY) != 0 {
		goto av
	}
	aZ = r
aw:
	c3 = m.G1
	if c3 == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dd = m.G1
	if dd == 1 {
		s = G
		t = n
		u = o
		v = 2
		goto a
	}
	an = a0
	goto H
ap:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 16
	cM = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(H)))
	cO = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	aj = cN
	ak = cO
	r = cP
	aW = cQ
	goto aq
ay:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = 0
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aj
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = am
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	a0 = 0
	goto g
ar:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	aX = cX
	goto as
at:
	cZ = m.G0
	al = cZ - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = r
	am = al
	goto au
av:
	m.StepsLeft = c - 1
	c1 = Fn7439(m, aj, ak, r)
	a = m.M
	c = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		goto ay
	}
	aZ = c1
	goto aw
ax:
	m.G0 = am + 16
	a0 = aZ
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ao
	J = b + 16
	goto K
L:
	a1 = 0
	dh = m.G1
	if dh == 2 {
		goto az
	}
	ap = d
	aq = 16905424
	L = J
	a2 = a1
aA:
	dq = m.G1
	if dq == 2 {
		goto aB
	}
	a3 = a1
aC:
	dx = m.G1
	if dx == 0 {
		goto aD
	}
	as = a2
aE:
	dz = m.G1
	a4 = 0
	if base.B2i32(dz == a4)|base.B2i32(a3 == a4) != 0 {
		goto aF
	}
aG:
	dC = m.G1
	if dC == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dM = m.G1
	if dM == 1 {
		s = J
		t = n
		u = o
		v = 3
		goto a
	}
	goto M
az:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 16
	dl = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(K)))
	dn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	do = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ap = dm
	aq = dn
	L = do
	a2 = dp
	goto aA
aI:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = 0
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ap
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = as
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 16
	goto h
aB:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	a3 = dw
	goto aC
aD:
	dy = m.G0
	ar = dy - 16
	m.G0 = ar
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = L
	as = ar
	goto aE
aF:
	m.StepsLeft = c - 1
	dA = Fn7439(m, ap, aq, L)
	a = m.M
	c = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		goto aI
	}
	goto aG
aH:
	m.G0 = as + 16
	goto h
N:
	if T != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(i)>>8) & 255
	goto O
P:
	a5 = 0
	dP = m.G1
	if dP == 2 {
		goto aJ
	}
	aw = d
	ax = 16905132
	P = b
	a6 = a5
aK:
	dY = m.G1
	if dY == 2 {
		goto aL
	}
	a7 = a5
aM:
	d5 = m.G1
	if d5 == 0 {
		goto aN
	}
	az = a6
aO:
	d7 = m.G1
	a8 = 0
	if base.B2i32(d7 == a8)|base.B2i32(a7 == a8) != 0 {
		goto aP
	}
aQ:
	ea = m.G1
	if ea == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ek = m.G1
	if ek == 1 {
		s = at
		t = au
		u = av
		v = 4
		goto a
	}
	goto d
aJ:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 16
	dT = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(dT)))
	dU = *(*int32)(unsafe.Add(a, uint32(O)))
	dV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(O)+12))
	aw = dU
	ax = dV
	P = dW
	a6 = dX
	goto aK
aS:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = 0
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = az
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 16
	goto i
aL:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	a7 = d4
	goto aM
aN:
	d6 = m.G0
	ay = d6 - 16
	m.G0 = ay
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = P
	az = ay
	goto aO
aP:
	m.StepsLeft = c - 1
	d8 = Fn7439(m, aw, ax, P)
	a = m.M
	c = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		goto aS
	}
	goto aQ
aR:
	m.G0 = az + 16
	goto i
Q:
	m.G0 = b + 80
	m.StepsLeft = c
	return d
}
func Fn6838(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, a5, a6, a7, a8, a9, l, ba, bb, bc, bd, be, bf, c, au, x int32
	var av, aw, ax, bg, bh, bi, bj, bk, bl, bm, g, bn, bo, ay, bp, bq int32
	var W, br, az, d, e, n, y, bs, bt, bu, C, o, bv, aA, bw, bx int32
	var X, by, p, bz, aB, Y, Z, aa, D, bA, bB, aC, bC, ab, bD, aD int32
	var E, bE, aE, ac, bF, F, bG, bH, bI, bJ, bK, G, bL, bM, bN, aF int32
	var aG, aH, bO, bP, bQ, bR, bS, bT, bU, ad, bV, bW, ae, aI, bX, H int32
	var I, af, bY, aJ, bZ, b0, f, b1, ag, b2, b3, b4, aK, b5, b6, aL int32
	var aM, aN, b7, b8, b9, ca, cb, cc, J, cd, ce, cf, aO, cg, ah, ch int32
	var z, h, i, ci, K, cj, ai, ck, cl, cm, cn, co, L, cp, cq, cr int32
	var cs, aj, N, aP, aQ, ct, cu, cv, cw, cx, cy, cz, aR, cA, cB, ak int32
	var aS, al, am, cC, aT, aU, cD, cE, aV, cF, cG, cH, cI, cJ, cK, cL int32
	var O, cM, cN, cO, aW, cP, P, cQ, cR, A, cS, Q, cT, cU, cV, cW int32
	var cX, R, cY, cZ, c0, c1, j, aX, aY, aZ, c2, c3, c4, c5, c6, c7 int32
	var c8, a0, c9, da, an, a1, B, db, dc, ao, S, ap, aq, dd, a2, de int32
	var df, T, dg, a3, dh, di, ar, dj, dk, dl, dm, dn, do, U, dp, dq int32
	var dr, a4, ds, as, dt, du, dv, dw, V, dx, q, r, s, t, u, v int32
	var dy, dz, dA, dB, dC, dD, w, dE, dF, dG int32
	var dH, at float64
	k = 0
	a5 = m.G1
	if a5 == 2 {
		goto m
	}
	c = l0
	au = k
	x = k
	av = k
	aw = k
	ax = k
n:
	bg = m.G1
	if bg == 2 {
		goto o
	}
	g = k
p:
	bn = m.G1
	if bn == 0 {
		goto q
	}
	d = au
	e = av
	n = aw
	y = ax
r:
	bs = m.G1
	if bs == 0 {
		goto s
	}
	C = x
	o = n
t:
	bv = m.G1
	aA = 0
	if base.B2i32(bv == aA)|base.B2i32(g == aA) != 0 {
		goto u
	}
	X = C
v:
	by = m.G1
	if by != 0 {
		goto w
	}
	p = base.B2i32(X == 0)
x:
	bz = m.G1
	if bz == 0 {
		goto y
	}
	aa = c
	D = o
z:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	ab = aa
B:
	bD = m.G1
	if bD == 0 {
		V = ab
		goto e
	}
	aD = ab
	E = D
C:
	bE = m.G1
	if bE == 0 {
		goto D
	}
	ac = aD
E:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
	ah = ac
G:
	ch = m.G1
	if ch == 0 {
		V = ah
		goto e
	}
	z = ah
	h = p
	i = E
b:
	ci = m.G1
	if ci != 0 {
		goto H
	}
	K = 2
I:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 3) != 0 {
		goto J
	}
	P = e
K:
	cQ = m.G1
	if cQ == 0 {
		goto L
	}
	A = K
M:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
	as = d
O:
	dt = m.G1
	if dt == 0 {
		goto P
	}
Q:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	dw = m.G1
	if dw == 0 {
		goto T
	}
	V = A
e:
	dx = m.G1
	if dx == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 24
	a9 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	bb = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	be = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = ba
	au = bf
	x = bc
	av = bd
	aw = bb
	ax = be
	goto n
a:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = v
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = y
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 24
	m.StepsLeft = b
	return 0
o:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	g = bm
	goto p
q:
	bo = m.G0
	ay = bo - 16
	m.G0 = ay
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if bp&4064 != 0 {
		goto V
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c+20)))
	W = bq
W:
	br = *(*int32)(unsafe.Add(a, uint32(W+4)))
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	d = az
	e = br
	n = az & 1
	y = ay
	goto r
V:
	W = c + 16
	goto W
s:
	if n == 0 {
		goto X
	}
Y:
	bu = *(*int32)(unsafe.Add(a, _consts[96]))
	C = bu
	o = 0
	goto t
X:
	if d == 0 {
		z = c
		h = x
		i = n
		goto b
	}
	if d&2 != 0 {
		z = c
		h = x
		i = n
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if bt&31 != 10 {
		z = c
		h = x
		i = n
		goto b
	}
	goto Y
u:
	m.StepsLeft = b - 1
	bw = Fn6074(m, e, C)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		q = c
		r = d
		s = C
		t = e
		u = o
		v = 0
		goto a
	}
	X = bw
	goto v
w:
	p = X
	goto x
y:
	if p != 0 {
		aD = c
		E = o
		goto C
	}
	if c == 0 {
		Y = c
		Z = o
		goto f
	}
	if c&3 != 0 {
		Y = c
		Z = o
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = aB
	Z = int32(uint32(aB) >> 31)
f:
	aa = Y
	D = Z
	goto z
A:
	m.StepsLeft = b - 1
	bB = Fn5922(m, d, e, 3, D)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bC = m.G1
	if bC == aC {
		q = aa
		r = d
		s = p
		t = e
		u = D
		v = aC
		goto a
	}
	ab = bB
	goto B
D:
	aE = base.B2i32(e != 2)
	if e != 2 {
		z = aE
		h = p
		i = E
		goto b
	}
	ac = aE
	goto E
F:
	F = 0
	bG = m.G1
	if bG == 2 {
		goto Z
	}
	at = math.Float64frombits(uint64(0x7ff0000000000000))
	aF = F
	aG = F
	aH = F
aa:
	bO = m.G1
	if bO == 2 {
		goto ab
	}
	ad = F
ac:
	bV = m.G1
	if bV == 0 {
		goto ad
	}
	H = aF
	I = aG
	af = aH
ae:
	bY = m.G1
	aJ = 0
	if base.B2i32(bY == aJ)|base.B2i32(ad == aJ) != 0 {
		goto af
	}
	f = H
ag:
	b1 = m.G1
	if b1 == 0 {
		goto ah
	}
	ag = I
ai:
	b2 = m.G1
	if b2 == 0 {
		goto aj
	}
ak:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(ad == 1) != 0 {
		goto al
	}
c:
	b6 = m.G1
	if b6 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cg = m.G1
	if cg == 1 {
		q = ac
		r = d
		s = p
		t = e
		u = E
		v = 2
		goto a
	}
	ah = aO
	goto G
Z:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 20
	bK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bK)))
	dH = *(*float64)(unsafe.Add(a, uint32(G)))
	bL = *(*int32)(unsafe.Add(a, uint32(G)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(G)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(G)+8))
	at = dH
	aF = bN
	aG = bL
	aH = bM
	goto aa
h:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = aN
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*float64)(unsafe.Add(a, uint32(J))) = at
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = af
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 20
	aO = 0
	goto g
ab:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ad = bU
	goto ac
ad:
	bW = m.G0
	ae = bW - 16
	m.G0 = ae
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aI
	bX = *(*int32)(unsafe.Add(a, _consts[44]))
	H = aI
	I = bX
	af = ae
	goto ae
af:
	m.StepsLeft = b - 1
	bZ = Fn4461(m, H, I, 4, 20)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		aL = H
		aM = I
		aN = 0
		goto h
	}
	f = bZ
	goto ag
ah:
	*(*float64)(unsafe.Add(a, uint32(f+12))) = at
	ag = base.B2i32(f == 0)
	goto ai
aj:
	if ag != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if b3&8 != 0 {
		goto c
	}
	goto ak
al:
	m.StepsLeft = b - 1
	Fn8430(m, f)
	a = m.M
	b = m.StepsLeft
	aK = 1
	b5 = m.G1
	if b5 == aK {
		aL = f
		aM = ag
		aN = aK
		goto h
	}
	goto c
am:
	m.G0 = af + 16
	aO = f
	goto g
H:
	K = z
	goto I
J:
	ai = 0
	ck = m.G1
	if ck == 2 {
		goto an
	}
	aj = d
	N = 3153
	aP = ai
	aQ = ai
ao:
	ct = m.G1
	if ct == 2 {
		goto ap
	}
	aR = ai
aq:
	cA = m.G1
	if cA == 0 {
		goto ar
	}
	al = aP
	am = aQ
as:
	cC = m.G1
	aT = 0
	if base.B2i32(cC == aT)|base.B2i32(aR == aT) != 0 {
		goto at
	}
	aV = N
au:
	cF = m.G1
	if cF == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cP = m.G1
	if cP == 1 {
		q = K
		r = d
		s = h
		t = e
		u = i
		v = 3
		goto a
	}
	P = aW
	goto K
an:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 16
	co = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(L)))
	cq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(L)+12))
	aj = cp
	N = cq
	aP = cs
	aQ = cr
	goto ao
aw:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aU
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aj
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = al
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 16
	aW = 0
	goto i
ap:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aR = cz
	goto aq
ar:
	cB = m.G0
	ak = cB - 16
	m.G0 = ak
	aS = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aS
	al = aS
	am = ak
	goto as
at:
	aU = 0
	m.StepsLeft = b - 1
	cD = Fn8634(m, al, aj, N, aU)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		goto aw
	}
	aV = cD
	goto au
av:
	m.G0 = am + 16
	aW = aV
	goto i
L:
	if P != 0 {
		V = K
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, _consts[5]))
	A = cR
	goto M
N:
	Q = 0
	cT = m.G1
	if cT == 2 {
		goto ax
	}
	j = d
	aX = Q
	aY = Q
	aZ = Q
ay:
	c2 = m.G1
	if c2 == 2 {
		goto az
	}
	a0 = Q
aA:
	c9 = m.G1
	if c9 == 0 {
		goto aB
	}
	ao = j
	S = aX
	ap = aY
	aq = aZ
aC:
	dd = m.G1
	a2 = 0
	if base.B2i32(dd == a2)|base.B2i32(a0 == a2) != 0 {
		goto aD
	}
	T = S
aE:
	dg = m.G1
	if dg == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ds = m.G1
	if ds == 1 {
		q = A
		r = d
		s = h
		t = P
		u = i
		v = 4
		goto a
	}
	as = a4
	goto O
ax:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(R)))
	cZ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	j = cY
	aX = cZ
	aY = c1
	aZ = c0
	goto ay
aG:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = 0
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(U))) = ao
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ap
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 16
	a4 = 0
	goto j
az:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	a0 = c8
	goto aA
aB:
	da = m.G0
	an = da - 16
	m.G0 = an
	if j == 0 {
		goto k
	}
	if j&3 != 0 {
		goto k
	}
	B = j + 4
d:
	db = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	dc = Fn6055(m, db)
	a = m.M
	b = m.StepsLeft
	ao = 0
	S = dc
	ap = an + 15
	aq = an
	goto aC
k:
	switch j {
	case 0:
		B = 18723972
		goto d
	default:
	case 2:
		goto aH
	case 6:
		goto aI
	}
	if j&1 != 0 {
		goto aJ
	}
	a1 = 18725468
aK:
	B = a1
	goto d
aI:
	B = 18723968
	goto d
aH:
	B = 18723964
	goto d
aJ:
	a1 = 18723900
	goto aK
aD:
	m.StepsLeft = b - 1
	de = Fn8429(m, S, ap, 4643)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		goto aG
	}
	T = de
	goto aE
aF:
	if T == 2 {
		ar = ao
		goto l
	}
	a3 = T + 16
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if dh&32 == 0 {
		ar = a3
		goto l
	}
	di = *(*int32)(unsafe.Add(a, uint32(a3)))
	ar = di
l:
	m.G0 = aq + 16
	a4 = ar
	goto j
P:
	*(*int32)(unsafe.Add(a, uint32(y))) = as
	goto Q
R:
	m.StepsLeft = b - 1
	Fn3992(m, A, 16813942, y)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		q = A
		r = as
		s = h
		t = P
		u = i
		v = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.G0 = y + 16
	m.StepsLeft = b
	return V
}
func Fn6871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, bO, bP, bQ, bR, bS, v, bT, bU, bV, bW, bX, g, j, c, aB int32
	var aC, bY, bZ, b0, b1, b2, b3, b4, h, b5, b6, aD, X, B, b7, b8 int32
	var aE, b9, Y, aF, w, ca, aG, aH, cb, cc, cd, ce, cf, aI, cg, ch int32
	var x, aJ, ci, cj, ck, cl, cm, cn, co, Z, cp, C, cq, aK, aL, aM int32
	var aN, aO, aa, D, cr, aP, cs, ct, ab, cu, E, aQ, cv, cw, aR, cx int32
	var aS, cy, aT, aU, aV, cz, cA, cB, cC, cD, cE, aW, cF, cG, cH, F int32
	var cI, G, cJ, aX, cK, cL, cM, cN, cO, aY, cP, cQ, y, aZ, cR, cS int32
	var cT, cU, cV, cW, cX, ac, cY, H, cZ, a0, a1, a2, a3, a4, ad, I int32
	var c0, a5, c1, c2, ae, c3, J, a6, c4, c5, a7, c6, a8, c7, a9, ba int32
	var bb, c8, c9, da, db, dc, dd, bc, de, df, dg, K, bd, dh, af, di int32
	var ag, k, be, dj, ah, ai, bf, dk, aj, bg, bh, dl, bi, bj, bk, ak int32
	var al, bl, dm, bm, z, r, bn, f, e, am, dn, bo, L, do, an, dp int32
	var dq, dr, ds, dt, s, du, dv, dw, dx, dy, dz, ao, N, O, P, bp int32
	var bq, dA, dB, dC, dD, dE, dF, dG, ap, dH, dI, aq, br, dJ, dK, dL int32
	var Q, R, ar, dM, bs, bt, dN, dO, i, dP, dQ, bu, S, T, as, dR int32
	var bv, bw, bx, dS, by, bz, bA, bB, dT, bC, dU, dV, bD, bE, bF, bG int32
	var dW, dX, dY, dZ, d0, d1, t, d2, d3, d4, bH, d5, d, d6, u, d7 int32
	var d8, d9, ea, U, eb, at, au, ec, ed, av, ee, V, ef, eg, eh, ei int32
	var ej, aw, ax, ay, az, ek, bI, el, em, en, eo, ep, eq, er, bJ, es int32
	var et, eu, ev, ew, ex, ey, bK, ez, eA, aA, eB, bL, bM, eC, eD, eE int32
	var eF, eG, eH, eI, bN, eJ, eK, eL, eM, eN, eO, eP, l, n, o, p int32
	var q, eQ, eR, eS, eT, eU, eV, A, eW, eX, eY int32
	W = 0
	bO = m.G1
	if bO == 2 {
		goto r
	}
	g = l0
	j = l1
	c = l2
	aB = W
	aC = W
s:
	bY = m.G1
	if bY == 2 {
		goto t
	}
	h = W
u:
	b5 = m.G1
	if b5 == 0 {
		goto v
	}
	X = aB
	B = aC
w:
	b7 = m.G1
	if b7 == 0 {
		goto x
	}
	w = X
y:
	ca = m.G1
	aG = 0
	if base.B2i32(ca == aG)|base.B2i32(h == aG) != 0 {
		goto z
	}
	G = j
A:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(h == 1) != 0 {
		goto B
	}
	af = c
C:
	di = m.G1
	if di == 0 {
		f = G
		e = af
		am = w
		goto i
	}
	ag = G
	k = af
	be = w
D:
	dj = m.G1
	if dj == 0 {
		goto E
	}
	bn = be
F:
	f = ag
	e = k
	am = bn
i:
	dn = m.G1
	if dn == 0 {
		goto G
	}
	L = am
H:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
	d = g
J:
	d6 = m.G1
	if d6 == 0 {
		goto K
	}
	u = L
L:
	d7 = m.G1
	if d7 == 0 {
		goto M
	}
N:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
f:
	ea = m.G1
	if ea == 0 {
		goto P
	}
	U = f
Q:
	eb = m.G1
	if eb == 0 {
		goto R
	}
	au = U
S:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(h == 4) != 0 {
		goto T
	}
U:
	av = au
j:
	ee = m.G1
	if ee != 0 {
		goto V
	}
	V = base.B2i32(d == 0)
W:
	ef = m.G1
	if ef == 0 {
		goto X
	}
Y:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(h == 5) != 0 {
		goto Z
	}
c:
	ej = m.G1
	if ej == 0 {
		goto aa
	}
	aw = d
	ax = V
	ay = e
	az = u
k:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(h == 6) != 0 {
		goto ab
	}
ac:
	eP = m.G1
	if eP == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 20
	bS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	bU = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = bT
	j = bX
	c = bU
	aB = bV
	aC = bW
	goto s
a:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = q
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 4
	eV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = B
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 20
	m.StepsLeft = b
	return 0
t:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	h = b4
	goto u
v:
	b6 = m.G0
	aD = b6 - 16
	m.G0 = aD
	X = base.B2i32(c&1 == 0)
	B = aD
	goto w
x:
	if X == 0 {
		goto ae
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Y = b9 & 32
	if Y != 0 {
		ag = j
		k = c
		be = Y
		goto D
	}
	aF = Y
af:
	w = aF
	goto y
ae:
	b8 = base.B2i32(c < 0)
	if c < 0 {
		aF = b8
		goto af
	}
	aE = base.B2i32(c != 1)
	if c != 1 {
		f = j
		e = c
		am = aE
		goto i
	}
	aw = g
	ax = j
	ay = c
	az = aE
	goto k
z:
	aH = 0
	cb = m.G1
	if cb == 2 {
		goto ag
	}
	x = j
	aJ = aH
ah:
	ci = m.G1
	if ci == 2 {
		goto ai
	}
	Z = aH
aj:
	cp = m.G1
	if cp != 0 {
		goto ak
	}
	C = base.B2i32(x&1 == 0)
al:
	cq = m.G1
	if cq == 0 {
		goto am
	}
	aa = x
	D = C
an:
	cr = m.G1
	aP = 0
	if base.B2i32(cr == aP)|base.B2i32(Z == aP) != 0 {
		goto ao
	}
	ab = aa
ap:
	cu = m.G1
	if cu == 0 {
		goto aq
	}
	E = ab
	aQ = D
ar:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(Z == 1) != 0 {
		goto as
	}
	aS = E
at:
	cy = m.G1
	if cy == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cI = m.G1
	if cI == 1 {
		l = g
		n = j
		o = c
		p = w
		q = 0
		goto a
	}
	G = F
	goto A
ag:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 8
	cf = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(aI)))
	ch = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	x = cg
	aJ = ch
	goto ah
l:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = aV
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aT
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 8
	F = 0
	goto d
ai:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	Z = co
	goto aj
ak:
	C = aJ
	goto al
am:
	if C != 0 {
		E = x
		aQ = C
		goto ar
	}
	aK = 0
	aL = x >> 1
	aM = aK - aL
	aN = base.B2i32(aL == -1073741824)
	if aN != aK {
		aa = aN
		D = aM
		goto an
	}
	aO = 1
	F = aM<<(uint(aO)%32) | aO
	goto d
ao:
	m.StepsLeft = b - 1
	cs = Fn3268(m, D)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		aT = aa
		aU = D
		aV = 0
		goto l
	}
	ab = cs
	goto ap
aq:
	F = ab
	goto d
as:
	m.StepsLeft = b - 1
	cw = Fn3307(m, E)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cx = m.G1
	if cx == aR {
		aT = E
		aU = aQ
		aV = aR
		goto l
	}
	aS = cw
	goto at
au:
	F = aS
	goto d
B:
	aX = 0
	cK = m.G1
	if cK == 2 {
		goto av
	}
	y = c
	aZ = aX
aw:
	cR = m.G1
	if cR == 2 {
		goto ax
	}
	ac = aX
ay:
	cY = m.G1
	if cY != 0 {
		goto az
	}
	H = base.B2i32(y&1 == 0)
aA:
	cZ = m.G1
	if cZ == 0 {
		goto aB
	}
	ad = y
	I = H
aC:
	c0 = m.G1
	a5 = 0
	if base.B2i32(c0 == a5)|base.B2i32(ac == a5) != 0 {
		goto aD
	}
	ae = ad
aE:
	c3 = m.G1
	if c3 == 0 {
		goto aF
	}
	J = ae
	a6 = I
aG:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(ac == 1) != 0 {
		goto aH
	}
	a8 = J
aI:
	c7 = m.G1
	if c7 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bd = 1
	dh = m.G1
	if dh == bd {
		l = g
		n = G
		o = c
		p = w
		q = bd
		goto a
	}
	af = K
	goto C
av:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 8
	cO = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(aY)))
	cQ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	y = cP
	aZ = cQ
	goto aw
m:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = bb
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = a9
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ba
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 8
	K = 0
	goto e
ax:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	ac = cX
	goto ay
az:
	H = aZ
	goto aA
aB:
	if H != 0 {
		J = y
		a6 = H
		goto aG
	}
	a0 = 0
	a1 = y >> 1
	a2 = a0 - a1
	a3 = base.B2i32(a1 == -1073741824)
	if a3 != a0 {
		ad = a3
		I = a2
		goto aC
	}
	a4 = 1
	K = a2<<(uint(a4)%32) | a4
	goto e
aD:
	m.StepsLeft = b - 1
	c1 = Fn3268(m, I)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		a9 = ad
		ba = I
		bb = 0
		goto m
	}
	ae = c1
	goto aE
aF:
	K = ae
	goto e
aH:
	m.StepsLeft = b - 1
	c5 = Fn3307(m, J)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	c6 = m.G1
	if c6 == a7 {
		a9 = J
		ba = a6
		bb = a7
		goto m
	}
	a8 = c5
	goto aI
aJ:
	K = a8
	goto e
E:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if ah&16384 == 0 {
		goto aK
	}
	aj = 1
	bg = ah & 16744448
	if bg == 0 {
		z = aj
		goto b
	}
	bh = k + 12
	dl = *(*int32)(unsafe.Add(a, uint32(bh)))
	if dl == 0 {
		goto aL
	}
	r = 0
g:
	if r != 0 {
		aw = g
		ax = ag
		ay = k
		az = r
		goto k
	}
	bn = r
	goto F
b:
	r = z
	goto g
n:
	z = 1
	goto b
o:
	al = ak<<2 + bk - 4
	bl = ak
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = *(*int32)(unsafe.Add(a, uint32(al)))
	if dm != 0 {
		goto aN
	}
	bm = bl - 1
	if bm != 0 {
		al = al - 4
		bl = bm
		goto aM
	}
	goto n
aL:
	if bg == 32768 {
		z = aj
		goto b
	}
	bj = int32(uint32(ah)>>15) & 511
	if bj == 0 {
		z = aj
		goto b
	}
	bk = bh
	ak = bj
	goto o
aO:
	bi = 1
	if ai != bi {
		bk = bf
		ak = ai
		goto o
	}
	z = bi
	goto b
aK:
	ai = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if ai == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+16)))
	dk = *(*int32)(unsafe.Add(a, uint32(bf)))
	if dk == 0 {
		goto aO
	}
	r = 0
	goto g
aN:
	r = 0
	goto g
G:
	bo = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = bo
	L = bo
	goto H
I:
	an = 0
	dp = m.G1
	if dp == 2 {
		goto aP
	}
	ao = L
	N = g
	O = 15
	P = 20
	bp = an
	bq = an
aQ:
	dA = m.G1
	if dA == 2 {
		goto aR
	}
	ap = an
aS:
	dH = m.G1
	if dH == 0 {
		goto aT
	}
	Q = ao
	R = bp
	ar = bq
aU:
	dM = m.G1
	bs = 0
	if base.B2i32(dM == bs)|base.B2i32(ap == bs) != 0 {
		goto aV
	}
	i = Q
aW:
	dP = m.G1
	dQ = m.G1
	if dQ != 0 {
		goto aX
	}
	bu = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if i&3 != 0 {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S&31 != 26 {
		goto h
	}
	if S&127002 == 53274 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S & -131078
	bw = S
	bx = bu
aY:
	dS = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	by = bw
	bz = bx
	bA = base.B2i32(dS&64 == 0)
aZ:
	if bA != 0 {
		goto a0
	}
	bB = 1
a1:
	if bB != 0 {
		goto a2
	}
a3:
	dV = m.G1
	if dV == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	d5 = m.G1
	if d5 == 1 {
		l = g
		n = f
		o = e
		p = L
		q = 2
		goto a
	}
	d = bH
	goto J
aP:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 24
	dt = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(s)))
	dv = *(*int32)(unsafe.Add(a, uint32(s)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(s)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(s)+20))
	dz = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ao = du
	N = dz
	O = dv
	P = dw
	bp = dx
	bq = dy
	goto aQ
q:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = bG
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bD
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bE
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ar
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 24
	bH = 0
	goto p
aR:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	ap = dG
	goto aS
aT:
	dI = m.G0
	aq = dI - 16
	m.G0 = aq
	br = 12
	dJ = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ+br)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK+328)))
	Q = dL
	R = aq
	ar = aq + br
	goto aU
aV:
	bt = 1
	m.StepsLeft = b - 1
	dN = Fn4459(m, Q, N, O, bt, P, ar)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == bt {
		bD = Q
		bE = O
		bF = P
		bG = 0
		goto q
	}
	i = dN
	goto aW
aX:
	by = O
	bz = P
	bA = N
	goto aZ
h:
	T = int32(uint32(bu-12) >> 2)
	as = 127
	dR = base.B2i32(uint32(T) < uint32(as))
	if uint32(T) < uint32(as) {
		goto a5
	}
	bv = as
a6:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = bv<<19 | 1610612736
	bw = dR
	bx = T
	goto aY
a5:
	bv = T
	goto a6
a0:
	bB = dP
	goto a1
a2:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(ap == 1) != 0 {
		goto a7
	}
a8:
	goto a3
a7:
	m.StepsLeft = b - 1
	Fn4460(m, i)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dU = m.G1
	if dU == bC {
		bD = i
		bE = by
		bF = bz
		bG = bC
		goto q
	}
	goto a8
a4:
	m.G0 = R + 16
	bH = i
	goto p
K:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = f
	u = base.B2i32(f == 0)
	goto L
M:
	if u != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	goto N
O:
	m.StepsLeft = b - 1
	Fn4466(m, d, f)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		l = d
		n = f
		o = e
		p = u
		q = 3
		goto a
	}
	goto f
P:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = e
	U = base.B2i32(e == 0)
	goto Q
R:
	if U != 0 {
		av = U
		goto j
	}
	at = e & 3
	if at != 0 {
		av = at
		goto j
	}
	au = at
	goto S
T:
	m.StepsLeft = b - 1
	Fn4466(m, d, e)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		l = d
		n = au
		o = e
		p = u
		q = 4
		goto a
	}
	goto U
V:
	V = av
	goto W
X:
	if V != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if eg&8 != 0 {
		goto c
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn8430(m, d)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		l = d
		n = V
		o = e
		p = u
		q = 5
		goto a
	}
	goto c
aa:
	m.G0 = B + 16
	m.StepsLeft = b
	return d
ab:
	bI = 0
	el = m.G1
	if el == 2 {
		goto a9
	}
	bJ = bI
ba:
	es = m.G1
	if es == 2 {
		goto bb
	}
	bK = bI
bc:
	ez = m.G1
	if ez == 0 {
		goto bd
	}
	aA = bJ
be:
	eB = m.G1
	bL = 0
	if base.B2i32(eB == bL)|base.B2i32(bK == bL) != 0 {
		goto bf
	}
bg:
	eD = m.G1
	if eD == 0 {
		goto bh
	}
bi:
	eO = m.G1
	if eO == 1 {
		l = aw
		n = ax
		o = ay
		p = az
		q = 6
		goto a
	}
	goto ac
a9:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bJ = er
	goto ba
bj:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = bM
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	bN = 4
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + bN
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = aA
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + bN
	goto bi
bb:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bK = ey
	goto bc
bd:
	eA = *(*int32)(unsafe.Add(a, _consts[97]))
	aA = eA
	goto be
bf:
	bM = 0
	m.StepsLeft = b - 1
	Fn3992(m, aA, 16950635, bM)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		goto bj
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, ap, aq, ar, as, at, g, au, av, aw, ax, ay, az, aA, e, p int32
	var q, d, P, Q, r, aB, aC, aD, aE, aF, aG, aH, l, aI, aJ, R int32
	var G, f, aK, S, n, aL, s, aM, T, H, aN, aO, aP, aQ, aR, j int32
	var aS, aT, aU, aV, aW, aX, h, t, I, u, U, V, aY, aZ, a0, a1 int32
	var a2, a3, a4, W, a5, a6, X, v, b, a7, Y, Z, a8, aa, J, K int32
	var L, a9, ab, ba, bb, N, bc, bd, be, O, bf, bg, bh, bi, bj, bk int32
	var bl, k, bm, bn, bo, ac, bp, ad, bq, w, br, bs, ae, bt, af, ag int32
	var bu, x, bv, ah, y, z, bw, bx, by, A, bz, bA, bB, ai, bC, aj int32
	var ak, al, am, an, bD, ao, B, bE, C, D, E, F, bF, bG, bH, bI int32
	var bJ, bK, i, bL, bM, bN int32
	var bO, bP, bQ, bR, bS, bT, bU int64
	o = 0
	ap = m.G1
	if ap == 2 {
		goto e
	}
	e = l0
	p = l1
	q = l2
	d = l3
	P = o
	Q = o
	r = o
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	l = o
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	G = P
	f = Q
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	n = G
l:
	aL = m.G1
	if aL == 0 {
		goto m
	}
	s = e
n:
	aM = m.G1
	T = 0
	if base.B2i32(aM == T)|base.B2i32(l == T) != 0 {
		goto o
	}
	ad = s
p:
	bq = m.G1
	if bq != 0 {
		goto q
	}
	w = f + 11
r:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
	af = w
t:
	ag = 0
	bu = m.G1
	if bu == ag {
		B = ag
		goto b
	}
	x = af
u:
	bv = m.G1
	if bv == 0 {
		goto v
	}
	y = n
	z = r
w:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(l == 2) != 0 {
		goto x
	}
	A = x
y:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(l == 3) != 0 {
		goto z
	}
	ai = A
A:
	bC = m.G1
	if bC == 0 {
		goto B
	}
	am = ai
C:
	an = am
D:
	bD = m.G1
	if bD != 0 {
		goto E
	}
	ao = -1
F:
	B = ao
b:
	bE = m.G1
	if bE == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 28
	at = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	av = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+20))
	az = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = au
	p = aA
	q = av
	d = aw
	P = ax
	Q = ay
	r = az
	goto f
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = F
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = E
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 28
	m.StepsLeft = c
	return 0
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	l = aH
	goto h
i:
	aJ = m.G0
	R = aJ - 16
	m.G0 = R
	G = base.B2i32(1114111 < uint32(e))
	f = R
	goto j
k:
	S = 0
	if base.B2i32(G == S)&base.B2i32(e&-2048 != 55296) != S {
		n = base.B2i32(127 < uint32(e))
		goto l
	}
	bO = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(d)+14)) = bO
	bP = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(d))) = bQ
	an = e
	goto D
m:
	if n != 0 {
		x = e
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	s = f + 11
	goto n
o:
	H = 0
	aN = m.G1
	if aN == 2 {
		goto H
	}
	h = s
	t = 5
	I = 16915138
	u = f
	U = H
	V = H
I:
	aY = m.G1
	if aY == 2 {
		goto J
	}
	W = H
K:
	a5 = m.G1
	if a5 == 0 {
		goto L
	}
	v = U
	b = V
M:
	a7 = m.G1
	if a7 == 0 {
		goto N
	}
	K = t
	L = v
O:
	a9 = m.G1
	ab = 0
	if base.B2i32(a9 == ab)|base.B2i32(W == ab) != 0 {
		goto P
	}
	N = L
Q:
	bc = m.G1
	if bc == 0 {
		goto R
	}
S:
	O = N
c:
	bf = m.G1
	if bf == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bp = m.G1
	if bp == 1 {
		C = s
		D = n
		E = r
		F = 0
		goto a
	}
	ad = ac
	goto p
H:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(j)+20))
	h = aS
	t = aT
	I = aU
	u = aV
	U = aX
	V = aW
	goto I
U:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = 0
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = L
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 24
	ac = 0
	goto d
J:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	W = a4
	goto K
L:
	a6 = m.G0
	X = a6 - 32
	m.G0 = X
	v = base.B2i32(h == 0)
	b = X
	goto M
N:
	if v == 0 {
		goto V
	}
	Z = v
W:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	a8 = 520
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(a8)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4154
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aa
	if h != 0 {
		goto X
	}
	J = aa
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	K = b + 4
	L = Z
	goto O
V:
	Y = -1
	if t <= 0 {
		O = Y
		goto c
	}
	Z = Y
	goto W
X:
	J = t - 1
	goto Y
P:
	m.StepsLeft = c - 1
	ba = Fn7442(m, K, I, u)
	a = m.M
	c = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto U
	}
	N = ba
	goto Q
R:
	if h == 0 {
		O = N
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(bd))) = uint8(be)
	goto S
T:
	m.G0 = b + 32
	ac = O
	goto d
q:
	w = ad
	goto r
s:
	m.StepsLeft = c - 1
	bs = Fn7564(m, p, w, 4)
	a = m.M
	c = m.StepsLeft
	ae = 1
	bt = m.G1
	if bt == ae {
		C = w
		D = n
		E = r
		F = ae
		goto a
	}
	af = bs
	goto t
v:
	ah = f + 5
	y = ah
	z = ah
	goto w
x:
	m.StepsLeft = c - 1
	bx = Fn6181(m, z, x)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		C = x
		D = y
		E = z
		F = 2
		goto a
	}
	A = bx
	goto y
z:
	m.StepsLeft = c - 1
	bA = Fn7564(m, p, y, A)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		C = A
		D = y
		E = z
		F = 3
		goto a
	}
	ai = bA
	goto A
B:
	aj = *(*int32)(unsafe.Add(a, _consts[101]))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if ak == 0 {
		goto Z
	}
	if ak == aj {
		B = 0
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[102]))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = al
	bR = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = bR
	bS = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bS
	bT = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bT
	bU = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(d))) = bU
	am = al
	goto C
Z:
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	B = 0
	goto b
E:
	ao = an
	goto F
G:
	m.G0 = f + 16
	m.StepsLeft = c
	return B
}
func Fn7098(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ao, ap, aq, ar, as, d, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, aD, g, j, l, G, H, I, J, K, L, N, O, aE, aF, aG int32
	var aH, aI, aJ, aK, P, aL, Q, R, S, aM, o, s, t, T, aN, U int32
	var V, aO, u, aP, W, v, w, i, x, y, aQ, z, A, B, X, f int32
	var h, Y, aR, aS, Z, aT, C, aa, ab, D, aU, ac, aV, aW, n, aX int32
	var p, ad, aY, q, k, r, aZ, ae, af, E, F, a0, ag, ah, ai, aj int32
	var a1, ak, a2, al, am, an, a3, a4, a5, a6, a7, a8, e, a9, ba, bb int32
	c = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	g = l0
	j = l1
	l = l2
	G = c
	H = c
	I = c
	J = c
	K = c
	L = c
	N = c
	O = c
e:
	aE = m.G1
	if aE == 2 {
		goto f
	}
	P = c
g:
	aL = m.G1
	if aL == 0 {
		goto h
	}
	o = c
	s = H
	t = I
	T = c
i:
	aN = m.G1
	if aN == 0 {
		goto j
	}
	v = o
	w = s
	i = t
	x = J
	y = O
k:
	aQ = m.G1
	if aQ == 0 {
		goto l
	}
	z = G
	A = L
	B = N
m:
	X = v
	f = w
	h = x
	Y = K
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = m.G1
	aS = m.G1
	if aS != 0 {
		goto o
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	C = Z
	aa = base.B2i32(Z == aT)
p:
	if aa != 0 {
		goto q
	}
	ab = 1
r:
	D = 0
	aU = m.G1
	if base.B2i32(aU == D)|base.B2i32(P == D) != 0 {
		goto s
	}
	ac = D
t:
	if ac != 0 {
		goto u
	}
	n = C
v:
	aX = m.G1
	if aX == 0 {
		goto w
	}
	ae = f
	af = h
x:
	E = ae
	F = af
a:
	a0 = m.G1
	if a0 == 0 {
		goto y
	}
b:
	m.StepsLeft = b
	return
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 44
	as = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+40))
	g = at
	j = au
	l = av
	G = aD
	H = aw
	I = ax
	J = ay
	K = az
	L = aC
	N = aA
	O = aB
	goto e
z:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = z
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 44
	m.StepsLeft = b
	return
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	P = aK
	goto g
h:
	Q = 24
	R = g + Q
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	aM = *(*int32)(unsafe.Add(a, uint32(j+Q)))
	o = aM
	s = R
	t = base.B2i32(0 <= S)
	T = S
	goto i
j:
	if t == 0 {
		goto A
	}
	if o != T {
		goto b
	}
B:
	U = 28
	V = g + U
	aO = *(*int32)(unsafe.Add(a, uint32(V)))
	u = j + 32
	aP = *(*int32)(unsafe.Add(a, uint32(j+U)))
	W = u + aP
	v = base.B2i32(uint32(W) <= uint32(u))
	w = u
	i = W
	x = aO
	y = V
	goto k
A:
	*(*int32)(unsafe.Add(a, uint32(s))) = o
	goto B
l:
	if v != 0 {
		E = w
		F = x
		goto a
	}
	z = l + 8
	A = l + 12
	B = g + 32
	goto m
o:
	C = Y
	aa = X
	goto p
q:
	ab = aR
	goto r
s:
	ac = ab
	goto t
u:
	m.StepsLeft = b - 1
	aV = Fn7101(m, f, i, l)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		goto z
	}
	n = aV
	goto v
w:
	if 24 < h+n {
		E = f
		F = h
		goto a
	}
	if n <= 0 {
		k = f
		r = h
		goto c
	}
	if uint32(i) <= uint32(f) {
		k = f
		r = h
		goto c
	}
	p = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = p + f
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	*(*uint8)(unsafe.Add(a, uint32(p+(h+B)))) = uint8(aY)
	q = p + 1
	if n <= q {
		goto D
	}
	if uint32(ad+1) < uint32(i) {
		p = q
		goto C
	}
D:
	k = q + f
	r = q + h
c:
	aZ = base.B2i32(uint32(k) < uint32(i))
	if uint32(k) < uint32(i) {
		X = aZ
		f = k
		h = r
		Y = n
		goto n
	}
	ae = k
	af = r
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(y))) = F
	if E != i {
		goto E
	}
	ah = 20
	ai = *(*int32)(unsafe.Add(a, uint32(j+ah)))
	*(*int32)(unsafe.Add(a, uint32(g+ah))) = ai
	aj = 12
	a1 = *(*int32)(unsafe.Add(a, uint32(j+aj)))
	ak = g + aj
	a2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if ai != 0 {
		goto F
	}
	al = 0
G:
	am = ak
	an = al
H:
	*(*int32)(unsafe.Add(a, uint32(am))) = an
	goto b
E:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(g+20))) = ag
	am = g + 12
	an = ag
	goto H
F:
	al = a1 | a2&2048
	goto G
}
func Fn7233(m *base.Module) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, ae, af, ag, ah, ai, H, aj, ak, o, p, al, am, an, ao, ap int32
	var aq, ar, q, as, I, at, au, av, aw, ax, r, ay, az, aA, s, h int32
	var t, aB, aC, aD, aE, aF, aG, aH, i, aI, J, K, aJ, aK, b, aL int32
	var aM, j, aN, aO, L, aP, e, aQ, u, aR, N, O, v, aS, aT, aU int32
	var P, aV, aW, w, x, y, z, aX, aY, aZ, a0, a1, a2, A, a3, a4 int32
	var a5, Q, a6, B, a7, k, a8, a9, ba, bb, bc, f, bd, be, bf, bg int32
	var bh, C, D, l, R, S, bi, bj, bk, bl, bm, bn, bo, T, bp, bq int32
	var E, U, br, bs, bt, F, G, bu, V, bv, bw, W, bx, by, bz, bA int32
	var bB, bC, bD, g, bE, bF, bG, X, Y, bH, n, bI, Z, bJ, bK, aa int32
	var ab, ac, bL, bM, bN, bO, bP, bQ, ad, bR, bS, bT int32
	d = 0
	ae = m.G1
	if ae == 2 {
		goto e
	}
	o = d
	p = d
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	q = d
h:
	as = m.G1
	I = 0
	if base.B2i32(as == I)|base.B2i32(q == I) != 0 {
		goto i
	}
	B = p
j:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(q == 1) != 0 {
		goto k
	}
	n = o
l:
	bI = m.G1
	if bI == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 8
	ai = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	ak = *(*int32)(unsafe.Add(a, uint32(H)+4))
	o = aj
	p = ak
	goto f
b:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ac
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = o
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	m.StepsLeft = c
	return 0
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	q = ar
	goto h
i:
	at = m.G1
	if at == 2 {
		goto n
	}
	s = d
	h = d
	t = d
o:
	aB = m.G1
	if aB == 2 {
		goto p
	}
	i = d
q:
	aI = m.G1
	J = 0
	if base.B2i32(aI == J)|base.B2i32(i == J) != 0 {
		goto r
	}
	b = s
s:
	aL = m.G1
	if aL == 0 {
		goto t
	}
	j = t
u:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	e = h
w:
	aQ = m.G1
	if aQ == 0 {
		goto x
	}
	v = e
y:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(i == 2) != 0 {
		goto z
	}
	P = v
A:
	aV = m.G1
	if aV == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a6 = m.G1
	if a6 == 1 {
		ab = p
		ac = 0
		goto b
	}
	B = Q
	goto j
n:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 12
	ax = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	az = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = ay
	h = aA
	t = az
	goto o
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = z
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(A))) = w
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = y
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 12
	Q = 0
	goto c
p:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	i = aH
	goto q
r:
	K = 1
	m.StepsLeft = c - 1
	aJ = Fn4474(m, K, 280)
	a = m.M
	c = m.StepsLeft
	aK = m.G1
	if aK == K {
		w = s
		x = h
		y = t
		z = 0
		goto a
	}
	b = aJ
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(b)+240)))
	j = aM
	goto u
v:
	m.StepsLeft = c - 1
	aO = Fn4591(m, 76)
	a = m.M
	c = m.StepsLeft
	L = 1
	aP = m.G1
	if aP == L {
		w = b
		x = h
		y = j
		z = L
		goto a
	}
	e = aO
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	u = 0
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(e))) = 68719476736
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = u
	aR = j | 63
	*(*uint16)(unsafe.Add(a, uint32(b)+240)) = uint16(aR)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = u
	N = b + 248
	*(*int64)(unsafe.Add(a, uint32(N))) = -3750763034362895579
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 2
	v = N
	goto y
z:
	m.StepsLeft = c - 1
	aT = Fn6646(m)
	a = m.M
	c = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		w = b
		x = v
		y = j
		z = 2
		goto a
	}
	P = aT
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = P
	aW = *(*int32)(unsafe.Add(a, _consts[101]))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aW
	Q = b
	goto c
k:
	k = 0
	a8 = m.G1
	if a8 == 2 {
		goto C
	}
	C = k
	D = 16
	l = 18079868
	R = k
	S = k
D:
	bi = m.G1
	if bi == 2 {
		goto E
	}
	T = k
F:
	bp = m.G1
	if bp == 0 {
		goto G
	}
	F = R
	G = S
H:
	bu = m.G1
	V = 0
	if base.B2i32(bu == V)|base.B2i32(T == V) != 0 {
		goto I
	}
	W = l
J:
	bx = m.G1
	if bx == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = 1
	bH = m.G1
	if bH == Y {
		ab = B
		ac = Y
		goto b
	}
	n = X
	goto l
C:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+16))
	C = bd
	D = be
	l = bf
	R = bh
	S = bg
	goto D
L:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = F
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	X = 0
	goto d
E:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	T = bo
	goto F
G:
	bq = m.G0
	E = bq - 16
	m.G0 = E
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = U
	br = *(*int32)(unsafe.Add(a, uint32(U+28)))
	bs = *(*int32)(unsafe.Add(a, uint32(br+12)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+328)))
	F = bt
	G = E
	goto H
I:
	m.StepsLeft = c - 1
	bv = Fn4473(m, F, C, D, l)
	a = m.M
	c = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto L
	}
	W = bv
	goto J
K:
	m.G0 = G + 16
	X = W
	goto d
m:
	Z = n + 20
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(n+16))))
	if bJ&1 != 0 {
		goto M
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = bK
N:
	*(*int32)(unsafe.Add(a, uint32(aa))) = B
	m.StepsLeft = c
	return n
M:
	aa = Z
	goto N
}
func Fn7252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ca, cb, cc, cd, ce, f, cf, cg, ch, ci, cj, ck, cl, c, g int32
	var e, a3, ao, a4, a5, cm, cn, co, cp, cq, cr, cs, h, ct, cu, ap int32
	var O, A, o, cv, cw, P, cx, Q, cy, a6, R, cz, aq, p, a7, a8 int32
	var a9, ba, ar, bb, bc, bd, as, be, bf, cA, B, at, au, av, cB, i int32
	var cC, bg, cD, aw, bh, S, ax, T, cE, bi, q, cF, cG, cH, cI, cJ int32
	var j, cK, cL, cM, cN, cO, cP, cQ, ay, C, az, bj, bk, U, V, cR int32
	var cS, cT, cU, cV, cW, cX, W, cY, cZ, bl, X, Y, c0, c1, Z, c2 int32
	var bm, bn, c3, c4, D, c5, bo, aa, c6, bp, c7, bq, c8, r, c9, br int32
	var da, bs, aA, aB, db, dc, dd, aC, de, aD, aE, aF, aG, aH, df, dg int32
	var dh, di, dj, dk, k, dl, dm, dn, bt, do, bu, l, d, bv, dp, ab int32
	var bw, dq, aI, s, dr, ac, ds, dt, du, dv, dw, E, dx, dy, dz, dA int32
	var dB, ad, ae, F, bx, by, dC, dD, dE, dF, dG, dH, dI, aJ, dJ, dK int32
	var aK, bz, aL, aM, dL, bA, bB, dM, dN, G, dO, aN, dP, dQ, bC, dR int32
	var dS, dT, bD, bE, bF, bG, dU, dV, dW, dX, dY, dZ, H, d0, d1, d2 int32
	var bH, bI, d3, I, d4, d5, d6, d7, d8, d9, bJ, ea, eb, af, aO, ec int32
	var ed, ee, ef, eg, eh, ei, ej, bK, ek, el, bL, em, en, eo, ep, eq int32
	var er, es, bM, et, eu, ev, bN, ew, ag, ex, bO, ey, ez, eA, eB, eC int32
	var aP, eD, eE, eF, ah, aQ, bP, eG, eH, eI, eJ, eK, eL, eM, bQ, eN int32
	var eO, aR, eP, bR, eQ, eR, bS, eS, eT, eU, eV, eW, eX, eY, aS, eZ int32
	var e0, e1, bT, e2, aT, e3, aU, e4, bU, bV, bW, e5, ai, aj, ak, aV int32
	var aW, e6, al, e7, e8, e9, fa, fb, J, fc, fd, fe, ff, fg, am, an int32
	var K, bX, bY, fh, fi, fj, fk, fl, fm, fn, aX, fo, fp, aY, bZ, aZ int32
	var a0, fq, b0, b1, fr, fs, L, ft, a1, fu, fv, b2, fw, fx, fy, b3 int32
	var b4, b5, b6, fz, fA, fB, fC, fD, fE, N, fF, fG, fH, b7, fI, a2 int32
	var fJ, fK, fL, b8, b9, fM, t, u, v, w, x, y, fN, fO, fP, fQ int32
	var fR, fS, n, fT, fU, fV int32
	z = 0
	ca = m.G1
	if ca == 2 {
		goto p
	}
	c = l0
	g = l1
	e = l2
	a3 = z
	ao = z
	a4 = z
	a5 = z
q:
	cm = m.G1
	if cm == 2 {
		goto r
	}
	h = z
s:
	ct = m.G1
	if ct == 0 {
		goto t
	}
	O = a3
	A = a4
	o = a5
u:
	cv = m.G1
	if cv == 0 {
		goto v
	}
	au = O
	av = ao
w:
	cB = m.G1
	if cB == 0 {
		goto x
	}
	S = au
	ax = av
	T = A
y:
	cE = m.G1
	bi = 0
	if base.B2i32(cE == bi)|base.B2i32(h == bi) != 0 {
		goto z
	}
	bu = ax
A:
	l = S
	d = bu
	bv = T
B:
	dp = m.G1
	if dp == 0 {
		goto C
	}
	aI = c
	s = bv
D:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	I = aI
F:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(h == 2) != 0 {
		goto G
	}
	ag = g
H:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(h == 3) != 0 {
		goto I
	}
	aT = l
J:
	e3 = m.G1
	if e3 == 0 {
		goto K
	}
	ai = I
	aj = ag
	ak = aT
	aV = d
	aW = s
L:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	a2 = ai
N:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
	b8 = ak
P:
	b9 = b8
Q:
	fM = m.G1
	if fM == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 28
	ce = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(f)))
	cg = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = cf
	g = cl
	e = cg
	a3 = ch
	ao = ci
	a4 = cj
	a5 = ck
	goto q
a:
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = y
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 4
	fS = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = o
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV + 28
	m.StepsLeft = b
	return 0
r:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	h = cs
	goto s
t:
	cu = m.G0
	ap = cu - 16
	m.G0 = ap
	O = base.B2i32(e <= 0)
	A = ap
	o = ap
	goto u
v:
	if O != 0 {
		ai = c
		aj = g
		ak = O
		aV = ao
		aW = A
		goto L
	}
	if c&3 == 0 {
		p = c
		goto b
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cw == 0 {
		goto S
	}
	P = c + 1
	if P&3 == 0 {
		p = P
		goto b
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cx == 0 {
		B = P
		goto c
	}
	Q = c + 2
	if Q&3 == 0 {
		p = Q
		goto b
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cy == 0 {
		B = Q
		goto c
	}
	a6 = 3
	R = c + a6
	if R&a6 == 0 {
		p = R
		goto b
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cz == 0 {
		B = R
		goto c
	}
	aq = c + 4
	if aq&3 != 0 {
		B = aq
		goto c
	}
	p = aq
b:
	a7 = p - 5
	a8 = p - 4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = 4
	ba = a7 + a9
	ar = a8 + a9
	bb = *(*int32)(unsafe.Add(a, uint32(ar)))
	bc = -2139062144
	if (16843008-bb|bb)&bc == bc {
		a7 = ba
		a8 = ar
		goto T
	}
	bd = ba
	as = ar
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = 1
	bf = bd + be
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cA != 0 {
		bd = bf
		as = as + be
		goto U
	}
	B = bf
c:
	at = B - c
V:
	au = at
	av = base.B2i32(at == 0)
	goto w
S:
	at = 0
	goto V
x:
	if av == 0 {
		goto W
	}
X:
	aw = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 0
	bh = A - (aw+15)&-16
	m.G0 = bh
	l = aw
	d = bh
	bv = A
	goto B
Z:
	S = i
	ax = cD
	T = o + 12
	goto y
aa:
	cD = base.B2i32(1023 < uint32(i))
	if 1023 < uint32(i) {
		goto Z
	}
	aw = i
	goto Y
W:
	i = au
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(i+(c-1)))))
	if cC != 48 {
		goto aa
	}
	bg = i - 1
	if bg != 0 {
		i = bg
		goto ab
	}
	goto X
z:
	q = 0
	cF = m.G1
	if cF == 2 {
		goto ac
	}
	ay = T
	C = S
	az = q
	bj = q
	bk = q
	U = q
	V = q
ad:
	cR = m.G1
	if cR == 2 {
		goto ae
	}
	W = q
af:
	cY = m.G1
	if cY == 0 {
		goto ag
	}
	X = bj
	Y = bk
ah:
	c0 = m.G1
	if c0 == 0 {
		goto ai
	}
	Z = ay
aj:
	c2 = m.G1
	bm = 0
	if base.B2i32(c2 == bm)|base.B2i32(W == bm) != 0 {
		goto ak
	}
al:
	c4 = m.G1
	if c4 == 0 {
		goto am
	}
	D = Z
an:
	c5 = m.G1
	if c5 == 0 {
		goto ao
	}
	aa = X
ap:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(W == 1) != 0 {
		goto aq
	}
	r = aa
ar:
	c9 = m.G1
	if c9 == 0 {
		goto as
	}
	aA = U
	aB = V
at:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(W == 2) != 0 {
		goto au
	}
	aC = D
av:
	de = m.G1
	if de == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	do = m.G1
	if do == 1 {
		t = c
		u = g
		v = S
		w = ax
		x = T
		y = 0
		goto a
	}
	bu = bt
	goto A
ac:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 28
	cJ = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(j)))
	cL = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(j)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	cP = *(*int32)(unsafe.Add(a, uint32(j)+24))
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ay = cK
	C = cQ
	az = cL
	bj = cM
	bk = cN
	U = cO
	V = cP
	goto ad
d:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aH
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = aG
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 28
	bt = 0
	goto e
ae:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	W = cX
	goto af
ag:
	cZ = m.G0
	bl = cZ - 16
	m.G0 = bl
	X = base.B2i32(0 <= C)
	Y = bl
	goto ah
ai:
	if X != 0 {
		D = ay
		goto an
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[7]))
	Z = c1
	goto aj
ak:
	bn = 0
	m.StepsLeft = b - 1
	Fn3992(m, Z, 16965469, bn)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		aD = Z
		aE = X
		aF = U
		aG = V
		aH = bn
		goto d
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bo = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bo
	aa = bo
	goto ap
aq:
	bp = 0
	m.StepsLeft = b - 1
	c7 = Fn4458(m, aa, bp, 32794, 1610612736, bp, 16)
	a = m.M
	b = m.StepsLeft
	bq = 1
	c8 = m.G1
	if c8 == bq {
		aD = D
		aE = aa
		aF = U
		aG = V
		aH = bq
		goto d
	}
	r = c7
	goto ar
as:
	m.StepsLeft = b - 1
	Fn4468(m)
	a = m.M
	b = m.StepsLeft
	br = r + 12
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(br))) = uint8(da)
	bs = r + 4
	*(*int64)(unsafe.Add(a, uint32(bs))) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	aA = br
	aB = bs
	goto at
au:
	m.StepsLeft = b - 1
	dc = Fn4591(m, C)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aD = D
		aE = r
		aF = aA
		aG = aB
		aH = 2
		goto d
	}
	aC = dc
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(r+8))) = C
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(az)
	m.G0 = Y + 16
	bt = aC
	goto e
C:
	if e != 0 {
		goto ax
	}
ay:
	ab = l + (e ^ -1)
	if ab == 0 {
		goto f
	}
	if ab == 0 {
		goto f
	}
	base.MemoryCopy(m, e+d, c+e+1, ab)
f:
	bw = l + d - 1
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(dq)
	aI = bw
	s = ab
	goto D
ax:
	base.MemoryCopy(m, d, c, e)
	goto ay
E:
	ac = 0
	ds = m.G1
	if ds == 2 {
		goto az
	}
	ad = d
	ae = g
	F = ac
	bx = ac
	by = ac
aA:
	dC = m.G1
	if dC == 2 {
		goto aB
	}
	aJ = ac
aC:
	dJ = m.G1
	if dJ == 0 {
		goto aD
	}
	aL = bx
	aM = by
aE:
	dL = m.G1
	bA = 0
	if base.B2i32(dL == bA)|base.B2i32(aJ == bA) != 0 {
		goto aF
	}
	G = ae
aG:
	dO = m.G1
	if dO != 0 {
		goto aH
	}
	aN = base.B2i32(F == 0)
aI:
	dP = m.G1
	if dP == 0 {
		goto aJ
	}
aK:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(aJ == 1) != 0 {
		goto aL
	}
aM:
	dS = m.G1
	if dS == 0 {
		goto aN
	}
g:
	dT = m.G1
	if dT == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bI = 1
	d3 = m.G1
	if d3 == bI {
		t = aI
		u = g
		v = l
		w = d
		x = s
		y = bI
		goto a
	}
	I = bH
	goto F
az:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 20
	dw = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(E)))
	dy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dA = *(*int32)(unsafe.Add(a, uint32(E)+16))
	dB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ad = dx
	ae = dB
	F = dy
	bx = dz
	by = dA
	goto aA
i:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = bG
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ad
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aM
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 20
	bH = 0
	goto h
aB:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	aJ = dI
	goto aC
aD:
	dK = m.G0
	aK = dK - 16
	m.G0 = aK
	if F != 0 {
		goto aP
	}
	bz = aK + 12
aQ:
	aL = aK
	aM = bz
	goto aE
aP:
	bz = 0
	goto aQ
aF:
	bB = 0
	m.StepsLeft = b - 1
	dM = Fn3280(m, ad, -1, aM, bB, ae, 7)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		bE = ae
		bF = F
		bG = bB
		goto i
	}
	G = dM
	goto aG
aH:
	aN = F
	goto aI
aJ:
	if aN != 0 {
		goto g
	}
	if G != 2 {
		goto g
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4040(m, ad)
	a = m.M
	b = m.StepsLeft
	bC = 1
	dR = m.G1
	if dR == bC {
		bE = G
		bF = aN
		bG = bC
		goto i
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.G0 = aL + 16
	if G == 2 {
		goto aR
	}
	bD = G
aS:
	bH = bD
	goto h
aR:
	bD = 1
	goto aS
G:
	d5 = m.G1
	if d5 == 2 {
		goto aT
	}
	af = 10
	aO = s
aU:
	ec = m.G1
	ed = m.G1
	if ed == 2 {
		goto aV
	}
	bK = 0
aW:
	if base.B2i32(ec == 0)|base.B2i32(bK == 0) != 0 {
		goto aX
	}
	bL = af
aY:
	em = m.G1
	if em == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ew = m.G1
	if ew == 1 {
		t = I
		u = g
		v = l
		w = d
		x = s
		y = 2
		goto a
	}
	ag = bN
	goto H
aT:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(bJ)))
	eb = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	af = ea
	aO = eb
	goto aU
a0:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = af
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aO
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 8
	bN = 0
	goto j
aV:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bK = ej
	goto aW
aX:
	m.StepsLeft = b - 1
	ek = Fn5908(m, af, aO)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto a0
	}
	bL = ek
	goto aY
aZ:
	bN = bL
	goto j
I:
	bO = 0
	ey = m.G1
	if ey == 2 {
		goto a1
	}
	ah = I
	aQ = ag
	bP = bO
a2:
	eG = m.G1
	if eG == 2 {
		goto a3
	}
	bQ = bO
a4:
	eN = m.G1
	if eN == 0 {
		goto a5
	}
	aR = bP
a6:
	eP = m.G1
	bR = 0
	if base.B2i32(eP == bR)|base.B2i32(bQ == bR) != 0 {
		goto a7
	}
	bS = ah
a8:
	eS = m.G1
	if eS == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e2 = m.G1
	if e2 == 1 {
		t = I
		u = ag
		v = l
		w = d
		x = s
		y = 3
		goto a
	}
	aT = bT
	goto J
a1:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 12
	eC = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(aP)))
	eE = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	ah = eD
	aQ = eE
	bP = eF
	goto a2
ba:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ah
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aR
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 12
	bT = 0
	goto k
a3:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bQ = eM
	goto a4
a5:
	eO = *(*int32)(unsafe.Add(a, _consts[79]))
	aR = eO
	goto a6
a7:
	m.StepsLeft = b - 1
	eQ = Fn6869(m, aR, ah, aQ)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		goto ba
	}
	bS = eQ
	goto a8
a9:
	bT = bS
	goto k
K:
	aU = o + 12
	e4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if e4 == 0 {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aU)))
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(aU))) = bV
	if bU == bV {
		goto l
	}
	bW = bU + 4
	e5 = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(bW))) = 0
	m.StepsLeft = b - 1
	Fn4614(m, e5)
	a = m.M
	b = m.StepsLeft
l:
	b9 = aT
	goto Q
M:
	al = 0
	e7 = m.G1
	if e7 == 2 {
		goto bb
	}
	am = ai
	an = aj
	K = al
	bX = al
	bY = al
bc:
	fh = m.G1
	if fh == 2 {
		goto bd
	}
	aX = al
be:
	fo = m.G1
	if fo == 0 {
		goto bf
	}
	aZ = bX
	a0 = bY
bg:
	fq = m.G1
	b0 = 0
	if base.B2i32(fq == b0)|base.B2i32(aX == b0) != 0 {
		goto bh
	}
	L = an
bi:
	ft = m.G1
	if ft != 0 {
		goto bj
	}
	a1 = base.B2i32(K == 0)
bk:
	fu = m.G1
	if fu == 0 {
		goto bl
	}
bm:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(aX == 1) != 0 {
		goto bn
	}
bo:
	fx = m.G1
	if fx == 0 {
		goto bp
	}
m:
	fy = m.G1
	if fy == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fI = m.G1
	if fI == 1 {
		t = ai
		u = aj
		v = ak
		w = aV
		x = aW
		y = 4
		goto a
	}
	a2 = b7
	goto N
bb:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 20
	fb = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(J)))
	fd = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(J)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(J)+4))
	am = fc
	an = fg
	K = fd
	bX = fe
	bY = ff
	goto bc
o:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = b6
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(N))) = am
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aZ
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = a0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 20
	b7 = 0
	goto n
bd:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	aX = fn
	goto be
bf:
	fp = m.G0
	aY = fp - 16
	m.G0 = aY
	if K != 0 {
		goto br
	}
	bZ = aY + 12
bs:
	aZ = aY
	a0 = bZ
	goto bg
br:
	bZ = 0
	goto bs
bh:
	b1 = 0
	m.StepsLeft = b - 1
	fr = Fn3280(m, am, -1, a0, b1, an, 7)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		b4 = an
		b5 = K
		b6 = b1
		goto o
	}
	L = fr
	goto bi
bj:
	a1 = K
	goto bk
bl:
	if a1 != 0 {
		goto m
	}
	if L != 2 {
		goto m
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn4040(m, am)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	fw = m.G1
	if fw == b2 {
		b4 = L
		b5 = a1
		b6 = b2
		goto o
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	m.G0 = aZ + 16
	if L == 2 {
		goto bt
	}
	b3 = L
bu:
	b7 = b3
	goto n
bt:
	b3 = 1
	goto bu
O:
	m.StepsLeft = b - 1
	fK = Fn6901(m, a2, 3)
	a = m.M
	b = m.StepsLeft
	fL = m.G1
	if fL == 1 {
		t = a2
		u = aj
		v = ak
		w = aV
		x = aW
		y = 5
		goto a
	}
	b8 = fK
	goto P
R:
	m.G0 = o + 16
	m.StepsLeft = b
	return b9
}
func Fn7332(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aD, aE, aF, aG, aH, y, aI, aJ, aK, aL, o, K, Y, d, aM int32
	var aN, aO, aP, aQ, aR, aS, e, aT, aU, Z, L, aa, aV, aW, z, aX int32
	var aY, N, ab, aZ, ac, a0, a1, A, ad, ae, af, a2, ag, ah, B, O int32
	var a3, ai, C, a4, a5, a6, a7, a8, k, a9, ba, bb, bc, bd, be, D int32
	var P, Q, R, S, aj, bf, bg, bh, bi, bj, bk, bl, ak, bm, bn, T int32
	var bo, al, bp, bq, am, br, bs, bt, bu, bv, bw, bx, l, by, bz, bA int32
	var an, bB, U, bC, c, E, ao, bD, n, bE, F, G, p, bF, ap, bG int32
	var aq, bH, bI, bJ, bK, ar, q, r, bL, as, at, V, s, t, bM, H int32
	var W, X, bN, bO, bP, au, bQ, av, bR, aw, I, bS, bT, ax, ay, az int32
	var bU, u, v, w, bV, bW, bX, aA, aB, aC, bY, bZ, b0, f, g, h int32
	var i, j, b1, b2, b3, b4, b5, b6, J, b7, b8, b9 int32
	x = 0
	aD = m.G1
	if aD == 2 {
		goto d
	}
	o = l0
	K = x
	Y = x
	d = x
e:
	aM = m.G1
	if aM == 2 {
		goto f
	}
	e = x
g:
	aT = m.G1
	if aT == 0 {
		goto h
	}
	z = Y
i:
	aX = m.G1
	if aX == 0 {
		goto j
	}
	B = K
	O = z
k:
	a3 = m.G1
	ai = 0
	if base.B2i32(a3 == ai)|base.B2i32(e == ai) != 0 {
		goto l
	}
	U = o
m:
	bC = m.G1
	if bC == 0 {
		goto n
	}
	c = U
	E = B
	ao = O
o:
	bD = m.G1
	if bD != 0 {
		goto p
	}
	n = base.B2i32(c == 0)
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	G = E
	p = n
s:
	bF = m.G1
	if p != 0 {
		goto t
	}
	ap = 1
u:
	if ap != 0 {
		goto v
	}
w:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	q = G
	r = p
A:
	bL = m.G1
	if bL == 0 {
		goto B
	}
	V = q
	s = r
	t = d
C:
	bM = m.G1
	if bM == 0 {
		goto D
	}
	X = V
E:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
G:
	bP = m.G1
	if bP == 0 {
		goto H
	}
	au = X
I:
	bQ = m.G1
	if bQ == 0 {
		goto J
	}
	I = au
K:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
M:
	ax = I
	ay = s
	az = t
N:
	bU = m.G1
	if bU == 0 {
		goto O
	}
	u = ax
	v = ay
	w = az
b:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	bX = m.G1
	if bX == 0 {
		goto R
	}
	aA = u
	aB = v
	aC = w
S:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	b0 = m.G1
	if b0 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	o = aI
	K = aL
	Y = aJ
	d = aK
	goto e
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = j
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(J))) = f
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = i
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	m.StepsLeft = b
	return 0
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	e = aS
	goto g
h:
	aU = m.G0
	Z = 16
	L = aU - Z
	m.G0 = L
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aa
	aV = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	aW = Fn8587(m, aV)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + Z
	z = base.B2i32(aW != 0)
	goto i
j:
	if z != 0 {
		c = o
		E = K
		ao = z
		goto o
	}
	aY = m.G0
	N = aY - 16
	m.G0 = N
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ab
	aZ = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.StepsLeft = b - 1
	ac = Fn8604(m, aZ)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto W
	}
	A = 0
X:
	m.G0 = N + 16
	ad = 0
	ae = base.B2i32(A&1 == ad)
	if ae == ad {
		goto Y
	}
	m.StepsLeft = b - 1
	a2 = Fn7944(m, A)
	a = m.M
	b = m.StepsLeft
	ag = ae
	ah = a2
Z:
	B = ah
	O = ag
	goto k
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+32)))
	A = a1
	goto X
Y:
	af = A << 8
	ag = af
	ah = af | 14
	goto Z
l:
	C = 0
	a4 = m.G1
	if a4 == 2 {
		goto aa
	}
	D = o
	P = B
	Q = C
	R = C
	S = 4110
	aj = C
ab:
	bf = m.G1
	if bf == 2 {
		goto ac
	}
	ak = C
ad:
	bm = m.G1
	if bm == 0 {
		goto ae
	}
	T = aj
af:
	bo = m.G1
	al = 0
	if base.B2i32(bo == al)|base.B2i32(ak == al) != 0 {
		goto ag
	}
	am = D
ah:
	br = m.G1
	if br == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bB = m.G1
	if bB == 1 {
		f = o
		g = B
		h = O
		i = d
		j = 0
		goto a
	}
	U = an
	goto m
aa:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 24
	a8 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+16))
	be = *(*int32)(unsafe.Add(a, uint32(k)+20))
	D = a9
	P = ba
	Q = bb
	R = bc
	S = bd
	aj = be
	goto ab
aj:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = T
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 24
	an = 0
	goto c
ac:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ak = bl
	goto ad
ae:
	m.StepsLeft = b - 1
	bn = Fn4143(m)
	a = m.M
	b = m.StepsLeft
	T = bn
	goto af
ag:
	m.StepsLeft = b - 1
	bp = Fn3842(m, D, P, Q, R, S, T)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto aj
	}
	am = bp
	goto ah
ai:
	an = am
	goto c
n:
	m.StepsLeft = b
	return U
p:
	n = ao
	goto q
r:
	if n != 0 {
		u = E
		v = n
		w = d
		goto b
	}
	if c&3 != 0 {
		u = E
		v = n
		w = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F&2048 != 0 {
		u = F
		v = n
		w = d
		goto b
	}
	G = F
	p = base.B2i32(F&16415 != 16389)
	goto s
t:
	ap = bF
	goto u
v:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 1) != 0 {
		goto ak
	}
al:
	goto w
ak:
	m.StepsLeft = b - 1
	Fn7563(m, c)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bH = m.G1
	if bH == aq {
		f = c
		g = G
		h = p
		i = d
		j = aq
		goto a
	}
	goto al
x:
	m.StepsLeft = b - 1
	Fn7303(m, c, 4113, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		f = c
		g = G
		h = p
		i = d
		j = 2
		goto a
	}
	goto y
z:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	q = ar
	r = base.B2i32(33554431 < uint32(ar))
	goto A
B:
	if r != 0 {
		ax = q
		ay = r
		az = d
		goto N
	}
	if q&31 != 12 {
		aA = q
		aB = r
		aC = d
		goto S
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+16)))
	at = as & -2
	V = at
	s = at
	t = as
	goto C
D:
	H = V
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 18080124 {
		au = H
		goto I
	}
	W = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if W != 0 {
		H = W
		goto am
	}
	X = W
	goto E
F:
	m.StepsLeft = b - 1
	Fn4018(m, s, 18080124)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		f = c
		g = X
		h = s
		i = t
		j = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	av = c + 20
	if t&1 != 0 {
		goto an
	}
	bR = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bR
ao:
	I = aw
	goto K
an:
	aw = av
	goto ao
L:
	m.StepsLeft = b - 1
	Fn7506(m, I)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		f = c
		g = I
		h = s
		i = t
		j = 4
		goto a
	}
	goto M
O:
	m.StepsLeft = b
	return c
P:
	m.StepsLeft = b - 1
	Fn4102(m, c)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		f = c
		g = u
		h = v
		i = w
		j = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	Fn4019(m, c, 16796388)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		f = c
		g = aA
		h = aB
		i = aC
		j = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7344(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aD, aE, aF, aG, aH, y, aI, aJ, aK, aL, o, K, Y, d, aM int32
	var aN, aO, aP, aQ, aR, aS, e, aT, aU, Z, L, aa, aV, aW, z, aX int32
	var aY, N, ab, aZ, ac, a0, a1, A, ad, ae, af, a2, ag, ah, B, O int32
	var a3, ai, C, a4, a5, a6, a7, a8, k, a9, ba, bb, bc, bd, be, D int32
	var P, Q, R, S, aj, bf, bg, bh, bi, bj, bk, bl, ak, bm, bn, T int32
	var bo, al, bp, bq, am, br, bs, bt, bu, bv, bw, bx, l, by, bz, bA int32
	var an, bB, U, bC, c, E, ao, bD, n, bE, F, G, p, bF, ap, bG int32
	var aq, bH, bI, bJ, bK, ar, q, r, bL, as, at, V, s, t, bM, H int32
	var W, X, bN, bO, bP, au, bQ, av, bR, aw, I, bS, bT, ax, ay, az int32
	var bU, u, v, w, bV, bW, bX, aA, aB, aC, bY, bZ, b0, f, g, h int32
	var i, j, b1, b2, b3, b4, b5, b6, J, b7, b8, b9 int32
	x = 0
	aD = m.G1
	if aD == 2 {
		goto d
	}
	o = l0
	K = x
	Y = x
	d = x
e:
	aM = m.G1
	if aM == 2 {
		goto f
	}
	e = x
g:
	aT = m.G1
	if aT == 0 {
		goto h
	}
	z = Y
i:
	aX = m.G1
	if aX == 0 {
		goto j
	}
	B = K
	O = z
k:
	a3 = m.G1
	ai = 0
	if base.B2i32(a3 == ai)|base.B2i32(e == ai) != 0 {
		goto l
	}
	U = o
m:
	bC = m.G1
	if bC == 0 {
		goto n
	}
	c = U
	E = B
	ao = O
o:
	bD = m.G1
	if bD != 0 {
		goto p
	}
	n = base.B2i32(c == 0)
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	G = E
	p = n
s:
	bF = m.G1
	if p != 0 {
		goto t
	}
	ap = 1
u:
	if ap != 0 {
		goto v
	}
w:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(e == 2) != 0 {
		goto x
	}
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	q = G
	r = p
A:
	bL = m.G1
	if bL == 0 {
		goto B
	}
	V = q
	s = r
	t = d
C:
	bM = m.G1
	if bM == 0 {
		goto D
	}
	X = V
E:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
G:
	bP = m.G1
	if bP == 0 {
		goto H
	}
	au = X
I:
	bQ = m.G1
	if bQ == 0 {
		goto J
	}
	I = au
K:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
M:
	ax = I
	ay = s
	az = t
N:
	bU = m.G1
	if bU == 0 {
		goto O
	}
	u = ax
	v = ay
	w = az
b:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	bX = m.G1
	if bX == 0 {
		goto R
	}
	aA = u
	aB = v
	aC = w
S:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 6) != 0 {
		goto T
	}
U:
	b0 = m.G1
	if b0 == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 16
	aH = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	o = aI
	K = aL
	Y = aJ
	d = aK
	goto e
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = j
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(J))) = f
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = i
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 16
	m.StepsLeft = b
	return 0
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	e = aS
	goto g
h:
	aU = m.G0
	Z = 16
	L = aU - Z
	m.G0 = L
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aa
	aV = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	aW = Fn8587(m, aV)
	a = m.M
	b = m.StepsLeft
	m.G0 = L + Z
	z = base.B2i32(aW != 0)
	goto i
j:
	if z != 0 {
		c = o
		E = K
		ao = z
		goto o
	}
	aY = m.G0
	N = aY - 16
	m.G0 = N
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ab
	aZ = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.StepsLeft = b - 1
	ac = Fn8604(m, aZ)
	a = m.M
	b = m.StepsLeft
	if ac != 0 {
		goto W
	}
	A = 0
X:
	m.G0 = N + 16
	ad = 0
	ae = base.B2i32(A&1 == ad)
	if ae == ad {
		goto Y
	}
	m.StepsLeft = b - 1
	a2 = Fn7944(m, A)
	a = m.M
	b = m.StepsLeft
	ag = ae
	ah = a2
Z:
	B = ah
	O = ag
	goto k
W:
	a0 = *(*int32)(unsafe.Add(a, uint32(ac+8)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+32)))
	A = a1
	goto X
Y:
	af = A << 8
	ag = af
	ah = af | 14
	goto Z
l:
	C = 0
	a4 = m.G1
	if a4 == 2 {
		goto aa
	}
	D = o
	P = B
	Q = C
	R = C
	S = 4110
	aj = C
ab:
	bf = m.G1
	if bf == 2 {
		goto ac
	}
	ak = C
ad:
	bm = m.G1
	if bm == 0 {
		goto ae
	}
	T = aj
af:
	bo = m.G1
	al = 0
	if base.B2i32(bo == al)|base.B2i32(ak == al) != 0 {
		goto ag
	}
	am = D
ah:
	br = m.G1
	if br == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bB = m.G1
	if bB == 1 {
		f = o
		g = B
		h = O
		i = d
		j = 0
		goto a
	}
	U = an
	goto m
aa:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 24
	a8 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+16))
	be = *(*int32)(unsafe.Add(a, uint32(k)+20))
	D = a9
	P = ba
	Q = bb
	R = bc
	S = bd
	aj = be
	goto ab
aj:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = T
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 24
	an = 0
	goto c
ac:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ak = bl
	goto ad
ae:
	m.StepsLeft = b - 1
	bn = Fn4143(m)
	a = m.M
	b = m.StepsLeft
	T = bn
	goto af
ag:
	m.StepsLeft = b - 1
	bp = Fn3842(m, D, P, Q, R, S, T)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto aj
	}
	am = bp
	goto ah
ai:
	an = am
	goto c
n:
	m.StepsLeft = b
	return U
p:
	n = ao
	goto q
r:
	if n != 0 {
		u = E
		v = n
		w = d
		goto b
	}
	if c&3 != 0 {
		u = E
		v = n
		w = d
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F&2048 != 0 {
		u = F
		v = n
		w = d
		goto b
	}
	G = F
	p = base.B2i32(F&16415 != 16389)
	goto s
t:
	ap = bF
	goto u
v:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 1) != 0 {
		goto ak
	}
al:
	goto w
ak:
	m.StepsLeft = b - 1
	Fn7563(m, c)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bH = m.G1
	if bH == aq {
		f = c
		g = G
		h = p
		i = d
		j = aq
		goto a
	}
	goto al
x:
	m.StepsLeft = b - 1
	Fn7303(m, c, 4120, c)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		f = c
		g = G
		h = p
		i = d
		j = 2
		goto a
	}
	goto y
z:
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	q = ar
	r = base.B2i32(33554431 < uint32(ar))
	goto A
B:
	if r != 0 {
		ax = q
		ay = r
		az = d
		goto N
	}
	if q&31 != 12 {
		aA = q
		aB = r
		aC = d
		goto S
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+16)))
	at = as & -2
	V = at
	s = at
	t = as
	goto C
D:
	H = V
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == 18080124 {
		au = H
		goto I
	}
	W = *(*int32)(unsafe.Add(a, uint32(H+52)))
	if W != 0 {
		H = W
		goto am
	}
	X = W
	goto E
F:
	m.StepsLeft = b - 1
	Fn4018(m, s, 18080124)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		f = c
		g = X
		h = s
		i = t
		j = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	av = c + 20
	if t&1 != 0 {
		goto an
	}
	bR = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bR
ao:
	I = aw
	goto K
an:
	aw = av
	goto ao
L:
	m.StepsLeft = b - 1
	Fn7506(m, I)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		f = c
		g = I
		h = s
		i = t
		j = 4
		goto a
	}
	goto M
O:
	m.StepsLeft = b
	return c
P:
	m.StepsLeft = b - 1
	Fn4102(m, c)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		f = c
		g = u
		h = v
		i = w
		j = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	Fn4019(m, c, 16796388)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		f = c
		g = aA
		h = aB
		i = aC
		j = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7365(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aD, aE, aF, aG, aH, l, aI, aJ, aK, aL, aM, aN, c, f, ab int32
	var v, ac, w, aO, aP, aQ, aR, aS, aT, aU, i, aV, aW, N, n, A int32
	var aX, aY, ad, ae, B, O, g, aZ, C, P, Q, a0, af, a1, a2, ag int32
	var a3, ah, a4, R, a5, D, h, a6, ai, x, E, a7, aj, S, a8, ak int32
	var T, al, a9, ba, am, bb, U, V, bc, an, bd, be, bf, bg, bh, bi int32
	var bj, d, bk, bl, bm, bn, bo, bp, bq, W, br, ao, F, bs, bt, ap int32
	var aq, X, y, ar, bu, as, Y, at, bv, au, bw, bx, by, av, bz, bA int32
	var Z, bB, j, bC, bD, aw, bE, ax, bF, ay, az, bG, bH, bI, bJ, bK int32
	var aA, bL, bM, bN, bO, bP, aa, aB, bQ, aC, e, k, bR, bS, bT, z int32
	var bU, bV, bW, bX, bY, G, bZ, b0, b1, H, b2, I, J, K, L, b3 int32
	var b4, b5, o, p, q, r, s, b6, b7, b8, b9, ca, cb, t, cc, cd int32
	var ce int32
	_ = b0
	u = 0
	aD = m.G1
	if aD == 2 {
		goto m
	}
	c = l0
	f = l1
	ab = u
	v = u
	ac = u
	w = u
n:
	aO = m.G1
	if aO == 2 {
		goto o
	}
	i = u
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	n = ab
	A = ac
r:
	aX = m.G1
	if aX == 0 {
		goto s
	}
	B = n
	O = v
	g = w
t:
	aZ = m.G1
	if aZ == 0 {
		goto u
	}
	Q = O
v:
	a0 = m.G1
	af = 0
	if base.B2i32(a0 == af)|base.B2i32(i == af) != 0 {
		goto w
	}
x:
	a2 = m.G1
	if a2 == 0 {
		goto y
	}
	ag = Q
z:
	a3 = m.G1
	if a3 == 0 {
		goto A
	}
	D = B
	h = ag
B:
	a6 = m.G1
	if a6 == 0 {
		goto C
	}
	V = D
D:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(i == 1) != 0 {
		goto E
	}
	aC = c
F:
	e = aC
	k = V
b:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(i == 2) != 0 {
		goto G
	}
	z = k
H:
	bU = m.G1
	if bU == 0 {
		goto I
	}
J:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
L:
	bX = m.G1
	if bX == 0 {
		H = e
		goto f
	}
M:
	bY = m.G1
	if bY != 0 {
		goto N
	}
	G = A + 12
O:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(i == 4) != 0 {
		goto P
	}
Q:
	H = G
f:
	b2 = m.G1
	if b2 == 0 {
		goto R
	}
	I = H
	J = z
	K = h
	L = g
g:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(i == 5) != 0 {
		goto S
	}
T:
	b5 = m.G1
	if b5 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 24
	aH = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = aI
	f = aN
	ab = aJ
	v = aK
	ac = aL
	w = aM
	goto n
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = s
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(t))) = o
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = r
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 24
	m.StepsLeft = b
	return 0
o:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	i = aU
	goto p
q:
	aW = m.G0
	N = aW - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = c
	n = base.B2i32(f == 0)
	A = N
	goto r
s:
	if n != 0 {
		I = c
		J = n
		K = v
		L = w
		goto g
	}
	if f&3 != 0 {
		I = c
		J = n
		K = v
		L = w
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY&31 != 12 {
		I = c
		J = n
		K = v
		L = w
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ae = ad & -2
	B = ae
	O = ae
	g = ad
	goto t
u:
	C = O
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 18080124 {
		ag = C
		goto z
	}
	P = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if P != 0 {
		C = P
		goto V
	}
	Q = P
	goto v
w:
	m.StepsLeft = b - 1
	Fn4018(m, B, 18080124)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		o = c
		p = B
		q = Q
		r = g
		s = 0
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ah = f + 20
	if g&1 == 0 {
		goto W
	}
	R = ah
X:
	a5 = *(*int32)(unsafe.Add(a, uint32(R+8)))
	D = base.B2i32(a5 == 18080188)
	h = R
	goto B
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	R = a4
	goto X
C:
	if D != 0 {
		e = c
		k = D
		goto b
	}
	if c == 0 {
		goto k
	}
	if c&3 != 0 {
		goto k
	}
	x = c + 4
c:
	E = *(*int32)(unsafe.Add(a, uint32(x)))
	if E == 0 {
		goto Y
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if a7&8220 != 0 {
		goto Z
	}
	ak = E
aa:
	T = ak
ab:
	al = *(*int32)(unsafe.Add(a, _consts[6]))
	a9 = base.B2i32(T != al)
	if T != al {
		e = c
		k = a9
		goto b
	}
	ba = base.B2i32(c == 0)
	if c == 0 {
		e = c
		k = ba
		goto b
	}
	am = c & 3
	if am != 0 {
		e = c
		k = am
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	U = bb & 8
	if U != 0 {
		e = c
		k = U
		goto b
	}
	V = U
	goto D
k:
	switch c {
	case 0:
		x = 18723972
		goto c
	default:
	case 2:
		goto ac
	case 6:
		goto ad
	}
	if c&1 != 0 {
		goto ae
	}
	ai = 18725468
af:
	x = ai
	goto c
ad:
	x = 18723968
	goto c
ac:
	x = 18723964
	goto c
ae:
	ai = 18723900
	goto af
Y:
	T = 0
	goto ab
Z:
	aj = E
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(aj+20)))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if a8&8220 != 0 {
		aj = S
		goto ag
	}
	ak = S
	goto aa
E:
	an = 0
	bd = m.G1
	if bd == 2 {
		goto ah
	}
	d = c
ai:
	bk = m.G1
	if bk == 2 {
		goto aj
	}
	W = an
ak:
	br = m.G1
	if br == 0 {
		goto al
	}
	F = an
am:
	bs = m.G1
	if bs == 0 {
		goto an
	}
ao:
	by = m.G1
	av = 0
	if base.B2i32(by == av)|base.B2i32(W == av) != 0 {
		goto ap
	}
	Z = d
aq:
	bB = m.G1
	if bB == 0 {
		goto ar
	}
	j = Z
d:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(W == 1) != 0 {
		goto as
	}
	ax = j
at:
	bF = m.G1
	if bF == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aB = 1
	bQ = m.G1
	if bQ == aB {
		o = c
		p = V
		q = h
		r = g
		s = aB
		goto a
	}
	aC = aa
	goto F
ah:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	d = bj
	goto ai
l:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = az
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + aA
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = ay
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + aA
	aa = 0
	goto h
aj:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	W = bq
	goto ak
al:
	ao = 0
	F = base.B2i32(d == ao) | base.B2i32(d&3 != ao)
	goto am
an:
	if F == 0 {
		goto av
	}
	ap = base.I32_rotl(d, int32(31))
	if int32(1)<<(uint(ap)%32)&43 != 0 {
		goto aw
	}
	aq = 0
ax:
	if aq != 0 {
		goto e
	}
	X = d&1 | 20
ay:
	if uint32(X) < 4 {
		goto i
	}
	if X == 26 {
		goto az
	}
	if F != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if Y&31 != 26 {
		goto e
	}
	if Y&127002 == 53274 {
		goto e
	}
	if Y&131072 != 0 {
		goto aA
	}
	at = 1610612736
aB:
	au = at
aC:
	if au&67633151 != 0 {
		j = d
		goto d
	}
i:
	bw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bx = *(*int32)(unsafe.Add(a, _consts[6]))
	if bw != bx {
		j = d
		goto d
	}
	goto ao
aD:
	if y&131072 != 0 {
		j = d
		goto d
	}
	goto i
e:
	bv = *(*int32)(unsafe.Add(a, uint32(d+8)))
	au = bv
	goto aC
av:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	X = bt & 31
	goto ay
aw:
	aq = base.B2i32(uint32(ap) <= 5)
	goto ax
az:
	if F != 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if y&127007 == 53274 {
		goto aD
	}
	if y&31 != 26 {
		goto j
	}
	if y&127002 == 53274 {
		goto j
	}
	if y&131072 != 0 {
		goto aE
	}
	ar = 1610612736
aF:
	as = ar
aG:
	if as&67633151 == 0 {
		goto i
	}
	j = d
	goto d
j:
	bu = *(*int32)(unsafe.Add(a, uint32(d+8)))
	as = bu
	goto aG
aE:
	ar = 1879048193
	goto aF
aA:
	at = 1879048193
	goto aB
ap:
	m.StepsLeft = b - 1
	bz = Fn7525(m, d)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		ay = d
		az = 0
		goto l
	}
	Z = bz
	goto aq
ar:
	aa = Z
	goto h
as:
	m.StepsLeft = b - 1
	bD = Fn7571(m, j)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bE = m.G1
	if bE == aw {
		ay = j
		az = aw
		goto l
	}
	ax = bD
	goto at
au:
	aa = ax
	goto h
G:
	m.StepsLeft = b - 1
	bS = Fn7499(m, h, e)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		o = e
		p = k
		q = h
		r = g
		s = 2
		goto a
	}
	z = bS
	goto H
I:
	if z != 0 {
		goto M
	}
	if e == 0 {
		H = e
		goto f
	}
	if e&3 != 0 {
		H = e
		goto f
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn4466(m, f, e)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		o = e
		p = z
		q = h
		r = g
		s = 3
		goto a
	}
	goto L
N:
	G = e
	goto O
P:
	m.StepsLeft = b - 1
	b0 = Fn7501(m, h, G)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		o = G
		p = z
		q = h
		r = g
		s = 4
		goto a
	}
	goto Q
R:
	m.G0 = A + 16
	m.StepsLeft = b
	return 0
S:
	m.StepsLeft = b - 1
	Fn4019(m, f, 16796388)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		o = I
		p = J
		q = K
		r = L
		s = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7577(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, an, ao, ap, aq, ar, f, as, at, au, av, aw, ax, ay, c, b int32
	var B, C, D, E, F, az, aA, aB, aC, aD, aE, aF, q, aG, aH, G int32
	var H, aI, I, aJ, aK, J, aL, aM, K, aN, L, N, r, O, s, i int32
	var t, j, aO, P, Q, u, k, aP, R, v, aQ, S, aR, aS, l, aT int32
	var T, U, aU, aV, w, aW, aX, V, W, h, x, aY, y, z, aZ, X int32
	var Y, n, o, a0, Z, a1, a2, aa, a3, ab, p, a4, ac, ad, a5, a6 int32
	var A, a7, a8, ae, af, ag, ah, a9, ba, bb, ai, aj, ak, al, am, bc int32
	var bd, be, bf, bg, bh, g, bi, bj, bk int32
	e = 0
	an = m.G1
	if an == 2 {
		goto f
	}
	c = l0
	b = l1
	B = e
	C = e
	D = e
	E = e
	F = e
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	q = e
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	r = B
	O = e
	s = C
	i = D
	t = E
	j = F
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	u = r
	k = t
m:
	aP = m.G1
	if k != 0 {
		goto n
	}
	R = 1
o:
	v = 0
	aQ = m.G1
	if base.B2i32(aQ == v)|base.B2i32(q == v) != 0 {
		goto p
	}
	S = v
q:
	if S != 0 {
		goto r
	}
	l = u
s:
	aT = m.G1
	if aT == 0 {
		goto t
	}
	V = l
	W = k
u:
	h = V
	x = W
v:
	aY = m.G1
	if aY == 0 {
		goto w
	}
	y = x
	z = j
x:
	aZ = m.G1
	if aZ == 0 {
		goto y
	}
	n = h
	o = i
z:
	a0 = m.G1
	if o != 0 {
		goto A
	}
	Z = 1
B:
	if Z != 0 {
		goto C
	}
	p = n
D:
	a4 = m.G1
	if a4 == 0 {
		goto E
	}
	ae = p
	af = o
F:
	ag = ae
	ah = af
G:
	a9 = m.G1
	if a9 == 0 {
		goto H
	}
a:
	m.StepsLeft = d
	return
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 28
	ar = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	at = *(*int32)(unsafe.Add(a, uint32(f)+4))
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+24))
	c = as
	b = at
	B = au
	C = ay
	D = av
	E = aw
	F = ax
	goto g
b:
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = am
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 4
	bh = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = s
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 28
	m.StepsLeft = d
	return
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	q = aF
	goto i
j:
	aH = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aH != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G&8192 == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if H&530432 != 4096 {
		goto a
	}
	if G&262144 != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aI != b {
		goto a
	}
	I = 16
	aJ = *(*int32)(unsafe.Add(a, uint32(c+I)))
	aK = *(*int32)(unsafe.Add(a, uint32(b+I)))
	if aJ != aK {
		goto a
	}
	J = 12
	aL = *(*int32)(unsafe.Add(a, uint32(c+J)))
	aM = *(*int32)(unsafe.Add(a, uint32(b+J)))
	if aL != aM {
		goto a
	}
	K = H & -530433
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	aN = *(*int32)(unsafe.Add(a, uint32(b+20)))
	L = 1
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	r = K
	O = base.B2i32(uint32(N&532676608) < 12582912)
	s = aN
	i = L
	t = L
	j = N
	goto k
l:
	if O != 0 {
		h = r
		x = t
		goto v
	}
	P = 127
	Q = int32(uint32(j)>>22) & P
	u = Q
	k = base.B2i32(Q != P)
	goto m
n:
	R = aP
	goto o
p:
	S = R
	goto q
r:
	m.StepsLeft = d - 1
	aR = Fn3567(m, b)
	a = m.M
	d = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		ai = u
		aj = i
		ak = k
		al = j
		am = 0
		goto b
	}
	l = aR
	goto s
t:
	T = 0
	if l < T {
		w = T
		goto c
	}
	U = l & 16777215
	aU = *(*int32)(unsafe.Add(a, _consts[46]))
	if aU <= U {
		w = 0
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(U<<4)+uint32(_consts[48])))
	w = aV
c:
	aW = *(*int32)(unsafe.Add(a, uint32(w+12)))
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	V = aX
	W = aW
	goto u
w:
	y = s + x
	z = base.B2i32(uint32(h&532676608) < 12582912)
	goto x
y:
	if z != 0 {
		ag = h
		ah = i
		goto G
	}
	X = 127
	Y = int32(uint32(h)>>22) & X
	n = Y
	o = base.B2i32(Y != X)
	goto z
A:
	Z = a0
	goto B
C:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(q == 1) != 0 {
		goto I
	}
	ab = n
J:
	p = ab
	goto D
I:
	m.StepsLeft = d - 1
	a2 = Fn3567(m, c)
	a = m.M
	d = m.StepsLeft
	aa = 1
	a3 = m.G1
	if a3 == aa {
		ai = n
		aj = o
		ak = y
		al = z
		am = aa
		goto b
	}
	ab = a2
	goto J
E:
	ac = 0
	if p < ac {
		A = ac
		goto d
	}
	ad = p & 16777215
	a5 = *(*int32)(unsafe.Add(a, _consts[46]))
	if a5 <= ad {
		A = 0
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ad<<4)+uint32(_consts[48])))
	A = a6
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(A+12)))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = a8
	af = a7
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = y - ah
	ba = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ba&1073741824 | ag
	if b == 0 {
		goto e
	}
	if b&3 != 0 {
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb & -1073754113
e:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	goto a
}
func Fn7631(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aH, aI, aJ, aK, aL, d, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, i, c, ae, af, R, ag, ah, E, F, G, aW, aX, aY, aZ, a0 int32
	var a1, a2, j, a3, ai, a4, aj, ak, p, H, S, I, a5, al, T, a6 int32
	var am, a7, a8, h, a9, an, ao, ba, bb, J, bc, K, e, bd, be, U int32
	var bf, L, bg, N, bh, ap, O, bi, V, k, aq, ar, as, at, W, au int32
	var av, aw, X, ax, ay, bj, q, az, P, Y, bk, bl, aA, bm, aB, bn int32
	var r, Q, Z, bo, bp, aC, aD, aE, aa, l, bq, aF, s, n, ab, ac int32
	var ad, br, o, bs, bt, bu, t, bv, bw, u, bx, by, bz, bA, bB, bC int32
	var bD, aG, bE, v, w, x, y, z, A, B, C, D, bF, bG, bH, bI int32
	var bJ, bK, f, bL, bM, bN int32
	_, _ = by, bB
	g = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	i = l0
	c = l1
	ae = g
	af = g
	R = g
	ag = g
	ah = g
	E = g
	F = g
	G = g
h:
	aW = m.G1
	if aW == 2 {
		goto i
	}
	j = g
j:
	a3 = m.G1
	if a3 == 0 {
		goto k
	}
	p = ae
	H = af
	S = ag
	I = ah
l:
	a5 = m.G1
	if H != 0 {
		goto m
	}
	al = 1
n:
	T = 0
	a6 = m.G1
	if base.B2i32(a6 == T)|base.B2i32(j == T) != 0 {
		goto o
	}
	am = T
p:
	if am != 0 {
		goto q
	}
	h = S
r:
	a9 = m.G1
	if a9 == 0 {
		goto s
	}
	K = H
	e = R
t:
	bd = m.G1
	if bd == 0 {
		goto u
	}
	P = p
	Y = K
v:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(j == 1) != 0 {
		goto w
	}
	aB = c
x:
	bn = m.G1
	if bn == 0 {
		goto y
	}
	r = aB
	Q = P
	Z = Y
d:
	bo = m.G1
	if bo == 0 {
		goto z
	}
	aE = Q
	aa = Z
	l = E
A:
	bq = m.G1
	if bq == 0 {
		goto B
	}
	aF = r
	s = G
C:
	n = aF
	ab = aE
	ac = aa
	ad = F
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = m.G1
	if br != 0 {
		goto E
	}
	o = ab & 255
F:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(j == 2) != 0 {
		goto G
	}
	t = ad
H:
	bv = m.G1
	if bv == 0 {
		goto I
	}
	u = ac
J:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(j == 3) != 0 {
		goto K
	}
L:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(j == 4) != 0 {
		goto M
	}
N:
	bD = m.G1
	if bD == 0 {
		goto O
	}
e:
	bE = m.G1
	if bE == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 40
	aL = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = aM
	c = aV
	ae = aN
	af = aO
	R = aP
	ag = aQ
	ah = aR
	E = aS
	F = aU
	G = aT
	goto h
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = D
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = B
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 40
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
	j = a2
	goto j
k:
	ai = m.G0
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	aj = 127
	ak = int32(uint32(a4)>>22) & aj
	p = ai
	H = base.B2i32(ak != aj)
	S = ak
	I = ai
	goto l
m:
	al = a5
	goto n
o:
	am = al
	goto p
q:
	m.StepsLeft = b - 1
	a7 = Fn3567(m, i)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		v = c
		w = p
		x = H
		y = R
		z = S
		A = E
		B = F
		C = G
		D = 0
		goto a
	}
	h = a7
	goto r
s:
	an = 0
	if h < an {
		J = an
		goto f
	}
	ao = h & 16777215
	ba = *(*int32)(unsafe.Add(a, _consts[46]))
	if ba <= ao {
		J = 0
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ao<<4)+uint32(_consts[48])))
	J = bb
f:
	bc = *(*int32)(unsafe.Add(a, uint32(J+12)))
	K = base.B2i32(bc != 1)
	e = J
	goto t
u:
	if K != 0 {
		r = c
		Q = p
		Z = K
		goto d
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(e+71))))
	U = be & 1
	if U != 0 {
		r = c
		Q = p
		Z = U
		goto d
	}
	if c&3 == 0 {
		k = c
		goto b
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bf == 0 {
		goto Q
	}
	L = c + 1
	if L&3 == 0 {
		k = L
		goto b
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bg == 0 {
		q = L
		goto c
	}
	N = c + 2
	if N&3 == 0 {
		k = N
		goto b
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bh == 0 {
		q = N
		goto c
	}
	ap = 3
	O = c + ap
	if O&ap == 0 {
		k = O
		goto b
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if bi == 0 {
		q = O
		goto c
	}
	V = c + 4
	if V&3 != 0 {
		q = V
		goto c
	}
	k = V
b:
	aq = k - 5
	ar = k - 4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 4
	at = aq + as
	W = ar + as
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	av = -2139062144
	if (16843008-au|au)&av == av {
		aq = at
		ar = W
		goto R
	}
	aw = at
	X = W
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 1
	ay = aw + ax
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if bj != 0 {
		aw = ay
		X = X + ax
		goto S
	}
	q = ay
c:
	az = q - c
T:
	P = az
	Y = U
	goto v
Q:
	az = 0
	goto T
w:
	m.StepsLeft = b - 1
	bl = Fn7630(m, i, c, P, h, 1048576)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bm = m.G1
	if bm == aA {
		v = c
		w = P
		x = Y
		y = e
		z = h
		A = E
		B = F
		C = G
		D = aA
		goto a
	}
	aB = bl
	goto x
y:
	m.G0 = I
	m.StepsLeft = b
	return i
z:
	bp = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aC = Q - (bp+15)&-16
	m.G0 = aC
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	aE = aD
	aa = base.B2i32(aD == 0)
	l = aC
	goto A
B:
	if aa != 0 {
		goto e
	}
	aF = r + 1
	s = e + 28
	goto C
E:
	o = ab
	goto F
G:
	m.StepsLeft = b - 1
	bt = Fn3611(m, o, e)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		v = n
		w = o
		x = ac
		y = e
		z = h
		A = l
		B = ad
		C = s
		D = 2
		goto a
	}
	t = bt
	goto H
I:
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	u = bw
	goto J
K:
	m.StepsLeft = b - 1
	by = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, o, l, e)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		v = n
		w = o
		x = u
		y = e
		z = h
		A = l
		B = t
		C = s
		D = 3
		goto a
	}
	goto L
M:
	m.StepsLeft = b - 1
	bB = Fn7630(m, i, l, t, h, 2097152)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		v = n
		w = o
		x = u
		y = e
		z = h
		A = l
		B = t
		C = s
		D = 4
		goto a
	}
	goto N
O:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aG != 0 {
		n = n + 1
		ab = aG
		ac = u
		ad = t
		goto D
	}
	goto e
P:
	m.G0 = I
	m.StepsLeft = b
	return i
}
func Fn7655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aA, aB, aC, aD, aE, o, aF, aG, aH, aI, d, g, i, N, aJ int32
	var aK, aL, aM, aN, aO, aP, j, aQ, f, O, aR, F, P, G, Q, H int32
	var R, S, p, q, aS, T, aT, aU, c, aV, aW, U, V, r, h, aX int32
	var W, aY, aZ, X, a0, k, a1, Y, a2, a3, a4, a5, a6, Z, a7, a8 int32
	var e, s, a9, ba, bb, bc, bd, be, bf, l, bg, I, bh, bi, aa, ab int32
	var ac, J, bj, ad, bk, bl, bm, ae, bn, bo, bp, bq, br, bs, bt, t int32
	var bu, bv, bw, bx, by, bz, af, bA, bB, bC, bD, bE, K, bF, bG, ag int32
	var ah, ai, aj, ak, al, bH, bI, bJ, u, v, bK, bL, am, an, w, ao int32
	var ap, bM, bN, bO, aq, x, bP, ar, as, bQ, bR, y, bS, bT, at, au int32
	var bU, L, bV, bW, av, aw, ax, ay, az, bX, n, bY, z, A, B, C int32
	var bZ, b0, b1, b2, b3, b4, D, b5, b6, b7 int32
	_ = bm
	E = 0
	aA = m.G1
	if aA == 2 {
		goto g
	}
	d = l0
	g = l1
	i = l2
	N = E
h:
	aJ = m.G1
	if aJ == 2 {
		goto i
	}
	j = E
j:
	aQ = m.G1
	if aQ == 0 {
		goto k
	}
	f = N
	O = E
l:
	aR = m.G1
	if aR == 0 {
		goto m
	}
	p = g
	q = i
n:
	aS = m.G1
	T = 0
	if base.B2i32(aS == T)|base.B2i32(j == T) != 0 {
		goto o
	}
	c = f
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	r = p
	h = q
r:
	aX = m.G1
	if h != 0 {
		goto s
	}
	W = 1
t:
	if W != 0 {
		goto u
	}
	K = r
v:
	bF = m.G1
	if bF == 0 {
		goto w
	}
	ai = K
	aj = h
x:
	ak = ai
	al = aj
y:
	bH = m.G1
	if bH == 0 {
		goto z
	}
	u = ak
	v = al
A:
	bK = m.G1
	bL = m.G1
	if bL != 0 {
		goto B
	}
	if v != 0 {
		L = u
		goto C
	}
	am = 127
	an = int32(uint32(u)>>22) & am
	w = an
	ao = base.B2i32(an != am)
D:
	if ao != 0 {
		goto E
	}
	ap = 1
F:
	if ap != 0 {
		goto G
	}
	x = w
H:
	bP = m.G1
	if bP == 0 {
		goto I
	}
	L = x
C:
	bV = m.G1
	if bV != 0 {
		goto J
	}
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	av = bW & -3145729
	aw = 1048576
	if L&3145728 == aw {
		goto K
	}
	ax = av
L:
	ay = ax
M:
	az = ay
N:
	bX = m.G1
	if bX == 0 {
		goto O
	}
P:
	n = c
a:
	bY = m.G1
	if bY == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 16
	aE = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	aG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(o)+12))
	d = aF
	g = aG
	i = aH
	N = aI
	goto h
b:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = C
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(D))) = d
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = B
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 16
	m.StepsLeft = b
	return 0
i:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	j = aP
	goto j
k:
	f = 2
	O = base.B2i32(i < 0)
	goto l
m:
	if O != 0 {
		n = f
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if F < g {
		n = f
		goto a
	}
	if g < 0 {
		goto R
	}
	G = g
S:
	Q = F - G
	if i < Q {
		goto T
	}
	H = Q
U:
	if H <= 0 {
		goto V
	}
	S = H
W:
	p = G
	q = S
	goto n
R:
	P = g + F
	if P < 0 {
		n = f
		goto a
	}
	G = P
	goto S
T:
	H = i
	goto U
V:
	R = 0
	if l3 == R {
		n = f
		goto a
	}
	S = R
	goto W
o:
	m.StepsLeft = b - 1
	aT = Fn7621(m, d, p, q)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		z = p
		A = q
		B = f
		C = 0
		goto b
	}
	c = aT
	goto p
q:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	U = 127
	V = int32(uint32(aW)>>22) & U
	r = V
	h = base.B2i32(V != U)
	goto r
s:
	W = aX
	goto t
u:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(j == 1) != 0 {
		goto X
	}
	k = r
Y:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(j == 2) != 0 {
		goto Z
	}
aa:
	bE = m.G1
	if bE == 0 {
		ak = k
		al = h
		goto y
	}
	K = k
	goto v
X:
	m.StepsLeft = b - 1
	aZ = Fn3567(m, d)
	a = m.M
	b = m.StepsLeft
	X = 1
	a0 = m.G1
	if a0 == X {
		z = r
		A = h
		B = c
		C = X
		goto b
	}
	k = aZ
	goto Y
Z:
	Y = 0
	a2 = m.G1
	if a2 == 2 {
		goto ab
	}
	e = c
	s = k
ac:
	a9 = m.G1
	if a9 == 2 {
		goto ad
	}
	l = Y
ae:
	bg = m.G1
	if bg != 0 {
		goto af
	}
	I = base.B2i32(e == 0)
ag:
	bh = m.G1
	bi = m.G1
	if bi != 0 {
		goto ah
	}
	if I != 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if aa&2048 != 0 {
		goto d
	}
	ab = base.B2i32(aa&16415 != 16389)
ai:
	if ab != 0 {
		goto aj
	}
	ac = 1
ak:
	J = 0
	bj = m.G1
	if base.B2i32(bj == J)|base.B2i32(l == J) != 0 {
		goto al
	}
	ad = J
am:
	if ad != 0 {
		goto an
	}
ao:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 1) != 0 {
		goto ap
	}
aq:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(l == 2) != 0 {
		goto ar
	}
as:
	bq = m.G1
	if bq == 0 {
		goto e
	}
d:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(l == 3) != 0 {
		goto at
	}
au:
	bt = m.G1
	if bt == 0 {
		goto av
	}
e:
	bD = m.G1
	if bD == 1 {
		z = k
		A = h
		B = c
		C = 2
		goto b
	}
	goto aa
ab:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 8
	a6 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	a8 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	e = a7
	s = a8
	goto ac
c:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = t
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(af))) = e
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = s
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	goto e
ad:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	l = bf
	goto ae
af:
	I = Y
	goto ag
ah:
	ab = I
	goto ai
aj:
	ac = bh
	goto ak
al:
	ad = ac
	goto am
an:
	m.StepsLeft = b - 1
	Fn7563(m, e)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		t = 0
		goto c
	}
	goto ao
ap:
	m.StepsLeft = b - 1
	bm = Fn3589(m, s)
	a = m.M
	b = m.StepsLeft
	ae = 1
	bn = m.G1
	if bn == ae {
		t = ae
		goto c
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3595(m, e, s)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		t = 2
		goto c
	}
	goto as
at:
	m.StepsLeft = b - 1
	Fn4102(m, e)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		t = 3
		goto c
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = bG & -532676609
	ah = ag | K<<22
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	ai = ah
	aj = ag
	goto x
z:
	bI = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	u = bJ
	v = bI
	goto A
B:
	w = u
	ao = v
	goto D
E:
	ap = bK
	goto F
G:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(j == 3) != 0 {
		goto aw
	}
	aq = w
ax:
	x = aq
	goto H
aw:
	m.StepsLeft = b - 1
	bN = Fn3567(m, d)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		z = w
		A = v
		B = c
		C = 3
		goto b
	}
	aq = bN
	goto ax
I:
	ar = 0
	if x < ar {
		y = ar
		goto f
	}
	as = x & 16777215
	bQ = *(*int32)(unsafe.Add(a, _consts[46]))
	if bQ <= as {
		y = 0
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(as<<4)+uint32(_consts[48])))
	y = bR
f:
	bS = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if bS == 1 {
		goto ay
	}
	au = 2097152
az:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	az = au | bU&-3145729
	goto N
ay:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(y+71))))
	if bT&1 != 0 {
		goto aA
	}
	at = 1048576
aB:
	au = at
	goto az
aA:
	at = 2097152
	goto aB
J:
	ay = L
	goto M
K:
	ax = av | aw
	goto L
O:
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	goto P
Q:
	m.StepsLeft = b
	return n
}
func Fn7776(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, a8, a9, ba, bb, bc, x, bd, be, bf, bg, c, g, an, ao, bh int32
	var bi, bj, bk, bl, bm, bn, h, bo, ap, e, y, bp, z, bq, aq, ar int32
	var as, P, Q, br, at, bs, k, l, bt, bu, bv, bw, bx, by, bz, bA int32
	var r, bB, bC, bD, bE, bF, bG, bH, au, bI, bJ, bK, R, bL, av, aw int32
	var bM, bN, bO, bP, bQ, bR, bS, ax, bT, bU, bV, bW, bX, ay, bY, bZ int32
	var az, b0, b1, b2, b3, b4, b5, b6, i, b7, b8, b9, ca, cb, cc, cd int32
	var S, ce, T, cf, cg, aA, aB, aC, U, ch, aD, ci, cj, ck, aE, cl int32
	var cm, aF, cn, co, cp, cq, cr, aG, cs, ct, cu, cv, cw, cx, V, W int32
	var cy, cz, cA, s, cB, aH, cC, A, B, cD, t, cE, cF, cG, cH, cI int32
	var u, cJ, cK, cL, cM, cN, d, aI, aJ, X, Y, cO, cP, cQ, cR, cS int32
	var cT, cU, C, cV, aK, D, E, cW, aL, cX, aM, cY, cZ, f, c0, F int32
	var Z, G, H, c1, aN, aO, I, J, c2, aP, c3, c4, aQ, c5, aR, aa int32
	var c6, c7, aS, c8, aT, aU, ab, ac, c9, da, db, dc, aV, j, dd, aW int32
	var ad, ae, af, ag, ah, de, df, dg, dh, di, dj, v, dk, dl, dm, dn int32
	var do, aX, aY, ai, dp, aZ, w, aj, K, dq, dr, ds, a0, a1, L, a2 int32
	var a3, dt, du, dv, a4, ak, dw, a5, a6, dx, dy, al, am, dz, dA, a7 int32
	var n, o, p, q, dB, dC, dD, dE, dF, dG, N, dH, dI, dJ int32
	O = 0
	a8 = m.G1
	if a8 == 2 {
		goto l
	}
	c = l0
	g = l1
	an = O
	ao = O
m:
	bh = m.G1
	if bh == 2 {
		goto n
	}
	h = O
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	e = an
	y = ao
q:
	bp = m.G1
	if bp == 0 {
		goto r
	}
	z = y
s:
	bq = m.G1
	if bq == 0 {
		goto t
	}
	P = e
	Q = z
u:
	br = m.G1
	at = 0
	if base.B2i32(br == at)|base.B2i32(h == at) != 0 {
		goto v
	}
w:
	k = P
	l = Q
e:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(h == 1) != 0 {
		goto x
	}
y:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
A:
	V = k
	W = l
B:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 3) != 0 {
		goto C
	}
	s = g
D:
	cB = m.G1
	if cB == 0 {
		goto E
	}
	A = V
	B = W
F:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
H:
	do = m.G1
	if do == 0 {
		goto I
	}
	w = s
	aj = A
	K = B
J:
	dq = m.G1
	dr = m.G1
	if dr != 0 {
		goto K
	}
	if K == 0 {
		goto L
	}
	a0 = 127
	a1 = int32(uint32(aj)>>22) & a0
	L = a1
	a2 = base.B2i32(a1 != a0)
M:
	if a2 != 0 {
		goto N
	}
	a3 = 1
O:
	if a3 != 0 {
		goto P
	}
	ak = L
Q:
	dw = m.G1
	if dw == 0 {
		goto R
	}
c:
	dA = m.G1
	if dA == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(x)))
	be = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = bd
	g = bg
	an = bf
	ao = be
	goto m
a:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = q
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = o
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 16
	m.StepsLeft = b
	return 0
n:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	h = bn
	goto o
p:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	e = ap
	y = base.B2i32(ap&542720 == 0)
	goto q
r:
	if y != 0 {
		V = e
		W = y
		goto B
	}
	z = base.B2i32(c == 0)
	goto s
t:
	if z != 0 {
		k = e
		l = z
		goto e
	}
	aq = c & 3
	if aq != 0 {
		k = e
		l = aq
		goto e
	}
	ar = base.B2i32(e&16415 != 16389)
	if e&16415 != 16389 {
		k = e
		l = ar
		goto e
	}
	as = e & -16411
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	P = as
	Q = ar
	goto u
v:
	m.StepsLeft = b - 1
	Fn4104(m, c)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		n = g
		o = P
		p = Q
		q = 0
		goto a
	}
	goto w
x:
	bu = m.G1
	if bu == 2 {
		goto T
	}
	r = c
U:
	bB = m.G1
	if bB == 2 {
		goto V
	}
	au = 0
W:
	bI = m.G1
	if bI == 0 {
		goto X
	}
	R = r
Y:
	bL = m.G1
	av = 0
	if base.B2i32(bL == av)|base.B2i32(au == av) != 0 {
		goto Z
	}
aa:
	bN = m.G1
	if bN == 0 {
		goto ab
	}
d:
	ay = 1
	bY = m.G1
	if bY == ay {
		n = g
		o = k
		p = l
		q = ay
		goto a
	}
	goto y
T:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	r = bA
	goto U
ac:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aw
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + ax
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = R
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + ax
	goto d
V:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	au = bH
	goto W
X:
	if r == 0 {
		goto d
	}
	if r&3 != 0 {
		goto d
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if bJ&8 == 0 {
		goto d
	}
	bK = *(*int32)(unsafe.Add(a, _consts[8]))
	R = bK
	goto Y
Z:
	aw = 0
	m.StepsLeft = b - 1
	Fn3992(m, R, 16901203, aw)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto ac
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	az = 0
	b0 = m.G1
	if b0 == 2 {
		goto ad
	}
	i = c
ae:
	b7 = m.G1
	if b7 == 2 {
		goto af
	}
	S = az
ag:
	ce = m.G1
	if ce != 0 {
		goto ah
	}
	T = base.B2i32(i == 0)
ai:
	cf = m.G1
	cg = m.G1
	if cg != 0 {
		goto aj
	}
	if T != 0 {
		goto f
	}
	if i&3 != 0 {
		goto f
	}
	aA = *(*int32)(unsafe.Add(a, uint32(i)))
	if aA&2048 != 0 {
		goto f
	}
	aB = base.B2i32(aA&16415 != 16389)
ak:
	if aB != 0 {
		goto al
	}
	aC = 1
am:
	U = 0
	ch = m.G1
	if base.B2i32(ch == U)|base.B2i32(S == U) != 0 {
		goto an
	}
	aD = U
ao:
	if aD != 0 {
		goto ap
	}
aq:
	cj = m.G1
	if cj == 0 {
		goto h
	}
f:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(S == 1) != 0 {
		goto ar
	}
as:
	cm = m.G1
	if cm == 0 {
		goto at
	}
h:
	cx = m.G1
	if cx == 1 {
		n = g
		o = k
		p = l
		q = 2
		goto a
	}
	goto A
ad:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	i = b6
	goto ae
i:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aF
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + aG
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = i
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + aG
	goto h
af:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	S = cd
	goto ag
ah:
	T = az
	goto ai
aj:
	aB = T
	goto ak
al:
	aC = cf
	goto am
an:
	aD = aC
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn7563(m, i)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		aF = 0
		goto i
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn4102(m, i)
	a = m.M
	b = m.StepsLeft
	aE = 1
	cl = m.G1
	if cl == aE {
		aF = aE
		goto i
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	m.StepsLeft = b - 1
	cz = Fn7849(m, c, g)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		n = g
		o = V
		p = W
		q = 3
		goto a
	}
	s = cz
	goto D
E:
	if s != 0 {
		aH = c + 12
		cC = *(*int32)(unsafe.Add(a, uint32(aH)))
		A = aH
		B = cC
		goto F
	}
	m.StepsLeft = b
	return 2
G:
	t = 0
	cE = m.G1
	if cE == 2 {
		goto au
	}
	d = c
	aI = t
	aJ = t
	X = t
	Y = t
av:
	cO = m.G1
	if cO == 2 {
		goto aw
	}
	C = t
ax:
	cV = m.G1
	if cV == 0 {
		goto ay
	}
	D = aI
	E = aJ
az:
	cW = m.G1
	if E != 0 {
		goto aA
	}
	aL = 1
aB:
	if aL == 0 {
		j = D
		goto b
	}
	cX = m.G1
	aM = 0
	if base.B2i32(cX == aM)|base.B2i32(C == aM) != 0 {
		goto aC
	}
aD:
	cZ = m.G1
	if cZ == 0 {
		goto aE
	}
	F = D
	Z = E
	G = X
	H = Y
aF:
	c1 = m.G1
	if c1 == 0 {
		goto aG
	}
	I = F
	J = Z
aH:
	c2 = m.G1
	if J != 0 {
		goto aI
	}
	aP = 1
aJ:
	if aP != 0 {
		goto aK
	}
	aa = I
aL:
	c6 = m.G1
	if c6 == 0 {
		goto aM
	}
	aT = aa
	aU = J
aN:
	ab = aT
	ac = aU
aO:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(C == 2) != 0 {
		goto aP
	}
aQ:
	db = m.G1
	if db == 0 {
		goto aR
	}
	aV = ab
aS:
	j = aV
b:
	dd = m.G1
	aW = 3145728
	if base.B2i32(dd == 0)&base.B2i32(j&aW == aW) != 0 {
		goto aT
	}
j:
	dn = m.G1
	if dn == 1 {
		n = s
		o = A
		p = B
		q = 4
		goto a
	}
	goto H
au:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 20
	cI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(u)))
	cK = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = cJ
	aI = cN
	aJ = cK
	X = cM
	Y = cL
	goto av
g:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = ah
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = af
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 20
	goto j
aw:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	C = cU
	goto ax
ay:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	D = aK
	E = base.B2i32(aK&1074288640 == 0)
	goto az
aA:
	aL = cW
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn7530(m, d)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		ad = D
		ae = E
		af = X
		ag = Y
		ah = 0
		goto g
	}
	goto aD
aE:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f&8192 == 0 {
		j = f
		goto b
	}
	if d == 0 {
		j = f
		goto b
	}
	if d&3 != 0 {
		j = f
		goto b
	}
	if f&1073745920 == 0 {
		j = f
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	F = f
	Z = 1
	G = base.B2i32(uint32(f&532676608) < 12582912)
	H = c0
	goto aF
aG:
	if G != 0 {
		ab = F
		ac = Z
		goto aO
	}
	aN = 127
	aO = int32(uint32(F)>>22) & aN
	I = aO
	J = base.B2i32(aO != aN)
	goto aH
aI:
	aP = c2
	goto aJ
aK:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(C == 1) != 0 {
		goto aU
	}
	aR = I
aV:
	aa = aR
	goto aL
aU:
	m.StepsLeft = b - 1
	c4 = Fn3567(m, d)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	c5 = m.G1
	if c5 == aQ {
		ad = I
		ae = J
		af = G
		ag = H
		ah = aQ
		goto g
	}
	aR = c4
	goto aV
aM:
	m.StepsLeft = b - 1
	c7 = Fn3574(m, aa)
	a = m.M
	b = m.StepsLeft
	aS = c7 + 12
	c8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = aS
	aU = c8
	goto aN
aP:
	m.StepsLeft = b - 1
	Fn7520(m, d, H, 0, ac)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		ad = ab
		ae = ac
		af = G
		ag = H
		ah = 2
		goto g
	}
	goto aQ
aR:
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = dc
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(d))) = j & -3145729
	goto j
I:
	aX = B - s
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	aY = c + 16
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai&8192 != 0 {
		goto aW
	}
	aZ = aY
aX:
	w = aZ + aX
	aj = ai
	K = base.B2i32(12582911 < uint32(ai&532676608))
	goto J
aW:
	dp = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = dp
	goto aX
K:
	L = aj
	a2 = K
	goto M
L:
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ds)
	goto c
N:
	a3 = dq
	goto O
P:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(h == 5) != 0 {
		goto aY
	}
	a4 = L
aZ:
	ak = a4
	goto Q
aY:
	m.StepsLeft = b - 1
	du = Fn3567(m, c)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		n = w
		o = L
		p = K
		q = 5
		goto a
	}
	a4 = du
	goto aZ
R:
	a5 = 0
	if ak < a5 {
		al = a5
		goto k
	}
	a6 = ak & 16777215
	dx = *(*int32)(unsafe.Add(a, _consts[46]))
	if dx <= a6 {
		al = 0
		goto k
	}
	dy = *(*int32)(unsafe.Add(a, uint32(a6<<4)+uint32(_consts[48])))
	al = dy
k:
	am = *(*int32)(unsafe.Add(a, uint32(al+12)))
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(dz)
	if am < 2 {
		goto c
	}
	if am == 0 {
		goto c
	}
	base.MemoryFill(m, w, int32(0), am)
	goto c
S:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7&3145728 != 1048576 {
		goto a0
	}
a1:
	m.StepsLeft = b
	return c
a0:
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 & -3145729
	goto a1
}
func Fn7889(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aA, aB, aC, aD, aE, d, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var c, e, Z, p, q, r, h, i, j, aO, aP, aQ, aR, aS, aT, aU int32
	var s, aV, aW, n, aa, aX, ab, aY, aZ, ac, a0, t, u, a1, v, C int32
	var a2, ad, ae, a3, o, af, ag, ah, ai, aj, ak, w, x, y, al, am int32
	var k, z, a4, a5, a6, an, D, a7, a8, ao, l, A, a9, E, F, ba int32
	var ap, bb, B, bc, aq, G, ar, as, H, I, J, K, L, N, O, bd int32
	var at, au, av, aw, ax, ay, az, be, bf, P, bg, bh, bi, Q, R, S int32
	var T, U, V, W, X, Y, bj, bk, bl, bm, bn, bo, f, bp, bq, br int32
	g = 0
	aA = m.G1
	if aA == 2 {
		goto d
	}
	c = l0
	e = l1
	Z = g
	p = g
	q = g
	r = g
	h = g
	i = g
	j = g
e:
	aO = m.G1
	if aO == 2 {
		goto f
	}
	s = g
g:
	aV = m.G1
	aW = m.G1
	if aW != 0 {
		goto h
	}
	n = base.B2i32(c == e)
i:
	if n != 0 {
		goto j
	}
	aa = 1
k:
	if aa == 0 {
		H = n
		I = p
		J = q
		K = r
		L = h
		N = i
		O = j
		goto b
	}
	aX = m.G1
	ab = 0
	if base.B2i32(aX == ab)|base.B2i32(s == ab) != 0 {
		goto l
	}
	ac = n
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	ah = ac
	ai = p
	aj = q
	ak = r
	w = h
	x = i
	y = j
o:
	al = ah
	am = ai
	k = aj
	z = ak
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = m.G1
	if a4 == 0 {
		goto q
	}
	l = al
	A = am
r:
	a9 = m.G1
	if a9 == 0 {
		goto s
	}
	F = A
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(s == 1) != 0 {
		goto u
	}
v:
	B = F
c:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	ar = k
	as = z
x:
	H = l
	I = B
	J = ar
	K = as
	L = w
	N = x
	O = y
b:
	bd = m.G1
	if bd == 0 {
		goto y
	}
	at = H
	au = I
	av = J
	aw = K
	ax = L
	ay = N
	az = O
z:
	be = m.G1
	if be == 0 {
		goto A
	}
	P = c
B:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(s == 2) != 0 {
		goto C
	}
D:
	bi = m.G1
	if bi == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 36
	aE = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aF
	e = aN
	Z = aG
	p = aH
	q = aI
	r = aJ
	h = aL
	i = aK
	j = aM
	goto e
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = Y
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = X
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 36
	m.StepsLeft = b
	return 0
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	s = aU
	goto g
h:
	n = Z
	goto i
j:
	aa = aV
	goto k
l:
	m.StepsLeft = b - 1
	aY = Fn6069(m, c, e)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		Q = c
		R = n
		S = p
		T = q
		U = r
		V = h
		W = i
		X = j
		Y = 0
		goto a
	}
	ac = aY
	goto m
n:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	u = t & 1040384
	if u != 0 {
		goto F
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	v = a1
G:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if C&1040384 != 0 {
		goto H
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ad = a2
I:
	if ad != v {
		at = t
		au = C
		av = v
		aw = u
		ax = h
		ay = i
		az = j
		goto z
	}
	ae = base.B2i32(u == 0)
	if u == 0 {
		goto J
	}
	o = int32(uint32(t)>>13) & 127
K:
	af = base.B2i32(o <= 0)
	if o <= 0 {
		H = af
		I = ae
		J = v
		K = o
		L = h
		N = i
		O = j
		goto b
	}
	ag = 16
	ah = af
	ai = ae
	aj = 0
	ak = o
	w = e + ag
	x = c + ag
	y = e + 20
	goto o
F:
	v = int32(uint32(t)>>13) & 127
	goto G
H:
	ad = int32(uint32(C)>>13) & 127
	goto I
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	o = a3
	goto K
q:
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+1)))
	if a5&4064 != 0 {
		goto L
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(y)))
	an = a6
M:
	D = *(*int32)(unsafe.Add(a, uint32(an+k)))
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+1)))
	if a7&4064 != 0 {
		goto N
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ao = a8
O:
	*(*int32)(unsafe.Add(a, uint32(ao+k))) = D
	l = D
	A = base.B2i32(D == 0)
	goto r
L:
	an = w
	goto M
N:
	ao = x
	goto O
s:
	if A != 0 {
		B = A
		goto c
	}
	E = l & 3
	if E != 0 {
		B = E
		goto c
	}
	F = E
	goto t
u:
	m.StepsLeft = b - 1
	Fn4466(m, c, l)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bb = m.G1
	if bb == ap {
		Q = c
		R = l
		S = F
		T = k
		U = z
		V = w
		W = x
		X = y
		Y = ap
		goto a
	}
	goto v
w:
	aq = k + 4
	G = z - 1
	if G != 0 {
		al = l
		am = B
		k = aq
		z = G
		goto p
	}
	ar = aq
	as = G
	goto x
y:
	m.StepsLeft = b
	return c
A:
	bf = *(*int32)(unsafe.Add(a, _consts[5]))
	P = bf
	goto B
C:
	m.StepsLeft = b - 1
	Fn3992(m, P, 16857712, 0)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		Q = P
		R = at
		S = au
		T = av
		U = aw
		V = ax
		W = ay
		X = az
		Y = 2
		goto a
	}
	goto D
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, aO, aP, aQ, aR, aS, h, aT, aU, aV, aW, aX, aY, aZ, ac, G int32
	var l, H, ao, ap, ad, a0, a1, a2, a3, a4, a5, a6, i, a7, a8, I int32
	var a9, J, e, K, ba, aq, bb, bc, f, bd, w, be, ar, bf, x, n int32
	var bg, as, bh, o, bi, bj, bk, bl, bm, y, bn, bo, bp, bq, br, at int32
	var au, av, ae, L, bs, bt, bu, bv, bw, bx, by, N, bz, bA, aw, bB int32
	var bC, z, O, P, bD, ax, bE, ay, bF, bG, af, bH, Q, bI, az, R int32
	var bJ, bK, aA, bL, A, bM, aB, aC, ag, ah, bN, bO, bP, aD, bQ, aE int32
	var bR, ai, aj, ak, al, bS, bT, bU, bV, bW, bX, B, bY, bZ, b0, aF int32
	var aG, b1, am, b2, C, b3, b4, S, b5, b6, b7, an, b8, aH, c, d int32
	var b9, ca, j, T, D, U, aI, aJ, cb, cc, cd, aK, ce, aL, aM, g int32
	var p, cf, cg, aN, ch, ci, V, W, X, Y, cj, E, Z, aa, ab, ck int32
	var cl, cm, q, r, s, t, u, v, cn, co, cp, cq, cr, cs, k, ct int32
	var cu, cv int32
	F = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	ac = l0
	G = l1
	l = l2
	H = l3
	ao = F
	ap = F
	ad = F
g:
	a0 = m.G1
	if a0 == 2 {
		goto h
	}
	i = F
i:
	a7 = m.G1
	if a7 == 0 {
		goto j
	}
	J = ac
	e = ao
	K = ap
k:
	ba = m.G1
	aq = 0
	if base.B2i32(ba == aq)|base.B2i32(i == aq) != 0 {
		goto l
	}
	f = H
m:
	bd = m.G1
	if bd != 0 {
		goto n
	}
	w = base.B2i32(0 <= f)
o:
	be = m.G1
	if be == 0 {
		goto p
	}
	x = G
	n = l
q:
	bg = m.G1
	if x != 0 {
		goto r
	}
	as = 1
s:
	if as != 0 {
		goto t
	}
	C = x
u:
	b3 = m.G1
	if b3 == 0 {
		goto v
	}
	S = w
w:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	an = S
y:
	b8 = m.G1
	if b8 == 0 {
		V = an
		W = C
		X = n
		Y = e
		goto b
	}
	aH = an
	c = C
	d = n
z:
	b9 = m.G1
	ca = m.G1
	if ca != 0 {
		goto A
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		E = j
		Z = c
		aa = d
		ab = e
		goto c
	}
	if j&3 != 0 {
		E = j
		Z = c
		aa = d
		ab = e
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if T&2048 != 0 {
		E = j
		Z = c
		aa = d
		ab = T
		goto c
	}
	D = j
	U = T
	aI = base.B2i32(T&16415 != 16389)
B:
	if aI != 0 {
		goto C
	}
	aJ = 1
D:
	if aJ != 0 {
		goto E
	}
	g = D
	p = U
F:
	cf = m.G1
	if cf == 0 {
		goto G
	}
H:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(i == 4) != 0 {
		goto I
	}
J:
	V = g
	W = c
	X = d
	Y = p
b:
	cj = m.G1
	if cj == 0 {
		goto K
	}
	E = V
	Z = W
	aa = X
	ab = Y
c:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(i == 5) != 0 {
		goto L
	}
M:
	cm = m.G1
	if cm == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 28
	aS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = aT
	G = aZ
	l = aU
	H = aV
	ao = aW
	ap = aX
	ad = aY
	goto g
a:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = v
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ad
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 28
	m.StepsLeft = b
	return 0
h:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	i = a6
	goto i
j:
	a8 = m.G0
	I = a8 - 16
	m.G0 = I
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ac
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	J = a9
	e = I + 12
	K = I
	goto k
l:
	m.StepsLeft = b - 1
	bb = Fn7891(m, J, e, H)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		q = J
		r = G
		s = l
		t = H
		u = e
		v = 0
		goto a
	}
	f = bb
	goto m
n:
	w = J
	goto o
p:
	if w != 0 {
		aH = w
		c = G
		d = l
		goto z
	}
	ar = l + 4
	bf = *(*int32)(unsafe.Add(a, uint32(ar)))
	x = bf
	n = ar
	goto q
r:
	as = bg
	goto s
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(i == 1) != 0 {
		goto O
	}
	am = x
P:
	b2 = m.G1
	if b2 == 0 {
		goto Q
	}
R:
	C = am
	goto u
O:
	o = 0
	bi = m.G1
	if bi == 2 {
		goto S
	}
	at = o
	au = o
	av = o
	ae = o
	L = o
T:
	bs = m.G1
	if bs == 2 {
		goto U
	}
	N = o
V:
	bz = m.G1
	if bz == 0 {
		goto W
	}
	z = at
	O = au
	P = av
X:
	bD = m.G1
	if O != 0 {
		goto Y
	}
	ax = 1
Z:
	if ax != 0 {
		goto aa
	}
	Q = z
ab:
	bI = m.G1
	if bI == 0 {
		goto ac
	}
	R = O
ad:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(N == 1) != 0 {
		goto ae
	}
	A = Q
af:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
	ag = R
	ah = L
ah:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(N == 2) != 0 {
		goto ai
	}
	aD = ae
aj:
	bQ = m.G1
	if bQ == 0 {
		goto ak
	}
al:
	aE = A
am:
	bR = m.G1
	if bR == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aG = 1
	b1 = m.G1
	if b1 == aG {
		q = w
		r = x
		s = n
		t = f
		u = e
		v = aG
		goto a
	}
	am = aF
	goto P
S:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 20
	bm = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	bo = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(y)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(y)+12))
	br = *(*int32)(unsafe.Add(a, uint32(y)+16))
	at = bn
	au = bo
	av = bp
	ae = br
	L = bq
	goto T
d:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = al
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ai
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ae
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 20
	aF = 0
	goto e
U:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	N = by
	goto V
W:
	bA = m.G0
	aw = bA - 16
	m.G0 = aw
	bB = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	bC = Fn4578(m, 24)
	a = m.M
	b = m.StepsLeft
	z = bB
	O = base.B2i32(bC == 0)
	P = aw
	goto X
Y:
	ax = bD
	goto Z
aa:
	bE = m.G1
	ay = 0
	if base.B2i32(bE == ay)|base.B2i32(N == ay) != 0 {
		goto ao
	}
	af = z
ap:
	bH = m.G1
	if bH == 0 {
		aE = af
		goto am
	}
	Q = af
	goto ab
ao:
	m.StepsLeft = b - 1
	bF = Fn4462(m, z, 8199, 24)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		ai = z
		aj = O
		ak = L
		al = 0
		goto d
	}
	af = bF
	goto ap
ac:
	az = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = az
	R = az
	goto ad
ae:
	m.StepsLeft = b - 1
	bK = Fn4461(m, R, Q, 7, 24)
	a = m.M
	b = m.StepsLeft
	aA = 1
	bL = m.G1
	if bL == aA {
		ai = Q
		aj = R
		ak = L
		al = aA
		goto d
	}
	A = bK
	goto af
ag:
	aB = A + 20
	*(*int32)(unsafe.Add(a, uint32(aB))) = 0
	aC = A + 12
	*(*int64)(unsafe.Add(a, uint32(aC))) = 0
	ag = aB
	ah = aC
	goto ah
ai:
	m.StepsLeft = b - 1
	bO = Fn4536(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		ai = A
		aj = ag
		ak = ah
		al = 2
		goto d
	}
	aD = bO
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	*(*int32)(unsafe.Add(a, uint32(ag))) = aD
	goto al
an:
	m.G0 = P + 16
	aF = aE
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	goto R
v:
	b4 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	S = b4
	goto w
x:
	m.StepsLeft = b - 1
	b6 = Fn3076(m, C, S)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		q = S
		r = C
		s = n
		t = f
		u = e
		v = 2
		goto a
	}
	an = b6
	goto y
A:
	D = aH
	U = e
	aI = ad
	goto B
C:
	aJ = b9
	goto D
E:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(i == 3) != 0 {
		goto aq
	}
ar:
	cd = m.G1
	if cd != 0 {
		goto as
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	ce = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = aK
	aM = ce
at:
	g = aL
	p = aM
	goto F
aq:
	m.StepsLeft = b - 1
	Fn7563(m, D)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		q = D
		r = c
		s = d
		t = f
		u = U
		v = 3
		goto a
	}
	goto ar
as:
	aL = D
	aM = U
	goto at
G:
	if p&1040384 != 0 {
		goto au
	}
	cg = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aN = cg
av:
	*(*int32)(unsafe.Add(a, uint32(aN+f<<2))) = c
	if c == 0 {
		V = g
		W = c
		X = d
		Y = p
		goto b
	}
	if c&3 != 0 {
		V = g
		W = c
		X = d
		Y = p
		goto b
	}
	goto H
au:
	aN = g + 16
	goto av
I:
	m.StepsLeft = b - 1
	Fn4466(m, g, c)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		q = g
		r = c
		s = d
		t = f
		u = p
		v = 4
		goto a
	}
	goto J
K:
	m.G0 = K + 16
	m.StepsLeft = b
	return f
L:
	m.StepsLeft = b - 1
	Fn4102(m, E)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		q = E
		r = Z
		s = aa
		t = f
		u = ab
		v = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8058(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, ax, ay, az, aA, aB, h, aC, aD, aE, aF, aG, V, d, i, W int32
	var j, aH, aI, aJ, aK, aL, aM, aN, k, aO, aP, X, u, l, aQ, Y int32
	var Z, aR, aa, ab, G, v, f, aS, w, H, I, aT, ac, aU, aV, ad int32
	var aW, ae, aX, c, aY, J, x, af, K, aZ, a0, a1, ag, n, y, L int32
	var ah, a2, a3, N, a4, a5, a6, a7, a8, O, a9, ba, bb, o, ai, aj int32
	var bc, bd, be, bf, bg, bh, bi, ak, bj, al, bk, z, A, bl, am, P int32
	var bm, bn, e, bo, Q, an, bp, ao, ap, bq, br, bs, bt, bu, bv, R int32
	var bw, bx, by, aq, ar, bz, as, S, bA, p, g, q, r, bB, bC, bD int32
	var at, T, au, av, bE, bF, U, bG, bH, bI, B, C, D, E, F, bJ int32
	var bK, bL, bM, bN, bO, s, bP, bQ, bR int32
	var aw, bS int64
	t = 0
	ax = m.G1
	if ax == 2 {
		goto d
	}
	V = l0
	d = l1
	i = t
	W = t
	j = t
e:
	aH = m.G1
	if aH == 2 {
		goto f
	}
	k = t
g:
	aO = m.G1
	if aO == 0 {
		goto h
	}
	u = V
	l = W
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	G = u
	v = i
	f = j
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	I = G
m:
	aT = m.G1
	ac = 0
	if base.B2i32(aT == ac)|base.B2i32(k == ac) != 0 {
		goto n
	}
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	ad = I
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
	n = ad
	y = d
	L = v
s:
	ah = 1
	a2 = m.G1
	if a2|y == 0 {
		S = n<<(uint(ah)%32) | ah
		goto t
	}
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	as = n
v:
	S = as
t:
	bA = m.G1
	if bA == 0 {
		goto w
	}
	p = S
	g = y
	q = L
	r = f
b:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	bD = m.G1
	if bD == 0 {
		goto z
	}
	at = p
	T = g
	au = q
	av = r
A:
	bE = m.G1
	if bE == 0 {
		goto B
	}
	U = at
C:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(k == 3) != 0 {
		goto D
	}
E:
	bI = m.G1
	if bI == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 20
	aB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = aC
	d = aG
	i = aD
	W = aE
	j = aF
	goto e
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = F
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = E
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 20
	m.StepsLeft = b
	return 0
f:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 4
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	k = aN
	goto g
h:
	aP = m.G0
	X = aP - 16
	m.G0 = X
	u = base.B2i32(d == 0)
	l = X
	goto i
j:
	if u != 0 {
		p = u
		g = d
		q = i
		r = j
		goto b
	}
	Y = d & 3
	if Y != 0 {
		p = Y
		g = d
		q = i
		r = j
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aR = base.B2i32(Z&31 != 12)
	if Z&31 != 12 {
		p = aR
		g = d
		q = i
		r = j
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ab = aa & -2
	G = ab
	v = aa
	f = ab
	goto k
l:
	w = G
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 18084224 {
		ad = w
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if H != 0 {
		w = H
		goto G
	}
	I = H
	goto m
n:
	m.StepsLeft = b - 1
	Fn4018(m, f, 18084224)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		B = I
		C = d
		D = v
		E = f
		F = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ae = d + 20
	if v&1 == 0 {
		goto H
	}
	c = ae
I:
	aY = *(*int32)(unsafe.Add(a, _consts[68]))
	aw = *(*int64)(unsafe.Add(a, uint32(aY+192)))
	J = c + 8
	bS = *(*int64)(unsafe.Add(a, uint32(J)))
	if aw != bS {
		goto J
	}
	K = J
K:
	aZ = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if aZ == 0 {
		at = c
		T = d
		au = K
		av = f
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	ag = a0 + a1
	n = ag
	y = base.B2i32(ag+1073741824 < 0)
	L = K
	goto s
H:
	aX = *(*int32)(unsafe.Add(a, uint32(ae)))
	c = aX
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c
	*(*int64)(unsafe.Add(a, uint32(J))) = aw
	x = c + 44
	*(*int32)(unsafe.Add(a, uint32(c+48))) = x
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = af
	*(*int32)(unsafe.Add(a, uint32(c+40))) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	*(*int32)(unsafe.Add(a, uint32(x))) = x
	K = x
	goto K
u:
	N = 0
	a4 = m.G1
	if a4 == 2 {
		goto L
	}
	o = n
	ai = N
	aj = N
M:
	bc = m.G1
	if bc == 2 {
		goto N
	}
	ak = N
O:
	bj = m.G1
	if bj == 0 {
		goto P
	}
	z = ai
	A = aj
Q:
	bl = m.G1
	am = 0
	if base.B2i32(bl == am)|base.B2i32(ak == am) != 0 {
		goto R
	}
	e = z
S:
	bo = m.G1
	if bo == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = 1
	bz = m.G1
	if bz == ar {
		B = n
		C = y
		D = L
		E = f
		F = ar
		goto a
	}
	as = aq
	goto v
L:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 12
	a8 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	ba = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(O)+8))
	o = a9
	ai = ba
	aj = bb
	goto M
U:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(R))) = o
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = A
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 12
	aq = 0
	goto c
N:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ak = bi
	goto O
P:
	al = o >> 31
	bk = *(*int32)(unsafe.Add(a, _consts[45]))
	z = bk
	A = al ^ o - al
	goto Q
R:
	P = 1
	m.StepsLeft = b - 1
	bm = Fn3251(m, z, P, P)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == P {
		goto U
	}
	e = bm
	goto S
T:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&16384 != 0 {
		goto V
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = A
	ao = Q
	ap = 1
W:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ap
	if o < 0 {
		goto X
	}
Y:
	aq = e
	goto c
V:
	an = Q&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	ao = an
	ap = A
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(e))) = ao & -8193
	goto Y
w:
	m.G0 = l + 16
	m.StepsLeft = b
	return S
x:
	m.StepsLeft = b - 1
	Fn4019(m, g, 16867603)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		B = p
		C = g
		D = q
		E = r
		F = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	bF = *(*int32)(unsafe.Add(a, _consts[5]))
	U = bF
	goto C
D:
	m.StepsLeft = b - 1
	Fn3992(m, U, 16895791, l)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		B = U
		C = T
		D = au
		E = av
		F = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8059(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, az, aA, aB, aC, aD, h, aE, aF, aG, aH, aI, V, d, i, W int32
	var j, aJ, aK, aL, aM, aN, aO, aP, k, aQ, aR, X, u, l, aS, Y int32
	var Z, aT, aa, ab, G, v, f, aU, w, H, I, aV, ac, aW, aX, ad int32
	var aY, ae, aZ, c, a0, J, x, af, K, a1, ag, y, n, L, a2, ah int32
	var ai, a3, N, a4, a5, a6, a7, a8, O, a9, ba, bb, o, aj, ak, bc int32
	var bd, be, bf, bg, bh, bi, al, bj, am, bk, z, A, bl, an, P, bm int32
	var bn, e, bo, Q, ao, bp, ap, aq, bq, br, bs, bt, bu, bv, R, bw int32
	var bx, by, ar, as, bz, at, au, S, bA, p, g, q, r, bB, bC, bD int32
	var av, T, aw, ax, bE, bF, U, bG, bH, bI, B, C, D, E, F, bJ int32
	var bK, bL, bM, bN, bO, s, bP, bQ, bR int32
	var ay, bS int64
	t = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	V = l0
	d = l1
	i = t
	W = t
	j = t
e:
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	k = t
g:
	aQ = m.G1
	if aQ == 0 {
		goto h
	}
	u = V
	l = W
i:
	aS = m.G1
	if aS == 0 {
		goto j
	}
	G = u
	v = i
	f = j
k:
	aU = m.G1
	if aU == 0 {
		goto l
	}
	I = G
m:
	aV = m.G1
	ac = 0
	if base.B2i32(aV == ac)|base.B2i32(k == ac) != 0 {
		goto n
	}
o:
	aX = m.G1
	if aX == 0 {
		goto p
	}
	ad = I
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
	y = ad
	n = d
	L = v
s:
	a2 = m.G1
	if a2|y == 0 {
		goto t
	}
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
	at = n
v:
	au = y
	S = at
w:
	bA = m.G1
	if bA == 0 {
		goto x
	}
	p = au
	g = S
	q = L
	r = f
b:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(k == 2) != 0 {
		goto y
	}
z:
	bD = m.G1
	if bD == 0 {
		goto A
	}
	av = p
	T = g
	aw = q
	ax = r
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
	U = av
D:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
F:
	bI = m.G1
	if bI == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	V = aE
	d = aI
	i = aF
	W = aG
	j = aH
	goto e
a:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = F
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = E
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 20
	m.StepsLeft = b
	return 0
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	k = aP
	goto g
h:
	aR = m.G0
	X = aR - 16
	m.G0 = X
	u = base.B2i32(d == 0)
	l = X
	goto i
j:
	if u != 0 {
		p = u
		g = d
		q = i
		r = j
		goto b
	}
	Y = d & 3
	if Y != 0 {
		p = Y
		g = d
		q = i
		r = j
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = base.B2i32(Z&31 != 12)
	if Z&31 != 12 {
		p = aT
		g = d
		q = i
		r = j
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ab = aa & -2
	G = ab
	v = aa
	f = ab
	goto k
l:
	w = G
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 18084224 {
		ad = w
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if H != 0 {
		w = H
		goto H
	}
	I = H
	goto m
n:
	m.StepsLeft = b - 1
	Fn4018(m, f, 18084224)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		B = I
		C = d
		D = v
		E = f
		F = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ae = d + 20
	if v&1 == 0 {
		goto I
	}
	c = ae
J:
	a0 = *(*int32)(unsafe.Add(a, _consts[68]))
	ay = *(*int64)(unsafe.Add(a, uint32(a0+192)))
	J = c + 8
	bS = *(*int64)(unsafe.Add(a, uint32(J)))
	if ay != bS {
		goto K
	}
	K = J
L:
	a1 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if a1 == 0 {
		av = c
		T = d
		aw = K
		ax = f
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+52)))
	y = base.B2i32(ag+1073741824 < 0)
	n = ag
	L = K
	goto s
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(ae)))
	c = aZ
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c
	*(*int64)(unsafe.Add(a, uint32(J))) = ay
	x = c + 44
	*(*int32)(unsafe.Add(a, uint32(c+48))) = x
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = af
	*(*int32)(unsafe.Add(a, uint32(c+40))) = af
	*(*int32)(unsafe.Add(a, uint32(c))) = c
	*(*int32)(unsafe.Add(a, uint32(x))) = x
	K = x
	goto L
t:
	ah = 1
	ai = n << (uint(ah) % 32)
	au = ai
	S = ai | ah
	goto w
u:
	N = 0
	a4 = m.G1
	if a4 == 2 {
		goto M
	}
	o = n
	aj = N
	ak = N
N:
	bc = m.G1
	if bc == 2 {
		goto O
	}
	al = N
P:
	bj = m.G1
	if bj == 0 {
		goto Q
	}
	z = aj
	A = ak
R:
	bl = m.G1
	an = 0
	if base.B2i32(bl == an)|base.B2i32(al == an) != 0 {
		goto S
	}
	e = z
T:
	bo = m.G1
	if bo == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	as = 1
	bz = m.G1
	if bz == as {
		B = y
		C = n
		D = L
		E = f
		F = as
		goto a
	}
	at = ar
	goto v
M:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 12
	a8 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(O)))
	ba = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(O)+8))
	o = a9
	aj = ba
	ak = bb
	goto N
V:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(R))) = o
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = A
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 12
	ar = 0
	goto c
O:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	al = bi
	goto P
Q:
	am = o >> 31
	bk = *(*int32)(unsafe.Add(a, _consts[45]))
	z = bk
	A = am ^ o - am
	goto R
S:
	P = 1
	m.StepsLeft = b - 1
	bm = Fn3251(m, z, P, P)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == P {
		goto V
	}
	e = bm
	goto T
U:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&16384 != 0 {
		goto W
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e+16)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = A
	ap = Q
	aq = 1
X:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = aq
	if o < 0 {
		goto Y
	}
Z:
	ar = e
	goto c
W:
	ao = Q&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	ap = ao
	aq = A
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(e))) = ap & -8193
	goto Z
x:
	m.G0 = l + 16
	m.StepsLeft = b
	return S
y:
	m.StepsLeft = b - 1
	Fn4019(m, g, 16867603)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		B = p
		C = g
		D = q
		E = r
		F = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	bF = *(*int32)(unsafe.Add(a, _consts[5]))
	U = bF
	goto D
E:
	m.StepsLeft = b - 1
	Fn3992(m, U, 16895791, l)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		B = U
		C = T
		D = aw
		E = ax
		F = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, an, ao, j, d int32
	var f, i, R, n, o, ap, aq, ar, as, at, au, av, s, aw, ax, S int32
	var A, c, ay, az, aA, T, U, V, p, t, aB, B, W, aC, X, aD int32
	var aE, aF, Y, aG, g, Z, aH, C, aI, aa, D, E, ab, u, F, G int32
	var H, aJ, aK, ac, aL, I, aM, q, v, w, x, y, aN, aO, aP, J int32
	var K, L, N, O, P, aQ, aR, aS, aT, aU, aV, h, aW, aX, aY int32
	var aZ, r, a0, k, a1, z, Q int64
	l = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	j = l0
	d = l1
	f = l2
	i = l3
	R = l
	n = l
	o = l
	r = 0
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	s = l
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	A = l
	c = R
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	V = A
	p = n
	t = o
	k = r
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
l:
	aC = m.G1
	X = 0
	if base.B2i32(aC == X)|base.B2i32(s == X) != 0 {
		goto m
	}
n:
	aE = m.G1
	if aE == 0 {
		goto o
	}
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	u = d
	F = f
	G = i
	H = t
r:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	I = u
t:
	aM = m.G1
	if aM == 0 {
		goto u
	}
	q = I
	v = F
	w = G
	x = p
	y = H
	z = k
a:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(s == 2) != 0 {
		goto v
	}
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 36
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aZ = *(*int64)(unsafe.Add(a, uint32(e)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+32))
	j = ai
	d = aj
	f = ak
	i = al
	R = am
	n = ao
	o = an
	r = aZ
	goto d
b:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = P
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = O
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = N
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 36
	m.StepsLeft = b
	return 0
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	s = av
	goto f
g:
	ax = m.G0
	S = ax - 32
	m.G0 = S
	A = base.B2i32(d == 0)
	c = S
	goto h
i:
	if A != 0 {
		q = d
		v = f
		w = i
		x = n
		y = o
		z = r
		goto a
	}
	if d&3 != 0 {
		q = d
		v = f
		w = i
		x = n
		y = o
		z = r
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if az&31 != 12 {
		q = d
		v = f
		w = i
		x = n
		y = o
		z = r
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[68]))
	a0 = *(*int64)(unsafe.Add(a, uint32(aA+192)))
	T = *(*int32)(unsafe.Add(a, uint32(d+16)))
	U = T & -2
	V = U
	p = U
	t = T
	k = a0
	goto j
k:
	B = V
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 18084288 {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if W != 0 {
		B = W
		goto y
	}
	goto l
m:
	m.StepsLeft = b - 1
	Fn4018(m, p, 18084288)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		J = d
		K = f
		L = i
		N = p
		O = t
		Q = k
		P = 0
		goto b
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Y = d + 20
	if t&1 == 0 {
		goto z
	}
	g = Y
A:
	Z = g + 8
	a1 = *(*int64)(unsafe.Add(a, uint32(Z)))
	if k != a1 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	aH = *(*int32)(unsafe.Add(a, uint32(j+28)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aH
	C = *(*int32)(unsafe.Add(a, uint32(j+24)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[107]))))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	aa = g + 4
	D = *(*int32)(unsafe.Add(a, uint32(aa)))
	E = c + 12
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(aa))) = E
	if int32(uint32(aI)>>3)&1 != 0 {
		goto D
	}
	ab = C
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ab
	u = c + 20
	F = C
	G = D
	H = E
	goto r
z:
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	g = aG
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(g+4))) = g
	*(*int64)(unsafe.Add(a, uint32(Z))) = k
	*(*int32)(unsafe.Add(a, uint32(g))) = g
	goto C
D:
	ab = 0
	goto E
s:
	m.StepsLeft = b - 1
	aK = Fn4148(m, j, 4411, u, 4412, c)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aL = m.G1
	if aL == ac {
		J = u
		K = F
		L = G
		N = p
		O = H
		Q = k
		P = ac
		goto b
	}
	I = aK
	goto t
u:
	m.G0 = c + 32
	m.StepsLeft = b
	return I
v:
	m.StepsLeft = b - 1
	Fn4019(m, q, 16831227)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		J = q
		K = v
		L = w
		N = x
		O = y
		Q = z
		P = 2
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8148(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, a9, ba, bb, bc, bd, t, be, bf, bg, bh, bi, i, j, W, aq int32
	var X, bj, bk, bl, bm, bn, bo, bp, e, bq, br, ar, c, bs, as, A int32
	var bt, bu, bv, bw, bx, B, by, bz, bA, bB, f, q, u, at, bC, bD int32
	var bE, bF, bG, bH, bI, Y, bJ, r, bK, bL, au, av, aw, C, D, bM int32
	var Z, ax, bN, ay, bO, bP, bQ, az, bR, aA, E, F, bS, bT, aa, bU int32
	var aB, bV, bW, aC, aD, aE, aF, bX, bY, bZ, b0, b1, b2, G, b3, b4 int32
	var b5, aG, b6, d, b7, b8, aH, ab, aI, b9, ca, H, cb, cc, g, cd int32
	var ce, I, cf, ac, cg, ch, ci, cj, ck, ad, cl, cm, cn, J, aJ, ae int32
	var co, cp, cq, cr, cs, ct, cu, K, cv, cw, aK, s, cx, aL, aM, cy int32
	var cz, v, cA, cB, cC, aN, w, L, aO, cD, cE, cF, aP, cG, aQ, af int32
	var cH, N, cI, aR, cJ, cK, aS, aT, cL, ag, ah, ai, cM, cN, cO, cP int32
	var cQ, cR, aj, cS, cT, cU, aU, aV, cV, h, cW, cX, cY, aW, cZ, c0 int32
	var ak, al, am, O, c1, c2, c3, an, P, Q, c4, c5, R, c6, c7, c8 int32
	var x, S, ao, c9, da, aX, db, dc, dd, de, df, dg, dh, aY, di, dj int32
	var dk, dl, dm, dn, do, aZ, dp, dq, T, dr, a0, a1, ds, dt, a2, du int32
	var dv, dw, dx, dy, dz, a3, dA, dB, dC, dD, dE, a4, dF, U, dG, V int32
	var dH, dI, dJ, a5, a6, a7, a8, dK, dL, ap, dM, dN, dO, k, l, n int32
	var o, p, dP, dQ, dR, dS, dT, dU, y, dV, dW, dX int32
	var dY int64
	z = 0
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	i = l0
	j = l1
	W = z
	aq = z
	X = z
j:
	bj = m.G1
	if bj == 2 {
		goto k
	}
	e = z
l:
	bq = m.G1
	if bq == 0 {
		goto m
	}
	c = aq
n:
	bs = m.G1
	as = 0
	if base.B2i32(bs == as)|base.B2i32(e == as) != 0 {
		goto o
	}
	d = W
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	H = X
r:
	cb = m.G1
	if cb == 0 {
		goto s
	}
	g = H
t:
	cd = m.G1
	if cd == 0 {
		goto u
	}
	I = i
v:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	h = I
x:
	cW = m.G1
	if cW == 0 {
		goto y
	}
	al = h
	am = j
	O = d
z:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
B:
	c3 = m.G1
	if c3 == 0 {
		goto C
	}
	an = al
	P = am
	Q = O
d:
	c4 = m.G1
	if c4 == 0 {
		goto D
	}
	R = an
E:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(e == 3) != 0 {
		goto F
	}
G:
	c8 = m.G1
	if c8 == 0 {
		goto H
	}
	x = R
	S = P
	ao = Q
I:
	c9 = m.G1
	if c9 == 0 {
		goto J
	}
K:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	U = ao
M:
	dG = m.G1
	if dG == 0 {
		goto N
	}
	V = S
O:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	dJ = m.G1
	if dJ == 0 {
		goto R
	}
	a5 = x
	a6 = V
	a7 = U
	a8 = g
S:
	dK = m.G1
	if dK == 0 {
		goto T
	}
	ap = a5
U:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 6) != 0 {
		goto V
	}
W:
	dO = m.G1
	if dO == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	bf = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+4))
	i = be
	j = bi
	W = bg
	aq = bf
	X = bh
	goto j
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = p
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 20
	m.StepsLeft = b
	return 0
k:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	e = bp
	goto l
m:
	br = m.G0
	ar = br - 32
	m.G0 = ar
	c = ar
	goto n
o:
	A = 0
	bt = m.G1
	if bt == 2 {
		goto Y
	}
	f = i
	q = 18088272
	u = A
	at = A
Z:
	bC = m.G1
	if bC == 2 {
		goto aa
	}
	Y = A
ab:
	bJ = m.G1
	if bJ != 0 {
		goto ac
	}
	r = base.B2i32(f == 0)
ad:
	bK = m.G1
	if bK == 0 {
		goto ae
	}
	aw = A
	C = u
	D = r
af:
	bM = m.G1
	if bM == 0 {
		goto ag
	}
ah:
	bN = m.G1
	ay = 0
	if base.B2i32(bN == ay)|base.B2i32(Y == ay) != 0 {
		goto ai
	}
aj:
	bP = m.G1
	if bP == 0 {
		goto ak
	}
al:
	bQ = m.G1
	if bQ == 0 {
		goto am
	}
	E = C
	F = D
b:
	bS = m.G1
	if bS == 0 {
		goto an
	}
	aa = q
ao:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(Y == 1) != 0 {
		goto ap
	}
aq:
	bW = m.G1
	if bW == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b6 = m.G1
	if b6 == 1 {
		k = i
		l = j
		n = W
		o = X
		p = 0
		goto a
	}
	d = aG
	goto p
Y:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(B)))
	bz = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	f = by
	q = bz
	u = bB
	at = bA
	goto Z
f:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = aF
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(G))) = f
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = aD
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 16
	aG = 0
	goto e
aa:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	Y = bI
	goto ab
ac:
	r = at
	goto ad
ae:
	if r != 0 {
		E = u
		F = r
		goto b
	}
	if f&3 != 0 {
		E = u
		F = r
		goto b
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if bL&31 != 12 {
		E = u
		F = r
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(f+16)))
	av = au & -2
	aw = av
	C = au
	D = av
	goto af
ag:
	Z = aw
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if q == Z {
		goto al
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Z+52)))
	if ax != 0 {
		Z = ax
		goto as
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4018(m, D, q)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		aC = q
		aD = C
		aE = D
		aF = 0
		goto f
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	az = f + 20
	if C&1 != 0 {
		goto at
	}
	bR = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bR
au:
	aG = aA
	goto e
at:
	aA = az
	goto au
an:
	bT = *(*int32)(unsafe.Add(a, uint32(q)))
	aa = bT
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4019(m, f, aa)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bV = m.G1
	if bV == aB {
		aC = aa
		aD = E
		aE = F
		aF = aB
		goto f
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b8 = m.G0
	aH = 16
	ab = b8 - aH
	m.G0 = ab
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aI
	b9 = *(*int32)(unsafe.Add(a, uint32(aI+8)))
	m.StepsLeft = b - 1
	ca = Fn8587(m, b9)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + aH
	H = base.B2i32(base.B2i32(ca != 0) == 0)
	goto r
s:
	if H != 0 {
		a5 = i
		a6 = j
		a7 = d
		a8 = H
		goto S
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d+236)))
	g = cc
	goto t
u:
	switch g {
	case 0:
		x = i
		S = j
		ao = d
		goto I
	case 1:
	default:
		an = i
		P = j
		Q = d
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d+224)))
	I = ce
	goto v
w:
	ac = 0
	cg = m.G1
	if cg == 2 {
		goto av
	}
	J = I
	aJ = ac
	ae = ac
aw:
	co = m.G1
	if co == 2 {
		goto ax
	}
	K = ac
ay:
	cv = m.G1
	if cv == 0 {
		goto az
	}
	s = aJ
aA:
	cx = m.G1
	aL = 0
	if base.B2i32(cx == aL)|base.B2i32(K == aL) != 0 {
		goto aB
	}
	v = J
aC:
	cA = m.G1
	if cA == 0 {
		goto aD
	}
	w = v
	L = ae
aE:
	aO = 1
	cD = m.G1
	if cD|L == 0 {
		af = w<<(uint(aO)%32) | aO
		goto aF
	}
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(K == 1) != 0 {
		goto aG
	}
	aQ = w
aH:
	af = aQ
aF:
	cH = m.G1
	if cH == 0 {
		goto aI
	}
	N = af
aJ:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(K == 2) != 0 {
		goto aK
	}
	aS = N
aL:
	aT = aS
aM:
	cL = m.G1
	if cL == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aV = 1
	cV = m.G1
	if cV == aV {
		k = I
		l = j
		n = d
		o = g
		p = aV
		goto a
	}
	h = aU
	goto x
av:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 12
	ck = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(ad)))
	cm = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	J = cl
	aJ = cn
	ae = cm
	goto aw
c:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = ai
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ag
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ah
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	aU = 0
	goto g
ax:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	K = cu
	goto ay
az:
	cw = m.G0
	aK = cw - 16
	m.G0 = aK
	s = aK
	goto aA
aB:
	aM = 0
	m.StepsLeft = b - 1
	cy = Fn6428(m, J, aM)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		ag = J
		ah = ae
		ai = aM
		goto c
	}
	v = cy
	goto aC
aD:
	if v == 0 {
		aT = 2
		goto aM
	}
	m.StepsLeft = b - 1
	cB = Fn5666(m, v)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(v+4)))
	aN = *(*int32)(unsafe.Add(a, uint32(cC+36)))
	w = aN
	L = base.B2i32(aN+1073741824 < 0)
	goto aE
aG:
	m.StepsLeft = b - 1
	cF = Fn3268(m, w)
	a = m.M
	b = m.StepsLeft
	aP = 1
	cG = m.G1
	if cG == aP {
		ag = w
		ah = L
		ai = aP
		goto c
	}
	aQ = cF
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = af
	N = s + 8
	goto aJ
aK:
	aR = 2
	m.StepsLeft = b - 1
	cJ = Fn3067(m, aR, N)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		ag = N
		ah = L
		ai = aR
		goto c
	}
	aS = cJ
	goto aL
aN:
	m.G0 = s + 16
	aU = aT
	goto g
y:
	cX = base.B2i32(h == 2)
	if h == 2 {
		an = h
		P = cX
		Q = d
		goto d
	}
	cY = *(*int32)(unsafe.Add(a, _consts[108]))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	cZ = base.B2i32(aW&32 == 0)
	if aW&32 == 0 {
		goto aO
	}
	ak = h + 12
aP:
	dY = *(*int64)(unsafe.Add(a, uint32(ak)))
	*(*int64)(unsafe.Add(a, uint32(c))) = dY
	al = ak
	am = cZ
	O = cY
	goto z
aO:
	c0 = *(*int32)(unsafe.Add(a, uint32(h+20)))
	ak = c0
	goto aP
A:
	m.StepsLeft = b - 1
	Fn3992(m, O, 16993789, c)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		k = al
		l = am
		n = O
		o = g
		p = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	c5 = *(*int32)(unsafe.Add(a, _consts[108]))
	R = c5
	goto E
F:
	m.StepsLeft = b - 1
	Fn3992(m, R, 16903584, 0)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		k = R
		l = P
		n = Q
		o = g
		p = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	goto K
L:
	aX = 0
	db = m.G1
	if db == 2 {
		goto aQ
	}
	aY = aX
aR:
	di = m.G1
	if di == 2 {
		goto aS
	}
	aZ = aX
aT:
	dp = m.G1
	if dp == 0 {
		goto aU
	}
	T = aY
aV:
	dr = m.G1
	a0 = 0
	if base.B2i32(dr == a0)|base.B2i32(aZ == a0) != 0 {
		goto aW
	}
	a2 = T
aX:
	du = m.G1
	if du == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dF = m.G1
	if dF == 1 {
		k = x
		l = S
		n = ao
		o = g
		p = 4
		goto a
	}
	U = a4
	goto M
aQ:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	aY = dh
	goto aR
aZ:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = a1
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + a3
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = T
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE + a3
	a4 = 0
	goto h
aS:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	aZ = do
	goto aT
aU:
	dq = *(*int32)(unsafe.Add(a, _consts[53]))
	T = dq
	goto aV
aW:
	a1 = 0
	m.StepsLeft = b - 1
	ds = Fn6415(m, T, a1)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		goto aZ
	}
	a2 = ds
	goto aX
aY:
	a4 = a2
	goto h
N:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	V = c + 12
	goto O
P:
	m.StepsLeft = b - 1
	Fn8082(m, x, V)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		k = x
		l = V
		n = U
		o = g
		p = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	dL = *(*int32)(unsafe.Add(a, _consts[108]))
	ap = dL
	goto U
V:
	m.StepsLeft = b - 1
	Fn3992(m, ap, 16854516, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		k = ap
		l = a6
		n = a7
		o = a8
		p = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, aC, aD, aE, aF, aG, q, aH, aI, aJ, aK, aL, x, e, d, V int32
	var W, aM, aN, aO, aP, aQ, aR, aS, f, aT, aU, X, y, h, aV, Y int32
	var aW, Z, aa, aX, aY, aZ, a0, a1, ab, a2, a3, r, ac, a4, a5, a6 int32
	var a7, a8, a9, ba, ad, bb, bc, I, bd, ae, be, bf, af, bg, bh, bi int32
	var bj, bk, bl, bm, ag, bn, bo, bp, ah, bq, J, br, i, bs, bt, s int32
	var ai, bu, aj, bv, bw, bx, by, bz, ak, bA, bB, t, al, bC, bD, bE int32
	var bF, bG, bH, bI, am, bJ, bK, K, bL, an, bM, bN, ao, bO, bP, bQ int32
	var bR, bS, bT, bU, ap, bV, bW, bX, aq, ar, bY, u, bZ, b0, b1, as int32
	var b2, c, g, b3, at, v, z, b4, au, L, b5, av, A, j, B, b6 int32
	var N, O, b7, b8, C, b9, ca, cb, cc, aw, cd, ce, ax, ay, cf, cg int32
	var D, ch, E, P, Q, ci, cj, az, ck, cl, R, cm, F, S, T, cn int32
	var co, cp, aA, cq, cr, aB, U, cs, ct, G, cu, k, l, n, o, p int32
	var cv, cw, cx, cy, cz, cA, w, cB, cC, cD int32
	H = 0
	aC = m.G1
	if aC == 2 {
		goto j
	}
	x = l0
	e = l1
	d = l2
	V = H
	W = H
k:
	aM = m.G1
	if aM == 2 {
		goto l
	}
	f = H
m:
	aT = m.G1
	if aT == 0 {
		goto n
	}
	y = V
	h = W
o:
	aV = m.G1
	if y != 0 {
		goto p
	}
	Y = 1
q:
	if Y != 0 {
		goto r
	}
	i = x
s:
	bs = m.G1
	bt = m.G1
	if bt != 0 {
		goto t
	}
	s = base.B2i32(i != e)
u:
	if s != 0 {
		goto v
	}
	ai = 1
w:
	if ai != 0 {
		goto x
	}
	c = i
	g = e
y:
	b3 = m.G1
	if b3 == 0 {
		goto z
	}
	j = g
	B = s
A:
	b6 = m.G1
	if b6 == 0 {
		goto B
	}
	O = B
C:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
E:
	C = O
d:
	b9 = m.G1
	if b9 == 0 {
		goto F
	}
G:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	aw = j
I:
	cd = m.G1
	if cd == 0 {
		goto J
	}
	E = aw
	P = d
	Q = C
K:
	ci = m.G1
	if ci == 0 {
		goto L
	}
	F = E
	S = P
	T = Q
M:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(f == 5) != 0 {
		goto N
	}
	aA = F
O:
	cq = m.G1
	if cq == 0 {
		goto P
	}
	aB = aA
Q:
	U = aB
e:
	cs = m.G1
	if cs == 0 {
		goto R
	}
S:
	G = c
c:
	cu = m.G1
	if cu == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 20
	aG = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+4))
	x = aH
	e = aL
	d = aI
	V = aJ
	W = aK
	goto k
a:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = p
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = h
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 20
	m.StepsLeft = b
	return 0
l:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	f = aS
	goto m
n:
	aU = m.G0
	X = aU - 16
	m.G0 = X
	y = base.B2i32(0 <= d)
	h = X
	goto o
p:
	Y = aV
	goto q
r:
	aW = m.G1
	Z = 0
	if base.B2i32(aW == Z)|base.B2i32(f == Z) != 0 {
		goto U
	}
	J = x
V:
	br = m.G1
	if br == 0 {
		G = J
		goto c
	}
	i = J
	goto s
U:
	aa = 0
	aX = m.G1
	if aX == 2 {
		goto W
	}
	r = e
	ac = aa
X:
	a4 = m.G1
	if a4 == 2 {
		goto Y
	}
	ad = aa
Z:
	bb = m.G1
	if bb == 0 {
		goto aa
	}
	I = ac
ab:
	bd = m.G1
	ae = 0
	if base.B2i32(bd == ae)|base.B2i32(ad == ae) != 0 {
		goto ac
	}
	af = r
ad:
	bg = m.G1
	if bg == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bq = m.G1
	if bq == 1 {
		k = x
		l = e
		n = d
		o = y
		p = 0
		goto a
	}
	J = ah
	goto V
W:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	r = a2
	ac = a3
	goto X
af:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = r
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = I
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 8
	ah = 0
	goto f
Y:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ad = ba
	goto Z
aa:
	m.StepsLeft = b - 1
	bc = Fn6056(m, r)
	a = m.M
	b = m.StepsLeft
	I = bc
	goto ab
ac:
	m.StepsLeft = b - 1
	be = Fn7556(m, I, r)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto af
	}
	af = be
	goto ad
ae:
	ah = af
	goto f
t:
	s = y
	goto u
v:
	ai = bs
	goto w
x:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(f == 1) != 0 {
		goto ag
	}
	u = i
ah:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 2) != 0 {
		goto ai
	}
	as = e
aj:
	b2 = m.G1
	if b2 == 0 {
		G = u
		goto c
	}
	c = u
	g = as
	goto y
ag:
	aj = 0
	bv = m.G1
	if bv == 2 {
		goto ak
	}
	t = i
	al = aj
al:
	bC = m.G1
	if bC == 2 {
		goto am
	}
	am = aj
an:
	bJ = m.G1
	if bJ == 0 {
		goto ao
	}
	K = al
ap:
	bL = m.G1
	an = 0
	if base.B2i32(bL == an)|base.B2i32(am == an) != 0 {
		goto aq
	}
	ao = t
ar:
	bO = m.G1
	if bO == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = 1
	bY = m.G1
	if bY == ar {
		k = i
		l = e
		n = d
		o = s
		p = ar
		goto a
	}
	u = aq
	goto ah
ak:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 8
	bz = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(ak)))
	bB = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	t = bA
	al = bB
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
	ap = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = t
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = K
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 8
	aq = 0
	goto g
am:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	am = bI
	goto an
ao:
	m.StepsLeft = b - 1
	bK = Fn6056(m, t)
	a = m.M
	b = m.StepsLeft
	K = bK
	goto ap
aq:
	m.StepsLeft = b - 1
	bM = Fn7556(m, K, t)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto at
	}
	ao = bM
	goto ar
as:
	aq = ao
	goto g
ai:
	m.StepsLeft = b - 1
	b0 = Fn3596(m, u, d)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		k = u
		l = e
		n = d
		o = s
		p = 2
		goto a
	}
	as = b0
	goto aj
z:
	if g == 0 {
		goto h
	}
	if g&3 != 0 {
		goto h
	}
	v = g + 4
b:
	z = *(*int32)(unsafe.Add(a, uint32(v)))
	if z == 0 {
		goto au
	}
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if b4&8220 != 0 {
		goto av
	}
	av = z
aw:
	A = av
ax:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = A
	j = A
	B = base.B2i32(A == 0)
	goto A
h:
	switch g {
	case 0:
		v = 18723972
		goto b
	default:
	case 2:
		goto ay
	case 6:
		goto az
	}
	if g&1 != 0 {
		goto aA
	}
	at = 18725468
aB:
	v = at
	goto b
az:
	v = 18723968
	goto b
ay:
	v = 18723964
	goto b
aA:
	at = 18723900
	goto aB
au:
	A = 0
	goto ax
av:
	au = z
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(au+20)))
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if b5&8220 != 0 {
		au = L
		goto aC
	}
	av = L
	goto aw
B:
	if B != 0 {
		C = B
		goto d
	}
	N = j & 3
	if N != 0 {
		C = N
		goto d
	}
	O = N
	goto C
D:
	m.StepsLeft = b - 1
	Fn4466(m, c, j)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		k = c
		l = j
		n = d
		o = O
		p = 3
		goto a
	}
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	goto G
H:
	m.StepsLeft = b - 1
	cb = Fn3596(m, c, d)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		k = c
		l = j
		n = d
		o = C
		p = 4
		goto a
	}
	aw = cb
	goto I
J:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ce&48 != 0 {
		G = c
		goto c
	}
	ax = 0
	if d < ax {
		D = ax
		goto i
	}
	ay = d & 16777215
	cf = *(*int32)(unsafe.Add(a, _consts[46]))
	if cf <= ay {
		D = 0
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ay<<4)+uint32(_consts[48])))
	D = cg
i:
	ch = *(*int32)(unsafe.Add(a, uint32(D+12)))
	E = 2097152
	P = D
	Q = base.B2i32(ch != 1)
	goto K
L:
	if Q != 0 {
		U = E
		goto e
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(P+71))))
	if cj&1 != 0 {
		U = E
		goto e
	}
	az = c + 16
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ck&32 != 0 {
		goto aD
	}
	R = az
aE:
	cm = *(*int32)(unsafe.Add(a, uint32(c+12)))
	F = R + cm
	S = R
	T = h + 12
	goto M
aD:
	cl = *(*int32)(unsafe.Add(a, uint32(az)))
	R = cl
	goto aE
N:
	m.StepsLeft = b - 1
	co = Fn7538(m, S, F, 0, T)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		k = c
		l = F
		n = S
		o = T
		p = 5
		goto a
	}
	aA = co
	goto O
P:
	cr = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aB = cr
	goto Q
R:
	ct = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ct&-3145729 | U
	goto S
T:
	m.G0 = h + 16
	m.StepsLeft = b
	return G
}
func Fn8634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, T, U, V, W, X, e, Y, Z, aa, ab, ac, ad, ae, n, c int32
	var d, f, H, I, t, af, ag, ah, ai, aj, ak, al, o, am, u, J int32
	var K, i, an, p, q, ao, L, ap, aq, r, ar, s, as, N, h, at int32
	var v, j, au, w, av, aw, k, ax, ay, O, az, aA, P, aB, aC, Q int32
	var x, y, z, aD, aE, aF, A, aG, R, S, aH, B, C, D, E, F int32
	var G, aI, aJ, aK, aL, aM, aN, g, aO, aP, aQ int32
	l = 0
	T = m.G1
	if T == 2 {
		goto e
	}
	n = l0
	c = l1
	d = l2
	f = l3
	H = l
	I = l
	t = l
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	o = l
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	p = H
	q = I
j:
	ao = m.G1
	L = 0
	if base.B2i32(ao == L)|base.B2i32(o == L) != 0 {
		goto k
	}
	r = p
l:
	ar = m.G1
	if ar != 0 {
		goto m
	}
	s = base.B2i32(r != -1)
n:
	as = m.G1
	if as == 0 {
		goto o
	}
	v = r
	j = q
p:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(o == 1) != 0 {
		goto q
	}
	k = v
r:
	ax = m.G1
	if ax == 0 {
		goto s
	}
	x = d
	y = f
	z = k
t:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(o == 2) != 0 {
		goto u
	}
	A = c
v:
	aG = m.G1
	if aG == 0 {
		goto w
	}
	R = z
x:
	S = R
y:
	aH = m.G1
	if aH == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 28
	X = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = Y
	c = ae
	d = Z
	f = aa
	H = ab
	I = ac
	t = ad
	goto f
c:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = G
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 4
	aN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = F
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ + 28
	m.StepsLeft = b
	return 0
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	o = al
	goto h
i:
	u = 0
	J = base.B2i32(c == u) | base.B2i32(c&3 != u)
	if J == u {
		goto A
	}
	switch c {
	case 0:
		i = 18723972
		goto a
	default:
	case 2:
		goto B
	case 6:
		goto C
	}
	if c&1 != 0 {
		goto D
	}
	K = 18725468
E:
	i = K
a:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	p = an
	q = J
	goto j
A:
	i = c + 4
	goto a
C:
	i = 18723968
	goto a
B:
	i = 18723964
	goto a
D:
	K = 18723900
	goto E
k:
	m.StepsLeft = b - 1
	ap = Fn8731(m, n, p, c, d, f)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		B = d
		C = f
		D = p
		E = q
		F = t
		G = 0
		goto c
	}
	r = ap
	goto l
m:
	s = t
	goto n
o:
	if s != 0 {
		S = r
		goto y
	}
	if q == 0 {
		goto F
	}
	switch c {
	case 0:
		h = 18723972
		goto b
	default:
	case 2:
		goto G
	case 6:
		goto H
	}
	if c&1 != 0 {
		goto I
	}
	N = 18725468
J:
	h = N
b:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	v = h
	j = at
	goto p
F:
	h = c + 4
	goto b
H:
	h = 18723968
	goto b
G:
	h = 18723964
	goto b
I:
	N = 18723900
	goto J
q:
	w = 1
	m.StepsLeft = b - 1
	av = Fn8635(m, j, d, 0, w)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == w {
		B = d
		C = f
		D = v
		E = j
		F = s
		G = w
		goto c
	}
	k = av
	goto r
s:
	if k == 0 {
		goto d
	}
	if f == 0 {
		goto K
	}
L:
	O = 8
	az = *(*int32)(unsafe.Add(a, uint32(k+O)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	m.StepsLeft = b
	return base.B2i32(aA&15 != O)
d:
	if f != 0 {
		goto M
	}
	P = 0
N:
	aB = base.B2i32(d&1 == 0)
	if d&1 == 0 {
		goto O
	}
	Q = d<<8 | 14
P:
	x = Q
	y = P
	z = aB
	goto t
K:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if ay&8 != 0 {
		goto d
	}
	goto L
M:
	P = 6
	goto N
O:
	m.StepsLeft = b - 1
	aC = Fn7944(m, d)
	a = m.M
	b = m.StepsLeft
	Q = aC
	goto P
u:
	m.StepsLeft = b - 1
	aE = Fn8732(m, n, j, c, x, y)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		B = x
		C = y
		D = z
		E = j
		F = s
		G = 2
		goto c
	}
	A = aE
	goto v
w:
	R = base.B2i32(A != 10) & base.B2i32(A&-3 != 0)
	goto x
z:
	m.StepsLeft = b
	return S
}
func Fn8786(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, U, V, W, X, Y, g, Z, aa, ab, ac, ad, A, B, C, D int32
	var E, ae, af, ag, ah, ai, aj, ak, r, al, am, s, k, l, F, t int32
	var an, u, v, ao, ap, w, aq, G, n, ar, x, as, H, f, at, I int32
	var au, o, h, c, J, i, e, av, K, aw, ax, ay, p, q, az, L int32
	var N, aA, O, P, aB, aC, aD, y, aE, aF, z, aG, aH, Q, aI, aJ int32
	var R, S, T, aK, aL, aM, aN, aO, aP, j, aQ, aR, aS int32
	var aT int64
	_ = aH
	d = 0
	U = m.G1
	if U == 2 {
		goto e
	}
	A = d
	B = d
	C = d
	D = d
	E = d
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	r = d
h:
	al = m.G1
	if al == 0 {
		goto i
	}
	o = A
	h = B
	c = C
	J = d
	i = D
	e = E
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	p = o
	q = h
l:
	az = m.G1
	L = 0
	if base.B2i32(az == L)|base.B2i32(r == L) != 0 {
		goto m
	}
n:
	O = p
	P = q
o:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	y = P
q:
	aE = m.G1
	if aE == 0 {
		goto r
	}
	z = y
s:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(r == 1) != 0 {
		goto t
	}
b:
	aJ = m.G1
	if aJ == 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
e:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 20
	Y = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(g)+16))
	A = Z
	B = aa
	C = ab
	D = ad
	E = ac
	goto f
c:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = T
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = i
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 20
	m.StepsLeft = b
	return
g:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 4
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	r = ak
	goto h
i:
	am = m.G0
	s = am - 48
	m.G0 = s
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = l
	F = *(*int32)(unsafe.Add(a, uint32(l+8)))
	t = *(*int32)(unsafe.Add(a, uint32(F+16)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if an&2 == k {
		goto w
	}
	G = t
x:
	n = *(*int32)(unsafe.Add(a, uint32(G-8)))
	if n == 0 {
		f = k
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)))
	switch int32(uint32(ar)>>12)&31 - 2 {
	case 0:
		goto y
	default:
		f = k
	case 4:
		goto z
	}
a:
	at = *(*int32)(unsafe.Add(a, uint32(l+28)))
	I = *(*int32)(unsafe.Add(a, uint32(at+12)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(I+20))))
	o = I
	h = f
	c = s
	J = base.B2i32(au&64 == 0)
	i = F
	e = l
	goto j
w:
	u = t
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(u-8)))
	if v == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if ao&126976 != 24576 {
		goto d
	}
	f = v
	goto a
B:
	G = w
	goto x
d:
	ap = *(*int32)(unsafe.Add(a, uint32(u-4)))
	w = ap & -4
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aq&2 == 0 {
		u = w
		goto A
	}
	goto B
y:
	x = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if x == 0 {
		f = k
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if as&126976 == 24576 {
		goto C
	}
	H = 0
D:
	f = H
	goto a
z:
	f = n
	goto a
C:
	H = x
	goto D
k:
	if J != 0 {
		O = o
		P = h
		goto o
	}
	K = 12
	aw = *(*int32)(unsafe.Add(a, uint32(i+K)))
	ax = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+32)))
	aT = *(*int64)(unsafe.Add(a, uint32(h+K)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 10
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 64
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 2
	p = o + 16
	q = c + 4
	goto l
m:
	N = 0
	m.StepsLeft = b - 1
	Fn9100(m, q, p, N)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		R = p
		S = q
		T = N
		goto c
	}
	goto n
p:
	aC = *(*int32)(unsafe.Add(a, uint32(e+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(e+20)))
	y = base.B2i32(aC&(aD^-1) == 0)
	goto q
r:
	if y != 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e+28)))
	z = aF
	goto s
t:
	m.StepsLeft = b - 1
	aH = Fn8012(m, z, 0)
	a = m.M
	b = m.StepsLeft
	Q = 1
	aI = m.G1
	if aI == Q {
		R = O
		S = z
		T = Q
		goto c
	}
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = i + 28
	m.G0 = c + 48
	goto v
}
func Fn8892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bY, bZ, b0, b1, b2, x, b3, b4, b5, b6, b7, b8, aY, c, y int32
	var aZ, z, A, b9, ca, cb, cc, cd, ce, cf, h, cg, ch, a0, N, O int32
	var ci, l, cj, a1, ck, a2, a3, cl, cm, cn, co, cp, cq, cr, a4, cs int32
	var ct, cu, cv, cw, cx, cy, a5, cz, cA, P, cB, a6, cC, cD, au, cE int32
	var cF, cG, cH, cI, cJ, a7, cK, cL, cM, cN, cO, a8, cP, av, cQ, aw int32
	var cR, Q, cS, cT, cU, cV, cW, R, cX, cY, cZ, c0, n, a9, ba, bb int32
	var c1, c2, c3, c4, c5, c6, c7, S, c8, bc, c9, T, da, db, bd, U int32
	var B, V, dc, be, dd, de, o, df, W, dg, dh, bf, di, dj, dk, dl int32
	var dm, bg, dn, ax, ay, az, do, dp, dq, dr, ds, dt, X, du, dv, dw int32
	var bh, bi, dx, aA, dy, bj, Y, dz, aB, bk, aC, bl, dA, bm, d, e int32
	var f, dB, dC, dD, dE, dF, dG, dH, dI, Z, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, bn, dR, dS, bo, dT, dU, dV, dW, dX, dY, bp, dZ, d0, d1 int32
	var d2, d3, bq, d4, E, d5, d6, br, bs, d7, aa, d8, d9, ea, eb, ec int32
	var ab, ed, ee, ef, eg, p, bt, bu, bv, eh, ei, ej, ek, el, em, en int32
	var ac, eo, bw, ep, ad, eq, er, bx, ae, C, af, es, by, et, eu, q int32
	var ev, ag, ew, ex, bz, ey, ez, eA, eB, eC, bA, eD, aD, aE, aF, eE int32
	var eF, eG, eH, eI, eJ, ah, eK, eL, eM, bB, eN, aG, eO, i, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, ai, eX, eY, eZ, e0, e1, e2, e3, e4, bC int32
	var e5, e6, bD, e7, e8, e9, fa, fb, fc, bE, fd, fe, ff, fg, fh, bF int32
	var fi, g, fj, fk, fl, aH, fm, fn, fo, fp, fq, F, fr, fs, ft, fu int32
	var fv, j, G, aI, aJ, aK, fw, fx, fy, fz, fA, fB, fC, aj, fD, ak int32
	var fE, fF, bG, fG, bH, bI, fH, bJ, al, bK, am, H, I, fI, bL, fJ int32
	var fK, k, fL, fM, an, bM, aL, fN, fO, bN, fP, bO, ao, bP, bQ, bR int32
	var fQ, fR, fS, aM, aN, aO, aP, aQ, fT, fU, fV, fW, fX, fY, J, fZ int32
	var f0, f1, bS, f2, bT, bU, bV, f3, aR, aS, bW, bX, aT, aU, ap, aV int32
	var aW, f4, aq, K, ar, as, at, f5, f6, f7, r, s, t, u, v, w int32
	var f8, f9, ga, gb, gc, gd, D, ge, gf, gg int32
	var aX int64
	L = 0
	bY = m.G1
	if bY == 2 {
		goto r
	}
	aY = l0
	c = l1
	y = l2
	aZ = L
	z = L
	A = L
s:
	b9 = m.G1
	if b9 == 2 {
		goto t
	}
	h = L
u:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	N = aY
	O = aZ
w:
	ci = m.G1
	if ci == 0 {
		goto x
	}
	l = N
y:
	cj = m.G1
	if l != 0 {
		goto z
	}
	a1 = 1
A:
	if a1 != 0 {
		goto B
	}
	aw = y
C:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(h == 1) != 0 {
		goto D
	}
	aA = aw
E:
	dy = m.G1
	if dy == 0 {
		aT = l
		aU = c
		ap = aA
		aV = z
		aW = A
		goto h
	}
	bj = l
	Y = aA
F:
	dz = m.G1
	if dz == 0 {
		goto G
	}
	d = bj
	e = z
	f = A
H:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(h == 2) != 0 {
		goto I
	}
	E = Y
J:
	d5 = m.G1
	d6 = m.G1
	if d6 != 0 {
		goto K
	}
	br = base.B2i32(c != 2)
L:
	if br != 0 {
		goto M
	}
	bs = 1
N:
	if bs != 0 {
		goto O
	}
	i = E
P:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(h == 4) != 0 {
		goto Q
	}
	g = c
R:
	fj = m.G1
	if fj == 0 {
		goto S
	}
T:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(h == 5) != 0 {
		goto U
	}
	bT = i
V:
	bU = g
	bV = bT
W:
	f3 = m.G1
	if f3 == 0 {
		goto X
	}
	bW = d
	bX = bU
Y:
	aT = bW
	aU = bX
	ap = bV
	aV = e
	aW = f
h:
	f4 = m.G1
	if f4 == 0 {
		goto Z
	}
	aq = aT
	K = aU
	ar = ap
	as = aV
	at = aW
b:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(h == 6) != 0 {
		goto aa
	}
ab:
	f7 = m.G1
	if f7 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 24
	b2 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aY = b3
	c = b8
	y = b4
	aZ = b5
	z = b6
	A = b7
	goto s
a:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = w
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = v
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 24
	m.StepsLeft = b
	return 0
t:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	h = cf
	goto u
v:
	ch = m.G0
	a0 = ch - 16
	m.G0 = a0
	N = base.B2i32(y != 2)
	O = a0
	goto w
x:
	if N != 0 {
		bj = N
		Y = y
		goto F
	}
	l = base.B2i32(c != 2)
	goto y
z:
	a1 = cj
	goto A
B:
	ck = m.G1
	a2 = 0
	if base.B2i32(ck == a2)|base.B2i32(h == a2) != 0 {
		goto ad
	}
	av = y
ae:
	cQ = m.G1
	if cQ == 0 {
		aT = l
		aU = c
		ap = av
		aV = z
		aW = A
		goto h
	}
	aw = av
	goto C
ad:
	a3 = 0
	cl = m.G1
	if cl == 2 {
		goto af
	}
	a4 = a3
ag:
	cs = m.G1
	if cs == 2 {
		goto ah
	}
	a5 = a3
ai:
	cz = m.G1
	if cz == 0 {
		goto aj
	}
	P = a4
ak:
	cB = m.G1
	a6 = 0
	if base.B2i32(cB == a6)|base.B2i32(a5 == a6) != 0 {
		goto al
	}
	au = P
am:
	cE = m.G1
	if cE == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cP = m.G1
	if cP == 1 {
		r = l
		s = c
		t = y
		u = z
		v = A
		w = 0
		goto a
	}
	av = a8
	goto ae
af:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	a4 = cr
	goto ag
ao:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	a7 = 4
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + a7
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = P
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + a7
	a8 = 0
	goto i
ah:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	a5 = cy
	goto ai
aj:
	cA = *(*int32)(unsafe.Add(a, _consts[13]))
	P = cA
	goto ak
al:
	m.StepsLeft = b - 1
	cC = Fn4462(m, P, 8, 40)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto ao
	}
	au = cC
	goto am
an:
	*(*int64)(unsafe.Add(a, uint32(au+12))) = 2
	a8 = au
	goto i
D:
	Q = 0
	cS = m.G1
	if cS == 2 {
		goto ap
	}
	n = c
	a9 = Q
	ba = Q
	bb = Q
aq:
	c1 = m.G1
	if c1 == 2 {
		goto ar
	}
	S = Q
as:
	c8 = m.G1
	if c8 == 0 {
		goto at
	}
	U = a9
	B = ba
	V = bb
au:
	dc = m.G1
	be = 0
	if base.B2i32(dc == be)|base.B2i32(S == be) != 0 {
		goto av
	}
	o = U
aw:
	df = m.G1
	if df == 0 {
		goto ax
	}
	W = V
ay:
	dg = m.G1
	if dg == 0 {
		goto az
	}
aA:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(S == 1) != 0 {
		goto aB
	}
c:
	dj = m.G1
	if dj == 0 {
		goto aC
	}
aD:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(S == 2) != 0 {
		goto aE
	}
	bg = n
aF:
	dn = m.G1
	if dn == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bi = 1
	dx = m.G1
	if dx == bi {
		r = l
		s = c
		t = aw
		u = z
		v = A
		w = bi
		goto a
	}
	aA = bh
	goto E
ap:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 16
	cW = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(R)))
	cY = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	n = cX
	a9 = c0
	ba = cY
	bb = cZ
	goto aq
d:
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = az
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 4
	dt = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(X))) = n
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ay
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 16
	bh = 0
	goto j
ar:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	S = c7
	goto as
at:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if bc&32768 == 0 {
		goto aH
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(n+28)))
	T = c9
aI:
	da = *(*int32)(unsafe.Add(a, _consts[13]))
	db = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if 4 < uint32(T) {
		goto k
	}
	if uint32(T) <= 2 {
		goto k
	}
	bd = T<<3 + 20
aJ:
	U = bd
	B = db
	V = da
	goto au
aH:
	T = int32(uint32(bc)>>16) & 15
	goto aI
k:
	bd = 40
	goto aJ
av:
	m.StepsLeft = b - 1
	dd = Fn4462(m, V, 8, U)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		ax = U
		ay = V
		az = 0
		goto d
	}
	o = dd
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = B
	W = base.B2i32(B == 0)
	goto ay
az:
	if W != 0 {
		goto c
	}
	if B&3 != 0 {
		goto c
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn4466(m, o, B)
	a = m.M
	b = m.StepsLeft
	bf = 1
	di = m.G1
	if di == bf {
		ax = o
		ay = W
		az = bf
		goto d
	}
	goto c
aC:
	*(*int32)(unsafe.Add(a, uint32(o+16))) = 0
	goto aD
aE:
	m.StepsLeft = b - 1
	dl = Fn4745(m, o, n)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		ax = o
		ay = W
		az = 2
		goto d
	}
	bg = dl
	goto aF
aG:
	bh = bg
	goto j
G:
	aB = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aB
	bk = aB + 8
	aC = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = aC + 28
	bl = aC + 32
	dA = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(aC+4)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bm
	d = bm
	e = aB
	f = dA
	goto H
I:
	dC = m.G1
	if dC == 2 {
		goto aK
	}
	Z = Y
aL:
	dJ = m.G1
	dK = m.G1
	if dK == 2 {
		goto aM
	}
	bn = 0
aN:
	if base.B2i32(dJ == 0)|base.B2i32(bn == 0) != 0 {
		goto aO
	}
	bo = Z
aP:
	dT = m.G1
	if dT == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d4 = m.G1
	if d4 == 1 {
		r = d
		s = c
		t = Y
		u = e
		v = f
		w = 2
		goto a
	}
	E = bq
	goto J
aK:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	Z = dI
	goto aL
aR:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bp = 4
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + bp
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = Z
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + bp
	bq = 0
	goto l
aM:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	bn = dQ
	goto aN
aO:
	m.StepsLeft = b - 1
	dR = Fn6093(m, Z, 8, 16857536, 3409)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto aR
	}
	bo = dR
	goto aP
aQ:
	bq = bo
	goto l
K:
	br = d
	goto L
M:
	bs = d5
	goto N
O:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(h == 3) != 0 {
		goto aS
	}
	aG = E
aT:
	eO = m.G1
	if eO == 0 {
		bU = c
		bV = aG
		goto W
	}
	i = aG
	goto P
aS:
	aa = 0
	d8 = m.G1
	if d8 == 2 {
		goto aU
	}
	p = E
	bt = aa
	bu = aa
	bv = aa
aV:
	eh = m.G1
	if eh == 2 {
		goto aW
	}
	ac = aa
aX:
	eo = m.G1
	if eo == 0 {
		goto aY
	}
	ae = bt
	C = bu
	af = bv
aZ:
	es = m.G1
	by = 0
	if base.B2i32(es == by)|base.B2i32(ac == by) != 0 {
		goto a0
	}
	q = ae
a1:
	ev = m.G1
	if ev == 0 {
		goto a2
	}
	ag = af
a3:
	ew = m.G1
	if ew == 0 {
		goto a4
	}
a5:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(ac == 1) != 0 {
		goto a6
	}
e:
	ez = m.G1
	if ez == 0 {
		goto a7
	}
a8:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(ac == 2) != 0 {
		goto a9
	}
	bA = p
ba:
	eD = m.G1
	if eD == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eN = m.G1
	if eN == 1 {
		r = d
		s = c
		t = E
		u = e
		v = f
		w = 3
		goto a
	}
	aG = bB
	goto aT
aU:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 16
	ec = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(ab)))
	ee = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	eg = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	p = ed
	bt = eg
	bu = ee
	bv = ef
	goto aV
f:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = aF
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = p
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aE
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 16
	bB = 0
	goto m
aW:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 4
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	ac = en
	goto aX
aY:
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if bw&32768 == 0 {
		goto bc
	}
	ep = *(*int32)(unsafe.Add(a, uint32(p+28)))
	ad = ep
bd:
	eq = *(*int32)(unsafe.Add(a, _consts[13]))
	er = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if 4 < uint32(ad) {
		goto n
	}
	if uint32(ad) <= 2 {
		goto n
	}
	bx = ad<<3 + 20
be:
	ae = bx
	C = er
	af = eq
	goto aZ
bc:
	ad = int32(uint32(bw)>>16) & 15
	goto bd
n:
	bx = 40
	goto be
a0:
	m.StepsLeft = b - 1
	et = Fn4462(m, af, 8, ae)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		aD = ae
		aE = af
		aF = 0
		goto f
	}
	q = et
	goto a1
a2:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = C
	ag = base.B2i32(C == 0)
	goto a3
a4:
	if ag != 0 {
		goto e
	}
	if C&3 != 0 {
		goto e
	}
	goto a5
a6:
	m.StepsLeft = b - 1
	Fn4466(m, q, C)
	a = m.M
	b = m.StepsLeft
	bz = 1
	ey = m.G1
	if ey == bz {
		aD = q
		aE = ag
		aF = bz
		goto f
	}
	goto e
a7:
	*(*int32)(unsafe.Add(a, uint32(q+16))) = 0
	goto a8
a9:
	m.StepsLeft = b - 1
	eB = Fn4745(m, q, p)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		aD = q
		aE = ag
		aF = 2
		goto f
	}
	bA = eB
	goto ba
bb:
	bB = bA
	goto m
Q:
	eQ = m.G1
	if eQ == 2 {
		goto bf
	}
	ai = c
bg:
	eX = m.G1
	eY = m.G1
	if eY == 2 {
		goto bh
	}
	bC = 0
bi:
	if base.B2i32(eX == 0)|base.B2i32(bC == 0) != 0 {
		goto bj
	}
	bD = ai
bk:
	e7 = m.G1
	if e7 == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fi = m.G1
	if fi == 1 {
		r = d
		s = c
		t = i
		u = e
		v = f
		w = 4
		goto a
	}
	g = bF
	goto R
bf:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 4
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	ai = eW
	goto bg
bm:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bE = 4
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + bE
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = ai
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + bE
	bF = 0
	goto o
bh:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	bC = e4
	goto bi
bj:
	m.StepsLeft = b - 1
	e5 = Fn6093(m, ai, 8, 16857536, 3409)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto bm
	}
	bD = e5
	goto bk
bl:
	bF = bD
	goto o
S:
	if g == 0 {
		aq = d
		K = g
		ar = i
		as = e
		at = f
		goto b
	}
	if g&3 != 0 {
		aq = d
		K = g
		ar = i
		as = e
		at = f
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(g)))
	if fk&31 != 8 {
		aq = d
		K = g
		ar = i
		as = e
		at = f
		goto b
	}
	goto T
U:
	aH = 0
	fm = m.G1
	if fm == 2 {
		goto bn
	}
	j = g
	G = i
	aI = 1
	aJ = aH
	aK = aH
bo:
	fw = m.G1
	if fw == 2 {
		goto bp
	}
	aj = aH
bq:
	fD = m.G1
	if fD != 0 {
		goto br
	}
	ak = base.B2i32(aI == 0)
bs:
	fE = m.G1
	if fE == 0 {
		goto bt
	}
	am = ak
	H = aJ
	I = aK
bu:
	fI = m.G1
	bL = 0
	if base.B2i32(fI == bL)|base.B2i32(aj == bL) != 0 {
		goto bv
	}
	k = am
bw:
	fL = m.G1
	if fL == 0 {
		goto bx
	}
	aL = H
by:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(aj == 1) != 0 {
		goto bz
	}
	bO = j
bA:
	ao = bO
	bP = k
	bQ = aL
	bR = I
bB:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(aj == 2) != 0 {
		goto bC
	}
bD:
	fS = m.G1
	if fS == 0 {
		goto bE
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	f2 = m.G1
	if f2 == 1 {
		r = d
		s = g
		t = i
		u = e
		v = f
		w = 5
		goto a
	}
	bT = bS
	goto V
bn:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 20
	fq = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(F)))
	fs = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fu = *(*int32)(unsafe.Add(a, uint32(F)+16))
	fv = *(*int32)(unsafe.Add(a, uint32(F)+4))
	j = fr
	G = fv
	aI = fs
	aJ = ft
	aK = fu
	goto bo
g:
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = aQ
	fV = m.G2
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fX + 4
	fY = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aM
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aP
	fZ = m.G2
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f1 + 20
	bS = 0
	goto p
bp:
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz - 4
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	aj = fC
	goto bq
br:
	ak = aI
	goto bs
bt:
	if ak != 0 {
		ao = j
		bP = ak
		bQ = aJ
		bR = aK
		goto bB
	}
	fF = *(*int32)(unsafe.Add(a, _consts[13]))
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if bG&32768 == 0 {
		goto bF
	}
	fG = *(*int32)(unsafe.Add(a, uint32(j+28)))
	bH = fG
bG:
	bI = *(*int32)(unsafe.Add(a, uint32(G)))
	if bI&32768 == 0 {
		goto bH
	}
	fH = *(*int32)(unsafe.Add(a, uint32(G+28)))
	bJ = fH
bI:
	al = bH + bJ
	if 4 < uint32(al) {
		goto q
	}
	if uint32(al) <= 2 {
		goto q
	}
	bK = al<<3 + 20
bJ:
	am = bK
	H = al
	I = fF
	goto bu
q:
	bK = 40
	goto bJ
bF:
	bH = int32(uint32(bG)>>16) & 15
	goto bG
bH:
	bJ = int32(uint32(bI)>>16) & 15
	goto bI
bv:
	m.StepsLeft = b - 1
	fJ = Fn4462(m, I, 8, am)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		aM = j
		aN = am
		aO = H
		aP = I
		aQ = 0
		goto g
	}
	k = fJ
	goto bw
bx:
	*(*int64)(unsafe.Add(a, uint32(k+12))) = 2
	if 5 <= uint32(H) {
		goto bK
	}
	bM = H
bL:
	aL = bM
	goto by
bK:
	fM = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = fM | 32768
	an = k + 16
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = aX
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(an))) = aX
	bM = an
	goto bL
bz:
	m.StepsLeft = b - 1
	fO = Fn4745(m, k, j)
	a = m.M
	b = m.StepsLeft
	bN = 1
	fP = m.G1
	if fP == bN {
		aM = j
		aN = k
		aO = aL
		aP = I
		aQ = bN
		goto g
	}
	bO = fO
	goto bA
bC:
	m.StepsLeft = b - 1
	Fn4733(m, G, 2630, ao)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == 1 {
		aM = ao
		aN = bP
		aO = bQ
		aP = bR
		aQ = 2
		goto g
	}
	goto bD
bE:
	bS = ao
	goto p
X:
	aR = e + 8
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS+4))) = f
	*(*int32)(unsafe.Add(a, uint32(aR))) = aS - 28
	bW = aS
	bX = aR
	goto Y
Z:
	m.G0 = O + 16
	m.StepsLeft = b
	return ap
aa:
	m.StepsLeft = b - 1
	Fn3995(m, K, 8)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		r = aq
		s = K
		t = ar
		u = as
		v = at
		w = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, ag, ah, ai, aj, ak, al, v, am, an, w, x, j, y, z, A int32
	var ao, e, k, ap, g, aq, l, n, B, o, C, ar, D, E, F, h int32
	var G, c, H, p, I, f, as, at, au, av, q, J, K, L, d, N int32
	var O, r, P, Q, s, R, S, t, T, U, aw, V, W, ax, ay, az int32
	var aA, aB, aC, aD, X, aE, aF, aG, aH, aI, aJ, aK, Y, aL, aM, Z int32
	var aa, u, aN, ab, ac, aO, aP, aQ, aR, aS, aT, aU, ad, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var ae, i int64
	af = m.G1
	if af == 2 {
		goto b
	}
	v = 0
c:
	am = m.G1
	if am == 0 {
		goto d
	}
e:
	aw = m.G1
	V = 0
	if base.B2i32(aw == V)|base.B2i32(v == V) != 0 {
		goto f
	}
g:
	a1 = m.G1
	if a1 == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = 0
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	m.StepsLeft = b
	return 0
b:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	v = al
	goto c
d:
	an = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	w = 8
	x = *(*int32)(unsafe.Add(a, uint32(an+w)))
	j = *(*int32)(unsafe.Add(a, uint32(x+w)))
	y = 16
	z = *(*int32)(unsafe.Add(a, uint32(j+y)))
	ae = *(*int64)(unsafe.Add(a, uint32(z+y)))
	A = base.I32_wrap_i64(ae)
	if A&1 == 0 {
		goto j
	}
	e = base.I32_wrap_i64(int64(uint64(ae)>>40)) & 255
k:
	k = *(*int32)(unsafe.Add(a, uint32(z+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(ap)))
	if g&1 != 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(g+16)))
	l = aq
m:
	n = 4
	B = l1 + n
	o = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(o))) = g
	C = 8
	ar = *(*int32)(unsafe.Add(a, uint32(j+C)))
	D = 16
	E = *(*int32)(unsafe.Add(a, uint32(j+D)))
	F = *(*int32)(unsafe.Add(a, uint32(l2+D)))
	h = 2
	G = o - F<<(uint(h)%32)
	*(*int32)(unsafe.Add(a, uint32(B))) = G - n
	c = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	H = 28
	p = c - H
	I = l<<(uint(h)%32) + G
	f = I + k<<(uint(h)%32)
	as = *(*int32)(unsafe.Add(a, uint32(E+n)))
	if uint32(f+as<<(uint(h)%32)+H) < uint32(p) {
		goto n
	}
	goto e
j:
	ao = *(*int32)(unsafe.Add(a, uint32(A+4)))
	e = ao
	goto k
l:
	l = int32(uint32(g)>>1) & 7
	goto m
n:
	at = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	au = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	q = k - e
	if q <= 0 {
		goto a
	}
	J = q & 7
	K = 2
	if uint32(e-k) <= 4294967288 {
		goto o
	}
	P = 0
p:
	Q = 2
	s = o + (e<<(uint(K)%32) + l<<(uint(K)%32) + P<<(uint(Q)%32) - F<<(uint(Q)%32))
	R = J
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = 2
	S = R - 1
	if S != 0 {
		s = s + 4
		R = S
		goto q
	}
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	t = 8
	T = f + t
	*(*int32)(unsafe.Add(a, uint32(T))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(f+4))) = at
	*(*int64)(unsafe.Add(a, uint32(c-t))) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	U = 12
	*(*int32)(unsafe.Add(a, uint32(c-U))) = T
	*(*int32)(unsafe.Add(a, uint32(c-20))) = ar
	*(*int32)(unsafe.Add(a, uint32(c-24))) = f + U
	*(*int32)(unsafe.Add(a, uint32(c-16))) = au
	*(*int32)(unsafe.Add(a, uint32(l0+t))) = p
	m.StepsLeft = b
	return 10
o:
	L = 0
	d = I + e<<2
	N = L
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 8589934594
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	*(*int64)(unsafe.Add(a, uint32(d+24))) = i
	*(*int64)(unsafe.Add(a, uint32(d+16))) = i
	O = 8
	*(*int64)(unsafe.Add(a, uint32(d+O))) = i
	r = N - O
	if r != L-q&2147483640 {
		d = d + 32
		N = r
		goto r
	}
	if J == 0 {
		goto a
	}
	P = 0 - r
	goto p
f:
	W = 0
	ax = m.G1
	if ax == 2 {
		goto s
	}
	X = W
t:
	aE = m.G1
	if aE == 2 {
		goto u
	}
	Y = W
v:
	aL = m.G1
	if aL == 0 {
		goto w
	}
	u = X
x:
	aN = m.G1
	ab = 0
	if base.B2i32(aN == ab)|base.B2i32(Y == ab) != 0 {
		goto y
	}
z:
	aP = m.G1
	if aP == 0 {
		goto A
	}
B:
	a0 = m.G1
	if a0 == 1 {
		goto i
	}
	goto g
s:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	X = aD
	goto t
C:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	ad = 4
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + ad
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = u
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + ad
	goto B
u:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	Y = aK
	goto v
w:
	aM = m.G0
	Z = aM - 16
	m.G0 = Z
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aa
	u = aa
	goto x
y:
	ac = 1
	m.StepsLeft = b - 1
	Fn8596(m, u, ac)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == ac {
		goto C
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aq, ar, as, at, au, d, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var q, E, F, G, g, H, U, V, h, aE, aF, aG, aH, aI, aJ, aK int32
	var l, aL, W, X, i, r, aM, Y, I, aN, aO, aP, aQ, aR, n, aS int32
	var aT, aU, aV, aW, J, K, s, Z, aa, aX, aY, aZ, a0, a1, a2, a3 int32
	var ab, a4, a5, L, ac, a6, a7, a8, N, O, a9, ad, ba, bb, ae, bc int32
	var bd, be, bf, bg, bh, bi, o, bj, bk, bl, af, bm, c, bn, j, bo int32
	var bp, ag, ah, P, t, p, bq, u, Q, R, br, ai, bs, bt, aj, bu int32
	var ak, bv, S, f, v, bw, bx, by, bz, al, am, an, ao, bA, T, ap int32
	var w, x, y, bB, bC, bD, z, A, B, C, D, bE, bF, bG, bH, bI int32
	var bJ, e, bK, bL, bM int32
	k = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	q = l0
	E = l1
	F = l2
	G = l3
	g = l4
	H = k
	U = k
	V = k
	h = k
g:
	aE = m.G1
	if aE == 2 {
		goto h
	}
	l = k
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	i = U
	r = V
k:
	aM = m.G1
	Y = 0
	if base.B2i32(aM == Y)|base.B2i32(l == Y) != 0 {
		goto l
	}
	c = H
m:
	bn = m.G1
	if bn != 0 {
		goto n
	}
	j = base.B2i32(c == 0)
o:
	bo = m.G1
	if bo == 0 {
		goto p
	}
	P = j
	t = i
	p = h
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	R = P
s:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(l == 1) != 0 {
		goto t
	}
u:
	bt = m.G1
	if bt == 0 {
		goto v
	}
	aj = R
w:
	bu = m.G1
	if bu == 0 {
		goto x
	}
	f = aj
	v = t
y:
	bw = m.G1
	if bw == 0 {
		goto z
	}
A:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
b:
	bz = m.G1
	if bz == 0 {
		goto C
	}
	w = f
	x = v
	y = p
c:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
E:
	bD = m.G1
	if bD == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 36
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	az = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = av
	E = aD
	F = aw
	G = ax
	g = ay
	H = az
	U = aA
	V = aB
	h = aC
	goto g
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = D
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = C
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 36
	m.StepsLeft = b
	return 0
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	l = aK
	goto i
j:
	W = m.G0
	X = W - 16
	m.G0 = X
	i = W
	r = X
	goto k
l:
	I = 0
	aN = m.G1
	if aN == 2 {
		goto G
	}
	J = q
	K = 36
	s = 18090416
	Z = I
	aa = I
H:
	aX = m.G1
	if aX == 2 {
		goto I
	}
	ab = I
J:
	a4 = m.G1
	if a4 == 0 {
		goto K
	}
	N = Z
	O = aa
L:
	a9 = m.G1
	ad = 0
	if base.B2i32(a9 == ad)|base.B2i32(ab == ad) != 0 {
		goto M
	}
	ae = s
N:
	bc = m.G1
	if bc == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bm = m.G1
	if bm == 1 {
		z = q
		A = H
		B = i
		C = h
		D = 0
		goto a
	}
	c = af
	goto m
G:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 20
	aR = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+16))
	J = aS
	K = aT
	s = aU
	Z = aW
	aa = aV
	goto H
P:
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(be))) = 0
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 4
	bi = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(o))) = J
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = N
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 20
	af = 0
	goto d
I:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	ab = a3
	goto J
K:
	a5 = m.G0
	L = a5 - 16
	m.G0 = L
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ac
	a6 = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+328)))
	N = a8
	O = L
	goto L
M:
	m.StepsLeft = b - 1
	ba = Fn4473(m, N, J, K, s)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		goto P
	}
	ae = ba
	goto N
O:
	m.G0 = O + 16
	af = ae
	goto d
n:
	j = q
	goto o
p:
	if j != 0 {
		w = j
		x = i
		y = h
		goto c
	}
	if c&3 != 0 {
		w = j
		x = i
		y = h
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if bp&31 != 12 {
		w = j
		x = i
		y = h
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ah = ag & -2
	P = ah
	t = ah
	p = ag
	goto q
r:
	u = P
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if u == 18090416 {
		aj = u
		goto w
	}
	Q = *(*int32)(unsafe.Add(a, uint32(u+52)))
	if Q != 0 {
		u = Q
		goto Q
	}
	R = Q
	goto s
t:
	m.StepsLeft = b - 1
	Fn4018(m, t, 18090416)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bs = m.G1
	if bs == ai {
		z = R
		A = c
		B = t
		C = p
		D = ai
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ak = c + 20
	if p&1 == 0 {
		goto R
	}
	S = ak
S:
	*(*int32)(unsafe.Add(a, uint32(S+24))) = g
	f = S
	v = base.B2i32(g == 0)
	goto y
R:
	bv = *(*int32)(unsafe.Add(a, uint32(ak)))
	S = bv
	goto S
z:
	if v != 0 {
		goto b
	}
	if g&3 != 0 {
		goto b
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn4466(m, c, g)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		z = f
		A = c
		B = v
		C = p
		D = 2
		goto a
	}
	goto b
C:
	al = *(*int32)(unsafe.Add(a, _consts[12]))
	if al != 0 {
		T = al
		goto e
	}
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = am
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if ao == an {
		T = an
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	T = bA
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	*(*int32)(unsafe.Add(a, uint32(f+20))) = G
	ap = 16
	*(*int32)(unsafe.Add(a, uint32(f+ap))) = F
	*(*int32)(unsafe.Add(a, uint32(f+28))) = T
	*(*int32)(unsafe.Add(a, uint32(f+32))) = c
	m.G0 = r + ap
	m.StepsLeft = b
	return c
D:
	m.StepsLeft = b - 1
	Fn4019(m, c, 16789107)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		z = w
		A = c
		B = x
		C = y
		D = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var D, aH, aI, aJ, aK, aL, n, aM, aN, aO, aP, aQ, b, i, r, E int32
	var T, aR, aS, aT, aU, aV, aW, aX, o, aY, aZ, U, d, a0, V, a1 int32
	var W, a2, a3, p, X, Y, a4, Z, a5, aa, a6, a7, s, F, ab, ac int32
	var a8, ad, a9, ae, ba, bb, t, u, bc, af, v, bd, be, bf, bg, bh int32
	var f, bi, bj, bk, bl, bm, bn, bo, w, G, H, I, J, ag, K, bp int32
	var bq, br, bs, bt, bu, bv, ah, bw, ai, g, aj, bx, by, L, ak, al int32
	var x, bz, am, bA, bB, an, e, bC, bD, bE, bF, bG, bH, bI, bJ, h int32
	var bK, bL, bM, ao, bN, N, bO, y, z, bP, ap, bQ, bR, bS, bT, bU int32
	var bV, bW, aq, bX, bY, bZ, b0, b1, b2, b3, ar, b4, b5, j, O, b6 int32
	var as, b7, b8, b9, ca, cb, cc, cd, ce, at, cf, cg, ch, ci, cj, au int32
	var ck, cl, P, Q, cm, av, cn, co, cp, cq, cr, cs, ct, aw, cu, cv int32
	var cw, cx, cy, cz, cA, ax, cB, cC, k, R, cD, ay, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, az, cM, cN, cO, cP, cQ, cR, cS, aA, aB, cT, aC int32
	var cU, cV, cW, cX, cY, cZ, c0, aD, c1, c2, c3, c4, c5, c6, c7, aE int32
	var c8, c9, l, S, da, aF, db, dc, dd, de, df, dg, dh, di, aG, dj int32
	var dk, dl, dm, dn, do, dp, A, B, C, dq, dr, ds, dt, du, dv, q int32
	var dw, dx, dy int32
	var dz, dA int64
	_, _, _ = b7, cE, db
	D = 0
	aH = m.G1
	if aH == 2 {
		goto e
	}
	b = l0
	i = l2
	r = l3
	E = D
	T = D
f:
	aR = m.G1
	if aR == 2 {
		goto g
	}
	o = D
h:
	aY = m.G1
	if aY == 0 {
		goto i
	}
	d = T
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
	}
	t = b
	u = E
l:
	bc = m.G1
	af = 0
	if base.B2i32(bc == af)|base.B2i32(o == af) != 0 {
		goto m
	}
	N = t
n:
	bO = m.G1
	if bO == 0 {
		goto o
	}
	y = N
	z = u
b:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(o == 1) != 0 {
		goto p
	}
q:
	cl = m.G1
	if cl == 0 {
		goto r
	}
	P = y
	Q = z
s:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(o == 2) != 0 {
		goto t
	}
u:
	cS = m.G1
	if cS == 0 {
		goto v
	}
	aA = P
	aB = Q
w:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(o == 3) != 0 {
		goto x
	}
y:
	dp = m.G1
	if dp == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 20
	aL = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+16))
	b = aM
	i = aN
	r = aO
	E = aP
	T = aQ
	goto f
a:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = C
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 20
	m.StepsLeft = c
	return 0
g:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	o = aX
	goto h
i:
	aZ = m.G0
	U = aZ - 16
	m.G0 = U
	d = U
	goto j
k:
	if E == 0 {
		goto A
	}
B:
	ac = b + 28
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a9 - ae
	ba = *(*int32)(unsafe.Add(a, uint32(b+172)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae - ba
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	dz = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = dz
	t = bb
	u = ad
	goto l
A:
	V = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(b+308)))
	W = base.B2i32(uint32(a1) <= uint32(i))
	if W == V {
		goto C
	}
	p = V
D:
	X = *(*int32)(unsafe.Add(a, uint32(b+288)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+12)))
	if uint32(p) < uint32(Y) {
		y = b
		z = p
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(X+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(b+292)))
	a5 = *(*int32)(unsafe.Add(a, uint32(Z+p*24+16)))
	if a4-a5 != r {
		y = b
		z = p
		goto b
	}
	aa = 0
	if W == aa {
		goto E
	}
	s = aa
F:
	if uint32(s) < uint32(Y) {
		P = b
		Q = s
		goto s
	}
	F = Z + s*24 + 12
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab == -1 {
		aA = b
		aB = F
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
	goto B
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(b+304)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+i<<2)))
	p = a3
	goto D
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(b+304)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+i<<2)))
	s = a7
	goto F
m:
	v = 0
	bd = m.G1
	if bd == 2 {
		goto G
	}
	w = t
	G = u
	H = d
	I = i
	J = r
	ag = v
	K = v
H:
	bp = m.G1
	if bp == 2 {
		goto I
	}
	ah = v
J:
	bw = m.G1
	if bw == 0 {
		goto K
	}
	g = ag
	aj = v
L:
	bx = m.G1
	if bx == 0 {
		goto M
	}
N:
	bz = m.G1
	am = 0
	if base.B2i32(bz == am)|base.B2i32(ah == am) != 0 {
		goto O
	}
	an = g
P:
	e = an
Q:
	bC = m.G1
	if bC == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bN = m.G1
	if bN == 1 {
		A = t
		B = u
		C = 0
		goto a
	}
	N = ao
	goto n
G:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 28
	bh = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = bi
	G = bo
	H = bk
	I = bl
	J = bm
	ag = bn
	K = bj
	goto H
S:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = g
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 28
	ao = 0
	goto c
I:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ah = bv
	goto J
K:
	ai = *(*int32)(unsafe.Add(a, uint32(w)))
	g = ai
	aj = base.B2i32(ai == 0)
	goto L
M:
	if aj != 0 {
		goto d
	}
	by = *(*int32)(unsafe.Add(a, uint32(g+4)))
	L = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ak = by - L
	al = g + L
	x = (-12 - al) & 3
	if uint32(ak) < uint32(x) {
		goto d
	}
	if !(uint32(ak-x) < 24) {
		*(*int32)(unsafe.Add(a, uint32(g+8))) = x + L + 24
		e = x + (al + 12)
		goto Q
	}
d:
	goto N
O:
	m.StepsLeft = c - 1
	bA = Fn9181(m, w, 24, 4)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto S
	}
	an = bA
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(K)
	bD = 97
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bD)
	dA = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dA
	ao = e
	goto c
o:
	m.G0 = d + 16
	m.StepsLeft = c
	return N
p:
	ap = 0
	bQ = m.G1
	if bQ == 2 {
		goto T
	}
	aq = ap
U:
	bX = m.G1
	if bX == 2 {
		goto V
	}
	ar = ap
W:
	b4 = m.G1
	if b4 == 0 {
		goto X
	}
	O = aq
Y:
	b6 = m.G1
	as = 0
	if base.B2i32(b6 == as)|base.B2i32(ar == as) != 0 {
		goto Z
	}
aa:
	b9 = m.G1
	if b9 == 0 {
		goto ab
	}
ac:
	au = 1
	ck = m.G1
	if ck == au {
		A = y
		B = z
		C = au
		goto a
	}
	goto q
T:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aq = bW
	goto U
ad:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	at = 4
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + at
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = O
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + at
	goto ac
V:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ar = b3
	goto W
X:
	b5 = m.G0
	j = b5 - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 5485
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16895167
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16908651
	*(*int32)(unsafe.Add(a, uint32(j))) = 16855858
	O = j
	goto Y
Z:
	m.StepsLeft = c - 1
	b7 = Fn9808(m, 18692992, 17010848, O)
	a = m.M
	c = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto ad
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	av = 0
	cn = m.G1
	if cn == 2 {
		goto ae
	}
	aw = av
af:
	cu = m.G1
	if cu == 2 {
		goto ag
	}
	ax = av
ah:
	cB = m.G1
	if cB == 0 {
		goto ai
	}
	R = aw
aj:
	cD = m.G1
	ay = 0
	if base.B2i32(cD == ay)|base.B2i32(ax == ay) != 0 {
		goto ak
	}
al:
	cG = m.G1
	if cG == 0 {
		goto am
	}
an:
	cR = m.G1
	if cR == 1 {
		A = P
		B = Q
		C = 2
		goto a
	}
	goto u
ae:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 4
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aw = ct
	goto af
ao:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	az = 4
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + az
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = R
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + az
	goto an
ag:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	ax = cA
	goto ah
ai:
	cC = m.G0
	k = cC - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 947
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16796700
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 16908651
	*(*int32)(unsafe.Add(a, uint32(k))) = 16825304
	R = k
	goto aj
ak:
	m.StepsLeft = c - 1
	cE = Fn9808(m, 18692992, 17010848, R)
	a = m.M
	c = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		goto ao
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	aC = 0
	cU = m.G1
	if cU == 2 {
		goto ap
	}
	aD = aC
aq:
	c1 = m.G1
	if c1 == 2 {
		goto ar
	}
	aE = aC
as:
	c8 = m.G1
	if c8 == 0 {
		goto at
	}
	S = aD
au:
	da = m.G1
	aF = 0
	if base.B2i32(da == aF)|base.B2i32(aE == aF) != 0 {
		goto av
	}
aw:
	dd = m.G1
	if dd == 0 {
		goto ax
	}
ay:
	do = m.G1
	if do == 1 {
		A = aA
		B = aB
		C = 3
		goto a
	}
	goto y
ap:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aD = c0
	goto aq
az:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	aG = 4
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + aG
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = S
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + aG
	goto ay
ar:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aE = c7
	goto as
at:
	c9 = m.G0
	l = c9 - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 959
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16903749
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 16908651
	*(*int32)(unsafe.Add(a, uint32(l))) = 16958864
	S = l
	goto au
av:
	m.StepsLeft = c - 1
	db = Fn9808(m, 18692992, 17010848, S)
	a = m.M
	c = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto az
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9559(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bu, bv, bw, bx, by, i, bz, bA, bB, bC, bD, bE, bF, c, e int32
	var aV, aW, aX, ae, y, bG, bH, bI, bJ, bK, bL, bM, s, bN, bO, aY int32
	var aZ, bP, z, af, f, bQ, a0, bR, bS, A, B, t, bT, a1, bU, bV int32
	var ag, bW, a2, a3, bX, bY, C, ah, u, bZ, a4, b0, b1, D, E, a5 int32
	var a6, b2, a7, b3, ai, b4, b5, j, aj, ak, al, am, F, an, a8, ao int32
	var ap, b6, q, aq, a9, b7, b8, G, v, ba, bb, g, b9, w, ar, H int32
	var as, bc, at, au, ca, h, av, bd, I, cb, aw, be, cc, ax, J, bf int32
	var bg, ay, cd, az, ce, cf, cg, k, aA, aB, aC, aD, K, aE, bh, aF int32
	var aG, ch, r, aH, bi, ci, cj, L, x, bj, bk, l, ck, N, aI, O int32
	var aJ, bl, aK, aL, cl, n, aM, cm, cn, aN, P, bm, bn, bo, bp, bq int32
	var br, Q, aO, d, R, S, co, bs, T, U, V, cp, cq, cr, aP, aQ int32
	var aR, cs, ct, cu, aS, aT, cv, cw, aU, cx, bt, W, cy, X, Y, Z int32
	var aa, ab, ac, ad, cz, cA, cB, cC, cD, cE, o, cF, cG, cH int32
	var cI, cJ int64
	_, _, _, _ = b6, ca, ch, cl
	p = 0
	bu = m.G1
	if bu == 2 {
		goto k
	}
	c = l0
	e = l1
	aV = p
	aW = p
	aX = p
	ae = p
	y = p
l:
	bG = m.G1
	if bG == 2 {
		goto m
	}
	s = p
n:
	bN = m.G1
	if bN == 0 {
		goto o
	}
	z = aV
	af = aW
	f = aX
p:
	bQ = m.G1
	if bQ == 0 {
		goto q
	}
	A = z
	B = af
	t = ae
r:
	bT = m.G1
	a1 = 0
	if base.B2i32(bT == a1)|base.B2i32(s == a1) != 0 {
		goto s
	}
	ag = A
t:
	bW = m.G1
	if bW == 0 {
		goto u
	}
	C = e
	ah = ag
	u = B
v:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(s == 1) != 0 {
		goto w
	}
x:
	b1 = m.G1
	if b1 == 0 {
		aU = u
		goto c
	}
	D = C
	E = ah
	a5 = u
	a6 = t
y:
	b2 = m.G1
	if b2 == 0 {
		goto z
	}
	Q = D
	aO = E
	d = a5
	R = a6
	S = y
A:
	co = m.G1
	if co == 0 {
		goto B
	}
	T = c
	U = Q
	V = aO
C:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(s == 2) != 0 {
		goto D
	}
E:
	cr = m.G1
	if cr == 0 {
		aU = d
		goto c
	}
	aP = T
	aQ = U
	aR = V
F:
	cs = m.G1
	if cs == 0 {
		goto G
	}
	aS = aP
	aT = aQ
H:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(s == 3) != 0 {
		goto I
	}
J:
	aU = d
c:
	cx = m.G1
	if cx != 0 {
		goto K
	}
	bt = 0
L:
	W = bt
b:
	cy = m.G1
	if cy == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 28
	by = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(i)))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = bz
	e = bF
	aV = bA
	aW = bB
	aX = bC
	ae = bD
	y = bE
	goto l
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = ad
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ac
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 28
	m.StepsLeft = b
	return 0
m:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	s = bM
	goto n
o:
	bO = m.G0
	aY = bO - 16
	m.G0 = aY
	aZ = e + 8
	bP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	z = bP
	af = aZ
	f = aY
	goto p
q:
	if z != 0 {
		D = e
		E = z
		a5 = af
		a6 = ae
		goto y
	}
	a0 = e + 4
	bR = *(*int32)(unsafe.Add(a, uint32(a0)))
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	A = bS
	B = a0
	t = bR
	goto r
s:
	m.StepsLeft = b - 1
	bU = Fn9549(m, c, A, t)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		X = c
		Y = e
		Z = A
		aa = B
		ab = t
		ac = y
		ad = 0
		goto a
	}
	ag = bU
	goto t
u:
	a2 = 0
	a3 = base.B2i32(ag == a2)
	if a3 == a2 {
		W = 1
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(B)))
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	C = bY
	ah = a3
	u = bX
	goto v
w:
	m.StepsLeft = b - 1
	Fn9548(m, c, C, u, 18105860)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	b0 = m.G1
	if b0 == a4 {
		X = c
		Y = C
		Z = ah
		aa = u
		ab = t
		ac = y
		ad = a4
		goto a
	}
	goto x
z:
	if 0 <= E {
		W = 1
		goto b
	}
	a7 = 1
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(c - -64))))
	if 0 < cI+base.I64_extend_i32_s(E+a7) {
		W = a7
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(D)))
	ai = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if ai == 0 {
		goto N
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	j = b3 - b5
	aj = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aj == 0 {
		g = j
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = 0
	am = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	if am == al {
		G = al
		v = j
		goto e
	}
	F = al
	an = am
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = 1
	ao = int32(uint32(an-F)>>(uint(a8)%32)) + F
	ap = *(*int32)(unsafe.Add(a, uint32(ak+ao<<3)))
	b6 = base.B2i32(uint32(j) < uint32(ap))
	if uint32(j) < uint32(ap) {
		goto P
	}
	q = ao + a8
Q:
	if uint32(j) < uint32(ap) {
		goto R
	}
	aq = an
S:
	if uint32(q) < uint32(aq) {
		F = q
		an = aq
		goto O
	}
	if q == 0 {
		goto T
	}
	a9 = ak + q<<3
	b7 = *(*int32)(unsafe.Add(a, uint32(a9-8)))
	b8 = *(*int32)(unsafe.Add(a, uint32(a9-4)))
	G = q
	v = j - b7 + b8
e:
	if uint32(am) <= uint32(G) {
		g = v
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(ak+G<<3+4)))
	if uint32(v) < uint32(ba) {
		goto U
	}
	bb = ba
V:
	g = bb
d:
	b9 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	w = *(*int32)(unsafe.Add(a, uint32(ai)))
	ar = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if ar == 0 {
		goto f
	}
	H = 0
	as = ar
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = 1
	at = int32(uint32(as-H)>>(uint(bc)%32)) + H
	au = *(*int32)(unsafe.Add(a, uint32(w+at<<3)))
	ca = base.B2i32(uint32(g) < uint32(au))
	if uint32(g) < uint32(au) {
		goto X
	}
	h = at + bc
Y:
	if uint32(g) < uint32(au) {
		goto Z
	}
	av = as
aa:
	if uint32(h) < uint32(av) {
		H = h
		as = av
		goto W
	}
	if h == 0 {
		I = h
		goto ab
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w+h<<3-8)))
	if bd != g {
		aw = h
		be = bd
		goto ac
	}
	I = h - 1
ab:
	if I == 0 {
		goto f
	}
	cb = *(*int32)(unsafe.Add(a, uint32(w+I<<3-8)))
	aw = I
	be = cb
ac:
	cc = *(*int32)(unsafe.Add(a, uint32(w+aw<<3-4)))
	ax = aw
	J = cc + (g - be)
ad:
	if uint32(ar) <= uint32(ax) {
		ay = J
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w+ax<<3+4)))
	if uint32(J) < uint32(bf) {
		goto ae
	}
	bg = bf
af:
	ay = bg
g:
	cd = *(*int32)(unsafe.Add(a, uint32(D+4)))
	az = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if az == 0 {
		goto ag
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c+8)))
	k = cd - cg
	aA = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if aA == 0 {
		l = k
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = 0
	aD = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	if aD == aC {
		L = aC
		x = k
		goto i
	}
	K = aC
	aE = aD
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = 1
	aF = int32(uint32(aE-K)>>(uint(bh)%32)) + K
	aG = *(*int32)(unsafe.Add(a, uint32(aB+aF<<3)))
	ch = base.B2i32(uint32(k) < uint32(aG))
	if uint32(k) < uint32(aG) {
		goto ai
	}
	r = aF + bh
aj:
	if uint32(k) < uint32(aG) {
		goto ak
	}
	aH = aE
al:
	if uint32(r) < uint32(aH) {
		K = r
		aE = aH
		goto ah
	}
	if r == 0 {
		goto am
	}
	bi = aB + r<<3
	ci = *(*int32)(unsafe.Add(a, uint32(bi-8)))
	cj = *(*int32)(unsafe.Add(a, uint32(bi-4)))
	L = r
	x = k - ci + cj
i:
	if uint32(aD) <= uint32(L) {
		l = x
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(aB+L<<3+4)))
	if uint32(x) < uint32(bj) {
		goto an
	}
	bk = bj
ao:
	l = bk
h:
	ck = *(*int32)(unsafe.Add(a, uint32(c+28)))
	N = *(*int32)(unsafe.Add(a, uint32(az)))
	aI = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if aI == 0 {
		goto j
	}
	O = 0
	aJ = aI
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bl = 1
	aK = int32(uint32(aJ-O)>>(uint(bl)%32)) + O
	aL = *(*int32)(unsafe.Add(a, uint32(N+aK<<3)))
	cl = base.B2i32(uint32(l) < uint32(aL))
	if uint32(l) < uint32(aL) {
		goto aq
	}
	n = aK + bl
ar:
	if uint32(l) < uint32(aL) {
		goto as
	}
	aM = aJ
at:
	if uint32(n) < uint32(aM) {
		O = n
		aJ = aM
		goto ap
	}
	if n == 0 {
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(N+n<<3-8)))
	cn = *(*int32)(unsafe.Add(a, uint32(N+n<<3-4)))
	aN = n
	P = cn + (l - cm)
au:
	if uint32(aI) <= uint32(aN) {
		bo = P
		goto av
	}
	bm = *(*int32)(unsafe.Add(a, uint32(N+aN<<3+4)))
	if uint32(P) < uint32(bm) {
		goto aw
	}
	bn = bm
ax:
	bo = bn
av:
	bp = bo
ay:
	bq = c + 62
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	Q = bp
	aO = bq
	d = ay
	R = br
	S = base.B2i32(br != 8)
	goto A
N:
	b4 = *(*int32)(unsafe.Add(a, uint32(c+32)))
	ay = b4
	goto g
P:
	q = F
	goto Q
R:
	aq = ao
	goto S
T:
	G = 0
	v = j
	goto e
U:
	bb = v
	goto V
f:
	ax = 0
	J = g + b9
	goto ad
X:
	h = H
	goto Y
Z:
	av = at
	goto aa
ae:
	bg = J
	goto af
ag:
	ce = *(*int32)(unsafe.Add(a, uint32(c+32)))
	cf = *(*int32)(unsafe.Add(a, uint32(c+36)))
	bp = cf + ce
	goto ay
ai:
	r = K
	goto aj
ak:
	aH = aF
	goto al
am:
	L = 0
	x = k
	goto i
an:
	bk = x
	goto ao
j:
	aN = 0
	P = l + ck
	goto au
aq:
	n = O
	goto ar
as:
	aM = aK
	goto at
aw:
	bn = P
	goto ax
B:
	if S != 0 {
		aP = c
		aQ = Q
		aR = aO
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 27
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16877533
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	cJ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = cJ
	T = bs + 276
	U = Q - d
	V = bs + 4
	goto C
D:
	m.StepsLeft = b - 1
	Fn9230(m, V, T, d, U, 253, f)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		X = T
		Y = U
		Z = V
		aa = d
		ab = R
		ac = S
		ad = 2
		goto a
	}
	goto E
G:
	ct = R + 1
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(ct)
	cu = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	aS = cu
	aT = aQ - d
	goto H
I:
	m.StepsLeft = b - 1
	Fn9547(m, aS, d, aT, 16877533, 27)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		X = aS
		Y = aT
		Z = aR
		aa = d
		ab = R
		ac = S
		ad = 3
		goto a
	}
	goto J
K:
	bt = aU
	goto L
M:
	m.G0 = f + 16
	m.StepsLeft = b
	return W
}
