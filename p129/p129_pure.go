package p129

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p119"
	"math"
	"unsafe"
)

func Fn61(m *base.Module, l0 int32, l1 int32) int32 {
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
	bi = Fn5252(m, 7, 2, x)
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
		m.StepsLeft = b - 1
		aq = Fn11093(m)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(L)+12)) = aq
		bo = *(*int32)(unsafe.Add(a, uint32(aq+76)))
		m.G0 = L + ap
		bp = *(*int32)(unsafe.Add(a, _consts[2]))
		f = bo
		z = bp
		goto u
	}
	v = y
	ai = 118
	goto b
v:
	m.StepsLeft = b - 1
	br = Fn7598(m, f, z)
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
	bM = *(*int32)(unsafe.Add(a, _consts[3]))
	B = bM
	goto V
W:
	m.StepsLeft = b - 1
	bO = Fn7598(m, g, B)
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
	bR = *(*int32)(unsafe.Add(a, _consts[4]))
	C = bR
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5036(m, C, 25377127, 0)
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
	m.StepsLeft = b - 1
	ay = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(ay+76))) = S
	m.G0 = A + 16
	goto d
z:
	u = t
	goto A
B:
	m.StepsLeft = b - 1
	b8 = Fn5252(m, 8, f, u)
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
	cu = *(*int32)(unsafe.Add(a, _consts[3]))
	E = cu
	goto al
am:
	m.StepsLeft = b - 1
	cw = Fn7598(m, h, E)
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
	cz = *(*int32)(unsafe.Add(a, _consts[4]))
	F = cz
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5036(m, F, 25377127, 0)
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
	m.StepsLeft = b - 1
	aI = Fn11093(m)
	a = m.M
	b = m.StepsLeft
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
	G = 25228189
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
	c7 = *(*int32)(unsafe.Add(a, _consts[5]))
	af = c7
	goto aB
aC:
	aQ = 0
	m.StepsLeft = b - 1
	c9 = Fn9504(m, af, G, ae, aQ)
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
	H = Fn12690(m, aT)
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
func Fn730(m *base.Module, l0 int32, l1 int32) {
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
	n = 25313619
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
	a5 = Fn627(m, ay)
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
	aB = base.B2i32(v == 25612400)
	if v == 25612400 {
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
	Fn5076(m, I, 25612400)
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
	Fn5077(m, O, 25241816)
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
func Fn1100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if D == 25644584 {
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
	Fn5076(m, j, 25644584)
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
	X = 787
	Y = E
	Z = 788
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
	aw = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aw
	ab = aw
	ac = aa
	goto T
U:
	m.StepsLeft = b - 1
	bE = Fn5253(m, ab, X, Y, Z, G)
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
	Fn5077(m, p, 25217100)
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
	bW = *(*int32)(unsafe.Add(a, _consts[6]))
	C = bW
	goto D
E:
	aB = 0
	bY = m.G1
	if bY == 2 {
		goto Y
	}
	K = 28479828
	L = 25228934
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
	cg = Fn12676(m, L)
	a = m.M
	b = m.StepsLeft
	O = cg
	goto af
ag:
	m.StepsLeft = b - 1
	ci = Fn9946(m, L, O)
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
	cM = Fn10711(m, Q, ai, aj, aJ, aj)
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
	Fn5036(m, ak, 25244981, 0)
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
func Fn1120(m *base.Module) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aP, aQ, aR, aS, aT, x, aU, aV, aW, aX, ao, p, O, j, aY int32
	var aZ, a0, a1, a2, a3, a4, c, a5, a6, q, a7, ap, a8, a9, r, ba int32
	var bb, aq, bc, k, bd, be, bf, y, bg, bh, s, bi, bj, bk, bl, bm int32
	var bn, P, bo, bp, bq, Q, R, z, br, bs, bt, bu, bv, bw, bx, S int32
	var by, ar, bz, bA, A, bB, as, bC, bD, at, au, bE, bF, bG, bH, bI int32
	var bJ, T, bK, bL, bM, av, bN, i, bO, bP, bQ, t, bR, bS, bT, l int32
	var bU, bV, bW, B, bX, bY, u, bZ, b0, b1, b2, b3, b4, U, b5, b6 int32
	var b7, V, W, C, b8, b9, ca, cb, cc, cd, ce, X, cf, aw, cg, ch int32
	var D, ci, ax, cj, ck, ay, az, cl, cm, cn, co, cp, cq, Y, cr, cs int32
	var ct, aA, cu, n, cv, cw, cx, v, cy, cz, cA, cB, cC, cD, Z, cE int32
	var cF, cG, aa, ab, E, cH, cI, cJ, cK, cL, cM, cN, ac, cO, aB, cP int32
	var cQ, F, cR, aC, cS, cT, aD, aE, cU, cV, cW, cX, cY, cZ, ad, c0 int32
	var c1, c2, aF, c3, w, c4, c5, aG, c6, c7, c8, c9, da, G, db, dc int32
	var dd, de, ae, H, af, ag, df, dg, dh, di, dj, dk, dl, ah, dm, aH int32
	var dn, do, ai, dp, aI, dq, aJ, aK, dr, ds, dt, du, dv, dw, I, dx int32
	var dy, dz, dA, dB, dC, dD, dE, dF, dG, J, dH, dI, dJ, dK, aj, K int32
	var ak, al, dL, dM, dN, dO, dP, dQ, dR, am, dS, aL, dT, dU, an, dV int32
	var aM, dW, aN, aO, dX, dY, dZ, d0, d1, d2, L, d3, d4, d5, d6, d int32
	var e, f, g, h, d7, d8, d9, ea, eb, ec, N, ed, ee, ef int32
	o = 0
	aP = m.G1
	if aP == 2 {
		goto l
	}
	ao = o
	p = o
	O = o
	j = o
m:
	aY = m.G1
	if aY == 2 {
		goto n
	}
	c = o
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	q = ao
q:
	a7 = m.G1
	ap = 0
	if base.B2i32(a7 == ap)|base.B2i32(c == ap) != 0 {
		goto r
	}
	r = O
s:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(c == 1) != 0 {
		goto t
	}
	k = q
u:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(c == 2) != 0 {
		goto v
	}
	y = r
w:
	bg = m.G1
	if bg == 0 {
		goto x
	}
	s = p
y:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(c == 3) != 0 {
		goto z
	}
	i = y
A:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(c == 4) != 0 {
		goto B
	}
	t = s
C:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(c == 5) != 0 {
		goto D
	}
	l = k
E:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(c == 6) != 0 {
		goto F
	}
	B = t
G:
	bX = m.G1
	if bX == 0 {
		goto H
	}
	u = j
I:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(c == 7) != 0 {
		goto J
	}
	n = B
K:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(c == 8) != 0 {
		goto L
	}
	v = u
M:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(c == 9) != 0 {
		goto N
	}
	w = l
O:
	c4 = m.G1
	if c4 == 0 {
		goto P
	}
Q:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(c == 10) != 0 {
		goto R
	}
S:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(c == 11) != 0 {
		goto T
	}
U:
	m.StepsLeft = b
	return
l:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	aV = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ao = aU
	p = aX
	O = aV
	j = aW
	goto m
a:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = h
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(N))) = d
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = g
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 16
	m.StepsLeft = b
	return
n:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	c = a4
	goto o
p:
	a6 = *(*int32)(unsafe.Add(a, _consts[7]))
	q = a6
	goto q
r:
	m.StepsLeft = b - 1
	a8 = Fn9946(m, 25247437, 5)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		d = q
		e = p
		f = O
		g = j
		h = 0
		goto a
	}
	r = a8
	goto s
t:
	m.StepsLeft = b - 1
	bb = Fn4396(m, q, r)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bc = m.G1
	if bc == aq {
		d = q
		e = p
		f = r
		g = j
		h = aq
		goto a
	}
	k = bb
	goto u
v:
	m.StepsLeft = b - 1
	be = Fn9946(m, 25219025, 11)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		d = k
		e = p
		f = r
		g = j
		h = 2
		goto a
	}
	y = be
	goto w
x:
	bh = *(*int32)(unsafe.Add(a, _consts[7]))
	s = bh
	goto y
z:
	bj = m.G1
	if bj == 2 {
		goto V
	}
	Q = k
	R = y
	z = s
W:
	br = m.G1
	if br == 2 {
		goto X
	}
	S = 0
Y:
	by = m.G1
	ar = 0
	if base.B2i32(by == ar)|base.B2i32(S == ar) != 0 {
		goto Z
	}
	A = z
aa:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(S == 1) != 0 {
		goto ab
	}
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
		d = k
		e = s
		f = y
		g = j
		h = 3
		goto a
	}
	i = av
	goto A
V:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 12
	bn = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(P)))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Q = bo
	R = bp
	z = bq
	goto W
d:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = au
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = Q
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = at
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 12
	av = 0
	goto c
X:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	S = bx
	goto Y
Z:
	m.StepsLeft = b - 1
	bz = Fn4391(m, Q, R, z)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		at = z
		au = 0
		goto d
	}
	A = bz
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn11071(m, A)
	a = m.M
	b = m.StepsLeft
	as = 1
	bC = m.G1
	if bC == as {
		at = A
		au = as
		goto d
	}
	goto ac
ad:
	av = A
	goto c
B:
	m.StepsLeft = b - 1
	bP = Fn9946(m, 25192891, 8)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		d = k
		e = s
		f = i
		g = j
		h = 4
		goto a
	}
	t = bP
	goto C
D:
	m.StepsLeft = b - 1
	bS = Fn4396(m, k, t)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		d = k
		e = t
		f = i
		g = j
		h = 5
		goto a
	}
	l = bS
	goto E
F:
	m.StepsLeft = b - 1
	bV = Fn9946(m, 25209530, 7)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		d = l
		e = t
		f = i
		g = j
		h = 6
		goto a
	}
	B = bV
	goto G
H:
	bY = *(*int32)(unsafe.Add(a, _consts[7]))
	u = bY
	goto I
J:
	b0 = m.G1
	if b0 == 2 {
		goto ae
	}
	V = l
	W = B
	C = u
af:
	b8 = m.G1
	if b8 == 2 {
		goto ag
	}
	X = 0
ah:
	cf = m.G1
	aw = 0
	if base.B2i32(cf == aw)|base.B2i32(X == aw) != 0 {
		goto ai
	}
	D = C
aj:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(X == 1) != 0 {
		goto ak
	}
al:
	ck = m.G1
	if ck == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cu = m.G1
	if cu == 1 {
		d = l
		e = B
		f = i
		g = u
		h = 7
		goto a
	}
	n = aA
	goto K
ae:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 12
	b4 = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(U)))
	b6 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	V = b5
	W = b6
	C = b7
	goto af
f:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = az
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = V
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = ay
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 12
	aA = 0
	goto e
ag:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	X = ce
	goto ah
ai:
	m.StepsLeft = b - 1
	cg = Fn4391(m, V, W, C)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		ay = C
		az = 0
		goto f
	}
	D = cg
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn11071(m, D)
	a = m.M
	b = m.StepsLeft
	ax = 1
	cj = m.G1
	if cj == ax {
		ay = D
		az = ax
		goto f
	}
	goto al
am:
	aA = D
	goto e
L:
	m.StepsLeft = b - 1
	cw = Fn9946(m, 25169674, 6)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		d = l
		e = n
		f = i
		g = u
		h = 8
		goto a
	}
	v = cw
	goto M
N:
	cz = m.G1
	if cz == 2 {
		goto an
	}
	aa = l
	ab = v
	E = n
ao:
	cH = m.G1
	if cH == 2 {
		goto ap
	}
	ac = 0
aq:
	cO = m.G1
	aB = 0
	if base.B2i32(cO == aB)|base.B2i32(ac == aB) != 0 {
		goto ar
	}
	F = E
as:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(ac == 1) != 0 {
		goto at
	}
au:
	cT = m.G1
	if cT == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c3 = m.G1
	if c3 == 1 {
		d = l
		e = n
		f = i
		g = v
		h = 9
		goto a
	}
	w = aF
	goto O
an:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 12
	cD = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = *(*int32)(unsafe.Add(a, uint32(Z)))
	cF = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	aa = cE
	ab = cF
	E = cG
	goto ao
h:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aE
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aa
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aD
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 12
	aF = 0
	goto g
ap:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	ac = cN
	goto aq
ar:
	m.StepsLeft = b - 1
	cP = Fn4391(m, aa, ab, E)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		aD = E
		aE = 0
		goto h
	}
	F = cP
	goto as
at:
	m.StepsLeft = b - 1
	Fn11071(m, F)
	a = m.M
	b = m.StepsLeft
	aC = 1
	cS = m.G1
	if cS == aC {
		aD = F
		aE = aC
		goto h
	}
	goto au
av:
	aF = F
	goto g
P:
	*(*int32)(unsafe.Add(a, _consts[8])) = w
	goto Q
R:
	aG = 2
	c6 = m.G1
	if c6 == aG {
		goto aw
	}
	ae = w
	H = 25228140
	af = 803
	ag = aG
ax:
	df = m.G1
	if df == 2 {
		goto ay
	}
	ah = 0
az:
	dm = m.G1
	aH = 0
	if base.B2i32(dm == aH)|base.B2i32(ah == aH) != 0 {
		goto aA
	}
	ai = H
aB:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(ah == 1) != 0 {
		goto aC
	}
i:
	dA = m.G1
	if dA == 1 {
		d = w
		e = n
		f = i
		g = v
		h = 10
		goto a
	}
	goto S
aw:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 16
	da = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(da)))
	db = *(*int32)(unsafe.Add(a, uint32(G)))
	dc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(G)+8))
	de = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ae = db
	H = dc
	af = dd
	ag = de
	goto ax
j:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = aK
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ae
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ag
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	goto i
ay:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	ah = dl
	goto az
aA:
	m.StepsLeft = b - 1
	dn = Fn9947(m, H)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		aJ = H
		aK = 0
		goto j
	}
	ai = dn
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn10914(m, ae, ai, af, ag, 2)
	a = m.M
	b = m.StepsLeft
	aI = 1
	dq = m.G1
	if dq == aI {
		aJ = ai
		aK = aI
		goto j
	}
	goto i
T:
	dC = m.G1
	if dC == 2 {
		goto aD
	}
	aj = i
	K = 25192111
	ak = 804
	al = 1
aE:
	dL = m.G1
	if dL == 2 {
		goto aF
	}
	am = 0
aG:
	dS = m.G1
	aL = 0
	if base.B2i32(dS == aL)|base.B2i32(am == aL) != 0 {
		goto aH
	}
	an = K
aI:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(am == 1) != 0 {
		goto aJ
	}
b:
	d6 = m.G1
	if d6 == 1 {
		d = w
		e = n
		f = i
		g = v
		h = 11
		goto a
	}
	goto U
aD:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 16
	dG = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(J)))
	dI = *(*int32)(unsafe.Add(a, uint32(J)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aj = dH
	K = dI
	ak = dJ
	al = dK
	goto aE
k:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = aO
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(L))) = aj
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = al
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 16
	goto b
aF:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	am = dR
	goto aG
aH:
	m.StepsLeft = b - 1
	dT = Fn9947(m, K)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		aN = K
		aO = 0
		goto k
	}
	an = dT
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn10914(m, aj, an, ak, al, 2)
	a = m.M
	b = m.StepsLeft
	aM = 1
	dW = m.G1
	if dW == aM {
		aN = an
		aO = aM
		goto k
	}
	goto b
	goto b
}
func Fn1256(m *base.Module, l0 int32, l1 int32) {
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
	S = 25739228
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
	by = Fn5775(m, 48)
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
	bB = Fn5775(m, 24)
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
	bR = Fn9383(m, C, c, w)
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
	bY = Fn9386(m, E, c, F)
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
	G = 25289065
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
	cm = Fn9504(m, ae, G, ad, 2)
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
	cA = *(*int32)(unsafe.Add(a, _consts[9]))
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
	cU = *(*int32)(unsafe.Add(a, _consts[10]))
	L = cU
	N = aL ^ z - aL
	goto av
aw:
	ai = 1
	m.StepsLeft = b - 1
	cW = Fn4174(m, L, ai, ai)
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
	dc = Fn10834(m, x, J, 3, e)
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
func Fn1813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bN = Fn7622(m, g, 5, 25250441, 3377)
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
	ci = *(*int32)(unsafe.Add(a, _consts[11]))
	S = ci
	goto ak
al:
	m.StepsLeft = c - 1
	ck = Fn5612(m, S, 24, 27865552)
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
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1190
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 1191
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 27705608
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
	X = 25340022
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
	cS = Fn1750(m, z, W, aP, 15, aP, aQ, X, Y)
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
	aa = 1192
	ab = C
	ac = 1193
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
	aX = Fn11093(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aX
	ae = aX
	af = ad
	goto aG
aH:
	m.StepsLeft = c - 1
	du = Fn5253(m, ae, aa, ab, ac, E)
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
	dZ = Fn10800(m, H, ai, aj)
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
	Fn5210(m, al)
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
	Fn1883(m, an, ao)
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
func Fn1881(m *base.Module, l0 int32, l1 int32) int32 {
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
	br = Fn7622(m, f, 5, 25250441, 3377)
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
	bW = *(*int32)(unsafe.Add(a, _consts[11]))
	I = bW
	goto ai
aj:
	m.StepsLeft = c - 1
	bY = Fn5612(m, I, 24, 27865552)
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
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1190
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 1191
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 27705620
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 1204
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
	cu = *(*int32)(unsafe.Add(a, _consts[12]))
	t = cu
	goto au
av:
	if t != 0 {
		v = t
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[13]))
	if !(0 <= P) {
		R = P
		u = 0
		goto aw
	}
	aD = P & 16777215
	cw = *(*int32)(unsafe.Add(a, _consts[14]))
	if aD < cw {
		goto aD
	}
	Q = 0
aE:
	*(*int32)(unsafe.Add(a, _consts[12])) = Q
	T = Q
	goto c
aD:
	cx = *(*int32)(unsafe.Add(a, uint32(aD<<4)+uint32(_consts[15])))
	Q = cx
	goto aE
ax:
	m.StepsLeft = c - 1
	cz = Fn4615(m)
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
	cC = *(*int32)(unsafe.Add(a, _consts[14]))
	if cC <= aF {
		v = 0
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aF<<4)+uint32(_consts[15])))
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
	cR = Fn1770(m, w, -15, 25340022, 56)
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
	Fn1883(m, o, y)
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
	X = 1205
	Y = d
	Z = 1203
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
	aM = Fn11093(m)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aM
	ab = aM
	ac = aa
	goto aK
aL:
	m.StepsLeft = c - 1
	do = Fn5253(m, ab, X, Y, Z, z)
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
func Fn2089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ce = Fn9592(m, i, I, L)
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
	cl = Fn9591(m, i, P, Q)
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
	Fn9571(m, R, i)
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
	cC = *(*int32)(unsafe.Add(a, _consts[17]))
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
	Fn9517(m, g)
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
	cY = Fn4585(m, U)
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
	Fn4592(m, g, U)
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
	Fn5180(m, g)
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
	dn = *(*int32)(unsafe.Add(a, _consts[18]))
	z = dn
	goto G
H:
	m.StepsLeft = b - 1
	dp = Fn9664(m, y, c, z)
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
	dt = *(*int32)(unsafe.Add(a, _consts[16]))
	A = dt
	goto L
M:
	m.StepsLeft = b - 1
	dv = Fn9664(m, X, c, A)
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
	dU = Fn4611(m)
	a = m.M
	b = m.StepsLeft
	aD = dT
	aE = dU
	goto aX
aY:
	m.StepsLeft = b - 1
	dW = Fn9473(m, aD, aa, aC, aE)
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
	et = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	aI = es
	aJ = et
	goto a7
a8:
	m.StepsLeft = b - 1
	ev = Fn9473(m, aI, ae, aH, aJ)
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
	Fn1950(m, aM)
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
func Fn2106(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aR, aS, aT, aU, aV, v, aW, aX, aY, aZ, a0, c, aj, w, x int32
	var ak, a1, a2, a3, a4, a5, a6, a7, d, a8, a9, al, f, g, ba, bb int32
	var am, an, y, L, e, bc, G, N, O, bd, ao, be, bf, ap, bg, aq int32
	var P, ar, bh, as, Q, at, bi, bj, H, h, bk, bl, R, au, bm, av int32
	var bn, bo, aw, bp, z, bq, A, br, bs, bt, bu, bv, i, bw, bx, by int32
	var bz, bA, bB, I, S, T, U, V, ax, bC, bD, bE, bF, bG, bH, bI int32
	var ay, bJ, bK, W, bL, az, bM, bN, aA, bO, bP, bQ, bR, bS, bT, bU int32
	var j, bV, bW, bX, aB, aC, bY, X, bZ, aD, aE, b0, aF, b1, k, J int32
	var b2, b3, b4, aG, b5, b6, b7, b8, b9, l, ca, cb, cc, cd, ce, cf int32
	var Y, Z, aa, ab, B, aH, cg, ch, ci, cj, ck, cl, cm, aI, cn, co int32
	var ac, ad, cp, aJ, cq, cr, aK, cs, ct, cu, cv, cw, cx, cy, n, cz int32
	var cA, cB, aL, cC, ae, cD, af, cE, cF, cG, aM, ag, ah, K, cH, o int32
	var C, D, E, cI, cJ, cK, aN, aO, aP, aQ, cL, cM, ai, cN, cO, cP int32
	var p, q, r, s, t, cQ, cR, cS, cT, cU, cV, F, cW, cX, cY int32
	u = 0
	aR = m.G1
	if aR == 2 {
		goto f
	}
	c = l0
	aj = u
	w = u
	x = u
	ak = u
g:
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	d = u
i:
	a8 = m.G1
	if a8 == 0 {
		goto j
	}
	f = aj
	g = ak
k:
	ba = m.G1
	if ba == 0 {
		goto l
	}
	y = f
	L = w
	e = x
m:
	bc = m.G1
	if bc == 0 {
		goto n
	}
	O = L
o:
	bd = m.G1
	ao = 0
	if base.B2i32(bd == ao)|base.B2i32(d == ao) != 0 {
		goto p
	}
q:
	bf = m.G1
	if bf == 0 {
		goto r
	}
	ap = O
s:
	bg = m.G1
	if bg == 0 {
		goto t
	}
	H = y
	h = ap
u:
	bk = m.G1
	if bk == 0 {
		goto v
	}
	z = H
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	X = e
y:
	bZ = m.G1
	if bZ == 0 {
		ag = c
		ah = z
		K = X
		goto c
	}
	aD = z
	aE = X
z:
	b0 = m.G1
	if b0 == 0 {
		goto A
	}
	k = aD
	J = aE
B:
	b2 = m.G1
	if b2 == 0 {
		goto C
	}
D:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(d == 2) != 0 {
		goto E
	}
	ae = J
F:
	cD = m.G1
	if cD == 0 {
		ag = c
		ah = k
		K = ae
		goto c
	}
	af = ae
G:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(d == 3) != 0 {
		goto H
	}
	aM = c
I:
	ag = aM
	ah = k
	K = af
c:
	cH = m.G1
	if cH == 0 {
		goto J
	}
	o = ag
	C = ah
	D = h
	E = K
b:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(d == 4) != 0 {
		goto K
	}
L:
	cK = m.G1
	if cK == 0 {
		goto M
	}
	aN = o
	aO = C
	aP = D
	aQ = E
N:
	cL = m.G1
	if cL == 0 {
		goto O
	}
	ai = aN
P:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
R:
	cP = m.G1
	if cP == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 20
	aV = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(v)))
	aX = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(v)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c = aW
	aj = a0
	w = aX
	x = aZ
	ak = aY
	goto g
a:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = t
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = g
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 20
	m.StepsLeft = b
	return 0
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	d = a7
	goto i
j:
	a9 = m.G0
	al = a9 - 16
	m.G0 = al
	f = base.B2i32(c == 0)
	g = al
	goto k
l:
	if f != 0 {
		o = c
		C = f
		D = w
		E = x
		goto b
	}
	if c&3 != 0 {
		o = c
		C = f
		D = w
		E = x
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if bb&31 != 12 {
		o = c
		C = f
		D = w
		E = x
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = am & -2
	y = an
	L = an
	e = am
	goto m
n:
	G = L
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 27706020 {
		ap = G
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if N != 0 {
		G = N
		goto T
	}
	O = N
	goto o
p:
	m.StepsLeft = b - 1
	Fn5076(m, y, 27706020)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		p = c
		q = y
		r = O
		s = e
		t = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	aq = c + 20
	if e&1 == 0 {
		goto U
	}
	ar = aq
V:
	bh = m.G0
	as = 16
	Q = bh - as
	m.G0 = Q
	m.StepsLeft = b - 1
	at = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = at
	bi = *(*int32)(unsafe.Add(a, uint32(at+8)))
	m.StepsLeft = b - 1
	bj = Fn10781(m, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + as
	H = base.B2i32(bj != 0)
	h = ar
	goto u
U:
	P = *(*int32)(unsafe.Add(a, uint32(aq)))
	if P == 0 {
		aN = c
		aO = y
		aP = P
		aQ = e
		goto N
	}
	ar = P
	goto V
v:
	if H != 0 {
		aD = H
		aE = e
		goto z
	}
	bl = m.G0
	R = bl - 16
	m.G0 = R
	m.StepsLeft = b - 1
	au = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = au
	bm = *(*int32)(unsafe.Add(a, uint32(au+8)))
	m.StepsLeft = b - 1
	av = Fn10805(m, bm)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto W
	}
	aw = 0
X:
	m.G0 = R + 16
	m.StepsLeft = b - 1
	bp = Fn9954(m, aw)
	a = m.M
	b = m.StepsLeft
	z = bp
	goto w
W:
	bn = *(*int32)(unsafe.Add(a, uint32(av+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+32)))
	aw = bo
	goto X
x:
	A = 0
	br = m.G1
	if br == 2 {
		goto Y
	}
	I = c
	S = z
	T = A
	U = A
	V = A
	ax = A
Z:
	bC = m.G1
	if bC == 2 {
		goto aa
	}
	ay = A
ab:
	bJ = m.G1
	if bJ == 0 {
		goto ac
	}
	W = ax
ad:
	bL = m.G1
	az = 0
	if base.B2i32(bL == az)|base.B2i32(ay == az) != 0 {
		goto ae
	}
	aA = I
af:
	bO = m.G1
	if bO == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aC = 1
	bY = m.G1
	if bY == aC {
		p = c
		q = z
		r = h
		s = e
		t = aC
		goto a
	}
	X = aB
	goto y
Y:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 24
	bv = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	bx = *(*int32)(unsafe.Add(a, uint32(i)+4))
	by = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(i)+20))
	I = bw
	S = bx
	T = by
	U = bz
	V = bA
	ax = bB
	goto Z
ah:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(j))) = I
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = W
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 24
	aB = 0
	goto d
aa:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	ay = bI
	goto ab
ac:
	m.StepsLeft = b - 1
	bK = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	W = bK
	goto ad
ae:
	m.StepsLeft = b - 1
	bM = Fn4870(m, I, S, T, U, V, W)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto ah
	}
	aA = bM
	goto af
ag:
	aB = aA
	goto d
A:
	aF = 2
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+52))
	k = base.B2i32(b1 == aF)
	J = aF
	goto B
C:
	if k != 0 {
		af = J
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	goto D
E:
	aG = 0
	b5 = m.G1
	if b5 == 2 {
		goto ai
	}
	Y = 1322
	Z = c
	aa = 1323
	ab = c
	B = g
	aH = aG
aj:
	cg = m.G1
	if cg == 2 {
		goto ak
	}
	aI = aG
al:
	cn = m.G1
	if cn == 0 {
		goto am
	}
	ad = aH
an:
	cp = m.G1
	aJ = 0
	if base.B2i32(cp == aJ)|base.B2i32(aI == aJ) != 0 {
		goto ao
	}
	aK = B
ap:
	cs = m.G1
	if cs == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cC = m.G1
	if cC == 1 {
		p = c
		q = k
		r = h
		s = J
		t = 2
		goto a
	}
	ae = aL
	goto F
ai:
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 - 24
	b9 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	cb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(l)+20))
	Y = ca
	Z = cb
	aa = cc
	ab = cd
	B = ce
	aH = cf
	goto aj
ar:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ad
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 24
	aL = 0
	goto e
ak:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aI = cm
	goto al
am:
	co = m.G0
	ac = co - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = B
	ad = ac
	goto an
ao:
	m.StepsLeft = b - 1
	cq = Fn5250(m, Y, Z, aa, ab, B)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto ar
	}
	aK = cq
	goto ap
aq:
	m.G0 = ad + 16
	aL = aK
	goto e
H:
	m.StepsLeft = b - 1
	cF = Fn2113(m, c)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		p = c
		q = k
		r = h
		s = af
		t = 3
		goto a
	}
	aM = cF
	goto I
J:
	m.G0 = g + 16
	m.StepsLeft = b
	return K
K:
	m.StepsLeft = b - 1
	Fn5077(m, o, 25217657)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		p = o
		q = C
		r = D
		s = E
		t = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	cM = *(*int32)(unsafe.Add(a, _consts[20]))
	ai = cM
	goto P
