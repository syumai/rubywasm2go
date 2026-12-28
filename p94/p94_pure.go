package p94

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p84"
	"math"
	"unsafe"
)

func Fn50(m *base.Module, l0 int32, l1 int32) int32 {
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
	bi = Fn2500(m, 3, 2, x)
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
	br = Fn4428(m, f, z)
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
	bO = Fn4428(m, g, B)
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
	Fn2345(m, C, 16950620, 0)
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
	b8 = Fn2500(m, 4, f, u)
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
	cw = Fn4428(m, h, E)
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
	Fn2345(m, F, 16950620, 0)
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
	G = 16826969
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
	c9 = Fn5906(m, af, G, ae, aQ)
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
	H = Fn8209(m, aT)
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
func Fn86(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn3086(m, c, 69, u)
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
	Fn2345(m, w, 16960122, e)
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
	a1 = Fn5908(m, 16957001, 2)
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
	bg = Fn1458(m, l, y)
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
	Fn2345(m, z, 16959422, A)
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
	Fn2348(m, s, 8)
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
func Fn137(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aq, ar, as, at, au, r, av, aw, ax, ay, az, d, c, B, W int32
	var g, aA, aB, aC, aD, aE, aF, aG, e, aH, p, aI, C, D, s, aJ int32
	var X, aK, Y, aL, aM, aN, Z, E, aO, aa, ab, I, q, f, aP, F int32
	var J, K, aQ, ac, aR, aS, ad, aT, ae, aU, t, aV, af, u, L, aW int32
	var ag, aX, aY, aZ, a0, a1, ah, a2, a3, h, ai, a4, a5, a6, a7, a8 int32
	var a9, ba, aj, bb, bc, N, bd, be, O, bf, ak, al, bg, bh, am, an int32
	var bi, bj, bk, bl, bm, bn, bo, ao, bp, bq, br, ap, bs, i, bt, G int32
	var bu, bv, bw, bx, v, w, x, y, by, bz, bA, P, Q, R, S, bB int32
	var bC, bD, H, T, U, V, bE, bF, bG, j, k, l, n, o, bH, bI int32
	var bJ, bK, bL, bM, z, bN, bO, bP int32
	A = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = l0
	c = l1
	B = A
	W = A
	g = A
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	e = A
i:
	aH = m.G1
	if aH != 0 {
		goto j
	}
	p = base.B2i32(d == 0)
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	D = B
	s = p
m:
	aJ = m.G1
	if s != 0 {
		goto n
	}
	X = 1
o:
	if X != 0 {
		goto p
	}
	E = D
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	I = E
	q = s
	f = g
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	K = I
u:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	ad = K
y:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	u = ad
	L = q
A:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	i = c
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
	G = L
E:
	bu = m.G1
	if bu == 0 {
		goto F
	}
G:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
b:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	v = i
	w = u
	x = G
	y = f
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bA = m.G1
	if bA == 0 {
		goto L
	}
	P = v
	Q = w
	R = x
	S = y
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	H = P
	T = Q
	U = R
	V = S
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+16))
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = av
	c = az
	B = aw
	W = ax
	g = ay
	goto g
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return 0
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	e = aG
	goto i
j:
	p = W
	goto k
l:
	if p != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	if d&3 != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&2048 != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	D = C
	s = base.B2i32(C&16415 != 16389)
	goto m
n:
	X = aJ
	goto o
p:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(e == Y) != 0 {
		goto T
	}
U:
	aM = m.G1
	if aM != 0 {
		goto V
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aN
W:
	E = Z
	goto q
T:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		j = c
		k = D
		l = s
		n = g
		o = 0
		goto a
	}
	goto U
V:
	Z = D
	goto W
r:
	if E&31 != 12 {
		P = c
		Q = E
		R = s
		S = g
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = aa & -2
	I = ab
	q = ab
	f = aa
	goto s
t:
	F = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 17161264 {
		ad = F
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if J != 0 {
		F = J
		goto X
	}
	K = J
	goto u
v:
	m.StepsLeft = b - 1
	Fn2371(m, q, 17161264)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aR = m.G1
	if aR == ac {
		j = c
		k = K
		l = q
		n = f
		o = ac
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ae = d + 20
	if f&1 == 0 {
		goto Y
	}
	t = ae
Z:
	if c&-3 != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	m.StepsLeft = b
	return 2
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = aU
	goto Z
ac:
	u = t
	L = af
	goto A
aa:
	if c&3 != 0 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 5 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != 0 {
		goto ac
	}
	goto ab
B:
	ag = 0
	aX = m.G1
	if aX == 2 {
		goto ad
	}
	h = c
	ai = ag
ae:
	a4 = m.G1
	if a4 == 2 {
		goto af
	}
	aj = ag
ag:
	bb = m.G1
	if bb == 0 {
		goto ah
	}
	N = ai
ai:
	bd = m.G1
	if bd == 0 {
		goto aj
	}
	O = N
ak:
	bf = m.G1
	ak = 0
	if base.B2i32(bf == ak)|base.B2i32(aj == ak) != 0 {
		goto al
	}
	am = h
am:
	an = am
an:
	bi = m.G1
	if bi == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = m.G1
	if bs == 1 {
		j = c
		k = u
		l = L
		n = f
		o = 2
		goto a
	}
	i = ap
	goto C
ad:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h = a2
	ai = a3
	goto ae
ap:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = h
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = O
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	ap = 0
	goto e
af:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	aj = ba
	goto ag
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	N = base.B2i32(bc&18432 == 2048)
	goto ai
aj:
	if N != 0 {
		an = h
		goto an
	}
	m.StepsLeft = b - 1
	be = Fn4410(m, h)
	a = m.M
	b = m.StepsLeft
	O = be
	goto ak
al:
	al = 1
	m.StepsLeft = b - 1
	bg = Fn5886(m, O, h, al)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == al {
		goto ap
	}
	am = bg
	goto am
ao:
	ap = an
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	G = base.B2i32(i == 0)
	goto E
F:
	if G != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn2819(m, d, i)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = i
		k = u
		l = G
		n = f
		o = 3
		goto a
	}
	goto b
I:
	m.StepsLeft = b
	return 2
J:
	m.StepsLeft = b - 1
	Fn2455(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = v
		k = w
		l = x
		n = y
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16852670)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = P
		k = Q
		l = R
		n = S
		o = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn2348(m, H, 5)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = H
		k = T
		l = U
		n = V
		o = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn139(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aq, ar, as, at, au, r, av, aw, ax, ay, az, d, c, B, W int32
	var g, aA, aB, aC, aD, aE, aF, aG, e, aH, p, aI, C, D, s, aJ int32
	var X, aK, Y, aL, aM, aN, Z, E, aO, aa, ab, I, q, f, aP, F int32
	var J, K, aQ, ac, aR, aS, ad, aT, ae, aU, t, aV, af, u, L, aW int32
	var ag, aX, aY, aZ, a0, a1, ah, a2, a3, h, ai, a4, a5, a6, a7, a8 int32
	var a9, ba, aj, bb, bc, N, bd, be, O, bf, ak, al, bg, bh, am, an int32
	var bi, bj, bk, bl, bm, bn, bo, ao, bp, bq, br, ap, bs, i, bt, G int32
	var bu, bv, bw, bx, v, w, x, y, by, bz, bA, P, Q, R, S, bB int32
	var bC, bD, H, T, U, V, bE, bF, bG, j, k, l, n, o, bH, bI int32
	var bJ, bK, bL, bM, z, bN, bO, bP int32
	A = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = l0
	c = l1
	B = A
	W = A
	g = A
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	e = A
i:
	aH = m.G1
	if aH != 0 {
		goto j
	}
	p = base.B2i32(d == 0)
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	D = B
	s = p
m:
	aJ = m.G1
	if s != 0 {
		goto n
	}
	X = 1
o:
	if X != 0 {
		goto p
	}
	E = D
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	I = E
	q = s
	f = g
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	K = I
u:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	ad = K
y:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	u = ad
	L = q
A:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	i = c
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
	G = L
E:
	bu = m.G1
	if bu == 0 {
		goto F
	}
G:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
b:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	v = i
	w = u
	x = G
	y = f
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bA = m.G1
	if bA == 0 {
		goto L
	}
	P = v
	Q = w
	R = x
	S = y
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	H = P
	T = Q
	U = R
	V = S
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+16))
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = av
	c = az
	B = aw
	W = ax
	g = ay
	goto g
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return 0
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	e = aG
	goto i
j:
	p = W
	goto k
l:
	if p != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	if d&3 != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&2048 != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	D = C
	s = base.B2i32(C&16415 != 16389)
	goto m
n:
	X = aJ
	goto o
p:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(e == Y) != 0 {
		goto T
	}
U:
	aM = m.G1
	if aM != 0 {
		goto V
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aN
W:
	E = Z
	goto q
T:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		j = c
		k = D
		l = s
		n = g
		o = 0
		goto a
	}
	goto U
V:
	Z = D
	goto W
r:
	if E&31 != 12 {
		P = c
		Q = E
		R = s
		S = g
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = aa & -2
	I = ab
	q = ab
	f = aa
	goto s
t:
	F = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 17161264 {
		ad = F
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if J != 0 {
		F = J
		goto X
	}
	K = J
	goto u
v:
	m.StepsLeft = b - 1
	Fn2371(m, q, 17161264)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aR = m.G1
	if aR == ac {
		j = c
		k = K
		l = q
		n = f
		o = ac
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ae = d + 20
	if f&1 == 0 {
		goto Y
	}
	t = ae
Z:
	if c&-3 != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 0
	m.StepsLeft = b
	return 2
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = aU
	goto Z
ac:
	u = t
	L = af
	goto A
aa:
	if c&3 != 0 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 5 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != 0 {
		goto ac
	}
	goto ab
B:
	ag = 0
	aX = m.G1
	if aX == 2 {
		goto ad
	}
	h = c
	ai = ag
ae:
	a4 = m.G1
	if a4 == 2 {
		goto af
	}
	aj = ag
ag:
	bb = m.G1
	if bb == 0 {
		goto ah
	}
	N = ai
ai:
	bd = m.G1
	if bd == 0 {
		goto aj
	}
	O = N
ak:
	bf = m.G1
	ak = 0
	if base.B2i32(bf == ak)|base.B2i32(aj == ak) != 0 {
		goto al
	}
	am = h
am:
	an = am
an:
	bi = m.G1
	if bi == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = m.G1
	if bs == 1 {
		j = c
		k = u
		l = L
		n = f
		o = 2
		goto a
	}
	i = ap
	goto C
ad:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h = a2
	ai = a3
	goto ae
ap:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = h
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = O
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	ap = 0
	goto e
af:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	aj = ba
	goto ag
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	N = base.B2i32(bc&18432 == 2048)
	goto ai
aj:
	if N != 0 {
		an = h
		goto an
	}
	m.StepsLeft = b - 1
	be = Fn4410(m, h)
	a = m.M
	b = m.StepsLeft
	O = be
	goto ak
al:
	al = 1
	m.StepsLeft = b - 1
	bg = Fn5886(m, O, h, al)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == al {
		goto ap
	}
	am = bg
	goto am
ao:
	ap = an
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	G = base.B2i32(i == 0)
	goto E
F:
	if G != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn2819(m, d, i)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = i
		k = u
		l = G
		n = f
		o = 3
		goto a
	}
	goto b
I:
	m.StepsLeft = b
	return 2
J:
	m.StepsLeft = b - 1
	Fn2455(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = v
		k = w
		l = x
		n = y
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16852670)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = P
		k = Q
		l = R
		n = S
		o = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn2348(m, H, 5)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = H
		k = T
		l = U
		n = V
		o = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn141(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aq, ar, as, at, au, r, av, aw, ax, ay, az, d, c, B, W int32
	var g, aA, aB, aC, aD, aE, aF, aG, e, aH, p, aI, C, D, s, aJ int32
	var X, aK, Y, aL, aM, aN, Z, E, aO, aa, ab, I, q, f, aP, F int32
	var J, K, aQ, ac, aR, aS, ad, aT, ae, aU, t, aV, af, u, L, aW int32
	var ag, aX, aY, aZ, a0, a1, ah, a2, a3, h, ai, a4, a5, a6, a7, a8 int32
	var a9, ba, aj, bb, bc, N, bd, be, O, bf, ak, al, bg, bh, am, an int32
	var bi, bj, bk, bl, bm, bn, bo, ao, bp, bq, br, ap, bs, i, bt, G int32
	var bu, bv, bw, bx, v, w, x, y, by, bz, bA, P, Q, R, S, bB int32
	var bC, bD, H, T, U, V, bE, bF, bG, j, k, l, n, o, bH, bI int32
	var bJ, bK, bL, bM, z, bN, bO, bP int32
	A = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = l0
	c = l1
	B = A
	W = A
	g = A
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	e = A
i:
	aH = m.G1
	if aH != 0 {
		goto j
	}
	p = base.B2i32(d == 0)
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	D = B
	s = p
m:
	aJ = m.G1
	if s != 0 {
		goto n
	}
	X = 1
o:
	if X != 0 {
		goto p
	}
	E = D
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	I = E
	q = s
	f = g
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	K = I
u:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	ad = K
y:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	u = ad
	L = q
A:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	i = c
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
	G = L
E:
	bu = m.G1
	if bu == 0 {
		goto F
	}
G:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
b:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	v = i
	w = u
	x = G
	y = f
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bA = m.G1
	if bA == 0 {
		goto L
	}
	P = v
	Q = w
	R = x
	S = y
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	H = P
	T = Q
	U = R
	V = S
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+16))
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = av
	c = az
	B = aw
	W = ax
	g = ay
	goto g
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return 0
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	e = aG
	goto i
j:
	p = W
	goto k
l:
	if p != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	if d&3 != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&2048 != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	D = C
	s = base.B2i32(C&16415 != 16389)
	goto m
n:
	X = aJ
	goto o
p:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(e == Y) != 0 {
		goto T
	}
U:
	aM = m.G1
	if aM != 0 {
		goto V
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aN
W:
	E = Z
	goto q
T:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		j = c
		k = D
		l = s
		n = g
		o = 0
		goto a
	}
	goto U
V:
	Z = D
	goto W
r:
	if E&31 != 12 {
		P = c
		Q = E
		R = s
		S = g
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = aa & -2
	I = ab
	q = ab
	f = aa
	goto s
t:
	F = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 17161264 {
		ad = F
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if J != 0 {
		F = J
		goto X
	}
	K = J
	goto u
v:
	m.StepsLeft = b - 1
	Fn2371(m, q, 17161264)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aR = m.G1
	if aR == ac {
		j = c
		k = K
		l = q
		n = f
		o = ac
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ae = d + 20
	if f&1 == 0 {
		goto Y
	}
	t = ae
Z:
	if c&-3 != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	m.StepsLeft = b
	return 2
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = aU
	goto Z
ac:
	u = t
	L = af
	goto A
aa:
	if c&3 != 0 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 5 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != 0 {
		goto ac
	}
	goto ab
B:
	ag = 0
	aX = m.G1
	if aX == 2 {
		goto ad
	}
	h = c
	ai = ag
ae:
	a4 = m.G1
	if a4 == 2 {
		goto af
	}
	aj = ag
ag:
	bb = m.G1
	if bb == 0 {
		goto ah
	}
	N = ai
ai:
	bd = m.G1
	if bd == 0 {
		goto aj
	}
	O = N
ak:
	bf = m.G1
	ak = 0
	if base.B2i32(bf == ak)|base.B2i32(aj == ak) != 0 {
		goto al
	}
	am = h
am:
	an = am
an:
	bi = m.G1
	if bi == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = m.G1
	if bs == 1 {
		j = c
		k = u
		l = L
		n = f
		o = 2
		goto a
	}
	i = ap
	goto C
ad:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h = a2
	ai = a3
	goto ae
ap:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = h
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = O
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	ap = 0
	goto e
af:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	aj = ba
	goto ag
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	N = base.B2i32(bc&18432 == 2048)
	goto ai
aj:
	if N != 0 {
		an = h
		goto an
	}
	m.StepsLeft = b - 1
	be = Fn4410(m, h)
	a = m.M
	b = m.StepsLeft
	O = be
	goto ak
al:
	al = 1
	m.StepsLeft = b - 1
	bg = Fn5886(m, O, h, al)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == al {
		goto ap
	}
	am = bg
	goto am
ao:
	ap = an
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	G = base.B2i32(i == 0)
	goto E
F:
	if G != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn2819(m, d, i)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = i
		k = u
		l = G
		n = f
		o = 3
		goto a
	}
	goto b
I:
	m.StepsLeft = b
	return 2
J:
	m.StepsLeft = b - 1
	Fn2455(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = v
		k = w
		l = x
		n = y
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16852670)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = P
		k = Q
		l = R
		n = S
		o = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn2348(m, H, 5)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = H
		k = T
		l = U
		n = V
		o = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn143(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aq, ar, as, at, au, r, av, aw, ax, ay, az, d, c, B, W int32
	var g, aA, aB, aC, aD, aE, aF, aG, e, aH, p, aI, C, D, s, aJ int32
	var X, aK, Y, aL, aM, aN, Z, E, aO, aa, ab, I, q, f, aP, F int32
	var J, K, aQ, ac, aR, aS, ad, aT, ae, aU, t, aV, af, u, L, aW int32
	var ag, aX, aY, aZ, a0, a1, ah, a2, a3, h, ai, a4, a5, a6, a7, a8 int32
	var a9, ba, aj, bb, bc, N, bd, be, O, bf, ak, al, bg, bh, am, an int32
	var bi, bj, bk, bl, bm, bn, bo, ao, bp, bq, br, ap, bs, i, bt, G int32
	var bu, bv, bw, bx, v, w, x, y, by, bz, bA, P, Q, R, S, bB int32
	var bC, bD, H, T, U, V, bE, bF, bG, j, k, l, n, o, bH, bI int32
	var bJ, bK, bL, bM, z, bN, bO, bP int32
	A = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = l0
	c = l1
	B = A
	W = A
	g = A
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	e = A
i:
	aH = m.G1
	if aH != 0 {
		goto j
	}
	p = base.B2i32(d == 0)
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	D = B
	s = p
m:
	aJ = m.G1
	if s != 0 {
		goto n
	}
	X = 1
o:
	if X != 0 {
		goto p
	}
	E = D
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	I = E
	q = s
	f = g
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	K = I
u:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	ad = K
y:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	u = ad
	L = q
A:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	i = c
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
	G = L
E:
	bu = m.G1
	if bu == 0 {
		goto F
	}
G:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
b:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	v = i
	w = u
	x = G
	y = f
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bA = m.G1
	if bA == 0 {
		goto L
	}
	P = v
	Q = w
	R = x
	S = y
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	H = P
	T = Q
	U = R
	V = S
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+16))
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = av
	c = az
	B = aw
	W = ax
	g = ay
	goto g
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return 0
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	e = aG
	goto i
j:
	p = W
	goto k
l:
	if p != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	if d&3 != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&2048 != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	D = C
	s = base.B2i32(C&16415 != 16389)
	goto m
n:
	X = aJ
	goto o
p:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(e == Y) != 0 {
		goto T
	}
U:
	aM = m.G1
	if aM != 0 {
		goto V
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aN
W:
	E = Z
	goto q
T:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		j = c
		k = D
		l = s
		n = g
		o = 0
		goto a
	}
	goto U
V:
	Z = D
	goto W
r:
	if E&31 != 12 {
		P = c
		Q = E
		R = s
		S = g
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = aa & -2
	I = ab
	q = ab
	f = aa
	goto s
t:
	F = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 17161264 {
		ad = F
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if J != 0 {
		F = J
		goto X
	}
	K = J
	goto u
v:
	m.StepsLeft = b - 1
	Fn2371(m, q, 17161264)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aR = m.G1
	if aR == ac {
		j = c
		k = K
		l = q
		n = f
		o = ac
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ae = d + 20
	if f&1 == 0 {
		goto Y
	}
	t = ae
Z:
	if c&-3 != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	m.StepsLeft = b
	return 2
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = aU
	goto Z
ac:
	u = t
	L = af
	goto A
aa:
	if c&3 != 0 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 5 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != 0 {
		goto ac
	}
	goto ab
B:
	ag = 0
	aX = m.G1
	if aX == 2 {
		goto ad
	}
	h = c
	ai = ag
ae:
	a4 = m.G1
	if a4 == 2 {
		goto af
	}
	aj = ag
ag:
	bb = m.G1
	if bb == 0 {
		goto ah
	}
	N = ai
ai:
	bd = m.G1
	if bd == 0 {
		goto aj
	}
	O = N
ak:
	bf = m.G1
	ak = 0
	if base.B2i32(bf == ak)|base.B2i32(aj == ak) != 0 {
		goto al
	}
	am = h
am:
	an = am
an:
	bi = m.G1
	if bi == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = m.G1
	if bs == 1 {
		j = c
		k = u
		l = L
		n = f
		o = 2
		goto a
	}
	i = ap
	goto C
ad:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h = a2
	ai = a3
	goto ae
ap:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = h
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = O
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	ap = 0
	goto e
af:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	aj = ba
	goto ag
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	N = base.B2i32(bc&18432 == 2048)
	goto ai
aj:
	if N != 0 {
		an = h
		goto an
	}
	m.StepsLeft = b - 1
	be = Fn4410(m, h)
	a = m.M
	b = m.StepsLeft
	O = be
	goto ak
al:
	al = 1
	m.StepsLeft = b - 1
	bg = Fn5886(m, O, h, al)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == al {
		goto ap
	}
	am = bg
	goto am
ao:
	ap = an
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = i
	G = base.B2i32(i == 0)
	goto E
F:
	if G != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn2819(m, d, i)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = i
		k = u
		l = G
		n = f
		o = 3
		goto a
	}
	goto b
I:
	m.StepsLeft = b
	return 2
J:
	m.StepsLeft = b - 1
	Fn2455(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = v
		k = w
		l = x
		n = y
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16852670)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = P
		k = Q
		l = R
		n = S
		o = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn2348(m, H, 5)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = H
		k = T
		l = U
		n = V
		o = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn145(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aq, ar, as, at, au, r, av, aw, ax, ay, az, d, c, B, W int32
	var g, aA, aB, aC, aD, aE, aF, aG, e, aH, p, aI, C, D, s, aJ int32
	var X, aK, Y, aL, aM, aN, Z, E, aO, aa, ab, I, q, f, aP, F int32
	var J, K, aQ, ac, aR, aS, ad, aT, ae, aU, t, aV, af, u, L, aW int32
	var ag, aX, aY, aZ, a0, a1, ah, a2, a3, h, ai, a4, a5, a6, a7, a8 int32
	var a9, ba, aj, bb, bc, N, bd, be, O, bf, ak, al, bg, bh, am, an int32
	var bi, bj, bk, bl, bm, bn, bo, ao, bp, bq, br, ap, bs, i, bt, G int32
	var bu, bv, bw, bx, v, w, x, y, by, bz, bA, P, Q, R, S, bB int32
	var bC, bD, H, T, U, V, bE, bF, bG, j, k, l, n, o, bH, bI int32
	var bJ, bK, bL, bM, z, bN, bO, bP int32
	A = 0
	aq = m.G1
	if aq == 2 {
		goto f
	}
	d = l0
	c = l1
	B = A
	W = A
	g = A
g:
	aA = m.G1
	if aA == 2 {
		goto h
	}
	e = A
i:
	aH = m.G1
	if aH != 0 {
		goto j
	}
	p = base.B2i32(d == 0)
k:
	aI = m.G1
	if aI == 0 {
		goto l
	}
	D = B
	s = p
m:
	aJ = m.G1
	if s != 0 {
		goto n
	}
	X = 1
o:
	if X != 0 {
		goto p
	}
	E = D
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	I = E
	q = s
	f = g
s:
	aP = m.G1
	if aP == 0 {
		goto t
	}
	K = I
u:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(e == 1) != 0 {
		goto v
	}
w:
	aS = m.G1
	if aS == 0 {
		goto x
	}
	ad = K
y:
	aT = m.G1
	if aT == 0 {
		goto z
	}
	u = ad
	L = q
A:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
	i = c
C:
	bt = m.G1
	if bt == 0 {
		goto D
	}
	G = L
E:
	bu = m.G1
	if bu == 0 {
		goto F
	}
G:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
b:
	bx = m.G1
	if bx == 0 {
		goto I
	}
	v = i
	w = u
	x = G
	y = f
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bA = m.G1
	if bA == 0 {
		goto L
	}
	P = v
	Q = w
	R = x
	S = y
M:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	bD = m.G1
	if bD == 0 {
		goto P
	}
	H = P
	T = Q
	U = R
	V = S
d:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
R:
	bG = m.G1
	if bG == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(r)+16))
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = av
	c = az
	B = aw
	W = ax
	g = ay
	goto g
a:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = o
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 20
	m.StepsLeft = b
	return 0
h:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	e = aG
	goto i
j:
	p = W
	goto k
l:
	if p != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	if d&3 != 0 {
		v = c
		w = B
		x = p
		y = g
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if C&2048 != 0 {
		v = c
		w = C
		x = p
		y = g
		goto c
	}
	D = C
	s = base.B2i32(C&16415 != 16389)
	goto m
n:
	X = aJ
	goto o
p:
	aK = m.G1
	Y = 0
	if base.B2i32(aK == Y)|base.B2i32(e == Y) != 0 {
		goto T
	}
U:
	aM = m.G1
	if aM != 0 {
		goto V
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = aN
W:
	E = Z
	goto q
T:
	m.StepsLeft = b - 1
	Fn5918(m, d)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		j = c
		k = D
		l = s
		n = g
		o = 0
		goto a
	}
	goto U
V:
	Z = D
	goto W
r:
	if E&31 != 12 {
		P = c
		Q = E
		R = s
		S = g
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = aa & -2
	I = ab
	q = ab
	f = aa
	goto s
t:
	F = I
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 17161264 {
		ad = F
		goto y
	}
	J = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if J != 0 {
		F = J
		goto X
	}
	K = J
	goto u
v:
	m.StepsLeft = b - 1
	Fn2371(m, q, 17161264)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aR = m.G1
	if aR == ac {
		j = c
		k = K
		l = q
		n = f
		o = ac
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ae = d + 20
	if f&1 == 0 {
		goto Y
	}
	t = ae
Z:
	if c&-3 != 0 {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = 0
	m.StepsLeft = b
	return 2
Y:
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	t = aU
	goto Z
ac:
	u = t
	L = af
	goto A
aa:
	if c&3 != 0 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&31 != 5 {
		H = c
		T = t
		U = q
		V = f
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af != 0 {
		goto ac
	}
	goto ab
B:
	ag = 0
	aX = m.G1
	if aX == 2 {
		goto ad
	}
	h = c
	ai = ag
ae:
	a4 = m.G1
	if a4 == 2 {
		goto af
	}
	aj = ag
ag:
	bb = m.G1
	if bb == 0 {
		goto ah
	}
	N = ai
ai:
	bd = m.G1
	if bd == 0 {
		goto aj
	}
	O = N
ak:
	bf = m.G1
	ak = 0
	if base.B2i32(bf == ak)|base.B2i32(aj == ak) != 0 {
		goto al
	}
	am = h
am:
	an = am
an:
	bi = m.G1
	if bi == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bs = m.G1
	if bs == 1 {
		j = c
		k = u
		l = L
		n = f
		o = 2
		goto a
	}
	i = ap
	goto C
ad:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	h = a2
	ai = a3
	goto ae
ap:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = h
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = O
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	ap = 0
	goto e
af:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	aj = ba
	goto ag
ah:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	N = base.B2i32(bc&18432 == 2048)
	goto ai
aj:
	if N != 0 {
		an = h
		goto an
	}
	m.StepsLeft = b - 1
	be = Fn4410(m, h)
	a = m.M
	b = m.StepsLeft
	O = be
	goto ak
al:
	al = 1
	m.StepsLeft = b - 1
	bg = Fn5886(m, O, h, al)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == al {
		goto ap
	}
	am = bg
	goto am
ao:
	ap = an
	goto e
D:
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = i
	G = base.B2i32(i == 0)
	goto E
F:
	if G != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto G
H:
	m.StepsLeft = b - 1
	Fn2819(m, d, i)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		j = i
		k = u
		l = G
		n = f
		o = 3
		goto a
	}
	goto b
I:
	m.StepsLeft = b
	return 2
J:
	m.StepsLeft = b - 1
	Fn2455(m, d)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		j = v
		k = w
		l = x
		n = y
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.StepsLeft = b - 1
	Fn2372(m, d, 16852670)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		j = P
		k = Q
		l = R
		n = S
		o = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	m.StepsLeft = b - 1
	Fn2348(m, H, 5)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		j = H
		k = T
		l = U
		n = V
		o = 6
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn166(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5918(m, c)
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
	if G == 17161264 {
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
	Fn2371(m, F, 17161264)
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
	if P == 17997472 {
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
	aW = *(*int32)(unsafe.Add(a, _consts[8]))
	h = aW
	goto ag
C:
	m.StepsLeft = b - 1
	Fn2819(m, c, H)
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
	a4 = *(*int32)(unsafe.Add(a, _consts[5]))
	K = a4
	goto L
M:
	m.StepsLeft = b - 1
	Fn2345(m, K, 16885274, 0)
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
	Fn2455(m, k)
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
	Fn2372(m, T, 16852670)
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
func Fn555(m *base.Module, l0 int32, l1 int32) int32 {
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
	bg = Fn4447(m, e, 5, 16845851, 3377)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[10]))
	bR = *(*int32)(unsafe.Add(a, _consts[6]))
	E = bR
	F = bQ
	goto W
X:
	m.StepsLeft = b - 1
	bT = Fn5881(m, E, u, D, F)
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
	cg = *(*int32)(unsafe.Add(a, _consts[9]))
	L = cg
	goto w
x:
	m.StepsLeft = b - 1
	Fn2345(m, L, 16844040, 0)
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
func Fn589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aO = Fn8209(m, y)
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
	aN = Fn8212(m, w, y)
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
	a1 = Fn585(m, b)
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
	a5 = Fn586(m, b, 16928909, n, 0, n)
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
	bd = Fn8209(m, L)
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
	bc = Fn8212(m, J, L)
	a = m.M
	c = m.StepsLeft
	f = bc
	goto X
x:
	O = 0
	ao = 1
	m.StepsLeft = c - 1
	bk = Fn584(m, b, h, O, ao, O, O)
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
func Fn739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if D == 17181080 {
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
	Fn2371(m, j, 17181080)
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
	X = 532
	Y = E
	Z = 533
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
	bE = Fn2501(m, ab, X, Y, Z, G)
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
	Fn2372(m, p, 16818145)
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
	bW = *(*int32)(unsafe.Add(a, _consts[12]))
	C = bW
	goto D
E:
	aB = 0
	bY = m.G1
	if bY == 2 {
		goto Y
	}
	K = 18627540
	L = 16827010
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
	cg = Fn8202(m, L)
	a = m.M
	b = m.StepsLeft
	O = cg
	goto af
ag:
	m.StepsLeft = b - 1
	ci = Fn6292(m, L, O)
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
	cM = Fn6891(m, Q, ai, aj, aJ, aj)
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
	Fn2345(m, ak, 16840846, 0)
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
func Fn910(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn903(m, b, l, v, u, j, ae, ae)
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
	cq = Fn5900(m, ak, aj, Q)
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
	Fn2893(m, cE)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn2893(m, R)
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
	a3 = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[13]))))
	if a3 != 0 {
		as = a3 + 18626971
		goto d
	}
ar:
	a4 = 18627172
	if o < 128 {
		as = a4
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = o
	cY = *(*int32)(unsafe.Add(a, _consts[9]))
	aq = cY
	ar = a4
	goto al
am:
	m.StepsLeft = c - 1
	Fn2345(m, aq, 16883509, y)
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
	dh = Fn6978(m, T, S, a7, t)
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
	dL = Fn5900(m, e, C, r)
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
	dO = Fn619(m, g)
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
	dT = Fn6978(m, X, W, bp, B)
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
	dX = Fn4709(m, d, dW)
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
	d1 = *(*int32)(unsafe.Add(a, _consts[9]))
	ax = d1
	goto aQ
aR:
	m.StepsLeft = c - 1
	Fn2345(m, ax, 16838326, 0)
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
func Fn989(m *base.Module, l0 int32, l1 int32) {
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
		aw = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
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
	x = 17276336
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
func Fn1289(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ah, ai, aj, ak, al, A, am, an, ao, ap, c, l, n, R, aq int32
	var ar, as, at, au, av, aw, f, ax, g, ay, az, S, T, I, h, e int32
	var aA, B, J, K, aB, U, aC, aD, V, aE, W, aF, i, C, j, o int32
	var aG, aH, D, aI, X, aJ, d, p, E, q, aK, aL, F, aM, Y, aN int32
	var aO, Z, aP, aa, ab, L, aQ, k, r, s, t, aR, aS, aT, ac, N int32
	var O, P, aU, aV, G, aW, aX, aY, ad, ae, af, ag, aZ, a0, Q, a1 int32
	var a2, a3, u, v, w, x, y, a4, a5, a6, a7, a8, a9, H, ba, bb int32
	var bc int32
	z = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	c = l0
	l = z
	n = z
	R = z
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	f = z
g:
	ax = m.G1
	if ax != 0 {
		goto h
	}
	g = base.B2i32(c == 0)
i:
	ay = m.G1
	if ay == 0 {
		goto j
	}
	I = l
	h = n
	e = g
k:
	aA = m.G1
	if aA == 0 {
		goto l
	}
	K = I
m:
	aB = m.G1
	U = 0
	if base.B2i32(aB == U)|base.B2i32(f == U) != 0 {
		goto n
	}
o:
	aD = m.G1
	if aD == 0 {
		goto p
	}
	V = K
q:
	aE = m.G1
	if aE == 0 {
		goto r
	}
	p = c
	E = V
	q = h
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	F = p
u:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
w:
	aO = m.G1
	if aO == 0 {
		goto x
	}
	Z = F
y:
	aP = m.G1
	if aP != 0 {
		goto z
	}
	aa = 0
A:
	ab = Z
	L = aa
B:
	aQ = m.G1
	if aQ == 0 {
		goto C
	}
	k = ab
	r = L
	s = q
	t = e
c:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
E:
	aT = m.G1
	if aT == 0 {
		goto F
	}
	ac = k
	N = r
	O = s
	P = t
G:
	aU = m.G1
	if aU == 0 {
		goto H
	}
	G = ac
I:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
K:
	aY = m.G1
	if aY == 0 {
		goto L
	}
	ad = G
	ae = N
	af = O
	ag = P
M:
	aZ = m.G1
	if aZ == 0 {
		goto N
	}
	Q = ad
O:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 4) != 0 {
		goto P
	}
Q:
	a3 = m.G1
	if a3 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 16
	al = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	an = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c = am
	l = an
	n = ap
	R = ao
	goto e
b:
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = y
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 + 4
	a9 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(H))) = u
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = w
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 16
	m.StepsLeft = b
	return 0
f:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	f = aw
	goto g
h:
	g = R
	goto i
j:
	if g != 0 {
		k = c
		r = l
		s = n
		t = g
		goto c
	}
	if c&3 != 0 {
		k = c
		r = l
		s = n
		t = g
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az&31 != 12 {
		k = c
		r = l
		s = n
		t = g
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	T = S & -2
	I = T
	h = S
	e = T
	goto k
l:
	B = I
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 17887224 {
		V = B
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if J != 0 {
		B = J
		goto S
	}
	K = J
	goto m
n:
	m.StepsLeft = b - 1
	Fn2371(m, e, 17887224)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		u = c
		v = K
		w = h
		x = e
		y = 0
		goto b
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	W = c + 20
	if h&1 == 0 {
		goto T
	}
	i = W
U:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if C&1 == 0 {
		ac = i
		N = C
		O = h
		P = e
		goto G
	}
	if C&64 != 0 {
		ad = i
		ae = C
		af = h
		ag = e
		goto M
	}
	j = -2
	o = i + 20
	if o == 0 {
		d = j
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(o)+32))
	if aG == 0 {
		d = j
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if aH == 0 {
		d = j
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if D == 0 {
		d = j
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(D)))
	if aI != o {
		d = j
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if 31 < uint32(X-16180) {
		d = j
		goto a
	}
	if X != 16193 {
		d = 0
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+64))
	d = base.B2i32(aJ == 0)
a:
	p = i
	E = 6
	q = d
	goto s
T:
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	i = aF
	goto U
t:
	switch q {
	case 0:
		Z = p
		goto y
	case 1:
		ab = p
		L = E
		goto B
	default:
	}
	aL = *(*int32)(unsafe.Add(a, uint32(p)+44))
	F = aL
	goto u
v:
	m.StepsLeft = b - 1
	Fn1343(m, q, F)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aN = m.G1
	if aN == Y {
		u = F
		v = E
		w = q
		x = e
		y = Y
		goto b
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	aa = E
	goto A
C:
	m.StepsLeft = b
	return L
D:
	m.StepsLeft = b - 1
	Fn2372(m, k, 16834528)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		u = k
		v = r
		w = s
		x = t
		y = 2
		goto b
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aV = *(*int32)(unsafe.Add(a, _consts[15]))
	G = aV
	goto I
J:
	m.StepsLeft = b - 1
	Fn2345(m, G, 16780507, 0)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		u = G
		v = N
		w = O
		x = P
		y = 3
		goto b
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	a0 = *(*int32)(unsafe.Add(a, _consts[16]))
	Q = a0
	goto O
P:
	m.StepsLeft = b - 1
	Fn2345(m, Q, 16798448, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		u = Q
		v = ae
		w = af
		x = ag
		y = 4
		goto b
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1341(m *base.Module, l0 int32, l1 int32) int32 {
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
	br = Fn4447(m, f, 5, 16845851, 3377)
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
	bW = *(*int32)(unsafe.Add(a, _consts[17]))
	I = bW
	goto ai
aj:
	m.StepsLeft = c - 1
	bY = Fn2825(m, I, 24, 18007488)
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
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 908
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 909
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 17887300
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 922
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
	cu = *(*int32)(unsafe.Add(a, _consts[18]))
	t = cu
	goto au
av:
	if t != 0 {
		v = t
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[19]))
	if !(0 <= P) {
		R = P
		u = 0
		goto aw
	}
	aD = P & 16777215
	cw = *(*int32)(unsafe.Add(a, _consts[20]))
	if aD < cw {
		goto aD
	}
	Q = 0
aE:
	*(*int32)(unsafe.Add(a, _consts[18])) = Q
	T = Q
	goto c
aD:
	cx = *(*int32)(unsafe.Add(a, uint32(aD<<4)+uint32(_consts[21])))
	Q = cx
	goto aE
ax:
	m.StepsLeft = c - 1
	cz = Fn1965(m)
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
	cC = *(*int32)(unsafe.Add(a, _consts[20]))
	if cC <= aF {
		v = 0
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[21])))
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
	cR = Fn1236(m, w, -15)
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
	Fn1343(m, o, y)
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
	X = 923
	Y = d
	Z = 921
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
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aM
	ab = aM
	ac = aa
	goto aK
aL:
	m.StepsLeft = c - 1
	do = Fn2501(m, ab, X, Y, Z, z)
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
func Fn1447(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5918(m, b)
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
	Fn1427(m, b, p)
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
	Fn2345(m, r, 16848992, 0)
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
	Fn2345(m, s, 16847544, 0)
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
	Fn2455(m, t)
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
func Fn1475(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5918(m, b)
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
	Fn1409(m, b)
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
	Fn2455(m, n)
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
	bm = *(*int32)(unsafe.Add(a, _consts[7]))
	R = bm
	S = B
	goto R
S:
	m.StepsLeft = c - 1
	Fn2345(m, R, 16929902, S)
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
func Fn1516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bC = Fn6941(m, bB)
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
	aE = Fn6958(m, bF)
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
	bI = Fn6298(m, x)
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
	b3 = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	ac = b3
	goto Y
Z:
	m.StepsLeft = b - 1
	b5 = Fn2194(m, z, Y, Z, aa, ab, ac)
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
	cq = Fn7129(m, r)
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
	cN = Fn7002(m, J, ap, aq, ar, a4)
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
	Fn6954(m, aw, 0, bd)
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
func Fn1559(m *base.Module, l0 int32, l1 int32) int32 {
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
	bN = Fn4254(m, i)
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
	bT = Fn1439(m, c, j, d)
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
	bX = *(*int32)(unsafe.Add(a, _consts[22]))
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
	ct = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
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
	co = Fn2812(m, z, l, K, aJ, L, ad)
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
	Fn2813(m, f)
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
	dd = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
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
	c8 = Fn2812(m, V, S, T, a6, U, al)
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
	Fn2813(m, g)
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
	dt = Fn2889(m, 0, bn)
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
	Fn2345(m, ar, 16849132, 0)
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
func Fn1603(m *base.Module, l0 int32, l1 int32) int32 {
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
	cj = *(*int32)(unsafe.Add(a, _consts[24]))
	P = cj
	Q = aW ^ v - aW
	goto aa
ab:
	al = 1
	m.StepsLeft = b - 1
	cl = Fn1604(m, P, al, al)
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
	cU = *(*int32)(unsafe.Add(a, _consts[24]))
	T = cU
	U = be ^ y - be
	goto aq
ar:
	as = 1
	m.StepsLeft = b - 1
	cW = Fn1604(m, T, as, as)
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
	db = Fn4266(m, w, V)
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
	dw = *(*int32)(unsafe.Add(a, _consts[24]))
	X = dw
	Y = bp ^ B - bp
	goto aE
aF:
	ay = 1
	m.StepsLeft = b - 1
	dy = Fn1604(m, X, ay, ay)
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
	d6 = Fn4265(m, s, C, 3697)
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
	ed = Fn1671(m, c, C)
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
	eh = Fn4296(m, t, C)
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
func Fn1674(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aO, aP, aQ, aR, aS, l, aT, aU, aV, aW, aX, aY, e, n, ah int32
	var S, ai, T, aZ, a0, a1, a2, a3, a4, a5, f, a6, a7, aj, A, g int32
	var a8, ak, al, am, a9, B, U, z, h, ba, an, V, bb, bc, c, bd int32
	var W, ao, be, X, ap, aq, ar, d, as, C, D, bf, bg, at, au, av int32
	var Y, Z, bh, aw, bi, bj, bk, bl, bm, E, bn, bo, bp, bq, aa, ab int32
	var ac, ax, br, bs, bt, bu, bv, bw, bx, ad, by, bz, o, F, G, i int32
	var bA, ay, bB, bC, bD, bE, ae, bF, af, bG, bH, az, bI, aA, aB, bJ int32
	var bK, bL, bM, bN, bO, H, bP, bQ, bR, aC, aD, bS, ag, bT, j, I int32
	var J, k, bU, p, q, bV, bW, bX, bY, K, bZ, b0, b1, L, b2, b3 int32
	var N, b4, b5, b6, O, b7, aE, b8, b9, ca, cb, cc, aF, cd, ce, P int32
	var aG, cf, cg, ch, ci, cj, ck, cl, aH, cm, cn, Q, R, co, aI, cp int32
	var cq, aJ, cr, cs, ct, cu, cv, cw, cx, aK, cy, cz, cA, aL, cB, aM int32
	var aN, cC, r, s, t, u, v, w, cD, cE, cF, cG, cH, cI, x, cJ int32
	var cK, cL int32
	y = 0
	aO = m.G1
	if aO == 2 {
		goto g
	}
	e = l0
	n = l1
	ah = y
	S = y
	ai = y
	T = y
h:
	aZ = m.G1
	if aZ == 2 {
		goto i
	}
	f = y
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	A = ah
	g = ai
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	B = n
	U = A
	z = S
	h = T
n:
	ba = m.G1
	an = 0
	if base.B2i32(ba == an)|base.B2i32(f == an) != 0 {
		goto o
	}
	c = B
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	d = c
	as = U
	C = z
	D = h
r:
	bf = m.G1
	if bf == 0 {
		goto s
	}
	Z = as
t:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	ag = d
v:
	bT = m.G1
	if bT == 0 {
		aN = ag
		goto w
	}
	j = ag
	I = Z
	J = C
	k = D
b:
	bU = m.G1
	if bU == 0 {
		goto x
	}
	p = I
	q = J
y:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
A:
	bX = m.G1
	if bX == 0 {
		goto B
	}
	K = e
C:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
	L = K
E:
	b2 = m.G1
	if b2 == 0 {
		goto F
	}
	N = j
G:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	O = N
I:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
	aM = O
K:
	aN = aM
w:
	cC = m.G1
	if cC == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = aT
	n = aY
	ah = aU
	S = aV
	ai = aW
	T = aX
	goto h
a:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = w
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(x))) = r
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = v
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 24
	m.StepsLeft = b
	return 0
i:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	f = a5
	goto j
k:
	a7 = m.G0
	aj = a7 - 16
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
	a9 = *(*int32)(unsafe.Add(a, _consts[24]))
	B = a9
	U = am
	z = am - al
	h = ak
	goto n
o:
	V = 1
	m.StepsLeft = b - 1
	bb = Fn1604(m, B, V, V)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == V {
		r = e
		s = B
		t = U
		u = z
		v = h
		w = 0
		goto a
	}
	c = bb
	goto p
q:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W&16384 != 0 {
		goto M
	}
	be = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(be))) = z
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
	bg = base.B2i32(d == 0)
	if d == 0 {
		Y = bg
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
	bi = m.G1
	if bi == 2 {
		goto O
	}
	aa = e
	ab = d
	ac = 3713
	ax = aw
P:
	br = m.G1
	if br == 2 {
		goto Q
	}
	ad = aw
R:
	by = m.G1
	if by == 0 {
		goto S
	}
	F = aa
	G = ab
	i = ax
T:
	bA = m.G1
	ay = 0
	if base.B2i32(bA == ay)|base.B2i32(ad == ay) != 0 {
		goto U
	}
V:
	bC = m.G1
	if bC == 0 {
		goto W
	}
	ae = F
X:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(ad == 1) != 0 {
		goto Y
	}
	az = G
Z:
	bI = m.G1
	if bI == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aD = 1
	bS = m.G1
	if bS == aD {
		r = e
		s = d
		t = Z
		u = C
		v = D
		w = aD
		goto a
	}
	ag = aC
	goto v
O:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 16
	bm = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(E)))
	bo = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(E)+12))
	aa = bn
	ab = bo
	ac = bp
	ax = bq
	goto P
e:
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = aB
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 4
	bO = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aA
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = i
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 16
	aC = 0
	goto d
Q:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	ad = bx
	goto R
S:
	bz = m.G0
	o = bz - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aa
	F = o + 12
	G = o + 8
	i = o
	goto T
U:
	m.StepsLeft = b - 1
	Fn4236(m, F, G)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		aA = F
		aB = 0
		goto e
	}
	goto V
W:
	bD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ae = bE
	goto X
Y:
	af = 1
	m.StepsLeft = b - 1
	bG = Fn6978(m, ae, ac, af, i)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == af {
		aA = ae
		aB = af
		goto e
	}
	az = bG
	goto Z
aa:
	m.G0 = i + 16
	aC = az
	goto d
x:
	p = g + 12
	q = g + 8
	goto y
z:
	m.StepsLeft = b - 1
	Fn1670(m, e, j, p, q)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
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
	bY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	K = bY
	goto C
D:
	m.StepsLeft = b - 1
	b0 = Fn1619(m, K)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		r = K
		s = j
		t = p
		u = q
		v = k
		w = 3
		goto a
	}
	L = b0
	goto E
F:
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = b3
	goto G
H:
	m.StepsLeft = b - 1
	b5 = Fn1619(m, N)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		r = L
		s = N
		t = p
		u = q
		v = k
		w = 4
		goto a
	}
	O = b5
	goto I
J:
	aE = 0
	b8 = m.G1
	if b8 == 2 {
		goto ab
	}
	P = O
	aG = aE
ac:
	cf = m.G1
	if cf == 2 {
		goto ad
	}
	aH = aE
ae:
	cm = m.G1
	if cm == 0 {
		goto af
	}
	R = aG
ag:
	co = m.G1
	aI = 0
	if base.B2i32(co == aI)|base.B2i32(aH == aI) != 0 {
		goto ah
	}
	aJ = P
ai:
	cr = m.G1
	if cr == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cB = m.G1
	if cB == 1 {
		r = L
		s = O
		t = p
		u = q
		v = k
		w = 5
		goto a
	}
	aM = aL
	goto K
ab:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 8
	cc = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(aF)))
	ce = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	P = cd
	aG = ce
	goto ac
ak:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = P
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = R
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 8
	aL = 0
	goto f
ad:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	aH = cl
	goto ae
af:
	cn = m.G0
	Q = cn - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = L
	R = Q
	goto ag
ah:
	m.StepsLeft = b - 1
	cp = Fn1416(m, 2, R)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto ak
	}
	aJ = cp
	goto ai
aj:
	m.G0 = R + 16
	aL = aJ
	goto f
L:
	m.G0 = g + 16
	m.StepsLeft = b
	return aN
}
func Fn1743(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aO, aP, aQ, aR, aS, f, aT, aU, aV, aW, aX, aY, c, j, ah int32
	var X, ai, t, aZ, a0, a1, a2, a3, a4, a5, k, a6, a7, Y, aj, a8 int32
	var u, d, a9, v, ba, bb, w, l, n, bc, ak, bd, be, x, bf, al int32
	var Z, am, an, y, g, e, bg, bh, z, bi, A, bj, o, bk, bl, bm int32
	var bn, bo, B, bp, bq, br, bs, C, ao, ap, aq, bt, bu, bv, bw, bx int32
	var by, bz, ar, bA, bB, aa, as, at, au, av, aw, bC, D, bD, ax, E int32
	var ay, F, bE, az, bF, aA, aB, aC, aD, aE, bG, ab, ac, bH, aF, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, G, bQ, bR, bS, aG, bT, aH, bU, bV int32
	var H, bW, I, bX, bY, J, p, q, bZ, b0, b1, K, b2, aI, ad, aJ int32
	var aK, L, N, O, b3, ae, P, b4, b5, b6, Q, b7, b8, b9, r, aL int32
	var R, aM, s, ca, cb, S, cc, cd, af, ce, aN, cf, ag, cg, T, U int32
	var V, W, ch, ci, cj, ck, cl, cm, h, cn, co, cp int32
	i = 0
	aO = m.G1
	if aO == 2 {
		goto j
	}
	c = l0
	j = l1
	ah = i
	X = i
	ai = i
	t = i
k:
	aZ = m.G1
	if aZ == 2 {
		goto l
	}
	k = i
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	u = ah
	d = ai
o:
	a9 = m.G1
	if a9 == 0 {
		goto p
	}
	w = u
	l = X
	n = t
q:
	bc = m.G1
	ak = 0
	if base.B2i32(bc == ak)|base.B2i32(k == ak) != 0 {
		goto r
	}
	x = w
s:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	am = x
	an = l
u:
	y = am
	g = an
	e = n
b:
	bg = m.G1
	if bg == 0 {
		goto v
	}
	z = y
w:
	bi = m.G1
	if bi == 0 {
		goto x
	}
	A = z
y:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(k == 1) != 0 {
		goto z
	}
A:
	aH = A
B:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	H = aH
D:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	J = H
	p = g
	q = e
F:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(k == 2) != 0 {
		goto G
	}
	K = J
H:
	b2 = m.G1
	if b2 == 0 {
		goto I
	}
	aJ = K
	aK = p
J:
	L = aJ
	N = aK
	O = q
c:
	b3 = m.G1
	if b3 == 0 {
		goto K
	}
	ae = L
	P = N
L:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(k == 3) != 0 {
		goto M
	}
	Q = P
N:
	b7 = m.G1
	if b7 == 0 {
		goto O
	}
P:
	s = Q
d:
	ca = m.G1
	if ca == 0 {
		goto Q
	}
R:
	ag = s
e:
	cg = m.G1
	if cg == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aT
	j = aY
	ah = aU
	X = aV
	ai = aW
	t = aX
	goto k
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = W
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = V
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 24
	m.StepsLeft = b
	return 0
l:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	k = a5
	goto m
n:
	a7 = m.G0
	Y = a7 - 16
	m.G0 = Y
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = aj
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	u = base.B2i32(a8&1 == aj)
	d = Y
	goto o
p:
	if u != 0 {
		y = u
		g = X
		e = t
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+96)))
	ba = base.B2i32(v == 0)
	if v == 0 {
		y = v
		g = ba
		e = t
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	w = v
	l = bb
	n = d + 12
	goto q
r:
	m.StepsLeft = b - 1
	bd = Fn5818(m, w, l, n)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		T = w
		U = l
		V = n
		W = 0
		goto a
	}
	x = bd
	goto s
t:
	al = base.B2i32(x == 0)
	if x == 0 {
		y = al
		g = l
		e = n
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z != 0 {
		ag = Z
		goto e
	}
	am = al
	an = Z
	goto u
v:
	bh = *(*int32)(unsafe.Add(a, _consts[25]))
	z = bh
	goto w
x:
	if z != 0 {
		aH = z
		goto B
	}
	A = d + 4
	goto y
z:
	o = 0
	bk = m.G1
	if bk == 2 {
		goto T
	}
	C = A
	ao = o
	ap = o
	aq = o
U:
	bt = m.G1
	if bt == 2 {
		goto V
	}
	ar = o
W:
	bA = m.G1
	if bA == 0 {
		goto X
	}
	ax = o
	E = ao
	ay = ap
	F = aq
Y:
	bE = m.G1
	if bE == 0 {
		goto Z
	}
	ac = ay
aa:
	bH = m.G1
	aF = 0
	if base.B2i32(bH == aF)|base.B2i32(ar == aF) != 0 {
		goto ab
	}
f:
	bJ = m.G1
	if bJ == 0 {
		goto ac
	}
g:
	aG = 1
	bT = m.G1
	if bT == aG {
		T = A
		U = g
		V = e
		W = aG
		goto a
	}
	goto A
T:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 16
	bo = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bo)))
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	bq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	br = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = bp
	ao = bs
	ap = bq
	aq = br
	goto U
