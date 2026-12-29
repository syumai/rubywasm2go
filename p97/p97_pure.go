package p97

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p87"
	"unsafe"
)

func Fn359(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bR, bS, bT, bU, bV, v, bW, bX, bY, bZ, b0, b1, w, aP, ah int32
	var q, aQ, r, b2, b3, b4, b5, b6, b7, b8, d, b9, ca, aR, cb, K int32
	var c, cc, aS, cd, ce, n, cf, s, cg, L, ch, ci, aT, N, cj, aU int32
	var ck, cl, cm, cn, co, ai, cp, cq, cr, O, aj, aV, cs, ct, cu, cv int32
	var cw, cx, cy, aW, cz, cA, ak, cB, aX, cC, cD, aY, cE, cF, cG, cH int32
	var cI, cJ, cK, al, cL, cM, cN, aZ, a0, cO, am, cP, an, E, cQ, F int32
	var cR, a1, cS, cT, G, cU, cV, a2, cW, cX, P, cY, a3, cZ, c0, c1 int32
	var c2, c3, ao, c4, c5, c6, Q, ap, a4, c7, c8, c9, da, db, dc, dd int32
	var a5, de, df, aq, dg, a6, dh, di, a7, dj, dk, dl, dm, dn, do, dp int32
	var ar, dq, dr, ds, a8, dt, as, du, e, x, dv, a9, at, y, H, dw int32
	var dx, ba, au, bb, dy, bc, I, bd, be, av, bf, aw, ax, ay, bg, bh int32
	var bi, bj, R, S, T, dz, bk, dA, dB, dC, dD, dE, az, dF, dG, dH int32
	var U, aA, bl, dI, dJ, dK, dL, dM, dN, dO, bm, dP, dQ, aB, dR, bn int32
	var dS, dT, bo, dU, dV, dW, dX, dY, dZ, d0, aC, d1, d2, d3, bp, d4 int32
	var aD, d5, V, d6, bq, d7, d8, br, d9, ea, bs, bt, l, aE, z, eb int32
	var aF, W, ec, A, ed, B, bu, bv, bw, bx, p, X, by, bz, ee, bA int32
	var ef, bB, eg, Y, Z, aa, eh, bC, ei, ej, aG, ek, bD, ab, o, t int32
	var el, ac, em, en, ad, eo, bE, ep, eq, er, es, et, aH, eu, ev, ew int32
	var ae, aI, bF, ex, ey, ez, eA, eB, eC, eD, bG, eE, eF, aJ, eG, bH int32
	var eH, eI, bI, eJ, eK, eL, eM, eN, eO, eP, aK, eQ, eR, eS, bJ, eT int32
	var aL, eU, bK, eV, eW, J, eX, bL, eY, eZ, e0, aM, e1, af, e2, e3 int32
	var ag, e4, bM, e5, e6, bN, aN, bO, e7, aO, e8, bP, e9, fa, bQ, C int32
	var fb, f, g, h, i, j, k, fc, fd, fe, ff, fg, fh, D, fi, fj int32
	var fk int32
	u = 0
	bR = m.G1
	if bR == 2 {
		goto j
	}
	w = l0
	aP = u
	ah = u
	q = u
	aQ = u
	r = u
k:
	b2 = m.G1
	if b2 == 2 {
		goto l
	}
	d = u
m:
	b9 = m.G1
	if b9 == 0 {
		goto n
	}
	K = aP
	c = aQ
o:
	cc = m.G1
	aS = 0
	if base.B2i32(cc == aS)|base.B2i32(d == aS) != 0 {
		goto p
	}
	n = ah
q:
	cf = m.G1
	if cf != 0 {
		goto r
	}
	s = K & 128
s:
	cg = m.G1
	if cg == 0 {
		goto t
	}
	L = w
u:
	ch = m.G1
	if ch == 0 {
		goto v
	}
	N = L
w:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	am = n
y:
	cP = m.G1
	if cP == 0 {
		C = am
		goto b
	}
	an = N
	E = am
e:
	cQ = m.G1
	if cQ == 0 {
		goto z
	}
	F = an
A:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	G = E
C:
	cU = m.G1
	if cU == 0 {
		goto D
	}
E:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
	P = F
G:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(d == 4) != 0 {
		goto H
	}
	as = G
I:
	du = m.G1
	if du == 0 {
		C = as
		goto b
	}
	e = P
	x = as
J:
	dv = m.G1
	if dv == 0 {
		goto K
	}
	at = s
	y = q
	H = r
L:
	dw = m.G1
	if dw == 0 {
		goto M
	}
	R = at
	S = y
	T = H
N:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(d == 5) != 0 {
		goto O
	}
	aD = R
P:
	d5 = m.G1
	if d5 == 0 {
		goto Q
	}
	V = aD
R:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 6) != 0 {
		goto S
	}
	br = x
T:
	d9 = m.G1
	if d9 == 0 {
		goto U
	}
	bs = S
V:
	bt = V
	l = br
	aE = bs
	z = T
W:
	eb = m.G1
	if eb == 0 {
		goto X
	}
	aF = bt
	W = aE
Y:
	ec = m.G1
	if ec == 0 {
		goto Z
	}
	Y = e
	Z = aF
	aa = W
aa:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(d == 7) != 0 {
		goto ab
	}
	aG = Y
ac:
	ek = m.G1
	if aG != 0 {
		goto ad
	}
	bD = 1
ae:
	if bD == 0 {
		C = l
		goto b
	}
	ab = aG
	o = Z
	t = aa
c:
	el = m.G1
	if el != 0 {
		goto af
	}
	ac = base.B2i32(o&1 == 0)
ag:
	em = m.G1
	if em == 0 {
		goto ah
	}
	ad = ac
ai:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(d == 8) != 0 {
		goto aj
	}
	aL = ad
ak:
	eU = m.G1
	if eU == 0 {
		aN = aL
		bO = t
		goto al
	}
	bK = aL
am:
	eV = m.G1
	if eV == 0 {
		goto an
	}
	J = bK
ao:
	eX = m.G1
	if J != 0 {
		goto ap
	}
	bL = 1
aq:
	if bL != 0 {
		goto ar
	}
	af = J
as:
	e2 = m.G1
	if e2 == 0 {
		goto at
	}
	ag = t
au:
	e4 = m.G1
	if base.B2i32(e4 == 0)|base.B2i32(d == 10) != 0 {
		goto av
	}
	bN = af
aw:
	aN = bN
	bO = ag
al:
	e7 = m.G1
	if e7 == 0 {
		goto ax
	}
	aO = aN
ay:
	e8 = m.G1
	if base.B2i32(e8 == 0)|base.B2i32(d == 11) != 0 {
		goto az
	}
	bQ = l
aA:
	C = bQ
b:
	fb = m.G1
	if fb == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 24
	bV = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = *(*int32)(unsafe.Add(a, uint32(v)))
	bX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	w = bW
	aP = bX
	ah = b1
	q = bY
	aQ = bZ
	r = b0
	goto k
a:
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fd))) = k
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 4
	fh = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = j
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 24
	m.StepsLeft = b
	return 0
l:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	d = b8
	goto m
n:
	ca = m.G0
	aR = ca - 96
	m.G0 = aR
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	K = cb
	c = aR
	goto o
p:
	m.StepsLeft = b - 1
	cd = Fn360(m, w)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		f = w
		g = K
		h = ah
		i = q
		j = r
		k = 0
		goto a
	}
	n = cd
	goto q
r:
	s = K
	goto s
t:
	if s != 0 {
		e = w
		x = n
		goto J
	}
	L = base.B2i32(n&1 == 0)
	goto u
v:
	if L != 0 {
		an = L
		E = n
		goto e
	}
	ci = base.B2i32(1073741822 < uint32(n>>1+536870911))
	if 1073741822 < uint32(n>>1+536870911) {
		an = ci
		E = n
		goto e
	}
	aT = 1
	N = n<<(uint(aT)%32)&-4 - aT
	goto w
x:
	aU = 0
	ck = m.G1
	if ck == 2 {
		goto aC
	}
	O = N
	aj = 5
	aV = aU
aD:
	cs = m.G1
	if cs == 2 {
		goto aE
	}
	aW = aU
aF:
	cz = m.G1
	if cz == 0 {
		goto aG
	}
	ak = aV
aH:
	cB = m.G1
	aX = 0
	if base.B2i32(cB == aX)|base.B2i32(aW == aX) != 0 {
		goto aI
	}
	aY = O
aJ:
	cE = m.G1
	if cE == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	a0 = 1
	cO = m.G1
	if cO == a0 {
		f = N
		g = s
		h = n
		i = q
		j = r
		k = a0
		goto a
	}
	am = aZ
	goto y
aC:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 12
	co = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(co)))
	cp = *(*int32)(unsafe.Add(a, uint32(ai)))
	cq = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	O = cp
	aj = cq
	aV = cr
	goto aD
aL:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(al))) = O
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = ak
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	aZ = 0
	goto f
aE:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	aW = cy
	goto aF
aG:
	cA = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = cA
	goto aH
aI:
	m.StepsLeft = b - 1
	cC = Fn6869(m, ak, O, aj)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto aL
	}
	aY = cC
	goto aJ
aK:
	aZ = aY
	goto f
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 5
	F = c + 16
	goto A
B:
	a1 = 1
	m.StepsLeft = b - 1
	cS = Fn8624(m, E, 42, a1, F)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == a1 {
		f = F
		g = s
		h = E
		i = q
		j = r
		k = 2
		goto a
	}
	G = cS
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c))) = 3
	goto E
F:
	a2 = 1
	m.StepsLeft = b - 1
	cW = Fn8624(m, G, 45, a2, c)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == a2 {
		f = F
		g = s
		h = G
		i = q
		j = r
		k = 3
		goto a
	}
	P = cW
	goto G
H:
	a3 = 0
	cZ = m.G1
	if cZ == 2 {
		goto aM
	}
	Q = P
	ap = 5
	a4 = a3
aN:
	c7 = m.G1
	if c7 == 2 {
		goto aO
	}
	a5 = a3
aP:
	de = m.G1
	if de == 0 {
		goto aQ
	}
	aq = a4
aR:
	dg = m.G1
	a6 = 0
	if base.B2i32(dg == a6)|base.B2i32(a5 == a6) != 0 {
		goto aS
	}
	a7 = Q
aT:
	dj = m.G1
	if dj == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dt = m.G1
	if dt == 1 {
		f = P
		g = s
		h = G
		i = q
		j = r
		k = 4
		goto a
	}
	as = a8
	goto I
aM:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 12
	c3 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(c3)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	Q = c4
	ap = c5
	a4 = c6
	goto aN
aV:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = Q
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aq
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	a8 = 0
	goto g
aO:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	a5 = dd
	goto aP
aQ:
	df = *(*int32)(unsafe.Add(a, _consts[1]))
	aq = df
	goto aR
aS:
	m.StepsLeft = b - 1
	dh = Fn6869(m, aq, Q, ap)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto aV
	}
	a7 = dh
	goto aT
aU:
	a8 = a7
	goto g
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	at = -43200
	y = a9
	H = base.B2i32(a9&128 == 0)
	goto L
M:
	if H == 0 {
		goto aW
	}
	bg = at
	bh = y
	bi = H
aX:
	bj = 1
	R = bg<<(uint(bj)%32) | bj
	S = bh
	T = bi
	goto N
aW:
	if y&2 != 0 {
		goto aY
	}
	ba = y | 2
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	au = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bb = 63
	dy = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bc = au&bb - dy + int32(uint32(au)>>12)&31*3600
	I = bc + int32(uint32(au)>>6)&bb*60
	bd = 86400
	if 86399 < uint32(I) {
		goto aZ
	}
	be = I
a0:
	if I < 0 {
		goto a1
	}
	av = be
a2:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = av
	bf = av
	aw = ba
	ax = bc
a3:
	ay = bf - 43200
	if ay == 0 {
		bt = ay
		l = x
		aE = aw
		z = ax
		goto W
	}
	bg = ay
	bh = aw
	bi = ax
	goto aX
aY:
	dx = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bf = dx
	aw = y
	ax = H
	goto a3
aZ:
	be = I - bd
	goto a0
a1:
	av = I + bd
	goto a2
O:
	bk = 0
	dA = m.G1
	if dA == 2 {
		goto a4
	}
	U = R
	aA = 172801
	bl = bk
a5:
	dI = m.G1
	if dI == 2 {
		goto a6
	}
	bm = bk
a7:
	dP = m.G1
	if dP == 0 {
		goto a8
	}
	aB = bl
a9:
	dR = m.G1
	bn = 0
	if base.B2i32(dR == bn)|base.B2i32(bm == bn) != 0 {
		goto ba
	}
	bo = U
bb:
	dU = m.G1
	if dU == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d4 = m.G1
	if d4 == 1 {
		f = e
		g = R
		h = x
		i = S
		j = T
		k = 5
		goto a
	}
	aD = bp
	goto P
a4:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 12
	dE = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(az)))
	dG = *(*int32)(unsafe.Add(a, uint32(az)+4))
	dH = *(*int32)(unsafe.Add(a, uint32(az)+8))
	U = dF
	aA = dG
	bl = dH
	goto a5
bd:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = U
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aB
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 12
	bp = 0
	goto h
a6:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bm = dO
	goto a7
a8:
	dQ = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = dQ
	goto a9
ba:
	m.StepsLeft = b - 1
	dS = Fn6869(m, aB, U, aA)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		goto bd
	}
	bo = dS
	goto bb
bc:
	bp = bo
	goto h
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = aD
	V = c + 80
	goto R
S:
	bq = 1
	m.StepsLeft = b - 1
	d7 = Fn8624(m, x, 43, bq, V)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == bq {
		f = e
		g = V
		h = x
		i = S
		j = T
		k = 6
		goto a
	}
	br = d7
	goto T
U:
	ea = *(*int32)(unsafe.Add(a, uint32(e)))
	bs = ea
	goto V
X:
	aF = 1
	W = base.B2i32(aE&128 == 0)
	goto Y
Z:
	if W != 0 {
		B = aF
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if A == 0 {
		B = A
		goto d
	}
	if A&3 != 0 {
		B = A
		goto d
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)))
	p = A
	X = W
	by = ed & 31
be:
	bz = by - 10
	switch bz {
	case 0:
		ab = bz
		o = p
		t = X
		goto c
	default:
		bB = p
	case 5:
		goto bf
	case 11:
		goto bg
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 1
	eg = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = eg
	Z = bB
	aa = c - -64
	goto aa
bf:
	bA = *(*int32)(unsafe.Add(a, uint32(p+12)))
	ef = base.B2i32(bA != 1)
	if bA != 1 {
		ab = ef
		o = p
		t = X
		goto c
	}
	C = l
	goto b
bg:
	ee = base.B2i32(2 <= uint32(p))
	if 2 <= uint32(p) {
		ab = ee
		o = p
		t = X
		goto c
	}
	C = l
	goto b
d:
	bu = base.I32_rotl(B, int32(31))
	bv = base.B2i32(5 < uint32(bu))
	bw = 1
	if bw<<(uint(bu)%32)&43 != 0 {
		goto bi
	}
	bx = bw
bj:
	if bx == 0 {
		bB = B
		goto bh
	}
	p = B
	X = bv
	by = B&1 | 20
	goto be
bi:
	bx = bv
	goto bj
ab:
	bC = 1
	m.StepsLeft = b - 1
	ei = Fn8624(m, Z, Y, bC, aa)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == bC {
		f = Y
		g = Z
		h = l
		i = aa
		j = z
		k = 7
		goto a
	}
	aG = ei
	goto ac
ad:
	bD = ek
	goto ae
af:
	ac = ab
	goto ag
ah:
	if ac != 0 {
		bK = ac
		goto am
	}
	en = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = en
	goto ai
aj:
	bE = 0
	ep = m.G1
	if ep == 2 {
		goto bk
	}
	ae = o
	aI = ad
	bF = bE
bl:
	ex = m.G1
	if ex == 2 {
		goto bm
	}
	bG = bE
bn:
	eE = m.G1
	if eE == 0 {
		goto bo
	}
	aJ = bF
bp:
	eG = m.G1
	bH = 0
	if base.B2i32(eG == bH)|base.B2i32(bG == bH) != 0 {
		goto bq
	}
	bI = ae
br:
	eJ = m.G1
	if eJ == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eT = m.G1
	if eT == 1 {
		f = ad
		g = o
		h = l
		i = t
		j = z
		k = 8
		goto a
	}
	aL = bJ
	goto ak
bk:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 12
	et = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(aH)))
	ev = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	ae = eu
	aI = ev
	bF = ew
	goto bl
bt:
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = 0
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 4
	eP = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ae
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(aK)+8)) = aJ
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 12
	bJ = 0
	goto i
bm:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	bG = eD
	goto bn
bo:
	eF = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = eF
	goto bp
bq:
	m.StepsLeft = b - 1
	eH = Fn6869(m, aJ, ae, aI)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		goto bt
	}
	bI = eH
	goto br
bs:
	bJ = bI
	goto i
an:
	eW = *(*int32)(unsafe.Add(a, _consts[3]))
	J = eW
	goto ao
ap:
	bL = eX
	goto aq
ar:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(d == 9) != 0 {
		goto bu
	}
	aM = J
bv:
	e1 = m.G1
	if e1 == 0 {
		goto bw
	}
bx:
	af = aM
	goto as
bu:
	m.StepsLeft = b - 1
	eZ = Fn7938(m, 16835239, 3)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		f = J
		g = o
		h = l
		i = t
		j = z
		k = 9
		goto a
	}
	aM = eZ
	goto bv
bw:
	*(*int32)(unsafe.Add(a, _consts[3])) = aM
	goto bx
at:
	e3 = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e3
	ag = c + 48
	goto au
av:
	bM = 1
	m.StepsLeft = b - 1
	e5 = Fn8624(m, o, af, bM, ag)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == bM {
		f = af
		g = o
		h = l
		i = ag
		j = z
		k = 10
		goto a
	}
	bN = e5
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aN
	aO = c + 32
	goto ay
az:
	bP = 1
	m.StepsLeft = b - 1
	e9 = Fn8624(m, l, 43, bP, aO)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == bP {
		f = aO
		g = o
		h = l
		i = bO
		j = z
		k = 11
		goto a
	}
	bQ = e9
	goto aA
aB:
	m.G0 = c + 96
	m.StepsLeft = b
	return C
}
func Fn1062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, dm, dn, do, dp, dq, z, dr, ds, dt, du, dv, dw, i, j, k int32
	var bO, bP, ab, dx, dy, dz, dA, dB, dC, dD, c, dE, dF, bQ, L, q int32
	var dG, aW, aX, N, s, dH, bR, aY, dI, bS, dJ, dK, ac, dL, dM, dN int32
	var dO, dP, ad, dQ, dR, dS, dT, t, A, O, bT, dU, dV, dW, dX, dY int32
	var dZ, d0, aZ, d1, B, d2, d3, bU, bV, bW, ae, af, d4, a0, bX, d5 int32
	var bY, d6, d7, d8, bZ, d9, b0, ag, ah, ea, eb, a1, ec, b1, ed, ee int32
	var b2, b3, b4, b5, ef, eg, eh, ei, ej, ek, ai, el, em, en, b6, b7 int32
	var eo, w, ep, eq, er, es, et, eu, b8, a2, b9, ev, ew, P, l, ex int32
	var ca, ey, a3, ez, eA, eB, eC, eD, cb, eE, eF, C, cc, eG, eH, eI int32
	var eJ, eK, eL, eM, a4, eN, cd, aj, ce, eO, ak, eP, cf, eQ, eR, a5 int32
	var eS, Q, cg, eT, eU, a6, eV, eW, ch, eX, ci, eY, cj, ck, cl, eZ int32
	var e0, e1, e2, e3, e4, cm, e5, e6, e7, a7, e8, al, e9, cn, x, a8 int32
	var fa, co, a9, cp, cq, o, R, u, fb, cr, fc, ba, fd, fe, ff, fg int32
	var fh, cs, fi, fj, ct, cu, fk, fl, fm, fn, fo, fp, fq, cv, fr, fs int32
	var am, ft, bb, cw, fu, fv, bc, bd, an, fw, cx, fx, fy, be, fz, cy int32
	var fA, fB, cz, ao, fC, fD, fE, fF, fG, fH, fI, cA, fJ, fK, fL, bf int32
	var fM, bg, fN, bh, fO, fP, fQ, S, fR, cB, fS, cC, cD, fT, fU, fV int32
	var fW, fX, bi, fY, fZ, f0, ap, bj, cE, f1, f2, f3, f4, f5, f6, f7 int32
	var cF, f8, f9, bk, ga, cG, cH, gb, gc, cI, gd, ge, gf, gg, gh, gi int32
	var gj, bl, gk, gl, gm, cJ, gn, aq, gp, bm, gq, gr, gs, gt, gu, bn int32
	var gv, gw, gx, bo, r, cK, gy, gz, gA, gB, gC, gD, gE, bp, gF, gG int32
	var bq, cL, ar, gH, gI, gJ, cM, gK, gL, br, gM, as, gN, gO, cN, gP int32
	var cO, gQ, cP, cQ, gR, gS, gT, gU, gV, gW, bs, gX, gY, gZ, cR, g0 int32
	var bt, g1, at, au, av, aw, g2, g3, g4, g5, cS, bu, n, bv, y, g6 int32
	var bw, bx, T, D, g7, cT, g8, g9, ha, ax, hb, hc, hd, he, hf, ay int32
	var hg, hh, hi, hj, v, E, U, cU, hk, hl, hm, hn, ho, hp, hq, by int32
	var hr, F, hs, ht, cV, cW, cX, az, aA, hu, bz, cY, hv, cZ, hw, hx int32
	var hy, c0, hz, c1, aB, aC, hA, hB, bA, hC, c2, hD, hE, c3, c4, c5 int32
	var c6, hF, hG, hH, hI, hJ, hK, aD, hL, hM, hN, c7, hO, p, hP, aE int32
	var hQ, bB, aF, aG, hR, V, hS, aH, hT, hU, hV, hW, hX, hY, c8, hZ int32
	var h0, W, X, h1, h2, h3, h4, h5, h6, h7, bC, h8, c9, h9, da, db int32
	var ia, ib, bD, ic, aI, id, ie, bE, ig, ih, dc, ii, dd, ij, de, df int32
	var dg, ik, il, im, in, io, ip, dh, iq, ir, is, bF, it, di, Y, iu int32
	var G, H, I, J, iv, iw, ix, dj, bG, bH, bI, iy, iz, aJ, iA, iB int32
	var iC, bJ, aK, aL, aM, iD, iE, aN, iF, iG, iH, dk, bK, bL, bM, iI int32
	var iJ, aO, iK, iL, iM, bN, aP, aQ, aR, iN, iO, aS, iP, iQ, iR, Z int32
	var aT, aU, aV, iS, dl, iT, iU, d, e, f, g, h, iV, iW, iX, iY int32
	var iZ, i0, K, i1, i2, i3 int32
	aa = 0
	dm = m.G1
	if dm == 2 {
		goto y
	}
	i = l0
	j = l1
	k = l2
	bO = aa
	bP = aa
	ab = aa
z:
	dx = m.G1
	if dx == 2 {
		goto A
	}
	c = aa
B:
	dE = m.G1
	if dE == 0 {
		goto C
	}
	L = bO
	q = bP
D:
	dG = m.G1
	if dG == 0 {
		goto E
	}
	N = L
	s = ab
F:
	dH = m.G1
	if N != 0 {
		goto G
	}
	bR = 1
H:
	aY = 0
	dI = m.G1
	if base.B2i32(dI == aY)|base.B2i32(c == aY) != 0 {
		goto I
	}
	bS = aY
J:
	if bS != 0 {
		goto K
	}
L:
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(c == 1) != 0 {
		goto M
	}
	w = N
N:
	ep = m.G1
	if ep == 0 {
		goto O
	}
	P = w
	l = s
P:
	ex = m.G1
	if l != 0 {
		goto Q
	}
	ca = 1
R:
	if ca == 0 {
		x = i
		a8 = P
		goto k
	}
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(c == 2) != 0 {
		goto S
	}
	al = P
T:
	e9 = m.G1
	if e9 == 0 {
		goto U
	}
	x = i
	a8 = al
k:
	fa = m.G1
	if fa == 0 {
		goto V
	}
	o = x
	R = j
	u = a8
W:
	fb = m.G1
	if R != 0 {
		goto X
	}
	cr = 1
Y:
	if cr != 0 {
		goto Z
	}
	bh = R
aa:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(c == 4) != 0 {
		goto ab
	}
	S = bh
ac:
	fR = m.G1
	if S != 0 {
		goto ad
	}
	cB = 1
ae:
	if cB == 0 {
		bu = o
		n = S
		bv = u
		y = l
		goto l
	}
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(c == 5) != 0 {
		goto af
	}
	aq = S
ag:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(c == 6) != 0 {
		goto ah
	}
	bt = o
ai:
	g1 = m.G1
	if g1 == 0 {
		goto aj
	}
	at = bt
	au = aq
	av = u
	aw = l
ak:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(c == 7) != 0 {
		goto al
	}
am:
	g4 = m.G1
	if g4 == 0 {
		goto an
	}
	cS = au
ao:
	bu = at
	n = cS
	bv = av
	y = aw
l:
	g6 = m.G1
	if g6 == 0 {
		goto ap
	}
	T = bu
	D = bv
aq:
	g7 = m.G1
	if T != 0 {
		goto ar
	}
	cT = 1
as:
	if cT != 0 {
		goto at
	}
au:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(c == 9) != 0 {
		goto av
	}
	p = T
aw:
	hP = m.G1
	if hP == 0 {
		goto ax
	}
	aF = D
	aG = y
ay:
	hR = m.G1
	if hR == 0 {
		goto az
	}
	aH = p
aA:
	hT = m.G1
	if base.B2i32(hT == 0)|base.B2i32(c == 10) != 0 {
		goto aB
	}
	di = aH
aC:
	Y = di
b:
	iu = m.G1
	if iu == 0 {
		goto aD
	}
	G = Y
	H = n
	I = aF
	J = aG
c:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(c == 11) != 0 {
		goto aE
	}
aF:
	ix = m.G1
	if ix == 0 {
		goto aG
	}
	dj = G
	bG = H
	bH = I
	bI = J
aH:
	iy = m.G1
	if iy == 0 {
		goto aI
	}
	aJ = dj
aJ:
	iA = m.G1
	if base.B2i32(iA == 0)|base.B2i32(c == 12) != 0 {
		goto aK
	}
aL:
	iC = m.G1
	if iC == 0 {
		goto aM
	}
	bJ = aJ
	aK = bG
	aL = bH
	aM = bI
m:
	iD = m.G1
	if iD == 0 {
		goto aN
	}
	aN = bJ
aO:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(c == 13) != 0 {
		goto aP
	}
aQ:
	iH = m.G1
	if iH == 0 {
		goto aR
	}
	dk = aN
	bK = aK
	bL = aL
	bM = aM
aS:
	iI = m.G1
	if iI == 0 {
		goto aT
	}
	aO = dk
aU:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(c == 14) != 0 {
		goto aV
	}
aW:
	iM = m.G1
	if iM == 0 {
		goto aX
	}
	bN = aO
	aP = bK
	aQ = bL
	aR = bM
n:
	iN = m.G1
	if iN == 0 {
		goto aY
	}
	aS = bN
aZ:
	iP = m.G1
	if base.B2i32(iP == 0)|base.B2i32(c == 15) != 0 {
		goto a0
	}
a1:
	iR = m.G1
	if iR == 0 {
		goto a2
	}
	Z = aS
	aT = aP
	aU = aQ
	aV = aR
d:
	iS = m.G1
	if base.B2i32(iS == 0)|base.B2i32(c == 16) != 0 {
		goto a3
	}
a4:
	iU = m.G1
	if iU == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 24
	dq = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(z)))
	ds = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(z)+12))
	du = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i = dr
	j = dw
	k = ds
	bO = dt
	bP = du
	ab = dv
	goto z
a:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = h
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(K))) = d
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = g
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 24
	m.StepsLeft = b
	return 0
A:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	c = dD
	goto B
C:
	dF = m.G0
	bQ = dF - 32
	m.G0 = bQ
	L = base.B2i32(k == 0)
	q = bQ
	goto D
E:
	if L != 0 {
		G = i
		H = j
		I = L
		J = ab
		goto c
	}
	if k&3 != 0 {
		G = i
		H = j
		I = L
		J = ab
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	aX = aW & 2048
	if aX != 0 {
		G = i
		H = j
		I = aW
		J = aX
		goto c
	}
	N = base.B2i32(aW&16415 != 16389)
	s = aX
	goto F
G:
	bR = dH
	goto H
I:
	bS = bR
	goto J
K:
	m.StepsLeft = b - 1
	Fn7563(m, k)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		d = i
		e = j
		f = N
		g = s
		h = 0
		goto a
	}
	goto L
M:
	ac = 0
	dL = m.G1
	if dL == 2 {
		goto a6
	}
	t = k
	A = 17316220
	O = ac
	bT = ac
a7:
	dU = m.G1
	if dU == 2 {
		goto a8
	}
	aZ = ac
a9:
	d1 = m.G1
	if d1 != 0 {
		goto ba
	}
	B = base.B2i32(t == 0)
bb:
	d2 = m.G1
	if d2 == 0 {
		goto bc
	}
	bW = ac
	ae = O
	af = B
bd:
	d4 = m.G1
	if d4 == 0 {
		goto be
	}
bf:
	d5 = m.G1
	bY = 0
	if base.B2i32(d5 == bY)|base.B2i32(aZ == bY) != 0 {
		goto bg
	}
bh:
	d7 = m.G1
	if d7 == 0 {
		goto bi
	}
bj:
	d8 = m.G1
	if d8 == 0 {
		goto bk
	}
	ag = ae
	ah = af
e:
	ea = m.G1
	if ea == 0 {
		goto bl
	}
	a1 = A
bm:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(aZ == 1) != 0 {
		goto bn
	}
bo:
	ee = m.G1
	if ee == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	b7 = 1
	eo = m.G1
	if eo == b7 {
		d = i
		e = j
		f = N
		g = s
		h = b7
		goto a
	}
	w = b6
	goto N
a6:
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO - 16
	dP = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dP)))
	dQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	dR = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	t = dQ
	A = dR
	O = dT
	bT = dS
	goto a7
p:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = b5
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = t
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = b2
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = b4
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = b3
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 16
	b6 = 0
	goto o
a8:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	aZ = d0
	goto a9
ba:
	B = bT
	goto bb
bc:
	if B != 0 {
		ag = O
		ah = B
		goto e
	}
	if t&3 != 0 {
		ag = O
		ah = B
		goto e
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(t)))
	if d3&31 != 12 {
		ag = O
		ah = B
		goto e
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t+16)))
	bV = bU & -2
	bW = bV
	ae = bU
	af = bV
	goto bd
be:
	a0 = bW
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == a0 {
		goto bj
	}
	bX = *(*int32)(unsafe.Add(a, uint32(a0+52)))
	if bX != 0 {
		a0 = bX
		goto bq
	}
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn4018(m, af, A)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		b2 = A
		b3 = ae
		b4 = af
		b5 = 0
		goto p
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
bk:
	bZ = t + 20
	if ae&1 != 0 {
		goto br
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = d9
bs:
	b6 = b0
	goto o
br:
	b0 = bZ
	goto bs
bl:
	eb = *(*int32)(unsafe.Add(a, uint32(A)))
	a1 = eb
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn4019(m, t, a1)
	a = m.M
	b = m.StepsLeft
	b1 = 1
	ed = m.G1
	if ed == b1 {
		b2 = a1
		b3 = ag
		b4 = ah
		b5 = b1
		goto p
	}
	goto bo
bp:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if w == 0 {
		dj = i
		bG = j
		bH = w
		bI = s
		goto aH
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if eq&3 == 0 {
		bJ = i
		aK = j
		aL = w
		aM = s
		goto m
	}
	er = *(*int32)(unsafe.Add(a, uint32(k)+20))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(er)+16)))
	if es&3 == 0 {
		bJ = i
		aK = j
		aL = w
		aM = s
		goto m
	}
	if i <= 0 {
		Z = i
		aT = j
		aU = w
		aV = s
		goto d
	}
	et = *(*int32)(unsafe.Add(a, uint32(i<<2+j-4)))
	eu = m.G0
	b8 = 16
	a2 = eu - b8
	m.G0 = a2
	b9 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(a2)+12)) = b9
	ev = *(*int32)(unsafe.Add(a, uint32(b9+8)))
	m.StepsLeft = b - 1
	ew = Fn8586(m, ev)
	a = m.M
	b = m.StepsLeft
	m.G0 = a2 + b8
	P = et
	l = base.B2i32(ew == 0)
	goto P
Q:
	ca = ex
	goto R
S:
	a3 = 0
	ez = m.G1
	if ez == 2 {
		goto bt
	}
	C = P
	cc = a3
bu:
	eG = m.G1
	if eG == 2 {
		goto bv
	}
	a4 = a3
bw:
	eN = m.G1
	if eN == 0 {
		goto bx
	}
	aj = cc
	ce = a3
by:
	eO = m.G1
	if eO == 0 {
		goto bz
	}
	ak = aj
bA:
	eP = m.G1
	cf = 0
	if base.B2i32(eP == cf)|base.B2i32(a4 == cf) != 0 {
		goto bB
	}
	a5 = C
bC:
	eS = m.G1
	if eS == 0 {
		goto bD
	}
	Q = a5
	cg = ak
bE:
	eT = m.G1
	if eT == 0 {
		goto bF
	}
	a6 = cg
bG:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(a4 == 1) != 0 {
		goto bH
	}
	ci = Q
bI:
	eY = m.G1
	if eY == 0 {
		goto bJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e8 = m.G1
	if e8 == 1 {
		d = i
		e = j
		f = P
		g = l
		h = 2
		goto a
	}
	al = a7
	goto T
bt:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 8
	eD = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(eD)))
	eE = *(*int32)(unsafe.Add(a, uint32(cb)))
	eF = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	C = eE
	cc = eF
	goto bu
q:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = cl
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cj
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = ck
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 8
	a7 = 0
	goto f
bv:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	a4 = eM
	goto bw
bx:
	cd = *(*int32)(unsafe.Add(a, uint32(C)))
	aj = cd
	ce = cd & 32768
	goto by
bz:
	if ce != 0 {
		Q = C
		cg = aj
		goto bE
	}
	ak = int32(uint32(aj)>>16) & 15
	goto bA
bB:
	m.StepsLeft = b - 1
	eQ = Fn4744(m, C, ak)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		cj = C
		ck = ak
		cl = 0
		goto q
	}
	a5 = eQ
	goto bC
bD:
	a7 = a5
	goto f
bF:
	eU = *(*int32)(unsafe.Add(a, uint32(Q+28)))
	a6 = eU
	goto bG
bH:
	m.StepsLeft = b - 1
	eW = Fn4744(m, Q, a6)
	a = m.M
	b = m.StepsLeft
	ch = 1
	eX = m.G1
	if eX == ch {
		cj = Q
		ck = a6
		cl = ch
		goto q
	}
	ci = eW
	goto bI
bJ:
	a7 = ci
	goto f
U:
	cn = i - 1
	if cn != 0 {
		x = cn
		a8 = al
		goto k
	}
	Z = 0
	aT = j
	aU = al
	aV = l
	goto d
V:
	co = 1
	if uint32(co) < uint32(x) {
		goto bK
	}
	a9 = co
bL:
	cp = base.B2i32(a9 != x)
	if a9 != x {
		Z = x
		aT = j
		aU = cp
		aV = l
		goto d
	}
	cq = *(*int32)(unsafe.Add(a, uint32(j)))
	o = cq
	R = base.B2i32(cq != 2)
	u = cp
	goto W
bK:
	a9 = 2
	goto bL
X:
	cr = fb
	goto Y
Z:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(c == 3) != 0 {
		goto bM
	}
	bg = R
bN:
	fN = m.G1
	if fN == 0 {
		bu = o
		n = bg
		bv = u
		y = l
		goto l
	}
	bh = bg
	goto aa
bM:
	ba = 0
	fd = m.G1
	if fd == 2 {
		goto bO
	}
	ct = ba
	cu = ba
bP:
	fk = m.G1
	if fk == 2 {
		goto bQ
	}
	cv = ba
bR:
	fr = m.G1
	if fr == 0 {
		goto bS
	}
	am = cu
bT:
	ft = m.G1
	if ft == 0 {
		goto bU
	}
	bd = ct
	an = am
bV:
	fw = m.G1
	cx = 0
	if base.B2i32(fw == cx)|base.B2i32(cv == cx) != 0 {
		goto bW
	}
	be = bd
bX:
	fz = m.G1
	if fz == 0 {
		goto bY
	}
	cz = an
bZ:
	ao = cz
g:
	fC = m.G1
	if fC == 0 {
		goto b0
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fM = m.G1
	if fM == 1 {
		d = o
		e = R
		f = u
		g = l
		h = 3
		goto a
	}
	bg = bf
	goto bN
bO:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 8
	fh = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(cs)))
	fj = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	ct = fj
	cu = fi
	goto bP
b1:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = 0
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = an
	*(*int32)(unsafe.Add(a, uint32(cA)+4)) = bd
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 8
	bf = 0
	goto h
bQ:
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn - 4
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	cv = fq
	goto bR
bS:
	fs = *(*int32)(unsafe.Add(a, _consts[5]))
	am = fs
	goto bT
bU:
	if am != 0 {
		ao = am
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, _consts[6]))
	if !(0 <= bb) {
		bd = bb
		an = 0
		goto bV
	}
	cw = bb & 16777215
	fu = *(*int32)(unsafe.Add(a, _consts[7]))
	if cw < fu {
		goto b2
	}
	bc = 0
b3:
	*(*int32)(unsafe.Add(a, _consts[5])) = bc
	bf = bc
	goto h
b2:
	fv = *(*int32)(unsafe.Add(a, uint32(cw<<4)+uint32(_consts[8])))
	bc = fv
	goto b3
bW:
	m.StepsLeft = b - 1
	fx = Fn3613(m)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto b1
	}
	be = fx
	goto bX
bY:
	if be < 0 {
		ao = an
		goto g
	}
	cy = be & 16777215
	fA = *(*int32)(unsafe.Add(a, _consts[7]))
	if fA <= cy {
		ao = 0
		goto g
	}
	fB = *(*int32)(unsafe.Add(a, uint32(cy<<4)+uint32(_consts[8])))
	cz = fB
	goto bZ
b0:
	bf = ao
	goto h
ab:
	m.StepsLeft = b - 1
	fP = Fn3573(m, o)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		d = o
		e = bh
		f = u
		g = l
		h = 4
		goto a
	}
	S = fP
	goto ac
ad:
	cB = fR
	goto ae
af:
	cC = 2
	cD = 0
	fT = m.G1
	if fT == cC {
		goto b4
	}
	ap = 16943320
	bj = cC
	cE = cD
b5:
	f1 = m.G1
	if f1 == 2 {
		goto b6
	}
	cF = cD
b7:
	f8 = m.G1
	if f8 == 0 {
		goto b8
	}
	bk = cE
b9:
	ga = m.G1
	cG = 0
	if base.B2i32(ga == cG)|base.B2i32(cF == cG) != 0 {
		goto ca
	}
	cI = ap
cb:
	gd = m.G1
	if gd == 0 {
		goto cc
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	gn = m.G1
	if gn == 1 {
		d = o
		e = S
		f = u
		g = l
		h = 5
		goto a
	}
	aq = cJ
	goto ag
b4:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 12
	fX = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(bi)))
	fZ = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	ap = fY
	bj = fZ
	cE = f0
	goto b5
cd:
	ge = m.G2
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = cH
	gg = m.G2
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = gi + 4
	gj = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = ap
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bk
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 12
	cJ = 0
	goto r
b6:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 4
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	cF = f7
	goto b7
b8:
	f9 = *(*int32)(unsafe.Add(a, _consts[9]))
	bk = f9
	goto b9
ca:
	cH = 0
	m.StepsLeft = b - 1
	gb = Fn7551(m, bk, ap, bj, cH)
	a = m.M
	b = m.StepsLeft
	gc = m.G1
	if gc == 1 {
		goto cd
	}
	cI = gb
	goto cb
cc:
	cJ = cI
	goto r
ah:
	bm = 0
	gq = m.G1
	if gq == 2 {
		goto ce
	}
	bo = aq
	r = o
	cK = bm
cf:
	gy = m.G1
	if gy == 2 {
		goto cg
	}
	bp = bm
ch:
	gF = m.G1
	if gF == 0 {
		goto ci
	}
	cL = bm
	ar = cK
cj:
	gH = m.G1
	if gH == 0 {
		goto ck
	}
cl:
	gJ = m.G1
	cM = 0
	if base.B2i32(gJ == cM)|base.B2i32(bp == cM) != 0 {
		goto cm
	}
	br = r
cn:
	gM = m.G1
	if gM == 0 {
		goto co
	}
cp:
	as = br
cq:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(bp == 1) != 0 {
		goto cr
	}
	cO = as
cs:
	gQ = m.G1
	if gQ == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	g0 = m.G1
	if g0 == 1 {
		d = o
		e = aq
		f = u
		g = l
		h = 6
		goto a
	}
	bt = cR
	goto ai
ce:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 12
	gu = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(bn)))
	gw = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	gx = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	bo = gv
	r = gw
	cK = gx
	goto cf
t:
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = cQ
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 4
	gW = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bo
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = cP
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = ar
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 12
	cR = 0
	goto s
cg:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	bp = gE
	goto ch
ci:
	gG = m.G0
	bq = gG - 16
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = r
	cL = base.B2i32(r == 0)
	ar = bq
	goto cj
ck:
	if cL != 0 {
		goto u
	}
	if r&3 != 0 {
		goto u
	}
	gI = *(*int32)(unsafe.Add(a, uint32(r)))
	if gI&31 == 5 {
		as = r
		goto cq
	}
u:
	goto cl
cm:
	m.StepsLeft = b - 1
	gK = Fn6093(m, r, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		cP = r
		cQ = 0
		goto t
	}
	br = gK
	goto cn
co:
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = br
	goto cp
cr:
	m.StepsLeft = b - 1
	gO = Fn7632(m, bo, as)
	a = m.M
	b = m.StepsLeft
	cN = 1
	gP = m.G1
	if gP == cN {
		cP = as
		cQ = cN
		goto t
	}
	cO = gO
	goto cs
ct:
	m.G0 = ar + 16
	cR = cO
	goto s
aj:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = bt
	at = q + 4
	au = q + 12
	av = q + 8
	aw = q + 16
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5065(m, at, 0, 2, au, av, aw)
	a = m.M
	b = m.StepsLeft
	g3 = m.G1
	if g3 == 1 {
		d = at
		e = au
		f = av
		g = aw
		h = 7
		goto a
	}
	goto am
an:
	g5 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cS = g5
	goto ao
ap:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	bx = bw & 2048
	if bx != 0 {
		G = bw
		H = n
		I = bx
		J = y
		goto c
	}
	T = base.B2i32(bw&16415 != 16389)
	D = bx
	goto aq
ar:
	cT = g7
	goto as
at:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(c == 8) != 0 {
		goto cu
	}
cv:
	goto au
cu:
	m.StepsLeft = b - 1
	Fn7563(m, k)
	a = m.M
	b = m.StepsLeft
	g9 = m.G1
	if g9 == 1 {
		d = T
		e = n
		f = D
		g = y
		h = 8
		goto a
	}
	goto cv
av:
	ax = 0
	hb = m.G1
	if hb == 2 {
		goto cw
	}
	v = k
	E = 17316220
	U = ax
	cU = ax
cx:
	hk = m.G1
	if hk == 2 {
		goto cy
	}
	by = ax
cz:
	hr = m.G1
	if hr != 0 {
		goto cA
	}
	F = base.B2i32(v == 0)
cB:
	hs = m.G1
	if hs == 0 {
		goto cC
	}
	cX = ax
	az = U
	aA = F
cD:
	hu = m.G1
	if hu == 0 {
		goto cE
	}
cF:
	hv = m.G1
	cZ = 0
	if base.B2i32(hv == cZ)|base.B2i32(by == cZ) != 0 {
		goto cG
	}
cH:
	hx = m.G1
	if hx == 0 {
		goto cI
	}
cJ:
	hy = m.G1
	if hy == 0 {
		goto cK
	}
	aB = az
	aC = aA
i:
	hA = m.G1
	if hA == 0 {
		goto cL
	}
	bA = E
cM:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(by == 1) != 0 {
		goto cN
	}
cO:
	hE = m.G1
	if hE == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hO = m.G1
	if hO == 1 {
		d = T
		e = n
		f = D
		g = y
		h = 9
		goto a
	}
	p = c7
	goto aw
cw:
	hc = m.G2
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(hc))) = he - 16
	hf = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(hf)))
	hg = *(*int32)(unsafe.Add(a, uint32(ay)))
	hh = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	v = hg
	E = hh
	U = hj
	cU = hi
	goto cx
w:
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hG))) = c6
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ + 4
	hK = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = v
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = c5
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = c4
	hL = m.G2
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = hN + 16
	c7 = 0
	goto v
cy:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 4
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	by = hq
	goto cz
cA:
	F = cU
	goto cB
cC:
	if F != 0 {
		aB = U
		aC = F
		goto i
	}
	if v&3 != 0 {
		aB = U
		aC = F
		goto i
	}
	ht = *(*int32)(unsafe.Add(a, uint32(v)))
	if ht&31 != 12 {
		aB = U
		aC = F
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(v+16)))
	cW = cV & -2
	cX = cW
	az = cV
	aA = cW
	goto cD
cE:
	bz = cX
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == bz {
		goto cJ
	}
	cY = *(*int32)(unsafe.Add(a, uint32(bz+52)))
	if cY != 0 {
		bz = cY
		goto cQ
	}
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn4018(m, aA, E)
	a = m.M
	b = m.StepsLeft
	hw = m.G1
	if hw == 1 {
		c3 = E
		c4 = az
		c5 = aA
		c6 = 0
		goto w
	}
	goto cH
cI:
	base.Wasm_trap_unreachable()
	for {
	}
cK:
	c0 = v + 20
	if az&1 != 0 {
		goto cR
	}
	hz = *(*int32)(unsafe.Add(a, uint32(c0)))
	c1 = hz
cS:
	c7 = c1
	goto v
cR:
	c1 = c0
	goto cS
cL:
	hB = *(*int32)(unsafe.Add(a, uint32(E)))
	bA = hB
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn4019(m, v, bA)
	a = m.M
	b = m.StepsLeft
	c2 = 1
	hD = m.G1
	if hD == c2 {
		c3 = bA
		c4 = aB
		c5 = aC
		c6 = c2
		goto w
	}
	goto cO
cP:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	if p == 0 {
		dk = p
		bK = n
		bL = D
		bM = y
		goto aS
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if aE&196608 == 0 {
		bN = p
		aP = n
		aQ = D
		aR = aE
		goto n
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(hQ)+16))
	if bB&3 == 0 {
		bN = p
		aP = n
		aQ = bB
		aR = aE
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = n
	aF = base.B2i32(bB&2 == 0)
	aG = aE
	goto ay
az:
	if aF != 0 {
		Y = p
		goto b
	}
	if aG&131072 == 0 {
		Y = p
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if V == 2 {
		Y = V
		goto b
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if hS&64 != 0 {
		Y = V
		goto b
	}
	aH = V
	goto aA
aB:
	hU = m.G1
	if hU == 2 {
		goto cT
	}
	W = aH
	X = n
cU:
	h1 = m.G1
	if h1 == 2 {
		goto cV
	}
	bC = 0
cW:
	h8 = m.G1
	if X != 0 {
		goto cX
	}
	c9 = 1
cY:
	if c9 != 0 {
		goto cZ
	}
	aI = W
c0:
	id = m.G1
	if id == 0 {
		goto c1
	}
	bE = X
c2:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(bC == 1) != 0 {
		goto c3
	}
	dd = aI
c4:
	ij = m.G1
	if ij == 0 {
		goto c5
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	it = m.G1
	if it == 1 {
		d = aH
		e = n
		f = aF
		g = aG
		h = 10
		goto a
	}
	di = bF
	goto aC
cT:
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX - 8
	hY = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = *(*int32)(unsafe.Add(a, uint32(c8)))
	h0 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	W = hZ
	X = h0
	goto cU
x:
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(il))) = dg
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 4
	ip = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = de
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = df
	iq = m.G2
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = is + 8
	bF = 0
	goto j
cV:
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 - 4
	h5 = m.G2
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	bC = h7
	goto cW
cX:
	c9 = h8
	goto cY
cZ:
	h9 = m.G1
	da = 0
	if base.B2i32(h9 == da)|base.B2i32(bC == da) != 0 {
		goto c6
	}
	bD = W
c7:
	ic = m.G1
	if ic == 0 {
		goto c8
	}
	aI = bD
	goto c0
c6:
	db = 0
	m.StepsLeft = b - 1
	ia = Fn3596(m, W, db)
	a = m.M
	b = m.StepsLeft
	ib = m.G1
	if ib == 1 {
		de = W
		df = X
		dg = db
		goto x
	}
	bD = ia
	goto c7
c8:
	bF = bD
	goto j
c1:
	ie = *(*int32)(unsafe.Add(a, uint32(X+68)))
	bE = ie & 16777215
	goto c2
c3:
	m.StepsLeft = b - 1
	ih = Fn3596(m, aI, bE)
	a = m.M
	b = m.StepsLeft
	dc = 1
	ii = m.G1
	if ii == dc {
		de = aI
		df = bE
		dg = dc
		goto x
	}
	dd = ih
	goto c4
c5:
	bF = dd
	goto j
aD:
	m.G0 = q + 32
	m.StepsLeft = b
	return k
aE:
	m.StepsLeft = b - 1
	Fn4102(m, k)
	a = m.M
	b = m.StepsLeft
	iw = m.G1
	if iw == 1 {
		d = G
		e = H
		f = I
		g = J
		h = 11
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	iz = *(*int32)(unsafe.Add(a, _consts[10]))
	aJ = iz
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3992(m, aJ, 16848342, 0)
	a = m.M
	b = m.StepsLeft
	iB = m.G1
	if iB == 1 {
		d = aJ
		e = bG
		f = bH
		g = bI
		h = 12
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	iE = *(*int32)(unsafe.Add(a, _consts[10]))
	aN = iE
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3992(m, aN, 16848363, 0)
	a = m.M
	b = m.StepsLeft
	iG = m.G1
	if iG == 1 {
		d = aN
		e = aK
		f = aL
		g = aM
		h = 13
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	iJ = *(*int32)(unsafe.Add(a, _consts[10]))
	aO = iJ
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn3992(m, aO, 16848342, 0)
	a = m.M
	b = m.StepsLeft
	iL = m.G1
	if iL == 1 {
		d = aO
		e = bK
		f = bL
		g = bM
		h = 14
		goto a
	}
	goto aW
aX:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	iO = *(*int32)(unsafe.Add(a, _consts[10]))
	aS = iO
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn3992(m, aS, 16848363, 0)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		d = aS
		e = aP
		f = aQ
		g = aR
		h = 15
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	dl = 1
	m.StepsLeft = b - 1
	Fn8600(m, Z, dl, 2)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == dl {
		d = Z
		e = aT
		f = aU
		g = aV
		h = 16
		goto a
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, be, bf, bg, bh, bi, h, bj, bk, bl, bm, bn, bo, bp, bq, c int32
	var e, B, i, ah, ai, aD, aj, br, bs, bt, bu, bv, bw, bx, g, by int32
	var bz, P, bA, Q, bB, aE, R, bC, ak, C, aF, aG, aH, aI, al, aJ int32
	var aK, aL, am, aM, aN, bD, F, aO, an, aP, S, G, bE, aQ, bF, bG int32
	var T, bH, U, bI, bJ, bK, bL, ao, bM, ap, bN, V, aq, H, bO, aR int32
	var bP, bQ, aS, aT, I, bR, aU, ar, as, j, bS, at, au, aV, aW, aX int32
	var av, f, k, w, bT, W, bU, bV, bW, d, bX, X, bY, bZ, Y, b0 int32
	var aY, b1, b2, aw, b3, Z, aZ, aa, ax, b4, b5, b6, a0, ab, b7, J int32
	var b8, a1, ay, a2, a3, K, x, b9, ca, cb, cc, cd, ce, cf, D, cg int32
	var a4, ch, ci, cj, ck, cl, ac, cm, cn, ad, co, cp, cq, az, cr, cs int32
	var ct, cu, cv, a5, a6, a7, aA, cw, cx, ae, cy, cz, cA, E, a8, a9 int32
	var af, cB, ba, y, L, cC, cD, cE, bb, cF, cG, ag, aB, cH, cI, bc int32
	var cJ, bd, cK, cL, A, cM, l, n, o, p, q, r, s, t, cN, cO int32
	var cP, cQ, cR, cS, u, cT, cU, cV int32
	var cW, aC, N, z, v int64
	_, _ = cs, cu
	O = 0
	be = m.G1
	if be == 2 {
		goto f
	}
	c = l0
	e = l1
	B = l2
	i = l3
	ah = l4
	ai = O
	aD = O
	aj = O
	aC = 0
g:
	br = m.G1
	if br == 2 {
		goto h
	}
	g = O
i:
	by = m.G1
	if by == 0 {
		goto j
	}
	S = aD
	G = aj
	N = aC
k:
	bE = m.G1
	aQ = 0
	if base.B2i32(bE == aQ)|base.B2i32(g == aQ) != 0 {
		goto l
	}
	T = ai
m:
	bH = m.G1
	if bH == 0 {
		goto n
	}
	V = e
	aq = B
	H = T
o:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 1) != 0 {
		goto p
	}
q:
	bQ = m.G1
	if bQ == 0 {
		goto r
	}
	ar = V
	as = aq
	j = H
s:
	bS = m.G1
	if bS == 0 {
		goto t
	}
	aV = S
	aW = G
u:
	aX = ar
	av = as
	f = j
	k = aV
	w = aW
	z = N
v:
	bT = m.G1
	if bT != 0 {
		goto w
	}
	W = c + 412
x:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
	d = W
z:
	bX = m.G1
	if bX == 0 {
		goto A
	}
	X = av
B:
	bY = m.G1
	if bY == 0 {
		goto C
	}
	Y = X
D:
	b0 = m.G1
	if b0 == 0 {
		goto E
	}
	aa = Y
	ax = i
F:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
H:
	b6 = m.G1
	if b6 == 0 {
		goto I
	}
	a2 = aa
	a3 = ax
J:
	K = a2
	x = a3
c:
	b9 = m.G1
	if b9 == 0 {
		goto K
	}
	D = K
L:
	cg = m.G1
	if D != 0 {
		goto M
	}
	a4 = 1
N:
	if a4 != 0 {
		goto O
	}
P:
	ck = m.G1
	if ck == 0 {
		goto Q
	}
	ac = c
R:
	cm = m.G1
	if cm == 0 {
		goto S
	}
	ad = ac
T:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 5) != 0 {
		goto U
	}
	az = f
V:
	cr = m.G1
	if cr == 0 {
		goto W
	}
	a6 = ad
X:
	a7 = a6
	aA = az
Y:
	cw = m.G1
	if cw == 0 {
		goto Z
	}
	ae = a7
aa:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(g == 6) != 0 {
		goto ab
	}
ac:
	cA = m.G1
	if cA == 0 {
		goto ad
	}
	E = ae
	a8 = D
	a9 = x
	af = aA
ae:
	cB = m.G1
	if cB == 0 {
		goto af
	}
	y = a8
	L = a9
ag:
	cC = m.G1
	if cC != 0 {
		goto ah
	}
	if L != 0 {
		bd = k
		goto ai
	}
	cD = *(*int32)(unsafe.Add(a, uint32(y)+28))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = cD | 16384
	cE = *(*int32)(unsafe.Add(a, uint32(E)+552))
	bb = cE
aj:
	cF = m.G1
	if bb|cF == 0 {
		goto ak
	}
	aB = k
al:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
an:
	bc = aB
ao:
	cJ = m.G1
	if cJ == 0 {
		goto ap
	}
aq:
	bd = bc
ai:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(g == 8) != 0 {
		goto ar
	}
as:
	A = af
b:
	cM = m.G1
	if cM == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 40
	bi = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cW = *(*int64)(unsafe.Add(a, uint32(h)+32))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	c = bj
	e = bq
	B = bk
	i = bl
	ah = bm
	ai = bn
	aD = bo
	aj = bp
	aC = cW
	goto g
a:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = t
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = s
	*(*int64)(unsafe.Add(a, uint32(u)+32)) = v
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 40
	m.StepsLeft = b
	return 0
h:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 4
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	g = bx
	goto i
j:
	if B == 0 {
		goto au
	}
	if e != 0 {
		goto av
	}
	an = 0
aw:
	aP = an + 25
	S = aP
	G = an
	N = base.I64_extend_i32_u(aP)
	goto k
au:
	aX = e
	av = B
	f = 0
	k = e
	w = aj
	z = aC
	goto v
av:
	if e&3 == 0 {
		C = e
		goto d
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bz == 0 {
		goto ax
	}
	P = e + 1
	if P&3 == 0 {
		C = P
		goto d
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if bA == 0 {
		F = P
		goto e
	}
	Q = e + 2
	if Q&3 == 0 {
		C = Q
		goto d
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if bB == 0 {
		F = Q
		goto e
	}
	aE = 3
	R = e + aE
	if R&aE == 0 {
		C = R
		goto d
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bC == 0 {
		F = R
		goto e
	}
	ak = e + 4
	if ak&3 != 0 {
		F = ak
		goto e
	}
	C = ak
d:
	aF = C - 5
	aG = C - 4
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = 4
	aI = aF + aH
	al = aG + aH
	aJ = *(*int32)(unsafe.Add(a, uint32(al)))
	aK = -2139062144
	if (16843008-aJ|aJ)&aK == aK {
		aF = aI
		aG = al
		goto ay
	}
	aL = aI
	am = al
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = 1
	aN = aL + aM
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if bD != 0 {
		aL = aN
		am = am + aM
		goto az
	}
	F = aN
e:
	aO = F - e
aA:
	an = aO & 1073741823
	goto aw
ax:
	aO = 0
	goto aA
l:
	m.StepsLeft = b - 1
	bF = Fn1668(m, N)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		l = c
		n = e
		o = B
		p = i
		q = ai
		r = S
		s = G
		v = N
		t = 0
		goto a
	}
	T = bF
	goto m
n:
	if T != 0 {
		ar = e
		as = B
		j = T
		goto s
	}
	U = 0
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if bI != 0 {
		A = U
		goto b
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if bJ != 0 {
		A = U
		goto b
	}
	bK = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(bK)
	bL = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < bL {
		goto aB
	}
aC:
	ao = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(ao)
	bM = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = bM + 1
	ap = *(*int32)(unsafe.Add(a, uint32(c)+288))
	bN = base.B2i32(ap == ao)
	if ap == ao {
		A = U
		goto b
	}
	V = ap
	aq = bN
	H = U
	goto o
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto aC
p:
	m.StepsLeft = b - 1
	Fn1724(m, V, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	aR = 1
	bP = m.G1
	if bP == aR {
		l = c
		n = V
		o = aq
		p = i
		q = H
		r = S
		s = G
		v = N
		t = aR
		goto a
	}
	goto q
r:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = 7
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+164))
	if aT == 0 {
		A = H
		goto b
	}
	I = aT
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 7
	bR = *(*int32)(unsafe.Add(a, uint32(I)+40))
	*(*int32)(unsafe.Add(a, uint32(I)+40)) = bR + 1
	aU = *(*int32)(unsafe.Add(a, uint32(I)+164))
	if aU != 0 {
		I = aU
		goto aD
	}
	A = H
	goto b
t:
	at = j + 24
	au = G + 1
	if au != 0 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1
	aV = at
	aW = au
	goto u
aE:
	base.MemoryCopy(m, at, ar, au)
	goto aF
w:
	W = aX
	goto x
y:
	m.StepsLeft = b - 1
	bV = Fn1897(m, W, k, f)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		l = c
		n = W
		o = av
		p = i
		q = f
		r = k
		s = w
		v = z
		t = 2
		goto a
	}
	d = bV
	goto z
A:
	if d == 0 {
		A = f
		goto b
	}
	X = base.B2i32(d != f)
	goto B
C:
	if X != 0 {
		E = c
		a8 = X
		a9 = i
		af = f
		goto ae
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	Y = bZ
	goto D
E:
	if Y != 0 {
		K = Y
		x = i
		goto c
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if aY != 0 {
		K = aY
		x = i
		goto c
	}
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(b1)
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < b2 {
		goto aG
	}
aH:
	aw = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(aw)
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = b3 + 1
	Z = *(*int32)(unsafe.Add(a, uint32(c)+288))
	aZ = base.B2i32(Z == aw)
	if Z == aw {
		K = Z
		x = aZ
		goto c
	}
	aa = Z
	ax = aZ
	goto F
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto aH
G:
	m.StepsLeft = b - 1
	Fn1724(m, aa, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		l = c
		n = d
		o = aa
		p = ax
		q = f
		r = k
		s = w
		v = z
		t = 3
		goto a
	}
	goto H
I:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = 7
	ab = *(*int32)(unsafe.Add(a, uint32(a0)+164))
	b7 = base.B2i32(ab == 0)
	if ab == 0 {
		K = ab
		x = b7
		goto c
	}
	J = ab
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = 7
	b8 = *(*int32)(unsafe.Add(a, uint32(J)+40))
	a1 = b8 + 1
	*(*int32)(unsafe.Add(a, uint32(J)+40)) = a1
	ay = *(*int32)(unsafe.Add(a, uint32(J)+164))
	if ay != 0 {
		J = ay
		goto aI
	}
	a2 = ay
	a3 = a1
	goto J
K:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(ca) <= uint32(f) {
		goto aJ
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(cb) <= uint32(f) {
		goto aK
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(f) < uint32(cd)) {
		ce = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = ce
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = d
		m.StepsLeft = b
		return 0
	}
aJ:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+552))
	D = base.B2i32(cf == 0)
	goto L
aK:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	m.StepsLeft = b
	return 0
M:
	a4 = cg
	goto N
O:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 4) != 0 {
		goto aL
	}
aM:
	cj = m.G1
	if cj == 0 {
		goto aN
	}
	goto P
aL:
	m.StepsLeft = b - 1
	Fn1662(m, c, d)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		l = c
		n = d
		o = D
		p = x
		q = f
		r = k
		s = w
		v = z
		t = 4
		goto a
	}
	goto aM
aN:
	m.StepsLeft = b
	return 0
Q:
	cl = *(*int32)(unsafe.Add(a, _consts[11]))
	ac = base.B2i32(cl == 0)
	goto R
S:
	if ac != 0 {
		a7 = ac
		aA = f
		goto Y
	}
	cn = *(*int32)(unsafe.Add(a, _consts[12]))
	ad = cn
	goto T
U:
	m.StepsLeft = b - 1
	cp = m.T0[ad].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		l = ad
		n = d
		o = D
		p = x
		q = f
		r = k
		s = w
		v = z
		t = 5
		goto a
	}
	az = cp
	goto V
W:
	cs = 18698216
	ct = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = ct - az
	cu = 18698252
	cv = *(*int32)(unsafe.Add(a, _consts[14]))
	a5 = cv - 1
	*(*int32)(unsafe.Add(a, _consts[14])) = a5
	a6 = a5
	goto X
Z:
	cx = *(*int32)(unsafe.Add(a, _consts[15]))
	ae = cx
	goto aa
ab:
	m.StepsLeft = b - 1
	m.T0[ae].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		l = ae
		n = d
		o = D
		p = x
		q = aA
		r = k
		s = w
		v = z
		t = 6
		goto a
	}
	goto ac
ad:
	m.StepsLeft = b
	return 0
af:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+20))
	y = ba
	L = base.B2i32(ba == 0)
	goto ag
ah:
	bb = L
	goto aj
ak:
	cG = *(*int32)(unsafe.Add(a, uint32(y)+24))
	ag = cG - 1
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = ag
	if ag != 0 {
		bc = ag
		goto ao
	}
	aB = ag
	goto al
am:
	m.StepsLeft = b - 1
	Fn1659(m, E, y)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		l = E
		n = d
		o = y
		p = L
		q = af
		r = aB
		s = w
		v = z
		t = 7
		goto a
	}
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn1785(m, E, d)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		l = E
		n = d
		o = y
		p = L
		q = af
		r = bd
		s = w
		v = z
		t = 8
		goto a
	}
	goto as
at:
	m.StepsLeft = b
	return A
}
func Fn1909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, bs, bt, bu, bv, bw, g, bx, by, bz, bA, bB, bC, bD, c, h int32
	var f, aw, ax, F, ay, bE, bF, bG, bH, bI, bJ, bK, i, bL, Y, bM int32
	var az, aA, Z, aB, aC, aD, G, aE, aF, bN, bO, aG, aH, aI, aJ, aa int32
	var bP, aK, aL, aM, H, aN, bQ, bR, ab, y, I, aO, aP, aQ, bS, aR int32
	var aS, ac, aT, ad, ae, af, bT, ag, n, aU, aV, ah, bU, bV, J, bW int32
	var K, bX, aW, L, bY, ai, u, aX, aY, aZ, a0, aj, a1, a2, a3, ak int32
	var a4, a5, bZ, z, a6, a7, a8, a9, v, A, b0, ba, b1, bb, b2, b3 int32
	var al, b4, am, b5, b6, bc, b7, bd, d, b8, b9, B, ca, be, an, N int32
	var w, cb, cc, cd, e, ce, cf, O, cg, bf, ch, ci, ao, cj, P, bg int32
	var ap, Q, ck, cl, cm, bh, R, cn, C, co, bi, aq, bj, bk, D, j int32
	var cp, cq, cr, cs, ct, cu, cv, x, cw, bl, cx, cy, cz, cA, cB, S int32
	var cC, cD, T, cE, cF, cG, ar, cH, cI, cJ, cK, cL, bm, bn, bo, as int32
	var cM, cN, U, cO, cP, cQ, V, W, E, cR, at, au, av, cS, bp, bq int32
	var cT, cU, o, p, q, r, s, t, cV, cW, cX, cY, cZ, c0, k, c1 int32
	var c2, c3 int32
	var c4, br, X int64
	_, _ = cI, cK
	l = 0
	bs = m.G1
	if bs == 2 {
		goto i
	}
	c = l0
	h = l1
	f = l2
	aw = l
	ax = l
	F = l
	ay = l
	br = 0
j:
	bE = m.G1
	if bE == 2 {
		goto k
	}
	i = l
l:
	bL = m.G1
	if bL != 0 {
		goto m
	}
	Y = base.B2i32(f == 0)
n:
	bM = m.G1
	if bM == 0 {
		goto o
	}
	ag = l3
	n = aw
	aU = Y
	aV = F
	ah = ay
p:
	bU = m.G1
	if bU == 0 {
		goto q
	}
	a9 = ag
	v = aU
	A = aV
	X = br
r:
	b0 = m.G1
	if a9 != 0 {
		goto s
	}
	ba = 1
t:
	if ba != 0 {
		goto u
	}
	am = n
v:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(i == 1) != 0 {
		goto w
	}
	bd = am
x:
	d = bd
y:
	b8 = m.G1
	if b8 == 0 {
		goto z
	}
	N = v
	w = A
A:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(i == 2) != 0 {
		goto B
	}
	e = N
C:
	ce = m.G1
	if ce == 0 {
		goto D
	}
	O = h
E:
	cg = m.G1
	if cg == 0 {
		goto F
	}
	ap = O
	Q = d
G:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(i == 3) != 0 {
		goto H
	}
I:
	cm = m.G1
	if cm == 0 {
		goto J
	}
	bj = ap
	bk = Q
K:
	D = bj
	j = bk
b:
	cp = m.G1
	if cp == 0 {
		goto L
	}
	x = D
M:
	cw = m.G1
	if x != 0 {
		goto N
	}
	bl = 1
O:
	if bl != 0 {
		goto P
	}
Q:
	cA = m.G1
	if cA == 0 {
		goto R
	}
	S = c
S:
	cC = m.G1
	if cC == 0 {
		goto T
	}
	T = S
U:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(i == 5) != 0 {
		goto V
	}
	ar = j
W:
	cH = m.G1
	if cH == 0 {
		goto X
	}
	bn = T
Y:
	bo = bn
	as = ar
Z:
	cM = m.G1
	if cM == 0 {
		goto aa
	}
	U = bo
ab:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(i == 6) != 0 {
		goto ac
	}
ad:
	cQ = m.G1
	if cQ == 0 {
		goto ae
	}
	V = U
	W = x
	E = as
f:
	cR = m.G1
	if cR == 0 {
		goto af
	}
	at = V
	au = W
	av = E
g:
	cS = m.G1
	if cS == 0 {
		goto ag
	}
	bq = at
ah:
	cT = m.G1
	if cT == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 36
	bw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+24))
	c4 = *(*int64)(unsafe.Add(a, uint32(g)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = bx
	h = bD
	f = by
	aw = bz
	ax = bA
	F = bB
	ay = bC
	br = c4
	goto j
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = t
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ah
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = X
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 36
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
	i = bK
	goto l
m:
	Y = ax
	goto n
o:
	if Y != 0 {
		bq = c
		goto ah
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if az == 0 {
		goto aj
	}
	aA = az
	Z = f + 1
	aB = l
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = (aB + aA&223) * -1640531535
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if aD != 0 {
		aA = aD
		Z = Z + 1
		aB = aC
		goto ak
	}
	G = aC
al:
	aE = c + 456
	aF = *(*int32)(unsafe.Add(a, uint32(c)+468))
	if aF != 0 {
		goto am
	}
	aH = c + 460
	aI = c + 464
an:
	aJ = 18698612
	aa = *(*int32)(unsafe.Add(a, uint32(aH)))
	bP = base.B2i32(aa == 0)
	if aa == 0 {
		ad = bP
		ae = F
		af = aJ
		goto e
	}
	aK = aI
	aL = F
	aM = aa
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(aK)))
	aN = *(*int32)(unsafe.Add(a, uint32(H)+16))
	bQ = base.B2i32(G != aN)
	if G != aN {
		aS = bQ
		ac = aL
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(H)+12))
	ab = bR
	y = f
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if I == aO {
		goto aq
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[16]))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+uint32(_consts[16]))))
	bS = base.B2i32(aP != aQ)
	if aP != aQ {
		aS = y
		ac = bS
		goto h
	}
ar:
	aR = 1
	ab = ab + aR
	y = y + aR
	goto ap
aj:
	G = l
	goto al
am:
	bN = *(*int32)(unsafe.Add(a, uint32(aE)))
	bO = base.I32_rem_u_s(G, bN)
	aG = bO<<3 + aF
	aH = aG
	aI = aG + 4
	goto an
e:
	bT = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ag = base.B2i32(l3 == 0)
	n = bT
	aU = ad
	aV = ae
	ah = aE
	goto p
as:
	ad = aS
	ae = ac
	af = aJ
	goto e
h:
	aT = aM - 1
	if aT != 0 {
		aK = H
		aL = ac
		aM = aT
		goto ao
	}
	goto as
aq:
	if I != 0 {
		goto ar
	}
	ad = y
	ae = I
	af = H
	goto e
q:
	if ag != 0 {
		V = c
		W = h
		E = n
		goto f
	}
	if n != 0 {
		V = c
		W = h
		E = n
		goto f
	}
	if f&3 == 0 {
		u = f
		goto c
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if bV == 0 {
		goto at
	}
	J = f + 1
	if J&3 == 0 {
		u = J
		goto c
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bW == 0 {
		z = J
		goto d
	}
	K = f + 2
	if K&3 == 0 {
		u = K
		goto c
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if bX == 0 {
		z = K
		goto d
	}
	aW = 3
	L = f + aW
	if L&aW == 0 {
		u = L
		goto c
	}
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if bY == 0 {
		z = L
		goto d
	}
	ai = f + 4
	if ai&3 != 0 {
		z = ai
		goto d
	}
	u = ai
c:
	aX = u - 5
	aY = u - 4
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = 4
	a0 = aX + aZ
	aj = aY + aZ
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	a2 = -2139062144
	if (16843008-a1|a1)&a2 == a2 {
		aX = a0
		aY = aj
		goto au
	}
	a3 = a0
	ak = aj
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = 1
	a5 = a3 + a4
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if bZ != 0 {
		a3 = a5
		ak = ak + a4
		goto av
	}
	z = a5
d:
	a6 = z - f
aw:
	a7 = a6 & 1073741823
	a8 = a7 + 61
	a9 = base.B2i32(c == 0)
	v = a8
	A = a7
	X = base.I64_extend_i32_u(a8)
	goto r
at:
	a6 = 0
	goto aw
s:
	ba = b0
	goto t
u:
	b1 = m.G1
	bb = 0
	if base.B2i32(b1 == bb)|base.B2i32(i == bb) != 0 {
		goto ax
	}
	al = n
ay:
	b4 = m.G1
	if b4 == 0 {
		d = al
		goto y
	}
	am = al
	goto v
ax:
	m.StepsLeft = b - 1
	b2 = Fn1683(m, c, X)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		o = c
		p = h
		q = n
		r = v
		s = A
		t = 0
		goto a
	}
	al = b2
	goto ay
w:
	m.StepsLeft = b - 1
	b6 = Fn1668(m, X)
	a = m.M
	b = m.StepsLeft
	bc = 1
	b7 = m.G1
	if b7 == bc {
		o = c
		p = h
		q = am
		r = v
		s = A
		t = bc
		goto a
	}
	bd = b6
	goto x
z:
	if d == 0 {
		goto az
	}
	if v != 0 {
		goto aA
	}
aB:
	b9 = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+44)) = uint8(b9)
	B = d + 60
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = B
	ca = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	be = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	an = A + be
	if an != 0 {
		goto aC
	}
aD:
	N = B
	w = an
	goto A
az:
	m.StepsLeft = b
	return 0
aA:
	base.MemoryFill(m, d, int32(0), v)
	goto aB
aC:
	base.MemoryCopy(m, B, f, an)
	goto aD
B:
	m.StepsLeft = b - 1
	cc = Fn1897(m, ah, N, d)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		o = c
		p = h
		q = d
		r = N
		s = w
		t = 2
		goto a
	}
	e = cc
	goto C
D:
	if e == 0 {
		at = c
		au = h
		av = d
		goto g
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	O = cf
	goto E
F:
	if O != 0 {
		D = O
		j = d
		goto b
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if bf != 0 {
		D = bf
		j = d
		goto b
	}
	ch = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(ch)
	ci = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < ci {
		goto aE
	}
aF:
	ao = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(ao)
	cj = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = cj + 1
	P = *(*int32)(unsafe.Add(a, uint32(c)+288))
	bg = base.B2i32(P == ao)
	if P == ao {
		D = bg
		j = P
		goto b
	}
	ap = bg
	Q = P
	goto G
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto aF
H:
	m.StepsLeft = b - 1
	Fn1724(m, Q, 16779118, 0)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		o = c
		p = ap
		q = Q
		r = e
		s = w
		t = 3
		goto a
	}
	goto I
J:
	bh = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = 7
	R = *(*int32)(unsafe.Add(a, uint32(bh)+164))
	cn = base.B2i32(R == 0)
	if R == 0 {
		D = cn
		j = R
		goto b
	}
	C = R
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 7
	co = *(*int32)(unsafe.Add(a, uint32(C)+40))
	bi = co + 1
	*(*int32)(unsafe.Add(a, uint32(C)+40)) = bi
	aq = *(*int32)(unsafe.Add(a, uint32(C)+164))
	if aq != 0 {
		C = aq
		goto aG
	}
	bj = bi
	bk = aq
	goto K
L:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if uint32(cq) <= uint32(e) {
		goto aH
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)+372))
	if uint32(cr) <= uint32(e) {
		goto aI
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+376))
	if !(uint32(e) < uint32(ct)) {
		cu = *(*int32)(unsafe.Add(a, uint32(c)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = cu
		*(*int32)(unsafe.Add(a, uint32(c)+360)) = e
		m.StepsLeft = b
		return 0
	}
aH:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+552))
	x = base.B2i32(cv == 0)
	goto M
aI:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = cs
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = e
	m.StepsLeft = b
	return 0
N:
	bl = cw
	goto O
P:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(i == 4) != 0 {
		goto aJ
	}
aK:
	cz = m.G1
	if cz == 0 {
		goto aL
	}
	goto Q
aJ:
	m.StepsLeft = b - 1
	Fn1662(m, c, e)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		o = c
		p = x
		q = j
		r = e
		s = w
		t = 4
		goto a
	}
	goto aK
aL:
	m.StepsLeft = b
	return 0
R:
	cB = *(*int32)(unsafe.Add(a, _consts[11]))
	S = base.B2i32(cB == 0)
	goto S
T:
	if S != 0 {
		bo = S
		as = j
		goto Z
	}
	cD = *(*int32)(unsafe.Add(a, _consts[12]))
	T = cD
	goto U
V:
	m.StepsLeft = b - 1
	cF = m.T0[T].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		o = T
		p = x
		q = j
		r = e
		s = w
		t = 5
		goto a
	}
	ar = cF
	goto W
X:
	cI = 18698216
	cJ = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = cJ - ar
	cK = 18698252
	cL = *(*int32)(unsafe.Add(a, _consts[14]))
	bm = cL - 1
	*(*int32)(unsafe.Add(a, _consts[14])) = bm
	bn = bm
	goto Y
aa:
	cN = *(*int32)(unsafe.Add(a, _consts[15]))
	U = cN
	goto ab
ac:
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, e)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		o = U
		p = x
		q = as
		r = e
		s = w
		t = 6
		goto a
	}
	goto ad
ae:
	m.StepsLeft = b
	return 0
af:
	if E != 0 {
		at = V
		au = W
		av = E
		goto g
	}
	m.StepsLeft = b
	return 0
ag:
	bp = 20
	m.StepsLeft = b
	return av + au*bp - bp
ai:
	cU = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	m.StepsLeft = b
	return cU
}
func Fn2469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bh, bi, bj, bk, bl, h, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, d, z, U, V, ap, aE, aF, aG, aH, W, aI, k, by int32
	var bz, bA, bB, bC, bD, bE, o, bF, bG, c, A, bH, aJ, f, X, aq int32
	var C, D, bI, aK, ar, bJ, aL, as, bK, bL, e, bM, bN, Y, bO, bP int32
	var bQ, bR, aM, bS, bT, at, bU, aN, aO, au, Z, E, F, bV, bW, bX int32
	var aP, bY, aa, aQ, aR, aS, G, ab, ac, bZ, b0, aT, b1, av, b2, aw int32
	var H, p, ad, b3, I, b4, aU, b5, b6, b7, ax, b8, aV, b9, aW, ay int32
	var ca, aX, aY, az, J, K, ae, aZ, cb, cc, cd, L, ce, cf, cg, a0 int32
	var a1, a2, aA, a3, a4, a5, af, ag, N, l, q, ch, j, a6, ah, ci int32
	var aB, aC, a7, a8, cj, O, ck, aD, ai, P, B, cl, Q, cm, cn, co int32
	var a9, cp, cq, aj, cr, cs, ct, ba, cu, R, S, cv, bb, bc, bd, be int32
	var T, ak, al, am, an, ao, cw, cx, bf, bg, cy, cz, cA, r, s, t int32
	var u, v, w, x, y, cB, cC, cD, cE, cF, cG, i, cH, cI, cJ int32
	var g int64
	_ = cs
	n = 0
	bh = m.G1
	if bh == 2 {
		goto f
	}
	d = l0
	z = l1
	U = l2
	V = l3
	ap = l4
	aE = n
	aF = n
	aG = n
	aH = n
	W = n
	aI = n
	k = n
g:
	by = m.G1
	if by == 2 {
		goto h
	}
	o = n
i:
	bF = m.G1
	if bF == 0 {
		goto j
	}
	f = aE
	X = aF
	aq = aG
	C = aH
	D = aI
k:
	bI = m.G1
	if C != 0 {
		goto l
	}
	aK = 1
m:
	ar = 0
	bJ = m.G1
	if base.B2i32(bJ == ar)|base.B2i32(o == ar) != 0 {
		goto n
	}
	aL = ar
o:
	if aL != 0 {
		goto p
	}
	e = aq
q:
	bM = m.G1
	if bM == 0 {
		goto r
	}
	Y = X
s:
	bO = m.G1
	if bO == 0 {
		goto t
	}
	au = z
	Z = Y
	E = C
	F = W
u:
	bV = m.G1
	if bV == 0 {
		goto v
	}
	G = au
	ab = Z
	ac = E
w:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(o == 1) != 0 {
		goto x
	}
	av = F
y:
	b2 = m.G1
	if b2 == 0 {
		af = G
		ag = ab
		N = ac
		l = av
		q = k
		goto b
	}
	aw = G
	H = ab
	p = ac
	ad = av
z:
	b3 = m.G1
	if b3 == 0 {
		goto A
	}
	I = aw
B:
	b4 = m.G1
	if I != 0 {
		goto C
	}
	aU = 1
D:
	if aU != 0 {
		goto E
	}
	aV = ad
F:
	b9 = m.G1
	if b9 == 0 {
		goto G
	}
	aX = I
	aY = H
	az = aV
H:
	J = aX
	K = aY
	ae = p
	aZ = k
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = m.G1
	if cb == 0 {
		goto J
	}
	L = aZ
K:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(o == 3) != 0 {
		goto L
	}
M:
	cg = m.G1
	if cg == 0 {
		goto N
	}
	a3 = J
	a4 = K
	a5 = ae
O:
	af = a3
	ag = a4
	N = a5
	l = az
	q = L
b:
	ch = m.G1
	if ch == 0 {
		goto P
	}
	ai = af
	P = ag
	B = N
Q:
	cl = m.G1
	if cl == 0 {
		goto R
	}
	Q = ai
S:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(o == 4) != 0 {
		goto T
	}
U:
	co = m.G1
	if co == 0 {
		ba = Q
		goto V
	}
	a9 = Q
W:
	cp = m.G1
	if cp == 0 {
		goto X
	}
	aj = a9
Y:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(o == 5) != 0 {
		goto Z
	}
aa:
	ba = aj
V:
	cu = m.G1
	if cu == 0 {
		goto ab
	}
	bc = d
	bd = ba
	be = P
ac:
	T = bc
	ak = bd
	al = be
	am = B
	an = l
	ao = q
c:
	cw = m.G1
	cx = m.G1
	if cx != 0 {
		goto ad
	}
	bf = base.B2i32(e == 0)
ae:
	if bf != 0 {
		goto af
	}
	bg = 1
ag:
	if bg != 0 {
		goto ah
	}
ai:
	cA = m.G1
	if cA == 0 {
		goto aj
	}
ak:
	m.StepsLeft = b
	return
f:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 48
	bl = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(h)+20))
	br = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bs = *(*int32)(unsafe.Add(a, uint32(h)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(h)+32))
	bu = *(*int32)(unsafe.Add(a, uint32(h)+36))
	bv = *(*int32)(unsafe.Add(a, uint32(h)+40))
	bw = *(*int32)(unsafe.Add(a, uint32(h)+44))
	bx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = bm
	z = bx
	U = bn
	V = bo
	ap = bp
	aE = bq
	aF = br
	aG = bs
	aH = bt
	W = bu
	aI = bv
	k = bw
	goto g
a:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = y
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = x
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 48
	m.StepsLeft = b
	return
h:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	o = bE
	goto i
j:
	bG = m.G0
	c = bG - 176
	m.G0 = c
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = g
	A = 0
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = g
	aJ = *(*int32)(unsafe.Add(a, uint32(z)+12))
	f = c
	X = aJ
	aq = A
	C = base.B2i32(aJ == A)
	D = bH
	goto k
l:
	aK = bI
	goto m
n:
	aL = aK
	goto o
p:
	as = 0
	m.StepsLeft = b - 1
	bK = Fn2310(m, D, X, as, as)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		r = d
		s = z
		t = X
		u = aq
		v = C
		w = W
		x = k
		y = as
		goto a
	}
	e = bK
	goto q
r:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(D)+83)))
	Y = bN
	goto s
t:
	if Y != 0 {
		T = d
		ak = z
		al = Y
		am = C
		an = W
		ao = k
		goto c
	}
	bP = 44
	*(*uint8)(unsafe.Add(a, uint32(f)+120)) = uint8(bP)
	bQ = 58
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(bQ)
	bR = 56
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(bR)
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	aM = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bS = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(aM)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bT
	at = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*int32)(unsafe.Add(a, uint32(f)+136)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+132)) = f - -64
	if at == 176 {
		goto al
	}
	aN = at
am:
	aO = aN & 255
	au = at
	Z = aO
	E = e
	F = base.B2i32(aO == 177)
	goto u
al:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	aN = bU
	goto am
v:
	if F != 0 {
		goto an
	}
	bW = base.B2i32(Z != 139)
	if Z != 139 {
		aR = bW
		aS = E
		goto ao
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E)+20))
	aP = bX
ap:
	bY = *(*int32)(unsafe.Add(a, uint32(aP)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(bY)))
	aQ = base.B2i32(aa != 1)
	if aa != 1 {
		aw = au
		H = aQ
		p = aa
		ad = F
		goto z
	}
	aR = aQ
	aS = aa
ao:
	G = f + 4
	ab = aR
	ac = aS
	goto w
an:
	aP = E
	goto ap
x:
	m.StepsLeft = b - 1
	b0 = Fn2463(m, d, e, G)
	a = m.M
	b = m.StepsLeft
	aT = 1
	b1 = m.G1
	if b1 == aT {
		r = d
		s = G
		t = ab
		u = e
		v = ac
		w = F
		x = k
		y = aT
		goto a
	}
	av = b0
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
	I = base.B2i32(aw != 139)
	goto B
C:
	aU = b4
	goto D
E:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(o == 2) != 0 {
		goto aq
	}
	ax = ad
ar:
	b8 = m.G1
	if b8 == 0 {
		af = I
		ag = H
		N = p
		l = ax
		q = k
		goto b
	}
	aV = ax
	goto F
aq:
	m.StepsLeft = b - 1
	b6 = Fn2462(m, d, e)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		r = d
		s = I
		t = H
		u = e
		v = p
		w = ad
		x = k
		y = 2
		goto a
	}
	ax = b6
	goto ar
G:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = p + aW
	ay = aW + 1
	ca = base.B2i32(p <= 0)
	if p <= 0 {
		af = ca
		ag = H
		N = p
		l = ay
		q = k
		goto b
	}
	aX = 8
	aY = ay
	az = ay
	goto H
J:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cd = *(*int32)(unsafe.Add(a, uint32(cc+J)))
	L = cd
	goto K
L:
	m.StepsLeft = b - 1
	Fn2420(m, d, L, K)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		r = d
		s = J
		t = K
		u = e
		v = ae
		w = az
		x = L
		y = 3
		goto a
	}
	goto M
N:
	a0 = 1
	a1 = K + a0
	a2 = J + 16
	aA = ae - a0
	if aA != 0 {
		J = a2
		K = a1
		ae = aA
		aZ = L
		goto I
	}
	a3 = a2
	a4 = a1
	a5 = aA
	goto O
P:
	j = e
	a6 = N
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ah&532480 == 0 {
		goto at
	}
	if ah&524288 != 0 {
		goto au
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aB != 114 {
		O = aB
		goto d
	}
	aC = aB
	a7 = j + 12
av:
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 != 0 {
		j = a8
		a6 = aC
		goto as
	}
	aD = aC
e:
	ai = base.B2i32(V == 0)
	P = ah
	B = aD
	goto Q
d:
	if O&255 == 176 {
		aD = O
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = l
	ck = 176
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(ck)
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ah & -8193
	aD = O
	goto e
at:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	O = cj
	goto d
au:
	ci = *(*int32)(unsafe.Add(a, uint32(j)+20))
	aC = a6
	a7 = ci + 8
	goto av
R:
	if ai != 0 {
		a9 = ai
		goto W
	}
	Q = f + 120
	goto S
T:
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32, int32, int32, int32))(m, d, Q, U, ap)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		r = d
		s = Q
		t = P
		u = e
		v = B
		w = l
		x = q
		y = 4
		goto a
	}
	goto U
X:
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cq | 1
	aj = f + 120
	goto Y
Z:
	m.StepsLeft = b - 1
	cs = Fn2421(m, d, aj, U)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		r = d
		s = aj
		t = P
		u = e
		v = B
		w = l
		x = q
		y = 5
		goto a
	}
	goto aa
ab:
	R = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if R == 0 {
		T = d
		ak = R
		al = P
		am = B
		an = l
		ao = q
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	if 7 < uint32(S) {
		T = d
		ak = R
		al = S
		am = B
		an = l
		ao = q
		goto c
	}
	cv = S + 1
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(cv)
	bb = S<<2 + d
	*(*int32)(unsafe.Add(a, uint32(bb)+132)) = R
	bc = bb
	bd = R
	be = S
	goto ac
ad:
	bf = T
	goto ae
af:
	bg = cw
	goto ag
ah:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(o == 6) != 0 {
		goto aw
	}
ax:
	goto ai
aw:
	m.StepsLeft = b - 1
	Fn1663(m, D, e)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		r = T
		s = ak
		t = al
		u = e
		v = am
		w = an
		x = ao
		y = 6
		goto a
	}
	goto ax
aj:
	m.G0 = f + 176
	goto ak
}
func Fn2533(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var u, aO, aP, aQ, aR, aS, s, aT, aU, aV, aW, aX, aY, b, d, ah int32
	var T, D, p, aZ, E, a0, a1, a2, a3, a4, a5, a6, g, a7, ai, a8 int32
	var a9, aj, F, U, ba, ak, al, e, o, bb, am, V, bc, an, bd, be int32
	var bf, W, bg, bh, ao, bi, ap, bj, v, bk, aq, bl, bm, bn, bo, bp int32
	var G, bq, br, H, bs, bt, bu, X, bv, bw, ar, bx, by, as, at, au int32
	var av, Y, bz, bA, I, bB, bC, w, x, bD, Z, aw, ax, ay, aa, bE int32
	var az, ab, J, bF, aA, y, aB, aC, q, bG, bH, bI, r, f, ac, bJ int32
	var bK, aD, bL, aE, bM, z, bN, aF, bO, bP, bQ, bR, bS, K, bT, bU int32
	var L, bV, bW, bX, ad, bY, bZ, b0, b1, b2, aG, aH, aI, ae, b3, b4 int32
	var N, b5, b6, A, B, b7, C, O, P, Q, b8, b9, ca, cb, cc, cd int32
	var ce, cf, aJ, aK, cg, ch, ci, cj, ck, R, cl, cm, S, cn, co, cp int32
	var af, cq, cr, cs, ct, cu, aL, aM, aN, cv, cw, ag, cx, cy, h, i int32
	var j, k, l, n, cz, cA, cB, cC, cD, cE, t, cF, cG, cH int32
	_, _, _, _, _, _ = bw, bx, bZ, b1, cr, ct
	u = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	b = l0
	d = l1
	ah = u
	T = u
	D = u
	p = u
g:
	aZ = m.G1
	if aZ != 0 {
		goto h
	}
	E = d + 80
i:
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	g = u
k:
	a7 = m.G1
	ai = 0
	if base.B2i32(a7 == ai)|base.B2i32(g == ai) != 0 {
		goto l
	}
m:
	a9 = m.G1
	if a9 == 0 {
		goto n
	}
	F = E
	U = T
o:
	ba = m.G1
	if F != 0 {
		goto p
	}
	ak = 1
q:
	if ak != 0 {
		goto r
	}
	ax = F
	ay = U
	aa = D
s:
	bE = m.G1
	if bE == 0 {
		goto t
	}
	ab = ax
	J = ay
u:
	bF = m.G1
	if J != 0 {
		goto v
	}
	aA = 1
w:
	if aA != 0 {
		goto x
	}
	C = ab
	O = J
	P = aa
	Q = p
y:
	b8 = m.G1
	b9 = m.G1
	if b9 != 0 {
		goto z
	}
	ca = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(ca) <= uint32(d) {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(cb) <= uint32(d) {
		goto A
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if uint32(d) < uint32(cd) {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b)+360))
	*(*int32)(unsafe.Add(a, uint32(d))) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
	m.StepsLeft = c
	return
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(s)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(s)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b = aT
	d = aY
	ah = aU
	T = aV
	D = aW
	p = aX
	goto g
a:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = n
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = l
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 24
	m.StepsLeft = c
	return
h:
	E = ah
	goto i
j:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	g = a6
	goto k
l:
	m.StepsLeft = c - 1
	Fn2568(m, E)
	a = m.M
	c = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		h = b
		i = E
		j = T
		k = D
		l = p
		n = 0
		goto a
	}
	goto m
n:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+60))
	F = base.B2i32(aj == 0)
	U = aj
	goto o
p:
	ak = ba
	goto q
r:
	al = F
	e = U
	o = D
B:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bb = m.G1
	if bb == 0 {
		goto C
	}
	V = al
D:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(g == 1) != 0 {
		goto E
	}
F:
	be = m.G1
	if be == 0 {
		goto G
	}
	W = V
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
	v = W
J:
	bk = m.G1
	if v != 0 {
		goto K
	}
	aq = 1
L:
	if aq != 0 {
		goto M
	}
N:
	bo = m.G1
	if bo == 0 {
		goto O
	}
	G = v
P:
	bq = m.G1
	if bq == 0 {
		goto Q
	}
	H = G
R:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(g == 3) != 0 {
		goto S
	}
	X = H
T:
	bv = m.G1
	if bv == 0 {
		goto U
	}
	at = X
	au = o
V:
	av = at
	Y = au
W:
	bz = m.G1
	if bz == 0 {
		goto X
	}
	I = av
Y:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 4) != 0 {
		goto Z
	}
aa:
	w = I
	x = Y
b:
	bD = m.G1
	if bD == 0 {
		goto ab
	}
	aw = e
ac:
	ax = w
	ay = aw
	aa = x
	goto s
C:
	am = *(*int32)(unsafe.Add(a, uint32(e)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = am
	V = am
	goto D
E:
	m.StepsLeft = c - 1
	Fn2530(m, b, e)
	a = m.M
	c = m.StepsLeft
	an = 1
	bd = m.G1
	if bd == an {
		h = b
		i = V
		j = e
		k = o
		l = p
		n = an
		goto a
	}
	goto F
G:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+380))
	W = base.B2i32(uint32(bf) <= uint32(e))
	goto H
I:
	if W != 0 {
		goto ad
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bh) <= uint32(e) {
		goto ae
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(e) < uint32(bi)) {
		ap = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(e))) = ap
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = e
		w = ap
		x = o
		goto b
	}
ad:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+552))
	v = base.B2i32(bj == 0)
	goto J
ae:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = e
	w = ao
	x = o
	goto b
K:
	aq = bk
	goto L
M:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 2) != 0 {
		goto af
	}
ag:
	bn = m.G1
	if bn == 0 {
		w = v
		x = o
		goto b
	}
	goto N
af:
	m.StepsLeft = c - 1
	Fn1662(m, b, e)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		h = b
		i = v
		j = e
		k = o
		l = p
		n = 2
		goto a
	}
	goto ag
O:
	bp = *(*int32)(unsafe.Add(a, _consts[11]))
	G = base.B2i32(bp == 0)
	goto P
Q:
	if G != 0 {
		av = G
		Y = o
		goto W
	}
	br = *(*int32)(unsafe.Add(a, _consts[12]))
	H = br
	goto R
S:
	m.StepsLeft = c - 1
	bt = m.T0[H].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	c = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		h = b
		i = H
		j = e
		k = o
		l = p
		n = 3
		goto a
	}
	X = bt
	goto T
U:
	bw = 18698216
	ar = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = ar - X
	bx = 18698252
	by = *(*int32)(unsafe.Add(a, _consts[14]))
	as = by - 1
	*(*int32)(unsafe.Add(a, _consts[14])) = as
	at = as
	au = ar
	goto V
X:
	bA = *(*int32)(unsafe.Add(a, _consts[15]))
	I = bA
	goto Y
Z:
	m.StepsLeft = c - 1
	m.T0[I].(func(*base.Module, int32))(m, e)
	a = m.M
	c = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		h = b
		i = I
		j = e
		k = Y
		l = p
		n = 4
		goto a
	}
	goto aa
ab:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if Z != 0 {
		al = w
		e = Z
		o = x
		goto B
	}
	aw = Z
	goto ac
t:
	az = *(*int32)(unsafe.Add(a, uint32(d)+64))
	ab = az
	J = base.B2i32(az == 0)
	goto u
v:
	aA = bF
	goto w
x:
	y = ab
	aB = J
	aC = aa
	q = p
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bG = m.G1
	if bG == 0 {
		goto ai
	}
	r = y
	f = aB
	ac = aC
aj:
	bJ = m.G1
	if bJ == 0 {
		goto ak
	}
	z = ac
al:
	bN = m.G1
	if z != 0 {
		goto am
	}
	aF = 1
an:
	if aF != 0 {
		goto ao
	}
ap:
	bR = m.G1
	if bR == 0 {
		goto aq
	}
	K = z
ar:
	bT = m.G1
	if bT == 0 {
		goto as
	}
	L = K
at:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(g == 6) != 0 {
		goto au
	}
	ad = q
av:
	bY = m.G1
	if bY == 0 {
		goto aw
	}
	aH = L
ax:
	aI = aH
	ae = ad
ay:
	b3 = m.G1
	if b3 == 0 {
		goto az
	}
	N = aI
aA:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(g == 7) != 0 {
		goto aB
	}
aC:
	A = N
	B = ae
c:
	b7 = m.G1
	if b7 == 0 {
		goto aD
	}
aE:
	C = r
	O = f
	P = A
	Q = B
	goto y
ai:
	bH = *(*int32)(unsafe.Add(a, uint32(y)))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+380))
	r = bH
	f = y
	ac = base.B2i32(uint32(bI) <= uint32(y))
	goto aj
ak:
	if ac != 0 {
		goto aF
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(bK) <= uint32(f) {
		goto aG
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(f) < uint32(bL)) {
		aE = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(f))) = aE
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = f
		A = aE
		B = q
		goto c
	}
aF:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+552))
	z = base.B2i32(bM == 0)
	goto al
aG:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = f
	A = aD
	B = q
	goto c
am:
	aF = bN
	goto an
ao:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 5) != 0 {
		goto aH
	}
aI:
	bQ = m.G1
	if bQ == 0 {
		A = z
		B = q
		goto c
	}
	goto ap
aH:
	m.StepsLeft = c - 1
	Fn1662(m, b, f)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		h = b
		i = r
		j = f
		k = z
		l = q
		n = 5
		goto a
	}
	goto aI
aq:
	bS = *(*int32)(unsafe.Add(a, _consts[11]))
	K = base.B2i32(bS == 0)
	goto ar
as:
	if K != 0 {
		aI = K
		ae = q
		goto ay
	}
	bU = *(*int32)(unsafe.Add(a, _consts[12]))
	L = bU
	goto at
au:
	m.StepsLeft = c - 1
	bW = m.T0[L].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		h = b
		i = r
		j = f
		k = L
		l = q
		n = 6
		goto a
	}
	ad = bW
	goto av
aw:
	bZ = 18698216
	b0 = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = b0 - ad
	b1 = 18698252
	b2 = *(*int32)(unsafe.Add(a, _consts[14]))
	aG = b2 - 1
	*(*int32)(unsafe.Add(a, _consts[14])) = aG
	aH = aG
	goto ax
az:
	b4 = *(*int32)(unsafe.Add(a, _consts[15]))
	N = b4
	goto aA
aB:
	m.StepsLeft = c - 1
	m.T0[N].(func(*base.Module, int32))(m, f)
	a = m.M
	c = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		h = b
		i = r
		j = f
		k = N
		l = ae
		n = 7
		goto a
	}
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = r
	if r != 0 {
		y = r
		aB = f
		aC = A
		q = B
		goto ah
	}
	goto aE
z:
	aJ = C
aJ:
	if aJ != 0 {
		goto aK
	}
	aK = 1
aL:
	if aK != 0 {
		goto aM
	}
aN:
	cj = m.G1
	if cj == 0 {
		goto aO
	}
	R = b
aP:
	cl = m.G1
	if cl == 0 {
		goto aQ
	}
	S = R
aR:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(g == 9) != 0 {
		goto aS
	}
	af = S
aT:
	cq = m.G1
	if cq == 0 {
		goto aU
	}
	aM = af
aV:
	aN = aM
aW:
	cv = m.G1
	if cv == 0 {
		goto aX
	}
	ag = aN
aY:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 10) != 0 {
		goto aZ
	}
e:
	m.StepsLeft = c
	return
d:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+552))
	aJ = base.B2i32(cf == 0)
	goto aJ
A:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	m.StepsLeft = c
	return
aK:
	aK = b8
	goto aL
aM:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 8) != 0 {
		goto a0
	}
a1:
	ci = m.G1
	if ci == 0 {
		goto a2
	}
	goto aN
a0:
	m.StepsLeft = c - 1
	Fn1662(m, b, d)
	a = m.M
	c = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		h = b
		i = C
		j = O
		k = P
		l = Q
		n = 8
		goto a
	}
	goto a1
a2:
	m.StepsLeft = c
	return
aO:
	ck = *(*int32)(unsafe.Add(a, _consts[11]))
	R = base.B2i32(ck == 0)
	goto aP
aQ:
	if R != 0 {
		aN = R
		goto aW
	}
	cm = *(*int32)(unsafe.Add(a, _consts[12]))
	S = cm
	goto aR
aS:
	m.StepsLeft = c - 1
	co = m.T0[S].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		h = S
		i = C
		j = O
		k = P
		l = Q
		n = 9
		goto a
	}
	af = co
	goto aT
aU:
	cr = 18698216
	cs = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = cs - af
	ct = 18698252
	cu = *(*int32)(unsafe.Add(a, _consts[14]))
	aL = cu - 1
	*(*int32)(unsafe.Add(a, _consts[14])) = aL
	aM = aL
	goto aV
aX:
	cw = *(*int32)(unsafe.Add(a, _consts[15]))
	ag = cw
	goto aY
aZ:
	m.StepsLeft = c - 1
	m.T0[ag].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		h = ag
		i = C
		j = O
		k = P
		l = Q
		n = 10
		goto a
	}
	goto e
	goto e
}
func Fn2904(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, cb, cc, cd, ce, cf, f, cg, ch, ci, cj, ck, cl, cm, cn, co int32
	var g, c, a7, a8, D, a9, Q, R, S, cp, cq, cr, cs, ct, cu, cv int32
	var l, cw, cx, ba, bb, T, B, h, cy, cz, U, cA, cB, V, cC, bc int32
	var cD, cE, as, cF, cG, bd, cH, cI, be, bf, bg, bh, at, cJ, cK, W int32
	var cL, bi, cM, bj, bk, cN, cO, au, cP, bl, av, bm, E, F, i, j int32
	var cQ, aw, cR, ax, bn, ay, az, cS, cT, cU, d, cV, X, cW, bo, cX int32
	var bp, cY, cZ, bq, aA, G, aB, z, c0, c1, br, bs, Y, H, c2, c3 int32
	var c4, aC, A, bt, c5, bu, c6, I, C, c7, J, bv, c8, bw, bx, Z int32
	var K, by, c9, da, bz, bA, aa, aD, ab, aE, db, dc, aF, aG, L, N int32
	var O, dd, aH, bB, ac, bC, bD, bE, bF, bG, aI, aJ, aK, aL, de, df int32
	var ad, dg, dh, di, aM, dj, dk, bH, dl, dm, bI, bJ, bK, aN, ae, af int32
	var ag, ah, dn, do, ai, dp, dq, bL, aj, ak, al, am, dr, bM, bN, bO int32
	var bP, bQ, bR, aO, ds, aP, an, aQ, aR, aS, aT, dt, du, n, o, aU int32
	var bS, bT, bU, aV, bV, P, bW, ao, bX, aW, bY, bZ, aX, ap, b0, b1 int32
	var b2, b3, b4, b5, dv, b6, p, aY, aZ, a0, a1, a2, a3, dw, a4, dx int32
	var b7, dy, dz, dA, r, s, t, u, v, w, x, dB, dC, dD, dE, dF int32
	var dG, k, dH, dI, dJ int32
	var dK, aq, a5, dL, e, b8, dM, b9, ca, ar, dN, a6, y int64
	_, _, _, _ = cG, cH, dk, dl
	q = 0
	cb = m.G1
	if cb == 2 {
		goto h
	}
	g = l0
	c = l1
	a7 = q
	a8 = q
	D = q
	a9 = q
	Q = q
	R = q
	S = q
	aq = 0
i:
	cp = m.G1
	if cp == 2 {
		goto j
	}
	l = q
k:
	cw = m.G1
	if cw == 0 {
		goto l
	}
	T = a7
	B = a8
	h = a9
m:
	cy = m.G1
	if cy == 0 {
		goto n
	}
	U = T
o:
	cA = m.G1
	if cA == 0 {
		goto p
	}
	V = U
q:
	cC = m.G1
	bc = 0
	if base.B2i32(cC == bc)|base.B2i32(l == bc) != 0 {
		goto r
	}
	as = V
s:
	cF = m.G1
	if cF == 0 {
		goto t
	}
	bf = as
	bg = D
u:
	bh = bf
	at = bg
v:
	cJ = m.G1
	if cJ == 0 {
		goto w
	}
	W = bh
x:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(l == 1) != 0 {
		goto y
	}
z:
	bj = W
	bk = at
A:
	cN = m.G1
	if cN == 0 {
		goto B
	}
	au = bj
C:
	cP = m.G1
	if au != 0 {
		goto D
	}
	bl = 1
E:
	if bl == 0 {
		goto c
	}
	av = au
	bm = B
	E = bk
	F = Q
	i = R
	j = S
	a5 = aq
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = m.G1
	if cQ == 0 {
		goto G
	}
	ay = av
	az = bm
	e = a5
H:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(l == 2) != 0 {
		goto I
	}
	d = az
J:
	cV = m.G1
	if cV != 0 {
		goto K
	}
	X = base.B2i32(d == 0)
L:
	cW = m.G1
	if cW == 0 {
		goto M
	}
	G = X
	aB = E
	z = F
N:
	c0 = m.G1
	if c0 == 0 {
		goto O
	}
	Y = G
	H = aB
P:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(l == 3) != 0 {
		goto Q
	}
R:
	c4 = m.G1
	if c4 == 0 {
		goto S
	}
	A = Y
	bt = H
T:
	c5 = m.G1
	if c5 == 0 {
		goto U
	}
	I = bt
	C = z
V:
	c7 = m.G1
	if c7 == 0 {
		goto W
	}
	aa = A
	aD = I
	ab = i
	aE = j
X:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(l == 4) != 0 {
		goto Y
	}
Z:
	aF = aa
	aG = aD
	L = C
	N = ab
	O = aE
d:
	dd = m.G1
	if dd == 0 {
		goto aa
	}
	bE = aF
	bF = aG
ab:
	bG = bE
	aI = bF
	aJ = L
	aK = N
	aL = O
ac:
	de = m.G1
	if de == 0 {
		goto ad
	}
	ad = bG
ae:
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(l == 5) != 0 {
		goto af
	}
	aM = ad
ag:
	dj = m.G1
	if dj == 0 {
		goto ah
	}
	bJ = aM
	bK = aI
ai:
	aN = bJ
	ae = bK
	af = aJ
	ag = aK
	ah = aL
e:
	dn = m.G1
	if dn == 0 {
		goto aj
	}
	ai = aN
ak:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(l == 6) != 0 {
		goto al
	}
am:
	bL = ai
	aj = ae
	ak = af
	al = ag
	am = ah
an:
	dr = m.G1
	if dr == 0 {
		goto ao
	}
	bO = bL
	bP = aj
	bQ = ak
	bR = al
	aO = am
ap:
	ds = m.G1
	if ds == 0 {
		goto aq
	}
	ca = e
ar:
	aP = bO
	an = d
	aQ = bP
	aR = bQ
	aS = bR
	aT = aO
	ar = ca
f:
	dt = m.G1
	if dt == 0 {
		goto as
	}
at:
	aY = aP
	aZ = an
	a0 = aQ
	a1 = aR
	a2 = aS
	a3 = aT
	a6 = ar
g:
	dw = m.G1
	if dw == 0 {
		goto au
	}
	b7 = aZ
av:
	dy = m.G1
	if base.B2i32(dy == 0)|base.B2i32(l == 7) != 0 {
		goto aw
	}
c:
	dA = m.G1
	if dA == 0 {
		goto ax
	}
ay:
	m.StepsLeft = b
	return
h:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 44
	cf = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(f)))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+20))
	dK = *(*int64)(unsafe.Add(a, uint32(f)+24))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+40))
	co = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = cg
	c = co
	a7 = ch
	a8 = ci
	D = cj
	a9 = ck
	Q = cl
	R = cm
	S = cn
	aq = dK
	goto i
a:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = x
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = h
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = w
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 44
	m.StepsLeft = b
	return
j:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	l = cv
	goto k
l:
	cx = m.G0
	ba = cx - 32
	m.G0 = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = base.B2i32(bb == 0)
	B = bb
	h = ba
	goto m
n:
	if T != 0 {
		bj = T
		bk = D
		goto A
	}
	cz = *(*int32)(unsafe.Add(a, _consts[11]))
	U = base.B2i32(cz == 0)
	goto o
p:
	if U != 0 {
		bh = U
		at = D
		goto v
	}
	cB = *(*int32)(unsafe.Add(a, _consts[12]))
	V = cB
	goto q
r:
	m.StepsLeft = b - 1
	cD = m.T0[V].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		r = V
		s = B
		t = D
		u = Q
		v = R
		w = S
		y = aq
		x = 0
		goto a
	}
	as = cD
	goto s
t:
	cG = 18698216
	bd = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = bd - as
	cH = 18698252
	cI = *(*int32)(unsafe.Add(a, _consts[14]))
	be = cI - 1
	*(*int32)(unsafe.Add(a, _consts[14])) = be
	bf = be
	bg = bd
	goto u
w:
	cK = *(*int32)(unsafe.Add(a, _consts[15]))
	W = cK
	goto x
y:
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, B)
	a = m.M
	b = m.StepsLeft
	bi = 1
	cM = m.G1
	if cM == bi {
		r = W
		s = B
		t = at
		u = Q
		v = R
		w = S
		y = aq
		x = bi
		goto a
	}
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	cO = *(*int32)(unsafe.Add(a, uint32(g)+44))
	au = cO
	goto C
D:
	bl = cP
	goto E
G:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if aw <= cR {
		aY = av
		aZ = aw
		a0 = E
		a1 = F
		a2 = i
		a3 = j
		a6 = a5
		goto g
	}
	ax = aw - 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ax
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	dL = int64(*(*uint32)(unsafe.Add(a, uint32(bn))))
	ay = bn
	az = ax
	e = base.I64_extend_i32_s(ax) + dL<<37
	goto H
I:
	m.StepsLeft = b - 1
	cT = Fn2909(m, g, e)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		r = ay
		s = az
		t = E
		u = F
		v = i
		w = j
		y = e
		x = 2
		goto a
	}
	d = cT
	goto J
K:
	X = ay
	goto L
M:
	if X != 0 {
		bL = X
		aj = E
		ak = F
		al = i
		am = j
		goto an
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if bo <= 3 {
		goto az
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+2)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+3)))
	bq = cY<<8 | cZ
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bq
	aA = bq
aA:
	G = aA
	aB = base.B2i32(aA < 4)
	z = bo
	goto N
az:
	cX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aA = cX
	goto aA
O:
	if aB == 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 267
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bs
	*(*int64)(unsafe.Add(a, uint32(h))) = e
	Y = br
	H = bs
	goto P
aB:
	c1 = base.B2i32(G <= z)
	if G <= z {
		A = G
		bt = c1
		goto T
	}
	goto aC
Q:
	m.StepsLeft = b - 1
	Fn2847(m, Y, 16981013, h)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		r = Y
		s = d
		t = H
		u = z
		v = i
		w = j
		y = e
		x = 3
		goto a
	}
	goto R
S:
	aC = *(*int32)(unsafe.Add(a, _consts[11]))
	if aC != 0 {
		bG = aC
		aI = H
		aJ = z
		aK = i
		aL = j
		goto ac
	}
	aN = aC
	ae = H
	af = z
	ag = i
	ah = j
	goto e
U:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	I = base.B2i32(bu != c6)
	C = bu
	goto V
W:
	if I == 0 {
		goto aD
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(c8))))
	bx = 8
	Z = bw<<(uint(bx)%32) | int32(uint32(bw)>>(uint(bx)%32))
	K = Z & 65535
	by = base.B2i32(K == 0)
	if K == 0 {
		aF = A
		aG = by
		L = C
		N = K
		O = Z
		goto d
	}
	if uint32(K) < uint32(A) {
		bO = A
		bP = by
		bQ = C
		bR = K
		aO = Z
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 267
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = bA
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = da
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	aa = h + 16
	aD = bA
	ab = bz
	aE = Z
	goto X
aD:
	J = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bv = base.B2i32(A <= J)
	if A <= J {
		aF = bv
		aG = I
		L = J
		N = i
		O = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	b8 = base.I64_extend_i32_s(J)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b8
	aP = bv
	an = d
	aQ = I
	aR = J
	aS = i
	aT = j
	ar = b8
	goto f
Y:
	m.StepsLeft = b - 1
	Fn2847(m, ab, 16981199, aa)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		r = aa
		s = d
		t = aD
		u = C
		v = ab
		w = aE
		y = e
		x = 4
		goto a
	}
	goto Z
aa:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bB = 0
	ac = base.B2i32(aH == bB)
	if ac == bB {
		goto aE
	}
	bC = *(*int32)(unsafe.Add(a, _consts[11]))
	bD = base.B2i32(bC == 0)
	if bC == 0 {
		aN = bD
		ae = ac
		af = L
		ag = N
		ah = O
		goto e
	}
	bE = bD
	bF = ac
	goto ab
aE:
	dM = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aP = aH
	an = aH
	aQ = ac
	aR = L
	aS = N
	aT = O
	ar = dM
	goto f
ad:
	df = *(*int32)(unsafe.Add(a, _consts[12]))
	ad = df
	goto ae
af:
	m.StepsLeft = b - 1
	dh = m.T0[ad].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		r = ad
		s = d
		t = aI
		u = aJ
		v = aK
		w = aL
		y = e
		x = 5
		goto a
	}
	aM = dh
	goto ag
ah:
	dk = 18698216
	bH = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = bH - aM
	dl = 18698252
	dm = *(*int32)(unsafe.Add(a, _consts[14]))
	bI = dm - 1
	*(*int32)(unsafe.Add(a, _consts[14])) = bI
	bJ = bI
	bK = bH
	goto ai
aj:
	do = *(*int32)(unsafe.Add(a, _consts[15]))
	ai = do
	goto ak
al:
	m.StepsLeft = b - 1
	m.T0[ai].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		r = ai
		s = d
		t = ae
		u = af
		v = ag
		w = ah
		y = e
		x = 6
		goto a
	}
	goto am
ao:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+44))
	bN = base.B2i32(bM == 0)
	if bM == 0 {
		av = bN
		bm = d
		E = aj
		F = ak
		i = al
		j = am
		a5 = e
		goto F
	}
	aY = bN
	aZ = d
	a0 = aj
	a1 = ak
	a2 = al
	a3 = am
	a6 = e
	goto g
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	b9 = base.I64_extend_i32_u(aO) & 65535
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b9
	ca = b9
	goto ar
as:
	du = *(*int32)(unsafe.Add(a, uint32(an)))
	n = du + base.I32_wrap_i64(ar)
	o = c + 88
	aU = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if 0 <= aU {
		goto aF
	}
	bS = 255
	bT = aU & bS
	bU = int32(*(*int8)(unsafe.Add(a, uint32(n)+1)))
	aV = bU & bS
	if 0 <= bU {
		goto aG
	}
	bV = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	P = (bV&127 | bT<<14) & 2080895
	if 0 <= bV {
		goto aH
	}
	bW = int32(*(*int8)(unsafe.Add(a, uint32(n)+3)))
	ao = (aV<<14 | bW&127) & 2080895
	if 0 <= bW {
		goto aI
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	aW = bX | P<<14
	bY = base.I32_extend8_s(bX)
	if 0 <= bY {
		goto aJ
	}
	bZ = int32(*(*int8)(unsafe.Add(a, uint32(n)+5)))
	aX = bZ&255 | ao<<14
	ap = ao | P<<7
	if 0 <= bZ {
		goto aK
	}
	b0 = int32(*(*int8)(unsafe.Add(a, uint32(n)+6)))
	b1 = b0&255 | aW<<14
	if 0 <= b0 {
		goto aL
	}
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(n)+7)))
	b4 = b3&255 | aX<<14
	b5 = b1 & 2080895
	if 0 <= b3 {
		goto aM
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	b6 = 15
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(b4<<8&532709120|(dv|b5<<(uint(b6)%32))) | base.I64_extend_i32_u(int32(uint32(bY)>>3)&b6|ap<<4)<<32
	p = 9
b:
	dN = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(p) + dN
	goto at
aF:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(aU) & 255
	p = 1
	goto b
aG:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(bT<<7&16256 | aV)
	p = 2
	goto b
aH:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(P | aV<<7&16256)
	p = 3
	goto b
aI:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(ao | P<<7)
	p = 4
	goto b
aJ:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(aW|ao<<7) | base.I64_extend_i32_u(int32(uint32(P)>>18))<<32
	p = 5
	goto b
aK:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(aX|aW<<7&266354560) | base.I64_extend_i32_u(int32(uint32(ap)>>18))<<32
	p = 6
	goto b
aL:
	b2 = 7
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(b1&-266354561|aX<<(uint(b2)%32)&266354560) | base.I64_extend_i32_u(int32(uint32(ap)>>11))<<32
	p = b2
	goto b
aM:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_extend_i32_u(b4&-266354561|b5<<7) | base.I64_extend_i32_u(int32(uint32(ap)>>4))<<32
	p = 8
	goto b
au:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a4 == 0 {
		goto c
	}
	dx = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = dx + 1
	b7 = a4
	goto av
aw:
	m.StepsLeft = b - 1
	Fn2910(m, g, c)
	a = m.M
	b = m.StepsLeft
	dz = m.G1
	if dz == 1 {
		r = aY
		s = b7
		t = a0
		u = a1
		v = a2
		w = a3
		y = a6
		x = 7
		goto a
	}
	goto c
ax:
	m.G0 = h + 32
	goto ay
}
func Fn2953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, br, bs, bt, bu, bv, c, bw, bx, by, bz, bA, bB, bC, bD, bE int32
	var bF, I, j, aj, ak, aF, aG, aH, aI, aJ, al, bG, bH, bI, bJ, bK int32
	var bL, bM, f, bN, bO, aK, aL, aM, aN, am, Q, an, ao, g, bP, aO int32
	var aP, ap, R, bQ, aQ, bR, bS, aR, aq, bT, bU, aS, bV, ar, aT, aU int32
	var aV, k, y, S, l, C, D, bW, aW, bX, bY, T, bZ, b0, U, b1 int32
	var b2, V, b3, b4, b5, as, b6, b7, aX, b8, b9, aY, aZ, a0, a1, at int32
	var ca, cb, W, cc, cd, X, Y, ce, a2, cf, Z, J, cg, a3, ch, aa int32
	var ab, ci, cj, ck, A, au, cl, a4, av, cm, cn, co, d, cp, a5, cq int32
	var a6, cr, cs, a7, aw, K, E, L, ct, a8, cu, ac, F, cv, cw, cx int32
	var cy, ad, cz, cA, ae, cB, cC, cD, ax, cE, cF, cG, cH, cI, a9, ba int32
	var bb, ay, cJ, cK, af, cL, cM, cN, bc, ag, cO, bd, be, bf, bg, cP int32
	var n, o, p, q, r, s, t, cQ, cR, cS, cT, cU, cV, e, cW, cX int32
	var cY int32
	var ah, cZ, c0, c1, c2, bh, bi, bj, az, c3, bk, bl, aA, aB, aC, ai int64
	var aD, bm, h, i, G, H, bn, N, B, bo, bp, O, P, aE, bq, u int64
	var v, w, x int64
	_, _, _, _ = b7, b8, cF, cH
	z = 0
	ah = 0
	br = m.G1
	if br == 2 {
		goto c
	}
	I = l0
	j = l1
	aj = l2
	ak = l3
	aF = z
	aG = z
	aH = z
	aI = z
	aJ = z
	al = z
	bh = ah
	bi = ah
	bj = ah
	az = ah
d:
	bG = m.G1
	if bG == 2 {
		goto e
	}
	f = z
f:
	bN = m.G1
	if bN == 0 {
		goto g
	}
	am = aF
	Q = aG
	an = aH
	ao = aI
	g = aJ
	aC = bh
	ai = bi
	aD = bj
h:
	bP = m.G1
	if bP == 0 {
		goto i
	}
	ap = I
	R = am
j:
	bQ = m.G1
	aQ = 0
	if base.B2i32(bQ == aQ)|base.B2i32(f == aQ) != 0 {
		goto k
	}
l:
	bS = m.G1
	if bS == 0 {
		goto b
	}
	aR = ap
	aq = R
m:
	bT = m.G1
	if bT == 0 {
		goto n
	}
	aT = aq
	aU = Q
	aV = al
	bm = aC
	h = aD
o:
	k = aR
	y = aT
	S = aU
	l = an
	C = ao
	D = aV
	i = bm
	G = ai
	H = az
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(f == 1) != 0 {
		goto q
	}
r:
	bY = m.G1
	if bY != 0 {
		goto s
	}
	T = base.B2i32(y == 0)
t:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	U = T
v:
	b1 = m.G1
	if b1 == 0 {
		goto w
	}
	V = U
x:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	as = V
z:
	b6 = m.G1
	if b6 == 0 {
		goto A
	}
	aZ = as
	a0 = D
B:
	a1 = aZ
	at = a0
C:
	ca = m.G1
	if ca == 0 {
		goto D
	}
	W = a1
E:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	X = W
	Y = at
H:
	ce = m.G1
	if ce == 0 {
		goto I
	}
	Z = y
	J = C
J:
	cg = m.G1
	if cg == 0 {
		goto K
	}
	aa = k
	ab = Z
L:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	ck = m.G1
	if ck == 0 {
		goto b
	}
	A = aa
	au = ab
O:
	cl = m.G1
	if cl == 0 {
		goto P
	}
	av = au
	N = G
	B = H
Q:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
	d = av
S:
	cp = m.G1
	if cp == 0 {
		goto T
	}
	K = X
	E = l
	L = Y
U:
	ct = m.G1
	if ct == 0 {
		goto V
	}
	ac = A
	F = J
	O = i
	P = N
W:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(f == 6) != 0 {
		goto X
	}
Y:
	cx = m.G1
	if cx == 0 {
		goto Z
	}
	ad = ac
aa:
	cz = m.G1
	if cz == 0 {
		goto ab
	}
	ae = ad
ac:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 7) != 0 {
		goto ad
	}
	ax = F
ae:
	cE = m.G1
	if cE == 0 {
		goto af
	}
	ba = ae
ag:
	bb = ba
	ay = ax
ah:
	cJ = m.G1
	if cJ == 0 {
		goto ai
	}
	af = bb
aj:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(f == 8) != 0 {
		goto ak
	}
al:
	cN = m.G1
	if cN == 0 {
		goto b
	}
	bc = af
	ag = ay
	aE = O
	bq = P
am:
	cO = m.G1
	if cO == 0 {
		goto an
	}
b:
	cP = m.G1
	if cP == 0 {
		goto ao
	}
ap:
	m.StepsLeft = b
	return
c:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 72
	bv = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+8))
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cZ = *(*int64)(unsafe.Add(a, uint32(c)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	c0 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	c1 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	c2 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	I = bw
	j = bF
	aj = bx
	ak = by
	aF = bz
	aG = bA
	aH = bB
	aI = bD
	aJ = bC
	al = bE
	bh = cZ
	bi = c0
	bj = c1
	az = c2
	goto d
a:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = t
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aj
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = s
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = x
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 72
	m.StepsLeft = b
	return
e:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	f = bM
	goto f
g:
	bO = m.G0
	aK = bO - 48
	m.G0 = aK
	aL = *(*int32)(unsafe.Add(a, uint32(j)+12))
	c3 = int64(*(*int32)(unsafe.Add(a, uint32(aL)+8)))
	bk = *(*int64)(unsafe.Add(a, uint32(j)+24))
	bl = c3 - bk
	aM = *(*int32)(unsafe.Add(a, uint32(j)+96))
	aA = base.I64_extend_i32_s(aM)
	if bl < aA {
		goto aq
	}
	aB = aA
ar:
	aN = base.I32_wrap_i64(aB)
	am = aL
	Q = base.B2i32(0 <= aN)
	an = aN
	ao = aM
	g = aK
	aC = aB
	ai = bk
	aD = aA
	goto h
aq:
	aB = bl
	goto ar
i:
	if Q != 0 {
		aR = I
		aq = am
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(I)+44)) = 267
	aO = *(*int32)(unsafe.Add(a, uint32(I)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	ap = aP
	R = aO
	goto j
k:
	m.StepsLeft = b - 1
	Fn2847(m, R, 16980982, g)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		n = ap
		o = R
		p = Q
		q = an
		r = ao
		s = al
		u = aC
		v = ai
		w = aD
		x = az
		t = 0
		goto a
	}
	goto l
n:
	bU = *(*int32)(unsafe.Add(a, uint32(aq)))
	aS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if bV&2 != 0 {
		goto as
	}
	ar = aS
at:
	aT = 0
	aU = bU + base.I32_wrap_i64(ai)
	aV = ar
	bm = base.I64_extend_i32_s(aS)
	h = base.I64_extend_i32_s(ar)
	goto o
as:
	ar = -1
	goto at
q:
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32, int32, int32, int32))(m, k, aj, S, l)
	a = m.M
	b = m.StepsLeft
	aW = 1
	bX = m.G1
	if bX == aW {
		n = k
		o = y
		p = S
		q = l
		r = C
		s = D
		u = i
		v = G
		w = h
		x = H
		t = aW
		goto a
	}
	goto r
s:
	T = S
	goto t
u:
	if T != 0 {
		X = T
		Y = D
		goto H
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[11]))
	U = base.B2i32(b0 == 0)
	goto v
w:
	if U != 0 {
		a1 = U
		at = D
		goto C
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[12]))
	V = b2
	goto x
y:
	m.StepsLeft = b - 1
	b4 = m.T0[V].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		n = k
		o = y
		p = V
		q = l
		r = C
		s = D
		u = i
		v = G
		w = h
		x = H
		t = 2
		goto a
	}
	as = b4
	goto z
A:
	b7 = 18698216
	aX = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = aX - as
	b8 = 18698252
	b9 = *(*int32)(unsafe.Add(a, _consts[14]))
	aY = b9 - 1
	*(*int32)(unsafe.Add(a, _consts[14])) = aY
	aZ = aY
	a0 = aX
	goto B
D:
	cb = *(*int32)(unsafe.Add(a, _consts[15]))
	W = cb
	goto E
F:
	m.StepsLeft = b - 1
	m.T0[W].(func(*base.Module, int32))(m, y)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		n = k
		o = y
		p = W
		q = l
		r = C
		s = at
		u = i
		v = G
		w = h
		x = H
		t = 3
		goto a
	}
	goto G
I:
	a2 = C - l
	if a2 <= 0 {
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(j)))
	Z = cf
	J = a2
	goto J
K:
	if Z != 0 {
		A = k
		au = Z
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = 267
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	ch = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ch
	aa = g + 16
	ab = a3
	goto L
M:
	m.StepsLeft = b - 1
	Fn2847(m, ab, 16980982, aa)
	a = m.M
	b = m.StepsLeft
	cj = m.G1
	if cj == 1 {
		n = aa
		o = ab
		p = X
		q = l
		r = J
		s = Y
		u = i
		v = G
		w = h
		x = H
		t = 4
		goto a
	}
	goto N
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(au)))
	bn = base.I64_extend_i32_u(a4)
	av = a4
	N = bn
	B = bn<<37 + i + 1
	goto Q
R:
	m.StepsLeft = b - 1
	cn = Fn2909(m, A, B)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		n = A
		o = av
		p = X
		q = l
		r = J
		s = Y
		u = i
		v = N
		w = h
		x = B
		t = 5
		goto a
	}
	d = cn
	goto S
T:
	if d == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if a5 <= 3 {
		goto au
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+2)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+3)))
	a7 = cr<<8 | cs
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a7
	aw = a7
av:
	K = a5
	E = aw
	L = base.B2i32(aw < 4)
	goto U
au:
	cq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aw = cq
	goto av
V:
	if base.B2i32(L == 0)&base.B2i32(E <= K) != 0 {
		bc = A
		ag = J
		aE = i
		bq = N
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(A)+44)) = 267
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	cu = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = cu
	bo = N << 37
	bp = bo + i + 1
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = bp
	ac = g + 32
	F = a8
	O = bp
	P = bo
	goto W
X:
	m.StepsLeft = b - 1
	Fn2847(m, F, 16981013, ac)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		n = ac
		o = d
		p = K
		q = E
		r = F
		s = L
		u = O
		v = P
		w = h
		x = B
		t = 6
		goto a
	}
	goto Y
Z:
	cy = *(*int32)(unsafe.Add(a, _consts[11]))
	ad = base.B2i32(cy == 0)
	goto aa
ab:
	if ad != 0 {
		bb = ad
		ay = F
		goto ah
	}
	cA = *(*int32)(unsafe.Add(a, _consts[12]))
	ae = cA
	goto ac
ad:
	m.StepsLeft = b - 1
	cC = m.T0[ae].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		n = ae
		o = d
		p = K
		q = E
		r = F
		s = L
		u = O
		v = P
		w = h
		x = B
		t = 7
		goto a
	}
	ax = cC
	goto ae
af:
	cF = 18698216
	cG = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = cG - ax
	cH = 18698252
	cI = *(*int32)(unsafe.Add(a, _consts[14]))
	a9 = cI - 1
	*(*int32)(unsafe.Add(a, _consts[14])) = a9
	ba = a9
	goto ag
ai:
	cK = *(*int32)(unsafe.Add(a, _consts[15]))
	af = cK
	goto aj
ak:
	m.StepsLeft = b - 1
	m.T0[af].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		n = af
		o = d
		p = K
		q = E
		r = ay
		s = L
		u = O
		v = P
		w = h
		x = B
		t = 8
		goto a
	}
	goto al
an:
	bd = E - 4
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if aE == h {
		goto aw
	}
	bf = d
ax:
	if uint32(ag) < uint32(bd) {
		goto ay
	}
	bg = bd
az:
	k = bc
	y = bf
	S = be + 4
	l = bg
	C = ag
	D = be
	i = aE + 1
	G = bq
	H = B
	goto p
aw:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = d
	bf = 0
	goto ax
ay:
	bg = ag
	goto az
ao:
	m.G0 = g + 48
	goto ap
}
func Fn3009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aE, aF, aG, aH, aI, l, aJ, aK, aL, aM, aN, aO, ab, L, q int32
	var d, ac, ad, aP, aQ, aR, aS, aT, aU, aV, e, aW, ae, N, n, f int32
	var aX, aY, r, aZ, af, a0, ag, a1, a2, w, a3, a4, O, a5, a6, x int32
	var a7, a8, y, a9, ba, ah, bb, s, bc, bd, be, t, bf, bg, bh, g int32
	var bi, bj, z, bk, bl, bm, P, bn, bo, bp, Q, bq, br, bs, o, ai int32
	var aj, ak, A, R, bt, bu, u, bv, bw, bx, B, by, C, D, c, bz int32
	var S, al, T, E, F, U, am, bA, bB, G, V, an, ao, W, X, bC int32
	var ap, bD, bE, aq, Y, Z, bF, ar, as, at, bG, H, I, bH, bI, J int32
	var bJ, bK, bL, aa, bM, bN, bO, bP, bQ, au, av, aw, bR, bS, K, bT int32
	var bU, bV, ax, ay, az, bW, h, i, j, k, bX, bY, bZ, b0, b1, b2 int32
	var p, b3, b4, b5 int32
	var aA, aB, aC, aD int64
	_, _, _, _ = bo, br, bN, bP
	v = 0
	aE = m.G1
	if aE == 2 {
		goto h
	}
	ab = l0
	L = l1
	q = l2
	d = l3
	ac = v
	ad = v
i:
	aP = m.G1
	if aP == 2 {
		goto j
	}
	e = v
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	N = ab
	n = ac
	f = ad
m:
	aX = m.G1
	if aX == 0 {
		goto n
	}
	r = N
o:
	aZ = m.G1
	if r != 0 {
		goto p
	}
	af = 1
q:
	if af == 0 {
		O = r
		goto e
	}
	a0 = m.G1
	ag = 0
	if base.B2i32(a0 == ag)|base.B2i32(e == ag) != 0 {
		goto r
	}
	w = r
s:
	a3 = m.G1
	if a3 == 0 {
		goto t
	}
	O = w
e:
	a5 = m.G1
	if a5 == 0 {
		goto u
	}
	x = O
v:
	a7 = m.G1
	if a7 == 0 {
		goto w
	}
	y = x
x:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(e == 1) != 0 {
		goto y
	}
	s = y
z:
	bc = m.G1
	if bc == 0 {
		goto A
	}
	t = n
B:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	g = f
D:
	bi = m.G1
	if bi == 0 {
		goto E
	}
	z = s
F:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	P = z
H:
	bn = m.G1
	if bn == 0 {
		goto I
	}
	ak = P
	A = t
	R = g
J:
	bt = m.G1
	if bt == 0 {
		goto K
	}
	u = ak
L:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	B = R
N:
	by = m.G1
	if by == 0 {
		goto O
	}
	C = u
	D = A
	c = B
c:
	bz = m.G1
	if bz == 0 {
		goto P
	}
	H = C
	I = D
Q:
	bH = m.G1
	if bH == 0 {
		goto R
	}
	J = H
S:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(e == 5) != 0 {
		goto T
	}
	aa = J
U:
	bM = m.G1
	if bM == 0 {
		goto V
	}
	av = aa
W:
	aw = av
X:
	bR = m.G1
	if bR == 0 {
		goto Y
	}
	K = aw
Z:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
ab:
	bV = m.G1
	if bV != 0 {
		goto ac
	}
	ax = 1
ad:
	ay = ax
	az = I
ae:
	bW = m.G1
	if bW == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	aK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ab = aJ
	L = aO
	q = aK
	d = aL
	ac = aM
	ad = aN
	goto i
a:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = k
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = j
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 24
	m.StepsLeft = b
	return 0
j:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	e = aV
	goto k
l:
	ae = 1
	N = ae
	n = 0
	f = q & ae
	goto m
n:
	if f != 0 {
		ay = N
		az = n
		goto ae
	}
	aY = *(*int32)(unsafe.Add(a, _consts[17]))
	r = aY
	goto o
p:
	af = aZ
	goto q
r:
	m.StepsLeft = b - 1
	a1 = Fn1667(m)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		h = r
		i = n
		j = f
		k = 0
		goto a
	}
	w = a1
	goto s
t:
	a4 = base.B2i32(w == 0)
	if w == 0 {
		O = a4
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b
	return 7
u:
	a6 = *(*int32)(unsafe.Add(a, _consts[11]))
	x = base.B2i32(a6 == 0)
	goto v
w:
	if x != 0 {
		ak = x
		A = n
		R = f
		goto J
	}
	a8 = *(*int32)(unsafe.Add(a, _consts[18]))
	y = a8
	goto x
y:
	m.StepsLeft = b - 1
	ba = m.T0[y].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bb = m.G1
	if bb == ah {
		h = y
		i = n
		j = f
		k = ah
		goto a
	}
	s = ba
	goto z
A:
	bd = *(*int32)(unsafe.Add(a, _consts[19]))
	if uint32(bd) <= 127 {
		goto ag
	}
ah:
	aA = *(*int64)(unsafe.Add(a, _consts[20]))
	if aA <= 0 {
		goto d
	}
	aB = base.I64_extend_i32_s(s)
	aC = int64(*(*uint32)(unsafe.Add(a, _consts[13])))
	if aA-aB <= aC {
		goto ai
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = 0
d:
	be = *(*int32)(unsafe.Add(a, _consts[22]))
	t = be
	goto B
ag:
	*(*int32)(unsafe.Add(a, _consts[19])) = 128
	goto ah
ai:
	*(*int32)(unsafe.Add(a, _consts[21])) = 1
	aD = *(*int64)(unsafe.Add(a, _consts[23]))
	if aD == 0 {
		goto d
	}
	if aC < aD-aB {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b
	return 7
C:
	m.StepsLeft = b - 1
	bg = m.T0[t].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		h = s
		i = t
		j = f
		k = 2
		goto a
	}
	g = bg
	goto D
E:
	if g != 0 {
		bj = *(*int32)(unsafe.Add(a, _consts[12]))
		z = bj
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b
	return 7
G:
	m.StepsLeft = b - 1
	bl = m.T0[z].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		h = z
		i = t
		j = g
		k = 3
		goto a
	}
	P = bl
	goto H
I:
	bo = 18698216
	bp = *(*int32)(unsafe.Add(a, _consts[13]))
	Q = bp + P
	*(*int32)(unsafe.Add(a, _consts[13])) = Q
	bq = *(*int32)(unsafe.Add(a, _consts[24]))
	if uint32(bq) < uint32(Q) {
		goto aj
	}
ak:
	br = 18698252
	bs = *(*int32)(unsafe.Add(a, _consts[14]))
	o = bs + 1
	*(*int32)(unsafe.Add(a, _consts[14])) = o
	ai = *(*int32)(unsafe.Add(a, _consts[25]))
	aj = base.B2i32(uint32(o) <= uint32(ai))
	if uint32(o) <= uint32(ai) {
		C = o
		D = aj
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = o
	C = o
	D = aj
	c = g
	goto c
aj:
	*(*int32)(unsafe.Add(a, _consts[24])) = Q
	goto ak
K:
	bu = *(*int32)(unsafe.Add(a, _consts[22]))
	u = bu
	goto L
M:
	m.StepsLeft = b - 1
	bw = m.T0[u].(func(*base.Module, int32) int32)(m, 128)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		h = u
		i = A
		j = R
		k = 4
		goto a
	}
	B = bw
	goto N
O:
	if B != 0 {
		C = u
		D = A
		c = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	m.StepsLeft = b
	return 7
P:
	base.MemoryCopy(m, c, int32(17958256), int32(128))
	if q <= 0 {
		goto al
	}
	S = v
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = L + S<<2
	T = *(*int32)(unsafe.Add(a, uint32(al)))
	if T == 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(al)+4))
	F = 0
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(F+T))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[26]))))
	if U == am {
		goto ao
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[16]))))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[16]))))
	if bA == bB {
		goto g
	}
	G = 0
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(G+T))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[27]))))
	if V == an {
		goto aq
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[16]))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[16]))))
	if bD != bE {
		goto f
	}
ar:
	G = G + 1
	goto ap
al:
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b
	return 0
as:
	at = 0
	bG = *(*int32)(unsafe.Add(a, _consts[11]))
	H = base.B2i32(bG == at)
	I = at
	goto Q
f:
	goto as
g:
	F = F + 1
	goto an
b:
	as = S + 2
	if as < q {
		S = as
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	m.StepsLeft = b
	return 0
at:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aq == 0 {
		goto b
	}
	Y = aq
	Z = E + 1
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= base.I32_extend8_s(Y) {
		goto av
	}
aw:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if ar != 0 {
		Y = ar
		Z = Z + 1
		goto au
	}
	goto b
ao:
	if U == 0 {
		goto at
	}
	goto g
aq:
	if V != 0 {
		goto ar
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ao == 0 {
		goto b
	}
	W = ao
	X = E + 1
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= base.I32_extend8_s(W) {
		goto ay
	}
az:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if ap != 0 {
		W = ap
		X = X + 1
		goto ax
	}
	goto b
ay:
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(c+W&255))) = uint8(bC)
	goto az
av:
	bF = 1
	*(*uint8)(unsafe.Add(a, uint32(c+Y&255))) = uint8(bF)
	goto aw
R:
	if H != 0 {
		aw = H
		goto X
	}
	bI = *(*int32)(unsafe.Add(a, _consts[12]))
	J = bI
	goto S
T:
	m.StepsLeft = b - 1
	bK = m.T0[J].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		h = J
		i = I
		j = c
		k = 5
		goto a
	}
	aa = bK
	goto U
V:
	bN = 18698216
	bO = *(*int32)(unsafe.Add(a, _consts[13]))
	*(*int32)(unsafe.Add(a, _consts[13])) = bO - aa
	bP = 18698252
	bQ = *(*int32)(unsafe.Add(a, _consts[14]))
	au = bQ - 1
	*(*int32)(unsafe.Add(a, _consts[14])) = au
	av = au
	goto W
Y:
	bS = *(*int32)(unsafe.Add(a, _consts[15]))
	K = bS
	goto Z
aa:
	m.StepsLeft = b - 1
	m.T0[K].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		h = K
		i = I
		j = c
		k = 6
		goto a
	}
	goto ab
ac:
	ax = K
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	m.StepsLeft = b
	return ay
}
func Fn3165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, dk, dl, dm, dn, do, k, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, e, l, c, b2, a3, a4, a5, b3, b4, aw, h, dA, dB, dC int32
	var dD, dE, dF, dG, n, dH, dI, b5, ax, ae, V, dJ, a6, b6, dK, b7 int32
	var a7, b8, dL, b9, ca, ay, a8, af, ag, dM, cb, a9, dN, dO, dP, dQ int32
	var dR, cc, dS, dT, W, cd, dU, dV, dW, dX, dY, dZ, d0, ba, d1, ce int32
	var az, cf, d2, aA, d3, cg, d4, d5, bb, d6, ah, ch, d7, d8, bc, d9 int32
	var ea, ci, eb, cj, ec, ck, cl, cm, ed, ee, ef, eg, eh, ei, cn, ej int32
	var ek, el, bd, em, aB, en, co, cp, be, bf, cq, eo, bg, bh, cr, aC int32
	var bi, bj, bk, ep, eq, cs, ct, cu, aD, X, aE, f, g, i, er, cv int32
	var es, cw, bl, cx, et, eu, ai, q, ev, ew, bm, cy, ex, cz, ey, ez int32
	var aF, cA, cB, cC, eA, cD, cE, aG, aj, eB, bn, eC, eD, eE, eF, eG int32
	var Y, eH, eI, eJ, eK, eL, eM, aH, bo, bp, bq, br, cF, eN, eO, eP int32
	var eQ, eR, eS, eT, cG, eU, eV, bs, eW, cH, eX, eY, cI, eZ, e0, e1 int32
	var e2, e3, e4, e5, Z, e6, e7, e8, cJ, cK, e9, bt, fa, aI, aa, aJ int32
	var fb, cL, bu, fc, ak, fd, fe, ff, fg, fh, al, fi, fj, fk, fl, fm int32
	var am, ab, cM, cN, bv, fn, fo, fp, fq, fr, fs, ft, aK, fu, fv, cO int32
	var fw, fx, bw, G, fy, aL, fz, cP, fA, fB, aM, fC, fD, aN, fE, fF int32
	var cQ, fG, bx, fH, fI, fJ, by, bz, bA, fK, cR, fL, fM, fN, bB, bC int32
	var bD, bE, bF, fO, fP, fQ, fR, fS, fT, an, fU, fV, fW, fX, bG, bH int32
	var K, H, fY, bI, aO, fZ, f0, ao, ap, f1, cS, f2, f3, f4, bJ, f5 int32
	var cT, f6, aP, f7, cU, f8, f9, cV, ga, aq, cW, aQ, bK, ac, gb, gc int32
	var gd, ge, cX, ad, gf, gg, cY, gh, aR, aS, gi, L, ar, as, gj, cZ int32
	var c0, c1, j, r, d, I, E, c2, o, c3, gk, aT, c4, gl, gm, c5 int32
	var gn, at, F, gp, c6, gq, gr, gs, bL, gt, bM, aU, gu, gv, gw, aV int32
	var gx, c7, c8, au, gy, c9, aW, gz, bN, gA, gB, gC, gD, gE, bO, gF int32
	var gG, gH, av, da, db, gI, gJ, gK, gL, gM, gN, gO, dc, gP, dd, gQ int32
	var aX, aY, gR, de, bP, gS, gT, N, gU, bQ, df, gV, dg, dh, gW, gX int32
	var gY, gZ, g0, g1, bR, g2, g3, g4, di, g5, bS, g6, aZ, a0, a1, g7 int32
	var O, J, P, Q, R, S, T, U, g8, bT, bU, bV, a2, bW, bX, bY int32
	var bZ, b0, b1, g9, dj, ha, hb, s, t, u, v, w, x, y, z, A int32
	var B, C, hc, hd, he, hf, hg, hh, p, hi, hj, hk int32
	_ = fL
	D = 0
	dk = m.G1
	if dk == 2 {
		goto q
	}
	e = l0
	l = l1
	c = l2
	b2 = D
	a3 = D
	a4 = D
	a5 = D
	b3 = D
	b4 = D
	aw = D
	h = D
r:
	dA = m.G1
	if dA == 2 {
		goto s
	}
	n = D
t:
	dH = m.G1
	if dH == 0 {
		goto u
	}
	ax = b2
	ae = b3
	V = b4
v:
	dJ = m.G1
	if dJ == 0 {
		goto w
	}
	ay = ax
	a8 = a3
	af = a4
	ag = a5
x:
	dM = m.G1
	cb = 0
	if base.B2i32(dM == cb)|base.B2i32(n == cb) != 0 {
		goto y
	}
	aB = a8
z:
	en = m.G1
	if en == 0 {
		goto A
	}
	cp = ay
	be = aB
	bf = af
	cq = ag
B:
	eo = m.G1
	if eo == 0 {
		goto C
	}
	aC = cp
	bi = be
	bj = bf
	bk = cq
f:
	ep = m.G1
	if ep != 0 {
		goto D
	}
	eq = *(*int32)(unsafe.Add(a, uint32(l)))
	cs = 0
	ct = eq
	cu = base.B2i32(aC == 1)
E:
	aD = aC
	X = bi
	aE = bk
	f = cs
	g = ct
	i = cu
g:
	er = m.G1
	if er == 0 {
		goto F
	}
	ai = aD
	q = aE
G:
	ev = m.G1
	if ev == 0 {
		goto H
	}
	aG = ai
	aj = X
I:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(n == 1) != 0 {
		goto J
	}
	bt = l
K:
	fa = m.G1
	if fa == 0 {
		O = e
		J = bt
		P = c
		Q = aG
		R = aj
		S = i
		T = q
		U = h
		goto b
	}
	aI = bt
	aa = aG
	aJ = aj
L:
	fb = m.G1
	if fb == 0 {
		goto M
	}
	bu = e
N:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(n == 2) != 0 {
		goto O
	}
P:
	bG = bu
	bH = aI
	K = aa
	H = aJ
h:
	fY = m.G1
	if fY == 0 {
		goto Q
	}
	bI = bG
	aO = bH
R:
	fZ = m.G1
	if fZ == 0 {
		goto S
	}
	ao = bI
	ap = aO
T:
	f1 = m.G1
	if ap != 0 {
		goto U
	}
	cS = 1
V:
	if cS != 0 {
		goto W
	}
	cT = ap
X:
	f6 = m.G1
	if f6 != 0 {
		goto Y
	}
	aP = ae + 12
Z:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(n == 4) != 0 {
		goto aa
	}
	cV = aP
ab:
	ga = m.G1
	if ga == 0 {
		goto ac
	}
	aQ = ao
	bK = cV
	ac = H
ad:
	gb = m.G1
	if gb|aQ == 0 {
		ad = ac >> 1
		goto ae
	}
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(n == 5) != 0 {
		goto af
	}
	cX = aQ
ag:
	ad = cX
ae:
	gf = m.G1
	if gf == 0 {
		goto ah
	}
	L = ad
	ar = bK
	as = ac
c:
	gj = m.G1
	if gj == 0 {
		goto ai
	}
	c0 = ar
	c1 = as
	j = q
	r = h
aj:
	d = L
	I = c0
	E = c
	c2 = K
	o = c1
	c3 = i
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = m.G1
	if gk == 0 {
		goto al
	}
	at = c2
	F = c3
am:
	gp = m.G1
	if F != 0 {
		goto an
	}
	c6 = 1
ao:
	if c6 != 0 {
		goto ap
	}
	aU = at
aq:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(n == 7) != 0 {
		goto ar
	}
	aV = aU
as:
	gx = m.G1
	if gx == 0 {
		goto at
	}
	c8 = aV
au:
	au = c8
av:
	gy = m.G1
	if gy == 0 {
		goto aw
	}
	aW = E
ax:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(n == 8) != 0 {
		goto ay
	}
	bS = I
az:
	g6 = m.G1
	if g6 == 0 {
		O = d
		J = bS
		P = aW
		Q = au
		R = o
		S = F
		T = j
		U = r
		goto b
	}
	aZ = bS
	a0 = aW
	a1 = au
i:
	g7 = m.G1
	if g7 == 0 {
		goto aA
	}
	O = d
	J = aZ
	P = a0
	Q = a1
	R = o
	S = F
	T = j
	U = r
b:
	g8 = m.G1
	if g8 == 0 {
		goto aB
	}
	bT = O
	bU = J
	bV = P
	a2 = Q
	bW = R
	bX = S
	bY = T
	bZ = f
	b0 = g
	b1 = U
j:
	g9 = m.G1
	if base.B2i32(g9 == 0)|base.B2i32(n == 9) != 0 {
		goto aC
	}
aD:
	hb = m.G1
	if hb == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 44
	do = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(k)))
	dq = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ds = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dt = *(*int32)(unsafe.Add(a, uint32(k)+20))
	du = *(*int32)(unsafe.Add(a, uint32(k)+24))
	dv = *(*int32)(unsafe.Add(a, uint32(k)+28))
	dw = *(*int32)(unsafe.Add(a, uint32(k)+32))
	dx = *(*int32)(unsafe.Add(a, uint32(k)+36))
	dy = *(*int32)(unsafe.Add(a, uint32(k)+40))
	dz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = dp
	l = dz
	c = dq
	b2 = dr
	a3 = ds
	a4 = dt
	a5 = du
	b3 = dv
	b4 = dw
	aw = dx
	h = dy
	goto r
a:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = C
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(p))) = s
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = B
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 44
	m.StepsLeft = b
	return 0
s:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	n = dG
	goto t
u:
	dI = m.G0
	b5 = dI - 16
	m.G0 = b5
	ax = base.B2i32(e <= 0)
	ae = b5
	V = 1
	goto v
w:
	if ax != 0 {
		cp = ax
		be = a3
		bf = a4
		cq = a5
		goto B
	}
	a6 = 2
	b6 = *(*int32)(unsafe.Add(a, uint32(e<<(uint(a6)%32)+l-4)))
	dK = m.G0
	b7 = 16
	a7 = dK - b7
	m.G0 = a7
	b8 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = b8
	dL = *(*int32)(unsafe.Add(a, uint32(b8+8)))
	m.StepsLeft = b - 1
	b9 = Fn8586(m, dL)
	a = m.M
	b = m.StepsLeft
	m.G0 = a7 + b7
	ca = base.B2i32(b9 == 0)
	if b9 == 0 {
		aC = e
		bi = a6
		bj = b6
		bk = ca
		goto f
	}
	ay = e
	a8 = a6
	af = b6
	ag = ca
	goto x
y:
	a9 = 0
	dN = m.G1
	if dN == 2 {
		goto aF
	}
	W = af
	cd = a9
aG:
	dU = m.G1
	if dU == 2 {
		goto aH
	}
	ba = a9
aI:
	d1 = m.G1
	if d1 == 0 {
		goto aJ
	}
	az = cd
	cf = a9
aK:
	d2 = m.G1
	if d2 == 0 {
		goto aL
	}
	aA = az
aM:
	d3 = m.G1
	cg = 0
	if base.B2i32(d3 == cg)|base.B2i32(ba == cg) != 0 {
		goto aN
	}
	bb = W
aO:
	d6 = m.G1
	if d6 == 0 {
		goto aP
	}
	ah = bb
	ch = aA
aQ:
	d7 = m.G1
	if d7 == 0 {
		goto aR
	}
	bc = ch
aS:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(ba == 1) != 0 {
		goto aT
	}
	cj = ah
aU:
	ec = m.G1
	if ec == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	em = m.G1
	if em == 1 {
		s = e
		t = l
		u = c
		v = ay
		w = a8
		x = af
		y = ag
		z = V
		A = aw
		B = h
		C = 0
		goto a
	}
	aB = bd
	goto z
aF:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 8
	dR = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(dR)))
	dS = *(*int32)(unsafe.Add(a, uint32(cc)))
	dT = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	W = dS
	cd = dT
	goto aG
k:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = cm
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = ck
	*(*int32)(unsafe.Add(a, uint32(cn)+4)) = cl
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 8
	bd = 0
	goto d
aH:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 4
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	ba = d0
	goto aI
aJ:
	ce = *(*int32)(unsafe.Add(a, uint32(W)))
	az = ce
	cf = ce & 32768
	goto aK
aL:
	if cf != 0 {
		ah = W
		ch = az
		goto aQ
	}
	aA = int32(uint32(az)>>16) & 15
	goto aM
aN:
	m.StepsLeft = b - 1
	d4 = Fn4744(m, W, aA)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		ck = W
		cl = aA
		cm = 0
		goto k
	}
	bb = d4
	goto aO
aP:
	bd = bb
	goto d
aR:
	d8 = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	bc = d8
	goto aS
aT:
	m.StepsLeft = b - 1
	ea = Fn4744(m, ah, bc)
	a = m.M
	b = m.StepsLeft
	ci = 1
	eb = m.G1
	if eb == ci {
		ck = ah
		cl = bc
		cm = ci
		goto k
	}
	cj = ea
	goto aU
aV:
	bd = cj
	goto d
A:
	co = ay - 1
	if co != 0 {
		aC = co
		bi = aB
		bj = af
		bk = ag
		goto f
	}
	aD = 0
	X = aB
	aE = ag
	f = V
	g = 2
	i = 1
	goto g
C:
	bg = 0
	bh = base.B2i32(bg <= e)
	if bh != bg {
		cr = 2
		aD = bg
		X = cr
		aE = bh
		f = V
		g = cr
		i = 1
		goto g
	}
	bT = e
	bU = l
	bV = c
	a2 = e
	bW = be
	bX = bf
	bY = bh
	bZ = V
	b0 = aw
	b1 = h
	goto j
D:
	cs = V
	ct = aw
	cu = bj
	goto E
F:
	if i == 0 {
		bT = e
		bU = l
		bV = c
		a2 = aD
		bW = X
		bX = i
		bY = aE
		bZ = f
		b0 = g
		b1 = h
		goto j
	}
	cv = 0
	es = m.G0
	cw = 16
	bl = es - cw
	m.G0 = bl
	cx = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bl)+12)) = cx
	et = *(*int32)(unsafe.Add(a, uint32(cx+8)))
	m.StepsLeft = b - 1
	eu = Fn8587(m, et)
	a = m.M
	b = m.StepsLeft
	m.G0 = bl + cw
	ai = base.B2i32(eu != cv)
	q = base.B2i32(f == cv)
	goto G
H:
	if q != 0 {
		aI = l
		aa = ai
		aJ = X
		goto L
	}
	if ai != 0 {
		bG = e
		bH = l
		K = ai
		H = X
		goto h
	}
	ew = m.G0
	bm = ew - 16
	m.G0 = bm
	cy = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bm)+12)) = cy
	ex = *(*int32)(unsafe.Add(a, uint32(cy+8)))
	m.StepsLeft = b - 1
	cz = Fn8604(m, ex)
	a = m.M
	b = m.StepsLeft
	if cz != 0 {
		goto aW
	}
	aF = 0
aX:
	m.G0 = bm + 16
	cA = 0
	cB = base.B2i32(aF&1 == cA)
	if cB == cA {
		goto aY
	}
	m.StepsLeft = b - 1
	eA = Fn7944(m, aF)
	a = m.M
	b = m.StepsLeft
	cD = cB
	cE = eA
aZ:
	aG = cD
	aj = cE
	goto I
aW:
	ey = *(*int32)(unsafe.Add(a, uint32(cz+8)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey+32)))
	aF = ez
	goto aX
aY:
	cC = aF << 8
	cD = cC
	cE = cC | 14
	goto aZ
J:
	bn = 0
	eC = m.G1
	if eC == 2 {
		goto a0
	}
	aH = c
	bo = aj
	bp = e
	bq = l
	br = bn
	cF = bn
a1:
	eN = m.G1
	if eN == 2 {
		goto a2
	}
	cG = bn
a3:
	eU = m.G1
	if eU == 0 {
		goto a4
	}
	bs = cF
a5:
	eW = m.G1
	cH = 0
	if base.B2i32(eW == cH)|base.B2i32(cG == cH) != 0 {
		goto a6
	}
	cI = aH
a7:
	eZ = m.G1
	if eZ == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cK = 1
	e9 = m.G1
	if e9 == cK {
		s = e
		t = l
		u = c
		v = aG
		w = aj
		x = i
		y = q
		z = f
		A = g
		B = h
		C = cK
		goto a
	}
	bt = cJ
	goto K
a0:
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF - 24
	eG = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eG)))
	eH = *(*int32)(unsafe.Add(a, uint32(Y)))
	eI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	eL = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	eM = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	aH = eH
	bo = eI
	bp = eJ
	bq = eK
	br = eL
	cF = eM
	goto a1
a9:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aH
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = bq
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = br
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = bs
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 24
	cJ = 0
	goto l
a2:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 4
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	cG = eT
	goto a3
a4:
	m.StepsLeft = b - 1
	eV = Fn4143(m)
	a = m.M
	b = m.StepsLeft
	bs = eV
	goto a5
a6:
	m.StepsLeft = b - 1
	eX = Fn3842(m, aH, bo, bp, bq, br, bs)
	a = m.M
	b = m.StepsLeft
	eY = m.G1
	if eY == 1 {
		goto a9
	}
	cI = eX
	goto a7
a8:
	cJ = cI
	goto l
M:
	cL = base.B2i32(aa == 0)
	if aa == 0 {
		bG = cL
		bH = aI
		K = aa
		H = aJ
		goto h
	}
	bu = cL
	goto N
O:
	ak = 0
	fd = m.G1
	if fd == 2 {
		goto ba
	}
	am = 16898581
	ab = ak
	cM = ak
	cN = ak
	bv = ak
bb:
	fn = m.G1
	if fn == 2 {
		goto bc
	}
	aK = ak
bd:
	fu = m.G1
	if fu == 0 {
		goto be
	}
	bw = cM
	G = cN
bf:
	fy = m.G1
	if fy == 0 {
		goto bg
	}
	aL = bw
bh:
	fz = m.G1
	cP = 0
	if base.B2i32(fz == cP)|base.B2i32(aK == cP) != 0 {
		goto bi
	}
	aM = aL
bj:
	fC = m.G1
	if fC == 0 {
		goto bk
	}
	aN = bv
bl:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(aK == 1) != 0 {
		goto bm
	}
	bx = ab
bn:
	fH = m.G1
	if fH == 0 {
		goto bo
	}
	by = am
	bz = bx
	bA = aM
bp:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(aK == 2) != 0 {
		goto bq
	}
m:
	fN = m.G1
	if fN == 0 {
		goto br
	}
n:
	fX = m.G1
	if fX == 1 {
		s = bu
		t = aI
		u = c
		v = aa
		w = aJ
		x = i
		y = q
		z = f
		A = g
		B = h
		C = 2
		goto a
	}
	goto P
ba:
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg - 20
	fh = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(fh)))
	fi = *(*int32)(unsafe.Add(a, uint32(al)))
	fj = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(al)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(al)+16))
	fm = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = fi
	ab = fm
	cM = fj
	cN = fk
	bv = fl
	goto bb
e:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = bF
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(an))) = bB
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = bE
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 20
	goto n
bc:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	aK = ft
	goto bd
be:
	fv = m.G0
	cO = fv - 16
	m.G0 = cO
	m.StepsLeft = b - 1
	fw = Fn8727(m)
	a = m.M
	b = m.StepsLeft
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	bw = base.B2i32(fx == 2)
	G = cO
	goto bf
bg:
	if bw != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ab
	aL = G + 8
	goto bh
bi:
	m.StepsLeft = b - 1
	fA = Fn8829(m, aL)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		bB = am
		bC = ab
		bD = aL
		bE = bv
		bF = 0
		goto e
	}
	aM = fA
	goto bj
bk:
	fD = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aN = fD
	goto bl
bm:
	m.StepsLeft = b - 1
	fF = Fn3999(m, 0, aM, aN, am, ab)
	a = m.M
	b = m.StepsLeft
	cQ = 1
	fG = m.G1
	if fG == cQ {
		bB = am
		bC = ab
		bD = aM
		bE = aN
		bF = cQ
		goto e
	}
	bx = fF
	goto bn
bo:
	fI = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = bx
	fJ = *(*int32)(unsafe.Add(a, _consts[29]))
	by = fI
	bz = fJ
	bA = G + 12
	goto bp
bq:
	cR = 1
	m.StepsLeft = b - 1
	fL = Fn8711(m, by, bz, cR, bA)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == cR {
		bB = by
		bC = bz
		bD = bA
		bE = aN
		bF = 2
		goto e
	}
	goto m
br:
	m.G0 = G + 16
	goto n
Q:
	bI = 0
	aO = base.B2i32(H == 2)
	goto R
S:
	if aO != 0 {
		L = bI
		ar = aO
		as = H
		goto c
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[30]))
	ao = 0
	ap = f0
	goto T
U:
	cS = f1
	goto V
W:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(n == 3) != 0 {
		goto bs
	}
	bJ = ap
bt:
	f5 = m.G1
	if f5 == 0 {
		goto bu
	}
bv:
	cT = bJ
	goto X
bs:
	m.StepsLeft = b - 1
	f3 = Fn7938(m, 16795616, 6)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		s = ao
		t = ap
		u = c
		v = K
		w = H
		x = i
		y = q
		z = f
		A = g
		B = h
		C = 3
		goto a
	}
	bJ = f3
	goto bt
bu:
	*(*int32)(unsafe.Add(a, _consts[30])) = bJ
	goto bv
Y:
	aP = cT
	goto Z
aa:
	cU = 1
	m.StepsLeft = b - 1
	f8 = Fn3476(m, H, 18698816, cU, aP)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == cU {
		s = ao
		t = aP
		u = c
		v = K
		w = H
		x = i
		y = q
		z = f
		A = g
		B = h
		C = 4
		goto a
	}
	cV = f8
	goto ab
ac:
	aq = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	cW = base.B2i32(aq == 10)
	if aq == 10 {
		L = ao
		ar = cW
		as = aq
		goto c
	}
	aQ = base.B2i32(aq&1 == 0)
	bK = cW
	ac = aq
	goto ad
af:
	m.StepsLeft = b - 1
	gd = Fn5900(m, ac)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == 1 {
		s = aQ
		t = bK
		u = c
		v = K
		w = ac
		x = i
		y = q
		z = f
		A = g
		B = h
		C = 5
		goto a
	}
	cX = gd
	goto ag
ah:
	gg = base.B2i32(0 <= ad)
	if 0 <= ad {
		L = ad
		ar = gg
		as = ac
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if cY&8192 != 0 {
		goto bw
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aR = gh
bx:
	aS = aR + ad
	gi = base.B2i32(0 <= aS)
	if 0 <= aS {
		L = aS
		ar = gi
		as = aR
		goto c
	}
	O = aS
	J = 2
	P = c
	Q = K
	R = aR
	S = i
	T = q
	U = h
	goto b
bw:
	aR = int32(uint32(cY)>>15) & 127
	goto bx
ai:
	cZ = 1
	c0 = L<<(uint(cZ)%32) | cZ
	c1 = L << 2
	j = c + 12
	r = c + 20
	goto aj
al:
	aT = *(*int32)(unsafe.Add(a, uint32(E)))
	if aT&8192 == 0 {
		goto by
	}
	if d < int32(uint32(aT)>>15)&127 {
		c5 = j
		goto o
	}
	O = d
	J = 2
	P = E
	Q = j
	R = o
	S = aT
	T = j
	U = r
	goto b
o:
	gn = *(*int32)(unsafe.Add(a, uint32(c5+o)))
	at = gn
	F = base.B2i32(f == 0)
	goto am
bz:
	gm = *(*int32)(unsafe.Add(a, uint32(r)))
	c5 = gm
	goto o
by:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)))
	gl = base.B2i32(d < c4)
	if d < c4 {
		goto bz
	}
	O = d
	J = 2
	P = E
	Q = gl
	R = o
	S = aT
	T = j
	U = r
	goto b
an:
	c6 = gp
	goto ao
ap:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(n == 6) != 0 {
		goto bA
	}
	bL = at
bB:
	gt = m.G1
	if gt == 0 {
		goto bC
	}
	aU = bL
	goto aq
bA:
	m.StepsLeft = b - 1
	gr = Fn8776(m, at)
	a = m.M
	b = m.StepsLeft
	gs = m.G1
	if gs == 1 {
		s = d
		t = I
		u = E
		v = at
		w = o
		x = F
		y = j
		z = f
		A = g
		B = r
		C = 6
		goto a
	}
	bL = gr
	goto bB
bC:
	bM = bL & -3
	if bM != 0 {
		au = bM
		goto av
	}
	aZ = I
	a0 = E
	a1 = bM
	goto i
ar:
	m.StepsLeft = b - 1
	gv = Fn3122(m, aU, g)
	a = m.M
	b = m.StepsLeft
	gw = m.G1
	if gw == 1 {
		s = d
		t = I
		u = E
		v = aU
		w = o
		x = F
		y = j
		z = f
		A = g
		B = r
		C = 7
		goto a
	}
	aV = gv
	goto as
at:
	c7 = base.B2i32(aV == 0)
	if aV == 0 {
		aZ = I
		a0 = E
		a1 = c7
		goto i
	}
	c8 = c7
	goto au
aw:
	c9 = base.B2i32(0 <= d+1073741824)
	if 0 <= d+1073741824 {
		O = d
		J = I
		P = c9
		Q = au
		R = o
		S = F
		T = j
		U = r
		goto b
	}
	aW = c9
	goto ax
ay:
	bN = 0
	gA = m.G1
	if gA == 2 {
		goto bD
	}
	av = d
	da = bN
	db = bN
bE:
	gI = m.G1
	if gI == 2 {
		goto bF
	}
	dc = bN
bG:
	gP = m.G1
	if gP == 0 {
		goto bH
	}
	aX = da
	aY = db
bI:
	gR = m.G1
	de = 0
	if base.B2i32(gR == de)|base.B2i32(dc == de) != 0 {
		goto bJ
	}
	N = aX
bK:
	gU = m.G1
	if gU == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g5 = m.G1
	if g5 == 1 {
		s = d
		t = I
		u = aW
		v = au
		w = o
		x = F
		y = j
		z = f
		A = g
		B = r
		C = 8
		goto a
	}
	bS = di
	goto az
bD:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 12
	gE = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(bO)))
	gG = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	av = gF
	da = gG
	db = gH
	goto bE
bM:
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = 0
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 + 4
	g1 = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(g1)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = av
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(bR)+8)) = aY
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 + 12
	di = 0
	goto p
bF:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	dc = gO
	goto bG
bH:
	dd = av >> 31
	gQ = *(*int32)(unsafe.Add(a, _consts[31]))
	aX = gQ
	aY = dd ^ av - dd
	goto bI
bJ:
	bP = 1
	m.StepsLeft = b - 1
	gS = Fn3251(m, aX, bP, bP)
	a = m.M
	b = m.StepsLeft
	gT = m.G1
	if gT == bP {
		goto bM
	}
	N = gS
	goto bK
bL:
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if bQ&16384 != 0 {
		goto bN
	}
	gV = *(*int32)(unsafe.Add(a, uint32(N+16)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = aY
	dg = bQ
	dh = 1
bO:
	*(*int32)(unsafe.Add(a, uint32(N+12))) = dh
	if av < 0 {
		goto bP
	}
bQ:
	di = N
	goto p
bN:
	df = bQ&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(N))) = df
	dg = df
	dh = aY
	goto bO
bP:
	*(*int32)(unsafe.Add(a, uint32(N))) = dg & -8193
	goto bQ
aA:
	d = d + 1
	I = aZ + 2
	E = a0
	c2 = a1
	o = o + 4
	c3 = F
	goto ak
aB:
	m.G0 = ae + 16
	m.StepsLeft = b
	return J
aC:
	dj = 1
	m.StepsLeft = b - 1
	Fn8600(m, a2, 0, dj)
	a = m.M
	b = m.StepsLeft
	ha = m.G1
	if ha == dj {
		s = bT
		t = bU
		u = bV
		v = a2
		w = bW
		x = bX
		y = bY
		z = bZ
		A = b0
		B = b1
		C = 9
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bi, bj, bk, bl, bm, e, bn, bo, bp, bq, br, bs, bt, bu, bv int32
	var bw, c, n, o, y, ak, al, am, an, ao, ap, bx, by, bz, bA, bB int32
	var bC, bD, aq, bE, ar, as, at, g, bF, Q, au, av, z, aw, ax, R int32
	var ay, az, aA, aB, aC, aD, d, j, k, p, aE, S, bG, A, bH, aF int32
	var bI, bJ, q, bK, T, U, bL, V, bM, aG, aH, bN, aI, aJ, aK, B int32
	var bO, aL, bP, bQ, W, i, X, aM, Y, t, bR, C, bS, aN, aO, D int32
	var aP, aQ, aR, bT, E, bU, Z, aS, aT, aa, ab, aU, bV, F, bW, ac int32
	var bX, bY, r, ad, G, l, aV, ae, H, u, aW, aX, aY, aZ, a0, a1 int32
	var bZ, I, b0, af, ag, J, a2, K, a3, a4, ah, a5, b1, L, b2, a6 int32
	var ai, a7, b3, N, b4, aj, b5, O, P, s, v, w, b6, b7, a8, a9 int32
	var ba, bb, bc, bd, b8, be, b9, bf, bg, bh, x, ca, cb, cc, cd, ce int32
	var cf, cg, f, ch, ci, cj int32
	h = 0
	bi = m.G1
	if bi == 2 {
		goto d
	}
	c = l0
	n = l1
	o = l2
	y = l3
	ak = h
	al = h
	am = h
	an = h
	ao = h
	ap = h
e:
	bx = m.G1
	if bx == 2 {
		goto f
	}
	aq = h
g:
	bE = m.G1
	if bE == 0 {
		goto h
	}
	at = ak
	g = an
i:
	bF = m.G1
	if bF == 0 {
		goto j
	}
	aB = n
	aC = at
	aD = al
	d = am
	j = ao
	k = ap
k:
	p = aB
	aE = aC
	S = aD
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bG = m.G1
	if bG == 0 {
		goto m
	}
	A = aE
n:
	bH = m.G1
	aF = 0
	if base.B2i32(bH == aF)|base.B2i32(aq == aF) != 0 {
		goto o
	}
	q = S
p:
	bK = m.G1
	if bK == 0 {
		goto q
	}
	U = p
r:
	bL = m.G1
	if bL == 0 {
		aH = U
		goto s
	}
	V = U
t:
	bM = m.G1
	if q != 0 {
		goto u
	}
	aG = 1
v:
	if aG == 0 {
		B = V
		goto w
	}
	aH = V
s:
	bN = m.G1
	if bN == 0 {
		goto x
	}
	B = aH
w:
	bO = m.G1
	if bO == 0 {
		goto y
	}
	bh = q
z:
	x = bh
a:
	ca = m.G1
	if ca == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
	c = bn
	n = bw
	o = bo
	y = bp
	ak = bq
	al = br
	am = bs
	an = bt
	ao = bu
	ap = bv
	goto e
B:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = 0
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = k
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 40
	m.StepsLeft = b
	return 0
f:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	aq = bD
	goto g
h:
	ar = m.G0
	as = ar - 16
	m.G0 = as
	at = ar
	g = as
	goto i
j:
	if n == 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Q = Fn9847(m, 24)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto D
	}
	if o != 0 {
	}
	au = *(*int32)(unsafe.Add(a, uint32(c+8)))
	av = *(*int32)(unsafe.Add(a, _consts[32]))
	z = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if z != 0 {
		goto E
	}
	az = n
	aA = z
F:
	aB = az
	aC = av
	aD = aA
	d = Q
	j = au
	k = av + au
	goto k
C:
	*(*int32)(unsafe.Add(a, _consts[33])) = 6
	x = 0
	goto a
D:
	*(*int32)(unsafe.Add(a, _consts[33])) = 48
	x = 0
	goto a
E:
	aw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(z) <= uint32(aw) {
		goto G
	}
	R = z - aw
	if uint32(n) < uint32(R) {
		goto H
	}
	ay = R
I:
	az = ay
	aA = R
	goto F
G:
	ax = 0
	if o != ax {
	}
	m.StepsLeft = b - 1
	Fn9848(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[33])) = 6
	x = ax
	goto a
H:
	ay = n
	goto I
m:
	*(*int32)(unsafe.Add(a, _consts[33])) = 0
	A = p * k
	goto n
o:
	m.StepsLeft = b - 1
	bI = Fn9665(m, A, 3, 131106, -1, 0)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto B
	}
	q = bI
	goto p
q:
	if q != -1 {
		V = p
		goto t
	}
	T = int32(uint32(p) >> 1)
	if T != 0 {
		p = T
		aE = A
		S = q
		goto l
	}
	U = T
	goto r
u:
	aG = bM
	goto v
x:
	aI = *(*int32)(unsafe.Add(a, _consts[33]))
	if aI != 0 {
		goto J
	}
	aJ = 48
K:
	aK = 0
	if o != aK {
	}
	m.StepsLeft = b - 1
	Fn9848(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[33])) = aJ
	x = aK
	goto a
J:
	aJ = aI
	goto K
y:
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(d+16))) = c
	*(*int32)(unsafe.Add(a, uint32(d+12))) = B
	*(*int32)(unsafe.Add(a, uint32(d+8))) = k
	aL = 4
	*(*int32)(unsafe.Add(a, uint32(d+aL))) = j
	bP = *(*int32)(unsafe.Add(a, uint32(c+aL)))
	bQ = *(*int32)(unsafe.Add(a, _consts[34]))
	W = bQ
	i = 0
	X = bP
	aM = B
	Y = h
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if W == 0 {
		goto M
	}
	D = W
N:
	aP = *(*int32)(unsafe.Add(a, _consts[32]))
	aQ = 0
	if D <= aQ {
		goto O
	}
	aR = aQ
P:
	r = D
	ad = D
	G = aP
	l = aR
c:
	aV = 0
	if ad <= aV {
		goto Q
	}
	ae = aV
R:
	H = ae + l + t
	u = H + i
	*(*int32)(unsafe.Add(a, uint32(u))) = t + l + i
	aW = u + 8
	*(*int32)(unsafe.Add(a, uint32(aW))) = j
	if r != 0 {
		goto S
	}
	a1 = 12
	bZ = m.G0
	I = bZ - 16
	m.G0 = I
	m.StepsLeft = b - 1
	Fn8090(m, I+a1)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if uint32(g+a1) < uint32(b0) {
		goto T
	}
	af = -1
U:
	*(*int32)(unsafe.Add(a, _consts[34])) = af
	m.G0 = I + 16
	ag = *(*int32)(unsafe.Add(a, _consts[32]))
	J = u + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(J))) = a2
	K = u + 4
	a3 = 0
	if af <= a3 {
		goto V
	}
	a4 = a3
W:
	*(*int32)(unsafe.Add(a, uint32(K))) = i + (t + (l + a4))
	ah = *(*int32)(unsafe.Add(a, _consts[34]))
	if ah != 0 {
		goto X
	}
	a5 = 12
	b1 = m.G0
	L = b1 - 16
	m.G0 = L
	m.StepsLeft = b - 1
	Fn8090(m, L+a5)
	a = m.M
	b = m.StepsLeft
	b2 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if uint32(g+a5) < uint32(b2) {
		goto Y
	}
	a6 = -1
Z:
	*(*int32)(unsafe.Add(a, _consts[34])) = a6
	m.G0 = L + 16
	ai = *(*int32)(unsafe.Add(a, _consts[34]))
	if ai != 0 {
		goto aa
	}
	a7 = 12
	b3 = m.G0
	N = b3 - 16
	m.G0 = N
	m.StepsLeft = b - 1
	Fn8090(m, N+a7)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	if uint32(g+a7) < uint32(b4) {
		goto ab
	}
	aj = -1
ac:
	*(*int32)(unsafe.Add(a, _consts[34])) = aj
	m.G0 = N + 16
	b5 = *(*int32)(unsafe.Add(a, _consts[34]))
	O = aj
	P = b5
	s = ag
	v = K
	w = J
b:
	b6 = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = b6 - s
	b7 = *(*int32)(unsafe.Add(a, uint32(v)))
	a8 = 0
	if a8 < O {
		goto ad
	}
	a9 = a8 - s
ae:
	*(*int32)(unsafe.Add(a, uint32(v))) = b7 + a9
	ba = i + H
	*(*int32)(unsafe.Add(a, uint32(ba+24))) = X
	*(*int32)(unsafe.Add(a, uint32(ba+16))) = c
	bb = i + k
	bc = 1
	bd = aM - bc
	if bd != 0 {
		W = P
		i = bb
		X = u
		aM = bd
		Y = Y + bc
		goto L
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = b8
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	be = c + 12
	b9 = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = b9 + B
	bf = c + 4
	bg = bb + (H - k)
	*(*int32)(unsafe.Add(a, uint32(bf))) = bg
	if y != 0 {
		goto af
	}
ag:
	if o != 0 {
	}
	bh = d
	goto z
ah:
	bT = m.G0
	E = bT - 16
	m.G0 = E
	m.StepsLeft = b - 1
	Fn8090(m, E+12)
	a = m.M
	b = m.StepsLeft
	bU = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if uint32(g+8) < uint32(bU) {
		goto ai
	}
	Z = -1
aj:
	*(*int32)(unsafe.Add(a, _consts[34])) = Z
	m.G0 = E + 16
	aS = *(*int32)(unsafe.Add(a, _consts[32]))
	aT = 0
	if Z <= aT {
		goto ak
	}
	aa = aT
al:
	ab = *(*int32)(unsafe.Add(a, _consts[34]))
	if ab != 0 {
		goto am
	}
	aU = 12
	bV = m.G0
	F = bV - 16
	m.G0 = F
	m.StepsLeft = b - 1
	Fn8090(m, F+aU)
	a = m.M
	b = m.StepsLeft
	bW = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if uint32(g+aU) < uint32(bW) {
		goto an
	}
	ac = -1
ao:
	*(*int32)(unsafe.Add(a, _consts[34])) = ac
	m.G0 = F + 16
	bX = *(*int32)(unsafe.Add(a, _consts[32]))
	bY = *(*int32)(unsafe.Add(a, _consts[34]))
	r = bY
	ad = ac
	G = bX
	l = aa
	goto c
M:
	bR = m.G0
	C = bR - 16
	m.G0 = C
	m.StepsLeft = b - 1
	Fn8090(m, C+12)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if uint32(g+8) < uint32(bS) {
		goto ap
	}
	aN = -1
aq:
	*(*int32)(unsafe.Add(a, _consts[34])) = aN
	m.G0 = C + 16
	aO = *(*int32)(unsafe.Add(a, _consts[34]))
	if aO == 0 {
		goto ah
	}
	D = aO
	goto N
ap:
	aN = 1
	goto aq
O:
	aR = aP
	goto P
ai:
	Z = 1
	goto aj
ak:
	aa = aS
	goto al
am:
	r = ab
	ad = ab
	G = aS
	l = aa
	goto c
an:
	ac = 1
	goto ao
Q:
	ae = j - G
	goto R
S:
	aX = i + H
	*(*int32)(unsafe.Add(a, uint32(aX+12))) = j
	aY = 0
	if r <= aY {
		goto ar
	}
	aZ = aY
as:
	*(*int32)(unsafe.Add(a, uint32(aX+4))) = l + aZ + t + i
	a0 = ae + (l + (k*Y + t))
	O = r
	P = r
	s = G
	v = a0 + 4
	w = a0 + 12
	goto b
ar:
	aZ = j
	goto as
T:
	af = 1
	goto U
V:
	a4 = a2
	goto W
X:
	O = ah
	P = ah
	s = ag
	v = K
	w = J
	goto b
Y:
	a6 = 1
	goto Z
aa:
	O = ai
	P = ai
	s = ag
	v = K
	w = J
	goto b
ab:
	aj = 1
	goto ac
ad:
	a9 = s
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(bf))) = X
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	goto ag
A:
	m.G0 = g + 16
	m.StepsLeft = b
	return x
}
func Fn3922(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, bU, bV, bW, bX, bY, r, bZ, b0, b1, b2, b3, b4, b5, c, aQ int32
	var G, H, s, t, I, b6, b7, b8, b9, ca, cb, cc, e, cd, z, ce int32
	var cf, aR, aS, W, aj, X, cg, J, aT, ak, al, am, ch, aU, ci, cj int32
	var aV, aW, ck, K, an, cl, aX, cm, cn, aY, co, aZ, a0, ao, a1, d int32
	var u, A, f, cp, L, a2, ap, aq, ar, cq, a3, cr, cs, a4, a5, ct int32
	var a6, cu, a7, cv, Y, as, cw, cx, cy, cz, cA, cB, cC, cD, Z, cE int32
	var cF, cG, cH, cI, cJ, cK, cL, a8, cM, cN, a9, cO, ba, cP, cQ, cR int32
	var cS, cT, bb, cU, cV, cW, cX, cY, bc, cZ, v, bd, c0, N, c1, c2 int32
	var c3, c4, be, p, c5, c6, bf, bg, at, aa, w, c7, ab, au, av, c8 int32
	var c9, da, bh, db, bi, dc, bj, dd, ac, aw, de, df, dg, dh, di, dj int32
	var dk, dl, ad, dm, dn, do, dp, dq, dr, ds, dt, bk, du, dv, bl, dw int32
	var bm, dx, dy, dz, dA, dB, bn, dC, dD, dE, dF, dG, bo, dH, B, bp int32
	var dI, O, dJ, dK, dL, dM, bq, x, dN, dO, br, bs, ax, C, D, dP int32
	var ae, ay, az, dQ, dR, dS, bt, dT, dU, aA, dV, af, P, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, ag, d4, d5, d6, d7, d8, d9, ea, eb, bu, ec int32
	var ed, bv, ee, bw, ef, eg, eh, ei, ej, bx, ek, el, em, en, eo, by int32
	var ep, E, eq, er, bz, es, et, eu, bA, aB, ev, bB, bC, bD, bE, bF int32
	var bG, bH, bI, bJ, bK, bL, bM, bN, aC, F, Q, R, S, T, U, V int32
	var ew, ex, ey, ah, aD, aE, aF, aG, aH, aI, ez, eA, eB, ai, aJ, aK int32
	var aL, aM, aN, aO, eC, eD, eE, aP, bO, bP, bQ, bR, bS, bT, eF, eG int32
	var eH, g, h, i, j, k, l, n, o, eI, eJ, eK, eL, eM, eN, y int32
	var eO, eP, eQ int32
	q = 0
	bU = m.G1
	if bU == 2 {
		goto f
	}
	c = l0
	aQ = q
	G = q
	H = q
	s = q
	t = q
	I = q
g:
	b6 = m.G1
	if b6 == 2 {
		goto h
	}
	e = q
i:
	cd = m.G1
	if cd != 0 {
		goto j
	}
	z = base.B2i32(c == 0)
k:
	ce = m.G1
	if ce == 0 {
		goto l
	}
	W = z
	aj = H
	X = I
m:
	cg = m.G1
	if cg == 0 {
		goto n
	}
	al = G
	am = aj
o:
	ch = m.G1
	aU = 0
	if base.B2i32(ch == aU)|base.B2i32(e == aU) != 0 {
		goto p
	}
q:
	cj = m.G1
	if cj == 0 {
		goto r
	}
	aV = al
	aW = am
s:
	ck = m.G1
	if ck == 0 {
		goto t
	}
	ao = W
	a1 = aV
	d = aW
	u = s
	A = t
	f = X
u:
	cp = m.G1
	if cp == 0 {
		goto v
	}
	aq = ao
	ar = a1
w:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 1) != 0 {
		goto x
	}
y:
	cs = m.G1
	if cs == 0 {
		goto z
	}
	a4 = aq
	a5 = ar
A:
	ct = m.G1
	if ct == 0 {
		goto B
	}
	Y = a4
	as = a5
C:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(e == 2) != 0 {
		goto D
	}
	v = Y
E:
	bd = 1
	c0 = m.G1
	if c0 != 0 {
		goto F
	}
	N = base.B2i32(v&bd == 0)
G:
	c1 = m.G1
	if N|c1 == 0 {
		p = v >> (uint(bd) % 32)
		goto H
	}
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	be = A
J:
	p = be
H:
	c5 = m.G1
	if c5 == 0 {
		goto K
	}
	at = v
	aa = N
	w = u
L:
	c7 = m.G1
	if c7 == 0 {
		goto M
	}
	av = at
N:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
P:
	da = m.G1
	if da == 0 {
		goto Q
	}
	bh = av
R:
	db = m.G1
	if db == 0 {
		goto S
	}
	ac = bh
	aw = aa
T:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
	B = ac
V:
	bp = 1
	dI = m.G1
	if dI != 0 {
		goto W
	}
	O = base.B2i32(B&bp == 0)
X:
	dJ = m.G1
	if O|dJ == 0 {
		x = B >> (uint(bp) % 32)
		goto Y
	}
	dK = m.G1
	if base.B2i32(dK == 0)|base.B2i32(e == 6) != 0 {
		goto Z
	}
	bq = B
aa:
	x = bq
Y:
	dN = m.G1
	if dN == 0 {
		goto ab
	}
	ax = c
	C = O
	D = w
ac:
	dP = m.G1
	if dP == 0 {
		goto ad
	}
	az = ax
ae:
	dQ = m.G1
	if base.B2i32(dQ == 0)|base.B2i32(e == 7) != 0 {
		goto af
	}
ag:
	dS = m.G1
	if dS == 0 {
		goto ah
	}
	bt = az
ai:
	dT = m.G1
	if dT == 0 {
		goto aj
	}
	af = bt
	P = d
ak:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(e == 8) != 0 {
		goto al
	}
	E = af
am:
	eq = m.G1
	er = m.G1
	if er != 0 {
		goto an
	}
	bz = base.B2i32(E&1 == 0)
ao:
	if eq|bz != 0 {
		goto ap
	}
	aB = E >> 1
aq:
	ev = m.G1
	if ev == 0 {
		goto ar
	}
	F = aB
	Q = x
	R = C
	S = P
	T = D
	U = p
	V = f
b:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(e == 10) != 0 {
		goto as
	}
at:
	ey = m.G1
	if ey == 0 {
		goto au
	}
	ah = F
	aD = Q
	aE = R
	aF = S
	aG = T
	aH = U
	aI = V
av:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(e == 11) != 0 {
		goto aw
	}
ax:
	eB = m.G1
	if eB == 0 {
		goto ay
	}
	ai = ah
	aJ = aD
	aK = aE
	aL = aF
	aM = aG
	aN = aH
	aO = aI
az:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 12) != 0 {
		goto aA
	}
aB:
	eE = m.G1
	if eE == 0 {
		goto aC
	}
	aP = ai
	bO = aJ
	bP = aK
	bQ = aL
	bR = aM
	bS = aN
	bT = aO
aD:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(e == 13) != 0 {
		goto aE
	}
aF:
	eH = m.G1
	if eH == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 28
	bY = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(r)))
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = bZ
	aQ = b5
	G = b0
	H = b1
	s = b2
	t = b3
	I = b4
	goto g
a:
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = o
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 4
	eN = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = n
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ + 28
	m.StepsLeft = b
	return 0
h:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	e = cc
	goto i
j:
	z = aQ
	goto k
l:
	if z != 0 {
		F = c
		Q = z
		R = G
		S = H
		T = s
		U = t
		V = I
		goto b
	}
	if c&3 != 0 {
		F = c
		Q = z
		R = G
		S = H
		T = s
		U = t
		V = I
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if cf&31 != 12 {
		F = c
		Q = z
		R = G
		S = H
		T = s
		U = t
		V = I
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aS = aR & -2
	W = aS
	aj = aS
	X = aR
	goto m
n:
	J = aj
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = base.B2i32(J == 17964976)
	if J == 17964976 {
		aV = aT
		aW = J
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if ak != 0 {
		J = ak
		goto aH
	}
	al = aT
	am = ak
	goto o
p:
	m.StepsLeft = b - 1
	Fn4018(m, W, 17964976)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		g = c
		h = W
		i = al
		j = am
		k = s
		l = t
		n = X
		o = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	K = c + 20
	an = X & 1
	if an != 0 {
		goto aI
	}
	cl = *(*int32)(unsafe.Add(a, uint32(K)))
	aX = cl
aJ:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(aX+60))))
	cn = *(*int32)(unsafe.Add(a, _consts[35]))
	aY = cn + cm
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if co&31 != 12 {
		ah = c
		aD = K
		aE = an
		aF = K
		aG = s
		aH = t
		aI = aY
		goto av
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	a0 = aZ & -2
	ao = a0
	a1 = an
	d = K
	u = a0
	A = aZ
	f = aY
	goto u
aI:
	aX = K
	goto aJ
v:
	L = ao
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = base.B2i32(L == 17964976)
	if L == 17964976 {
		a4 = L
		a5 = a2
		goto A
	}
	ap = *(*int32)(unsafe.Add(a, uint32(L+52)))
	if ap != 0 {
		L = ap
		goto aK
	}
	aq = ap
	ar = a2
	goto w
x:
	m.StepsLeft = b - 1
	Fn4018(m, u, 17964976)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cr = m.G1
	if cr == a3 {
		g = c
		h = aq
		i = ar
		j = d
		k = u
		l = A
		n = f
		o = a3
		goto a
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	a6 = A & 1
	if a6 != 0 {
		goto aL
	}
	cu = *(*int32)(unsafe.Add(a, uint32(d)))
	a7 = cu
aM:
	cv = *(*int32)(unsafe.Add(a, uint32(a7+48)))
	Y = cv
	as = a6
	goto C
aL:
	a7 = d
	goto aM
D:
	cx = m.G1
	if cx == 2 {
		goto aN
	}
	Z = Y
aO:
	cE = m.G1
	cF = m.G1
	if cF == 2 {
		goto aP
	}
	a8 = 0
aQ:
	if base.B2i32(cE == 0)|base.B2i32(a8 == 0) != 0 {
		goto aR
	}
	a9 = Z
aS:
	cO = m.G1
	if cO == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cZ = m.G1
	if cZ == 1 {
		g = c
		h = Y
		i = as
		j = d
		k = u
		l = A
		n = f
		o = 2
		goto a
	}
	v = bc
	goto E
aN:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	Z = cD
	goto aO
aU:
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	bb = 4
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + bb
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = Z
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + bb
	bc = 0
	goto c
aP:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	a8 = cL
	goto aQ
aR:
	m.StepsLeft = b - 1
	cM = Fn4724(m, Z, 2611)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		goto aU
	}
	a9 = cM
	goto aS
aT:
	ba = 1
	bc = a9<<(uint(ba)%32) | ba
	goto c
F:
	N = as
	goto G
I:
	m.StepsLeft = b - 1
	c3 = Fn5900(m, v)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		g = c
		h = v
		i = N
		j = d
		k = u
		l = A
		n = f
		o = 3
		goto a
	}
	be = c3
	goto J
K:
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if c6&31 != 12 {
		ai = c
		aJ = v
		aK = N
		aL = d
		aM = u
		aN = p
		aO = f
		goto az
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bg = bf & -2
	at = bg
	aa = bg
	w = bf
	goto L
M:
	ab = at
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == 17964976 {
		bh = ab
		goto R
	}
	au = *(*int32)(unsafe.Add(a, uint32(ab+52)))
	if au != 0 {
		ab = au
		goto aV
	}
	av = au
	goto N
O:
	m.StepsLeft = b - 1
	Fn4018(m, aa, 17964976)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		g = c
		h = av
		i = aa
		j = d
		k = w
		l = p
		n = f
		o = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bi = w & 1
	if bi != 0 {
		goto aW
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)))
	bj = dc
aX:
	dd = *(*int32)(unsafe.Add(a, uint32(bj+52)))
	ac = dd
	aw = bi
	goto T
aW:
	bj = d
	goto aX
U:
	df = m.G1
	if df == 2 {
		goto aY
	}
	ad = ac
aZ:
	dm = m.G1
	dn = m.G1
	if dn == 2 {
		goto a0
	}
	bk = 0
a1:
	if base.B2i32(dm == 0)|base.B2i32(bk == 0) != 0 {
		goto a2
	}
	bl = ad
a3:
	dw = m.G1
	if dw == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dH = m.G1
	if dH == 1 {
		g = c
		h = ac
		i = aw
		j = d
		k = w
		l = p
		n = f
		o = 5
		goto a
	}
	B = bo
	goto V
aY:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 4
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	ad = dl
	goto aZ
a5:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = 0
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	bn = 4
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + bn
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = ad
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + bn
	bo = 0
	goto d
a0:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bk = dt
	goto a1
a2:
	m.StepsLeft = b - 1
	du = Fn4724(m, ad, 2611)
	a = m.M
	b = m.StepsLeft
	dv = m.G1
	if dv == 1 {
		goto a5
	}
	bl = du
	goto a3
a4:
	bm = 1
	bo = bl<<(uint(bm)%32) | bm
	goto d
W:
	O = aw
	goto X
Z:
	m.StepsLeft = b - 1
	dL = Fn5900(m, B)
	a = m.M
	b = m.StepsLeft
	dM = m.G1
	if dM == 1 {
		g = c
		h = B
		i = O
		j = d
		k = w
		l = p
		n = f
		o = 6
		goto a
	}
	bq = dL
	goto aa
ab:
	dO = *(*int32)(unsafe.Add(a, uint32(c)))
	if dO&31 != 12 {
		aP = c
		bO = x
		bP = O
		bQ = d
		bR = w
		bS = p
		bT = f
		goto aD
	}
	br = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bs = br & -2
	ax = bs
	C = bs
	D = br
	goto ac
ad:
	ae = ax
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ae == 17964976 {
		bt = ae
		goto ai
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if ay != 0 {
		ae = ay
		goto a6
	}
	az = ay
	goto ae
af:
	m.StepsLeft = b - 1
	Fn4018(m, C, 17964976)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		g = az
		h = x
		i = C
		j = d
		k = D
		l = p
		n = f
		o = 7
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	if D&1 == 0 {
		goto a7
	}
	aA = d
a8:
	dV = *(*int32)(unsafe.Add(a, uint32(aA+56)))
	af = dV
	P = aA
	goto ak
a7:
	dU = *(*int32)(unsafe.Add(a, uint32(d)))
	aA = dU
	goto a8
al:
	dX = m.G1
	if dX == 2 {
		goto a9
	}
	ag = af
ba:
	d4 = m.G1
	d5 = m.G1
	if d5 == 2 {
		goto bb
	}
	bu = 0
bc:
	if base.B2i32(d4 == 0)|base.B2i32(bu == 0) != 0 {
		goto bd
	}
	bv = ag
be:
	ee = m.G1
	if ee == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ep = m.G1
	if ep == 1 {
		g = af
		h = x
		i = C
		j = P
		k = D
		l = p
		n = f
		o = 8
		goto a
	}
	E = by
	goto am
a9:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	ag = d3
	goto ba
bg:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = 0
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + bx
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = ag
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + bx
	by = 0
	goto e
bb:
	d6 = m.G2
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = d8 - 4
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	bu = eb
	goto bc
bd:
	m.StepsLeft = b - 1
	ec = Fn4724(m, ag, 2611)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		goto bg
	}
	bv = ec
	goto be
bf:
	bw = 1
	by = bv<<(uint(bw)%32) | bw
	goto e
an:
	bz = P
	goto ao
ap:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(e == 9) != 0 {
		goto bh
	}
	bA = E
bi:
	aB = bA
	goto aq
bh:
	m.StepsLeft = b - 1
	et = Fn5900(m, E)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		g = E
		h = x
		i = C
		j = P
		k = D
		l = p
		n = f
		o = 9
		goto a
	}
	bA = et
	goto bi
ar:
	bB = f + p
	bC = int32(uint32(bB*-862048943)>>15) | bB*1520566272 ^ f
	bD = int32(uint32(bC*461845907)>>21) | bC*967612416
	bE = bD + x
	bF = int32(uint32(bE*-862048943)>>15) | bE*1520566272 ^ bD
	bG = int32(uint32(bF*461845907)>>21) | bF*967612416
	bH = bG + aB
	bI = int32(uint32(bH*-862048943)>>15) | bH*1520566272 ^ bG
	bJ = int32(uint32(bI*461845907)>>21) | bI*967612416
	bK = 16
	bL = (int32(uint32(bJ)>>(uint(bK)%32)) ^ bJ) * -2048144789
	bM = (int32(uint32(bL)>>13) ^ bL) * -1028477387
	bN = int32(uint32(bM)>>(uint(bK)%32)) ^ bM
	aC = 1
	m.StepsLeft = b
	return (int32(uint32(bN)>>(uint(aC)%32))&1073741824|bN&1073741823)<<(uint(aC)%32) | aC
as:
	m.StepsLeft = b - 1
	Fn4019(m, F, 16823512)
	a = m.M
	b = m.StepsLeft
	ex = m.G1
	if ex == 1 {
		g = F
		h = Q
		i = R
		j = S
		k = T
		l = U
		n = V
		o = 10
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	m.StepsLeft = b - 1
	Fn4019(m, ah, 16823512)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		g = ah
		h = aD
		i = aE
		j = aF
		k = aG
		l = aH
		n = aI
		o = 11
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	Fn4019(m, ai, 16823512)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == 1 {
		g = ai
		h = aJ
		i = aK
		j = aL
		k = aM
		l = aN
		n = aO
		o = 12
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	m.StepsLeft = b - 1
	Fn4019(m, aP, 16823512)
	a = m.M
	b = m.StepsLeft
	eG = m.G1
	if eG == 1 {
		g = aP
		h = bO
		i = bP
		j = bQ
		k = bR
		l = bS
		n = bT
		o = 13
		goto a
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bY, bZ, b0, b1, b2, c, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, g, H, u, ah, a0, O, D, P, Q, y, a1, z, cf int32
	var cg, ch, ci, cj, ck, cl, d, cm, cn, a2, ai, I, co, a3, a4, cp int32
	var a5, a6, aj, aD, ak, cq, R, cr, a7, aE, aF, aG, cs, a8, ct, cu int32
	var al, aH, cv, a9, cw, aI, am, cx, an, ba, bb, bc, cy, bd, ao, aJ int32
	var x, aK, v, cz, be, cA, cB, cC, cD, cE, bf, cF, cG, ap, bg, cH int32
	var cI, cJ, cK, cL, cM, cN, bh, cO, cP, aL, cQ, bi, cR, cS, bj, cT int32
	var cU, cV, cW, cX, cY, cZ, bk, c0, c1, c2, bl, bm, c3, A, c4, bn int32
	var bo, bp, E, h, bq, B, br, c5, bs, aM, J, c6, bt, c7, c8, bu int32
	var bv, bw, aq, ar, c9, da, db, as, aN, dc, dd, de, at, K, df, bx int32
	var dg, dh, au, di, dj, dk, aO, dl, L, S, T, U, V, W, X, Y int32
	var dm, dn, do, aP, Z, aa, av, e, ab, ac, ad, dp, by, bz, bA, dq int32
	var bB, aw, ax, dr, bC, ds, dt, du, dv, dw, bD, dx, dy, ay, bE, dz int32
	var dA, dB, dC, dD, dE, dF, bF, dG, dH, aQ, dI, bG, dJ, dK, bH, dL int32
	var dM, dN, dO, dP, dQ, dR, bI, dS, dT, dU, bJ, dV, i, dW, dX, az int32
	var dY, dZ, d0, bK, d1, bL, bM, bN, F, ae, C, bO, aR, N, bP, d2 int32
	var bQ, aS, G, d3, bR, bS, d4, bT, bU, bV, aA, aT, aU, d5, aV, aW int32
	var d6, d7, aX, d8, af, aY, aB, d9, ea, bW, aZ, ag, eb, ec, ed, aC int32
	var ee, ef, eg, bX, eh, j, k, l, n, o, p, q, r, s, t, ei int32
	var ej, ek, el, em, en, f, eo, ep, eq int32
	w = 0
	bY = m.G1
	if bY == 2 {
		goto i
	}
	g = l0
	H = l1
	u = l2
	ah = l3
	a0 = w
	O = w
	D = w
	P = w
	Q = w
	y = w
	a1 = w
	z = w
j:
	cf = m.G1
	if cf == 2 {
		goto k
	}
	d = w
l:
	cm = m.G1
	if cm == 0 {
		goto m
	}
	ai = a0
	I = a1
n:
	co = m.G1
	if co == 0 {
		goto o
	}
	aj = ai
	aD = O
	ak = P
p:
	cq = m.G1
	if cq == 0 {
		goto q
	}
	aF = aD
	aG = Q
r:
	cs = m.G1
	a8 = 0
	if base.B2i32(cs == a8)|base.B2i32(d == a8) != 0 {
		goto s
	}
t:
	cu = m.G1
	if cu == 0 {
		goto u
	}
	al = aF
	aH = aG
v:
	cv = m.G1
	if cv == 0 {
		goto w
	}
	ao = g
	aJ = aj
	x = D
	aK = ak
	v = aH
x:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(d == 1) != 0 {
		goto y
	}
	A = aK
z:
	c4 = m.G1
	if c4 == 0 {
		goto A
	}
	bo = ao
	bp = al
	E = z
B:
	h = bo
	bq = aJ
	B = bp
	br = y
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = m.G1
	if c5 == 0 {
		goto D
	}
	aM = bq
	J = br
E:
	c6 = m.G1
	if c6 == 0 {
		goto F
	}
	aq = aM
	ar = J
G:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(d == 2) != 0 {
		goto H
	}
I:
	db = m.G1
	if db == 0 {
		aP = h
		Z = aq
		aa = B
		av = x
		e = A
		ab = v
		ac = ar
		ad = E
		goto c
	}
	as = aq
	aN = ar
d:
	dc = m.G1
	if dc == 0 {
		goto J
	}
	at = as
	K = aN
K:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(d == 3) != 0 {
		goto L
	}
	au = at
M:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(d == 4) != 0 {
		goto N
	}
	aO = au
O:
	dl = m.G1
	if dl == 0 {
		goto P
	}
	L = h
	S = aO
	T = B
	U = x
	V = A
	W = v
	X = K
	Y = E
b:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
R:
	do = m.G1
	if do == 0 {
		goto S
	}
	aP = L
	Z = S
	aa = T
	av = U
	e = V
	ab = W
	ac = X
	ad = Y
c:
	dp = m.G1
	if dp == 0 {
		goto T
	}
	aw = aP
	ax = u
U:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(d == 6) != 0 {
		goto V
	}
	i = av
W:
	dW = m.G1
	if dW == 0 {
		goto X
	}
	az = aw
Y:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(d == 7) != 0 {
		goto Z
	}
	bK = az
aa:
	d1 = m.G1
	if d1 == 0 {
		goto ab
	}
	bM = bK
	bN = aa
	F = ab
	ae = ad
ac:
	C = bM
	bO = ax
	aR = Z
	N = bN
	bP = ac
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = m.G1
	if d2 == 0 {
		goto ae
	}
	aS = bO
	G = bP
af:
	d3 = m.G1
	if d3 == 0 {
		goto ag
	}
	aA = C
	aT = aS
	aU = aR
ah:
	d5 = m.G1
	if d5 == 0 {
		goto ai
	}
	aW = aA
aj:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(d == 8) != 0 {
		goto ak
	}
al:
	aX = aW
e:
	d8 = m.G1
	if d8 == 0 {
		goto am
	}
	af = aX
	aY = aT
	aB = aU
f:
	d9 = m.G1
	if d9 == 0 {
		goto an
	}
	aZ = aY
	ag = aB
ao:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(d == 9) != 0 {
		goto ap
	}
	aC = aZ
aq:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 10) != 0 {
		goto ar
	}
	bX = aC
as:
	eh = m.G1
	if eh == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 48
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
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = b3
	H = ce
	u = b4
	ah = b5
	a0 = b6
	O = b7
	D = b8
	P = b9
	Q = ca
	y = cb
	a1 = cc
	z = cd
	goto j
a:
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = t
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em + 4
	en = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = s
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 48
	m.StepsLeft = b
	return 0
k:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	d = cl
	goto l
m:
	cn = m.G0
	a2 = cn - 16
	m.G0 = a2
	ai = base.B2i32(g == 0)
	I = a2
	goto n
o:
	if ai != 0 {
		L = g
		S = ai
		T = O
		U = D
		V = P
		W = Q
		X = y
		Y = z
		goto b
	}
	a3 = g & 3
	if a3 != 0 {
		L = g
		S = a3
		T = O
		U = D
		V = P
		W = Q
		X = y
		Y = z
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	cp = base.B2i32(a4&31 != 12)
	if a4&31 != 12 {
		L = g
		S = cp
		T = O
		U = D
		V = P
		W = Q
		X = y
		Y = z
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	a6 = a5 & -2
	aj = a5
	aD = a6
	ak = a6
	goto p
q:
	R = aD
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = base.B2i32(R == 17965272)
	if R == 17965272 {
		al = R
		aH = cr
		goto v
	}
	a7 = R + 52
	aE = *(*int32)(unsafe.Add(a, uint32(a7)))
	if aE != 0 {
		R = aE
		goto au
	}
	aF = aE
	aG = a7
	goto r
s:
	m.StepsLeft = b - 1
	Fn4018(m, ak, 17965272)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		j = g
		k = u
		l = aj
		n = aF
		o = D
		p = ak
		q = aG
		r = y
		s = z
		t = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	a9 = g + 20
	if aj&1 == 0 {
		goto av
	}
	aI = a9
aw:
	m.StepsLeft = b - 1
	am = Fn3086(m, u, ah)
	a = m.M
	b = m.StepsLeft
	cx = base.B2i32(am != 2)
	if am != 2 {
		aP = aI
		Z = cx
		aa = al
		av = D
		e = am
		ab = aH
		ac = y
		ad = z
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(aI+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(an)))
	bb = 0
	bc = base.B2i32(ba&8192 == bb)
	if bc == bb {
		goto ax
	}
	cy = *(*int32)(unsafe.Add(a, uint32(an+12)))
	bd = cy
ay:
	ao = bd
	aJ = bc
	x = an
	aK = am
	v = an + 12
	goto x
av:
	cw = *(*int32)(unsafe.Add(a, uint32(a9)))
	aI = cw
	goto aw
ax:
	bd = int32(uint32(ba)>>15) & 127
	goto ay
y:
	be = 0
	cA = m.G1
	if cA == 2 {
		goto az
	}
	ap = ao
	bg = be
aA:
	cH = m.G1
	if cH == 2 {
		goto aB
	}
	bh = be
aC:
	cO = m.G1
	if cO == 0 {
		goto aD
	}
	aL = bg
aE:
	cQ = m.G1
	bi = 0
	if base.B2i32(cQ == bi)|base.B2i32(bh == bi) != 0 {
		goto aF
	}
	bj = ap
aG:
	cT = m.G1
	if cT == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bm = 1
	c3 = m.G1
	if c3 == bm {
		j = ao
		k = u
		l = aJ
		n = al
		o = x
		p = aK
		q = v
		r = y
		s = z
		t = bm
		goto a
	}
	A = bl
	goto z
az:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 8
	cE = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(cE)))
	cF = *(*int32)(unsafe.Add(a, uint32(bf)))
	cG = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	ap = cF
	bg = cG
	goto aA
aI:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = 0
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ap
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = aL
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 8
	bl = 0
	goto g
aB:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 4
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	bh = cN
	goto aC
aD:
	cP = *(*int32)(unsafe.Add(a, _consts[36]))
	aL = cP
	goto aE
aF:
	m.StepsLeft = b - 1
	cR = Fn3062(m, aL, ap)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		goto aI
	}
	bj = cR
	goto aG
aH:
	bl = bj
	goto g
A:
	bn = 0
	bo = bn
	bp = bn
	E = x + 20
	goto B
D:
	bs = *(*int32)(unsafe.Add(a, uint32(x)))
	aM = bs & 8192
	J = bs
	goto E
F:
	if aM == 0 {
		goto aJ
	}
	bu = base.B2i32(uint32(h) < uint32(int32(uint32(J)>>15)&127))
	if uint32(h) < uint32(int32(uint32(J)>>15)&127) {
		as = v
		aN = bu
		goto d
	}
	bv = v
	bw = bu
aK:
	aq = bv
	ar = bw
	goto G
aJ:
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	c7 = base.B2i32(bt <= h)
	if bt <= h {
		bv = c7
		bw = J
		goto aK
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(E)))
	as = c8
	aN = J
	goto d
H:
	m.StepsLeft = b - 1
	Fn3074(m, u, ah, A)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		j = h
		k = u
		l = aq
		n = B
		o = x
		p = A
		q = v
		r = ar
		s = E
		t = 2
		goto a
	}
	goto I
J:
	dd = *(*int32)(unsafe.Add(a, _consts[37]))
	de = *(*int32)(unsafe.Add(a, uint32(as+B)))
	at = de
	K = dd
	goto K
L:
	bx = 0
	m.StepsLeft = b - 1
	dg = Fn8624(m, at, K, bx, bx)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		j = h
		k = u
		l = at
		n = B
		o = x
		p = A
		q = v
		r = K
		s = E
		t = 3
		goto a
	}
	au = dg
	goto M
N:
	m.StepsLeft = b - 1
	dj = Fn3076(m, A, au)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		j = h
		k = u
		l = au
		n = B
		o = x
		p = A
		q = v
		r = K
		s = E
		t = 4
		goto a
	}
	aO = dj
	goto O
P:
	h = h + 1
	bq = aO
	B = B + 4
	br = K
	goto C
Q:
	m.StepsLeft = b - 1
	Fn4019(m, L, 16778307)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		j = L
		k = u
		l = S
		n = T
		o = U
		p = V
		q = W
		r = X
		s = Y
		t = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
T:
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = 0
	bA = base.B2i32(by&8192 == bz)
	if bA == bz {
		goto aL
	}
	dq = *(*int32)(unsafe.Add(a, uint32(e+12)))
	bB = dq
aM:
	aw = bB + 1
	ax = bA
	goto U
aL:
	bB = int32(uint32(by)>>15) & 127
	goto aM
V:
	bC = 0
	ds = m.G1
	if ds == 2 {
		goto aN
	}
	ay = aw
	bE = bC
aO:
	dz = m.G1
	if dz == 2 {
		goto aP
	}
	bF = bC
aQ:
	dG = m.G1
	if dG == 0 {
		goto aR
	}
	aQ = bE
aS:
	dI = m.G1
	bG = 0
	if base.B2i32(dI == bG)|base.B2i32(bF == bG) != 0 {
		goto aT
	}
	bH = ay
aU:
	dL = m.G1
	if dL == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	dV = m.G1
	if dV == 1 {
		j = aw
		k = ax
		l = Z
		n = aa
		o = av
		p = e
		q = ab
		r = ac
		s = ad
		t = 6
		goto a
	}
	i = bJ
	goto W
aN:
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv - 8
	dw = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(dw)))
	dx = *(*int32)(unsafe.Add(a, uint32(bD)))
	dy = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ay = dx
	bE = dy
	goto aO
aW:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = 0
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = ay
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = aQ
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 8
	bJ = 0
	goto h
aP:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	bF = dF
	goto aQ
aR:
	dH = *(*int32)(unsafe.Add(a, _consts[36]))
	aQ = dH
	goto aS
aT:
	m.StepsLeft = b - 1
	dJ = Fn3062(m, aQ, ay)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto aW
	}
	bH = dJ
	goto aU
aV:
	bJ = bH
	goto h
X:
	dX = *(*int32)(unsafe.Add(a, uint32(H+8)))
	az = dX
	goto Y
Z:
	m.StepsLeft = b - 1
	dZ = Fn3076(m, i, az)
	a = m.M
	b = m.StepsLeft
	d0 = m.G1
	if d0 == 1 {
		j = az
		k = ax
		l = Z
		n = aa
		o = i
		p = e
		q = ab
		r = ac
		s = ad
		t = 7
		goto a
	}
	bK = dZ
	goto aa
ab:
	bL = 0
	bM = bL
	bN = bL
	F = e + 12
	ae = e + 20
	goto ac
ae:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aS = bQ & 8192
	G = bQ
	goto af
ag:
	if aS == 0 {
		goto aX
	}
	bT = base.B2i32(uint32(C) < uint32(int32(uint32(G)>>15)&127))
	if uint32(C) < uint32(int32(uint32(G)>>15)&127) {
		af = C
		aY = bT
		aB = F
		goto f
	}
	bU = bT
	bV = F
aY:
	*(*int32)(unsafe.Add(a, uint32(H+8))) = i
	aA = base.B2i32(i == 0)
	aT = bU
	aU = bV
	goto ah
aX:
	bR = *(*int32)(unsafe.Add(a, uint32(F)))
	bS = base.B2i32(bR <= C)
	if bR <= C {
		bU = bS
		bV = aR
		goto aY
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = C
	aY = bS
	aB = d4
	goto f
ai:
	if aA != 0 {
		aX = aA
		goto e
	}
	aV = i & 3
	if aV != 0 {
		aX = aV
		goto e
	}
	aW = aV
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn4466(m, H, i)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == 1 {
		j = aW
		k = aT
		l = aU
		n = N
		o = i
		p = e
		q = F
		r = G
		s = ae
		t = 8
		goto a
	}
	goto al
am:
	m.G0 = I + 16
	m.StepsLeft = b
	return H
an:
	ea = *(*int32)(unsafe.Add(a, uint32(aB+N)))
	bW = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(I))) = bW
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = 0
	aZ = bW
	ag = ea
	goto ao
ap:
	m.StepsLeft = b - 1
	ec = Fn4145(m, 2190, ag, 2191, 0, I)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		j = af
		k = aZ
		l = ag
		n = N
		o = i
		p = e
		q = F
		r = G
		s = ae
		t = 9
		goto a
	}
	aC = ec
	goto aq
ar:
	m.StepsLeft = b - 1
	ef = Fn3076(m, i, aC)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		j = af
		k = aC
		l = ag
		n = N
		o = i
		p = e
		q = F
		r = G
		s = ae
		t = 10
		goto a
	}
	bX = ef
	goto as
at:
	C = af + 1
	bO = bX
	aR = ag
	N = N + 4
	bP = G
	goto ad
}
func Fn4011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, cE, cF, cG, cH, cI, h, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, l, i, F, bA, bB, bC, bD, O, P, Q, R, cU, cV, cW int32
	var cX, cY, cZ, c0, j, c1, c2, bE, bF, bG, c, ad, aq, ae, c3, c4 int32
	var bH, af, c5, c6, c7, c8, c9, da, db, G, dc, dd, de, df, dg, dh int32
	var di, dj, bI, dk, dl, bJ, aW, dm, aX, bK, aY, aZ, dn, bL, do, bM int32
	var ag, dp, dq, dr, ds, dt, bN, du, dv, dw, dx, dy, a0, dz, S, dA int32
	var bO, bP, T, a1, dB, a2, a3, ar, dC, bQ, bR, bS, bT, U, bU, bV int32
	var H, V, bW, bX, dD, dE, as, a4, at, W, I, J, dF, a5, dG, dH int32
	var ah, dI, bY, au, bZ, a6, a7, a8, dJ, b0, av, b1, aw, ax, ay, az int32
	var dK, aA, ai, aj, dL, dM, dN, b2, dO, aB, dP, a9, dQ, dR, dS, dT int32
	var dU, aC, dV, dW, dX, dY, aD, ak, b3, b4, dZ, d0, d1, d2, d3, d4 int32
	var d5, aE, d6, d7, d8, d9, al, aF, ea, b5, eb, ec, X, ed, ee, b6 int32
	var b7, ef, eg, b8, eh, am, ei, b9, ej, ek, el, em, ca, ba, en, bb int32
	var bc, bd, eo, ep, eq, er, es, et, aG, eu, ev, ew, be, ex, cb, n int32
	var K, d, o, p, q, r, s, ey, ez, an, eA, bf, eB, eC, eD, eE int32
	var eF, Y, eG, eH, eI, eJ, eK, eL, L, aH, bg, aI, cc, cd, eM, eN int32
	var eO, eP, eQ, eR, eS, ce, eT, eU, cf, aJ, e, eV, cg, ch, eW, ci int32
	var bh, bi, bj, eX, cj, eY, eZ, bk, e0, e1, e2, bl, e3, e4, e5, e6 int32
	var e7, e8, e9, Z, fa, fb, fc, ck, fd, bm, fe, bn, bo, ff, aK, aL int32
	var fg, bp, fh, fi, fj, fk, fl, aa, fm, fn, fo, fp, fq, fr, N, aM int32
	var bq, aN, cl, cm, fs, ft, fu, fv, fw, fx, fy, cn, fz, fA, co, aO int32
	var f, fB, cp, cq, fC, cr, br, bs, bt, fD, cs, fE, fF, bu, fG, fH int32
	var fI, bv, fJ, fK, fL, fM, fN, fO, fP, ab, fQ, fR, fS, ct, fT, cu int32
	var bw, ac, g, fU, aP, fV, fW, aQ, fX, cv, fY, fZ, aR, f0, f1, bx int32
	var f2, f3, f4, cw, cx, f5, f6, aS, ao, f7, cy, f8, f9, by, ga, gb int32
	var aT, ap, cz, gc, cA, gd, ge, cB, cC, gf, cD, bz, gg, t, u, v int32
	var w, x, y, z, A, B, C, D, gh, gi, gj, gk, gl, gm, k, gn int32
	var gp, gq int32
	var aU, aV int64
	_ = ek
	E = 0
	cE = m.G1
	if cE == 2 {
		goto o
	}
	l = l0
	i = l1
	F = l2
	bA = E
	bB = E
	bC = E
	bD = E
	O = E
	P = E
	Q = E
	R = E
p:
	cU = m.G1
	if cU == 2 {
		goto q
	}
	j = E
r:
	c1 = m.G1
	if c1 == 0 {
		goto s
	}
	c = bA
	ad = bB
	aq = bC
	ae = bD
t:
	c3 = m.G1
	if c3|ae == 0 {
		goto u
	}
	c4 = m.G1
	bH = 0
	if base.B2i32(c4 == bH)|base.B2i32(j == bH) != 0 {
		goto v
	}
	S = ad
w:
	dA = m.G1
	if dA == 0 {
		goto x
	}
	bP = ae
y:
	T = S
	a1 = bP
z:
	dB = m.G1
	if dB == 0 {
		goto A
	}
	a3 = aq
	ar = a1
B:
	dC = m.G1
	if dC == 0 {
		goto C
	}
	bR = T
	bS = ar
	bT = O
	U = P
D:
	bU = bR
	bV = a3
	H = bS
	V = bT
	bW = Q
	bX = R
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = m.G1
	if dD == 0 {
		goto F
	}
	at = bU
	W = bV
	I = bW
	J = bX
G:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(j == 1) != 0 {
		goto H
	}
	ah = at
I:
	dI = m.G1
	if dI == 0 {
		goto J
	}
	a6 = ah
	a7 = H
	a8 = V
K:
	dJ = m.G1
	if dJ == 0 {
		goto L
	}
	b0 = a6
	av = W
	b1 = a7
	aw = a8
	ax = U
	ay = I
	az = J
M:
	dK = m.G1
	if dK == 0 {
		goto N
	}
	aA = F
	ai = b0
	aj = b1
O:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(j == 2) != 0 {
		goto P
	}
	b2 = aA
Q:
	dO = m.G1
	if dO != 0 {
		goto R
	}
	aB = c + 32
S:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(j == 3) != 0 {
		goto T
	}
	cb = av
U:
	n = aB
	K = ai
	d = cb
	o = aj
	p = aw
	q = ax
	r = ay
	s = az
b:
	ey = m.G1
	if ey|l == 0 {
		goto V
	}
	ez = m.G1
	if ez == 0 {
		goto W
	}
	an = l
X:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(j == 4) != 0 {
		goto Y
	}
	bm = K
Z:
	fe = m.G1
	if fe == 0 {
		bw = an
		ac = i
		g = bm
		goto g
	}
	bn = an
	bo = bm
aa:
	ff = m.G1
	if ff == 0 {
		goto ab
	}
	aK = bn
	aL = i
ac:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(j == 5) != 0 {
		goto ad
	}
	cu = bo
ae:
	bw = aK
	ac = aL
	g = cu
g:
	fU = m.G1
	if fU != 0 {
		goto af
	}
	aP = base.B2i32(d == 0)
ag:
	fV = m.G1
	if fV == 0 {
		goto ah
	}
	aQ = aP
ai:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(j == 6) != 0 {
		goto aj
	}
	aR = aQ
ak:
	f0 = m.G1
	if f0 == 0 {
		goto al
	}
	bx = aR
am:
	f2 = m.G1
	if base.B2i32(f2 == 0)|base.B2i32(j == 7) != 0 {
		goto an
	}
	cw = bx
ao:
	cx = cw
ap:
	f5 = m.G1
	if f5 == 0 {
		goto aq
	}
	aS = cx
	ao = d
ar:
	f7 = m.G1
	if base.B2i32(f7 == 0)|base.B2i32(j == 8) != 0 {
		goto as
	}
	by = aS
at:
	ga = m.G1
	if ga == 0 {
		goto au
	}
	aT = by
	ap = ao
av:
	cz = 0
	gc = m.G1
	if base.B2i32(gc == cz)|base.B2i32(j == 9) != 0 {
		goto aw
	}
	cB = aT
ax:
	if cB == g {
		goto ay
	}
	cC = cz
az:
	gf = m.G1
	if gf != 0 {
		goto aA
	}
	cD = cC
aB:
	bz = cD
h:
	gg = m.G1
	if gg == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 44
	cI = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = *(*int32)(unsafe.Add(a, uint32(h)))
	cK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cO = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+36))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+40))
	cT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	l = cJ
	i = cT
	F = cK
	bA = cL
	bB = cM
	bC = cN
	bD = cO
	O = cP
	P = cQ
	Q = cR
	R = cS
	goto p
a:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = D
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 4
	gm = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = C
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 44
	m.StepsLeft = b
	return 0
q:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	j = c0
	goto r
s:
	c2 = m.G0
	bE = c2 - 400
	m.G0 = bE
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[39]))
	c = bE
	ad = bG
	aq = bF
	ae = base.B2i32(bG == bF)
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = ad
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = aU
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = aU
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = aU
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = aU
	T = ad
	a1 = ae
	goto z
v:
	af = 0
	c5 = m.G1
	if c5 == 2 {
		goto aD
	}
	G = 16915810
aE:
	dc = m.G1
	dd = m.G1
	if dd == 2 {
		goto aF
	}
	bI = af
aG:
	if base.B2i32(dc == 0)|base.B2i32(bI == 0) != 0 {
		goto aH
	}
aI:
	dl = m.G1
	if dl == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dz = m.G1
	if dz == 1 {
		t = l
		u = i
		v = F
		w = ad
		x = aq
		y = ae
		z = O
		A = P
		B = Q
		C = R
		D = 0
		goto a
	}
	S = a0
	goto w
aD:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	G = db
	goto aE
aK:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = 0
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bN = 4
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + bN
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = G
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + bN
	a0 = 0
	goto d
aF:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	bI = dj
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn9729(m)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto aK
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	bJ = Fn9833(m, G, 61)
	a = m.M
	b = m.StepsLeft
	if G == bJ {
		goto aL
	}
	aW = bJ - G
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(aW+G))))
	if dm != 0 {
		ag = af
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, _consts[40]))
	if aX == 0 {
		ag = af
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if bK == 0 {
		ag = af
		goto c
	}
	aY = bK
	aZ = aX + 4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dn = Fn9841(m, G, aY, aW)
	a = m.M
	b = m.StepsLeft
	if dn == 0 {
		goto aN
	}
aO:
	bM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if bM != 0 {
		aY = bM
		aZ = aZ + 4
		goto aM
	}
	ag = af
c:
	a0 = ag
	goto d
aL:
	a0 = 0
	goto d
aP:
	ag = bL + 1
	goto c
aN:
	bL = aY + aW
	do = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if do == 61 {
		goto aP
	}
	goto aO
x:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = S
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = aV
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = aV
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = aV
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = aV
	bO = base.B2i32(S == 0)
	if S == 0 {
		n = F
		K = S
		d = aq
		o = bO
		p = O
		q = P
		r = Q
		s = R
		goto b
	}
	bP = bO
	goto y
A:
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if a2 != 0 {
		a3 = a2
		ar = base.B2i32(a2 != 124)
		goto B
	}
	n = F
	K = T
	d = 0
	o = a1
	p = O
	q = P
	r = Q
	s = R
	goto b
C:
	if ar != 0 {
		b0 = T
		av = a3
		b1 = ar
		aw = O
		ax = P
		ay = Q
		az = R
		goto M
	}
	bQ = T + 1
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = bQ
	bR = bQ
	bS = c + 32
	bT = 0
	U = c + 288
	goto D
F:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+396))
	as = dE
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if a4 == 0 {
		goto i
	}
	if a4&255 != 32 {
		goto aR
	}
aS:
	as = as + 1
	goto aQ
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = as
	at = c + 396
	W = c + 288 + V<<2
	I = c + 360
	J = U - H
	goto G
i:
	goto aT
aR:
	if uint32(base.I32_extend8_s(a4)-14) < 4294967291 {
		goto i
	}
	goto aS
H:
	a5 = 1
	m.StepsLeft = b - 1
	dG = Fn4015(m, at, I, H, J, a5)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == a5 {
		t = l
		u = i
		v = F
		w = at
		x = W
		y = H
		z = V
		A = U
		B = I
		C = J
		D = a5
		goto a
	}
	ah = dG
	goto I
J:
	if ah == 0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = H
	au = V + 1
	bZ = base.B2i32(au != 15)
	if au != 15 {
		bU = bZ
		bV = W
		H = ah
		V = au
		bW = I
		bX = J
		goto E
	}
	a6 = bZ
	a7 = ah
	a8 = au
	goto K
aU:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = bY
	n = F
	K = c + 288
	d = bY
	o = H
	p = V
	q = U
	r = I
	s = J
	goto b
L:
	n = F
	K = a6
	d = 0
	o = a7
	p = a8
	q = U
	r = I
	s = J
	goto b
N:
	aA = c + 396
	ai = c + 360
	aj = c + 32
	goto O
P:
	m.StepsLeft = b - 1
	dM = Fn4015(m, aA, ai, aj, 256, 0)
	a = m.M
	b = m.StepsLeft
	dN = m.G1
	if dN == 1 {
		t = l
		u = i
		v = aA
		w = ai
		x = av
		y = aj
		z = aw
		A = ax
		B = ay
		C = az
		D = 2
		goto a
	}
	b2 = dM
	goto Q
R:
	aB = b2
	goto S
T:
	a9 = 0
	dQ = m.G1
	if dQ == 2 {
		goto aV
	}
	aD = aB
	ak = 16783898
	b3 = a9
	b4 = a9
aW:
	dZ = m.G1
	if dZ == 2 {
		goto aX
	}
	aE = a9
aY:
	d6 = m.G1
	if d6 == 0 {
		goto aZ
	}
	al = b3
	aF = b4
a0:
	ea = m.G1
	b5 = 0
	if base.B2i32(ea == b5)|base.B2i32(aE == b5) != 0 {
		goto a1
	}
	X = aD
a2:
	ed = m.G1
	ee = m.G1
	if ee != 0 {
		goto a3
	}
	b6 = base.B2i32(X < 0)
a4:
	if b6 != 0 {
		goto a5
	}
	b7 = 1
a6:
	if b7 == 0 {
		ba = al
		goto j
	}
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(aE == 1) != 0 {
		goto a7
	}
	am = al
a8:
	ei = m.G1
	if am != 0 {
		goto a9
	}
	b9 = 1
ba:
	if b9 == 0 {
		ba = am
		goto j
	}
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(aE == 2) != 0 {
		goto bb
	}
bc:
	em = m.G1
	if em != 0 {
		goto bd
	}
	ca = 0
be:
	ba = ca
j:
	en = m.G1
	if en == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ex = m.G1
	if ex == 1 {
		t = l
		u = i
		v = aB
		w = ai
		x = av
		y = aj
		z = aw
		A = ax
		B = ay
		C = az
		D = 3
		goto a
	}
	cb = be
	goto U
aV:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 16
	dU = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(aC)))
	dW = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = dV
	ak = dY
	b3 = dW
	b4 = dX
	goto aW
f:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = bd
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bb
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = aF
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 16
	be = 0
	goto e
aX:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	aE = d5
	goto aY
aZ:
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(ak))))
	m.StepsLeft = b - 1
	d8 = Fn9829(m, 16909680, d7, 4)
	a = m.M
	b = m.StepsLeft
	if d8 != 0 {
		m.StepsLeft = b - 1
		d9 = Fn9806(m, ak)
		a = m.M
		b = m.StepsLeft
		al = 0
		aF = d9
		goto a0
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 28
	be = 0
	goto e
a1:
	m.StepsLeft = b - 1
	eb = Fn9734(m, aD, aF)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		bb = aD
		bc = al
		bd = 0
		goto f
	}
	X = eb
	goto a2
a3:
	b6 = aF
	goto a4
a5:
	b7 = ed
	goto a6
a7:
	m.StepsLeft = b - 1
	eg = Fn9797(m, X, ak)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	eh = m.G1
	if eh == b8 {
		bb = X
		bc = al
		bd = b8
		goto f
	}
	am = eg
	goto a8
a9:
	b9 = ei
	goto ba
bb:
	m.StepsLeft = b - 1
	ek = Fn9708(m, X)
	a = m.M
	b = m.StepsLeft
	el = m.G1
	if el == 1 {
		bb = X
		bc = am
		bd = 2
		goto f
	}
	goto bc
bd:
	ca = am
	goto be
bf:
	be = ba
	goto e
V:
	bw = l
	ac = i
	g = 0
	goto g
W:
	if i != 0 {
		bn = l
		bo = K
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	an = c + 32
	goto X
Y:
	bf = 0
	eB = m.G1
	if eB == 2 {
		goto bg
	}
	L = an
	aH = 256
	bg = 16987792
	aI = c
	cc = bf
	cd = bf
bh:
	eM = m.G1
	if eM == 2 {
		goto bi
	}
	ce = bf
bj:
	eT = m.G1
	if eT == 0 {
		goto bk
	}
	aJ = cc
	e = cd
bl:
	eV = m.G1
	if eV == 0 {
		goto bm
	}
	bi = aH
	bj = aJ
bn:
	eX = m.G1
	cj = 0
	if base.B2i32(eX == cj)|base.B2i32(ce == cj) != 0 {
		goto bo
	}
	bk = bj
bp:
	e0 = m.G1
	if e0 == 0 {
		goto bq
	}
br:
	bl = bk
k:
	e3 = m.G1
	if e3 == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fd = m.G1
	if fd == 1 {
		t = an
		u = i
		v = n
		w = K
		x = d
		y = o
		z = p
		A = q
		B = r
		C = s
		D = 4
		goto a
	}
	bm = ck
	goto Z
bg:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 24
	eF = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(Y)))
	eH = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eJ = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	eK = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	eL = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	L = eG
	aH = eH
	bg = eI
	aI = eJ
	cc = eL
	cd = eK
	goto bh
bt:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = L
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bg
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = bj
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 24
	ck = 0
	goto l
bi:
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP - 4
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	ce = eS
	goto bj
bk:
	eU = m.G0
	cf = eU - 32
	m.G0 = cf
	aJ = base.B2i32(L == 0)
	e = cf
	goto bl
bm:
	if aJ == 0 {
		goto bu
	}
	ch = aJ
bv:
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = L
	eW = 520
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(eW)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 4154
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ci
	if L != 0 {
		goto bw
	}
	bh = ci
bx:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bh
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bh
	bi = e + 4
	bj = ch
	goto bn
bu:
	cg = -1
	if aH <= 0 {
		bl = cg
		goto k
	}
	ch = cg
	goto bv
bw:
	bh = aH - 1
	goto bx
bo:
	m.StepsLeft = b - 1
	eY = Fn7442(m, bi, bg, aI)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		goto bt
	}
	bk = eY
	goto bp
bq:
	if L == 0 {
		bl = bk
		goto k
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(e1))) = uint8(e2)
	goto br
bs:
	m.G0 = e + 32
	ck = bl
	goto l
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bn
	aK = c + 32
	aL = c + 16
	goto ac
ad:
	bp = 0
	fh = m.G1
	if fh == 2 {
		goto by
	}
	N = aK
	aM = 256
	bq = 16992821
	aN = aL
	cl = bp
	cm = bp
bz:
	fs = m.G1
	if fs == 2 {
		goto bA
	}
	cn = bp
bB:
	fz = m.G1
	if fz == 0 {
		goto bC
	}
	aO = cl
	f = cm
bD:
	fB = m.G1
	if fB == 0 {
		goto bE
	}
	bs = aM
	bt = aO
bF:
	fD = m.G1
	cs = 0
	if base.B2i32(fD == cs)|base.B2i32(cn == cs) != 0 {
		goto bG
	}
	bu = bt
bH:
	fG = m.G1
	if fG == 0 {
		goto bI
	}
bJ:
	bv = bu
m:
	fJ = m.G1
	if fJ == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fT = m.G1
	if fT == 1 {
		t = aK
		u = aL
		v = n
		w = bo
		x = d
		y = o
		z = p
		A = q
		B = r
		C = s
		D = 5
		goto a
	}
	cu = ct
	goto ae
by:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 24
	fl = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(aa)))
	fn = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	fq = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	N = fm
	aM = fn
	bq = fo
	aN = fp
	cl = fr
	cm = fq
	goto bz
bL:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = 0
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = N
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = bq
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aN
	*(*int32)(unsafe.Add(a, uint32(ab)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = bt
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 24
	ct = 0
	goto n
bA:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 4
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	cn = fy
	goto bB
bC:
	fA = m.G0
	co = fA - 32
	m.G0 = co
	aO = base.B2i32(N == 0)
	f = co
	goto bD
bE:
	if aO == 0 {
		goto bM
	}
	cq = aO
bN:
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = N
	fC = 520
	*(*uint16)(unsafe.Add(a, uint32(f)+12)) = uint16(fC)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 4154
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = cr
	if N != 0 {
		goto bO
	}
	br = cr
bP:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = br
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = br
	bs = f + 4
	bt = cq
	goto bF
bM:
	cp = -1
	if aM <= 0 {
		bv = cp
		goto m
	}
	cq = cp
	goto bN
bO:
	br = aM - 1
	goto bP
bG:
	m.StepsLeft = b - 1
	fE = Fn7442(m, bs, bq, aN)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		goto bL
	}
	bu = fE
	goto bH
bI:
	if N == 0 {
		bv = bu
		goto m
	}
	fH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fI = 0
	*(*uint8)(unsafe.Add(a, uint32(fH))) = uint8(fI)
	goto bJ
bK:
	m.G0 = f + 32
	ct = bv
	goto n
af:
	aP = bw
	goto ag
ah:
	if aP != 0 {
		cx = aP
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 0
	fW = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = fW | 64
	aQ = c + 32
	goto ai
aj:
	cv = 1
	m.StepsLeft = b - 1
	fY = Fn9813(m, aQ, cv, g, d)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	if fZ == cv {
		t = aQ
		u = ac
		v = n
		w = g
		x = d
		y = o
		z = p
		A = q
		B = r
		C = s
		D = 6
		goto a
	}
	aR = fY
	goto ak
al:
	f1 = base.B2i32(aR == g)
	if aR == g {
		bz = d
		goto h
	}
	bx = f1
	goto am
an:
	m.StepsLeft = b - 1
	f3 = Fn9803(m, d)
	a = m.M
	b = m.StepsLeft
	f4 = m.G1
	if f4 == 1 {
		t = bx
		u = ac
		v = n
		w = g
		x = d
		y = o
		z = p
		A = q
		B = r
		C = s
		D = 7
		goto a
	}
	cw = f3
	goto ao
aq:
	f6 = *(*int32)(unsafe.Add(a, _consts[41]))
	aS = c + 32
	ao = f6
	goto ar
as:
	cy = 1
	m.StepsLeft = b - 1
	f8 = Fn9813(m, aS, cy, g, ao)
	a = m.M
	b = m.StepsLeft
	f9 = m.G1
	if f9 == cy {
		t = aS
		u = ac
		v = n
		w = g
		x = ao
		y = o
		z = p
		A = q
		B = r
		C = s
		D = 8
		goto a
	}
	by = f8
	goto at
au:
	if by == g {
		bz = ao
		goto h
	}
	gb = *(*int32)(unsafe.Add(a, _consts[42]))
	aT = c + 32
	ap = gb
	goto av
aw:
	cA = 1
	m.StepsLeft = b - 1
	gd = Fn9813(m, aT, cA, g, ap)
	a = m.M
	b = m.StepsLeft
	ge = m.G1
	if ge == cA {
		t = aT
		u = ac
		v = n
		w = g
		x = ap
		y = o
		z = p
		A = q
		B = r
		C = s
		D = 9
		goto a
	}
	cB = gd
	goto ax
ay:
	cC = ap
	goto az
aA:
	cD = ap
	goto aB
aC:
	m.G0 = c + 400
	m.StepsLeft = b
	return bz
}
func Fn4368(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, dz, dA, dB, dC, dD, t, dE, dF, dG, dH, dI, dJ, dK, dL, dM int32
	var bX, e, a6, K, L, bY, A, u, v, dN, dO, dP, dQ, dR, dS, dT int32
	var f, dU, dV, a7, ar, w, dW, bZ, b0, b1, a8, dX, as, U, dY, b2 int32
	var dZ, b3, d0, d1, a9, d2, V, d3, ba, d4, d5, d6, d7, d8, W, d9 int32
	var ea, eb, ec, ed, at, bb, bc, bd, be, ee, ef, eg, eh, ei, ej, ek int32
	var el, b4, b5, em, en, b6, eo, ep, eq, er, es, et, eu, X, ev, ew int32
	var ex, b7, b8, ey, bf, ez, au, eA, bg, eB, eC, eD, eE, eF, b9, eG int32
	var eH, av, ca, eI, eJ, eK, eL, eM, eN, eO, cb, eP, cc, D, cd, eQ int32
	var eR, eS, ce, eT, eU, bh, eV, cf, eW, eX, eY, eZ, e0, e1, e2, cg int32
	var e3, e4, e5, ch, e6, ci, e7, e8, cj, bi, aw, bj, e9, ax, fa, fb int32
	var fc, fd, fe, ay, ff, fg, fh, fi, d, ck, cl, Y, fj, fk, fl, fm int32
	var fn, fo, fp, N, fq, fr, cm, cn, az, bk, fs, co, bl, ft, cp, fu int32
	var fv, h, fw, aA, fx, aB, cq, cr, Z, bm, fy, fz, cs, fA, aa, fB int32
	var fC, fD, aC, aD, fE, fF, fG, ct, E, O, P, Q, fH, fI, fJ, aE int32
	var fK, fL, fM, cu, fN, ab, ac, ad, ae, af, fO, fP, fQ, fR, fS, fT int32
	var aF, fU, fV, fW, cv, fX, ag, fY, cw, fZ, f0, cx, cy, bn, f1, cz int32
	var bo, aG, i, c, ah, f2, cA, cB, aH, aI, f3, cC, f4, f5, f6, cD int32
	var ai, f7, cE, cF, f8, f9, bp, aJ, ga, aK, gb, gc, gd, ge, gf, aL int32
	var gg, gh, gi, gj, aM, bq, br, cG, gk, gl, gm, gn, gp, gq, gr, cH int32
	var gs, gt, gu, bs, bt, gv, cI, gw, gx, cJ, gy, gz, gA, gB, gC, gD int32
	var gE, aN, gF, gG, gH, cK, gI, bu, gJ, aO, aP, gK, cL, cM, aQ, aj int32
	var R, gL, cN, gM, gN, gO, cO, ak, gP, cP, cQ, gQ, gR, bv, aR, F int32
	var G, gS, S, cR, gT, gU, aS, cS, T, gV, cT, al, bw, bx, by, cU int32
	var gW, gX, aT, gY, gZ, g0, g1, g2, H, g3, g4, g5, g6, g7, g8, g9 int32
	var bz, I, bA, cV, cW, cX, bB, ha, hb, hc, hd, he, hf, hg, cY, hh int32
	var bC, bD, hi, cZ, B, c0, aU, c1, hj, hk, bE, hl, aV, c2, c3, hm int32
	var bF, aW, hn, c4, bG, ho, c5, hp, hq, c6, hr, c7, bH, c8, aX, hs int32
	var ht, bI, hu, hv, hw, hx, hy, hz, hA, J, hB, hC, hD, c9, hE, am int32
	var hF, da, db, bJ, aY, bK, hG, dc, bL, dd, hH, de, df, an, ao, ap int32
	var C, hI, dg, bM, bN, hJ, dh, di, dj, dk, aZ, dl, g, bO, x, hK int32
	var a0, dm, aq, a1, hL, dn, hM, hN, hO, do, bP, hP, dp, hQ, bQ, bR int32
	var hR, bS, dq, a2, bT, hS, dr, hT, hU, hV, hW, hX, a3, hY, hZ, h0 int32
	var h1, a4, bU, bV, ds, h2, h3, h4, h5, h6, h7, h8, dt, h9, ia, bW int32
	var ib, du, ic, id, dv, ie, ig, ih, ii, ij, ik, il, a5, im, in, io int32
	var dw, ip, dx, dy, iq, j, k, l, n, o, p, q, r, s, ir, is int32
	var it, iu, iv, iw, y, ix, iy, iz int32
	z = 0
	dz = m.G1
	if dz == 2 {
		goto s
	}
	bX = l0
	e = l1
	a6 = z
	K = z
	L = z
	bY = z
	A = z
	u = z
	v = z
t:
	dN = m.G1
	if dN == 2 {
		goto u
	}
	f = z
v:
	dU = m.G1
	if dU == 0 {
		goto w
	}
	ar = bX
	w = bY
x:
	dW = m.G1
	if dW == 0 {
		goto y
	}
	as = ar
	U = a6
z:
	dY = m.G1
	if U != 0 {
		goto A
	}
	b2 = 1
B:
	if b2 != 0 {
		goto C
	}
	V = U
D:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(f == 1) != 0 {
		goto E
	}
	bf = as
F:
	ez = m.G1
	if ez == 0 {
		goto G
	}
	au = bf
H:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
	ci = au
J:
	e7 = m.G1
	if e7 == 0 {
		goto K
	}
	cj = e
L:
	bi = ci
	aw = cj
	bj = V
M:
	e9 = m.G1
	if base.B2i32(e9 == 0)|base.B2i32(f == 3) != 0 {
		goto N
	}
	ag = aw
O:
	fY = m.G1
	if fY == 0 {
		goto P
	}
	bo = bi
	aG = ag
	i = bj
	c = K
	ah = L
Q:
	f2 = m.G1
	if f2 == 0 {
		goto R
	}
	aH = bo
	aI = aG
S:
	f3 = m.G1
	if aH != 0 {
		goto T
	}
	cC = 1
U:
	if cC != 0 {
		goto V
	}
	ai = aI
W:
	f7 = m.G1
	if f7 == 0 {
		goto X
	}
	aJ = aH
Y:
	ga = m.G1
	if base.B2i32(ga == 0)|base.B2i32(f == 5) != 0 {
		goto Z
	}
	bu = ai
aa:
	gJ = m.G1
	if gJ == 0 {
		dy = bu
		goto ab
	}
	aO = aJ
	aP = bu
ac:
	gK = m.G1
	if gK == 0 {
		goto ad
	}
	aQ = aP
	aj = ah
	R = A
ae:
	gL = m.G1
	if aj != 0 {
		goto af
	}
	cN = 1
ag:
	if cN != 0 {
		goto ah
	}
	ak = aQ
ai:
	gP = m.G1
	if gP == 0 {
		goto aj
	}
	aR = aO
	F = u
	G = v
ak:
	gS = m.G1
	if gS|aR == 0 {
		goto al
	}
	gX = m.G1
	if base.B2i32(gX == 0)|base.B2i32(f == 7) != 0 {
		goto am
	}
	am = ak
an:
	hF = m.G1
	if hF == 0 {
		goto ao
	}
	db = aR
ap:
	bJ = db
	aY = am
	bK = i
f:
	hG = m.G1
	if hG == 0 {
		goto aq
	}
	de = bJ
	df = c
ar:
	an = de
	ao = aY
	ap = bK
	C = df
c:
	hI = m.G1
	if hI == 0 {
		goto as
	}
	dh = an
	di = ao
	dj = ap
	dk = aj
	aZ = R
at:
	dl = dh
	g = di
	bO = dj
	x = dk
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hK = m.G1
	if hK == 0 {
		goto av
	}
	aq = dl
	a1 = bO
aw:
	hL = m.G1
	if aZ != 0 {
		goto ax
	}
	dn = 1
ay:
	if dn != 0 {
		goto az
	}
	bP = a1
aA:
	hP = m.G1
	if hP == 0 {
		goto aB
	}
	bQ = aq
	bR = bP
g:
	hR = m.G1
	if hR == 0 {
		goto aC
	}
	bT = bR
aD:
	hS = m.G1
	if base.B2i32(hS == 0)|base.B2i32(f == 9) != 0 {
		goto aE
	}
	dx = g
aF:
	dy = dx
ab:
	iq = m.G1
	if iq == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 36
	dD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(t)))
	dF = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(t)+12))
	dH = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(t)+20))
	dJ = *(*int32)(unsafe.Add(a, uint32(t)+24))
	dK = *(*int32)(unsafe.Add(a, uint32(t)+28))
	dL = *(*int32)(unsafe.Add(a, uint32(t)+32))
	dM = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bX = dE
	e = dM
	a6 = dF
	K = dG
	L = dH
	bY = dI
	A = dJ
	u = dK
	v = dL
	goto t
a:
	ir = m.G2
	is = *(*int32)(unsafe.Add(a, uint32(ir)))
	*(*int32)(unsafe.Add(a, uint32(is))) = s
	it = m.G2
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(it))) = iv + 4
	iw = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(y)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = r
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz + 36
	m.StepsLeft = b
	return 0
u:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	f = dT
	goto v
w:
	dV = m.G0
	a7 = dV - 16
	m.G0 = a7
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = e
	ar = base.B2i32(e == 0)
	w = a7
	goto x
y:
	if ar != 0 {
		a8 = ar
		goto h
	}
	bZ = e & 3
	if bZ != 0 {
		a8 = bZ
		goto h
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	b1 = base.B2i32(b0&31 == 5)
	if b0&31 == 5 {
		bi = b1
		aw = e
		bj = a6
		goto M
	}
	a8 = b1
h:
	dX = *(*int32)(unsafe.Add(a, _consts[43]))
	as = a8
	U = dX
	goto z
A:
	b2 = dY
	goto B
C:
	dZ = m.G1
	b3 = 0
	if base.B2i32(dZ == b3)|base.B2i32(f == b3) != 0 {
		goto aH
	}
	a9 = U
aI:
	d2 = m.G1
	if d2 == 0 {
		goto aJ
	}
aK:
	V = a9
	goto D
aH:
	m.StepsLeft = b - 1
	d0 = Fn7938(m, 16856475, 7)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		j = as
		k = e
		l = U
		n = K
		o = L
		p = A
		q = u
		r = v
		s = 0
		goto a
	}
	a9 = d0
	goto aI
aJ:
	*(*int32)(unsafe.Add(a, _consts[43])) = a9
	goto aK
E:
	ba = 0
	d4 = m.G1
	if d4 == 2 {
		goto aL
	}
	at = e
	bb = V
	bc = ba
	bd = ba
	be = e
aM:
	ee = m.G1
	ef = m.G1
	if ef == 2 {
		goto aN
	}
	b4 = ba
aO:
	if base.B2i32(ee == 0)|base.B2i32(b4 == 0) != 0 {
		goto aP
	}
	b6 = at
aQ:
	eo = m.G1
	if eo == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b8 = 1
	ey = m.G1
	if ey == b8 {
		j = as
		k = e
		l = V
		n = K
		o = L
		p = A
		q = u
		r = v
		s = b8
		goto a
	}
	bf = b7
	goto F
aL:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 20
	d8 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(W)))
	ea = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(W)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(W)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(W)+16))
	at = d9
	bb = ea
	bc = eb
	bd = ec
	be = ed
	goto aM
aS:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = b5
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(X))) = at
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = bc
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = bd
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = be
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 20
	b7 = 0
	goto i
aN:
	eg = m.G2
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = ei - 4
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	b4 = el
	goto aO
aP:
	b5 = 0
	m.StepsLeft = b - 1
	em = Fn8636(m, at, bb, bc, bd, be, b5)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == 1 {
		goto aS
	}
	b6 = em
	goto aQ
aR:
	b7 = b6
	goto i
G:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bf
	au = w + 12
	goto H
I:
	bg = 0
	eB = m.G1
	if eB == 2 {
		goto aT
	}
	av = au
	ca = bg
aU:
	eI = m.G1
	if eI == 2 {
		goto aV
	}
	cb = bg
aW:
	eP = m.G1
	if eP == 0 {
		goto aX
	}
	D = ca
	cd = bg
aY:
	eQ = m.G1
	if eQ == 0 {
		goto aZ
	}
a0:
	eS = m.G1
	ce = 0
	if base.B2i32(eS == ce)|base.B2i32(cb == ce) != 0 {
		goto a1
	}
	bh = D
a2:
	eV = m.G1
	if eV == 0 {
		goto a3
	}
a4:
	cf = bh
a5:
	eW = m.G1
	if eW == 0 {
		goto a6
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e6 = m.G1
	if e6 == 1 {
		j = au
		k = e
		l = V
		n = K
		o = L
		p = A
		q = u
		r = v
		s = 2
		goto a
	}
	ci = ch
	goto J
aT:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 8
	eF = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(b9)))
	eH = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	av = eG
	ca = eH
	goto aU
a7:
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 4
	e2 = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = av
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = D
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 8
	ch = 0
	goto j
aV:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 4
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	cb = eO
	goto aW
aX:
	cc = *(*int32)(unsafe.Add(a, uint32(av)))
	D = cc
	cd = base.B2i32(cc == 0)
	goto aY
aZ:
	if cd != 0 {
		goto k
	}
	if D&3 != 0 {
		goto k
	}
	eR = *(*int32)(unsafe.Add(a, uint32(D)))
	if eR&31 == 5 {
		cf = D
		goto a5
	}
k:
	goto a0
a1:
	m.StepsLeft = b - 1
	eT = Fn6093(m, D, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		goto a7
	}
	bh = eT
	goto a2
a3:
	*(*int32)(unsafe.Add(a, uint32(av))) = bh
	goto a4
a6:
	ch = cf
	goto j
K:
	e8 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	cj = e8
	goto L
N:
	ax = 0
	fa = m.G1
	if fa == 2 {
		goto a8
	}
	d = aw
	ck = ax
	cl = ax
	Y = ax
a9:
	fj = m.G1
	if fj == 2 {
		goto ba
	}
	N = ax
bb:
	fq = m.G1
	if fq == 0 {
		goto bc
	}
	az = ck
	bk = cl
bd:
	fs = m.G1
	if az != 0 {
		goto be
	}
	co = 1
bf:
	bl = 0
	ft = m.G1
	if base.B2i32(ft == bl)|base.B2i32(N == bl) != 0 {
		goto bg
	}
	cp = bl
bh:
	if cp != 0 {
		goto bi
	}
	h = bk
bj:
	fw = m.G1
	if fw != 0 {
		goto bk
	}
	aA = base.B2i32(h&-3 == 0)
bl:
	fx = m.G1
	if fx == 0 {
		goto bm
	}
	Z = aA
	bm = Y
bn:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(N == 1) != 0 {
		goto bo
	}
	aa = bm
bp:
	fB = m.G1
	if fB == 0 {
		goto bq
	}
	aC = Z
	aD = h
br:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(N == 2) != 0 {
		goto bs
	}
	ct = d
bt:
	E = ct
	O = aC
	P = aD
	Q = aa
d:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(N == 3) != 0 {
		goto bu
	}
	aE = E
bv:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(N == 4) != 0 {
		goto bw
	}
	cu = aE
bx:
	fN = m.G1
	if fN == 0 {
		goto by
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fX = m.G1
	if fX == 1 {
		j = bi
		k = aw
		l = bj
		n = K
		o = L
		p = A
		q = u
		r = v
		s = 3
		goto a
	}
	ag = cv
	goto O
a8:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 16
	fe = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(fe)))
	ff = *(*int32)(unsafe.Add(a, uint32(ay)))
	fg = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	fi = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	d = ff
	ck = fg
	cl = fi
	Y = fh
	goto a9
b:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = af
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = ab
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = ac
	*(*int32)(unsafe.Add(a, uint32(aF)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(aF)+12)) = ae
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 16
	cv = 0
	goto l
ba:
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm - 4
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	N = fp
	goto bb
bc:
	fr = *(*int32)(unsafe.Add(a, uint32(d)))
	cm = 127
	cn = int32(uint32(fr)>>22) & cm
	az = base.B2i32(cn != cm)
	bk = cn
	goto bd
be:
	co = fs
	goto bf
bg:
	cp = co
	goto bh
bi:
	m.StepsLeft = b - 1
	fu = Fn3567(m, d)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		ab = d
		ac = az
		ad = bk
		ae = Y
		af = 0
		goto b
	}
	h = fu
	goto bj
bk:
	aA = az
	goto bl
bm:
	if aA != 0 {
		E = d
		O = aA
		P = h
		Q = Y
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, _consts[44]))
	if aB == h {
		E = d
		O = aB
		P = h
		Q = Y
		goto d
	}
	m.StepsLeft = b - 1
	cq = Fn3620(m)
	a = m.M
	b = m.StepsLeft
	cr = base.B2i32(cq == 0)
	if cq == 0 {
		E = d
		O = aB
		P = h
		Q = cr
		goto d
	}
	Z = aB
	bm = cr
	goto bn
bo:
	m.StepsLeft = b - 1
	fz = Fn7541(m, d)
	a = m.M
	b = m.StepsLeft
	cs = 1
	fA = m.G1
	if fA == cs {
		ab = d
		ac = Z
		ad = h
		ae = bm
		af = cs
		goto b
	}
	aa = fz
	goto bp
bq:
	if aa != 0 {
		E = d
		O = Z
		P = h
		Q = aa
		goto d
	}
	m.StepsLeft = b - 1
	fC = Fn3574(m, h)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fD = Fn3574(m, Z)
	a = m.M
	b = m.StepsLeft
	aC = fD
	aD = fC
	goto br
bs:
	m.StepsLeft = b - 1
	fF = Fn7565(m, d, aD, aC)
	a = m.M
	b = m.StepsLeft
	fG = m.G1
	if fG == 1 {
		ab = d
		ac = aC
		ad = aD
		ae = aa
		af = 2
		goto b
	}
	ct = fF
	goto bt
bu:
	m.StepsLeft = b - 1
	fI = Fn4283(m, E)
	a = m.M
	b = m.StepsLeft
	fJ = m.G1
	if fJ == 1 {
		ab = E
		ac = O
		ad = P
		ae = Q
		af = 3
		goto b
	}
	aE = fI
	goto bv
bw:
	m.StepsLeft = b - 1
	fL = Fn7571(m, aE)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		ab = aE
		ac = O
		ad = P
		ae = Q
		af = 4
		goto b
	}
	cu = fL
	goto bx
by:
	cv = cu
	goto l
P:
	cw = ag + 16
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+1)))
	if fZ&32 != 0 {
		goto bz
	}
	cx = cw
bA:
	cy = w + 8
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = cy
	*(*int32)(unsafe.Add(a, uint32(cy))) = ag
	bn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(bn)))
	cz = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	bo = cz
	aG = f1
	i = bn
	c = cx
	ah = base.B2i32(0 < cz)
	goto Q
bz:
	f0 = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = f0
	goto bA
R:
	if ah != 0 {
		aO = bo
		aP = aG
		goto ac
	}
	cA = 127
	cB = int32(uint32(aG)>>22) & cA
	aH = base.B2i32(cB != cA)
	aI = cB
	goto S
T:
	cC = f3
	goto U
V:
	f4 = m.G1
	if base.B2i32(f4 == 0)|base.B2i32(f == 4) != 0 {
		goto bB
	}
	cD = aI
bC:
	ai = cD
	goto W
bB:
	m.StepsLeft = b - 1
	f5 = Fn3567(m, i)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		j = aH
		k = aI
		l = i
		n = c
		o = ah
		p = A
		q = u
		r = v
		s = 4
		goto a
	}
	cD = f5
	goto bC
X:
	cE = 0
	if ai < cE {
		bp = cE
		goto m
	}
	cF = ai & 16777215
	f8 = *(*int32)(unsafe.Add(a, _consts[7]))
	if f8 <= cF {
		bp = 0
		goto m
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(cF<<4)+uint32(_consts[8])))
	bp = f9
m:
	aJ = bp
	goto Y
Z:
	aK = 0
	gb = m.G1
	if gb == 2 {
		goto bD
	}
	aM = aK
	bq = aK
	br = aJ
	cG = aK
bE:
	gk = m.G1
	if gk == 2 {
		goto bF
	}
	cH = aK
bG:
	gs = m.G1
	if gs == 0 {
		goto bH
	}
	bs = br
	bt = cG
bI:
	gv = m.G1
	cI = 0
	if base.B2i32(gv == cI)|base.B2i32(cH == cI) != 0 {
		goto bJ
	}
	cJ = aM
bK:
	gy = m.G1
	if gy == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gI = m.G1
	if gI == 1 {
		j = aJ
		k = ai
		l = i
		n = c
		o = ah
		p = A
		q = u
		r = v
		s = 5
		goto a
	}
	bu = cK
	goto aa
bD:
	gc = m.G2
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(gc))) = ge - 16
	gf = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(gf)))
	gg = *(*int32)(unsafe.Add(a, uint32(aL)))
	gh = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	gj = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	aM = gg
	bq = gh
	br = gi
	cG = gj
	goto bE
bM:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = 0
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = bs
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = bt
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 16
	cK = 0
	goto n
bF:
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn - 4
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	cH = gr
	goto bG
bH:
	gt = *(*int32)(unsafe.Add(a, _consts[9]))
	m.StepsLeft = b - 1
	gu = Fn3563(m, br)
	a = m.M
	b = m.StepsLeft
	bs = gu
	bt = gt
	goto bI
bJ:
	m.StepsLeft = b - 1
	gw = Fn7551(m, bt, aM, bq, bs)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		goto bM
	}
	cJ = gw
	goto bK
bL:
	cK = cJ
	goto n
ad:
	cL = 127
	cM = int32(uint32(aP)>>22) & cL
	aQ = cM
	aj = base.B2i32(cM != cL)
	R = aP & 532676608
	goto ae
af:
	cN = gL
	goto ag
ah:
	gM = m.G1
	if base.B2i32(gM == 0)|base.B2i32(f == 6) != 0 {
		goto bN
	}
	cO = aQ
bO:
	ak = cO
	goto ai
bN:
	m.StepsLeft = b - 1
	gN = Fn3567(m, i)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		j = aO
		k = aQ
		l = i
		n = c
		o = aj
		p = R
		q = u
		r = v
		s = 6
		goto a
	}
	cO = gN
	goto bO
aj:
	cP = 0
	if ak < cP {
		bv = cP
		goto o
	}
	cQ = ak & 16777215
	gQ = *(*int32)(unsafe.Add(a, _consts[7]))
	if gQ <= cQ {
		bv = 0
		goto o
	}
	gR = *(*int32)(unsafe.Add(a, uint32(cQ<<4)+uint32(_consts[8])))
	bv = gR
o:
	aR = base.B2i32(12582911 < uint32(R))
	F = aO + c
	G = bv
	goto ak
al:
	S = F - 1
	cR = i
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gT = base.B2i32(uint32(S) < uint32(c))
	if uint32(S) < uint32(c) {
		an = gT
		ao = S
		ap = cR
		C = c
		goto c
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	aS = S - 1
	if gU == 47 {
		S = aS
		cR = aS
		goto bP
	}
	cS = aS
	T = aS
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = base.B2i32(uint32(T) < uint32(c))
	if uint32(T) < uint32(c) {
		an = gV
		ao = cS
		ap = T
		C = c
		goto c
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	al = T - 1
	if cT != 47 {
		cS = cT
		T = al
		goto bQ
	}
	bw = al + 1
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = base.B2i32(uint32(c) < uint32(bw))
	if bx == 0 {
		goto bS
	}
	by = bw - 1
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	gW = base.B2i32(cU == 47)
	if cU == 47 {
		bw = by
		goto bR
	}
	bJ = gW
	aY = by + 1
	bK = al
	goto f
bS:
	if c != 0 {
		bJ = bx
		aY = c
		bK = al
		goto f
	}
	an = bx
	ao = c
	ap = al
	C = c
	goto c
am:
	aT = 0
	gY = m.G1
	if gY == 2 {
		goto bT
	}
	bz = c
	I = F
	bA = G
	cV = aT
	cW = aT
	cX = aT
	bB = 1
bU:
	ha = m.G1
	if ha == 2 {
		goto bV
	}
	cY = aT
bW:
	hh = m.G1
	if hh == 0 {
		goto bX
	}
	bC = cV
	bD = cW
bY:
	hi = m.G1
	if hi == 0 {
		goto bZ
	}
	cZ = bD
b0:
	B = bz
	c0 = bC
	aU = cZ
	c1 = cX
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hj = m.G1
	if hj == 0 {
		goto b2
	}
	bE = c0
b3:
	hl = m.G1
	if hl == 0 {
		goto b4
	}
	bF = bE
	aW = c1
b5:
	hn = m.G1
	if aW != 0 {
		goto b6
	}
	c4 = 1
b7:
	bG = 0
	ho = m.G1
	if base.B2i32(ho == bG)|base.B2i32(cY == bG) != 0 {
		goto b8
	}
	c5 = bG
b9:
	if c5 != 0 {
		goto ca
	}
	c6 = bF
cb:
	hr = m.G1
	if hr != 0 {
		goto cc
	}
	c7 = c6 + B
cd:
	bH = aU
	c8 = aW
	aX = c7
ce:
	hs = m.G1
	if hs == 0 {
		goto cf
	}
cg:
	bI = bH
p:
	hu = m.G1
	if hu == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hE = m.G1
	if hE == 1 {
		j = aR
		k = ak
		l = i
		n = c
		o = aj
		p = R
		q = F
		r = G
		s = 7
		goto a
	}
	am = c9
	goto an
bT:
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 - 28
	g2 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(g2)))
	g3 = *(*int32)(unsafe.Add(a, uint32(H)))
	g4 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	g7 = *(*int32)(unsafe.Add(a, uint32(H)+20))
	g8 = *(*int32)(unsafe.Add(a, uint32(H)+24))
	g9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bz = g3
	I = g9
	bA = g5
	cV = g6
	cW = g7
	cX = g8
	bB = g4
	goto bU
ci:
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = 0
	hx = m.G2
	hy = m.G2
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hz + 4
	hA = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(J))) = B
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = bA
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = aW
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD + 28
	c9 = 0
	goto q
bV:
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd - 4
	he = m.G2
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	cY = hg
	goto bW
bX:
	bC = base.B2i32(uint32(I) <= uint32(bz))
	bD = 0
	goto bY
bZ:
	if bC != 0 {
		bI = bD
		goto p
	}
	cZ = 0
	goto b0
b2:
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	bE = base.B2i32(hk != 47)
	goto b3
b4:
	if bE != 0 {
		bF = 1
		aW = base.B2i32(bB == 0)
		goto b5
	}
	aV = B + 1
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(I) <= uint32(aV) {
		bI = aU
		goto p
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	c3 = aV + 1
	hm = base.B2i32(c2 == 47)
	if c2 == 47 {
		aV = c3
		goto cj
	}
	bH = B
	c8 = hm
	aX = c3 - 1
	goto ce
b6:
	c4 = hn
	goto b7
b8:
	c5 = c4
	goto b9
ca:
	m.StepsLeft = b - 1
	hp = Fn3607(m, B, I, bA)
	a = m.M
	b = m.StepsLeft
	hq = m.G1
	if hq == 1 {
		goto ci
	}
	c6 = hp
	goto cb
cc:
	c7 = B
	goto cd
cf:
	ht = base.B2i32(uint32(aX) < uint32(I))
	if uint32(aX) < uint32(I) {
		B = aX
		c0 = ht
		aU = bH
		c1 = c8
		goto b1
	}
	goto cg
ch:
	c9 = bI
	goto q
ao:
	da = base.B2i32(am == 0)
	if am == 0 {
		an = da
		ao = am
		ap = i
		C = c
		goto c
	}
	db = da
	goto ap
aq:
	dc = aY
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = dc + 1
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	hH = base.B2i32(dd == 47)
	if dd == 47 {
		dc = bL
		goto ck
	}
	de = hH
	df = bL
	goto ar
as:
	dg = C - 1
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bM = dg + 1
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	hJ = base.B2i32(bN == 46)
	if bN == 46 {
		dg = bM
		goto cl
	}
	dh = hJ
	di = bM
	dj = bN
	dk = 0
	aZ = base.B2i32(uint32(R) < 12582912)
	goto at
av:
	a0 = bO & 255
	switch a0 - 46 {
	case 0:
		dm = g
		goto cm
	case 1:
		bQ = g
		bR = a0
		goto g
	default:
	}
	if a0 == 0 {
		bQ = g
		bR = a0
		goto g
	}
	dm = x
cm:
	aq = dm
	a1 = 1
	goto aw
ax:
	dn = hL
	goto ay
az:
	hM = m.G1
	if base.B2i32(hM == 0)|base.B2i32(f == 8) != 0 {
		goto cn
	}
	do = a1
co:
	bP = do
	goto aA
cn:
	m.StepsLeft = b - 1
	hN = Fn3607(m, g, F, G)
	a = m.M
	b = m.StepsLeft
	hO = m.G1
	if hO == 1 {
		j = aq
		k = g
		l = a1
		n = C
		o = x
		p = aZ
		q = F
		r = G
		s = 8
		goto a
	}
	do = hN
	goto co
aB:
	dp = g + bP
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	dl = aq
	g = dp
	bO = hQ
	x = aq
	goto au
aC:
	bS = 0
	if x == bS {
		a2 = bS
		goto e
	}
	if C == x {
		a2 = bS
		goto e
	}
	dq = 1
	if g == x+dq {
		a2 = dq
		goto e
	}
	a2 = g - x
e:
	bT = a2
	goto aD
aE:
	dr = 0
	hT = m.G1
	if hT == 2 {
		goto cp
	}
	a4 = x
	bU = bT
	bV = G
	ds = dr
cq:
	h2 = m.G1
	if h2 == 2 {
		goto cr
	}
	dt = dr
cs:
	h9 = m.G1
	if h9 == 0 {
		goto ct
	}
	bW = ds
cu:
	ib = m.G1
	du = 0
	if base.B2i32(ib == du)|base.B2i32(dt == du) != 0 {
		goto cv
	}
	dv = a4
cw:
	ie = m.G1
	if ie == 0 {
		goto cx
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ip = m.G1
	if ip == 1 {
		j = bQ
		k = g
		l = bT
		n = C
		o = x
		p = aZ
		q = F
		r = G
		s = 9
		goto a
	}
	dx = dw
	goto aF
cp:
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW - 16
	hX = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(hX)))
	hY = *(*int32)(unsafe.Add(a, uint32(a3)))
	hZ = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	h0 = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a4 = hY
	bU = hZ
	bV = h0
	ds = h1
	goto cq
cy:
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = 0
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 4
	il = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(il)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a4
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = bU
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = bW
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io + 16
	dw = 0
	goto r
cr:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 4
	h6 = m.G2
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	dt = h8
	goto cs
ct:
	ia = *(*int32)(unsafe.Add(a, _consts[9]))
	bW = ia
	goto cu
cv:
	m.StepsLeft = b - 1
	ic = Fn7526(m, bW, a4, bU, bV)
	a = m.M
	b = m.StepsLeft
	id = m.G1
	if id == 1 {
		goto cy
	}
	dv = ic
	goto cw
cx:
	dw = dv
	goto r
aG:
	m.G0 = w + 16
	m.StepsLeft = b
	return dy
}
func Fn4535(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, dU, dV, dW, dX, dY, i, dZ, d0, d1, d2, d3, d4, d5, d6, d7 int32
	var o, bG, bH, bI, bJ, J, aB, aC, aD, d8, d9, ea, eb, ec, ed, ee int32
	var x, ef, eg, bK, eh, aE, l, ei, K, bL, aF, bM, ej, L, ek, y int32
	var el, em, bN, en, eo, ep, eq, bO, er, bP, es, bQ, aG, et, N, O int32
	var aH, eu, ev, bR, ew, P, Q, aI, ex, bS, bT, bU, R, S, z, bV int32
	var ey, ez, eA, eB, T, eC, bW, aJ, eD, eE, eF, eG, eH, aK, eI, eJ int32
	var eK, A, bX, bY, eL, eM, eN, eO, eP, eQ, eR, bZ, eS, eT, b0, aL int32
	var g, eU, aM, b1, aN, b2, b3, eV, B, b4, eW, aO, aP, eX, eY, aQ int32
	var b5, b6, eZ, b7, b8, e0, aR, e1, b9, e2, e3, e4, e5, e6, e7, e8 int32
	var e9, aS, fa, fb, fc, fd, fe, ca, U, cb, cc, cd, ce, cf, cg, ch int32
	var ci, cj, ff, n, aT, ck, cl, p, C, fg, fh, aU, D, fi, V, fj int32
	var W, fk, cm, cn, fl, aV, co, aW, cp, cq, fm, X, q, Y, r, fn int32
	var cr, fo, fp, cs, fq, aX, fr, aY, fs, aZ, ft, fu, Z, aa, fv, fw int32
	var fx, ct, fy, cu, cv, cw, fz, cx, fA, cy, cz, a0, e, j, E, fB int32
	var fC, a1, cA, ab, cB, ac, s, fD, fE, a2, fF, fG, cC, fH, fI, cD int32
	var fJ, fK, cE, a3, cF, cG, cH, a4, a5, cI, fL, fM, cJ, cK, a6, a7 int32
	var a8, a9, ba, cL, cM, cN, fN, cO, cP, ad, bb, fO, fP, ae, fQ, bc int32
	var fR, fS, fT, fU, fV, bd, fW, fX, fY, F, cQ, cR, fZ, f0, f1, f2 int32
	var f3, f4, f5, cS, f6, f7, cT, be, h, f8, bf, cU, bg, cV, cW, f9 int32
	var G, cX, ga, bh, bi, gb, gc, bj, cY, cZ, gd, c0, c1, ge, bk, gf int32
	var c2, gg, gh, gi, gj, gk, gl, gm, gn, bl, gp, gq, gr, gs, gt, c3 int32
	var gu, gv, c4, bm, bn, c5, gw, H, gx, d, af, t, u, c6, gy, c7 int32
	var gz, c8, ag, c9, da, bo, db, bp, ah, dc, dd, bq, gA, de, df, gB int32
	var dg, gC, dh, ai, di, dj, br, dk, bs, aj, dl, dm, bt, dn, ak, do int32
	var dp, bu, dq, bv, al, dr, ds, bw, dt, I, gD, gE, du, gF, gG, gH int32
	var gI, dv, gJ, c, am, v, w, dw, gK, dx, gL, dy, an, dz, dA, bx int32
	var dB, by, ao, dC, dD, bz, gM, dE, dF, gN, dG, gO, dH, ap, dI, dJ int32
	var bA, dK, bB, aq, dL, dM, bC, dN, ar, dO, dP, bD, dQ, bE, as, dR int32
	var dS, bF, dT, gP, at, au, av, aw, ax, ay, az, aA, gQ, gR, gS, gT int32
	var gU, gV, k, gW, gX, gY int32
	f = 0
	dU = m.G1
	if dU == 2 {
		goto t
	}
	o = l0
	bG = f
	bH = f
	bI = f
	bJ = f
	J = f
	aB = f
	aC = 1
	aD = f
u:
	d8 = m.G1
	if d8 == 2 {
		goto v
	}
	x = f
w:
	ef = m.G1
	if ef == 0 {
		goto x
	}
	aE = bH
	l = bJ
y:
	ei = m.G1
	if ei == 0 {
		goto z
	}
	N = bG
	O = aE
	aH = bI
A:
	eu = m.G1
	if eu == 0 {
		goto B
	}
	P = O
	Q = aH
	aI = aB
C:
	ex = m.G1
	if ex == 0 {
		goto D
	}
	bT = o
	bU = N
	R = J
E:
	S = bT
	z = bU
	bV = P
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = m.G1
	if ey == 0 {
		goto G
	}
	T = bV
H:
	eC = m.G1
	bW = 0
	if base.B2i32(eC == bW)|base.B2i32(x == bW) != 0 {
		goto I
	}
J:
	fe = m.G1
	if fe == 0 {
		goto K
	}
	cd = S
	ce = z
	cf = T
L:
	cg = cd
	ch = ce
	ci = cf
	cj = R
M:
	ff = m.G1
	if ff == 0 {
		goto a
	}
	n = cg
	aT = ch
	ck = ci
	cl = Q
	p = cj
	C = aI
N:
	fg = m.G1
	if fg == 0 {
		goto O
	}
	aU = ck
	D = aD
P:
	fi = m.G1
	if fi == 0 {
		goto Q
	}
	q = aT
	Y = aU
	r = cl
R:
	fn = m.G1
	if q != 0 {
		goto S
	}
	cr = 1
T:
	if cr != 0 {
		goto U
	}
	aY = Y
V:
	fs = m.G1
	if fs == 0 {
		goto W
	}
	Z = q
	aa = p
X:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(x == 2) != 0 {
		goto Y
	}
	ct = aY
Z:
	fy = m.G1
	if fy == 0 {
		goto aa
	}
ab:
	cu = Z
	cv = ct
	cw = aa
ac:
	fz = m.G1
	if fz == 0 {
		goto ad
	}
	cy = cu
	cz = r
ae:
	a0 = cy
	e = cv
	j = cz
	E = cw
k:
	fB = m.G1
	if fB == 0 {
		goto af
	}
	ba = n
	cL = a0
	cM = E
	cN = C
ag:
	fN = m.G1
	if fN == 0 {
		goto ah
	}
	cO = cL
ai:
	cP = ba
	ad = cO
	bb = j
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = m.G1
	if fO == 0 {
		goto ak
	}
	ae = cP
al:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(x == 3) != 0 {
		goto am
	}
an:
	gt = m.G1
	if gt == 0 {
		goto ao
	}
l:
	gu = m.G1
	if gu == 0 {
		goto ap
	}
a:
	gP = m.G1
	if gP == 0 {
		goto aq
	}
ar:
	m.StepsLeft = b
	return
t:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 36
	dY = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(i)))
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	d2 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	d3 = *(*int32)(unsafe.Add(a, uint32(i)+24))
	d4 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	d5 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	d6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = dZ
	bG = d0
	bH = d7
	bI = d1
	bJ = d2
	J = d3
	aB = d4
	aC = d6
	aD = d5
	goto u
b:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = aA
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = ax
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ay
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = az
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 36
	m.StepsLeft = b
	return
v:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 4
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	x = ee
	goto w
x:
	eg = m.G0
	bK = eg - 80
	m.G0 = bK
	eh = *(*int32)(unsafe.Add(a, uint32(o+144)))
	aE = base.B2i32(eh == 0)
	l = bK
	goto y
z:
	if aE != 0 {
		goto a
	}
	K = 0
	bL = *(*int32)(unsafe.Add(a, _consts[45]))
	if bL == K {
		goto as
	}
	L = bL
at:
	if L != 0 {
		goto au
	}
av:
	y = L
m:
	el = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if el == 1 {
		goto aw
	}
ax:
	if y == 0 {
		goto ay
	}
	bO = y + 328
az:
	er = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = er
aA:
	bQ = y
	aG = bP
aB:
	et = int32(*(*uint8)(unsafe.Add(a, uint32(aG+16))))
	N = aG
	O = base.B2i32(et&64 == 0)
	aH = bQ
	goto A
aC:
	es = *(*int32)(unsafe.Add(a, uint32(L+328)))
	bQ = K
	aG = es
	goto aB
as:
	aF = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF == 0 {
		y = K
		goto m
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aF+28)))
	if bM == 0 {
		y = K
		goto m
	}
	ej = *(*int32)(unsafe.Add(a, uint32(bM+12)))
	L = ej
	goto at
au:
	ek = *(*int32)(unsafe.Add(a, _consts[47]))
	if ek == 0 {
		goto aC
	}
	goto av
aw:
	em = *(*int32)(unsafe.Add(a, _consts[48]))
	bN = em + 616
	en = *(*int32)(unsafe.Add(a, uint32(bN)))
	if en != 0 {
		bO = bN
		goto az
	}
	goto ax
ay:
	eo = *(*int32)(unsafe.Add(a, _consts[48]))
	ep = *(*int32)(unsafe.Add(a, uint32(eo+32)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep+328)))
	bP = eq
	goto aA
B:
	if O != 0 {
		n = o
		aT = N
		ck = O
		cl = aH
		p = J
		C = aB
		goto N
	}
	ev = *(*int32)(unsafe.Add(a, _consts[48]))
	bR = o + 144
	ew = *(*int32)(unsafe.Add(a, uint32(bR)))
	P = base.B2i32(ew == 0)
	Q = bR
	aI = ev
	goto C
D:
	if P != 0 {
		cg = o
		ch = N
		ci = P
		cj = J
		goto M
	}
	bS = 0
	bT = bS
	bU = bS
	R = o + 140
	goto E
G:
	ez = *(*int32)(unsafe.Add(a, uint32(R)))
	eA = *(*int32)(unsafe.Add(a, uint32(z+ez)))
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	T = eB
	goto H
I:
	aJ = 0
	eD = m.G1
	if eD == 2 {
		goto aD
	}
	A = T
	bX = aJ
	bY = aJ
aE:
	eL = m.G1
	if eL == 2 {
		goto aF
	}
	bZ = aJ
aG:
	eS = m.G1
	if eS == 0 {
		goto aH
	}
	aL = bX
	g = bY
aI:
	eU = m.G1
	if eU == 0 {
		goto aJ
	}
	aR = aL
aK:
	e1 = m.G1
	b9 = 0
	if base.B2i32(e1 == b9)|base.B2i32(bZ == b9) != 0 {
		goto aL
	}
d:
	e3 = m.G1
	if e3 == 0 {
		goto aM
	}
n:
	fd = m.G1
	if fd == 1 {
		at = S
		au = z
		av = T
		aw = Q
		ax = R
		ay = aI
		az = aD
		aA = 0
		goto b
	}
	goto J
aD:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 12
	eH = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(aK)))
	eJ = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	A = eI
	bX = eK
	bY = eJ
	goto aE
aN:
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = 0
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 4
	e9 = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = A
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aR
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 12
	goto n
aF:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	bZ = eR
	goto aG
aH:
	eT = m.G0
	b0 = eT - 16
	m.G0 = b0
	aL = base.B2i32(A == 0)
	g = b0
	goto aI
aJ:
	if aL != 0 {
		goto d
	}
	if A&3 != 0 {
		goto d
	}
	aM = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[45]))
	if b1 == aM {
		goto aO
	}
	B = b1
aP:
	b4 = B + 156
	if B != 0 {
		goto aQ
	}
aR:
	aO = B
	aP = b4
o:
	m.StepsLeft = b - 1
	eX = Fn4447(m, aO)
	a = m.M
	b = m.StepsLeft
	aQ = aP
	b5 = eX
aS:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aQ
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if b6 != 0 {
		goto aT
	}
	b7 = 0
aU:
	b8 = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+13)) = uint16(b8)
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(b8)
	e0 = b7 & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(e0)
	aR = g + 4
	goto aK
aV:
	eY = *(*int32)(unsafe.Add(a, uint32(B+328)))
	aQ = b4
	b5 = eY
	goto aS
aO:
	aN = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aN
	b2 = 156
	if aN == 0 {
		aO = aM
		aP = b2
		goto o
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aN+28)))
	if b3 == 0 {
		aO = aM
		aP = b2
		goto o
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b3+12)))
	B = eV
	goto aP
aQ:
	eW = *(*int32)(unsafe.Add(a, _consts[47]))
	if eW == 0 {
		goto aV
	}
	goto aR
aT:
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(b6+8))))
	b7 = eZ
	goto aU
aL:
	m.StepsLeft = b - 1
	Fn4516(m, aR, A)
	a = m.M
	b = m.StepsLeft
	e2 = m.G1
	if e2 == 1 {
		goto aN
	}
	goto d
aM:
	m.G0 = g + 16
	goto n
K:
	ca = z + 4
	U = S + 1
	cb = *(*int32)(unsafe.Add(a, uint32(Q)))
	cc = base.B2i32(uint32(U) < uint32(cb))
	if uint32(U) < uint32(cb) {
		S = U
		z = ca
		bV = cc
		goto F
	}
	cd = U
	ce = ca
	cf = cc
	goto L
O:
	fh = *(*int32)(unsafe.Add(a, _consts[48]))
	aU = base.B2i32(aC == 0)
	D = fh
	goto P
Q:
	if aU == 0 {
		goto aW
	}
	W = *(*int32)(unsafe.Add(a, uint32(n+144)))
	fk = base.B2i32(16 < uint32(W))
	if 16 < uint32(W) {
		cm = fk
		cn = W
		goto p
	}
	a0 = aT
	e = l
	j = W
	E = p
	goto k
p:
	fl = m.G0
	aV = fl - 16
	m.G0 = aV
	co = *(*int32)(unsafe.Add(a, _consts[45]))
	if co != 0 {
		X = co
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = aW
	if aW == 0 {
		goto aX
	}
	cp = 0
	cq = *(*int32)(unsafe.Add(a, uint32(aW+28)))
	if cq == cp {
		X = cp
		goto e
	}
	fm = *(*int32)(unsafe.Add(a, uint32(cq+12)))
	X = fm
e:
	m.G0 = aV + 16
	q = X
	Y = cm
	r = cn
	goto R
aW:
	V = *(*int32)(unsafe.Add(a, uint32(n+144)))
	fj = base.B2i32(16 < uint32(V))
	if 16 < uint32(V) {
		cm = fj
		cn = V
		goto p
	}
	a0 = D + 592
	e = l
	j = V
	E = p
	goto k
aX:
	X = 0
	goto e
S:
	cr = fn
	goto T
U:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(x == 1) != 0 {
		goto aY
	}
	aX = Y
aZ:
	fr = m.G1
	if fr == 0 {
		cu = q
		cv = aX
		cw = p
		goto ac
	}
	aY = aX
	goto V
aY:
	m.StepsLeft = b - 1
	fp = Fn4536(m, r, 4)
	a = m.M
	b = m.StepsLeft
	cs = 1
	fq = m.G1
	if fq == cs {
		at = n
		au = q
		av = Y
		aw = r
		ax = p
		ay = C
		az = D
		aA = cs
		goto b
	}
	aX = fp
	goto aZ
W:
	aZ = q + 320
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	fu = 1
	*(*uint8)(unsafe.Add(a, uint32(aZ))) = uint8(fu)
	Z = aZ
	aa = ft
	goto X
Y:
	m.StepsLeft = b - 1
	fw = Fn4536(m, r, 4)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		at = n
		au = Z
		av = aY
		aw = r
		ax = aa
		ay = C
		az = D
		aA = 2
		goto b
	}
	ct = fw
	goto Z
aa:
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aa)
	goto ab
ad:
	cx = n + 144
	fA = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = cx
	cz = fA
	goto ae
af:
	fC = base.B2i32(j == 0)
	if j == 0 {
		a7 = fC
		a8 = E
		a9 = C
		goto q
	}
	a1 = j & 3
	cA = *(*int32)(unsafe.Add(a, uint32(n+140)))
	if 4 <= uint32(j) {
		goto a0
	}
	cF = E
	cG = f
a1:
	cH = cG << 2
	a4 = cH + e
	a5 = cA + cH
	cI = a1
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = *(*int32)(unsafe.Add(a, uint32(a5)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = fM
	cJ = 4
	cK = a5 + cJ
	a6 = cI - 1
	if a6 != 0 {
		a4 = a4 + cJ
		a5 = cK
		cI = a6
		goto a2
	}
	a7 = cK
	a8 = cF
	a9 = a6
q:
	ba = base.B2i32(j == 0)
	cL = a7
	cM = a8
	cN = a9
	goto ag
a0:
	ab = 0
	cB = f
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = ab + e
	s = ab + cA
	fD = *(*int32)(unsafe.Add(a, uint32(s)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = fE
	a2 = 4
	fF = *(*int32)(unsafe.Add(a, uint32(s+a2)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(ac+a2))) = fG
	cC = 8
	fH = *(*int32)(unsafe.Add(a, uint32(s+cC)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(ac+cC))) = fI
	cD = 12
	fJ = *(*int32)(unsafe.Add(a, uint32(s+cD)))
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(ac+cD))) = fK
	cE = ab + 16
	a3 = cB + a2
	if j&-4 != a3 {
		ab = cE
		cB = a3
		goto a3
	}
	if a1 == 0 {
		a7 = cE
		a8 = s
		a9 = a1
		goto q
	}
	cF = s
	cG = a3
	goto a1
ah:
	if ba != 0 {
		goto l
	}
	cO = e
	goto ai
ak:
	fP = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = fP
	goto al
am:
	bc = 0
	fR = m.G1
	if fR == 2 {
		goto a4
	}
	F = ae
	cQ = bc
	cR = bc
a5:
	fZ = m.G1
	if fZ == 2 {
		goto a6
	}
	cS = bc
a7:
	f6 = m.G1
	if f6 == 0 {
		goto a8
	}
	be = cQ
	h = cR
a9:
	f8 = m.G1
	if f8 == 0 {
		goto ba
	}
	bk = be
bb:
	gf = m.G1
	c2 = 0
	if base.B2i32(gf == c2)|base.B2i32(cS == c2) != 0 {
		goto bc
	}
f:
	gh = m.G1
	if gh == 0 {
		goto bd
	}
r:
	gs = m.G1
	if gs == 1 {
		at = ae
		au = ad
		av = e
		aw = bb
		ax = cM
		ay = cN
		az = D
		aA = 3
		goto b
	}
	goto an
a4:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 12
	fV = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(fV)))
	fW = *(*int32)(unsafe.Add(a, uint32(bd)))
	fX = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	F = fW
	cQ = fY
	cR = fX
	goto a5
be:
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = 0
	gk = m.G2
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gk))) = gm + 4
	gn = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = F
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = bk
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 12
	goto r
a6:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	cS = f5
	goto a7
a8:
	f7 = m.G0
	cT = f7 - 16
	m.G0 = cT
	be = base.B2i32(F == 0)
	h = cT
	goto a9
ba:
	if be != 0 {
		goto f
	}
	if F&3 != 0 {
		goto f
	}
	bf = 0
	cU = *(*int32)(unsafe.Add(a, _consts[45]))
	if cU == bf {
		goto bf
	}
	G = cU
bg:
	cX = G + 156
	if G != 0 {
		goto bh
	}
bi:
	bh = G
	bi = cX
s:
	m.StepsLeft = b - 1
	gb = Fn4447(m, bh)
	a = m.M
	b = m.StepsLeft
	bj = bi
	cY = gb
bj:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = cY
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bj
	cZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if cZ != 0 {
		goto bk
	}
	c0 = 0
bl:
	c1 = 0
	*(*uint16)(unsafe.Add(a, uint32(h)+13)) = uint16(c1)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(c1)
	ge = c0 & 1
	*(*uint8)(unsafe.Add(a, uint32(h)+12)) = uint8(ge)
	bk = h + 4
	goto bb
bm:
	gc = *(*int32)(unsafe.Add(a, uint32(G+328)))
	bj = cX
	cY = gc
	goto bj
bf:
	bg = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bg
	cV = 156
	if bg == 0 {
		bh = bf
		bi = cV
		goto s
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bg+28)))
	if cW == 0 {
		bh = bf
		bi = cV
		goto s
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(cW+12)))
	G = f9
	goto bg
bh:
	ga = *(*int32)(unsafe.Add(a, _consts[47]))
	if ga == 0 {
		goto bm
	}
	goto bi
bk:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(cZ+8))))
	c0 = gd
	goto bl
bc:
	m.StepsLeft = b - 1
	Fn4516(m, bk, F)
	a = m.M
	b = m.StepsLeft
	gg = m.G1
	if gg == 1 {
		goto be
	}
	goto f
bd:
	m.G0 = h + 16
	goto r
ao:
	c3 = bb - 1
	if c3 != 0 {
		cP = ae
		ad = ad + 4
		bb = c3
		goto aj
	}
	goto l
ap:
	if e == l {
		goto a
	}
	gv = *(*int32)(unsafe.Add(a, _consts[48]))
	if gv == 0 {
		m.StepsLeft = b - 1
		Fn9848(m, e)
		a = m.M
		b = m.StepsLeft
		goto a
	}
	c4 = *(*int32)(unsafe.Add(a, _consts[45]))
	if c4 == 0 {
		goto bn
	}
	H = c4
bo:
	if H == 0 {
		I = H
		goto c
	}
	gx = *(*int32)(unsafe.Add(a, _consts[47]))
	if gx != 0 {
		I = H
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(H+328)))
	m.StepsLeft = b - 1
	af = Fn9852(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9848(m, e)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(af) <= 8191 {
		goto bp
	}
	if t == 0 {
		goto g
	}
	df = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = df
	if df < t {
		goto bq
	}
	dh = 0 - t
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	di = ai - dh
	if uint32(di) <= uint32(ai) {
		goto bs
	}
	dj = 0
bt:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == br {
		goto bu
	}
	dk = br
bv:
	*(*int32)(unsafe.Add(a, uint32(d))) = dk
	if ai != br {
		goto br
	}
	bs = d + 4
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(bs)))
	dl = aj - dh
	if uint32(dl) <= uint32(aj) {
		goto bx
	}
	dm = 0
by:
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if aj == bt {
		goto bz
	}
	dn = bt
bA:
	*(*int32)(unsafe.Add(a, uint32(bs))) = dn
	if aj != bt {
		goto bw
	}
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	do = ak - af
	if uint32(do) <= uint32(ak) {
		goto bB
	}
	dp = 0
bC:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if ak == bu {
		goto bD
	}
	dq = bu
bE:
	*(*int32)(unsafe.Add(a, uint32(d))) = dq
	if ak != bu {
		goto g
	}
	bv = d + 4
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = *(*int32)(unsafe.Add(a, uint32(bv)))
	dr = al - af
	if uint32(dr) <= uint32(al) {
		goto bG
	}
	ds = 0
bH:
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if al == bw {
		goto bI
	}
	dt = bw
bJ:
	*(*int32)(unsafe.Add(a, uint32(bv))) = dt
	if al != bw {
		goto bF
	}
h:
	goto a
c:
	gD = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if gD == 1 {
		goto bK
	}
bL:
	if I == 0 {
		goto bM
	}
	dv = I + 328
bN:
	gJ = *(*int32)(unsafe.Add(a, uint32(dv)))
	c = gJ
bO:
	m.StepsLeft = b - 1
	am = Fn9852(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9848(m, e)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, _consts[49]))
	if uint32(am) <= 8191 {
		goto bP
	}
	if v == 0 {
		goto i
	}
	dF = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = dF
	if dF < v {
		goto bQ
	}
	dH = 0 - v
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	dI = ap - dH
	if uint32(dI) <= uint32(ap) {
		goto bS
	}
	dJ = 0
bT:
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap == bA {
		goto bU
	}
	dK = bA
bV:
	*(*int32)(unsafe.Add(a, uint32(c))) = dK
	if ap != bA {
		goto bR
	}
	bB = c + 4
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(bB)))
	dL = aq - dH
	if uint32(dL) <= uint32(aq) {
		goto bX
	}
	dM = 0
bY:
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if aq == bC {
		goto bZ
	}
	dN = bC
b0:
	*(*int32)(unsafe.Add(a, uint32(bB))) = dN
	if aq != bC {
		goto bW
	}
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	dO = ar - am
	if uint32(dO) <= uint32(ar) {
		goto b1
	}
	dP = 0
b2:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar == bD {
		goto b3
	}
	dQ = bD
b4:
	*(*int32)(unsafe.Add(a, uint32(c))) = dQ
	if ar != bD {
		goto i
	}
	bE = c + 4
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(bE)))
	dR = as - am
	if uint32(dR) <= uint32(as) {
		goto b6
	}
	dS = 0
b7:
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if as == bF {
		goto b8
	}
	dT = bF
b9:
	*(*int32)(unsafe.Add(a, uint32(bE))) = dT
	if as != bF {
		goto b5
	}
j:
	goto a
bn:
	bm = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = bm
	bn = 0
	if bm == bn {
		I = bn
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bm+28)))
	if c5 == 0 {
		I = bn
		goto c
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c5+12)))
	H = gw
	goto bo
bp:
	u = t - af
	*(*int32)(unsafe.Add(a, _consts[49])) = u
	if 4294950912 < uint32(u+-8192) {
		goto h
	}
	c6 = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = c6
	if c6 < u {
		goto ca
	}
	c8 = 0 - u
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	c9 = ag - c8
	if uint32(c9) <= uint32(ag) {
		goto cc
	}
	da = 0
cd:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag == bo {
		goto ce
	}
	db = bo
cf:
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	if ag != bo {
		goto cb
	}
	bp = d + 4
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bp)))
	dc = ah - c8
	if uint32(dc) <= uint32(ah) {
		goto ch
	}
	dd = 0
ci:
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	gA = base.B2i32(ah == bq)
	if ah == bq {
		goto cj
	}
	de = bq
ck:
	*(*int32)(unsafe.Add(a, uint32(bp))) = de
	if gA == 0 {
		goto cg
	}
	goto h
ca:
	gy = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = gy + u
	c7 = d + 4
	gz = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = gz + u
	goto h
cc:
	da = c9
	goto cd
ce:
	db = da
	goto cf
ch:
	dd = dc
	goto ci
cj:
	de = dd
	goto ck
bq:
	gB = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = gB + t
	dg = d + 4
	gC = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = gC + t
	goto g
bs:
	dj = di
	goto bt
bu:
	dk = dj
	goto bv
bx:
	dm = dl
	goto by
bz:
	dn = dm
	goto bA
bB:
	dp = do
	goto bC
bD:
	dq = dp
	goto bE
bG:
	ds = dr
	goto bH
bI:
	dt = ds
	goto bJ
bK:
	gE = *(*int32)(unsafe.Add(a, _consts[48]))
	du = gE + 616
	gF = *(*int32)(unsafe.Add(a, uint32(du)))
	if gF != 0 {
		dv = du
		goto bN
	}
	goto bL
bM:
	gG = *(*int32)(unsafe.Add(a, _consts[48]))
	gH = *(*int32)(unsafe.Add(a, uint32(gG+32)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH+328)))
	c = gI
	goto bO
bP:
	w = v - am
	*(*int32)(unsafe.Add(a, _consts[49])) = w
	if 4294950912 < uint32(w+-8192) {
		goto j
	}
	dw = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = dw
	if dw < w {
		goto cl
	}
	dy = 0 - w
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	dz = an - dy
	if uint32(dz) <= uint32(an) {
		goto cn
	}
	dA = 0
co:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if an == bx {
		goto cp
	}
	dB = bx
cq:
	*(*int32)(unsafe.Add(a, uint32(c))) = dB
	if an != bx {
		goto cm
	}
	by = c + 4
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(by)))
	dC = ao - dy
	if uint32(dC) <= uint32(ao) {
		goto cs
	}
	dD = 0
ct:
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	gM = base.B2i32(ao == bz)
	if ao == bz {
		goto cu
	}
	dE = bz
cv:
	*(*int32)(unsafe.Add(a, uint32(by))) = dE
	if gM == 0 {
		goto cr
	}
	goto j
cl:
	gK = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gK + w
	dx = c + 4
	gL = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = gL + w
	goto j
cn:
	dA = dz
	goto co
cp:
	dB = dA
	goto cq
cs:
	dD = dC
	goto ct
cu:
	dE = dD
	goto cv
bQ:
	gN = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gN + v
	dG = c + 4
	gO = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = gO + v
	goto i
bS:
	dJ = dI
	goto bT
bU:
	dK = dJ
	goto bV
bX:
	dM = dL
	goto bY
bZ:
	dN = dM
	goto b0
b1:
	dP = dO
	goto b2
b3:
	dQ = dP
	goto b4
b6:
	dS = dR
	goto b7
b8:
	dT = dS
	goto b9
aq:
	m.G0 = l + 80
	goto ar
}
func Fn5280(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c4, c5, c6, c7, c8, f, c9, da, db, dc, dd, de, df, dg, dh int32
	var di, dj, dk, dl, d, bB, bC, bD, ar, af, N, O, P, Q, R, S int32
	var T, dm, dn, do, dp, dq, dr, ds, h, dt, du, bE, bF, as, y, c int32
	var dv, bG, dw, dx, at, A, dy, bH, bI, dz, dA, dB, dC, dD, bJ, dE int32
	var dF, au, bK, dG, a4, dH, dI, dJ, dK, dL, dM, dN, dO, bL, dP, dQ int32
	var a5, dR, dS, dT, bM, dU, dV, dW, dX, dY, dZ, bN, d0, d1, d2, bO int32
	var d3, ag, d4, ah, d5, av, d6, d7, bP, d8, bQ, d9, ea, bR, eb, bS int32
	var a6, bT, bU, aw, ax, a7, ec, ai, ed, ee, ef, eg, eh, U, ei, ej int32
	var ek, el, em, en, ay, az, aA, aB, V, bV, eo, ep, eq, er, es, et int32
	var eu, a8, ev, ew, bW, B, bX, ex, bY, a9, ey, bZ, ez, eA, ba, eB int32
	var bb, eC, eD, b0, eE, b1, bc, eF, b2, b3, eG, eH, eI, eJ, eK, eL int32
	var W, eM, eN, eO, b4, eP, b5, aC, aD, i, eQ, eR, b6, aj, ak, al int32
	var X, eS, eT, eU, eV, aE, aF, aG, eW, b7, eX, eY, eZ, e0, e1, aH int32
	var e2, e3, e4, e5, bd, be, bf, b8, e6, e7, e8, e9, fa, fb, fc, b9 int32
	var fd, fe, Y, bg, aI, aJ, ff, ca, cb, fg, fh, aK, fi, cc, fj, cd int32
	var fk, fl, fm, fn, fo, fp, aL, fq, fr, fs, ce, ft, am, fu, cf, cg int32
	var ch, C, D, E, F, G, H, bh, ci, cj, aM, ck, fv, fw, fx, fy int32
	var fz, fA, I, J, z, j, fB, cl, fC, fD, fE, fF, fG, fH, fI, fJ int32
	var aN, fK, fL, fM, fN, fO, fP, fQ, fR, cm, fS, fT, cn, fU, fV, fW int32
	var fX, fY, fZ, f0, co, f1, f2, f3, f4, f5, cp, f6, bi, f7, cq, bj int32
	var f8, cr, f9, ga, gb, gc, gd, cs, ge, gf, aO, ct, gg, bk, gh, gi int32
	var gj, gk, gl, gm, gn, gp, cu, gq, gr, bl, gs, gt, gu, cv, gv, gw int32
	var gx, gy, gz, gA, cw, gB, gC, gD, cx, gE, an, gF, Z, gG, aP, gH int32
	var gI, gJ, cy, gK, gL, cz, cA, gM, bm, gN, cB, aQ, aR, gO, ao, gP int32
	var gQ, gR, gS, gT, aa, gU, gV, gW, gX, gY, gZ, aS, aT, aU, aV, ab int32
	var cC, g0, g1, g2, g3, g4, g5, g6, bn, g7, g8, cD, K, cE, g9, cF int32
	var bo, ha, cG, hb, hc, bp, hd, bq, he, hf, cH, hg, cI, br, hh, cJ int32
	var cK, hi, hj, hk, hl, hm, hn, ac, ho, hp, hq, cL, hr, cM, cN, L int32
	var hs, bs, aW, ap, ht, aX, hu, cO, cP, cQ, cR, hv, hw, hx, hy, aY int32
	var bt, aq, hz, cS, hA, hB, hC, hD, hE, aZ, hF, hG, hH, hI, bu, bv int32
	var bw, cT, hJ, hK, hL, hM, hN, hO, hP, cU, hQ, hR, ad, bx, a0, a1 int32
	var hS, cV, cW, hT, hU, a2, hV, cX, hW, cY, hX, hY, hZ, h0, h1, h2 int32
	var a3, h3, h4, h5, cZ, h6, ae, h7, c0, by, bz, h8, bA, h9, c1, k int32
	var ia, l, n, o, p, q, r, s, t, u, v, w, x, ib, ic, id int32
	var ie, ig, ih, g, ii, ij, ik int32
	var c2, il, c3, im int64
	e = 0
	c4 = m.G1
	if c4 == 2 {
		goto r
	}
	d = l0
	bB = e
	bC = e
	bD = e
	ar = e
	af = e
	N = e
	O = e
	P = e
	Q = e
	R = e
	S = e
	T = e
s:
	dm = m.G1
	if dm == 2 {
		goto t
	}
	h = e
u:
	dt = m.G1
	if dt == 0 {
		goto v
	}
	as = bB
	y = bC
	c = bD
w:
	dv = m.G1
	if dv == 0 {
		goto x
	}
	at = as
	A = ar
y:
	dy = m.G1
	bH = 0
	if base.B2i32(dy == bH)|base.B2i32(h == bH) != 0 {
		goto z
	}
	ag = at
A:
	d4 = m.G1
	if d4 != 0 {
		goto B
	}
	ah = base.B2i32(ag == 2)
C:
	d5 = m.G1
	if d5 == 0 {
		goto D
	}
	av = ag
E:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(h == 1) != 0 {
		goto F
	}
	bQ = av
G:
	d9 = m.G1
	if d9 == 0 {
		goto H
	}
	bR = bQ
I:
	eb = m.G1
	if eb == 0 {
		goto J
	}
	aw = bR
	ax = A
	a7 = ah
K:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(h == 2) != 0 {
		goto L
	}
	b5 = aw
M:
	aC = ax
	aD = a7
	i = b5
N:
	eQ = m.G1
	if eQ == 0 {
		goto O
	}
	aj = i
	ak = y
	al = aC
	X = aD
c:
	eS = m.G1
	if eS == 0 {
		goto P
	}
	aE = aj
	aF = ak
	aG = al
Q:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(h == 3) != 0 {
		goto R
	}
	am = aE
S:
	fu = m.G1
	if fu == 0 {
		goto T
	}
	ch = aF
	C = X
	D = P
	E = Q
	F = R
	G = S
	H = T
U:
	bh = am
	ci = ch
	cj = aG
	aM = N
	ck = O
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = m.G1
	if fv == 0 {
		goto W
	}
	I = bh
	J = ci
	z = cj
	j = ck
X:
	fB = m.G1
	if j != 0 {
		goto Y
	}
	cl = 1
Z:
	if cl != 0 {
		goto aa
	}
	bj = aM
ab:
	f8 = m.G1
	if base.B2i32(f8 == 0)|base.B2i32(h == 5) != 0 {
		goto ac
	}
	an = I
ad:
	gF = m.G1
	if gF != 0 {
		goto ae
	}
	Z = base.B2i32(an == 2)
af:
	gG = m.G1
	if gG == 0 {
		goto ag
	}
	aP = an
ah:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(h == 6) != 0 {
		goto ai
	}
	cy = aP
aj:
	gK = m.G1
	if gK == 0 {
		goto ak
	}
	cA = cy
al:
	gM = m.G1
	if gM == 0 {
		goto am
	}
	aQ = cA
	aR = J
an:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(h == 7) != 0 {
		goto ao
	}
	cM = aR
ap:
	cN = aQ
	L = cM
aq:
	hs = m.G1
	if hs == 0 {
		goto ar
	}
	aW = cN
	ap = L
d:
	ht = m.G1
	if ht == 0 {
		goto as
	}
	cO = aW
	cP = ap
at:
	cQ = cO
	cR = cP
au:
	hv = m.G1
	if hv == 0 {
		goto av
	}
	aY = cQ
	bt = cR
	aq = z
aw:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(h == 8) != 0 {
		goto ax
	}
	ae = aY
ay:
	h7 = m.G1
	if h7 == 0 {
		goto az
	}
	by = ae
	bz = aq
e:
	h8 = m.G1
	if h8 == 0 {
		goto aA
	}
aB:
	bA = by
f:
	h9 = m.G1
	if h9 != 0 {
		goto aC
	}
	c1 = -1
aD:
	k = c1
b:
	ia = m.G1
	if ia == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 52
	c8 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	da = *(*int32)(unsafe.Add(a, uint32(f)+8))
	db = *(*int32)(unsafe.Add(a, uint32(f)+12))
	dc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	dd = *(*int32)(unsafe.Add(a, uint32(f)+20))
	de = *(*int32)(unsafe.Add(a, uint32(f)+24))
	df = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dg = *(*int32)(unsafe.Add(a, uint32(f)+32))
	dh = *(*int32)(unsafe.Add(a, uint32(f)+36))
	di = *(*int32)(unsafe.Add(a, uint32(f)+40))
	dj = *(*int32)(unsafe.Add(a, uint32(f)+44))
	dk = *(*int32)(unsafe.Add(a, uint32(f)+48))
	dl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = c9
	bB = dl
	bC = da
	bD = db
	ar = dc
	af = dd
	N = de
	O = df
	P = dg
	Q = dh
	R = di
	S = dj
	T = dk
	goto s
a:
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = x
	id = m.G2
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(id))) = ig + 4
	ih = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = w
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik + 52
	m.StepsLeft = b
	return 0
t:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	h = ds
	goto u
v:
	du = m.G0
	bE = du - 4112
	m.G0 = bE
	bF = *(*int32)(unsafe.Add(a, uint32(d+24)))
	as = base.B2i32(bF == 0)
	y = bF
	c = bE
	goto w
x:
	if as != 0 {
		aj = as
		ak = y
		al = ar
		X = af
		goto c
	}
	bG = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bG != 0 {
		aj = bG
		ak = y
		al = ar
		X = af
		goto c
	}
	dw = *(*int32)(unsafe.Add(a, uint32(d+4)))
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	at = dx
	A = dw
	goto y
z:
	bI = 0
	dz = m.G1
	if dz == 2 {
		goto aF
	}
	au = at
	bK = bI
aG:
	dG = m.G1
	if dG != 0 {
		goto aH
	}
	a4 = 2
aI:
	dH = m.G1
	dI = m.G1
	if dI == 2 {
		goto aJ
	}
	bL = bI
aK:
	if base.B2i32(dH == 0)|base.B2i32(bL == 0) != 0 {
		goto aL
	}
	a5 = au
aM:
	dR = m.G1
	if dR == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d3 = m.G1
	if d3 == 1 {
		l = at
		n = y
		o = A
		p = af
		q = N
		r = O
		s = P
		t = Q
		u = R
		v = S
		w = T
		x = 0
		goto a
	}
	ag = bO
	goto A
aO:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = au
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = a4
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 8
	bO = 0
	goto g
aF:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 8
	dD = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(dD)))
	dE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	dF = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	au = dE
	bK = dF
	goto aG
aH:
	a4 = bK
	goto aI
aJ:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 4
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	bL = dO
	goto aK
aL:
	m.StepsLeft = b - 1
	dP = Fn4020(m, au, 18088272)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		goto aO
	}
	a5 = dP
	goto aM
aN:
	dS = *(*int32)(unsafe.Add(a, uint32(a5+248)))
	if dS != 0 {
		goto aP
	}
	dT = *(*int32)(unsafe.Add(a, uint32(a5+244)))
	bM = dT
aQ:
	bO = bM
	goto g
aP:
	bM = a4
	goto aQ
B:
	ah = af
	goto C
D:
	if ah != 0 {
		bR = ag
		goto I
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	av = c + 12
	goto E
F:
	m.StepsLeft = b - 1
	d7 = Fn8104(m, 3021, av)
	a = m.M
	b = m.StepsLeft
	bP = 1
	d8 = m.G1
	if d8 == bP {
		l = av
		n = y
		o = A
		p = ah
		q = N
		r = O
		s = P
		t = Q
		u = R
		v = S
		w = T
		x = bP
		goto a
	}
	bQ = d7
	goto G
H:
	ea = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aC = A
	aD = ah
	i = base.B2i32(ea&-3 != 0)
	goto N
J:
	bS = -1
	a6 = *(*int32)(unsafe.Add(a, uint32(A+8)))
	bT = base.B2i32(a6 != bS)
	if bT != 0 {
		bU = 1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = bU
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = a6
		aw = a6 + bU
		ax = c + 12
		a7 = bT
		goto K
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 8
	k = bS
	goto b
L:
	ai = 0
	ed = m.G1
	if ed == 2 {
		goto aR
	}
	ay = aw
	az = ai
	aA = ax
	aB = ai
	V = y
	bV = ai
aS:
	eo = m.G1
	if eo == 2 {
		goto aT
	}
	a8 = ai
aU:
	ev = m.G1
	if ev == 0 {
		goto aV
	}
	B = bV
	bX = ai
aW:
	ex = m.G1
	if ex == 0 {
		goto aX
	}
	a9 = V
aY:
	ey = m.G1
	bZ = 0
	if base.B2i32(ey == bZ)|base.B2i32(a8 == bZ) != 0 {
		goto aZ
	}
	ba = a9
a0:
	eB = m.G1
	if eB == 0 {
		bc = ba
		goto h
	}
	bb = ba
a1:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(a8 == 1) != 0 {
		goto a2
	}
	b1 = bb
a3:
	bc = b1
h:
	eF = m.G1
	if eF == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eP = m.G1
	if eP == 1 {
		l = aw
		n = y
		o = ax
		p = a7
		q = N
		r = O
		s = P
		t = Q
		u = R
		v = S
		w = T
		x = 2
		goto a
	}
	b5 = b4
	goto M
aR:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 24
	eh = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(U)))
	ej = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ek = *(*int32)(unsafe.Add(a, uint32(U)+8))
	el = *(*int32)(unsafe.Add(a, uint32(U)+12))
	em = *(*int32)(unsafe.Add(a, uint32(U)+16))
	en = *(*int32)(unsafe.Add(a, uint32(U)+20))
	ay = ei
	az = ej
	aA = ek
	aB = el
	V = em
	bV = en
	goto aS
j:
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = b3
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 4
	eL = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(W))) = ay
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = b2
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = B
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO + 24
	b4 = 0
	goto i
aT:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	a8 = eu
	goto aU
aV:
	ew = m.G0
	bW = ew - 16
	m.G0 = bW
	B = bW
	bX = base.B2i32(V == 0)
	goto aW
aX:
	if bX != 0 {
		bb = V
		goto a1
	}
	c2 = *(*int64)(unsafe.Add(a, uint32(V)+8))
	if !(1000000 <= uint64(c2)) {
		*(*int32)(unsafe.Add(a, uint32(B)+12)) = 0
		il = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(B))) = il
		bY = base.I32_wrap_i64(c2) * 1000
		*(*int32)(unsafe.Add(a, uint32(B)+8)) = bY
		a9 = bY
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 28
	bc = -1
	goto h
aZ:
	m.StepsLeft = b - 1
	ez = Fn9689(m, ay, az, aA, aB, B)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		b2 = a9
		b3 = 0
		goto j
	}
	ba = ez
	goto a0
a2:
	m.StepsLeft = b - 1
	eD = Fn9689(m, ay, az, aA, aB, 0)
	a = m.M
	b = m.StepsLeft
	b0 = 1
	eE = m.G1
	if eE == b0 {
		b2 = bb
		b3 = b0
		goto j
	}
	b1 = eD
	goto a3
a4:
	m.G0 = B + 16
	b4 = bc
	goto i
O:
	eR = base.B2i32(0 < i)
	if 0 < i {
		aj = i
		ak = eR
		al = aC
		X = aD
		goto c
	}
	b6 = i + 1
	switch b6 {
	case 0:
		k = i
		goto b
	case 1:
	default:
		aj = i
		ak = b6
		al = aC
		X = aD
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 73
	bA = i
	goto f
P:
	eT = *(*int32)(unsafe.Add(a, uint32(d+16)))
	eU = *(*int32)(unsafe.Add(a, uint32(d+20)))
	eV = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aE = eV
	aF = eT
	aG = eU
	goto Q
R:
	b7 = 0
	eX = m.G1
	if eX == 2 {
		goto a5
	}
	bd = aE
	be = aF
	bf = aG
	b8 = b7
a6:
	e6 = m.G1
	if e6 == 2 {
		goto a7
	}
	b9 = b7
a8:
	fd = m.G1
	if fd == 0 {
		goto a9
	}
	bg = be
	aI = bf
	aJ = b8
ba:
	ff = m.G1
	ca = 0
	if base.B2i32(ff == ca)|base.B2i32(b9 == ca) != 0 {
		goto bb
	}
	aK = aI
bc:
	fi = m.G1
	if fi == 0 {
		goto bd
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ft = m.G1
	if ft == 1 {
		l = aE
		n = aF
		o = aG
		p = X
		q = N
		r = O
		s = P
		t = Q
		u = R
		v = S
		w = T
		x = 3
		goto a
	}
	am = ce
	goto S
a5:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 16
	e1 = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	e3 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	e4 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	bd = e2
	be = e3
	bf = e4
	b8 = e5
	goto a6
be:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = bd
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = aJ
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 16
	ce = 0
	goto k
a7:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 4
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	b9 = fc
	goto a8
a9:
	fe = m.G0
	Y = fe - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = be
	bg = Y + 8
	aI = Y + 4
	aJ = Y
	goto ba
bb:
	cb = 1
	m.StepsLeft = b - 1
	fg = Fn9714(m, bd, bg, cb, aI)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == cb {
		goto be
	}
	aK = fg
	goto bc
bd:
	if aK != 0 {
		goto bf
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	cd = fj
bg:
	m.G0 = aJ + 16
	ce = cd
	goto k
bf:
	if aK == 76 {
		goto bh
	}
	cc = aK
bi:
	*(*int32)(unsafe.Add(a, _consts[33])) = cc
	cd = -1
	goto bg
bh:
	cc = 8
	goto bi
T:
	if 0 <= am {
		k = am
		goto b
	}
	cf = d + 8
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if cg != 0 {
		k = am
		goto b
	}
	ch = cg
	C = cf
	D = d + 4
	E = d + 24
	F = d + 20
	G = d + 16
	H = d + 12
	goto U
W:
	fw = *(*int32)(unsafe.Add(a, _consts[33]))
	if fw != 6 {
		k = bh
		goto b
	}
	fx = *(*int32)(unsafe.Add(a, uint32(D)))
	fy = *(*int32)(unsafe.Add(a, _consts[33]))
	fz = *(*int32)(unsafe.Add(a, uint32(E)))
	fA = *(*int32)(unsafe.Add(a, uint32(d)))
	I = fA
	J = fx
	z = fy
	j = fz
	goto X
Y:
	cl = fB
	goto Z
aa:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(h == 4) != 0 {
		goto bj
	}
	bi = aM
bk:
	f7 = m.G1
	if bi != 0 {
		goto bl
	}
	cq = 1
bm:
	if cq == 0 {
		bA = I
		goto f
	}
	bj = bi
	goto ab
bj:
	fD = m.G1
	if fD == 2 {
		goto bn
	}
	aN = I
bo:
	fK = m.G1
	fL = m.G1
	if fL == 2 {
		goto bp
	}
	cm = 0
bq:
	if base.B2i32(fK == 0)|base.B2i32(cm == 0) != 0 {
		goto br
	}
	cn = aN
bs:
	fU = m.G1
	if fU == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f6 = m.G1
	if f6 == 1 {
		l = I
		n = J
		o = z
		p = C
		q = aM
		r = j
		s = D
		t = E
		u = F
		v = G
		w = H
		x = 4
		goto a
	}
	bi = cp
	goto bk
bn:
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG - 4
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	aN = fJ
	goto bo
bu:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = 0
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	co = 4
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + co
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = aN
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + co
	cp = 0
	goto l
bp:
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO - 4
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	cm = fR
	goto bq
br:
	m.StepsLeft = b - 1
	fS = Fn4020(m, aN, 18088272)
	a = m.M
	b = m.StepsLeft
	fT = m.G1
	if fT == 1 {
		goto bu
	}
	cn = fS
	goto bs
bt:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(cn+136))))
	cp = fV
	goto l
bl:
	cq = f7
	goto bm
ac:
	cr = 0
	f9 = m.G1
	if f9 == 2 {
		goto bv
	}
	aO = I
	ct = cr
bw:
	gg = m.G1
	if gg != 0 {
		goto bx
	}
	bk = 2
by:
	gh = m.G1
	gi = m.G1
	if gi == 2 {
		goto bz
	}
	cu = cr
bA:
	if base.B2i32(gh == 0)|base.B2i32(cu == 0) != 0 {
		goto bB
	}
	bl = aO
bC:
	gs = m.G1
	if gs == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gE = m.G1
	if gE == 1 {
		l = I
		n = J
		o = z
		p = C
		q = bj
		r = j
		s = D
		t = E
		u = F
		v = G
		w = H
		x = 5
		goto a
	}
	an = cx
	goto ad
bE:
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = 0
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz + 4
	gA = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = aO
	*(*int32)(unsafe.Add(a, uint32(cw)+4)) = bk
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 8
	cx = 0
	goto m
bv:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 8
	gd = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = *(*int32)(unsafe.Add(a, uint32(cs)))
	gf = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	aO = ge
	ct = gf
	goto bw
bx:
	bk = ct
	goto by
bz:
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl - 4
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	cu = gp
	goto bA
bB:
	m.StepsLeft = b - 1
	gq = Fn4020(m, aO, 18088272)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		goto bE
	}
	bl = gq
	goto bC
bD:
	gt = *(*int32)(unsafe.Add(a, uint32(bl+248)))
	if gt != 0 {
		goto bF
	}
	gu = *(*int32)(unsafe.Add(a, uint32(bl+244)))
	cv = gu
bG:
	cx = cv
	goto m
bF:
	cv = bk
	goto bG
ae:
	Z = bj
	goto af
ag:
	if Z != 0 {
		cA = an
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = an
	aP = c + 12
	goto ah
ai:
	m.StepsLeft = b - 1
	gI = Fn8104(m, 3021, aP)
	a = m.M
	b = m.StepsLeft
	gJ = m.G1
	if gJ == 1 {
		l = aP
		n = J
		o = z
		p = C
		q = Z
		r = j
		s = D
		t = E
		u = F
		v = G
		w = H
		x = 6
		goto a
	}
	cy = gI
	goto aj
ak:
	gL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cz = gL & -3
	cN = cz
	L = base.B2i32(cz != 0)
	goto aq
am:
	bm = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if bm != -1 {
		cB = 1
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = cB
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = bm
		aQ = bm + cB
		aR = c + 12
		goto an
	}
	gN = 18889332
	*(*int32)(unsafe.Add(a, _consts[33])) = 8
	aW = gN
	ap = -1
	goto d
ao:
	ao = 0
	gP = m.G1
	if gP == 2 {
		goto bH
	}
	aS = aQ
	aT = ao
	aU = aR
	aV = ao
	ab = j
	cC = ao
bI:
	g0 = m.G1
	if g0 == 2 {
		goto bJ
	}
	bn = ao
bK:
	g7 = m.G1
	if g7 == 0 {
		goto bL
	}
	K = cC
	cE = ao
bM:
	g9 = m.G1
	if g9 == 0 {
		goto bN
	}
	bo = ab
bO:
	ha = m.G1
	cG = 0
	if base.B2i32(ha == cG)|base.B2i32(bn == cG) != 0 {
		goto bP
	}
	bp = bo
bQ:
	hd = m.G1
	if hd == 0 {
		br = bp
		goto n
	}
	bq = bp
bR:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(bn == 1) != 0 {
		goto bS
	}
	cI = bq
bT:
	br = cI
n:
	hh = m.G1
	if hh == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hr = m.G1
	if hr == 1 {
		l = aQ
		n = aR
		o = z
		p = C
		q = Z
		r = j
		s = D
		t = E
		u = F
		v = G
		w = H
		x = 7
		goto a
	}
	cM = cL
	goto ap
bH:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 24
	gT = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(aa)))
	gV = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	gZ = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	aS = gU
	aT = gV
	aU = gW
	aV = gX
	ab = gY
	cC = gZ
	goto bI
p:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = cK
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aS
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aV
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = K
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 24
	cL = 0
	goto o
bJ:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 4
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	bn = g6
	goto bK
bL:
	g8 = m.G0
	cD = g8 - 16
	m.G0 = cD
	K = cD
	cE = base.B2i32(ab == 0)
	goto bM
bN:
	if cE != 0 {
		bq = ab
		goto bR
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	if !(1000000 <= uint64(c3)) {
		*(*int32)(unsafe.Add(a, uint32(K)+12)) = 0
		im = *(*int64)(unsafe.Add(a, uint32(ab)))
		*(*int64)(unsafe.Add(a, uint32(K))) = im
		cF = base.I32_wrap_i64(c3) * 1000
		*(*int32)(unsafe.Add(a, uint32(K)+8)) = cF
		bo = cF
		goto bO
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 28
	br = -1
	goto n
bP:
	m.StepsLeft = b - 1
	hb = Fn9689(m, aS, aT, aU, aV, K)
	a = m.M
	b = m.StepsLeft
	hc = m.G1
	if hc == 1 {
		cJ = bo
		cK = 0
		goto p
	}
	bp = hb
	goto bQ
bS:
	m.StepsLeft = b - 1
	hf = Fn9689(m, aS, aT, aU, aV, 0)
	a = m.M
	b = m.StepsLeft
	cH = 1
	hg = m.G1
	if hg == cH {
		cJ = bq
		cK = cH
		goto p
	}
	cI = hf
	goto bT
bU:
	m.G0 = K + 16
	cL = br
	goto o
ar:
	bs = base.B2i32(0 < L)
	if 0 < L {
		cQ = bs
		cR = L
		goto au
	}
	if L != 0 {
		aW = bs
		ap = L
		goto d
	}
	by = bs
	bz = 73
	goto e
as:
	if z != 0 {
		by = aW
		bz = z
		goto e
	}
	aX = -1
	hu = base.B2i32(ap == aX)
	if ap == aX {
		k = aX
		goto b
	}
	cO = aX
	cP = hu
	goto at
av:
	hw = *(*int32)(unsafe.Add(a, uint32(G)))
	hx = *(*int32)(unsafe.Add(a, uint32(F)))
	hy = *(*int32)(unsafe.Add(a, uint32(H)))
	aY = hy
	bt = hw
	aq = hx
	goto aw
ax:
	cS = 0
	hA = m.G1
	if hA == 2 {
		goto bV
	}
	bu = aY
	bv = bt
	bw = aq
	cT = cS
bW:
	hJ = m.G1
	if hJ == 2 {
		goto bX
	}
	cU = cS
bY:
	hQ = m.G1
	if hQ == 0 {
		goto bZ
	}
	bx = bv
	a0 = bw
	a1 = cT
b0:
	hS = m.G1
	cV = 0
	if base.B2i32(hS == cV)|base.B2i32(cU == cV) != 0 {
		goto b1
	}
	a2 = a0
b2:
	hV = m.G1
	if hV == 0 {
		goto b3
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h6 = m.G1
	if h6 == 1 {
		l = aY
		n = bt
		o = aq
		p = C
		q = Z
		r = j
		s = D
		t = E
		u = F
		v = G
		w = H
		x = 8
		goto a
	}
	ae = cZ
	goto ay
bV:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 16
	hE = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	hG = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	hH = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	bu = hF
	bv = hG
	bw = hH
	cT = hI
	goto bW
b4:
	hX = m.G2
	hY = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = 0
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 4
	h2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(h2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = bu
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = bx
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(a3)+12)) = a1
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 + 16
	cZ = 0
	goto q
bX:
	hK = m.G2
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hM - 4
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	cU = hP
	goto bY
bZ:
	hR = m.G0
	ad = hR - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = bv
	bx = ad + 8
	a0 = ad + 4
	a1 = ad
	goto b0
b1:
	cW = 1
	m.StepsLeft = b - 1
	hT = Fn9714(m, bu, bx, cW, a0)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == cW {
		goto b4
	}
	a2 = hT
	goto b2
b3:
	if a2 != 0 {
		goto b5
	}
	hW = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	cY = hW
b6:
	m.G0 = a1 + 16
	cZ = cY
	goto q
b5:
	if a2 == 76 {
		goto b7
	}
	cX = a2
b8:
	*(*int32)(unsafe.Add(a, _consts[33])) = cX
	cY = -1
	goto b6
b7:
	cX = 8
	goto b8
az:
	if 0 <= ae {
		k = ae
		goto b
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if c0 != 0 {
		k = ae
		goto b
	}
	bh = ae
	ci = c0
	cj = aq
	aM = Z
	ck = j
	goto V
aA:
	*(*int32)(unsafe.Add(a, _consts[33])) = bz
	goto aB
aC:
	c1 = bA
	goto aD
aE:
	m.G0 = c + 4112
	m.StepsLeft = b
	return k
}
func Fn5345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, bV, bW, bX, bY, bZ, A, b0, b1, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, t, u, c, bs, aa, E, bt, F, s, x, ca, cb, cc, cd, ce int32
	var cf, cg, e, ch, ci, bu, H, d, cj, ab, I, O, ck, bv, az, cl int32
	var bw, cm, cn, co, bx, by, ac, aA, J, cp, P, bz, aB, aC, aD, cq int32
	var bA, cr, cs, bB, aE, ct, Q, cu, bC, cv, cw, bD, ad, ae, f, y int32
	var af, cx, cy, cz, C, cA, cB, cC, v, ag, w, z, cD, cE, cF, G int32
	var cG, R, cH, cI, bE, bF, aF, K, L, cJ, ah, aG, aH, cK, cL, cM int32
	var bG, cN, cO, N, ai, cP, aj, aI, aJ, cQ, aK, aL, cR, cS, aM, cT int32
	var S, T, U, V, W, X, Y, Z, cU, cV, cW, ak, aN, aO, aP, aQ int32
	var aR, aS, aT, cX, bH, cY, cZ, aU, aV, aW, aX, aY, aZ, a0, a1, c0 int32
	var c1, c2, bI, a2, a3, a4, a5, a6, a7, a8, c3, c4, al, c5, c6, c7 int32
	var bJ, a9, ba, bb, bc, bd, be, bf, c8, c9, am, da, db, dc, bg, an int32
	var ao, ap, aq, ar, as, at, au, av, aw, dd, de, ax, df, dg, dh, bh int32
	var bi, ay, bj, bk, bl, bm, bn, bo, bp, bq, di, dj, dk, bK, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, dl, dm, br, dn, do, dp, g, h int32
	var i, j, k, l, n, o, p, q, r, dq, dr, ds, dt, du, dv, B int32
	var dw, dx, dy int32
	D = 0
	bV = m.G1
	if bV == 2 {
		goto e
	}
	t = l0
	u = l1
	c = l2
	bs = D
	aa = D
	E = D
	bt = D
	F = D
	s = D
	x = D
f:
	ca = m.G1
	if ca == 2 {
		goto g
	}
	e = D
h:
	ch = m.G1
	if ch == 0 {
		goto i
	}
	H = bs
	d = bt
j:
	cj = m.G1
	if cj == 0 {
		goto k
	}
	I = H
	O = aa
l:
	ck = m.G1
	if I != 0 {
		goto m
	}
	bv = 1
n:
	az = 0
	cl = m.G1
	if base.B2i32(cl == az)|base.B2i32(e == az) != 0 {
		goto o
	}
	bw = az
p:
	if bw != 0 {
		goto q
	}
r:
	cn = m.G1
	if cn == 0 {
		goto s
	}
	ac = I
	aA = O
	J = F
t:
	cp = m.G1
	if cp == 0 {
		goto u
	}
	aC = aA
	aD = E
v:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
x:
	cs = m.G1
	if cs == 0 {
		goto y
	}
	bB = aC
	aE = aD
z:
	ct = m.G1
	if ct == 0 {
		goto A
	}
	ad = t
	ae = u
	f = ac
	y = bB
	af = aE
B:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 2) != 0 {
		goto C
	}
	C = ae
D:
	cA = m.G1
	if cA == 0 {
		goto E
	}
	v = ad
	ag = af
	w = J
	z = x
F:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	G = ag
H:
	cG = m.G1
	if cG == 0 {
		goto I
	}
	aF = C
	K = G
	L = s
J:
	cJ = m.G1
	if cJ == 0 {
		goto K
	}
	aH = aF
L:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
N:
	cM = m.G1
	if cM == 0 {
		goto O
	}
	bG = aH
P:
	cN = m.G1
	if cN == 0 {
		goto Q
	}
	aj = v
	aI = bG
	aJ = y
R:
	cQ = m.G1
	if cQ == 0 {
		goto S
	}
	aL = aj
T:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
V:
	aM = aL
c:
	cT = m.G1
	if cT == 0 {
		goto W
	}
	S = aM
	T = aI
	U = f
	V = aJ
	W = K
	X = w
	Y = L
	Z = z
b:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(e == 6) != 0 {
		goto X
	}
Y:
	cW = m.G1
	if cW == 0 {
		goto Z
	}
	ak = S
	aN = T
	aO = U
	aP = V
	aQ = W
	aR = X
	aS = Y
	aT = Z
aa:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(e == 7) != 0 {
		goto ab
	}
ac:
	cZ = m.G1
	if cZ == 0 {
		goto ad
	}
	aU = ak
	aV = aN
	aW = aO
	aX = aP
	aY = aQ
	aZ = aR
	a0 = aS
	a1 = aT
ae:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(e == 8) != 0 {
		goto af
	}
ag:
	c2 = m.G1
	if c2 == 0 {
		goto ah
	}
	bI = aU
	a2 = aV
	a3 = aW
	a4 = aX
	a5 = aY
	a6 = aZ
	a7 = a0
	a8 = a1
ai:
	c3 = m.G1
	if c3 == 0 {
		goto aj
	}
	al = bI
ak:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(e == 9) != 0 {
		goto al
	}
am:
	c7 = m.G1
	if c7 == 0 {
		goto an
	}
	bJ = al
	a9 = a2
	ba = a3
	bb = a4
	bc = a5
	bd = a6
	be = a7
	bf = a8
ao:
	c8 = m.G1
	if c8 == 0 {
		goto ap
	}
	am = bJ
aq:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(e == 10) != 0 {
		goto ar
	}
as:
	dc = m.G1
	if dc == 0 {
		goto at
	}
	bg = am
	an = a9
	ao = c
	ap = ba
	aq = e
	ar = bb
	as = bc
	at = d
	au = bd
	av = be
	aw = bf
d:
	dd = m.G1
	if dd == 0 {
		goto au
	}
	ax = bg
av:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(aq == 11) != 0 {
		goto aw
	}
ax:
	dh = m.G1
	if dh == 0 {
		goto ay
	}
	bh = ax
	bi = an
	ay = ao
	bj = ap
	bk = aq
	bl = ar
	bm = as
	bn = at
	bo = au
	bp = av
	bq = aw
az:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(bk == 12) != 0 {
		goto aA
	}
aB:
	dk = m.G1
	if dk == 0 {
		goto aC
	}
	bK = bh
	bL = bi
	bM = ay
	bN = bj
	bO = bk
	bP = bl
	bQ = bm
	bR = bn
	bS = bo
	bT = bp
	bU = bq
aD:
	dl = m.G1
	if dl == 0 {
		goto aE
	}
	br = bK
aF:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(bO == 13) != 0 {
		goto aG
	}
aH:
	dp = m.G1
	if dp == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 40
	bZ = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(A)))
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(A)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(A)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+36))
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	t = b0
	u = b9
	c = b1
	bs = b2
	aa = b3
	E = b4
	bt = b5
	F = b6
	s = b7
	x = b8
	goto f
a:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = r
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = q
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 40
	m.StepsLeft = b
	return 0
g:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 4
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	e = cg
	goto h
i:
	ci = m.G0
	bu = ci - 16
	m.G0 = bu
	H = base.B2i32(c == 0)
	d = bu
	goto j
k:
	if H != 0 {
		S = t
		T = u
		U = H
		V = aa
		W = E
		X = F
		Y = s
		Z = x
		goto b
	}
	if c&3 != 0 {
		S = t
		T = u
		U = H
		V = aa
		W = E
		X = F
		Y = s
		Z = x
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if ab&2048 != 0 {
		S = t
		T = u
		U = H
		V = ab
		W = E
		X = F
		Y = s
		Z = x
		goto b
	}
	I = base.B2i32(ab&16415 != 16389)
	O = ab
	goto l
m:
	bv = ck
	goto n
o:
	bw = bv
	goto p
q:
	m.StepsLeft = b - 1
	Fn7563(m, c)
	a = m.M
	b = m.StepsLeft
	cm = m.G1
	if cm == 1 {
		g = t
		h = u
		i = c
		j = I
		k = O
		l = E
		n = d
		o = F
		p = s
		q = x
		r = 0
		goto a
	}
	goto r
s:
	if uint32(t-4) <= 4294967292 {
		ak = t
		aN = u
		aO = I
		aP = O
		aQ = E
		aR = F
		aS = s
		aT = x
		goto aa
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)))
	if co&31 != 12 {
		aU = t
		aV = u
		aW = I
		aX = O
		aY = E
		aZ = F
		a0 = s
		a1 = x
		goto ae
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+16)))
	by = bx & -2
	ac = by
	aA = by
	J = bx
	goto t
u:
	P = aA
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bz = base.B2i32(P == 17968496)
	if P == 17968496 {
		bB = P
		aE = bz
		goto z
	}
	aB = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if aB != 0 {
		P = aB
		goto aJ
	}
	aC = aB
	aD = bz
	goto v
w:
	m.StepsLeft = b - 1
	Fn4018(m, ac, 17968496)
	a = m.M
	b = m.StepsLeft
	bA = 1
	cr = m.G1
	if cr == bA {
		g = t
		h = u
		i = c
		j = ac
		k = aC
		l = aD
		n = d
		o = J
		p = s
		q = x
		r = bA
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Q = c + 20
	if J&1 != 0 {
		goto aK
	}
	cu = *(*int32)(unsafe.Add(a, uint32(Q)))
	bC = cu
aL:
	cv = *(*int32)(unsafe.Add(a, uint32(bC+12)))
	if cv != 2 {
		bI = t
		a2 = u
		a3 = Q
		a4 = Q
		a5 = aE
		a6 = J
		a7 = s
		a8 = x
		goto ai
	}
	cw = *(*int32)(unsafe.Add(a, uint32(u)))
	bD = 4
	ad = d + bD
	ae = u + bD
	f = cw
	y = Q
	af = t - 1
	goto B
aK:
	bC = Q
	goto aL
C:
	m.StepsLeft = b - 1
	cy = Fn5394(m, f, af, ae, ad, d)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		g = ad
		h = ae
		i = c
		j = f
		k = y
		l = af
		n = d
		o = J
		p = s
		q = x
		r = 2
		goto a
	}
	C = cy
	goto D
E:
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	cC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = cC
	ag = d + 8
	w = cB
	z = d + 12
	goto F
G:
	m.StepsLeft = b - 1
	cE = Fn5323(m, C, z, ag)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		g = v
		h = C
		i = c
		j = f
		k = y
		l = ag
		n = d
		o = w
		p = s
		q = z
		r = 3
		goto a
	}
	G = cE
	goto H
I:
	if G == 0 {
		bJ = v
		a9 = C
		ba = f
		bb = y
		bc = G
		bd = w
		be = s
		bf = z
		goto ao
	}
	R = v + w
	if uint32(R) < uint32(v) {
		bg = v
		an = C
		ao = c
		ap = f
		aq = e
		ar = y
		as = G
		at = d
		au = w
		av = R
		aw = z
		goto d
	}
	cH = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if uint32(cH) < uint32(R) {
		bg = v
		an = C
		ao = c
		ap = f
		aq = e
		ar = y
		as = G
		at = d
		au = w
		av = R
		aw = z
		goto d
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)))
	if cI&31 != 12 {
		bh = v
		bi = C
		ay = c
		bj = f
		bk = e
		bl = y
		bm = G
		bn = d
		bo = w
		bp = R
		bq = z
		goto az
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bF = bE & -2
	aF = bF
	K = bF
	L = bE
	goto J
K:
	ah = aF
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 17968496 {
		bG = ah
		goto P
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	if aG != 0 {
		ah = aG
		goto aM
	}
	aH = aG
	goto L
M:
	m.StepsLeft = b - 1
	Fn4018(m, K, 17968496)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		g = v
		h = aH
		i = c
		j = f
		k = y
		l = K
		n = d
		o = w
		p = L
		q = z
		r = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	if L&1 == 0 {
		goto aN
	}
	N = y
aO:
	ai = N + 12
	cP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cP != 2 {
		bK = v
		bL = ai
		bM = c
		bN = f
		bO = e
		bP = N
		bQ = K
		bR = d
		bS = w
		bT = L
		bU = z
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = v
	*(*int32)(unsafe.Add(a, uint32(ai))) = f
	*(*int32)(unsafe.Add(a, uint32(N+4))) = w
	aj = base.B2i32(f == 0)
	aI = ai
	aJ = N
	goto R
aN:
	cO = *(*int32)(unsafe.Add(a, uint32(y)))
	N = cO
	goto aO
S:
	if aj != 0 {
		aM = aj
		goto c
	}
	aK = f & 3
	if aK != 0 {
		aM = aK
		goto c
	}
	aL = aK
	goto T
U:
	m.StepsLeft = b - 1
	Fn4466(m, c, f)
	a = m.M
	b = m.StepsLeft
	cS = m.G1
	if cS == 1 {
		g = aL
		h = aI
		i = c
		j = f
		k = aJ
		l = K
		n = d
		o = w
		p = L
		q = z
		r = 5
		goto a
	}
	goto V
W:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
X:
	m.StepsLeft = b - 1
	Fn4102(m, c)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		g = S
		h = T
		i = c
		j = U
		k = V
		l = W
		n = d
		o = X
		p = Y
		q = Z
		r = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bH = 1
	m.StepsLeft = b - 1
	Fn8600(m, ak, bH, 3)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == bH {
		g = ak
		h = aN
		i = c
		j = aO
		k = aP
		l = aQ
		n = d
		o = aR
		p = aS
		q = aT
		r = 7
		goto a
	}
	goto ac
ad:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	Fn4019(m, c, 16829774)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		g = aU
		h = aV
		i = c
		j = aW
		k = aX
		l = aY
		n = d
		o = aZ
		p = a0
		q = a1
		r = 8
		goto a
	}
	goto ag
ah:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	c4 = *(*int32)(unsafe.Add(a, _consts[50]))
	al = c4
	goto ak
al:
	m.StepsLeft = b - 1
	Fn3992(m, al, 16985492, 0)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		g = al
		h = a2
		i = c
		j = a3
		k = a4
		l = a5
		n = d
		o = a6
		p = a7
		q = a8
		r = 9
		goto a
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	c9 = *(*int32)(unsafe.Add(a, _consts[51]))
	am = c9
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn3992(m, am, 16985568, 0)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		g = am
		h = a9
		i = c
		j = ba
		k = bb
		l = bc
		n = d
		o = bd
		p = be
		q = bf
		r = 10
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	de = *(*int32)(unsafe.Add(a, _consts[52]))
	ax = de
	goto av
aw:
	m.StepsLeft = b - 1
	Fn3992(m, ax, 16984651, 0)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		g = ax
		h = an
		i = ao
		j = ap
		k = ar
		l = as
		n = at
		o = au
		p = av
		q = aw
		r = 11
		goto a
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	m.StepsLeft = b - 1
	Fn4019(m, ay, 16829774)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		g = bh
		h = bi
		i = ay
		j = bj
		k = bl
		l = bm
		n = bn
		o = bo
		p = bp
		q = bq
		r = 12
		goto a
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	dm = *(*int32)(unsafe.Add(a, _consts[50]))
	br = dm
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn3992(m, br, 16985492, 0)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		g = br
		h = bL
		i = bM
		j = bN
		k = bP
		l = bQ
		n = bR
		o = bS
		p = bT
		q = bU
		r = 13
		goto a
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5527(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, bq, br, bs, bt, bu, f, bv, bw, bx, by, bz, bA, bB, bC, bD int32
	var bE, bF, bG, bH, O, i, P, al, am, an, ao, ap, aq, ar, as, at int32
	var au, bI, bJ, bK, bL, bM, bN, bO, s, bP, bQ, n, av, bR, aw, bS int32
	var ax, ay, Q, c, j, k, bT, az, R, aA, w, S, x, l, t, bU int32
	var bV, T, bW, u, aB, bX, bY, aC, y, z, U, bZ, aD, b0, b1, d int32
	var b2, b3, aE, aF, aG, V, aH, b4, aI, aJ, b5, b6, aK, W, A, X int32
	var Y, b7, b8, aL, b9, e, ca, cb, aM, Z, aN, cc, cd, aO, aP, aQ int32
	var aR, aS, aT, o, B, ce, aU, C, v, cf, cg, ch, aV, D, ci, cj int32
	var ck, p, cl, aa, aW, aX, aY, ab, aZ, a0, a1, ac, a2, q, cm, a3 int32
	var a4, cn, a5, co, cp, a6, a7, a8, cq, a9, E, ad, F, cr, ba, cs int32
	var bb, ct, cu, cv, cw, bc, r, cx, ae, cy, af, bd, cz, be, bf, bg int32
	var bh, bi, cA, ag, ah, ai, aj, ak, cB, bj, bk, cC, cD, bl, bm, bn int32
	var cE, cF, cG, G, H, I, J, K, L, N, cH, cI, cJ, cK, cL, cM int32
	var g, cN, cO, cP int32
	var bo, bp int64
	_ = ct
	h = 0
	bq = m.G1
	if bq == 2 {
		goto e
	}
	O = l0
	i = l1
	P = l2
	al = h
	am = h
	an = h
	ao = h
	ap = h
	aq = h
	ar = h
	as = h
	at = h
	au = h
f:
	bI = m.G1
	if bI == 2 {
		goto g
	}
	s = h
h:
	bP = m.G1
	if bP == 0 {
		goto i
	}
	ay = al
	Q = am
	c = an
	j = as
	k = at
j:
	bT = m.G1
	if bT == 0 {
		goto k
	}
	az = ar
l:
	R = ay
	aA = Q
	w = ao
	S = ap
	x = aq
	l = az
	t = au
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU == 0 {
		goto n
	}
	T = aA
o:
	bW = m.G1
	if bW == 0 {
		goto p
	}
	y = R
	z = T
	U = S
q:
	bZ = m.G1
	aD = 0
	if base.B2i32(bZ == aD)|base.B2i32(s == aD) != 0 {
		goto r
	}
	d = w
s:
	b2 = m.G1
	if b2 == 0 {
		goto t
	}
	W = y
	A = z
	X = U
	Y = x
u:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(s == 1) != 0 {
		goto v
	}
	e = Y
w:
	ca = m.G1
	if ca == 0 {
		goto x
	}
	aP = W
	aQ = A
	aR = X
y:
	aS = aP
	aT = aQ
	o = aR
	B = t
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ce = m.G1
	if ce == 0 {
		goto A
	}
	C = aS
	v = aT
B:
	cf = m.G1
	if cf == 0 {
		goto C
	}
	D = C
D:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(s == 2) != 0 {
		goto E
	}
	p = B
F:
	cl = m.G1
	if cl == 0 {
		goto G
	}
	a0 = D
	a1 = v
H:
	ac = a0
	a2 = a1
	q = p
I:
	cm = m.G1
	if cm == 0 {
		goto J
	}
	a5 = a2
K:
	co = m.G1
	if co == 0 {
		goto L
	}
	E = ac
	ad = a5
	F = o
M:
	cr = m.G1
	if E != 0 {
		goto N
	}
	ba = 1
O:
	if ba != 0 {
		goto P
	}
	r = d
Q:
	cx = m.G1
	if cx == 0 {
		goto R
	}
	be = E
	bf = r
	bg = F
	bh = e
	bi = q
S:
	cA = m.G1
	if cA|P == 0 {
		goto c
	}
	ag = be
	ah = bf
	ai = bg
	aj = bh
	ak = bi
d:
	cB = m.G1
	if cB == 0 {
		goto T
	}
c:
	cC = m.G1
	if cC == 0 {
		goto U
	}
b:
	cG = m.G1
	if cG == 0 {
		goto V
	}
W:
	m.StepsLeft = b
	return
e:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 52
	bu = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	by = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+36))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+40))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+44))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+48))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = bv
	i = bH
	P = bw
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
	goto f
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = N
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = L
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 52
	m.StepsLeft = b
	return
g:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	s = bO
	goto h
i:
	bQ = m.G0
	n = bQ - 32
	m.G0 = n
	av = i + 8
	bR = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = bR + 36
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = 0
	ax = n + 16
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = ax
	ay = ax
	Q = aw
	c = n
	j = av
	k = bS
	goto j
k:
	if k != 0 {
		az = k
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = k
	goto b
n:
	bV = *(*int32)(unsafe.Add(a, uint32(l+8)))
	T = base.B2i32(bV == 0)
	goto o
p:
	if T != 0 {
		be = R
		bf = w
		bg = S
		bh = x
		bi = t
		goto S
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	bX = base.B2i32(aB&16 == u)
	if aB&16 == u {
		goto X
	}
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	aC = bY
Y:
	y = aC + 44
	z = u
	U = bX
	goto q
X:
	aC = u
	goto Y
r:
	m.StepsLeft = b - 1
	b0 = Fn5417(m, y, 36)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		G = y
		H = z
		I = w
		J = U
		K = x
		L = t
		N = 0
		goto a
	}
	d = b0
	goto s
t:
	*(*int64)(unsafe.Add(a, uint32(d))) = 1
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	aE = b3 + 68
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = aF + 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG
	bo = 4294967295
	*(*int64)(unsafe.Add(a, uint32(d+24))) = bo
	V = 16
	*(*int64)(unsafe.Add(a, uint32(d+V))) = bo
	*(*int32)(unsafe.Add(a, uint32(d+12))) = aF
	aH = d + 32
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	aI = b4 & 192
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(aI)
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	b5 = base.B2i32(aJ&V == 0)
	if aJ&V == 0 {
		goto Z
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(j)))
	aK = b6
aa:
	W = b5
	A = aK + 44
	X = aI
	Y = aG
	goto u
Z:
	aK = z
	goto aa
v:
	m.StepsLeft = b - 1
	b8 = Fn5417(m, A, 36)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b9 = m.G1
	if b9 == aL {
		G = W
		H = A
		I = d
		J = X
		K = Y
		L = t
		N = aL
		goto a
	}
	e = b8
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(e))) = 1
	cb = *(*int32)(unsafe.Add(a, uint32(j)))
	aM = cb + 68
	Z = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = Z + 1
	aN = e + 32
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	cd = cc & 192
	*(*uint8)(unsafe.Add(a, uint32(aN))) = uint8(cd)
	bp = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+24))) = bp
	*(*int64)(unsafe.Add(a, uint32(e+16))) = bp
	aO = e + 12
	*(*int32)(unsafe.Add(a, uint32(aO))) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	aP = aO
	aQ = Z
	aR = k
	goto y
A:
	aU = *(*int32)(unsafe.Add(a, uint32(o+8)))
	C = base.B2i32(aU == 0)
	v = aU
	goto B
C:
	if C != 0 {
		ac = C
		a2 = v
		q = B
		goto I
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	if cg&16 != 0 {
		goto ab
	}
	aV = 0
ac:
	D = aV + 44
	goto D
ab:
	ch = *(*int32)(unsafe.Add(a, uint32(j)))
	aV = ch
	goto ac
E:
	m.StepsLeft = b - 1
	cj = Fn5417(m, D, 12)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		G = D
		H = v
		I = d
		J = o
		K = e
		L = B
		N = 2
		goto a
	}
	p = cj
	goto F
G:
	aa = v
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = aa + 8
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if aX != 0 {
		aa = aX
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(p+8))) = 0
	aY = 4
	ab = aa + aY
	aZ = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(p+aY))) = aZ
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	*(*int32)(unsafe.Add(a, uint32(aW))) = p
	*(*int32)(unsafe.Add(a, uint32(ab))) = d
	a0 = aZ
	a1 = ab
	goto H
J:
	a3 = base.B2i32(o == l)
	if a3 != 0 {
		a5 = a3
		goto K
	}
	a4 = o + 4
	cn = *(*int32)(unsafe.Add(a, uint32(a4)))
	aS = ac
	aT = a4
	o = cn
	B = q
	goto z
L:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	a6 = d + 8
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
	a8 = 4
	*(*int32)(unsafe.Add(a, uint32(a7+a8))) = d
	cq = *(*int32)(unsafe.Add(a, uint32(l+a8)))
	*(*int32)(unsafe.Add(a, uint32(cp+36))) = cq
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	E = base.B2i32(a9 == 0)
	ad = a9
	F = a6
	goto M
N:
	ba = cr
	goto O
P:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(s == 3) != 0 {
		goto ae
	}
af:
	cv = m.G1
	if cv != 0 {
		goto ag
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = cw
ah:
	r = bc
	goto Q
ae:
	bb = 1
	m.StepsLeft = b - 1
	ct = Fn5420(m, i, c, ad, bb)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == bb {
		G = E
		H = ad
		I = d
		J = F
		K = e
		L = q
		N = 3
		goto a
	}
	goto af
ag:
	bc = d
	goto ah
R:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = e
	*(*int32)(unsafe.Add(a, uint32(e+8))) = r
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = base.B2i32(ae == 0)
	if ae == 0 {
		ag = cy
		ah = r
		ai = F
		aj = e
		ak = q
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bd = af + 4
	*(*int32)(unsafe.Add(a, uint32(bd))) = ae
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(cz+8))) = af
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	ag = af
	ah = r
	ai = bd
	aj = e
	ak = q
	goto d
T:
	bj = l + 4
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if bk != 0 {
		R = ag
		aA = bj
		w = ah
		S = ai
		x = aj
		l = bk
		t = ak
		goto m
	}
	goto c
U:
	cD = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(cD+36))) = k
	bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if bl == 0 {
		goto b
	}
	bm = O + 12
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn+4))) = bl
	cE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(bm))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(cF+8))) = bn
	goto b
V:
	m.G0 = c + 32
	goto W
}
func Fn5730(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, dg, dh, di, dj, dk, A, dl, dm, dn, do, dp, dq, dr, ds, dt int32
	var du, dv, dw, c, bM, bN, bO, L, N, bP, a6, a7, ap, O, P, dx int32
	var dy, dz, dA, dB, dC, dD, f, dE, dF, bQ, dG, dH, Q, F, aq, G int32
	var dI, bR, a8, dJ, dK, dL, dM, dN, ar, dO, dP, dQ, dR, a9, ba, as int32
	var bS, dS, dT, dU, dV, dW, dX, dY, bT, dZ, d0, ab, bb, bc, d1, bU int32
	var bd, d2, d3, bV, d4, d5, d6, d7, d8, d9, ea, at, eb, ec, ed, bW int32
	var ee, bX, ef, eg, bY, eh, au, d, e, ei, be, ej, ek, el, em, en int32
	var bZ, eo, ep, V, b0, eq, er, es, et, eu, ev, ew, bf, ex, b1, av int32
	var b2, ey, aw, ez, b3, eA, eB, bg, eC, ac, b4, eD, eE, bh, eF, eG int32
	var b5, eH, b6, eI, b7, b8, b9, eJ, eK, eL, eM, eN, eO, ca, eP, eQ int32
	var eR, bi, cb, eS, g, eT, bj, eU, eV, eW, eX, eY, bk, eZ, e0, e1 int32
	var v, cc, ad, e2, e3, e4, e5, e6, e7, e8, ae, e9, af, fa, ax, ay int32
	var az, fb, cd, fc, ce, fd, fe, ff, cf, W, fg, fh, aA, cg, fi, ch int32
	var fj, fk, fl, ci, fm, aB, aC, fn, cj, fo, fp, fq, aD, aE, fr, fs int32
	var ft, aF, aG, aH, fu, fv, fw, fx, fy, fz, bl, fA, fB, fC, aI, fD int32
	var bm, fE, bn, fF, fG, fH, fI, fJ, bo, fK, fL, fM, w, ck, ag, fN int32
	var fO, fP, fQ, fR, fS, fT, ah, fU, ai, fV, aJ, aK, aL, fW, cl, fX int32
	var cm, fY, fZ, f0, cn, X, f1, f2, aM, co, f3, cp, f4, f5, f6, cq int32
	var f7, aN, aO, f8, cr, f9, ga, gb, aP, aQ, gc, gd, ge, aR, aS, aT int32
	var gf, gg, gh, gi, gj, gk, bp, gl, gm, gn, aU, gp, bq, gq, br, gr int32
	var gs, gt, gu, gv, bs, gw, gx, gy, Y, cs, ct, gz, gA, gB, gC, gD int32
	var gE, gF, cu, gG, gH, cv, gI, cw, bt, bu, gJ, cx, cy, gK, gL, cz int32
	var gM, gN, gO, gP, gQ, gR, gS, bv, gT, gU, gV, cA, gW, h, gX, cB int32
	var x, D, cC, cD, E, aj, gY, cE, cF, cG, gZ, cH, aV, bw, g0, cI int32
	var R, aW, g1, bx, g2, g3, g4, g5, g6, cJ, g7, g8, aX, cK, g9, ha int32
	var hb, hc, hd, he, hf, cL, hg, cM, S, cN, hh, hi, hj, cO, hk, hl int32
	var by, hm, cP, hn, ho, hp, hq, hr, hs, ht, cQ, hu, hv, hw, cR, hx int32
	var cS, hy, hz, aY, hA, hB, hC, H, hD, Z, hE, cT, hF, hG, hH, hI int32
	var cU, ak, hJ, hK, hL, cV, aZ, I, hM, cW, y, a0, hN, cX, hO, cY int32
	var hP, hQ, cZ, hR, hS, c0, hT, hU, a1, bz, hV, hW, hX, c1, hY, hZ int32
	var c2, T, al, h0, c3, h1, a2, a3, h2, h3, h4, c4, h5, bA, bB, h6 int32
	var bC, bD, c5, J, U, h7, c6, bE, bF, K, c7, h8, h9, C, ia, ib int32
	var ic, am, id, ie, an, c8, ig, c9, ih, ii, ij, ik, il, bG, im, in int32
	var io, bH, bI, a4, ip, iq, ir, is, it, iu, iv, iw, da, db, ix, iy int32
	var dc, iz, iA, iB, iC, iD, iE, iF, bJ, iG, iH, iI, dd, iJ, ao, de int32
	var iK, a5, iL, iM, iN, df, bK, aa, iO, iP, iQ, iR, iS, iT, iU, bL int32
	var iV, iW, i, j, k, l, n, o, p, q, r, s, t, u, iX, iY int32
	var iZ, i0, i1, i2, B, i3, i4, i5 int32
	_, _ = iP, iS
	z = 0
	dg = m.G1
	if dg == 2 {
		goto r
	}
	c = l0
	bM = z
	bN = z
	bO = z
	L = z
	N = z
	bP = z
	a6 = z
	a7 = z
	ap = z
	O = z
	P = z
s:
	dx = m.G1
	if dx == 2 {
		goto t
	}
	f = z
u:
	dE = m.G1
	if dE == 0 {
		goto v
	}
	Q = bM
	F = bN
	aq = bO
	G = bP
w:
	dI = m.G1
	bR = 0
	if base.B2i32(dI == bR)|base.B2i32(f == bR) != 0 {
		goto x
	}
	bX = aq
y:
	ef = m.G1
	if ef == 0 {
		goto z
	}
	au = bX
	d = a6
	e = a7
A:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(f == 1) != 0 {
		goto B
	}
	g = ap
C:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	bm = au
E:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	bq = bm
G:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
	h = bq
I:
	gX = m.G1
	if gX == 0 {
		goto J
	}
	cB = N
	x = O
K:
	D = Q
	cC = F
	cD = L
	E = cB
	aj = P
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = m.G1
	if gY == 0 {
		goto M
	}
	aV = cC
	bw = cD
N:
	g0 = m.G1
	if g0 == 0 {
		goto O
	}
	R = aV
	aW = bw
P:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(f == 5) != 0 {
		goto Q
	}
	cS = aW
R:
	hy = m.G1
	if hy == 0 {
		goto S
	}
	aY = cS
T:
	hA = m.G1
	if base.B2i32(hA == 0)|base.B2i32(f == 6) != 0 {
		goto U
	}
	H = aY
V:
	hD = m.G1
	if hD == 0 {
		goto W
	}
	Z = aj
X:
	hE = m.G1
	cT = 0
	if Z&base.B2i32(hE == cT) == cT {
		goto Y
	}
	ak = R
Z:
	hJ = m.G1
	if base.B2i32(hJ == 0)|base.B2i32(f == 8) != 0 {
		goto aa
	}
ab:
	hL = m.G1
	if hL == 0 {
		goto ac
	}
	cV = ak
	aZ = H
	I = Z
ad:
	hM = m.G1
	if hM == 0 {
		goto ae
	}
	y = D
	a0 = cV
af:
	hN = m.G1
	if hN == 0 {
		goto ag
	}
	bz = a0
ah:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(f == 9) != 0 {
		goto ai
	}
	c1 = y
aj:
	hY = m.G1
	if hY == 0 {
		goto ak
	}
	c2 = c1
al:
	T = c2
	al = bz
b:
	h0 = m.G1
	if h0 == 0 {
		goto am
	}
	a2 = c
	a3 = al
an:
	h2 = m.G1
	if base.B2i32(h2 == 0)|base.B2i32(f == 10) != 0 {
		goto ao
	}
	c4 = a2
ap:
	h5 = m.G1
	if h5 == 0 {
		goto aq
	}
	bD = c4
	c5 = T
	J = h
	U = aZ
ar:
	h7 = m.G1
	if h7 == 0 {
		goto as
	}
	c6 = a3
at:
	bE = bD
	bF = c5
	K = c6
	c7 = E
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = m.G1
	if h8 == 0 {
		goto av
	}
	C = c7
aw:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(f == 11) != 0 {
		goto ax
	}
	am = bF
ay:
	id = m.G1
	ie = m.G1
	if ie != 0 {
		goto az
	}
	an = base.B2i32(am != 2)
aA:
	if an != 0 {
		goto aB
	}
	c8 = 1
aC:
	if c8 != 0 {
		goto aD
	}
	bK = an
	aa = am
aE:
	iO = m.G1
	if base.B2i32(iO == 0)|base.B2i32(f == 14) != 0 {
		goto aF
	}
aG:
	iR = m.G1
	if base.B2i32(iR == 0)|base.B2i32(f == 15) != 0 {
		goto aH
	}
aI:
	iU = m.G1
	if iU == 0 {
		goto aJ
	}
k:
	iW = m.G1
	if iW == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 48
	dk = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(A)))
	dm = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(A)+16))
	do = *(*int32)(unsafe.Add(a, uint32(A)+20))
	dp = *(*int32)(unsafe.Add(a, uint32(A)+24))
	dq = *(*int32)(unsafe.Add(a, uint32(A)+28))
	dr = *(*int32)(unsafe.Add(a, uint32(A)+32))
	ds = *(*int32)(unsafe.Add(a, uint32(A)+36))
	dt = *(*int32)(unsafe.Add(a, uint32(A)+40))
	du = *(*int32)(unsafe.Add(a, uint32(A)+44))
	dv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	c = dl
	bM = dv
	bN = dm
	bO = dw
	L = dn
	N = do
	bP = dp
	a6 = dq
	a7 = dr
	ap = ds
	O = dt
	P = du
	goto s
a:
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = u
	iZ = m.G2
	i0 = m.G2
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(iZ))) = i1 + 4
	i2 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(B)+44)) = t
	i3 = m.G2
	i4 = m.G2
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i5 + 48
	m.StepsLeft = b
	return 0
t:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 4
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	f = dD
	goto u
v:
	dF = m.G0
	bQ = dF - 16
	m.G0 = bQ
	dG = *(*int32)(unsafe.Add(a, uint32(c+32)))
	dH = *(*int32)(unsafe.Add(a, uint32(c+48)))
	Q = 0
	F = dG
	aq = dH
	G = bQ
	goto w
x:
	a8 = 0
	dJ = m.G1
	if dJ == 2 {
		goto aL
	}
	a9 = aq
	ba = 3211
	as = a8
	bS = a8
aM:
	dS = m.G1
	if dS == 2 {
		goto aN
	}
	bT = a8
aO:
	dZ = m.G1
	if dZ == 0 {
		goto aP
	}
	bb = ba
	bc = bS
aQ:
	d1 = m.G1
	bU = 0
	if base.B2i32(d1 == bU)|base.B2i32(bT == bU) != 0 {
		goto aR
	}
	bV = as
aS:
	d4 = m.G1
	if d4 == 0 {
		goto aT
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ee = m.G1
	if ee == 1 {
		i = c
		j = Q
		k = F
		l = aq
		n = L
		o = N
		p = a6
		q = a7
		r = ap
		s = O
		t = P
		u = 0
		goto a
	}
	bX = bW
	goto y
aL:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 16
	dN = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dN)))
	dO = *(*int32)(unsafe.Add(a, uint32(ar)))
	dP = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	a9 = dO
	ba = dP
	as = dQ
	bS = dR
	goto aM
aU:
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d6))) = bd
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 4
	ea = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(at))) = a9
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = bc
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed + 16
	bW = 0
	goto l
aN:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	bT = dY
	goto aO
aP:
	d0 = m.G0
	ab = d0 - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = ba
	bb = ab + 8
	bc = ab
	goto aQ
aR:
	bd = 0
	m.StepsLeft = b - 1
	d2 = Fn7478(m, a9, 4157, bd, bb, bd)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		goto aU
	}
	bV = d2
	goto aS
aT:
	m.G0 = bc + 16
	bW = bV
	goto l
z:
	eg = *(*int32)(unsafe.Add(a, uint32(c+40)))
	bY = c + 44
	eh = *(*int32)(unsafe.Add(a, uint32(bY)))
	au = bY
	d = eh
	e = eg
	goto A
B:
	be = 0
	ej = m.G1
	if ej == 2 {
		goto aV
	}
	V = d
	b0 = be
aW:
	eq = m.G1
	if eq == 2 {
		goto aX
	}
	bf = be
aY:
	ex = m.G1
	if ex == 0 {
		goto aZ
	}
	av = b0
	b2 = be
a0:
	ey = m.G1
	if ey == 0 {
		goto a1
	}
	aw = av
a2:
	ez = m.G1
	b3 = 0
	if base.B2i32(ez == b3)|base.B2i32(bf == b3) != 0 {
		goto a3
	}
	bg = V
a4:
	eC = m.G1
	if eC == 0 {
		goto a5
	}
	ac = bg
	b4 = aw
a6:
	eD = m.G1
	if eD == 0 {
		goto a7
	}
	bh = b4
a8:
	eF = m.G1
	if base.B2i32(eF == 0)|base.B2i32(bf == 1) != 0 {
		goto a9
	}
	b6 = ac
ba:
	eI = m.G1
	if eI == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cb = 1
	eS = m.G1
	if eS == cb {
		i = c
		j = Q
		k = F
		l = au
		n = L
		o = N
		p = d
		q = e
		r = ap
		s = O
		t = P
		u = cb
		goto a
	}
	g = bi
	goto C
aV:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 8
	en = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(en)))
	eo = *(*int32)(unsafe.Add(a, uint32(bZ)))
	ep = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	V = eo
	b0 = ep
	goto aW
m:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = b9
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = b7
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = b8
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 8
	bi = 0
	goto g
aX:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 4
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	bf = ew
	goto aY
aZ:
	b1 = *(*int32)(unsafe.Add(a, uint32(V)))
	av = b1
	b2 = b1 & 32768
	goto a0
a1:
	if b2 != 0 {
		ac = V
		b4 = av
		goto a6
	}
	aw = int32(uint32(av)>>16) & 15
	goto a2
a3:
	m.StepsLeft = b - 1
	eA = Fn4744(m, V, aw)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		b7 = V
		b8 = aw
		b9 = 0
		goto m
	}
	bg = eA
	goto a4
a5:
	bi = bg
	goto g
a7:
	eE = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	bh = eE
	goto a8
a9:
	m.StepsLeft = b - 1
	eG = Fn4744(m, ac, bh)
	a = m.M
	b = m.StepsLeft
	b5 = 1
	eH = m.G1
	if eH == b5 {
		b7 = ac
		b8 = bh
		b9 = b5
		goto m
	}
	b6 = eG
	goto ba
bb:
	bi = b6
	goto g
D:
	bj = 0
	eU = m.G1
	if eU == 2 {
		goto bc
	}
	v = e
	cc = bj
	ad = bj
bd:
	e2 = m.G1
	if e2 == 2 {
		goto be
	}
	ae = bj
bf:
	e9 = m.G1
	if e9 != 0 {
		goto bg
	}
	af = base.B2i32(v == 0)
bh:
	fa = m.G1
	if fa == 0 {
		goto bi
	}
	ay = af
	az = ad
bj:
	fb = m.G1
	if az != 0 {
		goto bk
	}
	cd = 1
bl:
	if cd != 0 {
		goto bm
	}
	W = ay
bn:
	fg = m.G1
	fh = m.G1
	if fh != 0 {
		goto bo
	}
	aA = base.B2i32(uint32(W) < 33554432)
bp:
	if aA != 0 {
		goto bq
	}
	cg = 1
br:
	if cg != 0 {
		goto bs
	}
bt:
	fl = m.G1
	if fl == 0 {
		goto bu
	}
	aB = W
	aC = aA
bv:
	fn = m.G1
	if aC != 0 {
		goto bw
	}
	cj = 1
bx:
	if cj != 0 {
		goto by
	}
bz:
	fq = m.G1
	if fq == 0 {
		goto bA
	}
	aD = aB
	aE = aC
h:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(ae == 3) != 0 {
		goto bB
	}
bC:
	ft = m.G1
	if ft == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	fD = m.G1
	if fD == 1 {
		i = c
		j = Q
		k = F
		l = au
		n = L
		o = N
		p = d
		q = e
		r = g
		s = O
		t = P
		u = 2
		goto a
	}
	bm = aI
	goto E
bc:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 12
	eY = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	e0 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	v = eZ
	cc = e0
	ad = e1
	goto bd
d:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = aH
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = v
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = aG
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 12
	aI = 0
	goto c
be:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	ae = e8
	goto bf
bg:
	af = cc
	goto bh
bi:
	if af != 0 {
		aD = af
		aE = ad
		goto h
	}
	if v&3 != 0 {
		aD = af
		aE = ad
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if ax&2048 != 0 {
		aD = ax
		aE = ad
		goto h
	}
	ay = ax
	az = base.B2i32(ax&16415 != 16389)
	goto bj
bk:
	cd = fb
	goto bl
bm:
	fc = m.G1
	ce = 0
	if base.B2i32(fc == ce)|base.B2i32(ae == ce) != 0 {
		goto bE
	}
bF:
	fe = m.G1
	if fe != 0 {
		goto bG
	}
	ff = *(*int32)(unsafe.Add(a, uint32(v)))
	cf = ff
bH:
	W = cf
	goto bn
bE:
	m.StepsLeft = b - 1
	Fn7563(m, v)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == 1 {
		aF = ay
		aG = az
		aH = 0
		goto d
	}
	goto bF
bG:
	cf = ay
	goto bH
bo:
	aA = az
	goto bp
bq:
	cg = fg
	goto br
bs:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(ae == 1) != 0 {
		goto bI
	}
bJ:
	fk = m.G1
	if fk == 0 {
		goto bK
	}
	goto bt
bI:
	m.StepsLeft = b - 1
	Fn4733(m, v, 2623, 0)
	a = m.M
	b = m.StepsLeft
	ch = 1
	fj = m.G1
	if fj == ch {
		aF = W
		aG = aA
		aH = ch
		goto d
	}
	goto bJ
bK:
	aI = v
	goto c
bu:
	if W&32768 != 0 {
		ci = v + 16
		m.StepsLeft = b - 1
		Fn7458(m, ci)
		a = m.M
		b = m.StepsLeft
		fm = *(*int32)(unsafe.Add(a, uint32(v)))
		aB = ci
		aC = base.B2i32(fm&-33521664 != 32768)
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = W & 16809983
	aI = v
	goto c
bw:
	cj = fn
	goto bx
by:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(ae == 2) != 0 {
		goto bL
	}
bM:
	goto bz
bL:
	m.StepsLeft = b - 1
	Fn7490(m, aB)
	a = m.M
	b = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		aF = aB
		aG = aC
		aH = 2
		goto d
	}
	goto bM
bA:
	aI = v
	goto c
bB:
	m.StepsLeft = b - 1
	Fn4102(m, v)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		aF = aD
		aG = aE
		aH = 3
		goto d
	}
	goto bC
bD:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	bn = 0
	fF = m.G1
	if fF == 2 {
		goto bN
	}
	w = d
	ck = bn
	ag = bn
bO:
	fN = m.G1
	if fN == 2 {
		goto bP
	}
	ah = bn
bQ:
	fU = m.G1
	if fU != 0 {
		goto bR
	}
	ai = base.B2i32(w == 0)
bS:
	fV = m.G1
	if fV == 0 {
		goto bT
	}
	aK = ai
	aL = ag
bU:
	fW = m.G1
	if aL != 0 {
		goto bV
	}
	cl = 1
bW:
	if cl != 0 {
		goto bX
	}
	X = aK
bY:
	f1 = m.G1
	f2 = m.G1
	if f2 != 0 {
		goto bZ
	}
	aM = base.B2i32(uint32(X) < 33554432)
b0:
	if aM != 0 {
		goto b1
	}
	co = 1
b2:
	if co != 0 {
		goto b3
	}
b4:
	f6 = m.G1
	if f6 == 0 {
		goto b5
	}
	aN = X
	aO = aM
b6:
	f8 = m.G1
	if aO != 0 {
		goto b7
	}
	cr = 1
b8:
	if cr != 0 {
		goto b9
	}
ca:
	gb = m.G1
	if gb == 0 {
		goto cb
	}
	aP = aN
	aQ = aO
i:
	gc = m.G1
	if base.B2i32(gc == 0)|base.B2i32(ah == 3) != 0 {
		goto cc
	}
cd:
	ge = m.G1
	if ge == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	gp = m.G1
	if gp == 1 {
		i = c
		j = Q
		k = F
		l = bm
		n = L
		o = N
		p = d
		q = e
		r = g
		s = O
		t = P
		u = 3
		goto a
	}
	bq = aU
	goto G
bN:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 12
	fJ = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(bo)))
	fL = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	fM = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	w = fK
	ck = fL
	ag = fM
	goto bO
f:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = aT
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = w
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = aS
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 12
	aU = 0
	goto e
bP:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	ah = fT
	goto bQ
bR:
	ai = ck
	goto bS
bT:
	if ai != 0 {
		aP = ai
		aQ = ag
		goto i
	}
	if w&3 != 0 {
		aP = ai
		aQ = ag
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if aJ&2048 != 0 {
		aP = aJ
		aQ = ag
		goto i
	}
	aK = aJ
	aL = base.B2i32(aJ&16415 != 16389)
	goto bU
bV:
	cl = fW
	goto bW
bX:
	fX = m.G1
	cm = 0
	if base.B2i32(fX == cm)|base.B2i32(ah == cm) != 0 {
		goto cf
	}
cg:
	fZ = m.G1
	if fZ != 0 {
		goto ch
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(w)))
	cn = f0
ci:
	X = cn
	goto bY
cf:
	m.StepsLeft = b - 1
	Fn7563(m, w)
	a = m.M
	b = m.StepsLeft
	fY = m.G1
	if fY == 1 {
		aR = aK
		aS = aL
		aT = 0
		goto f
	}
	goto cg
ch:
	cn = aK
	goto ci
bZ:
	aM = aL
	goto b0
b1:
	co = f1
	goto b2
b3:
	f3 = m.G1
	if base.B2i32(f3 == 0)|base.B2i32(ah == 1) != 0 {
		goto cj
	}
ck:
	f5 = m.G1
	if f5 == 0 {
		goto cl
	}
	goto b4
cj:
	m.StepsLeft = b - 1
	Fn4733(m, w, 2623, 0)
	a = m.M
	b = m.StepsLeft
	cp = 1
	f4 = m.G1
	if f4 == cp {
		aR = X
		aS = aM
		aT = cp
		goto f
	}
	goto ck
cl:
	aU = w
	goto e
b5:
	if X&32768 != 0 {
		cq = w + 16
		m.StepsLeft = b - 1
		Fn7458(m, cq)
		a = m.M
		b = m.StepsLeft
		f7 = *(*int32)(unsafe.Add(a, uint32(w)))
		aN = cq
		aO = base.B2i32(f7&-33521664 != 32768)
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = X & 16809983
	aU = w
	goto e
b7:
	cr = f8
	goto b8
b9:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(ah == 2) != 0 {
		goto cm
	}
cn:
	goto ca
cm:
	m.StepsLeft = b - 1
	Fn7490(m, aN)
	a = m.M
	b = m.StepsLeft
	ga = m.G1
	if ga == 1 {
		aR = aN
		aS = aO
		aT = 2
		goto f
	}
	goto cn
cb:
	aU = w
	goto e
cc:
	m.StepsLeft = b - 1
	Fn4102(m, w)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		aR = aP
		aS = aQ
		aT = 3
		goto f
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	br = 0
	gr = m.G1
	if gr == 2 {
		goto co
	}
	Y = F
	cs = br
	ct = br
cp:
	gz = m.G1
	if gz == 2 {
		goto cq
	}
	cu = br
cr:
	gG = m.G1
	if gG == 0 {
		goto cs
	}
	bt = cs
	bu = ct
ct:
	gJ = m.G1
	cx = 0
	if base.B2i32(gJ == cx)|base.B2i32(cu == cx) != 0 {
		goto cu
	}
	cz = Y
cv:
	gM = m.G1
	if gM == 0 {
		goto cw
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gW = m.G1
	if gW == 1 {
		i = c
		j = Q
		k = F
		l = bq
		n = L
		o = N
		p = d
		q = e
		r = g
		s = O
		t = P
		u = 4
		goto a
	}
	h = cA
	goto I
co:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 12
	gv = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(bs)))
	gx = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	Y = gw
	cs = gy
	ct = gx
	goto cp
cx:
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = cy
	gP = m.G2
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gP))) = gR + 4
	gS = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(gS)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = Y
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bt
	gT = m.G2
	gU = m.G2
	gV = *(*int32)(unsafe.Add(a, uint32(gU)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gV + 12
	cA = 0
	goto n
cq:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	cu = gF
	goto cr
cs:
	gH = *(*int32)(unsafe.Add(a, _consts[36]))
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if cv&8192 != 0 {
		goto cy
	}
	gI = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	cw = gI
cz:
	bt = gH
	bu = cw
	goto ct
cy:
	cw = int32(uint32(cv)>>15) & 127
	goto cz
cu:
	cy = 0
	m.StepsLeft = b - 1
	gK = Fn3088(m, Y, bt, cy, bu)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		goto cx
	}
	cz = gK
	goto cv
cw:
	cA = cz
	goto n
J:
	cB = 1
	x = h + 12
	goto K
M:
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	cF = 0
	cG = base.B2i32(cE&8192 == cF)
	if cG == cF {
		goto cA
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(x)))
	cH = gZ
cB:
	aV = base.B2i32(cH <= D)
	bw = cG
	goto N
cA:
	cH = int32(uint32(cE)>>15) & 127
	goto cB
O:
	if aV != 0 {
		cV = aV
		aZ = bw
		I = aj
		goto ad
	}
	m.StepsLeft = b - 1
	cI = Fn3086(m, h, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = cI
	R = cI
	aW = G + 12
	goto P
Q:
	bx = 0
	g2 = m.G1
	if g2 == 2 {
		goto cC
	}
	aX = aW
	cK = bx
cD:
	g9 = m.G1
	if g9 == 2 {
		goto cE
	}
	cL = bx
cF:
	hg = m.G1
	if hg == 0 {
		goto cG
	}
	S = cK
	cN = bx
cH:
	hh = m.G1
	if hh == 0 {
		goto cI
	}
cJ:
	hj = m.G1
	cO = 0
	if base.B2i32(hj == cO)|base.B2i32(cL == cO) != 0 {
		goto cK
	}
	by = S
cL:
	hm = m.G1
	if hm == 0 {
		goto cM
	}
cN:
	cP = by
cO:
	hn = m.G1
	if hn == 0 {
		goto cP
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hx = m.G1
	if hx == 1 {
		i = c
		j = D
		k = R
		l = h
		n = aW
		o = E
		p = d
		q = e
		r = g
		s = x
		t = aj
		u = 5
		goto a
	}
	cS = cR
	goto R
cC:
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 - 8
	g6 = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	g8 = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	aX = g7
	cK = g8
	goto cD
cQ:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = 0
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = aX
	*(*int32)(unsafe.Add(a, uint32(cQ)+4)) = S
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 8
	cR = 0
	goto o
cE:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	cL = hf
	goto cF
cG:
	cM = *(*int32)(unsafe.Add(a, uint32(aX)))
	S = cM
	cN = base.B2i32(cM == 0)
	goto cH
cI:
	if cN != 0 {
		goto p
	}
	if S&3 != 0 {
		goto p
	}
	hi = *(*int32)(unsafe.Add(a, uint32(S)))
	if hi&31 == 5 {
		cP = S
		goto cO
	}
p:
	goto cJ
cK:
	m.StepsLeft = b - 1
	hk = Fn6093(m, S, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		goto cQ
	}
	by = hk
	goto cL
cM:
	*(*int32)(unsafe.Add(a, uint32(aX))) = by
	goto cN
cP:
	cR = cP
	goto o
S:
	hz = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aY = hz
	goto T
U:
	m.StepsLeft = b - 1
	hB = Fn7525(m, aY)
	a = m.M
	b = m.StepsLeft
	hC = m.G1
	if hC == 1 {
		i = c
		j = D
		k = R
		l = h
		n = aY
		o = E
		p = d
		q = e
		r = g
		s = x
		t = aj
		u = 6
		goto a
	}
	H = hB
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = H
	Z = base.B2i32(R == H)
	goto X
Y:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(f == 7) != 0 {
		goto cR
	}
cS:
	hH = m.G1
	if hH != 0 {
		goto cT
	}
	hI = *(*int32)(unsafe.Add(a, uint32(G)+12))
	cU = hI
cU:
	ak = cU
	goto Z
cR:
	m.StepsLeft = b - 1
	Fn3074(m, h, D, H)
	a = m.M
	b = m.StepsLeft
	hG = m.G1
	if hG == 1 {
		i = c
		j = D
		k = R
		l = h
		n = H
		o = E
		p = d
		q = e
		r = g
		s = x
		t = Z
		u = 7
		goto a
	}
	goto cS
cT:
	cU = R
	goto cU
aa:
	m.StepsLeft = b - 1
	Fn5765(m, c, ak, E)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		i = c
		j = D
		k = ak
		l = h
		n = H
		o = E
		p = d
		q = e
		r = g
		s = x
		t = Z
		u = 8
		goto a
	}
	goto ab
ac:
	D = D + 1
	cC = ak
	cD = H
	E = E + 2
	aj = Z
	goto L
ae:
	cW = *(*int32)(unsafe.Add(a, uint32(c+32)))
	y = cW
	a0 = base.B2i32(cW == 0)
	goto af
ag:
	if a0 != 0 {
		T = y
		al = a0
		goto b
	}
	cX = y & 3
	if cX != 0 {
		T = y
		al = cX
		goto b
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	cY = hO & 8
	if cY != 0 {
		T = y
		al = cY
		goto b
	}
	hP = *(*int32)(unsafe.Add(a, uint32(h)))
	if hP&12288 != 4096 {
		goto j
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if hQ&12288 != 4096 {
		goto j
	}
	cZ = 16
	hR = *(*int32)(unsafe.Add(a, uint32(h+cZ)))
	hS = *(*int32)(unsafe.Add(a, uint32(y+cZ)))
	if hR != hS {
		goto j
	}
	c0 = 12
	hT = *(*int32)(unsafe.Add(a, uint32(h+c0)))
	hU = *(*int32)(unsafe.Add(a, uint32(y+c0)))
	if hT == hU {
		a1 = 6
		goto cV
	}
j:
	a1 = 0
cV:
	if a1 != 0 {
		T = y
		al = a1
		goto b
	}
	bz = a1
	goto ah
ai:
	m.StepsLeft = b - 1
	hW = Fn3124(m, y, h)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		i = c
		j = y
		k = bz
		l = h
		n = aZ
		o = E
		p = d
		q = e
		r = g
		s = x
		t = I
		u = 9
		goto a
	}
	c1 = hW
	goto aj
ak:
	hZ = *(*int32)(unsafe.Add(a, uint32(c+32)))
	c2 = hZ
	goto al
am:
	c3 = c + 36
	h1 = *(*int32)(unsafe.Add(a, uint32(c3)))
	a2 = h1
	a3 = c3
	goto an
ao:
	m.StepsLeft = b - 1
	h3 = Fn3124(m, a2, T)
	a = m.M
	b = m.StepsLeft
	h4 = m.G1
	if h4 == 1 {
		i = a2
		j = T
		k = a3
		l = h
		n = aZ
		o = E
		p = d
		q = e
		r = g
		s = x
		t = I
		u = 10
		goto a
	}
	c4 = h3
	goto ap
aq:
	bA = *(*int32)(unsafe.Add(a, uint32(a3)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bB&8192 != 0 {
		goto cW
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(bA+12)))
	bC = h6
cX:
	bD = base.B2i32(bC <= 0)
	c5 = bB
	J = bC
	U = bA
	goto ar
cW:
	bC = int32(uint32(bB)>>15) & 127
	goto cX
as:
	if bD != 0 {
		goto k
	}
	c6 = 0
	goto at
av:
	m.StepsLeft = b - 1
	h9 = Fn3086(m, U, K)
	a = m.M
	b = m.StepsLeft
	C = h9
	goto aw
ax:
	m.StepsLeft = b - 1
	ib = Fn4759(m, g, C)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		i = bE
		j = bF
		k = K
		l = J
		n = U
		o = C
		p = d
		q = e
		r = g
		s = x
		t = I
		u = 11
		goto a
	}
	am = ib
	goto ay
az:
	an = bE
	goto aA
aB:
	c8 = id
	goto aC
aD:
	ig = m.G1
	if base.B2i32(ig == 0)|base.B2i32(f == 12) != 0 {
		goto cY
	}
	ao = am
cZ:
	if ao == 2 {
		goto c0
	}
	de = ao
c1:
	iK = m.G1
	if iK != 0 {
		goto c2
	}
	a5 = de
c3:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(f == 13) != 0 {
		goto c4
	}
	df = ao
c5:
	bK = a5
	aa = df
	goto aE
cY:
	c9 = 2
	ih = m.G1
	if ih == c9 {
		goto c6
	}
	bH = C
	bI = 0
	a4 = c9
c7:
	ip = m.G1
	iq = m.G1
	if iq == 2 {
		goto c8
	}
	da = 0
c9:
	if base.B2i32(ip == 0)|base.B2i32(da == 0) != 0 {
		goto da
	}
	dc = a4
db:
	iz = m.G1
	if iz == 0 {
		goto dc
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	iJ = m.G1
	if iJ == 1 {
		i = an
		j = am
		k = K
		l = J
		n = U
		o = C
		p = d
		q = e
		r = g
		s = x
		t = I
		u = 12
		goto a
	}
	ao = dd
	goto cZ
c6:
	ii = m.G2
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ik - 12
	il = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(il)))
	im = *(*int32)(unsafe.Add(a, uint32(bG)))
	in = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	io = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	bH = in
	bI = io
	a4 = im
	goto c7
dd:
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = db
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 4
	iF = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(iF)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = a4
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(bJ)+8)) = bI
	iG = m.G2
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iI + 12
	dd = 0
	goto q
c8:
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it - 4
	iu = m.G2
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	da = iw
	goto c9
da:
	db = 0
	m.StepsLeft = b - 1
	ix = Fn4306(m, a4, bH, bI, db)
	a = m.M
	b = m.StepsLeft
	iy = m.G1
	if iy == 1 {
		goto dd
	}
	dc = ix
	goto db
dc:
	dd = dc
	goto q
c0:
	de = C
	goto c1
c2:
	a5 = an
	goto c3
c4:
	m.StepsLeft = b - 1
	iM = Fn7525(m, a5)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		i = a5
		j = ao
		k = K
		l = J
		n = U
		o = C
		p = d
		q = e
		r = g
		s = x
		t = I
		u = 13
		goto a
	}
	df = iM
	goto c5
aF:
	m.StepsLeft = b - 1
	iP = Fn4774(m, e, aa, 6)
	a = m.M
	b = m.StepsLeft
	iQ = m.G1
	if iQ == 1 {
		i = bK
		j = aa
		k = K
		l = J
		n = U
		o = C
		p = d
		q = e
		r = g
		s = x
		t = I
		u = 14
		goto a
	}
	goto aG
aH:
	m.StepsLeft = b - 1
	iS = Fn4774(m, d, C, aa)
	a = m.M
	b = m.StepsLeft
	iT = m.G1
	if iT == 1 {
		i = bK
		j = aa
		k = K
		l = J
		n = U
		o = C
		p = d
		q = e
		r = g
		s = x
		t = I
		u = 15
		goto a
	}
	goto aI
aJ:
	bL = K + 1
	iV = base.B2i32(J != bL)
	if J != bL {
		bE = iV
		bF = aa
		K = bL
		c7 = C
		goto au
	}
	goto k
aK:
	m.G0 = G + 16
	m.StepsLeft = b
	return 2
}
func Fn6529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, eN, eO, eP, eQ, eR, d, eS, eT, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, i, bw, j, R, aL, cN int32
	var cO, bx, cP, by, cQ, bz, bA, bB, bC, bD, bE, bF, bG, fb, fc, fd int32
	var fe, ff, fg, fh, E, fi, fj, cR, cS, bH, f, S, fk, fl, aM, fm int32
	var aN, fn, cT, aO, fo, bI, F, cU, cV, cW, cX, bJ, cY, cZ, c0, bK int32
	var c1, c2, fp, T, bL, aP, l, fq, c3, c4, c5, aQ, fr, c6, aR, fs int32
	var ft, fu, fv, fw, U, fx, fy, fz, fA, fB, V, G, c7, c8, bM, fC int32
	var fD, fE, fF, fG, fH, fI, aS, fJ, fK, c9, fL, fM, bN, u, fN, aT int32
	var fO, da, fP, fQ, aU, fR, fS, aV, fT, fU, db, fV, bO, fW, fX, fY int32
	var bP, bQ, bR, fZ, dc, f0, f1, f2, bS, bT, bU, bV, bW, f3, f4, f5 int32
	var f6, f7, f8, W, f9, ga, gb, gc, gd, k, ge, dd, de, gf, df, gg int32
	var dg, dh, di, gh, dj, dk, bX, gi, dl, dm, n, y, H, I, J, K int32
	var c, dn, do, dp, dq, dr, L, gj, ds, dt, gk, bY, gl, aW, gm, aX int32
	var gn, du, aY, gp, bZ, N, dv, dw, dx, dy, b0, dz, dA, dB, b1, dC int32
	var dD, gq, X, dE, b2, dF, v, b3, Y, z, Z, gr, gs, aZ, gt, dG int32
	var gu, aa, a0, gv, ab, gw, gx, gy, gz, gA, gB, gC, A, gD, gE, gF int32
	var gG, gH, gI, gJ, gK, dH, gL, gM, dI, b4, gN, b5, dJ, b6, b7, gO int32
	var dK, gP, dL, ac, gQ, gR, gS, gT, gU, dM, gV, gW, gX, gY, gZ, b8 int32
	var dN, g0, h, g1, g2, a1, g3, a2, g4, dO, a3, g5, b9, O, dP, dQ int32
	var dR, dS, ca, dT, dU, dV, cb, dW, dX, g6, ad, w, g7, cc, cd, a4 int32
	var dY, ce, cf, cg, g8, dZ, d0, a5, ae, P, q, d1, ch, g9, ha, d2 int32
	var d3, d4, d5, d6, d7, af, ci, cj, ck, cl, hb, d8, d9, hc, ea, eb int32
	var a6, o, p, r, s, t, hd, a7, he, a8, hf, hg, hh, hi, hj, ag int32
	var hk, hl, hm, hn, ho, ah, cm, ec, ed, a9, hp, hq, hr, hs, ht, hu int32
	var hv, ba, hw, hx, ee, bb, ai, hy, aj, hz, ef, eg, hA, hB, cn, hC int32
	var bc, eh, hD, hE, bd, be, hF, hG, ei, hH, ej, bf, ek, el, hI, em int32
	var co, cp, hJ, hK, bg, hL, hM, hN, en, eo, hO, cq, cr, cs, ct, hP int32
	var hQ, hR, hS, hT, hU, ak, hV, hW, hX, ep, hY, cu, hZ, eq, h0, cv int32
	var h1, cw, h2, h3, h4, h5, h6, bh, h7, h8, h9, ia, al, bi, er, es int32
	var ib, ic, id, ie, ig, ih, ii, cx, ij, ik, et, bj, B, il, eu, im int32
	var in, C, io, ip, iq, ev, ir, ew, is, it, ex, iu, cy, iv, ey, ez int32
	var am, iw, eA, eB, ix, iy, iz, iA, iB, iC, bk, iD, iE, iF, eC, iG int32
	var cz, iH, bl, an, ao, ap, aq, ar, iI, as, eD, cA, iJ, eE, eF, cB int32
	var iK, bm, iL, iM, iN, iO, iP, at, iQ, iR, iS, iT, iU, au, Q, eG int32
	var eH, cC, iV, iW, iX, iY, iZ, i0, i1, bn, i2, i3, eI, i4, i5, cD int32
	var x, i6, bo, i7, eJ, i8, i9, bp, ja, jb, bq, jc, jd, eK, je, cE int32
	var jf, jg, jh, cF, cG, cH, ji, eL, jj, jk, jl, cI, cJ, cK, cL, cM int32
	var jm, jn, jo, jp, jq, jr, av, js, jt, ju, jv, br, bs, bt, bu, bv int32
	var jw, eM, D, jx, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, jy, jz, jA, jB, jC, jD, e, jE, jF, jG int32
	_, _ = f0, jj
	g = 0
	eN = m.G1
	if eN == 2 {
		goto A
	}
	i = l0
	bw = l1
	j = l2
	R = l3
	aL = l4
	cN = g
	cO = g
	bx = g
	cP = g
	by = g
	cQ = g
	bz = g
	bA = g
	bB = g
	bC = g
	bD = g
	bE = g
	bF = g
	bG = g
B:
	fb = m.G1
	if fb == 2 {
		goto C
	}
	E = g
D:
	fi = m.G1
	if fi == 0 {
		goto E
	}
	bH = cN
	f = cO
	S = cQ
F:
	fk = m.G1
	if fk == 0 {
		goto G
	}
	aP = bH
	l = cP
H:
	fq = m.G1
	if fq == 0 {
		goto I
	}
	aQ = i
J:
	fr = m.G1
	c6 = 0
	if base.B2i32(fr == c6)|base.B2i32(E == c6) != 0 {
		goto K
	}
L:
	gd = m.G1
	if gd == 0 {
		D = S
		goto a
	}
	k = aQ
M:
	ge = m.G1
	if ge == 0 {
		goto N
	}
	dm = aP
	n = bz
	y = bC
	H = bD
	I = bE
	J = bF
	K = bG
O:
	c = bw
	dn = R
	do = dm
	dp = bx
	dq = by
	dr = bA
	L = bB
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = m.G1
	if gj == 0 {
		goto Q
	}
	v = dn
	b3 = do
	Y = dp
	z = dq
	Z = dr
R:
	gr = m.G1
	if gr == 0 {
		goto S
	}
	aZ = b3
T:
	gt = m.G1
	if gt == 0 {
		goto U
	}
	aa = aZ
	a0 = Y
V:
	gv = m.G1
	if base.B2i32(gv == 0)|base.B2i32(E == 1) != 0 {
		goto W
	}
	h = L
X:
	g1 = m.G1
	if g1 == 0 {
		goto Y
	}
	ce = aa
	cf = a0
	cg = h
q:
	g8 = m.G1
	if g8 == 0 {
		goto Z
	}
	dZ = ce
	d0 = cf
aa:
	a5 = c
	ae = dZ
	P = d0
	q = z
	d1 = Z
	ch = cg
ab:
	g9 = m.G1
	if g9 == 0 {
		goto ac
	}
	d4 = ae
	d5 = P
	d6 = d1
ad:
	d7 = a5
	af = d4
	ci = d5
	cj = q
	ck = d6
	cl = ch
ae:
	hb = m.G1
	if hb == 0 {
		goto af
	}
	ea = d7
	eb = af
ag:
	a6 = ea
	o = eb
	p = ci
	r = cj
	s = ck
	t = cl
r:
	hd = m.G1
	if hd == 0 {
		goto ah
	}
	a7 = a6
ai:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(E == 2) != 0 {
		goto aj
	}
	cu = a7
ak:
	hZ = m.G1
	if hZ == 0 {
		goto al
	}
	cv = cu
am:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(E == 3) != 0 {
		goto an
	}
	cz = cv
ao:
	iH = m.G1
	if iH == 0 {
		goto ap
	}
	bl = cz
	an = o
	ao = p
	ap = r
	aq = s
	ar = t
k:
	iI = m.G1
	if iI == 0 {
		goto aq
	}
	eF = bl
	cB = an
ar:
	iK = m.G1
	if base.B2i32(iK == 0)|base.B2i32(E == 4) != 0 {
		goto as
	}
at:
	br = cB
	bs = ao
	bt = ap
	bu = aq
	bv = ar
l:
	jw = m.G1
	if jw == 0 {
		goto au
	}
av:
	D = S
a:
	jx = m.G1
	if jx == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 76
	eR = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(d)))
	eT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	eV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	eW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	eX = *(*int32)(unsafe.Add(a, uint32(d)+24))
	eY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	eZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	e0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	e1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	e2 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	e3 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	e4 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	e5 = *(*int32)(unsafe.Add(a, uint32(d)+56))
	e6 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	e8 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	fa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = eS
	bw = fa
	j = eT
	R = eU
	aL = eV
	cN = eW
	cO = eX
	bx = eY
	cP = eZ
	by = e0
	cQ = e1
	bz = e2
	bA = e3
	bB = e4
	bC = e5
	bD = e6
	bE = e7
	bF = e8
	bG = e9
	goto B
b:
	jy = m.G2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = aK
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC + 4
	jD = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(jD)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aC
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = aD
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = aE
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = aF
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = aH
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aI
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = aJ
	jE = m.G2
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jG + 76
	m.StepsLeft = b
	return 0
C:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	E = fh
	goto D
E:
	fj = m.G0
	cR = fj - 192
	m.G0 = cR
	cS = 0
	bH = base.B2i32(i == cS)
	f = cR
	S = cS
	goto F
G:
	if bH != 0 {
		D = S
		goto a
	}
	if i&3 == 0 {
		F = i
		goto c
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if fl == 0 {
		goto ax
	}
	aM = i + 1
	if aM&3 == 0 {
		F = aM
		goto c
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if fm == 0 {
		T = aM
		goto d
	}
	aN = i + 2
	if aN&3 == 0 {
		F = aN
		goto c
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if fn == 0 {
		T = aN
		goto d
	}
	cT = 3
	aO = i + cT
	if aO&cT == 0 {
		F = aO
		goto c
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if fo == 0 {
		T = aO
		goto d
	}
	bI = i + 4
	if bI&3 != 0 {
		T = bI
		goto d
	}
	F = bI
c:
	cU = F - 5
	cV = F - 4
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = 4
	cX = cU + cW
	bJ = cV + cW
	cY = *(*int32)(unsafe.Add(a, uint32(bJ)))
	cZ = -2139062144
	if (16843008-cY|cY)&cZ == cZ {
		cU = cX
		cV = bJ
		goto ay
	}
	c0 = cX
	bK = bJ
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = 1
	c2 = c0 + c1
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if fp != 0 {
		c0 = c2
		bK = bK + c1
		goto az
	}
	T = c2
d:
	bL = T - i
aA:
	aP = base.B2i32(uint32(bL) < uint32(R))
	l = bL
	goto H
ax:
	bL = 0
	goto aA
I:
	if aP != 0 {
		k = i
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = i
	if 100 < uint32(l) {
		goto aB
	}
	c3 = 17012825
aC:
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = c3
	c4 = 100
	if uint32(c4) <= uint32(l) {
		goto aD
	}
	c5 = l
aE:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = c5
	aQ = f + 32
	goto J
aB:
	c3 = 16956693
	goto aC
aD:
	c5 = c4
	goto aE
K:
	aR = 0
	fs = m.G1
	if fs == 2 {
		goto aF
	}
	V = 16999057
	G = aQ
	c7 = aR
	c8 = aR
	bM = aR
aG:
	fC = m.G1
	if fC == 2 {
		goto aH
	}
	aS = aR
aI:
	fJ = m.G1
	if fJ == 0 {
		goto aJ
	}
	bN = c7
	u = c8
aK:
	fN = m.G1
	if fN == 0 {
		goto aL
	}
	aT = bN
aM:
	fO = m.G1
	da = 0
	if base.B2i32(fO == da)|base.B2i32(aS == da) != 0 {
		goto aN
	}
	aU = aT
aO:
	fR = m.G1
	if fR == 0 {
		goto aP
	}
	aV = bM
aQ:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(aS == 1) != 0 {
		goto aR
	}
	bO = G
aS:
	fW = m.G1
	if fW == 0 {
		goto aT
	}
	bP = V
	bQ = bO
	bR = aU
aU:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(aS == 2) != 0 {
		goto aV
	}
s:
	f2 = m.G1
	if f2 == 0 {
		goto aW
	}
t:
	gc = m.G1
	if gc == 1 {
		aw = aQ
		ax = bw
		ay = R
		az = aP
		aA = bx
		aB = by
		aC = bz
		aD = bA
		aE = bB
		aF = bC
		aG = bD
		aH = bE
		aI = bF
		aJ = bG
		aK = 0
		goto b
	}
	goto L
aF:
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv - 20
	fw = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = *(*int32)(unsafe.Add(a, uint32(U)))
	fy = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(U)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(U)+16))
	fB = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = fx
	G = fB
	c7 = fy
	c8 = fz
	bM = fA
	goto aG
m:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = bW
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(W))) = bS
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bU
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(W)+16)) = bV
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 20
	goto t
aH:
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF - 4
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	aS = fI
	goto aI
aJ:
	fK = m.G0
	c9 = fK - 16
	m.G0 = c9
	m.StepsLeft = b - 1
	fL = Fn8727(m)
	a = m.M
	b = m.StepsLeft
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	bN = base.B2i32(fM&-3 == 0)
	u = c9
	goto aK
aL:
	if bN != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = G
	aT = u + 8
	goto aM
aN:
	m.StepsLeft = b - 1
	fP = Fn8829(m, aT)
	a = m.M
	b = m.StepsLeft
	fQ = m.G1
	if fQ == 1 {
		bS = V
		bT = G
		bU = aT
		bV = bM
		bW = 0
		goto m
	}
	aU = fP
	goto aO
aP:
	fS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aV = fS
	goto aQ
aR:
	m.StepsLeft = b - 1
	fU = Fn3999(m, 0, aU, aV, V, G)
	a = m.M
	b = m.StepsLeft
	db = 1
	fV = m.G1
	if fV == db {
		bS = V
		bT = G
		bU = aU
		bV = aV
		bW = db
		goto m
	}
	bO = fU
	goto aS
aT:
	fX = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bO
	fY = *(*int32)(unsafe.Add(a, _consts[29]))
	bP = fX
	bQ = fY
	bR = u + 12
	goto aU
aV:
	dc = 1
	m.StepsLeft = b - 1
	f0 = Fn8711(m, bP, bQ, dc, bR)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == dc {
		bS = bP
		bT = bQ
		bU = bR
		bV = aV
		bW = 2
		goto m
	}
	goto s
aW:
	m.G0 = u + 16
	goto t
N:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if dd == 46 {
		goto aX
	}
	dg = dd
aY:
	if dg&255 == 47 {
		goto aZ
	}
	if aL == 0 {
		goto u
	}
	dh = 47
	m.StepsLeft = b - 1
	di = Fn9833(m, k, dh)
	a = m.M
	b = m.StepsLeft
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if gh == dh {
		goto a0
	}
	dj = 0
a1:
	if dj == 0 {
		goto u
	}
	D = k
	goto a
aX:
	de = 1
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(k+de))))
	if gf == 46 {
		goto a2
	}
	df = de
a3:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(df+k))))
	dg = gg
	goto aY
a2:
	df = 2
	goto a3
aZ:
	D = k
	goto a
u:
	if 100 < uint32(l) {
		goto a4
	}
	dk = 17012825
a5:
	bX = 100
	gi = base.B2i32(uint32(l) < uint32(bX))
	if uint32(l) < uint32(bX) {
		goto a6
	}
	dl = bX
a7:
	dm = gi
	n = R - 2
	y = l + 1
	H = dk
	I = dl
	J = f + 20
	K = f + 16
	goto O
a0:
	dj = di
	goto a1
a4:
	dk = 16956693
	goto a5
a6:
	dl = l
	goto a7
Q:
	ds = 58
	m.StepsLeft = b - 1
	dt = Fn9833(m, c, ds)
	a = m.M
	b = m.StepsLeft
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if gk == ds {
		goto a8
	}
	bY = 0
a9:
	if bY == 0 {
		goto ba
	}
	b2 = bY
bb:
	dF = b2 - c
	v = b2
	b3 = j
	Y = n
	z = dF
	Z = base.B2i32(dF == 0)
	goto R
a8:
	bY = dt
	goto a9
ba:
	if c&3 == 0 {
		N = c
		goto e
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if gl == 0 {
		goto bc
	}
	aW = c + 1
	if aW&3 == 0 {
		N = aW
		goto e
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if gm == 0 {
		X = aW
		goto f
	}
	aX = c + 2
	if aX&3 == 0 {
		N = aX
		goto e
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	if gn == 0 {
		X = aX
		goto f
	}
	du = 3
	aY = c + du
	if aY&du == 0 {
		N = aY
		goto e
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if gp == 0 {
		X = aY
		goto f
	}
	bZ = c + 4
	if bZ&3 != 0 {
		X = bZ
		goto f
	}
	N = bZ
e:
	dv = N - 5
	dw = N - 4
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = 4
	dy = dv + dx
	b0 = dw + dx
	dz = *(*int32)(unsafe.Add(a, uint32(b0)))
	dA = -2139062144
	if (16843008-dz|dz)&dA == dA {
		dv = dy
		dw = b0
		goto bd
	}
	dB = dy
	b1 = b0
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = 1
	dD = dB + dC
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if gq != 0 {
		dB = dD
		b1 = b1 + dC
		goto be
	}
	X = dD
f:
	dE = X - c
bf:
	b2 = dE + c
	goto bb
bc:
	dE = 0
	goto bf
S:
	if Z != 0 {
		a6 = c
		o = b3
		p = Y
		r = z
		s = Z
		t = L
		goto r
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aZ = base.B2i32(gs != 126)
	goto T
U:
	if aZ != 0 {
		ce = aZ
		cf = Y
		cg = L
		goto q
	}
	if z != 1 {
		goto bg
	}
bh:
	aa = j
	a0 = n
	goto V
bg:
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	gu = base.B2i32(dG != 47)
	if dG != 47 {
		ce = gu
		cf = Y
		cg = L
		goto q
	}
	goto bh
W:
	ab = 0
	gw = m.G1
	if gw == 2 {
		goto bi
	}
	A = 16929141
bj:
	gD = m.G1
	gE = m.G1
	if gE == 2 {
		goto bk
	}
	dH = ab
bl:
	if base.B2i32(gD == 0)|base.B2i32(dH == 0) != 0 {
		goto bm
	}
bn:
	gM = m.G1
	if gM == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	dN = 1
	g0 = m.G1
	if g0 == dN {
		aw = k
		ax = c
		ay = v
		az = aa
		aA = a0
		aB = z
		aC = n
		aD = Z
		aE = L
		aF = y
		aG = H
		aH = I
		aI = J
		aJ = K
		aK = dN
		goto b
	}
	h = b8
	goto X
bi:
	gx = m.G2
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gz - 4
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	A = gC
	goto bj
bp:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = 0
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	dM = 4
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + dM
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = A
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + dM
	b8 = 0
	goto n
bk:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 4
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	dH = gK
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn9729(m)
	a = m.M
	b = m.StepsLeft
	gL = m.G1
	if gL == 1 {
		goto bp
	}
	goto bn
bo:
	m.StepsLeft = b - 1
	dI = Fn9833(m, A, 61)
	a = m.M
	b = m.StepsLeft
	if A == dI {
		goto bq
	}
	b4 = dI - A
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(b4+A))))
	if gN != 0 {
		ac = ab
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, _consts[40]))
	if b5 == 0 {
		ac = ab
		goto g
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if dJ == 0 {
		ac = ab
		goto g
	}
	b6 = dJ
	b7 = b5 + 4
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gO = Fn9841(m, A, b6, b4)
	a = m.M
	b = m.StepsLeft
	if gO == 0 {
		goto bs
	}
bt:
	dL = *(*int32)(unsafe.Add(a, uint32(b7)))
	if dL != 0 {
		b6 = dL
		b7 = b7 + 4
		goto br
	}
	ac = ab
g:
	b8 = ac
	goto n
bq:
	b8 = 0
	goto n
bu:
	ac = dK + 1
	goto g
bs:
	dK = b6 + b4
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	if gP == 61 {
		goto bu
	}
	goto bt
Y:
	if h != 0 {
		goto bv
	}
	cc = aa
	cd = a0
bw:
	a4 = z - 1
	dY = base.B2i32(a4 == 0)
	if a4 == 0 {
		d7 = c
		af = cc
		ci = cd
		cj = a4
		ck = dY
		cl = h
		goto ae
	}
	a5 = c + 1
	ae = cc
	P = cd
	q = a4
	d1 = dY
	ch = h
	goto ab
bv:
	if h&3 == 0 {
		O = h
		goto h
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if g2 == 0 {
		goto bx
	}
	a1 = h + 1
	if a1&3 == 0 {
		O = a1
		goto h
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if g3 == 0 {
		ad = a1
		goto i
	}
	a2 = h + 2
	if a2&3 == 0 {
		O = a2
		goto h
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if g4 == 0 {
		ad = a2
		goto i
	}
	dO = 3
	a3 = h + dO
	if a3&dO == 0 {
		O = a3
		goto h
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if g5 == 0 {
		ad = a3
		goto i
	}
	b9 = h + 4
	if b9&3 != 0 {
		ad = b9
		goto i
	}
	O = b9
h:
	dP = O - 5
	dQ = O - 4
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = 4
	dS = dP + dR
	ca = dQ + dR
	dT = *(*int32)(unsafe.Add(a, uint32(ca)))
	dU = -2139062144
	if (16843008-dT|dT)&dU == dU {
		dP = dS
		dQ = ca
		goto by
	}
	dV = dS
	cb = ca
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = 1
	dX = dV + dW
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	if g6 != 0 {
		dV = dX
		cb = cb + dW
		goto bz
	}
	ad = dX
i:
	w = ad - h
bA:
	g7 = base.B2i32(uint32(n) < uint32(w))
	if uint32(n) < uint32(w) {
		bl = c
		an = aa
		ao = w
		ap = z
		aq = g7
		ar = h
		goto k
	}
	if w != 0 {
		goto bB
	}
bC:
	cc = j + w
	cd = n - w
	goto bw
bx:
	w = 0
	goto bA
bB:
	base.MemoryCopy(m, j, h, w)
	goto bC
Z:
	dZ = j
	d0 = n
	goto aa
ac:
	ha = base.B2i32(uint32(P) < uint32(q))
	if uint32(P) < uint32(q) {
		bl = a5
		an = ae
		ao = P
		ap = q
		aq = ha
		ar = ch
		goto k
	}
	d2 = 0
	d3 = base.B2i32(q == d2)
	if d3 == d2 {
		goto bD
	}
bE:
	d4 = ae + q
	d5 = P - q
	d6 = d3
	goto ad
bD:
	base.MemoryCopy(m, ae, a5, q)
	goto bE
af:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(v-1))))
	d9 = base.B2i32(d8 == 47)
	if d8 == 47 {
		a6 = d9
		o = af
		p = ci
		r = cj
		s = ck
		t = cl
		goto r
	}
	hc = 47
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(hc)
	ea = d9
	eb = af + 1
	goto ag
ah:
	if uint32(p) < uint32(l) {
		bl = a6
		an = o
		ao = p
		ap = r
		aq = s
		ar = t
		goto k
	}
	if y != 0 {
		goto bF
	}
bG:
	a7 = f + 48
	goto ai
bF:
	base.MemoryCopy(m, o, k, y)
	goto bG
aj:
	a8 = 0
	hf = m.G1
	if hf == 2 {
		goto bH
	}
	ah = j
	cm = a7
	ec = a8
	ed = a8
	a9 = a8
bI:
	hp = m.G1
	if hp == 2 {
		goto bJ
	}
	ba = a8
bK:
	hw = m.G1
	if hw == 0 {
		goto bL
	}
	bb = ec
	ai = ed
bM:
	hy = m.G1
	if hy == 0 {
		goto bN
	}
	aj = bb
bO:
	hz = m.G1
	ef = 0
	if base.B2i32(hz == ef)|base.B2i32(ba == ef) != 0 {
		goto bP
	}
	cn = ah
bQ:
	hC = m.G1
	if hC == 0 {
		bf = cn
		ek = aj
		el = a9
		goto bR
	}
	bc = cn
	eh = aj
bS:
	hD = m.G1
	if hD == 0 {
		goto bT
	}
	bd = eh
	be = a9
bU:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(ba == 1) != 0 {
		goto bV
	}
	ej = bc
bW:
	bf = ej
	ek = bd
	el = be
bR:
	hI = m.G1
	if hI == 0 {
		goto bX
	}
	co = ek
	cp = el
bY:
	hJ = m.G1
	if hJ == 0 {
		goto bZ
	}
	bg = co
b0:
	hL = m.G1
	if base.B2i32(hL == 0)|base.B2i32(ba == 2) != 0 {
		goto b1
	}
	en = bg
b2:
	eo = en
b3:
	hO = m.G1
	if hO == 0 {
		goto b4
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	hY = m.G1
	if hY == 1 {
		aw = k
		ax = a7
		ay = v
		az = o
		aA = p
		aB = r
		aC = n
		aD = s
		aE = t
		aF = y
		aG = H
		aH = I
		aI = J
		aJ = K
		aK = 2
		goto b
	}
	cu = ep
	goto ak
bH:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 20
	hj = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = *(*int32)(unsafe.Add(a, uint32(ag)))
	hl = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	hn = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	ho = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ah = hk
	cm = ho
	ec = hl
	ed = hm
	a9 = hn
	goto bI
o:
	hP = m.G2
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = ct
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 4
	hU = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(hU)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = cq
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = cm
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = cr
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = cs
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 20
	ep = 0
	goto v
bJ:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 4
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	ba = hv
	goto bK
bL:
	hx = m.G0
	ee = hx - 16
	m.G0 = ee
	bb = 0
	ai = ee
	goto bM
bN:
	if bb != 0 {
		bc = ah
		eh = bb
		goto bS
	}
	aj = ai + 12
	goto bO
bP:
	eg = 1
	m.StepsLeft = b - 1
	hA = Fn9728(m, ah, aj, 18889364, 18889368, eg)
	a = m.M
	b = m.StepsLeft
	hB = m.G1
	if hB == eg {
		cq = ah
		cr = aj
		cs = a9
		ct = 0
		goto o
	}
	cn = hA
	goto bQ
bT:
	hE = *(*int32)(unsafe.Add(a, _consts[53]))
	bd = ai + 12
	be = hE
	goto bU
bV:
	m.StepsLeft = b - 1
	hG = Fn9747(m, bc, bd, 18889364, be)
	a = m.M
	b = m.StepsLeft
	ei = 1
	hH = m.G1
	if hH == ei {
		cq = bc
		cr = bd
		cs = be
		ct = ei
		goto o
	}
	ej = hG
	goto bW
bX:
	em = -1
	co = em
	cp = base.B2i32(bf != em)
	goto bY
bZ:
	if cp != 0 {
		hK = *(*int32)(unsafe.Add(a, _consts[54]))
		bg = hK
		goto b0
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 44
	eo = co
	goto b3
b1:
	m.StepsLeft = b - 1
	hM = Fn9720(m, bf, bg, cm, 0)
	a = m.M
	b = m.StepsLeft
	hN = m.G1
	if hN == 1 {
		cq = bf
		cr = bg
		cs = cp
		ct = 2
		goto o
	}
	en = hM
	goto b2
b4:
	m.G0 = ai + 16
	ep = eo
	goto v
al:
	if cu != 0 {
		br = o
		bs = p
		bt = r
		bu = s
		bv = t
		goto l
	}
	eq = *(*int32)(unsafe.Add(a, uint32(f)+72))
	h0 = base.B2i32(eq&61440 != 32768)
	if eq&61440 != 32768 {
		br = o
		bs = p
		bt = r
		bu = s
		bv = t
		goto l
	}
	if aL != 0 {
		cv = h0
		goto am
	}
	D = j
	goto a
an:
	cw = 0
	h2 = m.G1
	if h2 == 2 {
		goto b5
	}
	al = j
	bi = 1
	er = cw
	es = cw
b6:
	ib = m.G1
	if ib == 2 {
		goto b7
	}
	cx = cw
b8:
	ij = m.G1
	if ij == 0 {
		goto b9
	}
	bj = er
	B = es
ca:
	il = m.G1
	eu = 0
	if base.B2i32(il == eu)|base.B2i32(cx == eu) != 0 {
		goto cb
	}
	C = bi
cc:
	io = m.G1
	if io == 0 {
		am = C
		goto j
	}
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(cx == 1) != 0 {
		goto cd
	}
	ew = al
ce:
	is = m.G1
	if is == 0 {
		goto cf
	}
	ez = C
cg:
	am = ez
j:
	iw = m.G1
	if iw == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	iG = m.G1
	if iG == 1 {
		aw = k
		ax = cv
		ay = v
		az = o
		aA = p
		aB = r
		aC = n
		aD = s
		aE = t
		aF = y
		aG = H
		aH = I
		aI = J
		aJ = K
		aK = 3
		goto b
	}
	cz = eC
	goto ao
b5:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 16
	h6 = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(bh)))
	h8 = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	al = h7
	bi = h8
	er = ia
	es = h9
	goto b6
x:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = eB
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = al
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = eA
	*(*int32)(unsafe.Add(a, uint32(bk)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = bj
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 16
	eC = 0
	goto w
b7:
	ic = m.G2
	id = m.G2
	ie = *(*int32)(unsafe.Add(a, uint32(id)))
	*(*int32)(unsafe.Add(a, uint32(ic))) = ie - 4
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	cx = ii
	goto b8
b9:
	ik = m.G0
	et = ik - 144
	m.G0 = et
	bj = 0
	B = et
	goto ca
cb:
	m.StepsLeft = b - 1
	im = Fn9735(m, al, bi)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		eA = bi
		eB = 0
		goto x
	}
	C = im
	goto cc
cd:
	m.StepsLeft = b - 1
	iq = Fn9737(m, al, B)
	a = m.M
	b = m.StepsLeft
	ev = 1
	ir = m.G1
	if ir == ev {
		eA = C
		eB = ev
		goto x
	}
	ew = iq
	goto ce
cf:
	if ew < 0 {
		goto ci
	}
	if bj == 0 {
		goto cj
	}
	iu = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if bj == iu {
		goto ck
	}
	cy = C
cl:
	iv = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if cy&iv != cy {
		goto cm
	}
	ey = 0
cn:
	ez = ey
	goto cg
ci:
	am = -1
	goto j
cj:
	if C&1 == 0 {
		goto co
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(B)+24)))
	if it&73 != 0 {
		goto cp
	}
	ex = -1
cq:
	am = ex
	goto j
co:
	am = 0
	goto j
cp:
	ex = 0
	goto cq
ck:
	cy = C << 6
	goto cl
cm:
	ey = -1
	goto cn
ch:
	m.G0 = B + 144
	eC = am
	goto w
ap:
	if cz != 0 {
		br = o
		bs = p
		bt = r
		bu = s
		bv = t
		goto l
	}
	D = j
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(J))) = H
	*(*int32)(unsafe.Add(a, uint32(K))) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	as = an - j
	if 100 < as {
		goto cr
	}
	eD = 17012825
cs:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = eD
	cA = 100
	iJ = base.B2i32(as < cA)
	if as < cA {
		goto ct
	}
	eE = cA
cu:
	*(*int32)(unsafe.Add(a, uint32(f))) = eE
	eF = as
	cB = iJ
	goto ar
cr:
	eD = 16956693
	goto cs
ct:
	eE = as
	goto cu
as:
	bm = 0
	iL = m.G1
	if iL == 2 {
		goto cv
	}
	au = 18073696
	Q = f
	eG = bm
	eH = bm
	cC = bm
cw:
	iV = m.G1
	if iV == 2 {
		goto cx
	}
	bn = bm
cy:
	i2 = m.G1
	if i2 == 0 {
		goto cz
	}
	cD = eG
	x = eH
cA:
	i6 = m.G1
	if i6 == 0 {
		goto cB
	}
	bo = cD
cC:
	i7 = m.G1
	eJ = 0
	if base.B2i32(i7 == eJ)|base.B2i32(bn == eJ) != 0 {
		goto cD
	}
	bp = bo
cE:
	ja = m.G1
	if ja == 0 {
		goto cF
	}
	bq = cC
cG:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(bn == 1) != 0 {
		goto cH
	}
	cE = Q
cI:
	jf = m.G1
	if jf == 0 {
		goto cJ
	}
	cF = au
	cG = cE
	cH = bp
cK:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(bn == 2) != 0 {
		goto cL
	}
y:
	jl = m.G1
	if jl == 0 {
		goto cM
	}
z:
	jv = m.G1
	if jv == 1 {
		aw = k
		ax = eF
		ay = v
		az = cB
		aA = ao
		aB = ap
		aC = n
		aD = aq
		aE = ar
		aF = y
		aG = H
		aH = I
		aI = J
		aJ = K
		aK = 4
		goto b
	}
	goto at
cv:
	iM = m.G2
	iN = m.G2
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	*(*int32)(unsafe.Add(a, uint32(iM))) = iO - 20
	iP = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(iP)))
	iQ = *(*int32)(unsafe.Add(a, uint32(at)))
	iR = *(*int32)(unsafe.Add(a, uint32(at)+8))
	iS = *(*int32)(unsafe.Add(a, uint32(at)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(at)+16))
	iU = *(*int32)(unsafe.Add(a, uint32(at)+4))
	au = iQ
	Q = iU
	eG = iR
	eH = iS
	cC = iT
	goto cw
p:
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = cM
	jo = m.G2
	jp = m.G2
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jq + 4
	jr = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(jr)))
	*(*int32)(unsafe.Add(a, uint32(av))) = cI
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = cJ
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = cL
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju + 20
	goto z
cx:
	iW = m.G2
	iX = m.G2
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iY - 4
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	bn = i1
	goto cy
cz:
	i3 = m.G0
	eI = i3 - 16
	m.G0 = eI
	m.StepsLeft = b - 1
	i4 = Fn8727(m)
	a = m.M
	b = m.StepsLeft
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	cD = base.B2i32(i5&-3 == 0)
	x = eI
	goto cA
cB:
	if cD != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Q
	bo = x + 8
	goto cC
cD:
	m.StepsLeft = b - 1
	i8 = Fn8829(m, bo)
	a = m.M
	b = m.StepsLeft
	i9 = m.G1
	if i9 == 1 {
		cI = au
		cJ = Q
		cK = bo
		cL = cC
		cM = 0
		goto p
	}
	bp = i8
	goto cE
cF:
	jb = *(*int32)(unsafe.Add(a, uint32(x)+8))
	bq = jb
	goto cG
cH:
	m.StepsLeft = b - 1
	jd = Fn3999(m, 0, bp, bq, au, Q)
	a = m.M
	b = m.StepsLeft
	eK = 1
	je = m.G1
	if je == eK {
		cI = au
		cJ = Q
		cK = bp
		cL = bq
		cM = eK
		goto p
	}
	cE = jd
	goto cI
cJ:
	jg = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = cE
	jh = *(*int32)(unsafe.Add(a, _consts[29]))
	cF = jg
	cG = jh
	cH = x + 12
	goto cK
cL:
	eL = 1
	m.StepsLeft = b - 1
	jj = Fn8711(m, cF, cG, eL, cH)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == eL {
		cI = cF
		cJ = cG
		cK = cH
		cL = bq
		cM = 2
		goto p
	}
	goto y
cM:
	m.G0 = x + 16
	goto z
au:
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if eM != 0 {
		c = v + 1
		dn = eM
		do = br
		dp = bs
		dq = bt
		dr = bu
		L = bv
		goto P
	}
	goto av
aw:
	m.G0 = f + 192
	m.StepsLeft = b
	return D
}
func Fn6569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c7, c8, c9, da, db, z, dc, dd, de, df, dg, dh, di, P, v int32
	var bE, aK, bF, bG, A, dj, dk, dl, dm, dn, do, dp, c, dq, dr, aL int32
	var bH, bI, ds, B, p, q, dt, bJ, ad, du, dv, dw, dx, dy, Q, dz int32
	var dA, dB, dC, dD, aM, aN, ae, bK, bL, dE, dF, dG, dH, dI, dJ, dK int32
	var bM, dL, dM, aO, bN, dN, dO, dP, aP, aQ, dQ, bO, dR, dS, bP, dT int32
	var dU, dV, dW, dX, dY, dZ, R, d0, d1, d2, bQ, d3, e, d4, aR, d5 int32
	var d6, af, d7, bR, bS, d8, bT, bU, aS, S, ag, ah, d9, ai, aT, aU int32
	var ea, eb, ec, bV, ed, ee, aV, bW, bX, bY, bZ, r, o, aW, E, n int32
	var ef, aj, eg, eh, ei, ej, ek, aX, el, em, en, T, aY, b0, eo, ep int32
	var eq, er, es, et, eu, b1, ev, ew, F, aZ, a0, ex, b2, ey, ez, b3 int32
	var eA, eB, eC, eD, eE, eF, eG, a1, eH, eI, eJ, b4, eK, G, eL, eM int32
	var C, b5, eN, eO, eP, w, eQ, ak, eR, eS, eT, eU, eV, al, eW, eX int32
	var eY, eZ, x, H, U, b6, e0, e1, e2, e3, e4, e5, e6, a2, e7, I int32
	var e8, e9, b7, b8, b9, am, an, fa, a3, ca, fb, cb, fc, fd, fe, cc int32
	var ff, cd, ao, ap, fg, fh, a4, fi, ce, fj, fk, cf, cg, ch, ci, fl int32
	var fm, fn, fo, fp, fq, aq, fr, fs, ft, cj, fu, d, fv, fw, fx, a5 int32
	var fy, fz, fA, fB, ar, J, fC, ck, fD, fE, as, a6, at, fF, fG, fH int32
	var fI, fJ, fK, cl, fL, fM, au, a7, fN, fO, fP, fQ, fR, fS, fT, a8 int32
	var fU, cm, fV, fW, a9, fX, cn, fY, fZ, co, cp, f0, f1, f2, f3, f4 int32
	var f5, cq, f6, f7, f8, f9, ga, ba, av, K, gb, gc, s, gd, cr, ge int32
	var gf, gg, gh, gi, cs, gj, gk, V, ct, gl, gm, gn, gp, gq, gr, gs int32
	var cu, gt, gu, bb, gv, cv, gw, gx, cw, gy, gz, gA, gB, gC, gD, gE int32
	var cx, gF, gG, gH, cy, gI, L, gJ, gK, y, gL, gM, gN, t, gO, cz int32
	var gP, gQ, gR, gS, gT, bc, gU, gV, gW, bd, aw, cA, gX, gY, gZ, g0 int32
	var g1, g2, g3, cB, g4, g5, be, g6, cC, g7, g8, g9, ha, hb, hc, hd int32
	var he, bf, hf, hg, hh, hi, hj, bg, hk, hl, hm, hn, ho, bh, hp, hq int32
	var hr, bi, u, cD, hs, ht, hu, hv, hw, hx, hy, bj, hz, hA, bk, cE int32
	var ax, hB, hC, hD, cF, hE, hF, bl, hG, ay, hH, hI, cG, hJ, cH, hK int32
	var cI, cJ, hL, hM, hN, hO, hP, hQ, bm, hR, hS, hT, cK, hU, cL, hV int32
	var hW, az, hX, cM, hY, hZ, h0, h1, h2, bn, h3, h4, h5, bo, bp, cN int32
	var h6, h7, h8, h9, ia, ib, ic, bq, id, ie, W, ig, aA, aB, ih, cO int32
	var ii, ij, cP, ik, aC, il, br, im, in, cQ, io, cR, cS, ip, iq, ir int32
	var is, it, iu, bs, iv, iw, ix, cT, iy, aD, iz, iA, iB, iC, iD, iE int32
	var iF, iG, bt, iH, iI, iJ, iK, iL, iM, iN, iO, cU, iP, iQ, iR, iS int32
	var iT, iU, iV, cV, iW, iX, iY, iZ, i0, i1, i2, bu, aE, bv, bw, bx int32
	var i3, i4, X, aF, aG, aH, aI, i5, Y, Z, aa, N, ab, ac, i6, i7 int32
	var i8, cW, by, cX, cY, cZ, c0, i9, ja, jb, bz, bA, jc, jd, je, jf int32
	var jg, jh, c1, ji, jj, aJ, bB, jk, jl, jm, jn, jo, jp, jq, bC, jr int32
	var c2, js, jt, bD, ju, c3, jv, jw, c4, c5, jx, jy, jz, jA, jB, jC int32
	var c6, jD, jE, jF, jG, jH, f, g, h, i, j, k, l, jI, jJ, jK int32
	var jL, jM, jN, D, jO, jP, jQ int32
	_ = g7
	O = 0
	c7 = m.G1
	if c7 == 2 {
		goto r
	}
	P = l0
	v = l1
	bE = l2
	aK = O
	bF = O
	bG = O
	A = O
s:
	dj = m.G1
	if dj == 2 {
		goto t
	}
	c = O
u:
	dq = m.G1
	if dq == 0 {
		goto v
	}
	B = bE
	p = bF
	q = bG
w:
	dt = m.G1
	bJ = 0
	if base.B2i32(dt == bJ)|base.B2i32(c == bJ) != 0 {
		goto x
	}
	e = aK
y:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(c == 1) != 0 {
		goto z
	}
A:
	d6 = m.G1
	if d6 == 0 {
		goto B
	}
	af = P
C:
	d7 = m.G1
	if d7 == 0 {
		goto D
	}
	aS = af
	S = v
	ag = B
	ah = A
E:
	d9 = m.G1
	if d9 == 0 {
		goto F
	}
	aU = aS
G:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(c == 2) != 0 {
		goto H
	}
I:
	ec = m.G1
	if ec == 0 {
		goto J
	}
	bV = aU
K:
	ed = m.G1
	if ed == 0 {
		goto L
	}
	r = bV
	o = S
	aW = ag
	E = q
	n = ah
M:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(c == 3) != 0 {
		goto N
	}
	G = e
O:
	eL = m.G1
	eM = m.G1
	if eM != 0 {
		goto P
	}
	C = base.B2i32(G <= 0)
Q:
	if C != 0 {
		goto R
	}
	b5 = 1
S:
	if b5 != 0 {
		goto T
	}
	bu = r
	aE = o
	bv = C
	bw = G
	bx = E
U:
	i3 = m.G1
	if i3 == 0 {
		goto V
	}
W:
	X = bu
	aF = aE
	aG = bv
	aH = bw
	aI = bx
b:
	i5 = m.G1
	if i5 == 0 {
		goto X
	}
	Y = X
	Z = aF
	aa = aG
	N = aH
	ab = aI
	ac = n
c:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(c == 14) != 0 {
		goto Y
	}
Z:
	i8 = m.G1
	if i8 == 0 {
		goto aa
	}
	cW = Y
	by = Z
	cX = aa
	cY = N
	cZ = ab
	c0 = ac
ab:
	i9 = m.G1
	if i9 == 0 {
		goto ac
	}
	bz = cW
	bA = cY
ad:
	jc = m.G1
	if base.B2i32(jc == 0)|base.B2i32(c == 15) != 0 {
		goto ae
	}
af:
	jH = m.G1
	if jH == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 28
	db = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(z)))
	dd = *(*int32)(unsafe.Add(a, uint32(z)+8))
	de = *(*int32)(unsafe.Add(a, uint32(z)+12))
	df = *(*int32)(unsafe.Add(a, uint32(z)+16))
	dg = *(*int32)(unsafe.Add(a, uint32(z)+20))
	dh = *(*int32)(unsafe.Add(a, uint32(z)+24))
	di = *(*int32)(unsafe.Add(a, uint32(z)+4))
	P = dc
	v = di
	bE = dd
	aK = de
	bF = df
	bG = dg
	A = dh
	goto s
a:
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jJ))) = l
	jK = m.G2
	jL = m.G2
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	*(*int32)(unsafe.Add(a, uint32(jK))) = jM + 4
	jN = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = k
	jO = m.G2
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jO))) = jQ + 28
	m.StepsLeft = b
	return 0
t:
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm - 4
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	c = dp
	goto u
v:
	dr = m.G0
	aL = dr - 32
	m.G0 = aL
	bH = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aL)+16)) = bH
	bI = bH + 28
	ds = *(*int32)(unsafe.Add(a, uint32(bI)))
	B = bI
	p = aL
	q = ds
	goto w
x:
	ad = 0
	du = m.G1
	if du == 2 {
		goto ah
	}
	aM = ad
	aN = 96
	ae = 18073836
	bK = ad
	bL = ad
ai:
	dE = m.G1
	if dE == 2 {
		goto aj
	}
	bM = ad
ak:
	dL = m.G1
	if dL == 0 {
		goto al
	}
	aP = bK
	aQ = bL
am:
	dQ = m.G1
	bO = 0
	if base.B2i32(dQ == bO)|base.B2i32(bM == bO) != 0 {
		goto an
	}
	bP = ae
ao:
	dT = m.G1
	if dT == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d3 = m.G1
	if d3 == 1 {
		f = P
		g = v
		h = B
		i = aK
		j = q
		k = A
		l = 0
		goto a
	}
	e = bQ
	goto y
ah:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 20
	dy = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dy)))
	dz = *(*int32)(unsafe.Add(a, uint32(Q)))
	dA = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	dD = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	aM = dz
	aN = dA
	ae = dB
	bK = dD
	bL = dC
	goto ai
aq:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = 0
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aM
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aQ
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = aP
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 20
	bQ = 0
	goto e
aj:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bM = dK
	goto ak
al:
	dM = m.G0
	aO = dM - 16
	m.G0 = aO
	bN = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = bN
	dN = *(*int32)(unsafe.Add(a, uint32(bN+28)))
	dO = *(*int32)(unsafe.Add(a, uint32(dN+12)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+328)))
	aP = dP
	aQ = aO
	goto am
an:
	m.StepsLeft = b - 1
	dR = Fn4473(m, aP, aM, aN, ae)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		goto aq
	}
	bP = dR
	goto ao
ap:
	m.G0 = aQ + 16
	bQ = bP
	goto e
z:
	aR = 1
	m.StepsLeft = b - 1
	Fn6544(m, P, v, aR, e)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == aR {
		f = P
		g = v
		h = B
		i = e
		j = q
		k = A
		l = aR
		goto a
	}
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = e
	af = base.B2i32(e == 0)
	goto C
D:
	if af != 0 {
		Y = af
		Z = v
		aa = B
		N = e
		ab = q
		ac = A
		goto c
	}
	bR = e & 3
	if bR != 0 {
		Y = bR
		Z = v
		aa = B
		N = e
		ab = q
		ac = A
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	d8 = base.B2i32(bS&31 != 12)
	if bS&31 != 12 {
		Y = d8
		Z = v
		aa = B
		N = e
		ab = q
		ac = A
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bU = bT & -2
	aS = bU
	S = e + 20
	ag = bU
	ah = bT
	goto E
F:
	ai = aS
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ai == 18073836 {
		bV = ai
		goto K
	}
	aT = *(*int32)(unsafe.Add(a, uint32(ai+52)))
	if aT != 0 {
		ai = aT
		goto ar
	}
	aU = aT
	goto G
H:
	m.StepsLeft = b - 1
	Fn4018(m, ag, 18073836)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		f = aU
		g = S
		h = ag
		i = e
		j = q
		k = ah
		l = 2
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if ah&1 == 0 {
		goto as
	}
	aV = S
at:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	bW = q + 144
	bX = 2
	*(*int32)(unsafe.Add(a, uint32(bW))) = bX
	bY = aV + 36
	bZ = p + 16
	*(*int32)(unsafe.Add(a, uint32(bY))) = bZ
	r = bX
	o = aV
	aW = bY
	E = bZ
	n = bW
	goto M
as:
	ee = *(*int32)(unsafe.Add(a, uint32(S)))
	aV = ee
	goto at
N:
	aj = 0
	eg = m.G1
	if eg == 2 {
		goto au
	}
	T = e
	aY = aj
	b0 = aj
av:
	eo = m.G1
	if eo == 2 {
		goto aw
	}
	b1 = aj
ax:
	ev = m.G1
	if ev == 0 {
		goto ay
	}
	aZ = aY
	a0 = b0
az:
	ex = m.G1
	b2 = 0
	if base.B2i32(ex == b2)|base.B2i32(b1 == b2) != 0 {
		goto aA
	}
	b3 = T
aB:
	eA = m.G1
	if eA == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	eK = m.G1
	if eK == 1 {
		f = r
		g = o
		h = aW
		i = e
		j = E
		k = n
		l = 3
		goto a
	}
	G = b4
	goto O
au:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 12
	ek = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(ek)))
	el = *(*int32)(unsafe.Add(a, uint32(aX)))
	em = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	en = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	T = el
	aY = em
	b0 = en
	goto av
aD:
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = 0
	eD = m.G2
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = eF + 4
	eG = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = T
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a0
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ + 12
	b4 = 0
	goto f
aw:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	b1 = eu
	goto ax
ay:
	ew = m.G0
	F = ew - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = T
	aZ = F + 4
	a0 = F
	goto az
aA:
	m.StepsLeft = b - 1
	ey = Fn4149(m, 3641, aZ, 3642, T)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		goto aD
	}
	b3 = ey
	goto aB
aC:
	m.G0 = a0 + 16
	b4 = b3
	goto f
P:
	C = aW
	goto Q
R:
	b5 = eL
	goto S
T:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(c == 4) != 0 {
		goto aE
	}
	w = G
aF:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(c == 5) != 0 {
		goto aG
	}
	d = E
aH:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(c == 6) != 0 {
		goto aI
	}
	a5 = C
aJ:
	fy = m.G1
	if fy == 0 {
		goto aK
	}
	ar = a5
	J = w
aL:
	fC = m.G1
	if fC == 0 {
		goto aM
	}
	as = r
	a6 = ar
	at = J
aN:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(c == 7) != 0 {
		goto aO
	}
aP:
	ga = m.G1
	if ga == 0 {
		goto aQ
	}
	ba = as
	av = a6
	K = at
aR:
	gb = m.G1
	if gb == 0 {
		goto aS
	}
	s = o
aT:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(c == 8) != 0 {
		goto aU
	}
	L = ba
aV:
	gJ = m.G1
	if gJ == 0 {
		goto aW
	}
	y = av
aX:
	gL = m.G1
	if base.B2i32(gL == 0)|base.B2i32(c == 9) != 0 {
		goto aY
	}
	t = K
aZ:
	gO = m.G1
	if base.B2i32(gO == 0)|base.B2i32(c == 10) != 0 {
		goto a0
	}
a1:
	hj = m.G1
	if base.B2i32(hj == 0)|base.B2i32(c == 11) != 0 {
		goto a2
	}
	cL = L
a3:
	hV = m.G1
	if hV == 0 {
		goto a4
	}
	az = cL
a5:
	hX = m.G1
	if base.B2i32(hX == 0)|base.B2i32(c == 12) != 0 {
		goto a6
	}
	aD = az
a7:
	iz = m.G1
	if base.B2i32(iz == 0)|base.B2i32(c == 13) != 0 {
		goto a8
	}
a9:
	i2 = m.G1
	if i2 == 0 {
		goto ba
	}
	bu = aD
	aE = s
	bv = y
	bw = t
	bx = d
	goto U
aE:
	m.StepsLeft = b - 1
	eO = Fn6533(m, G, 0)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		f = r
		g = o
		h = C
		i = G
		j = E
		k = n
		l = 4
		goto a
	}
	w = eO
	goto aF
aG:
	ak = 0
	eR = m.G1
	if eR == 2 {
		goto bb
	}
	x = w
	H = 18073772
	U = ak
	b6 = ak
bc:
	e0 = m.G1
	if e0 == 2 {
		goto bd
	}
	a2 = ak
be:
	e7 = m.G1
	if e7 != 0 {
		goto bf
	}
	I = base.B2i32(x == 0)
bg:
	e8 = m.G1
	if e8 == 0 {
		goto bh
	}
	b9 = ak
	am = U
	an = I
bi:
	fa = m.G1
	if fa == 0 {
		goto bj
	}
bk:
	fb = m.G1
	cb = 0
	if base.B2i32(fb == cb)|base.B2i32(a2 == cb) != 0 {
		goto bl
	}
bm:
	fd = m.G1
	if fd == 0 {
		goto bn
	}
bo:
	fe = m.G1
	if fe == 0 {
		goto bp
	}
	ao = am
	ap = an
d:
	fg = m.G1
	if fg == 0 {
		goto bq
	}
	a4 = H
br:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(a2 == 1) != 0 {
		goto bs
	}
bt:
	fk = m.G1
	if fk == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fu = m.G1
	if fu == 1 {
		f = r
		g = o
		h = C
		i = w
		j = E
		k = n
		l = 5
		goto a
	}
	d = cj
	goto aH
bb:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 16
	eV = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(al)))
	eX = *(*int32)(unsafe.Add(a, uint32(al)+4))
	eY = *(*int32)(unsafe.Add(a, uint32(al)+8))
	eZ = *(*int32)(unsafe.Add(a, uint32(al)+12))
	x = eW
	H = eX
	U = eZ
	b6 = eY
	goto bc
h:
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = ci
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp + 4
	fq = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = x
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = cf
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ch
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = cg
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft + 16
	cj = 0
	goto g
bd:
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 - 4
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	a2 = e6
	goto be
bf:
	I = b6
	goto bg
bh:
	if I != 0 {
		ao = U
		ap = I
		goto d
	}
	if x&3 != 0 {
		ao = U
		ap = I
		goto d
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if e9&31 != 12 {
		ao = U
		ap = I
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(x+16)))
	b8 = b7 & -2
	b9 = b8
	am = b7
	an = b8
	goto bi
bj:
	a3 = b9
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == a3 {
		goto bo
	}
	ca = *(*int32)(unsafe.Add(a, uint32(a3+52)))
	if ca != 0 {
		a3 = ca
		goto bv
	}
	goto bk
bl:
	m.StepsLeft = b - 1
	Fn4018(m, an, H)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		cf = H
		cg = am
		ch = an
		ci = 0
		goto h
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	cc = x + 20
	if am&1 != 0 {
		goto bw
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = ff
bx:
	cj = cd
	goto g
bw:
	cd = cc
	goto bx
bq:
	fh = *(*int32)(unsafe.Add(a, uint32(H)))
	a4 = fh
	goto br
bs:
	m.StepsLeft = b - 1
	Fn4019(m, x, a4)
	a = m.M
	b = m.StepsLeft
	ce = 1
	fj = m.G1
	if fj == ce {
		cf = a4
		cg = ao
		ch = ap
		ci = ce
		goto h
	}
	goto bt
bu:
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	m.StepsLeft = b - 1
	fw = Fn6076(m, w)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		f = r
		g = o
		h = C
		i = w
		j = d
		k = n
		l = 6
		goto a
	}
	a5 = fw
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	fz = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if fz != 0 {
		fA = int32(*(*uint16)(unsafe.Add(a, uint32(o+32))))
		fB = *(*int32)(unsafe.Add(a, uint32(d+8)))
		ar = base.B2i32(fB == 0)
		J = fA & 4096
		goto aL
	}
	X = 6
	aF = o
	aG = a5
	aH = w
	aI = d
	goto b
aM:
	if ar != 0 {
		ba = r
		av = ar
		K = J
		goto aR
	}
	ck = base.B2i32(J == 0)
	if J == 0 {
		X = r
		aF = o
		aG = ck
		aH = J
		aI = d
		goto b
	}
	fD = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = p + 28
	fE = *(*int32)(unsafe.Add(a, uint32(d+8)))
	as = fE
	a6 = ck
	at = fD
	goto aN
aO:
	fG = m.G1
	if fG == 2 {
		goto by
	}
	au = as
	a7 = at
bz:
	fN = m.G1
	if fN == 2 {
		goto bA
	}
	a8 = 0
bB:
	fU = m.G1
	cm = 0
	if base.B2i32(fU == cm)|base.B2i32(a8 == cm) != 0 {
		goto bC
	}
	a9 = au
bD:
	fX = m.G1
	if base.B2i32(fX == 0)|base.B2i32(a8 == 1) != 0 {
		goto bE
	}
bF:
	fZ = m.G1
	if fZ == 0 {
		goto bG
	}
bH:
	f9 = m.G1
	if f9 == 1 {
		f = as
		g = o
		h = a6
		i = at
		j = d
		k = n
		l = 7
		goto a
	}
	goto aP
by:
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ - 8
	fK = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(fK)))
	fL = *(*int32)(unsafe.Add(a, uint32(cl)))
	fM = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	au = fL
	a7 = fM
	goto bz
i:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = cp
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = co
	*(*int32)(unsafe.Add(a, uint32(cq)+4)) = a7
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 8
	goto bH
bA:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 4
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	a8 = fT
	goto bB
bC:
	m.StepsLeft = b - 1
	fV = Fn4093(m, au, a7)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		co = au
		cp = 0
		goto i
	}
	a9 = fV
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn4121(m, a9)
	a = m.M
	b = m.StepsLeft
	cn = 1
	fY = m.G1
	if fY == cn {
		co = a9
		cp = cn
		goto i
	}
	goto bF
bG:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	if K != 0 {
		gc = *(*int32)(unsafe.Add(a, uint32(o)))
		s = gc
		goto aT
	}
	X = 0
	aF = o
	aG = av
	aH = K
	aI = d
	goto b
aU:
	cr = 0
	ge = m.G1
	if ge == 2 {
		goto bI
	}
	V = 16855946
	ct = cr
bJ:
	gl = m.G1
	if gl == 2 {
		goto bK
	}
	cu = cr
bL:
	gt = m.G1
	if gt == 0 {
		goto bM
	}
	bb = ct
bN:
	gv = m.G1
	cv = 0
	if base.B2i32(gv == cv)|base.B2i32(cu == cv) != 0 {
		goto bO
	}
	cw = V
bP:
	gy = m.G1
	if gy == 0 {
		goto bQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gI = m.G1
	if gI == 1 {
		f = ba
		g = s
		h = av
		i = K
		j = d
		k = n
		l = 8
		goto a
	}
	L = cy
	goto aV
bI:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 8
	gi = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(cs)))
	gk = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	V = gj
	ct = gk
	goto bJ
bR:
	gz = m.G2
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = 0
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD + 4
	gE = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = V
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = bb
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH + 8
	cy = 0
	goto j
bK:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 4
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	cu = gs
	goto bL
bM:
	m.StepsLeft = b - 1
	gu = Fn9839(m, V)
	a = m.M
	b = m.StepsLeft
	bb = gu
	goto bN
bO:
	m.StepsLeft = b - 1
	gw = Fn7550(m, V, bb)
	a = m.M
	b = m.StepsLeft
	gx = m.G1
	if gx == 1 {
		goto bR
	}
	cw = gw
	goto bP
bQ:
	cy = cw
	goto j
aW:
	gK = *(*int32)(unsafe.Add(a, uint32(d+4)))
	y = gK
	goto aX
aY:
	m.StepsLeft = b - 1
	gM = Fn6607(m, L, y)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		f = L
		g = s
		h = y
		i = K
		j = d
		k = n
		l = 9
		goto a
	}
	t = gM
	goto aZ
a0:
	cz = 0
	gP = m.G1
	if gP == 2 {
		goto bS
	}
	bd = t
	aw = 16992914
	cA = cz
bT:
	gX = m.G1
	if gX == 2 {
		goto bU
	}
	cB = cz
bV:
	g4 = m.G1
	if g4 == 0 {
		goto bW
	}
	be = cA
bX:
	g6 = m.G1
	cC = 0
	if base.B2i32(g6 == cC)|base.B2i32(cB == cC) != 0 {
		goto bY
	}
k:
	hi = m.G1
	if hi == 1 {
		f = L
		g = s
		h = y
		i = t
		j = d
		k = n
		l = 10
		goto a
	}
	goto a1
bS:
	gQ = m.G2
	gR = m.G2
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(gQ))) = gS - 12
	gT = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(gT)))
	gU = *(*int32)(unsafe.Add(a, uint32(bc)))
	gV = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	bd = gU
	aw = gV
	cA = gW
	goto bT
bZ:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = 0
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bd
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = be
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 12
	goto k
bU:
	gY = m.G2
	gZ = m.G2
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = g0 - 4
	g1 = m.G2
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	cB = g3
	goto bV
bW:
	m.StepsLeft = b - 1
	g5 = Fn9839(m, aw)
	a = m.M
	b = m.StepsLeft
	be = g5
	goto bX
bY:
	m.StepsLeft = b - 1
	g7 = Fn7564(m, bd, aw, be)
	a = m.M
	b = m.StepsLeft
	g8 = m.G1
	if g8 == 1 {
		goto bZ
	}
	goto k
a2:
	bg = 0
	hk = m.G1
	if hk == 2 {
		goto b0
	}
	bi = t
	u = s
	cD = bg
b1:
	hs = m.G1
	if hs == 2 {
		goto b2
	}
	bj = bg
b3:
	hz = m.G1
	if hz == 0 {
		goto b4
	}
	cE = bg
	ax = cD
b5:
	hB = m.G1
	if hB == 0 {
		goto b6
	}
b7:
	hD = m.G1
	cF = 0
	if base.B2i32(hD == cF)|base.B2i32(bj == cF) != 0 {
		goto b8
	}
	bl = u
b9:
	hG = m.G1
	if hG == 0 {
		goto ca
	}
cb:
	ay = bl
cc:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(bj == 1) != 0 {
		goto cd
	}
	cH = ay
ce:
	hK = m.G1
	if hK == 0 {
		goto cf
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hU = m.G1
	if hU == 1 {
		f = L
		g = s
		h = y
		i = t
		j = d
		k = n
		l = 11
		goto a
	}
	cL = cK
	goto a3
b0:
	hl = m.G2
	hm = m.G2
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	*(*int32)(unsafe.Add(a, uint32(hl))) = hn - 12
	ho = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(ho)))
	hp = *(*int32)(unsafe.Add(a, uint32(bh)))
	hq = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(bh)+8))
	bi = hp
	u = hq
	cD = hr
	goto b1
m:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = cJ
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bi
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = cI
	*(*int32)(unsafe.Add(a, uint32(bm)+8)) = ax
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 12
	cK = 0
	goto l
b2:
	ht = m.G2
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hv - 4
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	bj = hy
	goto b3
b4:
	hA = m.G0
	bk = hA - 16
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = u
	cE = base.B2i32(u == 0)
	ax = bk
	goto b5
b6:
	if cE != 0 {
		goto n
	}
	if u&3 != 0 {
		goto n
	}
	hC = *(*int32)(unsafe.Add(a, uint32(u)))
	if hC&31 == 5 {
		ay = u
		goto cc
	}
n:
	goto b7
b8:
	m.StepsLeft = b - 1
	hE = Fn6093(m, u, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	hF = m.G1
	if hF == 1 {
		cI = u
		cJ = 0
		goto m
	}
	bl = hE
	goto b9
ca:
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = bl
	goto cb
cd:
	m.StepsLeft = b - 1
	hI = Fn7632(m, bi, ay)
	a = m.M
	b = m.StepsLeft
	cG = 1
	hJ = m.G1
	if hJ == cG {
		cI = ay
		cJ = cG
		goto m
	}
	cH = hI
	goto ce
cf:
	m.G0 = ax + 16
	cK = cH
	goto l
a4:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = p + 28
	hW = *(*int32)(unsafe.Add(a, _consts[50]))
	az = hW
	goto a5
a6:
	cM = 0
	hY = m.G1
	if hY == 2 {
		goto cg
	}
	bo = az
	bp = t
	cN = cM
ch:
	h6 = m.G1
	if h6 == 2 {
		goto ci
	}
	bq = cM
cj:
	id = m.G1
	if id == 0 {
		goto ck
	}
	aA = bp
	aB = cN
cl:
	ih = m.G1
	cO = 0
	if base.B2i32(ih == cO)|base.B2i32(bq == cO) != 0 {
		goto cm
	}
	cP = aA
cn:
	ik = m.G1
	if ik != 0 {
		goto co
	}
	aC = aB + 8
cp:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(bq == 1) != 0 {
		goto cq
	}
	cQ = aC
cr:
	io = m.G1
	if io == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iy = m.G1
	if iy == 1 {
		f = az
		g = s
		h = y
		i = t
		j = d
		k = n
		l = 12
		goto a
	}
	aD = cT
	goto a7
cg:
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 - 12
	h2 = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(h2)))
	h3 = *(*int32)(unsafe.Add(a, uint32(bn)))
	h4 = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	bo = h3
	bp = h5
	cN = h4
	goto ch
p:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = cS
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bo
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = cR
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = aB
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 12
	cT = 0
	goto o
ci:
	h7 = m.G2
	h8 = m.G2
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	*(*int32)(unsafe.Add(a, uint32(h7))) = h9 - 4
	ia = m.G2
	ib = *(*int32)(unsafe.Add(a, uint32(ia)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	bq = ic
	goto cj
ck:
	ie = m.G0
	W = ie - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = bp
	ig = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = ig
	aA = W + 8
	aB = W
	goto cl
cm:
	m.StepsLeft = b - 1
	ii = Fn7605(m, aA)
	a = m.M
	b = m.StepsLeft
	ij = m.G1
	if ij == 1 {
		cR = aA
		cS = 0
		goto p
	}
	cP = ii
	goto cn
co:
	aC = cP
	goto cp
cq:
	br = 1
	m.StepsLeft = b - 1
	im = Fn6086(m, br, aC, bo)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == br {
		cR = aC
		cS = br
		goto p
	}
	cQ = im
	goto cr
cs:
	m.G0 = aB + 16
	cT = cQ
	goto o
a8:
	iA = m.G1
	if iA == 2 {
		goto ct
	}
	bt = aD
cu:
	iH = m.G1
	iI = m.G1
	if iI == 2 {
		goto cv
	}
	cU = 0
cw:
	if base.B2i32(iH == 0)|base.B2i32(cU == 0) != 0 {
		goto cx
	}
cy:
	iQ = m.G1
	if iQ == 0 {
		goto cz
	}
cA:
	i1 = m.G1
	if i1 == 1 {
		f = aD
		g = s
		h = y
		i = t
		j = d
		k = n
		l = 13
		goto a
	}
	goto a9
ct:
	iB = m.G2
	iC = m.G2
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(iB))) = iD - 4
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	bt = iG
	goto cu
cB:
	iR = m.G2
	iS = *(*int32)(unsafe.Add(a, uint32(iR)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = 0
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	cV = 4
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV + cV
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = bt
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + cV
	goto cA
cv:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 4
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)))
	cU = iO
	goto cw
cx:
	m.StepsLeft = b - 1
	Fn4133(m, bt, 6, 10)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		goto cB
	}
	goto cy
cz:
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(aE+33))))
	if i4&16 != 0 {
		cW = bu
		by = aE
		cX = bv
		cY = bw
		cZ = bx
		c0 = n
		goto ab
	}
	goto W
X:
	m.G0 = p + 32
	m.StepsLeft = b
	return X
Y:
	m.StepsLeft = b - 1
	Fn4019(m, N, 16858555)
	a = m.M
	b = m.StepsLeft
	i7 = m.G1
	if i7 == 1 {
		f = Y
		g = Z
		h = aa
		i = N
		j = ab
		k = ac
		l = 14
		goto a
	}
	goto Z
aa:
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	ja = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = p + 28
	jb = *(*int32)(unsafe.Add(a, _consts[33]))
	bz = jb
	bA = ja
	goto ad
ae:
	jd = m.G1
	if jd == 2 {
		goto cC
	}
	aJ = bz
	bB = bA
cD:
	jk = m.G1
	if jk == 2 {
		goto cE
	}
	bC = 0
cF:
	jr = m.G1
	c2 = 0
	if base.B2i32(jr == c2)|base.B2i32(bC == c2) != 0 {
		goto cG
	}
	bD = aJ
cH:
	ju = m.G1
	if base.B2i32(ju == 0)|base.B2i32(bC == 1) != 0 {
		goto cI
	}
cJ:
	jw = m.G1
	if jw == 0 {
		goto cK
	}
cL:
	jG = m.G1
	if jG == 1 {
		f = bz
		g = by
		h = cX
		i = bA
		j = cZ
		k = c0
		l = 15
		goto a
	}
	goto af
cC:
	je = m.G2
	jf = m.G2
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(je))) = jg - 8
	jh = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(jh)))
	ji = *(*int32)(unsafe.Add(a, uint32(c1)))
	jj = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	aJ = ji
	bB = jj
	goto cD
q:
	jx = m.G2
	jy = *(*int32)(unsafe.Add(a, uint32(jx)))
	*(*int32)(unsafe.Add(a, uint32(jy))) = c5
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB + 4
	jC = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(jC)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c4
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = bB
	jD = m.G2
	jE = m.G2
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	*(*int32)(unsafe.Add(a, uint32(jD))) = jF + 8
	goto cL
cE:
	jl = m.G2
	jm = m.G2
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jl))) = jn - 4
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	bC = jq
	goto cF
cG:
	m.StepsLeft = b - 1
	js = Fn4093(m, aJ, bB)
	a = m.M
	b = m.StepsLeft
	jt = m.G1
	if jt == 1 {
		c4 = aJ
		c5 = 0
		goto q
	}
	bD = js
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn4121(m, bD)
	a = m.M
	b = m.StepsLeft
	c3 = 1
	jv = m.G1
	if jv == c3 {
		c4 = bD
		c5 = c3
		goto q
	}
	goto cJ
cK:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, dH, dI, dJ, dK, dL, i, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var y, L, C, N, D, bK, bL, aF, O, dV, dW, dX, dY, dZ, d0, d1 int32
	var e, d2, d3, bM, Y, f, d4, bN, Z, bO, bP, aG, aH, c, aa, d5 int32
	var d6, bQ, bR, bS, bT, bU, bV, E, P, Q, ab, ac, bW, d7, ad, d8 int32
	var ae, d9, bX, ea, eb, bY, ec, ed, bZ, b0, aI, af, ee, b1, aJ, b2 int32
	var aK, aL, aM, ef, ag, ah, b3, b4, aN, aO, eg, b5, b6, b7, aP, b8 int32
	var b9, ca, ai, cb, aQ, eh, ei, aj, ej, ek, cc, el, aR, em, ak, cd int32
	var ce, cf, cg, aS, aT, R, aU, aV, aW, en, ch, ci, cj, ck, cl, aX int32
	var cm, cn, co, eo, cp, aY, aZ, a0, al, a1, a2, a3, ep, cq, eq, er int32
	var es, et, eu, cr, ev, ew, am, cs, ex, ey, ez, eA, eB, eC, eD, ct int32
	var eE, eF, an, eG, cu, a4, eH, eI, F, eJ, cv, eK, cw, eL, eM, eN int32
	var eO, eP, eQ, cx, eR, eS, eT, cy, eU, a5, eV, j, z, w, g, S int32
	var cz, cA, A, eW, cB, a6, a7, cC, eX, a8, cD, cE, eY, cF, cG, cH int32
	var a9, ba, cI, eZ, cJ, T, ao, e0, k, x, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, e9, ap, fa, fb, fc, fd, fe, ff, fg, bb, fh, cK, fi, fj int32
	var G, fk, fl, fm, fn, cL, fo, cM, fp, cN, cO, fq, fr, fs, ft, fu int32
	var cP, fv, fw, fx, fy, fz, cQ, fA, cR, aq, fB, fC, fD, H, fE, ar int32
	var fF, cS, cT, U, d, fG, fH, cU, cV, cW, cX, cY, cZ, I, V, W int32
	var as, at, c0, fI, au, fJ, av, fK, fL, fM, c1, fN, fO, c2, c3, bc int32
	var aw, fP, c4, bd, c5, be, bf, bg, fQ, ax, ay, c6, c7, bh, bi, fR int32
	var c8, c9, da, bj, db, dc, dd, az, de, bk, fS, fT, aA, fU, fV, fW int32
	var bl, fX, aB, df, dg, dh, di, bm, bn, J, bo, bp, bq, fY, dj, dk int32
	var dl, dm, dn, do, dp, br, dq, dr, ds, fZ, dt, bs, bt, bu, aC, bv int32
	var bw, bx, by, f0, bz, f1, f2, f3, f4, f5, bA, f6, f7, f8, X, du int32
	var dv, f9, ga, gb, gc, gd, ge, gf, dw, gg, dx, gh, aD, aE, gi, dy int32
	var bB, gj, gk, B, gl, bC, dz, gm, dA, dB, gn, gp, gq, gr, gs, gt int32
	var bD, gu, gv, gw, dC, gx, bE, gy, bF, bG, bH, bI, dD, bJ, dE, dF int32
	var gz, gA, gB, dG, gC, h, gD, l, n, o, p, q, r, s, t, u int32
	var gE, gF, gG, gH, gI, gJ, v, gK, gL, gM int32
	K = 0
	dH = m.G1
	if dH == 2 {
		goto k
	}
	y = l0
	L = l1
	C = l2
	N = l3
	D = l4
	bK = K
	bL = K
	aF = K
	O = K
l:
	dV = m.G1
	if dV == 2 {
		goto m
	}
	e = K
n:
	d2 = m.G1
	if d2 == 0 {
		goto o
	}
	Y = bK
	f = bL
p:
	d4 = m.G1
	if d4 == 0 {
		goto q
	}
	aH = N
	c = Y
	aa = aF
r:
	d5 = m.G1
	if d5|c == 0 {
		goto s
	}
	d6 = m.G1
	if d6 == 0 {
		goto t
	}
	bU = L
	bV = C
	E = D
	P = aa
	Q = O
u:
	ab = bU
	ac = bV
	bW = aH
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = m.G1
	if d7 != 0 {
		goto w
	}
	ad = base.B2i32(ab|P == -1)
x:
	d8 = m.G1
	if d8 == 0 {
		goto y
	}
	ae = ab
z:
	d9 = m.G1
	bX = 0
	if base.B2i32(d9 == bX)|base.B2i32(e == bX) != 0 {
		goto A
	}
	bY = ae
B:
	ec = m.G1
	if ec == 0 {
		goto C
	}
	bZ = bY
	b0 = ac
D:
	aI = bZ
	af = b0
E:
	ee = m.G1
	if ee == 0 {
		goto F
	}
	aK = aI
	aL = af
	aM = ad
G:
	ef = m.G1
	if ef == 0 {
		cg = y
		aS = aK
		aT = aL
		R = aM
		aU = E
		aV = P
		aW = Q
		goto H
	}
	ag = aK
	ah = aL
	b3 = aM
	b4 = E
	aN = P
	aO = Q
I:
	eg = m.G1
	if eg == 0 {
		goto J
	}
	b9 = y
	ca = b3
	ai = b4
K:
	cb = b9
	aQ = ca
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = m.G1
	if eh == 0 {
		goto M
	}
	aj = cb
N:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(e == 1) != 0 {
		goto O
	}
	aR = aj
P:
	em = m.G1
	if em == 0 {
		goto Q
	}
	ce = aR
	cf = aQ
R:
	cg = ce
	aS = ag
	aT = ah
	R = cf
	aU = ai
	aV = aN
	aW = aO
H:
	en = m.G1
	if en == 0 {
		goto S
	}
	ci = cg
T:
	cj = ci
	ck = aS
	cl = aT
	aX = R
	cm = aU
	cn = aV
	co = aW
U:
	eo = m.G1
	if eo == 0 {
		goto V
	}
	aY = cj
	aZ = ck
	a0 = cl
	al = aX
	a1 = cm
	a2 = cn
	a3 = co
W:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(e == 2) != 0 {
		goto X
	}
	a5 = c
Y:
	eV = m.G1
	if eV == 0 {
		h = a5
		goto a
	}
	j = aY
	z = aZ
	w = a0
	g = al
	S = a1
	cz = a5
	cA = a2
	A = a3
Z:
	eW = m.G1
	if eW == 0 {
		goto aa
	}
	k = cz
	x = cA
ab:
	e1 = m.G1
	if e1 == 0 {
		goto ac
	}
ad:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(e == 3) != 0 {
		goto ae
	}
	cR = g
af:
	aq = cR
ag:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(e == 4) != 0 {
		goto ah
	}
	H = aq
ai:
	fE = m.G1
	if fE == 0 {
		goto aj
	}
	ar = S
ak:
	fF = m.G1
	if fF == 0 {
		goto al
	}
	U = H
	d = ar
am:
	fG = m.G1
	if fG == 0 {
		goto an
	}
ao:
	fH = m.G1
	if fH == 0 {
		goto ap
	}
	cY = z
	cZ = w
	I = k
	V = x
	W = A
aq:
	as = cY
	at = cZ
	c0 = U
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = m.G1
	if fI != 0 {
		goto as
	}
	au = base.B2i32(as|V == -1)
at:
	fJ = m.G1
	if fJ == 0 {
		goto au
	}
	av = as
av:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(e == 5) != 0 {
		goto aw
	}
	c1 = av
ax:
	fN = m.G1
	if fN == 0 {
		goto ay
	}
	c2 = c1
	c3 = at
az:
	bc = c2
	aw = c3
aA:
	fP = m.G1
	if fP == 0 {
		goto aB
	}
	be = bc
	bf = aw
	bg = au
aC:
	fQ = m.G1
	if fQ == 0 {
		di = j
		bm = be
		bn = bf
		J = bg
		bo = I
		bp = V
		bq = W
		goto aD
	}
	ax = be
	ay = bf
	c6 = bg
	c7 = I
	bh = V
	bi = W
aE:
	fR = m.G1
	if fR == 0 {
		goto aF
	}
	dc = j
	dd = c6
	az = c7
aG:
	de = dc
	bk = dd
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fS = m.G1
	if fS == 0 {
		goto aI
	}
	aA = de
aJ:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(e == 6) != 0 {
		goto aK
	}
	bl = aA
aL:
	fX = m.G1
	if fX == 0 {
		goto aM
	}
	dg = bl
	dh = bk
aN:
	di = dg
	bm = ax
	bn = ay
	J = dh
	bo = az
	bp = bh
	bq = bi
aD:
	fY = m.G1
	if fY == 0 {
		goto aO
	}
	dk = di
	dl = d
aP:
	dm = dk
	dn = bm
	do = bn
	dp = J
	br = dl
	dq = bo
	dr = bp
	ds = bq
aQ:
	fZ = m.G1
	if fZ == 0 {
		goto aR
	}
	bs = dm
	bt = dn
	bu = do
	aC = dp
	bv = br
	bw = dq
	bx = dr
	by = ds
aS:
	f0 = m.G1
	if base.B2i32(f0 == 0)|base.B2i32(e == 7) != 0 {
		goto aT
	}
	bE = bw
aU:
	gy = m.G1
	if gy == 0 {
		h = bE
		goto a
	}
	bF = bs
	bG = bt
	bH = bu
	bI = aC
	dD = bv
	bJ = bE
	dE = bx
	dF = by
aV:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(e == 8) != 0 {
		goto aW
	}
	dG = bJ
aX:
	gC = m.G1
	if gC == 0 {
		goto aY
	}
aZ:
	h = dG
a:
	gD = m.G1
	if gD == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 36
	dL = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(i)))
	dN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(i)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(i)+28))
	dT = *(*int32)(unsafe.Add(a, uint32(i)+32))
	dU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	y = dM
	L = dU
	C = dN
	N = dO
	D = dP
	bK = dQ
	bL = dR
	aF = dS
	O = dT
	goto l
b:
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = u
	gG = m.G2
	gH = m.G2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	*(*int32)(unsafe.Add(a, uint32(gG))) = gI + 4
	gJ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = t
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 36
	m.StepsLeft = b
	return 0
m:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 4
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	e = d1
	goto n
o:
	d3 = m.G0
	bM = d3 - 16
	m.G0 = bM
	Y = base.B2i32(N&1 == 0)
	f = bM
	goto p
q:
	if Y != 0 {
		j = y
		z = L
		w = C
		g = N
		S = D
		cz = Y
		cA = aF
		A = O
		goto Z
	}
	bN = 2
	Z = N >> 1
	if Z == 0 {
		h = bN
		goto a
	}
	bO = 0
	bP = base.B2i32(bO <= Z)
	if bP == bO {
		goto a1
	}
	aG = Z
a2:
	aH = aG
	c = aG - 1
	aa = bP
	goto r
a1:
	if D != 0 {
		h = bN
		goto a
	}
	aG = 0 - Z
	goto a2
s:
	cj = y
	ck = L
	cl = C
	aX = 0
	cm = D
	cn = aa
	co = O
	goto U
t:
	if C != 0 {
		ag = L
		ah = C
		b3 = aH
		b4 = D
		aN = aa
		aO = O
		goto I
	}
	bQ = -1
	bR = 32 - base.I32_clz(c)
	bS = bQ << (uint(bR) % 32)
	bT = 0
	bU = bT
	bV = bT
	E = bR
	P = bS
	Q = int32(int64(bS) ^ int64(bQ))
	goto u
w:
	ad = bW
	goto x
y:
	if ad != 0 {
		aI = ab
		af = ac
		goto E
	}
	ae = f + 12
	goto z
A:
	m.StepsLeft = b - 1
	ea = Fn6776(m, y, ae, 4)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		l = y
		n = ae
		o = ac
		p = ad
		q = E
		r = c
		s = P
		t = Q
		u = 0
		goto b
	}
	bY = ea
	goto B
C:
	ed = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bZ = -1
	b0 = ed
	goto D
F:
	b1 = int32(uint32(aI) >> (uint(E) % 32))
	aJ = af & Q
	b2 = int32(uint32(af) >> (uint(E) % 32))
	if uint32(c) < uint32(aJ) {
		ab = b1
		ac = b2
		bW = aJ
		goto v
	}
	aK = b1
	aL = b2
	aM = aJ
	goto G
J:
	b5 = c | int32(uint32(c)>>1)
	b6 = int32(uint32(b5)>>2) | b5
	b7 = int32(uint32(b6)>>4) | b6
	aP = int32(uint32(b7)>>8) | b7
	b8 = int32(uint32(aP) >> 16)
	b9 = b8
	ca = aP
	ai = b8 | aP
	goto K
M:
	ei = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	aj = ei
	goto N
O:
	m.StepsLeft = b - 1
	ek = m.T0[aj].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	b = m.StepsLeft
	cc = 1
	el = m.G1
	if el == cc {
		l = aj
		n = ag
		o = ah
		p = aQ
		q = ai
		r = c
		s = aN
		t = aO
		u = cc
		goto b
	}
	aR = ek
	goto P
Q:
	ak = aR & ai
	cd = base.B2i32(uint32(c) < uint32(ak))
	if uint32(c) < uint32(ak) {
		cb = cd
		aQ = ak
		goto L
	}
	ce = cd
	cf = ak
	goto R
S:
	ch = base.B2i32(1073741823 < uint32(R))
	if 1073741823 < uint32(R) {
		aY = ch
		aZ = aS
		a0 = aT
		al = R
		a1 = aU
		a2 = aV
		a3 = aW
		goto W
	}
	ci = ch
	goto T
V:
	cp = 1
	h = aX<<(uint(cp)%32) | cp
	goto a
X:
	cq = 0
	eq = m.G1
	if eq == 2 {
		goto a3
	}
	am = al
	cs = cq
a4:
	ex = m.G1
	if ex == 2 {
		goto a5
	}
	ct = cq
a6:
	eE = m.G1
	if eE == 0 {
		goto a7
	}
	an = cs
a8:
	eG = m.G1
	cu = 0
	if base.B2i32(eG == cu)|base.B2i32(ct == cu) != 0 {
		goto a9
	}
	F = an
ba:
	eJ = m.G1
	if eJ == 0 {
		goto bb
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	eU = m.G1
	if eU == 1 {
		l = aY
		n = aZ
		o = a0
		p = al
		q = a1
		r = c
		s = a2
		t = a3
		u = 2
		goto b
	}
	a5 = cy
	goto Y
a3:
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et - 8
	eu = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(eu)))
	ev = *(*int32)(unsafe.Add(a, uint32(cr)))
	ew = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	am = ev
	cs = ew
	goto a4
bc:
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = 0
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 4
	eQ = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = am
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = an
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 8
	cy = 0
	goto e
a5:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 4
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	ct = eD
	goto a6
a7:
	eF = *(*int32)(unsafe.Add(a, _consts[31]))
	an = eF
	goto a8
a9:
	a4 = 1
	m.StepsLeft = b - 1
	eH = Fn3251(m, an, a4, a4)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == a4 {
		goto bc
	}
	F = eH
	goto ba
bb:
	cv = *(*int32)(unsafe.Add(a, uint32(F)))
	if cv&16384 != 0 {
		goto bd
	}
	eK = *(*int32)(unsafe.Add(a, uint32(F+16)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = am
	cw = 1
be:
	*(*int32)(unsafe.Add(a, uint32(F+12))) = cw
	cy = F
	goto e
bd:
	*(*int32)(unsafe.Add(a, uint32(F))) = cv&-16744449 | 32768
	cw = am
	goto be
aa:
	cB = 2
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a6&16384 == 0 {
		goto bf
	}
	a8 = 1
	cD = a6 & 16744448
	if cD == 0 {
		T = a8
		goto c
	}
	cE = g + 12
	eY = *(*int32)(unsafe.Add(a, uint32(cE)))
	if eY == 0 {
		goto bg
	}
	ao = 0
d:
	if ao != 0 {
		h = cB
		goto a
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	k = cB
	x = e0 & 32
	goto ab
c:
	ao = T
	goto d
f:
	T = 1
	goto c
g:
	ba = a9<<2 + cH - 4
	cI = a9
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if eZ != 0 {
		goto bi
	}
	cJ = cI - 1
	if cJ != 0 {
		ba = ba - 4
		cI = cJ
		goto bh
	}
	goto f
bg:
	if cD == 32768 {
		T = a8
		goto c
	}
	cG = int32(uint32(a6)>>15) & 511
	if cG == 0 {
		T = a8
		goto c
	}
	cH = cE
	a9 = cG
	goto g
bj:
	cF = 1
	if a7 != cF {
		cH = cC
		a9 = a7
		goto g
	}
	T = cF
	goto c
bf:
	a7 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a7 == 0 {
		goto f
	}
	cC = *(*int32)(unsafe.Add(a, uint32(g+16)))
	eX = *(*int32)(unsafe.Add(a, uint32(cC)))
	if eX == 0 {
		goto bj
	}
	ao = 0
	goto d
bi:
	ao = 0
	goto d
ac:
	if x != 0 {
		aq = g
		goto ag
	}
	if S != 0 {
		h = k
		goto a
	}
	goto ad
ae:
	e3 = m.G1
	if e3 == 2 {
		goto bk
	}
	ap = g
bl:
	fa = m.G1
	if fa == 2 {
		goto bm
	}
	bb = 0
bn:
	fh = m.G1
	cK = 0
	if base.B2i32(fh == cK)|base.B2i32(bb == cK) != 0 {
		goto bo
	}
	G = ap
bp:
	fk = m.G1
	if fk == 0 {
		goto bq
	}
br:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(bb == 1) != 0 {
		goto bs
	}
	cM = G
bt:
	fp = m.G1
	if fp == 0 {
		goto bu
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fA = m.G1
	if fA == 1 {
		l = j
		n = z
		o = w
		p = g
		q = S
		r = k
		s = x
		t = A
		u = 3
		goto b
	}
	cR = cQ
	goto af
bk:
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 - 4
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	ap = e9
	goto bl
i:
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = cO
	fs = m.G2
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	cP = 4
	*(*int32)(unsafe.Add(a, uint32(fs))) = fu + cP
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = cN
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + cP
	cQ = 0
	goto h
bm:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	bb = fg
	goto bn
bo:
	m.StepsLeft = b - 1
	fi = Fn3263(m, ap)
	a = m.M
	b = m.StepsLeft
	fj = m.G1
	if fj == 1 {
		cN = ap
		cO = 0
		goto i
	}
	G = fi
	goto bp
bq:
	fl = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = fl ^ 8192
	goto br
bs:
	m.StepsLeft = b - 1
	fn = Fn3266(m, G)
	a = m.M
	b = m.StepsLeft
	cL = 1
	fo = m.G1
	if fo == cL {
		cN = G
		cO = cL
		goto i
	}
	cM = fn
	goto bt
bu:
	cQ = cM
	goto h
ah:
	m.StepsLeft = b - 1
	fC = Fn3313(m, aq, 3)
	a = m.M
	b = m.StepsLeft
	fD = m.G1
	if fD == 1 {
		l = j
		n = z
		o = w
		p = aq
		q = S
		r = k
		s = x
		t = A
		u = 4
		goto b
	}
	H = fC
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = H
	ar = base.B2i32(H&1 == 0)
	goto ak
al:
	if ar != 0 {
		bF = j
		bG = z
		bH = w
		bI = H
		dD = ar
		bJ = k
		dE = x
		dF = A
		goto aV
	}
	cS = 1
	cT = H >> (uint(cS) % 32)
	U = cT + cS
	d = cT
	goto am
an:
	switch U {
	case 0:
		h = k
		goto a
	case 1:
		dm = j
		dn = z
		do = w
		dp = U
		br = d
		dq = k
		dr = x
		ds = A
		goto aQ
	default:
	}
	goto ao
ap:
	if w != 0 {
		ax = z
		ay = w
		c6 = U
		c7 = k
		bh = x
		bi = A
		goto aE
	}
	cU = -1
	cV = 32 - base.I32_clz(d)
	cW = cU << (uint(cV) % 32)
	cX = 0
	cY = cX
	cZ = cX
	I = cV
	V = cW
	W = int32(int64(cW) ^ int64(cU))
	goto aq
as:
	au = c0
	goto at
au:
	if au != 0 {
		bc = as
		aw = at
		goto aA
	}
	av = f + 12
	goto av
aw:
	m.StepsLeft = b - 1
	fL = Fn6776(m, j, av, 4)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		l = j
		n = av
		o = at
		p = au
		q = d
		r = I
		s = V
		t = W
		u = 5
		goto b
	}
	c1 = fL
	goto ax
ay:
	fO = *(*int32)(unsafe.Add(a, uint32(f)+12))
	c2 = -1
	c3 = fO
	goto az
aB:
	c4 = int32(uint32(bc) >> (uint(I) % 32))
	bd = aw & W
	c5 = int32(uint32(aw) >> (uint(I) % 32))
	if uint32(d) < uint32(bd) {
		as = c4
		at = c5
		c0 = bd
		goto ar
	}
	be = c4
	bf = c5
	bg = bd
	goto aC
aF:
	c8 = d | int32(uint32(d)>>1)
	c9 = int32(uint32(c8)>>2) | c8
	da = int32(uint32(c9)>>4) | c9
	bj = int32(uint32(da)>>8) | da
	db = int32(uint32(bj) >> 16)
	dc = db
	dd = bj
	az = db | bj
	goto aG
aI:
	fT = *(*int32)(unsafe.Add(a, uint32(ax+16)))
	aA = fT
	goto aJ
aK:
	m.StepsLeft = b - 1
	fV = m.T0[aA].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	b = m.StepsLeft
	fW = m.G1
	if fW == 1 {
		l = aA
		n = ax
		o = ay
		p = bk
		q = d
		r = az
		s = bh
		t = bi
		u = 6
		goto b
	}
	bl = fV
	goto aL
aM:
	aB = bl & az
	df = base.B2i32(uint32(d) < uint32(aB))
	if uint32(d) < uint32(aB) {
		de = df
		bk = aB
		goto aH
	}
	dg = df
	dh = aB
	goto aN
aO:
	dj = base.B2i32(J+1073741824 < 0)
	if J+1073741824 < 0 {
		bs = dj
		bt = bm
		bu = bn
		aC = J
		bv = d
		bw = bo
		bx = bp
		by = bq
		goto aS
	}
	dk = dj
	dl = J
	goto aP
aR:
	dt = 1
	h = br<<(uint(dt)%32) | dt
	goto a
aT:
	bz = 0
	f1 = m.G1
	if f1 == 2 {
		goto bv
	}
	X = aC
	du = bz
	dv = bz
bw:
	f9 = m.G1
	if f9 == 2 {
		goto bx
	}
	dw = bz
by:
	gg = m.G1
	if gg == 0 {
		goto bz
	}
	aD = du
	aE = dv
bA:
	gi = m.G1
	dy = 0
	if base.B2i32(gi == dy)|base.B2i32(dw == dy) != 0 {
		goto bB
	}
	B = aD
bC:
	gl = m.G1
	if gl == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gx = m.G1
	if gx == 1 {
		l = bs
		n = bt
		o = bu
		p = aC
		q = bv
		r = bw
		s = bx
		t = by
		u = 7
		goto b
	}
	bE = dC
	goto aU
bv:
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 - 12
	f5 = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	f7 = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	X = f6
	du = f7
	dv = f8
	goto bw
bE:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = 0
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = X
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(bD)+8)) = aE
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 12
	dC = 0
	goto j
bx:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	dw = gf
	goto by
bz:
	dx = X >> 31
	gh = *(*int32)(unsafe.Add(a, _consts[31]))
	aD = gh
	aE = dx ^ X - dx
	goto bA
bB:
	bB = 1
	m.StepsLeft = b - 1
	gj = Fn3251(m, aD, bB, bB)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == bB {
		goto bE
	}
	B = gj
	goto bC
bD:
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if bC&16384 != 0 {
		goto bF
	}
	gm = *(*int32)(unsafe.Add(a, uint32(B+16)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = aE
	dA = bC
	dB = 1
bG:
	*(*int32)(unsafe.Add(a, uint32(B+12))) = dB
	if X < 0 {
		goto bH
	}
bI:
	dC = B
	goto j
bF:
	dz = bC&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(B))) = dz
	dA = dz
	dB = aE
	goto bG
bH:
	*(*int32)(unsafe.Add(a, uint32(B))) = dA & -8193
	goto bI
aW:
	m.StepsLeft = b - 1
	gA = Fn6812(m, bF, bG, bH, bI)
	a = m.M
	b = m.StepsLeft
	gB = m.G1
	if gB == 1 {
		l = bF
		n = bG
		o = bH
		p = bI
		q = dD
		r = bJ
		s = dE
		t = dF
		u = 8
		goto b
	}
	dG = gA
	goto aX
aY:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f + 8
	goto aZ
a0:
	m.G0 = f + 16
	m.StepsLeft = b
	return h
}
func Fn6924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, cn, co, cp, cq, cr, E, cs, ct, cu, cv, cw, cx, cy, P, Q int32
	var c, x, a7, a8, y, cz, cA, cB, cC, cD, cE, cF, g, cG, cH, a9 int32
	var F, t, cI, ba, cJ, bb, r, aC, cK, cL, bc, bd, be, Z, cM, bf int32
	var aD, cN, cO, cP, cQ, cR, aE, cS, cT, cU, J, bg, aF, cV, cW, cX int32
	var cY, cZ, c0, c1, aG, c2, aa, c3, bh, aH, bi, bj, aI, aJ, c4, bk int32
	var c5, c6, aK, c7, K, bl, c8, L, aL, c9, da, db, dc, bm, dd, bn int32
	var ab, de, bo, bp, bq, br, df, dg, dh, di, dj, dk, aM, dl, dm, dn int32
	var ac, do, aN, dp, ad, R, dq, dr, ae, ds, bs, dt, bt, du, bu, bv int32
	var u, dv, bw, aO, v, dw, bx, dx, aP, by, dy, S, aQ, dz, bz, dA int32
	var dB, dC, dD, dE, bA, dF, dG, T, bB, dH, dI, dJ, dK, dL, dM, dN int32
	var aR, dO, af, dP, bC, bD, bE, bF, bG, aS, ag, dQ, bH, dR, dS, aT int32
	var dT, ah, bI, dU, dV, bJ, dW, bK, dX, bL, bM, bN, dY, dZ, d0, d1 int32
	var d2, d3, bO, d4, d5, d6, ai, d7, aj, d8, d9, ak, ea, eb, ec, bP int32
	var d, aU, aV, ed, U, V, s, ee, bQ, ef, eg, eh, aW, ei, ej, ek int32
	var bR, f, e, el, aX, em, en, bS, eo, bT, bU, bV, aY, aZ, ep, eq int32
	var er, al, es, bW, am, et, eu, ev, an, ew, bX, ao, ex, p, q, ey int32
	var ez, eA, ap, eB, eC, aq, ar, eD, bY, eE, eF, eG, eH, eI, bZ, eJ int32
	var eK, W, b0, eL, eM, eN, eO, eP, eQ, eR, a0, eS, as, eT, b1, b2 int32
	var b3, b4, b5, a1, at, eU, b6, eV, eW, a2, eX, au, b7, eY, eZ, b8 int32
	var e0, b9, e1, ca, cb, cc, e2, e3, e4, e5, e6, e7, cd, e8, e9, fa int32
	var av, fb, G, fc, aw, fd, a3, a4, fe, ff, ax, fg, N, a5, ay, X int32
	var fh, fi, fj, ce, H, fk, cf, Y, fl, fm, fn, az, aA, aB, fo, fp int32
	var fq, cg, w, z, A, B, C, D, fr, a6, ch, ci, cj, ck, cl, fs int32
	var cm, ft, fu, h, i, j, k, l, n, o, fv, fw, fx, fy, fz, fA int32
	var I, fB, fC, fD int32
	O = 0
	cn = m.G1
	if cn == 2 {
		goto r
	}
	P = l0
	Q = l1
	c = l2
	x = O
	a7 = O
	a8 = O
	y = O
s:
	cz = m.G1
	if cz == 2 {
		goto t
	}
	g = O
u:
	cG = m.G1
	if cG == 0 {
		goto v
	}
	F = a7
	t = a8
w:
	cI = m.G1
	if F != 0 {
		goto x
	}
	ba = 1
y:
	if ba != 0 {
		goto z
	}
	a6 = P
	ch = Q
	ci = c
	cj = x
	ck = F
	cl = y
A:
	fs = m.G1
	if base.B2i32(fs == 0)|base.B2i32(g == 13) != 0 {
		goto B
	}
C:
	fu = m.G1
	if fu == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 28
	cr = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	ct = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(E)+20))
	cx = *(*int32)(unsafe.Add(a, uint32(E)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(E)+4))
	P = cs
	Q = cy
	c = ct
	x = cu
	a7 = cv
	a8 = cw
	y = cx
	goto s
a:
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = o
	fx = m.G2
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = fz + 4
	fA = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(I))) = h
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(I)+24)) = n
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 28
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
	g = cF
	goto u
v:
	cH = m.G0
	a9 = cH - 16
	m.G0 = a9
	F = base.B2i32(2 <= uint32(P))
	t = a9
	goto w
x:
	ba = cI
	goto y
z:
	cJ = m.G1
	if cJ == 0 {
		goto E
	}
	r = P
	aC = Q
F:
	cK = m.G1
	if cK|aC == 0 {
		goto G
	}
	Z = aC
H:
	cM = m.G1
	bf = 0
	if base.B2i32(cM == bf)|base.B2i32(g == bf) != 0 {
		goto I
	}
	aN = x
J:
	dp = m.G1
	if dp == 0 {
		bv = Z
		u = aN
		goto K
	}
	ad = Z
	R = aN
g:
	dq = m.G1
	if dq == 0 {
		goto L
	}
	ae = ad
M:
	ds = m.G1
	if base.B2i32(ds == 0)|base.B2i32(g == 1) != 0 {
		goto N
	}
	bu = R
O:
	bv = ae
	u = bu
K:
	dv = m.G1
	if dv == 0 {
		goto P
	}
	aO = r
	v = bv
Q:
	dw = m.G1
	if dw == 0 {
		goto R
	}
	S = aO
	aQ = F
S:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(g == 2) != 0 {
		goto T
	}
	aj = v
U:
	d8 = m.G1
	if d8 == 0 {
		goto V
	}
	ak = aQ
W:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(g == 3) != 0 {
		goto X
	}
	bP = S
Y:
	d = bP
	aU = aj
	aV = ak
j:
	ed = m.G1
	if ed == 0 {
		goto Z
	}
	U = aU
	V = aV
	s = y
aa:
	ee = m.G1
	if s != 0 {
		goto ab
	}
	bQ = 1
ac:
	if bQ != 0 {
		goto ad
	}
	f = U
	e = V
ae:
	el = m.G1
	if el != 0 {
		goto af
	}
	aX = base.B2i32(f&1 == 0)
ag:
	em = m.G1
	if em == 0 {
		goto ah
	}
	aZ = aX
ai:
	ep = m.G1
	if base.B2i32(ep == 0)|base.B2i32(g == 6) != 0 {
		goto aj
	}
	al = aZ
ak:
	es = m.G1
	if es == 0 {
		goto al
	}
	am = al
k:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(g == 7) != 0 {
		goto am
	}
	an = am
an:
	ew = m.G1
	if ew == 0 {
		goto ao
	}
	ao = an
h:
	ex = m.G1
	if ex == 0 {
		goto ap
	}
	p = ao
	q = s
aq:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(g == 8) != 0 {
		goto ar
	}
as:
	eA = m.G1
	if eA != 0 {
		goto at
	}
	ap = base.B2i32(d == c)
au:
	eB = m.G1
	if eB == 0 {
		goto av
	}
	aq = ap
	ar = c
aw:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(g == 9) != 0 {
		goto ax
	}
	G = ar
ay:
	fc = m.G1
	if fc == 0 {
		goto az
	}
	aw = aq
aA:
	fd = m.G1
	if fd == 0 {
		goto aB
	}
	a4 = aw
aC:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(g == 10) != 0 {
		goto aD
	}
aE:
	ax = a4
l:
	fg = m.G1
	if fg == 0 {
		goto aF
	}
	ay = ax
	X = G
aG:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(g == 11) != 0 {
		goto aH
	}
aI:
	fj = m.G1
	if fj == 0 {
		w = d
		z = ay
		A = X
		B = p
		C = e
		D = q
		goto b
	}
	ce = ay
	H = X
aJ:
	fk = m.G1
	if fk == 0 {
		goto aK
	}
	az = d
	aA = ce
	aB = H
aL:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(g == 12) != 0 {
		goto aM
	}
	cg = az
aN:
	w = cg
	z = aA
	A = aB
	B = p
	C = e
	D = q
b:
	fr = m.G1
	if fr == 0 {
		goto aO
	}
	a6 = w
	ch = z
	ci = A
	cj = B
	ck = C
	cl = D
	goto A
E:
	if P != 0 {
		bb = *(*int32)(unsafe.Add(a, uint32(Q)))
		r = bb
		aC = bb & 1
		goto F
	}
	w = c
	z = Q
	A = c
	B = x
	C = F
	D = y
	goto b
G:
	cL = base.B2i32(r == 0)
	if r == 0 {
		ad = cL
		R = x
		goto g
	}
	bc = r & 2
	if bc != 0 {
		ad = bc
		R = x
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	be = base.B2i32(bd&31 != 10)
	if bd&31 != 10 {
		ad = be
		R = x
		goto g
	}
	Z = be
	goto H
I:
	aD = 0
	cN = m.G1
	if cN == 2 {
		goto aP
	}
	J = r
	bg = aD
	aF = aD
aQ:
	cV = m.G1
	if cV == 2 {
		goto aR
	}
	aG = aD
aS:
	c2 = m.G1
	if c2 != 0 {
		goto aT
	}
	aa = base.B2i32(J&1 == 0)
aU:
	c3 = m.G1
	if c3 == 0 {
		goto aV
	}
	aI = J
	aJ = aa
aW:
	c4 = m.G1
	bk = 0
	if base.B2i32(c4 == bk)|base.B2i32(aG == bk) != 0 {
		goto aX
	}
	aK = aI
aY:
	c7 = m.G1
	if c7 == 0 {
		goto aZ
	}
	K = aK
	bl = aJ
a0:
	c8 = m.G1
	if c8 == 0 {
		goto a1
	}
	L = bl
	aL = aF
a2:
	c9 = m.G1
	if c9 == 0 {
		goto a3
	}
a4:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(aG == 1) != 0 {
		goto a5
	}
	bn = L
a6:
	ab = bn
i:
	de = m.G1
	if de == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	do = m.G1
	if do == 1 {
		h = r
		i = Z
		j = c
		k = x
		l = F
		n = y
		o = 0
		goto a
	}
	aN = ac
	goto J
aP:
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ - 12
	cR = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cR)))
	cS = *(*int32)(unsafe.Add(a, uint32(aE)))
	cT = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	J = cS
	bg = cU
	aF = cT
	goto aQ
m:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = br
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = bo
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = bq
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 12
	ac = 0
	goto c
aR:
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY - 4
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	aG = c1
	goto aS
aT:
	aa = bg
	goto aU
aV:
	if aa != 0 {
		K = J
		bl = aa
		goto a0
	}
	bh = J >> 31
	aH = J>>1 ^ bh - bh
	bi = base.B2i32(1073741823 < uint32(aH))
	if bi != 0 {
		aI = aH
		aJ = bi
		goto aW
	}
	bj = 1
	ac = aH<<(uint(bj)%32) | bj
	goto c
aX:
	m.StepsLeft = b - 1
	c5 = Fn3268(m, 1073741824)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		bo = aI
		bp = aJ
		bq = aF
		br = 0
		goto m
	}
	aK = c5
	goto aY
aZ:
	ac = aK
	goto c
a1:
	L = 2
	aL = base.B2i32(K == 0)
	goto a2
a3:
	if aL != 0 {
		ab = L
		goto i
	}
	if K&2 != 0 {
		ab = L
		goto i
	}
	da = *(*int32)(unsafe.Add(a, uint32(K)))
	if da&31 != 10 {
		ab = L
		goto i
	}
	goto a4
a5:
	m.StepsLeft = b - 1
	dc = Fn3338(m, K)
	a = m.M
	b = m.StepsLeft
	bm = 1
	dd = m.G1
	if dd == bm {
		bo = K
		bp = L
		bq = aL
		br = bm
		goto m
	}
	bn = dc
	goto a6
a7:
	ac = ab
	goto c
L:
	dr = *(*int32)(unsafe.Add(a, _consts[55]))
	ae = dr
	goto M
N:
	bs = 0
	m.StepsLeft = b - 1
	dt = Fn8624(m, r, ae, bs, bs)
	a = m.M
	b = m.StepsLeft
	bt = 1
	du = m.G1
	if du == bt {
		h = r
		i = ae
		j = c
		k = R
		l = F
		n = y
		o = bt
		goto a
	}
	bu = dt
	goto O
P:
	bw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aO = base.B2i32(bw&1 == 0)
	v = bw
	goto Q
R:
	if aO == 0 {
		goto a8
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1)))
	aP = dx & 32
	if aP != 0 {
		d = c
		aU = v
		aV = aP
		goto j
	}
	by = aP
a9:
	dy = *(*int32)(unsafe.Add(a, uint32(c+4)))
	S = dy
	aQ = by
	goto S
a8:
	bx = base.B2i32(v < 0)
	if v < 0 {
		by = bx
		goto a9
	}
	d = c
	aU = v
	aV = bx
	goto j
T:
	bz = 0
	dA = m.G1
	if dA == 2 {
		goto ba
	}
	T = v
	bB = bz
bb:
	dH = m.G1
	if dH == 2 {
		goto bc
	}
	aR = bz
bd:
	dO = m.G1
	if dO != 0 {
		goto be
	}
	af = base.B2i32(T&1 == 0)
bf:
	dP = m.G1
	if dP == 0 {
		goto bg
	}
	aS = T
	ag = af
bh:
	dQ = m.G1
	bH = 0
	if base.B2i32(dQ == bH)|base.B2i32(aR == bH) != 0 {
		goto bi
	}
	aT = aS
bj:
	dT = m.G1
	if dT == 0 {
		goto bk
	}
	ah = aT
	bI = ag
bl:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(aR == 1) != 0 {
		goto bm
	}
	bK = ah
bn:
	dX = m.G1
	if dX == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d7 = m.G1
	if d7 == 1 {
		h = S
		i = v
		j = c
		k = u
		l = aQ
		n = y
		o = 2
		goto a
	}
	aj = ai
	goto U
ba:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 8
	dE = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(dE)))
	dF = *(*int32)(unsafe.Add(a, uint32(bA)))
	dG = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	T = dF
	bB = dG
	goto bb
n:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bN
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bL
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = bM
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 8
	ai = 0
	goto d
bc:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aR = dN
	goto bd
be:
	af = bB
	goto bf
bg:
	if af != 0 {
		ah = T
		bI = af
		goto bl
	}
	bC = 0
	bD = T >> 1
	bE = bC - bD
	bF = base.B2i32(bD == -1073741824)
	if bF != bC {
		aS = bF
		ag = bE
		goto bh
	}
	bG = 1
	ai = bE<<(uint(bG)%32) | bG
	goto d
bi:
	m.StepsLeft = b - 1
	dR = Fn3268(m, ag)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		bL = aS
		bM = ag
		bN = 0
		goto n
	}
	aT = dR
	goto bj
bk:
	ai = aT
	goto d
bm:
	m.StepsLeft = b - 1
	dV = Fn3307(m, ah)
	a = m.M
	b = m.StepsLeft
	bJ = 1
	dW = m.G1
	if dW == bJ {
		bL = ah
		bM = bI
		bN = bJ
		goto n
	}
	bK = dV
	goto bn
bo:
	ai = bK
	goto d
V:
	d9 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ak = d9
	goto W
X:
	m.StepsLeft = b - 1
	eb = Fn6869(m, S, aj, ak)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		h = S
		i = aj
		j = c
		k = u
		l = ak
		n = y
		o = 3
		goto a
	}
	bP = eb
	goto Y
Z:
	U = d
	V = d
	s = base.B2i32(u == 1)
	goto aa
ab:
	bQ = ee
	goto ac
ad:
	ef = m.G1
	if base.B2i32(ef == 0)|base.B2i32(g == 4) != 0 {
		goto bp
	}
	aW = U
bq:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(g == 5) != 0 {
		goto br
	}
	bR = V
bs:
	f = aW
	e = bR
	goto ae
bp:
	m.StepsLeft = b - 1
	eg = Fn6873(m, U, u)
	a = m.M
	b = m.StepsLeft
	eh = m.G1
	if eh == 1 {
		h = d
		i = U
		j = c
		k = u
		l = V
		n = s
		o = 4
		goto a
	}
	aW = eg
	goto bq
br:
	m.StepsLeft = b - 1
	ej = Fn6870(m, d, u)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		h = d
		i = aW
		j = c
		k = u
		l = V
		n = s
		o = 5
		goto a
	}
	bR = ej
	goto bs
af:
	aX = u
	goto ag
ah:
	if aX == 0 {
		goto bt
	}
	eo = base.B2i32(f == 0)
	if f == 0 {
		aY = eo
		goto o
	}
	bT = f & 2
	if bT != 0 {
		aY = bT
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	bV = base.B2i32(bU&31 == 10)
	if bU&31 == 10 {
		am = bV
		goto k
	}
	aY = bV
o:
	aZ = aY
	goto ai
bt:
	en = base.B2i32(e&1 == 0)
	if e&1 == 0 {
		am = en
		goto k
	}
	bS = base.B2i32(f != e)
	if f != e {
		ao = bS
		goto h
	}
	w = c
	z = f
	A = c
	B = bS
	C = e
	D = s
	goto b
aj:
	m.StepsLeft = b - 1
	eq = Fn3122(m, f, e)
	a = m.M
	b = m.StepsLeft
	er = m.G1
	if er == 1 {
		h = d
		i = f
		j = c
		k = aZ
		l = e
		n = s
		o = 6
		goto a
	}
	al = eq
	goto ak
al:
	bW = base.B2i32(al == 0)
	if al == 0 {
		ao = bW
		goto h
	}
	w = c
	z = f
	A = c
	B = bW
	C = e
	D = s
	goto b
am:
	m.StepsLeft = b - 1
	eu = Fn5952(m, f, e)
	a = m.M
	b = m.StepsLeft
	ev = m.G1
	if ev == 1 {
		h = d
		i = f
		j = c
		k = am
		l = e
		n = s
		o = 7
		goto a
	}
	an = eu
	goto an
ao:
	bX = base.B2i32(an&-3 == 0)
	if an&-3 == 0 {
		ao = bX
		goto h
	}
	w = c
	z = f
	A = c
	B = bX
	C = e
	D = s
	goto b
ap:
	p = t + 12
	q = t + 8
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn6910(m, f, e, p, q)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		h = d
		i = f
		j = c
		k = p
		l = e
		n = q
		o = 8
		goto a
	}
	goto as
at:
	ap = f
	goto au
av:
	if ap != 0 {
		ce = ap
		H = c
		goto aJ
	}
	eC = *(*int32)(unsafe.Add(a, uint32(t)+12))
	aq = d + 12
	ar = eC
	goto aw
ax:
	bY = 0
	eE = m.G1
	if eE == 2 {
		goto bu
	}
	W = ar
	b0 = bY
bv:
	eL = m.G1
	if eL == 2 {
		goto bw
	}
	a0 = bY
bx:
	eS = m.G1
	if eS != 0 {
		goto by
	}
	as = base.B2i32(W&1 == 0)
bz:
	eT = m.G1
	if eT == 0 {
		goto bA
	}
	a1 = W
	at = as
bB:
	eU = m.G1
	b6 = 0
	if base.B2i32(eU == b6)|base.B2i32(a0 == b6) != 0 {
		goto bC
	}
	a2 = a1
bD:
	eX = m.G1
	if eX == 0 {
		goto bE
	}
	au = a2
	b7 = at
bF:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(a0 == 1) != 0 {
		goto bG
	}
	b9 = au
bH:
	e1 = m.G1
	if e1 == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	fb = m.G1
	if fb == 1 {
		h = d
		i = aq
		j = ar
		k = p
		l = e
		n = q
		o = 9
		goto a
	}
	G = av
	goto ay
bu:
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH - 8
	eI = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eJ = *(*int32)(unsafe.Add(a, uint32(bZ)))
	eK = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	W = eJ
	b0 = eK
	goto bv
p:
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = cc
	e4 = m.G2
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e6 + 4
	e7 = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = ca
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = cb
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 8
	av = 0
	goto e
bw:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	a0 = eR
	goto bx
by:
	as = b0
	goto bz
bA:
	if as != 0 {
		au = W
		b7 = as
		goto bF
	}
	b1 = 0
	b2 = W >> 1
	b3 = b1 - b2
	b4 = base.B2i32(b2 == -1073741824)
	if b4 != b1 {
		a1 = b4
		at = b3
		goto bB
	}
	b5 = 1
	av = b3<<(uint(b5)%32) | b5
	goto e
bC:
	m.StepsLeft = b - 1
	eV = Fn3268(m, at)
	a = m.M
	b = m.StepsLeft
	eW = m.G1
	if eW == 1 {
		ca = a1
		cb = at
		cc = 0
		goto p
	}
	a2 = eV
	goto bD
bE:
	av = a2
	goto e
bG:
	m.StepsLeft = b - 1
	eZ = Fn3307(m, au)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	e0 = m.G1
	if e0 == b8 {
		ca = au
		cb = b7
		cc = b8
		goto p
	}
	b9 = eZ
	goto bH
bI:
	av = b9
	goto e
az:
	*(*int32)(unsafe.Add(a, uint32(aq))) = G
	aw = base.B2i32(G == 0)
	goto aA
aB:
	if aw != 0 {
		ax = aw
		goto l
	}
	a3 = G & 3
	if a3 != 0 {
		ax = a3
		goto l
	}
	a4 = a3
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn4466(m, d, G)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == 1 {
		h = d
		i = a4
		j = G
		k = p
		l = e
		n = q
		o = 10
		goto a
	}
	goto aE
aF:
	N = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = N
	if N == 0 {
		w = d
		z = ax
		A = N
		B = p
		C = e
		D = q
		goto b
	}
	a5 = N & 3
	if a5 != 0 {
		w = d
		z = a5
		A = N
		B = p
		C = e
		D = q
		goto b
	}
	ay = a5
	X = N
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn4466(m, d, X)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		h = d
		i = ay
		j = X
		k = p
		l = e
		n = q
		o = 11
		goto a
	}
	goto aI
aK:
	if H == 0 {
		goto q
	}
	if H&3 != 0 {
		goto q
	}
	Y = H + 4
f:
	fl = *(*int32)(unsafe.Add(a, uint32(t)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fn = *(*int32)(unsafe.Add(a, uint32(Y)))
	az = fn
	aA = fl
	aB = fm
	goto aL
q:
	switch H {
	case 0:
		Y = 18723972
		goto f
	default:
	case 2:
		goto bJ
	case 6:
		goto bK
	}
	if H&1 != 0 {
		goto bL
	}
	cf = 18725468
bM:
	Y = cf
	goto f
bK:
	Y = 18723968
	goto f
bJ:
	Y = 18723964
	goto f
bL:
	cf = 18723900
	goto bM
aM:
	m.StepsLeft = b - 1
	fp = Fn6869(m, az, aA, aB)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		h = az
		i = aA
		j = aB
		k = p
		l = e
		n = q
		o = 12
		goto a
	}
	cg = fp
	goto aN
aO:
	m.G0 = t + 16
	m.StepsLeft = b
	return w
B:
	cm = 1
	m.StepsLeft = b - 1
	Fn8600(m, a6, 0, cm)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == cm {
		h = a6
		i = ch
		j = ci
		k = cj
		l = ck
		n = cl
		o = 13
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6927(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, cL, cM, cN, cO, cP, r, cQ, cR, cS, cT, cU, cV, d, g, V int32
	var bw, bx, f, cW, cX, cY, cZ, c0, c1, c2, h, c3, c4, by, W, x int32
	var c5, bz, aT, aU, y, X, c6, bA, aV, c7, bB, c8, c9, da, bC, z int32
	var db, aW, dc, dd, aX, de, aY, df, bD, c, Y, e, dg, dh, bE, bF int32
	var di, dj, Z, dk, dl, bG, dm, aa, dn, do, bH, bI, bJ, aZ, dp, ab int32
	var dq, dr, bK, bL, a0, p, ds, dt, ac, du, dv, dw, ad, dx, dy, a1 int32
	var bM, a2, dz, a3, bN, A, dA, dB, bO, bP, ae, dC, a4, a5, bQ, dD int32
	var a6, bR, bS, dE, bT, bU, bV, a7, a8, bW, dF, bX, B, s, C, D int32
	var E, F, dG, dH, dI, t, G, H, I, dJ, dK, dL, af, ag, J, ah int32
	var dM, dN, ai, dO, dP, dQ, a9, aj, ak, K, al, dR, dS, am, dT, dU int32
	var dV, bY, ba, an, ao, ap, aq, dW, dX, ar, dY, dZ, d0, bb, L, as int32
	var at, au, d1, d2, av, d3, d4, d5, bZ, bc, aw, ax, ay, az, d6, d7 int32
	var aA, d8, d9, ea, aB, aC, aD, aE, aF, eb, b0, ec, ed, ee, ef, eg int32
	var eh, ei, b1, ej, ek, el, em, en, eo, ep, b2, eq, er, bd, es, b3 int32
	var b4, et, eu, ev, ew, ex, ey, ez, b5, eA, eB, eC, eD, eE, eF, eG int32
	var N, u, O, P, Q, eH, b6, eI, eJ, eK, eL, eM, b7, eN, eO, R int32
	var b8, eP, eQ, eR, eS, eT, eU, eV, be, eW, aG, eX, b9, ca, cb, cc int32
	var cd, bf, aH, eY, ce, eZ, e0, bg, e1, aI, cf, e2, e3, cg, e4, ch int32
	var e5, ci, cj, ck, e6, e7, e8, e9, fa, fb, cl, fc, fd, fe, aJ, ff int32
	var bh, fg, cm, fh, fi, fj, fk, fl, cn, fm, fn, S, co, fo, fp, fq int32
	var fr, fs, ft, fu, bi, fv, aK, fw, cp, cq, cr, cs, ct, bj, aL, fx int32
	var cu, fy, fz, bk, fA, aM, cv, fB, fC, cw, fD, cx, fE, cy, cz, cA int32
	var fF, fG, fH, fI, fJ, fK, cB, fL, fM, fN, aN, fO, cC, q, T, bl int32
	var U, aO, fP, fQ, aP, fR, fS, fT, fU, fV, fW, bm, fX, fY, fZ, aQ int32
	var bn, aR, f0, f1, f2, f3, f4, f5, f6, bo, f7, cD, f8, f9, ga, cE int32
	var gb, gc, cF, gd, ge, gf, gg, gh, gi, bp, gj, gk, gl, cG, gm, cH int32
	var gn, gp, bq, gq, gr, gs, gt, gu, gv, br, gw, gx, gy, aS, bs, bt int32
	var gz, gA, gB, gC, gD, gE, gF, bu, gG, cI, gH, gI, gJ, cJ, gK, gL int32
	var cK, gM, gN, gO, gP, gQ, gR, bv, gS, gT, gU, gV, gW, i, j, k int32
	var l, n, o, gX, gY, gZ, g0, g1, g2, v, g3, g4, g5 int32
	_, _ = ga, gJ
	w = 0
	cL = m.G1
	if cL == 2 {
		goto y
	}
	d = l0
	g = l1
	V = w
	bw = w
	bx = w
	f = w
z:
	cW = m.G1
	if cW == 2 {
		goto A
	}
	h = w
B:
	c3 = m.G1
	if c3 == 0 {
		goto C
	}
	W = bw
	x = bx
D:
	c5 = m.G1
	if c5 == 0 {
		goto E
	}
	y = V
	X = W
F:
	c6 = m.G1
	if X != 0 {
		goto G
	}
	bA = 1
H:
	aV = 0
	c7 = m.G1
	if base.B2i32(c7 == aV)|base.B2i32(h == aV) != 0 {
		goto I
	}
	bB = aV
J:
	if bB != 0 {
		goto K
	}
L:
	c9 = m.G1
	if c9 == 0 {
		goto M
	}
	c = g
	Y = y
	e = X
N:
	dg = m.G1
	if dg == 0 {
		goto O
	}
	Z = Y
P:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(h == 1) != 0 {
		goto Q
	}
	aa = Z
R:
	dn = m.G1
	if dn == 0 {
		goto S
	}
	bJ = aa
T:
	aZ = bJ
h:
	dp = m.G1
	if dp != 0 {
		goto U
	}
	ab = c & 1
V:
	dq = m.G1
	if dq == 0 {
		goto W
	}
	a0 = ab
	p = f
X:
	ds = m.G1
	if ds == 0 {
		goto Y
	}
	ac = a0
Z:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(h == 2) != 0 {
		goto aa
	}
	ad = ac
ab:
	dx = m.G1
	if dx == 0 {
		goto ac
	}
	bM = ad
ad:
	a2 = bM
ae:
	dz = m.G1
	if dz == 0 {
		goto af
	}
	bN = a2
	A = p
ag:
	dA = m.G1
	if dA == 0 {
		goto ah
	}
	bP = bN
	ae = A
ai:
	dC = m.G1
	if dC == 0 {
		goto aj
	}
	C = c
	D = bP
	E = e
	F = ae
e:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(h == 3) != 0 {
		goto ak
	}
al:
	dI = m.G1
	if dI == 0 {
		goto am
	}
	t = C
	G = D
	H = E
	I = F
f:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(h == 4) != 0 {
		goto an
	}
ao:
	dL = m.G1
	if dL == 0 {
		goto ap
	}
	af = t
	ag = G
	J = H
	ah = I
i:
	dM = m.G1
	if dM == 0 {
		goto aq
	}
	ai = d
ar:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(h == 5) != 0 {
		goto as
	}
at:
	dQ = m.G1
	if dQ == 0 {
		goto au
	}
	a9 = ai
	aj = af
	ak = ag
	K = J
	al = ah
j:
	dR = m.G1
	if dR == 0 {
		goto av
	}
	am = a9
aw:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(h == 6) != 0 {
		goto ax
	}
	bY = am
ay:
	ba = bY
	an = aj
	ao = ak
	ap = K
	aq = al
k:
	dW = m.G1
	if dW == 0 {
		goto az
	}
	ar = ba
aA:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(h == 7) != 0 {
		goto aB
	}
aC:
	d0 = m.G1
	if d0 == 0 {
		goto aD
	}
	bb = ar
	L = an
	as = ao
	at = ap
	au = aq
l:
	d1 = m.G1
	if d1 == 0 {
		goto aE
	}
	av = bb
aF:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(h == 8) != 0 {
		goto aG
	}
	bZ = av
aH:
	bc = bZ
	aw = L
	ax = as
	ay = at
	az = au
m:
	d6 = m.G1
	if d6 == 0 {
		goto aI
	}
	aA = bc
aJ:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(h == 9) != 0 {
		goto aK
	}
aL:
	ea = m.G1
	if ea == 0 {
		goto aM
	}
	aB = aA
	aC = aw
	aD = ax
	aE = ay
	aF = az
n:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(h == 10) != 0 {
		goto aN
	}
aO:
	eG = m.G1
	if eG == 0 {
		goto aP
	}
	N = aB
	u = aC
	O = aD
	P = aE
	Q = aF
o:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(h == 11) != 0 {
		goto aQ
	}
	bh = P
aR:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(h == 12) != 0 {
		goto aS
	}
	cC = u
aT:
	q = N
	T = cC
	bl = O
	U = bh
	aO = Q
p:
	fP = m.G1
	if fP == 0 {
		goto aU
	}
	aP = bl
aV:
	fR = m.G1
	if base.B2i32(fR == 0)|base.B2i32(h == 13) != 0 {
		goto aW
	}
	cH = U
aX:
	gn = m.G1
	if gn == 0 {
		goto aY
	}
	bq = cH
aZ:
	gq = m.G1
	if base.B2i32(gq == 0)|base.B2i32(h == 14) != 0 {
		goto a0
	}
a1:
	gW = m.G1
	if gW == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 24
	cP = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(r)))
	cR = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(r)+4))
	d = cQ
	g = cV
	V = cR
	bw = cS
	bx = cT
	f = cU
	goto z
a:
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gY))) = o
	gZ = m.G2
	g0 = m.G2
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = g1 + 4
	g2 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	g3 = m.G2
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g3))) = g5 + 24
	m.StepsLeft = b
	return 0
A:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	h = c2
	goto B
C:
	c4 = m.G0
	by = c4 - 16
	m.G0 = by
	W = base.B2i32(d == 0)
	x = by
	goto D
E:
	if W != 0 {
		C = g
		D = V
		E = W
		F = f
		goto e
	}
	bz = d & 3
	if bz != 0 {
		C = g
		D = V
		E = bz
		F = f
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = aT & 2048
	if aU != 0 {
		C = g
		D = aU
		E = aT
		F = f
		goto e
	}
	y = aU
	X = base.B2i32(aT&16415 != 16389)
	goto F
G:
	bA = c6
	goto H
I:
	bB = bA
	goto J
K:
	m.StepsLeft = b - 1
	Fn7563(m, d)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		i = d
		j = g
		k = y
		l = X
		n = f
		o = 0
		goto a
	}
	goto L
M:
	da = base.B2i32(g == 0)
	if g == 0 {
		t = g
		G = y
		H = da
		I = f
		goto f
	}
	bC = g & 3
	if bC != 0 {
		t = g
		G = y
		H = bC
		I = f
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	db = base.B2i32(z&31 != 7)
	if z&31 != 7 {
		t = g
		G = db
		H = z
		I = f
		goto f
	}
	if z&8192 == 0 {
		goto a3
	}
	aX = int32(uint32(z)>>15) & 127
	de = base.B2i32(aX != 2)
	if aX != 2 {
		af = g
		ag = de
		J = aX
		ah = f
		goto i
	}
	aY = g + 12
a4:
	df = *(*int32)(unsafe.Add(a, uint32(aY+4)))
	bD = *(*int32)(unsafe.Add(a, uint32(aY)))
	c = df
	Y = bD & 1
	e = bD
	goto N
a3:
	aW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	dc = base.B2i32(aW != 2)
	if aW != 2 {
		af = g
		ag = dc
		J = aW
		ah = f
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(g+20)))
	aY = dd
	goto a4
O:
	if Y != 0 {
		aZ = Y
		goto h
	}
	dh = base.B2i32(e == 0)
	if e == 0 {
		a9 = d
		aj = c
		ak = dh
		K = e
		al = f
		goto j
	}
	bE = e & 2
	if bE != 0 {
		a9 = d
		aj = c
		ak = bE
		K = e
		al = f
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	di = base.B2i32(bF&31 == 10)
	if bF&31 == 10 {
		aZ = di
		goto h
	}
	dj = *(*int32)(unsafe.Add(a, _consts[56]))
	Z = dj
	goto P
Q:
	m.StepsLeft = b - 1
	dl = Fn6074(m, e, Z)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dm = m.G1
	if dm == bG {
		i = d
		j = c
		k = Z
		l = e
		n = f
		o = bG
		goto a
	}
	aa = dl
	goto R
S:
	do = base.B2i32(aa == 0)
	if aa == 0 {
		ba = d
		an = c
		ao = do
		ap = e
		aq = f
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	bI = base.B2i32(bH&31 != 10)
	if bH&31 != 10 {
		ba = d
		an = c
		ao = bI
		ap = e
		aq = f
		goto k
	}
	bJ = bI
	goto T
U:
	ab = aZ
	goto V
W:
	if ab != 0 {
		bN = ab
		A = f
		goto ag
	}
	dr = base.B2i32(c == 0)
	if c == 0 {
		bb = d
		L = c
		as = dr
		at = e
		au = f
		goto l
	}
	bK = c & 2
	if bK != 0 {
		bb = d
		L = c
		as = bK
		at = e
		au = f
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	a0 = bL
	p = base.B2i32(bL&31 == 10)
	goto X
Y:
	if p != 0 {
		a2 = a0
		goto ae
	}
	dt = *(*int32)(unsafe.Add(a, _consts[56]))
	ac = dt
	goto Z
aa:
	m.StepsLeft = b - 1
	dv = Fn6074(m, c, ac)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		i = d
		j = c
		k = ac
		l = e
		n = p
		o = 2
		goto a
	}
	ad = dv
	goto ab
ac:
	dy = base.B2i32(ad == 0)
	if ad == 0 {
		bc = d
		aw = c
		ax = dy
		ay = e
		az = p
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1&31 != 10 {
		bc = d
		aw = c
		ax = a1
		ay = e
		az = p
		goto m
	}
	bM = a1
	goto ad
af:
	a3 = a2 & 8192
	if a3 != 0 {
		bP = a3
		ae = p
		goto ai
	}
	N = d
	u = c
	O = a3
	P = e
	Q = p
	goto o
ah:
	dB = base.B2i32(c < 0)
	if c < 0 {
		N = d
		u = c
		O = dB
		P = e
		Q = A
		goto o
	}
	bO = base.B2i32(c != 1)
	if c != 1 {
		q = d
		T = c
		bl = bO
		U = e
		aO = A
		goto p
	}
	aB = d
	aC = c
	aD = bO
	aE = e
	aF = A
	goto n
aj:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4&16384 == 0 {
		goto a5
	}
	a6 = 1
	bR = a4 & 16744448
	if bR == 0 {
		B = a6
		goto b
	}
	bS = c + 12
	dE = *(*int32)(unsafe.Add(a, uint32(bS)))
	if dE == 0 {
		goto a6
	}
	s = 0
g:
	if s != 0 {
		aB = d
		aC = c
		aD = s
		aE = e
		aF = ae
		goto n
	}
	q = d
	T = c
	bl = s
	U = e
	aO = ae
	goto p
b:
	s = B
	goto g
q:
	B = 1
	goto b
r:
	a8 = a7<<2 + bV - 4
	bW = a7
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(a8)))
	if dF != 0 {
		goto a8
	}
	bX = bW - 1
	if bX != 0 {
		a8 = a8 - 4
		bW = bX
		goto a7
	}
	goto q
a6:
	if bR == 32768 {
		B = a6
		goto b
	}
	bU = int32(uint32(a4)>>15) & 511
	if bU == 0 {
		B = a6
		goto b
	}
	bV = bS
	a7 = bU
	goto r
a9:
	bT = 1
	if a5 != bT {
		bV = bQ
		a7 = a5
		goto r
	}
	B = bT
	goto b
a5:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if a5 == 0 {
		goto q
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c+16)))
	dD = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if dD == 0 {
		goto a9
	}
	s = 0
	goto g
a8:
	s = 0
	goto g
ak:
	m.StepsLeft = b - 1
	Fn4102(m, d)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		i = d
		j = C
		k = D
		l = E
		n = F
		o = 3
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	m.StepsLeft = b - 1
	Fn3995(m, t, 7)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		i = d
		j = t
		k = G
		l = H
		n = I
		o = 4
		goto a
	}
	goto ao
ap:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(x))) = J
	dN = *(*int32)(unsafe.Add(a, _consts[52]))
	ai = dN
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3992(m, ai, 16894032, x)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		i = ai
		j = af
		k = ag
		l = J
		n = ah
		o = 5
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dS = *(*int32)(unsafe.Add(a, _consts[56]))
	am = dS
	goto aw
ax:
	m.StepsLeft = b - 1
	dU = Fn6074(m, K, am)
	a = m.M
	b = m.StepsLeft
	dV = m.G1
	if dV == 1 {
		i = am
		j = aj
		k = ak
		l = K
		n = al
		o = 6
		goto a
	}
	bY = dU
	goto ay
az:
	dX = *(*int32)(unsafe.Add(a, _consts[57]))
	ar = dX
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn3992(m, ar, 16829205, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		i = ar
		j = an
		k = ao
		l = ap
		n = aq
		o = 7
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	d2 = *(*int32)(unsafe.Add(a, _consts[56]))
	av = d2
	goto aF
aG:
	m.StepsLeft = b - 1
	d4 = Fn6074(m, L, av)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		i = av
		j = L
		k = as
		l = at
		n = au
		o = 8
		goto a
	}
	bZ = d4
	goto aH
aI:
	d7 = *(*int32)(unsafe.Add(a, _consts[57]))
	aA = d7
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn3992(m, aA, 16829205, 0)
	a = m.M
	b = m.StepsLeft
	d9 = m.G1
	if d9 == 1 {
		i = aA
		j = aw
		k = ax
		l = ay
		n = az
		o = 9
		goto a
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	b0 = 0
	ec = m.G1
	if ec == 2 {
		goto ba
	}
	b1 = b0
bb:
	ej = m.G1
	if ej == 2 {
		goto bc
	}
	b2 = b0
bd:
	eq = m.G1
	if eq == 0 {
		goto be
	}
	bd = b1
bf:
	es = m.G1
	b3 = 0
	if base.B2i32(es == b3)|base.B2i32(b2 == b3) != 0 {
		goto bg
	}
bh:
	eu = m.G1
	if eu == 0 {
		goto bi
	}
bj:
	eF = m.G1
	if eF == 1 {
		i = aB
		j = aC
		k = aD
		l = aE
		n = aF
		o = 10
		goto a
	}
	goto aO
ba:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	b1 = ei
	goto bb
bk:
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(ew))) = b4
	ex = m.G2
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	b5 = 4
	*(*int32)(unsafe.Add(a, uint32(ex))) = ez + b5
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = bd
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + b5
	goto bj
bc:
	ek = m.G2
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(ek))) = em - 4
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	b2 = ep
	goto bd
be:
	er = *(*int32)(unsafe.Add(a, _consts[58]))
	bd = er
	goto bf
bg:
	b4 = 0
	m.StepsLeft = b - 1
	Fn3992(m, bd, 16950635, b4)
	a = m.M
	b = m.StepsLeft
	et = m.G1
	if et == 1 {
		goto bk
	}
	goto bh
bi:
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	b6 = 0
	eI = m.G1
	if eI == 2 {
		goto bl
	}
	R = P
	b8 = b6
bm:
	eP = m.G1
	if eP == 2 {
		goto bn
	}
	be = b6
bo:
	eW = m.G1
	if eW != 0 {
		goto bp
	}
	aG = base.B2i32(R&1 == 0)
bq:
	eX = m.G1
	if eX == 0 {
		goto br
	}
	bf = R
	aH = aG
bs:
	eY = m.G1
	ce = 0
	if base.B2i32(eY == ce)|base.B2i32(be == ce) != 0 {
		goto bt
	}
	bg = bf
bu:
	e1 = m.G1
	if e1 == 0 {
		goto bv
	}
	aI = bg
	cf = aH
bw:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(be == 1) != 0 {
		goto bx
	}
	ch = aI
by:
	e5 = m.G1
	if e5 == 0 {
		goto bz
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ff = m.G1
	if ff == 1 {
		i = N
		j = u
		k = O
		l = P
		n = Q
		o = 11
		goto a
	}
	bh = aJ
	goto aR
bl:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 8
	eM = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = *(*int32)(unsafe.Add(a, uint32(b7)))
	eO = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	R = eN
	b8 = eO
	goto bm
s:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = ck
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = ci
	*(*int32)(unsafe.Add(a, uint32(cl)+4)) = cj
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 8
	aJ = 0
	goto c
bn:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 4
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	be = eV
	goto bo
bp:
	aG = b8
	goto bq
br:
	if aG != 0 {
		aI = R
		cf = aG
		goto bw
	}
	b9 = 0
	ca = R >> 1
	cb = b9 - ca
	cc = base.B2i32(ca == -1073741824)
	if cc != b9 {
		bf = cc
		aH = cb
		goto bs
	}
	cd = 1
	aJ = cb<<(uint(cd)%32) | cd
	goto c
bt:
	m.StepsLeft = b - 1
	eZ = Fn3268(m, aH)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		ci = bf
		cj = aH
		ck = 0
		goto s
	}
	bg = eZ
	goto bu
bv:
	aJ = bg
	goto c
bx:
	m.StepsLeft = b - 1
	e3 = Fn3307(m, aI)
	a = m.M
	b = m.StepsLeft
	cg = 1
	e4 = m.G1
	if e4 == cg {
		ci = aI
		cj = cf
		ck = cg
		goto s
	}
	ch = e3
	goto by
bz:
	aJ = ch
	goto c
aS:
	cm = 0
	fh = m.G1
	if fh == 2 {
		goto bA
	}
	S = u
	co = cm
bB:
	fo = m.G1
	if fo == 2 {
		goto bC
	}
	bi = cm
bD:
	fv = m.G1
	if fv != 0 {
		goto bE
	}
	aK = base.B2i32(S&1 == 0)
bF:
	fw = m.G1
	if fw == 0 {
		goto bG
	}
	bj = S
	aL = aK
bH:
	fx = m.G1
	cu = 0
	if base.B2i32(fx == cu)|base.B2i32(bi == cu) != 0 {
		goto bI
	}
	bk = bj
bJ:
	fA = m.G1
	if fA == 0 {
		goto bK
	}
	aM = bk
	cv = aL
bL:
	fB = m.G1
	if base.B2i32(fB == 0)|base.B2i32(bi == 1) != 0 {
		goto bM
	}
	cx = aM
bN:
	fE = m.G1
	if fE == 0 {
		goto bO
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	fO = m.G1
	if fO == 1 {
		i = N
		j = u
		k = O
		l = bh
		n = Q
		o = 12
		goto a
	}
	cC = aN
	goto aT
bA:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 8
	fl = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(cn)))
	fn = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	S = fm
	co = fn
	goto bB
t:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = cA
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cy
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = cz
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 8
	aN = 0
	goto d
bC:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	bi = fu
	goto bD
bE:
	aK = co
	goto bF
bG:
	if aK != 0 {
		aM = S
		cv = aK
		goto bL
	}
	cp = 0
	cq = S >> 1
	cr = cp - cq
	cs = base.B2i32(cq == -1073741824)
	if cs != cp {
		bj = cs
		aL = cr
		goto bH
	}
	ct = 1
	aN = cr<<(uint(ct)%32) | ct
	goto d
bI:
	m.StepsLeft = b - 1
	fy = Fn3268(m, aL)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		cy = bj
		cz = aL
		cA = 0
		goto t
	}
	bk = fy
	goto bJ
bK:
	aN = bk
	goto d
bM:
	m.StepsLeft = b - 1
	fC = Fn3307(m, aM)
	a = m.M
	b = m.StepsLeft
	cw = 1
	fD = m.G1
	if fD == cw {
		cy = aM
		cz = cv
		cA = cw
		goto t
	}
	cx = fC
	goto bN
bO:
	aN = cx
	goto d
aU:
	fQ = *(*int32)(unsafe.Add(a, _consts[59]))
	aP = fQ
	goto aV
aW:
	fS = m.G1
	if fS == 2 {
		goto bP
	}
	aQ = q
	bn = aP
	aR = U
bQ:
	f0 = m.G1
	if f0 == 2 {
		goto bR
	}
	bo = 0
bS:
	f7 = m.G1
	cD = 0
	if base.B2i32(f7 == cD)|base.B2i32(bo == cD) != 0 {
		goto bT
	}
bU:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(bo == 1) != 0 {
		goto bV
	}
bW:
	gc = m.G1
	if gc == 0 {
		goto bX
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	gm = m.G1
	if gm == 1 {
		i = q
		j = T
		k = aP
		l = U
		n = aO
		o = 13
		goto a
	}
	cH = cG
	goto aX
bP:
	fT = m.G2
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fT))) = fV - 12
	fW = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(fW)))
	fX = *(*int32)(unsafe.Add(a, uint32(bm)))
	fY = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	fZ = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	aQ = fX
	bn = fY
	aR = fZ
	goto bQ
v:
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = cF
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh + 4
	gi = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = aQ
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = aR
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + 12
	cG = 0
	goto u
bR:
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 - 4
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	bo = f6
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn8497(m, aQ)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		cF = 0
		goto v
	}
	goto bU
bV:
	m.StepsLeft = b - 1
	ga = Fn8500(m, aQ, bn, aR)
	a = m.M
	b = m.StepsLeft
	cE = 1
	gb = m.G1
	if gb == cE {
		cF = cE
		goto v
	}
	goto bW
bX:
	cG = aR
	goto u
aY:
	gp = *(*int32)(unsafe.Add(a, _consts[60]))
	bq = gp
	goto aZ
a0:
	gr = m.G1
	if gr == 2 {
		goto bY
	}
	aS = q
	bs = bq
	bt = T
bZ:
	gz = m.G1
	if gz == 2 {
		goto b0
	}
	bu = 0
b1:
	gG = m.G1
	cI = 0
	if base.B2i32(gG == cI)|base.B2i32(bu == cI) != 0 {
		goto b2
	}
b3:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(bu == 1) != 0 {
		goto b4
	}
b5:
	gL = m.G1
	if gL == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	gV = m.G1
	if gV == 1 {
		i = q
		j = T
		k = aP
		l = bq
		n = aO
		o = 14
		goto a
	}
	goto a1
bY:
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu - 12
	gv = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = *(*int32)(unsafe.Add(a, uint32(br)))
	gx = *(*int32)(unsafe.Add(a, uint32(br)+4))
	gy = *(*int32)(unsafe.Add(a, uint32(br)+8))
	aS = gw
	bs = gx
	bt = gy
	goto bZ
x:
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = cK
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 4
	gR = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(gR)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = aS
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(bv)+8)) = bt
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 12
	goto w
b0:
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC - 4
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	bu = gF
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn8497(m, aS)
	a = m.M
	b = m.StepsLeft
	gH = m.G1
	if gH == 1 {
		cK = 0
		goto x
	}
	goto b3
b4:
	m.StepsLeft = b - 1
	gJ = Fn8500(m, aS, bs, bt)
	a = m.M
	b = m.StepsLeft
	cJ = 1
	gK = m.G1
	if gK == cJ {
		cK = cJ
		goto x
	}
	goto b5
a2:
	m.G0 = x + 16
	m.StepsLeft = b
	return q
}
func Fn6955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, dH, dI, dJ, dK, dL, v, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, g, d, B, C, a9, D, b1, b2, b3, b4, dW, dX, dY, dZ, d0 int32
	var d1, d2, h, d3, d4, ba, x, e, bb, d5, aq, b5, ar, as, d6, b6 int32
	var b7, at, d7, d8, d9, ea, eb, au, ec, ed, ee, ef, bc, b8, b9, ca int32
	var eg, eh, ei, ej, ek, el, em, cb, en, eo, bd, Y, ep, E, eq, er int32
	var es, et, eu, ev, cc, ew, ex, be, ey, cd, ez, bf, eA, av, bg, bh int32
	var bi, eB, ce, cf, eC, eD, eE, eF, eG, eH, eI, eJ, aw, eK, eL, eM int32
	var eN, eO, Z, t, eP, cg, ch, eQ, ax, bj, eR, eS, bk, eT, eU, ay int32
	var ci, cj, A, az, y, eV, ck, cl, aA, aB, eW, aa, eX, eY, eZ, e0 int32
	var e1, F, e2, e3, e4, e5, e6, e7, e8, bl, ab, bm, cm, cn, aC, aD int32
	var e9, fa, fb, fc, fd, fe, ff, aE, fg, fh, co, aF, aG, fi, fj, aH int32
	var fk, cp, cq, fl, fm, ac, fn, cr, aI, fo, cs, fp, ct, fq, P, fr int32
	var cu, fs, cv, bn, bo, ft, fu, fv, bp, fw, bq, br, bs, bt, bu, fx int32
	var fy, fz, fA, fB, fC, G, fD, fE, fF, cw, cx, fG, cy, cz, H, fH int32
	var aJ, aK, fI, fJ, fK, i, fL, ad, fM, aL, fN, cA, cB, cC, fO, aM int32
	var fP, cD, aN, fQ, fR, fS, fT, fU, aO, fV, fW, fX, fY, bv, cE, cF int32
	var cG, fZ, f0, f1, f2, f3, f4, f5, cH, f6, f7, bw, ae, f8, I, f9 int32
	var ga, gb, gc, gd, ge, cI, gf, gg, bx, gh, cJ, gi, by, gj, aP, bz int32
	var bA, bB, gk, cK, cL, gl, gm, gn, gp, gq, gr, gs, gt, aQ, gu, gv int32
	var gw, gx, gy, j, gz, cM, gA, Q, gB, J, gC, gD, gE, gF, cN, gG int32
	var gH, bC, gI, cO, gJ, bD, gK, gL, cP, R, gM, gN, cQ, gO, gP, cR int32
	var cS, bE, gQ, gR, bF, cT, gS, aR, aS, gT, gU, gV, c, gW, gX, gY int32
	var gZ, S, u, f, g0, g1, g2, g3, g4, g5, g6, g7, cU, g8, g9, z int32
	var ha, hb, af, bG, hc, hd, he, hf, ag, cV, bH, hg, hh, ah, bI, hi int32
	var hj, hk, hl, hm, cW, hn, ho, hp, hq, hr, hs, ht, hu, hv, bJ, hw int32
	var cX, cY, cZ, hx, aT, hy, aU, hz, c0, hA, hB, hC, hD, hE, c1, hF int32
	var hG, K, c2, hH, hI, hJ, hK, hL, hM, hN, c3, hO, hP, bK, hQ, hR int32
	var bL, hS, c4, c5, hT, hU, c6, c7, hV, hW, hX, hY, hZ, h0, h1, c8 int32
	var h2, h3, h4, c9, h5, L, h6, T, h7, h8, h9, ia, ib, aV, ic, da int32
	var id, ie, ig, ih, ii, db, ij, ik, N, U, il, im, in, io, ip, iq int32
	var ir, dc, is, dd, it, iu, de, iv, iw, ix, iy, iz, iA, iB, iC, df int32
	var iD, iE, iF, dg, iG, bM, iH, dh, bN, iI, di, dj, bO, V, iJ, W int32
	var iK, iL, iM, iN, aW, iO, iP, iQ, iR, iS, aX, iT, iU, iV, iW, bP int32
	var dk, dl, dm, iX, iY, iZ, i0, i1, i2, i3, dn, i4, i5, bQ, ai, i6 int32
	var O, i7, i8, i9, ja, jb, jc, do, jd, je, bR, jf, dp, jg, bS, jh int32
	var aY, bT, bU, bV, ji, dq, dr, jj, jk, jl, jm, jn, jo, jp, jq, aZ int32
	var jr, js, jt, ju, jv, ds, dt, a0, a1, aj, a2, a3, a4, a5, jw, a6 int32
	var ak, al, am, an, ao, ap, jx, jy, a7, jz, jA, jB, du, dv, bW, dw int32
	var dx, dy, dz, jC, bX, jD, dA, jE, jF, jG, jH, jI, dB, jJ, jK, bY int32
	var dC, jL, jM, jN, jO, jP, jQ, jR, dD, jS, jT, a8, jU, bZ, b0, jV int32
	var dE, jW, jX, jY, jZ, j0, j1, j2, j3, dF, j4, j5, j6, j7, j8, k int32
	var l, n, o, p, q, r, s, j9, ka, kb, kc, kd, ke, w, kf, kg int32
	var kh int32
	var dG, ki, kj int64
	X = 0
	dH = m.G1
	if dH == 2 {
		goto C
	}
	g = l0
	d = l1
	B = l2
	C = l3
	a9 = l4
	D = l5
	b1 = X
	b2 = X
	b3 = X
	b4 = X
D:
	dW = m.G1
	if dW == 2 {
		goto E
	}
	h = X
F:
	d3 = m.G1
	if d3 == 0 {
		goto G
	}
	x = b1
	e = b2
	bb = b3
H:
	d5 = m.G1
	if d5|bb == 0 {
		goto I
	}
	ar = bb
	as = b4
J:
	d6 = m.G1
	b6 = 0
	if base.B2i32(d6 == b6)|base.B2i32(h == b6) != 0 {
		goto K
	}
L:
	eO = m.G1
	if eO == 0 {
		goto M
	}
	Z = ar
	t = as
N:
	eP = m.G1
	if eP == 0 {
		goto O
	}
	A = B
	az = C
	y = Z
P:
	eV = m.G1
	if eV == 0 {
		goto Q
	}
	aA = az
	aB = x
R:
	eW = m.G1
	if base.B2i32(eW == 0)|base.B2i32(h == 1) != 0 {
		goto S
	}
	cy = aB
T:
	cz = aA
	H = cy
U:
	fH = m.G1
	if fH == 0 {
		goto V
	}
	aJ = A
	aK = cz
W:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(h == 2) != 0 {
		goto X
	}
	i = aJ
Y:
	fL = m.G1
	if fL != 0 {
		goto Z
	}
	ad = base.B2i32(i != -1)
aa:
	fM = m.G1
	if fM == 0 {
		goto ab
	}
	aM = g
ac:
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(h == 3) != 0 {
		goto ad
	}
ae:
	gy = m.G1
	if gy == 0 {
		a0 = aM
		a1 = d
		aj = i
		a2 = ad
		a3 = H
		a4 = y
		a5 = t
		goto d
	}
	j = aM
af:
	gz = m.G1
	if gz == 0 {
		goto ag
	}
	aR = ad
	aS = H
ah:
	gT = m.G1
	if base.B2i32(gT == 0)|base.B2i32(h == 4) != 0 {
		goto ai
	}
	c = aS
aj:
	gW = m.G1
	if gW == 0 {
		goto ak
	}
	S = aR
	u = y
	f = t
al:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(h == 5) != 0 {
		goto am
	}
an:
	hv = m.G1
	if hv == 0 {
		goto ao
	}
	aT = S
ap:
	hy = m.G1
	if hy == 0 {
		goto aq
	}
	aU = aT
ar:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(h == 6) != 0 {
		goto as
	}
	L = d
at:
	h6 = m.G1
	if h6 == 0 {
		goto au
	}
	T = aU
av:
	h7 = m.G1
	if h7 == 0 {
		goto aw
	}
ax:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(h == 7) != 0 {
		goto ay
	}
e:
	ia = m.G1
	if ia == 0 {
		goto az
	}
	aV = L
aA:
	ic = m.G1
	if base.B2i32(ic == 0)|base.B2i32(h == 8) != 0 {
		goto aB
	}
	bM = aV
aC:
	iH = m.G1
	if iH == 0 {
		bO = bM
		V = T
		goto n
	}
	dh = bM
	bN = T
aD:
	iI = m.G1
	if iI == 0 {
		goto aE
	}
	dj = dh
aF:
	bO = dj
	V = bN
n:
	iJ = m.G1
	if iJ == 0 {
		goto aG
	}
	W = bO
aH:
	iK = m.G1
	if iK == 0 {
		goto aI
	}
aJ:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(h == 9) != 0 {
		goto aK
	}
f:
	iN = m.G1
	if base.B2i32(iN == 0)|base.B2i32(h == 10) != 0 {
		goto aL
	}
aM:
	jv = m.G1
	if jv == 0 {
		goto aN
	}
	dt = j
aO:
	a0 = dt
	a1 = W
	aj = i
	a2 = V
	a3 = c
	a4 = u
	a5 = f
d:
	jw = m.G1
	if jw == 0 {
		goto aP
	}
	a6 = a0
	ak = a1
	al = aj
	am = a2
	an = a3
	ao = a4
	ap = a5
g:
	jx = m.G1
	if jx == 0 {
		goto aQ
	}
	a7 = a6
aR:
	jz = m.G1
	if base.B2i32(jz == 0)|base.B2i32(h == 11) != 0 {
		goto aS
	}
aT:
	jB = m.G1
	if jB == 0 {
		goto aU
	}
	du = a7
	dv = ak
	bW = al
	dw = am
	dx = an
	dy = ao
	dz = ap
aV:
	jC = m.G1
	if jC != 0 {
		goto aW
	}
	bX = bW << 1
aX:
	jD = m.G1
	if base.B2i32(jD == 0)|base.B2i32(h == 12) != 0 {
		goto aY
	}
aZ:
	j8 = m.G1
	if j8 == 0 {
		goto a0
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 40
	dL = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(v)))
	dN = *(*int32)(unsafe.Add(a, uint32(v)+8))
	dO = *(*int32)(unsafe.Add(a, uint32(v)+12))
	dP = *(*int32)(unsafe.Add(a, uint32(v)+16))
	dQ = *(*int32)(unsafe.Add(a, uint32(v)+20))
	dR = *(*int32)(unsafe.Add(a, uint32(v)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dT = *(*int32)(unsafe.Add(a, uint32(v)+32))
	dU = *(*int32)(unsafe.Add(a, uint32(v)+36))
	dV = *(*int32)(unsafe.Add(a, uint32(v)+4))
	g = dM
	d = dV
	B = dN
	C = dO
	a9 = dP
	D = dQ
	b1 = dR
	b2 = dS
	b3 = dT
	b4 = dU
	goto D
a:
	j9 = m.G2
	ka = *(*int32)(unsafe.Add(a, uint32(j9)))
	*(*int32)(unsafe.Add(a, uint32(ka))) = s
	kb = m.G2
	kc = m.G2
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kd + 4
	ke = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = a9
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = r
	kf = m.G2
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kh + 40
	m.StepsLeft = b
	return 0
E:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 4
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	h = d2
	goto F
G:
	d4 = m.G0
	ba = d4 - 32
	m.G0 = ba
	x = ba
	e = ba
	bb = base.B2i32(B < 0)
	goto H
I:
	aq = *(*int32)(unsafe.Add(a, uint32(d+12)))
	b5 = base.B2i32(B <= aq)
	if B <= aq {
		Z = b5
		t = aq
		goto N
	}
	ar = b5
	as = aq
	goto J
K:
	b7 = 2
	at = 0
	d7 = m.G1
	if d7 == b7 {
		goto a1
	}
	bc = b7
	b8 = at
	b9 = at
	ca = at
a2:
	eg = m.G1
	if eg == 2 {
		goto a3
	}
	cb = at
a4:
	en = m.G1
	if en == 0 {
		goto a5
	}
	bg = b8
	bh = b9
	bi = ca
a6:
	eB = m.G1
	ce = 0
	if base.B2i32(eB == ce)|base.B2i32(cb == ce) != 0 {
		goto a7
	}
a8:
	eD = m.G1
	if eD == 0 {
		goto a9
	}
o:
	eN = m.G1
	if eN == 1 {
		k = g
		l = d
		n = B
		o = C
		p = x
		q = ar
		r = as
		s = 0
		goto a
	}
	goto L
a1:
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea - 16
	eb = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(eb)))
	ec = *(*int32)(unsafe.Add(a, uint32(au)))
	ed = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(au)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(au)+12))
	bc = ec
	b8 = ed
	b9 = ef
	ca = ee
	goto a2
ba:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = 0
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bc
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bg
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = bh
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 16
	goto o
a3:
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej - 4
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	cb = em
	goto a4
a5:
	eo = m.G0
	bd = eo - 16
	m.G0 = bd
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = Y
	ep = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	E = ep
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = *(*int32)(unsafe.Add(a, uint32(E)))
	if eq != 0 {
		goto bc
	}
bd:
	es = *(*int32)(unsafe.Add(a, uint32(E+16)))
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	if et&2147418113 == 1717960705 {
		goto be
	}
	cc = E + 28
	ew = *(*int32)(unsafe.Add(a, uint32(Y)))
	ex = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if uint32(cc) < uint32(ew+ex<<2) {
		E = cc
		goto bb
	}
	av = 0
h:
	bg = av
	bh = Y
	bi = bd
	goto a6
bf:
	be = *(*int32)(unsafe.Add(a, uint32(E+16)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if ey&2 != 0 {
		av = be
		goto h
	}
	cd = be
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ez = *(*int32)(unsafe.Add(a, uint32(cd-4)))
	bf = ez & -4
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if eA&2 == 0 {
		cd = bf
		goto bg
	}
	av = bf
	goto h
bc:
	er = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if er != 0 {
		goto bf
	}
	goto bd
be:
	eu = *(*int32)(unsafe.Add(a, uint32(E+8)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu+4)))
	av = ev
	goto h
a7:
	cf = 1
	m.StepsLeft = b - 1
	Fn8652(m, bh, bg, cf, bc)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == cf {
		goto ba
	}
	goto a8
a9:
	m.G0 = bi + 16
	goto o
M:
	a0 = g
	a1 = d
	aj = -1
	a2 = C
	a3 = x
	a4 = ar
	a5 = as
	goto d
O:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	if C != 0 {
		goto bh
	}
	cg = t
bi:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cg
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	eQ = base.B2i32(ch&2 == 0)
	if ch&2 == 0 {
		a6 = g
		ak = d
		al = eQ
		am = C
		an = x
		ao = Z
		ap = t
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if ax == 0 {
		a6 = g
		ak = d
		al = ax
		am = C
		an = x
		ao = Z
		ap = t
		goto g
	}
	bj = ax + 16
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	if eR&32 != 0 {
		goto bj
	}
	bk = bj
bk:
	eT = base.B2i32(bk == 0)
	if bk == 0 {
		a6 = g
		ak = d
		al = eT
		am = bj
		an = x
		ao = Z
		ap = t
		goto g
	}
	eU = *(*int32)(unsafe.Add(a, uint32(g+32)))
	ay = eU + 1
	ci = 4
	if ci < ay {
		goto bl
	}
	cj = ci
bm:
	A = cj
	az = ay
	y = base.B2i32(127 < ay)
	goto P
bh:
	cg = 0
	goto bi
bj:
	eS = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = eS
	goto bk
bl:
	cj = ay
	goto bm
Q:
	if y == 0 {
		goto bn
	}
	if 536870912 <= uint32(az) {
		du = g
		dv = d
		bW = A
		dw = az
		dx = x
		dy = y
		dz = t
		goto aV
	}
	aA = A << 3
	aB = e + 20
	goto R
bn:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	ck = (A<<3 + 15) & -16
	cl = x - ck
	m.G0 = cl
	cz = ck
	H = cl
	goto U
S:
	aa = 0
	eX = m.G1
	if eX == 2 {
		goto bo
	}
	bl = aB
	ab = aA
	bm = 1
	cm = aa
	cn = aa
	aC = aa
	aD = aa
bp:
	e9 = m.G1
	if e9 == 2 {
		goto bq
	}
	aE = aa
br:
	fg = m.G1
	if fg == 0 {
		goto bs
	}
	aF = cm
	aG = cn
bt:
	fi = m.G1
	if fi == 0 {
		goto bu
	}
	aH = bl
bv:
	fk = m.G1
	cp = 0
	if base.B2i32(fk == cp)|base.B2i32(aE == cp) != 0 {
		goto bw
	}
bx:
	fm = m.G1
	if fm == 0 {
		goto by
	}
	ac = aH
bz:
	fn = m.G1
	if fn == 0 {
		goto bA
	}
	aI = aF
bB:
	fo = m.G1
	if base.B2i32(fo == 0)|base.B2i32(aE == 1) != 0 {
		goto bC
	}
	P = aI
bD:
	fr = m.G1
	if fr == 0 {
		goto bE
	}
	bn = aC
	bo = aD
bF:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(aE == 2) != 0 {
		goto bG
	}
	bp = ac
bH:
	fw = m.G1
	if fw == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cx = 1
	fG = m.G1
	if fG == cx {
		k = g
		l = d
		n = A
		o = aA
		p = aB
		q = y
		r = t
		s = cx
		goto a
	}
	cy = cw
	goto T
bo:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 28
	e1 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(e1)))
	e2 = *(*int32)(unsafe.Add(a, uint32(F)))
	e3 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	e5 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	e7 = *(*int32)(unsafe.Add(a, uint32(F)+24))
	e8 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bl = e2
	ab = e8
	bm = e3
	cm = e4
	cn = e5
	aC = e6
	aD = e7
	goto bp
i:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = bu
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(G))) = bq
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = br
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = aG
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bs
	*(*int32)(unsafe.Add(a, uint32(G)+24)) = bt
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 28
	cw = 0
	goto p
bq:
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc - 4
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	aE = ff
	goto br
bs:
	fh = m.G0
	co = fh - 16
	m.G0 = co
	aF = base.B2i32(0 <= ab)
	aG = co
	goto bt
bu:
	if aF != 0 {
		ac = bl
		goto bz
	}
	fj = *(*int32)(unsafe.Add(a, _consts[52]))
	aH = fj
	goto bv
bw:
	cq = 0
	m.StepsLeft = b - 1
	Fn3992(m, aH, 16965469, cq)
	a = m.M
	b = m.StepsLeft
	fl = m.G1
	if fl == 1 {
		bq = aH
		br = aF
		bs = aC
		bt = aD
		bu = cq
		goto i
	}
	goto bx
by:
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	cr = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = cr
	aI = cr
	goto bB
bC:
	cs = 0
	m.StepsLeft = b - 1
	fp = Fn4458(m, aI, cs, 32794, 1610612736, cs, 16)
	a = m.M
	b = m.StepsLeft
	ct = 1
	fq = m.G1
	if fq == ct {
		bq = ac
		br = aI
		bs = aC
		bt = aD
		bu = ct
		goto i
	}
	P = fp
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn4468(m)
	a = m.M
	b = m.StepsLeft
	cu = P + 12
	fs = 0
	*(*uint8)(unsafe.Add(a, uint32(cu))) = uint8(fs)
	cv = P + 4
	*(*int64)(unsafe.Add(a, uint32(cv))) = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = P
	bn = cu
	bo = cv
	goto bF
bG:
	m.StepsLeft = b - 1
	fu = Fn4591(m, ab)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		bq = ac
		br = P
		bs = bn
		bt = bo
		bu = 2
		goto i
	}
	bp = fu
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(P+8))) = ab
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(bm)
	m.G0 = aG + 16
	cw = bp
	goto p
V:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H + A<<2
	aJ = e + 4
	aK = e + 24
	goto W
X:
	m.StepsLeft = b - 1
	fJ = Fn6951(m, g, d, 3924, aK, aJ)
	a = m.M
	b = m.StepsLeft
	fK = m.G1
	if fK == 1 {
		k = g
		l = d
		n = aJ
		o = aK
		p = H
		q = y
		r = t
		s = 2
		goto a
	}
	i = fJ
	goto Y
Z:
	ad = aK
	goto aa
ab:
	if ad != 0 {
		j = g
		goto af
	}
	aL = e + 20
	fN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if fN == 0 {
		goto q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aL)))
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(aL))) = cB
	if cA == cB {
		goto q
	}
	cC = cA + 4
	fO = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int64)(unsafe.Add(a, uint32(cC))) = 0
	m.StepsLeft = b - 1
	Fn4614(m, fO)
	a = m.M
	b = m.StepsLeft
q:
	aM = aL
	goto ac
ad:
	cD = 2
	aN = 0
	fQ = m.G1
	if fQ == cD {
		goto bJ
	}
	bv = cD
	cE = aN
	cF = aN
	cG = aN
bK:
	fZ = m.G1
	if fZ == 2 {
		goto bL
	}
	cH = aN
bM:
	f6 = m.G1
	if f6 == 0 {
		goto bN
	}
	bz = cE
	bA = cF
	bB = cG
bO:
	gk = m.G1
	cK = 0
	if base.B2i32(gk == cK)|base.B2i32(cH == cK) != 0 {
		goto bP
	}
bQ:
	gm = m.G1
	if gm == 0 {
		goto bR
	}
r:
	gx = m.G1
	if gx == 1 {
		k = aM
		l = d
		n = i
		o = ad
		p = H
		q = y
		r = t
		s = 3
		goto a
	}
	goto ae
bJ:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 16
	fU = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(fU)))
	fV = *(*int32)(unsafe.Add(a, uint32(aO)))
	fW = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	bv = fV
	cE = fW
	cF = fY
	cG = fX
	goto bK
bS:
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = 0
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs + 4
	gt = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bv
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bz
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = bB
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = bA
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + 16
	goto r
bL:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	cH = f5
	goto bM
bN:
	f7 = m.G0
	bw = f7 - 16
	m.G0 = bw
	ae = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = ae
	f8 = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	I = f8
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if f9 != 0 {
		goto bU
	}
bV:
	gb = *(*int32)(unsafe.Add(a, uint32(I+16)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	if gc&2147418113 == 1717960705 {
		goto bW
	}
	cI = I + 28
	gf = *(*int32)(unsafe.Add(a, uint32(ae)))
	gg = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if uint32(cI) < uint32(gf+gg<<2) {
		I = cI
		goto bT
	}
	aP = 0
j:
	bz = aP
	bA = ae
	bB = bw
	goto bO
bX:
	bx = *(*int32)(unsafe.Add(a, uint32(I+16)))
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	if gh&2 != 0 {
		aP = bx
		goto j
	}
	cJ = bx
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gi = *(*int32)(unsafe.Add(a, uint32(cJ-4)))
	by = gi & -4
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if gj&2 == 0 {
		cJ = by
		goto bY
	}
	aP = by
	goto j
bU:
	ga = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if ga != 0 {
		goto bX
	}
	goto bV
bW:
	gd = *(*int32)(unsafe.Add(a, uint32(I+8)))
	ge = *(*int32)(unsafe.Add(a, uint32(gd+4)))
	aP = ge
	goto j
bP:
	cL = 1
	m.StepsLeft = b - 1
	Fn8652(m, bA, bz, cL, bv)
	a = m.M
	b = m.StepsLeft
	gl = m.G1
	if gl == cL {
		goto bS
	}
	goto bQ
bR:
	m.G0 = bB + 16
	goto r
ag:
	if D != 0 {
		goto bZ
	}
b0:
	gA = m.G0
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(gA-16)+12)) = Q
	gB = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	J = gB
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = *(*int32)(unsafe.Add(a, uint32(J)))
	if gC != 0 {
		goto b2
	}
b3:
	gE = *(*int32)(unsafe.Add(a, uint32(J+16)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	if gF&2147418113 == 1717960705 {
		goto b4
	}
	cN = J + 28
	gG = *(*int32)(unsafe.Add(a, uint32(Q)))
	gH = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if uint32(cN) < uint32(gG+gH<<2) {
		J = cN
		goto b1
	}
k:
	cR = Q + 68
b5:
	cS = 2
	bE = *(*int32)(unsafe.Add(a, uint32(cR)))
	if bE == 0 {
		bF = cS
		goto s
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if gQ&126976 != 8192 {
		bF = cS
		goto s
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	bF = gR
s:
	cT = bF
b6:
	gS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aR = gS
	aS = cT
	goto ah
bZ:
	cM = *(*int32)(unsafe.Add(a, uint32(D)))
	if cM != 2 {
		cT = cM
		goto b6
	}
	goto b0
t:
	cR = R - 8
	goto b5
l:
	gM = *(*int32)(unsafe.Add(a, uint32(Q - -64)))
	if gM == R {
		goto k
	}
	gN = *(*int32)(unsafe.Add(a, uint32(R)))
	cQ = 5
	if gN&cQ != cQ {
		goto t
	}
	gO = *(*int32)(unsafe.Add(a, uint32(R+4)))
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(gO)+1)))
	if gP&1 == 0 {
		goto t
	}
	goto k
b4:
	gL = *(*int32)(unsafe.Add(a, uint32(J+8)))
	cP = *(*int32)(unsafe.Add(a, uint32(gL+4)))
	if cP == 0 {
		goto k
	}
	R = cP
	goto l
b7:
	bC = *(*int32)(unsafe.Add(a, uint32(J+16)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if gI&2 != 0 {
		R = bC
		goto l
	}
	cO = bC
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(cO-4)))
	bD = gJ & -4
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if gK&2 == 0 {
		cO = bD
		goto b8
	}
	R = bD
	goto l
b2:
	gD = *(*int32)(unsafe.Add(a, uint32(J+8)))
	if gD != 0 {
		goto b7
	}
	goto b3
ai:
	m.StepsLeft = b - 1
	gU = Fn6947(m, aS, aR)
	a = m.M
	b = m.StepsLeft
	gV = m.G1
	if gV == 1 {
		k = j
		l = d
		n = i
		o = aR
		p = aS
		q = y
		r = t
		s = 4
		goto a
	}
	c = gU
	goto aj
ak:
	gX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	S = gZ
	u = gY
	f = gX
	goto al
am:
	g1 = m.G1
	if g1 == 2 {
		goto b9
	}
	cU = 0
ca:
	g8 = m.G1
	if g8 == 0 {
		goto cb
	}
cc:
	hm = m.G1
	cW = 0
	if base.B2i32(hm == cW)|base.B2i32(cU == cW) != 0 {
		goto cd
	}
ce:
	ho = m.G1
	if ho == 0 {
		goto cf
	}
u:
	hu = m.G1
	if hu == 1 {
		k = j
		l = d
		n = i
		o = S
		p = c
		q = u
		r = f
		s = 5
		goto a
	}
	goto an
cg:
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = 0
	hr = m.G2
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	*(*int32)(unsafe.Add(a, uint32(hr))) = ht + 4
	goto u
b9:
	g2 = m.G2
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g4 - 4
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	cU = g7
	goto ca
cb:
	g9 = m.G0
	z = g9 - 16
	m.G0 = z
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ha&32 != 0 {
		goto ch
	}
	hf = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if f<<1 <= hf {
		goto ci
	}
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = dG
	*(*int64)(unsafe.Add(a, uint32(z))) = dG
	m.StepsLeft = b - 1
	hh = Fn7131(m, z, f)
	a = m.M
	b = m.StepsLeft
	if hh != 0 {
		goto v
	}
	ah = f << 2
	if ah == 0 {
		goto w
	}
	bI = 0
	hi = base.B2i32(ah == bI)
	if hi == bI {
		goto cj
	}
ck:
	if ah == bI {
		goto w
	}
	hk = *(*int32)(unsafe.Add(a, uint32(z)+12))
	base.MemoryCopy(m, hk, S, ah)
w:
	ki = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(c+44))) = ki
	kj = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(c+36))) = kj
	hl = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = hl | 8192
b:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = f
	m.G0 = z + 16
	goto u
v:
	goto cc
ch:
	m.StepsLeft = b - 1
	hb = Fn7131(m, c+36, f)
	a = m.M
	b = m.StepsLeft
	if hb != 0 {
		goto v
	}
	af = f << 2
	if af == 0 {
		goto b
	}
	bG = 0
	hc = base.B2i32(af == bG)
	if hc == bG {
		goto cl
	}
cm:
	if af == bG {
		goto b
	}
	he = *(*int32)(unsafe.Add(a, uint32(c+48)))
	base.MemoryCopy(m, he, S, af)
	goto b
cl:
	hd = *(*int32)(unsafe.Add(a, uint32(c+44)))
	base.MemoryCopy(m, hd, u, af)
	goto cm
ci:
	ag = f << 2
	if ag == 0 {
		goto b
	}
	cV = c + 36
	bH = 0
	hg = base.B2i32(ag == bH)
	if hg == bH {
		goto cn
	}
co:
	if ag == bH {
		goto b
	}
	base.MemoryCopy(m, cV+f<<2, S, ag)
	goto b
cn:
	base.MemoryCopy(m, cV, u, ag)
	goto co
cj:
	hj = *(*int32)(unsafe.Add(a, uint32(z)+8))
	base.MemoryCopy(m, hj, u, ah)
	goto ck
cd:
	m.StepsLeft = b - 1
	Fn4451(m)
	a = m.M
	b = m.StepsLeft
	hn = m.G1
	if hn == 1 {
		goto cg
	}
	goto ce
cf:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	bJ = e + 20
	hw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if hw == 0 {
		goto x
	}
	cX = *(*int32)(unsafe.Add(a, uint32(bJ)))
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(bJ))) = cY
	if cX == cY {
		goto x
	}
	cZ = cX + 4
	hx = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int64)(unsafe.Add(a, uint32(cZ))) = 0
	m.StepsLeft = b - 1
	Fn4614(m, hx)
	a = m.M
	b = m.StepsLeft
x:
	aT = base.B2i32(a9 == 0)
	goto ap
aq:
	if aT != 0 {
		dh = d
		bN = aT
		goto aD
	}
	aU = c + 12
	goto ar
as:
	c0 = 0
	hA = m.G1
	if hA == 2 {
		goto cp
	}
	K = d
	c2 = c0
cq:
	hH = m.G1
	if hH == 2 {
		goto cr
	}
	c3 = c0
cs:
	hO = m.G1
	if hO == 0 {
		goto ct
	}
	bK = c2
cu:
	hQ = m.G1
	if hQ == 0 {
		goto cv
	}
	bL = bK
cw:
	hS = m.G1
	c4 = 0
	if base.B2i32(hS == c4)|base.B2i32(c3 == c4) != 0 {
		goto cx
	}
	c6 = K
cy:
	c7 = c6
cz:
	hV = m.G1
	if hV == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	h5 = m.G1
	if h5 == 1 {
		k = j
		l = d
		n = i
		o = aU
		p = c
		q = u
		r = f
		s = 6
		goto a
	}
	L = c9
	goto at
cp:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 8
	hE = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(c1)))
	hG = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	K = hF
	c2 = hG
	goto cq
cB:
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = 0
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 4
	h1 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(h1)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = K
	*(*int32)(unsafe.Add(a, uint32(c8)+4)) = bL
	h2 = m.G2
	h3 = m.G2
	h4 = *(*int32)(unsafe.Add(a, uint32(h3)))
	*(*int32)(unsafe.Add(a, uint32(h2))) = h4 + 8
	c9 = 0
	goto y
cr:
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK - 4
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	c3 = hN
	goto cs
ct:
	hP = *(*int32)(unsafe.Add(a, uint32(K)))
	bK = base.B2i32(hP&18432 == 2048)
	goto cu
cv:
	if bK != 0 {
		c7 = K
		goto cz
	}
	m.StepsLeft = b - 1
	hR = Fn6056(m, K)
	a = m.M
	b = m.StepsLeft
	bL = hR
	goto cw
cx:
	c5 = 1
	m.StepsLeft = b - 1
	hT = Fn7531(m, bL, K, c5)
	a = m.M
	b = m.StepsLeft
	hU = m.G1
	if hU == c5 {
		goto cB
	}
	c6 = hT
	goto cy
cA:
	c9 = c7
	goto y
au:
	*(*int32)(unsafe.Add(a, uint32(aU))) = L
	T = base.B2i32(L == 0)
	goto av
aw:
	if T != 0 {
		goto e
	}
	if L&3 != 0 {
		goto e
	}
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn4466(m, c, L)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		k = j
		l = L
		n = i
		o = T
		p = c
		q = u
		r = f
		s = 7
		goto a
	}
	goto e
az:
	ib = *(*int32)(unsafe.Add(a, _consts[61]))
	aV = ib
	goto aA
aB:
	da = 0
	id = m.G1
	if id == 2 {
		goto cC
	}
	N = c
	U = aV
cD:
	il = m.G1
	if il == 2 {
		goto cE
	}
	dc = da
cF:
	is = m.G1
	if is != 0 {
		goto cG
	}
	dd = base.B2i32(N == 0)
cH:
	it = m.G1
	if it == 0 {
		goto cI
	}
cJ:
	iu = m.G1
	de = 0
	if base.B2i32(iu == de)|base.B2i32(dc == de) != 0 {
		goto cK
	}
c:
	iw = m.G1
	if iw == 0 {
		goto cL
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	iG = m.G1
	if iG == 1 {
		k = j
		l = aV
		n = i
		o = T
		p = c
		q = u
		r = f
		s = 8
		goto a
	}
	bM = dg
	goto aC
cC:
	ie = m.G2
	ig = m.G2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	*(*int32)(unsafe.Add(a, uint32(ie))) = ih - 8
	ii = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = *(*int32)(unsafe.Add(a, uint32(db)))
	ik = *(*int32)(unsafe.Add(a, uint32(db)+4))
	N = ij
	U = ik
	goto cD
cM:
	ix = m.G2
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = 0
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 4
	iC = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(iC)))
	*(*int32)(unsafe.Add(a, uint32(df))) = N
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = U
	iD = m.G2
	iE = m.G2
	iF = *(*int32)(unsafe.Add(a, uint32(iE)))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iF + 8
	dg = 0
	goto z
cE:
	im = m.G2
	in = m.G2
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	*(*int32)(unsafe.Add(a, uint32(im))) = io - 4
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	dc = ir
	goto cF
cG:
	dd = da
	goto cH
cI:
	if dd != 0 {
		goto c
	}
	if N&3 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N+4))) = U
	if U == 0 {
		goto c
	}
	if U&3 != 0 {
		goto c
	}
	goto cJ
cK:
	m.StepsLeft = b - 1
	Fn4466(m, N, U)
	a = m.M
	b = m.StepsLeft
	iv = m.G1
	if iv == 1 {
		goto cM
	}
	goto c
cL:
	dg = N
	goto z
aE:
	di = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if di != 0 {
		bO = di
		V = bN
		goto n
	}
	if c == 0 {
		goto A
	}
	if c&3 != 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
A:
	dj = c
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = j
	W = base.B2i32(j == 0)
	goto aH
aI:
	if W != 0 {
		goto f
	}
	if j&3 != 0 {
		goto f
	}
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn4466(m, c, j)
	a = m.M
	b = m.StepsLeft
	iM = m.G1
	if iM == 1 {
		k = j
		l = W
		n = i
		o = V
		p = c
		q = u
		r = f
		s = 9
		goto a
	}
	goto f
aL:
	aW = 0
	iO = m.G1
	if iO == 2 {
		goto cN
	}
	bP = c
	dk = aW
	dl = aW
	dm = aW
cO:
	iX = m.G1
	if iX == 2 {
		goto cP
	}
	dn = aW
cQ:
	i4 = m.G1
	if i4 == 0 {
		goto cR
	}
	bT = dk
	bU = dl
	bV = dm
cS:
	ji = m.G1
	dq = 0
	if base.B2i32(ji == dq)|base.B2i32(dn == dq) != 0 {
		goto cT
	}
cU:
	jk = m.G1
	if jk == 0 {
		goto cV
	}
B:
	ju = m.G1
	if ju == 1 {
		k = j
		l = W
		n = i
		o = V
		p = c
		q = u
		r = f
		s = 10
		goto a
	}
	goto aM
cN:
	iP = m.G2
	iQ = m.G2
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iR - 16
	iS = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(iS)))
	iT = *(*int32)(unsafe.Add(a, uint32(aX)))
	iU = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	iW = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	bP = iT
	dk = iU
	dl = iW
	dm = iV
	goto cO
cW:
	jl = m.G2
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = 0
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp + 4
	jq = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = bP
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = bU
	jr = m.G2
	js = m.G2
	jt = *(*int32)(unsafe.Add(a, uint32(js)))
	*(*int32)(unsafe.Add(a, uint32(jr))) = jt + 16
	goto B
cP:
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 - 4
	i1 = m.G2
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	dn = i3
	goto cQ
cR:
	i5 = m.G0
	bQ = i5 - 16
	m.G0 = bQ
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = ai
	i6 = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	O = i6
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if i7 != 0 {
		goto cY
	}
cZ:
	i9 = *(*int32)(unsafe.Add(a, uint32(O+16)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	if ja&2147418113 == 1717960705 {
		goto c0
	}
	do = O + 28
	jd = *(*int32)(unsafe.Add(a, uint32(ai)))
	je = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if uint32(do) < uint32(jd+je<<2) {
		O = do
		goto cX
	}
	aY = 0
m:
	bT = aY
	bU = ai
	bV = bQ
	goto cS
c1:
	bR = *(*int32)(unsafe.Add(a, uint32(O+16)))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(bR))))
	if jf&2 != 0 {
		aY = bR
		goto m
	}
	dp = bR
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jg = *(*int32)(unsafe.Add(a, uint32(dp-4)))
	bS = jg & -4
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	if jh&2 == 0 {
		dp = bS
		goto c2
	}
	aY = bS
	goto m
cY:
	i8 = *(*int32)(unsafe.Add(a, uint32(O+8)))
	if i8 != 0 {
		goto c1
	}
	goto cZ
c0:
	jb = *(*int32)(unsafe.Add(a, uint32(O+8)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb+4)))
	aY = jc
	goto m
cT:
	dr = 1
	m.StepsLeft = b - 1
	Fn8652(m, bU, bT, dr, bP)
	a = m.M
	b = m.StepsLeft
	jj = m.G1
	if jj == dr {
		goto cW
	}
	goto cU
cV:
	m.G0 = bV + 16
	goto B
aN:
	ds = base.B2i32(D == 0)
	if D == 0 {
		a0 = ds
		a1 = W
		aj = i
		a2 = V
		a3 = c
		a4 = u
		a5 = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = c
	dt = ds
	goto aO
aP:
	m.G0 = e + 32
	m.StepsLeft = b
	return aj
aQ:
	jy = *(*int32)(unsafe.Add(a, _consts[57]))
	a7 = jy
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn3992(m, a7, 16832422, 0)
	a = m.M
	b = m.StepsLeft
	jA = m.G1
	if jA == 1 {
		k = a7
		l = ak
		n = al
		o = am
		p = an
		q = ao
		r = ap
		s = 11
		goto a
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	bX = du
	goto aX
aY:
	dA = 0
	jE = m.G1
	if jE == 2 {
		goto c3
	}
	bY = bX
	dC = dA
c4:
	jL = m.G1
	if jL == 2 {
		goto c5
	}
	dD = dA
c6:
	jS = m.G1
	if jS == 0 {
		goto c7
	}
	bZ = bY
	b0 = dC
c8:
	jV = m.G1
	dE = 0
	if base.B2i32(jV == dE)|base.B2i32(dD == dE) != 0 {
		goto c9
	}
da:
	jX = m.G1
	if jX == 0 {
		goto db
	}
dc:
	j7 = m.G1
	if j7 == 1 {
		k = bX
		l = dv
		n = bW
		o = dw
		p = dx
		q = dy
		r = dz
		s = 12
		goto a
	}
	goto aZ
c3:
	jF = m.G2
	jG = m.G2
	jH = *(*int32)(unsafe.Add(a, uint32(jG)))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jH - 8
	jI = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(jI)))
	jJ = *(*int32)(unsafe.Add(a, uint32(dB)))
	jK = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	bY = jJ
	dC = jK
	goto c4
dd:
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = 0
	j0 = m.G2
	j1 = m.G2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j2 + 4
	j3 = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = bZ
	*(*int32)(unsafe.Add(a, uint32(dF)+4)) = b0
	j4 = m.G2
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j6 + 8
	goto dc
c5:
	jM = m.G2
	jN = m.G2
	jO = *(*int32)(unsafe.Add(a, uint32(jN)))
	*(*int32)(unsafe.Add(a, uint32(jM))) = jO - 4
	jP = m.G2
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	dD = jR
	goto c6
c7:
	jT = m.G0
	a8 = jT - 16
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8))) = bY
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = 4
	jU = *(*int32)(unsafe.Add(a, _consts[52]))
	bZ = jU
	b0 = a8
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn3992(m, bZ, 16958657, b0)
	a = m.M
	b = m.StepsLeft
	jW = m.G1
	if jW == 1 {
		goto dd
	}
	goto da
db:
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, dm, dn, do, dp, dq, t, dr, ds, dt, du, dv, dw, dx, dy, dz int32
	var x, y, J, bX, bc, bd, bY, ab, ac, dA, dB, dC, dD, dE, dF, dG int32
	var g, dH, dI, bZ, aI, D, dJ, b0, dK, dL, b1, be, b2, dM, dN, ad int32
	var aJ, ae, dO, dP, b3, bf, dQ, dR, dS, dT, dU, b4, dV, dW, K, b5 int32
	var dX, dY, dZ, d0, d1, d2, d3, bg, d4, b6, aK, b7, d5, aL, d6, b8 int32
	var d7, d8, bh, d9, af, b9, ea, eb, bi, ec, ed, ca, ee, cb, ef, cc int32
	var cd, ce, eg, eh, ei, ej, ek, el, cf, em, en, eo, bj, ep, aM, eq int32
	var cg, E, d, er, bk, bl, es, bm, ag, et, ch, ci, L, aN, e, c int32
	var h, i, eu, ev, ah, ew, cj, ex, ey, ck, ez, bn, eA, bo, eB, cl int32
	var eC, eD, cm, cn, aO, eE, eF, co, aP, eG, aQ, ai, eH, cp, eI, aj int32
	var eJ, eK, eL, eM, eN, ak, eO, eP, eQ, eR, eS, al, N, cq, cr, bp int32
	var eT, eU, eV, eW, eX, eY, eZ, aR, e0, e1, cs, e2, e3, bq, z, e4 int32
	var aS, e5, ct, e6, e7, aT, e8, e9, aU, fa, fb, cu, fc, br, fd, fe int32
	var ff, bs, bt, bu, fg, cv, fh, fi, fj, bv, bw, bx, by, bz, fk, fl int32
	var fm, fn, fo, fp, am, fq, fr, fs, ft, fu, fv, cw, O, fw, bA, P int32
	var an, ao, ap, aq, ar, as, fx, cx, fy, fz, Q, F, cy, at, R, au int32
	var av, fA, aw, fB, fC, fD, aV, aW, f, G, aX, A, u, fE, cz, S int32
	var aY, T, fF, cA, bB, bC, fG, cB, fH, fI, fJ, fK, fL, fM, fN, B int32
	var fO, fP, fQ, fR, fS, fT, fU, cC, fV, cD, fW, fX, fY, cE, fZ, f0 int32
	var cF, cG, f1, f2, f3, f4, f5, f6, cH, f7, f8, f9, ga, gb, cI, gc int32
	var j, gd, aZ, ge, cJ, gf, gg, bD, a0, cK, cL, cM, cN, cO, ax, ay int32
	var cP, a1, cQ, gh, gi, a2, U, gj, gk, a3, gl, gm, gn, cR, gp, cS int32
	var a4, V, gq, cT, cU, cV, bE, bF, bG, bH, gr, bI, bJ, a5, bK, bL int32
	var gs, bM, gt, gu, gv, gw, gx, a6, gy, gz, gA, gB, H, az, cW, cX int32
	var gC, gD, gE, gF, gG, gH, gI, bN, gJ, gK, cY, a7, v, gL, gM, cZ int32
	var gN, gO, c0, a8, gP, gQ, gR, bO, bP, gS, c1, gT, gU, c2, c3, c4 int32
	var c5, gV, gW, gX, gY, gZ, g0, a9, g1, g2, g3, c6, g4, bQ, g5, c7 int32
	var W, aA, X, Y, Z, aa, g6, ba, g7, bR, g8, g9, ha, hb, hc, c8 int32
	var hd, he, bb, c9, hf, hg, hh, hi, hj, hk, hl, da, hm, db, I, dc int32
	var hn, ho, hp, dd, hq, hr, bS, hs, de, ht, hu, hv, hw, hx, hy, hz int32
	var df, hA, hB, hC, dg, hD, dh, bT, bU, di, dj, bV, dk, dl, hE, aB int32
	var aC, aD, aE, aF, aG, aH, hF, hG, bW, hH, hI, hJ, k, l, n, o int32
	var p, q, r, s, hK, hL, hM, hN, hO, hP, w, hQ, hR, hS int32
	_ = fh
	C = 0
	dm = m.G1
	if dm == 2 {
		goto t
	}
	x = l0
	y = l1
	J = l2
	bX = C
	bc = C
	bd = C
	bY = C
	ab = C
	ac = C
u:
	dA = m.G1
	if dA == 2 {
		goto v
	}
	g = C
w:
	dH = m.G1
	if dH == 0 {
		goto x
	}
	aI = bX
	D = bY
y:
	dJ = m.G1
	if dJ == 0 {
		goto z
	}
	ad = aI
	aJ = bc
	ae = bd
A:
	dO = m.G1
	if dO|aJ == 0 {
		goto B
	}
	dP = m.G1
	b3 = 0
	if base.B2i32(dP == b3)|base.B2i32(g == b3) != 0 {
		goto C
	}
	aM = aJ
D:
	eq = m.G1
	if eq == 0 {
		goto E
	}
	E = x
	d = aM
h:
	er = m.G1
	if er == 0 {
		goto F
	}
	L = E
	aN = y
	e = ad
	c = ae
	h = ab
	i = ac
G:
	eu = m.G1
	if eu == 0 {
		goto H
	}
	ah = aN
I:
	ew = m.G1
	if ah != 0 {
		goto J
	}
	cj = 1
K:
	if cj != 0 {
		goto L
	}
	bo = ah
M:
	eB = m.G1
	if base.B2i32(eB == 0)|base.B2i32(g == 2) != 0 {
		goto N
	}
	cm = L
O:
	cn = cm
	aO = bo
P:
	eE = m.G1
	if eE == 0 {
		goto Q
	}
	aQ = cn
	ai = aO
R:
	eH = m.G1
	if ai != 0 {
		goto S
	}
	cp = 1
T:
	if cp != 0 {
		goto U
	}
	O = aQ
V:
	fw = m.G1
	if fw == 0 {
		goto W
	}
	P = O
	an = ai
	ao = e
	ap = d
	aq = c
	ar = h
	as = i
d:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(g == 4) != 0 {
		goto X
	}
Y:
	fz = m.G1
	if fz == 0 {
		goto Z
	}
	Q = P
	F = an
	cy = ao
	at = ap
	R = aq
	au = ar
	av = as
aa:
	fA = m.G1
	if fA == 0 {
		goto ab
	}
	aV = Q
	aW = F
	f = cy
	G = at
	aX = R
	A = au
	u = av
e:
	fE = m.G1
	if fE == 0 {
		goto ac
	}
	S = aV
	aY = aW
	T = aX
ad:
	fF = m.G1
	if fF == 0 {
		goto ae
	}
	bC = aY
af:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(g == 5) != 0 {
		goto ag
	}
	j = G
ah:
	gd = m.G1
	if gd != 0 {
		goto ai
	}
	aZ = base.B2i32(j == 2)
aj:
	ge = m.G1
	if ge == 0 {
		goto ak
	}
	cL = S
	cM = aZ
	cN = f
	cO = A
al:
	ax = cL
	ay = cM
	cP = cN
	a1 = cO
	cQ = u
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = m.G1
	if gh == 0 {
		goto an
	}
	a2 = cP
	U = cQ
ao:
	gj = m.G1
	if gj == 0 {
		goto ap
	}
	a3 = ax
aq:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(g == 6) != 0 {
		goto ar
	}
as:
	gn = m.G1
	if gn == 0 {
		goto at
	}
	cR = a3
au:
	gp = m.G1
	if gp != 0 {
		goto av
	}
	cS = 2
aw:
	a4 = cR
	V = cS
i:
	gq = m.G1
	if gq == 0 {
		goto ax
	}
	bF = a4
	bG = ay
	bH = a1
ay:
	gr = m.G1
	if gr == 0 {
		W = bF
		aA = bG
		X = V
		Y = j
		Z = bH
		aa = U
		goto b
	}
	bI = bF
	bJ = bG
	a5 = V
	bK = bH
	bL = U
az:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(g == 7) != 0 {
		goto aA
	}
	bQ = bI
aB:
	g5 = m.G1
	if g5 != 0 {
		goto aC
	}
	c7 = base.B2i32(bQ != 0)
aD:
	W = c7
	aA = bJ
	X = a5
	Y = j
	Z = bK
	aa = bL
b:
	g6 = m.G1
	if g6 != 0 {
		goto aE
	}
	ba = D + 12
aF:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(g == 8) != 0 {
		goto aG
	}
	dh = ba
aH:
	bT = W
	bU = dh
	di = X
	dj = Y
	bV = T
	dk = Z
	dl = aa
aI:
	hE = m.G1
	if hE == 0 {
		goto aJ
	}
	aB = bT
	aC = bU
	aD = di
	aE = dj
	aF = bV
	aG = dk
	aH = dl
c:
	hF = m.G1
	if hF == 0 {
		goto aK
	}
	bW = aB
aL:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(g == 9) != 0 {
		goto aM
	}
aN:
	hJ = m.G1
	if hJ == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 36
	dq = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(t)))
	ds = *(*int32)(unsafe.Add(a, uint32(t)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(t)+12))
	du = *(*int32)(unsafe.Add(a, uint32(t)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(t)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(t)+24))
	dx = *(*int32)(unsafe.Add(a, uint32(t)+28))
	dy = *(*int32)(unsafe.Add(a, uint32(t)+32))
	dz = *(*int32)(unsafe.Add(a, uint32(t)+4))
	x = dr
	y = dz
	J = ds
	bX = dt
	bc = du
	bd = dv
	bY = dw
	ab = dx
	ac = dy
	goto u
a:
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hL))) = s
	hM = m.G2
	hN = m.G2
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = hO + 4
	hP = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(hP)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = r
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 36
	m.StepsLeft = b
	return 0
v:
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD - 4
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	g = dG
	goto w
x:
	dI = m.G0
	bZ = dI - 16
	m.G0 = bZ
	aI = base.B2i32(x <= 0)
	D = bZ
	goto y
z:
	if aI != 0 {
		P = x
		an = y
		ao = aI
		ap = bc
		aq = bd
		ar = ab
		as = ac
		goto d
	}
	b0 = 2
	dK = *(*int32)(unsafe.Add(a, uint32(x<<(uint(b0)%32)+y-4)))
	dL = m.G0
	b1 = 16
	be = dL - b1
	m.G0 = be
	b2 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = b2
	dM = *(*int32)(unsafe.Add(a, uint32(b2+8)))
	m.StepsLeft = b - 1
	dN = Fn8586(m, dM)
	a = m.M
	b = m.StepsLeft
	m.G0 = be + b1
	ad = b0
	aJ = dN
	ae = dK
	goto A
B:
	E = x
	d = 2
	goto h
C:
	bf = 0
	dQ = m.G1
	if dQ == 2 {
		goto aP
	}
	K = ae
	b5 = bf
aQ:
	dX = m.G1
	if dX == 2 {
		goto aR
	}
	bg = bf
aS:
	d4 = m.G1
	if d4 == 0 {
		goto aT
	}
	aK = b5
	b7 = bf
aU:
	d5 = m.G1
	if d5 == 0 {
		goto aV
	}
	aL = aK
aW:
	d6 = m.G1
	b8 = 0
	if base.B2i32(d6 == b8)|base.B2i32(bg == b8) != 0 {
		goto aX
	}
	bh = K
aY:
	d9 = m.G1
	if d9 == 0 {
		goto aZ
	}
	af = bh
	b9 = aL
a0:
	ea = m.G1
	if ea == 0 {
		goto a1
	}
	bi = b9
a2:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(bg == 1) != 0 {
		goto a3
	}
	cb = af
a4:
	ef = m.G1
	if ef == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ep = m.G1
	if ep == 1 {
		k = x
		l = y
		n = ad
		o = aJ
		p = ae
		q = ab
		r = ac
		s = 0
		goto a
	}
	aM = bj
	goto D
aP:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 8
	dU = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(b4)))
	dW = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	K = dV
	b5 = dW
	goto aQ
j:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ce
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = cc
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = cd
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 8
	bj = 0
	goto f
aR:
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 - 4
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	bg = d3
	goto aS
aT:
	b6 = *(*int32)(unsafe.Add(a, uint32(K)))
	aK = b6
	b7 = b6 & 32768
	goto aU
aV:
	if b7 != 0 {
		af = K
		b9 = aK
		goto a0
	}
	aL = int32(uint32(aK)>>16) & 15
	goto aW
aX:
	m.StepsLeft = b - 1
	d7 = Fn4744(m, K, aL)
	a = m.M
	b = m.StepsLeft
	d8 = m.G1
	if d8 == 1 {
		cc = K
		cd = aL
		ce = 0
		goto j
	}
	bh = d7
	goto aY
aZ:
	bj = bh
	goto f
a1:
	eb = *(*int32)(unsafe.Add(a, uint32(af+28)))
	bi = eb
	goto a2
a3:
	m.StepsLeft = b - 1
	ed = Fn4744(m, af, bi)
	a = m.M
	b = m.StepsLeft
	ca = 1
	ee = m.G1
	if ee == ca {
		cc = af
		cd = bi
		ce = ca
		goto j
	}
	cb = ed
	goto a4
a5:
	bj = cb
	goto f
E:
	cg = x - 1
	if cg != 0 {
		E = cg
		d = aM
		goto h
	}
	P = 0
	an = y
	ao = ad
	ap = aM
	aq = ae
	ar = ab
	as = ac
	goto d
F:
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = bk
	bl = base.B2i32(uint32(E) < 2)
	if bl == 0 {
		goto a6
	}
	bm = ad
	ag = 1
a7:
	et = base.B2i32(E != ag)
	if E != ag {
		P = E
		an = et
		ao = bm
		ap = d
		aq = bk
		ar = ag
		as = bl
		goto d
	}
	ch = J + 4
	ci = 2
	*(*int32)(unsafe.Add(a, uint32(ch))) = ci
	L = ch
	aN = base.B2i32(d == ci)
	e = bm
	c = bk
	h = ag
	i = bl
	goto G
a6:
	es = *(*int32)(unsafe.Add(a, uint32(y+4)))
	bm = es
	ag = 2
	goto a7
H:
	if aN != 0 {
		cn = L
		aO = aN
		goto P
	}
	ev = *(*int32)(unsafe.Add(a, _consts[62]))
	ah = ev
	goto I
J:
	cj = ew
	goto K
L:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(g == 1) != 0 {
		goto a8
	}
	bn = ah
a9:
	eA = m.G1
	if eA == 0 {
		goto ba
	}
bb:
	bo = bn
	goto M
a8:
	m.StepsLeft = b - 1
	ey = Fn7938(m, 16785993, 7)
	a = m.M
	b = m.StepsLeft
	ck = 1
	ez = m.G1
	if ez == ck {
		k = L
		l = ah
		n = e
		o = d
		p = c
		q = h
		r = i
		s = ck
		goto a
	}
	bn = ey
	goto a9
ba:
	*(*int32)(unsafe.Add(a, _consts[62])) = bn
	goto bb
N:
	cl = 1
	m.StepsLeft = b - 1
	eC = Fn3476(m, d, 18724756, cl, L)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == cl {
		k = L
		l = bo
		n = e
		o = d
		p = c
		q = h
		r = i
		s = 2
		goto a
	}
	cm = eC
	goto O
Q:
	eF = base.B2i32(c == 0)
	if c == 0 {
		aV = eF
		aW = aO
		f = e
		G = d
		aX = c
		A = h
		u = i
		goto e
	}
	co = c & 3
	if co != 0 {
		aV = co
		aW = aO
		f = e
		G = d
		aX = c
		A = h
		u = i
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	eG = base.B2i32(aP&31 != 6)
	if aP&31 != 6 {
		aV = aP
		aW = eG
		f = e
		G = d
		aX = c
		A = h
		u = i
		goto e
	}
	aQ = aP
	ai = base.B2i32(e == 2)
	goto R
S:
	cp = eH
	goto T
U:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(g == 3) != 0 {
		goto bc
	}
bd:
	fu = m.G1
	if fu != 0 {
		goto be
	}
	fv = *(*int32)(unsafe.Add(a, uint32(c)))
	cw = fv
bf:
	O = cw
	goto V
bc:
	aj = 0
	eJ = m.G1
	if eJ == 2 {
		goto bg
	}
	al = 16899219
	N = aj
	cq = aj
	cr = aj
	bp = aj
bh:
	eT = m.G1
	if eT == 2 {
		goto bi
	}
	aR = aj
bj:
	e0 = m.G1
	if e0 == 0 {
		goto bk
	}
	bq = cq
	z = cr
bl:
	e4 = m.G1
	if e4 == 0 {
		goto bm
	}
	aS = bq
bn:
	e5 = m.G1
	ct = 0
	if base.B2i32(e5 == ct)|base.B2i32(aR == ct) != 0 {
		goto bo
	}
	aT = aS
bp:
	e8 = m.G1
	if e8 == 0 {
		goto bq
	}
	aU = bp
br:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(aR == 1) != 0 {
		goto bs
	}
	br = N
bt:
	fd = m.G1
	if fd == 0 {
		goto bu
	}
	bs = al
	bt = br
	bu = aT
bv:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(aR == 2) != 0 {
		goto bw
	}
k:
	fj = m.G1
	if fj == 0 {
		goto bx
	}
l:
	ft = m.G1
	if ft == 1 {
		k = aQ
		l = ai
		n = e
		o = d
		p = c
		q = h
		r = i
		s = 3
		goto a
	}
	goto bd
bg:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 20
	eN = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(eN)))
	eO = *(*int32)(unsafe.Add(a, uint32(ak)))
	eP = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	eR = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	eS = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	al = eO
	N = eS
	cq = eP
	cr = eQ
	bp = eR
	goto bh
g:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = bz
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bv
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = by
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 20
	goto l
bi:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	aR = eZ
	goto bj
bk:
	e1 = m.G0
	cs = e1 - 16
	m.G0 = cs
	m.StepsLeft = b - 1
	e2 = Fn8727(m)
	a = m.M
	b = m.StepsLeft
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	bq = base.B2i32(e3 == 2)
	z = cs
	goto bl
bm:
	if bq != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = N
	aS = z + 8
	goto bn
bo:
	m.StepsLeft = b - 1
	e6 = Fn8829(m, aS)
	a = m.M
	b = m.StepsLeft
	e7 = m.G1
	if e7 == 1 {
		bv = al
		bw = N
		bx = aS
		by = bp
		bz = 0
		goto g
	}
	aT = e6
	goto bp
bq:
	e9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	aU = e9
	goto br
bs:
	m.StepsLeft = b - 1
	fb = Fn3999(m, 0, aT, aU, al, N)
	a = m.M
	b = m.StepsLeft
	cu = 1
	fc = m.G1
	if fc == cu {
		bv = al
		bw = N
		bx = aT
		by = aU
		bz = cu
		goto g
	}
	br = fb
	goto bt
bu:
	fe = *(*int32)(unsafe.Add(a, _consts[28]))
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = br
	ff = *(*int32)(unsafe.Add(a, _consts[29]))
	bs = fe
	bt = ff
	bu = z + 12
	goto bv
bw:
	cv = 1
	m.StepsLeft = b - 1
	fh = Fn8711(m, bs, bt, cv, bu)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == cv {
		bv = bs
		bw = bt
		bx = bu
		by = aU
		bz = 2
		goto g
	}
	goto k
bx:
	m.G0 = z + 16
	goto l
be:
	cw = aQ
	goto bf
W:
	if O&131072 == 0 {
		aB = O
		aC = ai
		aD = e
		aE = d
		aF = c
		aG = h
		aH = i
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if bA != 0 {
		Q = O
		F = bA
		cy = e
		at = d
		R = c
		au = h
		av = i
		goto aa
	}
	aB = O
	aC = bA
	aD = e
	aE = d
	aF = c
	aG = h
	aH = i
	goto c
X:
	cx = 1
	m.StepsLeft = b - 1
	Fn8600(m, P, cx, 2)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == cx {
		k = P
		l = an
		n = ao
		o = ap
		p = aq
		q = ar
		r = as
		s = 4
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	aw = F + 16
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(F)+1)))
	if fB&32 == 0 {
		goto by
	}
	fC = *(*int32)(unsafe.Add(a, uint32(aw)))
	if fC == 0 {
		aB = Q
		aC = F
		aD = aw
		aE = at
		aF = R
		aG = au
		aH = av
		goto c
	}
bz:
	fD = *(*int32)(unsafe.Add(a, uint32(R+72)))
	bT = fD&7 | (int32(uint32(Q)>>12)&16 | int32(uint32(Q)>>13)&32)
	bU = F
	di = aw
	dj = at
	bV = R
	dk = au
	dl = av
	goto aI
by:
	if aw == 0 {
		aB = Q
		aC = F
		aD = aw
		aE = at
		aF = R
		aG = au
		aH = av
		goto c
	}
	goto bz
ac:
	cz = 2
	S = 0
	aY = base.B2i32(f == cz)
	T = cz
	goto ad
ae:
	if aY != 0 {
		W = S
		aA = aY
		X = f
		Y = G
		Z = A
		aa = u
		goto b
	}
	cA = 0
	bB = base.B2i32(f&1 == cA)
	if bB != cA {
		bC = bB
		goto af
	}
	W = f >> 1
	aA = bB
	X = f
	Y = G
	Z = A
	aa = u
	goto b
ag:
	cB = 0
	fH = m.G1
	if fH == 2 {
		goto bA
	}
	B = f
bB:
	fO = m.G1
	if fO == 2 {
		goto bC
	}
	cC = cB
bD:
	fV = m.G1
	if fV != 0 {
		goto bE
	}
	cD = base.B2i32(B == 0)
bF:
	fW = m.G1
	if fW == 0 {
		goto bG
	}
bH:
	fY = m.G1
	cE = 0
	if base.B2i32(fY == cE)|base.B2i32(cC == cE) != 0 {
		goto bI
	}
	cF = B
bJ:
	cG = cF
bK:
	f1 = m.G1
	if f1 == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	gc = m.G1
	if gc == 1 {
		k = S
		l = bC
		n = f
		o = G
		p = T
		q = A
		r = u
		s = 5
		goto a
	}
	j = cI
	goto ah
bA:
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK - 4
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	B = fN
	goto bB
bM:
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = 0
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	cH = 4
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 + cH
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = B
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + cH
	cI = 0
	goto m
bC:
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR - 4
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	cC = fU
	goto bD
bE:
	cD = cB
	goto bF
bG:
	if cD != 0 {
		goto n
	}
	if B&3 != 0 {
		goto n
	}
	fX = *(*int32)(unsafe.Add(a, uint32(B)))
	if fX&31 == 5 {
		cG = B
		goto bK
	}
n:
	goto bH
bI:
	m.StepsLeft = b - 1
	fZ = Fn6095(m, B, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		goto bM
	}
	cF = fZ
	goto bJ
bL:
	cI = cG
	goto m
ai:
	aZ = bC
	goto aj
ak:
	if aZ != 0 {
		bI = S
		bJ = aZ
		a5 = f
		bK = A
		bL = u
		goto az
	}
	cJ = j + 16
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1)))
	if gf&32 != 0 {
		goto bN
	}
	bD = cJ
bO:
	a0 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	cK = base.B2i32(a0 <= 0)
	if a0 <= 0 {
		W = S
		aA = bD
		X = cK
		Y = j
		Z = a0
		aa = u
		goto b
	}
	cL = 0
	cM = bD
	cN = cK
	cO = a0
	goto al
bN:
	gg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	bD = gg
	goto bO
an:
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	a2 = 1
	U = gi - 105
	goto ao
ap:
	switch U {
	case 0:
		a4 = ax
		V = a2
		goto i
	default:
	case 4:
		goto bP
	case 15:
		cR = ax
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = j
	gk = *(*int32)(unsafe.Add(a, _consts[52]))
	a3 = gk
	goto aq
bP:
	a4 = ax
	V = 4
	goto i
ar:
	m.StepsLeft = b - 1
	Fn3992(m, a3, 16995673, D)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		k = a3
		l = ay
		n = a2
		o = j
		p = T
		q = a1
		r = U
		s = 6
		goto a
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	cS = a2
	goto aw
ax:
	cT = 1
	cU = ay + cT
	cV = a4 | V
	bE = a1 - cT
	if bE != 0 {
		ax = cV
		ay = cU
		cP = V
		a1 = bE
		cQ = U
		goto am
	}
	bF = cV
	bG = cU
	bH = bE
	goto ay
aA:
	bM = 0
	gt = m.G1
	if gt == 2 {
		goto bQ
	}
	H = a5
	az = 16873257
	cW = bM
	cX = bM
bR:
	gC = m.G1
	if gC == 2 {
		goto bS
	}
	bN = bM
bT:
	gJ = m.G1
	if gJ == 0 {
		goto bU
	}
	a7 = cW
	v = cX
bV:
	gL = m.G1
	if gL == 0 {
		goto bW
	}
bX:
	gM = m.G1
	cZ = 0
	if base.B2i32(gM == cZ)|base.B2i32(bN == cZ) != 0 {
		goto bY
	}
bZ:
	gO = m.G1
	if gO != 0 {
		goto b0
	}
	c0 = base.B2i32(H != 2)
b1:
	a8 = c0
o:
	gP = m.G1
	if gP == 0 {
		goto b2
	}
	gQ = m.G1
	if gQ == 0 {
		goto b3
	}
	bO = H
	bP = az
b4:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(bN == 1) != 0 {
		goto b5
	}
b6:
	gU = m.G1
	if gU == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g4 = m.G1
	if g4 == 1 {
		k = bI
		l = bJ
		n = a5
		o = j
		p = T
		q = bK
		r = bL
		s = 7
		goto a
	}
	bQ = c6
	goto aB
bQ:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 16
	gx = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gx)))
	gy = *(*int32)(unsafe.Add(a, uint32(a6)))
	gz = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	H = gy
	az = gz
	cW = gB
	cX = gA
	goto bR
q:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = c5
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = c2
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = c3
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = c4
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 16
	c6 = 0
	goto p
bS:
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF - 4
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	bN = gI
	goto bT
bU:
	gK = m.G0
	cY = gK - 32
	m.G0 = cY
	a7 = 1
	v = cY
	goto bV
bW:
	switch H {
	case 0:
		goto b8
	default:
	case 6:
		a8 = a7
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = H
	goto bX
b8:
	a8 = 0
	goto o
bY:
	m.StepsLeft = b - 1
	Fn4005(m, 17976384, v)
	a = m.M
	b = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		c2 = H
		c3 = az
		c4 = a7
		c5 = 0
		goto q
	}
	goto bZ
b0:
	c0 = a7
	goto b1
b2:
	m.G0 = v + 32
	c6 = a8
	goto p
b3:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = H
	gR = *(*int32)(unsafe.Add(a, _consts[52]))
	bO = gR
	bP = v + 16
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn3992(m, bO, 17976384, bP)
	a = m.M
	b = m.StepsLeft
	c1 = 1
	gT = m.G1
	if gT == c1 {
		c2 = bO
		c3 = bP
		c4 = a8
		c5 = c1
		goto q
	}
	goto b6
b7:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	c7 = bQ
	goto aD
aE:
	ba = aA
	goto aF
aG:
	bR = 0
	g8 = m.G1
	if g8 == 2 {
		goto b9
	}
	bb = ba
	c9 = bR
ca:
	hf = m.G1
	if hf == 2 {
		goto cb
	}
	da = bR
cc:
	hm = m.G1
	if hm == 0 {
		goto cd
	}
	I = c9
	dc = bR
ce:
	hn = m.G1
	if hn == 0 {
		goto cf
	}
cg:
	hp = m.G1
	dd = 0
	if base.B2i32(hp == dd)|base.B2i32(da == dd) != 0 {
		goto ch
	}
	bS = I
ci:
	hs = m.G1
	if hs == 0 {
		goto cj
	}
ck:
	de = bS
cl:
	ht = m.G1
	if ht == 0 {
		goto cm
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	hD = m.G1
	if hD == 1 {
		k = W
		l = ba
		n = X
		o = Y
		p = T
		q = Z
		r = aa
		s = 8
		goto a
	}
	dh = dg
	goto aH
b9:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 8
	hc = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(c8)))
	he = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	bb = hd
	c9 = he
	goto ca
cn:
	hu = m.G2
	hv = *(*int32)(unsafe.Add(a, uint32(hu)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = 0
	hw = m.G2
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hy + 4
	hz = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(df))) = bb
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = I
	hA = m.G2
	hB = m.G2
	hC = *(*int32)(unsafe.Add(a, uint32(hB)))
	*(*int32)(unsafe.Add(a, uint32(hA))) = hC + 8
	dg = 0
	goto r
cb:
	hg = m.G2
	hh = m.G2
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hi - 4
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	da = hl
	goto cc
cd:
	db = *(*int32)(unsafe.Add(a, uint32(bb)))
	I = db
	dc = base.B2i32(db == 0)
	goto ce
cf:
	if dc != 0 {
		goto s
	}
	if I&3 != 0 {
		goto s
	}
	ho = *(*int32)(unsafe.Add(a, uint32(I)))
	if ho&31 == 5 {
		de = I
		goto cl
	}
s:
	goto cg
ch:
	m.StepsLeft = b - 1
	hq = Fn6093(m, I, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		goto cn
	}
	bS = hq
	goto ci
cj:
	*(*int32)(unsafe.Add(a, uint32(bb))) = bS
	goto ck
cm:
	dg = de
	goto r
aJ:
	*(*int32)(unsafe.Add(a, uint32(J))) = bU
	*(*int32)(unsafe.Add(a, uint32(J+12))) = bT
	*(*int32)(unsafe.Add(a, uint32(J+8))) = 0
	m.G0 = D + 16
	m.StepsLeft = b
	return bV
aK:
	hG = *(*int32)(unsafe.Add(a, _consts[57]))
	bW = hG
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn3992(m, bW, 16832422, 0)
	a = m.M
	b = m.StepsLeft
	hI = m.G1
	if hI == 1 {
		k = bW
		l = aC
		n = aD
		o = aE
		p = aF
		q = aG
		r = aH
		s = 9
		goto a
	}
	goto aN
aO:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bY, bZ, b0, b1, b2, g, b3, b4, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, r, l, ab, s, a4, a5, a6, a7, a8, aK, v, w, cf int32
	var cg, ch, ci, cj, ck, cl, x, cm, cn, a9, co, ba, cp, cq, d, bb int32
	var t, e, G, cr, cs, aL, ct, am, an, cu, bc, cv, cw, ao, cx, bd int32
	var be, bf, bg, o, ap, y, cy, H, cz, cA, aq, cB, cC, bh, cD, z int32
	var cE, cF, A, ar, cG, cH, cI, ac, bi, bj, cJ, cK, cL, bk, cM, bl int32
	var cN, cO, as, aM, ad, cP, cQ, cR, ae, cS, cT, bm, af, ag, ah, ai int32
	var cU, at, I, J, K, u, cV, cW, L, cX, cY, cZ, aN, c0, aO, c1 int32
	var c2, aP, c3, c4, bn, c5, au, aj, av, aw, ax, c6, c7, c8, aQ, c9 int32
	var c, bo, ay, bp, B, h, da, C, p, az, bq, br, bs, bt, db, ak int32
	var dc, bu, dd, de, aR, bv, df, aA, bw, dg, dh, aS, di, bx, by, i int32
	var bz, aT, bA, bB, aB, bC, aU, bD, bE, bF, bG, bH, dj, aV, dk, bI int32
	var dl, N, aC, aD, aE, aF, aG, dm, dn, do, aW, dp, j, dq, D, q int32
	var aH, bJ, bK, bL, bM, dr, al, ds, bN, dt, du, aX, bO, dv, aI, bP int32
	var dw, dx, E, dy, bQ, bR, bS, aY, dz, O, dA, bT, bU, dB, bV, aZ int32
	var a0, dC, a1, aJ, dD, f, bW, dE, a2, dF, bX, a3, dG, dH, dI, dJ int32
	var dK, F, dL, P, Q, R, S, T, U, V, W, X, Y, Z, aa, dM int32
	var dN, dO, dP, dQ, dR, k, dS, dT, dU int32
	n = 0
	bY = m.G1
	if bY == 2 {
		goto p
	}
	r = l0
	l = l1
	ab = l2
	s = l3
	a4 = n
	a5 = n
	a6 = n
	a7 = n
	a8 = n
	aK = n
	v = n
	w = n
q:
	cf = m.G1
	if cf == 2 {
		goto r
	}
	x = n
s:
	cm = m.G1
	if cm == 0 {
		goto t
	}
	d = a4
	bb = a5
	t = a6
	e = a7
	G = a8
u:
	cr = m.G1
	if cr == 0 {
		goto v
	}
	am = bb
	an = aK
w:
	cu = m.G1
	bc = 0
	if base.B2i32(cu == bc)|base.B2i32(x == bc) != 0 {
		goto x
	}
	ao = am
y:
	cx = m.G1
	if cx == 0 {
		goto z
	}
	bf = ao
	bg = t
A:
	o = bf
	ap = bg
	y = an
e:
	cy = m.G1
	if cy != 0 {
		goto B
	}
	H = base.B2i32(ab != 1)
C:
	cz = m.G1
	if cz == 0 {
		goto D
	}
	aq = ab
E:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(x == 1) != 0 {
		goto F
	}
	z = s
G:
	cE = m.G1
	if cE == 0 {
		goto H
	}
	A = r
	ar = aq
I:
	cG = m.G1
	if cG == 0 {
		goto J
	}
	as = A
	aM = l
	ad = z
K:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(x == 2) != 0 {
		goto L
	}
	ae = d
M:
	cS = m.G1
	if cS == 0 {
		goto N
	}
	bm = as
O:
	af = bm
	ag = aM
	ah = ad
	ai = ae
d:
	cU = m.G1
	if cU == 0 {
		goto P
	}
	at = af
	I = ag
	J = ar
	K = ah
	u = ai
Q:
	cV = m.G1
	if cV == 0 {
		goto R
	}
	L = o
S:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(x == 3) != 0 {
		goto T
	}
	aN = at
U:
	c0 = m.G1
	if c0 != 0 {
		goto V
	}
	aO = base.B2i32(aN == 0)
W:
	c1 = m.G1
	if c1 == 0 {
		goto X
	}
	aP = aO
Y:
	c3 = m.G1
	if c3 == 0 {
		goto Z
	}
	au = aP
	aj = u
	av = L
	aw = H
	ax = y
aa:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(x == 4) != 0 {
		goto ab
	}
	aQ = au
ac:
	c9 = m.G1
	if c9 == 0 {
		goto ad
	}
	bx = aQ
	by = J
	i = av
	bz = aw
	aT = e
	bA = ax
	bB = v
ae:
	aB = bx
	bC = I
	aU = by
	bD = aj
	bE = bz
	bF = bA
	bG = bB
	bH = w
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = m.G1
	if dj == 0 {
		goto ag
	}
	N = bC
	aC = bD
	aD = bE
	aE = bF
	aF = bG
	aG = bH
ah:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(x == 5) != 0 {
		goto ai
	}
	aW = aC
aj:
	dp = m.G1
	if dp == 0 {
		goto ak
	}
	bR = aW
al:
	bS = bR
	aY = i
am:
	dz = m.G1
	if dz == 0 {
		goto an
	}
	bV = bS
ao:
	aZ = bV
	a0 = aY
h:
	dC = m.G1
	if dC == 0 {
		goto ap
	}
	a1 = aZ
	aJ = a0
i:
	dD = m.G1
	if dD == 0 {
		goto aq
	}
ar:
	F = a1
b:
	dL = m.G1
	if dL == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 48
	b2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)))
	b4 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	b8 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	ca = *(*int32)(unsafe.Add(a, uint32(g)+32))
	cb = *(*int32)(unsafe.Add(a, uint32(g)+36))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+40))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	r = b3
	l = ce
	ab = b4
	s = b5
	a4 = b6
	a5 = b7
	a6 = b8
	a7 = b9
	a8 = ca
	aK = cb
	v = cc
	w = cd
	goto q
c:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = aa
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = U
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = X
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = Y
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = Z
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 48
	m.StepsLeft = b
	return 0
r:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	x = cl
	goto s
t:
	cn = m.G0
	a9 = cn - 16
	m.G0 = a9
	co = *(*int32)(unsafe.Add(a, uint32(s)))
	ba = s + 8
	cp = *(*int32)(unsafe.Add(a, uint32(ba)))
	cq = *(*int32)(unsafe.Add(a, uint32(s+4)))
	d = cq
	bb = ba
	t = cp
	e = co
	G = a9
	goto u
v:
	if t == 0 {
		goto at
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	aL = base.B2i32(127 < uint32(cs))
	if aL^base.B2i32(uint32(r) < 128) != 0 {
		goto au
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e+8)))
	am = ct
	an = aL
	goto w
at:
	o = 0
	ap = t
	y = aK
	goto e
au:
	o = 1
	ap = t
	y = aL
	goto e
x:
	m.StepsLeft = b - 1
	cv = Fn7097(m, am, r, t)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		P = r
		Q = l
		R = ab
		S = s
		T = d
		U = am
		V = t
		W = e
		X = an
		Y = v
		Z = w
		aa = 0
		goto c
	}
	ao = cv
	goto y
z:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(t+4))))
	be = base.B2i32(bd&1 == 0)
	if bd&1 == 0 {
		o = ao
		ap = be
		y = an
		goto e
	}
	bf = base.B2i32(ao == 0)
	bg = be
	goto A
B:
	H = ap
	goto C
D:
	if H != 0 {
		at = r
		I = l
		J = ab
		K = s
		u = d
		goto Q
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aq = cA
	goto E
F:
	m.StepsLeft = b - 1
	cC = Fn7097(m, aq, r, d)
	a = m.M
	b = m.StepsLeft
	bh = 1
	cD = m.G1
	if cD == bh {
		P = r
		Q = l
		R = aq
		S = s
		T = d
		U = o
		V = H
		W = e
		X = y
		Y = v
		Z = w
		aa = bh
		goto c
	}
	z = cC
	goto G
H:
	cF = *(*int32)(unsafe.Add(a, uint32(d+4)))
	A = cF & 1
	ar = base.B2i32(z == 0)
	goto I
J:
	if ar == 0 {
		goto av
	}
	cH = base.B2i32(A == 0)
	if A == 0 {
		af = cH
		ag = l
		ah = z
		ai = d
		goto d
	}
	cI = base.B2i32(o == 0)
	if o == 0 {
		af = cI
		ag = l
		ah = z
		ai = d
		goto d
	}
aw:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	bi = 8
	bj = *(*int32)(unsafe.Add(a, uint32(e+bi)))
	cJ = *(*int32)(unsafe.Add(a, uint32(bj+bi)))
	if cJ != 1 {
		goto ax
	}
ay:
	bk = 8
	cM = base.I32_div_s(ac, bk)
	bl = d + bk + cM
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	cO = int32(int64(int32(1)<<(uint(ac&7)%32)) | int64(cN))
	*(*uint8)(unsafe.Add(a, uint32(bl))) = uint8(cO)
	F = 0
	goto b
av:
	if A != 0 {
		af = A
		ag = l
		ah = z
		ai = d
		goto d
	}
	if o != 0 {
		goto aw
	}
	af = A
	ag = l
	ah = z
	ai = d
	goto d
j:
	as = d + 40
	aM = cK
	ad = ac
	goto K
ax:
	cK = base.B2i32(127 < uint32(ac))
	if 127 < uint32(ac) {
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	if 1 < cL {
		goto j
	}
	goto ay
L:
	m.StepsLeft = b - 1
	cQ = Fn7186(m, as, e, ad, ad, 0)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		P = as
		Q = aM
		R = ar
		S = ad
		T = d
		U = o
		V = H
		W = e
		X = y
		Y = v
		Z = w
		aa = 2
		goto c
	}
	ae = cQ
	goto M
N:
	cT = base.B2i32(ae < 0)
	if ae < 0 {
		F = ae
		goto b
	}
	bm = cT
	goto O
P:
	F = 0
	goto b
R:
	cW = *(*int32)(unsafe.Add(a, uint32(e+8)))
	L = cW
	goto S
T:
	m.StepsLeft = b - 1
	cY = Fn7097(m, L, at, u)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		P = at
		Q = I
		R = J
		S = K
		T = u
		U = L
		V = H
		W = e
		X = y
		Y = v
		Z = w
		aa = 3
		goto c
	}
	aN = cY
	goto U
V:
	aO = aN
	goto W
X:
	if aO != 0 {
		aZ = u
		a0 = L
		goto h
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(u+4))))
	if c2&1 != 0 {
		aZ = u
		a0 = L
		goto h
	}
	aP = base.B2i32(0 < J)
	goto Y
Z:
	if aP != 0 {
		c4 = *(*int32)(unsafe.Add(a, uint32(I)))
		bn = *(*int32)(unsafe.Add(a, uint32(e+8)))
		c5 = *(*int32)(unsafe.Add(a, uint32(bn+28)))
		au = bn
		aj = -5
		av = c4
		aw = G + 9
		ax = c5
		goto aa
	}
	bS = u
	aY = 0
	goto am
ab:
	m.StepsLeft = b - 1
	c7 = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, av, aw, au)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		P = au
		Q = I
		R = J
		S = K
		T = aj
		U = av
		V = aw
		W = e
		X = ax
		Y = v
		Z = w
		aa = 4
		goto c
	}
	aQ = c7
	goto ac
ad:
	m.StepsLeft = b - 1
	c = Fn9847(m, 44)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		F = aj
		goto b
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	ay = c + 12
	*(*int64)(unsafe.Add(a, uint32(ay))) = 0
	bp = c + 20
	*(*int32)(unsafe.Add(a, uint32(c+8))) = bp
	*(*int32)(unsafe.Add(a, uint32(c+4))) = bp
	B = G + 9
	h = B + aQ - B
	if bo < h {
		goto az
	}
aA:
	aS = 0
k:
	if aS != 0 {
		a1 = aj
		aJ = c
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = di | 2
	bx = I + 4
	by = J - 1
	i = c
	bz = B
	aT = e + 8
	bA = ay
	bB = B
	goto ae
az:
	da = *(*int32)(unsafe.Add(a, uint32(c+8)))
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	p = da - C
	az = p + h
	bq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	br = 0
	if base.B2i32(az < 24)&base.B2i32(bq <= br) == br {
		goto aB
	}
	bv = C + p
	if h != 0 {
		goto aC
	}
aD:
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(h+bv))) = uint8(df)
l:
	dh = *(*int32)(unsafe.Add(a, uint32(c+4)))
	*(*int32)(unsafe.Add(a, uint32(c+8))) = dh + p + h
	goto aA
f:
	bw = aA + p
	if h != 0 {
		goto aE
	}
aF:
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(h+bw))) = uint8(dg)
	*(*int32)(unsafe.Add(a, uint32(c+16))) = bs
	*(*int32)(unsafe.Add(a, uint32(c+4))) = aA
	goto l
aB:
	bs = az + 16
	if bs <= bq {
		goto aG
	}
	if c+20 == C {
		goto aH
	}
	bu = az + 17
	if C != 0 {
		goto aI
	}
	m.StepsLeft = b - 1
	de = Fn9847(m, bu)
	a = m.M
	b = m.StepsLeft
	aR = de
aJ:
	if aR != 0 {
		aA = aR
		goto f
	}
	aS = -5
	goto k
aG:
	bt = C + p
	if h != 0 {
		goto aK
	}
aL:
	db = 0
	*(*uint8)(unsafe.Add(a, uint32(h+bt))) = uint8(db)
	goto l
aK:
	base.MemoryCopy(m, bt, B, h)
	goto aL
aH:
	m.StepsLeft = b - 1
	ak = Fn9847(m, az+17)
	a = m.M
	b = m.StepsLeft
	if ak == 0 {
		goto aM
	}
	if p <= 0 {
		aA = ak
		goto f
	}
	if p != 0 {
		goto aN
	}
aO:
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(ak+p))) = uint8(dc)
	aA = ak
	goto f
aM:
	aS = -5
	goto k
aN:
	base.MemoryCopy(m, ak, C, p)
	goto aO
aI:
	m.StepsLeft = b - 1
	dd = Fn9850(m, C, bu)
	a = m.M
	b = m.StepsLeft
	aR = dd
	goto aJ
aC:
	base.MemoryCopy(m, bv, B, h)
	goto aD
aE:
	base.MemoryCopy(m, bw, B, h)
	goto aF
ag:
	aV = G + 9
	dk = *(*int32)(unsafe.Add(a, uint32(aB)))
	bI = *(*int32)(unsafe.Add(a, uint32(aT)))
	dl = *(*int32)(unsafe.Add(a, uint32(bI+28)))
	N = aV
	aC = bI
	aD = aV
	aE = dk
	aF = aV
	aG = dl
	goto ah
ai:
	m.StepsLeft = b - 1
	dn = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, aE, aF, aC)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		P = aB
		Q = N
		R = aU
		S = K
		T = aC
		U = i
		V = aD
		W = aT
		X = aE
		Y = aF
		Z = aG
		aa = 5
		goto c
	}
	aW = dn
	goto aj
ak:
	j = aW + aD - N
	if 0 < j {
		goto aP
	}
aQ:
	E = 0
m:
	dy = base.B2i32(E < 0)
	if E < 0 {
		a1 = E
		aJ = i
		goto i
	}
	bQ = aU - 1
	if bQ != 0 {
		aB = aB + 4
		bC = dy
		aU = bQ
		bD = E
		bE = aD
		bF = aE
		bG = aF
		bH = aG
		goto af
	}
	bR = E
	goto al
aP:
	dq = *(*int32)(unsafe.Add(a, uint32(i+8)))
	D = *(*int32)(unsafe.Add(a, uint32(i+4)))
	q = dq - D
	aH = q + j
	bJ = *(*int32)(unsafe.Add(a, uint32(i+16)))
	bK = 0
	if base.B2i32(aH < 24)&base.B2i32(bJ <= bK) == bK {
		goto aR
	}
	bO = D + q
	if j != 0 {
		goto aS
	}
aT:
	dv = 0
	*(*uint8)(unsafe.Add(a, uint32(j+bO))) = uint8(dv)
n:
	dx = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = dx + q + j
	goto aQ
g:
	bP = aI + q
	if j != 0 {
		goto aU
	}
aV:
	dw = 0
	*(*uint8)(unsafe.Add(a, uint32(j+bP))) = uint8(dw)
	*(*int32)(unsafe.Add(a, uint32(i+16))) = bL
	*(*int32)(unsafe.Add(a, uint32(i+4))) = aI
	goto n
aR:
	bL = aH + 16
	if bL <= bJ {
		goto aW
	}
	if i+20 == D {
		goto aX
	}
	bN = aH + 17
	if D != 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	du = Fn9847(m, bN)
	a = m.M
	b = m.StepsLeft
	aX = du
aZ:
	if aX != 0 {
		aI = aX
		goto g
	}
	E = -5
	goto m
aW:
	bM = D + q
	if j != 0 {
		goto a0
	}
a1:
	dr = 0
	*(*uint8)(unsafe.Add(a, uint32(j+bM))) = uint8(dr)
	goto n
a0:
	base.MemoryCopy(m, bM, N, j)
	goto a1
aX:
	m.StepsLeft = b - 1
	al = Fn9847(m, aH+17)
	a = m.M
	b = m.StepsLeft
	if al == 0 {
		goto a2
	}
	if q <= 0 {
		aI = al
		goto g
	}
	if q != 0 {
		goto a3
	}
a4:
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(al+q))) = uint8(ds)
	aI = al
	goto g
a2:
	E = -5
	goto m
a3:
	base.MemoryCopy(m, al, D, q)
	goto a4
aY:
	m.StepsLeft = b - 1
	dt = Fn9850(m, D, bN)
	a = m.M
	b = m.StepsLeft
	aX = dt
	goto aZ
aS:
	base.MemoryCopy(m, bO, N, j)
	goto aT
aU:
	base.MemoryCopy(m, bP, N, j)
	goto aV
an:
	m.StepsLeft = b - 1
	O = Fn9847(m, 44)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		*(*int32)(unsafe.Add(a, uint32(O))) = 9
		bT = O + 8
		*(*int32)(unsafe.Add(a, uint32(bT))) = 0
		*(*int32)(unsafe.Add(a, uint32(O+4))) = aY
		bU = K + 16
		dB = *(*int32)(unsafe.Add(a, uint32(bU)))
		*(*int32)(unsafe.Add(a, uint32(bU))) = bT
		*(*int32)(unsafe.Add(a, uint32(dB))) = O
		bV = O
		goto ao
	}
	dA = *(*int32)(unsafe.Add(a, uint32(K+16)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = 0
	F = -5
	goto b
ap:
	F = 0
	goto b
aq:
	if aJ == 0 {
		goto o
	}
	f = aJ
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 2 <= uint32(bW-8) {
		goto a6
	}
	dF = *(*int32)(unsafe.Add(a, uint32(f+4)))
	m.StepsLeft = b - 1
	Fn7157(m, dF)
	a = m.M
	b = m.StepsLeft
	bX = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn9848(m, f)
	a = m.M
	b = m.StepsLeft
	if bX != 0 {
		f = bX
		goto a5
	}
o:
	goto ar
a:
	m.StepsLeft = b - 1
	Fn9848(m, f)
	a = m.M
	b = m.StepsLeft
	goto o
a7:
	dK = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn7157(m, dK)
	a = m.M
	b = m.StepsLeft
	goto a
a8:
	dJ = *(*int32)(unsafe.Add(a, uint32(f+36)))
	m.StepsLeft = b - 1
	Fn9848(m, dJ)
	a = m.M
	b = m.StepsLeft
	goto a
a9:
	dI = *(*int32)(unsafe.Add(a, uint32(f+24)))
	m.StepsLeft = b - 1
	Fn7157(m, dI)
	a = m.M
	b = m.StepsLeft
	goto a
ba:
	dH = *(*int32)(unsafe.Add(a, uint32(f+8)))
	m.StepsLeft = b - 1
	Fn7157(m, dH)
	a = m.M
	b = m.StepsLeft
	goto a
bb:
	a3 = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if a3 == 0 {
		goto a
	}
	dG = *(*int32)(unsafe.Add(a, uint32(a3)))
	m.StepsLeft = b - 1
	Fn9848(m, dG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn9848(m, a3)
	a = m.M
	b = m.StepsLeft
	goto a
a6:
	switch bW {
	case 0:
	case 1:
		goto bb
	default:
		goto a
	case 4:
		goto a8
	case 5:
		goto ba
	case 6:
		goto a9
	case 7:
		goto a7
	}
	dE = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if dE == 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if a2 == 0 {
		goto a
	}
	if a2 == f+20 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn9848(m, a2)
	a = m.M
	b = m.StepsLeft
	goto a
as:
	m.G0 = G + 16
	m.StepsLeft = b
	return F
}
func Fn7200(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, d1, d2, d3, d4, d5, af, d6, d7, d8, d9, bz, ci, F, bA, ea int32
	var eb, ec, ed, ee, ef, eg, e, eh, ei, ag, ah, c, ej, cj, ai, ek int32
	var el, em, en, eo, bB, ep, eq, er, G, ck, cl, es, et, eu, ev, ew int32
	var ex, ey, H, ez, eA, cm, cn, p, co, I, eB, eC, eD, cp, eE, eF int32
	var bC, eG, aj, eH, J, eI, eJ, cq, eK, ak, eL, cr, eM, al, eN, eO int32
	var eP, bD, eQ, bE, eR, eS, eT, am, an, ao, eU, eV, eW, eX, eY, eZ int32
	var bF, e0, e1, e2, cs, e3, d, e4, e5, e6, ap, e7, ct, e8, e9, cu int32
	var bG, fa, K, fb, fc, fd, fe, ff, v, fg, fh, fi, fj, fk, fl, aq int32
	var ar, as, cv, bH, cw, fm, fn, fo, fp, fq, fr, fs, L, ft, fu, at int32
	var au, N, fv, cx, fw, fx, av, fy, aw, fz, cy, cz, O, fA, bI, fB int32
	var bJ, fC, fD, cA, fE, bK, fF, ax, fG, fH, fI, ay, fJ, w, cB, fK int32
	var fL, fM, az, fN, aA, aB, aC, fO, fP, fQ, fR, fS, fT, x, fU, fV int32
	var fW, cC, cD, fX, aD, fY, P, fZ, f0, q, f1, bL, f2, f3, f4, f5 int32
	var f6, f7, f8, cE, f9, ga, gb, gc, gd, ge, gf, cF, gg, cG, cH, Q int32
	var cI, gh, gi, cJ, gj, gk, cK, bM, gl, gm, gn, gp, gq, gr, cL, gs int32
	var gt, gu, gv, gw, cM, gx, aE, gy, cN, bN, gz, R, gA, gB, gC, gD int32
	var gE, y, gF, gG, gH, gI, gJ, gK, aF, aG, aH, cO, bO, cP, gL, gM int32
	var gN, gO, gP, gQ, gR, S, gS, gT, aI, aJ, T, gU, cQ, gV, gW, aK int32
	var gX, aL, gY, cR, cS, U, gZ, bP, g0, bQ, g1, g2, cT, g3, bR, g4 int32
	var aM, g5, g6, g7, aN, g8, z, cU, g9, ha, hb, aO, hc, aP, aQ, aR int32
	var hd, he, hf, hg, hh, hi, A, hj, hk, hl, cV, hm, V, hn, cW, cX int32
	var k, aS, ho, aT, hp, hq, hr, hs, ht, aU, hu, hv, hw, hx, l, cY int32
	var bS, cZ, hy, hz, hA, hB, hC, hD, hE, bT, hF, hG, c0, aV, W, hH int32
	var aW, c1, bU, X, hI, c2, c3, hJ, hK, aX, hL, hM, c4, hN, B, c5 int32
	var c6, c7, bV, bW, hO, c8, c9, hP, hQ, da, hR, hS, db, dc, dd, hT int32
	var hU, hV, hW, hX, hY, aY, hZ, h0, h1, h2, h3, h4, h5, h6, bX, h7 int32
	var de, df, bY, dg, bZ, h8, h9, ia, ib, ic, id, b0, ie, ig, ih, aZ int32
	var dh, di, ii, ij, ik, il, im, in, io, dj, ip, iq, dk, Y, b1, ir int32
	var dl, is, it, dm, iu, dn, iv, do, a0, iw, ix, iy, iz, iA, iB, b2 int32
	var iC, iD, iE, dp, iF, n, iG, iH, dq, iI, iJ, iK, iL, iM, a1, iN int32
	var iO, iP, iQ, a2, C, D, dr, iR, iS, iT, iU, iV, iW, iX, ds, iY int32
	var dt, du, iZ, i0, i1, i2, dv, b3, b4, a3, dw, b5, b6, i3, dx, i4 int32
	var i5, dy, i6, i7, i8, i9, ja, jb, jc, a4, jd, je, jf, dz, jg, Z int32
	var jh, dA, b7, ji, jj, jk, dB, a5, b8, b9, jl, a6, ca, cb, jm, jn int32
	var jo, dC, jp, a7, a8, jq, jr, js, jt, ju, jv, dD, jw, jx, a9, ba int32
	var jy, jz, jA, jB, jC, jD, jE, aa, jF, dE, jG, jH, r, jI, dF, jJ int32
	var jK, jL, jM, jN, jO, jP, bb, bc, jQ, jR, jS, jT, jU, jV, dG, jW int32
	var jX, jY, jZ, j0, dH, cc, cd, ce, j1, j2, dI, j3, dJ, j4, bd, be int32
	var j5, j6, j7, j8, j9, ka, dK, kb, kc, bf, bg, kd, ke, kf, kg, kh int32
	var ki, kj, ab, kk, dL, kl, km, s, kn, dM, ko, kp, kq, kr, ks, kt int32
	var ku, bh, bi, kv, kw, kx, ky, kz, kA, dN, kB, kC, kD, kE, kF, bj int32
	var bk, E, bl, kG, kH, kI, dO, kJ, kK, kL, dP, kM, bm, bn, kN, kO int32
	var kP, kQ, kR, kS, dQ, kT, kU, bo, bp, kV, kW, kX, kY, kZ, k0, k1 int32
	var ac, k2, dR, k3, k4, t, k5, dS, k6, k7, k8, k9, la, lb, lc, bq int32
	var br, ld, le, lf, lg, lh, li, dT, lj, lk, ll, lm, ln, bs, bt, cf int32
	var dU, lo, lp, ad, lq, lr, ls, dV, lt, lu, lv, dW, lw, cg, ch, lx int32
	var ly, lz, lA, lB, lC, dX, lD, lE, bu, bv, lF, lG, lH, lI, lJ, lK int32
	var lL, ae, lM, dY, lN, lO, u, lP, dZ, lQ, lR, lS, lT, lU, lV, lW int32
	var bw, bx, lX, lY, lZ, l1, l2, l3, d0, l4, l5, l6, l7, l8, f, g int32
	var h, i, j, l9, ma, mb, mc, md, me, by, mf, mg, mh int32
	_, _, _, _, _ = hN, jL, kq, k8, lS
	o = 0
	d1 = m.G1
	if d1 == 2 {
		goto A
	}
	bz = l0
	ci = o
	F = o
	bA = o
B:
	ea = m.G1
	if ea == 2 {
		goto C
	}
	e = o
D:
	eh = m.G1
	if eh == 0 {
		goto E
	}
	ah = bz
	c = ci
F:
	ej = m.G1
	cj = 0
	if base.B2i32(ej == cj)|base.B2i32(e == cj) != 0 {
		goto G
	}
	d = bA
H:
	e4 = m.G1
	if e4 == 0 {
		goto I
	}
	ap = ah
J:
	e7 = m.G1
	if e7 == 0 {
		goto K
	}
	bG = ap
L:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(e == 1) != 0 {
		goto M
	}
	aD = bG
N:
	fY = m.G1
	if fY != 0 {
		goto O
	}
	P = base.B2i32(0 <= aD)
P:
	fZ = m.G1
	if fZ == 0 {
		goto Q
	}
	q = aD
R:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(e == 2) != 0 {
		goto S
	}
	aE = P
T:
	gy = m.G1
	if gy == 0 {
		goto U
	}
	bN = aE
V:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(e == 3) != 0 {
		goto W
	}
	V = q
X:
	hn = m.G1
	if hn == 0 {
		goto Y
	}
	cX = bN
Z:
	k = V
	aS = cX
aa:
	ho = m.G1
	if base.B2i32(ho == 0)|base.B2i32(e == 4) != 0 {
		goto ab
	}
ac:
	h3 = m.G1
	if h3 == 0 {
		goto ad
	}
ae:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(e == 5) != 0 {
		goto af
	}
	bX = aS
ag:
	h7 = m.G1
	if h7 == 0 {
		goto ah
	}
	bZ = bX
ai:
	h8 = m.G1
	if base.B2i32(h8 == 0)|base.B2i32(e == 6) != 0 {
		goto aj
	}
	n = bZ
ak:
	iG = m.G1
	if iG|n == 0 {
		bs = k
		bt = c
		cf = n
		dU = d
		goto al
	}
	iH = m.G1
	if base.B2i32(iH == 0)|base.B2i32(e == 7) != 0 {
		goto am
	}
	Z = k
an:
	jh = m.G1
	if jh == 0 {
		goto ao
	}
	b7 = d
ap:
	ji = m.G1
	if base.B2i32(ji == 0)|base.B2i32(e == 8) != 0 {
		goto aq
	}
	dB = b7
ar:
	a5 = Z
	b8 = n
	b9 = dB
m:
	jl = m.G1
	if jl == 0 {
		goto as
	}
	a6 = a5
	ca = b8
	cb = b9
at:
	jm = m.G1
	if jm == 0 {
		goto au
	}
	a7 = a6
	a8 = c
av:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(e == 9) != 0 {
		goto aw
	}
ax:
	j0 = m.G1
	if j0 == 0 {
		goto ay
	}
	dH = a7
	cc = a8
	cd = ca
	ce = cb
az:
	j1 = m.G1
	if j1 == 0 {
		goto aA
	}
	bd = dH
	be = cc
aB:
	j5 = m.G1
	if base.B2i32(j5 == 0)|base.B2i32(e == 10) != 0 {
		goto aC
	}
aD:
	kF = m.G1
	if kF == 0 {
		goto aE
	}
	bj = bd
	bk = be
	E = cd
	bl = ce
aF:
	kG = m.G1
	if base.B2i32(kG == 0)|base.B2i32(e == 11) != 0 {
		goto aG
	}
	dO = bj
aH:
	kJ = m.G1
	if kJ == 0 {
		goto aI
	}
	bm = dO
	bn = bk
aJ:
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(e == 12) != 0 {
		goto aK
	}
aL:
	ln = m.G1
	if ln == 0 {
		goto aM
	}
	bs = bm
	bt = bn
	cf = E
	dU = bl
al:
	lo = m.G1
	if lo == 0 {
		goto aN
	}
	ad = dU
aO:
	lq = m.G1
	if base.B2i32(lq == 0)|base.B2i32(e == 13) != 0 {
		goto aP
	}
	dV = bs
aQ:
	lt = m.G1
	if lt == 0 {
		goto aR
	}
	cg = dV
	ch = bt
aS:
	lx = m.G1
	if base.B2i32(lx == 0)|base.B2i32(e == 14) != 0 {
		goto aT
	}
aU:
	l8 = m.G1
	if l8 == 0 {
		goto aV
	}
	base.Wasm_trap_unreachable()
	for {
	}
A:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 16
	d5 = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(d5)))
	d6 = *(*int32)(unsafe.Add(a, uint32(af)))
	d7 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bz = d6
	ci = d7
	F = d9
	bA = d8
	goto B
a:
	l9 = m.G2
	ma = *(*int32)(unsafe.Add(a, uint32(l9)))
	*(*int32)(unsafe.Add(a, uint32(ma))) = j
	mb = m.G2
	mc = m.G2
	md = *(*int32)(unsafe.Add(a, uint32(mc)))
	*(*int32)(unsafe.Add(a, uint32(mb))) = md + 4
	me = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(me)))
	*(*int32)(unsafe.Add(a, uint32(by))) = f
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(by)+12)) = i
	mf = m.G2
	mg = m.G2
	mh = *(*int32)(unsafe.Add(a, uint32(mg)))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mh + 16
	m.StepsLeft = b
	return 0
C:
	eb = m.G2
	ec = m.G2
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(eb))) = ed - 4
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	e = eg
	goto D
E:
	ei = m.G0
	ag = ei - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bz
	ah = ag + 12
	c = ag
	goto F
G:
	ai = 0
	ek = m.G1
	if ek == 2 {
		goto aW
	}
	G = ah
	ck = ai
	cl = ai
aX:
	es = m.G1
	if es == 2 {
		goto aY
	}
	H = ai
aZ:
	ez = m.G1
	if ez == 0 {
		goto a0
	}
	p = ck
	co = ai
	I = cl
a1:
	eB = m.G1
	if eB == 0 {
		goto a2
	}
a3:
	eD = m.G1
	cp = 0
	if base.B2i32(eD == cp)|base.B2i32(H == cp) != 0 {
		goto a4
	}
	bC = p
a5:
	eG = m.G1
	if eG == 0 {
		goto a6
	}
a7:
	aj = bC
a8:
	eH = m.G1
	if eH != 0 {
		goto a9
	}
	J = I + 12
ba:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(H == 1) != 0 {
		goto bb
	}
	ak = aj
bc:
	eL = m.G1
	if eL == 0 {
		goto bd
	}
	al = ak
be:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(H == 2) != 0 {
		goto bf
	}
bg:
	eP = m.G1
	if eP == 0 {
		goto bh
	}
	bD = al
bi:
	eQ = m.G1
	if eQ == 0 {
		goto bj
	}
	bE = bD
bk:
	eR = m.G1
	if base.B2i32(eR == 0)|base.B2i32(H == 3) != 0 {
		goto bl
	}
bm:
	eT = m.G1
	if eT == 0 {
		goto bn
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	e3 = m.G1
	if e3 == 1 {
		f = ah
		g = c
		h = F
		i = bA
		j = 0
		goto a
	}
	d = cs
	goto H
aW:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(bB)))
	eq = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	er = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	G = ep
	ck = eq
	cl = er
	goto aX
b:
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = ao
	eW = m.G2
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = eY + 4
	eZ = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = am
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = I
	e0 = m.G2
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e2 + 12
	cs = 0
	goto n
aY:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	H = ey
	goto aZ
a0:
	eA = m.G0
	cm = eA - 16
	m.G0 = cm
	cn = *(*int32)(unsafe.Add(a, uint32(G)))
	p = cn
	co = base.B2i32(cn == 0)
	I = cm
	goto a1
a2:
	if co != 0 {
		goto o
	}
	if p&3 != 0 {
		goto o
	}
	eC = *(*int32)(unsafe.Add(a, uint32(p)))
	if eC&31 == 5 {
		aj = p
		goto a8
	}
o:
	goto a3
a4:
	m.StepsLeft = b - 1
	eE = Fn6093(m, p, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		am = G
		an = p
		ao = 0
		goto b
	}
	bC = eE
	goto a5
a6:
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	goto a7
a9:
	J = G
	goto ba
bb:
	m.StepsLeft = b - 1
	eJ = Fn7613(m, aj, J)
	a = m.M
	b = m.StepsLeft
	cq = 1
	eK = m.G1
	if eK == cq {
		am = J
		an = aj
		ao = cq
		goto b
	}
	ak = eJ
	goto bc
bd:
	if ak != 0 {
		bD = ak
		goto bi
	}
	cr = *(*int32)(unsafe.Add(a, _consts[52]))
	eM = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if eM != 0 {
		bE = cr
		goto bk
	}
	al = cr
	goto be
bf:
	m.StepsLeft = b - 1
	Fn3992(m, al, 16867886, 0)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		am = J
		an = al
		ao = 2
		goto b
	}
	goto bg
bh:
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	m.G0 = I + 16
	cs = bD
	goto n
bl:
	m.StepsLeft = b - 1
	Fn3992(m, bE, 16831842, 0)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		am = J
		an = bE
		ao = 3
		goto b
	}
	goto bm
bn:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5+12)))
	ap = base.B2i32(e6 != 1)
	goto J
K:
	if ap != 0 {
		cu = ap
		goto p
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e8 = base.B2i32(ct != 45)
	if ct != 45 {
		cu = e8
		goto p
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[63]))
	a5 = e9
	b8 = F
	b9 = d
	goto m
p:
	bG = cu
	goto L
M:
	K = 0
	fb = m.G1
	if fb == 2 {
		goto bo
	}
	aq = d
	ar = 67108868
	as = K
	cv = K
	bH = K
	cw = K
bp:
	fm = m.G1
	if fm == 2 {
		goto bq
	}
	L = K
br:
	ft = m.G1
	if ft == 0 {
		goto bs
	}
	au = cv
	N = cw
bt:
	fv = m.G1
	cx = 0
	if base.B2i32(fv == cx)|base.B2i32(L == cx) != 0 {
		goto bu
	}
	av = au
bv:
	fy = m.G1
	if fy != 0 {
		goto bw
	}
	aw = base.B2i32(av != -1)
bx:
	fz = m.G1
	if fz == 0 {
		goto by
	}
	cy = aw
bz:
	cz = av
	O = cy
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = m.G1
	if fA == 0 {
		goto bB
	}
	bJ = cz
bC:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(L == 1) != 0 {
		goto bD
	}
	bK = bJ
bE:
	fF = m.G1
	if fF == 0 {
		goto bF
	}
	ax = O
bG:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(L == 2) != 0 {
		goto bH
	}
	ay = bK
bI:
	fJ = m.G1
	if base.B2i32(fJ == 0)&base.B2i32(ay == -1) != 0 {
		cz = ay
		O = ax
		goto bA
	}
	w = ay
	cB = ax
bJ:
	fK = m.G1
	if base.B2i32(fK == 0)&base.B2i32(2 < uint32(w)) != 0 {
		az = w
		goto i
	}
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(L == 3) != 0 {
		goto bK
	}
bL:
	az = w
i:
	fN = m.G1
	if fN == 0 {
		goto bM
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	cD = 1
	fX = m.G1
	if fX == cD {
		f = bG
		g = c
		h = F
		i = d
		j = cD
		goto a
	}
	aD = cC
	goto N
bo:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 24
	ff = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(v)))
	fh = *(*int32)(unsafe.Add(a, uint32(v)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(v)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(v)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(v)+20))
	fl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aq = fg
	ar = fl
	as = fh
	cv = fi
	bH = fj
	cw = fk
	goto bp
c:
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = aC
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 4
	fT = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aq
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = N
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW + 24
	cC = 0
	goto q
bq:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	L = fs
	goto br
bs:
	fu = m.G0
	at = fu - 32
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = as
	au = at + 16
	N = at
	goto bt
bu:
	m.StepsLeft = b - 1
	fw = Fn9733(m, aq, ar, au)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		aA = au
		aB = bH
		aC = 0
		goto c
	}
	av = fw
	goto bv
bw:
	aw = bH
	goto bx
by:
	if aw != 0 {
		w = av
		cB = aw
		goto bJ
	}
	cy = 0
	goto bz
bB:
	bI = -1
	fB = *(*int32)(unsafe.Add(a, _consts[33]))
	if fB != 6 {
		az = bI
		goto i
	}
	if 9999 < uint32(O) {
		az = bI
		goto i
	}
	bJ = bI
	goto bC
bD:
	m.StepsLeft = b - 1
	fD = Fn9704(m)
	a = m.M
	b = m.StepsLeft
	cA = 1
	fE = m.G1
	if fE == cA {
		aA = bJ
		aB = O
		aC = cA
		goto c
	}
	bK = fD
	goto bE
bF:
	*(*int32)(unsafe.Add(a, uint32(N))) = as
	ax = O + 1
	goto bG
bH:
	m.StepsLeft = b - 1
	fH = Fn9733(m, aq, ar, N)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		aA = bK
		aB = ax
		aC = 2
		goto c
	}
	ay = fH
	goto bI
bK:
	m.StepsLeft = b - 1
	Fn5003(m, w)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		aA = w
		aB = cB
		aC = 3
		goto c
	}
	goto bL
bM:
	m.G0 = N + 32
	cC = az
	goto q
O:
	P = F
	goto P
Q:
	if P != 0 {
		k = aD
		aS = P
		goto aa
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[33]))
	q = f0
	goto R
S:
	bL = 0
	f2 = m.G1
	if f2 == 2 {
		goto bN
	}
	cE = bL
bO:
	f9 = m.G1
	if f9 == 2 {
		goto bP
	}
	cF = bL
bQ:
	gg = m.G1
	if gg == 0 {
		goto bR
	}
	cH = q
	Q = cE
	cI = bL
bS:
	gh = m.G1
	if gh == 0 {
		goto bT
	}
bU:
	gi = m.G1
	cJ = 0
	if base.B2i32(gi == cJ)|base.B2i32(cF == cJ) != 0 {
		goto bV
	}
bW:
	gk = m.G1
	if gk != 0 {
		goto bX
	}
	cK = 1
bY:
	bM = cK
r:
	gl = m.G1
	if gl == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gx = m.G1
	if gx == 1 {
		f = q
		g = c
		h = P
		i = d
		j = 2
		goto a
	}
	aE = cM
	goto T
bN:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	cE = f8
	goto bO
b0:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = 0
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	cL = 4
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + cL
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = Q
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw + cL
	cM = 0
	goto s
bP:
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc - 4
	gd = m.G2
	ge = *(*int32)(unsafe.Add(a, uint32(gd)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	cF = gf
	goto bQ
bR:
	cG = q - 33
	cH = cG
	Q = 0
	cI = base.B2i32(15 < uint32(cG))
	goto bS
bT:
	if cI != 0 {
		bM = Q
		goto r
	}
	if int32(1)<<(uint(cH)%32)&33025 == 0 {
		bM = Q
		goto r
	}
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn4579(m)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		goto b0
	}
	goto bW
bX:
	cK = Q
	goto bY
bZ:
	cM = bM
	goto s
U:
	cN = base.B2i32(aE == 0)
	if aE == 0 {
		a6 = q
		ca = cN
		cb = d
		goto at
	}
	bN = cN
	goto V
W:
	R = 0
	gA = m.G1
	if gA == 2 {
		goto b1
	}
	aF = d
	aG = 67108868
	aH = R
	cO = R
	bO = R
	cP = R
b2:
	gL = m.G1
	if gL == 2 {
		goto b3
	}
	S = R
b4:
	gS = m.G1
	if gS == 0 {
		goto b5
	}
	aJ = cO
	T = cP
b6:
	gU = m.G1
	cQ = 0
	if base.B2i32(gU == cQ)|base.B2i32(S == cQ) != 0 {
		goto b7
	}
	aK = aJ
b8:
	gX = m.G1
	if gX != 0 {
		goto b9
	}
	aL = base.B2i32(aK != -1)
ca:
	gY = m.G1
	if gY == 0 {
		goto cb
	}
	cR = aL
cc:
	cS = aK
	U = cR
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gZ = m.G1
	if gZ == 0 {
		goto ce
	}
	bQ = cS
cf:
	g1 = m.G1
	if base.B2i32(g1 == 0)|base.B2i32(S == 1) != 0 {
		goto cg
	}
	bR = bQ
ch:
	g4 = m.G1
	if g4 == 0 {
		goto ci
	}
	aM = U
cj:
	g5 = m.G1
	if base.B2i32(g5 == 0)|base.B2i32(S == 2) != 0 {
		goto ck
	}
	aN = bR
cl:
	g8 = m.G1
	if base.B2i32(g8 == 0)&base.B2i32(aN == -1) != 0 {
		cS = aN
		U = aM
		goto cd
	}
	z = aN
	cU = aM
cm:
	g9 = m.G1
	if base.B2i32(g9 == 0)&base.B2i32(2 < uint32(z)) != 0 {
		aO = z
		goto j
	}
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(S == 3) != 0 {
		goto cn
	}
co:
	aO = z
j:
	hc = m.G1
	if hc == 0 {
		goto cp
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	hm = m.G1
	if hm == 1 {
		f = q
		g = c
		h = bN
		i = d
		j = 3
		goto a
	}
	V = cV
	goto X
b1:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 24
	gE = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(y)))
	gG = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gH = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(y)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(y)+20))
	gK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aF = gF
	aG = gK
	aH = gG
	cO = gH
	bO = gI
	cP = gJ
	goto b2
d:
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	*(*int32)(unsafe.Add(a, uint32(he))) = aR
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 4
	hi = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aF
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = T
	hj = m.G2
	hk = m.G2
	hl = *(*int32)(unsafe.Add(a, uint32(hk)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = hl + 24
	cV = 0
	goto t
b3:
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO - 4
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	S = gR
	goto b4
b5:
	gT = m.G0
	aI = gT - 32
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = aH
	aJ = aI + 16
	T = aI
	goto b6
b7:
	m.StepsLeft = b - 1
	gV = Fn9733(m, aF, aG, aJ)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		aP = aJ
		aQ = bO
		aR = 0
		goto d
	}
	aK = gV
	goto b8
b9:
	aL = bO
	goto ca
cb:
	if aL != 0 {
		z = aK
		cU = aL
		goto cm
	}
	cR = 0
	goto cc
ce:
	bP = -1
	g0 = *(*int32)(unsafe.Add(a, _consts[33]))
	if g0 != 6 {
		aO = bP
		goto j
	}
	if 9999 < uint32(U) {
		aO = bP
		goto j
	}
	bQ = bP
	goto cf
cg:
	m.StepsLeft = b - 1
	g2 = Fn9704(m)
	a = m.M
	b = m.StepsLeft
	cT = 1
	g3 = m.G1
	if g3 == cT {
		aP = bQ
		aQ = U
		aR = cT
		goto d
	}
	bR = g2
	goto ch
ci:
	*(*int32)(unsafe.Add(a, uint32(T))) = aH
	aM = U + 1
	goto cj
ck:
	m.StepsLeft = b - 1
	g6 = Fn9733(m, aF, aG, T)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		aP = bR
		aQ = aM
		aR = 2
		goto d
	}
	aN = g6
	goto cl
cn:
	m.StepsLeft = b - 1
	Fn5003(m, z)
	a = m.M
	b = m.StepsLeft
	hb = m.G1
	if hb == 1 {
		aP = z
		aQ = cU
		aR = 3
		goto d
	}
	goto co
cp:
	m.G0 = T + 32
	cV = aO
	goto t
Y:
	cW = base.B2i32(V < 0)
	if V < 0 {
		dH = V
		cc = c
		cd = cW
		ce = d
		goto az
	}
	cX = cW
	goto Z
ab:
	aT = 0
	hp = m.G1
	if hp == 2 {
		goto cq
	}
	l = k
	cY = aT
	bS = aT
	cZ = aT
cr:
	hy = m.G1
	if hy == 2 {
		goto cs
	}
	bT = aT
ct:
	hF = m.G1
	if hF == 0 {
		goto cu
	}
	aV = cY
	W = cZ
cv:
	hH = m.G1
	if hH == 0 {
		goto cw
	}
	bU = aV
	X = bS
cx:
	hI = m.G1
	c2 = 0
	if base.B2i32(hI == c2)|base.B2i32(bT == c2) != 0 {
		goto cy
	}
	aX = bU
cz:
	hL = m.G1
	if hL == 0 {
		goto cA
	}
	c6 = aX
	c7 = X
cB:
	bV = c6
	bW = c7
u:
	hO = m.G1
	if hO == 0 {
		goto cC
	}
	c8 = bV
	c9 = bW
cD:
	hP = m.G1
	if hP == 0 {
		goto cE
	}
cF:
	hQ = m.G1
	if base.B2i32(hQ == 0)|base.B2i32(bT == 1) != 0 {
		goto cG
	}
cH:
	hS = m.G1
	if hS == 0 {
		goto cI
	}
v:
	h2 = m.G1
	if h2 == 1 {
		f = k
		g = c
		h = aS
		i = d
		j = 4
		goto a
	}
	goto ac
cq:
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs - 16
	ht = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(ht)))
	hu = *(*int32)(unsafe.Add(a, uint32(aU)))
	hv = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	hx = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	l = hu
	cY = hx
	bS = hv
	cZ = hw
	goto cr
w:
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = dd
	hV = m.G2
	hW = m.G2
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hX + 4
	hY = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = l
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = db
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = dc
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = W
	hZ = m.G2
	h0 = m.G2
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)))
	*(*int32)(unsafe.Add(a, uint32(hZ))) = h1 + 16
	goto v
cs:
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB - 4
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	bT = hE
	goto ct
cu:
	hG = m.G0
	c0 = hG - 16
	m.G0 = c0
	aV = base.B2i32(l < 0)
	W = c0
	goto cv
cw:
	if aV != 0 {
		bV = aV
		bW = bS
		goto u
	}
	aW = *(*int32)(unsafe.Add(a, _consts[64]))
	c1 = base.B2i32(uint32(l) <= uint32(aW))
	if uint32(l) <= uint32(aW) {
		bV = c1
		bW = aW
		goto u
	}
	bU = c1
	X = aW
	goto cx
cy:
	c3 = 0
	m.StepsLeft = b - 1
	hJ = Fn9686(m, l, 3, c3)
	a = m.M
	b = m.StepsLeft
	hK = m.G1
	if hK == 1 {
		db = bU
		dc = X
		dd = c3
		goto w
	}
	aX = hJ
	goto cz
cA:
	if aX == -1 {
		goto cJ
	}
cK:
	c4 = X
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = 18690232
	B = *(*int32)(unsafe.Add(a, _consts[64]))
	if c4 == B {
		goto cM
	}
	c5 = B
cN:
	*(*int32)(unsafe.Add(a, _consts[64])) = c5
	if uint32(B) < uint32(l) {
		c4 = B
		goto cL
	}
	c6 = B
	c7 = B
	goto cB
cJ:
	hM = *(*int32)(unsafe.Add(a, _consts[33]))
	if hM == 8 {
		c8 = aX
		c9 = X
		goto cD
	}
	goto cK
cM:
	c5 = l
	goto cN
cC:
	m.G0 = W + 16
	goto v
cE:
	*(*int32)(unsafe.Add(a, uint32(W))) = l
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn4012(m, 16953952, W)
	a = m.M
	b = m.StepsLeft
	da = 1
	hR = m.G1
	if hR == da {
		db = c8
		dc = c9
		dd = da
		goto w
	}
	goto cH
cI:
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto ae
af:
	m.StepsLeft = b - 1
	h5 = Fn9686(m, k, 4, c)
	a = m.M
	b = m.StepsLeft
	h6 = m.G1
	if h6 == 1 {
		f = k
		g = c
		h = aS
		i = d
		j = 5
		goto a
	}
	bX = h5
	goto ag
ah:
	de = 0
	df = base.B2i32(de <= bX)
	if df == de {
		goto cO
	}
	dg = df
cP:
	bZ = dg
	goto ai
cO:
	bY = *(*int32)(unsafe.Add(a, _consts[33]))
	if bY != 58 {
		bj = k
		bk = c
		E = bY
		bl = d
		goto aF
	}
	dg = bY
	goto cP
aj:
	h9 = m.G1
	if h9 == 2 {
		goto cQ
	}
	aZ = k
	dh = o
	di = o
cR:
	ii = m.G1
	if ii == 2 {
		goto cS
	}
	dj = o
cT:
	ip = m.G1
	if ip == 0 {
		goto cU
	}
	Y = dh
	b1 = di
cV:
	ir = m.G1
	dl = 0
	if base.B2i32(ir == dl)|base.B2i32(dj == dl) != 0 {
		goto cW
	}
	dm = aZ
cX:
	iu = m.G1
	if iu == 0 {
		goto cY
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	iF = m.G1
	if iF == 1 {
		f = k
		g = c
		h = bZ
		i = d
		j = 6
		goto a
	}
	n = dp
	goto ak
cQ:
	ia = m.G2
	ib = m.G2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = ic - 12
	id = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(id)))
	ie = *(*int32)(unsafe.Add(a, uint32(b0)))
	ig = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	aZ = ie
	dh = ih
	di = ig
	goto cR
cZ:
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = 0
	iy = m.G2
	iz = m.G2
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iA + 4
	iB = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(iB)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = b1
	*(*int32)(unsafe.Add(a, uint32(b2)+8)) = Y
	iC = m.G2
	iD = m.G2
	iE = *(*int32)(unsafe.Add(a, uint32(iD)))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iE + 12
	dp = 0
	goto x
cS:
	ij = m.G2
	ik = m.G2
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(ij))) = il - 4
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = *(*int32)(unsafe.Add(a, uint32(in)))
	dj = io
	goto cT
cU:
	iq = m.G0
	dk = iq - 144
	m.G0 = dk
	Y = dk
	b1 = 0
	goto cV
cW:
	m.StepsLeft = b - 1
	is = Fn9691(m, aZ, Y)
	a = m.M
	b = m.StepsLeft
	it = m.G1
	if it == 1 {
		goto cZ
	}
	dm = is
	goto cX
cY:
	if dm < 0 {
		a0 = b1
		goto k
	}
	dn = 1
	iv = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	do = iv & 61440
	if base.I32_popcnt(do) == dn {
		goto c0
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = 60
c1:
	a0 = 0
k:
	m.G0 = Y + 144
	dp = a0
	goto x
c0:
	switch base.I32_ctz(do) - 14 {
	case 0:
		goto c2
	case 1:
		a0 = dn
		goto k
	default:
	}
	a0 = -1
	goto k
c2:
	*(*int32)(unsafe.Add(a, _consts[33])) = 31
	goto c1
am:
	dq = 0
	iI = m.G1
	if iI == 2 {
		goto c3
	}
	a2 = k
	C = 67108868
	D = d
	dr = dq
c4:
	iR = m.G1
	if iR == 2 {
		goto c5
	}
	ds = dq
c6:
	iY = m.G1
	if iY == 0 {
		goto c7
	}
	b5 = C
	b6 = dr
c8:
	i3 = m.G1
	dx = 0
	if base.B2i32(i3 == dx)|base.B2i32(ds == dx) != 0 {
		goto c9
	}
	dy = a2
da:
	i6 = m.G1
	if i6 == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	jg = m.G1
	if jg == 1 {
		f = k
		g = c
		h = n
		i = d
		j = 7
		goto a
	}
	Z = dz
	goto an
c3:
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL - 16
	iM = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(a1)))
	iO = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	iP = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	iQ = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	a2 = iN
	C = iQ
	D = iO
	dr = iP
	goto c4
dc:
	i7 = m.G2
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	*(*int32)(unsafe.Add(a, uint32(i8))) = 0
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb + 4
	jc = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(jc)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a2
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = b5
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = b6
	jd = m.G2
	je = m.G2
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	*(*int32)(unsafe.Add(a, uint32(jd))) = jf + 16
	dz = 0
	goto y
c5:
	iS = m.G2
	iT = m.G2
	iU = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iS))) = iU - 4
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	ds = iX
	goto c6
c7:
	dt = 0
	du = *(*int32)(unsafe.Add(a, _consts[65]))
	if D == dt {
		b3 = du
		goto z
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if iZ != 45 {
		goto dd
	}
	i1 = *(*int32)(unsafe.Add(a, _consts[66]))
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	if i2 != 0 {
		goto de
	}
	dv = du
df:
	b3 = dv
z:
	b4 = C & 503316480
	if b4 != 335544320 {
		goto dg
	}
	a3 = 3
l:
	dw = int32(uint32(C) >> 4)
	b5 = a3 | (int32(uint32(C)>>5)&128 | (dw&2048 | C<<6&64) | dw&1024)
	b6 = b3
	goto c8
dd:
	i0 = *(*int32)(unsafe.Add(a, _consts[66]))
	b3 = i0
	goto z
de:
	dv = i1
	goto df
dg:
	if b4 == 268435456 {
		a3 = 2
		goto l
	}
	if b4 != 67108864 {
		a3 = dt
		goto l
	}
	a3 = 1
	goto l
c9:
	m.StepsLeft = b - 1
	i4 = Fn5024(m, a2, b5, b6, D)
	a = m.M
	b = m.StepsLeft
	i5 = m.G1
	if i5 == 1 {
		goto dc
	}
	dy = i4
	goto da
db:
	dz = dy
	goto y
ao:
	dA = base.B2i32(0 <= n)
	if 0 <= n {
		a5 = Z
		b8 = n
		b9 = dA
		goto m
	}
	b7 = dA
	goto ap
aq:
	m.StepsLeft = b - 1
	jj = Fn5022(m, Z, 3, 2)
	a = m.M
	b = m.StepsLeft
	jk = m.G1
	if jk == 1 {
		f = Z
		g = c
		h = n
		i = b7
		j = 8
		goto a
	}
	dB = jj
	goto ar
as:
	m.G0 = c + 16
	m.StepsLeft = b
	return a5
au:
	jn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	jo = *(*int32)(unsafe.Add(a, _consts[67]))
	if jo != 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = 18889412
dh:
	if uint32(a6) <= 76 {
		goto di
	}
	dC = 0
dj:
	jp = int32(*(*uint16)(unsafe.Add(a, uint32(dC<<1)+uint32(_consts[68]))))
	a7 = jp + 18663824
	a8 = jn
	goto av
di:
	dC = a6
	goto dj
aw:
	jr = m.G1
	if jr == 2 {
		goto dk
	}
	a9 = a8
	ba = a7
dl:
	jy = m.G1
	if jy == 2 {
		goto dm
	}
	aa = 0
dn:
	jF = m.G1
	dE = 0
	if base.B2i32(jF == dE)|base.B2i32(aa == dE) != 0 {
		goto do
	}
	r = ba
dp:
	jI = m.G1
	if base.B2i32(jI == 0)|base.B2i32(aa == 1) != 0 {
		goto dq
	}
dr:
	jK = m.G1
	if base.B2i32(jK == 0)|base.B2i32(aa == 2) != 0 {
		goto ds
	}
dt:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(aa == 3) != 0 {
		goto du
	}
dv:
	jP = m.G1
	if jP == 0 {
		goto dw
	}
dx:
	jZ = m.G1
	if jZ == 1 {
		f = a7
		g = a8
		h = ca
		i = cb
		j = 9
		goto a
	}
	goto ax
dk:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 8
	jv = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(dD)))
	jx = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	a9 = jw
	ba = jx
	goto dl
e:
	jQ = m.G2
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	*(*int32)(unsafe.Add(a, uint32(jR))) = bc
	jS = m.G2
	jT = m.G2
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = jU + 4
	jV = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(jV)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = a9
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = bb
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY + 8
	goto dx
dm:
	jz = m.G2
	jA = m.G2
	jB = *(*int32)(unsafe.Add(a, uint32(jA)))
	*(*int32)(unsafe.Add(a, uint32(jz))) = jB - 4
	jC = m.G2
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	aa = jE
	goto dn
do:
	m.StepsLeft = b - 1
	jG = Fn7580(m, ba)
	a = m.M
	b = m.StepsLeft
	jH = m.G1
	if jH == 1 {
		bb = ba
		bc = 0
		goto e
	}
	r = jG
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn3993(m, r, 16992984)
	a = m.M
	b = m.StepsLeft
	dF = 1
	jJ = m.G1
	if jJ == dF {
		bb = r
		bc = dF
		goto e
	}
	goto dr
ds:
	m.StepsLeft = b - 1
	jL = Fn7633(m, r, a9)
	a = m.M
	b = m.StepsLeft
	jM = m.G1
	if jM == 1 {
		bb = r
		bc = 2
		goto e
	}
	goto dt
du:
	m.StepsLeft = b - 1
	Fn4088(m, a9, r)
	a = m.M
	b = m.StepsLeft
	jO = m.G1
	if jO == 1 {
		bb = r
		bc = 3
		goto e
	}
	goto dv
dw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	j2 = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	dI = *(*int32)(unsafe.Add(a, _consts[33]))
	j3 = *(*int32)(unsafe.Add(a, _consts[67]))
	if j3 != 0 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = 18889412
dy:
	if uint32(dI) <= 76 {
		goto dz
	}
	dJ = 0
dA:
	j4 = int32(*(*uint16)(unsafe.Add(a, uint32(dJ<<1)+uint32(_consts[68]))))
	bd = j2
	be = j4 + 18663824
	goto aB
dz:
	dJ = dI
	goto dA
aC:
	j6 = m.G1
	if j6 == 2 {
		goto dB
	}
	bf = bd
	bg = be
dC:
	kd = m.G1
	if kd == 2 {
		goto dD
	}
	ab = 0
dE:
	kk = m.G1
	dL = 0
	if base.B2i32(kk == dL)|base.B2i32(ab == dL) != 0 {
		goto dF
	}
	s = bg
dG:
	kn = m.G1
	if base.B2i32(kn == 0)|base.B2i32(ab == 1) != 0 {
		goto dH
	}
dI:
	kp = m.G1
	if base.B2i32(kp == 0)|base.B2i32(ab == 2) != 0 {
		goto dJ
	}
dK:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(ab == 3) != 0 {
		goto dL
	}
dM:
	ku = m.G1
	if ku == 0 {
		goto dN
	}
dO:
	kE = m.G1
	if kE == 1 {
		f = bd
		g = be
		h = cd
		i = ce
		j = 10
		goto a
	}
	goto aD
dB:
	j7 = m.G2
	j8 = m.G2
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j9 - 8
	ka = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = *(*int32)(unsafe.Add(a, uint32(dK)))
	kc = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	bf = kb
	bg = kc
	goto dC
f:
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = bi
	kx = m.G2
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kx))) = kz + 4
	kA = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(kA)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = bf
	*(*int32)(unsafe.Add(a, uint32(dN)+4)) = bh
	kB = m.G2
	kC = m.G2
	kD = *(*int32)(unsafe.Add(a, uint32(kC)))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kD + 8
	goto dO
dD:
	ke = m.G2
	kf = m.G2
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kg - 4
	kh = m.G2
	ki = *(*int32)(unsafe.Add(a, uint32(kh)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	ab = kj
	goto dE
dF:
	m.StepsLeft = b - 1
	kl = Fn7580(m, bg)
	a = m.M
	b = m.StepsLeft
	km = m.G1
	if km == 1 {
		bh = bg
		bi = 0
		goto f
	}
	s = kl
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn3993(m, s, 16992984)
	a = m.M
	b = m.StepsLeft
	dM = 1
	ko = m.G1
	if ko == dM {
		bh = s
		bi = dM
		goto f
	}
	goto dI
dJ:
	m.StepsLeft = b - 1
	kq = Fn7633(m, s, bf)
	a = m.M
	b = m.StepsLeft
	kr = m.G1
	if kr == 1 {
		bh = s
		bi = 2
		goto f
	}
	goto dK
dL:
	m.StepsLeft = b - 1
	Fn4088(m, bf, s)
	a = m.M
	b = m.StepsLeft
	kt = m.G1
	if kt == 1 {
		bh = s
		bi = 3
		goto f
	}
	goto dM
dN:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	m.StepsLeft = b - 1
	kH = Fn9708(m, bj)
	a = m.M
	b = m.StepsLeft
	kI = m.G1
	if kI == 1 {
		f = bj
		g = bk
		h = E
		i = bl
		j = 11
		goto a
	}
	dO = kH
	goto aH
aI:
	kK = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	kL = *(*int32)(unsafe.Add(a, _consts[67]))
	if kL != 0 {
		goto dP
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = 18889412
dP:
	if uint32(E) <= 76 {
		goto dQ
	}
	dP = 0
dR:
	kM = int32(*(*uint16)(unsafe.Add(a, uint32(dP<<1)+uint32(_consts[68]))))
	bm = kK
	bn = kM + 18663824
	goto aJ
dQ:
	dP = E
	goto dR
aK:
	kO = m.G1
	if kO == 2 {
		goto dS
	}
	bo = bm
	bp = bn
dT:
	kV = m.G1
	if kV == 2 {
		goto dU
	}
	ac = 0
dV:
	k2 = m.G1
	dR = 0
	if base.B2i32(k2 == dR)|base.B2i32(ac == dR) != 0 {
		goto dW
	}
	t = bp
dX:
	k5 = m.G1
	if base.B2i32(k5 == 0)|base.B2i32(ac == 1) != 0 {
		goto dY
	}
dZ:
	k7 = m.G1
	if base.B2i32(k7 == 0)|base.B2i32(ac == 2) != 0 {
		goto d0
	}
d1:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(ac == 3) != 0 {
		goto d2
	}
d3:
	lc = m.G1
	if lc == 0 {
		goto d4
	}
d5:
	lm = m.G1
	if lm == 1 {
		f = bm
		g = bn
		h = E
		i = bl
		j = 12
		goto a
	}
	goto aL
dS:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 8
	kS = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(kS)))
	kT = *(*int32)(unsafe.Add(a, uint32(dQ)))
	kU = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	bo = kT
	bp = kU
	goto dT
g:
	ld = m.G2
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	*(*int32)(unsafe.Add(a, uint32(le))) = br
	lf = m.G2
	lg = m.G2
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = lh + 4
	li = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(li)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = bo
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = bq
	lj = m.G2
	lk = m.G2
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(lj))) = ll + 8
	goto d5
dU:
	kW = m.G2
	kX = m.G2
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	*(*int32)(unsafe.Add(a, uint32(kW))) = kY - 4
	kZ = m.G2
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	ac = k1
	goto dV
dW:
	m.StepsLeft = b - 1
	k3 = Fn7580(m, bp)
	a = m.M
	b = m.StepsLeft
	k4 = m.G1
	if k4 == 1 {
		bq = bp
		br = 0
		goto g
	}
	t = k3
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn3993(m, t, 16992984)
	a = m.M
	b = m.StepsLeft
	dS = 1
	k6 = m.G1
	if k6 == dS {
		bq = t
		br = dS
		goto g
	}
	goto dZ
d0:
	m.StepsLeft = b - 1
	k8 = Fn7633(m, t, bo)
	a = m.M
	b = m.StepsLeft
	k9 = m.G1
	if k9 == 1 {
		bq = t
		br = 2
		goto g
	}
	goto d1
d2:
	m.StepsLeft = b - 1
	Fn4088(m, bo, t)
	a = m.M
	b = m.StepsLeft
	lb = m.G1
	if lb == 1 {
		bq = t
		br = 3
		goto g
	}
	goto d3
d4:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	lp = *(*int32)(unsafe.Add(a, _consts[33]))
	ad = lp
	goto aO
aP:
	m.StepsLeft = b - 1
	lr = Fn9708(m, bs)
	a = m.M
	b = m.StepsLeft
	ls = m.G1
	if ls == 1 {
		f = bs
		g = bt
		h = cf
		i = ad
		j = 13
		goto a
	}
	dV = lr
	goto aQ
aR:
	lu = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	lv = *(*int32)(unsafe.Add(a, _consts[67]))
	if lv != 0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = 18889412
d6:
	if uint32(ad) <= 76 {
		goto d7
	}
	dW = 0
d8:
	lw = int32(*(*uint16)(unsafe.Add(a, uint32(dW<<1)+uint32(_consts[68]))))
	cg = lu
	ch = lw + 18663824
	goto aS
d7:
	dW = ad
	goto d8
aT:
	ly = m.G1
	if ly == 2 {
		goto d9
	}
	bu = cg
	bv = ch
ea:
	lF = m.G1
	if lF == 2 {
		goto eb
	}
	ae = 0
ec:
	lM = m.G1
	dY = 0
	if base.B2i32(lM == dY)|base.B2i32(ae == dY) != 0 {
		goto ed
	}
	u = bv
ee:
	lP = m.G1
	if base.B2i32(lP == 0)|base.B2i32(ae == 1) != 0 {
		goto ef
	}
eg:
	lR = m.G1
	if base.B2i32(lR == 0)|base.B2i32(ae == 2) != 0 {
		goto eh
	}
ei:
	lU = m.G1
	if base.B2i32(lU == 0)|base.B2i32(ae == 3) != 0 {
		goto ej
	}
ek:
	lW = m.G1
	if lW == 0 {
		goto el
	}
em:
	l7 = m.G1
	if l7 == 1 {
		f = cg
		g = ch
		h = cf
		i = ad
		j = 14
		goto a
	}
	goto aU
d9:
	lz = m.G2
	lA = m.G2
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lB - 8
	lC = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(lC)))
	lD = *(*int32)(unsafe.Add(a, uint32(dX)))
	lE = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	bu = lD
	bv = lE
	goto ea
h:
	lX = m.G2
	lY = *(*int32)(unsafe.Add(a, uint32(lX)))
	*(*int32)(unsafe.Add(a, uint32(lY))) = bx
	lZ = m.G2
	l1 = m.G2
	l2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(lZ))) = l2 + 4
	l3 = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bu
	*(*int32)(unsafe.Add(a, uint32(d0)+4)) = bw
	l4 = m.G2
	l5 = m.G2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l4))) = l6 + 8
	goto em
eb:
	lG = m.G2
	lH = m.G2
	lI = *(*int32)(unsafe.Add(a, uint32(lH)))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lI - 4
	lJ = m.G2
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	ae = lL
	goto ec
ed:
	m.StepsLeft = b - 1
	lN = Fn7580(m, bv)
	a = m.M
	b = m.StepsLeft
	lO = m.G1
	if lO == 1 {
		bw = bv
		bx = 0
		goto h
	}
	u = lN
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn3993(m, u, 16992984)
	a = m.M
	b = m.StepsLeft
	dZ = 1
	lQ = m.G1
	if lQ == dZ {
		bw = u
		bx = dZ
		goto h
	}
	goto eg
eh:
	m.StepsLeft = b - 1
	lS = Fn7633(m, u, bu)
	a = m.M
	b = m.StepsLeft
	lT = m.G1
	if lT == 1 {
		bw = u
		bx = 2
		goto h
	}
	goto ei
ej:
	m.StepsLeft = b - 1
	Fn4088(m, bu, u)
	a = m.M
	b = m.StepsLeft
	lV = m.G1
	if lV == 1 {
		bw = u
		bx = 3
		goto h
	}
	goto ek
el:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, bw, bx, by, bz, bA, f, bB, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, n, Z, t, d, aE, aF, aG, aH, aI, aJ, bL, bM, bN, bO, bP int32
	var bQ, bR, e, bS, bT, aK, aa, bU, bV, ab, bW, bX, aL, bY, aM, bZ int32
	var A, ac, B, c, ad, ae, af, ag, b0, aN, aO, b1, b2, E, aP, aQ int32
	var ah, F, b3, u, b4, aR, aS, b5, b6, aT, ai, aj, v, b7, b8, aU int32
	var b9, o, ca, cb, aV, aW, cc, cd, ak, ce, aX, aY, G, aZ, cf, cg int32
	var al, a0, a1, a2, a3, p, H, C, ch, w, ci, a4, a5, cj, ck, a6 int32
	var am, an, x, cl, cm, cn, q, co, cp, a7, a8, cq, cr, ao, cs, a9 int32
	var ba, bb, I, J, D, ct, y, cu, bc, bd, cv, cw, be, ap, aq, z int32
	var cx, cy, cz, r, cA, cB, bf, bg, cC, cD, ar, cE, bh, bi, bj, as int32
	var at, au, cF, bk, bl, av, K, cG, cH, L, N, cI, cJ, cK, bm, bn int32
	var aw, O, cL, cM, P, Q, cN, cO, cP, bo, bp, ax, R, cQ, cR, S int32
	var T, cS, cT, cU, bq, br, ay, U, cV, cW, V, W, cX, cY, cZ, bs int32
	var az, aA, X, c0, c1, Y, c2, c3, c4, bt, bu, bv, aB, c5, c6, aC int32
	var aD, c7, c8, c9, g, h, i, j, k, da, db, dc, dd, de, df, l int32
	var dg, dh, di int32
	s = 0
	bw = m.G1
	if bw == 2 {
		goto i
	}
	n = l0
	Z = l1
	t = l2
	d = l3
	aE = s
	aF = s
	aG = s
	aH = s
	aI = s
	aJ = s
j:
	bL = m.G1
	if bL == 2 {
		goto k
	}
	e = s
l:
	bS = m.G1
	if bS == 0 {
		goto m
	}
	A = Z
	ac = t
	B = aE
	c = aF
	ad = aG
	ae = aH
	af = aI
	ag = aJ
n:
	b0 = m.G1
	aN = 0
	if base.B2i32(b0 == aN)|base.B2i32(e == aN) != 0 {
		goto o
	}
p:
	b2 = m.G1
	if b2 == 0 {
		goto q
	}
	ah = ac
	F = B
r:
	b3 = m.G1
	if b3 == 0 {
		goto s
	}
	ai = A
	aj = ah
	v = F
t:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	o = aj
v:
	ca = m.G1
	if ca == 0 {
		goto w
	}
	a1 = ai
	a2 = o
	a3 = v
x:
	p = a1
	H = a2
	C = a3
b:
	ch = m.G1
	if ch == 0 {
		goto y
	}
	am = n
	an = H
	x = C
z:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	q = an
B:
	co = m.G1
	if co == 0 {
		goto C
	}
	bb = am
D:
	I = bb
	J = q
	D = x
c:
	ct = m.G1
	if ct == 0 {
		goto E
	}
	ap = I
	aq = J
	z = D
F:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(e == 3) != 0 {
		goto G
	}
	r = aq
H:
	cA = m.G1
	if cA == 0 {
		goto I
	}
	bj = ap
J:
	as = bj
	at = r
	au = z
d:
	cF = m.G1
	if cF == 0 {
		goto K
	}
	bk = as
	bl = p
	av = at
	K = au
L:
	cG = m.G1
	if cG == 0 {
		goto M
	}
	L = bk
	N = bl
N:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(e == 4) != 0 {
		goto O
	}
P:
	cK = m.G1
	if cK == 0 {
		goto Q
	}
	bm = L
	bn = N
	aw = av
	O = K
R:
	cL = m.G1
	if cL == 0 {
		goto S
	}
	P = bm
	Q = bn
T:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 5) != 0 {
		goto U
	}
V:
	cP = m.G1
	if cP == 0 {
		goto W
	}
	bo = P
	bp = Q
	ax = aw
	R = O
X:
	cQ = m.G1
	if cQ == 0 {
		goto Y
	}
	S = bo
	T = bp
Z:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(e == 6) != 0 {
		goto aa
	}
ab:
	cU = m.G1
	if cU == 0 {
		goto ac
	}
	bq = S
	br = T
	ay = ax
	U = R
ad:
	cV = m.G1
	if cV == 0 {
		goto ae
	}
	V = bq
	W = br
af:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(e == 7) != 0 {
		goto ag
	}
ah:
	cZ = m.G1
	if cZ == 0 {
		goto ai
	}
	bs = V
	az = W
	aA = ay
	X = U
aj:
	c0 = m.G1
	if c0 == 0 {
		goto ak
	}
	Y = bs
al:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(e == 8) != 0 {
		goto am
	}
an:
	c4 = m.G1
	if c4 == 0 {
		goto ao
	}
	bt = Y
	bu = az
	bv = aA
	aB = X
ap:
	c5 = m.G1
	if c5 == 0 {
		goto aq
	}
	aC = bt
	aD = bu
ar:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(e == 9) != 0 {
		goto as
	}
at:
	c9 = m.G1
	if c9 == 0 {
		goto au
	}
	m.StepsLeft = b
	return
i:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 40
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
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = bB
	Z = bK
	t = bC
	d = bD
	aE = bE
	aF = bF
	aG = bG
	aH = bH
	aI = bI
	aJ = bJ
	goto j
a:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = k
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(l))) = g
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = ag
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 40
	m.StepsLeft = b
	return
k:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	e = bR
	goto l
m:
	bT = m.G0
	aK = bT - 96
	m.G0 = aK
	aa = d + 68
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	bV = bU & 65527
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(bV)
	m.StepsLeft = b - 1
	ab = Fn9847(m, t+1)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto e
	}
	if t == 0 {
		goto e
	}
	base.MemoryCopy(m, ab, Z, t)
e:
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(t+ab))) = uint8(bW)
	bX = *(*int32)(unsafe.Add(a, uint32(d+20)))
	aL = d + 28
	bY = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = d + 12
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	A = bZ
	ac = aL
	B = ab
	c = aK
	ad = aa
	ae = bX
	af = bY
	ag = aM
	goto n
o:
	aO = 0
	m.StepsLeft = b - 1
	Fn7214(m, B, d, aO)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		g = n
		h = A
		i = ac
		j = B
		k = aO
		goto a
	}
	goto p
q:
	m.StepsLeft = b - 1
	Fn9848(m, B)
	a = m.M
	b = m.StepsLeft
	E = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	aP = int32(uint32(E)>>8)&1 | int32(uint32(E)>>5)&4 | int32(uint32(E)>>2)&24
	aQ = aP | E<<3&32
	*(*uint8)(unsafe.Add(a, uint32(n+44))) = uint8(aQ)
	ah = aQ
	F = aP
	goto r
s:
	if A != 0 {
		p = A
		H = ah
		C = F
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(ag)))
	b4 = base.B2i32(u == 0)
	if u == 0 {
		p = b4
		H = u
		C = F
		goto b
	}
	aR = u + 16
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	b5 = base.B2i32(aS&32 == 0)
	if aS&32 == 0 {
		goto av
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = b6
aw:
	ai = b5
	aj = u
	v = aT
	goto t
av:
	aT = aR
	goto aw
u:
	m.StepsLeft = b - 1
	b8 = Fn3568(m, v)
	a = m.M
	b = m.StepsLeft
	aU = 1
	b9 = m.G1
	if b9 == aU {
		g = n
		h = ai
		i = aj
		j = v
		k = aU
		goto a
	}
	o = b8
	goto v
w:
	cb = base.B2i32(o < 0)
	if o < 0 {
		bk = n
		bl = cb
		av = o
		K = v
		goto L
	}
	aV = 0
	if o < aV {
		ak = aV
		goto f
	}
	aW = o & 16777215
	cc = *(*int32)(unsafe.Add(a, _consts[7]))
	if cc <= aW {
		ak = 0
		goto f
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aW<<4)+uint32(_consts[8])))
	ak = cd
f:
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ak+71))))
	aX = ce & 1
	if aX != 0 {
		bm = n
		bn = aX
		aw = o
		O = v
		goto R
	}
	aY = 16
	*(*int32)(unsafe.Add(a, uint32(d+aY))) = o
	G = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aZ = G + aY
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(G)+1)))
	if cf&32 != 0 {
		goto ax
	}
	al = aZ
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(G+12)))
	m.StepsLeft = b - 1
	Fn9586(m, n+20, al, a0)
	a = m.M
	b = m.StepsLeft
	a1 = a0
	a2 = G
	a3 = al
	goto x
ax:
	cg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	al = cg
	goto ay
y:
	if ae != 0 {
		I = n
		J = H
		D = C
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+20)))
	ci = base.B2i32(w == 0)
	if w == 0 {
		I = ci
		J = w
		D = C
		goto c
	}
	a4 = w + 16
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+1)))
	cj = base.B2i32(a5&32 == 0)
	if a5&32 == 0 {
		goto az
	}
	ck = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = ck
aA:
	am = cj
	an = w
	x = a6
	goto z
az:
	a6 = a4
	goto aA
A:
	m.StepsLeft = b - 1
	cm = Fn3568(m, x)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		g = am
		h = p
		i = an
		j = x
		k = 2
		goto a
	}
	q = cm
	goto B
C:
	cp = base.B2i32(q < 0)
	if q < 0 {
		bo = cp
		bp = p
		ax = q
		R = x
		goto X
	}
	a7 = 0
	if q < a7 {
		ao = a7
		goto g
	}
	a8 = q & 16777215
	cq = *(*int32)(unsafe.Add(a, _consts[7]))
	if cq <= a8 {
		ao = 0
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(a8<<4)+uint32(_consts[8])))
	ao = cr
g:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ao+71))))
	a9 = cs & 1
	if a9 != 0 {
		bq = a9
		br = p
		ay = q
		U = x
		goto ad
	}
	ba = d + 24
	*(*int32)(unsafe.Add(a, uint32(ba))) = q
	bb = ba
	goto D
E:
	if af != 0 {
		as = I
		at = J
		au = D
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+28)))
	cu = base.B2i32(y == 0)
	if y == 0 {
		as = cu
		at = y
		au = D
		goto d
	}
	bc = y + 16
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	cv = base.B2i32(bd&32 == 0)
	if bd&32 == 0 {
		goto aB
	}
	cw = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = cw
aC:
	ap = cv
	aq = y
	z = be
	goto F
aB:
	be = bc
	goto aC
G:
	m.StepsLeft = b - 1
	cy = Fn3568(m, z)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		g = ap
		h = p
		i = aq
		j = z
		k = 3
		goto a
	}
	r = cy
	goto H
I:
	cB = base.B2i32(r < 0)
	if r < 0 {
		bs = cB
		az = p
		aA = r
		X = z
		goto aj
	}
	bf = 0
	if r < bf {
		ar = bf
		goto h
	}
	bg = r & 16777215
	cC = *(*int32)(unsafe.Add(a, _consts[7]))
	if cC <= bg {
		ar = 0
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(bg<<4)+uint32(_consts[8])))
	ar = cD
h:
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ar+71))))
	bh = cE & 1
	if bh != 0 {
		bt = bh
		bu = p
		bv = r
		aB = z
		goto ap
	}
	bi = d + 32
	*(*int32)(unsafe.Add(a, uint32(bi))) = r
	bj = bi
	goto J
K:
	m.G0 = c + 96
	m.StepsLeft = b
	return
M:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = K
	cH = *(*int32)(unsafe.Add(a, _consts[50]))
	L = cH
	N = c - -64
	goto N
O:
	m.StepsLeft = b - 1
	Fn3992(m, L, 16819350, N)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		g = L
		h = N
		i = av
		j = K
		k = 4
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = O
	cM = *(*int32)(unsafe.Add(a, _consts[50]))
	P = cM
	Q = c + 80
	goto T
U:
	m.StepsLeft = b - 1
	Fn3992(m, P, 16986460, Q)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		g = P
		h = Q
		i = aw
		j = O
		k = 5
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R
	cR = *(*int32)(unsafe.Add(a, _consts[50]))
	S = cR
	T = c + 32
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn3992(m, S, 16819350, T)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		g = S
		h = T
		i = ax
		j = R
		k = 6
		goto a
	}
	goto ab
ac:
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = U
	cW = *(*int32)(unsafe.Add(a, _consts[50]))
	V = cW
	W = c + 48
	goto af
ag:
	m.StepsLeft = b - 1
	Fn3992(m, V, 16986460, W)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		g = V
		h = W
		i = ay
		j = U
		k = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	c1 = *(*int32)(unsafe.Add(a, _consts[50]))
	Y = c1
	goto al
am:
	m.StepsLeft = b - 1
	Fn3992(m, Y, 16819350, c)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		g = Y
		h = az
		i = aA
		j = X
		k = 8
		goto a
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aB
	c6 = *(*int32)(unsafe.Add(a, _consts[50]))
	aC = c6
	aD = c + 16
	goto ar
as:
	m.StepsLeft = b - 1
	Fn3992(m, aC, 16986460, aD)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		g = aC
		h = aD
		i = bv
		j = aB
		k = 9
		goto a
	}
	goto at
au:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7319(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, bg, bh, bi, bj, bk, s, bl, bm, bn, bo, bp, bq, br, c, d int32
	var P, aK, aL, h, i, bs, bt, bu, bv, bw, bx, by, f, bz, bA, ag int32
	var y, j, bB, Q, R, S, bC, aM, ah, bD, aN, bE, bF, z, bG, T int32
	var aO, aP, aQ, ai, aR, t, u, bH, C, bI, aS, aj, ak, al, bJ, aT int32
	var bK, bL, aU, D, bM, aV, bN, E, bO, aW, aX, g, U, am, A, bP int32
	var V, an, ao, bQ, bR, bS, W, bT, aY, bU, aZ, X, F, bV, bW, bX int32
	var bY, bZ, b0, G, b1, b2, b3, b4, b5, ap, Y, aq, v, ar, b6, b7 int32
	var b8, b9, ca, cb, cc, as, cd, a0, at, ce, a1, cf, cg, w, ch, au int32
	var ci, av, B, aw, ax, cj, ck, a2, cl, ay, cm, cn, a3, a4, a5, a6 int32
	var a7, co, cp, cq, cr, cs, ct, H, cu, cv, cw, a8, cx, a9, cy, cz int32
	var cA, ba, cB, az, cC, cD, bb, bc, bd, be, bf, cE, I, J, K, L int32
	var N, cF, cG, cH, aA, aB, aC, aD, aE, cI, cJ, Z, cK, cL, cM, aa int32
	var aF, aG, aH, aI, aJ, cN, cO, cP, ab, O, ac, ad, ae, af, cQ, cR int32
	var cS, k, l, n, o, p, q, r, cT, cU, cV, cW, cX, cY, x, cZ int32
	var c0, c1 int32
	var c2, c3, c4, c5, c6, c7 int64
	e = 0
	bg = m.G1
	if bg == 2 {
		goto g
	}
	c = l0
	d = l1
	P = e
	aK = e
	aL = e
	h = e
	i = e
h:
	bs = m.G1
	if bs == 2 {
		goto i
	}
	f = e
j:
	bz = m.G1
	if bz == 0 {
		goto k
	}
	y = aK
	j = aL
l:
	bB = m.G1
	if bB == 0 {
		goto m
	}
	R = P
	S = y
n:
	bC = m.G1
	if S != 0 {
		goto o
	}
	aM = 1
p:
	ah = 0
	bD = m.G1
	if base.B2i32(bD == ah)|base.B2i32(f == ah) != 0 {
		goto q
	}
	aN = ah
r:
	if aN != 0 {
		goto s
	}
t:
	bF = m.G1
	if bF != 0 {
		goto u
	}
	z = base.B2i32(c == d)
v:
	bG = m.G1
	if bG == 0 {
		goto w
	}
	ai = R
	aR = z
	t = h
	u = i
x:
	bH = m.G1
	if bH == 0 {
		goto y
	}
	ak = ai
	al = aR
z:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(f == 1) != 0 {
		goto A
	}
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	aU = ak
	D = al
D:
	bM = m.G1
	if bM == 0 {
		goto E
	}
	g = aU
	U = D
	am = t
	A = u
F:
	bP = m.G1
	if bP == 0 {
		goto G
	}
	ao = am
H:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 2) != 0 {
		goto I
	}
J:
	bS = m.G1
	if bS == 0 {
		goto K
	}
	W = ao
L:
	bT = m.G1
	if bT == 0 {
		goto M
	}
	X = d
	F = U
N:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	a9 = X
P:
	cy = m.G1
	if cy == 0 {
		goto Q
	}
	az = a9
R:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
T:
	bb = az
	bc = g
	bd = F
	be = W
	bf = A
U:
	cE = m.G1
	if cE == 0 {
		goto V
	}
	I = bb
	J = bc
	K = bd
	L = be
	N = bf
b:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
X:
	cH = m.G1
	if cH == 0 {
		goto Y
	}
	aA = I
	aB = J
	aC = K
	aD = L
	aE = N
Z:
	cI = m.G1
	if cI == 0 {
		goto aa
	}
	Z = c
ab:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 6) != 0 {
		goto ac
	}
ad:
	cM = m.G1
	if cM == 0 {
		goto ae
	}
	aa = Z
	aF = aA
	aG = aB
	aH = aC
	aI = aD
	aJ = aE
af:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(f == 7) != 0 {
		goto ag
	}
ah:
	cP = m.G1
	if cP == 0 {
		goto ai
	}
	ab = aa
	O = aF
	ac = aG
	ad = aH
	ae = aI
	af = aJ
c:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(f == 8) != 0 {
		goto aj
	}
ak:
	cS = m.G1
	if cS == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 28
	bk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	bm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(s)+24))
	br = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = bl
	d = br
	P = bm
	aK = bn
	aL = bo
	h = bp
	i = bq
	goto h
a:
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = r
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX + 4
	cY = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = q
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 28
	m.StepsLeft = b
	return 0
i:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	f = by
	goto j
k:
	bA = m.G0
	ag = bA - 32
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+28)) = d
	y = base.B2i32(c == 0)
	j = ag
	goto l
m:
	if y != 0 {
		I = d
		J = P
		K = y
		L = h
		N = i
		goto b
	}
	if c&3 != 0 {
		I = d
		J = P
		K = y
		L = h
		N = i
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q&2048 != 0 {
		I = d
		J = Q
		K = y
		L = h
		N = i
		goto b
	}
	R = Q
	S = base.B2i32(Q&16415 != 16389)
	goto n
o:
	aM = bC
	goto p
q:
	aN = aM
	goto r
s:
	m.StepsLeft = b - 1
	Fn7563(m, c)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		k = c
		l = d
		n = R
		o = S
		p = h
		q = i
		r = 0
		goto a
	}
	goto t
u:
	z = S
	goto v
w:
	if z != 0 {
		bb = d
		bc = R
		bd = z
		be = h
		bf = i
		goto U
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 33554432 <= uint32(T) {
		aA = d
		aB = T
		aC = z
		aD = h
		aE = i
		goto Z
	}
	if T&31 != 12 {
		aa = c
		aF = d
		aG = T
		aH = z
		aI = h
		aJ = i
		goto af
	}
	aO = c + 16
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = aP & -2
	ai = aQ
	aR = aO
	t = aP
	u = aQ
	goto x
y:
	C = ai
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = base.B2i32(C == 18080124)
	if C == 18080124 {
		aU = C
		D = bI
		goto D
	}
	aS = C + 52
	aj = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aj != 0 {
		C = aj
		goto am
	}
	ak = aj
	al = aS
	goto z
A:
	m.StepsLeft = b - 1
	Fn4018(m, u, 18080124)
	a = m.M
	b = m.StepsLeft
	aT = 1
	bK = m.G1
	if bK == aT {
		k = c
		l = d
		n = ak
		o = al
		p = t
		q = u
		r = aT
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aV = c + 20
	if t&1 == 0 {
		goto an
	}
	E = aV
ao:
	if d == 0 {
		ab = c
		O = d
		ac = E
		ad = D
		ae = t
		af = u
		goto c
	}
	if d&3 != 0 {
		ab = c
		O = d
		ac = E
		ad = D
		ae = t
		af = u
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if bO&31 != 12 {
		ab = c
		O = d
		ac = E
		ad = D
		ae = t
		af = u
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aX = aW & -2
	g = E
	U = aX
	am = aX
	A = aW
	goto F
an:
	bN = *(*int32)(unsafe.Add(a, uint32(aV)))
	E = bN
	goto ao
G:
	V = am
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V == 18080124 {
		W = V
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(V+52)))
	if an != 0 {
		V = an
		goto ap
	}
	ao = an
	goto H
I:
	m.StepsLeft = b - 1
	Fn4018(m, U, 18080124)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		k = c
		l = d
		n = g
		o = U
		p = ao
		q = A
		r = 2
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aY = d + 20
	if A&1 != 0 {
		goto aq
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = bU
ar:
	X = aZ
	F = j + 4
	goto N
aq:
	aZ = aY
	goto ar
O:
	bW = m.G1
	if bW == 2 {
		goto as
	}
	ap = e
	Y = F
	aq = e
	v = X
	ar = e
at:
	b6 = m.G1
	if b6 == 2 {
		goto au
	}
	as = e
av:
	cd = m.G1
	if Y != 0 {
		goto aw
	}
	a0 = 1
ax:
	at = 0
	ce = m.G1
	if base.B2i32(ce == at)|base.B2i32(as == at) != 0 {
		goto ay
	}
	a1 = at
az:
	if a1 != 0 {
		goto aA
	}
	w = Y
aB:
	ch = m.G1
	if ch == 0 {
		goto aC
	}
	B = ap
	aw = aq
	ax = ar
aD:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(as == 1) != 0 {
		goto aE
	}
	ay = aw
aF:
	cm = m.G1
	if cm == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cx = m.G1
	if cx == 1 {
		k = c
		l = X
		n = g
		o = F
		p = W
		q = A
		r = 3
		goto a
	}
	a9 = a8
	goto P
as:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 20
	b0 = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(G)))
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	ap = b2
	Y = b1
	aq = b5
	v = b4
	ar = b3
	goto at
e:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = a7
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = a5
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = a6
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 20
	a8 = 0
	goto d
au:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	as = cc
	goto av
aw:
	a0 = cd
	goto ax
ay:
	a1 = a0
	goto az
aA:
	m.StepsLeft = b - 1
	cf = Fn4591(m, 24)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		a3 = ap
		a4 = Y
		a5 = aq
		a6 = ar
		a7 = 0
		goto e
	}
	w = cf
	goto aB
aC:
	c2 = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(w))) = c4
	au = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if 5 <= uint32(au) {
		goto aH
	}
	av = 0
aI:
	B = int32(int64(int32(8)<<(uint(au)%32)) + int64(av))
	aw = av
	ax = w + 20
	goto aD
aH:
	ci = *(*int32)(unsafe.Add(a, uint32(au<<3)+uint32(_consts[69])))
	av = ci << 2
	goto aI
aE:
	m.StepsLeft = b - 1
	ck = Fn4591(m, B)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cl = m.G1
	if cl == a2 {
		a3 = B
		a4 = w
		a5 = aw
		a6 = ax
		a7 = a2
		goto e
	}
	ay = ck
	goto aF
aG:
	*(*int32)(unsafe.Add(a, uint32(ax))) = ay
	if B == 0 {
		goto f
	}
	if B == 0 {
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(v+20)))
	base.MemoryCopy(m, ay, cn, B)
f:
	a8 = w
	goto d
Q:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	cA = *(*int32)(unsafe.Add(a, uint32(g+20)))
	if !(5 <= uint32(cz)) {
	}
	m.StepsLeft = b - 1
	Fn4614(m, cA)
	a = m.M
	b = m.StepsLeft
	c5 = *(*int64)(unsafe.Add(a, uint32(j)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(j)+12))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = c6
	c7 = *(*int64)(unsafe.Add(a, uint32(j)+4))
	*(*int64)(unsafe.Add(a, uint32(g))) = c7
	ba = j + 28
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	cB = *(*int32)(unsafe.Add(a, uint32(ba)))
	az = cB
	goto R
S:
	m.StepsLeft = b - 1
	Fn4543(m, c)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		k = c
		l = az
		n = g
		o = F
		p = W
		q = A
		r = 4
		goto a
	}
	goto T
V:
	m.G0 = j + 32
	m.StepsLeft = b
	return c
W:
	m.StepsLeft = b - 1
	Fn4102(m, c)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		k = c
		l = I
		n = J
		o = K
		p = L
		q = N
		r = 5
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	cJ = *(*int32)(unsafe.Add(a, _consts[50]))
	Z = cJ
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn3992(m, Z, 16841467, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		k = Z
		l = aA
		n = aB
		o = aC
		p = aD
		q = aE
		r = 6
		goto a
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn4019(m, aa, 16796388)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		k = aa
		l = aF
		n = aG
		o = aH
		p = aI
		q = aJ
		r = 7
		goto a
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	m.StepsLeft = b - 1
	Fn4019(m, O, 16796388)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		k = ab
		l = O
		n = ac
		o = ad
		p = ae
		q = af
		r = 8
		goto a
	}
	goto ak
al:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7342(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bV, bW, bX, bY, bZ, u, b0, b1, b2, b3, b4, b5, b6, b7, c int32
	var e, be, x, bf, y, z, q, b8, b9, ca, cb, cc, cd, ce, f, cf int32
	var cg, bg, ch, am, d, ci, bh, cj, ck, aC, cl, A, cm, cn, bi, bj int32
	var an, aD, ao, co, J, cp, bk, aE, aF, aG, cq, bl, cr, cs, bm, K int32
	var ct, t, cu, bn, ap, cv, bo, bp, aH, L, C, aq, r, cw, ar, aI int32
	var aJ, cx, cy, cz, bq, cA, aK, cB, br, cC, N, s, cD, cE, bs, bt int32
	var aL, D, as, cF, O, bu, aM, aN, aO, cG, cH, cI, bv, at, cJ, bw int32
	var aP, cK, P, aQ, E, aR, cL, cM, bx, by, aS, au, av, cN, aw, aT int32
	var aU, cO, cP, cQ, bz, cR, cS, bA, bB, bC, F, aV, Q, G, R, cT int32
	var ax, cU, cV, cW, cX, S, B, bD, T, U, V, W, cY, cZ, ay, c0 int32
	var c1, c2, X, c3, c4, az, c5, bE, c6, c7, bF, bG, bH, bI, bJ, bK int32
	var bL, aW, c8, H, Y, Z, aa, ab, ac, ad, c9, da, db, ae, I, af int32
	var ag, ah, ai, aj, ak, al, dc, dd, de, aX, aA, aY, aZ, a0, a1, a2 int32
	var a3, a4, df, dg, dh, aB, a5, a6, a7, a8, a9, ba, bb, bc, di, dj int32
	var dk, bM, bN, bO, bP, bQ, bR, bS, bT, bU, dl, dm, bd, dn, do, dp int32
	var g, h, i, j, k, l, n, o, p, dq, dr, ds, dt, du, dv, v int32
	var dw, dx, dy int32
	w = 0
	bV = m.G1
	if bV == 2 {
		goto e
	}
	c = l0
	e = l1
	be = w
	x = w
	bf = w
	y = w
	z = w
	q = w
f:
	b8 = m.G1
	if b8 == 2 {
		goto g
	}
	f = w
h:
	cf = m.G1
	if cf == 0 {
		goto i
	}
	am = be
	d = bf
j:
	ci = m.G1
	bh = 0
	if base.B2i32(ci == bh)|base.B2i32(f == bh) != 0 {
		goto k
	}
	aC = am
l:
	cl = m.G1
	if cl != 0 {
		goto m
	}
	A = base.B2i32(aC == 0)
n:
	cm = m.G1
	if cm == 0 {
		goto o
	}
	an = A
	aD = x
	ao = y
p:
	co = m.G1
	if co == 0 {
		goto q
	}
	aF = aD
	aG = z
r:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
t:
	cs = m.G1
	if cs == 0 {
		goto u
	}
	bm = aF
	K = aG
v:
	ct = m.G1
	if ct == 0 {
		goto w
	}
	aH = an
	L = bm
	C = ao
	aq = K
	r = q
x:
	cw = m.G1
	if cw == 0 {
		goto y
	}
	aJ = aH
z:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
B:
	cz = m.G1
	if cz == 0 {
		goto C
	}
	bq = aJ
D:
	cA = m.G1
	if cA == 0 {
		goto E
	}
	N = bq
	s = aq
F:
	cD = m.G1
	if cD == 0 {
		goto G
	}
	aL = e
	D = N
	as = L
H:
	cF = m.G1
	if cF == 0 {
		goto I
	}
	aN = aL
	aO = C
J:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
L:
	cI = m.G1
	if cI == 0 {
		goto M
	}
	bv = aN
	at = aO
N:
	cJ = m.G1
	if cJ == 0 {
		goto O
	}
	P = bv
	aQ = D
	E = as
	aR = at
P:
	cL = m.G1
	if cL == 0 {
		goto Q
	}
	aS = c
	au = aQ
	av = aR
R:
	cN = m.G1
	if cN == 0 {
		goto S
	}
	aU = aS
T:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 4) != 0 {
		goto U
	}
V:
	cQ = m.G1
	if cQ == 0 {
		goto W
	}
	bz = aU
X:
	cR = m.G1
	if cR == 0 {
		goto Y
	}
	bB = bz
	bC = E
Z:
	F = bB
	aV = P
	Q = au
	G = bC
	R = av
d:
	cT = m.G1
	if cT == 0 {
		goto aa
	}
	ax = aV
ab:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 5) != 0 {
		goto ac
	}
ad:
	cW = m.G1
	if cW == 0 {
		goto ae
	}
	S = F
	B = ax
	bD = Q
	T = G
	U = R
	V = s
	W = r
af:
	cY = m.G1
	if cY == 0 {
		goto ag
	}
	ay = bD
ah:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(f == 6) != 0 {
		goto ai
	}
	X = ay
aj:
	c3 = m.G1
	if c3 == 0 {
		goto ak
	}
	az = S
al:
	c5 = m.G1
	if base.B2i32(c5 == 0)|base.B2i32(f == 7) != 0 {
		goto am
	}
	bF = B
an:
	bG = az
	bH = X
	bI = T
	bJ = U
	bK = V
	bL = W
	aW = bF
ao:
	c8 = m.G1
	if c8 == 0 {
		goto ap
	}
	H = bG
	Y = aW
	Z = bH
	aa = bI
	ab = bJ
	ac = bK
	ad = bL
b:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(f == 8) != 0 {
		goto aq
	}
ar:
	db = m.G1
	if db == 0 {
		goto as
	}
	ae = H
	I = Y
	af = Z
	ag = aa
	ah = f
	ai = d
	aj = ab
	ak = ac
	al = ad
c:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(ah == 9) != 0 {
		goto at
	}
au:
	de = m.G1
	if de == 0 {
		goto av
	}
	aX = ae
	aA = I
	aY = af
	aZ = ag
	a0 = ah
	a1 = ai
	a2 = aj
	a3 = ak
	a4 = al
aw:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(a0 == 10) != 0 {
		goto ax
	}
ay:
	dh = m.G1
	if dh == 0 {
		goto az
	}
	aB = aX
	a5 = aA
	a6 = aY
	a7 = aZ
	a8 = a0
	a9 = a1
	ba = a2
	bb = a3
	bc = a4
aA:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(a8 == 11) != 0 {
		goto aB
	}
aC:
	dk = m.G1
	if dk == 0 {
		goto aD
	}
	bM = aB
	bN = a5
	bO = a6
	bP = a7
	bQ = a8
	bR = a9
	bS = ba
	bT = bb
	bU = bc
aE:
	dl = m.G1
	if dl == 0 {
		goto aF
	}
	bd = bM
aG:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(bQ == 12) != 0 {
		goto aH
	}
aI:
	dp = m.G1
	if dp == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 32
	bZ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	b1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+20))
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+24))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+28))
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = b0
	e = b7
	be = b1
	x = b2
	bf = b3
	y = b4
	z = b5
	q = b6
	goto f
a:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = p
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = o
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 32
	m.StepsLeft = b
	return 0
g:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	f = ce
	goto h
i:
	cg = m.G0
	bg = cg - 16
	m.G0 = bg
	ch = *(*int32)(unsafe.Add(a, _consts[70]))
	am = ch
	d = bg
	goto j
k:
	m.StepsLeft = b - 1
	cj = Fn6074(m, e, am)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		g = c
		h = e
		i = am
		j = x
		k = d
		l = y
		n = z
		o = q
		p = 0
		goto a
	}
	aC = cj
	goto l
m:
	A = aC
	goto n
o:
	if A != 0 {
		S = c
		B = e
		bD = A
		T = x
		U = y
		V = z
		W = q
		goto af
	}
	if c == 0 {
		H = c
		Y = e
		Z = A
		aa = x
		ab = y
		ac = z
		ad = q
		goto b
	}
	if c&3 != 0 {
		H = c
		Y = e
		Z = A
		aa = x
		ab = y
		ac = z
		ad = q
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	if cn&31 != 12 {
		H = c
		Y = e
		Z = A
		aa = x
		ab = y
		ac = z
		ad = q
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bj = bi & -2
	an = bj
	aD = bj
	ao = bi
	goto p
q:
	J = aD
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = base.B2i32(J == 18080124)
	if J == 18080124 {
		bm = J
		K = cp
		goto v
	}
	bk = J + 52
	aE = *(*int32)(unsafe.Add(a, uint32(bk)))
	if aE != 0 {
		J = aE
		goto aK
	}
	aF = aE
	aG = bk
	goto r
s:
	m.StepsLeft = b - 1
	Fn4018(m, an, 18080124)
	a = m.M
	b = m.StepsLeft
	bl = 1
	cr = m.G1
	if cr == bl {
		g = c
		h = e
		i = an
		j = aF
		k = d
		l = ao
		n = aG
		o = q
		p = bl
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	t = c + 20
	if ao&1 != 0 {
		goto aL
	}
	cu = *(*int32)(unsafe.Add(a, uint32(t)))
	bn = cu
aM:
	ap = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	if e == 0 {
		ae = c
		I = e
		af = t
		ag = t
		ah = f
		ai = d
		aj = ap
		ak = K
		al = q
		goto c
	}
	if e&3 != 0 {
		ae = c
		I = e
		af = t
		ag = t
		ah = f
		ai = d
		aj = ap
		ak = K
		al = q
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if cv&31 != 12 {
		ae = c
		I = e
		af = t
		ag = t
		ah = f
		ai = d
		aj = ap
		ak = K
		al = q
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bp = bo & -2
	aH = bp
	L = t
	C = ap
	aq = bp
	r = bo
	goto x
aL:
	bn = t
	goto aM
y:
	ar = aH
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == 18080124 {
		bq = ar
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ar+52)))
	if aI != 0 {
		ar = aI
		goto aN
	}
	aJ = aI
	goto z
A:
	m.StepsLeft = b - 1
	Fn4018(m, aq, 18080124)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		g = c
		h = e
		i = aJ
		j = L
		k = d
		l = C
		n = aq
		o = r
		p = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	aK = e + 20
	if r&1 != 0 {
		goto aO
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aK)))
	br = cB
aP:
	cC = *(*int32)(unsafe.Add(a, uint32(br+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	N = base.B2i32(uint32(cC) <= uint32(C))
	s = aK
	goto F
aO:
	br = aK
	goto aP
G:
	if N != 0 {
		P = e
		aQ = N
		E = L
		aR = C
		goto P
	}
	cE = *(*int32)(unsafe.Add(a, uint32(e)))
	if cE&31 != 12 {
		aX = c
		aA = e
		aY = N
		aZ = L
		a0 = f
		a1 = d
		a2 = C
		a3 = s
		a4 = r
		goto aw
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bt = bs & -2
	aL = bt
	D = bt
	as = bs
	goto H
I:
	O = aL
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = base.B2i32(O == 18080124)
	if O == 18080124 {
		bv = O
		at = bu
		goto N
	}
	aM = *(*int32)(unsafe.Add(a, uint32(O+52)))
	if aM != 0 {
		O = aM
		goto aQ
	}
	aN = aM
	aO = bu
	goto J
K:
	m.StepsLeft = b - 1
	Fn4018(m, D, 18080124)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		g = c
		h = aN
		i = D
		j = as
		k = d
		l = aO
		n = s
		o = r
		p = 3
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	bw = 0
	aP = base.B2i32(as&1 == bw)
	if aP != bw {
		cK = *(*int32)(unsafe.Add(a, uint32(s)))
		F = c
		aV = aP
		Q = D
		G = cK
		R = at
		goto d
	}
	F = c
	aV = aP
	Q = D
	G = s
	R = at
	goto d
Q:
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if cM&31 != 12 {
		aB = c
		a5 = P
		a6 = aQ
		a7 = E
		a8 = f
		a9 = d
		ba = aR
		bb = s
		bc = r
		goto aA
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c+16)))
	by = bx & -2
	aS = by
	au = bx
	av = by
	goto R
S:
	aw = aS
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw == 18080124 {
		bz = aw
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(aw+52)))
	if aT != 0 {
		aw = aT
		goto aR
	}
	aU = aT
	goto T
U:
	m.StepsLeft = b - 1
	Fn4018(m, av, 18080124)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		g = aU
		h = P
		i = au
		j = E
		k = d
		l = av
		n = s
		o = r
		p = 4
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	if au&1 == 0 {
		goto aS
	}
	bA = E
aT:
	bB = P
	bC = bA
	goto Z
aS:
	cS = *(*int32)(unsafe.Add(a, uint32(E)))
	bA = cS
	goto aT
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = G
	ax = d + 8
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn7303(m, F, 4119, ax)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		g = F
		h = ax
		i = Q
		j = G
		k = d
		l = R
		n = s
		o = r
		p = 5
		goto a
	}
	goto ad
ae:
	cX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bG = F
	bH = Q
	bI = G
	bJ = R
	bK = s
	bL = r
	aW = cX
	goto ao
ag:
	cZ = *(*int32)(unsafe.Add(a, _consts[71]))
	ay = cZ
	goto ah
ai:
	m.StepsLeft = b - 1
	c1 = Fn6074(m, B, ay)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		g = S
		h = B
		i = ay
		j = T
		k = d
		l = U
		n = V
		o = W
		p = 6
		goto a
	}
	X = c1
	goto aj
ak:
	if X == 0 {
		bM = S
		bN = B
		bO = X
		bP = T
		bQ = f
		bR = d
		bS = U
		bT = V
		bU = W
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	c4 = *(*int32)(unsafe.Add(a, _consts[72]))
	az = c4
	goto al
am:
	bE = 1
	m.StepsLeft = b - 1
	c6 = Fn8624(m, B, az, bE, d)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == bE {
		g = az
		h = B
		i = X
		j = T
		k = d
		l = U
		n = V
		o = W
		p = 7
		goto a
	}
	bF = c6
	goto an
ap:
	m.G0 = d + 16
	m.StepsLeft = b
	return aW
aq:
	m.StepsLeft = b - 1
	Fn4019(m, H, 16796388)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		g = H
		h = Y
		i = Z
		j = aa
		k = d
		l = ab
		n = ac
		o = ad
		p = 8
		goto a
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	Fn4019(m, I, 16796388)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		g = ae
		h = I
		i = af
		j = ag
		k = ai
		l = aj
		n = ak
		o = al
		p = 9
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	m.StepsLeft = b - 1
	Fn4019(m, aA, 16796388)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == 1 {
		g = aX
		h = aA
		i = aY
		j = aZ
		k = a1
		l = a2
		n = a3
		o = a4
		p = 10
		goto a
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	Fn4019(m, aB, 16796388)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		g = aB
		h = a5
		i = a6
		j = a7
		k = a9
		l = ba
		n = bb
		o = bc
		p = 11
		goto a
	}
	goto aC
aD:
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	dm = *(*int32)(unsafe.Add(a, _consts[52]))
	bd = dm
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn3992(m, bd, 16881114, 0)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		g = bd
		h = bN
		i = bO
		j = bP
		k = bR
		l = bS
		n = bT
		o = bU
		p = 12
		goto a
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bd, be, bf, bg, bh, j, bi, bj, bk, bl, bm, bn, bo, bp, d int32
	var B, k, ar, as, f, g, W, bq, br, bs, bt, bu, bv, bw, X, bx int32
	var o, by, at, bz, Y, L, bA, bB, bC, N, au, O, bD, av, aw, Z int32
	var aa, bE, bF, bG, bH, c, P, bI, bJ, ax, bK, ay, az, aA, ab, p int32
	var aB, aC, bL, aD, aE, bM, aF, aG, bN, C, Q, bO, D, bP, ac, aH int32
	var ad, R, bQ, ae, E, F, G, aI, aJ, bR, aK, aL, bS, aM, aN, bT int32
	var q, l, r, s, t, aO, af, x, aP, bU, aQ, ag, bV, aR, bW, bX int32
	var H, bY, aS, aT, aU, aV, bZ, ah, ai, aj, ak, al, b0, y, S, T int32
	var I, z, J, b1, b2, aW, b3, U, b4, b5, h, e, b6, am, u, aX int32
	var b7, aY, b8, aZ, b9, V, K, ca, a0, a1, an, ao, a2, cb, a3, cc int32
	var a4, cd, A, v, ap, ce, aq, cf, a5, i, cg, a6, a7, a8, a9, ba int32
	var bb, bc, ch, ci, cj, ck, cl, cm, n, cn, co, cp int32
	w = 0
	bd = m.G1
	if bd == 2 {
		goto w
	}
	d = l0
	B = l1
	k = l2
	ar = w
	as = w
	f = w
	g = w
	W = w
x:
	bq = m.G1
	if bq == 2 {
		goto y
	}
	X = w
z:
	bx = m.G1
	if bx == 0 {
		goto A
	}
	c = ar
	P = as
B:
	bI = m.G1
	if bI == 0 {
		goto C
	}
	af = P
D:
	x = d
	aP = B
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = m.G1
	if bU == 0 {
		goto F
	}
	ag = aP
G:
	bV = m.G1
	aR = 0
	if base.B2i32(bV == aR)|base.B2i32(X == aR) != 0 {
		goto H
	}
	H = ag
I:
	bY = m.G1
	if bY == 0 {
		goto J
	}
	aU = x
	aV = H
K:
	bZ = m.G1
	if bZ == 0 {
		aq = f
		goto f
	}
	ah = aU
	ai = aV
	aj = af
	ak = f
	al = g
g:
	b0 = m.G1
	if b0 == 0 {
		goto L
	}
	y = aj
	S = al
	T = W
M:
	I = ah
	z = ai
	J = ak
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(X == 1) != 0 {
		goto N
	}
	U = I
O:
	b4 = m.G1
	if b4 == 0 {
		goto P
	}
	ap = J
Q:
	ce = m.G1
	if ce == 0 {
		i = ap
		goto a
	}
	aq = ap
f:
	cf = m.G1
	if cf != 0 {
		goto R
	}
	a5 = 3145728
S:
	i = a5
a:
	cg = m.G1
	if cg == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 32
	bh = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+28))
	bp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = bi
	B = bp
	k = bj
	ar = bk
	as = bl
	f = bm
	g = bn
	W = bo
	goto x
h:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = bc
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = a7
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = a9
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ba
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bb
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 32
	m.StepsLeft = b
	return 0
y:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	X = bw
	goto z
A:
	o = d + B
	if k == 0 {
		goto U
	}
	by = *(*int32)(unsafe.Add(a, uint32(k+68)))
	at = by & 16777215
V:
	if at == 0 {
		goto W
	}
	bH = *(*int32)(unsafe.Add(a, uint32(k+12)))
	c = o
	P = base.B2i32(bH != 1)
	goto B
U:
	at = 0
	goto V
W:
	if uint32(o) <= uint32(d) {
		goto X
	}
	bz = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if !(0 <= bz) {
		m.StepsLeft = b
		return 2097152
	}
X:
	if B < 4 {
		aa = d
		goto e
	}
	Y = d & 3
	if Y == 0 {
		N = d
		goto i
	}
	L = d - Y + 4
	switch Y - 2 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
	bA = int32(*(*int8)(unsafe.Add(a, uint32(L-3))))
	if 0 <= bA {
		goto j
	}
	m.StepsLeft = b
	return 2097152
e:
	switch o - aa - 1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto Y
	default:
	}
Z:
	m.StepsLeft = b
	return 1048576
i:
	au = o - 3
	if uint32(au) <= uint32(N) {
		aa = N
		goto e
	}
	O = N
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	av = bD & -2139062144
	if av != 0 {
		goto ab
	}
	Z = O + 4
	if uint32(Z) < uint32(au) {
		O = Z
		goto aa
	}
	aa = Z
	goto e
k:
	bC = int32(*(*int8)(unsafe.Add(a, uint32(L-1))))
	if 0 <= bC {
		N = L
		goto i
	}
	m.StepsLeft = b
	return 2097152
j:
	bB = int32(*(*int8)(unsafe.Add(a, uint32(L-2))))
	if 0 <= bB {
		goto k
	}
	m.StepsLeft = b
	return 2097152
ab:
	if int32(uint32(base.I32_ctz(av))>>3)+O != 0 {
		goto ac
	}
	aw = 1048576
ad:
	m.StepsLeft = b
	return aw
ac:
	aw = 2097152
	goto ad
l:
	bG = int32(*(*int8)(unsafe.Add(a, uint32(o-1))))
	if 0 <= bG {
		goto Z
	}
	m.StepsLeft = b
	return 2097152
m:
	bF = int32(*(*int8)(unsafe.Add(a, uint32(o-2))))
	if 0 <= bF {
		goto l
	}
	m.StepsLeft = b
	return 2097152
Y:
	bE = int32(*(*int8)(unsafe.Add(a, uint32(o-3))))
	if 0 <= bE {
		goto m
	}
	m.StepsLeft = b
	return 2097152
C:
	if P != 0 {
		aO = P
		goto n
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k+71))))
	ax = bJ & 1
	if ax != 0 {
		aO = ax
		goto n
	}
	bK = base.B2i32(uint32(c) <= uint32(d))
	if uint32(c) <= uint32(d) {
		aA = bK
		goto o
	}
	ay = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	az = base.B2i32(0 <= ay)
	if 0 <= ay {
		aA = az
		goto o
	}
	ah = d
	ai = d
	aj = az
	ak = f
	al = g
	goto g
n:
	af = aO
	goto D
o:
	if B < 4 {
		ae = d
		E = aA
		F = g
		goto p
	}
	ab = d & 3
	if ab != 0 {
		goto ae
	}
	C = d
af:
	Q = c - 3
	bO = base.B2i32(uint32(Q) <= uint32(C))
	if uint32(Q) <= uint32(C) {
		ae = C
		E = bO
		F = g
		goto p
	}
	D = C
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(D)))
	ac = bP & -2139062144
	aH = 0
	ad = base.B2i32(ac == aH)
	if ad == aH {
		goto ah
	}
	R = D + 4
	bQ = base.B2i32(uint32(R) < uint32(Q))
	if uint32(R) < uint32(Q) {
		D = R
		goto ag
	}
	ae = R
	E = bQ
	F = ad
p:
	G = 1048576
	switch c - ae - 1 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto ai
	default:
		i = G
		goto a
	}
b:
	if l != 0 {
		ah = q
		ai = l
		aj = r
		ak = s
		al = t
		goto g
	}
	m.StepsLeft = b
	return 1048576
ae:
	p = d - ab + 4
	switch ab - 2 {
	case 0:
		goto aj
	case 1:
		goto ak
	default:
	}
	aB = p - 3
	aC = int32(*(*int8)(unsafe.Add(a, uint32(aB))))
	bL = base.B2i32(aC < 0)
	if aC < 0 {
		q = p
		l = aB
		r = bL
		s = f
		t = g
		goto b
	}
aj:
	aD = p - 2
	aE = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	bM = base.B2i32(aE < 0)
	if aE < 0 {
		q = p
		l = aD
		r = bM
		s = f
		t = g
		goto b
	}
ak:
	aF = p - 1
	aG = int32(*(*int8)(unsafe.Add(a, uint32(aF))))
	bN = base.B2i32(aG < 0)
	if aG < 0 {
		q = p
		l = aF
		r = bN
		s = f
		t = g
		goto b
	}
	C = p
	goto af
ah:
	q = D
	l = int32(uint32(base.I32_ctz(ac))>>3) + D
	r = ac
	s = f
	t = ad
	goto b
q:
	aM = c - 1
	aN = int32(*(*int8)(unsafe.Add(a, uint32(aM))))
	bT = base.B2i32(0 <= aN)
	if 0 <= aN {
		i = G
		goto a
	}
	q = bT
	l = aM
	r = E
	s = G
	t = F
	goto b
r:
	aK = c - 2
	aL = int32(*(*int8)(unsafe.Add(a, uint32(aK))))
	bS = base.B2i32(aL < 0)
	if aL < 0 {
		q = bS
		l = aK
		r = E
		s = G
		t = F
		goto b
	}
	goto q
ai:
	aI = c - 3
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(aI))))
	bR = base.B2i32(aJ < 0)
	if aJ < 0 {
		q = bR
		l = aI
		r = E
		s = G
		t = F
		goto b
	}
	goto r
F:
	aQ = base.B2i32(uint32(x) < uint32(c))
	if aQ != 0 {
		ag = aQ
		goto G
	}
	m.StepsLeft = b
	return 2097152
H:
	m.StepsLeft = b - 1
	bW = Fn3608(m, x, c, k)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		a6 = x
		a7 = ag
		a8 = af
		a9 = f
		ba = g
		bb = W
		bc = 0
		goto h
	}
	H = bW
	goto I
J:
	aS = x + H
	aT = base.B2i32(0 < H)
	if 0 < H {
		x = aS
		aP = aT
		goto E
	}
	aU = aS
	aV = aT
	goto K
L:
	y = c - 3
	S = c - 1
	T = c - 2
	goto M
N:
	m.StepsLeft = b - 1
	b2 = Fn3608(m, z, c, k)
	a = m.M
	b = m.StepsLeft
	aW = 1
	b3 = m.G1
	if b3 == aW {
		a6 = I
		a7 = z
		a8 = y
		a9 = J
		ba = S
		bb = T
		bc = aW
		goto h
	}
	U = b2
	goto O
P:
	b5 = base.B2i32(U <= 0)
	if U <= 0 {
		aq = b5
		goto f
	}
	h = 2097152
	e = U + z
	if c == e {
		i = h
		goto a
	}
	if uint32(c) <= uint32(e) {
		goto s
	}
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if 0 <= b6 {
		goto s
	}
	if e != 0 {
		I = e
		z = e
		J = h
		goto d
	}
	i = h
	goto a
s:
	if c-e < 4 {
		ao = e
		goto t
	}
	am = e & 3
	if am != 0 {
		goto al
	}
	V = e
am:
	if uint32(y) <= uint32(V) {
		ao = V
		goto t
	}
	K = V
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	a0 = ca & -2139062144
	if a0 != 0 {
		goto ao
	}
	an = K + 4
	if uint32(an) < uint32(y) {
		K = an
		goto an
	}
	ao = an
t:
	switch c - ao - 1 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto ap
	default:
		i = h
		goto a
	}
c:
	if v != 0 {
		I = A
		z = v
		J = h
		goto d
	}
	ap = h
	goto Q
al:
	u = e - am + 4
	switch am - 2 {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	aX = u - 3
	b7 = int32(*(*int8)(unsafe.Add(a, uint32(aX))))
	if b7 < 0 {
		A = u
		v = aX
		goto c
	}
aq:
	aY = u - 2
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(aY))))
	if b8 < 0 {
		A = u
		v = aY
		goto c
	}
ar:
	aZ = u - 1
	b9 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	if b9 < 0 {
		A = u
		v = aZ
		goto c
	}
	V = u
	goto am
ao:
	a1 = int32(uint32(base.I32_ctz(a0))>>3) + K
	if a1 != 0 {
		I = K
		z = a1
		J = h
		goto d
	}
	i = h
	goto a
u:
	a4 = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	cd = base.B2i32(0 <= a4)
	if 0 <= a4 {
		i = h
		goto a
	}
	A = cd
	v = S
	goto c
v:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	cc = base.B2i32(a3 < 0)
	if a3 < 0 {
		A = cc
		v = T
		goto c
	}
	goto u
ap:
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	cb = base.B2i32(a2 < 0)
	if a2 < 0 {
		A = cb
		v = y
		goto c
	}
	goto v
R:
	a5 = aq
	goto S
T:
	m.StepsLeft = b
	return i
}
func Fn7667(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, cG, cH, cI, cJ, cK, x, cL, cM, cN, cO, cP, cQ, cR, cS, p int32
	var t, bo, bp, aK, ak, bq, X, cT, cU, cV, cW, cX, cY, cZ, f, c0 int32
	var br, bs, bt, aL, Y, u, c1, bu, bv, c2, c3, c4, c5, c6, bw, c7 int32
	var c8, al, bx, c9, aM, da, db, dc, dd, de, df, dg, dh, by, di, dj int32
	var aN, dk, bz, dl, dm, aO, dn, do, dp, dq, dr, ds, bA, dt, du, dv int32
	var bB, dw, c, dx, dy, dz, bC, q, am, dA, bD, bE, dB, B, an, dC int32
	var ao, e, dD, dE, bF, dF, d, dG, Z, dH, ap, dI, dJ, dK, aq, dL int32
	var bG, F, v, dM, dN, ar, dO, dP, bH, dQ, dR, aa, G, dS, dT, dU int32
	var ab, dV, dW, dX, dY, dZ, d0, bI, d1, d2, ac, ad, d3, d4, d5, d6 int32
	var d7, d8, d9, aP, ea, bJ, eb, bK, bL, ec, ed, aQ, ee, as, ef, eg int32
	var aR, eh, ei, bM, ej, bN, ek, bO, bP, bQ, el, em, en, eo, ep, eq int32
	var bR, er, es, et, aS, eu, aT, ev, aU, H, aV, ew, ex, ey, at, C int32
	var ez, eA, eB, I, eC, bS, eD, eE, eF, eG, eH, bT, eI, eJ, au, bU int32
	var eK, eL, eM, eN, eO, eP, eQ, bV, eR, eS, bW, ae, eT, eU, aW, bX int32
	var eV, aX, bY, aY, eW, bZ, eX, eY, aZ, eZ, e0, e1, e2, e3, e4, e5 int32
	var b0, e6, e7, e8, b1, e9, av, fa, aw, b2, fb, fc, fd, fe, ff, J int32
	var fg, fh, fi, fj, fk, fl, af, a0, ax, a1, b3, b4, fm, fn, fo, fp int32
	var fq, fr, fs, a2, ft, fu, K, ay, az, a3, fv, b5, b6, fw, fx, a4 int32
	var fy, fz, a5, fA, fB, b7, fC, b8, fD, b9, ca, cb, fE, fF, fG, fH int32
	var fI, fJ, L, fK, fL, fM, cc, fN, a6, fO, N, cd, D, s, fP, aA int32
	var fQ, fR, fS, r, fT, fU, fV, fW, aB, fX, fY, a7, a8, fZ, f0, f1 int32
	var a9, f2, ba, f3, f4, f5, aC, y, f6, f7, f8, ag, f9, ce, ga, gb int32
	var gc, gd, ge, cf, gf, gg, aD, cg, gh, gi, gj, gk, gl, gm, gn, ch int32
	var gp, gq, ci, ah, gr, gs, bb, cj, gt, bc, ck, bd, gu, cl, gv, gw int32
	var be, gx, gy, gz, gA, gB, gC, gD, cm, gE, gF, gG, cn, gH, aE, gI int32
	var aF, co, gJ, gK, gL, gM, gN, O, gO, gP, gQ, gR, gS, gT, ai, bf int32
	var aG, bg, cp, cq, gU, gV, gW, gX, gY, gZ, g0, bh, g1, g2, P, aH int32
	var aI, bi, g3, cr, cs, g4, g5, bj, g6, g7, bk, g8, g9, ct, ha, cu int32
	var hb, cv, cw, cx, hc, hd, he, hf, hg, hh, Q, hi, hj, hk, cy, hl int32
	var w, hm, aj, hn, ho, hp, hq, hr, bl, hs, aJ, ht, hu, hv, cz, R int32
	var E, S, T, U, V, W, hw, cA, bm, cB, cC, cD, cE, cF, hx, hy int32
	var bn, hz, hA, hB, g, h, i, j, k, l, n, o, hC, hD, hE, hF int32
	var hG, hH, z, hI, hJ, hK int32
	A = 0
	cG = m.G1
	if cG == 2 {
		goto r
	}
	p = l0
	t = l1
	bo = A
	bp = A
	aK = A
	ak = A
	bq = A
	X = A
s:
	cT = m.G1
	if cT == 2 {
		goto t
	}
	f = A
u:
	c0 = m.G1
	if c0 == 0 {
		goto v
	}
	aL = bo
	Y = bp
	u = bq
w:
	c1 = m.G1
	bu = 0
	if base.B2i32(c1 == bu)|base.B2i32(f == bu) != 0 {
		goto x
	}
	c = aL
y:
	dx = m.G1
	if dx == 0 {
		goto z
	}
	q = Y
	am = aK
A:
	dA = m.G1
	if dA == 0 {
		goto B
	}
	B = am
	an = ak
C:
	dC = m.G1
	if dC == 0 {
		goto D
	}
	ao = an
	e = X
E:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(f == 1) != 0 {
		goto F
	}
	d = ao
G:
	dG = m.G1
	if dG == 0 {
		goto H
	}
	Z = B
I:
	dH = m.G1
	if dH == 0 {
		goto J
	}
	ap = t
K:
	dI = m.G1
	if base.B2i32(dI == 0)|base.B2i32(f == 2) != 0 {
		goto L
	}
	aq = Z
M:
	dL = m.G1
	if aq != 0 {
		goto N
	}
	bG = 1
O:
	if bG == 0 {
		N = p
		cd = ap
		D = q
		s = aq
		goto P
	}
	F = ap
	v = aq
Q:
	dM = m.G1
	if dM == 0 {
		goto R
	}
	ar = p
S:
	dO = m.G1
	if dO == 0 {
		goto T
	}
	aa = ar
	G = q
U:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(f == 3) != 0 {
		goto V
	}
	ab = F
W:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(f == 4) != 0 {
		goto X
	}
	aT = aa
Y:
	ev = m.G1
	if ev == 0 {
		R = aT
		E = ab
		S = c
		T = G
		U = v
		V = d
		W = e
		goto b
	}
	aU = aT
	H = ab
	aV = G
d:
	ew = m.G1
	if ew == 0 {
		goto Z
	}
	at = aU
	C = aV
aa:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(f == 5) != 0 {
		goto ab
	}
	I = at
ac:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(f == 6) != 0 {
		goto ad
	}
	av = H
ae:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(f == 7) != 0 {
		goto af
	}
	a6 = av
ag:
	fO = m.G1
	if fO == 0 {
		R = I
		E = a6
		S = c
		T = C
		U = v
		V = d
		W = e
		goto b
	}
	N = I
	cd = a6
	D = C
	s = v
P:
	fP = m.G1
	if fP != 0 {
		goto ah
	}
	aA = s - D
ai:
	fQ = m.G1
	if base.B2i32(fQ == 0)|base.B2i32(f == 8) != 0 {
		goto aj
	}
	r = aA
ak:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(f == 9) != 0 {
		goto al
	}
am:
	fV = m.G1
	if fV == 0 {
		goto an
	}
	aB = N
ao:
	fX = m.G1
	if fX == 0 {
		goto ap
	}
	a8 = aB
aq:
	fZ = m.G1
	if base.B2i32(fZ == 0)|base.B2i32(f == 10) != 0 {
		goto ar
	}
	a9 = a8
as:
	f2 = m.G1
	if f2 == 0 {
		R = a9
		E = r
		S = c
		T = D
		U = s
		V = d
		W = e
		goto b
	}
	ba = a9
e:
	f3 = m.G1
	if f3 == 0 {
		goto at
	}
	aC = ba
	y = D
au:
	f6 = m.G1
	if base.B2i32(f6 == 0)|base.B2i32(f == 11) != 0 {
		goto av
	}
	ag = aC
aw:
	f9 = m.G1
	if base.B2i32(f9 == 0)|base.B2i32(f == 12) != 0 {
		goto ax
	}
	aE = c
ay:
	gI = m.G1
	if base.B2i32(gI == 0)|base.B2i32(f == 13) != 0 {
		goto az
	}
	w = ag
aA:
	hm = m.G1
	if hm == 0 {
		goto aB
	}
	aj = aE
aC:
	hn = m.G1
	if hn == 0 {
		goto aD
	}
aE:
	hp = m.G1
	if base.B2i32(hp == 0)|base.B2i32(f == 14) != 0 {
		goto aF
	}
	bl = w
aG:
	hs = m.G1
	if hs == 0 {
		goto aH
	}
aI:
	aJ = bl
aJ:
	ht = m.G1
	if base.B2i32(ht == 0)|base.B2i32(f == 15) != 0 {
		goto aK
	}
	cz = r
aL:
	R = aJ
	E = cz
	S = aj
	T = y
	U = s
	V = d
	W = e
b:
	hw = m.G1
	if hw == 0 {
		goto aM
	}
	cA = R
	bm = E
	cB = S
	cC = T
	cD = U
	cE = V
	cF = W
aN:
	hx = m.G1
	if hx == 0 {
		goto aO
	}
	bn = cA
aP:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(f == 16) != 0 {
		goto aQ
	}
aR:
	hB = m.G1
	if hB == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 32
	cK = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(x)))
	cM = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(x)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(x)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(x)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	p = cL
	t = cS
	bo = cN
	bp = cM
	aK = cO
	ak = cP
	bq = cQ
	X = cR
	goto s
a:
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hD))) = o
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG + 4
	hH = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(hH)))
	*(*int32)(unsafe.Add(a, uint32(z))) = g
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = n
	hI = m.G2
	hJ = m.G2
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hK + 32
	m.StepsLeft = b
	return 0
t:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 4
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	f = cZ
	goto u
v:
	br = m.G0
	bs = 16
	bt = br - bs
	m.G0 = bt
	aL = br
	Y = p + bs
	u = bt
	goto w
x:
	bv = 0
	c2 = m.G1
	if c2 == 2 {
		goto aT
	}
	al = p
	bx = bv
aU:
	c9 = m.G1
	if c9 != 0 {
		goto aV
	}
	aM = 0
aW:
	da = m.G1
	db = m.G1
	if db == 2 {
		goto aX
	}
	by = bv
aY:
	if base.B2i32(da == 0)|base.B2i32(by == 0) != 0 {
		goto aZ
	}
	aN = al
a0:
	dk = m.G1
	if dk == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dw = m.G1
	if dw == 1 {
		g = p
		h = t
		i = aL
		j = Y
		k = aK
		l = ak
		n = X
		o = 0
		goto a
	}
	c = bB
	goto y
a2:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = al
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = aM
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 8
	bB = 0
	goto f
aT:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 8
	c6 = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bw)))
	c8 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	al = c7
	bx = c8
	goto aU
aV:
	aM = bx
	goto aW
aX:
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de - 4
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	by = dh
	goto aY
aZ:
	m.StepsLeft = b - 1
	di = Fn3567(m, al)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		goto a2
	}
	aN = di
	goto a0
a1:
	if aN < 0 {
		aO = aM
		goto g
	}
	bz = aN & 16777215
	dl = *(*int32)(unsafe.Add(a, _consts[7]))
	if dl <= bz {
		aO = 0
		goto g
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bz<<4)+uint32(_consts[8])))
	aO = dm
g:
	bB = aO
	goto f
z:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	if dy&32 != 0 {
		goto a3
	}
	bC = Y
a4:
	q = bC
	am = base.B2i32(t < 0)
	goto A
a3:
	dz = *(*int32)(unsafe.Add(a, uint32(Y)))
	bC = dz
	goto a4
B:
	if am != 0 {
		cA = p
		bm = t
		cB = c
		cC = q
		cD = am
		cE = ak
		cF = X
		goto aN
	}
	bD = 12
	bE = *(*int32)(unsafe.Add(a, uint32(p+bD)))
	dB = *(*int32)(unsafe.Add(a, uint32(c+bD)))
	B = bE
	an = base.B2i32(dB*t < bE)
	goto C
D:
	if an != 0 {
		*(*int32)(unsafe.Add(a, uint32(u)+8)) = t
		ao = q + B
		e = u + 8
		goto E
	}
	R = p
	E = p
	S = c
	T = q
	U = B
	V = an
	W = X
	goto b
F:
	m.StepsLeft = b - 1
	dE = Fn7618(m, q, ao, e, c)
	a = m.M
	b = m.StepsLeft
	bF = 1
	dF = m.G1
	if dF == bF {
		g = p
		h = t
		i = c
		j = q
		k = B
		l = ao
		n = e
		o = bF
		goto a
	}
	d = dE
	goto G
H:
	if B != d-q {
		Z = base.B2i32(uint32(t) < 4)
		goto I
	}
	R = p
	E = p
	S = c
	T = q
	U = B
	V = d
	W = e
	goto b
J:
	if Z != 0 {
		F = t
		v = Z
		goto Q
	}
	ap = 3
	goto K
L:
	m.StepsLeft = b - 1
	dJ = Fn7105(m, c, q, d, d, 3)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		g = p
		h = ap
		i = c
		j = q
		k = Z
		l = d
		n = e
		o = 2
		goto a
	}
	aq = dJ
	goto M
N:
	bG = dL
	goto O
R:
	dN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ar = base.B2i32(dN != 1)
	goto S
T:
	if ar != 0 {
		aU = ar
		H = F
		aV = q
		goto d
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	bH = dP & 1
	if bH != 0 {
		aU = bH
		H = F
		aV = q
		goto d
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[74]))
	dR = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = dR
	G = dQ
	goto U
V:
	m.StepsLeft = b - 1
	dT = Fn7526(m, aa, 18082042, F, G)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		g = aa
		h = F
		i = c
		j = G
		k = v
		l = d
		n = e
		o = 3
		goto a
	}
	ab = dT
	goto W
X:
	dW = m.G1
	if dW == 2 {
		goto a5
	}
	ac = ab
	ad = c
a6:
	d3 = m.G1
	if d3 == 2 {
		goto a7
	}
	aP = 0
a8:
	ea = m.G1
	if ad != 0 {
		goto a9
	}
	bJ = 1
ba:
	if bJ != 0 {
		goto bb
	}
	as = ac
bc:
	ef = m.G1
	if ef == 0 {
		goto bd
	}
	aR = ad
be:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(aP == 1) != 0 {
		goto bf
	}
	bN = as
bg:
	ek = m.G1
	if ek == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	eu = m.G1
	if eu == 1 {
		g = aa
		h = ab
		i = c
		j = G
		k = v
		l = d
		n = e
		o = 4
		goto a
	}
	aT = aS
	goto Y
a5:
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ - 8
	d0 = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(d0)))
	d1 = *(*int32)(unsafe.Add(a, uint32(bI)))
	d2 = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	ac = d1
	ad = d2
	goto a6
h:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = bQ
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bO
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = bP
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 8
	aS = 0
	goto c
a7:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	aP = d9
	goto a8
a9:
	bJ = ea
	goto ba
bb:
	eb = m.G1
	bK = 0
	if base.B2i32(eb == bK)|base.B2i32(aP == bK) != 0 {
		goto bi
	}
	aQ = ac
bj:
	ee = m.G1
	if ee == 0 {
		goto bk
	}
	as = aQ
	goto bc
bi:
	bL = 0
	m.StepsLeft = b - 1
	ec = Fn3596(m, ac, bL)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		bO = ac
		bP = ad
		bQ = bL
		goto h
	}
	aQ = ec
	goto bj
bk:
	aS = aQ
	goto c
bd:
	eg = *(*int32)(unsafe.Add(a, uint32(ad+68)))
	aR = eg & 16777215
	goto be
bf:
	m.StepsLeft = b - 1
	ei = Fn3596(m, as, aR)
	a = m.M
	b = m.StepsLeft
	bM = 1
	ej = m.G1
	if ej == bM {
		bO = as
		bP = aR
		bQ = bM
		goto h
	}
	bN = ei
	goto bg
bh:
	aS = bN
	goto c
Z:
	ex = *(*int32)(unsafe.Add(a, _consts[75]))
	ey = *(*int32)(unsafe.Add(a, _consts[9]))
	at = ey
	C = ex
	goto aa
ab:
	m.StepsLeft = b - 1
	eA = Fn7526(m, at, 18082042, H, C)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		g = at
		h = H
		i = c
		j = C
		k = v
		l = d
		n = e
		o = 5
		goto a
	}
	I = eA
	goto ac
ad:
	bS = 0
	eD = m.G1
	if eD == 2 {
		goto bl
	}
	au = c
	bU = bS
bm:
	eK = m.G1
	if eK == 2 {
		goto bn
	}
	bV = bS
bo:
	eR = m.G1
	if eR == 0 {
		goto bp
	}
	ae = bU
bq:
	eT = m.G1
	if eT == 0 {
		goto br
	}
	aY = au
bs:
	eW = m.G1
	bZ = 0
	if base.B2i32(eW == bZ)|base.B2i32(bV == bZ) != 0 {
		goto bt
	}
bu:
	eY = m.G1
	if eY == 0 {
		goto bv
	}
	aZ = aY
i:
	eZ = m.G1
	if eZ == 0 {
		goto bw
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e9 = m.G1
	if e9 == 1 {
		g = I
		h = H
		i = c
		j = C
		k = v
		l = d
		n = e
		o = 6
		goto a
	}
	av = b1
	goto ae
bl:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 8
	eH = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(bT)))
	eJ = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	au = eI
	bU = eJ
	goto bm
bx:
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = 0
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 4
	e5 = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aY
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = ae
	e6 = m.G2
	e7 = m.G2
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = e8 + 8
	b1 = 0
	goto j
bn:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 4
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	bV = eQ
	goto bo
bp:
	eS = m.G0
	bW = eS - 16
	m.G0 = bW
	ae = bW
	goto bq
br:
	if au == 0 {
		goto by
	}
	eU = *(*int32)(unsafe.Add(a, uint32(au+68)))
	aW = eU & 16777215
	bX = base.B2i32(255 < uint32(aW))
	if bX == 0 {
		goto bz
	}
	bY = bX
bA:
	*(*int32)(unsafe.Add(a, uint32(ae))) = aW
	aY = bY
	goto bs
by:
	aZ = 2
	goto i
bz:
	eV = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	aX = Fn3086(m, eV, aW)
	a = m.M
	b = m.StepsLeft
	if aX != 2 {
		aZ = aX
		goto i
	}
	bY = aX
	goto bA
bt:
	m.StepsLeft = b - 1
	Fn4012(m, 16795137, ae)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		goto bx
	}
	goto bu
bv:
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	m.G0 = ae + 16
	b1 = aZ
	goto j
af:
	aw = 0
	b2 = 2
	fb = m.G1
	if fb == b2 {
		goto bB
	}
	af = I
	a0 = av
	ax = aw
	a1 = b2
	b3 = aw
	b4 = aw
bC:
	fm = m.G1
	if fm == 2 {
		goto bD
	}
	a2 = aw
bE:
	ft = m.G1
	if ft == 0 {
		goto bF
	}
	ay = a0
	az = b3
	a3 = b4
bG:
	fv = m.G1
	b5 = 0
	if base.B2i32(fv == b5)|base.B2i32(a2 == b5) != 0 {
		goto bH
	}
	a4 = ay
bI:
	fy = m.G1
	if fy == 0 {
		goto bJ
	}
	a5 = ax
bK:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(a2 == 1) != 0 {
		goto bL
	}
	b8 = af
bM:
	fD = m.G1
	if fD == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fN = m.G1
	if fN == 1 {
		g = I
		h = av
		i = c
		j = C
		k = v
		l = d
		n = e
		o = 7
		goto a
	}
	a6 = cc
	goto ag
bB:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 24
	ff = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(J)))
	fh = *(*int32)(unsafe.Add(a, uint32(J)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(J)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(J)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(J)+20))
	fl = *(*int32)(unsafe.Add(a, uint32(J)+4))
	af = fg
	a0 = fl
	ax = fh
	a1 = fi
	b3 = fj
	b4 = fk
	goto bC
l:
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = cb
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 4
	fJ = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(L))) = af
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = b9
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ca
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = az
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = a3
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 24
	cc = 0
	goto k
bD:
	fn = m.G2
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fp - 4
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	a2 = fs
	goto bE
bF:
	fu = m.G0
	K = fu - 16
	m.G0 = K
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = a0
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = af
	ay = K + 12
	az = K
	a3 = K + 8
	goto bG
bH:
	b6 = 1
	m.StepsLeft = b - 1
	fw = Fn8361(m, b6, ay, a3, ax, a1)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == b6 {
		b9 = ay
		ca = ax
		cb = 0
		goto l
	}
	a4 = fw
	goto bI
bJ:
	fz = *(*int32)(unsafe.Add(a, uint32(az)+8))
	a5 = fz
	goto bK
bL:
	m.StepsLeft = b - 1
	fB = Fn8362(m, a5, af, a4)
	a = m.M
	b = m.StepsLeft
	b7 = 1
	fC = m.G1
	if fC == b7 {
		b9 = a4
		ca = a5
		cb = b7
		goto l
	}
	b8 = fB
	goto bM
bN:
	m.G0 = az + 16
	cc = b8
	goto k
ah:
	aA = cd
	goto ai
aj:
	m.StepsLeft = b - 1
	fR = Fn7621(m, N, 0, aA)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		g = N
		h = aA
		i = c
		j = D
		k = s
		l = d
		n = e
		o = 8
		goto a
	}
	r = fR
	goto ak
al:
	m.StepsLeft = b - 1
	Fn7607(m, r, N)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		g = N
		h = r
		i = c
		j = D
		k = s
		l = d
		n = e
		o = 9
		goto a
	}
	goto am
an:
	fW = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aB = base.B2i32(fW != 1)
	goto ao
ap:
	if aB != 0 {
		ba = aB
		goto e
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(c+71))))
	a7 = fY & 1
	if a7 != 0 {
		ba = a7
		goto e
	}
	a8 = a7
	goto aq
ar:
	m.StepsLeft = b - 1
	f0 = Fn7562(m, r, 18082042, 3, 0)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		g = a8
		h = r
		i = c
		j = D
		k = s
		l = d
		n = e
		o = 10
		goto a
	}
	a9 = f0
	goto as
at:
	f4 = *(*int32)(unsafe.Add(a, _consts[75]))
	f5 = *(*int32)(unsafe.Add(a, _consts[9]))
	aC = f5
	y = f4
	goto au
av:
	m.StepsLeft = b - 1
	f7 = Fn7526(m, aC, 18082042, 3, y)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		g = aC
		h = r
		i = c
		j = y
		k = s
		l = d
		n = e
		o = 11
		goto a
	}
	ag = f7
	goto aw
ax:
	ce = 0
	ga = m.G1
	if ga == 2 {
		goto bO
	}
	aD = c
	cg = ce
bP:
	gh = m.G1
	if gh == 2 {
		goto bQ
	}
	ch = ce
bR:
	gp = m.G1
	if gp == 0 {
		goto bS
	}
	ah = cg
bT:
	gr = m.G1
	if gr == 0 {
		goto bU
	}
	bd = aD
bV:
	gu = m.G1
	cl = 0
	if base.B2i32(gu == cl)|base.B2i32(ch == cl) != 0 {
		goto bW
	}
bX:
	gw = m.G1
	if gw == 0 {
		goto bY
	}
	be = bd
m:
	gx = m.G1
	if gx == 0 {
		goto bZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gH = m.G1
	if gH == 1 {
		g = ag
		h = r
		i = c
		j = y
		k = s
		l = d
		n = e
		o = 12
		goto a
	}
	aE = cn
	goto ay
bO:
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd - 8
	ge = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(cf)))
	gg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	aD = gf
	cg = gg
	goto bP
b0:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = 0
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = bd
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = ah
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 8
	cn = 0
	goto n
bQ:
	gi = m.G2
	gj = m.G2
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = gk - 4
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	ch = gn
	goto bR
bS:
	gq = m.G0
	ci = gq - 16
	m.G0 = ci
	ah = ci
	goto bT
bU:
	if aD == 0 {
		goto b1
	}
	gs = *(*int32)(unsafe.Add(a, uint32(aD+68)))
	bb = gs & 16777215
	cj = base.B2i32(255 < uint32(bb))
	if cj == 0 {
		goto b2
	}
	ck = cj
b3:
	*(*int32)(unsafe.Add(a, uint32(ah))) = bb
	bd = ck
	goto bV
b1:
	be = 2
	goto m
b2:
	gt = *(*int32)(unsafe.Add(a, _consts[76]))
	m.StepsLeft = b - 1
	bc = Fn3086(m, gt, bb)
	a = m.M
	b = m.StepsLeft
	if bc != 2 {
		be = bc
		goto m
	}
	ck = bc
	goto b3
bW:
	m.StepsLeft = b - 1
	Fn4012(m, 16795137, ah)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		goto b0
	}
	goto bX
bY:
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	m.G0 = ah + 16
	cn = be
	goto n
az:
	aF = 0
	co = 2
	gJ = m.G1
	if gJ == co {
		goto b4
	}
	ai = ag
	bf = aE
	aG = aF
	bg = co
	cp = aF
	cq = aF
b5:
	gU = m.G1
	if gU == 2 {
		goto b6
	}
	bh = aF
b7:
	g1 = m.G1
	if g1 == 0 {
		goto b8
	}
	aH = bf
	aI = cp
	bi = cq
b9:
	g3 = m.G1
	cr = 0
	if base.B2i32(g3 == cr)|base.B2i32(bh == cr) != 0 {
		goto ca
	}
	bj = aH
cb:
	g6 = m.G1
	if g6 == 0 {
		goto cc
	}
	bk = aG
cd:
	g8 = m.G1
	if base.B2i32(g8 == 0)|base.B2i32(bh == 1) != 0 {
		goto ce
	}
	cu = ai
cf:
	hb = m.G1
	if hb == 0 {
		goto cg
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	hl = m.G1
	if hl == 1 {
		g = ag
		h = r
		i = aE
		j = y
		k = s
		l = d
		n = e
		o = 13
		goto a
	}
	w = cy
	goto aA
b4:
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM - 24
	gN = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(gN)))
	gO = *(*int32)(unsafe.Add(a, uint32(O)))
	gP = *(*int32)(unsafe.Add(a, uint32(O)+8))
	gQ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(O)+16))
	gS = *(*int32)(unsafe.Add(a, uint32(O)+20))
	gT = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ai = gO
	bf = gT
	aG = gP
	bg = gQ
	cp = gR
	cq = gS
	goto b5
p:
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hd))) = cx
	he = m.G2
	hf = m.G2
	hg = *(*int32)(unsafe.Add(a, uint32(hf)))
	*(*int32)(unsafe.Add(a, uint32(he))) = hg + 4
	hh = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(hh)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = cw
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bg
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aI
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = bi
	hi = m.G2
	hj = m.G2
	hk = *(*int32)(unsafe.Add(a, uint32(hj)))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hk + 24
	cy = 0
	goto o
b6:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 4
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	bh = g0
	goto b7
b8:
	g2 = m.G0
	P = g2 - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = bf
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ai
	aH = P + 12
	aI = P
	bi = P + 8
	goto b9
ca:
	cs = 1
	m.StepsLeft = b - 1
	g4 = Fn8361(m, cs, aH, bi, aG, bg)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == cs {
		cv = aH
		cw = aG
		cx = 0
		goto p
	}
	bj = g4
	goto cb
cc:
	g7 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	bk = g7
	goto cd
ce:
	m.StepsLeft = b - 1
	g9 = Fn8362(m, bk, ai, bj)
	a = m.M
	b = m.StepsLeft
	ct = 1
	ha = m.G1
	if ha == ct {
		cv = bj
		cw = bk
		cx = ct
		goto p
	}
	cu = g9
	goto cf
cg:
	m.G0 = aI + 16
	cy = cu
	goto o
aB:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = w
	aj = base.B2i32(w == 0)
	goto aC
aD:
	if aj != 0 {
		goto q
	}
	if w&3 != 0 {
		goto q
	}
	ho = *(*int32)(unsafe.Add(a, uint32(w)))
	if ho&31 == 5 {
		aJ = w
		goto aJ
	}
q:
	goto aE
aF:
	m.StepsLeft = b - 1
	hq = Fn6093(m, w, 5, 16860609, 3377)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		g = w
		h = r
		i = aj
		j = y
		k = s
		l = d
		n = e
		o = 14
		goto a
	}
	bl = hq
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = bl
	goto aI
aK:
	m.StepsLeft = b - 1
	hu = Fn7632(m, r, aJ)
	a = m.M
	b = m.StepsLeft
	hv = m.G1
	if hv == 1 {
		g = aJ
		h = r
		i = aj
		j = y
		k = s
		l = d
		n = e
		o = 15
		goto a
	}
	cz = hu
	goto aL
aM:
	m.G0 = u + 16
	m.StepsLeft = b
	return E
aO:
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	hy = *(*int32)(unsafe.Add(a, _consts[73]))
	bn = hy
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn3992(m, bn, 16894236, u)
	a = m.M
	b = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		g = bn
		h = bm
		i = cB
		j = cC
		k = cD
		l = cE
		n = cF
		o = 16
		goto a
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7755(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, cL, cM, cN, cO, cP, t, cQ, cR, cS, cT, cU, cV, cW, cX, cY int32
	var cZ, c, ab, by, bz, bA, bB, aN, J, bC, e, c0, c1, c2, c3, c4 int32
	var c5, c6, f, c7, c8, bD, aO, aP, bE, c9, da, db, bF, aQ, q, y int32
	var r, aR, dc, bG, dd, de, d, df, bH, ac, ad, dg, bI, bJ, ae, af int32
	var dh, bK, di, dj, bL, dk, bM, ag, dl, bN, bO, dm, dn, aS, do, dp int32
	var dq, bP, ah, ai, aj, dr, ds, dt, aT, du, dv, bQ, bR, aU, F, z int32
	var dw, ak, dx, dy, bS, aV, bT, dz, dA, al, dB, am, dC, bU, dD, dE int32
	var K, dF, aW, dG, I, dH, dI, dJ, dK, dL, L, dM, dN, dO, dP, dQ int32
	var bV, bW, bX, aX, an, dR, dS, dT, dU, dV, dW, dX, ao, dY, dZ, bY int32
	var d0, d1, N, ap, aq, d2, bZ, d3, b0, d4, d5, aY, d6, ar, d7, b1 int32
	var as, d8, d9, b2, ea, O, eb, b3, b4, aZ, a0, ec, ed, ee, b5, ef int32
	var b6, eg, a1, a2, a3, a4, eh, ei, ej, ek, el, em, P, en, eo, ep int32
	var b7, eq, u, er, at, es, b8, et, eu, au, ev, av, ew, b9, aw, a5 int32
	var ca, ax, ex, ey, B, s, ez, eA, eB, cb, eC, ay, eD, eE, eF, Q int32
	var eG, cc, R, eH, cd, az, eI, ce, eJ, eK, a6, eL, S, T, U, V int32
	var W, eM, cf, aA, eN, eO, eP, eQ, eR, aB, eS, eT, eU, eV, a7, cg int32
	var ch, ci, eW, eX, eY, eZ, e0, e1, e2, cj, e3, e4, a8, X, e5, G int32
	var e6, e7, e8, e9, fa, fb, ck, fc, fd, a9, fe, cl, ff, ba, fg, aC int32
	var bb, bc, bd, fh, cm, cn, fi, fj, fk, fl, fm, fn, fo, fp, aD, fq int32
	var fr, fs, ft, fu, H, co, cp, A, C, cq, D, aE, be, cr, fv, fw int32
	var E, v, fx, fy, fz, cs, fA, fB, fC, ct, Y, fD, fE, aF, fF, cu int32
	var fG, fH, Z, fI, aG, fJ, fK, aH, fL, fM, fN, aa, aI, fO, cv, fP int32
	var cw, fQ, fR, aJ, bf, bg, bh, bi, bj, bk, fS, cx, bl, bm, bn, aK int32
	var bo, bp, bq, fT, br, cy, cz, cA, cB, cC, cD, fU, bs, fV, fW, fX int32
	var fY, fZ, bt, f0, f1, f2, aL, cE, cF, f3, f4, f5, f6, f7, f8, f9 int32
	var bu, ga, gb, cG, gc, aM, bv, gd, cH, ge, gf, bw, gg, gh, gi, cI int32
	var gj, gk, cJ, cK, gl, gm, gn, gp, gq, gr, bx, gs, gt, gu, gv, gw int32
	var g, h, i, j, k, l, n, o, p, gx, gy, gz, gA, gB, gC, w int32
	var gD, gE, gF int32
	_ = fQ
	x = 0
	cL = m.G1
	if cL == 2 {
		goto l
	}
	c = l0
	ab = l1
	by = x
	bz = x
	bA = x
	bB = x
	aN = x
	J = x
	bC = x
	e = x
m:
	c0 = m.G1
	if c0 == 2 {
		goto n
	}
	f = x
o:
	c7 = m.G1
	if c7 == 0 {
		goto p
	}
	aQ = by
	q = bz
	y = bA
	r = bB
	aR = bC
q:
	dc = m.G1
	bG = 0
	if base.B2i32(dc == bG)|base.B2i32(f == bG) != 0 {
		goto r
	}
	d = aN
s:
	df = m.G1
	if df == 0 {
		goto t
	}
	ac = ab
	ad = aQ
u:
	dg = m.G1
	if dg == 0 {
		goto v
	}
	ae = ac
	af = ad
w:
	dh = m.G1
	if af != 0 {
		goto x
	}
	bK = 1
y:
	if bK != 0 {
		goto z
	}
	ag = ae
A:
	dl = m.G1
	if dl == 0 {
		goto B
	}
	ah = ag
	ai = af
	aj = J
C:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(f == 2) != 0 {
		goto D
	}
	aT = ah
E:
	du = m.G1
	if du == 0 {
		goto F
	}
	bR = ai
G:
	aU = aT
	F = bR
	z = aj
H:
	dw = m.G1
	if dw != 0 {
		goto I
	}
	ak = base.B2i32(aU == 3145728)
J:
	dx = m.G1
	if dx == 0 {
		goto K
	}
	al = ak
L:
	dB = m.G1
	if dB == 0 {
		goto M
	}
	am = al
N:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 3) != 0 {
		goto O
	}
	K = am
P:
	dF = m.G1
	if dF == 0 {
		goto Q
	}
	aW = K
R:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(f == 4) != 0 {
		goto S
	}
	u = q
T:
	er = m.G1
	if er != 0 {
		goto U
	}
	at = y + 12
V:
	es = m.G1
	if base.B2i32(es == 0)|base.B2i32(f == 5) != 0 {
		goto W
	}
	au = at
X:
	ev = m.G1
	if ev != 0 {
		goto Y
	}
	av = base.B2i32(au == 2)
Z:
	ew = m.G1
	if ew == 0 {
		goto aa
	}
	b9 = av
ab:
	aw = au
	a5 = b9
	ca = r
	ax = z
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = m.G1
	if ex == 0 {
		goto ad
	}
	B = a5
	s = ca
ae:
	ez = m.G1
	if base.B2i32(ez == 0)|base.B2i32(f == 6) != 0 {
		goto af
	}
	cb = aw
ag:
	eC = m.G1
	if eC != 0 {
		goto ah
	}
	ay = y + 12
ai:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(f == 7) != 0 {
		goto aj
	}
	Q = ay
ak:
	eG = m.G1
	if eG == 0 {
		goto al
	}
	R = ax
am:
	eH = m.G1
	if eH == 0 {
		goto an
	}
	az = Q
ao:
	eI = m.G1
	if base.B2i32(eI == 0)|base.B2i32(f == 8) != 0 {
		goto ap
	}
	a6 = c
aq:
	eL = m.G1
	if eL == 0 {
		bl = a6
		bm = az
		bn = B
		aK = u
		bo = s
		bp = R
		bq = e
		goto d
	}
	S = a6
	T = az
	U = B
	V = s
	W = R
e:
	eM = m.G1
	if base.B2i32(eM == 0)|base.B2i32(f == 9) != 0 {
		goto ar
	}
as:
	fu = m.G1
	if fu == 0 {
		bl = S
		bm = T
		bn = U
		aK = u
		bo = V
		bp = W
		bq = e
		goto d
	}
	H = S
	co = T
	cp = U
	A = u
	C = V
	cq = W
	D = e
at:
	aE = co
	be = cp
	cr = cq
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = m.G1
	if fv == 0 {
		goto av
	}
	E = be
	v = cr
aw:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(f == 10) != 0 {
		goto ax
	}
	cs = aE
ay:
	fA = m.G1
	if fA == 0 {
		goto az
	}
	Y = cs
aA:
	fD = m.G1
	if fD == 0 {
		goto aB
	}
	aF = Y
aC:
	fF = m.G1
	if base.B2i32(fF == 0)|base.B2i32(f == 11) != 0 {
		goto aD
	}
	Z = aF
aE:
	fI = m.G1
	if fI == 0 {
		goto aF
	}
	aG = Z
f:
	fJ = m.G1
	if fJ == 0 {
		goto aG
	}
	aH = H
aH:
	fL = m.G1
	if base.B2i32(fL == 0)|base.B2i32(f == 12) != 0 {
		goto aI
	}
aJ:
	fN = m.G1
	if fN == 0 {
		goto aK
	}
	aa = aH
	aI = aG
aL:
	fO = m.G1
	cv = 0
	if base.B2i32(fO == cv)&base.B2i32(v < cv) != 0 {
		aJ = aa
		bf = aI
		bg = E
		bh = A
		bi = C
		bj = v
		bk = D
		goto g
	}
	fP = m.G1
	if base.B2i32(fP == 0)|base.B2i32(f == 13) != 0 {
		goto aM
	}
aN:
	aJ = aa
	bf = aI
	bg = E
	bh = A
	bi = C
	bj = v
	bk = D
g:
	fS = m.G1
	if fS != 0 {
		goto aO
	}
	cx = aJ
aP:
	bl = aJ
	bm = bf
	bn = bg
	aK = cx
	bo = bi
	bp = bj
	bq = bk
d:
	fT = m.G1
	if fT == 0 {
		goto aQ
	}
	br = bl
	cy = bm
	cz = bn
	cA = aK
	cB = bo
	cC = bp
	cD = bq
aR:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(f == 14) != 0 {
		goto aS
	}
aT:
	gw = m.G1
	if gw == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 40
	cP = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(t)))
	cR = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cT = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cU = *(*int32)(unsafe.Add(a, uint32(t)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(t)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(t)+28))
	cX = *(*int32)(unsafe.Add(a, uint32(t)+32))
	cY = *(*int32)(unsafe.Add(a, uint32(t)+36))
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = cQ
	ab = cZ
	by = cR
	bz = cT
	bA = cS
	bB = cU
	aN = cV
	J = cW
	bC = cX
	e = cY
	goto m
a:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = p
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = aR
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = o
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 40
	m.StepsLeft = b
	return 0
n:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	f = c6
	goto o
p:
	c8 = m.G0
	bD = 16
	aO = c8 - bD
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO)+12)) = 0
	aP = c + bD
	bE = c + 12
	c9 = *(*int32)(unsafe.Add(a, uint32(bE)))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if da&32 != 0 {
		goto aV
	}
	bF = aP
aW:
	aQ = bE
	q = aP
	y = aO
	r = bF
	aR = c9
	goto q
aV:
	db = *(*int32)(unsafe.Add(a, uint32(aP)))
	bF = db
	goto aW
r:
	m.StepsLeft = b - 1
	dd = Fn7836(m, ab)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		g = c
		h = ab
		i = aQ
		j = q
		k = r
		l = aN
		n = J
		o = e
		p = 0
		goto a
	}
	d = dd
	goto s
t:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = bH & 3145728
	ad = bH
	goto u
v:
	if ac != 0 {
		aU = ac
		F = ad
		z = J
		goto H
	}
	bI = 127
	bJ = int32(uint32(ad)>>22) & bI
	ae = bJ
	af = base.B2i32(bJ != bI)
	goto w
x:
	bK = dh
	goto y
z:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(f == 1) != 0 {
		goto aX
	}
	bM = ae
aY:
	ag = bM
	goto A
aX:
	m.StepsLeft = b - 1
	dj = Fn3567(m, c)
	a = m.M
	b = m.StepsLeft
	bL = 1
	dk = m.G1
	if dk == bL {
		g = c
		h = ae
		i = af
		j = q
		k = r
		l = d
		n = J
		o = e
		p = bL
		goto a
	}
	bM = dj
	goto aY
B:
	bN = 0
	if ag < bN {
		aS = bN
		goto h
	}
	bO = ag & 16777215
	dm = *(*int32)(unsafe.Add(a, _consts[7]))
	if dm <= bO {
		aS = 0
		goto h
	}
	dn = *(*int32)(unsafe.Add(a, uint32(bO<<4)+uint32(_consts[8])))
	aS = dn
h:
	do = *(*int32)(unsafe.Add(a, uint32(c+12)))
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dp&32 != 0 {
		goto aZ
	}
	bP = q
a0:
	ah = bP
	ai = aS
	aj = do
	goto C
aZ:
	dq = *(*int32)(unsafe.Add(a, uint32(q)))
	bP = dq
	goto a0
D:
	m.StepsLeft = b - 1
	ds = Fn7539(m, ah, aj, ai)
	a = m.M
	b = m.StepsLeft
	dt = m.G1
	if dt == 1 {
		g = c
		h = ah
		i = ai
		j = q
		k = r
		l = d
		n = aj
		o = e
		p = 2
		goto a
	}
	aT = ds
	goto E
F:
	dv = *(*int32)(unsafe.Add(a, uint32(c)))
	bQ = dv&-3145729 | aT
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	bR = bQ
	goto G
I:
	ak = aU
	goto J
K:
	if ak != 0 {
		br = c
		cy = ak
		cz = F
		cA = q
		cB = r
		cC = z
		cD = e
		goto aR
	}
	dy = m.G0
	bS = 16
	aV = dy - bS
	m.G0 = aV
	bT = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = bT
	dz = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	m.StepsLeft = b - 1
	dA = Fn8587(m, dz)
	a = m.M
	b = m.StepsLeft
	m.G0 = aV + bS
	al = base.B2i32(base.B2i32(dA != 0) == 0)
	goto L
M:
	if al != 0 {
		aW = al
		goto R
	}
	am = y + 12
	goto N
O:
	bU = 1
	m.StepsLeft = b - 1
	dD = Fn7837(m, c, d, am, bU)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == bU {
		g = c
		h = am
		i = F
		j = q
		k = r
		l = d
		n = z
		o = e
		p = 3
		goto a
	}
	K = dD
	goto P
Q:
	if K == 2 {
		aJ = c
		bf = K
		bg = F
		bh = q
		bi = r
		bj = z
		bk = e
		goto g
	}
	H = c
	co = K
	cp = 0
	A = q
	C = r
	cq = z
	D = c + 12
	goto at
S:
	I = 0
	dH = m.G1
	if dH == 2 {
		goto a1
	}
	bV = I
	bW = I
	bX = I
	aX = I
	an = I
a2:
	dR = m.G1
	if dR == 2 {
		goto a3
	}
	ao = I
a4:
	dY = m.G1
	if dY == 0 {
		goto a5
	}
	N = bV
	ap = bW
	aq = bX
a6:
	d2 = m.G1
	if ap != 0 {
		goto a7
	}
	bZ = 1
a8:
	if bZ != 0 {
		goto a9
	}
	ar = N
ba:
	d7 = m.G1
	if d7 == 0 {
		goto bb
	}
	as = ap
bc:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(ao == 1) != 0 {
		goto bd
	}
	O = ar
be:
	eb = m.G1
	if eb == 0 {
		goto bf
	}
	aZ = as
	a0 = an
bg:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(ao == 2) != 0 {
		goto bh
	}
	b5 = aX
bi:
	ef = m.G1
	if ef == 0 {
		goto bj
	}
bk:
	b6 = O
bl:
	eg = m.G1
	if eg == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eq = m.G1
	if eq == 1 {
		g = c
		h = aW
		i = F
		j = q
		k = r
		l = d
		n = z
		o = e
		p = 4
		goto a
	}
	u = b7
	goto T
a1:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 20
	dL = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(L)))
	dN = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dP = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dQ = *(*int32)(unsafe.Add(a, uint32(L)+16))
	bV = dM
	bW = dN
	bX = dO
	aX = dQ
	an = dP
	goto a2
b:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = a4
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(P))) = a1
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = a3
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = aX
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 20
	b7 = 0
	goto i
a3:
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU - 4
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	ao = dX
	goto a4
a5:
	dZ = m.G0
	bY = dZ - 16
	m.G0 = bY
	d0 = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	d1 = Fn4578(m, 24)
	a = m.M
	b = m.StepsLeft
	N = d0
	ap = base.B2i32(d1 == 0)
	aq = bY
	goto a6
a7:
	bZ = d2
	goto a8
a9:
	d3 = m.G1
	b0 = 0
	if base.B2i32(d3 == b0)|base.B2i32(ao == b0) != 0 {
		goto bn
	}
	aY = N
bo:
	d6 = m.G1
	if d6 == 0 {
		b6 = aY
		goto bl
	}
	ar = aY
	goto ba
bn:
	m.StepsLeft = b - 1
	d4 = Fn4462(m, N, 8199, 24)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		a1 = N
		a2 = ap
		a3 = an
		a4 = 0
		goto b
	}
	aY = d4
	goto bo
bb:
	b1 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = b1
	as = b1
	goto bc
bd:
	m.StepsLeft = b - 1
	d9 = Fn4461(m, as, ar, 7, 24)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	ea = m.G1
	if ea == b2 {
		a1 = ar
		a2 = as
		a3 = an
		a4 = b2
		goto b
	}
	O = d9
	goto be
bf:
	b3 = O + 20
	*(*int32)(unsafe.Add(a, uint32(b3))) = 0
	b4 = O + 12
	*(*int64)(unsafe.Add(a, uint32(b4))) = 0
	aZ = b3
	a0 = b4
	goto bg
bh:
	m.StepsLeft = b - 1
	ed = Fn4536(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		a1 = O
		a2 = aZ
		a3 = a0
		a4 = 2
		goto b
	}
	b5 = ed
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(a0))) = 0
	*(*int32)(unsafe.Add(a, uint32(aZ))) = b5
	goto bk
bm:
	m.G0 = aq + 16
	b7 = b6
	goto i
U:
	at = aW
	goto V
W:
	b8 = 1
	m.StepsLeft = b - 1
	et = Fn7837(m, c, d, at, b8)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == b8 {
		g = c
		h = at
		i = F
		j = u
		k = r
		l = d
		n = z
		o = e
		p = 5
		goto a
	}
	au = et
	goto X
Y:
	av = F
	goto Z
aa:
	if av != 0 {
		S = c
		T = au
		U = av
		V = r
		W = z
		goto e
	}
	b9 = 0
	goto ab
ad:
	ey = *(*int32)(unsafe.Add(a, uint32(y)+12))
	B = ey
	s = a5
	goto ae
af:
	m.StepsLeft = b - 1
	eA = Fn3076(m, u, aw)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		g = c
		h = aw
		i = B
		j = u
		k = s
		l = d
		n = ax
		o = e
		p = 6
		goto a
	}
	cb = eA
	goto ag
ah:
	ay = cb
	goto ai
aj:
	m.StepsLeft = b - 1
	eE = Fn7837(m, c, d, ay, 0)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		g = c
		h = ay
		i = B
		j = u
		k = s
		l = d
		n = ax
		o = e
		p = 7
		goto a
	}
	Q = eE
	goto ak
al:
	cc = base.B2i32(Q != 2)
	if Q != 2 {
		aw = Q
		a5 = B
		ca = s
		ax = cc
		goto ac
	}
	R = cc
	goto am
an:
	cd = base.B2i32(s < 0)
	if s < 0 {
		S = c
		T = cd
		U = B
		V = s
		W = R
		goto e
	}
	az = cd
	goto ao
ap:
	ce = 1
	m.StepsLeft = b - 1
	eJ = Fn7838(m, d, c, s, ce, 0)
	a = m.M
	b = m.StepsLeft
	eK = m.G1
	if eK == ce {
		g = c
		h = az
		i = B
		j = u
		k = s
		l = d
		n = R
		o = e
		p = 8
		goto a
	}
	a6 = eJ
	goto aq
ar:
	cf = 2
	aA = 0
	eN = m.G1
	if eN == cf {
		goto bp
	}
	a7 = cf
	cg = aA
	ch = aA
	ci = aA
bq:
	eW = m.G1
	if eW == 2 {
		goto br
	}
	cj = aA
bs:
	e3 = m.G1
	if e3 == 0 {
		goto bt
	}
	bb = cg
	bc = ch
	bd = ci
bu:
	fh = m.G1
	cm = 0
	if base.B2i32(fh == cm)|base.B2i32(cj == cm) != 0 {
		goto bv
	}
bw:
	fj = m.G1
	if fj == 0 {
		goto bx
	}
j:
	ft = m.G1
	if ft == 1 {
		g = S
		h = T
		i = U
		j = u
		k = V
		l = d
		n = W
		o = e
		p = 9
		goto a
	}
	goto as
bp:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 16
	eR = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(aB)))
	eT = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	a7 = eS
	cg = eT
	ch = eV
	ci = eU
	goto bq
by:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = 0
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = a7
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bc
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 16
	goto j
br:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	cj = e2
	goto bs
bt:
	e4 = m.G0
	a8 = e4 - 16
	m.G0 = a8
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = X
	e5 = *(*int32)(unsafe.Add(a, uint32(X+8)))
	G = e5
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if e6 != 0 {
		goto bA
	}
bB:
	e8 = *(*int32)(unsafe.Add(a, uint32(G+16)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	if e9&2147418113 == 1717960705 {
		goto bC
	}
	ck = G + 28
	fc = *(*int32)(unsafe.Add(a, uint32(X)))
	fd = *(*int32)(unsafe.Add(a, uint32(X+4)))
	if uint32(ck) < uint32(fc+fd<<2) {
		G = ck
		goto bz
	}
	aC = 0
c:
	bb = aC
	bc = X
	bd = a8
	goto bu
bD:
	a9 = *(*int32)(unsafe.Add(a, uint32(G+16)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if fe&2 != 0 {
		aC = a9
		goto c
	}
	cl = a9
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cl-4)))
	ba = ff & -4
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if fg&2 == 0 {
		cl = ba
		goto bE
	}
	aC = ba
	goto c
bA:
	e7 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if e7 != 0 {
		goto bD
	}
	goto bB
bC:
	fa = *(*int32)(unsafe.Add(a, uint32(G+8)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa+4)))
	aC = fb
	goto c
bv:
	cn = 1
	m.StepsLeft = b - 1
	Fn8652(m, bc, bb, cn, a7)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == cn {
		goto by
	}
	goto bw
bx:
	m.G0 = bd + 16
	goto j
av:
	fw = *(*int32)(unsafe.Add(a, uint32(y)+12))
	E = fw
	v = be
	goto aw
ax:
	m.StepsLeft = b - 1
	fy = Fn8776(m, aE)
	a = m.M
	b = m.StepsLeft
	fz = m.G1
	if fz == 1 {
		g = H
		h = aE
		i = E
		j = A
		k = C
		l = d
		n = v
		o = D
		p = 10
		goto a
	}
	cs = fy
	goto ay
az:
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if fB&32 != 0 {
		goto bF
	}
	ct = A
bG:
	Y = base.B2i32(ct != C)
	goto aA
bF:
	fC = *(*int32)(unsafe.Add(a, uint32(A)))
	ct = fC
	goto bG
aB:
	if Y != 0 {
		aG = Y
		goto f
	}
	fE = *(*int32)(unsafe.Add(a, uint32(D)))
	if aR != fE {
		aG = Y
		goto f
	}
	aF = y + 12
	goto aC
aD:
	cu = 1
	m.StepsLeft = b - 1
	fG = Fn7837(m, H, d, aF, cu)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == cu {
		g = H
		h = aF
		i = E
		j = A
		k = C
		l = d
		n = v
		o = D
		p = 11
		goto a
	}
	Z = fG
	goto aE
aF:
	if Z == 2 {
		aa = H
		aI = Z
		goto aL
	}
	aE = Z
	be = E
	cr = v
	goto au
aG:
	fK = *(*int32)(unsafe.Add(a, _consts[50]))
	aH = fK
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn3992(m, aH, 16901538, 0)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		g = aH
		h = aG
		i = E
		j = A
		k = C
		l = d
		n = v
		o = D
		p = 12
		goto a
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	cw = 1
	m.StepsLeft = b - 1
	fQ = Fn7838(m, d, aa, v, cw, 0)
	a = m.M
	b = m.StepsLeft
	fR = m.G1
	if fR == cw {
		g = aa
		h = aI
		i = E
		j = A
		k = C
		l = d
		n = v
		o = D
		p = 13
		goto a
	}
	goto aN
aO:
	cx = bh
	goto aP
aQ:
	m.G0 = y + 16
	m.StepsLeft = b
	return aK
aS:
	bs = 0
	fV = m.G1
	if fV == 2 {
		goto bH
	}
	aL = br
	cE = bs
	cF = bs
bI:
	f3 = m.G1
	if f3 == 2 {
		goto bJ
	}
	bu = bs
bK:
	ga = m.G1
	if ga == 0 {
		goto bL
	}
	aM = cE
	bv = cF
bM:
	gd = m.G1
	cH = 0
	if base.B2i32(gd == cH)|base.B2i32(bu == cH) != 0 {
		goto bN
	}
	bw = aL
bO:
	gg = m.G1
	if gg == 0 {
		goto bP
	}
bQ:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(bu == 1) != 0 {
		goto bR
	}
bS:
	gk = m.G1
	if gk == 0 {
		goto bT
	}
bU:
	gv = m.G1
	if gv == 1 {
		g = br
		h = cy
		i = cz
		j = cA
		k = cB
		l = d
		n = cC
		o = cD
		p = 14
		goto a
	}
	goto aT
bH:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 12
	fZ = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(bt)))
	f1 = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	aL = f0
	cE = f2
	cF = f1
	goto bI
k:
	gl = m.G2
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = cK
	gn = m.G2
	gp = m.G2
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = gq + 4
	gr = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = cJ
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = bv
	gs = m.G2
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	*(*int32)(unsafe.Add(a, uint32(gs))) = gu + 12
	goto bU
bJ:
	f4 = m.G2
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = f6 - 4
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	bu = f9
	goto bK
bL:
	gb = m.G0
	cG = gb - 16
	m.G0 = cG
	gc = *(*int32)(unsafe.Add(a, _consts[52]))
	aM = cG
	bv = gc
	goto bM
bN:
	m.StepsLeft = b - 1
	ge = Fn4284(m, aL)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		cJ = aL
		cK = 0
		goto k
	}
	bw = ge
	goto bO
bP:
	gh = *(*int32)(unsafe.Add(a, uint32(bw+4)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = gh
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn3992(m, bv, 16813694, aM)
	a = m.M
	b = m.StepsLeft
	cI = 1
	gj = m.G1
	if gj == cI {
		cJ = bw
		cK = cI
		goto k
	}
	goto bS
bT:
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7794(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, cs, ct, cu, cv, cw, E, cx, cy, cz, cA, cB, cC, c, k, bh int32
	var S, bi, n, cD, cE, cF, cG, cH, cI, cJ, d, cK, cL, bj, ah, p int32
	var cM, bk, cN, bl, aF, cO, bm, aG, cP, cQ, cR, cS, cT, F, cU, cV int32
	var cW, cX, cY, cZ, ai, aj, aH, ak, aI, bn, c0, T, c1, c2, c3, c4 int32
	var c5, c6, c7, aJ, c8, bo, aK, c9, da, r, db, dc, bp, U, dd, aL int32
	var aM, bq, de, aN, br, df, bs, dg, dh, bt, bu, bv, bw, di, dj, dk int32
	var dl, dm, dn, G, do, dp, dq, bx, dr, V, ds, dt, by, bz, bA, al int32
	var du, aO, dv, dw, dx, dy, dz, H, dA, dB, dC, dD, dE, dF, am, an int32
	var aP, ao, aQ, bB, dG, W, dH, dI, dJ, dK, dL, dM, dN, aR, dO, bC int32
	var aS, dP, dQ, s, dR, dS, bD, X, dT, aT, aU, bE, dU, aV, bF, dV int32
	var bG, dW, dX, bH, bI, bJ, bK, dY, dZ, d0, d1, d2, d3, I, d4, d5 int32
	var d6, bL, bM, d7, Y, d8, bN, bO, l, w, d9, ea, bP, bQ, eb, ec int32
	var ap, ed, ee, ef, eg, eh, ei, aq, ej, ek, el, em, ar, aW, aX, aY int32
	var en, eo, ep, eq, er, es, et, eu, bR, bS, bT, ev, ew, bU, ex, ey int32
	var ez, eA, eB, eC, eD, as, eE, eF, eG, bV, eH, at, eI, eJ, eK, J int32
	var eL, y, eM, eN, eO, eP, bW, eQ, eR, aZ, eS, bX, eT, a0, eU, eV int32
	var bY, K, eW, eX, bZ, eY, eZ, b0, b1, a1, e0, e1, z, e2, e3, e4 int32
	var b2, e5, b3, a2, e6, b4, L, au, Z, e7, e8, e9, aa, fa, fb, fc int32
	var ab, x, N, fd, fe, av, ff, fg, fh, ac, fi, b5, b6, O, q, b7 int32
	var fj, b8, fk, a3, a4, fl, A, ad, fm, fn, fo, u, fp, fq, fr, fs int32
	var B, ft, fu, fv, C, fw, fx, fy, aw, fz, fA, fB, a5, fC, o, ax int32
	var ay, P, t, fD, fE, fF, ae, az, fG, b9, fH, fI, v, fJ, fK, fL int32
	var fM, fN, fO, ca, fP, fQ, a6, aA, fR, fS, fT, fU, fV, fW, fX, a7 int32
	var fY, cb, fZ, f0, a8, f1, f2, cc, f3, cd, ce, f4, f5, f6, f7, f8 int32
	var f9, cf, ga, gb, gc, gd, ge, gf, gg, aB, af, gh, cg, gi, gj, D int32
	var gk, gl, gm, gn, gp, gq, ch, gr, gs, a9, aC, gt, gu, gv, gw, gx int32
	var gy, gz, ba, gA, ci, gB, gC, bb, gD, gE, cj, gF, ck, cl, gG, gH int32
	var gI, gJ, gK, gL, cm, gM, gN, gO, gP, gQ, gR, ag, gS, gT, gU, aD int32
	var gV, gW, gX, gY, cn, bc, co, cp, cq, cr, gZ, bd, aE, be, bf, bg int32
	var g0, g1, g2, e, f, g, h, i, j, g3, g4, g5, g6, g7, g8, Q int32
	var g9, ha, hb int32
	_, _ = f2, gE
	R = 0
	cs = m.G1
	if cs == 2 {
		goto x
	}
	c = l0
	k = l1
	bh = R
	S = R
	bi = R
	n = R
y:
	cD = m.G1
	if cD == 2 {
		goto z
	}
	d = R
A:
	cK = m.G1
	if cK == 0 {
		goto B
	}
	ah = bh
	p = bi
C:
	cM = m.G1
	if cM == 0 {
		goto D
	}
	aF = ah
E:
	cO = m.G1
	bm = 0
	if base.B2i32(cO == bm)|base.B2i32(d == bm) != 0 {
		goto F
	}
	V = aF
G:
	ds = m.G1
	if ds == 0 {
		goto H
	}
	al = V
f:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(d == 1) != 0 {
		goto I
	}
	Y = al
J:
	d8 = m.G1
	if d8 == 0 {
		goto K
	}
	bO = S
L:
	l = Y
	w = bO
g:
	d9 = m.G1
	if d9 == 0 {
		goto M
	}
	ap = k
N:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(d == 2) != 0 {
		goto O
	}
	at = ap
P:
	eI = m.G1
	if eI == 0 {
		goto Q
	}
	L = at
	au = l
	Z = w
R:
	e7 = m.G1
	if base.B2i32(e7 == 0)|base.B2i32(d == 3) != 0 {
		goto S
	}
	aa = au
T:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(d == 4) != 0 {
		goto U
	}
V:
	fc = m.G1
	if fc == 0 {
		O = L
		q = aa
		b7 = Z
		goto W
	}
	ab = L
	x = aa
	N = Z
b:
	fd = m.G1
	if fd == 0 {
		goto X
	}
	av = ab
Y:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(d == 5) != 0 {
		goto Z
	}
	ac = av
aa:
	fi = m.G1
	if fi == 0 {
		goto ab
	}
	b6 = N
ac:
	O = ac
	q = x
	b7 = b6
W:
	fj = m.G1
	if fj == 0 {
		goto ad
	}
	A = b7
	ad = n
ae:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(d == 6) != 0 {
		goto af
	}
	u = O
ag:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(d == 7) != 0 {
		goto ah
	}
ai:
	fr = m.G1
	if fr == 0 {
		goto aj
	}
	B = ad
ak:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(d == 8) != 0 {
		goto al
	}
	C = A
am:
	fw = m.G1
	if base.B2i32(fw == 0)|base.B2i32(d == 9) != 0 {
		goto an
	}
ao:
	fy = m.G1
	if fy == 0 {
		goto ap
	}
	aw = c
aq:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(d == 10) != 0 {
		goto ar
	}
	a5 = aw
as:
	fC = m.G1
	if fC == 0 {
		bc = a5
		co = u
		cp = q
		cq = C
		cr = B
		goto at
	}
	o = a5
	ax = u
	ay = q
	P = C
	t = B
c:
	fD = m.G1
	if fD == 0 {
		goto au
	}
	ae = ax
	az = ay
av:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(d == 11) != 0 {
		goto aw
	}
	v = az
ax:
	fJ = m.G1
	if base.B2i32(fJ == 0)|base.B2i32(d == 12) != 0 {
		goto ay
	}
az:
	ge = m.G1
	if ge == 0 {
		goto aA
	}
	aB = ae
	af = P
aB:
	gh = m.G1
	if base.B2i32(gh == 0)|base.B2i32(d == 13) != 0 {
		goto aC
	}
	D = aB
aD:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(d == 14) != 0 {
		goto aE
	}
aF:
	gQ = m.G1
	if gQ == 0 {
		goto aG
	}
	ag = af
aH:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(d == 15) != 0 {
		goto aI
	}
	aD = o
aJ:
	gV = m.G1
	if gV == 0 {
		goto aK
	}
aL:
	gW = m.G1
	if base.B2i32(gW == 0)|base.B2i32(d == 16) != 0 {
		goto aM
	}
	cn = aD
aN:
	bc = cn
	co = D
	cp = v
	cq = ag
	cr = t
at:
	gZ = m.G1
	if gZ == 0 {
		goto aO
	}
	bd = bc
	aE = co
	be = cp
	bf = cq
	bg = cr
h:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(d == 17) != 0 {
		goto aP
	}
aQ:
	g2 = m.G1
	if g2 == 0 {
		goto aR
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 24
	cw = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(E)))
	cy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(E)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(E)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(E)+4))
	c = cx
	k = cC
	bh = cy
	S = cz
	bi = cA
	n = cB
	goto y
a:
	g3 = m.G2
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = j
	g5 = m.G2
	g6 = m.G2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = g7 + 4
	g8 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(g8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = e
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = i
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb + 24
	m.StepsLeft = b
	return 0
z:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	d = cJ
	goto A
B:
	cL = m.G0
	bj = cL - 32
	m.G0 = bj
	ah = base.B2i32(k == 0)
	p = bj
	goto C
D:
	if ah != 0 {
		al = ah
		goto f
	}
	bk = k & 3
	if bk != 0 {
		al = bk
		goto f
	}
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	bl = base.B2i32(2 <= uint32(cN&31-5))
	if bl != 0 {
		aF = bl
		goto E
	}
	l = k
	w = S
	goto g
F:
	aG = 0
	cP = m.G1
	if cP == 2 {
		goto aS
	}
	ai = k
	aj = 5
	aH = 16860609
	ak = 3377
	aI = aG
	bn = aG
aT:
	c0 = m.G1
	if c0 != 0 {
		goto aU
	}
	T = 2
aV:
	c1 = m.G1
	if c1 == 2 {
		goto aW
	}
	aJ = aG
aX:
	c8 = m.G1
	bo = 0
	if base.B2i32(c8 == bo)|base.B2i32(aJ == bo) != 0 {
		goto aY
	}
	r = aI
aZ:
	db = m.G1
	if db == 0 {
		goto a0
	}
	aN = aj
	br = T
a1:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(aJ == 1) != 0 {
		goto a2
	}
a3:
	dh = m.G1
	if dh == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dr = m.G1
	if dr == 1 {
		e = c
		f = k
		g = aF
		h = S
		i = n
		j = 0
		goto a
	}
	V = bx
	goto G
j:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = bw
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = bv
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = bu
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 24
	bx = 0
	goto i
aS:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 24
	cT = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = *(*int32)(unsafe.Add(a, uint32(F)))
	cV = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(F)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(F)+16))
	cZ = *(*int32)(unsafe.Add(a, uint32(F)+20))
	ai = cU
	aj = cV
	aH = cW
	ak = cX
	aI = cY
	bn = cZ
	goto aT
aU:
	T = bn
	goto aV
aW:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	aJ = c7
	goto aX
aY:
	aK = 0
	m.StepsLeft = b - 1
	c9 = Fn8761(m, ai, ak, aK, aK)
	a = m.M
	b = m.StepsLeft
	da = m.G1
	if da == 1 {
		bt = aj
		bu = T
		bv = aI
		bw = aK
		goto j
	}
	r = c9
	goto aZ
a0:
	switch r - 2 {
	case 0, 8:
		bq = T
		goto a5
	default:
	}
	if r == 0 {
		goto k
	}
	if r&3 != 0 {
		goto k
	}
	dc = *(*int32)(unsafe.Add(a, uint32(r)))
	aL = T
	aM = dc & 31
l:
	if aM != aj {
		goto a6
	}
	bq = r
a5:
	bx = bq
	goto i
a6:
	m.StepsLeft = b - 1
	de = Fn7946(m, ak)
	a = m.M
	b = m.StepsLeft
	aN = de
	br = aL
	goto a1
k:
	bp = 1
	U = base.I32_rotl(r, int32(31))
	if base.B2i32(uint32(U) <= 5)&(int32(base.Ui32(int32(43))>>(uint(U)%32))&bp) == 0 {
		aL = U
		aM = r&bp | 20
		goto l
	}
	dd = *(*int32)(unsafe.Add(a, uint32(U<<2)+uint32(_consts[77])))
	aL = U
	aM = dd
	goto l
a2:
	m.StepsLeft = b - 1
	Fn4039(m, ai, aH, aN, r)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dg = m.G1
	if dg == bs {
		bt = aN
		bu = br
		bv = r
		bw = bs
		goto j
	}
	goto a3
a4:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	dt = base.B2i32(V != 2)
	if V != 2 {
		l = V
		w = dt
		goto g
	}
	by = 2
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	bA = base.B2i32(bz&31 == 6)
	if bz&31 == 6 {
		ab = k
		x = by
		N = bA
		goto b
	}
	bd = c
	aE = k
	be = by
	bf = bA
	bg = n
	goto h
I:
	aO = 0
	dv = m.G1
	if dv == 2 {
		goto a7
	}
	am = k
	an = 5
	aP = 16860609
	ao = 3377
	aQ = aO
	bB = aO
a8:
	dG = m.G1
	if dG != 0 {
		goto a9
	}
	W = 2
ba:
	dH = m.G1
	if dH == 2 {
		goto bb
	}
	aR = aO
bc:
	dO = m.G1
	bC = 0
	if base.B2i32(dO == bC)|base.B2i32(aR == bC) != 0 {
		goto bd
	}
	s = aQ
be:
	dR = m.G1
	if dR == 0 {
		goto bf
	}
	aV = an
	bF = W
bg:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(aR == 1) != 0 {
		goto bh
	}
bi:
	dX = m.G1
	if dX == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bM = 1
	d7 = m.G1
	if d7 == bM {
		e = c
		f = k
		g = al
		h = S
		i = n
		j = bM
		goto a
	}
	Y = bL
	goto J
n:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bK
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(I))) = am
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = bH
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = bJ
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = bI
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 24
	bL = 0
	goto m
a7:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 24
	dz = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(H)))
	dB = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(H)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(H)+20))
	am = dA
	an = dB
	aP = dC
	ao = dD
	aQ = dE
	bB = dF
	goto a8
a9:
	W = bB
	goto ba
bb:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 4
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	aR = dN
	goto bc
bd:
	aS = 0
	m.StepsLeft = b - 1
	dP = Fn8761(m, am, ao, aS, aS)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		bH = an
		bI = W
		bJ = aQ
		bK = aS
		goto n
	}
	s = dP
	goto be
bf:
	switch s - 2 {
	case 0, 8:
		bE = W
		goto bk
	default:
	}
	if s == 0 {
		goto o
	}
	if s&3 != 0 {
		goto o
	}
	dS = *(*int32)(unsafe.Add(a, uint32(s)))
	aT = W
	aU = dS & 31
p:
	if aU != an {
		goto bl
	}
	bE = s
bk:
	bL = bE
	goto m
bl:
	m.StepsLeft = b - 1
	dU = Fn7946(m, ao)
	a = m.M
	b = m.StepsLeft
	aV = dU
	bF = aT
	goto bg
o:
	bD = 1
	X = base.I32_rotl(s, int32(31))
	if base.B2i32(uint32(X) <= 5)&(int32(base.Ui32(int32(43))>>(uint(X)%32))&bD) == 0 {
		aT = X
		aU = s&bD | 20
		goto p
	}
	dT = *(*int32)(unsafe.Add(a, uint32(X<<2)+uint32(_consts[77])))
	aT = X
	aU = dT
	goto p
bh:
	m.StepsLeft = b - 1
	Fn4039(m, am, aP, aV, s)
	a = m.M
	b = m.StepsLeft
	bG = 1
	dW = m.G1
	if dW == bG {
		bH = aV
		bI = bF
		bJ = s
		bK = bG
		goto n
	}
	goto bi
bj:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bN = base.B2i32(Y == 2)
	if Y == 2 {
		bd = c
		aE = k
		be = Y
		bf = bN
		bg = n
		goto h
	}
	bO = bN
	goto L
M:
	ea = base.B2i32(l == 0)
	if l == 0 {
		ab = ea
		x = l
		N = w
		goto b
	}
	bP = l & 3
	if bP != 0 {
		ab = bP
		x = l
		N = w
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	eb = base.B2i32(bQ&31 != 6)
	if bQ&31 != 6 {
		ab = eb
		x = l
		N = w
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c+12)))
	ap = ec
	goto N
O:
	ee = m.G1
	if ee == 2 {
		goto bm
	}
	ar = l
	aW = c
	aX = ap
	aY = 1
bn:
	en = m.G1
	eo = m.G1
	if eo == 2 {
		goto bo
	}
	bR = 0
bp:
	if base.B2i32(en == 0)|base.B2i32(bR == 0) != 0 {
		goto bq
	}
	bU = ar
br:
	ex = m.G1
	if ex == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	eH = m.G1
	if eH == 1 {
		e = c
		f = ap
		g = l
		h = w
		i = n
		j = 2
		goto a
	}
	at = bV
	goto P
bm:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 16
	ei = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(aq)))
	ek = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	el = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	em = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	ar = ej
	aW = ek
	aX = el
	aY = em
	goto bn
bt:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = bT
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + 4
	eD = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = aW
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = aY
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 16
	bV = 0
	goto q
bo:
	ep = m.G2
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = er - 4
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	bR = eu
	goto bp
bq:
	bS = 1
	bT = 0
	m.StepsLeft = b - 1
	ev = Fn6955(m, ar, aW, aX, aY, bS, bT)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == bS {
		goto bt
	}
	bU = ev
	goto br
bs:
	bV = bU
	goto q
Q:
	eJ = base.B2i32(at < 0)
	if at < 0 {
		o = c
		ax = eJ
		ay = l
		P = w
		t = n
		goto c
	}
	eK = m.G0
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(eK-16)+12)) = J
	eL = *(*int32)(unsafe.Add(a, uint32(J+8)))
	y = eL
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = *(*int32)(unsafe.Add(a, uint32(y)))
	if eM != 0 {
		goto bv
	}
bw:
	eO = *(*int32)(unsafe.Add(a, uint32(y+16)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	if eP&2147418113 == 1717960705 {
		goto bx
	}
	bW = y + 28
	eQ = *(*int32)(unsafe.Add(a, uint32(J)))
	eR = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if uint32(bW) < uint32(eQ+eR<<2) {
		y = bW
		goto bu
	}
d:
	b0 = J + 68
by:
	b1 = 2
	a1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if a1 == 0 {
		z = b1
		goto r
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if e0&126976 != 8192 {
		z = b1
		goto r
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(a1+12)))
	z = e1
r:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	if e2&32 != 0 {
		goto bz
	}
	b2 = z + 36
	e5 = *(*int32)(unsafe.Add(a, uint32(z+28)))
	b3 = b2
	a2 = b2 + e5<<2
bA:
	e6 = *(*int32)(unsafe.Add(a, uint32(a2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	L = b4
	au = e6 - b4
	Z = a2
	goto R
s:
	b0 = K - 8
	goto by
e:
	eW = *(*int32)(unsafe.Add(a, uint32(J - -64)))
	if eW == K {
		goto d
	}
	eX = *(*int32)(unsafe.Add(a, uint32(K)))
	bZ = 5
	if eX&bZ != bZ {
		goto s
	}
	eY = *(*int32)(unsafe.Add(a, uint32(K+4)))
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+1)))
	if eZ&1 == 0 {
		goto s
	}
	goto d
bx:
	eV = *(*int32)(unsafe.Add(a, uint32(y+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(eV+4)))
	if bY == 0 {
		goto d
	}
	K = bY
	goto e
bB:
	aZ = *(*int32)(unsafe.Add(a, uint32(y+16)))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	if eS&2 != 0 {
		K = aZ
		goto e
	}
	bX = aZ
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = *(*int32)(unsafe.Add(a, uint32(bX-4)))
	a0 = eT & -4
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if eU&2 == 0 {
		bX = a0
		goto bC
	}
	K = a0
	goto e
bv:
	eN = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if eN != 0 {
		goto bB
	}
	goto bw
bz:
	e3 = *(*int32)(unsafe.Add(a, uint32(z+44)))
	e4 = *(*int32)(unsafe.Add(a, uint32(z+48)))
	b3 = e3
	a2 = e4
	goto bA
S:
	m.StepsLeft = b - 1
	e8 = Fn7621(m, c, L, au)
	a = m.M
	b = m.StepsLeft
	e9 = m.G1
	if e9 == 1 {
		e = c
		f = L
		g = au
		h = Z
		i = n
		j = 3
		goto a
	}
	aa = e8
	goto T
U:
	m.StepsLeft = b - 1
	Fn7607(m, aa, c)
	a = m.M
	b = m.StepsLeft
	fb = m.G1
	if fb == 1 {
		e = c
		f = L
		g = aa
		h = Z
		i = n
		j = 4
		goto a
	}
	goto V
X:
	fe = *(*int32)(unsafe.Add(a, uint32(c+12)))
	av = fe
	goto Y
Z:
	m.StepsLeft = b - 1
	fg = Fn7822(m, c, x, av)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		e = c
		f = av
		g = x
		h = N
		i = n
		j = 5
		goto a
	}
	ac = fg
	goto aa
ab:
	b5 = base.B2i32(ac < 0)
	if ac < 0 {
		o = c
		ax = ac
		ay = x
		P = b5
		t = n
		goto c
	}
	b6 = b5
	goto ac
ad:
	b8 = 12
	fk = *(*int32)(unsafe.Add(a, uint32(q+b8)))
	a3 = fk + O
	a4 = c + b8
	fl = *(*int32)(unsafe.Add(a, uint32(a4)))
	if fl < a3 {
		o = c
		ax = O
		ay = q
		P = a3
		t = a4
		goto c
	}
	A = a3
	ad = a4
	goto ae
af:
	m.StepsLeft = b - 1
	fn = Fn7621(m, c, 0, O)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		e = c
		f = O
		g = q
		h = A
		i = ad
		j = 6
		goto a
	}
	u = fn
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn7607(m, u, c)
	a = m.M
	b = m.StepsLeft
	fq = m.G1
	if fq == 1 {
		e = c
		f = u
		g = q
		h = A
		i = ad
		j = 7
		goto a
	}
	goto ai
aj:
	fs = *(*int32)(unsafe.Add(a, uint32(ad)))
	B = fs - A
	goto ak
al:
	m.StepsLeft = b - 1
	fu = Fn7621(m, c, A, B)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		e = c
		f = u
		g = q
		h = A
		i = B
		j = 8
		goto a
	}
	C = fu
	goto am
an:
	m.StepsLeft = b - 1
	Fn7607(m, C, c)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		e = c
		f = u
		g = q
		h = C
		i = B
		j = 9
		goto a
	}
	goto ao
ap:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = u
	aw = p + 16
	goto aq
ar:
	m.StepsLeft = b - 1
	fA = Fn3064(m, 3, aw)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		e = aw
		f = u
		g = q
		h = C
		i = B
		j = 10
		goto a
	}
	a5 = fA
	goto as
au:
	fE = *(*int32)(unsafe.Add(a, _consts[74]))
	fF = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = fF
	az = fE
	goto av
aw:
	b9 = 0
	m.StepsLeft = b - 1
	fH = Fn7526(m, ae, b9, b9, az)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		e = o
		f = ae
		g = az
		h = P
		i = t
		j = 11
		goto a
	}
	v = fH
	goto ax
ay:
	fK = m.G1
	if fK == 2 {
		goto bD
	}
	a6 = v
	aA = o
bE:
	fR = m.G1
	if fR == 2 {
		goto bF
	}
	a7 = 0
bG:
	fY = m.G1
	cb = 0
	if base.B2i32(fY == cb)|base.B2i32(a7 == cb) != 0 {
		goto bH
	}
	a8 = aA
bI:
	f1 = m.G1
	if base.B2i32(f1 == 0)|base.B2i32(a7 == 1) != 0 {
		goto bJ
	}
t:
	gd = m.G1
	if gd == 1 {
		e = o
		f = ae
		g = v
		h = P
		i = t
		j = 12
		goto a
	}
	goto az
bD:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 8
	fO = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(fO)))
	fP = *(*int32)(unsafe.Add(a, uint32(ca)))
	fQ = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	a6 = fP
	aA = fQ
	goto bE
u:
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = ce
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 4
	f9 = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = a6
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = cd
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 8
	goto t
bF:
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU - 4
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	a7 = fX
	goto bG
bH:
	m.StepsLeft = b - 1
	fZ = Fn3567(m, aA)
	a = m.M
	b = m.StepsLeft
	f0 = m.G1
	if f0 == 1 {
		cd = aA
		ce = 0
		goto u
	}
	a8 = fZ
	goto bI
bJ:
	m.StepsLeft = b - 1
	f2 = Fn3596(m, a6, a8)
	a = m.M
	b = m.StepsLeft
	cc = 1
	f3 = m.G1
	if f3 == cc {
		cd = a8
		ce = cc
		goto u
	}
	goto t
aA:
	gf = *(*int32)(unsafe.Add(a, _consts[74]))
	gg = *(*int32)(unsafe.Add(a, _consts[9]))
	aB = gg
	af = gf
	goto aB
aC:
	cg = 0
	m.StepsLeft = b - 1
	gi = Fn7526(m, aB, cg, cg, af)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		e = o
		f = aB
		g = v
		h = af
		i = t
		j = 13
		goto a
	}
	D = gi
	goto aD
aE:
	gl = m.G1
	if gl == 2 {
		goto bK
	}
	a9 = D
	aC = o
bL:
	gt = m.G1
	if gt == 2 {
		goto bM
	}
	ba = 0
bN:
	gA = m.G1
	ci = 0
	if base.B2i32(gA == ci)|base.B2i32(ba == ci) != 0 {
		goto bO
	}
	bb = aC
bP:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(ba == 1) != 0 {
		goto bQ
	}
v:
	gP = m.G1
	if gP == 1 {
		e = o
		f = D
		g = v
		h = af
		i = t
		j = 14
		goto a
	}
	goto aF
bK:
	gm = m.G2
	gn = m.G2
	gp = *(*int32)(unsafe.Add(a, uint32(gn)))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gp - 8
	gq = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(gq)))
	gr = *(*int32)(unsafe.Add(a, uint32(ch)))
	gs = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	a9 = gr
	aC = gs
	goto bL
w:
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gH))) = cl
	gI = m.G2
	gJ = m.G2
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	*(*int32)(unsafe.Add(a, uint32(gI))) = gK + 4
	gL = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = a9
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = ck
	gM = m.G2
	gN = m.G2
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(gM))) = gO + 8
	goto v
bM:
	gu = m.G2
	gv = m.G2
	gw = *(*int32)(unsafe.Add(a, uint32(gv)))
	*(*int32)(unsafe.Add(a, uint32(gu))) = gw - 4
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	ba = gz
	goto bN
bO:
	m.StepsLeft = b - 1
	gB = Fn3567(m, aC)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		ck = aC
		cl = 0
		goto w
	}
	bb = gB
	goto bP
bQ:
	m.StepsLeft = b - 1
	gE = Fn3596(m, a9, bb)
	a = m.M
	b = m.StepsLeft
	cj = 1
	gF = m.G1
	if gF == cj {
		ck = bb
		cl = cj
		goto w
	}
	goto v
aG:
	gR = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = gR
	goto aH
aI:
	m.StepsLeft = b - 1
	gT = Fn7556(m, ag, o)
	a = m.M
	b = m.StepsLeft
	gU = m.G1
	if gU == 1 {
		e = o
		f = D
		g = v
		h = ag
		i = t
		j = 15
		goto a
	}
	aD = gT
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(p))) = v
	goto aL
aM:
	m.StepsLeft = b - 1
	gX = Fn3064(m, 3, p)
	a = m.M
	b = m.StepsLeft
	gY = m.G1
	if gY == 1 {
		e = aD
		f = D
		g = v
		h = ag
		i = t
		j = 16
		goto a
	}
	cn = gX
	goto aN
aO:
	m.G0 = p + 32
	m.StepsLeft = b
	return bc
aP:
	m.StepsLeft = b - 1
	Fn3995(m, aE, 6)
	a = m.M
	b = m.StepsLeft
	g1 = m.G1
	if g1 == 1 {
		e = bd
		f = aE
		g = be
		h = bf
		i = bg
		j = 17
		goto a
	}
	goto aQ
aR:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7880(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, bP, bQ, bR, bS, bT, h, bU, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, U, f, aV, aW, aw, V, ax, W, aX, X, Y, Z int32
	var aa, b7, b8, b9, ca, cb, cc, cd, g, ce, aY, cf, ay, ah, az, Q int32
	var cg, aZ, ab, a0, R, ai, aA, aj, ch, a1, ci, cj, ck, cl, cm, cn int32
	var co, ak, cp, cq, cr, cs, ct, cu, cv, cw, a2, a3, cx, cy, a4, cz int32
	var cA, cB, cC, cD, cE, a5, cF, cG, cH, cI, cJ, a6, cK, c, a7, cL int32
	var al, cM, a8, cN, cO, a9, D, ba, E, F, G, bb, bc, aB, am, bd int32
	var cP, cQ, cR, be, bf, bg, cS, aC, aD, i, cT, cU, cV, aE, cW, bh int32
	var bi, bj, H, bk, aF, J, cX, cY, bl, bm, cZ, ac, S, c0, bn, c1 int32
	var c2, c3, aG, an, I, c4, c5, c6, K, c7, c8, bo, c9, aH, ao, ap int32
	var da, db, dc, bp, aI, aJ, dd, bq, L, d, N, O, x, y, z, A int32
	var B, C, de, aq, df, dg, dh, di, dj, ad, dk, dl, dm, dn, do, aK int32
	var aL, ar, br, bs, dp, dq, dr, ds, dt, du, dv, bt, dw, dx, aM, bu int32
	var dy, dz, dA, aN, aO, dB, bv, dC, dD, bw, dE, dF, dG, dH, dI, dJ int32
	var dK, ae, dL, dM, dN, bx, dO, e, dP, by, dQ, dR, aP, T, as, dS int32
	var aQ, aR, dT, dU, aS, dV, P, dW, dX, dY, dZ, d0, af, d1, bz, d2 int32
	var d3, d4, d5, d6, d7, d8, d9, at, ea, eb, ec, ed, ee, ef, eg, eh int32
	var bA, ei, ej, ek, el, em, en, eo, bB, ep, eq, er, es, et, bC, eu int32
	var bD, ag, ev, ew, ex, bE, bF, ey, ez, eA, eB, eC, eD, eE, eF, au int32
	var eG, eH, eI, eJ, eK, eL, eM, eN, bG, eO, eP, eQ, eR, eS, eT, eU int32
	var bH, eV, eW, eX, eY, eZ, bI, e0, bJ, aT, e1, e2, e3, e4, e5, e6 int32
	var e7, e8, av, e9, fa, fb, fc, fd, fe, ff, fg, bK, fh, fi, fj, fk int32
	var fl, fm, fn, bL, fo, fp, fq, fr, fs, bM, ft, bN, fu, fv, bO, aU int32
	var fw, fx, fy, fz, j, k, l, n, o, p, q, r, s, t, u, fA int32
	var fB, fC, fD, fE, fF, v, fG, fH, fI int32
	w = 0
	bP = m.G1
	if bP == 2 {
		goto k
	}
	U = l0
	f = l1
	aV = w
	aW = w
	aw = w
	V = w
	ax = w
	W = w
	aX = w
	X = w
	Y = w
	Z = w
	aa = w
l:
	b7 = m.G1
	if b7 == 2 {
		goto m
	}
	g = w
n:
	ce = m.G1
	if ce == 0 {
		goto o
	}
	ah = aV
	az = aW
	Q = aX
p:
	cg = m.G1
	if cg == 0 {
		goto q
	}
	R = ah
	ai = az
	aA = aw
	aj = ax
r:
	ch = m.G1
	a1 = 0
	if base.B2i32(ch == a1)|base.B2i32(g == a1) != 0 {
		goto s
	}
	c = ai
t:
	a7 = 1
	cL = m.G1
	if cL != 0 {
		goto u
	}
	al = Q<<(uint(a7)%32) | a7
v:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
x:
	cO = m.G1
	if cO == 0 {
		goto y
	}
	D = V
	ba = W
	E = Y
	F = Z
	G = aa
z:
	bb = R
	bc = al
	aB = aj
	am = ba
	bd = X
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cP = m.G1
	if cP == 0 {
		goto B
	}
	aC = bb
	aD = bc
	i = bd
C:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(g == 2) != 0 {
		goto D
	}
	aE = aC
E:
	cW = m.G1
	if cW == 0 {
		goto F
	}
	bi = aE
	bj = aD
	H = aB
G:
	bk = bi
	aF = bj
	J = am
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cX = m.G1
	if cX == 0 {
		goto I
	}
	ac = bk
	S = aF
J:
	c0 = m.G1
	if ac != 0 {
		goto K
	}
	bn = 1
L:
	if bn != 0 {
		goto M
	}
	bp = ac
	aI = S
	aJ = J
N:
	dd = m.G1
	if dd == 0 {
		goto O
	}
	L = bp
	d = c
	N = aI
	O = D
	x = H
	y = aJ
	z = i
	A = E
	B = F
	C = G
b:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(g == 6) != 0 {
		goto P
	}
	e = L
Q:
	dP = m.G1
	if dP == 0 {
		goto R
	}
	T = N
	as = O
S:
	dS = m.G1
	if dS == 0 {
		goto T
	}
	aR = as
U:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(g == 7) != 0 {
		goto V
	}
W:
	aS = aR
e:
	dV = m.G1
	if dV == 0 {
		goto X
	}
	P = aS
Y:
	dW = m.G1
	if dW == 0 {
		goto Z
	}
aa:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(g == 8) != 0 {
		goto ab
	}
c:
	dZ = m.G1
	if dZ == 0 {
		goto ac
	}
	af = T
ad:
	d1 = m.G1
	if af != 0 {
		goto ae
	}
	bz = 1
af:
	if bz != 0 {
		goto ag
	}
	ag = af
ah:
	ev = m.G1
	ew = m.G1
	if ew != 0 {
		goto ai
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bE = ex & 1
aj:
	if bE != 0 {
		goto ak
	}
	bF = 1
al:
	if bF != 0 {
		goto am
	}
	aT = d
an:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(g == 11) != 0 {
		goto ao
	}
	bN = aT
ap:
	fu = m.G1
	if fu == 0 {
		goto aq
	}
	aU = bN
ar:
	fw = m.G1
	if fw == 0 {
		goto as
	}
at:
	fx = m.G1
	if base.B2i32(fx == 0)|base.B2i32(g == 12) != 0 {
		goto au
	}
d:
	fz = m.G1
	if fz == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 52
	bT = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+24))
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+36))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	U = bU
	f = b6
	aV = bV
	aW = bX
	aw = bW
	V = bY
	ax = bZ
	W = b0
	aX = b1
	X = b2
	Y = b3
	Z = b4
	aa = b5
	goto l
a:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = u
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(v))) = U
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+48)) = t
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 52
	m.StepsLeft = b
	return 0
m:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	g = cd
	goto n
o:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if aY&8192 != 0 {
		goto aw
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ay = cf
ax:
	ah = base.B2i32(ay < 11)
	az = f
	Q = ay
	goto p
aw:
	ay = int32(uint32(aY)>>15) & 127
	goto ax
q:
	if ah != 0 {
		L = ah
		d = az
		N = aw
		O = V
		x = ax
		y = W
		z = X
		A = Y
		B = Z
		C = aa
		goto b
	}
	aZ = Q * 5
	ab = 64
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = ab << 1
	if ab < aZ {
		ab = a0
		goto ay
	}
	R = ab
	ai = ab | 1
	aA = a0
	aj = aZ
	goto r
s:
	ci = m.G1
	if ci == 2 {
		goto az
	}
	ak = ai
aA:
	cp = m.G1
	cq = m.G1
	if cq == 2 {
		goto aB
	}
	a2 = 0
aC:
	if base.B2i32(cp == 0)|base.B2i32(a2 == 0) != 0 {
		goto aD
	}
	a4 = ak
aE:
	cz = m.G1
	if cz == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cK = m.G1
	if cK == 1 {
		j = R
		k = ai
		l = aA
		n = V
		o = aj
		p = W
		q = X
		r = Y
		s = Z
		t = aa
		u = 0
		goto a
	}
	c = a6
	goto t
az:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	ak = co
	goto aA
aG:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = a3
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	a5 = 4
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + a5
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = ak
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + a5
	a6 = 0
	goto f
aB:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	a2 = cw
	goto aC
aD:
	a3 = 0
	m.StepsLeft = b - 1
	cx = Fn3062(m, a3, ak)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto aG
	}
	a4 = cx
	goto aE
aF:
	a6 = a4
	goto f
u:
	al = aA
	goto v
w:
	m.StepsLeft = b - 1
	Fn3074(m, c, R, al)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	cN = m.G1
	if cN == a8 {
		j = R
		k = c
		l = al
		n = V
		o = aj
		p = W
		q = X
		r = Y
		s = Z
		t = aa
		u = a8
		goto a
	}
	goto x
y:
	a9 = 12
	D = f + a9
	ba = 0
	E = R - 2
	F = c + a9
	G = f + 20
	goto z
B:
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if cQ&32 != 0 {
		goto aH
	}
	cR = *(*int32)(unsafe.Add(a, uint32(G)))
	be = cR
aI:
	bf = am << 2
	bg = be + bf
	cS = *(*int32)(unsafe.Add(a, uint32(bg)))
	aC = bg
	aD = bf
	i = cS
	goto C
aH:
	be = D
	goto aI
D:
	m.StepsLeft = b - 1
	cU = Fn7931(m, i)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		j = aC
		k = c
		l = aD
		n = D
		o = aB
		p = am
		q = i
		r = E
		s = F
		t = G
		u = 2
		goto a
	}
	aE = cU
	goto E
F:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = bh
	bj = int32(uint32(aE) >> 3)
	H = bh & 8192
	goto G
I:
	if H != 0 {
		goto aJ
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c+20)))
	bl = cY
aK:
	bm = aF & E
	cZ = *(*int32)(unsafe.Add(a, uint32(bl+bm<<2)))
	ac = cZ & -3
	S = bm
	goto J
aJ:
	bl = F
	goto aK
K:
	bn = c0
	goto L
M:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(g == 3) != 0 {
		goto aL
	}
aM:
	c3 = m.G1
	if c3 == 0 {
		goto aN
	}
	an = ac
	I = S
aO:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(g == 4) != 0 {
		goto aP
	}
aQ:
	c6 = m.G1
	if c6 == 0 {
		goto aR
	}
	ao = an
	ap = J
aS:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(g == 5) != 0 {
		goto aT
	}
aU:
	dc = m.G1
	if dc == 0 {
		L = ao
		d = c
		N = I
		O = D
		x = H
		y = ap
		z = i
		A = E
		B = F
		C = G
		goto b
	}
	bp = ao
	aI = I
	aJ = ap
	goto N
aL:
	m.StepsLeft = b - 1
	Fn3074(m, c, S, i)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == 1 {
		j = ac
		k = c
		l = S
		n = D
		o = H
		p = J
		q = i
		r = E
		s = F
		t = G
		u = 3
		goto a
	}
	goto aM
aN:
	aG = 1
	an = S | aG
	I = J<<(uint(aG)%32) | aG
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn3074(m, c, an, I)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		j = an
		k = c
		l = I
		n = D
		o = H
		p = J
		q = i
		r = E
		s = F
		t = G
		u = 4
		goto a
	}
	goto aQ
aR:
	K = J + 1
	c7 = base.B2i32(K != Q)
	if K != Q {
		bb = c7
		bc = I
		aB = H
		am = K
		bd = i
		goto A
	}
	c8 = base.B2i32(c == 0)
	if c == 0 {
		L = c8
		d = c
		N = I
		O = D
		x = H
		y = K
		z = i
		A = E
		B = F
		C = G
		goto b
	}
	bo = c & 3
	if bo != 0 {
		L = bo
		d = c
		N = I
		O = D
		x = H
		y = K
		z = i
		A = E
		B = F
		C = G
		goto b
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aH = c9 & 8
	if aH != 0 {
		L = aH
		d = c
		N = I
		O = D
		x = H
		y = K
		z = i
		A = E
		B = F
		C = G
		goto b
	}
	ao = aH
	ap = K
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn8430(m, c)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		j = ao
		k = c
		l = I
		n = D
		o = H
		p = ap
		q = i
		r = E
		s = F
		t = G
		u = 5
		goto a
	}
	goto aU
O:
	bq = aI * 5
	bk = bq
	aF = bq + 2
	J = aJ
	goto H
P:
	aq = 0
	df = m.G1
	if df == 2 {
		goto aV
	}
	aK = aq
	aL = 12
	ar = 18082836
	br = aq
	bs = aq
aW:
	dp = m.G1
	if dp == 2 {
		goto aX
	}
	bt = aq
aY:
	dw = m.G1
	if dw == 0 {
		goto aZ
	}
	aN = br
	aO = bs
a0:
	dB = m.G1
	bv = 0
	if base.B2i32(dB == bv)|base.B2i32(bt == bv) != 0 {
		goto a1
	}
	bw = ar
a2:
	dE = m.G1
	if dE == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dO = m.G1
	if dO == 1 {
		j = L
		k = d
		l = N
		n = O
		o = x
		p = y
		q = z
		r = A
		s = B
		t = C
		u = 6
		goto a
	}
	e = bx
	goto Q
aV:
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di - 20
	dj = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dj)))
	dk = *(*int32)(unsafe.Add(a, uint32(ad)))
	dl = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	do = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	aK = dk
	aL = dl
	ar = dm
	br = do
	bs = dn
	goto aW
a4:
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = 0
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 4
	dK = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aK
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ar
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = aN
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 20
	bx = 0
	goto g
aX:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bt = dv
	goto aY
aZ:
	dx = m.G0
	aM = dx - 16
	m.G0 = aM
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = bu
	dy = *(*int32)(unsafe.Add(a, uint32(bu+28)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+12)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz+328)))
	aN = dA
	aO = aM
	goto a0
a1:
	m.StepsLeft = b - 1
	dC = Fn4473(m, aN, aK, aL, ar)
	a = m.M
	b = m.StepsLeft
	dD = m.G1
	if dD == 1 {
		goto a4
	}
	bw = dC
	goto a2
a3:
	m.G0 = aO + 16
	bx = bw
	goto g
R:
	by = e + 20
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if dQ&1 == 0 {
		goto a5
	}
	aP = by
a6:
	*(*int32)(unsafe.Add(a, uint32(aP))) = f
	T = aP
	as = base.B2i32(f == 0)
	goto S
a5:
	dR = *(*int32)(unsafe.Add(a, uint32(by)))
	aP = dR
	goto a6
T:
	if as != 0 {
		aS = as
		goto e
	}
	aQ = f & 3
	if aQ != 0 {
		aS = aQ
		goto e
	}
	aR = aQ
	goto U
V:
	m.StepsLeft = b - 1
	Fn4466(m, e, f)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		j = e
		k = d
		l = T
		n = aR
		o = x
		p = y
		q = z
		r = A
		s = B
		t = C
		u = 7
		goto a
	}
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(T+4))) = d
	P = base.B2i32(d == 0)
	goto Y
Z:
	if P != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn4466(m, e, d)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		j = e
		k = d
		l = T
		n = P
		o = x
		p = y
		q = z
		r = A
		s = B
		t = C
		u = 8
		goto a
	}
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(T+8))) = 2
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	af = d0 & 1
	goto ad
ae:
	bz = d1
	goto af
ag:
	d2 = m.G1
	if base.B2i32(d2 == 0)|base.B2i32(g == 9) != 0 {
		goto a7
	}
	bD = af
a8:
	ag = bD
	goto ah
a7:
	d3 = m.G1
	if d3 == 2 {
		goto a9
	}
	at = f
ba:
	ea = m.G1
	eb = m.G1
	if eb == 2 {
		goto bb
	}
	bA = 0
bc:
	if base.B2i32(ea == 0)|base.B2i32(bA == 0) != 0 {
		goto bd
	}
be:
	ej = m.G1
	if ej == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eu = m.G1
	if eu == 1 {
		j = e
		k = d
		l = af
		n = P
		o = x
		p = y
		q = z
		r = A
		s = B
		t = C
		u = 9
		goto a
	}
	bD = bC
	goto a8
a9:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 4
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	at = d9
	goto ba
bg:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = 0
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	bB = 4
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + bB
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = at
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + bB
	bC = 0
	goto h
bb:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bA = eh
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn6629(m, at)
	a = m.M
	b = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		goto bg
	}
	goto be
bf:
	bC = at
	goto h
ai:
	bE = ag
	goto aj
ak:
	bF = ev
	goto al
am:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(g == 10) != 0 {
		goto bh
	}
	bJ = d
bi:
	aT = bJ
	goto an
bh:
	ez = m.G1
	if ez == 2 {
		goto bj
	}
	au = d
bk:
	eG = m.G1
	eH = m.G1
	if eH == 2 {
		goto bl
	}
	bG = 0
bm:
	if base.B2i32(eG == 0)|base.B2i32(bG == 0) != 0 {
		goto bn
	}
bo:
	eP = m.G1
	if eP == 0 {
		goto bp
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e0 = m.G1
	if e0 == 1 {
		j = e
		k = d
		l = ag
		n = P
		o = x
		p = y
		q = z
		r = A
		s = B
		t = C
		u = 10
		goto a
	}
	bJ = bI
	goto bi
bj:
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC - 4
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	au = eF
	goto bk
bq:
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = 0
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bH = 4
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU + bH
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = au
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + bH
	bI = 0
	goto i
bl:
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK - 4
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	bG = eN
	goto bm
bn:
	m.StepsLeft = b - 1
	Fn6629(m, au)
	a = m.M
	b = m.StepsLeft
	eO = m.G1
	if eO == 1 {
		goto bq
	}
	goto bo
bp:
	bI = au
	goto i
ao:
	e2 = m.G1
	if e2 == 2 {
		goto br
	}
	av = e
bs:
	e9 = m.G1
	fa = m.G1
	if fa == 2 {
		goto bt
	}
	bK = 0
bu:
	if base.B2i32(e9 == 0)|base.B2i32(bK == 0) != 0 {
		goto bv
	}
bw:
	fi = m.G1
	if fi == 0 {
		goto bx
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ft = m.G1
	if ft == 1 {
		j = e
		k = aT
		l = ag
		n = P
		o = x
		p = y
		q = z
		r = A
		s = B
		t = C
		u = 11
		goto a
	}
	bN = bM
	goto ap
br:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	av = e8
	goto bs
by:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = 0
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + bL
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = av
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + bL
	bM = 0
	goto j
bt:
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd - 4
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	bK = fg
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn6629(m, av)
	a = m.M
	b = m.StepsLeft
	fh = m.G1
	if fh == 1 {
		goto by
	}
	goto bw
bx:
	bM = av
	goto j
aq:
	fv = *(*int32)(unsafe.Add(a, uint32(U)))
	if fv&65536 != 0 {
		goto bz
	}
	bO = 96
bA:
	*(*int32)(unsafe.Add(a, uint32(bO+U))) = e
	aU = base.B2i32(e == 0)
	goto ar
bz:
	bO = 104
	goto bA
as:
	if aU != 0 {
		goto d
	}
	if e&3 != 0 {
		goto d
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn4466(m, U, e)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		j = e
		k = aU
		l = ag
		n = P
		o = x
		p = y
		q = z
		r = A
		s = B
		t = C
		u = 12
		goto a
	}
	goto d
av:
	m.StepsLeft = b
	return f
}
func Fn8228(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, cF, cG, cH, cI, cJ, G, cK, cL, cM, cN, as, a6, at, a7, cO int32
	var cP, cQ, cR, cS, cT, cU, d, cV, cW, a8, a9, c, U, j, ba, cX int32
	var cY, bb, bc, cZ, c0, c1, c2, c3, au, c4, bd, c5, c6, c7, c8, c9 int32
	var da, db, be, dc, bf, dd, V, de, bg, bh, df, dg, o, dh, bi, bj int32
	var bk, di, bl, dj, dk, dl, dm, dn, do, dp, av, dq, dr, ds, aw, dt int32
	var H, du, I, dv, bm, bn, ax, dw, bo, dx, dy, dz, dA, dB, ay, dC int32
	var bp, dD, dE, dF, dG, dH, dI, dJ, bq, dK, br, dL, W, dM, bs, bt int32
	var dN, dO, p, dP, bu, bv, bw, dQ, bx, dR, dS, dT, dU, dV, dW, dX int32
	var az, dY, dZ, d0, aA, by, d1, aB, d2, aC, d3, X, d4, bz, d5, d6 int32
	var bA, s, d7, Y, d8, bB, bC, bD, Z, d9, ea, eb, aD, ec, t, aa int32
	var ed, ab, ee, bE, ef, eg, ac, eh, ei, ej, bF, aE, aF, ek, bG, bH int32
	var aG, el, bI, em, en, eo, ep, eq, aH, er, bJ, es, et, eu, ev, ew int32
	var ex, ey, bK, ez, bL, eA, ad, eB, bM, bN, eC, eD, q, eE, bO, bP int32
	var bQ, eF, bR, eG, eH, eI, eJ, eK, eL, eM, aI, eN, eO, eP, aJ, eQ int32
	var J, eR, ae, eS, bS, bT, aK, bU, bV, aL, K, eT, aM, eU, eV, eW int32
	var eX, eY, aN, eZ, e0, e1, L, bW, bX, e2, e3, e4, e5, e6, e7, e8 int32
	var bY, e9, bZ, fa, af, ag, fb, b0, aO, fc, fd, z, fe, aP, b1, ff int32
	var b2, b3, fg, fh, fi, fj, fk, fl, aQ, fm, fn, fo, b4, fp, aR, fq int32
	var n, b5, fr, ah, fs, b6, b7, b8, ai, ft, fu, fv, aS, fw, F, aj int32
	var fx, ak, fy, b9, fz, fA, ca, A, al, fB, N, fC, cb, cc, aT, fD int32
	var cd, fE, fF, fG, fH, fI, aU, fJ, ce, fK, fL, fM, fN, fO, fP, fQ int32
	var cf, fR, cg, fS, am, fT, ch, ci, fU, fV, r, fW, cj, ck, cl, fX int32
	var cm, fY, fZ, f0, f1, f2, f3, f4, aV, f5, f6, f7, aW, f8, aX, f9 int32
	var aY, ga, an, gb, cn, gc, gd, co, k, ge, ao, gf, cp, cq, cr, aZ int32
	var gg, gh, gi, a0, gj, u, O, gk, gl, cs, gm, gn, a1, gp, gq, gr int32
	var ct, a2, gs, cu, a3, gt, e, f, g, h, gu, gv, gw, gx, gy, gz int32
	var P, gA, gB, gC int32
	var gD, cv, cw, ap, gE, gF, B, cx, cy, v, aq, Q, gG, gH, C, cz int64
	var cA, w, a4, l, gI, gJ, D, cB, cC, x, ar, R, gK, gL, E, cD int64
	var cE, y, a5, S, i int64
	T = 0
	cF = m.G1
	if cF == 2 {
		goto n
	}
	as = l0
	a6 = T
	at = T
	a7 = T
	cv = 0
o:
	cO = m.G1
	if cO == 2 {
		goto p
	}
	d = T
q:
	cV = m.G1
	if cV == 0 {
		goto r
	}
	c = as
	U = a6
	j = a7
	ap = cv
s:
	ba = 0
	cX = m.G1
	if cX|U == ba {
		a3 = ba
		goto j
	}
	cY = m.G1
	bb = 0
	if base.B2i32(cY == bb)|base.B2i32(d == bb) != 0 {
		goto t
	}
	H = U
u:
	du = m.G1
	if du != 0 {
		goto v
	}
	I = base.B2i32(H&1 == 0)
w:
	dv = m.G1
	if dv == 0 {
		goto x
	}
	ax = H
	Q = ap
y:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
	aB = ax
A:
	d2 = m.G1
	if d2 == 0 {
		s = aB
		l = Q
		goto k
	}
	aC = aB
	a4 = Q
B:
	d3 = m.G1
	if d3 == 0 {
		goto C
	}
	X = aC
D:
	d4 = m.G1
	if base.B2i32(d4 == 0)|base.B2i32(d == 2) != 0 {
		goto E
	}
	bA = X
F:
	s = bA
	l = a4
k:
	d7 = m.G1
	if d7 != 0 {
		goto G
	}
	Y = base.B2i32(c == 0)
H:
	d8 = m.G1
	if d8 == 0 {
		goto I
	}
	Z = Y
J:
	d9 = m.G1
	if base.B2i32(d9 == 0)|base.B2i32(d == 3) != 0 {
		goto K
	}
	aD = s
L:
	ec = m.G1
	if ec == 0 {
		aE = Z
		aF = aD >> 1
		goto M
	}
	t = aD
	aa = Z
b:
	ed = m.G1
	if ed == 0 {
		goto N
	}
	ab = aa
O:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(d == 4) != 0 {
		goto P
	}
	ac = ab
Q:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(d == 5) != 0 {
		goto R
	}
	bF = t
S:
	aE = ac
	aF = bF
M:
	ek = m.G1
	if ek == 0 {
		goto T
	}
	aG = aF
U:
	el = m.G1
	if base.B2i32(el == 0)|base.B2i32(d == 6) != 0 {
		goto V
	}
	J = aG
W:
	eR = m.G1
	if eR != 0 {
		goto X
	}
	ae = base.B2i32(J&1 == 0)
Y:
	eS = m.G1
	if eS == 0 {
		goto Z
	}
	aL = J
	K = ae
aa:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 7) != 0 {
		goto ab
	}
	aR = aL
ac:
	fq = m.G1
	if fq == 0 {
		A = aR
		al = K
		goto c
	}
	n = aR
	b5 = K
ad:
	fr = m.G1
	if fr != 0 {
		goto ae
	}
	ah = base.B2i32(n == 0)
af:
	fs = m.G1
	if fs == 0 {
		goto ag
	}
	ai = ah
ah:
	ft = m.G1
	if base.B2i32(ft == 0)|base.B2i32(d == 8) != 0 {
		goto ai
	}
	aS = n
aj:
	fw = m.G1
	if fw == 0 {
		A = aS
		al = ai
		goto c
	}
	F = aS
	aj = ai
d:
	fx = m.G1
	if fx == 0 {
		goto ak
	}
	ak = aj
al:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(d == 9) != 0 {
		goto am
	}
	ca = F
an:
	A = ca
	al = ak
c:
	fB = m.G1
	if fB != 0 {
		goto ao
	}
	N = base.B2i32(A&1 == 0)
ap:
	fC = m.G1
	if fC == 0 {
		goto aq
	}
	aT = A
	R = l
ar:
	fD = m.G1
	if base.B2i32(fD == 0)|base.B2i32(d == 10) != 0 {
		goto as
	}
	aX = aT
at:
	f9 = m.G1
	if f9 == 0 {
		k = aX
		S = R
		goto l
	}
	aY = aX
	a5 = R
au:
	ga = m.G1
	if ga == 0 {
		goto av
	}
	an = aY
aw:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(d == 11) != 0 {
		goto ax
	}
	co = an
ay:
	k = co
	S = a5
l:
	ge = m.G1
	if ge != 0 {
		goto az
	}
	ao = base.B2i32(k == 0)
aA:
	gf = m.G1
	if gf == 0 {
		goto aB
	}
	aZ = ao
aC:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(d == 12) != 0 {
		goto aD
	}
	a0 = c
aE:
	gj = m.G1
	if gj == 0 {
		a2 = a0 >> 1
		goto aF
	}
	u = a0
	O = aZ
e:
	gk = m.G1
	if gk == 0 {
		goto aG
	}
aH:
	gl = m.G1
	if base.B2i32(gl == 0)|base.B2i32(d == 13) != 0 {
		goto aI
	}
	a1 = O
aJ:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(d == 14) != 0 {
		goto aK
	}
	ct = u
aL:
	a2 = ct
aF:
	gs = m.G1
	if gs != 0 {
		goto aM
	}
	cu = base.B2i32(a2 <= 0)
aN:
	a3 = cu
j:
	gt = m.G1
	if gt == 0 {
		goto aO
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 24
	cJ = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(G)))
	cL = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(G)+12))
	gD = *(*int64)(unsafe.Add(a, uint32(G)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	as = cK
	a6 = cN
	at = cL
	a7 = cM
	cv = gD
	goto o
a:
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gv))) = h
	gw = m.G2
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gw))) = gy + 4
	gz = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(gz)))
	*(*int32)(unsafe.Add(a, uint32(P))) = e
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = j
	*(*int64)(unsafe.Add(a, uint32(P)+16)) = i
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 24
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
	d = cU
	goto q
r:
	cW = m.G0
	a8 = cW - 80
	m.G0 = a8
	cw = *(*int64)(unsafe.Add(a, uint32(as)))
	a9 = base.I32_wrap_i64(cw)
	c = a9
	U = base.B2i32(a9&1 == 0)
	j = a8
	ap = cw
	goto s
t:
	bc = 0
	cZ = m.G1
	if cZ == 2 {
		goto aP
	}
	B = int64(-9223372036854775807 - 1)
	bd = bc
	cx = 0
aQ:
	c5 = m.G1
	if c5 == 2 {
		goto aR
	}
	be = bc
aS:
	dc = m.G1
	if dc == 0 {
		goto aT
	}
	V = bd
	v = cx
aU:
	de = m.G1
	bg = 0
	if base.B2i32(de == bg)|base.B2i32(be == bg) != 0 {
		goto aV
	}
	o = V
aW:
	dh = m.G1
	if dh == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dt = m.G1
	if dt == 1 {
		e = c
		f = U
		g = at
		i = ap
		h = 0
		goto a
	}
	H = aw
	goto u
aP:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 20
	c3 = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(c3)))
	gE = *(*int64)(unsafe.Add(a, uint32(au)))
	gF = *(*int64)(unsafe.Add(a, uint32(au)+12))
	c4 = *(*int32)(unsafe.Add(a, uint32(au)+8))
	B = gE
	bd = c4
	cx = gF
	goto aQ
aY:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int64)(unsafe.Add(a, uint32(av))) = B
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(av)+12)) = v
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 20
	aw = 0
	goto f
aR:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 4
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	be = db
	goto aS
aT:
	if !(uint64(B+1073741824) <= 2147483647) {
		cy = B >> 63
		dd = *(*int32)(unsafe.Add(a, _consts[31]))
		V = dd
		v = cy ^ B - cy
		goto aU
	}
	bf = 1
	aw = base.I32_wrap_i64(B)<<(uint(bf)%32) | bf
	goto f
aV:
	bh = 1
	m.StepsLeft = b - 1
	df = Fn3251(m, V, 2, bh)
	a = m.M
	b = m.StepsLeft
	dg = m.G1
	if dg == bh {
		goto aY
	}
	o = df
	goto aW
aX:
	bi = *(*int32)(unsafe.Add(a, uint32(o)))
	if bi&16384 != 0 {
		goto aZ
	}
	di = *(*int32)(unsafe.Add(a, uint32(o+16)))
	*(*int64)(unsafe.Add(a, uint32(di))) = v
	if 4294967296 <= uint64(v) {
		goto a0
	}
	bl = base.B2i32(base.I32_wrap_i64(v) != 0)
a1:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = bl
a2:
	if B < 0 {
		goto a3
	}
a4:
	aw = o
	goto f
aZ:
	*(*int64)(unsafe.Add(a, uint32(o+12))) = v
	if base.I32_wrap_i64(v) != 0 {
		goto a5
	}
	bj = 0
a6:
	if 4294967296 <= uint64(v) {
		goto a7
	}
	bk = bj
a8:
	*(*int32)(unsafe.Add(a, uint32(o))) = bi&-16744449 | bk
	goto a2
a5:
	bj = 32768
	goto a6
a7:
	bk = 65536
	goto a8
a0:
	bl = 2
	goto a1
a3:
	dj = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = dj & -8193
	goto a4
v:
	I = at
	goto w
x:
	if I != 0 {
		aC = H
		a4 = ap
		goto B
	}
	aq = base.I64_extend_i32_s(H>>1) * 1000000000
	bm = base.B2i32(2147483647 < uint64(aq+1073741824))
	if bm != 0 {
		ax = bm
		Q = aq
		goto y
	}
	bn = 1
	s = base.I32_wrap_i64(aq)<<(uint(bn)%32) | bn
	l = aq
	goto k
z:
	bo = 0
	dx = m.G1
	if dx == 2 {
		goto a9
	}
	C = Q
	bp = bo
	cz = 0
ba:
	dD = m.G1
	if dD == 2 {
		goto bb
	}
	bq = bo
bc:
	dK = m.G1
	if dK == 0 {
		goto bd
	}
	W = bp
	w = cz
be:
	dM = m.G1
	bs = 0
	if base.B2i32(dM == bs)|base.B2i32(bq == bs) != 0 {
		goto bf
	}
	p = W
bg:
	dP = m.G1
	if dP == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	by = 1
	d1 = m.G1
	if d1 == by {
		e = c
		f = ax
		g = I
		i = Q
		h = by
		goto a
	}
	aB = aA
	goto A
a9:
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA - 20
	dB = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(dB)))
	gG = *(*int64)(unsafe.Add(a, uint32(ay)))
	gH = *(*int64)(unsafe.Add(a, uint32(ay)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	C = gG
	bp = dC
	cz = gH
	goto ba
bi:
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = 0
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 4
	dX = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int64)(unsafe.Add(a, uint32(az))) = C
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(az)+12)) = w
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 20
	aA = 0
	goto g
bb:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 4
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	bq = dJ
	goto bc
bd:
	if !(uint64(C+1073741824) <= 2147483647) {
		cA = C >> 63
		dL = *(*int32)(unsafe.Add(a, _consts[31]))
		W = dL
		w = cA ^ C - cA
		goto be
	}
	br = 1
	aA = base.I32_wrap_i64(C)<<(uint(br)%32) | br
	goto g
bf:
	bt = 1
	m.StepsLeft = b - 1
	dN = Fn3251(m, W, 2, bt)
	a = m.M
	b = m.StepsLeft
	dO = m.G1
	if dO == bt {
		goto bi
	}
	p = dN
	goto bg
bh:
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if bu&16384 != 0 {
		goto bj
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(p+16)))
	*(*int64)(unsafe.Add(a, uint32(dQ))) = w
	if 4294967296 <= uint64(w) {
		goto bk
	}
	bx = base.B2i32(base.I32_wrap_i64(w) != 0)
bl:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = bx
bm:
	if C < 0 {
		goto bn
	}
bo:
	aA = p
	goto g
bj:
	*(*int64)(unsafe.Add(a, uint32(p+12))) = w
	if base.I32_wrap_i64(w) != 0 {
		goto bp
	}
	bv = 0
bq:
	if 4294967296 <= uint64(w) {
		goto br
	}
	bw = bv
bs:
	*(*int32)(unsafe.Add(a, uint32(p))) = bu&-16744449 | bw
	goto bm
bp:
	bv = 32768
	goto bq
br:
	bw = 65536
	goto bs
bk:
	bx = 2
	goto bl
bn:
	dR = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = dR & -8193
	goto bo
C:
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = aC
	X = j - -64
	goto D
E:
	bz = 1
	m.StepsLeft = b - 1
	d5 = Fn8624(m, 2000000001, 42, bz, X)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == bz {
		e = c
		f = X
		g = I
		i = a4
		h = 2
		goto a
	}
	bA = d5
	goto F
G:
	Y = I
	goto H
I:
	if Y != 0 {
		t = s
		aa = Y
		goto b
	}
	bB = c & 2
	if bB != 0 {
		t = s
		aa = bB
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	bD = base.B2i32(bC&31 != 10)
	if bC&31 != 10 {
		t = s
		aa = bD
		goto b
	}
	Z = bD
	goto J
K:
	m.StepsLeft = b - 1
	ea = Fn3302(m, c, s)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		e = c
		f = s
		g = Z
		i = l
		h = 3
		goto a
	}
	aD = ea
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = t
	ab = j + 48
	goto O
P:
	bE = 1
	m.StepsLeft = b - 1
	ef = Fn8624(m, c, 135, bE, ab)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == bE {
		e = c
		f = t
		g = ab
		i = l
		h = 4
		goto a
	}
	ac = ef
	goto Q
R:
	m.StepsLeft = b - 1
	ei = Fn3262(m, ac, c, t)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		e = c
		f = t
		g = ac
		i = l
		h = 5
		goto a
	}
	bF = ei
	goto S
T:
	bG = 0
	bH = base.B2i32(bG <= aF)
	if bH == bG {
		a3 = 1
		goto j
	}
	aG = bH
	goto U
V:
	bI = 0
	em = m.G1
	if em == 2 {
		goto bt
	}
	D = 9223372036854775807
	bJ = bI
	cB = 0
bu:
	es = m.G1
	if es == 2 {
		goto bv
	}
	bK = bI
bw:
	ez = m.G1
	if ez == 0 {
		goto bx
	}
	ad = bJ
	x = cB
by:
	eB = m.G1
	bM = 0
	if base.B2i32(eB == bM)|base.B2i32(bK == bM) != 0 {
		goto bz
	}
	q = ad
bA:
	eE = m.G1
	if eE == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	eQ = m.G1
	if eQ == 1 {
		e = c
		f = aG
		g = aE
		i = l
		h = 6
		goto a
	}
	J = aJ
	goto W
bt:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 20
	eq = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(eq)))
	gI = *(*int64)(unsafe.Add(a, uint32(aH)))
	gJ = *(*int64)(unsafe.Add(a, uint32(aH)+12))
	er = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	D = gI
	bJ = er
	cB = gJ
	goto bu
bC:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = 0
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int64)(unsafe.Add(a, uint32(aI))) = D
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = ad
	*(*int64)(unsafe.Add(a, uint32(aI)+12)) = x
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 20
	aJ = 0
	goto h
bv:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	bK = ey
	goto bw
bx:
	if !(uint64(D+1073741824) <= 2147483647) {
		cC = D >> 63
		eA = *(*int32)(unsafe.Add(a, _consts[31]))
		ad = eA
		x = cC ^ D - cC
		goto by
	}
	bL = 1
	aJ = base.I32_wrap_i64(D)<<(uint(bL)%32) | bL
	goto h
bz:
	bN = 1
	m.StepsLeft = b - 1
	eC = Fn3251(m, ad, 2, bN)
	a = m.M
	b = m.StepsLeft
	eD = m.G1
	if eD == bN {
		goto bC
	}
	q = eC
	goto bA
bB:
	bO = *(*int32)(unsafe.Add(a, uint32(q)))
	if bO&16384 != 0 {
		goto bD
	}
	eF = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*int64)(unsafe.Add(a, uint32(eF))) = x
	if 4294967296 <= uint64(x) {
		goto bE
	}
	bR = base.B2i32(base.I32_wrap_i64(x) != 0)
bF:
	*(*int32)(unsafe.Add(a, uint32(q+12))) = bR
bG:
	if D < 0 {
		goto bH
	}
bI:
	aJ = q
	goto h
bD:
	*(*int64)(unsafe.Add(a, uint32(q+12))) = x
	if base.I32_wrap_i64(x) != 0 {
		goto bJ
	}
	bP = 0
bK:
	if 4294967296 <= uint64(x) {
		goto bL
	}
	bQ = bP
bM:
	*(*int32)(unsafe.Add(a, uint32(q))) = bO&-16744449 | bQ
	goto bG
bJ:
	bP = 32768
	goto bK
bL:
	bQ = 65536
	goto bM
bE:
	bR = 2
	goto bF
bH:
	eG = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = eG & -8193
	goto bI
X:
	ae = aE
	goto Y
Z:
	if ae != 0 {
		n = J
		b5 = ae
		goto ad
	}
	bS = 1
	bT = J >> (uint(bS) % 32)
	aK = bT + bS
	bU = base.B2i32(bT == 1073741823)
	if bU != 0 {
		aL = bU
		K = aK
		goto aa
	}
	bV = 1
	A = aK<<(uint(bV)%32) | bV
	al = aK
	goto c
ab:
	aM = 0
	eU = m.G1
	if eU == 2 {
		goto bN
	}
	L = K
	bW = aM
	bX = aM
bO:
	e2 = m.G1
	if e2 == 2 {
		goto bP
	}
	bY = aM
bQ:
	e9 = m.G1
	if e9 == 0 {
		goto bR
	}
	af = bW
	ag = bX
bS:
	fb = m.G1
	b0 = 0
	if base.B2i32(fb == b0)|base.B2i32(bY == b0) != 0 {
		goto bT
	}
	z = af
bU:
	fe = m.G1
	if fe == 0 {
		goto bV
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fp = m.G1
	if fp == 1 {
		e = c
		f = aL
		g = K
		i = l
		h = 7
		goto a
	}
	aR = b4
	goto ac
bN:
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX - 12
	eY = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aN)))
	e0 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	e1 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	L = eZ
	bW = e0
	bX = e1
	goto bO
bW:
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = 0
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk + 4
	fl = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = L
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = ag
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 12
	b4 = 0
	goto m
bP:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 4
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	bY = e8
	goto bQ
bR:
	bZ = L >> 31
	fa = *(*int32)(unsafe.Add(a, _consts[31]))
	af = fa
	ag = bZ ^ L - bZ
	goto bS
bT:
	aO = 1
	m.StepsLeft = b - 1
	fc = Fn3251(m, af, aO, aO)
	a = m.M
	b = m.StepsLeft
	fd = m.G1
	if fd == aO {
		goto bW
	}
	z = fc
	goto bU
bV:
	aP = *(*int32)(unsafe.Add(a, uint32(z)))
	if aP&16384 != 0 {
		goto bX
	}
	ff = *(*int32)(unsafe.Add(a, uint32(z+16)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = ag
	b2 = aP
	b3 = 1
bY:
	*(*int32)(unsafe.Add(a, uint32(z+12))) = b3
	if L < 0 {
		goto bZ
	}
b0:
	b4 = z
	goto m
bX:
	b1 = aP&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(z))) = b1
	b2 = b1
	b3 = ag
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(z))) = b2 & -8193
	goto b0
ae:
	ah = b5
	goto af
ag:
	if ah != 0 {
		F = n
		aj = ah
		goto d
	}
	b6 = n & 2
	if b6 != 0 {
		F = n
		aj = b6
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(n)))
	b8 = base.B2i32(b7&31 != 10)
	if b7&31 != 10 {
		F = n
		aj = b8
		goto d
	}
	ai = b8
	goto ah
ai:
	m.StepsLeft = b - 1
	fu = Fn3308(m, n, 3)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		e = c
		f = n
		g = ai
		i = l
		h = 8
		goto a
	}
	aS = fu
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = 3
	ak = j + 32
	goto al
am:
	b9 = 1
	m.StepsLeft = b - 1
	fz = Fn8624(m, F, 43, b9, ak)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == b9 {
		e = c
		f = F
		g = ak
		i = l
		h = 9
		goto a
	}
	ca = fz
	goto an
ao:
	N = al
	goto ap
aq:
	if N != 0 {
		aY = A
		a5 = l
		goto au
	}
	ar = base.I64_extend_i32_s(A>>1) * 1000000000
	cb = base.B2i32(2147483647 < uint64(ar+1073741824))
	if cb != 0 {
		aT = cb
		R = ar
		goto ar
	}
	cc = 1
	k = base.I32_wrap_i64(ar)<<(uint(cc)%32) | cc
	S = ar
	goto l
as:
	cd = 0
	fE = m.G1
	if fE == 2 {
		goto b1
	}
	E = R
	ce = cd
	cD = 0
b2:
	fK = m.G1
	if fK == 2 {
		goto b3
	}
	cf = cd
b4:
	fR = m.G1
	if fR == 0 {
		goto b5
	}
	am = ce
	y = cD
b6:
	fT = m.G1
	ch = 0
	if base.B2i32(fT == ch)|base.B2i32(cf == ch) != 0 {
		goto b7
	}
	r = am
b8:
	fW = m.G1
	if fW == 0 {
		goto b9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f8 = m.G1
	if f8 == 1 {
		e = c
		f = aT
		g = N
		i = R
		h = 10
		goto a
	}
	aX = aW
	goto at
b1:
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH - 20
	fI = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(fI)))
	gK = *(*int64)(unsafe.Add(a, uint32(aU)))
	gL = *(*int64)(unsafe.Add(a, uint32(aU)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	E = gK
	ce = fJ
	cD = gL
	goto b2
ca:
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = 0
	f1 = m.G2
	f2 = m.G2
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f3 + 4
	f4 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = E
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(aV)+12)) = y
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 20
	aW = 0
	goto i
b3:
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN - 4
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	cf = fQ
	goto b4
b5:
	if !(uint64(E+1073741824) <= 2147483647) {
		cE = E >> 63
		fS = *(*int32)(unsafe.Add(a, _consts[31]))
		am = fS
		y = cE ^ E - cE
		goto b6
	}
	cg = 1
	aW = base.I32_wrap_i64(E)<<(uint(cg)%32) | cg
	goto i
b7:
	ci = 1
	m.StepsLeft = b - 1
	fU = Fn3251(m, am, 2, ci)
	a = m.M
	b = m.StepsLeft
	fV = m.G1
	if fV == ci {
		goto ca
	}
	r = fU
	goto b8
b9:
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	if cj&16384 != 0 {
		goto cb
	}
	fX = *(*int32)(unsafe.Add(a, uint32(r+16)))
	*(*int64)(unsafe.Add(a, uint32(fX))) = y
	if 4294967296 <= uint64(y) {
		goto cc
	}
	cm = base.B2i32(base.I32_wrap_i64(y) != 0)
cd:
	*(*int32)(unsafe.Add(a, uint32(r+12))) = cm
ce:
	if E < 0 {
		goto cf
	}
cg:
	aW = r
	goto i
cb:
	*(*int64)(unsafe.Add(a, uint32(r+12))) = y
	if base.I32_wrap_i64(y) != 0 {
		goto ch
	}
	ck = 0
ci:
	if 4294967296 <= uint64(y) {
		goto cj
	}
	cl = ck
ck:
	*(*int32)(unsafe.Add(a, uint32(r))) = cj&-16744449 | cl
	goto ce
ch:
	ck = 32768
	goto ci
cj:
	cl = 65536
	goto ck
cc:
	cm = 2
	goto cd
cf:
	fY = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = fY & -8193
	goto cg
av:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aY
	an = j + 16
	goto aw
ax:
	cn = 1
	m.StepsLeft = b - 1
	gc = Fn8624(m, 2000000001, 42, cn, an)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == cn {
		e = c
		f = an
		g = N
		i = a5
		h = 11
		goto a
	}
	co = gc
	goto ay
az:
	ao = N
	goto aA
aB:
	if ao != 0 {
		u = c
		O = ao
		goto e
	}
	cp = k & 3
	if cp != 0 {
		u = c
		O = cp
		goto e
	}
	cq = *(*int32)(unsafe.Add(a, uint32(k)))
	cr = base.B2i32(cq&31 != 10)
	if cq&31 != 10 {
		u = c
		O = cr
		goto e
	}
	aZ = cr
	goto aC
aD:
	m.StepsLeft = b - 1
	gh = Fn3302(m, k, c)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		e = c
		f = k
		g = aZ
		i = S
		h = 12
		goto a
	}
	a0 = gh
	goto aE
aG:
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	goto aH
aI:
	cs = 1
	m.StepsLeft = b - 1
	gm = Fn8624(m, k, 135, cs, j)
	a = m.M
	b = m.StepsLeft
	gn = m.G1
	if gn == cs {
		e = u
		f = k
		g = O
		i = S
		h = 13
		goto a
	}
	a1 = gm
	goto aJ
aK:
	m.StepsLeft = b - 1
	gq = Fn3262(m, a1, k, u)
	a = m.M
	b = m.StepsLeft
	gr = m.G1
	if gr == 1 {
		e = u
		f = k
		g = a1
		i = S
		h = 14
		goto a
	}
	ct = gq
	goto aL
aM:
	cu = a2
	goto aN
aO:
	m.G0 = j + 80
	m.StepsLeft = b
	return a3
}
func Fn8255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var br, eN, eO, eP, eQ, eR, S, eS, eT, eU, eV, eW, ac, ad, u, cJ int32
	var cK, eX, eY, eZ, e0, e1, e2, e3, c, e4, e5, cL, aJ, T, e6, aK int32
	var v, e7, ae, e8, af, ag, e9, fa, cM, fb, fc, cN, w, fd, cO, aL int32
	var fe, ff, fg, fh, fi, fj, cP, fk, fl, aM, bs, fm, fn, fo, fp, fq int32
	var fr, fs, ft, cQ, fu, fv, cR, fw, fx, fy, fz, fA, fB, fC, cS, fD int32
	var fE, fF, cT, cU, fG, aN, fH, cV, fI, fJ, fK, fL, fM, bt, fN, fO int32
	var fP, aO, bu, cW, fQ, fR, fS, fT, fU, fV, fW, cX, fX, fY, bv, fZ int32
	var cY, f0, f1, cZ, f2, f3, f4, f5, f6, f7, f8, bw, f9, ga, gb, c0 int32
	var gc, c1, ah, U, e, gd, ai, ge, gf, gg, gh, gi, aj, gj, gk, gl int32
	var gm, gn, x, ak, al, c2, c3, gp, gq, gr, gs, gt, gu, gv, aP, gw int32
	var gx, c4, V, am, gy, gz, c5, c6, bx, an, ao, gA, aQ, by, bz, gB int32
	var c7, gC, gD, c8, gE, c9, gF, aR, gG, ap, aq, ar, gH, da, gI, gJ int32
	var db, dc, dd, gK, gL, gM, bA, gN, gO, gP, bB, bC, bD, bE, gQ, gR int32
	var gS, gT, gU, gV, as, gW, gX, gY, de, gZ, o, g0, aS, g1, df, dg int32
	var bF, g2, dh, g3, g4, g5, g6, g7, bG, g8, di, g9, ha, hb, hc, hd int32
	var he, hf, dj, hg, dk, hh, aT, hi, dl, dm, hj, hk, y, hl, dn, do int32
	var dp, hm, dq, hn, ho, hp, hq, hr, hs, ht, bH, hu, hv, hw, bI, hx int32
	var bJ, hy, dr, hz, ds, L, hA, aU, hB, bK, bL, bM, dt, du, dv, bN int32
	var hC, bO, hD, hE, hF, hG, hH, aV, hI, hJ, hK, hL, p, E, dw, dx int32
	var hM, hN, hO, hP, hQ, hR, hS, at, hT, hU, bP, aW, aX, hV, dy, dz int32
	var dA, bQ, hW, dB, hX, hY, bR, hZ, r, aY, h0, au, h1, h2, aZ, h3 int32
	var bS, h4, h5, bT, h6, N, h7, h8, h9, bU, ia, ib, ic, dC, bV, id int32
	var a0, a1, a2, a3, ie, ig, ih, ii, ij, ik, a4, il, im, in, dD, io int32
	var dE, dF, q, ip, bW, iq, ir, dG, is, it, d, dH, dI, iu, dJ, dK int32
	var dL, f, bX, iv, bY, iw, ix, iy, iz, iA, bZ, iB, iC, iD, a5, W int32
	var dM, iE, iF, iG, iH, iI, iJ, iK, dN, iL, iM, dO, X, iN, dP, iO int32
	var iP, F, iQ, dQ, dR, iR, iS, b0, dS, a6, b1, av, b2, dT, dU, iT int32
	var b3, iU, dV, b4, iV, iW, iX, iY, iZ, i0, b5, i1, i2, i3, dW, i4 int32
	var a7, i5, i6, a8, i7, aw, i8, i9, ja, jb, jc, z, jd, je, jf, jg int32
	var jh, ji, jj, jk, jl, ax, b6, b7, b8, b9, ca, dX, cb, cc, jm, jn int32
	var jo, jp, jq, jr, js, cd, jt, ju, ce, G, jv, dY, jw, jx, cf, jy int32
	var dZ, d0, O, d1, cg, ch, ci, jz, jA, cj, ck, cl, a9, cm, cn, jB int32
	var jC, d2, jD, d3, jE, d4, d5, d6, d7, jF, jG, jH, jI, jJ, jK, A int32
	var jL, jM, jN, d8, jO, Y, jP, d9, jQ, ea, s, B, jR, ay, P, jS int32
	var ba, jT, eb, ec, co, jU, ed, jV, jW, jX, jY, jZ, cp, j0, ee, j1 int32
	var j2, j3, j4, j5, j6, j7, ef, j8, eg, j9, bb, ka, eh, ei, kb, kc int32
	var C, kd, ej, ek, el, ke, em, kf, kg, kh, ki, kj, kk, kl, cq, km int32
	var kn, ko, cr, kp, cs, kq, en, kr, eo, az, ks, bc, kt, ku, kv, kw int32
	var kx, bd, ky, kz, kA, kB, g, Z, ep, be, kC, kD, kE, kF, kG, kH int32
	var kI, bf, kJ, kK, eq, ct, aA, kL, aB, cu, cv, aC, bg, er, es, et int32
	var aa, kM, kN, kO, eu, kP, kQ, cw, kR, aD, kS, kT, cx, kU, kV, ev int32
	var bh, aE, kW, ew, ex, kX, kY, kZ, cy, cz, cA, k0, k1, k2, k3, k4 int32
	var k5, bi, k6, k7, k8, ey, k9, bj, la, lb, bk, lc, ld, le, cB, lf int32
	var bl, cC, cD, cE, lg, ez, lh, li, eA, eB, eC, eD, lj, lk, cF, ll int32
	var lm, ln, h, i, j, k, l, lo, lp, lq, lr, ls, lt, ab, lu, lv int32
	var lw int32
	var lx, H, eE, bm, bn, aF, ly, lz, Q, eF, eG, I, cG, t, aG, bo int64
	var eH, bp, eI, D, eJ, J, bq, aH, lA, lB, R, eK, eL, K, cH, aI int64
	var cI, eM, n int64
	br = 0
	eN = m.G1
	if eN == 2 {
		goto F
	}
	ac = l0
	ad = l1
	u = l2
	cJ = br
	cK = br
	H = 0
G:
	eX = m.G1
	if eX == 2 {
		goto H
	}
	c = br
I:
	e4 = m.G1
	if e4 == 0 {
		goto J
	}
	aJ = cJ
	T = cK
K:
	e6 = m.G1
	if e6 == 0 {
		goto L
	}
	aK = ac
	v = aJ
M:
	e7 = m.G1
	if e7 == 0 {
		goto N
	}
	af = aK
	ag = ad
O:
	e9 = m.G1
	if e9|ag == 0 {
		w = af >> 1
		goto P
	}
	fa = m.G1
	cM = 0
	if base.B2i32(fa == cM)|base.B2i32(c == cM) != 0 {
		goto Q
	}
	cN = af
R:
	w = cN
P:
	fd = m.G1
	if fd == 0 {
		goto S
	}
	aL = ag
T:
	fe = m.G1
	if base.B2i32(fe == 0)|base.B2i32(c == 1) != 0 {
		goto U
	}
	aN = w
V:
	fH = m.G1
	if base.B2i32(fH == 0)|base.B2i32(c == 2) != 0 {
		goto W
	}
	c1 = v
X:
	ah = aN
	U = aL
	e = c1
e:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(c == 3) != 0 {
		goto Y
	}
	o = u
Z:
	g0 = m.G1
	if g0 == 0 {
		goto aa
	}
	aS = ah
	bm = H
ab:
	g1 = m.G1
	if g1 == 0 {
		goto ac
	}
	bF = aS
	aF = bm
ad:
	g2 = m.G1
	if base.B2i32(g2 == 0)|base.B2i32(c == 4) != 0 {
		goto ae
	}
	bJ = bF
af:
	hy = m.G1
	if hy == 0 {
		L = bJ
		t = aF
		goto p
	}
	dr = bJ
	cG = aF
ag:
	hz = m.G1
	if hz != 0 {
		goto ah
	}
	ds = base.I32_wrap_i64(cG)
ai:
	L = ds
	t = cG
p:
	hA = m.G1
	if hA != 0 {
		goto aj
	}
	aU = base.B2i32(L&1 == 0)
ak:
	hB = m.G1
	if hB == 0 {
		goto al
	}
	bN = aU
am:
	hC = m.G1
	if base.B2i32(hC == 0)|base.B2i32(c == 5) != 0 {
		goto an
	}
	dE = L
ao:
	dF = bN
	q = dE
ap:
	ip = m.G1
	if ip != 0 {
		goto aq
	}
	bW = base.B2i32(q == 0)
ar:
	iq = m.G1
	if iq == 0 {
		goto as
	}
	f = q
	bX = bW
at:
	iv = m.G1
	if base.B2i32(iv == 0)|base.B2i32(c == 6) != 0 {
		goto au
	}
	a7 = bX
av:
	i5 = m.G1
	if i5 == 0 {
		goto aw
	}
	a8 = a7
	aG = t
ax:
	i7 = m.G1
	if base.B2i32(i7 == 0)|base.B2i32(c == 7) != 0 {
		goto ay
	}
	Y = a8
az:
	jP = m.G1
	if jP == 0 {
		goto aA
	}
	s = f
	B = Y
	D = aG
b:
	jR = m.G1
	if jR != 0 {
		goto aB
	}
	eJ = base.I64_extend_i32_u(s)
aC:
	ay = s
	P = B
	J = eJ
c:
	jS = m.G1
	if jS != 0 {
		goto aD
	}
	ba = base.B2i32(J&1 == 0)
aE:
	jT = m.G1
	if jT == 0 {
		goto aF
	}
	co = ba
	aH = J
aG:
	jU = m.G1
	if base.B2i32(jU == 0)|base.B2i32(c == 8) != 0 {
		goto aH
	}
	cs = co
aI:
	kq = m.G1
	if kq == 0 {
		az = cs
		aI = aH
		goto q
	}
	en = cs
	cH = aH
aJ:
	kr = m.G1
	if kr != 0 {
		goto aK
	}
	eo = base.I32_wrap_i64(cH)
aL:
	az = eo
	aI = cH
q:
	ks = m.G1
	if base.B2i32(ks == 0)|base.B2i32(c == 9) != 0 {
		goto aM
	}
	bj = az
aN:
	la = m.G1
	if la == 0 {
		goto aO
	}
	bk = P
aP:
	lc = m.G1
	if base.B2i32(lc == 0)|base.B2i32(c == 10) != 0 {
		goto aQ
	}
	cB = bj
aR:
	lf = m.G1
	if lf == 0 {
		goto aS
	}
	bl = cB
	cC = bk
	cD = o
	cE = e
	cI = aI
aT:
	lg = m.G1
	if base.B2i32(lg == 0)|base.B2i32(c == 11) != 0 {
		goto aU
	}
aV:
	li = m.G1
	if li == 0 {
		goto aW
	}
	eA = bl
	eB = cC
	eC = cD
	eD = cE
	eM = cI
aX:
	lj = m.G1
	if lj == 0 {
		goto aY
	}
	cF = eA
aZ:
	ll = m.G1
	if base.B2i32(ll == 0)|base.B2i32(c == 12) != 0 {
		goto a0
	}
a1:
	ln = m.G1
	if ln == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
F:
	eO = m.G2
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eO))) = eQ - 28
	eR = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = *(*int32)(unsafe.Add(a, uint32(S)))
	eT = *(*int32)(unsafe.Add(a, uint32(S)+8))
	lx = *(*int64)(unsafe.Add(a, uint32(S)+12))
	eU = *(*int32)(unsafe.Add(a, uint32(S)+20))
	eV = *(*int32)(unsafe.Add(a, uint32(S)+24))
	eW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ac = eS
	ad = eW
	u = eT
	cJ = eU
	cK = eV
	H = lx
	goto G
a:
	lo = m.G2
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	*(*int32)(unsafe.Add(a, uint32(lp))) = l
	lq = m.G2
	lr = m.G2
	ls = *(*int32)(unsafe.Add(a, uint32(lr)))
	*(*int32)(unsafe.Add(a, uint32(lq))) = ls + 4
	lt = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(lt)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = h
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(ab)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(ab)+24)) = T
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw + 28
	m.StepsLeft = b
	return 0
H:
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 - 4
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	c = e3
	goto I
J:
	e5 = m.G0
	cL = e5 - 16
	m.G0 = cL
	aJ = base.B2i32(2 <= uint32(ac))
	T = cL
	goto K
L:
	if aJ != 0 {
		bl = ac
		cC = ad
		cD = u
		cE = aJ
		cI = H
		goto aT
	}
	aK = base.B2i32(ac == 0)
	v = 3
	goto M
N:
	if aK != 0 {
		ah = aK
		U = ad
		e = v
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	e8 = base.B2i32(ae == 2)
	if ae == 2 {
		ah = ae
		U = e8
		e = v
		goto e
	}
	af = ae
	ag = base.B2i32(ae&1 == 0)
	goto O
Q:
	m.StepsLeft = b - 1
	fb = Fn5900(m, af)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		h = af
		i = ag
		j = u
		k = v
		n = H
		l = 0
		goto a
	}
	cN = fb
	goto R
S:
	if w < 0 {
		eA = w
		eB = ag
		eC = u
		eD = v
		eM = H
		goto aX
	}
	cO = base.B2i32(w == 0)
	if w == 0 {
		ah = w
		U = cO
		e = v
		goto e
	}
	aL = cO
	goto T
U:
	ff = m.G1
	if ff == 2 {
		goto a3
	}
	aM = 10
	bs = w
a4:
	fm = m.G1
	fn = m.G1
	if fn == 2 {
		goto a5
	}
	cQ = 0
a6:
	if base.B2i32(fm == 0)|base.B2i32(cQ == 0) != 0 {
		goto a7
	}
	cR = aM
a8:
	fw = m.G1
	if fw == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	cU = 1
	fG = m.G1
	if fG == cU {
		h = w
		i = aL
		j = u
		k = v
		n = H
		l = cU
		goto a
	}
	aN = cT
	goto V
a3:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 8
	fj = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(cP)))
	fl = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	aM = fk
	bs = fl
	goto a4
ba:
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = 0
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 4
	fC = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = aM
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = bs
	fD = m.G2
	fE = m.G2
	fF = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = fF + 8
	cT = 0
	goto r
a5:
	fo = m.G2
	fp = m.G2
	fq = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(fo))) = fq - 4
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	cQ = ft
	goto a6
a7:
	m.StepsLeft = b - 1
	fu = Fn5908(m, aM, bs)
	a = m.M
	b = m.StepsLeft
	fv = m.G1
	if fv == 1 {
		goto ba
	}
	cR = fu
	goto a8
a9:
	cT = cR
	goto r
W:
	cV = 0
	fI = m.G1
	if fI == 2 {
		goto bb
	}
	aO = 3
	bu = aN
	cW = cV
bc:
	fQ = m.G1
	if fQ == 2 {
		goto bd
	}
	cX = cV
be:
	fX = m.G1
	if fX == 0 {
		goto bf
	}
	bv = cW
bg:
	fZ = m.G1
	cY = 0
	if base.B2i32(fZ == cY)|base.B2i32(cX == cY) != 0 {
		goto bh
	}
	cZ = aO
bi:
	f2 = m.G1
	if f2 == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	gc = m.G1
	if gc == 1 {
		h = aN
		i = aL
		j = u
		k = v
		n = H
		l = 2
		goto a
	}
	c1 = c0
	goto X
bb:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 12
	fM = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(fM)))
	fN = *(*int32)(unsafe.Add(a, uint32(bt)))
	fO = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	aO = fN
	bu = fO
	cW = fP
	goto bc
bk:
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f4))) = 0
	f5 = m.G2
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f7 + 4
	f8 = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = aO
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = bv
	f9 = m.G2
	ga = m.G2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = gb + 12
	c0 = 0
	goto s
bd:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	cX = fW
	goto be
bf:
	fY = *(*int32)(unsafe.Add(a, _consts[1]))
	bv = fY
	goto bg
bh:
	m.StepsLeft = b - 1
	f0 = Fn6869(m, bv, aO, bu)
	a = m.M
	b = m.StepsLeft
	f1 = m.G1
	if f1 == 1 {
		goto bk
	}
	cZ = f0
	goto bi
bj:
	c0 = cZ
	goto s
Y:
	ai = 0
	ge = m.G1
	if ge == 2 {
		goto bl
	}
	x = u
	ak = ai
	al = ai
	c2 = ai
	c3 = ai
bm:
	gp = m.G1
	if gp == 2 {
		goto bn
	}
	aP = ai
bo:
	gw = m.G1
	if gw == 0 {
		goto bp
	}
	V = c2
	am = c3
bq:
	gy = m.G1
	if gy == 0 {
		goto br
	}
	bx = ak
	an = al
	ao = V
bs:
	gA = m.G1
	if gA == 0 {
		goto bt
	}
	bz = bx
bu:
	gB = m.G1
	c7 = 0
	if base.B2i32(gB == c7)|base.B2i32(aP == c7) != 0 {
		goto bv
	}
bw:
	gD = m.G1
	if gD == 0 {
		goto bx
	}
	c8 = bz
by:
	gE = m.G1
	if gE == 0 {
		goto bz
	}
	ap = c8
	aq = an
	ar = ao
f:
	gH = m.G1
	if base.B2i32(gH == 0)|base.B2i32(aP == 1) != 0 {
		goto bA
	}
bB:
	gJ = m.G1
	if gJ == 0 {
		goto bC
	}
	db = ap
	dc = aq
	dd = ar
bD:
	gK = m.G1
	if gK == 0 {
		goto bE
	}
	bA = db
bF:
	gN = m.G1
	if base.B2i32(gN == 0)|base.B2i32(aP == 2) != 0 {
		goto bG
	}
bH:
	gP = m.G1
	if gP == 0 {
		goto bI
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	gZ = m.G1
	if gZ == 1 {
		h = ah
		i = U
		j = u
		k = e
		n = H
		l = 3
		goto a
	}
	o = de
	goto Z
bl:
	gf = m.G2
	gg = m.G2
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	*(*int32)(unsafe.Add(a, uint32(gf))) = gh - 20
	gi = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(gi)))
	gj = *(*int32)(unsafe.Add(a, uint32(aj)))
	gk = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	x = gj
	ak = gk
	al = gn
	c2 = gl
	c3 = gm
	goto bm
g:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = bE
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(as))) = x
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = bB
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(as)+16)) = bC
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 20
	de = 0
	goto t
bn:
	gq = m.G2
	gr = m.G2
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	*(*int32)(unsafe.Add(a, uint32(gq))) = gs - 4
	gt = m.G2
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	aP = gv
	goto bo
bp:
	gx = m.G0
	c4 = gx - 16
	m.G0 = c4
	V = base.B2i32(x == 0)
	am = c4
	goto bq
br:
	if V != 0 {
		ap = ak
		aq = al
		ar = V
		goto f
	}
	if x&3 != 0 {
		ap = ak
		aq = al
		ar = V
		goto f
	}
	gz = *(*int32)(unsafe.Add(a, uint32(x)))
	if gz&31 != 12 {
		ap = ak
		aq = al
		ar = V
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(x+16)))
	c6 = c5 & -2
	bx = c6
	an = c5
	ao = c6
	goto bs
bt:
	aQ = bx
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ == 18084720 {
		c8 = aQ
		goto by
	}
	by = *(*int32)(unsafe.Add(a, uint32(aQ+52)))
	if by != 0 {
		aQ = by
		goto bJ
	}
	bz = by
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn4018(m, ao, 18084720)
	a = m.M
	b = m.StepsLeft
	gC = m.G1
	if gC == 1 {
		bB = bz
		bC = an
		bD = ao
		bE = 0
		goto g
	}
	goto bw
bx:
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	c9 = x + 20
	if an&1 == 0 {
		goto bK
	}
	aR = c9
bL:
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(aR+28))))
	if gG&14336 == 6144 {
		db = aR
		dc = an
		dd = ao
		goto bD
	}
	m.G0 = am + 16
	de = aR
	goto t
bK:
	gF = *(*int32)(unsafe.Add(a, uint32(c9)))
	aR = gF
	goto bL
bA:
	m.StepsLeft = b - 1
	Fn4019(m, x, 16877133)
	a = m.M
	b = m.StepsLeft
	da = 1
	gI = m.G1
	if gI == da {
		bB = ap
		bC = aq
		bD = ar
		bE = da
		goto g
	}
	goto bB
bC:
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	gL = *(*int32)(unsafe.Add(a, _consts[57]))
	m.StepsLeft = b - 1
	gM = Fn6056(m, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(am))) = gM
	bA = gL
	goto bF
bG:
	m.StepsLeft = b - 1
	Fn3992(m, bA, 16995125, am)
	a = m.M
	b = m.StepsLeft
	gO = m.G1
	if gO == 1 {
		bB = bA
		bC = dc
		bD = dd
		bE = 2
		goto g
	}
	goto bH
bI:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	eE = *(*int64)(unsafe.Add(a, uint32(o)))
	aS = base.B2i32(eE&1 == 0)
	bm = eE
	goto ab
ac:
	if aS != 0 {
		dr = aS
		cG = bm
		goto ag
	}
	bn = bm >> 1
	df = base.B2i32(2147483647 < uint64(bn+1073741824))
	if df != 0 {
		bF = df
		aF = bn
		goto ad
	}
	dg = 1
	L = base.I32_wrap_i64(bn)<<(uint(dg)%32) | dg
	t = bn
	goto p
ae:
	dh = 0
	g3 = m.G1
	if g3 == 2 {
		goto bM
	}
	Q = aF
	di = dh
	eF = 0
bN:
	g9 = m.G1
	if g9 == 2 {
		goto bO
	}
	dj = dh
bP:
	hg = m.G1
	if hg == 0 {
		goto bQ
	}
	aT = di
	I = eF
bR:
	hi = m.G1
	dl = 0
	if base.B2i32(hi == dl)|base.B2i32(dj == dl) != 0 {
		goto bS
	}
	y = aT
bT:
	hl = m.G1
	if hl == 0 {
		goto bU
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	hx = m.G1
	if hx == 1 {
		h = bF
		i = U
		j = o
		k = e
		n = aF
		l = 4
		goto a
	}
	bJ = bI
	goto af
bM:
	g4 = m.G2
	g5 = m.G2
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g6 - 20
	g7 = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(g7)))
	ly = *(*int64)(unsafe.Add(a, uint32(bG)))
	lz = *(*int64)(unsafe.Add(a, uint32(bG)+12))
	g8 = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	Q = ly
	di = g8
	eF = lz
	goto bN
bV:
	ho = m.G2
	hp = *(*int32)(unsafe.Add(a, uint32(ho)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = 0
	hq = m.G2
	hr = m.G2
	hs = *(*int32)(unsafe.Add(a, uint32(hr)))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hs + 4
	ht = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int64)(unsafe.Add(a, uint32(bH))) = Q
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = aT
	*(*int64)(unsafe.Add(a, uint32(bH)+12)) = I
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw + 20
	bI = 0
	goto h
bO:
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc - 4
	hd = m.G2
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	dj = hf
	goto bP
bQ:
	if !(uint64(Q+1073741824) <= 2147483647) {
		eG = Q >> 63
		hh = *(*int32)(unsafe.Add(a, _consts[31]))
		aT = hh
		I = eG ^ Q - eG
		goto bR
	}
	dk = 1
	bI = base.I32_wrap_i64(Q)<<(uint(dk)%32) | dk
	goto h
bS:
	dm = 1
	m.StepsLeft = b - 1
	hj = Fn3251(m, aT, 2, dm)
	a = m.M
	b = m.StepsLeft
	hk = m.G1
	if hk == dm {
		goto bV
	}
	y = hj
	goto bT
bU:
	dn = *(*int32)(unsafe.Add(a, uint32(y)))
	if dn&16384 != 0 {
		goto bW
	}
	hm = *(*int32)(unsafe.Add(a, uint32(y+16)))
	*(*int64)(unsafe.Add(a, uint32(hm))) = I
	if 4294967296 <= uint64(I) {
		goto bX
	}
	dq = base.B2i32(base.I32_wrap_i64(I) != 0)
bY:
	*(*int32)(unsafe.Add(a, uint32(y+12))) = dq
bZ:
	if Q < 0 {
		goto b0
	}
b1:
	bI = y
	goto h
bW:
	*(*int64)(unsafe.Add(a, uint32(y+12))) = I
	if base.I32_wrap_i64(I) != 0 {
		goto b2
	}
	do = 0
b3:
	if 4294967296 <= uint64(I) {
		goto b4
	}
	dp = do
b5:
	*(*int32)(unsafe.Add(a, uint32(y))) = dn&-16744449 | dp
	goto bZ
b2:
	do = 32768
	goto b3
b4:
	dp = 65536
	goto b5
bX:
	dq = 2
	goto bY
b0:
	hn = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = hn & -8193
	goto b1
ah:
	ds = dr
	goto ai
aj:
	aU = U
	goto ak
al:
	if aU != 0 {
		dv = aU
		goto u
	}
	bK = L >> 1
	bL = 1000000000
	bM = base.I32_div_s(bK, bL)
	dt = base.B2i32(bM*bL != bK)
	if bM*bL != bK {
		dv = dt
		goto u
	}
	du = 1
	dF = dt
	q = bM<<(uint(du)%32) | du
	goto ap
u:
	bN = dv
	goto am
an:
	bO = 0
	hD = m.G1
	if hD == 2 {
		goto b6
	}
	p = L
	E = 2000000001
	dw = bO
	dx = bO
b7:
	hM = m.G1
	if hM == 2 {
		goto b8
	}
	at = bO
b9:
	hT = m.G1
	if hT == 0 {
		goto ca
	}
	aW = dw
	aX = dx
cb:
	hV = m.G1
	if hV == 0 {
		goto cc
	}
	bQ = aW
cd:
	hW = m.G1
	dB = 0
	if base.B2i32(hW == dB)|base.B2i32(at == dB) != 0 {
		goto ce
	}
	bR = E
cf:
	hZ = m.G1
	if hZ == 0 {
		bV = bR
		goto v
	}
	r = bR
	aY = bQ
i:
	h0 = m.G1
	if h0 != 0 {
		goto cg
	}
	au = base.B2i32(r == 0)
ch:
	h1 = m.G1
	if h1 == 0 {
		goto ci
	}
	aZ = r
cj:
	h3 = m.G1
	if base.B2i32(h3 == 0)|base.B2i32(at == 1) != 0 {
		goto ck
	}
	bT = aZ
cl:
	h6 = m.G1
	if h6 == 0 {
		bV = bT
		goto v
	}
	N = bT
j:
	h7 = m.G1
	if base.B2i32(h7 == 0)|base.B2i32(at == 2) != 0 {
		goto cm
	}
	bU = p
cn:
	ia = m.G1
	if base.B2i32(ia == 0)|base.B2i32(at == 3) != 0 {
		goto co
	}
	dC = N
cp:
	bV = dC
v:
	id = m.G1
	if id == 0 {
		goto cq
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	io = m.G1
	if io == 1 {
		h = L
		i = bN
		j = o
		k = e
		n = t
		l = 5
		goto a
	}
	dE = dD
	goto ao
b6:
	hE = m.G2
	hF = m.G2
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = hG - 16
	hH = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = *(*int32)(unsafe.Add(a, uint32(aV)))
	hJ = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	hK = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	hL = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	p = hI
	E = hL
	dw = hJ
	dx = hK
	goto b7
d:
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = a3
	ih = m.G2
	ii = m.G2
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	*(*int32)(unsafe.Add(a, uint32(ih))) = ij + 4
	ik = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(ik)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a0
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a4)+8)) = a2
	*(*int32)(unsafe.Add(a, uint32(a4)+12)) = aX
	il = m.G2
	im = m.G2
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	*(*int32)(unsafe.Add(a, uint32(il))) = in + 16
	dD = 0
	goto w
b8:
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP - 4
	hQ = m.G2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	at = hS
	goto b9
ca:
	hU = m.G0
	bP = hU - 16
	m.G0 = bP
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = E
	aW = base.B2i32(p == 0)
	aX = bP
	goto cb
cc:
	if aW != 0 {
		r = E
		aY = aW
		goto i
	}
	dy = p & 3
	if dy != 0 {
		r = E
		aY = dy
		goto i
	}
	dz = *(*int32)(unsafe.Add(a, uint32(p)))
	dA = base.B2i32(dz&31 != 14)
	if dz&31 != 14 {
		r = E
		aY = dA
		goto i
	}
	bQ = dA
	goto cd
ce:
	m.StepsLeft = b - 1
	hX = Fn3504(m, p, E)
	a = m.M
	b = m.StepsLeft
	hY = m.G1
	if hY == 1 {
		a0 = p
		a1 = E
		a2 = bQ
		a3 = 0
		goto d
	}
	bR = hX
	goto cf
cg:
	au = aY
	goto ch
ci:
	if au != 0 {
		N = r
		goto j
	}
	if r&3 != 0 {
		N = r
		goto j
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if h2&31 != 4 {
		N = r
		goto j
	}
	aZ = aX + 12
	goto cj
ck:
	bS = 1
	m.StepsLeft = b - 1
	h4 = Fn8711(m, p, 3729, bS, aZ)
	a = m.M
	b = m.StepsLeft
	h5 = m.G1
	if h5 == bS {
		a0 = p
		a1 = aZ
		a2 = au
		a3 = bS
		goto d
	}
	bT = h4
	goto cl
cm:
	m.StepsLeft = b - 1
	h8 = Fn6091(m, p, 15, 16851730, 16831946)
	a = m.M
	b = m.StepsLeft
	h9 = m.G1
	if h9 == 1 {
		a0 = p
		a1 = N
		a2 = au
		a3 = 2
		goto d
	}
	bU = h8
	goto cn
co:
	m.StepsLeft = b - 1
	ib = Fn6878(m, bU, N)
	a = m.M
	b = m.StepsLeft
	ic = m.G1
	if ic == 1 {
		a0 = bU
		a1 = N
		a2 = au
		a3 = 3
		goto d
	}
	dC = ib
	goto cp
cq:
	m.G0 = aX + 16
	dD = bV
	goto w
aq:
	bW = dF
	goto ar
as:
	if bW != 0 {
		d = q
		goto k
	}
	if q&3 != 0 {
		d = q
		goto k
	}
	ir = *(*int32)(unsafe.Add(a, uint32(q)))
	if ir&31 != 15 {
		d = q
		goto k
	}
	dG = *(*int32)(unsafe.Add(a, uint32(q+16)))
	is = base.B2i32(dG != 3)
	if dG != 3 {
		s = q
		B = is
		D = t
		goto b
	}
	it = *(*int32)(unsafe.Add(a, uint32(q+12)))
	d = it
k:
	dH = 0
	dI = base.B2i32(d&1 == dH)
	if dI == dH {
		goto cr
	}
	iu = base.B2i32(d == 0)
	if d == 0 {
		s = d
		B = iu
		D = t
		goto b
	}
	dJ = d & 2
	if dJ != 0 {
		s = d
		B = dJ
		D = t
		goto b
	}
	dK = *(*int32)(unsafe.Add(a, uint32(d)))
	dL = base.B2i32(dK&31 != 10)
	if dK&31 != 10 {
		s = d
		B = dL
		D = t
		goto b
	}
	f = d
	bX = dL
	goto at
cr:
	ay = d
	P = dI
	J = base.I64_extend_i32_s(d)
	goto c
au:
	bY = 0
	iw = m.G1
	if iw == 2 {
		goto cs
	}
	a5 = f
	W = bY
	dM = bY
ct:
	iE = m.G1
	if iE == 2 {
		goto cu
	}
	dN = bY
cv:
	iL = m.G1
	if iL == 0 {
		goto cw
	}
	X = dM
cx:
	iN = m.G1
	dP = 0
	if base.B2i32(iN == dP)|base.B2i32(dN == dP) != 0 {
		goto cy
	}
	F = a5
cz:
	iQ = m.G1
	if iQ == 0 {
		goto cA
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	i4 = m.G1
	if i4 == 1 {
		h = f
		i = bX
		j = o
		k = e
		n = t
		l = 6
		goto a
	}
	a7 = dW
	goto av
cs:
	ix = m.G2
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iz - 12
	iA = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = *(*int32)(unsafe.Add(a, uint32(bZ)))
	iC = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	iD = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	a5 = iB
	W = iD
	dM = iC
	goto ct
cB:
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iW))) = 0
	iX = m.G2
	iY = m.G2
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iX))) = iZ + 4
	i0 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = a5
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = X
	i1 = m.G2
	i2 = m.G2
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)))
	*(*int32)(unsafe.Add(a, uint32(i1))) = i3 + 12
	dW = 0
	goto x
cu:
	iF = m.G2
	iG = m.G2
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	*(*int32)(unsafe.Add(a, uint32(iF))) = iH - 4
	iI = m.G2
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)))
	dN = iK
	goto cv
cw:
	iM = m.G0
	dO = iM - 16
	m.G0 = dO
	X = dO
	goto cx
cy:
	m.StepsLeft = b - 1
	iO = Fn6097(m, a5)
	a = m.M
	b = m.StepsLeft
	iP = m.G1
	if iP == 1 {
		goto cB
	}
	F = iO
	goto cz
cA:
	if F&1 != 0 {
		goto cC
	}
	dR = *(*int32)(unsafe.Add(a, uint32(F)))
	if dR&16384 == 0 {
		goto cD
	}
	b0 = F + 12
	dS = int32(uint32(dR)>>15) & 511
cE:
	a6 = b0
	b1 = dS<<2 + b0
cF:
	av = b1
	b2 = a6 - b1
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(av) <= uint32(a6) {
		goto cH
	}
	dT = 4
	dU = av - dT
	iT = *(*int32)(unsafe.Add(a, uint32(dU)))
	if iT == 0 {
		av = dU
		b2 = b2 + dT
		goto cG
	}
cH:
	if av == a6 {
		goto cI
	}
	iU = *(*int32)(unsafe.Add(a, uint32(av-4)))
	dV = base.I32_clz(iU)
	if W != 0 {
		goto cJ
	}
cK:
	b4 = 0 - (b2 + int32(uint32(dV)>>3))
y:
	m.G0 = X + 16
	dW = b4
	goto x
cC:
	dQ = F >> 31
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = F>>1 ^ dQ - dQ
	a6 = X + 12
	b1 = X + 16
	goto cF
cD:
	iR = *(*int32)(unsafe.Add(a, uint32(F+16)))
	iS = *(*int32)(unsafe.Add(a, uint32(F+12)))
	b0 = iR
	dS = iS
	goto cE
cI:
	b3 = 0
	if W == b3 {
		b4 = b3
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = 0
	b4 = b3
	goto y
cJ:
	*(*int32)(unsafe.Add(a, uint32(W))) = dV & 7
	goto cK
aw:
	i6 = base.B2i32(8 < uint32(a7))
	if 8 < uint32(a7) {
		s = f
		B = i6
		D = t
		goto b
	}
	a8 = T + 8
	aG = 1
	goto ax
ay:
	aw = 0
	i8 = m.G1
	if i8 == 2 {
		goto cL
	}
	ax = f
	b6 = a8
	b7 = 1
	b8 = 8
	b9 = aw
	ca = 64
	dX = aw
	cb = aw
	cc = aw
cM:
	jm = m.G1
	if jm == 2 {
		goto cN
	}
	cd = aw
cO:
	jt = m.G1
	if jt == 0 {
		goto cP
	}
	G = dX
cQ:
	jv = m.G1
	dY = 0
	if base.B2i32(jv == dY)|base.B2i32(cd == dY) != 0 {
		goto cR
	}
	cf = ax
cS:
	jy = m.G1
	if jy == 0 {
		goto cT
	}
	a9 = cf
	cm = cb
	cn = cc
cU:
	jB = m.G1
	if base.B2i32(jB == 0)|base.B2i32(cd == 1) != 0 {
		goto cV
	}
	d3 = a9
cW:
	jE = m.G1
	if jE == 0 {
		goto cX
	}
	base.Wasm_trap_unreachable()
	for {
	}
z:
	jO = m.G1
	if jO == 1 {
		h = f
		i = a8
		j = o
		k = e
		n = aG
		l = 7
		goto a
	}
	Y = d8
	goto az
cL:
	i9 = m.G2
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(i9))) = jb - 36
	jc = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(jc)))
	jd = *(*int32)(unsafe.Add(a, uint32(z)))
	je = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jf = *(*int32)(unsafe.Add(a, uint32(z)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(z)+16))
	jh = *(*int32)(unsafe.Add(a, uint32(z)+20))
	ji = *(*int32)(unsafe.Add(a, uint32(z)+24))
	jj = *(*int32)(unsafe.Add(a, uint32(z)+28))
	jk = *(*int32)(unsafe.Add(a, uint32(z)+32))
	jl = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ax = jd
	b6 = jl
	b7 = je
	b8 = jf
	b9 = jg
	ca = jh
	dX = ji
	cb = jj
	cc = jk
	goto cM
A:
	jF = m.G2
	jG = *(*int32)(unsafe.Add(a, uint32(jF)))
	*(*int32)(unsafe.Add(a, uint32(jG))) = d7
	jH = m.G2
	jI = m.G2
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jJ + 4
	jK = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(jK)))
	*(*int32)(unsafe.Add(a, uint32(A))) = d4
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = b9
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = ca
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(A)+28)) = d5
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = d6
	jL = m.G2
	jM = m.G2
	jN = *(*int32)(unsafe.Add(a, uint32(jM)))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jN + 36
	d8 = 0
	goto z
cN:
	jn = m.G2
	jo = m.G2
	jp = *(*int32)(unsafe.Add(a, uint32(jo)))
	*(*int32)(unsafe.Add(a, uint32(jn))) = jp - 4
	jq = m.G2
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	cd = js
	goto cO
cP:
	ju = m.G0
	ce = ju - 16
	m.G0 = ce
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = ax
	G = ce
	goto cQ
cR:
	m.StepsLeft = b - 1
	jw = Fn6097(m, ax)
	a = m.M
	b = m.StepsLeft
	jx = m.G1
	if jx == 1 {
		d4 = ax
		d5 = cb
		d6 = cc
		d7 = 0
		goto A
	}
	cf = jw
	goto cS
cT:
	dZ = G + 12
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(dZ))) = cf
	d0 = 1
	O = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if O&d0 != 0 {
		goto cY
	}
	ch = *(*int32)(unsafe.Add(a, uint32(O)))
	if ch&8192 != 0 {
		goto cZ
	}
	ci = -1
c0:
	if ch&16384 == 0 {
		goto c1
	}
	cj = int32(uint32(ch)>>15) & 511
	ck = ci
	cl = O + 12
B:
	a9 = cl
	cm = cj
	cn = ck
	goto cU
cY:
	d1 = 1
	cg = O >> 31
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = O>>(uint(d1)%32) ^ cg - cg
	cj = d0
	ck = cg | d1
	cl = G + 8
	goto B
cZ:
	ci = 1
	goto c0
c1:
	jz = *(*int32)(unsafe.Add(a, uint32(O+12)))
	jA = *(*int32)(unsafe.Add(a, uint32(O+16)))
	cj = jz
	ck = ci
	cl = jA
	goto B
cV:
	m.StepsLeft = b - 1
	jC = Fn3271(m, cn, a9, cm, b6, b7, b8, b9, ca)
	a = m.M
	b = m.StepsLeft
	d2 = 1
	jD = m.G1
	if jD == d2 {
		d4 = a9
		d5 = cm
		d6 = cn
		d7 = d2
		goto A
	}
	d3 = jC
	goto cW
cX:
	m.G0 = G + 16
	d8 = d3
	goto z
aA:
	switch Y + 1 {
	case 0:
		goto c2
	case 1:
		ay = f
		P = Y
		J = aG
		goto c
	default:
	}
	jQ = base.B2i32(Y != 1)
	if Y != 1 {
		s = f
		B = jQ
		D = aG
		goto b
	}
	bp = *(*int64)(unsafe.Add(a, uint32(T)+8))
	ea = base.B2i32(4611686018427387903 < uint64(bp))
	if 4611686018427387903 < uint64(bp) {
		s = f
		B = ea
		D = bp
		goto b
	}
	eI = 1
	ay = f
	P = ea
	J = bp<<(uint(eI)%64) | eI
	goto c
c2:
	bo = *(*int64)(unsafe.Add(a, uint32(T)+8))
	d9 = base.B2i32(4611686018427387904 < uint64(bo))
	if 4611686018427387904 < uint64(bo) {
		s = f
		B = d9
		D = bo
		goto b
	}
	eH = 1
	ay = f
	P = d9
	J = eH - bo<<(uint(eH)%64)
	goto c
aB:
	eJ = D
	goto aC
aD:
	ba = ay
	goto aE
aF:
	if ba != 0 {
		en = ba
		cH = J
		goto aJ
	}
	bq = J >> 1
	eb = base.B2i32(2147483647 < uint64(bq+1073741824))
	if eb != 0 {
		co = eb
		aH = bq
		goto aG
	}
	ec = 1
	az = base.I32_wrap_i64(bq)<<(uint(ec)%32) | ec
	aI = bq
	goto q
aH:
	ed = 0
	jV = m.G1
	if jV == 2 {
		goto c3
	}
	R = aH
	ee = ed
	eK = 0
c4:
	j1 = m.G1
	if j1 == 2 {
		goto c5
	}
	ef = ed
c6:
	j8 = m.G1
	if j8 == 0 {
		goto c7
	}
	bb = ee
	K = eK
c8:
	ka = m.G1
	eh = 0
	if base.B2i32(ka == eh)|base.B2i32(ef == eh) != 0 {
		goto c9
	}
	C = bb
da:
	kd = m.G1
	if kd == 0 {
		goto db
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	kp = m.G1
	if kp == 1 {
		h = co
		i = P
		j = o
		k = e
		n = aH
		l = 8
		goto a
	}
	cs = cr
	goto aI
c3:
	jW = m.G2
	jX = m.G2
	jY = *(*int32)(unsafe.Add(a, uint32(jX)))
	*(*int32)(unsafe.Add(a, uint32(jW))) = jY - 20
	jZ = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(jZ)))
	lA = *(*int64)(unsafe.Add(a, uint32(cp)))
	lB = *(*int64)(unsafe.Add(a, uint32(cp)+12))
	j0 = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	R = lA
	ee = j0
	eK = lB
	goto c4
dc:
	kg = m.G2
	kh = *(*int32)(unsafe.Add(a, uint32(kg)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = 0
	ki = m.G2
	kj = m.G2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kk + 4
	kl = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(kl)))
	*(*int64)(unsafe.Add(a, uint32(cq))) = R
	*(*int32)(unsafe.Add(a, uint32(cq)+8)) = bb
	*(*int64)(unsafe.Add(a, uint32(cq)+12)) = K
	km = m.G2
	kn = m.G2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	*(*int32)(unsafe.Add(a, uint32(km))) = ko + 20
	cr = 0
	goto l
c5:
	j2 = m.G2
	j3 = m.G2
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j4 - 4
	j5 = m.G2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	ef = j7
	goto c6
c7:
	if !(uint64(R+1073741824) <= 2147483647) {
		eL = R >> 63
		j9 = *(*int32)(unsafe.Add(a, _consts[31]))
		bb = j9
		K = eL ^ R - eL
		goto c8
	}
	eg = 1
	cr = base.I32_wrap_i64(R)<<(uint(eg)%32) | eg
	goto l
c9:
	ei = 1
	m.StepsLeft = b - 1
	kb = Fn3251(m, bb, 2, ei)
	a = m.M
	b = m.StepsLeft
	kc = m.G1
	if kc == ei {
		goto dc
	}
	C = kb
	goto da
db:
	ej = *(*int32)(unsafe.Add(a, uint32(C)))
	if ej&16384 != 0 {
		goto dd
	}
	ke = *(*int32)(unsafe.Add(a, uint32(C+16)))
	*(*int64)(unsafe.Add(a, uint32(ke))) = K
	if 4294967296 <= uint64(K) {
		goto de
	}
	em = base.B2i32(base.I32_wrap_i64(K) != 0)
df:
	*(*int32)(unsafe.Add(a, uint32(C+12))) = em
dg:
	if R < 0 {
		goto dh
	}
di:
	cr = C
	goto l
dd:
	*(*int64)(unsafe.Add(a, uint32(C+12))) = K
	if base.I32_wrap_i64(K) != 0 {
		goto dj
	}
	ek = 0
dk:
	if 4294967296 <= uint64(K) {
		goto dl
	}
	el = ek
dm:
	*(*int32)(unsafe.Add(a, uint32(C))) = ej&-16744449 | el
	goto dg
dj:
	ek = 32768
	goto dk
dl:
	el = 65536
	goto dm
de:
	em = 2
	goto df
dh:
	kf = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = kf & -8193
	goto di
aK:
	eo = en
	goto aL
aM:
	bc = 0
	kt = m.G1
	if kt == 2 {
		goto dn
	}
	g = az
	Z = e
	ep = bc
	be = bc
do:
	kC = m.G1
	if kC == 2 {
		goto dp
	}
	bf = bc
dq:
	kJ = m.G1
	if kJ == 0 {
		goto dr
	}
	ct = bc
	aA = ep
ds:
	kL = m.G1
	if kL == 0 {
		goto dt
	}
	et = ct
	aa = be
du:
	kM = m.G1
	if kM == 0 {
		goto dv
	}
dw:
	kO = m.G1
	eu = 0
	if base.B2i32(kO == eu)|base.B2i32(bf == eu) != 0 {
		goto dx
	}
	cw = aa
dy:
	kR = m.G1
	if kR == 0 {
		bh = g
		aE = cw
		goto m
	}
	aD = cw
n:
	kS = m.G1
	if kS == 0 {
		goto dz
	}
dA:
	kT = m.G1
	if base.B2i32(kT == 0)|base.B2i32(bf == 1) != 0 {
		goto dB
	}
	ev = aD
dC:
	bh = g
	aE = ev
m:
	kW = m.G1
	if kW == 0 {
		goto dD
	}
	ew = bh
	ex = aE
dE:
	kX = m.G1
	if base.B2i32(kX == 0)|base.B2i32(bf == 2) != 0 {
		goto dF
	}
dG:
	kZ = m.G1
	if kZ == 0 {
		goto dH
	}
	base.Wasm_trap_unreachable()
	for {
	}
C:
	k9 = m.G1
	if k9 == 1 {
		h = az
		i = P
		j = o
		k = e
		n = aI
		l = 9
		goto a
	}
	bj = ey
	goto aN
dn:
	ku = m.G2
	kv = m.G2
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kw - 16
	kx = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(kx)))
	ky = *(*int32)(unsafe.Add(a, uint32(bd)))
	kz = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	kA = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	kB = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	g = ky
	Z = kz
	ep = kB
	be = kA
	goto do
o:
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	*(*int32)(unsafe.Add(a, uint32(k1))) = cA
	k2 = m.G2
	k3 = m.G2
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	*(*int32)(unsafe.Add(a, uint32(k2))) = k4 + 4
	k5 = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(k5)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = cy
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(bi)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = aA
	k6 = m.G2
	k7 = m.G2
	k8 = *(*int32)(unsafe.Add(a, uint32(k7)))
	*(*int32)(unsafe.Add(a, uint32(k6))) = k8 + 16
	ey = 0
	goto C
dp:
	kD = m.G2
	kE = m.G2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	*(*int32)(unsafe.Add(a, uint32(kD))) = kF - 4
	kG = m.G2
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)))
	bf = kI
	goto dq
dr:
	kK = m.G0
	eq = kK - 16
	m.G0 = eq
	ct = base.B2i32(Z&1 == 0)
	aA = eq
	goto ds
dt:
	if ct != 0 {
		es = be
		goto D
	}
	aB = Z >> 1
	if aB == 0 {
		ew = g
		ex = be
		goto dE
	}
	cu = 1
	if g&cu == 0 {
		es = cu
		goto D
	}
	cv = g >> 1
	if base.B2i32(cv == -1073741824)&base.B2i32(aB == -1) != 0 {
		bh = cv
		aE = cu
		goto m
	}
	aC = base.I32_rem_s(cv, aB)
	if 0 < aB {
		goto dI
	}
	if aC <= 0 {
		bg = aC
		goto E
	}
dJ:
	bg = aC + aB
E:
	er = 1
	bh = bg
	aE = bg<<(uint(er)%32) | er
	goto m
D:
	et = base.B2i32(g == 0)
	aa = es
	goto du
dI:
	if aC < 0 {
		goto dJ
	}
	bg = aC
	goto E
dv:
	if et != 0 {
		aD = aa
		goto n
	}
	if g&3 != 0 {
		aD = aa
		goto n
	}
	kN = *(*int32)(unsafe.Add(a, uint32(g)))
	if kN&31 != 10 {
		aD = aa
		goto n
	}
	goto dw
dx:
	m.StepsLeft = b - 1
	kP = Fn3321(m, g, Z)
	a = m.M
	b = m.StepsLeft
	kQ = m.G1
	if kQ == 1 {
		cy = g
		cz = aa
		cA = 0
		goto o
	}
	cw = kP
	goto dy
dz:
	*(*int32)(unsafe.Add(a, uint32(aA))) = Z
	goto dA
dB:
	cx = 1
	m.StepsLeft = b - 1
	kU = Fn8624(m, g, 37, cx, aA)
	a = m.M
	b = m.StepsLeft
	kV = m.G1
	if kV == cx {
		cy = g
		cz = aD
		cA = cx
		goto o
	}
	ev = kU
	goto dC
dD:
	m.G0 = aA + 16
	ey = aE
	goto C
dF:
	m.StepsLeft = b - 1
	Fn5875(m)
	a = m.M
	b = m.StepsLeft
	kY = m.G1
	if kY == 1 {
		cy = ew
		cz = ex
		cA = 2
		goto o
	}
	goto dG
dH:
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	lb = *(*int32)(unsafe.Add(a, _consts[78]))
	bk = lb
	goto aP
aQ:
	m.StepsLeft = b - 1
	ld = Fn8296(m, bk, o, bj, -1)
	a = m.M
	b = m.StepsLeft
	le = m.G1
	if le == 1 {
		h = bj
		i = bk
		j = o
		k = e
		n = aI
		l = 10
		goto a
	}
	cB = ld
	goto aR
aS:
	m.G0 = T + 16
	m.StepsLeft = b
	return cB
aU:
	ez = 1
	m.StepsLeft = b - 1
	Fn8600(m, bl, 0, ez)
	a = m.M
	b = m.StepsLeft
	lh = m.G1
	if lh == ez {
		h = bl
		i = cC
		j = cD
		k = cE
		n = cI
		l = 11
		goto a
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	lk = *(*int32)(unsafe.Add(a, _consts[52]))
	cF = lk
	goto aZ
a0:
	m.StepsLeft = b - 1
	Fn3992(m, cF, 16845176, 0)
	a = m.M
	b = m.StepsLeft
	lm = m.G1
	if lm == 1 {
		h = cF
		i = eB
		j = eC
		k = eD
		n = eM
		l = 12
		goto a
	}
	goto a1
a2:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, dG, dH, dI, dJ, dK, p, dL, dM, dN, dO, dP, dQ, dR, y, o int32
	var n, S, bI, bJ, aq, dS, dT, dU, dV, dW, dX, dY, e, dZ, d0, bK int32
	var T, r, d1, bL, ar, d2, bM, U, d3, d4, d5, d6, d7, as, d8, d9 int32
	var ea, V, at, bN, eb, ec, ed, ee, ef, eg, eh, bO, ei, ej, au, ek int32
	var bP, bQ, el, em, bR, en, eo, ep, eq, er, es, et, av, eu, ev, ew int32
	var bS, ex, c, ey, ez, eA, d, f, eB, bT, aw, eC, bU, eD, eE, eF int32
	var eG, eH, ax, eI, eJ, eK, ay, z, az, eL, eM, eN, eO, eP, eQ, eR int32
	var aA, eS, eT, W, eU, bV, bW, eV, eW, X, eX, eY, aB, eZ, e0, bX int32
	var e1, bY, e2, bZ, b0, b1, e3, e4, e5, e6, e7, e8, aC, e9, fa, fb int32
	var b2, b3, fc, aD, fd, A, fe, b4, ff, b5, fg, fh, fi, fj, fk, aE int32
	var fl, fm, fn, aF, B, aG, fo, fp, fq, fr, fs, ft, fu, aH, fv, fw int32
	var Y, fx, b6, b7, fy, fz, Z, fA, fB, aI, fC, fD, b8, fE, b9, fF int32
	var ca, cb, cc, fG, fH, fI, fJ, fK, fL, aJ, fM, fN, fO, cd, fP, aK int32
	var fQ, aa, fR, fS, ce, fT, fU, fV, fW, fX, ab, fY, fZ, f0, f1, aL int32
	var aM, C, cf, f2, f3, f4, f5, f6, f7, f8, cg, f9, ga, aN, aO, gb int32
	var ch, gc, gd, ci, ge, gf, gg, gh, gi, gj, gk, ac, gl, gm, gn, cj int32
	var gp, ck, aP, gq, gr, aQ, gs, gt, gu, aR, gv, cl, gw, aS, aT, gx int32
	var gy, gz, cm, gA, aU, gB, D, E, gC, cn, gD, co, gE, gF, gG, gH int32
	var gI, aV, gJ, gK, gL, aW, F, aX, gM, gN, gO, gP, gQ, gR, gS, aY int32
	var gT, gU, ad, gV, cp, cq, gW, gX, ae, gY, gZ, aZ, g0, g1, cr, g2 int32
	var cs, g3, ct, cu, cv, g4, g5, g6, g7, g8, g9, a0, ha, hb, hc, cw int32
	var hd, a1, he, hf, hg, cx, hh, cy, cz, s, hi, hj, G, cA, hk, cB int32
	var hl, hm, hn, ho, hp, a2, hq, hr, hs, a3, H, a4, ht, hu, hv, hw int32
	var hx, hy, hz, a5, hA, hB, af, hC, cC, cD, hD, hE, ag, hF, hG, a6 int32
	var hH, hI, cE, hJ, cF, hK, cG, cH, cI, hL, hM, hN, hO, hP, hQ, a7 int32
	var hR, hS, hT, cJ, hU, a8, hV, hW, hX, cK, hY, cL, cM, t, hZ, h0 int32
	var I, cN, h1, cO, h2, h3, h4, h5, h6, a9, h7, h8, h9, ba, J, bb int32
	var ia, ib, ic, id, ie, ig, ih, bc, ii, ij, ah, ik, cP, cQ, il, im int32
	var ai, in, io, bd, ip, iq, cR, ir, cS, is, cT, cU, cV, it, iu, iv int32
	var iw, ix, iy, be, iz, iA, iB, cW, iC, bf, iD, iE, iF, cX, iG, cY int32
	var cZ, u, iH, iI, K, c0, iJ, c1, iK, iL, iM, iN, iO, bg, iP, iQ int32
	var iR, bh, L, bi, iS, iT, iU, iV, iW, iX, iY, bj, iZ, i0, aj, i1 int32
	var c2, c3, i2, i3, ak, i4, i5, bk, i6, i7, c4, i8, c5, i9, c6, c7 int32
	var c8, ja, jb, jc, jd, je, jf, bl, jg, jh, ji, c9, jj, bm, jk, jl int32
	var jm, da, jn, db, dc, v, jo, jp, N, dd, jq, de, jr, js, jt, ju int32
	var jv, bn, jw, jx, jy, bo, O, bp, jz, jA, jB, jC, jD, jE, jF, bq int32
	var jG, jH, al, jI, df, dg, jJ, jK, am, jL, jM, br, jN, jO, dh, jP int32
	var di, jQ, dj, dk, dl, jR, jS, jT, jU, jV, jW, bs, jX, jY, jZ, dm int32
	var j0, bt, j1, j2, j3, dn, j4, do, w, x, j5, j6, dp, dq, j7, dr int32
	var j8, j9, ka, kb, kc, bu, kd, ke, kf, bv, P, bw, kg, kh, ki, kj int32
	var kk, kl, km, bx, kn, ko, an, kp, ds, dt, kq, kr, by, ks, kt, bz int32
	var ku, kv, du, kw, kx, dv, dw, dx, ky, kz, kA, kB, kC, kD, bA, kE int32
	var kF, kG, kH, kI, kJ, kK, kL, dy, ao, kM, kN, dz, kO, kP, kQ, kR int32
	var kS, bB, kT, kU, kV, bC, Q, bD, kW, kX, kY, kZ, k0, k1, k2, bE int32
	var k3, k4, ap, k5, dA, dB, k6, k7, bF, k8, k9, bG, la, lb, dC, lc int32
	var ld, dD, dE, dF, le, lf, lg, lh, li, lj, bH, lk, ll, lm, ln, lo int32
	var lp, lq, lr, g, h, i, j, k, l, ls, lt, lu, lv, lw, lx, q int32
	var ly, lz, lA int32
	_, _, _, _ = kv, kJ, lb, lp
	R = 0
	dG = m.G1
	if dG == 2 {
		goto y
	}
	y = l0
	o = l1
	n = l2
	S = l3
	bI = R
	bJ = R
	aq = R
z:
	dS = m.G1
	if dS == 2 {
		goto A
	}
	e = R
B:
	dZ = m.G1
	if dZ == 0 {
		goto C
	}
	T = bI
	r = bJ
D:
	d1 = m.G1
	if T != 0 {
		goto E
	}
	bL = 1
F:
	ar = 0
	d2 = m.G1
	if base.B2i32(d2 == ar)|base.B2i32(e == ar) != 0 {
		goto G
	}
	bM = ar
H:
	if bM != 0 {
		goto I
	}
	c = S
J:
	ey = m.G1
	if ey == 0 {
		goto K
	}
	d = T
	f = aq
L:
	eB = m.G1
	if eB == 0 {
		goto M
	}
	aw = y
N:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(e == 1) != 0 {
		goto O
	}
	aD = aw
P:
	fd = m.G1
	if fd == 0 {
		aP = aD
		goto c
	}
	A = aD
Q:
	fe = m.G1
	if d != 0 {
		goto R
	}
	b4 = 1
S:
	if b4 != 0 {
		goto T
	}
	aa = A
U:
	fR = m.G1
	if fR == 0 {
		goto V
	}
W:
	fS = m.G1
	if base.B2i32(fS == 0)|base.B2i32(e == 3) != 0 {
		goto X
	}
	ck = aa
Y:
	aP = ck
c:
	gq = m.G1
	if gq == 0 {
		goto Z
	}
	aQ = aP
aa:
	gs = m.G1
	if base.B2i32(gs == 0)|base.B2i32(e == 4) != 0 {
		goto ab
	}
	aR = aQ
ac:
	gv = m.G1
	if gv == 0 {
		aU = aR
		goto d
	}
	cl = aR
ad:
	gw = m.G1
	if gw == 0 {
		goto ae
	}
	aT = cl
af:
	gx = m.G1
	if base.B2i32(gx == 0)|base.B2i32(e == 5) != 0 {
		goto ag
	}
	cm = aT
ah:
	gA = m.G1
	if gA == 0 {
		goto b
	}
	aU = cm
d:
	gB = m.G1
	if gB == 0 {
		goto ai
	}
	D = aU
	E = o
aj:
	gC = m.G1
	if D != 0 {
		goto ak
	}
	cn = 1
al:
	if cn != 0 {
		goto am
	}
	cz = D
	s = E
an:
	hi = m.G1
	hj = m.G1
	if hj != 0 {
		goto ao
	}
	G = base.B2i32(n&4096 == 0)
ap:
	if G != 0 {
		goto aq
	}
	cA = 1
ar:
	if cA != 0 {
		goto as
	}
	cM = G
	t = s
at:
	hZ = m.G1
	h0 = m.G1
	if h0 != 0 {
		goto au
	}
	I = base.B2i32(n&8192 == 0)
av:
	if I != 0 {
		goto aw
	}
	cN = 1
ax:
	if cN != 0 {
		goto ay
	}
	cZ = I
	u = t
az:
	iH = m.G1
	iI = m.G1
	if iI != 0 {
		goto aA
	}
	K = base.B2i32(n&16384 == 0)
aB:
	if K != 0 {
		goto aC
	}
	c0 = 1
aD:
	if c0 != 0 {
		goto aE
	}
	dc = K
	v = u
aF:
	jo = m.G1
	jp = m.G1
	if jp != 0 {
		goto aG
	}
	N = base.B2i32(n&32768 == 0)
aH:
	if N != 0 {
		goto aI
	}
	dd = 1
aJ:
	if dd != 0 {
		goto aK
	}
	w = N
	x = v
aL:
	j5 = m.G1
	j6 = m.G1
	if j6 != 0 {
		goto aM
	}
	dp = base.B2i32(n&65536 == 0)
aN:
	if dp != 0 {
		goto aO
	}
	dq = 1
aP:
	if dq != 0 {
		goto aQ
	}
	ao = x
aR:
	kM = m.G1
	if kM|n&1048576 == 0 {
		goto b
	}
	kN = m.G1
	if base.B2i32(kN == 0)|base.B2i32(e == 18) != 0 {
		goto aS
	}
aT:
	lo = m.G1
	if base.B2i32(lo == 0)|base.B2i32(e == 19) != 0 {
		goto aU
	}
b:
	lr = m.G1
	if lr == 0 {
		goto aV
	}
aW:
	m.StepsLeft = b
	return
y:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 28
	dK = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(p)))
	dM = *(*int32)(unsafe.Add(a, uint32(p)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(p)+16))
	dP = *(*int32)(unsafe.Add(a, uint32(p)+20))
	dQ = *(*int32)(unsafe.Add(a, uint32(p)+24))
	dR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	y = dL
	o = dR
	n = dM
	S = dN
	bI = dO
	bJ = dP
	aq = dQ
	goto z
a:
	ls = m.G2
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	*(*int32)(unsafe.Add(a, uint32(lt))) = l
	lu = m.G2
	lv = m.G2
	lw = *(*int32)(unsafe.Add(a, uint32(lv)))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lw + 4
	lx = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(lx)))
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = k
	ly = m.G2
	lz = m.G2
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lA + 28
	m.StepsLeft = b
	return
A:
	dT = m.G2
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dV - 4
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	e = dY
	goto B
C:
	d0 = m.G0
	bK = d0 - 16
	m.G0 = bK
	T = base.B2i32(S != 2)
	r = bK
	goto D
E:
	bL = d1
	goto F
G:
	bM = bL
	goto H
I:
	U = 0
	d3 = m.G1
	if d3 == 2 {
		goto aX
	}
	V = U
	at = U
	bN = U
aY:
	eb = m.G1
	if eb == 2 {
		goto aZ
	}
	bO = U
a0:
	ei = m.G1
	if ei == 0 {
		goto a1
	}
	au = bN
a2:
	ek = m.G1
	bP = 0
	if base.B2i32(ek == bP)|base.B2i32(bO == bP) != 0 {
		goto a3
	}
	bR = V
a4:
	en = m.G1
	if en == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ex = m.G1
	if ex == 1 {
		g = y
		h = o
		i = S
		j = T
		k = aq
		l = 0
		goto a
	}
	c = bS
	goto J
aX:
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 - 12
	d7 = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = *(*int32)(unsafe.Add(a, uint32(as)))
	d9 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	ea = *(*int32)(unsafe.Add(a, uint32(as)+8))
	V = d8
	at = d9
	bN = ea
	goto aY
a6:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = bQ
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(av))) = V
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 12
	bS = 0
	goto e
aZ:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 4
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	bO = eh
	goto a0
a1:
	ej = *(*int32)(unsafe.Add(a, _consts[9]))
	au = ej
	goto a2
a3:
	bQ = 0
	m.StepsLeft = b - 1
	el = Fn7551(m, au, V, at, bQ)
	a = m.M
	b = m.StepsLeft
	em = m.G1
	if em == 1 {
		goto a6
	}
	bR = el
	goto a4
a5:
	bS = bR
	goto e
K:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	d = eA
	f = ez
	goto L
M:
	if f != 0 {
		A = y
		goto Q
	}
	bT = base.B2i32(d == 0)
	if d == 0 {
		cl = bT
		goto ad
	}
	aw = bT
	goto N
O:
	bU = 0
	eD = m.G1
	if eD == 2 {
		goto a7
	}
	ay = c
	z = o
	az = bU
a8:
	eL = m.G1
	if eL == 2 {
		goto a9
	}
	aA = bU
ba:
	eS = m.G1
	if eS == 0 {
		goto bb
	}
	W = ay
bc:
	eU = m.G1
	bV = 0
	if base.B2i32(eU == bV)|base.B2i32(aA == bV) != 0 {
		goto bd
	}
be:
	eW = m.G1
	if eW == 0 {
		goto bf
	}
	X = W
bg:
	eX = m.G1
	if eX == 0 {
		goto bh
	}
	aB = az
bi:
	eZ = m.G1
	if base.B2i32(eZ == 0)|base.B2i32(aA == 1) != 0 {
		goto bj
	}
	bY = X
bk:
	e2 = m.G1
	if e2 == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b3 = 1
	fc = m.G1
	if fc == b3 {
		g = aw
		h = o
		i = c
		j = d
		k = f
		l = b3
		goto a
	}
	aD = b2
	goto P
a7:
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG - 12
	eH = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(eH)))
	eI = *(*int32)(unsafe.Add(a, uint32(ax)))
	eJ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	eK = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	ay = eI
	z = eJ
	az = eK
	goto a8
g:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = b1
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = b0
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 12
	b2 = 0
	goto f
a9:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 4
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	aA = eR
	goto ba
bb:
	if z != 0 {
		X = ay
		goto bg
	}
	eT = *(*int32)(unsafe.Add(a, _consts[52]))
	W = eT
	goto bc
bd:
	bW = 0
	m.StepsLeft = b - 1
	Fn3992(m, W, 16845264, bW)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		bZ = W
		b0 = az
		b1 = bW
		goto g
	}
	goto be
bf:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	m.StepsLeft = b - 1
	eY = Fn9839(m, z)
	a = m.M
	b = m.StepsLeft
	aB = eY
	goto bi
bj:
	m.StepsLeft = b - 1
	e0 = Fn7564(m, X, z, aB)
	a = m.M
	b = m.StepsLeft
	bX = 1
	e1 = m.G1
	if e1 == bX {
		bZ = X
		b0 = aB
		b1 = bX
		goto g
	}
	bY = e0
	goto bk
bl:
	b2 = bY
	goto f
R:
	b4 = fe
	goto S
T:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(e == 2) != 0 {
		goto bm
	}
	aK = A
bn:
	fQ = m.G1
	if fQ == 0 {
		aP = aK
		goto c
	}
	aa = aK
	goto U
bm:
	b5 = 0
	fg = m.G1
	if fg == 2 {
		goto bo
	}
	aF = c
	B = A
	aG = b5
bp:
	fo = m.G1
	if fo == 2 {
		goto bq
	}
	aH = b5
br:
	fv = m.G1
	if fv == 0 {
		goto bs
	}
	Y = aF
bt:
	fx = m.G1
	b6 = 0
	if base.B2i32(fx == b6)|base.B2i32(aH == b6) != 0 {
		goto bu
	}
bv:
	fz = m.G1
	if fz == 0 {
		goto bw
	}
	Z = Y
bx:
	fA = m.G1
	if fA == 0 {
		goto by
	}
	aI = aG
bz:
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(aH == 1) != 0 {
		goto bA
	}
	b9 = Z
bB:
	fF = m.G1
	if fF == 0 {
		goto bC
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fP = m.G1
	if fP == 1 {
		g = A
		h = o
		i = c
		j = d
		k = f
		l = 2
		goto a
	}
	aK = cd
	goto bn
bo:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 12
	fk = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(aE)))
	fm = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	fn = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = fl
	B = fm
	aG = fn
	goto bp
i:
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = cc
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 4
	fL = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ca
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = cb
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 12
	cd = 0
	goto h
bq:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	aH = fu
	goto br
bs:
	if B != 0 {
		Z = aF
		goto bx
	}
	fw = *(*int32)(unsafe.Add(a, _consts[52]))
	Y = fw
	goto bt
bu:
	b7 = 0
	m.StepsLeft = b - 1
	Fn3992(m, Y, 16845264, b7)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		ca = Y
		cb = aG
		cc = b7
		goto i
	}
	goto bv
bw:
	base.Wasm_trap_unreachable()
	for {
	}
by:
	m.StepsLeft = b - 1
	fB = Fn9839(m, B)
	a = m.M
	b = m.StepsLeft
	aI = fB
	goto bz
bA:
	m.StepsLeft = b - 1
	fD = Fn7564(m, Z, B, aI)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	fE = m.G1
	if fE == b8 {
		ca = Z
		cb = aI
		cc = b8
		goto i
	}
	b9 = fD
	goto bB
bC:
	cd = b9
	goto h
V:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(r))) = aa
	goto W
X:
	ce = 0
	fT = m.G1
	if fT == 2 {
		goto bD
	}
	aL = c
	aM = 16813471
	C = r
	cf = ce
bE:
	f2 = m.G1
	if f2 == 2 {
		goto bF
	}
	cg = ce
bG:
	f9 = m.G1
	if f9 == 0 {
		goto bH
	}
	aO = cf
bI:
	gb = m.G1
	ch = 0
	if base.B2i32(gb == ch)|base.B2i32(cg == ch) != 0 {
		goto bJ
	}
	ci = C
bK:
	ge = m.G1
	if ge == 0 {
		goto bL
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gp = m.G1
	if gp == 1 {
		g = aa
		h = o
		i = c
		j = d
		k = f
		l = 3
		goto a
	}
	ck = cj
	goto Y
bD:
	fU = m.G2
	fV = m.G2
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fW - 16
	fX = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fX)))
	fY = *(*int32)(unsafe.Add(a, uint32(ab)))
	fZ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	f0 = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	aL = fY
	aM = fZ
	C = f0
	cf = f1
	goto bE
bM:
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(gg))) = 0
	gh = m.G2
	gi = m.G2
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(gh))) = gj + 4
	gk = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(gk)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aL
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aO
	gl = m.G2
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gl))) = gn + 16
	cj = 0
	goto j
bF:
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 - 4
	f6 = m.G2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	cg = f8
	goto bG
bH:
	ga = m.G0
	aN = ga - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = C
	aO = aN
	goto bI
bJ:
	m.StepsLeft = b - 1
	gc = Fn7439(m, aL, aM, C)
	a = m.M
	b = m.StepsLeft
	gd = m.G1
	if gd == 1 {
		goto bM
	}
	ci = gc
	goto bK
bL:
	m.G0 = aO + 16
	cj = ci
	goto j
Z:
	gr = base.B2i32(n&1179392 == 0)
	if n&1179392 == 0 {
		goto b
	}
	aQ = gr
	goto aa
ab:
	m.StepsLeft = b - 1
	gt = Fn7564(m, c, 16986714, 6)
	a = m.M
	b = m.StepsLeft
	gu = m.G1
	if gu == 1 {
		g = aQ
		h = o
		i = c
		j = d
		k = f
		l = 4
		goto a
	}
	aR = gt
	goto ac
ae:
	aS = n & 1179392
	if aS != 0 {
		aU = aS
		goto d
	}
	aT = aS
	goto af
ag:
	m.StepsLeft = b - 1
	gy = Fn7564(m, c, 16843455, 13)
	a = m.M
	b = m.StepsLeft
	gz = m.G1
	if gz == 1 {
		g = aT
		h = o
		i = c
		j = d
		k = f
		l = 5
		goto a
	}
	cm = gy
	goto ah
ai:
	D = base.B2i32(n&256 == 0)
	E = 17012825
	goto aj
ak:
	cn = gC
	goto al
am:
	gD = m.G1
	if base.B2i32(gD == 0)|base.B2i32(e == 6) != 0 {
		goto bN
	}
	a1 = D
bO:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(e == 7) != 0 {
		goto bP
	}
	cx = a1
bQ:
	hh = m.G1
	if hh != 0 {
		goto bR
	}
	cy = 16957665
bS:
	cz = cx
	s = cy
	goto an
bN:
	co = 0
	gE = m.G1
	if gE == 2 {
		goto bT
	}
	aW = c
	F = 17012825
	aX = co
bU:
	gM = m.G1
	if gM == 2 {
		goto bV
	}
	aY = co
bW:
	gT = m.G1
	if gT == 0 {
		goto bX
	}
	ad = aW
bY:
	gV = m.G1
	cp = 0
	if base.B2i32(gV == cp)|base.B2i32(aY == cp) != 0 {
		goto bZ
	}
b0:
	gX = m.G1
	if gX == 0 {
		goto b1
	}
	ae = ad
b2:
	gY = m.G1
	if gY == 0 {
		goto b3
	}
	aZ = aX
b4:
	g0 = m.G1
	if base.B2i32(g0 == 0)|base.B2i32(aY == 1) != 0 {
		goto b5
	}
	cs = ae
b6:
	g3 = m.G1
	if g3 == 0 {
		goto b7
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	hd = m.G1
	if hd == 1 {
		g = D
		h = E
		i = c
		j = d
		k = f
		l = 6
		goto a
	}
	a1 = cw
	goto bO
bT:
	gF = m.G2
	gG = m.G2
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	*(*int32)(unsafe.Add(a, uint32(gF))) = gH - 12
	gI = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(gI)))
	gJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	gK = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	aW = gJ
	F = gK
	aX = gL
	goto bU
l:
	g4 = m.G2
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)))
	*(*int32)(unsafe.Add(a, uint32(g5))) = cv
	g6 = m.G2
	g7 = m.G2
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)))
	*(*int32)(unsafe.Add(a, uint32(g6))) = g8 + 4
	g9 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = ct
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = cu
	ha = m.G2
	hb = m.G2
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = hc + 12
	cw = 0
	goto k
bV:
	gN = m.G2
	gO = m.G2
	gP = *(*int32)(unsafe.Add(a, uint32(gO)))
	*(*int32)(unsafe.Add(a, uint32(gN))) = gP - 4
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gS = *(*int32)(unsafe.Add(a, uint32(gR)))
	aY = gS
	goto bW
bX:
	if F != 0 {
		ae = aW
		goto b2
	}
	gU = *(*int32)(unsafe.Add(a, _consts[52]))
	ad = gU
	goto bY
bZ:
	cq = 0
	m.StepsLeft = b - 1
	Fn3992(m, ad, 16845264, cq)
	a = m.M
	b = m.StepsLeft
	gW = m.G1
	if gW == 1 {
		ct = ad
		cu = aX
		cv = cq
		goto l
	}
	goto b0
b1:
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	m.StepsLeft = b - 1
	gZ = Fn9839(m, F)
	a = m.M
	b = m.StepsLeft
	aZ = gZ
	goto b4
b5:
	m.StepsLeft = b - 1
	g1 = Fn7564(m, ae, F, aZ)
	a = m.M
	b = m.StepsLeft
	cr = 1
	g2 = m.G1
	if g2 == cr {
		ct = ae
		cu = aZ
		cv = cr
		goto l
	}
	cs = g1
	goto b6
b7:
	cw = cs
	goto k
bP:
	m.StepsLeft = b - 1
	hf = Fn7564(m, c, 16876165, 17)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		g = a1
		h = E
		i = c
		j = d
		k = f
		l = 7
		goto a
	}
	cx = hf
	goto bQ
bR:
	cy = E
	goto bS
ao:
	G = cz
	goto ap
aq:
	cA = hi
	goto ar
as:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(e == 8) != 0 {
		goto b8
	}
	a8 = G
b9:
	hV = m.G1
	if base.B2i32(hV == 0)|base.B2i32(e == 9) != 0 {
		goto ca
	}
	cK = a8
cb:
	hY = m.G1
	if hY != 0 {
		goto cc
	}
	cL = 16957665
cd:
	cM = cK
	t = cL
	goto at
b8:
	cB = 0
	hl = m.G1
	if hl == 2 {
		goto ce
	}
	a3 = c
	H = s
	a4 = cB
cf:
	ht = m.G1
	if ht == 2 {
		goto cg
	}
	a5 = cB
ch:
	hA = m.G1
	if hA == 0 {
		goto ci
	}
	af = a3
cj:
	hC = m.G1
	cC = 0
	if base.B2i32(hC == cC)|base.B2i32(a5 == cC) != 0 {
		goto ck
	}
cl:
	hE = m.G1
	if hE == 0 {
		goto cm
	}
	ag = af
cn:
	hF = m.G1
	if hF == 0 {
		goto co
	}
	a6 = a4
cp:
	hH = m.G1
	if base.B2i32(hH == 0)|base.B2i32(a5 == 1) != 0 {
		goto cq
	}
	cF = ag
cr:
	hK = m.G1
	if hK == 0 {
		goto cs
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	hU = m.G1
	if hU == 1 {
		g = G
		h = s
		i = c
		j = d
		k = f
		l = 8
		goto a
	}
	a8 = cJ
	goto b9
ce:
	hm = m.G2
	hn = m.G2
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(hm))) = ho - 12
	hp = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = *(*int32)(unsafe.Add(a, uint32(a2)))
	hr = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	hs = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	a3 = hq
	H = hr
	a4 = hs
	goto cf
n:
	hL = m.G2
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	*(*int32)(unsafe.Add(a, uint32(hM))) = cI
	hN = m.G2
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hP + 4
	hQ = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(hQ)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = cG
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(a7)+8)) = cH
	hR = m.G2
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hT + 12
	cJ = 0
	goto m
cg:
	hu = m.G2
	hv = m.G2
	hw = *(*int32)(unsafe.Add(a, uint32(hv)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = hw - 4
	hx = m.G2
	hy = *(*int32)(unsafe.Add(a, uint32(hx)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	a5 = hz
	goto ch
ci:
	if H != 0 {
		ag = a3
		goto cn
	}
	hB = *(*int32)(unsafe.Add(a, _consts[52]))
	af = hB
	goto cj
ck:
	cD = 0
	m.StepsLeft = b - 1
	Fn3992(m, af, 16845264, cD)
	a = m.M
	b = m.StepsLeft
	hD = m.G1
	if hD == 1 {
		cG = af
		cH = a4
		cI = cD
		goto n
	}
	goto cl
cm:
	base.Wasm_trap_unreachable()
	for {
	}
co:
	m.StepsLeft = b - 1
	hG = Fn9839(m, H)
	a = m.M
	b = m.StepsLeft
	a6 = hG
	goto cp
cq:
	m.StepsLeft = b - 1
	hI = Fn7564(m, ag, H, a6)
	a = m.M
	b = m.StepsLeft
	cE = 1
	hJ = m.G1
	if hJ == cE {
		cG = ag
		cH = a6
		cI = cE
		goto n
	}
	cF = hI
	goto cr
cs:
	cJ = cF
	goto m
ca:
	m.StepsLeft = b - 1
	hW = Fn7564(m, c, 16876183, 12)
	a = m.M
	b = m.StepsLeft
	hX = m.G1
	if hX == 1 {
		g = a8
		h = s
		i = c
		j = d
		k = f
		l = 9
		goto a
	}
	cK = hW
	goto cb
cc:
	cL = s
	goto cd
au:
	I = cM
	goto av
aw:
	cN = hZ
	goto ax
ay:
	h1 = m.G1
	if base.B2i32(h1 == 0)|base.B2i32(e == 10) != 0 {
		goto ct
	}
	bf = I
cu:
	iD = m.G1
	if base.B2i32(iD == 0)|base.B2i32(e == 11) != 0 {
		goto cv
	}
	cX = bf
cw:
	iG = m.G1
	if iG != 0 {
		goto cx
	}
	cY = 16957665
cy:
	cZ = cX
	u = cY
	goto az
ct:
	cO = 0
	h2 = m.G1
	if h2 == 2 {
		goto cz
	}
	ba = c
	J = t
	bb = cO
cA:
	ia = m.G1
	if ia == 2 {
		goto cB
	}
	bc = cO
cC:
	ii = m.G1
	if ii == 0 {
		goto cD
	}
	ah = ba
cE:
	ik = m.G1
	cP = 0
	if base.B2i32(ik == cP)|base.B2i32(bc == cP) != 0 {
		goto cF
	}
cG:
	im = m.G1
	if im == 0 {
		goto cH
	}
	ai = ah
cI:
	in = m.G1
	if in == 0 {
		goto cJ
	}
	bd = bb
cK:
	ip = m.G1
	if base.B2i32(ip == 0)|base.B2i32(bc == 1) != 0 {
		goto cL
	}
	cS = ai
cM:
	is = m.G1
	if is == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iC = m.G1
	if iC == 1 {
		g = I
		h = t
		i = c
		j = d
		k = f
		l = 10
		goto a
	}
	bf = cW
	goto cu
cz:
	h3 = m.G2
	h4 = m.G2
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	*(*int32)(unsafe.Add(a, uint32(h3))) = h5 - 12
	h6 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	h8 = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	ba = h7
	J = h8
	bb = h9
	goto cA
p:
	it = m.G2
	iu = *(*int32)(unsafe.Add(a, uint32(it)))
	*(*int32)(unsafe.Add(a, uint32(iu))) = cV
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 4
	iy = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(iy)))
	*(*int32)(unsafe.Add(a, uint32(be))) = cT
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = cU
	iz = m.G2
	iA = m.G2
	iB = *(*int32)(unsafe.Add(a, uint32(iA)))
	*(*int32)(unsafe.Add(a, uint32(iz))) = iB + 12
	cW = 0
	goto o
cB:
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id - 4
	ie = m.G2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	bc = ih
	goto cC
cD:
	if J != 0 {
		ai = ba
		goto cI
	}
	ij = *(*int32)(unsafe.Add(a, _consts[52]))
	ah = ij
	goto cE
cF:
	cQ = 0
	m.StepsLeft = b - 1
	Fn3992(m, ah, 16845264, cQ)
	a = m.M
	b = m.StepsLeft
	il = m.G1
	if il == 1 {
		cT = ah
		cU = bb
		cV = cQ
		goto p
	}
	goto cG
cH:
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	m.StepsLeft = b - 1
	io = Fn9839(m, J)
	a = m.M
	b = m.StepsLeft
	bd = io
	goto cK
cL:
	m.StepsLeft = b - 1
	iq = Fn7564(m, ai, J, bd)
	a = m.M
	b = m.StepsLeft
	cR = 1
	ir = m.G1
	if ir == cR {
		cT = ai
		cU = bd
		cV = cR
		goto p
	}
	cS = iq
	goto cM
cN:
	cW = cS
	goto o
cv:
	m.StepsLeft = b - 1
	iE = Fn7564(m, c, 16876154, 10)
	a = m.M
	b = m.StepsLeft
	iF = m.G1
	if iF == 1 {
		g = bf
		h = t
		i = c
		j = d
		k = f
		l = 11
		goto a
	}
	cX = iE
	goto cw
cx:
	cY = t
	goto cy
aA:
	K = cZ
	goto aB
aC:
	c0 = iH
	goto aD
aE:
	iJ = m.G1
	if base.B2i32(iJ == 0)|base.B2i32(e == 12) != 0 {
		goto cO
	}
	bm = K
cP:
	jk = m.G1
	if base.B2i32(jk == 0)|base.B2i32(e == 13) != 0 {
		goto cQ
	}
	da = bm
cR:
	jn = m.G1
	if jn != 0 {
		goto cS
	}
	db = 16957665
cT:
	dc = da
	v = db
	goto aF
cO:
	c1 = 0
	iK = m.G1
	if iK == 2 {
		goto cU
	}
	bh = c
	L = u
	bi = c1
cV:
	iS = m.G1
	if iS == 2 {
		goto cW
	}
	bj = c1
cX:
	iZ = m.G1
	if iZ == 0 {
		goto cY
	}
	aj = bh
cZ:
	i1 = m.G1
	c2 = 0
	if base.B2i32(i1 == c2)|base.B2i32(bj == c2) != 0 {
		goto c0
	}
c1:
	i3 = m.G1
	if i3 == 0 {
		goto c2
	}
	ak = aj
c3:
	i4 = m.G1
	if i4 == 0 {
		goto c4
	}
	bk = bi
c5:
	i6 = m.G1
	if base.B2i32(i6 == 0)|base.B2i32(bj == 1) != 0 {
		goto c6
	}
	c5 = ak
c7:
	i9 = m.G1
	if i9 == 0 {
		goto c8
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	jj = m.G1
	if jj == 1 {
		g = K
		h = u
		i = c
		j = d
		k = f
		l = 12
		goto a
	}
	bm = c9
	goto cP
cU:
	iL = m.G2
	iM = m.G2
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(iL))) = iN - 12
	iO = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = *(*int32)(unsafe.Add(a, uint32(bg)))
	iQ = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	iR = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	bh = iP
	L = iQ
	bi = iR
	goto cV
r:
	ja = m.G2
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	*(*int32)(unsafe.Add(a, uint32(jb))) = c8
	jc = m.G2
	jd = m.G2
	je = *(*int32)(unsafe.Add(a, uint32(jd)))
	*(*int32)(unsafe.Add(a, uint32(jc))) = je + 4
	jf = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(jf)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = c6
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(bl)+8)) = c7
	jg = m.G2
	jh = m.G2
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	*(*int32)(unsafe.Add(a, uint32(jg))) = ji + 12
	c9 = 0
	goto q
cW:
	iT = m.G2
	iU = m.G2
	iV = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iV - 4
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	bj = iY
	goto cX
cY:
	if L != 0 {
		ak = bh
		goto c3
	}
	i0 = *(*int32)(unsafe.Add(a, _consts[52]))
	aj = i0
	goto cZ
c0:
	c3 = 0
	m.StepsLeft = b - 1
	Fn3992(m, aj, 16845264, c3)
	a = m.M
	b = m.StepsLeft
	i2 = m.G1
	if i2 == 1 {
		c6 = aj
		c7 = bi
		c8 = c3
		goto r
	}
	goto c1
c2:
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	m.StepsLeft = b - 1
	i5 = Fn9839(m, L)
	a = m.M
	b = m.StepsLeft
	bk = i5
	goto c5
c6:
	m.StepsLeft = b - 1
	i7 = Fn7564(m, ak, L, bk)
	a = m.M
	b = m.StepsLeft
	c4 = 1
	i8 = m.G1
	if i8 == c4 {
		c6 = ak
		c7 = bk
		c8 = c4
		goto r
	}
	c5 = i7
	goto c7
c8:
	c9 = c5
	goto q
cQ:
	m.StepsLeft = b - 1
	jl = Fn7564(m, c, 16876185, 10)
	a = m.M
	b = m.StepsLeft
	jm = m.G1
	if jm == 1 {
		g = bm
		h = u
		i = c
		j = d
		k = f
		l = 13
		goto a
	}
	da = jl
	goto cR
cS:
	db = u
	goto cT
aG:
	N = dc
	goto aH
aI:
	dd = jo
	goto aJ
aK:
	jq = m.G1
	if base.B2i32(jq == 0)|base.B2i32(e == 14) != 0 {
		goto c9
	}
	bt = N
da:
	j1 = m.G1
	if base.B2i32(j1 == 0)|base.B2i32(e == 15) != 0 {
		goto db
	}
	dn = bt
dc:
	j4 = m.G1
	if j4 != 0 {
		goto dd
	}
	do = 16957665
de:
	w = dn
	x = do
	goto aL
c9:
	de = 0
	jr = m.G1
	if jr == 2 {
		goto df
	}
	bo = c
	O = v
	bp = de
dg:
	jz = m.G1
	if jz == 2 {
		goto dh
	}
	bq = de
di:
	jG = m.G1
	if jG == 0 {
		goto dj
	}
	al = bo
dk:
	jI = m.G1
	df = 0
	if base.B2i32(jI == df)|base.B2i32(bq == df) != 0 {
		goto dl
	}
dm:
	jK = m.G1
	if jK == 0 {
		goto dn
	}
	am = al
do:
	jL = m.G1
	if jL == 0 {
		goto dp
	}
	br = bp
dq:
	jN = m.G1
	if base.B2i32(jN == 0)|base.B2i32(bq == 1) != 0 {
		goto dr
	}
	di = am
ds:
	jQ = m.G1
	if jQ == 0 {
		goto dt
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	j0 = m.G1
	if j0 == 1 {
		g = N
		h = v
		i = c
		j = d
		k = f
		l = 14
		goto a
	}
	bt = dm
	goto da
df:
	js = m.G2
	jt = m.G2
	ju = *(*int32)(unsafe.Add(a, uint32(jt)))
	*(*int32)(unsafe.Add(a, uint32(js))) = ju - 12
	jv = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(bn)))
	jx = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	bo = jw
	O = jx
	bp = jy
	goto dg
t:
	jR = m.G2
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	*(*int32)(unsafe.Add(a, uint32(jS))) = dl
	jT = m.G2
	jU = m.G2
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(jT))) = jV + 4
	jW = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(jW)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = dj
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(bs)+8)) = dk
	jX = m.G2
	jY = m.G2
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	*(*int32)(unsafe.Add(a, uint32(jX))) = jZ + 12
	dm = 0
	goto s
dh:
	jA = m.G2
	jB = m.G2
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	*(*int32)(unsafe.Add(a, uint32(jA))) = jC - 4
	jD = m.G2
	jE = *(*int32)(unsafe.Add(a, uint32(jD)))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)))
	bq = jF
	goto di
dj:
	if O != 0 {
		am = bo
		goto do
	}
	jH = *(*int32)(unsafe.Add(a, _consts[52]))
	al = jH
	goto dk
dl:
	dg = 0
	m.StepsLeft = b - 1
	Fn3992(m, al, 16845264, dg)
	a = m.M
	b = m.StepsLeft
	jJ = m.G1
	if jJ == 1 {
		dj = al
		dk = bp
		dl = dg
		goto t
	}
	goto dm
dn:
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	m.StepsLeft = b - 1
	jM = Fn9839(m, O)
	a = m.M
	b = m.StepsLeft
	br = jM
	goto dq
dr:
	m.StepsLeft = b - 1
	jO = Fn7564(m, am, O, br)
	a = m.M
	b = m.StepsLeft
	dh = 1
	jP = m.G1
	if jP == dh {
		dj = am
		dk = br
		dl = dh
		goto t
	}
	di = jO
	goto ds
dt:
	dm = di
	goto s
db:
	m.StepsLeft = b - 1
	j2 = Fn7564(m, c, 16785530, 8)
	a = m.M
	b = m.StepsLeft
	j3 = m.G1
	if j3 == 1 {
		g = bt
		h = v
		i = c
		j = d
		k = f
		l = 15
		goto a
	}
	dn = j2
	goto dc
dd:
	do = v
	goto de
aM:
	dp = w
	goto aN
aO:
	dq = j5
	goto aP
aQ:
	j7 = m.G1
	if base.B2i32(j7 == 0)|base.B2i32(e == 16) != 0 {
		goto du
	}
dv:
	kI = m.G1
	if base.B2i32(kI == 0)|base.B2i32(e == 17) != 0 {
		goto dw
	}
dx:
	kL = m.G1
	if kL != 0 {
		goto dy
	}
	dy = 16957665
dz:
	ao = dy
	goto aR
du:
	dr = 0
	j8 = m.G1
	if j8 == 2 {
		goto dA
	}
	bv = c
	P = x
	bw = dr
dB:
	kg = m.G1
	if kg == 2 {
		goto dC
	}
	bx = dr
dD:
	kn = m.G1
	if kn == 0 {
		goto dE
	}
	an = bv
dF:
	kp = m.G1
	ds = 0
	if base.B2i32(kp == ds)|base.B2i32(bx == ds) != 0 {
		goto dG
	}
dH:
	kr = m.G1
	if kr == 0 {
		goto dI
	}
	by = an
dJ:
	ks = m.G1
	if ks == 0 {
		goto dK
	}
	bz = bw
dL:
	ku = m.G1
	if base.B2i32(ku == 0)|base.B2i32(bx == 1) != 0 {
		goto dM
	}
dN:
	kx = m.G1
	if kx == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
u:
	kH = m.G1
	if kH == 1 {
		g = w
		h = x
		i = c
		j = d
		k = f
		l = 16
		goto a
	}
	goto dv
dA:
	j9 = m.G2
	ka = m.G2
	kb = *(*int32)(unsafe.Add(a, uint32(ka)))
	*(*int32)(unsafe.Add(a, uint32(j9))) = kb - 12
	kc = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(kc)))
	kd = *(*int32)(unsafe.Add(a, uint32(bu)))
	ke = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	bv = kd
	P = ke
	bw = kf
	goto dB
v:
	ky = m.G2
	kz = *(*int32)(unsafe.Add(a, uint32(ky)))
	*(*int32)(unsafe.Add(a, uint32(kz))) = dx
	kA = m.G2
	kB = m.G2
	kC = *(*int32)(unsafe.Add(a, uint32(kB)))
	*(*int32)(unsafe.Add(a, uint32(kA))) = kC + 4
	kD = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(kD)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = dv
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(bA)+8)) = dw
	kE = m.G2
	kF = m.G2
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	*(*int32)(unsafe.Add(a, uint32(kE))) = kG + 12
	goto u
dC:
	kh = m.G2
	ki = m.G2
	kj = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(kh))) = kj - 4
	kk = m.G2
	kl = *(*int32)(unsafe.Add(a, uint32(kk)))
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	bx = km
	goto dD
dE:
	if P != 0 {
		by = bv
		goto dJ
	}
	ko = *(*int32)(unsafe.Add(a, _consts[52]))
	an = ko
	goto dF
dG:
	dt = 0
	m.StepsLeft = b - 1
	Fn3992(m, an, 16845264, dt)
	a = m.M
	b = m.StepsLeft
	kq = m.G1
	if kq == 1 {
		dv = an
		dw = bw
		dx = dt
		goto v
	}
	goto dH
dI:
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	m.StepsLeft = b - 1
	kt = Fn9839(m, P)
	a = m.M
	b = m.StepsLeft
	bz = kt
	goto dL
dM:
	m.StepsLeft = b - 1
	kv = Fn7564(m, by, P, bz)
	a = m.M
	b = m.StepsLeft
	du = 1
	kw = m.G1
	if kw == du {
		dv = by
		dw = bz
		dx = du
		goto v
	}
	goto dN
dw:
	m.StepsLeft = b - 1
	kJ = Fn7564(m, c, 16789883, 16)
	a = m.M
	b = m.StepsLeft
	kK = m.G1
	if kK == 1 {
		g = w
		h = x
		i = c
		j = d
		k = f
		l = 17
		goto a
	}
	goto dx
dy:
	dy = x
	goto dz
aS:
	dz = 0
	kO = m.G1
	if kO == 2 {
		goto dO
	}
	bC = c
	Q = ao
	bD = dz
dP:
	kW = m.G1
	if kW == 2 {
		goto dQ
	}
	bE = dz
dR:
	k3 = m.G1
	if k3 == 0 {
		goto dS
	}
	ap = bC
dT:
	k5 = m.G1
	dA = 0
	if base.B2i32(k5 == dA)|base.B2i32(bE == dA) != 0 {
		goto dU
	}
dV:
	k7 = m.G1
	if k7 == 0 {
		goto dW
	}
	bF = ap
dX:
	k8 = m.G1
	if k8 == 0 {
		goto dY
	}
	bG = bD
dZ:
	la = m.G1
	if base.B2i32(la == 0)|base.B2i32(bE == 1) != 0 {
		goto d0
	}
d1:
	ld = m.G1
	if ld == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	ln = m.G1
	if ln == 1 {
		g = w
		h = ao
		i = c
		j = d
		k = f
		l = 18
		goto a
	}
	goto aT
dO:
	kP = m.G2
	kQ = m.G2
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	*(*int32)(unsafe.Add(a, uint32(kP))) = kR - 12
	kS = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(kS)))
	kT = *(*int32)(unsafe.Add(a, uint32(bB)))
	kU = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	bC = kT
	Q = kU
	bD = kV
	goto dP
x:
	le = m.G2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	*(*int32)(unsafe.Add(a, uint32(lf))) = dF
	lg = m.G2
	lh = m.G2
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	*(*int32)(unsafe.Add(a, uint32(lg))) = li + 4
	lj = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(lj)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = dD
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = dE
	lk = m.G2
	ll = m.G2
	lm = *(*int32)(unsafe.Add(a, uint32(ll)))
	*(*int32)(unsafe.Add(a, uint32(lk))) = lm + 12
	goto w
dQ:
	kX = m.G2
	kY = m.G2
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kZ - 4
	k0 = m.G2
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	bE = k2
	goto dR
dS:
	if Q != 0 {
		bF = bC
		goto dX
	}
	k4 = *(*int32)(unsafe.Add(a, _consts[52]))
	ap = k4
	goto dT
dU:
	dB = 0
	m.StepsLeft = b - 1
	Fn3992(m, ap, 16845264, dB)
	a = m.M
	b = m.StepsLeft
	k6 = m.G1
	if k6 == 1 {
		dD = ap
		dE = bD
		dF = dB
		goto x
	}
	goto dV
dW:
	base.Wasm_trap_unreachable()
	for {
	}
dY:
	m.StepsLeft = b - 1
	k9 = Fn9839(m, Q)
	a = m.M
	b = m.StepsLeft
	bG = k9
	goto dZ
d0:
	m.StepsLeft = b - 1
	lb = Fn7564(m, bF, Q, bG)
	a = m.M
	b = m.StepsLeft
	dC = 1
	lc = m.G1
	if lc == dC {
		dD = bF
		dE = bG
		dF = dC
		goto x
	}
	goto d1
aU:
	m.StepsLeft = b - 1
	lp = Fn7564(m, c, 16868036, 14)
	a = m.M
	b = m.StepsLeft
	lq = m.G1
	if lq == 1 {
		g = w
		h = ao
		i = c
		j = d
		k = f
		l = 19
		goto a
	}
	goto b
aV:
	m.G0 = r + 16
	goto aW
}
func Fn8434(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c2, c3, c4, c5, c6, j, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, c, b0, aj, O, b1, P, b2, Q, aC, R, bd, S int32
	var T, dk, dl, dm, dn, do, dp, dq, p, dr, b3, be, bf, r, ak, ds int32
	var b4, b5, dt, du, dv, dw, dx, b6, dy, dz, aD, b7, dA, bg, dB, dC int32
	var dD, dE, dF, dG, dH, dI, b8, dJ, dK, bh, dL, b9, dM, dN, bi, dO int32
	var dP, dQ, dR, dS, dT, ca, dU, dV, dW, cb, dX, h, dY, dZ, d0, cc int32
	var d1, aE, f, d2, aF, d3, cd, ab, d4, ce, d5, cf, cg, ch, ci, d int32
	var H, bj, cj, bk, k, e, bl, bm, d6, d7, bn, bo, g, d8, aG, bp int32
	var ck, cl, cm, cn, co, aH, d9, aI, aJ, aK, bq, aL, ea, br, eb, ec int32
	var ed, ee, ef, al, eg, eh, ei, ej, ek, bs, bt, aM, cp, cq, el, em int32
	var en, eo, ep, eq, er, aN, es, et, ac, bu, bv, eu, cr, ev, ew, ad int32
	var ex, bw, ey, ez, eA, eB, eC, cs, eD, bx, by, eE, eF, eG, eH, eI int32
	var eJ, am, eK, eL, eM, ct, cu, eN, bz, eO, U, I, an, cv, J, eP int32
	var aO, eQ, bA, eR, eS, eT, eU, eV, ao, eW, eX, eY, eZ, e0, bB, bC int32
	var aP, cw, cx, e1, e2, e3, e4, e5, e6, e7, aQ, e8, e9, ae, bD, bE int32
	var fa, cy, fb, fc, af, fd, bF, fe, ff, fg, fh, fi, cz, fj, bG, bH int32
	var fk, fl, fm, fn, fo, fp, ap, fq, fr, fs, cA, ft, aq, fu, fv, aR int32
	var cB, fw, cC, cD, cE, cF, q, ar, bI, l, F, G, fx, fy, ag, fz int32
	var bJ, fA, fB, K, fC, fD, fE, fF, aS, fG, aT, fH, fI, cG, n, bK int32
	var fJ, fK, cH, cI, cJ, bL, bM, bN, bO, fL, fM, aU, aV, fN, fO, fP int32
	var cK, cL, cM, cN, cO, cP, bP, cQ, cR, fQ, bQ, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, fR, fS, a5, fT, fU, fV, as, at, bR, au, av, aw int32
	var ax, ay, az, aA, fW, fX, aB, fY, fZ, f0, f1, f2, f3, f4, f5, a6 int32
	var f6, f7, f8, f9, ga, gb, gc, gd, cS, ge, gf, cT, gg, gh, gi, gj int32
	var gk, gl, cU, gm, gn, gp, gq, gr, cV, gs, a7, gt, gu, gv, gw, L int32
	var ah, ai, N, V, W, X, Y, Z, aa, gx, gy, a8, a9, gz, cW, gA int32
	var gB, gC, gD, gE, bS, gF, gG, gH, ba, bT, bb, gI, gJ, gK, gL, gM int32
	var gN, gO, bU, gP, cX, gQ, gR, bc, gS, cY, gT, gU, cZ, c0, gV, gW int32
	var gX, gY, gZ, g0, bV, g1, g2, g3, c1, g4, bW, g5, bX, g6, g7, g8 int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, g9, ha, hb int32
	var hc, hd, he, o, hf, hg, hh int32
	var bY, bZ int64
	_, _ = ey, fe
	i = 0
	c2 = m.G1
	if c2 == 2 {
		goto q
	}
	c = l0
	b0 = i
	aj = i
	O = i
	b1 = i
	P = i
	b2 = i
	Q = i
	aC = i
	R = i
	bd = i
	S = i
	T = i
r:
	dk = m.G1
	if dk == 2 {
		goto s
	}
	p = i
t:
	dr = m.G1
	if dr == 0 {
		goto u
	}
	bf = b0
	r = b1
	ak = b2
v:
	ds = m.G1
	b4 = 0
	if base.B2i32(ds == b4)|base.B2i32(p == b4) != 0 {
		goto w
	}
	h = bd
x:
	dY = m.G1
	if dY == 0 {
		goto y
	}
	aE = bf
	f = ak
z:
	d2 = m.G1
	if d2 == 0 {
		goto A
	}
	cf = aE
	cg = aj
	ch = Q
	ci = aC
	d = R
B:
	H = cf
	bj = cg
	cj = O
	bk = P
	k = ch
	e = ci
	bl = S
	bm = T
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = m.G1
	if d6 == 0 {
		goto D
	}
	bn = bj
	bo = cj
	g = bm
E:
	d8 = m.G1
	if d8 == 0 {
		goto F
	}
	aI = H
	aJ = bn
	aK = bo
	bq = bk
	aL = bl
G:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(p == 1) != 0 {
		goto H
	}
	bz = bq
I:
	eO = m.G1
	if eO == 0 {
		goto J
	}
	U = aI
	I = aJ
	an = aK
	cv = bz
	J = aL
K:
	eP = m.G1
	if eP != 0 {
		goto L
	}
	aO = U - k + I
M:
	eQ = m.G1
	if base.B2i32(eQ == 0)|base.B2i32(p == 2) != 0 {
		goto N
	}
	aq = aO
O:
	fu = m.G1
	if fu == 0 {
		goto P
	}
	cD = U
	cE = I
	cF = k
Q:
	q = cD
	ar = cE
	bI = an
	l = aq
	F = cF
	G = J
e:
	fx = m.G1
	if fx == 0 {
		goto R
	}
	ag = bI
S:
	fz = m.G1
	if base.B2i32(fz == 0)|base.B2i32(p == 3) != 0 {
		goto T
	}
	K = ar
U:
	fC = m.G1
	if fC == 0 {
		goto V
	}
	aS = ag
W:
	fG = m.G1
	if base.B2i32(fG == 0)|base.B2i32(p == 4) != 0 {
		goto X
	}
	cG = K
Y:
	n = cG
	bK = aS
f:
	fJ = m.G1
	if fJ == 0 {
		goto Z
	}
	bN = bK
	bO = e
aa:
	fL = m.G1
	if fL == 0 {
		goto ab
	}
	aU = c
	aV = q
ac:
	fN = m.G1
	if base.B2i32(fN == 0)|base.B2i32(p == 5) != 0 {
		goto ad
	}
ae:
	fP = m.G1
	if fP == 0 {
		goto af
	}
	cK = aU
	cL = aV
	cM = n
	cN = bN
	cO = l
	cP = F
	bP = bO
	cQ = G
	cR = g
ag:
	fQ = m.G1
	if fQ == 0 {
		goto ah
	}
	bQ = cK
	aW = cL
	aX = cM
	aY = cN
	aZ = cO
	a0 = cP
	a1 = bP
	a2 = d
	a3 = cQ
	a4 = cR
g:
	fR = m.G1
	if fR == 0 {
		goto ai
	}
	a5 = bQ
aj:
	fT = m.G1
	if base.B2i32(fT == 0)|base.B2i32(p == 6) != 0 {
		goto ak
	}
al:
	fV = m.G1
	if fV == 0 {
		goto am
	}
	as = a5
	at = aW
	bR = aX
	au = aY
	av = aZ
	aw = a0
	ax = a1
	ay = a2
	az = a3
	aA = a4
h:
	fW = m.G1
	if fW == 0 {
		goto an
	}
	aB = bR
ao:
	fY = m.G1
	if base.B2i32(fY == 0)|base.B2i32(p == 7) != 0 {
		goto ap
	}
	a7 = as
aq:
	gt = m.G1
	if gt == 0 {
		goto ar
	}
as:
	gu = m.G1
	if base.B2i32(gu == 0)|base.B2i32(p == 8) != 0 {
		goto at
	}
au:
	gw = m.G1
	if gw == 0 {
		goto av
	}
	L = a7
	ah = at
	ai = aB
	N = au
	V = av
	W = aw
	X = ax
	Y = ay
	Z = az
	aa = aA
b:
	gx = m.G1
	if gx == 0 {
		goto aw
	}
	a8 = ah
	a9 = ai
ax:
	gz = m.G1
	if base.B2i32(gz == 0)|base.B2i32(p == 9) != 0 {
		goto ay
	}
	bW = L
az:
	g5 = m.G1
	if g5 == 0 {
		goto aA
	}
	bX = bW
aB:
	g6 = m.G1
	if base.B2i32(g6 == 0)|base.B2i32(p == 10) != 0 {
		goto aC
	}
aD:
	g8 = m.G1
	if g8 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 - 52
	c6 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(j)))
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	da = *(*int32)(unsafe.Add(a, uint32(j)+16))
	db = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dc = *(*int32)(unsafe.Add(a, uint32(j)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(j)+28))
	de = *(*int32)(unsafe.Add(a, uint32(j)+32))
	df = *(*int32)(unsafe.Add(a, uint32(j)+36))
	dg = *(*int32)(unsafe.Add(a, uint32(j)+40))
	dh = *(*int32)(unsafe.Add(a, uint32(j)+44))
	di = *(*int32)(unsafe.Add(a, uint32(j)+48))
	dj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = c7
	b0 = dj
	aj = c8
	O = c9
	b1 = da
	P = db
	b2 = dc
	Q = dd
	aC = de
	R = df
	bd = dg
	S = dh
	T = di
	goto r
a:
	g9 = m.G2
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	*(*int32)(unsafe.Add(a, uint32(ha))) = E
	hb = m.G2
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hd + 4
	he = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(he)))
	*(*int32)(unsafe.Add(a, uint32(o))) = s
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = D
	hf = m.G2
	hg = m.G2
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	*(*int32)(unsafe.Add(a, uint32(hf))) = hh + 52
	m.StepsLeft = b
	return 0
s:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 4
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	p = dq
	goto t
u:
	b3 = m.G0
	be = b3 - 48
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+44)) = c
	bf = b3
	r = be
	ak = c + 16
	goto v
w:
	b5 = 0
	dt = m.G1
	if dt == 2 {
		goto aF
	}
	aD = c
	b7 = b5
aG:
	dA = m.G1
	if dA != 0 {
		goto aH
	}
	bg = 0
aI:
	dB = m.G1
	dC = m.G1
	if dC == 2 {
		goto aJ
	}
	b8 = b5
aK:
	if base.B2i32(dB == 0)|base.B2i32(b8 == 0) != 0 {
		goto aL
	}
	bh = aD
aM:
	dL = m.G1
	if dL == 0 {
		goto aN
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dX = m.G1
	if dX == 1 {
		s = c
		t = bf
		u = aj
		v = O
		w = P
		x = ak
		y = Q
		z = aC
		A = R
		B = bd
		C = S
		D = T
		E = 0
		goto a
	}
	h = cb
	goto x
aO:
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = 0
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS + 4
	dT = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aD
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = bg
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW + 8
	cb = 0
	goto i
aF:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 8
	dx = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = *(*int32)(unsafe.Add(a, uint32(b6)))
	dz = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	aD = dy
	b7 = dz
	goto aG
aH:
	bg = b7
	goto aI
aJ:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	b8 = dI
	goto aK
aL:
	m.StepsLeft = b - 1
	dJ = Fn3567(m, aD)
	a = m.M
	b = m.StepsLeft
	dK = m.G1
	if dK == 1 {
		goto aO
	}
	bh = dJ
	goto aM
aN:
	if bh < 0 {
		bi = bg
		goto j
	}
	b9 = bh & 16777215
	dM = *(*int32)(unsafe.Add(a, _consts[7]))
	if dM <= b9 {
		bi = 0
		goto j
	}
	dN = *(*int32)(unsafe.Add(a, uint32(b9<<4)+uint32(_consts[8])))
	bi = dN
j:
	cb = bi
	goto i
y:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if dZ&32 != 0 {
		goto aP
	}
	cc = ak
aQ:
	d1 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	aE = base.B2i32(d1 != 1)
	f = cc
	goto z
aP:
	d0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	cc = d0
	goto aQ
A:
	if aE != 0 {
		bQ = c
		aW = aE
		aX = aj
		aY = O
		aZ = P
		a0 = Q
		a1 = aC
		a2 = R
		a3 = S
		a4 = T
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, _consts[79]))
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(h+71))))
	cd = d3 & 1
	if cd != 0 {
		bQ = c
		aW = cd
		aX = aj
		aY = O
		aZ = P
		a0 = Q
		a1 = aF
		a2 = R
		a3 = S
		a4 = T
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d4 = base.B2i32(ab == 0)
	if ab == 0 {
		as = c
		at = d4
		bR = ab
		au = O
		av = P
		aw = Q
		ax = aF
		ay = R
		az = S
		aA = T
		goto h
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	d5 = base.B2i32(ce == 35)
	if ce == 35 {
		as = c
		at = d5
		bR = ab
		au = O
		av = P
		aw = Q
		ax = aF
		ay = R
		az = S
		aA = T
		goto h
	}
	cf = f
	cg = ab
	ch = f
	ci = aF
	d = f + ab
	goto B
D:
	d7 = base.B2i32(uint32(d) <= uint32(H))
	if uint32(d) <= uint32(H) {
		cK = c
		cL = H
		cM = bj
		cN = d7
		cO = bk
		cP = k
		bP = e
		cQ = bl
		cR = bm
		goto ag
	}
	bn = 0
	bo = H
	g = d - H
	goto E
F:
	aG = bn
	bp = bo
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = H + aG
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	cm = base.B2i32(cl == 58)
	if cl == 58 {
		U = H
		I = aG
		an = bp
		cv = cm
		J = ck
		goto K
	}
	cn = 1
	co = bp + cn
	aH = aG + cn
	d9 = base.B2i32(g != aH)
	if g != aH {
		aG = aH
		bp = co
		goto aR
	}
	aI = d - k
	aJ = aH
	aK = co
	bq = cm
	aL = d9
	goto G
H:
	br = 0
	eb = m.G1
	if eb == 2 {
		goto aS
	}
	bs = k
	bt = aI
	aM = h
	cp = br
	cq = br
aT:
	el = m.G1
	if el == 2 {
		goto aU
	}
	aN = br
aV:
	es = m.G1
	if es == 0 {
		goto aW
	}
	bu = cp
	bv = cq
aX:
	eu = m.G1
	cr = 0
	if base.B2i32(eu == cr)|base.B2i32(aN == cr) != 0 {
		goto aY
	}
	ad = aM
aZ:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(aN == 1) != 0 {
		goto a0
	}
a1:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(aN == 2) != 0 {
		goto a2
	}
	cs = ad
a3:
	eD = m.G1
	if eD == 0 {
		goto a4
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	cu = 1
	eN = m.G1
	if eN == cu {
		s = c
		t = aI
		u = aJ
		v = aK
		w = bq
		x = f
		y = k
		z = e
		A = d
		B = h
		C = aL
		D = g
		E = cu
		goto a
	}
	bz = ct
	goto I
aS:
	ec = m.G2
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ee - 20
	ef = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ef)))
	eg = *(*int32)(unsafe.Add(a, uint32(al)))
	eh = *(*int32)(unsafe.Add(a, uint32(al)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(al)+12))
	ej = *(*int32)(unsafe.Add(a, uint32(al)+16))
	ek = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bs = eg
	bt = ek
	aM = eh
	cp = ei
	cq = ej
	goto aT
c:
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = by
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 4
	eJ = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(am))) = bs
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = bt
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bu
	*(*int32)(unsafe.Add(a, uint32(am)+16)) = bv
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM + 20
	ct = 0
	goto k
aU:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	aN = er
	goto aV
aW:
	et = m.G0
	ac = et - 32
	m.G0 = ac
	bY = 0
	*(*int64)(unsafe.Add(a, uint32(ac)+24)) = bY
	*(*int64)(unsafe.Add(a, uint32(ac)+16)) = bY
	*(*int64)(unsafe.Add(a, uint32(ac)+8)) = bY
	bu = ac
	bv = ac + 8
	goto aX
aY:
	m.StepsLeft = b - 1
	ev = Fn7534(m, bv, bs, bt, aM)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		bx = aM
		by = 0
		goto c
	}
	ad = ev
	goto aZ
a0:
	bw = 1
	m.StepsLeft = b - 1
	ey = Fn7930(m, ad, bw)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == bw {
		bx = ad
		by = bw
		goto c
	}
	goto a1
a2:
	m.StepsLeft = b - 1
	eB = Fn7957(m, ad)
	a = m.M
	b = m.StepsLeft
	eC = m.G1
	if eC == 1 {
		bx = ad
		by = 2
		goto c
	}
	cs = eB
	goto a3
a4:
	m.G0 = bu + 32
	ct = cs
	goto k
J:
	q = d
	ar = aJ
	bI = aK
	l = bz
	F = k
	G = aL
	goto e
L:
	aO = cv
	goto M
N:
	bA = 0
	eR = m.G1
	if eR == 2 {
		goto a5
	}
	bB = k
	bC = aO
	aP = h
	cw = bA
	cx = bA
a6:
	e1 = m.G1
	if e1 == 2 {
		goto a7
	}
	aQ = bA
a8:
	e8 = m.G1
	if e8 == 0 {
		goto a9
	}
	bD = cw
	bE = cx
ba:
	fa = m.G1
	cy = 0
	if base.B2i32(fa == cy)|base.B2i32(aQ == cy) != 0 {
		goto bb
	}
	af = aP
bc:
	fd = m.G1
	if base.B2i32(fd == 0)|base.B2i32(aQ == 1) != 0 {
		goto bd
	}
be:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(aQ == 2) != 0 {
		goto bf
	}
	cz = af
bg:
	fj = m.G1
	if fj == 0 {
		goto bh
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	ft = m.G1
	if ft == 1 {
		s = c
		t = U
		u = I
		v = an
		w = aO
		x = f
		y = k
		z = e
		A = d
		B = h
		C = J
		D = g
		E = 2
		goto a
	}
	aq = cA
	goto O
a5:
	eS = m.G2
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eS))) = eU - 20
	eV = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(eV)))
	eW = *(*int32)(unsafe.Add(a, uint32(ao)))
	eX = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	eZ = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	bB = eW
	bC = e0
	aP = eX
	cw = eY
	cx = eZ
	goto a6
d:
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = bH
	fm = m.G2
	fn = m.G2
	fo = *(*int32)(unsafe.Add(a, uint32(fn)))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fo + 4
	fp = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(fp)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bB
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = bE
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 20
	cA = 0
	goto l
a7:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	aQ = e7
	goto a8
a9:
	e9 = m.G0
	ae = e9 - 32
	m.G0 = ae
	bZ = 0
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = bZ
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = bZ
	*(*int64)(unsafe.Add(a, uint32(ae)+8)) = bZ
	bD = ae
	bE = ae + 8
	goto ba
bb:
	m.StepsLeft = b - 1
	fb = Fn7534(m, bE, bB, bC, aP)
	a = m.M
	b = m.StepsLeft
	fc = m.G1
	if fc == 1 {
		bG = aP
		bH = 0
		goto d
	}
	af = fb
	goto bc
bd:
	bF = 1
	m.StepsLeft = b - 1
	fe = Fn7930(m, af, bF)
	a = m.M
	b = m.StepsLeft
	ff = m.G1
	if ff == bF {
		bG = af
		bH = bF
		goto d
	}
	goto be
bf:
	m.StepsLeft = b - 1
	fh = Fn7957(m, af)
	a = m.M
	b = m.StepsLeft
	fi = m.G1
	if fi == 1 {
		bG = af
		bH = 2
		goto d
	}
	cz = fh
	goto bg
bh:
	m.G0 = bD + 32
	cA = cz
	goto l
P:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if fv != 58 {
		goto bi
	}
	if uint32(g-I) <= 1 {
		goto bj
	}
	aR = U + I
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aR+1))))
	fw = base.B2i32(cB != 58)
	if cB != 58 {
		L = c
		ah = fw
		ai = aR
		N = an
		V = aq
		W = k
		X = e
		Y = d
		Z = J
		aa = g
		goto b
	}
	cC = aR + 2
	cD = cC
	cE = aR
	cF = cC
	goto Q
bi:
	q = J
	ar = I
	bI = an
	l = aq
	F = k
	G = J
	goto e
bj:
	L = c
	ah = U
	ai = I
	N = U + I
	V = aq
	W = k
	X = e
	Y = d
	Z = J
	aa = g
	goto b
R:
	if l != 0 {
		fy = *(*int32)(unsafe.Add(a, _consts[79]))
		ag = base.B2i32(e != fy)
		goto S
	}
	L = c
	ah = q
	ai = ar
	N = q
	V = l
	W = F
	X = e
	Y = d
	Z = G
	aa = g
	goto b
T:
	bJ = 0
	m.StepsLeft = b - 1
	fA = Fn8435(m, e, l, ag, bJ, bJ, bJ)
	a = m.M
	b = m.StepsLeft
	fB = m.G1
	if fB == 1 {
		s = c
		t = q
		u = ar
		v = ag
		w = l
		x = f
		y = F
		z = e
		A = d
		B = h
		C = G
		D = g
		E = 3
		goto a
	}
	K = fA
	goto U
V:
	if ag != 0 {
		n = K
		bK = ag
		goto f
	}
	fD = base.B2i32(K != 10)
	if K != 10 {
		n = K
		bK = fD
		goto f
	}
	fE = *(*int32)(unsafe.Add(a, uint32(e)))
	if fE&31 == 3 {
		fF = *(*int32)(unsafe.Add(a, _consts[79]))
		aS = fF
		goto W
	}
	L = c
	ah = q
	ai = K
	N = q
	V = l
	W = F
	X = e
	Y = d
	Z = G
	aa = g
	goto b
X:
	aT = 0
	m.StepsLeft = b - 1
	fH = Fn8435(m, aS, l, aT, aT, aT, aT)
	a = m.M
	b = m.StepsLeft
	fI = m.G1
	if fI == 1 {
		s = c
		t = q
		u = K
		v = aS
		w = l
		x = f
		y = F
		z = e
		A = d
		B = h
		C = G
		D = g
		E = 4
		goto a
	}
	cG = fH
	goto Y
Z:
	if n == 10 {
		goto bk
	}
	fK = base.B2i32(n == 0)
	if n == 0 {
		bL = fK
		bM = e
		goto m
	}
	cH = n & 3
	if cH != 0 {
		bL = cH
		bM = e
		goto m
	}
	cI = *(*int32)(unsafe.Add(a, uint32(n)))
	cJ = base.B2i32(cI&30 == 2)
	if cI&30 == 2 {
		H = q
		bj = n
		cj = cJ
		bk = l
		k = F
		e = n
		bl = G
		bm = g
		goto C
	}
	bL = cJ
	bM = n
m:
	bN = bL
	bO = bM
	goto aa
bk:
	L = c
	ah = q
	ai = n
	N = q
	V = l
	W = F
	X = e
	Y = d
	Z = G
	aa = g
	goto b
ab:
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = c
	fM = *(*int32)(unsafe.Add(a, _consts[57]))
	aU = fM
	aV = r + 32
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn3992(m, aU, 16878774, aV)
	a = m.M
	b = m.StepsLeft
	fO = m.G1
	if fO == 1 {
		s = aU
		t = aV
		u = n
		v = bN
		w = l
		x = f
		y = F
		z = bO
		A = d
		B = h
		C = G
		D = g
		E = 5
		goto a
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = r + 44
	m.G0 = r + 48
	m.StepsLeft = b
	return bP
ai:
	fS = *(*int32)(unsafe.Add(a, _consts[52]))
	a5 = fS
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn3992(m, a5, 16970204, 0)
	a = m.M
	b = m.StepsLeft
	fU = m.G1
	if fU == 1 {
		s = a5
		t = aW
		u = aX
		v = aY
		w = aZ
		x = f
		y = a0
		z = a1
		A = a2
		B = h
		C = a3
		D = a4
		E = 6
		goto a
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
an:
	fX = *(*int32)(unsafe.Add(a, _consts[52]))
	aB = fX
	goto ao
ap:
	fZ = m.G1
	if fZ == 2 {
		goto bl
	}
	a6 = as
bm:
	f6 = m.G1
	f7 = m.G1
	if f7 == 2 {
		goto bn
	}
	cS = 0
bo:
	if base.B2i32(f6 == 0)|base.B2i32(cS == 0) != 0 {
		goto bp
	}
	cT = a6
bq:
	gg = m.G1
	if gg == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	gs = m.G1
	if gs == 1 {
		s = as
		t = at
		u = aB
		v = au
		w = av
		x = f
		y = aw
		z = ax
		A = ay
		B = h
		C = az
		D = aA
		E = 7
		goto a
	}
	a7 = cV
	goto aq
bl:
	f0 = m.G2
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2 - 4
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	a6 = f5
	goto bm
bs:
	gh = m.G2
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	*(*int32)(unsafe.Add(a, uint32(gi))) = 0
	gj = m.G2
	gk = m.G2
	gl = *(*int32)(unsafe.Add(a, uint32(gk)))
	cU = 4
	*(*int32)(unsafe.Add(a, uint32(gj))) = gl + cU
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = a6
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + cU
	cV = 0
	goto n
bn:
	f8 = m.G2
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f8))) = ga - 4
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	cS = gd
	goto bo
bp:
	m.StepsLeft = b - 1
	ge = Fn7672(m, a6)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		goto bs
	}
	cT = ge
	goto bq
br:
	cV = cT
	goto n
ar:
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	goto as
at:
	m.StepsLeft = b - 1
	Fn3992(m, aB, 16994257, r)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == 1 {
		s = a7
		t = at
		u = aB
		v = au
		w = av
		x = f
		y = aw
		z = ax
		A = ay
		B = h
		C = az
		D = aA
		E = 8
		goto a
	}
	goto au
av:
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	gy = *(*int32)(unsafe.Add(a, _consts[52]))
	a8 = N - f
	a9 = gy
	goto ax
ay:
	cW = 0
	gA = m.G1
	if gA == 2 {
		goto bt
	}
	ba = L
	bT = cW
	bb = a8
bu:
	gI = m.G1
	if gI == 2 {
		goto bv
	}
	bU = cW
bw:
	gP = m.G1
	cX = 0
	if base.B2i32(gP == cX)|base.B2i32(bU == cX) != 0 {
		goto bx
	}
	bc = bb
by:
	gS = m.G1
	if base.B2i32(gS == 0)|base.B2i32(bU == 1) != 0 {
		goto bz
	}
bA:
	gU = m.G1
	if gU == 0 {
		goto bB
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	g4 = m.G1
	if g4 == 1 {
		s = L
		t = a8
		u = a9
		v = N
		w = V
		x = f
		y = W
		z = X
		A = Y
		B = h
		C = Z
		D = aa
		E = 9
		goto a
	}
	bW = c1
	goto az
bt:
	gB = m.G2
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gD - 12
	gE = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(gE)))
	gF = *(*int32)(unsafe.Add(a, uint32(bS)))
	gG = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	gH = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	ba = gF
	bT = gG
	bb = gH
	goto bu
p:
	gV = m.G2
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = c0
	gX = m.G2
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(gX))) = gZ + 4
	g0 = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(g0)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = ba
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(bV)+8)) = cZ
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 + 12
	c1 = 0
	goto o
bv:
	gJ = m.G2
	gK = m.G2
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gL - 4
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)))
	bU = gO
	goto bw
bx:
	m.StepsLeft = b - 1
	gQ = Fn7621(m, ba, bT, bb)
	a = m.M
	b = m.StepsLeft
	gR = m.G1
	if gR == 1 {
		cZ = bb
		c0 = 0
		goto p
	}
	bc = gQ
	goto by
bz:
	m.StepsLeft = b - 1
	Fn7607(m, bc, ba)
	a = m.M
	b = m.StepsLeft
	cY = 1
	gT = m.G1
	if gT == cY {
		cZ = bc
		c0 = cY
		goto p
	}
	goto bA
bB:
	c1 = bc
	goto o
aA:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = bW
	bX = r + 16
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn3992(m, a9, 16996847, bX)
	a = m.M
	b = m.StepsLeft
	g7 = m.G1
	if g7 == 1 {
		s = bX
		t = a8
		u = a9
		v = N
		w = V
		x = f
		y = W
		z = X
		A = Y
		B = h
		C = Z
		D = aa
		E = 10
		goto a
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, a2, a3, a4, a5, a6, e, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var bg, T, C, f, as, at, au, av, aw, U, aj, bh, bi, bj, bk, bl int32
	var bm, bn, w, bo, bp, ax, ay, D, az, E, bq, ak, aA, aB, aC, br int32
	var aD, aE, t, V, x, al, j, bs, aF, aG, bt, bu, c, bv, W, bw int32
	var y, aH, aI, X, bx, F, Y, G, by, bz, bA, bB, bC, bD, Z, bE int32
	var bF, bG, bH, aa, ab, ac, aJ, bI, bJ, bK, bL, bM, bN, bO, am, bP int32
	var bQ, ad, an, bR, aK, bS, bT, u, bU, ao, bV, bW, bX, aL, bY, bZ int32
	var aM, aN, aO, b0, b1, b2, b3, b4, b5, ae, b6, b7, b8, aP, aQ, b9 int32
	var H, ca, cb, af, cc, cd, ce, ap, cf, z, aq, A, g, h, ag, cg int32
	var ah, ch, v, ci, cj, ai, ck, cl, I, cm, aR, J, B, cn, co, cp int32
	var k, cq, cr, cs, ct, o, aS, aT, ar, l, aU, aV, cu, aW, aX, aY int32
	var aZ, p, n, q, r, s, cv, cw, cx, cy, a0, a1, cz, K, L, N int32
	var O, P, Q, R, S, cA, cB, cC, cD, cE, cF, i, cG, cH, cI int32
	d = 0
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	T = l0
	C = l1
	f = l2
	as = d
	at = d
	au = d
	av = d
	aw = d
	U = d
	aj = d
j:
	bh = m.G1
	if bh == 2 {
		goto k
	}
	w = d
l:
	bo = m.G1
	if bo == 0 {
		goto m
	}
	t = as
	V = at
	x = au
	al = av
	j = aw
n:
	bs = m.G1
	aF = 0
	if base.B2i32(bs == aF)|base.B2i32(w == aF) != 0 {
		goto o
	}
	c = V
p:
	bv = m.G1
	if bv != 0 {
		goto q
	}
	W = base.B2i32(c == 0)
r:
	bw = m.G1
	if bw == 0 {
		goto s
	}
	F = W
	Y = U
	G = aj
t:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(w == 1) != 0 {
		goto u
	}
	H = t
v:
	ca = m.G1
	if ca == 0 {
		goto w
	}
	af = x
x:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(w == 2) != 0 {
		goto y
	}
	ap = f
z:
	cf = m.G1
	if cf == 0 {
		a1 = ap
		goto A
	}
	z = ap
	aq = H
	A = af
	g = F
	h = Y
	ag = G
B:
	cg = m.G1
	if cg == 0 {
		goto C
	}
	ah = aq
D:
	ch = m.G1
	if ch == 0 {
		goto E
	}
	J = ah
	B = A
F:
	cn = m.G1
	if base.B2i32(cn == 0)|base.B2i32(w == 3) != 0 {
		goto G
	}
	k = c
H:
	cq = m.G1
	if cq == 0 {
		goto I
	}
	aW = J
	aX = B
	aY = g
	aZ = h
J:
	p = aW
	n = k
	q = aX
	r = aY
	s = aZ
a:
	cv = m.G1
	if cv == 0 {
		goto K
	}
L:
	cw = m.G1
	if base.B2i32(cw == 0)|base.B2i32(w == 4) != 0 {
		goto M
	}
	a0 = z
N:
	a1 = a0
A:
	cz = m.G1
	if cz == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 40
	a6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bd = *(*int32)(unsafe.Add(a, uint32(e)+28))
	be = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+36))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = a7
	C = bg
	f = a8
	as = a9
	at = ba
	au = bb
	av = bc
	aw = bd
	U = be
	aj = bf
	goto j
b:
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = S
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE + 4
	cF = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = R
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 40
	m.StepsLeft = b
	return 0
k:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	w = bn
	goto l
m:
	bp = m.G0
	ax = bp - 32
	m.G0 = ax
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if D == 0 {
		goto f
	}
	if D&3 != 0 {
		goto f
	}
	E = D + 4
c:
	bq = *(*int32)(unsafe.Add(a, uint32(E)))
	ak = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = 0
	aB = base.B2i32(ak&1 == aA)
	if aB == aA {
		goto P
	}
	aC = ak + 8
	br = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = aC
	aE = br
Q:
	t = bq
	V = aE
	x = ay
	al = aD
	j = ax
	goto n
f:
	switch D {
	case 0:
		E = 18723972
		goto c
	default:
	case 2:
		goto R
	case 6:
		goto S
	}
	if D&1 != 0 {
		goto T
	}
	az = 18725468
U:
	E = az
	goto c
S:
	E = 18723968
	goto c
R:
	E = 18723964
	goto c
T:
	az = 18723900
	goto U
P:
	aD = aB
	aE = int32(uint32(ak) >> 17)
	goto Q
o:
	aG = 0
	m.StepsLeft = b - 1
	bt = Fn8617(m, t, V, aG)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		K = f
		L = t
		N = V
		O = x
		P = al
		Q = U
		R = aj
		S = aG
		goto b
	}
	c = bt
	goto p
q:
	W = al
	goto r
s:
	if W != 0 {
		X = U
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if y == 0 {
		X = y
		goto e
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aH&15 == 7 {
		X = y
		goto e
	}
	aI = base.I32_extend8_s(aH)
	if aI < 0 {
		z = f
		aq = t
		A = x
		g = W
		h = y
		ag = aI
		goto B
	}
	X = y
e:
	bx = *(*int32)(unsafe.Add(a, uint32(C+8)))
	F = bx
	Y = X
	G = f + 4
	goto t
u:
	bz = m.G1
	if bz == 2 {
		goto V
	}
	aa = x
	ab = t
	ac = F
	aJ = d
W:
	bI = m.G1
	if bI == 2 {
		goto X
	}
	am = d
Y:
	bP = m.G1
	if bP == 0 {
		goto Z
	}
	ad = aa
	an = aJ
aa:
	bR = m.G1
	aK = 0
	if base.B2i32(bR == aK)|base.B2i32(am == aK) != 0 {
		goto ab
	}
	u = ad
ac:
	bU = m.G1
	if bU == 0 {
		goto ad
	}
	ao = ab
ae:
	bV = m.G1
	if bV == 0 {
		goto af
	}
ag:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(am == 1) != 0 {
		goto ah
	}
d:
	bZ = m.G1
	if bZ == 0 {
		aP = u
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aQ = 1
	b9 = m.G1
	if b9 == aQ {
		K = f
		L = t
		N = c
		O = x
		P = F
		Q = Y
		R = G
		S = aQ
		goto b
	}
	H = aP
	goto v
V:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 16
	bD = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(Z)))
	bF = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aa = bH
	ab = bF
	ac = bE
	aJ = bG
	goto W
h:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = aO
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ac
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = an
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 16
	aP = 0
	goto g
X:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	am = bO
	goto Y
Z:
	bQ = *(*int32)(unsafe.Add(a, uint32(aa)))
	ad = bQ
	an = aa + 4
	goto aa
ab:
	m.StepsLeft = b - 1
	bS = Fn8615(m, ad, ab)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		aM = ad
		aN = ab
		aO = 0
		goto h
	}
	u = bS
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(an))) = u
	ao = base.B2i32(ac == 0)
	goto ae
af:
	if ao != 0 {
		goto d
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if bW&64 != 0 {
		goto d
	}
	if u&3 != 0 {
		goto d
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn4466(m, ac, u)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bY = m.G1
	if bY == aL {
		aM = u
		aN = ao
		aO = aL
		goto h
	}
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	cb = *(*int32)(unsafe.Add(a, uint32(H+12)))
	af = cb
	goto x
y:
	m.StepsLeft = b - 1
	cd = m.T0[af].(func(*base.Module, int32, int32, int32) int32)(m, T, C, f)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		K = f
		L = H
		N = c
		O = af
		P = F
		Q = Y
		R = G
		S = 2
		goto b
	}
	ap = cd
	goto z
C:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 12627994
	ah = base.B2i32(ag&16 == 0)
	goto D
E:
	if ah != 0 {
		p = ah
		n = c
		q = A
		r = g
		s = h
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(A)))
	if v&1 == 0 {
		goto ai
	}
	if v&256 == 0 {
		p = v
		n = c
		q = A
		r = g
		s = h
		goto a
	}
	ai = int32(uint32(v)>>1) & 7
aj:
	ck = *(*int32)(unsafe.Add(a, uint32(h+8)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck+4)))
	I = *(*int32)(unsafe.Add(a, uint32(cl+16)))
	if I&1 == 0 {
		goto ak
	}
	aR = int32(uint32(I) >> 24)
al:
	if aR != ai {
		p = ai
		n = c
		q = I
		r = g
		s = h
		goto a
	}
	J = ai
	B = I
	goto F
ai:
	ci = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if ci&8208 != 16 {
		p = v
		n = c
		q = A
		r = g
		s = h
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(v+16)))
	ai = cj
	goto aj
ak:
	cm = *(*int32)(unsafe.Add(a, uint32(I+8)))
	aR = cm
	goto al
G:
	m.StepsLeft = b - 1
	co = Fn8619(m, c)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		K = z
		L = J
		N = c
		O = B
		P = g
		Q = h
		R = ag
		S = 3
		goto b
	}
	k = co
	goto H
I:
	cr = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if cr != 0 {
		p = J
		n = k
		q = B
		r = g
		s = h
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if cs&64 != 0 {
		p = J
		n = k
		q = B
		r = g
		s = h
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(k)))
	o = ct
	aS = B
	aT = g
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = o | 4194304
	if ar == o {
		p = o
		n = k
		q = aS
		r = aT
		s = ar
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	aU = base.B2i32(o == l)
	if o == l {
		goto an
	}
	aV = l
ao:
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	cu = base.B2i32(o != l)
	if o != l {
		o = l
		aS = l
		aT = aU
		goto am
	}
	aW = l
	aX = l
	aY = aU
	aZ = cu
	goto J
an:
	aV = ar
	goto ao
K:
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = 4694
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(z+4))) = j + 8
	goto L
M:
	m.StepsLeft = b - 1
	cx = Fn8632(m, T, C, z)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		K = z
		L = p
		N = n
		O = q
		P = r
		Q = s
		R = ag
		S = 4
		goto b
	}
	a0 = cx
	goto N
O:
	m.G0 = j + 32
	m.StepsLeft = b
	return a1
}
func Fn8842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ak, bQ, bR, bS, bT, bU, j, bV, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var s, e, al, f, Q, am, t, aG, aH, b4, b5, b6, b7, b8, b9, ca int32
	var u, cb, cc, g, R, cd, aI, an, aJ, ce, aK, cf, aL, aM, aN, S int32
	var D, v, ao, o, cg, aO, aP, aQ, E, k, T, ch, ci, aR, d, i int32
	var cj, aS, ck, cl, cm, p, l, cn, U, co, cp, cq, V, cr, aT, cs int32
	var ct, cu, cv, cw, cx, cy, q, cz, cA, cB, cC, cD, cE, cF, aU, cG int32
	var aV, cH, cI, cJ, aW, cK, cL, aX, aY, cM, cN, cO, cP, cQ, cR, aZ int32
	var cS, cT, cU, cV, cW, a0, a1, cX, c, cY, a2, a3, cZ, W, c0, ap int32
	var c1, aq, r, a4, a5, X, a6, a7, F, a8, a9, c2, c3, ba, c4, c5 int32
	var c6, bb, c7, bc, Y, c8, ar, c9, da, as, at, bd, be, bf, bg, bh int32
	var bi, bj, bk, w, x, y, h, z, A, db, bl, au, bm, bn, bo, B int32
	var bp, bq, av, br, bs, bt, aw, bu, bv, Z, aa, ab, C, ax, ay, dc int32
	var dd, az, de, df, dg, ac, ad, bw, ae, aA, aB, af, aC, dh, ag, di int32
	var dj, dk, aD, dl, bx, by, bz, bA, aE, bB, bC, bD, dm, bE, dn, do int32
	var dp, dq, dr, ds, dt, bF, du, dv, dw, dx, dy, dz, dA, bG, dB, dC int32
	var bH, bI, aF, dD, bJ, bK, dE, dF, dG, dH, dI, dJ, dK, bL, dL, dM int32
	var dN, dO, dP, dQ, dR, ah, dS, bM, ai, dT, G, H, I, J, K, L int32
	var N, O, P, dU, dV, dW, dX, dY, dZ, n, d0, d1, d2 int32
	var bN, bO, bP, aj int64
	ak = 0
	bQ = m.G1
	if bQ == 2 {
		goto g
	}
	s = l0
	e = l1
	al = l2
	f = l3
	Q = l4
	am = l5
	t = l6
	aG = ak
	aH = ak
h:
	b4 = m.G1
	if b4 == 2 {
		goto i
	}
	u = ak
j:
	cb = m.G1
	if cb == 0 {
		goto k
	}
	S = al
	D = Q
	v = am
	ao = aG
	o = aH
l:
	cg = m.G1
	if cg == 0 {
		goto m
	}
	E = S
	k = D
	T = ao
	bP = 0
n:
	ch = m.G1
	if ch == 0 {
		goto o
	}
	d = E
	i = T
p:
	cj = m.G1
	aS = 0
	if base.B2i32(cj == aS)|base.B2i32(u == aS) != 0 {
		goto q
	}
r:
	cl = m.G1
	if cl == 0 {
		goto s
	}
	p = v
	l = t
t:
	cn = m.G1
	if cn == 0 {
		goto u
	}
	U = s
v:
	co = m.G1
	if co == 0 {
		goto w
	}
	V = U
x:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(u == 1) != 0 {
		goto y
	}
	c = V
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	bf = c
	bg = e
	bh = k
	bi = p
	bj = l
	bk = i
B:
	w = bf
	x = bg
	y = bh
	h = bi
	z = bj
	A = bk
a:
	db = m.G1
	if db == 0 {
		goto C
	}
	Z = w
	aa = x
	ab = y
	C = h
	ax = z
	ay = A
D:
	dc = m.G1
	if dc == 0 {
		goto E
	}
	az = f
F:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(u == 2) != 0 {
		goto G
	}
H:
	dg = m.G1
	if dg == 0 {
		goto I
	}
	ac = Z
	ad = aa
	bw = d
	ae = az
	aA = ab
	aB = C
	af = ax
	aC = ay
J:
	dh = m.G1
	if dh != 0 {
		goto K
	}
	ag = o + 20
L:
	di = m.G1
	if base.B2i32(di == 0)|base.B2i32(u == 3) != 0 {
		goto M
	}
	aD = aA
N:
	dl = m.G1
	if dl == 0 {
		ai = aD
		goto c
	}
	bx = ac
	by = ad
	bz = ag
	bA = ae
	aE = aD
	bB = aB
	bC = af
	bD = aC
O:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(u == 4) != 0 {
		goto P
	}
Q:
	dR = m.G1
	if dR == 0 {
		goto R
	}
	ah = aE
d:
	dS = m.G1
	if dS != 0 {
		goto S
	}
	bM = 0
T:
	ai = bM
c:
	dT = m.G1
	if dT == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 36
	bU = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bU)))
	bV = *(*int32)(unsafe.Add(a, uint32(j)))
	bW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)+32))
	s = bV
	e = bW
	al = bX
	f = bY
	Q = bZ
	am = b0
	t = b1
	aG = b3
	aH = b2
	goto h
b:
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = P
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY + 4
	dZ = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(n))) = G
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = O
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 36
	m.StepsLeft = b
	return 0
i:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	u = ca
	goto j
k:
	cc = m.G0
	g = cc - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = al
	R = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 10
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = R
	cd = int32(uint32(Q)>>6) & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+40)) = uint8(cd)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(g))) = 303130
	aI = 4
	an = *(*int32)(unsafe.Add(a, uint32(e+aI)))
	aJ = 8
	ce = *(*int32)(unsafe.Add(a, uint32(an+aJ)))
	aK = 2
	cf = *(*int32)(unsafe.Add(a, uint32(an+aI)))
	aL = 28
	aM = ce<<(uint(aK)%32) + f + cf<<(uint(aK)%32) + aL
	aN = *(*int32)(unsafe.Add(a, uint32(s+aJ)))
	S = base.B2i32(uint32(aN-aL) <= uint32(aM))
	D = an
	v = aN
	ao = aM
	o = g
	goto l
m:
	if S != 0 {
		bx = s
		by = e
		bz = S
		bA = f
		aE = D
		bB = v
		bC = t
		bD = ao
		goto O
	}
	bN = *(*int64)(unsafe.Add(a, uint32(D+16)))
	aO = base.I32_wrap_i64(bN)
	bO = bN & 1
	if bO == 0 {
		goto V
	}
	aP = D + 17
W:
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	E = aO
	k = aQ
	T = aQ & 24958
	bP = bO
	goto n
V:
	aP = aO
	goto W
o:
	if T != 0 {
		ac = s
		ad = e
		bw = E
		ae = f
		aA = k
		aB = v
		af = t
		aC = T
		goto J
	}
	if base.I32_wrap_i64(bP) == 0 {
		goto X
	}
	aR = int32(uint32(E) >> 24)
Y:
	d = aR
	i = o + 20
	goto p
X:
	ci = *(*int32)(unsafe.Add(a, uint32(E+8)))
	aR = ci
	goto Y
q:
	m.StepsLeft = b - 1
	Fn8907(m, v, i, o, d)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		G = s
		H = e
		I = d
		J = f
		K = k
		L = v
		N = t
		O = i
		P = 0
		goto b
	}
	goto r
s:
	cm = *(*int32)(unsafe.Add(a, uint32(o)+36))
	p = cm
	l = base.B2i32(t == 0)
	goto t
u:
	if l != 0 {
		Z = s
		aa = e
		ab = k
		C = p
		ax = l
		ay = i
		goto D
	}
	U = base.B2i32(k&129 != 1)
	goto v
w:
	if U != 0 {
		w = U
		x = e
		y = k
		h = p
		z = l
		A = i
		goto a
	}
	cp = base.B2i32(p != 1)
	if p != 1 {
		w = cp
		x = e
		y = k
		h = p
		z = l
		A = i
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(f)))
	V = cq
	goto x
y:
	aT = 0
	cs = m.G1
	if cs == 2 {
		goto Z
	}
	q = V
aa:
	cz = m.G1
	if cz == 2 {
		goto ab
	}
	aU = aT
ac:
	cG = m.G1
	if cG != 0 {
		goto ad
	}
	aV = base.B2i32(q == 0)
ae:
	cH = m.G1
	if cH == 0 {
		goto af
	}
ag:
	cJ = m.G1
	aW = 0
	if base.B2i32(cJ == aW)|base.B2i32(aU == aW) != 0 {
		goto ah
	}
	aX = q
ai:
	aY = aX
aj:
	cM = m.G1
	if cM == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	a1 = 1
	cX = m.G1
	if cX == a1 {
		G = V
		H = e
		I = d
		J = f
		K = k
		L = p
		N = l
		O = i
		P = a1
		goto b
	}
	c = a0
	goto z
Z:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	q = cy
	goto aa
al:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aZ = 4
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + aZ
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = q
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + aZ
	a0 = 0
	goto e
ab:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aU = cF
	goto ac
ad:
	aV = aT
	goto ae
af:
	if aV != 0 {
		goto f
	}
	if q&3 != 0 {
		goto f
	}
	cI = *(*int32)(unsafe.Add(a, uint32(q)))
	if cI&31 == 7 {
		aY = q
		goto aj
	}
f:
	goto ag
ah:
	m.StepsLeft = b - 1
	cK = Fn6095(m, q, 7, 16781400, 3361)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		goto al
	}
	aX = cK
	goto ai
ak:
	a0 = aY
	goto e
A:
	a2 = base.B2i32(c != 2)
	if a2 == 0 {
		goto am
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a3&8192 != 0 {
		goto an
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c+12)))
	W = cZ
ao:
	c0 = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(c0+16)))
	if ap&1 == 0 {
		goto ap
	}
	aq = int32(uint32(ap) >> 24)
aq:
	if W < aq {
		goto ar
	}
	r = aq
as:
	a4 = 0
	a5 = base.B2i32(a4 < r)
	if a5 == a4 {
		goto at
	}
	X = c + 12
	a6 = 0
	if r != 1 {
		goto au
	}
	ar = a6
av:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c9&32 == 0 {
		goto aw
	}
	as = X
ax:
	at = ar << 2
	bd = at + f
	be = *(*int32)(unsafe.Add(a, uint32(at+as)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	bf = bd
	bg = be
	bh = at
	bi = r
	bj = ar
	bk = as
	goto B
am:
	w = c
	x = e
	y = a2
	h = 1
	z = l
	A = i
	goto a
an:
	W = int32(uint32(a3)>>15) & 127
	goto ao
ap:
	c1 = *(*int32)(unsafe.Add(a, uint32(ap+8)))
	aq = c1
	goto aq
ar:
	r = W
	goto as
at:
	w = c
	x = a5
	y = W
	h = 0
	z = l
	A = i
	goto a
au:
	a7 = c + 20
	F = 4
	a8 = a6
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = f + F
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c2&32 != 0 {
		goto az
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ba = c3
aA:
	c4 = *(*int32)(unsafe.Add(a, uint32(ba+F-4)))
	*(*int32)(unsafe.Add(a, uint32(a9-4))) = c4
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if c5&32 != 0 {
		goto aB
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(a7)))
	bb = c6
aC:
	c7 = *(*int32)(unsafe.Add(a, uint32(bb+F)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = c7
	bc = F + 8
	Y = a8 + 2
	if r&2147483646 != Y {
		F = bc
		a8 = Y
		goto ay
	}
	c8 = base.B2i32(r&1 == 0)
	if r&1 == 0 {
		w = c
		x = c8
		y = bc
		h = r
		z = Y
		A = X
		goto a
	}
	ar = Y
	goto av
az:
	ba = X
	goto aA
aB:
	bb = X
	goto aC
aw:
	da = *(*int32)(unsafe.Add(a, uint32(c+20)))
	as = da
	goto ax
C:
	bl = 0
	if d <= h {
		ai = bl
		goto c
	}
	au = d - h
	if au <= 0 {
		ai = bl
		goto c
	}
	bm = au & 7
	bn = 0
	if uint32(h-d) <= 4294967288 {
		goto aD
	}
	br = bn
aE:
	bs = 2
	bt = bm
	aw = f + (br<<(uint(bs)%32) + h<<(uint(bs)%32))
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = 2
	bu = aw + 4
	bv = bt - 1
	if bv != 0 {
		bt = bv
		aw = bu
		goto aF
	}
	ah = bu
	goto d
aD:
	bo = bn
	B = f + h<<2
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = 8589934594
	*(*int64)(unsafe.Add(a, uint32(B))) = aj
	*(*int64)(unsafe.Add(a, uint32(B+24))) = aj
	*(*int64)(unsafe.Add(a, uint32(B+16))) = aj
	bp = 8
	*(*int64)(unsafe.Add(a, uint32(B+bp))) = aj
	bq = B + 32
	av = bo + bp
	if au&2147483640 != av {
		bo = av
		B = bq
		goto aG
	}
	if bm == 0 {
		ah = bq
		goto d
	}
	br = av
	goto aE
E:
	dd = base.B2i32(d == C)
	if d == C {
		ah = ab
		goto d
	}
	az = dd
	goto F
G:
	m.StepsLeft = b - 1
	Fn8937(m, Z, aa, 0, C, d, d)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == 1 {
		G = Z
		H = aa
		I = d
		J = az
		K = ab
		L = C
		N = ax
		O = ay
		P = 2
		goto b
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	ag = bw
	goto L
M:
	m.StepsLeft = b - 1
	dj = Fn8941(m, ac, ad, ag, o, ae, af)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		G = ac
		H = ad
		I = ag
		J = ae
		K = aA
		L = aB
		N = af
		O = aC
		P = 3
		goto b
	}
	aD = dj
	goto N
P:
	bE = 0
	dn = m.G1
	if dn == 2 {
		goto aH
	}
	bF = bE
aI:
	du = m.G1
	if du == 2 {
		goto aJ
	}
	bG = bE
aK:
	dB = m.G1
	if dB == 0 {
		goto aL
	}
	aF = bF
aM:
	dD = m.G1
	bJ = 0
	if base.B2i32(dD == bJ)|base.B2i32(bG == bJ) != 0 {
		goto aN
	}
aO:
	dF = m.G1
	if dF == 0 {
		goto aP
	}
aQ:
	dQ = m.G1
	if dQ == 1 {
		G = bx
		H = by
		I = bz
		J = bA
		K = aE
		L = bB
		N = bC
		O = bD
		P = 4
		goto b
	}
	goto Q
aH:
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq - 4
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	bF = dt
	goto aI
aR:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = 0
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	bL = 4
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + bL
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = aF
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + bL
	goto aQ
aJ:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	bG = dA
	goto aK
aL:
	dC = m.G0
	bH = dC - 16
	m.G0 = bH
	bI = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = bI
	aF = bI
	goto aM
aN:
	bK = 1
	m.StepsLeft = b - 1
	Fn8596(m, aF, bK)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == bK {
		goto aR
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bM = ah
	goto T
U:
	m.G0 = o + 48
	m.StepsLeft = b
	return ai
}
func Fn9418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, aW, aX, aY, aZ, a0, g, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var b, k, e, h, T, aj, ak, z, A, ba, bb, bc, bd, be, bf, bg int32
	var p, bh, al, am, U, d, bi, an, ao, bj, bk, q, bl, B, bm, bn int32
	var bo, C, D, E, F, bp, ap, bq, V, W, G, H, br, aq, bs, bt int32
	var r, bu, I, bv, bw, bx, J, K, L, N, by, bz, ar, as, at, au int32
	var bA, av, aw, ax, O, ay, az, X, bB, bC, aA, bD, aB, P, aC, aD int32
	var aE, bE, bF, bG, bH, aF, Y, aG, aH, bI, aI, aJ, bJ, Q, Z, aa int32
	var ab, aK, aL, bK, bL, bM, bN, bO, bP, l, bQ, bR, bS, bT, bU, bV int32
	var bW, bX, ac, aM, ad, ae, R, af, ag, ah, bY, bZ, b0, b1, b2, b3 int32
	var b4, aN, b5, aO, o, aP, b6, b7, ai, aQ, aR, S, b8, aS, b9, ca int32
	var aT, i, cb, cc, cd, ce, cf, cg, ch, ci, n, cj, ck, cl, aU, cm int32
	var aV, cn, s, t, u, v, w, x, y, co, cp, cq, cr, cs, ct, j int32
	var cu, cv, cw int32
	var cx, cy, cz, cA int64
	f = 0
	aW = m.G1
	if aW == 2 {
		goto g
	}
	b = l0
	k = l1
	e = l2
	h = l3
	T = f
	aj = f
	ak = f
	z = f
	A = f
h:
	ba = m.G1
	if ba == 2 {
		goto i
	}
	p = f
j:
	bh = m.G1
	if bh == 0 {
		goto k
	}
	U = aj
	d = ak
l:
	bi = m.G1
	an = 0
	if base.B2i32(bi == an)|base.B2i32(p == an) != 0 {
		goto m
	}
	q = T
n:
	bl = m.G1
	if bl != 0 {
		goto o
	}
	B = base.B2i32(q == 0)
p:
	bm = m.G1
	if bm == 0 {
		goto q
	}
	C = q
	D = B
	E = z
	F = A
r:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
t:
	V = C
	W = D
	G = E
	H = F
u:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(p == 2) != 0 {
		goto v
	}
	r = V
w:
	bu = m.G1
	if bu != 0 {
		goto x
	}
	I = base.B2i32(r == 0)
y:
	bv = m.G1
	if bv == 0 {
		goto z
	}
	J = r
	K = I
	L = G
	N = H
A:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(p == 3) != 0 {
		goto B
	}
C:
	ar = J
	as = K
	at = L
	au = N
D:
	bA = m.G1
	if bA == 0 {
		goto E
	}
	Q = b
	Z = e
	aa = ar
	ab = as
	aK = at
	aL = au
F:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(p == 4) != 0 {
		goto G
	}
	aV = Q
H:
	cn = m.G1
	if cn == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 36
	a0 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+28))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = a1
	k = a9
	e = a2
	h = a3
	T = a4
	aj = a5
	ak = a6
	z = a7
	A = a8
	goto h
a:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = y
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = x
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 36
	m.StepsLeft = c
	return 0
i:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	p = bg
	goto j
k:
	al = m.G0
	am = al - 32
	m.G0 = am
	U = al
	d = am
	goto l
m:
	ao = 1
	m.StepsLeft = c - 1
	bj = Fn9461(m, b, k, ao)
	a = m.M
	c = m.StepsLeft
	bk = m.G1
	if bk == ao {
		s = b
		t = e
		u = T
		v = U
		w = z
		x = A
		y = 0
		goto a
	}
	q = bj
	goto n
o:
	B = U
	goto p
q:
	if B != 0 {
		V = q
		W = B
		G = z
		H = A
		goto u
	}
	bn = *(*int32)(unsafe.Add(a, uint32(q+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(q+12)))
	C = bo
	D = b + 4
	E = bn
	F = b + 276
	goto r
s:
	m.StepsLeft = c - 1
	Fn9226(m, D, F, E, C, 295)
	a = m.M
	c = m.StepsLeft
	ap = 1
	bq = m.G1
	if bq == ap {
		s = b
		t = e
		u = C
		v = D
		w = E
		x = F
		y = ap
		goto a
	}
	goto t
v:
	aq = 1
	m.StepsLeft = c - 1
	bs = Fn9461(m, b, h, aq)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == aq {
		s = b
		t = e
		u = V
		v = W
		w = G
		x = H
		y = 2
		goto a
	}
	r = bs
	goto w
x:
	I = W
	goto y
z:
	if I != 0 {
		ar = r
		as = I
		at = G
		au = H
		goto D
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r+8)))
	bx = *(*int32)(unsafe.Add(a, uint32(r+12)))
	J = bx
	K = b + 4
	L = bw
	N = b + 276
	goto A
B:
	m.StepsLeft = c - 1
	Fn9226(m, K, N, L, J, 295)
	a = m.M
	c = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		s = b
		t = e
		u = J
		v = K
		w = L
		x = N
		y = 3
		goto a
	}
	goto C
E:
	av = 4
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if aw == 161 {
		goto J
	}
	ax = 0
K:
	if aw == 48 {
		goto L
	}
	O = ax
M:
	if k == 0 {
		goto b
	}
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if ay == 108 {
		goto b
	}
	if ay != 83 {
		aA = O
		goto c
	}
b:
	if h == 0 {
		goto d
	}
	az = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if az == 108 {
		goto d
	}
	if az != 83 {
		X = O
		goto N
	}
d:
	X = O | 2
N:
	if k != 0 {
		aA = X
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e+4)))
	bC = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aB = X
	P = bB - bC
O:
	if h == 0 {
		goto P
	}
	aE = 8
	bE = *(*int32)(unsafe.Add(a, uint32(e+aE)))
	bF = *(*int32)(unsafe.Add(a, uint32(b+172)))
	bG = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bH = *(*int32)(unsafe.Add(a, uint32(h+aE)))
	aF = bF
	Y = bE
	aG = bG + bH
Q:
	aH = b + 28
	bI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = bI + 1
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aG - P
	aJ = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = Y - aJ
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aJ - aF
	bJ = *(*int32)(unsafe.Add(a, uint32(b)))
	cx = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = cy
	Q = bJ
	Z = d + 8
	aa = aB
	ab = aI
	aK = P
	aL = Y
	goto F
J:
	ax = av
	goto K
L:
	O = av
	goto M
c:
	bD = *(*int32)(unsafe.Add(a, uint32(k+8)))
	aB = aA
	P = bD
	goto O
P:
	aC = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aD = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aF = aD
	Y = aC
	aG = aC - aD
	goto Q
G:
	bL = m.G1
	if bL == 2 {
		goto R
	}
	ac = d
	aM = f
	ad = k
	ae = h
	R = Q
	af = ab
	ag = aa
	ah = Z
S:
	bY = m.G1
	if bY == 2 {
		goto T
	}
	aN = f
U:
	b5 = m.G1
	if b5 == 0 {
		goto V
	}
	o = aM
	aP = f
W:
	b6 = m.G1
	if b6 == 0 {
		goto X
	}
Y:
	b8 = m.G1
	aS = 0
	if base.B2i32(b8 == aS)|base.B2i32(aN == aS) != 0 {
		goto Z
	}
	aT = o
aa:
	i = aT
ab:
	cb = m.G1
	if cb == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cm = m.G1
	if cm == 1 {
		s = Q
		t = Z
		u = aa
		v = ab
		w = aK
		x = aL
		y = 4
		goto a
	}
	aV = aU
	goto H
R:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 32
	bP = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(l)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(l)+24))
	ac = bX
	aM = bV
	ad = bT
	ae = bU
	R = bQ
	af = bW
	ag = bR
	ah = bS
	goto S
ad:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = ac
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = o
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 32
	aU = 0
	goto e
T:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	aN = b4
	goto U
V:
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	o = aO
	aP = base.B2i32(aO == 0)
	goto W
X:
	if aP != 0 {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(o+8)))
	aQ = b7 - ai
	aR = o + ai
	S = (-12 - aR) & 3
	if uint32(aQ) < uint32(S) {
		goto f
	}
	if !(uint32(aQ-S) < 32) {
		*(*int32)(unsafe.Add(a, uint32(o+8))) = S + ai + 32
		i = S + (aR + 12)
		goto ab
	}
f:
	goto Y
Z:
	m.StepsLeft = c - 1
	b9 = Fn9181(m, R, 32, 4)
	a = m.M
	c = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		goto ad
	}
	aT = b9
	goto aa
ac:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = af
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(ag)
	cc = 123
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(cc)
	cz = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cA
	aU = i
	goto e
I:
	m.G0 = d + 32
	m.StepsLeft = c
	return aV
}
func Fn9480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, c5, c6, c7, c8, c9, e, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, d, U, i, p, k, f, bQ, a0, a1, ai int32
	var ae, aj, H, I, r, dp, dq, dr, ds, dt, du, dv, q, dw, dx, bR int32
	var b, dy, bS, bT, dz, dA, V, dB, ak, dC, dD, dE, al, am, an, ao int32
	var dF, bU, dG, a2, a3, a4, a5, dH, dI, dJ, bV, dK, bW, dL, a6, dM int32
	var bX, dN, dO, h, W, ap, aq, af, dP, a7, dQ, dR, dS, dT, dU, ar int32
	var dV, dW, dX, dY, as, at, a8, bY, dZ, d0, d1, d2, d3, d4, d5, bZ int32
	var d6, b0, L, b1, d7, d8, a9, b2, b3, au, d9, b4, b5, ea, eb, b6 int32
	var ba, ec, ed, ee, ef, eg, eh, ei, av, ej, ek, el, em, en, b7, aw int32
	var ax, ay, eo, bb, ep, eq, er, es, et, X, eu, ev, ew, ex, ey, ez int32
	var az, bc, bd, be, bf, b8, eA, eB, eC, eD, eE, eF, eG, b9, eH, ca int32
	var N, cb, eI, eJ, bg, cc, cd, aA, eK, ce, eL, eM, cf, O, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, Y, eV, eW, eX, cg, eY, Z, eZ, ch, e0 int32
	var ci, e1, e2, cj, e3, e4, ag, aa, aB, aC, e5, bh, e6, e7, e8, e9 int32
	var fa, aD, fb, fc, fd, fe, aE, aF, bi, ck, ff, fg, fh, fi, fj, fk int32
	var fl, cl, fm, cm, P, cn, fn, fo, bj, co, cp, aG, fp, cq, cr, fq int32
	var fr, cs, bk, fs, ft, fu, fv, fw, fx, fy, aH, fz, fA, fB, fC, fD int32
	var ct, cu, aI, ah, aJ, aK, fE, bl, fF, fG, fH, fI, fJ, ab, fK, fL int32
	var fM, fN, fO, fP, aL, bm, bn, bo, bp, cv, fQ, fR, fS, fT, fU, fV int32
	var fW, cw, fX, cx, Q, cy, fY, fZ, bq, cz, cA, aM, f0, cB, f1, f2 int32
	var cC, R, f3, f4, f5, f6, f7, f8, f9, ga, ac, gb, gc, gd, cD, ge int32
	var ad, gf, gg, cE, cF, gh, cG, cH, gi, br, gj, gk, gl, aN, aO, aP int32
	var aQ, aR, aS, gm, aT, gn, gp, gq, gr, gs, J, gt, gu, gv, gw, gx int32
	var gy, gz, gA, aU, bs, bt, bu, bv, bw, cI, bx, gB, gC, gD, gE, gF int32
	var gG, gH, cJ, gI, cK, S, cL, gJ, gK, by, cM, cN, aV, gL, cO, gM int32
	var gN, cP, s, gO, gP, gQ, gR, gS, gT, gU, gV, K, gW, gX, gY, cQ int32
	var gZ, bz, g0, g1, cR, bA, g2, cS, g3, cT, g4, g5, g6, aW, bB, bC int32
	var bD, bE, g7, bF, g8, g9, ha, hb, hc, l, hd, he, hf, hg, hh, hi int32
	var hj, hk, hl, hm, hn, aX, bG, bH, bI, bJ, bK, bL, bM, bN, cU, bO int32
	var ho, hp, hq, hr, hs, ht, hu, cV, hv, cW, T, cX, hw, hx, bP, cY int32
	var cZ, aY, hy, c0, hz, hA, c1, j, hB, hC, hD, hE, hF, hG, hH, hI int32
	var n, hJ, hK, hL, c2, hM, c3, hN, t, u, v, w, x, y, z, A int32
	var B, C, D, E, F, G, hO, hP, hQ, hR, hS, hT, g, hU, hV, hW int32
	var hX, hY, hZ, h0, h1, h2, h3, h4, c4, h5, h6, h7, h8, h9, aZ, ia int64
	var ib, ic, id, ie, ig int64
	o = 0
	c5 = m.G1
	if c5 == 2 {
		goto n
	}
	d = l0
	U = l1
	i = l2
	p = l3
	k = l4
	f = l5
	bQ = o
	a0 = o
	a1 = o
	ai = o
	ae = o
	aj = o
	H = o
	I = o
	r = o
o:
	dp = m.G1
	if dp == 2 {
		goto p
	}
	q = o
q:
	dw = m.G1
	if dw == 0 {
		goto r
	}
	b = bQ
s:
	dy = m.G1
	bS = 0
	if base.B2i32(dy == bS)|base.B2i32(q == bS) != 0 {
		goto t
	}
	V = a0
u:
	dB = m.G1
	if dB != 0 {
		goto v
	}
	ak = base.B2i32(V == 0)
w:
	dC = m.G1
	if dC == 0 {
		goto x
	}
	al = V
	am = ak
	an = ai
	ao = aj
y:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(q == 1) != 0 {
		goto z
	}
A:
	a2 = al
	a3 = am
	a4 = an
	a5 = ao
B:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(q == 2) != 0 {
		goto C
	}
D:
	dJ = m.G1
	if dJ == 0 {
		goto E
	}
	h = a2
	W = a3
	ap = a4
	aq = ae
	af = a5
F:
	dP = m.G1
	if base.B2i32(dP == 0)|base.B2i32(q == 3) != 0 {
		goto G
	}
H:
	en = m.G1
	if en == 0 {
		goto I
	}
	aw = p
	ax = ap
	ay = aq
J:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(q == 4) != 0 {
		goto K
	}
	Z = af
L:
	eZ = m.G1
	if eZ == 0 {
		goto M
	}
	ag = aw
	aa = W
	aB = ax
	aC = ay
N:
	e5 = m.G1
	if base.B2i32(e5 == 0)|base.B2i32(q == 5) != 0 {
		goto O
	}
P:
	fD = m.G1
	if fD == 0 {
		goto Q
	}
	aI = aB
	ah = aC
	aJ = H
	aK = I
R:
	fE = m.G1
	if base.B2i32(fE == 0)|base.B2i32(q == 6) != 0 {
		goto S
	}
	ad = ag
T:
	gf = m.G1
	if gf == 0 {
		goto U
	}
	aN = k
	aO = aa
	aP = aI
	aQ = aJ
	aR = aK
	aS = r
V:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(q == 7) != 0 {
		goto W
	}
	bz = ad
X:
	g0 = m.G1
	if g0 == 0 {
		goto Y
	}
	aW = d
	bB = i
	bC = aN
	bD = f
	bE = h
Z:
	g7 = m.G1
	if base.B2i32(g7 == 0)|base.B2i32(q == 8) != 0 {
		goto aa
	}
	c3 = aW
ab:
	hN = m.G1
	if hN == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 60
	c9 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(e)))
	db = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+16))
	de = *(*int32)(unsafe.Add(a, uint32(e)+20))
	df = *(*int32)(unsafe.Add(a, uint32(e)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(e)+28))
	dh = *(*int32)(unsafe.Add(a, uint32(e)+32))
	di = *(*int32)(unsafe.Add(a, uint32(e)+36))
	dj = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dk = *(*int32)(unsafe.Add(a, uint32(e)+44))
	dl = *(*int32)(unsafe.Add(a, uint32(e)+48))
	dm = *(*int32)(unsafe.Add(a, uint32(e)+52))
	dn = *(*int32)(unsafe.Add(a, uint32(e)+56))
	do = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = da
	U = do
	i = db
	p = dc
	k = dd
	f = de
	bQ = df
	a0 = dg
	a1 = dh
	ai = di
	ae = dj
	aj = dk
	H = dl
	I = dm
	r = dn
	goto o
a:
	hO = m.G2
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	*(*int32)(unsafe.Add(a, uint32(hP))) = G
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS + 4
	hT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(hT)))
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = B
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = C
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = F
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 60
	m.StepsLeft = c
	return 0
p:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 4
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	q = dv
	goto q
r:
	dx = m.G0
	bR = dx - 144
	m.G0 = bR
	b = bR
	goto s
t:
	bT = 1
	m.StepsLeft = c - 1
	dz = Fn9461(m, d, U, bT)
	a = m.M
	c = m.StepsLeft
	dA = m.G1
	if dA == bT {
		t = d
		u = i
		v = p
		w = k
		x = f
		y = a0
		z = a1
		A = ai
		B = ae
		C = aj
		D = H
		E = I
		F = r
		G = 0
		goto a
	}
	V = dz
	goto u
v:
	ak = a1
	goto w
x:
	if ak != 0 {
		a2 = V
		a3 = ak
		a4 = ai
		a5 = aj
		goto B
	}
	dD = *(*int32)(unsafe.Add(a, uint32(V+8)))
	dE = *(*int32)(unsafe.Add(a, uint32(V+12)))
	al = dE
	am = d + 4
	an = d + 276
	ao = dD
	goto y
z:
	m.StepsLeft = c - 1
	Fn9226(m, am, an, ao, al, 295)
	a = m.M
	c = m.StepsLeft
	bU = 1
	dG = m.G1
	if dG == bU {
		t = d
		u = i
		v = p
		w = k
		x = f
		y = al
		z = am
		A = an
		B = ae
		C = ao
		D = H
		E = I
		F = r
		G = bU
		goto a
	}
	goto A
C:
	m.StepsLeft = c - 1
	Fn9481(m, d, U, 0)
	a = m.M
	c = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		t = d
		u = i
		v = p
		w = k
		x = f
		y = a2
		z = a3
		A = a4
		B = ae
		C = a5
		D = H
		E = I
		F = r
		G = 2
		goto a
	}
	goto D
E:
	bV = p + 2
	dK = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	bW = 1
	dL = dK | bW
	*(*uint16)(unsafe.Add(a, uint32(bV))) = uint16(dL)
	a6 = d + 28
	dM = *(*int32)(unsafe.Add(a, uint32(a6)))
	bX = dM + bW
	*(*int32)(unsafe.Add(a, uint32(a6))) = bX
	dN = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	h = a6
	W = dO
	ap = dN
	aq = b + 136
	af = bX
	goto F
G:
	a7 = 0
	dQ = m.G1
	if dQ == 2 {
		goto ad
	}
	as = aq
	at = W
	a8 = p
	bY = a7
ae:
	dZ = m.G1
	if dZ == 2 {
		goto af
	}
	bZ = a7
ag:
	d6 = m.G1
	if d6 == 0 {
		goto ah
	}
	L = bY
	b1 = a7
ai:
	d7 = m.G1
	if d7 == 0 {
		goto aj
	}
ak:
	d9 = m.G1
	b4 = 0
	if base.B2i32(d9 == b4)|base.B2i32(bZ == b4) != 0 {
		goto al
	}
	b6 = L
am:
	ba = b6
an:
	ec = m.G1
	if ec == 0 {
		goto ao
	}
b:
	em = m.G1
	if em == 1 {
		t = d
		u = i
		v = p
		w = k
		x = f
		y = h
		z = W
		A = ap
		B = aq
		C = af
		D = H
		E = I
		F = r
		G = 3
		goto a
	}
	goto H
ad:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 16
	dU = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dU)))
	dV = *(*int32)(unsafe.Add(a, uint32(ar)))
	dW = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	dY = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = dV
	at = dY
	a8 = dW
	bY = dX
	goto ae
ap:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(av))) = as
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = L
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 16
	goto b
af:
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 - 4
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	bZ = d5
	goto ag
ah:
	b0 = *(*int32)(unsafe.Add(a, uint32(at)))
	L = b0
	b1 = base.B2i32(b0 == 0)
	goto ai
aj:
	if b1 != 0 {
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(L+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(L+8)))
	b2 = d8 - a9
	b3 = L + a9
	au = (-12 - b3) & 3
	if uint32(b2) < uint32(au) {
		goto c
	}
	if !(uint32(b2-au) < 4) {
		*(*int32)(unsafe.Add(a, uint32(L+8))) = au + a9 + 4
		ba = au + (b3 + 12)
		goto an
	}
c:
	goto ak
al:
	b5 = 4
	m.StepsLeft = c - 1
	ea = Fn9181(m, at, b5, b5)
	a = m.M
	c = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto ap
	}
	b6 = ea
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = ba
	*(*int32)(unsafe.Add(a, uint32(as))) = 1
	*(*int32)(unsafe.Add(a, uint32(ba))) = a8
	goto b
I:
	hX = *(*int64)(unsafe.Add(a, uint32(p+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = hX
	hY = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = hY
	if ap == 121 {
		goto aq
	}
	b7 = 0
ar:
	aw = b7
	ax = b + 80
	ay = b + 72
	goto J
aq:
	b7 = 4
	goto ar
K:
	bb = 0
	ep = m.G1
	if ep == 2 {
		goto as
	}
	az = W
	bc = af
	bd = aw
	be = ax
	bf = ay
	b8 = bb
at:
	eA = m.G1
	if eA == 2 {
		goto au
	}
	b9 = bb
av:
	eH = m.G1
	if eH == 0 {
		goto aw
	}
	N = b8
	cb = bb
ax:
	eI = m.G1
	if eI == 0 {
		goto ay
	}
az:
	eK = m.G1
	ce = 0
	if base.B2i32(eK == ce)|base.B2i32(b9 == ce) != 0 {
		goto aA
	}
	cf = N
aB:
	O = cf
aC:
	eN = m.G1
	if eN == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	eY = m.G1
	if eY == 1 {
		t = d
		u = i
		v = aw
		w = k
		x = f
		y = h
		z = W
		A = ax
		B = ay
		C = af
		D = H
		E = I
		F = r
		G = 4
		goto a
	}
	Z = cg
	goto L
as:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 24
	et = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = *(*int32)(unsafe.Add(a, uint32(X)))
	ev = *(*int32)(unsafe.Add(a, uint32(X)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(X)+12))
	ex = *(*int32)(unsafe.Add(a, uint32(X)+16))
	ey = *(*int32)(unsafe.Add(a, uint32(X)+20))
	ez = *(*int32)(unsafe.Add(a, uint32(X)+4))
	az = eu
	bc = ez
	bd = ev
	be = ew
	bf = ex
	b8 = ey
	goto at
aE:
	eP = m.G2
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = 0
	eR = m.G2
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eT + 4
	eU = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = az
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = bf
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = N
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 24
	cg = 0
	goto d
au:
	eB = m.G2
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eD - 4
	eE = m.G2
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	b9 = eG
	goto av
aw:
	ca = *(*int32)(unsafe.Add(a, uint32(az)))
	N = ca
	cb = base.B2i32(ca == 0)
	goto ax
ay:
	if cb != 0 {
		goto e
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(N+4)))
	bg = *(*int32)(unsafe.Add(a, uint32(N+8)))
	cc = eJ - bg
	cd = N + bg
	aA = (-12 - cd) & 3
	if uint32(cc) < uint32(aA) {
		goto e
	}
	if !(uint32(cc-aA) < 24) {
		*(*int32)(unsafe.Add(a, uint32(N+8))) = aA + bg + 24
		O = aA + (cd + 12)
		goto aC
	}
e:
	goto az
aA:
	m.StepsLeft = c - 1
	eL = Fn9181(m, az, 24, 4)
	a = m.M
	c = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		goto aE
	}
	cf = eL
	goto aB
aD:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = bc
	*(*uint16)(unsafe.Add(a, uint32(O)+2)) = uint16(bd)
	eO = 141
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(eO)
	hZ = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = h0
	cg = O
	goto d
M:
	ch = f + 2
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	ci = 1
	e1 = e0 | ci
	*(*uint16)(unsafe.Add(a, uint32(ch))) = uint16(e1)
	e2 = *(*int32)(unsafe.Add(a, uint32(h)))
	cj = e2 + ci
	*(*int32)(unsafe.Add(a, uint32(h))) = cj
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	e4 = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = cj
	aa = e4
	aB = e3
	aC = b + 136
	goto N
O:
	bh = 0
	e6 = m.G1
	if e6 == 2 {
		goto aF
	}
	aE = aC
	aF = aa
	bi = f
	ck = bh
aG:
	ff = m.G1
	if ff == 2 {
		goto aH
	}
	cl = bh
aI:
	fm = m.G1
	if fm == 0 {
		goto aJ
	}
	P = ck
	cn = bh
aK:
	fn = m.G1
	if fn == 0 {
		goto aL
	}
aM:
	fp = m.G1
	cq = 0
	if base.B2i32(fp == cq)|base.B2i32(cl == cq) != 0 {
		goto aN
	}
	cs = P
aO:
	bk = cs
aP:
	fs = m.G1
	if fs == 0 {
		goto aQ
	}
f:
	fC = m.G1
	if fC == 1 {
		t = d
		u = i
		v = ag
		w = k
		x = f
		y = h
		z = aa
		A = aB
		B = aC
		C = Z
		D = H
		E = I
		F = r
		G = 5
		goto a
	}
	goto P
aF:
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 - 16
	fa = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fa)))
	fb = *(*int32)(unsafe.Add(a, uint32(aD)))
	fc = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	aE = fb
	aF = fe
	bi = fc
	ck = fd
	goto aG
aR:
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = 0
	fv = m.G2
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx + 4
	fy = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aE
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = bi
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = P
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB + 16
	goto f
aH:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	cl = fl
	goto aI
aJ:
	cm = *(*int32)(unsafe.Add(a, uint32(aF)))
	P = cm
	cn = base.B2i32(cm == 0)
	goto aK
aL:
	if cn != 0 {
		goto g
	}
	fo = *(*int32)(unsafe.Add(a, uint32(P+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(P+8)))
	co = fo - bj
	cp = P + bj
	aG = (-12 - cp) & 3
	if uint32(co) < uint32(aG) {
		goto g
	}
	if !(uint32(co-aG) < 4) {
		*(*int32)(unsafe.Add(a, uint32(P+8))) = aG + bj + 4
		bk = aG + (cp + 12)
		goto aP
	}
g:
	goto aM
aN:
	cr = 4
	m.StepsLeft = c - 1
	fq = Fn9181(m, aF, cr, cr)
	a = m.M
	c = m.StepsLeft
	fr = m.G1
	if fr == 1 {
		goto aR
	}
	cs = fq
	goto aO
aQ:
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bk
	*(*int32)(unsafe.Add(a, uint32(aE))) = 1
	*(*int32)(unsafe.Add(a, uint32(bk))) = bi
	goto f
Q:
	ct = f + 8
	h1 = *(*int64)(unsafe.Add(a, uint32(ct)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h1
	h2 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h2
	if aB == 121 {
		goto aS
	}
	cu = 0
aT:
	aI = cu
	ah = ct
	aJ = b - -64
	aK = b + 56
	goto R
aS:
	cu = 4
	goto aT
S:
	bl = 0
	fF = m.G1
	if fF == 2 {
		goto aU
	}
	aL = aa
	bm = ag
	bn = aI
	bo = aJ
	bp = aK
	cv = bl
aV:
	fQ = m.G1
	if fQ == 2 {
		goto aW
	}
	cw = bl
aX:
	fX = m.G1
	if fX == 0 {
		goto aY
	}
	Q = cv
	cy = bl
aZ:
	fY = m.G1
	if fY == 0 {
		goto a0
	}
a1:
	f0 = m.G1
	cB = 0
	if base.B2i32(f0 == cB)|base.B2i32(cw == cB) != 0 {
		goto a2
	}
	cC = Q
a3:
	R = cC
a4:
	f3 = m.G1
	if f3 == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ge = m.G1
	if ge == 1 {
		t = d
		u = i
		v = ag
		w = k
		x = f
		y = h
		z = aa
		A = aI
		B = ah
		C = Z
		D = aJ
		E = aK
		F = r
		G = 6
		goto a
	}
	ad = cD
	goto T
aU:
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI - 24
	fJ = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(fJ)))
	fK = *(*int32)(unsafe.Add(a, uint32(ab)))
	fL = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	fM = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	fN = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	fP = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aL = fK
	bm = fP
	bn = fL
	bo = fM
	bp = fN
	cv = fO
	goto aV
a6:
	f5 = m.G2
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = 0
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 4
	ga = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ga)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = aL
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bm
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bn
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = bo
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = bp
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = Q
	gb = m.G2
	gc = m.G2
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	*(*int32)(unsafe.Add(a, uint32(gb))) = gd + 24
	cD = 0
	goto h
aW:
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT - 4
	fU = m.G2
	fV = *(*int32)(unsafe.Add(a, uint32(fU)))
	fW = *(*int32)(unsafe.Add(a, uint32(fV)))
	cw = fW
	goto aX
aY:
	cx = *(*int32)(unsafe.Add(a, uint32(aL)))
	Q = cx
	cy = base.B2i32(cx == 0)
	goto aZ
a0:
	if cy != 0 {
		goto i
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	cz = fZ - bq
	cA = Q + bq
	aM = (-12 - cA) & 3
	if uint32(cz) < uint32(aM) {
		goto i
	}
	if !(uint32(cz-aM) < 24) {
		*(*int32)(unsafe.Add(a, uint32(Q+8))) = aM + bq + 24
		R = aM + (cA + 12)
		goto a4
	}
i:
	goto a1
a2:
	m.StepsLeft = c - 1
	f1 = Fn9181(m, aL, 24, 4)
	a = m.M
	c = m.StepsLeft
	f2 = m.G1
	if f2 == 1 {
		goto a6
	}
	cC = f1
	goto a3
a5:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = bm
	*(*uint16)(unsafe.Add(a, uint32(R)+2)) = uint16(bn)
	f4 = 141
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(f4)
	h3 = *(*int64)(unsafe.Add(a, uint32(bp)))
	*(*int64)(unsafe.Add(a, uint32(R)+16)) = h3
	h4 = *(*int64)(unsafe.Add(a, uint32(bo)))
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = h4
	cD = R
	goto h
U:
	gg = *(*int32)(unsafe.Add(a, uint32(h)))
	cE = gg + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cE
	cF = 8
	gh = *(*int32)(unsafe.Add(a, uint32(k+cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(k+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gh - cG
	cH = d + 172
	gi = *(*int32)(unsafe.Add(a, uint32(cH)))
	br = cG - gi
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	c4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c4
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = br
	gj = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	gk = *(*int32)(unsafe.Add(a, uint32(ad+cF)))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = gj + gk - br
	gl = *(*int32)(unsafe.Add(a, uint32(d)))
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h5
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c4
	h6 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h6
	aN = gl
	aO = cH
	aP = cE
	aQ = b + 48
	aR = b + 40
	aS = b + 32
	goto V
W:
	aT = 0
	gn = m.G1
	if gn == 2 {
		goto a7
	}
	aU = aN
	bs = aP
	bt = aQ
	bu = aR
	bv = ad
	bw = aS
	cI = aT
	bx = aT
a8:
	gB = m.G1
	if gB == 2 {
		goto a9
	}
	cJ = aT
ba:
	gI = m.G1
	if gI == 0 {
		goto bb
	}
	S = cI
	cL = aT
bc:
	gJ = m.G1
	if gJ == 0 {
		goto bd
	}
be:
	gL = m.G1
	cO = 0
	if base.B2i32(gL == cO)|base.B2i32(cJ == cO) != 0 {
		goto bf
	}
	cP = S
bg:
	s = cP
bh:
	gO = m.G1
	if gO == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	gZ = m.G1
	if gZ == 1 {
		t = d
		u = i
		v = ad
		w = aN
		x = f
		y = h
		z = aO
		A = aP
		B = ah
		C = Z
		D = aQ
		E = aR
		F = aS
		G = 7
		goto a
	}
	bz = cQ
	goto X
a7:
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr - 32
	gs = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(gs)))
	gt = *(*int32)(unsafe.Add(a, uint32(J)))
	gu = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gw = *(*int32)(unsafe.Add(a, uint32(J)+16))
	gx = *(*int32)(unsafe.Add(a, uint32(J)+20))
	gy = *(*int32)(unsafe.Add(a, uint32(J)+24))
	gz = *(*int32)(unsafe.Add(a, uint32(J)+28))
	gA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aU = gt
	bs = gA
	bt = gv
	bu = gw
	bv = gx
	bw = gy
	cI = gz
	bx = gu
	goto a8
bj:
	gQ = m.G2
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = 0
	gS = m.G2
	gT = m.G2
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gS))) = gU + 4
	gV = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(gV)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aU
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bx
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = bu
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(K)+24)) = bw
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = S
	gW = m.G2
	gX = m.G2
	gY = *(*int32)(unsafe.Add(a, uint32(gX)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gY + 32
	cQ = 0
	goto j
a9:
	gC = m.G2
	gD = m.G2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(gC))) = gE - 4
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)))
	cJ = gH
	goto ba
bb:
	cK = *(*int32)(unsafe.Add(a, uint32(aU)))
	S = cK
	cL = base.B2i32(cK == 0)
	goto bc
bd:
	if cL != 0 {
		goto k
	}
	gK = *(*int32)(unsafe.Add(a, uint32(S+4)))
	by = *(*int32)(unsafe.Add(a, uint32(S+8)))
	cM = gK - by
	cN = S + by
	aV = (-12 - cN) & 3
	if uint32(cM) < uint32(aV) {
		goto k
	}
	if !(uint32(cM-aV) < 36) {
		*(*int32)(unsafe.Add(a, uint32(S+8))) = aV + by + 36
		s = aV + (cN + 12)
		goto bh
	}
k:
	goto be
bf:
	m.StepsLeft = c - 1
	gM = Fn9181(m, aU, 36, 4)
	a = m.M
	c = m.StepsLeft
	gN = m.G1
	if gN == 1 {
		goto bj
	}
	cP = gM
	goto bg
bi:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = bv
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = bs
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(bx)
	gP = 47
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(gP)
	h7 = *(*int64)(unsafe.Add(a, uint32(bw)))
	*(*int64)(unsafe.Add(a, uint32(s)+28)) = h7
	h8 = *(*int64)(unsafe.Add(a, uint32(bu)))
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = h9
	cQ = s
	goto j
Y:
	g1 = *(*int32)(unsafe.Add(a, uint32(h)))
	cR = g1 + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	aZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	bA = 8
	g2 = *(*int32)(unsafe.Add(a, uint32(i+bA)))
	cS = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = g2 - cS
	g3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cS - g3
	cT = *(*int32)(unsafe.Add(a, uint32(U+bA)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cT
	g4 = *(*int32)(unsafe.Add(a, uint32(f+12)))
	g5 = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g4 + (g5 - cT)
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aZ
	g6 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aZ
	ia = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ia
	ib = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ib
	aW = g6
	bB = b + 24
	bC = cR
	bD = b + 16
	bE = b + bA
	goto Z
aa:
	bF = 0
	g8 = m.G1
	if g8 == 2 {
		goto bk
	}
	aX = aW
	bG = bC
	bH = bB
	bI = bD
	bJ = U
	bK = bE
	bL = Z
	bM = bz
	bN = b
	cU = bF
	bO = 1
bl:
	ho = m.G1
	if ho == 2 {
		goto bm
	}
	cV = bF
bn:
	hv = m.G1
	if hv == 0 {
		goto bo
	}
	T = cU
	cX = bF
bp:
	hw = m.G1
	if hw == 0 {
		goto bq
	}
br:
	hy = m.G1
	c0 = 0
	if base.B2i32(hy == c0)|base.B2i32(cV == c0) != 0 {
		goto bs
	}
	c1 = T
bt:
	j = c1
bu:
	hB = m.G1
	if hB == 0 {
		goto bv
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hM = m.G1
	if hM == 1 {
		t = aW
		u = bB
		v = bz
		w = bC
		x = bD
		y = bE
		z = aO
		A = aP
		B = ah
		C = Z
		D = aQ
		E = aR
		F = aS
		G = 8
		goto a
	}
	c3 = c2
	goto ab
bk:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 44
	hc = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(hc)))
	hd = *(*int32)(unsafe.Add(a, uint32(l)))
	he = *(*int32)(unsafe.Add(a, uint32(l)+8))
	hf = *(*int32)(unsafe.Add(a, uint32(l)+12))
	hg = *(*int32)(unsafe.Add(a, uint32(l)+16))
	hh = *(*int32)(unsafe.Add(a, uint32(l)+20))
	hi = *(*int32)(unsafe.Add(a, uint32(l)+24))
	hj = *(*int32)(unsafe.Add(a, uint32(l)+28))
	hk = *(*int32)(unsafe.Add(a, uint32(l)+32))
	hl = *(*int32)(unsafe.Add(a, uint32(l)+36))
	hm = *(*int32)(unsafe.Add(a, uint32(l)+40))
	hn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aX = hd
	bG = hn
	bH = hf
	bI = hg
	bJ = hh
	bK = hi
	bL = hj
	bM = hk
	bN = hl
	cU = hm
	bO = he
	goto bl
bw:
	hD = m.G2
	hE = *(*int32)(unsafe.Add(a, uint32(hD)))
	*(*int32)(unsafe.Add(a, uint32(hE))) = 0
	hF = m.G2
	hG = m.G2
	hH = *(*int32)(unsafe.Add(a, uint32(hG)))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hH + 4
	hI = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bG
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bH
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bI
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bJ
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = bK
	*(*int32)(unsafe.Add(a, uint32(n)+28)) = bL
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = bM
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = bN
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = T
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL + 44
	c2 = 0
	goto l
bm:
	hp = m.G2
	hq = m.G2
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hr - 4
	hs = m.G2
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	cV = hu
	goto bn
bo:
	cW = *(*int32)(unsafe.Add(a, uint32(aX)))
	T = cW
	cX = base.B2i32(cW == 0)
	goto bp
bq:
	if cX != 0 {
		goto m
	}
	hx = *(*int32)(unsafe.Add(a, uint32(T+4)))
	bP = *(*int32)(unsafe.Add(a, uint32(T+8)))
	cY = hx - bP
	cZ = T + bP
	aY = (-12 - cZ) & 3
	if uint32(cY) < uint32(aY) {
		goto m
	}
	if !(uint32(cY-aY) < 52) {
		*(*int32)(unsafe.Add(a, uint32(T+8))) = aY + bP + 52
		j = aY + (cZ + 12)
		goto bu
	}
m:
	goto br
bs:
	m.StepsLeft = c - 1
	hz = Fn9181(m, aX, 52, 4)
	a = m.M
	c = m.StepsLeft
	hA = m.G1
	if hA == 1 {
		goto bw
	}
	c1 = hz
	goto bt
bv:
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = bM
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = bL
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = bJ
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = bG
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(bO)
	hC = 68
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(hC)
	ic = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(j)+44)) = ic
	id = *(*int64)(unsafe.Add(a, uint32(bK)))
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = id
	ie = *(*int64)(unsafe.Add(a, uint32(bI)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ie
	ig = *(*int64)(unsafe.Add(a, uint32(bH)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ig
	c2 = j
	goto l
ac:
	m.G0 = b + 144
	m.StepsLeft = c
	return c3
}
func Fn9530(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, cc, cd, ce, cf, cg, f, ch, ci, cj, ck, cl, cm, cn, co, cp int32
	var cq, cr, cs, b, k, ax, ay, az, a5, a6, aA, I, J, aB, K, ct int32
	var cu, cv, cw, cx, cy, cz, l, cA, cB, a7, cC, V, d, cD, a8, cE int32
	var a9, cF, cG, Q, W, R, S, g, h, cH, ba, cI, bb, cJ, cK, cL int32
	var bc, bd, cM, L, aC, N, X, cN, cO, be, cP, Y, Z, aa, ab, cQ int32
	var cR, cS, cT, cU, cV, ac, cW, cX, cY, cZ, ad, aD, aE, aF, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, bf, bg, c8, c9, bh, da, db, dc, dd, de int32
	var df, dg, ae, dh, di, dj, bi, bj, dk, aG, dl, bk, bl, e, bm, aH int32
	var af, A, dm, dn, do, dp, aI, bn, dq, aJ, aK, aL, dr, ds, bo, dt int32
	var aM, du, bp, dv, bq, ag, aN, ah, aO, dw, dx, br, B, bs, bt, dy int32
	var dz, bu, bv, dA, bw, ai, C, D, dB, bx, dC, dD, dE, dF, dG, by int32
	var dH, dI, aj, T, dJ, dK, dL, dM, dN, dO, dP, bz, dQ, dR, bA, dS int32
	var dT, bB, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, bC, d4, d5, d6 int32
	var bD, d7, ak, d8, d9, O, ea, eb, bE, ec, U, ed, ee, ef, al, eg int32
	var am, an, eh, ei, aP, ao, ej, ap, ek, el, em, bF, bG, bH, E, bI int32
	var aQ, aR, aS, aT, en, bJ, eo, bK, ep, aq, eq, bL, er, es, aU, bM int32
	var ar, as, at, aV, aW, et, au, eu, ev, ew, ex, ey, F, ez, eA, eB int32
	var eC, eD, eE, eF, av, aX, aY, aZ, a0, bN, a1, eG, eH, eI, eJ, eK int32
	var eL, eM, bO, eN, bP, G, bQ, eO, eP, a2, bR, bS, aw, eQ, bT, eR int32
	var eS, bU, z, eT, eU, eV, eW, eX, eY, eZ, e0, H, e1, e2, e3, bV int32
	var e4, a3, e5, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, e6, b7 int32
	var e7, e8, e9, fa, fb, fc, fd, b8, fe, ff, fg, fh, fi, fj, fk, b9 int32
	var fl, fm, P, a4, fn, ca, fo, fp, fq, fr, fs, ft, fu, fv, cb, fw int32
	var fx, fy, fz, fA, fB, fC, n, o, p, q, r, s, t, u, v, w int32
	var x, y, fD, fE, fF, fG, fH, fI, i, fJ, fK, fL int32
	var fM, fN, fO, fP int64
	_ = fo
	j = 0
	cc = m.G1
	if cc == 2 {
		goto g
	}
	b = l0
	k = l1
	ax = j
	ay = j
	az = j
	a5 = j
	a6 = j
	aA = j
	I = j
	J = j
	aB = j
	K = j
h:
	ct = m.G1
	if ct == 2 {
		goto i
	}
	l = j
j:
	cA = m.G1
	if cA == 0 {
		goto k
	}
	V = a5
	d = a6
l:
	cD = m.G1
	if cD == 0 {
		goto m
	}
	Q = ax
	W = ay
	R = az
	S = V
	g = aA
	h = aB
n:
	cH = m.G1
	if Q != 0 {
		goto o
	}
	ba = 1
p:
	if ba != 0 {
		goto q
	}
	bG = k
	bH = Q
	E = W
	bI = R
	aQ = S
	aR = I
	aS = J
	aT = K
r:
	en = m.G1
	if en == 0 {
		goto s
	}
	ar = b
	as = bG
	at = bH
	aV = bI
	aW = g
t:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(l == 7) != 0 {
		goto u
	}
	a3 = ar
v:
	e5 = m.G1
	if e5 == 0 {
		goto w
	}
	bW = a3
	bX = as
	bY = at
	bZ = E
	b0 = aV
	b1 = aQ
	b2 = aW
	b3 = aR
	b4 = aS
	b5 = h
	b6 = aT
x:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(l == 8) != 0 {
		goto y
	}
z:
	fC = m.G1
	if fC == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 48
	cg = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cn = *(*int32)(unsafe.Add(a, uint32(f)+28))
	co = *(*int32)(unsafe.Add(a, uint32(f)+32))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+36))
	cq = *(*int32)(unsafe.Add(a, uint32(f)+40))
	cr = *(*int32)(unsafe.Add(a, uint32(f)+44))
	cs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = ch
	k = cs
	ax = ci
	ay = cj
	az = ck
	a5 = cl
	a6 = cm
	aA = cn
	I = co
	J = cp
	aB = cq
	K = cr
	goto h
a:
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = y
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 4
	fI = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = t
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = x
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL + 48
	m.StepsLeft = c
	return 0
i:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	l = cz
	goto j
k:
	cB = m.G0
	a7 = cB - 32
	m.G0 = a7
	cC = *(*int32)(unsafe.Add(a, uint32(b+184)))
	V = base.B2i32(cC != 165)
	d = a7
	goto l
m:
	if V != 0 {
		bW = b
		bX = k
		bY = ax
		bZ = ay
		b0 = az
		b1 = V
		b2 = aA
		b3 = I
		b4 = J
		b5 = aB
		b6 = K
		goto x
	}
	a8 = b + 192
	cE = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = b + 188
	cF = *(*int32)(unsafe.Add(a, uint32(a9)))
	cG = *(*int32)(unsafe.Add(a, uint32(b+196)))
	Q = base.B2i32(cG != 69)
	W = 0
	R = a8
	S = a9
	g = cF
	h = cE
	goto n
o:
	ba = cH
	goto p
q:
	cI = m.G1
	bb = 0
	if base.B2i32(cI == bb)|base.B2i32(l == bb) != 0 {
		goto B
	}
C:
	cK = m.G1
	if cK == 0 {
		goto D
	}
	L = Q
	aC = W
	N = R
	X = S
E:
	cN = m.G1
	if cN == 0 {
		goto F
	}
	Y = aC
	Z = I
	aa = J
	ab = K
G:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(l == 1) != 0 {
		goto H
	}
	aG = Y
I:
	dl = m.G1
	if dl == 0 {
		goto J
	}
	bl = Z
K:
	e = aG
	bm = X
	aH = bl
	af = aa
	A = ab
L:
	dm = m.G1
	if dm == 0 {
		goto M
	}
	aJ = L
	aK = N
	aL = bm
N:
	dr = m.G1
	if dr == 0 {
		goto O
	}
	ag = aJ
	aN = aK
	ah = aL
	aO = aH
P:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(l == 2) != 0 {
		goto Q
	}
R:
	br = ag
	B = aN
	bs = ah
	bt = aO
S:
	dy = m.G1
	if dy == 0 {
		goto T
	}
	ai = br
	C = bs
	D = bt
U:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(l == 3) != 0 {
		goto V
	}
	ak = ai
W:
	d8 = m.G1
	if d8 == 0 {
		goto X
	}
	O = af
Y:
	ea = m.G1
	if ea == 0 {
		goto Z
	}
	U = ak
aa:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(l == 4) != 0 {
		goto ab
	}
	al = k
ac:
	eg = m.G1
	if eg == 0 {
		goto ad
	}
	am = al
	an = U
ae:
	eh = m.G1
	if base.B2i32(eh == 0)|base.B2i32(l == 5) != 0 {
		goto af
	}
ag:
	aP = am
	ao = an
b:
	ej = m.G1
	if ej != 0 {
		goto ah
	}
	ap = d + 24
ai:
	ek = m.G1
	if base.B2i32(ek == 0)|base.B2i32(l == 6) != 0 {
		goto aj
	}
	bF = e
ak:
	bG = ap
	bH = ao
	E = bF
	bI = B
	aQ = C
	aR = D
	aS = O
	aT = A
	goto r
B:
	m.StepsLeft = c - 1
	Fn9370(m, b)
	a = m.M
	c = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		n = b
		o = k
		p = Q
		q = W
		r = R
		s = S
		t = g
		u = I
		v = J
		w = h
		x = K
		y = 0
		goto a
	}
	goto C
D:
	cL = *(*int32)(unsafe.Add(a, uint32(R)))
	bc = *(*int32)(unsafe.Add(a, uint32(S)))
	bd = b + 32
	cM = *(*int32)(unsafe.Add(a, uint32(bd)))
	L = cL
	aC = base.B2i32(bc != cM)
	N = bc
	X = bd
	goto E
F:
	if aC != 0 {
		goto al
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if cO == L {
		be = b + 40
		cP = *(*int32)(unsafe.Add(a, uint32(be)))
		e = cP
		bm = be
		aH = I
		af = J
		A = K
		goto L
	}
al:
	Y = b + 4
	Z = b + 40
	aa = b + 364
	ab = L - N
	goto G
H:
	cR = m.G1
	if cR == 2 {
		goto am
	}
	ad = Y
	aD = aa
	aE = N
	aF = ab
an:
	c0 = m.G1
	c1 = m.G1
	if c1 == 2 {
		goto ao
	}
	bf = 0
ap:
	if base.B2i32(c0 == 0)|base.B2i32(bf == 0) != 0 {
		goto aq
	}
	bh = ad
ar:
	da = m.G1
	if da == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bj = 1
	dk = m.G1
	if dk == bj {
		n = b
		o = k
		p = L
		q = Y
		r = N
		s = X
		t = g
		u = Z
		v = aa
		w = h
		x = ab
		y = bj
		goto a
	}
	aG = bi
	goto I
am:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 16
	cV = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(ac)))
	cX = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	cY = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ad = cW
	aD = cX
	aE = cY
	aF = cZ
	goto an
at:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bg
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = aF
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 16
	bi = 0
	goto c
ao:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	bf = c7
	goto ap
aq:
	bg = 0
	m.StepsLeft = c - 1
	c8 = Fn9220(m, ad, aD, aE, aF, bg)
	a = m.M
	c = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto at
	}
	bh = c8
	goto ar
as:
	bi = bh
	goto c
J:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG
	bk = b + 36
	*(*int32)(unsafe.Add(a, uint32(bk))) = L
	*(*int32)(unsafe.Add(a, uint32(X))) = N
	bl = bk
	goto K
M:
	dn = *(*int32)(unsafe.Add(a, uint32(b+308)))
	if uint32(e) < uint32(dn) {
		goto au
	}
	aI = 0
av:
	bn = *(*int32)(unsafe.Add(a, uint32(b+288)))
	dq = *(*int32)(unsafe.Add(a, uint32(bn+12)))
	aJ = bn
	aK = aI
	aL = base.B2i32(uint32(aI) < uint32(dq))
	goto N
au:
	do = *(*int32)(unsafe.Add(a, uint32(b+304)))
	dp = *(*int32)(unsafe.Add(a, uint32(do+e<<2)))
	aI = dp
	goto av
O:
	if aL == 0 {
		goto aw
	}
ax:
	bp = *(*int32)(unsafe.Add(a, uint32(b+188)))
	dv = *(*int32)(unsafe.Add(a, uint32(b+172)))
	bq = *(*int32)(unsafe.Add(a, uint32(b+192)))
	ag = bq - bp
	aN = 0
	ah = bp - dv
	aO = bq
	goto P
aw:
	ds = *(*int32)(unsafe.Add(a, uint32(aJ+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(b+292)))
	dt = *(*int32)(unsafe.Add(a, uint32(bo+aK*24+16)))
	aM = ds - dt
	du = base.B2i32(aM != -1)
	if aM != -1 {
		br = bo
		B = aM
		bs = du
		bt = aH
		goto S
	}
	goto ax
Q:
	m.StepsLeft = c - 1
	Fn9363(m, b, e, ah, ag, 0)
	a = m.M
	c = m.StepsLeft
	dx = m.G1
	if dx == 1 {
		n = b
		o = k
		p = ag
		q = e
		r = aN
		s = ah
		t = g
		u = aO
		v = af
		w = h
		x = A
		y = 2
		goto a
	}
	goto R
T:
	dz = *(*int32)(unsafe.Add(a, uint32(b+192)))
	bu = *(*int32)(unsafe.Add(a, uint32(b+188)))
	bv = dz - bu
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bv
	dA = *(*int32)(unsafe.Add(a, uint32(b+172)))
	bw = bu - dA
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bw
	ai = b + 364
	C = bv
	D = bw
	goto U
V:
	bx = 0
	dC = m.G1
	if dC == 2 {
		goto ay
	}
	aj = ai
	T = e
az:
	dJ = m.G1
	if dJ == 2 {
		goto aA
	}
	bz = bx
aB:
	dQ = m.G1
	dR = m.G1
	if dR != 0 {
		goto aC
	}
	bA = base.B2i32(T == 0)
aD:
	if dQ|bA == 0 {
		goto aE
	}
aF:
	dT = m.G1
	bB = 0
	if base.B2i32(dT == bB)|base.B2i32(bz == bB) != 0 {
		goto aG
	}
aH:
	dV = m.G1
	if dV == 0 {
		goto aI
	}
aJ:
	dW = m.G1
	if dW == 0 {
		goto aK
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d7 = m.G1
	if d7 == 1 {
		n = b
		o = k
		p = ai
		q = e
		r = B
		s = C
		t = g
		u = D
		v = af
		w = h
		x = A
		y = 3
		goto a
	}
	ak = bD
	goto W
ay:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 8
	dG = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(dG)))
	dH = *(*int32)(unsafe.Add(a, uint32(by)))
	dI = *(*int32)(unsafe.Add(a, uint32(by)+4))
	aj = dH
	T = dI
	goto az
aL:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = 0
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = aj
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = T
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 8
	bD = 0
	goto d
aA:
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM - 4
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	bz = dP
	goto aB
aC:
	bA = bx
	goto aD
aE:
	dS = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if uint32(T) <= uint32(dS) {
		goto aJ
	}
	goto aF
aG:
	m.StepsLeft = c - 1
	Fn9752(m, 16864136, 16908665, 310, 16793404)
	a = m.M
	c = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		goto aL
	}
	goto aH
aI:
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	dX = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	bD = dX + T<<3 - 8
	goto d
X:
	d9 = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	O = base.B2i32(d9 == 0)
	goto Y
Z:
	if O == 0 {
		goto aM
	}
aN:
	U = b + 16
	goto aa
aM:
	eb = *(*int32)(unsafe.Add(a, uint32(ak)))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(eb))))
	ec = base.B2i32(bE == 95)
	if bE == 95 {
		aP = k
		ao = ec
		goto b
	}
	goto aN
ab:
	m.StepsLeft = c - 1
	ee = Fn9216(m, U, k, e)
	a = m.M
	c = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		n = b
		o = k
		p = U
		q = e
		r = B
		s = C
		t = g
		u = D
		v = O
		w = h
		x = A
		y = 4
		goto a
	}
	al = ee
	goto ac
ad:
	if al != 0 {
		aP = al
		ao = U
		goto b
	}
	am = b + 4
	an = b + 276
	goto ae
af:
	m.StepsLeft = c - 1
	Fn9226(m, am, an, D, C, 221)
	a = m.M
	c = m.StepsLeft
	ei = m.G1
	if ei == 1 {
		n = b
		o = am
		p = an
		q = e
		r = B
		s = C
		t = g
		u = D
		v = O
		w = h
		x = A
		y = 5
		goto a
	}
	goto ag
ah:
	ap = aP
	goto ai
aj:
	m.StepsLeft = c - 1
	el = Fn9471(m, b, ap, e, B)
	a = m.M
	c = m.StepsLeft
	em = m.G1
	if em == 1 {
		n = b
		o = ap
		p = ao
		q = e
		r = B
		s = C
		t = g
		u = D
		v = O
		w = h
		x = A
		y = 6
		goto a
	}
	bF = el
	goto ak
s:
	bJ = b + 28
	eo = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = eo + 1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bK
	ep = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aq = g - ep
	eq = *(*int32)(unsafe.Add(a, uint32(b)))
	if E == 0 {
		goto aO
	}
	er = *(*int32)(unsafe.Add(a, uint32(E+12)))
	es = *(*int32)(unsafe.Add(a, uint32(E+8)))
	aU = h - g
	bM = er + (es - aq)
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bM
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aq
	fM = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = fN
	ar = eq
	as = d + 8
	at = bK
	aV = aq
	aW = aU
	goto t
aO:
	bL = h - g
	aU = bL
	bM = bL
	goto aP
u:
	au = 0
	eu = m.G1
	if eu == 2 {
		goto aQ
	}
	av = ar
	aX = at
	aY = as
	aZ = d
	a0 = E
	bN = au
	a1 = au
aR:
	eG = m.G1
	if eG == 2 {
		goto aS
	}
	bO = au
aT:
	eN = m.G1
	if eN == 0 {
		goto aU
	}
	G = bN
	bQ = au
aV:
	eO = m.G1
	if eO == 0 {
		goto aW
	}
aX:
	eQ = m.G1
	bT = 0
	if base.B2i32(eQ == bT)|base.B2i32(bO == bT) != 0 {
		goto aY
	}
	bU = G
aZ:
	z = bU
a0:
	eT = m.G1
	if eT == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	e4 = m.G1
	if e4 == 1 {
		n = ar
		o = as
		p = at
		q = E
		r = aV
		s = aQ
		t = aW
		u = aR
		v = aS
		w = h
		x = aT
		y = 7
		goto a
	}
	a3 = bV
	goto v
aQ:
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex - 28
	ey = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(ey)))
	ez = *(*int32)(unsafe.Add(a, uint32(F)))
	eA = *(*int32)(unsafe.Add(a, uint32(F)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(F)+12))
	eC = *(*int32)(unsafe.Add(a, uint32(F)+16))
	eD = *(*int32)(unsafe.Add(a, uint32(F)+20))
	eE = *(*int32)(unsafe.Add(a, uint32(F)+24))
	eF = *(*int32)(unsafe.Add(a, uint32(F)+4))
	av = ez
	aX = eF
	aY = eB
	aZ = eC
	a0 = eD
	bN = eE
	a1 = eA
	goto aR
a2:
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = 0
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ + 4
	e0 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(H))) = av
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aX
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = a1
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aY
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = a0
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = G
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 28
	bV = 0
	goto e
aS:
	eH = m.G2
	eI = m.G2
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eH))) = eJ - 4
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	bO = eM
	goto aT
aU:
	bP = *(*int32)(unsafe.Add(a, uint32(av)))
	G = bP
	bQ = base.B2i32(bP == 0)
	goto aV
aW:
	if bQ != 0 {
		goto f
	}
	eP = *(*int32)(unsafe.Add(a, uint32(G+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(G+8)))
	bR = eP - a2
	bS = G + a2
	aw = (-12 - bS) & 3
	if uint32(bR) < uint32(aw) {
		goto f
	}
	if !(uint32(bR-aw) < 28) {
		*(*int32)(unsafe.Add(a, uint32(G+8))) = aw + a2 + 28
		z = aw + (bS + 12)
		goto a0
	}
f:
	goto aX
aY:
	m.StepsLeft = c - 1
	eR = Fn9181(m, av, 28, 4)
	a = m.M
	c = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		goto a2
	}
	bU = eR
	goto aZ
a1:
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = a0
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aX
	*(*uint16)(unsafe.Add(a, uint32(z)+2)) = uint16(a1)
	eU = 140
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(eU)
	fO = *(*int64)(unsafe.Add(a, uint32(aZ)))
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(aY)))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = fP
	bV = z
	goto e
w:
	m.G0 = d + 32
	m.StepsLeft = c
	return a3
y:
	b7 = 0
	e7 = m.G1
	if e7 == 2 {
		goto a3
	}
	b8 = b7
a4:
	fe = m.G1
	if fe == 2 {
		goto a5
	}
	b9 = b7
a6:
	fl = m.G1
	if fl == 0 {
		goto a7
	}
	a4 = b8
a8:
	fn = m.G1
	ca = 0
	if base.B2i32(fn == ca)|base.B2i32(b9 == ca) != 0 {
		goto a9
	}
ba:
	fq = m.G1
	if fq == 0 {
		goto bb
	}
bc:
	fB = m.G1
	if fB == 1 {
		n = bW
		o = bX
		p = bY
		q = bZ
		r = b0
		s = b1
		t = b2
		u = b3
		v = b4
		w = b5
		x = b6
		y = 8
		goto a
	}
	goto z
a3:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 4
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	b8 = fd
	goto a4
bd:
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fs))) = 0
	ft = m.G2
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	cb = 4
	*(*int32)(unsafe.Add(a, uint32(ft))) = fv + cb
	fw = m.G2
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = a4
	fy = m.G2
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fA + cb
	goto bc
a5:
	ff = m.G2
	fg = m.G2
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = fh - 4
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	b9 = fk
	goto a6
a7:
	fm = m.G0
	P = fm - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 17555
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 16787156
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 16908651
	*(*int32)(unsafe.Add(a, uint32(P))) = 16921454
	a4 = P
	goto a8
a9:
	m.StepsLeft = c - 1
	fo = Fn9808(m, 18692992, 17010848, a4)
	a = m.M
	c = m.StepsLeft
	fp = m.G1
	if fp == 1 {
		goto bd
	}
	goto ba
bb:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9632(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, cG, cH, cI, cJ, cK, u, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, cV, T, a6, U, a7, V, a8, ax, W, a9, X, Y, cW, cX, cY int32
	var cZ, c0, c1, c2, e, c3, ba, bb, bc, c4, c5, Z, aa, x, A, ab int32
	var c6, bd, be, c7, c8, c9, da, db, bf, dc, dd, ac, bg, de, ay, df int32
	var dg, dh, di, dj, dk, dl, dm, bh, dn, do, az, dp, bi, bj, bk, dq int32
	var dr, bl, ds, dt, du, dv, dw, dx, bm, dy, dz, dA, bn, dB, aA, dC int32
	var bo, dD, aB, c, dE, B, dF, dG, dH, dI, dJ, E, dK, dL, dM, dN int32
	var dO, bp, bq, br, aC, ad, dP, dQ, dR, dS, dT, dU, dV, ae, dW, dX int32
	var bs, dY, dZ, F, af, ag, d0, bt, d1, bu, d2, d3, aD, d4, ah, d5 int32
	var bv, ai, d6, d7, bw, d8, G, d9, bx, by, aE, aF, ea, eb, ec, bz int32
	var ed, bA, ee, aG, aH, aI, aJ, ef, eg, eh, ei, ej, ek, H, el, em int32
	var en, bB, bC, eo, f, ep, bD, g, bE, bF, C, d, z, eq, bG, bH int32
	var bI, er, bJ, aj, aK, es, et, eu, h, I, ev, bK, ew, ex, ey, aL int32
	var ez, ak, eA, eB, eC, eD, eE, eF, bL, eG, eH, al, aM, eI, eJ, eK int32
	var eL, eM, eN, eO, eP, bM, eQ, eR, bN, eS, eT, eU, eV, eW, eX, eY int32
	var bO, eZ, e0, e1, bP, e2, am, e3, bQ, e4, e5, e6, e7, e8, bR, e9 int32
	var fa, J, bS, fb, fc, fd, fe, ff, fg, fh, bT, fi, fj, aN, fk, bU int32
	var fl, fm, bV, fn, fo, fp, fq, fr, fs, ft, bW, fu, fv, fw, bX, fx int32
	var y, fy, fz, an, fA, fB, fC, fD, fE, fF, bY, fG, fH, K, L, fI int32
	var fJ, fK, fL, fM, fN, fO, aO, fP, bZ, fQ, b0, b1, fR, fS, aP, fT int32
	var ao, fU, fV, aQ, fW, fX, b2, fY, b3, fZ, b4, b5, b6, f0, f1, f2 int32
	var f3, f4, f5, b7, f6, f7, f8, aR, f9, b8, ga, b9, gb, N, s, gc int32
	var ca, gd, ge, gf, cb, cc, gg, gh, gi, O, gj, cd, gk, gl, gm, aS int32
	var gn, ap, gp, gq, gr, gs, gt, gu, ce, gv, gw, aq, aT, gx, gy, gz int32
	var gA, gB, gC, gD, gE, cf, gF, gG, cg, gH, gI, gJ, gK, gL, gM, gN int32
	var ch, gO, gP, gQ, ci, gR, v, gS, gT, P, gU, cj, gV, ck, gW, gX int32
	var aU, gY, ar, gZ, g0, g1, g2, g3, g4, cl, g5, g6, as, aV, g7, g8 int32
	var g9, ha, hb, hc, hd, he, cm, hf, hg, cn, hh, hi, hj, hk, hl, hm int32
	var hn, co, ho, hp, hq, cp, hr, aW, hs, ht, Q, hu, cq, hv, hw, hx int32
	var aX, hy, R, hz, hA, hB, hC, hD, hE, cr, hF, hG, at, aY, hH, hI int32
	var hJ, hK, hL, hM, hN, hO, cs, hP, hQ, ct, hR, hS, hT, hU, hV, hW int32
	var hX, cu, hY, hZ, h0, cv, h1, aZ, h2, h3, au, h4, h5, h6, h7, h8 int32
	var h9, a0, ia, ib, ic, av, a1, a2, id, ie, ig, ih, ii, ij, ik, il int32
	var cw, cx, im, in, cy, io, ip, iq, ir, is, it, iu, a3, iv, iw, ix int32
	var cz, iy, D, iz, iA, S, iB, cA, iC, iD, iE, cB, aw, iF, iG, iH int32
	var a4, iI, cC, cD, cE, cF, iJ, iK, a5, iL, iM, iN, iO, i, j, k int32
	var l, n, o, p, q, r, iP, iQ, iR, iS, iT, iU, w, iV, iW, iX int32
	_ = iM
	t = 0
	cG = m.G1
	if cG == 2 {
		goto m
	}
	T = l0
	a6 = t
	U = t
	a7 = t
	V = t
	a8 = t
	ax = t
	W = t
	a9 = t
	X = t
	Y = t
n:
	cW = m.G1
	if cW == 2 {
		goto o
	}
	e = t
p:
	c3 = m.G1
	if c3 == 0 {
		goto q
	}
	Z = T
	aa = a6
	x = a7
	A = a8
	ab = a9
r:
	c6 = m.G1
	bd = 0
	if base.B2i32(c6 == bd)|base.B2i32(e == bd) != 0 {
		goto s
	}
	aA = Z
t:
	dC = m.G1
	if dC == 0 {
		goto u
	}
	aB = aA
	c = ax
v:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	f = W
x:
	ep = m.G1
	if ep == 0 {
		goto y
	}
	bD = V
	g = X
z:
	bE = aB
	bF = aa
	C = U
	d = bD
	z = Y
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = m.G1
	if eq == 0 {
		goto B
	}
	aj = bE
	aK = bF
C:
	es = m.G1
	if es == 0 {
		goto D
	}
	h = aj
	I = aK
E:
	ev = m.G1
	if I != 0 {
		goto F
	}
	bK = 1
G:
	if bK != 0 {
		goto H
	}
	ak = I
I:
	eA = m.G1
	if base.B2i32(eA == 0)|base.B2i32(e == 3) != 0 {
		goto J
	}
	am = ak
K:
	e3 = m.G1
	if base.B2i32(e3 == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	y = am
M:
	fy = m.G1
	if fy == 0 {
		goto N
	}
	an = C
O:
	fA = m.G1
	if base.B2i32(fA == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
	b8 = an
Q:
	ga = m.G1
	if ga == 0 {
		goto R
	}
	N = b8
	s = z
S:
	gc = m.G1
	if N != 0 {
		goto T
	}
	ca = 1
U:
	if ca != 0 {
		goto V
	}
	cc = N
W:
	gg = m.G1
	if gg == 0 {
		goto X
	}
	O = cc
Y:
	gj = m.G1
	if O != 0 {
		goto Z
	}
	cd = 1
aa:
	if cd != 0 {
		goto ab
	}
	ap = O
ac:
	gp = m.G1
	if base.B2i32(gp == 0)|base.B2i32(e == 8) != 0 {
		goto ad
	}
	v = ap
ae:
	gS = m.G1
	if gS == 0 {
		goto af
	}
	P = y
ag:
	gU = m.G1
	if P != 0 {
		goto ah
	}
	cj = 1
ai:
	if cj != 0 {
		goto aj
	}
	ar = P
ak:
	gZ = m.G1
	if base.B2i32(gZ == 0)|base.B2i32(e == 10) != 0 {
		goto al
	}
	aW = ar
am:
	hs = m.G1
	if hs == 0 {
		goto an
	}
	Q = aW
ao:
	hu = m.G1
	if Q != 0 {
		goto ap
	}
	cq = 1
aq:
	if cq != 0 {
		goto ar
	}
	R = Q
as:
	hz = m.G1
	if base.B2i32(hz == 0)|base.B2i32(e == 12) != 0 {
		goto at
	}
	aZ = h
au:
	h2 = m.G1
	if h2 == 0 {
		goto av
	}
	au = aZ
aw:
	h4 = m.G1
	if base.B2i32(h4 == 0)|base.B2i32(e == 13) != 0 {
		goto ax
	}
	D = au
ay:
	iz = m.G1
	if iz == 0 {
		goto az
	}
	S = R
aA:
	iB = m.G1
	if S != 0 {
		goto aB
	}
	cA = 1
aC:
	if cA != 0 {
		goto aD
	}
	aw = S
aE:
	iF = m.G1
	if base.B2i32(iF == 0)|base.B2i32(e == 15) != 0 {
		goto aF
	}
	a4 = D
aG:
	iI = m.G1
	if iI == 0 {
		goto aH
	}
	cC = a4
	cD = aw
	cE = v
	cF = s
aI:
	iJ = m.G1
	if iJ == 0 {
		goto aJ
	}
	a5 = cC
aK:
	iL = m.G1
	if base.B2i32(iL == 0)|base.B2i32(e == 16) != 0 {
		goto aL
	}
aM:
	iO = m.G1
	if iO == 0 {
		goto aN
	}
aO:
	m.StepsLeft = b
	return
m:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 44
	cK = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(u)))
	cM = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(u)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(u)+28))
	cS = *(*int32)(unsafe.Add(a, uint32(u)+32))
	cT = *(*int32)(unsafe.Add(a, uint32(u)+36))
	cU = *(*int32)(unsafe.Add(a, uint32(u)+40))
	cV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	T = cL
	a6 = cV
	U = cM
	a7 = cN
	V = cO
	a8 = cP
	ax = cQ
	W = cS
	a9 = cR
	X = cT
	Y = cU
	goto n
a:
	iP = m.G2
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	*(*int32)(unsafe.Add(a, uint32(iQ))) = r
	iR = m.G2
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iT + 4
	iU = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(iU)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = ab
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = q
	iV = m.G2
	iW = m.G2
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	*(*int32)(unsafe.Add(a, uint32(iV))) = iX + 44
	m.StepsLeft = b
	return
o:
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ - 4
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	e = c2
	goto p
q:
	ba = m.G0
	bb = ba - 32
	m.G0 = bb
	bc = *(*int32)(unsafe.Add(a, uint32(T+352)))
	c4 = *(*int32)(unsafe.Add(a, uint32(T+336)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	Z = c5
	aa = ba
	x = bb
	A = bc
	ab = bc + 8
	goto r
s:
	be = 0
	c7 = m.G1
	if c7 == 2 {
		goto aP
	}
	ac = Z
	bg = be
aQ:
	de = m.G1
	if de != 0 {
		goto aR
	}
	ay = 0
aS:
	df = m.G1
	dg = m.G1
	if dg == 2 {
		goto aT
	}
	bh = be
aU:
	if base.B2i32(df == 0)|base.B2i32(bh == 0) != 0 {
		goto aV
	}
	az = ac
aW:
	dp = m.G1
	if dp == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	dB = m.G1
	if dB == 1 {
		i = Z
		j = aa
		k = U
		l = V
		n = ax
		o = W
		p = X
		q = Y
		r = 0
		goto a
	}
	aA = bn
	goto t
aY:
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = 0
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw + 4
	dx = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = ac
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = ay
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + 8
	bn = 0
	goto d
aP:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 8
	db = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(bf)))
	dd = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	ac = dc
	bg = dd
	goto aQ
aR:
	ay = bg
	goto aS
aT:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	bh = dm
	goto aU
aV:
	m.StepsLeft = b - 1
	dn = Fn3568(m, ac)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto aY
	}
	az = dn
	goto aW
aX:
	bi = 0
	if bi < az {
		goto aZ
	}
	bj = bi
a0:
	bk = bj & 16777215
	dq = *(*int32)(unsafe.Add(a, _consts[7]))
	if bk < dq {
		goto a1
	}
	bl = ay
a2:
	bn = bl
	goto d
aZ:
	bj = az
	goto a0
a1:
	dr = *(*int32)(unsafe.Add(a, uint32(bk<<4)+uint32(_consts[8])))
	bl = dr
	goto a2
u:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA
	bo = A + 4
	dD = *(*int32)(unsafe.Add(a, uint32(bo)))
	aB = bo
	c = dD
	goto v
w:
	B = 0
	dF = m.G1
	if dF == 2 {
		goto a3
	}
	bp = B
	bq = B
	br = B
	aC = B
	ad = B
a4:
	dP = m.G1
	if dP == 2 {
		goto a5
	}
	ae = B
a6:
	dW = m.G1
	if dW == 0 {
		goto a7
	}
	F = bp
	af = bq
	ag = br
a8:
	d0 = m.G1
	if af != 0 {
		goto a9
	}
	bt = 1
ba:
	if bt != 0 {
		goto bb
	}
	ah = F
bc:
	d5 = m.G1
	if d5 == 0 {
		goto bd
	}
	ai = af
be:
	d6 = m.G1
	if base.B2i32(d6 == 0)|base.B2i32(ae == 1) != 0 {
		goto bf
	}
	G = ah
bg:
	d9 = m.G1
	if d9 == 0 {
		goto bh
	}
	aE = ai
	aF = ad
bi:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(ae == 2) != 0 {
		goto bj
	}
	bz = aC
bk:
	ed = m.G1
	if ed == 0 {
		goto bl
	}
bm:
	bA = G
bn:
	ee = m.G1
	if ee == 0 {
		goto bo
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bC = 1
	eo = m.G1
	if eo == bC {
		i = aB
		j = aa
		k = U
		l = V
		n = c
		o = W
		p = X
		q = Y
		r = bC
		goto a
	}
	f = bB
	goto x
a3:
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI - 20
	dJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dK = *(*int32)(unsafe.Add(a, uint32(E)))
	dL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	dO = *(*int32)(unsafe.Add(a, uint32(E)+16))
	bp = dK
	bq = dL
	br = dM
	aC = dO
	ad = dN
	goto a4
b:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = aJ
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(H))) = aG
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = aC
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 20
	bB = 0
	goto e
a5:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	ae = dV
	goto a6
a7:
	dX = m.G0
	bs = dX - 16
	m.G0 = bs
	dY = *(*int32)(unsafe.Add(a, _consts[36]))
	m.StepsLeft = b - 1
	dZ = Fn4578(m, 24)
	a = m.M
	b = m.StepsLeft
	F = dY
	af = base.B2i32(dZ == 0)
	ag = bs
	goto a8
a9:
	bt = d0
	goto ba
bb:
	d1 = m.G1
	bu = 0
	if base.B2i32(d1 == bu)|base.B2i32(ae == bu) != 0 {
		goto bp
	}
	aD = F
bq:
	d4 = m.G1
	if d4 == 0 {
		bA = aD
		goto bn
	}
	ah = aD
	goto bc
bp:
	m.StepsLeft = b - 1
	d2 = Fn4462(m, F, 8199, 24)
	a = m.M
	b = m.StepsLeft
	d3 = m.G1
	if d3 == 1 {
		aG = F
		aH = af
		aI = ad
		aJ = 0
		goto b
	}
	aD = d2
	goto bq
bd:
	bv = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = bv
	ai = bv
	goto be
bf:
	m.StepsLeft = b - 1
	d7 = Fn4461(m, ai, ah, 7, 24)
	a = m.M
	b = m.StepsLeft
	bw = 1
	d8 = m.G1
	if d8 == bw {
		aG = ah
		aH = ai
		aI = ad
		aJ = bw
		goto b
	}
	G = d7
	goto bg
bh:
	bx = G + 20
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
	by = G + 12
	*(*int64)(unsafe.Add(a, uint32(by))) = 0
	aE = bx
	aF = by
	goto bi
bj:
	m.StepsLeft = b - 1
	eb = Fn4536(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		aG = G
		aH = aE
		aI = aF
		aJ = 2
		goto b
	}
	bz = eb
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(aF))) = 0
	*(*int32)(unsafe.Add(a, uint32(aE))) = bz
	goto bm
bo:
	m.G0 = ag + 16
	bB = bA
	goto e
y:
	bD = 0
	g = c + 12
	goto z
B:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = 0
	bI = base.B2i32(bG&8192 == bH)
	if bI == bH {
		goto br
	}
	er = *(*int32)(unsafe.Add(a, uint32(g)))
	bJ = er
bs:
	aj = base.B2i32(bJ <= d)
	aK = bI
	goto C
br:
	bJ = int32(uint32(bG)>>15) & 127
	goto bs
D:
	if aj != 0 {
		cC = aj
		cD = aK
		cE = C
		cF = z
		goto aI
	}
	m.StepsLeft = b - 1
	et = Fn3086(m, c, d)
	a = m.M
	b = m.StepsLeft
	eu = *(*int32)(unsafe.Add(a, _consts[81]))
	h = et
	I = eu
	goto E
F:
	bK = ev
	goto G
H:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(e == 2) != 0 {
		goto bt
	}
	aL = I
bu:
	ez = m.G1
	if ez == 0 {
		goto bv
	}
bw:
	ak = aL
	goto I
bt:
	m.StepsLeft = b - 1
	ex = Fn7938(m, 16867021, 6)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		i = h
		j = I
		k = C
		l = d
		n = c
		o = f
		p = g
		q = z
		r = 2
		goto a
	}
	aL = ex
	goto bu
bv:
	*(*int32)(unsafe.Add(a, _consts[81])) = aL
	goto bw
J:
	eB = m.G1
	if eB == 2 {
		goto bx
	}
	al = h
	aM = ak
by:
	eI = m.G1
	eJ = m.G1
	if eJ == 2 {
		goto bz
	}
	bM = 0
bA:
	if base.B2i32(eI == 0)|base.B2i32(bM == 0) != 0 {
		goto bB
	}
	bN = al
bC:
	eS = m.G1
	if eS == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e2 = m.G1
	if e2 == 1 {
		i = h
		j = ak
		k = C
		l = d
		n = c
		o = f
		p = g
		q = z
		r = 3
		goto a
	}
	am = bP
	goto K
bx:
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE - 8
	eF = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(eF)))
	eG = *(*int32)(unsafe.Add(a, uint32(bL)))
	eH = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	al = eG
	aM = eH
	goto by
bE:
	eT = m.G2
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = 0
	eV = m.G2
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eX + 4
	eY = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = al
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = aM
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 + 8
	bP = 0
	goto f
bz:
	eK = m.G2
	eL = m.G2
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eM - 4
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	bM = eP
	goto bA
bB:
	m.StepsLeft = b - 1
	eQ = Fn8484(m, al, aM, 2)
	a = m.M
	b = m.StepsLeft
	eR = m.G1
	if eR == 1 {
		goto bE
	}
	bN = eQ
	goto bC
bD:
	bP = bN
	goto f
L:
	bQ = 0
	e4 = m.G1
	if e4 == 2 {
		goto bF
	}
	J = am
	bS = bQ
bG:
	fb = m.G1
	if fb == 2 {
		goto bH
	}
	bT = bQ
bI:
	fi = m.G1
	if fi == 0 {
		goto bJ
	}
	aN = bS
bK:
	fk = m.G1
	bU = 0
	if base.B2i32(fk == bU)|base.B2i32(bT == bU) != 0 {
		goto bL
	}
	bV = J
bM:
	fn = m.G1
	if fn == 0 {
		goto bN
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	fx = m.G1
	if fx == 1 {
		i = h
		j = am
		k = C
		l = d
		n = c
		o = f
		p = g
		q = z
		r = 4
		goto a
	}
	y = bX
	goto M
bF:
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 - 8
	e8 = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(bR)))
	fa = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	J = e9
	bS = fa
	goto bG
bO:
	fo = m.G2
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = 0
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs + 4
	ft = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(ft)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = J
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = aN
	fu = m.G2
	fv = m.G2
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	*(*int32)(unsafe.Add(a, uint32(fu))) = fw + 8
	bX = 0
	goto g
bH:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 4
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)))
	bT = fh
	goto bI
bJ:
	m.StepsLeft = b - 1
	fj = Fn6056(m, J)
	a = m.M
	b = m.StepsLeft
	aN = fj
	goto bK
bL:
	m.StepsLeft = b - 1
	fl = Fn7556(m, aN, J)
	a = m.M
	b = m.StepsLeft
	fm = m.G1
	if fm == 1 {
		goto bO
	}
	bV = fl
	goto bM
bN:
	bX = bV
	goto g
N:
	fz = *(*int32)(unsafe.Add(a, uint32(ab)))
	an = fz
	goto O
P:
	fB = m.G1
	if fB == 2 {
		goto bP
	}
	K = y
	L = an
bQ:
	fI = m.G1
	if fI == 2 {
		goto bR
	}
	aO = 0
bS:
	fP = m.G1
	if L != 0 {
		goto bT
	}
	bZ = 1
bU:
	if bZ != 0 {
		goto bV
	}
	ao = K
bW:
	fU = m.G1
	if fU == 0 {
		goto bX
	}
	aQ = L
bY:
	fW = m.G1
	if base.B2i32(fW == 0)|base.B2i32(aO == 1) != 0 {
		goto bZ
	}
	b3 = ao
b0:
	fZ = m.G1
	if fZ == 0 {
		goto b1
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	f9 = m.G1
	if f9 == 1 {
		i = h
		j = y
		k = an
		l = d
		n = c
		o = f
		p = g
		q = z
		r = 5
		goto a
	}
	b8 = aR
	goto Q
bP:
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE - 8
	fF = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(fF)))
	fG = *(*int32)(unsafe.Add(a, uint32(bY)))
	fH = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	K = fG
	L = fH
	goto bQ
h:
	f0 = m.G2
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	*(*int32)(unsafe.Add(a, uint32(f1))) = b6
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 4
	f5 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(f5)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b4
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = b5
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 + 8
	aR = 0
	goto c
bR:
	fJ = m.G2
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = fL - 4
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	aO = fO
	goto bS
bT:
	bZ = fP
	goto bU
bV:
	fQ = m.G1
	b0 = 0
	if base.B2i32(fQ == b0)|base.B2i32(aO == b0) != 0 {
		goto b2
	}
	aP = K
b3:
	fT = m.G1
	if fT == 0 {
		goto b4
	}
	ao = aP
	goto bW
b2:
	b1 = 0
	m.StepsLeft = b - 1
	fR = Fn3596(m, K, b1)
	a = m.M
	b = m.StepsLeft
	fS = m.G1
	if fS == 1 {
		b4 = K
		b5 = L
		b6 = b1
		goto h
	}
	aP = fR
	goto b3
b4:
	aR = aP
	goto c
bX:
	fV = *(*int32)(unsafe.Add(a, uint32(L+68)))
	aQ = fV & 16777215
	goto bY
bZ:
	m.StepsLeft = b - 1
	fX = Fn3596(m, ao, aQ)
	a = m.M
	b = m.StepsLeft
	b2 = 1
	fY = m.G1
	if fY == b2 {
		b4 = ao
		b5 = aQ
		b6 = b2
		goto h
	}
	b3 = fX
	goto b0
b1:
	aR = b3
	goto c
R:
	b9 = A + 12
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	N = base.B2i32(gb != 1)
	s = b9
	goto S
T:
	ca = gc
	goto U
V:
	gd = m.G1
	if base.B2i32(gd == 0)|base.B2i32(e == 6) != 0 {
		goto b5
	}
	cb = N
b6:
	cc = cb
	goto W
b5:
	m.StepsLeft = b - 1
	ge = Fn6076(m, y)
	a = m.M
	b = m.StepsLeft
	gf = m.G1
	if gf == 1 {
		i = h
		j = y
		k = N
		l = d
		n = c
		o = f
		p = g
		q = s
		r = 6
		goto a
	}
	cb = ge
	goto b6
X:
	gh = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(x))) = gh
	gi = *(*int32)(unsafe.Add(a, _consts[82]))
	O = gi
	goto Y
Z:
	cd = gj
	goto aa
ab:
	gk = m.G1
	if base.B2i32(gk == 0)|base.B2i32(e == 7) != 0 {
		goto b7
	}
	aS = O
b8:
	gn = m.G1
	if gn == 0 {
		goto b9
	}
ca:
	ap = aS
	goto ac
b7:
	m.StepsLeft = b - 1
	gl = Fn7938(m, 16875015, 5)
	a = m.M
	b = m.StepsLeft
	gm = m.G1
	if gm == 1 {
		i = h
		j = y
		k = O
		l = d
		n = c
		o = f
		p = g
		q = s
		r = 7
		goto a
	}
	aS = gl
	goto b8
b9:
	*(*int32)(unsafe.Add(a, _consts[82])) = aS
	goto ca
ad:
	gq = m.G1
	if gq == 2 {
		goto cb
	}
	aq = h
	aT = ap
cc:
	gx = m.G1
	gy = m.G1
	if gy == 2 {
		goto cd
	}
	cf = 0
ce:
	if base.B2i32(gx == 0)|base.B2i32(cf == 0) != 0 {
		goto cf
	}
	cg = aq
cg:
	gH = m.G1
	if gH == 0 {
		goto ch
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	gR = m.G1
	if gR == 1 {
		i = h
		j = y
		k = ap
		l = d
		n = c
		o = f
		p = g
		q = s
		r = 8
		goto a
	}
	v = ci
	goto ae
cb:
	gr = m.G2
	gs = m.G2
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(gr))) = gt - 8
	gu = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(gu)))
	gv = *(*int32)(unsafe.Add(a, uint32(ce)))
	gw = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	aq = gv
	aT = gw
	goto cc
ci:
	gI = m.G2
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 0
	gK = m.G2
	gL = m.G2
	gM = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(gK))) = gM + 4
	gN = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(gN)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = aq
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = aT
	gO = m.G2
	gP = m.G2
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	*(*int32)(unsafe.Add(a, uint32(gO))) = gQ + 8
	ci = 0
	goto i
cd:
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB - 4
	gC = m.G2
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	cf = gE
	goto ce
cf:
	m.StepsLeft = b - 1
	gF = Fn8484(m, aq, aT, 2)
	a = m.M
	b = m.StepsLeft
	gG = m.G1
	if gG == 1 {
		goto ci
	}
	cg = gF
	goto cg
ch:
	ci = cg
	goto i
af:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = v
	gT = *(*int32)(unsafe.Add(a, _consts[83]))
	P = gT
	goto ag
ah:
	cj = gU
	goto ai
aj:
	gV = m.G1
	if base.B2i32(gV == 0)|base.B2i32(e == 9) != 0 {
		goto cj
	}
	aU = P
ck:
	gY = m.G1
	if gY == 0 {
		goto cl
	}
cm:
	ar = aU
	goto ak
cj:
	ck = 9
	m.StepsLeft = b - 1
	gW = Fn7938(m, 16842258, ck)
	a = m.M
	b = m.StepsLeft
	gX = m.G1
	if gX == 1 {
		i = h
		j = P
		k = v
		l = d
		n = c
		o = f
		p = g
		q = s
		r = ck
		goto a
	}
	aU = gW
	goto ck
cl:
	*(*int32)(unsafe.Add(a, _consts[83])) = aU
	goto cm
al:
	g0 = m.G1
	if g0 == 2 {
		goto cn
	}
	as = h
	aV = ar
co:
	g7 = m.G1
	g8 = m.G1
	if g8 == 2 {
		goto cp
	}
	cm = 0
cq:
	if base.B2i32(g7 == 0)|base.B2i32(cm == 0) != 0 {
		goto cr
	}
	cn = as
cs:
	hh = m.G1
	if hh == 0 {
		goto ct
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	hr = m.G1
	if hr == 1 {
		i = h
		j = ar
		k = v
		l = d
		n = c
		o = f
		p = g
		q = s
		r = 10
		goto a
	}
	aW = cp
	goto am
cn:
	g1 = m.G2
	g2 = m.G2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	*(*int32)(unsafe.Add(a, uint32(g1))) = g3 - 8
	g4 = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(g4)))
	g5 = *(*int32)(unsafe.Add(a, uint32(cl)))
	g6 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	as = g5
	aV = g6
	goto co
cu:
	hi = m.G2
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	*(*int32)(unsafe.Add(a, uint32(hj))) = 0
	hk = m.G2
	hl = m.G2
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hm + 4
	hn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(hn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = as
	*(*int32)(unsafe.Add(a, uint32(co)+4)) = aV
	ho = m.G2
	hp = m.G2
	hq = *(*int32)(unsafe.Add(a, uint32(hp)))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hq + 8
	cp = 0
	goto j
cp:
	g9 = m.G2
	ha = m.G2
	hb = *(*int32)(unsafe.Add(a, uint32(ha)))
	*(*int32)(unsafe.Add(a, uint32(g9))) = hb - 4
	hc = m.G2
	hd = *(*int32)(unsafe.Add(a, uint32(hc)))
	he = *(*int32)(unsafe.Add(a, uint32(hd)))
	cm = he
	goto cq
cr:
	m.StepsLeft = b - 1
	hf = Fn8484(m, as, aV, 2)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		goto cu
	}
	cn = hf
	goto cs
ct:
	cp = cn
	goto j
an:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = aW
	ht = *(*int32)(unsafe.Add(a, _consts[84]))
	Q = ht
	goto ao
ap:
	cq = hu
	goto aq
ar:
	hv = m.G1
	if base.B2i32(hv == 0)|base.B2i32(e == 11) != 0 {
		goto cv
	}
	aX = Q
cw:
	hy = m.G1
	if hy == 0 {
		goto cx
	}
cy:
	R = aX
	goto as
cv:
	m.StepsLeft = b - 1
	hw = Fn7938(m, 16868588, 6)
	a = m.M
	b = m.StepsLeft
	hx = m.G1
	if hx == 1 {
		i = h
		j = Q
		k = v
		l = d
		n = c
		o = f
		p = g
		q = s
		r = 11
		goto a
	}
	aX = hw
	goto cw
cx:
	*(*int32)(unsafe.Add(a, _consts[84])) = aX
	goto cy
at:
	hA = m.G1
	if hA == 2 {
		goto cz
	}
	at = h
	aY = R
cA:
	hH = m.G1
	hI = m.G1
	if hI == 2 {
		goto cB
	}
	cs = 0
cC:
	if base.B2i32(hH == 0)|base.B2i32(cs == 0) != 0 {
		goto cD
	}
	ct = at
cE:
	hR = m.G1
	if hR == 0 {
		goto cF
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	h1 = m.G1
	if h1 == 1 {
		i = h
		j = R
		k = v
		l = d
		n = c
		o = f
		p = g
		q = s
		r = 12
		goto a
	}
	aZ = cv
	goto au
cz:
	hB = m.G2
	hC = m.G2
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hD - 8
	hE = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(hE)))
	hF = *(*int32)(unsafe.Add(a, uint32(cr)))
	hG = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	at = hF
	aY = hG
	goto cA
cG:
	hS = m.G2
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	*(*int32)(unsafe.Add(a, uint32(hT))) = 0
	hU = m.G2
	hV = m.G2
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hW + 4
	hX = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = at
	*(*int32)(unsafe.Add(a, uint32(cu)+4)) = aY
	hY = m.G2
	hZ = m.G2
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = h0 + 8
	cv = 0
	goto k
cB:
	hJ = m.G2
	hK = m.G2
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hL - 4
	hM = m.G2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	cs = hO
	goto cC
cD:
	m.StepsLeft = b - 1
	hP = Fn8484(m, at, aY, 2)
	a = m.M
	b = m.StepsLeft
	hQ = m.G1
	if hQ == 1 {
		goto cG
	}
	ct = hP
	goto cE
cF:
	cv = ct
	goto k
av:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = aZ
	h3 = *(*int32)(unsafe.Add(a, _consts[85]))
	au = h3
	goto aw
ax:
	h5 = m.G1
	if h5 == 2 {
		goto cH
	}
	av = 5
	a1 = x
	a2 = au
cI:
	id = m.G1
	ie = m.G1
	if ie == 2 {
		goto cJ
	}
	cw = 0
cK:
	if base.B2i32(id == 0)|base.B2i32(cw == 0) != 0 {
		goto cL
	}
	cy = av
cM:
	io = m.G1
	if io == 0 {
		goto cN
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	iy = m.G1
	if iy == 1 {
		i = au
		j = R
		k = v
		l = d
		n = c
		o = f
		p = g
		q = s
		r = 13
		goto a
	}
	D = cz
	goto ay
cH:
	h6 = m.G2
	h7 = m.G2
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	*(*int32)(unsafe.Add(a, uint32(h6))) = h8 - 12
	h9 = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(h9)))
	ia = *(*int32)(unsafe.Add(a, uint32(a0)))
	ib = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	av = ia
	a1 = ib
	a2 = ic
	goto cI
cO:
	ip = m.G2
	iq = *(*int32)(unsafe.Add(a, uint32(ip)))
	*(*int32)(unsafe.Add(a, uint32(iq))) = cx
	ir = m.G2
	is = m.G2
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	*(*int32)(unsafe.Add(a, uint32(ir))) = it + 4
	iu = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(iu)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = av
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(a3)+8)) = a2
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix + 12
	cz = 0
	goto l
cJ:
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii - 4
	ij = m.G2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	cw = il
	goto cK
cL:
	cx = 0
	m.StepsLeft = b - 1
	im = Fn6085(m, av, a1, a2, cx)
	a = m.M
	b = m.StepsLeft
	in = m.G1
	if in == 1 {
		goto cO
	}
	cy = im
	goto cM
cN:
	cz = cy
	goto l
az:
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	S = base.B2i32(iA != 1)
	goto aA
aB:
	cA = iB
	goto aC
aD:
	iC = m.G1
	if base.B2i32(iC == 0)|base.B2i32(e == 14) != 0 {
		goto cP
	}
	cB = S
cQ:
	aw = cB
	goto aE
cP:
	m.StepsLeft = b - 1
	iD = Fn6076(m, D)
	a = m.M
	b = m.StepsLeft
	iE = m.G1
	if iE == 1 {
		i = D
		j = S
		k = v
		l = d
		n = c
		o = f
		p = g
		q = s
		r = 14
		goto a
	}
	cB = iD
	goto cQ
aF:
	m.StepsLeft = b - 1
	iG = Fn3076(m, f, D)
	a = m.M
	b = m.StepsLeft
	iH = m.G1
	if iH == 1 {
		i = D
		j = aw
		k = v
		l = d
		n = c
		o = f
		p = g
		q = s
		r = 15
		goto a
	}
	a4 = iG
	goto aG
aH:
	bE = a4
	bF = aw
	C = v
	d = d + 1
	z = s
	goto A
aJ:
	iK = *(*int32)(unsafe.Add(a, uint32(A+4)))
	a5 = iK
	goto aK
aL:
	m.StepsLeft = b - 1
	iM = Fn3124(m, a5, f)
	a = m.M
	b = m.StepsLeft
	iN = m.G1
	if iN == 1 {
		i = a5
		j = cD
		k = cE
		l = d
		n = c
		o = f
		p = g
		q = cF
		r = 16
		goto a
	}
	goto aM
aN:
	m.G0 = x + 32
	goto aO
}
func Fn9845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var n, al, am, aM, b8, c, an, ao, aN, b9, aO, aP, aQ, ap, aR, aS int32
	var aq, aT, aU, aV, ca, aW, aX, cb, aY, aZ, a0, ar, a1, a2, as, a3 int32
	var a4, cc, cd, at, au, a5, a6, ce, cf, a7, cg, a8, a9, ba, bb, bc int32
	var bd, be, V, av, bf, bg, bh, W, X, bi, ch, h, bj, bk, Y, Z int32
	var ci, bl, o, bm, cj, bn, bo, bp, aw, w, aa, ab, p, x, bq, br int32
	var ax, y, z, A, B, bs, ay, C, ac, ad, q, D, bt, bu, az, E int32
	var F, G, H, bv, I, J, bw, i, bx, r, ck, ae, s, K, aA, aB int32
	var by, cl, cm, bz, aC, bA, bB, bC, bD, bE, bF, bG, j, k, e, d int32
	var aD, cn, bH, L, bI, bJ, N, co, bK, O, bL, bM, P, cp, aE, Q int32
	var bN, bO, R, cq, bP, bQ, f, g, l, cr, af, aF, cs, bR, bS, bT int32
	var bU, aG, aH, ag, t, u, ah, bV, ct, bW, bX, S, aI, v, bY, bZ int32
	var b0, aJ, cu, b1, b2, b3, ai, b4, b5, aj, aK, cv, b6, b7, T, cw int32
	var cx, aL, U int32
	var ak int64
	_ = ck
	n = 0
	al = int32(*(*int8)(unsafe.Add(b, uint32(l1))))
	am = al & 255
	if am == n {
		goto m
	}
	m.StepsLeft = a - 1
	aM = Fn9833(m, l0, al)
	b = m.M
	a = m.StepsLeft
	b8 = int32(*(*uint8)(unsafe.Add(b, uint32(aM))))
	if b8 == al&255 {
		goto n
	}
	c = 0
o:
	if c == 0 {
		U = n
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if an == 0 {
		goto p
	}
	ao = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	if ao == 0 {
		U = n
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+2)))
	if aN == 0 {
		goto q
	}
	aV = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	if aV == 0 {
		U = n
		goto b
	}
	ca = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+3)))
	if ca == 0 {
		goto r
	}
	cc = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	if cc == 0 {
		U = n
		goto b
	}
	cd = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+4)))
	if cd == 0 {
		goto s
	}
	ch = m.G0
	h = ch - 1056
	m.G0 = h
	ak = 0
	*(*int64)(unsafe.Add(b, uint32(h)+1048)) = ak
	*(*int64)(unsafe.Add(b, uint32(h)+1040)) = ak
	*(*int64)(unsafe.Add(b, uint32(h)+1032)) = ak
	*(*int64)(unsafe.Add(b, uint32(h)+1024)) = ak
	bj = -1
	bk = int32(*(*uint8)(unsafe.Add(b, uint32(l1))))
	if bk != 0 {
		goto t
	}
	bo = n
u:
	bp = 1
	I = -1
	J = bj
	bw = bp
	i = bo
	bx = bp
v:
	r = 1
	ck = base.B2i32(uint32(J+r) < uint32(I+r))
	if uint32(J+r) < uint32(I+r) {
		goto w
	}
	ae = bx
x:
	if uint32(J+r) < uint32(I+r) {
		goto y
	}
	s = J
z:
	K = s + 1
	if K != 0 {
		goto A
	}
B:
	bB = 0
C:
	if bB != 0 {
		goto D
	}
	bE = ae
	bF = i - ae
E:
	bG = 1
	j = i | 63
	k = 0
	e = c
	d = c
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(i) <= uint32(d-e) {
		v = d
		goto i
	}
	aD = 0
	if d&3 == aD {
		goto j
	}
	if j == 0 {
		goto j
	}
	cn = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if cn == 0 {
		goto F
	}
	bH = 1
	L = j - bH
	bI = 0
	bJ = base.B2i32(L != bI)
	N = d + bH
	if N&3 == bI {
		f = N
		g = L
		l = bJ
		goto a
	}
	if L == 0 {
		f = N
		g = L
		l = bJ
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(b, uint32(N))))
	if co == 0 {
		t = N
		u = L
		goto c
	}
	bK = 2
	O = j - bK
	bL = 0
	bM = base.B2i32(O != bL)
	P = d + bK
	if P&3 == bL {
		f = P
		g = O
		l = bM
		goto a
	}
	if O == 0 {
		f = P
		g = O
		l = bM
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(b, uint32(P))))
	if cp == 0 {
		t = P
		u = O
		goto c
	}
	aE = 3
	Q = j - aE
	bN = 0
	bO = base.B2i32(Q != bN)
	R = d + aE
	if R&aE == bN {
		f = R
		g = Q
		l = bO
		goto a
	}
	if Q == 0 {
		f = R
		g = Q
		l = bO
		goto a
	}
	cq = int32(*(*uint8)(unsafe.Add(b, uint32(R))))
	if cq == 0 {
		t = R
		u = Q
		goto c
	}
	bP = 4
	bQ = j - bP
	f = d + bP
	g = bQ
	l = base.B2i32(bQ != 0)
a:
	if l == 0 {
		goto k
	}
	cr = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if cr == 0 {
		aH = f
		ag = g
		goto l
	}
	if uint32(g) < 4 {
		aH = f
		ag = g
		goto l
	}
	af = f
	aF = g
G:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cs = *(*int32)(unsafe.Add(b, uint32(af)))
	bR = cs ^ 0
	bS = -2139062144
	if (16843008-bR|bR)&bS != bS {
		t = af
		u = aF
		goto c
	}
	bT = 4
	bU = af + bT
	aG = aF - bT
	if 3 < uint32(aG) {
		af = bU
		aF = aG
		goto G
	}
	aH = bU
	ag = aG
l:
	if ag == 0 {
		goto k
	}
	t = aH
	u = ag
c:
	ah = t
	bV = u
H:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ct = int32(*(*uint8)(unsafe.Add(b, uint32(ah))))
	if 0 == ct {
		goto I
	}
	bW = 1
	bX = bV - bW
	if bX != 0 {
		ah = ah + bW
		bV = bX
		goto H
	}
k:
	S = 0
J:
	if S != 0 {
		goto K
	}
	aI = d + j
L:
	if S == 0 {
		v = aI
		goto i
	}
	if uint32(S-e) < uint32(i) {
		aL = aD
		goto e
	}
	v = aI
i:
	bY = 0
	bZ = e + i
	b0 = 1
	aJ = int32(*(*uint8)(unsafe.Add(b, uint32(bZ-b0))))
	cu = *(*int32)(unsafe.Add(b, uint32(h+1024+int32(uint32(aJ)>>3)&28)))
	if int32(uint32(cu)>>(uint(aJ)%32))&b0 == bY {
		k = bY
		e = bZ
		d = v
		goto d
	}
	b1 = *(*int32)(unsafe.Add(b, uint32(h+aJ<<2)))
	if b1 != i {
		goto M
	}
	if uint32(k) < uint32(K) {
		goto N
	}
	ai = k
O:
	b4 = int32(*(*uint8)(unsafe.Add(b, uint32(l1+ai))))
	if b4 != 0 {
		goto P
	}
Q:
	T = s
R:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(T+1) <= uint32(k) {
		goto S
	}
	cw = int32(*(*uint8)(unsafe.Add(b, uint32(T+l1))))
	cx = int32(*(*uint8)(unsafe.Add(b, uint32(e+T))))
	if cw == cx {
		T = T - 1
		goto R
	}
	k = bF
	e = e + bE
	d = v
	goto d
m:
	m.StepsLeft = a
	return l0
b:
	m.StepsLeft = a
	return U
n:
	c = aM
	goto o
p:
	m.StepsLeft = a
	return c
q:
	b9 = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	aO = 8
	aP = b9<<(uint(aO)%32) | ao
	aQ = am<<(uint(aO)%32) | an
	if aP == aQ {
		goto T
	}
	ap = c
	aR = aP
U:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aS = ap + 1
	aq = int32(*(*uint8)(unsafe.Add(b, uint32(ap+2))))
	if aq == 0 {
		goto V
	}
	aT = aR<<8&65280 | aq
	if aT != aQ {
		ap = aS
		aR = aT
		goto U
	}
V:
	if aq&255 != 0 {
		goto W
	}
	aU = 0
X:
	m.StepsLeft = a
	return aU
T:
	m.StepsLeft = a
	return c
W:
	aU = aS
	goto X
r:
	aW = 8
	aX = 16
	cb = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	aY = 24
	aZ = aV<<(uint(aW)%32) | ao<<(uint(aX)%32) | cb<<(uint(aY)%32)
	a0 = an<<(uint(aX)%32) | am<<(uint(aY)%32) | aN<<(uint(aW)%32)
	if aZ == a0 {
		goto Y
	}
	ar = c
	a1 = aZ
Z:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a2 = ar + 1
	as = int32(*(*uint8)(unsafe.Add(b, uint32(ar+3))))
	if as == 0 {
		goto aa
	}
	a3 = (a1 | as) << 8
	if a3 != a0 {
		ar = a2
		a1 = a3
		goto Z
	}
aa:
	if as != 0 {
		goto ab
	}
	a4 = 0
ac:
	m.StepsLeft = a
	return a4
Y:
	m.StepsLeft = a
	return c
ab:
	a4 = a2
	goto ac
s:
	at = c + 3
	au = int32(*(*uint8)(unsafe.Add(b, uint32(c)+3)))
	a5 = 0
	a6 = base.B2i32(au != a5)
	if au == a5 {
		W = a6
		X = at
		goto f
	}
	ce = int32(*(*uint8)(unsafe.Add(b, uint32(c)+1)))
	cf = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	a7 = 24
	cg = int32(*(*uint8)(unsafe.Add(b, uint32(c)+2)))
	a8 = 8
	a9 = ce<<16 | cf<<(uint(a7)%32) | cg<<(uint(a8)%32) | au
	ba = *(*int32)(unsafe.Add(b, uint32(l1)))
	bb = 16711935
	bc = base.I32_rotr(ba&bb, a8) | base.I32_rotr(ba, a7)&bb
	if a9 == bc {
		W = a6
		X = at
		goto f
	}
	bd = a9
	be = at
ad:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	V = be + 1
	av = int32(*(*uint8)(unsafe.Add(b, uint32(V))))
	bf = 0
	bg = base.B2i32(av != bf)
	if av == bf {
		W = bg
		X = V
		goto f
	}
	bh = bd<<8 | av
	if bh != bc {
		bd = bh
		be = V
		goto ad
	}
	W = bg
	X = V
f:
	if W != 0 {
		goto ae
	}
	bi = 0
af:
	m.StepsLeft = a
	return bi
ae:
	bi = X - 3
	goto af
e:
	m.G0 = h + 1056
	U = aL
	goto b
ag:
	aw = 1
	w = 0
	aa = aw
	ab = aw
	p = bj
	x = aw
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bq = int32(*(*uint8)(unsafe.Add(b, uint32(p+l1+ab))))
	br = int32(*(*uint8)(unsafe.Add(b, uint32(aa+l1))))
	if bq == br {
		goto ai
	}
	if uint32(br) < uint32(bq) {
		goto aj
	}
	ax = 1
	y = w + ax
	z = w
	A = ax
	B = ax
g:
	bs = B + y
	if uint32(bs) < uint32(o) {
		w = y
		aa = bs
		ab = B
		p = z
		x = A
		goto ah
	}
	ay = 1
	C = 0
	ac = ay
	ad = ay
	q = -1
	D = ay
ak:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bt = int32(*(*uint8)(unsafe.Add(b, uint32(q+l1+ad))))
	bu = int32(*(*uint8)(unsafe.Add(b, uint32(ac+l1))))
	if bt == bu {
		goto al
	}
	if uint32(bt) < uint32(bu) {
		goto am
	}
	az = 1
	E = C + az
	F = C
	G = az
	H = az
h:
	bv = H + E
	if uint32(bv) < uint32(o) {
		C = E
		ac = bv
		ad = H
		q = F
		D = G
		goto ak
	}
	I = F
	J = z
	bw = G
	i = o
	bx = A
	goto v
t:
	Y = 0
	Z = bk
an:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ci = int32(*(*uint8)(unsafe.Add(b, uint32(Y+c))))
	if ci == 0 {
		aL = n
		goto e
	}
	bl = 1
	o = Y + bl
	*(*int32)(unsafe.Add(b, uint32(h+Z&255<<2))) = o
	bm = h + 1024 + int32(uint32(Z)>>3)&28
	cj = *(*int32)(unsafe.Add(b, uint32(bm)))
	*(*int32)(unsafe.Add(b, uint32(bm))) = int32(int64(cj) | int64(bl<<(uint(Z)%32)))
	bn = int32(*(*uint8)(unsafe.Add(b, uint32(Y+(l1+1)))))
	if bn != 0 {
		Y = o
		Z = bn
		goto an
	}
	if 2 <= uint32(o) {
		goto ag
	}
	bo = o
	goto u
ai:
	if ab != x {
		y = w
		z = p
		A = x
		B = ab + 1
		goto g
	}
	y = w + x
	z = p
	A = x
	B = 1
	goto g
aj:
	y = aa
	z = p
	A = aa - p
	B = 1
	goto g
al:
	if ad != D {
		E = C
		F = q
		G = D
		H = ad + 1
		goto h
	}
	E = C + D
	F = q
	G = D
	H = 1
	goto h
am:
	E = ac
	F = q
	G = ac - q
	H = 1
	goto h
w:
	ae = bw
	goto x
y:
	s = I
	goto z
A:
	aA = l1
	aB = l1 + ae
	by = K
ao:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cl = int32(*(*uint8)(unsafe.Add(b, uint32(aA))))
	cm = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	bz = cl - cm
	if bz != 0 {
		bB = bz
		goto C
	}
	aC = 1
	bA = by - aC
	if bA != 0 {
		aA = aA + aC
		aB = aB + aC
		by = bA
		goto ao
	}
	goto B
D:
	bC = i + (s ^ -1)
	if uint32(bC) < uint32(s) {
		goto ap
	}
	bD = bC
aq:
	bE = bD + 1
	bF = 0
	goto E
ap:
	bD = s
	goto aq
j:
	f = d
	g = j
	l = base.B2i32(j != aD)
	goto a
F:
	t = d
	u = j
	goto c
I:
	S = ah
	goto J
K:
	aI = S
	goto L
M:
	b2 = i - b1
	if uint32(k) < uint32(b2) {
		goto ar
	}
	b3 = k
as:
	k = 0
	e = e + b3
	d = v
	goto d
ar:
	b3 = b2
	goto as
at:
	k = 0
	e = aj + (bG - K)
	d = v
	goto d
N:
	ai = K
	goto O
P:
	b5 = b4
	aj = e + ai
	aK = ai + (l1 + bG)
au:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cv = int32(*(*uint8)(unsafe.Add(b, uint32(aj))))
	if cv != b5&255 {
		goto at
	}
	b6 = 1
	b7 = int32(*(*uint8)(unsafe.Add(b, uint32(aK))))
	if b7 != 0 {
		b5 = b7
		aj = aj + b6
		aK = aK + b6
		goto au
	}
	goto Q
S:
	aL = e
	goto e
}
func Fn9856(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) {
	a := m.M
	var aC, aD, h, q, g, aE, aF, r, aG, s, aH, N, aI, aJ, aK, O int64
	var P, aL, bj, Q, R, S, i, aM, aN, aO, T, U, bk, bl, w, x int64
	var V, W, X, aP, aQ, e, y, z, aR, aS, A, B, Y, Z, C, D int64
	var aa, E, aT, ab, F, ac, ad, aU, ae, af, aV, ag, ah, ai, aj, aW int64
	var ak, al, am, an, aX, G, H, I, ao, ap, J, j, k, l, n, aY int64
	var aq, ar, aZ, as, at, a0, au, av, a1, aw, ax, bm, bn, bo, bp, bq int64
	var br, bs, bt, ay, K, t, a2, az, a3, a4, a5, c, d int64
	var a6, bu, b, L, a7, a8, a9, ba, bv, bb, u, aA, bc, bw, bd, v int32
	var aB, be, o, f, bf, p, bg, bh, bi int32
	_, _ = bv, bw
	aC = 0
	a6 = 0
	bu = m.G0
	b = bu - 96
	m.G0 = b
	aD = 281474976710655
	h = l3 & aD
	q = (l2 ^ l3) & int64(-9223372036854775807-1)
	g = l2 & aD
	aE = int64(uint64(g) >> 32)
	aF = 48
	L = 32767
	a7 = base.I32_wrap_i64(int64(uint64(l3)>>(uint(aF)%64))) & L
	a8 = base.I32_wrap_i64(int64(uint64(l2)>>(uint(aF)%64))) & L
	if base.B2i32(4294934529 < uint32(a7-L))&base.B2i32(4294934530 <= uint32(a8-L)) != 0 {
		w = l1
		x = aC
		V = h
		W = aE
		X = g
		aB = a6
		goto b
	}
	r = l2 & 9223372036854775807
	aG = 9223090561878065152
	if r == aG {
		goto i
	}
	a9 = base.B2i32(uint64(r) < uint64(aG))
j:
	if a9 == 0 {
		goto k
	}
	s = l3 & 9223372036854775807
	aH = 9223090561878065152
	if base.B2i32(uint64(s) < uint64(aH))|base.B2i32(s == aH) == 0 {
		goto l
	}
	if l1|(r^9223090561878065152) == 0 {
		goto m
	}
	if s^9223090561878065152 == 0 {
		goto n
	}
	if l1|r == 0 {
		goto o
	}
	if s == 0 {
		goto p
	}
	if uint64(r) <= 281474976710655 {
		goto q
	}
	Q = l1
	R = aE
	S = g
	aA = a6
r:
	if 281474976710655 < uint64(s) {
		w = Q
		x = aC
		V = h
		W = R
		X = S
		aB = aA
		goto b
	}
	bc = b - -64
	i = 0
	bw = base.B2i32(h == i)
	if h == i {
		goto s
	}
	aM = h
t:
	if h == i {
		goto u
	}
	aN = 0
v:
	bd = base.I32_wrap_i64(base.I64_clz(aM) + aN)
	v = bd - 15
	if v&64 != 0 {
		goto w
	}
	if v == 0 {
		T = i
		U = h
		goto c
	}
	aO = base.I64_extend_i32_u(v)
	T = i << (uint(aO) % 64)
	U = h<<(uint(aO)%64) | int64(uint64(i)>>(uint(base.I64_extend_i32_u(64-v))%64))
c:
	*(*int64)(unsafe.Add(a, uint32(bc))) = T
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = U
	bk = *(*int64)(unsafe.Add(a, uint32(b)+72))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+64))
	w = Q
	x = bl
	V = bk
	W = R
	X = S
	aB = aA - bd + 16
b:
	be = a7 + a8 + aB - 16383
	aP = 15
	aQ = V << (uint(aP) % 64)
	e = 32
	y = int64(uint64(aQ)>>(uint(e)%64)) | 2147483648
	z = int64(uint64(w) >> (uint(e) % 64))
	aR = y * z
	aS = x << (uint(aP) % 64)
	A = int64(uint64(aS) >> (uint(e) % 64))
	B = W | 65536
	Y = aR + A*B
	Z = 4294967295
	C = (int64(uint64(x)>>49) | aQ) & Z
	D = X & Z
	aa = Y + C*D
	E = aS & 4294934528
	aT = E * D
	ab = aT + z*A
	F = w & Z
	ac = ab + C*F
	ad = aa + (base.I64_extend_i32_u(base.B2i32(uint64(ab) < uint64(aT))) + base.I64_extend_i32_u(base.B2i32(uint64(ac) < uint64(ab))))
	aU = C * B
	ae = aU + y*D
	af = ad + ae<<(uint(e)%64)
	aV = E * B
	ag = aV + A*D
	ah = ag + F*y
	ai = ah + z*C
	aj = af + (int64(uint64(ai)>>(uint(e)%64)) | (base.I64_extend_i32_u(base.B2i32(uint64(ai) < uint64(ah)))+(base.I64_extend_i32_u(base.B2i32(uint64(ag) < uint64(aV)))+base.I64_extend_i32_u(base.B2i32(uint64(ah) < uint64(ag)))))<<(uint(e)%64))
	aW = z * E
	ak = aW + F*A
	al = ac + (int64(uint64(ak)>>(uint(e)%64)) | base.I64_extend_i32_u(base.B2i32(uint64(ak) < uint64(aW)))<<(uint(e)%64))
	am = al + ai<<(uint(e)%64)
	an = aj + (base.I64_extend_i32_u(base.B2i32(uint64(al) < uint64(ac))) + base.I64_extend_i32_u(base.B2i32(uint64(am) < uint64(al))))
	aX = ak << (uint(e) % 64)
	G = aX + F*E
	H = am + base.I64_extend_i32_u(base.B2i32(uint64(G) < uint64(aX)))
	I = an + base.I64_extend_i32_u(base.B2i32(uint64(H) < uint64(am)))
	ao = base.I64_extend_i32_u(base.B2i32(uint64(Y) < uint64(aR))) + base.I64_extend_i32_u(base.B2i32(uint64(aa) < uint64(Y))) + y*B + base.I64_extend_i32_u(base.B2i32(uint64(ad) < uint64(aa))) + (base.I64_extend_i32_u(base.B2i32(uint64(ae) < uint64(aU)))<<(uint(e)%64) | int64(uint64(ae)>>(uint(e)%64))) + base.I64_extend_i32_u(base.B2i32(uint64(af) < uint64(ad))) + base.I64_extend_i32_u(base.B2i32(uint64(aj) < uint64(af))) + base.I64_extend_i32_u(base.B2i32(uint64(an) < uint64(aj))) + base.I64_extend_i32_u(base.B2i32(uint64(I) < uint64(an)))
	if ao&281474976710656 != 0 {
		goto x
	}
	ap = 63
	J = 1
	j = G << (uint(J) % 64)
	k = int64(uint64(G)>>(uint(ap)%64)) | H<<(uint(J)%64)
	l = I<<(uint(J)%64) | int64(uint64(H)>>(uint(ap)%64))
	n = ao<<(uint(J)%64) | int64(uint64(I)>>(uint(ap)%64))
	o = be
y:
	if 32767 <= o {
		goto z
	}
	if o <= 0 {
		goto A
	}
	ay = j
	K = k
	t = l
	a2 = n&281474976710655 | base.I64_extend_i32_u(o)<<48
B:
	az = a2 | q
	a3 = 0
	if K == int64(-9223372036854775807-1) {
		goto C
	}
	bi = base.B2i32(a3 <= K)
D:
	if bi == 0 {
		goto E
	}
	if ay|(K^int64(-9223372036854775807-1)) != 0 {
		goto F
	}
	a5 = t + t&1
	c = a5
	d = az + base.I64_extend_i32_u(base.B2i32(uint64(a5) < uint64(t)))
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	m.G0 = b + 96
	return
i:
	a9 = base.B2i32(l1 == 0)
	goto j
k:
	c = l1
	d = l2 | 140737488355328
	goto a
l:
	c = 0
	d = l3 | 140737488355328
	goto a
m:
	if s != 0 {
		c = 0
		d = q | 9223090561878065152
		goto a
	}
	c = 0
	d = 9223231299366420480
	goto a
n:
	N = 0
	if l1|r != N {
		c = N
		d = q | 9223090561878065152
		goto a
	}
	c = N
	d = 9223231299366420480
	goto a
o:
	c = 0
	d = q
	goto a
p:
	c = 0
	d = q
	goto a
q:
	ba = b + 80
	bv = base.B2i32(g == 0)
	if g == 0 {
		goto G
	}
	aI = g
H:
	if g == 0 {
		goto I
	}
	aJ = 0
J:
	bb = base.I32_wrap_i64(base.I64_clz(aI) + aJ)
	u = bb - 15
	if u&64 != 0 {
		goto K
	}
	if u == 0 {
		O = l1
		P = g
		goto d
	}
	aK = base.I64_extend_i32_u(u)
	O = l1 << (uint(aK) % 64)
	P = g<<(uint(aK)%64) | int64(uint64(l1)>>(uint(base.I64_extend_i32_u(64-u))%64))
d:
	*(*int64)(unsafe.Add(a, uint32(ba))) = O
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = P
	aL = *(*int64)(unsafe.Add(a, uint32(b)+88))
	bj = *(*int64)(unsafe.Add(a, uint32(b)+80))
	Q = bj
	R = int64(uint64(aL) >> 32)
	S = aL
	aA = 16 - bb
	goto r
G:
	aI = l1
	goto H
I:
	aJ = 64
	goto J
K:
	O = 0
	P = l1 << (uint(base.I64_extend_i32_u(u+-64)) % 64)
	goto d
s:
	aM = i
	goto t
u:
	aN = 64
	goto v
w:
	T = 0
	U = i << (uint(base.I64_extend_i32_u(v+-64)) % 64)
	goto c
x:
	j = G
	k = H
	l = I
	n = ao
	o = be + 1
	goto y
z:
	c = 0
	d = q | 9223090561878065152
	goto a
A:
	f = 1 - o
	if !(uint32(f) <= 127) {
		c = 0
		d = q
		goto a
	}
	bf = b + 48
	p = o + 127
	if p&64 != 0 {
		goto L
	}
	if p == 0 {
		aq = j
		ar = k
		goto e
	}
	aY = base.I64_extend_i32_u(p)
	aq = j << (uint(aY) % 64)
	ar = k<<(uint(aY)%64) | int64(uint64(j)>>(uint(base.I64_extend_i32_u(64-p))%64))
e:
	*(*int64)(unsafe.Add(a, uint32(bf))) = aq
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = ar
	bg = b + 32
	if p&64 != 0 {
		goto M
	}
	if p == 0 {
		as = l
		at = n
		goto f
	}
	aZ = base.I64_extend_i32_u(p)
	as = l << (uint(aZ) % 64)
	at = n<<(uint(aZ)%64) | int64(uint64(l)>>(uint(base.I64_extend_i32_u(64-p))%64))
f:
	*(*int64)(unsafe.Add(a, uint32(bg))) = as
	*(*int64)(unsafe.Add(a, uint32(bg)+8)) = at
	bh = b + 16
	if f&64 != 0 {
		goto N
	}
	if f == 0 {
		au = j
		av = k
		goto g
	}
	a0 = base.I64_extend_i32_u(f)
	au = k<<(uint(base.I64_extend_i32_u(64-f))%64) | int64(uint64(j)>>(uint(a0)%64))
	av = int64(uint64(k) >> (uint(a0) % 64))
g:
	*(*int64)(unsafe.Add(a, uint32(bh))) = au
	*(*int64)(unsafe.Add(a, uint32(bh)+8)) = av
	if f&64 != 0 {
		goto O
	}
	if f == 0 {
		aw = l
		ax = n
		goto h
	}
	a1 = base.I64_extend_i32_u(f)
	aw = n<<(uint(base.I64_extend_i32_u(64-f))%64) | int64(uint64(l)>>(uint(a1)%64))
	ax = int64(uint64(n) >> (uint(a1) % 64))
h:
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	bm = *(*int64)(unsafe.Add(a, uint32(b)+48))
	bn = *(*int64)(unsafe.Add(a, uint32(b)+56))
	bo = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	br = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bs = *(*int64)(unsafe.Add(a, uint32(b)))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ay = base.I64_extend_i32_u(base.B2i32(bm|bn != 0)) | (bo | bp)
	K = bq | br
	t = bs
	a2 = bt
	goto B
L:
	aq = 0
	ar = j << (uint(base.I64_extend_i32_u(o+63)) % 64)
	goto e
M:
	as = 0
	at = l << (uint(base.I64_extend_i32_u(o+63)) % 64)
	goto f
N:
	au = int64(uint64(k) >> (uint(base.I64_extend_i32_u(f+-64)) % 64))
	av = 0
	goto g
O:
	aw = int64(uint64(n) >> (uint(base.I64_extend_i32_u(f+-64)) % 64))
	ax = 0
	goto h
C:
	bi = base.B2i32(ay == a3)
	goto D
E:
	a4 = t + 1
	c = a4
	d = az + base.I64_extend_i32_u(base.B2i32(a4 == 0))
	goto a
F:
	c = t
	d = az
	goto a
}