Q:
	m.StepsLeft = b - 1
	Fn5036(m, ai, 25186623, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		p = ai
		q = aO
		r = aP
		s = aQ
		t = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2140(m *base.Module, l0 int32) int32 {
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
	if z == 27706148 {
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
	Fn5076(m, y, 27706148)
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
	a5 = Fn2370(m, D)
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
	Fn5077(m, n, 25221776)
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
	H = 25228925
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
	br = Fn9499(m, H)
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
	bu = Fn10566(m, I)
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
	Fn5036(m, J, 25221749, 0)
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
	K = 25228925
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
	b1 = Fn9499(m, K)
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
	b4 = Fn10566(m, L)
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
	Fn5036(m, ad, 25222811, 0)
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
func Fn2219(m *base.Module, l0 int32, l1 int32) int32 {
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
	if Y == 27706280 {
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
	Fn5076(m, f, 27706280)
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
	bO = Fn7407(m, c)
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
	ce = Fn2260(m, aa, aQ)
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
	aX = Fn4611(m)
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
	cR = *(*int32)(unsafe.Add(a, _consts[20]))
	N = cR
	goto aA
aB:
	aZ = 0
	m.StepsLeft = b - 1
	Fn5036(m, N, 25235260, aZ)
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
	cX = Fn12676(m, y)
	a = m.M
	b = m.StepsLeft
	aj = cW
	ak = cX
	goto aG
aH:
	m.StepsLeft = b - 1
	cZ = Fn9473(m, aj, y, ak, ai)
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
	Fn5077(m, s, 25181723)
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
	S = 25228925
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
	dw = Fn9499(m, S)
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
	dz = Fn10566(m, T)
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
	Fn5036(m, U, 25263504, 0)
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
	V = 25228925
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
	d6 = Fn9499(m, V)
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
	d9 = Fn10566(m, W)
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
	Fn5036(m, at, 25180777, 0)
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
func Fn2223(m *base.Module, l0 int32) int32 {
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
	if B == 27706280 {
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
	Fn5076(m, r, 27706280)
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
	bS = Fn2454(m, s, ac)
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
	aK = Fn4611(m)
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
	cp = *(*int32)(unsafe.Add(a, _consts[20]))
	J = cp
	goto au
av:
	aM = 0
	m.StepsLeft = b - 1
	Fn5036(m, J, 25235260, aM)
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
	cv = Fn12676(m, u)
	a = m.M
	b = m.StepsLeft
	aj = cu
	ak = cv
	goto aA
aB:
	m.StepsLeft = b - 1
	cx = Fn9473(m, aj, u, ak, ai)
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
	cL = Fn7602(m, v)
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
	Fn2253(m, l)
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
	Fn5077(m, o, 25181723)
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
	Q = 25228925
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
	c9 = Fn9499(m, Q)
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
	dc = Fn10566(m, R)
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
	Fn5036(m, S, 25263504, 0)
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
	T = 25228925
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
	dJ = Fn9499(m, T)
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
	dM = Fn10566(m, U)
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
	Fn5036(m, as, 25180777, 0)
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
func Fn2224(m *base.Module, l0 int32, l1 int32) int32 {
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
	if Y == 27706280 {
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
	Fn5076(m, f, 27706280)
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
	bN = Fn7407(m, c)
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
	cd = Fn2260(m, aa, aP)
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
	aW = Fn4611(m)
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
	cQ = *(*int32)(unsafe.Add(a, _consts[20]))
	N = cQ
	goto aA
aB:
	aY = 0
	m.StepsLeft = b - 1
	Fn5036(m, N, 25235260, aY)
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
	cW = Fn12676(m, y)
	a = m.M
	b = m.StepsLeft
	aj = cV
	ak = cW
	goto aG
aH:
	m.StepsLeft = b - 1
	cY = Fn9473(m, aj, y, ak, ai)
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
	Fn5077(m, s, 25181723)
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
	S = 25228925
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
	dv = Fn9499(m, S)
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
	dy = Fn10566(m, T)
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
	Fn5036(m, U, 25263504, 0)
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
	V = 25228925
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
	d5 = Fn9499(m, V)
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
	d8 = Fn10566(m, W)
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
	Fn5036(m, at, 25180777, 0)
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
func Fn2226(m *base.Module, l0 int32, l1 int32) int32 {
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
	if S == 27706280 {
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
	Fn5076(m, f, 27706280)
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
	bq = Fn7407(m, c)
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
	bQ = Fn2260(m, U, aE)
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
	ca = Fn2232(m, x)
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
	Fn5077(m, s, 25181723)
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
	L = 25228925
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
	cw = Fn9499(m, L)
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
	cz = Fn10566(m, N)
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
	Fn5036(m, O, 25263504, 0)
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
	P = 25228925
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
	c6 = Fn9499(m, P)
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
	c9 = Fn10566(m, Q)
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
	Fn5036(m, ah, 25180777, 0)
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
func Fn2251(m *base.Module, l0 int64) int32 {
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
	aD = 28480488
	aE = *(*int32)(unsafe.Add(a, _consts[26]))
	E = aE + D
	*(*int32)(unsafe.Add(a, _consts[26])) = E
	aF = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(aF) < uint32(E) {
		goto H
	}
I:
	aG = 28480524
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
func Fn2308(m *base.Module, l0 int32, l1 int32) {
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
func Fn2489(m *base.Module, l0 int32) int32 {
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
	ai = Fn2305(m, l)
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
	ap = Fn2305(m, l)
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
	Fn2242(m, c, h)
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
	ax = Fn2305(m, l)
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
	aI = 28480488
	aJ = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = aJ - x
	aK = 28480524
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
	aR = Fn2305(m, l)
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
func Fn2573(m *base.Module, l0 int32) int32 {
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
	aC = 28480488
	aD = *(*int32)(unsafe.Add(a, _consts[26]))
	C = B + aD
	*(*int32)(unsafe.Add(a, _consts[26])) = C
	aE = *(*int32)(unsafe.Add(a, _consts[30]))
	if uint32(aE) < uint32(C) {
		goto I
	}
J:
	aF = 28480524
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
func Fn2848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aw = Fn2851(m, i, j, g, o, h, p)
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
	Fn2777(m, p, h, l)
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
	aR = Fn2761(m, o, g, l, L)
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
func Fn3271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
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
	aJ = Fn2514(m, g, d)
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
	aQ = Fn2514(m, g, c)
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
	aU = Fn2514(m, g, h)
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
	r = Fn3179(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	s = Fn3179(m, c)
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
	aZ = Fn3045(m, N, y, A, B, z, q, -2)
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
func Fn3334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn2311(m, g, 25261681, e)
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
	Fn2311(m, g, 25295804, w)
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
	Fn3321(m, g, n, y, z, 0)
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
func Fn3342(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1432
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1433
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
	aG = Fn2466(m, u, d)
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
	Fn3388(m, g, f, d, e)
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1432
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1433
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	aO = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(aO)
	v = c + 4
	goto C
D:
	m.StepsLeft = b - 1
	aQ = Fn2466(m, v, f)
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
	Fn3388(m, g, d, f, e)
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
	Fn3342(m, g, w)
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
func Fn3542(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	aM = Fn2329(m, c, u, q)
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
	aS = Fn2315(m, v, d, -1, D, -1)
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
	Fn2242(m, c, d)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[21]))
	x = base.B2i32(a5 == 0)
	goto A
B:
	if x != 0 {
		X = x
		H = c
		goto H
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[29]))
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
	bc = 28480488
	bd = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = bd - G
	be = 28480524
	bf = *(*int32)(unsafe.Add(a, _consts[31]))
	V = bf - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = V
	W = V
	goto G
I:
	bh = *(*int32)(unsafe.Add(a, _consts[33]))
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
	Fn2316(m, r)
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
	Fn2311(m, O, 25167726, 0)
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
func Fn3543(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	av = Fn2260(m, e, R)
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
	aD = Fn2460(m, aA, p+8, aB, aC)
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
	aG = Fn2315(m, t, h, -1, x, -1)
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
		j = 25317133
		k = c
		goto b
	}
	W = 25213159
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
	aM = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[34])))
	j = aM
	k = i
b:
	A = j
	X = k
	goto w
G:
	j = 25271319
	k = c
	goto b
F:
	j = 25271297
	k = c
	goto b
x:
	Y = 1
	m.StepsLeft = b - 1
	Fn2400(m, d, A, -1, Y, 0)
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
func Fn3767(m *base.Module, l0 int32, l1 int32) {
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
	az = *(*int32)(unsafe.Add(a, _consts[21]))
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
	aB = *(*int32)(unsafe.Add(a, _consts[29]))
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
	aG = 28480488
	aH = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[26])) = aH - t
	aI = 28480524
	aJ = *(*int32)(unsafe.Add(a, _consts[31]))
	I = aJ - 1
	*(*int32)(unsafe.Add(a, _consts[31])) = I
	J = I
	goto q
s:
	aL = *(*int32)(unsafe.Add(a, _consts[33]))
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
func Fn3922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bN, bO, bP, bQ, bR, z, bS, bT, bU, bV, aE, A, d, q, bW, bX int32
	var bY, bZ, b0, b1, b2, e, b3, b4, aF, c, b5, aG, aH, b6, b7, b8 int32
	var b9, ca, aI, cb, cc, f, aJ, cd, ce, cf, cg, ch, ci, cj, aK, ck int32
	var cl, ac, cm, cn, ad, co, aL, aM, cp, cq, aN, aO, cr, cs, ct, cu int32
	var cv, cw, cx, aP, cy, cz, cA, aQ, cB, B, cC, cD, aR, cE, cF, cG int32
	var cH, cI, aS, cJ, cK, g, aT, cL, cM, cN, cO, cP, cQ, cR, aU, cS int32
	var cT, ae, cU, cV, af, cW, aV, aW, cX, cY, aX, aY, cZ, c0, c1, c2 int32
	var c3, c4, c5, aZ, c6, c7, c8, a0, a1, c9, p, da, C, db, D, dc int32
	var dd, de, df, dg, ag, dh, di, dj, r, a2, a3, dk, dl, dm, dn, do int32
	var dp, dq, s, dr, ds, a4, a5, h, a6, t, dt, du, dv, a7, dw, dx int32
	var ah, dy, E, dz, u, dA, dB, a8, dC, F, dD, a9, dE, G, dF, dG int32
	var dH, ai, dI, aj, dJ, dK, dL, H, I, J, dM, dN, dO, dP, dQ, dR int32
	var ak, dS, dT, dU, ba, dV, i, dW, bb, dX, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, K, d6, d7, d8, d9, ea, eb, ec, ed, bc, bd, ee, ef, be int32
	var eg, eh, ei, ej, ek, el, bf, em, en, eo, ep, eq, bg, er, bh, L int32
	var es, N, et, bi, O, eu, al, ev, ew, ex, ey, ez, am, eA, eB, eC int32
	var P, bj, bk, eD, eE, eF, eG, eH, eI, eJ, bl, eK, bm, Q, j, eL int32
	var bn, an, ao, ap, eM, bo, eN, eO, R, eP, eQ, bp, bq, br, eR, bs int32
	var eS, bt, eT, eU, eV, eW, eX, eY, aq, eZ, e0, e1, bu, e2, ar, e3 int32
	var S, e4, bv, bw, as, v, e5, w, e6, at, e7, e8, e9, fa, fb, T int32
	var fc, fd, fe, ff, U, au, av, aw, fg, fh, fi, fj, fk, fl, fm, fn int32
	var bx, by, fo, fp, bz, fq, fr, fs, ft, fu, fv, fw, V, fx, fy, fz int32
	var bA, fA, x, fB, fC, W, fD, fE, fF, fG, fH, X, fI, fJ, fK, fL int32
	var Y, ax, ay, az, fM, fN, fO, fP, fQ, fR, fS, aA, fT, fU, Z, fV int32
	var bB, bC, fW, fX, y, fY, fZ, f0, f1, aB, aC, aD, f2, f3, bD, f4 int32
	var bE, f5, bF, bG, bH, bI, bJ, f6, f7, f8, f9, ga, gb, aa, gc, gd int32
	var ge, bK, gf, bL, gg, bM, gh, k, l, n, o, gi, gj, gk, gl, gm int32
	var gn, ab, gp, gq, gr int32
	bN = m.G1
	if bN == 2 {
		goto n
	}
	aE = l0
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
	c = aE
s:
	b5 = m.G1
	aG = 0
	if base.B2i32(b5 == aG)|base.B2i32(e == aG) != 0 {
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
	bb = base.B2i32(d&1 == 0)
E:
	dX = m.G1
	if bb|dX != 0 {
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
	bv = S
	bw = e4
O:
	as = bv
	v = bw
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
	aE = bS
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
	aF = b4 - 32
	m.G0 = aF
	c = aF
	goto s
t:
	aH = 0
	b6 = m.G1
	if b6 == 2 {
		goto aa
	}
	f = A
	aJ = aH
ab:
	cd = m.G1
	if cd == 2 {
		goto ac
	}
	aK = aH
ad:
	ck = m.G1
	if ck == 0 {
		goto ae
	}
	ac = aJ
af:
	cm = m.G1
	if cm == 0 {
		goto ag
	}
	ad = ac
ah:
	co = m.G1
	aL = 0
	if base.B2i32(co == aL)|base.B2i32(aK == aL) != 0 {
		goto ai
	}
	aN = f
aj:
	aO = aN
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
	B = aQ
	goto u
aa:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 8
	ca = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(aI)))
	cc = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	f = cb
	aJ = cc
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
	aP = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = f
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ad
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 8
	aQ = 0
	goto d
ac:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	aK = cj
	goto ad
ae:
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = base.B2i32(cl&18432 == 2048)
	goto af
ag:
	if ac != 0 {
		aO = f
		goto ak
	}
	m.StepsLeft = b - 1
	cn = Fn7579(m, f)
	a = m.M
	b = m.StepsLeft
	ad = cn
	goto ah
ai:
	aM = 1
	m.StepsLeft = b - 1
	cp = Fn9480(m, ad, f, aM)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == aM {
		goto am
	}
	aN = cp
	goto aj
al:
	aQ = aO
	goto d
v:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	goto w
x:
	aR = 0
	cE = m.G1
	if cE == 2 {
		goto an
	}
	g = q
	aT = aR
ao:
	cL = m.G1
	if cL == 2 {
		goto ap
	}
	aU = aR
aq:
	cS = m.G1
	if cS == 0 {
		goto ar
	}
	ae = aT
as:
	cU = m.G1
	if cU == 0 {
		goto at
	}
	af = ae
au:
	cW = m.G1
	aV = 0
	if base.B2i32(cW == aV)|base.B2i32(aU == aV) != 0 {
		goto av
	}
	aX = g
aw:
	aY = aX
ax:
	cZ = m.G1
	if cZ == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a1 = 1
	c9 = m.G1
	if c9 == a1 {
		k = B
		l = d
		n = q
		o = a1
		goto a
	}
	p = a0
	goto y
an:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 8
	cI = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	cK = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	g = cJ
	aT = cK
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
	aZ = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = g
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = af
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 8
	a0 = 0
	goto e
ap:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aU = cR
	goto aq
ar:
	cT = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = base.B2i32(cT&18432 == 2048)
	goto as
at:
	if ae != 0 {
		aY = g
		goto ax
	}
	m.StepsLeft = b - 1
	cV = Fn7579(m, g)
	a = m.M
	b = m.StepsLeft
	af = cV
	goto au
av:
	aW = 1
	m.StepsLeft = b - 1
	cX = Fn9480(m, af, g, aW)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == aW {
		goto az
	}
	aX = cX
	goto aw
ay:
	a0 = aY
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
	a2 = D
	a3 = D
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
	h = a2
	a6 = D
	t = a3
aF:
	dt = m.G1
	if dt == 0 {
		goto aG
	}
aH:
	dv = m.G1
	a7 = 0
	if base.B2i32(dv == a7)|base.B2i32(s == a7) != 0 {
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
	i = ba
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
	a2 = di
	a3 = dj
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
	ba = 0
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
	a4 = ds - 16
	m.G0 = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(r)))
	h = a5
	a6 = base.B2i32(a5 == 0)
	t = a4
	goto aF
aG:
	if a6 != 0 {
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
	dw = Fn7622(m, h, 5, 25250441, 3377)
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
	dB = Fn9578(m, E, u)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	dC = m.G1
	if dC == a8 {
		H = u
		I = E
		J = a8
		goto b
	}
	F = dB
	goto aQ
aR:
	if F != 0 {
		ai = F
		goto aW
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[20]))
	dE = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if dE != 0 {
		aj = a9
		goto aY
	}
	G = a9
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5036(m, G, 25257808, 0)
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
	ba = ai
	goto f
aZ:
	m.StepsLeft = b - 1
	Fn5036(m, aj, 25220861, 0)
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
	bb = i
	goto E
F:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(e == 3) != 0 {
		goto a2
	}
	bh = d
a3:
	L = bh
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
	bc = 0
a7:
	if base.B2i32(d6 == 0)|base.B2i32(bc == 0) != 0 {
		goto a8
	}
	be = K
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
	bh = bg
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
	*(*int32)(unsafe.Add(a, uint32(ei))) = bd
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bf = 4
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + bf
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = K
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + bf
	bg = 0
	goto h
a6:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 4
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bc = ed
	goto a7
a8:
	bd = 0
	m.StepsLeft = b - 1
	ee = Fn7433(m, K, bd)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		goto bb
	}
	be = ee
	goto a9
ba:
	bg = be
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
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bi
	as = N
	v = bi
	goto c
L:
	al = 0
	ev = m.G1
	if ev == 2 {
		goto bc
	}
	P = O
	bj = al
	bk = al
bd:
	eD = m.G1
	if eD == 2 {
		goto be
	}
	bl = al
bf:
	eK = m.G1
	if eK == 0 {
		goto bg
	}
	Q = bj
	j = bk
bh:
	eL = m.G1
	if eL == 0 {
		goto bi
	}
	ap = Q
bj:
	eM = m.G1
	bo = 0
	if base.B2i32(eM == bo)|base.B2i32(bl == bo) != 0 {
		goto bk
	}
	R = j
bl:
	eP = m.G1
	if eP == 0 {
		goto bm
	}
	bp = ap
bn:
	bq = bp
	br = R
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
	ar = bu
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
	bj = eC
	bk = eB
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
	bu = 0
	goto i
be:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 4
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	bl = eJ
	goto bf
bg:
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = base.B2i32(bm == 0)
	j = bm
	goto bh
bi:
	if Q != 0 {
		ao = Q
		goto j
	}
	bn = j & 3
	if bn != 0 {
		ao = bn
		goto j
	}
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if an&31 == 5 {
		bq = an
		br = j
		goto bo
	}
	ao = an
j:
	ap = ao
	goto bj
bk:
	m.StepsLeft = b - 1
	eN = Fn7622(m, j, 5, 25250441, 3377)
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
	bp = eQ
	goto bn
bp:
	bs = br + 16
	if bq&8192 != 0 {
		goto br
	}
	bt = bs
bs:
	bu = bt
	goto i
br:
	eS = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = eS
	goto bs
N:
	bv = ar
	bw = L
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	w = c + 8
	goto Q
R:
	at = 0
	e7 = m.G1
	if e7 == 2 {
		goto bt
	}
	U = 1896
	au = w
	av = at
	aw = at
bu:
	fg = m.G1
	fh = m.G1
	if fh == 2 {
		goto bv
	}
	bx = at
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
	au = fd
	av = fe
	aw = ff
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
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aw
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
	fo = Fn10151(m, U, au, av, aw, by)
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
	ax = W
	ay = W
	az = W
bC:
	fM = m.G1
	if fM == 2 {
		goto bD
	}
	aA = W
bE:
	fT = m.G1
	if fT == 0 {
		goto bF
	}
	Z = Y
bG:
	fV = m.G1
	bB = 0
	if base.B2i32(fV == bB)|base.B2i32(aA == bB) != 0 {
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
	aB = ax
	aC = ay
	aD = az
bM:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(aA == 1) != 0 {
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
	ax = fL
	ay = fJ
	az = fK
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
	aA = fS
	goto bE
bF:
	if Y != 0 {
		y = Y
		goto bK
	}
	fU = *(*int32)(unsafe.Add(a, _consts[20]))
	Z = fU
	goto bG
bH:
	bC = 0
	m.StepsLeft = b - 1
	Fn5036(m, Z, 25235067, bC)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		bF = Z
		bG = ax
		bH = ay
		bI = az
		bJ = bC
		goto m
	}
	goto bI
bJ:
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	fZ = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	f0 = Fn12676(m, y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	f1 = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	aB = f0
	aC = f1
	aD = fZ
	goto bM
bN:
	m.StepsLeft = b - 1
	f3 = Fn9473(m, aD, y, aB, aC)
	a = m.M
	b = m.StepsLeft
	bD = 1
	f4 = m.G1
	if f4 == bD {
		bF = y
		bG = aB
		bH = aC
		bI = aD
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
	Fn12693(m, x)
	a = m.M
	b = m.StepsLeft
	goto X
Z:
	m.G0 = c + 32
	m.StepsLeft = b
	return bM
}
func Fn4032(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9517(m, b)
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
	Fn3957(m, b)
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
	Fn5180(m, n)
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
	bm = *(*int32)(unsafe.Add(a, _consts[20]))
	R = bm
	S = B
	goto R
S:
	m.StepsLeft = c - 1
	Fn5036(m, R, 25349837, S)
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
func Fn4075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aJ = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = aJ
	bM = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	m.StepsLeft = b - 1
	bN = Fn10781(m, bM)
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
	aK = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aK
	bQ = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	m.StepsLeft = b - 1
	aL = Fn10805(m, bQ)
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
	bT = Fn9954(m, x)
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
	ce = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	ad = ce
	goto Z
aa:
	m.StepsLeft = b - 1
	cg = Fn4870(m, z, Z, aa, ab, ac, ad)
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
	cB = Fn11033(m, r)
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
	cY = Fn10867(m, J, aq, ar, as, bb)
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
	dt = Fn10800(m, N, az, aA)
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
	Fn5210(m, aC)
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
func Fn4130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	a0 = Fn4046(m, j, k)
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
func Fn4147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.StepsLeft = b - 1
	av = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = av
	bK = *(*int32)(unsafe.Add(a, _consts[35]))
	C = av
	D = bK
	Q = P
	goto ac
ad:
	m.StepsLeft = b - 1
	bM = Fn5601(m, C, D, 4, 20)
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
	Fn10560(m, c)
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
	b8 = Fn7407(m, f)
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
	cu = *(*int32)(unsafe.Add(a, _consts[10]))
	H = cu
	I = aJ ^ o - aJ
	goto as
at:
	W = 1
	m.StepsLeft = b - 1
	cw = Fn4174(m, H, W, W)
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
	c4 = *(*int32)(unsafe.Add(a, _consts[10]))
	J = c4
	K = aX ^ r - aX
	goto aG
aH:
	ac = 1
	m.StepsLeft = b - 1
	c6 = Fn4174(m, J, ac, ac)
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
	dl = Fn7419(m, af, p)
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
func Fn4173(m *base.Module, l0 int32, l1 int32) int32 {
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
	cj = *(*int32)(unsafe.Add(a, _consts[10]))
	P = cj
	Q = aW ^ v - aW
	goto aa
ab:
	al = 1
	m.StepsLeft = b - 1
	cl = Fn4174(m, P, al, al)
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
	cU = *(*int32)(unsafe.Add(a, _consts[10]))
	T = cU
	U = be ^ y - be
	goto aq
ar:
	as = 1
	m.StepsLeft = b - 1
	cW = Fn4174(m, T, as, as)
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
	db = Fn7419(m, w, V)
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
	dw = *(*int32)(unsafe.Add(a, _consts[10]))
	X = dw
	Y = bp ^ B - bp
	goto aE
aF:
	ay = 1
	m.StepsLeft = b - 1
	dy = Fn4174(m, X, ay, ay)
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
	d6 = Fn7418(m, s, C, 3697)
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
	ed = Fn4260(m, c, C)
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
	eh = Fn7451(m, t, C)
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
func Fn4264(m *base.Module, l0 int32, l1 int32) int32 {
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
	ba = *(*int32)(unsafe.Add(a, _consts[10]))
	B = ba
	U = am
	z = am - al
	h = ak
	goto n
o:
	V = 1
	m.StepsLeft = b - 1
	bc = Fn4174(m, B, V, V)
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
	Fn7386(m, F, G, az)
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
	bH = Fn10834(m, ae, ac, af, i)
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
	Fn4259(m, e, j, p, q)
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
	b1 = Fn4193(m, K)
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
	b6 = Fn4193(m, N)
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
	cq = Fn3966(m, 2, R)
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
func Fn4523(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = 28506244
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
	x = 28507740
C:
	h = x
	goto b
A:
	h = 28506240
	goto b
z:
	h = 28506236
	goto b
B:
	x = 28506172
	goto C
g:
	switch i {
	case 0:
		j = 28506244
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
	y = 28507740
G:
	j = y
	goto c
E:
	j = 28506240
	goto c
D:
	j = 28506236
	goto c
F:
	y = 28506172
	goto G
h:
	switch k {
	case 0:
		l = 28506244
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
	z = 28507740
K:
	l = z
	goto d
I:
	l = 28506240
	goto d
H:
	l = 28506236
	goto d
J:
	z = 28506172
	goto K
i:
	switch n {
	case 0:
		o = 28506244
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
	A = 28507740
O:
	o = A
	goto e
M:
	o = 28506240
	goto e
L:
	o = 28506236
	goto e
N:
	A = 28506172
	goto O
r:
	m.StepsLeft = d - 1
	ac = Fn4489(m, e, b)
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
func Fn4694(m *base.Module, l0 int32, l1 int32) int32 {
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
	bM = Fn7407(m, n)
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
	aL = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aL
	bR = *(*int32)(unsafe.Add(a, uint32(aL+8)))
	m.StepsLeft = b - 1
	bS = Fn10781(m, bR)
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
	aM = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aM
	bV = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	m.StepsLeft = b - 1
	aN = Fn10805(m, bV)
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
	bY = Fn9954(m, J)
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
	ae = 2295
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
	cj = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	af = cj
	goto af
ag:
	m.StepsLeft = b - 1
	cl = Fn4870(m, K, ab, ac, ad, ae, af)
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
	cA = Fn8065(m)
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
	cU = Fn10849(m, N, aj, ak, al, 10, aX)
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
	do = *(*int32)(unsafe.Add(a, _consts[36]))
	an = do
	goto ax
ay:
	m.StepsLeft = b - 1
	dq = Fn3964(m, an, P)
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
	dW = Fn5602(m, bb, 20506, 16)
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
	V = 2296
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
	ew = Fn8050(m, V, au, bg, -1)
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
	bh = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = bh
	aA = C + 8
	aB = bh
	goto aX
aY:
	m.StepsLeft = b - 1
	eA = Fn11041(m, 5019, aA, az, aB)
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
	eP = *(*int32)(unsafe.Add(a, _consts[20]))
	aF = eP
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5036(m, aF, 25254413, 0)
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
func Fn4834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ab = *(*int32)(unsafe.Add(a, _consts[37]))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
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
	ae = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	if ae != 0 {
		G = c
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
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
	ah = Fn4820(m, c, i, r, s, c, B)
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
	al = *(*int32)(unsafe.Add(a, _consts[39]))
	k = al
	goto o
p:
	m.StepsLeft = b - 1
	Fn5036(m, k, 25219885, 0)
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
	aq = *(*int32)(unsafe.Add(a, _consts[39]))
	l = aq
	goto u
v:
	m.StepsLeft = b - 1
	Fn5036(m, l, 25220098, 0)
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
	av = *(*int32)(unsafe.Add(a, _consts[39]))
	n = av
	goto A
B:
	m.StepsLeft = b - 1
	Fn5036(m, n, 25219849, 0)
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
	aA = *(*int32)(unsafe.Add(a, _consts[39]))
	o = aA
	goto G
H:
	m.StepsLeft = b - 1
	Fn5036(m, o, 25357413, 0)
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
	aF = *(*int32)(unsafe.Add(a, _consts[39]))
	p = aF
	goto M
N:
	m.StepsLeft = b - 1
	Fn5036(m, p, 25220003, 0)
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
	aK = *(*int32)(unsafe.Add(a, _consts[39]))
	u = aK
	goto S
T:
	m.StepsLeft = b - 1
	Fn5036(m, u, 25219924, 0)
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
func Fn4870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	aW = *(*int32)(unsafe.Add(a, _consts[42]))
	aX = *(*int32)(unsafe.Add(a, _consts[43]))
	x = aX
	h = aW
	goto j
k:
	m.StepsLeft = b - 1
	aZ = Fn7598(m, c, x)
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
		a4 = *(*int32)(unsafe.Add(a, _consts[44]))
		z = a4
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, _consts[43]))
	j = c
	F = y
	s = a3
	G = f
	goto b
q:
	m.StepsLeft = b - 1
	a6 = Fn7598(m, c, z)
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
	a9 = *(*int32)(unsafe.Add(a, _consts[42]))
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
	C = 27747072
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
	aj = Fn11093(m)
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
	by = Fn5613(m, T, Q, R, C)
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
	bO = *(*int32)(unsafe.Add(a, _consts[45]))
	D = bO
	goto x
R:
	ao = an
	goto S
y:
	E = 0
	m.StepsLeft = b - 1
	bQ = Fn4872(m, i, c, D, E, E, E, 2, E)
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
	H = 27747072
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
	at = Fn11093(m)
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
	cg = Fn5613(m, Z, W, X, H)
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
	cx = Fn4872(m, v, j, I, J, K, L, 2, N)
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
func Fn4935(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9517(m, c)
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
	if K == 27747812 {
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
	Fn5076(m, J, 27747812)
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
	bN = Fn5798(m, Q, y, 4, P)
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
	bR = Fn7602(m, d)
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
	Fn5606(m, c, i)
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
	Fn5180(m, c)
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
	Fn5077(m, c, 25234633)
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
	cg = *(*int32)(unsafe.Add(a, _consts[20]))
	aq = cg
	goto U
V:
	m.StepsLeft = b - 1
	Fn5036(m, aq, 25234621, 0)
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
func Fn5005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if A == 27747368 {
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
	Fn5076(m, y, 27747368)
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
	aW = Fn10834(m, k, 141, S, e)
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
	bj = Fn8058(m, D, U, V, W, ak)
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
	Fn5606(m, d, g)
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
	Fn5077(m, r, 25166915)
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
func Fn5007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if z == 27747368 {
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
	Fn5076(m, x, 27747368)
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
	aV = Fn10834(m, A, 141, Q, d)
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
	bi = Fn8058(m, D, S, T, U, ak)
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
	Fn5606(m, h, f)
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
	Fn5077(m, r, 25166915)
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
func Fn5013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if C == 27747368 {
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
	Fn5076(m, B, 27747368)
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
	af = Fn3994(m, s, t)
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
	a0 = Fn7407(m, w)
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
	Fn3981(m, s, t, D)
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
	bq = *(*int32)(unsafe.Add(a, _consts[10]))
	F = bq
	G = ap ^ y - ap
	goto Y
Z:
	W = 1
	m.StepsLeft = b - 1
	bs = Fn4174(m, F, W, W)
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
	Fn3981(m, s, t, H)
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
	Fn5077(m, z, 25166915)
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
func Fn5239(m *base.Module, l0 int32, l1 int32) int32 {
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
	bE = Fn7625(m, h, 5, 25250441, 3377)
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
	bT = *(*int32)(unsafe.Add(a, _consts[46]))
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
	cc = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = cc
	C = v + 8
	D = v
	goto at
au:
	m.StepsLeft = b - 1
	ce = Fn9568(m, C)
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
	ci = Fn7613(m, Y, E, V)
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
	cN = Fn10800(m, G, ae, af)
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
	Fn5210(m, ah)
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
	dn = Fn10849(m, L, aj, ak, al, 10, aU)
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
	dD = Fn7598(m, d, O)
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
	Fn5240(m, d, P)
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
	Fn5036(m, R, 25287607, 0)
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
	Fn5036(m, as, 25287639, 0)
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
func Fn5361(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cv = *(*int32)(unsafe.Add(a, _consts[47]))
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
	cy = Fn9946(m, 25246307, 7)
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
	*(*int32)(unsafe.Add(a, _consts[47])) = ai
	goto aG
ar:
	a0 = 0
	m.StepsLeft = b - 1
	cC = Fn11015(m, f, w, a0, a0, f)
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
	cG = Fn9568(m, J)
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
	cL = Fn5397(m, K)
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
	di = Fn9578(m, Q, aq)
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
	dw = *(*int32)(unsafe.Add(a, _consts[48]))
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
	dQ = *(*int32)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	au = Fn3994(m, dQ, at)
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
	Fn5066(m, 25183959, x)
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
	d6 = Fn4598(m, n, U)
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
	es = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	et = Fn5755(m, 24)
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
	ew = Fn5602(m, z, 8199, 24)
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
	bv = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bv
	aa = bv
	goto bi
bj:
	m.StepsLeft = b - 1
	eB = Fn5601(m, aa, Z, 7, 24)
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
	eF = Fn5699(m, 0, 4)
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
	eW = Fn5394(m, C, s, c, d)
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
	Fn5066(m, 25295284, F)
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
	fm = Fn5220(m)
	a = m.M
	b = m.StepsLeft
	aK = fm
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn5245(m, aK, E)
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
	fD = *(*int32)(unsafe.Add(a, _consts[20]))
	ab = fD
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5036(m, ab, 25288294, 0)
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
	Fn5587(m)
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
func Fn5416(m *base.Module, l0 int32, l1 int32) int32 {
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
	bX = Fn4561(m, G)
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
	b0 = *(*int32)(unsafe.Add(a, _consts[14]))
	if b0 <= aG {
		Z = 0
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aG<<4)+uint32(_consts[15])))
	Z = b1
j:
	aI = Z
	goto i
w:
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[50]))
	if aK < aJ {
		H = aJ
		goto k
	}
	aL = aK & 16777215
	cd = *(*int32)(unsafe.Add(a, _consts[14]))
	if cd <= aL {
		H = 0
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aL<<4)+uint32(_consts[15])))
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
	cx = Fn9509(m, J, ab, ac, aN, 2)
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
	*(*int32)(unsafe.Add(a, _consts[51])) = 58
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
	cO = Fn12665(m, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cP = Fn12665(m, ah)
	a = m.M
	b = m.StepsLeft
	if cO == cP {
		goto m
	}
	L = A
	N = B
f:
	m.StepsLeft = b - 1
	cQ = Fn12665(m, N)
	a = m.M
	b = m.StepsLeft
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	m.StepsLeft = b - 1
	cS = Fn12665(m, cR)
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
	k = 25320173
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
	Fn12505(m)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aA
	}
	goto ay
az:
	m.StepsLeft = b - 1
	a1 = Fn12668(m, k, 61)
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
	aj = *(*int32)(unsafe.Add(a, _consts[52]))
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
	dc = Fn12678(m, k, ak, ai)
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
	dw = Fn9476(m, h, l)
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
	dB = *(*int32)(unsafe.Add(a, _consts[50]))
	R = dB
	ar = aq
	goto N
aK:
	dA = *(*int32)(unsafe.Add(a, uint32(bh)))
	aq = dA
	goto aL
O:
	m.StepsLeft = b - 1
	dD = Fn4593(m, h, R)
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
	dH = *(*int32)(unsafe.Add(a, _consts[20]))
	as = dH
	goto S
T:
	m.StepsLeft = b - 1
	Fn5036(m, as, 25175023, z)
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
func Fn5944(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	be = Fn5945(m, x)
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
	bj = *(*int32)(unsafe.Add(a, _consts[53]))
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
	bA = Fn10642(m, A, N, 2)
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
	bO = *(*int32)(unsafe.Add(a, _consts[46]))
	C = bO
	P = ay
	Q = B
	goto z
A:
	m.StepsLeft = b - 1
	Fn5036(m, C, 25194939, 0)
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
	bU = *(*int32)(unsafe.Add(a, _consts[53]))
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
	cc = Fn10662(m, S, T, U)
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
	Z = 2888
	aa = X
	ab = 2889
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
	m.StepsLeft = b - 1
	aO = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aO
	ae = aO
	af = ad
	goto ao
ap:
	m.StepsLeft = b - 1
	cL = Fn5253(m, ae, Z, aa, ab, ac)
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
func Fn6002(m *base.Module, l0 int32) int32 {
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
	aY = *(*int32)(unsafe.Add(a, _consts[36]))
	H = aY
	goto J
K:
	m.StepsLeft = b - 1
	a0 = Fn3964(m, H, q)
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
	Fn5708(m, c)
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
	Fn5708(m, c)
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
	Fn4002(m, c, K)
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
func Fn6118(m *base.Module, l0 int32, l1 int32) int32 {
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
	cL = Fn7625(m, g, 5, 25250441, 3377)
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
	c1 = *(*int32)(unsafe.Add(a, _consts[54]))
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
	a9 = *(*int32)(unsafe.Add(a, _consts[55]))
	ba = *(*int32)(unsafe.Add(a, _consts[54]))
	if ba != 0 {
		J = ba
		goto l
	}
	m.StepsLeft = b - 1
	bb = Fn11093(m)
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
	bi = *(*int32)(unsafe.Add(a, _consts[54]))
	if bi != 0 {
		au = bi
		goto m
	}
	m.StepsLeft = b - 1
	bj = Fn11093(m)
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
	Fn11437(m, av, L, aw, aw, I)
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
	bp = *(*int32)(unsafe.Add(a, _consts[52]))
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
	bw = Fn12668(m, k, bv)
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
	eb = Fn4579(m)
	a = m.M
	b = m.StepsLeft
	aL = ea
	aM = eb
	goto aQ
aR:
	m.StepsLeft = b - 1
	ed = Fn9473(m, aL, aa, aK, aM)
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
	eI = Fn3966(m, 2, ae)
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
	eY = *(*int32)(unsafe.Add(a, _consts[54]))
	if eY != 0 {
		aQ = ag
		goto g
	}
	i = *(*int32)(unsafe.Add(a, _consts[55]))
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
	Fn10052(m, i, b3)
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
	Fn10034(m, i+40)
	a = m.M
	b = m.StepsLeft
	goto a6
Y:
	m.G0 = t + 16
	m.StepsLeft = b
	return aQ
}
func Fn6125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aq = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aq
	T = aq
	U = S
	goto L
M:
	as = 0
	m.StepsLeft = b - 1
	bx = Fn10847(m, T, R, z, as)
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
	bN = Fn5930(m, c, e)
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
	bR = Fn6165(m, c, B)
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
	D = 3047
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
	ci = Fn5651(m, E)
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
	cl = Fn5257(m)
	a = m.M
	b = m.StepsLeft
	af = cl
	goto al
am:
	m.StepsLeft = b - 1
	cn = Fn10206(m, D, aa, ae, ab, 0, af)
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
func Fn6156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bl = Fn7622(m, g, 5, 25250441, 3377)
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
	bC = Fn6151(m, v, 25268613)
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
	bH = Fn6152(m, w, h)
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
	bX = Fn4032(m, i, c)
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
func Fn6288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn9517(m, c)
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
	aP = Fn6289(m, f, C, D, y)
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
	aS = *(*int32)(unsafe.Add(a, _consts[57]))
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
	aV = *(*int32)(unsafe.Add(a, _consts[57]))
	ad = *(*int32)(unsafe.Add(a, uint32(aV+20)))
	aW = *(*int32)(unsafe.Add(a, uint32(ad+ab)))
	ae = ad
	af = aW
	goto P
x:
	m.StepsLeft = b - 1
	Fn5180(m, c)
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
	a1 = *(*int32)(unsafe.Add(a, _consts[56]))
	B = a1
	goto C
D:
	m.StepsLeft = b - 1
	Fn5036(m, B, 25238149, 0)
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
	ak = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ak
	T = ak
	U = S
	goto V
W:
	m.StepsLeft = b - 1
	Fn10145(m, T)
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
	bA = *(*int32)(unsafe.Add(a, _consts[56]))
	V = bA
	goto K
L:
	m.StepsLeft = b - 1
	Fn5036(m, V, 27750368, 0)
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
func Fn6323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	bX = Fn4619(m)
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
	aF = Fn4558(m, E)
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
	b1 = *(*int32)(unsafe.Add(a, _consts[20]))
	S = b1
	ac = aG
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5036(m, S, 25275288, 0)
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
	b8 = *(*int32)(unsafe.Add(a, _consts[20]))
	af = b8
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5036(m, af, 25275497, 0)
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
	cn = Fn6328(m, N)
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
	cI = Fn7579(m, j)
	a = m.M
	b = m.StepsLeft
	al = cI
	goto aA
aB:
	aV = 1
	m.StepsLeft = b - 1
	cK = Fn9480(m, al, j, aV)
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
	cZ = Fn6358(m, I, W, Y)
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
	dl = Fn12455(m, U, ap)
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
	*(*int32)(unsafe.Add(a, _consts[51])) = ar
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
	dE = Fn6541(m, d)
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
func Fn6357(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aI, aJ, aK, aL, aM, l, aN, aO, aP, aQ, aR, c, ab, ac, ad int32
	var e, aS, aT, aU, aV, aW, aX, aY, g, aZ, a0, ae, a1, af, a2, v int32
	var d, h, a3, w, a4, ag, ah, a5, H, ai, x, I, a6, a7, y, J int32
	var a8, aj, ak, a9, ba, bb, bc, bd, K, be, bf, bg, z, L, A, bh int32
	var bi, bj, bk, bl, bm, bn, N, bo, al, bp, bq, br, am, bs, bt, an int32
	var bu, bv, bw, bx, by, bz, O, bA, bB, bC, ao, bD, ap, n, f, bE int32
	var bF, o, bG, aq, bH, bI, ar, bJ, P, bK, B, bL, Q, bM, bN, bO int32
	var bP, bQ, C, bR, bS, bT, bU, D, R, S, T, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, as, at, b3, b4, au, b5, b6, b7, b8, b9, ca, cb, E int32
	var cc, cd, ce, av, cf, p, cg, F, ch, ci, cj, aw, ck, cl, cm, cn int32
	var co, i, cp, cq, cr, cs, ct, cu, U, V, W, X, G, ax, cv, cw int32
	var cx, cy, cz, cA, cB, ay, cC, cD, Y, Z, cE, az, cF, cG, cH, cI int32
	var cJ, cK, cL, cM, cN, j, cO, cP, cQ, cR, cS, cT, aA, cU, aB, aC int32
	var aD, aE, cV, aF, aG, aH, cW, cX, aa, cY, cZ, c0, q, r, s, t int32
	var c1, c2, c3, c4, c5, c6, u, c7, c8, c9 int32
	_, _ = br, cF
	k = 0
	aI = m.G1
	if aI == 2 {
		goto h
	}
	c = l0
	ab = k
	ac = k
	ad = k
	e = k
i:
	aS = m.G1
	if aS == 2 {
		goto j
	}
	g = k
k:
	aZ = m.G1
	if aZ == 0 {
		goto l
	}
	v = ab
	d = ac
	h = ad
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	w = v
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	y = w
	J = e
q:
	a8 = m.G1
	aj = 0
	if base.B2i32(a8 == aj)|base.B2i32(g == aj) != 0 {
		goto r
	}
	ap = y
s:
	n = ap
	f = J
b:
	bE = m.G1
	if bE == 0 {
		goto t
	}
	o = n
u:
	bG = m.G1
	if o != 0 {
		goto v
	}
	aq = 1
w:
	if aq != 0 {
		goto x
	}
	B = o
y:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	p = B
A:
	cg = m.G1
	if cg != 0 {
		goto B
	}
	F = base.B2i32(10 < uint32(p))
C:
	ch = m.G1
	if ch == 0 {
		goto D
	}
E:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
c:
	cS = m.G1
	if cS == 0 {
		goto G
	}
	aB = c
H:
	aC = aB
	aD = p
	aE = F
I:
	cV = m.G1
	if cV == 0 {
		goto J
	}
	aF = aC
	aG = aD
	aH = aE
K:
	cW = m.G1
	if cW == 0 {
		goto L
	}
	aa = aF
M:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
O:
	c0 = m.G1
	if c0 == 0 {
		goto P
	}
	m.StepsLeft = b
	return
h:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 20
	aM = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = aN
	ab = aR
	ac = aO
	ad = aP
	e = aQ
	goto i
a:
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = t
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 4
	c6 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(u))) = q
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = s
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 20
	m.StepsLeft = b
	return
j:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	g = aY
	goto k
l:
	a0 = m.G0
	ae = a0 - 16
	m.G0 = ae
	a1 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	af = *(*int32)(unsafe.Add(a, uint32(a1+4)))
	a2 = *(*int32)(unsafe.Add(a, _consts[58]))
	v = base.B2i32(af == a2)
	d = af
	h = ae
	goto m
n:
	if v != 0 {
		aC = c
		aD = v
		aE = e
		goto I
	}
	w = base.B2i32(d == 0)
	goto o
p:
	if w != 0 {
		n = w
		f = e
		goto b
	}
	ag = d & 3
	if ag != 0 {
		n = ag
		f = e
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	a5 = base.B2i32(ah&31 != 11)
	if ah&31 != 11 {
		n = a5
		f = e
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if H == 0 {
		aF = c
		aG = H
		aH = e
		goto K
	}
	ai = H - -64
	x = *(*int32)(unsafe.Add(a, uint32(ai)))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = I
	a6 = base.B2i32(x == I)
	if x == I {
		n = a6
		f = x
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[59]))
	y = a7
	J = x
	goto q
r:
	ak = 0
	a9 = m.G1
	if a9 == 2 {
		goto Q
	}
	z = d
	L = y
	A = ak
R:
	bh = m.G1
	if bh == 2 {
		goto S
	}
	N = ak
T:
	bo = m.G1
	al = 0
	if base.B2i32(bo == al)|base.B2i32(N == al) != 0 {
		goto U
	}
V:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(N == 1) != 0 {
		goto W
	}
X:
	bt = m.G1
	if bt == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bD = m.G1
	if bD == 1 {
		q = c
		r = y
		s = J
		t = 0
		goto a
	}
	ap = ao
	goto s
Q:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 12
	bd = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	bf = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(K)+8))
	z = be
	L = bf
	A = bg
	goto R
e:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = an
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(O))) = z
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = A
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 12
	ao = 0
	goto d
S:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	N = bn
	goto T
U:
	m.StepsLeft = b - 1
	Fn10658(m, z)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		an = 0
		goto e
	}
	goto V
W:
	m.StepsLeft = b - 1
	br = Fn10662(m, z, L, A)
	a = m.M
	b = m.StepsLeft
	am = 1
	bs = m.G1
	if bs == am {
		an = am
		goto e
	}
	goto X
Y:
	ao = A
	goto d
t:
	bF = *(*int32)(unsafe.Add(a, _consts[60]))
	o = bF
	goto u
v:
	aq = bG
	goto w
x:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 1) != 0 {
		goto Z
	}
	P = o
aa:
	bK = m.G1
	if bK == 0 {
		goto ab
	}
ac:
	B = P
	goto y
Z:
	m.StepsLeft = b - 1
	bI = Fn9946(m, 25330257, 7)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bJ = m.G1
	if bJ == ar {
		q = c
		r = o
		s = f
		t = ar
		goto a
	}
	P = bI
	goto aa
ab:
	*(*int32)(unsafe.Add(a, _consts[60])) = P
	goto ac
z:
	Q = 0
	bM = m.G1
	if bM == 2 {
		goto ad
	}
	D = d
	R = B
	S = Q
	T = Q
ae:
	bV = m.G1
	bW = m.G1
	if bW == 2 {
		goto af
	}
	as = Q
ag:
	if base.B2i32(bV == 0)|base.B2i32(as == 0) != 0 {
		goto ah
	}
	au = D
ai:
	b5 = m.G1
	if b5 == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cf = m.G1
	if cf == 1 {
		q = c
		r = B
		s = f
		t = 2
		goto a
	}
	p = av
	goto A
ad:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 16
	bQ = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	bS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(C)+12))
	D = bR
	R = bS
	S = bT
	T = bU
	goto ae
ak:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = at
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = T
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
	av = 0
	goto f
af:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	as = b2
	goto ag
ah:
	at = 0
	m.StepsLeft = b - 1
	b3 = Fn10849(m, D, R, S, T, 10, at)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto ak
	}
	au = b3
	goto ai
aj:
	av = au
	goto f
B:
	F = f
	goto C
D:
	if F != 0 {
		goto c
	}
	if int32(1)<<(uint(p)%32)&1029 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	ci = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(h))) = ci
	goto E
F:
	aw = 0
	ck = m.G1
	if ck == 2 {
		goto al
	}
	U = 3102
	V = d
	W = 3103
	X = d
	G = h
	ax = aw
am:
	cv = m.G1
	if cv == 2 {
		goto an
	}
	ay = aw
ao:
	cC = m.G1
	if cC == 0 {
		goto ap
	}
	Z = ax
aq:
	cE = m.G1
	az = 0
	if base.B2i32(cE == az)|base.B2i32(ay == az) != 0 {
		goto ar
	}
as:
	cH = m.G1
	if cH == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cR = m.G1
	if cR == 1 {
		q = c
		r = p
		s = F
		t = 3
		goto a
	}
	goto c
al:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 24
	co = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(i)))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cs = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ct = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(i)+20))
	U = cp
	V = cq
	W = cr
	X = cs
	G = ct
	ax = cu
	goto am
au:
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = 0
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 4
	cN = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = Z
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 24
	goto g
an:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	ay = cB
	goto ao
ap:
	cD = m.G0
	Y = cD - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = G
	Z = Y
	goto aq
ar:
	m.StepsLeft = b - 1
	cF = Fn5250(m, U, V, W, X, G)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		goto au
	}
	goto as
at:
	m.G0 = Z + 16
	goto g
G:
	cT = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aA = cT + 40
	cU = 255
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(cU)
	aB = aA
	goto H
J:
	m.G0 = h + 16
	m.StepsLeft = b
	return
L:
	cX = *(*int32)(unsafe.Add(a, _consts[56]))
	aa = cX
	goto M
N:
	m.StepsLeft = b - 1
	Fn5036(m, aa, 25238149, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		q = aa
		r = aG
		s = aH
		t = 4
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6535(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, bx, by, bz, bA, bB, u, bC, bD, bE, bF, c, g, aI, h, bG int32
	var bH, bI, bJ, bK, bL, bM, e, bN, bO, T, bP, aJ, bQ, bR, U, bS int32
	var bT, v, aK, bU, V, bV, bW, bX, w, bY, W, bZ, b0, b1, b2, b3 int32
	var x, b4, b5, b6, b7, X, Y, aL, aM, b8, b9, ca, cb, cc, cd, ce int32
	var aN, cf, cg, Z, G, aa, H, ch, aO, ci, cj, I, ck, aP, cl, cm int32
	var cn, co, cp, cq, y, cr, cs, ct, cu, cv, aQ, aR, aS, z, A, B int32
	var cw, aT, cx, r, cy, cz, cA, cB, cC, s, cD, cE, cF, cG, cH, cI int32
	var d, aU, ab, aV, aW, aX, cJ, cK, cL, cM, cN, cO, cP, aY, cQ, cR int32
	var cS, aZ, a0, a1, cT, ac, a2, ad, cU, a3, a4, J, C, ae, a5, cV int32
	var cW, cX, af, cY, a6, cZ, c0, c1, a7, a8, c2, ag, a9, c3, c4, c5 int32
	var ba, c6, c7, c8, c9, da, db, dc, dd, t, de, df, dg, dh, di, bb int32
	var ah, dj, bc, bd, be, bf, ai, dk, K, dl, bg, bh, aj, dm, dn, do int32
	var bi, ak, al, dp, L, am, an, ao, dq, ap, dr, ds, dt, du, dv, aq int32
	var dw, dx, dy, i, bj, bk, dz, dA, dB, dC, dD, dE, dF, N, dG, dH int32
	var dI, dJ, O, D, dK, bl, dL, dM, E, dN, P, dO, dP, dQ, Q, dR int32
	var dS, bm, dT, ar, dU, dV, dW, as, at, au, av, dX, dY, dZ, d0, d1 int32
	var d2, aw, d3, d4, d5, d6, d7, ax, bn, bo, bp, d8, d9, ea, ay, az int32
	var eb, ec, ed, ee, ef, eg, aA, eh, ei, ej, R, aB, aC, ek, el, em int32
	var en, eo, ep, eq, aD, er, bq, es, et, aE, eu, br, ev, ew, bs, bt int32
	var ex, ey, ez, eA, eB, eC, aF, eD, eE, eF, eG, eH, j, k, l, n int32
	var o, eI, eJ, eK, eL, eM, eN, F, eO, eP, eQ int32
	var eR, p, eS, aG, eT, bu, bv, f, aH, bw, q int64
	_ = dS
	S = 0
	bx = m.G1
	if bx == 2 {
		goto i
	}
	c = l0
	p = l1
	g = l2
	aI = S
	h = S
j:
	bG = m.G1
	if bG == 2 {
		goto k
	}
	e = S
l:
	bN = m.G1
	if bN == 0 {
		goto m
	}
	T = aI
n:
	bP = m.G1
	aJ = 0
	if base.B2i32(bP == aJ)|base.B2i32(e == aJ) != 0 {
		goto o
	}
	U = T
p:
	bS = m.G1
	bT = m.G1
	if bT != 0 {
		goto q
	}
	v = base.B2i32(U < 0)
r:
	if v != 0 {
		goto s
	}
	aK = 1
t:
	if aK != 0 {
		goto u
	}
	L = c
	aH = p
	am = g
	an = v
	ao = h
v:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(e == 5) != 0 {
		goto w
	}
x:
	d7 = m.G1
	if d7 == 0 {
		goto y
	}
	ax = L
	bw = aH
	bn = am
	bo = an
	bp = ao
z:
	d8 = m.G1
	if d8 == 0 {
		goto A
	}
	ay = ax
	az = bn
B:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(e == 6) != 0 {
		goto C
	}
D:
	eH = m.G1
	if eH == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 24
	bB = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+20))
	eR = *(*int64)(unsafe.Add(a, uint32(u)+4))
	c = bC
	p = eR
	g = bD
	aI = bE
	h = bF
	goto j
a:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = o
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(F))) = j
	*(*int64)(unsafe.Add(a, uint32(F)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = n
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 24
	m.StepsLeft = b
	return 0
k:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	e = bM
	goto l
m:
	bO = 28745332
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
	T = bO
	goto n
o:
	m.StepsLeft = b - 1
	bQ = Fn6262(m, c)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = c
		q = p
		k = g
		l = T
		n = h
		o = 0
		goto a
	}
	U = bQ
	goto p
q:
	v = U
	goto r
s:
	aK = bS
	goto t
u:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(e == 1) != 0 {
		goto F
	}
G:
	bW = m.G1
	if bW == 0 {
		goto H
	}
	w = v
I:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
	f = p
K:
	cv = m.G1
	if cv == 0 {
		goto L
	}
	z = g
	A = w
	B = h
M:
	cw = m.G1
	aT = 0
	if B&base.B2i32(cw == aT) == aT {
		goto N
	}
	bf = z
	ai = A
O:
	dk = m.G1
	if dk != 0 {
		goto P
	}
	K = base.B2i32(f != 0)
Q:
	dl = m.G1
	if dl == 0 {
		goto R
	}
	aj = K
S:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(e == 4) != 0 {
		goto T
	}
	bi = c
U:
	ak = bi
	al = aj
c:
	dp = m.G1
	if dp == 0 {
		goto V
	}
	L = ak
	aH = f
	am = al
	an = ai
	ao = B
	goto v
F:
	V = 1
	m.StepsLeft = b - 1
	Fn6267(m, c, V)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == V {
		j = c
		q = p
		k = g
		l = v
		n = h
		o = V
		goto a
	}
	goto G
H:
	*(*int32)(unsafe.Add(a, _consts[51])) = 0
	bX = *(*int32)(unsafe.Add(a, uint32(c+8)))
	w = bX
	goto I
J:
	W = 0
	bZ = m.G1
	if bZ == 2 {
		goto W
	}
	X = w
	aG = p
	Y = g
	aL = W
	aM = W
X:
	b8 = m.G1
	if b8 == 2 {
		goto Y
	}
	aN = W
Z:
	cf = m.G1
	if cf == 0 {
		goto aa
	}
	G = Y
	aa = aL
	H = aM
ab:
	ch = m.G1
	aO = 0
	if base.B2i32(ch == aO)|base.B2i32(aN == aO) != 0 {
		goto ac
	}
	I = G
ad:
	ck = m.G1
	if ck == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cu = m.G1
	if cu == 1 {
		j = c
		q = p
		k = g
		l = w
		n = h
		o = 2
		goto a
	}
	f = bv
	goto K
W:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 24
	b3 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(x)))
	eS = *(*int64)(unsafe.Add(a, uint32(x)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	X = b4
	aG = eS
	Y = b5
	aL = b7
	aM = b6
	goto X
af:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = 0
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(y))) = X
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = aa
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 24
	bv = 0
	goto d
Y:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aN = ce
	goto Z
aa:
	cg = m.G0
	Z = cg - 16
	m.G0 = Z
	G = Y & 255
	aa = Z + 8
	H = Z
	goto ab
ac:
	m.StepsLeft = b - 1
	ci = Fn12466(m, X, aG, G, aa)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		goto af
	}
	I = ci
	goto ad
ae:
	if I != 0 {
		goto ag
	}
	eT = *(*int64)(unsafe.Add(a, uint32(H)+8))
	bu = eT
ah:
	m.G0 = H + 16
	bv = bu
	goto d
ag:
	if I == 76 {
		goto ai
	}
	aP = I
aj:
	*(*int32)(unsafe.Add(a, _consts[51])) = aP
	bu = -1
	goto ah
ai:
	aP = 70
	goto aj
L:
	if f < 0 {
		goto ak
	}
al:
	aR = c + 84
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	z = aR
	A = aS
	B = base.B2i32(aS == 0)
	goto M
ak:
	aQ = *(*int32)(unsafe.Add(a, _consts[51]))
	if aQ != 0 {
		ax = c
		bw = f
		bn = aQ
		bo = w
		bp = h
		goto z
	}
	goto al
N:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 3) != 0 {
		goto am
	}
an:
	di = m.G1
	if di == 0 {
		goto ao
	}
	bd = z
	be = A
ap:
	bf = bd
	ai = be
	goto O
am:
	r = 0
	cy = m.G1
	if cy == 2 {
		goto aq
	}
	d = A
	aU = r
	ab = r
	aV = r
	aW = r
	aX = r
ar:
	cJ = m.G1
	if cJ == 2 {
		goto as
	}
	aY = r
at:
	cQ = m.G1
	if cQ == 0 {
		goto au
	}
	ac = aU
	a2 = ab
	ad = aX
av:
	cU = m.G1
	if cU == 0 {
		goto aw
	}
	a3 = ac
	a4 = a2
	J = aW
ax:
	C = a3
	ae = a4
	a5 = aV
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = m.G1
	if cV == 0 {
		goto az
	}
	af = a5
aA:
	cY = m.G1
	a6 = 0
	if base.B2i32(cY == a6)|base.B2i32(aY == a6) != 0 {
		goto aB
	}
aC:
	c0 = m.G1
	if c0 == 0 {
		goto aD
	}
e:
	c4 = m.G1
	if c4 == 0 {
		goto aE
	}
f:
	dh = m.G1
	if dh == 1 {
		j = c
		q = f
		k = z
		l = A
		n = B
		o = 3
		goto a
	}
	goto an
aq:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 24
	cC = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cC)))
	cD = *(*int32)(unsafe.Add(a, uint32(s)))
	cE = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(s)+16))
	cH = *(*int32)(unsafe.Add(a, uint32(s)+20))
	cI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = cD
	aU = cI
	ab = cE
	aV = cF
	aW = cG
	aX = cH
	goto ar