ad:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(G))) = C
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = E
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	goto g
V:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ar = bz
	goto W
X:
	bB = m.G0
	aa = bB - 16
	m.G0 = aa
	as = *(*int32)(unsafe.Add(a, _consts[26]))
	at = *(*int32)(unsafe.Add(a, _consts[25]))
	if at != 0 {
		D = at
		goto h
	}
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = au
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(au+28)))
	if aw == av {
		D = av
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	D = bC
h:
	bD = *(*int32)(unsafe.Add(a, uint32(as+44)))
	ax = base.B2i32(D != bD)
	E = aa
	ay = D
	F = as
	goto Y
Z:
	if ax == 0 {
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, _consts[25]))
	if aB != 0 {
		ab = aB
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = aC
	aD = 0
	aE = *(*int32)(unsafe.Add(a, uint32(aC+28)))
	if aE == aD {
		ab = aD
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	ab = bG
i:
	ac = ab
	goto aa
ae:
	az = F + 48
	bF = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = bF + 1
	*(*int32)(unsafe.Add(a, uint32(az))) = aA
	*(*int32)(unsafe.Add(a, uint32(C))) = aA
	goto f
ab:
	m.StepsLeft = b - 1
	Fn7437(m, ac, F, C)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto ad
	}
	goto f
ac:
	m.G0 = E + 16
	goto g
C:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	H = base.B2i32(bV&1 == 0)
	goto D
E:
	if H != 0 {
		L = H
		N = g
		O = e
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+96)))
	bX = base.B2i32(I == 0)
	if I == 0 {
		L = I
		N = bX
		O = e
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	J = I
	p = bY
	q = d + 12
	goto F
G:
	m.StepsLeft = b - 1
	b0 = Fn5818(m, J, p, q)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		T = J
		U = p
		V = q
		W = 2
		goto a
	}
	K = b0
	goto H
I:
	aI = base.B2i32(K == 0)
	if K == 0 {
		L = aI
		N = p
		O = q
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ad != 0 {
		s = ad
		goto d
	}
	aJ = aI
	aK = ad
	goto J
K:
	ae = c + 16
	P = d + 8
	goto L
M:
	m.StepsLeft = b - 1
	b5 = Fn1740(m, ae, c, j, P)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		T = ae
		U = P
		V = O
		W = 3
		goto a
	}
	Q = b5
	goto N
O:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b8 == 0 {
		s = Q
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	r = b9
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = r & -16385
	if aL == r {
		s = Q
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if r == R {
		goto ag
	}
	aM = R
ah:
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if r != R {
		r = R
		goto af
	}
	goto P
ag:
	aM = aL
	goto ah
Q:
	cb = *(*int32)(unsafe.Add(a, _consts[25]))
	if cb != 0 {
		ag = s
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[26]))
	cc = *(*int32)(unsafe.Add(a, uint32(S+184)))
	cd = *(*int32)(unsafe.Add(a, uint32(S+44)))
	if cc == cd {
	}
	af = S + 48
	ce = *(*int32)(unsafe.Add(a, uint32(af)))
	aN = ce - 1
	*(*int32)(unsafe.Add(a, uint32(af))) = aN
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aN
	cf = *(*int32)(unsafe.Add(a, uint32(af)))
	if cf == 0 {
		goto ai
	}
aj:
	goto R
ai:
	*(*int32)(unsafe.Add(a, uint32(S+44))) = 0
	goto aj
S:
	m.G0 = d + 16
	m.StepsLeft = b
	return ag
}
func Fn1827(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, bQ, bR, bS, bT, bU, g, bV, bW, bX, bY, bZ, b0, b1, b2, ai int32
	var l, aV, aW, aX, aj, E, F, b3, b4, b5, b6, b7, b8, b9, n, ca int32
	var cb, G, aY, aZ, a0, cc, a1, ak, a2, al, H, o, R, cd, a3, S int32
	var ce, cf, cg, ch, ci, I, cj, ck, cl, cm, cn, am, T, a4, an, a5 int32
	var co, cp, cq, cr, cs, ct, cu, ao, cv, a6, ap, aq, ar, cw, a7, cx int32
	var cy, v, cz, a8, cA, cB, a9, as, cC, ba, cD, cE, bb, bc, bd, cF int32
	var cG, cH, cI, cJ, cK, J, cL, cM, cN, be, cO, d, cP, cQ, K, bf int32
	var cR, cS, bg, cT, bh, cU, bi, bj, p, q, h, bk, e, cV, cW, cX int32
	var bl, cY, U, cZ, at, c0, c1, c2, c3, c4, au, c5, c6, c7, V, W int32
	var L, c8, c9, da, db, dc, dd, de, i, df, bm, av, dg, dh, X, di int32
	var dj, bn, dk, c, dl, dm, N, dn, bo, do, dp, dq, bp, w, dr, ds int32
	var aw, dt, bq, br, Y, du, dv, dw, Z, dx, O, ax, dy, dz, dA, P int32
	var dB, dC, ay, dD, dE, dF, az, dG, bs, bt, bu, dH, dI, dJ, bv, aa int32
	var dK, r, s, t, u, dL, dM, dN, dO, dP, dQ, aA, dR, dS, dT, bw int32
	var dU, ab, dV, aB, dW, dX, dY, dZ, d0, aC, d1, d2, d3, aD, f, bx int32
	var d4, d5, d6, d7, d8, d9, ea, aE, eb, ec, aF, by, ac, ed, ee, ef int32
	var bz, eg, eh, aG, ei, ad, ej, ek, bA, el, bB, em, bC, bD, en, eo int32
	var ep, eq, er, es, aH, et, eu, ev, bE, ew, bF, ex, bG, aI, ey, ez int32
	var eA, aJ, eB, aK, aL, ae, aM, aN, eC, eD, aO, eE, bH, eF, eG, eH int32
	var eI, eJ, aP, eK, eL, eM, aQ, aR, bI, eN, eO, eP, eQ, eR, eS, eT int32
	var aS, eU, eV, Q, eW, af, ag, eX, bJ, eY, eZ, bK, e0, ah, e1, aT int32
	var e2, e3, bL, e4, bM, bN, e5, e6, e7, e8, e9, fa, aU, fb, fc, fd int32
	var bO, fe, bP, ff, x, y, z, A, B, C, D, fg, fh, fi, fj, fk int32
	var fl, j, fm, fn, fo int32
	k = 0
	bQ = m.G1
	if bQ == 2 {
		goto m
	}
	ai = l0
	l = l1
	aV = k
	aW = k
	aX = k
	aj = k
	E = k
	F = k
n:
	b3 = m.G1
	if b3 == 2 {
		goto o
	}
	n = k
p:
	ca = m.G1
	if ca == 0 {
		goto q
	}
	al = ai
	H = aV
	o = aW
	R = aX
r:
	cd = m.G1
	a3 = 0
	if base.B2i32(cd == a3)|base.B2i32(n == a3) != 0 {
		goto s
	}
	d = aj
t:
	cP = m.G1
	cQ = m.G1
	if cQ != 0 {
		goto u
	}
	K = base.B2i32(o <= 0)
v:
	if K != 0 {
		goto w
	}
	bf = 1
x:
	if bf == 0 {
		aK = K
		aL = H
		ae = o
		aM = E
		aN = F
		goto d
	}
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(n == 1) != 0 {
		goto y
	}
	bh = K
z:
	cU = m.G1
	if cU == 0 {
		goto A
	}
	bi = bh
	bj = o
	p = E
	q = F
B:
	h = bi
	bk = H
	e = bj
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = m.G1
	if cV == 0 {
		goto D
	}
	U = bk
E:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	ab = U
G:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(n == 3) != 0 {
		goto H
	}
	bF = ab
I:
	ex = m.G1
	if ex == 0 {
		goto J
	}
	aI = bF
K:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(n == 4) != 0 {
		goto L
	}
	aJ = aI
M:
	eB = m.G1
	if eB == 0 {
		goto N
	}
	aK = h
	aL = aJ
	ae = e
	aM = p
	aN = q
d:
	eC = m.G1
	if eC == 0 {
		goto O
	}
	aO = aK
P:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(n == 5) != 0 {
		goto Q
	}
	bP = ae
R:
	ff = m.G1
	if ff == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 32
	bU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = bV
	l = b2
	aV = bX
	aW = bW
	aX = bY
	aj = bZ
	E = b0
	F = b1
	goto n
b:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = D
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = C
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 32
	m.StepsLeft = b
	return 0
o:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	n = b9
	goto p
q:
	cb = m.G0
	G = cb - 16
	m.G0 = G
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if aY&8192 != 0 {
		goto T
	}
	a0 = l + 12
	cc = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = a0
	ak = cc
U:
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 16810768
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	a2 = base.B2i32(1 < ak)
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = a2
	al = a2
	H = a1
	o = ak
	R = G
	goto r
T:
	aZ = int32(uint32(aY) >> 15)
	a1 = aZ
	ak = aZ & 127
	goto U
s:
	S = 0
	ce = m.G1
	if ce == 2 {
		goto V
	}
	am = 16805125
	T = R
	a4 = S
	an = S
	a5 = S
W:
	co = m.G1
	if co == 2 {
		goto X
	}
	ao = S
Y:
	cv = m.G1
	if cv == 0 {
		goto Z
	}
	aq = a4
	ar = a5
aa:
	cw = m.G1
	a7 = 0
	if base.B2i32(cw == a7)|base.B2i32(ao == a7) != 0 {
		goto ab
	}
	v = aq
ac:
	cz = m.G1
	if cz == 0 {
		goto ad
	}
	as = an
ae:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(ao == 1) != 0 {
		goto af
	}
ag:
	cE = m.G1
	if cE == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cO = m.G1
	if cO == 1 {
		x = al
		y = H
		z = o
		A = aj
		B = E
		C = F
		D = 0
		goto b
	}
	d = be
	goto t
V:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 20
	ci = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(I)))
	ck = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(I)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(I)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(I)+4))
	am = cj
	T = cn
	a4 = ck
	an = cl
	a5 = cm
	goto W
f:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = bd
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(J))) = am
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bb
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bc
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = ar
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 20
	be = 0
	goto e
X:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	ao = cu
	goto Y
Z:
	a6 = m.G0
	ap = a6 - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = T
	aq = a6
	ar = ap
	goto aa
ab:
	m.StepsLeft = b - 1
	cx = Fn5912(m, 120)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		bb = aq
		bc = an
		bd = 0
		goto f
	}
	v = cx
	goto ac
ad:
	a8 = v + 16
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	if cA&32 != 0 {
		goto ai
	}
	a9 = a8
aj:
	as = a9
	goto ae
ai:
	cB = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = cB
	goto aj
af:
	m.StepsLeft = b - 1
	Fn5799(m, v, as, am, T)
	a = m.M
	b = m.StepsLeft
	ba = 1
	cD = m.G1
	if cD == ba {
		bb = v
		bc = as
		bd = ba
		goto f
	}
	goto ag
ah:
	m.G0 = ar + 16
	be = v
	goto e
u:
	K = al
	goto v
w:
	bf = cP
	goto x
y:
	m.StepsLeft = b - 1
	cS = Fn5919(m, d, 16956812, 2)
	a = m.M
	b = m.StepsLeft
	bg = 1
	cT = m.G1
	if cT == bg {
		x = K
		y = H
		z = o
		A = d
		B = E
		C = F
		D = bg
		goto b
	}
	bh = cS
	goto z
A:
	bi = 0
	bj = o - 1
	p = l + 12
	q = l + 20
	goto B
D:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if cW&32 != 0 {
		goto ak
	}
	cX = *(*int32)(unsafe.Add(a, uint32(q)))
	bl = cX
al:
	cY = *(*int32)(unsafe.Add(a, uint32(bl+h)))
	U = cY
	goto E
ak:
	bl = p
	goto al
F:
	at = 0
	c0 = m.G1
	if c0 == 2 {
		goto am
	}
	V = U
	W = at
	L = at
an:
	c8 = m.G1
	if c8 == 2 {
		goto ao
	}
	i = at
ap:
	df = m.G1
	bm = 0
	if base.B2i32(df == bm)|base.B2i32(i == bm) != 0 {
		goto aq
	}
	X = V
ar:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(i == 1) != 0 {
		goto as
	}
	c = X
at:
	dl = m.G1
	if dl == 0 {
		goto au
	}
	N = W
av:
	dn = m.G1
	if N != 0 {
		goto aw
	}
	bo = 1
ax:
	if bo != 0 {
		goto ay
	}
	w = N
az:
	dr = m.G1
	if dr == 0 {
		goto aA
	}
	aw = L
aB:
	dt = m.G1
	if dt|aw == 0 {
		goto aC
	}
	Y = aw
aD:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(i == 3) != 0 {
		goto aE
	}
	Z = w
aF:
	dx = m.G1
	if dx == 0 {
		goto aG
	}
	O = Z
	ax = Y
aH:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(i == 4) != 0 {
		goto aI
	}
	P = ax
aJ:
	dB = m.G1
	if dB == 0 {
		goto aK
	}
	ay = O
aL:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(i == 5) != 0 {
		goto aM
	}
	az = ay
aN:
	dG = m.G1
	if az != 0 {
		goto aO
	}
	bs = 1
aP:
	if bs == 0 {
		aa = c
		goto c
	}
	bt = az
	bu = P
aQ:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(i == 6) != 0 {
		goto aR
	}
	bv = c
aS:
	aa = bv
c:
	dK = m.G1
	if dK == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dU = m.G1
	if dU == 1 {
		x = h
		y = U
		z = e
		A = d
		B = p
		C = q
		D = 2
		goto b
	}
	ab = bw
	goto G
am:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 12
	c4 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(au)))
	c6 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	V = c5
	W = c7
	L = c6
	goto an
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = u
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = r
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = t
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 12
	bw = 0
	goto g
ao:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	i = de
	goto ap
aq:
	av = 0
	m.StepsLeft = b - 1
	dg = Fn7065(m, V, 2865, av, av)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		r = V
		s = W
		t = L
		u = av
		goto a
	}
	X = dg
	goto ar
as:
	m.StepsLeft = b - 1
	dj = Fn5940(m, X)
	a = m.M
	b = m.StepsLeft
	bn = 1
	dk = m.G1
	if dk == bn {
		r = X
		s = W
		t = L
		u = bn
		goto a
	}
	c = dj
	goto at
au:
	m.StepsLeft = b - 1
	dm = Fn1972(m)
	a = m.M
	b = m.StepsLeft
	N = dm
	goto av
aw:
	bo = dn
	goto ax
ay:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(i == 2) != 0 {
		goto aU
	}
	bp = N
aV:
	w = bp
	goto az
aU:
	m.StepsLeft = b - 1
	dp = Fn1968(m)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		r = c
		s = N
		t = L
		u = 2
		goto a
	}
	bp = dp
	goto aV
aA:
	ds = *(*int32)(unsafe.Add(a, uint32(w+12)))
	aw = base.B2i32(ds != 1)
	goto aB
aC:
	m.StepsLeft = b - 1
	bq = Fn1916(m, w)
	a = m.M
	b = m.StepsLeft
	br = base.B2i32(bq == 0)
	if bq == 0 {
		O = w
		ax = br
		goto aH
	}
	Y = br
	goto aD
aE:
	m.StepsLeft = b - 1
	dv = Fn5896(m, c)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		r = c
		s = w
		t = Y
		u = 3
		goto a
	}
	Z = dv
	goto aF
aG:
	if Z == 0 {
		bt = Z
		bu = Y
		goto aQ
	}
	aa = c
	goto c
aI:
	m.StepsLeft = b - 1
	dz = Fn1921(m, c)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		r = c
		s = O
		t = ax
		u = 4
		goto a
	}
	P = dz
	goto aJ
aK:
	dC = base.B2i32(O == P)
	if O == P {
		aa = c
		goto c
	}
	ay = dC
	goto aL
aM:
	m.StepsLeft = b - 1
	dE = Fn5896(m, c)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		r = c
		s = ay
		t = P
		u = 5
		goto a
	}
	az = dE
	goto aN
aO:
	bs = dG
	goto aP
aR:
	m.StepsLeft = b - 1
	dI = Fn6013(m, c)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		r = c
		s = bt
		t = bu
		u = 6
		goto a
	}
	bv = dI
	goto aS
aT:
	bw = aa
	goto g
H:
	aB = 0
	dW = m.G1
	if dW == 2 {
		goto aW
	}
	aD = d
	f = ab
	bx = aB
aX:
	d4 = m.G1
	if d4 == 2 {
		goto aY
	}
	aE = aB
aZ:
	eb = m.G1
	if eb == 0 {
		goto a0
	}
	by = aB
	ac = bx
a1:
	ed = m.G1
	if ed == 0 {
		goto a2
	}
a3:
	ef = m.G1
	bz = 0
	if base.B2i32(ef == bz)|base.B2i32(aE == bz) != 0 {
		goto a4
	}
	aG = f
