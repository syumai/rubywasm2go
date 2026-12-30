package p105

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p95"
	"math"
	"unsafe"
)

func Fn395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, bs, bt, bu, bv, bw, t, bx, by, bz, bA, bB, bC, n, o, q int32
	var aJ, aK, aj, bD, bE, bF, bG, bH, bI, bJ, f, bK, bL, aL, J, u int32
	var bM, aM, aN, bN, aO, bO, aP, ak, aQ, bP, bQ, aR, al, e, bR, bS int32
	var am, aS, bT, aT, bU, bV, aU, bW, D, bX, aV, an, bY, bZ, b0, b1 int32
	var b2, v, b3, b4, b5, b6, b7, b8, K, ao, ap, aq, ar, aW, b9, ca int32
	var cb, cc, cd, ce, cf, aX, cg, ch, as, ci, aY, cj, ck, aZ, cl, cm int32
	var cn, co, cp, cq, cr, w, cs, ct, cu, a0, cv, at, cw, d, c, cx int32
	var a1, au, cy, a2, a3, a4, cz, L, N, cA, cB, cC, cD, cE, cF, O int32
	var cG, cH, cI, cJ, P, av, aw, ax, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var a5, a6, cS, cT, a7, cU, cV, cW, cX, cY, cZ, c0, Q, c1, c2, c3 int32
	var a8, a9, c4, R, c5, c6, S, c7, c8, c9, ba, bb, E, da, db, r int32
	var bc, dc, dd, de, T, df, dg, dh, U, di, dj, bd, x, ay, dk, dl int32
	var dm, V, dn, do, dp, p, dq, dr, ds, W, dt, du, dv, X, dw, be int32
	var az, dx, Y, y, dy, bf, aA, dz, dA, dB, Z, dC, dD, dE, aa, dF int32
	var dG, bg, z, aB, dH, dI, dJ, ab, dK, dL, dM, s, dN, dO, dP, ac int32
	var dQ, dR, dS, ad, dT, bh, bi, F, G, A, H, dU, I, ae, af, ag int32
	var ah, dV, bj, dW, dX, dY, dZ, d0, aC, d1, d2, d3, ai, aD, aE, d4 int32
	var d5, d6, d7, d8, d9, ea, aF, eb, bk, ec, ed, aG, ee, bl, ef, eg int32
	var bm, bn, eh, ei, ej, ek, el, em, aH, en, eo, ep, eq, er, bo, bp int32
	var aI, bq, br, es, et, eu, ev, g, h, i, j, k, l, ew, ex, ey int32
	var ez, eA, eB, B, eC, eD, eE int32
	_ = et
	C = 0
	bs = m.G1
	if bs == 2 {
		goto i
	}
	n = l0
	o = l1
	q = l2
	aJ = C
	aK = C
	aj = C
j:
	bD = m.G1
	if bD == 2 {
		goto k
	}
	f = C
l:
	bK = m.G1
	if bK == 0 {
		goto m
	}
	J = aJ
	u = aK
n:
	bM = m.G1
	if bM == 0 {
		goto o
	}
	aR = C
	al = J
	e = aj
p:
	bR = m.G1
	if bR == 0 {
		goto q
	}
	D = al
r:
	bX = m.G1
	aV = 0
	if base.B2i32(bX == aV)|base.B2i32(f == aV) != 0 {
		goto s
	}
	at = q
t:
	cw = m.G1
	if cw == 0 {
		F = n
		G = o
		A = at
		H = D
		goto b
	}
	d = at
	c = D
u:
	cx = m.G1
	if cx == 0 {
		goto v
	}
	au = n
w:
	cy = m.G1
	if cy == 0 {
		goto x
	}
	L = au
	N = o
y:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(f == 1) != 0 {
		goto z
	}
	R = L
A:
	c5 = m.G1
	if c5 == 0 {
		goto B
	}
	S = N
C:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	ba = R
E:
	bb = S
	E = ba
F:
	da = m.G1
	db = m.G1
	if db != 0 {
		goto G
	}
	r = base.B2i32(0 <= E)
H:
	if r != 0 {
		goto I
	}
	bc = 1
J:
	if bc != 0 {
		goto K
	}
	Y = E
	y = r
L:
	dy = m.G1
	if dy == 0 {
		goto M
	}
	aA = Y
N:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 9) != 0 {
		goto O
	}
	Z = aA
P:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 10) != 0 {
		goto Q
	}
	aa = Z
R:
	dF = m.G1
	if dF == 0 {
		goto S
	}
	bg = aa
T:
	z = bg
	aB = y
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(f == 11) != 0 {
		goto V
	}
	ab = aB
W:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(f == 12) != 0 {
		goto X
	}
	s = z
Y:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(f == 13) != 0 {
		goto Z
	}
	ac = ab
aa:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(f == 14) != 0 {
		goto ab
	}
	ad = ac
ac:
	dT = m.G1
	if dT == 0 {
		goto ad
	}
	bi = ad
ae:
	F = s
	G = bi
	A = d
	H = c
b:
	dU = m.G1
	if dU == 0 {
		goto af
	}
	I = F
	ae = G
	af = A
	ag = H
	ah = e
c:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 15) != 0 {
		goto ag
	}
ah:
	er = m.G1
	if er == 0 {
		goto ai
	}
	bo = I
	bp = ae
	aI = af
	bq = ag
	br = ah
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 16) != 0 {
		goto aj
	}
e:
	ev = m.G1
	if ev == 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 24
	bw = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	by = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(t)+20))
	n = bx
	o = by
	q = bz
	aJ = bA
	aK = bC
	aj = bB
	goto j
a:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = l
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = u
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 24
	m.StepsLeft = b
	return 0
k:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	f = bJ
	goto l
m:
	bL = m.G0
	aL = bL - 16
	m.G0 = aL
	J = base.B2i32(n <= 0)
	u = aL
	goto n
o:
	if J != 0 {
		I = n
		ae = o
		af = q
		ag = J
		ah = aj
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	aN = 3
	if n != 1 {
		goto ak
	}
	aO = aN
al:
	bO = m.G0
	aP = 16
	ak = bO - aP
	m.G0 = ak
	m.StepsLeft = b - 1
	aQ = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = aQ
	bP = *(*int32)(unsafe.Add(a, uint32(aQ+8)))
	m.StepsLeft = b - 1
	bQ = Fn10719(m, bP)
	a = m.M
	b = m.StepsLeft
	m.G0 = ak + aP
	aR = base.B2i32(bQ != 0)
	al = aM
	e = aO
	goto p
ak:
	if n != 2 {
		I = n
		ae = o
		af = q
		ag = aM
		ah = aN
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aO = bN
	goto al
q:
	if aR != 0 {
		d = q
		c = al
		goto u
	}
	bS = m.G0
	am = bS - 16
	m.G0 = am
	m.StepsLeft = b - 1
	aS = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aS
	bT = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	aT = Fn10743(m, bT)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto am
	}
	aU = 0
an:
	m.G0 = am + 16
	m.StepsLeft = b - 1
	bW = Fn9892(m, aU)
	a = m.M
	b = m.StepsLeft
	D = bW
	goto r
am:
	bU = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU+32)))
	aU = bV
	goto an
s:
	an = 0
	bY = m.G1
	if bY == 2 {
		goto ao
	}
	K = q
	ao = D
	ap = n
	aq = o
	ar = an
	aW = an
ap:
	b9 = m.G1
	if b9 == 2 {
		goto aq
	}
	aX = an
ar:
	cg = m.G1
	if cg == 0 {
		goto as
	}
	as = aW
at:
	ci = m.G1
	aY = 0
	if base.B2i32(ci == aY)|base.B2i32(aX == aY) != 0 {
		goto au
	}
	aZ = K
av:
	cl = m.G1
	if cl == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cv = m.G1
	if cv == 1 {
		g = n
		h = o
		i = q
		j = D
		k = e
		l = 0
		goto a
	}
	at = a0
	goto t
ao:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 24
	b2 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(v)))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	K = b3
	ao = b4
	ap = b5
	aq = b6
	ar = b7
	aW = b8
	goto ap
ax:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = as
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 24
	a0 = 0
	goto f
aq:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aX = cf
	goto ar
as:
	m.StepsLeft = b - 1
	ch = Fn5187(m)
	a = m.M
	b = m.StepsLeft
	as = ch
	goto at
au:
	m.StepsLeft = b - 1
	cj = Fn4813(m, K, ao, ap, aq, ar, as)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto ax
	}
	aZ = cj
	goto av
aw:
	a0 = aZ
	goto f
v:
	a1 = 1
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = a1
	au = base.B2i32(e&a1 == 0)
	goto w
x:
	if au != 0 {
		cz = *(*int32)(unsafe.Add(a, _consts[0]))
		L = cz
		N = u + 12
		goto y
	}
	a2 = e >> 1
	a3 = 0
	a4 = base.B2i32(a3 < a2)
	bb = a4
	E = a4 - base.B2i32(a2 < a3)
	goto F
z:
	cB = m.G1
	if cB == 2 {
		goto ay
	}
	P = e
	av = L
	aw = 1
	ax = N
az:
	cK = m.G1
	cL = m.G1
	if cL == 2 {
		goto aA
	}
	a5 = 0
aB:
	if base.B2i32(cK == 0)|base.B2i32(a5 == 0) != 0 {
		goto aC
	}
	a7 = P
aD:
	cU = m.G1
	if cU == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a9 = 1
	c4 = m.G1
	if c4 == a9 {
		g = L
		h = N
		i = d
		j = c
		k = e
		l = a9
		goto a
	}
	R = a8
	goto A
ay:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(O)))
	cH = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = cG
	av = cH
	aw = cI
	ax = cJ
	goto az
aF:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = 0
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = ax
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	a8 = 0
	goto g
aA:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	a5 = cR
	goto aB
aC:
	a6 = 1
	m.StepsLeft = b - 1
	cS = Fn10805(m, P, av, aw, ax, a6)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == a6 {
		goto aF
	}
	a7 = cS
	goto aD
aE:
	a8 = a7
	goto g
B:
	c6 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	S = c6
	goto C
D:
	m.StepsLeft = b - 1
	c8 = Fn4132(m, R, e, S)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		g = R
		h = S
		i = d
		j = c
		k = e
		l = 2
		goto a
	}
	ba = c8
	goto E
G:
	r = bb
	goto H
I:
	bc = da
	goto J
K:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(f == 3) != 0 {
		goto aG
	}
	T = E
aH:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 4) != 0 {
		goto aI
	}
	U = T
aJ:
	di = m.G1
	if di == 0 {
		goto aK
	}
	bd = U
aL:
	x = bd
	ay = r
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(f == 5) != 0 {
		goto aN
	}
	V = ay
aO:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(f == 6) != 0 {
		goto aP
	}
	p = x
aQ:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 7) != 0 {
		goto aR
	}
	W = V
aS:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(f == 8) != 0 {
		goto aT
	}
	X = W
aU:
	dw = m.G1
	if dw == 0 {
		goto aV
	}
	az = X
aW:
	dx = m.G1
	if dx == 0 {
		F = p
		G = az
		A = d
		H = c
		goto b
	}
	Y = p
	y = az
	goto L
aG:
	m.StepsLeft = b - 1
	dd = Fn398(m, d, c)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		g = E
		h = r
		i = d
		j = c
		k = e
		l = 3
		goto a
	}
	T = dd
	goto aH
aI:
	m.StepsLeft = b - 1
	dg = Fn4132(m, T, d, c)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		g = T
		h = r
		i = d
		j = c
		k = e
		l = 4
		goto a
	}
	U = dg
	goto aJ
aK:
	dj = base.B2i32(U < 0)
	if U < 0 {
		F = dj
		G = r
		A = d
		H = c
		goto b
	}
	bd = d
	goto aL
aN:
	m.StepsLeft = b - 1
	dl = Fn10971(m, x)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		g = x
		h = ay
		i = d
		j = c
		k = e
		l = 5
		goto a
	}
	V = dl
	goto aO
aP:
	m.StepsLeft = b - 1
	do = Fn384(m, x, e)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		g = x
		h = V
		i = d
		j = c
		k = e
		l = 6
		goto a
	}
	p = do
	goto aQ
aR:
	m.StepsLeft = b - 1
	dr = Fn398(m, p, c)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		g = p
		h = V
		i = d
		j = c
		k = e
		l = 7
		goto a
	}
	W = dr
	goto aS
aT:
	m.StepsLeft = b - 1
	du = Fn4132(m, W, p, c)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		g = p
		h = W
		i = d
		j = c
		k = e
		l = 8
		goto a
	}
	X = du
	goto aU
aV:
	be = base.B2i32(0 <= X)
	if 0 <= X {
		x = p
		ay = be
		goto aM
	}
	az = be
	goto aW
M:
	bf = base.B2i32(Y == 0)
	if Y == 0 {
		bo = bf
		bp = y
		aI = d
		bq = c
		br = e
		goto d
	}
	aA = bf
	goto N
O:
	m.StepsLeft = b - 1
	dA = Fn398(m, d, c)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		g = aA
		h = y
		i = d
		j = c
		k = e
		l = 9
		goto a
	}
	Z = dA
	goto P
Q:
	m.StepsLeft = b - 1
	dD = Fn4132(m, Z, d, c)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		g = Z
		h = y
		i = d
		j = c
		k = e
		l = 10
		goto a
	}
	aa = dD
	goto R
S:
	dG = base.B2i32(0 < aa)
	if 0 < aa {
		F = dG
		G = y
		A = d
		H = c
		goto b
	}
	bg = d
	goto T
V:
	m.StepsLeft = b - 1
	dI = Fn10971(m, z)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		g = z
		h = aB
		i = d
		j = c
		k = e
		l = 11
		goto a
	}
	ab = dI
	goto W
X:
	m.StepsLeft = b - 1
	dL = Fn384(m, z, e)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		g = z
		h = ab
		i = d
		j = c
		k = e
		l = 12
		goto a
	}
	s = dL
	goto Y
Z:
	m.StepsLeft = b - 1
	dO = Fn398(m, s, c)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		g = s
		h = ab
		i = d
		j = c
		k = e
		l = 13
		goto a
	}
	ac = dO
	goto aa
ab:
	m.StepsLeft = b - 1
	dR = Fn4132(m, ac, s, c)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		g = s
		h = ac
		i = d
		j = c
		k = e
		l = 14
		goto a
	}
	ad = dR
	goto ac
ad:
	bh = base.B2i32(ad <= 0)
	if ad <= 0 {
		z = s
		aB = bh
		goto U
	}
	bi = bh
	goto ae
af:
	m.G0 = u + 16
	m.StepsLeft = b
	return A
ag:
	bj = 2
	dW = m.G1
	if dW == bj {
		goto aX
	}
	ai = I
	aD = 1
	aE = bj
aY:
	d4 = m.G1
	if d4 == 2 {
		goto aZ
	}
	aF = 0
a0:
	eb = m.G1
	bk = 0
	if base.B2i32(eb == bk)|base.B2i32(aF == bk) != 0 {
		goto a1
	}
	aG = ai
a2:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(aF == 1) != 0 {
		goto a3
	}
a4:
	eg = m.G1
	if eg == 0 {
		goto a5
	}
a6:
	eq = m.G1
	if eq == 1 {
		g = I
		h = ae
		i = af
		j = ag
		k = ah
		l = 15
		goto a
	}
	goto ah
aX:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 12
	d0 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(aC)))
	d2 = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	d3 = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	ai = d1
	aD = d2
	aE = d3
	goto aY
h:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = bn
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = bm
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = aE
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 12
	goto a6
aZ:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	aF = ea
	goto a0
a1:
	m.StepsLeft = b - 1
	ec = Fn10738(m, ai, aD, aE)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		bm = ai
		bn = 0
		goto h
	}
	aG = ec
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5150(m, aG)
	a = m.M
	b = m.StepsLeft
	bl = 1
	ef = m.G1
	if ef == bl {
		bm = aG
		bn = bl
		goto h
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	et = Fn10971(m, aI)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		g = bo
		h = bp
		i = aI
		j = bq
		k = br
		l = 16
		goto a
	}
	goto e
	goto e
}
func Fn480(m *base.Module, l0 int32, l1 int32) {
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
	var ah, b4, ai, aj, R, ak, b5, b6, b7, b8, aZ, al, D, u, b9, S int32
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
	cG = Fn469(m, b)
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
	bN = Fn10772(m, z, 45, ae, N)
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
	bU = Fn10772(m, B, 43, aU, d)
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
	Fn5546(m, J, r)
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
	Fn475(m, b)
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
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
	cb = Fn10772(m, D, 45, a0, S)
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
	ci = Fn10772(m, E, 43, a4, V)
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
	Fn5546(m, J, v)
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
func Fn720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bo, bp, bq, br, bs, s, bt, bu, bv, bw, bx, by, q, v, c int32
	var aq, f, d, bz, bA, bB, bC, bD, bE, bF, e, bG, bH, ar, g, as int32
	var bI, bJ, at, au, bK, bL, bM, bN, bO, U, bP, bQ, bR, y, V, W int32
	var bS, bT, bU, bV, bW, bX, bY, X, bZ, av, b0, b1, Y, b2, aw, b3 int32
	var b4, ax, ay, b5, b6, b7, b8, b9, ca, Z, cb, cc, cd, ce, cf, cg int32
	var ch, ci, z, A, cj, az, ck, aA, cl, B, cm, cn, C, co, aB, cp int32
	var cq, aC, cr, cs, D, ct, aD, cu, cv, E, cw, cx, F, cy, aE, cz int32
	var cA, aa, cB, ab, ac, cC, aF, cD, cE, cF, cG, cH, cI, cJ, h, cK int32
	var cL, cM, cN, cO, cP, cQ, aG, cR, aH, cS, cT, aI, aJ, cU, aK, cV int32
	var cW, aL, G, cX, cY, cZ, c0, c1, c2, aM, c3, c4, c5, c6, c7, aN int32
	var c8, H, c9, da, I, db, aO, dc, dd, aP, ad, J, de, K, df, ae int32
	var dg, dh, di, dj, dk, aQ, dl, dm, L, aR, dn, do, dp, dq, dr, ds int32
	var dt, aS, du, aT, r, aU, dv, dw, dx, aV, dy, dz, af, dA, aW, dB int32
	var dC, dD, dE, dF, dG, dH, aX, dI, dJ, dK, aY, dL, aZ, dM, ag, a0 int32
	var dN, dO, a1, a2, N, p, w, dP, O, dQ, P, dR, dS, dT, dU, dV int32
	var Q, dW, dX, dY, dZ, R, ah, a3, a4, d0, d1, d2, d3, d4, d5, d6 int32
	var a5, d7, d8, d9, ai, aj, ea, a6, eb, ec, a7, ed, ee, ef, eg, eh int32
	var ei, ej, S, ek, el, em, a8, en, x, eo, a9, ep, eq, ak, ba, bb int32
	var al, am, T, bc, bd, be, bf, er, an, es, bg, et, bh, eu, bi, bj int32
	var ao, bk, bl, ev, ew, bm, bn, ex, ey, ap, ez, eA, eB, i, j, k int32
	var l, n, o, eC, eD, eE, eF, eG, eH, t, eI, eJ, eK int32
	u = 0
	bo = m.G1
	if bo == 2 {
		goto i
	}
	q = l0
	v = l1
	c = l2
	aq = u
	f = u
	d = u
j:
	bz = m.G1
	if bz == 2 {
		goto k
	}
	e = u
l:
	bG = m.G1
	if bG == 0 {
		goto m
	}
	g = aq
	as = u
n:
	bI = m.G1
	if bI == 0 {
		goto o
	}
p:
	bJ = m.G1
	at = 0
	if base.B2i32(bJ == at)|base.B2i32(e == at) != 0 {
		goto q
	}
r:
	cf = m.G1
	if cf == 0 {
		goto s
	}
t:
	cg = m.G1
	if cg == 0 {
		goto u
	}
	z = q
	A = v
v:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	B = A
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
	C = z
z:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	aC = C
B:
	cr = m.G1
	if cr == 0 {
		goto C
	}
	D = aC
D:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(e == 3) != 0 {
		goto E
	}
	E = D
F:
	cw = m.G1
	if cw == 0 {
		goto G
	}
	F = B
H:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
	aa = F
J:
	cB = m.G1
	if cB == 0 {
		ad = E
		J = aa
		goto K
	}
	ab = E
	ac = aa
L:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
	H = ab
N:
	c9 = m.G1
	if c9 == 0 {
		goto O
	}
	I = ac
P:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(e == 6) != 0 {
		goto Q
	}
	aP = H
R:
	ad = aP
	J = I
K:
	de = m.G1
	if de == 0 {
		goto S
	}
	K = ad
T:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
	aZ = K
V:
	dM = m.G1
	if dM == 0 {
		goto W
	}
	N = aZ
	p = c
	w = f
X:
	dP = m.G1
	if dP == 0 {
		goto Y
	}
	O = N
Z:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 8) != 0 {
		goto aa
	}
	x = d
ab:
	eo = m.G1
	if eo == 0 {
		goto ac
	}
	bm = O
	bn = x
ad:
	ex = m.G1
	if ex == 0 {
		goto ae
	}
	ap = bm
af:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 9) != 0 {
		goto ag
	}
ah:
	eB = m.G1
	if eB == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 24
	bs = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	bu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(s)+20))
	by = *(*int32)(unsafe.Add(a, uint32(s)+4))
	q = bt
	v = by
	c = bu
	aq = bv
	f = bw
	d = bx
	goto j
a:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = o
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = n
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 24
	m.StepsLeft = b
	return 0
k:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	e = bF
	goto l
m:
	bH = m.G0
	ar = bH - 16
	m.G0 = ar
	g = ar
	as = base.B2i32(q < 0)
	goto n
o:
	if as != 0 {
		goto aj
	}
	switch q {
	case 0:
		ab = q
		ac = v
		goto L
	case 1:
		goto t
	default:
	}
aj:
	goto p
q:
	au = 0
	bK = m.G1
	if bK == 2 {
		goto ak
	}
	y = q
	V = au
	W = 1
al:
	bS = m.G1
	if bS == 2 {
		goto am
	}
	X = au
an:
	bZ = m.G1
	av = 0
	if base.B2i32(bZ == av)|base.B2i32(X == av) != 0 {
		goto ao
	}
	Y = y
ap:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(X == 1) != 0 {
		goto aq
	}
ar:
	b4 = m.G1
	if b4 == 0 {
		goto as
	}
at:
	ce = m.G1
	if ce == 1 {
		i = q
		j = v
		k = c
		l = f
		n = d
		o = 0
		goto a
	}
	goto r
ak:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 12
	bO = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	bQ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(U)+8))
	y = bP
	V = bQ
	W = bR
	goto al
c:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = ay
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = W
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 12
	goto at
am:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	X = bY
	goto an
ao:
	m.StepsLeft = b - 1
	b0 = Fn10738(m, y, V, W)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		ax = y
		ay = 0
		goto c
	}
	Y = b0
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn5150(m, Y)
	a = m.M
	b = m.StepsLeft
	aw = 1
	b3 = m.G1
	if b3 == aw {
		ax = Y
		ay = aw
		goto c
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ch = *(*int32)(unsafe.Add(a, uint32(v)))
	ci = *(*int32)(unsafe.Add(a, _consts[1]))
	z = ch
	A = ci
	goto v
w:
	az = 0
	m.StepsLeft = b - 1
	ck = Fn10772(m, c, A, az, az)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cl = m.G1
	if cl == aA {
		i = z
		j = A
		k = c
		l = f
		n = d
		o = aA
		goto a
	}
	B = ck
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	cn = *(*int32)(unsafe.Add(a, _consts[2]))
	C = cn
	goto z
A:
	aB = 1
	m.StepsLeft = b - 1
	cp = Fn10772(m, c, C, aB, g)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == aB {
		i = C
		j = B
		k = c
		l = f
		n = d
		o = 2
		goto a
	}
	aC = cp
	goto B
C:
	cs = *(*int32)(unsafe.Add(a, _consts[3]))
	D = cs
	goto D
E:
	aD = 0
	m.StepsLeft = b - 1
	cu = Fn10772(m, c, D, aD, aD)
	a = m.M
	b = m.StepsLeft
	cv = m.G1
	if cv == 1 {
		i = D
		j = B
		k = c
		l = f
		n = d
		o = 3
		goto a
	}
	E = cu
	goto F
G:
	cx = *(*int32)(unsafe.Add(a, _consts[1]))
	F = cx
	goto H
I:
	aE = 0
	m.StepsLeft = b - 1
	cz = Fn10772(m, c, F, aE, aE)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		i = E
		j = F
		k = c
		l = f
		n = d
		o = 4
		goto a
	}
	aa = cz
	goto J
M:
	aF = 0
	cD = m.G1
	if cD == 2 {
		goto au
	}
	h = c
av:
	cK = m.G1
	if cK == 2 {
		goto aw
	}
	aG = aF
ax:
	cR = m.G1
	if cR != 0 {
		goto ay
	}
	aH = base.B2i32(h == 0)
az:
	cS = m.G1
	if cS == 0 {
		goto aA
	}
aB:
	cU = m.G1
	aK = 0
	if base.B2i32(cU == aK)|base.B2i32(aG == aK) != 0 {
		goto aC
	}
	aL = h
aD:
	G = aL
b:
	cX = m.G1
	if cX == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c8 = m.G1
	if c8 == 1 {
		i = ab
		j = ac
		k = c
		l = f
		n = d
		o = 5
		goto a
	}
	H = aN
	goto N
au:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	h = cJ
	goto av
aF:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = 0
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	aM = 4
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + aM
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = h
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + aM
	aN = 0
	goto d
aw:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	aG = cQ
	goto ax
ay:
	aH = aF
	goto az
aA:
	if aH != 0 {
		G = h
		goto b
	}
	if h&3 != 0 {
		G = h
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(h)))
	aI = cT & 31
	if int32(1)<<(uint(aI)%32)&1098768 != 0 {
		goto aG
	}
	aJ = 0
aH:
	if aJ != 0 {
		G = h
		goto b
	}
	goto aB
aG:
	aJ = base.B2i32(uint32(aI) <= 20)
	goto aH
aC:
	m.StepsLeft = b - 1
	cV = Fn7526(m, h, 2)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		goto aF
	}
	aL = cV
	goto aD
aE:
	aN = G
	goto d
O:
	da = *(*int32)(unsafe.Add(a, _consts[3]))
	I = da
	goto P
Q:
	aO = 0
	m.StepsLeft = b - 1
	dc = Fn10772(m, H, I, aO, aO)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		i = H
		j = I
		k = c
		l = f
		n = d
		o = 6
		goto a
	}
	aP = dc
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ad
	K = g + 12
	goto T
U:
	ae = 0
	dg = m.G1
	if dg == 2 {
		goto aI
	}
	L = K
	aR = ae
aJ:
	dn = m.G1
	if dn == 2 {
		goto aK
	}
	aS = ae
aL:
	du = m.G1
	if du == 0 {
		goto aM
	}
	r = aR
	aU = ae
aN:
	dv = m.G1
	if dv == 0 {
		goto aO
	}
aP:
	dx = m.G1
	aV = 0
	if base.B2i32(dx == aV)|base.B2i32(aS == aV) != 0 {
		goto aQ
	}
	af = r
aR:
	dA = m.G1
	if dA == 0 {
		goto aS
	}
aT:
	aW = af
aU:
	dB = m.G1
	if dB == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dL = m.G1
	if dL == 1 {
		i = K
		j = J
		k = c
		l = f
		n = d
		o = 7
		goto a
	}
	aZ = aY
	goto V
aI:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 8
	dk = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(aQ)))
	dm = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	L = dl
	aR = dm
	goto aJ
aW:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = L
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = r
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 8
	aY = 0
	goto e
aK:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	aS = dt
	goto aL
aM:
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	r = aT
	aU = base.B2i32(aT == 0)
	goto aN
aO:
	if aU != 0 {
		goto f
	}
	if r&3 != 0 {
		goto f
	}
	dw = *(*int32)(unsafe.Add(a, uint32(r)))
	if dw&31 == 5 {
		aW = r
		goto aU
	}
f:
	goto aP
aQ:
	m.StepsLeft = b - 1
	dy = Fn7561(m, r, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		goto aW
	}
	af = dy
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(L))) = af
	goto aT
aV:
	aY = aW
	goto e
W:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a0 = ag + 16
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if dN&32 != 0 {
		goto aX
	}
	a1 = a0
aY:
	a2 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	N = base.B2i32(1073741824 <= uint32(a2))
	p = a2
	w = a1
	goto X
aX:
	dO = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = dO
	goto aY
Y:
	if N != 0 {
		bm = N
		bn = d
		goto ad
	}
	O = p << 1
	goto Z
aa:
	P = 0
	dR = m.G1
	if dR == 2 {
		goto aZ
	}
	R = P
	ah = O
	a3 = P
	a4 = P
a0:
	d0 = m.G1
	if d0 == 2 {
		goto a1
	}
	a5 = P
a2:
	d7 = m.G1
	if d7 == 0 {
		goto a3
	}
	ai = a3
	aj = a4
a4:
	ea = m.G1
	a6 = 0
	if base.B2i32(ea == a6)|base.B2i32(a5 == a6) != 0 {
		goto a5
	}
	a7 = R
a6:
	ed = m.G1
	if ed == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	en = m.G1
	if en == 1 {
		i = O
		j = J
		k = p
		l = w
		n = d
		o = 8
		goto a
	}
	x = a8
	goto ab
aZ:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 16
	dV = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = *(*int32)(unsafe.Add(a, uint32(Q)))
	dX = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = dW
	ah = dX
	a3 = dZ
	a4 = dY
	goto a0
a8:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = 0
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = ai
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 16
	a8 = 0
	goto g
a1:
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 - 4
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	a5 = d6
	goto a2
a3:
	d8 = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	d9 = Fn4556(m)
	a = m.M
	b = m.StepsLeft
	ai = d8
	aj = d9
	goto a4
a5:
	m.StepsLeft = b - 1
	eb = Fn9412(m, ai, R, ah, aj)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		goto a8
	}
	a7 = eb
	goto a6
a7:
	a8 = a7
	goto g
ac:
	a9 = x + 16
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	if ep&32 != 0 {
		goto a9
	}
	ak = a9
ba:
	if p == 0 {
		goto h
	}
	ba = 0
	if p != 1 {
		goto bb
	}
	ao = ba
bc:
	bk = ak + ao<<1
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(ao+w))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(bl&15)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(bk)+1)) = uint8(ev)
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bl)>>4))+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(bk))) = uint8(ew)
h:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 12
	m.G0 = g + 16
	m.StepsLeft = b
	return x
a9:
	eq = *(*int32)(unsafe.Add(a, uint32(a9)))
	ak = eq
	goto ba
bb:
	bb = 1
	al = ba
	am = 0
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = am + ak
	bc = 1
	bd = al + w
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	bf = 15
	er = int32(*(*uint8)(unsafe.Add(a, uint32(be&bf)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(T+bc))) = uint8(er)
	an = 4
	es = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(be)>>(uint(an)%32)))+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(es)
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bd+bc))))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(bg&bf)+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(T+3))) = uint8(et)
	bh = 2
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bg)>>(uint(an)%32)))+uint32(_consts[5]))))
	*(*uint8)(unsafe.Add(a, uint32(T+bh))) = uint8(eu)
	bi = al + bh
	bj = am + an
	if p<<(uint(bb)%32)&2147483644 != bj {
		al = bi
		am = bj
		goto bd
	}
	if p&bb == 0 {
		goto h
	}
	ao = bi
	goto bc
ae:
	ey = *(*int32)(unsafe.Add(a, _consts[6]))
	ap = ey
	goto af
ag:
	m.StepsLeft = b - 1
	Fn4979(m, ap, 25248370, 0)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		i = ap
		j = J
		k = p
		l = w
		n = bn
		o = 9
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, cu, cv, cw, cx, cy, g, cz, cA, cB, cC, cD, cE, cF, cG, c int32
	var d, e, N, ar, a0, a1, a2, cH, cI, cJ, cK, cL, cM, cN, q, cO int32
	var cP, a3, as, h, cQ, cR, at, u, a4, O, cS, l, cT, P, v, i int32
	var a5, a6, a7, a8, Q, a9, ba, bb, bc, bd, be, bf, n, w, cU, cV int32
	var bg, R, cW, bh, cX, au, av, aw, ax, cY, bi, bj, cZ, c0, c1, c2 int32
	var c3, ay, c4, c5, c6, S, az, bk, c7, c8, c9, da, db, dc, dd, bl int32
	var de, df, aA, dg, bm, dh, di, bn, dj, dk, dl, dm, dn, do, dp, aB int32
	var dq, dr, ds, bo, dt, r, du, dv, T, dw, U, dx, bp, V, dy, aC int32
	var s, bq, br, bs, bt, aD, bu, bv, bw, aE, bx, by, dz, x, bz, dA int32
	var W, X, dB, bA, dC, dD, dE, dF, dG, Y, dH, dI, dJ, dK, Z, aF int32
	var aG, bB, dL, dM, dN, dO, dP, dQ, dR, bC, dS, dT, aH, dU, bD, dV int32
	var dW, bE, dX, dY, dZ, d0, d1, d2, d3, aa, d4, d5, d6, bF, bG, d7 int32
	var y, d8, f, d9, ab, ea, ac, eb, bH, ad, ec, aI, t, bI, bJ, bK int32
	var bL, aJ, bM, bN, bO, aK, bP, bQ, ed, z, bR, ee, ae, af, ag, ef int32
	var bS, eg, eh, ei, ej, ek, ah, el, em, en, eo, ai, aL, aM, bT, ep int32
	var eq, er, es, et, eu, ev, bU, ew, ex, aN, ey, bV, ez, eA, bW, eB int32
	var eC, eD, eE, eF, eG, eH, aj, eI, eJ, eK, bX, eL, ak, eM, bY, eN int32
	var al, am, A, eO, eP, aO, eQ, eR, eS, eT, eU, aP, eV, eW, eX, B int32
	var bZ, b0, eY, eZ, e0, e1, e2, e3, e4, b1, e5, b2, e6, an, ao, e7 int32
	var b3, aQ, e8, e9, o, fa, aR, b4, fb, b5, b6, fc, fd, fe, ff, fg int32
	var fh, aS, fi, fj, fk, b7, fl, b8, b9, aT, fm, fn, ca, fo, fp, fq int32
	var C, D, E, F, G, H, I, fr, fs, ft, fu, fv, fw, j, fx, fy int32
	var fz int32
	var aU, cb, cc, fA, fB, k, p, cd, ce, cf, cg, aV, aW, J, ap, ch int64
	var ci, K, aX, cj, ck, cl, aY, cm, cn, co, cp, aq, aZ, cq, cr, cs int64
	var ct int64
	_ = fo
	L = 0
	cu = m.G1
	if cu == 2 {
		goto m
	}
	c = l0
	d = l1
	e = l2
	N = l3
	ar = l4
	a0 = L
	a1 = L
	a2 = L
n:
	cH = m.G1
	if cH == 2 {
		goto o
	}
	q = L
p:
	cO = m.G1
	if cO == 0 {
		goto q
	}
	as = a0
	h = a1
r:
	cQ = m.G1
	if cQ == 0 {
		goto s
	}
	au = N
	av = ar
	aw = as
	ax = a2
t:
	cY = m.G1
	bi = 0
	if base.B2i32(cY == bi)|base.B2i32(q == bi) != 0 {
		goto u
	}
	r = ax
v:
	du = m.G1
	if du == 0 {
		goto w
	}
	W = au
	X = av
x:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(q == 1) != 0 {
		goto y
	}
	y = W
z:
	d8 = m.G1
	if d8 == 0 {
		goto A
	}
	ae = c
	af = d
	ag = X
B:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(q == 2) != 0 {
		goto C
	}
	ak = ag
D:
	eM = m.G1
	if eM == 0 {
		goto E
	}
	al = ae
	am = af
	A = e
F:
	eO = m.G1
	if eO|am != 0 {
		goto G
	}
	b9 = 1
	aT = A<<(uint(b9)%32) | b9
H:
	fm = m.G1
	if fm == 0 {
		goto I
	}
J:
	fn = m.G1
	if base.B2i32(fn == 0)|base.B2i32(q == 4) != 0 {
		goto K
	}
a:
	fq = m.G1
	if fq == 0 {
		goto L
	}
M:
	m.StepsLeft = b
	return
m:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 32
	cy = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = cz
	d = cG
	e = cA
	N = cB
	ar = cC
	a0 = cD
	a1 = cE
	a2 = cF
	goto n
b:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = I
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = H
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 32
	m.StepsLeft = b
	return
o:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	q = cN
	goto p
q:
	cP = m.G0
	a3 = cP - 16
	m.G0 = a3
	as = base.B2i32(e == 0)
	h = a3
	goto r
s:
	if as != 0 {
		goto a
	}
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+240)))
	if cR&2048 == 0 {
		goto a
	}
	aU = *(*int64)(unsafe.Add(a, uint32(ar)))
	at = base.I32_wrap_i64(aU)
	u = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if u == 0 {
		goto N
	}
	O = 0
	if aU < 0 {
		n = O
		w = O
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if at != cS {
		n = O
		w = 0
		goto c
	}
	l = base.I32_wrap_i64(int64(uint64(aU) >> 32))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if cT-u < l {
		n = O
		w = 0
		goto c
	}
	cb = 0
	cc = 1
	P = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if P <= 0 {
		goto O
	}
	if l < P {
		goto P
	}
	fA = int64(*(*int32)(unsafe.Add(a, uint32(c)+60)))
	fB = int64(*(*int32)(unsafe.Add(a, uint32(c)+56)))
	v = u + P
	i = P
	k = fA
	p = fB
h:
	if i < l {
		goto Q
	}
	aq = k
	aZ = p
	be = i
R:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = be
	cq = 2147483647
	if uint64(cq) <= uint64(aq) {
		goto S
	}
	cr = aq
T:
	*(*uint32)(unsafe.Add(a, uint32(c)+60)) = uint32(cr)
	cs = 2147483647
	if uint64(cs) <= uint64(aZ) {
		goto U
	}
	ct = aZ
V:
	bf = base.I32_wrap_i64(ct)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bf
	n = bf
	w = base.B2i32(aq == 0)
c:
	cU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if at == cU {
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bg = 0
	if w&base.B2i32(cV == bg) == bg {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n == R {
		goto a
	}
	if N == 0 {
		goto W
	}
	bh = N
X:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+256))
	au = bh
	av = R
	aw = cX
	ax = at
	goto t
N:
	a4 = 0
	n = a4
	w = a4
	goto c
O:
	v = u
	i = 0
	k = cb
	p = cc
	goto h
P:
	v = u
	i = 0
	k = cb
	p = cc
	goto h
Q:
	if (l-i)&1 != 0 {
		goto Y
	}
	a7 = v
	aV = k
	aW = p
	a8 = i
Z:
	if i != l-1 {
		goto aa
	}
	co = aV
	cp = aW
ab:
	aq = co
	aZ = cp
	be = l
	goto R
Y:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if a5 != 9 {
		goto ac
	}
	cf = k
	cg = (p-1)&-8 + 8
ad:
	a6 = 1
	a7 = v + a6
	aV = cf
	aW = cg + 1
	a8 = i + a6
	goto Z
ac:
	if k != 0 {
		goto ae
	}
	cd = p
af:
	if a5 == 32 {
		goto ag
	}
	ce = cd
ah:
	cf = ce
	cg = p
	goto ad
ae:
	cd = k
	goto af
ag:
	ce = k
	goto ah
aa:
	Q = a7
	a9 = l - a8
	J = aV
	ap = aW
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if ba == 9 {
		goto aj
	}
	if J != 0 {
		goto ak
	}
	ch = ap
al:
	if ba == 32 {
		goto am
	}
	ci = ch
an:
	K = ci
	aX = ap
ao:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	if bb != 9 {
		goto ap
	}
	aY = K
	cm = aX&-8 + 8
aq:
	bc = 2
	cn = cm + 1
	bd = a9 - bc
	if bd != 0 {
		Q = Q + bc
		a9 = bd
		J = aY
		ap = cn
		goto ai
	}
	co = aY
	cp = cn
	goto ab
aj:
	K = J
	aX = (ap-1)&-8 + 8
	goto ao
ak:
	ch = J
	goto al
am:
	ci = J
	goto an
ap:
	cj = aX + 1
	if K != 0 {
		goto ar
	}
	ck = cj
as:
	if bb == 32 {
		goto at
	}
	cl = ck
au:
	aY = cl
	cm = cj
	goto aq
ar:
	ck = K
	goto as
at:
	cl = K
	goto au
S:
	cr = cq
	goto T
U:
	ct = cs
	goto V
W:
	cW = base.B2i32(R < n)
	if R < n {
		goto a
	}
	bh = cW
	goto X
u:
	bj = 0
	cZ = m.G1
	if cZ == 2 {
		goto av
	}
	S = 25294996
	az = 47
	bk = bj
aw:
	c7 = m.G1
	if c7 == 2 {
		goto ax
	}
	bl = bj
ay:
	de = m.G1
	if de == 0 {
		goto az
	}
	aA = bk
aA:
	dg = m.G1
	bm = 0
	if base.B2i32(dg == bm)|base.B2i32(bl == bm) != 0 {
		goto aB
	}
	bn = S
aC:
	dj = m.G1
	if dj == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dt = m.G1
	if dt == 1 {
		C = c
		D = d
		E = e
		F = au
		G = av
		H = ax
		I = 0
		goto b
	}
	r = bo
	goto v
av:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 12
	c3 = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	S = c4
	az = c5
	bk = c6
	goto aw
aE:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = S
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = aA
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	bo = 0
	goto i
ax:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	bl = dd
	goto ay
az:
	df = *(*int32)(unsafe.Add(a, _consts[4]))
	aA = df
	goto aA
aB:
	m.StepsLeft = b - 1
	dh = Fn9443(m, aA, S, az, 2)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aE
	}
	bn = dh
	goto aC
aD:
	bo = bn
	goto i
w:
	if d&3 == 0 {
		s = d
		goto d
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dv == 0 {
		goto aF
	}
	T = d + 1
	if T&3 == 0 {
		s = T
		goto d
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if dw == 0 {
		x = T
		goto e
	}
	U = d + 2
	if U&3 == 0 {
		s = U
		goto d
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if dx == 0 {
		x = U
		goto e
	}
	bp = 3
	V = d + bp
	if V&bp == 0 {
		s = V
		goto d
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if dy == 0 {
		x = V
		goto e
	}
	aC = d + 4
	if aC&3 != 0 {
		x = aC
		goto e
	}
	s = aC
d:
	bq = s - 5
	br = s - 4
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = 4
	bt = bq + bs
	aD = br + bs
	bu = *(*int32)(unsafe.Add(a, uint32(aD)))
	bv = -2139062144
	if (16843008-bu|bu)&bv == bv {
		bq = bt
		br = aD
		goto aG
	}
	bw = bt
	aE = aD
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = 1
	by = bw + bx
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if dz != 0 {
		bw = by
		aE = aE + bx
		goto aH
	}
	x = by
e:
	bz = x - d
aI:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+156))
	W = bz
	X = dA
	goto x
aF:
	bz = 0
	goto aI
y:
	bA = 0
	dC = m.G1
	if dC == 2 {
		goto aJ
	}
	Z = d
	aF = W
	aG = X
	bB = bA
aK:
	dL = m.G1
	if dL == 2 {
		goto aL
	}
	bC = bA
aM:
	dS = m.G1
	if dS == 0 {
		goto aN
	}
	aH = bB
aO:
	dU = m.G1
	bD = 0
	if base.B2i32(dU == bD)|base.B2i32(bC == bD) != 0 {
		goto aP
	}
	bE = Z
aQ:
	dX = m.G1
	if dX == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bG = 1
	d7 = m.G1
	if d7 == bG {
		C = c
		D = d
		E = e
		F = W
		G = X
		H = r
		I = bG
		goto b
	}
	y = bF
	goto z
aJ:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 16
	dG = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(Y)))
	dI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	Z = dH
	aF = dI
	aG = dJ
	bB = dK
	goto aK
aS:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aH
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 16
	bF = 0
	goto j
aL:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 4
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bC = dR
	goto aM
aN:
	dT = *(*int32)(unsafe.Add(a, _consts[4]))
	aH = dT
	goto aO
aP:
	m.StepsLeft = b - 1
	dV = Fn9412(m, aH, Z, aF, aG)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		goto aS
	}
	bE = dV
	goto aQ
aR:
	bF = bE
	goto j
A:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f&3 == 0 {
		t = f
		goto f
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if d9 == 0 {
		goto aT
	}
	ab = f + 1
	if ab&3 == 0 {
		t = ab
		goto f
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ea == 0 {
		z = ab
		goto g
	}
	ac = f + 2
	if ac&3 == 0 {
		t = ac
		goto f
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if eb == 0 {
		z = ac
		goto g
	}
	bH = 3
	ad = f + bH
	if ad&bH == 0 {
		t = ad
		goto f
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ec == 0 {
		z = ad
		goto g
	}
	aI = f + 4
	if aI&3 != 0 {
		z = aI
		goto g
	}
	t = aI
f:
	bI = t - 5
	bJ = t - 4
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = 4
	bL = bI + bK
	aJ = bJ + bK
	bM = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bN = -2139062144
	if (16843008-bM|bM)&bN == bN {
		bI = bL
		bJ = aJ
		goto aU
	}
	bO = bL
	aK = aJ
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = 1
	bQ = bO + bP
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if ed != 0 {
		bO = bQ
		aK = aK + bP
		goto aV
	}
	z = bQ
g:
	bR = z - f
aW:
	ee = *(*int32)(unsafe.Add(a, uint32(c)+156))
	ae = ee
	af = bR
	ag = f
	goto B
aT:
	bR = 0
	goto aW
C:
	bS = 0
	eg = m.G1
	if eg == 2 {
		goto aX
	}
	ai = ag
	aL = af
	aM = ae
	bT = bS
aY:
	ep = m.G1
	if ep == 2 {
		goto aZ
	}
	bU = bS
a0:
	ew = m.G1
	if ew == 0 {
		goto a1
	}
	aN = bT
a2:
	ey = m.G1
	bV = 0
	if base.B2i32(ey == bV)|base.B2i32(bU == bV) != 0 {
		goto a3
	}
	bW = ai
a4:
	eB = m.G1
	if eB == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eL = m.G1
	if eL == 1 {
		C = ae
		D = af
		E = e
		F = y
		G = ag
		H = r
		I = 2
		goto b
	}
	ak = bX
	goto D
aX:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 16
	ek = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(ah)))
	em = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	en = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	ai = el
	aL = em
	aM = en
	bT = eo
	goto aY
a6:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = 0
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = aM
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aN
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 16
	bX = 0
	goto k
aZ:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bU = ev
	goto a0
a1:
	ex = *(*int32)(unsafe.Add(a, _consts[4]))
	aN = ex
	goto a2
a3:
	m.StepsLeft = b - 1
	ez = Fn9412(m, aN, ai, aL, aM)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto a6
	}
	bW = ez
	goto a4
a5:
	bX = bW
	goto k
E:
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	eN = *(*int32)(unsafe.Add(a, _consts[7]))
	al = eN
	am = base.B2i32(bY+1073741824 < 0)
	A = bY
	goto F
G:
	eP = m.G1
	if base.B2i32(eP == 0)|base.B2i32(q == 3) != 0 {
		goto a7
	}
	b8 = A
a8:
	aT = b8
	goto H
a7:
	aO = 0
	eQ = m.G1
	if eQ == 2 {
		goto a9
	}
	B = A
	bZ = aO
	b0 = aO
ba:
	eY = m.G1
	if eY == 2 {
		goto bb
	}
	b1 = aO
bc:
	e5 = m.G1
	if e5 == 0 {
		goto bd
	}
	an = bZ
	ao = b0
be:
	e7 = m.G1
	b3 = 0
	if base.B2i32(e7 == b3)|base.B2i32(b1 == b3) != 0 {
		goto bf
	}
	o = an
bg:
	fa = m.G1
	if fa == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fl = m.G1
	if fl == 1 {
		C = al
		D = am
		E = A
		F = y
		G = ak
		H = r
		I = 3
		goto b
	}
	b8 = b7
	goto a8
a9:
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT - 12
	eU = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(eU)))
	eV = *(*int32)(unsafe.Add(a, uint32(aP)))
	eW = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eX = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	B = eV
	bZ = eW
	b0 = eX
	goto ba
bi:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = 0
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = B
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = ao
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 12
	b7 = 0
	goto l
bb:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	b1 = e4
	goto bc
bd:
	b2 = B >> 31
	e6 = *(*int32)(unsafe.Add(a, _consts[8]))
	an = e6
	ao = b2 ^ B - b2
	goto be
bf:
	aQ = 1
	m.StepsLeft = b - 1
	e8 = Fn4117(m, an, aQ, aQ)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == aQ {
		goto bi
	}
	o = e8
	goto bg
bh:
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if aR&16384 != 0 {
		goto bj
	}
	fb = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = ao
	b5 = aR
	b6 = 1
bk:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = b6
	if B < 0 {
		goto bl
	}
bm:
	b7 = o
	goto l
bj:
	b4 = aR&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	b5 = b4
	b6 = ao
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(o))) = b5 & -8193
	goto bm
I:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	goto J
K:
	ca = 4
	m.StepsLeft = b - 1
	fo = Fn10772(m, aw, al, ca, h)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		C = al
		D = am
		E = aT
		F = y
		G = ak
		H = r
		I = ca
		goto b
	}
	goto a
L:
	m.G0 = h + 16
	goto M
}
func Fn1706(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var r, an, ao, ap, aq, ar, j, as, at, au, av, aw, ax, c, e, T int32
	var U, V, W, ay, az, aA, aB, aC, aD, aE, i, aF, f, K, aG, aH int32
	var aI, t, aJ, u, X, Y, L, v, w, x, N, h, aK, Z, aa, aL int32
	var aM, b, aN, aO, aP, aQ, y, z, A, aR, aS, ab, aT, O, aU, aV int32
	var aW, aX, B, C, D, aY, ac, aZ, a0, P, a1, a2, a3, a4, E, F int32
	var G, a5, a6, a7, Q, a8, a9, ba, bb, H, I, J, bc, ad, bd, be int32
	var s, bf, ae, R, S, bg, bh, bi, bj, bk, bl, bm, bn, bo, af, bp int32
	var bq, ag, br, bs, bt, ah, bu, bv, bw, ai, bx, by, aj, bz, bA, bB int32
	var ak, g, bC, k, l, n, o, p, bD, bE, bF, bG, bH, bI, q, bJ int32
	var bK, bL int32
	var bM, al, bN, bO, bP, bQ, am int64
	_ = bk
	r = 0
	an = m.G1
	if an == 2 {
		goto e
	}
	c = l0
	e = l1
	T = r
	U = r
	V = r
	W = r
f:
	ay = m.G1
	if ay == 2 {
		goto g
	}
	i = r
h:
	aF = m.G1
	if aF == 0 {
		goto i
	}
	f = T
	K = W
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	v = e
	w = f
	x = U
	N = V
	h = K
l:
	aK = m.G1
	Z = 0
	if base.B2i32(aK == Z)|base.B2i32(i == Z) != 0 {
		goto m
	}
	b = v
n:
	aN = m.G1
	if aN == 0 {
		goto o
	}
	y = w
	z = x
	A = N
p:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(i == 1) != 0 {
		goto q
	}
	O = y
r:
	aU = m.G1
	if aU == 0 {
		goto s
	}
	B = O
	C = z
	D = A
t:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(i == 2) != 0 {
		goto u
	}
	P = B
v:
	a1 = m.G1
	if a1 == 0 {
		goto w
	}
	E = P
	F = C
	G = D
x:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(i == 3) != 0 {
		goto y
	}
	Q = E
z:
	a8 = m.G1
	if a8 == 0 {
		goto A
	}
	H = Q
	I = F
	J = G
B:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(i == 4) != 0 {
		goto C
	}
	s = H
D:
	bf = m.G1
	if bf == 0 {
		goto E
	}
	R = I
	S = J
F:
	bg = m.G1
	if bg == 0 {
		goto G
	}
H:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 5) != 0 {
		goto I
	}
J:
	bm = m.G1
	if bm == 0 {
		goto K
	}
L:
	bn = m.G1
	if bn == 0 {
		goto M
	}
	ak = s
N:
	g = ak
a:
	bC = m.G1
	if bC == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 24
	ar = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	av = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = as
	e = ax
	T = at
	U = au
	V = av
	W = aw
	goto f
b:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = p
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = h
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 24
	m.StepsLeft = d
	return 0
g:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	i = aE
	goto h
i:
	f = -2
	K = base.B2i32(e == 0)
	goto j
k:
	if K != 0 {
		g = f
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if aH == 0 {
		g = f
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if aI == 0 {
		g = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if t == 0 {
		g = f
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if aJ != e {
		g = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+4))
	X = u - 57
	switch X {
	case 0, 12, 16, 34, 46, 56:
		L = X
		goto d
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		g = f
		goto a
	default:
	}
	Y = base.B2i32(u == 666)
	if u == 666 {
		L = Y
		goto d
	}
	if u != 42 {
		g = f
		goto a
	}
	L = Y
d:
	if c == 0 {
		g = f
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(e)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bM
	al = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = al
	bN = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bQ
	am = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = am
	v = base.I32_wrap_i64(al)
	w = -4
	x = base.I32_wrap_i64(am)
	N = L
	h = t
	goto l
m:
	aa = 1
	m.StepsLeft = d - 1
	aL = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, aa, 5828)
	a = m.M
	d = m.StepsLeft
	aM = m.G1
	if aM == aa {
		k = v
		l = w
		n = x
		o = N
		p = 0
		goto b
	}
	b = aL
	goto n
o:
	if b == 0 {
		g = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b
	base.MemoryCopy(m, b, h, int32(5828))
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	y = aQ
	z = aO
	A = aP
	goto p
q:
	m.StepsLeft = d - 1
	aS = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, z, 2)
	a = m.M
	d = m.StepsLeft
	ab = 1
	aT = m.G1
	if aT == ab {
		k = b
		l = y
		n = z
		o = A
		p = ab
		goto b
	}
	O = aS
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	aV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	B = aX
	C = aV
	D = aW
	goto t
u:
	ac = 2
	m.StepsLeft = d - 1
	aZ = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, C, ac)
	a = m.M
	d = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		k = b
		l = B
		n = C
		o = D
		p = ac
		goto b
	}
	P = aZ
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	E = a4
	F = a2
	G = a3
	goto x
y:
	m.StepsLeft = d - 1
	a6 = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, F, 2)
	a = m.M
	d = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		k = b
		l = E
		n = F
		o = G
		p = 3
		goto b
	}
	Q = a6
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+40))
	H = bb
	I = a9
	J = ba
	goto B
C:
	ad = 4
	m.StepsLeft = d - 1
	bd = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, I, ad)
	a = m.M
	d = m.StepsLeft
	be = m.G1
	if be == 1 {
		k = b
		l = H
		n = I
		o = J
		p = ad
		goto b
	}
	s = bd
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	ae = *(*int32)(unsafe.Add(a, uint32(b)+56))
	R = ae
	S = base.B2i32(ae == 0)
	goto F
G:
	if S != 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bh == 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bi == 0 {
		goto c
	}
	if s != 0 {
		goto L
	}
c:
	goto H
I:
	m.StepsLeft = d - 1
	bk = Fn1694(m, c)
	a = m.M
	d = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		k = b
		l = s
		n = R
		o = S
		p = 5
		goto b
	}
	goto J
K:
	m.StepsLeft = d
	return -4
M:
	bo = *(*int32)(unsafe.Add(a, uint32(b)+44))
	af = bo << 1
	if af != 0 {
		goto P
	}
Q:
	bq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ag = bq << 1
	if ag != 0 {
		goto R
	}
S:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ah = bt << 1
	if ah != 0 {
		goto T
	}
U:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	ai = bw << 2
	if ai != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+2864)) = b + 2684
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = b + 2440
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = b + 148
	aj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10]))) = aj + bz
	bA = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj + (bA - bB)
	ak = 0
	goto N
P:
	bp = *(*int32)(unsafe.Add(a, uint32(h)+56))
	base.MemoryCopy(m, R, bp, af)
	goto Q
R:
	br = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+64))
	base.MemoryCopy(m, br, bs, ag)
	goto S
T:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+68))
	base.MemoryCopy(m, bu, bv, ah)
	goto U
V:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	by = *(*int32)(unsafe.Add(a, uint32(h)+8))
	base.MemoryCopy(m, bx, by, ai)
	goto W
O:
	m.StepsLeft = d
	return g
}
func Fn1809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ar, dO, dP, dQ, dR, dS, K, dT, dU, dV, dW, dX, dY, z, F, as int32
	var bN, bO, bP, dZ, d0, d1, d2, d3, d4, d5, j, d6, bQ, bR, aW, U int32
	var V, d7, bS, at, d8, d9, ea, eb, ec, aX, ed, ee, ef, u, W, bT int32
	var eg, eh, ei, ej, ek, el, em, X, en, L, eo, ep, bU, bV, bW, N int32
	var O, eq, aY, bX, er, bY, es, et, eu, bZ, ev, Y, b0, Z, aa, ew int32
	var b1, ex, ey, b2, aZ, a0, ez, eA, au, eB, eC, eD, b3, b4, b5, eE int32
	var eF, a1, eG, eH, eI, av, aw, ax, ay, eJ, eK, eL, eM, eN, eO, a2 int32
	var eP, eQ, eR, b6, eS, c, eT, az, eU, eV, a3, a4, b7, b8, ab, l int32
	var g, a5, eW, eX, eY, b9, eZ, ca, h, e0, e1, ac, e2, e3, cb, cc int32
	var e4, cd, e5, aA, e6, e7, e8, e9, fa, a6, fb, fc, fd, aB, a7, ce int32
	var fe, ff, fg, fh, fi, fj, fk, cf, fl, fm, a8, fn, cg, ch, fo, fp int32
	var ci, fq, fr, fs, ft, fu, fv, fw, a9, fx, fy, fz, cj, fA, ba, fB int32
	var bb, ad, fC, fD, fE, ck, fF, ae, aC, aD, aE, fG, cl, fH, fI, fJ int32
	var fK, fL, bc, fM, fN, fO, aF, bd, be, fP, fQ, fR, fS, fT, fU, fV int32
	var bf, fW, cm, fX, fY, bg, fZ, cn, f0, f1, co, cp, f2, f3, f4, f5 int32
	var f6, f7, bh, f8, f9, ga, gb, gc, cq, bi, bj, aG, gd, ge, aH, gf int32
	var gg, gh, af, ag, P, ah, gi, cr, gj, gk, gl, gm, gn, bk, gp, gq int32
	var gr, ai, bl, cs, gs, gt, gu, gv, gw, gx, gy, bm, gz, gA, aI, ct int32
	var gB, cu, cv, gC, gD, gE, gF, bn, gG, cw, gH, gI, cx, cy, gJ, gK int32
	var gL, gM, gN, gO, bo, gP, gQ, gR, gS, gT, bp, Q, k, A, gU, gV int32
	var cz, bq, cA, cB, cC, gW, br, cD, cE, cF, cG, bs, gX, gY, gZ, bt int32
	var cH, aJ, g0, aK, g1, g2, aL, aj, g3, cI, g4, g5, g6, g7, ak, cJ int32
	var g8, g9, ha, cK, cL, hb, hc, aM, hd, he, hf, bu, bv, hg, hh, hi int32
	var al, hj, aN, bw, cM, hk, hl, hm, cN, n, G, x, aO, hn, ho, bx int32
	var cO, cP, cQ, hp, by, hq, bz, cR, cS, hr, hs, bA, cT, cU, cV, ht int32
	var hu, cW, R, H, S, bB, cX, cY, I, cZ, c0, c1, c2, c3, hv, aP int32
	var am, i, hw, an, hx, ao, hy, ap, aq, hz, c4, hA, aQ, hB, hC, hD int32
	var hE, c5, hF, aR, hG, hH, hI, hJ, c6, hK, aS, hL, hM, hN, hO, c7 int32
	var hP, aT, hQ, hR, hS, hT, c8, c9, da, db, J, dc, dd, de, df, hU int32
	var hV, hW, hX, hY, dg, d, e, f, hZ, dh, h0, di, h1, dj, h2, dk int32
	var h3, dl, h4, dm, h5, dn, h6, do, h7, dp, h8, dq, h9, dr, ia, ds int32
	var ib, dt, ic, du, id, dv, ie, dw, ig, dx, ih, dy, ii, dz, ij, bC int32
	var bD, aU, bE, v, dA, ik, B, y, il, w, dB, im, in, dC, io, ip int32
	var dD, iq, ir, dE, is, it, dF, iu, iv, dG, iw, ix, dH, dI, iy, iz int32
	var dJ, dK, bF, aV, C, D, iA, iB, bG, iC, dL, iD, bH, iE, iF, bI int32
	var iG, iH, bJ, iI, iJ, bK, iK, iL, bL, iM, iN, E, dM, dN, bM, iO int32
	var o, p, q, r, s, t, iP, iQ, iR, iS, iT, iU, T, iV, iW, iX int32
	ar = 0
	dO = m.G1
	if dO == 2 {
		goto r
	}
	z = l0
	F = l1
	as = l2
	bN = ar
	bO = ar
	bP = ar
s:
	dZ = m.G1
	if dZ == 2 {
		goto t
	}
	j = ar
u:
	d6 = m.G1
	if d6 == 0 {
		goto v
	}
	aW = bN
	U = bO
	V = bP
w:
	d7 = m.G1
	bS = 0
	if base.B2i32(d7 == bS)|base.B2i32(j == bS) != 0 {
		goto x
	}
	c = as
y:
	eT = m.G1
	if eT != 0 {
		goto z
	}
	az = base.B2i32(z <= 0)
A:
	eU = m.G1
	if eU == 0 {
		goto B
	}
	ab = z
	l = F
	g = az
	a5 = U
C:
	eW = m.G1
	if eW|l == 0 {
		h = ab >> 1
		goto D
	}
	eX = m.G1
	if base.B2i32(eX == 0)|base.B2i32(j == 1) != 0 {
		goto E
	}
	ca = a5
F:
	h = ca
D:
	e0 = m.G1
	if e0 == 0 {
		goto G
	}
	ac = ab
H:
	e2 = m.G1
	if e2 == 0 {
		goto I
	}
J:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(j == 2) != 0 {
		goto K
	}
	ba = g
L:
	fB = m.G1
	if fB == 0 {
		bM = ba
		goto g
	}
	bb = ac
	ad = ba
M:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(j == 3) != 0 {
		goto N
	}
	ck = bb
O:
	fF = m.G1
	if fF == 0 {
		bM = ad
		goto g
	}
	ae = ck
	aC = l
	aD = ad
	aE = h
h:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(j == 4) != 0 {
		goto P
	}
Q:
	gc = m.G1
	if gc == 0 {
		goto R
	}
	cq = ae
	bi = aC
	bj = aD
	aG = aE
S:
	gd = m.G1
	if gd == 0 {
		goto T
	}
	aH = cq
U:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(j == 5) != 0 {
		goto V
	}
W:
	gh = m.G1
	if gh == 0 {
		goto X
	}
	af = aH
	ag = bi
	P = bj
	ah = aG
e:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(j == 6) != 0 {
		goto Y
	}
Z:
	gT = m.G1
	if gT == 0 {
		goto aa
	}
	bp = af
	Q = ag
	k = P
	A = ah
i:
	gU = m.G1
	gV = m.G1
	if gV != 0 {
		goto ab
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	bq = cz
	cA = cz & 4
ac:
	if cA != 0 {
		goto ad
	}
	cB = 1
ae:
	if cB != 0 {
		goto af
	}
	aJ = bq
ag:
	g0 = m.G1
	if g0 == 0 {
		goto ah
	}
	aL = aJ
	aj = Q
ai:
	g3 = m.G1
	if aL != 0 {
		goto aj
	}
	cI = 1
ak:
	if cI != 0 {
		goto al
	}
am:
	g6 = m.G1
	g7 = m.G1
	if g7 != 0 {
		goto an
	}
	ak = base.B2i32(k == 2)
ao:
	if ak != 0 {
		goto ap
	}
	cJ = 1
aq:
	if cJ != 0 {
		goto ar
	}
	cL = ak
as:
	hb = m.G1
	if hb == 0 {
		goto at
	}
	aM = cL
au:
	hd = m.G1
	if base.B2i32(hd == 0)|base.B2i32(j == 10) != 0 {
		goto av
	}
aw:
	hf = m.G1
	if hf == 0 {
		goto ax
	}
	bu = aM
	bv = aj
j:
	hg = m.G1
	if base.B2i32(hg == 0)|base.B2i32(j == 11) != 0 {
		goto ay
	}
	al = k
az:
	hj = m.G1
	if hj == 0 {
		goto aA
	}
aB:
	bM = al
g:
	iO = m.G1
	if iO == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 24
	dS = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dS)))
	dT = *(*int32)(unsafe.Add(a, uint32(K)))
	dU = *(*int32)(unsafe.Add(a, uint32(K)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(K)+12))
	dW = *(*int32)(unsafe.Add(a, uint32(K)+16))
	dX = *(*int32)(unsafe.Add(a, uint32(K)+20))
	dY = *(*int32)(unsafe.Add(a, uint32(K)+4))
	z = dT
	F = dY
	as = dU
	bN = dV
	bO = dW
	bP = dX
	goto s
a:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = t
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(T))) = o
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = V
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 24
	m.StepsLeft = b
	return 0
t:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	j = d5
	goto u
v:
	bQ = m.G0
	bR = bQ - 16
	m.G0 = bR
	aW = bQ
	U = 1
	V = bR
	goto w
x:
	at = 0
	d8 = m.G1
	if d8 == 2 {
		goto aD
	}
	u = as
	W = at
	bT = at
aE:
	eg = m.G1
	if eg == 2 {
		goto aF
	}
	X = at
aG:
	en = m.G1
	if en != 0 {
		goto aH
	}
	L = base.B2i32(u == 0)
aI:
	eo = m.G1
	if eo == 0 {
		goto aJ
	}
	bW = at
	N = W
	O = L
aK:
	eq = m.G1
	if eq == 0 {
		goto aL
	}
aM:
	er = m.G1
	bY = 0
	if base.B2i32(er == bY)|base.B2i32(X == bY) != 0 {
		goto aN
	}
aO:
	et = m.G1
	if et == 0 {
		goto aP
	}
aQ:
	eu = m.G1
	if eu == 0 {
		goto aR
	}
	Z = N
	aa = O
f:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(X == 1) != 0 {
		goto aS
	}
aT:
	ey = m.G1
	if ey == 0 {
		goto aU
	}
	b2 = u
	aZ = Z
	a0 = aa
aV:
	ez = m.G1
	if ez == 0 {
		goto aW
	}
	au = b2
aX:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(X == 2) != 0 {
		goto aY
	}
aZ:
	eD = m.G1
	if eD == 0 {
		goto a0
	}
	b3 = au
	b4 = aZ
	b5 = a0
a1:
	eE = m.G1
	if eE == 0 {
		goto a2
	}
	a1 = b3
a3:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(X == 3) != 0 {
		goto a4
	}
a5:
	eI = m.G1
	if eI == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eS = m.G1
	if eS == 1 {
		o = z
		p = F
		q = as
		r = aW
		s = U
		t = 0
		goto a
	}
	c = b6
	goto y
aD:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 12
	ec = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ec)))
	ed = *(*int32)(unsafe.Add(a, uint32(aX)))
	ee = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	u = ed
	W = ef
	bT = ee
	goto aE
c:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = ay
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = av
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = aw
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 12
	b6 = 0
	goto k
aF:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	X = em
	goto aG
aH:
	L = bT
	goto aI
aJ:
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
	ep = *(*int32)(unsafe.Add(a, uint32(u)))
	if ep&31 != 12 {
		Z = W
		aa = L
		goto f
	}
	bU = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bV = bU & -2
	bW = bV
	N = bU
	O = bV
	goto aK
aL:
	aY = bW
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aY == 27704912 {
		goto aQ
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aY)+52))
	if bX != 0 {
		aY = bX
		goto a7
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn5019(m, O, 27704912)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		av = u
		aw = N
		ax = O
		ay = 0
		goto c
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	bZ = u + 20
	if N&1 == 0 {
		goto a8
	}
	Y = bZ
a9:
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b0&1 == 0 {
		b2 = Y
		aZ = N
		a0 = O
		goto aV
	}
	if b0&64 != 0 {
		b3 = Y
		b4 = N
		b5 = O
		goto a1
	}
	b6 = Y
	goto k
a8:
	ev = *(*int32)(unsafe.Add(a, uint32(bZ)))
	Y = ev
	goto a9
aS:
	m.StepsLeft = b - 1
	Fn5020(m, u, 25268933)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	ex = m.G1
	if ex == b1 {
		av = u
		aw = Z
		ax = aa
		ay = b1
		goto c
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	eA = *(*int32)(unsafe.Add(a, _consts[11]))
	au = eA
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn4979(m, au, 25237957, 0)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		av = au
		aw = aZ
		ax = a0
		ay = 2
		goto c
	}
	goto aZ
a0:
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	eF = *(*int32)(unsafe.Add(a, _consts[12]))
	a1 = eF
	goto a3
a4:
	m.StepsLeft = b - 1
	Fn4979(m, a1, 25191493, 0)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		av = a1
		aw = b4
		ax = b5
		ay = 3
		goto c
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	az = aW
	goto A
B:
	if az != 0 {
		ae = z
		aC = F
		aD = az
		aE = U
		goto h
	}
	if z != 1 {
		goto ba
	}
	a3 = 2
	a4 = U
bb:
	b7 = base.B2i32(a4 == 0)
	if a4 == 0 {
		ae = z
		aC = F
		aD = a3
		aE = b7
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(F)))
	ab = b8
	l = base.B2i32(b8&1 == 0)
	g = a3
	a5 = b7
	goto C
ba:
	eV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a3 = eV
	a4 = base.B2i32(z == 2)
	goto bb
E:
	m.StepsLeft = b - 1
	eY = Fn7346(m, ab)
	a = m.M
	b = m.StepsLeft
	b9 = 1
	eZ = m.G1
	if eZ == b9 {
		o = ab
		p = l
		q = c
		r = g
		s = a5
		t = b9
		goto a
	}
	ca = eY
	goto F
G:
	e1 = base.B2i32(h < 0)
	if h < 0 {
		cq = e1
		bi = l
		bj = g
		aG = h
		goto S
	}
	ac = base.B2i32(g == 2)
	goto H
I:
	if ac == 0 {
		goto bc
	}
	if h != 0 {
		bp = ac
		Q = l
		k = g
		A = h
		goto i
	}
	goto J
bc:
	e3 = base.B2i32(g == 0)
	if g == 0 {
		af = e3
		ag = l
		P = g
		ah = h
		goto e
	}
	cb = g & 3
	if cb != 0 {
		af = cb
		ag = l
		P = g
		ah = h
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(g)))
	e4 = base.B2i32(cc&31 != 5)
	if cc&31 != 5 {
		af = e4
		ag = l
		P = g
		ah = h
		goto e
	}
	cd = base.B2i32(h == 0)
	if h == 0 {
		bb = cd
		ad = g
		goto M
	}
	bp = cd
	Q = l
	k = g
	A = h
	goto i
K:
	aA = 0
	e6 = m.G1
	if e6 == 2 {
		goto bd
	}
	aB = aA
	a7 = aA
	ce = aA
be:
	fe = m.G1
	if fe == 2 {
		goto bf
	}
	cf = aA
bg:
	fl = m.G1
	if fl == 0 {
		goto bh
	}
	a8 = ce
bi:
	fn = m.G1
	cg = 0
	if base.B2i32(fn == cg)|base.B2i32(cf == cg) != 0 {
		goto bj
	}
	ci = aB
bk:
	fq = m.G1
	if fq == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fA = m.G1
	if fA == 1 {
		o = ac
		p = l
		q = c
		r = g
		s = h
		t = 2
		goto a
	}
	ba = cj
	goto L
bd:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 12
	fa = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(a6)))
	fc = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	fd = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	aB = fb
	a7 = fc
	ce = fd
	goto be
bm:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = ch
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = aB
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = a8
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 12
	cj = 0
	goto l
bf:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	cf = fk
	goto bg
bh:
	fm = *(*int32)(unsafe.Add(a, _consts[4]))
	a8 = fm
	goto bi
bj:
	ch = 0
	m.StepsLeft = b - 1
	fo = Fn9443(m, a8, aB, a7, ch)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto bm
	}
	ci = fo
	goto bk
bl:
	cj = ci
	goto l
N:
	m.StepsLeft = b - 1
	fD = Fn9415(m, ad, 0)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		o = bb
		p = l
		q = c
		r = ad
		s = h
		t = 3
		goto a
	}
	ck = fD
	goto O
P:
	cl = 2
	fH = m.G1
	if fH == cl {
		goto bn
	}
	aF = ae
	bd = 1
	be = cl
bo:
	fP = m.G1
	if fP == 2 {
		goto bp
	}
	bf = 0
bq:
	fW = m.G1
	cm = 0
	if base.B2i32(fW == cm)|base.B2i32(bf == cm) != 0 {
		goto br
	}
	bg = aF
bs:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(bf == 1) != 0 {
		goto bt
	}
bu:
	f1 = m.G1
	if f1 == 0 {
		goto bv
	}
bw:
	gb = m.G1
	if gb == 1 {
		o = ae
		p = aC
		q = c
		r = aD
		s = aE
		t = 4
		goto a
	}
	goto Q
bn:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 12
	fL = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(fL)))
	fM = *(*int32)(unsafe.Add(a, uint32(bc)))
	fN = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	aF = fM
	bd = fN
	be = fO
	goto bo
m:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = cp
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + 4
	f7 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = co
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = bd
	*(*int32)(unsafe.Add(a, uint32(bh)+8)) = be
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga + 12
	goto bw
bp:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 4
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	bf = fV
	goto bq
br:
	m.StepsLeft = b - 1
	fX = Fn10738(m, aF, bd, be)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		co = aF
		cp = 0
		goto m
	}
	bg = fX
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn5150(m, bg)
	a = m.M
	b = m.StepsLeft
	cn = 1
	f0 = m.G1
	if f0 == cn {
		co = bg
		cp = cn
		goto m
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	*(*int32)(unsafe.Add(a, uint32(V))) = aG
	ge = *(*int32)(unsafe.Add(a, _consts[13]))
	aH = ge
	goto U
V:
	m.StepsLeft = b - 1
	Fn4979(m, aH, 25235268, V)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		o = aH
		p = bi
		q = c
		r = bj
		s = aG
		t = 5
		goto a
	}
	goto W
X:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	cr = 0
	gj = m.G1
	if gj == 2 {
		goto bx
	}
	ai = P
	bl = 5
	cs = cr
by:
	gs = m.G1
	if gs == 2 {
		goto bz
	}
	bm = cr
bA:
	gz = m.G1
	gA = m.G1
	if gA != 0 {
		goto bB
	}
	aI = base.B2i32(ai != 10)
bC:
	if aI != 0 {
		goto bD
	}
	ct = 1
bE:
	if ct != 0 {
		goto bF
	}
bG:
	gE = m.G1
	if gE == 0 {
		goto bH
	}
	bn = aI
bI:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(bm == 1) != 0 {
		goto bJ
	}
bK:
	gI = m.G1
	if gI == 0 {
		goto bL
	}
bM:
	gS = m.G1
	if gS == 1 {
		o = af
		p = ag
		q = c
		r = P
		s = ah
		t = 6
		goto a
	}
	goto Z
bx:
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm - 12
	gn = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(gn)))
	gp = *(*int32)(unsafe.Add(a, uint32(bk)))
	gq = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	gr = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	ai = gp
	bl = gq
	cs = gr
	goto by
n:
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = cy
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN + 4
	gO = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = ai
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(bo)+8)) = cx
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 12
	goto bM
bz:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	bm = gy
	goto bA
bB:
	aI = cs
	goto bC
bD:
	ct = gz
	goto bE
bF:
	gB = m.G1
	cu = 0
	if base.B2i32(gB == cu)|base.B2i32(bm == cu) != 0 {
		goto bN
	}
bO:
	gD = m.G1
	if gD == 0 {
		goto bP
	}
	goto bG
bN:
	cv = 0
	m.StepsLeft = b - 1
	Fn5009(m, 25280444, cv)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		cx = aI
		cy = cv
		goto n
	}
	goto bO
bP:
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	m.StepsLeft = b - 1
	gF = Fn5023(m, ai)
	a = m.M
	b = m.StepsLeft
	bn = gF
	goto bI
bJ:
	m.StepsLeft = b - 1
	Fn5022(m, ai, bn, bl)
	a = m.M
	b = m.StepsLeft
	cw = 1
	gH = m.G1
	if gH == cw {
		cx = bn
		cy = cw
		goto n
	}
	goto bK
bL:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bq = bp
	cA = Q
	goto ac
ad:
	cB = gU
	goto ae
af:
	cC = bq
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = m.G1
	if gW == 0 {
		goto bR
	}
	bs = cC
bS:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(j == 7) != 0 {
		goto bT
	}
bU:
	gZ = m.G1
	if gZ == 0 {
		goto bV
	}
	cH = bs
bW:
	aJ = cH
	goto ag
bR:
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if br != 2 {
		goto bX
	}
	cG = br
bY:
	bs = cG
	goto bS
bX:
	cD = *(*int32)(unsafe.Add(a, uint32(br)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cF = base.B2i32(cD != cE)
	if cD != cE {
		bu = cF
		bv = Q
		goto j
	}
	cG = cF
	goto bY
bT:
	m.StepsLeft = b - 1
	Fn1844(m, c, k)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		o = bs
		p = Q
		q = c
		r = k
		s = A
		t = 7
		goto a
	}
	goto bU
bV:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt&4 == 0 {
		cC = bt
		goto bQ
	}
	cH = bt
	goto bW
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aK != 2 {
		goto bZ
	}
b0:
	aL = aJ & 512
	aj = aK
	goto ai
bZ:
	g1 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g1 != g2 {
		bu = aJ
		bv = aK
		goto j
	}
	goto b0
aj:
	cI = g3
	goto ak
al:
	g4 = m.G1
	if base.B2i32(g4 == 0)|base.B2i32(j == 8) != 0 {
		goto b1
	}
b2:
	goto am
b1:
	m.StepsLeft = b - 1
	Fn1854(m, c, k)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		o = aL
		p = aj
		q = c
		r = k
		s = A
		t = 8
		goto a
	}
	goto b2
an:
	ak = aL
	goto ao
ap:
	cJ = g6
	goto aq
ar:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(j == 9) != 0 {
		goto b3
	}
	cK = ak
b4:
	cL = cK
	goto as
b3:
	m.StepsLeft = b - 1
	g9 = Fn9415(m, k, 0)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == 1 {
		o = ak
		p = aj
		q = c
		r = k
		s = A
		t = 9
		goto a
	}
	cK = g9
	goto b4
at:
	hc = *(*int32)(unsafe.Add(a, _consts[14]))
	aM = hc
	goto au
av:
	m.StepsLeft = b - 1
	Fn4979(m, aM, 25292253, 0)
	a = m.M
	b = m.StepsLeft
	he = m.G1
	if he == 1 {
		o = aM
		p = aj
		q = c
		r = k
		s = A
		t = 10
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	m.StepsLeft = b - 1
	hh = Fn1856(m, c, A, k)
	a = m.M
	b = m.StepsLeft
	hi = m.G1
	if hi == 1 {
		o = bu
		p = bv
		q = c
		r = k
		s = A
		t = 11
		goto a
	}
	al = hh
	goto az
aA:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+124))
	bw = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if bw <= aN {
		goto b5
	}
	cM = al + 16
	hk = *(*int32)(unsafe.Add(a, uint32(c)+112))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if hl&32 != 0 {
		goto b6
	}
	cN = cM
b7:
	n = cN + aN
	G = bw - aN
	x = 0
	if n == x {
		goto b8
	}
	aO = hk ^ -1
	if 23 <= uint32(G) {
		goto b9
	}
	bC = aO
	bD = n
	aU = G
ca:
	if 8 <= uint32(aU) {
		goto cb
	}
	aV = bC
	C = bD
	D = aU
cc:
	if D == 0 {
		E = aV
		goto b
	}
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	iB = *(*int32)(unsafe.Add(a, uint32((iA^aV)&255<<2)+uint32(_consts[15])))
	bG = iB ^ int32(uint32(aV)>>8)
	if D == 1 {
		E = bG
		goto b
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	dL = 2
	iD = *(*int32)(unsafe.Add(a, uint32((iC^bG)&255<<(uint(dL)%32))+uint32(_consts[15])))
	bH = iD ^ int32(uint32(bG)>>8)
	if D == dL {
		E = bH
		goto b
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	iF = *(*int32)(unsafe.Add(a, uint32((iE^bH)&255<<2)+uint32(_consts[15])))
	bI = iF ^ int32(uint32(bH)>>8)
	if D == 3 {
		E = bI
		goto b
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	iH = *(*int32)(unsafe.Add(a, uint32((iG^bI)&255<<2)+uint32(_consts[15])))
	bJ = iH ^ int32(uint32(bI)>>8)
	if D == 4 {
		E = bJ
		goto b
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	iJ = *(*int32)(unsafe.Add(a, uint32((iI^bJ)&255<<2)+uint32(_consts[15])))
	bK = iJ ^ int32(uint32(bJ)>>8)
	if D == 5 {
		E = bK
		goto b
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(C)+5)))
	iL = *(*int32)(unsafe.Add(a, uint32((iK^bK)&255<<2)+uint32(_consts[15])))
	bL = iL ^ int32(uint32(bK)>>8)
	if D == 6 {
		E = bL
		goto b
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(C)+6)))
	iN = *(*int32)(unsafe.Add(a, uint32((iM^bL)&255<<2)+uint32(_consts[15])))
	E = iN ^ int32(uint32(bL)>>8)
b:
	dM = E ^ -1
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = dM
	dN = 0
ce:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dN
	goto aB
b5:
	dN = aN - bw
	goto ce
b6:
	hm = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = hm
	goto b7
b8:
	dM = 0
	goto cd
b9:
	if n&3 == 0 {
		R = aO
		H = n
		S = G
		goto d
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	ho = *(*int32)(unsafe.Add(a, uint32((hn^aO)&255<<2)+uint32(_consts[15])))
	bx = ho ^ int32(uint32(aO)>>8)
	cO = 1
	cP = n + cO
	cQ = G - cO
	if cQ == 0 {
		goto o
	}
	if cP&3 == 0 {
		goto o
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	by = 2
	hq = *(*int32)(unsafe.Add(a, uint32((hp^bx)&255<<(uint(by)%32))+uint32(_consts[15])))
	bz = hq ^ int32(uint32(bx)>>8)
	cR = n + by
	cS = G - by
	if cS == 0 {
		goto p
	}
	if cR&3 == 0 {
		goto p
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	hs = *(*int32)(unsafe.Add(a, uint32((hr^bz)&255<<2)+uint32(_consts[15])))
	bA = hs ^ int32(uint32(bz)>>8)
	cT = 3
	cU = n + cT
	cV = G - cT
	if cV == 0 {
		goto q
	}
	if cU&3 == 0 {
		goto q
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(n)+3)))
	hu = *(*int32)(unsafe.Add(a, uint32((ht^bA)&255<<2)+uint32(_consts[15])))
	cW = 4
	R = hu ^ int32(uint32(bA)>>8)
	H = n + cW
	S = G - cW
d:
	bB = base.I32_div_u_s(S, int32(20))
	cX = bB - 1
	if cX == 0 {
		goto cf
	}
	cY = R
	I = H
	cZ = x
	c0 = x
	c1 = x
	c2 = x
	c3 = cX
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = *(*int32)(unsafe.Add(a, uint32(I)))
	aP = hv ^ cY
	am = 22
	i = 1020
	hw = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(am)%32))&i)+uint32(_consts[16])))
	an = 14
	hx = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(an)%32))&i)+uint32(_consts[17])))
	ao = 6
	hy = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aP)>>(uint(ao)%32))&i)+uint32(_consts[18])))
	ap = 255
	aq = 2
	hz = *(*int32)(unsafe.Add(a, uint32(aP&ap<<(uint(aq)%32))+uint32(_consts[19])))
	c4 = hw ^ (hx ^ (hy ^ hz))
	hA = *(*int32)(unsafe.Add(a, uint32(I+16)))
	aQ = hA ^ c2
	hB = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(am)%32))&i)+uint32(_consts[16])))
	hC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(an)%32))&i)+uint32(_consts[17])))
	hD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>(uint(ao)%32))&i)+uint32(_consts[18])))
	hE = *(*int32)(unsafe.Add(a, uint32(aQ&ap<<(uint(aq)%32))+uint32(_consts[19])))
	c5 = hB ^ (hC ^ (hD ^ hE))
	hF = *(*int32)(unsafe.Add(a, uint32(I+12)))
	aR = hF ^ c1
	hG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(am)%32))&i)+uint32(_consts[16])))
	hH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(an)%32))&i)+uint32(_consts[17])))
	hI = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>(uint(ao)%32))&i)+uint32(_consts[18])))
	hJ = *(*int32)(unsafe.Add(a, uint32(aR&ap<<(uint(aq)%32))+uint32(_consts[19])))
	c6 = hG ^ (hH ^ (hI ^ hJ))
	hK = *(*int32)(unsafe.Add(a, uint32(I+8)))
	aS = hK ^ cZ
	hL = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(am)%32))&i)+uint32(_consts[16])))
	hM = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(an)%32))&i)+uint32(_consts[17])))
	hN = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aS)>>(uint(ao)%32))&i)+uint32(_consts[18])))
	hO = *(*int32)(unsafe.Add(a, uint32(aS&ap<<(uint(aq)%32))+uint32(_consts[19])))
	c7 = hL ^ (hM ^ (hN ^ hO))
	hP = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aT = hP ^ c0
	hQ = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(am)%32))&i)+uint32(_consts[16])))
	hR = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(an)%32))&i)+uint32(_consts[17])))
	hS = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aT)>>(uint(ao)%32))&i)+uint32(_consts[18])))
	hT = *(*int32)(unsafe.Add(a, uint32(aT&ap<<(uint(aq)%32))+uint32(_consts[19])))
	c8 = hQ ^ (hR ^ (hS ^ hT))
	c9 = c3 - 1
	if c9 != 0 {
		cY = c4
		I = I + 20
		cZ = c7
		c0 = c8
		c1 = c6
		c2 = c5
		c3 = c9
		goto cg
	}
	da = 20
	db = c4
	J = H + bB*da - da
	dc = c7
	dd = c8
	de = c6
	df = c5
ch:
	hU = *(*int32)(unsafe.Add(a, uint32(J)+16))
	hV = *(*int32)(unsafe.Add(a, uint32(J)+12))
	hW = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(J)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(J)))
	dg = hY ^ db
	d = 8
	e = 255
	f = 2
	hZ = *(*int32)(unsafe.Add(a, uint32(dg&e<<(uint(f)%32))+uint32(_consts[15])))
	dh = int32(uint32(dg)>>(uint(d)%32)) ^ hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(dh&e<<(uint(f)%32))+uint32(_consts[15])))
	di = int32(uint32(dh)>>(uint(d)%32)) ^ h0
	h1 = *(*int32)(unsafe.Add(a, uint32(di&e<<(uint(f)%32))+uint32(_consts[15])))
	dj = int32(uint32(di)>>(uint(d)%32)) ^ h1
	h2 = *(*int32)(unsafe.Add(a, uint32(dj&e<<(uint(f)%32))+uint32(_consts[15])))
	dk = hX ^ (h2 ^ dd) ^ int32(uint32(dj)>>(uint(d)%32))
	h3 = *(*int32)(unsafe.Add(a, uint32(dk&e<<(uint(f)%32))+uint32(_consts[15])))
	dl = int32(uint32(dk)>>(uint(d)%32)) ^ h3
	h4 = *(*int32)(unsafe.Add(a, uint32(dl&e<<(uint(f)%32))+uint32(_consts[15])))
	dm = int32(uint32(dl)>>(uint(d)%32)) ^ h4
	h5 = *(*int32)(unsafe.Add(a, uint32(dm&e<<(uint(f)%32))+uint32(_consts[15])))
	dn = int32(uint32(dm)>>(uint(d)%32)) ^ h5
	h6 = *(*int32)(unsafe.Add(a, uint32(dn&e<<(uint(f)%32))+uint32(_consts[15])))
	do = hW ^ (h6 ^ dc) ^ int32(uint32(dn)>>(uint(d)%32))
	h7 = *(*int32)(unsafe.Add(a, uint32(do&e<<(uint(f)%32))+uint32(_consts[15])))
	dp = int32(uint32(do)>>(uint(d)%32)) ^ h7
	h8 = *(*int32)(unsafe.Add(a, uint32(dp&e<<(uint(f)%32))+uint32(_consts[15])))
	dq = int32(uint32(dp)>>(uint(d)%32)) ^ h8
	h9 = *(*int32)(unsafe.Add(a, uint32(dq&e<<(uint(f)%32))+uint32(_consts[15])))
	dr = int32(uint32(dq)>>(uint(d)%32)) ^ h9
	ia = *(*int32)(unsafe.Add(a, uint32(dr&e<<(uint(f)%32))+uint32(_consts[15])))
	ds = hV ^ (ia ^ de) ^ int32(uint32(dr)>>(uint(d)%32))
	ib = *(*int32)(unsafe.Add(a, uint32(ds&e<<(uint(f)%32))+uint32(_consts[15])))
	dt = int32(uint32(ds)>>(uint(d)%32)) ^ ib
	ic = *(*int32)(unsafe.Add(a, uint32(dt&e<<(uint(f)%32))+uint32(_consts[15])))
	du = int32(uint32(dt)>>(uint(d)%32)) ^ ic
	id = *(*int32)(unsafe.Add(a, uint32(du&e<<(uint(f)%32))+uint32(_consts[15])))
	dv = int32(uint32(du)>>(uint(d)%32)) ^ id
	ie = *(*int32)(unsafe.Add(a, uint32(dv&e<<(uint(f)%32))+uint32(_consts[15])))
	dw = hU ^ (ie ^ df) ^ int32(uint32(dv)>>(uint(d)%32))
	ig = *(*int32)(unsafe.Add(a, uint32(dw&e<<(uint(f)%32))+uint32(_consts[15])))
	dx = int32(uint32(dw)>>(uint(d)%32)) ^ ig
	ih = *(*int32)(unsafe.Add(a, uint32(dx&e<<(uint(f)%32))+uint32(_consts[15])))
	dy = int32(uint32(dx)>>(uint(d)%32)) ^ ih
	ii = *(*int32)(unsafe.Add(a, uint32(dy&e<<(uint(f)%32))+uint32(_consts[15])))
	dz = int32(uint32(dy)>>(uint(d)%32)) ^ ii
	ij = *(*int32)(unsafe.Add(a, uint32(dz&e<<(uint(f)%32))+uint32(_consts[15])))
	bC = int32(uint32(dz)>>(uint(d)%32)) ^ ij
	bD = J + 20
	aU = S + bB*-20
	goto ca
o:
	R = bx
	H = cP
	S = cQ
	goto d
p:
	R = bz
	H = cR
	S = cS
	goto d
q:
	R = bA
	H = cU
	S = cV
	goto d
cf:
	db = R
	J = H
	dc = x
	dd = x
	de = x
	df = x
	goto ch
cb:
	bE = bC
	v = bD
	dA = aU
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	B = 255
	y = 2
	il = *(*int32)(unsafe.Add(a, uint32((ik^bE)&B<<(uint(y)%32))+uint32(_consts[15])))
	w = 8
	dB = il ^ int32(uint32(bE)>>(uint(w)%32))
	im = int32(*(*uint8)(unsafe.Add(a, uint32(v+1))))
	in = *(*int32)(unsafe.Add(a, uint32((im^dB)&B<<(uint(y)%32))+uint32(_consts[15])))
	dC = int32(uint32(dB)>>(uint(w)%32)) ^ in
	io = int32(*(*uint8)(unsafe.Add(a, uint32(v+y))))
	ip = *(*int32)(unsafe.Add(a, uint32((io^dC)&B<<(uint(y)%32))+uint32(_consts[15])))
	dD = int32(uint32(dC)>>(uint(w)%32)) ^ ip
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(v+3))))
	ir = *(*int32)(unsafe.Add(a, uint32((iq^dD)&B<<(uint(y)%32))+uint32(_consts[15])))
	dE = int32(uint32(dD)>>(uint(w)%32)) ^ ir
	is = int32(*(*uint8)(unsafe.Add(a, uint32(v+4))))
	it = *(*int32)(unsafe.Add(a, uint32((is^dE)&B<<(uint(y)%32))+uint32(_consts[15])))
	dF = int32(uint32(dE)>>(uint(w)%32)) ^ it
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(v+5))))
	iv = *(*int32)(unsafe.Add(a, uint32((iu^dF)&B<<(uint(y)%32))+uint32(_consts[15])))
	dG = int32(uint32(dF)>>(uint(w)%32)) ^ iv
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(v+6))))
	ix = *(*int32)(unsafe.Add(a, uint32((iw^dG)&B<<(uint(y)%32))+uint32(_consts[15])))
	dH = int32(uint32(dG)>>(uint(w)%32)) ^ ix
	dI = 7
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(v+dI))))
	iz = *(*int32)(unsafe.Add(a, uint32((iy^dH)&B<<(uint(y)%32))+uint32(_consts[15])))
	dJ = int32(uint32(dH)>>(uint(w)%32)) ^ iz
	dK = v + w
	bF = dA - w
	if uint32(dI) < uint32(bF) {
		bE = dJ
		v = dK
		dA = bF
		goto ci
	}
	aV = dJ
	C = dK
	D = bF
	goto cc
aC:
	m.G0 = V + 16
	m.StepsLeft = b
	return bM
}
func Fn1993(m *base.Module, l0 int32, l1 int32) {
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
	cO = *(*int32)(unsafe.Add(a, _consts[20]))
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
	Fn1996(m, c, r)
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
	Fn1903(m, h, s)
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
	Fn1905(m, h, 0, j, ag)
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
	Fn1995(m, c, r)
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
	Fn1903(m, c, d)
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
	Fn1905(m, c, 0, e, a0)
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
	c9 = *(*int32)(unsafe.Add(a, _consts[21]))
	if c9 == t {
		f = d
		z = J
		N = t
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[22]))
	a5 = base.B2i32(a4 == t)
	if a4 == t {
		f = d
		z = J
		N = a5
		goto c
	}
	da = *(*int32)(unsafe.Add(a, _consts[23]))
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
	du = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	an = Fn3937(m, du, am)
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
	Fn5009(m, 25183922, K)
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
	d5 = Fn10420(m, bk, ac, at, ab, ar)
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
	ea = Fn10421(m, av, L, au)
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
	Fn1996(m, c, z)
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
	Fn1903(m, c, f)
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
	Fn1905(m, c, 0, i, bw)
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
func Fn2241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, bu, bv, bw, bx, by, e, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, v, w, F, G, H, x, I, aK, aL, ai, aM, bK, bL, bM int32
	var bN, bO, bP, bQ, k, bR, aN, aO, aj, h, bS, ak, o, y, z, J int32
	var K, A, L, N, O, bT, aP, bU, bV, al, am, an, ao, bW, aQ, ap int32
	var aR, aq, ar, bX, P, bY, aS, bZ, b0, c, as, aT, B, b1, aU, at int32
	var l, b2, aV, au, Q, aW, R, b3, b4, b5, aX, av, S, aY, aZ, b6 int32
	var a0, b7, a1, T, aw, a2, ax, b8, ay, a3, a4, n, b9, a5, ca, a6 int32
	var a7, U, V, W, X, a8, a9, ba, az, aA, Y, cb, cc, cd, Z, ce int32
	var aa, cf, bb, i, f, aB, cg, ch, aC, ci, cj, bc, C, ck, cl, cm int32
	var bd, D, aD, E, cn, ab, co, cp, cq, ac, cr, be, bf, bg, bh, cs int32
	var aE, ct, bi, p, ad, ae, cu, aF, cv, cw, cx, cy, cz, bj, cA, cB int32
	var d, af, cC, cD, cE, cF, cG, cH, cI, bk, cJ, cK, ag, bl, cL, cM int32
	var bm, ah, cN, bn, cO, aG, aH, aI, cP, bo, cQ, cR, bp, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, bq, c0, c1, c2, aJ, c3, br, bs, c4, bt, c5 int32
	var q, r, s, t, u, c6, c7, c8, c9, da, db, g, dc, dd, de int32
	j = 0
	bu = m.G1
	if bu == 2 {
		goto h
	}
	v = l0
	w = l1
	F = l2
	G = l3
	H = l4
	x = l5
	I = l6
	aK = j
	aL = j
	ai = j
	aM = j
i:
	bK = m.G1
	if bK == 2 {
		goto j
	}
	k = j
k:
	bR = m.G1
	if bR == 0 {
		goto l
	}
	aj = aL
	h = aM
m:
	bS = m.G1
	if bS == 0 {
		goto n
	}
	A = v
	L = aK
	N = aj
	O = ai
o:
	bT = m.G1
	aP = 0
	if base.B2i32(bT == aP)|base.B2i32(k == aP) != 0 {
		goto p
	}
q:
	bV = m.G1
	if bV == 0 {
		ap = A
		aR = L
		aq = N
		ar = O
		goto r
	}
	al = A
	am = L
	an = N
	ao = O
s:
	bW = m.G1
	if w != 0 {
		goto t
	}
	aQ = 1
u:
	if aQ == 0 {
		c = al
		as = am
		aT = an
		B = ao
		goto v
	}
	ap = al
	aR = am
	aq = an
	ar = ao
r:
	bX = m.G1
	if bX == 0 {
		goto w
	}
	P = aR
x:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
z:
	b0 = m.G1
	if b0 == 0 {
		bt = P
		goto A
	}
	c = ap
	as = P
	aT = aq
	B = ar
v:
	b1 = m.G1
	if b1 == 0 {
		goto B
	}
	az = as
	aA = aT
	Y = B
C:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	Z = az
E:
	ce = m.G1
	if ce != 0 {
		goto F
	}
	aa = base.B2i32(Z == 0)
G:
	cf = m.G1
	if cf == 0 {
		goto H
	}
	bb = aa
I:
	i = Z
	f = bb
	aB = Y
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cg = m.G1
	if cg == 0 {
		goto K
	}
	aC = aB
L:
	ci = m.G1
	if ci == 0 {
		goto M
	}
	C = aC
N:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(k == 3) != 0 {
		goto O
	}
P:
	cm = m.G1
	if cm == 0 {
		goto Q
	}
	D = i
	aD = f
	E = C
f:
	cn = m.G1
	if cn != 0 {
		goto R
	}
	ab = D
S:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(k == 4) != 0 {
		goto T
	}
	ac = D
U:
	cr = m.G1
	if ac != 0 {
		goto V
	}
	be = 1
W:
	if be == 0 {
		i = ac
		f = ab
		aB = E
		goto J
	}
	bf = ac
	bg = ab
	bh = E
X:
	cs = m.G1
	if cs == 0 {
		goto Y
	}
	bi = bf
Z:
	p = bi
	ad = bg
	ae = bh
b:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(k == 5) != 0 {
		goto aa
	}
	br = p
ab:
	bs = br
ac:
	c4 = m.G1
	if c4 == 0 {
		goto ad
	}
ae:
	bt = bs
A:
	c5 = m.G1
	if c5 == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 44
	by = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+40))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = bz
	w = bJ
	F = bA
	G = bB
	H = bC
	x = bD
	I = bE
	aK = bG
	aL = bF
	ai = bH
	aM = bI
	goto i
a:
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = u
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 4
	db = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = h
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 44
	m.StepsLeft = b
	return 0
j:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	k = bQ
	goto k
l:
	aN = m.G0
	aO = aN - 32
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	aj = aN
	h = aO
	goto m
n:
	if v == 0 {
		goto ag
	}
	ak = 25284815
	o = int32(*(*uint8)(unsafe.Add(a, uint32(v)+93)))
	y = o - 109
	switch y {
	case 0:
		goto ah
	case 1, 2, 3, 4, 5, 6, 7, 8:
		z = ak
		J = o
		K = y
		goto c
	case 9:
		al = v
		am = ak
		an = o
		ao = y
		goto s
	default:
	}
	if o != 186 {
		z = ak
		J = o
		K = y
		goto c
	}
ah:
	z = 25290551
	J = o
	K = y
c:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = z
	A = h + 16
	L = z
	N = J
	O = K
	goto o
ag:
	z = 25315550
	J = aj
	K = ai
	goto c
p:
	m.StepsLeft = b - 1
	Fn2179(m, 21, 25215157, A)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		q = A
		r = L
		s = N
		t = O
		u = 0
		goto a
	}
	goto q
t:
	aQ = bW
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 152486
	*(*int32)(unsafe.Add(a, uint32(h))) = 25261140
	P = 21
	goto x
y:
	m.StepsLeft = b - 1
	Fn2179(m, 21, 25302729, h)
	a = m.M
	b = m.StepsLeft
	aS = 1
	bZ = m.G1
	if bZ == aS {
		q = ap
		r = P
		s = aq
		t = ar
		u = aS
		goto a
	}
	goto z
B:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	if aU == 0 {
		goto ai
	}
	a8 = as
	a9 = aU
	ba = B
aj:
	az = a8
	aA = a9
	Y = ba
	goto C
ai:
	at = 1
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b2 = base.B2i32(l <= 0)
	if l <= 0 {
		U = at
		V = b2
		W = l
		X = B
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l != 1 {
		goto ak
	}
	ay = at
	a3 = B
	a4 = j
al:
	n = *(*int32)(unsafe.Add(a, uint32(aV+a4<<4)+4))
	b9 = base.B2i32(n == 0)
	if n == 0 {
		U = ay
		V = n
		W = b9
		X = a3
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = ca
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+9)))
	if a6 != 0 {
		goto am
	}
	a7 = ay
an:
	U = a7
	V = n
	W = a6
	X = a5
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+91)) = uint8(U)
	a8 = V
	a9 = W
	ba = X
	goto aj
ak:
	au = at
	Q = aV + 20
	aW = j
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q-16)))
	if R != 0 {
		goto ap
	}
	av = au
aq:
	S = *(*int32)(unsafe.Add(a, uint32(Q)))
	aY = 0
	aZ = base.B2i32(S == aY)
	if aZ == aY {
		goto ar
	}
	T = av
	aw = aZ
as:
	a2 = Q + 32
	ax = aW + 2
	if l&2147483646 != ax {
		au = T
		Q = a2
		aW = ax
		goto ao
	}
	b8 = base.B2i32(l&1 == 0)
	if l&1 == 0 {
		U = T
		V = a2
		W = b8
		X = aw
		goto d
	}
	ay = T
	a3 = aw
	a4 = ax
	goto al
ap:
	b3 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = b4
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+9)))
	if b5 != 0 {
		goto at
	}
	aX = au
au:
	av = aX
	goto aq
at:
	aX = 0
	goto au
ar:
	b6 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = a0
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(S)+9)))
	if b7 != 0 {
		goto av
	}
	a1 = av
aw:
	T = a1
	aw = a0
	goto as
av:
	a1 = 0
	goto aw
am:
	a7 = 0
	goto an
D:
	m.StepsLeft = b - 1
	cc = Fn2445(m, c, w, F, G, H, x, I)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		q = c
		r = az
		s = aA
		t = Y
		u = 2
		goto a
	}
	Z = cc
	goto E
F:
	aa = aA
	goto G
H:
	if aa != 0 {
		bf = Z
		bg = aa
		bh = Y
		goto X
	}
	bb = 0
	goto I
K:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if ch != 0 {
		p = i
		ad = f
		ae = aB
		goto b
	}
	aC = base.B2i32(i != 513)
	goto L
M:
	if aC != 0 {
		goto ax
	}
	cj = base.B2i32(25 <= f)
	if !(25 <= f) {
		D = f + 1
		aD = f
		E = cj
		goto f
	}
ax:
	bc = base.B2i32(i != 17)
	if i != 17 {
		p = i
		ad = f
		ae = bc
		goto b
	}
	C = bc
	goto N
O:
	m.StepsLeft = b - 1
	Fn2446(m, c, -1, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		q = c
		r = i
		s = f
		t = C
		u = 3
		goto a
	}
	goto P
Q:
	bd = base.B2i32(f == 0)
	if f == 0 {
		D = 1
		aD = bd
		E = C
		goto f
	}
	p = 17
	ad = bd
	ae = C
	goto b
R:
	ab = aD
	goto S
T:
	m.StepsLeft = b - 1
	cp = Fn2445(m, c, w, F, G, H, x, I)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		q = c
		r = D
		s = ab
		t = E
		u = 4
		goto a
	}
	ac = cp
	goto U
V:
	be = cr
	goto W
Y:
	aE = 0
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if ct == aE {
		bs = aE
		goto ac
	}
	bi = aE
	goto Z
aa:
	aF = 0
	cv = m.G1
	if cv == 2 {
		goto ay
	}
	d = c
	af = p
az:
	cC = m.G1
	if cC == 2 {
		goto aA
	}
	bk = aF
aB:
	cJ = m.G1
	if cJ == 0 {
		goto aC
	}
	ag = aF
	bl = aF
aD:
	cL = m.G1
	if cL == 0 {
		goto aE
	}
	aI = af
aF:
	cP = m.G1
	bo = 0
	if base.B2i32(cP == bo)|base.B2i32(bk == bo) != 0 {
		goto aG
	}
aH:
	cR = m.G1
	if cR == 0 {
		goto aI
	}
	bp = aI
aJ:
	cS = m.G1
	if cS == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c3 = m.G1
	if c3 == 1 {
		q = c
		r = p
		s = ad
		t = ae
		u = 5
		goto a
	}
	br = aJ
	goto ab
ay:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 8
	cz = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(bj)))
	cB = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	d = cA
	af = cB
	goto az
aL:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = d
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = aI
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	aJ = 0
	goto e
aA:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	bk = cI
	goto aB
aC:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+83)))
	ag = cK
	bl = base.B2i32(af == 3082)
	goto aD
aE:
	if bl|ag&255 == 0 {
		bp = af
		goto aJ
	}
	cM = base.B2i32(ag&255 == 0)
	if ag&255 == 0 {
		aH = cM
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+220))
	if bm != 0 {
		aH = bm
		goto g
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = ah
	*(*uint8)(unsafe.Add(a, uint32(d)+83)) = uint8(ah)
	cN = *(*int32)(unsafe.Add(a, uint32(d)+328))
	bn = cN - 1
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = bn
	if bn == ah {
		goto aM
	}
	aG = ah
aN:
	*(*uint16)(unsafe.Add(a, uint32(d)+332)) = uint16(aG)
	aH = aG
g:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 7
	aI = aH
	goto aF
aM:
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(d)+334)))
	aG = cO
	goto aN
aG:
	m.StepsLeft = b - 1
	Fn2262(m, d, 7)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		goto aL
	}
	goto aH
aI:
	aJ = 7
	goto e
aK:
	cT = *(*int32)(unsafe.Add(a, uint32(d)+72))
	aJ = bp & cT
	goto e
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = 0
	goto ae
af:
	m.G0 = h + 32
	m.StepsLeft = b
	return bt
}
func Fn2301(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, a7, a8, a9, ba, bb, g, bc, bd, be, bf, bg, bh, bi, bj, b int32
	var i, al, am, an, ao, ap, aq, bk, bl, bm, bn, bo, bp, bq, j, br int32
	var bs, ar, as, x, aa, f, bt, bu, bv, at, au, bw, av, aw, ax, ay int32
	var ab, az, aA, aB, aC, aD, aE, bx, aF, aG, aH, by, F, d, G, k int32
	var ac, bz, aI, bA, bB, H, bC, aJ, bD, bE, I, J, bF, bG, aK, bH int32
	var K, bI, aL, aM, aN, bJ, bK, L, N, O, bL, bM, bN, P, bO, aO int32
	var aP, aQ, bP, bQ, Q, R, z, bR, bS, bT, A, bU, aR, bV, bW, S int32
	var B, bX, bY, bZ, C, b0, aS, b1, b2, T, U, V, b3, b4, b5, W int32
	var b6, aT, aU, b7, b8, ad, ae, af, b9, ca, cb, aV, e, cc, n, o int32
	var p, q, r, s, t, cd, ce, cf, cg, ch, ci, h, cj, ck, cl int32
	var aW, cm, cn, aX, X, ag, aY, aZ, co, a0, a1, ah, a2, a3, D, Y int64
	var E, a4, u, ai, y, Z, cp, a5, aj, a6, cq, ak, v, w int64
	l = 0
	aW = 0
	a7 = m.G1
	if a7 == 2 {
		goto c
	}
	b = l0
	i = l1
	al = l
	aX = aW
	am = l
	an = l
	ao = l
	ap = l
	X = aW
	aq = l
d:
	bk = m.G1
	if bk == 2 {
		goto e
	}
	j = l
f:
	br = m.G1
	if br == 0 {
		goto g
	}
	x = al
	aa = am
	f = ao
h:
	bt = m.G1
	if bt == 0 {
		goto i
	}
	F = x
	D = aX
	d = aa
	G = an
	k = ap
	Y = X
	ac = aq
j:
	bz = m.G1
	aI = 0
	if base.B2i32(bz == aI)|base.B2i32(j == aI) != 0 {
		goto k
	}
	H = F
l:
	bC = m.G1
	if bC == 0 {
		goto m
	}
	I = H
	E = D
	J = G
n:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	K = I
p:
	bI = m.G1
	if bI == 0 {
		goto q
	}
	L = i
	N = K
	u = E
	O = J
	ai = Y
r:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(j == 2) != 0 {
		goto s
	}
	P = N
t:
	bO = m.G1
	if bO == 0 {
		goto u
	}
	Q = L
	R = P
	z = O
	y = ai
v:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(j == 3) != 0 {
		goto w
	}
	A = R
x:
	bU = m.G1
	if bU == 0 {
		goto y
	}
	S = Q
	Z = u
	B = k
z:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(j == 4) != 0 {
		goto A
	}
	C = A
B:
	b0 = m.G1
	if b0 == 0 {
		goto C
	}
	T = S
	aj = Z
	U = d
	V = z
D:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(j == 5) != 0 {
		goto E
	}
	W = C
F:
	b6 = m.G1
	if b6 == 0 {
		goto G
	}
	ad = b
	ae = W
	ak = aj
	af = U
H:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(j == 6) != 0 {
		goto I
	}
	aV = ae
J:
	e = aV
a:
	cc = m.G1
	if cc == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 48
	bb = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cm = *(*int64)(unsafe.Add(a, uint32(g)+12))
	be = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bf = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bg = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cn = *(*int64)(unsafe.Add(a, uint32(g)+36))
	bi = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = bc
	i = bj
	al = bd
	aX = cm
	am = be
	an = bf
	ao = bg
	ap = bh
	X = cn
	aq = bi
	goto d
b:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = t
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(h)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(h)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = ac
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 48
	m.StepsLeft = c
	return 0
e:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	j = bq
	goto f
g:
	bs = m.G0
	ar = bs - 16
	m.G0 = ar
	as = 0
	x = as
	aa = base.B2i32(i == as)
	f = ar
	goto h
i:
	if aa != 0 {
		e = x
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bu == 0 {
		e = x
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	if bv == 4 {
		e = x
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == 0 {
		e = x
		goto a
	}
	bw = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+20)) = uint8(bw)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if av == 0 {
		goto L
	}
	ax = 0
	ay = av
	ab = ax
	az = ax
M:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aA = ab + 1
	aB = az + base.I32_extend8_s(ay)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i+1+ab))))
	if aC != 0 {
		ay = aC
		ab = aA
		az = aB
		goto M
	}
	aD = aA
	aE = aB
N:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+80))
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if bx != 0 {
		goto O
	}
	a2 = ag
	a3 = X
P:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aG = 16711935
	aH = 8
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = base.I32_rotr(aF&aG, aH) | base.I32_rotr(aF, int32(24))&aG
	by = *(*int32)(unsafe.Add(a, uint32(au)+12))
	F = by
	D = a2
	d = aD
	G = f + aH
	k = aE
	Y = a3
	ac = at
	goto j
L:
	aw = 0
	aD = aw
	aE = aw
	goto N
O:
	if ag == 0 {
		goto Q
	}
	aY = 1
	aZ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+156)))
	co = base.I64_div_s(ag-aY, aZ)
	a0 = co + aY
	a1 = a0
	ah = aZ * a0
R:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	a2 = ah
	a3 = a1
	goto P
Q:
	a1 = X
	ah = 0
	goto R
k:
	m.StepsLeft = c - 1
	bA = m.T0[F].(func(*base.Module, int32, int32, int32, int64) int32)(m, ac, G, 4, D)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		n = b
		o = i
		p = F
		v = D
		q = d
		r = G
		s = k
		w = Y
		t = 0
		goto b
	}
	H = bA
	goto l
m:
	if H != 0 {
		e = H
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+12))
	I = aJ
	E = D + 4
	J = bE
	goto n
o:
	m.StepsLeft = c - 1
	bG = m.T0[J].(func(*base.Module, int32, int32, int32, int64) int32)(m, I, i, d, E)
	a = m.M
	c = m.StepsLeft
	aK = 1
	bH = m.G1
	if bH == aK {
		n = b
		o = i
		p = I
		v = E
		q = d
		r = J
		s = k
		w = Y
		t = aK
		goto b
	}
	K = bG
	goto p
q:
	if K != 0 {
		e = K
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aM = 16711935
	aN = 8
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = base.I32_rotr(d, int32(24))&aM | base.I32_rotr(d&aM, aN)
	a4 = base.I64_extend_i32_u(d)
	bJ = *(*int32)(unsafe.Add(a, uint32(aL)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	L = f + aN
	N = aL
	u = a4 + E
	O = bK
	ai = a4
	goto r
s:
	m.StepsLeft = c - 1
	bM = m.T0[O].(func(*base.Module, int32, int32, int32, int64) int32)(m, N, L, 4, u)
	a = m.M
	c = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		n = b
		o = L
		p = N
		v = u
		q = d
		r = O
		s = k
		w = ai
		t = 2
		goto b
	}
	P = bM
	goto t
u:
	if P != 0 {
		e = P
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aP = 16711935
	aQ = 8
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = base.I32_rotr(k, int32(24))&aP | base.I32_rotr(k&aP, aQ)
	bP = *(*int32)(unsafe.Add(a, uint32(aO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	Q = f + aQ
	R = aO
	z = bQ
	y = u + 4
	goto v
w:
	m.StepsLeft = c - 1
	bS = m.T0[z].(func(*base.Module, int32, int32, int32, int64) int32)(m, R, Q, 4, y)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		n = b
		o = Q
		p = R
		v = u
		q = d
		r = z
		s = k
		w = y
		t = 3
		goto b
	}
	A = bS
	goto x
y:
	if A != 0 {
		e = A
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bV = *(*int32)(unsafe.Add(a, uint32(aR)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+12))
	S = bW
	Z = u + 8
	B = aR
	goto z
A:
	m.StepsLeft = c - 1
	bY = m.T0[S].(func(*base.Module, int32, int32, int32, int64) int32)(m, B, 27709232, 8, Z)
	a = m.M
	c = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		n = b
		o = S
		p = A
		v = Z
		q = d
		r = z
		s = B
		w = y
		t = 4
		goto b
	}
	C = bY
	goto B
C:
	if C != 0 {
		e = C
		goto a
	}
	cp = *(*int64)(unsafe.Add(a, uint32(b)+80))
	a5 = cp + base.I64_extend_i32_u(d+20)
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = a5
	aS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b1 = *(*int32)(unsafe.Add(a, uint32(aS)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+24))
	T = f + 8
	aj = a5
	U = aS
	V = b2
	goto D
E:
	m.StepsLeft = c - 1
	b4 = m.T0[V].(func(*base.Module, int32, int32) int32)(m, U, T)
	a = m.M
	c = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		n = b
		o = T
		p = C
		v = aj
		q = U
		r = V
		s = B
		w = y
		t = 5
		goto b
	}
	W = b4
	goto F
G:
	if W != 0 {
		e = W
		goto a
	}
	aT = 0
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	cq = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if cq <= a6 {
		e = aT
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b7 = *(*int32)(unsafe.Add(a, uint32(aU)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+16))
	ad = b8
	ae = aT
	ak = a6
	af = aU
	goto H
I:
	m.StepsLeft = c - 1
	ca = m.T0[ad].(func(*base.Module, int32, int64) int32)(m, af, ak)
	a = m.M
	c = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		n = ad
		o = T
		p = ae
		v = ak
		q = af
		r = V
		s = B
		w = y
		t = 6
		goto b
	}
	aV = ca
	goto J
K:
	m.G0 = f + 16
	m.StepsLeft = c
	return e
}
func Fn2623(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, bb, bc, bd, be, bf, e, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, d, au, av, aw, ax, ay, az, aA, ag, aB, bq, br, bs, bt, bu int32
	var bv, bw, k, bx, by, H, ah, o, ai, aC, aj, I, aD, aE, ak, aF int32
	var aG, aH, bz, aI, aJ, aK, al, J, aL, K, aM, bA, bB, bC, bD, aN int32
	var aO, am, an, bE, ao, bF, aP, ap, aQ, bG, bH, L, l, c, N, O int32
	var h, i, n, p, bI, aR, bJ, bK, P, bL, bM, aS, bN, bO, Q, R int32
	var S, bP, bQ, aT, bR, T, bS, aU, aV, bT, bU, U, V, q, bV, bW int32
	var bX, W, bY, bZ, b0, b1, X, Y, b2, b3, b4, r, b5, aW, aX, b6 int32
	var aY, Z, aZ, a0, a1, a2, aq, a3, aa, ab, s, b7, b8, a4, b9, ar int32
	var ac, ca, cb, ad, cc, cd, ce, a5, cf, cg, a6, a7, ae, as, ch, at int32
	var ci, cj, a8, t, ck, u, v, w, x, y, z, A, B, C, cl, cm int32
	var cn, co, cp, cq, f, cr, cs, ct int32
	var a9, cu, cv, ba, af, cw, D, j, cx, E, cy, cz, F, G int64
	g = 0
	a9 = 0
	bb = m.G1
	if bb == 2 {
		goto d
	}
	d = l0
	au = g
	av = g
	aw = g
	ax = g
	ay = g
	az = g
	aA = g
	ag = g
	aB = g
	ba = a9
	af = a9
e:
	bq = m.G1
	if bq == 2 {
		goto f
	}
	k = g
g:
	bx = m.G1
	if bx == 0 {
		goto h
	}
	L = au
	l = av
	c = aw
	N = ax
	O = ay
	h = az
	i = aA
	n = ag
	p = aB
	D = ba
i:
	bI = m.G1
	aR = 0
	if base.B2i32(bI == aR)|base.B2i32(k == aR) != 0 {
		goto j
	}
	P = L
k:
	bL = m.G1
	if bL == 0 {
		goto l
	}
	Q = P
	R = N
	S = O
	j = D
m:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(k == 1) != 0 {
		goto n
	}
	T = Q
o:
	bS = m.G1
	if bS == 0 {
		goto p
	}
	U = T
	V = R
	q = S
	E = af
q:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(k == 2) != 0 {
		goto r
	}
	W = U
s:
	bY = m.G1
	if bY == 0 {
		goto t
	}
	X = W
	Y = V
u:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(k == 3) != 0 {
		goto v
	}
	r = X
w:
	b5 = m.G1
	if b5 == 0 {
		goto x
	}
	aY = l
	Z = Y
	aZ = h
	a0 = i
	a1 = n
y:
	a2 = d
	aq = aY
	a3 = q
	aa = aZ
	ab = a0
	s = a1
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = m.G1
	if b7 == 0 {
		goto A
	}
	ar = a2
	ac = a3
B:
	ca = m.G1
	if ca == 0 {
		goto C
	}
	ad = ar
D:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(k == 4) != 0 {
		goto E
	}
	a5 = ad
F:
	cf = m.G1
	if cf == 0 {
		goto G
	}
	a6 = ab
	a7 = s
H:
	ae = a6
	as = a7
I:
	ch = m.G1
	if ch == 0 {
		goto J
	}
K:
	cj = m.G1
	if cj != 0 {
		goto L
	}
	a8 = r | as
M:
	t = a8
b:
	ck = m.G1
	if ck == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 56
	bf = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bo = *(*int32)(unsafe.Add(a, uint32(e)+36))
	cu = *(*int64)(unsafe.Add(a, uint32(e)+40))
	cv = *(*int64)(unsafe.Add(a, uint32(e)+48))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = bg
	au = bp
	av = bh
	aw = bi
	ax = bj
	ay = bk
	az = bl
	aA = bm
	ag = bn
	aB = bo
	ba = cu
	af = cv
	goto e
a:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = C
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = G
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 56
	m.StepsLeft = b
	return 0
f:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	k = bw
	goto g
h:
	by = m.G0
	H = by - 16
	m.G0 = H
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+52))
	cw = *(*int64)(unsafe.Add(a, uint32(o)+80))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+168))
	aj = aC - 200
	if aj <= 0 {
		am = ai
		an = ag
		goto c
	}
	I = aC - 201
	aD = base.I32_div_u_s(I, int32(200))
	aE = 3
	if aD&aE != aE {
		goto O
	}
	aK = aj
	al = ai
P:
	if uint32(I) < 600 {
		am = al
		an = I
		goto c
	}
	J = aK - 600
	aL = al
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = J + ah
	aM = 600
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(K+aM))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(K+200))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(K+400))))
	aN = bB + (bC + (aL + bA + bD))
	aO = 800
	if aO < J+aM {
		J = J - aO
		aL = aN
		goto Q
	}
	am = aN
	an = I
c:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(d)+28)))
	ao = 8
	bF = bE | ao
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(bF)
	aP = *(*int32)(unsafe.Add(a, uint32(o)+68))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aQ = 16711935
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = base.I32_rotr(ap&aQ, ao) | base.I32_rotr(ap, int32(24))&aQ
	bG = *(*int32)(unsafe.Add(a, uint32(aP)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	L = aP
	l = ap
	c = o
	N = bH
	O = H + ao
	h = am
	i = ah
	n = an
	p = H
	D = cw
	goto i
O:
	ak = aj
	aF = (aD + 1) & 3
	aG = ai
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = ak - 200
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(ak+ah))))
	aI = aG + bz
	aJ = aF - 1
	if aJ != 0 {
		ak = aH
		aF = aJ
		aG = aI
		goto R
	}
	aK = aH
	al = aI
	goto P
j:
	m.StepsLeft = b - 1
	bJ = m.T0[N].(func(*base.Module, int32, int32, int32, int64) int32)(m, L, O, 4, D)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		u = d
		v = L
		w = l
		x = N
		y = O
		z = h
		A = i
		B = n
		F = D
		G = af
		C = 0
		goto a
	}
	P = bJ
	goto k
l:
	if P != 0 {
		t = P
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+168))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+68))
	bN = *(*int32)(unsafe.Add(a, uint32(aS)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	Q = aS
	R = bO
	S = bM
	j = D + 4
	goto m
n:
	m.StepsLeft = b - 1
	bQ = m.T0[R].(func(*base.Module, int32, int32, int32, int64) int32)(m, Q, i, S, j)
	a = m.M
	b = m.StepsLeft
	aT = 1
	bR = m.G1
	if bR == aT {
		u = d
		v = Q
		w = l
		x = R
		y = S
		z = h
		A = i
		B = n
		F = j
		G = af
		C = aT
		goto a
	}
	T = bQ
	goto o
p:
	if T != 0 {
		t = T
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cx = *(*int64)(unsafe.Add(a, uint32(c)+168))
	aV = 16711935
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = base.I32_rotr(h, int32(24))&aV | base.I32_rotr(h&aV, int32(8))
	bT = *(*int32)(unsafe.Add(a, uint32(aU)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	U = aU
	V = bU
	q = p + 12
	E = j + cx
	goto q
r:
	m.StepsLeft = b - 1
	bW = m.T0[V].(func(*base.Module, int32, int32, int32, int64) int32)(m, U, q, 4, E)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		u = d
		v = U
		w = l
		x = V
		y = q
		z = h
		A = i
		B = n
		F = j
		G = E
		C = 2
		goto a
	}
	W = bW
	goto s
t:
	if W != 0 {
		t = W
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bZ + 1
	cy = *(*int64)(unsafe.Add(a, uint32(c)+80))
	cz = *(*int64)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = cy + cz + 8
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	X = b1
	Y = b0
	goto u
v:
	m.StepsLeft = b - 1
	b3 = Fn2517(m, X, Y)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		u = d
		v = X
		w = l
		x = Y
		y = q
		z = h
		A = i
		B = n
		F = j
		G = E
		C = 3
		goto a
	}
	r = b3
	goto w
x:
	aW = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if aW <= 0 {
		t = r
		goto b
	}
	aX = 0
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aY = aX
	Z = b6
	aZ = 16
	a0 = aW
	a1 = aX
	goto y
A:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	a4 = aa + b8
	b9 = *(*int32)(unsafe.Add(a, uint32(a4+4)))
	ar = a4
	ac = base.B2i32(uint32(b9) < uint32(Z))
	goto B
C:
	if ac != 0 {
		ae = ab
		as = s
		goto I
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ar)))
	ad = cb
	goto D
E:
	m.StepsLeft = b - 1
	cd = Fn2517(m, ad, Z)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		u = ad
		v = r
		w = aq
		x = Z
		y = ac
		z = aa
		A = ab
		B = s
		F = j
		G = E
		C = 4
		goto a
	}
	a5 = cd
	goto F
G:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+104))
	a6 = cg
	a7 = a5 | s
	goto H
J:
	at = aq + 1
	ci = base.B2i32(at < ae)
	if at < ae {
		a2 = ci
		aq = at
		a3 = ac
		aa = aa + 48
		ab = ae
		s = as
		goto z
	}
	goto K
L:
	a8 = r
	goto M
N:
	m.G0 = p + 16
	m.StepsLeft = b
	return t
}
func Fn2658(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aJ, aK, aL, aM, aN, r, aO, aP, aQ, aR, aS, aT, o, N, ab int32
	var O, P, Q, aU, aV, aW, aX, aY, aZ, a0, e, a1, a2, v, a3, ac int32
	var ad, ae, af, ag, ah, d, f, a4, a5, ai, aj, w, c, s, a6, a7 int32
	var x, a8, a9, y, ba, ak, bb, bc, R, bd, be, bf, bg, bh, al, am int32
	var an, bi, bj, z, bk, ao, bl, ap, bm, aq, A, t, bn, bo, B, bp int32
	var bq, C, br, bs, bt, S, bu, bv, bw, bx, by, ar, as, at, bz, bA int32
	var D, bB, bC, au, bD, av, E, g, bE, bF, F, bG, bH, bI, bJ, G int32
	var bK, bL, H, bM, bN, bO, T, bP, bQ, bR, bS, bT, aw, ax, ay, bU int32
	var bV, I, bW, bX, U, bY, az, J, aA, aB, aC, aD, aE, V, aF, W int32
	var X, Y, bZ, b0, K, b1, b2, L, b3, b4, b5, Z, b6, b7, b8, b9 int32
	var ca, aG, aH, aI, cb, cc, aa, cd, ce, h, i, j, k, l, n, cf int32
	var cg, ch, ci, cj, ck, u, cl, cm, cn int32
	var p int64
	_, _, _, _, _, _, _, _ = be, bg, bv, bx, bQ, bS, b7, b9
	q = 0
	aJ = m.G1
	if aJ == 2 {
		goto c
	}
	o = l0
	N = q
	ab = q
	O = q
	P = q
	Q = q
d:
	aU = m.G1
	if aU == 2 {
		goto e
	}
	e = q
f:
	a1 = m.G1
	if a1 == 0 {
		goto g
	}
	v = ab
h:
	a3 = m.G1
	if a3 == 0 {
		goto i
	}
	ad = P
	ae = Q
j:
	af = N
	ag = v
	ah = O
	d = ad
	f = ae
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	w = af
	c = ag
	s = ah
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	x = w
o:
	a8 = m.G1
	if a8 == 0 {
		goto p
	}
	y = x
q:
	ba = m.G1
	ak = 0
	if base.B2i32(ba == ak)|base.B2i32(e == ak) != 0 {
		goto r
	}
	R = y
s:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	am = R
u:
	an = am
v:
	bi = m.G1
	if bi == 0 {
		goto w
	}
	z = an
x:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
z:
	ap = z
A:
	bm = m.G1
	if bm == 0 {
		goto B
	}
	A = ap
	t = s
C:
	bn = m.G1
	if bn == 0 {
		goto D
	}
	B = A
E:
	bp = m.G1
	if bp == 0 {
		goto F
	}
	C = B
G:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(e == 2) != 0 {
		goto H
	}
	S = C
I:
	bu = m.G1
	if bu == 0 {
		goto J
	}
	as = S
K:
	at = as
L:
	bz = m.G1
	if bz == 0 {
		goto M
	}
	D = at
N:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(e == 3) != 0 {
		goto O
	}
P:
	au = D
Q:
	bD = m.G1
	if bD == 0 {
		goto R
	}
	E = au
	g = t
S:
	bE = m.G1
	if bE == 0 {
		goto T
	}
	F = E
U:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(e == 4) != 0 {
		goto V
	}
W:
	bI = m.G1
	if bI == 0 {
		goto X
	}
	G = F
Y:
	bK = m.G1
	if bK == 0 {
		goto Z
	}
	H = G
aa:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(e == 5) != 0 {
		goto ab
	}
	T = H
ac:
	bP = m.G1
	if bP == 0 {
		goto ad
	}
	ax = T
ae:
	ay = ax
af:
	bU = m.G1
	if bU == 0 {
		goto ag
	}
	I = ay
ah:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(e == 6) != 0 {
		goto ai
	}
aj:
	U = I
ak:
	bY = m.G1
	if bY == 0 {
		goto al
	}
	aC = c
	aD = d
	aE = f
am:
	V = U
	aF = aC
	W = g
	X = aD
	Y = aE
an:
	bZ = m.G1
	if bZ == 0 {
		goto ao
	}
	K = aF
ap:
	b1 = m.G1
	if b1 == 0 {
		goto aq
	}
	L = K
ar:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(e == 7) != 0 {
		goto as
	}
	Z = L
at:
	b6 = m.G1
	if b6 == 0 {
		goto au
	}
	aH = Z
av:
	aI = aH
aw:
	cb = m.G1
	if cb == 0 {
		goto ax
	}
	aa = aI
ay:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(e == 8) != 0 {
		goto az
	}
b:
	m.StepsLeft = b
	return
c:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	aP = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(r)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(r)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(r)+4))
	o = aO
	N = aT
	ab = aP
	O = aQ
	P = aR
	Q = aS
	goto d
a:
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = n
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 4
	ck = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(u))) = o
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 24
	m.StepsLeft = b
	return
e:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	e = a0
	goto f
g:
	if o == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	v = base.B2i32(a2 <= 0)
	goto h
i:
	if v != 0 {
		V = N
		aF = v
		W = O
		X = P
		Y = Q
		goto an
	}
	ac = 0
	ad = ac
	ae = ac
	goto j
l:
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ai = d + a5
	aj = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	w = base.B2i32(aj == 0)
	c = ai
	s = aj
	goto m
n:
	if w != 0 {
		ap = w
		goto A
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[25]))
	x = base.B2i32(a7 == 0)
	goto o
p:
	if x != 0 {
		an = x
		goto v
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[26]))
	y = a9
	goto q
r:
	m.StepsLeft = b - 1
	bb = m.T0[y].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	bc = m.G1
	if bc == 1 {
		h = y
		i = c
		j = s
		k = d
		l = f
		n = 0
		goto a
	}
	R = bb
	goto s
t:
	be = 28479688
	bf = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = bf - R
	bg = 28479724
	bh = *(*int32)(unsafe.Add(a, _consts[28]))
	al = bh - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = al
	am = al
	goto u
w:
	bj = *(*int32)(unsafe.Add(a, _consts[29]))
	z = bj
	goto x
y:
	m.StepsLeft = b - 1
	m.T0[z].(func(*base.Module, int32))(m, s)
	a = m.M
	b = m.StepsLeft
	ao = 1
	bl = m.G1
	if bl == ao {
		h = z
		i = c
		j = s
		k = d
		l = f
		n = ao
		goto a
	}
	goto z
B:
	aq = *(*int32)(unsafe.Add(a, uint32(c+36)))
	A = base.B2i32(aq == 0)
	t = aq
	goto C
D:
	if A != 0 {
		au = A
		goto Q
	}
	bo = *(*int32)(unsafe.Add(a, _consts[25]))
	B = base.B2i32(bo == 0)
	goto E
F:
	if B != 0 {
		at = B
		goto L
	}
	bq = *(*int32)(unsafe.Add(a, _consts[26]))
	C = bq
	goto G
H:
	m.StepsLeft = b - 1
	bs = m.T0[C].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		h = C
		i = c
		j = t
		k = d
		l = f
		n = 2
		goto a
	}
	S = bs
	goto I
J:
	bv = 28479688
	bw = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = bw - S
	bx = 28479724
	by = *(*int32)(unsafe.Add(a, _consts[28]))
	ar = by - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = ar
	as = ar
	goto K
M:
	bA = *(*int32)(unsafe.Add(a, _consts[29]))
	D = bA
	goto N
O:
	m.StepsLeft = b - 1
	m.T0[D].(func(*base.Module, int32))(m, t)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		h = D
		i = c
		j = t
		k = d
		l = f
		n = 3
		goto a
	}
	goto P
R:
	av = *(*int32)(unsafe.Add(a, uint32(c+48)))
	E = base.B2i32(av == 0)
	g = av
	goto S
T:
	if E != 0 {
		U = E
		goto ak
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = bF
	goto U
V:
	m.StepsLeft = b - 1
	Fn2658(m, F)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		h = F
		i = c
		j = g
		k = d
		l = f
		n = 4
		goto a
	}
	goto W
X:
	bJ = *(*int32)(unsafe.Add(a, _consts[25]))
	G = base.B2i32(bJ == 0)
	goto Y
Z:
	if G != 0 {
		ay = G
		goto af
	}
	bL = *(*int32)(unsafe.Add(a, _consts[26]))
	H = bL
	goto aa
ab:
	m.StepsLeft = b - 1
	bN = m.T0[H].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		h = H
		i = c
		j = g
		k = d
		l = f
		n = 5
		goto a
	}
	T = bN
	goto ac
ad:
	bQ = 28479688
	bR = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = bR - T
	bS = 28479724
	bT = *(*int32)(unsafe.Add(a, _consts[28]))
	aw = bT - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = aw
	ax = aw
	goto ae
ag:
	bV = *(*int32)(unsafe.Add(a, _consts[29]))
	I = bV
	goto ah
ai:
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		h = I
		i = c
		j = g
		k = d
		l = f
		n = 6
		goto a
	}
	goto aj
al:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(c))) = p
	az = d + 56
	J = f + 1
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	aB = base.B2i32(J < aA)
	if J < aA {
		af = U
		ag = aB
		ah = g
		d = az
		f = J
		goto k
	}
	aC = aB
	aD = az
	aE = J
	goto am
ao:
	b0 = *(*int32)(unsafe.Add(a, _consts[25]))
	K = base.B2i32(b0 == 0)
	goto ap
aq:
	if K != 0 {
		aI = K
		goto aw
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[26]))
	L = b2
	goto ar
as:
	m.StepsLeft = b - 1
	b4 = m.T0[L].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		h = V
		i = L
		j = W
		k = X
		l = Y
		n = 7
		goto a
	}
	Z = b4
	goto at
au:
	b7 = 28479688
	b8 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = b8 - Z
	b9 = 28479724
	ca = *(*int32)(unsafe.Add(a, _consts[28]))
	aG = ca - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = aG
	aH = aG
	goto av
ax:
	cc = *(*int32)(unsafe.Add(a, _consts[29]))
	aa = cc
	goto ay
az:
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, o)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		h = V
		i = aa
		j = W
		k = X
		l = Y
		n = 8
		goto a
	}
	goto b
	goto b
}
func Fn2684(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, a9, ba, bb, bc, bd, e, be, bf, bg, bh, bi, bj, bk, bl, b int32
	var d, ad, at, N, O, au, i, bm, bn, bo, bp, bq, br, bs, f, bt int32
	var bu, av, bv, y, r, bw, bx, z, by, bz, P, bA, aw, bB, bC, Q int32
	var R, bD, ax, ay, bE, bF, S, bG, bH, az, A, aA, bI, aB, bJ, aC int32
	var ae, af, bK, bL, aD, bM, T, B, s, t, bN, bO, aE, bP, u, bQ int32
	var aF, aG, ag, bR, bS, bT, aH, v, ah, bU, aI, ai, C, D, aj, bV int32
	var aJ, ak, w, bW, bX, bY, U, bZ, aK, b0, b1, V, E, b2, b3, b4 int32
	var W, b5, b6, aL, aM, aN, b7, b8, aO, X, b9, ca, cb, cc, F, G int32
	var H, I, cd, ce, cf, J, cg, aP, ch, Y, ci, aQ, aR, K, Z, aa int32
	var cj, ck, L, cl, cm, ab, cn, aS, co, cp, aT, aU, cq, aV, aW, cr int32
	var aX, al, am, cs, aY, aZ, a0, a1, a2, ct, a3, an, a4, a5, ac, a6 int32
	var cu, a7, a8, ao, ap, aq, cv, cw, ar, cx, cy, as, cz, cA, cB, cC int32
	var cD, cE, cF, x, cG, j, k, l, n, o, p, q, cH, cI, cJ, cK int32
	var cL, cM, g, cN, cO, cP int32
	_ = cA
	h = 0
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	b = l0
	d = l1
	ad = h
	at = h
	N = h
	O = h
	au = h
	i = h
j:
	bm = m.G1
	if bm == 2 {
		goto k
	}
	f = h
l:
	bt = m.G1
	if bt == 0 {
		goto m
	}
	y = at
	r = au
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	z = ad
p:
	by = m.G1
	if by == 0 {
		goto q
	}
	P = y
r:
	bA = m.G1
	if bA == 0 {
		goto s
	}
	Q = z
	R = P
t:
	bD = m.G1
	ax = 0
	if base.B2i32(bD == ax)|base.B2i32(f == ax) != 0 {
		goto u
	}
	S = Q
v:
	bG = m.G1
	if bG == 0 {
		goto w
	}
	az = S
x:
	A = az
	aA = R
y:
	bI = m.G1
	if bI == 0 {
		goto z
	}
	aC = aA
A:
	ae = A
	af = aC
d:
	bK = m.G1
	if bK == 0 {
		goto B
	}
	T = ae
	B = af
	s = N
	t = O
C:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
	u = T
E:
	bQ = m.G1
	if bQ == 0 {
		goto F
	}
	ag = B
G:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(f == 2) != 0 {
		goto H
	}
	aH = u
I:
	v = aH
	ah = ag
e:
	bU = m.G1
	if bU == 0 {
		goto J
	}
	ai = v
	C = ah
	D = s
	aj = t
f:
	bV = m.G1
	if bV == 0 {
		goto K
	}
	ak = ai
	w = aj
L:
	bW = m.G1
	if bW == 0 {
		goto M
	}
	U = ak
N:
	bZ = m.G1
	if bZ == 0 {
		goto O
	}
	V = U
	E = C
P:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(f == 3) != 0 {
		goto Q
	}
	W = V
R:
	b5 = m.G1
	if b5 == 0 {
		goto S
	}
	aL = E
T:
	aM = W
	aN = aL
U:
	b7 = m.G1
	if b7 == 0 {
		goto V
	}
W:
	aO = aM
	X = aN
X:
	b9 = m.G1
	if b9 == 0 {
		goto Y
	}
	F = aO
	G = D
	H = w
	I = i
Z:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 4) != 0 {
		goto aa
	}
	J = X
ab:
	cg = m.G1
	if cg == 0 {
		goto ac
	}
	Y = d
ad:
	ci = m.G1
	if ci == 0 {
		goto ae
	}
	K = Y
	Z = F
	aa = G
af:
	cj = m.G1
	if cj == 0 {
		goto ag
	}
	L = aa
ah:
	cl = m.G1
	if cl == 0 {
		goto ai
	}
	ab = K
aj:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(f == 5) != 0 {
		goto ak
	}
	aT = ab
al:
	aU = aT
am:
	cq = m.G1
	if cq == 0 {
		goto an
	}
	aX = aU
ao:
	al = aX
	am = L
g:
	cs = m.G1
	if cs == 0 {
		goto ap
	}
	aZ = al
aq:
	a0 = aZ
	a1 = Z
	a2 = am
ar:
	ct = m.G1
	if ct == 0 {
		goto as
	}
	a3 = a0
	an = a1
	a4 = J
	a5 = a2
	ac = H
	a6 = I
at:
	cu = m.G1
	if cu == 0 {
		goto au
	}
	ao = a3
	ap = a4
	aq = a5
av:
	cv = m.G1
	if cv == 0 {
		goto aw
	}
	ar = aq
ax:
	cx = m.G1
	if cx == 0 {
		goto ay
	}
	as = ao
az:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 6) != 0 {
		goto aA
	}
h:
	cC = m.G1
	if cC == 0 {
		goto aB
	}
c:
	cE = m.G1
	if cE == 0 {
		goto aC
	}
aD:
	x = an
b:
	cG = m.G1
	if cG == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 32
	bd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = be
	d = bl
	ad = bf
	at = bg
	N = bh
	O = bi
	au = bj
	i = bk
	goto j
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = q
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = p
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 32
	m.StepsLeft = c
	return 0
k:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	f = bs
	goto l
m:
	bu = m.G0
	av = bu - 16
	m.G0 = av
	bv = *(*int32)(unsafe.Add(a, uint32(b)+232))
	y = bv
	r = av
	goto n
o:
	if y != 0 {
		ai = ad
		C = y
		D = N
		aj = O
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	z = bx
	goto p
q:
	switch z {
	case 0, 5:
	default:
		ae = z
		af = y
		goto d
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	P = bz
	goto r
s:
	if P != 0 {
		A = z
		aA = P
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bB = *(*int32)(unsafe.Add(a, uint32(aw)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+28))
	Q = aw
	R = bC
	goto t
u:
	ay = 1
	m.StepsLeft = c - 1
	bE = m.T0[R].(func(*base.Module, int32, int32) int32)(m, Q, ay)
	a = m.M
	c = m.StepsLeft
	bF = m.G1
	if bF == ay {
		j = d
		k = Q
		l = R
		n = N
		o = O
		p = i
		q = 0
		goto a
	}
	S = bE
	goto v
w:
	if S != 0 {
		x = S
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	az = bH
	goto x
z:
	aB = base.B2i32(A&255 == 5)
	if A&255 == 5 {
		ae = A
		af = aB
		goto d
	}
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(bJ)
	aC = aB
	goto A
B:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+236))
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	bM = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	T = aD
	B = bM
	s = r + 12
	t = bL
	goto C
D:
	m.StepsLeft = c - 1
	bO = m.T0[B].(func(*base.Module, int32, int32, int32, int32) int32)(m, T, t, 0, s)
	a = m.M
	c = m.StepsLeft
	aE = 1
	bP = m.G1
	if bP == aE {
		j = d
		k = T
		l = B
		n = s
		o = t
		p = i
		q = aE
		goto a
	}
	u = bO
	goto E
F:
	if u != 0 {
		v = u
		ah = B
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aG = base.B2i32(aF == 0)
	if aF == 0 {
		v = u
		ah = aG
		goto e
	}
	ag = aG
	goto G
H:
	m.StepsLeft = c - 1
	bS = Fn2584(m, b)
	a = m.M
	c = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		j = d
		k = u
		l = ag
		n = s
		o = t
		p = i
		q = 2
		goto a
	}
	aH = bS
	goto I
J:
	if v != 0 {
		x = v
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if aI != 0 {
		ai = v
		C = aI
		D = s
		aj = t
		goto f
	}
	x = 0
	goto b
K:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	ak = base.B2i32(uint32(aJ) < 4)
	w = aJ
	goto L
M:
	if ak == 0 {
		goto aF
	}
aG:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	U = bY
	goto N
aF:
	bX = base.B2i32(w != 5)
	if w != 5 {
		aO = bX
		X = C
		goto X
	}
	goto aG
O:
	if U != 0 {
		aM = U
		aN = C
		goto U
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+28))
	V = aK
	E = b1
	goto P
Q:
	m.StepsLeft = c - 1
	b3 = m.T0[E].(func(*base.Module, int32, int32) int32)(m, V, 4)
	a = m.M
	c = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		j = d
		k = V
		l = E
		n = D
		o = w
		p = i
		q = 3
		goto a
	}
	W = b3
	goto R
S:
	if W != 0 {
		a3 = d
		an = W
		a4 = E
		a5 = D
		ac = w
		a6 = i
		goto at
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	aL = b6
	goto T
V:
	b8 = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(b8)
	goto W
Y:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b)+11)))
	cb = *(*int32)(unsafe.Add(a, uint32(b)+168))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+224))
	F = 0
	G = cc
	H = cb
	I = ca
	goto Z
aa:
	m.StepsLeft = c - 1
	ce = Fn2660(m, X, d, I, H, G)
	a = m.M
	c = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		j = d
		k = F
		l = X
		n = G
		o = H
		p = I
		q = 4
		goto a
	}
	J = ce
	goto ab
ac:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aP
	if J == aP {
		x = F
		goto b
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	Y = ch
	goto ad
ae:
	if Y != 0 {
		a0 = Y
		a1 = F
		a2 = G
		goto ar
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	K = aR
	Z = aQ
	aa = base.B2i32(aR == 0)
	goto af
ag:
	if aa != 0 {
		al = K
		am = aa
		goto g
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	L = ck
	goto ah
ai:
	if L != 0 {
		aU = K
		goto am
	}
	cm = *(*int32)(unsafe.Add(a, uint32(K)+32))
	ab = cm
	goto aj
ak:
	aS = 1
	m.StepsLeft = c - 1
	co = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, Z, aS)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == aS {
		j = ab
		k = Z
		l = J
		n = L
		o = H
		p = I
		q = 5
		goto a
	}
	aT = co
	goto al
an:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	aW = base.B2i32(aV == 5)
	if aV == 5 {
		al = aW
		am = L
		goto g
	}
	cr = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(cr)
	aX = aW
	goto ao
ap:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(aY)
	aZ = aY
	goto aq
as:
	x = J
	goto b
au:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ao = a8
	ap = a7
	aq = base.B2i32(a8 == 0)
	goto av
aw:
	if aq != 0 {
		goto c
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	ar = cw
	goto ax
ay:
	if ar != 0 {
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	as = cy
	goto az
aA:
	m.StepsLeft = c - 1
	cA = m.T0[as].(func(*base.Module, int32, int32) int32)(m, ap, ac)
	a = m.M
	c = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		j = as
		k = an
		l = ap
		n = ar
		o = ac
		p = a6
		q = 6
		goto a
	}
	goto h
aB:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+18)))
	if cD == 5 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+18)) = uint8(ac)
	goto c
aC:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	*(*uint8)(unsafe.Add(a, uint32(b)+19)) = uint8(cF)
	goto aD
aE:
	m.G0 = r + 16
	m.StepsLeft = c
	return x
}
func Fn2964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aQ, aR, aS, aT, aU, h, aV, aW, aX, aY, aZ, a0, a1, k, d int32
	var e, E, ao, F, f, a2, a3, a4, a5, a6, a7, a8, i, a9, ba, A int32
	var ap, bb, aq, bc, bd, W, be, G, bf, bg, H, bh, bi, I, bj, bk int32
	var ar, bl, w, bm, bn, bo, bp, J, bq, br, bs, g, bt, bu, bv, K int32
	var bw, bx, by, X, bz, bA, bB, Y, bC, bD, bE, x, as, at, au, Z int32
	var bF, bG, L, bH, bI, bJ, av, aa, N, bK, aw, O, P, bL, bM, Q int32
	var ax, bN, ay, bO, bP, y, R, c, S, bQ, bR, az, aA, aB, ab, ac int32
	var ad, bS, bT, aC, ae, aD, af, aE, aF, aG, bU, aH, aI, B, ag, bV int32
	var bW, bX, l, bY, aJ, aK, ah, aL, bZ, b0, aM, aN, n, o, p, q int32
	var r, s, b1, b2, b3, b4, b5, b6, j, b7, b8, b9 int32
	var ca, z, ai, aj, t, ak, T, u, al, am, U, V, C, aO, aP, an int64
	var v int64
	_, _ = bA, bD
	D = 0
	aQ = m.G1
	if aQ == 2 {
		goto f
	}
	k = l0
	d = l1
	e = l2
	E = l3
	ao = D
	F = D
	z = 0
	f = D
g:
	a2 = m.G1
	if a2 == 2 {
		goto h
	}
	i = D
i:
	a9 = m.G1
	ba = m.G1
	if ba != 0 {
		goto j
	}
	A = base.B2i32(k == 0)
k:
	if A != 0 {
		goto l
	}
	ap = 1
m:
	if ap != 0 {
		goto n
	}
	G = F
o:
	bf = m.G1
	if bf == 0 {
		goto p
	}
	H = A
q:
	bh = m.G1
	if bh == 0 {
		goto r
	}
	I = H
s:
	bj = m.G1
	if base.B2i32(bj == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	w = I
u:
	bm = m.G1
	if bm == 0 {
		goto v
	}
	J = G
	u = z
w:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	g = J
y:
	bt = m.G1
	if bt == 0 {
		goto z
	}
	K = w
A:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
	X = K
C:
	bz = m.G1
	if bz == 0 {
		goto D
	}
	au = X
	Z = g
	al = u
E:
	bF = m.G1
	if bF == 0 {
		goto F
	}
	L = au
G:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(i == 4) != 0 {
		goto H
	}
	av = Z
I:
	aa = L
	N = av
	am = al
J:
	bK = m.G1
	if N != 0 {
		goto K
	}
	aw = 1
L:
	if aw == 0 {
		y = e
		R = aa
		c = N
		V = am
		S = f
		goto b
	}
	O = aa
	P = N
	U = am
d:
	bL = m.G1
	bM = m.G1
	if bM != 0 {
		goto M
	}
	Q = base.B2i32(d == 0)
N:
	if Q != 0 {
		goto O
	}
	ax = 1
P:
	if ax != 0 {
		goto Q
	}
R:
	bP = m.G1
	if bP == 0 {
		goto S
	}
	y = Q
	R = O
	c = P
	V = U
	S = f
b:
	bQ = m.G1
	if bQ == 0 {
		goto T
	}
	aH = d
	aI = y
	B = R
	an = V
	ag = S
U:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(i == 6) != 0 {
		goto V
	}
	l = k
W:
	bY = m.G1
	if bY == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 36
	aU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ca = *(*int64)(unsafe.Add(a, uint32(h)+24))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k = aV
	d = a1
	e = aW
	E = aX
	ao = aY
	F = aZ
	z = ca
	f = a0
	goto g
a:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = s
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 4
	b6 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = q
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = r
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 36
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
	i = a8
	goto i
j:
	A = ao
	goto k
l:
	ap = a9
	goto m
n:
	bb = m.G1
	aq = 0
	if base.B2i32(bb == aq)|base.B2i32(i == aq) != 0 {
		goto Y
	}
	W = F
Z:
	be = m.G1
	if be == 0 {
		aa = A
		N = W
		am = z
		goto J
	}
	G = W
	goto o
Y:
	m.StepsLeft = b - 1
	bc = Fn2210(m, k, 44)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		n = d
		o = e
		p = A
		q = F
		v = z
		r = f
		s = 0
		goto a
	}
	W = bc
	goto Z
p:
	bg = *(*int32)(unsafe.Add(a, _consts[25]))
	H = base.B2i32(bg == 0)
	goto q
r:
	if H != 0 {
		au = H
		Z = G
		al = z
		goto E
	}
	bi = *(*int32)(unsafe.Add(a, _consts[31]))
	I = bi
	goto s
t:
	m.StepsLeft = b - 1
	bk = m.T0[I].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bl = m.G1
	if bl == ar {
		n = d
		o = e
		p = I
		q = G
		v = z
		r = f
		s = ar
		goto a
	}
	w = bk
	goto u
v:
	bn = *(*int32)(unsafe.Add(a, _consts[32]))
	if uint32(bn) <= 43 {
		goto aa
	}
ab:
	ai = *(*int64)(unsafe.Add(a, _consts[33]))
	if ai <= 0 {
		T = ai
		goto c
	}
	aj = base.I64_extend_i32_s(w)
	t = int64(*(*uint32)(unsafe.Add(a, _consts[27])))
	if ai-aj <= t {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[34])) = 0
	T = t
c:
	bp = *(*int32)(unsafe.Add(a, _consts[35]))
	J = bp
	u = T
	goto w
aa:
	*(*int32)(unsafe.Add(a, _consts[32])) = 44
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[34])) = 1
	ak = *(*int64)(unsafe.Add(a, _consts[36]))
	if ak == 0 {
		T = t
		goto c
	}
	bo = base.B2i32(t < ak-aj)
	if t < ak-aj {
		T = t
		goto c
	}
	O = w
	P = bo
	U = t
	goto d
x:
	m.StepsLeft = b - 1
	br = m.T0[J].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		n = d
		o = e
		p = w
		q = J
		v = u
		r = f
		s = 2
		goto a
	}
	g = br
	goto y
z:
	bu = base.B2i32(g == 0)
	if g == 0 {
		O = bu
		P = g
		U = u
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, _consts[26]))
	K = bv
	goto A
B:
	m.StepsLeft = b - 1
	bx = m.T0[K].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		n = d
		o = e
		p = K
		q = g
		v = u
		r = f
		s = 3
		goto a
	}
	X = bx
	goto C
D:
	bA = 28479688
	bB = *(*int32)(unsafe.Add(a, _consts[27]))
	Y = bB + X
	*(*int32)(unsafe.Add(a, _consts[27])) = Y
	bC = *(*int32)(unsafe.Add(a, _consts[37]))
	if uint32(bC) < uint32(Y) {
		goto ad
	}
ae:
	bD = 28479724
	bE = *(*int32)(unsafe.Add(a, _consts[28]))
	x = bE + 1
	*(*int32)(unsafe.Add(a, _consts[28])) = x
	as = *(*int32)(unsafe.Add(a, _consts[38]))
	at = base.B2i32(uint32(x) <= uint32(as))
	if uint32(x) <= uint32(as) {
		y = e
		R = x
		c = g
		V = u
		S = at
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = x
	y = e
	R = x
	c = g
	V = u
	S = at
	goto b
ad:
	*(*int32)(unsafe.Add(a, _consts[37])) = Y
	goto ae
F:
	bG = *(*int32)(unsafe.Add(a, _consts[35]))
	L = bG
	goto G
H:
	m.StepsLeft = b - 1
	bI = m.T0[L].(func(*base.Module, int32) int32)(m, 44)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		n = d
		o = e
		p = L
		q = Z
		v = al
		r = f
		s = 4
		goto a
	}
	av = bI
	goto I
K:
	aw = bK
	goto L
M:
	Q = e
	goto N
O:
	ax = bL
	goto P
Q:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(i == 5) != 0 {
		goto af
	}
ag:
	goto R
af:
	ay = 1
	m.StepsLeft = b - 1
	Fn2775(m, k, d, ay)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == ay {
		n = d
		o = Q
		p = O
		q = P
		v = U
		r = f
		s = 5
		goto a
	}
	goto ag
S:
	m.StepsLeft = b
	return 0
T:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	bR = 2955
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(bR)
	az = 1
	aA = E - y + az
	aB = y - az
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = 1
	ac = aA - ab
	ad = aB + ab
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+uint32(_consts[30]))))
	if bT&ab != 0 {
		aA = ac
		aB = ad
		goto ah
	}
	aC = 1
	ae = E - aC
	aD = ac + aC
	aO = base.I64_extend_i32_s(ac) + 2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = aO - 1
	af = 1
	aE = aD - af
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	aG = ae - af
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[30]))))
	if bU&af != 0 {
		ae = aG
		aD = aE
		aO = aP
		goto ai
	}
	aH = aG
	aI = aF
	B = aE
	an = aP
	ag = ad
	goto U
V:
	m.StepsLeft = b - 1
	bW = Fn2210(m, k, an)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		n = aH
		o = aI
		p = B
		q = c
		v = an
		r = ag
		s = 6
		goto a
	}
	l = bW
	goto W
X:
	if l == 0 {
		goto e
	}
	if B != 0 {
		goto aj
	}
ak:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l+B))) = uint8(aJ)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aK == aJ {
		goto e
	}
	ah = l
	aL = aK
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aL&255)+uint32(_consts[30]))))
	if bZ&1 != 0 {
		goto am
	}
an:
	aM = ah + 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if aN != 0 {
		ah = aM
		aL = aN
		goto al
	}
e:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	m.StepsLeft = b
	return c
aj:
	base.MemoryCopy(m, l, ag, B)
	goto ak
am:
	b0 = 32
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(b0)
	goto an
}
func Fn3131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, a7, a8, a9, ba, bb, c, bc, bd, be, bf, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, e, f, r, E, F, s, v, t, au int32
	var av, aw, ax, ay, az, G, H, bs, bt, bu, bv, bw, bx, by, w, bz int32
	var bA, aA, aB, ae, bB, af, aC, aD, bC, aE, bD, bE, I, bF, x, J int32
	var k, h, i, u, l, bG, aF, aG, aH, aI, aJ, K, bH, aK, bI, bJ int32
	var y, bK, aL, bL, aM, bM, bN, aN, bO, bP, bQ, L, N, O, bR, aO int32
	var bS, z, A, B, bT, bU, ag, bV, aP, P, Q, aQ, aR, n, o, ah int32
	var ai, bW, aS, bX, bY, aj, C, ak, p, bZ, aT, b0, aU, b1, b2, R int32
	var q, D, b3, aV, b4, b5, b6, al, b7, S, b8, aW, j, am, aX, aY int32
	var an, T, b9, ca, cb, U, cc, cd, aZ, a0, a1, a2, ao, ap, aq, ar int32
	var ce, a3, a4, as, cf, a5, a6, at, cg, ch, V, W, X, Y, Z, aa int32
	var ab, ac, ad, ci, cj, ck, cl, cm, cn, d, co, cp, cq int32
	g = 0
	a7 = m.G1
	if a7 == 2 {
		goto f
	}
	e = l0
	f = l1
	r = l2
	E = l3
	F = l4
	s = l5
	v = l6
	t = l7
	au = g
	av = g
	aw = g
	ax = g
	ay = g
	az = g
	G = g
	H = g
g:
	bs = m.G1
	if bs == 2 {
		goto h
	}
	w = g
i:
	bz = m.G1
	if bz == 0 {
		goto j
	}
	x = F
	J = au
	k = av
	h = aw
	i = ax
	u = ay
	l = az
k:
	bG = m.G1
	if bG == 0 {
		goto l
	}
	K = J
m:
	bH = m.G1
	aK = 0
	if base.B2i32(bH == aK)|base.B2i32(w == aK) != 0 {
		goto n
	}
o:
	bJ = m.G1
	if bJ == 0 {
		z = x
		A = K
		B = k
		goto a
	}
	y = K
c:
	bK = m.G1
	if bK == 0 {
		goto p
	}
	L = x
	N = y
	O = k
q:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(w == 1) != 0 {
		goto r
	}
s:
	z = L
	A = N
	B = O
a:
	bT = m.G1
	if bT == 0 {
		goto t
	}
	ag = A
u:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	aP = B
	P = H
w:
	Q = E
	aQ = z
	aR = t
	n = ag
	o = aP
	ah = u
	ai = G
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = m.G1
	if bW == 0 {
		goto y
	}
	C = Q
	ak = aQ
	p = aR
z:
	bZ = m.G1
	if bZ == 0 {
		goto A
	}
	R = ak
	q = ah
	D = ai
B:
	b3 = m.G1
	if D != 0 {
		goto C
	}
	aV = 1
D:
	if aV != 0 {
		goto E
	}
	S = R
F:
	b8 = m.G1
	if b8 == 0 {
		goto G
	}
	aX = S
	aY = D
H:
	an = aX
	T = aY
I:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(w == 3) != 0 {
		goto J
	}
K:
	cb = m.G1
	if cb == 0 {
		goto L
	}
	a1 = an
	a2 = p
M:
	ao = a1
	ap = a2
	aq = q
	ar = T
d:
	ce = m.G1
	if ce == 0 {
		goto N
	}
	as = o
O:
	cf = m.G1
	if cf != 0 {
		goto P
	}
	a5 = as + l
Q:
	a6 = as
	at = a5
R:
	cg = m.G1
	if cg == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + -64
	bb = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bk = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = bc
	f = br
	r = bd
	E = be
	F = bf
	s = bg
	v = bh
	t = bi
	au = bj
	av = bk
	aw = bl
	ax = bm
	ay = bn
	az = bo
	G = bp
	H = bq
	goto g
b:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = ad
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = ac
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - -64
	m.StepsLeft = b
	return 0
h:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	w = by
	goto i
j:
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+43)))
	if bA == 1 {
		goto T
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+60))
	if ae == 0 {
		goto U
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	af = bB + 12
	aC = -1
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = aC + 1
	bC = *(*int32)(unsafe.Add(a, uint32(af)))
	if ae != bC {
		af = af + 16
		aC = aD
		goto V
	}
	aE = aD
W:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if F < 0 {
		goto X
	}
	I = F
Y:
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	x = I
	J = bF & 128
	k = ae
	h = aE
	i = bD
	u = aB
	l = I + 1
	goto k
T:
	aA = -999
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	m.StepsLeft = b
	return 0
U:
	aE = -32768
	goto W
X:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+44))
	I = bE
	goto Y
l:
	if J != 0 {
		y = J
		goto c
	}
	aF = 0
	aG = base.B2i32(s == aF)
	if aG == aF {
		goto Z
	}
	aJ = aG
aa:
	K = aJ
	goto m
Z:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	aI = base.B2i32(aH == 0)
	if aH == 0 {
		y = aI
		goto c
	}
	aJ = aI
	goto aa
n:
	m.StepsLeft = b - 1
	Fn2989(m, e, x, h, f, r)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		V = E
		W = x
		X = t
		Y = K
		Z = k
		aa = u
		ab = G
		ac = H
		ad = 0
		goto b
	}
	goto o
p:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(u)+91)))
	if aL != 0 {
		z = aL
		A = y
		B = k
		goto a
	}
	bL = base.B2i32(h == 1)
	if h == 1 {
		z = bL
		A = y
		B = k
		goto a
	}
	aM = h << 4
	bM = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(aM+bM)+4))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+9)))
	bO = base.B2i32(aN == 0)
	if aN == 0 {
		z = bO
		A = aM
		B = k
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	L = bQ
	N = base.B2i32(r == 114)
	O = bP
	goto q
r:
	m.StepsLeft = b - 1
	Fn3204(m, e, h, L, N, O)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bS = m.G1
	if bS == aO {
		V = E
		W = L
		X = t
		Y = N
		Z = O
		aa = u
		ab = G
		ac = H
		ad = aO
		goto b
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	bU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = bU
	goto u
v:
	if ag != 0 {
		aP = 0
		P = s + 1
		goto w
	}
	a6 = 0
	at = l
	goto R
y:
	aS = o + l
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(n)+55)))
	if bX&3 != 2 {
		aj = Q
		goto e
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	if bY&128 == 0 {
		aj = Q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	aj = 0
e:
	C = aj
	ak = base.B2i32(s == 0)
	p = aS
	goto z
A:
	if ak == 0 {
		goto ab
	}
ac:
	aU = *(*int32)(unsafe.Add(a, uint32(i)+108))
	b1 = *(*int32)(unsafe.Add(a, uint32(i)+112))
	b2 = *(*int32)(unsafe.Add(a, uint32(n)+44))
	R = aU
	q = b2
	D = base.B2i32(aU < b1)
	goto B
ab:
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o+P))))
	b0 = base.B2i32(aT == 0)
	if aT == 0 {
		ao = b0
		ap = p
		aq = ah
		ar = ai
		goto d
	}
	goto ac
C:
	aV = b3
	goto D
E:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(w == 2) != 0 {
		goto ad
	}
	al = R
ae:
	b7 = m.G1
	if b7 == 0 {
		an = al
		T = D
		goto I
	}
	S = al
	goto F
ad:
	m.StepsLeft = b - 1
	b5 = Fn2425(m, i, r, p, q, h)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		V = C
		W = R
		X = p
		Y = n
		Z = o
		aa = q
		ab = D
		ac = P
		ad = 2
		goto b
	}
	al = b5
	goto ae
G:
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = S + 1
	aW = *(*int32)(unsafe.Add(a, uint32(i)+104))
	j = aW + S*20
	am = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(am)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(j)+1)) = uint8(am)
	aX = j
	aY = aW
	goto H
J:
	m.StepsLeft = b - 1
	Fn3129(m, e, n)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		V = C
		W = an
		X = p
		Y = n
		Z = o
		aa = q
		ab = T
		ac = P
		ad = 3
		goto b
	}
	goto K
L:
	U = *(*int32)(unsafe.Add(a, uint32(i)+108))
	cc = base.B2i32(U <= 0)
	if U <= 0 {
		ao = U
		ap = cc
		aq = q
		ar = T
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(i)+104))
	aZ = cd + U*20 - 18
	a0 = C & 255
	*(*uint16)(unsafe.Add(a, uint32(aZ))) = uint16(a0)
	a1 = aZ
	a2 = a0
	goto M
N:
	a3 = o + 1
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	if a4 != 0 {
		Q = C
		aQ = ao
		aR = ap
		n = a4
		o = a3
		ah = aq
		ai = ar
		goto x
	}
	as = a3
	goto O
P:
	a5 = l
	goto Q
S:
	ch = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if ch < at {
		goto af
	}
ag:
	m.StepsLeft = b
	return a6
af:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = at
	goto ag
}
func Fn3142(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, bf, bg, bh, bi, bj, f, bk, bl, bm, bn, bo, bp, o, d, S int32
	var T, U, V, bq, br, bs, bt, bu, bv, bw, W, bx, by, X, Y, bz int32
	var bA, z, p, g, bB, bC, Z, aa, k, q, r, ab, ac, h, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, A, B, an, ao, C, ap, aq, ar int32
	var as, at, au, s, av, D, t, E, aw, ax, F, ay, az, aA, G, aB int32
	var bD, bE, aC, aD, aE, aF, aG, aH, aI, u, bF, bG, H, I, aJ, J int32
	var bH, bI, aK, aL, K, L, bJ, aM, aN, aO, aP, v, e, bK, N, bL int32
	var aQ, aR, bM, bN, bO, l, w, O, aS, aT, i, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, P, Q, bP, a4, a5, R, a6, a7, a8, a9, ba int32
	var bb, bc, x, n, bd, be, y, bQ, bR, bS, bT, bU, bV, bW, j, bX int32
	var bY, bZ int32
	_ = bM
	c = 0
	bf = m.G1
	if bf == 2 {
		goto f
	}
	o = l0
	d = l1
	S = c
	T = c
	U = c
	V = c
g:
	bq = m.G1
	if bq == 2 {
		goto h
	}
	W = c
i:
	bx = m.G1
	if bx == 0 {
		goto j
	}
	z = S
	p = U
	g = V
k:
	bB = m.G1
	if bB == 0 {
		goto l
	}
	aM = z
	aN = T
	aO = p
m:
	aP = aM
	v = aN
	e = aO
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = m.G1
	if bK == 0 {
		goto o
	}
	N = aP
p:
	bL = m.G1
	aQ = 0
	if base.B2i32(bL == aQ)|base.B2i32(W == aQ) != 0 {
		goto q
	}
r:
	bO = m.G1
	if bO == 0 {
		goto s
	}
	be = e
t:
	y = be
a:
	bQ = m.G1
	if bQ == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 24
	bj = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bo = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = bk
	d = bp
	S = bl
	T = bm
	U = bn
	V = bo
	goto g
v:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = aR
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = g
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 24
	m.StepsLeft = b
	return 0
h:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	W = bw
	goto i
j:
	by = m.G0
	X = by - 16
	m.G0 = X
	Y = 0
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+33)))
	z = base.B2i32(bA&64 == Y)
	p = Y
	g = X
	goto k
l:
	if z != 0 {
		y = p
		goto a
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+43)))
	if bC != 0 {
		y = p
		goto a
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if aa != 0 {
		goto w
	}
	D = Z
x:
	t = *(*int32)(unsafe.Add(a, uint32(d)+60))
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aw != 0 {
		goto y
	}
	G = c
z:
	aB = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if aB != 0 {
		goto A
	}
	aD = t + 60
	aE = t - -64
B:
	aF = 28480084
	aG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if aG == 0 {
		K = aF
		goto b
	}
	aH = aG
	aI = aE
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(aI)))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if G != bF {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(u)+12))
	H = bG
	I = E
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if aJ == J {
		goto E
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[39]))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[39]))))
	if bH != bI {
		goto d
	}
F:
	aK = 1
	H = H + aK
	I = I + aK
	goto D
w:
	k = aa
	q = Z
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if r <= 0 {
		s = q
		goto e
	}
	ab = r & 3
	ac = 0
	if 4 <= uint32(r) {
		goto H
	}
	an = ac
	ao = q
I:
	C = k + an<<3 + 36
	ap = ab
	aq = ao
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	if 31 < ar {
		goto K
	}
	as = int32(1) << (uint(ar) % 32)
L:
	at = aq | as
	au = ap - 1
	if au != 0 {
		C = C + 8
		ap = au
		aq = at
		goto J
	}
	s = at
e:
	av = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if av != 0 {
		k = av
		q = s
		goto G
	}
	D = s
	goto x
H:
	h = k + 60
	ad = ac
	ae = q
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 31 < af {
		goto N
	}
	ag = int32(1) << (uint(af) % 32)
O:
	ah = *(*int32)(unsafe.Add(a, uint32(h-8)))
	if 31 < ah {
		goto P
	}
	ai = int32(1) << (uint(ah) % 32)
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(h-16)))
	if 31 < aj {
		goto R
	}
	ak = int32(1) << (uint(aj) % 32)
S:
	al = *(*int32)(unsafe.Add(a, uint32(h-24)))
	if 31 < al {
		goto T
	}
	am = int32(1) << (uint(al) % 32)
U:
	A = ag | (ai | (ak | (ae | am)))
	B = ad + 4
	if r&2147483644 != B {
		h = h + 32
		ad = B
		ae = A
		goto M
	}
	if ab == 0 {
		s = A
		goto e
	}
	an = B
	ao = A
	goto I
N:
	ag = -1
	goto O
P:
	ai = -1
	goto Q
R:
	ak = -1
	goto S
T:
	am = -1
	goto U
K:
	as = -1
	goto L
y:
	ax = aw
	F = E + 1
	ay = c
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = (ay + ax&223) * -1640531535
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aA != 0 {
		ax = aA
		F = F + 1
		ay = az
		goto V
	}
	G = az
	goto z
A:
	bD = *(*int32)(unsafe.Add(a, uint32(t)+56))
	bE = base.I32_rem_u_s(G, bD)
	aC = bE<<3 + aB
	aD = aC
	aE = aC + 4
	goto B
b:
	L = *(*int32)(unsafe.Add(a, uint32(K)+8))
	bJ = base.B2i32(L == 0)
	if L == 0 {
		y = D
		goto a
	}
	aM = bJ
	aN = L
	aO = D
	goto m
W:
	K = aF
	goto b
d:
	aL = aH - 1
	if aL != 0 {
		aH = aL
		aI = u
		goto C
	}
	goto W
E:
	if J != 0 {
		goto F
	}
	K = u
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	N = g + 12
	goto p
q:
	aR = 0
	m.StepsLeft = b - 1
	bM = Fn3182(m, o, d, v, N, aR)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto v
	}
	goto r
s:
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if l == 0 {
		x = l
		n = e
		goto c
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(l)+50)))
	if w == 0 {
		x = l
		n = e
		goto c
	}
	O = w & 3
	aS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aT = 0
	if 4 <= uint32(w) {
		goto X
	}
	a4 = aT
	a5 = e
Y:
	R = aS + a4<<1
	a6 = O
	a7 = a5
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(R))))
	if 31 < a8 {
		goto aa
	}
	a9 = int32(1) << (uint(a8) % 32)
ab:
	ba = a7 | a9
	bb = R + 2
	bc = a6 - 1
	if bc != 0 {
		R = bb
		a6 = bc
		a7 = ba
		goto Z
	}
	x = bb
	n = ba
c:
	bd = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if bd != 0 {
		aP = x
		v = bd
		e = n
		goto n
	}
	be = n
	goto t
X:
	i = aS
	aU = aT
	aV = e
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*int16)(unsafe.Add(a, uint32(i+6))))
	if 31 < aW {
		goto ad
	}
	aX = int32(1) << (uint(aW) % 32)
ae:
	aY = int32(*(*int16)(unsafe.Add(a, uint32(i+4))))
	if 31 < aY {
		goto af
	}
	aZ = int32(1) << (uint(aY) % 32)
ag:
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(i+2))))
	if 31 < a0 {
		goto ah
	}
	a1 = int32(1) << (uint(a0) % 32)
ai:
	a2 = int32(*(*int16)(unsafe.Add(a, uint32(i))))
	if 31 < a2 {
		goto aj
	}
	a3 = int32(1) << (uint(a2) % 32)
ak:
	P = aX | (aZ | (a1 | (aV | a3)))
	Q = aU + 4
	if w&65532 != Q {
		i = i + 8
		aU = Q
		aV = P
		goto ac
	}
	bP = base.B2i32(O == 0)
	if O == 0 {
		x = bP
		n = P
		goto c
	}
	a4 = Q
	a5 = P
	goto Y
ad:
	aX = -1
	goto ae
af:
	aZ = -1
	goto ag
ah:
	a1 = -1
	goto ai
aj:
	a3 = -1
	goto ak
aa:
	a9 = -1
	goto ab
u:
	m.G0 = g + 16
	m.StepsLeft = b
	return y
}
func Fn3148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	bR = Fn3180(m, v, e, ad, aN, aO, Q, i, j)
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
	bZ = Fn2425(m, f, 142, k, l, p)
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
	Fn2413(m, f, E, e, -6)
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
	Fn3178(m, t, u, s)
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
func Fn3407(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, cD, cE, cF, cG, cH, c, cI, cJ, cK, cL, cM, cN, cO, cP, cQ int32
	var cR, cS, cT, cU, cV, cW, V, bJ, aT, bK, aU, ax, ay, bL, aV, az int32
	var aW, aA, aB, aC, aX, cX, cY, cZ, c0, c1, c2, c3, A, c4, c5, bM int32
	var bN, bO, aD, u, W, k, c6, X, bP, bQ, c7, c8, aY, aZ, a0, c9 int32
	var bR, bS, da, db, bT, aE, v, Y, dc, dd, bU, bV, bW, w, aF, a1 int32
	var l, n, de, df, bX, p, a2, bY, a3, a4, g, bZ, a5, b0, a6, a7 int32
	var dg, b1, b2, aG, f, i, dh, di, b3, b4, x, y, s, b5, Z, b6 int32
	var b7, dj, b8, b9, q, r, h, dk, a8, dl, a9, dm, ba, ca, cb, cc int32
	var bb, aH, dn, cd, ce, cf, bc, cg, ch, ci, cj, aI, aJ, aK, aL, aM int32
	var do, ck, dp, dq, cl, dr, ds, dt, bd, be, bf, bg, bh, du, aN, cm int32
	var cn, co, cp, bi, bj, bk, bl, bm, bn, dv, cq, aa, bo, bp, bq, ab int32
	var ac, dw, B, ad, br, bs, cr, dx, C, aO, D, E, F, G, H, I int32
	var dy, aP, cs, bt, bu, dz, bv, bw, bx, by, bz, bA, bB, bC, bD, dA int32
	var ct, t, J, K, L, N, O, o, z, P, Q, R, S, T, U, dB int32
	var aQ, dC, bE, dD, dE, dF, dG, dH, ae, dI, dJ, dK, dL, dM, aR, af int32
	var bF, aS, cu, dN, dO, dP, dQ, dR, dS, dT, cv, dU, dV, cw, j, cx int32
	var dW, cy, bG, dX, cz, dY, dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var ag, d9, ea, eb, cA, ec, bH, ed, ee, bI, ef, cB, eg, eh, cC, ei int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ej, ek, el, em, en, eo, d, ep, eq, er int32
	_ = eg
	e = 0
	cD = m.G1
	if cD == 2 {
		goto h
	}
	V = l0
	bJ = l1
	aT = l2
	bK = e
	aU = e
	ax = e
	ay = e
	bL = e
	aV = e
	az = e
	aW = e
	aA = e
	aB = e
	aC = e
	aX = e
i:
	cX = m.G1
	if cX == 2 {
		goto j
	}
	A = e
k:
	c4 = m.G1
	if c4 == 0 {
		goto l
	}
	aD = bJ
	u = aT
	W = bK
	k = bL
m:
	c6 = m.G1
	if c6 == 0 {
		goto n
	}
	aZ = aD
	a0 = aU
o:
	c9 = m.G1
	bR = 0
	if base.B2i32(c9 == bR)|base.B2i32(A == bR) != 0 {
		goto p
	}
	bT = W
q:
	aE = aZ
	v = bT
	Y = a0
c:
	dc = m.G1
	if dc == 0 {
		goto r
	}
	w = aE
	aF = u
	a1 = aV
	l = aW
	n = aX
s:
	de = m.G1
	if de == 0 {
		goto t
	}
	bX = ax
	p = aA
u:
	a2 = V
	bY = aF
	a3 = v
	a4 = Y
	g = bX
	bZ = ay
	a5 = a1
	b0 = az
	a6 = aB
	a7 = aC
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = m.G1
	if dg == 0 {
		goto w
	}
	aG = bY
	f = bZ
	i = b0
x:
	dh = m.G1
	if dh == 0 {
		goto y
	}
	b3 = aG
	b4 = a3
z:
	x = a2
	y = b3
	s = b4
	b5 = a4
	Z = a5
	b6 = a6
	b7 = a7
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = m.G1
	if dj == 0 {
		goto B
	}
	q = b5
	r = b6
	h = b7
C:
	dk = m.G1
	if dk == 0 {
		goto D
	}
	aI = x
	aJ = y
	aK = s
	aL = q
	aM = Z
E:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(A == 1) != 0 {
		goto F
	}
G:
	dq = m.G1
	if dq == 0 {
		goto H
	}
I:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(A == 2) != 0 {
		goto J
	}
K:
	dt = m.G1
	if dt == 0 {
		cC = k
		goto L
	}
	bd = aI
	be = aJ
	bf = aK
	bg = aL
	bh = aM
M:
	du = m.G1
	if du == 0 {
		goto N
	}
	co = bg
	cp = r
O:
	bi = bd
	bj = be
	bk = bf
	bl = co
	bm = bh
	bn = cp
P:
	dv = m.G1
	if dv == 0 {
		goto Q
	}
	aa = bi
	bo = bj
	bp = bk
	bq = bl
	ab = bm
	ac = bn
R:
	dw = m.G1
	if dw == 0 {
		goto S
	}
	C = aa
	aO = bo
	D = bp
	E = bq
	F = f
	G = ab
	H = ac
	I = h
d:
	dy = m.G1
	if dy == 0 {
		goto T
	}
	bt = aO
	bu = g
U:
	dz = m.G1
	if dz == 0 {
		t = C
		J = bt
		K = D
		L = E
		N = bu
		O = F
		o = k
		z = G
		P = i
		Q = l
		R = p
		S = H
		T = I
		U = n
		goto b
	}
	bv = C
	bw = bt
	bx = D
	by = E
	bz = bu
	bA = F
	bB = G
	bC = H
	bD = I
e:
	dA = m.G1
	if dA != 0 {
		goto V
	}
	ct = 25203108
W:
	t = bv
	J = bw
	K = bx
	L = by
	N = bz
	O = bA
	o = k
	z = ct
	P = i
	Q = l
	R = p
	S = bC
	T = bD
	U = n
b:
	dB = m.G1
	if dB == 0 {
		goto X
	}
	aQ = w
Y:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(A == 3) != 0 {
		goto Z
	}
	bH = K
aa:
	ed = m.G1
	if ed == 0 {
		goto ab
	}
	bI = t
ac:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(A == 4) != 0 {
		goto ad
	}
ae:
	cC = o
L:
	ei = m.G1
	if ei == 0 {
		goto af
	}
ag:
	m.StepsLeft = b
	return
h:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 60
	cH = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = cI
	bJ = cW
	aT = cJ
	bK = cK
	aU = cL
	ax = cM
	ay = cN
	bL = cO
	aV = cP
	az = cQ
	aW = cR
	aA = cS
	aB = cT
	aC = cU
	aX = cV
	goto i
a:
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = aw
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 4
	eo = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = av
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 60
	m.StepsLeft = b
	return
j:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	A = c3
	goto k
l:
	c5 = m.G0
	bM = c5 - 144
	m.G0 = bM
	bN = 0
	bO = *(*int32)(unsafe.Add(a, uint32(aT)))
	aD = base.B2i32(bO == bN)
	u = bO
	W = bN
	k = bM
	goto m
n:
	if aD != 0 {
		aE = aD
		v = W
		Y = aU
		goto c
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(u)+16)))
	bP = 514
	if X&bP != bP {
		goto ah
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+18)))
	c7 = base.B2i32(bQ != 1)
	if bQ == 1 {
		c8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
		aE = c7
		v = c8
		Y = X
		goto c
	}
ah:
	aY = X & 1
	if aY != 0 {
		aE = aY
		v = W
		Y = X
		goto c
	}
	aZ = aY
	a0 = X
	goto o
p:
	bS = 1
	m.StepsLeft = b - 1
	da = Fn2203(m, u, bS)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == bS {
		ah = V
		ai = aZ
		aj = u
		ak = W
		al = a0
		am = ax
		an = ay
		ao = k
		ap = aV
		aq = az
		ar = aW
		as = aA
		at = aB
		au = aC
		av = aX
		aw = 0
		goto a
	}
	bT = da
	goto q
r:
	dd = *(*int32)(unsafe.Add(a, uint32(V)))
	bU = *(*int32)(unsafe.Add(a, uint32(dd)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+20))
	if v != 0 {
		goto ai
	}
	bW = 25403579
aj:
	w = bW
	aF = base.B2i32(bV <= 0)
	a1 = 25206143
	l = bU
	n = bV
	goto s
ai:
	bW = v
	goto aj
t:
	if aF != 0 {
		t = V
		J = aF
		K = v
		L = Y
		N = ax
		O = ay
		o = k
		z = a1
		P = az
		Q = l
		R = aA
		S = aB
		T = aC
		U = n
		goto b
	}
	df = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bX = 0
	p = df
	goto u
w:
	b1 = p + g<<4
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	aG = base.B2i32(b2 == 0)
	f = b1
	i = b2
	goto x
y:
	if aG != 0 {
		C = a2
		aO = aG
		D = a3
		E = a4
		F = f
		G = a5
		H = a6
		I = a7
		goto d
	}
	di = *(*int32)(unsafe.Add(a, uint32(f)))
	b3 = w
	b4 = di
	goto z
B:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	q = b8
	r = b9
	h = base.B2i32(b8 != b9)
	goto C
D:
	if h != 0 {
		bd = x
		be = y
		bf = s
		bg = q
		bh = Z
		goto M
	}
	if q != 0 {
		bi = x
		bj = y
		bk = s
		bl = q
		bm = Z
		bn = r
		goto P
	}
	if uint32(g) < 2 {
		bv = x
		bw = y
		bx = s
		by = q
		bz = g
		bA = f
		bB = Z
		bC = r
		bD = h
		goto e
	}
	a8 = 25291144
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if dl != 0 {
		t = x
		J = y
		K = s
		L = q
		N = g
		O = f
		o = k
		z = a8
		P = i
		Q = l
		R = p
		S = r
		T = h
		U = n
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if a9 != 0 {
		t = x
		J = a9
		K = s
		L = q
		N = g
		O = f
		o = k
		z = a8
		P = i
		Q = l
		R = p
		S = r
		T = h
		U = n
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(p)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(dm)+48))
	ca = 0
	cb = base.B2i32(ba == ca)
	if cb == ca {
		goto ak
	}
	cg = cb
	ch = a9
	ci = ba
	cj = q
al:
	aI = cg
	aJ = ch
	aK = ci
	aL = cj
	aM = a8
	goto E
ak:
	cc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bb = ba
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(aH)+28))
	cd = base.B2i32(cc != dn)
	if cd == 0 {
		goto an
	}
	cf = cd
ao:
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bc != 0 {
		bb = bc
		goto am
	}
	cg = cf
	ch = aH
	ci = bc
	cj = cc
	goto al
an:
	ce = *(*int32)(unsafe.Add(a, uint32(aH)+24))
	*(*int32)(unsafe.Add(a, uint32(aH)+28)) = ce
	cf = ce
	goto ao
F:
	m.StepsLeft = b - 1
	Fn2319(m, i)
	a = m.M
	b = m.StepsLeft
	ck = 1
	dp = m.G1
	if dp == ck {
		ah = aI
		ai = w
		aj = aJ
		ak = aK
		al = aL
		am = g
		an = f
		ao = k
		ap = aM
		aq = i
		ar = l
		as = p
		at = r
		au = h
		av = n
		aw = ck
		goto a
	}
	goto G
H:
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cl
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cl
	goto I
J:
	m.StepsLeft = b - 1
	Fn2295(m, l)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		ah = aI
		ai = w
		aj = aJ
		ak = aK
		al = aL
		am = g
		an = f
		ao = k
		ap = aM
		aq = i
		ar = l
		as = p
		at = r
		au = h
		av = n
		aw = 2
		goto a
	}
	goto K
N:
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[39]))))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+uint32(_consts[39]))))
	cn = base.B2i32(aN != cm)
	if aN != cm {
		aa = bd
		bo = be
		bp = bf
		bq = cn
		ab = bh
		ac = aN
		goto R
	}
	co = cn
	cp = aN
	goto O
Q:
	cq = 1
	x = bi
	y = bj + cq
	s = bk + cq
	b5 = bl
	Z = bm
	b6 = bn
	b7 = h
	goto A
S:
	if g != 0 {
		C = aa
		aO = bo
		D = bp
		E = bq
		F = f
		G = ab
		H = ac
		I = h
		goto d
	}
	B = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[40]))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(w+B))))
	bs = base.B2i32(ad != br)
	if bs == 0 {
		goto aq
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(br)+uint32(_consts[39]))))
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[39]))))
	if cr != dx {
		C = aa
		aO = ad
		D = B
		E = cr
		F = bs
		G = ab
		H = ac
		I = h
		goto d
	}
ar:
	B = B + 1
	goto ap
aq:
	if ad != 0 {
		goto ar
	}
	bv = aa
	bw = ad
	bx = B
	by = br
	bz = g
	bA = bs
	bB = ab
	bC = ac
	bD = h
	goto e
T:
	aP = g + 1
	cs = base.B2i32(n != aP)
	if n != aP {
		a2 = C
		bY = cs
		a3 = D
		a4 = E
		g = aP
		bZ = F
		a5 = G
		b0 = i
		a6 = H
		a7 = I
		goto v
	}
	bt = cs
	bu = aP
	goto U
V:
	ct = bB
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	aQ = o + 16
	goto Y
Z:
	bE = 0
	dD = m.G1
	if dD == 2 {
		goto as
	}
	aR = 128
	af = aQ
	bF = z
	aS = o
	cu = bE
at:
	dN = m.G1
	if dN == 2 {
		goto au
	}
	cv = bE
av:
	dU = m.G1
	if dU == 0 {
		goto aw
	}
	j = cu
	cx = bE
ax:
	dW = m.G1
	if dW == 0 {
		goto ay
	}
	bG = aR
az:
	dX = m.G1
	cz = 0
	if base.B2i32(dX == cz)|base.B2i32(cv == cz) != 0 {
		goto aA
	}
aB:
	dZ = m.G1
	if dZ == 0 {
		goto aC
	}
f:
	d2 = m.G1
	if d2 == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ec = m.G1
	if ec == 1 {
		ah = t
		ai = aQ
		aj = J
		ak = K
		al = L
		am = N
		an = O
		ao = o
		ap = z
		aq = P
		ar = Q
		as = R
		at = S
		au = T
		av = U
		aw = 3
		goto a
	}
	bH = cA
	goto aa
as:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 20
	dH = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(ae)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	aR = dI
	af = dJ
	bF = dK
	aS = dL
	cu = dM
	goto at
aE:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = bG
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aS
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = j
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 20
	cA = 0
	goto g
au:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	cv = dT
	goto av
aw:
	dV = m.G0
	cw = dV - 32
	m.G0 = cw
	j = cw
	cx = base.B2i32(aR <= 0)
	goto ax
ay:
	if cx != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(j)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aR
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cy
	*(*uint16)(unsafe.Add(a, uint32(j)+28)) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = af
	bG = j + 8
	goto az
aA:
	m.StepsLeft = b - 1
	Fn2199(m, bG, bF, aS)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aE
	}
	goto aB
aC:
	d0 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(af+d0))) = uint8(d1)
	goto f
aD:
	m.G0 = j + 32
	cA = af
	goto g
ab:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = 1
	ee = *(*int32)(unsafe.Add(a, uint32(t)))
	bI = ee
	goto ac
ad:
	cB = 1
	m.StepsLeft = b - 1
	eg = Fn2258(m, bI, bH, -1, cB, -1)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == cB {
		ah = bI
		ai = aQ
		aj = J
		ak = bH
		al = L
		am = N
		an = O
		ao = o
		ap = z
		aq = P
		ar = Q
		as = R
		at = S
		au = T
		av = U
		aw = 4
		goto a
	}
	goto ae
af:
	m.G0 = cC + 144
	goto ag
}
func Fn3484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var ad, aB, b, ae, af, ag, u, v, w, f, x, y, g, ah, z, h int32
	var A, B, e, i, aC, ai, aj, C, D, ak, j, E, F, al, k, G int32
	var am, l, aD, H, I, aE, an, J, K, ao, n, L, N, ap, o, O int32
	var P, aq, p, ar, Q, R, S, T, q, U, V, as, W, r, at, d int32
	var X, au, av, aw, ax, Y, ay, Z, aa, s, ab, az, ac, t, aA int32
	var aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP int64
	_ = aC
	ad = 0
	aB = m.G0
	b = aB - 16
	m.G0 = b
	if l1 == 133 {
		goto k
	}
	e = l1
	i = ad
l:
	aC = base.B2i32(e != 126)
	if e != 126 {
		P = i
		goto f
	}
	ai = 0
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = ai
	aj = l0 + i
	C = ai
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aH = Fn2398(m, C+aj, b+12)
	c = m.M
	a = m.StepsLeft
	D = C + base.I32_wrap_i64(aH)
	ak = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if ak&-2 == 184 {
		C = D
		goto m
	}
	if ak != 22 {
		G = D
		goto g
	}
	j = 1
	E = D
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aI = Fn2398(m, E+aj, b+12)
	c = m.M
	a = m.StepsLeft
	F = E + base.I32_wrap_i64(aI)
	al = *(*int32)(unsafe.Add(c, uint32(b)+12))
	switch al - 22 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
	if al != 186 {
		k = j
		goto b
	}
	G = F
g:
	am = G + i
	l = 0
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 0
	m.StepsLeft = a - 1
	aJ = Fn2398(m, l0+am+l, b+12)
	c = m.M
	a = m.StepsLeft
	aD = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if 4294967293 < uint32(aD-186) {
		l = base.I32_wrap_i64(aJ) + l
		goto q
	}
	H = l + am
	I = l0 + H
	aE = int32(*(*uint8)(unsafe.Add(c, uint32(I))))
	if aE != 40 {
		P = H
		goto f
	}
	an = 0
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = an
	J = an
r:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aK = Fn2398(m, J+I, b+12)
	c = m.M
	a = m.StepsLeft
	K = J + base.I32_wrap_i64(aK)
	ao = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if ao&-2 == 184 {
		J = K
		goto r
	}
	if ao != 22 {
		O = K
		goto h
	}
	n = 1
	L = K
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aL = Fn2398(m, L+I, b+12)
	c = m.M
	a = m.StepsLeft
	N = L + base.I32_wrap_i64(aL)
	ap = *(*int32)(unsafe.Add(c, uint32(b)+12))
	switch ap - 22 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if ap != 186 {
		o = n
		goto c
	}
	O = N
h:
	P = O + H
f:
	aq = 0
	p = P
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ar = 0
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = ar
	Q = l0 + p
	R = ar
w:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aM = Fn2398(m, R+Q, b+12)
	c = m.M
	a = m.StepsLeft
	S = R + base.I32_wrap_i64(aM)
	T = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if T&-2 == 184 {
		R = S
		goto w
	}
	if T == 22 {
		goto x
	}
	d = T
	X = S
y:
	au = d - 114
	if int32(1)<<(uint(au)%32)&7745 != 0 {
		goto z
	}
	av = 0
A:
	if av != 0 {
		goto a
	}
	if base.B2i32(d == 121)&base.B2i32(aq != 131) != 0 {
		goto a
	}
	if d <= 95 {
		goto B
	}
	if d == 96 {
		goto a
	}
	if d == 133 {
		goto a
	}
	if d == 186 {
		goto a
	}
C:
	if base.B2i32(base.B2i32(e != 19) == 0)&base.B2i32(d == 132) != 0 {
		goto a
	}
	if d == 19 {
		goto D
	}
E:
	aq = d
	p = X + p
	goto v
k:
	ae = 0
	m.StepsLeft = a - 1
	af = Fn3484(m, l0, ae)
	c = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = ae
	ag = l0 + af
	u = ad
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aF = Fn2398(m, u+ag, b+12)
	c = m.M
	a = m.StepsLeft
	v = u + base.I32_wrap_i64(aF)
	w = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if w&-2 == 184 {
		u = v
		goto F
	}
	if w != 22 {
		A = w
		B = v
		goto i
	}
	f = 1
	x = v
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aG = Fn2398(m, x+ag, b+12)
	c = m.M
	a = m.StepsLeft
	y = x + base.I32_wrap_i64(aG)
	g = *(*int32)(unsafe.Add(c, uint32(b)+12))
	switch g - 22 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
	if g != 186 {
		z = g
		h = f
		goto d
	}
	A = g
	B = y
i:
	e = A
	i = B + af
	goto l
J:
	A = z
	B = y
	goto i
d:
	if 0 < h {
		f = h
		x = y
		goto G
	}
	goto J
I:
	ah = 22
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = ah
	z = ah
	h = f - 1
	goto d
H:
	z = 22
	h = f + 1
	goto d
K:
	G = F
	goto g
b:
	if 0 < k {
		j = k
		E = F
		goto n
	}
	goto K
p:
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 22
	k = j - 1
	goto b
o:
	k = j + 1
	goto b
L:
	O = N
	goto h
c:
	if 0 < o {
		n = o
		L = N
		goto s
	}
	goto L
u:
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = 22
	o = n - 1
	goto c
t:
	o = n + 1
	goto c
M:
	m.G0 = b + 16
	m.StepsLeft = a
	return p
a:
	goto M
x:
	q = 1
	U = S
N:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aN = Fn2398(m, U+Q, b+12)
	c = m.M
	a = m.StepsLeft
	V = *(*int32)(unsafe.Add(c, uint32(b)+12))
	switch V - 22 {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
	if V != 186 {
		W = V
		r = q
		goto e
	}
	goto a
Q:
	d = W
	X = at
	goto y
e:
	at = U + base.I32_wrap_i64(aN)
	if 0 < r {
		q = r
		U = at
		goto N
	}
	goto Q
P:
	as = 22
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = as
	W = as
	r = q - 1
	goto e
O:
	W = 22
	r = q + 1
	goto e
z:
	av = base.B2i32(uint32(au) <= 12)
	goto A
B:
	if 3 <= uint32(d-23) {
		goto C
	}
	goto a
D:
	if e != 126 {
		goto a
	}
	aw = 0
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = aw
	ax = X + Q
	Y = aw
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aO = Fn2398(m, Y+ax, b+12)
	c = m.M
	a = m.StepsLeft
	ay = Y + base.I32_wrap_i64(aO)
	Z = *(*int32)(unsafe.Add(c, uint32(b)+12))
	if Z&-2 == 184 {
		Y = ay
		goto R
	}
	if Z == 22 {
		goto S
	}
	aA = Z
T:
	if aA != 132 {
		goto a
	}
	goto E
S:
	aa = ay
	s = 1
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	aP = Fn2398(m, aa+ax, b+12)
	c = m.M
	a = m.StepsLeft
	ab = *(*int32)(unsafe.Add(c, uint32(b)+12))
	switch ab - 22 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	if ab == 186 {
		goto a
	}
	ac = ab
	t = s
j:
	if 0 < t {
		aa = aa + base.I32_wrap_i64(aP)
		s = t
		goto U
	}
	aA = ac
	goto T
W:
	az = 22
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = az
	ac = az
	t = s - 1
	goto j
V:
	ac = 22
	t = s + 1
	goto j
}
func Fn3553(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, br, bs, bt, bu, bv, w, bw, bx, by, bz, bA, e, f, aA, aB int32
	var aC, bB, bC, bD, bE, bF, bG, bH, g, bI, bJ, bK, aD, bL, L, N int32
	var r, bM, aE, bN, aF, O, bO, bP, bQ, bR, bS, P, bT, bU, bV, bW int32
	var Q, s, aG, aH, bX, bY, bZ, b0, b1, b2, b3, ai, b4, b5, R, d int32
	var b6, b7, S, b8, aI, b9, aJ, ca, cb, cc, cd, ce, aK, aj, cf, cg int32
	var D, ch, aL, ci, cj, aM, ck, aN, cl, cm, aO, cn, aP, aQ, ak, co int32
	var cp, cq, cr, aR, aS, aT, cs, ct, cu, cv, cw, cx, T, cy, cz, cA int32
	var U, cB, al, cC, am, cD, cE, aU, c, cF, V, cG, E, cH, aV, cI int32
	var aW, aX, cJ, cK, cL, cM, cN, W, cO, cP, cQ, cR, t, an, x, ao int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, aY, c0, c1, aZ, c2, c3, c4, c5 int32
	var c6, c7, c8, c9, da, X, db, dc, dd, a0, de, df, dg, dh, a1, di int32
	var a2, a3, dj, dk, u, dl, a4, dm, a5, dn, do, dp, y, dq, a6, dr int32
	var ds, dt, Y, du, dv, dw, ap, dx, Z, z, dy, dz, aa, dA, dB, dC int32
	var aq, dD, dE, a7, dF, dG, a8, a9, ba, bb, ar, dH, dI, ab, dJ, dK int32
	var dL, bc, bd, F, dM, dN, q, as, h, dO, dP, ac, A, B, dQ, dR int32
	var be, ad, dS, bf, dT, dU, dV, at, dW, bg, dX, dY, dZ, v, ae, au int32
	var av, af, d0, d1, bh, bi, d2, bj, bk, d3, d4, d5, bl, d6, G, d7 int32
	var aw, d8, d9, ea, i, j, k, l, n, o, eb, ec, ed, ee, ef, eg int32
	var C, eh, ei, ej int32
	var ek, ag, el, bm, H, em, en, bn, bo, ax, eo, bp, I, ay, ah, bq int64
	var ep, J, eq, az, p int64
	_, _ = dE, dF
	K = 0
	br = m.G1
	if br == 2 {
		goto h
	}
	e = l0
	f = l1
	aA = K
	aB = K
	aC = K
	ag = 0
i:
	bB = m.G1
	if bB == 2 {
		goto j
	}
	g = K
k:
	bI = m.G1
	if bI == 0 {
		goto l
	}
	L = aA
	N = aB
	r = aC
m:
	bM = m.G1
	if N != 0 {
		goto n
	}
	aE = 1
o:
	if aE != 0 {
		goto p
	}
	am = L
q:
	cD = m.G1
	if cD == 0 {
		goto r
	}
	aU = am
s:
	c = aU
t:
	cF = m.G1
	if cF != 0 {
		goto u
	}
	V = base.B2i32(c == 0)
v:
	cG = m.G1
	if cG == 0 {
		goto w
	}
	E = V
	H = ag
x:
	cH = m.G1
	if E != 0 {
		goto y
	}
	aV = 1
z:
	if aV != 0 {
		goto A
	}
B:
	dg = m.G1
	if dg == 0 {
		goto C
	}
	a2 = E
	bo = H
D:
	a3 = a2
	ax = bo
E:
	dj = m.G1
	if dj == 0 {
		goto F
	}
	u = a3
G:
	dl = m.G1
	if u != 0 {
		goto H
	}
	a4 = 1
I:
	if a4 != 0 {
		goto J
	}
K:
	dp = m.G1
	if dp == 0 {
		goto L
	}
	y = r
	I = ax
M:
	dq = m.G1
	if y != 0 {
		goto N
	}
	a6 = 1
O:
	if a6 != 0 {
		goto P
	}
	q = e
	as = f
	h = c
	J = I
Q:
	dO = m.G1
	if dO == 0 {
		goto R
	}
	ac = as
	A = u
	B = y
S:
	dQ = m.G1
	if dQ == 0 {
		goto T
	}
	ad = ac
U:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(g == 6) != 0 {
		goto V
	}
W:
	dU = m.G1
	if dU == 0 {
		goto X
	}
	at = ad
Y:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(g == 7) != 0 {
		goto Z
	}
aa:
	dY = m.G1
	if dY == 0 {
		goto ab
	}
	v = q
	ae = at
	au = h
	av = A
	af = B
	az = J
ac:
	d0 = m.G1
	d1 = m.G1
	if d1 != 0 {
		goto ad
	}
	bh = base.B2i32(af&16 == 0)
ae:
	if bh != 0 {
		goto af
	}
	bi = 1
ag:
	if bi != 0 {
		goto ah
	}
ai:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(g == 9) != 0 {
		goto aj
	}
ak:
	G = v
b:
	d7 = m.G1
	if d7 == 0 {
		goto al
	}
d:
	m.StepsLeft = b
	return
h:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 28
	bv = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	bx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	by = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(w)+16))
	ek = *(*int64)(unsafe.Add(a, uint32(w)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = bw
	f = bA
	aA = bx
	aB = by
	aC = bz
	ag = ek
	goto i
a:
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = o
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 4
	eg = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(C)+20)) = p
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 28
	m.StepsLeft = b
	return
j:
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE - 4
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	g = bH
	goto k
l:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bL = int32(*(*int16)(unsafe.Add(a, uint32(aD)+16)))
	L = aD
	N = base.B2i32(bL < 0)
	r = bK
	goto m
n:
	aE = bM
	goto o
p:
	bN = m.G1
	aF = 0
	if base.B2i32(bN == aF)|base.B2i32(g == aF) != 0 {
		goto am
	}
	al = L
an:
	cC = m.G1
	if cC == 0 {
		c = al
		goto t
	}
	am = al
	goto q
am:
	O = 0
	bO = m.G1
	if bO == 2 {
		goto ao
	}
	Q = e
	s = O
	aG = O
	aH = O
ap:
	bX = m.G1
	if bX == 2 {
		goto aq
	}
	ai = O
ar:
	b4 = m.G1
	if b4 == 0 {
		goto as
	}
	R = aG
	d = aH
at:
	b6 = m.G1
	if b6 == 0 {
		goto au
	}
	S = Q
av:
	b8 = m.G1
	if S != 0 {
		goto aw
	}
	aI = 1
ax:
	if aI != 0 {
		goto ay
	}
az:
	cc = m.G1
	if cc == 0 {
		goto aA
	}
e:
	ce = m.G1
	if ce == 0 {
		goto aB
	}
	aj = S
aC:
	cf = m.G1
	if cf == 0 {
		goto aD
	}
	D = R
aE:
	ch = m.G1
	if D != 0 {
		goto aF
	}
	aL = 1
aG:
	if aL != 0 {
		goto aH
	}
	aO = D
aI:
	cn = m.G1
	if cn == 0 {
		goto aJ
	}
	aQ = aO
aK:
	ak = aQ
aL:
	co = m.G1
	if co == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cB = m.G1
	if cB == 1 {
		i = e
		j = f
		k = L
		l = N
		n = r
		p = ag
		o = 0
		goto a
	}
	al = U
	goto an
ao:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(P)))
	bU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = bT
	s = bU
	aG = bW
	aH = bV
	goto ap
f:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = aT
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aR
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aS
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 16
	U = 0
	goto c
aq:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ai = b3
	goto ar
as:
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	R = base.B2i32(0 < s)
	d = b5
	goto at
au:
	if R != 0 {
		aj = Q
		goto aC
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	S = base.B2i32(b7&144 == 0)
	goto av
aw:
	aI = b8
	goto ax
ay:
	b9 = m.G1
	aJ = 0
	if base.B2i32(b9 == aJ)|base.B2i32(ai == aJ) != 0 {
		goto aN
	}
aO:
	cb = m.G1
	if cb == 0 {
		goto e
	}
	goto az
aN:
	m.StepsLeft = b - 1
	Fn2259(m, d)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		aR = S
		aS = R
		aT = 0
		goto f
	}
	goto aO
aA:
	cd = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cd)
	goto e
aB:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aK
	U = aK
	goto c
aD:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	D = base.B2i32(s <= cg)
	goto aE
aF:
	aL = ch
	goto aG
aH:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(ai == 1) != 0 {
		goto aP
	}
	aN = D
aQ:
	cl = m.G1
	if cl == 0 {
		goto aR
	}
	aO = aN
	goto aI
aP:
	m.StepsLeft = b - 1
	cj = Fn2255(m, d, s, 0)
	a = m.M
	b = m.StepsLeft
	aM = 1
	ck = m.G1
	if ck == aM {
		aR = aj
		aS = D
		aT = aM
		goto f
	}
	aN = cj
	goto aQ
aR:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = cm
	goto aL
aJ:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aP
	aQ = aP
	goto aK
aM:
	cp = 32768
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	*(*int32)(unsafe.Add(a, uint32(d))) = cq
	if ak == 0 {
		goto aS
	}
	if s != 0 {
		goto aT
	}
aU:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = cr
	goto c
aS:
	U = 0
	goto c
aT:
	base.MemoryFill(m, ak, int32(0), s)
	goto aU
r:
	cE = *(*int32)(unsafe.Add(a, uint32(am)+8))
	aU = cE
	goto s
u:
	V = N
	goto v
w:
	if V != 0 {
		v = e
		ae = f
		au = c
		av = V
		af = r
		az = ag
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	el = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bm = *(*int64)(unsafe.Add(a, uint32(c)+16))
	E = base.B2i32(uint64(bm+2) < uint64(el))
	H = bm
	goto x
y:
	aV = cH
	goto z
A:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(g == 1) != 0 {
		goto aV
	}
aW:
	df = m.G1
	if df == 0 {
		a3 = E
		ax = H
		goto E
	}
	goto B
aV:
	aW = 2
	aX = 0
	cJ = m.G1
	if cJ == aW {
		goto aX
	}
	t = c
	an = 25303011
	x = aW
	ao = aX
aY:
	cS = m.G1
	cT = m.G1
	if cT == 2 {
		goto aZ
	}
	aY = aX
a0:
	if base.B2i32(cS == 0)|base.B2i32(aY == 0) != 0 {
		goto a1
	}
	aZ = ao
a2:
	c2 = m.G1
	if c2|aZ == 0 {
		goto a3
	}
g:
	a0 = 1
	de = m.G1
	if de == a0 {
		i = e
		j = f
		k = c
		l = E
		n = r
		p = H
		o = a0
		goto a
	}
	goto aW
aX:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 16
	cN = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(W)))
	cP = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cQ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(W)+12))
	t = cO
	an = cP
	x = cQ
	ao = cR
	goto aY
a4:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = 0
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(X))) = t
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ao
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 16
	goto g
aZ:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	aY = cZ
	goto a0
a1:
	m.StepsLeft = b - 1
	c0 = Fn2874(m, t, x)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		goto a4
	}
	aZ = c0
	goto a2
a3:
	if x != 0 {
		goto a5
	}
a6:
	em = *(*int64)(unsafe.Add(a, uint32(t)+16))
	*(*int64)(unsafe.Add(a, uint32(t)+16)) = em + base.I64_extend_i32_u(x)
	goto g
a5:
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	base.MemoryCopy(m, c3+c4, an, x)
	goto a6
C:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = dh + base.I32_wrap_i64(H)
	di = 93
	*(*uint16)(unsafe.Add(a, uint32(a1))) = uint16(di)
	en = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bn = en + 2
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bn
	a2 = a1
	bo = bn
	goto D
F:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	u = base.B2i32(dk == 0)
	goto G
H:
	a4 = dl
	goto I
J:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(g == 2) != 0 {
		goto a7
	}
a8:
	do = m.G1
	if do == 0 {
		goto a9
	}
	goto K
a7:
	a5 = 0
	m.StepsLeft = b - 1
	Fn2880(m, c, a5, a5)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		i = e
		j = f
		k = c
		l = u
		n = r
		p = ax
		o = 2
		goto a
	}
	goto a8
a9:
	m.StepsLeft = b
	return
L:
	eo = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bp = eo - 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bp
	y = base.B2i32(r&16 == 0)
	I = bp
	goto M
N:
	a6 = dq
	goto O
P:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(g == 3) != 0 {
		goto ba
	}
bb:
	dt = m.G1
	if dt != 0 {
		goto bc
	}
	Y = base.B2i32(f == 0)
bd:
	du = m.G1
	if du == 0 {
		goto be
	}
	Z = Y
	z = c
	ah = I
bf:
	dy = m.G1
	if dy == 0 {
		goto bg
	}
	aa = Z
bh:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 4) != 0 {
		goto bi
	}
	aq = aa
bj:
	dD = m.G1
	if dD == 0 {
		goto bk
	}
	a9 = aq
	ba = f
bl:
	bb = a9
	ar = ba
bm:
	dH = m.G1
	if dH == 0 {
		goto bn
	}
	ab = bb
bo:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(g == 5) != 0 {
		goto bp
	}
bq:
	dL = m.G1
	if dL == 0 {
		goto br
	}
	bc = ab
	bd = ar
	F = z
	bq = ah
bs:
	dM = m.G1
	if dM == 0 {
		goto bt
	}
	q = bc
	as = bd
	h = F
	J = bq
	goto Q
ba:
	m.StepsLeft = b - 1
	Fn2884(m, c)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		i = e
		j = f
		k = c
		l = u
		n = y
		p = I
		o = 3
		goto a
	}
	goto bb
bc:
	Y = e
	goto bd
be:
	if Y != 0 {
		bc = Y
		bd = f
		F = c
		bq = I
		goto bs
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+24)))
	if dv != 0 {
		goto d
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = dw - 8
	ay = *(*int64)(unsafe.Add(a, uint32(ap)))
	if !(2 <= uint64(ay)) {
		dx = *(*int32)(unsafe.Add(a, _consts[25]))
		Z = base.B2i32(dx == 0)
		z = ap
		ah = ay
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint32(ap))) = ay - 1
	m.StepsLeft = b
	return
bg:
	if Z != 0 {
		bb = Z
		ar = f
		goto bm
	}
	dz = *(*int32)(unsafe.Add(a, _consts[26]))
	aa = dz
	goto bh
bi:
	m.StepsLeft = b - 1
	dB = m.T0[aa].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		i = aa
		j = f
		k = z
		l = u
		n = y
		p = ah
		o = 4
		goto a
	}
	aq = dB
	goto bj
bk:
	dE = 28479688
	a7 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = a7 - aq
	dF = 28479724
	dG = *(*int32)(unsafe.Add(a, _consts[28]))
	a8 = dG - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = a8
	a9 = a8
	ba = a7
	goto bl
bn:
	dI = *(*int32)(unsafe.Add(a, _consts[29]))
	ab = dI
	goto bo
bp:
	m.StepsLeft = b - 1
	m.T0[ab].(func(*base.Module, int32))(m, z)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		i = ab
		j = ar
		k = z
		l = u
		n = y
		p = ah
		o = 5
		goto a
	}
	goto bq
br:
	m.StepsLeft = b
	return
bt:
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(F)+25)))
	if dN != 0 {
		goto d
	}
	ep = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = ep - 1
	m.StepsLeft = b
	return
R:
	dP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ac = base.B2i32(as == 0)
	A = dP
	B = base.I32_wrap_i64(J)
	goto S
T:
	if ac != 0 {
		at = ac
		goto Y
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+24)))
	if dR != 0 {
		goto bu
	}
	be = 1374
bv:
	ad = be
	goto U
bu:
	be = -1
	goto bv
V:
	bf = 1
	m.StepsLeft = b - 1
	Fn2343(m, q, A, B, bf, ad)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == bf {
		i = q
		j = ad
		k = h
		l = A
		n = B
		p = J
		o = 6
		goto a
	}
	goto W
X:
	dV = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+24)) = uint8(dV)
	G = q
	goto b
Z:
	bg = 1
	m.StepsLeft = b - 1
	Fn2343(m, q, A, B, bg, -1)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == bg {
		i = q
		j = at
		k = h
		l = A
		n = B
		p = J
		o = 7
		goto a
	}
	goto aa
ab:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+25)))
	if dZ != 0 {
		G = q
		goto b
	}
	eq = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = eq - 1
	G = q
	goto b
ad:
	bh = ae
	goto ae
af:
	bi = d0
	goto ag
ah:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 8) != 0 {
		goto bw
	}
bx:
	d4 = m.G1
	if d4 == 0 {
		G = v
		goto b
	}
	goto ai
bw:
	bj = 1
	bk = 0
	m.StepsLeft = b - 1
	Fn2343(m, v, 27730095, bj, bk, bk)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == bj {
		i = v
		j = ae
		k = au
		l = av
		n = af
		p = az
		o = 8
		goto a
	}
	goto bx
aj:
	bl = 1
	m.StepsLeft = b - 1
	Fn2343(m, v, 25302881, 2, bl, 0)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == bl {
		i = v
		j = ae
		k = au
		l = av
		n = af
		p = az
		o = 9
		goto a
	}
	goto ak
al:
	aw = *(*int32)(unsafe.Add(a, uint32(G)))
	d8 = 74
	*(*uint8)(unsafe.Add(a, uint32(aw)+19)) = uint8(d8)
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(aw)+16)))
	ea = d9 | 2048
	*(*uint16)(unsafe.Add(a, uint32(aw)+16)) = uint16(ea)
	goto d
}
func Fn3571(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aU, aV, aW, aX, aY, r, aZ, a0, a1, a2, a3, a4, a5, c, P int32
	var ah, ai, Q, R, S, a6, a7, a8, a9, ba, bb, bc, d, bd, be, bf int32
	var B, s, bg, y, z, T, U, bh, aj, ak, al, am, an, ao, v, ap int32
	var aq, ar, i, bi, as, at, au, av, t, aw, ax, bj, e, bk, bl, bm int32
	var C, ay, V, bn, az, D, A, bo, aA, bp, bq, W, aB, br, bs, aC int32
	var aD, bt, aE, X, Y, f, g, h, bu, bv, bw, aF, bx, by, Z, aG int32
	var aa, ab, bz, aH, bA, bB, aI, E, w, bC, bD, F, bE, bF, G, bG int32
	var bH, bI, ac, bJ, bK, bL, bM, bN, aJ, aK, aL, bO, bP, H, bQ, bR int32
	var aM, bS, aN, I, x, bT, bU, J, bV, bW, K, bX, bY, bZ, ad, b0 int32
	var b1, b2, b3, b4, aO, aP, aQ, b5, b6, L, b7, b8, ae, b9, ca, N int32
	var cb, cc, O, cd, ce, cf, af, cg, ch, ci, cj, ck, aR, aS, aT, cl int32
	var cm, ag, cn, co, j, k, l, n, o, p, cp, cq, cr, cs, ct, cu int32
	var u, cv, cw, cx int32
	_, _, _, _, _, _ = bK, bM, b1, b3, ch, cj
	q = 0
	aU = m.G1
	if aU == 2 {
		goto d
	}
	c = l0
	P = q
	ah = q
	ai = q
	Q = q
	R = q
	S = q
e:
	a6 = m.G1
	if a6 == 2 {
		goto f
	}
	d = q
g:
	bd = m.G1
	if bd == 0 {
		goto h
	}
	B = ah
	s = ai
i:
	bg = m.G1
	if bg == 0 {
		goto j
	}
	al = P
	am = B
	an = Q
	ao = R
	v = S
k:
	ap = al
	aq = am
	ar = an
	i = ao
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bi = m.G1
	if bi == 0 {
		goto m
	}
	au = ap
	av = aq
	t = ar
n:
	aw = au
	ax = av
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = m.G1
	if bj == 0 {
		goto p
	}
	D = aw
	A = ax
q:
	bo = m.G1
	aA = 0
	if base.B2i32(bo == aA)|base.B2i32(d == aA) != 0 {
		goto r
	}
s:
	bq = m.G1
	if bq == 0 {
		aw = D
		ax = A
		goto o
	}
	W = D
	aB = A
t:
	br = m.G1
	if br == 0 {
		goto u
	}
	X = W
	Y = aB
	f = t
	g = i
	h = v
b:
	bu = m.G1
	if bu == 0 {
		goto v
	}
	aa = X
	ab = Y
w:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
y:
	bB = m.G1
	if bB == 0 {
		goto z
	}
	E = aa
	w = ab
A:
	bC = m.G1
	if bC == 0 {
		goto B
	}
	F = E
C:
	bE = m.G1
	if bE == 0 {
		goto D
	}
	G = F
E:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(d == 2) != 0 {
		goto F
	}
	ac = G
G:
	bJ = m.G1
	if bJ == 0 {
		goto H
	}
	aK = ac
I:
	aL = aK
J:
	bO = m.G1
	if bO == 0 {
		goto K
	}
	H = aL
L:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(d == 3) != 0 {
		goto M
	}
N:
	aM = H
O:
	bS = m.G1
	if bS == 0 {
		goto P
	}
	I = aM
	x = w
Q:
	bT = m.G1
	if bT == 0 {
		goto R
	}
	J = I
S:
	bV = m.G1
	if bV == 0 {
		goto T
	}
	K = J
U:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(d == 4) != 0 {
		goto V
	}
	ad = K
W:
	b0 = m.G1
	if b0 == 0 {
		goto X
	}
	aP = ad
Y:
	aQ = aP
Z:
	b5 = m.G1
	if b5 == 0 {
		goto aa
	}
	L = aQ
ab:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(d == 5) != 0 {
		goto ac
	}
ad:
	ae = L
ae:
	b9 = m.G1
	if b9 == 0 {
		goto af
	}
	N = x
ag:
	cb = m.G1
	if cb == 0 {
		goto ah
	}
	O = N
ai:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(d == 6) != 0 {
		goto aj
	}
	af = O
ak:
	cg = m.G1
	if cg == 0 {
		goto al
	}
	aS = af
am:
	aT = aS
an:
	cl = m.G1
	if cl == 0 {
		goto ao
	}
	ag = aT
ap:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(d == 7) != 0 {
		goto aq
	}
c:
	m.StepsLeft = b
	return
d:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 28
	aY = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	c = aZ
	P = a4
	ah = a5
	ai = a0
	Q = a1
	R = a2
	S = a3
	goto e
a:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = p
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = o
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 28
	m.StepsLeft = b
	return
f:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	d = bc
	goto g
h:
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	B = base.B2i32(bf == 0)
	s = be
	goto i
j:
	if B != 0 {
		X = P
		Y = B
		f = Q
		g = R
		h = S
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+36))
	z = *(*int32)(unsafe.Add(a, uint32(c)+52))
	T = 1
	U = int32(uint32(z) >> (uint(T) % 32))
	bh = base.B2i32(uint32(y) < uint32(z))
	if uint32(y) < uint32(z) {
		goto ar
	}
	aj = U - T
as:
	if uint32(y) < uint32(z) {
		goto at
	}
	ak = U
au:
	al = y
	am = bh
	an = U
	ao = ak
	v = aj
	goto k
ar:
	aj = y & (z - T)
	goto as
at:
	ak = 0
	goto au
m:
	as = i << 2
	at = *(*int32)(unsafe.Add(a, uint32(c)+56))
	au = as
	av = at
	t = as + at
	goto n
p:
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	bk = base.B2i32(e == 0)
	if e == 0 {
		W = bk
		aB = e
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bm - 1
	C = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if C != 0 {
		goto av
	}
	az = C
aw:
	D = az
	A = e
	goto q
av:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(ay)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(C)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(V)+44))
	*(*int32)(unsafe.Add(a, uint32(V)+44)) = bn - 1
	az = V
	goto aw
r:
	m.StepsLeft = b - 1
	Fn3578(m, A)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		j = D
		k = A
		l = t
		n = i
		o = v
		p = 0
		goto a
	}
	goto s
u:
	bs = base.B2i32(i == v)
	if i == v {
		X = W
		Y = bs
		f = t
		g = i
		h = v
		goto b
	}
	aC = 1
	aD = i + aC
	bt = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aE = bt - aC
	ap = aD
	aq = aE
	ar = t
	i = aD & aE
	goto l
v:
	bv = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aF = bv - bw
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aF
	bx = *(*int32)(unsafe.Add(a, uint32(s)+8))
	by = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Z = bx - by
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Z
	aG = aF - Z + 10
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aG
	aa = Z
	ab = aG
	goto w
x:
	m.StepsLeft = b - 1
	Fn3573(m, c)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bA = m.G1
	if bA == aH {
		j = aa
		k = ab
		l = f
		n = g
		o = h
		p = aH
		goto a
	}
	goto y
z:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+64))
	E = base.B2i32(aI == 0)
	w = aI
	goto A
B:
	if E != 0 {
		aM = E
		goto O
	}
	bD = *(*int32)(unsafe.Add(a, _consts[25]))
	F = base.B2i32(bD == 0)
	goto C
D:
	if F != 0 {
		aL = F
		goto J
	}
	bF = *(*int32)(unsafe.Add(a, _consts[26]))
	G = bF
	goto E
F:
	m.StepsLeft = b - 1
	bH = m.T0[G].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		j = G
		k = w
		l = f
		n = g
		o = h
		p = 2
		goto a
	}
	ac = bH
	goto G
H:
	bK = 28479688
	bL = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = bL - ac
	bM = 28479724
	bN = *(*int32)(unsafe.Add(a, _consts[28]))
	aJ = bN - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = aJ
	aK = aJ
	goto I
K:
	bP = *(*int32)(unsafe.Add(a, _consts[29]))
	H = bP
	goto L
M:
	m.StepsLeft = b - 1
	m.T0[H].(func(*base.Module, int32))(m, w)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		j = H
		k = w
		l = f
		n = g
		o = h
		p = 3
		goto a
	}
	goto N
P:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	I = base.B2i32(aN == 0)
	x = aN
	goto Q
R:
	if I != 0 {
		ae = I
		goto ae
	}
	bU = *(*int32)(unsafe.Add(a, _consts[25]))
	J = base.B2i32(bU == 0)
	goto S
T:
	if J != 0 {
		aQ = J
		goto Z
	}
	bW = *(*int32)(unsafe.Add(a, _consts[26]))
	K = bW
	goto U
V:
	m.StepsLeft = b - 1
	bY = m.T0[K].(func(*base.Module, int32) int32)(m, x)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		j = K
		k = x
		l = f
		n = g
		o = h
		p = 4
		goto a
	}
	ad = bY
	goto W
X:
	b1 = 28479688
	b2 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = b2 - ad
	b3 = 28479724
	b4 = *(*int32)(unsafe.Add(a, _consts[28]))
	aO = b4 - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = aO
	aP = aO
	goto Y
aa:
	b6 = *(*int32)(unsafe.Add(a, _consts[29]))
	L = b6
	goto ab
ac:
	m.StepsLeft = b - 1
	m.T0[L].(func(*base.Module, int32))(m, x)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		j = L
		k = x
		l = f
		n = g
		o = h
		p = 5
		goto a
	}
	goto ad
af:
	ca = *(*int32)(unsafe.Add(a, _consts[25]))
	N = base.B2i32(ca == 0)
	goto ag
ah:
	if N != 0 {
		aT = N
		goto an
	}
	cc = *(*int32)(unsafe.Add(a, _consts[26]))
	O = cc
	goto ai
aj:
	m.StepsLeft = b - 1
	ce = m.T0[O].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		j = ae
		k = O
		l = f
		n = g
		o = h
		p = 6
		goto a
	}
	af = ce
	goto ak
al:
	ch = 28479688
	ci = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = ci - af
	cj = 28479724
	ck = *(*int32)(unsafe.Add(a, _consts[28]))
	aR = ck - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = aR
	aS = aR
	goto am
ao:
	cm = *(*int32)(unsafe.Add(a, _consts[29]))
	ag = cm
	goto ap
aq:
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		j = ae
		k = ag
		l = f
		n = g
		o = h
		p = 7
		goto a
	}
	goto c
	goto c
}
func Fn3686(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bv, bw, bx, by, bz, u, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var d, e, g, aO, X, aP, aQ, aR, G, bJ, bK, bL, bM, bN, bO, bP int32
	var h, bQ, bR, aS, bS, ax, H, bT, bU, Y, y, D, bV, aT, ay, bW int32
	var aU, bX, bY, i, bZ, b0, Z, b1, aa, b2, b3, b4, ab, b5, aV, b6 int32
	var aW, b7, I, b8, b9, az, aX, ca, aY, cb, cc, aZ, a0, ac, ad, cd int32
	var ce, ae, cf, cg, af, ch, ci, cj, aA, ck, cl, a1, cm, cn, a2, a3 int32
	var a4, a5, aB, co, cp, ag, cq, cr, cs, a6, ct, a7, a8, aC, ah, E int32
	var F, cu, a9, cv, cw, aD, cx, cy, j, cz, ba, cA, cB, ai, cC, bb int32
	var J, z, A, cD, bc, cE, cF, w, cG, aj, cH, K, cI, cJ, cK, cL int32
	var ak, cM, aE, cN, cO, cP, cQ, cR, bd, cS, cT, f, al, cU, cV, cW int32
	var cX, cY, cZ, c0, be, c1, c2, am, bf, c3, c4, bg, an, c5, bh, c6 int32
	var aF, aG, aH, c7, bi, c8, c9, bj, da, db, dc, dd, de, df, dg, dh int32
	var bk, di, dj, dk, aI, dl, bl, L, N, O, P, Q, dm, dn, ao, do int32
	var ap, dp, dq, dr, ds, dt, R, du, dv, dw, dx, dy, aq, c, bm, aJ int32
	var S, dz, dA, dB, dC, dD, dE, dF, T, dG, bn, aK, dH, bo, dI, dJ int32
	var bp, dK, dL, ar, B, dM, bq, dN, br, dO, dP, U, dQ, dR, dS, as int32
	var dT, aL, dU, dV, dW, dX, dY, dZ, bs, aM, d0, at, au, av, aw, d1 int32
	var d2, d3, d4, d5, d6, V, d7, d8, d9, ea, eb, ec, aN, ed, bt, ee int32
	var ef, eg, k, l, n, o, p, q, r, eh, ei, ej, ek, el, em, v int32
	var en, eo, ep int32
	var eq, s, er, C, W, es, bu, t int64
	_, _, _ = cl, cm, ee
	x = 0
	bv = m.G1
	if bv == 2 {
		goto i
	}
	d = l0
	s = l1
	e = l2
	g = l3
	aO = x
	X = x
	aP = x
	aQ = x
	aR = x
	G = x
j:
	bJ = m.G1
	if bJ == 2 {
		goto k
	}
	h = x
l:
	bQ = m.G1
	if bQ == 0 {
		goto m
	}
	ax = aO
	H = aR
n:
	bT = m.G1
	if bT == 0 {
		goto o
	}
	Y = ax
	y = aP
	D = aQ
p:
	bV = m.G1
	if bV == 0 {
		goto q
	}
	ay = Y
r:
	bW = m.G1
	aU = 0
	if base.B2i32(bW == aU)|base.B2i32(h == aU) != 0 {
		goto s
	}
	i = ay
t:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	Z = X
v:
	b1 = m.G1
	if b1 == 0 {
		goto w
	}
	aa = Z
x:
	b2 = m.G1
	if b2 == 0 {
		goto y
	}
	ab = aa
z:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(h == 1) != 0 {
		goto A
	}
	I = ab
B:
	b8 = m.G1
	if b8 == 0 {
		goto C
	}
	aX = I
D:
	ca = m.G1
	if ca == 0 {
		goto E
	}
	aY = aX
F:
	cb = m.G1
	if cb == 0 {
		goto G
	}
	aZ = d
H:
	a0 = aZ
	ac = aY
	ad = G
I:
	cd = m.G1
	if cd == 0 {
		goto J
	}
	ae = a0
K:
	cf = m.G1
	if cf == 0 {
		goto L
	}
	af = ae
M:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(h == 2) != 0 {
		goto N
	}
	aA = af
O:
	ck = m.G1
	if ck == 0 {
		goto P
	}
	a3 = aA
	a4 = ac
Q:
	a5 = a3
	aB = a4
R:
	co = m.G1
	if co == 0 {
		goto S
	}
	ag = a5
T:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(h == 3) != 0 {
		goto U
	}
V:
	cs = m.G1
	if cs == 0 {
		goto W
	}
	a7 = ag
	a8 = i
X:
	aC = a7
	ah = a8
	E = aB
	F = ad
Y:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(h == 4) != 0 {
		goto Z
	}
	aD = aC
aa:
	cx = m.G1
	if cx == 0 {
		goto ab
	}
	j = ah
ac:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(h == 5) != 0 {
		goto ad
	}
	ai = aD
ae:
	cC = m.G1
	if cC == 0 {
		goto af
	}
	J = ai
	C = s
	z = E
	A = F
ag:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(h == 6) != 0 {
		goto ah
	}
	w = e
ai:
	cG = m.G1
	if cG == 0 {
		goto aj
	}
	K = g
ak:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(h == 7) != 0 {
		goto al
	}
am:
	cK = m.G1
	if cK == 0 {
		goto an
	}
	ak = J
ao:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(h == 8) != 0 {
		goto ap
	}
	bl = ak
aq:
	L = bl
	W = C
	N = w
	O = K
	P = z
	Q = A
d:
	dm = m.G1
	if dm == 0 {
		goto ar
	}
	ao = L
as:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(h == 9) != 0 {
		goto at
	}
au:
	eb = m.G1
	if eb == 0 {
		goto av
	}
	aN = ao
aw:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(h == 10) != 0 {
		goto ax
	}
b:
	eg = m.G1
	if eg == 0 {
		goto ay
	}
az:
	m.StepsLeft = b
	return
i:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 44
	bz = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+28))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+32))
	bH = *(*int32)(unsafe.Add(a, uint32(u)+36))
	bI = *(*int32)(unsafe.Add(a, uint32(u)+40))
	eq = *(*int64)(unsafe.Add(a, uint32(u)+4))
	d = bA
	s = eq
	e = bB
	g = bC
	aO = bD
	X = bE
	aP = bF
	aQ = bG
	aR = bH
	G = bI
	goto j
a:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = r
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = q
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 44
	m.StepsLeft = b
	return
k:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	h = bP
	goto l
m:
	bR = m.G0
	aS = bR - 16
	m.G0 = aS
	bS = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ax = bS
	H = aS
	goto n
o:
	if ax != 0 {
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+60))
	Y = bU
	y = d + 60
	D = d + 44
	goto p
q:
	if Y != 0 {
		aC = d
		ah = Y
		E = X
		F = G
		goto Y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	er = *(*int64)(unsafe.Add(a, uint32(aT)+8))
	*(*int64)(unsafe.Add(a, uint32(H))) = er
	ay = aT
	goto r
s:
	m.StepsLeft = b - 1
	bX = Fn2215(m, 25361152, H)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		k = d
		t = s
		l = e
		n = g
		o = ay
		p = X
		q = G
		r = 0
		goto a
	}
	i = bX
	goto t
u:
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	Z = b0
	goto v
w:
	if Z != 0 {
		aY = Z
		goto F
	}
	aa = base.B2i32(i == 0)
	goto x
y:
	if aa != 0 {
		aX = aa
		goto D
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	ab = b4
	goto z
A:
	aV = 0
	m.StepsLeft = b - 1
	b6 = Fn2241(m, ab, i, -1, 165, aV, y, aV)
	a = m.M
	b = m.StepsLeft
	aW = 1
	b7 = m.G1
	if b7 == aW {
		k = d
		t = s
		l = e
		n = g
		o = i
		p = ab
		q = G
		r = aW
		goto a
	}
	I = b6
	goto B
C:
	b9 = base.B2i32(I == 1)
	if I == 1 {
		goto aA
	}
	az = I
aB:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = az
	a0 = d
	ac = az
	ad = b9
	goto I
aA:
	az = 11
	goto aB
E:
	*(*int32)(unsafe.Add(a, uint32(D))) = 7
	goto b
G:
	cc = base.B2i32(i == 0)
	if i == 0 {
		goto b
	}
	aZ = cc
	goto H
J:
	ce = *(*int32)(unsafe.Add(a, _consts[25]))
	ae = base.B2i32(ce == 0)
	goto K
L:
	if ae != 0 {
		a5 = ae
		aB = ac
		goto R
	}
	cg = *(*int32)(unsafe.Add(a, _consts[26]))
	af = cg
	goto M
N:
	m.StepsLeft = b - 1
	ci = m.T0[af].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		k = af
		t = s
		l = e
		n = g
		o = i
		p = ac
		q = ad
		r = 2
		goto a
	}
	aA = ci
	goto O
P:
	cl = 28479688
	a1 = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[27])) = a1 - aA
	cm = 28479724
	cn = *(*int32)(unsafe.Add(a, _consts[28]))
	a2 = cn - 1
	*(*int32)(unsafe.Add(a, _consts[28])) = a2
	a3 = a2
	a4 = a1
	goto Q
S:
	cp = *(*int32)(unsafe.Add(a, _consts[29]))
	ag = cp
	goto T
U:
	m.StepsLeft = b - 1
	m.T0[ag].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		k = ag
		t = s
		l = e
		n = g
		o = i
		p = aB
		q = ad
		r = 3
		goto a
	}
	goto V
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a6 != 0 {
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(y)))
	a7 = a6
	a8 = ct
	goto X
Z:
	a9 = 1
	m.StepsLeft = b - 1
	cv = Fn2384(m, ah, a9, s)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == a9 {
		k = aC
		t = s
		l = e
		n = g
		o = ah
		p = E
		q = F
		r = 4
		goto a
	}
	aD = cv
	goto aa
ab:
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	j = cy
	goto ac
ad:
	ba = 1
	m.StepsLeft = b - 1
	cA = Fn2381(m, j, ba)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == ba {
		k = aD
		t = s
		l = e
		n = g
		o = j
		p = E
		q = F
		r = 5
		goto a
	}
	ai = cA
	goto ae
af:
	if ai != 0 {
		L = ai
		W = s
		N = e
		O = g
		P = E
		Q = F
		goto d
	}
	if e != 0 {
		bb = *(*int32)(unsafe.Add(a, uint32(j)+100))
		J = 0
		C = base.I64_extend_i32_s(g)
		z = bb
		A = bb + 40
		goto ag
	}
	L = 0
	W = s
	N = e
	O = g
	P = E
	Q = F
	goto d
ah:
	bc = 0
	m.StepsLeft = b - 1
	cE = Fn2258(m, A, e, C, bc, bc)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		k = J
		t = C
		l = e
		n = g
		o = j
		p = z
		q = A
		r = 6
		goto a
	}
	w = cE
	goto ai
aj:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+80)))
	*(*uint8)(unsafe.Add(a, uint32(z)+58)) = uint8(cH)
	if w == 0 {
		L = J
		W = C
		N = w
		O = aj
		P = z
		Q = A
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+64)) = w
	K = aj
	goto ak
al:
	m.StepsLeft = b - 1
	Fn2262(m, K, w)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		k = J
		t = C
		l = w
		n = K
		o = j
		p = z
		q = A
		r = 7
		goto a
	}
	goto am
an:
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	ak = cL
	goto ao
ap:
	aE = 0
	cN = m.G1
	if cN == 2 {
		goto aC
	}
	f = ak
	al = w
aD:
	cU = m.G1
	if cU == 2 {
		goto aE
	}
	be = aE
aF:
	c1 = m.G1
	if c1 == 0 {
		goto aG
	}
	am = aE
	bf = aE
aH:
	c3 = m.G1
	if c3 == 0 {
		goto aI
	}
	aH = al
aJ:
	c7 = m.G1
	bi = 0
	if base.B2i32(c7 == bi)|base.B2i32(be == bi) != 0 {
		goto aK
	}
aL:
	c9 = m.G1
	if c9 == 0 {
		goto aM
	}
	bj = aH
aN:
	da = m.G1
	if da == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dl = m.G1
	if dl == 1 {
		k = ak
		t = C
		l = w
		n = K
		o = j
		p = z
		q = A
		r = 8
		goto a
	}
	bl = aI
	goto aq
aC:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 8
	cR = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(bd)))
	cT = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	f = cS
	al = cT
	goto aD
aP:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = f
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = aH
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 8
	aI = 0
	goto e
aE:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	be = c0
	goto aF
aG:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+83)))
	am = c2
	bf = base.B2i32(al == 3082)
	goto aH
aI:
	if bf|am&255 == 0 {
		bj = al
		goto aN
	}
	c4 = base.B2i32(am&255 == 0)
	if am&255 == 0 {
		aG = c4
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if bg != 0 {
		aG = bg
		goto g
	}
	an = 0
	*(*int32)(unsafe.Add(a, uint32(f)+320)) = an
	*(*uint8)(unsafe.Add(a, uint32(f)+83)) = uint8(an)
	c5 = *(*int32)(unsafe.Add(a, uint32(f)+328))
	bh = c5 - 1
	*(*int32)(unsafe.Add(a, uint32(f)+328)) = bh
	if bh == an {
		goto aQ
	}
	aF = an
aR:
	*(*uint16)(unsafe.Add(a, uint32(f)+332)) = uint16(aF)
	aG = aF
g:
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = 7
	aH = aG
	goto aJ
aQ:
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+334)))
	aF = c6
	goto aR
aK:
	m.StepsLeft = b - 1
	Fn2262(m, f, 7)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aP
	}
	goto aL
aM:
	aI = 7
	goto e
aO:
	db = *(*int32)(unsafe.Add(a, uint32(f)+72))
	aI = bj & db
	goto e
ar:
	*(*int32)(unsafe.Add(a, uint32(D))) = L
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	ao = dn
	goto as
at:
	ap = 0
	dp = m.G1
	if dp == 2 {
		goto aS
	}
	aq = D
	c = ao
	bm = ap
	aJ = ap
	S = ap
aT:
	dz = m.G1
	if dz == 2 {
		goto aU
	}
	T = ap
aV:
	dG = m.G1
	if dG == 0 {
		goto aW
	}
	aK = bm
aX:
	dH = m.G1
	bo = 0
	if base.B2i32(dH == bo)|base.B2i32(T == bo) != 0 {
		goto aY
	}
	bp = aK
aZ:
	dK = m.G1
	if dK == 0 {
		goto a0
	}
	ar = bp
	B = aJ
a1:
	dM = m.G1
	if ar != 0 {
		goto a2
	}
	bq = 1
a3:
	if bq != 0 {
		goto a4
	}
a5:
	dP = m.G1
	if dP != 0 {
		goto a6
	}
	U = 0
a7:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(T == 2) != 0 {
		goto a8
	}
	as = S
a9:
	dT = m.G1
	if dT == 0 {
		goto ba
	}
bb:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(T == 3) != 0 {
		goto bc
	}
	bs = U
bd:
	aM = bs
h:
	d0 = m.G1
	if d0 == 0 {
		goto be
	}
f:
	ea = m.G1
	if ea == 1 {
		k = ao
		t = W
		l = N
		n = O
		o = j
		p = P
		q = Q
		r = 9
		goto a
	}
	goto au
aS:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 20
	dt = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(R)))
	dv = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(R)+12))
	dx = *(*int32)(unsafe.Add(a, uint32(R)+16))
	dy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aq = du
	c = dy
	bm = dv
	aJ = dw
	S = dx
	goto aT
c:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = aw
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aq
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = av
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 20
	goto f
aU:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	T = dF
	goto aV
aW:
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bn != 0 {
		goto f
	}
	aK = bn
	goto aX
aY:
	m.StepsLeft = b - 1
	dI = Fn2242(m, c)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		at = aK
		au = aJ
		av = S
		aw = 0
		goto c
	}
	bp = dI
	goto aZ
a0:
	if c != 0 {
		dL = *(*int32)(unsafe.Add(a, uint32(c)))
		es = *(*int64)(unsafe.Add(a, uint32(c)+136))
		ar = base.B2i32(es <= 0)
		B = dL
		goto a1
	}
	aM = 0
	goto h
a2:
	bq = dM
	goto a3
a4:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(T == 1) != 0 {
		goto bf
	}
bg:
	goto a5
bf:
	m.StepsLeft = b - 1
	Fn2251(m, B, c)
	a = m.M
	b = m.StepsLeft
	br = 1
	dO = m.G1
	if dO == br {
		at = ar
		au = B
		av = S
		aw = br
		goto c
	}
	goto bg
a6:
	U = ar
	goto a7
a8:
	m.StepsLeft = b - 1
	dR = Fn2252(m, c)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		at = U
		au = B
		av = S
		aw = 2
		goto c
	}
	as = dR
	goto a9
ba:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aL
	dU = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+151)) = uint8(dU)
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bu
	dV = 65282
	*(*uint16)(unsafe.Add(a, uint32(c)+148)) = uint16(dV)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = -4294967295
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bu
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aL
	if as == aL {
		goto bh
	}
bi:
	goto bb
bh:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(B)+83)))
	if dW == 0 {
		aM = U
		goto h
	}
	goto bi
bc:
	m.StepsLeft = b - 1
	dY = Fn2253(m, B, as)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		at = U
		au = B
		av = as
		aw = 3
		goto c
	}
	bs = dY
	goto bd
be:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aM
	goto f
av:
	ec = *(*int32)(unsafe.Add(a, uint32(y)))
	aN = ec
	goto aw
ax:
	bt = 1
	m.StepsLeft = b - 1
	ee = Fn2381(m, aN, bt)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == bt {
		k = aN
		t = W
		l = N
		n = O
		o = j
		p = P
		q = Q
		r = 10
		goto a
	}
	goto b
ay:
	m.G0 = H + 16
	goto az
}
func Fn3751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, cC, cD, cE, cF, cG, c, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, k, e, h, av, aw int32
	var a9, p, q, r, s, t, u, v, w, x, y, z, A, ba, B, c1 int32
	var c2, c3, c4, c5, c6, c7, R, c8, c9, bb, da, S, ax, db, T, dc int32
	var bc, dd, de, U, df, ay, bd, g, i, be, bf, bg, bh, bi, G, bj int32
	var V, az, W, l, n, C, D, E, aA, aB, dg, bk, dh, X, aC, di int32
	var aD, dj, aE, j, dk, bl, dl, bm, bn, aF, aG, aH, Y, H, o, aI int32
	var F, I, dm, dn, do, J, K, dp, bo, dq, dr, ds, aJ, bp, bq, Z int32
	var dt, br, bs, bt, aK, aa, ab, ac, du, bu, bv, bw, bx, by, bz, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ int32
	var bR, dv, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var dw, aL, ad, ae, aM, af, ag, ah, ai, aj, ak, al, am, an, ao, dx int32
	var dy, ap, aq, dz, b6, dA, dB, b7, b8, b9, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ck, dC, dD, cl, aN, cm, cn, dE, dF, dG, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, dH, dI, dJ int32
	var dK, dL, dM, d, dN, dO, dP int32
	var co, dQ, dR, a3, a4, cp, cq, L, N, O, P, cr, cs, a5, a6, ar int64
	var as, ct, cu, dS, cv, cw, cx, cy, cz, at, Q, au, dT, cA, cB, a7 int64
	var a8 int64
	f = 0
	co = 0
	cC = m.G1
	if cC == 2 {
		goto e
	}
	k = l0
	e = l1
	h = l2
	av = l3
	aw = l4
	a9 = f
	p = f
	a3 = co
	q = f
	r = f
	s = f
	t = f
	u = f
	a4 = co
	v = f
	w = f
	x = f
	y = f
	z = f
	A = f
	ba = f
	B = f
f:
	c1 = m.G1
	if c1 == 2 {
		goto g
	}
	R = f
h:
	c8 = m.G1
	if c8 == 0 {
		goto i
	}
	S = a9
	ax = ba
j:
	db = m.G1
	if db == 0 {
		goto k
	}
	T = S
	L = a3
	N = a4
l:
	dc = m.G1
	if dc == 0 {
		goto m
	}
	U = T
n:
	df = m.G1
	if df == 0 {
		goto o
	}
	g = q
	i = s
	be = u
	bf = v
	bg = w
	bh = x
	bi = y
	G = A
p:
	bj = U
	V = p
	O = L
	az = r
	W = t
	l = be
	P = N
	n = bf
	C = bg
	D = bh
	E = bi
	aA = z
	aB = B
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = m.G1
	if dg == 0 {
		goto r
	}
	Y = bj
	H = V
	ar = O
	o = az
	aI = W
	as = P
	F = aA
	I = aB
s:
	dm = m.G1
	if dm == 0 {
		goto t
	}
	J = Y
	K = aI
u:
	dp = m.G1
	bo = 0
	if base.B2i32(dp == bo)|base.B2i32(R == bo) != 0 {
		goto v
	}
w:
	dr = m.G1
	if dr == 0 {
		goto x
	}
	br = J
	bs = H
	bt = o
y:
	aK = br
	aa = bs
	ab = bt
	ac = K
b:
	du = m.G1
	if du == 0 {
		goto z
	}
	bB = aK
	bC = l
	bD = n
	bE = C
	bF = D
	bG = E
A:
	bH = bB
	bI = aa
	ct = ar
	bJ = ab
	bK = ac
	bL = bC
	cu = as
	bM = bD
	bN = bE
	bO = bF
	bP = bG
	bQ = F
	bR = I
B:
	dv = m.G1
	if dv == 0 {
		goto C
	}
	cv = cu
D:
	bS = bH
	bT = bI
	cw = ct
	bU = g
	bV = bJ
	bW = i
	bX = bK
	bY = bL
	cx = cv
	bZ = bM
	b0 = bN
	b1 = bO
	b2 = bP
	b3 = bQ
	b4 = G
	b5 = bR
E:
	dw = m.G1
	if dw == 0 {
		goto F
	}
	cz = cw
G:
	aL = bS
	ad = bT
	at = cz
	ae = bU
	aM = bV
	af = bW
	ag = bX
	ah = bY
	Q = cx
	ai = bZ
	aj = b0
	ak = b1
	al = b2
	am = b3
	an = b4
	ao = b5
c:
	dx = m.G1
	if dx == 0 {
		goto H
	}
	ap = aL
	au = at
	aq = aM
I:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(R == 1) != 0 {
		goto J
	}
K:
	dB = m.G1
	if dB == 0 {
		goto L
	}
M:
	b7 = ap
	b8 = ad
	cA = au
	b9 = ae
	ca = aq
	cb = af
	cc = ag
	cd = ah
	cB = Q
	ce = ai
	cf = aj
	cg = ak
	ch = al
	ci = am
	cj = an
	ck = ao
N:
	dC = m.G1
	dD = m.G1
	if dD != 0 {
		goto O
	}
	cl = *(*int32)(unsafe.Add(a, uint32(e)+40))
	aN = cl
	cm = base.B2i32(cl == 0)
P:
	if cm != 0 {
		goto Q
	}
	cn = 1
R:
	if cn != 0 {
		goto S
	}
T:
	dG = m.G1
	if dG == 0 {
		goto U
	}
V:
	m.StepsLeft = b
	return
e:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 96
	cG = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = *(*int32)(unsafe.Add(a, uint32(c)))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dQ = *(*int64)(unsafe.Add(a, uint32(c)+28))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cP = *(*int32)(unsafe.Add(a, uint32(c)+44))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	dR = *(*int64)(unsafe.Add(a, uint32(c)+56))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+64))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+88))
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = cH
	e = c0
	h = cI
	av = cJ
	aw = cK
	a9 = cL
	p = cM
	a3 = dQ
	q = cN
	r = cO
	s = cP
	t = cR
	u = cQ
	a4 = dR
	v = cS
	w = cT
	x = cU
	y = cV
	z = cW
	A = cX
	ba = cY
	B = cZ
	goto f
a:
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = a2
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 4
	dM = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aP
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = a7
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aT
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = a8
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aW
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aX
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = a0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = a1
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 96
	m.StepsLeft = b
	return
g:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	R = c7
	goto h
i:
	c9 = m.G0
	bb = c9 - 16
	m.G0 = bb
	da = *(*int32)(unsafe.Add(a, uint32(h)+12))
	S = base.B2i32(da <= 0)
	ax = bb
	goto j
k:
	if S != 0 {
		b7 = S
		b8 = p
		cA = a3
		b9 = q
		ca = r
		cb = s
		cc = t
		cd = u
		cB = a4
		ce = v
		cf = w
		cg = x
		ch = y
		ci = z
		cj = A
		ck = B
		goto N
	}
	cp = *(*int64)(unsafe.Add(a, uint32(e)+8))
	cq = *(*int64)(unsafe.Add(a, uint32(h)))
	T = base.B2i32(cp < cq)
	L = cp
	N = cq
	goto l
m:
	if T != 0 {
		aL = T
		ad = p
		at = L
		ae = q
		aM = r
		af = s
		ag = t
		ah = u
		Q = N
		ai = v
		aj = w
		ak = x
		al = y
		am = z
		an = A
		ao = B
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dd = base.B2i32(bc <= 0)
	if bc <= 0 {
		aL = dd
		ad = p
		at = L
		ae = q
		aM = r
		af = s
		ag = t
		ah = u
		Q = N
		ai = v
		aj = w
		ak = x
		al = y
		am = z
		an = A
		ao = B
		goto c
	}
	de = *(*int32)(unsafe.Add(a, uint32(k)+44))
	U = de
	goto n
o:
	if U != 0 {
		bS = U
		bT = p
		cw = L
		bU = q
		bV = r
		bW = s
		bX = t
		bY = u
		cx = N
		bZ = v
		b0 = w
		b1 = x
		b2 = y
		b3 = z
		b4 = A
		b5 = B
		goto E
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bd = 0
	g = ay
	i = e + 28
	be = ay
	bf = 1
	bg = 4
	bh = bd
	bi = bd
	G = ay * 12
	goto p
r:
	bk = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dh = base.B2i32(bk == 0)
	if bk == 0 {
		bH = dh
		bI = V
		ct = O
		bJ = az
		bK = W
		bL = l
		cu = P
		bM = n
		bN = C
		bO = D
		bP = E
		bQ = aA
		bR = aB
		goto B
	}
	X = g * E
	aC = g + X
	di = base.B2i32(g <= 0)
	if g <= 0 {
		aF = X
		aG = V
		a5 = O
		aH = W
		a6 = P
		goto d
	}
	if n < l {
		goto W
	}
	aD = n
X:
	dj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aE = X
	j = D + dj
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if dk == 0 {
		goto Z
	}
	bm = j + 12
	bn = aE + 1
	if bn < aC {
		aE = bn
		j = bm
		goto Y
	}
	aF = aD
	aG = bm
	a5 = O
	aH = aD
	a6 = P
d:
	Y = base.B2i32(aF != aC)
	H = aG
	ar = a5
	o = X
	aI = aH
	as = a6
	F = aC
	I = di
	goto s
W:
	aD = l
	goto X
Z:
	bl = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dl
	cr = *(*int64)(unsafe.Add(a, uint32(i)))
	cs = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(i))) = cs
	*(*int64)(unsafe.Add(a, uint32(j))) = cr
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bl
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	aF = aE
	aG = j
	a5 = cr
	aH = bl
	a6 = cs
	goto d
t:
	if Y != 0 {
		aK = Y
		aa = H
		ab = o
		ac = aI
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(e)))
	do = *(*int32)(unsafe.Add(a, uint32(e)+20))
	J = do + o*12
	K = dn
	goto u
v:
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32, int32, int32, int32))(m, k, i, g, J)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		aO = J
		aP = H
		a7 = ar
		aQ = g
		aR = o
		aS = i
		aT = K
		aU = l
		a8 = as
		aV = n
		aW = C
		aX = D
		aY = E
		aZ = F
		a0 = G
		a1 = I
		a2 = 0
		goto a
	}
	goto w
x:
	if I != 0 {
		aK = J
		aa = H
		ab = o
		ac = K
		goto b
	}
	ds = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aJ = C + ds
	bp = o
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	bq = aJ + 12
	Z = bp + 1
	dt = base.B2i32(Z < F)
	if Z < F {
		aJ = bq
		bp = Z
		goto aa
	}
	br = dt
	bs = bq
	bt = Z
	goto y
z:
	bu = C + G
	bv = D + G
	bw = g + n
	bx = g + l
	by = E + 1
	bz = *(*int32)(unsafe.Add(a, uint32(k)+44))
	bA = base.B2i32(bz == 0)
	if bz == 0 {
		bj = bA
		V = aa
		O = ar
		az = ab
		W = ac
		l = bx
		P = as
		n = bw
		C = bu
		D = bv
		E = by
		aA = F
		aB = I
		goto q
	}
	bB = bA
	bC = bx
	bD = bw
	bE = bu
	bF = bv
	bG = by
	goto A
C:
	dS = *(*int64)(unsafe.Add(a, uint32(h)))
	cv = dS
	goto D
F:
	cy = 0
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cy
	cz = cy
	goto G
H:
	dy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ap = e + 28
	au = Q - at
	aq = dy
	goto I
J:
	m.StepsLeft = b - 1
	m.T0[aq].(func(*base.Module, int32, int64, int32, int32))(m, k, au, h, ap)
	a = m.M
	b = m.StepsLeft
	b6 = 1
	dA = m.G1
	if dA == b6 {
		aO = ap
		aP = ad
		a7 = au
		aQ = ae
		aR = aq
		aS = af
		aT = ag
		aU = ah
		a8 = Q
		aV = ai
		aW = aj
		aX = ak
		aY = al
		aZ = am
		a0 = an
		a1 = ao
		a2 = b6
		goto a
	}
	goto K
L:
	dT = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = dT
	goto M
O:
	aN = b8
	cm = e
	goto P
Q:
	cn = dC
	goto R
S:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(R == 2) != 0 {
		goto ab
	}
ac:
	goto T
ab:
	m.StepsLeft = b - 1
	Fn3782(m, k, aN, h, av, aw)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		aO = b7
		aP = aN
		a7 = cA
		aQ = b9
		aR = ca
		aS = cb
		aT = cc
		aU = cd
		a8 = cB
		aV = ce
		aW = cf
		aX = cg
		aY = ch
		aZ = ci
		a0 = cj
		a1 = ck
		a2 = 2
		goto a
	}
	goto ac
U:
	m.G0 = ax + 16
	goto V
}
func Fn3782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bH, bI, bJ, bK, bL, c, bM, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var w, g, o, h, J, a2, as, at, a3, bV, bW, bX, bY, bZ, b0, b1 int32
	var x, b2, b3, K, a4, L, i, b4, p, N, O, b5, a5, a6, j, e int32
	var a7, P, au, a8, b6, b7, a9, b8, b9, y, q, ca, ba, cb, bb, cc int32
	var cd, Q, ce, bc, av, cf, cg, bd, ch, r, ci, cj, ck, be, R, S int32
	var cl, bf, bg, cm, bh, aw, ax, cn, T, U, V, W, X, co, cp, bi int32
	var bj, cq, ay, bk, bl, cr, bm, bn, bo, bp, Y, az, cs, ct, aA, cu int32
	var cv, aB, cw, Z, f, aC, s, cx, cy, cz, cA, z, A, cB, bq, cC int32
	var cD, cE, aa, cF, br, bs, cG, cH, aD, cI, cJ, cK, B, cL, bt, bu int32
	var ab, bv, cM, aE, cN, bw, bx, aF, cO, aG, aH, cP, cQ, by, bz, bA int32
	var cR, cS, ac, ad, ae, af, ag, ah, cT, cU, cV, cW, cX, cY, d, cZ int32
	var c0, c1 int32
	var ai, c2, c3, c4, c5, C, D, E, aj, bB, ak, bC, k, t, u, aI int64
	var aJ, aK, aL, aM, aN, al, am, an, aO, aP, aQ, aR, c6, c7, bD, bE int64
	var l, F, v, G, aS, H, I, c8, bF, aT, aU, aV, bG, aW, aX, aY int64
	var aZ, a0, a1, ao, ap, aq, ar int64
	n = 0
	ai = 0
	bH = m.G1
	if bH == 2 {
		goto f
	}
	w = l0
	g = l1
	o = l2
	h = l3
	J = l4
	a2 = n
	as = n
	C = ai
	at = n
	a3 = n
	D = ai
	E = ai
	aj = ai
g:
	bV = m.G1
	if bV == 2 {
		goto h
	}
	x = n
i:
	b2 = m.G1
	if b2 == 0 {
		goto j
	}
	L = a2
	i = a3
k:
	b4 = m.G1
	if b4 == 0 {
		goto l
	}
	j = J
	e = L
	a7 = n
	P = as
	au = at
	a8 = n
m:
	b6 = m.G1
	if b6 == 0 {
		goto n
	}
	y = P
	k = C
	q = au
	t = D
	u = E
o:
	ca = m.G1
	if y != 0 {
		goto p
	}
	ba = 1
q:
	if ba != 0 {
		goto r
	}
	av = y
s:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(x == 1) != 0 {
		goto t
	}
	r = av
u:
	ci = m.G1
	if ci == 0 {
		goto v
	}
	be = q
w:
	R = r
	aI = k
	S = be
	aJ = t
	aK = u
x:
	cl = m.G1
	if cl == 0 {
		goto y
	}
	aw = R
	aL = aI
	ax = S
	aM = aJ
	aN = aK
c:
	cn = m.G1
	if cn == 0 {
		goto z
	}
A:
	T = h
	U = j
	V = e
	W = aw
	al = aL
	X = ax
	am = aM
	an = aN
b:
	co = m.G1
	if co == 0 {
		goto B
	}
	ay = T
	bk = U
	bl = V
C:
	cr = m.G1
	if ay != 0 {
		goto D
	}
	bm = 1
E:
	if bm != 0 {
		goto F
	}
G:
	cS = m.G1
	if cS == 0 {
		goto H
	}
I:
	m.StepsLeft = b
	return
f:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 68
	bL = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	c2 = *(*int64)(unsafe.Add(a, uint32(c)+28))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+40))
	c3 = *(*int64)(unsafe.Add(a, uint32(c)+44))
	c4 = *(*int64)(unsafe.Add(a, uint32(c)+52))
	c5 = *(*int64)(unsafe.Add(a, uint32(c)+60))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	w = bM
	g = bU
	o = bN
	h = bO
	J = bP
	a2 = bQ
	as = bR
	C = c2
	at = bS
	a3 = bT
	D = c3
	E = c4
	aj = c5
	goto g
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = ah
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = ao
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = ap
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = aq
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = ar
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 68
	m.StepsLeft = b
	return
h:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	x = b1
	goto i
j:
	b3 = m.G0
	K = b3 - 16
	m.G0 = K
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a4
	*(*int64)(unsafe.Add(a, uint32(K))) = 0
	L = base.B2i32(h == a4)
	i = K
	goto k
l:
	if L != 0 {
		T = h
		U = J
		V = L
		W = as
		al = C
		X = at
		am = D
		an = E
		goto b
	}
	p = J - 1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(N)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = O
	b5 = base.B2i32(p == 0)
	if p == 0 {
		T = h
		U = p
		V = N
		W = b5
		al = C
		X = O
		am = D
		an = E
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+28))
	a6 = p + O
	j = p
	e = N
	a7 = base.B2i32(uint32(a5) < uint32(a6))
	P = a5
	au = O
	a8 = a6
	goto m
n:
	if a7 == 0 {
		goto J
	}
	if P != 0 {
		goto K
	}
	a9 = 64
L:
	bB = base.I64_extend_i32_u(a8)
	ak = base.I64_extend_i32_s(a9)
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = ak << 1
	if uint64(ak) < uint64(bB) {
		ak = bC
		goto M
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	b9 = *(*int32)(unsafe.Add(a, _consts[41]))
	y = b9
	k = ak
	q = b8
	t = bC
	u = bB
	goto o
J:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	R = b7
	aI = C
	S = au
	aJ = D
	aK = E
	goto x
K:
	a9 = P
	goto L
p:
	ba = ca
	goto q
r:
	cb = m.G1
	bb = 0
	if base.B2i32(cb == bb)|base.B2i32(x == bb) != 0 {
		goto N
	}
	Q = y
O:
	ce = m.G1
	if Q != 0 {
		goto P
	}
	bc = 1
Q:
	if bc == 0 {
		aw = Q
		aL = k
		ax = q
		aM = t
		aN = u
		goto c
	}
	av = Q
	goto s
N:
	m.StepsLeft = b - 1
	cc = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		ac = h
		ad = j
		ae = e
		af = y
		ao = k
		ag = q
		ap = t
		aq = u
		ar = aj
		ah = 0
		goto a
	}
	Q = cc
	goto O
P:
	bc = ce
	goto Q
t:
	m.StepsLeft = b - 1
	cg = Fn2197(m, q, k)
	a = m.M
	b = m.StepsLeft
	bd = 1
	ch = m.G1
	if ch == bd {
		ac = h
		ad = j
		ae = e
		af = av
		ao = k
		ag = q
		ap = t
		aq = u
		ar = aj
		ah = bd
		goto a
	}
	r = cg
	goto u
v:
	cj = base.B2i32(r == 0)
	if r == 0 {
		aw = r
		aL = k
		ax = cj
		aM = t
		aN = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = r
	*(*uint32)(unsafe.Add(a, uint32(e)+28)) = uint32(k)
	ck = *(*int32)(unsafe.Add(a, uint32(e)+24))
	be = ck
	goto w
y:
	if j != 0 {
		goto R
	}
	bg = S
S:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bh = j + cm
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bh
	T = bh
	U = j
	V = e
	W = R
	al = aI
	X = bg
	am = aJ
	an = aK
	goto b
R:
	bf = R + S
	base.MemoryCopy(m, bf, h+1, j)
	bg = bf
	goto S
z:
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = 7
	goto A
B:
	cp = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bj = i + 12
	m.StepsLeft = b - 1
	cq = Fn3727(m, cp, bi, bj, i)
	a = m.M
	b = m.StepsLeft
	ay = cq
	bk = bi
	bl = bj
	goto C
D:
	bm = cr
	goto E
F:
	bn = ay
	bo = bk
	bp = bl
	Y = W
	aO = al
	az = X
	aP = am
	aQ = an
	aR = aj
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = m.G1
	if cs == 0 {
		goto U
	}
	aA = bn
V:
	cu = m.G1
	if cu == 0 {
		goto W
	}
	Z = aA
	f = bo
	aC = bp
	l = aO
	s = az
	F = aP
	v = aQ
	G = aR
X:
	cx = m.G1
	if cx == 0 {
		goto Y
	}
	z = aC
	A = Y
Z:
	cB = m.G1
	if A != 0 {
		goto aa
	}
	bq = 1
ab:
	if bq != 0 {
		goto ac
	}
	bs = A
ad:
	cG = m.G1
	if cG == 0 {
		goto ae
	}
	aD = bs
	H = l
	I = G
af:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(x == 3) != 0 {
		goto ag
	}
	B = z
ah:
	cL = m.G1
	if cL == 0 {
		goto ai
	}
	bu = aD
	bF = H
aj:
	ab = B
	bv = bu
	aT = bF
	aU = I
ak:
	cM = m.G1
	if cM == 0 {
		goto al
	}
	aF = bv
	aW = aT
	aX = aU
d:
	cO = m.G1
	if cO == 0 {
		goto am
	}
an:
	aG = aF
	aY = aW
	aH = s
	aZ = F
	a0 = v
	a1 = aX
e:
	cP = m.G1
	if cP == 0 {
		goto ao
	}
ap:
	goto G
U:
	ct = *(*int32)(unsafe.Add(a, uint32(w)+44))
	aA = ct
	goto V
W:
	if aA != 0 {
		aG = Y
		aY = aO
		aH = az
		aZ = aP
		a0 = aQ
		a1 = aR
		goto e
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(o)))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c7 = *(*int64)(unsafe.Add(a, uint32(i)))
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	bD = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	bE = *(*int64)(unsafe.Add(a, uint32(aB)))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = cw
	f = aB
	aC = base.B2i32(bD == bE)
	l = bD
	s = cv
	F = c6
	v = c7
	G = bE
	goto X
Y:
	if aC != 0 {
		cz = *(*int32)(unsafe.Add(a, _consts[41]))
		cA = *(*int32)(unsafe.Add(a, uint32(f)+16))
		z = cA
		A = cz
		goto Z
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ab = cy
	bv = Y
	aT = l
	aU = G
	goto ak
aa:
	bq = cB
	goto ab
ac:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(x == 2) != 0 {
		goto aq
	}
	aa = A
ar:
	cF = m.G1
	if aa != 0 {
		goto as
	}
	br = 1
at:
	if br == 0 {
		aF = aa
		aW = l
		aX = G
		goto d
	}
	bs = aa
	goto ad
aq:
	m.StepsLeft = b - 1
	cD = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		ac = Z
		ad = f
		ae = z
		af = A
		ao = l
		ag = s
		ap = F
		aq = v
		ar = G
		ah = 2
		goto a
	}
	aa = cD
	goto ar
as:
	br = cF
	goto at
ae:
	cH = base.B2i32(l == 0)
	if l == 0 {
		goto au
	}
	aS = l << 1
av:
	aD = cH
	H = aS
	I = aS * 24
	goto af
au:
	aS = 64
	goto av
ag:
	m.StepsLeft = b - 1
	cJ = Fn2197(m, z, I)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		ac = Z
		ad = f
		ae = z
		af = aD
		ao = H
		ag = s
		ap = F
		aq = v
		ar = I
		ah = 3
		goto a
	}
	B = cJ
	goto ah
ai:
	bt = base.B2i32(B == 0)
	if B == 0 {
		aF = bt
		aW = H
		aX = I
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(f))) = H
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	c8 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bu = bt
	bF = c8
	goto aj
al:
	aE = 24
	*(*int64)(unsafe.Add(a, uint32(ab+base.I32_wrap_i64(aT)*aE))) = F
	cN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bw = ab + cN*aE
	*(*int64)(unsafe.Add(a, uint32(bw)+8)) = v
	aV = *(*int64)(unsafe.Add(a, uint32(f)+8))
	bG = aV + 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bG
	bx = ab + base.I32_wrap_i64(aV)*aE
	*(*int32)(unsafe.Add(a, uint32(bx)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(bx)+16)) = s
	aG = bw
	aY = aV
	aH = s
	aZ = bG
	a0 = v
	a1 = aU
	goto e
am:
	*(*int32)(unsafe.Add(a, uint32(w)+44)) = 7
	goto an
ao:
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	by = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bz = i + 12
	m.StepsLeft = b - 1
	bA = Fn3727(m, cQ, by, bz, i)
	a = m.M
	b = m.StepsLeft
	cR = base.B2i32(bA == 0)
	if bA == 0 {
		bn = cR
		bo = by
		bp = bz
		Y = aG
		aO = aY
		az = aH
		aP = aZ
		aQ = a0
		aR = a1
		goto T
	}
	goto ap
H:
	m.G0 = i + 16
	goto I
}
func Fn4409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, bO, bP, bQ, bR, bS, s, bT, bU, bV, bW, bX, bY, o, x, d int32
	var aV, aW, aX, bZ, b0, b1, b2, b3, b4, b5, e, b6, b7, ao, aY, c int32
	var ap, b8, F, b9, aq, aZ, ar, as, at, ca, a0, a1, cb, cc, cd, ce int32
	var cf, au, cg, ch, ci, G, av, aw, cj, ck, cl, cm, cn, co, cp, ax int32
	var cq, a2, cr, cs, ay, ct, a3, cu, cv, a4, a5, cw, cx, cy, cz, cA int32
	var cB, az, cC, cD, cE, cF, cG, a6, t, a7, cH, H, y, u, cI, cJ int32
	var a8, cK, I, cL, cM, aA, a9, aB, ba, cN, bb, bc, bd, be, f, p int32
	var q, cO, J, cP, K, cQ, L, cR, cS, cT, cU, cV, cW, N, cX, cY int32
	var cZ, c0, O, aC, aD, aE, c1, c2, c3, c4, c5, c6, c7, c8, bf, bg int32
	var c9, da, bh, db, dc, dd, de, df, dg, dh, P, di, dj, dk, bi, dl int32
	var Q, dm, dn, do, R, dp, dq, S, bj, bk, bl, bm, v, dr, T, ds int32
	var dt, du, dv, dw, dx, U, dy, dz, dA, dB, V, aF, aG, aH, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, bn, bo, dK, dL, bp, dM, dN, dO, dP, dQ int32
	var dR, dS, W, dT, dU, dV, bq, dW, X, dX, dY, dZ, r, d0, d1, br int32
	var d2, Y, Z, d3, z, d4, aa, A, d5, d6, d7, d8, d9, ea, ab, eb int32
	var ec, ed, ee, ac, aI, aJ, aK, ef, eg, eh, ei, ej, ek, el, em, bs int32
	var bt, en, eo, bu, ep, eq, er, es, et, eu, ev, ad, ew, ex, ey, bv int32
	var ez, ae, eA, eB, eC, aL, eD, bw, bx, by, bz, af, B, ag, eE, aM int32
	var ah, bA, C, ai, eF, eG, D, eH, aN, eI, eJ, eK, eL, eM, bB, eN int32
	var eO, n, bC, eP, eQ, eR, eS, eT, eU, eV, bD, eW, aj, bE, eX, eY int32
	var aO, aP, eZ, bF, e0, e1, bG, ak, e2, e3, e4, e5, e6, e7, e8, bH int32
	var e9, fa, fb, al, fc, am, fd, fe, ff, fg, bI, aQ, aR, aS, aT, fh int32
	var fi, an, fj, fk, fl, bJ, bK, bL, bM, bN, fm, fn, aU, fo, fp, fq int32
	var g, h, i, j, k, l, fr, fs, ft, fu, fv, fw, w, fx, fy, fz int32
	E = 0
	bO = m.G1
	if bO == 2 {
		goto k
	}
	o = l0
	x = l1
	d = l2
	aV = E
	aW = E
	aX = E
l:
	bZ = m.G1
	if bZ == 2 {
		goto m
	}
	e = E
n:
	b6 = m.G1
	if b6 == 0 {
		goto o
	}
	c = aV
	ap = aW
p:
	b8 = m.G1
	if b8|ap == 0 {
		goto q
	}
	ar = x
	as = ap
	at = aX
r:
	ca = m.G1
	a0 = 0
	if base.B2i32(ca == a0)|base.B2i32(e == a0) != 0 {
		goto s
	}
t:
	cG = m.G1
	if cG == 0 {
		goto u
	}
	a6 = ar
	t = as
	a7 = at
v:
	cH = m.G1
	if cH == 0 {
		goto w
	}
	H = o
	y = a6
	u = a7
x:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	I = H
z:
	cL = m.G1
	if cL == 0 {
		goto A
	}
	bb = I
	bc = y
	bd = t
B:
	be = bb
	f = bc
	p = bd
	q = u
C:
	cO = m.G1
	if cO != 0 {
		goto D
	}
	J = base.B2i32(p == 2)
E:
	cP = m.G1
	if cP == 0 {
		goto F
	}
	K = J
G:
	cQ = m.G1
	if cQ == 0 {
		goto H
	}
	L = K
I:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(e == 2) != 0 {
		goto J
	}
	Q = L
K:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(e == 3) != 0 {
		goto L
	}
	R = Q
M:
	dp = m.G1
	if dp == 0 {
		goto N
	}
	bk = R
	bl = p
O:
	bm = bk
	v = bl
P:
	dr = m.G1
	if dr == 0 {
		goto Q
	}
	T = bm
R:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(e == 4) != 0 {
		goto S
	}
	X = T
T:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
	r = v
V:
	d0 = m.G1
	if d0 == 0 {
		goto W
	}
	Y = X
	Z = r
c:
	d3 = m.G1
	if d3 == 0 {
		goto X
	}
	aa = Y
	A = Z
Y:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
	ae = aa
aa:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
	aL = A
ac:
	eD = m.G1
	if eD == 0 {
		goto ad
	}
	by = ae
	bz = d
ae:
	af = by
	B = bz
	ag = aL
d:
	eE = m.G1
	if eE == 0 {
		goto af
	}
	aM = af
	ah = f
	bA = B
	C = ag
	ai = q
ag:
	eF = m.G1
	if eF == 0 {
		goto ah
	}
	D = bA
ai:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(e == 8) != 0 {
		goto aj
	}
	am = aM
ak:
	fd = m.G1
	if fd == 0 {
		goto al
	}
am:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(e == 9) != 0 {
		goto an
	}
ao:
	fg = m.G1
	if fg == 0 {
		goto ap
	}
	bI = am
	aQ = ah
	aR = D
	aS = C
	aT = ai
aq:
	fh = m.G1
	if fh == 0 {
		goto ar
	}
	an = bI
as:
	fj = m.G1
	if base.B2i32(fj == 0)|base.B2i32(e == 10) != 0 {
		goto at
	}
au:
	fl = m.G1
	if fl == 0 {
		goto av
	}
	bJ = an
	bK = aQ
	bL = aR
	bM = aS
	bN = aT
aw:
	fm = m.G1
	if fm == 0 {
		goto ax
	}
	aU = bJ
ay:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(e == 11) != 0 {
		goto az
	}
aA:
	fq = m.G1
	if fq == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 24
	bS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(s)))
	bU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o = bT
	x = bY
	d = bU
	aV = bV
	aW = bW
	aX = bX
	goto l
a:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = l
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 4
	fw = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 24
	m.StepsLeft = b
	return 0
m:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	e = b5
	goto n
o:
	b7 = m.G0
	ao = b7 - 32
	m.G0 = ao
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = aY
	c = ao
	ap = base.B2i32(o <= aY)
	goto p
q:
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	b9 = base.B2i32(o == 1)
	if o == 1 {
		a6 = x
		t = F
		a7 = b9
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, uint32(x+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aq
	aZ = base.B2i32(o == 2)
	if o == 2 {
		be = o
		f = aq
		p = F
		q = aZ
		goto C
	}
	ar = aq
	as = F
	at = aZ
	goto r
s:
	a1 = 2
	cb = m.G1
	if cb == a1 {
		goto aC
	}
	G = o
	av = 1
	aw = a1
aD:
	cj = m.G1
	if cj == 2 {
		goto aE
	}
	ax = 0
aF:
	cq = m.G1
	a2 = 0
	if base.B2i32(cq == a2)|base.B2i32(ax == a2) != 0 {
		goto aG
	}
	ay = G
aH:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(ax == 1) != 0 {
		goto aI
	}
aJ:
	cv = m.G1
	if cv == 0 {
		goto aK
	}
aL:
	cF = m.G1
	if cF == 1 {
		g = o
		h = ar
		i = d
		j = as
		k = at
		l = 0
		goto a
	}
	goto t
aC:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 12
	cf = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(au)))
	ch = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(au)+8))
	G = cg
	av = ch
	aw = ci
	goto aD
f:
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = a5
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 4
	cB = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(az))) = a4
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = aw
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 12
	goto aL
aE:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	ax = cp
	goto aF
aG:
	m.StepsLeft = b - 1
	cr = Fn10738(m, G, av, aw)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		a4 = G
		a5 = 0
		goto f
	}
	ay = cr
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn5150(m, ay)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cu = m.G1
	if cu == a3 {
		a4 = ay
		a5 = a3
		goto f
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 2
	H = c + 24
	y = c + 20
	u = c + 16
	goto x
y:
	m.StepsLeft = b - 1
	cJ = Fn8493(m, t, H, y, u)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cK = m.G1
	if cK == a8 {
		g = H
		h = y
		i = d
		j = t
		k = u
		l = a8
		goto a
	}
	I = cJ
	goto z
A:
	cM = base.B2i32(I == 0)
	if I == 0 {
		aM = cM
		ah = y
		bA = d
		C = t
		ai = u
		goto ag
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a9 = base.B2i32(aA == 2)
	if a9 == 0 {
		goto aM
	}
	ba = a9
aN:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bb = ba
	bc = aA
	bd = cN
	goto B
aM:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aB != 0 {
		bI = aB
		aQ = aA
		aR = d
		aS = t
		aT = u
		goto aq
	}
	ba = aB
	goto aN
D:
	J = be
	goto E
F:
	if J != 0 {
		Y = J
		Z = p
		goto c
	}
	K = base.B2i32(f == 2)
	goto G
H:
	if K != 0 {
		bm = K
		v = p
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	L = c + 28
	goto I
J:
	cS = m.G1
	if cS == 2 {
		goto aO
	}
	O = p
	aC = 135
	aD = 1
	aE = L
aP:
	c1 = m.G1
	c2 = m.G1
	if c2 == 2 {
		goto aQ
	}
	bf = 0
aR:
	if base.B2i32(c1 == 0)|base.B2i32(bf == 0) != 0 {
		goto aS
	}
	bh = O
aT:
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
		g = L
		h = f
		i = d
		j = p
		k = q
		l = 2
		goto a
	}
	Q = bi
	goto K
aO:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 16
	cW = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(N)))
	cY = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	c0 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = cX
	aC = cY
	aD = cZ
	aE = c0
	goto aP
aV:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = 0
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aE
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 16
	bi = 0
	goto g
aQ:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 4
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	bf = c8
	goto aR
aS:
	bg = 1
	m.StepsLeft = b - 1
	c9 = Fn10805(m, O, aC, aD, aE, bg)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == bg {
		goto aV
	}
	bh = c9
	goto aT
aU:
	bi = bh
	goto g
L:
	m.StepsLeft = b - 1
	dn = Fn4132(m, Q, p, f)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		g = Q
		h = f
		i = d
		j = p
		k = q
		l = 3
		goto a
	}
	R = dn
	goto M
N:
	dq = base.B2i32(0 < R)
	if 0 < R {
		bJ = dq
		bK = f
		bL = d
		bM = p
		bN = q
		goto aw
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bj = base.B2i32(S == 2)
	if S == 2 {
		Y = bj
		Z = S
		goto c
	}
	bk = bj
	bl = S
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = v
	T = c + 28
	goto R
S:
	dt = m.G1
	if dt == 2 {
		goto aW
	}
	V = d
	aF = 135
	aG = 1
	aH = T
aX:
	dC = m.G1
	dD = m.G1
	if dD == 2 {
		goto aY
	}
	bn = 0
aZ:
	if base.B2i32(dC == 0)|base.B2i32(bn == 0) != 0 {
		goto a0
	}
	bp = V
a1:
	dM = m.G1
	if dM == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dW = m.G1
	if dW == 1 {
		g = T
		h = f
		i = d
		j = v
		k = q
		l = 4
		goto a
	}
	X = bq
	goto T
aW:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 16
	dx = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(U)))
	dz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dA = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = dy
	aF = dz
	aG = dA
	aH = dB
	goto aX
a3:
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = 0
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 4
	dS = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aH
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV + 16
	bq = 0
	goto h
aY:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bn = dJ
	goto aZ
a0:
	bo = 1
	m.StepsLeft = b - 1
	dK = Fn10805(m, V, aF, aG, aH, bo)
	a = m.M
	b = m.StepsLeft
	dL = m.G1
	if dL == bo {
		goto a3
	}
	bp = dK
	goto a1
a2:
	bq = bp
	goto h
U:
	m.StepsLeft = b - 1
	dY = Fn4132(m, X, d, v)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		g = X
		h = f
		i = d
		j = v
		k = q
		l = 5
		goto a
	}
	r = dY
	goto V
W:
	d1 = base.B2i32(r == 0)
	if r == 0 {
		af = d1
		B = d
		ag = r
		goto d
	}
	br = base.B2i32(0 <= r)
	if 0 <= r {
		Y = br
		Z = r
		goto c
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	af = br
	B = d2
	ag = r
	goto d
X:
	z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d4 = base.B2i32(z == 2)
	if z == 2 {
		af = d4
		B = d
		ag = z
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = z
	aa = c + 28
	A = z
	goto Y
Z:
	d6 = m.G1
	if d6 == 2 {
		goto a4
	}
	ac = d
	aI = 135
	aJ = 1
	aK = aa
a5:
	ef = m.G1
	eg = m.G1
	if eg == 2 {
		goto a6
	}
	bs = 0
a7:
	if base.B2i32(ef == 0)|base.B2i32(bs == 0) != 0 {
		goto a8
	}
	bu = ac
a9:
	ep = m.G1
	if ep == 0 {
		goto ba
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ez = m.G1
	if ez == 1 {
		g = aa
		h = f
		i = d
		j = A
		k = q
		l = 6
		goto a
	}
	ae = bv
	goto aa
a4:
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 - 16
	ea = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(ab)))
	ec = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	ac = eb
	aI = ec
	aJ = ed
	aK = ee
	goto a5
bb:
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(er))) = 0
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 4
	ev = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aK
	ew = m.G2
	ex = m.G2
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ey + 16
	bv = 0
	goto i
a6:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	bs = em
	goto a7
a8:
	bt = 1
	m.StepsLeft = b - 1
	en = Fn10805(m, ac, aI, aJ, aK, bt)
	a = m.M
	b = m.StepsLeft
	eo = m.G1
	if eo == bt {
		goto bb
	}
	bu = en
	goto a9
ba:
	bv = bu
	goto i
ab:
	m.StepsLeft = b - 1
	eB = Fn4132(m, ae, d, A)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		g = ae
		h = f
		i = d
		j = A
		k = q
		l = 7
		goto a
	}
	aL = eB
	goto ac
ad:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if 0 < aL {
		goto bc
	}
	bx = d
bd:
	by = bw
	bz = bx
	goto ae
bc:
	bx = bw
	goto bd
af:
	m.G0 = c + 32
	m.StepsLeft = b
	return B
ah:
	eG = *(*int32)(unsafe.Add(a, _consts[42]))
	D = eG
	goto ai
aj:
	aN = 0
	eI = m.G1
	if eI == 2 {
		goto be
	}
	n = C
	bC = aN
bf:
	eP = m.G1
	if eP == 2 {
		goto bg
	}
	bD = aN
bh:
	eW = m.G1
	if eW == 0 {
		goto bi
	}
	aj = bC
	bE = aN
bj:
	eX = m.G1
	if eX == 0 {
		goto bk
	}
	aP = aj
bl:
	eZ = m.G1
	bF = 0
	if base.B2i32(eZ == bF)|base.B2i32(bD == bF) != 0 {
		goto bm
	}
	bG = aP
bn:
	ak = bG
e:
	e2 = m.G1
	if e2 == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	fc = m.G1
	if fc == 1 {
		g = aM
		h = ah
		i = D
		j = C
		k = ai
		l = 8
		goto a
	}
	am = al
	goto ak
be:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 8
	eM = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(bB)))
	eO = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	n = eN
	bC = eO
	goto bf
bp:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = n
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = aP
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 8
	al = 0
	goto b
bg:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	bD = eV
	goto bh
bi:
	if n == 2 {
		goto bq
	}
	if n&1 != 0 {
		goto br
	}
	aj = 25238735
	bE = base.B2i32(n&254 == 14)
	goto bj
bq:
	al = 25239774
	goto b
br:
	al = 25218569
	goto b
bk:
	if bE != 0 {
		ak = aj
		goto e
	}
	if n == 0 {
		goto j
	}
	if n&2 != 0 {
		goto j
	}
	eY = *(*int32)(unsafe.Add(a, uint32(n)))
	if eY&31 == 20 {
		ak = aj
		goto e
	}
j:
	if n == 6 {
		goto bs
	}
	aO = 25262487
bt:
	switch n {
	case 0, 6:
		ak = aO
		goto e
	default:
	}
	aP = aO
	goto bl
bs:
	aO = 25256295
	goto bt
bm:
	m.StepsLeft = b - 1
	e0 = Fn10510(m, n)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		goto bp
	}
	bG = e0
	goto bn
bo:
	al = ak
	goto b
al:
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	goto am
an:
	m.StepsLeft = b - 1
	Fn4979(m, D, 25357717, c)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		g = am
		h = ah
		i = D
		j = C
		k = ai
		l = 9
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	fi = *(*int32)(unsafe.Add(a, _consts[13]))
	an = fi
	goto as
at:
	m.StepsLeft = b - 1
	Fn4979(m, an, 25273990, 0)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		g = an
		h = aQ
		i = aR
		j = aS
		k = aT
		l = 10
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	fn = *(*int32)(unsafe.Add(a, _consts[13]))
	aU = fn
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4979(m, aU, 25178885, 0)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		g = aU
		h = bK
		i = bL
		j = bM
		k = bN
		l = 11
		goto a
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4416(m *base.Module, l0 int32) int32 {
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
		y = 28505444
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
	ar = 28506972
V:
	y = ar
	goto f
T:
	y = 28505440
	goto f
S:
	y = 28505436
	goto f
U:
	ar = 28505372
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
	bv = Fn7383(m, d)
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
	bC = Fn7332(m, h)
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
	bG = Fn8555(m, O)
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
	bK = Fn4416(m, P)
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
	bO = Fn10772(m, s, 133, aB, aB)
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
	cl = Fn7383(m, e)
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
	cs = Fn7332(m, i)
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
	cw = Fn8555(m, S)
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
	cA = Fn4416(m, T)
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
	cE = Fn10772(m, v, 133, aM, aM)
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
	cT = Fn4412(m, q, c, H)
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
	cZ = Fn4412(m, q, c, I)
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
	c6 = Fn4412(m, q, c, J)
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
	dd = Fn4418(m, Y, X)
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
	dg = Fn4412(m, q, Z, aa)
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
func Fn4417(m *base.Module, l0 int32) int32 {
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
	bs = Fn4138(m, r)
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
	bw = Fn4189(m, s)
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
	bU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	J = bT
	aw = bU
	ax = bV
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
	m.StepsLeft = b - 1
	ay = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = ay
	b5 = *(*int32)(unsafe.Add(a, _consts[43]))
	v = ay
	w = b5
	N = L
	Y = dl
	goto aj
ak:
	m.StepsLeft = b - 1
	b7 = Fn5541(m, v, w, 4, 20)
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
	Fn10498(m, f)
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
	cx = *(*int32)(unsafe.Add(a, uint32(R)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(R)+4))
	d = cw
	aG = cy
	aH = cx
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
	cH = *(*int32)(unsafe.Add(a, uint32(d+12)))
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	T = cI
	z = cH
	goto ax
k:
	switch d {
	case 0:
		l = 28505444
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
	aI = 28506972
aI:
	l = aI
	goto d
aG:
	l = 28505440
	goto d
aF:
	l = 28505436
	goto d
aH:
	aI = 28505372
	goto aI
ay:
	m.StepsLeft = b - 1
	cK = Fn7383(m, z)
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
	cP = Fn8556(m, T, U, A)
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
	c4 = Fn4416(m, B)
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
	c8 = Fn10772(m, i, 133, aQ, aQ)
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
func Fn4519(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bR, bS, bT, bU, bV, s, bW, bX, bY, bZ, b0, b1, b2, e, c int32
	var ao, aR, aS, H, ap, b3, b4, b5, b6, b7, b8, b9, g, ca, cb, aT int32
	var cc, I, d, cd, J, ce, aU, B, cf, cg, ch, ci, cj, K, ck, cl int32
	var cm, cn, L, aV, aW, aX, co, cp, cq, cr, cs, ct, cu, aY, cv, cw int32
	var aq, aZ, a0, a1, a2, a3, cx, N, cy, a4, O, a5, P, cz, a6, cA int32
	var a7, a8, a9, ba, bb, cB, ar, as, cC, bc, at, cD, cE, cF, cG, cH int32
	var cI, cJ, cK, Q, cL, cM, cN, cO, bd, cP, be, bf, R, au, x, cQ int32
	var S, bg, T, U, av, cR, cS, bh, cT, aw, cU, cV, bi, bj, ax, y int32
	var V, cW, bk, W, cX, X, cY, Y, Z, cZ, c0, c1, ay, c2, bl, bm int32
	var bn, bo, az, aA, h, c3, C, z, c4, c5, c6, aa, c7, ab, c8, bp int32
	var ac, c9, aB, A, bq, br, bs, bt, aC, bu, bv, bw, aD, bx, by, da int32
	var D, aE, db, aF, aG, bz, E, aH, ad, ae, dc, dd, de, t, df, bA int32
	var bB, bC, bD, bE, aI, aJ, dg, af, bF, dh, bG, di, bH, bI, aK, ag int32
	var aL, dj, dk, dl, bJ, F, f, u, q, dm, dn, r, do, bK, dp, dq int32
	var aM, dr, bL, ds, G, dt, du, ah, dv, dw, dx, aN, dy, dz, ai, aj int32
	var dA, dB, dC, ak, bM, dD, bN, al, am, dE, aO, dF, dG, bO, aP, an int32
	var dH, dI, dJ, bP, bQ, dK, dL, aQ, dM, dN, dO, i, j, k, l, n int32
	var o, p, dP, dQ, dR, dS, dT, dU, v, dV, dW, dX int32
	w = 0
	bR = m.G1
	if bR == 2 {
		goto l
	}
	e = l0
	c = l1
	ao = w
	aR = w
	aS = w
	H = w
	ap = w
m:
	b3 = m.G1
	if b3 == 2 {
		goto n
	}
	g = w
o:
	ca = m.G1
	if ca == 0 {
		goto p
	}
	I = aR
	d = aS
q:
	cd = m.G1
	if cd == 0 {
		goto r
	}
	J = I
s:
	ce = m.G1
	aU = 0
	if base.B2i32(ce == aU)|base.B2i32(g == aU) != 0 {
		goto t
	}
u:
	bd = J
v:
	cP = m.G1
	if cP == 0 {
		goto w
	}
	R = ao
	au = bd
	x = ap
x:
	cQ = m.G1
	if cQ == 0 {
		goto y
	}
	T = R
	U = au
	av = H
z:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(g == 1) != 0 {
		goto A
	}
	aw = T
B:
	cU = m.G1
	if cU == 0 {
		goto C
	}
	bj = U
D:
	ax = aw
	y = bj
	V = av
e:
	cW = m.G1
	if cW == 0 {
		goto E
	}
	W = ax
F:
	cX = m.G1
	if cX == 0 {
		goto G
	}
	Y = W
	Z = V
H:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 2) != 0 {
		goto I
	}
	ay = Y
J:
	c2 = m.G1
	if c2 == 0 {
		goto K
	}
	bn = Z
	bo = x
L:
	az = ay
	aA = bn
	h = bo
f:
	c3 = m.G1
	if c3 == 0 {
		goto M
	}
	C = az
	z = aA
N:
	c4 = m.G1
	if c4 == 0 {
		goto O
	}
	aH = C
	ad = y
	ae = z
P:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(g == 3) != 0 {
		goto Q
	}
	t = ad
R:
	df = m.G1
	if df == 0 {
		goto S
	}
	bB = c
	bC = aH
T:
	bD = bB
	bE = bC
	aI = t
	aJ = ae
U:
	dg = m.G1
	if dg == 0 {
		goto V
	}
	aK = bD
	ag = bE
	aL = aI
W:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(g == 4) != 0 {
		goto X
	}
	bJ = ag
Y:
	F = aK
	f = bJ
	u = aL
	q = aJ
b:
	dm = m.G1
	if dm == 0 {
		goto Z
	}
	G = F
aa:
	dt = m.G1
	if dt == 0 {
		goto ab
	}
	ah = e
ac:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(g == 5) != 0 {
		goto ad
	}
ae:
	dx = m.G1
	if dx == 0 {
		goto af
	}
	aN = ah
ag:
	dy = m.G1
	if dy == 0 {
		goto ah
	}
	ai = aN
	aj = G
ai:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(g == 6) != 0 {
		goto aj
	}
ak:
	dC = m.G1
	if dC == 0 {
		goto al
	}
	ak = ai
	bM = aj
am:
	dD = m.G1
	if dD == 0 {
		goto an
	}
	al = bM
	am = u
ao:
	dE = m.G1
	if dE == 0 {
		goto ap
	}
	aP = al
	an = am
aq:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(g == 7) != 0 {
		goto ar
	}
as:
	dJ = m.G1
	if dJ == 0 {
		goto at
	}
	bP = aP
	bQ = an
au:
	dK = m.G1
	if dK == 0 {
		goto av
	}
	aQ = ak
aw:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 8) != 0 {
		goto ax
	}
ay:
	dO = m.G1
	if dO == 0 {
		goto az
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 28
	bV = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(s)))
	bX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = bW
	c = b2
	ao = bX
	aR = bY
	aS = bZ
	H = b0
	ap = b1
	goto m
a:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = p
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = o
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 28
	m.StepsLeft = b
	return 0
n:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	g = b9
	goto o
p:
	cb = m.G0
	aT = cb - 32
	m.G0 = aT
	cc = *(*int32)(unsafe.Add(a, _consts[44]))
	I = cc
	d = aT
	goto q
r:
	if I != 0 {
		bd = I
		goto v
	}
	J = d + 24
	goto s
t:
	B = 0
	cf = m.G1
	if cf == 2 {
		goto aA
	}
	L = J
	aV = B
	aW = B
	aX = B
aB:
	co = m.G1
	if co == 2 {
		goto aC
	}
	aY = B
aD:
	cv = m.G1
	if cv == 0 {
		goto aE
	}
	a4 = B
	O = aV
	a5 = aW
	P = aX
aF:
	cz = m.G1
	if cz == 0 {
		goto aG
	}
	as = a5
aH:
	cC = m.G1
	bc = 0
	if base.B2i32(cC == bc)|base.B2i32(aY == bc) != 0 {
		goto aI
	}
g:
	cE = m.G1
	if cE == 0 {
		goto aJ
	}
h:
	cO = m.G1
	if cO == 1 {
		i = e
		j = c
		k = ao
		l = J
		n = H
		o = ap
		p = 0
		goto a
	}
	goto u
aA:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 16
	cj = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(K)))
	cl = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(K)+12))
	L = ck
	aV = cn
	aW = cl
	aX = cm
	goto aB
aK:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = at
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = L
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 16
	goto h
aC:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	aY = cu
	goto aD
aE:
	cw = m.G0
	aq = cw - 16
	m.G0 = aq
	aZ = *(*int32)(unsafe.Add(a, _consts[47]))
	a0 = *(*int32)(unsafe.Add(a, _consts[44]))
	if a0 != 0 {
		N = a0
		goto i
	}
	m.StepsLeft = b - 1
	a1 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = a1
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(a1+28)))
	if a3 == a2 {
		N = a2
		goto i
	}
	cx = *(*int32)(unsafe.Add(a, uint32(a3+12)))
	N = cx
i:
	cy = *(*int32)(unsafe.Add(a, uint32(aZ+44)))
	a4 = base.B2i32(N != cy)
	O = aq
	a5 = N
	P = aZ
	goto aF
aG:
	if a4 == 0 {
		goto aL
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[44]))
	if a8 != 0 {
		ar = a8
		goto j
	}
	m.StepsLeft = b - 1
	a9 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = a9
	ba = 0
	bb = *(*int32)(unsafe.Add(a, uint32(a9+28)))
	if bb == ba {
		ar = ba
		goto j
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bb+12)))
	ar = cB
j:
	as = ar
	goto aH
aL:
	a6 = P + 48
	cA = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = cA + 1
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	*(*int32)(unsafe.Add(a, uint32(L))) = a7
	goto g
aI:
	at = 0
	m.StepsLeft = b - 1
	Fn11375(m, as, P, at, at, L)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto aK
	}
	goto g
aJ:
	m.G0 = O + 16
	goto h
w:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = be
	bf = -1
	R = base.B2i32(c == be)
	au = bf
	x = bf
	goto x
y:
	if R != 0 {
		ax = R
		y = au
		V = H
		goto e
	}
	S = *(*int32)(unsafe.Add(a, _consts[48]))
	bg = base.B2i32(S == 0)
	if S == 0 {
		ax = S
		y = -1
		V = bg
		goto e
	}
	T = S
	U = d + 28
	av = bg
	goto z
A:
	m.StepsLeft = b - 1
	cS = Fn9322(m, T, c, U)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cT = m.G1
	if cT == bh {
		i = e
		j = c
		k = T
		l = U
		n = av
		o = x
		p = bh
		goto a
	}
	aw = cS
	goto B
C:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if aw != 0 {
		goto aM
	}
	bi = -1
aN:
	bj = bi
	goto D
aM:
	bi = cV
	goto aN
E:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bk
	W = base.B2i32(e == bk)
	goto F
G:
	if W != 0 {
		az = W
		aA = V
		h = x
		goto f
	}
	X = *(*int32)(unsafe.Add(a, _consts[48]))
	cY = base.B2i32(X == 0)
	if X == 0 {
		az = X
		aA = cY
		h = x
		goto f
	}
	Y = X
	Z = d + 28
	goto H
I:
	m.StepsLeft = b - 1
	c0 = Fn9322(m, Y, e, Z)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		i = e
		j = c
		k = Y
		l = y
		n = Z
		o = x
		p = 2
		goto a
	}
	ay = c0
	goto J
K:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ay != 0 {
		goto aO
	}
	bm = -1
aP:
	bn = bl
	bo = bm
	goto L
aO:
	bm = bl
	goto aP
M:
	C = -1
	z = base.B2i32(0 <= y)
	goto N
O:
	if z != 0 {
		bD = c
		bE = C
		aI = y
		aJ = z
		goto U
	}
	c5 = base.B2i32(c == 0)
	if c == 0 {
		F = c
		f = C
		u = c5
		q = z
		goto b
	}
	if c&3 == 0 {
		A = c
		goto c
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if c6 == 0 {
		goto aQ
	}
	aa = c + 1
	if aa&3 == 0 {
		A = aa
		goto c
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if c7 == 0 {
		D = aa
		goto d
	}
	ab = c + 2
	if ab&3 == 0 {
		A = ab
		goto c
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if c8 == 0 {
		D = ab
		goto d
	}
	bp = 3
	ac = c + bp
	if ac&bp == 0 {
		A = ac
		goto c
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if c9 == 0 {
		D = ac
		goto d
	}
	aB = c + 4
	if aB&3 != 0 {
		D = aB
		goto d
	}
	A = aB
c:
	bq = A - 5
	br = A - 4
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = 4
	bt = bq + bs
	aC = br + bs
	bu = *(*int32)(unsafe.Add(a, uint32(aC)))
	bv = -2139062144
	if (16843008-bu|bu)&bv == bv {
		bq = bt
		br = aC
		goto aR
	}
	bw = bt
	aD = aC
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = 1
	by = bw + bx
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if da != 0 {
		bw = by
		aD = aD + bx
		goto aS
	}
	D = by
d:
	aE = D - c
aT:
	db = base.B2i32(63 < uint32(aE))
	if 63 < uint32(aE) {
		F = c
		f = C
		u = db
		q = z
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, _consts[45]))
	aG = aF + 1
	bz = base.B2i32(256 < aG)
	if 256 < aG {
		goto aU
	}
	E = aG
aV:
	if E < 0 {
		F = c
		f = E
		u = aF
		q = bz
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[45])) = E
	aH = E
	ad = aF
	ae = bz
	goto P
aQ:
	aE = 0
	goto aT
aU:
	E = -2
	goto aV
Q:
	m.StepsLeft = b - 1
	dd = Fn4513(m, 28493852, ad, c, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		i = e
		j = c
		k = aH
		l = ad
		n = ae
		o = h
		p = 3
		goto a
	}
	t = dd
	goto R
S:
	bA = base.B2i32(t < 0)
	if t < 0 {
		F = bA
		f = t
		u = t
		q = ae
		goto b
	}
	bB = bA
	bC = t
	goto T
V:
	af = aI & 16777215
	bF = *(*int32)(unsafe.Add(a, _consts[45]))
	dh = base.B2i32(bF <= af)
	if bF <= af {
		goto aW
	}
	bG = af << 4
	di = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[46])))
	bH = bG + 28493860
	bI = di
aX:
	aK = bH
	ag = bI
	aL = af
	goto W
aW:
	bH = dh
	bI = 0
	goto aX
X:
	m.StepsLeft = b - 1
	dk = Fn4520(m, 28493852, e, ag, h)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		i = e
		j = aK
		k = ag
		l = aL
		n = aJ
		o = h
		p = 4
		goto a
	}
	bJ = dk
	goto Y
Z:
	dn = *(*int32)(unsafe.Add(a, _consts[44]))
	if dn == 0 {
		goto aY
	}
aZ:
	G = f + 3
	goto aa
aY:
	r = *(*int32)(unsafe.Add(a, _consts[47]))
	do = *(*int32)(unsafe.Add(a, uint32(r+184)))
	bK = *(*int32)(unsafe.Add(a, uint32(r+44)))
	if do != bK {
		goto k
	}
	dp = *(*int32)(unsafe.Add(a, uint32(r+188)))
	dq = *(*int32)(unsafe.Add(a, uint32(r+48)))
	if dp != dq {
		goto k
	}
	m.StepsLeft = b - 1
	Fn9990(m, r, bK)
	a = m.M
	b = m.StepsLeft
k:
	aM = r + 48
	dr = *(*int32)(unsafe.Add(a, uint32(aM)))
	bL = dr - 1
	*(*int32)(unsafe.Add(a, uint32(aM))) = bL
	*(*int32)(unsafe.Add(a, uint32(d+24))) = bL
	ds = *(*int32)(unsafe.Add(a, uint32(aM)))
	if ds == 0 {
		goto a0
	}
a1:
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(r+44))) = 0
	m.StepsLeft = b - 1
	Fn9972(m, r+40)
	a = m.M
	b = m.StepsLeft
	goto a1
ab:
	switch G {
	case 0:
		aN = e
		goto ag
	case 1:
	default:
		ak = e
		bM = G
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 256
	du = *(*int32)(unsafe.Add(a, _consts[49]))
	ah = du
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4979(m, ah, 25359850, d)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		i = ah
		j = G
		k = f
		l = u
		n = q
		o = h
		p = 5
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aN
	dz = *(*int32)(unsafe.Add(a, _consts[13]))
	ai = d + 16
	aj = dz
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4979(m, aj, 25289317, ai)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		i = ai
		j = aj
		k = f
		l = u
		n = q
		o = h
		p = 6
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	bN = 0
	al = base.B2i32(f < bN)
	am = bN
	goto ao
ap:
	if al != 0 {
		bP = al
		bQ = am
		goto au
	}
	aO = f & 16777215
	dF = *(*int32)(unsafe.Add(a, _consts[45]))
	if aO < dF {
		goto a2
	}
	bO = am
a3:
	aP = aO
	an = bO
	goto aq
a2:
	dG = *(*int32)(unsafe.Add(a, uint32(aO<<4)+uint32(_consts[46])))
	bO = dG
	goto a3
ar:
	m.StepsLeft = b - 1
	Fn4514(m, ak, an)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		i = ak
		j = aP
		k = f
		l = an
		n = q
		o = h
		p = 7
		goto a
	}
	goto as
at:
	m.G0 = d + 32
	m.StepsLeft = b
	return f
av:
	dL = *(*int32)(unsafe.Add(a, _consts[13]))
	aQ = dL
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn4979(m, aQ, 25251559, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		i = aQ
		j = bP
		k = f
		l = bQ
		n = q
		o = h
		p = 8
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ek, el, em, en, eo, d, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, A, B, h, az, cf, N, C, D, E, F, G, H, eB int32
	var eC, eD, eE, eF, eG, eH, i, eI, aA, eJ, eK, cg, a8, ch, eL, eM int32
	var aB, eN, eO, a9, ci, eP, cj, eQ, eR, aC, ck, cl, cm, eS, cn, co int32
	var aD, ba, eT, cp, cq, eU, eV, eW, eX, eY, O, eZ, e0, e1, e2, e3 int32
	var e4, aE, bb, bc, bd, be, cr, e5, e6, e7, e8, e9, fa, fb, cs, fc int32
	var fd, bf, fe, ct, ff, fg, cu, fh, fi, fj, fk, fl, fm, fn, P, fo int32
	var fp, fq, cv, fr, bg, fs, bh, cw, ae, ft, aF, af, fu, ag, fv, ah int32
	var ai, fw, fx, fy, cx, fz, cy, aj, fA, fB, ak, Q, R, fC, S, fD int32
	var fE, fF, fG, fH, al, fI, fJ, fK, fL, fM, cz, cA, cB, bi, aG, fN int32
	var fO, fP, fQ, fR, fS, fT, aH, fU, fV, cC, fW, fX, am, aI, aJ, fY int32
	var cD, fZ, cE, f0, f1, bj, f2, aK, f3, cF, aL, f4, f5, cG, f6, an int32
	var f7, cH, cI, bk, bl, f8, f9, ga, cJ, gb, cK, gc, bm, bn, bo, bp int32
	var gd, ge, gf, gg, gh, gi, ao, gj, gk, gl, cL, gm, c, gn, cM, bq int32
	var gp, aM, gq, gr, gs, gt, gu, T, gv, gw, gx, gy, gz, gA, br, aN int32
	var bs, ap, bt, cN, gB, gC, gD, gE, gF, gG, gH, bu, gI, gJ, I, bv int32
	var aO, bw, aq, gK, cO, bx, gL, cP, cQ, gM, gN, by, gO, cR, bz, bA int32
	var gP, gQ, cS, gR, cT, gS, cU, cV, cW, cX, gT, gU, gV, gW, gX, gY int32
	var U, gZ, g0, g1, cY, g2, cZ, g3, c0, c1, c2, c3, c4, g4, c5, aP int32
	var c6, c7, V, W, X, Y, bB, aQ, c8, J, bC, c9, da, g5, db, dc int32
	var aR, g6, bD, dd, aS, de, df, dg, K, dh, Z, di, L, dj, dk, g7 int32
	var g8, g9, dl, bE, dm, dn, ha, bF, aT, g, k, l, hb, do, hc, aa int32
	var hd, he, hf, hg, hh, aU, hi, hj, hk, hl, bG, dp, dq, dr, hm, hn int32
	var ho, hp, hq, hr, hs, bH, ht, hu, ds, aV, bI, hv, dt, du, dv, ab int32
	var ac, dw, bJ, aW, dx, hw, dy, hx, bK, dz, aX, ar, bL, bM, as, at int32
	var bN, bO, hy, dA, dB, hz, hA, aY, dC, hB, bP, hC, aZ, a0, hD, hE int32
	var dD, hF, dE, dF, dG, hG, hH, hI, hJ, hK, hL, a1, hM, hN, hO, dH int32
	var hP, bQ, hQ, bR, hR, a2, hS, hT, dI, hU, a3, hV, hW, hX, bS, hY int32
	var bT, hZ, j, h0, h1, h2, h3, h4, au, h5, h6, h7, h8, h9, bU, bV int32
	var dJ, dK, dL, ia, ib, ic, id, ie, ig, ih, bW, ii, ij, dM, bX, bY int32
	var ik, dN, dO, dP, dQ, ad, bZ, b0, b1, dR, il, dS, im, b2, dT, a4 int32
	var b3, b4, av, b5, in, dU, dV, io, ip, a5, iq, aw, ir, dW, is, dX int32
	var it, dY, dZ, iu, iv, iw, ix, iy, iz, ax, iA, iB, iC, d0, iD, d1 int32
	var ay, iE, d2, b6, b7, d3, iF, a6, d4, d5, d6, d7, d8, d9, ea, eb int32
	var ec, ed, ee, iG, ef, iH, iI, iJ, iK, iL, b8, iM, iN, iO, a7, b9 int32
	var ca, iP, iQ, iR, iS, iT, iU, iV, cb, iW, eg, iX, iY, cc, iZ, eh int32
	var i0, i1, ei, ej, i2, i3, i4, i5, i6, i7, cd, i8, i9, ja, jb, jc int32
	var ce, jd, n, o, p, q, r, s, t, u, v, w, x, y, z, je int32
	var jf, jg, jh, ji, jj, e, jk, jl, jm int32
	f = 0
	ek = m.G1
	if ek == 2 {
		goto r
	}
	A = l0
	B = l1
	h = l2
	az = f
	cf = f
	N = f
	C = f
	D = f
	E = f
	F = f
	G = f
	H = f
s:
	eB = m.G1
	if eB == 2 {
		goto t
	}
	i = f
u:
	eI = m.G1
	if eI != 0 {
		goto v
	}
	aA = base.B2i32(2 <= uint32(A))
w:
	eJ = m.G1
	if eJ == 0 {
		goto x
	}
	aB = aA
y:
	eN = m.G1
	if eN == 0 {
		goto z
	}
	aD = az
	ba = aB
A:
	eT = m.G1
	cp = 0
	if base.B2i32(eT == cp)|base.B2i32(i == cp) != 0 {
		goto B
	}
	bg = A
C:
	fs = m.G1
	if fs == 0 {
		ce = bg
		goto f
	}
	bh = bg
	cw = aD
	ae = ba
D:
	ft = m.G1
	if ft == 0 {
		goto E
	}
	aF = bh
	af = cw
F:
	fu = m.G1
	if fu == 0 {
		goto G
	}
	ah = aF
	ai = B
H:
	fw = m.G1
	if fw|ai == 0 {
		aj = ah >> 1
		goto I
	}
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(i == 1) != 0 {
		goto J
	}
	cy = af
K:
	aj = cy
I:
	fA = m.G1
	if fA == 0 {
		goto L
	}
	ak = ah
	Q = ai
	R = aj
d:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(i == 2) != 0 {
		goto M
	}
	c = N
N:
	gn = m.G1
	if gn == 0 {
		goto O
	}
	bq = ak
P:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(i == 3) != 0 {
		goto Q
	}
	cZ = bq
R:
	g3 = m.G1
	if g3 == 0 {
		goto S
	}
	c6 = cZ
	c7 = Q
	V = C
	W = D
	X = E
	Y = F
T:
	bB = c6
	aQ = c7
	c8 = h
	J = R
	bC = ae
	c9 = G
	da = H
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g5 = m.G1
	if g5 == 0 {
		goto U
	}
	de = bB
	df = aQ
	dg = J
	K = bC
V:
	dh = de
	Z = df
	di = c8
	L = dg
	dj = c9
	dk = da
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = m.G1
	if g7 == 0 {
		goto X
	}
	aT = dh
	g = di
	k = dj
	l = dk
Y:
	hb = m.G1
	do = 0
	if l&base.B2i32(hb == do) == do {
		goto Z
	}
	bR = aT
aa:
	hR = m.G1
	if hR != 0 {
		goto ab
	}
	a2 = base.B2i32(bR != 1)
ac:
	hS = m.G1
	if hS == 0 {
		goto ad
	}
	a3 = a2
ae:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(i == 5) != 0 {
		goto af
	}
	bS = a3
ag:
	hY = m.G1
	if hY == 0 {
		ay = bS
		goto h
	}
	bT = bS
ah:
	hZ = m.G1
	if base.B2i32(hZ == 0)|base.B2i32(i == 6) != 0 {
		goto ai
	}
	d1 = bT
aj:
	ay = d1
h:
	iE = m.G1
	if iE == 0 {
		goto ak
	}
	b7 = Z
	d3 = L
al:
	iF = m.G1
	if iF == 0 {
		goto am
	}
	a6 = ay
	d4 = b7
	d5 = g
	d6 = d3
	d7 = K
	d8 = c
	d9 = V
	ea = W
	eb = X
	ec = Y
	ed = k
	ee = l
an:
	iG = m.G1
	if base.B2i32(iG == 0)|base.B2i32(i == 7) != 0 {
		goto ao
	}
ap:
	jc = m.G1
	if jc == 0 {
		goto aq
	}
	ce = a6
f:
	jd = m.G1
	if jd == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 48
	eo = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(d)))
	eq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	er = *(*int32)(unsafe.Add(a, uint32(d)+12))
	es = *(*int32)(unsafe.Add(a, uint32(d)+16))
	et = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eu = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ev = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ew = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ex = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ey = *(*int32)(unsafe.Add(a, uint32(d)+40))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+44))
	eA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = ep
	B = eA
	h = eq
	az = er
	cf = es
	N = et
	C = eu
	D = ev
	E = ew
	F = ex
	G = ey
	H = ez
	goto s
a:
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jf))) = z
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 4
	jj = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = y
	jk = m.G2
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = jm + 48
	m.StepsLeft = b
	return 0
t:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 4
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	i = eH
	goto u
v:
	aA = cf
	goto w
x:
	if aA != 0 {
		a6 = A
		d4 = B
		d5 = h
		d6 = az
		d7 = aA
		d8 = N
		d9 = C
		ea = D
		eb = E
		ec = F
		ed = G
		ee = H
		goto an
	}
	eK = m.G0
	cg = 16
	a8 = eK - cg
	m.G0 = a8
	m.StepsLeft = b - 1
	ch = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = ch
	eL = *(*int32)(unsafe.Add(a, uint32(ch+8)))
	m.StepsLeft = b - 1
	eM = Fn10719(m, eL)
	a = m.M
	b = m.StepsLeft
	m.G0 = a8 + cg
	aB = base.B2i32(eM != 0)
	goto y
z:
	if aB != 0 {
		bh = A
		cw = az
		ae = aB
		goto D
	}
	eO = m.G0
	a9 = eO - 16
	m.G0 = a9
	m.StepsLeft = b - 1
	ci = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = ci
	eP = *(*int32)(unsafe.Add(a, uint32(ci+8)))
	m.StepsLeft = b - 1
	cj = Fn10743(m, eP)
	a = m.M
	b = m.StepsLeft
	if cj != 0 {
		goto as
	}
	aC = 0
at:
	m.G0 = a9 + 16
	ck = 0
	cl = base.B2i32(aC&1 == ck)
	if cl == ck {
		goto au
	}
	m.StepsLeft = b - 1
	eS = Fn9892(m, aC)
	a = m.M
	b = m.StepsLeft
	cn = cl
	co = eS
av:
	aD = co
	ba = cn
	goto A
as:
	eQ = *(*int32)(unsafe.Add(a, uint32(cj+8)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ+32)))
	aC = eR
	goto at
au:
	cm = aC << 8
	cn = cm
	co = cm | 14
	goto av
B:
	cq = 0
	eU = m.G1
	if eU == 2 {
		goto aw
	}
	aE = h
	bb = aD
	bc = A
	bd = B
	be = 2259
	cr = cq
ax:
	e5 = m.G1
	if e5 == 2 {
		goto ay
	}
	cs = cq
az:
	fc = m.G1
	if fc == 0 {
		goto aA
	}
	bf = cr
aB:
	fe = m.G1
	ct = 0
	if base.B2i32(fe == ct)|base.B2i32(cs == ct) != 0 {
		goto aC
	}
	cu = aE
aD:
	fh = m.G1
	if fh == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	fr = m.G1
	if fr == 1 {
		n = A
		o = B
		p = h
		q = aD
		r = ba
		s = N
		t = C
		u = D
		v = E
		w = F
		x = G
		y = H
		z = 0
		goto a
	}
	bg = cv
	goto C
aw:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 24
	eY = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(O)))
	e0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	e2 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	e4 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	aE = eZ
	bb = e0
	bc = e1
	bd = e2
	be = e3
	cr = e4
	goto ax
aF:
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = 0
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 4
	fn = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aE
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = bf
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq + 24
	cv = 0
	goto i
ay:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	cs = fb
	goto az
aA:
	m.StepsLeft = b - 1
	fd = Fn5187(m)
	a = m.M
	b = m.StepsLeft
	bf = fd
	goto aB
aC:
	m.StepsLeft = b - 1
	ff = Fn4813(m, aE, bb, bc, bd, be, bf)
	a = m.M
	b = m.StepsLeft
	fg = m.G1
	if fg == 1 {
		goto aF
	}
	cu = ff
	goto aD
aE:
	cv = cu
	goto i
E:
	aF = base.B2i32(bh == 0)
	af = -1
	goto F
G:
	if aF != 0 {
		ak = aF
		Q = B
		R = af
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	fv = base.B2i32(ag == 2)
	if ag == 2 {
		ak = ag
		Q = fv
		R = af
		goto d
	}
	ah = ag
	ai = base.B2i32(ag&1 == 0)
	goto H
J:
	m.StepsLeft = b - 1
	fy = Fn7346(m, ah)
	a = m.M
	b = m.StepsLeft
	cx = 1
	fz = m.G1
	if fz == cx {
		n = ah
		o = ai
		p = h
		q = af
		r = ae
		s = N
		t = C
		u = D
		v = E
		w = F
		x = G
		y = H
		z = cx
		goto a
	}
	cy = fy
	goto K
L:
	fB = base.B2i32(0 < aj)
	if 0 < aj {
		ak = fB
		Q = ai
		R = aj
		goto d
	}
	m.StepsLeft = b
	return 2
M:
	S = 0
	fD = m.G1
	if fD == 2 {
		goto aG
	}
	cz = S
	cA = S
	cB = S
	bi = S
	aG = S
aH:
	fN = m.G1
	if fN == 2 {
		goto aI
	}
	aH = S
aJ:
	fU = m.G1
	if fU == 0 {
		goto aK
	}
	am = cz
	aI = cA
	aJ = cB
aL:
	fY = m.G1
	if aI != 0 {
		goto aM
	}
	cD = 1
aN:
	if cD != 0 {
		goto aO
	}
	aK = am
aP:
	f3 = m.G1
	if f3 == 0 {
		goto aQ
	}
	aL = aI
aR:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(aH == 1) != 0 {
		goto aS
	}
	an = aK
aT:
	f7 = m.G1
	if f7 == 0 {
		goto aU
	}
	bk = aL
	bl = aG
aV:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(aH == 2) != 0 {
		goto aW
	}
	cJ = bi
aX:
	gb = m.G1
	if gb == 0 {
		goto aY
	}
aZ:
	cK = an
a0:
	gc = m.G1
	if gc == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gm = m.G1
	if gm == 1 {
		n = ak
		o = Q
		p = h
		q = R
		r = ae
		s = N
		t = C
		u = D
		v = E
		w = F
		x = G
		y = H
		z = 2
		goto a
	}
	c = cL
	goto N
aG:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 20
	fH = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(al)))
	fJ = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(al)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(al)+16))
	fM = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cz = fI
	cA = fM
	cB = fJ
	bi = fL
	aG = fK
	goto aH
e:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = bp
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = bm
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = bi
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 20
	cL = 0
	goto j
aI:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	aH = fT
	goto aJ
aK:
	fV = m.G0
	cC = fV - 16
	m.G0 = cC
	fW = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	fX = Fn5695(m, 24)
	a = m.M
	b = m.StepsLeft
	am = fW
	aI = base.B2i32(fX == 0)
	aJ = cC
	goto aL
aM:
	cD = fY
	goto aN
aO:
	fZ = m.G1
	cE = 0
	if base.B2i32(fZ == cE)|base.B2i32(aH == cE) != 0 {
		goto a2
	}
	bj = am
a3:
	f2 = m.G1
	if f2 == 0 {
		cK = bj
		goto a0
	}
	aK = bj
	goto aP
a2:
	m.StepsLeft = b - 1
	f0 = Fn5542(m, am, 8199, 24)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		bm = am
		bn = aI
		bo = aG
		bp = 0
		goto e
	}
	bj = f0
	goto a3
aQ:
	m.StepsLeft = b - 1
	cF = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = cF
	aL = cF
	goto aR
aS:
	m.StepsLeft = b - 1
	f5 = Fn5541(m, aL, aK, 7, 24)
	a = m.M
	b = m.StepsLeft
	cG = 1
	f6 = m.G1
	if f6 == cG {
		bm = aK
		bn = aL
		bo = aG
		bp = cG
		goto e
	}
	an = f5
	goto aT
aU:
	cH = an + 20
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = an + 12
	*(*int64)(unsafe.Add(a, uint32(cI))) = 0
	bk = cH
	bl = cI
	goto aV
aW:
	m.StepsLeft = b - 1
	f9 = Fn5639(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		bm = an
		bn = bk
		bo = bl
		bp = 2
		goto e
	}
	cJ = f9
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	*(*int32)(unsafe.Add(a, uint32(bk))) = cJ
	goto aZ
a1:
	m.G0 = aJ + 16
	cL = cK
	goto j
O:
	cM = c + 4
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	bq = cM
	goto P
Q:
	aM = 0
	gq = m.G1
	if gq == 2 {
		goto a4
	}
	br = h
	aN = 3169
	bs = aM
	ap = 2260
	bt = c
	cN = aM
a5:
	gB = m.G1
	if gB == 2 {
		goto a6
	}
	bu = aM
a7:
	gI = m.G1
	if gI == 0 {
		goto a8
	}
	aO = br
	bw = bs
	aq = cN
a9:
	gK = m.G1
	if aO != 0 {
		goto ba
	}
	cO = 1
bb:
	bx = 0
	gL = m.G1
	if base.B2i32(gL == bx)|base.B2i32(bu == bx) != 0 {
		goto bc
	}
	cP = bx
bd:
	if cP != 0 {
		goto be
	}
	by = bw
bf:
	gO = m.G1
	if gO == 0 {
		goto bg
	}
	bz = aO
	bA = aN
bh:
	gP = m.G1
	if base.B2i32(gP == 0)|base.B2i32(bu == 1) != 0 {
		goto bi
	}
	cT = ap
bj:
	gS = m.G1
	if gS == 0 {
		goto bk
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	g2 = m.G1
	if g2 == 1 {
		n = bq
		o = Q
		p = h
		q = R
		r = ae
		s = c
		t = C
		u = D
		v = E
		w = F
		x = G
		y = H
		z = 3
		goto a
	}
	cZ = cY
	goto R
a4:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 24
	gu = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(T)))
	gw = *(*int32)(unsafe.Add(a, uint32(T)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(T)+8))
	gy = *(*int32)(unsafe.Add(a, uint32(T)+12))
	gz = *(*int32)(unsafe.Add(a, uint32(T)+16))
	gA = *(*int32)(unsafe.Add(a, uint32(T)+20))
	br = gv
	aN = gw
	bs = gx
	ap = gy
	bt = gz
	cN = gA
	goto a5
l:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = cX
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(U))) = cU
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = cV
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = cW
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = aq
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 24
	cY = 0
	goto k
a6:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	bu = gH
	goto a7
a8:
	gJ = m.G0
	I = gJ - 32
	m.G0 = I
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bs
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = br
	aO = base.B2i32(ap == bv)
	bw = bv
	aq = I
	goto a9
ba:
	cO = gK
	goto bb
bc:
	cP = cO
	goto bd
be:
	cQ = 0
	m.StepsLeft = b - 1
	gM = Fn7989(m, ap, bt, cQ, -1)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		cU = aO
		cV = aN
		cW = bw
		cX = cQ
		goto l
	}
	by = gM
	goto bf
bg:
	cR = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(aq)+28)) = cR
	bz = aq + 8
	bA = cR
	goto bh
bi:
	m.StepsLeft = b - 1
	gQ = Fn10979(m, 4974, bz, by, bA)
	a = m.M
	b = m.StepsLeft
	cS = 1
	gR = m.G1
	if gR == cS {
		cU = bz
		cV = bA
		cW = by
		cX = cS
		goto l
	}
	cT = gQ
	goto bj
bk:
	m.G0 = aq + 32
	cY = cT
	goto k
S:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)))
	c1 = 0
	c2 = base.B2i32(c0&8192 == c1)
	if c2 == c1 {
		goto bl
	}
	c4 = c + 12
	g4 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = c4
	aP = g4
bm:
	if aP == 0 {
		goto bn
	}
	c6 = c5
	c7 = c2
	V = aP
	W = c + 12
	X = base.B2i32(aP <= 0)
	Y = c + 20
	goto T
bl:
	c3 = int32(uint32(c0) >> 15)
	c5 = c3
	aP = c3 & 127
	goto bm
bn:
	m.StepsLeft = b
	return 2
U:
	db = 0
	dc = base.B2i32(J < db)
	if dc == db {
		goto bo
	}
	bD = dc
	dd = aQ
	aS = -1
bp:
	if X != 0 {
		bB = bD
		aQ = dd
		J = aS
		bC = aS
		goto g
	}
	de = bD
	df = V
	dg = 0
	K = aS
	goto V
bo:
	aR = 2
	g6 = base.B2i32(uint32(J) < uint32(aR))
	if uint32(J) < uint32(aR) {
		ce = aR
		goto f
	}
	bD = aR
	dd = g6
	aS = J - 1
	goto bp
X:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if g8&32 != 0 {
		goto bq
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	dl = g9
br:
	bE = *(*int32)(unsafe.Add(a, uint32(dl+L)))
	dm = *(*int32)(unsafe.Add(a, uint32(bE)))
	dn = dm & 8192
	if dn != 0 {
		goto bs
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	bF = ha
bt:
	aT = bF
	g = bE
	k = dn
	l = base.B2i32(bF < 2)
	goto Y
bq:
	dl = W
	goto br
bs:
	bF = int32(uint32(dm)>>15) & 127
	goto bt
Z:
	hc = m.G1
	if base.B2i32(hc == 0)|base.B2i32(i == 4) != 0 {
		goto bu
	}
	bQ = aT
bv:
	hQ = m.G1
	if hQ == 0 {
		ay = bQ
		goto h
	}
	bR = bQ
	goto aa
bu:
	aa = 0
	hd = m.G1
	if hd == 2 {
		goto bw
	}
	bG = g
	dp = aa
	dq = aa
	dr = aa
bx:
	hm = m.G1
	if hm == 2 {
		goto by
	}
	bH = aa
bz:
	ht = m.G1
	if ht == 0 {
		goto bA
	}
	ab = bG
	ac = dp
	dw = aa
	bJ = dq
	aW = dr
	dx = aa
bB:
	hw = m.G1
	if hw == 0 {
		goto bC
	}
	bN = ab
	bO = ac
bD:
	hy = m.G1
	dA = 0
	if base.B2i32(hy == dA)|base.B2i32(bH == dA) != 0 {
		goto bE
	}
bF:
	hA = m.G1
	if hA == 0 {
		goto bG
	}
	aY = bN
	dC = bO
bH:
	hB = m.G1
	if hB != 0 {
		goto bI
	}
	bP = aW + 12
bJ:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(bH == 1) != 0 {
		goto bK
	}
	dD = aY
bL:
	hF = m.G1
	if hF == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hP = m.G1
	if hP == 1 {
		n = aT
		o = Z
		p = g
		q = L
		r = K
		s = c
		t = V
		u = W
		v = X
		w = Y
		x = k
		y = l
		z = 4
		goto a
	}
	bQ = dH
	goto bv
bw:
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg - 16
	hh = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = *(*int32)(unsafe.Add(a, uint32(aU)))
	hj = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	hk = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	bG = hi
	dp = hj
	dq = hl
	dr = hk
	goto bx
n:
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = dG
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 4
	hL = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = dE
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = dF
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(a1)+12)) = bJ
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 16
	dH = 0
	goto m
by:
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp - 4
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	bH = hs
	goto bz
bA:
	hu = m.G0
	ds = 16
	aV = hu - ds
	m.G0 = aV
	bI = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = bI
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bG
	hv = *(*int32)(unsafe.Add(a, uint32(bI+8)))
	dt = *(*int32)(unsafe.Add(a, uint32(hv+ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = du & 2147418113
	ab = dt
	ac = dv
	dw = base.B2i32(dv == 858980353)
	bJ = bI
	aW = aV
	dx = du
	goto bB
bC:
	if dw != 0 {
		as = ab
		at = ac
		goto b
	}
	if ac == 1145307137 {
		as = ab
		at = ac
		goto b
	}
	if dx&2 == 0 {
		goto bN
	}
	aX = ab
	ar = ac
bO:
	if ar == 858980353 {
		as = aX
		at = ar
		goto b
	}
	bL = base.B2i32(ar == 1145307137)
	if ar == 1145307137 {
		as = aX
		at = bL
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aX-4)))
	if bM != 0 {
		aY = bM
		dC = bL
		goto bH
	}
	as = bM
	at = bL
b:
	bN = as
	bO = at
	goto bD
bN:
	dy = ab
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = *(*int32)(unsafe.Add(a, uint32(dy-4)))
	bK = hx & -4
	dz = *(*int32)(unsafe.Add(a, uint32(bK)))
	if dz&2 == 0 {
		dy = bK
		goto bP
	}
	aX = bK
	ar = dz & 2147418113
	goto bO
bE:
	dB = 0
	m.StepsLeft = b - 1
	Fn10759(m, 25235016, 2, dB)
	a = m.M
	b = m.StepsLeft
	hz = m.G1
	if hz == 1 {
		dE = bN
		dF = bO
		dG = dB
		goto n
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	bP = dC
	goto bJ
bK:
	aZ = 1
	a0 = 0
	m.StepsLeft = b - 1
	hD = Fn10970(m, bJ, aY, aZ, bP, a0, a0, a0, a0, aZ)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == aZ {
		dE = aY
		dF = bP
		dG = aZ
		goto n
	}
	dD = hD
	goto bL
bM:
	m.G0 = aW + 16
	dH = dD
	goto m
ab:
	a2 = bR
	goto ac
ad:
	if a2 != 0 {
		bT = a2
		goto ah
	}
	if k != 0 {
		goto bQ
	}
	hT = *(*int32)(unsafe.Add(a, uint32(g+20)))
	dI = hT
bR:
	hU = *(*int32)(unsafe.Add(a, uint32(dI)))
	a3 = hU
	goto ae
bQ:
	dI = g + 12
	goto bR
af:
	m.StepsLeft = b - 1
	hW = Fn10971(m, a3)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		n = a3
		o = Z
		p = g
		q = L
		r = K
		s = c
		t = V
		u = W
		v = X
		w = Y
		x = k
		y = l
		z = 5
		goto a
	}
	bS = hW
	goto ag
ai:
	j = 0
	h0 = m.G1
	if h0 == 2 {
		goto bS
	}
	bU = j
	bV = j
	dJ = j
	dK = j
	dL = j
bT:
	ia = m.G1
	if ia == 2 {
		goto bU
	}
	bW = j
bV:
	ii = m.G1
	if ii == 0 {
		goto bW
	}
	dQ = j
	ad = dJ
	bZ = dK
	b0 = j
	b1 = dL
	dR = j
bX:
	il = m.G1
	if il == 0 {
		goto bY
	}
	b5 = ad
bZ:
	in = m.G1
	dU = 0
	if base.B2i32(in == dU)|base.B2i32(bW == dU) != 0 {
		goto b0
	}
b1:
	ip = m.G1
	if ip == 0 {
		goto b2
	}
	a5 = b5
b3:
	iq = m.G1
	if base.B2i32(iq == 0)|base.B2i32(bW == 1) != 0 {
		goto b4
	}
	dX = a5
b5:
	it = m.G1
	if it == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iD = m.G1
	if iD == 1 {
		n = bT
		o = Z
		p = g
		q = L
		r = K
		s = c
		t = V
		u = W
		v = X
		w = Y
		x = k
		y = l
		z = 6
		goto a
	}
	d1 = d0
	goto aj
bS:
	h1 = m.G2
	h2 = m.G2
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(h1))) = h3 - 20
	h4 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(h4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(au)))
	h6 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(au)+12))
	h9 = *(*int32)(unsafe.Add(a, uint32(au)+16))
	bU = h5
	bV = h6
	dJ = h7
	dK = h9
	dL = h8
	goto bT
p:
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = dZ
	iw = m.G2
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iw))) = iy + 4
	iz = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = bU
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bV
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = dY
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = b1
	*(*int32)(unsafe.Add(a, uint32(ax)+16)) = bZ
	iA = m.G2
	iB = m.G2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iC + 20
	d0 = 0
	goto o
bU:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 4
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	bW = ih
	goto bV
bW:
	ij = m.G0
	dM = 16
	bX = ij - dM
	m.G0 = bX
	bY = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = bY
	ik = *(*int32)(unsafe.Add(a, uint32(bY+8)))
	dN = *(*int32)(unsafe.Add(a, uint32(ik+dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = dO & 2147418113
	dQ = base.B2i32(dP == 858980353)
	ad = dN
	bZ = bY
	b0 = dP
	b1 = bX
	dR = dO
	goto bX
bY:
	if dQ != 0 {
		av = ad
		goto c
	}
	if b0 == 1145307137 {
		av = ad
		goto c
	}
	if dR&2 == 0 {
		goto b7
	}
	a4 = ad
	b3 = b0
b8:
	if b3 == 858980353 {
		av = a4
		goto c
	}
	if b3 == 1145307137 {
		av = a4
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(a4-4)))
	if b4 != 0 {
		a5 = b4
		goto b3
	}
	av = b4
c:
	b5 = av
	goto bZ
b7:
	dS = ad
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	im = *(*int32)(unsafe.Add(a, uint32(dS-4)))
	b2 = im & -4
	dT = *(*int32)(unsafe.Add(a, uint32(b2)))
	if dT&2 == 0 {
		dS = b2
		goto b9
	}
	a4 = b2
	b3 = dT & 2147418113
	goto b8
b0:
	dV = 0
	m.StepsLeft = b - 1
	Fn10759(m, 25235016, 2, dV)
	a = m.M
	b = m.StepsLeft
	io = m.G1
	if io == 1 {
		dY = b5
		dZ = dV
		goto p
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	aw = 0
	m.StepsLeft = b - 1
	ir = Fn10970(m, bZ, a5, bU, bV, aw, aw, aw, aw, aw)
	a = m.M
	b = m.StepsLeft
	dW = 1
	is = m.G1
	if is == dW {
		dY = a5
		dZ = dW
		goto p
	}
	dX = ir
	goto b5
b6:
	m.G0 = b1 + 16
	d0 = dX
	goto o
ak:
	d2 = L + 4
	b6 = Z - 1
	if b6 != 0 {
		dh = ay
		Z = b6
		di = g
		L = d2
		dj = k
		dk = l
		goto W
	}
	b7 = b6
	d3 = d2
	goto al
am:
	bB = ay
	aQ = b7
	c8 = g
	J = K
	bC = K
	c9 = k
	da = l
	goto g
ao:
	ef = 0
	iH = m.G1
	if iH == 2 {
		goto ca
	}
	a7 = a6
	b9 = ef
	ca = 1
cb:
	iP = m.G1
	if iP == 2 {
		goto cc
	}
	cb = ef
cd:
	iW = m.G1
	eg = 0
	if base.B2i32(iW == eg)|base.B2i32(cb == eg) != 0 {
		goto ce
	}
	cc = a7
cf:
	iZ = m.G1
	if base.B2i32(iZ == 0)|base.B2i32(cb == 1) != 0 {
		goto cg
	}
ch:
	i1 = m.G1
	if i1 == 0 {
		goto ci
	}
cj:
	jb = m.G1
	if jb == 1 {
		n = a6
		o = d4
		p = d5
		q = d6
		r = d7
		s = d8
		t = d9
		u = ea
		v = eb
		w = ec
		x = ed
		y = ee
		z = 7
		goto a
	}
	goto ap
ca:
	iI = m.G2
	iJ = m.G2
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iK - 12
	iL = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(iL)))
	iM = *(*int32)(unsafe.Add(a, uint32(b8)))
	iN = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	iO = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	a7 = iM
	b9 = iN
	ca = iO
	goto cb
q:
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = ej
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 4
	i7 = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ei
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(cd)+8)) = ca
	i8 = m.G2
	i9 = m.G2
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = ja + 12
	goto cj
cc:
	iQ = m.G2
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = iS - 4
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	cb = iV
	goto cd
ce:
	m.StepsLeft = b - 1
	iX = Fn10738(m, a7, b9, ca)
	a = m.M
	b = m.StepsLeft
	iY = m.G1
	if iY == 1 {
		ei = a7
		ej = 0
		goto q
	}
	cc = iX
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn5150(m, cc)
	a = m.M
	b = m.StepsLeft
	eh = 1
	i0 = m.G1
	if i0 == eh {
		ei = cc
		ej = eh
		goto q
	}
	goto ch
ci:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.StepsLeft = b
	return ce
}
func Fn4700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, cL, cM, cN, cO, cP, y, cQ, cR, cS, cT, cU, cV, cW, K, w int32
	var k, x, bD, t, E, cX, cY, cZ, c0, c1, c2, c3, h, c4, L, c5 int32
	var c6, bE, aK, c7, c8, c9, da, db, aa, dc, dd, de, df, z, ab, bF int32
	var aL, dg, dh, di, dj, dk, dl, dm, aM, dn, do, ac, dp, bG, dq, dr int32
	var u, ds, aN, dt, du, bH, dv, dw, bI, dx, bJ, bK, bL, dy, dz, dA int32
	var dB, dC, dD, ad, dE, dF, dG, aO, dH, F, dI, bM, ae, dJ, G, dK int32
	var dL, dM, dN, dO, af, dP, dQ, dR, dS, aP, bN, bO, bP, dT, dU, dV int32
	var dW, dX, dY, dZ, aQ, d0, d1, bQ, ag, aR, d2, bR, bS, bT, H, I int32
	var bU, aS, ah, bV, d3, bW, d4, aT, bX, ai, N, aU, aV, O, P, aW int32
	var aX, d5, bY, bZ, d6, d7, aj, b0, d8, aY, d9, ak, al, ea, eb, b1 int32
	var ec, b2, b3, b4, ed, ee, ef, eg, eh, ei, am, ej, ek, el, b5, b6 int32
	var em, aZ, en, an, a0, b7, eo, ep, Q, eq, er, es, a1, et, ao, ap int32
	var aq, eu, v, ev, ew, ex, ey, ez, R, eA, eB, eC, eD, eE, a2, a3 int32
	var b8, b9, ca, eF, eG, eH, eI, eJ, eK, eL, a4, eM, eN, cb, a5, a6 int32
	var eO, cc, cd, ce, cf, J, a7, a8, a9, cg, eP, ch, eQ, ba, ci, ar int32
	var bb, bc, S, bd, eR, cj, ck, eS, eT, as, eU, T, eV, cl, eW, cm int32
	var eX, cn, co, eY, eZ, e0, e1, e2, e3, U, e4, e5, e6, cp, e7, cq int32
	var be, c, e, e8, cr, cs, bf, i, V, e9, at, fa, bg, bh, fb, fc int32
	var au, fd, d, fe, bi, ff, fg, fh, W, A, fi, fj, X, fk, B, fl int32
	var fm, ct, fn, fo, bj, av, fp, fq, fr, bk, fs, j, cu, ft, fu, cv int32
	var cw, fv, fw, bl, aw, fx, bm, fy, fz, fA, fB, fC, ax, fD, fE, fF int32
	var fG, Y, ay, bn, bo, fH, fI, fJ, fK, fL, fM, fN, az, fO, cx, fP int32
	var fQ, C, fR, aA, fS, cy, cz, bp, fT, fU, cA, fV, bq, fW, br, fX int32
	var fY, fZ, bs, bt, bu, bv, f0, f1, f2, f3, f4, f5, aB, f6, f7, f8 int32
	var bw, f9, bx, ga, f, g, gb, gc, gd, ge, gf, gg, aC, gh, gi, gj int32
	var gk, aD, by, bz, bA, gl, gm, gn, gp, gq, gr, gs, gt, cB, cC, gu int32
	var gv, cD, gw, gx, gy, gz, gA, gB, gC, aE, gD, gE, gF, cE, gG, aF int32
	var gH, gI, aG, gJ, gK, gL, cF, Z, bB, gM, gN, cG, cH, bC, aH, gO int32
	var aI, gP, gQ, gR, gS, cI, cJ, cK, gT, gU, gV, l, n, o, p, q int32
	var r, s, gW, gX, gY, gZ, g0, g1, D, g2, g3, g4 int32
	aJ = 0
	cL = m.G1
	if cL == 2 {
		goto v
	}
	K = l0
	w = l1
	k = l2
	x = l3
	bD = l4
	t = aJ
	E = aJ
w:
	cX = m.G1
	if cX == 2 {
		goto x
	}
	h = aJ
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
	ae = K
G:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(h == 1) != 0 {
		goto H
	}
	aZ = k
I:
	en = m.G1
	if en == 0 {
		be = ae
		c = aZ
		e = F
		goto k
	}
	an = ae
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
		be = an
		c = a1
		e = Q
		goto k
	}
	ao = an
	ap = a1
	aq = Q
l:
	eu = m.G1
	if base.B2i32(eu == 0)|base.B2i32(h == 3) != 0 {
		goto O
	}
	cq = ap
P:
	be = ao
	c = cq
	e = aq
k:
	e8 = m.G1
	if e8 == 0 {
		goto Q
	}
	bf = be
	i = x
	V = E
R:
	e9 = m.G1
	if e9 == 0 {
		goto S
	}
	at = bf
T:
	fa = m.G1
	if fa == 0 {
		goto U
	}
	bh = at
V:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(h == 4) != 0 {
		goto W
	}
X:
	au = bh
m:
	fd = m.G1
	if fd == 0 {
		goto Y
	}
	d = au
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
	W = t
	A = bi
ad:
	fi = m.G1
	if fi == 0 {
		goto ae
	}
	X = W
af:
	fk = m.G1
	if fk == 0 {
		goto ag
	}
	av = X
ah:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(h == 5) != 0 {
		goto ai
	}
	bk = d
aj:
	fs = m.G1
	if fs == 0 {
		Z = bk
		bB = av
		goto n
	}
	j = bk
	cu = av
ak:
	ft = m.G1
	if ft == 0 {
		goto al
	}
	aw = cu
am:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(h == 6) != 0 {
		goto an
	}
	bx = j
ao:
	ga = m.G1
	if ga == 0 {
		Z = bx
		bB = aw
		goto n
	}
	f = bx
	g = aw
a:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(h == 7) != 0 {
		goto ap
	}
	aF = f
aq:
	gH = m.G1
	if gH == 0 {
		goto ar
	}
	aG = g
as:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(h == 8) != 0 {
		goto at
	}
	cF = aF
au:
	Z = cF
	bB = aG
n:
	gM = m.G1
	if gM == 0 {
		goto av
	}
	cG = Z
aw:
	cH = cG
	bC = bB
	aH = A
ax:
	gO = m.G1
	if gO == 0 {
		goto ay
	}
	aI = cH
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
	cI = aI
	cJ = bC
	cK = aH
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
		ao = K
		ap = k
		aq = L
		goto l
	case 1:
		an = K
		a0 = k
		b7 = L
		goto J
	default:
	}
	goto C
D:
	aK = 0
	c7 = m.G1
	if c7 == 2 {
		goto aI
	}
	z = k
	ab = x
	bF = aK
	aL = aK
aJ:
	dg = m.G1
	if dg == 2 {
		goto aK
	}
	aM = aK
aL:
	dn = m.G1
	if dn == 0 {
		goto aM
	}
	ac = bF
aN:
	dp = m.G1
	bG = 0
	if base.B2i32(dp == bG)|base.B2i32(aM == bG) != 0 {
		goto aO
	}
	u = ac
aP:
	ds = m.G1
	if ds != 0 {
		goto aQ
	}
	aN = base.B2i32(z <= 0)
aR:
	dt = m.G1
	if dt == 0 {
		goto aS
	}
aT:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(aM == 1) != 0 {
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
	F = aO
	goto E
aI:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(aa)))
	dd = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	de = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	df = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	z = dc
	ab = df
	bF = dd
	aL = de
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
	ad = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = z
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bK
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 16
	aO = 0
	goto h
aK:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	aM = dm
	goto aL
aM:
	do = *(*int32)(unsafe.Add(a, _consts[50]))
	ac = do
	goto aN
aO:
	m.StepsLeft = b - 1
	dq = Fn3907(m, ac, z)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		bJ = ac
		bK = aL
		bL = 0
		goto o
	}
	u = dq
	goto aP
aQ:
	aN = aL
	goto aR
aS:
	if aN != 0 {
		goto g
	}
	if ab == 0 {
		goto g
	}
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn3911(m, u, 0, z, ab, u)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dv = m.G1
	if dv == bH {
		bJ = u
		bK = aN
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
	aO = u
	goto h
aX:
	aO = u
	goto h
F:
	bM = base.B2i32(k < 2)
	if k < 2 {
		ao = bM
		ap = k
		aq = F
		goto l
	}
	ae = bM
	goto G
H:
	G = 0
	dK = m.G1
	if dK == 2 {
		goto aY
	}
	aP = F
	bN = G
	bO = G
	bP = G
aZ:
	dT = m.G1
	if dT == 2 {
		goto a0
	}
	aQ = G
a1:
	d0 = m.G1
	if d0 == 0 {
		goto a2
	}
	H = aP
	I = bN
	bU = G
	aS = bO
	ah = bP
	bV = G
a3:
	d3 = m.G1
	if d3 == 0 {
		goto a4
	}
	aW = H
	aX = I
a5:
	d5 = m.G1
	bY = 0
	if base.B2i32(d5 == bY)|base.B2i32(aQ == bY) != 0 {
		goto a6
	}
a7:
	d7 = m.G1
	if d7 == 0 {
		goto a8
	}
	aj = aW
	b0 = aX
a9:
	d8 = m.G1
	if d8 != 0 {
		goto ba
	}
	aY = ah + 12
bb:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(aQ == 1) != 0 {
		goto bc
	}
	b1 = aj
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
		l = ae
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
	af = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(af)))
	dQ = *(*int32)(unsafe.Add(a, uint32(af)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(af)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(af)+12))
	aP = dP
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
	am = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(am))) = b2
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = b3
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = aS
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
	aQ = dZ
	goto a1
a2:
	d1 = m.G0
	bQ = 16
	ag = d1 - bQ
	m.G0 = ag
	aR = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = aR
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aP
	d2 = *(*int32)(unsafe.Add(a, uint32(aR+8)))
	bR = *(*int32)(unsafe.Add(a, uint32(d2+bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = bS & 2147418113
	H = bR
	I = bT
	bU = base.B2i32(bT == 858980353)
	aS = aR
	ah = ag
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
	ai = H
	N = I
bg:
	if N == 858980353 {
		O = ai
		P = N
		goto d
	}
	aU = base.B2i32(N == 1145307137)
	if N == 1145307137 {
		O = ai
		P = aU
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ai-4)))
	if aV != 0 {
		aj = aV
		b0 = aU
		goto a9
	}
	O = aV
	P = aU
d:
	aW = O
	aX = P
	goto a5
bf:
	bW = H
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(bW-4)))
	aT = d4 & -4
	bX = *(*int32)(unsafe.Add(a, uint32(aT)))
	if bX&2 == 0 {
		bW = aT
		goto bh
	}
	ai = aT
	N = bX & 2147418113
	goto bg
a6:
	bZ = 0
	m.StepsLeft = b - 1
	Fn10759(m, 25235016, 2, bZ)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		b2 = aW
		b3 = aX
		b4 = bZ
		goto q
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	aY = b0
	goto bb
bc:
	ak = 1
	al = 0
	m.StepsLeft = b - 1
	ea = Fn10970(m, aS, aj, ak, aY, al, al, al, al, ak)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == ak {
		b2 = aj
		b3 = aY
		b4 = ak
		goto q
	}
	b1 = ea
	goto bd
be:
	m.G0 = ah + 16
	b5 = b1
	goto p
K:
	ep = *(*int32)(unsafe.Add(a, uint32(x)))
	Q = ep
	goto L
M:
	m.StepsLeft = b - 1
	er = Fn10971(m, Q)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		l = an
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
	as = bd
bt:
	eU = m.G1
	if base.B2i32(eU == 0)|base.B2i32(a4 == 1) != 0 {
		goto bu
	}
	cm = as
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
		l = ao
		n = ap
		o = x
		p = aq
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
	U = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(U))) = a2
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = a3
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = a7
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
	a6 = *(*int32)(unsafe.Add(a, _consts[51]))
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
	ar = J
	bb = a8
by:
	if bb == 858980353 {
		S = ar
		goto e
	}
	if bb == 1145307137 {
		S = ar
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ar-4)))
	if bc != 0 {
		as = bc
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
	ar = ba
	bb = ci & 2147418113
	goto by
bq:
	ck = 0
	m.StepsLeft = b - 1
	Fn10759(m, 25235016, 2, ck)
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
	T = 0
	m.StepsLeft = b - 1
	eV = Fn10970(m, a7, as, a2, a3, T, T, T, T, T)
	a = m.M
	b = m.StepsLeft
	cl = 1
	eW = m.G1
	if eW == cl {
		cn = as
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
	V = base.B2i32(cs != 10)
	goto R
S:
	if V != 0 {
		d = bf
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	at = base.B2i32(c == 0)
	goto T
U:
	if at != 0 {
		au = at
		goto m
	}
	bg = c & 3
	if bg != 0 {
		au = bg
		goto m
	}
	bh = bg
	goto V
W:
	m.StepsLeft = b - 1
	Fn5546(m, w, c)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		l = bh
		n = c
		o = i
		p = e
		q = t
		r = V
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
		cI = au
		cJ = t
		cK = V
		goto aF
	}
	goto c
aa:
	bi = V
	goto ab
ac:
	if bi != 0 {
		goto t
	}
	fg = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if fg&1 != 0 {
		goto t
	}
	fh = base.B2i32(c <= d)
	if c <= d {
		goto c
	}
	cH = fh
	bC = t
	aH = c & 3
	goto ax
t:
	W = base.B2i32(c == 0)
	A = c & 3
	goto ad
ae:
	if W != 0 {
		f = d
		g = W
		goto a
	}
	if A != 0 {
		f = d
		g = W
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c)))
	X = fj&31 - 4
	goto af
ag:
	switch X {
	case 0:
		j = d
		cu = X
		goto ak
	case 1:
	default:
		f = d
		g = X
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+4)))
	fl = *(*int32)(unsafe.Add(a, _consts[4]))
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
	fo = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	bj = fo & 4
	if bj != 0 {
		f = d
		g = bj
		goto a
	}
	av = bj
	goto ah
ai:
	m.StepsLeft = b - 1
	fq = Fn9555(m, c, d)
	a = m.M
	b = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		l = d
		n = c
		o = i
		p = e
		q = av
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
	fw = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	bl = fw & 2
	if bl != 0 {
		f = j
		g = bl
		goto a
	}
	aw = bl
	goto am
an:
	bm = 0
	fy = m.G1
	if fy == 2 {
		goto bA
	}
	Y = c
	ay = j
	bn = bm
	bo = bm
bB:
	fH = m.G1
	if fH == 2 {
		goto bC
	}
	az = bm
bD:
	fO = m.G1
	cx = 0
	if base.B2i32(fO == cx)|base.B2i32(az == cx) != 0 {
		goto bE
	}
	C = bn
bF:
	fR = m.G1
	if fR != 0 {
		goto bG
	}
	aA = base.B2i32(C == 2)
bH:
	fS = m.G1
	if fS == 0 {
		goto bI
	}
	bp = Y
bJ:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(az == 1) != 0 {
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
	if base.B2i32(fX == 0)|base.B2i32(az == 2) != 0 {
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
		q = aw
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
	ax = *(*int32)(unsafe.Add(a, uint32(fC)))
	fD = *(*int32)(unsafe.Add(a, uint32(ax)))
	fE = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	fG = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	Y = fD
	ay = fG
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
	aB = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bs
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = bu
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
	az = fN
	goto bD
bE:
	m.StepsLeft = b - 1
	fP = Fn7345(m, Y, ay)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		bs = Y
		bt = bn
		bu = bo
		bv = 0
		goto j
	}
	C = fP
	goto bF
bG:
	aA = bo
	goto bH
bI:
	if aA != 0 {
		br = Y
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
	fU = Fn7346(m, C)
	a = m.M
	b = m.StepsLeft
	cA = 1
	fV = m.G1
	if fV == cA {
		bs = bp
		bt = C
		bu = aA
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
	Fn4399(m, br, ay, 25239754)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		bs = br
		bt = C
		bu = aA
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
	aD = c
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
	cD = aD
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
	aF = cE
	goto aq
bR:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 16
	gg = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(aC)))
	gi = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aD = gh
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
	aE = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = bA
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
	gu = Fn10805(m, aD, by, bz, bA, cC)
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
	aG = gI
	goto as
at:
	m.StepsLeft = b - 1
	gK = Fn4132(m, aF, c, aG)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		l = aF
		n = c
		o = i
		p = e
		q = aG
		r = A
		s = 8
		goto b
	}
	cF = gK
	goto au
av:
	gN = base.B2i32(Z <= 0)
	if Z <= 0 {
		goto c
	}
	cG = gN
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	aI = base.B2i32(c == 0)
	goto az
aA:
	if aI != 0 {
		goto f
	}
	if aH != 0 {
		goto f
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn5546(m, w, c)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		l = aI
		n = c
		o = i
		p = e
		q = bC
		r = aH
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
	Fn5546(m, w, e)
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
func Fn4711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, cP, cQ, cR, cS, cT, d, cU, cV, cW, cX, cY, cZ, c0, c1, c2 int32
	var c3, c4, c5, bu, L, A, v, aI, N, bv, bw, bx, by, O, P, c6 int32
	var c7, c8, c9, da, db, dc, f, dd, de, aJ, df, ad, bz, bA, bB, dg int32
	var aK, B, aL, Q, R, C, ae, dh, bC, bD, di, dj, dk, dl, dm, bE int32
	var dn, do, af, bF, dp, dq, dr, ds, dt, du, dv, bG, dw, dx, aM, dy int32
	var bH, dz, dA, bI, dB, dC, dD, dE, dF, dG, dH, bJ, dI, dJ, dK, bK int32
	var dL, c, dM, ag, dN, dO, dP, aN, dQ, dR, dS, dT, dU, ah, dV, dW int32
	var dX, dY, w, ai, bL, aO, dZ, d0, d1, d2, d3, d4, d5, aP, d6, d7 int32
	var aj, d8, bM, d9, ea, g, eb, aQ, ec, ed, bN, ee, ef, bO, eg, bP int32
	var bQ, bR, eh, ei, ej, ek, el, em, ak, en, eo, ep, aR, bS, eq, bT int32
	var S, er, aS, es, et, eu, bU, bV, x, y, z, h, T, bW, bX, ev int32
	var bY, aT, D, ew, bZ, ex, ey, b0, b1, b2, al, E, F, ez, b3, b4 int32
	var eA, aU, U, G, i, eB, b5, eC, H, eD, eE, eF, eG, eH, am, eI int32
	var eJ, eK, eL, aV, b6, b7, b8, eM, eN, eO, eP, eQ, eR, eS, aW, eT int32
	var eU, b9, an, aX, eV, ca, cb, cc, I, J, cd, aY, ao, ce, eW, cf int32
	var eX, aZ, cg, ap, V, a0, a1, W, X, a2, a3, eY, ch, ci, eZ, e0 int32
	var aq, cj, e1, a4, e2, ar, as, e3, e4, ck, e5, cl, cm, cn, e6, e7 int32
	var e8, e9, fa, fb, at, fc, fd, fe, co, ff, a5, fg, cp, fh, au, fi int32
	var fj, a6, fk, av, aw, fl, fm, fn, a7, fo, a8, ax, fp, j, fq, fr int32
	var fs, ft, fu, Y, fv, fw, fx, fy, fz, a9, ba, cq, cr, cs, fA, fB int32
	var fC, fD, fE, fF, fG, bb, fH, fI, ct, bc, bd, fJ, cu, cv, cw, cx int32
	var K, be, bf, bg, cy, fK, cz, fL, bh, cA, ay, bi, bj, Z, bk, fM int32
	var cB, cC, fN, fO, az, fP, aa, fQ, cD, fR, cE, fS, cF, cG, fT, fU int32
	var fV, fW, fX, fY, ab, fZ, f0, f1, cH, f2, bl, f3, bm, bn, bo, f4 int32
	var f5, f6, cI, aA, aB, aC, f7, aD, aE, ac, aF, bp, f8, aG, cJ, cK int32
	var cL, bq, f9, cM, cN, ga, br, bs, aH, bt, gb, gc, gd, cO, ge, l int32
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
	aI = l4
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
	aL = L
	Q = bv
	R = bw
	C = bx
	ae = by
u:
	dh = m.G1
	bC = 0
	if base.B2i32(dh == bC)|base.B2i32(f == bC) != 0 {
		goto v
	}
	c = aI
w:
	dM = m.G1
	if dM != 0 {
		goto x
	}
	ag = 2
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
	bT = ag
C:
	S = bT
g:
	er = m.G1
	if er != 0 {
		goto D
	}
	aS = 0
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
	T = aS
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
	aT = bW
	D = bX
L:
	ew = m.G1
	if ew == 0 {
		goto M
	}
	al = z
	E = aT
	F = D
N:
	ez = m.G1
	if ez == 0 {
		goto O
	}
	U = al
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
	au = base.B2i32(G != 1)
V:
	fi = m.G1
	if fi == 0 {
		goto W
	}
	av = au
	aw = G
X:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(f == 4) != 0 {
		goto Y
	}
	a7 = av
Z:
	fo = m.G1
	if fo == 0 {
		aA = a7
		aB = aw
		aC = i
		goto d
	}
	a8 = a7
	ax = aw
aa:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
	bl = a8
ac:
	f3 = m.G1
	if f3 == 0 {
		aA = bl
		aB = ax
		aC = i
		goto d
	}
	bm = bl
	bn = ax
	bo = i
ad:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(f == 6) != 0 {
		goto ae
	}
	cI = bm
af:
	aA = cI
	aB = bn
	aC = bo
d:
	f7 = m.G1
	if f7 == 0 {
		goto ag
	}
	aD = aA
	aE = aB
	ac = aC
	aF = E
	bp = F
h:
	f8 = m.G1
	if f8 == 0 {
		goto ah
	}
	aH = aF
	bt = bp
ai:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(f == 7) != 0 {
		goto aj
	}
	cO = aH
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
	aI = cX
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
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ae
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
	aJ = de - 16
	m.G0 = aJ
	df = *(*int32)(unsafe.Add(a, uint32(L+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(L+8)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+12)) = ad
	bz = L + 12
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bA + 1
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bB&8192 != 0 {
		goto am
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	aK = dg
an:
	B = aK + 1
	aL = aK
	Q = aJ
	R = ad
	C = bA
	ae = df
	goto u
am:
	aK = int32(uint32(bB)>>15) & 127
	goto an
v:
	bD = 0
	di = m.G1
	if di == 2 {
		goto ao
	}
	af = B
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
	aM = bF
at:
	dy = m.G1
	bH = 0
	if base.B2i32(dy == bH)|base.B2i32(bG == bH) != 0 {
		goto au
	}
	bI = af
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
		n = aL
		o = A
		p = v
		q = aI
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
	af = dn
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
	*(*int32)(unsafe.Add(a, uint32(bJ))) = af
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aM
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
	dx = *(*int32)(unsafe.Add(a, _consts[50]))
	aM = dx
	goto at
au:
	m.StepsLeft = b - 1
	dz = Fn3907(m, aM, af)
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
	ag = aL
	goto y
z:
	switch A {
	case 0:
		S = ag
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
	aN = 0
	dQ = m.G1
	if dQ == 2 {
		goto az
	}
	w = A
	ai = v
	bL = aN
	aO = aN
aA:
	dZ = m.G1
	if dZ == 2 {
		goto aB
	}
	aP = aN
aC:
	d6 = m.G1
	if d6 == 0 {
		goto aD
	}
	aj = bL
aE:
	d8 = m.G1
	bM = 0
	if base.B2i32(d8 == bM)|base.B2i32(aP == bM) != 0 {
		goto aF
	}
	g = aj
aG:
	eb = m.G1
	if eb != 0 {
		goto aH
	}
	aQ = base.B2i32(w <= 0)
aI:
	ec = m.G1
	if ec == 0 {
		goto aJ
	}
aK:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(aP == 1) != 0 {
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
		n = ag
		o = A
		p = v
		q = c
		r = N
		s = O
		t = P
		u = bS
		goto a
	}
	bT = aR
	goto C
az:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 16
	dU = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(ah)))
	dW = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	w = dV
	ai = dY
	bL = dW
	aO = dX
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
	ak = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = w
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = bQ
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 16
	aR = 0
	goto f
aB:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aP = d5
	goto aC
aD:
	d7 = *(*int32)(unsafe.Add(a, _consts[50]))
	aj = d7
	goto aE
aF:
	m.StepsLeft = b - 1
	d9 = Fn3907(m, aj, w)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		bP = aj
		bQ = aO
		bR = 0
		goto j
	}
	g = d9
	goto aG
aH:
	aQ = aO
	goto aI
aJ:
	if aQ != 0 {
		goto e
	}
	if ai == 0 {
		goto e
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn3911(m, g, 0, w, ai, g)
	a = m.M
	b = m.StepsLeft
	bN = 1
	ee = m.G1
	if ee == bN {
		bP = g
		bQ = aQ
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
	aR = g
	goto f
aO:
	aR = g
	goto f
D:
	aS = A
	goto E
F:
	m.StepsLeft = b - 1
	Fn3924(m, c, 0, S)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		l = B
		n = S
		o = aS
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
	aT = bY & 8192
	D = bY
	goto L
M:
	if aT == 0 {
		goto aP
	}
	b0 = base.B2i32(uint32(h) < uint32(int32(uint32(D)>>15)&127))
	if uint32(h) < uint32(int32(uint32(D)>>15)&127) {
		aD = z
		aE = h
		ac = T
		aF = z
		bp = b0
		goto h
	}
	b1 = z
	b2 = b0
aQ:
	al = base.B2i32(ae != 2)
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
	aD = z
	aE = h
	ac = T
	aF = ey
	bp = D
	goto h
O:
	if al != 0 {
		bm = al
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
	aU = eA
aS:
	U = base.B2i32(aU < 2)
	G = aU
	i = b4
	goto P
aR:
	aU = int32(uint32(b3)>>15) & 127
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
		aA = a5
		aB = G
		aC = i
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
	aV = c
	b6 = H
	b7 = H
	b8 = H
aW:
	eM = m.G1
	if eM == 2 {
		goto aX
	}
	aW = H
aY:
	eT = m.G1
	if eT == 0 {
		goto aZ
	}
	I = aV
	J = b6
	cd = H
	aY = b7
	ao = b8
	ce = H
a0:
	eW = m.G1
	if eW == 0 {
		goto a1
	}
	a2 = I
	a3 = J
a2:
	eY = m.G1
	ch = 0
	if base.B2i32(eY == ch)|base.B2i32(aW == ch) != 0 {
		goto a3
	}
a4:
	e0 = m.G1
	if e0 == 0 {
		goto a5
	}
	aq = a2
	cj = a3
a6:
	e1 = m.G1
	if e1 != 0 {
		goto a7
	}
	a4 = ao + 12
a8:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(aW == 1) != 0 {
		goto a9
	}
	ck = aq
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
	am = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(am)))
	eJ = *(*int32)(unsafe.Add(a, uint32(am)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(am)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(am)+12))
	aV = eI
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
	at = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(at))) = cl
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = aY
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
	aW = eS
	goto aY
aZ:
	eU = m.G0
	b9 = 16
	an = eU - b9
	m.G0 = an
	aX = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = aV
	eV = *(*int32)(unsafe.Add(a, uint32(aX+8)))
	ca = *(*int32)(unsafe.Add(a, uint32(eV+b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = cb & 2147418113
	I = ca
	J = cc
	cd = base.B2i32(cc == 858980353)
	aY = aX
	ao = an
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
	ap = I
	V = J
bd:
	if V == 858980353 {
		W = ap
		X = V
		goto b
	}
	a0 = base.B2i32(V == 1145307137)
	if V == 1145307137 {
		W = ap
		X = a0
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(ap-4)))
	if a1 != 0 {
		aq = a1
		cj = a0
		goto a6
	}
	W = a1
	X = a0
b:
	a2 = W
	a3 = X
	goto a2
bc:
	cf = I
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = *(*int32)(unsafe.Add(a, uint32(cf-4)))
	aZ = eX & -4
	cg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if cg&2 == 0 {
		cf = aZ
		goto be
	}
	ap = aZ
	V = cg & 2147418113
	goto bd
a3:
	ci = 0
	m.StepsLeft = b - 1
	Fn10759(m, 25235016, 2, ci)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		cl = a2
		cm = a3
		cn = ci
		goto l
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	a4 = cj
	goto a8
a9:
	ar = 1
	as = 0
	m.StepsLeft = b - 1
	e3 = Fn10970(m, aY, aq, ar, a4, as, as, as, as, ar)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == ar {
		cl = aq
		cm = a4
		cn = ar
		goto l
	}
	ck = e3
	goto ba
bb:
	m.G0 = ao + 16
	co = ck
	goto k
U:
	au = cp
	goto V
W:
	if au != 0 {
		a8 = au
		ax = G
		goto aa
	}
	if i != 0 {
		goto bf
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c+20)))
	a6 = fj
bg:
	fk = *(*int32)(unsafe.Add(a, uint32(a6)))
	av = fk
	aw = a6
	goto X
bf:
	a6 = c + 12
	goto bg
Y:
	m.StepsLeft = b - 1
	fm = Fn10971(m, av)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		l = av
		n = aw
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
	az = bk
bs:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(bb == 1) != 0 {
		goto bt
	}
	cE = az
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
		n = ax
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
	ab = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = a9
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = be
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
	bd = *(*int32)(unsafe.Add(a, _consts[51]))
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
	ay = K
	bi = bf
bx:
	if bi == 858980353 {
		Z = ay
		goto c
	}
	if bi == 1145307137 {
		Z = ay
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ay-4)))
	if bj != 0 {
		az = bj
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
	ay = bh
	bi = cA & 2147418113
	goto bx
bp:
	cC = 0
	m.StepsLeft = b - 1
	Fn10759(m, 25235016, 2, cC)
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
	aa = 0
	m.StepsLeft = b - 1
	fQ = Fn10970(m, be, az, a9, ba, aa, aa, aa, aa, aa)
	a = m.M
	b = m.StepsLeft
	cD = 1
	fR = m.G1
	if fR == cD {
		cF = az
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
	f5 = Fn3927(m, ae, c)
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
	aG = *(*int32)(unsafe.Add(a, uint32(ac+aF)))
	cJ = *(*int32)(unsafe.Add(a, uint32(aG)))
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
	cN = aG + 12
bA:
	ga = *(*int32)(unsafe.Add(a, uint32(cN+y)))
	br = cM
	bs = ga
o:
	aH = bs
	bt = br
	goto ai
bB:
	f9 = *(*int32)(unsafe.Add(a, uint32(aG+20)))
	cM = cL
	cN = f9
	goto bA
bz:
	cK = *(*int32)(unsafe.Add(a, uint32(aG+12)))
	cL = base.B2i32(C < cK)
	if C < cK {
		goto bB
	}
	br = cL
	bs = 2
	goto o
aj:
	m.StepsLeft = b - 1
	gc = Fn3927(m, c, aH)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		l = aD
		n = aE
		o = ac
		p = aH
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
	z = aD
	h = aE + 1
	T = ac + 4
	bW = cO
	bX = bt
	goto J
}
func Fn5370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, co, cp, cq, cr, cs, g, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, d, I, s, x, y, a9, ba, J, aq, bb, K, L, cF int32
	var cG, cH, cI, cJ, cK, cL, N, cM, cN, cO, O, cP, P, cQ, bc, Q int32
	var cR, ar, t, bd, be, bf, bg, as, bh, bi, bj, at, bk, bl, cS, z int32
	var bm, au, R, av, cT, bn, S, e, cU, T, bo, bp, cV, bq, br, U int32
	var bs, cW, bt, f, aw, ax, cX, u, bu, cY, bv, ay, cZ, bw, v, c0 int32
	var c1, A, B, c2, az, bx, c3, c4, by, V, c5, c6, c7, c8, c9, l int32
	var da, db, dc, dd, de, df, dg, aA, n, aB, aC, bz, bA, bB, dh, di int32
	var dj, dk, dl, dm, dn, bC, do, aD, aE, dp, bD, j, bE, W, bF, dq int32
	var dr, aF, ds, X, bG, bH, dt, aG, Y, du, bI, aH, dv, bJ, dw, dx int32
	var bK, dy, bL, aI, bM, Z, dz, dA, aJ, dB, dC, dD, dE, dF, dG, dH int32
	var o, dI, dJ, dK, bN, dL, bO, C, bP, aK, dM, bQ, bR, aL, bS, bT int32
	var dN, bU, aM, bV, dO, bW, bX, c, aa, D, E, dP, ab, aN, dQ, bY int32
	var bZ, b0, ac, k, dR, dS, aO, dT, w, b1, dU, ad, aP, dV, ae, af int32
	var dW, b2, dX, dY, b3, dZ, b4, aQ, d0, b5, b6, aR, aS, F, d1, b7 int32
	var b8, aT, aU, ag, G, d2, p, ah, b9, ca, cb, aV, ai, aW, aX, cc int32
	var cd, ce, cf, q, r, aj, cg, ch, ci, d3, d4, ak, al, am, d5, cj int32
	var d6, d7, d8, ck, cl, d9, aY, an, ea, cm, aZ, eb, cn, H, ao, ap int32
	var ec, a0, ed, a1, a2, a3, a4, a5, a6, a7, a8, ee, ef, eg, eh, ei int32
	var ej, h, ek, el, em int32
	i = 0
	co = m.G1
	if co == 2 {
		goto l
	}
	d = l0
	I = l1
	s = l2
	x = l3
	y = l4
	a9 = i
	ba = i
	J = i
	aq = i
	bb = i
	K = i
	L = i
m:
	cF = m.G1
	if cF == 2 {
		goto n
	}
	N = i
o:
	cM = m.G1
	if cM == 0 {
		goto p
	}
	R = a9
	av = ba
q:
	cT = m.G1
	if cT == 0 {
		goto r
	}
	S = av
	e = bb
s:
	cU = m.G1
	if cU == 0 {
		goto t
	}
	f = d
	aw = R
	ax = S
u:
	cX = m.G1
	if cX|x == 0 {
		goto v
	}
	c4 = m.G1
	by = 0
	if base.B2i32(c4 == by)|base.B2i32(N == by) != 0 {
		goto w
	}
	bO = aw
x:
	C = bO
	bP = ax
	aK = J
y:
	dM = m.G1
	if dM == 0 {
		goto z
	}
	bR = bP
A:
	aL = C
	bS = bR
	bT = aK
B:
	dN = m.G1
	if dN == 0 {
		goto C
	}
	bW = f
	bX = aL
D:
	c = bW
	aa = bX
	D = bS
	E = bT
c:
	dP = m.G1
	if dP == 0 {
		goto E
	}
	ab = aa
	aN = aq
F:
	dQ = m.G1
	if dQ == 0 {
		goto G
	}
	bY = aN
H:
	bZ = ab
	b0 = D
	ac = E
	k = bY
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = m.G1
	if dR == 0 {
		goto J
	}
	aO = bZ
K:
	dT = m.G1
	if dT == 0 {
		goto L
	}
	ae = aO
	af = b0
M:
	dW = m.G1
	if af != 0 {
		goto N
	}
	b2 = 1
O:
	if b2 != 0 {
		goto P
	}
	aQ = ae
Q:
	d0 = m.G1
	if d0 != 0 {
		goto R
	}
	b5 = aQ + k
S:
	b6 = aQ
	aR = af
	aS = ac
	F = b5
T:
	d1 = m.G1
	if d1 == 0 {
		goto U
	}
	b8 = b6
V:
	aT = b8
	aU = aR
	ag = aS
	G = F
f:
	d2 = m.G1
	if d2 == 0 {
		goto W
	}
	cc = aT
	cd = aU
	ce = ag
	cf = G
	q = K
X:
	r = cc
	aj = cd
	cg = ce
	ch = cf
	ci = L
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = m.G1
	if d3 == 0 {
		goto Z
	}
	ak = cg
	al = ch
	am = ci
aa:
	d5 = m.G1
	cj = 0
	if am&base.B2i32(d5 == cj) == cj {
		goto ab
	}
	cl = ak
ac:
	d9 = m.G1
	if d9 == 0 {
		goto ad
	}
	cm = r
	aZ = aj
ae:
	eb = m.G1
	if eb != 0 {
		goto af
	}
	if aZ == 0 {
		H = c
		ao = q
		ap = q
		goto d
	}
	cn = aZ - c
ag:
	H = c
	ao = q
	ap = cn
d:
	ec = m.G1
	if ec == 0 {
		goto ah
	}
ai:
	a0 = H
g:
	ed = m.G1
	if ed == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 48
	cs = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	cu = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+16))
	cx = *(*int32)(unsafe.Add(a, uint32(g)+20))
	cy = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cz = *(*int32)(unsafe.Add(a, uint32(g)+28))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cB = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cC = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cD = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = ct
	I = cE
	s = cu
	x = cv
	y = cw
	a9 = cx
	ba = cy
	J = cz
	aq = cA
	bb = cB
	K = cC
	L = cD
	goto m
e:
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = a8
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei + 4
	ej = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = a2
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = a3
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = a4
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = a5
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = a6
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = a7
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 48
	m.StepsLeft = b
	return 0
n:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	N = cL
	goto o
p:
	if s != 0 {
		goto ak
	}
	if d&3 == 0 {
		t = d
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cO == 0 {
		goto al
	}
	O = d + 1
	if O&3 == 0 {
		t = O
		goto a
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if cP == 0 {
		z = O
		goto b
	}
	P = d + 2
	if P&3 == 0 {
		t = P
		goto a
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cQ == 0 {
		z = P
		goto b
	}
	bc = 3
	Q = d + bc
	if Q&bc == 0 {
		t = Q
		goto a
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if cR == 0 {
		z = Q
		goto b
	}
	ar = d + 4
	if ar&3 != 0 {
		z = ar
		goto b
	}
	t = ar
a:
	bd = t - 5
	be = t - 4
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = 4
	bg = bd + bf
	as = be + bf
	bh = *(*int32)(unsafe.Add(a, uint32(as)))
	bi = -2139062144
	if (16843008-bh|bh)&bi == bi {
		bd = bg
		be = as
		goto am
	}
	bj = bg
	at = as
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = 1
	bl = bj + bk
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if cS != 0 {
		bj = bl
		at = at + bk
		goto an
	}
	z = bl
b:
	bm = z - d
ao:
	au = bm
ap:
	R = au
	av = base.B2i32(au <= 0)
	goto q
ak:
	cN = *(*int32)(unsafe.Add(a, uint32(s)))
	au = cN
	goto ap
al:
	bm = 0
	goto ao
r:
	if av != 0 {
		a0 = d
		goto g
	}
	bn = d + R
	S = base.B2i32(uint32(bn) <= uint32(d))
	e = bn
	goto s
t:
	if S != 0 {
		U = d
		bs = S
		goto h
	}
	T = d
	bo = R
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	cV = base.B2i32(bp != 47)
	if bp != 47 {
		U = T
		bs = cV
		goto h
	}
	bq = 1
	br = bo - bq
	if br != 0 {
		T = T + bq
		bo = br
		goto aq
	}
ar:
	bt = 1
	H = e - bt
	ao = -1
	ap = bt
	goto d
as:
	f = U
	aw = cW
	ax = bs
	goto u
h:
	cW = base.B2i32(U != e)
	if U != e {
		goto as
	}
	goto ar
v:
	u = e - 1
	bu = J
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = base.B2i32(uint32(u) < uint32(f))
	if uint32(u) < uint32(f) {
		c = f
		aa = u
		D = cY
		E = bu
		goto c
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ay = u - 1
	cZ = base.B2i32(bv == 47)
	if bv == 47 {
		u = ay
		bu = ay
		goto at
	}
	bw = cZ
	v = ay
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = base.B2i32(uint32(v) < uint32(f))
	if uint32(v) < uint32(f) {
		c = f
		aa = c0
		D = bw
		E = v
		goto c
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	A = v - 1
	if c1 != 47 {
		bw = A
		v = A
		goto au
	}
	B = A + 1
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = base.B2i32(uint32(B) <= uint32(f))
	if uint32(B) <= uint32(f) {
		C = B
		bP = c2
		aK = A
		goto y
	}
	az = B - 1
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	c3 = base.B2i32(bx == 47)
	if bx == 47 {
		B = az
		goto av
	}
	aL = az + 1
	bS = c3
	bT = A
	goto B
w:
	V = 0
	c5 = m.G1
	if c5 == 2 {
		goto aw
	}
	aA = f
	n = e
	aB = 1
	aC = y
	bz = V
	bA = V
	bB = V
ax:
	dh = m.G1
	if dh == 2 {
		goto ay
	}
	bC = V
az:
	do = m.G1
	if do == 0 {
		goto aA
	}
	aD = bz
	aE = bA
aB:
	dp = m.G1
	if dp == 0 {
		goto aC
	}
	bD = aE
aD:
	j = aA
	bE = aD
	W = bD
	bF = bB
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dq = m.G1
	if dq == 0 {
		goto aF
	}
	aF = bE
aG:
	ds = m.G1
	if ds == 0 {
		goto aH
	}
	aG = aF
	Y = bF
aI:
	du = m.G1
	if Y != 0 {
		goto aJ
	}
	bI = 1
aK:
	aH = 0
	dv = m.G1
	if base.B2i32(dv == aH)|base.B2i32(bC == aH) != 0 {
		goto aL
	}
	bJ = aH
aM:
	if bJ != 0 {
		goto aN
	}
	bK = aG
aO:
	dy = m.G1
	if dy != 0 {
		goto aP
	}
	bL = bK + j
aQ:
	aI = W
	bM = Y
	Z = bL
aR:
	dz = m.G1
	if dz == 0 {
		goto aS
	}
aT:
	aJ = aI
i:
	dB = m.G1
	if dB == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dL = m.G1
	if dL == 1 {
		a1 = f
		a2 = aw
		a3 = ax
		a4 = J
		a5 = aq
		a6 = K
		a7 = L
		a8 = 0
		goto e
	}
	bO = bN
	goto x
aw:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 28
	c9 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(l)))
	db = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(l)+16))
	de = *(*int32)(unsafe.Add(a, uint32(l)+20))
	df = *(*int32)(unsafe.Add(a, uint32(l)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aA = da
	n = dg
	aB = db
	aC = dc
	bz = dd
	bA = de
	bB = df
	goto ax
aV:
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = 0
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 4
	dH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = Y
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 28
	bN = 0
	goto j
ay:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bC = dn
	goto az
aA:
	aD = base.B2i32(uint32(n) <= uint32(aA))
	aE = 0
	goto aB
aC:
	if aD != 0 {
		aJ = aE
		goto i
	}
	bD = 0
	goto aD
aF:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	aF = base.B2i32(dr != 47)
	goto aG
aH:
	if aF != 0 {
		aG = 1
		Y = base.B2i32(aB == 0)
		goto aI
	}
	X = j + 1
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(n) <= uint32(X) {
		aJ = W
		goto i
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	bH = X + 1
	dt = base.B2i32(bG == 47)
	if bG == 47 {
		X = bH
		goto aW
	}
	aI = j
	bM = dt
	Z = bH - 1
	goto aR
aJ:
	bI = du
	goto aK
aL:
	bJ = bI
	goto aM
aN:
	m.StepsLeft = b - 1
	dw = Fn4547(m, j, n, aC)
	a = m.M
	b = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		goto aV
	}
	bK = dw
	goto aO
aP:
	bL = j
	goto aQ
aS:
	dA = base.B2i32(uint32(Z) < uint32(n))
	if uint32(Z) < uint32(n) {
		j = Z
		bE = dA
		W = aI
		bF = bM
		goto aE
	}
	goto aT
aU:
	bN = aJ
	goto j
z:
	bQ = base.B2i32(C == 0)
	if C == 0 {
		c = f
		aa = C
		D = bQ
		E = aK
		goto c
	}
	bR = bQ
	goto A
C:
	bU = aL - 1
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = bU + 1
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	dO = base.B2i32(bV == 47)
	if bV == 47 {
		bU = aM
		goto aX
	}
	bW = aM
	bX = dO
	goto D
E:
	ab = base.B2i32(uint32(e) <= uint32(c))
	aN = c
	goto F
G:
	if ab != 0 {
		aT = ab
		aU = D
		ag = E
		G = aN
		goto f
	}
	bY = c
	goto H
J:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aO = base.B2i32(dS != 47)
	goto K
L:
	if aO != 0 {
		ae = 1
		af = base.B2i32(x == 0)
		goto M
	}
	w = k + 1
	b1 = ac
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = base.B2i32(uint32(e) <= uint32(w))
	if uint32(e) <= uint32(w) {
		aT = w
		aU = dU
		ag = b1
		G = k
		goto f
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aP = w + 1
	dV = base.B2i32(ad == 47)
	if ad == 47 {
		w = aP
		b1 = ad
		goto aY
	}
	b6 = aP
	aR = dV
	aS = ad
	F = aP - 1
	goto T
N:
	b2 = dW
	goto O
P:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(N == 1) != 0 {
		goto aZ
	}
	b4 = ae
a0:
	aQ = b4
	goto Q
aZ:
	m.StepsLeft = b - 1
	dY = Fn4547(m, k, e, y)
	a = m.M
	b = m.StepsLeft
	b3 = 1
	dZ = m.G1
	if dZ == b3 {
		a1 = c
		a2 = ae
		a3 = af
		a4 = ac
		a5 = k
		a6 = K
		a7 = L
		a8 = b3
		goto e
	}
	b4 = dY
	goto a0
R:
	b5 = k
	goto S
U:
	b7 = base.B2i32(uint32(F) < uint32(e))
	if uint32(F) < uint32(e) {
		bZ = b7
		b0 = aR
		ac = aS
		k = F
		goto I
	}
	b8 = b7
	goto V
W:
	p = G - c
	if p <= 0 {
		goto a1
	}
	ah = 0
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = c + ah
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	cb = base.B2i32(ca != 46)
	if ca != 46 {
		ai = b9
		aW = ah
		aX = cb
		goto k
	}
	aV = ah + 1
	if aV < p {
		ah = aV
		goto a2
	}
	ai = c + p
	aW = aV
	aX = cb
k:
	if p <= ai-c {
		H = c
		ao = p
		ap = p
		goto d
	}
	cc = ai
	cd = 0
	ce = aW
	cf = aX
	q = p
	goto X
a1:
	ai = c
	aW = ag
	aX = G
	goto k
Z:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ak = 1
	al = base.B2i32(d4 == 46)
	am = base.B2i32(x == 0)
	goto aa
ab:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(N == 2) != 0 {
		goto a3
	}
	ck = ak
a4:
	cl = ck
	goto ac
a3:
	m.StepsLeft = b - 1
	d7 = Fn4547(m, r, e, y)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		a1 = c
		a2 = r
		a3 = aj
		a4 = ak
		a5 = al
		a6 = q
		a7 = am
		a8 = 2
		goto e
	}
	ck = d7
	goto a4
ad:
	if al != 0 {
		goto a5
	}
	aY = aj
a6:
	an = r + cl
	ea = base.B2i32(an-c < q)
	if an-c < q {
		r = an
		aj = aY
		cg = ea
		ch = al
		ci = am
		goto Y
	}
	cm = an
	aZ = aY
	goto ae
a5:
	aY = r
	goto a6
af:
	cn = cm
	goto ag
ah:
	if I != 0 {
		goto a7
	}
a8:
	if s == 0 {
		a0 = H
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	goto ai
a7:
	*(*int32)(unsafe.Add(a, uint32(I))) = ap
	goto a8
aj:
	m.StepsLeft = b
	return a0
}
func Fn5714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, b0, b1, b2, b3, b4, i, b5, b6, b7, b8, b9, ca, cb, d, u int32
	var v, j, aQ, aR, aS, cc, cd, ce, cf, cg, ch, ci, e, cj, ck, ai int32
	var aj, aT, ak, aU, cl, K, aV, cm, z, cn, co, aW, cp, cq, cr, cs int32
	var aX, ct, aY, cu, aZ, a0, cv, c, L, w, cw, A, cx, a1, N, al int32
	var O, cy, P, Q, am, a2, a3, a4, R, an, ao, ap, cz, x, aq, a5 int32
	var a6, a7, ar, cA, cB, a8, a9, cC, ba, as, S, y, at, k, T, cD int32
	var bb, cE, cF, f, cG, cH, bc, cI, cJ, cK, cL, cM, bd, cN, cO, U int32
	var be, cP, cQ, au, cR, cS, cT, cU, cV, cW, cX, cY, bf, cZ, c0, bg int32
	var c1, c2, c3, c4, c5, c6, c7, bh, c8, c9, da, bi, bj, db, g, dc int32
	var B, dd, de, C, df, D, dg, dh, di, dj, dk, V, dl, dm, dn, do int32
	var E, bk, bl, bm, dp, dq, dr, ds, dt, du, dv, bn, dw, dx, bo, bp int32
	var bq, br, dy, bs, bt, bu, dz, dA, dB, av, bv, aw, ax, ay, bw, bx int32
	var az, dC, by, dD, dE, dF, dG, dH, dI, dJ, dK, W, dL, dM, dN, bz int32
	var dO, aA, dP, dQ, X, bA, dR, bB, bC, bD, bE, aB, aC, aD, dS, dT int32
	var dU, dV, dW, bF, bG, aE, F, h, G, H, dX, dY, aF, dZ, bH, aG int32
	var aH, bI, d0, I, d1, d2, Y, d3, d4, d5, d6, Z, d7, d8, d9, ea int32
	var eb, ec, ed, ee, aI, ef, eg, eh, ei, ej, ek, el, bJ, em, bK, en int32
	var aJ, eo, bL, bM, ep, eq, er, es, et, eu, ev, bN, ew, ex, ey, ez int32
	var eA, eB, eC, aa, aK, aL, aM, aN, aO, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, ab, ac, ad, ae, af, ag, eL, bO, bP, bQ, bR, bS, bT, eM, bU int32
	var eN, eO, eP, eQ, eR, bV, eS, eT, aP, ah, eU, eV, eW, eX, eY, eZ int32
	var e0, bW, e1, e2, bX, e3, bY, e4, e5, e6, e7, e8, e9, fa, fb, bZ int32
	var fc, fd, fe, ff, fg, l, n, o, p, q, r, s, fh, fi, fj, fk int32
	var fl, fm, t, fn, fo, fp int32
	J = 0
	b0 = m.G1
	if b0 == 2 {
		goto i
	}
	d = l0
	u = l1
	v = l2
	j = l3
	aQ = J
	aR = J
	aS = J
j:
	cc = m.G1
	if cc == 2 {
		goto k
	}
	e = J
l:
	cj = m.G1
	if cj == 0 {
		goto m
	}
	c = aQ
	L = aR
	w = aS
n:
	cw = m.G1
	if cw == 0 {
		goto o
	}
	A = L
p:
	cx = m.G1
	if cx == 0 {
		goto q
	}
	R = u
	an = v
	ao = A
	ap = w
r:
	cz = m.G1
	if cz == 0 {
		goto s
	}
	S = R
	y = an
	at = j
	k = ao
	T = ap
t:
	cD = m.G1
	bb = 0
	if base.B2i32(cD == bb)|base.B2i32(e == bb) != 0 {
		goto u
	}
	f = at
v:
	cG = m.G1
	if cG == 0 {
		goto w
	}
x:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	g = S
z:
	dc = m.G1
	if dc != 0 {
		goto A
	}
	B = base.B2i32(g == 0)
B:
	dd = m.G1
	if dd == 0 {
		goto C
	}
	C = d
D:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	aA = B
F:
	dP = m.G1
	if dP == 0 {
		goto G
	}
	X = C
	bA = aA
H:
	dR = m.G1
	if dR == 0 {
		goto I
	}
	aB = y
	aC = f
	aD = bA
J:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(e == 3) != 0 {
		goto K
	}
L:
	dU = m.G1
	if dU == 0 {
		goto M
	}
	bF = aB
	bG = aC
N:
	aE = X
	F = bF
	h = bG
	G = k
	H = aD
O:
	dX = m.G1
	if dX == 0 {
		goto P
	}
	Z = aE
Q:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(e == 4) != 0 {
		goto R
	}
S:
	eC = m.G1
	if eC == 0 {
		goto T
	}
	aa = Z
	aK = g
	aL = F
	aM = h
	aN = G
	aO = H
U:
	eD = m.G1
	if eD == 0 {
		goto V
	}
W:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(e == 5) != 0 {
		goto X
	}
Y:
	eI = m.G1
	if eI == 0 {
		goto Z
	}
aa:
	ab = aa
	ac = aK
	ad = aL
	ae = aM
	af = aN
	ag = aO
c:
	eL = m.G1
	if eL == 0 {
		goto ab
	}
	bO = ab
	bP = ac
	bQ = ad
	bR = ae
	bS = af
	bT = ag
ac:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(e == 6) != 0 {
		goto ad
	}
ae:
	fg = m.G1
	if fg == 0 {
		goto af
	}
	m.StepsLeft = b
	return
i:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 28
	b4 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	b6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = b5
	u = cb
	v = b6
	j = b7
	aQ = b8
	aR = b9
	aS = ca
	goto j
a:
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = s
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 4
	fm = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = r
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 28
	m.StepsLeft = b
	return
k:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 4
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	e = ci
	goto l
m:
	ck = m.G0
	ai = ck + -64
	m.G0 = ai
	aj = 0
	aT = *(*int32)(unsafe.Add(a, _consts[44]))
	if aT == aj {
		goto ag
	}
	K = aT
ah:
	if K != 0 {
		goto ai
	}
aj:
	z = K
f:
	cn = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if cn == 1 {
		goto ak
	}
al:
	if z == 0 {
		goto am
	}
	aX = z + 328
an:
	ct = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = ct
ao:
	aZ = z
	a0 = aY
ap:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(a0+16))))
	c = ai
	L = cv & 64
	w = aZ
	goto n
aq:
	cu = *(*int32)(unsafe.Add(a, uint32(K+328)))
	aZ = cm
	a0 = cu
	goto ap
ag:
	ak = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ak
	if ak == 0 {
		z = aj
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	if aU == 0 {
		z = aj
		goto f
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aU+12)))
	K = cl
	goto ah
ai:
	aV = *(*int32)(unsafe.Add(a, _consts[54]))
	cm = base.B2i32(aV == 0)
	if aV == 0 {
		goto aq
	}
	goto aj
ak:
	co = *(*int32)(unsafe.Add(a, _consts[47]))
	aW = co + 616
	cp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cp != 0 {
		aX = aW
		goto an
	}
	goto al
am:
	cq = *(*int32)(unsafe.Add(a, _consts[47]))
	cr = *(*int32)(unsafe.Add(a, uint32(cq+32)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr+328)))
	aY = cs
	goto ao
o:
	if L != 0 {
		bO = d
		bP = u
		bQ = v
		bR = j
		bS = L
		bT = w
		goto ac
	}
	A = base.B2i32(d == 0)
	goto p
q:
	if A != 0 {
		ab = d
		ac = u
		ad = v
		ae = j
		af = A
		ag = w
		goto c
	}
	if d&3 != 0 {
		ab = d
		ac = u
		ad = v
		ae = j
		af = A
		ag = w
		goto c
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[44]))
	if a1 != 0 {
		P = a1
		Q = w
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N
	al = 0
	if N == al {
		P = al
		Q = N
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(N+28)))
	if O == 0 {
		P = al
		Q = O
		goto d
	}
	cy = *(*int32)(unsafe.Add(a, uint32(O+12)))
	P = cy
	Q = O
d:
	am = P + 156
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = am
	a2 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a2
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a3
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	a4 = c + 40
	*(*int32)(unsafe.Add(a, uint32(am))) = a4
	R = base.B2i32(j == a3)
	an = a4
	ao = a2
	ap = Q
	goto r
s:
	if R != 0 {
		aa = d
		aK = R
		aL = an
		aM = j
		aN = ao
		aO = ap
		goto U
	}
	x = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 10
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aq
	a5 = 12
	a6 = *(*int32)(unsafe.Add(a, uint32(x+a5)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(x+28)))
	ar = *(*int32)(unsafe.Add(a, uint32(a7+16)))
	cA = *(*int32)(unsafe.Add(a, uint32(ar+44)))
	cB = *(*int32)(unsafe.Add(a, uint32(a7+a5)))
	a8 = base.B2i32(cA != cB)
	if a8 == aq {
		goto ar
	}
	ba = a8
	as = aq
as:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = as
	S = ba
	y = a6
	at = as
	k = x
	T = ar
	goto t
ar:
	a9 = ar + 48
	cC = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = a9
	as = cC
	goto as
u:
	m.StepsLeft = b - 1
	cE = Fn5715(m, 98328)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		l = d
		n = S
		o = y
		p = at
		q = k
		r = T
		s = 0
		goto a
	}
	f = cE
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	goto x
y:
	bc = 0
	cI = m.G1
	if cI == 2 {
		goto at
	}
	U = f
	be = bc
au:
	cP = m.G0
	cQ = m.G1
	if cQ != 0 {
		goto av
	}
	au = cP
aw:
	cR = m.G1
	cS = m.G1
	if cS == 2 {
		goto ax
	}
	bf = bc
ay:
	if base.B2i32(cR == 0)|base.B2i32(bf == 0) != 0 {
		goto az
	}
	bg = U
aA:
	c1 = m.G1
	if c1 == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bj = 1
	db = m.G1
	if db == bj {
		l = d
		n = S
		o = y
		p = f
		q = k
		r = T
		s = bj
		goto a
	}
	g = bi
	goto z
aC:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = 0
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = U
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = au
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 8
	bi = 0
	goto g
at:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 8
	cM = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(bd)))
	cO = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	U = cN
	be = cO
	goto au
av:
	au = be
	goto aw
ax:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	bf = cY
	goto ay
az:
	m.StepsLeft = b - 1
	cZ = Fn12298(m, U)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		goto aC
	}
	bg = cZ
	goto aA
aB:
	m.G0 = au
	bi = bg
	goto g
A:
	B = T
	goto B
C:
	if B != 0 {
		X = d
		bA = B
		goto H
	}
	de = *(*int32)(unsafe.Add(a, uint32(c)+32))
	C = de
	goto D
E:
	D = 0
	dg = m.G1
	if dg == 2 {
		goto aD
	}
	E = C
	bk = D
	bl = D
	bm = D
aE:
	dp = m.G1
	if dp == 2 {
		goto aF
	}
	bn = D
aG:
	dw = m.G1
	dx = m.G1
	if dx != 0 {
		goto aH
	}
	bo = 12
	bp = *(*int32)(unsafe.Add(a, uint32(E+bo)))
	bq = 16
	br = bp + bq
	dy = *(*int32)(unsafe.Add(a, uint32(br)))
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(br))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(E+28)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt+bq)))
	dz = *(*int32)(unsafe.Add(a, uint32(bu+44)))
	dA = *(*int32)(unsafe.Add(a, uint32(bt+bo)))
	if dz == dA {
		goto aI
	}
	av = bs
aJ:
	bv = *(*int32)(unsafe.Add(a, uint32(bp+20)))
	aw = dy
	ax = bv
	ay = av
	bw = base.B2i32(av == bv)
aK:
	if bw != 0 {
		goto aL
	}
	bx = 1
aM:
	az = 0
	dC = m.G1
	if base.B2i32(dC == az)|base.B2i32(bn == az) != 0 {
		goto aN
	}
	by = az
aO:
	if by != 0 {
		goto aP
	}
aQ:
	dE = m.G1
	if dE == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dO = m.G1
	if dO == 1 {
		l = C
		n = g
		o = y
		p = f
		q = k
		r = B
		s = 2
		goto a
	}
	aA = bz
	goto F
aD:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 16
	dk = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(V)))
	dm = *(*int32)(unsafe.Add(a, uint32(V)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(V)+8))
	do = *(*int32)(unsafe.Add(a, uint32(V)+12))
	E = dl
	bk = do
	bl = dm
	bm = dn
	goto aE
aS:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(W))) = E
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aw
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 16
	bz = 0
	goto h
aF:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bn = dv
	goto aG
aH:
	aw = bk
	ax = bl
	ay = bm
	bw = D
	goto aK
aI:
	dB = *(*int32)(unsafe.Add(a, uint32(bu+48)))
	av = dB
	goto aJ
aL:
	bx = dw
	goto aM
aN:
	by = bx
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn11382(m, E, ax, ay)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto aS
	}
	goto aQ
aR:
	bz = aw
	goto h
G:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aE = C
	F = y
	h = f
	G = dQ
	H = aA
	goto O
I:
	bB = c + 8
	*(*int32)(unsafe.Add(a, uint32(k+12))) = bB
	bC = *(*int32)(unsafe.Add(a, _consts[44]))
	if bC != 0 {
		goto aT
	}
	bD = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bD
	bE = bD
aU:
	aB = bE
	aC = bB
	aD = 0
	goto J
aT:
	bE = bC
	goto aU
K:
	m.StepsLeft = b - 1
	Fn5717(m, X)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		l = X
		n = g
		o = aB
		p = aC
		q = k
		r = aD
		s = 3
		goto a
	}
	goto L
M:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bF = dW
	bG = dV
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(G+12))) = F
	dY = m.G0
	aF = dY - 16
	m.G0 = aF
	if h == 0 {
		goto e
	}
	dZ = *(*int32)(unsafe.Add(a, _consts[47]))
	if dZ != 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn12630(m, h)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = aF + 16
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d5
	if g == 0 {
		ab = aE
		ac = g
		ad = F
		ae = h
		af = G
		ag = H
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	Z = d6
	goto Q
aV:
	bH = *(*int32)(unsafe.Add(a, _consts[44]))
	if bH == 0 {
		goto aW
	}
	I = bH
aX:
	if I == 0 {
		Y = I
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, _consts[54]))
	if d1 != 0 {
		Y = I
		goto b
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(I+328)))
	m.StepsLeft = b - 1
	Fn5640(m, d2, h)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	d3 = Fn5522(m, Y)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, d3, h)
	a = m.M
	b = m.StepsLeft
	goto e
aW:
	m.StepsLeft = b - 1
	aG = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = aG
	aH = 0
	if aG == aH {
		Y = aH
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(aG+28)))
	if bI == 0 {
		Y = aH
		goto b
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bI+12)))
	I = d0
	goto aX
R:
	d8 = m.G1
	if d8 == 2 {
		goto aY
	}
	aI = Z
aZ:
	ef = m.G1
	if ef == 2 {
		goto a0
	}
	bJ = 0
a1:
	em = m.G1
	if em == 0 {
		goto a2
	}
	aJ = aI
a3:
	eo = m.G1
	bL = 0
	if base.B2i32(eo == bL)|base.B2i32(bJ == bL) != 0 {
		goto a4
	}
a5:
	eq = m.G1
	if eq == 0 {
		goto a6
	}
a7:
	eB = m.G1
	if eB == 1 {
		l = Z
		n = g
		o = F
		p = h
		q = G
		r = H
		s = 4
		goto a
	}
	goto S
aY:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	aI = ee
	goto aZ
a8:
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(es))) = 0
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bN = 4
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + bN
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = aJ
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + bN
	goto a7
a0:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	bJ = el
	goto a1
a2:
	bK = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	*(*int32)(unsafe.Add(a, uint32(bK+16))) = H
	en = *(*int32)(unsafe.Add(a, uint32(bK+8)))
	aJ = en
	goto a3
a4:
	bM = 1
	m.StepsLeft = b - 1
	Fn12299(m, aJ, bM)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == bM {
		goto a8
	}
	goto a5
a6:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	eE = *(*int32)(unsafe.Add(a, _consts[44]))
	if eE == 0 {
		goto a9
	}
ba:
	goto W
a9:
	eF = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eF
	goto ba
X:
	m.StepsLeft = b - 1
	Fn5717(m, aa)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		l = aa
		n = aK
		o = aL
		p = aM
		q = aN
		r = aO
		s = 5
		goto a
	}
	goto Y
Z:
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eK
	goto aa
ab:
	m.G0 = c - -64
	m.StepsLeft = b
	return
ad:
	bU = 0
	eN = m.G1
	if eN == 2 {
		goto bb
	}
	aP = 25327352
	ah = bU
bc:
	eU = m.G1
	if eU == 2 {
		goto bd
	}
	bW = bU
be:
	e1 = m.G1
	if e1 == 0 {
		goto bf
	}
bg:
	e3 = m.G1
	bY = 0
	if base.B2i32(e3 == bY)|base.B2i32(bW == bY) != 0 {
		goto bh
	}
bi:
	e5 = m.G1
	if e5 == 0 {
		goto bj
	}
bk:
	ff = m.G1
	if ff == 1 {
		l = bO
		n = bP
		o = bQ
		p = bR
		q = bS
		r = bT
		s = 6
		goto a
	}
	goto ae
bb:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 8
	eR = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(bV)))
	eT = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	aP = eS
	ah = eT
	goto bc
bl:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = 0
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aP
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = ah
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 8
	goto bk
bd:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 4
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bW = e0
	goto be
bf:
	e2 = m.G0
	bX = e2 - 16
	m.G0 = bX
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = ah
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn5007(m, aP, ah)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto bl
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5795(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, cm, cn, co, cp, cq, e, cr, cs, ct, cu, cv, cw, cx, cy, aj int32
	var ak, A, aY, aZ, a0, a1, a2, cz, cA, cB, cC, cD, cE, cF, k, cG int32
	var cH, d, f, cI, a3, cJ, cK, cL, K, a4, a5, a6, a7, al, a8, cM int32
	var a9, cN, am, an, p, c, B, g, l, n, cO, ba, cP, cQ, q, cR int32
	var cS, bb, cT, cU, cV, cW, cX, bc, cY, cZ, L, bd, c0, c1, ao, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, be, da, db, bf, dc, dd, de, df, dg int32
	var dh, di, bg, dj, dk, dl, bh, bi, dm, N, dn, bj, bk, do, h, dp int32
	var C, dq, dr, ds, dt, du, O, dv, dw, dx, dy, D, bl, bm, bn, dz int32
	var dA, dB, dC, dD, dE, dF, bo, dG, dH, bp, bq, br, bs, dI, bt, bu int32
	var bv, dJ, dK, dL, ap, bw, aq, ar, as, bx, by, at, dM, bz, dN, dO int32
	var dP, dQ, dR, dS, dT, dU, P, dV, dW, dX, bA, dY, bB, dZ, d0, r int32
	var au, d1, d2, bC, bD, bE, bF, d3, av, bG, bH, aw, ax, d4, Q, d5 int32
	var d6, d7, d8, d9, E, ea, eb, ec, ed, ee, F, s, bI, bJ, ay, ef int32
	var eg, eh, ei, ej, ek, el, R, em, en, bK, eo, ep, az, i, eq, S int32
	var er, bL, es, et, T, eu, ev, U, ew, ex, bM, ey, aA, ez, eA, eB int32
	var aB, aC, aD, eC, bN, eD, eE, eF, aE, aF, aG, aH, aI, eG, eH, eI int32
	var eJ, eK, eL, G, eM, eN, eO, eP, eQ, bO, eR, V, W, eS, bP, eT int32
	var eU, eV, eW, eX, aJ, eY, eZ, e0, X, Y, bQ, e1, e2, e3, e4, e5 int32
	var e6, e7, bR, e8, e9, Z, aK, fa, bS, bT, fb, fc, fd, fe, ff, fg int32
	var fh, fi, aL, fj, fk, fl, fm, aa, H, ab, fn, bU, fo, bV, fp, fq int32
	var fr, fs, ft, bW, fu, fv, aM, aN, bX, fw, bY, aO, aP, aQ, I, bZ int32
	var b0, fx, fy, fz, b1, b2, ac, aR, fA, fB, fC, fD, fE, fF, ad, fG int32
	var fH, fI, fJ, ae, aS, aT, aU, fK, fL, fM, fN, fO, fP, fQ, fR, b3 int32
	var b4, fS, fT, b5, fU, fV, fW, fX, fY, fZ, f0, af, f1, f2, f3, b6 int32
	var f4, b7, f5, ag, f6, b8, f7, f8, f9, b9, ga, gb, ca, gc, cb, cc int32
	var cd, ce, cf, gd, ge, gf, cg, ch, ci, cj, gg, ah, gh, aV, gi, ck int32
	var aW, aX, cl, gj, J, gk, gl, ai, gm, t, u, v, w, x, y, z int32
	var gn, gp, gq, gr, gs, gt, j, gu, gv, gw int32
	_ = eD
	o = 0
	cm = m.G1
	if cm == 2 {
		goto m
	}
	aj = l0
	ak = l1
	A = l2
	aY = o
	aZ = o
	a0 = o
	a1 = o
	a2 = o
n:
	cz = m.G1
	if cz == 2 {
		goto o
	}
	k = o
p:
	cG = m.G1
	if cG == 0 {
		goto q
	}
	an = aj
	p = ak
	c = aY
	B = aZ
	g = a0
	l = a1
	n = a2
r:
	cO = m.G1
	ba = 0
	if base.B2i32(cO == ba)|base.B2i32(k == ba) != 0 {
		goto s
	}
	q = an
t:
	cR = m.G1
	if cR == 0 {
		goto u
	}
v:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(k == 1) != 0 {
		goto w
	}
	N = q
x:
	dn = m.G1
	if dn == 0 {
		goto y
	}
	h = p
z:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(k == 2) != 0 {
		goto A
	}
	bB = N
B:
	dZ = m.G1
	if dZ == 0 {
		goto C
	}
	aw = bB
	ax = B
D:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(k == 3) != 0 {
		goto E
	}
F:
	eQ = m.G1
	if eQ == 0 {
		goto G
	}
	V = aw
	W = ax
H:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(k == 4) != 0 {
		goto I
	}
J:
	aa = V
	H = h
	ab = W
c:
	fn = m.G1
	if fn == 0 {
		goto K
	}
	aM = aa
	aN = ab
	bX = l
L:
	fw = m.G1
	if fw == 0 {
		goto M
	}
	bY = H
	aO = aN
	aP = bX
N:
	aQ = aM
	I = bY
	bZ = g
	b0 = n
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = m.G1
	if fx == 0 {
		goto P
	}
	ac = bZ
	aR = b0
Q:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(k == 5) != 0 {
		goto R
	}
	b7 = ac
S:
	f5 = m.G1
	if f5 == 0 {
		goto T
	}
	ce = I
	cf = b7
U:
	gd = m.G1
	if gd == 0 {
		goto V
	}
	cg = ce
	ch = cf
W:
	ci = cg
	cj = ch
X:
	gg = m.G1
	if gg == 0 {
		goto Y
	}
Z:
	m.StepsLeft = b
	return
m:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 32
	cq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	cs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = cr
	ak = cy
	A = cs
	aY = ct
	aZ = cu
	a0 = cv
	a1 = cw
	a2 = cx
	goto n
a:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = z
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = y
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 32
	m.StepsLeft = b
	return
o:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	k = cF
	goto p
q:
	cH = m.G0
	d = cH + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aj
	f = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	cI = *(*int32)(unsafe.Add(a, uint32(f+76)))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cI
	a3 = f + 8
	cJ = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(a3)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cL
	K = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ak
	a4 = 10
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = K
	a5 = 12
	a6 = *(*int32)(unsafe.Add(a, uint32(f+a5)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(f+28)))
	al = *(*int32)(unsafe.Add(a, uint32(a7+16)))
	a8 = *(*int32)(unsafe.Add(a, uint32(al+44)))
	cM = *(*int32)(unsafe.Add(a, uint32(a7+a5)))
	a9 = base.B2i32(a8 != cM)
	if a9 == K {
		goto aa
	}
	am = K
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = am
	an = am
	p = f
	c = d
	B = a9
	g = a6
	l = al
	n = a8
	goto r
aa:
	cN = *(*int32)(unsafe.Add(a, uint32(al+48)))
	am = cN
	goto ab
s:
	m.StepsLeft = b - 1
	cP = Fn5715(m, 98328)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		t = an
		u = p
		v = B
		w = g
		x = l
		y = n
		z = 0
		goto a
	}
	q = cP
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[55]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	goto v
w:
	bb = 0
	cT = m.G1
	if cT == 2 {
		goto ac
	}
	L = q
	bd = bb
ad:
	c0 = m.G0
	c1 = m.G1
	if c1 != 0 {
		goto ae
	}
	ao = c0
af:
	c2 = m.G1
	c3 = m.G1
	if c3 == 2 {
		goto ag
	}
	be = bb
ah:
	if base.B2i32(c2 == 0)|base.B2i32(be == 0) != 0 {
		goto ai
	}
	bf = L
aj:
	dc = m.G1
	if dc == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bi = 1
	dm = m.G1
	if dm == bi {
		t = q
		u = p
		v = B
		w = g
		x = l
		y = n
		z = bi
		goto a
	}
	N = bh
	goto x
al:
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(de))) = 0
	df = m.G2
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(df))) = dh + 4
	di = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = L
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = ao
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl + 8
	bh = 0
	goto f
ac:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 8
	cX = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(bc)))
	cZ = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	L = cY
	bd = cZ
	goto ad
ae:
	ao = bd
	goto af
ag:
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 - 4
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	be = c9
	goto ah
ai:
	m.StepsLeft = b - 1
	da = Fn12298(m, L)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		goto al
	}
	bf = da
	goto aj
ak:
	m.G0 = ao
	bh = bf
	goto f
y:
	if N != 0 {
		do = *(*int32)(unsafe.Add(a, uint32(c)+28))
		h = do
		goto z
	}
	bj = p + 12
	bk = c + 4
	*(*int32)(unsafe.Add(a, uint32(bj))) = bk
	aa = bj
	H = p
	ab = bk
	goto c
A:
	C = 0
	dq = m.G1
	if dq == 2 {
		goto am
	}
	D = h
	bl = C
	bm = C
	bn = C
an:
	dz = m.G1
	if dz == 2 {
		goto ao
	}
	bo = C
ap:
	dG = m.G1
	dH = m.G1
	if dH != 0 {
		goto aq
	}
	bp = 12
	bq = *(*int32)(unsafe.Add(a, uint32(D+bp)))
	br = 16
	bs = bq + br
	dI = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(D+28)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu+br)))
	dJ = *(*int32)(unsafe.Add(a, uint32(bv+44)))
	dK = *(*int32)(unsafe.Add(a, uint32(bu+bp)))
	if dJ == dK {
		goto ar
	}
	ap = bt
as:
	bw = *(*int32)(unsafe.Add(a, uint32(bq+20)))
	aq = dI
	ar = bw
	as = ap
	bx = base.B2i32(ap == bw)
at:
	if bx != 0 {
		goto au
	}
	by = 1
av:
	at = 0
	dM = m.G1
	if base.B2i32(dM == at)|base.B2i32(bo == at) != 0 {
		goto aw
	}
	bz = at
ax:
	if bz != 0 {
		goto ay
	}
az:
	dO = m.G1
	if dO == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dY = m.G1
	if dY == 1 {
		t = N
		u = h
		v = B
		w = g
		x = l
		y = n
		z = 2
		goto a
	}
	bB = bA
	goto B
am:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 16
	du = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(O)))
	dw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(O)+12))
	D = dv
	bl = dy
	bm = dw
	bn = dx
	goto an
aB:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 0
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(P))) = D
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aq
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 16
	bA = 0
	goto g
ao:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bo = dF
	goto ap
aq:
	aq = bl
	ar = bm
	as = bn
	bx = C
	goto at
ar:
	dL = *(*int32)(unsafe.Add(a, uint32(bv+48)))
	ap = dL
	goto as
au:
	by = dG
	goto av
aw:
	bz = by
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn11382(m, D, ar, as)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		goto aB
	}
	goto az
aA:
	bA = aq
	goto g
C:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d0 + 1
	r = *(*int32)(unsafe.Add(a, uint32(c)+52))
	au = 10
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	d1 = base.B2i32(r == au)
	if r == au {
		aa = r
		H = h
		ab = d1
		goto c
	}
	d2 = m.G0
	bC = *(*int32)(unsafe.Add(a, _consts[44]))
	if bC != 0 {
		av = bC
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(d2-16)+12)) = bD
	bE = 0
	bF = *(*int32)(unsafe.Add(a, uint32(bD+28)))
	if bF == bE {
		av = bE
		goto h
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bF+12)))
	av = d3
h:
	bG = *(*int32)(unsafe.Add(a, uint32(av+312)))
	bH = base.B2i32(bG == 2)
	if bG == 2 {
		aa = r
		H = h
		ab = bH
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	aw = r
	ax = bH
	goto D
E:
	Q = 0
	d5 = m.G1
	if d5 == 2 {
		goto aC
	}
	F = 25384084
	s = c
	bI = Q
	bJ = Q
	ay = Q
aD:
	ef = m.G1
	if ef == 2 {
		goto aE
	}
	R = Q
aF:
	em = m.G1
	if em == 0 {
		goto aG
	}
	az = bI
	i = bJ
aH:
	eq = m.G1
	if eq == 0 {
		goto aI
	}
	S = az
aJ:
	er = m.G1
	bL = 0
	if base.B2i32(er == bL)|base.B2i32(R == bL) != 0 {
		goto aK
	}
	T = S
aL:
	eu = m.G1
	if eu == 0 {
		goto aM
	}
	U = ay
aN:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(R == 1) != 0 {
		goto aO
	}
	aA = s
aP:
	ez = m.G1
	if ez == 0 {
		goto aQ
	}
	aB = F
	aC = aA
	aD = T
aR:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(R == 2) != 0 {
		goto aS
	}
i:
	eF = m.G1
	if eF == 0 {
		goto aT
	}
j:
	eP = m.G1
	if eP == 1 {
		t = aw
		u = h
		v = ax
		w = g
		x = l
		y = n
		z = 3
		goto a
	}
	goto F
aC:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 20
	d9 = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(E)))
	eb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(E)+16))
	ee = *(*int32)(unsafe.Add(a, uint32(E)+4))
	F = ea
	s = ee
	bI = eb
	bJ = ec
	ay = ed
	goto aD
d:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = aI
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aE
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aH
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 20
	goto j
aE:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	R = el
	goto aF
aG:
	en = m.G0
	bK = en - 16
	m.G0 = bK
	m.StepsLeft = b - 1
	eo = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	az = base.B2i32(ep == 2)
	i = bK
	goto aH
aI:
	if az != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	S = i + 8
	goto aJ
aK:
	m.StepsLeft = b - 1
	es = Fn11036(m, S)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		aE = F
		aF = s
		aG = S
		aH = ay
		aI = 0
		goto d
	}
	T = es
	goto aL
aM:
	ev = *(*int32)(unsafe.Add(a, uint32(i)+8))
	U = ev
	goto aN
aO:
	m.StepsLeft = b - 1
	ex = Fn4987(m, 0, T, U, F, s)
	a = m.M
	b = m.StepsLeft
	bM = 1
	ey = m.G1
	if ey == bM {
		aE = F
		aF = s
		aG = T
		aH = U
		aI = bM
		goto d
	}
	aA = ex
	goto aP
aQ:
	eA = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aA
	eB = *(*int32)(unsafe.Add(a, _consts[57]))
	aB = eA
	aC = eB
	aD = i + 12
	goto aR
aS:
	bN = 1
	m.StepsLeft = b - 1
	eD = Fn10891(m, aB, aC, bN, aD)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == bN {
		aE = aB
		aF = aC
		aG = aD
		aH = U
		aI = 2
		goto d
	}
	goto i
aT:
	m.G0 = i + 16
	goto j
G:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eR = *(*int32)(unsafe.Add(a, uint32(bO+76)))
	V = bO
	W = eR
	goto H
I:
	bP = 0
	eT = m.G1
	if eT == 2 {
		goto aU
	}
	X = V
	Y = W
	bQ = bP
aV:
	e1 = m.G1
	if e1 == 2 {
		goto aW
	}
	bR = bP
aX:
	e8 = m.G1
	if e8 == 0 {
		goto aY
	}
	aK = bQ
aZ:
	fa = m.G1
	bS = 0
	if base.B2i32(fa == bS)|base.B2i32(bR == bS) != 0 {
		goto a0
	}
a1:
	fc = m.G1
	if fc == 0 {
		goto a2
	}
k:
	fm = m.G1
	if fm == 1 {
		t = V
		u = h
		v = W
		w = g
		x = l
		y = n
		z = 4
		goto a
	}
	goto J
aU:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 12
	eX = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	X = eY
	Y = eZ
	bQ = e0
	goto aV
a3:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = bT
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = X
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aK
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 12
	goto k
aW:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	bR = e7
	goto aX
aY:
	e9 = m.G0
	Z = e9 - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = Y
	aK = Z
	goto aZ
a0:
	bT = 0
	m.StepsLeft = b - 1
	Fn5146(m, X, Y, 2, bT)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		goto a3
	}
	goto a1
a2:
	m.G0 = aK + 16
	goto k
K:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bV = 8
	fp = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(fo+bV))) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fr = *(*int32)(unsafe.Add(a, uint32(fq+bV)))
	fs = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(fr+4))) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bW = ft + 76
	fu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(bW))) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aM = bU
	aN = base.B2i32(fv <= bU)
	bX = bW
	goto L
M:
	if aN != 0 {
		ci = H
		cj = g
		goto X
	}
	bY = aM<<2 + 4
	aO = A + 12
	aP = A + 20
	goto N
P:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if fy&32 != 0 {
		goto a4
	}
	fz = *(*int32)(unsafe.Add(a, uint32(aP)))
	b1 = fz
a5:
	b2 = *(*int32)(unsafe.Add(a, uint32(b1+I)))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b2
	ac = b2
	aR = c + 60
	goto Q
a4:
	b1 = aO
	goto a5
R:
	fB = m.G1
	if fB == 2 {
		goto a6
	}
	ae = ac
	aS = 3569
	aT = 1
	aU = aR
a7:
	fK = m.G1
	fL = m.G1
	if fL == 2 {
		goto a8
	}
	b3 = 0
a9:
	if base.B2i32(fK == 0)|base.B2i32(b3 == 0) != 0 {
		goto ba
	}
	b5 = ae
bb:
	fU = m.G1
	if fU == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f4 = m.G1
	if f4 == 1 {
		t = aQ
		u = I
		v = aO
		w = ac
		x = aP
		y = aR
		z = 5
		goto a
	}
	b7 = b6
	goto S
a6:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 16
	fF = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(ad)))
	fH = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	ae = fG
	aS = fH
	aT = fI
	aU = fJ
	goto a7
bd:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = b4
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = aU
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 16
	b6 = 0
	goto l
a8:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	b3 = fR
	goto a9
ba:
	b4 = 0
	m.StepsLeft = b - 1
	fS = Fn10787(m, ae, aS, aT, aU, 10, b4)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto bd
	}
	b5 = fS
	goto bb
bc:
	b6 = b5
	goto l
T:
	ag = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ag
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	b8 = 8
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(f6+b8))) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8+b8)))
	b9 = 4
	ga = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(f9+b9))) = ga
	gb = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ca = gb + 76
	gc = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(ca))) = gc
	cb = I + b9
	cc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cd = base.B2i32(ag < cc)
	if ag < cc {
		aQ = ag
		I = cb
		bZ = cd
		b0 = ca
		goto O
	}
	ce = cb
	cf = cd
	goto U
V:
	ge = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cg = gf
	ch = ge
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(ci+12))) = cj
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gh = m.G0
	aV = gh - 16
	m.G0 = aV
	if ah == 0 {
		goto e
	}
	gi = *(*int32)(unsafe.Add(a, _consts[47]))
	if gi != 0 {
		goto be
	}
	m.StepsLeft = b - 1
	Fn12630(m, ah)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = aV + 16
	m.G0 = c - -64
	goto Z
be:
	ck = *(*int32)(unsafe.Add(a, _consts[44]))
	if ck == 0 {
		goto bf
	}
	J = ck
bg:
	if J == 0 {
		ai = J
		goto b
	}
	gk = *(*int32)(unsafe.Add(a, _consts[54]))
	if gk != 0 {
		ai = J
		goto b
	}
	gl = *(*int32)(unsafe.Add(a, uint32(J+328)))
	m.StepsLeft = b - 1
	Fn5640(m, gl, ah)
	a = m.M
	b = m.StepsLeft
	goto e
b:
	m.StepsLeft = b - 1
	gm = Fn5522(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, gm, ah)
	a = m.M
	b = m.StepsLeft
	goto e
bf:
	m.StepsLeft = b - 1
	aW = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = aW
	aX = 0
	if aW == aX {
		ai = aX
		goto b
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	if cl == 0 {
		ai = aX
		goto b
	}
	gj = *(*int32)(unsafe.Add(a, uint32(cl+12)))
	J = gj
	goto bg
}
func Fn6045(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, dd, de, df, dg, dh, e, di, dj, dk, dl, dm, dn, do, dp, dq int32
	var dr, ds, dt, bn, O, P, bo, K, i, aK, j, k, l, aa, n, du int32
	var dv, dw, dx, dy, dz, dA, g, dB, bp, bq, ab, D, dC, br, L, dD int32
	var dE, dF, dG, dH, Q, dI, dJ, dK, dL, dM, bs, bt, bu, aL, ac, dN int32
	var dO, dP, dQ, dR, dS, dT, ad, dU, dV, bv, dW, dX, R, ae, af, dY int32
	var bw, dZ, bx, d0, d1, aM, d2, ag, d3, by, ah, d4, d5, bz, d6, S int32
	var d7, bA, bB, aN, aO, d8, d9, ea, bC, eb, bD, ec, aP, aQ, aR, aS int32
	var ed, ee, ef, eg, eh, ei, T, ej, ek, el, bE, em, c, en, aT, eo int32
	var ep, eq, er, es, bF, et, eu, aU, bG, ev, aV, ew, ex, ey, ez, eA int32
	var eB, eC, eD, bH, eE, eF, aW, eG, bI, eH, eI, aX, eJ, eK, eL, eM int32
	var eN, eO, bJ, eP, eQ, eR, bK, bL, eS, o, eT, eU, ai, eV, aj, eW int32
	var U, eX, eY, eZ, e0, e1, ak, e2, e3, e4, e5, al, bM, bN, bO, e6 int32
	var e7, e8, e9, fa, fb, fc, bP, fd, fe, aY, bQ, bR, bS, bT, bU, ff int32
	var am, fg, bV, an, bW, ao, fh, bX, fi, bY, bZ, b0, b1, b2, fj, aZ int32
	var a0, fk, b3, a1, fl, fm, fn, fo, fp, fq, fr, fs, ap, ft, fu, fv int32
	var fw, b4, fx, b5, b6, aq, ar, a2, fy, b7, b8, E, H, b9, fz, ca int32
	var cb, fA, a3, as, p, fB, at, fC, a4, fD, fE, fF, fG, fH, au, fI int32
	var fJ, fK, fL, av, a5, cc, cd, fM, fN, fO, fP, fQ, fR, fS, ce, fT int32
	var fU, fV, a6, a7, fW, cf, fX, fY, cg, fZ, f0, f1, f2, f3, f4, f5 int32
	var aw, f6, f7, f8, ch, f9, V, ga, ax, gb, ay, gc, gd, ge, gf, gg int32
	var az, gh, gi, gj, gk, aA, a8, a9, ba, gl, gm, gn, gp, gq, gr, gs int32
	var bb, gt, gu, aB, gv, ci, cj, gw, gx, W, gy, gz, gA, gB, bc, bd int32
	var be, gC, gD, ck, gE, cl, gF, cm, cn, co, cp, cq, gG, gH, gI, gJ int32
	var gK, gL, aC, gM, gN, gO, cr, gP, X, gQ, cs, gR, gS, gT, gU, gV int32
	var ct, gW, gX, aD, cu, gY, gZ, g0, g1, g2, g3, g4, cv, g5, g6, aE int32
	var aF, g7, cw, g8, g9, cx, ha, hb, hc, hd, he, hf, hg, cy, hh, hi int32
	var hj, cz, hk, aG, hl, hm, hn, cA, bf, cB, ho, bg, cC, cD, cE, cF int32
	var cG, cH, cI, hp, cJ, cK, cL, F, hq, cM, hr, hs, bh, ht, cN, hu int32
	var cO, cP, cQ, Y, aH, cR, cS, cT, cU, cV, I, cW, hv, bi, hw, hx int32
	var cX, cY, cZ, G, c0, h, c1, c2, c3, J, c4, q, hy, Z, c5, hz int32
	var hA, c6, c7, c8, c9, da, hB, aI, bj, hC, hD, hE, N, hF, hG, hH int32
	var db, aJ, hI, bk, bl, hJ, hK, bm, hL, dc, hM, r, s, t, u, v int32
	var w, x, y, z, A, B, C, hN, hO, hP, hQ, hR, hS, f, hT, hU int32
	var hV int32
	d = 0
	dd = m.G1
	if dd == 2 {
		goto r
	}
	bn = l0
	O = d
	P = d
	bo = d
	K = d
	i = d
	aK = d
	j = d
	k = d
	l = d
	aa = d
	n = d
s:
	du = m.G1
	if du == 2 {
		goto t
	}
	g = d
u:
	dB = m.G1
	if dB == 0 {
		goto v
	}
	ab = bn
	D = bo
w:
	dC = m.G1
	br = 0
	if base.B2i32(dC == br)|base.B2i32(g == br) != 0 {
		goto x
	}
	c = aK
y:
	en = m.G1
	if base.B2i32(en == 0)|base.B2i32(g == 1) != 0 {
		goto z
	}
	o = aa
A:
	eT = m.G1
	if eT == 0 {
		goto B
	}
	ai = ab
C:
	eV = m.G1
	if eV == 0 {
		goto D
	}
	aj = ai
E:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	b4 = aj
H:
	fx = m.G1
	if fx == 0 {
		goto I
	}
	aq = b4
	ar = O
	a2 = P
J:
	fy = m.G1
	if fy == 0 {
		goto K
	}
	b7 = ar
L:
	b8 = aq
	E = b7
	H = a2
	b9 = K
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = m.G1
	if fz == 0 {
		goto N
	}
	as = b8
	p = b9
O:
	fB = m.G1
	if fB == 0 {
		goto P
	}
	at = as
Q:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(g == 3) != 0 {
		goto R
	}
	V = at
S:
	ga = m.G1
	if ga != 0 {
		goto T
	}
	ax = p + 1
U:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(g == 4) != 0 {
		goto V
	}
	X = ax
W:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(g == 5) != 0 {
		goto X
	}
	aG = V
Y:
	hl = m.G1
	if base.B2i32(hl == 0)|base.B2i32(g == 6) != 0 {
		goto Z
	}
	cA = aG
aa:
	bf = cA
	cB = X
ab:
	ho = m.G1
	if ho == 0 {
		goto ac
	}
	cD = E
	cE = cB
ad:
	cF = bf
	cG = cD
	cH = cE
	cI = p
ae:
	hp = m.G1
	if hp == 0 {
		goto af
	}
	cP = cF
	cQ = j
	Y = l
	aH = n
ag:
	cR = cP
	cS = cG
	cT = cH
	cU = cI
	cV = i
	I = cQ
	cW = k
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = m.G1
	if hv == 0 {
		goto ai
	}
	G = cR
	c0 = cS
	h = cT
	c1 = cU
	c2 = cW
aj:
	c3 = c0
	J = c1
	c4 = cV
	q = c2
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = m.G1
	if hy == 0 {
		goto al
	}
	aI = c3
	bj = c4
am:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(g == 7) != 0 {
		goto an
	}
	N = aI
ao:
	hF = m.G1
	if hF == 0 {
		goto ap
	}
	aJ = bj
aq:
	hI = m.G1
	if hI == 0 {
		goto ar
	}
	bl = aJ
as:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(g == 8) != 0 {
		goto at
	}
au:
	bm = bl
c:
	hL = m.G1
	if hL == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 48
	dh = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	do = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dp = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dq = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dr = *(*int32)(unsafe.Add(a, uint32(e)+40))
	ds = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bn = di
	O = dj
	P = dt
	bo = dl
	K = dm
	i = dk
	aK = dn
	j = do
	k = dp
	l = dq
	aa = dr
	n = ds
	goto s
a:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = C
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = B
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 48
	m.StepsLeft = b
	return 0
t:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	g = dA
	goto u
v:
	bp = m.G0
	bq = bp - 16
	m.G0 = bq
	ab = bp
	D = bq
	goto w
x:
	L = 0
	dD = m.G1
	if dD == 2 {
		goto aw
	}
	bs = L
	bt = L
	bu = L
	aL = L
	ac = L
ax:
	dN = m.G1
	if dN == 2 {
		goto ay
	}
	ad = L
az:
	dU = m.G1
	if dU == 0 {
		goto aA
	}
	R = bs
	ae = bt
	af = bu
aB:
	dY = m.G1
	if ae != 0 {
		goto aC
	}
	bw = 1
aD:
	if bw != 0 {
		goto aE
	}
	ag = R
aF:
	d3 = m.G1
	if d3 == 0 {
		goto aG
	}
	ah = ae
aH:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(ad == 1) != 0 {
		goto aI
	}
	S = ag
aJ:
	d7 = m.G1
	if d7 == 0 {
		goto aK
	}
	aN = ah
	aO = ac
aL:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(ad == 2) != 0 {
		goto aM
	}
	bC = aL
aN:
	eb = m.G1
	if eb == 0 {
		goto aO
	}
aP:
	bD = S
aQ:
	ec = m.G1
	if ec == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	em = m.G1
	if em == 1 {
		r = ab
		s = O
		t = P
		u = K
		v = i
		w = aK
		x = j
		y = k
		z = l
		A = aa
		B = n
		C = 0
		goto a
	}
	c = bE
	goto y
aw:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 20
	dH = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(Q)))
	dJ = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	dM = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bs = dI
	bt = dM
	bu = dJ
	aL = dL
	ac = dK
	goto ax
b:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = aS
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(T))) = aP
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = aL
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 20
	bE = 0
	goto d
ay:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	ad = dT
	goto az
aA:
	dV = m.G0
	bv = dV - 16
	m.G0 = bv
	dW = *(*int32)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	dX = Fn5695(m, 24)
	a = m.M
	b = m.StepsLeft
	R = dW
	ae = base.B2i32(dX == 0)
	af = bv
	goto aB
aC:
	bw = dY
	goto aD
aE:
	dZ = m.G1
	bx = 0
	if base.B2i32(dZ == bx)|base.B2i32(ad == bx) != 0 {
		goto aS
	}
	aM = R
aT:
	d2 = m.G1
	if d2 == 0 {
		bD = aM
		goto aQ
	}
	ag = aM
	goto aF
aS:
	m.StepsLeft = b - 1
	d0 = Fn5542(m, R, 8199, 24)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		aP = R
		aQ = ae
		aR = ac
		aS = 0
		goto b
	}
	aM = d0
	goto aT
aG:
	m.StepsLeft = b - 1
	by = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = by
	ah = by
	goto aH
aI:
	m.StepsLeft = b - 1
	d5 = Fn5541(m, ah, ag, 7, 24)
	a = m.M
	b = m.StepsLeft
	bz = 1
	d6 = m.G1
	if d6 == bz {
		aP = ag
		aQ = ah
		aR = ac
		aS = bz
		goto b
	}
	S = d5
	goto aJ
aK:
	bA = S + 20
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = S + 12
	*(*int64)(unsafe.Add(a, uint32(bB))) = 0
	aN = bA
	aO = bB
	goto aL
aM:
	m.StepsLeft = b - 1
	d9 = Fn5639(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		aP = S
		aQ = aN
		aR = aO
		aS = 2
		goto b
	}
	bC = d9
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	*(*int32)(unsafe.Add(a, uint32(aN))) = bC
	goto aP
aR:
	m.G0 = af + 16
	bE = bD
	goto d
z:
	aT = 0
	eo = m.G1
	if eo == 2 {
		goto aU
	}
	aU = aT
	bG = aT
aV:
	ev = m.G1
	if ev != 0 {
		goto aW
	}
	aV = 0
aX:
	ew = m.G1
	ex = m.G1
	if ex == 2 {
		goto aY
	}
	bH = aT
aZ:
	if base.B2i32(ew == 0)|base.B2i32(bH == 0) != 0 {
		goto a0
	}
	aW = aU
a1:
	eG = m.G1
	if eG == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bL = 1
	eS = m.G1
	if eS == bL {
		r = ab
		s = O
		t = P
		u = K
		v = i
		w = c
		x = j
		y = k
		z = l
		A = aa
		B = n
		C = bL
		goto a
	}
	o = bK
	goto A
aU:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 8
	es = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(es)))
	et = *(*int32)(unsafe.Add(a, uint32(bF)))
	eu = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	aU = eu
	bG = et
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
	bJ = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aV
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aU
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 8
	bK = 0
	goto e
aW:
	aV = bG
	goto aX
aY:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	bH = eD
	goto aZ
a0:
	m.StepsLeft = b - 1
	eE = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		goto a3
	}
	aW = eE
	goto a1
a2:
	if aW < 0 {
		aX = aV
		goto f
	}
	bI = aW & 16777215
	eH = *(*int32)(unsafe.Add(a, _consts[45]))
	if eH <= bI {
		aX = 0
		goto f
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bI<<4)+uint32(_consts[46])))
	aX = eI
f:
	bK = aX
	goto e
B:
	eU = *(*int32)(unsafe.Add(a, _consts[44]))
	ai = eU
	goto C
D:
	if ai != 0 {
		b4 = ai
		goto H
	}
	aj = D + 4
	goto E
F:
	U = 0
	eX = m.G1
	if eX == 2 {
		goto a4
	}
	al = aj
	bM = U
	bN = U
	bO = U
a5:
	e6 = m.G1
	if e6 == 2 {
		goto a6
	}
	bP = U
a7:
	fd = m.G1
	if fd == 0 {
		goto a8
	}
	bV = U
	an = bM
	bW = bN
	ao = bO
a9:
	fh = m.G1
	if fh == 0 {
		goto ba
	}
	a0 = bW
bb:
	fk = m.G1
	b3 = 0
	if base.B2i32(fk == b3)|base.B2i32(bP == b3) != 0 {
		goto bc
	}
g:
	fm = m.G1
	if fm == 0 {
		goto bd
	}
h:
	fw = m.G1
	if fw == 1 {
		r = aj
		s = O
		t = P
		u = K
		v = i
		w = c
		x = j
		y = k
		z = l
		A = o
		B = n
		C = 2
		goto a
	}
	goto G
a4:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 16
	e1 = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(ak)))
	e3 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	al = e2
	bM = e5
	bN = e3
	bO = e4
	goto a5
be:
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = a1
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 4
	fs = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = al
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = an
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + 16
	goto h
a6:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	bP = fc
	goto a7
a8:
	fe = m.G0
	aY = fe - 16
	m.G0 = aY
	bQ = *(*int32)(unsafe.Add(a, _consts[47]))
	bR = *(*int32)(unsafe.Add(a, _consts[44]))
	if bR != 0 {
		am = bR
		goto i
	}
	m.StepsLeft = b - 1
	bS = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = bS
	bT = 0
	bU = *(*int32)(unsafe.Add(a, uint32(bS+28)))
	if bU == bT {
		am = bT
		goto i
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bU+12)))
	am = ff
i:
	fg = *(*int32)(unsafe.Add(a, uint32(bQ+44)))
	bV = base.B2i32(am != fg)
	an = aY
	bW = am
	ao = bQ
	goto a9
ba:
	if bV == 0 {
		goto bf
	}
	bZ = *(*int32)(unsafe.Add(a, _consts[44]))
	if bZ != 0 {
		aZ = bZ
		goto j
	}
	m.StepsLeft = b - 1
	b0 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = b0
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(b0+28)))
	if b2 == b1 {
		aZ = b1
		goto j
	}
	fj = *(*int32)(unsafe.Add(a, uint32(b2+12)))
	aZ = fj
j:
	a0 = aZ
	goto bb
bf:
	bX = ao + 48
	fi = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = fi + 1
	*(*int32)(unsafe.Add(a, uint32(bX))) = bY
	*(*int32)(unsafe.Add(a, uint32(al))) = bY
	goto g
bc:
	a1 = 0
	m.StepsLeft = b - 1
	Fn11375(m, a0, ao, a1, a1, al)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		goto be
	}
	goto g
bd:
	m.G0 = an + 16
	goto h
I:
	b5 = *(*int32)(unsafe.Add(a, _consts[58]))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aq = base.B2i32(b6 == 0)
	ar = b5
	a2 = b6
	goto J
K:
	if aq != 0 {
		cF = aq
		cG = ar
		cH = a2
		cI = K
		goto ae
	}
	b7 = ar + 4
	goto L
N:
	ca = 61
	m.StepsLeft = b - 1
	cb = Fn12606(m, H, ca)
	a = m.M
	b = m.StepsLeft
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if fA == ca {
		goto bg
	}
	a3 = 0
bh:
	as = base.B2i32(a3 == 0)
	p = a3
	goto O
bg:
	a3 = cb
	goto bh
P:
	if as != 0 {
		bf = as
		cB = H
		goto ab
	}
	at = p - H
	goto Q
R:
	a4 = 0
	fD = m.G1
	if fD == 2 {
		goto bi
	}
	av = H
	a5 = at
	cc = a4
	cd = a4
bj:
	fM = m.G1
	if fM == 2 {
		goto bk
	}
	ce = a4
bl:
	fT = m.G1
	if fT == 0 {
		goto bm
	}
	a6 = cc
	a7 = cd
bn:
	fW = m.G1
	cf = 0
	if base.B2i32(fW == cf)|base.B2i32(ce == cf) != 0 {
		goto bo
	}
	cg = av
bp:
	fZ = m.G1
	if fZ == 0 {
		goto bq
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f9 = m.G1
	if f9 == 1 {
		r = at
		s = E
		t = H
		u = p
		v = i
		w = c
		x = j
		y = k
		z = l
		A = o
		B = n
		C = 3
		goto a
	}
	V = ch
	goto S
bi:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 16
	fH = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(fH)))
	fI = *(*int32)(unsafe.Add(a, uint32(au)))
	fJ = *(*int32)(unsafe.Add(a, uint32(au)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(au)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(au)+12))
	av = fI
	a5 = fJ
	cc = fL
	cd = fK
	goto bj
br:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = 0
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = av
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = a5
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = a6
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 16
	ch = 0
	goto k
bk:
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP - 4
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	ce = fS
	goto bl
bm:
	fU = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	fV = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	a6 = fU
	a7 = fV
	goto bn
bo:
	m.StepsLeft = b - 1
	fX = Fn9412(m, a6, av, a5, a7)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		goto br
	}
	cg = fX
	goto bp
bq:
	ch = cg
	goto k
T:
	ax = H
	goto U
V:
	ay = 0
	gc = m.G1
	if gc == 2 {
		goto bs
	}
	aA = ax
	a8 = ay
	a9 = ay
	ba = ay
bt:
	gl = m.G1
	if gl == 2 {
		goto bu
	}
	bb = ay
bv:
	gt = m.G1
	if gt == 0 {
		goto bw
	}
	aB = aA
bx:
	gv = m.G1
	ci = 0
	if base.B2i32(gv == ci)|base.B2i32(bb == ci) != 0 {
		goto by
	}
bz:
	gx = m.G1
	if gx == 0 {
		goto bA
	}
	W = aB
bB:
	gy = m.G1
	if gy == 0 {
		goto bC
	}
	bc = a8
	bd = a9
	be = ba
bD:
	gC = m.G1
	if base.B2i32(gC == 0)|base.B2i32(bb == 1) != 0 {
		goto bE
	}
	cl = W
bF:
	gF = m.G1
	if gF == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	gP = m.G1
	if gP == 1 {
		r = V
		s = E
		t = ax
		u = p
		v = i
		w = c
		x = j
		y = k
		z = l
		A = o
		B = n
		C = 4
		goto a
	}
	X = cr
	goto W
bs:
	gd = m.G2
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gd))) = gf - 16
	gg = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(gg)))
	gh = *(*int32)(unsafe.Add(a, uint32(az)))
	gi = *(*int32)(unsafe.Add(a, uint32(az)+4))
	gj = *(*int32)(unsafe.Add(a, uint32(az)+8))
	gk = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aA = gh
	a8 = gk
	a9 = gi
	ba = gj
	goto bt
m:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = cq
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = cm
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = cp
	*(*int32)(unsafe.Add(a, uint32(aC)+12)) = cn
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 16
	cr = 0
	goto l
bu:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	bb = gs
	goto bv
bw:
	if aA != 0 {
		W = aA
		goto bB
	}
	gu = *(*int32)(unsafe.Add(a, _consts[13]))
	aB = gu
	goto bx
by:
	cj = 0
	m.StepsLeft = b - 1
	Fn4979(m, aB, 25234939, cj)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		cm = aB
		cn = a8
		co = a9
		cp = ba
		cq = cj
		goto m
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	gz = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	gA = Fn12614(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gB = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	bc = gA
	bd = gB
	be = gz
	goto bD
bE:
	m.StepsLeft = b - 1
	gD = Fn9412(m, be, W, bc, bd)
	a = m.M
	b = m.StepsLeft
	ck = 1
	gE = m.G1
	if gE == ck {
		cm = W
		cn = bc
		co = bd
		cp = be
		cq = ck
		goto m
	}
	cl = gD
	goto bF
bG:
	cr = cl
	goto l
X:
	cs = 0
	gR = m.G1
	if gR == 2 {
		goto bH
	}
	aD = X
	cu = cs
bI:
	gY = m.G1
	if gY == 2 {
		goto bJ
	}
	cv = cs
bK:
	g5 = m.G1
	if g5 == 0 {
		goto bL
	}
	aF = cu
bM:
	g7 = m.G1
	cw = 0
	if base.B2i32(g7 == cw)|base.B2i32(cv == cw) != 0 {
		goto bN
	}
	cx = aD
bO:
	ha = m.G1
	if ha == 0 {
		goto bP
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	hk = m.G1
	if hk == 1 {
		r = V
		s = E
		t = X
		u = p
		v = i
		w = c
		x = j
		y = k
		z = l
		A = o
		B = n
		C = 5
		goto a
	}
	aG = cz
	goto Y
bH:
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU - 8
	gV = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(gV)))
	gW = *(*int32)(unsafe.Add(a, uint32(ct)))
	gX = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	aD = gW
	cu = gX
	goto bI
bQ:
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = 0
	hd = m.G2
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = hf + 4
	hg = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aD
	*(*int32)(unsafe.Add(a, uint32(cy)+4)) = aF
	hh = m.G2
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hj + 8
	cz = 0
	goto n
bJ:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 4
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	cv = g4
	goto bK
bL:
	g6 = m.G0
	aE = g6 - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aE))) = V
	aF = aE
	goto bM
bN:
	m.StepsLeft = b - 1
	g8 = Fn3909(m, 2, aF)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		goto bQ
	}
	cx = g8
	goto bO
bP:
	m.G0 = aF + 16
	cz = cx
	goto n
Z:
	m.StepsLeft = b - 1
	hm = Fn3927(m, c, aG)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		r = aG
		s = E
		t = X
		u = p
		v = i
		w = c
		x = j
		y = k
		z = l
		A = o
		B = n
		C = 6
		goto a
	}
	cA = hm
	goto aa
ac:
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	cC = E + 4
	if bg != 0 {
		b8 = bf
		E = cC
		H = bg
		b9 = p
		goto M
	}
	cD = cC
	cE = bg
	goto ad
af:
	cJ = 0
	cK = *(*int32)(unsafe.Add(a, _consts[44]))
	if cK == cJ {
		goto bR
	}
	cO = cK
bS:
	cP = cO
	cQ = cJ
	Y = c + 12
	aH = c + 20
	goto ag
bR:
	cL = D + 4
	F = *(*int32)(unsafe.Add(a, _consts[47]))
	hq = *(*int32)(unsafe.Add(a, uint32(F+184)))
	cM = *(*int32)(unsafe.Add(a, uint32(F+44)))
	if hq != cM {
		goto o
	}
	hr = *(*int32)(unsafe.Add(a, uint32(F+188)))
	hs = *(*int32)(unsafe.Add(a, uint32(F+48)))
	if hr != hs {
		goto o
	}
	m.StepsLeft = b - 1
	Fn9990(m, F, cM)
	a = m.M
	b = m.StepsLeft
o:
	bh = F + 48
	ht = *(*int32)(unsafe.Add(a, uint32(bh)))
	cN = ht - 1
	*(*int32)(unsafe.Add(a, uint32(bh))) = cN
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN
	hu = *(*int32)(unsafe.Add(a, uint32(bh)))
	if hu == 0 {
		goto bT
	}
bU:
	cO = cL
	goto bS
bT:
	*(*int32)(unsafe.Add(a, uint32(F+44))) = 0
	m.StepsLeft = b - 1
	Fn9972(m, F+40)
	a = m.M
	b = m.StepsLeft
	goto bU
ai:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if bi&8192 == 0 {
		goto bV
	}
	if I < int32(uint32(bi)>>15)&127 {
		cX = Y
		goto p
	}
bW:
	m.G0 = D + 16
	m.StepsLeft = b
	return c
p:
	cY = 0
	cZ = *(*int32)(unsafe.Add(a, uint32(cX+I<<2)))
	G = cZ + 12
	c0 = bi
	h = cZ
	c1 = cY
	c2 = cY
	goto aj
bV:
	hw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if hw <= I {
		goto bW
	}
	hx = *(*int32)(unsafe.Add(a, uint32(aH)))
	cX = hx
	goto p
al:
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if Z&8192 == 0 {
		goto bX
	}
	c6 = base.B2i32(uint32(q) < uint32(int32(uint32(Z)>>15)&127))
	if uint32(q) < uint32(int32(uint32(Z)>>15)&127) {
		c9 = G
		da = c6
		goto q
	}
	c7 = G
	c8 = c6
bY:
	cR = G
	cS = c7
	cT = h
	cU = J
	cV = c8
	I = I + 1
	cW = q
	goto ah
q:
	hB = *(*int32)(unsafe.Add(a, uint32(c9+J)))
	aI = hB
	bj = da
	goto am
bX:
	c5 = *(*int32)(unsafe.Add(a, uint32(G)))
	hz = base.B2i32(c5 <= q)
	if c5 <= q {
		c7 = hz
		c8 = Z
		goto bY
	}
	hA = *(*int32)(unsafe.Add(a, uint32(h+20)))
	c9 = hA
	da = Z
	goto q
an:
	m.StepsLeft = b - 1
	hD = Fn5965(m, aI, o)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		r = G
		s = aI
		t = h
		u = J
		v = bj
		w = c
		x = I
		y = q
		z = Y
		A = o
		B = aH
		C = 7
		goto a
	}
	N = hD
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = h
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	if hG&32 != 0 {
		goto bZ
	}
	hH = *(*int32)(unsafe.Add(a, uint32(h+20)))
	db = hH
b0:
	*(*int32)(unsafe.Add(a, uint32(db+J))) = N
	aJ = base.B2i32(N == 0)
	goto aq
bZ:
	db = G
	goto b0
ar:
	if aJ != 0 {
		bm = aJ
		goto c
	}
	bk = N & 3
	if bk != 0 {
		bm = bk
		goto c
	}
	bl = bk
	goto as
at:
	m.StepsLeft = b - 1
	Fn5546(m, h, N)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		r = G
		s = N
		t = h
		u = J
		v = bl
		w = c
		x = I
		y = q
		z = Y
		A = o
		B = aH
		C = 8
		goto a
	}
	goto au
av:
	dc = D + 12
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = dc
	hM = *(*int32)(unsafe.Add(a, uint32(dc)))
	c3 = hM
	J = J + 4
	c4 = bm
	q = q + 1
	goto ak
}
func Fn6256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, dB, dC, dD, dE, dF, e, dG, dH, dI, dJ, dK, dL, dM, dN, dO int32
	var dP, dQ, c, U, aQ, aR, n, b5, b6, b7, b8, b9, aS, dR, dS, dT int32
	var dU, dV, dW, dX, t, dY, dZ, ca, d0, ak, d1, aT, d2, al, d3, am int32
	var d4, cb, an, d5, aU, y, cc, cd, ce, cf, aV, cg, ch, ci, aW, cj int32
	var ck, d6, V, cl, W, cm, aX, aY, cn, X, Y, co, cp, cq, aZ, a0 int32
	var a1, cr, cs, ct, ao, cu, cv, cw, cx, cy, cz, a2, cA, j, h, ap int32
	var z, f, k, a3, d7, a4, a5, cB, Z, aa, cC, cD, cE, a6, a7, a8 int32
	var cF, cG, cH, a9, d8, aq, d9, cI, ar, ea, eb, ec, ed, ee, A, ef int32
	var eg, eh, ei, ej, ek, ab, ac, B, cJ, cK, ba, el, em, en, eo, ep int32
	var eq, er, as, es, et, cL, eu, ev, bb, o, ew, at, ex, cM, ey, ez int32
	var au, eA, eB, av, eC, eD, cN, eE, bc, eF, eG, eH, bd, be, bf, eI int32
	var cO, eJ, eK, eL, bg, bh, bi, bj, bk, bl, eM, eN, eO, eP, eQ, eR int32
	var C, eS, eT, eU, eV, eW, cP, bm, i, eX, aw, ax, eY, cQ, eZ, cR int32
	var cS, cT, cU, cV, e0, cW, cX, ay, bn, bo, e1, e2, cY, e3, cZ, D int32
	var d, u, e4, c0, az, aA, e5, c1, c2, e6, e7, bp, c3, aB, bq, e8 int32
	var aC, e9, fa, fb, fc, fd, E, fe, ff, fg, fh, fi, fj, ad, ae, F int32
	var c4, c5, br, fk, fl, fm, fn, fo, fp, fq, aD, fr, fs, c6, ft, fu int32
	var bs, p, fv, aE, fw, c7, fx, fy, aF, fz, fA, aG, fB, fC, c8, fD int32
	var bt, fE, fF, fG, bu, bv, bw, fH, c9, fI, fJ, fK, bx, by, bz, bA int32
	var bB, bC, fL, fM, fN, fO, fP, fQ, G, fR, fS, fT, fU, bD, v, bE int32
	var fV, da, H, aH, fW, db, fX, bF, dc, bG, fY, fZ, f0, l, f1, I int32
	var f2, f3, aI, f4, f5, f6, f7, f8, J, f9, ga, gb, gc, gd, ge, af int32
	var ag, K, dd, de, bH, gf, gg, gh, gi, gj, gk, gl, aJ, gm, gn, df int32
	var gp, gq, bI, q, gr, aK, gs, dg, gt, gu, aL, gv, gw, aM, gx, gy int32
	var dh, gz, bJ, gA, gB, gC, bK, bL, bM, gD, di, gE, gF, gG, bN, bO int32
	var bP, bQ, bR, bS, gH, gI, gJ, gK, gL, gM, L, gN, gO, gP, gQ, gR int32
	var gS, dj, dk, gT, gU, bT, dl, w, ah, ai, gV, gW, aj, dm, gX, bU int32
	var gY, gZ, g0, g1, g2, dn, g3, g4, do, dp, g5, g6, g7, g8, g9, ha int32
	var hb, dq, hc, hd, aN, he, bV, dr, hf, hg, bW, bX, aO, hh, ds, hi int32
	var hj, bY, hk, dt, hl, hm, du, aP, hn, ho, hp, hq, hr, hs, ht, dv int32
	var hu, hv, hw, bZ, hx, dw, r, hy, hz, b0, dx, dy, hA, hB, b1, b2 int32
	var x, dz, dA, b3, b4, N, O, P, Q, R, S, T, hC, hD, hE, hF int32
	var hG, hH, g, hI, hJ, hK int32
	_, _, _ = eJ, fI, gE
	s = 0
	dB = m.G1
	if dB == 2 {
		goto z
	}
	c = l0
	U = l1
	aQ = l2
	aR = l3
	n = l4
	b5 = s
	b6 = s
	b7 = s
	b8 = s
	b9 = s
	aS = s
A:
	dR = m.G1
	if dR == 2 {
		goto B
	}
	t = s
C:
	dY = m.G1
	if dY == 0 {
		goto D
	}
	j = c
	h = b5
	ap = b6
	z = b7
	f = b8
	k = b9
	a3 = aS
E:
	d7 = m.G1
	if d7 == 0 {
		goto F
	}
	aq = ap
G:
	d9 = m.G1
	cI = 0
	if base.B2i32(d9 == cI)|base.B2i32(t == cI) != 0 {
		goto H
	}
I:
	eW = m.G1
	if eW != 0 {
		goto J
	}
	cP = z & -1048577
K:
	bm = aq
	i = cP
j:
	eX = m.G1
	if eX == 0 {
		goto L
	}
	aw = bm
	ax = a3
M:
	eY = m.G1
	if eY == 0 {
		goto N
	}
	ay = j
	bn = aw
	bo = ax
O:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(t == 1) != 0 {
		goto P
	}
	cZ = bn
Q:
	D = ay
	d = cZ
	u = bo
k:
	e4 = m.G1
	if e4 == 0 {
		goto R
	}
	az = n
	aA = h
S:
	e5 = m.G1
	if e5 == 0 {
		goto T
	}
	aB = D
	bq = aA
U:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(t == 2) != 0 {
		goto V
	}
W:
	bD = aB
	v = az
	bE = bq
l:
	fV = m.G1
	if fV == 0 {
		goto X
	}
	H = bD
	aH = bE
Y:
	fW = m.G1
	if fW == 0 {
		goto Z
	}
	bG = aH
aa:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(t == 3) != 0 {
		goto ab
	}
	l = bG
ac:
	f1 = m.G1
	if f1 != 0 {
		goto ad
	}
	I = base.B2i32(0 <= l)
ae:
	f2 = m.G1
	if f2 == 0 {
		goto af
	}
ag:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(t == 4) != 0 {
		goto ah
	}
ai:
	gR = m.G1
	if gR == 0 {
		w = H
		ah = l
		ai = I
		goto b
	}
aj:
	gS = m.G1
	if gS == 0 {
		goto ak
	}
	dl = H
al:
	w = dl
	ah = l
	ai = I
b:
	gV = m.G1
	gW = m.G1
	if gW != 0 {
		goto am
	}
	aj = v
an:
	if aj != 0 {
		goto ao
	}
	dm = 1
ap:
	if dm != 0 {
		goto aq
	}
	r = aj
ar:
	hy = m.G1
	if hy == 0 {
		goto as
	}
at:
	m.StepsLeft = b
	return
z:
	dC = m.G2
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = dE - 44
	dF = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = *(*int32)(unsafe.Add(a, uint32(e)))
	dH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dI = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	dL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dN = *(*int32)(unsafe.Add(a, uint32(e)+32))
	dO = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dP = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = dG
	U = dQ
	aQ = dH
	aR = dI
	n = dJ
	b5 = dK
	b6 = dL
	b7 = dM
	b8 = dN
	b9 = dO
	aS = dP
	goto A
a:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = T
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aR
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = S
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 44
	m.StepsLeft = b
	return
B:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	t = dX
	goto C
D:
	dZ = m.G0
	ca = dZ - 96
	m.G0 = ca
	if n != 0 {
		goto au
	}
	ak = 0
av:
	m.StepsLeft = b - 1
	d1 = Fn12614(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aT = Fn12602(m, c, 58, d1+1)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto aw
	}
	if c&3 == 0 {
		y = c
		goto c
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d2 == 0 {
		goto ax
	}
	al = c + 1
	if al&3 == 0 {
		y = al
		goto c
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if d3 == 0 {
		V = al
		goto d
	}
	am = c + 2
	if am&3 == 0 {
		y = am
		goto c
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if d4 == 0 {
		V = am
		goto d
	}
	cb = 3
	an = c + cb
	if an&cb == 0 {
		y = an
		goto c
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if d5 == 0 {
		V = an
		goto d
	}
	aU = c + 4
	if aU&3 != 0 {
		V = aU
		goto d
	}
	y = aU
c:
	cc = y - 5
	cd = y - 4
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = 4
	cf = cc + ce
	aV = cd + ce
	cg = *(*int32)(unsafe.Add(a, uint32(aV)))
	ch = -2139062144
	if (16843008-cg|cg)&ch == ch {
		cc = cf
		cd = aV
		goto ay
	}
	ci = cf
	aW = aV
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = 1
	ck = ci + cj
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if d6 != 0 {
		ci = ck
		aW = aW + cj
		goto az
	}
	V = ck
d:
	cl = V - c
aA:
	W = cl
	cm = 0
aB:
	if 5 <= W {
		goto aC
	}
	cy = c
	cz = W
	a2 = ak
	cA = aS
aD:
	j = cy
	h = cz
	ap = base.B2i32(a2&1048576 == 0)
	z = a2
	f = ca
	k = cm
	a3 = cA
	goto E
au:
	d0 = *(*int32)(unsafe.Add(a, uint32(n)))
	ak = d0
	goto av
aw:
	W = aT - c
	cm = aT + 1
	goto aB
ax:
	cl = 0
	goto aA
aC:
	aX = c
	aY = 27749662
	cn = 4
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if Y != 0 {
		goto aF
	}
	co = 0
aG:
	if co == 0 {
		goto aH
	}
	if uint32((X-65)&255) < 26 {
		goto aI
	}
	aZ = X
aJ:
	if uint32((Y-65)&255) < 26 {
		goto aK
	}
	a0 = Y
aL:
	if aZ == a0&255 {
		goto aM
	}
	if base.I32_extend8_s(a0) < base.I32_extend8_s(aZ) {
		goto aN
	}
	cs = -1
aO:
	ct = cs
aP:
	ao = ct
aQ:
	if ao != 0 {
		goto aR
	}
	cu = ak | 1048576
aS:
	cv = W - 4
	if ao != 0 {
		goto aT
	}
	cw = cv
aU:
	if ao != 0 {
		goto aV
	}
	cx = 4
aW:
	cy = cx + c
	cz = cw
	a2 = cu
	cA = cv
	goto aD
aF:
	co = X
	goto aG
aH:
	if Y&255 != 0 {
		goto aX
	}
	cp = 0
aY:
	if X != 0 {
		goto aZ
	}
	cq = cp
a0:
	ao = cq
	goto aQ
aX:
	cp = -1
	goto aY
aZ:
	cq = 1
	goto a0
aI:
	aZ = X | 32
	goto aJ
aK:
	a0 = Y | 32
	goto aL
aM:
	a1 = 1
	cr = cn - a1
	if cr == 0 {
		ct = 0
		goto aP
	}
	aX = aX + a1
	aY = aY + a1
	cn = cr
	goto aE
aN:
	cs = 1
	goto aO
aR:
	cu = ak
	goto aS
aT:
	cw = W
	goto aU
aV:
	cx = 0
	goto aW
F:
	if ap != 0 {
		bm = ap
		i = z
		goto j
	}
	a4 = j
	a5 = 27749667
	cB = 4
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if aa != 0 {
		goto a2
	}
	cC = 0
a3:
	if cC == 0 {
		goto a4
	}
	if uint32((Z-65)&255) < 26 {
		goto a5
	}
	a6 = Z
a6:
	if uint32((aa-65)&255) < 26 {
		goto a7
	}
	a7 = aa
a8:
	if a6 == a7&255 {
		goto a9
	}
	if base.I32_extend8_s(a7) < base.I32_extend8_s(a6) {
		goto ba
	}
	cG = -1
bb:
	cH = cG
bc:
	a9 = cH
bd:
	d8 = base.B2i32(a9 == 0)
	if a9 == 0 {
		bm = d8
		i = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = j
	aq = f + 32
	goto G
a2:
	cC = Z
	goto a3
a4:
	if aa&255 != 0 {
		goto be
	}
	cD = 0
bf:
	if Z != 0 {
		goto bg
	}
	cE = cD
bh:
	a9 = cE
	goto bd
be:
	cD = -1
	goto bf
bg:
	cE = 1
	goto bh
a5:
	a6 = Z | 32
	goto a6
a7:
	a7 = aa | 32
	goto a8
a9:
	a8 = 1
	cF = cB - a8
	if cF == 0 {
		cH = 0
		goto bc
	}
	a4 = a4 + a8
	a5 = a5 + a8
	cB = cF
	goto a1
ba:
	cG = 1
	goto bb
H:
	ar = 0
	ea = m.G1
	if ea == 2 {
		goto bi
	}
	ab = U
	ac = 25262157
	B = aq
	cJ = ar
	cK = ar
	ba = ar
bj:
	el = m.G1
	if el == 2 {
		goto bk
	}
	as = ar
bl:
	es = m.G1
	if es == 0 {
		goto bm
	}
	bb = cJ
	o = cK
bn:
	ew = m.G1
	if ew == 0 {
		goto bo
	}
	at = bb
bp:
	ex = m.G1
	cM = 0
	if base.B2i32(ex == cM)|base.B2i32(as == cM) != 0 {
		goto bq
	}
	au = at
br:
	eA = m.G1
	if eA == 0 {
		goto bs
	}
	av = ba
bt:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(as == 1) != 0 {
		goto bu
	}
	bc = B
bv:
	eF = m.G1
	if eF == 0 {
		goto bw
	}
	bd = ab
	be = ac
	bf = bc
bx:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(as == 2) != 0 {
		goto by
	}
m:
	eL = m.G1
	if eL == 0 {
		goto bz
	}
n:
	eV = m.G1
	if eV == 1 {
		N = j
		O = n
		P = h
		Q = aq
		R = z
		S = a3
		T = 0
		goto a
	}
	goto I
bi:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 24
	ee = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(ee)))
	ef = *(*int32)(unsafe.Add(a, uint32(A)))
	eg = *(*int32)(unsafe.Add(a, uint32(A)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ei = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(A)+20))
	ek = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ab = ef
	ac = ek
	B = eg
	cJ = eh
	cK = ei
	ba = ej
	goto bj
e:
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = bl
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 4
	eR = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = bj
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = bk
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + 24
	goto n
bk:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	as = er
	goto bl
bm:
	et = m.G0
	cL = et - 16
	m.G0 = cL
	m.StepsLeft = b - 1
	eu = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bb = base.B2i32(ev == 2)
	o = cL
	goto bn
bo:
	if bb != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = B
	at = o + 8
	goto bp
bq:
	m.StepsLeft = b - 1
	ey = Fn11036(m, at)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		bg = ab
		bh = ac
		bi = B
		bj = at
		bk = ba
		bl = 0
		goto e
	}
	au = ey
	goto br
bs:
	eB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = eB
	goto bt
bu:
	m.StepsLeft = b - 1
	eD = Fn4987(m, ab, au, av, ac, B)
	a = m.M
	b = m.StepsLeft
	cN = 1
	eE = m.G1
	if eE == cN {
		bg = ab
		bh = ac
		bi = B
		bj = au
		bk = av
		bl = cN
		goto e
	}
	bc = eD
	goto bv
bw:
	eG = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bc
	eH = *(*int32)(unsafe.Add(a, _consts[57]))
	bd = eH
	be = eG
	bf = o + 12
	goto bx
by:
	cO = 1
	m.StepsLeft = b - 1
	eJ = Fn10891(m, be, bd, cO, bf)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == cO {
		bg = bd
		bh = be
		bi = bf
		bj = au
		bk = av
		bl = 2
		goto e
	}
	goto m
bz:
	m.G0 = o + 16
	goto n
J:
	cP = z
	goto K
L:
	aw = -1
	ax = base.B2i32(h == 0)
	goto M
N:
	if ax != 0 {
		D = j
		d = aw
		u = ax
		goto k
	}
	cQ = base.B2i32(42 < h)
	if 42 < h {
		D = j
		d = aw
		u = cQ
		goto k
	}
	eZ = base.B2i32(k == 0)
	if k == 0 {
		goto bA
	}
	cR = 0
	cS = base.B2i32(h == cR)
	if cS == cR {
		goto bB
	}
	cU = cS
bC:
	cV = f + 48
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(h+cV))) = uint8(e0)
	cW = cU
	cX = cV
bD:
	ay = cX
	bn = cW
	bo = cQ
	goto O
bA:
	cW = eZ
	cX = j
	goto bD
bB:
	cT = f + 48
	base.MemoryCopy(m, cT, j, h)
	cU = cT
	goto bC
P:
	m.StepsLeft = b - 1
	e2 = Fn4505(m, ay)
	a = m.M
	b = m.StepsLeft
	cY = 1
	e3 = m.G1
	if e3 == cY {
		N = ay
		O = n
		P = h
		Q = bn
		R = i
		S = bo
		T = cY
		goto a
	}
	cZ = e2
	goto Q
R:
	if n != 0 {
		goto bE
	}
bF:
	c0 = 0
	az = c0
	aA = base.B2i32(d < c0)
	goto S
bE:
	*(*int32)(unsafe.Add(a, uint32(n))) = i
	goto bF
T:
	if aA == 0 {
		goto bG
	}
	c3 = base.B2i32(d == -2)
	if d == -2 {
		bD = D
		v = az
		bE = c3
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = D
	aB = f + 16
	bq = c3
	goto U
bG:
	c1 = 0
	if d < c1 {
		bp = c1
		goto o
	}
	c2 = d & 16777215
	e6 = *(*int32)(unsafe.Add(a, _consts[45]))
	if e6 <= c2 {
		bp = 0
		goto o
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c2<<4)+uint32(_consts[46])))
	bp = e7
o:
	bD = D
	v = bp
	bE = aA
	goto l
V:
	aC = 0
	e9 = m.G1
	if e9 == 2 {
		goto bH
	}
	ad = U
	ae = 25289052
	F = aB
	c4 = aC
	c5 = aC
	br = aC
bI:
	fk = m.G1
	if fk == 2 {
		goto bJ
	}
	aD = aC
bK:
	fr = m.G1
	if fr == 0 {
		goto bL
	}
	bs = c4
	p = c5
bM:
	fv = m.G1
	if fv == 0 {
		goto bN
	}
	aE = bs
bO:
	fw = m.G1
	c7 = 0
	if base.B2i32(fw == c7)|base.B2i32(aD == c7) != 0 {
		goto bP
	}
	aF = aE
bQ:
	fz = m.G1
	if fz == 0 {
		goto bR
	}
	aG = br
bS:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(aD == 1) != 0 {
		goto bT
	}
	bt = F
bU:
	fE = m.G1
	if fE == 0 {
		goto bV
	}
	bu = ad
	bv = ae
	bw = bt
bW:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(aD == 2) != 0 {
		goto bX
	}
p:
	fK = m.G1
	if fK == 0 {
		goto bY
	}
q:
	fU = m.G1
	if fU == 1 {
		N = aB
		O = az
		P = bq
		Q = d
		R = i
		S = u
		T = 2
		goto a
	}
	goto W
bH:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 24
	fd = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(fd)))
	fe = *(*int32)(unsafe.Add(a, uint32(E)))
	ff = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(E)+12))
	fh = *(*int32)(unsafe.Add(a, uint32(E)+16))
	fi = *(*int32)(unsafe.Add(a, uint32(E)+20))
	fj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ad = fe
	ae = fj
	F = ff
	c4 = fg
	c5 = fh
	br = fi
	goto bI
f:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = bC
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bz
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bB
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 24
	goto q
bJ:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	aD = fq
	goto bK
bL:
	fs = m.G0
	c6 = fs - 16
	m.G0 = c6
	m.StepsLeft = b - 1
	ft = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	bs = base.B2i32(fu == 2)
	p = c6
	goto bM
bN:
	if bs != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = F
	aE = p + 8
	goto bO
bP:
	m.StepsLeft = b - 1
	fx = Fn11036(m, aE)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		bx = ad
		by = ae
		bz = F
		bA = aE
		bB = br
		bC = 0
		goto f
	}
	aF = fx
	goto bQ
bR:
	fA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aG = fA
	goto bS
bT:
	m.StepsLeft = b - 1
	fC = Fn4987(m, ad, aF, aG, ae, F)
	a = m.M
	b = m.StepsLeft
	c8 = 1
	fD = m.G1
	if fD == c8 {
		bx = ad
		by = ae
		bz = F
		bA = aF
		bB = aG
		bC = c8
		goto f
	}
	bt = fC
	goto bU
bV:
	fF = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bt
	fG = *(*int32)(unsafe.Add(a, _consts[57]))
	bu = fG
	bv = fF
	bw = p + 12
	goto bW
bX:
	c9 = 1
	m.StepsLeft = b - 1
	fI = Fn10891(m, bv, bu, c9, bw)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == c9 {
		bx = bu
		by = bv
		bz = bw
		bA = aF
		bB = aG
		bC = 2
		goto f
	}
	goto p
bY:
	m.G0 = p + 16
	goto q
X:
	da = 0
	H = da
	aH = base.B2i32(k == da)
	goto Y
Z:
	if aH != 0 {
		w = H
		ah = aH
		ai = u
		goto b
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	fX = base.B2i32(db != 45)
	if db != 45 {
		dc = fX
		goto r
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	if bF != 0 {
		dc = bF
		goto r
	}
	w = 2
	ah = bF
	ai = u
	goto b
r:
	bG = dc
	goto aa
ab:
	m.StepsLeft = b - 1
	fZ = Fn4505(m, k)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		N = H
		O = v
		P = bG
		Q = d
		R = i
		S = u
		T = 3
		goto a
	}
	l = fZ
	goto ac
ad:
	I = u
	goto ae
af:
	if I != 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	goto ag
ah:
	aI = 0
	f4 = m.G1
	if f4 == 2 {
		goto bZ
	}
	af = U
	ag = 25289052
	K = f
	dd = aI
	de = aI
	bH = aI
b0:
	gf = m.G1
	if gf == 2 {
		goto b1
	}
	aJ = aI
b2:
	gm = m.G1
	if gm == 0 {
		goto b3
	}
	bI = dd
	q = de
b4:
	gr = m.G1
	if gr == 0 {
		goto b5
	}
	aK = bI
b6:
	gs = m.G1
	dg = 0
	if base.B2i32(gs == dg)|base.B2i32(aJ == dg) != 0 {
		goto b7
	}
	aL = aK
b8:
	gv = m.G1
	if gv == 0 {
		goto b9
	}
	aM = bH
ca:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(aJ == 1) != 0 {
		goto cb
	}
	bJ = K
cc:
	gA = m.G1
	if gA == 0 {
		goto cd
	}
	bK = af
	bL = ag
	bM = bJ
ce:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(aJ == 2) != 0 {
		goto cf
	}
s:
	gG = m.G1
	if gG == 0 {
		goto cg
	}
t:
	gQ = m.G1
	if gQ == 1 {
		N = H
		O = v
		P = l
		Q = d
		R = i
		S = I
		T = 4
		goto a
	}
	goto ai
bZ:
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 - 24
	f8 = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(f8)))
	f9 = *(*int32)(unsafe.Add(a, uint32(J)))
	ga = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gc = *(*int32)(unsafe.Add(a, uint32(J)+16))
	gd = *(*int32)(unsafe.Add(a, uint32(J)+20))
	ge = *(*int32)(unsafe.Add(a, uint32(J)+4))
	af = f9
	ag = ge
	K = ga
	dd = gb
	de = gc
	bH = gd
	goto b0
g:
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = bS
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL + 4
	gM = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(L))) = bN
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = bP
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = bR
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP + 24
	goto t
b1:
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi - 4
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	aJ = gl
	goto b2
b3:
	gn = m.G0
	df = gn - 16
	m.G0 = df
	m.StepsLeft = b - 1
	gp = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	bI = base.B2i32(gq == 2)
	q = df
	goto b4
b5:
	if bI != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = K
	aK = q + 8
	goto b6
b7:
	m.StepsLeft = b - 1
	gt = Fn11036(m, aK)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		bN = af
		bO = ag
		bP = K
		bQ = aK
		bR = bH
		bS = 0
		goto g
	}
	aL = gt
	goto b8
b9:
	gw = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aM = gw
	goto ca
cb:
	m.StepsLeft = b - 1
	gy = Fn4987(m, af, aL, aM, ag, K)
	a = m.M
	b = m.StepsLeft
	dh = 1
	gz = m.G1
	if gz == dh {
		bN = af
		bO = ag
		bP = K
		bQ = aL
		bR = aM
		bS = dh
		goto g
	}
	bJ = gy
	goto cc
cd:
	gB = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = bJ
	gC = *(*int32)(unsafe.Add(a, _consts[57]))
	bK = gC
	bL = gB
	bM = q + 12
	goto ce
cf:
	di = 1
	m.StepsLeft = b - 1
	gE = Fn10891(m, bL, bK, di, bM)
	a = m.M
	b = m.StepsLeft
	gF = m.G1
	if gF == di {
		bN = bK
		bO = bL
		bP = bM
		bQ = aL
		bR = aM
		bS = 2
		goto g
	}
	goto s
cg:
	m.G0 = q + 16
	goto t
ak:
	if i&1048576 != 0 {
		goto ch
	}
	if l == d {
		w = 2
		ah = l
		ai = I
		goto b
	}
ch:
	dj = 0
	if l < dj {
		bT = dj
		goto u
	}
	dk = l & 16777215
	gT = *(*int32)(unsafe.Add(a, _consts[45]))
	if gT <= dk {
		bT = 0
		goto u
	}
	gU = *(*int32)(unsafe.Add(a, uint32(dk<<4)+uint32(_consts[46])))
	bT = gU
u:
	dl = bT
	goto al
am:
	aj = ah
	goto an
ao:
	dm = gV
	goto ap
aq:
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(t == 5) != 0 {
		goto ci
	}
	dw = aj
cj:
	r = dw
	goto ar
ci:
	bU = 0
	gY = m.G1
	if gY == 2 {
		goto ck
	}
	do = bU
	dp = bU
cl:
	g5 = m.G1
	if g5 == 2 {
		goto cm
	}
	dq = bU
cn:
	hc = m.G1
	if hc == 0 {
		goto co
	}
	aN = dp
cp:
	he = m.G1
	if he == 0 {
		goto cq
	}
	bX = do
	aO = aN
cr:
	hh = m.G1
	ds = 0
	if base.B2i32(hh == ds)|base.B2i32(dq == ds) != 0 {
		goto cs
	}
	bY = bX
ct:
	hk = m.G1
	if hk == 0 {
		goto cu
	}
	du = aO
cv:
	aP = du
h:
	hn = m.G1
	if hn == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	hx = m.G1
	if hx == 1 {
		N = w
		O = v
		P = aj
		Q = d
		R = i
		S = ai
		T = 5
		goto a
	}
	dw = bZ
	goto cj
ck:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 8
	g2 = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(dn)))
	g4 = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	do = g4
	dp = g3
	goto cl
cx:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = 0
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = aO
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = bX
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 8
	bZ = 0
	goto i
cm:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	dq = hb
	goto cn
co:
	hd = *(*int32)(unsafe.Add(a, _consts[59]))
	aN = hd
	goto cp
cq:
	if aN != 0 {
		aP = aN
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, _consts[60]))
	if !(0 <= bV) {
		bX = bV
		aO = 0
		goto cr
	}
	dr = bV & 16777215
	hf = *(*int32)(unsafe.Add(a, _consts[45]))
	if dr < hf {
		goto cy
	}
	bW = 0
cz:
	*(*int32)(unsafe.Add(a, _consts[59])) = bW
	bZ = bW
	goto i
cy:
	hg = *(*int32)(unsafe.Add(a, uint32(dr<<4)+uint32(_consts[46])))
	bW = hg
	goto cz
cs:
	m.StepsLeft = b - 1
	hi = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	hj = m.G1
	if hj == 1 {
		goto cx
	}
	bY = hi
	goto ct
cu:
	if bY < 0 {
		aP = aO
		goto h
	}
	dt = bY & 16777215
	hl = *(*int32)(unsafe.Add(a, _consts[45]))
	if hl <= dt {
		aP = 0
		goto h
	}
	hm = *(*int32)(unsafe.Add(a, uint32(dt<<4)+uint32(_consts[46])))
	du = hm
	goto cv
cw:
	bZ = aP
	goto i
as:
	hz = *(*int32)(unsafe.Add(a, _consts[61]))
	if hz == r {
		goto cA
	}
	if w != 0 {
		x = w
		goto v
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[62]))
	if b0 != 0 {
		b2 = b0
		goto w
	}
	dx = *(*int32)(unsafe.Add(a, _consts[63]))
	if dx < 0 {
		b2 = b0
		goto w
	}
	dy = dx & 16777215
	hA = *(*int32)(unsafe.Add(a, _consts[45]))
	if dy < hA {
		goto cB
	}
	b1 = 0
cC:
	*(*int32)(unsafe.Add(a, _consts[62])) = b1
	b2 = b1
w:
	x = b2
v:
	switch x {
	case 0, 2:
		goto x
	default:
	}
	if i&1048576 != 0 {
		b3 = x
		b4 = r
		goto y
	}
	if x == r {
		goto x
	}
	b3 = x
	b4 = r
y:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b3
	*(*int32)(unsafe.Add(a, uint32(aR))) = b4
	m.G0 = f + 96
	goto at
cA:
	x = 0
	goto v
cB:
	hB = *(*int32)(unsafe.Add(a, uint32(dy<<4)+uint32(_consts[46])))
	b1 = hB
	goto cC
x:
	if x == r {
		goto cD
	}
	dz = 0
cE:
	if v != 0 {
		goto cF
	}
	dA = dz
cG:
	b3 = dA
	b4 = 0
	goto y
cD:
	dz = r
	goto cE
cF:
	dA = r
	goto cG
}
func Fn6323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cw, cx, cy, cz, cA, u, cB, cC, cD, cE, cF, cG, cH, cI, w int32
	var f, e, bs, bt, aM, aN, U, cJ, cK, cL, cM, cN, cO, cP, i, cQ int32
	var cR, bu, V, c, cS, bv, cT, cU, bw, aO, bx, cV, cW, J, K, L int32
	var cX, cY, by, aP, cZ, c0, c1, c2, c3, bz, c4, c5, A, bA, c6, c7 int32
	var c8, c9, da, db, dc, aQ, dd, bB, W, bC, de, X, df, bD, dg, dh int32
	var aR, di, N, bE, dj, dk, aS, dl, dm, bF, dn, bG, do, bH, bI, bJ int32
	var dp, dq, dr, ds, dt, du, bK, dv, dw, dx, aT, dy, Y, dz, bL, j int32
	var g, dA, bM, B, dB, Z, aa, bN, aU, O, d, dC, ab, dD, dE, dF int32
	var bO, dG, bP, y, dH, bQ, dI, ac, aV, dJ, dK, dL, ad, P, bR, dM int32
	var C, dN, dO, dP, ae, bS, af, bT, x, dQ, ag, dR, dS, dT, aW, ah int32
	var bU, D, ai, E, dU, bV, dV, dW, bW, dX, aj, F, dY, dZ, d0, aX int32
	var d1, d2, bX, bY, bZ, Q, aY, ak, al, am, d3, an, d4, aZ, d5, d6 int32
	var d7, d8, d9, G, ea, eb, ec, ed, ee, ef, a0, a1, a2, ao, b0, b1 int32
	var eg, eh, ei, ej, ek, el, em, b2, en, eo, a3, b3, a4, a5, ep, b4 int32
	var eq, er, b5, es, et, eu, ev, ew, ex, ey, H, ez, eA, eB, b6, eC int32
	var b7, a6, a7, a8, ap, a9, eD, aq, ar, as, at, au, eE, av, eF, eG int32
	var eH, eI, eJ, aw, eK, eL, eM, eN, ax, ba, b8, bb, eO, eP, eQ, eR int32
	var eS, eT, eU, bc, eV, eW, b9, ay, eX, ca, eY, eZ, az, e0, bd, e1 int32
	var be, e2, e3, bf, bg, bh, e4, e5, cb, e6, e7, e8, cc, cd, ce, cf int32
	var e9, fa, fb, fc, fd, fe, aA, ff, fg, fh, cg, fi, ch, fj, fk, aB int32
	var fl, bi, fm, fn, fo, fp, fq, ci, fr, fs, R, cj, ft, fu, fv, fw int32
	var fx, fy, fz, bj, fA, fB, ck, S, cl, fC, fD, cm, fE, fF, fG, fH int32
	var bk, fI, cn, fJ, fK, co, cp, fL, fM, fN, fO, fP, fQ, cq, fR, fS int32
	var fT, fU, fV, T, aC, aD, aE, aF, aG, aH, fW, fX, fY, fZ, f0, f1 int32
	var bl, f2, f3, f4, aI, bm, bn, f5, f6, f7, f8, f9, ga, gb, bo, gc int32
	var cr, gd, ge, bp, gf, cs, gg, gh, ct, cu, gi, gj, gk, gl, gm, gn int32
	var bq, gp, gq, gr, gs, gt, k, l, n, o, p, q, r, s, gu, gv int32
	var gw, gx, gy, gz, v, gA, gB, gC int32
	var gD, h, gE, cv, I, aJ, br, aK, aL, t int64
	_ = e5
	z = 0
	cw = m.G1
	if cw == 2 {
		goto n
	}
	w = l0
	f = l1
	e = l2
	bs = z
	bt = z
	aM = z
	aN = z
	U = z
	h = 0
o:
	cJ = m.G1
	if cJ == 2 {
		goto p
	}
	i = z
q:
	cQ = m.G1
	if cQ == 0 {
		goto r
	}
	V = bs
	c = bt
s:
	cS = m.G1
	if cS == 0 {
		goto t
	}
	J = V
	K = aM
	L = aN
u:
	cX = m.G1
	if cX|K == 0 {
		goto v
	}
	cY = m.G1
	by = 0
	if base.B2i32(cY == by)|base.B2i32(i == by) != 0 {
		goto w
	}
	Y = U
x:
	dz = m.G1
	if dz == 0 {
		goto y
	}
	j = w
	g = Y
e:
	dA = m.G1
	if dA == 0 {
		goto z
	}
	aU = J
	O = K
	d = L
A:
	dC = m.G1
	if dC == 0 {
		goto B
	}
	ab = aU
C:
	dD = m.G1
	if dD|ab != 0 {
		goto D
	}
	y = d >> 1
E:
	dH = m.G1
	if dH == 0 {
		goto F
	}
	ac = j
	aV = O
G:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(i == 2) != 0 {
		goto H
	}
I:
	dL = m.G1
	if dL == 0 {
		goto J
	}
	ad = ac
	P = y
	bR = aV
K:
	dM = m.G1
	if dM != 0 {
		goto L
	}
	C = c + 36
M:
	dN = m.G1
	if base.B2i32(dN == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
O:
	dP = m.G1
	if dP == 0 {
		goto P
	}
	af = ad
	bT = P
	x = C
Q:
	dQ = m.G1
	if dQ != 0 {
		goto R
	}
	ag = c + 36
S:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(i == 4) != 0 {
		goto T
	}
U:
	dT = m.G1
	if dT == 0 {
		goto V
	}
	D = af
	ai = f
	E = ag
W:
	dU = m.G1
	if dU|ai == 0 {
		goto X
	}
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(i == 5) != 0 {
		goto Y
	}
	cv = h
Z:
	bW = ai
	I = cv
aa:
	dX = m.G1
	if dX == 0 {
		goto ab
	}
	aj = bW
	F = e
ac:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(i == 6) != 0 {
		goto ad
	}
	aX = aj
ae:
	d1 = m.G1
	if d1 == 0 {
		goto af
	}
	bZ = aX
ag:
	Q = D
	aY = bZ
	ak = F
	al = E
	am = x
	aJ = I
f:
	d3 = m.G1
	if d3 != 0 {
		goto ah
	}
	an = c + 36
ai:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(i == 7) != 0 {
		goto aj
	}
	b7 = al
ak:
	a6 = Q
	a7 = an
	a8 = ak
	ap = b7
	a9 = am
	br = aJ
g:
	eD = m.G1
	if eD == 0 {
		goto al
	}
	aq = a6
	ar = a7
	as = a8
	at = ap
	au = a9
	aK = br
am:
	eE = m.G1
	if base.B2i32(eE == 0)|base.B2i32(i == 8) != 0 {
		goto an
	}
	ch = aq
ao:
	fj = m.G1
	if fj == 0 {
		goto ap
	}
	aB = ch
aq:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(i == 9) != 0 {
		goto ar
	}
as:
	fV = m.G1
	if fV == 0 {
		goto at
	}
	T = aB
	aC = ar
	aD = as
	aE = at
	aF = au
	aG = d
	aH = g
	aL = aK
b:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(i == 10) != 0 {
		goto au
	}
av:
	gt = m.G1
	if gt == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 40
	cA = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	cC = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cG = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cH = *(*int32)(unsafe.Add(a, uint32(u)+28))
	gD = *(*int64)(unsafe.Add(a, uint32(u)+32))
	cI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	w = cB
	f = cI
	e = cC
	bs = cD
	bt = cE
	aM = cF
	aN = cG
	U = cH
	h = gD
	goto o
a:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = s
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = r
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = t
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 40
	m.StepsLeft = b
	return 0
p:
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM - 4
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	i = cP
	goto q
r:
	cR = m.G0
	bu = cR - 48
	m.G0 = bu
	V = base.B2i32(w <= 0)
	c = bu
	goto s
t:
	if V != 0 {
		T = w
		aC = f
		aD = e
		aE = V
		aF = aM
		aG = aN
		aH = U
		aL = h
		goto b
	}
	bv = 2
	cT = *(*int32)(unsafe.Add(a, uint32(w<<(uint(bv)%32)+f-4)))
	cU = m.G0
	bw = 16
	aO = cU - bw
	m.G0 = aO
	m.StepsLeft = b - 1
	bx = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bx
	cV = *(*int32)(unsafe.Add(a, uint32(bx+8)))
	m.StepsLeft = b - 1
	cW = Fn10718(m, cV)
	a = m.M
	b = m.StepsLeft
	m.G0 = aO + bw
	J = cT
	K = cW
	L = bv
	goto u
v:
	j = w
	g = 2
	goto e
w:
	aP = 0
	cZ = m.G1
	if cZ == 2 {
		goto ax
	}
	A = J
	bA = aP
ay:
	c6 = m.G1
	if c6 == 2 {
		goto az
	}
	aQ = aP
aA:
	dd = m.G1
	if dd == 0 {
		goto aB
	}
	W = bA
	bC = aP
aC:
	de = m.G1
	if de == 0 {
		goto aD
	}
	X = W
aE:
	df = m.G1
	bD = 0
	if base.B2i32(df == bD)|base.B2i32(aQ == bD) != 0 {
		goto aF
	}
	aR = A
aG:
	di = m.G1
	if di == 0 {
		goto aH
	}
	N = aR
	bE = X
aI:
	dj = m.G1
	if dj == 0 {
		goto aJ
	}
	aS = bE
aK:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(aQ == 1) != 0 {
		goto aL
	}
	bG = N
aM:
	do = m.G1
	if do == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dy = m.G1
	if dy == 1 {
		k = w
		l = f
		n = e
		o = J
		p = K
		q = L
		r = U
		t = h
		s = 0
		goto a
	}
	Y = aT
	goto x
ax:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 8
	c3 = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(bz)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	A = c4
	bA = c5
	goto ay
h:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bJ
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bH
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = bI
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 8
	aT = 0
	goto c
az:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	aQ = dc
	goto aA
aB:
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	W = bB
	bC = bB & 32768
	goto aC
aD:
	if bC != 0 {
		N = A
		bE = W
		goto aI
	}
	X = int32(uint32(W)>>16) & 15
	goto aE
aF:
	m.StepsLeft = b - 1
	dg = Fn5896(m, A, X)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		bH = A
		bI = X
		bJ = 0
		goto h
	}
	aR = dg
	goto aG
aH:
	aT = aR
	goto c
aJ:
	dk = *(*int32)(unsafe.Add(a, uint32(N+28)))
	aS = dk
	goto aK
aL:
	m.StepsLeft = b - 1
	dm = Fn5896(m, N, aS)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dn = m.G1
	if dn == bF {
		bH = N
		bI = aS
		bJ = bF
		goto h
	}
	bG = dm
	goto aM
aN:
	aT = bG
	goto c
y:
	bL = w - 1
	if bL != 0 {
		j = bL
		g = Y
		goto e
	}
	T = 0
	aC = f
	aD = e
	aE = J
	aF = K
	aG = L
	aH = Y
	aL = h
	goto b
z:
	bM = 1
	if uint32(bM) < uint32(j) {
		goto aO
	}
	B = bM
aP:
	if uint32(j) <= uint32(B) {
		goto aQ
	}
	dB = *(*int32)(unsafe.Add(a, uint32(B<<2+f)))
	Z = dB
	aa = B + 1
aR:
	if aa+base.B2i32(uint32(aa) < uint32(j)) != j {
		T = j
		aC = f
		aD = e
		aE = aa
		aF = B
		aG = Z
		aH = g
		aL = h
		goto b
	}
	bN = 2
	aU = bN
	O = base.B2i32(Z == bN)
	d = Z
	goto A
aO:
	B = 2
	goto aP
aQ:
	Z = L
	aa = B
	goto aR
B:
	if O != 0 {
		ad = j
		P = aU
		bR = O
		goto K
	}
	ab = base.B2i32(d&1 == 0)
	goto C
D:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(i == 1) != 0 {
		goto aS
	}
	bP = ab
aT:
	y = bP
	goto E
aS:
	m.StepsLeft = b - 1
	dF = Fn7346(m, d)
	a = m.M
	b = m.StepsLeft
	bO = 1
	dG = m.G1
	if dG == bO {
		k = j
		l = f
		n = e
		o = ab
		p = O
		q = d
		r = g
		t = h
		s = bO
		goto a
	}
	bP = dF
	goto aT
F:
	bQ = base.B2i32(0 <= y)
	if 0 <= y {
		af = j
		bT = y
		x = bQ
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	dI = *(*int32)(unsafe.Add(a, _consts[13]))
	ac = dI
	aV = bQ
	goto G
H:
	m.StepsLeft = b - 1
	Fn4979(m, ac, 25235242, c)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		k = ac
		l = f
		n = e
		o = y
		p = aV
		q = d
		r = g
		t = h
		s = 2
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	C = bR
	goto M
N:
	m.StepsLeft = b - 1
	Fn6448(m, e, ad, f, g, C)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == 1 {
		k = ad
		l = f
		n = e
		o = P
		p = C
		q = d
		r = g
		t = h
		s = 3
		goto a
	}
	goto O
P:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bS = base.B2i32(ae != 2)
	if ae != 2 {
		Q = ae
		aY = bS
		ak = e
		al = P
		am = C
		aJ = h
		goto f
	}
	a6 = ae
	a7 = bS
	a8 = e
	ap = P
	a9 = C
	br = h
	goto g
R:
	ag = bT
	goto S
T:
	m.StepsLeft = b - 1
	Fn6448(m, e, af, f, g, ag)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		k = af
		l = f
		n = e
		o = ag
		p = x
		q = d
		r = g
		t = h
		s = 4
		goto a
	}
	goto U
V:
	aW = 2
	ah = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if ah == aW {
		a6 = ah
		a7 = f
		a8 = e
		ap = aW
		a9 = x
		br = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ah
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bU
	D = ah
	ai = base.B2i32(d&1 == bU)
	E = aW
	goto W
X:
	bV = d >> 1
	bW = bV
	I = base.I64_extend_i32_s(bV)
	goto aa
Y:
	m.StepsLeft = b - 1
	gE = Fn7374(m, d)
	a = m.M
	b = m.StepsLeft
	dW = m.G1
	if dW == 1 {
		k = D
		l = ai
		n = e
		o = E
		p = x
		q = d
		r = g
		t = h
		s = 5
		goto a
	}
	cv = gE
	goto Z
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	aj = c + 8
	F = c + 4
	goto ac
ad:
	m.StepsLeft = b - 1
	dZ = Fn5192(m, 3220, aj, F)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		k = D
		l = aj
		n = F
		o = E
		p = x
		q = d
		r = g
		t = I
		s = 6
		goto a
	}
	aX = dZ
	goto ae
af:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d2 != 0 {
		aq = D
		ar = aX
		as = F
		at = E
		au = x
		aK = I
		goto am
	}
	bX = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bY = base.B2i32(bX != 2)
	if bX != 2 {
		Q = D
		aY = bY
		ak = F
		al = E
		am = x
		aJ = I
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 1
	bZ = bY
	goto ag
ah:
	an = aY
	goto ai
aj:
	aZ = 0
	d5 = m.G1
	if d5 == 2 {
		goto aU
	}
	a0 = 3221
	a1 = an
	a2 = 3218
	ao = Q
	b0 = aZ
	b1 = aZ
aV:
	eg = m.G1
	if eg == 2 {
		goto aW
	}
	b2 = aZ
aX:
	en = m.G1
	if en == 0 {
		goto aY
	}
	a4 = b0
	a5 = b1
aZ:
	ep = m.G1
	b4 = 0
	if base.B2i32(ep == b4)|base.B2i32(b2 == b4) != 0 {
		goto a0
	}
	b5 = ao
a1:
	es = m.G1
	if es == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eC = m.G1
	if eC == 1 {
		k = Q
		l = an
		n = ak
		o = al
		p = am
		q = d
		r = g
		t = aJ
		s = 7
		goto a
	}
	b7 = b6
	goto ak
aU:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 24
	d9 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = *(*int32)(unsafe.Add(a, uint32(G)))
	eb = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ec = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ed = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(G)+16))
	ef = *(*int32)(unsafe.Add(a, uint32(G)+20))
	a0 = ea
	a1 = eb
	a2 = ec
	ao = ed
	b0 = ef
	b1 = ee
	goto aV
a3:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = a4
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 24
	b6 = 0
	goto i
aW:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	b2 = em
	goto aX
aY:
	eo = m.G0
	a3 = eo - 16
	m.G0 = a3
	m.StepsLeft = b - 1
	b3 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = b3
	a4 = b3
	a5 = a3
	goto aZ
a0:
	m.StepsLeft = b - 1
	eq = Fn5193(m, a4, a0, a1, a2, ao)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		goto a3
	}
	b5 = eq
	goto a1
a2:
	m.G0 = a5 + 16
	b6 = b5
	goto i
al:
	m.G0 = c + 48
	m.StepsLeft = b
	return ap
an:
	av = 0
	eF = m.G1
	if eF == 2 {
		goto a4
	}
	ax = aq
	ba = av
	b8 = av
	bb = av
a5:
	eO = m.G1
	if eO == 2 {
		goto a6
	}
	bc = av
a7:
	eV = m.G1
	if eV == 0 {
		goto a8
	}
	ay = b8
a9:
	eX = m.G1
	ca = 0
	if base.B2i32(eX == ca)|base.B2i32(bc == ca) != 0 {
		goto ba
	}
	az = ax
bb:
	e0 = m.G1
	if e0 != 0 {
		goto bc
	}
	bd = base.B2i32(az == 0)
bd:
	e1 = m.G1
	if e1 == 0 {
		goto be
	}
	bf = az
	bg = bd
	bh = bb
bf:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(bc == 1) != 0 {
		goto bg
	}
bh:
	e7 = m.G1
	if e7 == 0 {
		goto bi
	}
d:
	e8 = m.G1
	if e8 == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fi = m.G1
	if fi == 1 {
		k = aq
		l = ar
		n = as
		o = at
		p = au
		q = d
		r = g
		t = aK
		s = 8
		goto a
	}
	ch = cg
	goto ao
a4:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 16
	eJ = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eK = *(*int32)(unsafe.Add(a, uint32(aw)))
	eL = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	ax = eK
	ba = eN
	b8 = eL
	bb = eM
	goto a5
k:
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = cf
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 4
	fe = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = cc
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(aA)+12)) = ce
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 16
	cg = 0
	goto j
a6:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bc = eU
	goto a7
a8:
	eW = m.G0
	b9 = eW - 16
	m.G0 = b9
	ay = b9
	goto a9
ba:
	m.StepsLeft = b - 1
	eY = Fn6247(m, ax)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		cc = ax
		cd = ba
		ce = bb
		cf = 0
		goto k
	}
	az = eY
	goto bb
bc:
	bd = ba
	goto bd
be:
	if bd != 0 {
		goto d
	}
	be = az + 16
	e2 = *(*int32)(unsafe.Add(a, uint32(be)))
	if e2 == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn8127(m)
	a = m.M
	b = m.StepsLeft
	e3 = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = be
	bg = e3
	bh = ay + 12
	goto bf
bg:
	m.StepsLeft = b - 1
	e5 = Fn8130(m, bg, bh, 0)
	a = m.M
	b = m.StepsLeft
	cb = 1
	e6 = m.G1
	if e6 == cb {
		cc = bf
		cd = bg
		ce = bh
		cf = cb
		goto k
	}
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(bf))) = 0
	goto d
bj:
	m.G0 = ay + 16
	cg = 2
	goto j
ap:
	fk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aB = fk
	goto aq
ar:
	bi = 0
	fm = m.G1
	if fm == 2 {
		goto bk
	}
	R = aB
	cj = bi
bl:
	ft = m.G1
	if ft == 2 {
		goto bm
	}
	bj = bi
bn:
	fA = m.G1
	if fA == 0 {
		goto bo
	}
	S = cj
	cl = bi
bp:
	fC = m.G1
	if fC == 0 {
		goto bq
	}
br:
	fD = m.G1
	cm = 0
	if base.B2i32(fD == cm)|base.B2i32(bj == cm) != 0 {
		goto bs
	}
bt:
	fF = m.G1
	if fF == 0 {
		goto bu
	}
bv:
	fG = m.G1
	if fG == 0 {
		goto bw
	}
	bk = S
bx:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(bj == 1) != 0 {
		goto by
	}
bz:
	fK = m.G1
	if fK == 0 {
		goto bA
	}
bB:
	fU = m.G1
	if fU == 1 {
		k = aB
		l = ar
		n = as
		o = at
		p = au
		q = d
		r = g
		t = aK
		s = 9
		goto a
	}
	goto as
bk:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 8
	fq = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(fq)))
	fr = *(*int32)(unsafe.Add(a, uint32(ci)))
	fs = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	R = fr
	cj = fs
	goto bl
l:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = cp
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = R
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = co
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 8
	goto bB
bm:
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw - 4
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	bj = fz
	goto bn
bo:
	fB = m.G0
	ck = fB - 16
	m.G0 = ck
	S = ck
	cl = base.B2i32(4294967287 < uint32(R-9))
	goto bp
bq:
	if cl != 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	goto br
bs:
	m.StepsLeft = b - 1
	Fn5009(m, 25295044, S)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		co = S
		cp = 0
		goto l
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	m.StepsLeft = b - 1
	fH = Fn5160(m)
	a = m.M
	b = m.StepsLeft
	bk = fH
	goto bx
by:
	m.StepsLeft = b - 1
	Fn5185(m, bk, R)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fJ = m.G1
	if fJ == cn {
		co = bk
		cp = cn
		goto l
	}
	goto bz
bA:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	fX = m.G1
	if fX == 2 {
		goto bC
	}
	aI = T
	bm = 1
	bn = 4
bD:
	f5 = m.G1
	if f5 == 2 {
		goto bE
	}
	bo = 0
bF:
	gc = m.G1
	cr = 0
	if base.B2i32(gc == cr)|base.B2i32(bo == cr) != 0 {
		goto bG
	}
	bp = aI
bH:
	gf = m.G1
	if base.B2i32(gf == 0)|base.B2i32(bo == 1) != 0 {
		goto bI
	}
bJ:
	gh = m.G1
	if gh == 0 {
		goto bK
	}
bL:
	gs = m.G1
	if gs == 1 {
		k = T
		l = aC
		n = aD
		o = aE
		p = aF
		q = aG
		r = aH
		t = aL
		s = 10
		goto a
	}
	goto av
bC:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 12
	f1 = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(f1)))
	f2 = *(*int32)(unsafe.Add(a, uint32(bl)))
	f3 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	f4 = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	aI = f2
	bm = f3
	bn = f4
	goto bD
m:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = cu
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = ct
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(bq)+8)) = bn
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 12
	goto bL
bE:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	bo = gb
	goto bF
bG:
	m.StepsLeft = b - 1
	gd = Fn10738(m, aI, bm, bn)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		ct = aI
		cu = 0
		goto m
	}
	bp = gd
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn5150(m, bp)
	a = m.M
	b = m.StepsLeft
	cs = 1
	gg = m.G1
	if gg == cs {
		ct = bp
		cu = cs
		goto m
	}
	goto bJ
bK:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bv, bw, bx, by, bz, u, bA, bB, bC, bD, bE, bF, bG, y, E int32
	var F, aK, aL, H, I, bH, bI, bJ, bK, bL, bM, bN, j, bO, bP, aM int32
	var c, J, bQ, g, bR, aN, bS, bT, i, bU, bV, bW, K, G, d, f int32
	var bX, bY, aO, bZ, z, b0, L, b1, v, A, b2, b3, b4, N, b5, aP int32
	var aQ, b6, aR, O, ae, af, P, B, aS, aT, ag, ah, aU, aV, ai, aW int32
	var aX, aY, aj, ak, Q, w, e, b7, aZ, b8, a0, b9, a1, ca, a2, cb int32
	var a3, cc, a4, cd, k, h, a5, a6, al, am, R, an, ce, a7, cf, cg int32
	var ch, ci, cj, a8, ck, cl, S, a9, cm, cn, co, cp, cq, cr, cs, ba int32
	var ct, cu, T, cv, bb, ao, cw, cx, C, cy, bc, cz, bd, cA, cB, cC int32
	var cD, cE, cF, be, cG, cH, cI, bf, cJ, bg, ap, aq, ar, U, cK, V int32
	var as, at, au, av, aw, cL, bh, bi, cM, cN, cO, cP, cQ, ax, cR, cS int32
	var cT, W, ay, az, cU, cV, cW, cX, cY, cZ, c0, aA, c1, bj, c2, c3 int32
	var aB, c4, bk, c5, c6, bl, bm, c7, c8, c9, da, db, dc, aC, dd, de int32
	var df, dg, dh, bn, aD, aE, aF, aG, aH, di, dj, X, dk, dl, dm, aI int32
	var Y, Z, aa, ab, ac, dn, do, ad, dp, dq, dr, bo, bp, bq, br, bs int32
	var bt, bu, ds, dt, aJ, du, dv, dw, l, n, o, p, q, r, s, t int32
	var dx, dy, dz, dA, dB, dC, x, dD, dE, dF int32
	var dG, dH, dI, dJ, dK int64
	D = 0
	bv = m.G1
	if bv == 2 {
		goto h
	}
	y = l0
	E = l1
	F = l2
	aK = D
	aL = D
	H = D
	I = D
i:
	bH = m.G1
	if bH == 2 {
		goto j
	}
	j = D
k:
	bO = m.G1
	if bO == 0 {
		goto l
	}
	c = aK
	J = aL
m:
	bQ = m.G1
	if bQ == 0 {
		goto n
	}
	g = J
o:
	bR = m.G1
	aN = 0
	if base.B2i32(bR == aN)|base.B2i32(j == aN) != 0 {
		goto p
	}
	i = y
q:
	bU = m.G1
	if bU == 0 {
		goto r
	}
	K = E
	G = F
	d = H
	f = I
s:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(j == 1) != 0 {
		goto t
	}
	z = K
u:
	b0 = m.G1
	if b0 == 0 {
		goto v
	}
	v = z
	A = G
w:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
	N = i
y:
	b5 = m.G1
	if b5 == 0 {
		goto z
	}
	aQ = N
A:
	b6 = m.G1
	if b6 == 0 {
		goto B
	}
	al = aQ
	am = v
	R = A
	an = g
C:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
	bg = al
E:
	ap = am
	aq = R
	ar = an
	U = bg
c:
	cK = m.G1
	if cK == 0 {
		goto F
	}
	V = U
	as = ap
	at = aq
	au = ar
	av = d
	aw = f
G:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(j == 4) != 0 {
		goto H
	}
I:
	dh = m.G1
	if dh == 0 {
		goto J
	}
	bn = V
	aD = as
	aE = at
	aF = au
	aG = av
	aH = aw
K:
	di = m.G1
	if di == 0 {
		goto L
	}
	X = bn
M:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(j == 5) != 0 {
		goto N
	}
O:
	dm = m.G1
	if dm == 0 {
		goto P
	}
	aI = X
	Y = aD
	Z = aE
	aa = aF
	ab = aG
	ac = aH
d:
	dn = m.G1
	if dn == 0 {
		goto Q
	}
	ad = aI
R:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(j == 6) != 0 {
		goto S
	}
T:
	dr = m.G1
	if dr == 0 {
		goto U
	}
	bo = ad
	bp = Y
	bq = Z
	br = c
	bs = aa
	bt = ab
	bu = ac
V:
	ds = m.G1
	if ds == 0 {
		goto W
	}
	aJ = bo
X:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(j == 7) != 0 {
		goto Y
	}
Z:
	dw = m.G1
	if dw == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 28
	bz = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(u)))
	bB = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(u)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+20))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+24))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+4))
	y = bA
	E = bG
	F = bB
	aK = bC
	aL = bD
	H = bE
	I = bF
	goto i
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = t
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = s
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 28
	m.StepsLeft = b
	return 0
j:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	j = bN
	goto k
l:
	bP = m.G0
	aM = bP - 16
	m.G0 = aM
	c = aM
	J = base.B2i32(3 <= uint32(y))
	goto m
n:
	if J != 0 {
		V = y
		as = E
		at = F
		au = J
		av = H
		aw = I
		goto G
	}
	g = c + 4
	goto o
p:
	m.StepsLeft = b - 1
	bS = Fn6616(m, F, y, E, g, c)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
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
	i = bS
	goto q
r:
	bV = *(*int32)(unsafe.Add(a, uint32(c)))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = c + 12
	G = c + 8
	d = bV
	f = bW
	goto s
t:
	m.StepsLeft = b - 1
	bY = Fn6536(m, i, K, G)
	a = m.M
	b = m.StepsLeft
	aO = 1
	bZ = m.G1
	if bZ == aO {
		l = i
		n = K
		o = G
		p = c
		q = g
		r = d
		s = f
		t = aO
		goto a
	}
	z = bY
	goto u
v:
	if z == 0 {
		bn = i
		aD = z
		aE = G
		aF = g
		aG = d
		aH = f
		goto K
	}
	L = d + f
	if uint32(L) < uint32(f) {
		aI = i
		Y = z
		Z = L
		aa = g
		ab = d
		ac = f
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if uint32(b1) < uint32(L) {
		aI = i
		Y = z
		Z = L
		aa = g
		ab = d
		ac = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	v = c + 12
	A = c + 8
	goto w
x:
	m.StepsLeft = b - 1
	b3 = Fn6536(m, i, v, A)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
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
	N = b3
	goto y
z:
	aP = base.B2i32(N == 0)
	if N == 0 {
		bo = aP
		bp = v
		bq = A
		br = c
		bs = g
		bt = d
		bu = f
		goto V
	}
	aQ = aP
	goto A
B:
	if d == 0 {
		ap = v
		aq = A
		ar = g
		U = 1
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = aR + f
	ae = int32(uint32(d) >> 3)
	if ae == 0 {
		goto ab
	}
	af = ae & 3
	P = 0
	if 32 <= uint32(d) {
		goto ac
	}
	aU = P
	aV = P
ad:
	ai = aR + (f + aV<<3)
	aW = af
	aX = aU
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = *(*int64)(unsafe.Add(a, uint32(ai)))
	aY = base.I32_wrap_i64(base.I64_popcnt(dK)) + aX
	aj = aW - 1
	if aj != 0 {
		ai = ai + 8
		aW = aj
		aX = aY
		goto ae
	}
	ak = aj
	Q = aY
e:
	w = d & 7
	if w == 0 {
		k = ak
		h = Q
		goto b
	}
	e = O + d&-8
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aZ = base.I32_popcnt(b7) + Q
	if w == 1 {
		k = e
		h = aZ
		goto b
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	a0 = base.I32_popcnt(b8) + aZ
	if w == 2 {
		k = e
		h = a0
		goto b
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(e+2))))
	a1 = base.I32_popcnt(b9) + a0
	if w == 3 {
		k = e
		h = a1
		goto b
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	a2 = base.I32_popcnt(ca) + a1
	if w == 4 {
		k = e
		h = a2
		goto b
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(e+4))))
	a3 = base.I32_popcnt(cb) + a2
	if w == 5 {
		k = e
		h = a3
		goto b
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	a4 = base.I32_popcnt(cc) + a3
	if w == 6 {
		k = e
		h = a4
		goto b
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	k = e
	h = a4 + base.I32_popcnt(cd)
b:
	a5 = 1
	a6 = base.B2i32(1073741823 < uint32(h))
	if a6 == 0 {
		ap = k
		aq = h
		ar = O
		U = h<<(uint(a5)%32) | a5
		goto c
	}
	al = a6
	am = k
	R = h
	an = O
	goto C
ab:
	ak = v
	Q = 0
	goto e
ac:
	B = O
	aS = P
	aT = P
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = *(*int64)(unsafe.Add(a, uint32(B+24)))
	dH = *(*int64)(unsafe.Add(a, uint32(B+16)))
	dI = *(*int64)(unsafe.Add(a, uint32(B+8)))
	dJ = *(*int64)(unsafe.Add(a, uint32(B)))
	ag = base.I32_wrap_i64(base.I64_popcnt(dG)) + (base.I32_wrap_i64(base.I64_popcnt(dH)) + (base.I32_wrap_i64(base.I64_popcnt(dI)) + (base.I32_wrap_i64(base.I64_popcnt(dJ)) + aS)))
	ah = aT + 4
	if ae&536870908 != ah {
		B = B + 32
		aS = ag
		aT = ah
		goto af
	}
	if af == 0 {
		ak = af
		Q = ag
		goto e
	}
	aU = ag
	aV = ah
	goto ad
D:
	a7 = 0
	cf = m.G1
	if cf == 2 {
		goto ag
	}
	S = R
	a9 = a7
ah:
	cm = m.G1
	if cm == 2 {
		goto ai
	}
	ba = a7
aj:
	ct = m.G1
	if ct == 0 {
		goto ak
	}
	T = a9
al:
	cv = m.G1
	bb = 0
	if base.B2i32(cv == bb)|base.B2i32(ba == bb) != 0 {
		goto am
	}
	C = T
an:
	cy = m.G1
	if cy == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cJ = m.G1
	if cJ == 1 {
		l = al
		n = am
		o = R
		p = c
		q = an
		r = d
		s = f
		t = 3
		goto a
	}
	bg = bf
	goto E
ag:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 8
	cj = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(cj)))
	ck = *(*int32)(unsafe.Add(a, uint32(a8)))
	cl = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	S = ck
	a9 = cl
	goto ah
ap:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = 0
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(be))) = S
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = T
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 8
	bf = 0
	goto f
ai:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ba = cs
	goto aj
ak:
	cu = *(*int32)(unsafe.Add(a, _consts[8]))
	T = cu
	goto al
am:
	ao = 1
	m.StepsLeft = b - 1
	cw = Fn4117(m, T, ao, ao)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == ao {
		goto ap
	}
	C = cw
	goto an
ao:
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if bc&16384 != 0 {
		goto aq
	}
	cz = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = S
	bd = 1
ar:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = bd
	bf = C
	goto f
aq:
	*(*int32)(unsafe.Add(a, uint32(C))) = bc&-16744449 | 32768
	bd = S
	goto ar
F:
	m.G0 = c + 16
	m.StepsLeft = b
	return U
H:
	bh = 0
	bi = 2
	cM = m.G1
	if cM == bi {
		goto as
	}
	W = V
	ay = bh
	az = bi
at:
	cU = m.G1
	if cU == 2 {
		goto au
	}
	aA = bh
av:
	c1 = m.G1
	bj = 0
	if base.B2i32(c1 == bj)|base.B2i32(aA == bj) != 0 {
		goto aw
	}
	aB = W
ax:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(aA == 1) != 0 {
		goto ay
	}
az:
	c6 = m.G1
	if c6 == 0 {
		goto aA
	}
aB:
	dg = m.G1
	if dg == 1 {
		l = V
		n = as
		o = at
		p = c
		q = au
		r = av
		s = aw
		t = 4
		goto a
	}
	goto I
as:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 12
	cQ = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(ax)))
	cS = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	W = cR
	ay = cS
	az = cT
	goto at
g:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = bm
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bl
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = az
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 12
	goto aB
au:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	aA = c0
	goto av
aw:
	m.StepsLeft = b - 1
	c2 = Fn10738(m, W, ay, az)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		bl = W
		bm = 0
		goto g
	}
	aB = c2
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5150(m, aB)
	a = m.M
	b = m.StepsLeft
	bk = 1
	c5 = m.G1
	if c5 == bk {
		bl = aB
		bm = bk
		goto g
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	dj = *(*int32)(unsafe.Add(a, _consts[64]))
	X = dj
	goto M
N:
	m.StepsLeft = b - 1
	Fn4979(m, X, 25376322, 0)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		l = X
		n = aD
		o = aE
		p = c
		q = aF
		r = aG
		s = aH
		t = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	do = *(*int32)(unsafe.Add(a, _consts[13]))
	ad = do
	goto R
S:
	m.StepsLeft = b - 1
	Fn4979(m, ad, 25375405, 0)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		l = ad
		n = Y
		o = Z
		p = c
		q = aa
		r = ab
		s = ac
		t = 6
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	dt = *(*int32)(unsafe.Add(a, _consts[64]))
	aJ = dt
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4979(m, aJ, 25376322, 0)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		l = aJ
		n = bp
		o = bq
		p = br
		q = bs
		r = bt
		s = bu
		t = 7
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6652(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, b8, b9, ca, cb, cc, p, cd, ce, cf, cg, ch, ci, c, e, g int32
	var at, bc, F, cj, ck, cl, cm, cn, co, cp, f, cq, cr, bd, d, cs int32
	var be, G, ct, cu, cv, cw, cx, H, cy, cz, cA, cB, au, bf, bg, bh int32
	var cC, cD, cE, cF, cG, cH, cI, av, cJ, cK, aw, ax, cL, bi, ay, bj int32
	var bk, bl, cM, bm, r, az, s, I, aA, J, cN, cO, bn, cP, cQ, cR int32
	var bo, bp, aB, K, aC, cS, L, aD, aE, cT, bq, cU, cV, br, cW, bs int32
	var aF, cX, aG, bt, cY, bu, N, cZ, bv, bw, bx, by, c0, c1, c2, c3 int32
	var c4, c5, O, c6, c7, c8, t, c9, P, da, Q, u, db, dc, bz, dd int32
	var R, de, df, S, T, dg, dh, di, bA, dj, U, V, bB, v, w, dk int32
	var dl, dm, dn, do, dp, dq, dr, ds, W, dt, du, dv, dw, dx, dy, dz int32
	var dA, bC, bD, dB, dC, bE, dD, dE, dF, dG, dH, dI, bF, dJ, dK, dL int32
	var dM, dN, bG, dO, bH, o, dP, X, dQ, dR, dS, dT, dU, Y, dV, dW int32
	var dX, dY, aH, bI, bJ, bK, dZ, d0, d1, d2, d3, d4, d5, aI, d6, d7 int32
	var aJ, aK, d8, bL, aL, bM, bN, bO, d9, bP, x, aM, y, Z, aN, aa int32
	var ea, eb, bQ, ec, ed, ee, bR, bS, aO, ab, aP, ef, ac, aQ, aR, eg int32
	var bT, eh, ei, bU, ej, bV, aS, ek, aT, bW, el, bX, ad, em, bY, bZ int32
	var b0, b1, en, eo, ep, eq, er, es, ae, et, eu, ev, z, ew, af, ex int32
	var ag, A, ey, ez, eA, ah, eB, eC, ai, aj, eD, eE, eF, b2, eG, aU int32
	var B, ak, eH, b3, eI, b4, aV, aW, aX, eJ, eK, al, eL, eM, eN, b5 int32
	var aY, aZ, a0, eO, eP, am, eQ, eR, eS, a1, an, C, D, eT, eU, ao int32
	var eV, eW, eX, b6, a2, a3, a4, eY, eZ, ap, e0, e1, e2, b7, a5, a6 int32
	var a7, e3, e4, aq, e5, e6, e7, ar, a8, as, a9, e8, e9, ba, bb, fa int32
	var fb, fc, h, i, j, k, l, n, fd, fe, ff, fg, fh, fi, q, fj int32
	var fk, fl int32
	E = 0
	b8 = m.G1
	if b8 == 2 {
		goto k
	}
	c = l0
	e = l1
	g = l2
	at = E
	bc = E
	F = E
l:
	cj = m.G1
	if cj == 2 {
		goto m
	}
	f = E
n:
	cq = m.G1
	if cq == 0 {
		goto o
	}
	d = bc
p:
	cs = m.G1
	be = 0
	if base.B2i32(cs == be)|base.B2i32(f == be) != 0 {
		goto q
	}
	P = at
r:
	da = m.G1
	if da == 0 {
		goto s
	}
	Q = P
	u = F
t:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(f == 1) != 0 {
		goto u
	}
	R = Q
v:
	de = m.G1
	if de == 0 {
		goto w
	}
	S = R
	T = u
x:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	bA = S
z:
	dj = m.G1
	if dj == 0 {
		goto A
	}
	v = bA
	w = T
B:
	dk = m.G1
	if dk|v != 0 {
		goto C
	}
	o = g >> 1
D:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
	af = v
F:
	ex = m.G1
	if ex == 0 {
		goto G
	}
	ag = af
	A = w
H:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
	ah = ag
J:
	eB = m.G1
	if eB == 0 {
		goto K
	}
	ai = ah
	aj = A
L:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(f == 6) != 0 {
		goto M
	}
	b2 = c
N:
	eG = m.G1
	if eG == 0 {
		goto O
	}
	b4 = b2
	aV = o
	aW = ai
	aX = aj
P:
	eJ = m.G1
	if eJ == 0 {
		goto Q
	}
	al = b4
R:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 7) != 0 {
		goto S
	}
T:
	eN = m.G1
	if eN == 0 {
		goto U
	}
	b5 = al
	aY = aV
	aZ = aW
	a0 = aX
V:
	eO = m.G1
	if eO == 0 {
		goto W
	}
	am = b5
X:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(f == 8) != 0 {
		goto Y
	}
Z:
	eS = m.G1
	if eS == 0 {
		goto aa
	}
	a1 = am
	an = aY
	C = aZ
	D = a0
f:
	eT = m.G1
	if eT == 0 {
		goto ab
	}
	ao = a1
ac:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 9) != 0 {
		goto ad
	}
ae:
	eX = m.G1
	if eX == 0 {
		goto af
	}
	b6 = ao
	a2 = an
	a3 = C
	a4 = D
ag:
	eY = m.G1
	if eY == 0 {
		goto ah
	}
	ap = b6
ai:
	e0 = m.G1
	if base.B2i32(e0 == 0)|base.B2i32(f == 10) != 0 {
		goto aj
	}
ak:
	e2 = m.G1
	if e2 == 0 {
		goto al
	}
	b7 = ap
	a5 = a2
	a6 = a3
	a7 = a4
am:
	e3 = m.G1
	if e3 == 0 {
		goto an
	}
	aq = b7
ao:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(f == 11) != 0 {
		goto ap
	}
aq:
	e7 = m.G1
	if e7 == 0 {
		goto ar
	}
	ar = aq
	a8 = a5
	as = a6
	a9 = a7
g:
	e8 = m.G1
	if e8 == 0 {
		goto as
	}
	ba = ar
	bb = e
at:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(f == 12) != 0 {
		goto au
	}
av:
	fc = m.G1
	if fc == 0 {
		goto aw
	}
	m.StepsLeft = b
	return
k:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 24
	cc = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(p)))
	ce = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(p)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = cd
	e = ci
	g = ce
	at = cf
	bc = cg
	F = ch
	goto l
a:
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = n
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh + 4
	fi = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = l
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl + 24
	m.StepsLeft = b
	return
m:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	f = cp
	goto n
o:
	cr = m.G0
	bd = cr - 48
	m.G0 = bd
	d = bd
	goto p
q:
	G = 0
	ct = m.G1
	if ct == 2 {
		goto ax
	}
	au = c
	bf = G
	bg = G
	bh = G
ay:
	cC = m.G1
	if cC == 2 {
		goto az
	}
	av = G
aA:
	cJ = m.G1
	if cJ == 0 {
		goto aB
	}
	aw = bf
	ax = bh
aC:
	cL = m.G1
	if ax != 0 {
		goto aD
	}
	bi = 1
aE:
	if bi == 0 {
		N = aw
		goto d
	}
	ay = au
	bj = aw
	bk = bg
	bl = ax
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = m.G1
	if cM == 0 {
		goto aG
	}
	s = ay
	I = bj
	aA = bk
	J = bl
aH:
	cN = m.G1
	if cN == 0 {
		goto aI
	}
aJ:
	cO = m.G1
	bn = 0
	if base.B2i32(cO == bn)|base.B2i32(av == bn) != 0 {
		goto aK
	}
aL:
	cQ = m.G1
	if cQ == 0 {
		goto aM
	}
aN:
	cR = m.G1
	if cR == 0 {
		goto aO
	}
	aB = I
	K = aA
	aC = J
aP:
	cS = m.G1
	if cS == 0 {
		goto aQ
	}
	aE = aB
aR:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(av == 1) != 0 {
		goto aS
	}
aT:
	cV = m.G1
	if cV == 0 {
		goto aU
	}
	br = aE
aV:
	cW = m.G1
	if cW == 0 {
		goto aW
	}
	bu = br
aX:
	N = bu
d:
	cZ = m.G1
	if cZ == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c9 = m.G1
	if c9 == 1 {
		h = c
		i = e
		j = g
		k = at
		l = F
		n = 0
		goto a
	}
	P = t
	goto r
ax:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 16
	cx = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = *(*int32)(unsafe.Add(a, uint32(H)))
	cz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(H)+12))
	au = cy
	bf = cz
	bg = cB
	bh = cA
	goto ay
h:
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = by
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 4
	c5 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(O))) = s
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bw
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 16
	t = 0
	goto b
az:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	av = cI
	goto aA
aB:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(au+8))))
	aw = 1
	ax = cK & 128
	goto aC
aD:
	bi = cL
	goto aE
aG:
	bm = 0
	r = *(*int32)(unsafe.Add(a, uint32(ay+12)))
	if r == 2 {
		N = bm
		goto d
	}
	if r == 0 {
		goto aZ
	}
	if r&3 != 0 {
		goto a0
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if az&2048 != 0 {
		goto a1
	}
	s = r
	I = bm
	aA = az
	J = az&31 - 5
	goto aH
aZ:
	t = 1
	goto b
a0:
	t = 1
	goto b
a1:
	t = 1
	goto b
aI:
	switch J {
	case 0:
		N = I
		goto d
	default:
	case 7:
		goto aN
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5020(m, s, 25218719)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		bv = I
		bw = aA
		bx = J
		by = 0
		goto h
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	bo = *(*int32)(unsafe.Add(a, uint32(s+16)))
	bp = bo & -2
	aB = bp
	K = bo
	aC = bp
	goto aP
aQ:
	L = aB
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 27749872 {
		br = L
		goto aV
	}
	aD = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if aD != 0 {
		L = aD
		goto a2
	}
	aE = aD
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5019(m, aC, 27749872)
	a = m.M
	b = m.StepsLeft
	bq = 1
	cU = m.G1
	if cU == bq {
		bv = aE
		bw = K
		bx = aC
		by = bq
		goto h
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	bs = s + 20
	aF = 1
	if K&aF == 0 {
		goto a3
	}
	aG = bs
a4:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(aG+8))))
	cY = base.B2i32(bt&128 == 0)
	if bt&128 == 0 {
		ay = aG
		bj = aF
		bk = K
		bl = cY
		goto aF
	}
	bu = aF
	goto aX
a3:
	cX = *(*int32)(unsafe.Add(a, uint32(bs)))
	aG = cX
	goto a4
aY:
	t = N
	goto b
s:
	if P != 0 {
		b4 = c
		aV = g
		aW = P
		aX = F
		goto P
	}
	Q = d + 44
	u = d + 40
	goto t
u:
	m.StepsLeft = b - 1
	dc = Fn6536(m, c, Q, u)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dd = m.G1
	if dd == bz {
		h = c
		i = e
		j = g
		k = Q
		l = u
		n = bz
		goto a
	}
	R = dc
	goto v
w:
	df = base.B2i32(R == 0)
	if R == 0 {
		b5 = c
		aY = g
		aZ = df
		a0 = u
		goto V
	}
	S = d + 36
	T = d + 32
	goto x
y:
	m.StepsLeft = b - 1
	dh = Fn6536(m, c, S, T)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		h = c
		i = e
		j = g
		k = S
		l = T
		n = 2
		goto a
	}
	bA = dh
	goto z
A:
	U = *(*int32)(unsafe.Add(a, uint32(d)+32))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	bB = V + 4
	if uint32(bB) < uint32(V) {
		a1 = c
		an = g
		C = V
		D = U
		goto f
	}
	if uint32(U) < uint32(bB) {
		a1 = c
		an = g
		C = V
		D = U
		goto f
	}
	v = base.B2i32(g&1 == 0)
	w = U
	goto B
C:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(f == 3) != 0 {
		goto a5
	}
	bH = g
a6:
	o = bH
	goto D
a5:
	dm = m.G1
	if dm == 2 {
		goto a7
	}
	W = g
a8:
	dt = m.G1
	du = m.G1
	if du == 2 {
		goto a9
	}
	bC = 0
ba:
	if base.B2i32(dt == 0)|base.B2i32(bC == 0) != 0 {
		goto bb
	}
	bE = W
bc:
	dD = m.G1
	if dD == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dO = m.G1
	if dO == 1 {
		h = c
		i = e
		j = g
		k = v
		l = w
		n = 3
		goto a
	}
	bH = bG
	goto a6
a7:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	W = ds
	goto a8
be:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bD
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	bF = 4
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + bF
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = W
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + bF
	bG = 0
	goto i
a9:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bC = dA
	goto ba
bb:
	bD = 0
	m.StepsLeft = b - 1
	dB = Fn7372(m, W, bD)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		goto be
	}
	bE = dB
	goto bc
bd:
	bG = bE
	goto i
E:
	X = 0
	dQ = m.G1
	if dQ == 2 {
		goto bf
	}
	aH = c
	bI = X
	bJ = X
	bK = X
bg:
	dZ = m.G1
	if dZ == 2 {
		goto bh
	}
	aI = X
bi:
	d6 = m.G1
	if d6 == 0 {
		goto bj
	}
	aJ = bI
	aK = bK
bk:
	d8 = m.G1
	if aK != 0 {
		goto bl
	}
	bL = 1
bm:
	if bL == 0 {
		ad = aJ
		goto e
	}
	aL = aH
	bM = aJ
	bN = bJ
	bO = aK
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = m.G1
	if d9 == 0 {
		goto bo
	}
	y = aL
	Z = bM
	aN = bN
	aa = bO
bp:
	ea = m.G1
	if ea == 0 {
		goto bq
	}
br:
	eb = m.G1
	bQ = 0
	if base.B2i32(eb == bQ)|base.B2i32(aI == bQ) != 0 {
		goto bs
	}
bt:
	ed = m.G1
	if ed == 0 {
		goto bu
	}
bv:
	ee = m.G1
	if ee == 0 {
		goto bw
	}
	aO = Z
	ab = aN
	aP = aa
bx:
	ef = m.G1
	if ef == 0 {
		goto by
	}
	aR = aO
bz:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(aI == 1) != 0 {
		goto bA
	}
bB:
	ei = m.G1
	if ei == 0 {
		goto bC
	}
	bU = aR
bD:
	ej = m.G1
	if ej == 0 {
		goto bE
	}
	bX = bU
bF:
	ad = bX
e:
	em = m.G1
	if em == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ew = m.G1
	if ew == 1 {
		h = c
		i = e
		j = o
		k = v
		l = w
		n = 4
		goto a
	}
	af = z
	goto F
bf:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 16
	dU = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(Y)))
	dW = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dY = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	aH = dV
	bI = dW
	bJ = dY
	bK = dX
	goto bg
j:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = b1
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = y
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = bY
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = b0
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = bZ
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 16
	z = 0
	goto c
bh:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aI = d5
	goto bi
bj:
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aH+8))))
	aJ = 1
	aK = d7 & 128
	goto bk
bl:
	bL = d8
	goto bm
bo:
	bP = 0
	x = *(*int32)(unsafe.Add(a, uint32(aL+12)))
	if x == 2 {
		ad = bP
		goto e
	}
	if x == 0 {
		goto bH
	}
	if x&3 != 0 {
		goto bI
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if aM&2048 != 0 {
		goto bJ
	}
	y = x
	Z = bP
	aN = aM
	aa = aM&31 - 5
	goto bp
bH:
	z = 1
	goto c
bI:
	z = 1
	goto c
bJ:
	z = 1
	goto c
bq:
	switch aa {
	case 0:
		ad = Z
		goto e
	default:
	case 7:
		goto bv
	}
	goto br
bs:
	m.StepsLeft = b - 1
	Fn5020(m, y, 25218719)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		bY = Z
		bZ = aN
		b0 = aa
		b1 = 0
		goto j
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	bR = *(*int32)(unsafe.Add(a, uint32(y+16)))
	bS = bR & -2
	aO = bS
	ab = bR
	aP = bS
	goto bx
by:
	ac = aO
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ac == 27749872 {
		bU = ac
		goto bD
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ac+52)))
	if aQ != 0 {
		ac = aQ
		goto bK
	}
	aR = aQ
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn5019(m, aP, 27749872)
	a = m.M
	b = m.StepsLeft
	bT = 1
	eh = m.G1
	if eh == bT {
		bY = aR
		bZ = ab
		b0 = aP
		b1 = bT
		goto j
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	bV = y + 20
	aS = 1
	if ab&aS == 0 {
		goto bL
	}
	aT = bV
bM:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(aT+8))))
	el = base.B2i32(bW&128 == 0)
	if bW&128 == 0 {
		aL = aT
		bM = aS
		bN = ab
		bO = el
		goto bn
	}
	bX = aS
	goto bF
bL:
	ek = *(*int32)(unsafe.Add(a, uint32(bV)))
	aT = ek
	goto bM
bG:
	z = ad
	goto c
G:
	if af != 0 {
		b6 = c
		a2 = o
		a3 = af
		a4 = w
		goto ag
	}
	ag = d + 44
	A = d + 40
	goto H
I:
	m.StepsLeft = b - 1
	ez = Fn6536(m, c, ag, A)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		h = c
		i = e
		j = o
		k = ag
		l = A
		n = 5
		goto a
	}
	ah = ez
	goto J
K:
	eC = base.B2i32(ah == 0)
	if ah == 0 {
		b7 = c
		a5 = o
		a6 = eC
		a7 = A
		goto am
	}
	ai = d + 36
	aj = d + 32
	goto L
M:
	m.StepsLeft = b - 1
	eE = Fn6536(m, c, ai, aj)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		h = c
		i = e
		j = o
		k = ai
		l = aj
		n = 6
		goto a
	}
	b2 = eE
	goto N
O:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = B + 4
	if uint32(ak) < uint32(B) {
		ar = B
		a8 = o
		as = aU
		a9 = ak
		goto g
	}
	if uint32(aU) < uint32(ak) {
		ar = B
		a8 = o
		as = aU
		a9 = ak
		goto g
	}
	eH = *(*int32)(unsafe.Add(a, uint32(d)+36))
	b3 = 16711935
	*(*int32)(unsafe.Add(a, uint32(eH+B))) = base.I32_rotr(o, int32(24))&b3 | base.I32_rotr(o&b3, int32(8))
	eI = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = eI + 4
	m.G0 = d + 48
	m.StepsLeft = b
	return
Q:
	eK = *(*int32)(unsafe.Add(a, _consts[65]))
	al = eK
	goto R
S:
	m.StepsLeft = b - 1
	Fn4979(m, al, 25375931, 0)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		h = al
		i = e
		j = aV
		k = aW
		l = aX
		n = 7
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	eP = *(*int32)(unsafe.Add(a, _consts[64]))
	am = eP
	goto X
Y:
	m.StepsLeft = b - 1
	Fn4979(m, am, 25376227, 0)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		h = am
		i = e
		j = aY
		k = aZ
		l = a0
		n = 8
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	eU = *(*int32)(unsafe.Add(a, _consts[13]))
	ao = eU
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn4979(m, ao, 25357799, d)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		h = ao
		i = e
		j = an
		k = C
		l = D
		n = 9
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	eZ = *(*int32)(unsafe.Add(a, _consts[65]))
	ap = eZ
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4979(m, ap, 25375931, 0)
	a = m.M
	b = m.StepsLeft
	e1 = m.G1
	if e1 == 1 {
		h = ap
		i = e
		j = a2
		k = a3
		l = a4
		n = 10
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	e4 = *(*int32)(unsafe.Add(a, _consts[64]))
	aq = e4
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4979(m, aq, 25376227, 0)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		h = aq
		i = e
		j = a5
		k = a6
		l = a7
		n = 11
		goto a
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = as
	e9 = *(*int32)(unsafe.Add(a, _consts[13]))
	ba = e9
	bb = d + 16
	goto at
au:
	m.StepsLeft = b - 1
	Fn4979(m, ba, 25357799, bb)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		h = ba
		i = bb
		j = a8
		k = as
		l = a9
		n = 12
		goto a
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6654(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, b2, b3, b4, b5, b6, p, b7, b8, b9, ca, cb, cc, c, e, g int32
	var as, bb, F, cd, ce, cf, cg, ch, ci, cj, f, ck, cl, bc, d, cm int32
	var bd, G, cn, co, cp, cq, cr, H, cs, ct, cu, cv, at, be, bf, bg int32
	var cw, cx, cy, cz, cA, cB, cC, au, cD, cE, av, aw, cF, bh, ax, bi int32
	var bj, bk, cG, bl, r, ay, s, I, az, J, cH, cI, bm, cJ, cK, cL int32
	var bn, bo, aA, K, aB, cM, L, aC, aD, cN, bp, cO, cP, bq, cQ, br int32
	var aE, cR, aF, bs, cS, bt, N, cT, bu, bv, bw, bx, cU, cV, cW, cX int32
	var cY, cZ, O, c0, c1, c2, t, c3, P, c4, Q, u, c5, c6, by, c7 int32
	var R, c8, c9, S, T, da, db, dc, bz, dd, U, V, bA, v, w, de int32
	var df, dg, dh, bB, o, di, W, dj, dk, dl, dm, dn, X, do, dp, dq int32
	var dr, aG, bC, bD, bE, ds, dt, du, dv, dw, dx, dy, aH, dz, dA, aI int32
	var aJ, dB, bF, aK, bG, bH, bI, dC, bJ, x, aL, y, Y, aM, Z, dD int32
	var dE, bK, dF, dG, dH, bL, bM, aN, aa, aO, dI, ab, aP, aQ, dJ, bN int32
	var dK, dL, bO, dM, bP, aR, dN, aS, bQ, dO, bR, ac, dP, bS, bT, bU int32
	var bV, dQ, dR, dS, dT, dU, dV, ad, dW, dX, dY, z, dZ, ae, d0, af int32
	var A, d1, d2, d3, ag, d4, d5, ah, ai, d6, d7, d8, bW, d9, aT, B int32
	var aj, ea, bX, eb, bY, aU, aV, aW, ec, ed, ak, ee, ef, eg, bZ, aX int32
	var aY, aZ, eh, ei, al, ej, ek, el, a0, am, C, D, em, en, an, eo int32
	var ep, eq, b0, a1, a2, a3, er, es, ao, et, eu, ev, b1, a4, a5, a6 int32
	var ew, ex, ap, ey, ez, eA, aq, a7, ar, a8, eB, eC, a9, ba, eD, eE int32
	var eF, h, i, j, k, l, n, eG, eH, eI, eJ, eK, eL, q, eM, eN int32
	var eO int32
	E = 0
	b2 = m.G1
	if b2 == 2 {
		goto j
	}
	c = l0
	e = l1
	g = l2
	as = E
	bb = E
	F = E
k:
	cd = m.G1
	if cd == 2 {
		goto l
	}
	f = E
m:
	ck = m.G1
	if ck == 0 {
		goto n
	}
	d = bb
o:
	cm = m.G1
	bd = 0
	if base.B2i32(cm == bd)|base.B2i32(f == bd) != 0 {
		goto p
	}
	P = as
q:
	c4 = m.G1
	if c4 == 0 {
		goto r
	}
	Q = P
	u = F
s:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	R = Q
u:
	c8 = m.G1
	if c8 == 0 {
		goto v
	}
	S = R
	T = u
w:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	bz = S
y:
	dd = m.G1
	if dd == 0 {
		goto z
	}
	v = bz
	w = T
A:
	de = m.G1
	if de|v != 0 {
		goto B
	}
	o = g >> 1
C:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(f == 4) != 0 {
		goto D
	}
	ae = v
E:
	d0 = m.G1
	if d0 == 0 {
		goto F
	}
	af = ae
	A = w
G:
	d1 = m.G1
	if base.B2i32(d1 == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
	ag = af
I:
	d4 = m.G1
	if d4 == 0 {
		goto J
	}
	ah = ag
	ai = A
K:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(f == 6) != 0 {
		goto L
	}
	bW = c
M:
	d9 = m.G1
	if d9 == 0 {
		goto N
	}
	bY = bW
	aU = o
	aV = ah
	aW = ai
O:
	ec = m.G1
	if ec == 0 {
		goto P
	}
	ak = bY
Q:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 7) != 0 {
		goto R
	}
S:
	eg = m.G1
	if eg == 0 {
		goto T
	}
	bZ = ak
	aX = aU
	aY = aV
	aZ = aW
U:
	eh = m.G1
	if eh == 0 {
		goto V
	}
	al = bZ
W:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(f == 8) != 0 {
		goto X
	}
Y:
	el = m.G1
	if el == 0 {
		goto Z
	}
	a0 = al
	am = aX
	C = aY
	D = aZ
f:
	em = m.G1
	if em == 0 {
		goto aa
	}
	an = a0
ab:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(f == 9) != 0 {
		goto ac
	}
ad:
	eq = m.G1
	if eq == 0 {
		goto ae
	}
	b0 = an
	a1 = am
	a2 = C
	a3 = D
af:
	er = m.G1
	if er == 0 {
		goto ag
	}
	ao = b0
ah:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(f == 10) != 0 {
		goto ai
	}
aj:
	ev = m.G1
	if ev == 0 {
		goto ak
	}
	b1 = ao
	a4 = a1
	a5 = a2
	a6 = a3
al:
	ew = m.G1
	if ew == 0 {
		goto am
	}
	ap = b1
an:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(f == 11) != 0 {
		goto ao
	}
ap:
	eA = m.G1
	if eA == 0 {
		goto aq
	}
	aq = ap
	a7 = a4
	ar = a5
	a8 = a6
g:
	eB = m.G1
	if eB == 0 {
		goto ar
	}
	a9 = aq
	ba = e
as:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(f == 12) != 0 {
		goto at
	}
au:
	eF = m.G1
	if eF == 0 {
		goto av
	}
	m.StepsLeft = b
	return
j:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 24
	b6 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)))
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	ca = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c = b7
	e = cc
	g = b8
	as = b9
	bb = ca
	F = cb
	goto k
a:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = n
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = l
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 24
	m.StepsLeft = b
	return
l:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 4
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	f = cj
	goto m
n:
	cl = m.G0
	bc = cl - 48
	m.G0 = bc
	d = bc
	goto o
p:
	G = 0
	cn = m.G1
	if cn == 2 {
		goto aw
	}
	at = c
	be = G
	bf = G
	bg = G
ax:
	cw = m.G1
	if cw == 2 {
		goto ay
	}
	au = G
az:
	cD = m.G1
	if cD == 0 {
		goto aA
	}
	av = be
	aw = bg
aB:
	cF = m.G1
	if aw != 0 {
		goto aC
	}
	bh = 1
aD:
	if bh == 0 {
		N = av
		goto d
	}
	ax = at
	bi = av
	bj = bf
	bk = aw
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = m.G1
	if cG == 0 {
		goto aF
	}
	s = ax
	I = bi
	az = bj
	J = bk
aG:
	cH = m.G1
	if cH == 0 {
		goto aH
	}
aI:
	cI = m.G1
	bm = 0
	if base.B2i32(cI == bm)|base.B2i32(au == bm) != 0 {
		goto aJ
	}
aK:
	cK = m.G1
	if cK == 0 {
		goto aL
	}
aM:
	cL = m.G1
	if cL == 0 {
		goto aN
	}
	aA = I
	K = az
	aB = J
aO:
	cM = m.G1
	if cM == 0 {
		goto aP
	}
	aD = aA
aQ:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(au == 1) != 0 {
		goto aR
	}
aS:
	cP = m.G1
	if cP == 0 {
		goto aT
	}
	bq = aD
aU:
	cQ = m.G1
	if cQ == 0 {
		goto aV
	}
	bt = bq
aW:
	N = bt
d:
	cT = m.G1
	if cT == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c3 = m.G1
	if c3 == 1 {
		h = c
		i = e
		j = g
		k = as
		l = F
		n = 0
		goto a
	}
	P = t
	goto q
aw:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 16
	cr = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	ct = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(H)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(H)+12))
	at = cs
	be = ct
	bf = cv
	bg = cu
	goto ax
h:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = bx
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(O))) = s
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = bv
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 16
	t = 0
	goto b
ay:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 4
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	au = cC
	goto az
aA:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(at+8))))
	av = 1
	aw = cE & 128
	goto aB
aC:
	bh = cF
	goto aD
aF:
	bl = 0
	r = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	if r == 2 {
		N = bl
		goto d
	}
	if r == 0 {
		goto aY
	}
	if r&3 != 0 {
		goto aZ
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if ay&2048 != 0 {
		goto a0
	}
	s = r
	I = bl
	az = ay
	J = ay&31 - 5
	goto aG
aY:
	t = 1
	goto b
aZ:
	t = 1
	goto b
a0:
	t = 1
	goto b
aH:
	switch J {
	case 0:
		N = I
		goto d
	default:
	case 7:
		goto aM
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5020(m, s, 25218719)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		bu = I
		bv = az
		bw = J
		bx = 0
		goto h
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bn = *(*int32)(unsafe.Add(a, uint32(s+16)))
	bo = bn & -2
	aA = bo
	K = bn
	aB = bo
	goto aO
aP:
	L = aA
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if L == 27749872 {
		bq = L
		goto aU
	}
	aC = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if aC != 0 {
		L = aC
		goto a1
	}
	aD = aC
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5019(m, aB, 27749872)
	a = m.M
	b = m.StepsLeft
	bp = 1
	cO = m.G1
	if cO == bp {
		bu = aD
		bv = K
		bw = aB
		bx = bp
		goto h
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	br = s + 20
	aE = 1
	if K&aE == 0 {
		goto a2
	}
	aF = br
a3:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(aF+8))))
	cS = base.B2i32(bs&128 == 0)
	if bs&128 == 0 {
		ax = aF
		bi = aE
		bj = K
		bk = cS
		goto aE
	}
	bt = aE
	goto aW
a2:
	cR = *(*int32)(unsafe.Add(a, uint32(br)))
	aF = cR
	goto a3
aX:
	t = N
	goto b
r:
	if P != 0 {
		bY = c
		aU = g
		aV = P
		aW = F
		goto O
	}
	Q = d + 44
	u = d + 40
	goto s
t:
	m.StepsLeft = b - 1
	c6 = Fn6536(m, c, Q, u)
	a = m.M
	b = m.StepsLeft
	by = 1
	c7 = m.G1
	if c7 == by {
		h = c
		i = e
		j = g
		k = Q
		l = u
		n = by
		goto a
	}
	R = c6
	goto u
v:
	c9 = base.B2i32(R == 0)
	if R == 0 {
		bZ = c
		aX = g
		aY = c9
		aZ = u
		goto U
	}
	S = d + 36
	T = d + 32
	goto w
x:
	m.StepsLeft = b - 1
	db = Fn6536(m, c, S, T)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		h = c
		i = e
		j = g
		k = S
		l = T
		n = 2
		goto a
	}
	bz = db
	goto y
z:
	U = *(*int32)(unsafe.Add(a, uint32(d)+32))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	bA = V + 4
	if uint32(bA) < uint32(V) {
		a0 = c
		am = g
		C = V
		D = U
		goto f
	}
	if uint32(U) < uint32(bA) {
		a0 = c
		am = g
		C = V
		D = U
		goto f
	}
	v = base.B2i32(g&1 == 0)
	w = U
	goto A
B:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(f == 3) != 0 {
		goto a4
	}
	bB = g
a5:
	o = bB
	goto C
a4:
	m.StepsLeft = b - 1
	dg = Fn7346(m, g)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		h = c
		i = e
		j = g
		k = v
		l = w
		n = 3
		goto a
	}
	bB = dg
	goto a5
D:
	W = 0
	dj = m.G1
	if dj == 2 {
		goto a6
	}
	aG = c
	bC = W
	bD = W
	bE = W
a7:
	ds = m.G1
	if ds == 2 {
		goto a8
	}
	aH = W
a9:
	dz = m.G1
	if dz == 0 {
		goto ba
	}
	aI = bC
	aJ = bE
bb:
	dB = m.G1
	if aJ != 0 {
		goto bc
	}
	bF = 1
bd:
	if bF == 0 {
		ac = aI
		goto e
	}
	aK = aG
	bG = aI
	bH = bD
	bI = aJ
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = m.G1
	if dC == 0 {
		goto bf
	}
	y = aK
	Y = bG
	aM = bH
	Z = bI
bg:
	dD = m.G1
	if dD == 0 {
		goto bh
	}
bi:
	dE = m.G1
	bK = 0
	if base.B2i32(dE == bK)|base.B2i32(aH == bK) != 0 {
		goto bj
	}
bk:
	dG = m.G1
	if dG == 0 {
		goto bl
	}
bm:
	dH = m.G1
	if dH == 0 {
		goto bn
	}
	aN = Y
	aa = aM
	aO = Z
bo:
	dI = m.G1
	if dI == 0 {
		goto bp
	}
	aQ = aN
bq:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(aH == 1) != 0 {
		goto br
	}
bs:
	dL = m.G1
	if dL == 0 {
		goto bt
	}
	bO = aQ
bu:
	dM = m.G1
	if dM == 0 {
		goto bv
	}
	bR = bO
bw:
	ac = bR
e:
	dP = m.G1
	if dP == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dZ = m.G1
	if dZ == 1 {
		h = c
		i = e
		j = o
		k = v
		l = w
		n = 4
		goto a
	}
	ae = z
	goto E
a6:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 16
	dn = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dn)))
	do = *(*int32)(unsafe.Add(a, uint32(X)))
	dp = *(*int32)(unsafe.Add(a, uint32(X)+4))
	dq = *(*int32)(unsafe.Add(a, uint32(X)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(X)+12))
	aG = do
	bC = dp
	bD = dr
	bE = dq
	goto a7
i:
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = bV
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 4
	dV = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = y
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bT
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 16
	z = 0
	goto c
a8:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 4
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	aH = dy
	goto a9
ba:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(aG+8))))
	aI = 1
	aJ = dA & 128
	goto bb
bc:
	bF = dB
	goto bd
bf:
	bJ = 0
	x = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	if x == 2 {
		ac = bJ
		goto e
	}
	if x == 0 {
		goto by
	}
	if x&3 != 0 {
		goto bz
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if aL&2048 != 0 {
		goto bA
	}
	y = x
	Y = bJ
	aM = aL
	Z = aL&31 - 5
	goto bg
by:
	z = 1
	goto c
bz:
	z = 1
	goto c
bA:
	z = 1
	goto c
bh:
	switch Z {
	case 0:
		ac = Y
		goto e
	default:
	case 7:
		goto bm
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5020(m, y, 25218719)
	a = m.M
	b = m.StepsLeft
	dF = m.G1
	if dF == 1 {
		bS = Y
		bT = aM
		bU = Z
		bV = 0
		goto i
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	bL = *(*int32)(unsafe.Add(a, uint32(y+16)))
	bM = bL & -2
	aN = bM
	aa = bL
	aO = bM
	goto bo
bp:
	ab = aN
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 27749872 {
		bO = ab
		goto bu
	}
	aP = *(*int32)(unsafe.Add(a, uint32(ab+52)))
	if aP != 0 {
		ab = aP
		goto bB
	}
	aQ = aP
	goto bq
br:
	m.StepsLeft = b - 1
	Fn5019(m, aO, 27749872)
	a = m.M
	b = m.StepsLeft
	bN = 1
	dK = m.G1
	if dK == bN {
		bS = aQ
		bT = aa
		bU = aO
		bV = bN
		goto i
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	bP = y + 20
	aR = 1
	if aa&aR == 0 {
		goto bC
	}
	aS = bP
bD:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aS+8))))
	dO = base.B2i32(bQ&128 == 0)
	if bQ&128 == 0 {
		aK = aS
		bG = aR
		bH = aa
		bI = dO
		goto be
	}
	bR = aR
	goto bw
bC:
	dN = *(*int32)(unsafe.Add(a, uint32(bP)))
	aS = dN
	goto bD
bx:
	z = ac
	goto c
F:
	if ae != 0 {
		b0 = c
		a1 = o
		a2 = ae
		a3 = w
		goto af
	}
	af = d + 44
	A = d + 40
	goto G
H:
	m.StepsLeft = b - 1
	d2 = Fn6536(m, c, af, A)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		h = c
		i = e
		j = o
		k = af
		l = A
		n = 5
		goto a
	}
	ag = d2
	goto I
J:
	d5 = base.B2i32(ag == 0)
	if ag == 0 {
		b1 = c
		a4 = o
		a5 = d5
		a6 = A
		goto al
	}
	ah = d + 36
	ai = d + 32
	goto K
L:
	m.StepsLeft = b - 1
	d7 = Fn6536(m, c, ah, ai)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		h = c
		i = e
		j = o
		k = ah
		l = ai
		n = 6
		goto a
	}
	bW = d7
	goto M
N:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+32))
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = B + 4
	if uint32(aj) < uint32(B) {
		aq = B
		a7 = o
		ar = aT
		a8 = aj
		goto g
	}
	if uint32(aT) < uint32(aj) {
		aq = B
		a7 = o
		ar = aT
		a8 = aj
		goto g
	}
	ea = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bX = 16711935
	*(*int32)(unsafe.Add(a, uint32(ea+B))) = base.I32_rotr(o, int32(24))&bX | base.I32_rotr(o&bX, int32(8))
	eb = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = eb + 4
	m.G0 = d + 48
	m.StepsLeft = b
	return
P:
	ed = *(*int32)(unsafe.Add(a, _consts[65]))
	ak = ed
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4979(m, ak, 25375931, 0)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		h = ak
		i = e
		j = aU
		k = aV
		l = aW
		n = 7
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	ei = *(*int32)(unsafe.Add(a, _consts[64]))
	al = ei
	goto W
X:
	m.StepsLeft = b - 1
	Fn4979(m, al, 25376227, 0)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		h = al
		i = e
		j = aX
		k = aY
		l = aZ
		n = 8
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
	en = *(*int32)(unsafe.Add(a, _consts[13]))
	an = en
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn4979(m, an, 25357799, d)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		h = an
		i = e
		j = am
		k = C
		l = D
		n = 9
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	es = *(*int32)(unsafe.Add(a, _consts[65]))
	ao = es
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn4979(m, ao, 25375931, 0)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		h = ao
		i = e
		j = a1
		k = a2
		l = a3
		n = 10
		goto a
	}
	goto aj
ak:
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ex = *(*int32)(unsafe.Add(a, _consts[64]))
	ap = ex
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4979(m, ap, 25376227, 0)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		h = ap
		i = e
		j = a4
		k = a5
		l = a6
		n = 11
		goto a
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ar
	eC = *(*int32)(unsafe.Add(a, _consts[13]))
	a9 = eC
	ba = d + 16
	goto as
at:
	m.StepsLeft = b - 1
	Fn4979(m, a9, 25357799, ba)
	a = m.M
	b = m.StepsLeft
	eE = m.G1
	if eE == 1 {
		h = a9
		i = ba
		j = a7
		k = ar
		l = a8
		n = 12
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6655(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cb, cc, cd, ce, cf, s, cg, ch, ci, cj, ck, cl, c, e, g int32
	var av, bk, H, cm, cn, co, cp, cq, cr, cs, f, ct, cu, bl, d, cv int32
	var bm, I, cw, cx, cy, cz, cA, J, cB, cC, cD, cE, aw, bn, bo, bp int32
	var cF, cG, cH, cI, cJ, cK, cL, ax, cM, cN, ay, az, cO, bq, aA, br int32
	var bs, bt, cP, bu, v, aB, w, K, aC, L, cQ, cR, bv, cS, cT, cU int32
	var bw, bx, aD, N, aE, cV, O, aF, aG, cW, by, cX, cY, bz, cZ, bA int32
	var aH, c0, aI, bB, c1, bC, P, c2, bD, bE, bF, bG, c3, c4, c5, c6 int32
	var c7, c8, Q, c9, da, db, x, dc, R, dd, S, y, de, df, bH, dg int32
	var T, dh, di, U, V, dj, dk, dl, bI, dm, W, X, bJ, u, p, dn int32
	var bK, do, dp, aJ, dq, Y, dr, ds, dt, du, dv, Z, dw, dx, dy, dz int32
	var aK, bL, bM, bN, dA, dB, dC, dD, dE, dF, dG, aL, dH, dI, aM, aN int32
	var dJ, bO, aO, bP, bQ, bR, dK, bS, z, aP, A, aa, aQ, ab, dL, dM int32
	var bT, dN, dO, dP, bU, bV, aR, ac, aS, dQ, ad, aT, aU, dR, bW, dS int32
	var dT, bX, dU, bY, aV, dV, aW, bZ, dW, b0, ae, dX, b1, b2, b3, b4 int32
	var dY, dZ, d0, d1, d2, d3, af, d4, d5, d6, B, d7, ag, d8, ah, C int32
	var d9, ea, eb, ai, ec, ed, aj, ak, ee, ef, eg, b5, eh, aX, D, al int32
	var ei, ej, b6, aY, aZ, a0, ek, el, am, em, en, eo, b7, a1, a2, a3 int32
	var ep, eq, an, er, es, et, a4, ao, E, F, eu, ev, ap, ew, ex, ey int32
	var b8, a5, a6, a7, ez, eA, aq, eB, eC, eD, b9, a8, a9, ba, eE, eF int32
	var ar, eG, eH, eI, as, at, bb, bc, eJ, eK, bd, be, eL, eM, eN, h int32
	var i, j, k, l, n, eO, eP, eQ, eR, eS, eT, t, eU, eV, eW int32
	var eX, q, eY, ca, r, bf, bg, au, bh, bi, bj, o int64
	G = 0
	cb = m.G1
	if cb == 2 {
		goto j
	}
	c = l0
	e = l1
	g = l2
	av = G
	bk = G
	H = G
	q = 0
k:
	cm = m.G1
	if cm == 2 {
		goto l
	}
	f = G
m:
	ct = m.G1
	if ct == 0 {
		goto n
	}
	d = bk
o:
	cv = m.G1
	bm = 0
	if base.B2i32(cv == bm)|base.B2i32(f == bm) != 0 {
		goto p
	}
	R = av
q:
	dd = m.G1
	if dd == 0 {
		goto r
	}
	S = R
	y = H
s:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	T = S
u:
	dh = m.G1
	if dh == 0 {
		goto v
	}
	U = T
	V = y
w:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	bI = U
y:
	dm = m.G1
	if dm == 0 {
		goto z
	}
	u = bI
	p = V
A:
	dn = m.G1
	if dn|u == 0 {
		goto B
	}
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	ca = q
D:
	aJ = g
	r = ca
E:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
	ag = aJ
G:
	d8 = m.G1
	if d8 == 0 {
		goto H
	}
	ah = ag
	C = u
I:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
	ai = ah
K:
	ec = m.G1
	if ec == 0 {
		goto L
	}
	aj = ai
	ak = C
M:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 6) != 0 {
		goto N
	}
	b5 = c
O:
	eh = m.G1
	if eh == 0 {
		goto P
	}
	b6 = b5
	aY = aj
	aZ = ak
	a0 = p
	bf = r
Q:
	ek = m.G1
	if ek == 0 {
		goto R
	}
	am = b6
S:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(f == 7) != 0 {
		goto T
	}
U:
	eo = m.G1
	if eo == 0 {
		goto V
	}
	b7 = am
	a1 = aY
	a2 = aZ
	a3 = a0
	bg = bf
W:
	ep = m.G1
	if ep == 0 {
		goto X
	}
	an = b7
Y:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 8) != 0 {
		goto Z
	}
aa:
	et = m.G1
	if et == 0 {
		goto ab
	}
	a4 = an
	ao = a1
	E = a2
	F = a3
	au = bg
f:
	eu = m.G1
	if eu == 0 {
		goto ac
	}
	ap = a4
ad:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 9) != 0 {
		goto ae
	}
af:
	ey = m.G1
	if ey == 0 {
		goto ag
	}
	b8 = ap
	a5 = ao
	a6 = E
	a7 = F
	bh = au
ah:
	ez = m.G1
	if ez == 0 {
		goto ai
	}
	aq = b8
aj:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 10) != 0 {
		goto ak
	}
al:
	eD = m.G1
	if eD == 0 {
		goto am
	}
	b9 = aq
	a8 = a5
	a9 = a6
	ba = a7
	bi = bh
an:
	eE = m.G1
	if eE == 0 {
		goto ao
	}
	ar = b9
ap:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(f == 11) != 0 {
		goto aq
	}
ar:
	eI = m.G1
	if eI == 0 {
		goto as
	}
	as = ar
	at = a8
	bb = a9
	bc = ba
	bj = bi
g:
	eJ = m.G1
	if eJ == 0 {
		goto at
	}
	bd = as
	be = e
au:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 12) != 0 {
		goto av
	}
aw:
	eN = m.G1
	if eN == 0 {
		goto ax
	}
	m.StepsLeft = b
	return
j:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 32
	cf = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(s)+20))
	eX = *(*int64)(unsafe.Add(a, uint32(s)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = cg
	e = cl
	g = ch
	av = ci
	bk = cj
	H = ck
	q = eX
	goto k
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = n
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = l
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = o
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 32
	m.StepsLeft = b
	return
l:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	f = cs
	goto m
n:
	cu = m.G0
	bl = cu - 48
	m.G0 = bl
	d = bl
	goto o
p:
	I = 0
	cw = m.G1
	if cw == 2 {
		goto ay
	}
	aw = c
	bn = I
	bo = I
	bp = I
az:
	cF = m.G1
	if cF == 2 {
		goto aA
	}
	ax = I
aB:
	cM = m.G1
	if cM == 0 {
		goto aC
	}
	ay = bn
	az = bp
aD:
	cO = m.G1
	if az != 0 {
		goto aE
	}
	bq = 1
aF:
	if bq == 0 {
		P = ay
		goto d
	}
	aA = aw
	br = ay
	bs = bo
	bt = az
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto aH
	}
	w = aA
	K = br
	aC = bs
	L = bt
aI:
	cQ = m.G1
	if cQ == 0 {
		goto aJ
	}
aK:
	cR = m.G1
	bv = 0
	if base.B2i32(cR == bv)|base.B2i32(ax == bv) != 0 {
		goto aL
	}
aM:
	cT = m.G1
	if cT == 0 {
		goto aN
	}
aO:
	cU = m.G1
	if cU == 0 {
		goto aP
	}
	aD = K
	N = aC
	aE = L
aQ:
	cV = m.G1
	if cV == 0 {
		goto aR
	}
	aG = aD
aS:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(ax == 1) != 0 {
		goto aT
	}
aU:
	cY = m.G1
	if cY == 0 {
		goto aV
	}
	bz = aG
aW:
	cZ = m.G1
	if cZ == 0 {
		goto aX
	}
	bC = bz
aY:
	P = bC
d:
	c2 = m.G1
	if c2 == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dc = m.G1
	if dc == 1 {
		h = c
		i = e
		j = g
		k = av
		l = H
		o = q
		n = 0
		goto a
	}
	R = x
	goto q
ay:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(J)))
	cC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aw = cB
	bn = cC
	bo = cE
	bp = cD
	goto az
h:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = bG
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = w
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bE
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 16
	x = 0
	goto b
aA:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	ax = cL
	goto aB
aC:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aw+8))))
	ay = 1
	az = cN & 128
	goto aD
aE:
	bq = cO
	goto aF
aH:
	bu = 0
	v = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	if v == 2 {
		P = bu
		goto d
	}
	if v == 0 {
		goto a0
	}
	if v&3 != 0 {
		goto a1
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if aB&2048 != 0 {
		goto a2
	}
	w = v
	K = bu
	aC = aB
	L = aB&31 - 5
	goto aI
a0:
	x = 1
	goto b
a1:
	x = 1
	goto b
a2:
	x = 1
	goto b
aJ:
	switch L {
	case 0:
		P = K
		goto d
	default:
	case 7:
		goto aO
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5020(m, w, 25218719)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		bD = K
		bE = aC
		bF = L
		bG = 0
		goto h
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bw = *(*int32)(unsafe.Add(a, uint32(w+16)))
	bx = bw & -2
	aD = bx
	N = bw
	aE = bx
	goto aQ
aR:
	O = aD
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 27749872 {
		bz = O
		goto aW
	}
	aF = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if aF != 0 {
		O = aF
		goto a3
	}
	aG = aF
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5019(m, aE, 27749872)
	a = m.M
	b = m.StepsLeft
	by = 1
	cX = m.G1
	if cX == by {
		bD = aG
		bE = N
		bF = aE
		bG = by
		goto h
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	bA = w + 20
	aH = 1
	if N&aH == 0 {
		goto a4
	}
	aI = bA
a5:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aI+8))))
	c1 = base.B2i32(bB&128 == 0)
	if bB&128 == 0 {
		aA = aI
		br = aH
		bs = N
		bt = c1
		goto aG
	}
	bC = aH
	goto aY
a4:
	c0 = *(*int32)(unsafe.Add(a, uint32(bA)))
	aI = c0
	goto a5
aZ:
	x = P
	goto b
r:
	if R != 0 {
		b6 = c
		aY = g
		aZ = R
		a0 = H
		bf = q
		goto Q
	}
	S = d + 44
	y = d + 40
	goto s
t:
	m.StepsLeft = b - 1
	df = Fn6536(m, c, S, y)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dg = m.G1
	if dg == bH {
		h = c
		i = e
		j = g
		k = S
		l = y
		o = q
		n = bH
		goto a
	}
	T = df
	goto u
v:
	di = base.B2i32(T == 0)
	if T == 0 {
		b7 = c
		a1 = g
		a2 = di
		a3 = y
		bg = q
		goto W
	}
	U = d + 36
	V = d + 32
	goto w
x:
	m.StepsLeft = b - 1
	dk = Fn6536(m, c, U, V)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		h = c
		i = e
		j = g
		k = U
		l = V
		o = q
		n = 2
		goto a
	}
	bI = dk
	goto y
z:
	W = *(*int32)(unsafe.Add(a, uint32(d)+32))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	bJ = X + 8
	if uint32(bJ) < uint32(X) {
		a4 = c
		ao = g
		E = X
		F = W
		au = q
		goto f
	}
	if uint32(W) < uint32(bJ) {
		a4 = c
		ao = g
		E = X
		F = W
		au = q
		goto f
	}
	u = base.B2i32(g&1 == 0)
	p = W
	goto A
B:
	bK = g >> 1
	aJ = bK
	r = base.I64_extend_i32_s(bK)
	goto E
C:
	m.StepsLeft = b - 1
	eY = Fn7375(m, g)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		h = c
		i = e
		j = g
		k = u
		l = p
		o = q
		n = 3
		goto a
	}
	ca = eY
	goto D
F:
	Y = 0
	dr = m.G1
	if dr == 2 {
		goto a6
	}
	aK = c
	bL = Y
	bM = Y
	bN = Y
a7:
	dA = m.G1
	if dA == 2 {
		goto a8
	}
	aL = Y
a9:
	dH = m.G1
	if dH == 0 {
		goto ba
	}
	aM = bL
	aN = bN
bb:
	dJ = m.G1
	if aN != 0 {
		goto bc
	}
	bO = 1
bd:
	if bO == 0 {
		ae = aM
		goto e
	}
	aO = aK
	bP = aM
	bQ = bM
	bR = aN
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = m.G1
	if dK == 0 {
		goto bf
	}
	A = aO
	aa = bP
	aQ = bQ
	ab = bR
bg:
	dL = m.G1
	if dL == 0 {
		goto bh
	}
bi:
	dM = m.G1
	bT = 0
	if base.B2i32(dM == bT)|base.B2i32(aL == bT) != 0 {
		goto bj
	}
bk:
	dO = m.G1
	if dO == 0 {
		goto bl
	}
bm:
	dP = m.G1
	if dP == 0 {
		goto bn
	}
	aR = aa
	ac = aQ
	aS = ab
bo:
	dQ = m.G1
	if dQ == 0 {
		goto bp
	}
	aU = aR
bq:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(aL == 1) != 0 {
		goto br
	}
bs:
	dT = m.G1
	if dT == 0 {
		goto bt
	}
	bX = aU
bu:
	dU = m.G1
	if dU == 0 {
		goto bv
	}
	b0 = bX
bw:
	ae = b0
e:
	dX = m.G1
	if dX == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d7 = m.G1
	if d7 == 1 {
		h = c
		i = e
		j = aJ
		k = u
		l = p
		o = r
		n = 4
		goto a
	}
	ag = B
	goto G
a6:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 16
	dv = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(Z)))
	dx = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aK = dw
	bL = dx
	bM = dz
	bN = dy
	goto a7
i:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = b4
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = b2
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 16
	B = 0
	goto c
a8:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aL = dG
	goto a9
ba:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aK+8))))
	aM = 1
	aN = dI & 128
	goto bb
bc:
	bO = dJ
	goto bd
bf:
	bS = 0
	z = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	if z == 2 {
		ae = bS
		goto e
	}
	if z == 0 {
		goto by
	}
	if z&3 != 0 {
		goto bz
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if aP&2048 != 0 {
		goto bA
	}
	A = z
	aa = bS
	aQ = aP
	ab = aP&31 - 5
	goto bg
by:
	B = 1
	goto c
bz:
	B = 1
	goto c
bA:
	B = 1
	goto c
bh:
	switch ab {
	case 0:
		ae = aa
		goto e
	default:
	case 7:
		goto bm
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5020(m, A, 25218719)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		b1 = aa
		b2 = aQ
		b3 = ab
		b4 = 0
		goto i
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	bU = *(*int32)(unsafe.Add(a, uint32(A+16)))
	bV = bU & -2
	aR = bV
	ac = bU
	aS = bV
	goto bo
bp:
	ad = aR
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 27749872 {
		bX = ad
		goto bu
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if aT != 0 {
		ad = aT
		goto bB
	}
	aU = aT
	goto bq
br:
	m.StepsLeft = b - 1
	Fn5019(m, aS, 27749872)
	a = m.M
	b = m.StepsLeft
	bW = 1
	dS = m.G1
	if dS == bW {
		b1 = aU
		b2 = ac
		b3 = aS
		b4 = bW
		goto i
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	bY = A + 20
	aV = 1
	if ac&aV == 0 {
		goto bC
	}
	aW = bY
bD:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aW+8))))
	dW = base.B2i32(bZ&128 == 0)
	if bZ&128 == 0 {
		aO = aW
		bP = aV
		bQ = ac
		bR = dW
		goto be
	}
	b0 = aV
	goto bw
bC:
	dV = *(*int32)(unsafe.Add(a, uint32(bY)))
	aW = dV
	goto bD
bx:
	B = ae
	goto c
H:
	if ag != 0 {
		b8 = c
		a5 = ag
		a6 = u
		a7 = p
		bh = r
		goto ah
	}
	ah = d + 44
	C = d + 40
	goto I
J:
	m.StepsLeft = b - 1
	ea = Fn6536(m, c, ah, C)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		h = c
		i = e
		j = ah
		k = C
		l = p
		o = r
		n = 5
		goto a
	}
	ai = ea
	goto K
L:
	ed = base.B2i32(ai == 0)
	if ai == 0 {
		b9 = c
		a8 = ed
		a9 = C
		ba = p
		bi = r
		goto an
	}
	aj = d + 36
	ak = d + 32
	goto M
N:
	m.StepsLeft = b - 1
	ef = Fn6536(m, c, aj, ak)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		h = c
		i = e
		j = aj
		k = ak
		l = p
		o = r
		n = 6
		goto a
	}
	b5 = ef
	goto O
P:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	al = D + 8
	if uint32(al) < uint32(D) {
		as = D
		at = aX
		bb = al
		bc = p
		bj = r
		goto g
	}
	if uint32(aX) < uint32(al) {
		as = D
		at = aX
		bb = al
		bc = p
		bj = r
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(ei+D))) = r
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ej + 8
	m.G0 = d + 48
	m.StepsLeft = b
	return
R:
	el = *(*int32)(unsafe.Add(a, _consts[65]))
	am = el
	goto S
T:
	m.StepsLeft = b - 1
	Fn4979(m, am, 25375931, 0)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		h = am
		i = e
		j = aY
		k = aZ
		l = a0
		o = bf
		n = 7
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	eq = *(*int32)(unsafe.Add(a, _consts[64]))
	an = eq
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4979(m, an, 25376227, 0)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		h = an
		i = e
		j = a1
		k = a2
		l = a3
		o = bg
		n = 8
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	ev = *(*int32)(unsafe.Add(a, _consts[13]))
	ap = ev
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4979(m, ap, 25357799, d)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		h = ap
		i = e
		j = ao
		k = E
		l = F
		o = au
		n = 9
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	eA = *(*int32)(unsafe.Add(a, _consts[65]))
	aq = eA
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4979(m, aq, 25375931, 0)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		h = aq
		i = e
		j = a5
		k = a6
		l = a7
		o = bh
		n = 10
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	eF = *(*int32)(unsafe.Add(a, _consts[64]))
	ar = eF
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4979(m, ar, 25376227, 0)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		h = ar
		i = e
		j = a8
		k = a9
		l = ba
		o = bi
		n = 11
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = at
	eK = *(*int32)(unsafe.Add(a, _consts[13]))
	bd = eK
	be = d + 16
	goto au
av:
	m.StepsLeft = b - 1
	Fn4979(m, bd, 25357799, be)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		h = bd
		i = be
		j = at
		k = bb
		l = bc
		o = bj
		n = 12
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6657(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, cb, cc, cd, ce, cf, s, cg, ch, ci, cj, ck, cl, c, e, g int32
	var av, bk, H, cm, cn, co, cp, cq, cr, cs, f, ct, cu, bl, d, cv int32
	var bm, I, cw, cx, cy, cz, cA, J, cB, cC, cD, cE, aw, bn, bo, bp int32
	var cF, cG, cH, cI, cJ, cK, cL, ax, cM, cN, ay, az, cO, bq, aA, br int32
	var bs, bt, cP, bu, v, aB, w, K, aC, L, cQ, cR, bv, cS, cT, cU int32
	var bw, bx, aD, N, aE, cV, O, aF, aG, cW, by, cX, cY, bz, cZ, bA int32
	var aH, c0, aI, bB, c1, bC, P, c2, bD, bE, bF, bG, c3, c4, c5, c6 int32
	var c7, c8, Q, c9, da, db, x, dc, R, dd, S, y, de, df, bH, dg int32
	var T, dh, di, U, V, dj, dk, dl, bI, dm, W, X, bJ, u, p, dn int32
	var bK, do, dp, aJ, dq, Y, dr, ds, dt, du, dv, Z, dw, dx, dy, dz int32
	var aK, bL, bM, bN, dA, dB, dC, dD, dE, dF, dG, aL, dH, dI, aM, aN int32
	var dJ, bO, aO, bP, bQ, bR, dK, bS, z, aP, A, aa, aQ, ab, dL, dM int32
	var bT, dN, dO, dP, bU, bV, aR, ac, aS, dQ, ad, aT, aU, dR, bW, dS int32
	var dT, bX, dU, bY, aV, dV, aW, bZ, dW, b0, ae, dX, b1, b2, b3, b4 int32
	var dY, dZ, d0, d1, d2, d3, af, d4, d5, d6, B, d7, ag, d8, ah, C int32
	var d9, ea, eb, ai, ec, ed, aj, ak, ee, ef, eg, b5, eh, aX, D, al int32
	var ei, ej, b6, aY, aZ, a0, ek, el, am, em, en, eo, b7, a1, a2, a3 int32
	var ep, eq, an, er, es, et, a4, ao, E, F, eu, ev, ap, ew, ex, ey int32
	var b8, a5, a6, a7, ez, eA, aq, eB, eC, eD, b9, a8, a9, ba, eE, eF int32
	var ar, eG, eH, eI, as, at, bb, bc, eJ, eK, bd, be, eL, eM, eN, h int32
	var i, j, k, l, n, eO, eP, eQ, eR, eS, eT, t, eU, eV, eW int32
	var eX, q, eY, ca, r, bf, bg, au, bh, bi, bj, o int64
	G = 0
	cb = m.G1
	if cb == 2 {
		goto j
	}
	c = l0
	e = l1
	g = l2
	av = G
	bk = G
	H = G
	q = 0
k:
	cm = m.G1
	if cm == 2 {
		goto l
	}
	f = G
m:
	ct = m.G1
	if ct == 0 {
		goto n
	}
	d = bk
o:
	cv = m.G1
	bm = 0
	if base.B2i32(cv == bm)|base.B2i32(f == bm) != 0 {
		goto p
	}
	R = av
q:
	dd = m.G1
	if dd == 0 {
		goto r
	}
	S = R
	y = H
s:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	T = S
u:
	dh = m.G1
	if dh == 0 {
		goto v
	}
	U = T
	V = y
w:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	bI = U
y:
	dm = m.G1
	if dm == 0 {
		goto z
	}
	u = bI
	p = V
A:
	dn = m.G1
	if dn|u == 0 {
		goto B
	}
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	ca = q
D:
	aJ = g
	r = ca
E:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
	ag = aJ
G:
	d8 = m.G1
	if d8 == 0 {
		goto H
	}
	ah = ag
	C = u
I:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(f == 5) != 0 {
		goto J
	}
	ai = ah
K:
	ec = m.G1
	if ec == 0 {
		goto L
	}
	aj = ai
	ak = C
M:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(f == 6) != 0 {
		goto N
	}
	b5 = c
O:
	eh = m.G1
	if eh == 0 {
		goto P
	}
	b6 = b5
	aY = aj
	aZ = ak
	a0 = p
	bf = r
Q:
	ek = m.G1
	if ek == 0 {
		goto R
	}
	am = b6
S:
	em = m.G1
	if base.B2i32(em == 0)|base.B2i32(f == 7) != 0 {
		goto T
	}
U:
	eo = m.G1
	if eo == 0 {
		goto V
	}
	b7 = am
	a1 = aY
	a2 = aZ
	a3 = a0
	bg = bf
W:
	ep = m.G1
	if ep == 0 {
		goto X
	}
	an = b7
Y:
	er = m.G1
	if base.B2i32(er == 0)|base.B2i32(f == 8) != 0 {
		goto Z
	}
aa:
	et = m.G1
	if et == 0 {
		goto ab
	}
	a4 = an
	ao = a1
	E = a2
	F = a3
	au = bg
f:
	eu = m.G1
	if eu == 0 {
		goto ac
	}
	ap = a4
ad:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(f == 9) != 0 {
		goto ae
	}
af:
	ey = m.G1
	if ey == 0 {
		goto ag
	}
	b8 = ap
	a5 = ao
	a6 = E
	a7 = F
	bh = au
ah:
	ez = m.G1
	if ez == 0 {
		goto ai
	}
	aq = b8
aj:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(f == 10) != 0 {
		goto ak
	}
al:
	eD = m.G1
	if eD == 0 {
		goto am
	}
	b9 = aq
	a8 = a5
	a9 = a6
	ba = a7
	bi = bh
an:
	eE = m.G1
	if eE == 0 {
		goto ao
	}
	ar = b9
ap:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(f == 11) != 0 {
		goto aq
	}
ar:
	eI = m.G1
	if eI == 0 {
		goto as
	}
	as = ar
	at = a8
	bb = a9
	bc = ba
	bj = bi
g:
	eJ = m.G1
	if eJ == 0 {
		goto at
	}
	bd = as
	be = e
au:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(f == 12) != 0 {
		goto av
	}
aw:
	eN = m.G1
	if eN == 0 {
		goto ax
	}
	m.StepsLeft = b
	return
j:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 32
	cf = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	ch = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(s)+20))
	eX = *(*int64)(unsafe.Add(a, uint32(s)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = cg
	e = cl
	g = ch
	av = ci
	bk = cj
	H = ck
	q = eX
	goto k
a:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = n
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = l
	*(*int64)(unsafe.Add(a, uint32(t)+24)) = o
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 32
	m.StepsLeft = b
	return
l:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	f = cs
	goto m
n:
	cu = m.G0
	bl = cu - 48
	m.G0 = bl
	d = bl
	goto o
p:
	I = 0
	cw = m.G1
	if cw == 2 {
		goto ay
	}
	aw = c
	bn = I
	bo = I
	bp = I
az:
	cF = m.G1
	if cF == 2 {
		goto aA
	}
	ax = I
aB:
	cM = m.G1
	if cM == 0 {
		goto aC
	}
	ay = bn
	az = bp
aD:
	cO = m.G1
	if az != 0 {
		goto aE
	}
	bq = 1
aF:
	if bq == 0 {
		P = ay
		goto d
	}
	aA = aw
	br = ay
	bs = bo
	bt = az
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto aH
	}
	w = aA
	K = br
	aC = bs
	L = bt
aI:
	cQ = m.G1
	if cQ == 0 {
		goto aJ
	}
aK:
	cR = m.G1
	bv = 0
	if base.B2i32(cR == bv)|base.B2i32(ax == bv) != 0 {
		goto aL
	}
aM:
	cT = m.G1
	if cT == 0 {
		goto aN
	}
aO:
	cU = m.G1
	if cU == 0 {
		goto aP
	}
	aD = K
	N = aC
	aE = L
aQ:
	cV = m.G1
	if cV == 0 {
		goto aR
	}
	aG = aD
aS:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(ax == 1) != 0 {
		goto aT
	}
aU:
	cY = m.G1
	if cY == 0 {
		goto aV
	}
	bz = aG
aW:
	cZ = m.G1
	if cZ == 0 {
		goto aX
	}
	bC = bz
aY:
	P = bC
d:
	c2 = m.G1
	if c2 == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	dc = m.G1
	if dc == 1 {
		h = c
		i = e
		j = g
		k = av
		l = H
		o = q
		n = 0
		goto a
	}
	R = x
	goto q
ay:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(J)))
	cC = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(J)+12))
	aw = cB
	bn = cC
	bo = cE
	bp = cD
	goto az
h:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = bG
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = w
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bF
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bE
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 16
	x = 0
	goto b
aA:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	ax = cL
	goto aB
aC:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(aw+8))))
	ay = 1
	az = cN & 128
	goto aD
aE:
	bq = cO
	goto aF
aH:
	bu = 0
	v = *(*int32)(unsafe.Add(a, uint32(aA+12)))
	if v == 2 {
		P = bu
		goto d
	}
	if v == 0 {
		goto a0
	}
	if v&3 != 0 {
		goto a1
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if aB&2048 != 0 {
		goto a2
	}
	w = v
	K = bu
	aC = aB
	L = aB&31 - 5
	goto aI
a0:
	x = 1
	goto b
a1:
	x = 1
	goto b
a2:
	x = 1
	goto b
aJ:
	switch L {
	case 0:
		P = K
		goto d
	default:
	case 7:
		goto aO
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5020(m, w, 25218719)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		bD = K
		bE = aC
		bF = L
		bG = 0
		goto h
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bw = *(*int32)(unsafe.Add(a, uint32(w+16)))
	bx = bw & -2
	aD = bx
	N = bw
	aE = bx
	goto aQ
aR:
	O = aD
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 27749872 {
		bz = O
		goto aW
	}
	aF = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if aF != 0 {
		O = aF
		goto a3
	}
	aG = aF
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5019(m, aE, 27749872)
	a = m.M
	b = m.StepsLeft
	by = 1
	cX = m.G1
	if cX == by {
		bD = aG
		bE = N
		bF = aE
		bG = by
		goto h
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	bA = w + 20
	aH = 1
	if N&aH == 0 {
		goto a4
	}
	aI = bA
a5:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aI+8))))
	c1 = base.B2i32(bB&128 == 0)
	if bB&128 == 0 {
		aA = aI
		br = aH
		bs = N
		bt = c1
		goto aG
	}
	bC = aH
	goto aY
a4:
	c0 = *(*int32)(unsafe.Add(a, uint32(bA)))
	aI = c0
	goto a5
aZ:
	x = P
	goto b
r:
	if R != 0 {
		b6 = c
		aY = g
		aZ = R
		a0 = H
		bf = q
		goto Q
	}
	S = d + 44
	y = d + 40
	goto s
t:
	m.StepsLeft = b - 1
	df = Fn6536(m, c, S, y)
	a = m.M
	b = m.StepsLeft
	bH = 1
	dg = m.G1
	if dg == bH {
		h = c
		i = e
		j = g
		k = S
		l = y
		o = q
		n = bH
		goto a
	}
	T = df
	goto u
v:
	di = base.B2i32(T == 0)
	if T == 0 {
		b7 = c
		a1 = g
		a2 = di
		a3 = y
		bg = q
		goto W
	}
	U = d + 36
	V = d + 32
	goto w
x:
	m.StepsLeft = b - 1
	dk = Fn6536(m, c, U, V)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		h = c
		i = e
		j = g
		k = U
		l = V
		o = q
		n = 2
		goto a
	}
	bI = dk
	goto y
z:
	W = *(*int32)(unsafe.Add(a, uint32(d)+32))
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	bJ = X + 8
	if uint32(bJ) < uint32(X) {
		a4 = c
		ao = g
		E = X
		F = W
		au = q
		goto f
	}
	if uint32(W) < uint32(bJ) {
		a4 = c
		ao = g
		E = X
		F = W
		au = q
		goto f
	}
	u = base.B2i32(g&1 == 0)
	p = W
	goto A
B:
	bK = g >> 1
	aJ = bK
	r = base.I64_extend_i32_s(bK)
	goto E
C:
	m.StepsLeft = b - 1
	eY = Fn7374(m, g)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		h = c
		i = e
		j = g
		k = u
		l = p
		o = q
		n = 3
		goto a
	}
	ca = eY
	goto D
F:
	Y = 0
	dr = m.G1
	if dr == 2 {
		goto a6
	}
	aK = c
	bL = Y
	bM = Y
	bN = Y
a7:
	dA = m.G1
	if dA == 2 {
		goto a8
	}
	aL = Y
a9:
	dH = m.G1
	if dH == 0 {
		goto ba
	}
	aM = bL
	aN = bN
bb:
	dJ = m.G1
	if aN != 0 {
		goto bc
	}
	bO = 1
bd:
	if bO == 0 {
		ae = aM
		goto e
	}
	aO = aK
	bP = aM
	bQ = bM
	bR = aN
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dK = m.G1
	if dK == 0 {
		goto bf
	}
	A = aO
	aa = bP
	aQ = bQ
	ab = bR
bg:
	dL = m.G1
	if dL == 0 {
		goto bh
	}
bi:
	dM = m.G1
	bT = 0
	if base.B2i32(dM == bT)|base.B2i32(aL == bT) != 0 {
		goto bj
	}
bk:
	dO = m.G1
	if dO == 0 {
		goto bl
	}
bm:
	dP = m.G1
	if dP == 0 {
		goto bn
	}
	aR = aa
	ac = aQ
	aS = ab
bo:
	dQ = m.G1
	if dQ == 0 {
		goto bp
	}
	aU = aR
bq:
	dR = m.G1
	if base.B2i32(dR == 0)|base.B2i32(aL == 1) != 0 {
		goto br
	}
bs:
	dT = m.G1
	if dT == 0 {
		goto bt
	}
	bX = aU
bu:
	dU = m.G1
	if dU == 0 {
		goto bv
	}
	b0 = bX
bw:
	ae = b0
e:
	dX = m.G1
	if dX == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d7 = m.G1
	if d7 == 1 {
		h = c
		i = e
		j = aJ
		k = u
		l = p
		o = r
		n = 4
		goto a
	}
	ag = B
	goto G
a6:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 16
	dv = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(Z)))
	dx = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	aK = dw
	bL = dx
	bM = dz
	bN = dy
	goto a7
i:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = b4
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(af))) = A
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = b2
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 16
	B = 0
	goto c
a8:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aL = dG
	goto a9
ba:
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(aK+8))))
	aM = 1
	aN = dI & 128
	goto bb
bc:
	bO = dJ
	goto bd
bf:
	bS = 0
	z = *(*int32)(unsafe.Add(a, uint32(aO+12)))
	if z == 2 {
		ae = bS
		goto e
	}
	if z == 0 {
		goto by
	}
	if z&3 != 0 {
		goto bz
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if aP&2048 != 0 {
		goto bA
	}
	A = z
	aa = bS
	aQ = aP
	ab = aP&31 - 5
	goto bg
by:
	B = 1
	goto c
bz:
	B = 1
	goto c
bA:
	B = 1
	goto c
bh:
	switch ab {
	case 0:
		ae = aa
		goto e
	default:
	case 7:
		goto bm
	}
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5020(m, A, 25218719)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		b1 = aa
		b2 = aQ
		b3 = ab
		b4 = 0
		goto i
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	bU = *(*int32)(unsafe.Add(a, uint32(A+16)))
	bV = bU & -2
	aR = bV
	ac = bU
	aS = bV
	goto bo
bp:
	ad = aR
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 27749872 {
		bX = ad
		goto bu
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if aT != 0 {
		ad = aT
		goto bB
	}
	aU = aT
	goto bq
br:
	m.StepsLeft = b - 1
	Fn5019(m, aS, 27749872)
	a = m.M
	b = m.StepsLeft
	bW = 1
	dS = m.G1
	if dS == bW {
		b1 = aU
		b2 = ac
		b3 = aS
		b4 = bW
		goto i
	}
	goto bs
bt:
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	bY = A + 20
	aV = 1
	if ac&aV == 0 {
		goto bC
	}
	aW = bY
bD:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aW+8))))
	dW = base.B2i32(bZ&128 == 0)
	if bZ&128 == 0 {
		aO = aW
		bP = aV
		bQ = ac
		bR = dW
		goto be
	}
	b0 = aV
	goto bw
bC:
	dV = *(*int32)(unsafe.Add(a, uint32(bY)))
	aW = dV
	goto bD
bx:
	B = ae
	goto c
H:
	if ag != 0 {
		b8 = c
		a5 = ag
		a6 = u
		a7 = p
		bh = r
		goto ah
	}
	ah = d + 44
	C = d + 40
	goto I
J:
	m.StepsLeft = b - 1
	ea = Fn6536(m, c, ah, C)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		h = c
		i = e
		j = ah
		k = C
		l = p
		o = r
		n = 5
		goto a
	}
	ai = ea
	goto K
L:
	ed = base.B2i32(ai == 0)
	if ai == 0 {
		b9 = c
		a8 = ed
		a9 = C
		ba = p
		bi = r
		goto an
	}
	aj = d + 36
	ak = d + 32
	goto M
N:
	m.StepsLeft = b - 1
	ef = Fn6536(m, c, aj, ak)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		h = c
		i = e
		j = aj
		k = ak
		l = p
		o = r
		n = 6
		goto a
	}
	b5 = ef
	goto O
P:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+32))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	al = D + 8
	if uint32(al) < uint32(D) {
		as = D
		at = aX
		bb = al
		bc = p
		bj = r
		goto g
	}
	if uint32(aX) < uint32(al) {
		as = D
		at = aX
		bb = al
		bc = p
		bj = r
		goto g
	}
	ei = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int64)(unsafe.Add(a, uint32(ei+D))) = r
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ej + 8
	m.G0 = d + 48
	m.StepsLeft = b
	return
R:
	el = *(*int32)(unsafe.Add(a, _consts[65]))
	am = el
	goto S
T:
	m.StepsLeft = b - 1
	Fn4979(m, am, 25375931, 0)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		h = am
		i = e
		j = aY
		k = aZ
		l = a0
		o = bf
		n = 7
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	eq = *(*int32)(unsafe.Add(a, _consts[64]))
	an = eq
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4979(m, an, 25376227, 0)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		h = an
		i = e
		j = a1
		k = a2
		l = a3
		o = bg
		n = 8
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = F
	ev = *(*int32)(unsafe.Add(a, _consts[13]))
	ap = ev
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4979(m, ap, 25357799, d)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		h = ap
		i = e
		j = ao
		k = E
		l = F
		o = au
		n = 9
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	eA = *(*int32)(unsafe.Add(a, _consts[65]))
	aq = eA
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4979(m, aq, 25375931, 0)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		h = aq
		i = e
		j = a5
		k = a6
		l = a7
		o = bh
		n = 10
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	eF = *(*int32)(unsafe.Add(a, _consts[64]))
	ar = eF
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4979(m, ar, 25376227, 0)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		h = ar
		i = e
		j = a8
		k = a9
		l = ba
		o = bi
		n = 11
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = at
	eK = *(*int32)(unsafe.Add(a, _consts[13]))
	bd = eK
	be = d + 16
	goto au
av:
	m.StepsLeft = b - 1
	Fn4979(m, bd, 25357799, be)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		h = bd
		i = be
		j = at
		k = bb
		l = bc
		o = bj
		n = 12
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6664(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Q, cA, cB, cC, cD, cE, t, cF, cG, cH, cI, cJ, cK, c, e, p int32
	var aD, bz, R, cL, cM, cN, cO, cP, cQ, cR, g, cS, cT, bA, d, cU int32
	var bB, S, cV, cW, cX, cY, cZ, T, c0, c1, c2, c3, aE, bC, bD, bE int32
	var c4, c5, c6, c7, c8, c9, da, aF, db, dc, aG, aH, dd, bF, aI, bG int32
	var bH, bI, de, bJ, z, aJ, A, U, aK, V, df, dg, bK, dh, di, dj int32
	var bL, bM, aL, W, aM, dk, X, aN, aO, dl, bN, dm, dn, bO, do, bP int32
	var aP, dp, aQ, bQ, dq, bR, Y, dr, bS, bT, bU, bV, ds, dt, du, dv int32
	var dw, dx, Z, dy, dz, dA, B, dB, aa, dC, ab, C, dD, dE, bW, dF int32
	var ac, dG, dH, ad, ae, dI, dJ, dK, bX, dL, af, D, bY, E, q, dM int32
	var bZ, dN, dO, dP, dQ, dR, aR, dS, dT, f, b0, dU, dV, dW, dX, dY int32
	var dZ, d0, w, d1, aS, d2, d3, b1, b2, aT, d4, b3, d5, d6, b4, d7 int32
	var d8, x, d9, ea, b5, eb, ec, ed, ee, ef, eg, eh, ei, ej, b6, ek int32
	var el, b7, em, F, G, en, eo, ep, eq, er, es, aU, et, eu, ev, ew int32
	var ex, ag, ey, ez, eA, eB, eC, ah, eD, eE, eF, eG, aV, b8, b9, ca int32
	var eH, eI, eJ, eK, eL, eM, eN, aW, eO, eP, aX, aY, eQ, cb, aZ, cc int32
	var cd, ce, eR, cf, H, a0, I, ai, a1, aj, eS, eT, cg, eU, eV, eW int32
	var ch, ci, a2, ak, a3, eX, al, a4, a5, eY, cj, eZ, e0, ck, e1, cl int32
	var a6, e2, a7, cm, e3, cn, am, e4, co, cp, cq, cr, e5, e6, e7, e8 int32
	var e9, fa, an, fb, fc, fd, J, fe, ao, ff, ap, K, fg, fh, fi, aq int32
	var fj, fk, ar, as, fl, fm, fn, cs, fo, a8, L, at, fp, ct, cu, fq int32
	var cv, a9, ba, bb, fr, fs, au, ft, fu, fv, cw, bc, bd, be, fw, fx int32
	var av, fy, fz, fA, bf, aw, N, O, fB, fC, ax, fD, fE, fF, cx, bg int32
	var bh, bi, fG, fH, ay, fI, fJ, fK, cy, bj, bk, bl, fL, fM, az, fN int32
	var fO, fP, aA, aB, bm, bn, fQ, fR, bo, bp, fS, fT, fU, h, i, j int32
	var k, l, n, fV, fW, fX, fY, fZ, f0, u, f1, f2, f3 int32
	var f4, r, f5, v, f6, f7, bq, br, f8, bs, bt, cz, f9, P, y, s float64
	var bu, bv, aC, bw, bx, by, o float64
	Q = 0
	cA = m.G1
	if cA == 2 {
		goto l
	}
	c = l0
	e = l1
	p = l2
	aD = Q
	bz = Q
	R = Q
	r = float64(0)
m:
	cL = m.G1
	if cL == 2 {
		goto n
	}
	g = Q
o:
	cS = m.G1
	if cS == 0 {
		goto p
	}
	d = bz
q:
	cU = m.G1
	bB = 0
	if base.B2i32(cU == bB)|base.B2i32(g == bB) != 0 {
		goto r
	}
	aa = aD
s:
	dC = m.G1
	if dC == 0 {
		goto t
	}
	ab = aa
	C = R
u:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	ac = ab
w:
	dG = m.G1
	if dG == 0 {
		goto x
	}
	ad = ac
	ae = C
y:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(g == 2) != 0 {
		goto z
	}
	bX = ad
A:
	dL = m.G1
	if dL == 0 {
		goto B
	}
	E = bX
	q = ae
C:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(g == 3) != 0 {
		goto D
	}
	s = r
E:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
	ao = p
G:
	ff = m.G1
	if ff == 0 {
		goto H
	}
	ap = ao
	K = E
I:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
	aq = ap
K:
	fj = m.G1
	if fj == 0 {
		goto L
	}
	ar = aq
	as = K
M:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(g == 6) != 0 {
		goto N
	}
	cs = c
O:
	fo = m.G1
	if fo == 0 {
		goto P
	}
	cv = cs
	a9 = ar
	ba = as
	bb = q
	bu = s
Q:
	fr = m.G1
	if fr == 0 {
		goto R
	}
	au = cv
S:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(g == 7) != 0 {
		goto T
	}
U:
	fv = m.G1
	if fv == 0 {
		goto V
	}
	cw = au
	bc = a9
	bd = ba
	be = bb
	bv = bu
W:
	fw = m.G1
	if fw == 0 {
		goto X
	}
	av = cw
Y:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(g == 8) != 0 {
		goto Z
	}
aa:
	fA = m.G1
	if fA == 0 {
		goto ab
	}
	bf = av
	aw = bc
	N = bd
	O = be
	aC = bv
h:
	fB = m.G1
	if fB == 0 {
		goto ac
	}
	ax = bf
ad:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(g == 9) != 0 {
		goto ae
	}
af:
	fF = m.G1
	if fF == 0 {
		goto ag
	}
	cx = ax
	bg = aw
	bh = N
	bi = O
	bw = aC
ah:
	fG = m.G1
	if fG == 0 {
		goto ai
	}
	ay = cx
aj:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(g == 10) != 0 {
		goto ak
	}
al:
	fK = m.G1
	if fK == 0 {
		goto am
	}
	cy = ay
	bj = bg
	bk = bh
	bl = bi
	bx = bw
an:
	fL = m.G1
	if fL == 0 {
		goto ao
	}
	az = cy
ap:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(g == 11) != 0 {
		goto aq
	}
ar:
	fP = m.G1
	if fP == 0 {
		goto as
	}
	aA = az
	aB = bj
	bm = bk
	bn = bl
	by = bx
i:
	fQ = m.G1
	if fQ == 0 {
		goto at
	}
	bo = aA
	bp = e
au:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(g == 12) != 0 {
		goto av
	}
aw:
	fU = m.G1
	if fU == 0 {
		goto ax
	}
	m.StepsLeft = b
	return
l:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 32
	cE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(t)))
	cG = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	f4 = *(*float64)(unsafe.Add(a, uint32(t)+24))
	cK = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = cF
	e = cK
	p = cG
	aD = cH
	bz = cI
	R = cJ
	r = f4
	goto m
a:
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = n
	fX = m.G2
	fY = m.G2
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fZ + 4
	f0 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	*(*float64)(unsafe.Add(a, uint32(u)+24)) = o
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 32
	m.StepsLeft = b
	return
n:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 4
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	g = cR
	goto o
p:
	cT = m.G0
	bA = cT - 48
	m.G0 = bA
	d = bA
	goto q
r:
	S = 0
	cV = m.G1
	if cV == 2 {
		goto ay
	}
	aE = c
	bC = S
	bD = S
	bE = S
az:
	c4 = m.G1
	if c4 == 2 {
		goto aA
	}
	aF = S
aB:
	db = m.G1
	if db == 0 {
		goto aC
	}
	aG = bC
	aH = bE
aD:
	dd = m.G1
	if aH != 0 {
		goto aE
	}
	bF = 1
aF:
	if bF == 0 {
		Y = aG
		goto f
	}
	aI = aE
	bG = aG
	bH = bD
	bI = aH
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = m.G1
	if de == 0 {
		goto aH
	}
	A = aI
	U = bG
	aK = bH
	V = bI
aI:
	df = m.G1
	if df == 0 {
		goto aJ
	}
aK:
	dg = m.G1
	bK = 0
	if base.B2i32(dg == bK)|base.B2i32(aF == bK) != 0 {
		goto aL
	}
aM:
	di = m.G1
	if di == 0 {
		goto aN
	}
aO:
	dj = m.G1
	if dj == 0 {
		goto aP
	}
	aL = U
	W = aK
	aM = V
aQ:
	dk = m.G1
	if dk == 0 {
		goto aR
	}
	aO = aL
aS:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(aF == 1) != 0 {
		goto aT
	}
aU:
	dn = m.G1
	if dn == 0 {
		goto aV
	}
	bO = aO
aW:
	do = m.G1
	if do == 0 {
		goto aX
	}
	bR = bO
aY:
	Y = bR
f:
	dr = m.G1
	if dr == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dB = m.G1
	if dB == 1 {
		h = c
		i = e
		j = p
		k = aD
		l = R
		o = r
		n = 0
		goto a
	}
	aa = B
	goto s
ay:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 16
	cZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c0 = *(*int32)(unsafe.Add(a, uint32(T)))
	c1 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(T)+12))
	aE = c0
	bC = c1
	bD = c3
	bE = c2
	goto az
j:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = bV
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = A
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bT
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	B = 0
	goto c
aA:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aF = da
	goto aB
aC:
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(aE+8))))
	aG = 1
	aH = dc & 128
	goto aD
aE:
	bF = dd
	goto aF
aH:
	bJ = 0
	z = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	if z == 2 {
		Y = bJ
		goto f
	}
	if z == 0 {
		goto a0
	}
	if z&3 != 0 {
		goto a1
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if aJ&2048 != 0 {
		goto a2
	}
	A = z
	U = bJ
	aK = aJ
	V = aJ&31 - 5
	goto aI
a0:
	B = 1
	goto c
a1:
	B = 1
	goto c
a2:
	B = 1
	goto c
aJ:
	switch V {
	case 0:
		Y = U
		goto f
	default:
	case 7:
		goto aO
	}
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn5020(m, A, 25218719)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		bS = U
		bT = aK
		bU = V
		bV = 0
		goto j
	}
	goto aM
aN:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	bL = *(*int32)(unsafe.Add(a, uint32(A+16)))
	bM = bL & -2
	aL = bM
	W = bL
	aM = bM
	goto aQ
aR:
	X = aL
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X == 27749872 {
		bO = X
		goto aW
	}
	aN = *(*int32)(unsafe.Add(a, uint32(X+52)))
	if aN != 0 {
		X = aN
		goto a3
	}
	aO = aN
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5019(m, aM, 27749872)
	a = m.M
	b = m.StepsLeft
	bN = 1
	dm = m.G1
	if dm == bN {
		bS = aO
		bT = W
		bU = aM
		bV = bN
		goto j
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	bP = A + 20
	aP = 1
	if W&aP == 0 {
		goto a4
	}
	aQ = bP
a5:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+8))))
	dq = base.B2i32(bQ&128 == 0)
	if bQ&128 == 0 {
		aI = aQ
		bG = aP
		bH = W
		bI = dq
		goto aG
	}
	bR = aP
	goto aY
a4:
	dp = *(*int32)(unsafe.Add(a, uint32(bP)))
	aQ = dp
	goto a5
aZ:
	B = Y
	goto c
t:
	if aa != 0 {
		cv = c
		a9 = p
		ba = aa
		bb = R
		bu = r
		goto Q
	}
	ab = d + 44
	C = d + 40
	goto u
v:
	m.StepsLeft = b - 1
	dE = Fn6536(m, c, ab, C)
	a = m.M
	b = m.StepsLeft
	bW = 1
	dF = m.G1
	if dF == bW {
		h = c
		i = e
		j = p
		k = ab
		l = C
		o = r
		n = bW
		goto a
	}
	ac = dE
	goto w
x:
	dH = base.B2i32(ac == 0)
	if ac == 0 {
		cw = c
		bc = p
		bd = dH
		be = C
		bv = r
		goto W
	}
	ad = d + 36
	ae = d + 32
	goto y
z:
	m.StepsLeft = b - 1
	dJ = Fn6536(m, c, ad, ae)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		h = c
		i = e
		j = p
		k = ad
		l = ae
		o = r
		n = 2
		goto a
	}
	bX = dJ
	goto A
B:
	af = *(*int32)(unsafe.Add(a, uint32(d)+32))
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	bY = D + 4
	if uint32(bY) < uint32(D) {
		bf = c
		aw = p
		N = D
		O = af
		aC = r
		goto h
	}
	if uint32(af) < uint32(bY) {
		bf = c
		aw = p
		N = D
		O = af
		aC = r
		goto h
	}
	E = D
	q = af
	goto C
D:
	bZ = 0
	dN = m.G1
	if dN == 2 {
		goto a6
	}
	f = p
	b0 = bZ
	v = float64(0)
a7:
	dU = m.G1
	if dU == 2 {
		goto a8
	}
	w = bZ
a9:
	d1 = m.G1
	if d1 != 0 {
		goto ba
	}
	aS = base.B2i32(f == 0)
bb:
	d2 = m.G1
	if d2 == 0 {
		goto bc
	}
	aT = aS
bd:
	d4 = m.G1
	b3 = 0
	if base.B2i32(d4 == b3)|base.B2i32(w == b3) != 0 {
		goto be
	}
bf:
	d6 = m.G1
	if d6 == 0 {
		goto bg
	}
	b4 = aT
bh:
	d7 = m.G1
	if d7 == 0 {
		goto bi
	}
	x = b4
bj:
	d9 = m.G1
	if d9 == 0 {
		goto bk
	}
bl:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(w == 1) != 0 {
		goto bm
	}
	bq = v
bn:
	ec = m.G1
	if ec == 0 {
		goto bo
	}
	br = bq
bp:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(w == 2) != 0 {
		goto bq
	}
	bs = br
br:
	ef = m.G1
	if ef == 0 {
		goto bs
	}
	bt = bs
bt:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(w == 3) != 0 {
		goto bu
	}
bv:
	ei = m.G1
	if ei == 0 {
		goto bw
	}
	cz = bt
bx:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(w == 4) != 0 {
		goto by
	}
	b7 = f
bz:
	em = m.G1
	if em == 0 {
		goto bA
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ew = m.G1
	if ew == 1 {
		h = c
		i = e
		j = p
		k = E
		l = q
		o = r
		n = 3
		goto a
	}
	s = y
	goto E
a6:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 16
	dR = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(aR)))
	f5 = *(*float64)(unsafe.Add(a, uint32(aR)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	f = dS
	b0 = dT
	v = f5
	goto a7
d:
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = G
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er + 4
	es = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = f
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = F
	*(*float64)(unsafe.Add(a, uint32(aU)+8)) = P
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev + 16
	y = float64(0)
	goto b
a8:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	w = d0
	goto a9
ba:
	aS = b0
	goto bb
bc:
	if aS == 0 {
		goto bB
	}
bC:
	b1 = 0
	b2 = base.B2i32(f&1 == b1)
	if b2 == b1 {
		goto bD
	}
	aT = b2
	goto bd
bB:
	d3 = base.B2i32(f&3 == 0)
	if f&3 == 0 {
		b4 = d3
		goto bh
	}
	goto bC
bD:
	y = base.F64_convert_i32_s(f >> 1)
	goto b
be:
	m.StepsLeft = b - 1
	Fn5041(m, f, 25187664)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		F = aT
		P = v
		G = 0
		goto d
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bi:
	d8 = *(*int32)(unsafe.Add(a, uint32(f)))
	x = d8&31 - 4
	goto bj
bk:
	switch x {
	case 0:
		goto bE
	case 1:
		bt = v
		goto bt
	default:
		cz = v
		goto bx
	case 6:
	case 11:
		br = v
		goto bp
	}
	goto bl
bE:
	f6 = *(*float64)(unsafe.Add(a, uint32(f+12)))
	y = f6
	goto b
bm:
	m.StepsLeft = b - 1
	f7 = Fn4176(m, f)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	eb = m.G1
	if eb == b5 {
		F = x
		P = v
		G = b5
		goto d
	}
	bq = f7
	goto bn
bo:
	y = bq
	goto b
bq:
	m.StepsLeft = b - 1
	f8 = Fn7584(m, f)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		F = x
		P = br
		G = 2
		goto d
	}
	bs = f8
	goto br
bs:
	y = bs
	goto b
bu:
	m.StepsLeft = b - 1
	Fn5041(m, f, 25187664)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		F = x
		P = bt
		G = 3
		goto d
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	b6 = 4
	m.StepsLeft = b - 1
	ek = Fn7561(m, f, b6, 25187664, 3505)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		F = x
		P = cz
		G = b6
		goto d
	}
	b7 = ek
	goto bz
bA:
	f9 = *(*float64)(unsafe.Add(a, uint32(b7+12)))
	y = f9
	goto b
F:
	ag = 0
	ey = m.G1
	if ey == 2 {
		goto bF
	}
	aV = c
	b8 = ag
	b9 = ag
	ca = ag
bG:
	eH = m.G1
	if eH == 2 {
		goto bH
	}
	aW = ag
bI:
	eO = m.G1
	if eO == 0 {
		goto bJ
	}
	aX = b8
	aY = ca
bK:
	eQ = m.G1
	if aY != 0 {
		goto bL
	}
	cb = 1
bM:
	if cb == 0 {
		am = aX
		goto g
	}
	aZ = aV
	cc = aX
	cd = b9
	ce = aY
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = m.G1
	if eR == 0 {
		goto bO
	}
	I = aZ
	ai = cc
	a1 = cd
	aj = ce
bP:
	eS = m.G1
	if eS == 0 {
		goto bQ
	}
bR:
	eT = m.G1
	cg = 0
	if base.B2i32(eT == cg)|base.B2i32(aW == cg) != 0 {
		goto bS
	}
bT:
	eV = m.G1
	if eV == 0 {
		goto bU
	}
bV:
	eW = m.G1
	if eW == 0 {
		goto bW
	}
	a2 = ai
	ak = a1
	a3 = aj
bX:
	eX = m.G1
	if eX == 0 {
		goto bY
	}
	a5 = a2
bZ:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(aW == 1) != 0 {
		goto b0
	}
b1:
	e0 = m.G1
	if e0 == 0 {
		goto b2
	}
	ck = a5
b3:
	e1 = m.G1
	if e1 == 0 {
		goto b4
	}
	cn = ck
b5:
	am = cn
g:
	e4 = m.G1
	if e4 == 0 {
		goto b6
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fe = m.G1
	if fe == 1 {
		h = c
		i = e
		j = p
		k = E
		l = q
		o = s
		n = 4
		goto a
	}
	ao = J
	goto G
bF:
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB - 16
	eC = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(eC)))
	eD = *(*int32)(unsafe.Add(a, uint32(ah)))
	eE = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aV = eD
	b8 = eE
	b9 = eG
	ca = eF
	goto bG
k:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = cr
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(an))) = I
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = co
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = cq
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = cp
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 16
	J = 0
	goto e
bH:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	aW = eN
	goto bI
bJ:
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(aV+8))))
	aX = 1
	aY = eP & 128
	goto bK
bL:
	cb = eQ
	goto bM
bO:
	cf = 0
	H = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	if H == 2 {
		am = cf
		goto g
	}
	if H == 0 {
		goto b7
	}
	if H&3 != 0 {
		goto b8
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a0&2048 != 0 {
		goto b9
	}
	I = H
	ai = cf
	a1 = a0
	aj = a0&31 - 5
	goto bP
b7:
	J = 1
	goto e
b8:
	J = 1
	goto e
b9:
	J = 1
	goto e
bQ:
	switch aj {
	case 0:
		am = ai
		goto g
	default:
	case 7:
		goto bV
	}
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn5020(m, I, 25218719)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		co = ai
		cp = a1
		cq = aj
		cr = 0
		goto k
	}
	goto bT
bU:
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	ch = *(*int32)(unsafe.Add(a, uint32(I+16)))
	ci = ch & -2
	a2 = ci
	ak = ch
	a3 = ci
	goto bX
bY:
	al = a2
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al == 27749872 {
		ck = al
		goto b3
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(al+52)))
	if a4 != 0 {
		al = a4
		goto ca
	}
	a5 = a4
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn5019(m, a3, 27749872)
	a = m.M
	b = m.StepsLeft
	cj = 1
	eZ = m.G1
	if eZ == cj {
		co = a5
		cp = ak
		cq = a3
		cr = cj
		goto k
	}
	goto b1
b2:
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	cl = I + 20
	a6 = 1
	if ak&a6 == 0 {
		goto cb
	}
	a7 = cl
cc:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(a7+8))))
	e3 = base.B2i32(cm&128 == 0)
	if cm&128 == 0 {
		aZ = a7
		cc = a6
		cd = ak
		ce = e3
		goto bN
	}
	cn = a6
	goto b5
cb:
	e2 = *(*int32)(unsafe.Add(a, uint32(cl)))
	a7 = e2
	goto cc
b6:
	J = am
	goto e
H:
	if ao != 0 {
		cx = c
		bg = ao
		bh = E
		bi = q
		bw = s
		goto ah
	}
	ap = d + 44
	K = d + 40
	goto I
J:
	m.StepsLeft = b - 1
	fh = Fn6536(m, c, ap, K)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		h = c
		i = e
		j = ap
		k = K
		l = q
		o = s
		n = 5
		goto a
	}
	aq = fh
	goto K
L:
	fk = base.B2i32(aq == 0)
	if aq == 0 {
		cy = c
		bj = fk
		bk = K
		bl = q
		bx = s
		goto an
	}
	ar = d + 36
	as = d + 32
	goto M
N:
	m.StepsLeft = b - 1
	fm = Fn6536(m, c, ar, as)
	a = m.M
	b = m.StepsLeft
	fn = m.G1
	if fn == 1 {
		h = c
		i = e
		j = ar
		k = as
		l = q
		o = s
		n = 6
		goto a
	}
	cs = fm
	goto O
P:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	at = L + 4
	if uint32(at) < uint32(L) {
		aA = L
		aB = a8
		bm = at
		bn = q
		by = s
		goto i
	}
	if uint32(a8) < uint32(at) {
		aA = L
		aB = a8
		bm = at
		bn = q
		by = s
		goto i
	}
	fp = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ct = base.I32_reinterpret_f32(base.F32_demote_f64(s))
	cu = 16711935
	*(*int32)(unsafe.Add(a, uint32(fp+L))) = base.I32_rotr(ct&cu, int32(8)) | base.I32_rotr(ct, int32(24))&cu
	fq = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = fq + 4
	m.G0 = d + 48
	m.StepsLeft = b
	return
R:
	fs = *(*int32)(unsafe.Add(a, _consts[65]))
	au = fs
	goto S
T:
	m.StepsLeft = b - 1
	Fn4979(m, au, 25375931, 0)
	a = m.M
	b = m.StepsLeft
	fu = m.G1
	if fu == 1 {
		h = au
		i = e
		j = a9
		k = ba
		l = bb
		o = bu
		n = 7
		goto a
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	fx = *(*int32)(unsafe.Add(a, _consts[64]))
	av = fx
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn4979(m, av, 25376227, 0)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		h = av
		i = e
		j = bc
		k = bd
		l = be
		o = bv
		n = 8
		goto a
	}
	goto aa
ab:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = O
	fC = *(*int32)(unsafe.Add(a, _consts[13]))
	ax = fC
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn4979(m, ax, 25357799, d)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		h = ax
		i = e
		j = aw
		k = N
		l = O
		o = aC
		n = 9
		goto a
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	fH = *(*int32)(unsafe.Add(a, _consts[65]))
	ay = fH
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4979(m, ay, 25375931, 0)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		h = ay
		i = e
		j = bg
		k = bh
		l = bi
		o = bw
		n = 10
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	fM = *(*int32)(unsafe.Add(a, _consts[64]))
	az = fM
	goto ap
aq:
	m.StepsLeft = b - 1
	Fn4979(m, az, 25376227, 0)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		h = az
		i = e
		j = bj
		k = bk
		l = bl
		o = bx
		n = 11
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aA
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aB
	fR = *(*int32)(unsafe.Add(a, _consts[13]))
	bo = fR
	bp = d + 16
	goto au
av:
	m.StepsLeft = b - 1
	Fn4979(m, bo, 25357799, bp)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		h = bo
		i = bp
		j = aB
		k = bm
		l = bn
		o = by
		n = 12
		goto a
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6925(m *base.Module, l0 int32, l1 int32) {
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
	bV = Fn4504(m, e)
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
	ck = Fn4504(m, h)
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
	cn = Fn4511(m, am)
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
	cs = Fn9431(m, Q, ao, an)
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
	cM = *(*int32)(unsafe.Add(a, _consts[45]))
	if cM <= a8 {
		ar = 0
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(a8<<4)+uint32(_consts[46])))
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
	c7 = *(*int32)(unsafe.Add(a, _consts[13]))
	W = c7
	goto aI
aJ:
	ba = 0
	m.StepsLeft = b - 1
	Fn4979(m, W, 25234939, ba)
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
	dc = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	dd = Fn12614(m, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	de = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	aw = dd
	ax = de
	ay = dc
	goto aO
aP:
	m.StepsLeft = b - 1
	dg = Fn9412(m, ay, G, aw, ax)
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
	dx = Fn9322(m, A, z, c)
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
	dD = Fn9325(m, A, z, Y)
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
	dM = Fn9457(m, Z, I, aa)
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
	dT = Fn9457(m, ac, ad, ae)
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
	dZ = Fn9457(m, aG, k, d)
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
func Fn7891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bI, bJ, bK, bL, bM, i, bN, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var bW, e, c, d, aS, aT, aU, aV, aW, aX, am, bX, bY, bZ, b0, b1 int32
	var b2, b3, l, b4, b5, aY, an, f, n, b6, aZ, a0, a1, O, W, g int32
	var j, b7, v, X, b8, a2, b9, ca, U, P, Q, cb, a3, cc, a4, cd int32
	var ce, ao, cf, ap, cg, ch, a5, ci, w, cj, ck, cl, o, cm, R, cn int32
	var a6, a7, a8, a9, Y, K, L, co, cp, ba, bb, cq, bc, S, aq, cr int32
	var N, cs, ct, cu, cv, cw, p, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var h, V, ar, Z, as, bd, be, bf, at, cG, cH, cI, cJ, cK, cL, cM int32
	var au, cN, cO, bg, cP, cQ, cR, bh, bi, cS, cT, aa, ab, av, aw, cU int32
	var bj, cV, cW, bk, cX, bl, cY, cZ, bm, c0, c1, c2, ac, ax, ay, az int32
	var c3, c4, bn, c5, bo, c6, bp, bq, br, bs, bt, c7, c8, c9, da, db int32
	var dc, q, dd, de, df, dg, dh, bu, aA, x, di, bv, bw, dj, bx, dk int32
	var ad, ae, af, dl, aB, dm, dn, aC, do, aD, aE, aF, dp, by, bz, bA int32
	var bB, aG, ag, dq, bC, aH, T, dr, bD, bE, bF, bG, ds, ah, ai, aj int32
	var dt, aI, du, dv, aJ, dw, aK, aL, aM, dx, aN, dy, r, s, y, t int32
	var z, A, dz, dA, dB, ak, dC, dD, dE, bH, dF, aO, aP, aQ, aR, dG int32
	var dH, dI, dJ, al, dK, B, C, D, E, F, G, H, I, J, dL, dM int32
	var dN, dO, dP, dQ, k, dR, dS, dT int32
	u = 0
	bI = m.G1
	if bI == 2 {
		goto i
	}
	e = l0
	c = l1
	d = l2
	aS = u
	aT = u
	aU = u
	aV = u
	aW = u
	aX = u
	am = u
j:
	bX = m.G1
	if bX == 2 {
		goto k
	}
	l = u
l:
	b4 = m.G1
	if b4 == 0 {
		goto m
	}
	an = aS
	f = aT
	n = aV
n:
	b6 = m.G1
	if b6 == 0 {
		goto o
	}
	O = an
	W = aU
	g = aW
	j = aX
p:
	b7 = m.G1
	if b7 == 0 {
		goto q
	}
	U = O
	P = W
	Q = am
r:
	cb = m.G1
	if U != 0 {
		goto s
	}
	a3 = 1
t:
	if a3 != 0 {
		goto u
	}
	ap = U
v:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
	w = ap
x:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	o = P
z:
	cm = m.G1
	if cm == 0 {
		goto A
	}
	a8 = w
	a9 = Q
B:
	Y = a8
	K = o
	L = a9
c:
	co = m.G1
	if co == 0 {
		goto C
	}
	S = Y
	aq = f
D:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(l == 3) != 0 {
		goto E
	}
F:
	dh = m.G1
	if dh == 0 {
		goto G
	}
	aA = e
	x = aq
H:
	di = m.G1
	if di == 0 {
		goto I
	}
	ad = aA
	ae = S
	af = x
J:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(l == 4) != 0 {
		goto K
	}
	aC = af
L:
	do = m.G1
	if do == 0 {
		goto M
	}
N:
	aD = ad
	aE = ae
	aF = aC
e:
	dp = m.G1
	if dp == 0 {
		goto O
	}
	bA = aD
P:
	bB = bA
	aG = aE
	ag = aF
Q:
	dq = m.G1
	if dq == 0 {
		goto R
	}
	aH = bB
	T = c
S:
	dr = m.G1
	if dr == 0 {
		goto T
	}
	ah = aH
	ai = T
	aj = ag
U:
	dt = m.G1
	if base.B2i32(dt == 0)|base.B2i32(l == 5) != 0 {
		goto V
	}
	aJ = ah
W:
	dw = m.G1
	if dw == 0 {
		goto X
	}
Y:
	aK = aJ
	aL = ai
	aM = aj
f:
	dx = m.G1
	if dx == 0 {
		goto Z
	}
	r = aK
	s = aL
	y = aG
	t = aM
	z = K
	A = L
b:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(l == 6) != 0 {
		goto aa
	}
	ak = g
ab:
	dC = m.G1
	if dC == 0 {
		goto ac
	}
	aO = y
	aP = z
	aQ = j
	aR = A
ad:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(l == 7) != 0 {
		goto ae
	}
af:
	dI = m.G1
	if dI == 0 {
		goto ag
	}
ah:
	al = t
d:
	dK = m.G1
	if dK == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 40
	bM = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	bO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bR = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(i)+28))
	bU = *(*int32)(unsafe.Add(a, uint32(i)+32))
	bV = *(*int32)(unsafe.Add(a, uint32(i)+36))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	e = bN
	c = bW
	d = bO
	aS = bP
	aT = bQ
	aU = bR
	aV = bS
	aW = bT
	aX = bU
	am = bV
	goto j
a:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = J
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = I
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 40
	m.StepsLeft = b
	return 0
k:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	l = b3
	goto l
m:
	b5 = m.G0
	aY = b5 - 16
	m.G0 = aY
	an = base.B2i32(d == 0)
	f = 1
	n = aY
	goto n
o:
	if an != 0 {
		al = f
		goto d
	}
	aZ = 4
	a0 = c + aZ
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	O = a1
	W = base.B2i32(a1 == 0)
	g = d + aZ
	j = a0
	goto p
q:
	if W != 0 {
		Y = O
		K = W
		L = am
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	X = base.B2i32(v == 0)
	if v == 0 {
		Y = O
		K = v
		L = X
		goto c
	}
	b8 = base.B2i32(O == v)
	if O == v {
		r = e
		s = c
		y = b8
		t = f
		z = v
		A = X
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b9 = base.B2i32(a2 == 0)
	if a2 == 0 {
		r = e
		s = c
		y = b9
		t = f
		z = v
		A = X
		goto b
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c+8)))
	U = ca
	P = v
	Q = X
	goto r
s:
	a3 = cb
	goto t
u:
	cc = m.G1
	a4 = 0
	if base.B2i32(cc == a4)|base.B2i32(l == a4) != 0 {
		goto aj
	}
	ao = U
ak:
	cf = m.G1
	if cf == 0 {
		r = e
		s = c
		y = ao
		t = f
		z = P
		A = Q
		goto b
	}
	ap = ao
	goto v
aj:
	m.StepsLeft = b - 1
	cd = Fn7905(m, d)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		B = e
		C = c
		D = U
		E = f
		F = P
		G = g
		H = j
		I = Q
		J = 0
		goto a
	}
	ao = cd
	goto ak
w:
	m.StepsLeft = b - 1
	ch = Fn7905(m, c)
	a = m.M
	b = m.StepsLeft
	a5 = 1
	ci = m.G1
	if ci == a5 {
		B = e
		C = c
		D = ap
		E = f
		F = P
		G = g
		H = j
		I = Q
		J = a5
		goto a
	}
	w = ch
	goto x
y:
	m.StepsLeft = b - 1
	ck = Fn7905(m, d)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		B = e
		C = c
		D = w
		E = f
		F = P
		G = g
		H = j
		I = Q
		J = 2
		goto a
	}
	o = ck
	goto z
A:
	R = base.B2i32(w == o)
	if R == 0 {
		goto al
	}
	a7 = base.B2i32(w == 1)
	if w == 1 {
		r = e
		s = c
		y = a7
		t = f
		z = o
		A = R
		goto b
	}
	a8 = a7
	a9 = R
	goto B
al:
	cn = base.B2i32(w == 1)
	if w == 1 {
		r = e
		s = c
		y = cn
		t = f
		z = o
		A = R
		goto b
	}
	a6 = base.B2i32(o != 1)
	if o != 1 {
		Y = a6
		K = o
		L = R
		goto c
	}
	r = e
	s = c
	y = a6
	t = f
	z = o
	A = R
	goto b
C:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = 4
	bb = *(*int32)(unsafe.Add(a, uint32(cp+ba)))
	cq = *(*int32)(unsafe.Add(a, uint32(g)))
	bc = *(*int32)(unsafe.Add(a, uint32(cq+ba)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(n))) = bb
	S = bc
	aq = bb
	goto D
E:
	N = 0
	cs = m.G1
	if cs == 2 {
		goto am
	}
	h = e
	V = N
	ar = 25353038
	Z = n
	as = N
	bd = N
	be = N
	bf = N
	at = N
an:
	cG = m.G1
	if cG == 2 {
		goto ao
	}
	au = N
ap:
	cN = m.G1
	if cN == 0 {
		goto aq
	}
	aa = V
	ab = bd
	av = be
	aw = bf
ar:
	cU = m.G1
	bj = 0
	if base.B2i32(cU == bj)|base.B2i32(au == bj) != 0 {
		goto as
	}
	bk = aa
at:
	cX = m.G1
	if cX == 0 {
		goto au
	}
	ac = h
	ax = bk
	ay = as
	az = at
av:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(au == 1) != 0 {
		goto aw
	}
	bo = ac
ax:
	c6 = m.G1
	if c6 == 0 {
		goto ay
	}
g:
	dg = m.G1
	if dg == 1 {
		B = e
		C = c
		D = S
		E = aq
		F = K
		G = g
		H = j
		I = L
		J = 3
		goto a
	}
	goto F
am:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 36
	cw = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(p)))
	cy = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(p)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(p)+24))
	cD = *(*int32)(unsafe.Add(a, uint32(p)+28))
	cE = *(*int32)(unsafe.Add(a, uint32(p)+32))
	cF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	h = cx
	V = cF
	ar = cy
	Z = cz
	as = cA
	bd = cB
	be = cC
	bf = cD
	at = cE
	goto an
h:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = bt
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = bs
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 36
	goto g
ao:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 4
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	au = cM
	goto ap
aq:
	cO = m.G0
	bg = cO - 16
	m.G0 = bg
	if V != 0 {
		goto az
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(h+40)))
	cR = *(*int32)(unsafe.Add(a, uint32(h+36)))
	bh = cQ - cR
	bi = h + 144
aA:
	cS = *(*int32)(unsafe.Add(a, uint32(bi)))
	cT = *(*int32)(unsafe.Add(a, uint32(h+180)))
	aa = cT
	ab = bg
	av = bh
	aw = cS
	goto ar
az:
	cP = *(*int32)(unsafe.Add(a, uint32(V+12)))
	bh = cP
	bi = V + 8
	goto aA
as:
	m.StepsLeft = b - 1
	cV = Fn6218(m, aa)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		bp = h
		bq = aa
		br = as
		bs = at
		bt = 0
		goto h
	}
	bk = cV
	goto at
au:
	bl = h + 240
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	cZ = cY | 4096
	*(*uint16)(unsafe.Add(a, uint32(bl))) = uint16(cZ)
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = Z
	bm = h + 260
	c0 = *(*int32)(unsafe.Add(a, uint32(bm)))
	c1 = *(*int32)(unsafe.Add(a, uint32(h+152)))
	c2 = *(*int32)(unsafe.Add(a, uint32(h+156)))
	ac = c2
	ax = bm
	ay = c0
	az = c1
	goto av
aw:
	m.StepsLeft = b - 1
	c4 = Fn4978(m, ay, az, aw, av, ac, ar, Z)
	a = m.M
	b = m.StepsLeft
	bn = 1
	c5 = m.G1
	if c5 == bn {
		bp = ac
		bq = ax
		br = ay
		bs = az
		bt = bn
		goto h
	}
	bo = c4
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(ax))) = bo
	m.G0 = ab + 16
	goto g
G:
	bu = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aA = base.B2i32(bu <= 0)
	x = bu
	goto H
I:
	if aA == 0 {
		goto aB
	}
	dj = base.B2i32(0 <= x)
	if 0 <= x {
		bB = dj
		aG = S
		ag = x
		goto Q
	}
	bx = c + 12
	dk = *(*int32)(unsafe.Add(a, uint32(bx)))
	ad = bx
	ae = dk
	af = x + 1
	goto J
aB:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	bw = base.B2i32(bv == 1)
	if bv == 1 {
		aD = bw
		aE = S
		aF = x
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	aD = bw
	aE = S
	aF = x
	goto e
K:
	aB = 1
	m.StepsLeft = b - 1
	dm = Fn5738(m, ae, aB, aB, af)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == aB {
		B = ad
		C = c
		D = ae
		E = af
		F = K
		G = g
		H = j
		I = L
		J = 4
		goto a
	}
	aC = dm
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC
	goto N
O:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(by)
	bA = bz
	goto P
R:
	bC = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aH = base.B2i32(bC <= 0)
	T = bC
	goto S
T:
	if aH == 0 {
		goto aC
	}
	bF = 0
	if bF <= T {
		al = bF
		goto d
	}
	bG = d + 12
	ds = *(*int32)(unsafe.Add(a, uint32(bG)))
	ah = ds
	ai = T + 1
	aj = bG
	goto U
aC:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	bE = base.B2i32(bD == 1)
	if bD == 1 {
		aK = bE
		aL = T
		aM = ag
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	aK = bE
	aL = T
	aM = ag
	goto f
V:
	aI = 1
	m.StepsLeft = b - 1
	du = Fn5738(m, ah, aI, aI, ai)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == aI {
		B = ah
		C = ai
		D = aG
		E = aj
		F = K
		G = g
		H = j
		I = L
		J = 5
		goto a
	}
	aJ = du
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aJ
	goto Y
Z:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aN
	dy = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*uint8)(unsafe.Add(a, uint32(dy))) = uint8(aN)
	al = aN
	goto d
aa:
	m.StepsLeft = b - 1
	dA = Fn7905(m, d)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		B = r
		C = s
		D = y
		E = t
		F = z
		G = g
		H = j
		I = A
		J = 6
		goto a
	}
	ak = dA
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ak
	dD = *(*int32)(unsafe.Add(a, uint32(d+8)))
	dE = *(*int32)(unsafe.Add(a, uint32(d+4)))
	bH = 12
	dF = *(*int32)(unsafe.Add(a, uint32(d+bH)))
	aO = dF
	aP = dD
	aQ = dE
	aR = n + bH
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn7930(m, r, s, aO, aP, aQ, ak, aR)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		B = r
		C = s
		D = aO
		E = t
		F = aP
		G = ak
		H = aQ
		I = aR
		J = 7
		goto a
	}
	goto af
ag:
	dJ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = dJ
	goto ah
ai:
	m.G0 = n + 16
	m.StepsLeft = b
	return al
}
func Fn8241(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bG, bH, bI, bJ, bK, t, bL, bM, bN, bO, bP, bQ, bR, d, s int32
	var aK, F, G, aL, ak, bS, bT, bU, bV, bW, bX, bY, e, bZ, aM, H int32
	var x, b0, aN, al, b1, aO, am, b2, b3, b4, b5, b6, an, b7, b8, b9 int32
	var I, aP, aQ, ca, cb, cc, cd, ce, cf, cg, aR, ch, ci, aS, ao, r int32
	var cj, ap, aT, aq, aU, aV, ck, y, aW, cl, ar, as, cm, cn, at, aX int32
	var aY, co, aZ, a0, cp, au, cq, a1, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, av, cA, cB, cC, cD, cE, a2, cF, J, K, cG, a3, a4, L, a5 int32
	var N, a6, z, cH, cI, cJ, O, cK, a7, cL, cM, a8, P, a9, ba, bb int32
	var bc, bd, be, bf, bg, bh, cN, bi, bj, cO, bk, g, bl, bm, bn, bo int32
	var f, h, cP, cQ, bp, cR, p, c, cS, cT, Q, cU, cV, cW, aw, cX int32
	var cY, R, cZ, c0, c1, ax, c2, c3, S, c4, c5, c6, ay, c7, c8, T int32
	var c9, da, db, az, dc, dd, U, de, df, dg, aA, dh, di, V, dj, dk int32
	var dl, W, dm, dn, do, X, A, dp, aB, dq, dr, ds, dt, du, B, dv int32
	var dw, dx, dy, dz, Y, bq, Z, br, bs, dA, dB, dC, dD, dE, dF, dG int32
	var aC, dH, dI, bt, C, aD, bu, bv, dJ, bw, aa, ab, dK, ac, dL, dM int32
	var dN, bx, ad, ae, dO, by, dP, bz, dQ, dR, bA, bB, bC, bD, dS, dT int32
	var dU, dV, dW, dX, D, dY, dZ, d0, d1, d2, aE, af, d3, d4, ag, d5 int32
	var d6, d7, aF, ah, d8, d9, ai, ea, eb, ec, E, bE, ed, ee, w, ef int32
	var eg, eh, ei, aj, ej, ek, el, aG, aH, em, en, aI, eo, ep, q, eq int32
	var aJ, bF, er, i, j, k, l, n, o, es, et, eu, ev, ew, ex, u int32
	var ey, ez, eA int32
	_ = cr
	v = 0
	bG = m.G1
	if bG == 2 {
		goto i
	}
	d = l0
	s = l1
	aK = v
	F = v
	G = v
	aL = v
	ak = v
j:
	bS = m.G1
	if bS == 2 {
		goto k
	}
	e = v
l:
	bZ = m.G1
	if bZ == 0 {
		goto m
	}
	H = aK
	x = aL
n:
	b0 = m.G1
	if H != 0 {
		goto o
	}
	aN = 1
p:
	al = 0
	b1 = m.G1
	if base.B2i32(b1 == al)|base.B2i32(e == al) != 0 {
		goto q
	}
	aO = al
r:
	if aO != 0 {
		goto s
	}
t:
	cE = m.G1
	if cE == 0 {
		goto u
	}
	J = H
	K = ak
v:
	cG = m.G1
	if cG == 0 {
		goto w
	}
	a4 = J
	L = F
	a5 = x
x:
	N = a4
	a6 = G
	z = a5
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = m.G1
	if cH == 0 {
		goto z
	}
	O = a6
A:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 1) != 0 {
		goto B
	}
C:
	cM = m.G1
	if cM == 0 {
		goto D
	}
	bb = N
	bc = O
	bd = z
E:
	be = bb
	bf = L
	bg = bc
	bh = bd
F:
	cN = m.G1
	if cN == 0 {
		goto G
	}
	bk = be
	g = bf
	bl = bh
	bm = K
H:
	bn = bk
	bo = bg
	f = bl
	h = bm
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto J
	}
	p = bn
	c = bo
K:
	cS = m.G1
	if cS == 0 {
		goto L
	}
	Q = p
M:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(e == 2) != 0 {
		goto N
	}
O:
	cW = m.G1
	if cW == 0 {
		q = c
		goto b
	}
	aw = Q
P:
	cX = m.G1
	if cX == 0 {
		goto Q
	}
	R = aw
R:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(e == 3) != 0 {
		goto S
	}
T:
	c1 = m.G1
	if c1 == 0 {
		q = c
		goto b
	}
	ax = R
U:
	c2 = m.G1
	if c2 == 0 {
		goto V
	}
	S = ax
W:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 4) != 0 {
		goto X
	}
Y:
	c6 = m.G1
	if c6 == 0 {
		q = c
		goto b
	}
	ay = S
Z:
	c7 = m.G1
	if c7 == 0 {
		goto aa
	}
	T = ay
ab:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(e == 5) != 0 {
		goto ac
	}
ad:
	db = m.G1
	if db == 0 {
		q = c
		goto b
	}
	az = T
ae:
	dc = m.G1
	if dc == 0 {
		goto af
	}
	U = az
ag:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 6) != 0 {
		goto ah
	}
ai:
	dg = m.G1
	if dg == 0 {
		q = c
		goto b
	}
	aA = U
aj:
	dh = m.G1
	if dh == 0 {
		goto ak
	}
	V = aA
al:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
an:
	dl = m.G1
	if dl == 0 {
		q = c
		goto b
	}
	W = V
ao:
	dm = m.G1
	if dm == 0 {
		goto ap
	}
	X = W
	A = c
aq:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(e == 8) != 0 {
		goto ar
	}
as:
	d2 = m.G1
	if d2 == 0 {
		q = A
		goto b
	}
	aE = X
	af = A
at:
	d3 = m.G1
	if d3 == 0 {
		goto au
	}
	ag = aE
av:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(e == 9) != 0 {
		goto aw
	}
ax:
	d7 = m.G1
	if d7 == 0 {
		q = af
		goto b
	}
	aF = ag
	ah = af
ay:
	d8 = m.G1
	if d8 == 0 {
		goto az
	}
	ai = aF
aA:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(e == 10) != 0 {
		goto aB
	}
aC:
	ec = m.G1
	if ec == 0 {
		q = ah
		goto b
	}
	E = ai
	bE = ah
aD:
	ed = m.G1
	if ed == 0 {
		goto aE
	}
	w = bE
aF:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(e == 11) != 0 {
		goto aG
	}
aH:
	eh = m.G1
	if eh == 0 {
		goto aI
	}
	aj = E
aJ:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 12) != 0 {
		goto aK
	}
aL:
	el = m.G1
	if el == 0 {
		q = w
		goto b
	}
	aG = aj
	aH = w
aM:
	em = m.G1
	if em == 0 {
		goto aN
	}
	aI = aG
aO:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(e == 13) != 0 {
		goto aP
	}
aQ:
	q = aH
b:
	eq = m.G1
	if eq == 0 {
		goto aR
	}
c:
	m.StepsLeft = b
	return
i:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 28
	bK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bK)))
	bL = *(*int32)(unsafe.Add(a, uint32(t)))
	bM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(t)+20))
	bR = *(*int32)(unsafe.Add(a, uint32(t)+24))
	d = bL
	s = bM
	aK = bN
	F = bR
	G = bO
	aL = bP
	ak = bQ
	goto j
a:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = o
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = j
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 28
	m.StepsLeft = b
	return
k:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	e = bY
	goto l
m:
	if s == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s+32)))
	H = base.B2i32(aM == 0)
	x = aM
	goto n
o:
	aN = b0
	goto p
q:
	aO = aN
	goto r
s:
	am = 0
	b2 = m.G1
	if b2 == 2 {
		goto aS
	}
	I = x
	aP = am
	aQ = am
aT:
	ca = m.G1
	if ca == 2 {
		goto aU
	}
	aR = am
aV:
	ch = m.G1
	if ch == 0 {
		goto aW
	}
	ao = aP
	r = aQ
aX:
	cj = m.G1
	if cj == 0 {
		goto aY
	}
	au = ao
aZ:
	cq = m.G1
	a1 = 0
	if base.B2i32(cq == a1)|base.B2i32(aR == a1) != 0 {
		goto a0
	}
e:
	ct = m.G1
	if ct == 0 {
		goto a1
	}
f:
	cD = m.G1
	if cD == 1 {
		i = H
		j = F
		k = G
		l = x
		n = ak
		o = 0
		goto a
	}
	goto t
aS:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 12
	b6 = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(b6)))
	b7 = *(*int32)(unsafe.Add(a, uint32(an)))
	b8 = *(*int32)(unsafe.Add(a, uint32(an)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(an)+8))
	I = b7
	aP = b9
	aQ = b8
	goto aT
a2:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(av))) = I
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 12
	goto f
aU:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	aR = cg
	goto aV
aW:
	ci = m.G0
	aS = ci - 16
	m.G0 = aS
	ao = base.B2i32(I == 0)
	r = aS
	goto aX
aY:
	if ao != 0 {
		goto e
	}
	ap = 0
	aT = *(*int32)(unsafe.Add(a, _consts[44]))
	if aT == ap {
		goto a3
	}
	y = aT
a4:
	aW = y + 156
	if y != 0 {
		goto a5
	}
a6:
	ar = y
	as = aW
g:
	m.StepsLeft = b - 1
	cm = Fn5522(m, ar)
	a = m.M
	b = m.StepsLeft
	at = as
	aX = cm
a7:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = at
	aY = *(*int32)(unsafe.Add(a, uint32(at)))
	if aY != 0 {
		goto a8
	}
	aZ = 0
a9:
	a0 = 0
	*(*uint16)(unsafe.Add(a, uint32(r)+13)) = uint16(a0)
	*(*uint8)(unsafe.Add(a, uint32(r)+15)) = uint8(a0)
	cp = aZ & 1
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(cp)
	au = r + 4
	goto aZ
ba:
	cn = *(*int32)(unsafe.Add(a, uint32(y+328)))
	at = aW
	aX = cn
	goto a7
a3:
	m.StepsLeft = b - 1
	aq = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aq
	aU = 156
	if aq == 0 {
		ar = ap
		as = aU
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aq+28)))
	if aV == 0 {
		ar = ap
		as = aU
		goto g
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aV+12)))
	y = ck
	goto a4
a5:
	cl = *(*int32)(unsafe.Add(a, _consts[54]))
	if cl == 0 {
		goto ba
	}
	goto a6
a8:
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aY+8))))
	aZ = co
	goto a9
a0:
	m.StepsLeft = b - 1
	cr = Fn9343(m, I, 2760, au)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto a2
	}
	goto e
a1:
	m.G0 = r + 16
	goto f
u:
	a2 = s + 20
	cF = *(*int32)(unsafe.Add(a, uint32(a2)))
	J = base.B2i32(cF == 0)
	K = a2
	goto v
w:
	if J != 0 {
		be = J
		bf = F
		bg = G
		bh = x
		goto F
	}
	a3 = 0
	a4 = a3
	L = s + 16
	a5 = a3
	goto x
z:
	cI = *(*int32)(unsafe.Add(a, uint32(L)))
	cJ = *(*int32)(unsafe.Add(a, uint32(z+cI)))
	O = cJ
	goto A
B:
	m.StepsLeft = b - 1
	Fn5611(m, d, O)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	cL = m.G1
	if cL == a7 {
		i = N
		j = L
		k = O
		l = z
		n = K
		o = a7
		goto a
	}
	goto C
D:
	a8 = z + 4
	P = N + 1
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	ba = base.B2i32(uint32(P) < uint32(a9))
	if uint32(P) < uint32(a9) {
		N = P
		a6 = ba
		z = a8
		goto y
	}
	bb = P
	bc = ba
	bd = a8
	goto E
G:
	bi = s + 8
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	cO = base.B2i32(bj == 0)
	if bj == 0 {
		goto c
	}
	bk = cO
	g = bi
	bl = 24
	bm = 0
	goto H
J:
	cQ = *(*int32)(unsafe.Add(a, uint32(s)))
	bp = f + cQ
	cR = *(*int32)(unsafe.Add(a, uint32(bp-24)))
	p = bp
	c = cR
	goto K
L:
	switch c {
	case 0:
	case 1:
		W = p
		goto ao
	case 2:
		aA = p
		goto aj
	case 3:
		aE = p
		af = c
		goto at
	case 4:
		aF = p
		ah = c
		goto ay
	case 5:
		aw = p
		goto P
	case 6:
		ax = p
		goto U
	case 7:
		ay = p
		goto Z
	case 8:
		az = p
		goto ae
	case 9:
		E = p
		bE = c
		goto aD
	case 10:
		aG = p
		aH = c
		goto aM
	default:
		q = c
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	Q = cT
	goto M
N:
	m.StepsLeft = b - 1
	Fn5611(m, d, Q)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		i = Q
		j = g
		k = c
		l = f
		n = h
		o = 2
		goto a
	}
	goto O
Q:
	cY = *(*int32)(unsafe.Add(a, uint32(aw)))
	R = cY
	goto R
S:
	m.StepsLeft = b - 1
	Fn5611(m, d, R)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		i = R
		j = g
		k = c
		l = f
		n = h
		o = 3
		goto a
	}
	goto T
V:
	c3 = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	S = c3
	goto W
X:
	m.StepsLeft = b - 1
	Fn5611(m, d, S)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		i = S
		j = g
		k = c
		l = f
		n = h
		o = 4
		goto a
	}
	goto Y
aa:
	c8 = *(*int32)(unsafe.Add(a, uint32(ay+16)))
	T = c8
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn5611(m, d, T)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		i = T
		j = g
		k = c
		l = f
		n = h
		o = 5
		goto a
	}
	goto ad
af:
	dd = *(*int32)(unsafe.Add(a, uint32(az+4)))
	U = dd
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5611(m, d, U)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		i = U
		j = g
		k = c
		l = f
		n = h
		o = 6
		goto a
	}
	goto ai
ak:
	di = *(*int32)(unsafe.Add(a, uint32(aA+16)))
	V = di
	goto al
am:
	m.StepsLeft = b - 1
	Fn5611(m, d, V)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		i = V
		j = g
		k = c
		l = f
		n = h
		o = 7
		goto a
	}
	goto an
ap:
	dn = *(*int32)(unsafe.Add(a, uint32(W)))
	do = *(*int32)(unsafe.Add(a, uint32(W+4)))
	X = do
	A = dn
	goto aq
ar:
	aB = 0
	dq = m.G1
	if dq == 2 {
		goto bb
	}
	Y = d
	bq = A
	Z = X
	br = aB
	bs = aB
bc:
	dA = m.G1
	if dA == 2 {
		goto bd
	}
	aC = aB
be:
	dH = m.G1
	if dH == 0 {
		goto bf
	}
	bt = bs
bg:
	C = bq
	aD = Z
	bu = br
	bv = bt
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = m.G1
	if dJ == 0 {
		goto bi
	}
	aa = bu
	ab = bv
bj:
	dK = m.G1
	ac = 0
	dL = m.G1
	if base.B2i32(aa&base.B2i32(dK == ac) == ac)&(base.B2i32(dL == ac)|base.B2i32(aC == ac)) != 0 {
		goto bk
	}
bl:
	dN = m.G1
	if dN == 0 {
		goto bm
	}
	ad = aa
	ae = ab
bn:
	dO = m.G1
	by = 0
	if ad&base.B2i32(dO == by) == by {
		goto bo
	}
bp:
	dR = m.G1
	if dR == 0 {
		goto bq
	}
d:
	d1 = m.G1
	if d1 == 1 {
		i = X
		j = g
		k = A
		l = f
		n = h
		o = 8
		goto a
	}
	goto as
bb:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 20
	du = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(du)))
	dv = *(*int32)(unsafe.Add(a, uint32(B)))
	dw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	dx = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dy = *(*int32)(unsafe.Add(a, uint32(B)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(B)+16))
	Y = dv
	bq = dw
	Z = dx
	br = dz
	bs = dy
	goto bc
h:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bD
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Y
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bC
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = bB
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 20
	goto d
bd:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	aC = dG
	goto be
bf:
	dI = base.B2i32(Z <= 0)
	if Z <= 0 {
		goto d
	}
	bt = dI
	goto bg
bi:
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	aa = base.B2i32(bw == 0)
	ab = bw
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn5611(m, Y, ab)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		bB = aa
		bC = ab
		bD = 0
		goto h
	}
	goto bl
bm:
	bx = *(*int32)(unsafe.Add(a, uint32(C+4)))
	ad = base.B2i32(bx == 0)
	ae = bx
	goto bn
bo:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(aC == 1) != 0 {
		goto br
	}
bs:
	goto bp
br:
	m.StepsLeft = b - 1
	Fn5611(m, Y, ae)
	a = m.M
	b = m.StepsLeft
	bz = 1
	dQ = m.G1
	if dQ == bz {
		bB = ad
		bC = ae
		bD = bz
		goto h
	}
	goto bs
bq:
	bA = aD - 1
	if bA != 0 {
		C = C + 12
		aD = bA
		bu = ad
		bv = ae
		goto bh
	}
	goto d
au:
	d4 = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	ag = d4
	goto av
aw:
	m.StepsLeft = b - 1
	Fn5611(m, d, ag)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		i = ag
		j = g
		k = af
		l = f
		n = h
		o = 9
		goto a
	}
	goto ax
az:
	d9 = *(*int32)(unsafe.Add(a, uint32(aF+16)))
	ai = d9
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5611(m, d, ai)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		i = ai
		j = g
		k = ah
		l = f
		n = h
		o = 10
		goto a
	}
	goto aC
aE:
	ee = *(*int32)(unsafe.Add(a, uint32(E)))
	w = ee
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5611(m, d, w)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		i = E
		j = g
		k = w
		l = f
		n = h
		o = 11
		goto a
	}
	goto aH
aI:
	ei = *(*int32)(unsafe.Add(a, uint32(E+16)))
	aj = ei
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5611(m, d, aj)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		i = aj
		j = g
		k = w
		l = f
		n = h
		o = 12
		goto a
	}
	goto aL
aN:
	en = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = en
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn5611(m, d, aI)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == 1 {
		i = aI
		j = g
		k = aH
		l = f
		n = h
		o = 13
		goto a
	}
	goto aQ
aR:
	aJ = h + 1
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	er = base.B2i32(uint32(aJ) < uint32(bF))
	if uint32(aJ) < uint32(bF) {
		bn = er
		bo = q
		f = f + 56
		h = aJ
		goto I
	}
	goto c
	goto c
}
func Fn8448(m *base.Module, l0 int32, l1 int32) int32 {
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
	b4 = *(*int32)(unsafe.Add(a, _consts[66]))
	D = base.B2i32(b4 != e)
	c = aZ
	goto o
p:
	if D != 0 {
		E = N
		F = ar
		goto t
	}
	O = 27856420
	goto q
r:
	m.StepsLeft = b - 1
	b7 = Fn8440(m)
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
	if at == 27856356 {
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
	a4 = base.B2i32(G != 27856456)
	if G != 27856456 {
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
	cA = Fn8442(m, s, 16, v)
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
	cF = Fn4143(m, s, V, 4, 0, 66)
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
	Fn12595(m, s, 16)
	a = m.M
	b = m.StepsLeft
	goto aJ
aK:
	m.StepsLeft = b - 1
	cJ = Fn8443(m, 27856420, v, W)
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
	Fn5546(m, T, z)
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
	c1 = Fn4160(m, aq)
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
	c4 = *(*int32)(unsafe.Add(a, _consts[67]))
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
	dn = Fn10805(m, ab, aC, aD, aE, bj)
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
	dB = Fn7566(m, ad)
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
	dV = Fn7372(m, af, bo)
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
	ea = Fn7323(m, g)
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
	ed = *(*int32)(unsafe.Add(a, _consts[68]))
	ag = ed
	aF = bt
	goto R
S:
	m.StepsLeft = b - 1
	Fn4979(m, ag, 25284100, c)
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
	er = *(*int32)(unsafe.Add(a, _consts[13]))
	an = c + 32
	ao = er
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn4979(m, ao, 25205415, an)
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
	ew = *(*int32)(unsafe.Add(a, _consts[68]))
	aR = ap + 16
	aS = ew
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn4979(m, aS, 25284003, aR)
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
func Fn8513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ai, by, bz, bA, bB, bC, C, bD, bE, bF, bG, bH, v, i, j, aK int32
	var aL, bI, bJ, bK, bL, bM, bN, bO, l, bP, bQ, aM, bR, bS, aN, bT int32
	var N, y, bU, bV, aO, aj, aP, bW, bX, O, bY, aQ, aR, bZ, aS, aT int32
	var aU, P, Q, b0, aV, b1, b2, b3, b4, b5, aW, b6, b7, R, ak, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, aX, aY, cg, ch, aZ, ci, cj, ck, cl int32
	var cm, cn, co, a0, cp, cq, cr, a1, cs, al, ct, z, d, a2, cu, cv int32
	var D, a3, cw, cx, a4, cy, am, cz, a5, cA, cB, a6, cC, a7, cD, S int32
	var a8, E, e, F, c, cE, cF, T, cG, a9, cH, G, cI, w, cJ, cK int32
	var cL, cM, cN, ba, bb, cO, H, cP, cQ, an, U, cR, cS, cT, ao, cU int32
	var bc, h, cV, cW, bd, be, cX, cY, ap, V, cZ, aq, c0, c1, c2, c3 int32
	var c4, W, c5, c6, c7, c8, I, X, ar, as, c9, da, db, dc, dd, de int32
	var df, Y, dg, bf, dh, di, x, dj, Z, dk, bg, bh, at, dl, dm, bi int32
	var dn, au, do, av, dp, dq, dr, aw, ax, ay, az, ds, dt, du, dv, dw int32
	var dx, aa, dy, dz, dA, aA, dB, aB, dC, g, f, dD, ab, dE, dF, dG int32
	var dH, dI, dJ, ac, dK, dL, dM, dN, ad, aC, aD, aE, dO, dP, dQ, dR int32
	var dS, dT, dU, dV, bj, bk, dW, dX, bl, dY, dZ, d0, d1, d2, d3, d4 int32
	var ae, d5, d6, d7, bm, d8, af, d9, ea, ag, eb, ec, ed, bn, J, A int32
	var ee, bo, aF, bp, ef, bq, K, B, eg, eh, br, bs, k, n, o, p int32
	var ei, bt, aG, aH, aI, ej, ek, ah, el, em, en, bu, bv, bw, bx, eo int32
	var ep, aJ, eq, er, es, q, r, s, t, u, et, eu, ev, ew, ex, ey int32
	var L, ez, eA, eB int32
	ai = 0
	by = m.G1
	if by == 2 {
		goto l
	}
	v = l0
	i = l1
	j = l2
	aK = ai
	aL = ai
m:
	bI = m.G1
	if bI == 2 {
		goto n
	}
	l = ai
o:
	bP = m.G1
	if bP == 0 {
		goto p
	}
	N = aK
	y = aL
q:
	bU = m.G1
	if bU == 0 {
		goto r
	}
	O = N
s:
	bY = m.G1
	if bY == 0 {
		goto t
	}
	P = j
	Q = O
u:
	b0 = m.G1
	aV = 0
	if base.B2i32(b0 == aV)|base.B2i32(l == aV) != 0 {
		goto v
	}
	al = v
w:
	ct = m.G1
	if ct == 0 {
		k = al
		n = i
		o = P
		p = Q
		goto b
	}
	z = al
	d = P
	a2 = Q
x:
	cu = m.G1
	cv = m.G1
	if cv != 0 {
		goto y
	}
	D = base.B2i32(z == 0)
z:
	if D != 0 {
		goto A
	}
	a3 = 1
B:
	if a3 != 0 {
		goto C
	}
	a5 = z
D:
	cA = m.G1
	if cA == 0 {
		goto E
	}
	e = a5
	F = i
	c = D
F:
	cE = m.G1
	if cE == 0 {
		goto G
	}
	T = F
H:
	cG = m.G1
	if cG == 0 {
		goto I
	}
	G = T
J:
	cI = m.G1
	if cI == 0 {
		goto K
	}
	U = G
L:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(l == 2) != 0 {
		goto M
	}
	ao = c
N:
	cU = m.G1
	if cU == 0 {
		J = U
		A = ao
		goto g
	}
	bc = U
	h = ao
O:
	cV = m.G1
	if cV == 0 {
		goto P
	}
	V = bc
Q:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(l == 3) != 0 {
		goto R
	}
	aB = h
S:
	dC = m.G1
	if dC == 0 {
		J = V
		A = aB
		goto g
	}
	g = V
	f = aB
a:
	dD = m.G1
	if dD != 0 {
		goto T
	}
	ab = y + 12
U:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(l == 4) != 0 {
		goto V
	}
	af = ab
W:
	d9 = m.G1
	if d9 == 0 {
		goto X
	}
	ag = f
Y:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(l == 5) != 0 {
		goto Z
	}
	bn = ag
aa:
	J = af
	A = bn
g:
	ee = m.G1
	if ee == 0 {
		goto ab
	}
	bo = J
	aF = A
ac:
	if e < aF {
		goto ad
	}
	bp = 0
ae:
	ef = m.G1
	if ef != 0 {
		goto af
	}
	bq = bp
ag:
	K = bo
	B = bq
ah:
	eg = m.G1
	if eg == 0 {
		goto ai
	}
	bs = e
aj:
	k = bs
	n = K
	o = d
	p = B
b:
	ei = m.G1
	if ei == 0 {
		goto ak
	}
	bt = k
	aG = n
	aH = o
	aI = p
al:
	ej = m.G1
	if ej == 0 {
		goto am
	}
	ah = bt
an:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(l == 6) != 0 {
		goto ao
	}
ap:
	en = m.G1
	if en == 0 {
		goto aq
	}
	bu = ah
	bv = aG
	bw = aH
	bx = aI
ar:
	eo = m.G1
	if eo == 0 {
		goto as
	}
	aJ = bu
at:
	eq = m.G1
	if base.B2i32(eq == 0)|base.B2i32(l == 7) != 0 {
		goto au
	}
av:
	es = m.G1
	if es == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 20
	bC = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	bE = *(*int32)(unsafe.Add(a, uint32(C)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(C)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(C)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	v = bD
	i = bH
	j = bE
	aK = bF
	aL = bG
	goto m
c:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = u
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(L))) = q
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = y
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 20
	m.StepsLeft = b
	return 0
n:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	l = bO
	goto o
p:
	bQ = m.G0
	aM = bQ - 16
	m.G0 = aM
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	if bR&4064 != 0 {
		goto ax
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aN = bS
ay:
	bT = *(*int32)(unsafe.Add(a, uint32(aN)))
	N = base.B2i32(bT == 2)
	y = aM
	goto q
ax:
	aN = j + 16
	goto ay
r:
	if N != 0 {
		bt = v
		aG = i
		aH = j
		aI = N
		goto al
	}
	bV = m.G0
	aO = 16
	aj = bV - aO
	m.G0 = aj
	m.StepsLeft = b - 1
	aP = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = aP
	bW = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	m.StepsLeft = b - 1
	bX = Fn10719(m, bW)
	a = m.M
	b = m.StepsLeft
	m.G0 = aj + aO
	O = base.B2i32(base.B2i32(bX != 0) == 0)
	goto s
t:
	if O != 0 {
		z = v
		d = j
		a2 = O
		goto x
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+1)))
	aR = base.B2i32(aQ&4064 == 0)
	if aQ&4064 == 0 {
		goto az
	}
	aS = j + 16
aA:
	aT = *(*int32)(unsafe.Add(a, uint32(aS+4)))
	aU = base.B2i32(aT == 2)
	if aT == 2 {
		bu = v
		bv = i
		bw = aU
		bx = aR
		goto ar
	}
	P = aU
	Q = aR
	goto u
az:
	bZ = *(*int32)(unsafe.Add(a, uint32(j+20)))
	aS = bZ
	goto aA
v:
	b1 = m.G1
	if b1 == 2 {
		goto aB
	}
	R = v
	ak = i
aC:
	b8 = m.G1
	b9 = m.G1
	if b9 == 2 {
		goto aD
	}
	aX = 0
aE:
	if base.B2i32(b8 == 0)|base.B2i32(aX == 0) != 0 {
		goto aF
	}
	aZ = R
aG:
	ci = m.G1
	if ci == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cs = m.G1
	if cs == 1 {
		q = v
		r = i
		s = P
		t = Q
		u = 0
		goto c
	}
	al = a1
	goto w
aB:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 8
	b5 = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(b5)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	b7 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	R = b6
	ak = b7
	goto aC
aI:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aY
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = R
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = ak
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	a1 = 0
	goto h
aD:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aX = cf
	goto aE
aF:
	aY = 0
	m.StepsLeft = b - 1
	cg = Fn10874(m, R, ak, aY)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto aI
	}
	aZ = cg
	goto aG
aH:
	a1 = aZ
	goto h
y:
	D = a2
	goto z
A:
	a3 = cu
	goto B
C:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(l == 1) != 0 {
		goto aJ
	}
	am = z
aK:
	cz = m.G1
	if cz == 0 {
		k = am
		n = i
		o = d
		p = D
		goto b
	}
	a5 = am
	goto D
aJ:
	m.StepsLeft = b - 1
	cx = Fn8511(m, z, i, d)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cy = m.G1
	if cy == a4 {
		q = z
		r = i
		s = d
		t = D
		u = a4
		goto c
	}
	am = cx
	goto aK
E:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+1)))
	if cB&4064 != 0 {
		goto aL
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d+20)))
	cD = *(*int32)(unsafe.Add(a, uint32(a7)))
	S = cD
	a8 = a7
aM:
	E = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = E
	if E == 2 {
		k = S
		n = i
		o = d
		p = E
		goto b
	}
	e = S
	F = base.B2i32(S&E&1 == 0)
	c = E
	goto F
aL:
	a6 = d + 16
	cC = *(*int32)(unsafe.Add(a, uint32(a6)))
	S = cC
	a8 = a6
	goto aM
G:
	if F != 0 {
		goto i
	}
	cF = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if cF&1 != 0 {
		goto i
	}
	if e <= c {
		bo = F
		aF = c
		goto ac
	}
	k = 2
	n = F
	o = d
	p = c
	goto b
i:
	T = base.B2i32(e == 0)
	goto H
I:
	if T != 0 {
		g = T
		f = c
		goto a
	}
	a9 = e & 3
	if a9 != 0 {
		g = a9
		f = c
		goto a
	}
	cH = *(*int32)(unsafe.Add(a, uint32(e)))
	G = cH&31 - 4
	goto J
K:
	switch G {
	case 0:
		bc = G
		h = c
		goto O
	case 1:
	default:
		g = G
		f = c
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e+4)))
	cJ = *(*int32)(unsafe.Add(a, _consts[4]))
	if w != cJ {
		g = w
		f = c
		goto a
	}
	if c == 0 {
		g = w
		f = c
		goto a
	}
	if c&3 != 0 {
		g = w
		f = c
		goto a
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)))
	if cK&31 != 5 {
		g = w
		f = c
		goto a
	}
	if c == 0 {
		goto j
	}
	if c&3 != 0 {
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c+4)))
	H = cL
d:
	cP = base.B2i32(H != w)
	if H != w {
		g = cP
		f = c
		goto a
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	an = cQ & 4
	if an != 0 {
		g = an
		f = c
		goto a
	}
	U = an
	goto L
j:
	switch c {
	case 0:
		bb = 28505444
		goto aN
	default:
	case 2:
		goto aO
	case 6:
		goto aP
	}
	if c&1 != 0 {
		goto aQ
	}
	ba = 28506972
aR:
	bb = ba
aN:
	cO = *(*int32)(unsafe.Add(a, uint32(bb)))
	H = cO
	goto d
aP:
	cN = *(*int32)(unsafe.Add(a, _consts[69]))
	H = cN
	goto d
aO:
	cM = *(*int32)(unsafe.Add(a, _consts[70]))
	H = cM
	goto d
aQ:
	ba = 28505372
	goto aR
M:
	m.StepsLeft = b - 1
	cS = Fn9555(m, e, c)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		q = e
		r = U
		s = d
		t = c
		u = 2
		goto c
	}
	ao = cS
	goto N
P:
	cW = base.B2i32(h == 0)
	if h == 0 {
		g = cW
		f = h
		goto a
	}
	bd = h & 3
	if bd != 0 {
		g = bd
		f = h
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	cX = base.B2i32(be&31 != 4)
	if be&31 != 4 {
		g = cX
		f = h
		goto a
	}
	cY = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	ap = cY & 2
	if ap != 0 {
		g = ap
		f = h
		goto a
	}
	V = ap
	goto Q
R:
	aq = 0
	c0 = m.G1
	if c0 == 2 {
		goto aS
	}
	I = e
	X = h
	ar = aq
	as = aq
aT:
	c9 = m.G1
	if c9 == 2 {
		goto aU
	}
	Y = aq
aV:
	dg = m.G1
	bf = 0
	if base.B2i32(dg == bf)|base.B2i32(Y == bf) != 0 {
		goto aW
	}
	x = ar
aX:
	dj = m.G1
	if dj != 0 {
		goto aY
	}
	Z = base.B2i32(x == 2)
aZ:
	dk = m.G1
	if dk == 0 {
		goto a0
	}
	at = I
a1:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(Y == 1) != 0 {
		goto a2
	}
	au = at
a3:
	do = m.G1
	if do == 0 {
		goto a4
	}
	av = au
a5:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(Y == 2) != 0 {
		goto a6
	}
a7:
	dr = m.G1
	if dr == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dB = m.G1
	if dB == 1 {
		q = e
		r = V
		s = d
		t = h
		u = 3
		goto c
	}
	aB = aA
	goto S
aS:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 16
	c4 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(W)))
	c6 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	c8 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	I = c5
	X = c8
	ar = c6
	as = c7
	goto aT
f:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = az
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = ay
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 16
	aA = 0
	goto e
aU:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	Y = df
	goto aV
aW:
	m.StepsLeft = b - 1
	dh = Fn7345(m, I, X)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		aw = I
		ax = ar
		ay = as
		az = 0
		goto f
	}
	x = dh
	goto aX
aY:
	Z = as
	goto aZ
a0:
	if Z != 0 {
		av = I
		goto a5
	}
	bg = 0
	bh = base.B2i32(x&1 == bg)
	if bh != bg {
		at = bh
		goto a1
	}
	aA = x >> 1
	goto e
a2:
	m.StepsLeft = b - 1
	dm = Fn7346(m, x)
	a = m.M
	b = m.StepsLeft
	bi = 1
	dn = m.G1
	if dn == bi {
		aw = at
		ax = x
		ay = Z
		az = bi
		goto f
	}
	au = dm
	goto a3
a4:
	aA = au
	goto e
a6:
	m.StepsLeft = b - 1
	Fn4399(m, av, X, 25239754)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		aw = av
		ax = x
		ay = Z
		az = 2
		goto f
	}
	goto a7
a8:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	ab = g
	goto U
V:
	dF = m.G1
	if dF == 2 {
		goto a9
	}
	ad = e
	aC = 135
	aD = 1
	aE = ab
ba:
	dO = m.G1
	dP = m.G1
	if dP == 2 {
		goto bb
	}
	bj = 0
bc:
	if base.B2i32(dO == 0)|base.B2i32(bj == 0) != 0 {
		goto bd
	}
	bl = ad
be:
	dY = m.G1
	if dY == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d8 = m.G1
	if d8 == 1 {
		q = e
		r = ab
		s = d
		t = f
		u = 4
		goto c
	}
	af = bm
	goto W
a9:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 16
	dJ = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(ac)))
	dL = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = dK
	aC = dL
	aD = dM
	aE = dN
	goto ba
bg:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = 0
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aE
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	bm = 0
	goto k
bb:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	bj = dV
	goto bc
bd:
	bk = 1
	m.StepsLeft = b - 1
	dW = Fn10805(m, ad, aC, aD, aE, bk)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == bk {
		goto bg
	}
	bl = dW
	goto be
bf:
	bm = bl
	goto k
X:
	ea = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ag = ea
	goto Y
Z:
	m.StepsLeft = b - 1
	ec = Fn4132(m, af, e, ag)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		q = e
		r = af
		s = d
		t = ag
		u = 5
		goto c
	}
	bn = ec
	goto aa
ab:
	if A <= 0 {
		K = J
		B = A
		goto ah
	}
	k = 2
	n = J
	o = d
	p = A
	goto b
ad:
	bp = -1
	goto ae
af:
	bq = aF
	goto ag
ai:
	if B != 0 {
		k = e
		n = K
		o = d
		p = B
		goto b
	}
	if d == 0 {
		k = e
		n = K
		o = d
		p = B
		goto b
	}
	if d&3 != 0 {
		k = e
		n = K
		o = d
		p = B
		goto b
	}
	eh = *(*int32)(unsafe.Add(a, uint32(d)))
	if eh < 0 {
		goto bh
	}
	br = e
bi:
	bs = br
	goto aj
bh:
	br = 2
	goto bi
ak:
	m.G0 = y + 16
	m.StepsLeft = b
	return k
am:
	ek = *(*int32)(unsafe.Add(a, _consts[68]))
	ah = ek
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4979(m, ah, 25273348, 0)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		q = ah
		r = aG
		s = aH
		t = aI
		u = 6
		goto c
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	ep = *(*int32)(unsafe.Add(a, _consts[68]))
	aJ = ep
	goto at
au:
	m.StepsLeft = b - 1
	Fn4979(m, aJ, 25281669, 0)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		q = aJ
		r = bv
		s = bw
		t = bx
		u = 7
		goto c
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aY, aZ, a0, a1, a2, c, a3, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, p, d, e, t, q, aq, ar, as, at, L, bd, be, bf, bg, bh int32
	var bi, bj, A, bk, bl, au, av, N, h, j, bm, aw, ax, B, s, bn int32
	var C, u, bo, ay, bp, bq, az, br, v, aA, O, bs, bt, P, Q, bu int32
	var bv, aB, bw, D, bx, aC, aD, aE, aF, w, aG, by, R, E, bz, F int32
	var x, aH, y, k, z, S, f, bA, aI, T, bB, bC, bD, l, bE, bF int32
	var bG, bH, aJ, U, aK, bI, V, G, bJ, aL, aM, W, X, H, bK, Y int32
	var aN, aO, Z, I, aP, bL, aQ, aa, n, aR, bM, ab, J, aS, K, ac int32
	var o, bN, aT, ad, ae, bO, af, aU, aV, ag, ah, bP, aW, aX, bQ, i int32
	var bR, ai, aj, ak, al, am, an, ao, ap, bS, bT, bU, bV, bW, bX, g int32
	var bY, bZ, b0 int32
	r = 0
	aY = m.G1
	if aY == 2 {
		goto g
	}
	p = l0
	d = l1
	e = l2
	t = l3
	q = l4
	aq = r
	ar = r
	as = r
	at = r
	L = r
h:
	bd = m.G1
	if bd == 2 {
		goto i
	}
	A = r
j:
	bk = m.G1
	if bk == 0 {
		goto k
	}
	N = aq
	h = as
	j = at
l:
	bm = m.G1
	if bm == 0 {
		goto m
	}
	B = N
	s = ar
n:
	bn = m.G1
	if bn == 0 {
		goto o
	}
	C = B
	u = L
p:
	bo = m.G1
	ay = 0
	if base.B2i32(bo == ay)|base.B2i32(A == ay) != 0 {
		goto q
	}
	az = C
r:
	br = m.G1
	if br == 0 {
		goto s
	}
	P = az
	Q = u
t:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(A == 1) != 0 {
		goto u
	}
	D = s
v:
	bx = m.G1
	if bx == 0 {
		goto w
	}
	aD = e
x:
	aE = aD
	aF = P
	w = D
	aG = Q
y:
	by = m.G1
	if by == 0 {
		goto z
	}
	y = p
	k = d
	z = aE
	S = q
	f = aF
A:
	bA = m.G1
	if bA == 0 {
		goto B
	}
	T = y
C:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(A == 2) != 0 {
		goto D
	}
	l = w
E:
	bE = m.G1
	if bE == 0 {
		goto F
	}
	aJ = T
G:
	U = aJ
	aK = l
H:
	bI = m.G1
	if bI == 0 {
		goto I
	}
	V = U
	G = aK
c:
	bJ = m.G1
	if bJ == 0 {
		goto J
	}
	aL = V
	aM = k
	W = z
	X = f
	H = G
K:
	bK = m.G1
	if bK == 0 {
		goto L
	}
	aN = aM
M:
	aO = aN
	Z = W
	I = X
	aP = H
N:
	bL = m.G1
	if bL == 0 {
		goto O
	}
	aQ = aO
	aa = Z
	n = I
	aR = aP
P:
	bM = m.G1
	if bM == 0 {
		goto Q
	}
	K = aQ
	ac = aa
	o = n
d:
	bN = m.G1
	if bN == 0 {
		goto R
	}
	aV = ac
S:
	ag = aV
	ah = o
e:
	bP = m.G1
	if bP == 0 {
		goto T
	}
	aW = ag
	aX = ah
U:
	bQ = m.G1
	if bQ == 0 {
		goto V
	}
W:
	i = aW
a:
	bR = m.G1
	if bR == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 40
	a2 = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = a3
	d = bc
	e = a4
	t = a5
	q = a6
	aq = a7
	ar = a8
	as = a9
	at = ba
	L = bb
	goto h
b:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = ap
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = ao
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 40
	m.StepsLeft = b
	return 0
i:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	A = bj
	goto j
k:
	bl = m.G0
	au = bl - 16
	m.G0 = au
	av = e - d
	N = base.B2i32(0 < av)
	h = au
	j = av
	goto l
m:
	if N != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(p+68)))
		ax = 0
		*(*int32)(unsafe.Add(a, uint32(h)+4)) = ax
		B = base.B2i32(aw == ax)
		s = aw
		goto n
	}
	i = -214
	goto a
o:
	if B != 0 {
		P = B
		Q = L
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d
	C = h + 8
	u = h + 4
	goto p
q:
	m.StepsLeft = b - 1
	bp = Fn9322(m, s, C, u)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		ai = p
		aj = d
		ak = e
		al = q
		am = C
		an = s
		ao = u
		ap = 0
		goto b
	}
	az = bp
	goto r
s:
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if v == 0 {
		aE = e
		aF = v
		w = s
		aG = u
		goto y
	}
	aA = v + 8
	O = *(*int32)(unsafe.Add(a, uint32(aA)))
	if O <= 0 {
		aL = aA
		aM = d
		W = e
		X = v
		H = O
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q+12)))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(bs+9))))
	if bt&1 != 0 {
		aQ = d
		aa = e
		n = v
		aR = O
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q+44))) = e
	*(*int32)(unsafe.Add(a, uint32(q+40))) = d
	i = -219
	goto a
u:
	m.StepsLeft = b - 1
	bv = Fn9308(m, 27859992, 5)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bw = m.G1
	if bw == aB {
		ai = p
		aj = d
		ak = e
		al = q
		am = P
		an = s
		ao = Q
		ap = aB
		goto b
	}
	D = bv
	goto v
w:
	if D != 0 {
		aC = p + 68
		*(*int32)(unsafe.Add(a, uint32(aC))) = D
		aD = aC
		goto x
	}
	i = -5
	goto a
z:
	R = -5
	m.StepsLeft = b - 1
	E = Fn12628(m, 24)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		i = R
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p+60)))
	F = *(*int32)(unsafe.Add(a, uint32(bz+12)))
	m.StepsLeft = b - 1
	x = Fn12628(m, j+F)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		aW = R
		aX = E
		goto U
	}
	if j != 0 {
		goto Y
	}
Z:
	if F <= 0 {
		goto f
	}
	if F == 0 {
		goto f
	}
	base.MemoryFill(m, x+j, int32(0), F)
f:
	*(*int32)(unsafe.Add(a, uint32(E))) = x
	m.StepsLeft = b - 1
	aH = Fn12628(m, 8)
	a = m.M
	b = m.StepsLeft
	y = x
	k = aH
	z = R
	S = base.B2i32(aH == 0)
	f = E
	goto A
Y:
	base.MemoryCopy(m, x, d, j)
	goto Z
B:
	if S != 0 {
		U = y
		aK = w
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	aI = y + j
	*(*int32)(unsafe.Add(a, uint32(k+4))) = aI
	T = aI
	goto C
D:
	m.StepsLeft = b - 1
	bC = Fn9325(m, w, k, f)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		ai = T
		aj = k
		ak = z
		al = S
		am = f
		an = w
		ao = aG
		ap = 2
		goto b
	}
	l = bC
	goto E
F:
	bF = base.B2i32(l == 0)
	if l == 0 {
		V = bF
		G = l
		goto c
	}
	m.StepsLeft = b - 1
	Fn12631(m, k)
	a = m.M
	b = m.StepsLeft
	bG = base.B2i32(0 <= l)
	if 0 <= l {
		V = bG
		G = l
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = bH
	goto G
I:
	m.StepsLeft = b - 1
	Fn12631(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn12631(m, f)
	a = m.M
	b = m.StepsLeft
	i = z
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+4))) = j
	*(*int64)(unsafe.Add(a, uint32(f+8))) = 1
	aO = k
	Z = z
	I = f
	aP = G
	goto N
L:
	Y = H + 1
	*(*int32)(unsafe.Add(a, uint32(aL))) = Y
	if H != 0 {
		K = Y
		ac = W
		o = X
		goto d
	}
	aN = Y
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(I+16))) = t
	ag = Z
	ah = I
	goto e
Q:
	ab = aR + 1
	*(*int32)(unsafe.Add(a, uint32(n+8))) = ab
	if ab != 2 {
		K = ab
		ac = aa
		o = n
		goto d
	}
	m.StepsLeft = b - 1
	J = Fn12628(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n+20))) = J
	if J != 0 {
		*(*int32)(unsafe.Add(a, uint32(n+12))) = 8
		aS = *(*int32)(unsafe.Add(a, uint32(n+16)))
		*(*int32)(unsafe.Add(a, uint32(J+4))) = t
		*(*int32)(unsafe.Add(a, uint32(J))) = aS
		ag = aS
		ah = n
		goto e
	}
	i = -5
	goto a
R:
	aT = *(*int32)(unsafe.Add(a, uint32(o+20)))
	ad = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if ad < K {
		goto aa
	}
	af = aT
	aU = K
ab:
	*(*int32)(unsafe.Add(a, uint32(aU<<2+af-4))) = t
	aV = af
	goto S
aa:
	m.StepsLeft = b - 1
	ae = Fn12633(m, aT, ad<<3)
	a = m.M
	b = m.StepsLeft
	if ae != 0 {
		*(*int32)(unsafe.Add(a, uint32(o+12))) = ad << 1
		*(*int32)(unsafe.Add(a, uint32(o+20))) = ae
		bO = *(*int32)(unsafe.Add(a, uint32(o+8)))
		af = ae
		aU = bO
		goto ab
	}
	i = -5
	goto a
T:
	i = 0
	goto a
V:
	m.StepsLeft = b - 1
	Fn12631(m, aX)
	a = m.M
	b = m.StepsLeft
	goto W
X:
	m.G0 = h + 16
	m.StepsLeft = b
	return i
}
func Fn9302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var am, dd, de, df, dg, dh, t, di, dj, dk, dl, dm, dn, do, dp, c int32
	var aU, an, H, f, bO, ao, bP, dq, dr, ds, dt, du, dv, dw, h, dx int32
	var dy, bQ, ap, aq, r, dz, aV, dA, dB, d, I, u, dC, dD, bR, aW int32
	var dE, dF, dG, dH, dI, aX, dJ, dK, dL, ar, as, R, dM, dN, dO, dP int32
	var dQ, dR, dS, v, dT, bS, aY, dU, dV, at, dW, dX, bT, dY, g, dZ int32
	var d0, S, d1, bU, d2, d3, d4, bV, J, d5, d6, aZ, d7, bW, bX, au int32
	var d8, d9, ea, av, eb, T, a0, ec, ed, ee, U, ef, eg, a1, eh, ei int32
	var ej, a2, ek, bY, bZ, b0, el, em, en, b1, aw, eo, y, z, A, B int32
	var ep, eq, er, es, et, eu, a3, ev, ew, ex, b2, ey, a4, ez, e, eA int32
	var ax, eB, eC, b3, b4, b5, a5, V, eD, a6, eE, eF, b6, ay, eG, a7 int32
	var b7, eH, eI, a8, b8, eJ, eK, a9, b9, eL, eM, ca, az, eN, ba, W int32
	var cb, bb, C, K, eO, eP, cc, eQ, L, eR, cd, eS, eT, eU, bc, eV int32
	var D, N, E, eW, bd, eX, eY, eZ, e0, e1, be, e2, e3, e4, s, ce int32
	var bf, e5, e6, e7, e8, e9, fa, fb, bg, fc, fd, cf, cg, fe, bh, bi int32
	var ff, ch, bj, fg, fh, F, fi, bk, fj, fk, fl, fm, ci, fn, cj, ck int32
	var fo, cl, cm, cn, fp, fq, fr, fs, ft, fu, bl, fv, fw, fx, bm, fy int32
	var O, fz, co, bn, fA, fB, fC, cp, bo, aA, bp, fD, X, i, Y, fE int32
	var bq, fF, fG, fH, fI, fJ, aB, fK, fL, fM, fN, Z, aC, br, aD, fO int32
	var fP, fQ, fR, fS, fT, fU, aE, fV, cq, fW, fX, aF, fY, fZ, cr, f0 int32
	var bs, f1, f2, f3, cs, f4, bt, bu, bv, f5, f6, f7, f8, f9, ga, aG int32
	var gb, gc, gd, ct, ge, q, gf, w, gg, gh, gi, gj, gk, gl, gm, gn int32
	var gp, cu, gq, gr, aa, ab, gs, gt, gu, gv, gw, gx, gy, bw, gz, cv int32
	var gA, cw, cx, gB, gC, bx, gD, aH, gE, gF, by, gG, gH, cy, gI, cz int32
	var gJ, cA, cB, cC, gK, gL, gM, gN, gO, gP, cD, gQ, gR, gS, bz, gT int32
	var bA, gU, P, gV, cE, gW, gX, gY, gZ, g0, cF, g1, g2, aI, cG, g3 int32
	var bB, g4, g5, g6, g7, g8, g9, ha, hb, cH, hc, hd, bC, he, cI, hf int32
	var hg, bD, hh, hi, hj, hk, hl, hm, cJ, hn, ho, hp, cK, hq, ac, hr int32
	var cL, hs, ht, hu, hv, hw, cM, hx, hy, aJ, cN, hz, bE, hA, hB, hC int32
	var hD, hE, hF, hG, hH, cO, hI, hJ, bF, hK, cP, hL, hM, bG, hN, hO int32
	var hP, hQ, hR, hS, cQ, hT, hU, hV, cR, hW, aK, hX, hY, hZ, aL, h0 int32
	var cS, bH, bI, h1, aM, h2, aN, h3, h4, h5, h6, h7, bJ, h8, h9, ia int32
	var ad, cT, cU, ib, ic, id, ie, ig, ih, ii, ae, ij, ik, cV, cW, G int32
	var cX, af, il, im, in, cY, io, ip, bK, iq, aO, ir, ag, is, it, cZ int32
	var iu, aP, iv, c0, iw, aQ, ix, iy, iz, c1, iA, bL, iB, iC, iD, aR int32
	var aS, aT, iE, iF, iG, iH, iI, iJ, bM, iK, iL, iM, iN, iO, ah, c2 int32
	var iP, iQ, c3, iR, c4, c5, c6, c7, ai, aj, ak, Q, al, iS, c8, c9 int32
	var da, db, dc, iT, iU, bN, iV, iW, iX, j, k, l, n, o, p, iY int32
	var iZ, i0, i1, i2, i3, x, i4, i5, i6 int32
	am = 0
	dd = m.G1
	if dd == 2 {
		goto C
	}
	c = l0
	aU = l1
	an = l2
	H = l3
	f = l4
	bO = am
	ao = am
	bP = am
D:
	dq = m.G1
	if dq == 2 {
		goto E
	}
	h = am
F:
	dx = m.G1
	if dx == 0 {
		goto G
	}
	ap = aU
	aq = bO
	r = bP
H:
	dz = m.G1
	if dz == 0 {
		goto I
	}
	d = ap
	I = aq
	u = ao
J:
	dC = m.G1
	if dC == 0 {
		goto K
	}
L:
	dD = m.G1
	bR = 0
	if base.B2i32(dD == bR)|base.B2i32(h == bR) != 0 {
		goto M
	}
	a4 = I
N:
	ez = m.G1
	if ez == 0 {
		bo = f
		aA = a4
		bp = u
		goto n
	}
	e = a4
O:
	eA = m.G1
	if eA != 0 {
		goto P
	}
	ax = base.B2i32(e&255 == 14)
Q:
	eB = m.G1
	if eB == 0 {
		goto R
	}
	bb = f
	C = e
	K = ax
S:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(h == 1) != 0 {
		goto T
	}
	L = bb
U:
	eR = m.G1
	if L != 0 {
		goto V
	}
	cd = 1
W:
	if cd == 0 {
		X = L
		i = C
		Y = K
		goto e
	}
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(h == 2) != 0 {
		goto X
	}
	bc = C
Y:
	eV = m.G1
	if eV == 0 {
		bo = L
		aA = bc
		bp = K
		goto n
	}
	D = L
	N = bc
	E = K
f:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(h == 3) != 0 {
		goto Z
	}
	O = N
aa:
	fz = m.G1
	if fz == 0 {
		goto ab
	}
	bn = D
ac:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(h == 4) != 0 {
		goto ad
	}
	cp = O
ae:
	bo = bn
	aA = cp
	bp = E
n:
	fD = m.G1
	if fD == 0 {
		goto af
	}
ag:
	X = bo
	i = aA
	Y = bp
e:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(h == 5) != 0 {
		goto ah
	}
	q = X
ai:
	gf = m.G1
	if gf != 0 {
		goto aj
	}
	w = base.B2i32(q == 0)
ak:
	gg = m.G1
	if gg == 0 {
		goto al
	}
am:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(h == 6) != 0 {
		goto an
	}
	bA = d
ao:
	gU = m.G1
	if gU == 0 {
		cS = bA
		bH = q
		bI = i
		goto ap
	}
	P = bA
g:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(h == 7) != 0 {
		goto aq
	}
	ac = P
ar:
	hr = m.G1
	if base.B2i32(hr == 0)|base.B2i32(h == 8) != 0 {
		goto as
	}
	aK = q
at:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(h == 9) != 0 {
		goto au
	}
	aL = i
av:
	h0 = m.G1
	if h0 == 0 {
		goto aw
	}
ax:
	cS = ac
	bH = aK
	bI = aL
ap:
	h1 = m.G1
	if h1 != 0 {
		goto ay
	}
	aM = r + 12
az:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(h == 10) != 0 {
		goto aA
	}
aB:
	iO = m.G1
	if iO == 0 {
		goto aC
	}
	c5 = c
	c6 = aM
	c7 = bI
aD:
	ai = c5
	aj = c6
	ak = bH
	Q = c7
	al = w
c:
	iS = m.G1
	if iS == 0 {
		goto aE
	}
	c8 = ai
	c9 = aj
	da = ak
	db = Q
	dc = al
aF:
	iT = m.G1
	if iT == 0 {
		goto aG
	}
	bN = c8
aH:
	iV = m.G1
	if base.B2i32(iV == 0)|base.B2i32(h == 11) != 0 {
		goto aI
	}
aJ:
	iX = m.G1
	if iX == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 32
	dh = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dh)))
	di = *(*int32)(unsafe.Add(a, uint32(t)))
	dj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dk = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dl = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(t)+20))
	dn = *(*int32)(unsafe.Add(a, uint32(t)+24))
	do = *(*int32)(unsafe.Add(a, uint32(t)+28))
	dp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = di
	aU = dp
	an = dj
	H = dk
	f = dl
	bO = dm
	ao = dn
	bP = do
	goto D
a:
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = p
	i0 = m.G2
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = i2 + 4
	i3 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(i3)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = r
	i4 = m.G2
	i5 = m.G2
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)))
	*(*int32)(unsafe.Add(a, uint32(i4))) = i6 + 32
	m.StepsLeft = b
	return 0
E:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	h = dw
	goto F
G:
	dy = m.G0
	bQ = dy - 16
	m.G0 = bQ
	ap = base.B2i32(aU != 4)
	aq = 0
	r = bQ
	goto H
I:
	if ap != 0 {
		ai = c
		aj = ap
		ak = f
		Q = aq
		al = ao
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dA = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	if dA != 0 {
		c8 = c
		c9 = aV
		da = f
		db = aq
		dc = ao
		goto aF
	}
	dB = *(*int32)(unsafe.Add(a, uint32(an)))
	d = aV
	I = dB
	u = base.B2i32(f != 43)
	goto J
K:
	if u != 0 {
		e = I
		goto O
	}
	switch I {
	case 0:
		goto aL
	default:
	case 2:
		goto aM
	case 6:
		goto aN
	}
	goto L
aL:
	*(*int32)(unsafe.Add(a, uint32(H))) = 5
	ai = c
	aj = d
	ak = f
	Q = 25262487
	al = u
	goto c
aN:
	*(*int32)(unsafe.Add(a, uint32(H))) = 4
	ai = c
	aj = d
	ak = f
	Q = 25256295
	al = u
	goto c
aM:
	*(*int32)(unsafe.Add(a, uint32(H))) = 3
	ai = c
	aj = d
	ak = f
	Q = 25239774
	al = u
	goto c
M:
	aW = 0
	dE = m.G1
	if dE == 2 {
		goto aO
	}
	ar = I
	as = aW
	R = aW
aP:
	dM = m.G1
	if dM == 2 {
		goto aQ
	}
	v = aW
aR:
	dT = m.G1
	bS = 0
	if base.B2i32(dT == bS)|base.B2i32(v == bS) != 0 {
		goto aS
	}
	at = ar
aT:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(v == 1) != 0 {
		goto aU
	}
	g = at
aV:
	dZ = m.G1
	if dZ == 0 {
		goto aW
	}
	S = as
aX:
	d1 = m.G1
	if S != 0 {
		goto aY
	}
	bU = 1
aZ:
	if bU != 0 {
		goto a0
	}
	J = S
a1:
	d5 = m.G1
	if d5 == 0 {
		goto a2
	}
	aZ = R
a3:
	d7 = m.G1
	if d7|aZ == 0 {
		goto a4
	}
	au = aZ
a5:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(v == 3) != 0 {
		goto a6
	}
	av = J
a7:
	eb = m.G1
	if eb == 0 {
		goto a8
	}
	T = av
	a0 = au
a9:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(v == 4) != 0 {
		goto ba
	}
	U = a0
bb:
	ef = m.G1
	if ef == 0 {
		goto bc
	}
	a1 = T
bd:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(v == 5) != 0 {
		goto be
	}
	a2 = a1
bf:
	ek = m.G1
	if a2 != 0 {
		goto bg
	}
	bY = 1
bh:
	if bY == 0 {
		aw = g
		goto h
	}
	bZ = a2
	b0 = U
bi:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(v == 6) != 0 {
		goto bj
	}
	b1 = g
bk:
	aw = b1
h:
	eo = m.G1
	if eo == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ey = m.G1
	if ey == 1 {
		j = c
		k = d
		l = f
		n = I
		o = u
		p = 0
		goto a
	}
	a4 = b2
	goto N
aO:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 12
	dI = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	dK = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	dL = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	ar = dJ
	as = dL
	R = dK
	goto aP
b:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = B
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = y
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = A
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	b2 = 0
	goto o
aQ:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	v = dS
	goto aR
aS:
	aY = 0
	m.StepsLeft = b - 1
	dU = Fn10891(m, ar, 2865, aY, aY)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		y = ar
		z = as
		A = R
		B = aY
		goto b
	}
	at = dU
	goto aT
aU:
	m.StepsLeft = b - 1
	dX = Fn9484(m, at)
	a = m.M
	b = m.StepsLeft
	bT = 1
	dY = m.G1
	if dY == bT {
		y = at
		z = as
		A = R
		B = bT
		goto b
	}
	g = dX
	goto aV
aW:
	m.StepsLeft = b - 1
	d0 = Fn4566(m)
	a = m.M
	b = m.StepsLeft
	S = d0
	goto aX
aY:
	bU = d1
	goto aZ
a0:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(v == 2) != 0 {
		goto bm
	}
	bV = S
bn:
	J = bV
	goto a1
bm:
	m.StepsLeft = b - 1
	d3 = Fn4562(m)
	a = m.M
	b = m.StepsLeft
	d4 = m.G1
	if d4 == 1 {
		y = g
		z = S
		A = R
		B = 2
		goto b
	}
	bV = d3
	goto bn
a2:
	d6 = *(*int32)(unsafe.Add(a, uint32(J+12)))
	aZ = base.B2i32(d6 != 1)
	goto a3
a4:
	m.StepsLeft = b - 1
	bW = Fn4501(m, J)
	a = m.M
	b = m.StepsLeft
	bX = base.B2i32(bW == 0)
	if bW == 0 {
		T = J
		a0 = bX
		goto a9
	}
	au = bX
	goto a5
a6:
	m.StepsLeft = b - 1
	d9 = Fn9433(m, g)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		y = g
		z = J
		A = au
		B = 3
		goto b
	}
	av = d9
	goto a7
a8:
	if av == 0 {
		bZ = av
		b0 = au
		goto bi
	}
	aw = g
	goto h
ba:
	m.StepsLeft = b - 1
	ed = Fn4506(m, g)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		y = g
		z = T
		A = a0
		B = 4
		goto b
	}
	U = ed
	goto bb
bc:
	eg = base.B2i32(T == U)
	if T == U {
		aw = g
		goto h
	}
	a1 = eg
	goto bd
be:
	m.StepsLeft = b - 1
	ei = Fn9433(m, g)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		y = g
		z = a1
		A = U
		B = 5
		goto b
	}
	a2 = ei
	goto bf
bg:
	bY = ek
	goto bh
bj:
	m.StepsLeft = b - 1
	em = Fn9578(m, g)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		y = g
		z = bZ
		A = b0
		B = 6
		goto b
	}
	b1 = em
	goto bk
bl:
	b2 = aw
	goto o
P:
	ax = u
	goto Q
R:
	if ax == 0 {
		goto bo
	}
	a5 = ax
bp:
	V = 0
	eD = m.G0
	a6 = eD - 16
	if e == V {
		goto i
	}
	if e&3 != 0 {
		goto i
	}
	eE = *(*int32)(unsafe.Add(a, uint32(e)))
	if eE&31 != 20 {
		goto i
	}
	eF = *(*int32)(unsafe.Add(a, uint32(e+16)))
	W = eF
p:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = W
	cb = base.B2i32(f != 32)
	if f != 32 {
		X = cb
		i = W
		Y = a5
		goto e
	}
	bb = cb
	C = W
	K = a5
	goto S
bo:
	eC = base.B2i32(e == 0)
	if e == 0 {
		D = f
		N = e
		E = eC
		goto f
	}
	b3 = e & 3
	if b3 != 0 {
		D = f
		N = e
		E = b3
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	b5 = base.B2i32(b4&31 != 20)
	if b4&31 != 20 {
		D = f
		N = e
		E = b5
		goto f
	}
	a5 = b5
	goto bp
i:
	if 44799 < uint32(e) {
		goto bq
	}
	b6 = 8
br:
	ay = int32(uint32(e) >> (uint(b6) % 32))
	if ay == 0 {
		ba = V
		goto q
	}
	eG = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(eG) <= uint32(ay) {
		ba = V
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = a7
	b7 = a7 + 20
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(a7+16))))
	if eH&1 == 0 {
		goto bs
	}
	a8 = b7
bt:
	b8 = int32(uint32(ay) >> 9)
	eJ = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(eJ) <= uint32(b8) {
		az = V
		goto r
	}
	eK = *(*int32)(unsafe.Add(a, uint32(a8+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(eK+b8<<2)))
	if a9 == 0 {
		az = V
		goto r
	}
	b9 = a9 + 20
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(a9+16))))
	if eL&1 == 0 {
		goto bu
	}
	ca = b9
bv:
	az = ca + ay&511<<3 + 8
r:
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a6 + 12
	if az == 0 {
		goto bw
	}
	eN = *(*int32)(unsafe.Add(a, uint32(az+4)))
	ba = eN
q:
	W = ba
	goto p
bq:
	b6 = 12
	goto br
bs:
	eI = *(*int32)(unsafe.Add(a, uint32(b7)))
	a8 = eI
	goto bt
bu:
	eM = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = eM
	goto bv
bw:
	W = 0
	goto p
T:
	m.StepsLeft = b - 1
	eP = Fn9593(m, C)
	a = m.M
	b = m.StepsLeft
	cc = 1
	eQ = m.G1
	if eQ == cc {
		j = c
		k = d
		l = bb
		n = C
		o = K
		p = cc
		goto a
	}
	L = eP
	goto U
V:
	cd = eR
	goto W
X:
	m.StepsLeft = b - 1
	eT = Fn9578(m, C)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		j = c
		k = d
		l = L
		n = C
		o = K
		p = 2
		goto a
	}
	bc = eT
	goto Y
Z:
	bd = 0
	eX = m.G1
	if eX == 2 {
		goto bx
	}
	s = N
	ce = bd
	bf = bd
by:
	e5 = m.G1
	if e5 == 2 {
		goto bz
	}
	bg = bd
bA:
	fc = m.G1
	if fc == 0 {
		goto bB
	}
	bi = ce
bC:
	ff = m.G1
	ch = 0
	if base.B2i32(ff == ch)|base.B2i32(bg == ch) != 0 {
		goto bD
	}
	F = bi
bE:
	fi = m.G1
	if fi != 0 {
		goto bF
	}
	bk = base.B2i32(F == 0)
bG:
	fj = m.G1
	if fj == 0 {
		goto bH
	}
bI:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(bg == 1) != 0 {
		goto bJ
	}
	cj = F
bK:
	ck = cj
bL:
	fo = m.G1
	if fo == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fy = m.G1
	if fy == 1 {
		j = c
		k = d
		l = D
		n = N
		o = E
		p = 3
		goto a
	}
	O = bm
	goto aa
bx:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 12
	e1 = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(be)))
	e3 = *(*int32)(unsafe.Add(a, uint32(be)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(be)+4))
	s = e2
	ce = e4
	bf = e3
	goto by
s:
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = cn
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 4
	fu = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = s
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = cl
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = cm
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 12
	bm = 0
	goto j
bz:
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 - 4
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	bg = fb
	goto bA
bB:
	fd = base.B2i32(s == 0)
	if s == 0 {
		bh = fd
		goto k
	}
	cf = s & 3
	if cf != 0 {
		bh = cf
		goto k
	}
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	fe = base.B2i32(cg&31 != 5)
	if cg&31 != 5 {
		bh = fe
		goto k
	}
	bm = s
	goto j
k:
	bi = bh
	goto bC
bD:
	bj = 0
	m.StepsLeft = b - 1
	fg = Fn10772(m, s, 3473, bj, bj)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		cl = bi
		cm = bf
		cn = bj
		goto s
	}
	F = fg
	goto bE
bF:
	bk = bf
	goto bG
bH:
	if bk != 0 {
		goto t
	}
	if F&3 != 0 {
		goto t
	}
	fk = *(*int32)(unsafe.Add(a, uint32(F)))
	if fk&31 == 5 {
		ck = F
		goto bL
	}
t:
	goto bI
bJ:
	m.StepsLeft = b - 1
	fm = Fn7534(m, s)
	a = m.M
	b = m.StepsLeft
	ci = 1
	fn = m.G1
	if fn == ci {
		cl = F
		cm = bk
		cn = ci
		goto s
	}
	cj = fm
	goto bK
bM:
	bm = ck
	goto j
ab:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
	co = base.B2i32(D != 32)
	if D != 32 {
		X = co
		i = O
		Y = E
		goto e
	}
	bn = co
	goto ac
ad:
	m.StepsLeft = b - 1
	fB = Fn9594(m, O)
	a = m.M
	b = m.StepsLeft
	fC = m.G1
	if fC == 1 {
		j = c
		k = d
		l = bn
		n = O
		o = E
		p = 4
		goto a
	}
	cp = fB
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aA
	goto ag
ah:
	bq = 0
	fF = m.G1
	if fF == 2 {
		goto bN
	}
	Z = d
	aC = i
	br = bq
	aD = bq
bO:
	fO = m.G1
	if fO == 2 {
		goto bP
	}
	aE = bq
bQ:
	fV = m.G1
	cq = 0
	if base.B2i32(fV == cq)|base.B2i32(aE == cq) != 0 {
		goto bR
	}
	aF = br
bS:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(aE == 1) != 0 {
		goto bT
	}
	bs = aD
bU:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(aE == 2) != 0 {
		goto bV
	}
	cs = Z
bW:
	f4 = m.G1
	if f4 == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ge = m.G1
	if ge == 1 {
		j = c
		k = d
		l = X
		n = i
		o = Y
		p = 5
		goto a
	}
	q = ct
	goto ai
bN:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 16
	fJ = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(aB)))
	fL = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	Z = fK
	aC = fN
	br = fL
	aD = fM
	goto bO
l:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = bv
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = Z
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = bu
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 16
	ct = 0
	goto u
bP:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	aE = fU
	goto bQ
bR:
	m.StepsLeft = b - 1
	fW = Fn4504(m, Z)
	a = m.M
	b = m.StepsLeft
	fX = m.G1
	if fX == 1 {
		bt = br
		bu = aD
		bv = 0
		goto l
	}
	aF = fW
	goto bS
bT:
	m.StepsLeft = b - 1
	fZ = Fn4504(m, aC)
	a = m.M
	b = m.StepsLeft
	cr = 1
	f0 = m.G1
	if f0 == cr {
		bt = aF
		bu = aD
		bv = cr
		goto l
	}
	bs = fZ
	goto bU
bV:
	m.StepsLeft = b - 1
	f2 = Fn4540(m, Z, aC, aF, bs)
	a = m.M
	b = m.StepsLeft
	f3 = m.G1
	if f3 == 1 {
		bt = aF
		bu = bs
		bv = 2
		goto l
	}
	cs = f2
	goto bW
bX:
	ct = cs
	goto u
aj:
	w = Y
	goto ak
al:
	if w != 0 {
		P = d
		goto g
	}
	gh = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if gh != 1 {
		P = d
		goto g
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(q+71))))
	if gi&1 != 0 {
		P = d
		goto g
	}
	goto am
an:
	gk = m.G1
	if gk == 2 {
		goto bY
	}
	aa = d
	ab = q
bZ:
	gs = m.G1
	if gs == 2 {
		goto b0
	}
	bw = 0
b1:
	gz = m.G1
	if ab != 0 {
		goto b2
	}
	cv = 1
b3:
	if cv != 0 {
		goto b4
	}
	aH = aa
b5:
	gE = m.G1
	if gE == 0 {
		goto b6
	}
	by = ab
b7:
	gG = m.G1
	if base.B2i32(gG == 0)|base.B2i32(bw == 1) != 0 {
		goto b8
	}
	cz = aH
b9:
	gJ = m.G1
	if gJ == 0 {
		goto ca
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gT = m.G1
	if gT == 1 {
		j = c
		k = d
		l = q
		n = i
		o = w
		p = 6
		goto a
	}
	bA = bz
	goto ao
bY:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 8
	gp = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(gp)))
	gq = *(*int32)(unsafe.Add(a, uint32(cu)))
	gr = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	aa = gq
	ab = gr
	goto bZ
v:
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = cC
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 4
	gP = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cA
	*(*int32)(unsafe.Add(a, uint32(cD)+4)) = cB
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS + 8
	bz = 0
	goto m
b0:
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv - 4
	gw = m.G2
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	bw = gy
	goto b1
b2:
	cv = gz
	goto b3
b4:
	gA = m.G1
	cw = 0
	if base.B2i32(gA == cw)|base.B2i32(bw == cw) != 0 {
		goto cb
	}
	bx = aa
cc:
	gD = m.G1
	if gD == 0 {
		goto cd
	}
	aH = bx
	goto b5
cb:
	cx = 0
	m.StepsLeft = b - 1
	gB = Fn4536(m, aa, cx)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		cA = aa
		cB = ab
		cC = cx
		goto v
	}
	bx = gB
	goto cc
cd:
	bz = bx
	goto m
b6:
	gF = *(*int32)(unsafe.Add(a, uint32(ab+68)))
	by = gF & 16777215
	goto b7
b8:
	m.StepsLeft = b - 1
	gH = Fn4536(m, aH, by)
	a = m.M
	b = m.StepsLeft
	cy = 1
	gI = m.G1
	if gI == cy {
		cA = aH
		cB = by
		cC = cy
		goto v
	}
	cz = gH
	goto b9
ca:
	bz = cz
	goto m
aq:
	cE = 0
	gW = m.G1
	if gW == 2 {
		goto ce
	}
	aI = P
	cG = cE
cf:
	g3 = m.G1
	if g3 != 0 {
		goto cg
	}
	bB = 0
ch:
	g4 = m.G1
	g5 = m.G1
	if g5 == 2 {
		goto ci
	}
	cH = cE
cj:
	if base.B2i32(g4 == 0)|base.B2i32(cH == 0) != 0 {
		goto ck
	}
	bC = aI
cl:
	he = m.G1
	if he == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	hq = m.G1
	if hq == 1 {
		j = c
		k = P
		l = q
		n = i
		o = w
		p = 7
		goto a
	}
	ac = cK
	goto ar
cn:
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = 0
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 4
	hm = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aI
	*(*int32)(unsafe.Add(a, uint32(cJ)+4)) = bB
	hn = m.G2
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hn))) = hp + 8
	cK = 0
	goto w
ce:
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ - 8
	g0 = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(g0)))
	g1 = *(*int32)(unsafe.Add(a, uint32(cF)))
	g2 = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	aI = g1
	cG = g2
	goto cf
cg:
	bB = cG
	goto ch
ci:
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 - 4
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	cH = hb
	goto cj
ck:
	m.StepsLeft = b - 1
	hc = Fn4504(m, aI)
	a = m.M
	b = m.StepsLeft
	hd = m.G1
	if hd == 1 {
		goto cn
	}
	bC = hc
	goto cl
cm:
	if bC < 0 {
		bD = bB
		goto x
	}
	cI = bC & 16777215
	hf = *(*int32)(unsafe.Add(a, _consts[45]))
	if hf <= cI {
		bD = 0
		goto x
	}
	hg = *(*int32)(unsafe.Add(a, uint32(cI<<4)+uint32(_consts[46])))
	bD = hg
x:
	cK = bD
	goto w
as:
	cL = 0
	hs = m.G1
	if hs == 2 {
		goto co
	}
	aJ = i
	cN = cL
cp:
	hz = m.G1
	if hz != 0 {
		goto cq
	}
	bE = 0
cr:
	hA = m.G1
	hB = m.G1
	if hB == 2 {
		goto cs
	}
	cO = cL
ct:
	if base.B2i32(hA == 0)|base.B2i32(cO == 0) != 0 {
		goto cu
	}
	bF = aJ
cv:
	hK = m.G1
	if hK == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	hW = m.G1
	if hW == 1 {
		j = c
		k = ac
		l = q
		n = i
		o = w
		p = 8
		goto a
	}
	aK = cR
	goto at
cx:
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hO))) = 0
	hP = m.G2
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hR + 4
	hS = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aJ
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = bE
	hT = m.G2
	hU = m.G2
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hV + 8
	cR = 0
	goto y
co:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 8
	hw = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(hw)))
	hx = *(*int32)(unsafe.Add(a, uint32(cM)))
	hy = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	aJ = hx
	cN = hy
	goto cp
cq:
	bE = cN
	goto cr
cs:
	hC = m.G2
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hC))) = hE - 4
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	cO = hH
	goto ct
cu:
	m.StepsLeft = b - 1
	hI = Fn4504(m, aJ)
	a = m.M
	b = m.StepsLeft
	hJ = m.G1
	if hJ == 1 {
		goto cx
	}
	bF = hI
	goto cv
cw:
	if bF < 0 {
		bG = bE
		goto z
	}
	cP = bF & 16777215
	hL = *(*int32)(unsafe.Add(a, _consts[45]))
	if hL <= cP {
		bG = 0
		goto z
	}
	hM = *(*int32)(unsafe.Add(a, uint32(cP<<4)+uint32(_consts[46])))
	bG = hM
z:
	cR = bG
	goto y
au:
	m.StepsLeft = b - 1
	hY = Fn9448(m, i, aK, ac, 34, 2)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		j = c
		k = ac
		l = aK
		n = i
		o = w
		p = 9
		goto a
	}
	aL = hY
	goto av
aw:
	*(*int32)(unsafe.Add(a, uint32(an))) = aL
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = aL
	goto ax
ay:
	aM = cS
	goto az
aA:
	aN = 0
	h3 = m.G1
	if h3 == 2 {
		goto cy
	}
	ad = aM
	cT = aN
	cU = aN
cz:
	ib = m.G1
	if ib == 2 {
		goto cA
	}
	ae = aN
cB:
	ij = m.G1
	if ij == 0 {
		goto cC
	}
	G = cT
	cX = aN
	af = cU
cD:
	il = m.G1
	if il == 0 {
		goto cE
	}
cF:
	in = m.G1
	cY = 0
	if base.B2i32(in == cY)|base.B2i32(ae == cY) != 0 {
		goto cG
	}
	bK = G
cH:
	iq = m.G1
	if iq == 0 {
		goto cI
	}
cJ:
	aO = bK
cK:
	ir = m.G1
	if ir != 0 {
		goto cL
	}
	ag = af + 12
cM:
	is = m.G1
	if base.B2i32(is == 0)|base.B2i32(ae == 1) != 0 {
		goto cN
	}
	aP = aO
cO:
	iv = m.G1
	if iv == 0 {
		goto cP
	}
	aQ = aP
cQ:
	ix = m.G1
	if base.B2i32(ix == 0)|base.B2i32(ae == 2) != 0 {
		goto cR
	}
cS:
	iz = m.G1
	if iz == 0 {
		goto cT
	}
	c1 = aQ
cU:
	iA = m.G1
	if iA == 0 {
		goto cV
	}
	bL = c1
cW:
	iB = m.G1
	if base.B2i32(iB == 0)|base.B2i32(ae == 3) != 0 {
		goto cX
	}
cY:
	iD = m.G1
	if iD == 0 {
		goto cZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	iN = m.G1
	if iN == 1 {
		j = c
		k = aM
		l = bH
		n = bI
		o = w
		p = 10
		goto a
	}
	goto aB
cy:
	h4 = m.G2
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	*(*int32)(unsafe.Add(a, uint32(h4))) = h6 - 12
	h7 = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(h7)))
	h8 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	h9 = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	ad = h8
	cT = h9
	cU = ia
	goto cz
d:
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = aT
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 4
	iJ = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(iJ)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = aR
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(bM)+8)) = af
	iK = m.G2
	iL = m.G2
	iM = *(*int32)(unsafe.Add(a, uint32(iL)))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iM + 12
	goto A
cA:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	ae = ii
	goto cB
cC:
	ik = m.G0
	cV = ik - 16
	m.G0 = cV
	cW = *(*int32)(unsafe.Add(a, uint32(ad)))
	G = cW
	cX = base.B2i32(cW == 0)
	af = cV
	goto cD
cE:
	if cX != 0 {
		goto B
	}
	if G&3 != 0 {
		goto B
	}
	im = *(*int32)(unsafe.Add(a, uint32(G)))
	if im&31 == 5 {
		aO = G
		goto cK
	}
B:
	goto cF
cG:
	m.StepsLeft = b - 1
	io = Fn7561(m, G, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	ip = m.G1
	if ip == 1 {
		aR = ad
		aS = G
		aT = 0
		goto d
	}
	bK = io
	goto cH
cI:
	*(*int32)(unsafe.Add(a, uint32(ad))) = bK
	goto cJ
cL:
	ag = ad
	goto cM
cN:
	m.StepsLeft = b - 1
	it = Fn9516(m, aO, ag)
	a = m.M
	b = m.StepsLeft
	cZ = 1
	iu = m.G1
	if iu == cZ {
		aR = ag
		aS = aO
		aT = cZ
		goto d
	}
	aP = it
	goto cO
cP:
	if aP != 0 {
		c1 = aP
		goto cU
	}
	c0 = *(*int32)(unsafe.Add(a, _consts[13]))
	iw = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if iw != 0 {
		bL = c0
		goto cW
	}
	aQ = c0
	goto cQ
cR:
	m.StepsLeft = b - 1
	Fn4979(m, aQ, 25257646, 0)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		aR = ag
		aS = aQ
		aT = 2
		goto d
	}
	goto cS
cT:
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	m.G0 = af + 16
	goto A
cX:
	m.StepsLeft = b - 1
	Fn4979(m, bL, 25220787, 0)
	a = m.M
	b = m.StepsLeft
	iC = m.G1
	if iC == 1 {
		aR = ag
		aS = bL
		aT = 3
		goto d
	}
	goto cY
cZ:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	ah = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c2 = ah + 16
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if iP&32 != 0 {
		goto c0
	}
	c3 = c2
c1:
	iR = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	*(*int32)(unsafe.Add(a, uint32(H))) = iR
	c4 = c + 28
	*(*int32)(unsafe.Add(a, uint32(c4))) = ah
	c5 = c4
	c6 = ah
	c7 = c3
	goto aD
c0:
	iQ = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = iQ
	goto c1
aE:
	m.G0 = r + 16
	m.StepsLeft = b
	return Q
aG:
	iU = *(*int32)(unsafe.Add(a, _consts[6]))
	bN = iU
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4979(m, bN, 25289569, 0)
	a = m.M
	b = m.StepsLeft
	iW = m.G1
	if iW == 1 {
		j = bN
		k = c9
		l = da
		n = db
		o = dc
		p = 11
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	h := m.StepsLeft
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	a := m.M
	var d, bo, bp, bq, br, bs, b, bt, bu, bv, bw, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, f, K, t int32
	var L, ak, al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, aA, aB, bP, bQ, bR, bS, bT, bU, bV, aC, bW, N, O, aD, aE int32
	var aF, aG, aH, aI, aJ, aK, P, u, v, aL, Q, R, S, T, U, g int32
	var V, e, aM, aN, aO, W, i, X, n, o, bX, aP, w, aQ, bY, aR int32
	var bZ, aS, b0, aT, b1, x, y, Y, p, z, A, b2, aU, b3, j, B int32
	var b4, aV, aW, b5, aX, b6, C, Z, D, E, b7, aY, aZ, a0, b8, b9 int32
	var ca, cb, F, G, q, H, cc, a1, cd, ce, aa, cf, ab, cg, ac, ch int32
	var a2, a3, a4, a5, ad, I, J, r, ci, ae, cj, af, ck, a6, a7, a8 int32
	var a9, ba, bb, bc, cl, bd, ag, ah, be, bf, ai, bg, bh, bi, cm, bj int32
	var bk, bl, bm, bn, aj, cn, co, k, l, cp, s, cq, cr, cs, ct, cu int32
	var cv, cw, c, cx, cy, cz int32
	d = 0
	bo = m.G1
	if bo == 2 {
		goto e
	}
	f = l0
	K = l1
	t = l2
	L = l3
	ak = d
	al = d
	am = d
	an = d
	ao = d
	ap = d
	aq = d
	ar = d
	as = d
	at = d
	au = d
	av = d
	aw = d
	ax = d
	ay = d
	az = d
	aA = d
	aB = d
f:
	bP = m.G1
	if bP == 2 {
		goto g
	}
	aC = d
h:
	bW = m.G1
	if bW == 0 {
		goto i
	}
	aH = K
	aI = al
	aJ = ap
	aK = aq
	P = ar
	u = as
	v = at
	aL = au
	Q = ax
	R = ay
	S = az
	T = aA
	U = aB
j:
	g = aH
	V = ak
	e = aI
	aM = am
	aN = an
	aO = ao
	W = aJ
	i = aK
	X = aL
	n = av
	o = aw
k:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	bX = m.G1
	if bX == 0 {
		goto l
	}
	Y = V
	p = aM
	z = aN
	A = aO
m:
	b2 = m.G1
	if b2 == 0 {
		goto n
	}
	C = Y
	Z = z
	D = A
	E = W
o:
	b7 = m.G1
	if b7 == 0 {
		goto p
	}
	F = C
	G = Z
	q = n
	H = o
q:
	cc = m.G1
	a1 = 0
	if base.B2i32(cc == a1)|base.B2i32(aC == a1) != 0 {
		goto r
	}
	aa = G
s:
	cf = m.G1
	if cf != 0 {
		goto t
	}
	ab = -2
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if cg != H&255 {
		s = ab
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	ch = base.B2i32(q != ac)
	if q != ac {
		s = ab
		goto b
	}
	a2 = ab
	a3 = ch
	a4 = ac
	a5 = base.B2i32(aa != 0)
u:
	ad = a2
	I = a3
	J = a4
	r = a5
d:
	ci = m.G1
	if ci == 0 {
		goto v
	}
	a6 = ad
	a7 = r
	a8 = D
	a9 = E
	ba = I
	bb = J
w:
	if e == -1 {
		goto x
	}
	bc = e
y:
	cl = m.G1
	if cl != 0 {
		goto z
	}
	bd = bc
A:
	ag = a6
	ah = bd
	be = a7
	bf = a8
	ai = a9
	bg = i
	bh = ba
	bi = bb
B:
	cm = m.G1
	if cm == 0 {
		goto C
	}
	bm = g
	bn = ag
	aj = ah
D:
	cn = m.G1
	if cn == 0 {
		goto E
	}
F:
	k = bn
	l = aj
a:
	cp = m.G1
	if cp == 0 {
		goto G
	}
H:
	s = k
b:
	cq = m.G1
	if cq == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 88
	bs = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(b)))
	bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	by = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+36))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bN = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = bt
	K = bO
	t = bu
	L = bv
	ak = bw
	al = bx
	am = by
	an = bz
	ao = bA
	ap = bB
	aq = bC
	ar = bD
	as = bE
	at = bF
	au = bG
	av = bH
	aw = bI
	ax = bJ
	ay = bK
	az = bL
	aA = bM
	aB = bN
	goto f
J:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = 0
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = E
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = U
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 88
	m.StepsLeft = h
	return 0
g:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 4
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	aC = bV
	goto h
i:
	N = *(*int32)(unsafe.Add(a, uint32(K)))
	O = -1
	aD = f + 1
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	aF = f + 20
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = N & int32(int64(O<<(uint(aE)%32))^int64(O))
	aI = O
	aJ = aE
	aK = aG
	P = N
	u = f + 16
	v = f + 3
	aL = N
	Q = aD
	R = f + 2
	S = f + 8
	T = aF
	U = aG
	goto j
l:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	w = int32(int64(i) + int64(int32(12)<<(uint(aP)%32)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	switch aQ {
	case 0:
		goto K
	case 1:
		goto L
	case 2:
		goto M
	default:
	}
	aT = g << 2
	b1 = *(*int32)(unsafe.Add(a, uint32(aT+w)))
	x = aT
	y = b1
c:
	Y = x
	p = y
	z = aQ
	A = aP
	goto m
M:
	aS = g << 2
	b0 = *(*int32)(unsafe.Add(a, uint32(aS+w)))
	x = aS
	y = b0
	goto c
L:
	aR = g << 1
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(aR+w))))
	x = aR
	y = bZ
	goto c
K:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(g+w))))
	x = V
	y = bY
	goto c
n:
	switch p {
	case 0:
		goto N
	case 1:
		a6 = Y
		a7 = z
		a8 = A
		a9 = W
		ba = n
		bb = o
		goto w
	default:
	}
	aV = 12
	aW = f + aV
	b5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = U + p*aV
	b6 = *(*int32)(unsafe.Add(a, uint32(aX-24)))
	C = base.B2i32(P == b6)
	Z = aX
	D = b5
	E = aW
	goto o
N:
	aU = f + 12
	b3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = b3 + 1
	j = -1
	if e == j {
		goto O
	}
	B = int32(int64(i) + int64(int32(12)<<(uint(A)%32)))
	switch z {
	case 0:
		bm = B
		bn = j
		aj = e
		goto D
	case 1:
		goto P
	case 2:
		goto Q
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(B+e<<2))) = 0
	k = j
	l = e
	goto a
O:
	k = j
	l = g
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(B+e<<2))) = 0
	k = j
	l = e
	goto a
P:
	b4 = 0
	*(*uint16)(unsafe.Add(a, uint32(B+e<<1))) = uint16(b4)
	k = j
	l = e
	goto a
p:
	if C == 0 {
		ad = C
		I = n
		J = o
		r = 1
		goto d
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(Z-20)))
	a0 = base.B2i32(aZ != t)
	if a0 == aY {
		ad = a0
		I = n
		J = o
		r = aY
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	F = cb
	G = aZ
	q = b8
	H = b9
	goto q
r:
	m.StepsLeft = h - 1
	cd = m.T0[F].(func(*base.Module, int32, int32) int32)(m, t, G)
	a = m.M
	h = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		goto J
	}
	aa = cd
	goto s
t:
	a2 = F
	a3 = q
	a4 = H
	a5 = aa
	goto u
v:
	ae = -2
	cj = *(*int32)(unsafe.Add(a, uint32(E)))
	if cj != D {
		s = ae
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(T)))
	if i != af {
		s = ae
		goto b
	}
	if r != 0 {
		ck = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
		ag = ae
		ah = e
		be = r
		bf = af
		ai = ck
		bg = af
		bh = I
		bi = J
		goto B
	}
	k = p
	l = g
	goto a
x:
	bc = g
	goto y
z:
	bd = e
	goto A
C:
	bj = -1
	bk = int32(int64(bj<<(uint(ai)%32)) ^ int64(bj))
	bl = int32(uint32(X) >> 11)
	g = bk & (bl + g*5 + 1)
	V = ag
	e = ah
	aM = bk
	aN = be
	aO = bf
	W = ai
	i = bg
	X = bl
	n = bh
	o = bi
	goto k
E:
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(bm+aj))) = uint8(co)
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(L))) = l
	goto H
I:
	m.StepsLeft = h
	return s
}
func Fn9687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cE = Fn7561(m, C, 5, 25250284, 3377)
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
	cJ = Fn4541(m, c, F)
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
	Fn9769(m, F, v, w, x, D, G)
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
	cS = Fn4504(m, c)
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
	cV = *(*int32)(unsafe.Add(a, _consts[45]))
	if cV <= bC {
		a0 = 0
		goto d
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bC<<4)+uint32(_consts[46])))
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
	c0 = Fn9770(m, I, H, S, R, ag, Q)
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
	c6 = Fn4504(m, c)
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
	c9 = *(*int32)(unsafe.Add(a, _consts[45]))
	if c9 <= bM {
		a3 = 0
		goto e
	}
	da = *(*int32)(unsafe.Add(a, uint32(bM<<4)+uint32(_consts[46])))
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
	dy = Fn9502(m, ar)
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
	dD = Fn4550(m, N, z, as, a4)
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
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+uint32(_consts[73]))))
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
	dZ = *(*int32)(unsafe.Add(a, _consts[4]))
	aE = dZ
	goto ai
aj:
	m.StepsLeft = b - 1
	d1 = Fn9449(m, aE, c)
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
	d6 = Fn9529(m, c, Z, aF)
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
	Fn9509(m, aG, c)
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
func Fn9688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bY = Fn4504(m, c)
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
	b1 = *(*int32)(unsafe.Add(a, _consts[45]))
	if b1 <= a5 {
		aw = 0
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(a5<<4)+uint32(_consts[46])))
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
	b9 = Fn7561(m, A, 5, 25250284, 3377)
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
	ce = Fn4541(m, c, D)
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
	Fn9769(m, D, w, x, B, C, E)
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
	cn = Fn4504(m, c)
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
	cq = *(*int32)(unsafe.Add(a, _consts[45]))
	if cq <= bm {
		aL = 0
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(bm<<4)+uint32(_consts[46])))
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
	cx = Fn9771(m, c, I, J, ad, K, H, G)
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
	cC = Fn9773(m, c, L, af, ae)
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
	cG = *(*int32)(unsafe.Add(a, _consts[4]))
	ao = cG
	goto af
ag:
	m.StepsLeft = b - 1
	cI = Fn9449(m, ao, c)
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
	cN = Fn9529(m, c, 0, aq)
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
	Fn9509(m, ar, c)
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
func Fn9793(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, bF, bG, bH, bI, bJ, f, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, b, d, ay, a5, az, aA, a6, aB, aC, aD, bU, bV, bW, bX, bY int32
	var bZ, b0, l, b1, b2, a7, b3, W, e, b4, a8, b5, a9, B, G, H int32
	var aE, ba, aF, aG, b6, bb, b7, X, Y, b8, bc, b9, ca, C, cb, aH int32
	var I, aI, bd, be, bf, bg, cc, bh, bi, bj, aJ, bk, J, g, cd, bl int32
	var aK, aL, aM, Z, aa, ab, ac, ad, ce, cf, bm, cg, ae, ch, bn, aN int32
	var ci, aO, aP, af, k, ag, ah, cj, ck, cl, aQ, cm, cn, bo, aR, co int32
	var bp, bq, cp, K, L, ai, D, n, cq, cr, cs, aS, ct, N, cu, cv int32
	var cw, aj, aT, br, bs, ak, al, q, o, cx, cy, cz, h, cA, cB, cC int32
	var bt, E, p, cD, bu, bv, aU, am, cE, cF, cG, O, aV, cH, bw, bx int32
	var P, Q, an, F, R, S, T, cI, cJ, ao, aW, ap, U, aX, aY, aZ int32
	var a0, a1, cK, by, aq, ar, V, as, at, au, av, aw, ax, cL, bz, bA int32
	var a2, a3, a4, bB, bC, bD, bE, cM, cN, cO, cP, r, s, t, u, v int32
	var w, x, y, z, A, cQ, cR, cS, cT, cU, cV, i, cW, cX, cY int32
	j = 0
	bF = m.G1
	if bF == 2 {
		goto e
	}
	b = l0
	d = l1
	ay = j
	a5 = j
	az = j
	aA = j
	a6 = j
	aB = j
	aC = j
	aD = j
f:
	bU = m.G1
	if bU == 2 {
		goto g
	}
	l = j
h:
	b1 = m.G1
	if b1 == 0 {
		goto i
	}
	W = a5
	e = a6
j:
	b4 = m.G1
	if b4 == 0 {
		goto k
	}
	a9 = ay
	B = az
	G = aC
	H = aD
l:
	aE = a9
	ba = W
	aF = aA
	aG = aB
m:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	b6 = m.G1
	if b6 == 0 {
		goto n
	}
	X = aE
	Y = ba
o:
	b8 = m.G1
	bc = 0
	if base.B2i32(b8 == bc)|base.B2i32(l == bc) != 0 {
		goto p
	}
	C = aG
q:
	cb = m.G1
	if cb == 0 {
		goto r
	}
	be = X
	bf = Y
	bg = aF
s:
	cc = m.G1
	if cc == 0 {
		goto t
	}
u:
	bh = be
	bi = bf
	bj = B
	aJ = bg
	bk = C
	J = G
	g = H
v:
	cd = m.G1
	if cd == 0 {
		goto w
	}
	Z = bh
	aa = bi
	ab = bj
	ac = aJ
	ad = bk
x:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
	ae = ad
z:
	ch = m.G1
	if ch == 0 {
		goto A
	}
	af = Z
	k = aa
	ag = ab
	ah = ac
B:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
	aQ = af
D:
	cm = m.G1
	if cm == 0 {
		goto E
	}
	K = aQ
	L = ag
	ai = ah
	D = ae
	n = J
F:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(l == 3) != 0 {
		goto G
	}
	aS = ai
H:
	ct = m.G1
	if ct != 0 {
		goto I
	}
	N = base.B2i32(aS != 45)
J:
	cu = m.G1
	if cu == 0 {
		goto K
	}
	ak = K
	al = L
	q = N
	o = D
L:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(l == 4) != 0 {
		goto M
	}
	h = ak
N:
	cA = m.G1
	if cA == 0 {
		goto O
	}
	E = d
	p = al
P:
	cD = m.G1
	if cD == 0 {
		goto Q
	}
	aU = b
	am = k
R:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(l == 5) != 0 {
		goto S
	}
T:
	cG = m.G1
	if cG == 0 {
		goto U
	}
	O = aU
	aV = am
V:
	cH = m.G1
	if cH == 0 {
		goto W
	}
	bx = O
X:
	P = bx
	Q = E
	an = h
	F = aV
	R = p
	S = q
	T = o
b:
	cI = m.G1
	if cI == 0 {
		goto Y
	}
	ao = P
	aW = Q
	ap = an
	U = F
	aX = R
	aY = S
	aZ = T
	a0 = n
	a1 = g
Z:
	cK = m.G1
	if cK == 0 {
		goto aa
	}
	by = ap
ab:
	aq = ao
	ar = aW
	V = by
	as = U
	at = aX
	au = aY
	av = aZ
	aw = a0
	ax = a1
c:
	cL = m.G1
	if cL == 0 {
		goto ac
	}
	bz = aq
	bA = ar
	a2 = V
	a3 = as
	a4 = at
	bB = au
	bC = av
	bD = aw
	bE = ax
ad:
	cM = m.G1
	if cM == 0 {
		goto ae
	}
af:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(l == 6) != 0 {
		goto ag
	}
ah:
	cP = m.G1
	if cP == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 40
	bJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = bK
	d = bT
	ay = bL
	a5 = bM
	az = bN
	aA = bO
	a6 = bP
	aB = bQ
	aC = bR
	aD = bS
	goto f
a:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = A
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = z
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 40
	m.StepsLeft = c
	return 0
g:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	l = b0
	goto h
i:
	b2 = m.G0
	a7 = b2 - 16
	m.G0 = a7
	b3 = *(*int32)(unsafe.Add(a, uint32(b)))
	W = base.B2i32(b3 == 0)
	e = a7
	goto j
k:
	if W != 0 {
		bh = ay
		bi = W
		bj = az
		aJ = aA
		bk = aB
		J = aC
		g = aD
		goto v
	}
	a8 = b + 4
	b5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = b5
	B = a8
	G = b + 8
	H = d + 24
	goto l
n:
	bb = aE + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	b7 = *(*int32)(unsafe.Add(a, uint32(H)))
	X = bb
	Y = b7
	goto o
p:
	m.StepsLeft = c - 1
	b9 = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, X, d)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		r = b
		s = d
		t = X
		u = Y
		v = B
		w = aF
		x = aG
		y = G
		z = H
		A = 0
		goto a
	}
	C = b9
	goto q
r:
	aH = *(*int32)(unsafe.Add(a, uint32(G)))
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	aI = base.B2i32(0 < C)
	if 0 < C {
		ao = b
		aW = d
		ap = I
		U = aH
		aX = B
		aY = aI
		aZ = C
		a0 = G
		a1 = H
		goto Z
	}
	bd = base.B2i32(I != aH)
	if I != aH {
		aE = I
		ba = bd
		aF = aI
		aG = C
		goto m
	}
	be = I
	bf = bd
	bg = aI
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	goto u
w:
	bl = b + 12
	aK = *(*int32)(unsafe.Add(a, uint32(bl)))
	aL = b + 16
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if aK != aM {
		Z = bl
		aa = aL
		ab = aK
		ac = e + 12
		ad = aM
		goto x
	}
	aq = b
	ar = d
	V = -1
	as = aL
	at = aK
	au = aJ
	av = aM
	aw = J
	ax = g
	goto c
y:
	m.StepsLeft = c - 1
	cf = Fn4549(m, ab, ad, ac, d)
	a = m.M
	c = m.StepsLeft
	bm = 1
	cg = m.G1
	if cg == bm {
		r = b
		s = d
		t = Z
		u = aa
		v = ab
		w = ac
		x = ad
		y = J
		z = g
		A = bm
		goto a
	}
	ae = cf
	goto z
A:
	bn = *(*int32)(unsafe.Add(a, uint32(aa)))
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ae != 92 {
		aP = aN
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = ci + aN
	if uint32(bn) <= uint32(aO) {
		aP = aN
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = aO
	aP = aO
d:
	af = aP
	k = b + 4
	ag = bn
	ah = e + 12
	goto B
C:
	m.StepsLeft = c - 1
	ck = Fn4550(m, af, ag, ah, d)
	a = m.M
	c = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		r = b
		s = d
		t = af
		u = k
		v = ag
		w = ah
		x = ae
		y = J
		z = g
		A = 2
		goto a
	}
	aQ = ck
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	cn = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bo = 12
	aR = b + bo
	co = *(*int32)(unsafe.Add(a, uint32(aR)))
	bp = cn + co
	*(*int32)(unsafe.Add(a, uint32(aR))) = bp
	bq = b + 16
	cp = *(*int32)(unsafe.Add(a, uint32(bq)))
	K = aR
	L = bp
	ai = e + bo
	D = bq
	n = cp
	goto F
G:
	m.StepsLeft = c - 1
	cr = Fn4549(m, L, n, ai, d)
	a = m.M
	c = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		r = b
		s = d
		t = K
		u = k
		v = L
		w = ai
		x = D
		y = n
		z = g
		A = 3
		goto a
	}
	aS = cr
	goto H
I:
	N = aS
	goto J
K:
	if N != 0 {
		P = b
		Q = d
		an = K
		F = k
		R = L
		S = N
		T = D
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(K)))
	aj = cv + cw
	aT = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(aT) <= uint32(aj) {
		P = b
		Q = d
		an = aj
		F = k
		R = aT
		S = N
		T = D
		goto b
	}
	br = 12
	bs = b + br
	*(*int32)(unsafe.Add(a, uint32(bs))) = aj
	ak = aj
	al = aT
	q = e + br
	o = bs
	goto L
M:
	m.StepsLeft = c - 1
	cy = Fn4550(m, ak, al, q, d)
	a = m.M
	c = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		r = b
		s = d
		t = ak
		u = k
		v = al
		w = q
		x = o
		y = n
		z = g
		A = 4
		goto a
	}
	h = cy
	goto N
O:
	cB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = cB + cC
	bt = *(*int32)(unsafe.Add(a, uint32(b+4)))
	E = base.B2i32(uint32(bt) <= uint32(h))
	p = bt
	goto P
Q:
	if E != 0 {
		O = b
		aV = k
		goto V
	}
	bu = *(*int32)(unsafe.Add(a, _consts[13]))
	bv = base.B2i32(uint32(h|p) <= 127)
	if uint32(h|p) <= 127 {
		bz = bv
		bA = E
		a2 = h
		a3 = bu
		a4 = p
		bB = q
		bC = o
		bD = n
		bE = g
		goto ad
	}
	aU = bv
	am = bu
	goto R
S:
	m.StepsLeft = c - 1
	Fn4979(m, am, 25230912, 0)
	a = m.M
	c = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		r = aU
		s = E
		t = h
		u = am
		v = p
		w = q
		x = o
		y = n
		z = g
		A = 5
		goto a
	}
	goto T
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if uint32(h) <= uint32(p) {
		P = O
		Q = E
		an = h
		F = aV
		R = p
		S = q
		T = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 1
	bw = O + 8
	*(*int32)(unsafe.Add(a, uint32(bw))) = h
	bx = bw
	goto X
Y:
	cJ = *(*int32)(unsafe.Add(a, uint32(F)))
	aq = P
	ar = Q
	V = cJ
	as = F
	at = R
	au = S
	av = T
	aw = n
	ax = g
	goto c
aa:
	if uint32(ap) < uint32(U) {
		aq = ao
		ar = aW
		V = ap
		as = U
		at = aX
		au = aY
		av = aZ
		aw = a0
		ax = a1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = 0
	by = U
	goto ab
ac:
	m.G0 = e + 16
	m.StepsLeft = c
	return V
ae:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	goto af
ag:
	m.StepsLeft = c - 1
	Fn4979(m, a3, 25230952, e)
	a = m.M
	c = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		r = bz
		s = bA
		t = a2
		u = a3
		v = a4
		w = bB
		x = bC
		y = bD
		z = bE
		A = 6
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9804(m *base.Module, l0 int32, l1 int32) int32 {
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
		A = 28505444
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
	aM = 28506972
S:
	A = aM
	goto c
Q:
	A = 28505440
	goto c
P:
	A = 28505436
	goto c
R:
	aM = 28505372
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
	b1 = Fn9874(m, p)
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
	b6 = *(*int32)(unsafe.Add(a, _consts[42]))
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
	Fn4979(m, T, 25354751, f)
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
	cc = *(*int32)(unsafe.Add(a, _consts[42]))
	V = cc
	goto B
C:
	m.StepsLeft = b - 1
	Fn4979(m, V, 25185840, 0)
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
	ci = *(*int32)(unsafe.Add(a, _consts[42]))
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
	Fn4979(m, aH, 25354796, aG)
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
func Fn9875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bM, bN, bO, bP, bQ, d, bR, bS, bT, bU, bV, bW, bX, bY, bZ int32
	var b0, b1, b2, c, Y, G, H, aS, aT, aU, am, Z, aV, aa, ab, b3 int32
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
	var eL, eM, eN, eO, eP, eQ, eR, eS, V, eT, eU, eV, bG, bH, W, eW int32
	var bI, eX, aN, eY, bJ, bK, X, L, z, eZ, bL, ak, al, e0, aO, aP int32
	var e1, e2, aQ, e3, aR, e4, e5, e6, k, l, n, o, p, q, r, s int32
	var t, u, e7, e8, e9, fa, fb, fc, f, fd, fe, ff int32
	v = 0
	bM = m.G1
	if bM == 2 {
		goto k
	}
	c = l0
	Y = l1
	G = l2
	H = l3
	aS = v
	aT = v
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
	bG = c
	bH = ah
	W = K
M:
	eW = m.G1
	if eW == 0 {
		goto N
	}
	bJ = bG
	bK = bH
O:
	X = bJ
	L = bK
	z = W
b:
	eZ = m.G1
	if eZ == 0 {
		goto P
	}
	ak = X
	al = L
Q:
	e0 = m.G1
	if e0 == 0 {
		goto R
	}
	aP = ak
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
	c = bR
	Y = b2
	G = bS
	H = bT
	aS = bU
	aT = bV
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
	*(*int32)(unsafe.Add(a, uint32(f))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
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
	ad = 27864560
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
		k = c
		l = ap
		n = A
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
	m.StepsLeft = b - 1
	a6 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = a6
	cz = *(*int32)(unsafe.Add(a, uint32(a6+28)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz+12)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA+328)))
	au = cB
	av = at
	goto al
am:
	m.StepsLeft = b - 1
	cD = Fn5553(m, au, ar, as, ad)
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
		k = c
		l = I
		n = A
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
	Fn8255(m, ae)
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
	dn = Fn5554(m, A, 4)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		k = c
		l = I
		n = A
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
	Fn5648(m, i)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		k = c
		l = aB
		n = aC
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
		X = V
		L = j
		z = e
		goto b
	}
	bG = V
	bH = j
	W = e
	goto M
aC:
	br = 1
	m.StepsLeft = b - 1
	dC = Fn5554(m, br, 4104)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == br {
		k = c
		l = ah
		n = K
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
	T = 27864768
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
		k = c
		l = j
		n = K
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
	m.StepsLeft = b - 1
	bu = Fn11031(m)
	a = m.M
	b = m.StepsLeft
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
	d1 = *(*int32)(unsafe.Add(a, _consts[42]))
	aj = d1
	goto aV
aW:
	bx = 0
	m.StepsLeft = b - 1
	Fn4979(m, aj, 25299769, bx)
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
	ea = Fn5550(m, aL, aK, 0, aG, T, 24)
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
		k = c
		l = j
		n = e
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
	Fn8255(m, aM)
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
		X = c
		L = j
		z = e
		goto b
	}
	if e&3 != 0 {
		X = c
		L = j
		z = e
		goto b
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c+8)))
	V = eS
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5546(m, V, e)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		k = V
		l = j
		n = e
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
		X = aN
		L = bI
		z = W
		goto b
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = aN
	bK = eY
	goto O
P:
	bL = L + Y&511<<3
	*(*int32)(unsafe.Add(a, uint32(bL+12))) = G
	ak = base.B2i32(G == 0)
	al = bL + 8
	goto Q
R:
	if ak != 0 {
		aQ = ak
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
	Fn5546(m, z, G)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		k = aP
		l = al
		n = z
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
	*(*int32)(unsafe.Add(a, uint32(al))) = H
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
	Fn5546(m, z, H)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		k = aR
		l = al
		n = z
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
func Fn10918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, cA, cB, cC, cD, cE, l, cF, cG, cH, cI, cJ, cK, cL, cM, cN int32
	var d, f, al, c, h, bw, bx, by, aW, cO, cP, cQ, cR, cS, cT, cU int32
	var i, cV, cW, aX, A, g, am, cX, bz, cY, cZ, e, c0, an, c1, F int32
	var c2, c3, c4, aY, ao, j, c5, c6, aZ, c7, c8, c9, da, db, a0, dc int32
	var dd, de, a1, bA, bB, df, dg, dh, di, dj, dk, dl, bC, dm, dn, a2 int32
	var do, ap, a3, aq, dp, bD, dq, dr, a4, ds, dt, bE, du, dv, dw, dx int32
	var dy, dz, a5, dA, dB, dC, bF, bG, dD, G, dE, bH, bI, bJ, dF, dG int32
	var ar, dH, a6, a7, a8, dI, dJ, dK, dL, dM, dN, dO, dP, as, dQ, dR int32
	var dS, dT, dU, dV, dW, bK, dX, dY, at, dZ, bL, d0, d1, bM, d2, d3 int32
	var d4, d5, d6, d7, bN, d8, d9, ea, eb, ec, a9, ed, k, ee, ef, H int32
	var eg, bO, eh, ei, ej, ek, el, bP, em, en, ba, bb, eo, ep, eq, er int32
	var es, et, eu, bc, ev, ew, I, ex, bQ, ey, ez, bd, eA, bR, eB, eC int32
	var bS, eD, bT, bU, eE, bV, bW, eF, eG, eH, eI, eJ, eK, bX, eL, eM int32
	var eN, bY, eO, be, eP, eQ, bf, bZ, J, au, av, eR, aw, eS, eT, eU int32
	var eV, eW, K, eX, eY, eZ, e0, e1, e2, B, U, ax, b0, b1, bg, e3 int32
	var e4, e5, e6, e7, e8, e9, V, fa, fb, b2, fc, fd, bh, L, fe, ff int32
	var ay, fg, b3, fh, fi, W, fj, fk, X, fl, fm, b4, fn, az, fo, fp int32
	var fq, bi, fr, fs, ft, aA, aB, aC, aD, aE, fu, fv, fw, fx, fy, fz int32
	var N, fA, fB, fC, fD, fE, fF, fG, bj, aF, fH, bk, aG, fI, b5, aH int32
	var b6, b7, fJ, fK, b8, Y, Z, aa, bl, fL, fM, fN, fO, b9, aI, fP int32
	var bm, fQ, aJ, fR, fS, fT, fU, fV, O, fW, fX, fY, fZ, f0, f1, x int32
	var ab, ac, ad, y, ca, f2, f3, f4, f5, f6, f7, f8, ae, f9, ga, cb int32
	var gb, gc, z, cc, gd, ge, cd, ce, gf, gg, P, gh, gi, aK, Q, gj int32
	var gk, cf, gl, af, gm, aL, cg, ch, ci, gn, bn, bo, bp, aM, gp, gq int32
	var cj, ck, cl, cm, cn, gr, bq, co, cp, cq, cr, gs, gt, br, gu, gv int32
	var gw, aN, aO, aP, aQ, aR, aS, gx, gy, gz, gA, gB, gC, R, gD, gE int32
	var gF, gG, n, C, D, E, gH, bs, gI, aT, aU, aV, gJ, gK, gL, bt int32
	var gM, cs, ct, cu, ag, ah, ai, aj, S, ak, gN, cv, cw, cx, cy, bu int32
	var cz, gO, gP, bv, gQ, gR, gS, o, p, q, r, s, t, u, v, gT int32
	var gU, gV, gW, gX, gY, w, gZ, g0, g1 int32
	_ = eQ
	T = 0
	cA = m.G1
	if cA == 2 {
		goto n
	}
	d = l0
	f = l1
	al = l2
	c = l3
	h = l4
	bw = T
	bx = T
	by = T
	aW = T
o:
	cO = m.G1
	if cO == 2 {
		goto p
	}
	i = T
q:
	cV = m.G1
	if cV == 0 {
		goto r
	}
	A = bw
	g = bx
	am = by
s:
	cX = m.G1
	bz = 0
	if base.B2i32(cX == bz)|base.B2i32(i == bz) != 0 {
		goto t
	}
	e = am
u:
	c0 = m.G1
	if c0 != 0 {
		goto v
	}
	an = base.B2i32(e == 0)
w:
	c1 = m.G1
	if c1 == 0 {
		goto x
	}
	ao = A
	j = an
y:
	c5 = m.G1
	if c5|h == 0 {
		goto z
	}
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
	G = ao
B:
	dE = m.G1
	if dE == 0 {
		goto C
	}
	a7 = h
	a8 = G
D:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(i == 2) != 0 {
		goto E
	}
	k = a8
F:
	ee = m.G1
	if ee == 0 {
		goto G
	}
	H = a7
H:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
	be = c
J:
	eP = m.G1
	if eP == 0 {
		goto K
	}
	J = f
	au = be
	av = H
L:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	fE = m.G1
	if fE == 0 {
		goto O
	}
	Y = J
	Z = au
	aa = av
	bl = k
P:
	fL = m.G1
	if fL|Z == 0 {
		aI = Y >> 1
		goto Q
	}
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(i == 5) != 0 {
		goto R
	}
	b9 = bl
S:
	aI = b9
Q:
	fP = m.G1
	if fP != 0 {
		goto T
	}
	bm = 1
U:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(i == 6) != 0 {
		goto V
	}
W:
	n = bm
	C = Z
	D = aa
	E = aI
b:
	gH = m.G1
	if gH == 0 {
		goto X
	}
	aT = C
	aU = D
	aV = E
Y:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(i == 7) != 0 {
		goto Z
	}
	bt = n
aa:
	gM = m.G1
	if gM == 0 {
		goto ab
	}
	ct = d
	cu = aV
ac:
	ag = ct
	ah = bt
	ai = aT
	aj = aU
	S = cu
	ak = j
c:
	gN = m.G1
	if gN == 0 {
		goto ad
	}
	cv = ag
	cw = ah
	cx = ai
	cy = aj
	bu = S
	cz = ak
ae:
	gO = m.G1
	if gO == 0 {
		goto af
	}
	bv = cv
ag:
	gQ = m.G1
	if base.B2i32(gQ == 0)|base.B2i32(i == 8) != 0 {
		goto ah
	}
ai:
	gS = m.G1
	if gS == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 36
	cE = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(l)))
	cG = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(l)+16))
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cK = *(*int32)(unsafe.Add(a, uint32(l)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(l)+28))
	cM = *(*int32)(unsafe.Add(a, uint32(l)+32))
	cN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	d = cF
	f = cN
	al = cG
	c = cH
	h = cI
	bw = cJ
	bx = cK
	by = cL
	aW = cM
	goto o
a:
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gU))) = v
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX + 4
	gY = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(w))) = o
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = u
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 36
	m.StepsLeft = b
	return 0
p:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 4
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	i = cU
	goto q
r:
	cW = m.G0
	aX = cW - 48
	m.G0 = aX
	A = -1
	g = aX
	am = aX + 40
	goto s
t:
	m.StepsLeft = b - 1
	cY = Fn10763(m, f, 157, am)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		o = d
		p = f
		q = c
		r = h
		s = A
		t = am
		u = aW
		v = 0
		goto a
	}
	e = cY
	goto u
v:
	an = aW
	goto w
x:
	if an != 0 {
		ag = d
		ah = f
		ai = c
		aj = h
		S = A
		ak = an
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if F == 0 {
		ag = d
		ah = f
		ai = c
		aj = h
		S = A
		ak = F
		goto c
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if c2&15 == 7 {
		ag = d
		ah = f
		ai = c
		aj = h
		S = A
		ak = F
		goto c
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if c3&16 != 0 {
		ag = d
		ah = f
		ai = c
		aj = h
		S = A
		ak = F
		goto c
	}
	if c&1 != 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	c4 = Fn9892(m, c)
	a = m.M
	b = m.StepsLeft
	aY = c4
al:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 6
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aY
	ao = aY
	j = F
	goto y
ak:
	aY = c<<8 | 14
	goto al
z:
	n = 1
	C = c
	D = h
	E = ao
	goto b
A:
	aZ = 0
	c7 = m.G1
	if c7 == 2 {
		goto am
	}
	a1 = e
	bA = aZ
	bB = aZ
an:
	df = m.G1
	if df == 2 {
		goto ao
	}
	bC = aZ
ap:
	dm = m.G1
	if dm == 0 {
		goto aq
	}
	ap = a1
	a3 = bA
	aq = bB
ar:
	dp = m.G1
	bD = 0
	if base.B2i32(dp == bD)|base.B2i32(bC == bD) != 0 {
		goto as
	}
	a4 = ap
at:
	ds = m.G1
	if ds == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bG = 1
	dD = m.G1
	if dD == bG {
		o = d
		p = f
		q = c
		r = h
		s = ao
		t = e
		u = j
		v = bG
		goto a
	}
	G = bF
	goto B
am:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 12
	db = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(a0)))
	dd = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	de = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	a1 = dc
	bA = de
	bB = dd
	goto an
av:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = ap
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = a3
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 12
	bF = 0
	goto h
ao:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	bC = dl
	goto ap
aq:
	dn = m.G0
	a2 = dn - 16
	m.G0 = a2
	do = *(*int32)(unsafe.Add(a, uint32(a1+8)))
	ap = do
	a3 = a2 + 12
	aq = a2
	goto ar
as:
	m.StepsLeft = b - 1
	dq = Fn8002(m, ap, a3)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto av
	}
	a4 = dq
	goto at
au:
	dt = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	m.G0 = aq + 16
	if a4 != dt {
		goto aw
	}
	bE = 0
ax:
	bF = bE ^ a4
	goto h
aw:
	bE = -1
	goto ax
C:
	if 3 <= G {
		cv = d
		cw = f
		cx = c
		cy = h
		bu = G
		cz = j
		goto ae
	}
	bH = base.B2i32(G == 1)
	if bH == 0 {
		goto ay
	}
	bI = *(*int32)(unsafe.Add(a, _consts[44]))
	if bI == 0 {
		goto az
	}
	ar = bI
aA:
	dH = *(*int32)(unsafe.Add(a, uint32(ar+312)))
	a6 = base.B2i32(dH != 2)
	if a6 == 0 {
		goto aB
	}
	a7 = a6
	a8 = ar
	goto D
ay:
	n = 2
	C = c
	D = bH
	E = G
	goto b
az:
	bJ = *(*int32)(unsafe.Add(a, _consts[51]))
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = bJ
	dF = *(*int32)(unsafe.Add(a, uint32(bJ+28)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF+12)))
	ar = dG
	goto aA
aB:
	n = 1
	C = c
	D = a6
	E = ar
	goto b
E:
	dJ = m.G1
	if dJ == 2 {
		goto aC
	}
	as = e
aD:
	dQ = m.G1
	if dQ == 2 {
		goto aE
	}
	bK = 0
aF:
	dX = m.G1
	if dX == 0 {
		goto aG
	}
	at = as
aH:
	dZ = m.G1
	bL = 0
	if base.B2i32(dZ == bL)|base.B2i32(bK == bL) != 0 {
		goto aI
	}
	bM = at
aJ:
	d2 = m.G1
	if d2 == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ed = m.G1
	if ed == 1 {
		o = d
		p = f
		q = c
		r = a7
		s = a8
		t = e
		u = j
		v = 2
		goto a
	}
	k = a9
	goto F
aC:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	as = dP
	goto aD
aL:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = 0
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bN = 4
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + bN
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = at
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec + bN
	a9 = 0
	goto f
aE:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	bK = dW
	goto aF
aG:
	if as != 0 {
		dY = *(*int32)(unsafe.Add(a, uint32(as+8)))
		at = dY
		goto aH
	}
	a9 = 2
	goto f
aI:
	m.StepsLeft = b - 1
	d0 = Fn8037(m, at)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		goto aL
	}
	bM = d0
	goto aJ
aK:
	a9 = bM
	goto f
G:
	ef = *(*int32)(unsafe.Add(a, uint32(f)))
	H = ef
	goto H
I:
	bO = 0
	eh = m.G1
	if eh == 2 {
		goto aM
	}
	ba = c
	bb = bO
aN:
	eo = m.G1
	if eo == 2 {
		goto aO
	}
	bc = bO
aP:
	ev = m.G1
	if ev == 0 {
		goto aQ
	}
	I = ba
aR:
	ex = m.G1
	bQ = 0
	if base.B2i32(ex == bQ)|base.B2i32(bc == bQ) != 0 {
		goto aS
	}
	bd = bb
aT:
	eA = m.G1
	if bd != 0 {
		goto aU
	}
	bR = 1
aV:
	if bR != 0 {
		goto aW
	}
	bU = I
aX:
	eE = m.G1
	if eE == 0 {
		goto aY
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eO = m.G1
	if eO == 1 {
		o = d
		p = f
		q = c
		r = H
		s = k
		t = e
		u = j
		v = 3
		goto a
	}
	be = bY
	goto J
aM:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 8
	el = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(bP)))
	en = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	ba = em
	bb = en
	goto aN
j:
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = bW
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 4
	eK = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = I
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = bV
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 8
	bY = 0
	goto i
aO:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bc = eu
	goto aP
aQ:
	m.StepsLeft = b - 1
	ew = Fn9871(m, ba)
	a = m.M
	b = m.StepsLeft
	I = ew
	goto aR
aS:
	m.StepsLeft = b - 1
	ey = Fn9593(m, I)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		bV = bb
		bW = 0
		goto j
	}
	bd = ey
	goto aT
aU:
	bR = eA
	goto aV
aW:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(bc == 1) != 0 {
		goto aZ
	}
	bT = I
a0:
	bU = bT
	goto aX
aZ:
	m.StepsLeft = b - 1
	eC = Fn9578(m, I)
	a = m.M
	b = m.StepsLeft
	bS = 1
	eD = m.G1
	if eD == bS {
		bV = bd
		bW = bS
		goto j
	}
	bT = eC
	goto a0
aY:
	bY = bU
	goto i
K:
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = be
	eQ = base.B2i32(H&8223 == 8194)
	if H&8223 == 8194 {
		goto a1
	}
	bf = 35
a2:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bf
	if H&8223 == 8194 {
		goto a3
	}
	bZ = f
a4:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bZ
	J = 1
	au = g + 16
	av = bf
	goto L
a1:
	bf = 46
	goto a2
a3:
	bZ = al
	goto a4
M:
	aw = 0
	eS = m.G1
	if eS == 2 {
		goto a5
	}
	B = 1
	U = 25216040
	ax = au
	b0 = aw
	b1 = aw
	bg = aw
a6:
	e3 = m.G1
	if e3 == 2 {
		goto a7
	}
	V = aw
a8:
	fa = m.G1
	if fa == 0 {
		goto a9
	}
	bh = b0
	L = b1
ba:
	fe = m.G1
	if fe == 0 {
		goto bb
	}
	ay = bh
bc:
	fg = m.G1
	b3 = 0
	if base.B2i32(fg == b3)|base.B2i32(V == b3) != 0 {
		goto bd
	}
	W = ay
be:
	fj = m.G1
	if fj == 0 {
		goto bf
	}
	X = bg
bg:
	fl = m.G1
	if base.B2i32(fl == 0)|base.B2i32(V == 1) != 0 {
		goto bh
	}
	az = U
bi:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(V == 2) != 0 {
		goto bj
	}
	bi = B
bk:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(V == 3) != 0 {
		goto bl
	}
g:
	ft = m.G1
	if ft == 0 {
		goto bm
	}
k:
	fD = m.G1
	if fD == 1 {
		o = d
		p = J
		q = au
		r = av
		s = k
		t = e
		u = j
		v = 4
		goto a
	}
	goto N
a5:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 24
	eW = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = *(*int32)(unsafe.Add(a, uint32(K)))
	eY = *(*int32)(unsafe.Add(a, uint32(K)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(K)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	e1 = *(*int32)(unsafe.Add(a, uint32(K)+20))
	e2 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	B = eX
	U = e2
	ax = eY
	b0 = eZ
	b1 = e0
	bg = e1
	goto a6
d:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = aE
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aA
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(N)+20)) = aD
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 24
	goto k
a7:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	V = e9
	goto a8
a9:
	fb = m.G0
	b2 = fb - 16
	m.G0 = b2
	m.StepsLeft = b - 1
	fc = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	bh = base.B2i32(fd == 2)
	L = b2
	goto ba
bb:
	if bh != 0 {
		goto g
	}
	ff = *(*int32)(unsafe.Add(a, _consts[74]))
	if int32(uint32(ff)>>(uint(B)%32))&1 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ax
	ay = L + 12
	goto bc
bd:
	m.StepsLeft = b - 1
	fh = Fn11036(m, ay)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		aA = B
		aB = U
		aC = ay
		aD = bg
		aE = 0
		goto d
	}
	W = fh
	goto be
bf:
	fk = *(*int32)(unsafe.Add(a, uint32(L)+12))
	X = fk
	goto bg
bh:
	m.StepsLeft = b - 1
	fm = Fn4987(m, 0, W, X, U, ax)
	a = m.M
	b = m.StepsLeft
	b4 = 1
	fn = m.G1
	if fn == b4 {
		aA = B
		aB = U
		aC = W
		aD = X
		aE = b4
		goto d
	}
	az = fm
	goto bi
bj:
	m.StepsLeft = b - 1
	fp = Fn4993(m, B)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		aA = B
		aB = az
		aC = W
		aD = X
		aE = 2
		goto d
	}
	bi = fp
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn4992(m, az, bi)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		aA = bi
		aB = az
		aC = W
		aD = X
		aE = 3
		goto d
	}
	goto g
bm:
	m.G0 = L + 16
	goto k
O:
	fF = base.B2i32(k == 2)
	if k == 2 {
		n = J
		C = fF
		D = av
		E = k
		goto b
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if fG&32 == 0 {
		goto bn
	}
	bk = k + 12
	aG = *(*int32)(unsafe.Add(a, uint32(bk)))
	fI = base.B2i32(aG == 2)
	if aG == 2 {
		n = J
		C = bk
		D = fI
		E = aG
		goto b
	}
	b5 = bk
	aH = aG
bo:
	b6 = aH + 16
	b7 = *(*int32)(unsafe.Add(a, uint32(b5+4)))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if fJ&32 != 0 {
		goto bp
	}
	b8 = b6
bq:
	Y = b7
	Z = base.B2i32(b7&1 == 0)
	aa = b8
	bl = aH
	goto P
bn:
	bj = *(*int32)(unsafe.Add(a, uint32(k+20)))
	aF = *(*int32)(unsafe.Add(a, uint32(bj)))
	fH = base.B2i32(aF != 2)
	if aF != 2 {
		b5 = bj
		aH = aF
		goto bo
	}
	n = J
	C = bj
	D = fH
	E = aF
	goto b
bp:
	fK = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = fK
	goto bq
R:
	m.StepsLeft = b - 1
	fN = Fn7346(m, Y)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		o = d
		p = Y
		q = Z
		r = aa
		s = bl
		t = e
		u = j
		v = 5
		goto a
	}
	b9 = fN
	goto S
T:
	bm = Y
	goto U
V:
	aJ = 0
	fR = m.G1
	if fR == 2 {
		goto br
	}
	x = 1
	ab = aa
	ac = aI
	ad = 25264532
	y = aJ
	ca = aJ
bs:
	f2 = m.G1
	if f2 == 2 {
		goto bt
	}
	ae = aJ
bu:
	f9 = m.G1
	if f9 == 0 {
		goto bv
	}
	z = ca
	cc = aJ
bw:
	gd = m.G1
	if gd == 0 {
		goto bx
	}
by:
	ge = m.G1
	cd = 0
	if base.B2i32(ge == cd)|base.B2i32(ae == cd) != 0 {
		goto bz
	}
	P = ad
bA:
	gh = m.G1
	if gh == 0 {
		goto bB
	}
	aK = ab
	Q = ac
bC:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(ae == 1) != 0 {
		goto bD
	}
	af = aK
bE:
	gm = m.G1
	if gm == 0 {
		goto bF
	}
	bp = x
	aM = y
bG:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(ae == 2) != 0 {
		goto bH
	}
bI:
	cj = bp
	ck = af
	cl = Q
	cm = P
	cn = aM
bJ:
	gr = m.G1
	if gr == 0 {
		goto bK
	}
	bq = cj
	co = ck
	cp = cl
	cq = cm
	cr = cn
bL:
	gs = m.G1
	if gs == 0 {
		goto bM
	}
	br = bq
bN:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(ae == 3) != 0 {
		goto bO
	}
bP:
	gw = m.G1
	if gw == 0 {
		goto bQ
	}
l:
	gG = m.G1
	if gG == 1 {
		o = d
		p = bm
		q = Z
		r = aa
		s = aI
		t = e
		u = j
		v = 6
		goto a
	}
	goto W
br:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 24
	fV = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(O)))
	fX = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(O)+8))
	fZ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(O)+16))
	f1 = *(*int32)(unsafe.Add(a, uint32(O)+20))
	x = fW
	ab = fX
	ac = fY
	ad = fZ
	y = f0
	ca = f1
	goto bs
e:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = aS
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aN
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aR
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = z
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 24
	goto l
bt:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	ae = f8
	goto bu
bv:
	ga = m.G0
	cb = ga - 16
	m.G0 = cb
	m.StepsLeft = b - 1
	gb = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	z = cb
	cc = base.B2i32(gc == 2)
	goto bw
bx:
	if cc != 0 {
		cj = x
		ck = ab
		cl = ac
		cm = ad
		cn = y
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = y
	goto by
bz:
	ce = 0
	m.StepsLeft = b - 1
	gf = Fn4987(m, ce, ab, ac, ad, y)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		aN = x
		aO = ab
		aP = ac
		aQ = ad
		aR = y
		aS = ce
		goto e
	}
	P = gf
	goto bA
bB:
	gi = *(*int32)(unsafe.Add(a, _consts[75]))
	aK = gi
	Q = z + 12
	goto bC
bD:
	m.StepsLeft = b - 1
	gk = Fn9322(m, aK, x, Q)
	a = m.M
	b = m.StepsLeft
	cf = 1
	gl = m.G1
	if gl == cf {
		aN = x
		aO = aK
		aP = Q
		aQ = P
		aR = y
		aS = cf
		goto e
	}
	af = gk
	goto bE
bF:
	if af == 0 {
		bq = x
		co = af
		cp = Q
		cq = P
		cr = y
		goto bL
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if aL == 0 {
		bn = x
		bo = 2
		goto m
	}
	cg = 0
	ch = base.B2i32(aL&1 == cg)
	if ch == cg {
		goto bR
	}
	m.StepsLeft = b - 1
	gn = Fn9892(m, aL)
	a = m.M
	b = m.StepsLeft
	bn = ch
	bo = gn
m:
	bp = bn
	aM = bo
	goto bG
bR:
	ci = aL << 8
	bn = ci
	bo = ci | 14
	goto m
bH:
	m.StepsLeft = b - 1
	Fn4992(m, P, aM)
	a = m.M
	b = m.StepsLeft
	gq = m.G1
	if gq == 1 {
		aN = bp
		aO = af
		aP = Q
		aQ = P
		aR = aM
		aS = 2
		goto e
	}
	goto bI
bK:
	m.G0 = z + 16
	goto l
bM:
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	gt = *(*int32)(unsafe.Add(a, _consts[13]))
	br = gt
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn4979(m, br, 25296029, z)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		aN = br
		aO = co
		aP = cp
		aQ = cq
		aR = cr
		aS = 3
		goto e
	}
	goto bP
bQ:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	bs = d + 80
	gI = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = 0
	aT = gI
	aU = g + 32
	aV = bs
	goto Y
Z:
	m.StepsLeft = b - 1
	gK = Fn10796(m, d, al, 157, n, aU, e, 0)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		o = d
		p = n
		q = aT
		r = aU
		s = aV
		t = e
		u = j
		v = 7
		goto a
	}
	bt = gK
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(aV))) = aT
	cs = bt & -3
	ct = cs
	cu = base.B2i32(cs != 0)
	goto ac
ad:
	m.G0 = g + 48
	m.StepsLeft = b
	return S
af:
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	gP = *(*int32)(unsafe.Add(a, _consts[13]))
	bv = gP
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4979(m, bv, 25359547, g)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		o = bv
		p = cw
		q = cx
		r = cy
		s = bu
		t = e
		u = cz
		v = 8
		goto a
	}
	goto ai
aj:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bw, bx, by, bz, bA, f, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var o, c, O, aP, P, aQ, al, aR, p, bK, bL, bM, bN, bO, bP, bQ int32
	var i, bR, am, an, bS, ao, G, j, bT, aS, bU, H, bV, aT, ap, aU int32
	var aV, aW, bW, I, Q, R, S, bX, aX, bY, bZ, aq, b0, k, ar, T int32
	var aY, q, b1, J, aZ, b2, as, K, b3, U, V, W, b4, b5, X, Y int32
	var b6, b7, a0, b8, a1, at, a2, b9, r, s, t, u, v, ca, a3, a4 int32
	var Z, a5, au, aa, cb, ab, a6, a7, cc, cd, a8, av, ce, a9, ac, aw int32
	var ax, ba, ay, bb, bc, l, ad, e, w, az, ae, cf, cg, ch, n, ci int32
	var aA, cj, ck, cl, cm, cn, aB, co, cp, cq, aC, aD, aE, cr, cs, ct int32
	var cu, cv, cw, cx, bd, cy, af, cz, be, cA, cB, bf, cC, cD, cE, cF int32
	var cG, cH, cI, aF, cJ, cK, cL, bg, cM, d, cN, L, cO, ag, aG, bh int32
	var bi, cP, cQ, aH, ah, ai, x, aI, cR, cS, cT, cU, cV, cW, cX, cY int32
	var aj, cZ, c0, c1, c2, c3, c4, c5, bj, c6, c7, c8, bk, c9, da, db int32
	var dc, dd, de, bl, df, dg, dh, di, dj, dk, dl, bm, N, dm, bn, aJ int32
	var bo, bp, dn, bq, do, dp, dq, dr, ds, br, dt, du, aK, bs, dv, dw int32
	var dx, dy, dz, dA, dB, bt, dC, dD, ak, dE, aL, aM, dF, bu, dG, dH int32
	var dI, dJ, dK, dL, dM, dN, bv, dO, dP, dQ, dR, dS, y, z, A, B int32
	var C, D, E, F, dT, dU, dV, dW, dX, dY, g, dZ, d0, d1 int32
	var aN, aO int64
	h = 0
	bw = m.G1
	if bw == 2 {
		goto g
	}
	o = l0
	c = l1
	O = l2
	aP = h
	P = h
	aQ = h
	al = h
	aR = h
	p = h
h:
	bK = m.G1
	if bK == 2 {
		goto i
	}
	i = h
j:
	bR = m.G1
	if bR == 0 {
		goto k
	}
	ao = aP
	G = aQ
	j = aR
l:
	bT = m.G1
	if bT == 0 {
		goto m
	}
	I = ao
	Q = P
	R = G
	S = al
n:
	bX = m.G1
	aX = 0
	if base.B2i32(bX == aX)|base.B2i32(i == aX) != 0 {
		goto o
	}
	aq = o
p:
	b0 = m.G1
	if b0 == 0 {
		r = aq
		s = I
		t = Q
		u = R
		v = S
		goto b
	}
	k = aq
	ar = I
	T = Q
	aY = R
	q = S
q:
	b1 = m.G1
	if b1 == 0 {
		goto r
	}
	U = ar
	V = T
	W = aY
s:
	b4 = m.G1
	if b4 == 0 {
		goto t
	}
	X = U
	Y = W
u:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
	a1 = X
w:
	at = a1
	a2 = Y
x:
	b9 = m.G1
	if b9 == 0 {
		goto y
	}
z:
	r = k
	s = at
	t = V
	u = a2
	v = q
b:
	ca = m.G1
	if ca == 0 {
		goto A
	}
	l = r
	ad = s
	e = t
	w = u
	az = v
	ae = p
B:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	n = az
D:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
	d = ad
F:
	cN = m.G1
	if cN != 0 {
		goto G
	}
	L = base.B2i32(1073741824 <= uint32(e))
H:
	cO = m.G1
	if cO == 0 {
		goto I
	}
	ah = c
	ai = e
	x = w
	aI = L
J:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
L:
	dl = m.G1
	if dl == 0 {
		goto M
	}
	bn = ah
	aJ = ai
	bo = x
	bp = aI
N:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(i == 5) != 0 {
		goto O
	}
P:
	dS = m.G1
	if dS == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 36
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
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = bB
	c = bJ
	O = bC
	aP = bD
	P = bE
	aQ = bF
	al = bG
	aR = bH
	p = bI
	goto h
a:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = F
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = E
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 36
	m.StepsLeft = b
	return 0
i:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	i = bQ
	goto j
k:
	am = *(*int32)(unsafe.Add(a, uint32(c+16)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an&4 == 0 {
		ao = an
		G = an & 2
		j = am
		goto l
	}
	bS = *(*int32)(unsafe.Add(a, uint32(am+4)))
	m.StepsLeft = b
	return bS
m:
	if G != 0 {
		k = o
		ar = ao
		T = P
		aY = G
		q = al
		goto q
	}
	aS = 4
	bU = *(*int32)(unsafe.Add(a, uint32(j-aS)))
	H = bU & -4
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	aT = bV & aS
	if aT != 0 {
		r = o
		s = aT
		t = P
		u = G
		v = H
		goto b
	}
	ap = c
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = ap + 44
	aV = ap + 28
	aW = *(*int32)(unsafe.Add(a, uint32(aU)))
	bW = base.B2i32(H != aW)
	if H != aW {
		ap = aV
		goto R
	}
	I = aV
	Q = aU
	R = bW
	S = H
	goto n
o:
	m.StepsLeft = b - 1
	bY = Fn10990(m, o, I, j)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		y = o
		z = c
		A = I
		B = Q
		C = R
		D = S
		E = p
		F = 0
		goto a
	}
	aq = bY
	goto p
r:
	J = ar & 2147418113
	aZ = base.B2i32(J == 858980353)
	if J == 858980353 {
		r = k
		s = J
		t = T
		u = aZ
		v = q
		goto b
	}
	b2 = base.B2i32(J == 1145307137)
	if J == 1145307137 {
		r = k
		s = b2
		t = T
		u = aZ
		v = q
		goto b
	}
	as = j - 4
	K = *(*int32)(unsafe.Add(a, uint32(as)))
	b3 = base.B2i32(K == 0)
	if K == 0 {
		r = k
		s = K
		t = as
		u = b3
		v = q
		goto b
	}
	U = K
	V = as
	W = K&3 - 1
	goto s
t:
	switch W {
	case 0, 2:
	default:
		at = U
		a2 = W
		goto x
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[76]))
	X = U & -4
	Y = b5
	goto u
v:
	m.StepsLeft = b - 1
	b7 = Fn10741(m, k, X, Y, 0)
	a = m.M
	b = m.StepsLeft
	a0 = 1
	b8 = m.G1
	if b8 == a0 {
		y = k
		z = c
		A = X
		B = V
		C = Y
		D = q
		E = p
		F = a0
		goto a
	}
	a1 = b7
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(V))) = at
	goto z
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	a4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Z = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = Z & 128
	if a5 == 0 {
		goto S
	}
	ba = a5
	ay = 3
	bb = Z
	bc = p
T:
	l = ay + 1
	ad = ba
	e = ay
	w = a3
	az = bb
	ae = bc
	goto B
S:
	au = *(*int32)(unsafe.Add(a, uint32(a3+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(au+8)))
	cb = base.B2i32(Z&2 == 0)
	if Z&2 == 0 {
		ac = aa
		aw = cb
		ax = p
		goto d
	}
	aN = *(*int64)(unsafe.Add(a, uint32(au+16)))
	ab = base.I32_wrap_i64(aN)
	aO = aN & 1
	a6 = base.B2i32(aO == 0)
	if aO == 0 {
		goto U
	}
	a7 = au + 17
V:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	if cc&8192 == 0 {
		ac = aa
		aw = ab
		ax = a6
		goto d
	}
	if aO == 0 {
		goto W
	}
	a8 = base.I32_wrap_i64(int64(uint64(aN)>>40)) & 255
X:
	av = *(*int32)(unsafe.Add(a, uint32((a8-aa)<<2+a4-12)))
	if av&1 != 0 {
		goto Y
	}
	ce = *(*int32)(unsafe.Add(a, uint32(av+16)))
	a9 = ce
Z:
	ac = a9 + aa
	aw = ab
	ax = a6
d:
	ba = ac
	ay = ac + 3
	bb = aw
	bc = ax
	goto T
U:
	a7 = ab
	goto V
W:
	cd = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	a8 = cd
	goto X
Y:
	a9 = int32(uint32(av)>>1) & 7
	goto Z
C:
	m.StepsLeft = b - 1
	cg = Fn5639(m, l, 4)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		y = l
		z = c
		A = ad
		B = e
		C = w
		D = az
		E = ae
		F = 2
		goto a
	}
	n = cg
	goto D
E:
	aA = 0
	cj = m.G1
	if cj == 2 {
		goto aa
	}
	aC = aA
	aD = aA
	aE = 20
ab:
	cr = m.G1
	if cr == 2 {
		goto ac
	}
	bd = aA
ad:
	cy = m.G1
	if cy == 0 {
		goto ae
	}
	af = aC
af:
	cz = m.G1
	be = 0
	if base.B2i32(cz == be)|base.B2i32(bd == be) != 0 {
		goto ag
	}
	bf = af
ah:
	cC = m.G1
	if cC == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cM = m.G1
	if cM == 1 {
		y = l
		z = c
		A = ad
		B = e
		C = w
		D = n
		E = ae
		F = 3
		goto a
	}
	d = bg
	goto F
aa:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 12
	cn = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(aB)))
	cp = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	aC = co
	aD = cp
	aE = cq
	goto ab
aj:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = 0
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = af
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = aE
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 12
	bg = 0
	goto e
ac:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	bd = cx
	goto ad
ae:
	af = aC<<12 | 0 | 26
	goto af
ag:
	m.StepsLeft = b - 1
	cA = Fn5542(m, aD, af, aE)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		goto aj
	}
	bf = cA
	goto ah
ai:
	bg = bf
	goto e
G:
	L = ae
	goto H
I:
	if L != 0 {
		bn = c
		aJ = e
		bo = w
		bp = L
		goto N
	}
	if e == 0 {
		aG = L
		goto f
	}
	ag = e << 2
	if ag == 0 {
		aG = ag
		goto f
	}
	base.MemoryCopy(m, n, j+(1-e)<<2, ag)
	aG = ag
f:
	bh = n + e<<2
	*(*int32)(unsafe.Add(a, uint32(bh))) = d
	bi = c + 16
	cP = *(*int32)(unsafe.Add(a, uint32(bi)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if cQ&128 != 0 {
		goto ak
	}
	aH = w
al:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = aH
	ah = bi
	ai = bh
	x = aH
	aI = aG
	goto J
ak:
	aH = 0
	goto al
K:
	cS = m.G1
	if cS == 2 {
		goto am
	}
	aj = d
an:
	cZ = m.G1
	if cZ == 2 {
		goto ao
	}
	bj = 0
ap:
	c6 = m.G1
	if c6 == 0 {
		goto aq
	}
ar:
	c8 = m.G1
	bk = 0
	if base.B2i32(c8 == bk)|base.B2i32(bj == bk) != 0 {
		goto as
	}
c:
	dk = m.G1
	if dk == 1 {
		y = l
		z = ah
		A = d
		B = ai
		C = x
		D = n
		E = aI
		F = 4
		goto a
	}
	goto L
am:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aj = cY
	goto an
at:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	bl = 4
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + bl
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = aj
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + bl
	goto c
ao:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	bj = c5
	goto ap
aq:
	if x == 0 {
		goto c
	}
	if aj == x {
		goto c
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	if c7&2 == 0 {
		goto c
	}
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5557(m, aj)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto at
	}
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l
	bm = 12
	*(*int32)(unsafe.Add(a, uint32(d+bm))) = n
	N = ai - 4
	*(*int32)(unsafe.Add(a, uint32(d+8))) = N
	*(*int32)(unsafe.Add(a, uint32(ah))) = N
	dm = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = dm | bm
	if O != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	m.StepsLeft = b
	return d
au:
	*(*int32)(unsafe.Add(a, uint32(O-4))) = N | 1
	goto av
O:
	bq = 0
	do = m.G1
	if do == 2 {
		goto aw
	}
	aK = 4
	bs = bq
ax:
	dv = m.G1
	if dv == 2 {
		goto ay
	}
	bt = bq
az:
	dC = m.G1
	if dC == 0 {
		goto aA
	}
	aL = aK
	aM = bs
aB:
	dF = m.G1
	bu = 0
	if base.B2i32(dF == bu)|base.B2i32(bt == bu) != 0 {
		goto aC
	}
aD:
	dH = m.G1
	if dH == 0 {
		goto aE
	}
aF:
	dR = m.G1
	if dR == 1 {
		y = l
		z = bn
		A = d
		B = aJ
		C = bo
		D = n
		E = bp
		F = 5
		goto a
	}
	goto P
aw:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(br)))
	du = *(*int32)(unsafe.Add(a, uint32(br)+4))
	aK = dt
	bs = du
	goto ax
aG:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 0
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aL
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = aM
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 8
	goto aF
ay:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bt = dB
	goto az
aA:
	dD = m.G0
	ak = dD - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak))) = aK
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = aJ
	dE = *(*int32)(unsafe.Add(a, _consts[13]))
	aL = dE
	aM = ak
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn4979(m, aL, 25349411, aM)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		goto aG
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	V = *(*int32)(unsafe.Add(a, _consts[77]))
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
	Fn10088(m, cz)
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
	at = 25208521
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
	cI = 25403579
	if G == 0 {
		av = cI
		goto o
	}
	be = cI
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn5015(m, 25298578, 755, 25209196, 25341829)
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
	eN = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = eN
	eO = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+30)) = uint16(eO)
	aw = g + 4
	goto bh
bi:
	m.StepsLeft = b - 1
	eQ = Fn9416(m, aw)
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
	eU = Fn9390(m, 28506928, ax, bg)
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
	ay = 25208563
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
	cR = 25403579
	if H == 0 {
		aA = cR
		goto q
	}
	bo = cR
	goto by
bz:
	m.StepsLeft = b - 1
	Fn5015(m, 25298578, 755, 25209196, 25341829)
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
	fx = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = fx
	fy = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+30)) = uint16(fy)
	aB = h + 4
	goto bD
bE:
	m.StepsLeft = b - 1
	fA = Fn9416(m, aB)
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
	fE = Fn9390(m, 28506928, aC, bq)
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
	aD = 25208655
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
	c1 = 25403579
	if I == 0 {
		aF = c1
		goto s
	}
	by = c1
	goto bV
bW:
	m.StepsLeft = b - 1
	Fn5015(m, 25298578, 755, 25209196, 25341829)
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
	gh = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = gh
	gi = 0
	*(*uint16)(unsafe.Add(a, uint32(i)+30)) = uint16(gi)
	aG = i + 4
	goto b0
b1:
	m.StepsLeft = b - 1
	gk = Fn9416(m, aG)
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
	gp = Fn9390(m, 28506928, aH, bA)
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
	gD = *(*int32)(unsafe.Add(a, _consts[78]))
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
	aI = 25208607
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
	c9 = 25403579
	if J == 0 {
		aK = c9
		goto u
	}
	bK = c9
	goto cf
cg:
	m.StepsLeft = b - 1
	Fn5015(m, 25298578, 755, 25209196, 25341829)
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
	g3 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g3
	g4 = 0
	*(*uint16)(unsafe.Add(a, uint32(j)+30)) = uint16(g4)
	aL = j + 4
	goto ck
cl:
	m.StepsLeft = b - 1
	g6 = Fn9416(m, aL)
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
	ha = Fn9390(m, 28506928, aM, bM)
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
	aN = 25208710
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
	dl = 25403579
	if K == 0 {
		aP = dl
		goto w
	}
	bX = dl
	goto cz
cA:
	m.StepsLeft = b - 1
	Fn5015(m, 25298578, 755, 25209196, 25341829)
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
	hL = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = hL
	hM = 0
	*(*uint16)(unsafe.Add(a, uint32(k)+30)) = uint16(hM)
	aQ = k + 4
	goto cE
cF:
	m.StepsLeft = b - 1
	hO = Fn9416(m, aQ)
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
	hS = Fn9390(m, 28506928, aR, bZ)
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
	h6 = *(*int32)(unsafe.Add(a, _consts[77]))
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
	ir = *(*int32)(unsafe.Add(a, _consts[50]))
	aV = ir
	goto cR
cS:
	m.StepsLeft = b - 1
	it = Fn3907(m, aV, N)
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
	Fn3911(m, z, 0, N, aU, z)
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
	iM = Fn5040(m, L, ar, y, ac, B)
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
	i8 = *(*int32)(unsafe.Add(a, _consts[78]))
	aZ = i8
	goto c7
c8:
	m.StepsLeft = b - 1
	ja = Fn7530(m, aZ)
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
	jd = *(*int32)(unsafe.Add(a, _consts[79]))
	T = jd
	goto db
dc:
	m.StepsLeft = b - 1
	jf = Fn5038(m, T, ae, aX, aY)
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
	ji = Fn10599(m, D, 3601, a0)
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
	jl = Fn10599(m, D, 3537, 2)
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
	jo = Fn5039(m, D, aX, aY)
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
	Fn10982(m)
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
	Fn5174(m, ch, 6, 10)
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
	ka = *(*int32)(unsafe.Add(a, _consts[13]))
	a2 = ka
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4979(m, a2, 25235186, 0)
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
	kf = *(*int32)(unsafe.Add(a, _consts[13]))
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
		ap = 28505444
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
	dI = 28506972
dD:
	ap = dI
	goto c
dB:
	ap = 28505440
	goto c
dA:
	ap = 28505436
	goto c
dC:
	dI = 28505372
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
	Fn4979(m, a5, 25234874, O)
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
	kD = Fn5525(m)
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
	Fn10730(m, P, a8)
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
	Fn5009(m, 25328707, 0)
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
	Fn10731(m, P, 6)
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
func Fn11880(m *base.Module, l0 int32) int32 {
	var b, a int32
	b = 1
	switch l0 - 27 {
	case 0, 5, 24, 49, 53, 58, 61, 90, 97, 103, 105, 109, 116, 117, 120, 122, 129, 130, 132, 133, 135, 167, 187, 238, 242:
		a = b
		goto a
	case 1, 2, 3, 4, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 50, 51, 52, 54, 55, 56, 57, 59, 60, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 91, 92, 93, 94, 95, 96, 98, 99, 100, 101, 102, 104, 106, 107, 108, 110, 111, 112, 113, 114, 115, 118, 119, 121, 123, 124, 125, 126, 127, 128, 131, 134, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 185, 186, 188, 189, 190, 191, 192, 193, 194, 195, 196, 197, 198, 199, 200, 201, 202, 203, 204, 205, 206, 207, 208, 209, 210, 211, 212, 213, 214, 215, 216, 217, 218, 219, 220, 221, 222, 223, 224, 225, 226, 227, 228, 229, 230, 231, 232, 233, 234, 235, 236, 237, 239, 240, 241:
		goto b
	default:
	}
	if l0 == 295 {
		a = b
		goto a
	}
b:
	a = 0
a:
	return a
}
func Fn12122(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, bF, bG, bH, bI, bJ, f, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, H, ay, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bW int32
	var bX, bY, bZ, b0, b1, b2, p, b3, O, t, b4, P, az, b5, aA, b6 int32
	var aB, aC, bb, bc, bd, be, Q, R, q, g, c, S, T, d, U, V int32
	var I, W, b7, aD, b8, aE, bf, bg, J, aF, aG, b9, K, r, u, ca int32
	var bh, v, bi, X, bj, j, L, cb, bk, bl, bm, bn, cc, Y, aH, aI int32
	var aJ, aK, aL, cd, bo, ce, cf, Z, l, bp, n, e, o, cg, aa, ch int32
	var bq, br, ci, ab, aM, cj, bs, ck, cl, s, bt, cm, cn, w, bu, co int32
	var cp, cq, cr, aN, bv, cs, ac, aO, ct, cu, cv, ad, aP, aQ, aR, aS int32
	var aT, cw, ae, cx, bw, bx, by, aU, cy, cz, af, ag, ah, aV, cA, cB int32
	var cC, bz, aW, aX, bA, cD, bB, ai, aj, ak, al, am, an, ao, N, ap int32
	var cE, cF, cG, bC, aq, ar, bD, bE, as, k, at, au, av, cH, aY, aw int32
	var cI, ax, aZ, cJ, a0, cK, x, y, z, A, B, C, D, E, F, G int32
	var cL, cM, cN, cO, cP, cQ, h, cR, cS, cT int32
	i = 0
	bF = m.G1
	if bF == 2 {
		goto h
	}
	H = l0
	ay = l1
	a1 = i
	a2 = i
	a3 = i
	a4 = i
	a5 = i
	a6 = i
	a7 = i
	a8 = i
	a9 = i
	ba = i
i:
	bW = m.G1
	if bW == 2 {
		goto j
	}
	p = i
k:
	b3 = m.G1
	if b3 == 0 {
		goto l
	}
	bb = a1
	bc = a2
	bd = a4
	be = a7
	Q = a9
	R = ba
m:
	q = H
	g = ay
	c = bb
	S = bc
	T = a3
	d = bd
	U = a5
	V = a6
	I = be
	W = a8
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = m.G1
	if b7 == 0 {
		goto n
	}
	bg = S
	J = T
	aF = U
	aG = W
o:
	b9 = m.G1
	if b9 == 0 {
		goto p
	}
	Y = q
	aH = bg
	aI = J
	aJ = aF
	aK = V
	aL = aG
q:
	cd = m.G1
	bo = 0
	if base.B2i32(cd == bo)|base.B2i32(p == bo) != 0 {
		goto r
	}
s:
	cf = m.G1
	if cf == 0 {
		goto t
	}
	Z = Y
	l = aH
	bp = aI
	n = aJ
	e = aK
	o = aL
u:
	cg = m.G1
	if cg != 0 {
		goto v
	}
	aa = base.B2i32(1114111 < uint32(e))
w:
	ch = m.G1
	if ch == 0 {
		goto x
	}
	ab = Z
	aM = aa
y:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(p == 1) != 0 {
		goto z
	}
A:
	cl = m.G1
	if cl == 0 {
		goto B
	}
	s = ab
	bt = aM
C:
	cm = m.G1
	cn = m.G1
	if cn != 0 {
		goto D
	}
	w = base.B2i32(127 < uint32(e))
E:
	if w != 0 {
		goto F
	}
	bu = 1
G:
	if bu != 0 {
		goto H
	}
I:
	cr = m.G1
	if cr == 0 {
		goto J
	}
	ac = s
	aO = w
K:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(p == 3) != 0 {
		goto L
	}
M:
	cv = m.G1
	if cv == 0 {
		goto N
	}
	ad = ac
	aP = l
	aQ = aO
	aR = n
	aS = e
	aT = o
O:
	cw = m.G1
	if cw != 0 {
		goto P
	}
	ae = base.B2i32(c == d) | I
Q:
	cx = m.G1
	if cx == 0 {
		goto R
	}
	af = ad
	ag = g
	ah = c
	aV = ae
S:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(p == 4) != 0 {
		goto T
	}
U:
	cC = m.G1
	if cC == 0 {
		goto V
	}
	bz = af
	aW = ag
	aX = ah
	bA = aV
W:
	cD = m.G1
	if cD == 0 {
		goto X
	}
	ai = bz
	aj = aW
	ak = aX
	al = aP
	am = aQ
	an = bA
	ao = aR
	N = aS
	ap = aT
c:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(p == 5) != 0 {
		goto Y
	}
	bC = am
Z:
	aq = ai
	ar = aj
	bD = ak
	bE = al
	as = bC
	k = an
	at = ao
	au = N
	av = ap
aa:
	cH = m.G1
	if cH == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 48
	bJ = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = bK
	ay = bV
	a1 = bL
	a2 = bM
	a3 = bO
	a4 = bN
	a5 = bP
	a6 = bQ
	a7 = bR
	a8 = bS
	a9 = bT
	ba = bU
	goto i
a:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = G
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = E
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = R
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 48
	m.StepsLeft = b
	return 0
j:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	p = b2
	goto k
l:
	O = *(*int32)(unsafe.Add(a, uint32(ay)))
	t = *(*int32)(unsafe.Add(a, uint32(H+4)))
	b4 = base.B2i32(uint32(t) <= uint32(O))
	if uint32(t) <= uint32(O) {
		aB = O
		aC = b4
		goto d
	}
	P = O
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if 5 <= uint32(az-9) {
		goto ad
	}
ae:
	aA = P + 1
	b6 = base.B2i32(t != aA)
	if t != aA {
		P = aA
		goto ac
	}
	aB = t
	aC = b6
d:
	bb = aB
	bc = aC
	bd = t
	be = 1
	Q = H + 20
	R = H + 12
	goto m
ad:
	b5 = base.B2i32(az != 32)
	if az != 32 {
		aB = P
		aC = b5
		goto d
	}
	goto ae
n:
	aD = d - c
	b8 = base.B2i32(uint32(d) < uint32(aD))
	aE = 0
	if uint32(d) < uint32(aD) {
		goto af
	}
	bf = aD
ag:
	bg = b8
	J = bf
	aF = aE
	aG = aE
	goto o
af:
	bf = aE
	goto ag
p:
	K = aF
	r = aG
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = r + 1
	ca = base.B2i32(u == 0)
	if u == 0 {
		bl = r
		bm = J
		bn = ca
		goto ai
	}
	bh = base.B2i32(r != J)
	if bh == 0 {
		goto aj
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+r))))
	bi = v - 48
	if uint32(bi&255) <= 9 {
		X = bi
		goto e
	}
	if uint32((v-97)&255) <= 5 {
		goto ak
	}
	if 5 < uint32((v-65)&255) {
		j = r
		L = v
		goto f
	}
	X = v - 55
e:
	bj = K<<4 + X
	if uint32(X) < 16 {
		K = bj
		r = u
		goto ah
	}
	j = r
	L = bj
f:
	cb = base.B2i32(j == 0)
	if j == 0 {
		ad = q
		aP = j
		aQ = cb
		aR = L
		aS = K
		aT = u
		goto O
	}
	bk = base.B2i32(uint32(j) < 7)
	if uint32(j) < 7 {
		Z = q
		l = j
		bp = bk
		n = L
		e = K
		o = u
		goto u
	}
	bl = j
	bm = bk
	bn = L
ai:
	cc = *(*int32)(unsafe.Add(a, uint32(q)))
	Y = cc
	aH = bl
	aI = bm
	aJ = bn
	aK = K
	aL = u
	goto q
aj:
	j = J
	L = bh
	goto f
ak:
	X = v - 87
	goto e
r:
	m.StepsLeft = b - 1
	Fn12110(m, Y, 251)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		x = Y
		y = g
		z = c
		A = aH
		B = aI
		C = d
		D = aJ
		E = aK
		F = aL
		G = 0
		goto a
	}
	goto s
t:
	m.StepsLeft = b
	return 0
v:
	aa = bp
	goto w
x:
	if aa == 0 {
		goto al
	}
	br = aa
am:
	ci = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = ci
	aM = br
	goto y
al:
	bq = base.B2i32(e&-2048 != 55296)
	if e&-2048 != 55296 {
		s = Z
		bt = bq
		goto C
	}
	br = bq
	goto am
z:
	m.StepsLeft = b - 1
	Fn12110(m, ab, 251)
	a = m.M
	b = m.StepsLeft
	bs = 1
	ck = m.G1
	if ck == bs {
		x = ab
		y = g
		z = c
		A = l
		B = aM
		C = d
		D = n
		E = e
		F = o
		G = bs
		goto a
	}
	goto A
B:
	m.StepsLeft = b
	return 0
D:
	w = bt
	goto E
F:
	bu = cm
	goto G
H:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(p == 2) != 0 {
		goto an
	}
ao:
	cq = m.G1
	if cq == 0 {
		aq = s
		ar = g
		bD = c
		bE = l
		as = w
		k = d
		at = n
		au = e
		av = o
		goto aa
	}
	goto I
an:
	m.StepsLeft = b - 1
	Fn11518(m, Q, e)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		x = s
		y = g
		z = c
		A = l
		B = w
		C = d
		D = n
		E = e
		F = o
		G = 2
		goto a
	}
	goto ao
J:
	aN = *(*int32)(unsafe.Add(a, uint32(R)))
	if aN == 0 {
		goto ap
	}
	bv = base.B2i32(aN == 27878864)
	if aN == 27878864 {
		ai = s
		aj = g
		ak = c
		al = l
		am = bv
		an = d
		ao = n
		N = e
		ap = o
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(s)))
	ac = cs
	aO = bv
	goto K
ap:
	*(*int32)(unsafe.Add(a, uint32(R))) = 27878864
	ai = s
	aj = g
	ak = c
	al = l
	am = w
	an = d
	ao = n
	N = e
	ap = o
	goto c
L:
	m.StepsLeft = b - 1
	Fn12110(m, ac, 257)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		x = ac
		y = g
		z = c
		A = l
		B = aO
		C = d
		D = n
		E = e
		F = o
		G = 3
		goto a
	}
	goto M
N:
	m.StepsLeft = b
	return 0
P:
	ae = d
	goto Q
R:
	if ae == 0 {
		goto aq
	}
	by = ae
ar:
	aU = *(*int32)(unsafe.Add(a, uint32(ad)))
	cy = *(*int32)(unsafe.Add(a, uint32(aU+20)))
	cz = *(*int32)(unsafe.Add(a, uint32(aU+24)))
	af = cz
	ag = cy
	ah = aU
	aV = by
	goto S
aq:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bx = base.B2i32(bw == 125)
	if bw == 125 {
		bz = ad
		aW = g
		aX = c
		bA = bx
		goto W
	}
	by = bx
	goto ar
T:
	m.StepsLeft = b - 1
	Fn12115(m, ah, ag, af, 25175474, 20)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		x = af
		y = ag
		z = ah
		A = aP
		B = aQ
		C = aV
		D = aR
		E = aS
		F = aT
		G = 4
		goto a
	}
	goto U
V:
	m.StepsLeft = b
	return 0
X:
	bB = 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX + bB
	m.StepsLeft = b
	return bB
Y:
	m.StepsLeft = b - 1
	cF = Fn11528(m, Q, N)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		x = ai
		y = aj
		z = ak
		A = al
		B = am
		C = an
		D = ao
		E = N
		F = ap
		G = 5
		goto a
	}
	bC = cF
	goto Z
ab:
	aY = 0
	aw = bD + bE
	cI = base.B2i32(uint32(k) <= uint32(aw))
	if uint32(k) <= uint32(aw) {
		q = aq
		g = ar
		c = aw
		S = cI
		T = as
		d = k
		U = at
		V = au
		I = aY
		W = av
		goto b
	}
	ax = aw
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if 5 <= uint32(aZ-9) {
		goto at
	}
g:
	a0 = ax + 1
	cK = base.B2i32(uint32(a0) < uint32(k))
	if uint32(a0) < uint32(k) {
		ax = a0
		goto as
	}
	q = aq
	g = ar
	c = k
	S = cK
	T = as
	d = k
	U = at
	V = au
	I = aY
	W = av
	goto b
at:
	cJ = base.B2i32(aZ != 32)
	if aZ != 32 {
		q = aq
		g = ar
		c = ax
		S = cJ
		T = as
		d = k
		U = at
		V = au
		I = aY
		W = av
		goto b
	}
	goto g
	goto g
}