aF:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ad
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 24
	goto f
as:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	aY = cP
	goto at
au:
	cR = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if cR != 0 {
		goto aG
	}
	a0 = ab
aH:
	a1 = d + 60
	cT = *(*int32)(unsafe.Add(a, uint32(a1)))
	ac = base.B2i32(cT <= 0)
	a2 = a0
	ad = a1
	goto av
aG:
	cS = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aZ = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn5800(m, cS, aZ)
	a = m.M
	b = m.StepsLeft
	a0 = aZ
	goto aH
aw:
	if ac != 0 {
		goto e
	}
	a3 = 16
	a4 = 0
	J = d + 48
	goto ax
az:
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	cX = *(*int32)(unsafe.Add(a, uint32(cW+C-16)))
	af = cX
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn10458(m, af)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		goto aF
	}
	goto aC
aD:
	c1 = *(*int32)(unsafe.Add(a, uint32(J)))
	a7 = c1 + C
	a8 = *(*int32)(unsafe.Add(a, uint32(a7-12)))
	c2 = *(*int32)(unsafe.Add(a, uint32(a7)))
	m.StepsLeft = b - 1
	Fn5800(m, a8, c2-a8)
	a = m.M
	b = m.StepsLeft
	ag = ae + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	c3 = base.B2i32(ag < a9)
	if ag < a9 {
		C = C + 24
		ae = ag
		a5 = c3
		goto ay
	}
	goto e
aE:
	c5 = *(*int32)(unsafe.Add(a, uint32(d+44)))
	ba = *(*int32)(unsafe.Add(a, uint32(d+32)))
	m.StepsLeft = b - 1
	Fn5800(m, ba, c5-ba)
	a = m.M
	b = m.StepsLeft
	c6 = *(*int32)(unsafe.Add(a, uint32(d+48)))
	c7 = *(*int32)(unsafe.Add(a, uint32(d+56)))
	m.StepsLeft = b - 1
	Fn5800(m, c6, c7*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5800(m, d, 108)
	a = m.M
	b = m.StepsLeft
	goto f
ao:
	*(*int32)(unsafe.Add(a, uint32(z))) = 0
	bb = c + 88
	ah = *(*int32)(unsafe.Add(a, uint32(bb)))
	if ah != 0 {
		goto aI
	}
aJ:
	*(*int32)(unsafe.Add(a, uint32(c+100))) = 0
	bc = c + 92
	*(*int64)(unsafe.Add(a, uint32(bc))) = 0
	bd = bc
	be = ah
	goto ap
aI:
	dj = *(*int32)(unsafe.Add(a, uint32(c+100)))
	m.StepsLeft = b - 1
	Fn5800(m, ah, dj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bb))) = 0
	goto aJ
P:
	K = bf
	goto Q
R:
	if K != 0 {
		ak = c
		al = K
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(c+14))))
	bh = base.B2i32(bg&16 == 0)
	if bg&16 == 0 {
		ak = c
		al = bh
		goto c
	}
	aj = bh
	goto S
T:
	m.StepsLeft = b - 1
	dn = Fn6541(m, c)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		j = c
		q = f
		k = aj
		l = ai
		n = B
		o = 4
		goto a
	}
	bi = dn
	goto U
V:
	m.StepsLeft = b
	return f
w:
	ap = 0
	dr = m.G1
	if dr == 2 {
		goto aK
	}
	i = L
	bj = ap
	bk = ap
aL:
	dz = m.G1
	if dz == 2 {
		goto aM
	}
	N = ap
aN:
	dG = m.G1
	if dG == 0 {
		goto aO
	}
	O = bj
	D = bk
aP:
	dK = m.G1
	bl = 0
	if base.B2i32(dK == bl)|base.B2i32(N == bl) != 0 {
		goto aQ
	}
	E = O
aR:
	dN = m.G1
	if dN != 0 {
		goto aS
	}
	P = base.B2i32(D != 64)
aT:
	dO = m.G1
	if dO == 0 {
		goto aU
	}
	Q = i
aV:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(N == 1) != 0 {
		goto aW
	}
aX:
	ar = Q
g:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(N == 2) != 0 {
		goto aY
	}
aZ:
	dW = m.G1
	if dW == 0 {
		goto a0
	}
a1:
	d6 = m.G1
	if d6 == 1 {
		j = L
		q = aH
		k = am
		l = an
		n = ao
		o = 5
		goto a
	}
	goto x
aK:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 12
	dv = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(aq)))
	dx = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	i = dw
	bj = dy
	bk = dx
	goto aL
b:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = av
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = at
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 12
	goto a1
aM:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	N = dF
	goto aN
aO:
	m.StepsLeft = b - 1
	dH = Fn5302(m)
	a = m.M
	b = m.StepsLeft
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(i+24)))
	O = dJ
	D = dI
	goto aP
aQ:
	m.StepsLeft = b - 1
	dL = Fn5172(m, 25258059, D, O)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		as = i
		at = O
		au = D
		av = 0
		goto b
	}
	E = dL
	goto aR
aS:
	P = D
	goto aT
aU:
	if P != 0 {
		ar = i
		goto g
	}
	dP = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if dP&131072 == 0 {
		ar = i
		goto g
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[61]))
	Q = dQ
	goto aV
aW:
	m.StepsLeft = b - 1
	dS = Fn10661(m, E, Q, 27)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dT = m.G1
	if dT == bm {
		as = Q
		at = E
		au = P
		av = bm
		goto b
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5210(m, E)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		as = ar
		at = E
		au = P
		av = 2
		goto b
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	d9 = *(*int32)(unsafe.Add(a, _consts[51]))
	ea = *(*int32)(unsafe.Add(a, uint32(ax+24)))
	ay = ea
	az = d9
	goto B
C:
	ec = m.G1
	if ec == 2 {
		goto a2
	}
	R = 25194456
	aB = az
	aC = ay
a3:
	ek = m.G1
	if ek == 2 {
		goto a4
	}
	aD = 0
a5:
	er = m.G1
	bq = 0
	if base.B2i32(er == bq)|base.B2i32(aD == bq) != 0 {
		goto a6
	}
	aE = R
a7:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(aD == 1) != 0 {
		goto a8
	}
a9:
	ew = m.G1
	if ew == 0 {
		goto ba
	}
bb:
	eG = m.G1
	if eG == 1 {
		j = ay
		q = bw
		k = az
		l = bo
		n = bp
		o = 6
		goto a
	}
	goto D
a2:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 12
	eg = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(eg)))
	eh = *(*int32)(unsafe.Add(a, uint32(aA)))
	ei = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ej = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	R = eh
	aB = ei
	aC = ej
	goto a3
h:
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = bt
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 4
	eC = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = bs
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aC
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 12
	goto bb
a4:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	aD = eq
	goto a5