a5:
	ei = m.G1
	if ei == 0 {
		goto a6
	}
a7:
	ad = aG
a8:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(aE == 1) != 0 {
		goto a9
	}
	bB = ad
ba:
	em = m.G1
	if em == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ew = m.G1
	if ew == 1 {
		x = h
		y = ab
		z = e
		A = d
		B = p
		C = q
		D = 3
		goto b
	}
	bF = bE
	goto I
aW:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 12
	d0 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aD = d1
	f = d2
	bx = d3
	goto aX
i:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = bD
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = ac
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 12
	bE = 0
	goto h
aY:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aE = ea
	goto aZ
a0:
	ec = m.G0
	aF = ec - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = f
	by = base.B2i32(f == 0)
	ac = aF
	goto a1
a2:
	if by != 0 {
		goto j
	}
	if f&3 != 0 {
		goto j
	}
	ee = *(*int32)(unsafe.Add(a, uint32(f)))
	if ee&31 == 5 {
		ad = f
		goto a8
	}
j:
	goto a3
a4:
	m.StepsLeft = b - 1
	eg = Fn4447(m, f, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		bC = f
		bD = 0
		goto i
	}
	aG = eg
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aG
	goto a7
a9:
	m.StepsLeft = b - 1
	ek = Fn5987(m, aD, ad)
	a = m.M
	b = m.StepsLeft
	bA = 1
	el = m.G1
	if el == bA {
		bC = ad
		bD = bA
		goto i
	}
	bB = ek
	goto ba
bb:
	m.G0 = ac + 16
	bE = bB
	goto h
J:
	bG = base.B2i32(e == 0)
	if e == 0 {
		aK = h
		aL = bG
		ae = e
		aM = p
		aN = q
		goto d
	}
	aI = bG
	goto K
L:
	m.StepsLeft = b - 1
	ez = Fn5919(m, d, 16957001, 2)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		x = h
		y = aI
		z = e
		A = d
		B = p
		C = q
		D = 4
		goto b
	}
	aJ = ez
	goto M
N:
	h = h + 4
	bk = aJ
	e = e - 1
	goto C
O:
	eD = *(*int32)(unsafe.Add(a, _consts[7]))
	aO = eD
	goto P
Q:
	bH = 0
	eF = m.G1
	if eF == 2 {
		goto bc
	}
	aQ = aO
	aR = d
	bI = bH
bd:
	eN = m.G1
	if eN == 2 {
		goto be
	}
	aS = bH
bf:
	eU = m.G1
	if eU == 0 {
		goto bg
	}
	af = aR
	ag = bI
bh:
	eX = m.G1
	bJ = 0
	if base.B2i32(eX == bJ)|base.B2i32(aS == bJ) != 0 {
		goto bi
	}
	bK = af
bj:
	e0 = m.G1
	if e0 != 0 {
		goto bk
	}
	ah = ag + 8
bl:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aS == 1) != 0 {
		goto bm
	}
	bL = ah
bn:
	e4 = m.G1
	if e4 == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fe = m.G1
	if fe == 1 {
		x = aO
		y = aL
		z = ae
		A = d
		B = aM
		C = aN
		D = 5
		goto b
	}
	bP = bO
	goto R
bc:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 12
	eJ = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(aP)))
	eL = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aQ = eK
	aR = eM
	bI = eL
	goto bd
l:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = bN
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aQ
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(aU)+8)) = ag
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 12
	bO = 0
	goto k
be:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	aS = eT
	goto bf
bg:
	eV = m.G0
	Q = eV - 16
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aR
	eW = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = eW
	af = Q + 8
	ag = Q
	goto bh
bi:
	m.StepsLeft = b - 1
	eY = Fn5960(m, af)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		bM = af
		bN = 0
		goto l
	}
	bK = eY
	goto bj
bk:
	ah = bK
	goto bl
bm:
	aT = 1
	m.StepsLeft = b - 1
	e2 = Fn4440(m, aT, ah, aQ)
	a = m.M
	b = m.StepsLeft
	e3 = m.G1
	if e3 == aT {
		bM = ah
		bN = aT
		goto l
	}
	bL = e2
	goto bn
bo:
	m.G0 = ag + 16
	bO = bL
	goto k
S:
	m.G0 = R + 16
	m.StepsLeft = b
	return bP
}
func Fn1889(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = 18652948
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
	x = 18654428
C:
	h = x
	goto b
A:
	h = 18652944
	goto b
z:
	h = 18652940
	goto b
B:
	x = 18652876
	goto C
g:
	switch i {
	case 0:
		j = 18652948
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
	y = 18654428
G:
	j = y
	goto c
E:
	j = 18652944
	goto c
D:
	j = 18652940
	goto c
F:
	y = 18652876
	goto G
h:
	switch k {
	case 0:
		l = 18652948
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
	z = 18654428
K:
	l = z
	goto d
I:
	l = 18652944
	goto d
H:
	l = 18652940
	goto d
J:
	z = 18652876
	goto K
i:
	switch n {
	case 0:
		o = 18652948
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
	A = 18654428
O:
	o = A
	goto e
M:
	o = 18652944
	goto e
L:
	o = 18652940
	goto e
N:
	A = 18652876
	goto O
r:
	m.StepsLeft = d - 1
	ac = Fn1861(m, e, b)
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
func Fn1897(m *base.Module, l0 int32) int32 {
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
	bC = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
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
	bD = *(*int32)(unsafe.Add(a, _consts[6]))
	if aG == bD {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, _consts[29]))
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
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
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
	b0 = Fn6977(m, D, j, 140, E)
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
	if b5 != 2718 {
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
	b7 = Fn6978(m, j, 140, am, t)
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
	cM = Fn5960(m, Q)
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
	Fn5964(m, R)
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
	cX = Fn1633(m, T, S, U, 0, l, 7)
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
	Fn1638(m, V)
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
	di = Fn6978(m, o, 3489, bd, bd)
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
	dm = *(*int32)(unsafe.Add(a, _consts[27]))
	av = dm
	goto S
T:
	m.StepsLeft = b - 1
	Fn2345(m, av, 16819222, r)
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
func Fn1900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, aL, aM, aN, aO, aP, l, aQ, aR, aS, aT, aU, f, O, d, af int32
	var ag, aV, aW, aX, aY, aZ, a0, a1, n, a2, a3, ah, v, o, a4, i int32
	var a5, b, P, a6, ai, Q, a7, a8, aj, ak, a9, al, am, ba, bb, bc int32
	var an, w, bd, be, bf, bg, bh, p, bi, bj, bk, bl, bm, j, x, ao int32
	var ap, aq, bn, bo, bp, bq, br, bs, bt, R, bu, bv, h, ar, q, y int32
	var z, bw, as, bx, by, r, bz, S, bA, T, A, bB, bC, at, B, au int32
	var bD, U, bE, bF, V, bG, av, aw, ax, bH, ay, az, aA, bI, bJ, bK int32
	var bL, bM, bN, s, bO, bP, bQ, aB, bR, C, bS, aC, W, bT, X, t int32
	var bU, aD, aE, D, bV, bW, bX, E, F, bY, bZ, b0, b1, b2, b3, G int32
	var b4, b5, b6, b7, H, Y, Z, aa, b8, b9, ca, cb, cc, cd, ce, cf int32
	var aF, aG, cg, ch, aH, ci, cj, ck, cl, cm, cn, co, I, cp, cq, cr int32
	var aI, aJ, cs, ab, ct, ac, ad, cu, aK, cv, cw, e, g, cx, cy, ae int32
	var cz, cA, cB, J, K, L, N, cC, cD, cE, cF, cG, cH, u, cI, cJ int32
	var cK int32
	var cL float64
	k = 0
	aL = m.G1
	if aL == 2 {
		goto l
	}
	f = l0
	O = l1
	d = l2
	af = k
	ag = k
m:
	aV = m.G1
	if aV == 2 {
		goto n
	}
	n = k
o:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	v = af
	o = ag
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	b = v
	P = k
s:
	a6 = m.G1
	if a6 == 0 {
		goto t
	}
	ai = k
	Q = P
u:
	a7 = m.G1
	if a7 == 0 {
		goto v
	}
w:
	bc = m.G1
	an = 0
	if base.B2i32(bc == an)|base.B2i32(n == an) != 0 {
		goto x
	}
	C = b
y:
	bS = m.G1
	if bS == 0 {
		goto z
	}
	W = C
A:
	bT = m.G1
	if bT == 0 {
		goto B
	}
	t = W
e:
	bU = m.G1
	if bU == 0 {
		goto C
	}
	aE = t
D:
	D = aE
d:
	bV = m.G1
	if bV == 0 {
		goto E
	}
	E = d
	F = D
F:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(n == 1) != 0 {
		goto G
	}
	ab = F
H:
	ct = m.G1
	if ct == 0 {
		goto I
	}
	ac = E
	ad = ab
J:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(n == 2) != 0 {
		goto K
	}
L:
	cw = m.G1
	if cw == 0 {
		goto M
	}
	e = ac
	g = ad
a:
	cx = m.G1
	if cx == 0 {
		goto N
	}
	ae = f
O:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(n == 3) != 0 {
		goto P
	}
Q:
	cB = m.G1
	if cB == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 20
	aP = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(l)+16))
	f = aQ
	O = aR
	d = aS
	af = aT
	ag = aU
	goto m
b:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = N
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(u))) = J
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = o
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 20
	m.StepsLeft = c
	return 0
n:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	n = a1
	goto o
p:
	a3 = m.G0
	ah = a3 - 16
	m.G0 = ah
	v = base.B2i32(2 <= uint32(f))
	o = ah
	goto q
r:
	if v != 0 {
		ac = d
		ad = v
		goto J
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if i == 0 {
		goto f
	}
	if i&3 != 0 {
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a5&31 == 4 {
		e = d
		g = i
		goto a
	}
f:
	b = i
	P = i & 1
	goto s
t:
	if P != 0 {
		t = b
		goto e
	}
	ai = base.B2i32(b == 0)
	Q = b & 2
	goto u
v:
	if ai != 0 {
		goto g
	}
	if Q != 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b)))
	switch a8&31 - 4 {
	case 0:
		W = b
		goto A
	default:
	case 6:
		t = b
		goto e
	case 11:
		goto S
	}
g:
	a9 = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if a9&32 != 0 {
		goto h
	}
	al = 0
	if base.B2i32(Q == al) == base.B2i32(b == al) {
		e = d
		g = b
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	if am == ba {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, _consts[29]))
	if bb == am {
		e = d
		g = b
		goto a
	}
h:
	goto w
S:
	aj = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ak = base.B2i32(aj != 1)
	if aj != 1 {
		e = d
		g = ak
		goto a
	}
	D = ak
	goto d
x:
	w = 0
	bd = m.G1
	if bd == 2 {
		goto T
	}
	j = b
	x = 1
	ao = w
	ap = w
	aq = w
U:
	bn = m.G1
	if bn == 2 {
		goto V
	}
	R = w
W:
	bu = m.G1
	if bu == 0 {
		goto X
	}
	q = ao
	y = ap
	z = aq
Y:
	bw = m.G1
	as = 0
	if base.B2i32(bw == as)|base.B2i32(R == as) != 0 {
		goto Z
	}
	r = y
aa:
	bz = m.G1
	if bz != 0 {
		goto ab
	}
	S = base.B2i32(r == 0)
ac:
	bA = m.G1
	if bA == 0 {
		goto ad
	}
	au = r
ae:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(R == 1) != 0 {
		goto af
	}
	V = j
ag:
	bG = m.G1
	if bG != 0 {
		goto ah
	}
	if V&-3 != 0 {
		goto ai
	}
	av = 0
aj:
	aw = av
ak:
	ax = aw
al:
	bH = m.G1
	if bH == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bR = m.G1
	if bR == 1 {
		J = f
		K = d
		L = b
		N = 0
		goto b
	}
	C = aB
	goto y
T:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 20
	bh = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	bj = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j = bi
	x = bm
	ao = bj
	ap = bk
	aq = bl
	goto U
j:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aA
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = az
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 20
	aB = 0
	goto i
V:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	R = bt
	goto W
X:
	bv = m.G0
	h = bv - 32
	m.G0 = h
	ar = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ar
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 140
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 303130
	q = h
	y = ar
	z = h + 8
	goto Y
Z:
	m.StepsLeft = c - 1
	bx = Fn6977(m, y, j, 140, z)
	a = m.M
	c = m.StepsLeft
	by = m.G1
	if by == 1 {
		ay = y
		az = z
		aA = 0
		goto j
	}
	r = bx
	goto aa
ab:
	S = z
	goto ac
ad:
	if S != 0 {
		B = r
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if T == 0 {
		B = T
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(T+8)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bB&15 != 1 {
		B = A
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if bC != 2718 {
		B = A
		goto c
	}
	if j == x {
		goto an
	}
	at = 0
ao:
	ax = at
	goto al
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	au = B
	goto ae
an:
	at = 6
	goto ao
af:
	U = 1
	m.StepsLeft = c - 1
	bE = Fn6978(m, j, 140, U, q)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == U {
		ay = au
		az = S
		aA = U
		goto j
	}
	V = bE
	goto ag
ah:
	aw = V
	goto ak
ai:
	av = 6
	goto aj
am:
	m.G0 = q + 32
	aB = ax
	goto i
z:
	aC = base.B2i32(C == 0)
	if C == 0 {
		e = d
		g = aC
		goto a
	}
	D = aC
	goto d
B:
	cL = *(*float64)(unsafe.Add(a, uint32(W+12)))
	X = base.F64_eq(cL, float64(0))
	if X != 0 {
		D = X
		goto d
	}
	e = d
	g = X
	goto a
C:
	aD = base.B2i32(t != 1)
	if t != 1 {
		e = d
		g = aD
		goto a
	}
	aE = aD
	goto D
E:
	bW = *(*int32)(unsafe.Add(a, _consts[30]))
	bX = *(*int32)(unsafe.Add(a, uint32(d+12)))
	E = bX
	F = bW
	goto F
G:
	bZ = m.G1
	if bZ == 2 {
		goto ap
	}
	H = E
	Y = F
	Z = f
	aa = O
aq:
	b8 = m.G1
	b9 = m.G1
	if b9 == 2 {
		goto ar
	}
	aF = 0
as:
	if base.B2i32(b8 == 0)|base.B2i32(aF == 0) != 0 {
		goto at
	}
	aH = H
au:
	ci = m.G1
	if ci == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aJ = 1
	cs = m.G1
	if cs == aJ {
		J = f
		K = E
		L = F
		N = aJ
		goto b
	}
	ab = aI
	goto H
ap:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 16
	b3 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	H = b4
	Y = b5
	Z = b6
	aa = b7
	goto aq
aw:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aa
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	aI = 0
	goto k
ar:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aF = cf
	goto as
at:
	aG = 1
	m.StepsLeft = c - 1
	cg = Fn7002(m, H, Y, Z, aa, aG)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == aG {
		goto aw
	}
	aH = cg
	goto au
av:
	aI = aH
	goto k
I:
	m.G0 = o + 16
	m.StepsLeft = c
	return ab
K:
	aK = 1
	m.StepsLeft = c - 1
	Fn6954(m, f, 0, aK)
	a = m.M
	c = m.StepsLeft
	cv = m.G1
	if cv == aK {
		J = f
		K = ac
		L = ad
		N = 2
		goto b
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	cy = *(*int32)(unsafe.Add(a, _consts[27]))
	ae = cy
	goto O
P:
	m.StepsLeft = c - 1
	Fn2345(m, ae, 16837652, o)
	a = m.M
	c = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		J = ae
		K = e
		L = g
		N = 3
		goto b
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2038(m *base.Module, l0 int32, l1 int32) int32 {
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
	bM = Fn4254(m, n)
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
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aL
	bR = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	m.StepsLeft = b - 1
	bS = Fn6941(m, bR)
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
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aM
	bV = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	m.StepsLeft = b - 1
	aN = Fn6958(m, bV)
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
	bY = Fn6298(m, J)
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
	ae = 1336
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
	cj = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	af = cj
	goto af
ag:
	m.StepsLeft = b - 1
	cl = Fn2194(m, K, ab, ac, ad, ae, af)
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
	cA = Fn4781(m)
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
	cU = Fn6990(m, N, aj, ak, al, 10, aX)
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
	do = *(*int32)(unsafe.Add(a, _consts[22]))
	an = do
	goto ax
ay:
	m.StepsLeft = b - 1
	dq = Fn1414(m, an, P)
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
	dW = Fn2815(m, bb, 20506, 16)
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
	V = 1337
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
	ew = Fn4766(m, V, au, bg, -1)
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
	bh = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = bh
	aA = C + 8
	aB = bh
	goto aX
aY:
	m.StepsLeft = b - 1
	eA = Fn7136(m, 4055, aA, az, aB)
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
	eP = *(*int32)(unsafe.Add(a, _consts[7]))
	aF = eP
	goto Q
R:
	m.StepsLeft = b - 1
	Fn2345(m, aF, 16849211, 0)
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
func Fn2164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, J, K, L, N, O, h, P, Q, R, S, c, i, r, s, T int32
	var U, V, W, X, Y, Z, d, aa, v, ab, ac, w, j, x, y, ad int32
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
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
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
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	if ae != 0 {
		G = c
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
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
	ah = Fn2153(m, c, i, r, s, c, B)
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
	al = *(*int32)(unsafe.Add(a, _consts[32]))
	k = al
	goto o
p:
	m.StepsLeft = b - 1
	Fn2345(m, k, 16820270, 0)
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
	aq = *(*int32)(unsafe.Add(a, _consts[32]))
	l = aq
	goto u
v:
	m.StepsLeft = b - 1
	Fn2345(m, l, 16820483, 0)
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
	av = *(*int32)(unsafe.Add(a, _consts[32]))
	n = av
	goto A
B:
	m.StepsLeft = b - 1
	Fn2345(m, n, 16820234, 0)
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
	aA = *(*int32)(unsafe.Add(a, _consts[32]))
	o = aA
	goto G
H:
	m.StepsLeft = b - 1
	Fn2345(m, o, 16936737, 0)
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
	aF = *(*int32)(unsafe.Add(a, _consts[32]))
	p = aF
	goto M
N:
	m.StepsLeft = b - 1
	Fn2345(m, p, 16820388, 0)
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
	aK = *(*int32)(unsafe.Add(a, _consts[32]))
	u = aK
	goto S
T:
	m.StepsLeft = b - 1
	Fn2345(m, u, 16820309, 0)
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
func Fn2194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aW = *(*int32)(unsafe.Add(a, _consts[35]))
	aX = *(*int32)(unsafe.Add(a, _consts[36]))
	x = aX
	h = aW
	goto j
k:
	m.StepsLeft = b - 1
	aZ = Fn4428(m, c, x)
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
		a4 = *(*int32)(unsafe.Add(a, _consts[37]))
		z = a4
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[36]))
	j = c
	F = y
	s = a3
	G = f
	goto b
q:
	m.StepsLeft = b - 1
	a6 = Fn4428(m, c, z)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[35]))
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
	C = 17889008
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
	by = Fn2826(m, T, Q, R, C)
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
	bO = *(*int32)(unsafe.Add(a, _consts[38]))
	D = bO
	goto x
R:
	ao = an
	goto S
y:
	E = 0
	m.StepsLeft = b - 1
	bQ = Fn2196(m, i, c, D, E, E, E, 2, E)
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
	H = 17889008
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
	cg = Fn2826(m, Z, W, X, H)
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
	cx = Fn2196(m, v, j, I, J, K, L, 2, N)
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
func Fn2203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bk = *(*int32)(unsafe.Add(a, _consts[39]))
	C = bk
	goto U
V:
	al = 0
	m.StepsLeft = b - 1
	bm = Fn4769(m, C, al)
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
	bB = *(*int32)(unsafe.Add(a, _consts[40]))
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
	E = 17889240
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
	b0 = Fn2826(m, W, T, U, E)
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
	ch = Fn2277(m, p, v)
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
	cG = Fn6988(m, ac, aa, K, aF)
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
	cW = Fn4451(m, c)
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
	cZ = *(*int32)(unsafe.Add(a, _consts[38]))
	N = cZ
	goto H
I:
	O = 0
	m.StepsLeft = b - 1
	c1 = Fn2196(m, P, q, N, O, O, O, g, O)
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
	Fn6954(m, af, 0, aL)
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
func Fn2255(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn5918(m, c)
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
	if K == 17889748 {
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
	Fn2371(m, J, 17889748)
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
	bw = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(t)+12))
	by = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+8))
	d = bv
	aB = bw
	aC = bA
	L = bx
	Z = by
	N = bz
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
	bN = Fn2965(m, Q, y, 4, P)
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
	bR = Fn4430(m, d)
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
	Fn2819(m, c, i)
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
	Fn2455(m, c)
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
	Fn2372(m, c, 16831533)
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
	cg = *(*int32)(unsafe.Add(a, _consts[7]))
	aq = cg
	goto U
V:
	m.StepsLeft = b - 1
	Fn2345(m, aq, 16831521, 0)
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
func Fn2266(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aL, aM, aN, aO, aP, e, aQ, aR, aS, aT, aU, aV, aW, aX, c int32
	var aq, o, p, q, i, f, g, aY, aZ, a0, a1, a2, a3, a4, r, a5 int32
	var j, a6, a7, ar, as, y, ag, k, a8, s, at, ah, ai, aj, a9, au int32
	var ba, bb, av, z, bc, aw, bd, ak, A, t, be, l, ax, ay, az, aA int32
	var aB, u, B, C, aC, n, v, aD, bf, aE, bg, bh, aF, bi, bj, D int32
	var w, bk, al, bl, bm, bn, bo, bp, E, bq, br, bs, bt, F, am, an int32
	var ao, bu, bv, bw, bx, by, bz, bA, bB, aG, aH, bC, bD, aI, bE, bF int32
	var bG, bH, bI, bJ, bK, G, bL, bM, bN, aJ, aK, bO, ap, bP, H, I int32
	var J, K, L, N, O, bQ, bR, P, bS, bT, bU, x, Q, R, S, T int32
	var U, V, W, bV, bW, bX, X, Y, Z, aa, ab, ac, ad, ae, af, bY int32
	var bZ, b0, b1, b2, b3, h, b4, b5, b6 int32
	d = 0
	aL = m.G1
	if aL == 2 {
		goto f
	}
	c = l0
	aq = d
	o = d
	p = d
	q = d
	i = d
	f = d
	g = d
g:
	aY = m.G1
	if aY == 2 {
		goto h
	}
	r = d
i:
	a5 = m.G1
	if a5 != 0 {
		goto j
	}
	j = base.B2i32(c == 0)
k:
	a6 = m.G1
	if a6 == 0 {
		goto l
	}
	y = j
	ag = o
	k = p
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	ai = ag
	aj = q
o:
	a9 = m.G1
	au = 0
	if base.B2i32(a9 == au)|base.B2i32(r == au) != 0 {
		goto p
	}
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	av = ai
	z = aj
s:
	bc = m.G1
	if bc == 0 {
		goto t
	}
	A = y
	t = av
u:
	be = m.G1
	if be == 0 {
		goto v
	}
	az = A
	aA = t
	aB = k
	u = z
	B = i
	C = g
w:
	aC = az
	n = aA
	v = aB
	aD = f
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = m.G1
	if bf == 0 {
		goto y
	}
	D = aC
	w = aD
z:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(r == 1) != 0 {
		goto A
	}
	ap = D
B:
	bP = m.G1
	if bP == 0 {
		goto C
	}
	H = ap
	I = n
	J = v
	K = u
	L = B
	N = w
	O = C
c:
	bQ = m.G1
	if bQ == 0 {
		goto D
	}
	P = c
E:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(r == 2) != 0 {
		goto F
	}
G:
	bU = m.G1
	if bU == 0 {
		goto H
	}
	x = P
	Q = H
	R = I
	S = J
	T = K
	U = L
	V = N
	W = O
b:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(r == 3) != 0 {
		goto I
	}
J:
	bX = m.G1
	if bX == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 32
	aP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = aQ
	aq = aX
	o = aR
	p = aS
	q = aT
	i = aU
	f = aV
	g = aW
	goto g
a:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = af
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ae
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 32
	m.StepsLeft = b
	return 0
h:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	r = a4
	goto i
j:
	j = aq
	goto k
l:
	if j != 0 {
		x = c
		Q = j
		R = o
		S = p
		T = q
		U = i
		V = f
		W = g
		goto b
	}
	if c&3 != 0 {
		x = c
		Q = j
		R = o
		S = p
		T = q
		U = i
		V = f
		W = g
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7&31 != 12 {
		x = c
		Q = j
		R = o
		S = p
		T = q
		U = i
		V = f
		W = g
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	as = ar & -2
	y = as
	ag = as
	k = ar
	goto m
n:
	s = ag
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = base.B2i32(s == 17889812)
	if s == 17889812 {
		av = s
		z = at
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s+52)))
	if ah != 0 {
		s = ah
		goto L
	}
	ai = ah
	aj = at
	goto o
p:
	m.StepsLeft = b - 1
	Fn2371(m, y, 17889812)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		X = c
		Y = y
		Z = ai
		aa = k
		ab = aj
		ac = i
		ad = f
		ae = g
		af = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aw = c + 20
	if k&1 == 0 {
		goto M
	}
	ak = aw
N:
	A = base.B2i32(ak == 0)
	t = ak
	goto u
M:
	bd = *(*int32)(unsafe.Add(a, uint32(aw)))
	ak = bd
	goto N
v:
	if A != 0 {
		H = A
		I = t
		J = k
		K = z
		L = i
		N = f
		O = g
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(t)))
	ax = base.B2i32(l == 10)
	if l == 10 {
		H = ax
		I = t
		J = k
		K = z
		L = l
		N = f
		O = g
		goto c
	}
	ay = 0
	az = ax
	aA = ay
	aB = ay
	u = l + 12
	B = l
	C = l + 20
	goto w
y:
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if aE&8192 == 0 {
		goto O
	}
	if uint32(n) < uint32(int32(uint32(aE)>>15)&127) {
		aF = u
		goto d
	}
P:
	m.StepsLeft = b
	return c
d:
	bi = *(*int32)(unsafe.Add(a, _consts[41]))
	bj = *(*int32)(unsafe.Add(a, uint32(aF+v)))
	D = bj
	w = bi
	goto z
O:
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if bg <= n {
		goto P
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	aF = bh
	goto d
A:
	al = 0
	bl = m.G1
	if bl == 2 {
		goto Q
	}
	F = D
	am = w
	an = al
	ao = al
R:
	bu = m.G1
	bv = m.G1
	if bv == 2 {
		goto S
	}
	aG = al
T:
	if base.B2i32(bu == 0)|base.B2i32(aG == 0) != 0 {
		goto U
	}
	aI = F
V:
	bE = m.G1
	if bE == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aK = 1
	bO = m.G1
	if bO == aK {
		X = c
		Y = D
		Z = n
		aa = v
		ab = u
		ac = B
		ad = w
		ae = C
		af = aK
		goto a
	}
	ap = aJ
	goto B
Q:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 16
	bp = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	br = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = bq
	am = br
	an = bs
	ao = bt
	goto R
X:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = aH
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ao
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	aJ = 0
	goto e
S:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	aG = bB
	goto T
U:
	aH = 0
	m.StepsLeft = b - 1
	bC = Fn6990(m, F, am, an, ao, 10, aH)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		goto X
	}
	aI = bC
	goto V
W:
	aJ = aI
	goto e
C:
	aC = ap
	n = n + 1
	v = v + 4
	aD = w
	goto x
D:
	bR = *(*int32)(unsafe.Add(a, _consts[7]))
	P = bR
	goto E
F:
	m.StepsLeft = b - 1
	Fn2345(m, P, 16794271, 0)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		X = P
		Y = H
		Z = I
		aa = J
		ab = K
		ac = L
		ad = N
		ae = O
		af = 2
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m.StepsLeft = b - 1
	Fn2372(m, x, 16794305)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		X = x
		Y = Q
		Z = R
		aa = S
		ab = T
		ac = U
		ad = V
		ae = W
		af = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ap, aq, ar, as, at, l, au, av, aw, L, n, o, ax, ay, az int32
	var aA, aB, aC, aD, N, aE, aF, O, p, P, aG, aH, h, aI, Q, aJ int32
	var aK, aL, aM, aN, d, aO, aP, aQ, aR, aS, aT, q, r, R, S, s int32
	var T, aU, aV, aW, aX, aY, aZ, a0, t, a1, a2, U, u, v, a3, V int32
	var W, X, Y, w, e, x, y, Z, a4, aa, a5, z, ab, i, A, B int32
	var g, C, a6, ac, ad, ae, a7, a8, a9, ba, bb, D, bc, bd, be, j int32
	var E, F, bf, bg, bh, bi, bj, bk, bl, G, bm, af, bn, bo, H, bp int32
	var ag, bq, br, ah, ai, bs, bt, bu, bv, bw, bx, I, by, bz, bA, bB int32
	var bC, k, bD, J, bE, aj, bF, ak, bG, al, am, bH, bI, bJ, bK, bL int32
	var bM, f, bN, bO, bP, an, bQ, ao, bR, bS, bT, bU, bV, bW, bX, K int32
	var bY, bZ, b0 int32
	c = 0
	ap = m.G1
	if ap == 2 {
		goto e
	}
	L = l0
	n = l2
	o = l3
f:
	ax = m.G1
	if ax == 2 {
		goto g
	}
	N = c
h:
	aE = m.G1
	if aE == 0 {
		goto i
	}
	h = L
j:
	aI = m.G1
	Q = 0
	if base.B2i32(aI == Q)|base.B2i32(N == Q) != 0 {
		goto k
	}
	ao = h
l:
	bR = m.G1
	if bR == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 12
	at = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	av = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	L = au
	n = aw
	o = av
	goto f
n:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = 0
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(K))) = h
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = o
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 12
	m.StepsLeft = b
	return 0
g:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	N = aD
	goto h
i:
	aF = m.G0
	O = 16
	p = aF - O
	m.G0 = p
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = P
	aG = *(*int32)(unsafe.Add(a, uint32(P+8)))
	m.StepsLeft = b - 1
	aH = Fn6940(m, aG)
	a = m.M
	b = m.StepsLeft
	m.G0 = p + O
	h = base.B2i32(aH != 0)
	goto j
k:
	aJ = m.G1
	if aJ == 2 {
		goto o
	}
	q = h
	r = o
	R = c
	S = c
	s = n
	T = c
p:
	aU = m.G1
	if aU == 2 {
		goto q
	}
	t = c
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	Y = c
	w = R
	e = S
	x = c
	y = T
	Z = c
t:
	a4 = m.G1
	if a4 == 0 {
		goto u
	}
	C = e
v:
	a6 = m.G1
	ac = 0
	if base.B2i32(a6 == ac)|base.B2i32(t == ac) != 0 {
		goto w
	}
x:
	bC = m.G1
	if bC == 0 {
		goto y
	}
	k = C
z:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(t == 1) != 0 {
		goto A
	}
	ak = k
B:
	bG = m.G1
	if bG == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bQ = m.G1
	if bQ == 1 {
		goto n
	}
	ao = an
	goto l
o:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = aQ
	r = aP
	R = aT
	S = aR
	s = aO
	T = aS
	goto p
c:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = am
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 24
	an = 0
	goto b
q:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	t = a0
	goto r
s:
	a2 = m.G0
	U = 16
	u = a2 - U
	m.G0 = u
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = v
	a3 = *(*int32)(unsafe.Add(a, uint32(v+8)))
	V = *(*int32)(unsafe.Add(a, uint32(a3+U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = W & 2147418113
	Y = base.B2i32(X == 858980353)
	w = v
	e = V
	x = X
	y = u
	Z = W
	goto t
u:
	if Y != 0 {
		g = e
		goto a
	}
	if x == 1145307137 {
		g = e
		goto a
	}
	if Z&2 == 0 {
		goto D
	}
	i = e
	A = x
E:
	if A == 858980353 {
		g = i
		goto a
	}
	if A == 1145307137 {
		g = i
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i-4)))
	if B != 0 {
		k = B
		goto z
	}
	g = B
a:
	C = g
	goto v
D:
	aa = e
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aa-4)))
	z = a5 & -4
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	if ab&2 == 0 {
		aa = z
		goto F
	}
	i = z
	A = ab & 2147418113
	goto E
w:
	ad = 2
	ae = 0
	a7 = m.G1
	if a7 == ad {
		goto G
	}
	j = 16832027
	E = ad
	F = ae
H:
	bf = m.G1
	if bf == 2 {
		goto I
	}
	G = ae
J:
	bm = m.G1
	af = 0
	if base.B2i32(bm == af)|base.B2i32(G == af) != 0 {
		goto K
	}
	H = j
L:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(G == 1) != 0 {
		goto M
	}
N:
	br = m.G1
	if br == 0 {
		goto O
	}
P:
	bB = m.G1
	if bB == 1 {
		al = C
		am = 0
		goto c
	}
	goto x
G:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	bd = *(*int32)(unsafe.Add(a, uint32(D)+4))
	be = *(*int32)(unsafe.Add(a, uint32(D)+8))
	j = bc
	E = bd
	F = be
	goto H
d:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ai
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ah
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = F
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	goto P
I:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	G = bl
	goto J
K:
	m.StepsLeft = b - 1
	bn = Fn7205(m, j, E, F)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		ah = j
		ai = 0
		goto d
	}
	H = bn
	goto L
