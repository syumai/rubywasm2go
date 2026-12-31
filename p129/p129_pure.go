package p129

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p119"
	"math"
	"unsafe"
)

func Fn69(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, aX, aY, aZ, a0, a1, i, a2, a3, a4, a5, a6, a7, ak, al, J int32
	var am, t, d, a8, a9, ba, bb, bc, bd, be, e, bf, bg, w, an, c int32
	var x, K, bh, ao, bi, bj, y, bk, bl, L, bm, bn, ap, N, aq, bo int32
	var bp, f, z, bq, br, ar, bs, j, bt, as, O, bu, bv, bw, bx, by int32
	var P, bz, bA, bB, g, at, au, bC, bD, bE, bF, bG, bH, bI, Q, bJ int32
	var bK, av, R, A, bL, bM, B, bN, aw, bO, bP, S, bQ, bR, C, bS int32
	var ax, bT, bU, T, bV, ay, az, aA, aB, bW, bX, bY, bZ, b0, b1, U int32
	var b2, b3, b4, b5, b6, u, b7, b8, b9, k, ca, cb, aC, V, cc, cd int32
	var ce, cf, cg, W, ch, ci, cj, h, aD, aE, ck, cl, cm, cn, co, cp int32
	var cq, X, cr, cs, aF, Y, D, ct, cu, E, cv, aG, cw, cx, Z, cy int32
	var cz, F, cA, aH, cB, cC, aa, cD, aI, aJ, aK, aL, cE, cF, cG, cH int32
	var cI, cJ, ab, cK, cL, cM, cN, cO, ac, cP, ad, cQ, aM, cR, cS, cT int32
	var cU, cV, ae, cW, cX, cY, G, af, aN, cZ, c0, c1, c2, c3, c4, c5 int32
	var aO, c6, c7, ag, c8, aP, aQ, c9, da, aR, db, dc, dd, de, df, dg int32
	var dh, ah, di, dj, dk, aS, dl, ai, dm, v, aj, dn, H, aT, I, aU int32
	var do, dp, aV, aW, l, n, o, p, q, dq, dr, ds, dt, du, dv, r int32
	var dw, dx, dy int32
	s = 0
	aX = m.G1
	if aX == 2 {
		goto k
	}
	ak = l0
	al = l1
	J = s
	am = s
	t = s
	d = s
l:
	a8 = m.G1
	if a8 == 2 {
		goto m
	}
	e = s
n:
	bf = m.G1
	if bf == 0 {
		goto o
	}
	c = ak
	x = al
	K = am
p:
	bh = m.G1
	ao = 0
	if base.B2i32(bh == ao)|base.B2i32(e == ao) != 0 {
		goto q
	}
	y = x
r:
	bk = m.G1
	if bk == 0 {
		goto s
	}
	L = J
t:
	bm = m.G1
	if bm == 0 {
		goto u
	}
	f = y
	z = L
v:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	j = z
x:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	b6 = m.G1
	if b6 != 0 {
		goto A
	}
	u = c + 12
B:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
	k = f
D:
	ca = m.G1
	if ca == 0 {
		goto E
	}
F:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
H:
	cO = m.G1
	if cO == 0 {
		goto I
	}
	ad = d
J:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 5) != 0 {
		goto K
	}
	ai = k
L:
	dm = m.G1
	if dm == 0 {
		goto M
	}
N:
	v = ai
	aj = ad
b:
	dn = m.G1
	if dn == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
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
	J = a3
	am = a4
	t = a5
	d = a6
	goto l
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
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = p
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 24
	m.StepsLeft = b
	return 0
m:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	e = be
	goto n
o:
	bg = m.G0
	w = bg - 16
	m.G0 = w
	an = 0
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = an
	c = w
	x = w + 12
	K = an
	goto p
q:
	m.StepsLeft = b - 1
	bi = Fn5298(m, 15, 2, x)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		l = x
		n = J
		o = t
		p = d
		q = 0
		goto a
	}
	y = bi
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	bl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = bl
	goto t
u:
	if L != 0 {
		bn = m.G0
		ap = 16
		N = bn - ap
		m.G0 = N
		m.StepsLeft = b - 1
		aq = Fn11141(m)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(N)+12)) = aq
		bo = *(*int32)(unsafe.Add(a, uint32(aq+76)))
		m.G0 = N + ap
		bp = *(*int32)(unsafe.Add(a, _consts[2]))
		f = bo
		z = bp
		goto v
	}
	v = y
	aj = 118
	goto b
w:
	m.StepsLeft = b - 1
	br = Fn7644(m, f, z)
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
	goto x
y:
	as = 2
	O = 0
	bu = m.G1
	if bu == as {
		goto P
	}
	g = as
	at = O
	au = O
Q:
	bC = m.G1
	if bC == 2 {
		goto R
	}
	Q = O
S:
	bJ = m.G1
	if bJ == 0 {
		goto T
	}
	R = at
	A = au
U:
	bL = m.G1
	if bL == 0 {
		goto V
	}
	B = R
W:
	bN = m.G1
	aw = 0
	if base.B2i32(bN == aw)|base.B2i32(Q == aw) != 0 {
		goto X
	}
	S = B
Y:
	bQ = m.G1
	if bQ == 0 {
		goto Z
	}
	C = g
aa:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(Q == 1) != 0 {
		goto ab
	}
ac:
	bU = m.G1
	if bU == 0 {
		goto ad
	}
	T = C
c:
	bV = m.G1
	if bV == 0 {
		goto ae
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
	goto z
P:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 12
	by = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	bA = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(P)+4))
	g = bz
	at = bB
	au = bA
	goto Q
e:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aB
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = az
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = A
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	goto d
R:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	Q = bI
	goto S
T:
	bK = m.G0
	av = bK - 16
	m.G0 = av
	R = base.B2i32(g == 2)
	A = av
	goto U
V:
	if R != 0 {
		T = g
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, _consts[3]))
	B = bM
	goto W
X:
	m.StepsLeft = b - 1
	bO = Fn7644(m, g, B)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		az = g
		aA = B
		aB = 0
		goto e
	}
	S = bO
	goto Y
Z:
	if S != 0 {
		T = g
		goto c
	}
	bR = *(*int32)(unsafe.Add(a, _consts[4]))
	C = bR
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5082(m, C, 25377574, 0)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bT = m.G1
	if bT == ax {
		az = C
		aA = S
		aB = ax
		goto e
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	m.StepsLeft = b - 1
	ay = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(ay+76))) = T
	m.G0 = A + 16
	goto d
A:
	u = t
	goto B
C:
	m.StepsLeft = b - 1
	b8 = Fn5298(m, 16, f, u)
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
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	goto F
G:
	aC = 2
	V = 0
	cc = m.G1
	if cc == aC {
		goto af
	}
	h = aC
	aD = V
	aE = V
ag:
	ck = m.G1
	if ck == 2 {
		goto ah
	}
	X = V
ai:
	cr = m.G1
	if cr == 0 {
		goto aj
	}
	Y = aD
	D = aE
ak:
	ct = m.G1
	if ct == 0 {
		goto al
	}
	E = Y
am:
	cv = m.G1
	aG = 0
	if base.B2i32(cv == aG)|base.B2i32(X == aG) != 0 {
		goto an
	}
	Z = E
ao:
	cy = m.G1
	if cy == 0 {
		goto ap
	}
	F = h
aq:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(X == 1) != 0 {
		goto ar
	}
as:
	cC = m.G1
	if cC == 0 {
		goto at
	}
	aa = F
f:
	cD = m.G1
	if cD == 0 {
		goto au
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
	goto H
af:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 12
	cg = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	ci = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(W)+4))
	h = ch
	aD = cj
	aE = ci
	goto ag
h:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aL
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = D
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
	goto g
ah:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	X = cq
	goto ai
aj:
	cs = m.G0
	aF = cs - 16
	m.G0 = aF
	Y = base.B2i32(h == 2)
	D = aF
	goto ak
al:
	if Y != 0 {
		aa = h
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, _consts[3]))
	E = cu
	goto am
an:
	m.StepsLeft = b - 1
	cw = Fn7644(m, h, E)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		aJ = h
		aK = E
		aL = 0
		goto h
	}
	Z = cw
	goto ao
ap:
	if Z != 0 {
		aa = h
		goto f
	}
	cz = *(*int32)(unsafe.Add(a, _consts[4]))
	F = cz
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5082(m, F, 25377574, 0)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cB = m.G1
	if cB == aH {
		aJ = F
		aK = Z
		aL = aH
		goto h
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	m.StepsLeft = b - 1
	aI = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(aI+76))) = aa
	m.G0 = D + 16
	goto g
I:
	if j != 0 {
		goto av
	}
	ac = 101
aw:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cP == 0 {
		v = k
		aj = ac
		goto b
	}
	ad = ac
	goto J
av:
	ac = 120
	goto aw
K:
	aM = 0
	cR = m.G1
	if cR == 2 {
		goto ax
	}
	G = 25228467
	af = 14
	aN = aM
ay:
	cZ = m.G1
	if cZ == 2 {
		goto az
	}
	aO = aM
aA:
	c6 = m.G1
	if c6 == 0 {
		goto aB
	}
	ag = aN
aC:
	c8 = m.G1
	aP = 0
	if base.B2i32(c8 == aP)|base.B2i32(aO == aP) != 0 {
		goto aD
	}
	aR = G
aE:
	db = m.G1
	if db == 0 {
		goto aF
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
		p = ad
		q = 5
		goto a
	}
	ai = aS
	goto L
ax:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 12
	cV = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(ae)))
	cX = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	G = cW
	af = cX
	aN = cY
	goto ay
aG:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aQ
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = G
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ag
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 12
	aS = 0
	goto i
az:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aO = c5
	goto aA
aB:
	c7 = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = c7
	goto aC
aD:
	aQ = 0
	m.StepsLeft = b - 1
	c9 = Fn9552(m, ag, G, af, aQ)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		goto aG
	}
	aR = c9
	goto aE
aF:
	aS = aR
	goto i
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	goto N
O:
	H = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aT = H + 1
	*(*int32)(unsafe.Add(a, _consts[0])) = aT
	m.StepsLeft = b - 1
	I = Fn12739(m, aT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[1])) = I
	if I != 0 {
		goto aH
	}
	aW = K
aI:
	m.G0 = c + 16
	m.StepsLeft = b
	return aW
aH:
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aj)
	aU = v + 16
	do = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if do&32 != 0 {
		goto aJ
	}
	aV = aU
aK:
	if H == 0 {
		goto j
	}
	if H == 0 {
		goto j
	}
	base.MemoryCopy(m, I+1, aV, H)
j:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 8
	aW = 1
	goto aI
aJ:
	dp = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = dp
	goto aK
}
func Fn172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aF, aG, aH, aI, aJ, r, aK, aL, aM, aN, aO, d, c, C, ad int32
	var g, aP, aQ, aR, aS, aT, aU, aV, e, aW, p, aX, D, E, s, aY int32
	var ae, aZ, af, a0, a1, a2, ag, F, a3, ah, ai, K, q, f, a4, G int32
	var L, N, a5, aj, a6, a7, ak, a8, al, a9, t, ba, am, u, O, bb int32
	var an, bc, bd, be, bf, bg, ao, bh, bi, h, ap, bj, bk, bl, bm, bn int32
	var bo, bp, aq, bq, br, P, bs, bt, Q, bu, ar, as, bv, bw, at, au int32
	var bx, by, bz, bA, bB, bC, bD, av, bE, bF, bG, aw, bH, i, bI, H int32
	var bJ, bK, bL, bM, v, w, x, y, bN, bO, bP, R, S, T, U, bQ int32
	var bR, bS, I, V, W, X, bT, ax, bU, bV, bW, bX, bY, Y, bZ, b0 int32
	var b1, z, Z, ay, b2, b3, b4, b5, b6, b7, b8, aa, b9, ca, J, az int32
	var cb, aA, aB, cc, cd, ce, cf, ab, cg, aC, ch, ci, aD, aE, cj, ck int32
	var cl, cm, cn, co, ac, cp, cq, cr, cs, ct, j, k, l, n, o, cu int32
	var cv, cw, cx, cy, cz, A, cA, cB, cC int32
	B = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	d = l0
	c = l1
	C = B
	ad = B
	g = B
h:
	aP = m.G1
	if aP == 2 {
		goto i
	}
	e = B
j:
	aW = m.G1
	if aW != 0 {
		goto k
	}
	p = base.B2i32(d == 0)
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	E = C
	s = p
n:
	aY = m.G1
	if s != 0 {
		goto o
	}
	ae = 1
p:
	if ae != 0 {
		goto q
	}
	F = E
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	K = F
	q = s
	f = g
t:
	a4 = m.G1
	if a4 == 0 {
		goto u
	}
	N = K
v:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	ak = N
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	u = ak
	O = q
B:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	i = c
D:
	bI = m.G1
	if bI == 0 {
		goto E
	}
	H = O
F:
	bJ = m.G1
	if bJ == 0 {
		goto G
	}
H:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
b:
	bM = m.G1
	if bM == 0 {
		goto J
	}
	v = i
	w = u
	x = H
	y = f
c:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
L:
	bP = m.G1
	if bP == 0 {
		goto M
	}
	R = v
	S = w
	T = x
	U = y
N:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
P:
	bS = m.G1
	if bS == 0 {
		goto Q
	}
	I = R
	V = S
	W = T
	X = U
d:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
S:
	ct = m.G1
	if ct == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = aK
	c = aO
	C = aL
	ad = aM
	g = aN
	goto h
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = o
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
	m.StepsLeft = b
	return 0
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	e = aV
	goto j
k:
	p = ad
	goto l
m:
	if p != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	if d&3 != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&2048 != 0 {
		v = c
		w = D
		x = p
		y = g
		goto c
	}
	E = D
	s = base.B2i32(D&16415 != 16389)
	goto n
o:
	ae = aY
	goto p
q:
	aZ = m.G1
	af = 0
	if base.B2i32(aZ == af)|base.B2i32(e == af) != 0 {
		goto U
	}
V:
	a1 = m.G1
	if a1 != 0 {
		goto W
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = a2
X:
	F = ag
	goto r
U:
	m.StepsLeft = b - 1
	Fn9565(m, d)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		j = c
		k = E
		l = s
		n = g
		o = 0
		goto a
	}
	goto V
W:
	ag = E
	goto X
s:
	if F&31 != 12 {
		R = c
		S = F
		T = s
		U = g
		goto N
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = ah & -2
	K = ai
	q = ai
	f = ah
	goto t
u:
	G = K
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 25589248 {
		ak = G
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if L != 0 {
		G = L
		goto Y
	}
	N = L
	goto v
w:
	m.StepsLeft = b - 1
	Fn5122(m, q, 25589248)
	a = m.M
	b = m.StepsLeft
	aj = 1
	a6 = m.G1
	if a6 == aj {
		j = c
		k = N
		l = q
		n = f
		o = aj
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	al = d + 20
	if f&1 == 0 {
		goto Z
	}
	t = al
aa:
	if c&-3 != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	m.StepsLeft = b
	return 2
Z:
	a9 = *(*int32)(unsafe.Add(a, uint32(al)))
	t = a9
	goto aa
ad:
	u = t
	O = am
	goto B
ab:
	if c&3 != 0 {
		I = c
		V = t
		W = q
		X = f
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba&31 != 5 {
		I = c
		V = t
		W = q
		X = f
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if am != 0 {
		goto ad
	}
	goto ac
C:
	an = 0
	bc = m.G1
	if bc == 2 {
		goto ae
	}
	h = c
	ap = an
af:
	bj = m.G1
	if bj == 2 {
		goto ag
	}
	aq = an
ah:
	bq = m.G1
	if bq == 0 {
		goto ai
	}
	P = ap
aj:
	bs = m.G1
	if bs == 0 {
		goto ak
	}
	Q = P
al:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(aq == ar) != 0 {
		goto am
	}
	at = h
an:
	au = at
ao:
	bx = m.G1
	if bx == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bH = m.G1
	if bH == 1 {
		j = c
		k = u
		l = O
		n = f
		o = 2
		goto a
	}
	i = aw
	goto D
ae:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(ao)))
	bi = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = bh
	ap = bi
	goto af
aq:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(av))) = h
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = Q
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	aw = 0
	goto e
ag:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	aq = bp
	goto ah
ai:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	P = base.B2i32(br&18432 == 2048)
	goto aj
ak:
	if P != 0 {
		au = h
		goto ao
	}
	m.StepsLeft = b - 1
	bt = Fn7625(m, h)
	a = m.M
	b = m.StepsLeft
	Q = bt
	goto al
am:
	as = 1
	m.StepsLeft = b - 1
	bv = Fn9528(m, Q, h, as)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == as {
		goto aq
	}
	at = bv
	goto an
ap:
	aw = au
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	H = base.B2i32(i == 0)
	goto F
G:
	if H != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn5652(m, d, i)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		j = i
		k = u
		l = H
		n = f
		o = 3
		goto a
	}
	goto b
J:
	m.StepsLeft = b
	return 2
K:
	m.StepsLeft = b - 1
	Fn5226(m, d)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		j = v
		k = w
		l = x
		n = y
		o = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn5123(m, d, 25258883)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = R
		k = S
		l = T
		n = U
		o = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ax = 0
	bU = m.G1
	if bU == 2 {
		goto ar
	}
	z = I
	Z = 5
	ay = ax
as:
	b2 = m.G1
	if b2 == 2 {
		goto at
	}
	aa = ax
au:
	b9 = m.G1
	ca = m.G1
	if ca != 0 {
		goto av
	}
	J = base.B2i32(z != 10)
aw:
	if J != 0 {
		goto ax
	}
	az = 1
ay:
	if az != 0 {
		goto az
	}
aA:
	ce = m.G1
	if ce == 0 {
		goto aB
	}
	ab = J
aC:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(aa == 1) != 0 {
		goto aD
	}
aE:
	ci = m.G1
	if ci == 0 {
		goto aF
	}
aG:
	cs = m.G1
	if cs == 1 {
		j = I
		k = V
		l = W
		n = X
		o = 6
		goto a
	}
	goto S
ar:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 12
	bY = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	z = bZ
	Z = b0
	ay = b1
	goto as
f:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aE
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = z
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aD
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	goto aG
at:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aa = b8
	goto au
av:
	J = ay
	goto aw
ax:
	az = b9
	goto ay
az:
	cb = m.G1
	aA = 0
	if base.B2i32(cb == aA)|base.B2i32(aa == aA) != 0 {
		goto aH
	}
aI:
	cd = m.G1
	if cd == 0 {
		goto aJ
	}
	goto aA
aH:
	aB = 0
	m.StepsLeft = b - 1
	Fn5112(m, 25280978, aB)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		aD = J
		aE = aB
		goto f
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	cf = Fn5126(m, z)
	a = m.M
	b = m.StepsLeft
	ab = cf
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5125(m, z, ab, Z)
	a = m.M
	b = m.StepsLeft
	aC = 1
	ch = m.G1
	if ch == aC {
		aD = ab
		aE = aC
		goto f
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn174(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aF, aG, aH, aI, aJ, r, aK, aL, aM, aN, aO, d, c, C, ad int32
	var g, aP, aQ, aR, aS, aT, aU, aV, e, aW, p, aX, D, E, s, aY int32
	var ae, aZ, af, a0, a1, a2, ag, F, a3, ah, ai, K, q, f, a4, G int32
	var L, N, a5, aj, a6, a7, ak, a8, al, a9, t, ba, am, u, O, bb int32
	var an, bc, bd, be, bf, bg, ao, bh, bi, h, ap, bj, bk, bl, bm, bn int32
	var bo, bp, aq, bq, br, P, bs, bt, Q, bu, ar, as, bv, bw, at, au int32
	var bx, by, bz, bA, bB, bC, bD, av, bE, bF, bG, aw, bH, i, bI, H int32
	var bJ, bK, bL, bM, v, w, x, y, bN, bO, bP, R, S, T, U, bQ int32
	var bR, bS, I, V, W, X, bT, ax, bU, bV, bW, bX, bY, Y, bZ, b0 int32
	var b1, z, Z, ay, b2, b3, b4, b5, b6, b7, b8, aa, b9, ca, J, az int32
	var cb, aA, aB, cc, cd, ce, cf, ab, cg, aC, ch, ci, aD, aE, cj, ck int32
	var cl, cm, cn, co, ac, cp, cq, cr, cs, ct, j, k, l, n, o, cu int32
	var cv, cw, cx, cy, cz, A, cA, cB, cC int32
	B = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	d = l0
	c = l1
	C = B
	ad = B
	g = B
h:
	aP = m.G1
	if aP == 2 {
		goto i
	}
	e = B
j:
	aW = m.G1
	if aW != 0 {
		goto k
	}
	p = base.B2i32(d == 0)
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	E = C
	s = p
n:
	aY = m.G1
	if s != 0 {
		goto o
	}
	ae = 1
p:
	if ae != 0 {
		goto q
	}
	F = E
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	K = F
	q = s
	f = g
t:
	a4 = m.G1
	if a4 == 0 {
		goto u
	}
	N = K
v:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	ak = N
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	u = ak
	O = q
B:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	i = c
D:
	bI = m.G1
	if bI == 0 {
		goto E
	}
	H = O
F:
	bJ = m.G1
	if bJ == 0 {
		goto G
	}
H:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
b:
	bM = m.G1
	if bM == 0 {
		goto J
	}
	v = i
	w = u
	x = H
	y = f
c:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
L:
	bP = m.G1
	if bP == 0 {
		goto M
	}
	R = v
	S = w
	T = x
	U = y
N:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
P:
	bS = m.G1
	if bS == 0 {
		goto Q
	}
	I = R
	V = S
	W = T
	X = U
d:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
S:
	ct = m.G1
	if ct == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = aK
	c = aO
	C = aL
	ad = aM
	g = aN
	goto h
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = o
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
	m.StepsLeft = b
	return 0
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	e = aV
	goto j
k:
	p = ad
	goto l
m:
	if p != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	if d&3 != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&2048 != 0 {
		v = c
		w = D
		x = p
		y = g
		goto c
	}
	E = D
	s = base.B2i32(D&16415 != 16389)
	goto n
o:
	ae = aY
	goto p
q:
	aZ = m.G1
	af = 0
	if base.B2i32(aZ == af)|base.B2i32(e == af) != 0 {
		goto U
	}
V:
	a1 = m.G1
	if a1 != 0 {
		goto W
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = a2
X:
	F = ag
	goto r
U:
	m.StepsLeft = b - 1
	Fn9565(m, d)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		j = c
		k = E
		l = s
		n = g
		o = 0
		goto a
	}
	goto V
W:
	ag = E
	goto X
s:
	if F&31 != 12 {
		R = c
		S = F
		T = s
		U = g
		goto N
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = ah & -2
	K = ai
	q = ai
	f = ah
	goto t
u:
	G = K
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 25589248 {
		ak = G
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if L != 0 {
		G = L
		goto Y
	}
	N = L
	goto v
w:
	m.StepsLeft = b - 1
	Fn5122(m, q, 25589248)
	a = m.M
	b = m.StepsLeft
	aj = 1
	a6 = m.G1
	if a6 == aj {
		j = c
		k = N
		l = q
		n = f
		o = aj
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	al = d + 20
	if f&1 == 0 {
		goto Z
	}
	t = al
aa:
	if c&-3 != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	m.StepsLeft = b
	return 2
Z:
	a9 = *(*int32)(unsafe.Add(a, uint32(al)))
	t = a9
	goto aa
ad:
	u = t
	O = am
	goto B
ab:
	if c&3 != 0 {
		I = c
		V = t
		W = q
		X = f
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba&31 != 5 {
		I = c
		V = t
		W = q
		X = f
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if am != 0 {
		goto ad
	}
	goto ac
C:
	an = 0
	bc = m.G1
	if bc == 2 {
		goto ae
	}
	h = c
	ap = an
af:
	bj = m.G1
	if bj == 2 {
		goto ag
	}
	aq = an
ah:
	bq = m.G1
	if bq == 0 {
		goto ai
	}
	P = ap
aj:
	bs = m.G1
	if bs == 0 {
		goto ak
	}
	Q = P
al:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(aq == ar) != 0 {
		goto am
	}
	at = h
an:
	au = at
ao:
	bx = m.G1
	if bx == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bH = m.G1
	if bH == 1 {
		j = c
		k = u
		l = O
		n = f
		o = 2
		goto a
	}
	i = aw
	goto D
ae:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(ao)))
	bi = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = bh
	ap = bi
	goto af
aq:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(av))) = h
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = Q
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	aw = 0
	goto e
ag:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	aq = bp
	goto ah
ai:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	P = base.B2i32(br&18432 == 2048)
	goto aj
ak:
	if P != 0 {
		au = h
		goto ao
	}
	m.StepsLeft = b - 1
	bt = Fn7625(m, h)
	a = m.M
	b = m.StepsLeft
	Q = bt
	goto al
am:
	as = 1
	m.StepsLeft = b - 1
	bv = Fn9528(m, Q, h, as)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == as {
		goto aq
	}
	at = bv
	goto an
ap:
	aw = au
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	H = base.B2i32(i == 0)
	goto F
G:
	if H != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn5652(m, d, i)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		j = i
		k = u
		l = H
		n = f
		o = 3
		goto a
	}
	goto b
J:
	m.StepsLeft = b
	return 2
K:
	m.StepsLeft = b - 1
	Fn5226(m, d)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		j = v
		k = w
		l = x
		n = y
		o = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn5123(m, d, 25258883)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = R
		k = S
		l = T
		n = U
		o = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ax = 0
	bU = m.G1
	if bU == 2 {
		goto ar
	}
	z = I
	Z = 5
	ay = ax
as:
	b2 = m.G1
	if b2 == 2 {
		goto at
	}
	aa = ax
au:
	b9 = m.G1
	ca = m.G1
	if ca != 0 {
		goto av
	}
	J = base.B2i32(z != 10)
aw:
	if J != 0 {
		goto ax
	}
	az = 1
ay:
	if az != 0 {
		goto az
	}
aA:
	ce = m.G1
	if ce == 0 {
		goto aB
	}
	ab = J
aC:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(aa == 1) != 0 {
		goto aD
	}
aE:
	ci = m.G1
	if ci == 0 {
		goto aF
	}
aG:
	cs = m.G1
	if cs == 1 {
		j = I
		k = V
		l = W
		n = X
		o = 6
		goto a
	}
	goto S
ar:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 12
	bY = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	z = bZ
	Z = b0
	ay = b1
	goto as
f:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aE
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = z
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aD
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	goto aG
at:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aa = b8
	goto au
av:
	J = ay
	goto aw
ax:
	az = b9
	goto ay
az:
	cb = m.G1
	aA = 0
	if base.B2i32(cb == aA)|base.B2i32(aa == aA) != 0 {
		goto aH
	}
aI:
	cd = m.G1
	if cd == 0 {
		goto aJ
	}
	goto aA
aH:
	aB = 0
	m.StepsLeft = b - 1
	Fn5112(m, 25280978, aB)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		aD = J
		aE = aB
		goto f
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	cf = Fn5126(m, z)
	a = m.M
	b = m.StepsLeft
	ab = cf
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5125(m, z, ab, Z)
	a = m.M
	b = m.StepsLeft
	aC = 1
	ch = m.G1
	if ch == aC {
		aD = ab
		aE = aC
		goto f
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn176(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aF, aG, aH, aI, aJ, r, aK, aL, aM, aN, aO, d, c, C, ad int32
	var g, aP, aQ, aR, aS, aT, aU, aV, e, aW, p, aX, D, E, s, aY int32
	var ae, aZ, af, a0, a1, a2, ag, F, a3, ah, ai, K, q, f, a4, G int32
	var L, N, a5, aj, a6, a7, ak, a8, al, a9, t, ba, am, u, O, bb int32
	var an, bc, bd, be, bf, bg, ao, bh, bi, h, ap, bj, bk, bl, bm, bn int32
	var bo, bp, aq, bq, br, P, bs, bt, Q, bu, ar, as, bv, bw, at, au int32
	var bx, by, bz, bA, bB, bC, bD, av, bE, bF, bG, aw, bH, i, bI, H int32
	var bJ, bK, bL, bM, v, w, x, y, bN, bO, bP, R, S, T, U, bQ int32
	var bR, bS, I, V, W, X, bT, ax, bU, bV, bW, bX, bY, Y, bZ, b0 int32
	var b1, z, Z, ay, b2, b3, b4, b5, b6, b7, b8, aa, b9, ca, J, az int32
	var cb, aA, aB, cc, cd, ce, cf, ab, cg, aC, ch, ci, aD, aE, cj, ck int32
	var cl, cm, cn, co, ac, cp, cq, cr, cs, ct, j, k, l, n, o, cu int32
	var cv, cw, cx, cy, cz, A, cA, cB, cC int32
	B = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	d = l0
	c = l1
	C = B
	ad = B
	g = B
h:
	aP = m.G1
	if aP == 2 {
		goto i
	}
	e = B
j:
	aW = m.G1
	if aW != 0 {
		goto k
	}
	p = base.B2i32(d == 0)
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	E = C
	s = p
n:
	aY = m.G1
	if s != 0 {
		goto o
	}
	ae = 1
p:
	if ae != 0 {
		goto q
	}
	F = E
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	K = F
	q = s
	f = g
t:
	a4 = m.G1
	if a4 == 0 {
		goto u
	}
	N = K
v:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	ak = N
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	u = ak
	O = q
B:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	i = c
D:
	bI = m.G1
	if bI == 0 {
		goto E
	}
	H = O
F:
	bJ = m.G1
	if bJ == 0 {
		goto G
	}
H:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
b:
	bM = m.G1
	if bM == 0 {
		goto J
	}
	v = i
	w = u
	x = H
	y = f
c:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
L:
	bP = m.G1
	if bP == 0 {
		goto M
	}
	R = v
	S = w
	T = x
	U = y
N:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
P:
	bS = m.G1
	if bS == 0 {
		goto Q
	}
	I = R
	V = S
	W = T
	X = U
d:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
S:
	ct = m.G1
	if ct == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = aK
	c = aO
	C = aL
	ad = aM
	g = aN
	goto h
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = o
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
	m.StepsLeft = b
	return 0
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	e = aV
	goto j
k:
	p = ad
	goto l
m:
	if p != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	if d&3 != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&2048 != 0 {
		v = c
		w = D
		x = p
		y = g
		goto c
	}
	E = D
	s = base.B2i32(D&16415 != 16389)
	goto n
o:
	ae = aY
	goto p
q:
	aZ = m.G1
	af = 0
	if base.B2i32(aZ == af)|base.B2i32(e == af) != 0 {
		goto U
	}
V:
	a1 = m.G1
	if a1 != 0 {
		goto W
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = a2
X:
	F = ag
	goto r
U:
	m.StepsLeft = b - 1
	Fn9565(m, d)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		j = c
		k = E
		l = s
		n = g
		o = 0
		goto a
	}
	goto V
W:
	ag = E
	goto X
s:
	if F&31 != 12 {
		R = c
		S = F
		T = s
		U = g
		goto N
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = ah & -2
	K = ai
	q = ai
	f = ah
	goto t
u:
	G = K
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 25589248 {
		ak = G
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if L != 0 {
		G = L
		goto Y
	}
	N = L
	goto v
w:
	m.StepsLeft = b - 1
	Fn5122(m, q, 25589248)
	a = m.M
	b = m.StepsLeft
	aj = 1
	a6 = m.G1
	if a6 == aj {
		j = c
		k = N
		l = q
		n = f
		o = aj
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	al = d + 20
	if f&1 == 0 {
		goto Z
	}
	t = al
aa:
	if c&-3 != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	m.StepsLeft = b
	return 2
Z:
	a9 = *(*int32)(unsafe.Add(a, uint32(al)))
	t = a9
	goto aa
ad:
	u = t
	O = am
	goto B
ab:
	if c&3 != 0 {
		I = c
		V = t
		W = q
		X = f
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba&31 != 5 {
		I = c
		V = t
		W = q
		X = f
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if am != 0 {
		goto ad
	}
	goto ac
C:
	an = 0
	bc = m.G1
	if bc == 2 {
		goto ae
	}
	h = c
	ap = an
af:
	bj = m.G1
	if bj == 2 {
		goto ag
	}
	aq = an
ah:
	bq = m.G1
	if bq == 0 {
		goto ai
	}
	P = ap
aj:
	bs = m.G1
	if bs == 0 {
		goto ak
	}
	Q = P
al:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(aq == ar) != 0 {
		goto am
	}
	at = h
an:
	au = at
ao:
	bx = m.G1
	if bx == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bH = m.G1
	if bH == 1 {
		j = c
		k = u
		l = O
		n = f
		o = 2
		goto a
	}
	i = aw
	goto D
ae:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(ao)))
	bi = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = bh
	ap = bi
	goto af
aq:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(av))) = h
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = Q
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	aw = 0
	goto e
ag:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	aq = bp
	goto ah
ai:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	P = base.B2i32(br&18432 == 2048)
	goto aj
ak:
	if P != 0 {
		au = h
		goto ao
	}
	m.StepsLeft = b - 1
	bt = Fn7625(m, h)
	a = m.M
	b = m.StepsLeft
	Q = bt
	goto al
am:
	as = 1
	m.StepsLeft = b - 1
	bv = Fn9528(m, Q, h, as)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == as {
		goto aq
	}
	at = bv
	goto an
ap:
	aw = au
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	H = base.B2i32(i == 0)
	goto F
G:
	if H != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn5652(m, d, i)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		j = i
		k = u
		l = H
		n = f
		o = 3
		goto a
	}
	goto b
J:
	m.StepsLeft = b
	return 2
K:
	m.StepsLeft = b - 1
	Fn5226(m, d)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		j = v
		k = w
		l = x
		n = y
		o = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn5123(m, d, 25258883)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = R
		k = S
		l = T
		n = U
		o = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ax = 0
	bU = m.G1
	if bU == 2 {
		goto ar
	}
	z = I
	Z = 5
	ay = ax
as:
	b2 = m.G1
	if b2 == 2 {
		goto at
	}
	aa = ax
au:
	b9 = m.G1
	ca = m.G1
	if ca != 0 {
		goto av
	}
	J = base.B2i32(z != 10)
aw:
	if J != 0 {
		goto ax
	}
	az = 1
ay:
	if az != 0 {
		goto az
	}
aA:
	ce = m.G1
	if ce == 0 {
		goto aB
	}
	ab = J
aC:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(aa == 1) != 0 {
		goto aD
	}
aE:
	ci = m.G1
	if ci == 0 {
		goto aF
	}
aG:
	cs = m.G1
	if cs == 1 {
		j = I
		k = V
		l = W
		n = X
		o = 6
		goto a
	}
	goto S
ar:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 12
	bY = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	z = bZ
	Z = b0
	ay = b1
	goto as
f:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aE
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = z
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aD
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	goto aG
at:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aa = b8
	goto au
av:
	J = ay
	goto aw
ax:
	az = b9
	goto ay
az:
	cb = m.G1
	aA = 0
	if base.B2i32(cb == aA)|base.B2i32(aa == aA) != 0 {
		goto aH
	}
aI:
	cd = m.G1
	if cd == 0 {
		goto aJ
	}
	goto aA
aH:
	aB = 0
	m.StepsLeft = b - 1
	Fn5112(m, 25280978, aB)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		aD = J
		aE = aB
		goto f
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	cf = Fn5126(m, z)
	a = m.M
	b = m.StepsLeft
	ab = cf
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5125(m, z, ab, Z)
	a = m.M
	b = m.StepsLeft
	aC = 1
	ch = m.G1
	if ch == aC {
		aD = ab
		aE = aC
		goto f
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn178(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aF, aG, aH, aI, aJ, r, aK, aL, aM, aN, aO, d, c, C, ad int32
	var g, aP, aQ, aR, aS, aT, aU, aV, e, aW, p, aX, D, E, s, aY int32
	var ae, aZ, af, a0, a1, a2, ag, F, a3, ah, ai, K, q, f, a4, G int32
	var L, N, a5, aj, a6, a7, ak, a8, al, a9, t, ba, am, u, O, bb int32
	var an, bc, bd, be, bf, bg, ao, bh, bi, h, ap, bj, bk, bl, bm, bn int32
	var bo, bp, aq, bq, br, P, bs, bt, Q, bu, ar, as, bv, bw, at, au int32
	var bx, by, bz, bA, bB, bC, bD, av, bE, bF, bG, aw, bH, i, bI, H int32
	var bJ, bK, bL, bM, v, w, x, y, bN, bO, bP, R, S, T, U, bQ int32
	var bR, bS, I, V, W, X, bT, ax, bU, bV, bW, bX, bY, Y, bZ, b0 int32
	var b1, z, Z, ay, b2, b3, b4, b5, b6, b7, b8, aa, b9, ca, J, az int32
	var cb, aA, aB, cc, cd, ce, cf, ab, cg, aC, ch, ci, aD, aE, cj, ck int32
	var cl, cm, cn, co, ac, cp, cq, cr, cs, ct, j, k, l, n, o, cu int32
	var cv, cw, cx, cy, cz, A, cA, cB, cC int32
	B = 0
	aF = m.G1
	if aF == 2 {
		goto g
	}
	d = l0
	c = l1
	C = B
	ad = B
	g = B
h:
	aP = m.G1
	if aP == 2 {
		goto i
	}
	e = B
j:
	aW = m.G1
	if aW != 0 {
		goto k
	}
	p = base.B2i32(d == 0)
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	E = C
	s = p
n:
	aY = m.G1
	if s != 0 {
		goto o
	}
	ae = 1
p:
	if ae != 0 {
		goto q
	}
	F = E
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
	K = F
	q = s
	f = g
t:
	a4 = m.G1
	if a4 == 0 {
		goto u
	}
	N = K
v:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	a7 = m.G1
	if a7 == 0 {
		goto y
	}
	ak = N
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	u = ak
	O = q
B:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	i = c
D:
	bI = m.G1
	if bI == 0 {
		goto E
	}
	H = O
F:
	bJ = m.G1
	if bJ == 0 {
		goto G
	}
H:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
b:
	bM = m.G1
	if bM == 0 {
		goto J
	}
	v = i
	w = u
	x = H
	y = f
c:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
L:
	bP = m.G1
	if bP == 0 {
		goto M
	}
	R = v
	S = w
	T = x
	U = y
N:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 5) != 0 {
		goto O
	}
P:
	bS = m.G1
	if bS == 0 {
		goto Q
	}
	I = R
	V = S
	W = T
	X = U
d:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
S:
	ct = m.G1
	if ct == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = aK
	c = aO
	C = aL
	ad = aM
	g = aN
	goto h
a:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = o
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(A))) = d
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = n
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 20
	m.StepsLeft = b
	return 0
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	e = aV
	goto j
k:
	p = ad
	goto l
m:
	if p != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	if d&3 != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D&2048 != 0 {
		v = c
		w = D
		x = p
		y = g
		goto c
	}
	E = D
	s = base.B2i32(D&16415 != 16389)
	goto n
o:
	ae = aY
	goto p
q:
	aZ = m.G1
	af = 0
	if base.B2i32(aZ == af)|base.B2i32(e == af) != 0 {
		goto U
	}
V:
	a1 = m.G1
	if a1 != 0 {
		goto W
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = a2
X:
	F = ag
	goto r
U:
	m.StepsLeft = b - 1
	Fn9565(m, d)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		j = c
		k = E
		l = s
		n = g
		o = 0
		goto a
	}
	goto V
W:
	ag = E
	goto X
s:
	if F&31 != 12 {
		R = c
		S = F
		T = s
		U = g
		goto N
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = ah & -2
	K = ai
	q = ai
	f = ah
	goto t
u:
	G = K
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 25589248 {
		ak = G
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if L != 0 {
		G = L
		goto Y
	}
	N = L
	goto v
w:
	m.StepsLeft = b - 1
	Fn5122(m, q, 25589248)
	a = m.M
	b = m.StepsLeft
	aj = 1
	a6 = m.G1
	if a6 == aj {
		j = c
		k = N
		l = q
		n = f
		o = aj
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	al = d + 20
	if f&1 == 0 {
		goto Z
	}
	t = al
aa:
	if c&-3 != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	m.StepsLeft = b
	return 2
Z:
	a9 = *(*int32)(unsafe.Add(a, uint32(al)))
	t = a9
	goto aa
ad:
	u = t
	O = am
	goto B
ab:
	if c&3 != 0 {
		I = c
		V = t
		W = q
		X = f
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if ba&31 != 5 {
		I = c
		V = t
		W = q
		X = f
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if am != 0 {
		goto ad
	}
	goto ac
C:
	an = 0
	bc = m.G1
	if bc == 2 {
		goto ae
	}
	h = c
	ap = an
af:
	bj = m.G1
	if bj == 2 {
		goto ag
	}
	aq = an
ah:
	bq = m.G1
	if bq == 0 {
		goto ai
	}
	P = ap
aj:
	bs = m.G1
	if bs == 0 {
		goto ak
	}
	Q = P
al:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(aq == ar) != 0 {
		goto am
	}
	at = h
an:
	au = at
ao:
	bx = m.G1
	if bx == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bH = m.G1
	if bH == 1 {
		j = c
		k = u
		l = O
		n = f
		o = 2
		goto a
	}
	i = aw
	goto D
ae:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 8
	bg = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(ao)))
	bi = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	h = bh
	ap = bi
	goto af
aq:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(av))) = h
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = Q
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	aw = 0
	goto e
ag:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	aq = bp
	goto ah
ai:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	P = base.B2i32(br&18432 == 2048)
	goto aj
ak:
	if P != 0 {
		au = h
		goto ao
	}
	m.StepsLeft = b - 1
	bt = Fn7625(m, h)
	a = m.M
	b = m.StepsLeft
	Q = bt
	goto al
am:
	as = 1
	m.StepsLeft = b - 1
	bv = Fn9528(m, Q, h, as)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == as {
		goto aq
	}
	at = bv
	goto an
ap:
	aw = au
	goto e
E:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = i
	H = base.B2i32(i == 0)
	goto F
G:
	if H != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto H
I:
	m.StepsLeft = b - 1
	Fn5652(m, d, i)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		j = i
		k = u
		l = H
		n = f
		o = 3
		goto a
	}
	goto b
J:
	m.StepsLeft = b
	return 2
K:
	m.StepsLeft = b - 1
	Fn5226(m, d)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		j = v
		k = w
		l = x
		n = y
		o = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	Fn5123(m, d, 25258883)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = R
		k = S
		l = T
		n = U
		o = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	ax = 0
	bU = m.G1
	if bU == 2 {
		goto ar
	}
	z = I
	Z = 5
	ay = ax
as:
	b2 = m.G1
	if b2 == 2 {
		goto at
	}
	aa = ax
au:
	b9 = m.G1
	ca = m.G1
	if ca != 0 {
		goto av
	}
	J = base.B2i32(z != 10)
aw:
	if J != 0 {
		goto ax
	}
	az = 1
ay:
	if az != 0 {
		goto az
	}
aA:
	ce = m.G1
	if ce == 0 {
		goto aB
	}
	ab = J
aC:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(aa == 1) != 0 {
		goto aD
	}
aE:
	ci = m.G1
	if ci == 0 {
		goto aF
	}
aG:
	cs = m.G1
	if cs == 1 {
		j = I
		k = V
		l = W
		n = X
		o = 6
		goto a
	}
	goto S
ar:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 12
	bY = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	z = bZ
	Z = b0
	ay = b1
	goto as
f:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aE
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = z
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aD
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 12
	goto aG
at:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	aa = b8
	goto au
av:
	J = ay
	goto aw
ax:
	az = b9
	goto ay
az:
	cb = m.G1
	aA = 0
	if base.B2i32(cb == aA)|base.B2i32(aa == aA) != 0 {
		goto aH
	}
aI:
	cd = m.G1
	if cd == 0 {
		goto aJ
	}
	goto aA
aH:
	aB = 0
	m.StepsLeft = b - 1
	Fn5112(m, 25280978, aB)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		aD = J
		aE = aB
		goto f
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	cf = Fn5126(m, z)
	a = m.M
	b = m.StepsLeft
	ab = cf
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5125(m, z, ab, Z)
	a = m.M
	b = m.StepsLeft
	aC = 1
	ch = m.G1
	if ch == aC {
		aD = ab
		aE = aC
		goto f
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn199(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, ao, ap, aq, ar, as, s, at, au, av, aw, ax, c, d, B, U int32
	var e, ay, az, aA, aB, aC, aD, aE, f, aF, i, aG, C, D, t, aH int32
	var V, aI, W, aJ, aK, aL, X, E, aM, Y, Z, L, F, j, aN, G int32
	var N, O, aO, aa, aP, aQ, ab, aR, ac, aS, ad, aT, aU, P, ae, af int32
	var g, u, aV, aW, h, H, aX, aY, aZ, a0, I, a1, Q, ag, ah, ai int32
	var R, J, a2, aj, S, a3, a4, K, a5, a6, a7, k, v, w, x, y int32
	var a8, a9, ba, T, ak, al, am, an, bb, bc, bd, l, n, o, p, q int32
	var r, be, bf, bg, bh, bi, bj, z, bk, bl, bm int32
	A = 0
	ao = m.G1
	if ao == 2 {
		goto e
	}
	c = l0
	d = l1
	B = A
	U = A
	e = A
f:
	ay = m.G1
	if ay == 2 {
		goto g
	}
	f = A
h:
	aF = m.G1
	if aF != 0 {
		goto i
	}
	i = base.B2i32(c == 0)
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	D = B
	t = i
l:
	aH = m.G1
	if t != 0 {
		goto m
	}
	V = 1
n:
	if V != 0 {
		goto o
	}
	E = D
p:
	aM = m.G1
	if aM == 0 {
		goto q
	}
	L = E
	F = t
	j = e
r:
	aN = m.G1
	if aN == 0 {
		goto s
	}
	O = L
t:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	aQ = m.G1
	if aQ == 0 {
		goto w
	}
	ab = O
x:
	aR = m.G1
	if aR == 0 {
		goto y
	}
	g = ab
	u = F
z:
	aV = m.G1
	if aV == 0 {
		goto A
	}
	H = d
B:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
D:
	aZ = m.G1
	if aZ == 0 {
		goto E
	}
	I = H
F:
	a1 = m.G1
	if a1 == 0 {
		goto G
	}
	ah = c
	ai = I
H:
	R = ah
	J = ai
d:
	a2 = m.G1
	if a2 == 0 {
		goto I
	}
	aj = R
	S = J
J:
	a3 = m.G1
	if a3 == 0 {
		goto K
	}
	K = aj
L:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
N:
	a7 = m.G1
	if a7 == 0 {
		goto O
	}
	k = K
	v = S
	w = g
	x = u
	y = j
b:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
Q:
	ba = m.G1
	if ba == 0 {
		goto R
	}
	T = k
	ak = v
	al = w
	am = x
	an = y
S:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 5) != 0 {
		goto T
	}
U:
	bd = m.G1
	if bd == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	au = *(*int32)(unsafe.Add(a, uint32(s)+4))
	av = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c = at
	d = au
	B = av
	U = aw
	e = ax
	goto f
a:
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = r
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi + 4
	bj = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = q
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 20
	m.StepsLeft = b
	return 0
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	f = aE
	goto h
i:
	i = U
	goto j
k:
	if i != 0 {
		k = c
		v = d
		w = B
		x = i
		y = e
		goto b
	}
	if c&3 != 0 {
		k = c
		v = d
		w = B
		x = i
		y = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C&2048 != 0 {
		k = c
		v = d
		w = C
		x = i
		y = e
		goto b
	}
	D = C
	t = base.B2i32(C&16415 != 16389)
	goto l
m:
	V = aH
	goto n
o:
	aI = m.G1
	W = 0
	if base.B2i32(aI == W)|base.B2i32(f == W) != 0 {
		goto W
	}
X:
	aK = m.G1
	if aK != 0 {
		goto Y
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	X = aL
Z:
	E = X
	goto p
W:
	m.StepsLeft = b - 1
	Fn9565(m, c)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		l = c
		n = d
		o = D
		p = t
		q = e
		r = 0
		goto a
	}
	goto X
Y:
	X = D
	goto Z
q:
	if E&31 != 12 {
		T = c
		ak = d
		al = E
		am = t
		an = e
		goto S
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = Y & -2
	L = Z
	F = Z
	j = Y
	goto r
s:
	G = L
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 25589248 {
		ab = G
		goto x
	}
	N = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if N != 0 {
		G = N
		goto aa
	}
	O = N
	goto t
u:
	m.StepsLeft = b - 1
	Fn5122(m, F, 25589248)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aP = m.G1
	if aP == aa {
		l = c
		n = d
		o = O
		p = F
		q = j
		r = aa
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ac = c + 20
	if j&1 == 0 {
		goto ab
	}
	ad = ac
ac:
	if d == 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if aT&31 != 12 {
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d+16)))
	P = aU & -2
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 27859664 {
		af = 6
		goto ae
	}
	ae = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if ae != 0 {
		P = ae
		goto ad
	}
c:
	af = 0
ae:
	g = ad
	u = af
	goto z
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = aS
	goto ac
A:
	if u == 0 {
		goto af
	}
	h = d
ag:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = h
	if h == 0 {
		R = c
		J = h
		goto d
	}
	if h&3 != 0 {
		R = c
		J = h
		goto d
	}
	H = h
	goto B
af:
	if d != 6 {
		I = d
		goto F
	}
	aW = *(*int32)(unsafe.Add(a, _consts[6]))
	h = aW
	goto ag
C:
	m.StepsLeft = b - 1
	Fn5652(m, c, H)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		l = c
		n = H
		o = g
		p = u
		q = j
		r = 2
		goto a
	}
	goto D
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+44))
	m.StepsLeft = b
	return a0
G:
	Q = I & -3
	if Q != 0 {
		aj = Q
		S = I
		goto J
	}
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = ag
	ah = Q
	ai = ag
	goto H
I:
	m.StepsLeft = b
	return J
K:
	a4 = *(*int32)(unsafe.Add(a, _consts[4]))
	K = a4
	goto L
M:
	m.StepsLeft = b - 1
	Fn5082(m, K, 25297921, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		l = K
		n = S
		o = g
		p = u
		q = j
		r = 3
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn5226(m, k)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		l = k
		n = v
		o = w
		p = x
		q = y
		r = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.StepsLeft = b - 1
	Fn5123(m, T, 25258883)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		l = T
		n = ak
		o = al
		p = am
		q = an
		r = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, a2, a3, a4, a5, a6, j, a7, a8, a9, ba, bb, bc, d, c, e int32
	var ah, ai, s, bd, be, bf, bg, bh, bi, bj, f, bk, bl, aj, y, g int32
	var bm, bn, z, bo, ak, N, bp, bq, br, bs, bt, al, bu, bv, A, am int32
	var bw, bx, by, bz, bA, bB, bC, an, bD, ao, h, ap, bE, bF, bG, aq int32
	var bH, bI, O, bJ, ar, bK, bL, bM, bN, bO, bP, bQ, as, bR, bS, bT int32
	var at, bU, au, bV, bW, B, bX, av, bY, bZ, b0, b1, b2, aw, b3, b4 int32
	var C, ax, b5, P, b6, b7, b8, b9, ca, cb, cc, cd, ay, ce, cf, Q int32
	var cg, az, ch, ci, R, cj, ck, cl, cm, cn, co, aA, cp, cq, cr, aB int32
	var aC, cs, i, ct, cu, k, cv, cw, S, cx, cy, aD, t, cz, cA, D int32
	var E, cB, T, cC, cD, cE, cF, cG, F, cH, cI, cJ, cK, U, G, aE int32
	var aF, cL, cM, cN, cO, cP, cQ, cR, aG, cS, cT, H, V, W, cU, aH int32
	var cV, cW, aI, cX, cY, cZ, c0, c1, c2, c3, I, c4, c5, c6, aJ, c7 int32
	var aK, aL, J, c8, c9, u, da, db, dc, X, dd, v, w, de, df, dg int32
	var dh, di, dj, aM, dk, dl, K, Y, dm, dn, do, dp, dq, dr, ds, dt int32
	var aN, aO, du, dv, aP, dw, dx, dy, dz, dA, dB, dC, aQ, dD, dE, dF int32
	var aR, dG, aS, Z, aT, dH, aa, aU, aV, aW, dI, aX, dJ, dK, dL, dM int32
	var dN, ab, dO, dP, dQ, L, ac, ad, dR, dS, dT, dU, dV, dW, dX, ae int32
	var dY, aY, dZ, d0, af, d1, aZ, d2, d3, a0, a1, d4, d5, d6, d7, d8 int32
	var d9, ag, ea, eb, ec, ed, ee, l, n, o, p, q, ef, eg, eh, ei int32
	var ej, ek, r, el, em, en int32
	x = 0
	a2 = m.G1
	if a2 == 2 {
		goto l
	}
	d = l0
	c = l1
	e = l2
	ah = x
	ai = x
	s = x
m:
	bd = m.G1
	if bd == 2 {
		goto n
	}
	f = x
o:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	y = ah
	g = ai
q:
	bm = m.G1
	if bm == 0 {
		goto r
	}
	z = y
s:
	bo = m.G1
	ak = 0
	if base.B2i32(bo == ak)|base.B2i32(f == ak) != 0 {
		goto t
	}
	au = z
u:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	B = au
w:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	i = B
y:
	ct = m.G1
	if ct == 0 {
		goto z
	}
	k = s
A:
	cv = m.G1
	if cv == 0 {
		goto B
	}
	S = d
C:
	cx = m.G1
	if cx == 0 {
		goto D
	}
	D = S
	E = c
E:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	aK = D
G:
	aL = E
	J = aK
H:
	c8 = m.G1
	if c8 == 0 {
		goto I
	}
	u = aL
J:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	X = J
L:
	dd = m.G1
	if dd == 0 {
		Z = X
		aT = u
		goto M
	}
	v = X
	w = u
c:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
	aS = v
O:
	Z = aS
	aT = w
M:
	dH = m.G1
	if dH == 0 {
		goto P
	}
	aa = Z
	aU = aT
	aV = i
	aW = k
Q:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	ee = m.G1
	if ee == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 24
	a6 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = a7
	c = bc
	e = a8
	ah = a9
	ai = ba
	s = bb
	goto m
a:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = q
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = p
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 24
	m.StepsLeft = b
	return 0
n:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	f = bj
	goto o
p:
	bl = m.G0
	aj = bl - 16
	m.G0 = aj
	y = base.B2i32(uint32(d-3) <= 4294967293)
	g = aj
	goto q
r:
	if y != 0 {
		aa = d
		aU = c
		aV = y
		aW = s
		goto Q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bn
	z = g + 12
	goto s
t:
	N = 0
	bp = m.G1
	if bp == 2 {
		goto U
	}
	A = z
	am = N
V:
	bw = m.G1
	if bw == 2 {
		goto W
	}
	an = N
X:
	bD = m.G1
	if bD == 0 {
		goto Y
	}
	h = am
	ap = N
Z:
	bE = m.G1
	if bE == 0 {
		goto aa
	}
ab:
	bG = m.G1
	aq = 0
	if base.B2i32(bG == aq)|base.B2i32(an == aq) != 0 {
		goto ac
	}
	O = h
ad:
	bJ = m.G1
	if bJ == 0 {
		goto ae
	}
af:
	ar = O
ag:
	bK = m.G1
	if bK == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = m.G1
	if bU == 1 {
		l = d
		n = c
		o = z
		p = s
		q = 0
		goto a
	}
	au = at
	goto u
U:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 8
	bt = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(al)))
	bv = *(*int32)(unsafe.Add(a, uint32(al)+4))
	A = bu
	am = bv
	goto V
ai:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(as))) = A
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = h
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	at = 0
	goto d
W:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 4
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	an = bC
	goto X
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	h = ao
	ap = base.B2i32(ao == 0)
	goto Z
aa:
	if ap != 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if bF&31 == 5 {
		ar = h
		goto ag
	}
e:
	goto ab
ac:
	m.StepsLeft = b - 1
	bH = Fn7668(m, h, 5, 25250751, 3377)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto ai
	}
	O = bH
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(A))) = O
	goto af
ah:
	at = ar
	goto d
v:
	bW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = bW
	goto w
x:
	av = 0
	bY = m.G1
	if bY == 2 {
		goto aj
	}
	C = B
	ax = av
ak:
	b5 = m.G1
	if b5 != 0 {
		goto al
	}
	P = 0
am:
	b6 = m.G1
	b7 = m.G1
	if b7 == 2 {
		goto an
	}
	ay = av
ao:
	if base.B2i32(b6 == 0)|base.B2i32(ay == 0) != 0 {
		goto ap
	}
	Q = C
aq:
	cg = m.G1
	if cg == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = 1
	cs = m.G1
	if cs == aC {
		l = d
		n = c
		o = B
		p = s
		q = aC
		goto a
	}
	i = aB
	goto y
as:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = C
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = P
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	aB = 0
	goto f
aj:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 8
	b2 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	C = b3
	ax = b4
	goto ak
al:
	P = ax
	goto am
an:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ay = cd
	goto ao
ap:
	m.StepsLeft = b - 1
	ce = Fn4607(m, C)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto as
	}
	Q = ce
	goto aq
ar:
	if Q < 0 {
		R = P
		goto g
	}
	az = Q & 16777215
	ch = *(*int32)(unsafe.Add(a, _consts[7]))
	if ch <= az {
		R = 0
		goto g
	}
	ci = *(*int32)(unsafe.Add(a, uint32(az<<4)+uint32(_consts[8])))
	R = ci
g:
	aB = R
	goto f
z:
	cu = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = base.B2i32(cu != 1)
	goto A
B:
	if k != 0 {
		v = d
		w = c
		goto c
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(i+71))))
	if cw&1 != 0 {
		v = d
		w = c
		goto c
	}
	S = base.B2i32(d == 1)
	goto C
D:
	if S == 0 {
		goto at
	}
	if e == 0 {
		goto h
	}
	if e&3 != 0 {
		goto h
	}
	t = e + 4
b:
	cz = *(*int32)(unsafe.Add(a, _consts[9]))
	cA = *(*int32)(unsafe.Add(a, uint32(t)))
	D = cA
	E = cz
	goto E
at:
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = c
	J = cy
	goto H
h:
	switch e {
	case 0:
		t = 28510452
		goto b
	default:
	case 2:
		goto au
	case 6:
		goto av
	}
	if e&1 != 0 {
		goto aw
	}
	aD = 28511964
ax:
	t = aD
	goto b
av:
	t = 28510448
	goto b
au:
	t = 28510444
	goto b
aw:
	aD = 28510380
	goto ax
F:
	T = 0
	cC = m.G1
	if cC == 2 {
		goto ay
	}
	U = D
	G = E
	aE = T
	aF = T
az:
	cL = m.G1
	if cL == 2 {
		goto aA
	}
	aG = T
aB:
	cS = m.G1
	if cS == 0 {
		goto aC
	}
	V = aE
	W = aF
aD:
	cU = m.G1
	aH = 0
	if base.B2i32(cU == aH)|base.B2i32(aG == aH) != 0 {
		goto aE
	}
	aI = G
aF:
	cX = m.G1
	if cX == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c7 = m.G1
	if c7 == 1 {
		l = D
		n = E
		o = i
		p = k
		q = 2
		goto a
	}
	aK = aJ
	goto G
ay:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 16
	cG = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(F)))
	cI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(F)+12))
	U = cH
	G = cI
	aE = cK
	aF = cJ
	goto az
aH:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(I))) = U
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = V
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 16
	aJ = 0
	goto i
aA:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aG = cR
	goto aB
aC:
	cT = m.G0
	H = cT - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 0
	V = H + 12
	W = H
	goto aD
aE:
	m.StepsLeft = b - 1
	cV = Fn10797(m, U, G, V)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto aH
	}
	aI = cV
	goto aF
aG:
	m.G0 = W + 16
	aJ = aI
	goto i
I:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	u = c9
	goto J
K:
	m.StepsLeft = b - 1
	db = Fn330(m, u, J, 0)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		l = J
		n = u
		o = i
		p = k
		q = 3
		goto a
	}
	X = db
	goto L
N:
	df = m.G1
	if df == 2 {
		goto aI
	}
	K = v
	Y = w
aJ:
	dm = m.G1
	dn = m.G1
	if dn == 2 {
		goto aK
	}
	aN = 0
aL:
	if base.B2i32(dm == 0)|base.B2i32(aN == 0) != 0 {
		goto aM
	}
	aP = K
aN:
	dw = m.G1
	if dw == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dG = m.G1
	if dG == 1 {
		l = v
		n = w
		o = i
		p = k
		q = 4
		goto a
	}
	aS = aR
	goto O
aI:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 8
	dj = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(aM)))
	dl = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	K = dk
	Y = dl
	goto aJ
aP:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = aO
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = K
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = Y
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 8
	aR = 0
	goto j
aK:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aN = dt
	goto aL
aM:
	aO = 0
	m.StepsLeft = b - 1
	du = Fn10984(m, K, Y, aO)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aP
	}
	aP = du
	goto aN
aO:
	aR = aP
	goto j
P:
	m.G0 = g + 16
	m.StepsLeft = b
	return Z
R:
	aX = 2
	dJ = m.G1
	if dJ == aX {
		goto aQ
	}
	L = aa
	ac = 1
	ad = aX
aR:
	dR = m.G1
	if dR == 2 {
		goto aS
	}
	ae = 0
aT:
	dY = m.G1
	aY = 0
	if base.B2i32(dY == aY)|base.B2i32(ae == aY) != 0 {
		goto aU
	}
	af = L
aV:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(ae == 1) != 0 {
		goto aW
	}
aX:
	d3 = m.G1
	if d3 == 0 {
		goto aY
	}
aZ:
	ed = m.G1
	if ed == 1 {
		l = aa
		n = aU
		o = aV
		p = aW
		q = 5
		goto a
	}
	goto S
aQ:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 12
	dN = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(ab)))
	dP = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	L = dO
	ac = dP
	ad = dQ
	goto aR
k:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = a1
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a0
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ad
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 12
	goto aZ
aS:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	ae = dX
	goto aT
aU:
	m.StepsLeft = b - 1
	dZ = Fn10848(m, L, ac, ad)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		a0 = L
		a1 = 0
		goto k
	}
	af = dZ
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5256(m, af)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	d2 = m.G1
	if d2 == aZ {
		a0 = af
		a1 = aZ
		goto k
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, a3, a4, a5, a6, a7, j, a8, a9, ba, bb, bc, bd, d, c, e int32
	var ah, ai, s, be, bf, bg, bh, bi, bj, bk, f, bl, bm, aj, y, g int32
	var bn, bo, z, bp, ak, N, bq, br, bs, bt, bu, al, bv, bw, A, am int32
	var bx, by, bz, bA, bB, bC, bD, an, bE, ao, h, ap, bF, bG, bH, aq int32
	var bI, bJ, O, bK, ar, bL, bM, bN, bO, bP, bQ, bR, as, bS, bT, bU int32
	var at, bV, au, bW, bX, B, bY, av, bZ, b0, b1, b2, b3, aw, b4, b5 int32
	var C, ax, b6, P, b7, b8, b9, ca, cb, cc, cd, ce, ay, cf, cg, Q int32
	var ch, az, ci, cj, R, ck, cl, cm, cn, co, cp, aA, cq, cr, cs, aB int32
	var aC, ct, i, cu, cv, k, cw, cx, S, cy, cz, aD, t, cA, cB, D int32
	var E, cC, T, cD, cE, cF, cG, cH, F, cI, cJ, cK, cL, U, G, aE int32
	var aF, cM, cN, cO, cP, cQ, cR, cS, aG, cT, cU, H, V, W, cV, aH int32
	var cW, cX, aI, cY, cZ, c0, c1, c2, c3, c4, I, c5, c6, c7, aJ, c8 int32
	var aK, aL, J, c9, da, u, db, aM, dc, dd, X, de, v, w, df, dg int32
	var dh, di, dj, dk, aN, dl, dm, K, Y, dn, do, dp, dq, dr, ds, dt int32
	var du, aO, aP, dv, dw, aQ, dx, dy, dz, dA, dB, dC, dD, aR, dE, dF int32
	var dG, aS, dH, aT, Z, aU, dI, aa, aV, aW, aX, dJ, aY, dK, dL, dM int32
	var dN, dO, ab, dP, dQ, dR, L, ac, ad, dS, dT, dU, dV, dW, dX, dY int32
	var ae, dZ, aZ, d0, d1, af, d2, a0, d3, d4, a1, a2, d5, d6, d7, d8 int32
	var d9, ea, ag, eb, ec, ed, ee, ef, l, n, o, p, q, eg, eh, ei int32
	var ej, ek, el, r, em, en, eo int32
	x = 0
	a3 = m.G1
	if a3 == 2 {
		goto l
	}
	d = l0
	c = l1
	e = l2
	ah = x
	ai = x
	s = x
m:
	be = m.G1
	if be == 2 {
		goto n
	}
	f = x
o:
	bl = m.G1
	if bl == 0 {
		goto p
	}
	y = ah
	g = ai
q:
	bn = m.G1
	if bn == 0 {
		goto r
	}
	z = y
s:
	bp = m.G1
	ak = 0
	if base.B2i32(bp == ak)|base.B2i32(f == ak) != 0 {
		goto t
	}
	au = z
u:
	bW = m.G1
	if bW == 0 {
		goto v
	}
	B = au
w:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	i = B
y:
	cu = m.G1
	if cu == 0 {
		goto z
	}
	k = s
A:
	cw = m.G1
	if cw == 0 {
		goto B
	}
	S = d
C:
	cy = m.G1
	if cy == 0 {
		goto D
	}
	D = S
	E = c
E:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 2) != 0 {
		goto F
	}
	aK = D
G:
	aL = E
	J = aK
H:
	c9 = m.G1
	if c9 == 0 {
		goto I
	}
	u = aL
J:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
	X = J
L:
	de = m.G1
	if de == 0 {
		Z = X
		aU = u
		goto M
	}
	v = X
	w = u
c:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 4) != 0 {
		goto N
	}
	aT = v
O:
	Z = aT
	aU = w
M:
	dI = m.G1
	if dI == 0 {
		goto P
	}
	aa = Z
	aV = aU
	aW = i
	aX = k
Q:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	ef = m.G1
	if ef == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 24
	a7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = a8
	c = bd
	e = a9
	ah = ba
	ai = bb
	s = bc
	goto m
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = q
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = p
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 24
	m.StepsLeft = b
	return 0
n:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	f = bk
	goto o
p:
	bm = m.G0
	aj = bm - 16
	m.G0 = aj
	y = base.B2i32(uint32(d-3) <= 4294967293)
	g = aj
	goto q
r:
	if y != 0 {
		aa = d
		aV = c
		aW = y
		aX = s
		goto Q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bo
	z = g + 12
	goto s
t:
	N = 0
	bq = m.G1
	if bq == 2 {
		goto U
	}
	A = z
	am = N
V:
	bx = m.G1
	if bx == 2 {
		goto W
	}
	an = N
X:
	bE = m.G1
	if bE == 0 {
		goto Y
	}
	h = am
	ap = N
Z:
	bF = m.G1
	if bF == 0 {
		goto aa
	}
ab:
	bH = m.G1
	aq = 0
	if base.B2i32(bH == aq)|base.B2i32(an == aq) != 0 {
		goto ac
	}
	O = h
ad:
	bK = m.G1
	if bK == 0 {
		goto ae
	}
af:
	ar = O
ag:
	bL = m.G1
	if bL == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bV = m.G1
	if bV == 1 {
		l = d
		n = c
		o = z
		p = s
		q = 0
		goto a
	}
	au = at
	goto u
U:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 8
	bu = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(al)))
	bw = *(*int32)(unsafe.Add(a, uint32(al)+4))
	A = bv
	am = bw
	goto V
ai:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(as))) = A
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = h
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 8
	at = 0
	goto d
W:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	an = bD
	goto X
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(A)))
	h = ao
	ap = base.B2i32(ao == 0)
	goto Z
aa:
	if ap != 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if bG&31 == 5 {
		ar = h
		goto ag
	}
e:
	goto ab
ac:
	m.StepsLeft = b - 1
	bI = Fn7668(m, h, 5, 25250751, 3377)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto ai
	}
	O = bI
	goto ad
ae:
	*(*int32)(unsafe.Add(a, uint32(A))) = O
	goto af
ah:
	at = ar
	goto d
v:
	bX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	B = bX
	goto w
x:
	av = 0
	bZ = m.G1
	if bZ == 2 {
		goto aj
	}
	C = B
	ax = av
ak:
	b6 = m.G1
	if b6 != 0 {
		goto al
	}
	P = 0
am:
	b7 = m.G1
	b8 = m.G1
	if b8 == 2 {
		goto an
	}
	ay = av
ao:
	if base.B2i32(b7 == 0)|base.B2i32(ay == 0) != 0 {
		goto ap
	}
	Q = C
aq:
	ch = m.G1
	if ch == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = 1
	ct = m.G1
	if ct == aC {
		l = d
		n = c
		o = B
		p = s
		q = aC
		goto a
	}
	i = aB
	goto y
as:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = 0
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = C
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = P
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 8
	aB = 0
	goto f
aj:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 8
	b3 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	C = b4
	ax = b5
	goto ak
al:
	P = ax
	goto am
an:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	ay = ce
	goto ao
ap:
	m.StepsLeft = b - 1
	cf = Fn4607(m, C)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		goto as
	}
	Q = cf
	goto aq
ar:
	if Q < 0 {
		R = P
		goto g
	}
	az = Q & 16777215
	ci = *(*int32)(unsafe.Add(a, _consts[7]))
	if ci <= az {
		R = 0
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(az<<4)+uint32(_consts[8])))
	R = cj
g:
	aB = R
	goto f
z:
	cv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = base.B2i32(cv != 1)
	goto A
B:
	if k != 0 {
		v = d
		w = c
		goto c
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(i+71))))
	if cx&1 != 0 {
		v = d
		w = c
		goto c
	}
	S = base.B2i32(d == 1)
	goto C
D:
	if S == 0 {
		goto at
	}
	if e == 0 {
		goto h
	}
	if e&3 != 0 {
		goto h
	}
	t = e + 4
b:
	cA = *(*int32)(unsafe.Add(a, _consts[9]))
	cB = *(*int32)(unsafe.Add(a, uint32(t)))
	D = cB
	E = cA
	goto E
at:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = c
	J = cz
	goto H
h:
	switch e {
	case 0:
		t = 28510452
		goto b
	default:
	case 2:
		goto au
	case 6:
		goto av
	}
	if e&1 != 0 {
		goto aw
	}
	aD = 28511964
ax:
	t = aD
	goto b
av:
	t = 28510448
	goto b
au:
	t = 28510444
	goto b
aw:
	aD = 28510380
	goto ax
F:
	T = 0
	cD = m.G1
	if cD == 2 {
		goto ay
	}
	U = D
	G = E
	aE = T
	aF = T
az:
	cM = m.G1
	if cM == 2 {
		goto aA
	}
	aG = T
aB:
	cT = m.G1
	if cT == 0 {
		goto aC
	}
	V = aE
	W = aF
aD:
	cV = m.G1
	aH = 0
	if base.B2i32(cV == aH)|base.B2i32(aG == aH) != 0 {
		goto aE
	}
	aI = G
aF:
	cY = m.G1
	if cY == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c8 = m.G1
	if c8 == 1 {
		l = D
		n = E
		o = i
		p = k
		q = 2
		goto a
	}
	aK = aJ
	goto G
ay:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(F)))
	cJ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(F)+12))
	U = cI
	G = cJ
	aE = cL
	aF = cK
	goto az
aH:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = 0
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(I))) = U
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = V
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	aJ = 0
	goto i
aA:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aG = cS
	goto aB
aC:
	cU = m.G0
	H = cU - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 0
	V = H + 12
	W = H
	goto aD
aE:
	m.StepsLeft = b - 1
	cW = Fn10797(m, U, G, V)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		goto aH
	}
	aI = cW
	goto aF
aG:
	m.G0 = W + 16
	aJ = aI
	goto i
I:
	da = *(*int32)(unsafe.Add(a, uint32(g)+12))
	u = da
	goto J
K:
	aM = 1
	m.StepsLeft = b - 1
	dc = Fn330(m, u, J, aM)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == aM {
		l = J
		n = u
		o = i
		p = k
		q = 3
		goto a
	}
	X = dc
	goto L
N:
	dg = m.G1
	if dg == 2 {
		goto aI
	}
	K = v
	Y = w
aJ:
	dn = m.G1
	do = m.G1
	if do == 2 {
		goto aK
	}
	aO = 0
aL:
	if base.B2i32(dn == 0)|base.B2i32(aO == 0) != 0 {
		goto aM
	}
	aQ = K
aN:
	dx = m.G1
	if dx == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dH = m.G1
	if dH == 1 {
		l = v
		n = w
		o = i
		p = k
		q = 4
		goto a
	}
	aT = aS
	goto O
aI:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(aN)))
	dm = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	K = dl
	Y = dm
	goto aJ
aP:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = aP
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = K
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = Y
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 8
	aS = 0
	goto j
aK:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	aO = du
	goto aL
aM:
	aP = 0
	m.StepsLeft = b - 1
	dv = Fn10984(m, K, Y, aP)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		goto aP
	}
	aQ = dv
	goto aN
aO:
	aS = aQ
	goto j
P:
	m.G0 = g + 16
	m.StepsLeft = b
	return Z
R:
	aY = 2
	dK = m.G1
	if dK == aY {
		goto aQ
	}
	L = aa
	ac = 1
	ad = aY
aR:
	dS = m.G1
	if dS == 2 {
		goto aS
	}
	ae = 0
aT:
	dZ = m.G1
	aZ = 0
	if base.B2i32(dZ == aZ)|base.B2i32(ae == aZ) != 0 {
		goto aU
	}
	af = L
aV:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(ae == 1) != 0 {
		goto aW
	}
aX:
	d4 = m.G1
	if d4 == 0 {
		goto aY
	}
aZ:
	ee = m.G1
	if ee == 1 {
		l = aa
		n = aV
		o = aW
		p = aX
		q = 5
		goto a
	}
	goto S
aQ:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 12
	dO = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(ab)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	L = dP
	ac = dQ
	ad = dR
	goto aR
k:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = a2
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a1
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = ad
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 12
	goto aZ
aS:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	ae = dY
	goto aT
aU:
	m.StepsLeft = b - 1
	d0 = Fn10848(m, L, ac, ad)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		a1 = L
		a2 = 0
		goto k
	}
	af = d0
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5256(m, af)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	d3 = m.G1
	if d3 == a0 {
		a1 = af
		a2 = a0
		goto k
	}
	goto aX
aY:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn753(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aH, aI, aJ, aK, aL, g, aM, aN, aO, aP, aQ, aR, aS, z, d int32
	var ai, aj, ak, al, am, aT, aU, aV, aW, aX, aY, aZ, A, a0, a1, B int32
	var q, an, C, e, k, a2, h, l, n, ao, ap, P, o, Q, r, aq int32
	var R, ar, as, D, E, at, au, a3, av, F, G, p, aw, s, t, i int32
	var u, a4, ax, ay, a5, a6, c, a7, a8, az, aA, S, H, I, a9, v int32
	var aB, T, U, V, ba, aC, bb, bc, aD, aE, bd, aF, be, w, aG, J int32
	var K, L, N, x, y, bf, W, X, Y, Z, aa, O, bg, bh, bi, ab int32
	var ac, ad, ae, af, ag, ah, bj, bk, bl, bm, bn, bo, j, bp, bq, br int32
	f = 0
	aH = m.G1
	if aH == 2 {
		goto g
	}
	z = l0
	d = l1
	ai = f
	aj = f
	ak = f
	al = f
	am = f
h:
	aT = m.G1
	if aT == 2 {
		goto i
	}
	A = f
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
	}
	B = ai
	q = aj
	an = f
	C = ak
	e = al
	k = am
l:
	a2 = m.G1
	if a2 == 0 {
		goto m
	}
	s = d
	t = B
	i = q
	u = C
n:
	a4 = m.G1
	ax = 0
	if base.B2i32(a4 == ax)|base.B2i32(A == ax) != 0 {
		goto o
	}
	c = k
p:
	a7 = m.G1
	if a7 == 0 {
		goto q
	}
	S = s
	H = t
	I = u
r:
	a9 = m.G1
	if a9 == 0 {
		goto s
	}
	U = S
	V = e
t:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(A == 1) != 0 {
		goto u
	}
v:
	bc = m.G1
	if bc == 0 {
		goto w
	}
	aD = U
	aE = V
x:
	bd = m.G1
	if bd == 0 {
		goto y
	}
	aG = aE
z:
	J = aD
	K = H
	L = i
	N = I
	x = aG
	y = c
a:
	bf = m.G1
	if bf == 0 {
		goto A
	}
	W = J
	X = K
	Y = L
	Z = N
	aa = x
	O = y
e:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(A == 2) != 0 {
		goto B
	}
C:
	bi = m.G1
	if bi == 0 {
		goto D
	}
	m.StepsLeft = b
	return
g:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 28
	aL = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+24))
	z = aM
	d = aN
	ai = aO
	aj = aS
	ak = aP
	al = aQ
	am = aR
	goto h
b:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ah
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ag
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = ad
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 28
	m.StepsLeft = b
	return
i:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	A = aZ
	goto j
k:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	B = 8
	q = 3
	an = a1 - 43
	C = 25166574
	e = 0
	k = 2
	goto l
m:
	switch an {
	case 0:
		goto E
	default:
		J = d
		K = B
		L = q
		N = C
		x = e
		y = k
		goto a
	case 2:
		goto F
	case 30:
		h = B
		l = q
		n = C
	case 35:
		goto G
	}
c:
	if h == 0 {
		goto H
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if ao == 0 {
		goto I
	}
	ap = 1
	P = d + ap
	o = n
	Q = h - ap
	r = ao
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if r != aq {
		D = o
		E = r
		goto d
	}
	if aq == 0 {
		D = o
		E = r
		goto d
	}
	if Q == 0 {
		D = o
		E = r
		goto d
	}
	R = 1
	ar = o + R
	as = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if as != 0 {
		P = P + R
		o = ar
		Q = Q - R
		r = as
		goto J
	}
	D = ar
	E = 0
d:
	at = D
	au = E
K:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	av = au - a3
L:
	if av != 0 {
		J = d
		K = h
		L = l
		N = n
		x = e
		y = k
		goto a
	}
	F = d + h
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = F + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if p == 32 {
		F = G
		goto f
	}
	aw = base.B2i32(4294967290 < uint32(base.I32_extend8_s(p)-14))
	if 4294967290 < uint32(base.I32_extend8_s(p)-14) {
		F = G
		goto f
	}
	if p != 0 {
		J = G
		K = p
		L = l
		N = aw
		x = e
		y = k
		goto a
	}
	s = G
	t = p
	i = l
	u = aw
	goto n
G:
	h = 3
	l = 0
	n = 25314055
	goto c
F:
	h = 9
	l = 65533
	n = 25166563
	goto c
E:
	h = 9
	l = q
	n = 25166573
	goto c
H:
	av = 0
	goto L
I:
	at = n
	au = 0
	goto K
o:
	ay = 1
	m.StepsLeft = b - 1
	a5 = Fn650(m, ay)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == ay {
		ab = s
		ac = t
		ad = i
		ae = u
		af = e
		ag = k
		ah = 0
		goto b
	}
	c = a5
	goto p
q:
	if c&3 != 0 {
		W = s
		X = t
		Y = i
		Z = u
		aa = e
		O = c
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a8&31 != 12 {
		W = s
		X = t
		Y = i
		Z = u
		aa = e
		O = c
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aA = az & -2
	S = aA
	H = az
	I = aA
	goto r
s:
	v = S
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = base.B2i32(v == 25614960)
	if v == 25614960 {
		aD = v
		aE = aB
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(v)+52))
	if T != 0 {
		v = T
		goto M
	}
	U = T
	V = aB
	goto t
u:
	m.StepsLeft = b - 1
	Fn5122(m, I, 25614960)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bb = m.G1
	if bb == aC {
		ab = U
		ac = H
		ad = i
		ae = I
		af = V
		ag = c
		ah = aC
		goto b
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aF = c + 20
	if H&1 == 0 {
		goto N
	}
	w = aF
O:
	*(*uint16)(unsafe.Add(a, uint32(w)+12)) = uint16(i)
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	aG = w
	goto z
N:
	be = *(*int32)(unsafe.Add(a, uint32(aF)))
	w = be
	goto O
A:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	m.StepsLeft = b
	return
B:
	m.StepsLeft = b - 1
	Fn5123(m, O, 25242126)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		ab = W
		ac = X
		ad = Y
		ae = Z
		af = aa
		ag = O
		ah = 2
		goto b
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn783(m *base.Module, l0 int32, l1 int32) int32 {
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
	bg = Fn7668(m, e, 5, 25250751, 3377)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	bR = Fn4659(m)
	a = m.M
	b = m.StepsLeft
	E = bQ
	F = bR
	goto W
X:
	m.StepsLeft = b - 1
	bT = Fn9521(m, E, u, D, F)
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
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aB&15)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(aA)+1)) = uint8(cd)
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aB)>>4))+uint32(_consts[11]))))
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
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(au&av)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(w+as))) = uint8(b9)
	J = 4
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(au)>>(uint(J)%32)))+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(ca)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(at+as))))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(aw&av)+uint32(_consts[11]))))
	*(*uint8)(unsafe.Add(a, uint32(w+3))) = uint8(cb)
	ax = 2
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(aw)>>(uint(J)%32)))+uint32(_consts[11]))))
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
	cg = *(*int32)(unsafe.Add(a, _consts[10]))
	L = cg
	goto w
x:
	m.StepsLeft = b - 1
	Fn5082(m, L, 25248837, 0)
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
func Fn1031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, bp, bq, br, bs, bt, p, bu, bv, bw, bx, by, R, c, f, ax int32
	var ay, bz, bA, bB, bC, bD, bE, bF, g, bG, bH, i, az, bI, aA, w int32
	var d, S, bJ, aB, aC, bK, bL, bM, bN, bO, x, bP, bQ, bR, bS, T int32
	var U, q, aD, bT, bU, bV, bW, bX, bY, bZ, aE, b0, b1, V, W, b2 int32
	var aF, b3, b4, aG, b5, b6, b7, b8, b9, ca, cb, y, cc, cd, ce, aH int32
	var cf, aI, cg, aJ, z, h, ch, A, ci, aK, cj, ck, cl, cm, cn, B int32
	var co, cp, cq, cr, X, Y, r, aL, cs, ct, cu, cv, cw, cx, cy, aM int32
	var cz, cA, Z, aa, cB, aN, cC, cD, aO, cE, cF, cG, cH, cI, cJ, cK int32
	var C, cL, cM, cN, aP, aQ, cO, ab, cP, aR, cQ, cR, D, cS, aS, cT int32
	var cU, cV, cW, cX, E, cY, cZ, c0, c1, ac, ad, s, aT, c2, c3, c4 int32
	var c5, c6, c7, c8, aU, c9, da, ae, af, db, aV, dc, dd, aW, de, df int32
	var dg, dh, di, dj, dk, F, dl, dm, dn, aX, do, aY, aZ, dp, a0, dq int32
	var a1, G, dr, a2, ds, dt, du, dv, dw, H, dx, dy, dz, dA, ag, ah int32
	var t, a3, dB, dC, dD, dE, dF, dG, dH, a4, dI, dJ, ai, aj, dK, a5 int32
	var dL, dM, a6, dN, dO, dP, dQ, dR, dS, dT, I, dU, dV, dW, a7, dX int32
	var a8, dY, a9, J, e, dZ, u, d0, ak, d1, d2, ba, K, d3, al, bb int32
	var d4, d5, am, bc, d6, d7, an, bd, d8, d9, be, L, ea, ao, j, ap int32
	var bf, eb, ec, bg, aq, ar, as, ed, bh, ee, ef, eg, eh, ei, N, ej int32
	var ek, el, em, at, au, O, bi, en, eo, ep, eq, er, es, et, bj, eu int32
	var ev, av, aw, ew, bk, ex, ey, ez, eA, eB, eC, eD, eE, eF, P, eG int32
	var eH, eI, eJ, bl, bm, bn, eK, bo, eL, eM, eN, k, l, n, o, eO int32
	var eP, eQ, eR, eS, eT, v, eU, eV, eW int32
	_, _ = ex, eL
	Q = 0
	bp = m.G1
	if bp == 2 {
		goto k
	}
	R = l0
	c = l1
	f = l2
	ax = Q
	ay = Q
l:
	bz = m.G1
	if bz == 2 {
		goto m
	}
	g = Q
n:
	bG = m.G1
	if bG == 0 {
		goto o
	}
	w = R
	d = ax
	S = ay
p:
	bJ = m.G1
	aB = 0
	if base.B2i32(bJ == aB)|base.B2i32(g == aB) != 0 {
		goto q
	}
	aI = w
r:
	cg = m.G1
	if cg == 0 {
		goto s
	}
	z = aI
	h = S
t:
	ch = m.G1
	if ch == 0 {
		goto u
	}
	A = z
v:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	ab = A
x:
	cP = m.G1
	if cP == 0 {
		aZ = ab
		goto y
	}
	aR = ab
z:
	cQ = m.G1
	if cQ == 0 {
		goto A
	}
	D = aR
B:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 2) != 0 {
		goto C
	}
	aY = D
D:
	aZ = aY
y:
	dp = m.G1
	if dp == 0 {
		goto E
	}
	G = aZ
F:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	a8 = G
H:
	dY = m.G1
	if dY == 0 {
		goto I
	}
	J = a8
	e = c
J:
	dZ = m.G1
	if dZ == 0 {
		goto K
	}
	aq = J
	ar = e
	as = h
L:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(g == 4) != 0 {
		goto M
	}
N:
	bl = aq
	bm = ar
	bn = as
O:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(g == 5) != 0 {
		goto P
	}
Q:
	eN = m.G1
	if eN == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 20
	bt = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+16))
	by = *(*int32)(unsafe.Add(a, uint32(p)+4))
	R = bu
	c = by
	f = bv
	ax = bw
	ay = bx
	goto l
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = o
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 20
	m.StepsLeft = b
	return 0
m:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	g = bF
	goto n
o:
	bH = m.G0
	i = bH - 80
	m.G0 = i
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = bI
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = R
	if az != 0 {
		goto S
	}
	aA = 25294426
T:
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = aA
	w = i - -64
	d = i
	S = az
	goto p
S:
	aA = 25256389
	goto T
q:
	aC = 0
	bK = m.G1
	if bK == 2 {
		goto U
	}
	T = f
	U = 25384749
	q = w
	aD = aC
V:
	bT = m.G1
	if bT == 2 {
		goto W
	}
	aE = aC
X:
	b0 = m.G1
	if b0 == 0 {
		goto Y
	}
	W = aD
Z:
	b2 = m.G1
	aF = 0
	if base.B2i32(b2 == aF)|base.B2i32(aE == aF) != 0 {
		goto aa
	}
	aG = q
ab:
	b5 = m.G1
	if b5 == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cf = m.G1
	if cf == 1 {
		k = w
		l = c
		n = S
		o = 0
		goto a
	}
	aI = aH
	goto r
U:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 16
	bO = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(x)+12))
	T = bP
	U = bQ
	q = bR
	aD = bS
	goto V
ad:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(y))) = T
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = W
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	aH = 0
	goto c
W:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	aE = bZ
	goto X
Y:
	b1 = m.G0
	V = b1 - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = q
	W = V
	goto Z
aa:
	m.StepsLeft = b - 1
	b3 = Fn12443(m, T, U, q)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto ad
	}
	aG = b3
	goto ab
ac:
	m.G0 = W + 16
	aH = aG
	goto c
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = aJ
	h = base.B2i32(aJ == 0)
	goto t
u:
	if h != 0 {
		aR = z
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = z
	A = d + 48
	goto v
w:
	aK = 0
	cj = m.G1
	if cj == 2 {
		goto ae
	}
	X = f
	Y = 25208084
	r = A
	aL = aK
af:
	cs = m.G1
	if cs == 2 {
		goto ag
	}
	aM = aK
ah:
	cz = m.G1
	if cz == 0 {
		goto ai
	}
	aa = aL
aj:
	cB = m.G1
	aN = 0
	if base.B2i32(cB == aN)|base.B2i32(aM == aN) != 0 {
		goto ak
	}
	aO = r
al:
	cE = m.G1
	if cE == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aQ = 1
	cO = m.G1
	if cO == aQ {
		k = A
		l = c
		n = h
		o = aQ
		goto a
	}
	ab = aP
	goto x
ae:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 16
	cn = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	cp = *(*int32)(unsafe.Add(a, uint32(B)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(B)+12))
	X = co
	Y = cp
	r = cq
	aL = cr
	goto af
an:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(C))) = X
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aa
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 16
	aP = 0
	goto d
ag:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aM = cy
	goto ah
ai:
	cA = m.G0
	Z = cA - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = r
	aa = Z
	goto aj
ak:
	m.StepsLeft = b - 1
	cC = Fn12443(m, X, Y, r)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto an
	}
	aO = cC
	goto al
am:
	m.G0 = aa + 16
	aP = aO
	goto d
A:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cR
	D = d + 32
	goto B
C:
	aS = 0
	cT = m.G1
	if cT == 2 {
		goto ao
	}
	ac = f
	ad = 25224507
	s = D
	aT = aS
ap:
	c2 = m.G1
	if c2 == 2 {
		goto aq
	}
	aU = aS
ar:
	c9 = m.G1
	if c9 == 0 {
		goto as
	}
	af = aT
at:
	db = m.G1
	aV = 0
	if base.B2i32(db == aV)|base.B2i32(aU == aV) != 0 {
		goto au
	}
	aW = s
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
		k = D
		l = c
		n = h
		o = 2
		goto a
	}
	aY = aX
	goto D
ao:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 16
	cX = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(E)))
	cZ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ac = cY
	ad = cZ
	s = c0
	aT = c1
	goto ap
ax:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = 0
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ac
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = af
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 16
	aX = 0
	goto e
aq:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	aU = c8
	goto ar
as:
	da = m.G0
	ae = da - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = s
	af = ae
	goto at
au:
	m.StepsLeft = b - 1
	dc = Fn12443(m, ac, ad, s)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		goto ax
	}
	aW = dc
	goto av
aw:
	m.G0 = af + 16
	aX = aW
	goto e
E:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = dq
	if a0 != 0 {
		goto ay
	}
	a1 = 25404512
az:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a1
	G = d + 16
	goto F
ay:
	a1 = a0
	goto az
G:
	a2 = 0
	ds = m.G1
	if ds == 2 {
		goto aA
	}
	ag = f
	ah = 25173079
	t = G
	a3 = a2
aB:
	dB = m.G1
	if dB == 2 {
		goto aC
	}
	a4 = a2
aD:
	dI = m.G1
	if dI == 0 {
		goto aE
	}
	aj = a3
aF:
	dK = m.G1
	a5 = 0
	if base.B2i32(dK == a5)|base.B2i32(a4 == a5) != 0 {
		goto aG
	}
	a6 = t
aH:
	dN = m.G1
	if dN == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dX = m.G1
	if dX == 1 {
		k = G
		l = c
		n = h
		o = 3
		goto a
	}
	a8 = a7
	goto H
aA:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 16
	dw = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(H)))
	dy = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ag = dx
	ah = dy
	t = dz
	a3 = dA
	goto aB
aJ:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ag
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aj
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 16
	a7 = 0
	goto f
aC:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	a4 = dH
	goto aD
aE:
	dJ = m.G0
	ai = dJ - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = t
	aj = ai
	goto aF
aG:
	m.StepsLeft = b - 1
	dL = Fn12443(m, ag, ah, t)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		goto aJ
	}
	a6 = dL
	goto aH
aI:
	m.G0 = aj + 16
	a7 = a6
	goto f
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = base.B2i32(a9 == 2)
	e = a9
	goto J
K:
	if J != 0 {
		bl = J
		bm = e
		bn = h
		goto O
	}
	u = 0
	d0 = m.G0
	ak = d0 - 16
	if e == u {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if d1&31 != 20 {
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	j = d2
g:
	ap = j + 16
	bf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if eb&32 != 0 {
		goto aK
	}
	bg = ap
aL:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	aq = ap
	ar = j
	as = bf
	goto L
b:
	if 44799 < uint32(e) {
		goto aM
	}
	ba = 8
aN:
	K = int32(uint32(e) >> (uint(ba) % 32))
	if K == 0 {
		ao = u
		goto h
	}
	d3 = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(d3) <= uint32(K) {
		ao = u
		goto h
	}
	al = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = al
	bb = al + 20
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(al+16))))
	if d4&1 == 0 {
		goto aO
	}
	am = bb
aP:
	bc = int32(uint32(K) >> 9)
	d6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if uint32(d6) <= uint32(bc) {
		L = u
		goto i
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(am+4)))
	an = *(*int32)(unsafe.Add(a, uint32(d7+bc<<2)))
	if an == 0 {
		L = u
		goto i
	}
	bd = an + 20
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(an+16))))
	if d8&1 == 0 {
		goto aQ
	}
	be = bd
aR:
	L = be + K&511<<3 + 8
i:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ak + 12
	if L == 0 {
		goto aS
	}
	ea = *(*int32)(unsafe.Add(a, uint32(L+4)))
	ao = ea
h:
	j = ao
	goto g
aM:
	ba = 12
	goto aN
aO:
	d5 = *(*int32)(unsafe.Add(a, uint32(bb)))
	am = d5
	goto aP
aQ:
	d9 = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = d9
	goto aR
aS:
	j = 0
	goto g
aK:
	ec = *(*int32)(unsafe.Add(a, uint32(ap)))
	bg = ec
	goto aL
M:
	bh = 0
	ee = m.G1
	if ee == 2 {
		goto aT
	}
	at = f
	au = 25352902
	O = d
	bi = bh
aU:
	en = m.G1
	if en == 2 {
		goto aV
	}
	bj = bh
aW:
	eu = m.G1
	if eu == 0 {
		goto aX
	}
	aw = bi
aY:
	ew = m.G1
	bk = 0
	if base.B2i32(ew == bk)|base.B2i32(bj == bk) != 0 {
		goto aZ
	}
a0:
	ez = m.G1
	if ez == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eJ = m.G1
	if eJ == 1 {
		k = aq
		l = ar
		n = as
		o = 4
		goto a
	}
	goto N
aT:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(N)))
	ek = *(*int32)(unsafe.Add(a, uint32(N)+4))
	el = *(*int32)(unsafe.Add(a, uint32(N)+8))
	em = *(*int32)(unsafe.Add(a, uint32(N)+12))
	at = ej
	au = ek
	O = el
	bi = em
	goto aU
a2:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = 0
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(P))) = at
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aw
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 16
	goto j
aV:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 4
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	bj = et
	goto aW
aX:
	ev = m.G0
	av = ev - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = O
	aw = av
	goto aY
aZ:
	m.StepsLeft = b - 1
	ex = Fn12443(m, at, au, O)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		goto a2
	}
	goto a0
a1:
	m.G0 = aw + 16
	goto j
P:
	bo = 1
	m.StepsLeft = b - 1
	eL = Fn12683(m, 25403749, 2, bo, f)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == bo {
		k = bl
		l = bm
		n = bn
		o = 5
		goto a
	}
	goto Q
R:
	m.G0 = d + 80
	m.StepsLeft = b
	return 0
}
func Fn1123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if D == 25647144 {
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
	Fn5122(m, j, 25647144)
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
	X = 806
	Y = E
	Z = 807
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
	m.StepsLeft = b - 1
	aw = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aw
	ab = aw
	ac = aa
	goto T
U:
	m.StepsLeft = b - 1
	bE = Fn5299(m, ab, X, Y, Z, G)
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
	Fn5123(m, p, 25217327)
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
	bW = *(*int32)(unsafe.Add(a, _consts[14]))
	C = bW
	goto D
E:
	aB = 0
	bY = m.G1
	if bY == 2 {
		goto Y
	}
	K = 28483940
	L = 25229212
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
	cg = Fn12725(m, L)
	a = m.M
	b = m.StepsLeft
	O = cg
	goto af
ag:
	m.StepsLeft = b - 1
	ci = Fn9994(m, L, O)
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
	cM = Fn10759(m, Q, ai, aj, aJ, aj)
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
	Fn5082(m, ak, 25245291, 0)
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
func Fn1279(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aT, aU, aV, aW, aX, f, aY, aZ, a0, a1, a2, a3, a4, d, c int32
	var am, an, ao, k, l, a5, a6, a7, a8, a9, ba, bb, g, bc, bd, ap int32
	var O, e, be, P, bf, aq, A, v, bg, ar, bh, as, Q, bi, bj, bk int32
	var bl, bm, R, bn, bo, bp, S, T, U, bq, br, bs, bt, bu, bv, bw int32
	var V, bx, at, by, bz, W, bA, bB, au, bC, n, bD, av, aw, bE, bF int32
	var bG, bH, bI, bJ, X, bK, bL, bM, ax, bN, B, bO, C, bP, w, bQ int32
	var bR, ay, bS, D, bT, bU, az, E, Y, bV, bW, F, bX, bY, bZ, aA int32
	var b0, Z, aa, ab, b1, b2, x, b3, aB, b4, b5, b6, b7, b8, ac, b9 int32
	var ca, cb, G, ad, aC, cc, cd, ce, cf, cg, ch, ci, aD, cj, ck, ae int32
	var cl, aE, cm, cn, aF, co, cp, cq, cr, cs, ct, cu, af, cv, cw, cx int32
	var aG, cy, H, cz, cA, aH, cB, I, y, J, K, cC, cD, ag, cE, cF int32
	var cG, cH, cI, ah, cJ, cK, cL, z, aI, aJ, cM, cN, cO, cP, cQ, cR int32
	var cS, aK, cT, aL, cU, L, N, cV, aM, ai, cW, cX, h, cY, aj, aN int32
	var cZ, aO, aP, c0, c1, c2, c3, c4, c5, ak, c6, c7, c8, aQ, c9, aR int32
	var aS, al, da, db, dc, dd, de, o, p, q, r, s, t, u, df, dg int32
	var dh, di, dj, dk, i, dl, dm, dn int32
	_ = dc
	j = 0
	aT = m.G1
	if aT == 2 {
		goto g
	}
	d = l0
	c = l1
	am = j
	an = j
	ao = j
	k = j
	l = j
h:
	a5 = m.G1
	if a5 == 2 {
		goto i
	}
	g = j
j:
	bc = m.G1
	if bc == 0 {
		goto k
	}
	O = am
	e = ao
l:
	be = m.G1
	if be == 0 {
		goto m
	}
	A = O
	v = an
n:
	bg = m.G1
	if v != 0 {
		goto o
	}
	ar = 1
p:
	if ar != 0 {
		goto q
	}
	C = A
r:
	bP = m.G1
	if bP != 0 {
		goto s
	}
	w = e + 12
t:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	D = C
v:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	az = D
x:
	E = az
	Y = w
y:
	bV = m.G1
	if bV == 0 {
		goto z
	}
	F = d
A:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(g == 2) != 0 {
		goto B
	}
	aA = F
C:
	b0 = m.G1
	if b0 == 0 {
		goto b
	}
	Z = aA
	aa = E
	ab = Y
D:
	b1 = m.G1
	if b1 == 0 {
		goto E
	}
	x = Z
F:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	H = aa
H:
	cz = m.G1
	if cz == 0 {
		goto I
	}
	I = c
	y = ab
	J = k
	K = l
J:
	cC = m.G1
	if cC|K != 0 {
		goto K
	}
	aS = 1
	al = y<<(uint(aS)%32) | aS
L:
	da = m.G1
	if da == 0 {
		goto M
	}
N:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(g == 5) != 0 {
		goto O
	}
b:
	de = m.G1
	if de == 0 {
		goto P
	}
Q:
	m.StepsLeft = b
	return
g:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 28
	aX = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = aY
	c = a4
	am = aZ
	an = a0
	ao = a1
	k = a2
	l = a3
	goto h
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = u
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = t
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 28
	m.StepsLeft = b
	return
i:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	g = bb
	goto j
k:
	bd = m.G0
	ap = bd - 16
	m.G0 = ap
	O = base.B2i32(c == 0)
	e = ap
	goto l
m:
	if O != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+164))
	if P == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	switch int32(uint32(bf)>>8)&127 - 59 {
	case 0, 1, 2, 3, 4, 9, 42, 50, 51, 52:
		aq = 1
		goto R
	default:
	}
	aq = 0
R:
	if aq == 0 {
		goto b
	}
	A = P
	v = base.B2i32(P != 1)
	goto n
o:
	ar = bg
	goto p
q:
	bh = m.G1
	as = 0
	if base.B2i32(bh == as)|base.B2i32(g == as) != 0 {
		goto S
	}
	B = A
T:
	bO = m.G1
	if bO == 0 {
		goto U
	}
	C = B
	goto r
S:
	Q = 0
	bi = m.G1
	if bi == 2 {
		goto V
	}
	S = 25741788
	T = Q
	U = Q
W:
	bq = m.G1
	if bq == 2 {
		goto X
	}
	V = Q
Y:
	bx = m.G1
	at = 0
	if base.B2i32(bx == at)|base.B2i32(V == at) != 0 {
		goto Z
	}
	W = U
aa:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(V == 1) != 0 {
		goto ab
	}
	n = T
ac:
	bD = m.G1
	if bD == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bN = m.G1
	if bN == 1 {
		o = d
		p = c
		q = A
		r = v
		s = k
		t = l
		u = 0
		goto a
	}
	B = ax
	goto T
V:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 12
	bm = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(R)))
	bo = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = bn
	T = bp
	U = bo
	goto W
d:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aw
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(X))) = S
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = av
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 12
	ax = 0
	goto c
X:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	V = bw
	goto Y
Z:
	m.StepsLeft = b - 1
	by = Fn5821(m, 48)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		av = U
		aw = 0
		goto d
	}
	W = by
	goto aa
ab:
	m.StepsLeft = b - 1
	bB = Fn5821(m, 24)
	a = m.M
	b = m.StepsLeft
	au = 1
	bC = m.G1
	if bC == au {
		av = W
		aw = au
		goto d
	}
	n = bB
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = W
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(n))) = 770
	ax = n
	goto c
U:
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = B
	E = B
	Y = v
	goto y
s:
	w = v
	goto t
u:
	m.StepsLeft = b - 1
	bR = Fn9431(m, C, c, w)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bS = m.G1
	if bS == ay {
		o = d
		p = c
		q = C
		r = w
		s = k
		t = l
		u = ay
		goto a
	}
	D = bR
	goto v
w:
	if D != 0 {
		Z = d
		aa = D
		ab = w
		goto D
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+164))
	az = bU
	goto x
z:
	bW = *(*int32)(unsafe.Add(a, uint32(d)+144))
	F = bW
	goto A
B:
	m.StepsLeft = b - 1
	bY = Fn9434(m, E, c, F)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		o = F
		p = c
		q = E
		r = Y
		s = k
		t = l
		u = 2
		goto a
	}
	aA = bY
	goto C
E:
	b2 = *(*int32)(unsafe.Add(a, uint32(Z)+256))
	x = b2
	goto F
G:
	aB = 0
	b4 = m.G1
	if b4 == 2 {
		goto ae
	}
	G = 25289484
	ad = 75
	aC = aB
af:
	cc = m.G1
	if cc == 2 {
		goto ag
	}
	aD = aB
ah:
	cj = m.G1
	if cj == 0 {
		goto ai
	}
	ae = aC
aj:
	cl = m.G1
	aE = 0
	if base.B2i32(cl == aE)|base.B2i32(aD == aE) != 0 {
		goto ak
	}
	aF = G
al:
	co = m.G1
	if co == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cy = m.G1
	if cy == 1 {
		o = x
		p = c
		q = aa
		r = ab
		s = k
		t = l
		u = 3
		goto a
	}
	H = aG
	goto H
ae:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 12
	b8 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ca = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	G = b9
	ad = ca
	aC = cb
	goto af
an:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(af))) = G
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ae
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 12
	aG = 0
	goto e
ag:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	aD = ci
	goto ah
ai:
	ck = *(*int32)(unsafe.Add(a, _consts[5]))
	ae = ck
	goto aj
ak:
	m.StepsLeft = b - 1
	cm = Fn9552(m, ae, G, ad, 2)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		goto an
	}
	aF = cm
	goto al
am:
	aG = aF
	goto e
I:
	cA = *(*int32)(unsafe.Add(a, _consts[15]))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	I = cB>>14 | 1
	y = aH
	J = cA
	K = base.B2i32(aH+1073741824 < 0)
	goto J
K:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(g == 4) != 0 {
		goto ao
	}
	aR = y
ap:
	al = aR
	goto L
ao:
	ag = 0
	cE = m.G1
	if cE == 2 {
		goto aq
	}
	z = y
	aI = ag
	aJ = ag
ar:
	cM = m.G1
	if cM == 2 {
		goto as
	}
	aK = ag
at:
	cT = m.G1
	if cT == 0 {
		goto au
	}
	L = aI
	N = aJ
av:
	cV = m.G1
	aM = 0
	if base.B2i32(cV == aM)|base.B2i32(aK == aM) != 0 {
		goto aw
	}
	h = L
ax:
	cY = m.G1
	if cY == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c9 = m.G1
	if c9 == 1 {
		o = x
		p = I
		q = H
		r = y
		s = J
		t = K
		u = 4
		goto a
	}
	aR = aQ
	goto ap
aq:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 12
	cI = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	cK = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	z = cJ
	aI = cK
	aJ = cL
	goto ar
az:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = 0
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = z
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = N
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 12
	aQ = 0
	goto f
as:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aK = cS
	goto at
au:
	aL = z >> 31
	cU = *(*int32)(unsafe.Add(a, _consts[16]))
	L = cU
	N = aL ^ z - aL
	goto av
aw:
	ai = 1
	m.StepsLeft = b - 1
	cW = Fn4220(m, L, ai, ai)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == ai {
		goto az
	}
	h = cW
	goto ax
ay:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if aj&16384 != 0 {
		goto aA
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = N
	aO = aj
	aP = 1
aB:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = aP
	if z < 0 {
		goto aC
	}
aD:
	aQ = h
	goto f
aA:
	aN = aj&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	aO = aN
	aP = N
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(h))) = aO & -8193
	goto aD
M:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	goto N
O:
	m.StepsLeft = b - 1
	dc = Fn10882(m, x, J, 3, e)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		o = x
		p = I
		q = H
		r = al
		s = J
		t = K
		u = 5
		goto a
	}
	goto b
P:
	m.G0 = e + 16
	goto Q
}
func Fn1371(m *base.Module, l0 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, bf, bg, bh, bi, bj, f, bk, bl, bm, bn, bo, bp, bq, b, at int32
	var au, av, aw, Q, R, br, bs, bt, bu, bv, bw, bx, g, by, bz, ax int32
	var ay, bA, t, d, A, h, bB, bC, bD, az, bE, aA, j, S, B, bF int32
	var aB, T, bG, bH, bI, bJ, bK, U, bL, bM, bN, u, aC, aD, bO, bP int32
	var bQ, bR, bS, bT, bU, aE, bV, bW, bX, bY, C, V, W, bZ, aF, b0 int32
	var b1, aG, b2, b3, b4, b5, b6, b7, b8, X, b9, ca, cb, aH, cc, D int32
	var cd, E, ce, Y, cf, Z, cg, ch, ci, cj, ck, aa, cl, cm, cn, k int32
	var aI, aJ, co, cp, cq, cr, cs, ct, cu, aK, cv, cw, aL, v, ab, cx int32
	var aM, aN, cy, ac, ad, cz, aO, cA, cB, ae, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, af, cK, cL, cM, aP, aQ, cN, F, cO, cP, G, H, cQ, aR int32
	var cR, cS, ag, cT, aS, aT, I, J, cU, cV, cW, w, x, cX, aU, cY int32
	var cZ, c0, c1, c2, K, c3, c4, c5, c6, L, ah, ai, aV, c7, c8, c9 int32
	var da, db, dc, dd, aW, de, df, aj, dg, aX, dh, di, aY, dj, dk, dl int32
	var dm, dn, do, dp, N, dq, dr, ds, aZ, dt, O, du, ak, dv, dw, dx int32
	var dy, dz, al, dA, dB, dC, l, a0, a1, dD, dE, dF, dG, dH, dI, dJ int32
	var a2, dK, dL, a3, y, am, dM, a4, a5, dN, an, ao, dO, a6, dP, dQ int32
	var ap, dR, dS, dT, dU, dV, dW, dX, dY, aq, dZ, d0, d1, a7, d2, ar int32
	var d3, d4, as, d5, a8, d6, d7, d8, z, P, a9, ba, d9, bb, bc, ea int32
	var bd, n, o, p, q, r, s, eb, ec, ed, ee, ef, eg, i, eh, ei int32
	var ej, be int32
	_ = d6
	e = 0
	bf = m.G1
	if bf == 2 {
		goto h
	}
	b = l0
	at = e
	au = e
	av = e
	aw = e
	Q = e
	R = e
i:
	br = m.G1
	if br == 2 {
		goto j
	}
	g = e
k:
	by = m.G1
	if by == 0 {
		goto l
	}
	t = at
	d = au
	A = av
	h = aw
m:
	bB = m.G1
	if bB == 0 {
		goto n
	}
	j = A
	S = Q
	B = R
o:
	bF = m.G1
	aB = 0
	if base.B2i32(bF == aB)|base.B2i32(g == aB) != 0 {
		goto p
	}
	D = t
q:
	cd = m.G1
	if cd == 0 {
		goto r
	}
	Y = S
s:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	F = Y
u:
	cO = m.G1
	if cO == 0 {
		goto v
	}
	G = D
	H = B
w:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	ag = G
y:
	cT = m.G1
	if cT == 0 {
		goto z
	}
A:
	aS = ag
	aT = j
	I = F
	J = H
B:
	cU = m.G1
	if cU == 0 {
		goto C
	}
	w = aS
	x = aT
D:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	O = d
F:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
	ar = w
H:
	d3 = m.G1
	if d3 == 0 {
		goto I
	}
	as = x
J:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 5) != 0 {
		goto K
	}
L:
	d8 = m.G1
	if d8 == 0 {
		goto M
	}
N:
	m.StepsLeft = c
	return
h:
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
	b = bk
	at = bq
	au = bl
	av = bm
	aw = bn
	Q = bo
	R = bp
	goto i
a:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = s
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = r
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 28
	m.StepsLeft = c
	return
j:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	g = bx
	goto k
l:
	bz = m.G0
	ax = bz - 32
	m.G0 = ax
	ay = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+48))
	t = ay
	d = bA
	A = base.B2i32(ay == 0)
	h = ax
	goto m
n:
	if A != 0 {
		aS = t
		aT = A
		I = Q
		J = R
		goto B
	}
	bC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bD
	az = *(*int32)(unsafe.Add(a, uint32(b)+192))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aA = az + bE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aA
	j = bC
	S = aA
	B = az
	goto o
p:
	T = 0
	bG = m.G1
	if bG == 2 {
		goto O
	}
	u = t
	aC = T
	aD = T
P:
	bO = m.G1
	if bO == 2 {
		goto Q
	}
	aE = T
R:
	bV = m.G1
	if bV == 0 {
		goto S
	}
	C = u
	V = aC
	W = aD
T:
	bZ = m.G1
	aF = 0
	if base.B2i32(bZ == aF)|base.B2i32(aE == aF) != 0 {
		goto U
	}
	aG = C
V:
	b2 = m.G1
	if b2 == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cc = m.G1
	if cc == 1 {
		n = t
		o = d
		p = j
		q = S
		r = B
		s = 0
		goto a
	}
	D = aH
	goto q
O:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(U)))
	bM = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(U)+8))
	u = bL
	aC = bN
	aD = bM
	goto P
X:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(X))) = C
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = V
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	aH = 0
	goto b
Q:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	aE = bU
	goto R
S:
	bW = *(*int32)(unsafe.Add(a, uint32(u+12)))
	bX = *(*int32)(unsafe.Add(a, uint32(u+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(u+4)))
	C = bY
	V = bX
	W = bW
	goto T
U:
	m.StepsLeft = c - 1
	b0 = Fn9546(m, W, V, C)
	a = m.M
	c = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto X
	}
	aG = b0
	goto V
W:
	aH = aG
	goto b
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if E != 0 {
		goto Y
	}
Z:
	Y = E
	goto s
Y:
	ce = *(*int32)(unsafe.Add(a, uint32(E+12)))
	m.StepsLeft = c - 1
	Fn5749(m, ce)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn5749(m, E)
	a = m.M
	c = m.StepsLeft
	goto Z
t:
	Z = 0
	cg = m.G1
	if cg == 2 {
		goto aa
	}
	k = 321
	aI = Z
	aJ = Z
ab:
	co = m.G1
	if co == 2 {
		goto ac
	}
	aK = Z
ad:
	cv = m.G1
	if cv == 0 {
		goto ae
	}
	v = aI
	ab = aJ
af:
	cx = m.G1
	if cx == 0 {
		goto ag
	}
	ac = k
	ad = ab
ah:
	cz = m.G1
	aO = 0
	if base.B2i32(cz == aO)|base.B2i32(aK == aO) != 0 {
		goto ai
	}
aj:
	cB = m.G1
	if cB == 0 {
		goto ak
	}
	ae = ad
c:
	cC = m.G1
	if cC == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aQ = 1
	cN = m.G1
	if cN == aQ {
		n = D
		o = d
		p = j
		q = Y
		r = B
		s = aQ
		goto a
	}
	F = aP
	goto u
aa:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 12
	ck = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = *(*int32)(unsafe.Add(a, uint32(aa)))
	cm = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	k = cl
	aI = cn
	aJ = cm
	goto ab
am:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = 0
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ac
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = v
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
	aP = 0
	goto d
ac:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aK = cu
	goto ad
ae:
	cw = m.G0
	aL = cw - 16
	m.G0 = aL
	v = aL
	ab = base.B2i32(360 < uint32(k))
	goto af
ag:
	if ab != 0 {
		goto an
	}
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[17]))))
	if aM != 0 {
		ae = aM + 28483371
		goto c
	}
an:
	aN = 28483572
	if k < 128 {
		ae = aN
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	cy = *(*int32)(unsafe.Add(a, _consts[10]))
	ac = cy
	ad = aN
	goto ah
ai:
	m.StepsLeft = c - 1
	Fn5082(m, ac, 25295839, v)
	a = m.M
	c = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto am
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
al:
	cD = *(*int32)(unsafe.Add(a, uint32(ae)))
	m.G0 = v + 16
	aP = cD
	goto d
v:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	G = h + 16
	H = cP
	goto w
x:
	aR = 1
	m.StepsLeft = c - 1
	cR = Fn10882(m, H, F, aR, G)
	a = m.M
	c = m.StepsLeft
	cS = m.G1
	if cS == aR {
		n = G
		o = d
		p = j
		q = F
		r = H
		s = 2
		goto a
	}
	ag = cR
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	goto A
C:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	w = cW - d
	x = cV
	goto D
E:
	aU = 0
	cY = m.G1
	if cY == 2 {
		goto ao
	}
	L = d
	ah = w
	ai = x
	aV = aU
ap:
	c7 = m.G1
	if c7 == 2 {
		goto aq
	}
	aW = aU
ar:
	de = m.G1
	if de == 0 {
		goto as
	}
	aj = aV
at:
	dg = m.G1
	aX = 0
	if base.B2i32(dg == aX)|base.B2i32(aW == aX) != 0 {
		goto au
	}
	aY = L
av:
	dj = m.G1
	if dj == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dt = m.G1
	if dt == 1 {
		n = w
		o = d
		p = x
		q = I
		r = J
		s = 3
		goto a
	}
	O = aZ
	goto F
ao:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 16
	c2 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	c4 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = c3
	ah = c4
	ai = c5
	aV = c6
	goto ap
ax:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aj
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	aZ = 0
	goto e
aq:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	aW = dd
	goto ar
as:
	df = *(*int32)(unsafe.Add(a, _consts[5]))
	aj = df
	goto at
au:
	m.StepsLeft = c - 1
	dh = Fn9521(m, aj, L, ah, ai)
	a = m.M
	c = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto ax
	}
	aY = dh
	goto av
aw:
	aZ = aY
	goto e
G:
	ak = 0
	dv = m.G1
	if dv == 2 {
		goto ay
	}
	l = 357
	a0 = ak
	a1 = ak
az:
	dD = m.G1
	if dD == 2 {
		goto aA
	}
	a2 = ak
aB:
	dK = m.G1
	if dK == 0 {
		goto aC
	}
	y = a0
	am = a1
aD:
	dM = m.G1
	if dM == 0 {
		goto aE
	}
	an = l
	ao = am
aF:
	dO = m.G1
	a6 = 0
	if base.B2i32(dO == a6)|base.B2i32(a2 == a6) != 0 {
		goto aG
	}
aH:
	dQ = m.G1
	if dQ == 0 {
		goto aI
	}
	ap = ao
f:
	dR = m.G1
	if dR == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d2 = m.G1
	if d2 == 1 {
		n = w
		o = O
		p = x
		q = I
		r = J
		s = 4
		goto a
	}
	ar = a7
	goto H
ay:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 12
	dz = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(al)))
	dB = *(*int32)(unsafe.Add(a, uint32(al)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(al)+8))
	l = dA
	a0 = dC
	a1 = dB
	goto az
aK:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = an
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = y
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 12
	a7 = 0
	goto g
aA:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	a2 = dJ
	goto aB
aC:
	dL = m.G0
	a3 = dL - 16
	m.G0 = a3
	y = a3
	am = base.B2i32(360 < uint32(l))
	goto aD
aE:
	if am != 0 {
		goto aL
	}
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[17]))))
	if a4 != 0 {
		ap = a4 + 28483371
		goto f
	}
aL:
	a5 = 28483572
	if l < 128 {
		ap = a5
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	dN = *(*int32)(unsafe.Add(a, _consts[10]))
	an = dN
	ao = a5
	goto aF
aG:
	m.StepsLeft = c - 1
	Fn5082(m, an, 25295839, y)
	a = m.M
	c = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		goto aK
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	dS = *(*int32)(unsafe.Add(a, uint32(ap)))
	m.G0 = y + 16
	a7 = dS
	goto g
I:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(h))) = O
	as = d4
	goto J
K:
	a8 = 1
	m.StepsLeft = c - 1
	d6 = Fn10882(m, as, ar, a8, h)
	a = m.M
	c = m.StepsLeft
	d7 = m.G1
	if d7 == a8 {
		n = ar
		o = O
		p = as
		q = I
		r = J
		s = 5
		goto a
	}
	goto L
M:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = 8
	be = 12
	ba = *(*int32)(unsafe.Add(a, uint32(z+be)))
	*(*int32)(unsafe.Add(a, uint32(P+a9))) = ba
	*(*int32)(unsafe.Add(a, uint32(P))) = ba
	d9 = *(*int32)(unsafe.Add(a, uint32(z+16)))
	bb = *(*int32)(unsafe.Add(a, uint32(z+a9)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(z+20))))
	*(*int32)(unsafe.Add(a, uint32(P+be))) = d9 + (bb + bc)
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(z+21))))
	*(*int32)(unsafe.Add(a, uint32(P+4))) = bb - (bc + int32(uint32(ea)>>5)&1) - 2
	bd = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bd
	m.G0 = h + 32
	goto N
}
func Fn1845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var J, a9, ba, bb, bc, bd, r, be, bf, bg, bh, e, o, aq, ar, bi int32
	var bj, bk, bl, bm, bn, bo, f, bp, bq, as, b, at, s, br, bs, bt int32
	var K, L, au, t, u, d, bu, av, N, bv, bw, bx, by, bz, aw, bA int32
	var bB, v, ax, bC, bD, bE, bF, bG, bH, bI, ay, bJ, az, g, aA, bK int32
	var bL, bM, aB, bN, bO, O, bP, aC, bQ, bR, bS, bT, bU, bV, bW, aD int32
	var bX, bY, bZ, aE, b0, P, b1, b2, Q, b3, b4, b5, b6, b7, aF, b8 int32
	var b9, aG, R, ca, cb, cc, cd, ce, cf, cg, aH, ch, ci, S, cj, aI int32
	var ck, cl, w, cm, aJ, cn, co, T, U, cp, cq, cr, cs, ct, cu, aK int32
	var cv, cw, cx, aL, aM, cy, V, cz, aN, x, p, cA, cB, cC, cD, cE int32
	var cF, y, cG, cH, cI, cJ, z, W, X, Y, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, aO, aP, aQ, cS, cT, aR, cU, cV, cW, cX, cY, cZ, c0, A int32
	var c1, c2, c3, aS, c4, B, c5, c6, c7, aT, C, D, c8, Z, c9, da int32
	var db, dc, dd, h, de, df, dg, dh, di, dj, aa, ab, ac, E, aU, aV int32
	var dk, dl, dm, dn, do, dp, dq, aW, dr, ds, ad, aX, ae, af, dt, aY int32
	var du, dv, aZ, dw, dx, dy, dz, dA, dB, dC, i, dD, dE, dF, a0, dG int32
	var ag, dH, q, F, G, dI, a1, dJ, dK, dL, dM, dN, ah, dO, dP, dQ int32
	var H, ai, aj, dR, dS, dT, dU, dV, dW, dX, ak, dY, a2, dZ, d0, al int32
	var d1, a3, d2, d3, a4, a5, d4, d5, d6, d7, d8, d9, am, ea, eb, ec int32
	var ed, ee, an, a6, a7, ef, eg, ao, eh, ei, ej, j, k, l, n, ek int32
	var el, em, en, eo, ep, I, eq, er, es int32
	var a8, ap int64
	J = 0
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	e = l0
	o = l1
	aq = l2
	ar = J
j:
	bi = m.G1
	if bi == 2 {
		goto k
	}
	f = J
l:
	bp = m.G1
	if bp == 0 {
		goto m
	}
	b = aq
	at = J
	s = ar
n:
	br = m.G1
	if br == 0 {
		goto o
	}
	t = e
	u = o
	d = s
p:
	bu = m.G1
	av = 0
	if base.B2i32(bu == av)|base.B2i32(f == av) != 0 {
		goto q
	}
	P = t
r:
	b1 = m.G1
	if b1 == 0 {
		goto s
	}
t:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	V = P
v:
	cz = m.G1
	if cz == 0 {
		goto w
	}
	x = V
	p = u
x:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	B = x
z:
	c5 = m.G1
	if c5 == 0 {
		goto A
	}
	C = B
	D = p
B:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	ag = C
D:
	dH = m.G1
	if dH == 0 {
		goto E
	}
	q = ag
	F = D
	G = d
b:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	ee = m.G1
	if ee == 0 {
		goto H
	}
	an = q
	a6 = F
	a7 = G
I:
	ef = m.G1
	if ef == 0 {
		goto J
	}
	ao = a6
K:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	ej = m.G1
	if ej == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 16
	bd = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+12))
	e = be
	o = bf
	aq = bg
	ar = bh
	goto j
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = n
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(I))) = j
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = l
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 16
	m.StepsLeft = c
	return 0
k:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	f = bo
	goto l
m:
	bq = m.G0
	as = bq - 96
	m.G0 = as
	b = as
	at = 1
	s = base.B2i32(e <= 0)
	goto n
o:
	if s != 0 {
		q = e
		F = o
		G = s
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bs
	if e != 1 {
		goto O
	}
	K = 2
	L = at
P:
	au = base.B2i32(L == 0)
	if L == 0 {
		q = e
		F = au
		G = K
		goto b
	}
	t = b + 12
	u = au
	d = K
	goto p
O:
	bt = *(*int32)(unsafe.Add(a, uint32(o)+4))
	K = bt
	L = base.B2i32(e == 2)
	goto P
q:
	N = 0
	bv = m.G1
	if bv == 2 {
		goto Q
	}
	v = t
	ax = N
R:
	bC = m.G1
	if bC == 2 {
		goto S
	}
	ay = N
T:
	bJ = m.G1
	if bJ == 0 {
		goto U
	}
	g = ax
	aA = N
V:
	bK = m.G1
	if bK == 0 {
		goto W
	}
X:
	bM = m.G1
	aB = 0
	if base.B2i32(bM == aB)|base.B2i32(ay == aB) != 0 {
		goto Y
	}
	O = g
Z:
	bP = m.G1
	if bP == 0 {
		goto aa
	}
ab:
	aC = O
ac:
	bQ = m.G1
	if bQ == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b0 = m.G1
	if b0 == 1 {
		j = t
		k = u
		l = d
		n = 0
		goto a
	}
	P = aE
	goto r
Q:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 8
	bz = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(aw)))
	bB = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	v = bA
	ax = bB
	goto R
ae:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = v
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = g
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 8
	aE = 0
	goto c
S:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	ay = bI
	goto T
U:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	g = az
	aA = base.B2i32(az == 0)
	goto V
W:
	if aA != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)))
	if bL&31 == 5 {
		aC = g
		goto ac
	}
d:
	goto X
Y:
	m.StepsLeft = c - 1
	bN = Fn7668(m, g, 5, 25250751, 3377)
	a = m.M
	c = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto ae
	}
	O = bN
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(v))) = O
	goto ab
ad:
	aE = aC
	goto c
s:
	a8 = 8589934592
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a8
	goto t
u:
	Q = 0
	b3 = m.G1
	if b3 == 2 {
		goto af
	}
	aG = Q
	R = Q
ag:
	ca = m.G1
	if ca == 2 {
		goto ah
	}
	aH = Q
ai:
	ch = m.G1
	if ch == 0 {
		goto aj
	}
	S = aG
ak:
	cj = m.G1
	aI = 0
	if base.B2i32(cj == aI)|base.B2i32(aH == aI) != 0 {
		goto al
	}
	w = R
am:
	cm = m.G1
	if cm == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aM = 1
	cy = m.G1
	if cy == aM {
		j = P
		k = u
		l = d
		n = aM
		goto a
	}
	V = aL
	goto v
af:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 8
	b7 = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(b7)))
	b8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aG = b8
	R = b9
	goto ag
ao:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = 0
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = S
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = R
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 8
	aL = 0
	goto e
ah:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aH = cg
	goto ai
aj:
	ci = *(*int32)(unsafe.Add(a, _consts[18]))
	S = ci
	goto ak
al:
	m.StepsLeft = c - 1
	ck = Fn5658(m, S, 24, 27869680)
	a = m.M
	c = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto ao
	}
	w = ck
	goto am
an:
	aJ = w + 20
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if cn&1 == 0 {
		goto ap
	}
	T = aJ
aq:
	U = T + 16
	*(*int32)(unsafe.Add(a, uint32(T+20))) = U
	*(*int32)(unsafe.Add(a, uint32(U))) = U
	aL = w
	goto e
ap:
	co = *(*int32)(unsafe.Add(a, uint32(aJ)))
	T = co
	goto aq
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1215
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1216
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 27709736
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = ap
	if d == 2 {
		goto ar
	}
	aN = d >> 1
as:
	x = b + 36
	p = aN
	goto x
ar:
	aN = -1
	goto as
y:
	cB = m.G1
	if cB == 2 {
		goto at
	}
	z = x
	W = p
	X = 25340475
	Y = 56
au:
	cK = m.G1
	cL = m.G1
	if cL == 2 {
		goto av
	}
	aO = 0
aw:
	if base.B2i32(cK == 0)|base.B2i32(aO == 0) != 0 {
		goto ax
	}
	aR = z
ay:
	cU = m.G1
	if cU == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c4 = m.G1
	if c4 == 1 {
		j = x
		k = p
		l = d
		n = 2
		goto a
	}
	B = aS
	goto z
at:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(y)))
	cH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	z = cG
	W = cH
	X = cI
	Y = cJ
	goto au
aA:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = aQ
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = Y
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	aS = 0
	goto f
av:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aO = cR
	goto aw
ax:
	aP = 8
	aQ = 0
	m.StepsLeft = c - 1
	cS = Fn1782(m, z, W, aP, 15, aP, aQ, X, Y)
	a = m.M
	c = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		goto aA
	}
	aR = cS
	goto ay
az:
	aS = aR
	goto f
A:
	if B != 0 {
		an = B
		a6 = p
		a7 = d
		goto I
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c7 | 1
	aT = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	C = b + 4
	D = aT
	goto B
C:
	Z = 0
	c9 = m.G1
	if c9 == 2 {
		goto aB
	}
	aa = 1217
	ab = C
	ac = 1218
	E = D
	aU = Z
	aV = Z
aC:
	dk = m.G1
	if dk == 2 {
		goto aD
	}
	aW = Z
aE:
	dr = m.G1
	if dr == 0 {
		goto aF
	}
	ae = aU
	af = aV
aG:
	dt = m.G1
	aY = 0
	if base.B2i32(dt == aY)|base.B2i32(aW == aY) != 0 {
		goto aH
	}
	aZ = E
aI:
	dw = m.G1
	if dw == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dG = m.G1
	if dG == 1 {
		j = C
		k = D
		l = d
		n = 3
		goto a
	}
	ag = a0
	goto D
aB:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 24
	dd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(h)))
	df = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(h)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(h)+12))
	di = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aa = de
	ab = df
	ac = dg
	E = dh
	aU = dj
	aV = di
	goto aC
aK:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ae
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 24
	a0 = 0
	goto g
aD:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	aW = dq
	goto aE
aF:
	ds = m.G0
	ad = ds - 16
	m.G0 = ad
	m.StepsLeft = c - 1
	aX = Fn11141(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aX
	ae = aX
	af = ad
	goto aG
aH:
	m.StepsLeft = c - 1
	du = Fn5299(m, ae, aa, ab, ac, E)
	a = m.M
	c = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto aK
	}
	aZ = du
	goto aI
aJ:
	m.G0 = af + 16
	a0 = aZ
	goto g
E:
	m.G0 = b + 96
	m.StepsLeft = c
	return ag
F:
	a1 = 2
	dJ = m.G1
	if dJ == a1 {
		goto aL
	}
	H = q
	ai = 1
	aj = a1
aM:
	dR = m.G1
	if dR == 2 {
		goto aN
	}
	ak = 0
aO:
	dY = m.G1
	a2 = 0
	if base.B2i32(dY == a2)|base.B2i32(ak == a2) != 0 {
		goto aP
	}
	al = H
aQ:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(ak == 1) != 0 {
		goto aR
	}
aS:
	d3 = m.G1
	if d3 == 0 {
		goto aT
	}
aU:
	ed = m.G1
	if ed == 1 {
		j = q
		k = F
		l = G
		n = 4
		goto a
	}
	goto G
aL:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 12
	dN = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(ah)))
	dP = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	H = dO
	ai = dP
	aj = dQ
	goto aM
h:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = a5
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(am))) = a4
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = aj
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 12
	goto aU
aN:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	ak = dX
	goto aO
aP:
	m.StepsLeft = c - 1
	dZ = Fn10848(m, H, ai, aj)
	a = m.M
	c = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		a4 = H
		a5 = 0
		goto h
	}
	al = dZ
	goto aQ
aR:
	m.StepsLeft = c - 1
	Fn5256(m, al)
	a = m.M
	c = m.StepsLeft
	a3 = 1
	d2 = m.G1
	if d2 == a3 {
		a4 = al
		a5 = a3
		goto h
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	eg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ao = eg
	goto K
L:
	m.StepsLeft = c - 1
	Fn1915(m, an, ao)
	a = m.M
	c = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		j = an
		k = ao
		l = a7
		n = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1913(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ae, aR, aS, aT, aU, aV, B, aW, aX, aY, af, C, g, aZ, a0, a1 int32
	var a2, a3, a4, a5, e, a6, a7, p, b, q, a8, ag, D, a9, ba, bb int32
	var bc, bd, ah, be, bf, r, ai, bg, bh, bi, bj, bk, bl, bm, aj, bn int32
	var ak, f, al, bo, bp, bq, am, br, bs, E, bt, an, bu, bv, bw, bx int32
	var by, bz, bA, ao, bB, bC, bD, ap, bE, F, bF, bG, G, bH, bI, bJ int32
	var bK, bL, aq, bM, bN, ar, H, bO, bP, bQ, bR, bS, bT, bU, as, bV int32
	var bW, I, bX, at, bY, bZ, s, b0, au, b1, b2, J, K, b3, b4, b5 int32
	var b6, b7, b8, av, b9, ca, cb, aw, ax, cc, L, cd, ay, N, ce, O int32
	var cf, cg, ch, ci, cj, az, ck, cl, aA, aB, cm, cn, co, cp, cq, cr int32
	var cs, aC, ct, cu, t, cv, P, aD, cw, cx, Q, R, u, cy, aE, cz int32
	var cA, S, cB, aF, cC, cD, aG, v, cE, cF, cG, cH, cI, cJ, cK, aH int32
	var cL, cM, cN, T, cO, U, cP, w, cQ, cR, cS, o, cT, x, cU, cV int32
	var y, cW, cX, cY, d, cZ, c0, c1, aI, V, c2, W, c3, c4, c5, c6 int32
	var c7, h, c8, c9, da, db, dc, dd, X, Y, Z, z, aJ, aK, de, df int32
	var dg, dh, di, dj, dk, aL, dl, dm, aa, aM, ab, ac, dn, aN, do, dp int32
	var aO, dq, dr, ds, dt, du, dv, dw, i, dx, dy, dz, aP, dA, aQ, dB int32
	var j, k, l, n, dC, dD, dE, dF, dG, dH, ad, dI, dJ, dK int32
	var A int64
	ae = 0
	aR = m.G1
	if aR == 2 {
		goto h
	}
	af = l0
	C = l1
	g = ae
i:
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	e = ae
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	b = af
	q = C
m:
	a8 = m.G1
	ag = 0
	if base.B2i32(a8 == ag)|base.B2i32(e == ag) != 0 {
		goto n
	}
	F = q
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
q:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 1) != 0 {
		goto r
	}
	L = F
s:
	cd = m.G1
	if cd == 0 {
		goto t
	}
	N = L
u:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(e == 2) != 0 {
		goto v
	}
	U = N
w:
	cP = m.G1
	if cP == 0 {
		goto x
	}
	w = U
y:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	o = w
A:
	cT = m.G1
	if cT != 0 {
		goto B
	}
	x = base.B2i32(o == 0)
C:
	cU = m.G1
	if cU == 0 {
		goto D
	}
	y = b
E:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
G:
	cY = m.G1
	if cY == 0 {
		goto H
	}
	d = y
I:
	cZ = m.G1
	if cZ == 0 {
		goto J
	}
	V = o
K:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	aQ = V
M:
	dB = m.G1
	if dB == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 12
	aV = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	aX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	af = aW
	C = aY
	g = aX
	goto i
a:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = n
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = j
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = l
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 12
	m.StepsLeft = c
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
	a7 = m.G0
	p = a7 - 160
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+156)) = C
	b = p
	q = p + 156
	goto m
n:
	D = 0
	a9 = m.G1
	if a9 == 2 {
		goto O
	}
	r = q
	ai = D
P:
	bg = m.G1
	if bg == 2 {
		goto Q
	}
	aj = D
R:
	bn = m.G1
	if bn == 0 {
		goto S
	}
	f = ai
	al = D
T:
	bo = m.G1
	if bo == 0 {
		goto U
	}
V:
	bq = m.G1
	am = 0
	if base.B2i32(bq == am)|base.B2i32(aj == am) != 0 {
		goto W
	}
	E = f
X:
	bt = m.G1
	if bt == 0 {
		goto Y
	}
Z:
	an = E
aa:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bE = m.G1
	if bE == 1 {
		j = b
		k = q
		l = g
		n = 0
		goto a
	}
	F = ap
	goto o
O:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 8
	bd = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(ah)))
	bf = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	r = be
	ai = bf
	goto P
ac:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = 0
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = r
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = f
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 8
	ap = 0
	goto d
Q:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	aj = bm
	goto R
S:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	f = ak
	al = base.B2i32(ak == 0)
	goto T
U:
	if al != 0 {
		goto e
	}
	if f&3 != 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if bp&31 == 5 {
		an = f
		goto aa
	}
e:
	goto V
W:
	m.StepsLeft = c - 1
	br = Fn7668(m, f, 5, 25250751, 3377)
	a = m.M
	c = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto ac
	}
	E = br
	goto X
Y:
	*(*int32)(unsafe.Add(a, uint32(r))) = E
	goto Z
ab:
	ap = an
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 2
	goto q
r:
	G = 0
	bH = m.G1
	if bH == 2 {
		goto ad
	}
	ar = G
	H = G
ae:
	bO = m.G1
	if bO == 2 {
		goto af
	}
	as = G
ag:
	bV = m.G1
	if bV == 0 {
		goto ah
	}
	I = ar
ai:
	bX = m.G1
	at = 0
	if base.B2i32(bX == at)|base.B2i32(as == at) != 0 {
		goto aj
	}
	s = H
ak:
	b0 = m.G1
	if b0 == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ax = 1
	cc = m.G1
	if cc == ax {
		j = b
		k = F
		l = g
		n = ax
		goto a
	}
	L = aw
	goto s
ad:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 8
	bL = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(aq)))
	bN = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	ar = bM
	H = bN
	goto ae
am:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(av))) = I
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = H
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 8
	aw = 0
	goto f
af:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	as = bU
	goto ag
ah:
	bW = *(*int32)(unsafe.Add(a, _consts[18]))
	I = bW
	goto ai
aj:
	m.StepsLeft = c - 1
	bY = Fn5658(m, I, 24, 27869680)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto am
	}
	s = bY
	goto ak
al:
	au = s + 20
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(s+16))))
	if b1&1 == 0 {
		goto an
	}
	J = au
ao:
	K = J + 16
	*(*int32)(unsafe.Add(a, uint32(J+20))) = K
	*(*int32)(unsafe.Add(a, uint32(K))) = K
	aw = s
	goto f
an:
	b2 = *(*int32)(unsafe.Add(a, uint32(au)))
	J = b2
	goto ao
t:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1215
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1216
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 27709748
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = 16
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1229
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	N = ay
	goto u
v:
	O = 0
	cf = m.G1
	if cf == 2 {
		goto ap
	}
	aA = O
	aB = O
aq:
	cm = m.G1
	if cm == 2 {
		goto ar
	}
	aC = O
as:
	ct = m.G1
	if ct == 0 {
		goto at
	}
	t = aB
au:
	cv = m.G1
	if cv == 0 {
		goto av
	}
	R = aA
	u = t
aw:
	cy = m.G1
	aE = 0
	if base.B2i32(cy == aE)|base.B2i32(aC == aE) != 0 {
		goto ax
	}
	S = R
ay:
	cB = m.G1
	if cB == 0 {
		goto az
	}
	aG = u
aA:
	v = aG
b:
	cE = m.G1
	if cE == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cO = m.G1
	if cO == 1 {
		j = b
		k = N
		l = g
		n = 2
		goto a
	}
	U = T
	goto w
ap:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(az)))
	cl = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aA = cl
	aB = ck
	goto aq
aC:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = u
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = R
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	T = 0
	goto c
ar:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aC = cs
	goto as
at:
	cu = *(*int32)(unsafe.Add(a, _consts[19]))
	t = cu
	goto au
av:
	if t != 0 {
		v = t
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[20]))
	if !(0 <= P) {
		R = P
		u = 0
		goto aw
	}
	aD = P & 16777215
	cw = *(*int32)(unsafe.Add(a, _consts[7]))
	if aD < cw {
		goto aD
	}
	Q = 0
aE:
	*(*int32)(unsafe.Add(a, _consts[19])) = Q
	T = Q
	goto c
aD:
	cx = *(*int32)(unsafe.Add(a, uint32(aD<<4)+uint32(_consts[8])))
	Q = cx
	goto aE
ax:
	m.StepsLeft = c - 1
	cz = Fn4661(m)
	a = m.M
	c = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		goto aC
	}
	S = cz
	goto ay
az:
	if S < 0 {
		v = u
		goto b
	}
	aF = S & 16777215
	cC = *(*int32)(unsafe.Add(a, _consts[7]))
	if cC <= aF {
		v = 0
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[8])))
	aG = cD
	goto aA
aB:
	T = v
	goto c
x:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 8589934594
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	w = b + 20
	goto y
z:
	m.StepsLeft = c - 1
	cR = Fn1802(m, w, -15, 25340475, 56)
	a = m.M
	c = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		j = b
		k = w
		l = g
		n = 3
		goto a
	}
	o = cR
	goto A
B:
	x = g
	goto C
D:
	if x != 0 {
		d = b
		goto I
	}
	cV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = cV
	goto E
F:
	m.StepsLeft = c - 1
	Fn1915(m, o, y)
	a = m.M
	c = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		j = y
		k = o
		l = x
		n = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 10
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(d)))
	aI = c1 | 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	V = aI
	goto K
L:
	W = 0
	c3 = m.G1
	if c3 == 2 {
		goto aF
	}
	X = 1230
	Y = d
	Z = 1228
	z = d
	aJ = W
	aK = W
aG:
	de = m.G1
	if de == 2 {
		goto aH
	}
	aL = W
aI:
	dl = m.G1
	if dl == 0 {
		goto aJ
	}
	ab = aJ
	ac = aK
aK:
	dn = m.G1
	aN = 0
	if base.B2i32(dn == aN)|base.B2i32(aL == aN) != 0 {
		goto aL
	}
	aO = z
aM:
	dq = m.G1
	if dq == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dA = m.G1
	if dA == 1 {
		j = d
		k = V
		l = x
		n = 5
		goto a
	}
	aQ = aP
	goto M
aF:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 24
	c7 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = *(*int32)(unsafe.Add(a, uint32(h)))
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	da = *(*int32)(unsafe.Add(a, uint32(h)+8))
	db = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(h)+20))
	X = c8
	Y = c9
	Z = da
	z = db
	aJ = dd
	aK = dc
	goto aG
aO:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ab
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 24
	aP = 0
	goto g
aH:
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh - 4
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	aL = dk
	goto aI
aJ:
	dm = m.G0
	aa = dm - 16
	m.G0 = aa
	m.StepsLeft = c - 1
	aM = Fn11141(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aM
	ab = aM
	ac = aa
	goto aK
aL:
	m.StepsLeft = c - 1
	do = Fn5299(m, ab, X, Y, Z, z)
	a = m.M
	c = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto aO
	}
	aO = do
	goto aM
aN:
	m.G0 = ac + 16
	aP = aO
	goto g
N:
	m.G0 = d + 160
	m.StepsLeft = c
	return aQ
}
func Fn2121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, by, bz, bA, bB, bC, u, bD, bE, bF, bG, bH, e, c, E, h int32
	var aj, bI, bJ, bK, bL, bM, bN, bO, f, bP, F, G, bQ, bR, bS, H int32
	var p, bT, aQ, ak, bU, bV, bW, bX, bY, v, bZ, b0, b1, b2, b3, i int32
	var I, al, aR, am, b4, b5, b6, b7, b8, b9, ca, J, cb, cc, K, L int32
	var N, cd, aS, ce, cf, O, cg, aT, ch, ci, cj, an, P, ao, Q, ck int32
	var cl, aU, cm, R, cn, co, aV, cp, ap, aq, ar, as, cq, cr, cs, ct int32
	var cu, cv, w, cw, cx, cy, aW, cz, q, cA, S, cB, cC, T, cD, aX int32
	var cE, cF, cG, cH, cI, aY, cJ, cK, g, U, cL, cM, cN, cO, cP, cQ int32
	var cR, x, cS, at, cT, cU, aZ, a0, a1, au, cV, a2, cW, cX, cY, a3 int32
	var cZ, c0, c1, c2, c3, c4, c5, V, c6, c7, c8, c9, da, db, a4, dc int32
	var dd, de, a5, df, av, dg, dh, aw, di, dj, a6, ax, r, dk, dl, y int32
	var W, dm, dn, z, do, dp, dq, ay, dr, X, a7, ds, dt, A, du, dv int32
	var dw, az, dx, aA, Y, s, dy, dz, B, t, dA, a8, dB, aB, dC, dD int32
	var dE, dF, dG, Z, dH, dI, dJ, dK, aa, aC, a9, ba, dL, dM, dN, dO int32
	var dP, dQ, dR, bb, dS, dT, dU, aD, aE, dV, bc, dW, dX, bd, dY, dZ int32
	var d0, d1, d2, d3, d4, ab, d5, d6, d7, be, d8, aF, d9, ac, ea, aG int32
	var eb, ec, ed, ee, ef, ad, eg, eh, ei, ej, ae, aH, bf, bg, ek, el int32
	var em, en, eo, ep, eq, bh, er, es, et, aI, aJ, eu, bi, ev, ew, bj int32
	var ex, ey, ez, eA, eB, eC, eD, af, eE, eF, eG, bk, eH, bl, C, ag int32
	var ah, eI, eJ, aK, eK, eL, bm, bn, aL, bo, bp, eM, bq, eN, eO, eP int32
	var eQ, eR, br, eS, eT, d, bs, eU, eV, eW, eX, eY, eZ, e0, bt, e1 int32
	var e2, bu, aM, e3, bv, e4, e5, ai, aN, bw, e6, e7, e8, e9, fa, fb int32
	var fc, fd, bx, fe, ff, fg, fh, aO, fi, j, k, l, n, o, fj, fk int32
	var fl, fm, fn, fo, D, fp, fq, fr int32
	_ = cY
	aP = 0
	by = m.G1
	if by == 2 {
		goto m
	}
	e = l0
	c = l1
	E = l2
	h = l3
	aj = aP
n:
	bI = m.G1
	if bI == 2 {
		goto o
	}
	f = aP
p:
	bP = m.G1
	if bP == 0 {
		goto q
	}
	H = E
	p = aj
r:
	bT = m.G1
	aQ = 0
	if base.B2i32(bT == aQ)|base.B2i32(f == aQ) != 0 {
		goto s
	}
	q = H
t:
	cA = m.G1
	if cA != 0 {
		goto u
	}
	S = base.B2i32(h == 0)
v:
	cB = m.G1
	if cB == 0 {
		goto w
	}
	T = S
x:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
z:
	av = T
A:
	dg = m.G1
	if dg == 0 {
		goto B
	}
	a6 = q
	ax = av
	r = p
C:
	dk = m.G1
	if dk == 0 {
		goto D
	}
	y = a6
	W = ax
E:
	dm = m.G1
	if dm == 0 {
		goto F
	}
	z = W
G:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	ay = y
I:
	dr = m.G1
	if dr == 0 {
		C = ay
		ag = z
		ah = r
		goto c
	}
	X = ay
	a7 = z
J:
	ds = m.G1
	if ds == 0 {
		goto K
	}
	A = a7
L:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(f == 3) != 0 {
		goto M
	}
	az = X
N:
	dx = m.G1
	if dx == 0 {
		C = az
		ag = A
		ah = r
		goto c
	}
	aA = az
	Y = A
	s = r
g:
	dy = m.G1
	if dy == 0 {
		goto O
	}
	B = aA
	t = Y
P:
	dA = m.G1
	if t != 0 {
		goto Q
	}
	a8 = 1
R:
	if a8 != 0 {
		goto S
	}
	ac = B
T:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(f == 5) != 0 {
		goto U
	}
	bl = ac
V:
	C = bl
	ag = t
	ah = s
c:
	eI = m.G1
	if eI == 0 {
		goto W
	}
	bm = c
X:
	bn = bm
	aL = C
	bo = ag
	bp = ah
Y:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(f == 6) != 0 {
		goto Z
	}
aa:
	aO = aL
h:
	fi = m.G1
	if fi == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	e = bD
	c = bH
	E = bE
	h = bF
	aj = bG
	goto n
a:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = o
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(D))) = e
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = n
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 20
	m.StepsLeft = b
	return 0
o:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	f = bO
	goto p
q:
	if E != 0 {
		a6 = E
		ax = h
		r = aj
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+32))
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if G == 0 {
		aA = F
		Y = h
		s = G
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if uint32(c) < uint32(bQ) {
		aA = F
		Y = h
		s = G
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	bS = *(*int32)(unsafe.Add(a, uint32(F)))
	H = bR - bS
	p = G
	goto r
s:
	ak = 0
	bU = m.G1
	if bU == 2 {
		goto ac
	}
	i = p
	I = H
	al = c
	aR = ak
	am = ak
ad:
	b4 = m.G1
	if b4 == 2 {
		goto ae
	}
	J = ak
af:
	cb = m.G1
	if cb == 0 {
		goto ag
	}
	L = al
	N = aR
ah:
	cd = m.G1
	aS = 0
	if base.B2i32(cd == aS)|base.B2i32(J == aS) != 0 {
		goto ai
	}
	O = I
aj:
	cg = m.G1
	if cg == 0 {
		goto ak
	}
	P = O
	ao = L
	Q = am
al:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(J == 1) != 0 {
		goto am
	}
	R = ao
an:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(J == 2) != 0 {
		goto ao
	}
ap:
	aV = R
aq:
	cp = m.G1
	if cp == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cz = m.G1
	if cz == 1 {
		j = c
		k = H
		l = h
		n = p
		o = 0
		goto a
	}
	q = aW
	goto t
ac:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 20
	bY = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = bZ
	I = b3
	al = b0
	aR = b1
	am = b2
	goto ad
d:
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = as
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 4
	cv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ar
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 20
	aW = 0
	goto i
ae:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	J = ca
	goto af
ag:
	cc = m.G0
	K = cc - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = al
	L = K + 12
	N = K
	goto ah
ai:
	m.StepsLeft = b - 1
	ce = Fn9640(m, i, I, L)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		ap = I
		aq = L
		ar = am
		as = 0
		goto d
	}
	O = ce
	goto aj
ak:
	if O == 0 {
		goto as
	}
	aT = i + 16
	ch = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if ci&32 != 0 {
		goto at
	}
	an = aT
au:
	P = O - an
	ao = an
	Q = ch
	goto al
as:
	aV = 2
	goto aq
at:
	cj = *(*int32)(unsafe.Add(a, uint32(aT)))
	an = cj
	goto au
am:
	m.StepsLeft = b - 1
	cl = Fn9639(m, i, P, Q)
	a = m.M
	b = m.StepsLeft
	aU = 1
	cm = m.G1
	if cm == aU {
		ap = P
		aq = ao
		ar = Q
		as = aU
		goto d
	}
	R = cl
	goto an
ao:
	m.StepsLeft = b - 1
	Fn9619(m, R, i)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		ap = P
		aq = R
		ar = Q
		as = 2
		goto d
	}
	goto ap
ar:
	m.G0 = N + 16
	aW = aV
	goto i
u:
	S = h
	goto v
w:
	if S != 0 {
		av = S
		goto A
	}
	cC = *(*int32)(unsafe.Add(a, _consts[22]))
	T = cC
	goto x
y:
	aX = 0
	cE = m.G1
	if cE == 2 {
		goto av
	}
	g = q
	U = T
aw:
	cL = m.G1
	if cL == 2 {
		goto ax
	}
	x = aX
ay:
	cS = m.G1
	if cS != 0 {
		goto az
	}
	at = base.B2i32(g == 0)
aA:
	cT = m.G1
	cU = m.G1
	if cU != 0 {
		goto aB
	}
	if at != 0 {
		goto e
	}
	if g&3 != 0 {
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if aZ&2048 != 0 {
		goto e
	}
	a0 = base.B2i32(aZ&16415 != 16389)
aC:
	if a0 != 0 {
		goto aD
	}
	a1 = 1
aE:
	au = 0
	cV = m.G1
	if base.B2i32(cV == au)|base.B2i32(x == au) != 0 {
		goto aF
	}
	a2 = au
aG:
	if a2 != 0 {
		goto aH
	}
aI:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(x == 1) != 0 {
		goto aJ
	}
aK:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(x == 2) != 0 {
		goto aL
	}
aM:
	c2 = m.G1
	if c2 == 0 {
		goto j
	}
e:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(x == 3) != 0 {
		goto aN
	}
aO:
	c5 = m.G1
	if c5 == 0 {
		goto aP
	}
j:
	a5 = 1
	df = m.G1
	if df == a5 {
		j = c
		k = q
		l = T
		n = p
		o = a5
		goto a
	}
	goto z
av:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 8
	cI = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aY)))
	cK = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	g = cJ
	U = cK
	goto aw
b:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = V
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = g
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = U
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 8
	goto j
ax:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	x = cR
	goto ay
az:
	at = aX
	goto aA
aB:
	a0 = at
	goto aC
aD:
	a1 = cT
	goto aE
aF:
	a2 = a1
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn9565(m, g)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		V = 0
		goto b
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	cY = Fn4631(m, U)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cZ = m.G1
	if cZ == a3 {
		V = a3
		goto b
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn4638(m, g, U)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		V = 2
		goto b
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5226(m, g)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		V = 3
		goto b
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	dh = *(*int32)(unsafe.Add(a, uint32(e)))
	aw = dh + c
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	di = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+4))
	if uint32(dj) <= uint32(aw) {
		bn = aw
		aL = q
		bo = av
		bp = p
		goto Y
	}
	aO = q
	goto h
D:
	dl = *(*int32)(unsafe.Add(a, uint32(e)))
	y = dl
	W = base.B2i32(ax == 0)
	goto E
F:
	if W != 0 {
		X = y
		a7 = W
		goto J
	}
	dn = *(*int32)(unsafe.Add(a, _consts[23]))
	z = dn
	goto G
H:
	m.StepsLeft = b - 1
	dp = Fn9712(m, y, c, z)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		j = c
		k = y
		l = z
		n = r
		o = 2
		goto a
	}
	ay = dp
	goto I
K:
	dt = *(*int32)(unsafe.Add(a, _consts[21]))
	A = dt
	goto L
M:
	m.StepsLeft = b - 1
	dv = Fn9712(m, X, c, A)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		j = c
		k = X
		l = A
		n = r
		o = 3
		goto a
	}
	az = dv
	goto N
O:
	dz = *(*int32)(unsafe.Add(a, uint32(e)))
	B = dz
	t = base.B2i32(Y == 0)
	goto P
Q:
	a8 = dA
	goto R
S:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 4) != 0 {
		goto aQ
	}
	aF = B
aR:
	d9 = m.G1
	if d9 == 0 {
		C = aF
		ag = t
		ah = s
		goto c
	}
	ac = aF
	goto T
aQ:
	aB = 0
	dC = m.G1
	if dC == 2 {
		goto aS
	}
	aa = B
	aC = c
	a9 = aB
	ba = aB
aT:
	dL = m.G1
	if dL == 2 {
		goto aU
	}
	bb = aB
aV:
	dS = m.G1
	if dS == 0 {
		goto aW
	}
	aD = a9
	aE = ba
aX:
	dV = m.G1
	bc = 0
	if base.B2i32(dV == bc)|base.B2i32(bb == bc) != 0 {
		goto aY
	}
	bd = aa
aZ:
	dY = m.G1
	if dY == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d8 = m.G1
	if d8 == 1 {
		j = c
		k = B
		l = t
		n = s
		o = 4
		goto a
	}
	aF = be
	goto aR
aS:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 16
	dG = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(Z)))
	dI = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = dH
	aC = dI
	a9 = dK
	ba = dJ
	goto aT
a1:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aD
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	be = 0
	goto k
aU:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bb = dR
	goto aV
aW:
	dT = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	dU = Fn4657(m)
	a = m.M
	b = m.StepsLeft
	aD = dT
	aE = dU
	goto aX
aY:
	m.StepsLeft = b - 1
	dW = Fn9521(m, aD, aa, aC, aE)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto a1
	}
	bd = dW
	goto aZ
a0:
	be = bd
	goto k
U:
	aG = 0
	eb = m.G1
	if eb == 2 {
		goto a2
	}
	ae = ac
	aH = c
	bf = aG
	bg = aG
a3:
	ek = m.G1
	if ek == 2 {
		goto a4
	}
	bh = aG
a5:
	er = m.G1
	if er == 0 {
		goto a6
	}
	aI = bf
	aJ = bg
a7:
	eu = m.G1
	bi = 0
	if base.B2i32(eu == bi)|base.B2i32(bh == bi) != 0 {
		goto a8
	}
	bj = ae
a9:
	ex = m.G1
	if ex == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	eH = m.G1
	if eH == 1 {
		j = c
		k = ac
		l = t
		n = s
		o = 5
		goto a
	}
	bl = bk
	goto V
a2:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 16
	ef = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(ad)))
	eh = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = eg
	aH = eh
	bf = ej
	bg = ei
	goto a3
bb:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = 0
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aI
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
	bk = 0
	goto l
a4:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bh = eq
	goto a5
a6:
	es = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	et = Fn4625(m)
	a = m.M
	b = m.StepsLeft
	aI = es
	aJ = et
	goto a7
a8:
	m.StepsLeft = b - 1
	ev = Fn9521(m, aI, ae, aH, aJ)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto bb
	}
	bj = ev
	goto a9
ba:
	bk = bj
	goto l
W:
	eJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = eJ + c
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	eK = *(*int32)(unsafe.Add(a, uint32(e)+32))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	if uint32(aK) < uint32(eL) {
		aO = C
		goto h
	}
	bm = aK
	goto X
Z:
	bq = 0
	eN = m.G1
	if eN == 2 {
		goto bc
	}
	d = e
	bs = bq
bd:
	eU = m.G1
	if eU == 2 {
		goto be
	}
	bt = bq
bf:
	e1 = m.G1
	if e1 == 0 {
		goto bg
	}
	aM = bs
bh:
	e3 = m.G1
	bv = 0
	if base.B2i32(e3 == bv)|base.B2i32(bt == bv) != 0 {
		goto bi
	}
bj:
	e5 = m.G1
	if e5 == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	fh = m.G1
	if fh == 1 {
		j = bn
		k = aL
		l = bo
		n = bp
		o = 6
		goto a
	}
	goto aa
bc:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 8
	eR = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(br)))
	eT = *(*int32)(unsafe.Add(a, uint32(br)+4))
	d = eS
	bs = eT
	goto bd
bl:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = d
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = aM
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 8
	goto f
be:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bt = e0
	goto bf
bg:
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if e2 == bu+8 {
		goto bm
	}
bn:
	aM = bu
	goto bh
bm:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	goto bn
bi:
	m.StepsLeft = b - 1
	Fn1982(m, aM)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto bl
	}
	goto bj
bk:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if base.B2i32(ai != d+8) != 0 {
		bw = *(*int32)(unsafe.Add(a, uint32(ai)+12))
		e6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
		*(*int32)(unsafe.Add(a, uint32(ai)+12)) = e6
		*(*int32)(unsafe.Add(a, uint32(d)+36)) = ai
		*(*int32)(unsafe.Add(a, uint32(d)+32)) = bw
		e7 = *(*int32)(unsafe.Add(a, uint32(bw)))
		*(*int32)(unsafe.Add(a, uint32(d))) = e7
		goto f
	}
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aN
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	goto f
ab:
	m.StepsLeft = b
	return aO
}
func Fn2172(m *base.Module, l0 int32) int32 {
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
	aJ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = aI
	o = aL
	ae = aJ
	p = aK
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
	if z == 27710276 {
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
	Fn5122(m, y, 27710276)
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
	a5 = Fn2405(m, D)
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
	Fn5123(m, n, 25222003)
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
	H = 25229203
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
	br = Fn9547(m, H)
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
	bu = Fn10614(m, I)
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
	Fn5082(m, J, 25221976, 0)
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
	K = 25229203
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
	b1 = Fn9547(m, K)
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
	b4 = Fn10614(m, L)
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
	Fn5082(m, ad, 25223038, 0)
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
func Fn2251(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bl, bm, bn, bo, bp, D, bq, br, bs, bt, d, c, t, au, bu int32
	var bv, bw, bx, by, bz, bA, e, bB, q, bC, bD, av, aw, ax, h, f int32
	var bE, Y, ay, bF, az, bG, bH, bI, aA, bJ, E, bK, bL, Z, u, aB int32
	var bM, bN, bO, aC, bP, aD, v, bQ, F, bR, bS, bT, bU, bV, G, bW int32
	var bX, bY, bZ, r, w, aE, aF, b0, b1, b2, b3, b4, b5, b6, aG, b7 int32
	var aH, aI, o, b8, b9, aJ, aK, aL, ca, aM, H, aN, aO, cb, cc, g int32
	var aa, ab, cd, aP, aQ, ce, cf, ac, cg, ch, aR, ci, ad, cj, aS, ck int32
	var aT, aU, p, cl, cm, cn, co, cp, cq, cr, I, cs, ct, cu, ae, cv int32
	var x, cw, cx, J, cy, cz, cA, cB, cC, K, cD, cE, cF, cG, af, aV int32
	var aW, ag, cH, cI, cJ, cK, cL, cM, cN, ah, cO, aX, cP, ai, L, cQ int32
	var cR, N, cS, aY, aZ, cT, cU, y, cV, cW, cX, aj, ak, cY, cZ, a0 int32
	var c0, a1, c1, a2, a3, a4, a5, c2, c3, c4, c5, c6, c7, O, c8, c9 int32
	var da, a6, db, al, dc, s, z, A, B, dd, de, df, am, P, Q, R int32
	var dg, dh, di, dj, dk, dl, dm, dn, S, do, dp, dq, dr, ds, dt, du int32
	var an, dv, a7, dw, dx, T, dy, dz, a8, dA, a9, dB, ba, bb, dC, dD int32
	var dE, dF, dG, bc, dH, dI, dJ, dK, dL, bd, dM, U, dN, dO, dP, ao int32
	var ap, aq, ar, dQ, dR, dS, dT, dU, dV, dW, dX, V, dY, dZ, d0, d1 int32
	var d2, d3, d4, as, d5, be, d6, d7, W, d8, d9, bf, ea, bg, eb, bh int32
	var bi, ec, ed, ee, ef, eg, bj, eh, ei, ej, ek, el, bk, em, at, en int32
	var eo, ep, i, j, k, l, n, eq, er, es, et, eu, ev, X, ew, ex int32
	var ey int32
	C = 0
	bl = m.G1
	if bl == 2 {
		goto k
	}
	d = l0
	c = l1
	t = C
	au = C
l:
	bu = m.G1
	if bu == 2 {
		goto m
	}
	e = C
n:
	bB = m.G1
	if bB != 0 {
		goto o
	}
	q = base.B2i32(d == 0)
p:
	bC = m.G1
	if bC == 0 {
		goto q
	}
	ax = C
	h = t
	f = q
r:
	bE = m.G1
	if bE == 0 {
		goto s
	}
t:
	bF = m.G1
	az = 0
	if base.B2i32(bF == az)|base.B2i32(e == az) != 0 {
		goto u
	}
v:
	bH = m.G1
	if bH == 0 {
		goto w
	}
x:
	bI = m.G1
	if bI != 0 {
		goto y
	}
	aA = d + 20
	if h&1 == 0 {
		goto z
	}
	E = aA
A:
	bK = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+52)))
	if bL&2 != 0 {
		am = E
		P = c
		Q = h
		R = f
		goto B
	}
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if Z == 0 {
		ao = Z
		ap = c
		aq = h
		ar = f
		goto C
	}
	u = Z
	aB = base.B2i32(c&1 == 0)
D:
	bM = m.G1
	if aB|bM != 0 {
		goto E
	}
	v = c >> 1
F:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	x = u
H:
	cw = m.G1
	if cw|x == 0 {
		goto I
	}
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	al = x
K:
	dc = m.G1
	if dc == 0 {
		goto L
	}
	s = al
	z = v
	A = h
	B = f
c:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
N:
	df = m.G1
	if df == 0 {
		goto O
	}
	am = s
	P = z
	Q = A
	R = B
B:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
	U = am
Q:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
S:
	dP = m.G1
	if dP == 0 {
		goto T
	}
	ao = U
	ap = P
	aq = Q
	ar = R
C:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
	at = ao
V:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(e == 8) != 0 {
		goto W
	}
X:
	ep = m.G1
	if ep == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	br = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(D)+12))
	d = bq
	c = br
	t = bt
	au = bs
	goto l
a:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = n
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(X))) = i
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = k
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 16
	m.StepsLeft = b
	return 0
m:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	e = bA
	goto n
o:
	q = au
	goto p
q:
	if q != 0 {
		s = d
		z = c
		A = t
		B = q
		goto c
	}
	if d&3 != 0 {
		s = d
		z = c
		A = t
		B = q
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD&31 != 12 {
		s = d
		z = c
		A = t
		B = q
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = av & -2
	ax = aw
	h = av
	f = aw
	goto r
s:
	Y = ax
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 27710408 {
		goto x
	}
	ay = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	if ay != 0 {
		Y = ay
		goto Z
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn5122(m, f, 27710408)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		i = d
		j = c
		k = h
		l = f
		n = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	u = d
	aB = f
	goto D
z:
	bJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	E = bJ
	goto A
E:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(e == 1) != 0 {
		goto aa
	}
	aD = c
ab:
	v = aD
	goto F
aa:
	m.StepsLeft = b - 1
	bO = Fn7453(m, c)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bP = m.G1
	if bP == aC {
		i = u
		j = c
		k = h
		l = f
		n = aC
		goto a
	}
	aD = bO
	goto ab
G:
	F = 0
	bR = m.G1
	if bR == 2 {
		goto ac
	}
	r = u
	w = v
	aE = F
	aF = F
ad:
	b0 = m.G1
	if b0 == 2 {
		goto ae
	}
	aG = F
af:
	b7 = m.G1
	if b7 == 0 {
		goto ag
	}
	aI = F
	o = aF
ah:
	b8 = m.G1
	if b8 == 0 {
		goto ai
	}
	g = r
	aa = w
	ab = aE
aj:
	cd = m.G1
	aP = 0
	if base.B2i32(cd == aP)|base.B2i32(aG == aP) != 0 {
		goto ak
	}
	ac = o
al:
	cg = m.G1
	if cg == 0 {
		goto am
	}
	aU = ac
an:
	p = aU
b:
	cl = m.G1
	if cl == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cv = m.G1
	if cv == 1 {
		i = u
		j = v
		k = h
		l = f
		n = 2
		goto a
	}
	x = ae
	goto H
ac:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 16
	bV = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	bX = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	r = bW
	w = bX
	aE = bZ
	aF = bY
	goto ad
ap:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ab
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 16
	ae = 0
	goto d
ae:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aG = b6
	goto af
ag:
	aH = 0
	aI = base.B2i32(w < aH)
	o = aH
	goto ah
ai:
	if aI != 0 {
		p = o
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+153)))
	if b9&3 != 0 {
		p = o
		goto b
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(r)+144)))
	if uint32(aJ) <= uint32(w) {
		p = o
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)+116))
	if aK == 0 {
		p = o
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+83)))
	aM = 40
	H = aK + aJ*aM + w*aM
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(H)+16)))
	aO = 514
	if aN&aO != aO {
		goto aq
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(H)+18)))
	if cb == 1 {
		cc = *(*int32)(unsafe.Add(a, uint32(H)+8))
		ae = cc
		goto d
	}
aq:
	if aN&1 != 0 {
		p = o
		goto b
	}
	g = aL
	aa = H
	ab = ca
	goto aj
ak:
	aQ = 1
	m.StepsLeft = b - 1
	ce = Fn2295(m, aa, aQ)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == aQ {
		goto ap
	}
	ac = ce
	goto al
am:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	if uint32(ch) <= uint32(ab) {
		p = ac
		goto b
	}
	aR = 0
	ci = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if ci != 0 {
		p = aR
		goto b
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = ad
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(ad)
	cj = *(*int32)(unsafe.Add(a, uint32(g)+328))
	aS = cj - 1
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = aS
	if aS != 0 {
		goto ar
	}
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(g)+334)))
	aT = ck
as:
	*(*uint16)(unsafe.Add(a, uint32(g)+332)) = uint16(aT)
	aU = aR
	goto an
ar:
	aT = ad
	goto as
ao:
	ae = p
	goto d
I:
	m.StepsLeft = b
	return 2
J:
	J = 0
	cy = m.G1
	if cy == 2 {
		goto at
	}
	af = x
	aV = J
	aW = J
	ag = J
au:
	cH = m.G1
	if cH == 2 {
		goto av
	}
	ah = J
aw:
	cO = m.G1
	if cO == 0 {
		goto ax
	}
	ai = aV
	L = aW
ay:
	cQ = m.G1
	if cQ == 0 {
		goto az
	}
	N = af
aA:
	cS = m.G1
	aY = 0
	if base.B2i32(cS == aY)|base.B2i32(ah == aY) != 0 {
		goto aB
	}
aC:
	cU = m.G1
	if cU == 0 {
		goto aD
	}
	y = N
aE:
	cV = m.G1
	if cV == 0 {
		goto aF
	}
	aj = L
	ak = ag
aG:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(ah == 1) != 0 {
		goto aH
	}
	a1 = y
aI:
	c1 = m.G1
	if c1 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	db = m.G1
	if db == 1 {
		i = x
		j = v
		k = h
		l = f
		n = 3
		goto a
	}
	al = a6
	goto K
at:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 16
	cC = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(K)))
	cE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	af = cD
	aV = cG
	aW = cE
	ag = cF
	goto au
f:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = a5
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(O))) = a2
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = a4
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ai
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	a6 = 0
	goto e
av:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	ah = cN
	goto aw
ax:
	m.StepsLeft = b - 1
	aX = Fn4657(m)
	a = m.M
	b = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, uint32(aX+12)))
	ai = aX
	L = base.B2i32(cP == 1)
	goto ay
az:
	if L != 0 {
		y = af
		goto aE
	}
	cR = *(*int32)(unsafe.Add(a, _consts[24]))
	N = cR
	goto aA
aB:
	aZ = 0
	m.StepsLeft = b - 1
	Fn5082(m, N, 25235538, aZ)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		a2 = N
		a3 = L
		a4 = ag
		a5 = aZ
		goto f
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	cW = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	cX = Fn12725(m, y)
	a = m.M
	b = m.StepsLeft
	aj = cW
	ak = cX
	goto aG
aH:
	m.StepsLeft = b - 1
	cZ = Fn9521(m, aj, y, ak, ai)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	c0 = m.G1
	if c0 == a0 {
		a2 = y
		a3 = aj
		a4 = ak
		a5 = a0
		goto f
	}
	a1 = cZ
	goto aI
aJ:
	a6 = a1
	goto e
L:
	m.StepsLeft = b
	return al
M:
	m.StepsLeft = b - 1
	Fn5123(m, s, 25181784)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		i = s
		j = z
		k = A
		l = B
		n = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dh = m.G1
	if dh == 2 {
		goto aK
	}
	S = 25229203
aL:
	do = m.G1
	if do == 2 {
		goto aM
	}
	an = 0
aN:
	dv = m.G1
	a7 = 0
	if base.B2i32(dv == a7)|base.B2i32(an == a7) != 0 {
		goto aO
	}
	T = S
aP:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(an == 1) != 0 {
		goto aQ
	}
	a9 = T
aR:
	dB = m.G1
	if dB == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dM = m.G1
	if dM == 1 {
		i = am
		j = P
		k = Q
		l = R
		n = 5
		goto a
	}
	U = bd
	goto Q
aK:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	S = dn
	goto aL
h:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = bb
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	bc = 4
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + bc
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = ba
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + bc
	bd = 0
	goto g
aM:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	an = du
	goto aN
aO:
	m.StepsLeft = b - 1
	dw = Fn9547(m, S)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		ba = S
		bb = 0
		goto h
	}
	T = dw
	goto aP
aQ:
	m.StepsLeft = b - 1
	dz = Fn10614(m, T)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dA = m.G1
	if dA == a8 {
		ba = T
		bb = a8
		goto h
	}
	a9 = dz
	goto aR
aS:
	bd = a9
	goto g
R:
	m.StepsLeft = b - 1
	Fn5082(m, U, 25263814, 0)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		i = U
		j = P
		k = Q
		l = R
		n = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dR = m.G1
	if dR == 2 {
		goto aT
	}
	V = 25229203
aU:
	dY = m.G1
	if dY == 2 {
		goto aV
	}
	as = 0
aW:
	d5 = m.G1
	be = 0
	if base.B2i32(d5 == be)|base.B2i32(as == be) != 0 {
		goto aX
	}
	W = V
aY:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(as == 1) != 0 {
		goto aZ
	}
	bg = W
a0:
	eb = m.G1
	if eb == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	em = m.G1
	if em == 1 {
		i = ao
		j = ap
		k = aq
		l = ar
		n = 7
		goto a
	}
	at = bk
	goto V
aT:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	V = dX
	goto aU
j:
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = bi
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	bj = 4
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg + bj
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bh
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + bj
	bk = 0
	goto i
aV:
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 - 4
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	as = d4
	goto aW
aX:
	m.StepsLeft = b - 1
	d6 = Fn9547(m, V)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		bh = V
		bi = 0
		goto j
	}
	W = d6
	goto aY
aZ:
	m.StepsLeft = b - 1
	d9 = Fn10614(m, W)
	a = m.M
	b = m.StepsLeft
	bf = 1
	ea = m.G1
	if ea == bf {
		bh = W
		bi = bf
		goto j
	}
	bg = d9
	goto a0
a1:
	bk = bg
	goto i
W:
	m.StepsLeft = b - 1
	Fn5082(m, at, 25180838, 0)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == 1 {
		i = at
		j = ap
		k = aq
		l = ar
		n = 8
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2255(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, a8, a9, ba, bb, bc, A, bd, be, bf, bg, c, at, p, q, bh int32
	var bi, bj, bk, bl, bm, bn, d, bo, n, bp, bq, au, av, r, W, e int32
	var br, B, X, Y, bs, aw, bt, bu, k, bv, ax, bw, C, bx, by, D int32
	var ay, E, F, bz, Z, bA, bB, bC, bD, bE, aa, bF, bG, bH, s, az int32
	var aA, bI, bJ, bK, bL, bM, bN, bO, aB, bP, aC, t, ab, bQ, aD, ac int32
	var bR, aE, bS, bT, aF, ad, bU, bV, bW, bX, bY, bZ, b0, ae, b1, b2 int32
	var b3, aG, aH, b4, l, b5, G, b6, b7, b8, b9, ca, H, cb, cc, cd int32
	var ce, af, aI, aJ, ag, cf, cg, ch, ci, cj, ck, cl, ah, cm, aK, cn int32
	var ai, I, co, cp, J, cq, aL, aM, cr, cs, u, ct, cu, cv, aj, ak int32
	var cw, cx, aN, cy, aO, cz, aP, aQ, aR, aS, cA, cB, cC, cD, cE, cF int32
	var K, cG, cH, cI, aT, cJ, v, cK, cL, cM, L, cN, cO, cP, o, w int32
	var x, y, cQ, cR, cS, al, N, O, P, cT, cU, cV, cW, cX, cY, cZ int32
	var c0, Q, c1, c2, c3, c4, c5, c6, c7, am, c8, aU, c9, da, R, db int32
	var dc, aV, dd, aW, de, aX, aY, df, dg, dh, di, dj, aZ, dk, dl, dm int32
	var dn, do, a0, dp, S, dq, dr, ds, an, ao, ap, aq, dt, du, dv, dw int32
	var dx, dy, dz, dA, T, dB, dC, dD, dE, dF, dG, dH, ar, dI, a1, dJ int32
	var dK, U, dL, dM, a2, dN, a3, dO, a4, a5, dP, dQ, dR, dS, dT, a6 int32
	var dU, dV, dW, dX, dY, a7, dZ, as, d0, d1, d2, f, g, h, i, j int32
	var d3, d4, d5, d6, d7, d8, V, d9, ea, eb int32
	z = 0
	a8 = m.G1
	if a8 == 2 {
		goto k
	}
	c = l0
	at = z
	p = z
	q = z
l:
	bh = m.G1
	if bh == 2 {
		goto m
	}
	d = z
n:
	bo = m.G1
	if bo != 0 {
		goto o
	}
	n = base.B2i32(c == 0)
p:
	bp = m.G1
	if bp == 0 {
		goto q
	}
	r = n
	W = p
	e = q
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	Y = W
t:
	bs = m.G1
	aw = 0
	if base.B2i32(bs == aw)|base.B2i32(d == aw) != 0 {
		goto u
	}
v:
	bu = m.G1
	if bu == 0 {
		goto w
	}
	k = Y
x:
	bv = m.G1
	if bv == 0 {
		goto y
	}
	E = c
	F = r
z:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(d == 1) != 0 {
		goto A
	}
	l = E
B:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	v = F
D:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	L = k
F:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(d == 4) != 0 {
		goto G
	}
H:
	cP = m.G1
	if cP == 0 {
		goto I
	}
	o = l
	w = v
	x = L
	y = e
b:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(d == 5) != 0 {
		goto J
	}
K:
	cS = m.G1
	if cS == 0 {
		goto L
	}
	al = o
	N = w
	O = x
	P = y
M:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(d == 6) != 0 {
		goto N
	}
	S = al
O:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(d == 7) != 0 {
		goto P
	}
Q:
	ds = m.G1
	if ds == 0 {
		goto R
	}
	an = S
	ao = N
	ap = O
	aq = P
S:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(d == 8) != 0 {
		goto T
	}
	as = an
U:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(d == 9) != 0 {
		goto V
	}
W:
	d2 = m.G1
	if d2 == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 16
	bc = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	be = *(*int32)(unsafe.Add(a, uint32(A)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(A)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = bd
	at = bg
	p = be
	q = bf
	goto l
a:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = j
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(V))) = f
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = i
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 16
	m.StepsLeft = b
	return 0
m:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	d = bn
	goto n
o:
	n = at
	goto p
q:
	if n != 0 {
		o = c
		w = n
		x = p
		y = q
		goto b
	}
	if c&3 != 0 {
		o = c
		w = n
		x = p
		y = q
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if bq&31 != 12 {
		o = c
		w = n
		x = p
		y = q
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = au & -2
	r = av
	W = av
	e = au
	goto r
s:
	B = W
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 27710408 {
		k = B
		goto x
	}
	X = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if X != 0 {
		B = X
		goto Y
	}
	Y = X
	goto t
u:
	m.StepsLeft = b - 1
	Fn5122(m, r, 27710408)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		f = c
		g = r
		h = Y
		i = e
		j = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ax = c + 20
	if e&1 == 0 {
		goto Z
	}
	C = ax
aa:
	bx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx)+52)))
	if by&2 != 0 {
		al = C
		N = r
		O = k
		P = e
		goto M
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	ay = base.B2i32(D == 0)
	if D == 0 {
		an = D
		ao = ay
		ap = k
		aq = e
		goto S
	}
	E = D
	F = ay
	goto z
Z:
	bw = *(*int32)(unsafe.Add(a, uint32(ax)))
	C = bw
	goto aa
A:
	Z = 0
	bA = m.G1
	if bA == 2 {
		goto ab
	}
	s = E
	az = Z
	aA = Z
ac:
	bI = m.G1
	if bI == 2 {
		goto ad
	}
	aB = Z
ae:
	bP = m.G1
	if bP == 0 {
		goto af
	}
	t = az
	ab = aA
ag:
	bQ = m.G1
	if bQ == 0 {
		goto ah
	}
	ac = ab
ai:
	bR = m.G1
	aE = 0
	if base.B2i32(bR == aE)|base.B2i32(aB == aE) != 0 {
		goto aj
	}
	aF = t
ak:
	ad = aF
c:
	bU = m.G1
	if bU == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aH = 1
	b4 = m.G1
	if b4 == aH {
		f = E
		g = F
		h = k
		i = e
		j = aH
		goto a
	}
	l = aG
	goto B
ab:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(aa)))
	bG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	s = bF
	az = bH
	aA = bG
	goto ac
am:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = s
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = t
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 12
	aG = 0
	goto d
ad:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aB = bO
	goto ae
af:
	aC = 0
	t = aC
	ab = base.B2i32(s == aC)
	goto ag
ah:
	if ab != 0 {
		ad = t
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)+200))
	if aD == 0 {
		ad = t
		goto c
	}
	ac = aD
	goto ai
aj:
	m.StepsLeft = b - 1
	bS = Fn2489(m, s, ac)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto am
	}
	aF = bS
	goto ak
al:
	aG = ad
	goto d
C:
	G = 0
	b6 = m.G1
	if b6 == 2 {
		goto an
	}
	af = l
	aI = G
	aJ = G
	ag = G
ao:
	cf = m.G1
	if cf == 2 {
		goto ap
	}
	ah = G
aq:
	cm = m.G1
	if cm == 0 {
		goto ar
	}
	ai = aI
	I = aJ
as:
	co = m.G1
	if co == 0 {
		goto at
	}
	J = af
au:
	cq = m.G1
	aL = 0
	if base.B2i32(cq == aL)|base.B2i32(ah == aL) != 0 {
		goto av
	}
aw:
	cs = m.G1
	if cs == 0 {
		goto ax
	}
	u = J
ay:
	ct = m.G1
	if ct == 0 {
		goto az
	}
	aj = I
	ak = ag
aA:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(ah == 1) != 0 {
		goto aB
	}
	aO = u
aC:
	cz = m.G1
	if cz == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cJ = m.G1
	if cJ == 1 {
		f = l
		g = F
		h = k
		i = e
		j = 2
		goto a
	}
	v = aT
	goto D
an:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 16
	ca = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(H)))
	cc = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(H)+12))
	af = cb
	aI = ce
	aJ = cc
	ag = cd
	goto ao
f:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aS
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aP
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ai
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 16
	aT = 0
	goto e
ap:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	ah = cl
	goto aq
ar:
	m.StepsLeft = b - 1
	aK = Fn4657(m)
	a = m.M
	b = m.StepsLeft
	cn = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	ai = aK
	I = base.B2i32(cn == 1)
	goto as
at:
	if I != 0 {
		u = af
		goto ay
	}
	cp = *(*int32)(unsafe.Add(a, _consts[24]))
	J = cp
	goto au
av:
	aM = 0
	m.StepsLeft = b - 1
	Fn5082(m, J, 25235538, aM)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aP = J
		aQ = I
		aR = ag
		aS = aM
		goto f
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
az:
	cu = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	cv = Fn12725(m, u)
	a = m.M
	b = m.StepsLeft
	aj = cu
	ak = cv
	goto aA
aB:
	m.StepsLeft = b - 1
	cx = Fn9521(m, aj, u, ak, ai)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cy = m.G1
	if cy == aN {
		aP = u
		aQ = aj
		aR = ak
		aS = aN
		goto f
	}
	aO = cx
	goto aC
aD:
	aT = aO
	goto e
E:
	m.StepsLeft = b - 1
	cL = Fn7648(m, v)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		f = l
		g = v
		h = k
		i = e
		j = 3
		goto a
	}
	L = cL
	goto F
G:
	m.StepsLeft = b - 1
	Fn2288(m, l)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		f = l
		g = v
		h = L
		i = e
		j = 4
		goto a
	}
	goto H
I:
	m.StepsLeft = b
	return L
J:
	m.StepsLeft = b - 1
	Fn5123(m, o, 25181784)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		f = o
		g = w
		h = x
		i = y
		j = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cU = m.G1
	if cU == 2 {
		goto aE
	}
	Q = 25229203
aF:
	c1 = m.G1
	if c1 == 2 {
		goto aG
	}
	am = 0
aH:
	c8 = m.G1
	aU = 0
	if base.B2i32(c8 == aU)|base.B2i32(am == aU) != 0 {
		goto aI
	}
	R = Q
aJ:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(am == 1) != 0 {
		goto aK
	}
	aW = R
aL:
	de = m.G1
	if de == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dp = m.G1
	if dp == 1 {
		f = al
		g = N
		h = O
		i = P
		j = 6
		goto a
	}
	S = a0
	goto O
aE:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	Q = c0
	goto aF
h:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aY
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + aZ
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = aX
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + aZ
	a0 = 0
	goto g
aG:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	am = c7
	goto aH
aI:
	m.StepsLeft = b - 1
	c9 = Fn9547(m, Q)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		aX = Q
		aY = 0
		goto h
	}
	R = c9
	goto aJ
aK:
	m.StepsLeft = b - 1
	dc = Fn10614(m, R)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dd = m.G1
	if dd == aV {
		aX = R
		aY = aV
		goto h
	}
	aW = dc
	goto aL
aM:
	a0 = aW
	goto g
P:
	m.StepsLeft = b - 1
	Fn5082(m, S, 25263814, 0)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		f = S
		g = N
		h = O
		i = P
		j = 7
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	du = m.G1
	if du == 2 {
		goto aN
	}
	T = 25229203
aO:
	dB = m.G1
	if dB == 2 {
		goto aP
	}
	ar = 0
aQ:
	dI = m.G1
	a1 = 0
	if base.B2i32(dI == a1)|base.B2i32(ar == a1) != 0 {
		goto aR
	}
	U = T
aS:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(ar == 1) != 0 {
		goto aT
	}
	a3 = U
aU:
	dO = m.G1
	if dO == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dZ = m.G1
	if dZ == 1 {
		f = an
		g = ao
		h = ap
		i = aq
		j = 8
		goto a
	}
	as = a7
	goto U
aN:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	T = dA
	goto aO
j:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = a5
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	a6 = 4
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + a6
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = a4
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + a6
	a7 = 0
	goto i
aP:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 4
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	ar = dH
	goto aQ
aR:
	m.StepsLeft = b - 1
	dJ = Fn9547(m, T)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		a4 = T
		a5 = 0
		goto j
	}
	U = dJ
	goto aS
aT:
	m.StepsLeft = b - 1
	dM = Fn10614(m, U)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	dN = m.G1
	if dN == a2 {
		a4 = U
		a5 = a2
		goto j
	}
	a3 = dM
	goto aU
aV:
	a7 = a3
	goto i
V:
	m.StepsLeft = b - 1
	Fn5082(m, as, 25180838, 0)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		f = as
		g = ao
		h = ap
		i = aq
		j = 9
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2256(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bk, bl, bm, bn, bo, D, bp, bq, br, bs, d, c, t, au, bt int32
	var bu, bv, bw, bx, by, bz, e, bA, q, bB, bC, av, aw, ax, h, f int32
	var bD, Y, ay, bE, az, bF, bG, bH, aA, bI, E, bJ, bK, Z, u, aB int32
	var bL, bM, bN, aC, bO, aD, v, bP, F, bQ, bR, bS, bT, bU, G, bV int32
	var bW, bX, bY, r, w, aE, aF, bZ, b0, b1, b2, b3, b4, b5, aG, b6 int32
	var aH, aI, o, b7, b8, aJ, aK, aL, b9, H, aM, aN, ca, cb, g, aa int32
	var ab, cc, aO, aP, cd, ce, ac, cf, cg, aQ, ch, ad, ci, aR, cj, aS int32
	var aT, p, ck, cl, cm, cn, co, cp, cq, I, cr, cs, ct, ae, cu, x int32
	var cv, cw, J, cx, cy, cz, cA, cB, K, cC, cD, cE, cF, af, aU, aV int32
	var ag, cG, cH, cI, cJ, cK, cL, cM, ah, cN, aW, cO, ai, L, cP, cQ int32
	var N, cR, aX, aY, cS, cT, y, cU, cV, cW, aj, ak, cX, cY, aZ, cZ int32
	var a0, c0, a1, a2, a3, a4, c1, c2, c3, c4, c5, c6, O, c7, c8, c9 int32
	var a5, da, al, db, s, z, A, B, dc, dd, de, am, P, Q, R, df int32
	var dg, dh, di, dj, dk, dl, dm, S, dn, do, dp, dq, dr, ds, dt, an int32
	var du, a6, dv, dw, T, dx, dy, a7, dz, a8, dA, a9, ba, dB, dC, dD int32
	var dE, dF, bb, dG, dH, dI, dJ, dK, bc, dL, U, dM, dN, dO, ao, ap int32
	var aq, ar, dP, dQ, dR, dS, dT, dU, dV, dW, V, dX, dY, dZ, d0, d1 int32
	var d2, d3, as, d4, bd, d5, d6, W, d7, d8, be, d9, bf, ea, bg, bh int32
	var eb, ec, ed, ee, ef, bi, eg, eh, ei, ej, ek, bj, el, at, em, en int32
	var eo, i, j, k, l, n, ep, eq, er, es, et, eu, X, ev, ew, ex int32
	C = 0
	bk = m.G1
	if bk == 2 {
		goto k
	}
	d = l0
	c = l1
	t = C
	au = C
l:
	bt = m.G1
	if bt == 2 {
		goto m
	}
	e = C
n:
	bA = m.G1
	if bA != 0 {
		goto o
	}
	q = base.B2i32(d == 0)
p:
	bB = m.G1
	if bB == 0 {
		goto q
	}
	ax = C
	h = t
	f = q
r:
	bD = m.G1
	if bD == 0 {
		goto s
	}
t:
	bE = m.G1
	az = 0
	if base.B2i32(bE == az)|base.B2i32(e == az) != 0 {
		goto u
	}
v:
	bG = m.G1
	if bG == 0 {
		goto w
	}
x:
	bH = m.G1
	if bH != 0 {
		goto y
	}
	aA = d + 20
	if h&1 == 0 {
		goto z
	}
	E = aA
A:
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+52)))
	if bK&2 != 0 {
		am = E
		P = c
		Q = h
		R = f
		goto B
	}
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if Z == 0 {
		ao = Z
		ap = c
		aq = h
		ar = f
		goto C
	}
	u = Z
	aB = base.B2i32(c&1 == 0)
D:
	bL = m.G1
	if aB|bL != 0 {
		goto E
	}
	v = c >> 1
F:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(e == 2) != 0 {
		goto G
	}
	x = u
H:
	cv = m.G1
	if cv|x == 0 {
		goto I
	}
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	al = x
K:
	db = m.G1
	if db == 0 {
		goto L
	}
	s = al
	z = v
	A = h
	B = f
c:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
N:
	de = m.G1
	if de == 0 {
		goto O
	}
	am = s
	P = z
	Q = A
	R = B
B:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
	U = am
Q:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
S:
	dO = m.G1
	if dO == 0 {
		goto T
	}
	ao = U
	ap = P
	aq = Q
	ar = R
C:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
	at = ao
V:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(e == 8) != 0 {
		goto W
	}
X:
	eo = m.G1
	if eo == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	bq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	br = *(*int32)(unsafe.Add(a, uint32(D)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(D)+12))
	d = bp
	c = bq
	t = bs
	au = br
	goto l
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = n
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(X))) = i
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = k
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 16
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
	e = bz
	goto n
o:
	q = au
	goto p
q:
	if q != 0 {
		s = d
		z = c
		A = t
		B = q
		goto c
	}
	if d&3 != 0 {
		s = d
		z = c
		A = t
		B = q
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if bC&31 != 12 {
		s = d
		z = c
		A = t
		B = q
		goto c
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aw = av & -2
	ax = aw
	h = av
	f = aw
	goto r
s:
	Y = ax
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y == 27710408 {
		goto x
	}
	ay = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	if ay != 0 {
		Y = ay
		goto Z
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn5122(m, f, 27710408)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		i = d
		j = c
		k = h
		l = f
		n = 0
		goto a
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	u = d
	aB = f
	goto D
z:
	bI = *(*int32)(unsafe.Add(a, uint32(aA)))
	E = bI
	goto A
E:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 1) != 0 {
		goto aa
	}
	aD = c
ab:
	v = aD
	goto F
aa:
	m.StepsLeft = b - 1
	bN = Fn7453(m, c)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bO = m.G1
	if bO == aC {
		i = u
		j = c
		k = h
		l = f
		n = aC
		goto a
	}
	aD = bN
	goto ab
G:
	F = 0
	bQ = m.G1
	if bQ == 2 {
		goto ac
	}
	r = u
	w = v
	aE = F
	aF = F
ad:
	bZ = m.G1
	if bZ == 2 {
		goto ae
	}
	aG = F
af:
	b6 = m.G1
	if b6 == 0 {
		goto ag
	}
	aI = F
	o = aF
ah:
	b7 = m.G1
	if b7 == 0 {
		goto ai
	}
	g = r
	aa = w
	ab = aE
aj:
	cc = m.G1
	aO = 0
	if base.B2i32(cc == aO)|base.B2i32(aG == aO) != 0 {
		goto ak
	}
	ac = o
al:
	cf = m.G1
	if cf == 0 {
		goto am
	}
	aT = ac
an:
	p = aT
b:
	ck = m.G1
	if ck == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cu = m.G1
	if cu == 1 {
		i = u
		j = v
		k = h
		l = f
		n = 2
		goto a
	}
	x = ae
	goto H
ac:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 16
	bU = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	bW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(G)+12))
	r = bV
	w = bW
	aE = bY
	aF = bX
	goto ad
ap:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(I))) = g
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ab
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	ae = 0
	goto d
ae:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aG = b5
	goto af
ag:
	aH = 0
	aI = base.B2i32(w < aH)
	o = aH
	goto ah
ai:
	if aI != 0 {
		p = o
		goto b
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+153)))
	if b8&3 != 0 {
		p = o
		goto b
	}
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(r)+144)))
	if uint32(aJ) <= uint32(w) {
		p = o
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)+116))
	if aK == 0 {
		p = o
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+83)))
	H = aK + aJ*80 + w*40
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(H)+16)))
	aN = 514
	if aM&aN != aN {
		goto aq
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(H)+18)))
	if ca == 1 {
		cb = *(*int32)(unsafe.Add(a, uint32(H)+8))
		ae = cb
		goto d
	}
aq:
	if aM&1 != 0 {
		p = o
		goto b
	}
	g = aL
	aa = H
	ab = b9
	goto aj
ak:
	aP = 1
	m.StepsLeft = b - 1
	cd = Fn2295(m, aa, aP)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == aP {
		goto ap
	}
	ac = cd
	goto al
am:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	if uint32(cg) <= uint32(ab) {
		p = ac
		goto b
	}
	aQ = 0
	ch = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if ch != 0 {
		p = aQ
		goto b
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = ad
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(ad)
	ci = *(*int32)(unsafe.Add(a, uint32(g)+328))
	aR = ci - 1
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = aR
	if aR != 0 {
		goto ar
	}
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(g)+334)))
	aS = cj
as:
	*(*uint16)(unsafe.Add(a, uint32(g)+332)) = uint16(aS)
	aT = aQ
	goto an
ar:
	aS = ad
	goto as
ao:
	ae = p
	goto d
I:
	m.StepsLeft = b
	return 2
J:
	J = 0
	cx = m.G1
	if cx == 2 {
		goto at
	}
	af = x
	aU = J
	aV = J
	ag = J
au:
	cG = m.G1
	if cG == 2 {
		goto av
	}
	ah = J
aw:
	cN = m.G1
	if cN == 0 {
		goto ax
	}
	ai = aU
	L = aV
ay:
	cP = m.G1
	if cP == 0 {
		goto az
	}
	N = af
aA:
	cR = m.G1
	aX = 0
	if base.B2i32(cR == aX)|base.B2i32(ah == aX) != 0 {
		goto aB
	}
aC:
	cT = m.G1
	if cT == 0 {
		goto aD
	}
	y = N
aE:
	cU = m.G1
	if cU == 0 {
		goto aF
	}
	aj = L
	ak = ag
aG:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(ah == 1) != 0 {
		goto aH
	}
	a0 = y
aI:
	c0 = m.G1
	if c0 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	da = m.G1
	if da == 1 {
		i = x
		j = v
		k = h
		l = f
		n = 3
		goto a
	}
	al = a5
	goto K
at:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 16
	cB = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(K)))
	cD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(K)+12))
	af = cC
	aU = cF
	aV = cD
	ag = cE
	goto au
f:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = a4
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(O))) = a1
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ai
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	a5 = 0
	goto e
av:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	ah = cM
	goto aw
ax:
	m.StepsLeft = b - 1
	aW = Fn4657(m)
	a = m.M
	b = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, uint32(aW+12)))
	ai = aW
	L = base.B2i32(cO == 1)
	goto ay
az:
	if L != 0 {
		y = af
		goto aE
	}
	cQ = *(*int32)(unsafe.Add(a, _consts[24]))
	N = cQ
	goto aA
aB:
	aY = 0
	m.StepsLeft = b - 1
	Fn5082(m, N, 25235538, aY)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		a1 = N
		a2 = L
		a3 = ag
		a4 = aY
		goto f
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	cV = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	cW = Fn12725(m, y)
	a = m.M
	b = m.StepsLeft
	aj = cV
	ak = cW
	goto aG
aH:
	m.StepsLeft = b - 1
	cY = Fn9521(m, aj, y, ak, ai)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cZ = m.G1
	if cZ == aZ {
		a1 = y
		a2 = aj
		a3 = ak
		a4 = aZ
		goto f
	}
	a0 = cY
	goto aI
aJ:
	a5 = a0
	goto e
L:
	m.StepsLeft = b
	return al
M:
	m.StepsLeft = b - 1
	Fn5123(m, s, 25181784)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		i = s
		j = z
		k = A
		l = B
		n = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dg = m.G1
	if dg == 2 {
		goto aK
	}
	S = 25229203
aL:
	dn = m.G1
	if dn == 2 {
		goto aM
	}
	an = 0
aN:
	du = m.G1
	a6 = 0
	if base.B2i32(du == a6)|base.B2i32(an == a6) != 0 {
		goto aO
	}
	T = S
aP:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(an == 1) != 0 {
		goto aQ
	}
	a8 = T
aR:
	dA = m.G1
	if dA == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dL = m.G1
	if dL == 1 {
		i = am
		j = P
		k = Q
		l = R
		n = 5
		goto a
	}
	U = bc
	goto Q
aK:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	S = dm
	goto aL
h:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = ba
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + bb
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = a9
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + bb
	bc = 0
	goto g
aM:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	an = dt
	goto aN
aO:
	m.StepsLeft = b - 1
	dv = Fn9547(m, S)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		a9 = S
		ba = 0
		goto h
	}
	T = dv
	goto aP
aQ:
	m.StepsLeft = b - 1
	dy = Fn10614(m, T)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dz = m.G1
	if dz == a7 {
		a9 = T
		ba = a7
		goto h
	}
	a8 = dy
	goto aR
aS:
	bc = a8
	goto g
R:
	m.StepsLeft = b - 1
	Fn5082(m, U, 25263814, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		i = U
		j = P
		k = Q
		l = R
		n = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dQ = m.G1
	if dQ == 2 {
		goto aT
	}
	V = 25229203
aU:
	dX = m.G1
	if dX == 2 {
		goto aV
	}
	as = 0
aW:
	d4 = m.G1
	bd = 0
	if base.B2i32(d4 == bd)|base.B2i32(as == bd) != 0 {
		goto aX
	}
	W = V
aY:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(as == 1) != 0 {
		goto aZ
	}
	bf = W
a0:
	ea = m.G1
	if ea == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	el = m.G1
	if el == 1 {
		i = ao
		j = ap
		k = aq
		l = ar
		n = 7
		goto a
	}
	at = bj
	goto V
aT:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	V = dW
	goto aU
j:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = bh
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	bi = 4
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + bi
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = bg
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + bi
	bj = 0
	goto i
aV:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	as = d3
	goto aW
aX:
	m.StepsLeft = b - 1
	d5 = Fn9547(m, V)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		bg = V
		bh = 0
		goto j
	}
	W = d5
	goto aY
aZ:
	m.StepsLeft = b - 1
	d8 = Fn10614(m, W)
	a = m.M
	b = m.StepsLeft
	be = 1
	d9 = m.G1
	if d9 == be {
		bg = W
		bh = be
		goto j
	}
	bf = d8
	goto a0
a1:
	bj = bf
	goto i
W:
	m.StepsLeft = b - 1
	Fn5082(m, at, 25180838, 0)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		i = at
		j = ap
		k = aq
		l = ar
		n = 8
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2258(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aX, aY, aZ, a0, a1, C, a2, a3, a4, a5, d, c, t, ai, a6 int32
	var a7, a8, a9, ba, bb, bc, e, bd, q, be, bf, aj, ak, al, h, f int32
	var bg, S, am, bh, an, bi, bj, bk, ao, bl, D, bm, bn, T, u, ap int32
	var bo, bp, bq, aq, br, ar, v, bs, E, bt, bu, bv, bw, bx, F, by int32
	var bz, bA, bB, r, w, as, at, bC, bD, bE, bF, bG, bH, bI, au, bJ int32
	var av, aw, o, bK, bL, ax, ay, az, bM, aA, G, aB, aC, bN, bO, g int32
	var U, V, bP, aD, aE, bQ, bR, W, bS, bT, aF, bU, X, bV, aG, bW int32
	var aH, aI, p, bX, bY, bZ, b0, b1, b2, b3, H, b4, b5, b6, Y, b7 int32
	var x, b8, b9, ca, cb, Z, cc, s, y, z, A, cd, ce, cf, aa, I int32
	var J, K, cg, ch, ci, cj, ck, cl, cm, cn, L, co, cp, cq, cr, cs int32
	var ct, cu, ab, cv, aJ, cw, cx, N, cy, cz, aK, cA, aL, cB, aM, aN int32
	var cC, cD, cE, cF, cG, aO, cH, cI, cJ, cK, cL, aP, cM, O, cN, cO int32
	var cP, ac, ad, ae, af, cQ, cR, cS, cT, cU, cV, cW, cX, P, cY, cZ int32
	var c0, c1, c2, c3, c4, ag, c5, aQ, c6, c7, Q, c8, c9, aR, da, aS int32
	var db, aT, aU, dc, dd, de, df, dg, aV, dh, di, dj, dk, dl, aW, dm int32
	var ah, dn, do, dp, i, j, k, l, n, dq, dr, ds, dt, du, dv, R int32
	var dw, dx, dy int32
	B = 0
	aX = m.G1
	if aX == 2 {
		goto i
	}
	d = l0
	c = l1
	t = B
	ai = B
j:
	a6 = m.G1
	if a6 == 2 {
		goto k
	}
	e = B
l:
	bd = m.G1
	if bd != 0 {
		goto m
	}
	q = base.B2i32(d == 0)
n:
	be = m.G1
	if be == 0 {
		goto o
	}
	al = B
	h = t
	f = q
p:
	bg = m.G1
	if bg == 0 {
		goto q
	}
r:
	bh = m.G1
	an = 0
	if base.B2i32(bh == an)|base.B2i32(e == an) != 0 {
		goto s
	}
t:
	bj = m.G1
	if bj == 0 {
		goto u
	}
v:
	bk = m.G1
	if bk != 0 {
		goto w
	}
	ao = d + 20
	if h&1 == 0 {
		goto x
	}
	D = ao
y:
	bm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+52)))
	if bn&2 != 0 {
		aa = D
		I = c
		J = h
		K = f
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if T == 0 {
		ac = T
		ad = c
		ae = h
		af = f
		goto A
	}
	u = T
	ap = base.B2i32(c&1 == 0)
B:
	bo = m.G1
	if ap|bo != 0 {
		goto C
	}
	v = c >> 1
D:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	x = u
F:
	b8 = m.G1
	if b8|x == 0 {
		goto G
	}
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	Z = x
I:
	cc = m.G1
	if cc == 0 {
		goto J
	}
	s = Z
	y = v
	z = h
	A = f
c:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 4) != 0 {
		goto K
	}
L:
	cf = m.G1
	if cf == 0 {
		goto M
	}
	aa = s
	I = y
	J = z
	K = A
z:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
	O = aa
O:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 6) != 0 {
		goto P
	}
Q:
	cP = m.G1
	if cP == 0 {
		goto R
	}
	ac = O
	ad = I
	ae = J
	af = K
A:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(e == 7) != 0 {
		goto S
	}
	ah = ac
T:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(e == 8) != 0 {
		goto U
	}
V:
	dp = m.G1
	if dp == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 16
	a1 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	a3 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	d = a2
	c = a3
	t = a5
	ai = a4
	goto j
a:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = n
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = k
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 16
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
	e = bc
	goto l
m:
	q = ai
	goto n
o:
	if q != 0 {
		s = d
		y = c
		z = t
		A = q
		goto c
	}
	if d&3 != 0 {
		s = d
		y = c
		z = t
		A = q
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if bf&31 != 12 {
		s = d
		y = c
		z = t
		A = q
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = aj & -2
	al = ak
	h = aj
	f = ak
	goto p
q:
	S = al
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if S == 27710408 {
		goto v
	}
	am = *(*int32)(unsafe.Add(a, uint32(S)+52))
	if am != 0 {
		S = am
		goto X
	}
	goto r
s:
	m.StepsLeft = b - 1
	Fn5122(m, f, 27710408)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		i = d
		j = c
		k = h
		l = f
		n = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	u = d
	ap = f
	goto B
x:
	bl = *(*int32)(unsafe.Add(a, uint32(ao)))
	D = bl
	goto y
C:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(e == 1) != 0 {
		goto Y
	}
	ar = c
Z:
	v = ar
	goto D
Y:
	m.StepsLeft = b - 1
	bq = Fn7453(m, c)
	a = m.M
	b = m.StepsLeft
	aq = 1
	br = m.G1
	if br == aq {
		i = u
		j = c
		k = h
		l = f
		n = aq
		goto a
	}
	ar = bq
	goto Z
E:
	E = 0
	bt = m.G1
	if bt == 2 {
		goto aa
	}
	r = u
	w = v
	as = E
	at = E
ab:
	bC = m.G1
	if bC == 2 {
		goto ac
	}
	au = E
ad:
	bJ = m.G1
	if bJ == 0 {
		goto ae
	}
	aw = E
	o = at
af:
	bK = m.G1
	if bK == 0 {
		goto ag
	}
	g = r
	U = w
	V = as
ah:
	bP = m.G1
	aD = 0
	if base.B2i32(bP == aD)|base.B2i32(au == aD) != 0 {
		goto ai
	}
	W = o
aj:
	bS = m.G1
	if bS == 0 {
		goto ak
	}
	aI = W
al:
	p = aI
b:
	bX = m.G1
	if bX == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b7 = m.G1
	if b7 == 1 {
		i = u
		j = v
		k = h
		l = f
		n = 2
		goto a
	}
	x = Y
	goto F
aa:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 16
	bx = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	bz = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(F)+12))
	r = by
	w = bz
	as = bB
	at = bA
	goto ab
an:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(H))) = g
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = V
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 16
	Y = 0
	goto d
ac:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	au = bI
	goto ad
ae:
	av = 0
	aw = base.B2i32(w < av)
	o = av
	goto af
ag:
	if aw != 0 {
		p = o
		goto b
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(r)+153)))
	if bL&3 != 0 {
		p = o
		goto b
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(r)+144)))
	if uint32(ax) <= uint32(w) {
		p = o
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)+116))
	if ay == 0 {
		p = o
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(az)+83)))
	aA = 40
	G = ay + ax*aA + w*aA
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(G)+16)))
	aC = 514
	if aB&aC != aC {
		goto ao
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(G)+18)))
	if bN == 1 {
		bO = *(*int32)(unsafe.Add(a, uint32(G)+8))
		Y = bO
		goto d
	}
ao:
	if aB&1 != 0 {
		p = o
		goto b
	}
	g = az
	U = G
	V = bM
	goto ah
ai:
	aE = 1
	m.StepsLeft = b - 1
	bQ = Fn2295(m, U, aE)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == aE {
		goto an
	}
	W = bQ
	goto aj
ak:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(g)+83)))
	if uint32(bT) <= uint32(V) {
		p = W
		goto b
	}
	aF = 0
	bU = *(*int32)(unsafe.Add(a, uint32(g)+220))
	if bU != 0 {
		p = aF
		goto b
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(g)+320)) = X
	*(*uint8)(unsafe.Add(a, uint32(g)+83)) = uint8(X)
	bV = *(*int32)(unsafe.Add(a, uint32(g)+328))
	aG = bV - 1
	*(*int32)(unsafe.Add(a, uint32(g)+328)) = aG
	if aG != 0 {
		goto ap
	}
	bW = int32(*(*uint16)(unsafe.Add(a, uint32(g)+334)))
	aH = bW
aq:
	*(*uint16)(unsafe.Add(a, uint32(g)+332)) = uint16(aH)
	aI = aF
	goto al
ap:
	aH = X
	goto aq
am:
	Y = p
	goto d
G:
	m.StepsLeft = b
	return 2
H:
	m.StepsLeft = b - 1
	ca = Fn2264(m, x)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		i = x
		j = v
		k = h
		l = f
		n = 3
		goto a
	}
	Z = ca
	goto I
J:
	m.StepsLeft = b
	return Z
K:
	m.StepsLeft = b - 1
	Fn5123(m, s, 25181784)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		i = s
		j = y
		k = z
		l = A
		n = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	ch = m.G1
	if ch == 2 {
		goto ar
	}
	L = 25229203
as:
	co = m.G1
	if co == 2 {
		goto at
	}
	ab = 0
au:
	cv = m.G1
	aJ = 0
	if base.B2i32(cv == aJ)|base.B2i32(ab == aJ) != 0 {
		goto av
	}
	N = L
aw:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(ab == 1) != 0 {
		goto ax
	}
	aL = N
ay:
	cB = m.G1
	if cB == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cM = m.G1
	if cM == 1 {
		i = aa
		j = I
		k = J
		l = K
		n = 5
		goto a
	}
	O = aP
	goto O
ar:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	L = cn
	goto as
f:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aN
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aO = 4
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + aO
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aM
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + aO
	aP = 0
	goto e
at:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	ab = cu
	goto au
av:
	m.StepsLeft = b - 1
	cw = Fn9547(m, L)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		aM = L
		aN = 0
		goto f
	}
	N = cw
	goto aw
ax:
	m.StepsLeft = b - 1
	cz = Fn10614(m, N)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cA = m.G1
	if cA == aK {
		aM = N
		aN = aK
		goto f
	}
	aL = cz
	goto ay
az:
	aP = aL
	goto e
P:
	m.StepsLeft = b - 1
	Fn5082(m, O, 25263814, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		i = O
		j = I
		k = J
		l = K
		n = 6
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	cR = m.G1
	if cR == 2 {
		goto aA
	}
	P = 25229203
aB:
	cY = m.G1
	if cY == 2 {
		goto aC
	}
	ag = 0
aD:
	c5 = m.G1
	aQ = 0
	if base.B2i32(c5 == aQ)|base.B2i32(ag == aQ) != 0 {
		goto aE
	}
	Q = P
aF:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(ag == 1) != 0 {
		goto aG
	}
	aS = Q
aH:
	db = m.G1
	if db == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dm = m.G1
	if dm == 1 {
		i = ac
		j = ad
		k = ae
		l = af
		n = 7
		goto a
	}
	ah = aW
	goto T
aA:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	P = cX
	goto aB
h:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = aU
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aV = 4
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + aV
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = aT
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + aV
	aW = 0
	goto g
aC:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	ag = c4
	goto aD
aE:
	m.StepsLeft = b - 1
	c6 = Fn9547(m, P)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		aT = P
		aU = 0
		goto h
	}
	Q = c6
	goto aF
aG:
	m.StepsLeft = b - 1
	c9 = Fn10614(m, Q)
	a = m.M
	b = m.StepsLeft
	aR = 1
	da = m.G1
	if da == aR {
		aT = Q
		aU = aR
		goto h
	}
	aS = c9
	goto aH
aI:
	aW = aS
	goto g
U:
	m.StepsLeft = b - 1
	Fn5082(m, ah, 25180838, 0)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		i = ah
		j = ad
		k = ae
		l = af
		n = 8
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2343(m *base.Module, l0 int32, l1 int32) {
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
	aV = *(*int32)(unsafe.Add(a, uint32(h)+200))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+248))
	u = aW
	v = aV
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
func Fn2765(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var B, O, P, Q, R, S, l, T, U, V, W, b, g, v, C, X int32
	var Y, Z, aa, ab, ac, ad, h, ae, n, af, w, d, o, ag, ah, x int32
	var ai, D, E, aj, ak, y, al, am, z, e, F, an, G, i, f, ao int32
	var ap, H, aq, ar, I, as, at, J, au, A, av, aw, K, p, ax, ay int32
	var az, L, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, q, r, s int32
	var t, aL, aM, aN, aO, aP, aQ, u, aR, aS, aT int32
	var j float64
	var k, N int64
	_ = aD
	B = 0
	O = m.G1
	if O == 2 {
		goto d
	}
	b = l0
	g = l1
	v = l2
	C = B
e:
	X = m.G1
	if X == 2 {
		goto f
	}
	h = B
g:
	ae = m.G1
	if ae != 0 {
		goto h
	}
	n = base.B2i32(g < 67)
i:
	af = m.G1
	if af == 0 {
		goto j
	}
	d = v
	o = n
k:
	ag = m.G1
	if ag == 0 {
		goto l
	}
	x = g
m:
	ai = m.G1
	D = 0
	if base.B2i32(ai == D)|base.B2i32(h == D) != 0 {
		goto n
	}
o:
	ak = m.G1
	if ak == 0 {
		goto p
	}
	y = x
q:
	al = m.G1
	if al == 0 {
		goto r
	}
	z = y
	e = d
	F = o
s:
	an = m.G1
	if an == 0 {
		goto t
	}
	i = z
	f = F
u:
	ao = m.G1
	if ao != 0 {
		goto v
	}
	if f != 0 {
		goto b
	}
	if i&44 == 0 {
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+24))
	H = base.B2i32(ap < 32)
w:
	aq = m.G1
	if H|aq == 0 {
		goto x
	}
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	A = i
z:
	av = m.G1
	if av == 0 {
		goto A
	}
	K = A
B:
	p = K
C:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(h == 2) != 0 {
		goto D
	}
E:
	az = m.G1
	if az == 0 {
		goto F
	}
G:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(h == 3) != 0 {
		goto H
	}
I:
	aF = m.G1
	if aF == 0 {
		goto b
	}
J:
	aG = m.G1
	if aG == 0 {
		goto K
	}
b:
	aI = m.G1
	if aI == 0 {
		goto L
	}
a:
	m.StepsLeft = c
	return
d:
	P = m.G2
	Q = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(P))) = R - 16
	S = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	U = *(*int32)(unsafe.Add(a, uint32(l)+8))
	V = *(*int32)(unsafe.Add(a, uint32(l)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b = T
	g = W
	v = U
	C = V
	goto e
c:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = t
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = b
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 16
	m.StepsLeft = c
	return
f:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	h = ad
	goto g
h:
	n = C
	goto i
j:
	if n != 0 {
		z = g
		e = v
		F = n
		goto s
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	if w&4 != 0 {
		goto a
	}
	d = w
	o = w & 40
	goto k
l:
	if o != 0 {
		y = g
		goto q
	}
	ah = base.B2i32(d&2 == 0)
	if d&2 == 0 {
		goto a
	}
	x = ah
	goto m
n:
	E = 1
	m.StepsLeft = c - 1
	Fn2493(m, b, E)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == E {
		q = x
		r = d
		s = o
		t = 0
		goto c
	}
	goto o
p:
	m.StepsLeft = c
	return
r:
	if 69 < uint32(y) {
		goto a
	}
	if d&32 == 0 {
		goto M
	}
N:
	am = d&62016 | 4
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(am)
	m.StepsLeft = c
	return
M:
	j = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_lt(j, float64(-9.223372036854775e+18)) == 0 {
		goto O
	}
	k = int64(-9223372036854775807 - 1)
P:
	if k == 9223372036854775807 {
		goto a
	}
	if base.F64_ne(base.F64_convert_i64_s(k), j) != 0 {
		goto a
	}
	N = 0
	if base.B2i32(k == N)&base.B2i32(base.I64_reinterpret_f64(j) < N) != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	goto N
O:
	if base.F64_gt(j, float64(9.223372036854775e+18)) != 0 {
		goto a
	}
	k = base.I64_trunc_sat_f64_s(j)
	goto P
t:
	if z != 66 {
		goto a
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	i = G
	f = G & 2
	goto u
v:
	H = f
	goto w
x:
	ar = i & 45
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ar)
	I = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	p = I
	goto C
y:
	m.StepsLeft = c - 1
	at = Fn2347(m, b, 32, 0)
	a = m.M
	c = m.StepsLeft
	J = 1
	au = m.G1
	if au == J {
		q = i
		r = e
		s = f
		t = J
		goto c
	}
	A = at
	goto z
A:
	if A != 0 {
		goto J
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = aw
	goto B
D:
	m.StepsLeft = c - 1
	Fn2757(m, p, b)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		q = p
		r = e
		s = f
		t = 2
		goto c
	}
	goto E
F:
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(L)
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	aB = aA&64977 | 514
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aB)
	if e == L {
		goto b
	}
	goto G
H:
	m.StepsLeft = c - 1
	aD = Fn2438(m, b, e)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		q = p
		r = e
		s = f
		t = 3
		goto c
	}
	goto I
K:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(aH)
	goto b
L:
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+16)))
	aK = aJ & 65491
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(aK)
	goto a
}
func Fn2865(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, Y, Z, aa, ab, ac, g, ad, ae, af, ag, ah, ai, d, e, H int32
	var I, J, K, aj, ak, al, am, an, ao, ap, k, aq, ar, L, N, as int32
	var O, at, au, P, Q, b, l, R, s, C, av, aw, t, n, ax, S int32
	var ay, az, h, aA, o, p, aB, aC, u, aD, aE, T, aF, U, aG, v int32
	var aH, aI, aJ, q, aK, V, aL, aM, aN, aO, r, aP, aQ, D, E, F int32
	var W, aR, G, X, aS, aT, w, aU, x, y, z, A, B, aV, aW, aX int32
	var aY, aZ, a0, i, a1, a2, a3 int32
	var a4, a5, j int64
	f = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	d = l0
	e = l1
	H = f
	I = f
	J = f
	K = f
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	k = f
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	b = H
	l = I
	R = f
	s = J
	C = K
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	t = l
	n = s
k:
	ax = m.G1
	S = 0
	if base.B2i32(ax == S)|base.B2i32(k == S) != 0 {
		goto l
	}
	h = t
m:
	aA = m.G1
	if aA == 0 {
		goto n
	}
o:
	o = h
	p = n
c:
	aB = m.G1
	if aB == 0 {
		goto p
	}
	u = e
q:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	U = u
s:
	aG = m.G1
	if aG != 0 {
		goto t
	}
	v = b + 8
u:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(k == 2) != 0 {
		goto v
	}
	q = o
w:
	aK = m.G1
	if aK == 0 {
		goto x
	}
	G = d
	X = v
y:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(k == 3) != 0 {
		goto z
	}
A:
	w = q
b:
	aU = m.G1
	if aU == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 24
	ac = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+20))
	d = ad
	e = ae
	H = af
	I = ag
	J = ai
	K = ah
	goto e
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = B
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = A
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 24
	m.StepsLeft = c
	return 0
f:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	k = ap
	goto g
h:
	ar = m.G0
	L = ar + -64
	m.G0 = L
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = as
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = at
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	P = *(*int32)(unsafe.Add(a, uint32(au)+64))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	b = L
	l = O
	R = base.B2i32(Q == 0)
	s = Q
	C = P
	goto i
j:
	if R != 0 {
		o = l
		p = s
		goto c
	}
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(l)+48)))
	a5 = int64(*(*int32)(unsafe.Add(a, uint32(l)+36)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4 * a5
	aw = *(*int32)(unsafe.Add(a, uint32(s)+40))
	t = b + 8
	n = aw
	goto k
l:
	m.StepsLeft = c - 1
	ay = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, C, 11, t)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		x = d
		y = e
		z = t
		A = n
		B = 0
		goto a
	}
	h = ay
	goto m
n:
	if h == 12 {
		o = h
		p = n
		goto c
	}
	if h != 0 {
		w = h
		goto b
	}
	goto o
p:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	u = b + 8
	goto q
r:
	m.StepsLeft = c - 1
	aE = Fn2368(m, u, 2147483647)
	a = m.M
	c = m.StepsLeft
	T = 1
	aF = m.G1
	if aF == T {
		x = d
		y = u
		z = o
		A = p
		B = T
		goto a
	}
	U = aE
	goto s
t:
	v = U
	goto u
v:
	m.StepsLeft = c - 1
	aI = Fn2405(m, v)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		x = d
		y = v
		z = o
		A = p
		B = 2
		goto a
	}
	q = aI
	goto w
x:
	if q == 0 {
		goto C
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	r = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	if aP != 0 {
		w = q
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+108))
	*(*int32)(unsafe.Add(a, uint32(r)+108)) = aQ + 1
	D = *(*int32)(unsafe.Add(a, uint32(r)+96))
	if D != 0 {
		goto D
	}
	W = D
E:
	aR = *(*int32)(unsafe.Add(a, uint32(r)+228))
	G = aR
	X = W
	goto y
C:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = int32(*(*uint16)(unsafe.Add(a, uint32(V)+24)))
	aM = aL & 65533
	*(*uint16)(unsafe.Add(a, uint32(V)+24)) = uint16(aM)
	w = 0
	goto b
D:
	E = D
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = 1
	F = *(*int32)(unsafe.Add(a, uint32(E)+48))
	if F != 0 {
		E = F
		goto F
	}
	W = F
	goto E
z:
	m.StepsLeft = c - 1
	Fn2607(m, G, 0)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		x = G
		y = X
		z = q
		A = p
		B = 3
		goto a
	}
	goto A
B:
	m.G0 = b - -64
	m.StepsLeft = c
	return w
}
func Fn2883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, Y, Z, aa, ab, ac, c, ad, ae, af, ag, ah, ai, aj, ak, i int32
	var j, g, o, h, p, D, t, al, am, an, ao, ap, aq, ar, q, as int32
	var at, u, au, E, F, v, av, G, aw, ax, w, ay, k, H, az, aA int32
	var d, aB, e, x, aC, aD, aE, aF, I, aG, aH, aI, y, r, aJ, aK int32
	var aL, l, n, aM, J, aN, K, aO, aP, aQ, L, aR, aS, N, O, aT int32
	var z, A, B, C, aU, aV, aW, aX, aY, aZ, f, a0, a1, a2 int32
	var a3, P, a4, a5, Q, a6, R, a7, S, a8, T, a9, U, ba, V, bb int64
	var bc, bd, be, bf, bg, bh, bi int64
	var W, X float64
	s = 0
	Y = m.G1
	if Y == 2 {
		goto b
	}
	i = l0
	j = l1
	g = l2
	o = l3
	h = l4
	p = l5
	D = s
	t = s
c:
	al = m.G1
	if al == 2 {
		goto d
	}
	q = s
e:
	as = m.G1
	if as == 0 {
		goto f
	}
	u = D
g:
	au = m.G1
	if au|u == 0 {
		goto h
	}
	v = u
i:
	av = m.G1
	G = 0
	if base.B2i32(av == G)|base.B2i32(q == G) != 0 {
		goto j
	}
	w = i
k:
	ay = m.G1
	if ay == 0 {
		goto l
	}
	k = w
	H = v
m:
	az = m.G1
	if az == 0 {
		goto n
	}
	y = H
	r = t
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	l = k
	n = y
q:
	aM = m.G1
	if n != 0 {
		goto r
	}
	J = 1
s:
	if J != 0 {
		goto t
	}
u:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(q == 2) != 0 {
		goto v
	}
	N = n
w:
	O = N
x:
	aT = m.G1
	if aT == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 32
	ac = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = ad
	j = ak
	g = ae
	o = af
	h = ag
	p = ah
	D = ai
	t = aj
	goto c
a:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = C
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = B
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 32
	m.StepsLeft = b
	return 0
d:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	q = ar
	goto e
f:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	u = base.B2i32(at != 7)
	goto g
h:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	F = base.B2i32(E == 7)
	if E == 7 {
		k = i
		H = F
		goto m
	}
	v = F
	goto i
j:
	m.StepsLeft = b - 1
	aw = Fn2886(m, i, j, g, o, h, p)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		z = i
		A = v
		B = t
		C = 0
		goto a
	}
	w = aw
	goto k
l:
	m.StepsLeft = b
	return w
n:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	d = aA + g
	a3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	P = 48
	a4 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	a5 = int64(*(*uint8)(unsafe.Add(a, uint32(d))))
	Q = 56
	a6 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	R = 40
	a7 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	S = 32
	a8 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	T = 24
	a9 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	U = 16
	ba = int64(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	V = 8
	W = base.F64_reinterpret_i64(a4 + (a3<<(uint(P)%64) | a5<<(uint(Q)%64) | a6<<(uint(R)%64) | a7<<(uint(S)%64) | a8<<(uint(T)%64) | a9<<(uint(U)%64) | ba<<(uint(V)%64)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	e = aB + h
	bb = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	bc = int64(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	bd = int64(*(*uint8)(unsafe.Add(a, uint32(e))))
	be = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	bf = int64(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	bg = int64(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	bh = int64(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	bi = int64(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	X = base.F64_reinterpret_i64(bc + (bb<<(uint(P)%64) | bd<<(uint(Q)%64) | be<<(uint(R)%64) | bf<<(uint(S)%64) | bg<<(uint(T)%64) | bh<<(uint(U)%64) | bi<<(uint(V)%64)))
	if base.F64_lt(W, X) != 0 {
		goto z
	}
	if base.F64_gt(W, X) == 0 {
		goto A
	}
	x = 1
B:
	aC = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if aF != 0 {
		goto C
	}
	I = x
D:
	m.StepsLeft = b
	return I
A:
	aG = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+28))
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH)+6)))
	y = 0
	r = base.B2i32(uint32(aI) < 2)
	goto o
z:
	x = -1
	goto B
C:
	I = 0 - x
	goto D
p:
	if r != 0 {
		O = y
		goto x
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+16))
	l = aL
	n = aK
	goto q
r:
	J = aM
	goto s
t:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(q == 1) != 0 {
		goto E
	}
F:
	aP = m.G1
	if aP == 0 {
		goto G
	}
H:
	goto u
E:
	m.StepsLeft = b - 1
	Fn2812(m, p, h, l)
	a = m.M
	b = m.StepsLeft
	K = 1
	aO = m.G1
	if aO == K {
		z = l
		A = n
		B = r
		C = K
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	goto H
v:
	L = 1
	m.StepsLeft = b - 1
	aR = Fn2796(m, o, g, l, L)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == L {
		z = l
		A = n
		B = r
		C = 2
		goto a
	}
	N = aR
	goto w
y:
	m.StepsLeft = b
	return O
}
func Fn3078(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bd, be, bf, bg, bh, g, bi, bj, bk, bl, bm, bn, bo, bp, bq int32
	var G, c, X, Y, Z, aa, ab, ac, ad, br, bs, bt, bu, bv, bw, bx int32
	var ae, by, bz, af, H, o, bA, w, bB, bC, ag, bD, ah, ai, x, aj int32
	var ak, p, q, al, bE, am, an, y, I, r, bF, ao, n, bG, bH, ap int32
	var J, bI, aq, ar, bJ, bK, bL, bM, as, at, K, bN, au, bO, z, A int32
	var B, bP, bQ, av, L, aw, ax, bR, ay, bS, bT, bU, h, s, C, bV int32
	var bW, bX, f, az, D, aA, bY, aB, aC, N, bZ, aD, aE, O, b0, aF int32
	var P, b1, aG, aH, Q, b2, aI, aJ, R, b3, aK, S, b4, aL, aM, aN int32
	var T, b5, aO, i, j, b6, b7, u, b8, U, E, aP, V, aQ, e, W int32
	var aR, aS, aT, aU, aV, aW, aX, aY, aZ, b9, a0, t, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, k, cj, ck, cl, a1 int32
	var v, F, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, d, bc int64
	l = 0
	bd = m.G1
	if bd == 2 {
		goto i
	}
	G = l0
	c = l1
	X = l
	Y = l
	Z = l
	aa = l
	ab = l
	ac = l
	ad = l
j:
	br = m.G1
	if br == 2 {
		goto k
	}
	ae = l
l:
	by = m.G1
	if by == 0 {
		goto m
	}
	H = Z
	o = aa
n:
	bA = m.G1
	if bA == 0 {
		goto o
	}
	ah = H
	ai = ab
	x = ad
p:
	aj = X
	ak = Y
	p = ah
	q = ai
	al = ac
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = m.G1
	if bE == 0 {
		goto r
	}
	y = aj
	I = ak
	r = al
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	K = I
u:
	bN = m.G1
	au = 0
	if base.B2i32(bN == au)|base.B2i32(ae == au) != 0 {
		goto v
	}
w:
	z = K
	A = q
	B = r
f:
	bP = m.G1
	if bP == 0 {
		goto x
	}
	av = z
y:
	L = av
	aw = A
	ax = B
z:
	bR = m.G1
	if bR == 0 {
		goto A
	}
B:
	bS = m.G1
	if bS == 0 {
		goto C
	}
d:
	cc = m.G1
	if cc == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
i:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 36
	bh = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+32))
	G = bi
	c = bj
	X = bq
	Y = bk
	Z = bl
	aa = bm
	ab = bn
	ac = bo
	ad = bp
	goto j
F:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = y
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 36
	m.StepsLeft = b
	return
k:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ae = bx
	goto l
m:
	bz = m.G0
	af = bz - 16
	m.G0 = af
	H = base.B2i32(c == 0)
	o = af
	goto n
o:
	if H != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bB == 48 {
		goto G
	}
	ag = 0
H:
	bD = 156
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bD)
	ah = w - 1
	ai = w
	x = ag
	goto p
G:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	ag = base.B2i32(bC&223 == 88)
	goto H
r:
	am = p + 1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	y = am
	I = an
	r = base.B2i32(an == 95)
	goto s
t:
	if r == 0 {
		goto I
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if x == 0 {
		goto J
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[25]))))
	if bK&8 == 0 {
		goto g
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+uint32(_consts[25]))))
	as = bM & 8
	if as != 0 {
		z = as
		A = q
		B = r
		goto f
	}
g:
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	K = at
	goto u
I:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(I)
	ao = q + 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bG = base.B2i32(n == 46)
	if n == 46 {
		J = bG
		goto h
	}
	bH = base.B2i32(n == 101)
	if n == 101 {
		J = bH
		goto h
	}
	ap = base.B2i32(n != 69)
	if n != 69 {
		L = n
		aw = ao
		ax = ap
		goto z
	}
	J = ap
h:
	bI = 154
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bI)
	z = n
	A = ao
	B = J
	goto f
J:
	if uint32((aq-58)&255) < 246 {
		goto g
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	bJ = base.B2i32(uint32((ar-58)&255) < 246)
	if uint32((ar-58)&255) < 246 {
		goto g
	}
	z = bJ
	A = q
	B = r
	goto f
v:
	m.StepsLeft = b - 1
	Fn2346(m, G, 25373061, o)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		goto F
	}
	goto w
x:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	av = bQ
	goto y
A:
	ay = L & 255
	if ay != 0 {
		aj = ay
		ak = L
		p = y
		q = aw
		al = ax
		goto q
	}
	goto B
C:
	if x != 0 {
		goto K
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bU != 156 {
		goto d
	}
L:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = 0
	v = 0
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if C == 45 {
		goto M
	}
	switch C - 43 {
	case 0:
		goto N
	default:
		U = h
		E = C
		a2 = v
	case 5:
		goto O
	}
P:
	if uint32((E-58)&255) < 246 {
		t = s
		goto c
	}
	if E&255 == 48 {
		goto Q
	}
	e = U
	W = E
R:
	if 10 <= uint32((W-48)&255) {
		d = v
		goto a
	}
	a3 = base.I64_extend_i32_u(W) & 15
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if 9 < uint32((aR-48)&255) {
		d = a3
		goto a
	}
	a4 = a3*10 + base.I64_extend_i32_u(aR)&15
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if 9 < uint32((aS-48)&255) {
		d = a4
		goto a
	}
	a5 = a4*10 + base.I64_extend_i32_u(aS)&15
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if 9 < uint32((aT-48)&255) {
		d = a5
		goto a
	}
	a6 = a5*10 + base.I64_extend_i32_u(aT)&15
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if 9 < uint32((aU-48)&255) {
		d = a6
		goto a
	}
	a7 = a6*10 + base.I64_extend_i32_u(aU)&15
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if 9 < uint32((aV-48)&255) {
		d = a7
		goto a
	}
	a8 = a7*10 + base.I64_extend_i32_u(aV)&15
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if 9 < uint32((aW-48)&255) {
		d = a8
		goto a
	}
	a9 = a8*10 + base.I64_extend_i32_u(aW)&15
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if 9 < uint32((aX-48)&255) {
		d = a9
		goto a
	}
	ba = a9*10 + base.I64_extend_i32_u(aX)&15
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if 9 < uint32((aY-48)&255) {
		d = ba
		goto a
	}
	bb = ba*10 + base.I64_extend_i32_u(aY)&15
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if 9 < uint32((aZ-48)&255) {
		d = bb
		goto a
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if uint32((b9-48)&255) < 10 {
		t = s
		goto c
	}
	d = bb*10 + base.I64_extend_i32_u(aZ)&15
a:
	if 2147483647 < d+a2 {
		t = s
		goto c
	}
	if C == 45 {
		goto S
	}
	bc = d
T:
	a0 = base.I32_wrap_i64(bc)
U:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = a0
	t = 1
c:
	if t == 0 {
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = cb | 2048
	goto d
K:
	bT = 156
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bT)
	goto L
e:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	U = u
	E = b8
	a2 = F
	goto P
M:
	u = h + 1
	F = -1
	goto e
N:
	u = h + 1
	F = v
	goto e
O:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if bV|32 != 120 {
		u = h
		F = v
		goto e
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+uint32(_consts[25]))))
	if bX&8 == 0 {
		u = h
		F = v
		goto e
	}
	f = h
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = f + 1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	if D == 48 {
		f = az
		goto V
	}
	aA = 0
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(D)+uint32(_consts[25]))))
	if bY&8 == aA {
		i = aA
		j = s
		goto b
	}
	aB = 1
	aC = (int32(uint32(base.I32_extend8_s(D<<(uint(aB)%32)))>>7)&9 + D) & 15
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[25]))))
	if bZ&8 == 0 {
		i = aC
		j = aB
		goto b
	}
	aD = 4
	aE = (int32(uint32(base.I32_extend8_s(N<<1))>>7)&9+N)&15 | aC<<(uint(aD)%32)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(f+aD))))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[25]))))
	if b0&8 == 0 {
		goto W
	}
	aF = (int32(uint32(base.I32_extend8_s(O<<1))>>7)&9+O)&15 | aE<<4
	P = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[25]))))
	if b1&8 == 0 {
		i = aF
		j = 3
		goto b
	}
	aG = 4
	aH = (int32(uint32(base.I32_extend8_s(P<<1))>>7)&9+P)&15 | aF<<(uint(aG)%32)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(f+6))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[25]))))
	if b2&8 == 0 {
		i = aH
		j = aG
		goto b
	}
	aI = 7
	aJ = (int32(uint32(base.I32_extend8_s(Q<<1))>>(uint(aI)%32))&9+Q)&15 | aH<<4
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f+aI))))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[25]))))
	if b3&8 == 0 {
		goto X
	}
	aK = (int32(uint32(base.I32_extend8_s(R<<1))>>7)&9+R)&15 | aJ<<4
	a1 = 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(f+a1))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+uint32(_consts[25]))))
	if b4&a1 == 0 {
		i = aK
		j = 6
		goto b
	}
	aL = 7
	aM = 9
	aN = (int32(uint32(base.I32_extend8_s(S<<1))>>(uint(aL)%32))&aM+S)&15 | aK<<4
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f+aM))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[25]))))
	if b5&8 == 0 {
		i = aN
		j = aL
		goto b
	}
	aO = aN << 4
	if aO < 0 {
		t = s
		goto c
	}
	i = aO | (int32(uint32(base.I32_extend8_s(T<<1))>>7)&9+T)&15
	j = 8
b:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(az+j+1))))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(b6)+uint32(_consts[25]))))
	if b7&8 == 0 {
		a0 = i
		goto U
	}
	t = s
	goto c
W:
	i = aE
	j = 2
	goto b
X:
	i = aJ
	j = 5
	goto b
Q:
	aP = U
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = aP + 1
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if aQ == 48 {
		aP = V
		goto Y
	}
	e = V
	W = aQ
	goto R
S:
	bc = 0 - d
	goto T
D:
	m.G0 = o + 16
	goto E
}
func Fn3306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, ai, aj, ak, al, am, e, an, ao, ap, aq, ar, as, at, au, av int32
	var aw, g, c, d, y, z, A, B, C, D, Q, ax, ay, az, aA, aB int32
	var aC, aD, j, aE, R, n, E, aF, aG, F, aH, G, S, k, H, aI int32
	var T, aJ, aK, l, aL, U, V, aM, aN, I, aO, J, W, o, K, aP int32
	var aQ, X, aR, p, aS, Y, h, i, aT, aU, aV, Z, L, q, aW, r int32
	var s, aa, ab, ac, ad, ae, aX, N, O, af, aY, aZ, a0, a1, ag, ah int32
	var a2, a3, t, u, v, w, x, a4, a5, a6, a7, a8, a9, f, ba, bb int32
	var bc int32
	_ = aZ
	P = 0
	ai = m.G1
	if ai == 2 {
		goto f
	}
	g = l0
	c = l1
	d = l2
	y = l3
	z = l4
	A = l5
	B = l6
	C = l7
	D = l8
	Q = P
g:
	ax = m.G1
	if ax == 2 {
		goto h
	}
	j = P
i:
	aE = m.G1
	if aE == 0 {
		goto j
	}
	n = D
	E = Q
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	k = n
	H = E
m:
	aI = m.G1
	T = 0
	if base.B2i32(aI == T)|base.B2i32(j == T) != 0 {
		goto n
	}
	l = H
o:
	aL = m.G1
	if aL == 0 {
		goto p
	}
	U = k
	V = l
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	o = U
	K = V
s:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	p = K
u:
	aS = m.G1
	if p != 0 {
		goto v
	}
	Y = 1
w:
	if Y == 0 {
		L = o
		q = p
		goto d
	}
	h = o
	i = p
a:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
	Z = i
y:
	L = h
	q = Z
d:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	N = c
	O = d
	af = L
A:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
C:
	a1 = m.G1
	if a1 == 0 {
		goto D
	}
c:
	m.StepsLeft = b
	return
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 40
	am = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+20))
	as = *(*int32)(unsafe.Add(a, uint32(e)+24))
	at = *(*int32)(unsafe.Add(a, uint32(e)+28))
	au = *(*int32)(unsafe.Add(a, uint32(e)+32))
	av = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = an
	c = aw
	d = ao
	y = ap
	z = aq
	A = ar
	B = as
	C = at
	D = au
	Q = av
	goto g
b:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = x
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = w
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 40
	m.StepsLeft = b
	return
h:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	j = aD
	goto i
j:
	R = *(*int32)(unsafe.Add(a, uint32(g)+40))
	if R != 0 {
		goto c
	}
	n = base.B2i32(D == 0)
	E = R
	goto k
l:
	if n != 0 {
		U = n
		V = E
		goto q
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	F = aG & 2
	if F != 0 {
		h = d
		i = F
		goto a
	}
	if c != 0 {
		goto E
	}
	S = F
F:
	k = c
	H = S
	goto m
E:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	G = aH & 2
	if G != 0 {
		h = c
		i = G
		goto a
	}
	S = G
	goto F
n:
	m.StepsLeft = b - 1
	aJ = Fn2549(m, g, d)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		t = c
		u = d
		v = k
		w = H
		x = 0
		goto b
	}
	l = aJ
	goto o
p:
	if l == 0 {
		h = k
		i = l
		goto a
	}
	L = k
	q = l
	goto d
r:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	I = aN & 2
	if I != 0 {
		h = c
		i = I
		goto a
	}
	if d != 0 {
		goto G
	}
	W = I
H:
	o = d
	K = W
	goto s
G:
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	J = aO & 2
	if J != 0 {
		h = d
		i = J
		goto a
	}
	W = J
	goto H
t:
	m.StepsLeft = b - 1
	aQ = Fn2549(m, g, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	aR = m.G1
	if aR == X {
		t = c
		u = d
		v = o
		w = K
		x = X
		goto b
	}
	p = aQ
	goto u
v:
	Y = aS
	goto w
x:
	m.StepsLeft = b - 1
	aU = Fn2549(m, g, h)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		t = c
		u = d
		v = h
		w = i
		x = 2
		goto b
	}
	Z = aU
	goto y
z:
	m.StepsLeft = b - 1
	r = Fn3214(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn3214(m, c)
	a = m.M
	b = m.StepsLeft
	if r < 65 {
		goto e
	}
	if s < 65 {
		goto e
	}
	aa = 67
	if 66 < uint32(s) {
		goto I
	}
	ab = 65
J:
	if 66 < uint32(r) {
		goto K
	}
	ac = ab
L:
	ae = ac
M:
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = aX
	O = ae
	af = r
	goto A
e:
	if s < 65 {
		goto N
	}
	ad = s
O:
	ae = ad | 64
	goto M
I:
	ab = aa
	goto J
K:
	ac = aa
	goto L
N:
	ad = r
	goto O
B:
	m.StepsLeft = b - 1
	aZ = Fn3080(m, N, y, A, B, z, q, -2)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		t = N
		u = O
		v = af
		w = q
		x = 3
		goto b
	}
	goto C
D:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+108))
	if ah <= 0 {
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(ag)+104))
	a3 = (O | C) & 255
	*(*uint16)(unsafe.Add(a, uint32(a2+ah*20-18))) = uint16(a3)
	goto c
}
func Fn3369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn2346(m, g, 25261991, e)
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
	Fn2346(m, g, 25296234, w)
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
	Fn3356(m, g, n, y, z, 0)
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
func Fn3377(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1457
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1458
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
	aG = Fn2501(m, u, d)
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
	Fn3423(m, g, f, d, e)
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1457
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1458
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	aO = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(aO)
	v = c + 4
	goto C
D:
	m.StepsLeft = b - 1
	aQ = Fn2501(m, v, f)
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
	Fn3423(m, g, d, f, e)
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
	Fn3377(m, g, w)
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
func Fn3577(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aq, ar, as, at, au, p, av, aw, ax, ay, az, f, u, q, P int32
	var Q, aA, aB, aC, aD, aE, aF, aG, g, aH, aI, B, aJ, aK, c, C int32
	var aL, R, aM, aN, d, aO, h, aP, aQ, v, aR, D, aS, aT, S, aU int32
	var w, aV, aW, aX, aY, aZ, a0, T, U, E, a1, a2, a3, F, a4, a5 int32
	var x, a6, a7, y, a8, a9, ba, G, bb, bc, bd, be, bf, V, W, X int32
	var H, bg, bh, z, bi, bj, bk, I, Y, bl, Z, bm, bn, bo, bp, bq int32
	var aa, br, bs, i, J, bt, bu, bv, bw, bx, by, bz, K, bA, bB, ab int32
	var bC, r, ac, ad, bD, ae, bE, bF, bG, bH, bI, L, bJ, af, bK, e int32
	var N, bL, bM, bN, bO, ag, bP, ah, O, bQ, ai, bR, bS, aj, ak, s int32
	var bT, al, am, an, ao, bU, bV, bW, bX, bY, bZ, ap, b0, b1, b2, b3 int32
	var b4, j, k, l, n, o, b5, b6, b7, b8, b9, ca, t, cb, cc, cd int32
	_, _ = bc, be
	A = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	f = l0
	u = l1
	q = l2
	P = A
	Q = A
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	g = A
i:
	aH = m.G1
	if aH == 0 {
		goto j
	}
	c = P
	C = Q
k:
	aL = m.G1
	R = 0
	if base.B2i32(aL == R)|base.B2i32(g == R) != 0 {
		goto l
	}
	d = q
m:
	aO = m.G1
	if aO != 0 {
		goto n
	}
	h = base.B2i32(d == 0)
o:
	aP = m.G1
	if aP == 0 {
		goto p
	}
	v = f
q:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	S = v
s:
	aU = m.G1
	if aU != 0 {
		goto t
	}
	w = base.B2i32(c == 0)
u:
	aV = m.G1
	if aV == 0 {
		goto v
	}
	E = w
w:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	a3 = m.G1
	if a3 == 0 {
		goto c
	}
	F = E
d:
	a4 = m.G1
	if a4 == 0 {
		goto z
	}
	x = F
A:
	a6 = m.G1
	if a6 == 0 {
		goto B
	}
	y = x
C:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	G = c
E:
	bb = m.G1
	if bb == 0 {
		goto F
	}
	W = y
G:
	X = W
	H = G
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	z = X
J:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
L:
	bk = m.G1
	if bk == 0 {
		goto c
	}
	I = z
	Y = H
M:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
c:
	b4 = m.G1
	if b4 == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(p)+16))
	az = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f = av
	u = az
	q = aw
	P = ax
	Q = ay
	goto g
a:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = o
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = C
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 20
	m.StepsLeft = b
	return
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	g = aG
	goto i
j:
	aI = m.G0
	B = aI - 16
	m.G0 = B
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = q
	c = aK
	C = B
	goto k
l:
	m.StepsLeft = b - 1
	aM = Fn2364(m, c, u, q)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		j = f
		k = u
		l = q
		n = c
		o = 0
		goto a
	}
	d = aM
	goto m
n:
	h = u
	goto o
p:
	if h != 0 {
		I = f
		Y = c
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 1
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	v = aQ
	goto q
r:
	D = 1
	m.StepsLeft = b - 1
	aS = Fn2350(m, v, d, -1, D, -1)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == D {
		j = v
		k = h
		l = d
		n = c
		o = D
		goto a
	}
	S = aS
	goto s
t:
	w = S
	goto u
v:
	if w != 0 {
		F = w
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(aW) <= uint32(d) {
		goto Q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(aX) <= uint32(d) {
		goto R
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(d) < uint32(aZ)) {
		a0 = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = a0
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		goto c
	}
Q:
	T = *(*int32)(unsafe.Add(a, uint32(c)+552))
	U = base.B2i32(T == 0)
	if T == 0 {
		F = U
		goto d
	}
	E = U
	goto w
R:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	goto c
x:
	m.StepsLeft = b - 1
	Fn2274(m, c, d)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		j = E
		k = h
		l = d
		n = c
		o = 2
		goto a
	}
	goto y
z:
	a5 = *(*int32)(unsafe.Add(a, _consts[26]))
	x = base.B2i32(a5 == 0)
	goto A
B:
	if x != 0 {
		X = x
		H = c
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[27]))
	y = a7
	goto C
D:
	m.StepsLeft = b - 1
	a9 = m.T0[y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		j = y
		k = h
		l = d
		n = c
		o = 3
		goto a
	}
	G = a9
	goto E
F:
	bc = 28484600
	bd = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = bd - G
	be = 28484636
	bf = *(*int32)(unsafe.Add(a, _consts[29]))
	V = bf - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = V
	W = V
	goto G
I:
	bh = *(*int32)(unsafe.Add(a, _consts[30]))
	z = bh
	goto J
K:
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		j = z
		k = h
		l = d
		n = H
		o = 4
		goto a
	}
	goto L
N:
	Z = 0
	bm = m.G1
	if bm == 2 {
		goto S
	}
	i = I
	J = Z
T:
	bt = m.G1
	if bt == 2 {
		goto U
	}
	K = Z
V:
	bA = m.G1
	bB = m.G1
	if bB != 0 {
		goto W
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+17)))
	r = ab
	ac = base.B2i32(bC&144 == 0)
X:
	if ac != 0 {
		goto Y
	}
	ad = 1
Z:
	if ad != 0 {
		goto aa
	}
ab:
	bH = m.G1
	if bH == 0 {
		goto ac
	}
ad:
	L = r
ae:
	bJ = m.G1
	if bJ == 0 {
		goto af
	}
	e = i
	N = L
ag:
	bL = m.G1
	if bL == 0 {
		goto ah
	}
	O = N
ai:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(K == 1) != 0 {
		goto aj
	}
ak:
	bS = m.G1
	if bS == 0 {
		goto al
	}
b:
	b3 = m.G1
	if b3 == 1 {
		j = I
		k = h
		l = d
		n = Y
		o = 5
		goto a
	}
	goto c
S:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 8
	bq = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(aa)))
	bs = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	i = br
	J = bs
	goto T
e:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ao
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = am
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = an
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 8
	goto b
U:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	K = bz
	goto V
W:
	r = J
	ac = J
	goto X
Y:
	ad = bA
	goto Z
aa:
	bD = m.G1
	ae = 0
	if base.B2i32(bD == ae)|base.B2i32(K == ae) != 0 {
		goto am
	}
an:
	bF = m.G1
	if bF == 0 {
		goto ao
	}
	goto ab
am:
	m.StepsLeft = b - 1
	Fn2351(m, r)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		am = i
		an = r
		ao = 0
		goto e
	}
	goto an
ao:
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	L = bG
	goto ae
ac:
	bI = 1
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(bI)
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 7
	af = *(*int32)(unsafe.Add(a, uint32(L)+20))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(af)+83)))
	e = af
	N = bK
	goto ag
ah:
	if N != 0 {
		goto b
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+84)))
	if bM != 0 {
		goto b
	}
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+83)) = uint8(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if 0 < bO {
		goto ap
	}
aq:
	ag = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+332)) = uint16(ag)
	bP = *(*int32)(unsafe.Add(a, uint32(e)+328))
	*(*int32)(unsafe.Add(a, uint32(e)+328)) = bP + 1
	ah = *(*int32)(unsafe.Add(a, uint32(e)+288))
	if ah == ag {
		goto b
	}
	O = ah
	goto ai
ap:
	*(*int32)(unsafe.Add(a, uint32(e)+320)) = 1
	goto aq
aj:
	m.StepsLeft = b - 1
	Fn2346(m, O, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bR = m.G1
	if bR == ai {
		am = e
		an = O
		ao = ai
		goto e
	}
	goto ak
al:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+288))
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = 7
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+164))
	if ak == 0 {
		goto b
	}
	s = ak
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 7
	bT = *(*int32)(unsafe.Add(a, uint32(s)+40))
	*(*int32)(unsafe.Add(a, uint32(s)+40)) = bT + 1
	al = *(*int32)(unsafe.Add(a, uint32(s)+164))
	if al != 0 {
		s = al
		goto ar
	}
	goto b
O:
	m.G0 = C + 16
	goto P
}
func Fn3797(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, ae, af, ag, ah, ai, d, aj, ak, al, am, an, ao, ap, aq, p int32
	var c, j, H, I, J, K, L, ar, as, at, au, av, aw, ax, N, ay int32
	var O, P, z, A, Q, R, az, aA, S, s, k, T, B, aB, U, aC int32
	var l, t, aD, aE, aF, aG, V, W, C, aH, u, D, aI, X, aJ, aK int32
	var E, aL, aM, Y, f, q, aN, F, aO, aP, Z, g, G, aa, v, aQ int32
	var aR, aS, aT, n, ab, ac, r, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var e, a3, a4, a5 int32
	var a6, a7, h, ad, a8, w, o, x, y, a9 int64
	i = 0
	ae = m.G1
	if ae == 2 {
		goto f
	}
	p = l0
	c = l1
	j = l2
	h = l3
	H = i
	I = i
	J = i
	K = i
	L = i
	ad = 0
g:
	ar = m.G1
	if ar == 2 {
		goto h
	}
	N = i
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	z = H
	A = I
	Q = J
	R = L
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	w = ad
m:
	S = z
	s = A
	k = Q
	T = K
	B = R
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = m.G1
	if aB == 0 {
		goto o
	}
	l = S
	t = T
p:
	aD = m.G1
	if aD == 0 {
		goto q
	}
	u = k
	D = t
r:
	aI = m.G1
	X = 0
	if base.B2i32(aI == X)|base.B2i32(N == X) != 0 {
		goto s
	}
	E = l
t:
	aL = m.G1
	if aL == 0 {
		goto u
	}
	Y = u
v:
	f = Y
	q = D
a:
	aN = m.G1
	if aN == 0 {
		goto w
	}
x:
	aP = m.G1
	if aP == 0 {
		goto y
	}
	ac = j
z:
	r = ac
d:
	aU = m.G1
	if aU == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 48
	ai = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a6 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	an = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a7 = *(*int64)(unsafe.Add(a, uint32(d)+40))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = aj
	c = aq
	j = ak
	h = a6
	H = al
	I = am
	J = an
	K = ao
	L = ap
	ad = a7
	goto g
B:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = B
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = w
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 48
	m.StepsLeft = b
	return 0
h:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	N = ax
	goto i
j:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = base.B2i32(O < P)
	A = c + 40
	Q = P
	R = O
	goto k
l:
	if z != 0 {
		a8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
		w = a8
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	r = aA
	goto d
o:
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	aC = *(*int32)(unsafe.Add(a, uint32(U)+4))
	l = U
	t = aC
	goto p
q:
	if t != 0 {
		f = k
		q = t
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(l)+24))
	aE = base.B2i32(w == o)
	if w == o {
		C = aE
		goto e
	}
	aF = base.B2i32(j == 0)
	if j == 0 {
		f = k
		q = aF
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aG == 0 {
		goto C
	}
	W = base.B2i32(o <= h)
	if o <= h {
		f = k
		q = W
		goto a
	}
	C = W
e:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+16))
	u = aH
	D = C
	goto r
C:
	V = base.B2i32(o < h)
	if o < h {
		C = V
		goto e
	}
	f = k
	q = V
	goto a
s:
	m.StepsLeft = b - 1
	aJ = m.T0[u].(func(*base.Module, int32, int32, int32, int64) int32)(m, p, l, j, h)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		goto B
	}
	E = aJ
	goto t
u:
	if E == 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(c)+36))
		Y = aM
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	m.StepsLeft = b
	return E
w:
	F = B + 1
	aO = base.B2i32(F < f)
	if F < f {
		S = aO
		s = s + 4
		k = f
		T = q
		B = F
		goto n
	}
	goto x
y:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if f < 2 {
		r = Z
		goto d
	}
	g = Z
	G = c + 44
	aa = f - 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = *(*int32)(unsafe.Add(a, uint32(G)))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aQ != 0 {
		n = g
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aR != 0 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(v)+24))
	y = *(*int64)(unsafe.Add(a, uint32(g)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if aS == 0 {
		goto E
	}
	if x < y {
		n = g
		goto b
	}
	if y < x {
		goto c
	}
F:
	aT = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if aT != 0 {
		n = g
		goto b
	}
c:
	n = v
b:
	ab = aa - 1
	if ab != 0 {
		g = n
		G = G + 4
		aa = ab
		goto D
	}
	ac = n
	goto z
E:
	if y < x {
		n = g
		goto b
	}
	if y <= x {
		goto F
	}
	goto c
A:
	aV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aV
	a9 = *(*int64)(unsafe.Add(a, uint32(r)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a9
	aW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aW
	m.StepsLeft = b
	return 0
}
func Fn3802(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ab, ac, ad, ae, af, f, ag, ah, ai, aj, ak, b, e, C, D int32
	var E, al, am, an, ao, ap, aq, ar, q, as, F, at, g, d, r, au int32
	var av, aw, s, G, ax, ay, az, j, k, aA, aB, l, aC, H, aD, aE int32
	var t, aF, aG, aH, aI, aJ, I, J, u, K, aK, aL, v, aM, L, aN int32
	var aO, N, w, aP, O, P, n, aQ, Q, R, x, aR, aS, S, y, T int32
	var z, A, U, o, aT, aU, V, p, aV, aW, W, B, X, Y, Z, aa int32
	var aX, aY, aZ, a0, a1, a2, h, a3, a4, a5 int32
	_, _ = aG, aI
	i = 0
	ab = m.G1
	if ab == 2 {
		goto d
	}
	b = l0
	e = l1
	C = i
	D = i
	E = i
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	q = i
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	g = C
	d = D
	r = E
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	j = g
	k = r
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	l = k
m:
	aC = m.G1
	H = 0
	if base.B2i32(aC == H)|base.B2i32(q == H) != 0 {
		goto n
	}
	t = j
o:
	aF = m.G1
	if aF == 0 {
		goto p
	}
	J = l
q:
	u = t
	K = J
r:
	aK = m.G1
	if aK == 0 {
		goto s
	}
	v = K
t:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(q == 1) != 0 {
		goto u
	}
v:
	aO = m.G1
	if aO == 0 {
		goto w
	}
	w = u
b:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	P = w
y:
	n = P
z:
	aQ = m.G1
	if aQ == 0 {
		goto A
	}
a:
	m.StepsLeft = c
	return
d:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 20
	af = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+16))
	b = ag
	e = ah
	C = ak
	D = ai
	E = aj
	goto e
c:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = aa
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Y
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 20
	m.StepsLeft = c
	return
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	q = ar
	goto g
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	at = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g = F
	d = at
	r = base.B2i32(F == 3)
	goto i
j:
	if r != 0 {
		w = g
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if g != av {
		w = g
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+36))
	s = aw << 2
	if s != 0 {
		goto B
	}
C:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ax + ay
	az = *(*int32)(unsafe.Add(a, _consts[26]))
	j = s
	k = base.B2i32(az == 0)
	goto k
B:
	G = 40
	base.MemoryCopy(m, d<<2+b+G, e+G, s)
	goto C
l:
	if k != 0 {
		u = j
		K = k
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, _consts[27]))
	l = aB
	goto m
n:
	m.StepsLeft = c - 1
	aD = m.T0[l].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		Y = j
		Z = l
		aa = 0
		goto c
	}
	t = aD
	goto o
p:
	aG = 28484600
	aH = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, _consts[28])) = aH - t
	aI = 28484636
	aJ = *(*int32)(unsafe.Add(a, _consts[29]))
	I = aJ - 1
	*(*int32)(unsafe.Add(a, _consts[29])) = I
	J = I
	goto q
s:
	aL = *(*int32)(unsafe.Add(a, _consts[30]))
	v = aL
	goto t
u:
	m.StepsLeft = c - 1
	m.T0[v].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	L = 1
	aN = m.G1
	if aN == L {
		Y = u
		Z = v
		aa = L
		goto c
	}
	goto v
w:
	N = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if N <= d {
		goto a
	}
	n = N
	goto z
x:
	O = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(d<<2+b+40))) = e
	P = O
	goto y
A:
	Q = 1
	R = d + Q
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if (n-d)&Q != 0 {
		goto D
	}
	T = x
	z = d
E:
	if n == R {
		goto a
	}
	A = T
	U = n - z
	o = z<<2 + b + 44
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o-4)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	V = aU + 1
	if V < A {
		goto G
	}
	p = V
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	W = aW + 1
	if W < p {
		goto I
	}
	B = W
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B
	X = U - 2
	if X != 0 {
		A = B
		U = X
		o = o + 8
		goto F
	}
	goto a
D:
	aR = *(*int32)(unsafe.Add(a, uint32(b+40+d<<2)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	S = aS + 1
	if S < x {
		goto K
	}
	y = S
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	T = y
	z = R
	goto E
K:
	y = x
	goto L
G:
	p = A
	goto H
I:
	B = p
	goto J
}
func Fn4078(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, au, av, aw, ax, ay, i, az, aA, aB, aC, aD, b, f, T, U int32
	var V, aE, aF, aG, aH, aI, aJ, aK, j, aL, aM, W, H, aN, I, p int32
	var k, d, g, X, aO, aP, J, q, K, e, r, Y, Z, L, aQ, aa int32
	var aR, aS, ab, aT, aU, aV, ac, aW, ad, aX, aY, aZ, ae, s, N, t int32
	var af, u, O, a0, ag, ah, ai, aj, ak, v, w, l, x, a1, n, y int32
	var z, A, a2, a3, a4, al, am, an, P, a5, ao, a6, a7, a8, a9, ba int32
	var ap, bb, bc, Q, aq, bd, be, bf, bg, bh, bi, bj, ar, bk, bl, B int32
	var bm, R, S, bn, as, bo, bp, bq, br, bs, bt, bu, bv, at, bw, bx int32
	var by, bz, bA, C, D, E, F, G, bB, bC, bD, bE, bF, bG, o, bH int32
	var bI, bJ int32
	h = 0
	au = m.G1
	if au == 2 {
		goto d
	}
	b = l0
	f = l1
	T = h
	U = h
	V = h
e:
	aE = m.G1
	if aE == 2 {
		goto f
	}
	j = h
g:
	aL = m.G1
	if aL == 0 {
		goto h
	}
	p = h
	k = T
	d = U
	g = V
	X = h
i:
	aO = m.G1
	aP = m.G1
	if aP != 0 {
		goto j
	}
	if X != 0 {
		v = b
		w = f
		l = k
		x = d
		goto b
	}
	if f < 0 {
		goto k
	}
	q = f
l:
	if b == 0 {
		n = b
		y = q
		z = k
		A = d
		goto c
	}
	K = p&2048 | b&3
	if K != 0 {
		n = b
		y = q
		z = K
		A = d
		goto c
	}
	e = q
	r = K
	Y = base.B2i32(p&16415 != 16389)
m:
	if Y != 0 {
		goto n
	}
	Z = 1
o:
	L = 0
	aQ = m.G1
	if base.B2i32(aQ == L)|base.B2i32(j == L) != 0 {
		goto p
	}
	aa = L
q:
	if aa != 0 {
		goto r
	}
s:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
u:
	aU = m.G1
	if aU == 0 {
		goto v
	}
	ah = b
	ai = e
	aj = r
	ak = d
w:
	v = ah
	w = ai
	l = aj
	x = ak
b:
	a1 = m.G1
	if a1 == 0 {
		goto x
	}
	n = v
	y = w
	z = l
	A = x
c:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
z:
	a4 = m.G1
	if a4 == 0 {
		goto A
	}
	al = n
	am = y
	an = z
	P = A
B:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
D:
	bA = m.G1
	if bA == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 20
	ay = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b = az
	f = aA
	T = aD
	U = aB
	V = aC
	goto e
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = G
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(o))) = C
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = E
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 20
	m.StepsLeft = c
	return 0
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	j = aK
	goto g
h:
	aM = m.G0
	W = aM - 16
	m.G0 = W
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H&8192 != 0 {
		goto F
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b+12)))
	I = aN
G:
	p = H
	k = 2
	d = I
	g = W
	X = base.B2i32(I <= f)
	goto i
F:
	I = int32(uint32(H)>>15) & 127
	goto G
j:
	e = f
	r = k
	Y = p
	goto m
k:
	J = f + d
	if J < 0 {
		v = b
		w = J
		l = k
		x = d
		goto b
	}
	q = J
	goto l
n:
	Z = aO
	goto o
p:
	aa = Z
	goto q
r:
	m.StepsLeft = c - 1
	Fn9565(m, b)
	a = m.M
	c = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		C = b
		D = e
		E = r
		F = d
		G = 0
		goto a
	}
	goto s
t:
	m.StepsLeft = c - 1
	Fn4003(m, b)
	a = m.M
	c = m.StepsLeft
	ab = 1
	aT = m.G1
	if aT == ab {
		C = b
		D = e
		E = r
		F = d
		G = ab
		goto a
	}
	goto u
v:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if aV&32 != 0 {
		goto H
	}
	ad = b + 20
	aX = *(*int32)(unsafe.Add(a, uint32(ad)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX+e<<2)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = aZ
	s = aY
I:
	N = e ^ -1 + d
	if 1073741824 <= uint32(N) {
		al = b
		am = e
		an = s
		P = N
		goto B
	}
	t = N << 2
	if t != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u&8192 != 0 {
		goto L
	}
	O = b + 12
	a0 = *(*int32)(unsafe.Add(a, uint32(O)))
	ag = a0 - 1
	*(*int32)(unsafe.Add(a, uint32(O))) = ag
	ah = O
	ai = ag
	aj = s
	ak = t
	goto w
H:
	ac = b + 12
	aW = *(*int32)(unsafe.Add(a, uint32(ac+e<<2)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	ae = ac
	s = aW
	goto I
J:
	af = ae + e<<2
	base.MemoryCopy(m, af, af+4, t)
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b))) = u&4161536 - 32768 | u&-4161537
	v = b
	w = u
	l = s
	x = t
	goto b
x:
	m.G0 = g + 16
	m.StepsLeft = c
	return l
y:
	m.StepsLeft = c - 1
	Fn5226(m, n)
	a = m.M
	c = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		C = n
		D = y
		E = z
		F = A
		G = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ao = 0
	a6 = m.G1
	if a6 == 2 {
		goto M
	}
	Q = 4
	aq = ao
N:
	bd = m.G1
	if bd == 2 {
		goto O
	}
	ar = ao
P:
	bk = m.G1
	if bk == 0 {
		goto Q
	}
	R = Q
	S = aq
R:
	bn = m.G1
	as = 0
	if base.B2i32(bn == as)|base.B2i32(ar == as) != 0 {
		goto S
	}
T:
	bp = m.G1
	if bp == 0 {
		goto U
	}
V:
	bz = m.G1
	if bz == 1 {
		C = al
		D = am
		E = an
		F = P
		G = 3
		goto a
	}
	goto D
M:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 8
	ba = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(ap)))
	bc = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	Q = bb
	aq = bc
	goto N
W:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(at))) = R
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = S
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 8
	goto V
O:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ar = bj
	goto P
Q:
	bl = m.G0
	B = bl - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B))) = Q
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = P
	bm = *(*int32)(unsafe.Add(a, _consts[24]))
	R = bm
	S = B
	goto R
S:
	m.StepsLeft = c - 1
	Fn5082(m, R, 25350284, S)
	a = m.M
	c = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto W
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bp, bq, br, bs, bt, f, bu, bv, bw, bx, by, bz, bA, c, h int32
	var d, t, aE, aF, o, bB, bC, bD, bE, bF, bG, bH, p, bI, aG, u int32
	var v, bJ, bK, aH, bL, aI, V, aJ, bM, bN, w, e, bO, bP, W, aK int32
	var bQ, aL, bR, bS, x, aM, aN, aO, bT, aP, aQ, y, X, bU, aR, Y int32
	var bV, bW, bX, bY, bZ, i, b0, b1, b2, b3, b4, b5, z, Z, aa, ab int32
	var ac, aS, b6, b7, b8, b9, ca, cb, cc, aT, cd, ce, ad, cf, aU, cg int32
	var ch, aV, ci, cj, ck, cl, cm, cn, co, j, cp, cq, cr, aW, cs, ae int32
	var ct, aX, aY, af, cu, ag, cv, ah, ai, A, aj, cw, k, q, ak, aZ int32
	var al, cx, cy, a0, a1, a2, cz, l, r, am, cA, cB, a3, cC, B, cD int32
	var C, cE, s, D, a4, a5, a6, a7, a8, E, F, G, cF, H, a9, an int32
	var ao, cG, ap, cH, cI, cJ, cK, cL, I, cM, cN, cO, cP, J, aq, ar int32
	var as, cQ, cR, cS, cT, cU, cV, cW, cX, ba, bb, cY, cZ, bc, c0, c1 int32
	var c2, c3, c4, c5, c6, K, c7, c8, c9, bd, da, be, at, L, au, av int32
	var aw, db, ax, bf, bg, bh, bi, bj, dc, bk, dd, de, df, dg, dh, ay int32
	var di, dj, dk, N, az, aA, dl, dm, dn, do, dp, dq, dr, aB, ds, bl int32
	var dt, du, aC, dv, bm, dw, dx, bn, bo, dy, dz, dA, dB, dC, dD, aD int32
	var dE, dF, dG, dH, dI, O, P, Q, R, S, T, U, dJ, dK, dL, dM int32
	var dN, dO, g, dP, dQ, dR int32
	n = 0
	bp = m.G1
	if bp == 2 {
		goto f
	}
	c = l0
	h = l1
	d = l2
	t = n
	aE = n
	aF = n
	o = n
g:
	bB = m.G1
	if bB == 2 {
		goto h
	}
	p = n
i:
	bI = m.G1
	if bI == 0 {
		goto j
	}
	u = aE
	v = aF
k:
	bJ = m.G1
	if bJ == 0 {
		goto l
	}
	w = u
	e = v
m:
	bO = m.G1
	if bO == 0 {
		goto n
	}
	y = t
	X = w
o:
	bU = m.G1
	aR = 0
	if base.B2i32(bU == aR)|base.B2i32(p == aR) != 0 {
		goto p
	}
	ae = c
q:
	ct = m.G1
	if ct == 0 {
		goto r
	}
	aX = ae
	aY = y
	af = X
s:
	cu = m.G1
	if cu == 0 {
		goto t
	}
	ai = aX
	A = h
	aj = aY
u:
	cw = m.G1
	if cw == 0 {
		goto v
	}
	k = af
	q = o
w:
	ak = ai
	aZ = A
	al = aj
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = m.G1
	if cx == 0 {
		goto y
	}
	l = ak
	r = aZ
	am = al
z:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(p == 1) != 0 {
		goto A
	}
	B = am
B:
	cD = m.G1
	if cD == 0 {
		goto C
	}
	a4 = l
	a5 = r
	a6 = B
D:
	a7 = a4
	a8 = a5
	E = a6
	F = k
	G = q
E:
	cF = m.G1
	if cF == 0 {
		goto F
	}
	an = a7
	ao = a8
G:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(p == 2) != 0 {
		goto H
	}
	be = ao
I:
	at = an
	L = be
	au = E
	av = F
	aw = G
b:
	db = m.G1
	if db == 0 {
		goto J
	}
	ax = at
	bf = L
	bg = au
	bh = av
	bi = e
	bj = aw
K:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(p == 3) != 0 {
		goto L
	}
M:
	dI = m.G1
	if dI == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 28
	bt = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+16))
	by = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bu
	h = bA
	d = bv
	t = bw
	aE = bx
	aF = by
	o = bz
	goto g
a:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = U
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = T
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 28
	m.StepsLeft = b
	return 0
h:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	p = bH
	goto i
j:
	aG = 2
	u = base.B2i32(uint32(aG) <= uint32(c))
	v = aG
	goto k
l:
	if u != 0 {
		ax = c
		bf = h
		bg = t
		bh = u
		bi = v
		bj = o
		goto K
	}
	if c != 0 {
		goto O
	}
	aH = v
P:
	bL = m.G0
	aI = 16
	V = bL - aI
	m.G0 = V
	m.StepsLeft = b - 1
	aJ = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aJ
	bM = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	m.StepsLeft = b - 1
	bN = Fn10829(m, bM)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + aI
	w = base.B2i32(bN != 0)
	e = aH
	goto m
O:
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = bK
	goto P
n:
	if w != 0 {
		aX = c
		aY = t
		af = w
		goto s
	}
	bP = m.G0
	W = bP - 16
	m.G0 = W
	m.StepsLeft = b - 1
	aK = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aK
	bQ = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	m.StepsLeft = b - 1
	aL = Fn10853(m, bQ)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto Q
	}
	x = 0
R:
	m.G0 = W + 16
	aM = 0
	aN = base.B2i32(x&1 == aM)
	if aN == aM {
		goto S
	}
	m.StepsLeft = b - 1
	bT = Fn10002(m, x)
	a = m.M
	b = m.StepsLeft
	aP = aN
	aQ = bT
T:
	y = aQ
	X = aP
	goto o
Q:
	bR = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+32)))
	x = bS
	goto R
S:
	aO = x << 8
	aP = aO
	aQ = aO | 14
	goto T
p:
	Y = 0
	bV = m.G1
	if bV == 2 {
		goto U
	}
	z = d
	Z = y
	aa = c
	ab = h
	ac = Y
	aS = Y
V:
	b6 = m.G1
	if b6 == 2 {
		goto W
	}
	aT = Y
X:
	cd = m.G1
	if cd == 0 {
		goto Y
	}
	ad = aS
Z:
	cf = m.G1
	aU = 0
	if base.B2i32(cf == aU)|base.B2i32(aT == aU) != 0 {
		goto aa
	}
	aV = z
ab:
	ci = m.G1
	if ci == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cs = m.G1
	if cs == 1 {
		O = c
		P = h
		Q = y
		R = X
		S = e
		T = o
		U = 0
		goto a
	}
	ae = aW
	goto q
U:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 24
	bZ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(i)))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	z = b0
	Z = b1
	aa = b2
	ab = b3
	ac = b4
	aS = b5
	goto V
ad:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ac
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ad
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 24
	aW = 0
	goto c
W:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aT = cc
	goto X
Y:
	m.StepsLeft = b - 1
	ce = Fn5293(m)
	a = m.M
	b = m.StepsLeft
	ad = ce
	goto Z
aa:
	m.StepsLeft = b - 1
	cg = Fn4916(m, z, Z, aa, ab, ac, ad)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto ad
	}
	aV = cg
	goto ab
ac:
	aW = aV
	goto c
r:
	m.StepsLeft = b
	return ae
t:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag&8192 != 0 {
		goto ae
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ah = cv
af:
	ai = ah
	A = base.B2i32(ah == 0)
	aj = ag
	goto u
ae:
	ah = int32(uint32(ag)>>15) & 127
	goto af
v:
	if A != 0 {
		a7 = ai
		a8 = A
		E = aj
		F = af
		G = o
		goto E
	}
	k = d + 12
	q = d + 20
	goto w
y:
	if al&8192 != 0 {
		goto ag
	}
	cy = *(*int32)(unsafe.Add(a, uint32(q)))
	a0 = cy
ah:
	a1 = ak - 1
	a2 = a1 << 2
	cz = *(*int32)(unsafe.Add(a, uint32(a0+a2)))
	l = a1
	r = cz
	am = a2
	goto z
ag:
	a0 = k
	goto ah
A:
	m.StepsLeft = b - 1
	cB = Fn11081(m, r)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cC = m.G1
	if cC == a3 {
		O = l
		P = r
		Q = am
		R = k
		S = e
		T = q
		U = a3
		goto a
	}
	B = cB
	goto B
C:
	if B&-3 != 0 {
		at = l
		L = r
		au = B
		av = k
		aw = q
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&8192 != 0 {
		goto ai
	}
	cE = *(*int32)(unsafe.Add(a, uint32(k)))
	s = cE
aj:
	if l < s {
		goto ak
	}
	D = s
al:
	if D != 0 {
		ak = D
		aZ = s
		al = C
		goto x
	}
	a4 = D
	a5 = s
	a6 = C
	goto D
ai:
	s = int32(uint32(C)>>15) & 127
	goto aj
ak:
	D = l
	goto al
F:
	H = 2
	a9 = base.B2i32(e == H)
	if e == H {
		at = a9
		L = H
		au = E
		av = F
		aw = G
		goto b
	}
	an = a9
	ao = H
	goto G
H:
	ap = 0
	cH = m.G1
	if cH == 2 {
		goto am
	}
	J = e
	aq = 3569
	ar = ap
	as = ap
an:
	cQ = m.G1
	cR = m.G1
	if cR == 2 {
		goto ao
	}
	ba = ap
ap:
	if base.B2i32(cQ == 0)|base.B2i32(ba == 0) != 0 {
		goto aq
	}
	bc = J
ar:
	c0 = m.G1
	if c0 == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	da = m.G1
	if da == 1 {
		O = an
		P = ao
		Q = E
		R = F
		S = e
		T = G
		U = 2
		goto a
	}
	be = bd
	goto I
am:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 16
	cL = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(I)))
	cN = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(I)+12))
	J = cM
	aq = cN
	ar = cO
	as = cP
	goto an
at:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = 0
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = as
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 16
	bd = 0
	goto d
ao:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	ba = cX
	goto ap
aq:
	bb = 1
	m.StepsLeft = b - 1
	cY = Fn10915(m, J, aq, ar, as, bb)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == bb {
		goto at
	}
	bc = cY
	goto ar
as:
	bd = bc
	goto d
J:
	m.StepsLeft = b
	return L
L:
	bk = 0
	dd = m.G1
	if dd == 2 {
		goto au
	}
	N = ax
	az = bk
	aA = 1
av:
	dl = m.G1
	if dl == 2 {
		goto aw
	}
	aB = bk
ax:
	ds = m.G1
	bl = 0
	if base.B2i32(ds == bl)|base.B2i32(aB == bl) != 0 {
		goto ay
	}
	aC = N
az:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(aB == 1) != 0 {
		goto aA
	}
aB:
	dx = m.G1
	if dx == 0 {
		goto aC
	}
aD:
	dH = m.G1
	if dH == 1 {
		O = ax
		P = bf
		Q = bg
		R = bh
		S = bi
		T = bj
		U = 3
		goto a
	}
	goto M
au:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 12
	dh = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(ay)))
	dj = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	N = di
	az = dj
	aA = dk
	goto av
e:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = bo
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = bn
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aA
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 12
	goto aD
aw:
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do - 4
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	aB = dr
	goto ax
ay:
	m.StepsLeft = b - 1
	dt = Fn10848(m, N, az, aA)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		bn = N
		bo = 0
		goto e
	}
	aC = dt
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5256(m, aC)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dw = m.G1
	if dw == bm {
		bn = aC
		bo = bm
		goto e
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
N:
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
	a0 = Fn4092(m, j, k)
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
func Fn4310(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aP, aQ, aR, aS, aT, l, aU, aV, aW, aX, aY, aZ, e, n, ah int32
	var S, ai, T, a0, a1, a2, a3, a4, a5, a6, f, a7, a8, aj, A, g int32
	var a9, ak, al, am, ba, B, U, z, h, bb, an, V, bc, bd, c, be int32
	var W, ao, bf, X, ap, aq, ar, d, as, C, D, bg, bh, at, au, av int32
	var Y, Z, bi, aw, bj, bk, bl, bm, bn, E, bo, bp, bq, br, aa, ab int32
	var ac, ax, bs, bt, bu, bv, bw, bx, by, ad, bz, bA, o, F, G, i int32
	var bB, ay, az, bC, bD, bE, bF, ae, bG, af, bH, bI, aA, bJ, aB, aC int32
	var bK, bL, bM, bN, bO, bP, H, bQ, bR, bS, aD, aE, bT, ag, bU, j int32
	var I, J, k, bV, p, q, bW, bX, bY, bZ, K, b0, b1, b2, L, b3 int32
	var b4, N, b5, b6, b7, O, b8, aF, b9, ca, cb, cc, cd, aG, ce, cf int32
	var P, aH, cg, ch, ci, cj, ck, cl, cm, aI, cn, co, Q, R, cp, aJ int32
	var cq, cr, aK, cs, ct, cu, cv, cw, cx, cy, aL, cz, cA, cB, aM, cC int32
	var aN, aO, cD, r, s, t, u, v, w, cE, cF, cG, cH, cI, cJ, x int32
	var cK, cL, cM int32
	y = 0
	aP = m.G1
	if aP == 2 {
		goto g
	}
	e = l0
	n = l1
	ah = y
	S = y
	ai = y
	T = y
h:
	a0 = m.G1
	if a0 == 2 {
		goto i
	}
	f = y
j:
	a7 = m.G1
	if a7 == 0 {
		goto k
	}
	A = ah
	g = ai
l:
	a9 = m.G1
	if a9 == 0 {
		goto m
	}
	B = n
	U = A
	z = S
	h = T
n:
	bb = m.G1
	an = 0
	if base.B2i32(bb == an)|base.B2i32(f == an) != 0 {
		goto o
	}
	c = B
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	d = c
	as = U
	C = z
	D = h
r:
	bg = m.G1
	if bg == 0 {
		goto s
	}
	Z = as
t:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	ag = d
v:
	bU = m.G1
	if bU == 0 {
		aO = ag
		goto w
	}
	j = ag
	I = Z
	J = C
	k = D
b:
	bV = m.G1
	if bV == 0 {
		goto x
	}
	p = I
	q = J
y:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
A:
	bY = m.G1
	if bY == 0 {
		goto B
	}
	K = e
C:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	L = K
E:
	b3 = m.G1
	if b3 == 0 {
		goto F
	}
	N = j
G:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	O = N
I:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
	aN = O
K:
	aO = aN
w:
	cD = m.G1
	if cD == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = aU
	n = aZ
	ah = aV
	S = aW
	ai = aX
	T = aY
	goto h
a:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = w
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = v
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 24
	m.StepsLeft = b
	return 0
i:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	f = a6
	goto j
k:
	a8 = m.G0
	aj = a8 - 16
	m.G0 = aj
	A = base.B2i32(n&1 == 0)
	g = aj
	goto l
m:
	if A != 0 {
		d = n
		as = A
		C = S
		D = T
		goto r
	}
	ak = n >> 1
	al = n >> 31
	am = ak ^ al
	ba = *(*int32)(unsafe.Add(a, _consts[16]))
	B = ba
	U = am
	z = am - al
	h = ak
	goto n
o:
	V = 1
	m.StepsLeft = b - 1
	bc = Fn4220(m, B, V, V)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == V {
		r = e
		s = B
		t = U
		u = z
		v = h
		w = 0
		goto a
	}
	c = bc
	goto p
q:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&16384 != 0 {
		goto M
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = z
	X = W
	ap = 1
N:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = ap
	aq = base.B2i32(0 <= h)
	if 0 <= h {
		j = c
		I = X
		J = aq
		k = h
		goto b
	}
	ar = X & -8193
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	j = c
	I = ar
	J = aq
	k = h
	goto b
M:
	ao = W&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	X = ao
	ap = z
	goto N
s:
	bh = base.B2i32(d == 0)
	if d == 0 {
		Y = bh
		goto c
	}
	at = d & 2
	if at != 0 {
		Y = at
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = base.B2i32(au&31 == 10)
	if au&31 == 10 {
		j = d
		I = av
		J = C
		k = D
		goto b
	}
	Y = av
c:
	Z = Y
	goto t
u:
	aw = 0
	bj = m.G1
	if bj == 2 {
		goto O
	}
	aa = e
	ab = d
	ac = 3713
	ax = aw
P:
	bs = m.G1
	if bs == 2 {
		goto Q
	}
	ad = aw
R:
	bz = m.G1
	if bz == 0 {
		goto S
	}
	F = aa
	G = ab
	i = ax
T:
	bB = m.G1
	ay = 0
	if base.B2i32(bB == ay)|base.B2i32(ad == ay) != 0 {
		goto U
	}
V:
	bD = m.G1
	if bD == 0 {
		goto W
	}
	ae = F
X:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(ad == 1) != 0 {
		goto Y
	}
	aA = G
Z:
	bJ = m.G1
	if bJ == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aE = 1
	bT = m.G1
	if bT == aE {
		r = e
		s = d
		t = Z
		u = C
		v = D
		w = aE
		goto a
	}
	ag = aD
	goto v
O:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 16
	bn = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	br = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aa = bo
	ab = bp
	ac = bq
	ax = br
	goto P
e:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aC
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aB
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = i
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	aD = 0
	goto d
Q:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ad = by
	goto R
S:
	bA = m.G0
	o = bA - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aa
	F = o + 12
	G = o + 8
	i = o
	goto T
U:
	az = 1
	m.StepsLeft = b - 1
	Fn7432(m, F, G, az)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == az {
		aB = F
		aC = 0
		goto e
	}
	goto V
W:
	bE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ae = bF
	goto X
Y:
	af = 1
	m.StepsLeft = b - 1
	bH = Fn10882(m, ae, ac, af, i)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == af {
		aB = ae
		aC = af
		goto e
	}
	aA = bH
	goto Z
aa:
	m.G0 = i + 16
	aD = aA
	goto d
x:
	p = g + 12
	q = g + 8
	goto y
z:
	m.StepsLeft = b - 1
	Fn4305(m, e, j, p, q)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		r = e
		s = j
		t = p
		u = q
		v = k
		w = 2
		goto a
	}
	goto A
B:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = bZ
	goto C
D:
	m.StepsLeft = b - 1
	b1 = Fn4239(m, K)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		r = K
		s = j
		t = p
		u = q
		v = k
		w = 3
		goto a
	}
	L = b1
	goto E
F:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = b4
	goto G
H:
	m.StepsLeft = b - 1
	b6 = Fn4239(m, N)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		r = L
		s = N
		t = p
		u = q
		v = k
		w = 4
		goto a
	}
	O = b6
	goto I
J:
	aF = 0
	b9 = m.G1
	if b9 == 2 {
		goto ab
	}
	P = O
	aH = aF
ac:
	cg = m.G1
	if cg == 2 {
		goto ad
	}
	aI = aF
ae:
	cn = m.G1
	if cn == 0 {
		goto af
	}
	R = aH
ag:
	cp = m.G1
	aJ = 0
	if base.B2i32(cp == aJ)|base.B2i32(aI == aJ) != 0 {
		goto ah
	}
	aK = P
ai:
	cs = m.G1
	if cs == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cC = m.G1
	if cC == 1 {
		r = L
		s = O
		t = p
		u = q
		v = k
		w = 5
		goto a
	}
	aN = aM
	goto K
ab:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 8
	cd = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(aG)))
	cf = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	P = ce
	aH = cf
	goto ac
ak:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = P
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = R
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 8
	aM = 0
	goto f
ad:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aI = cm
	goto ae
af:
	co = m.G0
	Q = co - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = L
	R = Q
	goto ag
ah:
	m.StepsLeft = b - 1
	cq = Fn4012(m, 2, R)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto ak
	}
	aK = cq
	goto ai
aj:
	m.G0 = R + 16
	aM = aK
	goto f
L:
	m.G0 = g + 16
	m.StepsLeft = b
	return aO
}
func Fn4397(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aQ, aR, aS, aT, aU, g, aV, aW, aX, aY, aZ, a0, c, k, ai int32
	var X, aj, u, a1, a2, a3, a4, a5, a6, a7, l, a8, a9, Y, ak, ba int32
	var v, d, bb, w, bc, bd, x, n, o, be, al, bf, bg, y, bh, am int32
	var Z, an, ao, z, h, f, bi, bj, A, bk, B, bl, p, bm, bn, bo int32
	var bp, bq, C, br, bs, bt, bu, D, ap, aq, ar, bv, bw, bx, by, bz int32
	var bA, bB, as, bC, bD, aa, at, au, av, aw, ax, bE, E, bF, ay, F int32
	var az, G, bG, aA, bH, aB, aC, aD, aE, aF, bI, ab, ac, bJ, aG, ad int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, H, bS, bT, bU, aH, bV, aI, bW int32
	var bX, I, bY, J, bZ, b0, K, q, r, b1, b2, b3, L, b4, aJ, ae int32
	var aK, aL, N, O, P, b5, af, Q, b6, b7, b8, R, b9, ca, cb, s int32
	var aM, S, aN, t, cc, cd, e, ce, aO, cf, cg, ag, ch, aP, ci, ah int32
	var cj, T, U, V, W, ck, cl, cm, cn, co, cp, i, cq, cr, cs int32
	j = 0
	aQ = m.G1
	if aQ == 2 {
		goto k
	}
	c = l0
	k = l1
	ai = j
	X = j
	aj = j
	u = j
l:
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	l = j
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	v = ai
	d = aj
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	x = v
	n = X
	o = u
r:
	be = m.G1
	al = 0
	if base.B2i32(be == al)|base.B2i32(l == al) != 0 {
		goto s
	}
	y = x
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	an = y
	ao = n
v:
	z = an
	h = ao
	f = o
b:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	A = z
x:
	bk = m.G1
	if bk == 0 {
		goto y
	}
	B = A
z:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 1) != 0 {
		goto A
	}
B:
	aI = B
C:
	bW = m.G1
	if bW == 0 {
		goto D
	}
	I = aI
E:
	bY = m.G1
	if bY == 0 {
		goto F
	}
	K = I
	q = h
	r = f
G:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	L = K
I:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
	aK = L
	aL = q
K:
	N = aK
	O = aL
	P = r
c:
	b5 = m.G1
	if b5 == 0 {
		goto L
	}
	af = N
	Q = O
M:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(l == 3) != 0 {
		goto N
	}
	R = Q
O:
	b9 = m.G1
	if b9 == 0 {
		goto P
	}
Q:
	t = R
d:
	cc = m.G1
	if cc == 0 {
		goto R
	}
S:
	ah = t
e:
	cj = m.G1
	if cj == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aV
	k = a0
	ai = aW
	X = aX
	aj = aY
	u = aZ
	goto l
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = W
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = V
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 24
	m.StepsLeft = b
	return 0
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	l = a7
	goto n
o:
	a9 = m.G0
	Y = a9 - 16
	m.G0 = Y
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = ak
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	v = base.B2i32(ba&1 == ak)
	d = Y
	goto p
q:
	if v != 0 {
		z = v
		h = X
		f = u
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bc = base.B2i32(w == 0)
	if w == 0 {
		z = w
		h = bc
		f = u
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	x = w
	n = bd
	o = d + 12
	goto r
s:
	m.StepsLeft = b - 1
	bf = Fn9431(m, x, n, o)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		T = x
		U = n
		V = o
		W = 0
		goto a
	}
	y = bf
	goto t
u:
	am = base.B2i32(y == 0)
	if y == 0 {
		z = am
		h = n
		f = o
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z != 0 {
		ah = Z
		goto e
	}
	an = am
	ao = Z
	goto v
w:
	bj = *(*int32)(unsafe.Add(a, _consts[31]))
	A = bj
	goto x
y:
	if A != 0 {
		aI = A
		goto C
	}
	B = d + 4
	goto z
A:
	p = 0
	bm = m.G1
	if bm == 2 {
		goto U
	}
	D = B
	ap = p
	aq = p
	ar = p
V:
	bv = m.G1
	if bv == 2 {
		goto W
	}
	as = p
X:
	bC = m.G1
	if bC == 0 {
		goto Y
	}
	ay = p
	F = ap
	az = aq
	G = ar
Z:
	bG = m.G1
	if bG == 0 {
		goto aa
	}
	ac = az
ab:
	bJ = m.G1
	aG = 0
	if base.B2i32(bJ == aG)|base.B2i32(as == aG) != 0 {
		goto ac
	}
f:
	bL = m.G1
	if bL == 0 {
		goto ad
	}
g:
	aH = 1
	bV = m.G1
	if bV == aH {
		T = B
		U = h
		V = f
		W = aH
		goto a
	}
	goto B
U:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	bs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = br
	ap = bu
	aq = bs
	ar = bt
	goto V
ae:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ad
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 16
	goto g
W:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	as = bB
	goto X
Y:
	bD = m.G0
	aa = bD - 16
	m.G0 = aa
	at = *(*int32)(unsafe.Add(a, _consts[32]))
	au = *(*int32)(unsafe.Add(a, _consts[31]))
	if au != 0 {
		E = au
		goto h
	}
	m.StepsLeft = b - 1
	av = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = av
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if ax == aw {
		E = aw
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	E = bE
h:
	bF = *(*int32)(unsafe.Add(a, uint32(at+44)))
	ay = base.B2i32(E != bF)
	F = aa
	az = E
	G = at
	goto Z
aa:
	if ay == 0 {
		goto af
	}
	aC = *(*int32)(unsafe.Add(a, _consts[31]))
	if aC != 0 {
		ab = aC
		goto i
	}
	m.StepsLeft = b - 1
	aD = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aD
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if aF == aE {
		ab = aE
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	ab = bI
i:
	ac = ab
	goto ab
af:
	aA = G + 48
	bH = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bH + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	*(*int32)(unsafe.Add(a, uint32(D))) = aB
	goto f
ac:
	ad = 0
	m.StepsLeft = b - 1
	Fn11485(m, ac, G, ad, ad, D)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto ae
	}
	goto f
ad:
	m.G0 = F + 16
	goto g
D:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	I = base.B2i32(bX&1 == 0)
	goto E
F:
	if I != 0 {
		N = I
		O = h
		P = f
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bZ = base.B2i32(J == 0)
	if J == 0 {
		N = J
		O = bZ
		P = f
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	K = J
	q = b0
	r = d + 12
	goto G
H:
	m.StepsLeft = b - 1
	b2 = Fn9431(m, K, q, r)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		T = K
		U = q
		V = r
		W = 2
		goto a
	}
	L = b2
	goto I
J:
	aJ = base.B2i32(L == 0)
	if L == 0 {
		N = aJ
		O = q
		P = r
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ae != 0 {
		t = ae
		goto d
	}
	aK = aJ
	aL = ae
	goto K
L:
	af = c + 16
	Q = d + 8
	goto M
N:
	m.StepsLeft = b - 1
	b7 = Fn4393(m, af, c, k, Q)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		T = af
		U = Q
		V = P
		W = 3
		goto a
	}
	R = b7
	goto O
P:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca == 0 {
		t = R
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	s = cb
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = s & -16385
	if aM == s {
		t = R
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == S {
		goto ah
	}
	aN = S
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if s != S {
		s = S
		goto ag
	}
	goto Q
ah:
	aN = aM
	goto ai
R:
	cd = *(*int32)(unsafe.Add(a, _consts[31]))
	if cd != 0 {
		ah = t
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[32]))
	ce = *(*int32)(unsafe.Add(a, uint32(e+184)))
	aO = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if ce != aO {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e+188)))
	cg = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if cf != cg {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10100(m, e, aO)
	a = m.M
	b = m.StepsLeft
j:
	ag = e + 48
	ch = *(*int32)(unsafe.Add(a, uint32(ag)))
	aP = ch - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aP
	ci = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ci == 0 {
		goto aj
	}
ak:
	goto S
aj:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 0
	m.StepsLeft = b - 1
	Fn10082(m, e+40)
	a = m.M
	b = m.StepsLeft
	goto ak
T:
	m.G0 = d + 16
	m.StepsLeft = b
	return ah
}
func Fn4555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aP, aQ, aR, aS, aT, r, aU, aV, aW, aX, aY, g, s, h, ai int32
	var aj, aZ, a0, a1, a2, a3, a4, a5, d, a6, a7, ak, w, x, a8, O int32
	var al, P, a9, am, an, ba, bb, bc, bd, be, Q, bf, bg, bh, y, R int32
	var S, bi, bj, bk, bl, bm, bn, bo, T, bp, ao, bq, br, U, bs, ap int32
	var bt, bu, aq, ar, bv, bw, bx, by, bz, bA, V, bB, bC, bD, bE, bF int32
	var z, bG, A, bH, bI, as, bJ, W, bK, t, B, bL, bM, u, bN, bO int32
	var bP, X, bQ, bR, bS, at, au, e, f, bT, av, C, bU, Y, bV, bW int32
	var bX, bY, bZ, p, b0, b1, b2, b3, b4, b5, Z, D, E, F, aw, ax int32
	var b6, b7, b8, b9, ca, cb, cc, aa, cd, ce, ab, ay, cf, cg, ch, G int32
	var H, ac, ci, az, aA, cj, ck, i, cl, cm, aB, I, J, ad, cn, aC int32
	var aD, aE, co, aF, aG, aH, aI, cp, aJ, cq, cr, aK, aL, aM, aN, cs int32
	var ct, cu, cv, cw, cx, q, cy, cz, cA, aO, cB, c, cC, K, cD, ae int32
	var af, cE, cF, ag, cG, L, cH, cI, cJ, cK, ah, cL, cM, cN, cO, cP int32
	var j, k, l, n, o, cQ, cR, cS, cT, cU, cV, v, cW, cX, cY int32
	N = 0
	aP = m.G1
	if aP == 2 {
		goto i
	}
	g = l0
	s = l1
	h = l2
	ai = N
	aj = N
j:
	aZ = m.G1
	if aZ == 2 {
		goto k
	}
	d = N
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	w = ai
	x = aj
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	P = w
p:
	a9 = m.G1
	am = 0
	if base.B2i32(a9 == am)|base.B2i32(d == am) != 0 {
		goto q
	}
r:
	bF = m.G1
	if bF == 0 {
		goto s
	}
	z = P
t:
	bG = m.G1
	if bG != 0 {
		goto u
	}
	A = 1
v:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(d == 1) != 0 {
		goto w
	}
	W = z
x:
	bK = m.G1
	if bK == 0 {
		au = g
		e = A
		f = W
		goto y
	}
	t = A
	B = W
z:
	bL = m.G1
	if bL == 0 {
		goto A
	}
	u = g
B:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(d == 2) != 0 {
		goto C
	}
	X = B
D:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
	at = t
F:
	au = u
	e = at
	f = X
y:
	bT = m.G1
	if bT == 0 {
		goto G
	}
	C = au
H:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
	c = C
J:
	cC = m.G1
	if cC == 0 {
		goto K
	}
	K = h
L:
	cD = m.G1
	if cD == 0 {
		goto M
	}
	af = K
N:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
P:
	ag = af
e:
	cG = m.G1
	if cG == 0 {
		goto Q
	}
	L = ag
R:
	cH = m.G1
	if cH == 0 {
		goto S
	}
T:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(d == 6) != 0 {
		goto U
	}
c:
	cK = m.G1
	if cK != 0 {
		goto V
	}
	ah = base.B2i32(c == 0)
W:
	cL = m.G1
	if cL == 0 {
		goto X
	}
Y:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(d == 7) != 0 {
		goto Z
	}
b:
	cP = m.G1
	if cP == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	aV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = aU
	s = aY
	h = aV
	ai = aW
	aj = aX
	goto j
a:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = o
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = x
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 20
	m.StepsLeft = b
	return 0
k:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	d = a5
	goto l
m:
	a7 = m.G0
	ak = a7 - 16
	m.G0 = ak
	w = base.B2i32(g <= 0)
	x = ak
	goto n
o:
	if w != 0 {
		al = w
		goto ab
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	switch g - 1 {
	case 0:
		z = O
		goto t
	case 1:
		t = s
		B = O
		goto z
	default:
		al = O
	}
ab:
	P = al
	goto p
q:
	an = 2
	ba = m.G1
	if ba == an {
		goto ac
	}
	y = g
	R = 1
	S = an
ad:
	bi = m.G1
	if bi == 2 {
		goto ae
	}
	T = 0
af:
	bp = m.G1
	ao = 0
	if base.B2i32(bp == ao)|base.B2i32(T == ao) != 0 {
		goto ag
	}
	U = y
ah:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(T == 1) != 0 {
		goto ai
	}
aj:
	bu = m.G1
	if bu == 0 {
		goto ak
	}
al:
	bE = m.G1
	if bE == 1 {
		j = g
		k = s
		l = h
		n = P
		o = 0
		goto a
	}
	goto r
ac:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 12
	be = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(Q)))
	bg = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	y = bf
	R = bg
	S = bh
	goto ad
f:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = ar
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aq
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = S
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 12
	goto al
ae:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	T = bo
	goto af
ag:
	m.StepsLeft = b - 1
	bq = Fn10848(m, y, R, S)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		aq = y
		ar = 0
		goto f
	}
	U = bq
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn5256(m, U)
	a = m.M
	b = m.StepsLeft
	ap = 1
	bt = m.G1
	if bt == ap {
		aq = U
		ar = ap
		goto f
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	A = s
	goto v
w:
	m.StepsLeft = b - 1
	bI = Fn4537(m, z)
	a = m.M
	b = m.StepsLeft
	as = 1
	bJ = m.G1
	if bJ == as {
		j = g
		k = A
		l = h
		n = z
		o = as
		goto a
	}
	W = bI
	goto x
A:
	bM = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = bM
	goto B
C:
	m.StepsLeft = b - 1
	bO = Fn4537(m, B)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		j = u
		k = t
		l = h
		n = B
		o = 2
		goto a
	}
	X = bO
	goto D
E:
	m.StepsLeft = b - 1
	bR = Fn4537(m, u)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		j = u
		k = t
		l = h
		n = X
		o = 3
		goto a
	}
	at = bR
	goto F
G:
	av = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = av
	C = av
	goto H
I:
	Y = 0
	bV = m.G1
	if bV == 2 {
		goto am
	}
	Z = C
	D = h
	E = 14
	F = 20
	aw = Y
	ax = Y
an:
	b6 = m.G1
	if b6 == 2 {
		goto ao
	}
	aa = Y
ap:
	cd = m.G1
	if cd == 0 {
		goto aq
	}
	G = Z
	H = aw
	ac = ax
ar:
	ci = m.G1
	az = 0
	if base.B2i32(ci == az)|base.B2i32(aa == az) != 0 {
		goto as
	}
	i = G
at:
	cl = m.G1
	cm = m.G1
	if cm != 0 {
		goto au
	}
	aB = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if i&3 != 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if I&31 != 26 {
		goto d
	}
	if I&127002 == 53274 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = I & -131078
	aD = I
	aE = aB
av:
	co = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	aF = aD
	aG = aE
	aH = base.B2i32(co&64 == 0)
aw:
	if aH != 0 {
		goto ax
	}
	aI = 1
ay:
	if aI != 0 {
		goto az
	}
aA:
	cr = m.G1
	if cr == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cB = m.G1
	if cB == 1 {
		j = C
		k = e
		l = h
		n = f
		o = 4
		goto a
	}
	c = aO
	goto J
am:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 24
	bZ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(p)))
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	Z = b0
	D = b5
	E = b1
	F = b2
	aw = b3
	ax = b4
	goto an
h:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aN
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aL
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ac
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 24
	aO = 0
	goto g
ao:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aa = cc
	goto ap
aq:
	ce = m.G0
	ab = ce - 16
	m.G0 = ab
	ay = 12
	cf = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf+ay)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+328)))
	G = ch
	H = ab
	ac = ab + ay
	goto ar
as:
	aA = 1
	m.StepsLeft = b - 1
	cj = Fn5645(m, G, D, E, aA, F, ac)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == aA {
		aK = G
		aL = E
		aM = F
		aN = 0
		goto h
	}
	i = cj
	goto at
au:
	aF = E
	aG = F
	aH = D
	goto aw
d:
	J = int32(uint32(aB-12) >> 2)
	ad = 127
	cn = base.B2i32(uint32(J) < uint32(ad))
	if uint32(J) < uint32(ad) {
		goto aC
	}
	aC = ad
aD:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = aC<<19 | 1610612736
	aD = cn
	aE = J
	goto av
aC:
	aC = J
	goto aD
ax:
	aI = cl
	goto ay
az:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(aa == 1) != 0 {
		goto aE
	}
aF:
	goto aA
aE:
	m.StepsLeft = b - 1
	Fn5646(m, i)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cq = m.G1
	if cq == aJ {
		aK = i
		aL = aF
		aM = aG
		aN = aJ
		goto h
	}
	goto aF
aB:
	m.G0 = H + 16
	aO = i
	goto g
K:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = f
	K = base.B2i32(f == 0)
	goto L
M:
	if K != 0 {
		ag = K
		goto e
	}
	ae = f & 3
	if ae != 0 {
		ag = ae
		goto e
	}
	af = ae
	goto N
O:
	m.StepsLeft = b - 1
	Fn5652(m, c, f)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		j = c
		k = e
		l = af
		n = f
		o = 5
		goto a
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	L = base.B2i32(e == 0)
	goto R
S:
	if L != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn5652(m, c, e)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		j = c
		k = e
		l = L
		n = f
		o = 6
		goto a
	}
	goto c
V:
	ah = e
	goto W
X:
	if ah != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cM&8 != 0 {
		goto b
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn10608(m, c)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		j = c
		k = ah
		l = L
		n = f
		o = 7
		goto a
	}
	goto b
aa:
	m.G0 = x + 16
	m.StepsLeft = b
	return c
}
func Fn4569(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var p, E, F, G, H, I, q, J, K, L, e, b, t, N, O, P int32
	var Q, R, S, T, u, U, v, w, c, V, W, g, x, h, X, i int32
	var y, j, Y, k, z, l, Z, n, A, o, aa, r, ab, ac, ad, B int32
	var C, ae, D, f, af, ag, ah, ai, aj, ak, al, s, am, an, ao int32
	p = 0
	E = m.G1
	if E == 2 {
		goto j
	}
	e = l0
	b = l1
	t = p
k:
	N = m.G1
	if N == 2 {
		goto l
	}
	u = p
m:
	U = m.G1
	if U == 0 {
		goto n
	}
	w = p
	c = t
o:
	V = m.G1
	if V == 0 {
		goto p
	}
q:
	r = 0
	ab = m.G1
	if base.B2i32(ab == r)|base.B2i32(u == r) != 0 {
		goto r
	}
	B = e
s:
	if B != 0 {
		goto t
	}
	C = r
u:
	ae = m.G1
	if ae != 0 {
		goto v
	}
	D = C
w:
	f = D
a:
	af = m.G1
	if af == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	F = m.G2
	G = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(F))) = H - 12
	I = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	L = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = J
	b = L
	t = K
	goto k
y:
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak + 4
	al = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao + 12
	m.StepsLeft = d
	return 0
l:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 4
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	u = T
	goto m
n:
	v = 0
	w = base.B2i32(b == v)
	c = v
	goto o
p:
	if w != 0 {
		f = c
		goto a
	}
	if b&3 != 0 {
		f = c
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if W&31 != 14 {
		f = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if g == 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	h = g + 4
b:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if i == 0 {
		goto g
	}
	if i&3 != 0 {
		goto g
	}
	j = i + 4
c:
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if X != Y {
		f = c
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if k == 0 {
		goto h
	}
	if k&3 != 0 {
		goto h
	}
	l = k + 4
d:
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if n == 0 {
		goto i
	}
	if n&3 != 0 {
		goto i
	}
	o = n + 4
e:
	aa = *(*int32)(unsafe.Add(a, uint32(o)))
	if Z != aa {
		f = c
		goto a
	}
	goto q
f:
	switch g {
	case 0:
		h = 28510452
		goto b
	default:
	case 2:
		goto z
	case 6:
		goto A
	}
	if g&1 != 0 {
		goto B
	}
	x = 28511964
C:
	h = x
	goto b
A:
	h = 28510448
	goto b
z:
	h = 28510444
	goto b
B:
	x = 28510380
	goto C
g:
	switch i {
	case 0:
		j = 28510452
		goto c
	default:
	case 2:
		goto D
	case 6:
		goto E
	}
	if i&1 != 0 {
		goto F
	}
	y = 28511964
G:
	j = y
	goto c
E:
	j = 28510448
	goto c
D:
	j = 28510444
	goto c
F:
	y = 28510380
	goto G
h:
	switch k {
	case 0:
		l = 28510452
		goto d
	default:
	case 2:
		goto H
	case 6:
		goto I
	}
	if k&1 != 0 {
		goto J
	}
	z = 28511964
K:
	l = z
	goto d
I:
	l = 28510448
	goto d
H:
	l = 28510444
	goto d
J:
	z = 28510380
	goto K
i:
	switch n {
	case 0:
		o = 28510452
		goto e
	default:
	case 2:
		goto L
	case 6:
		goto M
	}
	if n&1 != 0 {
		goto N
	}
	A = 28511964
O:
	o = A
	goto e
M:
	o = 28510448
	goto e
L:
	o = 28510444
	goto e
N:
	A = 28510380
	goto O
r:
	m.StepsLeft = d - 1
	ac = Fn4535(m, e, b)
	a = m.M
	d = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		goto y
	}
	B = ac
	goto s
t:
	C = 6
	goto u
v:
	D = c
	goto w
x:
	m.StepsLeft = d
	return f
}
func Fn4578(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, bg, bh, bi, bj, bk, af, bl, bm, bn, d, ax, ay, bo, bp, bq int32
	var br, bs, bt, bu, q, bv, bw, az, aA, aB, c, ag, r, bx, by, ah int32
	var bz, aC, ai, bA, bB, aD, aE, bC, aF, aG, bD, bE, bF, aH, B, bG int32
	var bH, bI, bJ, bK, s, bL, bM, bN, bO, bP, j, C, aI, aJ, aK, bQ int32
	var bR, bS, bT, bU, bV, bW, aj, bX, bY, h, aL, t, D, E, bZ, aM int32
	var b0, b1, u, b2, ak, b3, al, F, b4, b5, aN, G, aO, b6, am, b7 int32
	var b8, an, b9, aP, aQ, aR, ca, aS, aT, aU, cb, cc, cd, ce, cf, cg int32
	var v, ch, ci, cj, aV, ck, H, cl, aW, ao, cm, ap, w, cn, aX, aY int32
	var I, co, aZ, J, e, cp, a0, a1, a2, K, cq, x, cr, cs, ct, cu int32
	var cv, k, cw, cx, cy, cz, cA, cB, aq, l, L, a3, N, O, cC, cD int32
	var cE, cF, cG, cH, cI, y, cJ, cK, P, Q, i, cL, a4, cM, cN, a5 int32
	var cO, cP, R, cQ, a6, cR, cS, ar, a7, cT, cU, a8, a9, cV, S, T int32
	var U, cW, cX, cY, z, cZ, as, c0, c1, V, c2, c3, c4, W, c5, ba int32
	var X, Y, Z, aa, ab, c6, c7, c8, c9, da, db, n, dc, dd, de, bb int32
	var bc, df, at, dg, A, o, dh, bd, di, dj, be, bf, au, dk, f, g int32
	var dl, dm, av, dn, do, dp, ac, ad, ae, dq, dr, ds, dt, du, dv, aw int32
	var dw, dx, dy int32
	var dz float64
	p = 0
	bg = m.G1
	if bg == 2 {
		goto o
	}
	d = l0
	ax = p
	ay = p
p:
	bo = m.G1
	if bo == 2 {
		goto q
	}
	q = p
r:
	bv = m.G1
	if bv == 0 {
		goto s
	}
	c = ax
	ag = p
	r = ay
t:
	bx = m.G1
	if bx == 0 {
		goto u
	}
	ah = ag
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
	aC = p
	ai = ah
x:
	bA = m.G1
	if bA == 0 {
		goto y
	}
z:
	bF = m.G1
	aH = 0
	if base.B2i32(bF == aH)|base.B2i32(q == aH) != 0 {
		goto A
	}
	H = c
B:
	cl = m.G1
	if cl == 0 {
		goto C
	}
	ao = H
D:
	cm = m.G1
	if cm == 0 {
		goto E
	}
	w = ao
g:
	cn = m.G1
	if cn == 0 {
		goto F
	}
	aY = w
G:
	I = aY
e:
	co = m.G1
	if co == 0 {
		goto H
	}
	J = d
	e = I
I:
	cp = m.G1
	if cp == 0 {
		goto J
	}
	K = J
K:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(q == 1) != 0 {
		goto L
	}
	at = e
M:
	dg = m.G1
	if dg == 0 {
		bf = K
		au = at
		goto N
	}
	A = K
	o = at
f:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(q == 2) != 0 {
		goto O
	}
	be = o
P:
	bf = A
	au = be
N:
	dk = m.G1
	if dk == 0 {
		goto Q
	}
	f = bf
	g = au
a:
	dl = m.G1
	if dl == 0 {
		goto R
	}
	av = f
S:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(q == 3) != 0 {
		goto T
	}
U:
	dp = m.G1
	if dp == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 12
	bk = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(af)))
	bm = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(af)+8))
	d = bl
	ax = bm
	ay = bn
	goto p
b:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = ae
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ac
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = r
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	m.StepsLeft = b
	return 0
q:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	q = bu
	goto r
s:
	bw = m.G0
	az = 16
	aA = bw - az
	m.G0 = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d+az)))
	c = aB
	ag = base.B2i32(aB == 0)
	r = aA
	goto t
u:
	if ag != 0 {
		goto h
	}
	if c&3 != 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if by&31 == 4 {
		f = d
		g = c
		goto a
	}
h:
	ah = c & 1
	goto v
w:
	if ah != 0 {
		w = c
		goto g
	}
	aC = base.B2i32(c == 0)
	ai = c & 2
	goto x
y:
	if aC != 0 {
		goto i
	}
	if ai != 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bB&31 - 4 {
	case 0:
		ao = c
		goto D
	default:
	case 6:
		w = c
		goto g
	case 11:
		goto W
	}
i:
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if bC&32 != 0 {
		goto j
	}
	aF = 0
	if base.B2i32(ai == aF) == base.B2i32(c == aF) {
		f = d
		g = c
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bD = *(*int32)(unsafe.Add(a, _consts[5]))
	if aG == bD {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, _consts[37]))
	if bE == aG {
		f = d
		g = c
		goto a
	}
j:
	goto z
W:
	aD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aE = base.B2i32(aD != 1)
	if aD != 1 {
		f = d
		g = aE
		goto a
	}
	I = aE
	goto e
A:
	B = 0
	bG = m.G1
	if bG == 2 {
		goto X
	}
	j = c
	C = 1
	aI = B
	aJ = B
	aK = B
Y:
	bQ = m.G1
	if bQ == 2 {
		goto Z
	}
	aj = B
aa:
	bX = m.G1
	if bX == 0 {
		goto ab
	}
	t = aI
	D = aJ
	E = aK
ac:
	bZ = m.G1
	aM = 0
	if base.B2i32(bZ == aM)|base.B2i32(aj == aM) != 0 {
		goto ad
	}
	u = D
ae:
	b2 = m.G1
	if b2 != 0 {
		goto af
	}
	ak = base.B2i32(u == 0)
ag:
	b3 = m.G1
	if b3 == 0 {
		goto ah
	}
	aO = u
ai:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(aj == 1) != 0 {
		goto aj
	}
	an = j
ak:
	b9 = m.G1
	if b9 != 0 {
		goto al
	}
	if an&-3 != 0 {
		goto am
	}
	aP = 0
an:
	aQ = aP
ao:
	aR = aQ
ap:
	ca = m.G1
	if ca == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ck = m.G1
	if ck == 1 {
		ac = d
		ad = c
		ae = 0
		goto b
	}
	H = aV
	goto B
X:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 20
	bK = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	bM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = bL
	C = bP
	aI = bM
	aJ = bN
	aK = bO
	goto Y
l:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = aU
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aT
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 20
	aV = 0
	goto k
Z:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aj = bW
	goto aa
ab:
	bY = m.G0
	h = bY - 32
	m.G0 = h
	aL = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aL
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 303130
	t = h
	D = aL
	E = h + 8
	goto ac
ad:
	m.StepsLeft = b - 1
	b0 = Fn10881(m, D, j, 140, E)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		aS = D
		aT = E
		aU = 0
		goto l
	}
	u = b0
	goto ae
af:
	ak = E
	goto ag
ah:
	if ak != 0 {
		G = u
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if al == 0 {
		G = al
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(al+8)))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if b4&15 != 1 {
		G = F
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(F+8)))
	if b5 != 3713 {
		G = F
		goto c
	}
	if j == C {
		goto ar
	}
	aN = 0
as:
	aR = aN
	goto ap
c:
	*(*int32)(unsafe.Add(a, uint32(t))) = C
	aO = G
	goto ai
ar:
	aN = 6
	goto as
aj:
	am = 1
	m.StepsLeft = b - 1
	b7 = Fn10882(m, j, 140, am, t)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == am {
		aS = aO
		aT = ak
		aU = am
		goto l
	}
	an = b7
	goto ak
al:
	aQ = an
	goto ao
am:
	aP = 6
	goto an
aq:
	m.G0 = t + 32
	aV = aR
	goto k
C:
	aW = base.B2i32(H == 0)
	if H == 0 {
		f = d
		g = aW
		goto a
	}
	I = aW
	goto e
E:
	dz = *(*float64)(unsafe.Add(a, uint32(ao+12)))
	ap = base.F64_eq(dz, float64(0))
	if ap != 0 {
		I = ap
		goto e
	}
	f = d
	g = ap
	goto a
F:
	aX = base.B2i32(w != 1)
	if w != 1 {
		f = d
		g = aX
		goto a
	}
	aY = aX
	goto G
H:
	aZ = *(*int32)(unsafe.Add(a, uint32(d+12)))
	J = base.B2i32(aZ == 0)
	e = aZ
	goto I
J:
	if J != 0 {
		A = J
		o = e
		goto f
	}
	a0 = e & 3
	if a0 != 0 {
		A = a0
		o = e
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	a2 = base.B2i32(a1&31 != 5)
	if a1&31 != 5 {
		A = a2
		o = e
		goto f
	}
	K = a2
	goto K
L:
	x = 0
	cr = m.G1
	if cr == 2 {
		goto at
	}
	aq = e
	l = 10
	L = x
	a3 = x
	N = x
	O = x
au:
	cC = m.G1
	if cC == 2 {
		goto av
	}
	y = x
aw:
	cJ = m.G1
	if cJ == 0 {
		goto ax
	}
	Q = aq
	i = a3
ay:
	cL = m.G1
	a4 = 0
	if base.B2i32(cL == a4)|base.B2i32(y == a4) != 0 {
		goto az
	}
	a5 = Q
aA:
	cO = m.G1
	if cO == 0 {
		goto aB
	}
	R = a5
aC:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(y == 1) != 0 {
		goto aD
	}
aE:
	cS = m.G1
	if cS == 0 {
		goto aF
	}
	S = R
	T = N
	U = O
aG:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(y == 2) != 0 {
		goto aH
	}
	z = S
aI:
	cZ = m.G1
	if cZ != 0 {
		goto aJ
	}
	as = base.B2i32(L == 0)
aK:
	c0 = m.G1
	if c0 == 0 {
		goto aL
	}
	V = z
aM:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(y == 3) != 0 {
		goto aN
	}
aO:
	c4 = m.G1
	if c4 == 0 {
		goto aP
	}
	W = V
m:
	c5 = m.G1
	if c5 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bc = 1
	df = m.G1
	if df == bc {
		ac = K
		ad = e
		ae = bc
		goto b
	}
	at = bb
	goto M
at:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 24
	cv = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(k)))
	cx = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aq = cw
	l = cB
	L = cx
	a3 = cy
	N = cz
	O = cA
	goto au
d:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ab
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aa
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 24
	bb = 0
	goto n
av:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	y = cI
	goto aw
ax:
	cK = m.G0
	P = cK - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aq
	Q = P + 12
	i = P
	goto ay
az:
	m.StepsLeft = b - 1
	cM = Fn9616(m, Q)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		X = Q
		Y = l
		Z = N
		aa = O
		ab = 0
		goto d
	}
	a5 = cM
	goto aA
aB:
	cP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	R = cP
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn9621(m, R)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cR = m.G1
	if cR == a6 {
		X = R
		Y = l
		Z = N
		aa = O
		ab = a6
		goto d
	}
	goto aE
aF:
	ar = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = ar + 16
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	if cT&32 != 0 {
		goto aR
	}
	a8 = a7
aS:
	if L != 0 {
		goto aT
	}
	a9 = i + 8
aU:
	cV = *(*int32)(unsafe.Add(a, uint32(ar+12)))
	S = cV
	T = a8
	U = a9
	goto aG
aR:
	cU = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = cU
	goto aS
aT:
	a9 = 0
	goto aU
aH:
	m.StepsLeft = b - 1
	cX = Fn4254(m, T, S, U, 0, l, 7)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		X = S
		Y = l
		Z = T
		aa = U
		ab = 2
		goto d
	}
	z = cX
	goto aI
aJ:
	as = l
	goto aK
aL:
	if as != 0 {
		W = z
		goto m
	}
	if z != 2 {
		W = z
		goto m
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	V = c1
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn4261(m, V)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		X = V
		Y = as
		Z = T
		aa = U
		ab = 3
		goto d
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	m.G0 = i + 16
	if W == 2 {
		goto aV
	}
	ba = W
aW:
	bb = ba
	goto n
aV:
	ba = 1
	goto aW
O:
	bd = 0
	m.StepsLeft = b - 1
	di = Fn10882(m, o, 3489, bd, bd)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		ac = A
		ad = o
		ae = 2
		goto b
	}
	be = di
	goto P
Q:
	m.G0 = r + 16
	m.StepsLeft = b
	return au
R:
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	dm = *(*int32)(unsafe.Add(a, _consts[35]))
	av = dm
	goto S
T:
	m.StepsLeft = b - 1
	Fn5082(m, av, 25218795, r)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		ac = av
		ad = g
		ae = 3
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aW, aX, aY, aZ, a0, l, a1, a2, a3, a4, a5, f, P, d, am int32
	var an, a6, a7, a8, a9, ba, bb, bc, n, bd, be, ao, v, o, bf, i int32
	var bg, c, Q, bh, ap, R, bi, bj, aq, ar, bk, as, at, bl, bm, bn int32
	var au, w, bo, bp, bq, br, bs, p, bt, bu, bv, bw, bx, j, x, av int32
	var aw, ax, by, bz, bA, bB, bC, bD, bE, S, bF, bG, h, ay, q, y int32
	var z, bH, az, bI, bJ, r, bK, T, bL, U, A, bM, bN, aA, B, aB int32
	var bO, V, bP, bQ, W, bR, aC, aD, aE, bS, aF, aG, aH, bT, bU, bV int32
	var bW, bX, bY, s, bZ, b0, b1, aI, b2, C, b3, aJ, X, b4, Y, t int32
	var b5, aK, aL, D, b6, b7, b8, E, F, b9, ca, cb, cc, cd, ce, G int32
	var cf, cg, ch, ci, H, Z, aa, ab, cj, ck, cl, cm, cn, co, cp, cq int32
	var aM, aN, cr, cs, aO, ct, cu, cv, cw, cx, cy, cz, I, cA, cB, cC int32
	var aP, aQ, cD, ac, cE, ad, ae, cF, aR, cG, cH, cI, cJ, cK, af, cL int32
	var cM, cN, J, ag, ah, cO, cP, cQ, cR, cS, cT, cU, ai, cV, aS, cW int32
	var cX, aj, cY, aT, cZ, c0, aU, aV, c1, c2, c3, c4, c5, c6, ak, c7 int32
	var c8, c9, da, db, e, g, dc, dd, al, de, df, dg, K, L, N, O int32
	var dh, di, dj, dk, dl, dm, u, dn, do, dp int32
	var dq float64
	k = 0
	aW = m.G1
	if aW == 2 {
		goto m
	}
	f = l0
	P = l1
	d = l2
	am = k
	an = k
n:
	a6 = m.G1
	if a6 == 2 {
		goto o
	}
	n = k
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	v = am
	o = an
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	c = v
	Q = k
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	ap = k
	R = Q
v:
	bi = m.G1
	if bi == 0 {
		goto w
	}
x:
	bn = m.G1
	au = 0
	if base.B2i32(bn == au)|base.B2i32(n == au) != 0 {
		goto y
	}
	C = c
z:
	b3 = m.G1
	if b3 == 0 {
		goto A
	}
	X = C
B:
	b4 = m.G1
	if b4 == 0 {
		goto C
	}
	t = X
e:
	b5 = m.G1
	if b5 == 0 {
		goto D
	}
	aL = t
E:
	D = aL
d:
	b6 = m.G1
	if b6 == 0 {
		goto F
	}
	E = d
	F = D
G:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(n == 1) != 0 {
		goto H
	}
	ac = F
I:
	cE = m.G1
	if cE == 0 {
		goto J
	}
	ad = E
	ae = ac
K:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(n == 2) != 0 {
		goto L
	}
M:
	db = m.G1
	if db == 0 {
		goto N
	}
	e = ad
	g = ae
a:
	dc = m.G1
	if dc == 0 {
		goto O
	}
	al = f
P:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(n == 3) != 0 {
		goto Q
	}
R:
	dg = m.G1
	if dg == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 20
	a0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(l)))
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	f = a1
	P = a2
	d = a3
	am = a4
	an = a5
	goto n
b:
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(di))) = O
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 4
	dm = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(u))) = K
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 20
	m.StepsLeft = b
	return 0
o:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	n = bc
	goto p
q:
	be = m.G0
	ao = be - 16
	m.G0 = ao
	v = base.B2i32(2 <= uint32(f))
	o = ao
	goto r
s:
	if v != 0 {
		ad = d
		ae = v
		goto K
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if i == 0 {
		goto f
	}
	if i&3 != 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if bg&31 == 4 {
		e = d
		g = i
		goto a
	}
f:
	c = i
	Q = i & 1
	goto t
u:
	if Q != 0 {
		t = c
		goto e
	}
	ap = base.B2i32(c == 0)
	R = c & 2
	goto v
w:
	if ap != 0 {
		goto g
	}
	if R != 0 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	switch bj&31 - 4 {
	case 0:
		X = c
		goto B
	default:
	case 6:
		t = c
		goto e
	case 11:
		goto T
	}
g:
	bk = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if bk&32 != 0 {
		goto h
	}
	as = 0
	if base.B2i32(R == as) == base.B2i32(c == as) {
		e = d
		g = c
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+4)))
	bl = *(*int32)(unsafe.Add(a, _consts[5]))
	if at == bl {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, _consts[37]))
	if bm == at {
		e = d
		g = c
		goto a
	}
h:
	goto x
T:
	aq = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ar = base.B2i32(aq != 1)
	if aq != 1 {
		e = d
		g = ar
		goto a
	}
	D = ar
	goto d
y:
	w = 0
	bo = m.G1
	if bo == 2 {
		goto U
	}
	j = c
	x = 1
	av = w
	aw = w
	ax = w
V:
	by = m.G1
	if by == 2 {
		goto W
	}
	S = w
X:
	bF = m.G1
	if bF == 0 {
		goto Y
	}
	q = av
	y = aw
	z = ax
Z:
	bH = m.G1
	az = 0
	if base.B2i32(bH == az)|base.B2i32(S == az) != 0 {
		goto aa
	}
	r = y
ab:
	bK = m.G1
	if bK != 0 {
		goto ac
	}
	T = base.B2i32(r == 0)
ad:
	bL = m.G1
	if bL == 0 {
		goto ae
	}
	aB = r
af:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(S == 1) != 0 {
		goto ag
	}
	W = j
ah:
	bR = m.G1
	if bR != 0 {
		goto ai
	}
	if W&-3 != 0 {
		goto aj
	}
	aC = 0
ak:
	aD = aC
al:
	aE = aD
am:
	bS = m.G1
	if bS == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b2 = m.G1
	if b2 == 1 {
		K = f
		L = d
		N = c
		O = 0
		goto b
	}
	C = aI
	goto z
U:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j = bt
	x = bx
	av = bu
	aw = bv
	ax = bw
	goto V
j:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aH
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aG
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 20
	aI = 0
	goto i
W:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	S = bE
	goto X
Y:
	bG = m.G0
	h = bG - 32
	m.G0 = h
	ay = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 303130
	q = h
	y = ay
	z = h + 8
	goto Z
aa:
	m.StepsLeft = b - 1
	bI = Fn10881(m, y, j, 140, z)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		aF = y
		aG = z
		aH = 0
		goto j
	}
	r = bI
	goto ab
ac:
	T = z
	goto ad
ae:
	if T != 0 {
		B = r
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if U == 0 {
		B = U
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(U+8)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bM&15 != 1 {
		B = A
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if bN != 3713 {
		B = A
		goto c
	}
	if j == x {
		goto ao
	}
	aA = 0
ap:
	aE = aA
	goto am
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	aB = B
	goto af
ao:
	aA = 6
	goto ap
ag:
	V = 1
	m.StepsLeft = b - 1
	bP = Fn10882(m, j, 140, V, q)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == V {
		aF = aB
		aG = T
		aH = V
		goto j
	}
	W = bP
	goto ah
ai:
	aD = W
	goto al
aj:
	aC = 6
	goto ak
an:
	m.G0 = q + 32
	aI = aE
	goto i
A:
	aJ = base.B2i32(C == 0)
	if C == 0 {
		e = d
		g = aJ
		goto a
	}
	D = aJ
	goto d
C:
	dq = *(*float64)(unsafe.Add(a, uint32(X+12)))
	Y = base.F64_eq(dq, float64(0))
	if Y != 0 {
		D = Y
		goto d
	}
	e = d
	g = Y
	goto a
D:
	aK = base.B2i32(t != 1)
	if t != 1 {
		e = d
		g = aK
		goto a
	}
	aL = aK
	goto E
F:
	b7 = *(*int32)(unsafe.Add(a, _consts[38]))
	b8 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	E = b8
	F = b7
	goto G
H:
	ca = m.G1
	if ca == 2 {
		goto aq
	}
	H = E
	Z = F
	aa = f
	ab = P
ar:
	cj = m.G1
	ck = m.G1
	if ck == 2 {
		goto as
	}
	aM = 0
at:
	if base.B2i32(cj == 0)|base.B2i32(aM == 0) != 0 {
		goto au
	}
	aO = H
av:
	ct = m.G1
	if ct == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aQ = 1
	cD = m.G1
	if cD == aQ {
		K = f
		L = E
		N = F
		O = aQ
		goto b
	}
	ac = aP
	goto I
aq:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 16
	ce = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(G)))
	cg = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = cf
	Z = cg
	aa = ch
	ab = ci
	goto ar
ax:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ab
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 16
	aP = 0
	goto k
as:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aM = cq
	goto at
au:
	aN = 1
	m.StepsLeft = b - 1
	cr = Fn10915(m, H, Z, aa, ab, aN)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == aN {
		goto ax
	}
	aO = cr
	goto av
aw:
	aP = aO
	goto k
J:
	m.G0 = o + 16
	m.StepsLeft = b
	return ac
L:
	aR = 0
	cG = m.G1
	if cG == 2 {
		goto ay
	}
	J = f
	ag = aR
	ah = 1
az:
	cO = m.G1
	if cO == 2 {
		goto aA
	}
	ai = aR
aB:
	cV = m.G1
	aS = 0
	if base.B2i32(cV == aS)|base.B2i32(ai == aS) != 0 {
		goto aC
	}
	aj = J
aD:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(ai == 1) != 0 {
		goto aE
	}
aF:
	c0 = m.G1
	if c0 == 0 {
		goto aG
	}
aH:
	da = m.G1
	if da == 1 {
		K = f
		L = ad
		N = ae
		O = 2
		goto b
	}
	goto M
ay:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 12
	cK = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(af)))
	cM = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(af)+8))
	J = cL
	ag = cM
	ah = cN
	goto az
l:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aV
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aU
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ah
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 12
	goto aH
aA:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	ai = cU
	goto aB
aC:
	m.StepsLeft = b - 1
	cW = Fn10848(m, J, ag, ah)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		aU = J
		aV = 0
		goto l
	}
	aj = cW
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5256(m, aj)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cZ = m.G1
	if cZ == aT {
		aU = aj
		aV = aT
		goto l
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	dd = *(*int32)(unsafe.Add(a, _consts[35]))
	al = dd
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5082(m, al, 25241829, o)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		K = al
		L = e
		N = g
		O = 3
		goto b
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4740(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, br, bs, bt, bu, bv, u, bw, bx, by, bz, bA, l, n, aG, f int32
	var aH, bB, bC, bD, bE, bF, bG, bH, e, bI, bJ, Y, F, G, bK, bL int32
	var aI, bM, bN, aJ, v, bO, H, bP, bQ, aK, Z, aL, bR, bS, I, bT int32
	var bU, aa, aM, bV, aN, bW, bX, J, bY, aO, w, x, bZ, aP, b0, b1 int32
	var b2, b3, b4, q, b5, b6, b7, b8, b9, ca, K, ab, ac, ad, ae, aQ int32
	var cb, cc, cd, ce, cf, cg, ch, aR, ci, cj, af, ck, aS, cl, cm, aT int32
	var cn, co, cp, cq, cr, cs, ct, r, cu, cv, cw, aU, aV, cx, ag, cy int32
	var d, c, ah, cz, cA, cB, o, cC, ai, cD, cE, cF, cG, cH, L, cI int32
	var cJ, cK, cL, N, aj, ak, al, cM, cN, cO, cP, cQ, cR, cS, cT, aW int32
	var aX, cU, cV, aY, cW, cX, cY, cZ, c0, c1, c2, O, c3, c4, c5, aZ int32
	var c6, y, c7, a0, am, c8, a1, c9, da, db, dc, dd, a2, de, df, P int32
	var a3, dg, dh, di, dj, dk, dl, dm, a4, dn, do, an, dp, a5, dq, dr int32
	var a6, ds, dt, du, dv, dw, dx, dy, a7, dz, dA, dB, a8, dC, z, dD int32
	var A, dE, a9, dF, dG, dH, dI, dJ, Q, dK, dL, dM, dN, ao, ap, aq int32
	var ar, dO, dP, dQ, dR, dS, dT, dU, dV, ba, bb, dW, dX, B, dY, dZ int32
	var d0, d1, d2, d3, d4, R, d5, d6, d7, bc, d8, S, d9, T, ea, eb int32
	var ec, ed, ee, s, ef, eg, eh, ei, ej, ek, as, U, at, V, au, bd int32
	var el, em, en, eo, ep, eq, er, av, es, et, p, aw, W, ax, C, eu int32
	var be, ay, ev, bf, bg, ew, ex, az, ey, bh, aA, aB, ez, eA, bi, eB int32
	var eC, bj, bk, bl, bm, eD, eE, eF, eG, eH, eI, t, eJ, eK, eL, eM int32
	var X, aC, aD, aE, eN, bn, bo, bp, bq, eO, eP, aF, eQ, eR, eS, g int32
	var h, i, j, k, eT, eU, eV, eW, eX, eY, D, eZ, e0, e1 int32
	_ = eA
	E = 0
	br = m.G1
	if br == 2 {
		goto i
	}
	l = l0
	n = l1
	aG = E
	f = E
	aH = E
j:
	bB = m.G1
	if bB == 2 {
		goto k
	}
	e = E
l:
	bI = m.G1
	if bI == 0 {
		goto m
	}
	F = aG
	G = aH
n:
	bK = m.G1
	if bK|F != 0 {
		goto o
	}
	v = n >> 1
p:
	bO = m.G1
	if bO != 0 {
		goto q
	}
	H = base.B2i32(v <= 0)
r:
	bP = m.G1
	if bP == 0 {
		goto s
	}
	I = H
t:
	bT = m.G1
	if bT == 0 {
		goto u
	}
	w = v
	x = I
v:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	ag = l
x:
	cy = m.G1
	if cy == 0 {
		X = ag
		aC = w
		aD = x
		aE = f
		goto b
	}
	d = ag
	c = w
	ah = x
y:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	o = ah
A:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(e == 3) != 0 {
		goto B
	}
	y = f
C:
	c7 = m.G1
	if base.B2i32(c7 == 0)&(y&1) != 0 {
		goto D
	}
	am = y
E:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	z = am
G:
	dD = m.G1
	if dD == 0 {
		goto H
	}
	A = o
I:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 5) != 0 {
		goto J
	}
	S = c
K:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(e == 6) != 0 {
		goto L
	}
M:
	X = d
	aC = S
	aD = A
	aE = z
b:
	eN = m.G1
	if eN == 0 {
		goto N
	}
	bn = X
	bo = aC
	bp = aD
	bq = aE
O:
	eO = m.G1
	if eO == 0 {
		goto P
	}
	aF = bn
Q:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(e == 7) != 0 {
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
i:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 20
	bv = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	bx = *(*int32)(unsafe.Add(a, uint32(u)+8))
	by = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(u)+4))
	l = bw
	n = bA
	aG = bx
	f = by
	aH = bz
	goto j
a:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = k
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = G
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 20
	m.StepsLeft = b
	return 0
k:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	e = bH
	goto l
m:
	bJ = m.G0
	Y = bJ - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = n
	F = base.B2i32(n&1 == 0)
	G = Y
	goto n
o:
	bL = m.G1
	aI = 0
	if base.B2i32(bL == aI)|base.B2i32(e == aI) != 0 {
		goto U
	}
	aJ = n
V:
	v = aJ
	goto p
U:
	m.StepsLeft = b - 1
	bM = Fn7453(m, n)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		g = l
		h = n
		i = F
		j = f
		k = 0
		goto a
	}
	aJ = bM
	goto V
q:
	H = F
	goto r
s:
	if H != 0 {
		bn = l
		bo = v
		bp = H
		bq = f
		goto O
	}
	bQ = m.G0
	aK = 16
	Z = bQ - aK
	m.G0 = Z
	m.StepsLeft = b - 1
	aL = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aL
	bR = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	m.StepsLeft = b - 1
	bS = Fn10829(m, bR)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + aK
	I = base.B2i32(bS != 0)
	goto t
u:
	if I != 0 {
		d = l
		c = v
		ah = I
		goto y
	}
	bU = m.G0
	aa = bU - 16
	m.G0 = aa
	m.StepsLeft = b - 1
	aM = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aM
	bV = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	m.StepsLeft = b - 1
	aN = Fn10853(m, bV)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		goto W
	}
	J = 0
X:
	m.G0 = aa + 16
	if J&1 != 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	bY = Fn10002(m, J)
	a = m.M
	b = m.StepsLeft
	aO = bY
Z:
	w = aO
	x = G + 12
	goto v
W:
	bW = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+32)))
	J = bX
	goto X
Y:
	aO = J<<8 | 14
	goto Z
w:
	aP = 0
	b0 = m.G1
	if b0 == 2 {
		goto aa
	}
	K = l
	ab = w
	ac = 1
	ad = x
	ae = 2330
	aQ = aP
ab:
	cb = m.G1
	if cb == 2 {
		goto ac
	}
	aR = aP
ad:
	ci = m.G1
	if ci == 0 {
		goto ae
	}
	af = aQ
af:
	ck = m.G1
	aS = 0
	if base.B2i32(ck == aS)|base.B2i32(aR == aS) != 0 {
		goto ag
	}
	aT = K
ah:
	cn = m.G1
	if cn == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aV = 1
	cx = m.G1
	if cx == aV {
		g = l
		h = w
		i = x
		j = f
		k = aV
		goto a
	}
	ag = aU
	goto x
aa:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 24
	b4 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	b6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(q)+20))
	K = b5
	ab = b6
	ac = b7
	ad = b8
	ae = b9
	aQ = ca
	goto ab
aj:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = af
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 24
	aU = 0
	goto c
ac:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aR = ch
	goto ad
ae:
	m.StepsLeft = b - 1
	cj = Fn5293(m)
	a = m.M
	b = m.StepsLeft
	af = cj
	goto af
ag:
	m.StepsLeft = b - 1
	cl = Fn4916(m, K, ab, ac, ad, ae, af)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto aj
	}
	aT = cl
	goto ah
ai:
	aU = aT
	goto c
z:
	m.StepsLeft = b - 1
	cA = Fn8111(m)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		g = d
		h = c
		i = ah
		j = f
		k = 2
		goto a
	}
	o = cA
	goto A
B:
	ai = 0
	cD = m.G1
	if cD == 2 {
		goto ak
	}
	N = d
	aj = 3121
	ak = ai
	al = ai
al:
	cM = m.G1
	cN = m.G1
	if cN == 2 {
		goto am
	}
	aW = ai
an:
	if base.B2i32(cM == 0)|base.B2i32(aW == 0) != 0 {
		goto ao
	}
	aY = N
ap:
	cW = m.G1
	if cW == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c6 = m.G1
	if c6 == 1 {
		g = d
		h = c
		i = o
		j = f
		k = 3
		goto a
	}
	y = aZ
	goto C
ak:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 16
	cH = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(L)))
	cJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(L)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	N = cI
	aj = cJ
	ak = cK
	al = cL
	goto al
ar:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = aX
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = al
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 16
	aZ = 0
	goto d
am:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 4
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	aW = cT
	goto an
ao:
	aX = 0
	m.StepsLeft = b - 1
	cU = Fn10897(m, N, aj, ak, al, 10, aX)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		goto ar
	}
	aY = cU
	goto ap
aq:
	aZ = aY
	goto d
D:
	a0 = base.B2i32(uint32(y>>1) < uint32(c))
	if uint32(y>>1) < uint32(c) {
		X = d
		aC = c
		aD = o
		aE = a0
		goto b
	}
	am = a0
	goto E
F:
	a1 = 0
	c9 = m.G1
	if c9 == 2 {
		goto as
	}
	P = c
	a3 = a1
at:
	dg = m.G1
	if dg == 2 {
		goto au
	}
	a4 = a1
av:
	dn = m.G1
	if dn == 0 {
		goto aw
	}
	an = a3
ax:
	dp = m.G1
	a5 = 0
	if base.B2i32(dp == a5)|base.B2i32(a4 == a5) != 0 {
		goto ay
	}
	a6 = P
az:
	ds = m.G1
	if ds == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dC = m.G1
	if dC == 1 {
		g = d
		h = c
		i = o
		j = am
		k = 4
		goto a
	}
	z = a8
	goto G
as:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 8
	dd = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dd)))
	de = *(*int32)(unsafe.Add(a, uint32(a2)))
	df = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	P = de
	a3 = df
	goto at
aB:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = P
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = an
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 8
	a8 = 0
	goto e
au:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	a4 = dm
	goto av
aw:
	do = *(*int32)(unsafe.Add(a, _consts[39]))
	an = do
	goto ax
ay:
	m.StepsLeft = b - 1
	dq = Fn4010(m, an, P)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto aB
	}
	a6 = dq
	goto az
aA:
	a8 = a6
	goto e
H:
	A = base.B2i32(o == 1) | base.B2i32(o < 0)
	goto I
J:
	a9 = 0
	dF = m.G1
	if dF == 2 {
		goto aC
	}
	ao = z
	ap = A
	aq = c
	ar = a9
aD:
	dO = m.G1
	dP = m.G1
	if dP == 2 {
		goto aE
	}
	ba = a9
aF:
	if base.B2i32(dO == 0)|base.B2i32(ba == 0) != 0 {
		goto aG
	}
	B = ar
aH:
	dY = m.G1
	if dY == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d8 = m.G1
	if d8 == 1 {
		g = d
		h = c
		i = A
		j = z
		k = 5
		goto a
	}
	S = bc
	goto K
aC:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 16
	dJ = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(Q)))
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	ao = dK
	ap = dL
	aq = dM
	ar = dN
	goto aD
aJ:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bb
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ao
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ar
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	bc = 0
	goto f
aE:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	ba = dV
	goto aF
aG:
	bb = 0
	m.StepsLeft = b - 1
	dW = Fn5648(m, bb, 20506, 16)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		goto aJ
	}
	B = dW
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = aq
	*(*int32)(unsafe.Add(a, uint32(B+8))) = ap
	*(*int32)(unsafe.Add(a, uint32(B+4))) = ao
	bc = B
	goto f
L:
	T = 0
	ea = m.G1
	if ea == 2 {
		goto aK
	}
	as = d
	U = 3169
	at = T
	V = 2331
	au = S
	bd = T
aL:
	el = m.G1
	if el == 2 {
		goto aM
	}
	av = T
aN:
	es = m.G1
	if es == 0 {
		goto aO
	}
	W = as
	ax = at
	C = bd
aP:
	eu = m.G1
	if W != 0 {
		goto aQ
	}
	be = 1
aR:
	ay = 0
	ev = m.G1
	if base.B2i32(ev == ay)|base.B2i32(av == ay) != 0 {
		goto aS
	}
	bf = ay
aT:
	if bf != 0 {
		goto aU
	}
	az = ax
aV:
	ey = m.G1
	if ey == 0 {
		goto aW
	}
	aA = W
	aB = U
aX:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(av == 1) != 0 {
		goto aY
	}
aZ:
	eC = m.G1
	if eC == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eM = m.G1
	if eM == 1 {
		g = d
		h = S
		i = A
		j = z
		k = 6
		goto a
	}
	goto M
aK:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 24
	ee = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(s)))
	eg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(s)+20))
	as = ef
	U = eg
	at = eh
	V = ei
	au = ej
	bd = ek
	goto aL
h:
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = bm
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + 4
	eI = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = C
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 24
	goto g
aM:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	av = er
	goto aN
aO:
	et = m.G0
	p = et - 32
	m.G0 = p
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = aw
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = as
	W = base.B2i32(V == aw)
	ax = aw
	C = p
	goto aP
aQ:
	be = eu
	goto aR
aS:
	bf = be
	goto aT
aU:
	bg = 0
	m.StepsLeft = b - 1
	ew = Fn8096(m, V, au, bg, -1)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		bj = W
		bk = U
		bl = ax
		bm = bg
		goto h
	}
	az = ew
	goto aV
aW:
	bh = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = bh
	aA = C + 8
	aB = bh
	goto aX
aY:
	m.StepsLeft = b - 1
	eA = Fn11089(m, 5054, aA, az, aB)
	a = m.M
	b = m.StepsLeft
	bi = 1
	eB = m.G1
	if eB == bi {
		bj = aA
		bk = aB
		bl = az
		bm = bi
		goto h
	}
	goto aZ
a0:
	m.G0 = C + 32
	goto g
N:
	m.G0 = G + 16
	m.StepsLeft = b
	return X
P:
	eP = *(*int32)(unsafe.Add(a, _consts[24]))
	aF = eP
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5082(m, aF, 25254723, 0)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		g = aF
		h = bo
		i = bp
		j = bq
		k = 7
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, J, K, L, N, O, h, P, Q, R, S, c, i, r, s, T int32
	var U, V, W, X, Y, Z, d, aa, ab, v, ac, w, j, x, y, ad int32
	var ae, af, z, ag, A, B, ah, ai, t, aj, C, ak, al, k, am, D int32
	var an, ao, E, ap, aq, l, ar, as, at, F, au, av, n, aw, ax, ay int32
	var G, az, aA, o, aB, aC, aD, H, aE, aF, p, aG, aH, aI, I, aJ int32
	var aK, u, aL, aM, aN, e, f, aO, aP, aQ, aR, aS, aT, q, aU, aV int32
	var aW int32
	g = 0
	J = m.G1
	if J == 2 {
		goto b
	}
	c = l0
	i = l1
	r = l2
	s = l3
c:
	T = m.G1
	if T == 2 {
		goto d
	}
	d = g
e:
	aa = m.G1
	if aa == 0 {
		goto f
	}
	w = g
	j = g
	x = g
	y = g
g:
	ad = m.G1
	if ad == 0 {
		goto h
	}
i:
	ag = m.G1
	A = 0
	if base.B2i32(ag == A)|base.B2i32(d == A) != 0 {
		goto j
	}
	t = c
k:
	aj = m.G1
	if aj == 0 {
		goto l
	}
	C = t
m:
	ak = m.G1
	if ak == 0 {
		goto n
	}
	k = C
o:
	am = m.G1
	if base.B2i32(am == 0)|base.B2i32(d == 1) != 0 {
		goto p
	}
q:
	ao = m.G1
	if ao == 0 {
		goto r
	}
	E = k
s:
	ap = m.G1
	if ap == 0 {
		goto t
	}
	l = E
u:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(d == 2) != 0 {
		goto v
	}
w:
	at = m.G1
	if at == 0 {
		goto x
	}
	F = l
y:
	au = m.G1
	if au == 0 {
		goto z
	}
	n = F
A:
	aw = m.G1
	if base.B2i32(aw == 0)|base.B2i32(d == 3) != 0 {
		goto B
	}
C:
	ay = m.G1
	if ay == 0 {
		goto D
	}
	G = n
E:
	az = m.G1
	if az == 0 {
		goto F
	}
	o = G
G:
	aB = m.G1
	if base.B2i32(aB == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
I:
	aD = m.G1
	if aD == 0 {
		goto J
	}
	H = o
K:
	aE = m.G1
	if aE == 0 {
		goto L
	}
	p = H
M:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(d == 5) != 0 {
		goto N
	}
O:
	aI = m.G1
	if aI == 0 {
		goto P
	}
	I = p
Q:
	aJ = m.G1
	if aJ == 0 {
		goto R
	}
	u = I
S:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(d == 6) != 0 {
		goto T
	}
U:
	aN = m.G1
	if aN == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 16
	O = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	R = *(*int32)(unsafe.Add(a, uint32(h)+8))
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c = P
	i = Q
	r = R
	s = S
	goto c
a:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = f
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = s
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 16
	m.StepsLeft = b
	return 0
d:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	d = Z
	goto e
f:
	ab = *(*int32)(unsafe.Add(a, _consts[33]))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+24)))
	w = ac
	j = v & 3
	x = v
	y = base.B2i32(i != -1)
	goto g
h:
	if j|y == 0 {
		C = c
		goto m
	}
	if j == 3 {
		E = c
		goto s
	}
	if c == w {
		F = c
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	if ae != 0 {
		G = c
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	if af != 0 {
		H = c
		goto K
	}
	if j != 0 {
		goto W
	}
	z = 1
X:
	if z == 0 {
		I = c
		goto Q
	}
	goto i
W:
	z = x & 4
	goto X
j:
	B = 0
	m.StepsLeft = b - 1
	ah = Fn4866(m, c, i, r, s, c, B)
	a = m.M
	b = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		e = c
		f = B
		goto a
	}
	t = ah
	goto k
l:
	m.StepsLeft = b
	return t
n:
	al = *(*int32)(unsafe.Add(a, _consts[41]))
	k = al
	goto o
p:
	m.StepsLeft = b - 1
	Fn5082(m, k, 25220112, 0)
	a = m.M
	b = m.StepsLeft
	D = 1
	an = m.G1
	if an == D {
		e = k
		f = D
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aq = *(*int32)(unsafe.Add(a, _consts[41]))
	l = aq
	goto u
v:
	m.StepsLeft = b - 1
	Fn5082(m, l, 25220325, 0)
	a = m.M
	b = m.StepsLeft
	as = m.G1
	if as == 1 {
		e = l
		f = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	av = *(*int32)(unsafe.Add(a, _consts[41]))
	n = av
	goto A
B:
	m.StepsLeft = b - 1
	Fn5082(m, n, 25220076, 0)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		e = n
		f = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	aA = *(*int32)(unsafe.Add(a, _consts[41]))
	o = aA
	goto G
H:
	m.StepsLeft = b - 1
	Fn5082(m, o, 25357860, 0)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		e = o
		f = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aF = *(*int32)(unsafe.Add(a, _consts[41]))
	p = aF
	goto M
N:
	m.StepsLeft = b - 1
	Fn5082(m, p, 25220230, 0)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		e = p
		f = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	aK = *(*int32)(unsafe.Add(a, _consts[41]))
	u = aK
	goto S
T:
	m.StepsLeft = b - 1
	Fn5082(m, u, 25220151, 0)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		e = u
		f = 6
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aW = *(*int32)(unsafe.Add(a, _consts[44]))
	aX = *(*int32)(unsafe.Add(a, _consts[45]))
	x = aX
	h = aW
	goto j
k:
	m.StepsLeft = b - 1
	aZ = Fn7644(m, c, x)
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
		a4 = *(*int32)(unsafe.Add(a, _consts[46]))
		z = a4
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[45]))
	j = c
	F = y
	s = a3
	G = f
	goto b
q:
	m.StepsLeft = b - 1
	a6 = Fn7644(m, c, z)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[44]))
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
	C = 27751200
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
	m.StepsLeft = b - 1
	aj = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aj
	bu = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+12)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+328)))
	T = bw
	U = S
	goto M
N:
	m.StepsLeft = b - 1
	by = Fn5659(m, T, Q, R, C)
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
	bO = *(*int32)(unsafe.Add(a, _consts[47]))
	D = bO
	goto x
R:
	ao = an
	goto S
y:
	E = 0
	m.StepsLeft = b - 1
	bQ = Fn4918(m, i, c, D, E, E, E, 2, E)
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
	H = 27751200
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
	m.StepsLeft = b - 1
	at = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = at
	cc = *(*int32)(unsafe.Add(a, uint32(at+28)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+12)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd+328)))
	Z = ce
	aa = Y
	goto Y
Z:
	m.StepsLeft = b - 1
	cg = Fn5659(m, Z, W, X, H)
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
	cx = Fn4918(m, v, j, I, J, K, L, 2, N)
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
func Fn4981(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aU, aV, aW, aX, aY, v, aZ, a0, a1, a2, a3, c, e, F, ar int32
	var g, a4, a5, a6, a7, a8, a9, ba, f, bb, q, bc, G, H, w, bd int32
	var as, be, at, bf, bg, bh, au, I, bi, av, aw, V, J, h, bj, K int32
	var W, X, bk, ax, bl, bm, ay, bn, az, bo, x, aA, r, Y, bp, s int32
	var bq, br, bs, bt, bu, t, bv, bw, bx, by, bz, bA, d, aB, aC, L int32
	var Z, N, bB, bC, bD, bE, bF, bG, bH, aa, bI, ab, bJ, aD, aE, O int32
	var ac, bK, ad, ae, af, aF, bL, y, P, Q, R, S, bM, aG, bN, bO int32
	var ag, bP, ah, ai, aj, ak, al, bQ, bR, aH, bS, aI, T, bT, aJ, aK int32
	var aL, aM, aN, aO, bU, bV, bW, bX, bY, bZ, u, b0, b1, b2, aP, b3 int32
	var i, b4, U, b5, b6, b7, b8, z, A, B, C, b9, ca, cb, am, an int32
	var ao, ap, cc, cd, ce, aQ, aR, aS, aT, cf, cg, aq, ch, ci, cj, j int32
	var k, l, n, o, p, ck, cl, cm, cn, co, cp, D, cq, cr, cs int32
	E = 0
	aU = m.G1
	if aU == 2 {
		goto h
	}
	c = l0
	e = l1
	F = E
	ar = E
	g = E
i:
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	f = E
k:
	bb = m.G1
	if bb != 0 {
		goto l
	}
	q = base.B2i32(c == 0)
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	H = F
	w = q
o:
	bd = m.G1
	if w != 0 {
		goto p
	}
	as = 1
q:
	if as != 0 {
		goto r
	}
	I = H
s:
	bi = m.G1
	if bi == 0 {
		goto t
	}
	V = I
	J = w
	h = g
u:
	bj = m.G1
	if bj == 0 {
		goto v
	}
	X = V
w:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	bm = m.G1
	if bm == 0 {
		goto z
	}
	ay = X
A:
	bn = m.G1
	if bn == 0 {
		goto B
	}
	r = ay
	Y = J
C:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	i = e
E:
	b4 = m.G1
	if b4 == 0 {
		goto F
	}
	U = Y
G:
	b5 = m.G1
	if b5 == 0 {
		goto H
	}
I:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
b:
	b8 = m.G1
	if b8 == 0 {
		goto K
	}
	z = i
	A = r
	B = U
	C = h
c:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	cb = m.G1
	if cb == 0 {
		goto N
	}
	am = z
	an = A
	ao = B
	ap = C
O:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	ce = m.G1
	if ce == 0 {
		goto R
	}
	aQ = am
	aR = an
	aS = ao
	aT = ap
S:
	cf = m.G1
	if cf == 0 {
		goto T
	}
	aq = c
U:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(f == 6) != 0 {
		goto V
	}
W:
	cj = m.G1
	if cj == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 20
	aY = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = aZ
	e = a3
	F = a0
	ar = a1
	g = a2
	goto i
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = p
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = o
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 20
	m.StepsLeft = b
	return 0
j:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	f = ba
	goto k
l:
	q = ar
	goto m
n:
	if q != 0 {
		z = e
		A = F
		B = q
		C = g
		goto c
	}
	if c&3 != 0 {
		z = e
		A = F
		B = q
		C = g
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&2048 != 0 {
		z = e
		A = G
		B = q
		C = g
		goto c
	}
	H = G
	w = base.B2i32(G&16415 != 16389)
	goto o
p:
	as = bd
	goto q
r:
	be = m.G1
	at = 0
	if base.B2i32(be == at)|base.B2i32(f == at) != 0 {
		goto Y
	}
Z:
	bg = m.G1
	if bg != 0 {
		goto aa
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	au = bh
ab:
	I = au
	goto s
Y:
	m.StepsLeft = b - 1
	Fn9565(m, c)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		j = c
		k = e
		l = H
		n = w
		o = g
		p = 0
		goto a
	}
	goto Z
aa:
	au = H
	goto ab
t:
	if I&31 != 12 {
		am = e
		an = I
		ao = w
		ap = g
		goto O
	}
	av = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aw = av & -2
	V = aw
	J = aw
	h = av
	goto u
v:
	K = V
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 27751940 {
		ay = K
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(K+52)))
	if W != 0 {
		K = W
		goto ac
	}
	X = W
	goto w
x:
	m.StepsLeft = b - 1
	Fn5122(m, J, 27751940)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bl = m.G1
	if bl == ax {
		j = c
		k = e
		l = X
		n = J
		o = h
		p = ax
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	az = c + 20
	if h&1 == 0 {
		goto ad
	}
	x = az
ae:
	aA = base.B2i32(x == 0)
	if x == 0 {
		aQ = e
		aR = x
		aS = aA
		aT = h
		goto S
	}
	r = x
	Y = aA
	goto C
ad:
	bo = *(*int32)(unsafe.Add(a, uint32(az)))
	x = bo
	goto ae
D:
	s = 0
	bq = m.G1
	if bq == 2 {
		goto af
	}
	d = e
	aB = s
	aC = s
	L = s
	Z = s
	N = s
ag:
	bB = m.G1
	if bB == 2 {
		goto ah
	}
	aa = s
ai:
	bI = m.G1
	if bI != 0 {
		goto aj
	}
	ab = base.B2i32(d == 0)
ak:
	bJ = m.G1
	if bJ == 0 {
		goto al
	}
	O = ab
	ac = aC
am:
	bK = m.G1
	if bK == 0 {
		goto an
	}
	y = O
	P = ac
	Q = L
	R = Z
	S = N
ao:
	bM = m.G1
	aG = 0
	if base.B2i32(bM == aG)|base.B2i32(aa == aG) != 0 {
		goto ap
	}
	ag = P
aq:
	bP = m.G1
	if bP == 0 {
		goto ar
	}
as:
	ah = y
	ai = ag
	aj = Q
	ak = R
	al = S
e:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(aa == 1) != 0 {
		goto at
	}
	aI = d
au:
	T = aI
d:
	bT = m.G1
	if bT == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b3 = m.G1
	if b3 == 1 {
		j = c
		k = e
		l = r
		n = Y
		o = h
		p = 2
		goto a
	}
	i = aP
	goto E
af:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 24
	bu = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(t)))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(t)+16))
	by = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bz = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d = bv
	aB = bA
	aC = bz
	L = bw
	Z = bx
	N = by
	goto ag
g:
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = aO
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 4
	bZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = aN
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 24
	aP = 0
	goto f
ah:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	aa = bH
	goto ai
aj:
	ab = aB
	goto ak
al:
	if ab != 0 {
		T = d
		goto d
	}
	if d&3 != 0 {
		T = d
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	aE = aD & 2048
	if aE != 0 {
		T = d
		goto d
	}
	O = aD & 16789504
	ac = aE
	goto am
an:
	if O != 0 {
		ah = O
		ai = ac
		aj = L
		ak = Z
		al = N
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ae = d + 16
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af <= ad {
		ah = ad
		ai = af
		aj = L
		ak = ae
		al = N
		goto e
	}
	aF = d + 20
	bL = *(*int32)(unsafe.Add(a, uint32(aF)))
	y = ad
	P = af
	Q = bL
	R = ae
	S = aF
	goto ao
ap:
	m.StepsLeft = b - 1
	bN = Fn5844(m, Q, y, 4, P)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		aJ = y
		aK = P
		aL = Q
		aM = R
		aN = S
		aO = 0
		goto g
	}
	ag = bN
	goto aq
ar:
	*(*int32)(unsafe.Add(a, uint32(R))) = y
	*(*int32)(unsafe.Add(a, uint32(S))) = ag
	goto as
at:
	m.StepsLeft = b - 1
	bR = Fn7648(m, d)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bS = m.G1
	if bS == aH {
		aJ = ah
		aK = ai
		aL = aj
		aM = ak
		aN = al
		aO = aH
		goto g
	}
	aI = bR
	goto au
av:
	aP = T
	goto f
F:
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	U = base.B2i32(i == 0)
	goto G
H:
	if U != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn5652(m, c, i)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		j = c
		k = i
		l = r
		n = U
		o = h
		p = 3
		goto a
	}
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = -1
	m.StepsLeft = b
	return c
L:
	m.StepsLeft = b - 1
	Fn5226(m, c)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		j = c
		k = z
		l = A
		n = B
		o = C
		p = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	Fn5123(m, c, 25234911)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		j = c
		k = am
		l = an
		n = ao
		o = ap
		p = 5
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	cg = *(*int32)(unsafe.Add(a, _consts[24]))
	aq = cg
	goto U
V:
	m.StepsLeft = b - 1
	Fn5082(m, aq, 25234899, 0)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		j = aq
		k = aQ
		l = aR
		n = aS
		o = aT
		p = 6
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, as, at, au, av, aw, h, ax, ay, az, aA, aB, aC, c, d, Z int32
	var n, aa, o, aD, aE, aF, aG, aH, aI, aJ, i, aK, aL, L, j, e int32
	var aM, aN, ab, ac, N, y, z, aO, A, O, P, aP, ad, aQ, aR, ae int32
	var aS, af, aT, Q, aU, ag, ah, p, f, R, k, aV, S, aW, aX, T int32
	var aY, q, aZ, a0, B, a1, ai, a2, a3, a4, a5, a6, C, a7, a8, a9 int32
	var ba, D, U, V, W, bb, bc, bd, be, bf, bg, bh, bi, aj, ak, bj int32
	var bk, al, bl, bm, bn, bo, bp, bq, br, E, bs, bt, bu, am, bv, g int32
	var bw, F, bx, by, bz, bA, X, bB, an, ao, ap, aq, Y, ar, bC, r int32
	var G, H, I, J, bD, bE, bF, s, t, u, v, w, x, bG, bH, bI int32
	var bJ, bK, bL, l, bM, bN, bO int32
	K = 0
	as = m.G1
	if as == 2 {
		goto e
	}
	c = l0
	d = l1
	Z = l2
	n = l3
	aa = K
	o = K
f:
	aD = m.G1
	if aD == 2 {
		goto g
	}
	i = K
h:
	aK = m.G1
	if aK == 0 {
		goto i
	}
	j = Z
	e = aa
j:
	aM = m.G1
	if aM == 0 {
		goto k
	}
	N = j
	y = n
	z = o
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	P = N
n:
	aP = m.G1
	ad = 0
	if base.B2i32(aP == ad)|base.B2i32(i == ad) != 0 {
		goto o
	}
p:
	aR = m.G1
	if aR == 0 {
		goto q
	}
	ae = P
r:
	aS = m.G1
	if aS == 0 {
		goto s
	}
	p = c
	f = ae
	R = y
	k = z
t:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	T = R
v:
	aY = m.G1
	if aY != 0 {
		goto w
	}
	q = T & -3
x:
	aZ = m.G1
	if aZ == 0 {
		goto y
	}
	B = p
z:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	g = B
B:
	bw = m.G1
	if bw == 0 {
		goto C
	}
	F = f
D:
	bx = m.G1
	if bx == 0 {
		goto E
	}
F:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
b:
	bA = m.G1
	if bA == 0 {
		goto H
	}
	ao = g
	ap = F
I:
	aq = ao
	Y = d
	ar = ap
J:
	bC = m.G1
	if bC == 0 {
		goto K
	}
	r = aq
	G = Y
	H = ar
	I = q
	J = k
c:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(i == 4) != 0 {
		goto L
	}
M:
	bF = m.G1
	if bF == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 24
	aw = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	ay = *(*int32)(unsafe.Add(a, uint32(h)+8))
	az = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = ax
	d = aC
	Z = ay
	n = az
	aa = aA
	o = aB
	goto f
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = x
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = w
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 24
	m.StepsLeft = b
	return 0
g:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	i = aJ
	goto h
i:
	aL = m.G0
	L = aL - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = c
	j = base.B2i32(c == 0)
	e = L
	goto j
k:
	if j != 0 {
		r = c
		G = d
		H = j
		I = n
		J = o
		goto c
	}
	if c&3 != 0 {
		r = c
		G = d
		H = j
		I = n
		J = o
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN&31 != 12 {
		r = c
		G = d
		H = j
		I = n
		J = o
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ac = ab & -2
	N = ac
	y = ac
	z = ab
	goto l
m:
	A = N
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 27751496 {
		ae = A
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if O != 0 {
		A = O
		goto O
	}
	P = O
	goto n
o:
	m.StepsLeft = b - 1
	Fn5122(m, y, 27751496)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		s = c
		t = d
		u = P
		v = y
		w = z
		x = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	af = c + 20
	if z&1 == 0 {
		goto P
	}
	Q = af
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	ag = d + 8
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	p = Q
	f = ag
	R = ah
	k = aU
	goto t
P:
	aT = *(*int32)(unsafe.Add(a, uint32(af)))
	Q = aT
	goto Q
u:
	S = 1
	m.StepsLeft = b - 1
	aW = Fn10882(m, k, 141, S, e)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == S {
		s = p
		t = d
		u = f
		v = R
		w = k
		x = S
		goto a
	}
	T = aW
	goto v
w:
	q = T
	goto x
y:
	if q != 0 {
		a0 = *(*int32)(unsafe.Add(a, uint32(p)))
		B = a0
		goto z
	}
	aq = p
	Y = 0
	ar = f
	goto J
A:
	ai = 2
	a2 = m.G1
	if a2 == ai {
		goto R
	}
	D = B
	U = 1
	V = f
	W = ai
S:
	bb = m.G1
	bc = m.G1
	if bc == 2 {
		goto T
	}
	aj = 0
U:
	if base.B2i32(bb == 0)|base.B2i32(aj == 0) != 0 {
		goto V
	}
	al = D
W:
	bl = m.G1
	if bl == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bv = m.G1
	if bv == 1 {
		s = B
		t = d
		u = f
		v = q
		w = k
		x = 2
		goto a
	}
	g = am
	goto B
R:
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
	D = a7
	U = a8
	V = a9
	W = ba
	goto S
Y:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = ak
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = W
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 16
	am = 0
	goto d
T:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	aj = bi
	goto U
V:
	ak = 0
	m.StepsLeft = b - 1
	bj = Fn8104(m, D, U, V, W, ak)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto Y
	}
	al = bj
	goto W
X:
	am = al
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	F = base.B2i32(g == 0)
	goto D
E:
	if F != 0 {
		goto b
	}
	if g&3 != 0 {
		goto b
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn5652(m, d, g)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		s = g
		t = d
		u = F
		v = q
		w = k
		x = 3
		goto a
	}
	goto b
H:
	X = d + 12
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	an = bB & -3
	*(*int32)(unsafe.Add(a, uint32(X))) = an
	ao = X
	ap = an
	goto I
K:
	m.G0 = e + 16
	m.StepsLeft = b
	return Y
L:
	m.StepsLeft = b - 1
	Fn5123(m, r, 25166915)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		s = r
		t = G
		u = H
		v = I
		w = J
		x = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aq, ar, as, at, au, g, av, aw, ax, ay, az, aA, c, h, aa int32
	var l, n, ab, aB, aC, aD, aE, aF, aG, aH, i, aI, aJ, K, j, d int32
	var aK, aL, ac, ad, L, x, y, aM, z, N, O, aN, ae, aO, aP, af int32
	var aQ, ag, aR, P, aS, ah, aT, o, p, e, A, aU, Q, aV, aW, R int32
	var aX, q, aY, aZ, B, a0, ai, a1, a2, a3, a4, a5, C, a6, a7, a8 int32
	var a9, D, S, T, U, ba, bb, bc, bd, be, bf, bg, bh, aj, ak, bi int32
	var bj, al, bk, bl, bm, bn, bo, bp, bq, E, br, bs, bt, am, bu, f int32
	var bv, F, bw, V, W, bx, by, X, bz, Y, bA, an, ao, ap, Z, bB int32
	var r, G, H, I, bC, bD, bE, s, t, u, v, w, bF, bG, bH, bI int32
	var bJ, bK, k, bL, bM, bN int32
	J = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	c = l0
	h = l1
	aa = l2
	l = l3
	n = J
	ab = J
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	i = J
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	j = aa
	d = ab
j:
	aK = m.G1
	if aK == 0 {
		goto k
	}
	L = j
	x = l
	y = n
l:
	aM = m.G1
	if aM == 0 {
		goto m
	}
	O = L
n:
	aN = m.G1
	ae = 0
	if base.B2i32(aN == ae)|base.B2i32(i == ae) != 0 {
		goto o
	}
p:
	aP = m.G1
	if aP == 0 {
		goto q
	}
	af = O
r:
	aQ = m.G1
	if aQ == 0 {
		goto s
	}
	o = c
	p = af
	e = x
	A = y
t:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(i == 1) != 0 {
		goto u
	}
	R = A
v:
	aX = m.G1
	if aX != 0 {
		goto w
	}
	q = R & -3
x:
	aY = m.G1
	if aY == 0 {
		goto y
	}
	B = o
z:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
	f = B
B:
	bv = m.G1
	if bv == 0 {
		goto C
	}
	F = p
D:
	bw = m.G1
	if bw == 0 {
		goto E
	}
	W = F
F:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(i == 3) != 0 {
		goto G
	}
H:
	X = W
c:
	bz = m.G1
	if bz == 0 {
		goto I
	}
	an = f
	ao = X
J:
	ap = an
	Z = ao
K:
	bB = m.G1
	if bB == 0 {
		goto L
	}
	r = ap
	G = Z
	H = e
	I = q
b:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	bE = m.G1
	if bE == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+16))
	az = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = av
	h = aA
	aa = aw
	l = ax
	n = ay
	ab = az
	goto f
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = w
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = d
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 24
	m.StepsLeft = b
	return 0
g:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	i = aH
	goto h
i:
	aJ = m.G0
	K = aJ - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	j = base.B2i32(c == 0)
	d = K
	goto j
k:
	if j != 0 {
		r = c
		G = j
		H = l
		I = n
		goto b
	}
	if c&3 != 0 {
		r = c
		G = j
		H = l
		I = n
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL&31 != 12 {
		r = c
		G = j
		H = l
		I = n
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ad = ac & -2
	L = ad
	x = ad
	y = ac
	goto l
m:
	z = L
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 27751496 {
		af = z
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if N != 0 {
		z = N
		goto P
	}
	O = N
	goto n
o:
	m.StepsLeft = b - 1
	Fn5122(m, x, 27751496)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		s = c
		t = O
		u = x
		v = y
		w = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ag = c + 20
	if y&1 == 0 {
		goto Q
	}
	P = ag
R:
	aS = *(*int32)(unsafe.Add(a, uint32(P+4)))
	ah = h + 8
	aT = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	o = P
	p = 0
	e = ah
	A = aS
	goto t
Q:
	aR = *(*int32)(unsafe.Add(a, uint32(ag)))
	P = aR
	goto R
u:
	Q = 1
	m.StepsLeft = b - 1
	aV = Fn10882(m, A, 141, Q, d)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == Q {
		s = o
		t = p
		u = e
		v = A
		w = Q
		goto a
	}
	R = aV
	goto v
w:
	q = R
	goto x
y:
	if q != 0 {
		ap = o
		Z = p
		goto K
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	B = aZ
	goto z
A:
	ai = 2
	a1 = m.G1
	if a1 == ai {
		goto S
	}
	D = B
	S = 1
	T = e
	U = ai
T:
	ba = m.G1
	bb = m.G1
	if bb == 2 {
		goto U
	}
	aj = 0
V:
	if base.B2i32(ba == 0)|base.B2i32(aj == 0) != 0 {
		goto W
	}
	al = D
X:
	bk = m.G1
	if bk == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bu = m.G1
	if bu == 1 {
		s = B
		t = p
		u = e
		v = q
		w = 2
		goto a
	}
	f = am
	goto B
S:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 16
	a5 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = a6
	S = a7
	T = a8
	U = a9
	goto T
Z:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ak
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = U
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 16
	am = 0
	goto d
U:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	aj = bh
	goto V
W:
	ak = 0
	m.StepsLeft = b - 1
	bi = Fn8104(m, D, S, T, U, ak)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		goto Z
	}
	al = bi
	goto X
Y:
	am = al
	goto d
C:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	F = base.B2i32(f == 0)
	goto D
E:
	if F != 0 {
		X = F
		goto c
	}
	V = f & 3
	if V != 0 {
		X = V
		goto c
	}
	W = V
	goto F
G:
	m.StepsLeft = b - 1
	Fn5652(m, h, f)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		s = f
		t = W
		u = e
		v = q
		w = 3
		goto a
	}
	goto H
I:
	Y = h + 12
	bA = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = bA & -3
	an = Y
	ao = h
	goto J
L:
	m.G0 = d + 16
	m.StepsLeft = b
	return Z
M:
	m.StepsLeft = b - 1
	Fn5123(m, r, 25166915)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		s = r
		t = G
		u = H
		v = I
		w = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, av, aw, ax, ay, az, f, aA, aB, aC, aD, aE, aF, aG, c, r int32
	var s, t, u, Z, v, aH, aI, aJ, aK, aL, aM, aN, g, aO, j, aP int32
	var aQ, aa, ab, L, B, d, aR, C, N, O, aS, ac, aT, aU, ad, aV int32
	var ae, aW, P, af, aX, Q, w, R, k, aY, aZ, a0, ag, a1, ah, x int32
	var a2, e, a3, ai, a4, aj, a5, ak, al, D, S, a6, a7, a8, T, E int32
	var a9, U, ba, bb, bc, bd, be, V, bf, bg, bh, y, am, an, bi, bj int32
	var bk, bl, bm, bn, bo, ao, bp, ap, bq, F, G, br, aq, W, bs, bt int32
	var h, bu, X, ar, bv, as, at, bw, bx, by, bz, bA, bB, Y, bC, bD int32
	var bE, au, bF, H, bG, bH, bI, z, I, J, K, bJ, bK, bL, l, n int32
	var o, p, q, bM, bN, bO, bP, bQ, bR, i, bS, bT, bU int32
	A = 0
	av = m.G1
	if av == 2 {
		goto d
	}
	c = l0
	r = l1
	s = l2
	t = l3
	u = A
	Z = A
	v = A
e:
	aH = m.G1
	if aH == 2 {
		goto f
	}
	g = A
g:
	aO = m.G1
	if aO != 0 {
		goto h
	}
	j = base.B2i32(c == 0)
i:
	aP = m.G1
	if aP == 0 {
		goto j
	}
	L = u
	B = j
	d = v
k:
	aR = m.G1
	if aR == 0 {
		goto l
	}
	O = L
m:
	aS = m.G1
	ac = 0
	if base.B2i32(aS == ac)|base.B2i32(g == ac) != 0 {
		goto n
	}
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	ad = O
q:
	aV = m.G1
	if aV == 0 {
		goto r
	}
	w = c
	R = ad
	k = B
s:
	aY = m.G1
	if aY|k == 0 {
		x = w >> 1
		goto t
	}
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	ah = w
v:
	x = ah
t:
	a2 = m.G1
	if a2 != 0 {
		goto w
	}
	e = x - 1
x:
	a3 = m.G1
	if a3 == 0 {
		goto y
	}
	D = x
	S = k
z:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
B:
	a8 = m.G1
	if a8 == 0 {
		goto C
	}
	T = D
	E = S
D:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(g == 3) != 0 {
		goto E
	}
	H = T
F:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	bI = m.G1
	if bI == 0 {
		goto I
	}
	z = H
	I = e
	J = E
	K = d
b:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
K:
	bL = m.G1
	if bL == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 28
	az = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aA
	r = aG
	s = aB
	t = aC
	u = aD
	Z = aE
	v = aF
	goto e
a:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = q
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = p
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 28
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
	g = aN
	goto g
h:
	j = Z
	goto i
j:
	if j != 0 {
		z = c
		I = u
		J = j
		K = v
		goto b
	}
	if c&3 != 0 {
		z = c
		I = u
		J = j
		K = v
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aQ&31 != 12 {
		z = c
		I = u
		J = j
		K = v
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ab = aa & -2
	L = ab
	B = ab
	d = aa
	goto k
l:
	C = L
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 27751496 {
		ad = C
		goto q
	}
	N = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if N != 0 {
		C = N
		goto M
	}
	O = N
	goto m
n:
	m.StepsLeft = b - 1
	Fn5122(m, B, 27751496)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		l = c
		n = O
		o = B
		p = d
		q = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ae = c + 20
	if d&1 == 0 {
		goto N
	}
	P = ae
O:
	m.StepsLeft = b - 1
	af = Fn4040(m, s, t)
	a = m.M
	b = m.StepsLeft
	if af == 2 {
		goto P
	}
	Q = af
Q:
	w = Q
	R = P
	k = base.B2i32(Q&1 == 0)
	goto s
N:
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	P = aW
	goto O
P:
	aX = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aX
	goto Q
u:
	m.StepsLeft = b - 1
	a0 = Fn7453(m, w)
	a = m.M
	b = m.StepsLeft
	ag = 1
	a1 = m.G1
	if a1 == ag {
		l = w
		n = R
		o = k
		p = d
		q = ag
		goto a
	}
	ah = a0
	goto v
w:
	e = R
	goto x
y:
	if e == 0 {
		goto R
	}
	a5 = base.B2i32(x+1073741823 < 0)
	if x+1073741823 < 0 {
		T = a5
		E = k
		goto D
	}
	ak = k
S:
	al = 1
	D = e<<(uint(al)%32) | al
	S = ak
	goto z
R:
	ai = r + 12
	a4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = a4 | 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	ak = aj
	goto S
A:
	m.StepsLeft = b - 1
	Fn4027(m, s, t, D)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		l = D
		n = e
		o = S
		p = d
		q = 2
		goto a
	}
	goto B
C:
	m.StepsLeft = b
	return r
E:
	U = 0
	ba = m.G1
	if ba == 2 {
		goto T
	}
	y = e
	am = U
	an = U
U:
	bi = m.G1
	if bi == 2 {
		goto V
	}
	ao = U
W:
	bp = m.G1
	if bp == 0 {
		goto X
	}
	F = am
	G = an
Y:
	br = m.G1
	aq = 0
	if base.B2i32(br == aq)|base.B2i32(ao == aq) != 0 {
		goto Z
	}
	h = F
aa:
	bu = m.G1
	if bu == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bF = m.G1
	if bF == 1 {
		l = T
		n = e
		o = E
		p = d
		q = 3
		goto a
	}
	H = au
	goto F
T:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 12
	be = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(V)))
	bg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(V)+8))
	y = bf
	am = bg
	an = bh
	goto U
ac:
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 4
	bB = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = y
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = G
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 12
	au = 0
	goto c
V:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ao = bo
	goto W
X:
	ap = y >> 31
	bq = *(*int32)(unsafe.Add(a, _consts[16]))
	F = bq
	G = ap ^ y - ap
	goto Y
Z:
	W = 1
	m.StepsLeft = b - 1
	bs = Fn4220(m, F, W, W)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == W {
		goto ac
	}
	h = bs
	goto aa
ab:
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if X&16384 != 0 {
		goto ad
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = G
	as = X
	at = 1
ae:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = at
	if y < 0 {
		goto af
	}
ag:
	au = h
	goto c
ad:
	ar = X&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	as = ar
	at = G
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(h))) = as & -8193
	goto ag
G:
	m.StepsLeft = b - 1
	Fn4027(m, s, t, H)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		l = H
		n = e
		o = E
		p = d
		q = 4
		goto a
	}
	goto H
I:
	m.StepsLeft = b
	return r
J:
	m.StepsLeft = b - 1
	Fn5123(m, z, 25166915)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		l = z
		n = I
		o = J
		p = K
		q = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5285(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, a2, a3, a4, a5, a6, s, a7, a8, a9, ba, bb, e, p, at, t int32
	var q, bc, bd, be, bf, bg, bh, bi, f, bj, u, bk, z, au, A, S int32
	var bl, av, aw, bm, bn, bo, bp, bq, br, bs, h, bt, bu, bv, bw, bx int32
	var by, bz, ax, bA, ay, bB, bC, bD, az, bE, bF, aA, aB, bG, bH, bI int32
	var bJ, bK, bL, aC, bM, bN, bO, bP, bQ, aD, bR, o, bS, aE, bT, B int32
	var T, bU, aF, bV, bW, bX, bY, bZ, U, b0, b1, b2, V, W, aG, b3 int32
	var b4, b5, b6, b7, b8, b9, X, ca, cb, v, cc, C, D, cd, aH, ce int32
	var cf, aI, cg, E, ch, Y, ci, cj, aJ, ck, aK, aL, cl, cm, cn, co int32
	var cp, cq, Z, cr, cs, ct, aM, aN, cu, aa, cv, F, ab, ac, cw, aO int32
	var cx, cy, cz, cA, cB, ad, cC, cD, cE, G, ae, af, cF, cG, cH, cI int32
	var cJ, cK, cL, ag, cM, aP, cN, cO, ah, cP, aQ, cQ, cR, aR, aS, cS int32
	var cT, cU, cV, cW, cX, ai, cY, cZ, c0, c1, c2, c, H, I, c3, c4 int32
	var J, w, g, c5, c6, c7, c8, c9, da, K, db, dc, dd, de, L, aj int32
	var ak, al, df, dg, dh, di, dj, dk, dl, dm, aT, aU, dn, do, aV, dp int32
	var dq, dr, ds, dt, du, dv, N, dw, dx, dy, aW, dz, d, dA, dB, O int32
	var dC, dD, dE, r, dF, dG, dH, P, dI, dJ, am, Q, an, ao, dK, aX int32
	var ap, aq, ar, dL, dM, R, dN, dO, dP, aY, aZ, a0, a1, dQ, dR, as int32
	var dS, dT, dU, i, j, k, l, n, dV, dW, dX, dY, dZ, d0, x, d1 int32
	var d2, d3 int32
	y = 0
	a2 = m.G1
	if a2 == 2 {
		goto j
	}
	e = l0
	p = l1
	at = y
	t = y
	q = y
k:
	bc = m.G1
	if bc == 2 {
		goto l
	}
	f = y
m:
	bj = m.G1
	if bj != 0 {
		goto n
	}
	u = 2
o:
	bk = m.G1
	if bk == 0 {
		goto p
	}
	A = u
	S = t
q:
	bl = m.G1
	av = 0
	if base.B2i32(bl == av)|base.B2i32(f == av) != 0 {
		goto r
	}
	o = A
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	B = e
	T = S
u:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	aa = B
w:
	cv = m.G1
	if cv == 0 {
		goto x
	}
	F = aa
	ab = o
	ac = T
y:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
A:
	c2 = m.G1
	if c2 == 0 {
		goto B
	}
	c = F
	H = ab
	I = ac
b:
	c3 = m.G1
	if c3 == 0 {
		goto C
	}
	J = H
	w = I
	g = q
D:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	d = J
F:
	dA = m.G1
	if dA == 0 {
		goto G
	}
	O = w
H:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
	r = O
J:
	dF = m.G1
	if dF == 0 {
		goto K
	}
	P = c
L:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	am = P
	Q = d
	an = r
	ao = g
c:
	dK = m.G1
	if dK == 0 {
		goto O
	}
	aX = am
	ap = Q
	aq = an
	ar = ao
P:
	dL = m.G1
	if dL == 0 {
		goto Q
	}
	R = aX
R:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
T:
	dP = m.G1
	if dP == 0 {
		goto U
	}
	aY = R
	aZ = ap
	a0 = aq
	a1 = ar
V:
	dQ = m.G1
	if dQ == 0 {
		goto W
	}
	as = aY
X:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 7) != 0 {
		goto Y
	}
Z:
	dU = m.G1
	if dU == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 20
	a6 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = a7
	p = bb
	at = a8
	t = a9
	q = ba
	goto k
a:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = n
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = l
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 20
	m.StepsLeft = b
	return 0
l:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	f = bi
	goto m
n:
	u = at
	goto o
p:
	switch e {
	case 0:
		am = e
		Q = u
		an = t
		ao = q
		goto c
	case 1:
	case 2, 3:
		c = e
		H = u
		I = t
		goto b
	default:
		F = e
		ab = u
		ac = t
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	au = base.B2i32(z == 2)
	if z == 2 {
		c = e
		H = z
		I = au
		goto b
	}
	A = z
	S = au
	goto q
r:
	aw = 0
	bm = m.G1
	if bm == 2 {
		goto ab
	}
	h = A
ac:
	bt = m.G1
	if bt == 2 {
		goto ad
	}
	ax = aw
ae:
	bA = m.G1
	if bA != 0 {
		goto af
	}
	ay = base.B2i32(h == 0)
ag:
	bB = m.G1
	if bB == 0 {
		goto ah
	}
ai:
	bD = m.G1
	az = 0
	if base.B2i32(bD == az)|base.B2i32(ax == az) != 0 {
		goto aj
	}
	aA = h
ak:
	aB = aA
al:
	bG = m.G1
	if bG == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bR = m.G1
	if bR == 1 {
		i = e
		j = A
		k = S
		l = q
		n = 0
		goto a
	}
	o = aD
	goto s
ab:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	h = bs
	goto ac
an:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + aC
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = h
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + aC
	aD = 0
	goto d
ad:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ax = bz
	goto ae
af:
	ay = aw
	goto ag
ah:
	if ay != 0 {
		goto e
	}
	if h&3 != 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if bC&31 == 5 {
		aB = h
		goto al
	}
e:
	goto ai
aj:
	m.StepsLeft = b - 1
	bE = Fn7671(m, h, 5, 25250751, 3377)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto an
	}
	aA = bE
	goto ak
am:
	aD = aB
	goto d
t:
	aE = base.B2i32(o == 2)
	if o == 2 {
		c = e
		H = o
		I = aE
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, _consts[10]))
	B = bT
	T = aE
	goto u
v:
	aF = 0
	bV = m.G1
	if bV == 2 {
		goto ao
	}
	V = B
	W = o
	aG = aF
ap:
	b3 = m.G1
	if b3 == 2 {
		goto aq
	}
	X = aF
ar:
	ca = m.G1
	if ca == 0 {
		goto as
	}
	C = W
	D = aG
at:
	cd = m.G1
	aH = 0
	if base.B2i32(cd == aH)|base.B2i32(X == aH) != 0 {
		goto au
	}
	aI = C
av:
	cg = m.G1
	if cg != 0 {
		goto aw
	}
	E = D + 8
ax:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(X == 1) != 0 {
		goto ay
	}
	aJ = E
az:
	ck = m.G1
	if ck == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aN = 1
	cu = m.G1
	if cu == aN {
		i = B
		j = o
		k = T
		l = q
		n = aN
		goto a
	}
	aa = aM
	goto w
ao:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 12
	bZ = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(U)))
	b1 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = b0
	W = b2
	aG = b1
	goto ap
g:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aL
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = D
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 12
	aM = 0
	goto f
aq:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	X = b9
	goto ar
as:
	cb = m.G0
	v = cb - 16
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = W
	m.StepsLeft = b - 1
	cc = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = cc
	C = v + 8
	D = v
	goto at
au:
	m.StepsLeft = b - 1
	ce = Fn9616(m, C)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		aK = C
		aL = 0
		goto g
	}
	aI = ce
	goto av
aw:
	E = aI
	goto ax
ay:
	Y = 1
	m.StepsLeft = b - 1
	ci = Fn7659(m, Y, E, V)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == Y {
		aK = E
		aL = Y
		goto g
	}
	aJ = ci
	goto az
aA:
	m.G0 = D + 16
	aM = aJ
	goto f
x:
	m.StepsLeft = b
	return aa
z:
	aO = 0
	cx = m.G1
	if cx == 2 {
		goto aB
	}
	G = F
	ae = aO
	af = 3
aC:
	cF = m.G1
	if cF == 2 {
		goto aD
	}
	ag = aO
aE:
	cM = m.G1
	aP = 0
	if base.B2i32(cM == aP)|base.B2i32(ag == aP) != 0 {
		goto aF
	}
	ah = G
aG:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(ag == 1) != 0 {
		goto aH
	}
aI:
	cR = m.G1
	if cR == 0 {
		goto aJ
	}
aK:
	c1 = m.G1
	if c1 == 1 {
		i = F
		j = ab
		k = ac
		l = q
		n = 2
		goto a
	}
	goto A
aB:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 12
	cB = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = *(*int32)(unsafe.Add(a, uint32(ad)))
	cD = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	G = cC
	ae = cD
	af = cE
	goto aC
h:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = aS
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aR
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = af
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	goto aK
aD:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	ag = cL
	goto aE
aF:
	m.StepsLeft = b - 1
	cN = Fn10848(m, G, ae, af)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		aR = G
		aS = 0
		goto h
	}
	ah = cN
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5256(m, ah)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cQ = m.G1
	if cQ == aQ {
		aR = ah
		aS = aQ
		goto h
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	c4 = *(*int32)(unsafe.Add(a, uint32(p)))
	J = c4
	w = base.B2i32(c != 1)
	g = p + 4
	goto D
E:
	c6 = m.G1
	if c6 == 2 {
		goto aL
	}
	L = J
	aj = 3617
	ak = w
	al = g
aM:
	df = m.G1
	dg = m.G1
	if dg == 2 {
		goto aN
	}
	aT = 0
aO:
	if base.B2i32(df == 0)|base.B2i32(aT == 0) != 0 {
		goto aP
	}
	aV = L
aQ:
	dp = m.G1
	if dp == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dz = m.G1
	if dz == 1 {
		i = c
		j = J
		k = w
		l = g
		n = 3
		goto a
	}
	d = aW
	goto F
aL:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 16
	da = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(K)))
	dc = *(*int32)(unsafe.Add(a, uint32(K)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(K)+8))
	de = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = db
	aj = dc
	ak = dd
	al = de
	goto aM
aS:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aU
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = al
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 16
	aW = 0
	goto i
aN:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aT = dm
	goto aO
aP:
	aU = 0
	m.StepsLeft = b - 1
	dn = Fn10897(m, L, aj, ak, al, 10, aU)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aS
	}
	aV = dn
	goto aQ
aR:
	aW = aV
	goto i
G:
	if d == 10 {
		aX = c
		ap = d
		aq = w
		ar = g
		goto P
	}
	dB = *(*int32)(unsafe.Add(a, _consts[3]))
	O = dB
	goto H
I:
	m.StepsLeft = b - 1
	dD = Fn7644(m, d, O)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		i = c
		j = d
		k = O
		l = g
		n = 4
		goto a
	}
	r = dD
	goto J
K:
	if r == 0 {
		aY = c
		aZ = d
		a0 = r
		a1 = g
		goto V
	}
	dG = base.B2i32(c != 3)
	if c != 3 {
		am = dG
		Q = d
		an = r
		ao = g
		goto c
	}
	dH = *(*int32)(unsafe.Add(a, uint32(p+8)))
	P = dH
	goto L
M:
	m.StepsLeft = b - 1
	Fn5286(m, d, P)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		i = P
		j = d
		k = r
		l = g
		n = 5
		goto a
	}
	goto N
O:
	m.StepsLeft = b
	return Q
Q:
	dM = *(*int32)(unsafe.Add(a, _consts[4]))
	R = dM
	goto R
S:
	m.StepsLeft = b - 1
	Fn5082(m, R, 25288026, 0)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		i = R
		j = ap
		k = aq
		l = ar
		n = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	dR = *(*int32)(unsafe.Add(a, _consts[4]))
	as = dR
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5082(m, as, 25288058, 0)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		i = as
		j = aZ
		k = a0
		l = a1
		n = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5306(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aQ, aR, aS, aT, aU, g, aV, aW, aX, aY, aZ, a0, c, k, ai int32
	var X, aj, u, a1, a2, a3, a4, a5, a6, a7, l, a8, a9, Y, ak, ba int32
	var v, d, bb, w, bc, bd, x, n, o, be, al, bf, bg, y, bh, am int32
	var Z, an, ao, z, h, f, bi, bj, A, bk, B, bl, p, bm, bn, bo int32
	var bp, bq, C, br, bs, bt, bu, D, ap, aq, ar, bv, bw, bx, by, bz int32
	var bA, bB, as, bC, bD, aa, at, au, av, aw, ax, bE, E, bF, ay, F int32
	var az, G, bG, aA, bH, aB, aC, aD, aE, aF, bI, ab, ac, bJ, aG, ad int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, H, bS, bT, bU, aH, bV, aI, bW int32
	var bX, I, bY, J, bZ, b0, K, q, r, b1, b2, b3, L, b4, aJ, ae int32
	var aK, aL, N, O, P, b5, af, Q, b6, b7, b8, R, b9, ca, cb, s int32
	var aM, S, aN, t, cc, cd, e, ce, aO, cf, cg, ag, ch, aP, ci, ah int32
	var cj, T, U, V, W, ck, cl, cm, cn, co, cp, i, cq, cr, cs int32
	j = 0
	aQ = m.G1
	if aQ == 2 {
		goto k
	}
	c = l0
	k = l1
	ai = j
	X = j
	aj = j
	u = j
l:
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	l = j
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	v = ai
	d = aj
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	x = v
	n = X
	o = u
r:
	be = m.G1
	al = 0
	if base.B2i32(be == al)|base.B2i32(l == al) != 0 {
		goto s
	}
	y = x
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	an = y
	ao = n
v:
	z = an
	h = ao
	f = o
b:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	A = z
x:
	bk = m.G1
	if bk == 0 {
		goto y
	}
	B = A
z:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 1) != 0 {
		goto A
	}
B:
	aI = B
C:
	bW = m.G1
	if bW == 0 {
		goto D
	}
	I = aI
E:
	bY = m.G1
	if bY == 0 {
		goto F
	}
	K = I
	q = h
	r = f
G:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	L = K
I:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
	aK = L
	aL = q
K:
	N = aK
	O = aL
	P = r
c:
	b5 = m.G1
	if b5 == 0 {
		goto L
	}
	af = N
	Q = O
M:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(l == 3) != 0 {
		goto N
	}
	R = Q
O:
	b9 = m.G1
	if b9 == 0 {
		goto P
	}
Q:
	t = R
d:
	cc = m.G1
	if cc == 0 {
		goto R
	}
S:
	ah = t
e:
	cj = m.G1
	if cj == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aV
	k = a0
	ai = aW
	X = aX
	aj = aY
	u = aZ
	goto l
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = W
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = V
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 24
	m.StepsLeft = b
	return 0
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	l = a7
	goto n
o:
	a9 = m.G0
	Y = a9 - 16
	m.G0 = Y
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = ak
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	v = base.B2i32(ba&1 == ak)
	d = Y
	goto p
q:
	if v != 0 {
		z = v
		h = X
		f = u
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bc = base.B2i32(w == 0)
	if w == 0 {
		z = w
		h = bc
		f = u
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	x = w
	n = bd
	o = d + 12
	goto r
s:
	m.StepsLeft = b - 1
	bf = Fn9431(m, x, n, o)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		T = x
		U = n
		V = o
		W = 0
		goto a
	}
	y = bf
	goto t
u:
	am = base.B2i32(y == 0)
	if y == 0 {
		z = am
		h = n
		f = o
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z != 0 {
		ah = Z
		goto e
	}
	an = am
	ao = Z
	goto v
w:
	bj = *(*int32)(unsafe.Add(a, _consts[31]))
	A = bj
	goto x
y:
	if A != 0 {
		aI = A
		goto C
	}
	B = d + 4
	goto z
A:
	p = 0
	bm = m.G1
	if bm == 2 {
		goto U
	}
	D = B
	ap = p
	aq = p
	ar = p
V:
	bv = m.G1
	if bv == 2 {
		goto W
	}
	as = p
X:
	bC = m.G1
	if bC == 0 {
		goto Y
	}
	ay = p
	F = ap
	az = aq
	G = ar
Z:
	bG = m.G1
	if bG == 0 {
		goto aa
	}
	ac = az
ab:
	bJ = m.G1
	aG = 0
	if base.B2i32(bJ == aG)|base.B2i32(as == aG) != 0 {
		goto ac
	}
f:
	bL = m.G1
	if bL == 0 {
		goto ad
	}
g:
	aH = 1
	bV = m.G1
	if bV == aH {
		T = B
		U = h
		V = f
		W = aH
		goto a
	}
	goto B
U:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	bs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = br
	ap = bu
	aq = bs
	ar = bt
	goto V
ae:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ad
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 16
	goto g
W:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	as = bB
	goto X
Y:
	bD = m.G0
	aa = bD - 16
	m.G0 = aa
	at = *(*int32)(unsafe.Add(a, _consts[32]))
	au = *(*int32)(unsafe.Add(a, _consts[31]))
	if au != 0 {
		E = au
		goto h
	}
	m.StepsLeft = b - 1
	av = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = av
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if ax == aw {
		E = aw
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	E = bE
h:
	bF = *(*int32)(unsafe.Add(a, uint32(at+44)))
	ay = base.B2i32(E != bF)
	F = aa
	az = E
	G = at
	goto Z
aa:
	if ay == 0 {
		goto af
	}
	aC = *(*int32)(unsafe.Add(a, _consts[31]))
	if aC != 0 {
		ab = aC
		goto i
	}
	m.StepsLeft = b - 1
	aD = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aD
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if aF == aE {
		ab = aE
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	ab = bI
i:
	ac = ab
	goto ab
af:
	aA = G + 48
	bH = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bH + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	*(*int32)(unsafe.Add(a, uint32(D))) = aB
	goto f
ac:
	ad = 0
	m.StepsLeft = b - 1
	Fn11485(m, ac, G, ad, ad, D)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto ae
	}
	goto f
ad:
	m.G0 = F + 16
	goto g
D:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	I = base.B2i32(bX&1 == 0)
	goto E
F:
	if I != 0 {
		N = I
		O = h
		P = f
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bZ = base.B2i32(J == 0)
	if J == 0 {
		N = J
		O = bZ
		P = f
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	K = J
	q = b0
	r = d + 12
	goto G
H:
	m.StepsLeft = b - 1
	b2 = Fn9431(m, K, q, r)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		T = K
		U = q
		V = r
		W = 2
		goto a
	}
	L = b2
	goto I
J:
	aJ = base.B2i32(L == 0)
	if L == 0 {
		N = aJ
		O = q
		P = r
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ae != 0 {
		t = ae
		goto d
	}
	aK = aJ
	aL = ae
	goto K
L:
	af = c + 16
	Q = d + 8
	goto M
N:
	m.StepsLeft = b - 1
	b7 = Fn4393(m, af, c, k, Q)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		T = af
		U = Q
		V = P
		W = 3
		goto a
	}
	R = b7
	goto O
P:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca == 0 {
		t = R
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	s = cb
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = s & -16385
	if aM == s {
		t = R
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == S {
		goto ah
	}
	aN = S
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if s != S {
		s = S
		goto ag
	}
	goto Q
ah:
	aN = aM
	goto ai
R:
	cd = *(*int32)(unsafe.Add(a, _consts[31]))
	if cd != 0 {
		ah = t
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[32]))
	ce = *(*int32)(unsafe.Add(a, uint32(e+184)))
	aO = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if ce != aO {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e+188)))
	cg = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if cf != cg {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10100(m, e, aO)
	a = m.M
	b = m.StepsLeft
j:
	ag = e + 48
	ch = *(*int32)(unsafe.Add(a, uint32(ag)))
	aP = ch - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aP
	ci = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ci == 0 {
		goto aj
	}
ak:
	goto S
aj:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 0
	m.StepsLeft = b - 1
	Fn10082(m, e+40)
	a = m.M
	b = m.StepsLeft
	goto ak
T:
	m.G0 = d + 16
	m.StepsLeft = b
	return ah
}
func Fn5407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, bR, bS, bT, bU, bV, t, bW, bX, bY, bZ, b0, g, c, d, aP int32
	var aQ, b1, b2, b3, b4, b5, b6, b7, e, b8, b9, ad, H, p, ca, aR int32
	var aS, aT, ae, af, cb, aU, ag, cc, cd, ce, cf, cg, ah, ch, ci, cj int32
	var f, aV, aW, ck, cl, cm, cn, co, cp, cq, u, cr, cs, aX, I, q int32
	var ct, cu, cv, v, cw, aY, cx, aZ, cy, cz, ai, cA, w, cB, a0, cC int32
	var a1, cD, aj, cE, J, cF, cG, cH, a2, cI, cJ, a3, K, a4, cK, cL int32
	var cM, a5, cN, L, N, O, cO, cP, cQ, cR, cS, cT, ak, cU, cV, cW int32
	var a6, cX, P, cY, al, n, am, cZ, an, c0, c1, c2, c3, c4, ao, c5 int32
	var c6, c7, Q, a7, a8, c8, c9, da, db, dc, dd, de, a9, df, dg, ap int32
	var aq, ar, dh, ba, di, dj, bb, dk, dl, dm, dn, do, dp, dq, as, dr int32
	var ds, dt, bc, bd, du, R, dv, dw, S, dx, be, dy, dz, dA, dB, dC int32
	var bf, dD, dE, T, bg, dF, dG, dH, dI, dJ, dK, dL, bh, dM, dN, bi int32
	var x, dO, dP, at, bj, dQ, au, bk, av, dR, bl, dS, dT, aw, dU, dV int32
	var dW, dX, dY, dZ, d0, bm, d1, d2, d3, bn, d4, U, d5, d6, d7, bo int32
	var ax, ay, d8, r, d9, ea, eb, ec, ed, y, ee, ef, eg, eh, ei, bp int32
	var bq, br, az, V, ej, ek, el, em, en, eo, ep, W, eq, er, bs, es int32
	var et, z, X, Y, eu, bt, ev, bu, ew, ex, aA, ey, Z, ez, bv, aa int32
	var eA, eB, bw, eC, A, eD, bx, by, aB, aC, eE, eF, eG, bz, eH, bA int32
	var eI, aD, aE, aF, aG, eJ, eK, eL, eM, eN, eO, B, eP, eQ, eR, bB int32
	var eS, C, eT, eU, s, eV, eW, eX, o, eY, D, eZ, bC, aH, e0, aI int32
	var e1, e2, e3, e4, e5, bD, e6, e7, E, bE, e8, e9, fa, fb, fc, fd int32
	var fe, aJ, ff, fg, bF, F, bG, fh, fi, bH, fj, fk, fl, fm, aK, fn int32
	var bI, fo, fp, bJ, bK, fq, fr, fs, ft, fu, fv, bL, fw, fx, fy, fz int32
	var fA, aL, fB, bM, aM, aN, aO, fC, fD, ab, fE, fF, fG, bN, bO, bP int32
	var bQ, fH, fI, fJ, h, i, j, k, l, fK, fL, fM, fN, fO, fP, G int32
	var fQ, fR, fS int32
	ac = 0
	bR = m.G1
	if bR == 2 {
		goto l
	}
	g = l0
	c = l1
	d = l2
	aP = ac
	aQ = ac
m:
	b1 = m.G1
	if b1 == 2 {
		goto n
	}
	e = ac
o:
	b8 = m.G1
	if b8 == 0 {
		goto p
	}
	H = aP
	p = aQ
q:
	ca = m.G1
	if ca == 0 {
		goto r
	}
	af = H
s:
	cb = m.G1
	aU = 0
	if base.B2i32(cb == aU)|base.B2i32(e == aU) != 0 {
		goto t
	}
	P = g
u:
	cY = m.G1
	if cY == 0 {
		goto v
	}
	n = P
	am = af
w:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
	R = am
y:
	dv = m.G1
	if dv == 0 {
		goto z
	}
	S = R
A:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	U = S
C:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
	bo = n
E:
	ax = bo
	ay = U
F:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
	C = ax
H:
	eT = m.G1
	if eT == 0 {
		goto I
	}
	s = ay
J:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(e == 5) != 0 {
		goto K
	}
	o = d
L:
	eY = m.G1
	if eY != 0 {
		goto M
	}
	D = base.B2i32(o == 0)
N:
	eZ = m.G1
	if eZ == 0 {
		goto O
	}
	aH = C
P:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	fA = m.G1
	if fA == 0 {
		goto S
	}
	aL = aH
T:
	fB = m.G1
	if fB == 0 {
		goto U
	}
	bM = aL
	aM = D
	aN = o
	aO = s
V:
	fC = m.G1
	if fC == 0 {
		goto W
	}
	ab = bM
X:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(e == 7) != 0 {
		goto Y
	}
Z:
	fG = m.G1
	if fG == 0 {
		goto aa
	}
	bN = ab
	bO = aM
	bP = aN
	bQ = aO
ab:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(e == 8) != 0 {
		goto ac
	}
ad:
	fJ = m.G1
	if fJ == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 20
	bV = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	g = bW
	c = b0
	d = bX
	aP = bY
	aQ = bZ
	goto m
a:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = l
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = p
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 20
	m.StepsLeft = b
	return 0
n:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	e = b7
	goto o
p:
	b9 = m.G0
	ad = b9 - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = g
	H = base.B2i32(g == 0)
	p = ad
	goto q
r:
	if H != 0 {
		ae = H
		goto d
	}
	aR = g & 3
	if aR != 0 {
		ae = aR
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = base.B2i32(aS&31 == 5)
	if aS&31 == 5 {
		n = g
		am = aT
		goto w
	}
	ae = aT
d:
	af = ae
	goto s
t:
	ag = 0
	cc = m.G1
	if cc == 2 {
		goto af
	}
	f = g
	aV = ag
	aW = ag
ag:
	ck = m.G1
	if ck == 2 {
		goto ah
	}
	u = ag
ai:
	cr = m.G1
	if cr == 0 {
		goto aj
	}
	I = aV
	q = aW
ak:
	ct = m.G1
	if ct == 0 {
		goto al
	}
	v = I
am:
	cw = m.G1
	if v != 0 {
		goto an
	}
	aY = 1
ao:
	if aY != 0 {
		goto ap
	}
	w = v
aq:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(u == 1) != 0 {
		goto ar
	}
	aj = f
as:
	cE = m.G1
	if cE == 0 {
		goto at
	}
	J = aj
au:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(u == 2) != 0 {
		goto av
	}
	a2 = J
aw:
	cI = m.G1
	if cI == 0 {
		goto ax
	}
	a3 = a2
ay:
	K = a3
	a4 = w
az:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(u == 3) != 0 {
		goto aA
	}
	a5 = K
aB:
	cN = m.G1
	if cN == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cX = m.G1
	if cX == 1 {
		h = g
		i = c
		j = d
		k = af
		l = 0
		goto a
	}
	P = a6
	goto u
af:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 12
	cg = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(ah)))
	ci = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	f = ch
	aV = cj
	aW = ci
	goto ag
b:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = O
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = L
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = q
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 12
	a6 = 0
	goto e
ah:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	u = cq
	goto ai
aj:
	cs = m.G0
	aX = cs - 16
	m.G0 = aX
	I = base.B2i32(f == 0)
	q = aX
	goto ak
al:
	if I != 0 {
		goto f
	}
	if f&3 != 0 {
		goto f
	}
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	if cu&31 == 5 {
		K = f
		a4 = I
		goto az
	}
f:
	cv = *(*int32)(unsafe.Add(a, _consts[48]))
	v = cv
	goto am
an:
	aY = cw
	goto ao
ap:
	cx = m.G1
	aZ = 0
	if base.B2i32(cx == aZ)|base.B2i32(u == aZ) != 0 {
		goto aD
	}
	ai = v
aE:
	cA = m.G1
	if cA == 0 {
		goto aF
	}
aG:
	w = ai
	goto aq
aD:
	m.StepsLeft = b - 1
	cy = Fn9994(m, 25246617, 7)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		L = f
		N = v
		O = 0
		goto b
	}
	ai = cy
	goto aE
aF:
	*(*int32)(unsafe.Add(a, _consts[48])) = ai
	goto aG
ar:
	a0 = 0
	m.StepsLeft = b - 1
	cC = Fn11063(m, f, w, a0, a0, f)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	cD = m.G1
	if cD == a1 {
		L = f
		N = w
		O = a1
		goto b
	}
	aj = cC
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = aj
	J = q + 12
	goto au
av:
	m.StepsLeft = b - 1
	cG = Fn9616(m, J)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		L = J
		N = w
		O = 2
		goto b
	}
	a2 = cG
	goto aw
ax:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	a3 = cJ
	goto ay
aA:
	m.StepsLeft = b - 1
	cL = Fn5443(m, K)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		L = K
		N = a4
		O = 3
		goto b
	}
	a5 = cL
	goto aB
aC:
	m.G0 = q + 16
	a6 = a5
	goto e
v:
	al = p + 12
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(al))) = P
	ax = P
	ay = al
	goto F
x:
	an = 0
	c0 = m.G1
	if c0 == 2 {
		goto aH
	}
	Q = n
	a7 = an
	a8 = an
aI:
	c8 = m.G1
	if c8 == 2 {
		goto aJ
	}
	a9 = an
aK:
	df = m.G1
	if df == 0 {
		goto aL
	}
	aq = a7
	ar = a8
aM:
	dh = m.G1
	ba = 0
	if base.B2i32(dh == ba)|base.B2i32(a9 == ba) != 0 {
		goto aN
	}
	bb = Q
aO:
	dk = m.G1
	if dk == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bd = 1
	du = m.G1
	if du == bd {
		h = n
		i = c
		j = d
		k = am
		l = bd
		goto a
	}
	R = bc
	goto y
aH:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 12
	c4 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	Q = c5
	a7 = c7
	a8 = c6
	goto aI
aQ:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = 0
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(as))) = Q
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aq
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 12
	bc = 0
	goto g
aJ:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a9 = de
	goto aK
aL:
	dg = m.G0
	ap = dg - 16
	m.G0 = ap
	aq = ap + 12
	ar = ap
	goto aM
aN:
	m.StepsLeft = b - 1
	di = Fn9626(m, Q, aq)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto aQ
	}
	bb = di
	goto aO
aP:
	m.G0 = ar + 16
	bc = bb
	goto g
z:
	if R == 0 {
		bM = n
		aM = c
		aN = d
		aO = R
		goto V
	}
	dw = *(*int32)(unsafe.Add(a, _consts[49]))
	S = dw
	goto A
B:
	be = 0
	dy = m.G1
	if dy == 2 {
		goto aR
	}
	T = S
	bg = be
aS:
	dF = m.G1
	if dF == 2 {
		goto aT
	}
	bh = be
aU:
	dM = m.G1
	if dM == 0 {
		goto aV
	}
	x = bg
aW:
	dO = m.G1
	if dO == 0 {
		goto aX
	}
	av = T
aY:
	dR = m.G1
	bl = 0
	if base.B2i32(dR == bl)|base.B2i32(bh == bl) != 0 {
		goto aZ
	}
a0:
	dT = m.G1
	if dT == 0 {
		goto a1
	}
	aw = av
h:
	dU = m.G1
	if dU == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d4 = m.G1
	if d4 == 1 {
		h = n
		i = c
		j = d
		k = S
		l = 2
		goto a
	}
	U = bn
	goto C
aR:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 8
	dC = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(bf)))
	dE = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	T = dD
	bg = dE
	goto aS
a3:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = av
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = x
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 8
	bn = 0
	goto i
aT:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	bh = dL
	goto aU
aV:
	dN = m.G0
	bi = dN - 16
	m.G0 = bi
	x = bi
	goto aW
aX:
	if T == 0 {
		goto a4
	}
	dP = *(*int32)(unsafe.Add(a, uint32(T+68)))
	at = dP & 16777215
	bj = base.B2i32(255 < uint32(at))
	if bj == 0 {
		goto a5
	}
	bk = bj
a6:
	*(*int32)(unsafe.Add(a, uint32(x))) = at
	av = bk
	goto aY
a4:
	aw = 2
	goto h
a5:
	dQ = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	au = Fn4040(m, dQ, at)
	a = m.M
	b = m.StepsLeft
	if au != 2 {
		aw = au
		goto h
	}
	bk = au
	goto a6
aZ:
	m.StepsLeft = b - 1
	Fn5112(m, 25184063, x)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto a3
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.G0 = x + 16
	bn = aw
	goto i
D:
	m.StepsLeft = b - 1
	d6 = Fn4644(m, n, U)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		h = n
		i = c
		j = d
		k = U
		l = 3
		goto a
	}
	bo = d6
	goto E
G:
	r = 0
	d9 = m.G1
	if d9 == 2 {
		goto a7
	}
	bp = r
	bq = r
	br = r
	az = r
	V = r
a8:
	ej = m.G1
	if ej == 2 {
		goto a9
	}
	W = r
ba:
	eq = m.G1
	if eq == 0 {
		goto bb
	}
	z = bp
	X = bq
	Y = br
bc:
	eu = m.G1
	if X != 0 {
		goto bd
	}
	bt = 1
be:
	if bt != 0 {
		goto bf
	}
	Z = z
bg:
	ez = m.G1
	if ez == 0 {
		goto bh
	}
	aa = X
bi:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(W == 1) != 0 {
		goto bj
	}
	A = Z
bk:
	eD = m.G1
	if eD == 0 {
		goto bl
	}
	aB = aa
	aC = V
bm:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(W == 2) != 0 {
		goto bn
	}
	bz = az
bo:
	eH = m.G1
	if eH == 0 {
		goto bp
	}
bq:
	bA = A
br:
	eI = m.G1
	if eI == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eS = m.G1
	if eS == 1 {
		h = ax
		i = c
		j = d
		k = ay
		l = 4
		goto a
	}
	C = bB
	goto H
a7:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 20
	ed = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(y)))
	ef = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(y)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ei = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bp = ee
	bq = ei
	br = ef
	az = eh
	V = eg
	goto a8
c:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = aG
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(B))) = aD
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aF
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = az
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 20
	bB = 0
	goto j
a9:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	W = ep
	goto ba
bb:
	er = m.G0
	bs = er - 16
	m.G0 = bs
	es = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	et = Fn5801(m, 24)
	a = m.M
	b = m.StepsLeft
	z = es
	X = base.B2i32(et == 0)
	Y = bs
	goto bc
bd:
	bt = eu
	goto be
bf:
	ev = m.G1
	bu = 0
	if base.B2i32(ev == bu)|base.B2i32(W == bu) != 0 {
		goto bt
	}
	aA = z
bu:
	ey = m.G1
	if ey == 0 {
		bA = aA
		goto br
	}
	Z = aA
	goto bg
bt:
	m.StepsLeft = b - 1
	ew = Fn5648(m, z, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		aD = z
		aE = X
		aF = V
		aG = 0
		goto c
	}
	aA = ew
	goto bu
bh:
	m.StepsLeft = b - 1
	bv = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bv
	aa = bv
	goto bi
bj:
	m.StepsLeft = b - 1
	eB = Fn5647(m, aa, Z, 7, 24)
	a = m.M
	b = m.StepsLeft
	bw = 1
	eC = m.G1
	if eC == bw {
		aD = Z
		aE = aa
		aF = V
		aG = bw
		goto c
	}
	A = eB
	goto bk
bl:
	bx = A + 20
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = A + 12
	*(*int64)(unsafe.Add(a, uint32(by))) = 0
	aB = bx
	aC = by
	goto bm
bn:
	m.StepsLeft = b - 1
	eF = Fn5745(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		aD = A
		aE = aB
		aF = aC
		aG = 2
		goto c
	}
	bz = eF
	goto bo
bp:
	*(*int32)(unsafe.Add(a, uint32(aC))) = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = bz
	goto bq
bs:
	m.G0 = Y + 16
	bB = bA
	goto j
I:
	eU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	s = eU
	goto J
K:
	m.StepsLeft = b - 1
	eW = Fn5440(m, C, s, c, d)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		h = C
		i = c
		j = d
		k = s
		l = 5
		goto a
	}
	o = eW
	goto L
M:
	D = c
	goto N
O:
	if D != 0 {
		aL = C
		goto T
	}
	bC = base.B2i32(o == -1)
	if o == -1 {
		bN = bC
		bO = D
		bP = o
		bQ = s
		goto ab
	}
	aH = bC
	goto P
Q:
	aI = 0
	e1 = m.G1
	if e1 == 2 {
		goto bv
	}
	E = o
	bE = aI
bw:
	e8 = m.G1
	if e8 == 2 {
		goto bx
	}
	aJ = aI
by:
	ff = m.G1
	if ff == 0 {
		goto bz
	}
	F = bE
	bG = aI
bA:
	fh = m.G1
	if fh == 0 {
		goto bB
	}
bC:
	fi = m.G1
	bH = 0
	if base.B2i32(fi == bH)|base.B2i32(aJ == bH) != 0 {
		goto bD
	}
bE:
	fk = m.G1
	if fk == 0 {
		goto bF
	}
bG:
	fl = m.G1
	if fl == 0 {
		goto bH
	}
	aK = F
bI:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(aJ == 1) != 0 {
		goto bJ
	}
bK:
	fp = m.G1
	if fp == 0 {
		goto bL
	}
bM:
	fz = m.G1
	if fz == 1 {
		h = aH
		i = D
		j = o
		k = s
		l = 6
		goto a
	}
	goto R
bv:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 8
	e5 = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	e7 = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	E = e6
	bE = e7
	goto bw
k:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = bK
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + 4
	fv = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = E
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = bJ
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 8
	goto bM
bx:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 4
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	aJ = fe
	goto by
bz:
	fg = m.G0
	bF = fg - 16
	m.G0 = bF
	F = bF
	bG = base.B2i32(4294967287 < uint32(E-9))
	goto bA
bB:
	if bG != 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = E
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn5112(m, 25295714, F)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		bJ = F
		bK = 0
		goto k
	}
	goto bE
bF:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	fm = Fn5266(m)
	a = m.M
	b = m.StepsLeft
	aK = fm
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn5291(m, aK, E)
	a = m.M
	b = m.StepsLeft
	bI = 1
	fo = m.G1
	if fo == bI {
		bJ = aK
		bK = bI
		goto k
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.G0 = p + 16
	m.StepsLeft = b
	return aL
W:
	fD = *(*int32)(unsafe.Add(a, _consts[24]))
	ab = fD
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5082(m, ab, 25288713, 0)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		h = ab
		i = aM
		j = aN
		k = aO
		l = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	m.StepsLeft = b - 1
	Fn5633(m)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		h = bN
		i = bO
		j = bP
		k = bQ
		l = 8
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5462(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, bj, bk, bl, bm, bn, g, bo, bp, bq, br, bs, bt, bu, d, h int32
	var at, au, U, av, V, bv, bw, bx, by, bz, bA, bB, i, bC, bD, aw int32
	var ax, ay, az, bE, bF, aA, W, y, z, bG, aB, aC, bH, bI, bJ, bK int32
	var bL, aD, bM, bN, G, aE, bO, X, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var aF, bX, bY, Y, bZ, aG, b0, b1, Z, b2, b3, b4, b5, b6, b7, aH int32
	var b8, b9, ca, aI, cb, p, cc, aJ, aK, aL, cd, ce, H, I, j, cf int32
	var cg, ch, ci, cj, ck, cl, aa, cm, cn, co, J, ab, ac, cp, cq, cr int32
	var cs, ct, cu, cv, cw, aM, aN, cx, cy, aO, cz, cA, cB, cC, cD, cE int32
	var cF, ad, cG, cH, cI, aP, aQ, cJ, K, cK, aR, aS, aT, cL, aU, aV int32
	var ae, f, cM, e, q, cN, af, aW, ag, A, B, ah, cO, cP, aX, aY int32
	var aZ, L, N, cQ, cR, cS, cT, C, cU, cV, cW, cX, cY, cZ, c0, k int32
	var c1, c2, c3, c4, c5, c6, c7, c8, a0, c9, da, a1, ai, db, aj, a2 int32
	var ak, al, dc, a3, dd, a4, D, de, df, dg, dh, di, a5, dj, dk, dl int32
	var dm, dn, am, do, c, dp, dq, O, dr, P, ds, a6, Q, dt, an, r int32
	var a7, a8, a9, ba, ao, bb, bc, bd, ap, be, bf, du, E, bg, l, dv int32
	var dw, dx, dy, bh, dz, dA, aq, dB, R, ar, dC, dD, dE, bi, dF, F int32
	var S, T, dG, dH, as, dI, dJ, dK, s, t, u, v, w, x, dL, dM int32
	var dN, dO, dP, dQ, n, dR, dS, dT int32
	_ = dw
	o = 0
	bj = m.G1
	if bj == 2 {
		goto o
	}
	d = l0
	h = l1
	at = o
	au = o
	U = o
	av = o
	V = o
p:
	bv = m.G1
	if bv == 2 {
		goto q
	}
	i = o
r:
	bC = m.G1
	if bC == 0 {
		goto s
	}
	W = at
	y = au
	z = av
t:
	bG = m.G1
	aB = 0
	if base.B2i32(bG == aB)|base.B2i32(i == aB) != 0 {
		goto u
	}
	p = W
v:
	cc = m.G1
	if cc == 0 {
		goto w
	}
	I = U
	j = V
x:
	cf = m.G1
	if j&base.B2i32(cf == 0) != 0 {
		ae = p
		f = y
		goto h
	}
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(i == 1) != 0 {
		goto y
	}
	K = p
z:
	cK = m.G1
	if cK == 0 {
		goto A
	}
	aU = K
	aV = y
B:
	ae = aU
	f = aV
h:
	cM = m.G1
	if cM == 0 {
		goto C
	}
	e = ae
	q = I
D:
	cN = m.G1
	if cN == 0 {
		goto E
	}
F:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(i == 2) != 0 {
		goto G
	}
	c = f
H:
	dp = m.G1
	if dp == 0 {
		goto I
	}
	l = d
J:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(i == 3) != 0 {
		goto K
	}
L:
	dy = m.G1
	if dy == 0 {
		goto M
	}
	R = l
	ar = e
N:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(i == 4) != 0 {
		goto O
	}
	bi = R
P:
	dF = m.G1
	if dF == 0 {
		goto Q
	}
	F = bi
	S = ar
	T = c
e:
	dG = m.G1
	if dG == 0 {
		goto R
	}
	as = F
S:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(i == 5) != 0 {
		goto T
	}
U:
	dK = m.G1
	if dK == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 28
	bn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	br = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = bo
	h = bu
	at = bp
	au = bq
	U = br
	av = bs
	V = bt
	goto p
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = x
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = w
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 28
	m.StepsLeft = b
	return 0
q:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	i = bB
	goto r
s:
	bD = m.G0
	aw = 16
	ax = bD - aw
	m.G0 = ax
	ay = d + aw
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bE = base.B2i32(az&32 == 0)
	if az&32 == 0 {
		goto W
	}
	bF = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = bF
X:
	W = bE
	y = aA
	z = ax
	goto t
W:
	aA = ay
	goto X
u:
	aC = 0
	bH = m.G1
	if bH == 2 {
		goto Y
	}
	G = d
	aE = aC
Z:
	bO = m.G1
	if bO != 0 {
		goto aa
	}
	X = 0
ab:
	bP = m.G1
	bQ = m.G1
	if bQ == 2 {
		goto ac
	}
	aF = aC
ad:
	if base.B2i32(bP == 0)|base.B2i32(aF == 0) != 0 {
		goto ae
	}
	Y = G
af:
	bZ = m.G1
	if bZ == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cb = m.G1
	if cb == 1 {
		s = d
		t = W
		u = y
		v = U
		w = V
		x = 0
		goto a
	}
	p = aI
	goto v
ah:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = G
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = X
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	aI = 0
	goto i
Y:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 8
	bL = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(aD)))
	bN = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	G = bM
	aE = bN
	goto Z
aa:
	X = aE
	goto ab
ac:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	aF = bW
	goto ad
ae:
	m.StepsLeft = b - 1
	bX = Fn4607(m, G)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto ah
	}
	Y = bX
	goto af
ag:
	if Y < 0 {
		Z = X
		goto j
	}
	aG = Y & 16777215
	b0 = *(*int32)(unsafe.Add(a, _consts[7]))
	if b0 <= aG {
		Z = 0
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aG<<4)+uint32(_consts[8])))
	Z = b1
j:
	aI = Z
	goto i
w:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[51]))
	if aK < aJ {
		H = aJ
		goto k
	}
	aL = aK & 16777215
	cd = *(*int32)(unsafe.Add(a, _consts[7]))
	if cd <= aL {
		H = 0
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aL<<4)+uint32(_consts[8])))
	H = ce
k:
	I = H
	j = base.B2i32(H == p)
	goto x
y:
	ch = m.G1
	if ch == 2 {
		goto ai
	}
	J = d
	ab = p
	ac = I
aj:
	cp = m.G1
	cq = m.G1
	if cq == 2 {
		goto ak
	}
	aM = 0
al:
	if base.B2i32(cp == 0)|base.B2i32(aM == 0) != 0 {
		goto am
	}
	aO = J
an:
	cz = m.G1
	if cz == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aQ = 1
	cJ = m.G1
	if cJ == aQ {
		s = d
		t = p
		u = y
		v = I
		w = j
		x = aQ
		goto a
	}
	K = aP
	goto z
ai:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 12
	cl = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aa)))
	cn = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	co = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	J = cm
	ab = cn
	ac = co
	goto aj
ap:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = aN
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = J
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ac
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 12
	aP = 0
	goto l
ak:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aM = cw
	goto al
am:
	aN = 0
	m.StepsLeft = b - 1
	cx = Fn9557(m, J, ab, ac, aN, 2)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto ap
	}
	aO = cx
	goto an
ao:
	aP = aO
	goto l
A:
	aR = K + 16
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	aT = base.B2i32(aS&32 == 0)
	if aS&32 == 0 {
		ae = aT
		f = aR
		goto h
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aR)))
	aU = aT
	aV = cL
	goto B
C:
	*(*int32)(unsafe.Add(a, _consts[52])) = 58
	e = 0
	q = 1
	goto D
E:
	if q != 0 {
		F = d
		S = e
		T = f
		goto e
	}
	af = 0
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if aW == af {
		L = e
		N = af
		goto f
	}
	ag = f + 1
	A = e
	B = aW
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ah == 0 {
		goto ar
	}
	if B == ah {
		goto m
	}
	m.StepsLeft = b - 1
	cO = Fn12714(m, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cP = Fn12714(m, ah)
	a = m.M
	b = m.StepsLeft
	if cO == cP {
		goto m
	}
	L = A
	N = B
f:
	m.StepsLeft = b - 1
	cQ = Fn12714(m, N)
	a = m.M
	b = m.StepsLeft
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	m.StepsLeft = b - 1
	cS = Fn12714(m, cR)
	a = m.M
	b = m.StepsLeft
	if cQ-cS != 0 {
		F = d
		S = e
		T = f
		goto e
	}
	goto F
as:
	L = aY
	N = af
	goto f
ar:
	L = A
	N = B
	goto f
m:
	aX = 1
	aY = A + aX
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aZ != 0 {
		ag = ag + aX
		A = aY
		B = aZ
		goto aq
	}
	goto as
G:
	C = 0
	cU = m.G1
	if cU == 2 {
		goto at
	}
	k = 25320626
au:
	c1 = m.G1
	c2 = m.G1
	if c2 == 2 {
		goto av
	}
	a0 = C
aw:
	if base.B2i32(c1 == 0)|base.B2i32(a0 == 0) != 0 {
		goto ax
	}
ay:
	da = m.G1
	if da == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	do = m.G1
	if do == 1 {
		s = d
		t = e
		u = f
		v = q
		w = j
		x = 2
		goto a
	}
	c = am
	goto H
at:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	k = c0
	goto au
aA:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = 0
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + a5
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = k
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + a5
	am = 0
	goto g
av:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	a0 = c8
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn12551(m)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aA
	}
	goto ay
az:
	m.StepsLeft = b - 1
	a1 = Fn12717(m, k, 61)
	a = m.M
	b = m.StepsLeft
	if k == a1 {
		goto aB
	}
	ai = a1 - k
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ai+k))))
	if db != 0 {
		D = C
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[53]))
	if aj == 0 {
		D = C
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if a2 == 0 {
		D = C
		goto b
	}
	ak = a2
	al = aj + 4
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dc = Fn12727(m, k, ak, ai)
	a = m.M
	b = m.StepsLeft
	if dc == 0 {
		goto aD
	}
aE:
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if a4 != 0 {
		ak = a4
		al = al + 4
		goto aC
	}
	D = C
b:
	am = D
	goto g
aB:
	am = 0
	goto g
aF:
	D = a3 + 1
	goto b
aD:
	a3 = ak + ai
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if dd == 61 {
		goto aF
	}
	goto aE
I:
	if c == 0 {
		F = d
		S = e
		T = c
		goto e
	}
	if c&3 == 0 {
		r = c
		goto c
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if dq == 0 {
		goto aG
	}
	O = c + 1
	if O&3 == 0 {
		r = O
		goto c
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if dr == 0 {
		E = O
		goto d
	}
	P = c + 2
	if P&3 == 0 {
		r = P
		goto c
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if ds == 0 {
		E = P
		goto d
	}
	a6 = 3
	Q = c + a6
	if Q&a6 == 0 {
		r = Q
		goto c
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dt == 0 {
		E = Q
		goto d
	}
	an = c + 4
	if an&3 != 0 {
		E = an
		goto d
	}
	r = an
c:
	a7 = r - 5
	a8 = r - 4
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = 4
	ba = a7 + a9
	ao = a8 + a9
	bb = *(*int32)(unsafe.Add(a, uint32(ao)))
	bc = -2139062144
	if (16843008-bb|bb)&bc == bc {
		a7 = ba
		a8 = ao
		goto aH
	}
	bd = ba
	ap = ao
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = 1
	bf = bd + be
	du = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if du != 0 {
		bd = bf
		ap = ap + be
		goto aI
	}
	E = bf
d:
	bg = E - c
aJ:
	l = bg
	goto J
aG:
	bg = 0
	goto aJ
K:
	m.StepsLeft = b - 1
	dw = Fn9524(m, h, l)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		s = l
		t = e
		u = c
		v = q
		w = j
		x = 3
		goto a
	}
	goto L
M:
	bh = h + 16
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if dz&32 != 0 {
		goto aK
	}
	aq = bh
aL:
	if l == 0 {
		goto n
	}
	if l == 0 {
		goto n
	}
	base.MemoryCopy(m, aq, c, l)
n:
	dB = *(*int32)(unsafe.Add(a, _consts[51]))
	R = dB
	ar = aq
	goto N
aK:
	dA = *(*int32)(unsafe.Add(a, uint32(bh)))
	aq = dA
	goto aL
O:
	m.StepsLeft = b - 1
	dD = Fn4639(m, h, R)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		s = R
		t = ar
		u = c
		v = q
		w = j
		x = 4
		goto a
	}
	bi = dD
	goto P
Q:
	m.G0 = z + 16
	m.StepsLeft = b
	return h
R:
	*(*int32)(unsafe.Add(a, uint32(z))) = F
	dH = *(*int32)(unsafe.Add(a, _consts[24]))
	as = dH
	goto S
T:
	m.StepsLeft = b - 1
	Fn5082(m, as, 25175029, z)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		s = as
		t = S
		u = T
		v = q
		w = j
		x = 5
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, a6, a7, a8, a9, ba, f, bb, bc, bd, be, bf, bg, bh, o, g int32
	var c, aj, ak, al, am, bi, bj, bk, bl, bm, bn, bo, h, bp, bq, an int32
	var ao, L, i, x, j, br, ap, aq, N, bs, ar, bt, bu, bv, bw, bx int32
	var by, bz, z, bA, bB, bC, bD, bE, bF, bG, bH, as, at, bI, bJ, au int32
	var bK, bL, bM, bN, bO, bP, av, bQ, bR, bS, bT, bU, aw, bV, ax, d int32
	var bW, A, bX, ay, O, P, bY, bZ, b0, b1, b2, b3, b4, b5, B, b6 int32
	var b7, b8, b9, ca, cb, cc, cd, az, aA, ce, cf, aB, cg, ch, ci, cj int32
	var ck, cl, aC, cm, cn, co, cp, cq, aD, aE, cr, aF, y, k, cs, aG int32
	var ct, cu, cv, cw, cx, cy, cz, e, cA, cB, cC, cD, cE, cF, cG, Q int32
	var cH, R, cI, cJ, aH, aI, aJ, S, cK, aK, cL, cM, cN, aL, cO, cP int32
	var aM, cQ, cR, cS, cT, cU, aN, cV, cW, cX, cY, cZ, aO, c0, T, c1 int32
	var aP, c2, U, l, c3, aQ, c4, c5, c6, c7, c8, c9, da, C, db, dc int32
	var dd, de, df, dg, dh, D, di, aR, dj, aS, dk, dl, E, dm, aT, aU int32
	var dn, do, V, dp, aV, dq, dr, ds, W, dt, du, dv, X, Y, dw, dx int32
	var dy, dz, dA, aW, dB, dC, dD, dE, dF, dG, dH, aX, aY, F, Z, G int32
	var dI, aZ, dJ, dK, a0, H, I, dL, a1, dM, dN, aa, dO, dP, dQ, ab int32
	var J, dR, dS, dT, dU, dV, dW, ac, dX, dY, dZ, K, ad, ae, d0, d1 int32
	var d2, d3, d4, d5, d6, af, d7, a2, d8, d9, ag, ea, a3, eb, ec, a4 int32
	var a5, ed, ee, ef, eg, eh, ei, ah, ej, ek, el, em, en, ai, eo, p int32
	var q, r, s, t, u, v, ep, eq, er, es, et, eu, n, ev, ew, ex int32
	w = 0
	a6 = m.G1
	if a6 == 2 {
		goto m
	}
	o = l0
	g = l1
	c = l2
	aj = w
	ak = w
	al = w
	am = w
n:
	bi = m.G1
	if bi == 2 {
		goto o
	}
	h = w
p:
	bp = m.G1
	if bp == 0 {
		goto q
	}
	L = aj
	i = ak
	x = al
	j = am
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	N = L
t:
	bs = m.G1
	ar = 0
	if base.B2i32(bs == ar)|base.B2i32(h == ar) != 0 {
		goto u
	}
	ax = N
v:
	d = ax
d:
	bW = m.G1
	if bW != 0 {
		goto w
	}
	A = base.B2i32(c == 2)
x:
	bX = m.G1
	if bX == 0 {
		goto y
	}
	P = A
z:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	aF = x
B:
	y = P
	k = aF
e:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	T = o
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
	U = T
	l = c
F:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
H:
	dH = m.G1
	if dH == 0 {
		goto I
	}
	F = U
	Z = y
	G = j
J:
	dI = m.G1
	if dI == 0 {
		goto K
	}
	H = F
	I = Z
L:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	aa = H
N:
	dO = m.G1
	if dO == 0 {
		goto O
	}
	ab = aa
	J = I
P:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(h == 5) != 0 {
		goto Q
	}
R:
	en = m.G1
	if en == 0 {
		goto S
	}
	ai = J
f:
	eo = m.G1
	if eo == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 28
	ba = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(f)+12))
	be = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = bb
	g = bh
	c = bc
	aj = be
	ak = bd
	al = bf
	am = bg
	goto n
a:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = v
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = u
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 28
	m.StepsLeft = b
	return 0
o:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	h = bo
	goto p
q:
	bq = m.G0
	an = bq - 16
	m.G0 = an
	ao = -1
	L = ao
	i = an
	x = ao
	j = base.B2i32(g == 2)
	goto r
s:
	if j != 0 {
		d = L
		goto d
	}
	ap = 0
	aq = base.B2i32(g&1 == ap)
	if aq != ap {
		N = aq
		goto t
	}
	d = g >> 1
	goto d
u:
	bt = m.G1
	if bt == 2 {
		goto U
	}
	z = g
V:
	bA = m.G1
	bB = m.G1
	if bB == 2 {
		goto W
	}
	as = 0
X:
	if base.B2i32(bA == 0)|base.B2i32(as == 0) != 0 {
		goto Y
	}
	au = z
Z:
	bK = m.G1
	if bK == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bV = m.G1
	if bV == 1 {
		p = o
		q = g
		r = c
		s = N
		t = x
		u = j
		v = 0
		goto a
	}
	ax = aw
	goto v
U:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	z = bz
	goto V
ab:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = at
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	av = 4
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + av
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = z
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + av
	aw = 0
	goto g
W:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	as = bH
	goto X
Y:
	at = 0
	m.StepsLeft = b - 1
	bI = Fn7479(m, z, at)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto ab
	}
	au = bI
	goto Z
aa:
	aw = au
	goto g
w:
	A = g
	goto x
y:
	if A != 0 {
		y = A
		k = x
		goto e
	}
	ay = 0
	O = base.B2i32(c&1 == ay)
	if O != ay {
		P = O
		goto z
	}
	y = O
	k = c >> 1
	goto e
A:
	bZ = m.G1
	if bZ == 2 {
		goto ac
	}
	B = c
ad:
	b6 = m.G1
	b7 = m.G1
	if b7 == 2 {
		goto ae
	}
	az = 0
af:
	if base.B2i32(b6 == 0)|base.B2i32(az == 0) != 0 {
		goto ag
	}
	aB = B
ah:
	cg = m.G1
	if cg == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aE = 1
	cr = m.G1
	if cr == aE {
		p = o
		q = P
		r = c
		s = d
		t = x
		u = j
		v = aE
		goto a
	}
	aF = aD
	goto B
ac:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	B = b5
	goto ad
aj:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aA
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aC = 4
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + aC
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = B
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + aC
	aD = 0
	goto h
ae:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	az = cd
	goto af
ag:
	aA = 0
	m.StepsLeft = b - 1
	ce = Fn7479(m, B, aA)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		goto aj
	}
	aB = ce
	goto ah
ai:
	aD = aB
	goto h
C:
	aG = 0
	ct = m.G1
	if ct == 2 {
		goto ak
	}
	e = o
al:
	cA = m.G1
	if cA == 2 {
		goto am
	}
	Q = aG
an:
	cH = m.G1
	if cH != 0 {
		goto ao
	}
	R = base.B2i32(e == 0)
ap:
	cI = m.G1
	cJ = m.G1
	if cJ != 0 {
		goto aq
	}
	if R != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if aH&2048 != 0 {
		goto b
	}
	aI = base.B2i32(aH&16415 != 16389)
ar:
	if aI != 0 {
		goto as
	}
	aJ = 1
at:
	S = 0
	cK = m.G1
	if base.B2i32(cK == S)|base.B2i32(Q == S) != 0 {
		goto au
	}
	aK = S
av:
	if aK != 0 {
		goto aw
	}
ax:
	cM = m.G1
	if cM == 0 {
		goto ay
	}
b:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(Q == 1) != 0 {
		goto az
	}
aA:
	cP = m.G1
	if cP == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c0 = m.G1
	if c0 == 1 {
		p = o
		q = y
		r = c
		s = d
		t = k
		u = j
		v = 2
		goto a
	}
	T = aO
	goto D
ak:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	e = cz
	goto al
j:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aM
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + aN
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = e
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + aN
	aO = 0
	goto i
am:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	Q = cG
	goto an
ao:
	R = aG
	goto ap
aq:
	aI = R
	goto ar
as:
	aJ = cI
	goto at
au:
	aK = aJ
	goto av
aw:
	m.StepsLeft = b - 1
	Fn9565(m, e)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aM = 0
		goto j
	}
	goto ax
ay:
	aO = e
	goto i
az:
	m.StepsLeft = b - 1
	Fn5226(m, e)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cO = m.G1
	if cO == aL {
		aM = aL
		goto j
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aP = T + 12
	c2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	U = aP
	l = c2
	goto F
G:
	aQ = 0
	c4 = m.G1
	if c4 == 2 {
		goto aC
	}
	C = l
aD:
	db = m.G1
	if db == 2 {
		goto aE
	}
	D = aQ
aF:
	di = m.G1
	if di != 0 {
		goto aG
	}
	aR = base.B2i32(C == 0)
aH:
	dj = m.G1
	if dj == 0 {
		goto aI
	}
	E = C
aJ:
	dm = m.G1
	aT = 0
	if base.B2i32(dm == aT)|base.B2i32(D == aT) != 0 {
		goto aK
	}
aL:
	do = m.G1
	if do == 0 {
		goto aM
	}
	V = E
aN:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(D == 1) != 0 {
		goto aO
	}
aP:
	dr = m.G1
	if dr == 0 {
		goto aQ
	}
	W = V
aR:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(D == 2) != 0 {
		goto aS
	}
aT:
	dv = m.G1
	if dv == 0 {
		goto aU
	}
k:
	dG = m.G1
	if dG == 1 {
		p = U
		q = y
		r = l
		s = d
		t = k
		u = j
		v = 3
		goto a
	}
	goto H
aC:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	C = da
	goto aD
c:
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = Y
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + aW
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = X
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + aW
	goto k
aE:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	D = dh
	goto aF
aG:
	aR = aQ
	goto aH
aI:
	if aR != 0 {
		dl = *(*int32)(unsafe.Add(a, _consts[54]))
		E = dl
		goto aJ
	}
	aS = *(*int32)(unsafe.Add(a, uint32(C+8)))
	dk = base.B2i32(aS < 0)
	if aS < 0 {
		V = dk
		goto aN
	}
	goto k
aK:
	aU = 0
	m.StepsLeft = b - 1
	Fn5082(m, E, 25238427, aU)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		X = E
		Y = aU
		goto c
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	m.StepsLeft = b - 1
	Fn10194(m)
	a = m.M
	b = m.StepsLeft
	aV = 1
	dq = m.G1
	if dq == aV {
		X = V
		Y = aV
		goto c
	}
	goto aP
aQ:
	ds = *(*int32)(unsafe.Add(a, _consts[54]))
	W = ds
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5082(m, W, 27754496, 0)
	a = m.M
	b = m.StepsLeft
	du = m.G1
	if du == 1 {
		X = W
		Y = 2
		goto c
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aX = *(*int32)(unsafe.Add(a, uint32(l+24)))
	aY = 2
	F = aX
	Z = aY
	G = base.B2i32(aX == aY)
	goto J
K:
	if G != 0 {
		ai = Z
		goto f
	}
	aZ = F + 16
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if dJ&32 != 0 {
		goto aV
	}
	a0 = aZ
aW:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = a0
	H = i + 4
	I = 1
	goto L
aV:
	dK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = dK
	goto aW
M:
	a1 = 4
	m.StepsLeft = b - 1
	dM = Fn10199(m, 2819, H, -1, 0, a1)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		p = H
		q = I
		r = l
		s = d
		t = k
		u = G
		v = a1
		goto a
	}
	aa = dM
	goto N
O:
	if aa != -1 {
		ai = I
		goto f
	}
	dP = *(*int32)(unsafe.Add(a, _consts[52]))
	dQ = *(*int32)(unsafe.Add(a, uint32(l+24)))
	ab = dP
	J = dQ
	goto P
Q:
	dS = m.G1
	if dS == 2 {
		goto aX
	}
	K = 25227091
	ad = ab
	ae = J
aY:
	d0 = m.G1
	if d0 == 2 {
		goto aZ
	}
	af = 0
a0:
	d7 = m.G1
	a2 = 0
	if base.B2i32(d7 == a2)|base.B2i32(af == a2) != 0 {
		goto a1
	}
	ag = K
a2:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(af == 1) != 0 {
		goto a3
	}
a4:
	ec = m.G1
	if ec == 0 {
		goto a5
	}
a6:
	em = m.G1
	if em == 1 {
		p = ab
		q = J
		r = l
		s = d
		t = k
		u = G
		v = 5
		goto a
	}
	goto R
aX:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 12
	dW = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dW)))
	dX = *(*int32)(unsafe.Add(a, uint32(ac)))
	dY = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dZ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	K = dX
	ad = dY
	ae = dZ
	goto aY
l:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = a5
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = a4
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ae
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 12
	goto a6
aZ:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	af = d6
	goto a0
a1:
	m.StepsLeft = b - 1
	d8 = Fn5218(m, K, ad, ae)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		a4 = K
		a5 = 0
		goto l
	}
	ag = d8
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5256(m, ag)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	eb = m.G1
	if eb == a3 {
		a4 = ag
		a5 = a3
		goto l
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	m.G0 = i + 16
	m.StepsLeft = b
	return ai
}
func Fn5755(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aZ, a0, a1, a2, a3, w, a4, a5, a6, a7, k, i, ab, ac, a8 int32
	var a9, ba, bb, bc, bd, be, j, bf, bg, ad, bh, ae, af, d, h, bi int32
	var ag, ah, ai, G, bj, aj, ak, bk, bl, bm, bn, bo, al, bp, bq, H int32
	var x, br, bs, bt, bu, bv, bw, bx, am, by, bz, an, bA, ao, bB, bC int32
	var bD, bE, bF, bG, bH, bI, ap, bJ, bK, bL, bM, bN, c, bO, aq, bP int32
	var bQ, I, ar, J, as, K, bR, at, bS, au, l, bT, av, L, N, bU int32
	var aw, bV, bW, bX, bY, bZ, ax, b0, b1, O, y, b2, b3, b4, b5, b6 int32
	var b7, b8, ay, b9, ca, az, cb, aA, cc, cd, ce, cf, cg, ch, ci, cj int32
	var aB, ck, cl, cm, aC, cn, co, P, cp, Q, cq, R, aD, S, aE, cr int32
	var z, cs, T, ct, cu, aF, A, cv, B, cw, cx, cy, cz, cA, n, cB int32
	var cC, cD, cE, cF, o, e, aG, aH, aI, cG, cH, cI, cJ, cK, cL, cM int32
	var aJ, cN, cO, p, U, cP, cQ, C, aK, cR, aL, V, g, W, X, cS int32
	var aM, cT, cU, Y, cV, q, aN, Z, cW, aO, f, cX, cY, cZ, c0, c1 int32
	var c2, c3, r, c4, c5, c6, aP, c7, D, c8, aQ, c9, da, db, dc, dd int32
	var de, aR, df, dg, aa, E, dh, di, dj, dk, dl, dm, dn, aS, do, dp int32
	var aT, dq, aU, dr, ds, dt, du, dv, dw, dx, dy, aV, dz, dA, dB, dC int32
	var dD, aW, aX, dE, dF, dG, s, t, u, dH, dI, dJ, dK, dL, dM, F int32
	var dN, dO, dP int32
	var aY int64
	v = 0
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	k = l0
	i = l1
	ab = v
	ac = v
i:
	a8 = m.G1
	if a8 == 2 {
		goto j
	}
	j = v
k:
	bf = m.G1
	if bf == 0 {
		goto l
	}
	af = v
	d = ab
	h = ac
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	G = k
o:
	bj = m.G1
	aj = 0
	if base.B2i32(bj == aj)|base.B2i32(j == aj) != 0 {
		goto p
	}
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	c = G
c:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	N = c
t:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
v:
	co = m.G1
	if co == 0 {
		goto w
	}
	P = N
d:
	cp = m.G1
	if cp == 0 {
		goto x
	}
	A = P
y:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(j == 2) != 0 {
		goto z
	}
	D = A
A:
	c8 = m.G1
	if c8 == 0 {
		goto B
	}
C:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
E:
	dD = m.G1
	if dD == 0 {
		goto F
	}
	aW = D
	aX = d
G:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
I:
	dG = m.G1
	if dG == 0 {
		goto J
	}
	m.StepsLeft = b
	return
h:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 16
	a3 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = a4
	i = a5
	ab = a6
	ac = a7
	goto i
b:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = u
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = h
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 16
	m.StepsLeft = b
	return
j:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	j = be
	goto k
l:
	bg = m.G0
	ad = bg - 16
	m.G0 = ad
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	ae = bh & 31
	af = base.B2i32(uint32(ae-1) < 15)
	d = ae
	h = ad
	goto m
n:
	if af != 0 {
		c = k
		goto c
	}
	if 31 < uint32(d) {
		P = k
		goto d
	}
	ag = int32(1) << (uint(d) % 32)
	if ag&337379328 != 0 {
		c = k
		goto c
	}
	ah = ag & -530448383
	if ah != 0 {
		N = ah
		goto t
	}
	ai = base.B2i32(d != 27)
	if d != 27 {
		P = ai
		goto d
	}
	G = ai
	goto o
p:
	ak = 0
	bk = m.G1
	if bk == 2 {
		goto K
	}
	H = 25187293
	x = ak
L:
	br = m.G1
	if br == 2 {
		goto M
	}
	am = ak
N:
	by = m.G1
	if by == 0 {
		goto O
	}
P:
	bA = m.G1
	ao = 0
	if base.B2i32(bA == ao)|base.B2i32(am == ao) != 0 {
		goto Q
	}
R:
	bC = m.G1
	if bC == 0 {
		goto S
	}
T:
	bM = m.G1
	if bM == 1 {
		s = G
		t = d
		u = 0
		goto b
	}
	goto q
K:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 8
	bo = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	bq = *(*int32)(unsafe.Add(a, uint32(al)+4))
	H = bp
	x = bq
	goto L
U:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = H
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = x
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	goto T
M:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	am = bx
	goto N
O:
	bz = m.G0
	an = bz - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = x
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5110(m, H, x)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto U
	}
	goto R
S:
	m.StepsLeft = b - 1
	Fn5113(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
r:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aq = *(*int32)(unsafe.Add(a, uint32(c+8)))
	bP = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if aq != bP {
		goto V
	}
	I = c + 16
	ar = *(*int32)(unsafe.Add(a, uint32(I)))
	if ar != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	au = Fn12739(m, 2004)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		aW = c
		aX = I
		goto G
	}
	l = au
e:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l+2000))) = bT
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	av = l
	L = 0
X:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = L + 1
	*(*int32)(unsafe.Add(a, uint32(av+L<<2))) = i
	m.G0 = h + 16
	m.StepsLeft = b
	return
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	av = bQ
	L = aq
	goto X
W:
	J = ar - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	as = c + 4
	K = *(*int32)(unsafe.Add(a, uint32(as)))
	bR = *(*int32)(unsafe.Add(a, uint32(K+2000)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bR
	at = c + 20
	bS = *(*int32)(unsafe.Add(a, uint32(at)))
	if uint32(bS) <= uint32(J) {
		l = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = J
	l = K
	goto e
u:
	aw = 0
	bV = m.G1
	if bV == 2 {
		goto Y
	}
	O = 25186879
	y = aw
Z:
	b2 = m.G1
	if b2 == 2 {
		goto aa
	}
	ay = aw
ab:
	b9 = m.G1
	if b9 == 0 {
		goto ac
	}
ad:
	cb = m.G1
	aA = 0
	if base.B2i32(cb == aA)|base.B2i32(ay == aA) != 0 {
		goto ae
	}
af:
	cd = m.G1
	if cd == 0 {
		goto ag
	}
ah:
	aC = 1
	cn = m.G1
	if cn == aC {
		s = N
		t = d
		u = aC
		goto b
	}
	goto v
Y:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 8
	bZ = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ax)))
	b1 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	O = b0
	y = b1
	goto Z
ai:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = O
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = y
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 8
	goto ah
aa:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	ay = b8
	goto ab
ac:
	ca = m.G0
	az = ca - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = y
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5110(m, O, y)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		goto ai
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5113(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	Q = 0
	cq = m.G0
	R = cq - 16
	m.G0 = R
	aD = *(*int32)(unsafe.Add(a, _consts[31]))
	if aD == Q {
		goto aj
	}
	z = aD
ak:
	if z != 0 {
		goto al
	}
am:
	T = z
f:
	m.StepsLeft = b - 1
	ct = Fn5628(m, T)
	a = m.M
	b = m.StepsLeft
	aF = ct
an:
	m.G0 = R + 16
	A = aF
	goto y
ao:
	cu = *(*int32)(unsafe.Add(a, uint32(z+328)))
	aF = cu
	goto an
aj:
	m.StepsLeft = b - 1
	S = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = S
	if S == 0 {
		T = Q
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(S+28)))
	if aE == 0 {
		T = Q
		goto f
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	z = cr
	goto ak
al:
	cs = *(*int32)(unsafe.Add(a, _consts[55]))
	if cs == 0 {
		goto ao
	}
	goto am
z:
	B = 0
	cw = m.G1
	if cw == 2 {
		goto ap
	}
	o = A
	e = i
	aG = B
	aH = B
	aI = B
aq:
	cG = m.G1
	if cG == 2 {
		goto ar
	}
	aJ = B
as:
	cN = m.G1
	if cN == 0 {
		goto at
	}
	p = aG
	U = aH
au:
	cP = m.G1
	if cP == 0 {
		goto av
	}
	V = o
	g = p
	W = U
	X = aI
aw:
	cS = m.G1
	aM = 0
	if base.B2i32(cS == aM)|base.B2i32(aJ == aM) != 0 {
		goto ax
	}
	Y = V
ay:
	cV = m.G1
	if cV == 0 {
		goto az
	}
	aO = g
aA:
	f = aO
a:
	cX = m.G1
	if cX == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c7 = m.G1
	if c7 == 1 {
		s = A
		t = d
		u = 2
		goto b
	}
	D = aP
	goto A
ap:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 20
	cA = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(n)))
	cC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(n)+16))
	o = cB
	e = cC
	aG = cF
	aH = cD
	aI = cE
	goto aq
aC:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = g
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 20
	aP = 0
	goto g
ar:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	aJ = cM
	goto as
at:
	cO = *(*int32)(unsafe.Add(a, uint32(o+536)))
	p = 0
	U = base.B2i32(uint32(e) < uint32(cO))
	goto au
av:
	if U != 0 {
		f = p
		goto a
	}
	if e&3 != 0 {
		f = p
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(o+540)))
	if uint32(cQ) < uint32(e) {
		f = p
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(o+524)))
	aK = 0
	if C != 0 {
		goto aD
	}
	aL = aK
aE:
	V = C
	g = aK
	W = C + 8
	X = aL
	goto aw
aD:
	cR = *(*int32)(unsafe.Add(a, uint32(C)))
	aL = cR
	goto aE
ax:
	m.StepsLeft = b - 1
	cT = Fn12697(m, e, W, X, 4, 2834)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		goto aC
	}
	Y = cT
	goto ay
az:
	if Y == 0 {
		f = g
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(Y)))
	if q == 0 {
		f = g
		goto a
	}
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(q+18))))
	if aN == 0 {
		f = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if uint32(e) < uint32(Z) {
		f = g
		goto a
	}
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(q+16))))
	if uint32(cW*aN+Z) <= uint32(e) {
		f = g
		goto a
	}
	aY = *(*int64)(unsafe.Add(a, uint32(q+8)))
	aO = base.B2i32(uint64(aY*base.I64_extend_i32_u(e-Z)&281474976710655) < uint64(aY))
	goto aA
aB:
	aP = f
	goto g
B:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	if D != 0 {
		goto aF
	}
	aQ = 25186830
aG:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aQ
	goto C
aF:
	aQ = 25187214
	goto aG
D:
	da = m.G1
	if da == 2 {
		goto aH
	}
	aa = 25208719
	E = h
aI:
	dh = m.G1
	if dh == 2 {
		goto aJ
	}
	aS = 0
aK:
	do = m.G1
	if do == 0 {
		goto aL
	}
aM:
	dq = m.G1
	aU = 0
	if base.B2i32(dq == aU)|base.B2i32(aS == aU) != 0 {
		goto aN
	}
aO:
	ds = m.G1
	if ds == 0 {
		goto aP
	}
aQ:
	dC = m.G1
	if dC == 1 {
		s = D
		t = d
		u = 3
		goto b
	}
	goto E
aH:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aR)))
	dg = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aa = df
	E = dg
	goto aI
aR:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aa
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = E
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 8
	goto aQ
aJ:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	aS = dn
	goto aK
aL:
	dp = m.G0
	aT = dp - 16
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = E
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5110(m, aa, E)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto aR
	}
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5113(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn5633(m)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		s = aW
		t = aX
		u = 4
		goto b
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6048(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ao, ap, aq, ar, as, k, at, au, av, aw, ax, d, F, L, N int32
	var O, ay, az, aA, aB, aC, aD, aE, l, aF, aG, P, Q, R, S, aH int32
	var T, U, e, f, G, aI, V, W, aJ, aK, aL, aM, aN, X, aO, aP int32
	var q, Y, aQ, aR, aS, aT, aU, aV, aW, Z, aX, aY, H, aZ, aa, a0 int32
	var a1, ab, a2, a3, a4, a5, a6, a7, a8, ac, a9, ba, bb, ad, bc, c int32
	var bd, h, be, bf, bg, ae, af, bh, ag, bi, bj, bk, bl, g, r, bm int32
	var ah, s, t, u, bn, bo, n, ai, v, w, bp, bq, br, bs, bt, i int32
	var aj, I, ak, bu, x, J, y, bv, bw, o, z, al, K, am, an, bx int32
	var by, bz, A, B, C, D, E, bA, bB, bC, bD, bE, bF, p, bG, bH int32
	var bI int32
	j = 0
	ao = m.G1
	if ao == 2 {
		goto f
	}
	d = l0
	F = j
	L = j
	N = j
	O = j
g:
	ay = m.G1
	if ay == 2 {
		goto h
	}
	l = j
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	e = L
	f = N
	G = O
k:
	aI = m.G1
	V = 0
	if base.B2i32(aI == V)|base.B2i32(l == V) != 0 {
		goto l
	}
	c = F
m:
	bd = m.G1
	if bd != 0 {
		goto n
	}
	h = base.B2i32(e == 0)
o:
	be = m.G1
	bf = m.G1
	if bf != 0 {
		goto p
	}
	if h != 0 {
		goto d
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	ae = bg & 128
q:
	if ae != 0 {
		goto r
	}
	af = 1
s:
	if af != 0 {
		goto t
	}
u:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(l == 2) != 0 {
		goto v
	}
w:
	br = m.G1
	if br == 0 {
		goto x
	}
	al = d
y:
	K = al
	am = e
	an = h
z:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(l == 3) != 0 {
		goto A
	}
d:
	bz = m.G1
	if bz == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 20
	as = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	au = *(*int32)(unsafe.Add(a, uint32(k)+8))
	av = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = at
	F = ax
	L = au
	N = av
	O = aw
	goto g
a:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = E
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = D
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 20
	m.StepsLeft = b
	return 0
h:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	l = aE
	goto i
j:
	aG = m.G0
	P = aG - 16
	m.G0 = P
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if Q&32768 == 0 {
		goto C
	}
	S = d + 28
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	T = S
	U = aH
D:
	e = U
	f = P
	G = T
	goto k
C:
	R = int32(uint32(Q) >> 16)
	T = R
	U = R & 15
	goto D
l:
	W = 0
	aJ = m.G1
	if aJ == 2 {
		goto E
	}
	q = e
	Y = W
F:
	aQ = m.G1
	if aQ == 2 {
		goto G
	}
	Z = W
H:
	aX = m.G1
	if aX == 0 {
		goto I
	}
	H = Y
J:
	aZ = m.G1
	aa = 0
	if base.B2i32(aZ == aa)|base.B2i32(Z == aa) != 0 {
		goto K
	}
	ab = q
L:
	a2 = m.G1
	if a2 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bc = m.G1
	if bc == 1 {
		A = d
		B = F
		C = e
		D = G
		E = 0
		goto a
	}
	c = ad
	goto m
E:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 8
	aN = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(X)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)+4))
	q = aO
	Y = aP
	goto F
N:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = q
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = H
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	ad = 0
	goto e
G:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	Z = aW
	goto H
I:
	aY = *(*int32)(unsafe.Add(a, _consts[39]))
	H = aY
	goto J
K:
	m.StepsLeft = b - 1
	a0 = Fn4010(m, H, q)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto N
	}
	ab = a0
	goto L
M:
	ad = ab
	goto e
n:
	h = G
	goto o
p:
	ae = h
	goto q
r:
	af = be
	goto s
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(l == 1) != 0 {
		goto O
	}
P:
	bj = m.G1
	if bj == 0 {
		goto Q
	}
	goto u
O:
	m.StepsLeft = b - 1
	Fn5754(m, c)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bi = m.G1
	if bi == ag {
		A = d
		B = c
		C = e
		D = h
		E = ag
		goto a
	}
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bk&32 != 0 {
		goto R
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c+20)))
	g = bl
S:
	r = e << 2
	if r == 0 {
		v = r
		w = g
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	ah = int32(uint32(bm)>>20) & 15
	if ah == 0 {
		v = r
		w = g
		goto b
	}
	s = 1
	t = d + 24
	u = g
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(s+(d+16)-1))))
	if bn != 0 {
		goto U
	}
	n = u
V:
	if uint32(ah) <= uint32(s) {
		v = t
		w = n
		goto b
	}
	ai = t + 8
	if n != r+g {
		s = s + 1
		t = ai
		u = n
		goto T
	}
	v = ai
	w = n
b:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	K = (w - g) >> 2
	am = v
	an = g
	goto z
R:
	g = c + 12
	goto S
U:
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	n = u + 4
	goto V
v:
	m.StepsLeft = b - 1
	Fn5754(m, c)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		A = d
		B = c
		C = e
		D = h
		E = 2
		goto a
	}
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bs&32 != 0 {
		goto W
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c+20)))
	i = bt
X:
	aj = e << 2
	if aj == 0 {
		z = i
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ak = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if uint32(ak) <= uint32(I) {
		z = i
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+36)))
	x = bu + I*12
	J = I + 1
	y = i
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(x)))
	if bv != -1 {
		goto Z
	}
	o = y
aa:
	if uint32(ak) <= uint32(J) {
		z = o
		goto c
	}
	if o != aj+i {
		x = x + 12
		J = J + 1
		y = o
		goto Y
	}
	z = o
c:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	al = (z - i) >> 2
	goto y
W:
	i = c + 12
	goto X
Z:
	bw = *(*int32)(unsafe.Add(a, uint32(x+8)))
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	o = y + 4
	goto aa
A:
	m.StepsLeft = b - 1
	Fn4048(m, c, K)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		A = K
		B = c
		C = am
		D = an
		E = 3
		goto a
	}
	goto d
B:
	m.G0 = f + 16
	m.StepsLeft = b
	return c
}
func Fn6164(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, b6, b7, b8, b9, ca, c, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var aR, q, B, aq, aS, C, aT, D, E, ck, cl, cm, cn, co, cp, cq int32
	var r, cr, aU, aV, ar, s, t, cs, aW, aX, ct, cu, cv, cw, cx, cy int32
	var cz, g, cA, cB, cC, cD, cE, cF, cG, aY, cH, aZ, cI, cJ, cK, a0 int32
	var cL, cM, a1, a2, cN, cO, cP, cQ, cR, cS, a3, cT, cU, cV, cW, cX int32
	var a4, cY, d, cZ, as, c0, c1, F, c2, G, c3, u, c4, c5, c6, c7 int32
	var c8, H, c9, da, db, dc, I, a5, a6, a7, dd, de, df, dg, dh, di int32
	var dj, a8, dk, dl, at, a9, ba, bb, bc, bd, dm, J, dn, be, K, bf int32
	var L, do, bg, dp, bh, bi, bj, bk, bl, dq, au, av, dr, bm, aw, ds int32
	var dt, du, dv, dw, dx, dy, dz, N, dA, dB, dC, bn, dD, bo, dE, bp int32
	var bq, ax, ay, az, br, dF, bs, v, O, aA, bt, bu, j, k, dG, bv int32
	var bw, dH, aB, h, w, P, dI, bx, l, dJ, Q, dK, R, dL, S, dM int32
	var aC, n, by, bz, bA, bB, aD, bC, bD, bE, aE, bF, bG, dN, x, y int32
	var dO, dP, dQ, aF, bH, aG, o, aH, z, bI, aI, bJ, bK, T, U, bL int32
	var bM, dR, V, bN, W, X, Y, dS, aJ, dT, dU, dV, dW, dX, Z, dY int32
	var dZ, d0, d1, aa, aK, bO, bP, d2, d3, d4, d5, d6, d7, d8, bQ, d9 int32
	var ea, eb, aL, aM, ec, bR, ed, ee, bS, ef, eg, eh, ei, ej, ek, el int32
	var ab, em, en, eo, bT, ep, aN, eq, bU, er, es, et, eu, ev, bV, ew int32
	var ex, ac, bW, ey, ez, eA, eB, eC, eD, eE, bX, eF, eG, ad, ae, eH int32
	var bY, eI, eJ, bZ, eK, eL, eM, eN, eO, eP, eQ, b0, eR, eS, eT, b1 int32
	var eU, aO, eV, p, af, A, eW, b2, ag, eX, eY, i, eZ, b3, e0, e1 int32
	var aP, e2, b4, e3, aQ, e4, ah, ai, aj, ak, al, am, an, ao, ap, e5 int32
	var e6, e7, e8, e9, fa, e, fb, fc, fd, b5 int32
	f = 0
	b6 = m.G1
	if b6 == 2 {
		goto q
	}
	aR = l0
	q = l1
	B = f
	aq = f
	aS = f
	C = f
	aT = f
	D = f
	E = f
r:
	ck = m.G1
	if ck == 2 {
		goto s
	}
	r = f
t:
	cr = m.G1
	if cr == 0 {
		goto u
	}
	ar = aR
	s = aS
	t = aT
v:
	cs = m.G1
	aW = 0
	if base.B2i32(cs == aW)|base.B2i32(r == aW) != 0 {
		goto w
	}
	d = aq
x:
	cZ = m.G1
	if cZ != 0 {
		goto y
	}
	as = base.B2i32(d == 2)
z:
	c0 = m.G1
	if c0 == 0 {
		goto A
	}
	F = as
B:
	c2 = m.G1
	if c2 == 0 {
		goto C
	}
	G = F
D:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(r == 1) != 0 {
		goto E
	}
F:
	bo = G
G:
	dE = m.G1
	if dE == 0 {
		goto H
	}
	ax = bo
	ay = q
	az = s
	br = C
I:
	dF = m.G1
	if dF == 0 {
		goto J
	}
	bs = ax
	v = D
	O = E
K:
	aA = bs
	bt = ay
	bu = B
	j = az
	k = br
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = m.G1
	if dG == 0 {
		goto M
	}
	h = aA
	w = bt
	P = bu
N:
	dI = m.G1
	if dI == 0 {
		goto O
	}
	W = h
	X = w
	Y = P
P:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(r == 2) != 0 {
		goto Q
	}
	aN = W
R:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(r == 3) != 0 {
		goto S
	}
	aO = j
T:
	eV = m.G1
	if eV == 0 {
		ag = aO
		goto f
	}
	p = X
	af = Y
	A = aO
d:
	eW = m.G1
	if eW == 0 {
		goto U
	}
V:
	ag = A
f:
	eX = m.G1
	if eX == 0 {
		goto W
	}
X:
	aQ = ag
g:
	e4 = m.G1
	if e4 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 36
	ca = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = cb
	q = cj
	B = cc
	aq = cd
	aS = ce
	C = cf
	aT = cg
	D = ch
	E = ci
	goto r
a:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = ap
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = an
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ao
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 36
	m.StepsLeft = b
	return 0
s:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	r = cq
	goto t
u:
	aU = m.G0
	aV = aU - 16
	m.G0 = aV
	ar = aU
	s = 2
	t = aV
	goto v
w:
	aX = 0
	ct = m.G1
	if ct == 2 {
		goto Z
	}
	g = q
aa:
	cA = m.G1
	if cA == 2 {
		goto ab
	}
	aY = aX
ac:
	cH = m.G1
	if cH != 0 {
		goto ad
	}
	aZ = base.B2i32(g == 0)
ae:
	cI = m.G1
	if cI == 0 {
		goto af
	}
ag:
	cK = m.G1
	a0 = 0
	if base.B2i32(cK == a0)|base.B2i32(aY == a0) != 0 {
		goto ah
	}
	a1 = g
ai:
	a2 = a1
aj:
	cN = m.G1
	if cN == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cY = m.G1
	if cY == 1 {
		ah = ar
		ai = q
		aj = B
		ak = aq
		al = s
		am = C
		an = D
		ao = E
		ap = 0
		goto a
	}
	d = a4
	goto x
Z:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	g = cz
	goto aa
al:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = 0
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + a3
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = g
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + a3
	a4 = 0
	goto h
ab:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	aY = cG
	goto ac
ad:
	aZ = aX
	goto ae
af:
	if aZ != 0 {
		goto i
	}
	if g&3 != 0 {
		goto i
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if cJ&31 == 5 {
		a2 = g
		goto aj
	}
i:
	goto ag
ah:
	m.StepsLeft = b - 1
	cL = Fn7671(m, g, 5, 25250751, 3377)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		goto al
	}
	a1 = cL
	goto ai
ak:
	a4 = a2
	goto h
y:
	as = ar
	goto z
A:
	if as != 0 {
		aQ = s
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[31]))
	F = c1
	goto B
C:
	if F != 0 {
		bo = F
		goto G
	}
	G = t + 12
	goto D
E:
	u = 0
	c4 = m.G1
	if c4 == 2 {
		goto am
	}
	I = G
	a5 = u
	a6 = u
	a7 = u
an:
	dd = m.G1
	if dd == 2 {
		goto ao
	}
	a8 = u
ap:
	dk = m.G1
	if dk == 0 {
		goto aq
	}
	be = u
	K = a5
	bf = a6
	L = a7
ar:
	do = m.G1
	if do == 0 {
		goto as
	}
	av = bf
at:
	dr = m.G1
	bm = 0
	if base.B2i32(dr == bm)|base.B2i32(a8 == bm) != 0 {
		goto au
	}
j:
	dt = m.G1
	if dt == 0 {
		goto av
	}
k:
	bn = 1
	dD = m.G1
	if dD == bn {
		ah = G
		ai = q
		aj = B
		ak = d
		al = s
		am = C
		an = D
		ao = E
		ap = bn
		goto a
	}
	goto F
am:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 16
	c8 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(H)))
	da = *(*int32)(unsafe.Add(a, uint32(H)+4))
	db = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(H)+12))
	I = c9
	a5 = dc
	a6 = da
	a7 = db
	goto an
aw:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = aw
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(N))) = I
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = K
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 16
	goto k
ao:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	a8 = dj
	goto ap
aq:
	dl = m.G0
	at = dl - 16
	m.G0 = at
	a9 = *(*int32)(unsafe.Add(a, _consts[32]))
	ba = *(*int32)(unsafe.Add(a, _consts[31]))
	if ba != 0 {
		J = ba
		goto l
	}
	m.StepsLeft = b - 1
	bb = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = bb
	bc = 0
	bd = *(*int32)(unsafe.Add(a, uint32(bb+28)))
	if bd == bc {
		J = bc
		goto l
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	J = dm
l:
	dn = *(*int32)(unsafe.Add(a, uint32(a9+44)))
	be = base.B2i32(J != dn)
	K = at
	bf = J
	L = a9
	goto ar
as:
	if be == 0 {
		goto ax
	}
	bi = *(*int32)(unsafe.Add(a, _consts[31]))
	if bi != 0 {
		au = bi
		goto m
	}
	m.StepsLeft = b - 1
	bj = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bj
	bk = 0
	bl = *(*int32)(unsafe.Add(a, uint32(bj+28)))
	if bl == bk {
		au = bk
		goto m
	}
	dq = *(*int32)(unsafe.Add(a, uint32(bl+12)))
	au = dq
m:
	av = au
	goto at
ax:
	bg = L + 48
	dp = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = dp + 1
	*(*int32)(unsafe.Add(a, uint32(bg))) = bh
	*(*int32)(unsafe.Add(a, uint32(I))) = bh
	goto j
au:
	aw = 0
	m.StepsLeft = b - 1
	Fn11485(m, av, L, aw, aw, I)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aw
	}
	goto j
av:
	m.G0 = K + 16
	goto k
H:
	bp = *(*int32)(unsafe.Add(a, _consts[53]))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ax = base.B2i32(bq == 0)
	ay = bp
	az = 2
	br = bq
	goto I
J:
	if ax != 0 {
		ag = az
		goto f
	}
	bs = ay + 4
	v = d + 16
	O = d + 12
	goto K
M:
	bv = 61
	m.StepsLeft = b - 1
	bw = Fn12717(m, k, bv)
	a = m.M
	b = m.StepsLeft
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	if dH == bv {
		goto ay
	}
	aB = 0
az:
	h = aB
	w = aA
	P = base.B2i32(aB == 0)
	goto N
ay:
	aB = bw
	goto az
O:
	if P != 0 {
		p = w
		af = P
		A = j
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	l = h + 1
	if l&3 == 0 {
		n = l
		goto b
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if dJ == 0 {
		goto aA
	}
	Q = h + 2
	if Q&3 == 0 {
		n = Q
		goto b
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if dK == 0 {
		x = Q
		goto c
	}
	b5 = 3
	R = h + b5
	if R&b5 == 0 {
		n = R
		goto b
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if dL == 0 {
		x = R
		goto c
	}
	S = h + 4
	if S&3 == 0 {
		n = S
		goto b
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if dM == 0 {
		x = S
		goto c
	}
	aC = h + 5
	if aC&3 != 0 {
		x = aC
		goto c
	}
	n = aC
b:
	by = n - 5
	bz = n - 4
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bA = 4
	bB = by + bA
	aD = bz + bA
	bC = *(*int32)(unsafe.Add(a, uint32(aD)))
	bD = -2139062144
	if (16843008-bC|bC)&bD == bD {
		by = bB
		bz = aD
		goto aB
	}
	bE = bB
	aE = aD
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = 1
	bG = bE + bF
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if dN != 0 {
		bE = bG
		aE = aE + bF
		goto aC
	}
	x = bG
c:
	y = x - l
aD:
	dO = base.B2i32(bx != y)
	if bx != y {
		p = w
		af = dO
		A = j
		goto d
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if dP&32 != 0 {
		goto aE
	}
	aF = v
aF:
	if y == 0 {
		goto aG
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if bH == 0 {
		goto aH
	}
	aG = h + 2
	o = aF
	aH = y - 1
	z = bH
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if z != bI {
		T = o
		U = z
		goto e
	}
	if bI == 0 {
		T = o
		U = z
		goto e
	}
	if aH == 0 {
		T = o
		U = z
		goto e
	}
	aI = 1
	bJ = o + aI
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	if bK != 0 {
		aG = aG + aI
		o = bJ
		aH = aH - aI
		z = bK
		goto aI
	}
	T = bJ
	U = 0
e:
	bL = T
	bM = U
aJ:
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	V = bM - dR
aK:
	if V != 0 {
		p = w
		af = V
		A = j
		goto d
	}
	bN = k ^ -1
	W = bN + l
	X = bN
	Y = V
	goto P
aA:
	y = 0
	goto aD
aE:
	dQ = *(*int32)(unsafe.Add(a, uint32(v)))
	aF = dQ
	goto aF
aG:
	V = 0
	goto aK
aH:
	bL = aF
	bM = 0
	goto aJ
Q:
	aJ = 0
	dT = m.G1
	if dT == 2 {
		goto aL
	}
	aa = k
	aK = W
	bO = aJ
	bP = aJ
aM:
	d2 = m.G1
	if d2 == 2 {
		goto aN
	}
	bQ = aJ
aO:
	d9 = m.G1
	if d9 == 0 {
		goto aP
	}
	aL = bO
	aM = bP
aQ:
	ec = m.G1
	bR = 0
	if base.B2i32(ec == bR)|base.B2i32(bQ == bR) != 0 {
		goto aR
	}
	bS = aa
aS:
	ef = m.G1
	if ef == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ep = m.G1
	if ep == 1 {
		ah = W
		ai = X
		aj = Y
		ak = d
		al = j
		am = k
		an = v
		ao = O
		ap = 2
		goto a
	}
	aN = bT
	goto R
aL:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 16
	dX = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = *(*int32)(unsafe.Add(a, uint32(Z)))
	dZ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aa = dY
	aK = dZ
	bO = d1
	bP = d0
	goto aM
aU:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = 0
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aL
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 16
	bT = 0
	goto n
aN:
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 - 4
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	bQ = d8
	goto aO
aP:
	ea = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	eb = Fn4625(m)
	a = m.M
	b = m.StepsLeft
	aL = ea
	aM = eb
	goto aQ
aR:
	m.StepsLeft = b - 1
	ed = Fn9521(m, aL, aa, aK, aM)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		goto aU
	}
	bS = ed
	goto aS
aT:
	bT = bS
	goto n
S:
	bU = 0
	er = m.G1
	if er == 2 {
		goto aV
	}
	ac = d
	bW = bU
aW:
	ey = m.G1
	if ey == 2 {
		goto aX
	}
	bX = bU
aY:
	eF = m.G1
	if eF == 0 {
		goto aZ
	}
	ae = bW
a0:
	eH = m.G1
	bY = 0
	if base.B2i32(eH == bY)|base.B2i32(bX == bY) != 0 {
		goto a1
	}
	bZ = ac
a2:
	eK = m.G1
	if eK == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eU = m.G1
	if eU == 1 {
		ah = aN
		ai = X
		aj = Y
		ak = d
		al = j
		am = k
		an = v
		ao = O
		ap = 3
		goto a
	}
	aO = b1
	goto T
aV:
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu - 8
	ev = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(ev)))
	ew = *(*int32)(unsafe.Add(a, uint32(bV)))
	ex = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	ac = ew
	bW = ex
	goto aW
a4:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ac
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = ae
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 8
	b1 = 0
	goto o
aX:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 4
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	bX = eE
	goto aY
aZ:
	eG = m.G0
	ad = eG - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = aN
	ae = ad
	goto a0
a1:
	m.StepsLeft = b - 1
	eI = Fn4012(m, 2, ae)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		goto a4
	}
	bZ = eI
	goto a2
a3:
	m.G0 = ae + 16
	b1 = bZ
	goto o
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b2 != 0 {
		aA = p + 4
		bt = p
		bu = af
		j = A
		k = b2
		goto L
	}
	goto V
W:
	eY = *(*int32)(unsafe.Add(a, _consts[31]))
	if eY != 0 {
		aQ = ag
		goto g
	}
	i = *(*int32)(unsafe.Add(a, _consts[32]))
	eZ = *(*int32)(unsafe.Add(a, uint32(i+184)))
	b3 = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if eZ != b3 {
		goto p
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(i+188)))
	e1 = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if e0 != e1 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn10100(m, i, b3)
	a = m.M
	b = m.StepsLeft
p:
	aP = i + 48
	e2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	b4 = e2 - 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = b4
	*(*int32)(unsafe.Add(a, uint32(t+12))) = b4
	e3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if e3 == 0 {
		goto a5
	}
a6:
	goto X
a5:
	*(*int32)(unsafe.Add(a, uint32(i+44))) = 0
	m.StepsLeft = b - 1
	Fn10082(m, i+40)
	a = m.M
	b = m.StepsLeft
	goto a6
Y:
	m.G0 = t + 16
	m.StepsLeft = b
	return aQ
}
func Fn6171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aq = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aq
	T = aq
	U = S
	goto L
M:
	as = 0
	m.StepsLeft = b - 1
	bx = Fn10895(m, T, R, z, as)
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
	bN = Fn5976(m, c, e)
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
	bR = Fn6211(m, c, B)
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
	D = 3082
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
	ci = Fn5697(m, E)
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
	cl = Fn5303(m)
	a = m.M
	b = m.StepsLeft
	af = cl
	goto al
am:
	m.StepsLeft = b - 1
	cn = Fn10254(m, D, aa, ae, ab, 0, af)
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
func Fn6202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aG, aH, aI, aJ, aK, d, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var J, h, i, X, k, l, Y, n, o, aU, aV, aW, aX, aY, aZ, a0 int32
	var p, a1, Z, s, t, j, q, a2, aa, K, a3, a4, a5, a6, a7, ab int32
	var a8, a9, u, ac, ba, bb, bc, bd, be, bf, bg, ad, bh, ae, g, af int32
	var bi, bj, bk, ag, bl, bm, L, bn, ah, bo, bp, bq, br, bs, bt, bu int32
	var ai, bv, bw, bx, aj, by, ak, bz, bA, v, bB, bC, al, bD, am, bE int32
	var bF, w, bG, bH, bI, an, bJ, N, ao, bK, ap, aq, bL, ar, as, bM int32
	var at, au, O, x, r, P, c, av, aw, bN, ax, bO, bP, ay, Q, az int32
	var bQ, bR, aA, bS, y, z, bT, R, S, aB, bU, bV, aC, T, aD, A int32
	var U, bW, bX, bY, aE, bZ, aF, V, W, b0, B, C, D, E, F, G int32
	var H, I, b1, b2, b3, b4, b5, b6, e, b7, b8, b9 int32
	f = 0
	aG = m.G1
	if aG == 2 {
		goto f
	}
	J = l0
	h = l1
	i = l2
	X = f
	k = f
	l = f
	Y = f
	n = f
	o = f
g:
	aU = m.G1
	if aU == 2 {
		goto h
	}
	p = f
i:
	a1 = m.G1
	if a1 == 0 {
		goto j
	}
	t = J
	j = X
	q = Y
k:
	a2 = m.G1
	aa = 0
	if base.B2i32(a2 == aa)|base.B2i32(p == aa) != 0 {
		goto l
	}
	ak = t
m:
	bz = m.G1
	if bz == 0 {
		goto n
	}
	v = ak
o:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(p == 1) != 0 {
		goto p
	}
	am = v
q:
	bE = m.G1
	if bE == 0 {
		goto r
	}
	w = am
s:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(p == 2) != 0 {
		goto t
	}
	an = w
u:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	at = an
	au = h
	O = l
	x = q
	r = n
	P = o
w:
	c = at
	av = au
	aw = k
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = m.G1
	if bN == 0 {
		goto y
	}
	y = av
	z = aw
z:
	bT = m.G1
	if bT == 0 {
		goto A
	}
	U = y
B:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(p == 3) != 0 {
		goto C
	}
	aE = U
D:
	bZ = m.G1
	if bZ != 0 {
		goto E
	}
	aF = c - 1
F:
	V = aF
	W = aE
b:
	b0 = m.G1
	if b0 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 36
	aK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = aL
	h = aT
	i = aM
	X = aN
	k = aO
	l = aP
	Y = aQ
	n = aR
	o = aS
	goto g
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = I
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = H
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 36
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
	p = a0
	goto i
j:
	Z = m.G0
	s = Z - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = J
	t = s + 12
	j = s
	q = Z
	goto k
l:
	K = 0
	a3 = m.G1
	if a3 == 2 {
		goto H
	}
	u = t
	ac = K
I:
	ba = m.G1
	if ba == 2 {
		goto J
	}
	ad = K
K:
	bh = m.G1
	if bh == 0 {
		goto L
	}
	g = ac
	af = K
M:
	bi = m.G1
	if bi == 0 {
		goto N
	}
O:
	bk = m.G1
	ag = 0
	if base.B2i32(bk == ag)|base.B2i32(ad == ag) != 0 {
		goto P
	}
	L = g
Q:
	bn = m.G1
	if bn == 0 {
		goto R
	}
S:
	ah = L
T:
	bo = m.G1
	if bo == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	by = m.G1
	if by == 1 {
		B = t
		C = h
		D = k
		E = l
		F = q
		G = n
		H = o
		I = 0
		goto a
	}
	ak = aj
	goto m
H:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 8
	a7 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	u = a8
	ac = a9
	goto I
V:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = u
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = g
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 8
	aj = 0
	goto c
J:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ad = bg
	goto K
L:
	ae = *(*int32)(unsafe.Add(a, uint32(u)))
	g = ae
	af = base.B2i32(ae == 0)
	goto M
N:
	if af != 0 {
		goto d
	}
	if g&3 != 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if bj&31 == 5 {
		ah = g
		goto T
	}
d:
	goto O
P:
	m.StepsLeft = b - 1
	bl = Fn7668(m, g, 5, 25250751, 3377)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto V
	}
	L = bl
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	goto S
U:
	aj = ah
	goto c
n:
	bA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	v = bA
	goto o
p:
	m.StepsLeft = b - 1
	bC = Fn6197(m, v, 25268939)
	a = m.M
	b = m.StepsLeft
	al = 1
	bD = m.G1
	if bD == al {
		B = v
		C = h
		D = k
		E = l
		F = q
		G = n
		H = o
		I = al
		goto a
	}
	am = bC
	goto q
r:
	bF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	w = bF
	goto s
t:
	m.StepsLeft = b - 1
	bH = Fn6198(m, w, h)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		B = w
		C = h
		D = k
		E = l
		F = q
		G = n
		H = o
		I = 2
		goto a
	}
	an = bH
	goto u
v:
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ao = N + 16
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(N)+1)))
	ap = 0
	aq = base.B2i32(bK&32 == ap)
	if aq == ap {
		goto W
	}
	ar = ao
X:
	as = 12
	bM = *(*int32)(unsafe.Add(a, uint32(N+as)))
	at = 0
	au = aq
	O = ar
	x = i + as
	r = bM
	P = i + 20
	goto w
W:
	bL = *(*int32)(unsafe.Add(a, uint32(ao)))
	ar = bL
	goto X
y:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if ax&8192 == 0 {
		goto Y
	}
	if c < int32(uint32(ax)>>15)&127 {
		ay = x
		goto e
	}
Z:
	m.G0 = j + 16
	m.StepsLeft = b
	return 0
e:
	Q = *(*int32)(unsafe.Add(a, uint32(c<<2+ay)))
	az = Q + 16
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1)))
	if bQ&32 != 0 {
		goto aa
	}
	aA = az
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	y = base.B2i32(r != bS)
	z = aA
	goto z
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(x)))
	if bO <= c {
		goto Z
	}
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	ay = bP
	goto e
aa:
	bR = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bR
	goto ab
A:
	if y != 0 {
		V = c
		W = y
		goto b
	}
	if r != 0 {
		goto ac
	}
ad:
	A = 0
ae:
	if A != 0 {
		V = c
		W = A
		goto b
	}
	U = A
	goto B
ac:
	R = O
	S = z
	aB = r
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aC = bU - bV
	if aC != 0 {
		A = aC
		goto ae
	}
	T = 1
	aD = aB - T
	if aD != 0 {
		R = R + T
		S = S + T
		aB = aD
		goto af
	}
	goto ad
C:
	m.StepsLeft = b - 1
	bX = Fn4078(m, i, c)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		B = c
		C = U
		D = z
		E = O
		F = x
		G = r
		H = P
		I = 3
		goto a
	}
	aE = bX
	goto D
E:
	aF = c
	goto F
G:
	c = V + 1
	av = W
	aw = z
	goto x
}
func Fn6334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, an, ao, ap, aq, ar, e, as, at, au, av, aw, ax, ay, f, C int32
	var D, c, W, d, w, az, aA, aB, aC, aD, aE, aF, g, aG, p, aH int32
	var E, F, x, q, aI, X, G, aJ, Y, aK, aL, i, aM, Z, aN, y int32
	var r, z, aO, aP, aa, aQ, A, aR, H, aS, I, aT, ab, ac, aU, aV int32
	var ad, aW, ae, af, s, t, u, aX, aY, aZ, J, K, L, a0, a1, B int32
	var a2, a3, a4, N, O, P, Q, a5, R, a6, a7, a8, a9, ba, ag, bb int32
	var bc, ah, ai, bd, be, bf, bg, bh, bi, bj, aj, bk, bl, S, ak, T int32
	var U, bm, al, bn, bo, bp, bq, br, bs, bt, bu, am, bv, bw, bx, by int32
	var bz, bA, V, bB, bC, bD, j, k, l, n, o, bE, bF, bG, bH, bI int32
	var bJ, h, bK, bL, bM int32
	v = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	f = l0
	C = l1
	D = l2
	c = l3
	W = v
	d = v
	w = v
f:
	az = m.G1
	if az == 2 {
		goto g
	}
	g = v
h:
	aG = m.G1
	if aG != 0 {
		goto i
	}
	p = base.B2i32(c == 0)
j:
	aH = m.G1
	if aH == 0 {
		goto k
	}
	x = p
	q = w
l:
	aI = m.G1
	if x != 0 {
		goto m
	}
	X = 1
n:
	G = 0
	aJ = m.G1
	if base.B2i32(aJ == G)|base.B2i32(g == G) != 0 {
		goto o
	}
	Y = G
p:
	if Y != 0 {
		goto q
	}
r:
	aL = m.G1
	if aL == 0 {
		goto s
	}
	y = x
	r = d
	z = q
t:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	A = y
v:
	aR = m.G1
	if aR == 0 {
		goto w
	}
	s = A
	t = r
	u = z
b:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
y:
	aZ = m.G1
	if aZ == 0 {
		goto z
	}
	J = s
	K = t
	L = u
A:
	a0 = m.G1
	if a0 == 0 {
		goto B
	}
	B = f
C:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
E:
	a4 = m.G1
	if a4 == 0 {
		goto F
	}
	N = B
	O = J
	P = K
	Q = L
G:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
I:
	bz = m.G1
	if bz == 0 {
		goto J
	}
	V = N
K:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
M:
	bD = m.G1
	if bD == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 28
	ar = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = *(*int32)(unsafe.Add(a, uint32(e)+12))
	av = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = as
	C = ay
	D = at
	c = au
	W = av
	d = aw
	w = ax
	goto f
a:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = o
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = n
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 28
	m.StepsLeft = b
	return 0
g:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	g = aF
	goto h
i:
	p = W
	goto j
k:
	if p != 0 {
		s = p
		t = d
		u = w
		goto b
	}
	if c&3 != 0 {
		s = p
		t = d
		u = w
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	F = E & 2048
	if F != 0 {
		s = E
		t = d
		u = F
		goto b
	}
	x = base.B2i32(E&16415 != 16389)
	q = F
	goto l
m:
	X = aI
	goto n
o:
	Y = X
	goto p
q:
	m.StepsLeft = b - 1
	Fn9565(m, c)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		j = f
		k = x
		l = d
		n = q
		o = 0
		goto a
	}
	goto r
s:
	i = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if i == 0 {
		J = i
		K = d
		L = q
		goto A
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aM < 0 {
		N = f
		O = i
		P = d
		Q = q
		goto G
	}
	Z = i + 20
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	y = i
	r = aN
	z = Z
	goto t
u:
	m.StepsLeft = b - 1
	aP = Fn6335(m, f, C, D, y)
	a = m.M
	b = m.StepsLeft
	aa = 1
	aQ = m.G1
	if aQ == aa {
		j = f
		k = y
		l = r
		n = z
		o = aa
		goto a
	}
	A = aP
	goto v
w:
	if A == 2 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(z)))
	if r == H {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, _consts[56]))
	I = *(*int32)(unsafe.Add(a, uint32(aS+20)))
	aT = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if aT == c {
		goto O
	}
	ae = I
	af = H
P:
	*(*int32)(unsafe.Add(a, uint32(ae+8))) = af
c:
	m.StepsLeft = b
	return A
O:
	ab = 12
	ac = I + ab
	aU = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aU + (H - r)
	aV = *(*int32)(unsafe.Add(a, _consts[56]))
	ad = *(*int32)(unsafe.Add(a, uint32(aV+20)))
	aW = *(*int32)(unsafe.Add(a, uint32(ad+ab)))
	ae = ad
	af = aW
	goto P
x:
	m.StepsLeft = b - 1
	Fn5226(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		j = f
		k = s
		l = t
		n = u
		o = 2
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a1 = *(*int32)(unsafe.Add(a, _consts[54]))
	B = a1
	goto C
D:
	m.StepsLeft = b - 1
	Fn5082(m, B, 25238427, 0)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		j = B
		k = J
		l = K
		n = L
		o = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	R = 0
	a6 = m.G1
	if a6 == 2 {
		goto Q
	}
	ah = R
	ai = R
R:
	bd = m.G1
	if bd == 2 {
		goto S
	}
	aj = R
T:
	bk = m.G1
	if bk == 0 {
		goto U
	}
	T = ah
	U = ai
V:
	bm = m.G1
	al = 0
	if base.B2i32(bm == al)|base.B2i32(aj == al) != 0 {
		goto W
	}
X:
	bo = m.G1
	if bo == 0 {
		goto Y
	}
d:
	by = m.G1
	if by == 1 {
		j = N
		k = O
		l = P
		n = Q
		o = 4
		goto a
	}
	goto I
Q:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 8
	ba = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(ag)))
	bc = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = bc
	ai = bb
	goto R
Z:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(am))) = U
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = T
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 8
	goto d
S:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	aj = bj
	goto T
U:
	bl = m.G0
	S = bl - 16
	m.G0 = S
	m.StepsLeft = b - 1
	ak = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ak
	T = ak
	U = S
	goto V
W:
	m.StepsLeft = b - 1
	Fn10193(m, T)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto Z
	}
	goto X
Y:
	m.G0 = U + 16
	goto d
J:
	bA = *(*int32)(unsafe.Add(a, _consts[54]))
	V = bA
	goto K
L:
	m.StepsLeft = b - 1
	Fn5082(m, V, 27754496, 0)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = V
		k = O
		l = P
		n = Q
		o = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, aP, aQ, aR, aS, aT, f, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var k, j, l, af, ag, ah, ai, R, S, a3, a4, a5, a6, a7, a8, a9 int32
	var r, ba, bb, aj, b, bc, ak, T, bd, be, U, s, x, V, bf, bg int32
	var bh, bi, n, o, p, bj, al, am, bk, bl, bm, bn, bo, t, bp, bq int32
	var br, bs, bt, W, X, y, u, an, bu, bv, bw, bx, by, bz, bA, Y int32
	var bB, bC, ao, d, bD, ap, bE, bF, z, bG, bH, bI, aq, bJ, ar, bK int32
	var as, at, bL, bM, bN, bO, bP, bQ, v, bR, bS, bT, au, bU, e, bV int32
	var av, aw, Z, bW, bX, bY, bZ, b0, b1, b2, b3, A, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, ax, ay, cc, cd, az, ce, cf, cg, ch, ci, cj, aA int32
	var ck, cl, cm, cn, co, aB, aC, cp, aa, cq, g, B, C, D, E, cr int32
	var aD, aE, cs, ct, aF, F, G, cu, aG, cv, aH, cw, cx, cy, cz, cA int32
	var ab, cB, cC, cD, H, ac, aI, cE, cF, cG, cH, cI, cJ, cK, aJ, cL int32
	var cM, aK, q, cN, aL, aM, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX int32
	var ad, cY, cZ, c0, c1, c2, c3, ae, c4, c5, c6, aN, w, c7, I, J int32
	var K, L, N, O, P, Q, c8, c9, da, db, dc, dd, h, de, df, dg int32
	var aO, dh int64
	i = 0
	aP = m.G1
	if aP == 2 {
		goto h
	}
	k = l0
	j = l1
	l = l2
	af = i
	ag = i
	ah = i
	ai = i
	R = i
	S = i
i:
	a3 = m.G1
	if a3 == 2 {
		goto j
	}
	r = i
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	b = af
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	s = ag
	x = ah
	V = ai
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	n = x
	o = R
	p = S
q:
	bj = m.G1
	al = 0
	if base.B2i32(bj == al)|base.B2i32(r == al) != 0 {
		goto r
	}
	e = s
s:
	bV = m.G1
	if bV == 0 {
		goto t
	}
	Z = k
u:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(r == 1) != 0 {
		goto v
	}
	aa = Z
w:
	cq = m.G1
	if cq == 0 {
		w = aa
		goto a
	}
	g = aa
	B = e
	C = n
	D = o
	E = p
c:
	cr = m.G1
	if cr == 0 {
		goto x
	}
	F = j
	G = l
y:
	cu = m.G1
	if F != 0 {
		goto z
	}
	aG = 1
A:
	if aG != 0 {
		goto B
	}
C:
	c3 = m.G1
	if c3 != 0 {
		goto D
	}
	ae = b + 20
E:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(r == 3) != 0 {
		goto F
	}
	aN = g
G:
	w = aN
a:
	c7 = m.G1
	if c7 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 36
	aT = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	k = aU
	j = a2
	l = aV
	af = aW
	ag = aX
	ah = aY
	ai = aZ
	R = a0
	S = a1
	goto i
b:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = Q
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = P
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 36
	m.StepsLeft = c
	return 0
j:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	r = a9
	goto k
l:
	bb = m.G0
	aj = bb - 48
	m.G0 = aj
	b = aj
	goto m
n:
	if l == 0 {
		goto I
	}
	ak = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	T = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	bd = *(*int32)(unsafe.Add(a, uint32(T+248)))
	if bd == 0 {
		goto J
	}
	U = 2
K:
	s = U
	x = base.B2i32(U == 2)
	V = T
	goto o
I:
	w = 0
	goto a
J:
	be = *(*int32)(unsafe.Add(a, uint32(T+244)))
	U = be
	goto K
p:
	if x != 0 {
		g = k
		B = s
		C = x
		D = R
		E = S
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	bh = *(*int32)(unsafe.Add(a, uint32(j+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	n = bi
	o = bg
	p = bh
	goto q
r:
	am = 0
	bk = m.G1
	if bk == 2 {
		goto L
	}
	W = s
	X = n
	y = o
	u = p
	an = am
M:
	bu = m.G1
	if bu == 2 {
		goto N
	}
	Y = am
O:
	bB = m.G1
	if bB == 0 {
		goto P
	}
	d = an
Q:
	bD = m.G1
	ap = 0
	if base.B2i32(bD == ap)|base.B2i32(Y == ap) != 0 {
		goto R
	}
	z = y
S:
	bG = m.G1
	if bG == 0 {
		goto T
	}
U:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(Y == 1) != 0 {
		goto V
	}
	ar = u
W:
	bK = m.G1
	if bK == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bU = m.G1
	if bU == 1 {
		I = k
		J = j
		K = l
		L = s
		N = n
		O = o
		P = p
		Q = 0
		goto b
	}
	e = au
	goto s
L:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 20
	bo = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(t)))
	bq = *(*int32)(unsafe.Add(a, uint32(t)+8))
	br = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	W = bp
	X = bt
	y = bq
	u = br
	an = bs
	goto M
e:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = at
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	au = 0
	goto d
N:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	Y = bA
	goto O
P:
	bC = m.G0
	ao = bC - 32
	m.G0 = ao
	d = ao
	goto Q
R:
	m.StepsLeft = c - 1
	bE = Fn6638(m, y, u, 128)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		as = y
		at = 0
		goto e
	}
	z = bE
	goto S
T:
	aO = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = u
	goto U
V:
	m.StepsLeft = c - 1
	bI = Fn5300(m, 4352, d, 4351, z)
	a = m.M
	c = m.StepsLeft
	aq = 1
	bJ = m.G1
	if bJ == aq {
		as = z
		at = aq
		goto e
	}
	ar = bI
	goto W
X:
	m.G0 = d + 32
	au = ar
	goto d
t:
	if e == 10 {
		g = k
		B = e
		C = n
		D = o
		E = p
		goto c
	}
	av = 0
	aw = base.B2i32(e&1 == av)
	if aw != av {
		Z = aw
		goto u
	}
	if !(e < 0) {
		w = int32(uint32(e) >> 1)
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = 0 - e>>1
	w = -1
	goto a
v:
	bX = m.G1
	if bX == 2 {
		goto Y
	}
	A = e
Z:
	b4 = m.G1
	b5 = m.G1
	if b5 == 2 {
		goto aa
	}
	ax = 0
ab:
	if base.B2i32(b4 == 0)|base.B2i32(ax == 0) != 0 {
		goto ac
	}
	az = A
ad:
	ce = m.G1
	if ce == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = 1
	cp = m.G1
	if cp == aC {
		I = Z
		J = j
		K = l
		L = e
		N = n
		O = o
		P = p
		Q = aC
		goto b
	}
	aa = aB
	goto w
Y:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	A = b3
	goto Z
af:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ay
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + aA
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = A
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + aA
	aB = 0
	goto f
aa:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 4
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	ax = cb
	goto ab
ac:
	ay = 0
	m.StepsLeft = c - 1
	cc = Fn7479(m, A, ay)
	a = m.M
	c = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto af
	}
	az = cc
	goto ad
ae:
	aB = az
	goto f
x:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	aE = 8
	cs = *(*int32)(unsafe.Add(a, uint32(V+aE)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	ct = *(*int32)(unsafe.Add(a, uint32(g+aE)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ct
	aF = *(*int32)(unsafe.Add(a, uint32(g+128)))
	F = base.B2i32(aF == 2)
	G = aF
	goto y
z:
	aG = cu
	goto A
B:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(r == 2) != 0 {
		goto ag
	}
ah:
	c2 = m.G1
	if c2 == 0 {
		goto ai
	}
aj:
	goto C
ag:
	aH = 0
	cw = m.G1
	if cw == 2 {
		goto ak
	}
	H = b
	ac = G
	aI = aH
al:
	cE = m.G1
	if cE == 2 {
		goto am
	}
	aJ = aH
an:
	cL = m.G1
	if cL == 0 {
		goto ao
	}
	q = aI
ap:
	cN = m.G1
	aL = 0
	if base.B2i32(cN == aL)|base.B2i32(aJ == aL) != 0 {
		goto aq
	}
ar:
	cP = m.G1
	if cP == 0 {
		goto as
	}
g:
	c1 = m.G1
	if c1 == 1 {
		I = g
		J = F
		K = G
		L = B
		N = C
		O = D
		P = E
		Q = 2
		goto b
	}
	goto ah
ak:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 12
	cA = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(ab)))
	cC = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	H = cB
	ac = cC
	aI = cD
	goto al
at:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = H
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = q
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	goto g
am:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aJ = cK
	goto an
ao:
	cM = m.G0
	aK = cM - 16
	m.G0 = aK
	q = aK
	goto ap
aq:
	aM = 1
	m.StepsLeft = c - 1
	Fn10383(m, q, ac, aM)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == aM {
		goto at
	}
	goto ar
as:
	cQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	dh = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(H))) = dh
	cR = base.I32_div_s(cQ, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = base.I64_extend_i32_s(cR)
	m.G0 = q + 16
	goto g
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b
	goto aj
D:
	ae = F
	goto E
F:
	m.StepsLeft = c - 1
	c5 = Fn10209(m, g, 3327, ae, 2)
	a = m.M
	c = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		I = g
		J = ae
		K = G
		L = B
		N = C
		O = D
		P = E
		Q = 3
		goto b
	}
	aN = c5
	goto G
H:
	m.G0 = b + 48
	m.StepsLeft = c
	return w
}
func Fn6647(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, az, aA, aB, aC, aD, j, aE, aF, aG, aH, aI, aJ, c, ag, x int32
	var ah, y, z, aK, aL, aM, aN, aO, aP, aQ, f, aR, aS, ai, k, d int32
	var aT, aU, aj, ak, T, E, g, aV, A, al, U, V, W, aW, am, aX int32
	var aY, an, X, aZ, ao, ap, a0, aq, e, Y, a1, a2, ar, a3, h, a4 int32
	var F, l, a5, a6, a7, Z, a8, B, a9, aa, as, ab, ba, at, n, o int32
	var G, p, bb, au, bc, bd, C, be, bf, bg, av, bh, bi, bj, bk, bl int32
	var H, bm, bn, bo, bp, ac, ad, I, aw, bq, br, bs, bt, bu, bv, bw int32
	var ax, bx, by, ae, af, bz, ay, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var J, bJ, bK, bL, bM, K, L, N, O, bN, D, P, Q, R, S, bO int32
	var bP, bQ, q, r, s, t, u, v, bR, bS, bT, bU, bV, bW, w, bX int32
	var bY, bZ int32
	_ = bA
	i = 0
	az = m.G1
	if az == 2 {
		goto e
	}
	c = l0
	ag = i
	x = i
	ah = i
	y = i
	z = i
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	f = i
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	k = ag
	d = ah
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	T = k
	E = x
	g = y
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	V = T
	W = z
n:
	aW = m.G1
	am = 0
	if base.B2i32(aW == am)|base.B2i32(f == am) != 0 {
		goto o
	}
p:
	aY = m.G1
	if aY == 0 {
		goto q
	}
	an = V
	X = W
r:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
	e = an
	Y = E
t:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	h = c
v:
	a4 = m.G1
	if a4 == 0 {
		goto w
	}
	F = Y
	l = X
x:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	Z = F
z:
	a8 = m.G1
	if a8 != 0 {
		goto A
	}
	B = base.B2i32(Z == 0)
B:
	a9 = m.G1
	if a9 == 0 {
		goto C
	}
	n = e
	o = B
	G = g
	p = l
D:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	C = G
F:
	be = m.G1
	if be == 0 {
		goto G
	}
H:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 4) != 0 {
		goto I
	}
J:
	K = n
	L = o
	N = C
	O = p
b:
	bN = m.G1
	if bN == 0 {
		goto K
	}
	D = h
	P = K
	Q = L
	R = N
	S = O
c:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	bQ = m.G1
	if bQ == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 24
	aD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	aF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = aE
	ag = aJ
	x = aI
	ah = aF
	y = aG
	z = aH
	goto f
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = v
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(w))) = q
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = u
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 24
	m.StepsLeft = b
	return 0
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	f = aQ
	goto h
i:
	aS = m.G0
	ai = aS - 16
	m.G0 = ai
	k = base.B2i32(c == 0)
	d = ai
	goto j
k:
	if k != 0 {
		D = c
		P = k
		Q = x
		R = y
		S = z
		goto c
	}
	if c&3 != 0 {
		D = c
		P = k
		Q = x
		R = y
		S = z
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if aU&31 != 12 {
		D = c
		P = k
		Q = x
		R = y
		S = z
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ak = aj & -2
	T = ak
	E = ak
	g = aj
	goto l
m:
	A = T
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = base.B2i32(A == 27754720)
	if A == 27754720 {
		an = A
		X = al
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if U != 0 {
		A = U
		goto O
	}
	V = U
	W = al
	goto n
o:
	m.StepsLeft = b - 1
	Fn5122(m, E, 27754720)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		q = c
		r = V
		s = E
		t = g
		u = W
		v = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ao = c + 20
	ap = g & 1
	if ap != 0 {
		goto P
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = a0
Q:
	e = aq
	Y = ap
	goto t
P:
	aq = ao
	goto Q
u:
	m.StepsLeft = b - 1
	a2 = Fn6646(m, c)
	a = m.M
	b = m.StepsLeft
	ar = 1
	a3 = m.G1
	if a3 == ar {
		q = c
		r = e
		s = Y
		t = g
		u = X
		v = ar
		goto a
	}
	h = a2
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	F = d + 12
	l = d + 8
	goto x
y:
	m.StepsLeft = b - 1
	a6 = Fn6643(m, e, F, l)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		q = h
		r = e
		s = F
		t = g
		u = l
		v = 2
		goto a
	}
	Z = a6
	goto z
A:
	B = Z
	goto B
C:
	if B != 0 {
		K = e
		L = B
		N = g
		O = l
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aa == 0 {
		K = e
		L = B
		N = aa
		O = l
		goto b
	}
	as = e + 4
	ab = *(*int32)(unsafe.Add(a, uint32(as)))
	ba = base.B2i32(uint32(ab) < 257)
	if uint32(ab) < 257 {
		goto R
	}
	at = 256
S:
	n = ba
	o = as
	G = aa
	p = at
	goto D
R:
	at = ab
	goto S
E:
	au = 0
	m.StepsLeft = b - 1
	bc = Fn6648(m, h, 16, G, p, au, au)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		q = h
		r = n
		s = o
		t = G
		u = p
		v = 3
		goto a
	}
	C = bc
	goto F
G:
	if n != 0 {
		K = n
		L = o
		N = C
		O = p
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d))) = bf - 256
	goto H
I:
	av = 0
	bh = m.G1
	if bh == 2 {
		goto T
	}
	ac = C
	ad = 25359451
	I = d
	aw = av
U:
	bq = m.G1
	if bq == 2 {
		goto V
	}
	ax = av
W:
	bx = m.G1
	if bx == 0 {
		goto X
	}
	af = aw
Y:
	bz = m.G1
	ay = 0
	if base.B2i32(bz == ay)|base.B2i32(ax == ay) != 0 {
		goto Z
	}
aa:
	bC = m.G1
	if bC == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bM = m.G1
	if bM == 1 {
		q = h
		r = n
		s = o
		t = C
		u = p
		v = 4
		goto a
	}
	goto J
T:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 16
	bl = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	bn = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ac = bm
	ad = bn
	I = bo
	aw = bp
	goto U
ac:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ac
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = af
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 16
	goto d
V:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ax = bw
	goto W
X:
	by = m.G0
	ae = by - 16
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = I
	af = ae
	goto Y
Z:
	m.StepsLeft = b - 1
	bA = Fn9405(m, ac, ad, I)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto ac
	}
	goto aa
ab:
	m.G0 = af + 16
	goto d
K:
	m.G0 = d + 16
	m.StepsLeft = b
	return h
L:
	m.StepsLeft = b - 1
	Fn5123(m, D, 25219020)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		q = D
		r = P
		s = Q
		t = R
		u = S
		v = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6935(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aO, aP, aQ, aR, aS, d, aT, aU, aV, aW, aX, aY, aZ, a0, a1 int32
	var c, r, e, o, ao, ap, z, aq, U, a2, a3, a4, a5, a6, a7, a8 int32
	var s, a9, ba, ar, bb, as, bc, bd, A, t, u, be, at, bf, B, k int32
	var bg, au, V, bh, bi, v, bj, W, av, bk, bl, p, C, i, D, bm int32
	var X, bn, bo, q, bp, Y, bq, br, E, F, Z, bs, aw, bt, bu, w int32
	var bv, ax, aa, ay, az, aA, aB, ab, aC, aD, bw, ac, bx, l, by, bz int32
	var bA, bB, bC, f, bD, bE, bF, bG, bH, bI, bJ, bK, bL, x, G, ad int32
	var y, aE, aF, aG, aH, aI, bM, bN, bO, bP, bQ, bR, bS, H, bT, bU int32
	var ae, aJ, bV, af, bW, aK, ag, ah, I, ai, aj, bX, aL, aM, bY, bZ int32
	var j, b0, b1, J, b2, b3, aN, b4, b5, b6, b7, b8, b9, ca, ak, al int32
	var am, cb, cc, cd, ce, cf, cg, g, ch, ci, cj, ck, an, cl, K, L int32
	var N, O, P, Q, R, S, T, cm, cn, co, cp, cq, cr, h, cs, ct int32
	var cu int32
	n = 0
	aO = m.G1
	if aO == 2 {
		goto g
	}
	c = l0
	r = l1
	e = l2
	o = l3
	ao = n
	ap = n
	z = n
	aq = n
	U = n
h:
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	s = n
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	A = ao
	t = ap
	u = aq
l:
	be = m.G1
	if be == 0 {
		goto m
	}
	B = A
	k = U
n:
	bg = m.G1
	au = 0
	if base.B2i32(bg == au)|base.B2i32(s == au) != 0 {
		goto o
	}
	v = B
p:
	bj = m.G1
	if bj == 0 {
		goto q
	}
	p = r
	C = v
	i = t
	D = z
r:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(s == 1) != 0 {
		goto s
	}
	q = C
t:
	bp = m.G1
	if bp == 0 {
		goto u
	}
	E = e
	F = o
	Z = D
v:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(s == 2) != 0 {
		goto w
	}
	w = c
x:
	bv = m.G1
	if bv == 0 {
		goto y
	}
	aa = w
	ay = p
	az = E
	aA = F
	aB = q
	ab = i
	aC = Z
	aD = k
z:
	bw = m.G1
	if bw != 0 {
		goto A
	}
	ac = 0
B:
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(s == 3) != 0 {
		goto C
	}
D:
	an = ac
e:
	cl = m.G1
	if cl == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 36
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aT
	r = a1
	e = aU
	o = aV
	ao = aW
	ap = aX
	z = aY
	aq = aZ
	U = a0
	goto h
a:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = T
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = S
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 36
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
	s = a8
	goto j
k:
	ba = m.G0
	ar = ba - 16
	m.G0 = ar
	bb = *(*int32)(unsafe.Add(a, uint32(e)))
	as = 4
	bc = *(*int32)(unsafe.Add(a, uint32(c+as)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc+84))))
	A = base.B2i32(bd&31 != as)
	t = bb >> 15
	u = ar
	goto l
m:
	if A != 0 {
		aa = c
		ay = r
		az = e
		aA = o
		aB = A
		ab = t
		aC = z
		aD = U
		goto z
	}
	at = e + 20
	bf = *(*int32)(unsafe.Add(a, uint32(at)))
	B = bf
	k = at
	goto n
o:
	V = 0
	m.StepsLeft = b - 1
	bh = Fn6779(m, c, t, B, 14, V, V)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		K = c
		L = r
		N = e
		O = o
		P = B
		Q = t
		R = z
		S = k
		T = V
		goto a
	}
	v = bh
	goto p
q:
	W = r + 12
	av = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(v+8))) = av
	*(*int32)(unsafe.Add(a, uint32(W))) = v
	*(*int32)(unsafe.Add(a, uint32(av+4))) = v
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(u))) = 9
	p = 1
	C = bk
	i = W
	D = bl >> 15
	goto r
s:
	X = 1
	m.StepsLeft = b - 1
	bn = Fn6782(m, c, D, C, 81, X, u)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == X {
		K = c
		L = p
		N = e
		O = o
		P = C
		Q = i
		R = D
		S = k
		T = X
		goto a
	}
	q = bn
	goto t
u:
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(q+8))) = Y
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	*(*int32)(unsafe.Add(a, uint32(Y+4))) = q
	if o == 0 {
		an = p
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	E = br >> 15
	F = bq
	Z = Y
	goto v
w:
	aw = 0
	m.StepsLeft = b - 1
	bt = Fn6779(m, c, E, F, 9, aw, aw)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		K = c
		L = p
		N = E
		O = F
		P = q
		Q = i
		R = Z
		S = k
		T = 2
		goto a
	}
	w = bt
	goto x
y:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(w+8))) = ax
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	*(*int32)(unsafe.Add(a, uint32(ax+4))) = w
	an = p
	goto e
A:
	ac = ay
	goto B
C:
	l = 0
	by = m.G1
	if by == 2 {
		goto F
	}
	x = aa
	G = ab
	ad = 25167105
	y = l
	aE = l
	aF = l
	aG = l
	aH = l
	aI = l
G:
	bM = m.G1
	if bM == 2 {
		goto H
	}
	H = l
I:
	bT = m.G1
	if bT == 0 {
		goto J
	}
	ag = aE
	ah = aF
	I = aG
	ai = aH
	aj = aI
K:
	bX = m.G1
	aL = 0
	if base.B2i32(bX == aL)|base.B2i32(H == aL) != 0 {
		goto L
	}
	j = y
M:
	b0 = m.G1
	if b0 == 0 {
		goto N
	}
	J = G
O:
	b2 = m.G1
	if b2 == 0 {
		goto P
	}
Q:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(H == 1) != 0 {
		goto R
	}
b:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(H == 2) != 0 {
		goto S
	}
T:
	b7 = m.G1
	if b7 == 0 {
		goto c
	}
U:
	b8 = m.G1
	if b8 == 0 {
		goto V
	}
c:
	ca = m.G1
	if ca == 0 {
		goto W
	}
f:
	ck = m.G1
	if ck == 1 {
		K = aa
		L = ac
		N = az
		O = aA
		P = aB
		Q = ab
		R = aC
		S = aD
		T = 3
		goto a
	}
	goto D
F:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 36
	bC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bI = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = bD
	G = bL
	ad = bE
	y = bF
	aE = bG
	aF = bH
	aG = bI
	aH = bJ
	aI = bK
	goto G
d:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = am
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aj
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 36
	goto f
H:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	H = bS
	goto I
J:
	bU = m.G0
	ae = bU - 16
	m.G0 = ae
	aJ = x + 8
	bV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	af = *(*int32)(unsafe.Add(a, uint32(bV)))
	m.StepsLeft = b - 1
	bW = Fn7155(m, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = y
	if af != 6 {
		goto X
	}
	aK = 0
Y:
	ag = af
	ah = ae
	I = aJ
	ai = aK
	aj = bW
	goto K
X:
	aK = af
	goto Y
L:
	aM = 0
	m.StepsLeft = b - 1
	bY = Fn5081(m, ai, aj, G, -1, aM, ad, y)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		ak = G
		al = y
		am = aM
		goto d
	}
	j = bY
	goto M
N:
	switch ag {
	case 0:
		goto U
	default:
		goto c
	case 2:
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = j
	J = base.B2i32(j == 0)
	goto O
P:
	if J != 0 {
		goto b
	}
	if j&3 != 0 {
		goto b
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5652(m, x, j)
	a = m.M
	b = m.StepsLeft
	aN = 1
	b4 = m.G1
	if b4 == aN {
		ak = J
		al = j
		am = aN
		goto d
	}
	goto b
S:
	m.StepsLeft = b - 1
	Fn5314(m, j)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		ak = J
		al = j
		am = 2
		goto d
	}
	goto T
V:
	b9 = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = 6
	goto c
W:
	m.G0 = ah + 16
	goto f
E:
	m.G0 = u + 16
	m.StepsLeft = b
	return an
}
func Fn7138(m *base.Module, l0 int32) int32 {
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
	aT = *(*int32)(unsafe.Add(a, _consts[57]))
	aU = *(*int32)(unsafe.Add(a, _consts[58]))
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
	aX = Fn9994(m, 25258923, 9)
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
	*(*int32)(unsafe.Add(a, _consts[57])) = N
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
	ai = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ai
	R = ai
	S = Q
	goto Z
aa:
	ak = 0
	m.StepsLeft = b - 1
	bk = Fn10895(m, R, P, B, ak)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[58]))
	E = bQ
	goto aj
ak:
	m.StepsLeft = b - 1
	bS = Fn5658(m, E, 4, 27760932)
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
	Fn5652(m, c, e)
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
	Fn10608(m, c)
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
	b6 = Fn8365(m, c)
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
	ck = *(*int32)(unsafe.Add(a, _consts[58]))
	cl = *(*int32)(unsafe.Add(a, _consts[59]))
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
	co = Fn9994(m, 25258923, 9)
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
	*(*int32)(unsafe.Add(a, _consts[59])) = Y
	goto aE
H:
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	goto I
J:
	aw = 1
	m.StepsLeft = b - 1
	ct = Fn10882(m, y, K, aw, t)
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
	cx = *(*int32)(unsafe.Add(a, _consts[58]))
	if cw != cx {
		L = f
		goto e
	}
	ay = i
	goto M
i:
	switch d {
	case 0:
		i = 28510452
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
	ax = 28511964
aI:
	i = ax
	goto d
aG:
	i = 28510448
	goto d
aF:
	i = 28510444
	goto d
aH:
	ax = 28510380
	goto aI
N:
	m.StepsLeft = b - 1
	cz = Fn7149(m, d)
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
func Fn7298(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aK, aL, aM, aN, aO, g, aP, aQ, aR, aS, aT, aU, l, u, aa int32
	var ab, ac, ad, aV, aW, aX, aY, aZ, a0, a1, n, a2, a3, e, ae, a4 int32
	var o, h, d, f, a5, af, ag, a6, a7, a8, a9, ba, v, bb, bc, bd int32
	var be, c, w, p, N, bf, bg, bh, bi, bj, bk, bl, ah, bm, bn, O int32
	var bo, ai, P, bp, aj, bq, br, Q, bs, bt, bu, bv, bw, bx, by, bz int32
	var x, bA, bB, bC, ak, bD, R, bE, y, bF, bG, al, bH, z, bI, S int32
	var bJ, am, A, q, bK, an, ao, ap, r, B, aq, C, bL, D, bM, bN int32
	var bO, T, bP, U, ar, as, V, at, au, av, W, bQ, aw, s, ax, ay int32
	var bR, az, aA, aB, t, E, aC, F, bS, G, bT, bU, bV, aD, bW, aE int32
	var aF, X, aG, Y, bX, aH, aI, bY, aJ, i, bZ, b0, b1, H, I, J int32
	var K, L, b2, b3, b4, b5, b6, b7, j, b8, b9, ca int32
	var Z int64
	k = 0
	aK = m.G1
	if aK == 2 {
		goto e
	}
	l = l0
	u = l1
	aa = k
	ab = k
	ac = k
	ad = k
f:
	aV = m.G1
	if aV == 2 {
		goto g
	}
	n = k
h:
	a2 = m.G1
	if a2 == 0 {
		goto i
	}
	o = aa
	h = ab
	d = ac
	f = ad
j:
	a5 = m.G1
	af = 0
	if base.B2i32(a5 == af)|base.B2i32(n == af) != 0 {
		goto k
	}
	R = u
l:
	bE = m.G1
	if bE == 0 {
		goto m
	}
	y = R
n:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(n == 1) != 0 {
		goto o
	}
	z = y
p:
	bI = m.G1
	if bI != 0 {
		goto q
	}
	S = base.B2i32(z == 0)
r:
	bJ = m.G1
	if bJ == 0 {
		goto s
	}
	A = z
	q = S
t:
	bK = m.G1
	if bK == 0 {
		goto u
	}
	ao = A
	ap = f
v:
	r = ao
	B = q
	aq = h
	C = ap
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = m.G1
	if bL != 0 {
		goto x
	}
	D = d + 4
y:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(n == 2) != 0 {
		goto z
	}
	T = D
A:
	bP = m.G1
	if bP == 0 {
		goto B
	}
	at = r
	au = B
	av = T
	W = C
C:
	bQ = m.G1
	if bQ == 0 {
		i = W
		goto a
	}
	aw = at
	s = au
	ax = av
	ay = W
D:
	bR = m.G1
	if bR == 0 {
		goto E
	}
	aA = aw
	aB = ay
F:
	t = aA
	E = s
	aC = ax
	F = aB
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = m.G1
	if bS != 0 {
		goto H
	}
	G = d + 4
I:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(n == 3) != 0 {
		goto J
	}
	aD = G
K:
	bW = m.G1
	if bW == 0 {
		goto L
	}
	aG = E
	Y = F
M:
	bX = m.G1
	if bX == 0 {
		i = Y
		goto a
	}
	aH = aG
	aI = Y
N:
	bY = m.G1
	if bY != 0 {
		goto O
	}
	aJ = aH - 5
P:
	i = aJ
a:
	bZ = m.G1
	if bZ == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 24
	aO = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = aP
	u = aU
	aa = aQ
	ab = aR
	ac = aS
	ad = aT
	goto f
b:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = L
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 24
	m.StepsLeft = b
	return 0
g:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	n = a1
	goto h
i:
	a3 = m.G0
	e = a3 - 160
	m.G0 = e
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(e)+152)) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(e)+136)) = Z
	ae = 0
	base.MemoryFill(m, e+8, ae, int32(128))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	o = e + 136
	h = a4
	d = e
	f = ae
	goto j
k:
	ag = 0
	a6 = m.G1
	if a6 == 2 {
		goto R
	}
	c = o
	w = h
	p = u
	N = ag
S:
	bf = m.G1
	if bf == 2 {
		goto T
	}
	ah = ag
U:
	bm = m.G1
	if bm == 0 {
		goto V
	}
	O = N
W:
	bo = m.G1
	if bo == 0 {
		goto X
	}
	P = w
Y:
	bp = m.G1
	aj = 0
	if base.B2i32(bp == aj)|base.B2i32(ah == aj) != 0 {
		goto Z
	}
aa:
	br = m.G1
	if br == 0 {
		goto ab
	}
	Q = P
c:
	bs = m.G1
	if bs == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bD = m.G1
	if bD == 1 {
		H = u
		I = o
		J = h
		K = f
		L = 0
		goto b
	}
	R = ak
	goto l
R:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 16
	ba = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	bc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+8))
	be = *(*int32)(unsafe.Add(a, uint32(v)+12))
	c = bb
	w = bc
	p = bd
	N = be
	goto S
ad:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = O
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	ak = 0
	goto d
T:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ah = bl
	goto U
V:
	m.StepsLeft = b - 1
	bn = Fn4603(m, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c))) = -1073733627
	O = bn
	goto W
X:
	if w != 0 {
		Q = w
		goto c
	}
	ai = 25404512
	if p == 0 {
		Q = ai
		goto c
	}
	P = ai
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn5118(m, 25299248, 755, 25209483, 25342695)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto ad
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c))) = O<<22 | -1073733627
	bt = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = p
	*(*int32)(unsafe.Add(a, uint32(c+16))) = Q
	*(*int32)(unsafe.Add(a, uint32(c+12))) = p
	*(*int32)(unsafe.Add(a, uint32(c+4))) = bt
	ak = c
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	y = d + 4
	goto n
o:
	m.StepsLeft = b - 1
	bG = Fn7299(m, y)
	a = m.M
	b = m.StepsLeft
	al = 1
	bH = m.G1
	if bH == al {
		H = y
		I = o
		J = h
		K = f
		L = al
		goto b
	}
	z = bG
	goto p
q:
	S = o
	goto r
s:
	if S != 0 {
		i = f
		goto a
	}
	am = base.I32_extend8_s(z)
	A = base.B2i32(am <= 0)
	q = am
	goto t
u:
	if A != 0 {
		aw = A
		s = q
		ax = h
		ay = f
		goto D
	}
	if 4 < uint32(q) {
		aH = q
		aI = f
		goto N
	}
	an = 0
	ao = an
	ap = an
	goto v
x:
	D = aq
	goto y
z:
	m.StepsLeft = b - 1
	bN = Fn7299(m, D)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		H = r
		I = B
		J = D
		K = C
		L = 2
		goto b
	}
	T = bN
	goto A
B:
	U = T << (uint(r) % 32)
	ar = int32(int64(C) | int64(U))
	as = r + 8
	V = B - 1
	if V != 0 {
		r = as
		B = V
		aq = U
		C = ar
		goto w
	}
	at = as
	au = V
	av = U
	W = ar
	goto C
E:
	if s <= -5 {
		goto ae
	}
	az = -1
	if 0 <= s {
		i = az
		goto a
	}
	aA = 0
	aB = az
	goto F
ae:
	i = s + 5
	goto a
H:
	G = aC
	goto I
J:
	m.StepsLeft = b - 1
	bU = Fn7299(m, G)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		H = t
		I = E
		J = G
		K = F
		L = 3
		goto b
	}
	aD = bU
	goto K
L:
	aE = aD << (uint(t) % 32)
	aF = int32(int64(aE) | int64(int32(int64(int32(255)<<(uint(t)%32))^int64(int32(-1)))&F))
	X = E + 1
	if X != 0 {
		t = t + 8
		E = X
		aC = aE
		F = aF
		goto G
	}
	aG = X
	Y = aF
	goto M
O:
	aJ = aI
	goto P
Q:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(l))) = b0 + b1
	m.G0 = d + 160
	m.StepsLeft = b
	return i
}
func Fn7392(m *base.Module, l0 int32, l1 int32) int32 {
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
	an = aI
	i = aQ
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
	h = aJ
	n = U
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
	an = er
	i = bV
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
	h = float64(0)
	n = i
	goto c
T:
	u = aS
	f = c
	h = float64(0)
	n = i
	goto c
U:
	u = ar
	f = c
	h = float64(0)
	n = i
	goto c
s:
	aU = 1
	aV = 0
	m.StepsLeft = b - 1
	b7 = Fn4250(m, c, aU, aV)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == aU {
		v = as
		w = c
		D = an
		x = i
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
	h = float64(0)
	n = i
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
		D = an
		x = R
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
	cr = *(*int32)(unsafe.Add(a, _consts[16]))
	T = cr
	goto aa
ab:
	at = 1
	m.StepsLeft = b - 1
	ct = Fn4220(m, T, at, at)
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
		D = aJ
		x = U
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
	c4 = Fn4321(m, l, bh, e)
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
	c7 = Fn4239(m, aa)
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
	db = Fn7673(m, e)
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
	dg = Fn4314(m, ab, ad, ae, ac)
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
	dj = Fn4239(m, af)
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
	eu = Fn7693(m, f)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		v = u
		w = f
		D = h
		x = n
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
		D = h
		x = n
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
	m.StepsLeft = b - 1
	bw = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bw
	dS = *(*int32)(unsafe.Add(a, _consts[60]))
	ak = bw
	al = dS
	aE = aD
	goto aX
aY:
	m.StepsLeft = b - 1
	dU = Fn5647(m, ak, al, 4, 20)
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
	Fn10608(m, g)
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
	ee = *(*int32)(unsafe.Add(a, _consts[61]))
	aH = ee
	goto O
P:
	m.StepsLeft = b - 1
	Fn5082(m, aH, 25341588, 0)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		v = aH
		w = f
		D = h
		x = n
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
func Fn7483(m *base.Module, l0 int32, l1 int32) {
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
	v = S
	I = C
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
		v = W
		I = J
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
	ao = *(*int32)(unsafe.Add(a, _consts[35]))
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
	Fn5082(m, h, 25218314, L)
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
	at = *(*int32)(unsafe.Add(a, _consts[35]))
	i = at
	goto r
s:
	m.StepsLeft = b - 1
	Fn5082(m, i, 25218314, 0)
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
	ay = *(*int32)(unsafe.Add(a, _consts[35]))
	j = ay
	goto w
x:
	m.StepsLeft = b - 1
	Fn5082(m, j, 25368821, 0)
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
	aD = *(*int32)(unsafe.Add(a, _consts[4]))
	u = aD
	goto B
C:
	m.StepsLeft = b - 1
	Fn5082(m, u, 25218451, 0)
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
func Fn7516(m *base.Module, l0 int32, l1 int32) int32 {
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
	dH = Fn7673(m, c)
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
	d3 = *(*int32)(unsafe.Add(a, _consts[16]))
	am = d3
	an = b0 ^ J - b0
	goto aq
ar:
	bf = 1
	m.StepsLeft = b - 1
	d5 = Fn4220(m, am, bf, bf)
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
	eF = Fn4321(m, k, cf, d)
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
	eI = Fn4239(m, au)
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
	eM = Fn7673(m, d)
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
	eR = Fn4314(m, av, az, ay, ax)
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
	eU = Fn4239(m, aA)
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
	fr = *(*int32)(unsafe.Add(a, _consts[16]))
	aE = fr
	aF = cu ^ T - cu
	goto a9
ba:
	br = 1
	m.StepsLeft = b - 1
	ft = Fn4220(m, aE, br, br)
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
	f3 = Fn4321(m, n, cI, e)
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
	f6 = Fn4239(m, aM)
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
	ga = Fn7673(m, e)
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
	gf = Fn4314(m, aN, aR, aQ, aP)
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
	gi = Fn4239(m, aS)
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
	gP = *(*int32)(unsafe.Add(a, _consts[16]))
	aV = gP
	aW = cX ^ ac - cX
	goto bS
bT:
	bG = 1
	m.StepsLeft = b - 1
	gR = Fn4220(m, aV, bG, bG)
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
	hv = Fn4321(m, p, dd, f)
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
	hy = Fn4239(m, a2)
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
	hC = Fn7673(m, f)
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
	hH = Fn4314(m, a3, a7, a6, a5)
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
	hK = Fn4239(m, a8)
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
func Fn7870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var j, ab, ac, ad, ae, af, f, ag, ah, ai, aj, ak, al, am, i, k int32
	var e, l, o, p, q, an, ao, ap, aq, ar, as, at, r, au, av, n int32
	var aw, y, ax, ay, b, az, z, A, B, C, D, E, aA, aB, g, F int32
	var aC, G, H, aD, I, s, aE, aF, t, u, v, w, aG, aH, J, aI int32
	var c, aJ, x, K, L, N, O, P, Q, R, aK, S, aL, aM, T, U int32
	var V, W, X, Y, aN, aO, aP, aQ, aR, aS, h, aT, aU, aV int32
	var Z, aW, aX, aa, aY, aZ, a0 int64
	j = 0
	ab = m.G1
	if ab == 2 {
		goto b
	}
	i = l0
	k = l1
	e = l2
	l = j
	o = j
	p = j
	q = j
c:
	an = m.G1
	if an == 2 {
		goto d
	}
	r = j
e:
	au = m.G1
	if au == 0 {
		goto f
	}
	n = k
g:
	aw = m.G1
	y = 0
	if base.B2i32(aw == y)|base.B2i32(r == y) != 0 {
		goto h
	}
	b = l
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	g = n
	F = b
k:
	aC = m.G1
	if aC == 0 {
		goto l
	}
	t = F
	u = o
	v = p
	w = q
m:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(r == 1) != 0 {
		goto n
	}
	c = t
o:
	aJ = m.G1
	if aJ == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 28
	af = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+20))
	al = *(*int32)(unsafe.Add(a, uint32(f)+24))
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	i = ag
	k = am
	e = ah
	l = ai
	o = aj
	p = ak
	q = al
	goto c
a:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = Y
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = X
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 28
	m.StepsLeft = d
	return 0
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	r = at
	goto e
f:
	if k != 0 {
		g = k
		F = l
		goto k
	}
	av = *(*int32)(unsafe.Add(a, uint32(i+204)))
	n = av
	goto g
h:
	m.StepsLeft = d - 1
	ax = Fn7412(m, n, 43, 36, 4)
	a = m.M
	d = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		T = n
		U = l
		V = o
		W = p
		X = q
		Y = 0
		goto a
	}
	b = ax
	goto i
j:
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = Z
	*(*int64)(unsafe.Add(a, uint32(b+12))) = Z
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 11008
	z = 12
	aW = *(*int64)(unsafe.Add(a, uint32(e+z)))
	*(*int64)(unsafe.Add(a, uint32(b+z))) = aW
	A = 4
	B = e + A
	aX = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(b+A))) = aX
	C = i + 208
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = D + E
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = e
	*(*int32)(unsafe.Add(a, uint32(b+20))) = D
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	aB = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA&32767 | aB<<15
	*(*int32)(unsafe.Add(a, uint32(b+28))) = E
	m.StepsLeft = d
	return b
l:
	G = g + 32
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if H != 0 {
		goto q
	}
	I = g
r:
	s = g + 28
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aE + 1
	aF = *(*int32)(unsafe.Add(a, uint32(i+204)))
	t = s
	u = aF
	v = I
	w = G
	goto m
q:
	aD = *(*int32)(unsafe.Add(a, uint32(H+28)))
	I = aD
	goto r
n:
	m.StepsLeft = d - 1
	aH = Fn7412(m, u, 43, 36, 4)
	a = m.M
	d = m.StepsLeft
	J = 1
	aI = m.G1
	if aI == J {
		T = g
		U = t
		V = u
		W = v
		X = w
		Y = J
		goto a
	}
	c = aH
	goto o
p:
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = aa
	*(*int64)(unsafe.Add(a, uint32(c+12))) = aa
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 11008
	x = 12
	K = e + x
	aY = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(c+x))) = aY
	L = 4
	N = e + L
	aZ = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(c+L))) = aZ
	O = i + 208
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(O))) = P + Q
	R = 32
	*(*int32)(unsafe.Add(a, uint32(c+R))) = 0
	aK = *(*int32)(unsafe.Add(a, uint32(N)))
	S = 28
	*(*int32)(unsafe.Add(a, uint32(c+S))) = Q
	*(*int32)(unsafe.Add(a, uint32(v+R))) = c
	*(*int32)(unsafe.Add(a, uint32(c+24))) = e
	*(*int32)(unsafe.Add(a, uint32(c+20))) = P
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aL&32767 | aK<<15
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(aM+S))) = c
	a0 = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(g+x))) = a0
	m.StepsLeft = d
	return g
}
func Fn7878(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aF, aG, aH, aI, aJ, f, aK, aL, aM, aN, aO, aP, aQ, aR, c int32
	var F, R, S, w, G, T, H, aS, aT, aU, aV, aW, aX, aY, I, aZ int32
	var a0, U, V, x, n, o, a1, W, X, a2, i, p, y, a3, Y, k int32
	var Z, a4, z, q, d, r, a5, aa, a6, a7, a8, a9, ba, ab, bb, bc int32
	var A, B, bd, be, bf, bg, bh, bi, bj, bk, ac, bl, bm, ad, bn, bo int32
	var bp, bq, br, bs, bt, ae, bu, bv, bw, af, bx, J, by, e, K, ag int32
	var L, ah, bz, ai, s, bA, l, aj, N, C, bB, D, bC, bD, bE, ak int32
	var O, al, am, an, ao, j, t, u, v, bF, bG, ap, P, aq, ar, as int32
	var bH, bI, bJ, bK, bL, bM, bN, at, bO, bP, Q, E, bQ, bR, bS, bT int32
	var bU, bV, bW, au, bX, bY, av, bZ, aw, b0, b1, b2, b3, b4, b5, b6 int32
	var b7, ax, b8, b9, ca, ay, cb, cc, az, aA, aB, aC, aD, aE, cd, ce int32
	var cf, cg, ch, ci, g, cj, ck, cl int32
	h = 0
	aF = m.G1
	if aF == 2 {
		goto d
	}
	c = l0
	F = l1
	R = h
	S = h
	w = h
	G = h
	T = h
	H = h
e:
	aS = m.G1
	if aS == 2 {
		goto f
	}
	I = h
g:
	aZ = m.G1
	if aZ == 0 {
		goto h
	}
	x = R
	n = S
	o = T
i:
	a1 = m.G1
	if a1 == 0 {
		goto j
	}
	i = x
	p = G
	y = H
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	z = i
	q = n
	d = w
	r = p
m:
	a5 = m.G1
	aa = 0
	if base.B2i32(a5 == aa)|base.B2i32(I == aa) != 0 {
		goto n
	}
	J = z
o:
	by = m.G1
	if by == 0 {
		goto p
	}
	al = J
	am = q
	an = d
	ao = r
q:
	j = al
	t = am
	u = an
	v = ao
a:
	bF = m.G1
	if bF == 0 {
		goto r
	}
	ap = j
	P = t
	aq = u
	ar = v
	as = y
s:
	bH = m.G1
	if bH == 0 {
		goto t
	}
u:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(I == 1) != 0 {
		goto v
	}
w:
	cc = m.G1
	if cc == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 32
	aJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aK
	F = aR
	R = aL
	S = aM
	w = aN
	G = aO
	T = aP
	H = aQ
	goto e
b:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = aE
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aC
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aD
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 32
	m.StepsLeft = b
	return 0
f:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	I = aY
	goto g
h:
	a0 = m.G0
	U = a0 - 16
	m.G0 = U
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	x = base.B2i32(V != 3)
	n = V
	o = U
	goto i
j:
	if x != 0 {
		ap = x
		P = n
		aq = w
		ar = G
		as = H
		goto s
	}
	W = c + 8
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	a2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	i = X
	p = base.B2i32(X != a2)
	y = W
	goto k
l:
	if p != 0 {
		j = i
		t = n
		u = w
		v = p
		goto a
	}
	Y = 1
	if i != 0 {
		goto y
	}
	k = Y
z:
	if k <= i {
		j = i
		t = n
		u = k
		v = p
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = k
	Z = c + 4
	a4 = *(*int32)(unsafe.Add(a, uint32(Z)))
	z = a4
	q = Z
	d = k
	r = k << 2
	goto m
y:
	k = i << (uint(Y) % 32)
	goto z
n:
	a6 = m.G1
	if a6 == 2 {
		goto A
	}
	A = z
	B = r
B:
	bd = m.G1
	be = m.G1
	if be == 2 {
		goto C
	}
	ac = 0
D:
	if base.B2i32(bd == 0)|base.B2i32(ac == 0) != 0 {
		goto E
	}
	ad = A
F:
	bn = m.G1
	if bn == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bx = m.G1
	if bx == 1 {
		az = z
		aA = q
		aB = d
		aC = r
		aD = y
		aE = 0
		goto b
	}
	J = af
	goto o
A:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 8
	ba = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(ab)))
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	A = bb
	B = bc
	goto B
H:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = 0
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = A
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = B
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 8
	af = 0
	goto c
C:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ac = bk
	goto D
E:
	m.StepsLeft = b - 1
	bl = Fn5841(m, A, B, B)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto H
	}
	ad = bl
	goto F
G:
	af = ad
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(q))) = J
	e = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if d <= e {
		j = e
		t = q
		u = d
		v = r
		goto a
	}
	K = (d - e) & 3
	if K != 0 {
		goto I
	}
	s = e
J:
	bA = base.B2i32(4294967292 < uint32(e-d))
	if 4294967292 < uint32(e-d) {
		j = e
		t = bA
		u = d
		v = s
		goto a
	}
	l = s << 2
	aj = d - s
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = 4
	C = c + N
	bB = *(*int32)(unsafe.Add(a, uint32(C)))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l+bB))) = D
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(l+bC+N))) = D
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(l+bD+8))) = D
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(l+bE+12))) = D
	ak = l + 16
	O = aj - N
	if O != 0 {
		l = ak
		aj = O
		goto K
	}
	al = e
	am = ak
	an = O
	ao = s
	goto q
I:
	ag = K
	L = e << 2
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 4
	bz = *(*int32)(unsafe.Add(a, uint32(c+ah)))
	*(*int32)(unsafe.Add(a, uint32(bz+L))) = 0
	ai = ag - 1
	if ai != 0 {
		ag = ai
		L = L + ah
		goto L
	}
	s = K + e
	goto J
r:
	*(*int32)(unsafe.Add(a, uint32(y))) = j + 1
	bG = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(bG+j<<2))) = F
	m.G0 = o + 16
	m.StepsLeft = b
	return c
t:
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	goto u
v:
	bJ = m.G1
	if bJ == 2 {
		goto M
	}
	Q = 25297040
	E = o
N:
	bQ = m.G1
	if bQ == 2 {
		goto O
	}
	au = 0
P:
	bX = m.G1
	if bX == 0 {
		goto Q
	}
R:
	bZ = m.G1
	aw = 0
	if base.B2i32(bZ == aw)|base.B2i32(au == aw) != 0 {
		goto S
	}
T:
	b1 = m.G1
	if b1 == 0 {
		goto U
	}
V:
	ay = 1
	cb = m.G1
	if cb == ay {
		az = ap
		aA = P
		aB = aq
		aC = ar
		aD = as
		aE = ay
		goto b
	}
	goto w
M:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 8
	bN = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(at)))
	bP = *(*int32)(unsafe.Add(a, uint32(at)+4))
	Q = bO
	E = bP
	goto N
W:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = Q
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = E
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 8
	goto V
O:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	au = bW
	goto P
Q:
	bY = m.G0
	av = bY - 16
	m.G0 = av
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = E
	goto R
S:
	m.StepsLeft = b - 1
	Fn5110(m, Q, E)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto W
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn5113(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8457(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aE, aF, aG, aH, aI, s, aJ, aK, aL, aM, aN, c, t, ac, ad int32
	var u, aO, aP, aQ, aR, aS, aT, aU, f, aV, aW, ae, h, i, aX, aY int32
	var af, ag, O, d, e, aZ, z, P, Q, a0, ah, a1, a2, ai, a3, aj int32
	var a4, R, a5, a6, A, v, a7, ak, a8, a9, al, ba, S, bb, j, bc int32
	var bd, B, be, bf, C, bg, bh, bi, k, bj, am, an, bk, T, bl, bm int32
	var bn, bo, bp, U, bq, br, bs, w, ao, ap, bt, bu, bv, bw, bx, by int32
	var bz, aq, bA, ar, bB, D, E, bC, as, V, bD, bE, g, bF, W, at int32
	var bG, au, av, bH, bI, bJ, bK, bL, bM, X, bN, bO, bP, aw, bQ, Y int32
	var bR, ax, bS, F, bT, ay, bU, bV, bW, bX, bY, G, bZ, b0, b1, b2 int32
	var H, Z, aa, ab, b3, b4, b5, b6, b7, b8, b9, ca, az, aA, cb, cc int32
	var aB, cd, ce, cf, cg, ch, ci, cj, I, ck, cl, cm, aC, cn, aD, J int32
	var co, x, K, L, N, cp, cq, cr, l, n, o, p, q, cs, ct, cu int32
	var cv, cw, cx, y, cy, cz, cA int32
	r = 0
	aE = m.G1
	if aE == 2 {
		goto f
	}
	c = l0
	t = r
	ac = r
	ad = r
	u = r
g:
	aO = m.G1
	if aO == 2 {
		goto h
	}
	f = r
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	h = ac
	i = ad
k:
	aX = m.G1
	if aX == 0 {
		goto l
	}
	O = t
	d = i
	e = u
m:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	Q = O
o:
	a0 = m.G1
	ah = 0
	if base.B2i32(a0 == ah)|base.B2i32(f == ah) != 0 {
		goto p
	}
q:
	a2 = m.G1
	if a2 == 0 {
		goto r
	}
	ai = Q
s:
	a3 = m.G1
	if a3 == 0 {
		goto t
	}
	A = c
	v = ai
u:
	a7 = m.G1
	if v != 0 {
		goto v
	}
	ak = 1
w:
	if ak != 0 {
		goto x
	}
	j = v
y:
	bc = m.G1
	if bc == 0 {
		goto z
	}
	B = A
A:
	be = m.G1
	if be == 0 {
		goto B
	}
	C = B
C:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	k = C
E:
	bj = m.G1
	am = 0
	if base.B2i32(bj == am)&base.B2i32(am <= k+1073741824) != 0 {
		goto F
	}
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(f == 3) != 0 {
		goto G
	}
	Y = k
H:
	bR = m.G1
	if bR == 0 {
		J = Y
		goto c
	}
	ax = Y
I:
	bS = m.G1
	if bS != 0 {
		goto J
	}
	F = h + 12
K:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	aD = F
M:
	J = aD
c:
	co = m.G1
	if co == 0 {
		goto N
	}
	x = J
	K = j
	L = d
	N = e
b:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
P:
	cr = m.G1
	if cr == 0 {
		goto Q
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
	s = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aJ
	t = aN
	ac = aK
	ad = aL
	u = aM
	goto g
a:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = q
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = p
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 20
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
	f = aU
	goto i
j:
	aW = m.G0
	ae = aW - 16
	m.G0 = ae
	h = ae
	i = base.B2i32(c == 0)
	goto k
l:
	if i != 0 {
		x = c
		K = t
		L = i
		N = u
		goto b
	}
	if c&3 != 0 {
		x = c
		K = t
		L = i
		N = u
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&31 != 12 {
		x = c
		K = t
		L = i
		N = u
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ag = af & -2
	O = ag
	d = ag
	e = af
	goto m
n:
	z = O
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 27860464 {
		ai = z
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(z+52)))
	if P != 0 {
		z = P
		goto R
	}
	Q = P
	goto o
p:
	m.StepsLeft = b - 1
	Fn5122(m, d, 27860464)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		l = c
		n = Q
		o = d
		p = e
		q = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aj = c + 20
	if e&1 == 0 {
		goto S
	}
	R = aj
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(R+12)))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = a5
	a6 = *(*int32)(unsafe.Add(a, _consts[62]))
	A = R
	v = a6
	goto u
S:
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	R = a4
	goto T
v:
	ak = a7
	goto w
x:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(f == 1) != 0 {
		goto U
	}
	S = v
V:
	bb = m.G1
	if bb == 0 {
		goto W
	}
X:
	j = S
	goto y
U:
	m.StepsLeft = b - 1
	a9 = Fn9994(m, 25264465, 7)
	a = m.M
	b = m.StepsLeft
	al = 1
	ba = m.G1
	if ba == al {
		l = A
		n = v
		o = d
		p = e
		q = al
		goto a
	}
	S = a9
	goto V
W:
	*(*int32)(unsafe.Add(a, _consts[62])) = S
	goto X
z:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(A+24))))
	B = base.B2i32(bd != 1)
	goto A
B:
	if B != 0 {
		ax = B
		goto I
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	C = bf
	goto C
D:
	m.StepsLeft = b - 1
	bh = Fn7268(m, C)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		l = C
		n = j
		o = d
		p = e
		q = 2
		goto a
	}
	k = bh
	goto E
F:
	an = 1
	J = k<<(uint(an)%32) | an
	goto c
G:
	T = 0
	bl = m.G1
	if bl == 2 {
		goto Y
	}
	w = k
	ao = T
	ap = T
Z:
	bt = m.G1
	if bt == 2 {
		goto aa
	}
	aq = T
ab:
	bA = m.G1
	if bA == 0 {
		goto ac
	}
	D = ao
	E = ap
ad:
	bC = m.G1
	as = 0
	if base.B2i32(bC == as)|base.B2i32(aq == as) != 0 {
		goto ae
	}
	g = D
af:
	bF = m.G1
	if bF == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bQ = m.G1
	if bQ == 1 {
		l = k
		n = j
		o = d
		p = e
		q = 3
		goto a
	}
	Y = aw
	goto H
Y:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 12
	bp = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(U)))
	br = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(U)+8))
	w = bq
	ao = br
	ap = bs
	goto Z
ah:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(X))) = w
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = E
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 12
	aw = 0
	goto d
aa:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	aq = bz
	goto ab
ac:
	ar = w >> 31
	bB = *(*int32)(unsafe.Add(a, _consts[16]))
	D = bB
	E = ar ^ w - ar
	goto ad
ae:
	V = 1
	m.StepsLeft = b - 1
	bD = Fn4220(m, D, V, V)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == V {
		goto ah
	}
	g = bD
	goto af
ag:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if W&16384 != 0 {
		goto ai
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = E
	au = W
	av = 1
aj:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = av
	if w < 0 {
		goto ak
	}
al:
	aw = g
	goto d
ai:
	at = W&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	au = at
	av = E
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(g))) = au & -8193
	goto al
J:
	F = ax
	goto K
L:
	ay = 2
	bU = m.G1
	if bU == ay {
		goto am
	}
	H = ay
	Z = j
	aa = 1
	ab = F
an:
	b3 = m.G1
	b4 = m.G1
	if b4 == 2 {
		goto ao
	}
	az = 0
ap:
	if base.B2i32(b3 == 0)|base.B2i32(az == 0) != 0 {
		goto aq
	}
	aB = H
ar:
	cd = m.G1
	if cd == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cn = m.G1
	if cn == 1 {
		l = F
		n = j
		o = d
		p = e
		q = 4
		goto a
	}
	aD = aC
	goto M
am:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 16
	bY = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(G)))
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = bZ
	Z = b0
	aa = b1
	ab = b2
	goto an
at:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ab
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 16
	aC = 0
	goto e
ao:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	az = ca
	goto ap
aq:
	aA = 1
	m.StepsLeft = b - 1
	cb = Fn10915(m, H, Z, aa, ab, aA)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == aA {
		goto at
	}
	aB = cb
	goto ar
as:
	aC = aB
	goto e
N:
	m.G0 = h + 16
	m.StepsLeft = b
	return J
O:
	m.StepsLeft = b - 1
	Fn5123(m, x, 25264445)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		l = x
		n = K
		o = L
		p = N
		q = 5
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ay, az, aA, aB, aC, i, aD, aE, aF, aG, aH, aI, aJ, c, f int32
	var j, d, C, n, ag, aK, aL, aM, aN, aO, aP, aQ, o, aR, D, aS int32
	var J, K, aT, ah, aU, r, aV, E, aW, L, N, aX, ai, aY, O, aj int32
	var ak, aZ, k, a0, a1, a2, e, a3, a4, a5, g, a6, F, p, G, al int32
	var a7, P, a8, Q, a9, ba, am, an, R, S, T, U, bb, bc, V, W int32
	var ao, ap, bd, be, bf, bg, bh, bi, bj, bk, aq, bl, bm, h, bn, bo int32
	var s, X, bp, bq, br, bs, t, ar, Y, bt, bu, u, Z, bv, bw, bx int32
	var by, bz, as, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, aa, bK, at int32
	var ab, ac, au, bL, v, bM, bN, H, bO, bP, ad, bQ, av, ae, af, aw int32
	var bR, w, bS, bT, I, bU, x, y, z, A, B, bV, bW, bX, bY, bZ int32
	var b0, l, b1, b2, b3 int32
	var ax, b4, b5 int64
	q = 0
	ay = m.G1
	if ay == 2 {
		goto m
	}
	c = l0
	f = l1
	j = l2
	d = l3
	C = l4
	n = q
	ag = q
n:
	aK = m.G1
	if aK == 2 {
		goto o
	}
	o = q
p:
	aR = m.G1
	if aR == 0 {
		goto q
	}
	D = ag
r:
	aS = m.G1
	if aS == 0 {
		goto s
	}
	K = D
t:
	aT = m.G1
	ah = 0
	if base.B2i32(aT == ah)|base.B2i32(o == ah) != 0 {
		goto u
	}
v:
	r = K
g:
	aV = m.G1
	if aV == 0 {
		goto w
	}
	E = j
x:
	aW = m.G1
	if aW == 0 {
		goto y
	}
	N = E
z:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(o == 1) != 0 {
		goto A
	}
B:
	O = N
h:
	aj = 1
	if uint32(d) <= uint32(aj) {
		goto C
	}
	ak = d
D:
	aZ = m.G1
	if aZ != 0 {
		goto E
	}
	k = ak
F:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(o == 2) != 0 {
		goto G
	}
	e = r
H:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(o == 3) != 0 {
		goto I
	}
	g = n
J:
	a6 = m.G1
	if a6 == 0 {
		goto K
	}
	ao = f
	ap = k
L:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
N:
	bI = m.G1
	if bI == 0 {
		goto O
	}
P:
	m.StepsLeft = b
	return
m:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 28
	aC = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	aE = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	c = aD
	f = aE
	j = aF
	d = aG
	C = aH
	n = aJ
	ag = aI
	goto n
b:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = B
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = z
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 28
	m.StepsLeft = b
	return
o:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	o = aQ
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = j
	D = base.B2i32(j == 0)
	goto r
s:
	if D != 0 {
		r = D
		goto g
	}
	J = j & 3
	if J != 0 {
		r = J
		goto g
	}
	K = J
	goto t
u:
	m.StepsLeft = b - 1
	Fn5652(m, c, j)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		x = f
		y = j
		z = n
		A = K
		B = 0
		goto b
	}
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = f
	E = base.B2i32(f == 0)
	goto x
y:
	if E != 0 {
		O = E
		goto h
	}
	L = f & 3
	if L != 0 {
		O = L
		goto h
	}
	N = L
	goto z
A:
	m.StepsLeft = b - 1
	Fn5652(m, c, f)
	a = m.M
	b = m.StepsLeft
	ai = 1
	aY = m.G1
	if aY == ai {
		x = f
		y = N
		z = n
		A = r
		B = ai
		goto b
	}
	goto B
C:
	ak = aj
	goto D
E:
	k = O
	goto F
G:
	m.StepsLeft = b - 1
	a1 = Fn5745(m, k, 4)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		x = f
		y = k
		z = n
		A = r
		B = 2
		goto b
	}
	e = a1
	goto H
I:
	m.StepsLeft = b - 1
	a4 = Fn5745(m, k, 4)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		x = f
		y = k
		z = n
		A = e
		B = 3
		goto b
	}
	g = a4
	goto J
K:
	if d <= 0 {
		V = f
		W = k
		goto i
	}
	if d != 1 {
		goto Q
	}
	S = q
R:
	T = S << 2
	U = C + S<<3
	bb = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(e+T))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(U+4)))
	*(*int32)(unsafe.Add(a, uint32(T+g))) = bc
	V = U
	W = T
i:
	ao = V
	ap = W
	goto L
Q:
	F = g
	p = C
	G = e
	al = q
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(G))) = a7
	P = 4
	a8 = *(*int32)(unsafe.Add(a, uint32(p+P)))
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	Q = 8
	a9 = *(*int32)(unsafe.Add(a, uint32(p+Q)))
	*(*int32)(unsafe.Add(a, uint32(G+P))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(F+P))) = ba
	am = F + Q
	an = p + 16
	R = al + 2
	if d&2147483646 != R {
		F = am
		p = an
		G = G + Q
		al = R
		goto S
	}
	if d&1 == 0 {
		V = am
		W = an
		goto i
	}
	S = R
	goto R
M:
	be = m.G1
	if be == 2 {
		goto T
	}
	aq = 0
U:
	bl = m.G1
	if bl == 0 {
		goto V
	}
W:
	bz = m.G1
	as = 0
	if base.B2i32(bz == as)|base.B2i32(aq == as) != 0 {
		goto X
	}
Y:
	bB = m.G1
	if bB == 0 {
		goto Z
	}
j:
	bH = m.G1
	if bH == 1 {
		x = ao
		y = ap
		z = g
		A = e
		B = 4
		goto b
	}
	goto N
aa:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	goto j
T:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	aq = bk
	goto U
V:
	bm = m.G0
	h = bm - 16
	m.G0 = h
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bn&32 != 0 {
		goto ab
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if d<<1 <= bs {
		goto ac
	}
	ax = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ax
	*(*int64)(unsafe.Add(a, uint32(h))) = ax
	m.StepsLeft = b - 1
	bu = Fn8999(m, h, d)
	a = m.M
	b = m.StepsLeft
	if bu != 0 {
		goto k
	}
	u = d << 2
	if u == 0 {
		goto l
	}
	Z = 0
	bv = base.B2i32(u == Z)
	if bv == Z {
		goto ad
	}
ae:
	if u == Z {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)+12))
	base.MemoryCopy(m, bx, g, u)
l:
	b4 = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c+44))) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c+36))) = b5
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = by | 8192
a:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = d
	m.G0 = h + 16
	goto j
k:
	goto W
ab:
	m.StepsLeft = b - 1
	bo = Fn8999(m, c+36, d)
	a = m.M
	b = m.StepsLeft
	if bo != 0 {
		goto k
	}
	s = d << 2
	if s == 0 {
		goto a
	}
	X = 0
	bp = base.B2i32(s == X)
	if bp == X {
		goto af
	}
ag:
	if s == X {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+48)))
	base.MemoryCopy(m, br, g, s)
	goto a
af:
	bq = *(*int32)(unsafe.Add(a, uint32(c+44)))
	base.MemoryCopy(m, bq, e, s)
	goto ag
ac:
	t = d << 2
	if t == 0 {
		goto a
	}
	ar = c + 36
	Y = 0
	bt = base.B2i32(t == Y)
	if bt == Y {
		goto ah
	}
ai:
	if t == Y {
		goto a
	}
	base.MemoryCopy(m, ar+d<<2, g, t)
	goto a
ah:
	base.MemoryCopy(m, ar, e, t)
	goto ai
ad:
	bw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	base.MemoryCopy(m, bw, e, u)
	goto ae
X:
	m.StepsLeft = b - 1
	Fn5633(m)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto aa
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bJ = m.G0
	aa = bJ - 16
	m.G0 = aa
	if e == 0 {
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, _consts[32]))
	if bK != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn12741(m, e)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = aa + 16
	bP = m.G0
	ad = bP - 16
	m.G0 = ad
	if g == 0 {
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[32]))
	if bQ != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn12741(m, g)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = ad + 16
	goto P
aj:
	at = *(*int32)(unsafe.Add(a, _consts[31]))
	if at == 0 {
		goto al
	}
	v = at
am:
	if v == 0 {
		H = v
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, _consts[55]))
	if bM != 0 {
		H = v
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(v+328)))
	m.StepsLeft = b - 1
	Fn5746(m, bN, e)
	a = m.M
	b = m.StepsLeft
	goto e
c:
	m.StepsLeft = b - 1
	bO = Fn5628(m, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5746(m, bO, e)
	a = m.M
	b = m.StepsLeft
	goto e
al:
	m.StepsLeft = b - 1
	ab = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ab
	ac = 0
	if ab == ac {
		H = ac
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	if au == 0 {
		H = ac
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(au+12)))
	v = bL
	goto am
ak:
	av = *(*int32)(unsafe.Add(a, _consts[31]))
	if av == 0 {
		goto an
	}
	w = av
ao:
	if w == 0 {
		I = w
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, _consts[55]))
	if bS != 0 {
		I = w
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(w+328)))
	m.StepsLeft = b - 1
	Fn5746(m, bT, g)
	a = m.M
	b = m.StepsLeft
	goto f
d:
	m.StepsLeft = b - 1
	bU = Fn5628(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5746(m, bU, g)
	a = m.M
	b = m.StepsLeft
	goto f
an:
	m.StepsLeft = b - 1
	ae = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ae
	af = 0
	if ae == af {
		I = af
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	if aw == 0 {
		I = af
		goto d
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	w = bR
	goto ao
}
func Fn8841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, a4, a5, a6, a7, a8, x, a9, ba, bb, bc, v, o, at, e, bd int32
	var be, bf, bg, bh, bi, bj, w, bk, y, bl, bm, p, bn, h, bo, bp int32
	var bq, br, au, bs, bt, S, bu, av, bv, T, bw, bx, aw, q, by, bz int32
	var ax, bA, bB, ay, az, U, bC, bD, V, z, c, bE, W, bF, r, A int32
	var bG, aA, bH, bI, f, bJ, bK, X, Y, i, bL, aB, aC, Z, aD, bM int32
	var aa, bN, ab, aE, bO, bP, B, ac, C, D, bQ, bR, bS, bT, bU, bV int32
	var ad, bW, bX, bY, E, ae, F, bZ, b0, b1, b2, b3, b4, b5, af, b6 int32
	var aF, b7, b8, G, b9, aG, ca, cb, aH, aI, cc, cd, ce, cf, cg, ch int32
	var ag, ci, cj, ck, aJ, aK, cl, ah, cm, aL, s, d, t, cn, aM, co int32
	var u, aN, aO, aP, j, aQ, aR, H, I, aS, aT, aU, g, k, l, n int32
	var cp, J, ai, aj, ak, cq, aV, cr, cs, ct, cu, cv, al, cw, cx, cy int32
	var K, am, an, cz, cA, cB, cC, cD, cE, cF, ao, cG, aW, cH, cI, ap int32
	var cJ, aX, cK, cL, aY, aZ, cM, cN, cO, cP, cQ, cR, aq, cS, cT, cU int32
	var cV, cW, a0, a1, a2, a3, cX, cY, ar, cZ, c0, c1, L, N, O, P int32
	var Q, c2, c3, c4, c5, c6, c7, R, c8, c9, da int32
	as = 0
	a4 = m.G1
	if a4 == 2 {
		goto k
	}
	v = l0
	o = l1
	at = l2
	e = as
l:
	bd = m.G1
	if bd == 2 {
		goto m
	}
	w = as
n:
	bk = m.G1
	if bk != 0 {
		goto o
	}
	y = base.B2i32(2 <= uint32(v))
p:
	bl = m.G1
	if bl == 0 {
		goto q
	}
	z = v
	c = y
r:
	bE = m.G1
	if bE == 0 {
		goto s
	}
	r = z
	A = o
t:
	bG = m.G1
	aA = 0
	if base.B2i32(bG == aA)|base.B2i32(w == aA) != 0 {
		goto u
	}
	f = A
v:
	bJ = m.G1
	if bJ == 0 {
		goto w
	}
	B = r
	ac = f
	C = c
	D = e
x:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(w == 1) != 0 {
		goto y
	}
	ah = B
z:
	cm = m.G1
	if cm == 0 {
		goto A
	}
	aL = ah
	s = ac
	d = C
	t = D
B:
	cn = m.G1
	if cn == 0 {
		goto C
	}
	aS = aL
	aT = s
	aU = t
D:
	g = aS
	k = aT
	l = d
	n = aU
a:
	cp = m.G1
	if cp == 0 {
		goto E
	}
	J = g
	ai = k
	aj = l
	ak = n
F:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(w == 2) != 0 {
		goto G
	}
H:
	cW = m.G1
	if cW == 0 {
		goto I
	}
	a0 = J
	a1 = ai
	a2 = aj
	a3 = ak
J:
	cX = m.G1
	if cX == 0 {
		goto K
	}
	ar = a0
L:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(w == 3) != 0 {
		goto M
	}
N:
	c1 = m.G1
	if c1 == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 16
	a8 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	ba = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	v = a9
	o = bc
	at = ba
	e = bb
	goto l
b:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = Q
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(R))) = L
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = P
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 16
	m.StepsLeft = b
	return 0
m:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	w = bj
	goto n
o:
	y = at
	goto p
q:
	if y != 0 {
		J = v
		ai = o
		aj = y
		ak = e
		goto F
	}
	bm = m.G0
	p = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(bm-16)+12)) = p
	bn = *(*int32)(unsafe.Add(a, uint32(p+8)))
	h = bn
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if bo != 0 {
		goto Q
	}
R:
	bq = *(*int32)(unsafe.Add(a, uint32(h+16)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	if br&2147418113 == 1717960705 {
		goto S
	}
	au = h + 28
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	bt = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if uint32(au) < uint32(bs+bt<<2) {
		h = au
		goto P
	}
c:
	ay = p + 68
T:
	az = 2
	U = *(*int32)(unsafe.Add(a, uint32(ay)))
	if U == 0 {
		V = az
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if bC&126976 != 8192 {
		V = az
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(U+12)))
	V = bD
f:
	z = base.B2i32(v != 1)
	c = V
	goto r
g:
	ay = q - 8
	goto T
d:
	by = *(*int32)(unsafe.Add(a, uint32(p - -64)))
	if by == q {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	ax = 5
	if bz&ax != ax {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+1)))
	if bB&1 == 0 {
		goto g
	}
	goto c
S:
	bx = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(bx+4)))
	if aw == 0 {
		goto c
	}
	q = aw
	goto d
U:
	S = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bu&2 != 0 {
		q = S
		goto d
	}
	av = S
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(av-4)))
	T = bv & -4
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bw&2 == 0 {
		av = T
		goto V
	}
	q = T
	goto d
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bp != 0 {
		goto U
	}
	goto R
s:
	if z != 0 {
		aL = z
		s = o
		d = c
		t = e
		goto B
	}
	W = 2
	if c == W {
		g = W
		k = o
		l = c
		n = e
		goto a
	}
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	r = W
	A = bF
	goto t
u:
	m.StepsLeft = b - 1
	bH = Fn8770(m, c, A)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		L = r
		N = A
		O = c
		P = e
		Q = 0
		goto b
	}
	f = bH
	goto v
w:
	bK = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bK == 0 {
		a0 = r
		a1 = f
		a2 = c
		a3 = e
		goto J
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if X <= f {
		g = r
		k = f
		l = c
		n = e
		goto a
	}
	if f < 0 {
		goto W
	}
	i = f
X:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bL&32 == 0 {
		goto Y
	}
	aD = 2
	bM = *(*int32)(unsafe.Add(a, uint32(c+44)))
	aa = *(*int32)(unsafe.Add(a, uint32(bM+i<<(uint(aD)%32))))
	if aa == -1 {
		g = aD
		k = i
		l = c
		n = aa
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c+48)))
	ab = aa
	aE = bN
Z:
	bO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bP = *(*int32)(unsafe.Add(a, uint32(i<<2+aE)))
	B = bP - ab
	ac = i
	C = bO
	D = ab
	goto x
W:
	Y = f + X
	if Y <= 0 {
		g = r
		k = Y
		l = c
		n = e
		goto a
	}
	i = Y
	goto X
Y:
	aB = 2
	aC = c + 36
	Z = *(*int32)(unsafe.Add(a, uint32(aC+i<<(uint(aB)%32))))
	if Z == -1 {
		g = aB
		k = i
		l = c
		n = Z
		goto a
	}
	ab = Z
	aE = aC + X<<2
	goto Z
y:
	bR = m.G1
	if bR == 2 {
		goto aa
	}
	E = C
	ae = D
	F = B
ab:
	bZ = m.G1
	if bZ == 2 {
		goto ac
	}
	af = 0
ad:
	b6 = m.G1
	aF = 0
	if base.B2i32(b6 == aF)|base.B2i32(af == aF) != 0 {
		goto ae
	}
	G = F
af:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(af == 1) != 0 {
		goto ag
	}
ah:
	cb = m.G1
	if cb == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aK = 1
	cl = m.G1
	if cl == aK {
		L = B
		N = ac
		O = C
		P = D
		Q = aK
		goto b
	}
	ah = aJ
	goto z
aa:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 12
	bV = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(ad)))
	bX = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	E = bW
	ae = bX
	F = bY
	goto ab
i:
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = aI
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 4
	ch = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = E
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aH
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 12
	aJ = 0
	goto h
ac:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	af = b5
	goto ad
ae:
	m.StepsLeft = b - 1
	b7 = Fn9639(m, E, ae, F)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aH = F
		aI = 0
		goto i
	}
	G = b7
	goto af
ag:
	m.StepsLeft = b - 1
	Fn9619(m, G, E)
	a = m.M
	b = m.StepsLeft
	aG = 1
	ca = m.G1
	if ca == aG {
		aH = G
		aI = aG
		goto i
	}
	goto ah
ai:
	aJ = G
	goto h
A:
	m.StepsLeft = b
	return ah
C:
	aM = 2
	if d == aM {
		g = aM
		k = s
		l = d
		n = t
		goto a
	}
	if d == 0 {
		H = s
		I = t
		goto e
	}
	if d&3 != 0 {
		H = s
		I = t
		goto e
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	u = co
	aN = s
	aO = t
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = u | 4096
	if aP == u {
		H = aN
		I = aO
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aQ = base.B2i32(j == u)
	if j == u {
		goto ak
	}
	aR = j
al:
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if u != j {
		u = j
		aN = j
		aO = aQ
		goto aj
	}
	H = j
	I = aQ
e:
	aS = d
	aT = H
	aU = I
	goto D
ak:
	aR = aP
	goto al
E:
	m.StepsLeft = b
	return g
G:
	aV = 0
	cr = m.G1
	if cr == 2 {
		goto am
	}
	K = J
	am = aV
	an = 1
an:
	cz = m.G1
	if cz == 2 {
		goto ao
	}
	ao = aV
ap:
	cG = m.G1
	aW = 0
	if base.B2i32(cG == aW)|base.B2i32(ao == aW) != 0 {
		goto aq
	}
	ap = K
ar:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(ao == 1) != 0 {
		goto as
	}
at:
	cL = m.G1
	if cL == 0 {
		goto au
	}
av:
	cV = m.G1
	if cV == 1 {
		L = J
		N = ai
		O = aj
		P = ak
		Q = 2
		goto b
	}
	goto H
am:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 12
	cv = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(al)))
	cx = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(al)+8))
	K = cw
	am = cx
	an = cy
	goto an
j:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aZ
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aY
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = an
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	goto av
ao:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	ao = cF
	goto ap
aq:
	m.StepsLeft = b - 1
	cH = Fn10848(m, K, am, an)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aY = K
		aZ = 0
		goto j
	}
	ap = cH
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5256(m, ap)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cK = m.G1
	if cK == aX {
		aY = ap
		aZ = aX
		goto j
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	cY = *(*int32)(unsafe.Add(a, _consts[4]))
	ar = cY
	goto L
M:
	m.StepsLeft = b - 1
	Fn5082(m, ar, 25300421, 0)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		L = ar
		N = a1
		O = a2
		P = a3
		Q = 3
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8929(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aI, aJ, aK, aL, aM, c, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, n, f, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, a0, a1, a2, a3, a4, a5, a6, ae, a7, a8, af, ag, ah, ai, a9 int32
	var o, h, g, y, i, ba, z, bb, aj, ak, A, B, al, j, k, am int32
	var an, p, ao, q, bc, ap, bd, be, C, r, s, l, bf, aq, bg, bh int32
	var t, bi, D, E, u, ar, v, as, F, w, x, G, H, I, J, K int32
	var at, L, au, N, O, P, av, aw, ax, ay, az, aA, bj, aB, aC, Q int32
	var R, bk, bl, S, aD, bm, aE, aF, aG, bn, aH, bo, bp, bq, br, bs int32
	var bt, bu, d, bv, bw, bx int32
	e = 0
	aI = m.G1
	if aI == 2 {
		goto b
	}
	n = l0
	f = l1
	T = e
	U = e
	V = e
	W = e
	X = e
	Y = e
	Z = e
	aa = e
	ab = e
	ac = e
	ad = e
c:
	a0 = m.G1
	if a0 == 2 {
		goto d
	}
	ae = e
e:
	a7 = m.G1
	if a7 == 0 {
		goto f
	}
	o = T
	h = U
	g = W
	y = Y
	i = aa
g:
	ba = m.G1
	if ba == 0 {
		goto h
	}
	z = o
i:
	bb = m.G1
	if bb == 0 {
		goto j
	}
	aj = z
	ak = ab
	A = ac
	B = ad
k:
	al = n
	j = aj
	k = h
	am = V
	an = X
	p = y
	ao = Z
	q = ak
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto m
	}
	C = al
	r = am
	s = an
	l = ao
n:
	bf = m.G1
	aq = 0
	if base.B2i32(bf == aq)|base.B2i32(ae == aq) != 0 {
		goto o
	}
	t = s
p:
	bi = m.G1
	if bi == 0 {
		goto q
	}
	aB = j
	aC = k
r:
	Q = aB
	R = aC
s:
	bk = m.G1
	if bk != 0 {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if bl == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if S == 0 {
		goto a
	}
	if S == f+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn12741(m, S)
	a = m.M
	b = m.StepsLeft
a:
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 0
	aD = f + 20
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aD
	*(*int32)(unsafe.Add(a, uint32(f+4))) = aD
	m.StepsLeft = b - 1
	bm = Fn9041(m, f, R, Q)
	a = m.M
	b = m.StepsLeft
	aE = bm
u:
	aF = R
	aG = aE
v:
	bn = m.G1
	if bn == 0 {
		goto w
	}
x:
	aH = aG
y:
	bo = m.G1
	if bo == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 52
	aM = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aY = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = aN
	f = aZ
	T = aO
	U = aP
	V = aQ
	W = aR
	X = aS
	Y = aT
	Z = aU
	aa = aV
	ab = aW
	ac = aX
	ad = aY
	goto c
A:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = B
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 52
	m.StepsLeft = b
	return 0
d:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	ae = a6
	goto e
f:
	a8 = m.G0
	af = a8 - 32
	m.G0 = af
	ag = *(*int32)(unsafe.Add(a, uint32(f+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ai = (ag - ah) << 1
	m.StepsLeft = b - 1
	a9 = Fn12739(m, ai)
	a = m.M
	b = m.StepsLeft
	o = ah
	h = a9
	g = af
	y = ai
	i = ag
	goto g
h:
	if h != 0 {
		*(*int32)(unsafe.Add(a, uint32(g)+28)) = o
		z = base.B2i32(uint32(o) < uint32(i))
		goto i
	}
	aH = -5
	goto y
j:
	if z != 0 {
		aj = h
		ak = h + y
		A = n + 72
		B = n + 60
		goto k
	}
	Q = h
	R = h
	goto s
m:
	ap = *(*int32)(unsafe.Add(a, uint32(B)))
	bd = *(*int32)(unsafe.Add(a, uint32(ap+32)))
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	C = ap
	r = be
	s = bd
	l = g + 28
	goto n
o:
	m.StepsLeft = b - 1
	bg = m.T0[s].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, r, l, i, g, C)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto A
	}
	t = bg
	goto p
q:
	if 0 < t {
		goto B
	}
	O = j
	P = k
	av = r
	aw = t
	ax = p
	ay = l
	az = q
C:
	aA = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bj = base.B2i32(uint32(aA) < uint32(i))
	if uint32(aA) < uint32(i) {
		al = bj
		j = O
		k = P
		am = av
		an = aw
		p = ax
		ao = ay
		q = az
		goto l
	}
	aB = O
	aC = P
	goto r
B:
	D = g
	E = j
	u = k
	ar = t
	v = p
	as = l
	F = q
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(F) <= uint32(E) {
		goto E
	}
	G = E
	H = u
	I = v
	J = as
	K = F
F:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(at)
	L = 1
	au = G + L
	N = ar - L
	if N != 0 {
		D = D + L
		E = au
		u = H
		ar = N
		v = I
		as = J
		F = K
		goto D
	}
	O = au
	P = H
	av = at
	aw = N
	ax = I
	ay = J
	az = K
	goto C
E:
	w = v << 1
	m.StepsLeft = b - 1
	x = Fn12744(m, u, w)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		aF = u
		aG = -5
		goto v
	}
	G = x + v
	H = x
	I = w
	J = w
	K = x + w
	goto F
t:
	aE = Q
	goto u
w:
	m.StepsLeft = b - 1
	Fn12742(m, aF)
	a = m.M
	b = m.StepsLeft
	goto x
z:
	m.G0 = g + 32
	m.StepsLeft = b
	return aH
}
func Fn9161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ca, cb, cc, cd, ce, f, cf, cg, ch, ci, cj, ck, cl, c, g int32
	var e, a4, ao, a5, a6, cm, cn, co, cp, cq, cr, cs, h, ct, cu, ap int32
	var O, A, p, cv, cw, P, cx, Q, cy, a7, R, cz, aq, q, a8, a9 int32
	var ba, bb, ar, bc, bd, be, as, bf, bg, cA, B, at, au, av, cB, i int32
	var cC, bh, cD, aw, bi, S, ax, T, cE, bj, r, cF, cG, cH, cI, cJ int32
	var j, cK, cL, cM, cN, cO, cP, cQ, ay, C, az, bk, bl, U, V, cR int32
	var cS, cT, cU, cV, cW, cX, W, cY, cZ, bm, X, Y, c0, c1, Z, c2 int32
	var bn, bo, c3, c4, D, c5, bp, aa, c6, bq, c7, br, c8, k, c9, bs int32
	var da, bt, aA, aB, db, dc, dd, aC, de, aD, aE, aF, aG, aH, df, dg int32
	var dh, di, dj, dk, l, dl, dm, dn, bu, do, bv, n, d, bw, dp, ab int32
	var bx, dq, aI, s, dr, ac, ds, dt, du, dv, dw, E, dx, dy, dz, dA int32
	var dB, ad, ae, F, by, bz, dC, dD, dE, dF, dG, dH, dI, aJ, dJ, dK int32
	var aK, bA, aL, aM, dL, bB, bC, dM, dN, G, dO, aN, dP, dQ, bD, dR int32
	var dS, dT, bE, bF, bG, bH, dU, dV, dW, dX, dY, dZ, H, d0, d1, d2 int32
	var bI, bJ, d3, I, d4, d5, d6, d7, d8, d9, bK, ea, eb, af, aO, ec int32
	var ed, ee, ef, eg, eh, ei, ej, bL, ek, el, bM, em, en, eo, ep, eq int32
	var er, es, bN, et, eu, ev, bO, ew, ag, ex, bP, ey, ez, eA, eB, eC int32
	var aP, eD, eE, eF, ah, aQ, bQ, eG, eH, eI, eJ, eK, eL, eM, bR, eN int32
	var eO, aR, eP, bS, eQ, eR, bT, eS, eT, eU, eV, eW, eX, eY, aS, eZ int32
	var e0, e1, bU, e2, aT, e3, aU, e4, aV, bV, e5, bW, e6, ai, aj, ak int32
	var aW, aX, e7, al, e8, e9, fa, fb, fc, J, fd, fe, ff, fg, fh, am int32
	var an, K, bX, bY, fi, fj, fk, fl, fm, fn, fo, aY, fp, fq, aZ, bZ int32
	var a0, a1, fr, b0, b1, fs, ft, L, fu, a2, fv, fw, b2, fx, fy, fz int32
	var b3, b4, b5, b6, fA, fB, fC, fD, fE, fF, N, fG, fH, fI, b7, fJ int32
	var a3, fK, fL, fM, b8, b9, fN, t, u, v, w, x, y, fO, fP, fQ int32
	var fR, fS, fT, o, fU, fV, fW int32
	z = 0
	ca = m.G1
	if ca == 2 {
		goto p
	}
	c = l0
	g = l1
	e = l2
	a4 = z
	ao = z
	a5 = z
	a6 = z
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
	O = a4
	A = a5
	p = a6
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
	bj = 0
	if base.B2i32(cE == bj)|base.B2i32(h == bj) != 0 {
		goto z
	}
	bv = ax
A:
	n = S
	d = bv
	bw = T
B:
	dp = m.G1
	if dp == 0 {
		goto C
	}
	aI = c
	s = bw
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
	aT = n
J:
	e3 = m.G1
	if e3 == 0 {
		goto K
	}
	ai = I
	aj = ag
	ak = aT
	aW = d
	aX = s
L:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	a3 = ai
N:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
	b8 = ak
P:
	b9 = b8
Q:
	fN = m.G1
	if fN == 0 {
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
	a4 = ch
	ao = ci
	a5 = cj
	a6 = ck
	goto q
a:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = y
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(o))) = t
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = p
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 28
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
	p = ap
	goto u
v:
	if O != 0 {
		ai = c
		aj = g
		ak = O
		aW = ao
		aX = A
		goto L
	}
	if c&3 == 0 {
		q = c
		goto b
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if cw == 0 {
		goto S
	}
	P = c + 1
	if P&3 == 0 {
		q = P
		goto b
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cx == 0 {
		B = P
		goto c
	}
	Q = c + 2
	if Q&3 == 0 {
		q = Q
		goto b
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cy == 0 {
		B = Q
		goto c
	}
	a7 = 3
	R = c + a7
	if R&a7 == 0 {
		q = R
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
	q = aq
b:
	a8 = q - 5
	a9 = q - 4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = 4
	bb = a8 + ba
	ar = a9 + ba
	bc = *(*int32)(unsafe.Add(a, uint32(ar)))
	bd = -2139062144
	if (16843008-bc|bc)&bd == bd {
		a8 = bb
		a9 = ar
		goto T
	}
	be = bb
	as = ar
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = 1
	bg = be + bf
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if cA != 0 {
		be = bg
		as = as + bf
		goto U
	}
	B = bg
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
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	bi = A - (aw+15)&-16
	m.G0 = bi
	n = aw
	d = bi
	bw = A
	goto B
Z:
	S = i
	ax = cD
	T = p + 12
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
	bh = i - 1
	if bh != 0 {
		i = bh
		goto ab
	}
	goto X
z:
	r = 0
	cF = m.G1
	if cF == 2 {
		goto ac
	}
	ay = T
	C = S
	az = r
	bk = r
	bl = r
	U = r
	V = r
ad:
	cR = m.G1
	if cR == 2 {
		goto ae
	}
	W = r
af:
	cY = m.G1
	if cY == 0 {
		goto ag
	}
	X = bk
	Y = bl
ah:
	c0 = m.G1
	if c0 == 0 {
		goto ai
	}
	Z = ay
aj:
	c2 = m.G1
	bn = 0
	if base.B2i32(c2 == bn)|base.B2i32(W == bn) != 0 {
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
	k = aa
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
	bv = bu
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
	bk = cM
	bl = cN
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
	l = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aG
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 28
	bu = 0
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
	bm = cZ - 16
	m.G0 = bm
	X = base.B2i32(0 <= C)
	Y = bm
	goto ah
ai:
	if X != 0 {
		D = ay
		goto an
	}
	c1 = *(*int32)(unsafe.Add(a, _consts[24]))
	Z = c1
	goto aj
ak:
	bo = 0
	m.StepsLeft = b - 1
	Fn5082(m, Z, 25357111, bo)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		aD = Z
		aE = X
		aF = U
		aG = V
		aH = bo
		goto d
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	m.StepsLeft = b - 1
	bp = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bp
	aa = bp
	goto ap
aq:
	bq = 0
	m.StepsLeft = b - 1
	c7 = Fn5644(m, aa, bq, 32794, 1610612736, bq, 16)
	a = m.M
	b = m.StepsLeft
	br = 1
	c8 = m.G1
	if c8 == br {
		aD = D
		aE = aa
		aF = U
		aG = V
		aH = br
		goto d
	}
	k = c7
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5654(m, k)
	a = m.M
	b = m.StepsLeft
	bs = k + 12
	da = 0
	*(*uint8)(unsafe.Add(a, uint32(bs))) = uint8(da)
	bt = k + 4
	*(*int64)(unsafe.Add(a, uint32(bt))) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	aA = bs
	aB = bt
	goto at
au:
	m.StepsLeft = b - 1
	dc = Fn5821(m, C)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		aD = D
		aE = k
		aF = aA
		aG = aB
		aH = 2
		goto d
	}
	aC = dc
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = C
	*(*int32)(unsafe.Add(a, uint32(aB))) = aC
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(az)
	m.G0 = Y + 16
	bu = aC
	goto e
C:
	if e != 0 {
		goto ax
	}
ay:
	ab = n + (e ^ -1)
	if ab == 0 {
		goto f
	}
	if ab == 0 {
		goto f
	}
	base.MemoryCopy(m, e+d, c+e+1, ab)
f:
	bx = n + d - 1
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(dq)
	aI = bx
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
	by = ac
	bz = ac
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
	aL = by
	aM = bz
aE:
	dL = m.G1
	bB = 0
	if base.B2i32(dL == bB)|base.B2i32(aJ == bB) != 0 {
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
	bJ = 1
	d3 = m.G1
	if d3 == bJ {
		t = aI
		u = g
		v = n
		w = d
		x = s
		y = bJ
		goto a
	}
	I = bI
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
	by = dz
	bz = dA
	goto aA
i:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = bH
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ad
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aL
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aM
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 20
	bI = 0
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
	bA = aK + 12
aQ:
	aL = aK
	aM = bA
	goto aE
aP:
	bA = 0
	goto aQ
aF:
	bC = 0
	m.StepsLeft = b - 1
	dM = Fn4254(m, ad, -1, aM, bC, ae, 7)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		bF = ae
		bG = F
		bH = bC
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
	Fn5149(m, ad, 25365027)
	a = m.M
	b = m.StepsLeft
	bD = 1
	dR = m.G1
	if dR == bD {
		bF = G
		bG = aN
		bH = bD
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
	bE = G
aS:
	bI = bE
	goto h
aR:
	bE = 1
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
	bL = 0
aW:
	if base.B2i32(ec == 0)|base.B2i32(bL == 0) != 0 {
		goto aX
	}
	bM = af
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
		v = n
		w = d
		x = s
		y = 2
		goto a
	}
	ag = bO
	goto H
aT:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 8
	d9 = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(bK)))
	eb = *(*int32)(unsafe.Add(a, uint32(bK)+4))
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
	bN = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = af
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = aO
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 8
	bO = 0
	goto j
aV:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 4
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bL = ej
	goto aW
aX:
	m.StepsLeft = b - 1
	ek = Fn7461(m, af, aO)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		goto a0
	}
	bM = ek
	goto aY
aZ:
	bO = bM
	goto j
I:
	bP = 0
	ey = m.G1
	if ey == 2 {
		goto a1
	}
	ah = I
	aQ = ag
	bQ = bP
a2:
	eG = m.G1
	if eG == 2 {
		goto a3
	}
	bR = bP
a4:
	eN = m.G1
	if eN == 0 {
		goto a5
	}
	aR = bQ
a6:
	eP = m.G1
	bS = 0
	if base.B2i32(eP == bS)|base.B2i32(bR == bS) != 0 {
		goto a7
	}
	bT = ah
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
		v = n
		w = d
		x = s
		y = 3
		goto a
	}
	aT = bU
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
	bQ = eF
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
	bU = 0
	goto k
a3:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bR = eM
	goto a4
a5:
	eO = *(*int32)(unsafe.Add(a, _consts[63]))
	aR = eO
	goto a6
a7:
	m.StepsLeft = b - 1
	eQ = Fn8665(m, aR, ah, aQ)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		goto ba
	}
	bT = eQ
	goto a8
a9:
	bU = bT
	goto k
K:
	aU = p + 12
	e4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if e4 == 0 {
		goto l
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(aU))) = bV
	if aV == bV {
		goto l
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aV+8)))
	bW = aV + 4
	e6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(bW))) = 0
	m.StepsLeft = b - 1
	Fn5846(m, e6, e5)
	a = m.M
	b = m.StepsLeft
l:
	b9 = aT
	goto Q
M:
	al = 0
	e8 = m.G1
	if e8 == 2 {
		goto bb
	}
	am = ai
	an = aj
	K = al
	bX = al
	bY = al
bc:
	fi = m.G1
	if fi == 2 {
		goto bd
	}
	aY = al
be:
	fp = m.G1
	if fp == 0 {
		goto bf
	}
	a0 = bX
	a1 = bY
bg:
	fr = m.G1
	b0 = 0
	if base.B2i32(fr == b0)|base.B2i32(aY == b0) != 0 {
		goto bh
	}
	L = an
bi:
	fu = m.G1
	if fu != 0 {
		goto bj
	}
	a2 = base.B2i32(K == 0)
bk:
	fv = m.G1
	if fv == 0 {
		goto bl
	}
bm:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(aY == 1) != 0 {
		goto bn
	}
bo:
	fy = m.G1
	if fy == 0 {
		goto bp
	}
m:
	fz = m.G1
	if fz == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fJ = m.G1
	if fJ == 1 {
		t = ai
		u = aj
		v = ak
		w = aW
		x = aX
		y = 4
		goto a
	}
	a3 = b7
	goto N
bb:
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb - 20
	fc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = *(*int32)(unsafe.Add(a, uint32(J)))
	fe = *(*int32)(unsafe.Add(a, uint32(J)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fh = *(*int32)(unsafe.Add(a, uint32(J)+4))
	am = fd
	an = fh
	K = fe
	bX = ff
	bY = fg
	goto bc
o:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = b6
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(N))) = am
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = b4
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = b5
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = a1
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 20
	b7 = 0
	goto n
bd:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 4
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	aY = fo
	goto be
bf:
	fq = m.G0
	aZ = fq - 16
	m.G0 = aZ
	if K != 0 {
		goto br
	}
	bZ = aZ + 12
bs:
	a0 = aZ
	a1 = bZ
	goto bg
br:
	bZ = 0
	goto bs
bh:
	b1 = 0
	m.StepsLeft = b - 1
	fs = Fn4254(m, am, -1, a1, b1, an, 7)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		b4 = an
		b5 = K
		b6 = b1
		goto o
	}
	L = fs
	goto bi
bj:
	a2 = K
	goto bk
bl:
	if a2 != 0 {
		goto m
	}
	if L != 2 {
		goto m
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn5149(m, am, 25365027)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	fx = m.G1
	if fx == b2 {
		b4 = L
		b5 = a2
		b6 = b2
		goto o
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	m.G0 = a0 + 16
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
	fL = Fn8705(m, a3, 3)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		t = a3
		u = aj
		v = ak
		w = aW
		x = aX
		y = 5
		goto a
	}
	b8 = fL
	goto P
R:
	m.G0 = p + 16
	m.StepsLeft = b
	return b9
}
func Fn9225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, az, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var d, l, J, f, g, j, q, Z, aa, aN, aO, aP, aQ, aR, aS, aT int32
	var n, aU, aV, ab, aW, i, A, aX, ac, K, aY, aZ, a0, a1, a2, B int32
	var a3, a4, a5, a6, L, C, ad, ae, a7, a8, a9, ba, bb, bc, bd, af int32
	var be, bf, N, ag, O, P, bg, ah, ai, bh, bi, aj, bj, bk, bl, bm int32
	var bn, bo, bp, D, bq, br, bs, ak, bt, o, bu, bv, bw, al, bx, c int32
	var by, bz, k, bA, am, bB, bC, p, bD, bE, an, ao, Q, E, F, bF int32
	var G, R, S, bG, bH, bI, ap, bJ, aq, bK, r, bL, ar, as, at, au int32
	var av, aw, ax, T, bM, U, V, W, X, Y, H, bN, bO, bP, s, t int32
	var u, v, w, x, y, z, bQ, bR, bS, bT, bU, bV, h, bW, bX, bY int32
	var ay int64
	I = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	d = l0
	l = l1
	J = l2
	f = l3
	g = l4
	j = l5
	q = l6
	Z = I
	aa = I
e:
	aN = m.G1
	if aN == 2 {
		goto f
	}
	n = I
g:
	aU = m.G1
	if aU == 0 {
		goto h
	}
	i = Z
	A = aa
i:
	aX = m.G1
	ac = 0
	if base.B2i32(aX == ac)|base.B2i32(n == ac) != 0 {
		goto j
	}
	o = A
k:
	bu = m.G1
	if bu|o != 0 {
		goto l
	}
	at = d
	au = l
	av = f
	aw = g
	ax = j
	T = 10
m:
	bM = m.G1
	if bM == 0 {
		goto n
	}
	U = at
	V = au
	W = av
	X = aw
	Y = ax
	H = T
b:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(n == 4) != 0 {
		goto o
	}
p:
	bP = m.G1
	if bP == 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 36
	aD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = aE
	l = aM
	J = aF
	f = aG
	g = aH
	j = aI
	q = aJ
	Z = aK
	aa = aL
	goto e
a:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = z
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = y
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 36
	m.StepsLeft = b
	return 0
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	n = aT
	goto g
h:
	aV = m.G0
	ab = aV - 16
	m.G0 = ab
	aW = *(*int32)(unsafe.Add(a, _consts[64]))
	i = ab
	A = aW
	goto i
j:
	K = 0
	aY = m.G1
	if aY == 2 {
		goto r
	}
	L = d
	C = A
	ad = K
	ae = K
s:
	a7 = m.G1
	if a7 == 2 {
		goto t
	}
	af = K
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	O = ad
	P = ae
w:
	bg = m.G1
	ah = 0
	if base.B2i32(bg == ah)|base.B2i32(af == ah) != 0 {
		goto x
	}
	aj = C
y:
	bj = m.G1
	if bj == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bt = m.G1
	if bt == 1 {
		s = d
		t = l
		u = f
		v = g
		w = j
		x = q
		y = A
		z = 0
		goto a
	}
	o = ak
	goto k
r:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 16
	a2 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	L = a3
	C = a4
	ad = a6
	ae = a5
	goto s
A:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ai
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(D))) = L
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = O
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 16
	ak = 0
	goto c
t:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	af = bd
	goto u
v:
	bf = m.G0
	N = bf - 16
	m.G0 = N
	ag = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ag
	O = ag
	P = N
	goto w
x:
	ai = 0
	m.StepsLeft = b - 1
	bh = Fn10895(m, O, L, C, ai)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto A
	}
	aj = bh
	goto y
z:
	m.G0 = P + 16
	ak = aj
	goto c
l:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(n == 1) != 0 {
		goto B
	}
	c = q
C:
	by = m.G1
	if by == 0 {
		goto D
	}
	k = l
E:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	p = j
G:
	bD = m.G1
	if bD == 0 {
		goto H
	}
	Q = d
	E = f
	F = g
I:
	bF = m.G1
	if bF == 0 {
		goto J
	}
	S = Q
K:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(n == 3) != 0 {
		goto L
	}
M:
	bI = m.G1
	if bI == 0 {
		goto N
	}
	ap = S
O:
	bJ = m.G1
	if bJ != 0 {
		goto P
	}
	aq = c + 20
	if F&1 == 0 {
		goto Q
	}
	r = aq
R:
	ay = 0
	*(*int64)(unsafe.Add(a, uint32(r))) = ay
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(r+20))) = 0
	bL = *(*int32)(unsafe.Add(a, uint32(r+24)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 12
	if bL != 0 {
		goto S
	}
	ar = 10
T:
	as = ar
U:
	at = ap
	au = k
	av = E
	aw = F
	ax = p
	T = as
	goto m
B:
	m.StepsLeft = b - 1
	bw = Fn9183(m, l, J, f, g, j, q)
	a = m.M
	b = m.StepsLeft
	al = 1
	bx = m.G1
	if bx == al {
		s = d
		t = l
		u = f
		v = g
		w = j
		x = q
		y = o
		z = al
		goto a
	}
	c = bw
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	bz = *(*int32)(unsafe.Add(a, _consts[64]))
	k = bz
	goto E
F:
	am = 1
	m.StepsLeft = b - 1
	bB = Fn10882(m, d, k, am, i)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == am {
		s = d
		t = k
		u = f
		v = g
		w = j
		x = c
		y = o
		z = 2
		goto a
	}
	p = bB
	goto G
H:
	if c&3 != 0 {
		U = d
		V = k
		W = f
		X = g
		Y = p
		H = c
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if bE&31 != 12 {
		U = d
		V = k
		W = f
		X = g
		Y = p
		H = c
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ao = an & -2
	Q = ao
	E = ao
	F = an
	goto I
J:
	G = Q
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 27866284 {
		ap = G
		goto O
	}
	R = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if R != 0 {
		G = R
		goto V
	}
	S = R
	goto K
L:
	m.StepsLeft = b - 1
	Fn5122(m, E, 27866284)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		s = S
		t = k
		u = E
		v = F
		w = p
		x = c
		y = o
		z = 3
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	as = c
	goto U
Q:
	bK = *(*int32)(unsafe.Add(a, uint32(aq)))
	r = bK
	goto R
S:
	ar = p
	goto T
n:
	m.G0 = i + 16
	m.StepsLeft = b
	return T
o:
	m.StepsLeft = b - 1
	Fn5123(m, H, 25231883)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		s = U
		t = V
		u = W
		v = X
		w = Y
		x = H
		y = o
		z = 4
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9270(m *base.Module, l0 int32) int32 {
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
	m.StepsLeft = b - 1
	aa = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aa
	aV = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	aW = Fn10829(m, aV)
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
	m.StepsLeft = b - 1
	ab = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ab
	aZ = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.StepsLeft = b - 1
	ac = Fn10853(m, aZ)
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
	a2 = Fn10002(m, A)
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
	S = 4418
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
	bn = Fn5293(m)
	a = m.M
	b = m.StepsLeft
	T = bn
	goto af
ag:
	m.StepsLeft = b - 1
	bp = Fn4916(m, D, P, Q, R, S, T)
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
	Fn9565(m, c)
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
	Fn9237(m, c, 4421, c)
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
	if H == 27866348 {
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
	Fn5122(m, s, 27866348)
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
	Fn9491(m, I)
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
	Fn5226(m, c)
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
	Fn5123(m, c, 25185331)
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
func Fn9282(m *base.Module, l0 int32) int32 {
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
	m.StepsLeft = b - 1
	aa = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aa
	aV = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	aW = Fn10829(m, aV)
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
	m.StepsLeft = b - 1
	ab = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ab
	aZ = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.StepsLeft = b - 1
	ac = Fn10853(m, aZ)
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
	a2 = Fn10002(m, A)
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
	S = 4418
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
	bn = Fn5293(m)
	a = m.M
	b = m.StepsLeft
	T = bn
	goto af
ag:
	m.StepsLeft = b - 1
	bp = Fn4916(m, D, P, Q, R, S, T)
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
	Fn9565(m, c)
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
	Fn9237(m, c, 4428, c)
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
	if H == 27866348 {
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
	Fn5122(m, s, 27866348)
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
	Fn9491(m, I)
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
	Fn5226(m, c)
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
	Fn5123(m, c, 25185331)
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
func Fn9303(m *base.Module, l0 int32, l1 int32) int32 {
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
	if C == 27866348 {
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
	Fn5122(m, B, 27866348)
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
	D = base.B2i32(a5 == 27866412)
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
	al = *(*int32)(unsafe.Add(a, _consts[5]))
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
		x = 28510452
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
	ai = 28511964
af:
	x = ai
	goto c
ad:
	x = 28510448
	goto c
ac:
	x = 28510444
	goto c
ae:
	ai = 28510380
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
	bx = *(*int32)(unsafe.Add(a, _consts[5]))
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
	bz = Fn9520(m, d)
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
	bD = Fn9575(m, j)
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
	bS = Fn9480(m, h, e)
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
	Fn5652(m, f, e)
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
	b0 = Fn9483(m, h, G)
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
	Fn5123(m, f, 25185331)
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
func Fn9581(m *base.Module, l0 int32, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var e, an, ao, ap, aq, ar, f, as, at, au, av, aw, ax, ay, c, b int32
	var B, C, D, E, F, az, aA, aB, aC, aD, aE, aF, q, aG, aH, G int32
	var H, aI, I, aJ, aK, J, aL, aM, K, aN, L, N, r, O, s, t int32
	var i, j, aO, P, Q, u, k, aP, R, v, aQ, S, aR, aS, l, aT int32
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
	t = D
	i = E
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
	D = aw
	E = av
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
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aj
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
	t = L
	i = L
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
	aR = Fn4607(m, b)
	a = m.M
	d = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		ai = u
		aj = k
		ak = i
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
	aU = *(*int32)(unsafe.Add(a, _consts[7]))
	if aU <= U {
		w = 0
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(U<<4)+uint32(_consts[8])))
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
	a2 = Fn4607(m, c)
	a = m.M
	d = m.StepsLeft
	aa = 1
	a3 = m.G1
	if a3 == aa {
		ai = n
		aj = y
		ak = o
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
	a5 = *(*int32)(unsafe.Add(a, _consts[7]))
	if a5 <= ad {
		A = 0
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ad<<4)+uint32(_consts[8])))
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
func Fn9626(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, b0, b1, b2, b3, b4, h, b5, b6, b7, b8, b9, ca, cb, cc, e int32
	var q, aS, aT, aU, aV, S, aW, cd, ce, cf, cg, ch, ci, cj, B, ck int32
	var as, aX, cl, aY, cm, c, C, d, T, U, cn, aZ, co, a0, a1, cp int32
	var cq, cr, cs, ct, a2, cu, cv, V, at, cw, cx, cy, cz, cA, cB, cC int32
	var a3, cD, cE, cF, a4, a5, au, a6, a7, av, cG, a8, cH, cI, a9, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, ba, cR, cS, cT, bb, cU, r, cV, W int32
	var cW, D, s, cX, aw, cY, cZ, c0, c1, c2, t, c3, c4, c5, c6, c7 int32
	var c8, X, ax, u, ay, bc, bd, c9, da, db, dc, dd, de, df, be, dg int32
	var bf, az, E, dh, aA, v, bg, di, Y, bh, dj, bi, bj, aB, dk, bk int32
	var dl, dm, bl, dn, aC, do, dp, dq, dr, ds, dt, du, dv, w, dw, dx int32
	var dy, aD, bm, dz, Z, dA, bn, dB, aE, dC, dD, dE, dF, dG, F, dH int32
	var dI, dJ, dK, dL, i, j, G, k, bo, dM, dN, dO, dP, dQ, dR, dS int32
	var bp, dT, bq, br, x, dU, aa, bs, dV, bt, bu, bv, bw, dW, aF, dX int32
	var bx, by, dY, dZ, d0, bz, aG, aH, d1, bA, d2, bB, ab, d3, d4, d5 int32
	var d6, d7, d8, d9, H, ea, eb, ec, aI, ed, aJ, ee, l, ac, aK, ad int32
	var aL, ef, ae, bC, eg, bD, I, bE, bF, J, eh, bG, K, bH, bI, L int32
	var ei, aM, N, bJ, bK, O, ej, bL, bM, f, g, n, ek, af, aN, el int32
	var bN, bO, bP, bQ, aO, aP, ag, y, z, ah, bR, em, bS, bT, bU, A int32
	var en, aQ, ai, aj, aR, eo, bV, ep, bW, eq, er, es, bX, bY, et, eu int32
	var bZ, ak, P, ev, Q, R, ew, ex, al, am, an, ao, ap, aq, ar, ey int32
	var ez, eA, eB, eC, eD, o, eE, eF, eG int32
	p = 0
	b0 = m.G1
	if b0 == 2 {
		goto q
	}
	e = l0
	q = l1
	aS = p
	aT = p
	aU = p
	aV = p
	S = p
	aW = p
r:
	cd = m.G1
	if cd == 2 {
		goto s
	}
	B = p
t:
	ck = m.G1
	if ck == 0 {
		goto u
	}
	c = aS
	C = aT
	d = aU
	T = aV
	U = aW
v:
	cn = m.G1
	if C != 0 {
		goto w
	}
	aZ = 1
x:
	if aZ == 0 {
		l = e
		ac = q
		aK = C
		ad = T
		aL = S
		goto j
	}
	co = m.G1
	a0 = 0
	if base.B2i32(co == a0)|base.B2i32(B == a0) != 0 {
		goto y
	}
	r = S
z:
	cV = m.G1
	if cV == 0 {
		goto A
	}
	D = C
	s = T
B:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(B == 1) != 0 {
		goto C
	}
	Z = q
D:
	dA = m.G1
	if Z != 0 {
		goto E
	}
	bn = 1
F:
	if bn == 0 {
		ak = c
		P = D
		goto f
	}
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(B == 2) != 0 {
		goto G
	}
	aJ = e
H:
	ee = m.G1
	if ee == 0 {
		goto I
	}
	l = aJ
	ac = Z
	aK = D
	ad = s
	aL = r
j:
	ef = m.G1
	if ef == 0 {
		goto J
	}
	ai = ac
	aj = c
	aR = aK
K:
	eo = m.G1
	if aj != 0 {
		goto L
	}
	bV = 1
M:
	if bV != 0 {
		goto N
	}
	bY = ai
O:
	et = m.G1
	if et == 0 {
		goto P
	}
	bZ = aR
Q:
	ak = aj
	P = bZ
f:
	ev = m.G1
	if ev == 0 {
		goto R
	}
	Q = ak
	R = P
c:
	ew = m.G1
	if ew == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 32
	b4 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = b5
	q = cc
	aS = b6
	aT = b7
	aU = b8
	aV = b9
	S = cb
	aW = ca
	goto r
d:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = ar
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = aq
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 32
	m.StepsLeft = b
	return 0
s:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	B = cj
	goto t
u:
	as = e + 16
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if aX&8192 != 0 {
		goto T
	}
	aY = as
U:
	cm = *(*int32)(unsafe.Add(a, uint32(e+12)))
	c = aY
	C = base.B2i32(uint32(aX&532676608) < 12582912)
	d = cm
	T = 1
	U = as
	goto v
T:
	cl = *(*int32)(unsafe.Add(a, uint32(as)))
	aY = cl
	goto U
w:
	aZ = cn
	goto x
y:
	a1 = 0
	cp = m.G1
	if cp == 2 {
		goto V
	}
	V = e
	at = a1
W:
	cw = m.G1
	if cw == 2 {
		goto X
	}
	a3 = a1
Y:
	cD = m.G1
	cE = m.G1
	if cE != 0 {
		goto Z
	}
	cF = *(*int32)(unsafe.Add(a, uint32(V)))
	a4 = 127
	a5 = int32(uint32(cF)>>22) & a4
	au = a5
	a6 = base.B2i32(a5 != a4)
aa:
	if a6 != 0 {
		goto ab
	}
	a7 = 1
ac:
	av = 0
	cG = m.G1
	if base.B2i32(cG == av)|base.B2i32(a3 == av) != 0 {
		goto ad
	}
	a8 = av
ae:
	if a8 != 0 {
		goto af
	}
	a9 = au
ag:
	cJ = m.G1
	if cJ == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cU = m.G1
	if cU == 1 {
		al = e
		am = q
		an = c
		ao = C
		ap = T
		aq = S
		ar = 0
		goto d
	}
	r = bb
	goto z
V:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 8
	ct = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(ct)))
	cu = *(*int32)(unsafe.Add(a, uint32(a2)))
	cv = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	V = cu
	at = cv
	goto W
ai:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = V
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = au
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	bb = 0
	goto k
X:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	a3 = cC
	goto Y
Z:
	au = at
	a6 = at
	goto aa
ab:
	a7 = cD
	goto ac
ad:
	a8 = a7
	goto ae
af:
	m.StepsLeft = b - 1
	cH = Fn4607(m, V)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto ai
	}
	a9 = cH
	goto ag
ah:
	m.StepsLeft = b - 1
	cK = Fn4614(m, a9)
	a = m.M
	b = m.StepsLeft
	bb = cK
	goto k
A:
	W = *(*int32)(unsafe.Add(a, uint32(r+12)))
	cW = base.B2i32(W < 2)
	if W < 2 {
		l = e
		ac = q
		aK = cW
		ad = W
		aL = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 1
	D = 0
	s = W
	goto B
C:
	aw = 0
	cY = m.G1
	if cY == 2 {
		goto aj
	}
	X = c
	ax = d
	u = s
	ay = r
	bc = aw
	bd = aw
ak:
	c9 = m.G1
	if c9 == 2 {
		goto al
	}
	be = aw
am:
	dg = m.G1
	if dg == 0 {
		goto an
	}
	az = ax
	E = bd
ao:
	dh = m.G1
	if dh == 0 {
		goto ap
	}
	aA = bc
aq:
	v = X
	bg = az
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	di = m.G1
	if di == 0 {
		goto as
	}
	aB = bg
at:
	dk = m.G1
	bk = 0
	if base.B2i32(dk == bk)|base.B2i32(be == bk) != 0 {
		goto au
	}
	bl = aB
av:
	dn = m.G1
	if dn == 0 {
		goto aw
	}
l:
	dp = m.G1
	if dp == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bm = 1
	dz = m.G1
	if dz == bm {
		al = e
		am = q
		an = c
		ao = D
		ap = s
		aq = r
		ar = bm
		goto d
	}
	Z = aD
	goto D
aj:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 24
	c2 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(t)))
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+20))
	X = c3
	ax = c4
	u = c5
	ay = c6
	bc = c8
	bd = c7
	goto ak
ay:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = aA
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 24
	aD = 0
	goto g
al:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	be = df
	goto am
an:
	bf = X + ax
	az = base.B2i32(uint32(bf) < uint32(X+u))
	E = bf
	goto ao
ap:
	if az != 0 {
		goto l
	}
	aA = u + 1
	goto aq
as:
	Y = v
	bh = aA
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if dj != 0 {
		goto aA
	}
	bi = 1
	bj = bh - bi
	if 2 <= bj {
		Y = Y + bi
		bh = bj
		goto az
	}
	aD = v
	goto g
aA:
	aB = Y
	goto at
au:
	m.StepsLeft = b - 1
	dl = Fn4650(m, v, E, ay)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		goto ay
	}
	bl = dl
	goto av
aw:
	aC = v + bl
	do = base.B2i32(uint32(u+aC) <= uint32(E))
	if uint32(u+aC) <= uint32(E) {
		v = aC
		bg = do
		goto ar
	}
	goto l
ax:
	aD = 0
	goto g
E:
	bn = dA
	goto F
G:
	aE = 0
	dC = m.G1
	if dC == 2 {
		goto aB
	}
	i = e
	j = c
	G = d
	k = s
	bo = aE
aC:
	dM = m.G1
	if dM == 2 {
		goto aD
	}
	bp = aE
aE:
	dT = m.G1
	if dT == 0 {
		goto aF
	}
	br = aE
	x = bo
aG:
	dU = m.G1
	if dU == 0 {
		goto aH
	}
	aF = j
aI:
	dX = m.G1
	bx = 0
	if base.B2i32(dX == bx)|base.B2i32(bp == bx) != 0 {
		goto aJ
	}
aK:
	dZ = m.G1
	if dZ == 0 {
		goto aL
	}
	bz = x
aM:
	aG = aF
	aH = bz
m:
	d1 = m.G1
	if d1 == 0 {
		goto aN
	}
	bB = aG
aO:
	ab = bB
h:
	d3 = m.G1
	if d3 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ed = m.G1
	if ed == 1 {
		al = e
		am = Z
		an = c
		ao = D
		ap = s
		aq = r
		ar = 2
		goto d
	}
	aJ = aI
	goto H
aB:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 20
	dG = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(F)))
	dI = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(F)+16))
	i = dH
	j = dI
	G = dJ
	k = dK
	bo = dL
	goto aC
aQ:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = by
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(H))) = i
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = x
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 20
	aI = 0
	goto i
aD:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	bp = dS
	goto aE
aF:
	bq = *(*int32)(unsafe.Add(a, uint32(i)))
	br = base.B2i32(bq&8192 == 0)
	x = bq
	goto aG
aH:
	if br != 0 {
		goto e
	}
	if i == 0 {
		goto e
	}
	if i&3 != 0 {
		goto e
	}
	if x&1073745920 == 0 {
		goto e
	}
	if k <= 0 {
		aG = j
		aH = x
		goto m
	}
	aa = j + G
	bs = k + 1
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if dV != 0 {
		goto aS
	}
	bt = 1
	bu = aa + bt
	bv = bs - bt
	if 2 <= bv {
		aa = bu
		bs = bv
		goto aR
	}
	aG = bu
	aH = x
	goto m
aS:
	aF = aa
	goto aI
e:
	bw = j + G
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(dW)
	if k < 2 {
		ab = j
		goto h
	}
	if k == 0 {
		ab = j
		goto h
	}
	base.MemoryFill(m, bw, int32(0), k)
	aI = j
	goto i
aJ:
	by = 0
	m.StepsLeft = b - 1
	Fn9511(m, i, G, by, k)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aQ
	}
	goto aK
aL:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)))
	bz = d0
	goto aM
aN:
	bA = i + 16
	if aH&8192 == 0 {
		ab = bA
		goto h
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = d2
	goto aO
aP:
	aI = ab
	goto i
I:
	m.StepsLeft = b
	return aJ
J:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae
	if c == ae {
		ak = c
		P = ae
		goto f
	}
	bC = 0
	if c&3 == bC {
		goto n
	}
	if d == 0 {
		goto n
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if eg == 0 {
		goto aT
	}
	bD = 1
	I = d - bD
	bE = 0
	bF = base.B2i32(I != bE)
	J = c + bD
	if J&3 == bE {
		f = J
		g = I
		n = bF
		goto a
	}
	if I == 0 {
		f = J
		g = I
		n = bF
		goto a
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if eh == 0 {
		y = J
		z = I
		goto b
	}
	bG = 2
	K = d - bG
	bH = 0
	bI = base.B2i32(K != bH)
	L = c + bG
	if L&3 == bH {
		f = L
		g = K
		n = bI
		goto a
	}
	if K == 0 {
		f = L
		g = K
		n = bI
		goto a
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if ei == 0 {
		y = L
		z = K
		goto b
	}
	aM = 3
	N = d - aM
	bJ = 0
	bK = base.B2i32(N != bJ)
	O = c + aM
	if O&aM == bJ {
		f = O
		g = N
		n = bK
		goto a
	}
	if N == 0 {
		f = O
		g = N
		n = bK
		goto a
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ej == 0 {
		y = O
		z = N
		goto b
	}
	bL = 4
	bM = d - bL
	f = c + bL
	g = bM
	n = base.B2i32(bM != 0)
a:
	if n == 0 {
		goto o
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ek == 0 {
		aP = f
		ag = g
		goto p
	}
	if uint32(g) < 4 {
		aP = f
		ag = g
		goto p
	}
	af = f
	aN = g
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = *(*int32)(unsafe.Add(a, uint32(af)))
	bN = el ^ 0
	bO = -2139062144
	if (16843008-bN|bN)&bO != bO {
		y = af
		z = aN
		goto b
	}
	bP = 4
	bQ = af + bP
	aO = aN - bP
	if 3 < uint32(aO) {
		af = bQ
		aN = aO
		goto aU
	}
	aP = bQ
	ag = aO
p:
	if ag == 0 {
		goto o
	}
	y = aP
	z = ag
b:
	ah = y
	bR = z
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if 0 == em {
		goto aW
	}
	bS = 1
	bT = bR - bS
	if bT != 0 {
		ah = ah + bS
		bR = bT
		goto aV
	}
o:
	bU = 0
aX:
	if bU != 0 {
		ak = c
		P = ae
		goto f
	}
	A = c + d
	en = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if en == 0 {
		goto aY
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aQ&8192 == 0 {
		Q = c
		R = A
		goto c
	}
	if l == 0 {
		Q = c
		R = A
		goto c
	}
	if l&3 != 0 {
		Q = c
		R = A
		goto c
	}
	if aQ&1073745920 == 0 {
		Q = c
		R = A
		goto c
	}
	ai = aQ
	aj = base.B2i32(ad <= 0)
	aR = A
	goto K
n:
	f = c
	g = d
	n = base.B2i32(d != bC)
	goto a
aT:
	y = c
	z = d
	goto b
aW:
	bU = ah
	goto aX
aY:
	m.StepsLeft = b
	return c
L:
	bV = eo
	goto M
N:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(B == 3) != 0 {
		goto aZ
	}
a0:
	er = m.G1
	if er != 0 {
		goto a1
	}
	es = *(*int32)(unsafe.Add(a, uint32(l)))
	bX = es
a2:
	bY = bX
	goto O
aZ:
	bW = 1
	m.StepsLeft = b - 1
	Fn9511(m, l, d, 0, bW)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == bW {
		al = l
		am = ai
		an = aj
		ao = aR
		ap = ad
		aq = aL
		ar = 3
		goto d
	}
	goto a0
a1:
	bX = ai
	goto a2
P:
	if bY&8192 != 0 {
		eu = *(*int32)(unsafe.Add(a, uint32(U)))
		bZ = eu
		goto Q
	}
	m.StepsLeft = b
	return U
R:
	m.StepsLeft = b
	return P
S:
	ex = 0
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(ex)
	m.StepsLeft = b
	return Q
}
func Fn9654(m *base.Module, l0 int32, l1 int32) int32 {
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
	a7 = Fn4607(m, i)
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
	ba = *(*int32)(unsafe.Add(a, _consts[7]))
	if ba <= ao {
		J = 0
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ao<<4)+uint32(_consts[8])))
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
	bl = Fn9653(m, i, c, P, h, 1048576)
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
	bt = Fn4654(m, o, e)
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
	bB = Fn9653(m, i, l, t, h, 2097152)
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
func Fn10019(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aC, aD, aE, aF, aG, w, aH, aI, aJ, aK, d, T, U, V, aL int32
	var aM, aN, aO, aP, aQ, aR, h, aS, aT, W, X, c, x, f, aU, y int32
	var aV, Y, aW, z, H, I, aX, Z, aa, aY, aZ, a0, a1, a2, a3, a4 int32
	var g, a5, a6, a7, a8, a9, ba, bb, ab, bc, ac, bd, be, bf, ad, bg int32
	var bh, ae, af, bi, bj, bk, bl, bm, bn, ag, bo, bp, bq, br, bs, ah int32
	var bt, i, bu, ai, j, e, bv, bw, aj, bx, ak, by, s, bz, bA, bB int32
	var k, bC, A, bD, B, al, J, K, bE, am, bF, bG, bH, bI, bJ, an int32
	var bK, bL, L, C, bM, bN, bO, bP, bQ, bR, bS, ao, bT, bU, ap, bV int32
	var aq, bW, bX, bY, bZ, b0, b1, b2, b3, ar, b4, b5, b6, b7, b8, N int32
	var l, b9, as, at, au, t, n, u, ca, av, D, O, cb, cc, E, cd int32
	var ce, cf, P, Q, R, cg, aw, ch, ci, cj, ck, cl, ax, cm, cn, S int32
	var F, co, cp, cq, cr, cs, ct, cu, ay, cv, cw, az, cx, aA, cy, cz int32
	var cA, cB, cC, cD, cE, cF, aB, cG, cH, cI, cJ, cK, o, p, q, r int32
	var cL, cM, cN, cO, cP, cQ, G, cR, cS, cT int32
	v = 0
	aC = m.G1
	if aC == 2 {
		goto g
	}
	d = l0
	T = v
	U = v
	V = v
h:
	aL = m.G1
	if aL == 2 {
		goto i
	}
	h = v
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	c = T
	x = U
	f = V
l:
	aU = m.G1
	if aU == 0 {
		goto m
	}
	y = x
n:
	aV = m.G1
	if aV == 0 {
		goto o
	}
	I = y
p:
	aX = m.G1
	Z = 0
	if base.B2i32(aX == Z)|base.B2i32(h == Z) != 0 {
		goto q
	}
	i = I
r:
	bu = m.G1
	if bu == 0 {
		goto s
	}
	ai = c
t:
	j = ai
	e = i
u:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	ak = d
w:
	by = m.G1
	if by == 0 {
		goto x
	}
	s = ak
y:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	k = j
A:
	bC = m.G1
	if bC == 0 {
		goto B
	}
	A = s
C:
	bD = m.G1
	if bD == 0 {
		goto D
	}
	J = A
	K = k
E:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
G:
	b8 = m.G1
	if b8 == 0 {
		goto H
	}
	N = J
	l = K
I:
	b9 = m.G1
	if b9 == 0 {
		goto J
	}
	au = N
K:
	t = au
	n = l
	u = e
b:
	ca = m.G1
	if ca == 0 {
		goto L
	}
	av = t
	D = n
	O = u
M:
	cb = m.G1
	if cb == 0 {
		goto N
	}
	E = av
O:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
Q:
	cf = m.G1
	if cf == 0 {
		goto R
	}
	P = E
	Q = D
	R = O
c:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
T:
	cK = m.G1
	if cK == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	aI = *(*int32)(unsafe.Add(a, uint32(w)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	d = aH
	T = aK
	U = aI
	V = aJ
	goto h
a:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = r
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = o
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = f
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 16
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
	h = aR
	goto j
k:
	aT = m.G0
	W = aT - 16
	m.G0 = W
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	c = X
	x = base.B2i32(X&255 == 14)
	f = W
	goto l
m:
	if x != 0 {
		t = d
		n = c
		u = x
		goto b
	}
	y = base.B2i32(c == 0)
	goto n
o:
	if y != 0 {
		H = y
		goto d
	}
	Y = c & 3
	if Y != 0 {
		H = Y
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	z = aW&31 - 5
	switch z {
	case 0:
		j = c
		e = z
		goto u
	default:
		H = z
	case 15:
		t = d
		n = c
		u = z
		goto b
	}
d:
	I = H
	goto p
q:
	aa = 0
	aY = m.G1
	if aY == 2 {
		goto V
	}
	g = c
W:
	a5 = m.G1
	if a5 == 2 {
		goto X
	}
	ab = aa
Y:
	bc = m.G1
	if bc != 0 {
		goto Z
	}
	ac = base.B2i32(g == 0)
aa:
	bd = m.G1
	if bd == 0 {
		goto ab
	}
ac:
	bf = m.G1
	ad = 0
	if base.B2i32(bf == ad)|base.B2i32(ab == ad) != 0 {
		goto ad
	}
	ae = g
ae:
	af = ae
af:
	bi = m.G1
	if bi == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bt = m.G1
	if bt == 1 {
		o = d
		p = c
		q = I
		r = 0
		goto a
	}
	i = ah
	goto r
V:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	g = a4
	goto W
ah:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + ag
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = g
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + ag
	ah = 0
	goto e
X:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ab = bb
	goto Y
Z:
	ac = aa
	goto aa
ab:
	if ac != 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if be&31 == 5 {
		af = g
		goto af
	}
f:
	goto ac
ad:
	m.StepsLeft = b - 1
	bg = Fn7671(m, g, 5, 25250751, 3377)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		goto ah
	}
	ae = bg
	goto ae
ag:
	ah = af
	goto e
s:
	if i == 2 {
		av = d
		D = c
		O = i
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	ai = i
	goto t
v:
	m.StepsLeft = b - 1
	bw = Fn9983(m, j, 0)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bx = m.G1
	if bx == aj {
		o = d
		p = j
		q = e
		r = aj
		goto a
	}
	ak = bw
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	s = f + 8 | 1
	goto y
z:
	m.StepsLeft = b - 1
	bA = Fn9498(m, 28476872, s)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		o = s
		p = j
		q = e
		r = 2
		goto a
	}
	k = bA
	goto A
B:
	if k != 0 {
		A = base.B2i32(k&1 == 0)
		goto C
	}
	t = s
	n = 2
	u = e
	goto b
D:
	if A != 0 {
		N = A
		l = k
		goto I
	}
	B = *(*int32)(unsafe.Add(a, uint32(k&-2)))
	al = base.B2i32(B&255 == 14)
	if B&255 == 14 {
		t = al
		n = B
		u = e
		goto b
	}
	J = al
	K = B
	goto E
F:
	am = 0
	bF = m.G1
	if bF == 2 {
		goto ai
	}
	L = 25237038
	C = am
aj:
	bM = m.G1
	if bM == 2 {
		goto ak
	}
	ao = am
al:
	bT = m.G1
	if bT == 0 {
		goto am
	}
an:
	bV = m.G1
	aq = 0
	if base.B2i32(bV == aq)|base.B2i32(ao == aq) != 0 {
		goto ao
	}
ap:
	bX = m.G1
	if bX == 0 {
		goto aq
	}
ar:
	b7 = m.G1
	if b7 == 1 {
		o = J
		p = K
		q = e
		r = 3
		goto a
	}
	goto G
ai:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 8
	bJ = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(an)))
	bL = *(*int32)(unsafe.Add(a, uint32(an)+4))
	L = bK
	C = bL
	goto aj
as:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = L
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = C
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 8
	goto ar
ak:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ao = bS
	goto al
am:
	bU = m.G0
	ap = bU - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = C
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5110(m, L, C)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto as
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5113(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if l&2 != 0 {
		P = N
		Q = l
		R = e
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	at = base.B2i32(as&31 != 20)
	if as&31 != 20 {
		P = at
		Q = l
		R = e
		goto c
	}
	au = at
	goto K
L:
	m.G0 = f + 16
	m.StepsLeft = b
	return n
N:
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	cc = *(*int32)(unsafe.Add(a, _consts[4]))
	E = cc
	goto O
P:
	m.StepsLeft = b - 1
	Fn5082(m, E, 25250694, f)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		o = E
		p = D
		q = O
		r = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aw = 0
	ch = m.G1
	if ch == 2 {
		goto at
	}
	S = 25237038
	F = aw
au:
	co = m.G1
	if co == 2 {
		goto av
	}
	ay = aw
aw:
	cv = m.G1
	if cv == 0 {
		goto ax
	}
ay:
	cx = m.G1
	aA = 0
	if base.B2i32(cx == aA)|base.B2i32(ay == aA) != 0 {
		goto az
	}
aA:
	cz = m.G1
	if cz == 0 {
		goto aB
	}
aC:
	cJ = m.G1
	if cJ == 1 {
		o = P
		p = Q
		q = R
		r = 5
		goto a
	}
	goto T
at:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 8
	cl = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(ax)))
	cn = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	S = cm
	F = cn
	goto au
aD:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = S
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = F
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	goto aC
av:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	ay = cu
	goto aw
ax:
	cw = m.G0
	az = cw - 16
	m.G0 = az
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = F
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5110(m, S, F)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto aD
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5113(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, aU, aV, aW, aX, aY, j, aZ, a0, a1, a2, a3, a4, e, f, p int32
	var O, ah, ai, a5, a6, a7, a8, a9, ba, bb, k, bc, bd, aj, B, g int32
	var be, C, ak, D, q, c, bf, al, P, bg, am, Q, bh, bi, bj, bk int32
	var bl, R, bm, bn, bo, r, an, ao, bp, bq, br, bs, bt, bu, bv, ap int32
	var bw, aq, bx, E, F, by, ar, S, bz, bA, h, bB, T, as, bC, at int32
	var au, bD, bE, bF, bG, bH, bI, U, bJ, bK, bL, av, bM, G, bN, V int32
	var bO, H, s, W, X, I, aw, t, J, l, bP, u, bQ, Y, bR, bS int32
	var v, bT, ax, bU, bV, bW, bX, bY, bZ, b0, d, b1, b2, b3, b4, b5 int32
	var b6, b7, ay, b8, az, b9, ca, cb, aA, cc, cd, aB, aC, ce, cf, cg int32
	var ch, ci, cj, aD, ck, cl, cm, cn, co, aE, cp, n, cq, aF, cr, aG int32
	var aH, Z, aa, K, cs, ab, ac, ad, ct, aI, cu, cv, cw, cx, cy, cz int32
	var cA, aJ, cB, cC, cD, cE, cF, cG, cH, aK, cI, cJ, ae, cK, aL, aM int32
	var cL, cM, cN, cO, cP, cQ, cR, aN, cS, cT, cU, cV, cW, cX, cY, i int32
	var aO, aP, cZ, c0, aQ, w, L, c1, aR, af, c2, aS, aT, ag, c3, c4 int32
	var c5, x, y, z, A, c6, c7, c8, c9, da, db, o, dc, dd, de int32
	N = 0
	aU = m.G1
	if aU == 2 {
		goto k
	}
	e = l0
	f = l1
	p = l2
	O = l3
	ah = N
	ai = N
l:
	a5 = m.G1
	if a5 == 2 {
		goto m
	}
	k = N
n:
	bc = m.G1
	if bc == 0 {
		goto o
	}
	B = ah
	g = ai
p:
	be = m.G1
	if be == 0 {
		goto q
	}
	D = e
	q = f
	c = B
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	P = D
t:
	bg = m.G1
	am = 0
	if base.B2i32(bg == am)|base.B2i32(k == am) != 0 {
		goto u
	}
	G = P
v:
	bN = m.G1
	if bN == 0 {
		goto w
	}
	V = G
c:
	bO = m.G1
	if bO == 0 {
		goto x
	}
	t = V
	J = q
	l = c
d:
	bP = m.G1
	if bP == 0 {
		goto y
	}
	u = J
z:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(k == 1) != 0 {
		goto A
	}
	v = t
B:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
	n = u
D:
	cq = m.G1
	if cq != 0 {
		goto E
	}
	if n == 2 {
		i = v
		aO = n
		aP = l
		goto F
	}
	m.StepsLeft = b - 1
	aF = Fn4040(m, n, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	m.StepsLeft = b - 1
	cr = Fn4040(m, n, 1)
	a = m.M
	b = m.StepsLeft
	aG = aF
	aH = cr
G:
	Z = aG
	aa = l
	K = aH
e:
	cs = m.G1
	if cs == 0 {
		goto H
	}
	ab = Z
	ac = K
	ad = aa
I:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(k == 3) != 0 {
		goto J
	}
K:
	cY = m.G1
	if cY == 0 {
		goto L
	}
	i = ab
	aO = ac
	aP = ad
F:
	cZ = m.G1
	if cZ == 0 {
		goto M
	}
	ag = aO
N:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(k == 4) != 0 {
		goto O
	}
P:
	c5 = m.G1
	if c5 == 0 {
		goto Q
	}
	m.StepsLeft = b
	return
k:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 24
	aY = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	e = aZ
	f = a4
	p = a0
	O = a1
	ah = a2
	ai = a3
	goto l
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = A
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = g
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 24
	m.StepsLeft = b
	return
m:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	k = bb
	goto n
o:
	bd = m.G0
	aj = bd - 32
	m.G0 = aj
	B = base.B2i32(f&1 == 0)
	g = aj
	goto p
q:
	if B != 0 {
		t = e
		J = f
		l = B
		goto d
	}
	C = f >> 1
	if C == 0 {
		ab = e
		ac = f
		ad = C
		goto I
	}
	if e&1 == 0 {
		t = e
		J = f
		l = C
		goto d
	}
	ak = e >> 1
	D = base.B2i32(ak != -1073741824)
	q = ak
	c = C
	goto r
s:
	if D != 0 {
		V = D
		goto c
	}
	al = base.B2i32(c != -1)
	if c != -1 {
		V = al
		goto c
	}
	P = al
	goto t
u:
	Q = 0
	bh = m.G1
	if bh == 2 {
		goto R
	}
	r = 1073741824
	an = Q
	ao = Q
S:
	bp = m.G1
	if bp == 2 {
		goto T
	}
	ap = Q
U:
	bw = m.G1
	if bw == 0 {
		goto V
	}
	E = an
	F = ao
W:
	by = m.G1
	ar = 0
	if base.B2i32(by == ar)|base.B2i32(ap == ar) != 0 {
		goto X
	}
	h = E
Y:
	bB = m.G1
	if bB == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bM = m.G1
	if bM == 1 {
		x = P
		y = q
		z = c
		A = 0
		goto a
	}
	G = av
	goto v
R:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 12
	bl = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	bn = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(R)+8))
	r = bm
	an = bn
	ao = bo
	goto S
aa:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(U))) = r
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = F
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 12
	av = 0
	goto f
T:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ap = bv
	goto U
V:
	aq = r >> 31
	bx = *(*int32)(unsafe.Add(a, _consts[16]))
	E = bx
	F = aq ^ r - aq
	goto W
X:
	S = 1
	m.StepsLeft = b - 1
	bz = Fn4220(m, E, S, S)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == S {
		goto aa
	}
	h = bz
	goto Y
Z:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if T&16384 != 0 {
		goto ab
	}
	bC = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = F
	at = T
	au = 1
ac:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = au
	if r < 0 {
		goto ad
	}
ae:
	av = h
	goto f
ab:
	as = T&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	at = as
	au = F
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(h))) = at & -8193
	goto ae
w:
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	Z = G
	aa = c
	K = 1
	goto e
x:
	H = base.I32_div_s(q, c)
	s = q - c*H
	if 0 < c {
		goto af
	}
	if s <= 0 {
		W = H
		X = s
		goto g
	}
ag:
	W = H - 1
	X = s + c
g:
	I = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = W<<(uint(I)%32) | I
	aw = X << (uint(I) % 32)
	Z = aw
	aa = c
	K = aw | I
	goto e
af:
	if s < 0 {
		goto ag
	}
	W = H
	X = s
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = J
	u = g + 16
	goto z
A:
	Y = 1
	m.StepsLeft = b - 1
	bR = Fn10882(m, t, 3713, Y, u)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == Y {
		x = t
		y = u
		z = l
		A = Y
		goto a
	}
	v = bR
	goto B
C:
	ax = 0
	bU = m.G1
	if bU == 2 {
		goto ah
	}
	d = v
ai:
	b1 = m.G1
	if b1 == 2 {
		goto aj
	}
	ay = ax
ak:
	b8 = m.G1
	if b8 != 0 {
		goto al
	}
	az = base.B2i32(d == 0)
am:
	b9 = m.G1
	if b9 == 0 {
		goto an
	}
ao:
	cb = m.G1
	aA = 0
	if base.B2i32(cb == aA)|base.B2i32(ay == aA) != 0 {
		goto ap
	}
	aB = d
aq:
	aC = aB
ar:
	ce = m.G1
	if ce == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cp = m.G1
	if cp == 1 {
		x = v
		y = u
		z = l
		A = 2
		goto a
	}
	n = aE
	goto D
ah:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	d = b0
	goto ai
at:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = 0
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aD = 4
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + aD
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = d
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + aD
	aE = 0
	goto h
aj:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	ay = b7
	goto ak
al:
	az = ax
	goto am
an:
	if az != 0 {
		goto i
	}
	if d&3 != 0 {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if ca&31 == 7 {
		aC = d
		goto ar
	}
i:
	goto ao
ap:
	m.StepsLeft = b - 1
	cc = Fn7671(m, d, 7, 25170098, 3361)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		goto at
	}
	aB = cc
	goto aq
as:
	aE = aC
	goto h
E:
	aG = v
	aH = n
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(O))) = K
	m.G0 = g + 32
	m.StepsLeft = b
	return
J:
	aI = 0
	cu = m.G1
	if cu == 2 {
		goto au
	}
	aJ = aI
av:
	cB = m.G1
	if cB == 2 {
		goto aw
	}
	aK = aI
ax:
	cI = m.G1
	if cI == 0 {
		goto ay
	}
	ae = aJ
az:
	cK = m.G1
	aL = 0
	if base.B2i32(cK == aL)|base.B2i32(aK == aL) != 0 {
		goto aA
	}
aB:
	cM = m.G1
	if cM == 0 {
		goto aC
	}
aD:
	cX = m.G1
	if cX == 1 {
		x = ab
		y = ac
		z = ad
		A = 3
		goto a
	}
	goto K
au:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	aJ = cA
	goto av
aE:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = aM
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + aN
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = ae
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + aN
	goto aD
aw:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aK = cH
	goto ax
ay:
	cJ = *(*int32)(unsafe.Add(a, _consts[65]))
	ae = cJ
	goto az
aA:
	aM = 0
	m.StepsLeft = b - 1
	Fn5082(m, ae, 25342216, aM)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto aE
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	c0 = *(*int32)(unsafe.Add(a, _consts[4]))
	if i == 0 {
		goto j
	}
	if i&3 != 0 {
		goto j
	}
	w = i + 4
b:
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if L == 0 {
		goto aF
	}
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if c1&8220 != 0 {
		goto aG
	}
	aS = L
aH:
	aT = aS
aI:
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	ag = c0
	goto N
j:
	switch i {
	case 0:
		w = 28510452
		goto b
	default:
	case 2:
		goto aJ
	case 6:
		goto aK
	}
	if i&1 != 0 {
		goto aL
	}
	aQ = 28511964
aM:
	w = aQ
	goto b
aK:
	w = 28510448
	goto b
aJ:
	w = 28510444
	goto b
aL:
	aQ = 28510380
	goto aM
aF:
	aT = 0
	goto aI
aG:
	aR = L
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(aR+20)))
	c2 = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if c2&8220 != 0 {
		aR = af
		goto aN
	}
	aS = af
	goto aH
O:
	m.StepsLeft = b - 1
	Fn5082(m, ag, 25386308, g)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		x = i
		y = ag
		z = aP
		A = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10660(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, be, bf, bg, bh, bi, k, bj, bk, bl, bm, bn, bo, w, ai, P int32
	var o, aj, p, bp, bq, br, bs, bt, bu, bv, l, bw, ak, al, Q, g int32
	var bx, am, R, by, bz, bA, bB, bC, an, bD, bE, ao, ap, bF, bG, bH int32
	var bI, bJ, bK, bL, aq, bM, bN, ar, bO, x, y, bP, bQ, as, z, bR int32
	var at, bS, bT, au, S, bU, bV, bW, bX, bY, bZ, b0, av, b1, b2, b3 int32
	var aw, b4, c, b5, b6, A, b7, B, b8, q, b9, ca, cb, cc, cd, C int32
	var ce, cf, cg, ch, D, ax, ay, az, ci, cj, ck, cl, cm, cn, co, aA int32
	var cp, cq, T, aB, aC, aD, aE, aF, cr, E, cs, aG, F, aH, G, ct int32
	var aI, cu, aJ, aK, aL, aM, aN, cv, U, V, cw, aO, W, cx, cy, cz int32
	var cA, cB, cC, cD, cE, H, cF, cG, cH, aP, cI, aQ, cJ, I, cK, aR int32
	var cL, cM, X, cN, aS, J, K, cO, d, aT, aU, cP, cQ, cR, cS, cT int32
	var Y, cU, aV, L, N, Z, cV, cW, cX, cY, cZ, c0, aW, c1, c2, O int32
	var aa, c3, c4, c5, c6, c7, c8, c9, da, aX, aY, db, dc, aZ, dd, a0 int32
	var de, df, dg, dh, di, dj, a1, dk, dl, dm, a2, dn, ab, do, a3, e int32
	var h, i, dp, dq, f, dr, a4, ds, dt, ac, du, a5, dv, ad, dw, a6 int32
	var dx, ae, dy, dz, dA, dB, dC, a7, dD, dE, a8, a9, dF, dG, dH, dI int32
	var dJ, dK, dL, ba, dM, dN, af, dO, dP, ag, ah, dQ, bb, dR, dS, dT int32
	var dU, dV, dW, dX, dY, bc, dZ, d0, d1, d2, d3, d4, bd, r, s, t int32
	var u, v, d5, d6, d7, d8, d9, ea, n, eb, ec, ed int32
	j = 0
	be = m.G1
	if be == 2 {
		goto k
	}
	w = l0
	ai = j
	P = j
	o = j
	aj = j
	p = j
l:
	bp = m.G1
	if bp == 2 {
		goto m
	}
	l = j
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	Q = ai
	g = aj
p:
	bx = m.G1
	am = 0
	if base.B2i32(bx == am)|base.B2i32(l == am) != 0 {
		goto q
	}
	c = P
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	A = Q
t:
	b7 = m.G1
	if b7 == 0 {
		goto u
	}
	B = A
v:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
x:
	aQ = B
y:
	cJ = m.G1
	if cJ != 0 {
		goto z
	}
	I = g + 15
A:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
	X = I
C:
	cN = m.G1
	if cN == 0 {
		goto D
	}
	J = o
	K = p
E:
	cO = m.G1
	if cO == 0 {
		goto F
	}
	L = X
	N = c
	Z = J
G:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(l == 3) != 0 {
		goto H
	}
	ab = L
I:
	do = m.G1
	if do != 0 {
		goto J
	}
	a3 = base.B2i32(ab&-3 != 0)
K:
	e = a3
	h = N
	i = Z
a:
	dp = m.G1
	if dp == 0 {
		goto L
	}
	ad = h
M:
	dw = m.G1
	if ad != 0 {
		goto N
	}
	a6 = 1
O:
	if a6 != 0 {
		goto P
	}
Q:
	d4 = m.G1
	if d4 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 24
	bi = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	bk = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(k)+4))
	w = bj
	ai = bo
	P = bk
	o = bl
	aj = bm
	p = bn
	goto l
b:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = v
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = u
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 24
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
	l = bv
	goto n
o:
	ak = m.G0
	al = ak - 16
	m.G0 = al
	Q = ak
	g = al
	goto p
q:
	R = 0
	by = m.G1
	if by == 2 {
		goto S
	}
	ao = R
	ap = R
T:
	bF = m.G1
	if bF == 2 {
		goto U
	}
	aq = R
V:
	bM = m.G1
	if bM == 0 {
		goto W
	}
	x = ao
	y = ap
X:
	bP = m.G1
	if bP == 0 {
		goto Y
	}
	z = x
Z:
	bR = m.G1
	at = 0
	if base.B2i32(bR == at)|base.B2i32(aq == at) != 0 {
		goto aa
	}
	au = z
ab:
	S = au
c:
	bU = m.G1
	if bU == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b4 = m.G1
	if b4 == 1 {
		r = Q
		s = P
		t = o
		u = p
		v = 0
		goto b
	}
	c = aw
	goto r
S:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 8
	bC = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(an)))
	bE = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ao = bD
	ap = bE
	goto T
ad:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(av))) = z
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = y
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 8
	aw = 0
	goto d
U:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aq = bL
	goto V
W:
	bN = m.G0
	ar = bN - 16
	m.G0 = ar
	bO = *(*int32)(unsafe.Add(a, _consts[66]))
	x = bO
	y = ar
	goto X
Y:
	if x == 0 {
		goto ae
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[67]))
	if bQ == 0 {
		S = x
		goto c
	}
	m.StepsLeft = b - 1
	as = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = as
	z = as
	goto Z
ae:
	S = 28494576
	goto c
aa:
	m.StepsLeft = b - 1
	bS = Fn11195(m, z)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto ad
	}
	au = bS
	goto ab
ac:
	m.G0 = y + 16
	aw = S
	goto d
s:
	b6 = *(*int32)(unsafe.Add(a, _consts[31]))
	A = b6
	goto t
u:
	if A != 0 {
		aQ = A
		goto y
	}
	B = g + 8
	goto v
w:
	q = 0
	b9 = m.G1
	if b9 == 2 {
		goto af
	}
	D = B
	ax = q
	ay = q
	az = q
ag:
	ci = m.G1
	if ci == 2 {
		goto ah
	}
	aA = q
ai:
	cp = m.G1
	if cp == 0 {
		goto aj
	}
	aG = q
	F = ax
	aH = ay
	G = az
ak:
	ct = m.G1
	if ct == 0 {
		goto al
	}
	V = aH
am:
	cw = m.G1
	aO = 0
	if base.B2i32(cw == aO)|base.B2i32(aA == aO) != 0 {
		goto an
	}
e:
	cy = m.G1
	if cy == 0 {
		goto ao
	}
f:
	aP = 1
	cI = m.G1
	if cI == aP {
		r = B
		s = c
		t = o
		u = p
		v = aP
		goto b
	}
	goto x
af:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 16
	cd = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(C)))
	cf = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = ce
	ax = ch
	ay = cf
	az = cg
	goto ag
ap:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = W
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 16
	goto f
ah:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aA = co
	goto ai
aj:
	cq = m.G0
	T = cq - 16
	m.G0 = T
	aB = *(*int32)(unsafe.Add(a, _consts[32]))
	aC = *(*int32)(unsafe.Add(a, _consts[31]))
	if aC != 0 {
		E = aC
		goto g
	}
	m.StepsLeft = b - 1
	aD = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = aD
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if aF == aE {
		E = aE
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	E = cr
g:
	cs = *(*int32)(unsafe.Add(a, uint32(aB+44)))
	aG = base.B2i32(E != cs)
	F = T
	aH = E
	G = aB
	goto ak
al:
	if aG == 0 {
		goto aq
	}
	aK = *(*int32)(unsafe.Add(a, _consts[31]))
	if aK != 0 {
		U = aK
		goto h
	}
	m.StepsLeft = b - 1
	aL = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aL
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(aL+28)))
	if aN == aM {
		U = aM
		goto h
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aN+12)))
	U = cv
h:
	V = U
	goto am
aq:
	aI = G + 48
	cu = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = cu + 1
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	*(*int32)(unsafe.Add(a, uint32(D))) = aJ
	goto e
an:
	W = 0
	m.StepsLeft = b - 1
	Fn11485(m, V, G, W, W, D)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto ap
	}
	goto e
ao:
	m.G0 = F + 16
	goto f
z:
	I = aQ
	goto A
B:
	aR = 1
	m.StepsLeft = b - 1
	cL = Fn10632(m, w, aR, I)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == aR {
		r = I
		s = c
		t = o
		u = p
		v = 2
		goto b
	}
	X = cL
	goto C
D:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+15)))
	J = base.B2i32(aS == 0)
	K = aS
	goto E
F:
	if J == 0 {
		goto ar
	}
	d = *(*int32)(unsafe.Add(a, uint32(X)))
	aT = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aU = base.B2i32(aT != 4965)
	if aT != 4965 {
		e = aU
		h = c
		i = d
		goto a
	}
	if c == 0 {
		e = aU
		h = c
		i = d
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c+73))))
	if cP != 1 {
		goto as
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(d+37))))
	if cQ != 0 {
		goto at
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d+36))))
	if cR == 1 {
		goto au
	}
av:
	cT = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	Y = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if Y&1 != 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	cU = Fn10002(m, Y)
	a = m.M
	b = m.StepsLeft
	aV = cU
ax:
	L = cT
	N = aV
	Z = d
	goto G
ar:
	e = 0
	h = c
	i = J
	goto a
as:
	e = 0
	h = c
	i = d
	goto a
at:
	e = 0
	h = c
	i = d
	goto a
au:
	cS = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if cS == 3287 {
		e = 0
		h = c
		i = d
		goto a
	}
	goto av
aw:
	aV = Y<<8 | 14
	goto ax
H:
	cW = m.G1
	if cW == 2 {
		goto ay
	}
	O = L
	aa = N
az:
	c3 = m.G1
	c4 = m.G1
	if c4 == 2 {
		goto aA
	}
	aX = 0
aB:
	if base.B2i32(c3 == 0)|base.B2i32(aX == 0) != 0 {
		goto aC
	}
	aZ = O
aD:
	dd = m.G1
	if dd == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dn = m.G1
	if dn == 1 {
		r = L
		s = N
		t = Z
		u = K
		v = 3
		goto b
	}
	ab = a2
	goto I
ay:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 8
	c0 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = *(*int32)(unsafe.Add(a, uint32(aW)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	O = c1
	aa = c2
	goto az
aF:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = aY
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = O
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aa
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 8
	a2 = 0
	goto i
aA:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aX = da
	goto aB
aC:
	aY = 0
	m.StepsLeft = b - 1
	db = Fn6019(m, O, aa, aY)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto aF
	}
	aZ = db
	goto aD
aE:
	if aZ != 0 {
		goto aG
	}
	a0 = 0
aH:
	a2 = a0
	goto i
aG:
	a0 = 6
	goto aH
J:
	a3 = ab
	goto K
L:
	dq = *(*int32)(unsafe.Add(a, _consts[31]))
	if dq == 0 {
		goto aI
	}
aJ:
	ad = base.B2i32(K == 0)
	goto M
aI:
	f = *(*int32)(unsafe.Add(a, _consts[32]))
	dr = *(*int32)(unsafe.Add(a, uint32(f+184)))
	a4 = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if dr != a4 {
		goto j
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f+188)))
	dt = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if ds != dt {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10100(m, f, a4)
	a = m.M
	b = m.StepsLeft
j:
	ac = f + 48
	du = *(*int32)(unsafe.Add(a, uint32(ac)))
	a5 = du - 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = a5
	*(*int32)(unsafe.Add(a, uint32(g+8))) = a5
	dv = *(*int32)(unsafe.Add(a, uint32(ac)))
	if dv == 0 {
		goto aK
	}
aL:
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(f+44))) = 0
	m.StepsLeft = b - 1
	Fn10082(m, f+40)
	a = m.M
	b = m.StepsLeft
	goto aL
N:
	a6 = dw
	goto O
P:
	dx = m.G1
	if base.B2i32(dx == 0)|base.B2i32(l == 4) != 0 {
		goto aM
	}
aN:
	d3 = m.G1
	if d3 == 0 {
		goto aO
	}
	goto Q
aM:
	ae = 0
	dy = m.G1
	if dy == 2 {
		goto aP
	}
	a8 = ae
	a9 = ae
aQ:
	dF = m.G1
	if dF == 2 {
		goto aR
	}
	ba = ae
aS:
	dM = m.G1
	if dM == 0 {
		goto aT
	}
	ag = a8
	ah = a9
aU:
	dQ = m.G1
	bb = 0
	if base.B2i32(dQ == bb)|base.B2i32(ba == bb) != 0 {
		goto aV
	}
aW:
	dS = m.G1
	if dS == 0 {
		goto aX
	}
aY:
	d2 = m.G1
	if d2 == 1 {
		r = e
		s = ad
		t = i
		u = K
		v = 4
		goto b
	}
	goto aN
aP:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 8
	dC = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(dC)))
	dD = *(*int32)(unsafe.Add(a, uint32(a7)))
	dE = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	a8 = dE
	a9 = dD
	goto aQ
aZ:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = 0
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ah
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = ag
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 8
	goto aY
aR:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 4
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	ba = dL
	goto aS
aT:
	dN = m.G0
	af = dN - 16
	m.G0 = af
	dO = *(*int32)(unsafe.Add(a, _consts[68]))
	m.StepsLeft = b - 1
	dP = Fn10004(m, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af))) = dP
	ag = dO
	ah = af
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5082(m, ag, 25210784, ah)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto aZ
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.G0 = g + 16
	if e != 0 {
		goto a0
	}
	bd = 0
a1:
	m.StepsLeft = b
	return bd
a0:
	bd = 6
	goto a1
}
func Fn10674(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aQ, aR, aS, aT, aU, g, aV, aW, aX, aY, aZ, a0, c, k, ai int32
	var X, aj, u, a1, a2, a3, a4, a5, a6, a7, l, a8, a9, Y, ak, ba int32
	var v, d, bb, w, bc, bd, x, n, o, be, al, bf, bg, y, bh, am int32
	var Z, an, ao, z, h, f, bi, bj, A, bk, B, bl, p, bm, bn, bo int32
	var bp, bq, C, br, bs, bt, bu, D, ap, aq, ar, bv, bw, bx, by, bz int32
	var bA, bB, as, bC, bD, aa, at, au, av, aw, ax, bE, E, bF, ay, F int32
	var az, G, bG, aA, bH, aB, aC, aD, aE, aF, bI, ab, ac, bJ, aG, ad int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, H, bS, bT, bU, aH, bV, aI, bW int32
	var bX, I, bY, J, bZ, b0, K, q, r, b1, b2, b3, L, b4, aJ, ae int32
	var aK, aL, N, O, P, b5, af, Q, b6, b7, b8, R, b9, ca, cb, s int32
	var aM, S, aN, t, cc, cd, e, ce, aO, cf, cg, ag, ch, aP, ci, ah int32
	var cj, T, U, V, W, ck, cl, cm, cn, co, cp, i, cq, cr, cs int32
	j = 0
	aQ = m.G1
	if aQ == 2 {
		goto k
	}
	c = l0
	k = l1
	ai = j
	X = j
	aj = j
	u = j
l:
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	l = j
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	v = ai
	d = aj
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	x = v
	n = X
	o = u
r:
	be = m.G1
	al = 0
	if base.B2i32(be == al)|base.B2i32(l == al) != 0 {
		goto s
	}
	y = x
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	an = y
	ao = n
v:
	z = an
	h = ao
	f = o
b:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	A = z
x:
	bk = m.G1
	if bk == 0 {
		goto y
	}
	B = A
z:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 1) != 0 {
		goto A
	}
B:
	aI = B
C:
	bW = m.G1
	if bW == 0 {
		goto D
	}
	I = aI
E:
	bY = m.G1
	if bY == 0 {
		goto F
	}
	K = I
	q = h
	r = f
G:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	L = K
I:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
	aK = L
	aL = q
K:
	N = aK
	O = aL
	P = r
c:
	b5 = m.G1
	if b5 == 0 {
		goto L
	}
	af = N
	Q = O
M:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(l == 3) != 0 {
		goto N
	}
	R = Q
O:
	b9 = m.G1
	if b9 == 0 {
		goto P
	}
Q:
	t = R
d:
	cc = m.G1
	if cc == 0 {
		goto R
	}
S:
	ah = t
e:
	cj = m.G1
	if cj == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aV
	k = a0
	ai = aW
	X = aX
	aj = aY
	u = aZ
	goto l
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = W
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = V
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 24
	m.StepsLeft = b
	return 0
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	l = a7
	goto n
o:
	a9 = m.G0
	Y = a9 - 16
	m.G0 = Y
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = ak
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	v = base.B2i32(ba&1 == ak)
	d = Y
	goto p
q:
	if v != 0 {
		z = v
		h = X
		f = u
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bc = base.B2i32(w == 0)
	if w == 0 {
		z = w
		h = bc
		f = u
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	x = w
	n = bd
	o = d + 12
	goto r
s:
	m.StepsLeft = b - 1
	bf = Fn9431(m, x, n, o)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		T = x
		U = n
		V = o
		W = 0
		goto a
	}
	y = bf
	goto t
u:
	am = base.B2i32(y == 0)
	if y == 0 {
		z = am
		h = n
		f = o
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z != 0 {
		ah = Z
		goto e
	}
	an = am
	ao = Z
	goto v
w:
	bj = *(*int32)(unsafe.Add(a, _consts[31]))
	A = bj
	goto x
y:
	if A != 0 {
		aI = A
		goto C
	}
	B = d + 4
	goto z
A:
	p = 0
	bm = m.G1
	if bm == 2 {
		goto U
	}
	D = B
	ap = p
	aq = p
	ar = p
V:
	bv = m.G1
	if bv == 2 {
		goto W
	}
	as = p
X:
	bC = m.G1
	if bC == 0 {
		goto Y
	}
	ay = p
	F = ap
	az = aq
	G = ar
Z:
	bG = m.G1
	if bG == 0 {
		goto aa
	}
	ac = az
ab:
	bJ = m.G1
	aG = 0
	if base.B2i32(bJ == aG)|base.B2i32(as == aG) != 0 {
		goto ac
	}
f:
	bL = m.G1
	if bL == 0 {
		goto ad
	}
g:
	aH = 1
	bV = m.G1
	if bV == aH {
		T = B
		U = h
		V = f
		W = aH
		goto a
	}
	goto B
U:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	bs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = br
	ap = bu
	aq = bs
	ar = bt
	goto V
ae:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ad
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 16
	goto g
W:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	as = bB
	goto X
Y:
	bD = m.G0
	aa = bD - 16
	m.G0 = aa
	at = *(*int32)(unsafe.Add(a, _consts[32]))
	au = *(*int32)(unsafe.Add(a, _consts[31]))
	if au != 0 {
		E = au
		goto h
	}
	m.StepsLeft = b - 1
	av = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = av
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if ax == aw {
		E = aw
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	E = bE
h:
	bF = *(*int32)(unsafe.Add(a, uint32(at+44)))
	ay = base.B2i32(E != bF)
	F = aa
	az = E
	G = at
	goto Z
aa:
	if ay == 0 {
		goto af
	}
	aC = *(*int32)(unsafe.Add(a, _consts[31]))
	if aC != 0 {
		ab = aC
		goto i
	}
	m.StepsLeft = b - 1
	aD = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aD
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if aF == aE {
		ab = aE
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	ab = bI
i:
	ac = ab
	goto ab
af:
	aA = G + 48
	bH = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bH + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	*(*int32)(unsafe.Add(a, uint32(D))) = aB
	goto f
ac:
	ad = 0
	m.StepsLeft = b - 1
	Fn11485(m, ac, G, ad, ad, D)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto ae
	}
	goto f
ad:
	m.G0 = F + 16
	goto g
D:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	I = base.B2i32(bX&1 == 0)
	goto E
F:
	if I != 0 {
		N = I
		O = h
		P = f
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bZ = base.B2i32(J == 0)
	if J == 0 {
		N = J
		O = bZ
		P = f
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	K = J
	q = b0
	r = d + 12
	goto G
H:
	m.StepsLeft = b - 1
	b2 = Fn9431(m, K, q, r)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		T = K
		U = q
		V = r
		W = 2
		goto a
	}
	L = b2
	goto I
J:
	aJ = base.B2i32(L == 0)
	if L == 0 {
		N = aJ
		O = q
		P = r
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ae != 0 {
		t = ae
		goto d
	}
	aK = aJ
	aL = ae
	goto K
L:
	af = c + 16
	Q = d + 8
	goto M
N:
	m.StepsLeft = b - 1
	b7 = Fn4393(m, af, c, k, Q)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		T = af
		U = Q
		V = P
		W = 3
		goto a
	}
	R = b7
	goto O
P:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca == 0 {
		t = R
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	s = cb
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = s & -16385
	if aM == s {
		t = R
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == S {
		goto ah
	}
	aN = S
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if s != S {
		s = S
		goto ag
	}
	goto Q
ah:
	aN = aM
	goto ai
R:
	cd = *(*int32)(unsafe.Add(a, _consts[31]))
	if cd != 0 {
		ah = t
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[32]))
	ce = *(*int32)(unsafe.Add(a, uint32(e+184)))
	aO = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if ce != aO {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e+188)))
	cg = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if cf != cg {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10100(m, e, aO)
	a = m.M
	b = m.StepsLeft
j:
	ag = e + 48
	ch = *(*int32)(unsafe.Add(a, uint32(ag)))
	aP = ch - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aP
	ci = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ci == 0 {
		goto aj
	}
ak:
	goto S
aj:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 0
	m.StepsLeft = b - 1
	Fn10082(m, e+40)
	a = m.M
	b = m.StepsLeft
	goto ak
T:
	m.G0 = d + 16
	m.StepsLeft = b
	return ah
}
func Fn10722(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ao, ap, aq, ar, as, n, at, au, av, aw, c, f, C, D, ax int32
	var ay, az, aA, aB, aC, aD, z, aE, aF, E, o, g, aG, F, G, p int32
	var H, aH, I, aI, h, aJ, J, aK, aL, q, aM, K, r, s, aN, aO int32
	var L, aP, A, aQ, N, O, t, P, aR, i, u, aS, aT, Q, R, S int32
	var aU, d, v, j, w, T, aV, U, V, k, W, X, Y, aW, Z, aa int32
	var ab, ac, B, aX, ad, ae, af, ag, ah, aY, aZ, ai, a0, e, aj, ak int32
	var x, a1, al, am, an, a2, a3, a4, a5, a6, a7, y, a8, a9, ba int32
	l = 0
	ao = m.G1
	if ao == 2 {
		goto g
	}
	c = l0
	f = l1
	C = l
	D = l
h:
	ax = m.G1
	if ax == 2 {
		goto i
	}
	z = l
j:
	aE = m.G1
	if aE == 0 {
		goto k
	}
	o = C
	g = D
l:
	aG = m.G1
	if aG == 0 {
		goto m
	}
	p = o
	H = l
n:
	aH = m.G1
	if aH == 0 {
		goto o
	}
	h = p
p:
	aJ = m.G1
	J = 0
	if base.B2i32(aJ == J)|base.B2i32(z == J) != 0 {
		goto q
	}
	q = c
r:
	aM = m.G1
	if aM == 0 {
		goto s
	}
	r = q
	s = h
t:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(z == 1) != 0 {
		goto u
	}
	A = r
v:
	aQ = m.G1
	if aQ == 0 {
		goto w
	}
	O = A
	t = s
x:
	if t&131072 != 0 {
		goto y
	}
	P = 1610612736
z:
	aR = m.G1
	if aR == 0 {
		R = t
		S = P
		goto A
	}
	i = O
	u = t
b:
	aS = m.G1
	if aS != 0 {
		goto B
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i+8)))
	Q = aT
C:
	R = u
	S = Q
A:
	aU = m.G1
	if aU == 0 {
		goto D
	}
	ak = R
E:
	x = ak
c:
	a1 = m.G1
	if a1 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	au = *(*int32)(unsafe.Add(a, uint32(n)+4))
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c = at
	f = au
	C = av
	D = aw
	goto h
d:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = an
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(y))) = al
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = g
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 16
	m.StepsLeft = b
	return 0
i:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	z = aD
	goto j
k:
	aF = m.G0
	E = aF - 16
	m.G0 = E
	o = base.B2i32(c == 0)
	g = E
	goto l
m:
	if o != 0 {
		i = c
		u = o
		goto b
	}
	F = c & 3
	if F != 0 {
		i = c
		u = F
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	p = G
	H = base.B2i32(G&31 != 26)
	goto n
o:
	if base.B2i32(H == 0)&base.B2i32(p&127002 != 53274) != 0 {
		O = c
		t = p
		goto x
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c+11))))
	aI = base.B2i32(I&4 == 0)
	if I&4 == 0 {
		i = c
		u = aI
		goto b
	}
	h = 0
	goto p
q:
	m.StepsLeft = b - 1
	aK = Fn10677(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		al = c
		am = h
		an = 0
		goto d
	}
	q = aK
	goto r
s:
	if q == 0 {
		x = h
		goto c
	}
	K = q + 12
	if K == 0 {
		x = h
		goto c
	}
	r = K
	s = g + 12
	goto t
u:
	m.StepsLeft = b - 1
	aO = Fn9431(m, r, f, s)
	a = m.M
	b = m.StepsLeft
	L = 1
	aP = m.G1
	if aP == L {
		al = r
		am = s
		an = L
		goto d
	}
	A = aO
	goto v
w:
	if A != 0 {
		goto G
	}
	N = 0
H:
	x = N
	goto c
G:
	N = 6
	goto H
y:
	P = 1879048193
	goto z
B:
	Q = i
	goto C
D:
	d = 0
	if 174 < uint32(f) {
		goto I
	}
	v = f
J:
	j = *(*int32)(unsafe.Add(a, _consts[69]))
	w = j + S&524287*20
	T = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if T == 0 {
		goto e
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(w+16))))
	if uint32(aV) < 10 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, _consts[70]))
	V = U + T<<4 - 16
	if V == 0 {
		e = d
		goto a
	}
	k = V
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	if v != W {
		goto L
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ag = j + aW&524287*20
M:
	ah = 20
	aY = base.I32_div_s(ag-j, ah)
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(j+aY&524287*ah+16))))
	ai = 1
	a0 = aZ - ai
	*(*uint8)(unsafe.Add(a, uint32(g+11))) = uint8(a0)
	e = ai
a:
	if e != 0 {
		goto N
	}
	aj = d
O:
	ak = aj
	goto E
I:
	v = int32(uint32(f) >> 4)
	goto J
e:
	ab = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if ab == 524287 {
		e = d
		goto a
	}
	ac = ab
	B = w
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if aX == v {
		ag = B
		goto M
	}
	ad = 524287
	ae = j + ac&ad*20
	af = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	if af != ad {
		ac = af
		B = ae
		goto P
	}
	e = d
	goto a
Q:
	e = d
	goto a
f:
	aa = U + Z<<4 - 16
	if aa != 0 {
		k = aa
		goto K
	}
	goto Q
L:
	if uint32(v) < uint32(W) {
		goto R
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if Y != 0 {
		Z = Y
		goto f
	}
	e = d
	goto a
R:
	X = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if X == 0 {
		e = d
		goto a
	}
	Z = X
	goto f
N:
	aj = 6
	goto O
F:
	m.G0 = g + 16
	m.StepsLeft = b
	return x
}
func Fn10859(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, Q, R, S, T, U, V, W, f, X, Y, Z, aa, ab, ac, ad int32
	var n, ae, t, u, v, af, h, o, i, p, w, c, x, y, z, A int32
	var j, ag, B, ah, C, d, ai, aj, D, q, ak, E, F, G, g, H int32
	var e, r, al, k, am, I, J, an, ao, K, ap, aq, s, ar, L, as int32
	var at, N, O, au, av, aw, ax, ay, P, az, aA, aB, aC, aD int32
	l = 0
	Q = m.G1
	if Q == 2 {
		goto g
	}
	f = l0
h:
	X = m.G1
	if X == 2 {
		goto i
	}
	n = l
j:
	ae = m.G1
	if ae == 0 {
		goto k
	}
	u = l
	v = l
l:
	af = m.G1
	if af == 0 {
		goto m
	}
	k = f
n:
	am = m.G1
	I = 0
	if base.B2i32(am == I)|base.B2i32(n == I) != 0 {
		goto o
	}
p:
	ao = m.G1
	if ao == 0 {
		goto q
	}
	K = k
r:
	ap = m.G1
	if ap == 0 {
		goto s
	}
	s = K
t:
	ar = m.G1
	if base.B2i32(ar == 0)|base.B2i32(n == 1) != 0 {
		goto u
	}
v:
	at = m.G1
	if at == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 4
	U = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	f = W
	goto h
e:
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(av))) = O
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	P = 4
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay + P
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = N
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD + P
	m.StepsLeft = b
	return 0
i:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 4
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	n = ad
	goto j
k:
	t = *(*int32)(unsafe.Add(a, uint32(f+12)))
	u = base.B2i32(t == 0)
	v = t
	goto l
m:
	if u == 0 {
		goto x
	}
	q = f
y:
	if l1 != 0 {
		goto z
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	E = q
	F = ak & 2097152
A:
	G = E + 8
	if F == 0 {
		e = G
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(G)))
	if g == 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	e = g + 4
b:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r == 2 {
		K = r
		goto r
	}
	m.StepsLeft = b
	return r
z:
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	k = al
	goto n
x:
	o = f
	p = v
	h = o
	i = p
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = h + 8
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	y = x & 2097152
	if y != 0 {
		goto C
	}
	if c != 2 {
		d = w
		goto a
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if D != 0 {
		o = i
		p = D
		h = o
		i = p
		goto B
	}
	q = i
	goto y
a:
	if x&2621440 != 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj&8223 != 8194 {
		E = h
		F = y
		goto A
	}
	goto c
D:
	if c&1 != 0 {
		goto E
	}
	C = 28511964
F:
	d = C
	goto a
G:
	d = 28510448
	goto a
H:
	d = 28510444
	goto a
I:
	B = c + 4
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if ah != 2 {
		d = B
		goto a
	}
	goto c
C:
	z = 0
	if base.B2i32(c&3 == z)&base.B2i32(c != z) != 0 {
		goto I
	}
	switch c {
	case 0:
		j = 28510452
		goto d
	default:
	case 2:
		goto J
	case 6:
		goto K
	}
	if c&1 != 0 {
		goto L
	}
	A = 28511964
M:
	j = A
d:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if ag == 2 {
		goto c
	}
	switch c {
	case 0:
		d = 28510452
		goto a
	default:
		goto D
	case 2:
		goto H
	case 6:
		goto G
	}
K:
	j = 28510448
	goto d
J:
	j = 28510444
	goto d
L:
	A = 28510380
	goto M
E:
	C = 28510380
	goto F
f:
	switch g {
	case 0:
		e = 28510452
		goto b
	default:
	case 2:
		goto N
	case 6:
		goto O
	}
	if g&1 != 0 {
		goto P
	}
	H = 28511964
Q:
	e = H
	goto b
O:
	e = 28510448
	goto b
N:
	e = 28510444
	goto b
P:
	H = 28510380
	goto Q
o:
	J = 0
	m.StepsLeft = b - 1
	Fn5082(m, k, 25240451, J)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		N = k
		O = J
		goto e
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aq = *(*int32)(unsafe.Add(a, _consts[4]))
	s = aq
	goto t
u:
	m.StepsLeft = b - 1
	Fn5082(m, s, 25271737, 0)
	a = m.M
	b = m.StepsLeft
	L = 1
	as = m.G1
	if as == L {
		N = s
		O = L
		goto e
	}
	goto v
w:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10867(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aQ, aR, aS, aT, aU, g, aV, aW, aX, aY, aZ, a0, c, k, ai int32
	var X, aj, u, a1, a2, a3, a4, a5, a6, a7, l, a8, a9, Y, ak, ba int32
	var v, d, bb, w, bc, bd, x, n, o, be, al, bf, bg, y, bh, am int32
	var Z, an, ao, z, h, f, bi, bj, A, bk, B, bl, p, bm, bn, bo int32
	var bp, bq, C, br, bs, bt, bu, D, ap, aq, ar, bv, bw, bx, by, bz int32
	var bA, bB, as, bC, bD, aa, at, au, av, aw, ax, bE, E, bF, ay, F int32
	var az, G, bG, aA, bH, aB, aC, aD, aE, aF, bI, ab, ac, bJ, aG, ad int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, H, bS, bT, bU, aH, bV, aI, bW int32
	var bX, I, bY, J, bZ, b0, K, q, r, b1, b2, b3, L, b4, aJ, ae int32
	var aK, aL, N, O, P, b5, af, Q, b6, b7, b8, R, b9, ca, cb, s int32
	var aM, S, aN, t, cc, cd, e, ce, aO, cf, cg, ag, ch, aP, ci, ah int32
	var cj, T, U, V, W, ck, cl, cm, cn, co, cp, i, cq, cr, cs int32
	j = 0
	aQ = m.G1
	if aQ == 2 {
		goto k
	}
	c = l0
	k = l1
	ai = j
	X = j
	aj = j
	u = j
l:
	a1 = m.G1
	if a1 == 2 {
		goto m
	}
	l = j
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	v = ai
	d = aj
p:
	bb = m.G1
	if bb == 0 {
		goto q
	}
	x = v
	n = X
	o = u
r:
	be = m.G1
	al = 0
	if base.B2i32(be == al)|base.B2i32(l == al) != 0 {
		goto s
	}
	y = x
t:
	bh = m.G1
	if bh == 0 {
		goto u
	}
	an = y
	ao = n
v:
	z = an
	h = ao
	f = o
b:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	A = z
x:
	bk = m.G1
	if bk == 0 {
		goto y
	}
	B = A
z:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 1) != 0 {
		goto A
	}
B:
	aI = B
C:
	bW = m.G1
	if bW == 0 {
		goto D
	}
	I = aI
E:
	bY = m.G1
	if bY == 0 {
		goto F
	}
	K = I
	q = h
	r = f
G:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
	L = K
I:
	b4 = m.G1
	if b4 == 0 {
		goto J
	}
	aK = L
	aL = q
K:
	N = aK
	O = aL
	P = r
c:
	b5 = m.G1
	if b5 == 0 {
		goto L
	}
	af = N
	Q = O
M:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(l == 3) != 0 {
		goto N
	}
	R = Q
O:
	b9 = m.G1
	if b9 == 0 {
		goto P
	}
Q:
	t = R
d:
	cc = m.G1
	if cc == 0 {
		goto R
	}
S:
	ah = t
e:
	cj = m.G1
	if cj == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 24
	aU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aV
	k = a0
	ai = aW
	X = aX
	aj = aY
	u = aZ
	goto l
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = W
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = V
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 24
	m.StepsLeft = b
	return 0
m:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	l = a7
	goto n
o:
	a9 = m.G0
	Y = a9 - 16
	m.G0 = Y
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = ak
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	v = base.B2i32(ba&1 == ak)
	d = Y
	goto p
q:
	if v != 0 {
		z = v
		h = X
		f = u
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bc = base.B2i32(w == 0)
	if w == 0 {
		z = w
		h = bc
		f = u
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	x = w
	n = bd
	o = d + 12
	goto r
s:
	m.StepsLeft = b - 1
	bf = Fn9431(m, x, n, o)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		T = x
		U = n
		V = o
		W = 0
		goto a
	}
	y = bf
	goto t
u:
	am = base.B2i32(y == 0)
	if y == 0 {
		z = am
		h = n
		f = o
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z != 0 {
		ah = Z
		goto e
	}
	an = am
	ao = Z
	goto v
w:
	bj = *(*int32)(unsafe.Add(a, _consts[31]))
	A = bj
	goto x
y:
	if A != 0 {
		aI = A
		goto C
	}
	B = d + 4
	goto z
A:
	p = 0
	bm = m.G1
	if bm == 2 {
		goto U
	}
	D = B
	ap = p
	aq = p
	ar = p
V:
	bv = m.G1
	if bv == 2 {
		goto W
	}
	as = p
X:
	bC = m.G1
	if bC == 0 {
		goto Y
	}
	ay = p
	F = ap
	az = aq
	G = ar
Z:
	bG = m.G1
	if bG == 0 {
		goto aa
	}
	ac = az
ab:
	bJ = m.G1
	aG = 0
	if base.B2i32(bJ == aG)|base.B2i32(as == aG) != 0 {
		goto ac
	}
f:
	bL = m.G1
	if bL == 0 {
		goto ad
	}
g:
	aH = 1
	bV = m.G1
	if bV == aH {
		T = B
		U = h
		V = f
		W = aH
		goto a
	}
	goto B
U:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	bs = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = br
	ap = bu
	aq = bs
	ar = bt
	goto V
ae:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = ad
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(H))) = D
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = F
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 16
	goto g
W:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	as = bB
	goto X
Y:
	bD = m.G0
	aa = bD - 16
	m.G0 = aa
	at = *(*int32)(unsafe.Add(a, _consts[32]))
	au = *(*int32)(unsafe.Add(a, _consts[31]))
	if au != 0 {
		E = au
		goto h
	}
	m.StepsLeft = b - 1
	av = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = av
	aw = 0
	ax = *(*int32)(unsafe.Add(a, uint32(av+28)))
	if ax == aw {
		E = aw
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	E = bE
h:
	bF = *(*int32)(unsafe.Add(a, uint32(at+44)))
	ay = base.B2i32(E != bF)
	F = aa
	az = E
	G = at
	goto Z
aa:
	if ay == 0 {
		goto af
	}
	aC = *(*int32)(unsafe.Add(a, _consts[31]))
	if aC != 0 {
		ab = aC
		goto i
	}
	m.StepsLeft = b - 1
	aD = Fn11141(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aD
	aE = 0
	aF = *(*int32)(unsafe.Add(a, uint32(aD+28)))
	if aF == aE {
		ab = aE
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	ab = bI
i:
	ac = ab
	goto ab
af:
	aA = G + 48
	bH = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = bH + 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	*(*int32)(unsafe.Add(a, uint32(D))) = aB
	goto f
ac:
	ad = 0
	m.StepsLeft = b - 1
	Fn11485(m, ac, G, ad, ad, D)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto ae
	}
	goto f
ad:
	m.G0 = F + 16
	goto g
D:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	I = base.B2i32(bX&1 == 0)
	goto E
F:
	if I != 0 {
		N = I
		O = h
		P = f
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bZ = base.B2i32(J == 0)
	if J == 0 {
		N = J
		O = bZ
		P = f
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	K = J
	q = b0
	r = d + 12
	goto G
H:
	m.StepsLeft = b - 1
	b2 = Fn9431(m, K, q, r)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		T = K
		U = q
		V = r
		W = 2
		goto a
	}
	L = b2
	goto I
J:
	aJ = base.B2i32(L == 0)
	if L == 0 {
		N = aJ
		O = q
		P = r
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ae != 0 {
		t = ae
		goto d
	}
	aK = aJ
	aL = ae
	goto K
L:
	af = c + 16
	Q = d + 8
	goto M
N:
	m.StepsLeft = b - 1
	b7 = Fn4393(m, af, c, k, Q)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		T = af
		U = Q
		V = P
		W = 3
		goto a
	}
	R = b7
	goto O
P:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ca == 0 {
		t = R
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)))
	s = cb
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = s & -16385
	if aM == s {
		t = R
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == S {
		goto ah
	}
	aN = S
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if s != S {
		s = S
		goto ag
	}
	goto Q
ah:
	aN = aM
	goto ai
R:
	cd = *(*int32)(unsafe.Add(a, _consts[31]))
	if cd != 0 {
		ah = t
		goto e
	}
	e = *(*int32)(unsafe.Add(a, _consts[32]))
	ce = *(*int32)(unsafe.Add(a, uint32(e+184)))
	aO = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if ce != aO {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e+188)))
	cg = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if cf != cg {
		goto j
	}
	m.StepsLeft = b - 1
	Fn10100(m, e, aO)
	a = m.M
	b = m.StepsLeft
j:
	ag = e + 48
	ch = *(*int32)(unsafe.Add(a, uint32(ag)))
	aP = ch - 1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aP
	ci = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ci == 0 {
		goto aj
	}
ak:
	goto S
aj:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 0
	m.StepsLeft = b - 1
	Fn10082(m, e+40)
	a = m.M
	b = m.StepsLeft
	goto ak
T:
	m.G0 = d + 16
	m.StepsLeft = b
	return ah
}
func Fn11092(m *base.Module) {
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
	l = *(*int32)(unsafe.Add(a, _consts[33]))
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
	Fn11506(m, q, p, N)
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
	aH = Fn10078(m, z, 0)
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
func Fn11397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, av, aw, ax, ay, az, c, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, h, U, b, k, l, n, o, p int32
	var q, r, s, t, u, v, w, x, y, aR, aS, aT, aU, aV, aW, aX int32
	var z, aY, aZ, i, a0, a1, A, B, V, W, X, a2, Y, Z, a3, j int32
	var C, a4, aa, ab, a5, a6, g, D, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, bn, bo, ac, bp, ad, bq, ae, af, ag int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, br, bs int32
	var bt, bu, bv, bw, d, bx, by, bz int32
	e = 0
	av = m.G1
	if av == 2 {
		goto c
	}
	h = l0
	U = l1
	b = l2
	k = l3
	l = e
	n = e
	o = e
	p = e
	q = e
	r = e
	s = e
	t = e
	u = e
	v = e
	w = e
	x = e
	y = e
d:
	aR = m.G1
	if aR == 2 {
		goto e
	}
	z = e
f:
	aY = m.G1
	if aY == 0 {
		goto g
	}
	i = U
h:
	a0 = m.G1
	if a0 == 0 {
		goto i
	}
	j = h
	C = i
j:
	a4 = m.G1
	aa = 0
	if base.B2i32(a4 == aa)|base.B2i32(z == aa) != 0 {
		goto k
	}
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	g = j
	D = C
a:
	a7 = m.G1
	if a7 == 0 {
		goto n
	}
	E = D
	F = b
	G = l
	H = n
	I = o
	J = p
	K = q
	L = r
	N = s
	O = t
	P = u
	Q = v
	R = w
	S = x
	T = y
o:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(z == 1) != 0 {
		goto p
	}
	ad = g
q:
	bq = m.G1
	if bq == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 68
	az = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+56))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	h = aA
	U = aB
	b = aC
	k = aD
	l = aQ
	n = aE
	o = aF
	p = aG
	q = aH
	r = aI
	s = aJ
	t = aK
	u = aL
	v = aM
	w = aN
	x = aO
	y = aP
	goto d
b:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = au
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ah
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 68
	m.StepsLeft = f
	return 0
e:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	z = aX
	goto f
g:
	aZ = *(*int32)(unsafe.Add(a, _consts[31]))
	i = aZ
	goto h
i:
	if i != 0 {
		g = h
		D = i
		goto a
	}
	a1 = m.G0
	A = 16
	B = a1 - A
	m.G0 = B
	m.StepsLeft = f - 1
	V = Fn11141(m)
	a = m.M
	f = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = V
	W = *(*int32)(unsafe.Add(a, uint32(V+28)))
	X = *(*int32)(unsafe.Add(a, uint32(W+12)))
	a2 = *(*int32)(unsafe.Add(a, uint32(W+A)))
	Y = *(*int32)(unsafe.Add(a, uint32(a2+32)))
	m.G0 = B + A
	Z = base.B2i32(Y == X)
	if Y == X {
		g = h
		D = Z
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[71]))
	j = a3
	C = Z
	goto j
k:
	ab = 0
	m.StepsLeft = f - 1
	Fn5082(m, j, 25209860, ab)
	a = m.M
	f = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		ae = j
		af = C
		ag = b
		ah = l
		ai = n
		aj = o
		ak = p
		al = q
		am = r
		an = s
		ao = t
		ap = u
		aq = v
		ar = w
		as = x
		at = y
		au = ab
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+8)))
	bb = *(*int32)(unsafe.Add(a, uint32(b+12)))
	bc = *(*int32)(unsafe.Add(a, uint32(b+16)))
	bd = *(*int32)(unsafe.Add(a, uint32(b+20)))
	be = *(*int32)(unsafe.Add(a, uint32(b+24)))
	bf = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bg = *(*int32)(unsafe.Add(a, uint32(b+32)))
	bh = *(*int32)(unsafe.Add(a, uint32(b+36)))
	bi = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bj = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bk = *(*int32)(unsafe.Add(a, uint32(b+48)))
	bl = *(*int32)(unsafe.Add(a, uint32(b+52)))
	bm = *(*int32)(unsafe.Add(a, uint32(b+56)))
	E = a8
	F = bm
	G = bl
	H = a9
	I = ba
	J = bb
	K = bc
	L = bd
	N = be
	O = bf
	P = bg
	Q = bh
	R = bi
	S = bj
	T = bk
	goto o
p:
	m.StepsLeft = f - 1
	bo = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, E, H, I, J, K, L, N, O, P, Q, R, S, T, G, F)
	a = m.M
	f = m.StepsLeft
	ac = 1
	bp = m.G1
	if bp == ac {
		ae = g
		af = E
		ag = F
		ah = G
		ai = H
		aj = I
		ak = J
		al = K
		am = L
		an = N
		ao = O
		ap = P
		aq = Q
		ar = R
		as = S
		at = T
		au = ac
		goto b
	}
	ad = bo
	goto q
r:
	m.StepsLeft = f
	return ad
}
func Fn11690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, ar, as, at, au, av, f, aw, ax, ay, az, aA, aB, aC, d, i int32
	var C, D, j, o, Q, aD, aE, aF, aG, aH, aI, aJ, k, aK, aL, R int32
	var e, S, aM, w, x, aN, T, aO, aP, U, g, y, aQ, aR, E, p int32
	var V, z, F, G, aS, aT, W, aU, X, H, c, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, Y, a4, Z, aa, a5, a6, a7, ab, a8, a9, ba, bb int32
	var bc, bd, be, bf, bg, I, J, K, bh, ac, bi, bj, bk, bl, bm, bn int32
	var bo, ad, bp, bq, br, bs, bt, bu, bv, ae, bw, bx, l, L, by, af int32
	var bz, bA, bB, bC, bD, bE, bF, bG, ag, bH, bI, bJ, bK, bL, bM, bN int32
	var ah, ai, aj, bO, ak, bP, bQ, bR, bS, bT, bU, bV, al, bW, bX, bY int32
	var bZ, b0, b1, b2, am, b3, b4, n, N, b5, an, b6, b7, b8, b9, ca int32
	var cb, cc, cd, ao, ce, cf, cg, ch, ci, cj, ck, q, r, s, t, cl int32
	var cm, cn, co, cp, cq, h, cr, cs, ct int32
	var cu, A, cv, cw, ap, O, cx, u, P, aq, v int64
	_, _ = bz, b6
	B = 0
	ar = m.G1
	if ar == 2 {
		goto d
	}
	d = l0
	i = l1
	C = l2
	D = l3
	j = l4
	o = l5
	Q = B
	A = 0
e:
	aD = m.G1
	if aD == 2 {
		goto f
	}
	k = B
g:
	aK = m.G1
	if aK == 0 {
		goto h
	}
	e = Q
	S = B
i:
	aM = m.G1
	if aM == 0 {
		goto j
	}
	w = j
	x = o
	O = A
k:
	aN = m.G1
	T = 0
	if base.B2i32(aN == T)|base.B2i32(k == T) != 0 {
		goto l
	}
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	g = w
	y = x
	u = O
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	G = y
q:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(k == 1) != 0 {
		goto r
	}
	X = d
s:
	H = G
	c = X
t:
	aV = m.G1
	if aV == 0 {
		goto u
	}
v:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(k == 2) != 0 {
		goto w
	}
x:
	bg = m.G1
	if bg == 0 {
		goto y
	}
	I = c
	J = g
	K = H
	P = u
z:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(k == 3) != 0 {
		goto A
	}
B:
	bN = m.G1
	if bN == 0 {
		goto C
	}
	ah = I
	ai = J
	aj = K
	aq = P
D:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(k == 4) != 0 {
		goto E
	}
F:
	ck = m.G1
	if ck == 0 {
		goto G
	}
	m.StepsLeft = b
	return
d:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 36
	av = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(f)+12))
	az = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cu = *(*int64)(unsafe.Add(a, uint32(f)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = aw
	i = aC
	C = ax
	D = ay
	j = az
	o = aA
	Q = aB
	A = cu
	goto e
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = t
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = v
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 36
	m.StepsLeft = b
	return
f:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	k = aJ
	goto g
h:
	aL = m.G0
	R = aL - 48
	m.G0 = R
	e = R
	S = base.B2i32(331 <= uint32(j))
	goto i
j:
	if S != 0 {
		I = d
		J = j
		K = o
		P = A
		goto z
	}
	if j != 250 {
		ah = d
		ai = j
		aj = o
		aq = A
		goto D
	}
	cv = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = cw
	ap = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = ap
	w = e + 8
	x = e + 16
	O = ap
	goto k
l:
	m.StepsLeft = b - 1
	Fn11681(m, w, d, 27880472, x, 3)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		q = d
		r = w
		s = x
		v = O
		t = 0
		goto a
	}
	goto m
n:
	cx = *(*int64)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	g = U
	y = base.B2i32(U == 0)
	u = cx
	goto o
p:
	if y != 0 {
		F = y
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g+4)))
	E = *(*int32)(unsafe.Add(a, uint32(g+8)))
	p = aR - E
	V = g + E
	z = (-12 - V) & 3
	if uint32(p) < uint32(z) {
		F = p
		goto b
	}
	if uint32(p-z) < 24 {
		F = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+8))) = E + z + 24
	H = p
	c = z + (V + 12)
	goto t
b:
	G = F
	goto q
r:
	m.StepsLeft = b - 1
	aT = Fn11613(m, d, 24, 4)
	a = m.M
	b = m.StepsLeft
	W = 1
	aU = m.G1
	if aU == W {
		q = d
		r = g
		s = G
		v = u
		t = W
		goto a
	}
	X = aT
	goto s
u:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 250
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto v
w:
	aX = m.G1
	if aX == 2 {
		goto H
	}
	Y = 0
I:
	a4 = m.G1
	if a4 == 0 {
		goto J
	}
K:
	a7 = m.G1
	ab = 0
	if base.B2i32(a7 == ab)|base.B2i32(Y == ab) != 0 {
		goto L
	}
M:
	a9 = m.G1
	if a9 == 0 {
		goto N
	}
c:
	bf = m.G1
	if bf == 1 {
		q = c
		r = g
		s = H
		v = u
		t = 2
		goto a
	}
	goto x
O:
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 4
	goto c
H:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	Y = a3
	goto I
J:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if Z == -1 {
		goto K
	}
	aa = i + 4
	a5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if a5 == 0 {
		goto P
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = c
Q:
	*(*int32)(unsafe.Add(a, uint32(i))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = c
	goto c
P:
	*(*int32)(unsafe.Add(a, uint32(aa))) = c
	goto Q
L:
	m.StepsLeft = b - 1
	Fn11713(m)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		goto O
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.G0 = e + 48
	m.StepsLeft = b
	return
A:
	ac = 0
	bi = m.G1
	if bi == 2 {
		goto R
	}
	ad = ac
S:
	bp = m.G1
	if bp == 2 {
		goto T
	}
	ae = ac
U:
	bw = m.G1
	if bw == 0 {
		goto V
	}
	L = ad
W:
	by = m.G1
	af = 0
	if base.B2i32(by == af)|base.B2i32(ae == af) != 0 {
		goto X
	}
Y:
	bB = m.G1
	if bB == 0 {
		goto Z
	}
aa:
	bM = m.G1
	if bM == 1 {
		q = I
		r = J
		s = K
		v = P
		t = 3
		goto a
	}
	goto B
R:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ad = bo
	goto S
ab:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ag
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = L
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ag
	goto aa
T:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ae = bv
	goto U
V:
	bx = m.G0
	l = bx - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 25229476
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 25299312
	*(*int32)(unsafe.Add(a, uint32(l))) = 25340344
	L = l
	goto W
X:
	m.StepsLeft = b - 1
	bz = Fn12677(m, 28479232, 25402535, L)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto ab
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn12530(m)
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
	ak = 0
	bP = m.G1
	if bP == 2 {
		goto ac
	}
	al = ak
ad:
	bW = m.G1
	if bW == 2 {
		goto ae
	}
	am = ak
af:
	b3 = m.G1
	if b3 == 0 {
		goto ag
	}
	N = al
ah:
	b5 = m.G1
	an = 0
	if base.B2i32(b5 == an)|base.B2i32(am == an) != 0 {
		goto ai
	}
aj:
	b8 = m.G1
	if b8 == 0 {
		goto ak
	}
al:
	cj = m.G1
	if cj == 1 {
		q = ah
		r = ai
		s = aj
		v = aq
		t = 4
		goto a
	}
	goto F
ac:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	al = bV
	goto ad
am:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + ao
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = N
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + ao
	goto al
ae:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	am = b2
	goto af
ag:
	b4 = m.G0
	n = b4 - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25229476
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25299312
	*(*int32)(unsafe.Add(a, uint32(n))) = 25264086
	N = n
	goto ah
ai:
	m.StepsLeft = b - 1
	b6 = Fn12677(m, 28479232, 25402535, N)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto am
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn12530(m)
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
func Fn12047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aI, aJ, aK, aL, aM, e, aN, aO, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, D, c, h, W, ah, ai, aj, u, v, w, aX, aY, aZ, a0, a1 int32
	var a2, a3, i, a4, a5, E, ak, al, X, F, G, a6, am, a7, a8, a9 int32
	var x, ba, an, bb, ao, bc, bd, be, ap, bf, H, I, J, K, bg, bh int32
	var bi, aq, L, N, O, bj, P, bk, bl, bm, j, bn, Y, bo, bp, Q int32
	var bq, br, bs, R, bt, Z, bu, bv, bw, bx, by, S, bz, bA, bB, bC int32
	var d, y, k, ar, bD, bE, bF, bG, bH, bI, bJ, aa, bK, bL, bM, as int32
	var bN, bO, l, at, bP, bQ, n, bR, bS, bT, au, bU, av, aw, T, z int32
	var ax, ay, bV, az, bW, bX, bY, aA, U, bZ, b0, A, ab, b1, b2, aB int32
	var B, C, b3, b4, b5, ac, ad, ae, af, b6, aC, b7, aD, aE, aF, aG int32
	var aH, b8, b9, ca, cb, cc, cd, V, ce, cf, cg, ch, ag, ci, o, p int32
	var q, r, s, t, cj, ck, cl, cm, cn, co, f, cp, cq, cr int32
	var cs int64
	g = 0
	aI = m.G1
	if aI == 2 {
		goto g
	}
	D = l0
	c = l1
	h = l2
	W = l3
	ah = g
	ai = g
	aj = g
	u = g
	v = g
	w = g
h:
	aX = m.G1
	if aX == 2 {
		goto i
	}
	i = g
j:
	a4 = m.G1
	if a4 == 0 {
		goto k
	}
	X = ah
	F = ai
	G = aj
l:
	a6 = m.G1
	am = 0
	if base.B2i32(a6 == am)|base.B2i32(i == am) != 0 {
		goto m
	}
n:
	a8 = m.G1
	if a8 == 0 {
		goto o
	}
	x = X
p:
	ba = m.G1
	if x != 0 {
		goto q
	}
	an = 1
r:
	if an != 0 {
		goto s
	}
t:
	be = m.G1
	if be == 0 {
		goto u
	}
	H = x
	I = u
	J = v
	K = w
v:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(i == 2) != 0 {
		goto w
	}
x:
	bi = m.G1
	if bi == 0 {
		goto y
	}
z:
	aq = H
	L = I
	N = J
	O = K
A:
	bj = m.G1
	if bj != 0 {
		goto B
	}
	P = c + 184
C:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(i == 3) != 0 {
		goto D
	}
	j = P
E:
	bn = m.G1
	if bn != 0 {
		goto F
	}
	Y = base.B2i32(h != 2)
G:
	bo = m.G1
	if bo == 0 {
		goto H
	}
	Q = Y
I:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(i == 4) != 0 {
		goto J
	}
	R = j
K:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(i == 5) != 0 {
		goto L
	}
M:
	ag = R
e:
	ci = m.G1
	if ci == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
g:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 40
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
	aV = *(*int32)(unsafe.Add(a, uint32(e)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = aN
	c = aW
	h = aO
	W = aP
	ah = aQ
	ai = aR
	aj = aS
	u = aT
	v = aU
	w = aV
	goto h
b:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = t
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = s
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 40
	m.StepsLeft = b
	return
i:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	i = a3
	goto j
k:
	a5 = m.G0
	E = a5 - 16
	m.G0 = E
	ak = *(*int32)(unsafe.Add(a, uint32(c+204)))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ak
	al = c + 196
	cs = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(E))) = cs
	X = ak
	F = E
	G = al
	goto l
m:
	m.StepsLeft = b - 1
	Fn11984(m, c)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		o = h
		p = X
		q = u
		r = v
		s = w
		t = 0
		goto b
	}
	goto n
o:
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	x = base.B2i32(a9 != 45)
	goto p
q:
	an = ba
	goto r
s:
	bb = m.G1
	if base.B2i32(bb == 0)|base.B2i32(i == 1) != 0 {
		goto P
	}
Q:
	bd = m.G1
	if bd == 0 {
		aq = x
		L = u
		N = v
		O = w
		goto A
	}
	goto t
P:
	m.StepsLeft = b - 1
	Fn11984(m, c)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bc = m.G1
	if bc == ao {
		o = h
		p = x
		q = u
		r = v
		s = w
		t = ao
		goto b
	}
	goto Q
u:
	ap = *(*int32)(unsafe.Add(a, uint32(c+192)))
	bf = *(*int32)(unsafe.Add(a, uint32(c+172)))
	H = ap
	I = c + 4
	J = c + 276
	K = ap - bf
	goto v
w:
	m.StepsLeft = b - 1
	Fn11679(m, I, J, K, 0, 60)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		o = h
		p = H
		q = I
		r = J
		s = K
		t = 2
		goto b
	}
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(c+184))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+188))) = H
	goto z
B:
	P = aq
	goto C
D:
	m.StepsLeft = b - 1
	bl = Fn12144(m, c, 0, F, P)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		o = h
		p = P
		q = L
		r = N
		s = O
		t = 3
		goto b
	}
	j = bl
	goto E
F:
	Y = h
	goto G
H:
	if Y != 0 {
		ag = j
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if bp != 3 {
		ag = j
		goto e
	}
	Q = (W + 1) & 65535
	goto I
J:
	m.StepsLeft = b - 1
	br = Fn12139(m, c, j, Q)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		o = Q
		p = j
		q = L
		r = N
		s = O
		t = 4
		goto b
	}
	R = br
	goto K
L:
	Z = 0
	bu = m.G1
	if bu == 2 {
		goto R
	}
	d = c
	y = R
	k = 1
	ar = Z
S:
	bD = m.G1
	if bD == 2 {
		goto T
	}
	aa = Z
U:
	bK = m.G1
	if bK == 0 {
		goto V
	}
	l = ar
	at = Z
W:
	bP = m.G1
	bQ = m.G1
	if bQ != 0 {
		goto X
	}
	switch l {
	case 0:
		goto Y
	default:
		B = k
		C = l
	case 8:
		goto Z
	case 9:
		goto aa
	}
c:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	ac = d
	ad = y
	ae = B
	af = C
ac:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(aa == 1) != 0 {
		goto ad
	}
a:
	ch = m.G1
	if ch == 1 {
		o = Q
		p = R
		q = L
		r = N
		s = O
		t = 5
		goto b
	}
	goto M
R:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 16
	by = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	bA = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(S)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	d = bz
	y = bA
	k = bB
	ar = bC
	goto S
f:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aH
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 4
	cd = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aD
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aG
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg + 16
	goto a
T:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aa = bJ
	goto U
V:
	if k != 0 {
		goto ae
	}
af:
	bM = *(*int32)(unsafe.Add(a, uint32(d+320)))
	as = bM << 3
	bN = *(*int32)(unsafe.Add(a, uint32(d+316)))
	bO = *(*int32)(unsafe.Add(a, uint32(as+bN)))
	l = bO - 16
	at = as
	goto W
ae:
	bL = *(*int32)(unsafe.Add(a, uint32(d+196)))
	if bL == 54 {
		goto a
	}
	goto af
d:
	b1 = m.G1
	if b1 == 0 {
		goto ag
	}
	aB = A
ah:
	B = aB
	C = ab
	goto c
X:
	T = k
	z = l
	ax = at
ai:
	if ax != 0 {
		goto aj
	}
	ay = 1
ak:
	if ay != 0 {
		goto al
	}
	U = T
am:
	bZ = m.G1
	if bZ == 0 {
		goto an
	}
	A = U
	ab = z
	goto d
aa:
	bU = base.B2i32(k == 0)
	if k == 0 {
		B = bU
		C = l
		goto c
	}
	av = d + 196
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	T = aw
	z = av
	ax = base.B2i32(aw != 15)
	goto ai
Y:
	bT = *(*int32)(unsafe.Add(a, uint32(d+196)))
	au = bT - 3
	switch au {
	case 0, 8:
		goto a
	default:
		B = au
		C = l
		goto c
	}
Z:
	n = *(*int32)(unsafe.Add(a, uint32(d+196)))
	bR = base.B2i32(17 < uint32(n))
	if 17 < uint32(n) {
		A = n
		ab = bR
		goto d
	}
	bS = base.B2i32(int32(1)<<(uint(n)%32)&165896 == 0)
	if int32(1)<<(uint(n)%32)&165896 == 0 {
		A = n
		ab = bS
		goto d
	}
	goto a
aj:
	ay = bP
	goto ak
al:
	bV = m.G1
	az = 0
	if base.B2i32(bV == az)|base.B2i32(aa == az) != 0 {
		goto ao
	}
ap:
	bX = m.G1
	if bX != 0 {
		goto aq
	}
	bY = *(*int32)(unsafe.Add(a, uint32(z)))
	aA = bY
ar:
	U = aA
	goto am
ao:
	m.StepsLeft = b - 1
	Fn11984(m, d)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		aD = d
		aE = y
		aF = T
		aG = z
		aH = 0
		goto f
	}
	goto ap
aq:
	aA = T
	goto ar
an:
	b0 = base.B2i32(U == 17)
	if U == 17 {
		goto a
	}
	B = b0
	C = z
	goto c
ag:
	b2 = base.B2i32(A == 54)
	if A == 54 {
		goto a
	}
	aB = b2
	goto ah
ab:
	b4 = *(*int32)(unsafe.Add(a, uint32(y+8)))
	b5 = *(*int32)(unsafe.Add(a, uint32(y+12)))
	ac = d + 276
	ad = b5
	ae = d + 4
	af = b4
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn11679(m, ae, ac, af, ad, 299)
	a = m.M
	b = m.StepsLeft
	aC = 1
	b7 = m.G1
	if b7 == aC {
		aD = ac
		aE = ad
		aF = ae
		aG = af
		aH = aC
		goto f
	}
	goto a
N:
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(D))) = ag
	m.G0 = F + 16
	goto O
}
func Fn12241(m *base.Module, l0 int32, l1 int32) int32 {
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
	bU = Fn12227(m, c, A, t)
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
	Fn12226(m, c, C, u, 27892084)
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25267804
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	cJ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = cJ
	T = bs + 276
	U = Q - d
	V = bs + 4
	goto C
D:
	m.StepsLeft = b - 1
	Fn11685(m, V, T, d, U, 253, f)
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
	Fn12225(m, aS, d, aT, 25267804, 27)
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
func Fn12334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, az, aA, aB, aC, aD, f, aE, aF, aG, aH, aI, aJ, aK, aL, E int32
	var u, F, q, U, G, V, H, aM, aN, aO, aP, aQ, aR, aS, h, aT int32
	var aU, W, X, I, v, c, aV, Y, d, Z, aa, e, aW, aX, aY, w int32
	var aZ, x, y, a0, ab, a1, a2, a3, a4, a5, J, a6, a7, a8, z, K int32
	var L, a9, ba, bb, bc, bd, be, bf, bg, ac, ad, bh, bi, ae, bj, bk int32
	var bl, bm, bn, bo, bp, N, bq, br, bs, af, bt, r, bu, bv, s, ag int32
	var bw, bx, ah, by, ai, aj, bz, bA, ak, bB, A, B, bC, bD, bE, bF int32
	var bG, bH, O, bI, bJ, bK, C, P, Q, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, al, am, bT, bU, an, bV, bW, bX, bY, bZ, b0, b1, R, b2, b3 int32
	var b4, ao, b5, i, b6, b7, t, ap, b8, b9, ca, aq, D, cb, cc, cd int32
	var ar, S, as, at, T, au, av, aw, ce, cf, ax, ay, cg, ch, ci, cj int32
	var j, k, l, n, o, ck, cl, cm, cn, co, cp, g, cq, cr, cs int32
	var ct, cu int64
	_ = ch
	p = 0
	az = m.G1
	if az == 2 {
		goto d
	}
	E = l0
	u = l1
	F = l2
	q = l3
	U = p
	G = p
	V = p
	H = p
e:
	aM = m.G1
	if aM == 2 {
		goto f
	}
	h = p
g:
	aT = m.G1
	if aT == 0 {
		goto h
	}
	I = E
	v = U
	c = V
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
	Y = H
k:
	d = I
	Z = v
	aa = G
	e = Y
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = m.G1
	if aW == 0 {
		goto m
	}
	x = Z
	y = aa
n:
	a0 = m.G1
	ab = 0
	if base.B2i32(a0 == ab)|base.B2i32(h == ab) != 0 {
		goto o
	}
	r = x
p:
	bu = m.G1
	bv = m.G1
	if bv != 0 {
		goto q
	}
	s = base.B2i32(q == 0)
r:
	if s != 0 {
		goto s
	}
	ag = 1
t:
	if ag != 0 {
		goto u
	}
	aj = s
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
	A = r
	B = aj
x:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(h == 2) != 0 {
		goto y
	}
	i = A
z:
	b6 = m.G1
	b7 = m.G1
	if b7 != 0 {
		goto A
	}
	t = base.B2i32(q == 0)
B:
	if t != 0 {
		goto C
	}
	ap = 1
D:
	if ap != 0 {
		goto E
	}
	D = t
F:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(h == 4) != 0 {
		goto G
	}
H:
	cd = m.G1
	if cd == 0 {
		goto I
	}
	as = d
	at = e
J:
	T = as
	au = i
	av = D
	aw = at
K:
	ce = m.G1
	cf = m.G1
	if cf != 0 {
		goto L
	}
	ax = base.B2i32(q == 0)
M:
	if ax != 0 {
		goto N
	}
	ay = 1
O:
	if ay != 0 {
		goto P
	}
Q:
	cj = m.G1
	if cj == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
d:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 32
	aD = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = aE
	u = aL
	F = aF
	q = aG
	U = aH
	G = aJ
	V = aI
	H = aK
	goto e
a:
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = o
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 4
	cp = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = n
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 32
	m.StepsLeft = b
	return
f:
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP - 4
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	h = aS
	goto g
h:
	aU = m.G0
	W = aU - 32
	m.G0 = W
	X = *(*int32)(unsafe.Add(a, uint32(E+220)))
	I = X
	v = base.B2i32(X == 0)
	c = W
	goto i
j:
	if v != 0 {
		T = I
		au = v
		av = G
		aw = H
		goto K
	}
	Y = 0
	goto k
m:
	ct = *(*int64)(unsafe.Add(a, uint32(d+4)))
	*(*int64)(unsafe.Add(a, uint32(c+8))) = ct
	aX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cu = *(*int64)(unsafe.Add(a, uint32(d+4)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cu
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aX<<(uint(w)%32) | w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aY<<(uint(w)%32) | w
	aZ = *(*int32)(unsafe.Add(a, _consts[72]))
	x = c + 20
	y = aZ
	goto n
o:
	a1 = m.G1
	if a1 == 2 {
		goto T
	}
	z = 3
	K = x
	L = y
U:
	a9 = m.G1
	ba = m.G1
	if ba == 2 {
		goto V
	}
	ac = 0
W:
	if base.B2i32(a9 == 0)|base.B2i32(ac == 0) != 0 {
		goto X
	}
	ae = z
Y:
	bj = m.G1
	if bj == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bt = m.G1
	if bt == 1 {
		j = d
		k = x
		l = y
		n = e
		o = 0
		goto a
	}
	r = af
	goto p
T:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	a7 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	z = a6
	K = a7
	L = a8
	goto U
aa:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ad
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(N))) = z
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 12
	af = 0
	goto b
V:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ac = bg
	goto W
X:
	ad = 0
	m.StepsLeft = b - 1
	bh = Fn7658(m, z, K, L, ad)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto aa
	}
	ae = bh
	goto Y
Z:
	af = ae
	goto b
q:
	s = y
	goto r
s:
	ag = bu
	goto t
u:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(h == 1) != 0 {
		goto ab
	}
	ai = s
ac:
	aj = ai
	goto v
ab:
	m.StepsLeft = b - 1
	bx = Fn7648(m, r)
	a = m.M
	b = m.StepsLeft
	ah = 1
	by = m.G1
	if by == ah {
		j = d
		k = r
		l = s
		n = e
		o = ah
		goto a
	}
	ai = bx
	goto ac
w:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = r
	bA = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bA == 1 {
		goto ad
	}
	ak = 28519624
ae:
	bB = *(*int32)(unsafe.Add(a, uint32(ak)))
	A = c + 16
	B = bB
	goto x
ad:
	ak = 28519628
	goto ae
y:
	bD = m.G1
	if bD == 2 {
		goto af
	}
	C = 1
	P = A
	Q = B
ag:
	bL = m.G1
	bM = m.G1
	if bM == 2 {
		goto ah
	}
	al = 0
ai:
	if base.B2i32(bL == 0)|base.B2i32(al == 0) != 0 {
		goto aj
	}
	an = C
ak:
	bV = m.G1
	if bV == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b5 = m.G1
	if b5 == 1 {
		j = d
		k = A
		l = B
		n = e
		o = 2
		goto a
	}
	i = ao
	goto z
af:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 12
	bH = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(O)))
	bJ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	C = bI
	P = bJ
	Q = bK
	goto ag
am:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = am
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(R))) = C
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = Q
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	ao = 0
	goto c
ah:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	al = bS
	goto ai
aj:
	am = 0
	m.StepsLeft = b - 1
	bT = Fn7658(m, C, P, Q, am)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto am
	}
	an = bT
	goto ak
al:
	ao = an
	goto c
A:
	t = B
	goto B
C:
	ap = b6
	goto D
E:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 3) != 0 {
		goto an
	}
	aq = t
ao:
	D = aq
	goto F
an:
	m.StepsLeft = b - 1
	b9 = Fn7648(m, i)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		j = d
		k = i
		l = t
		n = e
		o = 3
		goto a
	}
	aq = b9
	goto ao
G:
	m.StepsLeft = b - 1
	Fn4027(m, u, e, i)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		j = d
		k = i
		l = D
		n = e
		o = 4
		goto a
	}
	goto H
I:
	ar = e + 1
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if S != 0 {
		d = S
		Z = i
		aa = D
		e = ar
		goto l
	}
	as = S
	at = ar
	goto J
L:
	ax = T
	goto M
N:
	ay = ce
	goto O
P:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(h == 5) != 0 {
		goto ap
	}
aq:
	goto Q
ap:
	m.StepsLeft = b - 1
	ch = Fn7648(m, u)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		j = T
		k = au
		l = av
		n = aw
		o = 5
		goto a
	}
	goto aq
R:
	m.G0 = c + 32
	goto S
}