a6:
	m.StepsLeft = b - 1
	es = Fn5172(m, R, aB, aC)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		bs = R
		bt = 0
		goto h
	}
	aE = es
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5210(m, aE)
	a = m.M
	b = m.StepsLeft
	br = 1
	ev = m.G1
	if ev == br {
		bs = aE
		bt = br
		goto h
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, _consts[37]))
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
	bE = Fn6592(m, y, u, 128)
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
	bI = Fn5254(m, 4317, d, 4316, z)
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
	*(*int32)(unsafe.Add(a, _consts[51])) = 0 - e>>1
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
	cc = Fn7433(m, A, ay)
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
	Fn10335(m, q, ac, aM)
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
	c5 = Fn10161(m, g, 3292, ae, 2)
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
func Fn6783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ba, bb, bc, bd, be, c, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var bo, bp, K, e, L, N, O, P, ay, Q, R, az, aA, bq, br, bs int32
	var bt, bu, bv, bw, r, bx, by, aB, aC, s, f, t, bz, aD, aE, aF int32
	var u, g, aG, bA, bB, bC, v, w, l, bD, aH, n, bE, bF, bG, bH int32
	var bI, h, bJ, bK, bL, bM, bN, bO, bP, S, o, T, aI, aJ, x, y int32
	var bQ, bR, bS, bT, bU, bV, bW, z, bX, bY, aK, A, B, bZ, b0, C int32
	var b1, aL, aM, b2, b3, p, b4, aN, D, b5, aO, b6, aP, b7, i, b8 int32
	var aQ, b9, aR, U, V, ca, cb, cc, W, cd, X, Y, Z, aa, ab, ce int32
	var cf, cg, ch, ci, cj, j, ck, cl, cm, aS, cn, ac, co, cp, ad, aT int32
	var ae, cq, af, E, ag, cr, aU, cs, ct, cu, cv, cw, aV, cx, cy, ah int32
	var aW, cz, cA, cB, cC, cD, cE, cF, aX, cG, cH, F, cI, ai, aj, cJ int32
	var aY, cK, cL, cM, cN, cO, cP, cQ, cR, aZ, cS, cT, cU, a0, cV, cW int32
	var ak, G, al, cX, a1, a2, q, H, am, an, cY, I, J, a3, cZ, a4 int32
	var ao, c0, ap, a5, a6, a7, c1, c2, c3, aq, c4, ar, a8, c5, a9, c6 int32
	var as, at, au, av, aw, ax, c7, c8, c9, da, db, dc, d, dd, de, df int32
	k = 0
	ba = m.G1
	if ba == 2 {
		goto f
	}
	K = l0
	e = l1
	L = l2
	N = l3
	O = l4
	P = l5
	ay = k
	Q = k
	R = k
	az = k
	aA = k
g:
	bq = m.G1
	if bq == 2 {
		goto h
	}
	r = k
i:
	bx = m.G1
	if bx == 0 {
		goto j
	}
	s = ay
	f = az
	t = aA
k:
	bz = m.G1
	if bz == 0 {
		goto l
	}
	v = s
	w = Q
	l = R
m:
	bD = m.G1
	aH = 0
	if base.B2i32(bD == aH)|base.B2i32(r == aH) != 0 {
		goto n
	}
	ac = v
o:
	co = m.G1
	if co == 0 {
		goto p
	}
	ad = ac
	aT = w
	ae = l
q:
	cq = m.G1
	if cq == 0 {
		goto r
	}
	af = ad
	E = aT
	ag = ae
s:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(r == 1) != 0 {
		goto t
	}
u:
	cW = m.G1
	if cW == 0 {
		goto v
	}
	ak = af
	G = E
	al = ag
c:
	cX = m.G1
	if cX == 0 {
		goto w
	}
	a2 = ak
x:
	q = a2
	H = G
	am = al
	an = t
y:
	cY = m.G1
	if cY == 0 {
		goto z
	}
	a6 = e
	a7 = am
A:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(r == 2) != 0 {
		goto B
	}
C:
	c3 = m.G1
	if c3 == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
f:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 44
	be = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = bf
	e = bp
	L = bg
	N = bh
	O = bi
	P = bj
	ay = bk
	Q = bl
	R = bm
	az = bn
	aA = bo
	goto g
a:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = ax
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aw
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 44
	m.StepsLeft = b
	return
h:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	r = bw
	goto i
j:
	by = m.G0
	aB = by - 16
	m.G0 = aB
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	s = base.B2i32(aC != 4)
	f = aB
	t = aC
	goto k
l:
	if s != 0 {
		ad = s
		aT = Q
		ae = R
		goto q
	}
	aD = e
	aE = 1
	aF = 4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = aF + 8
	g = aE + 2
	aG = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	if bA == 4 {
		aD = aG
		aE = g
		aF = u
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	bB = base.B2i32(uint32(g) <= 255)
	if uint32(g) <= 255 {
		ak = bB
		G = g
		al = u
		goto c
	}
	bC = base.B2i32(1073741824 <= uint32(g))
	if 1073741824 <= uint32(g) {
		af = bC
		E = g
		ag = u
		goto s
	}
	v = f + 12
	w = g
	l = u
	goto m
n:
	n = 0
	bE = m.G1
	if bE == 2 {
		goto G
	}
	S = v
	o = l
	T = 1
	aI = n
	aJ = n
	x = n
	y = n
H:
	bQ = m.G1
	if bQ == 2 {
		goto I
	}
	z = n
J:
	bX = m.G1
	if bX == 0 {
		goto K
	}
	A = aI
	B = aJ
L:
	bZ = m.G1
	if bZ == 0 {
		goto M
	}
	C = S
N:
	b1 = m.G1
	aL = 0
	if base.B2i32(b1 == aL)|base.B2i32(z == aL) != 0 {
		goto O
	}
P:
	b3 = m.G1
	if b3 == 0 {
		goto Q
	}
	p = C
R:
	b4 = m.G1
	if b4 == 0 {
		goto S
	}
	D = A
T:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(z == 1) != 0 {
		goto U
	}
	i = D
V:
	b8 = m.G1
	if b8 == 0 {
		goto W
	}
	U = x
	V = y
X:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(z == 2) != 0 {
		goto Y
	}
	W = p
Z:
	cd = m.G1
	if cd == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cn = m.G1
	if cn == 1 {
		as = e
		at = v
		au = w
		av = l
		aw = t
		ax = 0
		goto a
	}
	ac = aS
	goto o
G:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 28
	bI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = bJ
	o = bP
	T = bK
	aI = bL
	aJ = bM
	x = bN
	y = bO
	goto H
b:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ab
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aa
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 28
	aS = 0
	goto d
I:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	z = bW
	goto J
K:
	bY = m.G0
	aK = bY - 16
	m.G0 = aK
	A = base.B2i32(0 <= o)
	B = aK
	goto L
M:
	if A != 0 {
		p = S
		goto R
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[20]))
	C = b0
	goto N
O:
	aM = 0
	m.StepsLeft = b - 1
	Fn5036(m, C, 25356664, aM)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		X = C
		Y = A
		Z = x
		aa = y
		ab = aM
		goto b
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	aN = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aN
	D = aN
	goto T
U:
	aO = 0
	m.StepsLeft = b - 1
	b6 = Fn5598(m, D, aO, 32794, 1610612736, aO, 16)
	a = m.M
	b = m.StepsLeft
	aP = 1
	b7 = m.G1
	if b7 == aP {
		X = p
		Y = D
		Z = x
		aa = y
		ab = aP
		goto b
	}
	i = b6
	goto V
W:
	m.StepsLeft = b - 1
	Fn5608(m, i)
	a = m.M
	b = m.StepsLeft
	aQ = i + 12
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(b9)
	aR = i + 4
	*(*int64)(unsafe.Add(a, uint32(aR))) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	U = aQ
	V = aR
	goto X
Y:
	m.StepsLeft = b - 1
	cb = Fn5775(m, o)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		X = p
		Y = i
		Z = U
		aa = V
		ab = 2
		goto b
	}
	W = cb
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = o
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(T)
	m.G0 = B + 16
	aS = W
	goto d
p:
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	q = ac
	H = w
	am = l
	an = cp
	goto y
r:
	ak = ad
	G = 1
	al = ae
	goto c
t:
	aU = 0
	cs = m.G1
	if cs == 2 {
		goto ab
	}
	ah = E
	aW = aU
ac:
	cz = m.G1
	if cz == 2 {
		goto ad
	}
	aX = aU
ae:
	cG = m.G1
	if cG == 0 {
		goto af
	}
	ai = ah
	aj = aW
ag:
	cJ = m.G1
	aY = 0
	if base.B2i32(cJ == aY)|base.B2i32(aX == aY) != 0 {
		goto ah
	}
ai:
	cL = m.G1
	if cL == 0 {
		goto aj
	}
ak:
	a0 = 1
	cV = m.G1
	if cV == a0 {
		as = e
		at = af
		au = E
		av = ag
		aw = t
		ax = a0
		goto a
	}
	goto u
ab:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(aV)))
	cy = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	ah = cx
	aW = cy
	goto ac
al:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = 0
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ai
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aj
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 8
	goto ak
ad:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aX = cF
	goto ae
af:
	cH = m.G0
	F = cH - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F))) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 4
	cI = *(*int32)(unsafe.Add(a, _consts[20]))
	ai = cI
	aj = F
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5036(m, ai, 25349837, aj)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto al
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	a1 = f - (G<<2+15)&-16
	m.G0 = a1
	a2 = a1
	goto x
z:
	if an == 4 {
		goto am
	}
	ap = e
	a5 = am
an:
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	a6 = ap
	a7 = a5
	goto A
am:
	I = e
	J = H<<2 + q - 8
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = 4
	cZ = *(*int32)(unsafe.Add(a, uint32(I+20)))
	*(*int32)(unsafe.Add(a, uint32(J+a3))) = cZ
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	a4 = J - 8
	ao = *(*int32)(unsafe.Add(a, uint32(I+16)))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if c0 == a3 {
		I = ao
		J = a4
		goto ao
	}
	ap = ao
	a5 = a4
	goto an
B:
	m.StepsLeft = b - 1
	Fn7016(m, K, H, q, L, N, O, P)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		as = a6
		at = q
		au = H
		av = a7
		aw = an
		ax = 2
		goto a
	}
	goto C
D:
	aq = f + 12
	c4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if c4 == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(aq))) = a8
	if ar == a8 {
		goto e
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	a9 = ar + 4
	c6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int64)(unsafe.Add(a, uint32(a9))) = 0
	m.StepsLeft = b - 1
	Fn5800(m, c6, c5)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = f + 16
	goto E
}
func Fn6836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, a9, ba, bb, bc, bd, c, be, bf, bg, bh, bi, bj, bk, bl, bm int32
	var bn, bo, K, e, L, N, O, P, ay, Q, R, az, aA, bp, bq, br int32
	var bs, bt, bu, bv, r, bw, bx, aB, aC, s, f, t, by, aD, aE, aF int32
	var u, g, aG, bz, bA, bB, v, w, l, bC, aH, n, bD, bE, bF, bG int32
	var bH, h, bI, bJ, bK, bL, bM, bN, bO, S, o, T, aI, aJ, x, y int32
	var bP, bQ, bR, bS, bT, bU, bV, z, bW, bX, aK, A, B, bY, bZ, C int32
	var b0, aL, aM, b1, b2, p, b3, aN, D, b4, aO, b5, aP, b6, i, b7 int32
	var aQ, b8, aR, U, V, b9, ca, cb, W, cc, X, Y, Z, aa, ab, cd int32
	var ce, cf, cg, ch, ci, j, cj, ck, cl, aS, cm, ac, cn, co, ad, aT int32
	var ae, cp, af, E, ag, cq, aU, cr, cs, ct, cu, cv, aV, cw, cx, ah int32
	var aW, cy, cz, cA, cB, cC, cD, cE, aX, cF, cG, F, cH, ai, aj, cI int32
	var aY, cJ, cK, cL, cM, cN, cO, cP, cQ, aZ, cR, cS, cT, a0, cU, cV int32
	var ak, G, al, cW, a1, a2, q, H, am, an, cX, I, J, cY, a3, ao int32
	var cZ, ap, a4, a5, a6, c0, c1, c2, aq, c3, ar, a7, c4, a8, c5, as int32
	var at, au, av, aw, ax, c6, c7, c8, c9, da, db, d, dc, dd, de int32
	k = 0
	a9 = m.G1
	if a9 == 2 {
		goto f
	}
	K = l0
	e = l1
	L = l2
	N = l3
	O = l4
	P = l5
	ay = k
	Q = k
	R = k
	az = k
	aA = k
g:
	bp = m.G1
	if bp == 2 {
		goto h
	}
	r = k
i:
	bw = m.G1
	if bw == 0 {
		goto j
	}
	s = ay
	f = az
	t = aA
k:
	by = m.G1
	if by == 0 {
		goto l
	}
	v = s
	w = Q
	l = R
m:
	bC = m.G1
	aH = 0
	if base.B2i32(bC == aH)|base.B2i32(r == aH) != 0 {
		goto n
	}
	ac = v
o:
	cn = m.G1
	if cn == 0 {
		goto p
	}
	ad = ac
	aT = w
	ae = l
q:
	cp = m.G1
	if cp == 0 {
		goto r
	}
	af = ad
	E = aT
	ag = ae
s:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(r == 1) != 0 {
		goto t
	}
u:
	cV = m.G1
	if cV == 0 {
		goto v
	}
	ak = af
	G = E
	al = ag
c:
	cW = m.G1
	if cW == 0 {
		goto w
	}
	a2 = ak
x:
	q = a2
	H = G
	am = al
	an = t
y:
	cX = m.G1
	if cX == 0 {
		goto z
	}
	a5 = e
	a6 = am
A:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(r == 2) != 0 {
		goto B
	}
C:
	c2 = m.G1
	if c2 == 0 {
		goto D
	}
E:
	m.StepsLeft = b
	return
f:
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
	K = be
	e = bo
	L = bf
	N = bg
	O = bh
	P = bi
	ay = bj
	Q = bk
	R = bl
	az = bm
	aA = bn
	goto g
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = ax
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aw
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 44
	m.StepsLeft = b
	return
h:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	r = bv
	goto i
j:
	bx = m.G0
	aB = bx - 16
	m.G0 = aB
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	s = base.B2i32(aC != 115)
	f = aB
	t = aC
	goto k
l:
	if s != 0 {
		ad = s
		aT = Q
		ae = R
		goto q
	}
	aD = e
	aE = 1
	aF = 4
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = aF + 8
	g = aE + 2
	aG = *(*int32)(unsafe.Add(a, uint32(aD+16)))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	if bz == 115 {
		aD = aG
		aE = g
		aF = u
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	bA = base.B2i32(uint32(g) <= 255)
	if uint32(g) <= 255 {
		ak = bA
		G = g
		al = u
		goto c
	}
	bB = base.B2i32(1073741824 <= uint32(g))
	if 1073741824 <= uint32(g) {
		af = bB
		E = g
		ag = u
		goto s
	}
	v = f + 12
	w = g
	l = u
	goto m
n:
	n = 0
	bD = m.G1
	if bD == 2 {
		goto G
	}
	S = v
	o = l
	T = 1
	aI = n
	aJ = n
	x = n
	y = n
H:
	bP = m.G1
	if bP == 2 {
		goto I
	}
	z = n
J:
	bW = m.G1
	if bW == 0 {
		goto K
	}
	A = aI
	B = aJ
L:
	bY = m.G1
	if bY == 0 {
		goto M
	}
	C = S
N:
	b0 = m.G1
	aL = 0
	if base.B2i32(b0 == aL)|base.B2i32(z == aL) != 0 {
		goto O
	}
P:
	b2 = m.G1
	if b2 == 0 {
		goto Q
	}
	p = C
R:
	b3 = m.G1
	if b3 == 0 {
		goto S
	}
	D = A
T:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(z == 1) != 0 {
		goto U
	}
	i = D
V:
	b7 = m.G1
	if b7 == 0 {
		goto W
	}
	U = x
	V = y
X:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(z == 2) != 0 {
		goto Y
	}
	W = p
Z:
	cc = m.G1
	if cc == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cm = m.G1
	if cm == 1 {
		as = e
		at = v
		au = w
		av = l
		aw = t
		ax = 0
		goto a
	}
	ac = aS
	goto o
G:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 28
	bH = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(h)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	S = bI
	o = bO
	T = bJ
	aI = bK
	aJ = bL
	x = bM
	y = bN
	goto H
b:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = ab
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = aa
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 28
	aS = 0
	goto d
I:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	z = bV
	goto J
K:
	bX = m.G0
	aK = bX - 16
	m.G0 = aK
	A = base.B2i32(0 <= o)
	B = aK
	goto L
M:
	if A != 0 {
		p = S
		goto R
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[20]))
	C = bZ
	goto N
O:
	aM = 0
	m.StepsLeft = b - 1
	Fn5036(m, C, 25356664, aM)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		X = C
		Y = A
		Z = x
		aa = y
		ab = aM
		goto b
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	m.StepsLeft = b - 1
	aN = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aN
	D = aN
	goto T
U:
	aO = 0
	m.StepsLeft = b - 1
	b5 = Fn5598(m, D, aO, 32794, 1610612736, aO, 16)
	a = m.M
	b = m.StepsLeft
	aP = 1
	b6 = m.G1
	if b6 == aP {
		X = p
		Y = D
		Z = x
		aa = y
		ab = aP
		goto b
	}
	i = b5
	goto V
W:
	m.StepsLeft = b - 1
	Fn5608(m, i)
	a = m.M
	b = m.StepsLeft
	aQ = i + 12
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(aQ))) = uint8(b8)
	aR = i + 4
	*(*int64)(unsafe.Add(a, uint32(aR))) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	U = aQ
	V = aR
	goto X
Y:
	m.StepsLeft = b - 1
	ca = Fn5775(m, o)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		X = p
		Y = i
		Z = U
		aa = V
		ab = 2
		goto b
	}
	W = ca
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = o
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(T)
	m.G0 = B + 16
	aS = W
	goto d
p:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	q = ac
	H = w
	am = l
	an = co
	goto y
r:
	ak = ad
	G = 1
	al = ae
	goto c
t:
	aU = 0
	cr = m.G1
	if cr == 2 {
		goto ab
	}
	ah = E
	aW = aU
ac:
	cy = m.G1
	if cy == 2 {
		goto ad
	}
	aX = aU
ae:
	cF = m.G1
	if cF == 0 {
		goto af
	}
	ai = ah
	aj = aW
ag:
	cI = m.G1
	aY = 0
	if base.B2i32(cI == aY)|base.B2i32(aX == aY) != 0 {
		goto ah
	}
ai:
	cK = m.G1
	if cK == 0 {
		goto aj
	}
ak:
	a0 = 1
	cU = m.G1
	if cU == a0 {
		as = e
		at = af
		au = E
		av = ag
		aw = t
		ax = a0
		goto a
	}
	goto u
ab:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 8
	cv = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(aV)))
	cx = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	ah = cw
	aW = cx
	goto ac
al:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ai
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = aj
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	goto ak
ad:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	aX = cE
	goto ae
af:
	cG = m.G0
	F = cG - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F))) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 4
	cH = *(*int32)(unsafe.Add(a, _consts[20]))
	ai = cH
	aj = F
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5036(m, ai, 25349837, aj)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto al
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	a1 = f - (G<<2+15)&-16
	m.G0 = a1
	a2 = a1
	goto x
z:
	if an == 115 {
		goto am
	}
	ap = e
	a4 = am
an:
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	a5 = ap
	a6 = a4
	goto A
am:
	I = e
	J = H<<2 + q - 8
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(I+20)))
	*(*int32)(unsafe.Add(a, uint32(J+4))) = cY
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	a3 = J - 8
	ao = *(*int32)(unsafe.Add(a, uint32(I+16)))
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	if cZ == 115 {
		I = ao
		J = a3
		goto ao
	}
	ap = ao
	a4 = a3
	goto an
B:
	m.StepsLeft = b - 1
	Fn7016(m, K, H, q, L, N, O, P)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		as = a5
		at = q
		au = H
		av = a6
		aw = an
		ax = 2
		goto a
	}
	goto C
D:
	aq = f + 12
	c3 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if c3 == 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(aq))) = a7
	if ar == a7 {
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	a8 = ar + 4
	c5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(a8))) = 0
	m.StepsLeft = b - 1
	Fn5800(m, c5, c4)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = f + 16
	goto E
}
func Fn6889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bh = Fn6733(m, c, t, B, 14, V, V)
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
	bn = Fn6736(m, c, D, C, 81, X, u)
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
	bt = Fn6733(m, c, E, F, 9, aw, aw)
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
	bW = Fn7109(m, x)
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
	bY = Fn5035(m, ai, aj, G, -1, aM, ad, y)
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
	Fn5606(m, x, j)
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
	Fn5268(m, j)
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
func Fn7092(m *base.Module, l0 int32) int32 {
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
	aT = *(*int32)(unsafe.Add(a, _consts[62]))
	aU = *(*int32)(unsafe.Add(a, _consts[63]))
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
	aX = Fn9946(m, 25258613, 9)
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
	*(*int32)(unsafe.Add(a, _consts[62])) = N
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
	ai = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ai
	R = ai
	S = Q
	goto Z
aa:
	ak = 0
	m.StepsLeft = b - 1
	bk = Fn10847(m, R, P, B, ak)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[63]))
	E = bQ
	goto aj
ak:
	m.StepsLeft = b - 1
	bS = Fn5612(m, E, 4, 27756804)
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
	Fn5606(m, c, e)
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
	Fn10560(m, c)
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
	b6 = Fn8317(m, c)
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
	ck = *(*int32)(unsafe.Add(a, _consts[63]))
	cl = *(*int32)(unsafe.Add(a, _consts[64]))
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
	co = Fn9946(m, 25258613, 9)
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
	*(*int32)(unsafe.Add(a, _consts[64])) = Y
	goto aE
H:
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	goto I
J:
	aw = 1
	m.StepsLeft = b - 1
	ct = Fn10834(m, y, K, aw, t)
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
	cx = *(*int32)(unsafe.Add(a, _consts[63]))
	if cw != cx {
		L = f
		goto e
	}
	ay = i
	goto M
i:
	switch d {
	case 0:
		i = 28506244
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
	ax = 28507740
aI:
	i = ax
	goto d
aG:
	i = 28506240
	goto d
aF:
	i = 28506236
	goto d
aH:
	ax = 28506172
	goto aI
N:
	m.StepsLeft = b - 1
	cz = Fn7103(m, d)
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
func Fn7346(m *base.Module, l0 int32, l1 int32) int32 {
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
	b7 = Fn4204(m, c, aU, aV)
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
	cr = *(*int32)(unsafe.Add(a, _consts[10]))
	T = cr
	goto aa
ab:
	at = 1
	m.StepsLeft = b - 1
	ct = Fn4174(m, T, at, at)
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
	c4 = Fn4275(m, l, bh, e)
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
	c7 = Fn4193(m, aa)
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
	db = Fn7627(m, e)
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
	dg = Fn4268(m, ab, ad, ae, ac)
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
	dj = Fn4193(m, af)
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
	eu = Fn7647(m, f)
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
	bw = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bw
	dS = *(*int32)(unsafe.Add(a, _consts[35]))
	ak = bw
	al = dS
	aE = aD
	goto aX
aY:
	m.StepsLeft = b - 1
	dU = Fn5601(m, ak, al, 4, 20)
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
	Fn10560(m, g)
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
	ee = *(*int32)(unsafe.Add(a, _consts[65]))
	aH = ee
	goto O
P:
	m.StepsLeft = b - 1
	Fn5036(m, aH, 25341148, 0)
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
func Fn7389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aR, aS, aT, aU, aV, g, aW, aX, aY, aZ, a0, a1, d, p, N int32
	var ah, ai, aj, a2, a3, a4, a5, a6, a7, a8, h, a9, ba, B, bb, C int32
	var D, i, bc, ak, bd, be, bf, bg, bh, E, bi, bj, bk, bl, F, O int32
	var P, Q, bm, bn, bo, bp, bq, br, bs, bt, al, am, bu, bv, an, bw int32
	var bx, by, bz, bA, bB, bC, G, bD, bE, bF, ao, bG, c, bH, j, bI int32
	var k, bJ, bK, ap, R, bL, bM, S, bN, bO, bP, bQ, bR, q, bS, bT int32
	var bU, bV, bW, H, I, T, aq, U, bX, bY, bZ, b0, b1, b2, b3, V int32
	var b4, b5, ar, l, b6, as, b7, b8, W, b9, ca, at, au, X, cb, av int32
	var cc, cd, aw, ax, ay, az, ce, cf, cg, ch, ci, cj, r, ck, cl, cm int32
	var aA, cn, co, aB, cp, cq, aC, s, Y, cr, aD, Z, cs, aE, ct, cu int32
	var t, cv, e, f, cw, cx, J, cy, cz, cA, aa, aF, aG, cB, ab, cC int32
	var cD, cE, cF, cG, u, cH, cI, cJ, cK, cL, K, L, ac, aH, ad, cM int32
	var cN, cO, cP, cQ, cR, cS, ae, cT, cU, aI, n, cV, aJ, cW, cX, af int32
	var cY, cZ, aK, aL, ag, c0, aM, c1, c2, aN, aO, aP, aQ, c3, c4, c5 int32
	var c6, c7, c8, v, c9, da, db, dc, dd, w, x, y, z, de, df, dg int32
	var dh, di, dj, o, dk, dl, dm int32
	A = 0
	aR = m.G1
	if aR == 2 {
		goto f
	}
	d = l0
	p = l1
	N = l2
	ah = A
	ai = A
	aj = A
g:
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	h = A
i:
	a9 = m.G1
	if a9 == 0 {
		goto j
	}
	C = ah
	D = ai
	i = aj
k:
	bc = m.G1
	ak = 0
	if base.B2i32(bc == ak)|base.B2i32(h == ak) != 0 {
		goto l
	}
	c = C
m:
	bH = m.G1
	if bH != 0 {
		goto n
	}
	j = c - 2
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
q:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
s:
	co = m.G1
	if co == 0 {
		goto t
	}
	aB = j
u:
	cp = m.G1
	if cp != 0 {
		goto v
	}
	cq = *(*int32)(unsafe.Add(a, uint32(c+20)))
	aC = cq
w:
	s = aB
	Y = aC
x:
	cr = m.G1
	if cr == 0 {
		goto y
	}
	Z = Y
z:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	t = Z
B:
	cv = m.G1
	if cv == 0 {
		goto C
	}
	e = t
	f = s
a:
	cw = m.G1
	if cw == 0 {
		goto D
	}
	J = d
E:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(h == 3) != 0 {
		goto F
	}
G:
	cA = m.G1
	if cA == 0 {
		goto H
	}
	aa = J
	aF = e
	aG = f
I:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	dd = m.G1
	if dd == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 24
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aW
	p = a1
	N = aX
	ah = aY
	ai = aZ
	aj = a0
	goto g
b:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = z
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = i
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 24
	m.StepsLeft = b
	return 0
h:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	h = a8
	goto i
j:
	ba = m.G0
	B = ba - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = d
	bb = *(*int32)(unsafe.Add(a, _consts[66]))
	C = bb
	D = B + 12
	i = B
	goto k
l:
	bd = m.G1
	if bd == 2 {
		goto M
	}
	F = p
	O = C
	P = 1
	Q = D
N:
	bm = m.G1
	bn = m.G1
	if bn == 2 {
		goto O
	}
	al = 0
P:
	if base.B2i32(bm == 0)|base.B2i32(al == 0) != 0 {
		goto Q
	}
	an = F
R:
	bw = m.G1
	if bw == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bG = m.G1
	if bG == 1 {
		w = d
		x = C
		y = D
		z = 0
		goto b
	}
	c = ao
	goto m
M:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 16
	bh = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	bj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = bi
	O = bj
	P = bk
	Q = bl
	goto N
T:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = am
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 4
	bC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = Q
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 16
	ao = 0
	goto c
O:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	al = bt
	goto P
Q:
	am = 0
	m.StepsLeft = b - 1
	bu = Fn10849(m, F, O, P, Q, 10, am)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		goto T
	}
	an = bu
	goto R
S:
	ao = an
	goto c
n:
	j = D
	goto o
p:
	switch j {
	case 0, 8:
		goto q
	default:
	}
	if c == 0 {
		e = c
		f = j
		goto a
	}
	if c&3 != 0 {
		e = c
		f = j
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k&31 != 7 {
		e = c
		f = k
		goto a
	}
	if k&8192 == 0 {
		goto U
	}
	if k&4161536 != 65536 {
		e = c
		f = k
		goto a
	}
	ap = c + 12
V:
	R = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = R
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bL&32 == 0 {
		aB = R
		goto u
	}
	s = R
	Y = c + 12
	goto x
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bJ != 2 {
		e = c
		f = k
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ap = bK
	goto V
r:
	S = 0
	bN = m.G1
	if bN == 2 {
		goto W
	}
	H = d
	I = p
	T = 25269973
	aq = S
	U = S
X:
	bX = m.G1
	if bX == 2 {
		goto Y
	}
	V = S
Z:
	b4 = m.G1
	if b4 == 0 {
		goto aa
	}
	l = aq
ab:
	b6 = m.G1
	as = 0
	if base.B2i32(b6 == as)|base.B2i32(V == as) != 0 {
		goto ac
	}
	W = I
ad:
	b9 = m.G1
	if b9 == 0 {
		goto ae
	}
	au = H
	X = U
af:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(V == 1) != 0 {
		goto ag
	}
ah:
	cd = m.G1
	if cd == 0 {
		goto ai
	}
aj:
	aA = 1
	cn = m.G1
	if cn == aA {
		w = d
		x = c
		y = j
		z = aA
		goto b
	}
	goto s
W:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 20
	bR = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	bT = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	H = bS
	I = bW
	T = bT
	aq = bU
	U = bV
	goto X
d:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = az
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ay
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 20
	goto aj
Y:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	V = b3
	goto Z
aa:
	b5 = m.G0
	ar = b5 - 16
	m.G0 = ar
	l = ar
	goto ab
ac:
	m.StepsLeft = b - 1
	b7 = Fn4455(m, I)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		aw = H
		ax = I
		ay = U
		az = 0
		goto d
	}
	W = b7
	goto ad
ae:
	ca = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	at = Fn7579(m, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	au = at
	X = ca
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5036(m, X, 25207686, l)
	a = m.M
	b = m.StepsLeft
	av = 1
	cc = m.G1
	if cc == av {
		aw = au
		ax = W
		ay = X
		az = av
		goto d
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aC = c
	goto w
y:
	aD = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	Z = aD
	goto z
A:
	aE = 1
	m.StepsLeft = b - 1
	ct = Fn10834(m, s, N, aE, i)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == aE {
		w = d
		x = Z
		y = s
		z = 2
		goto b
	}
	t = ct
	goto B
C:
	if t == 2 {
		aa = d
		aF = t
		aG = s
		goto I
	}
	m.G0 = i + 16
	m.StepsLeft = b
	return t
D:
	cx = *(*int32)(unsafe.Add(a, _consts[4]))
	J = cx
	goto E
F:
	m.StepsLeft = b - 1
	Fn5036(m, J, 25302936, 0)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		w = J
		x = e
		y = f
		z = 3
		goto b
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	ab = 0
	cC = m.G1
	if cC == 2 {
		goto ak
	}
	K = aa
	L = p
	ac = 25239892
	aH = ab
	ad = ab
al:
	cM = m.G1
	if cM == 2 {
		goto am
	}
	ae = ab
an:
	cT = m.G1
	if cT == 0 {
		goto ao
	}
	n = aH
ap:
	cV = m.G1
	aJ = 0
	if base.B2i32(cV == aJ)|base.B2i32(ae == aJ) != 0 {
		goto aq
	}
	af = L
ar:
	cY = m.G1
	if cY == 0 {
		goto as
	}
	aL = K
	ag = ad
at:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(ae == 1) != 0 {
		goto au
	}
av:
	c2 = m.G1
	if c2 == 0 {
		goto aw
	}
ax:
	dc = m.G1
	if dc == 1 {
		w = aa
		x = aF
		y = aG
		z = 4
		goto b
	}
	goto K
ak:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 20
	cG = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(u)))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	K = cH
	L = cL
	ac = cI
	aH = cJ
	ad = cK
	goto al
e:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aQ
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = aP
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 20
	goto ax
am:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	ae = cS
	goto an
ao:
	cU = m.G0
	aI = cU - 16
	m.G0 = aI
	n = aI
	goto ap
aq:
	m.StepsLeft = b - 1
	cW = Fn4455(m, L)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		aN = K
		aO = L
		aP = ad
		aQ = 0
		goto e
	}
	af = cW
	goto ar
as:
	cZ = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	aK = Fn7579(m, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	aL = aK
	ag = cZ
	goto at
au:
	m.StepsLeft = b - 1
	Fn5036(m, ag, 25207686, n)
	a = m.M
	b = m.StepsLeft
	aM = 1
	c1 = m.G1
	if c1 == aM {
		aN = aL
		aO = af
		aP = ag
		aQ = aM
		goto e
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7437(m *base.Module, l0 int32, l1 int32) {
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
	ao = *(*int32)(unsafe.Add(a, _consts[67]))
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
	Fn5036(m, h, 25218087, L)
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
	at = *(*int32)(unsafe.Add(a, _consts[67]))
	i = at
	goto r
s:
	m.StepsLeft = b - 1
	Fn5036(m, i, 25218087, 0)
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
	ay = *(*int32)(unsafe.Add(a, _consts[67]))
	j = ay
	goto w
x:
	m.StepsLeft = b - 1
	Fn5036(m, j, 25368374, 0)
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
	Fn5036(m, u, 25218224, 0)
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
func Fn7503(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, a4, a5, a6, a7, a8, q, a9, ba, bb, bc, bd, r, F, as, s int32
	var at, be, bf, bg, bh, bi, bj, bk, f, bl, bm, U, bn, au, V, av int32
	var bo, bp, G, e, bq, br, W, aw, bs, ax, bt, bu, H, bv, ay, t int32
	var u, bw, az, aA, bx, by, bz, bA, bB, h, bC, bD, bE, bF, bG, bH int32
	var I, X, Y, Z, aa, aB, bI, bJ, bK, bL, bM, bN, bO, aC, bP, bQ int32
	var ab, bR, aD, bS, bT, aE, bU, bV, bW, bX, bY, bZ, b0, i, b1, b2 int32
	var b3, aF, b4, ac, b5, c, v, aG, b6, ad, b7, aH, w, J, b8, ae int32
	var aI, aJ, x, K, y, b9, ca, aK, cb, cc, aL, af, ag, ah, cd, g int32
	var aM, aN, d, aO, ce, L, cf, aP, cg, ch, z, ci, aQ, cj, ck, cl int32
	var N, cm, cn, aR, co, cp, ai, cq, aj, O, cr, A, P, Q, R, cs int32
	var aS, ak, al, aT, ct, am, cu, cv, cw, cx, cy, B, cz, cA, cB, cC int32
	var cD, S, T, an, aU, ao, cE, cF, cG, cH, cI, cJ, cK, ap, cL, cM int32
	var aV, j, cN, aW, cO, cP, aq, cQ, cR, aX, aY, ar, cS, aZ, cT, cU int32
	var a0, a1, a2, a3, cV, cW, cX, cY, cZ, c0, C, c1, c2, c3, c4, c5 int32
	var k, l, n, o, p, c6, c7, c8, c9, da, db, D, dc, dd, de int32
	_ = ca
	E = 0
	a4 = m.G1
	if a4 == 2 {
		goto e
	}
	r = l0
	F = l1
	as = E
	s = E
	at = E
f:
	be = m.G1
	if be == 2 {
		goto g
	}
	f = E
h:
	bl = m.G1
	if bl == 0 {
		goto i
	}
	G = as
	e = at
j:
	bq = m.G1
	if bq == 0 {
		goto k
	}
	t = F
	u = G
l:
	bw = m.G1
	az = 0
	if base.B2i32(bw == az)|base.B2i32(f == az) != 0 {
		goto m
	}
	ac = r
n:
	b5 = m.G1
	if b5 == 0 {
		A = ac
		P = t
		Q = u
		R = s
		goto b
	}
	c = ac
	v = t
	aG = u
o:
	b6 = m.G1
	if b6 != 0 {
		goto p
	}
	ad = c & v & 1
q:
	b7 = m.G1
	if b7 == 0 {
		goto r
	}
	aI = v
	aJ = ad
	x = s
s:
	K = aI
	y = aJ
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
v:
	cc = m.G1
	if cc == 0 {
		goto w
	}
	ag = K
	ah = y
x:
	cd = m.G1
	if cd == 0 {
		A = c
		P = ag
		Q = ah
		R = x
		goto b
	}
	g = ag
	aM = ah
	aN = x
y:
	d = aM
	aO = aN
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = m.G1
	if ce == 0 {
		goto A
	}
	L = aO
B:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	z = L
D:
	ci = m.G1
	if z != 0 {
		goto E
	}
	aQ = 1
F:
	if aQ == 0 {
		aj = d
		O = z
		goto G
	}
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 3) != 0 {
		goto H
	}
	N = z
I:
	cm = m.G1
	if cm == 0 {
		goto J
	}
K:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
	ai = d
M:
	cq = m.G1
	if cq == 0 {
		d = ai
		aO = N
		goto z
	}
	aj = ai
	O = N
G:
	cr = m.G1
	if base.B2i32(cr == 0)&base.B2i32(O == 2) != 0 {
		aS = c
		ak = g
		al = aj
		aT = O
		goto N
	}
	A = c
	P = g
	Q = aj
	R = O
b:
	cs = m.G1
	if cs == 0 {
		goto O
	}
	aS = A
	ak = P
	al = Q
	aT = R
N:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 5) != 0 {
		goto P
	}
Q:
	c5 = m.G1
	if c5 == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 20
	a8 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	ba = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = a9
	F = bd
	as = ba
	s = bb
	at = bc
	goto f
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = p
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = e
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 20
	m.StepsLeft = b
	return 0
g:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	f = bk
	goto h
i:
	bm = m.G0
	U = bm - 32
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+28)) = F
	bn = m.G0
	au = 16
	V = bn - au
	m.G0 = V
	m.StepsLeft = b - 1
	av = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = av
	bo = *(*int32)(unsafe.Add(a, uint32(av+8)))
	m.StepsLeft = b - 1
	bp = Fn10781(m, bo)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + au
	G = base.B2i32(bp != 0)
	e = U
	goto j
k:
	if G != 0 {
		c = r
		v = F
		aG = G
		goto o
	}
	br = m.G0
	W = br - 16
	m.G0 = W
	m.StepsLeft = b - 1
	aw = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aw
	bs = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	m.StepsLeft = b - 1
	ax = Fn10805(m, bs)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto S
	}
	H = 0