M:
	m.StepsLeft = b - 1
	Fn2474(m, H)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bq = m.G1
	if bq == ag {
		ah = H
		ai = ag
		goto d
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	J = 0
	m.StepsLeft = b - 1
	bE = Fn7128(m, w, k, s, r, q, J, J, J)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bF = m.G1
	if bF == aj {
		al = k
		am = aj
		goto c
	}
	ak = bE
	goto B
C:
	m.G0 = y + 16
	an = ak
	goto b
m:
	m.StepsLeft = b
	return ao
}
func Fn2319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if A == 17889304 {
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
	Fn2371(m, y, 17889304)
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
	aW = Fn6978(m, k, 141, S, e)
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
	bj = Fn4774(m, D, U, V, W, ak)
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
	Fn2819(m, d, g)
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
	Fn2372(m, r, 16778228)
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
func Fn2321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if z == 17889304 {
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
	Fn2371(m, x, 17889304)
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
	aV = Fn6978(m, A, 141, Q, d)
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
	bi = Fn4774(m, D, S, T, U, ak)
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
	Fn2819(m, h, f)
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
	Fn2372(m, r, 16778228)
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
func Fn2326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aB, aC, aD, aE, aF, h, aG, aH, aI, aJ, aK, aL, aM, c, t int32
	var d, e, u, ac, v, aN, aO, aP, aQ, aR, aS, aT, i, aU, l, aV int32
	var aW, ad, ae, O, C, f, aX, D, P, Q, aY, af, aZ, a0, ag, a1 int32
	var ah, a2, R, ai, a3, a4, aj, E, S, ak, al, a5, w, a6, T, x int32
	var U, n, a7, a8, a9, am, ba, an, y, bb, g, bc, ao, bd, ap, be int32
	var aq, ar, F, V, bf, bg, bh, W, G, bi, X, bj, bk, bl, bm, bn int32
	var Y, bo, bp, bq, z, as, at, br, bs, bt, bu, bv, bw, bx, au, by int32
	var av, bz, H, I, bA, aw, Z, bB, bC, j, bD, aa, ax, bE, ay, az int32
	var bF, bG, bH, bI, bJ, bK, ab, bL, bM, bN, aA, bO, J, bP, bQ, bR int32
	var A, K, L, N, bS, bT, bU, o, p, q, r, s, bV, bW, bX, bY int32
	var bZ, b0, k, b1, b2, b3 int32
	B = 0
	aB = m.G1
	if aB == 2 {
		goto e
	}
	c = l0
	t = l1
	d = l2
	e = l3
	u = B
	ac = B
	v = B
f:
	aN = m.G1
	if aN == 2 {
		goto g
	}
	i = B
h:
	aU = m.G1
	if aU != 0 {
		goto i
	}
	l = base.B2i32(c == 0)
j:
	aV = m.G1
	if aV == 0 {
		goto k
	}
	O = u
	C = l
	f = v
l:
	aX = m.G1
	if aX == 0 {
		goto m
	}
	Q = O
n:
	aY = m.G1
	af = 0
	if base.B2i32(aY == af)|base.B2i32(i == af) != 0 {
		goto o
	}
p:
	a0 = m.G1
	if a0 == 0 {
		goto q
	}
	ag = Q
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	x = c
	U = ag
	n = C
t:
	a7 = m.G1
	if a7|n == 0 {
		y = x >> 1
		goto u
	}
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	an = x
w:
	y = an
u:
	bb = m.G1
	if bb != 0 {
		goto x
	}
	g = y - 1
y:
	bc = m.G1
	if bc == 0 {
		goto z
	}
	F = y
	V = n
A:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
C:
	bh = m.G1
	if bh == 0 {
		goto D
	}
	W = F
	G = V
E:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
	J = W
G:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
I:
	bR = m.G1
	if bR == 0 {
		goto J
	}
	A = J
	K = g
	L = G
	N = f
b:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(i == 5) != 0 {
		goto K
	}
L:
	bU = m.G1
	if bU == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 28
	aF = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = aG
	t = aM
	d = aH
	e = aI
	u = aJ
	ac = aK
	v = aL
	goto f
a:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = s
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = r
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 28
	m.StepsLeft = b
	return 0
g:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	i = aT
	goto h
i:
	l = ac
	goto j
k:
	if l != 0 {
		A = c
		K = u
		L = l
		N = v
		goto b
	}
	if c&3 != 0 {
		A = c
		K = u
		L = l
		N = v
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW&31 != 12 {
		A = c
		K = u
		L = l
		N = v
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ae = ad & -2
	O = ae
	C = ae
	f = ad
	goto l
m:
	D = O
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 17889304 {
		ag = D
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if P != 0 {
		D = P
		goto N
	}
	Q = P
	goto n
o:
	m.StepsLeft = b - 1
	Fn2371(m, C, 17889304)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		o = c
		p = Q
		q = C
		r = f
		s = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ah = c + 20
	if f&1 == 0 {
		goto O
	}
	R = ah
P:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai&8192 != 0 {
		goto Q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	a4 = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aj = a3
	E = a4
R:
	S = 2
	if E == 0 {
		w = S
		goto c
	}
	if e < 0 {
		goto S
	}
	if E <= e {
		w = S
		goto c
	}
	al = e
T:
	a5 = *(*int32)(unsafe.Add(a, uint32(aj+al<<2)))
	w = a5
c:
	if w == 2 {
		goto U
	}
	T = w
V:
	x = T
	U = R
	n = base.B2i32(T&1 == 0)
	goto t
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(ah)))
	R = a2
	goto P
Q:
	aj = d + 12
	E = int32(uint32(ai)>>15) & 127
	goto R
S:
	ak = E + e
	if 0 <= ak {
		al = ak
		goto T
	}
	w = S
	goto c
U:
	a6 = *(*int32)(unsafe.Add(a, uint32(R+4)))
	T = a6
	goto V
v:
	m.StepsLeft = b - 1
	a9 = Fn4254(m, x)
	a = m.M
	b = m.StepsLeft
	am = 1
	ba = m.G1
	if ba == am {
		o = x
		p = U
		q = n
		r = f
		s = am
		goto a
	}
	an = a9
	goto w
x:
	g = U
	goto y
z:
	if g == 0 {
		goto W
	}
	be = base.B2i32(y+1073741823 < 0)
	if y+1073741823 < 0 {
		W = be
		G = n
		goto E
	}
	aq = n
X:
	ar = 1
	F = g<<(uint(ar)%32) | ar
	V = aq
	goto A
W:
	ao = t + 12
	bd = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bd | 1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ap
	aq = ap
	goto X
B:
	m.StepsLeft = b - 1
	Fn1426(m, d, e, F)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		o = F
		p = g
		q = V
		r = f
		s = 2
		goto a
	}
	goto C
D:
	m.StepsLeft = b
	return t
F:
	X = 0
	bj = m.G1
	if bj == 2 {
		goto Y
	}
	z = g
	as = X
	at = X
Z:
	br = m.G1
	if br == 2 {
		goto aa
	}
	au = X
ab:
	by = m.G1
	if by == 0 {
		goto ac
	}
	H = as
	I = at
ad:
	bA = m.G1
	aw = 0
	if base.B2i32(bA == aw)|base.B2i32(au == aw) != 0 {
		goto ae
	}
	j = H
af:
	bD = m.G1
	if bD == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bO = m.G1
	if bO == 1 {
		o = W
		p = g
		q = G
		r = f
		s = 3
		goto a
	}
	J = aA
	goto G
Y:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 12
	bn = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(Y)))
	bp = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	z = bo
	as = bp
	at = bq
	goto Z
ah:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = 0
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = z
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = I
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 12
	aA = 0
	goto d
aa:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	au = bx
	goto ab
ac:
	av = z >> 31
	bz = *(*int32)(unsafe.Add(a, _consts[24]))
	H = bz
	I = av ^ z - av
	goto ad
ae:
	Z = 1
	m.StepsLeft = b - 1
	bB = Fn1604(m, H, Z, Z)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == Z {
		goto ah
	}
	j = bB
	goto af
ag:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa&16384 != 0 {
		goto ai
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = I
	ay = aa
	az = 1
aj:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = az
	if z < 0 {
		goto ak
	}
al:
	aA = j
	goto d
ai:
	ax = aa&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(j))) = ax
	ay = ax
	az = I
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(j))) = ay & -8193
	goto al
H:
	m.StepsLeft = b - 1
	Fn1426(m, d, e, J)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		o = J
		p = g
		q = G
		r = f
		s = 4
		goto a
	}
	goto I
J:
	m.StepsLeft = b
	return t
K:
	m.StepsLeft = b - 1
	Fn2372(m, A, 16778228)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		o = A
		p = K
		q = L
		r = N
		s = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cn = Fn6940(m, cm)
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
	cH = Fn3097(m, s, U)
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
	cN = Fn3097(m, z, aB)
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
	c6 = Fn1828(m, i, 18648020, aE, X)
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
	dt = Fn1919(m, Y)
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
	ab = Fn1926(m, C)
	a = m.M
	b = m.StepsLeft
	dx = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	if dx != 1 {
		ad = ab
		goto l
	}
	m.StepsLeft = b - 1
	dy = Fn1916(m, ab)
	a = m.M
	b = m.StepsLeft
	if dy != 0 {
		ad = ab
		goto l
	}
	goto aR
aI:
	m.StepsLeft = b - 1
	Fn2345(m, ac, 16795006, 0)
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
	dF = *(*int32)(unsafe.Add(a, _consts[42]))
	aK = dF
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn2345(m, aK, 16808549, B)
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
	eg = Fn6310(m, ag)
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
	ej = *(*int32)(unsafe.Add(a, _consts[43]))
	F = ej
	G = g + 8
	goto a7
a8:
	m.StepsLeft = b - 1
	el = Fn5818(m, F, u, G)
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
	Fn2348(m, v, 20)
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
	Fn2345(m, aT, 16959182, g)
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
	eK = *(*int32)(unsafe.Add(a, _consts[44]))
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
	e6 = Fn5002(m)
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
	bT = *(*int32)(unsafe.Add(a, _consts[45]))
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
	ff = *(*int32)(unsafe.Add(a, _consts[46]))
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
	fh = Fn8174(m, at, a0, L, as)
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
	fl = *(*int32)(unsafe.Add(a, _consts[47]))
	a4 = fl
	a5 = n + 12
	goto bC
bD:
	bY = 1
	m.StepsLeft = b - 1
	fn = Fn7065(m, a3, a4, bY, a5)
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
	Fn2348(m, c, b0)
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
	Fn6954(m, w, bb, bb)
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
func Fn2490(m *base.Module, l0 int32, l1 int32) int32 {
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
	bs = Fn4449(m, h, 5, 16845851, 3377)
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
	bH = *(*int32)(unsafe.Add(a, _consts[9]))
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
	b2 = Fn5960(m, C)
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
	b6 = Fn4440(m, X, E, U)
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
	Fn6954(m, F, 0, 3)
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
	cH = Fn6990(m, K, ac, ad, ae, 10, aI)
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
	cX = Fn4428(m, d, N)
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
	Fn2491(m, d, O)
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
	Fn2345(m, Q, 16877640, 0)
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
	Fn2345(m, al, 16877672, 0)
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
func Fn2600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, bw, bx, by, bz, bA, c, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, bL, n, ab, ac, ad, aK, ae, af, aL, ag, aM, ah, bM, bN, bO int32
	var bP, bQ, bR, bS, o, bT, bU, ai, g, aj, ak, bV, aN, p, bW, bX int32
	var bY, bZ, b0, t, b1, b2, b3, b4, b5, aO, aP, aQ, al, K, b6, b7 int32
	var b8, b9, ca, cb, cc, L, cd, ce, aR, cf, cg, u, N, O, ch, aS int32
	var ci, aT, cj, ck, am, cl, P, cm, aU, Q, cn, co, aV, cp, v, cq int32
	var aW, aX, an, ao, cr, cs, ct, aY, cu, aZ, cv, ap, aq, ar, as, cw int32
	var cx, cy, cz, cA, cB, w, cC, cD, cE, a0, cF, k, cG, a1, q, h int32
	var a2, j, a3, l, cH, R, S, cI, cJ, a4, a5, T, at, cK, au, cL int32
	var cM, cN, cO, cP, av, cQ, cR, cS, e, a6, a7, cT, cU, cV, cW, cX int32
	var cY, cZ, x, c0, c1, a8, U, r, c2, c3, c4, y, c5, a9, c6, ba int32
	var c7, c8, aw, c9, z, da, bb, db, bc, dc, ax, dd, V, de, df, dg int32
	var bd, dh, di, be, W, bf, dj, dk, dl, bg, dm, X, Y, Z, dn, do int32
	var dp, dq, dr, ds, ay, dt, du, dv, bh, bi, dw, az, dx, aA, dy, aa int32
	var aB, dz, dA, dB, i, dC, s, dD, bj, aC, dE, aD, dF, dG, dH, dI int32
	var dJ, bk, dK, dL, A, bl, dM, dN, dO, dP, dQ, dR, dS, aE, dT, dU int32
	var bm, B, bn, dV, dW, bo, dX, dY, dZ, d0, aF, d1, bp, d2, d3, bq int32
	var br, d4, d5, d6, d7, d8, d9, bs, ea, eb, ec, ed, ee, aG, ef, aH int32
	var aI, aJ, eg, bt, bu, bv, eh, ei, ej, C, D, E, F, G, H, I int32
	var J, ek, el, em, en, eo, ep, d, eq, er, es int32
	f = 0
	bw = m.G1
	if bw == 2 {
		goto i
	}
	n = l0
	ab = l1
	ac = l2
	ad = f
	aK = f
	ae = f
	af = f
	aL = f
	ag = f
	aM = f
	ah = f
j:
	bM = m.G1
	if bM == 2 {
		goto k
	}
	o = f
l:
	bT = m.G1
	if bT == 0 {
		goto m
	}
	g = aK
	aj = aL
	ak = aM
n:
	bV = m.G1
	aN = 0
	if base.B2i32(bV == aN)|base.B2i32(o == aN) != 0 {
		goto o
	}
	k = ag
p:
	cG = m.G1
	if cG == 0 {
		goto q
	}
	a1 = ae
	q = ah
r:
	h = n
	a2 = ad
	j = a1
	a3 = af
	l = aj
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = m.G1
	if cH == 0 {
		goto t
	}
	T = a2
	at = a3
u:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(o == 1) != 0 {
		goto v
	}
	az = T
w:
	dx = m.G1
	if dx == 0 {
		goto x
	}
	aa = az
	aB = at
y:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(o == 2) != 0 {
		goto z
	}
	i = aa
A:
	dC = m.G1
	if dC != 0 {
		goto B
	}
	s = base.B2i32(i == 0)
C:
	dD = m.G1
	if dD == 0 {
		goto D
	}
	aC = h
E:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
G:
	ee = m.G1
	if ee == 0 {
		goto H
	}
	aG = aC
I:
	ef = m.G1
	if ef == 0 {
		goto J
	}
	aH = aG
	aI = i
	aJ = s
d:
	eg = m.G1
	if eg == 0 {
		goto K
	}
	bt = aH
	bu = aI
	bv = aJ
L:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(o == 4) != 0 {
		goto M
	}
N:
	ej = m.G1
	if ej == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 44
	bA = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = bB
	ab = bL
	ac = bC
	ad = bD
	aK = bE
	ae = bF
	af = bG
	aL = bH
	ag = bJ
	aM = bI
	ah = bK
	goto j
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = J
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = I
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 44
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
	o = bS
	goto l
m:
	bU = m.G0
	ai = bU - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = n
	g = ai
	aj = 0
	ak = n + 12
	goto n
o:
	p = 0
	bW = m.G1
	if bW == 2 {
		goto P
	}
	aO = p
	aP = p
	aQ = p
	al = p
	K = p
Q:
	b6 = m.G1
	if b6 == 2 {
		goto R
	}
	L = p
S:
	cd = m.G1
	if cd == 0 {
		goto T
	}
	u = aO
	N = aP
	O = aQ
U:
	ch = m.G1
	if N != 0 {
		goto V
	}
	aS = 1
W:
	if aS != 0 {
		goto X
	}
	P = u
Y:
	cm = m.G1
	if cm == 0 {
		goto Z
	}
	Q = N
aa:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(L == 1) != 0 {
		goto ab
	}
	v = P
ac:
	cq = m.G1
	if cq == 0 {
		goto ad
	}
	an = Q
	ao = K
ae:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(L == 2) != 0 {
		goto af
	}
	aY = al
ag:
	cu = m.G1
	if cu == 0 {
		goto ah
	}
ai:
	aZ = v
aj:
	cv = m.G1
	if cv == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cF = m.G1
	if cF == 1 {
		C = n
		D = ad
		E = ae
		F = af
		G = aj
		H = ag
		I = ah
		J = 0
		goto a
	}
	k = a0
	goto p
P:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(t)))
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	aO = b1
	aP = b2
	aQ = b3
	al = b5
	K = b4
	goto Q
c:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = as
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = al
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 20
	a0 = 0
	goto e
R:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	L = cc
	goto S
T:
	ce = m.G0
	aR = ce - 16
	m.G0 = aR
	cf = *(*int32)(unsafe.Add(a, _consts[22]))
	m.StepsLeft = b - 1
	cg = Fn2931(m, 24)
	a = m.M
	b = m.StepsLeft
	u = cf
	N = base.B2i32(cg == 0)
	O = aR
	goto U
V:
	aS = ch
	goto W
X:
	ci = m.G1
	aT = 0
	if base.B2i32(ci == aT)|base.B2i32(L == aT) != 0 {
		goto al
	}
	am = u
am:
	cl = m.G1
	if cl == 0 {
		aZ = am
		goto aj
	}
	P = am
	goto Y
al:
	m.StepsLeft = b - 1
	cj = Fn2815(m, u, 8199, 24)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		ap = u
		aq = N
		ar = K
		as = 0
		goto c
	}
	am = cj
	goto am
Z:
	aU = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = aU
	Q = aU
	goto aa
ab:
	m.StepsLeft = b - 1
	co = Fn2814(m, Q, P, 7, 24)
	a = m.M
	b = m.StepsLeft
	aV = 1
	cp = m.G1
	if cp == aV {
		ap = P
		aq = Q
		ar = K
		as = aV
		goto c
	}
	v = co
	goto ac
ad:
	aW = v + 20
	*(*int32)(unsafe.Add(a, uint32(aW))) = 0
	aX = v + 12
	*(*int64)(unsafe.Add(a, uint32(aX))) = 0
	an = aW
	ao = aX
	goto ae
af:
	m.StepsLeft = b - 1
	cs = Fn2889(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		ap = v
		aq = an
		ar = ao
		as = 2
		goto c
	}
	aY = cs
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = aY
	goto ai
ak:
	m.G0 = O + 16
	a0 = aZ
	goto e
q:
	a1 = 0
	q = n + 20
	goto r
t:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = R & 8192
	if S == 0 {
		goto an
	}
	if uint32(int32(uint32(R)>>15)&127) <= uint32(j) {
		aH = h
		aI = R
		aJ = S
		goto d
	}
	a4 = ak
ao:
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+l)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = a5
	T = a5
	at = S
	goto u
an:
	cI = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if cI <= j {
		aH = h
		aI = R
		aJ = S
		goto d
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	a4 = cJ
	goto ao
v:
	au = 0
	cL = m.G1
	if cL == 2 {
		goto ap
	}
	e = T
	a6 = au
	a7 = au
aq:
	cT = m.G1
	if cT == 2 {
		goto ar
	}
	x = au
as:
	c0 = m.G1
	if c0 == 0 {
		goto at
	}
	U = a6
	r = a7
au:
	c2 = m.G1
	if c2 == 0 {
		goto av
	}
	y = U
aw:
	c5 = m.G1
	if y != 0 {
		goto ax
	}
	a9 = 1
ay:
	if a9 != 0 {
		goto az
	}
	z = y
aA:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(x == 1) != 0 {
		goto aB
	}
	ax = e
aC:
	dd = m.G1
	if dd == 0 {
		goto aD
	}
	V = ax
aE:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(x == 2) != 0 {
		goto aF
	}
	bd = V
aG:
	dh = m.G1
	if dh == 0 {
		goto aH
	}
	be = bd
aI:
	W = be
	bf = z
aJ:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(x == 3) != 0 {
		goto aK
	}
	bg = W
aL:
	dm = m.G1
	if dm == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = 1
	dw = m.G1
	if dw == bi {
		C = h
		D = T
		E = j
		F = at
		G = l
		H = k
		I = q
		J = bi
		goto a
	}
	az = bh
	goto w
ap:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 12
	cP = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(av)))
	cR = *(*int32)(unsafe.Add(a, uint32(av)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(av)+4))
	e = cQ
	a6 = cS
	a7 = cR
	goto aq
b:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = Z
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = X
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = r
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	bh = 0
	goto f
ar:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	x = cZ
	goto as
at:
	c1 = m.G0
	a8 = c1 - 16
	m.G0 = a8
	U = base.B2i32(e == 0)
	r = a8
	goto au
av:
	if U != 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c3&31 == 5 {
		W = e
		bf = U
		goto aJ
	}
g:
	c4 = *(*int32)(unsafe.Add(a, _consts[48]))
	y = c4
	goto aw
ax:
	a9 = c5
	goto ay
az:
	c6 = m.G1
	ba = 0
	if base.B2i32(c6 == ba)|base.B2i32(x == ba) != 0 {
		goto aN
	}
	aw = y
aO:
	c9 = m.G1
	if c9 == 0 {
		goto aP
	}
aQ:
	z = aw
	goto aA
aN:
	m.StepsLeft = b - 1
	c7 = Fn6292(m, 16842056, 7)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		X = e
		Y = y
		Z = 0
		goto b
	}
	aw = c7
	goto aO
aP:
	*(*int32)(unsafe.Add(a, _consts[48])) = aw
	goto aQ
aB:
	bb = 0
	m.StepsLeft = b - 1
	db = Fn7116(m, e, z, bb, bb, e)
	a = m.M
	b = m.StepsLeft
	bc = 1
	dc = m.G1
	if dc == bc {
		X = e
		Y = z
		Z = bc
		goto b
	}
	ax = db
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ax
	V = r + 12
	goto aE
aF:
	m.StepsLeft = b - 1
	df = Fn5960(m, V)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		X = V
		Y = z
		Z = 2
		goto b
	}
	bd = df
	goto aG
aH:
	di = *(*int32)(unsafe.Add(a, uint32(r)+12))
	be = di
	goto aI
aK:
	m.StepsLeft = b - 1
	dk = Fn2635(m, W)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		X = W
		Y = bf
		Z = 3
		goto b
	}
	bg = dk
	goto aL
aM:
	m.G0 = r + 16
	bh = bg
	goto f
x:
	aA = g + 8
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	dy = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = dy
	aB = aA
	goto y
z:
	m.StepsLeft = b - 1
	dA = Fn2632(m, k, aa, ab, ac)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		C = h
		D = aa
		E = j
		F = aB
		G = l
		H = k
		I = q
		J = 2
		goto a
	}
	i = dA
	goto A
B:
	s = aB
	goto C
D:
	if s != 0 {
		aG = h
		goto I
	}
	bj = base.B2i32(i == -1)
	if i == -1 {
		bt = bj
		bu = i
		bv = s
		goto L
	}
	aC = bj
	goto E
F:
	aD = 0
	dF = m.G1
	if dF == 2 {
		goto aR
	}
	A = i
	bl = aD
aS:
	dM = m.G1
	if dM == 2 {
		goto aT
	}
	aE = aD
aU:
	dT = m.G1
	if dT == 0 {
		goto aV
	}
	B = bl
	bn = aD
aW:
	dV = m.G1
	if dV == 0 {
		goto aX
	}
aY:
	dW = m.G1
	bo = 0
	if base.B2i32(dW == bo)|base.B2i32(aE == bo) != 0 {
		goto aZ
	}
a0:
	dY = m.G1
	if dY == 0 {
		goto a1
	}
a2:
	dZ = m.G1
	if dZ == 0 {
		goto a3
	}
	aF = B
a4:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(aE == 1) != 0 {
		goto a5
	}
a6:
	d3 = m.G1
	if d3 == 0 {
		goto a7
	}
a8:
	ed = m.G1
	if ed == 1 {
		C = aC
		D = i
		E = j
		F = s
		G = l
		H = k
		I = q
		J = 3
		goto a
	}
	goto G
aR:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 8
	dJ = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(bk)))
	dL = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	A = dK
	bl = dL
	goto aS
h:
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = br
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 + 4
	d9 = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = A
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = bq
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + 8
	goto a8
aT:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	aE = dS
	goto aU
aV:
	dU = m.G0
	bm = dU - 16
	m.G0 = bm
	B = bm
	bn = base.B2i32(4294967287 < uint32(A-9))
	goto aW
aX:
	if bn != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn2365(m, 16883477, B)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bq = B
		br = 0
		goto h
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	m.StepsLeft = b - 1
	d0 = Fn2479(m)
	a = m.M
	b = m.StepsLeft
	aF = d0
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn2494(m, aF, A)
	a = m.M
	b = m.StepsLeft
	bp = 1
	d2 = m.G1
	if d2 == bp {
		bq = aF
		br = bp
		goto h
	}
	goto a6
a7:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	h = aG
	a2 = i
	j = j + 1
	a3 = s
	l = l + 4
	goto s
K:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	m.G0 = g + 16
	m.StepsLeft = b
	return k
M:
	m.StepsLeft = b - 1
	Fn2804(m)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		C = bt
		D = bu
		E = j
		F = bv
		G = l
		H = k
		I = q
		J = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2627(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aC, aD, aE, aF, aG, e, aH, aI, aJ, aK, aL, aM, aN, aO, aP int32
	var h, ab, ac, O, P, ad, Q, R, S, aQ, aR, aS, aT, aU, aV, aW int32
	var l, aX, aY, n, ae, o, af, v, g, p, aZ, ag, ah, a0, a1, T int32
	var a2, U, a3, q, r, c, ai, aj, ak, a4, s, a5, w, a6, x, a7 int32
	var y, a8, V, k, al, am, an, ao, W, ap, aq, ar, X, as, at, a9 int32
	var t, au, ba, i, Y, j, bb, bc, av, aw, bd, be, u, bf, bg, ax int32
	var bh, z, bi, bj, bk, A, B, bl, bm, bn, ay, bo, az, bp, aA, Z int32
	var C, D, E, bq, F, br, bs, bt, aa, bu, aB, bv, bw, G, H, I int32
	var J, K, L, N, bx, by, bz, bA, bB, bC, f, bD, bE, bF int32
	d = 0
	aC = m.G1
	if aC == 2 {
		goto g
	}
	h = l0
	ab = d
	ac = d
	O = d
	P = d
	ad = d
	Q = d
	R = d
	S = d
h:
	aQ = m.G1
	if aQ == 2 {
		goto i
	}
	l = d
j:
	aX = m.G1
	if aX == 0 {
		goto k
	}
	v = ab
	g = ac
	p = ad
l:
	aZ = m.G1
	ag = 0
	if base.B2i32(aZ == ag)|base.B2i32(l == ag) != 0 {
		goto m
	}
	T = v
n:
	a2 = m.G1
	if a2 != 0 {
		goto o
	}
	U = base.B2i32(T == 0)
p:
	a3 = m.G1
	if a3 == 0 {
		goto q
	}
	q = R
	r = S
r:
	c = T
	ai = U
	aj = P
	ak = Q
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = m.G1
	if a4 == 0 {
		goto t
	}
	i = ai
	Y = aj
	j = ak
u:
	bb = m.G1
	if bb == 0 {
		goto v
	}
	u = Y
w:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(l == 1) != 0 {
		goto x
	}
	z = i
y:
	bi = m.G1
	if bi == 0 {
		goto z
	}
	A = c
	B = j
A:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(l == 2) != 0 {
		goto B
	}
	ay = A
C:
	bo = m.G1
	if bo == 0 {
		goto D
	}
	aA = ay
E:
	Z = aA
	C = z
	D = u
	E = B
e:
	bq = m.G1
	if bq != 0 {
		goto F
	}
	F = g + 8
G:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(l == 3) != 0 {
		goto H
	}
	aa = F
I:
	bu = m.G1
	if aa != 0 {
		goto J
	}
	aB = 1
K:
	if aB == 0 {
		c = aa
		ai = C
		aj = D
		ak = E
		goto s
	}
f:
	bv = m.G1
	if bv == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 36
	aG = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = aH
	ab = aP
	ac = aI
	O = aJ
	P = aK
	ad = aL
	Q = aM
	R = aN
	S = aO
	goto h
a:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = N
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = L
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 36
	m.StepsLeft = b
	return 0
i:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 4
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	l = aW
	goto j
k:
	aY = m.G0
	n = aY - 16
	m.G0 = n
	ae = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(o)+24))
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = af
	v = n + 8
	g = n
	p = ae
	goto l
m:
	ah = 0
	m.StepsLeft = b - 1
	a0 = Fn6445(m, 1639, v, -1, ah, 4)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		G = v
		H = O
		I = P
		J = Q
		K = R
		L = S
		N = ah
		goto a
	}
	T = a0
	goto n
o:
	U = O
	goto p
q:
	if U != 0 {
		goto f
	}
	q = h + 20
	r = h + 16
	goto r
t:
	s = c + 9
	if s&3 == 0 {
		k = s
		goto b
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a5 == 0 {
		goto M
	}
	w = c + 10
	if w&3 == 0 {
		k = w
		goto b
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if a6 == 0 {
		t = w
		goto c
	}
	x = c + 11
	if x&3 == 0 {
		k = x
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if a7 == 0 {
		t = x
		goto c
	}
	y = c + 12
	if y&3 == 0 {
		k = y
		goto b
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if a8 == 0 {
		t = y
		goto c
	}
	V = c + 13
	if V&3 != 0 {
		t = V
		goto c
	}
	k = V
b:
	al = k - 5
	am = k - 4
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = 4
	ao = al + an
	W = am + an
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	aq = -2139062144
	if (16843008-ap|ap)&aq == aq {
		al = ao
		am = W
		goto N
	}
	ar = ao
	X = W
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 1
	at = ar + as
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if a9 != 0 {
		ar = at
		X = X + as
		goto O
	}
	t = at
c:
	au = t - s
P:
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	i = s
	Y = base.B2i32(ba == 0)
	j = au
	goto u
M:
	au = 0
	goto P
v:
	if Y != 0 {
		goto d
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if bc != 46 {
		goto d
	}
	av = j - 1
	switch av {
	case 0:
		Z = c
		C = i
		D = av
		E = j
		goto e
	case 1:
		goto Q
	default:
	}
d:
	be = *(*int32)(unsafe.Add(a, uint32(p+12)))
	u = be
	goto w
Q:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c+10))))
	bd = base.B2i32(aw == 46)
	if aw == 46 {
		Z = c
		C = i
		D = bd
		E = j
		goto e
	}
	goto d
x:
	m.StepsLeft = b - 1
	bg = Fn5921(m, i, j, u)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bh = m.G1
	if bh == ax {
		G = c
		H = i
		I = u
		J = j
		K = q
		L = r
		N = ax
		goto a
	}
	z = bg
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	bj = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	A = bk
	B = bj
	goto A
B:
	m.StepsLeft = b - 1
	bm = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, A, z, g)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		G = A
		H = z
		I = u
		J = B
		K = q
		L = r
		N = 2
		goto a
	}
	ay = bm
	goto C
D:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	bp = base.B2i32(az == 0)
	if az == 0 {
		goto f
	}
	aA = bp
	goto E
F:
	F = Z
	goto G
H:
	m.StepsLeft = b - 1
	bs = Fn6445(m, 1639, F, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		G = F
		H = C
		I = D
		J = E
		K = q
		L = r
		N = 3
		goto a
	}
	aa = bs
	goto I
J:
	aB = bu
	goto K
L:
	bw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(h+24))) = bw
	m.G0 = g + 16
	m.StepsLeft = b
	return 2
}
func Fn2732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bI = Fn4279(m, z, at)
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
	ce = Fn4279(m, B, aA)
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
	Fn5918(m, e)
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
	Fn2455(m, e)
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
		dl = *(*int32)(unsafe.Add(a, _consts[49]))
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
	Fn2345(m, E, 16834645, aU)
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
	Fn6441(m)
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
	ds = *(*int32)(unsafe.Add(a, _consts[49]))
	W = ds
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn2345(m, W, 17892304, 0)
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
	dM = Fn6445(m, 1825, H, -1, 0, a1)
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
	dP = *(*int32)(unsafe.Add(a, uint32(l+24)))
	dQ = *(*int32)(unsafe.Add(a, _consts[50]))
	ab = dQ
	J = dP
	goto P
Q:
	dS = m.G1
	if dS == 2 {
		goto aX
	}
	K = 16825703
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
	d8 = Fn2451(m, K, ad, ae)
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
	Fn2474(m, ag)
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
func Fn2934(m *base.Module) {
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
	aZ = *(*int32)(unsafe.Add(a, _consts[25]))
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
	af = *(*int32)(unsafe.Add(a, _consts[26]))
	ag = *(*int32)(unsafe.Add(a, _consts[25]))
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
	ao = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn7437(m, G, v, s)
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
	bF = *(*int32)(unsafe.Add(a, _consts[51]))
	x = bF
	goto v
w:
	if x != 0 {
		bM = *(*int32)(unsafe.Add(a, _consts[25]))
		if bM == 0 {
		}
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	bH = *(*int32)(unsafe.Add(a, _consts[25]))
	if bH != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[26]))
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
	Fn3013(m)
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
	ax = *(*int32)(unsafe.Add(a, _consts[25]))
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
	bS = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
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
	b3 = *(*int32)(unsafe.Add(a, _consts[53]))
	b4 = *(*int32)(unsafe.Add(a, _consts[54]))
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
	bR = *(*int32)(unsafe.Add(a, _consts[55]))
	if bR == 0 {
		goto af
	}
	goto Y
Z:
	bT = *(*int32)(unsafe.Add(a, _consts[26]))
	az = bT + 616
	bU = *(*int32)(unsafe.Add(a, uint32(az)))
	if bU != 0 {
		aA = az
		goto ac
	}
	goto aa
ab:
	bV = *(*int32)(unsafe.Add(a, _consts[26]))
	bW = *(*int32)(unsafe.Add(a, uint32(bV+32)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW+328)))
	aB = bX
	goto ad
C:
	m.StepsLeft = c - 1
	Fn2836(m, O, L)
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
	ca = *(*int32)(unsafe.Add(a, _consts[25]))
	if ca != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[26]))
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
func Fn3085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a9, ba, bb, bc, bd, d, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, c, v, w, T, aw, ax, o, p, q, r, bo, bp, bq, br, bs int32
	var bt, bu, x, bv, ay, i, k, bw, y, az, aA, aB, l, aC, U, f int32
	var aD, z, j, bx, aE, by, A, h, bz, bA, bB, s, B, bC, aF, bD int32
	var bE, C, bF, D, aG, V, bG, W, aH, X, aI, aJ, Y, aK, aL, aM int32
	var aN, E, n, Z, F, bH, aO, G, aP, aQ, aR, aS, bI, aa, ab, ac int32
	var ad, ae, af, ag, bJ, H, bK, aT, bL, bM, bN, bO, bP, I, bQ, bR int32
	var bS, bT, ah, ai, J, aU, bU, bV, bW, bX, bY, bZ, b0, aV, b1, b2 int32
	var t, aj, ak, b3, aW, al, b4, b5, aX, b6, b7, b8, b9, ca, cb, cc int32
	var K, cd, ce, cf, aY, aZ, cg, a0, L, u, N, O, P, Q, R, S int32
	var ch, a1, a2, a3, a4, a5, a6, a7, a8, ci, cj, am, ck, cl, cm, an int32
	var ao, ap, aq, ar, as, at, au, av, cn, co, cp, cq, cr, cs, e, ct int32
	var cu, cv int32
	g = 0
	a9 = m.G1
	if a9 == 2 {
		goto e
	}
	c = l0
	v = l1
	w = l2
	T = g
	aw = g
	ax = g
	o = g
	p = g
	q = g
	r = g
f:
	bo = m.G1
	if bo == 2 {
		goto g
	}
	x = g
h:
	bv = m.G1
	if bv == 0 {
		goto i
	}
	i = aw
	k = ax
j:
	bw = m.G1
	if bw == 0 {
		goto k
	}
	az = T
	aA = k
	aB = q
	l = r
l:
	aC = az
	U = i
	f = aA
	aD = o
	z = p
	j = aB
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = m.G1
	if bx == 0 {
		goto n
	}
	A = aC
	h = aD
o:
	bz = m.G1
	if bz == 0 {
		goto p
	}
	s = A
	B = U
q:
	bC = m.G1
	aF = 0
	if base.B2i32(bC == aF)|base.B2i32(x == aF) != 0 {
		goto r
	}
	C = z
s:
	bF = m.G1
	if bF == 0 {
		goto t
	}
	aK = s
	aL = B
	aM = h
	aN = C
u:
	E = aK
	n = aL
	Z = aM
	F = aN
c:
	bH = m.G1
	if bH == 0 {
		goto v
	}
	aQ = f
	aR = Z
	aS = j
w:
	bI = m.G1
	if bI == 0 {
		goto x
	}
	aa = E
	ab = n
	ac = aQ
	ad = aR
	ae = F
	af = aS
	ag = l
y:
	bJ = m.G1
	if bJ != 0 {
		goto z
	}
	H = c + 16
A:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(x == 1) != 0 {
		goto B
	}
	a0 = aa
C:
	L = H
	u = a0
	N = ab
	O = ac
	P = ad
	Q = ae
	R = af
	S = ag
a:
	ch = m.G1
	if ch == 0 {
		goto D
	}
	a1 = L
	a2 = u
	a3 = N
	a4 = O
	a5 = P
	a6 = Q
	a7 = R
	a8 = S
E:
	ci = m.G1
	if ci == 0 {
		goto F
	}
	am = a1
G:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(x == 2) != 0 {
		goto H
	}
I:
	cm = m.G1
	if cm == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 40
	bd = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = be
	v = bn
	w = bf
	T = bh
	aw = bg
	ax = bi
	o = bj
	p = bl
	q = bk
	r = bm
	goto f
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = av
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ao
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ar
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = at
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = as
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = au
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 40
	m.StepsLeft = b
	return 0
g:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	x = bu
	goto h
i:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	i = ay
	k = ay & 32768
	goto j
k:
	if k != 0 {
		aa = T
		ab = i
		ac = k
		ad = o
		ae = p
		af = q
		ag = r
		goto y
	}
	y = 0
	if i&983040 == y {
		L = c
		u = y
		N = i
		O = k
		P = o
		Q = p
		R = q
		S = r
		goto a
	}
	if i&15728640 == 0 {
		L = c
		u = y
		N = i
		O = k
		P = o
		Q = p
		R = q
		S = r
		goto a
	}
	az = y
	aA = c + 20
	aB = 0
	l = c + 16
	goto l
n:
	aE = j + l
	by = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	A = base.B2i32(by == 0)
	h = aE
	goto o
p:
	if A != 0 {
		E = A
		n = U
		Z = h
		F = z
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(f+4)))
	s = bB
	B = bA
	goto q
r:
	m.StepsLeft = b - 1
	bD = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, B, s, w)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		an = c
		ao = s
		ap = B
		aq = f
		ar = h
		as = z
		at = j
		au = l
		av = 0
		goto b
	}
	C = bD
	goto s
t:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if D&32768 != 0 {
		a1 = c
		a2 = s
		a3 = D
		a4 = f
		a5 = h
		a6 = C
		a7 = j
		a8 = l
		goto E
	}
	aG = 0
	V = C - 1
	switch V {
	case 0, 2:
		L = c
		u = aG
		N = D
		O = f
		P = h
		Q = V
		R = j
		S = l
		goto a
	case 1:
	default:
		E = aG
		n = D
		Z = h
		F = V
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 10
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(bG)
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = 16
	X = int32(uint32(W)>>(uint(aH)%32))&15 - 1
	aI = W & -983041
	aJ = X<<(uint(aH)%32) | aI
	if X != 0 {
		goto K
	}
	Y = W & -16711681
L:
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	aK = aJ
	aL = Y
	aM = X
	aN = aI
	goto u
K:
	Y = aJ
	goto L
v:
	aO = f + 8
	G = j + 1
	aP = base.B2i32(uint32(G) < uint32(int32(uint32(n)>>20)&15))
	if uint32(G) < uint32(int32(uint32(n)>>20)&15) {
		aC = E
		U = n
		f = aO
		aD = aP
		z = F
		j = G
		goto m
	}
	aQ = aO
	aR = aP
	aS = G
	goto w
x:
	m.StepsLeft = b
	return 0
z:
	H = c
	goto A
B:
	aT = 0
	bL = m.G1
	if bL == 2 {
		goto M
	}
	ah = H
	ai = v
	J = w
	aU = aT
N:
	bU = m.G1
	if bU == 2 {
		goto O
	}
	aV = aT
P:
	b1 = m.G1
	if b1 == 0 {
		goto Q
	}
	aj = ai
	ak = aU
R:
	b3 = m.G1
	aW = 0
	if base.B2i32(b3 == aW)|base.B2i32(aV == aW) != 0 {
		goto S
	}
	aX = J
T:
	b6 = m.G1
	if b6 == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aZ = 1
	cg = m.G1
	if cg == aZ {
		an = H
		ao = aa
		ap = ab
		aq = ac
		ar = ad
		as = ae
		at = af
		au = ag
		av = aZ
		goto b
	}
	a0 = aY
	goto C
M:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 16
	bP = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(I)))
	bR = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(I)+12))
	ah = bQ
	ai = bR
	J = bS
	aU = bT
	goto N
V:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = al
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ah
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = ak
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 16
	aY = 0
	goto d
O:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aV = b0
	goto P
Q:
	b2 = m.G0
	t = b2 - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ai
	aj = t + 8
	ak = t
	goto R
S:
	al = 0
	m.StepsLeft = b - 1
	b4 = Fn5833(m, ah, 3470, al, aj, al)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto V
	}
	aX = b4
	goto T
U:
	m.G0 = ak + 16
	aY = aX
	goto d
D:
	m.StepsLeft = b
	return u
F:
	cj = *(*int32)(unsafe.Add(a, _consts[9]))
	am = cj
	goto G
H:
	m.StepsLeft = b - 1
	Fn2345(m, am, 16829017, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		an = am
		ao = a2
		ap = a3
		aq = a4
		ar = a5
		as = a6
		at = a7
		au = a8
		av = 2
		goto b
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3086(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	be = Fn3087(m, x)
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
	bj = *(*int32)(unsafe.Add(a, _consts[56]))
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
	bA = Fn6838(m, A, N, 2)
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
	bO = *(*int32)(unsafe.Add(a, _consts[9]))
	C = bO
	P = ay
	Q = B
	goto z
A:
	m.StepsLeft = b - 1
	Fn2345(m, C, 16801105, 0)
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
	bU = *(*int32)(unsafe.Add(a, _consts[56]))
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
	cc = Fn6854(m, S, T, U)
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
	Z = 1929
	aa = X
	ab = 1930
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
	cL = Fn2501(m, ae, Z, aa, ab, ac)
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
func Fn3246(m *base.Module, l0 int32, l1 int32) int32 {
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
	cJ = Fn4449(m, g, 5, 16845851, 3377)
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
	cZ = *(*int32)(unsafe.Add(a, _consts[25]))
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
	a8 = *(*int32)(unsafe.Add(a, _consts[26]))
	a9 = *(*int32)(unsafe.Add(a, _consts[25]))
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
	bh = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn7437(m, av, K, H)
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
	bo = *(*int32)(unsafe.Add(a, _consts[57]))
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
	bv = Fn8196(m, j, bu)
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
	d8 = *(*int32)(unsafe.Add(a, _consts[58]))
	d9 = *(*int32)(unsafe.Add(a, _consts[6]))
	aK = d9
	aL = d8
	goto aP
aQ:
	m.StepsLeft = b - 1
	eb = Fn5881(m, aK, Z, aJ, aL)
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
	eG = Fn1416(m, 2, ad)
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
	eW = *(*int32)(unsafe.Add(a, _consts[25]))
	if eW != 0 {
		aP = af
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, _consts[26]))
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
func Fn3253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bx = Fn6988(m, T, R, z, as)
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
	bN = Fn1489(m, c, e)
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
	bR = Fn1474(m, c, B)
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
	D = 2088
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
	ci = Fn2852(m, E)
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
	cl = Fn2505(m)
	a = m.M
	b = m.StepsLeft
	af = cl
	goto al
am:
	m.StepsLeft = b - 1
	cn = Fn6480(m, D, aa, ae, ab, 0, af)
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
func Fn3284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bT = Fn4447(m, i, 5, 16845851, 3377)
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
	n = 16861111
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
	cu = Fn1921(m, c)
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
	cz = Fn1916(m, o)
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
	ag = Fn8192(m, aO, 0, cC)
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
	cE = Fn5971(m, c)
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
	Fn2345(m, G, 16808520, H)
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
	Fn2345(m, al, 16852090, g)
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
	c5 = Fn3280(m, O, j)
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
	dl = Fn1475(m, k, d)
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
func Fn3333(m *base.Module, l0 int32, l1 int32) int32 {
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
	if D == 17891756 {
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
	Fn2371(m, C, 17891756)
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
		v = 18652948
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
	aI = 18654428
ae:
	v = aI
	goto b
ac:
	v = 18652944
	goto b
ab:
	v = 18652940
	goto b
ad:
	aI = 18652876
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
	ch = Fn6783(m, H, J, 3956)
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
	cm = Fn5914(m, K)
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
	N = 16915547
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
	cS = Fn5906(m, ai, N, ah, a4)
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
	dq = Fn4447(m, d, 5, 16845851, 3377)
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
	du = Fn5987(m, am, P)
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
	d1 = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[59])))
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
	Fn2365(m, 16884778, y)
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
	av = 16914095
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
	eC = Fn5794(m, au, av, U)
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
	Fn2372(m, z, 16866328)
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
func Fn3393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn5918(m, c)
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
	aP = Fn3394(m, f, C, D, y)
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
	aS = *(*int32)(unsafe.Add(a, _consts[60]))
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
	aV = *(*int32)(unsafe.Add(a, _consts[60]))
	ad = *(*int32)(unsafe.Add(a, uint32(aV+20)))
	aW = *(*int32)(unsafe.Add(a, uint32(ad+ab)))
	ae = ad
	af = aW
	goto P
x:
	m.StepsLeft = b - 1
	Fn2455(m, c)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[49]))
	B = a1
	goto C
D:
	m.StepsLeft = b - 1
	Fn2345(m, B, 16834645, 0)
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
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ak
	T = ak
	U = S
	goto V
W:
	m.StepsLeft = b - 1
	Fn6440(m, T)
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
	bA = *(*int32)(unsafe.Add(a, _consts[49]))
	V = bA
	goto K
L:
	m.StepsLeft = b - 1
	Fn2345(m, V, 17892304, 0)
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
func Fn3422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bX = Fn1968(m)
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
	aF = Fn1916(m, E)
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
	Fn2345(m, S, 16866542, 0)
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
	Fn2345(m, af, 16866687, 0)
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
	cn = Fn3426(m, N)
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
	cI = Fn4410(m, j)
	a = m.M
	b = m.StepsLeft
	al = cI
	goto aA
aB:
	aV = 1
	m.StepsLeft = b - 1
	cK = Fn5886(m, al, j, aV)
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
	cZ = Fn3450(m, I, W, Y)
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
	dl = Fn8060(m, U, ap)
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
	*(*int32)(unsafe.Add(a, _consts[50])) = ar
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
	dE = Fn3627(m, d)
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
func Fn3449(m *base.Module, l0 int32) {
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
	aP = *(*int32)(unsafe.Add(a, _consts[61]))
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
	aU = *(*int32)(unsafe.Add(a, _consts[62]))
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
	Fn6851(m, x)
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
	be = Fn6854(m, x, I, y)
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
	bs = *(*int32)(unsafe.Add(a, _consts[63]))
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
	bv = Fn6292(m, 16913177, 7)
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
	*(*int32)(unsafe.Add(a, _consts[63])) = L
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
	bQ = Fn6990(m, B, O, P, Q, 10, ak)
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
	b5 = *(*int32)(unsafe.Add(a, _consts[49]))
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	goto D
E:
	m.StepsLeft = b - 1
	b7 = Fn2498(m, 2143, d, 2144, d, h)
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
	ce = *(*int32)(unsafe.Add(a, _consts[49]))
	R = ce
	goto L
M:
	m.StepsLeft = b - 1
	Fn2345(m, R, 16834645, 0)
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
func Fn3621(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, bb, bc, bd, be, bf, u, bg, bh, bi, bj, c, g, ax, h, bk int32
	var bl, bm, bn, bo, bp, bq, e, br, bs, O, bt, ay, bu, bv, P, bw int32
	var bx, v, az, by, Q, bz, bA, bB, w, bC, bD, bE, aA, aB, aC, x int32
	var y, z, bF, aD, bG, r, bH, bI, bJ, bK, bL, s, bM, bN, bO, bP int32
	var bQ, bR, d, aE, R, aF, aG, aH, bS, bT, bU, bV, bW, bX, bY, aI int32
	var bZ, b0, b1, b2, aJ, aK, b3, S, aL, T, b4, aM, aN, E, A, U int32
	var aO, b5, b6, b7, V, b8, aP, b9, ca, cb, cc, W, aQ, cd, ce, cf int32
	var cg, ch, ci, cj, ck, cl, cm, t, cn, co, cp, cq, cr, aR, X, aS int32
	var aT, aU, aV, Y, cs, F, ct, aW, aX, Z, cu, cv, cw, aY, aa, ab int32
	var cx, G, ac, ad, ae, cy, af, cz, cA, cB, cC, cD, ag, cE, cF, cG int32
	var i, aZ, a0, cH, cI, cJ, cK, cL, cM, cN, H, cO, cP, cQ, I, B int32
	var cR, a1, cS, cT, C, cU, J, cV, cW, cX, K, cY, cZ, a2, c0, ah int32
	var c1, c2, c3, ai, aj, ak, al, c4, c5, c6, c7, c8, c9, am, da, db int32
	var dc, dd, de, an, a3, a4, a5, df, dg, dh, ao, ap, di, dj, dk, dl int32
	var dm, dn, aq, do, dp, dq, L, ar, as, dr, ds, dt, du, dv, dw, dx int32
	var at, dy, a6, dz, dA, au, dB, a7, dC, dD, a8, a9, dE, dF, dG, dH int32
	var dI, dJ, av, dK, dL, dM, dN, dO, j, k, l, n, o, dP, dQ, dR int32
	var dS, dT, dU, D, dV, dW, dX int32
	var dY, p, dZ, f, aw, ba, q int64
	_ = cZ
	N = 0
	bb = m.G1
	if bb == 2 {
		goto h
	}
	c = l0
	p = l1
	g = l2
	ax = N
	h = N
i:
	bk = m.G1
	if bk == 2 {
		goto j
	}
	e = N
k:
	br = m.G1
	if br == 0 {
		goto l
	}
	O = ax
m:
	bt = m.G1
	ay = 0
	if base.B2i32(bt == ay)|base.B2i32(e == ay) != 0 {
		goto n
	}
	P = O
o:
	bw = m.G1
	bx = m.G1
	if bx != 0 {
		goto p
	}
	v = base.B2i32(P < 0)
q:
	if v != 0 {
		goto r
	}
	az = 1
s:
	if az != 0 {
		goto t
	}
	G = c
	aw = p
	ac = g
	ad = v
	ae = h
u:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 5) != 0 {
		goto v
	}
w:
	de = m.G1
	if de == 0 {
		goto x
	}
	an = G
	ba = aw
	a3 = ac
	a4 = ad
	a5 = ae
y:
	df = m.G1
	if df == 0 {
		goto z
	}
	ao = an
	ap = a3
A:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(e == 6) != 0 {
		goto B
	}
C:
	dO = m.G1
	if dO == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 24
	bf = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+20))
	dY = *(*int64)(unsafe.Add(a, uint32(u)+4))
	c = bg
	p = dY
	g = bh
	ax = bi
	h = bj
	goto i
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = o
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = n
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 24
	m.StepsLeft = b
	return 0
j:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	e = bq
	goto k
l:
	bs = 18818292
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
	O = bs
	goto m
n:
	m.StepsLeft = b - 1
	bu = Fn3369(m, c)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		j = c
		q = p
		k = g
		l = O
		n = h
		o = 0
		goto a
	}
	P = bu
	goto o
p:
	v = P
	goto q
r:
	az = bw
	goto s
t:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(e == 1) != 0 {
		goto E
	}
F:
	bA = m.G1
	if bA == 0 {
		goto G
	}
	w = v
H:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(e == 2) != 0 {
		goto I
	}
	f = p
J:
	bE = m.G1
	if bE == 0 {
		goto K
	}
	x = g
	y = w
	z = h
L:
	bF = m.G1
	aD = 0
	if z&base.B2i32(bF == aD) == aD {
		goto M
	}
	aV = x
	Y = y
N:
	cs = m.G1
	if cs != 0 {
		goto O
	}
	F = base.B2i32(f != 0)
P:
	ct = m.G1
	if ct == 0 {
		goto Q
	}
	Z = F
R:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	aY = c
T:
	aa = aY
	ab = Z
c:
	cx = m.G1
	if cx == 0 {
		goto U
	}
	G = aa
	aw = f
	ac = ab
	ad = Y
	ae = z
	goto u
E:
	Q = 1
	m.StepsLeft = b - 1
	Fn3374(m, c, Q)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == Q {
		j = c
		q = p
		k = g
		l = v
		n = h
		o = Q
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, _consts[50])) = 0
	bB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	w = bB
	goto H
I:
	m.StepsLeft = b - 1
	dZ = Fn8050(m, w, p, g)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		j = c
		q = p
		k = g
		l = w
		n = h
		o = 2
		goto a
	}
	f = dZ
	goto J
K:
	if f < 0 {
		goto V
	}
W:
	aB = c + 84
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	x = aB
	y = aC
	z = base.B2i32(aC == 0)
	goto L
V:
	aA = *(*int32)(unsafe.Add(a, _consts[50]))
	if aA != 0 {
		an = c
		ba = f
		a3 = aA
		a4 = w
		a5 = h
		goto y
	}
	goto W
M:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 3) != 0 {
		goto X
	}
Y:
	cr = m.G1
	if cr == 0 {
		goto Z
	}
	aT = x
	aU = y
aa:
	aV = aT
	Y = aU
	goto N
X:
	r = 0
	bH = m.G1
	if bH == 2 {
		goto ab
	}
	d = y
	aE = r
	R = r
	aF = r
	aG = r
	aH = r
ac:
	bS = m.G1
	if bS == 2 {
		goto ad
	}
	aI = r
ae:
	bZ = m.G1
	if bZ == 0 {
		goto af
	}
	S = aE
	aL = R
	T = aH
ag:
	b4 = m.G1
	if b4 == 0 {
		goto ah
	}
	aM = S
	aN = aL
	E = aG
ai:
	A = aM
	U = aN
	aO = aF
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = m.G1
	if b5 == 0 {
		goto ak
	}
	V = aO
al:
	b8 = m.G1
	aP = 0
	if base.B2i32(b8 == aP)|base.B2i32(aI == aP) != 0 {
		goto am
	}
an:
	ca = m.G1
	if ca == 0 {
		goto ao
	}
d:
	ce = m.G1
	if ce == 0 {
		goto ap
	}
e:
	cq = m.G1
	if cq == 1 {
		j = c
		q = f
		k = x
		l = y
		n = z
		o = 3
		goto a
	}
	goto Y
ab:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 24
	bL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	bN = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = bM
	aE = bR
	R = bN
	aF = bO
	aG = bP
	aH = bQ
	goto ac
aq:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = 0
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = T
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 24
	goto e
ad:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	aI = bY
	goto ae
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if b0 != 0 {
		goto ar
	}
	aJ = R
as:
	aK = d + 60
	b3 = *(*int32)(unsafe.Add(a, uint32(aK)))
	S = base.B2i32(b3 <= 0)
	aL = aJ
	T = aK
	goto ag
ar:
	b1 = *(*int32)(unsafe.Add(a, uint32(d+16)))
	b2 = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn2967(m, b1)
	a = m.M
	b = m.StepsLeft
	aJ = b2
	goto as
ah:
	if S != 0 {
		goto d
	}
	aM = 16
	aN = 0
	E = d + 48
	goto ai
ak:
	b6 = *(*int32)(unsafe.Add(a, uint32(E)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6+A-16)))
	V = b7
	goto al
am:
	m.StepsLeft = b - 1
	Fn6694(m, V)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		goto aq
	}
	goto an
ao:
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+A-12)))
	m.StepsLeft = b - 1
	Fn2967(m, cc)
	a = m.M
	b = m.StepsLeft
	W = U + 1
	aQ = *(*int32)(unsafe.Add(a, uint32(T)))
	cd = base.B2i32(W < aQ)
	if W < aQ {
		A = A + 24
		U = W
		aO = cd
		goto aj
	}
	goto d
ap:
	cf = *(*int32)(unsafe.Add(a, uint32(d+32)))
	m.StepsLeft = b - 1
	Fn2967(m, cf)
	a = m.M
	b = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(d+48)))
	m.StepsLeft = b - 1
	Fn2967(m, cg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn2967(m, d)
	a = m.M
	b = m.StepsLeft
	goto e
Z:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	aR = c + 88
	X = *(*int32)(unsafe.Add(a, uint32(aR)))
	if X != 0 {
		goto at
	}
au:
	*(*int32)(unsafe.Add(a, uint32(c+100))) = 0
	aS = c + 92
	*(*int64)(unsafe.Add(a, uint32(aS))) = 0
	aT = aS
	aU = X
	goto aa
at:
	m.StepsLeft = b - 1
	Fn2967(m, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	goto au
O:
	F = aV
	goto P
Q:
	if F != 0 {
		aa = c
		ab = F
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	aX = base.B2i32(aW&16 == 0)
	if aW&16 == 0 {
		aa = c
		ab = aX
		goto c
	}
	Z = aX
	goto R
S:
	m.StepsLeft = b - 1
	cv = Fn3627(m, c)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		j = c
		q = f
		k = Z
		l = Y
		n = z
		o = 4
		goto a
	}
	aY = cv
	goto T
U:
	m.StepsLeft = b
	return f
v:
	af = 0
	cz = m.G1
	if cz == 2 {
		goto av
	}
	i = G
	aZ = af
	a0 = af
aw:
	cH = m.G1
	if cH == 2 {
		goto ax
	}
	H = af
ay:
	cO = m.G1
	if cO == 0 {
		goto az
	}
	I = aZ
	B = a0
aA:
	cR = m.G1
	a1 = 0
	if base.B2i32(cR == a1)|base.B2i32(H == a1) != 0 {
		goto aB
	}
	C = I
aC:
	cU = m.G1
	if cU != 0 {
		goto aD
	}
	J = base.B2i32(B != 64)
aE:
	cV = m.G1
	if cV == 0 {
		goto aF
	}
	K = i
aG:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(H == 1) != 0 {
		goto aH
	}
aI:
	ah = K
f:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(H == 2) != 0 {
		goto aJ
	}
aK:
	c3 = m.G1
	if c3 == 0 {
		goto aL
	}
aM:
	dd = m.G1
	if dd == 1 {
		j = G
		q = aw
		k = ac
		l = ad
		n = ae
		o = 5
		goto a
	}
	goto w
av:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(ag)))
	cF = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	i = cE
	aZ = cG
	a0 = cF
	goto aw
b:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = al
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ai
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = aj
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 12
	goto aM
ax:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	H = cN
	goto ay
az:
	cP = *(*int32)(unsafe.Add(a, _consts[50]))
	cQ = *(*int32)(unsafe.Add(a, uint32(i+24)))
	I = cQ
	B = cP
	goto aA
aB:
	m.StepsLeft = b - 1
	cS = Fn2451(m, 16852249, B, I)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		ai = i
		aj = I
		ak = B
		al = 0
		goto b
	}
	C = cS
	goto aC
aD:
	J = B
	goto aE
aF:
	if J != 0 {
		ah = i
		goto f
	}
	cW = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if cW&131072 == 0 {
		ah = i
		goto f
	}
	cX = *(*int32)(unsafe.Add(a, _consts[64]))
	K = cX
	goto aG
aH:
	m.StepsLeft = b - 1
	cZ = Fn6853(m, C, K, 27)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	c0 = m.G1
	if c0 == a2 {
		ai = K
		aj = C
		ak = J
		al = a2
		goto b
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn2474(m, C)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		ai = ah
		aj = C
		ak = J
		al = 2
		goto b
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	dg = *(*int32)(unsafe.Add(a, _consts[50]))
	dh = *(*int32)(unsafe.Add(a, uint32(an+24)))
	ao = dh
	ap = dg
	goto A
B:
	dj = m.G1
	if dj == 2 {
		goto aN
	}
	L = 16800798
	ar = ap
	as = ao
aO:
	dr = m.G1
	if dr == 2 {
		goto aP
	}
	at = 0
aQ:
	dy = m.G1
	a6 = 0
	if base.B2i32(dy == a6)|base.B2i32(at == a6) != 0 {
		goto aR
	}
	au = L
aS:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(at == 1) != 0 {
		goto aT
	}
aU:
	dD = m.G1
	if dD == 0 {
		goto aV
	}
aW:
	dN = m.G1
	if dN == 1 {
		j = ao
		q = ba
		k = ap
		l = a4
		n = a5
		o = 6
		goto a
	}
	goto C
aN:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 12
	dn = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(aq)))
	dp = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	L = do
	ar = dp
	as = dq
	goto aO
g:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = a9
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(av))) = a8
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = as
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 12
	goto aW
aP:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	at = dx
	goto aQ
aR:
	m.StepsLeft = b - 1
	dz = Fn2451(m, L, ar, as)
	a = m.M
	b = m.StepsLeft
	dA = m.G1
	if dA == 1 {
		a8 = L
		a9 = 0
		goto g
	}
	au = dz
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn2474(m, au)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dC = m.G1
	if dC == a7 {
		a8 = au
		a9 = a7
		goto g
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak
	T = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	bd = *(*int32)(unsafe.Add(a, uint32(T+248)))
	if bd != 0 {
		goto J
	}
	be = *(*int32)(unsafe.Add(a, uint32(T+244)))
	U = be
K:
	s = U
	x = base.B2i32(U == 2)
	V = T
	goto o
I:
	w = 0
	goto a
J:
	U = 2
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
	bE = Fn3673(m, y, u, 128)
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
	bI = Fn2502(m, 3357, d, 3356, z)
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
	*(*int32)(unsafe.Add(a, _consts[50])) = 0 - e>>1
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
	cc = Fn4279(m, A, ay)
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
	Fn6581(m, q, ac, aM)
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
	c5 = Fn6455(m, g, 2333, ae, 2)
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
func Fn3680(m *base.Module, l0 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c = aE
	ag = aF
	x = aJ
	ah = aG
	y = aH
	z = aI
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
	al = base.B2i32(A == 17892528)
	if A == 17892528 {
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
	Fn2371(m, E, 17892528)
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
	a2 = Fn3679(m, c)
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
	a6 = Fn3677(m, e, F, l)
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
	bc = Fn3681(m, h, 16, G, p, au, au)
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
	ad = 16938313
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
	bA = Fn5794(m, ac, ad, I)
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
	Fn2372(m, D, 16819401)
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
func Fn3825(m *base.Module, l0 int32) int32 {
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
	bU = *(*int32)(unsafe.Add(a, _consts[65]))
	E = aO
	F = bU
	ah = ag
	goto ah
ai:
	m.StepsLeft = b - 1
	bW = Fn2814(m, E, F, 4, 20)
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
	Fn6784(m, j)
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
	Fn4984(m, H)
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
	cK = Fn3827(m, I)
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
	cO = Fn3827(m, J)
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
	c7 = *(*int32)(unsafe.Add(a, _consts[66]))
	am = c7
	goto aD
aE:
	m.StepsLeft = b - 1
	c9 = Fn5224(m, am, L, al)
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
	dn = Fn5012(m, N)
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
	ap = 16976656
aJ:
	*(*int32)(unsafe.Add(a, uint32(r))) = ap
	aq = ap
	goto O
aI:
	dr = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[67])))
	ap = dr
	goto aJ
P:
	m.StepsLeft = b - 1
	Fn2365(m, 16962969, r)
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
	dx = Fn3827(m, P)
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
	dT = *(*int32)(unsafe.Add(a, _consts[68]))
	bc = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bc
	S = dT
	T = bc
	au = at
	goto aP
aQ:
	m.StepsLeft = b - 1
	dV = Fn2814(m, T, S, 14, 20)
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
	Fn2819(m, c, k)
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
	Fn2819(m, c, p)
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
	Fn6784(m, c)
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
	Fn4984(m, aa)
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
func Fn4012(m *base.Module, l0 int32) int32 {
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
	aT = *(*int32)(unsafe.Add(a, _consts[69]))
	aU = *(*int32)(unsafe.Add(a, _consts[70]))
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
	aX = Fn6292(m, 16852710, 9)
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
	*(*int32)(unsafe.Add(a, _consts[69])) = N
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
	bk = Fn6988(m, R, P, B, ak)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[70]))
	E = bQ
	goto aj
ak:
	m.StepsLeft = b - 1
	bS = Fn2825(m, E, 4, 17898740)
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
	Fn2819(m, c, e)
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
	Fn6784(m, c)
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
	b6 = Fn4985(m, c)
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
	ck = *(*int32)(unsafe.Add(a, _consts[70]))
	cl = *(*int32)(unsafe.Add(a, _consts[71]))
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
	co = Fn6292(m, 16852710, 9)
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
	*(*int32)(unsafe.Add(a, _consts[71])) = Y
	goto aE
H:
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	goto I
J:
	aw = 1
	m.StepsLeft = b - 1
	ct = Fn6978(m, y, K, aw, t)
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
	cx = *(*int32)(unsafe.Add(a, _consts[70]))
	if cw != cx {
		L = f
		goto e
	}
	ay = i
	goto M