T:
	m.G0 = W + 16
	if H&1 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	bv = Fn9954(m, H)
	a = m.M
	b = m.StepsLeft
	ay = bv
V:
	t = e + 28
	u = ay
	goto l
S:
	bt = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+32)))
	H = bu
	goto T
U:
	ay = H<<8 | 14
	goto V
m:
	aA = 0
	bx = m.G1
	if bx == 2 {
		goto W
	}
	I = r
	X = u
	Y = 1
	Z = t
	aa = 3651
	aB = aA
X:
	bI = m.G1
	if bI == 2 {
		goto Y
	}
	aC = aA
Z:
	bP = m.G1
	if bP == 0 {
		goto aa
	}
	ab = aB
ab:
	bR = m.G1
	aD = 0
	if base.B2i32(bR == aD)|base.B2i32(aC == aD) != 0 {
		goto ac
	}
	aE = I
ad:
	bU = m.G1
	if bU == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	b4 = m.G1
	if b4 == 1 {
		k = r
		l = t
		n = u
		o = s
		p = 0
		goto a
	}
	ac = aF
	goto n
W:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 24
	bB = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(h)+20))
	I = bC
	X = bD
	Y = bE
	Z = bF
	aa = bG
	aB = bH
	goto X
af:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = 0
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ab
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 24
	aF = 0
	goto c
Y:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aC = bO
	goto Z
aa:
	m.StepsLeft = b - 1
	bQ = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	ab = bQ
	goto ab
ac:
	m.StepsLeft = b - 1
	bS = Fn4870(m, I, X, Y, Z, aa, ab)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto af
	}
	aE = bS
	goto ad
ae:
	aF = aE
	goto c
p:
	ad = aG
	goto q
r:
	if ad == 0 {
		goto ag
	}
	aH = 1
	w = c >> (uint(aH) % 32)
	J = v >> (uint(aH) % 32)
	b8 = base.B2i32(w < J)
	if w < J {
		A = c
		P = b8
		Q = w
		R = J
		goto b
	}
	ae = 1
	aI = w + ae
	aJ = w<<(uint(ae)%32) | ae
	x = J
	goto s
ag:
	g = v
	aM = c
	aN = s
	goto y
u:
	m.StepsLeft = b - 1
	ca = Fn11033(m, y)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cb = m.G1
	if cb == aK {
		k = c
		l = K
		n = y
		o = x
		p = aK
		goto a
	}
	goto v
w:
	aL = y - 2
	af = K - 1
	if x < af {
		K = af
		y = aL
		goto t
	}
	ag = af
	ah = aL
	goto x
A:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = g
	L = e + 16
	goto B
C:
	aP = 1
	m.StepsLeft = b - 1
	cg = Fn10834(m, d, 60, aP, L)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == aP {
		k = c
		l = g
		n = d
		o = L
		p = 2
		goto a
	}
	z = cg
	goto D
E:
	aQ = ci
	goto F
H:
	m.StepsLeft = b - 1
	ck = Fn11033(m, d)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		k = c
		l = g
		n = d
		o = z
		p = 3
		goto a
	}
	N = ck
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(e))) = 3
	goto K
L:
	aR = 1
	m.StepsLeft = b - 1
	co = Fn10834(m, d, 45, aR, e)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == aR {
		k = c
		l = g
		n = d
		o = N
		p = 4
		goto a
	}
	ai = co
	goto M
O:
	m.G0 = e + 32
	m.StepsLeft = b
	return A
P:
	am = 0
	cu = m.G1
	if cu == 2 {
		goto ah
	}
	S = al
	T = ak
	an = 25239892
	aU = am
	ao = am
ai:
	cE = m.G1
	if cE == 2 {
		goto aj
	}
	ap = am
ak:
	cL = m.G1
	if cL == 0 {
		goto al
	}
	j = aU
am:
	cN = m.G1
	aW = 0
	if base.B2i32(cN == aW)|base.B2i32(ap == aW) != 0 {
		goto an
	}
	aq = T
ao:
	cQ = m.G1
	if cQ == 0 {
		goto ap
	}
	aY = S
	ar = ao
aq:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(ap == 1) != 0 {
		goto ar
	}
as:
	cU = m.G1
	if cU == 0 {
		goto at
	}
au:
	c4 = m.G1
	if c4 == 1 {
		k = aS
		l = ak
		n = al
		o = aT
		p = 5
		goto a
	}
	goto Q
ah:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 20
	cy = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(B)))
	cA = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(B)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(B)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(B)+4))
	S = cz
	T = cD
	an = cA
	aU = cB
	ao = cC
	goto ai
d:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = a3
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = a2
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 20
	goto au
aj:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ap = cK
	goto ak
al:
	cM = m.G0
	aV = cM - 16
	m.G0 = aV
	j = aV
	goto am
an:
	m.StepsLeft = b - 1
	cO = Fn4455(m, T)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		a0 = S
		a1 = T
		a2 = ao
		a3 = 0
		goto d
	}
	aq = cO
	goto ao
ap:
	cR = *(*int32)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	aX = Fn7579(m, S)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	aY = aX
	ar = cR
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5036(m, ar, 25207686, j)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cT = m.G1
	if cT == aZ {
		a0 = aY
		a1 = aq
		a2 = ar
		a3 = aZ
		goto d
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7768(m *base.Module, l0 int32, l1 int32) {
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
	V = *(*int32)(unsafe.Add(a, _consts[54]))
	if V != 0 {
		x = V
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[37]))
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
		c = 25272113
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
	aP = *(*int32)(unsafe.Add(a, _consts[68]))
	if uint32(aP) <= uint32(j) {
		f = q
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[69]))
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
	if aU&1 == 0 {
		goto M
	}
	af = ae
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
	c = 25330496
	d = b
	goto a
F:
	c = 25262649
	d = b
	goto a
E:
	c = 25256457
	d = b
	goto a
D:
	c = 25239912
	d = b
	goto a
C:
	c = 25253214
	d = b
	goto a
B:
	c = 25347867
	d = b
	goto a
A:
	c = 25347868
	d = b
	goto a
z:
	c = 25335497
	d = b
	goto a
y:
	c = 25241198
	d = b
	goto a
x:
	c = 25182490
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
	aV = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = aV
	goto N
q:
	I = 0
	a1 = m.G1
	if a1 == 2 {
		goto O
	}
	s = H
	t = G
	u = 25174093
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
	bk = Fn10976(m)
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
	bo = Fn5044(m, am, s, t, u, l)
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
	br = *(*int32)(unsafe.Add(a, _consts[70]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = K
	bs = *(*int32)(unsafe.Add(a, _consts[71]))
	L = bs
	N = h + 12
	O = br
	goto Z
aa:
	P = 1
	m.StepsLeft = e - 1
	bu = Fn10953(m, O, L, P, N)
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
func Fn7774(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	al = 25208578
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
	cS = Fn6278(m, H)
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
	c1 = Fn5035(m, as, at, aq, ap, J, al, G)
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
	Fn7931(m, o, O, o, L, N)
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
	bk = 27845616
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
	aA = 25191826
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
	dV = Fn6278(m, W)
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
	d4 = Fn5035(m, aH, aI, aF, aE, Y, aA, V)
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
	aM = 25269621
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
	eN = Fn6278(m, aa)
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
	eW = Fn5035(m, aT, aU, aR, aQ, ac, aM, Z)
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
func Fn7832(m *base.Module, l0 int32, l1 int32) int32 {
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
	bl = Fn5795(m, A, B, B)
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
	Q = 25296610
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
	Fn5064(m, Q, E)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto W
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn5067(m)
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
func Fn7925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var al, a3, q, am, an, S, a4, a5, v, ao, ap, aq, T, ar, as, y int32
	var r, D, a6, a7, o, at, c, f, a8, E, a9, F, ba, au, G, bb int32
	var U, w, av, aw, ax, ay, V, az, aA, aB, W, aC, aD, bc, z, aE int32
	var aF, aG, X, Y, aH, aI, bd, Z, be, x, A, i, j, g, k, aa int32
	var ab, ac, H, bf, aJ, ad, aK, bg, aL, aM, bh, aN, bi, ae, bj, aO int32
	var af, aP, I, bk, aQ, aR, bl, s, d, J, ag, aS, K, bm, aT, bn int32
	var L, aU, bo, p, B, e, l, h, n, t, N, ah, u, bp, aV, ai int32
	var aW, bq, aX, aY, br, aZ, bs, bt, a0, bu, aj, bv, O, a1, a2, bw int32
	var ak, P, Q, R, C int32
	al = 0
	a3 = m.G0
	q = a3 - 32
	m.G0 = q
	am = 25213036
	an = *(*int32)(unsafe.Add(b, uint32(l2+4)))
	if an == -2 {
		goto r
	}
	*(*int32)(unsafe.Add(b, uint32(q))) = an
	S = 1
	a4 = *(*int32)(unsafe.Add(b, uint32(l2)))
	a5 = int32(*(*int16)(unsafe.Add(b, uint32(a4))))
	v = int32(*(*int16)(unsafe.Add(b, uint32(a5<<(uint(S)%32))+uint32(_consts[72]))))
	if v == -1250 {
		goto i
	}
	ao = (0 - v) & (v >> 31)
	ap = 162
	aq = 16979 - v
	if ap <= aq {
		goto s
	}
	T = aq
t:
	if T <= ao {
		goto i
	}
	ar = 0
	if ar < v {
		goto u
	}
	as = ar
v:
	y = ao
	r = al
	D = as << 1
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if y == 1 {
		o = r
		goto j
	}
	a6 = int32(*(*int16)(unsafe.Add(b, uint32(D)+uint32(_consts[73]))))
	if y != a6 {
		o = r
		goto j
	}
	a7 = int32(*(*uint16)(unsafe.Add(b, uint32(D)+uint32(_consts[74]))))
	if a7 == 64666 {
		o = r
		goto j
	}
	if r == 4 {
		goto x
	}
	*(*int32)(unsafe.Add(b, uint32(q|4+r<<2))) = y
	o = r + 1
j:
	at = y + 1
	if at < T {
		y = at
		r = o
		D = D + 2
		goto w
	}
	switch o + 2 {
	case 0:
		C = o
		goto d
	default:
	case 2:
		goto i
	}
	switch o + 3 {
	case 0:
		C = -2
		goto d
	default:
		c = am
		f = o + 1
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto A
	case 7:
		goto B
	}
a:
	if c&3 == 0 {
		w = c
		goto e
	}
	a8 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	if a8 == 0 {
		goto C
	}
	E = c + 1
	if E&3 == 0 {
		w = E
		goto e
	}
	a9 = int32(*(*uint8)(unsafe.Add(b, uint32(E))))
	if a9 == 0 {
		z = E
		goto f
	}
	F = c + 2
	if F&3 == 0 {
		w = F
		goto e
	}
	ba = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	if ba == 0 {
		z = F
		goto f
	}
	au = 3
	G = c + au
	if G&au == 0 {
		w = G
		goto e
	}
	bb = int32(*(*uint8)(unsafe.Add(b, uint32(G))))
	if bb == 0 {
		z = G
		goto f
	}
	U = c + 4
	if U&3 != 0 {
		z = U
		goto f
	}
	w = U
e:
	av = w - 5
	aw = w - 4
D:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ax = 4
	ay = av + ax
	V = aw + ax
	az = *(*int32)(unsafe.Add(b, uint32(V)))
	aA = -2139062144
	if (16843008-az|az)&aA == aA {
		av = ay
		aw = V
		goto D
	}
	aB = ay
	W = V
E:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aC = 1
	aD = aB + aC
	bc = int32(*(*uint8)(unsafe.Add(b, uint32(W))))
	if bc != 0 {
		aB = aD
		W = W + aC
		goto E
	}
	z = aD
f:
	aE = z - c
F:
	aF = 1
	aG = aE - f<<(uint(aF)%32) + aF
	if f <= 0 {
		goto G
	}
	X = aG
	Y = q
	aH = f
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aI = 0
	bd = *(*int32)(unsafe.Add(b, uint32(Y)))
	Z = *(*int32)(unsafe.Add(b, uint32(bd<<2)+uint32(_consts[75])))
	be = int32(*(*uint8)(unsafe.Add(b, uint32(Z))))
	if be != 34 {
		goto b
	}
	A = aI
	j = aI
	k = Z
	x = A
	i = j
	g = k
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = g + 1
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(aa))))
	switch ab - 34 {
	case 0:
		goto I
	case 1, 2, 3, 4, 6, 7, 8, 9:
		ae = aa
		goto k
	case 5:
		goto J
	case 10:
		goto b
	default:
	}
	if ab == 92 {
		goto K
	}
	if ab != 0 {
		ae = aa
		goto k
	}
b:
	m.StepsLeft = a - 1
	bj = Fn12676(m, Z)
	b = m.M
	a = m.StepsLeft
	aO = bj
L:
	af = aO + X
	if X <= af {
		goto M
	}
	C = -2
d:
	m.G0 = q + 32
	m.StepsLeft = a
	return C
r:
	c = am
	f = al
	goto a
i:
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = -2
	c = 25203736
	f = S
	goto a
s:
	T = ap
	goto t
u:
	as = v
	goto v
x:
	c = 25203736
	f = S
	goto a
B:
	c = 25202172
	f = 5
	goto a
A:
	c = 25202232
	f = 4
	goto a
z:
	c = 25202286
	f = 3
	goto a
y:
	c = 25203029
	f = 2
	goto a
C:
	aE = 0
	goto F
o:
	bk = *(*int32)(unsafe.Add(b, uint32(l0)))
	if bk < I {
		goto N
	}
	bl = *(*int32)(unsafe.Add(b, uint32(l1)))
	s = 0
	d = bl
	J = c
O:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(J))))
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(ag)
	if ag != 37 {
		goto P
	}
	K = 1
	bm = int32(*(*uint8)(unsafe.Add(b, uint32(J+K))))
	if bm != 115 {
		P = s
		Q = K
		R = K
		goto l
	}
	if f <= s {
		P = s
		Q = K
		R = 1
		goto l
	}
	aT = 2
	bn = *(*int32)(unsafe.Add(b, uint32(q+s<<(uint(aT)%32))))
	L = *(*int32)(unsafe.Add(b, uint32(bn<<(uint(aT)%32))+uint32(_consts[75])))
	aU = 0
	bo = int32(*(*uint8)(unsafe.Add(b, uint32(L))))
	if bo != 34 {
		goto c
	}
	B = aU
	l = aU
	n = L
	p = B
	e = l
	h = n
h:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	t = h + 1
	N = int32(*(*uint8)(unsafe.Add(b, uint32(t))))
	switch N - 34 {
	case 0:
		goto Q
	case 1, 2, 3, 4, 6, 7, 8, 9:
		aj = t
		goto m
	case 5:
		goto R
	case 10:
		goto c
	default:
	}
	if N == 92 {
		goto S
	}
	if N != 0 {
		aj = t
		goto m
	}
c:
	if d != 0 {
		goto T
	}
	m.StepsLeft = a - 1
	bw = Fn12676(m, L)
	b = m.M
	a = m.StepsLeft
	ak = bw
p:
	P = s + 1
	Q = ak
	R = 2
l:
	s = P
	d = d + Q
	J = R + J
	goto O
G:
	I = aG
	goto o
I:
	aO = i
	goto L
k:
	j = i + 1
	k = ae
	i = j
	g = k
	goto g
K:
	aN = g + 2
	bi = int32(*(*uint8)(unsafe.Add(b, uint32(aN))))
	if bi != 92 {
		goto b
	}
	ae = aN
	goto k
J:
	if x == 0 {
		goto U
	}
	aJ = g + 2
	ad = 0
V:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aK = ad + 1
	bg = int32(*(*uint8)(unsafe.Add(b, uint32(ad+aJ))))
	if bg == 39 {
		ad = aK
		goto V
	}
	if x == aK {
		goto W
	}
	aL = int32(*(*uint8)(unsafe.Add(b, uint32(aJ))))
	if aL == 0 {
		goto b
	}
	if aL == 39 {
		goto b
	}
	aM = g + 3
	bh = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if bh != 39 {
		goto b
	}
	j = i + 3
	k = aM
	i = j
	g = k
	goto g
U:
	ac = 0
X:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	H = ac + 1
	bf = int32(*(*uint8)(unsafe.Add(b, uint32(ac+g+2))))
	if bf == 39 {
		ac = H
		goto X
	}
	A = H
	j = H + i
	k = H + g
	x = A
	i = j
	g = k
	goto g
W:
	A = 0
	j = x + i
	k = x + g
	x = A
	i = j
	g = k
	goto g
M:
	aP = aH - 1
	if aP != 0 {
		X = af
		Y = Y + 4
		aH = aP
		goto H
	}
	I = af
	goto o
N:
	aQ = I << 1
	if aQ < I {
		goto Y
	}
	aR = aQ
Z:
	*(*int32)(unsafe.Add(b, uint32(l0))) = aR
	C = -1
	goto d
Y:
	aR = 2147483647
	goto Z
P:
	aS = 1
	if ag != 0 {
		P = s
		Q = aS
		R = aS
		goto l
	}
	C = 0
	goto d
Q:
	if d != 0 {
		goto aa
	}
ab:
	ak = e
	goto p
m:
	if d != 0 {
		goto ac
	}
ad:
	l = e + 1
	n = aj
	e = l
	h = n
	goto h
S:
	a0 = h + 2
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(a0))))
	if bu != 92 {
		goto c
	}
	aj = a0
	goto m
R:
	if p == 0 {
		goto ae
	}
	aV = h + 2
	ai = 0
af:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aW = ai + 1
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(ai+aV))))
	if bq == 39 {
		ai = aW
		goto af
	}
	if p == aW {
		goto ag
	}
	aX = int32(*(*uint8)(unsafe.Add(b, uint32(aV))))
	if aX == 0 {
		goto c
	}
	if aX == 39 {
		goto c
	}
	aY = h + 3
	br = int32(*(*uint8)(unsafe.Add(b, uint32(aY))))
	if br != 39 {
		goto c
	}
	if d != 0 {
		goto ah
	}
ai:
	l = e + 3
	n = aY
	e = l
	h = n
	goto h
ae:
	ah = 0
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = ah + 1
	bp = int32(*(*uint8)(unsafe.Add(b, uint32(ah+h+2))))
	if bp == 39 {
		ah = u
		goto aj
	}
	if d == 0 {
		goto n
	}
	if u == 0 {
		goto n
	}
	if u == 0 {
		goto n
	}
	base.MemoryCopy(m, d+e, t, u)
n:
	B = u
	l = u + e
	n = u + h
	p = B
	e = l
	h = n
	goto h
ag:
	if d == 0 {
		goto q
	}
	if p == 0 {
		goto q
	}
	base.MemoryCopy(m, d+e, t, p)
q:
	B = 0
	l = p + e
	n = p + h
	p = B
	e = l
	h = n
	goto h
ah:
	aZ = d + e
	bs = int32(*(*uint8)(unsafe.Add(b, uint32(t)+2)))
	*(*uint8)(unsafe.Add(b, uint32(aZ)+2)) = uint8(bs)
	bt = int32(*(*uint16)(unsafe.Add(b, uint32(t))))
	*(*uint16)(unsafe.Add(b, uint32(aZ))) = uint16(bt)
	goto ai
ac:
	*(*uint8)(unsafe.Add(b, uint32(d+e))) = uint8(N)
	goto ad
aa:
	bv = 0
	*(*uint8)(unsafe.Add(b, uint32(d+e))) = uint8(bv)
	goto ab
T:
	O = 0
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a1 = int32(*(*uint8)(unsafe.Add(b, uint32(L+O))))
	*(*uint8)(unsafe.Add(b, uint32(d+O))) = uint8(a1)
	a2 = O + 1
	if a1 != 0 {
		O = a2
		goto ak
	}
	ak = a2 - 1
	goto p
}
func Fn8070(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bc, bd, be, bf, bg, n, bh, bi, bj, bk, bl, e, f, Y, Z int32
	var aa, bm, bn, bo, bp, bq, br, bs, B, bt, ab, o, t, bu, ac, C int32
	var bv, ad, ae, af, ag, p, u, bw, ah, D, bx, ai, E, F, aj, c int32
	var by, ak, al, am, bz, bA, G, bB, bC, H, I, an, ao, ap, g, h int32
	var aq, J, bD, bE, ar, bF, bG, as, at, bH, au, K, bI, bJ, bK, bL int32
	var bM, L, bN, bO, bP, q, av, aw, bQ, bR, bS, bT, bU, bV, bW, ax int32
	var bX, ay, bY, bZ, az, b0, N, v, b1, b2, O, b3, aA, b4, b5, aB int32
	var aC, b6, b7, b8, b9, ca, cb, cc, P, cd, ce, cf, aD, cg, i, ch int32
	var Q, ci, cj, ck, cl, cm, R, cn, co, cp, r, aE, aF, cq, cr, cs int32
	var ct, cu, cv, cw, aG, cx, aH, cy, cz, aI, cA, S, w, cB, cC, T int32
	var cD, aJ, cE, cF, aK, aL, cG, cH, cI, cJ, cK, cL, cM, U, cN, cO int32
	var cP, aM, aN, cQ, j, cR, aO, x, cS, y, aP, z, cT, aQ, V, cU int32
	var aR, cV, cW, aS, cX, cY, aT, cZ, c0, aU, c1, W, X, A, c2, aV int32
	var aW, c3, aX, aY, aZ, k, c4, a0, c5, c6, c7, a1, c8, c9, a2, a3 int32
	var a4, a5, a6, da, a7, db, dc, dd, a8, de, df, dg, a9, d, dh, ba int32
	var bb, di, dj, dk, dl, dm, dn, s, do, dp, dq int32
	var dr, ds, dt, du int64
	l = 0
	bc = m.G1
	if bc == 2 {
		goto n
	}
	e = l0
	f = l1
	Y = l
	Z = l
	aa = l
o:
	bm = m.G1
	if bm == 2 {
		goto p
	}
	B = l
q:
	bt = m.G1
	if bt == 0 {
		goto r
	}
	F = Y
	aj = Z
	c = aa
s:
	by = m.G1
	if by == 0 {
		goto t
	}
	g = F
	h = aj
	aq = l
	J = l
u:
	bD = m.G1
	bE = m.G1
	if bE != 0 {
		goto v
	}
	switch aq {
	case 0:
		goto w
	case 1:
		goto f
	case 2:
		goto g
	case 3:
		goto h
	default:
	}
b:
	dg = m.G1
	if dg != 0 {
		goto x
	}
	a9 = 6
y:
	d = a9
a:
	dh = m.G1
	if dh == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 20
	bg = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	bi = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(n)+16))
	e = bh
	f = bi
	Y = bj
	Z = bk
	aa = bl
	goto o
i:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bb
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = c
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 20
	m.StepsLeft = b
	return 0
p:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	B = bs
	goto q
r:
	if e == 0 {
		goto j
	}
	if e&3 != 0 {
		goto j
	}
	o = e + 4
d:
	t = *(*int32)(unsafe.Add(a, uint32(o)))
	if t == 0 {
		goto A
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if bu&8220 != 0 {
		goto B
	}
	ad = t
C:
	ae = ad
D:
	af = 0
	if f == af {
		goto k
	}
	if f&3 != 0 {
		goto k
	}
	p = f + 4
e:
	u = *(*int32)(unsafe.Add(a, uint32(p)))
	if u == 0 {
		goto E
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if bw&8220 != 0 {
		goto F
	}
	ai = u
G:
	E = ai
H:
	F = base.B2i32(ae != E)
	aj = E
	c = af
	goto s
j:
	switch e {
	case 0:
		o = 28506244
		goto d
	default:
	case 2:
		goto I
	case 6:
		goto J
	}
	if e&1 != 0 {
		goto K
	}
	ab = 28507740
L:
	o = ab
	goto d
J:
	o = 28506240
	goto d
I:
	o = 28506236
	goto d
K:
	ab = 28506172
	goto L
A:
	ae = 0
	goto D
B:
	ac = t
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(ac+20)))
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	if bv&8220 != 0 {
		ac = C
		goto M
	}
	ad = C
	goto C
k:
	switch f {
	case 0:
		p = 28506244
		goto e
	default:
	case 2:
		goto N
	case 6:
		goto O
	}
	if f&1 != 0 {
		goto P
	}
	ag = 28507740
Q:
	p = ag
	goto e
O:
	p = 28506240
	goto e
N:
	p = 28506236
	goto e
P:
	ag = 28506172
	goto Q
E:
	E = 0
	goto H
F:
	ah = u
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(ah+20)))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if bx&8220 != 0 {
		ah = D
		goto R
	}
	ai = D
	goto G
t:
	if F != 0 {
		d = c
		goto a
	}
	ak = 20
	al = e + ak
	am = f + ak
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if bz&1 == 0 {
		goto S
	}
	G = al
T:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(f+16))))
	if bB&1 == 0 {
		goto U
	}
	H = am
V:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if (I^an)&2816 != 0 {
		d = c
		goto a
	}
	ao = 255
	ap = I & ao
	if an&ao != ap {
		d = c
		goto a
	}
	g = G
	h = H
	aq = ap
	J = I
	goto u
S:
	bA = *(*int32)(unsafe.Add(a, uint32(al)))
	G = bA
	goto T
U:
	bC = *(*int32)(unsafe.Add(a, uint32(am)))
	H = bC
	goto V
g:
	dd = m.G1
	if dd == 0 {
		goto W
	}
X:
	goto b
h:
	da = m.G1
	if da == 0 {
		goto Y
	}
	goto g
f:
	c7 = m.G1
	if c7 == 0 {
		goto Z
	}
	goto h
v:
	as = J
aa:
	if as != 0 {
		goto ab
	}
	at = 1
ac:
	if at != 0 {
		goto ad
	}
ae:
	c4 = m.G1
	if c4 == 0 {
		goto af
	}
	goto f
w:
	ar = 8
	bF = *(*int32)(unsafe.Add(a, uint32(g+ar)))
	bG = *(*int32)(unsafe.Add(a, uint32(h+ar)))
	if bF != bG {
		d = c
		goto a
	}
	as = base.B2i32(J&2048 == 0)
	goto aa
ab:
	at = bD
	goto ac
ad:
	bH = m.G1
	au = 0
	if base.B2i32(bH == au)|base.B2i32(B == au) != 0 {
		goto ag
	}
	i = e
ah:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(B == 1) != 0 {
		goto ai
	}
	j = f
aj:
	cR = m.G1
	if cR == 0 {
		goto ak
	}
	goto ae
ag:
	K = 0
	bI = m.G1
	if bI == 2 {
		goto al
	}
	q = e
	av = K
	aw = K
am:
	bQ = m.G1
	if bQ == 2 {
		goto an
	}
	ax = K
ao:
	bX = m.G1
	if bX == 0 {
		goto ap
	}
	N = av
	v = aw
aq:
	b1 = m.G1
	if b1 == 0 {
		goto ar
	}
	O = N
as:
	b3 = m.G1
	aA = 0
	if base.B2i32(b3 == aA)|base.B2i32(ax == aA) != 0 {
		goto at
	}
	aB = v
au:
	aC = aB
av:
	b6 = m.G1
	if b6 == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cg = m.G1
	if cg == 1 {
		ba = e
		bb = 0
		goto i
	}
	i = aD
	goto ah
al:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 12
	bM = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	bO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(L)+8))
	q = bN
	av = bO
	aw = bP
	goto am
ax:
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 4
	cc = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = v
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 12
	aD = 0
	goto l
an:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	ax = bW
	goto ao
ap:
	ay = q + 20
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(q+16))))
	if bY&1 != 0 {
		goto ay
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	az = bZ
az:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+1)))
	N = base.B2i32(b0&8 == 0)
	v = 2
	goto aq
ay:
	az = ay
	goto az
ar:
	if N != 0 {
		aC = v
		goto av
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[76]))
	O = b2
	goto as
at:
	m.StepsLeft = b - 1
	b4 = Fn10645(m, q, O)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		goto ax
	}
	aB = b4
	goto au
aw:
	aD = aC
	goto l
ai:
	Q = 0
	ci = m.G1
	if ci == 2 {
		goto aA
	}
	r = f
	aE = Q
	aF = Q
aB:
	cq = m.G1
	if cq == 2 {
		goto aC
	}
	aG = Q
aD:
	cx = m.G1
	if cx == 0 {
		goto aE
	}
	S = aE
	w = aF
aF:
	cB = m.G1
	if cB == 0 {
		goto aG
	}
	T = S
aH:
	cD = m.G1
	aJ = 0
	if base.B2i32(cD == aJ)|base.B2i32(aG == aJ) != 0 {
		goto aI
	}
	aK = w
aJ:
	aL = aK
aK:
	cG = m.G1
	if cG == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aN = 1
	cQ = m.G1
	if cQ == aN {
		ba = i
		bb = aN
		goto i
	}
	j = aM
	goto aj
aA:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 12
	cm = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(R)))
	co = *(*int32)(unsafe.Add(a, uint32(R)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(R)+8))
	r = cn
	aE = co
	aF = cp
	goto aB
aM:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(U))) = r
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = w
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	aM = 0
	goto m
aC:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aG = cw
	goto aD
aE:
	aH = r + 20
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(r+16))))
	if cy&1 != 0 {
		goto aN
	}
	cz = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cz
aO:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+1)))
	S = base.B2i32(cA&8 == 0)
	w = 2
	goto aF
aN:
	aI = aH
	goto aO
aG:
	if S != 0 {
		aL = w
		goto aK
	}
	cC = *(*int32)(unsafe.Add(a, _consts[76]))
	T = cC
	goto aH
aI:
	m.StepsLeft = b - 1
	cE = Fn10645(m, r, T)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		goto aM
	}
	aK = cE
	goto aJ
aL:
	aM = aL
	goto m
ak:
	if i == j {
		k = 1
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	x = aO & 8192
	if x != 0 {
		goto aP
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i+12)))
	y = cS
aQ:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	z = aP & 8192
	if z != 0 {
		goto aR
	}
	cT = *(*int32)(unsafe.Add(a, uint32(j+12)))
	aQ = cT
aS:
	V = 0
	if aQ != y {
		k = V
		goto c
	}
	if x != 0 {
		goto aT
	}
	cU = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aR = cU
aU:
	cV = *(*int32)(unsafe.Add(a, uint32(aR)))
	if z != 0 {
		goto aV
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aS = cW
aW:
	cX = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cV != cX {
		k = V
		goto c
	}
	if x != 0 {
		goto aX
	}
	cY = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aT = cY
aY:
	cZ = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	if z != 0 {
		goto aZ
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aU = c0
a0:
	c1 = *(*int32)(unsafe.Add(a, uint32(aU+8)))
	if cZ != c1 {
		k = V
		goto c
	}
	if y < 4 {
		k = 1
		goto c
	}
	W = 12
	X = y - 4
	A = W
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 0 {
		goto a2
	}
	aV = i + W
a3:
	aW = *(*int32)(unsafe.Add(a, uint32(aV+A)))
	if z == 0 {
		goto a4
	}
	aX = j + W
a5:
	aY = *(*int32)(unsafe.Add(a, uint32(aX+A)))
	aZ = base.B2i32(aW == aY)
	if aW != aY {
		k = aZ
		goto c
	}
	if X != 0 {
		X = X - 1
		A = A + 4
		goto a1
	}
	k = aZ
c:
	if k != 0 {
		goto b
	}
	d = c
	goto a
aP:
	y = int32(uint32(aO)>>15) & 127
	goto aQ
aR:
	aQ = int32(uint32(aP)>>15) & 127
	goto aS
aT:
	aR = i + 12
	goto aU
aV:
	aS = j + 12
	goto aW
aX:
	aT = i + 12
	goto aY
aZ:
	aU = j + 12
	goto a0
a2:
	c2 = *(*int32)(unsafe.Add(a, uint32(i+20)))
	aV = c2
	goto a3
a4:
	c3 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aX = c3
	goto a5
af:
	a0 = 12
	c5 = *(*int32)(unsafe.Add(a, uint32(g+a0)))
	c6 = *(*int32)(unsafe.Add(a, uint32(h+a0)))
	if c5 == c6 {
		goto b
	}
	d = c
	goto a
Z:
	a1 = 12
	c8 = *(*int32)(unsafe.Add(a, uint32(g+a1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(h+a1)))
	if c8 != c9 {
		d = c
		goto a
	}
	a2 = 8
	a3 = *(*int32)(unsafe.Add(a, uint32(h+a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g+a2)))
	if a3 == a4 {
		goto b
	}
	if g+24 != a4 {
		d = c
		goto a
	}
	if h+24 != a3 {
		d = c
		goto a
	}
	a5 = 16
	dr = *(*int64)(unsafe.Add(a, uint32(g+a5)))
	ds = *(*int64)(unsafe.Add(a, uint32(h+a5)))
	a6 = 24
	dt = *(*int64)(unsafe.Add(a, uint32(g+a6)))
	du = *(*int64)(unsafe.Add(a, uint32(h+a6)))
	if dr^ds|(dt^du) == 0 {
		goto b
	}
	d = c
	goto a
Y:
	a7 = 4
	db = *(*int32)(unsafe.Add(a, uint32(g+a7)))
	dc = *(*int32)(unsafe.Add(a, uint32(h+a7)))
	if db == dc {
		goto b
	}
	d = c
	goto a
W:
	a8 = 4
	de = *(*int32)(unsafe.Add(a, uint32(g+a8)))
	df = *(*int32)(unsafe.Add(a, uint32(h+a8)))
	if de != df {
		d = c
		goto a
	}
	goto X
x:
	a9 = c
	goto y
z:
	m.StepsLeft = b
	return d
}
func Fn8577(m *base.Module, l0 int32) int32 {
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
	bu = *(*int32)(unsafe.Add(a, _consts[77]))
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
	bw = Fn7598(m, e, C)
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
	bB = Fn7430(m, d, e, 3, D)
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
	m.StepsLeft = b - 1
	aI = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aI
	bX = *(*int32)(unsafe.Add(a, _consts[35]))
	H = aI
	I = bX
	af = ae
	goto ae
af:
	m.StepsLeft = b - 1
	bZ = Fn5601(m, H, I, 4, 20)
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
	Fn10560(m, f)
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
	aS = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aS
	al = aS
	am = ak
	goto as
at:
	aU = 0
	m.StepsLeft = b - 1
	cD = Fn10847(m, al, aj, N, aU)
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
	cR = *(*int32)(unsafe.Add(a, _consts[4]))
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
	dc = Fn7578(m, db)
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
		B = 28506244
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
	a1 = 28507740
aK:
	B = a1
	goto d
aI:
	B = 28506240
	goto d
aH:
	B = 28506236
	goto d
aJ:
	a1 = 28506172
	goto aK
aD:
	m.StepsLeft = b - 1
	de = Fn10559(m, S, ap, 4920)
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
	Fn5036(m, A, 25202947, y)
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
func Fn8707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var Q, i, g, o, h, y, e, k, c, z, A, R, S, T, B, U int32
	var V, W, p, q, l, C, D, E, F, r, X, f, j, Y, s, t int32
	var G, Z, aa, H, u, I, J, d, K, L, ab, ac, ad, N, ae, af int32
	var ag, v, w, n, ah, O, P, x int32
	Q = m.G0
	i = Q - 2048
	m.G0 = i
	g = l1 + 1
	o = -2048
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = o + i
	*(*int32)(unsafe.Add(a, uint32(h+2076))) = g
	*(*int32)(unsafe.Add(a, uint32(h+2072))) = g
	*(*int32)(unsafe.Add(a, uint32(h+2068))) = g
	*(*int32)(unsafe.Add(a, uint32(h+2064))) = g
	*(*int32)(unsafe.Add(a, uint32(h+2060))) = g
	*(*int32)(unsafe.Add(a, uint32(h+2056))) = g
	*(*int32)(unsafe.Add(a, uint32(h+2052))) = g
	*(*int32)(unsafe.Add(a, uint32(h+2048))) = g
	y = o + 32
	if y != 0 {
		o = y
		goto g
	}
	if uint32(l0) < uint32(l0+l1) {
		goto h
	}
i:
	E = -1
	F = l1 + l2
	r = l2 + l3
	if uint32(r) < uint32(F) {
		x = E
		goto c
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	f = F
	j = l2
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if X != Y {
		goto d
	}
	if l1 != 0 {
		goto k
	}
l:
	J = 0
m:
	if J != 0 {
		goto d
	}
	x = j - l2
c:
	m.G0 = i + 2048
	m.StepsLeft = b
	return x
h:
	e = l0
	k = l1
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if uint32(c) <= 191 {
		goto o
	}
	if uint32(c) < 240 {
		goto p
	}
	z = 4
q:
	if uint32(c) < 224 {
		goto r
	}
	A = z
s:
	if k < A {
		l = c | 256
		goto a
	}
	if uint32(c) <= 223 {
		goto t
	}
	if uint32(c) <= 239 {
		goto u
	}
	if 244 < uint32(c) {
		goto v
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	p = -95
	q = U + (V+(W+c*p)*p)*p
e:
	l = q & 255
a:
	*(*int32)(unsafe.Add(a, uint32(i+l<<2))) = k
	C = 1
	D = k - C
	if D != 0 {
		e = e + C
		k = D
		goto n
	}
	goto i
o:
	l = c | 256
	goto a
p:
	z = 3
	goto q
r:
	A = 2
	goto s
v:
	l = c | 256
	goto a
t:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	q = R + c*-95
	goto e
u:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	B = -95
	q = S + (T+c*B)*B
	goto e
w:
	x = E
	goto c
d:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if uint32(d) <= 191 {
		goto x
	}
	if uint32(d) < 240 {
		goto y
	}
	K = 4
z:
	if uint32(d) < 224 {
		goto A
	}
	L = K
B:
	if r-f < L {
		n = d | 256
		goto b
	}
	if uint32(d) <= 223 {
		goto C
	}
	if uint32(d) <= 239 {
		goto D
	}
	if 244 < uint32(d) {
		goto E
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	v = -95
	w = ae + (af+(ag+d*v)*v)*v
f:
	n = w & 255
b:
	ah = *(*int32)(unsafe.Add(a, uint32(i+n<<2)))
	O = j + ah
	P = O + l1
	if uint32(P) <= uint32(r) {
		f = P
		j = O
		goto j
	}
	goto w
k:
	s = l0
	t = j
	G = l1
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	H = Z - aa
	if H != 0 {
		J = H
		goto m
	}
	u = 1
	I = G - u
	if I != 0 {
		s = s + u
		t = t + u
		G = I
		goto F
	}
	goto l
x:
	n = d | 256
	goto b
y:
	K = 3
	goto z
A:
	L = 2
	goto B
E:
	n = d | 256
	goto b
C:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	w = ab + d*-95
	goto f
D:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	N = -95
	w = ac + (ad+d*N)*N
	goto f
}
func Fn8717(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn5606(m, c, j)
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
	Fn5606(m, c, f)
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
	a1 = Fn5699(m, k, 4)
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
	a4 = Fn5699(m, k, 4)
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
	bu = Fn8951(m, h, d)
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
	bo = Fn8951(m, c+36, d)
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
	Fn5587(m)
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
	bK = *(*int32)(unsafe.Add(a, _consts[55]))
	if bK != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn12692(m, e)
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
	bQ = *(*int32)(unsafe.Add(a, _consts[55]))
	if bQ != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn12692(m, g)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = ad + 16
	goto P
aj:
	at = *(*int32)(unsafe.Add(a, _consts[54]))
	if at == 0 {
		goto al
	}
	v = at
am:
	if v == 0 {
		H = v
		goto c
	}
	bM = *(*int32)(unsafe.Add(a, _consts[78]))
	if bM != 0 {
		H = v
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(v+328)))
	m.StepsLeft = b - 1
	Fn5700(m, bN, e)
	a = m.M
	b = m.StepsLeft
	goto e
c:
	m.StepsLeft = b - 1
	bO = Fn5582(m, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5700(m, bO, e)
	a = m.M
	b = m.StepsLeft
	goto e
al:
	m.StepsLeft = b - 1
	ab = Fn11093(m)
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
	av = *(*int32)(unsafe.Add(a, _consts[54]))
	if av == 0 {
		goto an
	}
	w = av
ao:
	if w == 0 {
		I = w
		goto d
	}
	bS = *(*int32)(unsafe.Add(a, _consts[78]))
	if bS != 0 {
		I = w
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(w+328)))
	m.StepsLeft = b - 1
	Fn5700(m, bT, g)
	a = m.M
	b = m.StepsLeft
	goto f
d:
	m.StepsLeft = b - 1
	bU = Fn5582(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5700(m, bU, g)
	a = m.M
	b = m.StepsLeft
	goto f
an:
	m.StepsLeft = b - 1
	ae = Fn11093(m)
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
func Fn8793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, _consts[37]))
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
	bH = Fn8722(m, c, A)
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
	b7 = Fn9591(m, E, ae, F)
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
	Fn9571(m, G, E)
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
	cH = Fn10800(m, K, am, an)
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
	Fn5210(m, ap)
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
	Fn5036(m, ar, 25299985, 0)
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
func Fn8851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, az, aA, aB, aC, aD, c, aE, aF, aG, aH, aI, aJ, aK, aL, aM int32
	var aN, r, d, x, y, f, T, U, V, W, X, aO, aP, aQ, aR, aS int32
	var aT, aU, Y, aV, aW, s, z, t, Z, aa, i, ab, ac, ad, ae, A int32
	var j, l, aX, B, C, D, af, E, F, ag, ah, G, ai, aj, n, H int32
	var aY, I, u, o, p, aZ, a0, ak, a1, a2, J, a3, K, v, al, am int32
	var an, ao, g, ap, aq, ar, as, L, k, q, a4, N, O, P, at, Q int32
	var R, S, au, av, aw, a5, ax, a6, ay, w, a7, a8, a9, ba, bb, bc int32
	var bd, e, be, bf, bg int32
	var bh, bi, bj, bk, bl, bm int64
	h = 0
	az = m.G1
	if az == 2 {
		goto i
	}
	r = l0
	d = l1
	x = l2
	y = l3
	f = l4
	T = h
	U = h
	V = h
	W = h
	X = h
j:
	aO = m.G1
	if aO == 2 {
		goto k
	}
	Y = h
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	G = T
	ai = U
	aj = V
	n = W
	H = X
n:
	aY = m.G1
	if aY == 0 {
		goto o
	}
	I = H
p:
	u = G
	o = ai
	p = aj
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = m.G1
	if base.B2i32(aZ == 0)&base.B2i32(7 <= uint32(p)) != 0 {
		goto r
	}
	a0 = m.G1
	ak = 0
	if base.B2i32(a0 == ak)|base.B2i32(Y == ak) != 0 {
		goto s
	}
	J = u
t:
	a3 = m.G1
	if a3 == 0 {
		goto u
	}
	av = J
	aw = o
v:
	a5 = m.G1
	if a5 == 0 {
		goto w
	}
	ax = av
x:
	a6 = m.G1
	if a6 != 0 {
		goto y
	}
	bk = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(f)+13)) = bk
	bl = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bl
	bm = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(f))) = bm
	ay = -1
z:
	w = ay
a:
	a7 = m.G1
	if a7 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 40
	aD = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = aE
	d = aN
	x = aF
	y = aG
	f = aH
	T = aI
	U = aJ
	V = aK
	W = aL
	X = aM
	goto j
B:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = 0
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = I
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 40
	m.StepsLeft = b
	return 0
k:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 4
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	Y = aU
	goto l
m:
	aW = m.G0
	s = aW - 16
	m.G0 = s
	z = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(d) <= uint32(z) {
		i = z
		goto b
	}
	t = z
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	if base.B2i32(Z != 32)&base.B2i32(uint32(Z-14) < 4294967291) != 0 {
		i = t
		goto b
	}
	aa = t + 1
	if aa != d {
		t = aa
		goto C
	}
	i = d
b:
	ab = d - i
	ac = s + 12
	ad = 0
	if ab == ad {
		goto D
	}
	A = ab
	j = i
	l = ad
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	B = int32(*(*int8)(unsafe.Add(a, uint32(aX)+uint32(_consts[82]))))
	if B == -1 {
		E = j
		F = l
		goto d
	}
	if 15 < B {
		E = j
		F = l
		goto d
	}
	C = j + 1
	D = l<<4 + B
	if A < 0 {
		j = C
		l = D
		goto c
	}
	af = A - 1
	if af != 0 {
		A = af
		j = C
		l = D
		goto c
	}
	E = C
	F = D
d:
	*(*int32)(unsafe.Add(a, uint32(ac))) = E - i
	ag = F
E:
	ah = *(*int32)(unsafe.Add(a, uint32(s)+12))
	G = ag
	ai = i
	aj = ah
	n = s
	H = base.B2i32(ah == 0)
	goto n
D:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae
	ag = ae
	goto E
o:
	if H != 0 {
		ax = G
		goto x
	}
	I = 0 - d
	goto p
r:
	bh = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(f)+14)) = bh
	bi = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bi
	bj = *(*int64)(unsafe.Add(a, _consts[85]))
	*(*int64)(unsafe.Add(a, uint32(f))) = bj
	w = -1
	goto a
s:
	m.StepsLeft = b - 1
	a1 = Fn8853(m, u, x, y, f)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		goto B
	}
	J = a1
	goto t
u:
	if J != 0 {
		w = -1
		goto a
	}
	K = o + p
	if uint32(d) <= uint32(K) {
		goto F
	}
	v = K
	al = p + I + o
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if am == 32 {
		goto e
	}
	if 4294967291 <= uint32(am-14) {
		goto e
	}
	g = v
f:
	ap = d - g
	aq = n + 12
	ar = 0
	if ap == ar {
		goto H
	}
	L = ap
	k = g
	q = ar
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	N = int32(*(*int8)(unsafe.Add(a, uint32(a4)+uint32(_consts[82]))))
	if N == -1 {
		Q = k
		R = q
		goto h
	}
	if 15 < N {
		Q = k
		R = q
		goto h
	}
	O = k + 1
	P = q<<4 + N
	if L < 0 {
		k = O
		q = P
		goto g
	}
	at = L - 1
	if at != 0 {
		L = at
		k = O
		q = P
		goto g
	}
	Q = O
	R = P
h:
	*(*int32)(unsafe.Add(a, uint32(aq))) = Q - g
	S = R
I:
	au = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if au != 0 {
		u = S
		o = g
		p = au
		goto q
	}
	av = S
	aw = g
	goto v
F:
	g = K
	goto f
J:
	g = d
	goto f
e:
	an = 1
	ao = al + an
	if ao != 0 {
		v = v + an
		al = ao
		goto G
	}
	goto J
H:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(aq))) = as
	S = as
	goto I
w:
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	w = 0
	goto a
y:
	ay = ax
	goto z
A:
	m.G0 = n + 16
	m.StepsLeft = b
	return w
}
func Fn8933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, ah, ai, aj, ak, al, j, am, an, ao, ap, aq, ar, g, B, l int32
	var f, n, C, as, at, au, av, aw, ax, ay, D, az, E, F, t, c int32
	var u, aA, aB, G, aC, v, H, aD, I, aE, q, aF, J, aG, aH, h int32
	var aI, K, w, L, N, r, i, aJ, O, P, o, aK, Q, d, e, R int32
	var aL, S, aM, T, aN, U, aO, V, aP, W, aQ, X, aR, Y, aS, x int32
	var Z, aa, ab, ac, ad, ae, y, z, aT, A, af, ag, p, aU, aV, aW int32
	var aX, aY, aZ, a0, a1, k, a2, a3, a4 int32
	s = 0
	ah = m.G1
	if ah == 2 {
		goto c
	}
	g = l0
	B = l1
	l = l2
	f = l3
	n = l4
	C = s
d:
	as = m.G1
	if as == 2 {
		goto e
	}
	D = s
f:
	az = m.G1
	if az == 0 {
		goto g
	}
	t = B
	c = C
	u = s
h:
	aA = m.G1
	if aA == 0 {
		goto i
	}
	v = t
	H = u
j:
	aD = m.G1
	if aD == 0 {
		goto k
	}
	q = v
l:
	aF = m.G1
	J = 0
	if base.B2i32(aF == J)|base.B2i32(D == J) != 0 {
		goto m
	}
	h = q
n:
	aI = m.G1
	if aI == 0 {
		goto o
	}
	L = g
	N = h
p:
	r = L
	i = N
a:
	aJ = m.G1
	if aJ == 0 {
		goto q
	}
	O = r
r:
	P = O
	o = i
s:
	aK = m.G1
	if aK == 0 {
		goto t
	}
	ag = P
u:
	p = ag
b:
	aU = m.G1
	if aU == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 24
	al = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	an = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(j)+20))
	g = am
	B = an
	l = ao
	f = ap
	n = aq
	C = ar
	goto d
w:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = 0
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = c
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 24
	m.StepsLeft = b
	return 0
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	D = ay
	goto f
g:
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	F = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	t = base.B2i32(F < 0)
	c = E
	u = F
	goto h
i:
	if t != 0 {
		G = *(*int32)(unsafe.Add(a, uint32(g+8)))
		aC = *(*int32)(unsafe.Add(a, uint32(g+12)))
		v = G
		H = base.B2i32(G != aC)
		goto j
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[86]))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aB)
	p = 1
	goto b
k:
	if H != 0 {
		aE = *(*int32)(unsafe.Add(a, uint32(g)))
		q = aE
		goto l
	}
	I = 0
	if uint32(c) < uint32(f) {
		r = I
		i = v
		goto a
	}
	p = I
	goto b
m:
	m.StepsLeft = b - 1
	aG = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, f, g)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		goto w
	}
	h = aG
	goto n
o:
	if 0 < h {
		goto x
	}
	w = base.B2i32(-2 < h)
	if w == 0 {
		goto y
	}
	L = w
	N = base.B2i32(uint32(c) < uint32(f))
	goto p
x:
	K = base.B2i32(uint32(h+c) <= uint32(f))
	if uint32(h+c) <= uint32(f) {
		P = K
		o = h
		goto s
	}
	r = K
	i = f - c
	goto a
y:
	r = w
	i = f - c
	goto a
q:
	if i <= 0 {
		p = i
		goto b
	}
	O = i
	goto r
t:
	Q = o & 7
	if 8 <= uint32(o) {
		goto z
	}
	ac = n
	ad = c
A:
	ae = Q
	y = ac
	z = ad
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aT)
	A = 1
	af = ae - A
	if af != 0 {
		ae = af
		y = y + A
		z = z + A
		goto B
	}
C:
	ag = o
	goto u
z:
	d = n
	e = c
	R = o & 2147483640
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aL)
	S = 1
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(e+S))))
	*(*uint8)(unsafe.Add(a, uint32(d+S))) = uint8(aM)
	T = 2
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(e+T))))
	*(*uint8)(unsafe.Add(a, uint32(d+T))) = uint8(aN)
	U = 3
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e+U))))
	*(*uint8)(unsafe.Add(a, uint32(d+U))) = uint8(aO)
	V = 4
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e+V))))
	*(*uint8)(unsafe.Add(a, uint32(d+V))) = uint8(aP)
	W = 5
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+W))))
	*(*uint8)(unsafe.Add(a, uint32(d+W))) = uint8(aQ)
	X = 6
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(e+X))))
	*(*uint8)(unsafe.Add(a, uint32(d+X))) = uint8(aR)
	Y = 7
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(e+Y))))
	*(*uint8)(unsafe.Add(a, uint32(d+Y))) = uint8(aS)
	x = 8
	Z = e + x
	aa = d + x
	ab = R - x
	if ab != 0 {
		d = aa
		e = Z
		R = ab
		goto D
	}
	if Q == 0 {
		goto C
	}
	ac = aa
	ad = Z
	goto A
v:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aV + p
	m.StepsLeft = b
	return p
}
func Fn9177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	aW = *(*int32)(unsafe.Add(a, _consts[87]))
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
	ag = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ag
	O = ag
	P = N
	goto w
x:
	ai = 0
	m.StepsLeft = b - 1
	bh = Fn10847(m, O, L, C, ai)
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
	bw = Fn9135(m, l, J, f, g, j, q)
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
	bz = *(*int32)(unsafe.Add(a, _consts[87]))
	k = bz
	goto E
F:
	am = 1
	m.StepsLeft = b - 1
	bB = Fn10834(m, d, k, am, i)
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
	if G == 27862156 {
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
	Fn5076(m, E, 27862156)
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
	Fn5077(m, H, 25231605)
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
func Fn9222(m *base.Module, l0 int32) int32 {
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
	aa = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aa
	aV = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	aW = Fn10781(m, aV)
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
	ab = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ab
	aZ = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.StepsLeft = b - 1
	ac = Fn10805(m, aZ)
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
	a2 = Fn9954(m, A)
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
	S = 4383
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
	bn = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	T = bn
	goto af
ag:
	m.StepsLeft = b - 1
	bp = Fn4870(m, D, P, Q, R, S, T)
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
	Fn9517(m, c)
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
	Fn9189(m, c, 4386, c)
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
	if H == 27862220 {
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
	Fn5076(m, s, 27862220)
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
	Fn9443(m, I)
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
	Fn5180(m, c)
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
	Fn5077(m, c, 25185210)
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
func Fn9234(m *base.Module, l0 int32) int32 {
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
	aa = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = aa
	aV = *(*int32)(unsafe.Add(a, uint32(aa+8)))
	m.StepsLeft = b - 1
	aW = Fn10781(m, aV)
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
	ab = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ab
	aZ = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	m.StepsLeft = b - 1
	ac = Fn10805(m, aZ)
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
	a2 = Fn9954(m, A)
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
	S = 4383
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
	bn = Fn5247(m)
	a = m.M
	b = m.StepsLeft
	T = bn
	goto af
ag:
	m.StepsLeft = b - 1
	bp = Fn4870(m, D, P, Q, R, S, T)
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
	Fn9517(m, c)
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
	Fn9189(m, c, 4393, c)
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
	if H == 27862220 {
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
	Fn5076(m, s, 27862220)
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
	Fn9443(m, I)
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
	Fn5180(m, c)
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
	Fn5077(m, c, 25185210)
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
func Fn9255(m *base.Module, l0 int32, l1 int32) int32 {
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
	if C == 27862220 {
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
	Fn5076(m, B, 27862220)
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
	D = base.B2i32(a5 == 27862284)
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
		x = 28506244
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
	ai = 28507740
af:
	x = ai
	goto c
ad:
	x = 28506240
	goto c
ac:
	x = 28506236
	goto c
ae:
	ai = 28506172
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
	bz = Fn9472(m, d)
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
	bD = Fn9527(m, j)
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
	bS = Fn9432(m, h, e)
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
	Fn5606(m, f, e)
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
	b0 = Fn9435(m, h, G)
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
	Fn5077(m, f, 25185210)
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
func Fn9505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bG, bH, bI, bJ, bK, d, bL, bM, bN, bO, bP, bQ, bR, bS, bT int32
	var t, c, x, y, aA, aB, aC, aD, aE, bU, bV, bW, bX, bY, bZ, b0 int32
	var z, b1, b2, aF, aG, aH, b3, b4, A, aI, aJ, aK, X, b5, B, k int32
	var l, u, n, Y, b6, aL, C, b7, aM, Z, b8, b9, ca, cb, cc, o int32
	var cd, ce, cf, cg, ch, ci, aa, D, E, F, aN, aO, cj, ck, cl, cm int32
	var cn, co, cp, ab, cq, cr, ac, aP, cs, ct, cu, G, H, ad, cv, aQ int32
	var aR, cw, cx, f, cy, cz, aS, I, J, ae, cA, aT, aU, aV, cB, aW int32
	var aX, aY, aZ, cC, a0, cD, cE, a1, a2, a3, a4, cF, cG, cH, cI, cJ int32
	var cK, p, cL, cM, cN, a5, cO, g, cP, q, af, cQ, cR, K, ag, cS int32
	var cT, a6, ah, cU, a7, cV, a8, L, cW, ai, cX, cY, cZ, c0, c1, r int32
	var c2, c3, c4, c5, c6, c7, aj, N, O, P, a9, ba, c8, c9, da, db int32
	var dc, dd, de, ak, df, dg, al, bb, dh, di, dj, Q, R, am, dk, bc int32
	var bd, dl, dm, h, dn, do, be, S, T, an, dp, bf, bg, bh, dq, bi int32
	var bj, bk, bl, dr, bm, ds, dt, bn, bo, bp, bq, du, dv, dw, dx, dy int32
	var dz, s, dA, dB, dC, br, bs, dD, v, dE, bt, U, bu, bv, dF, bw int32
	var dG, dH, dI, dJ, dK, ao, dL, dM, dN, i, V, bx, dO, dP, dQ, dR int32
	var dS, dT, dU, ap, dV, dW, aq, by, dX, dY, dZ, W, w, d0, bz, d1 int32
	var bA, d2, d3, ar, d4, as, bB, d5, at, d6, d7, bC, d8, bD, bE, bF int32
	var d9, ea, eb, ec, ed, ee, au, ef, eg, eh, ei, ej, av, aw, ax, ay int32
	var az, ek, el, em, en, eo, ep, e, eq, er, es int32
	_ = d7
	j = 0
	bG = m.G1
	if bG == 2 {
		goto m
	}
	t = l0
	c = l1
	x = l2
	y = l3
	aA = j
	aB = j
	aC = j
	aD = j
	aE = j
n:
	bU = m.G1
	if bU == 2 {
		goto o
	}
	z = j
p:
	b1 = m.G1
	if b1 == 0 {
		goto q
	}
	B = y
	k = aA
	l = aB
	u = aC
	n = aD
	Y = aE
r:
	b6 = m.G1
	if b6 == 0 {
		goto s
	}
	C = B
t:
	b7 = m.G1
	aM = 0
	if base.B2i32(b7 == aM)|base.B2i32(z == aM) != 0 {
		goto u
	}
	g = C
v:
	cP = m.G1
	if cP == 0 {
		goto w
	}
	a7 = g
x:
	cV = m.G1
	if cV == 0 {
		goto y
	}
	L = a7
z:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(z == 1) != 0 {
		goto A
	}
	v = L
B:
	dE = m.G1
	if dE == 0 {
		goto C
	}
D:
	bt = c
	U = v
	bu = k
	bv = l
E:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(z == 2) != 0 {
		goto F
	}
G:
	ej = m.G1
	if ej == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 36
	bK = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = bL
	c = bT
	x = bM
	y = bN
	aA = bO
	aB = bP
	aC = bQ
	aD = bR
	aE = bS
	goto n
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = az
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Y
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 36
	m.StepsLeft = b
	return 0
o:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	z = b0
	goto p
q:
	b2 = m.G0
	aF = b2 - 16
	m.G0 = aF
	aG = 0
	if y < aG {
		A = aG
		goto e
	}
	aH = y & 16777215
	b3 = *(*int32)(unsafe.Add(a, _consts[14]))
	if b3 <= aH {
		A = 0
		goto e
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aH<<4)+uint32(_consts[15])))
	A = b4
e:
	aI = *(*int32)(unsafe.Add(a, uint32(A+12)))
	aJ = aI + c + 16
	aK = 24
	if uint32(aK) < uint32(aJ) {
		goto I
	}
	X = aK
J:
	b5 = *(*int32)(unsafe.Add(a, _consts[5]))
	B = base.B2i32(base.B2i32(uint32(X) < 513) == 0)
	k = X
	l = b5
	u = aF
	n = aI
	Y = A
	goto r
I:
	X = aJ
	goto J
s:
	if B != 0 {
		a7 = B
		goto x
	}
	aL = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aL
	C = aL
	goto t
u:
	Z = 0
	b8 = m.G1
	if b8 == 2 {
		goto K
	}
	aa = C
	D = l
	E = 5
	F = k
	aN = Z
	aO = Z
L:
	cj = m.G1
	if cj == 2 {
		goto M
	}
	ab = Z
N:
	cq = m.G1
	if cq == 0 {
		goto O
	}
	G = aa
	H = aN
	ad = aO
P:
	cv = m.G1
	aQ = 0
	if base.B2i32(cv == aQ)|base.B2i32(ab == aQ) != 0 {
		goto Q
	}
	f = G
R:
	cy = m.G1
	cz = m.G1
	if cz != 0 {
		goto S
	}
	aS = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if f&3 != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I&31 != 26 {
		goto b
	}
	if I&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = I & -131078
	aU = I
	aV = aS
T:
	cB = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	aW = aU
	aX = aV
	aY = base.B2i32(cB&64 == 0)
U:
	if aY != 0 {
		goto V
	}
	aZ = 1
W:
	if aZ != 0 {
		goto X
	}
Y:
	cE = m.G1
	if cE == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cO = m.G1
	if cO == 1 {
		av = c
		aw = C
		ax = k
		ay = l
		az = 0
		goto a
	}
	g = a5
	goto v
K:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 24
	cc = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(o)))
	ce = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aa = cd
	D = ci
	E = ce
	F = cf
	aN = cg
	aO = ch
	goto L
g:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = a4
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = ad
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 24
	a5 = 0
	goto f
M:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	ab = cp
	goto N
O:
	cr = m.G0
	ac = cr - 16
	m.G0 = ac
	aP = 12
	cs = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs+aP)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct+328)))
	G = cu
	H = ac
	ad = ac + aP
	goto P