i:
	switch d {
	case 0:
		i = 18652948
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
	ax = 18654428
aI:
	i = ax
	goto d
aG:
	i = 18652944
	goto d
aF:
	i = 18652940
	goto d
aH:
	ax = 18652876
	goto aI
N:
	m.StepsLeft = b - 1
	cz = Fn4016(m, d)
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
func Fn4206(m *base.Module, l0 int32, l1 int32) int32 {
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
	b7 = Fn1630(m, c, aU, aV)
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
	cr = *(*int32)(unsafe.Add(a, _consts[24]))
	T = cr
	goto aa
ab:
	at = 1
	m.StepsLeft = b - 1
	ct = Fn1604(m, T, at, at)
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
	c4 = Fn1685(m, l, bh, e)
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
	c7 = Fn1619(m, aa)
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
	db = Fn4451(m, e)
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
	dg = Fn1678(m, ab, ad, ae, ac)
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
	dj = Fn1619(m, af)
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
	eu = Fn4470(m, f)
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
	dS = *(*int32)(unsafe.Add(a, _consts[65]))
	ak = bw
	al = dS
	aE = aD
	goto aX
aY:
	m.StepsLeft = b - 1
	dU = Fn2814(m, ak, al, 4, 20)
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
	Fn6784(m, g)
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
	ee = *(*int32)(unsafe.Add(a, _consts[72]))
	aH = ee
	goto O
P:
	m.StepsLeft = b - 1
	Fn2345(m, aH, 16921765, 0)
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
func Fn4239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	av = *(*int32)(unsafe.Add(a, _consts[73]))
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
	aO = Fn6990(m, z, D, E, F, 10, Q)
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
	Fn1830(m, d, n, 16862361)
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
	bd = Fn6978(m, o, C, Y, i)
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
	Fn2345(m, B, 16890299, 0)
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
	Fn1830(m, J, n, 16836136)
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
func Fn4283(m *base.Module, l0 int32, l1 int32) {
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
	ao = *(*int32)(unsafe.Add(a, _consts[27]))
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
	Fn2345(m, h, 16818946, L)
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
	at = *(*int32)(unsafe.Add(a, _consts[27]))
	i = at
	goto r
s:
	m.StepsLeft = b - 1
	Fn2345(m, i, 16818946, 0)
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
	ay = *(*int32)(unsafe.Add(a, _consts[27]))
	j = ay
	goto w
x:
	m.StepsLeft = b - 1
	Fn2345(m, j, 16944034, 0)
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
	Fn2345(m, u, 16819083, 0)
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
func Fn4307(m *base.Module, l0 int32, l1 int32) int32 {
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
	bp = Fn1653(m, c, d)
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
	db = Fn8148(m, i, w+8)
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
	bM = Fn1649(m, al)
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
	bP = Fn1619(m, I)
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
	bS = Fn1653(m, v, J)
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
	b8 = Fn4238(m, k, c, 135)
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
	ce = Fn1653(m, e, c)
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
	ci = *(*int32)(unsafe.Add(a, _consts[74]))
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
	cD = Fn4409(m, cC)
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
		A = 18652948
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
	aS = 18654428
aQ:
	A = aS
	goto d
aO:
	A = 18652944
	goto d
aN:
	A = 18652940
	goto d
aP:
	aS = 18652876
	goto aQ
aJ:
	m.StepsLeft = b - 1
	cF = Fn6783(m, P, ag, 3956)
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
	Fn2345(m, L, 16806862, r)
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
func Fn4315(m *base.Module, l0 int32, l1 int32) int32 {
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
	dH = Fn4451(m, c)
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
	d3 = *(*int32)(unsafe.Add(a, _consts[24]))
	am = d3
	an = b0 ^ J - b0
	goto aq
ar:
	bf = 1
	m.StepsLeft = b - 1
	d5 = Fn1604(m, am, bf, bf)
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
	eF = Fn1685(m, k, cf, d)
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
	eI = Fn1619(m, au)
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
	eM = Fn4451(m, d)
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
	eR = Fn1678(m, av, az, ay, ax)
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
	eU = Fn1619(m, aA)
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
	fr = *(*int32)(unsafe.Add(a, _consts[24]))
	aE = fr
	aF = cu ^ T - cu
	goto a9
ba:
	br = 1
	m.StepsLeft = b - 1
	ft = Fn1604(m, aE, br, br)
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
	f3 = Fn1685(m, n, cI, e)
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
	f6 = Fn1619(m, aM)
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
	ga = Fn4451(m, e)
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
	gf = Fn1678(m, aN, aR, aQ, aP)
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
	gi = Fn1619(m, aS)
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
	gP = *(*int32)(unsafe.Add(a, _consts[24]))
	aV = gP
	aW = cX ^ ac - cX
	goto bS
bT:
	bG = 1
	m.StepsLeft = b - 1
	gR = Fn1604(m, aV, bG, bG)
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
	hv = Fn1685(m, p, dd, f)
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
	hy = Fn1619(m, a2)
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
	hC = Fn4451(m, f)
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
	hH = Fn1678(m, a3, a7, a6, a5)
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
	hK = Fn1619(m, a8)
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
func Fn4340(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, af, ag, ah, ai, aj, D, ak, al, s, t, am, an, ao, ap, aq int32
	var ar, as, at, E, au, av, aw, ax, ay, j, az, aA, aB, aC, F, b int32
	var G, k, aD, aE, aF, aG, aH, aI, aJ, u, aK, aL, H, v, e, aM int32
	var aN, aO, I, aP, J, w, f, aQ, K, x, aR, aS, aT, aU, aV, l int32
	var aW, aX, aY, aZ, n, y, z, A, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var L, N, a8, a9, O, ba, bb, bc, bd, be, bf, bg, o, bh, bi, bj int32
	var P, bk, c, bl, Q, bm, R, S, T, U, V, W, p, B, C, bn int32
	var g, h, q, bo, X, bp, bq, Y, Z, aa, ab, br, bs, bt, bu, bv int32
	var bw, r, bx, by, bz, ac, bA, ad, bB, bC, bD, bE, bF, bG, bH, ae int32
	var bI, bJ, bK int32
	_ = aO
	i = 0
	af = m.G1
	if af == 2 {
		goto g
	}
	s = l0
	t = l1
h:
	am = m.G1
	an = m.G1
	if an == 2 {
		goto i
	}
	E = 0
j:
	if base.B2i32(am == 0)|base.B2i32(E == 0) != 0 {
		goto k
	}
	ad = s
l:
	bB = m.G1
	if bB == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 8
	aj = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	al = *(*int32)(unsafe.Add(a, uint32(D)+4))
	s = ak
	t = al
	goto h
n:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = s
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = t
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	m.StepsLeft = d
	return 0
i:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	E = at
	goto j
k:
	au = m.G1
	if au == 2 {
		goto o
	}
	F = i
	b = t
	G = i
	k = i
p:
	aD = m.G1
	if aD == 2 {
		goto q
	}
	u = i
r:
	aK = m.G1
	if aK == 0 {
		goto s
	}
	v = F
	e = G
t:
	aM = m.G1
	if aM == 0 {
		goto u
	}
	w = v
	f = k
v:
	aQ = m.G1
	K = 0
	if base.B2i32(aQ == K)|base.B2i32(u == K) != 0 {
		goto w
	}
	c = w
x:
	bl = m.G1
	if bl == 0 {
		goto y
	}
	V = c
	W = b
z:
	p = V
	B = W
	C = f
c:
	bn = m.G1
	if bn == 0 {
		goto A
	}
	g = p
	h = B
	q = C
a:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(u == 1) != 0 {
		goto B
	}
C:
	bq = m.G1
	if bq == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bA = m.G1
	if bA == 1 {
		goto n
	}
	ad = ac
	goto l
o:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 16
	ay = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	F = aC
	b = az
	G = aA
	k = aB
	goto p
e:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = ab
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(r))) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aa
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	ac = 0
	goto d
q:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	u = aJ
	goto r
s:
	aL = m.G0
	H = aL - 16
	m.G0 = H
	v = base.B2i32(b&1 == 0)
	e = H
	goto t
u:
	if v == 0 {
		goto E
	}
	if b == 0 {
		goto b
	}
	if b&2 != 0 {
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)))
	if aN&31 != 10 {
		goto b
	}
	p = b
	B = b
	C = k
	goto c
E:
	p = b
	B = b
	C = k
	goto c
b:
	aO = 18655984
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = I
	aP = *(*int32)(unsafe.Add(a, uint32(I+8)))
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	w = J
	f = aP
	goto v
w:
	x = 0
	aR = m.G1
	if aR == 2 {
		goto F
	}
	n = b
	y = 3345
	z = x
	A = x
G:
	a0 = m.G1
	a1 = m.G1
	if a1 == 2 {
		goto H
	}
	L = x
I:
	if base.B2i32(a0 == 0)|base.B2i32(L == 0) != 0 {
		goto J
	}
	O = n
K:
	ba = m.G1
	if ba == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bk = m.G1
	if bk == 1 {
		Y = w
		Z = b
		aa = f
		ab = 0
		goto e
	}
	c = P
	goto x
F:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = aW
	y = aX
	z = aY
	A = aZ
	goto G
M:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = N
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = A
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 16
	P = 0
	goto f
H:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	L = a7
	goto I
J:
	N = 0
	m.StepsLeft = d - 1
	a8 = Fn6990(m, n, y, z, A, 10, N)
	a = m.M
	d = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		goto M
	}
	O = a8
	goto K
L:
	P = O
	goto f
y:
	switch c - 2 {
	case 0, 8:
		goto N
	default:
	}
	if c&1 == 0 {
		goto O
	}
P:
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = R
	S = c
	T = R
Q:
	U = T + 8
	*(*int32)(unsafe.Add(a, uint32(U))) = f
	V = S
	W = U
	goto z
N:
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	S = 2
	T = Q
	goto Q
O:
	if c == 0 {
		g = c
		h = b
		q = f
		goto a
	}
	if c&2 != 0 {
		g = c
		h = b
		q = f
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if bm&31 != 10 {
		g = c
		h = b
		q = f
		goto a
	}
	goto P
A:
	m.G0 = e + 16
	ac = p
	goto d
B:
	m.StepsLeft = d - 1
	Fn2392(m, h, 16819297, 16787278, g)
	a = m.M
	d = m.StepsLeft
	X = 1
	bp = m.G1
	if bp == X {
		Y = g
		Z = h
		aa = q
		ab = X
		goto e
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.StepsLeft = d
	return ad
}
func Fn4344(m *base.Module, l0 int32, l1 int32) int32 {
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
	a4 = Fn6941(m, a3)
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
	am = Fn6958(m, a7)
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
	ba = Fn6298(m, E)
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
	V = 2691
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
	bv = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	W = bv
	goto aa
ab:
	m.StepsLeft = b - 1
	bx = Fn2194(m, F, S, T, U, V, W)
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
	bP = Fn7129(m, x)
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
	bV = Fn6978(m, d, 60, aE, I)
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
	bZ = Fn7129(m, d)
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
	b3 = Fn6978(m, d, 45, aG, e)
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
	Fn1830(m, ag, af, 16836136)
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
func Fn4554(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, br, bs, bt, bu, bv, n, bw, bx, by, bz, bA, bB, bC, aP, c int32
	var h, t, o, i, j, bD, bE, bF, bG, bH, bI, bJ, u, bK, D, bL int32
	var aQ, aR, aA, bM, aS, ad, bN, bO, bP, bQ, bR, ae, bS, bT, bU, bV int32
	var e, aT, aU, af, bW, bX, bY, bZ, b0, b1, b2, v, b3, b4, aV, b5 int32
	var E, w, b6, aW, b7, aX, b8, b9, x, ca, aY, cb, aB, aZ, aC, ag int32
	var cc, cd, a0, ce, ah, cf, ai, aD, cg, ch, ci, F, G, cj, ck, cl int32
	var aj, cm, cn, co, cp, a1, a2, a3, cq, cr, aE, cs, ct, cu, H, I int32
	var J, K, cv, cw, cx, cy, cz, cA, ak, cB, cC, cD, a4, cE, a5, cF int32
	var a6, y, p, cG, L, cH, a7, cI, cJ, cK, cL, cM, a8, cN, cO, al int32
	var a9, cP, aF, cQ, cR, cS, cT, cU, cV, cW, cX, ba, cY, cZ, aG, c0 int32
	var bb, c1, c2, aH, c3, c4, c5, c6, c7, c8, bc, c9, da, db, bd, be int32
	var dc, k, dd, de, df, f, z, bf, bg, bh, A, aI, q, l, dg, am int32
	var d, dh, di, dj, B, an, dk, dl, dm, aJ, bi, dn, bj, N, g, ao int32
	var do, ap, aq, aK, dp, bk, dq, dr, ds, dt, du, aL, dv, dw, dx, ar int32
	var aM, as, dy, dz, dA, dB, dC, dD, dE, aN, dF, bl, dG, dH, at, dI int32
	var bm, dJ, dK, bn, bo, dL, dM, dN, dO, dP, dQ, aO, dR, dS, dT, bp int32
	var dU, bq, O, C, P, Q, R, S, T, dV, au, U, av, aw, ax, ay int32
	var az, dW, dX, dY, V, W, X, Y, Z, aa, ab, ac, dZ, d0, d1, d2 int32
	var d3, d4, r, d5, d6, d7 int32
	s = 0
	br = m.G1
	if br == 2 {
		goto l
	}
	aP = l0
	c = l1
	h = s
	t = s
	o = s
	i = s
	j = s
m:
	bD = m.G1
	if bD == 2 {
		goto n
	}
	u = s
o:
	bK = m.G1
	if bK != 0 {
		goto p
	}
	D = base.B2i32(c == 0)
q:
	bL = m.G1
	if bL == 0 {
		goto r
	}
	aA = D
s:
	bM = m.G1
	aS = 0
	if base.B2i32(bM == aS)|base.B2i32(u == aS) != 0 {
		goto t
	}
	a5 = aA
u:
	cF = m.G1
	if cF == 0 {
		goto v
	}
	y = a5
	p = t
w:
	cG = m.G1
	if cG == 0 {
		goto x
	}
	L = o
y:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(u == 1) != 0 {
		goto z
	}
	k = j
A:
	dd = m.G1
	if dd == 0 {
		goto B
	}
	bh = y
	A = h
	aI = p
	q = L
	l = i
C:
	dg = m.G1
	if dg == 0 {
		goto D
	}
	B = bh
	an = aI
E:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(u == 2) != 0 {
		goto F
	}
	aJ = A
G:
	if B == aJ {
		goto H
	}
	bi = an
I:
	dn = m.G1
	if dn != 0 {
		goto J
	}
	bj = bi
K:
	N = B
	g = bj
	ao = an
d:
	do = m.G1
	if do == 0 {
		goto L
	}
	aq = N
	aK = ao
M:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(u == 3) != 0 {
		goto N
	}
	bq = c
O:
	O = aq
	C = bq
	P = g
	Q = aK
	R = q
	S = l
	T = k
c:
	dV = m.G1
	if dV == 0 {
		goto P
	}
	au = O
	U = C
	av = P
	aw = Q
	ax = R
	ay = S
	az = T
e:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(u == 4) != 0 {
		goto Q
	}
R:
	dY = m.G1
	if dY == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 28
	bv = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	bx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	by = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(n)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+24))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aP = bw
	c = bC
	h = by
	t = bx
	o = bz
	i = bA
	j = bB
	goto m
a:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = ac
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = ab
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 28
	m.StepsLeft = b
	return 0
n:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	u = bJ
	goto o
p:
	D = aP
	goto q
r:
	if D != 0 {
		au = D
		U = c
		av = h
		aw = t
		ax = o
		ay = i
		az = j
		goto e
	}
	if c&3 != 0 {
		au = D
		U = c
		av = h
		aw = t
		ax = o
		ay = i
		az = j
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	aR = base.B2i32(aQ&31 != 5)
	if aQ&31 != 5 {
		au = aR
		U = c
		av = h
		aw = t
		ax = o
		ay = i
		az = j
		goto e
	}
	aA = aR
	goto s
t:
	ad = 0
	bN = m.G1
	if bN == 2 {
		goto T
	}
	e = c
	aT = ad
	aU = ad
	af = ad
U:
	bW = m.G1
	if bW == 2 {
		goto V
	}
	v = ad
W:
	b3 = m.G1
	if b3 == 0 {
		goto X
	}
	E = aT
	w = aU
Y:
	b6 = m.G1
	if E != 0 {
		goto Z
	}
	aW = 1
aa:
	if aW != 0 {
		goto ab
	}
	aC = E
	ag = af
ac:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(v == 1) != 0 {
		goto ad
	}
	ah = aC
ae:
	cf = m.G1
	if cf == 0 {
		goto af
	}
	ai = ah
	aD = ag
f:
	cg = m.G1
	if cg == 0 {
		goto ag
	}
	F = ai
	G = aD
ah:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(v == 2) != 0 {
		goto ai
	}
	aj = e
aj:
	cm = m.G1
	if cm == 0 {
		goto ak
	}
al:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(v == 3) != 0 {
		goto am
	}
an:
	cp = m.G1
	if cp == 0 {
		goto ao
	}
	a1 = aj
	a2 = F
	a3 = G
ap:
	cq = m.G1
	if cq == 0 {
		goto aq
	}
	aE = a1
ar:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(v == 4) != 0 {
		goto as
	}
at:
	cu = m.G1
	if cu == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cE = m.G1
	if cE == 1 {
		V = aA
		W = c
		X = h
		Y = t
		Z = o
		aa = i
		ab = j
		ac = 0
		goto a
	}
	a5 = a4
	goto u
T:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 16
	bR = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(ae)))
	bT = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	e = bS
	aT = bV
	aU = bT
	af = bU
	goto U
b:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = K
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = H
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = J
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 16
	a4 = 0
	goto g
V:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	v = b2
	goto W
X:
	b4 = m.G0
	aV = b4 - 16
	m.G0 = aV
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	E = base.B2i32(uint32(b5&532676608) < 12582912)
	w = aV
	goto Y
Z:
	aW = b6
	goto aa
ab:
	b7 = m.G1
	aX = 0
	if base.B2i32(b7 == aX)|base.B2i32(v == aX) != 0 {
		goto av
	}
	x = E
aw:
	ca = m.G1
	if ca == 0 {
		goto ax
	}
	aZ = af
ay:
	aC = x
	ag = aZ
	goto ac
av:
	m.StepsLeft = b - 1
	b8 = Fn2637(m, e)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		H = e
		I = E
		J = af
		K = 0
		goto b
	}
	x = b8
	goto aw
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(x+12)))
	cb = base.B2i32(aY != 1)
	if aY != 1 {
		ai = x
		aD = cb
		goto f
	}
	m.StepsLeft = b - 1
	aB = Fn1916(m, x)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		ai = x
		aD = aB
		goto f
	}
	aZ = aB
	goto ay
ad:
	m.StepsLeft = b - 1
	cd = Fn5969(m, e)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	ce = m.G1
	if ce == a0 {
		H = e
		I = aC
		J = ag
		K = a0
		goto b
	}
	ah = cd
	goto ae
af:
	if ah == 0 {
		a1 = e
		a2 = ah
		a3 = ag
		goto ap
	}
	m.G0 = w + 16
	a4 = e
	goto g
ag:
	ch = *(*int32)(unsafe.Add(a, _consts[42]))
	ci = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	F = ci
	G = ch
	goto ah
ai:
	m.StepsLeft = b - 1
	ck = Fn6014(m, e)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		H = e
		I = F
		J = G
		K = 2
		goto b
	}
	aj = ck
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(w))) = F
	goto al
am:
	m.StepsLeft = b - 1
	Fn2345(m, G, 16960164, w)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		H = aj
		I = F
		J = G
		K = 3
		goto b
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	cr = *(*int32)(unsafe.Add(a, _consts[7]))
	aE = cr
	goto ar
as:
	m.StepsLeft = b - 1
	Fn2345(m, aE, 16852061, 0)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		H = aE
		I = a2
		J = a3
		K = 4
		goto b
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	y = base.B2i32(a6 <= 0)
	p = a6
	goto w
x:
	if y != 0 {
		O = y
		C = c
		P = h
		Q = p
		R = o
		S = i
		T = j
		goto c
	}
	L = c + 16
	goto y
z:
	a7 = 0
	cI = m.G1
	if cI == 2 {
		goto az
	}
	al = c
	a9 = a7
aA:
	cP = m.G1
	if cP != 0 {
		goto aB
	}
	aF = 0
aC:
	cQ = m.G1
	cR = m.G1
	if cR == 2 {
		goto aD
	}
	ba = a7
aE:
	if base.B2i32(cQ == 0)|base.B2i32(ba == 0) != 0 {
		goto aF
	}
	aG = al
aG:
	c0 = m.G1
	if c0 == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	be = 1
	dc = m.G1
	if dc == be {
		V = y
		W = c
		X = h
		Y = p
		Z = L
		aa = i
		ab = j
		ac = be
		goto a
	}
	k = bd
	goto A
aI:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = 0
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = al
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = aF
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 8
	bd = 0
	goto h
az:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 8
	cM = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(a8)))
	cO = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	al = cN
	a9 = cO
	goto aA
aB:
	aF = a9
	goto aC
aD:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 4
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	ba = cX
	goto aE
aF:
	m.StepsLeft = b - 1
	cY = Fn1919(m, al)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aI
	}
	aG = cY
	goto aG
aH:
	if aG < 0 {
		aH = aF
		goto i
	}
	bb = aG & 16777215
	c1 = *(*int32)(unsafe.Add(a, _consts[20]))
	if c1 <= bb {
		aH = 0
		goto i
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(bb<<4)+uint32(_consts[21])))
	aH = c2
i:
	bd = aH
	goto h
B:
	de = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if de&32 != 0 {
		goto aJ
	}
	f = L
aK:
	z = f + p
	if uint32(z) <= uint32(f) {
		O = y
		C = c
		P = f
		Q = p
		R = f
		S = z
		T = k
		goto c
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(z-1))))
	bg = base.B2i32(bf != 47)
	if bf != 47 {
		O = bg
		C = c
		P = f
		Q = p
		R = f
		S = z
		T = k
		goto c
	}
	bh = bg
	A = f
	aI = z
	q = f
	l = z
	goto C
aJ:
	df = *(*int32)(unsafe.Add(a, uint32(L)))
	f = df
	goto aK
D:
	am = aI
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = am - 1
	if uint32(d) <= uint32(A) {
		N = d
		g = A
		ao = am
		goto d
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(am-2))))
	if dh == 47 {
		am = d
		goto aL
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if di == 47 {
		goto aM
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(dj&532676608) < 12582912 {
		goto aN
	}
	B = d
	an = d + 1
	goto E
aM:
	N = d
	g = d
	ao = d
	goto d
aN:
	N = d
	g = d
	ao = d
	goto d
F:
	m.StepsLeft = b - 1
	dl = Fn5463(m, k, A, B, l)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		V = B
		W = c
		X = A
		Y = an
		Z = q
		aa = l
		ab = k
		ac = 2
		goto a
	}
	aJ = dl
	goto G
H:
	bi = B
	goto I
J:
	bj = aJ
	goto K
L:
	ap = g + base.B2i32(g == q)&base.B2i32(uint32(g) < uint32(l))
	if l == ap {
		O = N
		C = c
		P = g
		Q = ap
		R = q
		S = l
		T = k
		goto c
	}
	aq = ap - q
	aK = ap
	goto M
N:
	bk = 0
	dq = m.G1
	if dq == 2 {
		goto aO
	}
	ar = c
	aM = bk
	as = aq
aP:
	dy = m.G1
	if dy == 2 {
		goto aQ
	}
	aN = bk
aR:
	dF = m.G1
	bl = 0
	if base.B2i32(dF == bl)|base.B2i32(aN == bl) != 0 {
		goto aS
	}
	at = as
aT:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(aN == 1) != 0 {
		goto aU
	}
aV:
	dK = m.G1
	if dK == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dU = m.G1
	if dU == 1 {
		V = aq
		W = c
		X = g
		Y = aK
		Z = q
		aa = l
		ab = k
		ac = 3
		goto a
	}
	bq = bp
	goto O
aO:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 12
	du = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(aL)))
	dw = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	ar = dv
	aM = dw
	as = dx
	goto aP
k:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bo
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ar
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = bn
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 12
	bp = 0
	goto j
aQ:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	aN = dE
	goto aR
aS:
	m.StepsLeft = b - 1
	dG = Fn5976(m, ar, aM, as)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		bn = as
		bo = 0
		goto k
	}
	at = dG
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5962(m, at, ar)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dJ = m.G1
	if dJ == bm {
		bn = at
		bo = bm
		goto k
	}
	goto aV
aW:
	bp = at
	goto j
P:
	m.StepsLeft = b
	return C
Q:
	m.StepsLeft = b - 1
	Fn2348(m, U, 5)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		V = au
		W = U
		X = av
		Y = aw
		Z = ax
		aa = ay
		ab = az
		ac = 4
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4566(m *base.Module, l0 int32, l1 int32) {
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
	V = *(*int32)(unsafe.Add(a, _consts[25]))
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
		c = 16863798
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
	aP = *(*int32)(unsafe.Add(a, _consts[75]))
	if uint32(aP) <= uint32(j) {
		f = q
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[76]))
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
	c = 16913416
	d = b
	goto a
F:
	c = 16856317
	d = b
	goto a
E:
	c = 16850792
	d = b
	goto a
D:
	c = 16836156
	d = b
	goto a
C:
	c = 16848193
	d = b
	goto a
B:
	c = 16927971
	d = b
	goto a
A:
	c = 16927972
	d = b
	goto a
z:
	c = 16917665
	d = b
	goto a
y:
	c = 16837394
	d = b
	goto a
x:
	c = 16791306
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
	u = 16784189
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
	bk = Fn7081(m)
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
	bo = Fn2352(m, am, s, t, u, l)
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
	br = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
	bs = *(*int32)(unsafe.Add(a, _consts[78]))
	L = bs
	N = h + 12
	O = br
	goto Z
aa:
	P = 1
	m.StepsLeft = e - 1
	bu = Fn7065(m, O, L, P, N)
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
func Fn4572(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	al = 16810140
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
	cS = Fn3384(m, H)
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
	c1 = Fn2344(m, as, at, aq, ap, J, al, G)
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
	Fn4687(m, o, O, o, L, N)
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
	bk = 17987552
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
	aA = 16798744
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
	dV = Fn3384(m, W)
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
	d4 = Fn2344(m, aH, aI, aF, aE, Y, aA, V)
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
	aM = 16862089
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
	eN = Fn3384(m, aa)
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
	eW = Fn2344(m, aT, aU, aR, aQ, ac, aM, Z)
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
func Fn4616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ax = Fn4221(m, n, 43, 36)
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
	aH = Fn4221(m, u, 43, 36)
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
func Fn4865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var i, P, Q, R, S, T, e, U, V, W, X, Y, Z, aa, b, j int32
	var p, q, B, r, C, ab, ac, ad, ae, af, ag, ah, s, ai, aj, k int32
	var l, n, ak, D, al, am, an, ao, ap, t, aq, ar, as, o, u, v int32
	var at, au, av, aw, ax, ay, az, aA, E, F, aB, aC, G, aD, aE, aF int32
	var aG, aH, aI, aJ, w, aK, aL, aM, H, aN, h, aO, f, x, aP, aQ int32
	var y, I, J, c, z, aR, A, aS, aT, K, aU, L, N, O, aV, aW int32
	var aX, aY, aZ, a0, g, a1, a2, a3 int32
	i = 0
	P = m.G1
	if P == 2 {
		goto d
	}
	b = l0
	j = l1
	p = l2
	q = l3
	B = i
	r = i
	C = i
e:
	ab = m.G1
	if ab == 2 {
		goto f
	}
	s = i
g:
	ai = m.G1
	if ai == 0 {
		goto h
	}
	l = B
	n = C
i:
	ak = m.G1
	D = 0
	if base.B2i32(ak == D)|base.B2i32(s == D) != 0 {
		goto j
	}
	h = r
k:
	aO = m.G1
	if aO == 0 {
		goto l
	}
	z = l
m:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(s == 1) != 0 {
		goto n
	}
	K = h
o:
	aU = m.G1
	if aU == 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 28
	T = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = U
	j = aa
	p = V
	q = W
	B = X
	r = Y
	C = Z
	goto e
b:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = O
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = n
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 28
	m.StepsLeft = d
	return 0
f:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 4
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	s = ah
	goto g
h:
	aj = m.G0
	k = aj - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 2
	l = k + 12
	n = k
	goto i
j:
	al = m.G1
	if al == 2 {
		goto q
	}
	o = b
	u = j
	v = l
r:
	at = m.G1
	au = m.G1
	if au == 2 {
		goto s
	}
	E = 0
t:
	if base.B2i32(at == 0)|base.B2i32(E == 0) != 0 {
		goto u
	}
	G = o
v:
	aD = m.G1
	if aD == 0 {
		H = G
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aN = m.G1
	if aN == 1 {
		L = l
		N = r
		O = 0
		goto b
	}
	h = H
	goto k
q:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 12
	ap = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+4))
	as = *(*int32)(unsafe.Add(a, uint32(t)+8))
	o = aq
	u = ar
	v = as
	goto r
w:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = v
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 12
	H = 0
	goto c
s:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	E = aA
	goto t
u:
	F = 1
	m.StepsLeft = d - 1
	aB = Fn7068(m, o, u, F, v)
	a = m.M
	d = m.StepsLeft
	aC = m.G1
	if aC == F {
		goto w
	}
	G = aB
	goto v
l:
	f = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if h == 0 {
		goto x
	}
	x = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if x == 0 {
		goto y
	}
	if x&3 != 0 {
		goto z
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if aP&8223 != 8195 {
		goto A
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ&31 != 28 {
		c = b
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if y == 0 {
		c = b
		goto a
	}
	if y&3 != 0 {
		c = b
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	if I&31 != 3 {
		c = b
		goto a
	}
	if I&8192 != 0 {
		goto B
	}
	J = b
C:
	c = J
a:
	z = c
	goto m
x:
	c = f
	goto a
y:
	c = f
	goto a
z:
	c = f
	goto a
A:
	c = f
	goto a
B:
	J = f
	goto C
n:
	A = 1
	m.StepsLeft = d - 1
	aS = Fn4795(m, h, b, z, 10, j, p, q, A)
	a = m.M
	d = m.StepsLeft
	aT = m.G1
	if aT == A {
		L = z
		N = h
		O = A
		goto b
	}
	K = aS
	goto o
p:
	m.G0 = n + 16
	m.StepsLeft = d
	return K
}
func Fn5049(m *base.Module, l0 int32) int32 {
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
	if z == 17998272 {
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
	Fn2371(m, d, 17998272)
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
	a6 = *(*int32)(unsafe.Add(a, _consts[79]))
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
	a9 = Fn6292(m, 16857053, 7)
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
	*(*int32)(unsafe.Add(a, _consts[79])) = S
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
	bh = Fn4098(m, C)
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
	bB = *(*int32)(unsafe.Add(a, _consts[24]))
	D = bB
	E = ar ^ w - ar
	goto ad
ae:
	V = 1
	m.StepsLeft = b - 1
	bD = Fn1604(m, D, V, V)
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
	cb = Fn7002(m, H, Z, aa, ab, aA)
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
	Fn2372(m, x, 16857033)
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
func Fn5193(m *base.Module, l0 int32) int32 {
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
	bu = *(*int32)(unsafe.Add(a, _consts[80]))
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
	bw = Fn4428(m, e, C)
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
	bB = Fn4276(m, d, e, 3, D)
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
	bX = *(*int32)(unsafe.Add(a, _consts[65]))
	H = aI
	I = bX
	af = ae
	goto ae
af:
	m.StepsLeft = b - 1
	bZ = Fn2814(m, H, I, 4, 20)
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
	Fn6784(m, f)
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
	cD = Fn6988(m, al, aj, N, aU)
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
	dc = Fn4409(m, db)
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
		B = 18652948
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
	a1 = 18654428
aK:
	B = a1
	goto d
aI:
	B = 18652944
	goto d
aH:
	B = 18652940
	goto d
aJ:
	a1 = 18652876
	goto aK
aD:
	m.StepsLeft = b - 1
	de = Fn6783(m, S, ap, 3956)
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
	Fn2345(m, A, 16806940, y)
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
func Fn5354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var al, aT, aU, aV, aW, aX, x, aY, aZ, a0, a1, v, o, am, e, a2 int32
	var a3, a4, a5, a6, a7, a8, w, a9, y, ba, bb, p, bc, h, bd, be int32
	var bf, bg, an, bh, bi, R, bj, ao, bk, S, bl, bm, ap, q, bn, bo int32
	var aq, bp, bq, ar, as, T, br, bs, U, z, c, bt, V, bu, r, A int32
	var bv, at, bw, bx, f, by, bz, W, X, i, bA, au, av, Y, aw, bB int32
	var Z, bC, aa, ax, bD, bE, B, ab, C, D, bF, bG, bH, bI, bJ, bK int32
	var ac, bL, bM, bN, E, ad, F, bO, bP, bQ, bR, bS, bT, bU, ae, bV int32
	var ay, bW, bX, G, bY, az, bZ, b0, aA, aB, b1, b2, b3, b4, b5, b6 int32
	var af, b7, b8, b9, aC, aD, ca, ag, cb, aE, s, d, t, cc, aF, cd int32
	var u, aG, aH, aI, j, aJ, aK, H, I, aL, aM, aN, g, k, l, n int32
	var ce, J, ah, ai, aj, cf, aO, cg, ch, aP, aQ, aR, aS, ci, cj, ak int32
	var ck, cl, cm, K, L, N, O, P, cn, co, cp, cq, cr, cs, Q, ct int32
	var cu, cv int32
	al = 0
	aT = m.G1
	if aT == 2 {
		goto j
	}
	v = l0
	o = l1
	am = l2
	e = al
k:
	a2 = m.G1
	if a2 == 2 {
		goto l
	}
	w = al
m:
	a9 = m.G1
	if a9 != 0 {
		goto n
	}
	y = base.B2i32(2 <= uint32(v))
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
	z = v
	c = y
q:
	bt = m.G1
	if bt == 0 {
		goto r
	}
	r = z
	A = o
s:
	bv = m.G1
	at = 0
	if base.B2i32(bv == at)|base.B2i32(w == at) != 0 {
		goto t
	}
	f = A
u:
	by = m.G1
	if by == 0 {
		goto v
	}
	B = r
	ab = f
	C = c
	D = e
w:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(w == 1) != 0 {
		goto x
	}
	ag = B
y:
	cb = m.G1
	if cb == 0 {
		goto z
	}
	aE = ag
	s = ab
	d = C
	t = D
A:
	cc = m.G1
	if cc == 0 {
		goto B
	}
	aL = aE
	aM = s
	aN = t
C:
	g = aL
	k = aM
	l = d
	n = aN
a:
	ce = m.G1
	if ce == 0 {
		goto D
	}
	J = g
	ah = k
	ai = l
	aj = n
E:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(w == 2) != 0 {
		goto F
	}
G:
	ch = m.G1
	if ch == 0 {
		goto H
	}
	aP = J
	aQ = ah
	aR = ai
	aS = aj
I:
	ci = m.G1
	if ci == 0 {
		goto J
	}
	ak = aP
K:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(w == 3) != 0 {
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
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 16
	aX = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	v = aY
	o = a1
	am = aZ
	e = a0
	goto k
b:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = P
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = K
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 16
	m.StepsLeft = b
	return 0
l:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	w = a8
	goto m
n:
	y = am
	goto o
p:
	if y != 0 {
		J = v
		ah = o
		ai = y
		aj = e
		goto E
	}
	bb = m.G0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(bb-16)+12)) = p
	bc = *(*int32)(unsafe.Add(a, uint32(p+8)))
	h = bc
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if bd != 0 {
		goto P
	}
Q:
	bf = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg&2147418113 == 1717960705 {
		goto R
	}
	an = h + 28
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	bi = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if uint32(an) < uint32(bh+bi<<2) {
		h = an
		goto O
	}
c:
	ar = p + 68
S:
	as = 2
	T = *(*int32)(unsafe.Add(a, uint32(ar)))
	if T == 0 {
		U = as
		goto f
	}
	br = *(*int32)(unsafe.Add(a, uint32(T)))
	if br&126976 != 8192 {
		U = as
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T+12)))
	U = bs
f:
	z = base.B2i32(v != 1)
	c = U
	goto q
g:
	ar = q - 8
	goto S
d:
	bn = *(*int32)(unsafe.Add(a, uint32(p - -64)))
	if bn == q {
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	aq = 5
	if bo&aq != aq {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(q+4)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+1)))
	if bq&1 == 0 {
		goto g
	}
	goto c
R:
	bm = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ap = *(*int32)(unsafe.Add(a, uint32(bm+4)))
	if ap == 0 {
		goto c
	}
	q = ap
	goto d
T:
	R = *(*int32)(unsafe.Add(a, uint32(h+16)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bj&2 != 0 {
		q = R
		goto d
	}
	ao = R
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(ao-4)))
	S = bk & -4
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bl&2 == 0 {
		ao = S
		goto U
	}
	q = S
	goto d
P:
	be = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if be != 0 {
		goto T
	}
	goto Q
r:
	if z != 0 {
		aE = z
		s = o
		d = c
		t = e
		goto A
	}
	V = 2
	if c == V {
		g = V
		k = o
		l = c
		n = e
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(o)))
	r = V
	A = bu
	goto s
t:
	m.StepsLeft = b - 1
	bw = Fn5298(m, c, A)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		K = r
		L = A
		N = c
		O = e
		P = 0
		goto b
	}
	f = bw
	goto u
v:
	bz = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if bz == 0 {
		aP = r
		aQ = f
		aR = c
		aS = e
		goto I
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if W <= f {
		g = r
		k = f
		l = c
		n = e
		goto a
	}
	if f < 0 {
		goto V
	}
	i = f
W:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bA&32 == 0 {
		goto X
	}
	aw = 2
	bB = *(*int32)(unsafe.Add(a, uint32(c+44)))
	Z = *(*int32)(unsafe.Add(a, uint32(bB+i<<(uint(aw)%32))))
	if Z == -1 {
		g = aw
		k = i
		l = c
		n = Z
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c+48)))
	aa = Z
	ax = bC
Y:
	bD = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bE = *(*int32)(unsafe.Add(a, uint32(i<<2+ax)))
	B = bE - aa
	ab = i
	C = bD
	D = aa
	goto w
V:
	X = f + W
	if X <= 0 {
		g = r
		k = X
		l = c
		n = e
		goto a
	}
	i = X
	goto W
X:
	au = 2
	av = c + 36
	Y = *(*int32)(unsafe.Add(a, uint32(av+i<<(uint(au)%32))))
	if Y == -1 {
		g = au
		k = i
		l = c
		n = Y
		goto a
	}
	aa = Y
	ax = av + W<<2
	goto Y
x:
	bG = m.G1
	if bG == 2 {
		goto Z
	}
	E = C
	ad = D
	F = B
aa:
	bO = m.G1
	if bO == 2 {
		goto ab
	}
	ae = 0
ac:
	bV = m.G1
	ay = 0
	if base.B2i32(bV == ay)|base.B2i32(ae == ay) != 0 {
		goto ad
	}
	G = F
ae:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(ae == 1) != 0 {
		goto af
	}
ag:
	b0 = m.G1
	if b0 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aD = 1
	ca = m.G1
	if ca == aD {
		K = B
		L = ab
		N = C
		O = D
		P = aD
		goto b
	}
	ag = aC
	goto y
Z:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 12
	bK = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(ac)))
	bM = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	E = bL
	ad = bM
	F = bN
	goto aa
i:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aB
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(af))) = E
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aA
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 12
	aC = 0
	goto h
ab:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ae = bU
	goto ac
ad:
	m.StepsLeft = b - 1
	bW = Fn5976(m, E, ad, F)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		aA = F
		aB = 0
		goto i
	}
	G = bW
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5962(m, G, E)
	a = m.M
	b = m.StepsLeft
	az = 1
	bZ = m.G1
	if bZ == az {
		aA = G
		aB = az
		goto i
	}
	goto ag
ah:
	aC = G
	goto h
z:
	m.StepsLeft = b
	return ag