Q:
	aR = 1
	m.StepsLeft = b - 1
	cw = Fn5599(m, G, D, E, aR, F, ad)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == aR {
		a1 = G
		a2 = E
		a3 = F
		a4 = 0
		goto g
	}
	f = cw
	goto R
S:
	aW = E
	aX = F
	aY = D
	goto U
b:
	J = int32(uint32(aS-12) >> 2)
	ae = 127
	cA = base.B2i32(uint32(J) < uint32(ae))
	if uint32(J) < uint32(ae) {
		goto aa
	}
	aT = ae
ab:
	*(*int32)(unsafe.Add(a, uint32(f+8))) = aT<<19 | 1610612736
	aU = cA
	aV = J
	goto T
aa:
	aT = J
	goto ab
V:
	aZ = cy
	goto W
X:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(ab == 1) != 0 {
		goto ac
	}
ad:
	goto Y
ac:
	m.StepsLeft = b - 1
	Fn5600(m, f)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	cD = m.G1
	if cD == a0 {
		a1 = f
		a2 = aW
		a3 = aX
		a4 = a0
		goto g
	}
	goto ad
Z:
	m.G0 = H + 16
	a5 = f
	goto f
w:
	q = g + 16
	af = 0
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(g+12))) = af
	if c <= af {
		ag = k
		goto h
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cQ&32 != 0 {
		goto ae
	}
	K = q
af:
	if c == 0 {
		ag = K
		goto h
	}
	base.MemoryCopy(m, K, t, c)
	ag = K
h:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = c
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cS&32 != 0 {
		goto ag
	}
	a6 = q
ah:
	ah = a6 + c
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(cU)
	if n < 2 {
		goto i
	}
	if n == 0 {
		goto i
	}
	base.MemoryFill(m, ah, int32(0), n)
i:
	m.StepsLeft = b - 1
	Fn5800(m, t, x+n)
	a = m.M
	b = m.StepsLeft
	bt = ah
	U = g
	bu = ag
	bv = q
	goto E
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(q)))
	K = cR
	goto af
ag:
	cT = *(*int32)(unsafe.Add(a, uint32(q)))
	a6 = cT
	goto ah
y:
	a8 = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a8
	L = a8
	goto z
A:
	ai = 0
	cX = m.G1
	if cX == 2 {
		goto ai
	}
	aj = L
	N = l
	O = 8197
	P = 24
	a9 = ai
	ba = ai
aj:
	c8 = m.G1
	if c8 == 2 {
		goto ak
	}
	ak = ai
al:
	df = m.G1
	if df == 0 {
		goto am
	}
	Q = aj
	R = a9
	am = ba
an:
	dk = m.G1
	bc = 0
	if base.B2i32(dk == bc)|base.B2i32(ak == bc) != 0 {
		goto ao
	}
	h = Q
ap:
	dn = m.G1
	do = m.G1
	if do != 0 {
		goto aq
	}
	be = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if h&3 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if S&31 != 26 {
		goto c
	}
	if S&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S & -131078
	bg = S
	bh = be
ar:
	dq = int32(*(*uint8)(unsafe.Add(a, _consts[89])))
	bi = bg
	bj = bh
	bk = base.B2i32(dq&64 == 0)
as:
	if bk != 0 {
		goto at
	}
	bl = 1
au:
	if bl != 0 {
		goto av
	}
aw:
	dt = m.G1
	if dt == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bs = 1
	dD = m.G1
	if dD == bs {
		av = c
		aw = L
		ax = k
		ay = l
		az = bs
		goto a
	}
	v = br
	goto B
ai:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 24
	c1 = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(r)))
	c3 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	c7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aj = c2
	N = c7
	O = c3
	P = c4
	a9 = c5
	ba = c6
	goto aj
k:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = bq
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bo
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = am
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 24
	br = 0
	goto j
ak:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	ak = de
	goto al
am:
	dg = m.G0
	al = dg - 16
	m.G0 = al
	bb = 12
	dh = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	di = *(*int32)(unsafe.Add(a, uint32(dh+bb)))
	dj = *(*int32)(unsafe.Add(a, uint32(di+328)))
	Q = dj
	R = al
	am = al + bb
	goto an
ao:
	bd = 1
	m.StepsLeft = b - 1
	dl = Fn5599(m, Q, N, O, bd, P, am)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == bd {
		bn = Q
		bo = O
		bp = P
		bq = 0
		goto k
	}
	h = dl
	goto ap
aq:
	bi = O
	bj = P
	bk = N
	goto as
c:
	T = int32(uint32(be-12) >> 2)
	an = 127
	dp = base.B2i32(uint32(T) < uint32(an))
	if uint32(T) < uint32(an) {
		goto ay
	}
	bf = an
az:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = bf<<19 | 1610612736
	bg = dp
	bh = T
	goto ar
ay:
	bf = T
	goto az
at:
	bl = dn
	goto au
av:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(ak == 1) != 0 {
		goto aA
	}
aB:
	goto aw
aA:
	m.StepsLeft = b - 1
	Fn5600(m, h)
	a = m.M
	b = m.StepsLeft
	bm = 1
	ds = m.G1
	if ds == bm {
		bn = h
		bo = bi
		bp = bj
		bq = bm
		goto k
	}
	goto aB
ax:
	m.G0 = R + 16
	br = h
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(v+20))) = x
	*(*int32)(unsafe.Add(a, uint32(v+16))) = t
	*(*int32)(unsafe.Add(a, uint32(v+12))) = c
	goto D
F:
	bw = 0
	dG = m.G1
	if dG == 2 {
		goto aC
	}
	i = U
	V = Y
	bx = bw
aD:
	dO = m.G1
	if dO == 2 {
		goto aE
	}
	ap = bw
aF:
	dV = m.G1
	if dV == 0 {
		goto aG
	}
	W = V
	w = bx
aH:
	d0 = m.G1
	if w != 0 {
		goto aI
	}
	bz = 1
aJ:
	if bz != 0 {
		goto aK
	}
	as = w
aL:
	bB = 1
	d5 = m.G1
	if d5 != 0 {
		goto aM
	}
	at = W<<(uint(bB)%32) | bB
aN:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(ap == 1) != 0 {
		goto aO
	}
d:
	ei = m.G1
	if ei == 1 {
		av = bt
		aw = U
		ax = bu
		ay = bv
		az = 2
		goto a
	}
	goto G
aC:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 12
	dK = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(ao)))
	dM = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	i = dL
	V = dN
	bx = dM
	goto aD
l:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = bF
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 4
	ee = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(au))) = i
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(au)+8)) = bE
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 12
	goto d
aE:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	ap = dU
	goto aF
aG:
	if V == 0 {
		goto aP
	}
	dW = *(*int32)(unsafe.Add(a, uint32(V+68)))
	aq = dW & 16777215
	if 126 < uint32(aq) {
		goto aQ
	}
	by = aq
aR:
	dX = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dX&-532676609 | by<<22
	goto d
aQ:
	dY = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = dY | 532676608
	dZ = *(*int32)(unsafe.Add(a, _consts[88]))
	W = aq
	w = dZ
	goto aH
aP:
	by = 0
	goto aR
aI:
	bz = d0
	goto aJ
aK:
	d1 = m.G1
	bA = 0
	if base.B2i32(d1 == bA)|base.B2i32(ap == bA) != 0 {
		goto aS
	}
	ar = w
aT:
	d4 = m.G1
	if d4 == 0 {
		goto aU
	}
aV:
	as = ar
	goto aL
aS:
	m.StepsLeft = b - 1
	d2 = Fn9946(m, 25251912, 8)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		bD = W
		bE = w
		bF = 0
		goto l
	}
	ar = d2
	goto aT
aU:
	*(*int32)(unsafe.Add(a, _consts[88])) = ar
	goto aV
aM:
	at = W
	goto aN
aO:
	m.StepsLeft = b - 1
	d7 = Fn10661(m, i, as, at)
	a = m.M
	b = m.StepsLeft
	bC = 1
	d8 = m.G1
	if d8 == bC {
		bD = at
		bE = as
		bF = bC
		goto l
	}
	goto d
H:
	m.G0 = u + 16
	m.StepsLeft = b
	return U
}
func Fn9533(m *base.Module, l0 int32, l1 int32) {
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
	aR = Fn4561(m, b)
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
	aU = *(*int32)(unsafe.Add(a, _consts[14]))
	if aU <= U {
		w = 0
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(U<<4)+uint32(_consts[15])))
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
	a2 = Fn4561(m, c)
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
	a5 = *(*int32)(unsafe.Add(a, _consts[14]))
	if a5 <= ad {
		A = 0
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(ad<<4)+uint32(_consts[15])))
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
func Fn9563(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, ap, aq, ar, as, at, d, au, av, aw, ax, ay, az, aA, c, k int32
	var P, u, v, Q, G, aB, aC, aD, aE, aF, aG, aH, h, aI, R, S int32
	var H, i, aJ, T, aK, aL, I, aM, w, aN, aO, aP, aQ, U, V, x int32
	var y, aR, W, aS, aT, X, aU, Y, z, aV, Z, aa, aW, aX, J, ab int32
	var e, ac, aY, ad, ae, aZ, K, af, a0, A, l, n, a1, B, a2, a3 int32
	var a4, j, a5, a6, ag, a7, ah, ai, C, D, aj, ak, a8, a9, ba, al int32
	var E, bb, am, an, bc, bd, L, be, N, F, O, bf, bg, bh, ao, o int32
	var bi, p, q, r, s, t, bj, bk, bl, bm, bn, bo, f, bp, bq, br int32
	g = 0
	ap = m.G1
	if ap == 2 {
		goto e
	}
	c = l0
	k = l1
	P = g
	u = g
	v = g
	Q = g
	G = g
f:
	aB = m.G1
	if aB == 2 {
		goto g
	}
	h = g
h:
	aI = m.G1
	if aI == 0 {
		goto i
	}
	H = P
	i = Q
j:
	aJ = m.G1
	T = 0
	if base.B2i32(aJ == T)|base.B2i32(h == T) != 0 {
		goto k
	}
	I = H
l:
	aM = m.G1
	if aM != 0 {
		goto m
	}
	w = base.B2i32(I == 0)
n:
	aN = m.G1
	if w|aN == 0 {
		goto o
	}
	aP = m.G1
	if aP == 0 {
		goto p
	}
	x = k
	y = w
q:
	aR = m.G1
	if y != 0 {
		goto r
	}
	W = 1
s:
	if W != 0 {
		goto t
	}
	z = x
u:
	aV = m.G1
	if aV == 0 {
		goto v
	}
	ab = z
w:
	e = ab
	ac = y
x:
	aY = m.G1
	if aY == 0 {
		goto y
	}
	A = ac
	l = u
	n = v
z:
	a1 = m.G1
	if a1 == 0 {
		goto A
	}
	B = A
B:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	j = l
D:
	a5 = m.G1
	a6 = m.G1
	if a6 != 0 {
		goto E
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ag == 0 {
		o = j
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = 127
	ai = int32(uint32(a7)>>22) & ah
	C = ai
	D = ag
	aj = base.B2i32(ai != ah)
F:
	if aj != 0 {
		goto G
	}
	ak = 1
H:
	if ak != 0 {
		goto I
	}
	E = C
J:
	bb = m.G1
	if bb == 0 {
		goto K
	}
	N = E
	F = j
	O = D
L:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(h == 4) != 0 {
		goto M
	}
	ao = F
N:
	o = ao
b:
	bi = m.G1
	if bi == 0 {
		goto O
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
	d = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+20))
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = au
	k = aA
	P = av
	u = aw
	v = ax
	Q = ay
	G = az
	goto f
a:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = t
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = G
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 28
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
	h = aH
	goto h
i:
	R = m.G0
	S = R - 16
	m.G0 = S
	H = R
	i = S
	goto j
k:
	m.StepsLeft = b - 1
	aK = Fn9564(m, c)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		p = k
		q = H
		r = u
		s = v
		t = 0
		goto a
	}
	I = aK
	goto l
m:
	w = I
	goto n
o:
	aO = *(*int32)(unsafe.Add(a, uint32(c+12)))
	o = aO
	goto b
p:
	if k != 0 {
		e = k
		ac = w
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	U = 127
	V = int32(uint32(aQ)>>22) & U
	x = V
	y = base.B2i32(V != U)
	goto q
r:
	W = aR
	goto s
t:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(h == 1) != 0 {
		goto P
	}
	Y = x
Q:
	z = Y
	goto u
P:
	m.StepsLeft = b - 1
	aT = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	aU = m.G1
	if aU == X {
		p = x
		q = y
		r = u
		s = v
		t = X
		goto a
	}
	Y = aT
	goto Q
v:
	Z = 0
	if z < Z {
		J = Z
		goto c
	}
	aa = z & 16777215
	aW = *(*int32)(unsafe.Add(a, _consts[14]))
	if aW <= aa {
		J = 0
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aa<<4)+uint32(_consts[15])))
	J = aX
c:
	ab = J
	goto w
y:
	ad = c + 16
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if ae&8192 != 0 {
		goto R
	}
	K = ad
S:
	af = ae & 3145728
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = af
	a0 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	A = af
	l = K
	n = K + a0
	goto z
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	K = aZ
	goto S
A:
	if A != 0 {
		N = A
		F = l
		O = n
		goto L
	}
	B = i + 12
	goto B
C:
	m.StepsLeft = b - 1
	a3 = Fn9562(m, l, n, e, B)
	a = m.M
	b = m.StepsLeft
	a4 = m.G1
	if a4 == 1 {
		p = e
		q = B
		r = l
		s = n
		t = 2
		goto a
	}
	j = a3
	goto D
E:
	C = B
	D = n
	aj = G
	goto F
G:
	ak = a5
	goto H
I:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(h == 3) != 0 {
		goto T
	}
	al = C
U:
	E = al
	goto J
T:
	m.StepsLeft = b - 1
	a9 = Fn4561(m, c)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		p = e
		q = C
		r = j
		s = D
		t = 3
		goto a
	}
	al = a9
	goto U
K:
	am = 0
	if E < am {
		L = am
		goto d
	}
	an = E & 16777215
	bc = *(*int32)(unsafe.Add(a, _consts[14]))
	if bc <= an {
		L = 0
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(an<<4)+uint32(_consts[15])))
	L = bd
d:
	if L != e {
		o = j
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D | be&-3145729
	o = j
	goto b
M:
	m.StepsLeft = b - 1
	bg = Fn9561(m, F, O, e, N)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		p = e
		q = N
		r = F
		s = O
		t = 4
		goto a
	}
	ao = bg
	goto N
O:
	m.G0 = i + 16
	m.StepsLeft = b
	return o
}
func Fn9578(m *base.Module, l0 int32, l1 int32) int32 {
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
	cH = Fn4561(m, V)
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
	cK = Fn4568(m, a9)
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
	dl = Fn4604(m, v, E, ay)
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
	Fn9463(m, i, G, by, k)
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
	Fn9463(m, l, d, 0, bW)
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
func Fn9606(m *base.Module, l0 int32, l1 int32) int32 {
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
	a7 = Fn4561(m, i)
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
	ba = *(*int32)(unsafe.Add(a, _consts[14]))
	if ba <= ao {
		J = 0
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ao<<4)+uint32(_consts[15])))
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
	bl = Fn9605(m, i, c, P, h, 1048576)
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
	bt = Fn4608(m, o, e)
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
	bB = Fn9605(m, i, l, t, h, 2097152)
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
func Fn9971(m *base.Module, l0 int32) int32 {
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
	bg = Fn7625(m, g, 5, 25250441, 3377)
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
	bw = Fn9935(m, j, 0)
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
	bA = Fn9450(m, 28472744, s)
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
	L = 25236760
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
	Fn5064(m, L, C)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto as
	}
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5067(m)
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
	Fn5036(m, E, 25250384, f)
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
	S = 25236760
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
	Fn5064(m, S, F)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto aD
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5067(m)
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
func Fn10106(m *base.Module, l0 int32, l1 int32) int32 {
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
	if w == 27866320 {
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
	Fn5076(m, f, 27866320)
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
	aY = *(*int32)(unsafe.Add(a, _consts[55]))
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
	bk = *(*int32)(unsafe.Add(a, _consts[10]))
	z = bk
	A = al ^ o - al
	goto Q
R:
	P = 1
	m.StepsLeft = b - 1
	bm = Fn4174(m, z, P, P)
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
	Fn5077(m, g, 25257525)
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
	bF = *(*int32)(unsafe.Add(a, _consts[4]))
	U = bF
	goto C
D:
	m.StepsLeft = b - 1
	Fn5036(m, U, 25285815, l)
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
func Fn10410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aF = Fn3994(m, n, 0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	m.StepsLeft = b - 1
	cr = Fn3994(m, n, 1)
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
	bx = *(*int32)(unsafe.Add(a, _consts[10]))
	E = bx
	F = aq ^ r - aq
	goto W
X:
	S = 1
	m.StepsLeft = b - 1
	bz = Fn4174(m, E, S, S)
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
	bR = Fn10834(m, t, 3713, Y, u)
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
	cc = Fn7625(m, d, 7, 25170098, 3361)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[90]))
	ae = cJ
	goto az
aA:
	aM = 0
	m.StepsLeft = b - 1
	Fn5036(m, ae, 25341776, aM)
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
		w = 28506244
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
	aQ = 28507740
aM:
	w = aQ
	goto b
aK:
	w = 28506240
	goto b
aJ:
	w = 28506236
	goto b
aL:
	aQ = 28506172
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
	Fn5036(m, ag, 25385861, g)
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
func Fn10550(m *base.Module, l0 float64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, aa, f, B, C, D, E, p int64
	var g, F, q float64
	var e, ab, h, G, r, H, I, s, J, K, i, ac, ad, L, N, O int32
	var d, j, c, ae, P, Q, t, u, af, R, S, T, U, k, v, l int32
	var w, n, x, y, ag, ah, V, W, z, X, ai, Y, Z, aj, o int32
	_ = ad
	A = base.I64_reinterpret_f64(l0)
	aa = int64(uint64(A) >> 63)
	*(*uint32)(unsafe.Add(a, uint32(l4))) = uint32(aa)
	if A < 0 {
		goto d
	}
	g = l0
e:
	if base.F64_eq(g, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto f
	}
	if base.F64_ne(l0, l0) != 0 {
		goto g
	}
	if base.F64_eq(l0, float64(0)) != 0 {
		goto h
	}
	f = int64(uint64(base.I64_reinterpret_f64(g)) >> 52)
	ad = base.B2i32(f == 0)
	if f == 0 {
		goto i
	}
	L = -1022
j:
	F = base.F64_mul(g, float64(5.363123171977039e+154))
	if f == 0 {
		goto k
	}
	B = f
l:
	N = L + base.I32_wrap_i64(B)
	*(*int32)(unsafe.Add(a, uint32(l3))) = N
	O = 1
	if uint32(l2) <= uint32(O) {
		goto m
	}
	d = l2
n:
	if d <= 0 {
		goto o
	}
	j = d
p:
	m.StepsLeft = b - 1
	c = Fn12690(m, j+1)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		o = 0
		goto a
	}
	if f == 0 {
		goto q
	}
	q = g
r:
	if 15 <= uint32(l2) {
		goto s
	}
	C = base.I64_reinterpret_f64(q)
	D = 32
	E = base.I64_reinterpret_f64(base.F64_add(base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(C)>>(uint(D)%64)))&-2146435073|d<<22+1013972992)<<(uint(D)%64)|C&4294967295), float64(1)), float64(-1)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = base.I32_wrap_i64(int64(uint64(E)>>52)) + (N - d<<2) - 967
	p = E
t:
	ae = 49
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ae)
	P = c + 1
	Q = c + j
	if uint32(Q) <= uint32(P) {
		goto b
	}
	t = base.I32_wrap_i64(int64(uint64(p) >> 32))
	u = base.I32_wrap_i64(p)
	if j&1 == 0 {
		goto u
	}
	S = u
	T = t
	U = P
v:
	if j == 2 {
		goto b
	}
	v = S
	w = T
	x = U
	k = v
	l = w
	n = x
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 15
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1+int32(uint32(l)>>16)&y))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1+int32(uint32(l)>>12)&y))))
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(ah)
	V = 4
	W = n + 2
	if W != Q {
		v = k << 8
		w = int32(uint32(k)>>24)&y | (l<<(uint(V)%32)|int32(uint32(k)>>28))<<(uint(V)%32)
		x = W
		k = v
		l = w
		n = x
		goto w
	}
b:
	if d < 0 {
		goto x
	}
	Y = d
y:
	Z = Y + c
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aj)
	if l5 != 0 {
		goto z
	}
A:
	o = c
a:
	m.StepsLeft = b
	return o
d:
	g = base.F64_abs(l0)
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2147483647
	m.StepsLeft = b - 1
	e = Fn12690(m, 9)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(e)+1)) = 34186468354778734
	ab = 73
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ab)
	if l5 == 0 {
		o = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = e + 8
	m.StepsLeft = b
	return e
B:
	m.StepsLeft = b
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 2147483647
	m.StepsLeft = b - 1
	h = Fn12689(m, 4)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto c
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(G)
	if G != 0 {
		goto C
	}
	K = h
D:
	if l5 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = K
c:
	m.StepsLeft = b
	return h
C:
	r = 27869673
	H = h
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 1
	s = H + I
	J = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(J)
	if J != 0 {
		r = r + I
		H = s
		goto E
	}
	K = s
	goto D
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	m.StepsLeft = b - 1
	i = Fn12690(m, 2)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto F
	}
	ac = 48
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ac)
	if l5 == 0 {
		o = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = i + 1
	m.StepsLeft = b
	return i
F:
	m.StepsLeft = b
	return 0
i:
	L = -1536
	goto j
k:
	B = int64(uint64(base.I64_reinterpret_f64(F)) >> 52)
	goto l
m:
	d = O
	goto n
o:
	j = 15
	goto p
q:
	q = F
	goto r
s:
	p = base.I64_reinterpret_f64(q)
	goto t
u:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1+int32(uint32(t)>>16)&15))))
	*(*uint8)(unsafe.Add(a, uint32(c+1))) = uint8(af)
	R = 4
	S = u << (uint(R) % 32)
	T = t<<(uint(R)%32) | int32(uint32(u)>>28)
	U = c + 2
	goto v
x:
	z = 16
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = z - 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(z+c-2))))
	if ai == 48 {
		z = X
		goto G
	}
	Y = X
	goto y
z:
	*(*int32)(unsafe.Add(a, uint32(l5))) = Z
	goto A
}
func Fn10612(m *base.Module, l0 int32) int32 {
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
	bO = *(*int32)(unsafe.Add(a, _consts[92]))
	x = bO
	y = ar
	goto X
Y:
	if x == 0 {
		goto ae
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[93]))
	if bQ == 0 {
		S = x
		goto c
	}
	m.StepsLeft = b - 1
	as = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = as
	z = as
	goto Z
ae:
	S = 28490368
	goto c
aa:
	m.StepsLeft = b - 1
	bS = Fn11147(m, z)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[54]))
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
	aB = *(*int32)(unsafe.Add(a, _consts[55]))
	aC = *(*int32)(unsafe.Add(a, _consts[54]))
	if aC != 0 {
		E = aC
		goto g
	}
	m.StepsLeft = b - 1
	aD = Fn11093(m)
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
	aK = *(*int32)(unsafe.Add(a, _consts[54]))
	if aK != 0 {
		U = aK
		goto h
	}
	m.StepsLeft = b - 1
	aL = Fn11093(m)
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
	Fn11437(m, V, G, W, W, D)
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
	cL = Fn10584(m, w, aR, I)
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
	aU = base.B2i32(aT != 4930)
	if aT != 4930 {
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
	cU = Fn9954(m, Y)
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
	if cS == 3252 {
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
	db = Fn5973(m, O, aa, aY)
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
	dq = *(*int32)(unsafe.Add(a, _consts[54]))
	if dq == 0 {
		goto aI
	}
aJ:
	ad = base.B2i32(K == 0)
	goto M
aI:
	f = *(*int32)(unsafe.Add(a, _consts[55]))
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
	Fn10052(m, f, a4)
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
	Fn10034(m, f+40)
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
	dO = *(*int32)(unsafe.Add(a, _consts[94]))
	m.StepsLeft = b - 1
	dP = Fn9956(m, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af))) = dP
	ag = dO
	ah = af
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn5036(m, ag, 25210557, ah)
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
func Fn10811(m *base.Module, l0 int32, l1 int32) int32 {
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
	al = *(*int32)(unsafe.Add(a, _consts[46]))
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
	C = 28507740
F:
	d = C
	goto a
G:
	d = 28506240
	goto a
H:
	d = 28506236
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
		j = 28506244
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
	A = 28507740
M:
	j = A
d:
	ag = *(*int32)(unsafe.Add(a, uint32(j)))
	if ag == 2 {
		goto c
	}
	switch c {
	case 0:
		d = 28506244
		goto a
	default:
		goto D
	case 2:
		goto H
	case 6:
		goto G
	}
K:
	j = 28506240
	goto d
J:
	j = 28506236
	goto d
L:
	A = 28506172
	goto M
E:
	C = 28506172
	goto F
f:
	switch g {
	case 0:
		e = 28506244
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
	H = 28507740
Q:
	e = H
	goto b
O:
	e = 28506240
	goto b
N:
	e = 28506236
	goto b
P:
	H = 28506172
	goto Q
o:
	J = 0
	m.StepsLeft = b - 1
	Fn5036(m, k, 25240141, J)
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
	Fn5036(m, s, 25271411, 0)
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
func Fn11044(m *base.Module) {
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
	l = *(*int32)(unsafe.Add(a, _consts[37]))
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
	Fn11458(m, q, p, N)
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
	aH = Fn10030(m, z, 0)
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
func Fn11184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, cd, ce, cf, cg, ch, x, ci, cj, ck, cl, cm, cn, a5, c, y int32
	var a6, z, A, co, cp, cq, cr, cs, ct, cu, h, cv, cw, a7, O, P int32
	var cx, l, cy, a8, cz, a9, ba, cA, cB, cC, cD, cE, cF, cG, bb, cH int32
	var cI, cJ, cK, cL, cM, cN, bc, cO, cP, Q, cQ, bd, cR, cS, aw, cT int32
	var cU, cV, cW, cX, cY, be, cZ, c0, c1, c2, c3, bf, c4, ax, c5, ay int32
	var c6, R, c7, c8, c9, da, db, S, dc, dd, de, df, n, bg, bh, bi int32
	var dg, dh, di, dj, dk, dl, dm, T, dn, bj, do, U, dp, dq, bk, V int32
	var B, W, dr, bl, ds, dt, o, du, X, dv, dw, bm, dx, dy, dz, dA int32
	var dB, bn, dC, az, aA, aB, dD, dE, dF, dG, dH, dI, Y, dJ, dK, dL int32
	var bo, bp, dM, aC, dN, bq, Z, dO, aD, br, aE, bs, dP, bt, d, e int32
	var f, dQ, dR, dS, dT, dU, dV, dW, dX, aa, dY, dZ, d0, d1, d2, d3 int32
	var d4, d5, bu, d6, d7, bv, d8, d9, ea, eb, ec, ed, bw, ee, ef, eg int32
	var eh, ei, bx, ej, E, ek, el, by, bz, em, ab, en, eo, ep, eq, er int32
	var ac, es, et, eu, ev, p, bA, bB, bC, ew, ex, ey, ez, eA, eB, eC int32
	var ad, eD, bD, eE, ae, eF, eG, bE, af, C, ag, eH, bF, eI, eJ, q int32
	var eK, ah, eL, eM, bG, eN, eO, eP, eQ, eR, bH, eS, aF, aG, aH, eT int32
	var eU, eV, eW, eX, eY, ai, eZ, e0, e1, bI, e2, aI, e3, i, e4, e5 int32
	var e6, e7, e8, e9, fa, fb, aj, fc, fd, fe, ff, fg, fh, fi, fj, bJ int32
	var fk, fl, bK, fm, fn, fo, fp, fq, fr, bL, fs, ft, fu, fv, fw, bM int32
	var fx, g, fy, fz, fA, aJ, fB, fC, fD, fE, fF, F, fG, fH, fI, fJ int32
	var fK, j, G, aK, aL, aM, fL, fM, fN, fO, fP, fQ, fR, ak, fS, al int32
	var fT, fU, bN, fV, bO, bP, fW, bQ, am, bR, an, H, I, fX, bS, fY int32
	var fZ, k, f0, f1, ao, bT, aN, f2, f3, bU, f4, bV, ap, bW, bX, bY int32
	var f5, f6, f7, aO, aP, aQ, aR, aS, f8, f9, ga, gb, gc, gd, J, ge int32
	var gf, gg, bZ, gh, b0, b1, b2, gi, aT, aU, b3, b4, aV, aW, aq, aX int32
	var aY, gj, ar, K, as, at, au, gk, b5, gl, gm, gn, gp, gq, aZ, gr int32
	var gs, gt, L, a0, b6, gu, gv, gw, gx, gy, gz, gA, a1, gB, gC, av int32
	var b7, gD, b8, b9, gE, gF, gG, gH, a2, gI, ca, gJ, gK, cb, cc, gL int32
	var gM, gN, gO, gP, gQ, a3, gR, gS, gT, gU, gV, r, s, t, u, v int32
	var w, gW, gX, gY, gZ, g0, g1, D, g2, g3, g4 int32
	var a4 int64
	N = 0
	cd = m.G1
	if cd == 2 {
		goto s
	}
	a5 = l0
	c = l1
	y = l2
	a6 = N
	z = N
	A = N
t:
	co = m.G1
	if co == 2 {
		goto u
	}
	h = N
v:
	cv = m.G1
	if cv == 0 {
		goto w
	}
	O = a5
	P = a6
x:
	cx = m.G1
	if cx == 0 {
		goto y
	}
	l = O
z:
	cy = m.G1
	if l != 0 {
		goto A
	}
	a8 = 1
B:
	if a8 != 0 {
		goto C
	}
	ay = y
D:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(h == 1) != 0 {
		goto E
	}
	aC = ay
F:
	dN = m.G1
	if dN == 0 {
		aV = l
		aW = c
		aq = aC
		aX = z
		aY = A
		goto h
	}
	bq = l
	Z = aC
G:
	dO = m.G1
	if dO == 0 {
		goto H
	}
	d = bq
	e = z
	f = A
I:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(h == 2) != 0 {
		goto J
	}
	E = Z
K:
	ek = m.G1
	el = m.G1
	if el != 0 {
		goto L
	}
	by = base.B2i32(c != 2)
M:
	if by != 0 {
		goto N
	}
	bz = 1
O:
	if bz != 0 {
		goto P
	}
	i = E
Q:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(h == 4) != 0 {
		goto R
	}
	g = c
S:
	fy = m.G1
	if fy == 0 {
		goto T
	}
U:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(h == 5) != 0 {
		goto V
	}
	b0 = i
W:
	b1 = g
	b2 = b0
X:
	gi = m.G1
	if gi == 0 {
		goto Y
	}
	b3 = d
	b4 = b1
Z:
	aV = b3
	aW = b4
	aq = b2
	aX = e
	aY = f
h:
	gj = m.G1
	if gj == 0 {
		goto aa
	}
	ar = aV
	K = aW
	as = aq
	at = aX
	au = aY
b:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(h == 6) != 0 {
		goto ab
	}
ac:
	gV = m.G1
	if gV == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 24
	ch = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	cj = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ck = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cm = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a5 = ci
	c = cn
	y = cj
	a6 = ck
	z = cl
	A = cm
	goto t
a:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = w
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(D))) = r
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = v
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 24
	m.StepsLeft = b
	return 0
u:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	h = cu
	goto v
w:
	cw = m.G0
	a7 = cw - 16
	m.G0 = a7
	O = base.B2i32(y != 2)
	P = a7
	goto x
y:
	if O != 0 {
		bq = O
		Z = y
		goto G
	}
	l = base.B2i32(c != 2)
	goto z
A:
	a8 = cy
	goto B
C:
	cz = m.G1
	a9 = 0
	if base.B2i32(cz == a9)|base.B2i32(h == a9) != 0 {
		goto ae
	}
	ax = y
af:
	c5 = m.G1
	if c5 == 0 {
		aV = l
		aW = c
		aq = ax
		aX = z
		aY = A
		goto h
	}
	ay = ax
	goto D
ae:
	ba = 0
	cA = m.G1
	if cA == 2 {
		goto ag
	}
	bb = ba
ah:
	cH = m.G1
	if cH == 2 {
		goto ai
	}
	bc = ba
aj:
	cO = m.G1
	if cO == 0 {
		goto ak
	}
	Q = bb
al:
	cQ = m.G1
	bd = 0
	if base.B2i32(cQ == bd)|base.B2i32(bc == bd) != 0 {
		goto am
	}
	aw = Q
an:
	cT = m.G1
	if cT == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c4 = m.G1
	if c4 == 1 {
		r = l
		s = c
		t = y
		u = z
		v = A
		w = 0
		goto a
	}
	ax = bf
	goto af
ag:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	bb = cG
	goto ah
ap:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + be
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = Q
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + be
	bf = 0
	goto i
ai:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	bc = cN
	goto aj
ak:
	cP = *(*int32)(unsafe.Add(a, _consts[95]))
	Q = cP
	goto al
am:
	m.StepsLeft = b - 1
	cR = Fn5602(m, Q, 8, 40)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto ap
	}
	aw = cR
	goto an
ao:
	*(*int64)(unsafe.Add(a, uint32(aw+12))) = 2
	bf = aw
	goto i
E:
	R = 0
	c7 = m.G1
	if c7 == 2 {
		goto aq
	}
	n = c
	bg = R
	bh = R
	bi = R
ar:
	dg = m.G1
	if dg == 2 {
		goto as
	}
	T = R
at:
	dn = m.G1
	if dn == 0 {
		goto au
	}
	V = bg
	B = bh
	W = bi
av:
	dr = m.G1
	bl = 0
	if base.B2i32(dr == bl)|base.B2i32(T == bl) != 0 {
		goto aw
	}
	o = V
ax:
	du = m.G1
	if du == 0 {
		goto ay
	}
	X = W
az:
	dv = m.G1
	if dv == 0 {
		goto aA
	}
aB:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(T == 1) != 0 {
		goto aC
	}
c:
	dy = m.G1
	if dy == 0 {
		goto aD
	}
aE:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(T == 2) != 0 {
		goto aF
	}
	bn = n
aG:
	dC = m.G1
	if dC == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bp = 1
	dM = m.G1
	if dM == bp {
		r = l
		s = c
		t = ay
		u = z
		v = A
		w = bp
		goto a
	}
	aC = bo
	goto F
aq:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(S)))
	dd = *(*int32)(unsafe.Add(a, uint32(S)+8))
	de = *(*int32)(unsafe.Add(a, uint32(S)+12))
	df = *(*int32)(unsafe.Add(a, uint32(S)+4))
	n = dc
	bg = df
	bh = dd
	bi = de
	goto ar
d:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = aB
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = n
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = aA
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 16
	bo = 0
	goto j
as:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	T = dm
	goto at
au:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if bj&32768 == 0 {
		goto aI
	}
	do = *(*int32)(unsafe.Add(a, uint32(n+28)))
	U = do
aJ:
	dp = *(*int32)(unsafe.Add(a, _consts[95]))
	dq = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if 4 < uint32(U) {
		goto k
	}
	if uint32(U) <= 2 {
		goto k
	}
	bk = U<<3 + 20
aK:
	V = bk
	B = dq
	W = dp
	goto av
aI:
	U = int32(uint32(bj)>>16) & 15
	goto aJ
k:
	bk = 40
	goto aK
aw:
	m.StepsLeft = b - 1
	ds = Fn5602(m, W, 8, V)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		az = V
		aA = W
		aB = 0
		goto d
	}
	o = ds
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = B
	X = base.B2i32(B == 0)
	goto az
aA:
	if X != 0 {
		goto c
	}
	if B&3 != 0 {
		goto c
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5606(m, o, B)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dx = m.G1
	if dx == bm {
		az = o
		aA = X
		aB = bm
		goto d
	}
	goto c
aD:
	*(*int32)(unsafe.Add(a, uint32(o+16))) = 0
	goto aE
aF:
	m.StepsLeft = b - 1
	dA = Fn5957(m, o, n)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		az = o
		aA = X
		aB = 2
		goto d
	}
	bn = dA
	goto aG
aH:
	bo = bn
	goto j
H:
	aD = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aD
	br = aD + 8
	aE = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(br))) = aE + 28
	bs = aE + 32
	dP = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(aE+4)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	d = bt
	e = aD
	f = dP
	goto I
J:
	dR = m.G1
	if dR == 2 {
		goto aL
	}
	aa = Z
aM:
	dY = m.G1
	dZ = m.G1
	if dZ == 2 {
		goto aN
	}
	bu = 0
aO:
	if base.B2i32(dY == 0)|base.B2i32(bu == 0) != 0 {
		goto aP
	}
	bv = aa
aQ:
	d8 = m.G1
	if d8 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ej = m.G1
	if ej == 1 {
		r = d
		s = c
		t = Z
		u = e
		v = f
		w = 2
		goto a
	}
	E = bx
	goto K
aL:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	aa = dX
	goto aM
aS:
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = 0
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	bw = 4
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + bw
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = aa
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + bw
	bx = 0
	goto l
aN:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bu = d5
	goto aO
aP:
	m.StepsLeft = b - 1
	d6 = Fn7622(m, aa, 8, 25247368, 3409)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		goto aS
	}
	bv = d6
	goto aQ
aR:
	bx = bv
	goto l
L:
	by = d
	goto M
N:
	bz = ek
	goto O
P:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(h == 3) != 0 {
		goto aT
	}
	aI = E
aU:
	e3 = m.G1
	if e3 == 0 {
		b1 = c
		b2 = aI
		goto X
	}
	i = aI
	goto Q
aT:
	ab = 0
	en = m.G1
	if en == 2 {
		goto aV
	}
	p = E
	bA = ab
	bB = ab
	bC = ab
aW:
	ew = m.G1
	if ew == 2 {
		goto aX
	}
	ad = ab
aY:
	eD = m.G1
	if eD == 0 {
		goto aZ
	}
	af = bA
	C = bB
	ag = bC
a0:
	eH = m.G1
	bF = 0
	if base.B2i32(eH == bF)|base.B2i32(ad == bF) != 0 {
		goto a1
	}
	q = af
a2:
	eK = m.G1
	if eK == 0 {
		goto a3
	}
	ah = ag
a4:
	eL = m.G1
	if eL == 0 {
		goto a5
	}
a6:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(ad == 1) != 0 {
		goto a7
	}
e:
	eO = m.G1
	if eO == 0 {
		goto a8
	}
a9:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(ad == 2) != 0 {
		goto ba
	}
	bH = p
bb:
	eS = m.G1
	if eS == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	e2 = m.G1
	if e2 == 1 {
		r = d
		s = c
		t = E
		u = e
		v = f
		w = 3
		goto a
	}
	aI = bI
	goto aU
aV:
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq - 16
	er = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(er)))
	es = *(*int32)(unsafe.Add(a, uint32(ac)))
	et = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	eu = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	p = es
	bA = ev
	bB = et
	bC = eu
	goto aW
f:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = aH
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = p
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aG
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 16
	bI = 0
	goto m
aX:
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez - 4
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	ad = eC
	goto aY
aZ:
	bD = *(*int32)(unsafe.Add(a, uint32(p)))
	if bD&32768 == 0 {
		goto bd
	}
	eE = *(*int32)(unsafe.Add(a, uint32(p+28)))
	ae = eE
be:
	eF = *(*int32)(unsafe.Add(a, _consts[95]))
	eG = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if 4 < uint32(ae) {
		goto n
	}
	if uint32(ae) <= 2 {
		goto n
	}
	bE = ae<<3 + 20
bf:
	af = bE
	C = eG
	ag = eF
	goto a0
bd:
	ae = int32(uint32(bD)>>16) & 15
	goto be
n:
	bE = 40
	goto bf
a1:
	m.StepsLeft = b - 1
	eI = Fn5602(m, ag, 8, af)
	a = m.M
	b = m.StepsLeft
	eJ = m.G1
	if eJ == 1 {
		aF = af
		aG = ag
		aH = 0
		goto f
	}
	q = eI
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = C
	ah = base.B2i32(C == 0)
	goto a4
a5:
	if ah != 0 {
		goto e
	}
	if C&3 != 0 {
		goto e
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5606(m, q, C)
	a = m.M
	b = m.StepsLeft
	bG = 1
	eN = m.G1
	if eN == bG {
		aF = q
		aG = ah
		aH = bG
		goto f
	}
	goto e
a8:
	*(*int32)(unsafe.Add(a, uint32(q+16))) = 0
	goto a9
ba:
	m.StepsLeft = b - 1
	eQ = Fn5957(m, q, p)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		aF = q
		aG = ah
		aH = 2
		goto f
	}
	bH = eQ
	goto bb
bc:
	bI = bH
	goto m
R:
	e5 = m.G1
	if e5 == 2 {
		goto bg
	}
	aj = c
bh:
	fc = m.G1
	fd = m.G1
	if fd == 2 {
		goto bi
	}
	bJ = 0
bj:
	if base.B2i32(fc == 0)|base.B2i32(bJ == 0) != 0 {
		goto bk
	}
	bK = aj
bl:
	fm = m.G1
	if fm == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	fx = m.G1
	if fx == 1 {
		r = d
		s = c
		t = i
		u = e
		v = f
		w = 4
		goto a
	}
	g = bM
	goto S
bg:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	aj = fb
	goto bh
bn:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = 0
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + bL
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = aj
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + bL
	bM = 0
	goto o
bi:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 4
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	bJ = fj
	goto bj
bk:
	m.StepsLeft = b - 1
	fk = Fn7622(m, aj, 8, 25247368, 3409)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto bn
	}
	bK = fk
	goto bl
bm:
	bM = bK
	goto o
T:
	if g == 0 {
		ar = d
		K = g
		as = i
		at = e
		au = f
		goto b
	}
	if g&3 != 0 {
		ar = d
		K = g
		as = i
		at = e
		au = f
		goto b
	}
	fz = *(*int32)(unsafe.Add(a, uint32(g)))
	if fz&31 != 8 {
		ar = d
		K = g
		as = i
		at = e
		au = f
		goto b
	}
	goto U
V:
	aJ = 0
	fB = m.G1
	if fB == 2 {
		goto bo
	}
	j = g
	G = i
	aK = 1
	aL = aJ
	aM = aJ
bp:
	fL = m.G1
	if fL == 2 {
		goto bq
	}
	ak = aJ
br:
	fS = m.G1
	if fS != 0 {
		goto bs
	}
	al = base.B2i32(aK == 0)
bt:
	fT = m.G1
	if fT == 0 {
		goto bu
	}
	an = al
	H = aL
	I = aM
bv:
	fX = m.G1
	bS = 0
	if base.B2i32(fX == bS)|base.B2i32(ak == bS) != 0 {
		goto bw
	}
	k = an
bx:
	f0 = m.G1
	if f0 == 0 {
		goto by
	}
	aN = H
bz:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(ak == 1) != 0 {
		goto bA
	}
	bV = j
bB:
	ap = bV
	bW = k
	bX = aN
	bY = I
bC:
	f5 = m.G1
	if base.B2i32(f5 == 0)|base.B2i32(ak == 2) != 0 {
		goto bD
	}
bE:
	f7 = m.G1
	if f7 == 0 {
		goto bF
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	gh = m.G1
	if gh == 1 {
		r = d
		s = g
		t = i
		u = e
		v = f
		w = 5
		goto a
	}
	b0 = bZ
	goto W
bo:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 20
	fF = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(F)))
	fH = *(*int32)(unsafe.Add(a, uint32(F)+8))
	fI = *(*int32)(unsafe.Add(a, uint32(F)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(F)+16))
	fK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	j = fG
	G = fK
	aK = fH
	aL = fI
	aM = fJ
	goto bp
g:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = aS
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aO
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = aR
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 20
	bZ = 0
	goto p
bq:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	ak = fR
	goto br
bs:
	al = aK
	goto bt
bu:
	if al != 0 {
		ap = j
		bW = al
		bX = aL
		bY = aM
		goto bC
	}
	fU = *(*int32)(unsafe.Add(a, _consts[95]))
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if bN&32768 == 0 {
		goto bG
	}
	fV = *(*int32)(unsafe.Add(a, uint32(j+28)))
	bO = fV
bH:
	bP = *(*int32)(unsafe.Add(a, uint32(G)))
	if bP&32768 == 0 {
		goto bI
	}
	fW = *(*int32)(unsafe.Add(a, uint32(G+28)))
	bQ = fW
bJ:
	am = bO + bQ
	if 4 < uint32(am) {
		goto q
	}
	if uint32(am) <= 2 {
		goto q
	}
	bR = am<<3 + 20
bK:
	an = bR
	H = am
	I = fU
	goto bv
q:
	bR = 40
	goto bK
bG:
	bO = int32(uint32(bN)>>16) & 15
	goto bH
bI:
	bQ = int32(uint32(bP)>>16) & 15
	goto bJ
bw:
	m.StepsLeft = b - 1
	fY = Fn5602(m, I, 8, an)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == 1 {
		aO = j
		aP = an
		aQ = H
		aR = I
		aS = 0
		goto g
	}
	k = fY
	goto bx
by:
	*(*int64)(unsafe.Add(a, uint32(k+12))) = 2
	if 5 <= uint32(H) {
		goto bL
	}
	bT = H
bM:
	aN = bT
	goto bz
bL:
	f1 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = f1 | 32768
	ao = k + 16
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(ao)+16)) = a4
	*(*int64)(unsafe.Add(a, uint32(ao)+8)) = a4
	*(*int64)(unsafe.Add(a, uint32(ao))) = a4
	bT = ao
	goto bM
bA:
	m.StepsLeft = b - 1
	f3 = Fn5957(m, k, j)
	a = m.M
	b = m.StepsLeft
	bU = 1
	f4 = m.G1
	if f4 == bU {
		aO = j
		aP = k
		aQ = aN
		aR = I
		aS = bU
		goto g
	}
	bV = f3
	goto bB
bD:
	m.StepsLeft = b - 1
	Fn5944(m, G, 2902, ap)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		aO = ap
		aP = bW
		aQ = bX
		aR = bY
		aS = 2
		goto g
	}
	goto bE
bF:
	bZ = ap
	goto p
Y:
	aT = e + 8
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU+4))) = f
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU - 28
	b3 = aU
	b4 = aT
	goto Z
aa:
	m.G0 = P + 16
	m.StepsLeft = b
	return aq
ab:
	b5 = 0
	gl = m.G1
	if gl == 2 {
		goto bN
	}
	L = K
	a0 = 8
	b6 = b5
bO:
	gu = m.G1
	if gu == 2 {
		goto bP
	}
	a1 = b5
bQ:
	gB = m.G1
	gC = m.G1
	if gC != 0 {
		goto bR
	}
	av = base.B2i32(L != 10)
bS:
	if av != 0 {
		goto bT
	}
	b7 = 1
bU:
	if b7 != 0 {
		goto bV
	}
bW:
	gG = m.G1
	if gG == 0 {
		goto bX
	}
	a2 = av
bY:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(a1 == 1) != 0 {
		goto bZ
	}
b0:
	gK = m.G1
	if gK == 0 {
		goto b1
	}
b2:
	gU = m.G1
	if gU == 1 {
		r = ar
		s = K
		t = as
		u = at
		v = au
		w = 6
		goto a
	}
	goto ac
bN:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 12
	gq = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	gs = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	gt = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	L = gr
	a0 = gs
	b6 = gt
	goto bO
r:
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = cc
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 4
	gQ = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = L
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = cb
	gR = m.G2
	gS = m.G2
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = gT + 12
	goto b2
bP:
	gv = m.G2
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = gx - 4
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	a1 = gA
	goto bQ
bR:
	av = b6
	goto bS
bT:
	b7 = gB
	goto bU
bV:
	gD = m.G1
	b8 = 0
	if base.B2i32(gD == b8)|base.B2i32(a1 == b8) != 0 {
		goto b3
	}
b4:
	gF = m.G1
	if gF == 0 {
		goto b5
	}
	goto bW
b3:
	b9 = 0
	m.StepsLeft = b - 1
	Fn5066(m, 25280635, b9)
	a = m.M
	b = m.StepsLeft
	gE = m.G1
	if gE == 1 {
		cb = av
		cc = b9
		goto r
	}
	goto b4
b5:
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	m.StepsLeft = b - 1
	gH = Fn5080(m, L)
	a = m.M
	b = m.StepsLeft
	a2 = gH
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn5079(m, L, a2, a0)
	a = m.M
	b = m.StepsLeft
	ca = 1
	gJ = m.G1
	if gJ == ca {
		cb = a2
		cc = ca
		goto r
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int32)(unsafe.Add(a, _consts[54]))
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
	V = Fn11093(m)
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
	a3 = *(*int32)(unsafe.Add(a, _consts[96]))
	j = a3
	C = Z
	goto j
k:
	ab = 0
	m.StepsLeft = f - 1
	Fn5036(m, j, 25209633, ab)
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
func Fn11480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	s = 27872512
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
	m.StepsLeft = b - 1
	ac = Fn11093(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ac
	a6 = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+12)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+328)))
	N = a8
	O = L
	goto L
M:
	m.StepsLeft = b - 1
	ba = Fn5613(m, N, J, K, s)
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
	if u == 27872512 {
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
	Fn5076(m, t, 27872512)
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
	Fn5606(m, c, g)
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
	al = *(*int32)(unsafe.Add(a, _consts[54]))
	if al != 0 {
		T = al
		goto e
	}
	am = *(*int32)(unsafe.Add(a, _consts[37]))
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
	Fn5077(m, c, 25177805)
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
func Fn11642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	Fn11633(m, w, d, 27876344, x, 3)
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
	aT = Fn11565(m, d, 24, 4)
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
	Fn11665(m)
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
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 25229198
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 25298882
	*(*int32)(unsafe.Add(a, uint32(l))) = 25339891
	L = l
	goto W
X:
	m.StepsLeft = b - 1
	bz = Fn12631(m, 28475104, 25402088, L)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto ab
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn12484(m)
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
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25229198
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25298882
	*(*int32)(unsafe.Add(a, uint32(n))) = 25263776
	N = n
	goto ah
ai:
	m.StepsLeft = b - 1
	b6 = Fn12631(m, 28475104, 25402088, N)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		goto am
	}
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn12484(m)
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
func Fn12140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, aH, aI, aJ, aK, aL, n, aM, aN, aO, aP, aQ, c, i, r, D int32
	var T, aR, aS, aT, aU, aV, aW, aX, o, aY, aZ, U, d, a0, V, a1 int32
	var W, a2, a3, p, X, Y, a4, Z, a5, aa, a6, a7, s, E, ab, ac int32
	var a8, ad, a9, ae, ba, bb, t, u, bc, af, v, bd, be, bf, bg, bh int32
	var f, bi, bj, bk, bl, bm, bn, bo, w, F, G, H, I, J, ag, bp int32
	var bq, br, bs, bt, bu, bv, ah, bw, ai, g, aj, bx, by, K, ak, al int32
	var x, bz, am, bA, bB, an, e, bC, bD, bE, bF, bG, bH, bI, bJ, h int32
	var bK, bL, bM, ao, bN, L, bO, y, z, bP, ap, bQ, bR, bS, bT, bU int32
	var bV, bW, aq, bX, bY, bZ, b0, b1, b2, b3, ar, b4, b5, j, N, b6 int32
	var as, b7, b8, b9, ca, cb, cc, cd, ce, at, cf, cg, ch, ci, cj, au int32
	var ck, cl, O, P, cm, av, cn, co, cp, cq, cr, cs, ct, aw, cu, cv int32
	var cw, cx, cy, cz, cA, ax, cB, cC, k, Q, cD, ay, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, az, cM, cN, cO, cP, cQ, cR, cS, aA, aB, cT, aC int32
	var cU, cV, cW, cX, cY, cZ, c0, aD, c1, c2, c3, c4, c5, c6, c7, aE int32
	var c8, c9, l, R, da, aF, db, dc, dd, de, df, dg, dh, di, aG, dj int32
	var dk, dl, dm, dn, do, dp, A, B, C, dq, dr, ds, dt, du, dv, q int32
	var dw, dx, dy int32
	var dz, dA int64
	_, _, _ = b7, cE, db
	S = 0
	aH = m.G1
	if aH == 2 {
		goto e
	}
	c = l0
	i = l2
	r = l3
	D = l4
	T = S
f:
	aR = m.G1
	if aR == 2 {
		goto g
	}
	o = S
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
	t = c
	u = D
l:
	bc = m.G1
	af = 0
	if base.B2i32(bc == af)|base.B2i32(o == af) != 0 {
		goto m
	}
	L = t
n:
	bO = m.G1
	if bO == 0 {
		goto o
	}
	y = L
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
	O = y
	P = z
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
	aA = O
	aB = P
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
	c = aM
	i = aN
	r = aO
	D = aP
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
	m.StepsLeft = b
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
	if D == 0 {
		goto A
	}
B:
	ac = c + 28
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	a9 = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = a9 - ae
	ba = *(*int32)(unsafe.Add(a, uint32(c+172)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae - ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	dz = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = dz
	t = bb
	u = ad
	goto l
A:
	V = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(c+308)))
	W = base.B2i32(uint32(a1) <= uint32(i))
	if W == V {
		goto C
	}
	p = V
D:
	X = *(*int32)(unsafe.Add(a, uint32(c+288)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+12)))
	if uint32(p) < uint32(Y) {
		y = c
		z = p
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(X+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(c+292)))
	a5 = *(*int32)(unsafe.Add(a, uint32(Z+p*24+16)))
	if a4-a5 != r {
		y = c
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
		O = c
		P = s
		goto s
	}
	E = Z + s*24 + 12
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if ab == -1 {
		aA = c
		aB = E
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
	goto B
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(c+304)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+i<<2)))
	p = a3
	goto D
E:
	a6 = *(*int32)(unsafe.Add(a, uint32(c+304)))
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
	F = u
	G = v
	H = d
	I = i
	J = r
	ag = v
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
	L = ao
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
	F = bo
	G = bj
	H = bk
	I = bl
	J = bm
	ag = bn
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
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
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
	K = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ak = by - K
	al = g + K
	x = (-12 - al) & 3
	if uint32(ak) < uint32(x) {
		goto d
	}
	if !(uint32(ak-x) < 24) {
		*(*int32)(unsafe.Add(a, uint32(g+8))) = x + K + 24
		e = x + (al + 12)
		goto Q
	}
d:
	goto N
O:
	m.StepsLeft = b - 1
	bA = Fn11565(m, w, 24, 4)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto S
	}
	an = bA
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(G)
	bD = 97
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bD)
	dA = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dA
	ao = e
	goto c
o:
	m.G0 = d + 16
	m.StepsLeft = b
	return L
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
	N = aq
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
	*(*int32)(unsafe.Add(a, uint32(cg))) = N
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
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 25285191
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 25298746
	*(*int32)(unsafe.Add(a, uint32(j))) = 25245690
	N = j
	goto Y
Z:
	m.StepsLeft = b - 1
	b7 = Fn12631(m, 28475104, 25402088, N)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto ad
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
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
	Q = aw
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
		A = O
		B = P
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
	*(*int32)(unsafe.Add(a, uint32(cN))) = Q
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
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 25185522
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 25298746
	*(*int32)(unsafe.Add(a, uint32(k))) = 25214318
	Q = k
	goto aj
ak:
	m.StepsLeft = b - 1
	cE = Fn12631(m, 28475104, 25402088, Q)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		goto ao
	}
	goto al
am:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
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
	R = aD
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
	*(*int32)(unsafe.Add(a, uint32(dk))) = R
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
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 25293844
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 25298746
	*(*int32)(unsafe.Add(a, uint32(l))) = 25350044
	R = l
	goto au
av:
	m.StepsLeft = b - 1
	db = Fn12631(m, 28475104, 25402088, R)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		goto az
	}
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn12484(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12193(m *base.Module, l0 int32, l1 int32) int32 {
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
	bU = Fn12179(m, c, A, t)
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
	Fn12178(m, c, C, u, 27887956)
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25267478
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	cJ = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = cJ
	T = bs + 276
	U = Q - d
	V = bs + 4
	goto C
D:
	m.StepsLeft = b - 1
	Fn11637(m, V, T, d, U, 253, f)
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
	Fn12177(m, aS, d, aT, 25267478, 27)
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
func Fn12286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	aZ = *(*int32)(unsafe.Add(a, _consts[97]))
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
	bh = Fn7612(m, z, K, L, ad)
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
	bx = Fn7602(m, r)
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
	ak = 28515400
ae:
	bB = *(*int32)(unsafe.Add(a, uint32(ak)))
	A = c + 16
	B = bB
	goto x
ad:
	ak = 28515404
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
	bT = Fn7612(m, C, P, Q, am)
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
	b9 = Fn7602(m, i)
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
	Fn3981(m, u, e, i)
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
	ch = Fn7602(m, u)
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
func Fn12530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var d, s, j, k, f, l, n, g, e, t, o, c, u, p, v, i int32
	var h, w, q int32
	var r int64
	d = *(*int32)(unsafe.Add(b, _consts[98]))
	s = *(*int32)(unsafe.Add(b, _consts[99]))
	if d == s {
		goto d
	}
e:
	c = l1
a:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch u - 46 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	m.StepsLeft = a - 1
	v = Fn12676(m, c)
	b = m.M
	a = m.StepsLeft
	i = v + 1
	m.StepsLeft = a - 1
	h = Fn12689(m, i)
	b = m.M
	a = m.StepsLeft
	if h == 0 {
		goto c
	}
	if i == 0 {
		goto c
	}
	base.MemoryCopy(m, h, c, i)
c:
	if h == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(b, _consts[98])) = d + 1
	w = *(*int32)(unsafe.Add(b, _consts[100]))
	q = w + d<<3
	*(*int32)(unsafe.Add(b, uint32(q)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(q))) = h
	m.StepsLeft = a
	return 0
d:
	j = *(*int32)(unsafe.Add(b, _consts[100]))
	k = 8
	if d != 0 {
		goto j
	}
	f = 4
k:
	r = base.I64_extend_i32_u(k) * base.I64_extend_i32_u(f)
	l = base.I32_wrap_i64(r)
	if uint32(k|f) < 65536 {
		g = l
		goto l
	}
	if base.I32_wrap_i64(int64(uint64(r)>>32)) != 0 {
		goto m
	}
	n = l
n:
	g = n
l:
	m.StepsLeft = a - 1
	e = Fn12690(m, g)
	b = m.M
	a = m.StepsLeft
	if e == 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(e-4))))
	if t&3 == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryFill(m, e, int32(0), g)
b:
	if e == 0 {
		goto o
	}
	o = d << 3
	if o != 0 {
		goto p
	}
q:
	*(*int32)(unsafe.Add(b, _consts[99])) = f
	*(*int32)(unsafe.Add(b, _consts[100])) = e
	m.StepsLeft = a - 1
	Fn12693(m, j)
	b = m.M
	a = m.StepsLeft
	goto e
j:
	f = d << 1
	goto k
m:
	n = -1
	goto n
o:
	m.StepsLeft = a
	return -1
p:
	base.MemoryCopy(m, e, j, o)
	goto q
f:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if p == 0 {
		c = c + 1
		goto a
	}
	if p != 47 {
		goto h
	}
	c = c + 2
	goto a
g:
	c = c + 1
	goto a
i:
	m.StepsLeft = a
	return -1
}