B:
	aF = 2
	if d == aF {
		g = aF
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
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	u = cd
	aG = s
	aH = t
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = u | 4096
	if aI == u {
		H = aG
		I = aH
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = base.B2i32(j == u)
	if j == u {
		goto aj
	}
	aK = j
ak:
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if u != j {
		u = j
		aG = j
		aH = aJ
		goto ai
	}
	H = j
	I = aJ
e:
	aL = d
	aM = H
	aN = I
	goto C
aj:
	aK = aI
	goto ak
D:
	m.StepsLeft = b
	return g
F:
	aO = 1
	m.StepsLeft = b - 1
	Fn6954(m, J, 0, aO)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == aO {
		K = J
		L = ah
		N = ai
		O = aj
		P = 2
		goto b
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cj = *(*int32)(unsafe.Add(a, _consts[5]))
	ak = cj
	goto K
L:
	m.StepsLeft = b - 1
	Fn2345(m, ak, 16887532, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		K = ak
		L = aQ
		N = aR
		O = aS
		P = 3
		goto b
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5402(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, a2, a3, a4, a5, a6, d, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, bh, c, g, ai, z, l, A, W, n, o, p, q, bi, bj, bk int32
	var bl, bm, bn, bo, r, bp, bq, B, br, aj, bs, i, j, bt, ak, al int32
	var bu, bv, bw, bx, by, am, bz, bA, C, an, bB, bC, bD, bE, bF, bG int32
	var bH, ao, bI, bJ, X, bK, ap, bL, bM, aq, bN, bO, bP, bQ, bR, bS int32
	var bT, ar, bU, bV, bW, as, bX, k, bY, D, bZ, b0, at, au, s, t int32
	var u, v, av, w, h, aw, b1, b2, Y, b3, Z, b4, b5, ax, ay, b6 int32
	var b7, aa, az, b8, E, F, b9, ca, cb, cc, cd, ce, ab, cf, cg, ch int32
	var G, ac, H, ci, cj, ck, cl, cm, cn, co, ad, cp, aA, cq, cr, I int32
	var cs, aB, ct, cu, aC, aD, cv, cw, cx, cy, cz, cA, ae, cB, cC, cD int32
	var aE, aF, cE, aG, x, y, cF, cG, cH, af, cI, aH, ag, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, cJ, aS, aT, aU, aV, aW, aX, aY, aZ int32
	var a0, a1, cK, cL, ah, cM, cN, cO, J, K, L, N, O, P, Q, R int32
	var S, T, U, V, cP, cQ, cR, cS, cT, cU, e, cV, cW, cX int32
	f = 0
	a2 = m.G1
	if a2 == 2 {
		goto f
	}
	c = l0
	g = l1
	ai = f
	z = f
	l = f
	A = f
	W = f
	n = f
	o = f
	p = f
	q = f
g:
	bi = m.G1
	if bi == 2 {
		goto h
	}
	r = f
i:
	bp = m.G1
	if bp == 0 {
		goto j
	}
	B = ai
k:
	br = m.G1
	if br == 0 {
		goto l
	}
	i = B
	j = W
m:
	bt = m.G1
	ak = 0
	if base.B2i32(bt == ak)|base.B2i32(r == ak) != 0 {
		goto n
	}
	k = A
o:
	bY = m.G1
	if bY != 0 {
		goto p
	}
	D = base.B2i32(i <= g)
q:
	bZ = m.G1
	if bZ == 0 {
		goto r
	}
	at = i
	au = D
	s = n
	t = o
	u = p
	v = q
s:
	av = g
	w = at
	h = au
	aw = l
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if b1 == 0 {
		goto u
	}
	Y = av
v:
	b3 = m.G1
	if b3 == 0 {
		goto w
	}
	E = Y
	F = aw
x:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(r == 1) != 0 {
		goto y
	}
	aG = E
z:
	x = F
	y = aG
b:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(r == 2) != 0 {
		goto A
	}
	af = y
B:
	cI = m.G1
	if cI == 0 {
		goto C
	}
	aI = w
	aJ = h
D:
	aK = af
	aL = aI
	aM = aJ
	aN = x
	aO = s
	aP = t
	aQ = u
	aR = v
E:
	cJ = m.G1
	if cJ == 0 {
		goto F
	}
	aS = aK
	aT = aL
	aU = aM
	aV = aN
	aW = k
	aX = j
	aY = aO
	aZ = aP
	a0 = aQ
	a1 = aR
G:
	cK = m.G1
	if cK == 0 {
		goto H
	}
	ah = c
I:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(r == 3) != 0 {
		goto J
	}
K:
	cO = m.G1
	if cO == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 44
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
	bf = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+40))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = a7
	g = bh
	ai = a8
	z = a9
	l = ba
	A = bb
	W = bc
	n = bd
	o = be
	p = bf
	q = bg
	goto g
a:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = V
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 4
	cU = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = U
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 44
	m.StepsLeft = b
	return 0
h:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	r = bo
	goto i
j:
	bq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	B = base.B2i32(bq == 0)
	goto k
l:
	if B != 0 {
		aS = g
		aT = B
		aU = z
		aV = l
		aW = A
		aX = W
		aY = n
		aZ = o
		a0 = p
		a1 = q
		goto G
	}
	aj = c + 28
	bs = *(*int32)(unsafe.Add(a, uint32(aj)))
	i = bs
	j = aj
	goto m
n:
	al = 0
	bu = m.G1
	if bu == 2 {
		goto M
	}
	C = i
	an = al
N:
	bB = m.G1
	if bB == 2 {
		goto O
	}
	ao = al
P:
	bI = m.G1
	if bI == 0 {
		goto Q
	}
	X = an
R:
	bK = m.G1
	ap = 0
	if base.B2i32(bK == ap)|base.B2i32(ao == ap) != 0 {
		goto S
	}
	aq = C
T:
	bN = m.G1
	if bN == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bX = m.G1
	if bX == 1 {
		J = c
		K = g
		L = i
		N = z
		O = l
		P = A
		Q = j
		R = n
		S = o
		T = p
		U = q
		V = 0
		goto a
	}
	k = as
	goto o
M:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 8
	by = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(am)))
	bA = *(*int32)(unsafe.Add(a, uint32(am)+4))
	C = bz
	an = bA
	goto N
V:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = 0
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = C
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = X
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 8
	as = 0
	goto c
O:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ao = bH
	goto P
Q:
	bJ = *(*int32)(unsafe.Add(a, _consts[22]))
	X = bJ
	goto R
S:
	m.StepsLeft = b - 1
	bL = Fn1414(m, X, C)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		goto V
	}
	aq = bL
	goto T
U:
	as = aq
	goto c
p:
	D = z
	goto q
r:
	if D != 0 {
		aK = g
		aL = i
		aM = D
		aN = l
		aO = n
		aP = o
		aQ = p
		aR = q
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	at = i - g
	au = g << 2
	s = b0
	t = c + 36
	u = c + 44
	v = c + 48
	goto s
u:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Y = b2 & 32
	goto v
w:
	if Y == 0 {
		goto W
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	ax = *(*int32)(unsafe.Add(a, uint32(h+b5)))
	ay = base.B2i32(ax != -1)
	if ay == 0 {
		x = ay
		y = 2
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(v)))
	aa = ax
	az = b6
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(az+h)))
	E = aa
	F = b8 - aa
	goto x
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(j)))
	aa = Z
	az = t + b7<<2
	goto X
W:
	Z = *(*int32)(unsafe.Add(a, uint32(c+h+36)))
	b4 = base.B2i32(Z != -1)
	if Z != -1 {
		goto Y
	}
	x = b4
	y = 2
	goto b
y:
	ca = m.G1
	if ca == 2 {
		goto Z
	}
	G = s
	ac = E
	H = F
aa:
	ci = m.G1
	if ci == 2 {
		goto ab
	}
	ad = 0
ac:
	cp = m.G1
	aA = 0
	if base.B2i32(cp == aA)|base.B2i32(ad == aA) != 0 {
		goto ad
	}
	I = H
ae:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(ad == 1) != 0 {
		goto af
	}
ag:
	cu = m.G1
	if cu == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aF = 1
	cE = m.G1
	if cE == aF {
		J = c
		K = E
		L = w
		N = h
		O = F
		P = k
		Q = j
		R = s
		S = t
		T = u
		U = v
		V = aF
		goto a
	}
	aG = aE
	goto z
Z:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	cg = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	G = cf
	ac = cg
	H = ch
	goto aa
e:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aD
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = G
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aC
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 12
	aE = 0
	goto d
ab:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	ad = co
	goto ac
ad:
	m.StepsLeft = b - 1
	cq = Fn5976(m, G, ac, H)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		aC = H
		aD = 0
		goto e
	}
	I = cq
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5962(m, I, G)
	a = m.M
	b = m.StepsLeft
	aB = 1
	ct = m.G1
	if ct == aB {
		aC = I
		aD = aB
		goto e
	}
	goto ag
ah:
	aE = I
	goto d
A:
	m.StepsLeft = b - 1
	cG = Fn1428(m, k, y)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		J = c
		K = y
		L = w
		N = h
		O = x
		P = k
		Q = j
		R = s
		S = t
		T = u
		U = v
		V = 2
		goto a
	}
	af = cG
	goto B
C:
	aH = h + 4
	ag = w - 1
	if ag != 0 {
		av = af
		w = ag
		h = aH
		aw = x
		goto t
	}
	aI = ag
	aJ = aH
	goto D
F:
	m.StepsLeft = b
	return k
H:
	cL = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = cL
	goto I
J:
	m.StepsLeft = b - 1
	Fn2345(m, ah, 16887532, 0)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		J = ah
		K = aS
		L = aT
		N = aU
		O = aV
		P = aW
		Q = aX
		R = aY
		S = aZ
		T = a0
		U = a1
		V = 3
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5453(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aV = Fn5456(m, f, i, l)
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
func Fn5527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, am, an, ao, ap, aq, c, ar, as, at, au, av, aw, ax, ay, az int32
	var aA, aB, aC, aD, o, i, w, g, N, O, P, Q, R, S, T, U int32
	var V, aE, aF, aG, aH, aI, aJ, aK, p, aL, W, x, y, z, aM, X int32
	var Y, q, A, B, C, Z, D, E, h, f, F, aN, aa, aO, G, H int32
	var aP, aQ, aR, r, aS, ab, aT, aU, ac, aV, aW, ad, j, k, aX, aY int32
	var s, aZ, ae, a0, a1, af, a2, ag, t, a3, a4, u, a5, a6, a7, ah int32
	var a8, ai, aj, v, a9, ak, al, l, n, ba, I, J, K, L, bb, bc int32
	var bd, be, bf, bg, d, bh, bi, bj int32
	e = 0
	am = m.G1
	if am == 2 {
		goto c
	}
	o = l0
	i = l1
	w = l2
	g = l3
	N = e
	O = e
	P = e
	Q = e
	R = e
	S = e
	T = e
	U = e
	V = e
d:
	aE = m.G1
	if aE == 2 {
		goto e
	}
	p = e
f:
	aL = m.G1
	if aL == 0 {
		goto g
	}
	x = N
	y = P
	z = Q
h:
	aM = m.G1
	if aM == 0 {
		goto i
	}
	X = y
	Y = R
	q = S
	A = T
	B = U
	C = V
j:
	Z = w
	D = x
	E = O
	h = X
	f = z
	F = Y
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = m.G1
	if aN == 0 {
		goto l
	}
	G = Z
	H = F
m:
	aP = m.G1
	if aP == 0 {
		goto n
	}
	r = G
o:
	aS = m.G1
	ab = 0
	if base.B2i32(aS == ab)|base.B2i32(p == ab) != 0 {
		goto p
	}
	ac = r
q:
	aV = m.G1
	if aV != 0 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = aW
s:
	j = ac
	k = ad
t:
	aX = m.G1
	if aX == 0 {
		goto u
	}
	s = E
v:
	aZ = m.G1
	if s != 0 {
		goto w
	}
	ae = 1
x:
	if ae != 0 {
		goto y
	}
	t = k
z:
	a3 = m.G1
	if a3 == 0 {
		goto A
	}
	u = s
B:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(p == 2) != 0 {
		goto C
	}
	ah = u
D:
	a8 = m.G1
	if a8 == 0 {
		goto E
	}
	ak = h
	al = f
F:
	l = ak
	n = al
a:
	ba = m.G1
	if ba == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 52
	aq = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	av = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+32))
	az = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	o = ar
	i = aD
	w = as
	g = at
	N = ax
	O = av
	P = au
	Q = aw
	R = ay
	S = az
	T = aA
	U = aB
	V = aC
	goto d
b:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = L
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = C
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 52
	m.StepsLeft = b
	return 0
e:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	p = aK
	goto f
g:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	x = base.B2i32(uint32(i) <= uint32(W))
	y = 0
	z = W
	goto h
i:
	if x != 0 {
		l = y
		n = z
		goto a
	}
	X = 0
	Y = w + 1
	q = g + 8
	A = g + 12
	B = g + 48
	C = g + 20
	goto j
l:
	aa = F - 1
	if aa == 0 {
		l = h
		n = f
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	G = base.B2i32(aO != 1)
	H = aa
	goto m
n:
	if G != 0 {
		aR = *(*int32)(unsafe.Add(a, uint32(C)))
		r = aR
		goto o
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	j = aQ
	k = 1
	goto t
p:
	m.StepsLeft = b - 1
	aT = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, f, i, g)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		I = r
		J = D
		K = E
		L = 0
		goto b
	}
	ac = aT
	goto q
r:
	ad = D
	goto s
u:
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	s = base.B2i32(k == aY)
	goto v
w:
	ae = aZ
	goto x
y:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(p == 1) != 0 {
		goto H
	}
	ag = k
I:
	t = ag
	goto z
H:
	m.StepsLeft = b - 1
	a1 = Fn5456(m, f, i, g)
	a = m.M
	b = m.StepsLeft
	af = 1
	a2 = m.G1
	if a2 == af {
		I = j
		J = k
		K = s
		L = af
		goto b
	}
	ag = a1
	goto I
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	u = a4
	goto B
C:
	m.StepsLeft = b - 1
	a6 = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, j, 4, g)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		I = j
		J = t
		K = u
		L = 2
		goto b
	}
	ah = a6
	goto D
E:
	if ah == 0 {
		l = h
		n = f
		goto a
	}
	if 55 < uint32(j) {
		l = h
		n = f
		goto a
	}
	ai = base.B2i32(uint32(h) <= uint32(int32(uint32(-2147483601-j)>>3)))
	if ai == 0 {
		goto J
	}
	aj = h<<3 + j - 48
	v = t + f
	a9 = base.B2i32(uint32(v) < uint32(i))
	if uint32(v) < uint32(i) {
		Z = a9
		D = t
		E = ai
		h = aj
		f = v
		F = H
		goto k
	}
	ak = aj
	al = v
	goto F
J:
	m.StepsLeft = b
	return -1
G:
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	m.StepsLeft = b
	return l
}
func Fn5593(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, W, X, Y, Z, aa, q, ab, ac, ad, c, g, D, ae, af, ag int32
	var ah, ai, aj, ak, k, al, e, am, an, E, F, G, h, i, ao, r int32
	var H, ap, I, aq, ar, as, J, at, K, au, l, av, aw, ax, ay, az int32
	var aA, s, aB, aC, aD, L, N, n, aE, aF, aG, aH, aI, aJ, aK, t int32
	var aL, u, aM, O, v, w, aN, P, Q, aO, aP, f, aQ, aR, aS, R int32
	var aT, S, aU, T, U, aV, aW, aX, aY, aZ, a0, x, a1, a2, a3, V int32
	var a4, a5, j, o, p, a6, a7, a8, y, z, A, B, a9, ba, bb, bc int32
	var bd, be, C, bf, bg, bh int32
	d = 0
	W = m.G1
	if W == 2 {
		goto e
	}
	c = l0
	g = d
	D = d
f:
	ae = m.G1
	if ae == 2 {
		goto g
	}
	k = d
h:
	al = m.G1
	if al != 0 {
		goto i
	}
	e = base.B2i32(c == 0)
j:
	am = m.G1
	if am == 0 {
		goto k
	}
	G = d
	h = g
	i = e
l:
	ao = m.G1
	if ao == 0 {
		goto m
	}
n:
	ap = m.G1
	I = 0
	if base.B2i32(ap == I)|base.B2i32(k == I) != 0 {
		goto o
	}
p:
	ar = m.G1
	if ar == 0 {
		goto q
	}
r:
	as = m.G1
	if as == 0 {
		goto s
	}
	l = c
t:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(k == 1) != 0 {
		goto u
	}
v:
	a5 = m.G1
	if a5 == 0 {
		goto w
	}
	j = l
	o = h
	p = i
a:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(k == 2) != 0 {
		goto x
	}
y:
	a8 = m.G1
	if a8 == 0 {
		goto z
	}
	m.StepsLeft = b
	return
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 12
	aa = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	ac = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(q)+8))
	c = ab
	g = ad
	D = ac
	goto f
b:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = B
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(C))) = y
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = z
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 12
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
	k = ak
	goto h
i:
	e = D
	goto j
k:
	if e != 0 {
		j = c
		o = g
		p = e
		goto a
	}
	if c&3 != 0 {
		j = c
		o = g
		p = e
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&31 != 12 {
		j = c
		o = g
		p = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+16)))
	F = E & -2
	G = F
	h = E
	i = F
	goto l
m:
	r = G
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == 18003900 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if H != 0 {
		r = H
		goto A
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn2371(m, i, 18003900)
	a = m.M
	b = m.StepsLeft
	aq = m.G1
	if aq == 1 {
		y = c
		z = h
		A = i
		B = 0
		goto b
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	J = c + 20
	if h&1 != 0 {
		goto B
	}
	at = *(*int32)(unsafe.Add(a, uint32(J)))
	K = at
C:
	au = *(*int32)(unsafe.Add(a, uint32(K)))
	l = au
	goto t
B:
	K = J
	goto C
u:
	aw = m.G1
	if aw == 2 {
		goto D
	}
	L = d
	N = d
	n = l
E:
	aE = m.G1
	if aE == 2 {
		goto F
	}
	t = d
G:
	aL = m.G1
	if aL == 0 {
		goto H
	}
	v = L
	w = N
I:
	aN = m.G1
	P = 0
	if base.B2i32(aN == P)|base.B2i32(t == P) != 0 {
		goto J
	}
	f = v
K:
	aQ = m.G1
	if aQ == 0 {
		goto L
	}
M:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(t == 1) != 0 {
		goto N
	}
	S = w
O:
	aU = m.G1
	if aU == 0 {
		goto P
	}
c:
	V = 1
	a4 = m.G1
	if a4 == V {
		y = l
		z = h
		A = i
		B = V
		goto b
	}
	goto v
D:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 12
	aA = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	aC = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	L = aD
	N = aC
	n = aB
	goto E
d:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = U
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = w
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 12
	goto c
F:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	t = aK
	goto G
H:
	u = n + 256
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	O = aM | 32
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(O)
	v = u
	w = O
	goto I
J:
	Q = 1
	m.StepsLeft = b - 1
	aO = Fn2827(m, Q, 16)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == Q {
		T = v
		U = 0
		goto d
	}
	f = aO
	goto K
L:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 42949672960
	goto M
N:
	m.StepsLeft = b - 1
	aS = Fn2827(m, 10, 4)
	a = m.M
	b = m.StepsLeft
	R = 1
	aT = m.G1
	if aT == R {
		T = f
		U = R
		goto d
	}
	S = aS
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(n+276))) = f
	goto c
w:
	m.StepsLeft = b
	return
x:
	m.StepsLeft = b - 1
	Fn2372(m, j, 16818208)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		y = j
		z = o
		A = p
		B = 2
		goto b
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2345(m, Z, 16936162, bn)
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
	c7 = Fn2811(m, aa, bp, 32794, 1610612736, bp, 16)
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
	Fn2821(m)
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
	dc = Fn2944(m, C)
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
	dM = Fn1633(m, ad, -1, aM, bB, ae, 7)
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
	Fn2393(m, ad)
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
	ek = Fn4262(m, af, aO)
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
	eO = *(*int32)(unsafe.Add(a, _consts[66]))
	aR = eO
	goto a6
a7:
	m.StepsLeft = b - 1
	eQ = Fn5224(m, aR, ah, aQ)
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
	Fn2967(m, e5)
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
	fr = Fn1633(m, am, -1, a0, b1, an, 7)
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
	Fn2393(m, am)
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
	fK = Fn5256(m, a2, 3)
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
func Fn5687(m *base.Module, l0 int32) int32 {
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
	aW = Fn6941(m, aV)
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
	ac = Fn6958(m, aZ)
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
	a2 = Fn6298(m, A)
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
	S = 3423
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
	bn = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	T = bn
	goto af
ag:
	m.StepsLeft = b - 1
	bp = Fn2194(m, D, P, Q, R, S, T)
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
	Fn5918(m, c)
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
	Fn5658(m, c, 3426, c)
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
	if H == 18004156 {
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
	Fn2371(m, s, 18004156)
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
	Fn5861(m, I)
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
	Fn2455(m, c)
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
	Fn2372(m, c, 16793575)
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
func Fn5699(m *base.Module, l0 int32) int32 {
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
	aW = Fn6941(m, aV)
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
	ac = Fn6958(m, aZ)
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
	a2 = Fn6298(m, A)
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
	S = 3423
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
	bn = Fn2496(m)
	a = m.M
	b = m.StepsLeft
	T = bn
	goto af
ag:
	m.StepsLeft = b - 1
	bp = Fn2194(m, D, P, Q, R, S, T)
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
	Fn5918(m, c)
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
	Fn5658(m, c, 3433, c)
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
	if H == 18004156 {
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
	Fn2371(m, s, 18004156)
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
	Fn5861(m, I)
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
	Fn2455(m, c)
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
	Fn2372(m, c, 16793575)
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
func Fn5720(m *base.Module, l0 int32, l1 int32) int32 {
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
	if C == 18004156 {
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
	Fn2371(m, B, 18004156)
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
	D = base.B2i32(a5 == 18004220)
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
		x = 18652948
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
	ai = 18654428
af:
	x = ai
	goto c
ad:
	x = 18652944
	goto c
ac:
	x = 18652940
	goto c
ae:
	ai = 18652876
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
	bz = Fn5880(m, d)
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
	bD = Fn5926(m, j)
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
	bS = Fn5854(m, h, e)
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
	Fn2819(m, f, e)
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
	b0 = Fn5856(m, h, G)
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
	Fn2372(m, f, 16793575)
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
func Fn5932(m *base.Module, l0 int32, l1 int32) {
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
	aR = Fn1919(m, b)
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
	aU = *(*int32)(unsafe.Add(a, _consts[20]))
	if aU <= U {
		w = 0
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(U<<4)+uint32(_consts[21])))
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
	a2 = Fn1919(m, c)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[20]))
	if a5 <= ad {
		A = 0
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ad<<4)+uint32(_consts[21])))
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
func Fn5986(m *base.Module, l0 int32, l1 int32) int32 {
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
	a7 = Fn1919(m, i)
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
	ba = *(*int32)(unsafe.Add(a, _consts[20]))
	if ba <= ao {
		J = 0
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ao<<4)+uint32(_consts[21])))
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
	bl = Fn5985(m, i, c, P, h, 1048576)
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
	bt = Fn1963(m, o, e)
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
	bB = Fn5985(m, i, l, t, h, 2097152)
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
func Fn6010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aT = Fn5976(m, d, p, q)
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
	aZ = Fn1919(m, d)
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
	Fn5918(m, e)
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
	bm = Fn1941(m, s)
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
	Fn1947(m, e, s)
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
	Fn2455(m, e)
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
	bN = Fn1919(m, d)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[20]))
	if bQ <= as {
		y = 0
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(as<<4)+uint32(_consts[21])))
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
func Fn6312(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, am, an, ao, ap, aq, w, ar, as, at, au, d, P, Q, R, av int32
	var aw, ax, ay, az, aA, aB, h, aC, aD, S, T, c, x, f, aE, y int32
	var aF, U, aG, z, F, G, aH, V, W, aI, aJ, aK, aL, aM, aN, aO int32
	var g, aP, aQ, aR, aS, aT, aU, aV, X, aW, Y, aX, aY, aZ, Z, a0 int32
	var a1, aa, ab, a2, a3, a4, a5, a6, a7, ac, a8, a9, ba, bb, bc, ad int32
	var bd, i, be, ae, j, e, bf, bg, af, bh, ag, bi, s, bj, bk, bl int32
	var k, bm, A, bn, B, ah, H, I, bo, bp, bq, J, l, br, ai, aj int32
	var ak, t, n, u, bs, al, C, K, bt, bu, D, bv, bw, bx, L, N int32
	var O, by, bz, bA, o, p, q, r, bB, bC, bD, bE, bF, bG, E, bH int32
	var bI, bJ int32
	v = 0
	am = m.G1
	if am == 2 {
		goto g
	}
	d = l0
	P = v
	Q = v
	R = v
h:
	av = m.G1
	if av == 2 {
		goto i
	}
	h = v
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	c = P
	x = Q
	f = R
l:
	aE = m.G1
	if aE == 0 {
		goto m
	}
	y = x
n:
	aF = m.G1
	if aF == 0 {
		goto o
	}
	G = y
p:
	aH = m.G1
	V = 0
	if base.B2i32(aH == V)|base.B2i32(h == V) != 0 {
		goto q
	}
	i = G
r:
	be = m.G1
	if be == 0 {
		goto s
	}
	ae = c
t:
	j = ae
	e = i
u:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 1) != 0 {
		goto v
	}
	ag = d
w:
	bi = m.G1
	if bi == 0 {
		goto x
	}
	s = ag
y:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(h == 2) != 0 {
		goto z
	}
	k = j
A:
	bm = m.G1
	if bm == 0 {
		goto B
	}
	A = s
C:
	bn = m.G1
	if bn == 0 {
		goto D
	}
	H = A
	I = k
E:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
G:
	bq = m.G1
	if bq == 0 {
		goto H
	}
	J = H
	l = I
I:
	br = m.G1
	if br == 0 {
		goto J
	}
	ak = J
K:
	t = ak
	n = l
	u = e
b:
	bs = m.G1
	if bs == 0 {
		goto L
	}
	al = t
	C = n
	K = u
M:
	bt = m.G1
	if bt == 0 {
		goto N
	}
	D = al
O:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(h == 4) != 0 {
		goto P
	}
Q:
	bx = m.G1
	if bx == 0 {
		goto R
	}
	L = D
	N = C
	O = K
c:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
T:
	bA = m.G1
	if bA == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 16
	aq = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	as = *(*int32)(unsafe.Add(a, uint32(w)+12))
	at = *(*int32)(unsafe.Add(a, uint32(w)+4))
	au = *(*int32)(unsafe.Add(a, uint32(w)+8))
	d = ar
	P = at
	Q = au
	R = as
	goto h
a:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = r
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(E))) = o
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = f
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 16
	m.StepsLeft = b
	return 0
i:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	h = aB
	goto j
k:
	aD = m.G0
	S = aD - 16
	m.G0 = S
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	c = T
	x = base.B2i32(T&255 == 14)
	f = S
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
		F = y
		goto d
	}
	U = c & 3
	if U != 0 {
		F = U
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	z = aG&31 - 5
	switch z {
	case 0:
		j = c
		e = z
		goto u
	default:
		F = z
	case 15:
		t = d
		n = c
		u = z
		goto b
	}
d:
	G = F
	goto p
q:
	W = 0
	aI = m.G1
	if aI == 2 {
		goto V
	}
	g = c
W:
	aP = m.G1
	if aP == 2 {
		goto X
	}
	X = W
Y:
	aW = m.G1
	if aW != 0 {
		goto Z
	}
	Y = base.B2i32(g == 0)
aa:
	aX = m.G1
	if aX == 0 {
		goto ab
	}
ac:
	aZ = m.G1
	Z = 0
	if base.B2i32(aZ == Z)|base.B2i32(X == Z) != 0 {
		goto ad
	}
	aa = g
ae:
	ab = aa
af:
	a2 = m.G1
	if a2 == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bd = m.G1
	if bd == 1 {
		o = d
		p = c
		q = G
		r = 0
		goto a
	}
	i = ad
	goto r
V:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	g = aO
	goto W
ah:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	ac = 4
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + ac
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = g
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + ac
	ad = 0
	goto e
X:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	X = aV
	goto Y
Z:
	Y = W
	goto aa
ab:
	if Y != 0 {
		goto f
	}
	if g&3 != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if aY&31 == 5 {
		ab = g
		goto af
	}
f:
	goto ac
ad:
	m.StepsLeft = b - 1
	a0 = Fn4449(m, g, 5, 16845851, 3377)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto ah
	}
	aa = a0
	goto ae
ag:
	ad = ab
	goto e
s:
	if i == 2 {
		al = d
		C = c
		K = i
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	ae = i
	goto t
v:
	m.StepsLeft = b - 1
	bg = Fn6284(m, j, 0)
	a = m.M
	b = m.StepsLeft
	af = 1
	bh = m.G1
	if bh == af {
		o = d
		p = j
		q = e
		r = af
		goto a
	}
	ag = bg
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	s = f + 8 | 1
	goto y
z:
	m.StepsLeft = b - 1
	bk = Fn5866(m, 18620560, s)
	a = m.M
	b = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		o = s
		p = j
		q = e
		r = 2
		goto a
	}
	k = bk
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
		J = A
		l = k
		goto I
	}
	B = *(*int32)(unsafe.Add(a, uint32(k&-2)))
	ah = base.B2i32(B&255 == 14)
	if B&255 == 14 {
		t = ah
		n = B
		u = e
		goto b
	}
	H = ah
	I = B
	goto E
F:
	m.StepsLeft = b - 1
	Fn2365(m, 16833444, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		o = H
		p = I
		q = e
		r = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	if l&2 != 0 {
		L = J
		N = l
		O = e
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	aj = base.B2i32(ai&31 != 20)
	if ai&31 != 20 {
		L = aj
		N = l
		O = e
		goto c
	}
	ak = aj
	goto K
L:
	m.G0 = f + 16
	m.StepsLeft = b
	return n
N:
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	bu = *(*int32)(unsafe.Add(a, _consts[5]))
	D = bu
	goto O
P:
	m.StepsLeft = b - 1
	Fn2345(m, D, 16845794, f)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		o = D
		p = C
		q = K
		r = 4
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	Fn2365(m, 16833444, 0)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		o = L
		p = N
		q = O
		r = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6412(m *base.Module, l0 int32, l1 int32) int32 {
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
	if w == 18008256 {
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
	Fn2371(m, f, 18008256)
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
	aY = *(*int32)(unsafe.Add(a, _consts[26]))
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
	bk = *(*int32)(unsafe.Add(a, _consts[24]))
	z = bk
	A = al ^ o - al
	goto Q
R:
	P = 1
	m.StepsLeft = b - 1
	bm = Fn1604(m, z, P, P)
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
	Fn2372(m, g, 16851752)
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
	Fn2345(m, U, 16876178, l)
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
func Fn6653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, a3, a4, a5, a6, a7, k, a8, a9, ba, bb, bc, bd, f, g, p int32
	var P, al, am, be, bf, bg, bh, bi, bj, bk, l, bl, bm, an, B, h int32
	var bn, C, ao, D, q, d, bo, ap, Q, bp, aq, R, bq, br, bs, bt int32
	var bu, S, bv, bw, bx, r, ar, as, by, bz, bA, bB, bC, bD, bE, at int32
	var bF, au, bG, E, F, bH, av, T, bI, bJ, i, bK, U, aw, bL, ax int32
	var ay, bM, bN, bO, bP, bQ, bR, V, bS, bT, bU, az, bV, G, bW, W int32
	var bX, H, s, X, Y, I, aA, t, J, n, bY, u, bZ, Z, b0, b1 int32
	var v, b2, aB, b3, b4, b5, b6, b7, b8, b9, e, ca, cb, cc, cd, ce int32
	var cf, cg, aC, ch, aD, ci, cj, ck, aE, cl, cm, aF, aG, cn, co, cp int32
	var cq, cr, cs, aH, ct, cu, cv, cw, cx, aI, cy, c, cz, aJ, cA, cB int32
	var aK, aa, aL, cC, K, aM, cD, cE, aN, ab, aO, cF, ac, aP, aQ, ad int32
	var ae, L, cG, af, ag, ah, cH, aR, cI, cJ, cK, cL, cM, cN, cO, aS int32
	var cP, cQ, cR, cS, cT, cU, cV, aT, cW, cX, ai, cY, aU, aV, cZ, c0 int32
	var c1, c2, c3, c4, c5, aW, c6, c7, c8, c9, da, db, dc, j, aX, aY int32
	var dd, de, aZ, w, N, df, a0, aj, dg, a1, a2, ak, dh, di, dj, x int32
	var y, z, A, dk, dl, dm, dn, do, dp, o, dq, dr, ds int32
	O = 0
	a3 = m.G1
	if a3 == 2 {
		goto m
	}
	f = l0
	g = l1
	p = l2
	P = l3
	al = O
	am = O
n:
	be = m.G1
	if be == 2 {
		goto o
	}
	l = O
p:
	bl = m.G1
	if bl == 0 {
		goto q
	}
	B = al
	h = am
r:
	bn = m.G1
	if bn == 0 {
		goto s
	}
	D = f
	q = g
	d = B
t:
	bo = m.G1
	if bo == 0 {
		goto u
	}
	Q = D
v:
	bp = m.G1
	aq = 0
	if base.B2i32(bp == aq)|base.B2i32(l == aq) != 0 {
		goto w
	}
	G = Q
x:
	bW = m.G1
	if bW == 0 {
		goto y
	}
	W = G
c:
	bX = m.G1
	if bX == 0 {
		goto z
	}
	t = W
	J = q
	n = d
d:
	bY = m.G1
	if bY == 0 {
		goto A
	}
	u = J
B:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(l == 1) != 0 {
		goto C
	}
	v = t
D:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(l == 2) != 0 {
		goto E
	}
	c = u
F:
	cz = m.G1
	if cz != 0 {
		goto G
	}
	if c == 2 {
		j = v
		aX = c
		aY = n
		goto H
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ&8192 != 0 {
		goto I
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aK = cA
	aa = cB
J:
	aL = 2
	if aa == 0 {
		K = aL
		goto e
	}
	if aa <= 0 {
		K = aL
		goto e
	}
	cC = *(*int32)(unsafe.Add(a, uint32(aK+0)))
	K = cC
e:
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM&8192 != 0 {
		goto K
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c+20)))
	cE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aN = cD
	ab = cE
L:
	aO = 2
	if ab == 0 {
		ac = aO
		goto f
	}
	if ab <= 1 {
		ac = aO
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, uint32(aN+4)))
	ac = cF
f:
	aP = K
	aQ = ac
M:
	ad = aP
	ae = n
	L = aQ
g:
	cG = m.G1
	if cG == 0 {
		goto N
	}
	af = ad
	ag = L
	ah = ae
O:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(l == 3) != 0 {
		goto P
	}
Q:
	dc = m.G1
	if dc == 0 {
		goto R
	}
	j = af
	aX = ag
	aY = ah
H:
	dd = m.G1
	if dd == 0 {
		goto S
	}
	ak = aX
T:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(l == 4) != 0 {
		goto U
	}
V:
	dj = m.G1
	if dj == 0 {
		goto W
	}
	m.StepsLeft = b
	return
m:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 24
	a7 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	f = a8
	g = bd
	p = a9
	P = ba
	al = bb
	am = bc
	goto n
a:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = A
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = h
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 24
	m.StepsLeft = b
	return
o:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	l = bk
	goto p
q:
	bm = m.G0
	an = bm - 32
	m.G0 = an
	B = base.B2i32(g&1 == 0)
	h = an
	goto r
s:
	if B != 0 {
		t = f
		J = g
		n = B
		goto d
	}
	C = g >> 1
	if C == 0 {
		af = f
		ag = g
		ah = C
		goto O
	}
	if f&1 == 0 {
		t = f
		J = g
		n = C
		goto d
	}
	ao = f >> 1
	D = base.B2i32(ao != -1073741824)
	q = ao
	d = C
	goto t
u:
	if D != 0 {
		W = D
		goto c
	}
	ap = base.B2i32(d != -1)
	if d != -1 {
		W = ap
		goto c
	}
	Q = ap
	goto v
w:
	R = 0
	bq = m.G1
	if bq == 2 {
		goto X
	}
	r = 1073741824
	ar = R
	as = R
Y:
	by = m.G1
	if by == 2 {
		goto Z
	}
	at = R
aa:
	bF = m.G1
	if bF == 0 {
		goto ab
	}
	E = ar
	F = as
ac:
	bH = m.G1
	av = 0
	if base.B2i32(bH == av)|base.B2i32(at == av) != 0 {
		goto ad
	}
	i = E
ae:
	bK = m.G1
	if bK == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bV = m.G1
	if bV == 1 {
		x = Q
		y = q
		z = d
		A = 0
		goto a
	}
	G = az
	goto x
X:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 12
	bu = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(S)))
	bw = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(S)+8))
	r = bv
	ar = bw
	as = bx
	goto Y
ag:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(V))) = r
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = F
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 12
	az = 0
	goto h
Z:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	at = bE
	goto aa
ab:
	au = r >> 31
	bG = *(*int32)(unsafe.Add(a, _consts[24]))
	E = bG
	F = au ^ r - au
	goto ac
ad:
	T = 1
	m.StepsLeft = b - 1
	bI = Fn1604(m, E, T, T)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == T {
		goto ag
	}
	i = bI
	goto ae
af:
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if U&16384 != 0 {
		goto ah
	}
	bL = *(*int32)(unsafe.Add(a, uint32(i+16)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = F
	ax = U
	ay = 1
ai:
	*(*int32)(unsafe.Add(a, uint32(i+12))) = ay
	if r < 0 {
		goto aj
	}
ak:
	az = i
	goto h
ah:
	aw = U&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	ax = aw
	ay = F
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(i))) = ax & -8193
	goto ak
y:
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	ad = G
	ae = d
	L = 1
	goto g
z:
	H = base.I32_div_s(q, d)
	s = q - d*H
	if 0 < d {
		goto al
	}
	if s <= 0 {
		X = H
		Y = s
		goto i
	}
am:
	X = H - 1
	Y = s + d
i:
	I = 1
	*(*int32)(unsafe.Add(a, uint32(p))) = X<<(uint(I)%32) | I
	aA = Y << (uint(I) % 32)
	ad = aA
	ae = d
	L = aA | I
	goto g
al:
	if s < 0 {
		goto am
	}
	X = H
	Y = s
	goto i
A:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = J
	u = h + 16
	goto B
C:
	Z = 1
	m.StepsLeft = b - 1
	b0 = Fn6978(m, t, 3713, Z, u)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == Z {
		x = t
		y = u
		z = n
		A = Z
		goto a
	}
	v = b0
	goto D
E:
	aB = 0
	b3 = m.G1
	if b3 == 2 {
		goto an
	}
	e = v
ao:
	ca = m.G1
	if ca == 2 {
		goto ap
	}
	aC = aB
aq:
	ch = m.G1
	if ch != 0 {
		goto ar
	}
	aD = base.B2i32(e == 0)
as:
	ci = m.G1
	if ci == 0 {
		goto at
	}
au:
	ck = m.G1
	aE = 0
	if base.B2i32(ck == aE)|base.B2i32(aC == aE) != 0 {
		goto av
	}
	aF = e
aw:
	aG = aF
ax:
	cn = m.G1
	if cn == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cy = m.G1
	if cy == 1 {
		x = v
		y = u
		z = n
		A = 2
		goto a
	}
	c = aI
	goto F
an:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	e = b9
	goto ao
az:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	aH = 4
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + aH
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = e
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + aH
	aI = 0
	goto j
ap:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aC = cg
	goto aq
ar:
	aD = aB
	goto as
at:
	if aD != 0 {
		goto k
	}
	if e&3 != 0 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if cj&31 == 7 {
		aG = e
		goto ax
	}
k:
	goto au
av:
	m.StepsLeft = b - 1
	cl = Fn4449(m, e, 7, 16780924, 3361)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		goto az
	}
	aF = cl
	goto aw
ay:
	aI = aG
	goto j
G:
	aP = v
	aQ = c
	goto M
I:
	aK = c + 12
	aa = int32(uint32(aJ)>>15) & 127
	goto J
K:
	aN = c + 12
	ab = int32(uint32(aM)>>15) & 127
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(P))) = L
	m.G0 = h + 32
	m.StepsLeft = b
	return
P:
	aR = 0
	cI = m.G1
	if cI == 2 {
		goto aA
	}
	aS = aR
aB:
	cP = m.G1
	if cP == 2 {
		goto aC
	}
	aT = aR
aD:
	cW = m.G1
	if cW == 0 {
		goto aE
	}
	ai = aS
aF:
	cY = m.G1
	aU = 0
	if base.B2i32(cY == aU)|base.B2i32(aT == aU) != 0 {
		goto aG
	}
aH:
	c0 = m.G1
	if c0 == 0 {
		goto aI
	}
aJ:
	db = m.G1
	if db == 1 {
		x = af
		y = ag
		z = ah
		A = 3
		goto a
	}
	goto Q
aA:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aS = cO
	goto aB
aK:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = aV
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aW = 4
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + aW
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ai
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + aW
	goto aJ
aC:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	aT = cV
	goto aD
aE:
	cX = *(*int32)(unsafe.Add(a, _consts[81]))
	ai = cX
	goto aF
aG:
	aV = 0
	m.StepsLeft = b - 1
	Fn2345(m, ai, 16921984, aV)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aK
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	de = *(*int32)(unsafe.Add(a, _consts[5]))
	if j == 0 {
		goto l
	}
	if j&3 != 0 {
		goto l
	}
	w = j + 4
b:
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if N == 0 {
		goto aL
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	if df&8220 != 0 {
		goto aM
	}
	a1 = N
aN:
	a2 = a1
aO:
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	ak = de
	goto T
l:
	switch j {
	case 0:
		w = 18652948
		goto b
	default:
	case 2:
		goto aP
	case 6:
		goto aQ
	}
	if j&1 != 0 {
		goto aR
	}
	aZ = 18654428
aS:
	w = aZ
	goto b
aQ:
	w = 18652944
	goto b
aP:
	w = 18652940
	goto b
aR:
	aZ = 18652876
	goto aS
aL:
	a2 = 0
	goto aO
aM:
	a0 = N
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(a0+20)))
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(aj))))
	if dg&8220 != 0 {
		a0 = aj
		goto aT
	}
	a1 = aj
	goto aN
U:
	m.StepsLeft = b - 1
	Fn2345(m, ak, 16958524, h)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		x = j
		y = ak
		z = aY
		A = 4
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6785(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, p, q, r, s, t, e, u, v, w, c, j, k, x, y, z int32
	var A, B, C, D, l, E, F, f, g, h, G, n, H, I, o, J int32
	var K, L, N, O, P, Q, i, R, S, T int32
	d = 0
	p = m.G1
	if p == 2 {
		goto a
	}
	c = l0
	j = d
	k = d
b:
	x = m.G1
	if x == 2 {
		goto c
	}
	l = d
d:
	E = m.G1
	if E == 0 {
		goto e
	}
	g = j
	h = k
f:
	G = m.G1
	n = 0
	if base.B2i32(G == n)|base.B2i32(l == n) != 0 {
		goto g
	}
	o = c
h:
	J = m.G1
	if J == 0 {
		goto i
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G2
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = s - 12
	t = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	c = u
	j = w
	k = v
	goto b
j:
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
	N = m.G2
	O = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(N))) = P + 4
	Q = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = g
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T + 12
	m.StepsLeft = b
	return 0
c:
	y = m.G2
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y))) = A - 4
	B = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	l = D
	goto d
e:
	F = m.G0
	f = F - 16
	m.G0 = f
	g = f + 15
	h = f
	goto f
g:
	m.StepsLeft = b - 1
	H = Fn6783(m, c, g, 3957)
	a = m.M
	b = m.StepsLeft
	I = m.G1
	if I == 1 {
		goto j
	}
	o = H
	goto h
i:
	m.G0 = h + 16
	m.StepsLeft = b
	return o
}
func Fn6962(m *base.Module, l0 int32, l1 int32) int32 {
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
	al = *(*int32)(unsafe.Add(a, _consts[9]))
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
	C = 18654428
F:
	d = C
	goto a
G:
	d = 18652944
	goto a
H:
	d = 18652940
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
		j = 18652948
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
	A = 18654428
M:
	j = A
d:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if ag == 2 {
		goto c
	}
	switch c {
	case 0:
		d = 18652948
		goto a
	default:
		goto D
	case 2:
		goto H
	case 6:
		goto G
	}
K:
	j = 18652944
	goto d
J:
	j = 18652940
	goto d
L:
	A = 18652876
	goto M
E:
	C = 18652876
	goto F
f:
	switch g {
	case 0:
		e = 18652948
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
	H = 18654428
Q:
	e = H
	goto b
O:
	e = 18652944
	goto b
N:
	e = 18652940
	goto b
P:
	H = 18652876
	goto Q
o:
	J = 0
	m.StepsLeft = b - 1
	Fn2345(m, k, 16836372, J)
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
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	s = aq
	goto t
u:
	m.StepsLeft = b - 1
	Fn2345(m, s, 16863096, 0)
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
func Fn7139(m *base.Module) {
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
	Fn7452(m, q, p, N)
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
	aH = Fn6366(m, z, 0)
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
func Fn7244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cA = *(*int32)(unsafe.Add(a, _consts[82]))
	P = cA
	goto ak
al:
	m.StepsLeft = b - 1
	cC = Fn2815(m, P, 8, 40)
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
	da = *(*int32)(unsafe.Add(a, _consts[82]))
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
	dd = Fn2815(m, V, 8, U)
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
	Fn2819(m, o, B)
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
	dl = Fn3098(m, o, n)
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
	dR = Fn4447(m, Z, 8, 16843072, 3409)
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
	eq = *(*int32)(unsafe.Add(a, _consts[82]))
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
	et = Fn2815(m, af, 8, ae)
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
	Fn2819(m, q, C)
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
	eB = Fn3098(m, q, p)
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
	e5 = Fn4447(m, ai, 8, 16843072, 3409)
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
	fF = *(*int32)(unsafe.Add(a, _consts[82]))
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
	fJ = Fn2815(m, I, 8, am)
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
	fO = Fn3098(m, k, j)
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
	Fn3086(m, G, 1943, ao)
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
	Fn2348(m, K, 8)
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
func Fn7292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn6950(m, u, ac)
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
func Fn7462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	s = 18014448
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
	ba = Fn2826(m, N, J, K, s)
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
	if u == 18014448 {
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
	Fn2371(m, t, 18014448)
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
	Fn2819(m, c, g)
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
	al = *(*int32)(unsafe.Add(a, _consts[25]))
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
	Fn2372(m, c, 16787214)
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
func Fn7594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aE, aF, aG, aH, aI, c, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, g, p, v, O, P, Q, R, S, T, U, V, W, aV int32
	var aW, aX, aY, aZ, a0, a1, X, a2, Y, w, q, Z, aa, a3, a4, a5 int32
	var a6, ab, ac, ad, ae, af, ag, k, ah, ai, x, y, z, A, aj, ak int32
	var al, l, r, a7, am, i, an, B, C, ao, ap, D, E, F, s, t int32
	var a8, aq, a9, G, H, ba, bb, bc, ar, as, at, j, u, f, au, bd int32
	var be, h, bf, av, bg, bh, bi, bj, bk, bl, bm, aw, bn, ax, ay, bo int32
	var bp, az, bq, br, aA, bs, bt, aB, aC, bu, bv, bw, I, bx, aD, by int32
	var bz, bA, bB, bC, bD, bE, n, bF, o, bG, bH, J, K, L, bI, N int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, d, bR, bS, bT int32
	e = 0
	aE = m.G1
	if aE == 2 {
		goto e
	}
	g = l0
	p = l1
	v = l2
	O = e
	P = e
	Q = e
	R = e
	S = e
	T = e
	U = e
	V = e
	W = e
f:
	aV = m.G1
	if aV == 2 {
		goto g
	}
	X = e
h:
	a2 = m.G1
	if a2 == 0 {
		goto i
	}
	af = O
	ag = P
	k = Q
	ah = R
	ai = S
	x = T
	y = U
	z = V
	A = W
j:
	aj = g
	ak = af
	al = ag
	l = ah
	r = ai
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	F = aj
	s = ak
	t = al
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	as = F
	at = s
	j = t
	u = l
o:
	f = as
	au = at
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = m.G1
	if bd == 0 {
		goto q
	}
	h = au
r:
	bf = m.G1
	av = 0
	if base.B2i32(bf == av)|base.B2i32(X == av) != 0 {
		goto s
	}
	o = h
t:
	bG = m.G1
	if bG == 0 {
		goto u
	}
v:
	bH = m.G1
	if bH == 0 {
		goto w
	}
	J = o
	K = j
	L = u
c:
	bI = m.G1
	if bI == 0 {
		goto x
	}
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 48
	aI = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = aJ
	p = aU
	v = aK
	O = aL
	P = aM
	Q = aN
	R = aO
	S = aP
	T = aT
	U = aQ
	V = aR
	W = aS
	goto f
A:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = x
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 48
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
	X = a1
	goto h
i:
	Y = g + 380
	w = *(*int32)(unsafe.Add(a, uint32(Y)))
	q = w - 1
	if q != 0 {
		goto B
	}
	ac = w
	ad = 0
C:
	ae = 0
	af = ac
	ag = q
	k = ad
	ah = ae
	ai = ae
	x = g + 176
	y = Y
	z = g + 388
	A = g + 172
	goto j
B:
	Z = 2
	aa = w - Z
	a3 = *(*int32)(unsafe.Add(a, uint32(g+176)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g+388)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+q<<(uint(Z)%32))))
	a6 = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if a3 == a5+a6 {
		goto D
	}
	ab = q
E:
	ac = aa
	ad = ab
	goto C
D:
	ab = aa
	goto E
l:
	am = 4
	i = *(*int32)(unsafe.Add(a, uint32(v+r<<(uint(am)%32)+am)))
	an = i - 2
	if uint32(an) <= uint32(i) {
		goto F
	}
	B = 0
G:
	if uint32(l) < uint32(B) {
		goto H
	}
	C = l
I:
	ao = 2
	if uint32(ao) < uint32(k-i) {
		goto J
	}
	ap = k
K:
	if uint32(i) < uint32(k) {
		goto L
	}
	D = k
M:
	if uint32(i) < uint32(D) {
		goto N
	}
	E = i
O:
	F = E
	s = C
	t = base.B2i32(uint32(E) < uint32(C))
	goto m
F:
	B = an
	goto G
H:
	C = B
	goto I
J:
	ap = i + ao
	goto K
L:
	D = ap
	goto M
N:
	E = D
	goto O
n:
	if t != 0 {
		J = s
		K = t
		L = l
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aq+s<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	H = F + 1
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if H == ba {
		goto P
	}
	bc = *(*int32)(unsafe.Add(a, uint32(aq+H<<2)))
	ar = G + bc
Q:
	as = a9 + G
	at = G
	j = ar
	u = H
	goto o
P:
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	ar = bb
	goto Q
q:
	be = base.B2i32(uint32(j) <= uint32(f))
	if uint32(j) <= uint32(f) {
		J = be
		K = j
		L = u
		goto c
	}
	h = j - f
	goto r
s:
	bg = m.G1
	if bg == 2 {
		goto R
	}
	aw = 0
S:
	bn = m.G1
	ax = 0
	if base.B2i32(bn == ax)&base.B2i32(ax <= h) != 0 {
		goto T
	}
	bx = m.G1
	aD = 0
	if base.B2i32(bx == aD)|base.B2i32(aw == aD) != 0 {
		goto U
	}
V:
	bz = m.G1
	if bz == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bF = m.G1
	if bF == 1 {
		goto A
	}
	o = n
	goto t
X:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	n = 0
	goto a
R:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	aw = bm
	goto S
T:
	ay = 0
	if h == ay {
		I = ay
		goto d
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+uint32(_consts[83]))))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+uint32(_consts[84]))))
	if az == 0 {
		goto Y
	}
	if h == 1 {
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+uint32(_consts[83]))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(br+az<<4)+uint32(_consts[84]))))
	if aA == 0 {
		goto Z
	}
	if h == 2 {
		goto b
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+uint32(_consts[83]))))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(bt+aA<<4)+uint32(_consts[84]))))
	if aB == 0 {
		goto aa
	}
	if h == 3 {
		goto b
	}
	aC = 4
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+uint32(_consts[83]))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(bv+aB<<(uint(aC)%32))+uint32(_consts[84]))))
	if bw == 0 {
		I = aC
		goto d
	}
b:
	I = 0
d:
	n = I
	goto a
Y:
	n = 1
	goto a
Z:
	n = 2
	goto a
aa:
	n = 3
	goto a
U:
	m.StepsLeft = b - 1
	Fn8100(m, 16922293, 16886485, 365, 16841822)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto X
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if o != 0 {
		f = f + o
		au = o
		goto p
	}
	goto v
w:
	m.StepsLeft = b
	return 0
x:
	N = r + 1
	bJ = base.B2i32(N != p)
	if N != p {
		aj = bJ
		ak = J
		al = K
		l = L
		r = N
		goto k
	}
	goto y
z:
	m.StepsLeft = b
	return 1
}
func Fn7861(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aU, aV, aW, aX, aY, c, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, j, ag, k, G, au, H, x, I, J, K, a9, ba, bb, bc, bd int32
	var be, bf, A, bg, bh, L, bi, ah, bj, bk, av, bl, ai, N, B, d int32
	var e, f, bm, C, bn, O, aw, ax, ay, l, az, g, aj, bo, n, bp int32
	var aA, bq, br, bs, bt, bu, bv, bw, aB, bx, aC, aD, by, bz, aE, bA int32
	var bB, aF, bC, bD, aG, aH, bE, bF, bG, ak, bH, aI, bI, bJ, bK, bL int32
	var bM, bN, bO, D, bP, y, bQ, al, P, aJ, am, an, ao, bR, aK, aL int32
	var Q, aM, bS, aN, E, bT, R, aO, aP, aQ, o, z, aR, p, bU, S int32
	var bV, bW, aS, bX, F, bY, T, aT, ap, aq, bZ, ar, as, at, U, b0 int32
	var b1, V, W, X, b2, b3, q, r, s, t, u, v, w, b4, b5, Y int32
	var Z, aa, ab, ac, ad, ae, af, b6, b7, b8, b9, ca, cb, h, cc, cd int32
	var ce int32
	i = 0
	aU = m.G1
	if aU == 2 {
		goto h
	}
	j = l0
	ag = l1
	k = l2
	G = i
	au = i
	H = i
	x = i
	I = i
	J = i
	K = i
i:
	a9 = m.G1
	if a9 == 2 {
		goto j
	}
	A = i
k:
	bg = m.G1
	if bg == 0 {
		goto l
	}
	L = au
m:
	bi = m.G1
	if bi == 0 {
		goto n
	}
	ai = G
	N = L
	B = H
	d = I
	e = J
	f = K
o:
	bm = m.G1
	if bm == 0 {
		goto p
	}
	ax = ai
	ay = N
	l = B
q:
	az = ax
	g = ay
	aj = x
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = m.G1
	if bo != 0 {
		goto s
	}
	n = l - g
t:
	bp = m.G1
	aA = 0
	if base.B2i32(bp == aA)|base.B2i32(A == aA) != 0 {
		goto u
	}
	y = n
v:
	bQ = m.G1
	if bQ == 0 {
		goto w
	}
	am = y
	an = g
	ao = aj
x:
	bR = m.G1
	if bR == 0 {
		q = am
		r = an
		s = l
		t = ao
		u = d
		v = e
		w = f
		goto a
	}
	aK = am
	aL = an
	Q = l
	aM = ao
y:
	bS = m.G1
	if bS == 0 {
		goto z
	}
	aP = aK
	aQ = aL
	o = Q
	z = aM
A:
	aR = aP
	p = aQ
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU != 0 {
		goto C
	}
	S = o - p
D:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(A == 1) != 0 {
		goto E
	}
	F = S
F:
	bY = m.G1
	if bY == 0 {
		goto G
	}
	ap = F
	aq = p
H:
	bZ = m.G1
	if bZ == 0 {
		q = ap
		r = aq
		s = o
		t = z
		u = d
		v = e
		w = f
		goto a
	}
	ar = ap
	as = aq
	at = o
	U = z
e:
	b0 = m.G1
	if b0 == 0 {
		goto I
	}
	V = ar
	W = as
	X = at
J:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(A == 2) != 0 {
		goto K
	}
L:
	q = V
	r = W
	s = X
	t = U
	u = d
	v = e
	w = f
a:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(A == 3) != 0 {
		goto M
	}
f:
	m.StepsLeft = b
	return
h:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 40
	aY = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = aZ
	ag = a8
	k = a0
	G = a2
	au = a1
	H = a3
	x = a4
	I = a7
	J = a5
	K = a6
	goto i
c:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = af
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = ac
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 40
	m.StepsLeft = b
	return
j:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	A = bf
	goto k
l:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	L = base.B2i32(bh != 144)
	goto m
n:
	if L != 0 {
		q = G
		r = L
		s = H
		t = x
		u = I
		v = J
		w = K
		goto a
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(k+2))))
	if ah&24 != 0 {
		q = G
		r = ah
		s = H
		t = x
		u = I
		v = J
		w = K
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(k+24)))
	bk = *(*int32)(unsafe.Add(a, uint32(j+172)))
	av = k + 28
	bl = *(*int32)(unsafe.Add(a, uint32(av)))
	ai = av
	N = base.B2i32(ah&4 == 0)
	B = k + 40
	d = bl
	e = bj
	f = bk
	goto o
p:
	if N != 0 {
		aK = ai
		aL = N
		Q = B
		aM = x
		goto y
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	bn = *(*int32)(unsafe.Add(a, uint32(B+4)))
	O = bn + C
	aw = base.B2i32(uint32(O) <= uint32(C))
	if uint32(O) <= uint32(C) {
		q = aw
		r = C
		s = O
		t = x
		u = d
		v = e
		w = f
		goto a
	}
	ax = aw
	ay = C
	l = O
	goto q
s:
	n = az
	goto t
u:
	bq = m.G1
	if bq == 2 {
		goto N
	}
	aB = 0
O:
	bx = m.G1
	aC = 0
	if base.B2i32(bx == aC)&base.B2i32(aC <= n) != 0 {
		goto P
	}
	bH = m.G1
	aI = 0
	if base.B2i32(bH == aI)|base.B2i32(aB == aI) != 0 {
		goto Q
	}
R:
	bJ = m.G1
	if bJ == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bP = m.G1
	if bP == 1 {
		Y = n
		Z = g
		aa = l
		ab = aj
		ac = d
		ad = e
		ae = f
		af = 0
		goto c
	}
	y = D
	goto v
T:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	D = 0
	goto b
N:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aB = bw
	goto O
P:
	aD = 0
	if n == aD {
		ak = aD
		goto g
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by)+uint32(_consts[83]))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+uint32(_consts[84]))))
	if aE == 0 {
		goto U
	}
	if n == 1 {
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[83]))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(bB+aE<<4)+uint32(_consts[84]))))
	if aF == 0 {
		goto V
	}
	if n == 2 {
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+uint32(_consts[83]))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(bD+aF<<4)+uint32(_consts[84]))))
	if aG == 0 {
		goto W
	}
	if n == 3 {
		goto d
	}
	aH = 4
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+uint32(_consts[83]))))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(bF+aG<<(uint(aH)%32))+uint32(_consts[84]))))
	if bG == 0 {
		ak = aH
		goto g
	}
d:
	ak = 0
g:
	D = ak
	goto b
U:
	D = 1
	goto b
V:
	D = 2
	goto b
W:
	D = 3
	goto b
Q:
	m.StepsLeft = b - 1
	Fn8100(m, 16922293, 16886485, 365, 16841822)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto T
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	al = base.B2i32(y == 0)
	if y == 0 {
		ar = y
		as = g
		at = l
		U = al
		goto e
	}
	P = y + g
	aJ = base.B2i32(uint32(P) < uint32(l))
	if uint32(P) < uint32(l) {
		az = aJ
		g = P
		aj = al
		goto r
	}
	am = aJ
	an = P
	ao = al
	goto x
z:
	aN = *(*int32)(unsafe.Add(a, uint32(j+336)))
	E = *(*int32)(unsafe.Add(a, uint32(Q)))
	bT = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = bT + E
	aO = base.B2i32(uint32(R) <= uint32(E))
	if uint32(R) <= uint32(E) {
		q = aO
		r = E
		s = R
		t = aN
		u = d
		v = e
		w = f
		goto a
	}
	aP = aO
	aQ = E
	o = R
	z = aN
	goto A
C:
	S = aR
	goto D
E:
	m.StepsLeft = b - 1
	bW = Fn7588(m, z, p, S)
	a = m.M
	b = m.StepsLeft
	aS = 1
	bX = m.G1
	if bX == aS {
		Y = S
		Z = p
		aa = o
		ab = z
		ac = d
		ad = e
		ae = f
		af = aS
		goto c
	}
	F = bW
	goto F
G:
	if F == 0 {
		ar = F
		as = p
		at = o
		U = z
		goto e
	}
	T = F + p
	aT = base.B2i32(uint32(T) < uint32(o))
	if uint32(T) < uint32(o) {
		aR = aT
		p = T
		goto B
	}
	ap = aT
	aq = T
	goto H
I:
	b1 = *(*int32)(unsafe.Add(a, uint32(j+172)))
	V = e + f - b1
	W = j + 4
	X = j + 276
	goto J
K:
	m.StepsLeft = b - 1
	Fn7578(m, W, X, V, d, 169)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		Y = V
		Z = W
		aa = X
		ab = U
		ac = d
		ad = e
		ae = f
		af = 2
		goto c
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn7840(m, j, ag, k)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		Y = q
		Z = r
		aa = s
		ab = t
		ac = u
		ad = v
		ae = w
		af = 3
		goto c
	}
	goto f
	goto f
}
func Fn7870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bA = Fn7533(m, w, 24, 4)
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
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 16875626
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(j))) = 16841496
	O = j
	goto Y
Z:
	m.StepsLeft = c - 1
	b7 = Fn8169(m, 18622928, 16974679, O)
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
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 16793870
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(k))) = 16815592
	R = k
	goto aj
ak:
	m.StepsLeft = c - 1
	cE = Fn8169(m, 18622928, 16974679, R)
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
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 16882681
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 16886404
	*(*int32)(unsafe.Add(a, uint32(l))) = 16930109
	S = l
	goto au
av:
	m.StepsLeft = c - 1
	db = Fn8169(m, 18622928, 16974679, S)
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
func Fn7884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	i := m.StepsLeft
	if i < 0 {
		i = base.StepsOut(m, i)
	}
	a := m.M
	var h, bb, bc, bd, be, bf, c, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, n, o, p, q, ai, aj, ak, al, am, an, ao, ap int32
	var aq, bt, bu, bv, bw, bx, by, bz, E, bA, bB, s, ar, bC, as, at int32
	var au, av, F, aw, ax, ay, bD, r, b, G, H, t, I, u, v, J int32
	var K, bE, w, bF, az, L, bG, bH, bI, bJ, bK, x, bL, bM, bN, bO int32
	var y, z, N, aA, bP, bQ, bR, bS, bT, bU, bV, aB, bW, aC, j, aD int32
	var bX, bY, O, aE, aF, A, bZ, aG, aH, b0, b1, aI, P, b2, b3, b4 int32
	var b5, b6, b7, b8, B, b9, ca, cb, cc, cd, aJ, aK, ce, aL, aM, aN int32
	var aO, Q, R, S, T, cf, aP, cg, aQ, U, V, W, X, ch, l, ci int32
	var cj, ck, cl, cm, f, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var C, Y, Z, aa, ab, ac, ad, ae, af, aR, ag, cy, cz, cA, cB, cC int32
	var cD, cE, aS, cF, aT, k, aU, cG, cH, ah, aV, aW, D, cI, aX, cJ int32
	var cK, aY, e, cL, cM, cN, cO, cP, cQ, cR, cS, g, cT, cU, cV, aZ int32
	var a0, cW, a1, cX, a2, a3, a4, a5, a6, a7, a8, a9, cY, cZ, c0, c1 int32
	var c2, c3, d, c4, c5, c6 int32
	var ba, c7, c8, c9, da, db, dc, dd, de, df int64
	h = 0
	bb = m.G1
	if bb == 2 {
		goto f
	}
	n = l0
	o = l1
	p = l2
	q = l3
	ai = h
	aj = h
	ak = h
	al = h
	am = h
	an = h
	ao = h
	ap = h
	aq = h
g:
	bt = m.G1
	if bt == 2 {
		goto h
	}
	E = h
i:
	bA = m.G1
	if bA == 0 {
		goto j
	}
	r = n
	b = ai
	G = aj
	H = ak
	t = al
	I = am
	u = an
	v = ao
	J = ap
	K = aq
k:
	bE = m.G1
	if bE == 0 {
		goto l
	}
	w = H
m:
	bF = m.G1
	az = 0
	if base.B2i32(bF == az)|base.B2i32(E == az) != 0 {
		goto n
	}
o:
	cd = m.G1
	if cd == 0 {
		goto p
	}
	aL = w
	aM = t
	aN = u
	aO = v
q:
	Q = aL
	R = aM
	S = aN
	T = aO
r:
	cf = m.G1
	if cf == 0 {
		goto s
	}
	U = o
	V = p
	W = q
	X = Q
t:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(E == 1) != 0 {
		goto u
	}
	a1 = r
v:
	cX = m.G1
	if cX == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 52
	bf = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	br = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bs = *(*int32)(unsafe.Add(a, uint32(c)+48))
	n = bg
	o = bh
	p = bi
	q = bj
	ai = bk
	aj = bs
	ak = bl
	al = bm
	am = bn
	an = bo
	ao = bp
	ap = bq
	aq = br
	goto g
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = a9
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a5
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a6
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = J
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = G
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 52
	m.StepsLeft = i
	return 0
h:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	E = bz
	goto i
j:
	bB = m.G0
	s = bB - 80
	m.G0 = s
	ar = n + 28
	bC = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bC + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	at = q + 8
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = o + 4
	F = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = au - F
	aw = n + 172
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = F - ax
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = ay
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	r = bD
	b = s
	G = aw
	H = F
	t = au
	I = as
	u = ax
	v = ay
	J = at
	K = av
	goto k
l:
	if p != 0 {
		w = b - -64
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	Q = H
	R = t
	S = u
	T = v
	goto r
n:
	L = 0
	bG = m.G1
	if bG == 2 {
		goto x
	}
	y = w
	z = r
	N = p
	aA = L
y:
	bP = m.G1
	if bP == 2 {
		goto z
	}
	aB = L
A:
	bW = m.G1
	if bW == 0 {
		goto B
	}
	j = aA
	aD = L
C:
	bX = m.G1
	if bX == 0 {
		goto D
	}
E:
	bZ = m.G1
	aG = 0
	if base.B2i32(bZ == aG)|base.B2i32(aB == aG) != 0 {
		goto F
	}
	aI = j
G:
	P = aI
H:
	b2 = m.G1
	if b2 == 0 {
		goto I
	}
b:
	cc = m.G1
	if cc == 1 {
		a2 = o
		a3 = p
		a4 = q
		a5 = w
		a6 = t
		a7 = u
		a8 = v
		a9 = 0
		goto a
	}
	goto o
x:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 16
	bK = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(x)))
	bM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(x)+4))
	y = bL
	z = bO
	N = bM
	aA = bN
	goto y
J:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(B))) = y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 16
	goto b
z:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aB = bV
	goto A
B:
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	j = aC
	aD = base.B2i32(aC == 0)
	goto C
D:
	if aD != 0 {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j+4)))
	O = *(*int32)(unsafe.Add(a, uint32(j+8)))
	aE = bY - O
	aF = j + O
	A = (-12 - aF) & 3
	if uint32(aE) < uint32(A) {
		goto c
	}
	if !(uint32(aE-A) < 4) {
		*(*int32)(unsafe.Add(a, uint32(j+8))) = A + O + 4
		P = A + (aF + 12)
		goto H
	}
c:
	goto E
F:
	aH = 4
	m.StepsLeft = i - 1
	b0 = Fn7533(m, z, aH, aH)
	a = m.M
	i = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		goto J
	}
	aI = b0
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(y))) = 1
	*(*int32)(unsafe.Add(a, uint32(P))) = N
	goto b
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(K)))
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	ce = *(*int32)(unsafe.Add(a, uint32(J)))
	aL = aJ
	aM = ce
	aN = aK
	aO = aJ - aK
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T
	aP = 8
	cg = *(*int32)(unsafe.Add(a, uint32(o+aP)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg - Q
	aQ = *(*int32)(unsafe.Add(a, uint32(q+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R - aQ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aQ - S
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ba
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	c9 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c9
	da = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b))) = da
	U = b + 32
	V = b + 24
	W = b + 16
	X = b + aP
	goto t
u:
	l = 0
	ci = m.G1
	if ci == 2 {
		goto K
	}
	C = r
	Y = I
	Z = U
	aa = l
	ab = V
	ac = l
	ad = W
	ae = X
	af = b
	aR = l
	ag = l
L:
	cy = m.G1
	if cy == 2 {
		goto M
	}
	aS = l
N:
	cF = m.G1
	if cF == 0 {
		goto O
	}
	k = aR
	aU = l
P:
	cG = m.G1
	if cG == 0 {
		goto Q
	}
R:
	cI = m.G1
	aX = 0
	if base.B2i32(cI == aX)|base.B2i32(aS == aX) != 0 {
		goto S
	}
	aY = k
T:
	e = aY
U:
	cL = m.G1
	if cL == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	a0 = 1
	cW = m.G1
	if cW == a0 {
		a2 = U
		a3 = V
		a4 = W
		a5 = X
		a6 = R
		a7 = S
		a8 = T
		a9 = a0
		goto a
	}
	a1 = aZ
	goto v
K:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 44
	cm = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	co = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ct = *(*int32)(unsafe.Add(a, uint32(f)+28))
	cu = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cv = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cw = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = cn
	Y = cx
	Z = cp
	aa = cq
	ab = cr
	ac = cs
	ad = ct
	ae = cu
	af = cv
	aR = cw
	ag = co
	goto L
W:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ae
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = af
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = k
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 44
	aZ = 0
	goto d
M:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aS = cE
	goto N
O:
	aT = *(*int32)(unsafe.Add(a, uint32(C)))
	k = aT
	aU = base.B2i32(aT == 0)
	goto P
Q:
	if aU != 0 {
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, uint32(k+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aV = cH - ah
	aW = k + ah
	D = (-12 - aW) & 3
	if uint32(aV) < uint32(D) {
		goto e
	}
	if !(uint32(aV-D) < 56) {
		*(*int32)(unsafe.Add(a, uint32(k+8))) = D + ah + 56
		e = D + (aW + 12)
		goto U
	}
e:
	goto R
S:
	m.StepsLeft = i - 1
	cJ = Fn7533(m, C, 56, 4)
	a = m.M
	i = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto W
	}
	aY = cJ
	goto T
V:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Y
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(ag)
	cM = 7
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(cM)
	db = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(ad)))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = dd
	de = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = de
	df = *(*int64)(unsafe.Add(a, uint32(Z)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = df
	aZ = e
	goto d
w:
	m.G0 = b + 80
	m.StepsLeft = i
	return a1
}
func Fn7911(m *base.Module, l0 int32, l1 int32) int32 {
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
	bU = Fn7901(m, c, A, t)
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
	Fn7900(m, c, C, u, 18029892)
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16860044
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	cJ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = cJ
	T = bs + 276
	U = Q - d
	V = bs + 4
	goto C
D:
	m.StepsLeft = b - 1
	Fn7582(m, V, T, d, U, 253, f)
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
	Fn7899(m, aS, d, aT, 16860044, 27)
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
func Fn7977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aZ = *(*int32)(unsafe.Add(a, _consts[85]))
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
	bh = Fn4439(m, z, K, L, ad)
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
	bx = Fn4430(m, r)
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
	ak = 18662088
ae:
	bB = *(*int32)(unsafe.Add(a, uint32(ak)))
	A = c + 16
	B = bB
	goto x
ad:
	ak = 18662092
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
	bT = Fn4439(m, C, P, Q, am)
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
	b9 = Fn4430(m, i)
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
	Fn1426(m, u, e, i)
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
	ch = Fn4430(m, u)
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
