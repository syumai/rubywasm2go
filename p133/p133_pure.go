package p133

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p123"
	"unsafe"
)

func Fn62(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, bH, bI, bJ, bK, bL, v, bM, bN, bO, bP, bQ, aN, w, I, aO int32
	var aj, bR, bS, bT, bU, bV, bW, bX, e, bY, bZ, aP, b0, J, q, b1 int32
	var b2, K, b3, aQ, b4, b5, b6, b7, b8, b9, ca, x, cb, cc, cd, ce int32
	var cf, cg, ch, L, ci, cj, aR, ck, cl, N, cm, cn, aS, co, y, cp int32
	var aT, cq, cr, ak, al, cs, ct, cu, cv, cw, aU, cx, cy, cz, cA, cB int32
	var cC, aV, cD, cE, cF, z, d, cG, aW, cH, cI, aX, cJ, am, cK, r int32
	var cL, cM, O, cN, P, cO, cP, cQ, cR, cS, Q, cT, cU, cV, cW, an int32
	var aY, aZ, ao, cX, cY, cZ, c0, c1, c2, c3, ap, c4, a0, c5, aq, R int32
	var c6, c7, S, c8, a1, a2, c9, da, A, db, dc, dd, ar, as, de, df int32
	var a3, dg, a4, dh, a5, a6, a7, a8, di, dj, dk, dl, dm, dn, T, do int32
	var dp, dq, a9, dr, s, ds, dt, U, du, V, dv, dw, dx, dy, dz, W int32
	var dA, dB, dC, dD, at, ba, bb, au, dE, dF, dG, dH, dI, dJ, dK, av int32
	var dL, bc, dM, aw, X, dN, dO, Y, dP, bd, be, dQ, dR, B, dS, dT int32
	var dU, ax, ay, dV, dW, bf, dX, bg, dY, bh, bi, bj, bk, dZ, d0, d1 int32
	var d2, d3, d4, Z, d5, d6, d7, bl, d8, C, d9, ea, eb, ec, aa, ed int32
	var ee, ef, bm, bn, eg, az, eh, ei, ej, ek, el, aA, em, en, eo, ab int32
	var aB, bo, ep, eq, er, es, et, eu, ev, bp, ew, ex, aC, ey, bq, br int32
	var ez, eA, bs, eB, eC, eD, eE, eF, eG, eH, aD, eI, eJ, eK, bt, eL int32
	var aE, eM, ac, eN, aF, eO, eP, eQ, eR, eS, aG, eT, eU, eV, ad, ae int32
	var D, eW, eX, eY, eZ, e0, e1, e2, f, e3, bu, aH, e4, e5, af, e6 int32
	var e7, bv, e8, c, e9, fa, E, fb, bw, fc, fd, fe, bx, t, ff, fg int32
	var aI, fh, by, bz, ag, fi, fj, fk, ah, fl, F, aJ, fm, fn, fo, G int32
	var fp, fq, aK, fr, fs, ft, aL, fu, bA, bB, bC, fv, fw, fx, bD, ai int32
	var fy, g, h, i, j, fz, fA, fB, fC, fD, fE, aM, fF, fG, fH, bE int32
	var fI, bF, bG, fJ, k, l, n, o, p, fK, fL, fM, fN, fO, fP, H int32
	var fQ, fR, fS int32
	u = 0
	bH = m.G1
	if bH == 2 {
		goto l
	}
	aN = l0
	w = u
	I = u
	aO = u
	aj = u
m:
	bR = m.G1
	if bR == 2 {
		goto n
	}
	e = u
o:
	bY = m.G1
	if bY == 0 {
		goto p
	}
	J = aN
	q = aO
q:
	b1 = m.G1
	if b1 == 0 {
		goto r
	}
	K = J
s:
	b3 = m.G1
	aQ = 0
	if base.B2i32(b3 == aQ)|base.B2i32(e == aQ) != 0 {
		goto t
	}
u:
	aV = K
v:
	cD = m.G1
	if cD == 0 {
		goto w
	}
	z = aV
	d = aj
x:
	cG = m.G1
	if z != 0 {
		goto y
	}
	aW = 1
z:
	if aW != 0 {
		goto A
	}
	r = z
B:
	cL = m.G1
	if cL == 0 {
		goto C
	}
	O = I
D:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(e == 2) != 0 {
		goto E
	}
	s = O
F:
	ds = m.G1
	if ds == 0 {
		goto G
	}
	U = w
H:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(e == 3) != 0 {
		goto I
	}
	C = U
J:
	d9 = m.G1
	if d9 == 0 {
		goto K
	}
L:
	ea = m.G1
	if base.B2i32(ea == 0)|base.B2i32(e == 4) != 0 {
		goto M
	}
	aa = r
N:
	ed = m.G1
	ee = m.G1
	if ee != 0 {
		goto O
	}
	ef = *(*int32)(unsafe.Add(a, _consts[0]))
	bm = base.B2i32(ef == 0)
P:
	if bm != 0 {
		goto Q
	}
	bn = 1
R:
	if bn != 0 {
		goto S
	}
	ac = aa
T:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(e == 6) != 0 {
		goto U
	}
	bF = ac
V:
	bG = bF
W:
	fJ = m.G1
	if fJ == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 20
	bL = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bL)))
	bM = *(*int32)(unsafe.Add(a, uint32(v)))
	bN = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aN = bM
	w = bN
	I = bP
	aO = bQ
	aj = bO
	goto m
a:
	fK = m.G2
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = p
	fM = m.G2
	fN = m.G2
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fO + 4
	fP = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(H))) = k
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(H)+16)) = o
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS + 20
	m.StepsLeft = b
	return 0
n:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	e = bX
	goto o
p:
	bZ = m.G0
	aP = bZ - 16
	m.G0 = aP
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	J = base.B2i32(b0 == 0)
	q = aP
	goto q
r:
	if J != 0 {
		aV = J
		goto v
	}
	b2 = *(*int32)(unsafe.Add(a, _consts[5]))
	K = b2
	goto s
t:
	b4 = m.G1
	if b4 == 2 {
		goto Y
	}
	x = K
Z:
	cb = m.G1
	if cb == 2 {
		goto aa
	}
	L = 0
ab:
	ci = m.G1
	if ci|x != 0 {
		goto ac
	}
e:
	cC = m.G1
	if cC == 1 {
		k = K
		l = w
		n = I
		o = aj
		p = 0
		goto a
	}
	goto u
Y:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 4
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	x = ca
	goto Z
c:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = al
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aU = 4
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + aU
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = ak
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + aU
	goto e
aa:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	L = ch
	goto ab
ac:
	cj = m.G1
	aR = 0
	if base.B2i32(cj == aR)|base.B2i32(L == aR) != 0 {
		goto ad
	}
	N = x
ae:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(L == 1) != 0 {
		goto af
	}
	y = N
ag:
	cp = m.G1
	if cp == 0 {
		goto ah
	}
ai:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(L == 2) != 0 {
		goto aj
	}
ak:
	goto e
ad:
	m.StepsLeft = b - 1
	ck = Fn9460(m, x)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		ak = x
		al = 0
		goto c
	}
	N = ck
	goto ae
af:
	m.StepsLeft = b - 1
	cn = Fn9491(m, N)
	a = m.M
	b = m.StepsLeft
	aS = 1
	co = m.G1
	if co == aS {
		ak = N
		al = aS
		goto c
	}
	y = cn
	goto ag
ah:
	aT = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*int32)(unsafe.Add(a, uint32(aT+556))) = y
	*(*int32)(unsafe.Add(a, uint32(aT+552))) = y
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn11131(m, y)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		ak = y
		al = 2
		goto c
	}
	goto ak
w:
	cE = *(*int32)(unsafe.Add(a, _consts[1]))
	cF = *(*int32)(unsafe.Add(a, _consts[2]))
	z = cF
	d = cE
	goto x
y:
	aW = cG
	goto z
A:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(e == 1) != 0 {
		goto al
	}
	am = z
am:
	cK = m.G1
	if cK == 0 {
		goto an
	}
ao:
	r = am
	goto B
al:
	m.StepsLeft = b - 1
	cI = Fn9884(m, 25240421, 4)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cJ = m.G1
	if cJ == aX {
		k = z
		l = w
		n = I
		o = d
		p = aX
		goto a
	}
	am = cI
	goto am
an:
	*(*int32)(unsafe.Add(a, _consts[2])) = am
	goto ao
C:
	cM = *(*int32)(unsafe.Add(a, _consts[3]))
	O = cM
	goto D
E:
	P = 0
	cO = m.G1
	if cO == 2 {
		goto ap
	}
	an = O
	aY = P
	aZ = P
	ao = P
aq:
	cX = m.G1
	if cX == 2 {
		goto ar
	}
	ap = P
as:
	c4 = m.G1
	if c4 == 0 {
		goto at
	}
	aq = aY
	R = aZ
au:
	c6 = m.G1
	if c6 == 0 {
		goto av
	}
	S = an
aw:
	c8 = m.G1
	a1 = 0
	if base.B2i32(c8 == a1)|base.B2i32(ap == a1) != 0 {
		goto ax
	}
ay:
	da = m.G1
	if da == 0 {
		goto az
	}
	A = S
aA:
	db = m.G1
	if db == 0 {
		goto aB
	}
	ar = R
	as = ao
aC:
	de = m.G1
	if base.B2i32(de == 0)|base.B2i32(ap == 1) != 0 {
		goto aD
	}
	a4 = A
aE:
	dh = m.G1
	if dh == 0 {
		goto aF
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dr = m.G1
	if dr == 1 {
		k = r
		l = w
		n = O
		o = d
		p = 2
		goto a
	}
	s = a9
	goto F
ap:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 16
	cS = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(Q)))
	cU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cW = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	an = cT
	aY = cW
	aZ = cU
	ao = cV
	goto aq
g:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = a8
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(T))) = a5
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aq
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 16
	a9 = 0
	goto f
ar:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 4
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	ap = c3
	goto as
at:
	m.StepsLeft = b - 1
	a0 = Fn4554(m)
	a = m.M
	b = m.StepsLeft
	c5 = *(*int32)(unsafe.Add(a, uint32(a0+12)))
	aq = a0
	R = base.B2i32(c5 == 1)
	goto au
av:
	if R != 0 {
		A = an
		goto aA
	}
	c7 = *(*int32)(unsafe.Add(a, _consts[7]))
	S = c7
	goto aw
ax:
	a2 = 0
	m.StepsLeft = b - 1
	Fn4979(m, S, 25235132, a2)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		a5 = S
		a6 = R
		a7 = ao
		a8 = a2
		goto g
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	dc = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	dd = Fn12614(m, A)
	a = m.M
	b = m.StepsLeft
	ar = dc
	as = dd
	goto aC
aD:
	m.StepsLeft = b - 1
	df = Fn9412(m, ar, A, as, aq)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	dg = m.G1
	if dg == a3 {
		a5 = A
		a6 = ar
		a7 = as
		a8 = a3
		goto g
	}
	a4 = df
	goto aE
aF:
	a9 = a4
	goto f
G:
	dt = *(*int32)(unsafe.Add(a, _consts[5]))
	U = dt
	goto H
I:
	V = 0
	dv = m.G1
	if dv == 2 {
		goto aG
	}
	at = U
	ba = V
	bb = V
	au = V
aH:
	dE = m.G1
	if dE == 2 {
		goto aI
	}
	av = V
aJ:
	dL = m.G1
	if dL == 0 {
		goto aK
	}
	aw = ba
	X = bb
aL:
	dN = m.G1
	if dN == 0 {
		goto aM
	}
	Y = at
aN:
	dP = m.G1
	bd = 0
	if base.B2i32(dP == bd)|base.B2i32(av == bd) != 0 {
		goto aO
	}
aP:
	dR = m.G1
	if dR == 0 {
		goto aQ
	}
	B = Y
aR:
	dS = m.G1
	if dS == 0 {
		goto aS
	}
	ax = X
	ay = au
aT:
	dV = m.G1
	if base.B2i32(dV == 0)|base.B2i32(av == 1) != 0 {
		goto aU
	}
	bg = B
aV:
	dY = m.G1
	if dY == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d8 = m.G1
	if d8 == 1 {
		k = r
		l = U
		n = s
		o = d
		p = 3
		goto a
	}
	C = bl
	goto J
aG:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 16
	dz = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(W)))
	dB = *(*int32)(unsafe.Add(a, uint32(W)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(W)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(W)+12))
	at = dA
	ba = dD
	bb = dB
	au = dC
	goto aH
i:
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = bk
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 4
	d4 = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bh
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = bj
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = aw
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 16
	bl = 0
	goto h
aI:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 4
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	av = dK
	goto aJ
aK:
	m.StepsLeft = b - 1
	bc = Fn4554(m)
	a = m.M
	b = m.StepsLeft
	dM = *(*int32)(unsafe.Add(a, uint32(bc+12)))
	aw = bc
	X = base.B2i32(dM == 1)
	goto aL
aM:
	if X != 0 {
		B = at
		goto aR
	}
	dO = *(*int32)(unsafe.Add(a, _consts[7]))
	Y = dO
	goto aN
aO:
	be = 0
	m.StepsLeft = b - 1
	Fn4979(m, Y, 25235132, be)
	a = m.M
	b = m.StepsLeft
	dQ = m.G1
	if dQ == 1 {
		bh = Y
		bi = X
		bj = au
		bk = be
		goto i
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	dT = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	dU = Fn12614(m, B)
	a = m.M
	b = m.StepsLeft
	ax = dT
	ay = dU
	goto aT
aU:
	m.StepsLeft = b - 1
	dW = Fn9412(m, ax, B, ay, aw)
	a = m.M
	b = m.StepsLeft
	bf = 1
	dX = m.G1
	if dX == bf {
		bh = B
		bi = ax
		bj = ay
		bk = bf
		goto i
	}
	bg = dW
	goto aV
aW:
	bl = bg
	goto h
K:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(q))) = s
	goto L
M:
	m.StepsLeft = b - 1
	eb = Fn10772(m, d, r, 2, q)
	a = m.M
	b = m.StepsLeft
	ec = m.G1
	if ec == 1 {
		k = r
		l = C
		n = s
		o = d
		p = 4
		goto a
	}
	aa = eb
	goto N
O:
	bm = d
	goto P
Q:
	bn = ed
	goto R
S:
	eg = m.G1
	if base.B2i32(eg == 0)|base.B2i32(e == 5) != 0 {
		goto aX
	}
	aE = aa
aY:
	eM = m.G1
	if eM == 0 {
		bG = aE
		goto W
	}
	ac = aE
	goto T
aX:
	az = 0
	eh = m.G1
	if eh == 2 {
		goto aZ
	}
	ab = 25403579
	aB = az
	bo = az
a0:
	ep = m.G1
	if ep == 2 {
		goto a1
	}
	bp = az
a2:
	ew = m.G1
	if ew == 0 {
		goto a3
	}
	aC = bo
a4:
	ey = m.G1
	bq = 0
	if base.B2i32(ey == bq)|base.B2i32(bp == bq) != 0 {
		goto a5
	}
	bs = ab
a6:
	eB = m.G1
	if eB == 0 {
		goto a7
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eL = m.G1
	if eL == 1 {
		k = aa
		l = C
		n = s
		o = d
		p = 5
		goto a
	}
	aE = bt
	goto aY
aZ:
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek - 12
	el = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(el)))
	em = *(*int32)(unsafe.Add(a, uint32(aA)))
	en = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	ab = em
	aB = en
	bo = eo
	goto a0
a8:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = br
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = ab
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = aC
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 12
	bt = 0
	goto j
a1:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	bp = ev
	goto a2
a3:
	ex = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = ex
	goto a4
a5:
	br = 0
	m.StepsLeft = b - 1
	ez = Fn9443(m, aC, ab, aB, br)
	a = m.M
	b = m.StepsLeft
	eA = m.G1
	if eA == 1 {
		goto a8
	}
	bs = ez
	goto a6
a7:
	bt = bs
	goto j
U:
	aF = 0
	eO = m.G1
	if eO == 2 {
		goto a9
	}
	ad = ac
	ae = aF
	D = aF
ba:
	eW = m.G1
	if eW == 2 {
		goto bb
	}
	f = aF
bc:
	e3 = m.G1
	bu = 0
	if base.B2i32(e3 == bu)|base.B2i32(f == bu) != 0 {
		goto bd
	}
	af = ad
be:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(f == 1) != 0 {
		goto bf
	}
	c = af
bg:
	e9 = m.G1
	if e9 == 0 {
		goto bh
	}
	E = ae
bi:
	fb = m.G1
	if E != 0 {
		goto bj
	}
	bw = 1
bk:
	if bw != 0 {
		goto bl
	}
	t = E
bm:
	ff = m.G1
	if ff == 0 {
		goto bn
	}
	aI = D
bo:
	fh = m.G1
	if fh|aI == 0 {
		goto bp
	}
	ag = aI
bq:
	fi = m.G1
	if base.B2i32(fi == 0)|base.B2i32(f == 3) != 0 {
		goto br
	}
	ah = t
bs:
	fl = m.G1
	if fl == 0 {
		goto bt
	}
	F = ah
	aJ = ag
bu:
	fm = m.G1
	if base.B2i32(fm == 0)|base.B2i32(f == 4) != 0 {
		goto bv
	}
	G = aJ
bw:
	fp = m.G1
	if fp == 0 {
		goto bx
	}
	aK = F
by:
	fr = m.G1
	if base.B2i32(fr == 0)|base.B2i32(f == 5) != 0 {
		goto bz
	}
	aL = aK
bA:
	fu = m.G1
	if aL != 0 {
		goto bB
	}
	bA = 1
bC:
	if bA == 0 {
		ai = c
		goto d
	}
	bB = aL
	bC = G
bD:
	fv = m.G1
	if base.B2i32(fv == 0)|base.B2i32(f == 6) != 0 {
		goto bE
	}
	bD = c
bF:
	ai = bD
d:
	fy = m.G1
	if fy == 0 {
		goto bG
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fI = m.G1
	if fI == 1 {
		k = ac
		l = C
		n = s
		o = d
		p = 6
		goto a
	}
	bF = bE
	goto V
a9:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 12
	eS = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(eS)))
	eT = *(*int32)(unsafe.Add(a, uint32(aG)))
	eU = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ad = eT
	ae = eV
	D = eU
	goto ba
b:
	fz = m.G2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = j
	fB = m.G2
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = fD + 4
	fE = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(fE)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = g
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = i
	fF = m.G2
	fG = m.G2
	fH = *(*int32)(unsafe.Add(a, uint32(fG)))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fH + 12
	bE = 0
	goto k
bb:
	eX = m.G2
	eY = m.G2
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eZ - 4
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	f = e2
	goto bc
bd:
	aH = 0
	m.StepsLeft = b - 1
	e4 = Fn10891(m, ad, 2865, aH, aH)
	a = m.M
	b = m.StepsLeft
	e5 = m.G1
	if e5 == 1 {
		g = ad
		h = ae
		i = D
		j = aH
		goto b
	}
	af = e4
	goto be
bf:
	m.StepsLeft = b - 1
	e7 = Fn9484(m, af)
	a = m.M
	b = m.StepsLeft
	bv = 1
	e8 = m.G1
	if e8 == bv {
		g = af
		h = ae
		i = D
		j = bv
		goto b
	}
	c = e7
	goto bg
bh:
	m.StepsLeft = b - 1
	fa = Fn4566(m)
	a = m.M
	b = m.StepsLeft
	E = fa
	goto bi
bj:
	bw = fb
	goto bk
bl:
	fc = m.G1
	if base.B2i32(fc == 0)|base.B2i32(f == 2) != 0 {
		goto bH
	}
	bx = E
bI:
	t = bx
	goto bm
bH:
	m.StepsLeft = b - 1
	fd = Fn4562(m)
	a = m.M
	b = m.StepsLeft
	fe = m.G1
	if fe == 1 {
		g = c
		h = E
		i = D
		j = 2
		goto b
	}
	bx = fd
	goto bI
bn:
	fg = *(*int32)(unsafe.Add(a, uint32(t+12)))
	aI = base.B2i32(fg != 1)
	goto bo
bp:
	m.StepsLeft = b - 1
	by = Fn4501(m, t)
	a = m.M
	b = m.StepsLeft
	bz = base.B2i32(by == 0)
	if by == 0 {
		F = t
		aJ = bz
		goto bu
	}
	ag = bz
	goto bq
br:
	m.StepsLeft = b - 1
	fj = Fn9433(m, c)
	a = m.M
	b = m.StepsLeft
	fk = m.G1
	if fk == 1 {
		g = c
		h = t
		i = ag
		j = 3
		goto b
	}
	ah = fj
	goto bs
bt:
	if ah == 0 {
		bB = ah
		bC = ag
		goto bD
	}
	ai = c
	goto d
bv:
	m.StepsLeft = b - 1
	fn = Fn4506(m, c)
	a = m.M
	b = m.StepsLeft
	fo = m.G1
	if fo == 1 {
		g = c
		h = F
		i = aJ
		j = 4
		goto b
	}
	G = fn
	goto bw
bx:
	fq = base.B2i32(F == G)
	if F == G {
		ai = c
		goto d
	}
	aK = fq
	goto by
bz:
	m.StepsLeft = b - 1
	fs = Fn9433(m, c)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		g = c
		h = aK
		i = G
		j = 5
		goto b
	}
	aL = fs
	goto bA
bB:
	bA = fu
	goto bC
bE:
	m.StepsLeft = b - 1
	fw = Fn9578(m, c)
	a = m.M
	b = m.StepsLeft
	fx = m.G1
	if fx == 1 {
		g = c
		h = bB
		i = bC
		j = 6
		goto b
	}
	bD = fw
	goto bF
bG:
	bE = ai
	goto k
X:
	m.G0 = q + 16
	m.StepsLeft = b
	return bG
}
func Fn336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aO, aP, aQ, aR, aS, e, aT, aU, aV, aW, aX, aY, c, F, af int32
	var G, ag, H, aZ, a0, a1, a2, a3, a4, a5, f, a6, a7, ah, ai, w int32
	var g, aj, a8, ak, a9, o, I, ba, J, p, bb, K, al, q, h, i int32
	var bc, bd, am, an, be, bf, bg, bh, bi, L, bj, bk, bl, x, N, ao int32
	var bm, bn, bo, bp, bq, br, bs, ap, bt, bu, O, bv, aq, ar, bw, bx int32
	var as, by, bz, bA, bB, bC, bD, bE, P, bF, bG, bH, at, bI, au, y int32
	var bJ, z, bK, av, aw, bL, bM, bN, bO, bP, Q, bQ, bR, bS, A, R int32
	var ax, bT, bU, bV, bW, bX, bY, bZ, ay, b0, b1, S, b2, az, aA, b3 int32
	var b4, aB, b5, b6, b7, b8, b9, ca, cb, T, cc, cd, ce, aC, aD, cf int32
	var U, cg, aE, aF, aG, ch, aH, j, k, l, ci, B, cj, aI, ck, cl int32
	var C, cm, cn, co, V, cp, D, W, X, Y, cq, aJ, cr, cs, ct, cu int32
	var cv, Z, cw, cx, cy, E, aa, ab, cz, cA, cB, cC, cD, cE, cF, ac int32
	var cG, aK, cH, cI, ad, cJ, aL, cK, cL, aM, aN, cM, cN, cO, cP, cQ int32
	var cR, ae, cS, cT, cU, cV, cW, r, s, t, u, v, cX, cY, cZ, c0 int32
	var c1, c2, n, c3, c4, c5 int32
	d = 0
	aO = m.G1
	if aO == 2 {
		goto g
	}
	c = l0
	F = l2
	af = d
	G = d
	ag = d
	H = d
h:
	aZ = m.G1
	if aZ == 2 {
		goto i
	}
	f = d
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	w = af
	g = ag
	aj = d
l:
	a8 = m.G1
	if a8 == 0 {
		goto m
	}
	q = w
	h = G
	i = H
n:
	bc = m.G1
	if bc == 0 {
		goto o
	}
p:
	bd = m.G1
	am = 0
	if base.B2i32(bd == am)|base.B2i32(f == am) != 0 {
		goto q
	}
	au = h
r:
	y = au
s:
	bJ = m.G1
	if bJ != 0 {
		goto t
	}
	z = 4598323
u:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	U = i
w:
	cg = m.G1
	if cg == 0 {
		j = z
		k = y
		l = U
		goto b
	}
	aE = z
	aF = y
	aG = U
x:
	ch = m.G1
	if ch != 0 {
		goto y
	}
	aH = 4598323
z:
	j = aH
	k = aF
	l = aG
b:
	ci = m.G1
	if ci == 0 {
		goto A
	}
	B = c
B:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	C = B
D:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	V = C
F:
	cp = m.G1
	if cp == 0 {
		goto G
	}
	D = V
	W = j
	X = k
	Y = l
c:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	cW = m.G1
	if cW == 0 {
		goto J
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
	e = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = aT
	F = aU
	af = aV
	G = aY
	ag = aW
	H = aX
	goto h
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = v
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 24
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
	ah = a7 - 16
	m.G0 = ah
	ai = 0
	w = ai
	g = ah
	aj = base.B2i32(c < ai)
	goto l
m:
	if aj != 0 {
		D = c
		W = w
		X = G
		Y = H
		goto c
	}
	ak = 2
	if c != 0 {
		goto K
	}
	o = w
	I = ak
L:
	if uint32(c) <= uint32(o) {
		J = ak
		p = o
		goto M
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o<<2+l1)))
	J = ba
	p = o + 1
M:
	if uint32(c) <= uint32(p) {
		goto N
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p<<2+l1)))
	K = bb
	al = p + 1
O:
	if al != c {
		D = c
		W = K
		X = I
		Y = J
		goto c
	}
	q = K
	h = I
	i = J
	goto n
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = 1
	I = a9
	goto L
N:
	K = 2
	al = p
	goto O
o:
	switch c {
	case 0:
	case 1:
		y = h
		goto s
	case 2:
		aE = q
		aF = h
		aG = i
		goto x
	default:
		j = q
		k = h
		l = i
		goto b
	}
	goto p
q:
	an = 0
	be = m.G1
	if be == 2 {
		goto P
	}
	x = 25339607
	N = 11
	ao = an
Q:
	bm = m.G1
	if bm == 2 {
		goto R
	}
	ap = an
S:
	bt = m.G1
	if bt == 0 {
		goto T
	}
	O = ao
U:
	bv = m.G1
	aq = 0
	if base.B2i32(bv == aq)|base.B2i32(ap == aq) != 0 {
		goto V
	}
	as = x
W:
	by = m.G1
	if by == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bI = m.G1
	if bI == 1 {
		r = c
		s = q
		t = h
		u = i
		v = 0
		goto a
	}
	au = at
	goto r
P:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 12
	bi = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(L)))
	bk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(L)+8))
	x = bj
	N = bk
	ao = bl
	goto Q
Y:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = ar
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(P))) = x
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 12
	at = 0
	goto d
R:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ap = bs
	goto S
T:
	bu = *(*int32)(unsafe.Add(a, _consts[4]))
	O = bu
	goto U
V:
	ar = 0
	m.StepsLeft = b - 1
	bw = Fn9443(m, O, x, N, ar)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto Y
	}
	as = bw
	goto W
X:
	at = as
	goto d
t:
	z = q
	goto u
v:
	av = 2
	aw = 0
	bL = m.G1
	if bL == av {
		goto Z
	}
	A = 25318555
	R = av
	ax = aw
aa:
	bT = m.G1
	if bT == 2 {
		goto ab
	}
	ay = aw
ac:
	b0 = m.G1
	if b0 == 0 {
		goto ad
	}
	S = ax
ae:
	b2 = m.G1
	az = 0
	if base.B2i32(b2 == az)|base.B2i32(ay == az) != 0 {
		goto af
	}
	aB = A
ag:
	b5 = m.G1
	if b5 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aD = 1
	cf = m.G1
	if cf == aD {
		r = c
		s = z
		t = y
		u = i
		v = aD
		goto a
	}
	U = aC
	goto w
Z:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 12
	bP = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bP)))
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	bR = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	A = bQ
	R = bR
	ax = bS
	goto aa
ai:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aA
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(T))) = A
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 12
	aC = 0
	goto e
ab:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	ay = bZ
	goto ac
ad:
	b1 = *(*int32)(unsafe.Add(a, _consts[4]))
	S = b1
	goto ae
af:
	aA = 0
	m.StepsLeft = b - 1
	b3 = Fn9443(m, S, A, R, aA)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		goto ai
	}
	aB = b3
	goto ag
ah:
	aC = aB
	goto e
y:
	aH = aE
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	B = g + 8
	goto B
C:
	aI = 2
	m.StepsLeft = b - 1
	ck = Fn459(m, aI, B, 25318555)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		r = B
		s = j
		t = k
		u = l
		v = aI
		goto a
	}
	C = ck
	goto D
E:
	m.StepsLeft = b - 1
	cn = Fn460(m, F, C, j)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		r = C
		s = j
		t = k
		u = l
		v = 3
		goto a
	}
	V = cn
	goto F
G:
	m.G0 = g + 16
	m.StepsLeft = b
	return V
H:
	aJ = 0
	cr = m.G1
	if cr == 2 {
		goto aj
	}
	E = D
	aa = aJ
	ab = 3
ak:
	cz = m.G1
	if cz == 2 {
		goto al
	}
	ac = aJ
am:
	cG = m.G1
	aK = 0
	if base.B2i32(cG == aK)|base.B2i32(ac == aK) != 0 {
		goto an
	}
	ad = E
ao:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(ac == 1) != 0 {
		goto ap
	}
aq:
	cL = m.G1
	if cL == 0 {
		goto ar
	}
as:
	cV = m.G1
	if cV == 1 {
		r = D
		s = W
		t = X
		u = Y
		v = 4
		goto a
	}
	goto I
aj:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 12
	cv = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	cx = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	E = cw
	aa = cx
	ab = cy
	goto ak
f:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aN
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ab
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	goto as
al:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	ac = cF
	goto am
an:
	m.StepsLeft = b - 1
	cH = Fn10738(m, E, aa, ab)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		aM = E
		aN = 0
		goto f
	}
	ad = cH
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5150(m, ad)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cK = m.G1
	if cK == aL {
		aM = ad
		aN = aL
		goto f
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, aN, aO, aP, aQ, aR, e, aS, aT, aU, aV, aW, aX, c, F, af int32
	var G, ag, H, aY, aZ, a0, a1, a2, a3, a4, f, a5, a6, ah, ai, w int32
	var g, aj, a7, ak, a8, o, I, a9, J, p, ba, K, al, q, h, i int32
	var bb, bc, am, an, bd, be, bf, bg, bh, L, bi, bj, bk, x, N, ao int32
	var bl, bm, bn, bo, bp, bq, br, ap, bs, bt, O, bu, aq, ar, bv, bw int32
	var as, bx, by, bz, bA, bB, bC, bD, P, bE, bF, bG, at, bH, au, y int32
	var bI, z, bJ, av, bK, bL, bM, bN, bO, Q, bP, bQ, bR, A, R, aw int32
	var bS, bT, bU, bV, bW, bX, bY, ax, bZ, b0, S, b1, ay, az, b2, b3 int32
	var aA, b4, b5, b6, b7, b8, b9, ca, T, cb, cc, cd, aB, aC, ce, U int32
	var cf, aD, aE, aF, cg, aG, j, k, l, ch, B, ci, aH, cj, ck, C int32
	var cl, cm, cn, V, co, D, W, X, Y, cp, aI, cq, cr, cs, ct, cu int32
	var Z, cv, cw, cx, E, aa, ab, cy, cz, cA, cB, cC, cD, cE, ac, cF int32
	var aJ, cG, cH, ad, cI, aK, cJ, cK, aL, aM, cL, cM, cN, cO, cP, cQ int32
	var ae, cR, cS, cT, cU, cV, r, s, t, u, v, cW, cX, cY, cZ, c0 int32
	var c1, n, c2, c3, c4 int32
	d = 0
	aN = m.G1
	if aN == 2 {
		goto g
	}
	c = l0
	F = l2
	af = d
	G = d
	ag = d
	H = d
h:
	aY = m.G1
	if aY == 2 {
		goto i
	}
	f = d
j:
	a5 = m.G1
	if a5 == 0 {
		goto k
	}
	w = af
	g = ag
	aj = d
l:
	a7 = m.G1
	if a7 == 0 {
		goto m
	}
	q = w
	h = G
	i = H
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
p:
	bc = m.G1
	am = 0
	if base.B2i32(bc == am)|base.B2i32(f == am) != 0 {
		goto q
	}
	au = h
r:
	y = au
s:
	bI = m.G1
	if bI != 0 {
		goto t
	}
	z = 4598323
u:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	U = i
w:
	cf = m.G1
	if cf == 0 {
		j = z
		k = y
		l = U
		goto b
	}
	aD = z
	aE = y
	aF = U
x:
	cg = m.G1
	if cg != 0 {
		goto y
	}
	aG = 4598323
z:
	j = aG
	k = aE
	l = aF
b:
	ch = m.G1
	if ch == 0 {
		goto A
	}
	B = c
B:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	C = B
D:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	V = C
F:
	co = m.G1
	if co == 0 {
		goto G
	}
	D = V
	W = j
	X = k
	Y = l
c:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(f == 4) != 0 {
		goto H
	}
I:
	cV = m.G1
	if cV == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	aT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	c = aS
	F = aT
	af = aU
	G = aX
	ag = aV
	H = aW
	goto h
a:
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = v
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 4
	c1 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 + 24
	m.StepsLeft = b
	return 0
i:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	f = a4
	goto j
k:
	a6 = m.G0
	ah = a6 - 16
	m.G0 = ah
	ai = 0
	w = ai
	g = ah
	aj = base.B2i32(c < ai)
	goto l
m:
	if aj != 0 {
		D = c
		W = w
		X = G
		Y = H
		goto c
	}
	ak = 2
	if c != 0 {
		goto K
	}
	o = w
	I = ak
L:
	if uint32(c) <= uint32(o) {
		J = ak
		p = o
		goto M
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o<<2+l1)))
	J = a9
	p = o + 1
M:
	if uint32(c) <= uint32(p) {
		goto N
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p<<2+l1)))
	K = ba
	al = p + 1
O:
	if al != c {
		D = c
		W = K
		X = I
		Y = J
		goto c
	}
	q = K
	h = I
	i = J
	goto n
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = 1
	I = a8
	goto L
N:
	K = 2
	al = p
	goto O
o:
	switch c {
	case 0:
	case 1:
		y = h
		goto s
	case 2:
		aD = q
		aE = h
		aF = i
		goto x
	default:
		j = q
		k = h
		l = i
		goto b
	}
	goto p
q:
	an = 0
	bd = m.G1
	if bd == 2 {
		goto P
	}
	x = 25340861
	N = 26
	ao = an
Q:
	bl = m.G1
	if bl == 2 {
		goto R
	}
	ap = an
S:
	bs = m.G1
	if bs == 0 {
		goto T
	}
	O = ao
U:
	bu = m.G1
	aq = 0
	if base.B2i32(bu == aq)|base.B2i32(ap == aq) != 0 {
		goto V
	}
	as = x
W:
	bx = m.G1
	if bx == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bH = m.G1
	if bH == 1 {
		r = c
		s = q
		t = h
		u = i
		v = 0
		goto a
	}
	au = at
	goto r
P:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 12
	bh = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(L)+8))
	x = bi
	N = bj
	ao = bk
	goto Q
Y:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ar
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(P))) = x
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 12
	at = 0
	goto d
R:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	ap = br
	goto S
T:
	bt = *(*int32)(unsafe.Add(a, _consts[4]))
	O = bt
	goto U
V:
	ar = 0
	m.StepsLeft = b - 1
	bv = Fn9443(m, O, x, N, ar)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto Y
	}
	as = bv
	goto W
X:
	at = as
	goto d
t:
	z = q
	goto u
v:
	av = 0
	bK = m.G1
	if bK == 2 {
		goto Z
	}
	A = 25166055
	R = 7
	aw = av
aa:
	bS = m.G1
	if bS == 2 {
		goto ab
	}
	ax = av
ac:
	bZ = m.G1
	if bZ == 0 {
		goto ad
	}
	S = aw
ae:
	b1 = m.G1
	ay = 0
	if base.B2i32(b1 == ay)|base.B2i32(ax == ay) != 0 {
		goto af
	}
	aA = A
ag:
	b4 = m.G1
	if b4 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = 1
	ce = m.G1
	if ce == aC {
		r = c
		s = z
		t = y
		u = i
		v = aC
		goto a
	}
	U = aB
	goto w
Z:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 12
	bO = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(Q)))
	bQ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bR = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	A = bP
	R = bQ
	aw = bR
	goto aa
ai:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = az
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(T))) = A
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 12
	aB = 0
	goto e
ab:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	ax = bY
	goto ac
ad:
	b0 = *(*int32)(unsafe.Add(a, _consts[4]))
	S = b0
	goto ae
af:
	az = 0
	m.StepsLeft = b - 1
	b2 = Fn9443(m, S, A, R, az)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto ai
	}
	aA = b2
	goto ag
ah:
	aB = aA
	goto e
y:
	aG = aD
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = k
	B = g + 8
	goto B
C:
	aH = 2
	m.StepsLeft = b - 1
	cj = Fn459(m, aH, B, 25318555)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		r = B
		s = j
		t = k
		u = l
		v = aH
		goto a
	}
	C = cj
	goto D
E:
	m.StepsLeft = b - 1
	cm = Fn490(m, F, C, j)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		r = C
		s = j
		t = k
		u = l
		v = 3
		goto a
	}
	V = cm
	goto F
G:
	m.G0 = g + 16
	m.StepsLeft = b
	return V
H:
	aI = 0
	cq = m.G1
	if cq == 2 {
		goto aj
	}
	E = D
	aa = aI
	ab = 3
ak:
	cy = m.G1
	if cy == 2 {
		goto al
	}
	ac = aI
am:
	cF = m.G1
	aJ = 0
	if base.B2i32(cF == aJ)|base.B2i32(ac == aJ) != 0 {
		goto an
	}
	ad = E
ao:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(ac == 1) != 0 {
		goto ap
	}
aq:
	cK = m.G1
	if cK == 0 {
		goto ar
	}
as:
	cU = m.G1
	if cU == 1 {
		r = D
		s = W
		t = X
		u = Y
		v = 4
		goto a
	}
	goto I
aj:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 12
	cu = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(Z)))
	cw = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	E = cv
	aa = cw
	ab = cx
	goto ak
f:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aM
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = aL
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = ab
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 12
	goto as
al:
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB - 4
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	ac = cE
	goto am
an:
	m.StepsLeft = b - 1
	cG = Fn10738(m, E, aa, ab)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		aL = E
		aM = 0
		goto f
	}
	ad = cG
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn5150(m, ad)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cJ = m.G1
	if cJ == aK {
		aL = ad
		aM = aK
		goto f
	}
	goto aq
ar:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn433(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aq, ar, as, at, au, i, av, aw, ax, ay, az, c, j, S, T int32
	var k, aA, aB, aC, aD, aE, aF, aG, f, aH, aI, U, g, l, aJ, aK int32
	var V, W, E, d, e, aL, x, F, G, aM, X, aN, aO, Y, aP, Z int32
	var aa, aQ, H, aR, I, ab, ac, aS, y, ad, J, n, aT, ae, aU, aV int32
	var aW, aX, aY, K, aZ, a0, a1, z, L, af, a2, a3, a4, a5, a6, a7 int32
	var a8, ag, a9, ba, N, bb, ah, bc, bd, ai, be, bf, bg, bh, bi, bj int32
	var bk, O, bl, bm, bn, aj, ak, bo, P, bp, al, o, bq, br, p, bs int32
	var am, bt, bu, bv, Q, bw, A, bx, by, an, bz, bA, ao, R, ap, bB int32
	var q, B, C, D, bC, bD, bE, r, s, t, u, v, bF, bG, bH, bI int32
	var bJ, bK, w, bL, bM, bN int32
	h = 0
	aq = m.G1
	if aq == 2 {
		goto d
	}
	c = l0
	j = h
	S = h
	T = h
	k = h
e:
	aA = m.G1
	if aA == 2 {
		goto f
	}
	f = h
g:
	aH = m.G1
	if aH == 0 {
		goto h
	}
	g = S
	l = T
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	E = j
	d = g
	e = k
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
	G = E
m:
	aM = m.G1
	X = 0
	if base.B2i32(aM == X)|base.B2i32(f == X) != 0 {
		goto n
	}
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
	Y = G
q:
	aP = m.G1
	if aP != 0 {
		goto r
	}
	Z = c + 20
	aa = 1
	if e&aa == 0 {
		goto s
	}
	H = Z
t:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = H
	ab = aa
	ac = base.B2i32(aR&128 == 0)
u:
	aS = m.G1
	if ac|aS == 0 {
		goto v
	}
	J = I
	n = ab
w:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
	P = J
y:
	bp = m.G1
	if bp == 0 {
		R = P
		ap = n
		goto z
	}
	al = P
	o = n
A:
	bq = m.G1
	if bq == 0 {
		goto B
	}
	p = al
C:
	bs = m.G1
	if p != 0 {
		goto D
	}
	am = 1
E:
	if am != 0 {
		goto F
	}
	A = p
G:
	bx = m.G1
	if bx == 0 {
		goto H
	}
I:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(f == 3) != 0 {
		goto J
	}
	ao = A
K:
	R = ao
	ap = o
z:
	bB = m.G1
	if bB == 0 {
		goto L
	}
	q = R
	B = ap
	C = d
	D = e
b:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(f == 4) != 0 {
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
d:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 20
	au = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+16))
	az = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = av
	j = az
	S = aw
	T = ax
	k = ay
	goto e
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = v
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
	m.StepsLeft = b
	return 0
f:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	f = aG
	goto g
h:
	aI = m.G0
	U = aI - 16
	m.G0 = U
	g = base.B2i32(c == 0)
	l = U
	goto i
j:
	if g != 0 {
		q = c
		B = j
		C = g
		D = k
		goto b
	}
	if c&3 != 0 {
		q = c
		B = j
		C = g
		D = k
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK&31 != 12 {
		q = c
		B = j
		C = g
		D = k
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	W = V & -2
	E = W
	d = W
	e = V
	goto k
l:
	x = E
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 25599972 {
		Y = x
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if F != 0 {
		x = F
		goto P
	}
	G = F
	goto m
n:
	m.StepsLeft = b - 1
	Fn5019(m, d, 25599972)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		r = c
		s = G
		t = d
		u = e
		v = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	I = c
	ab = Y
	ac = d
	goto u
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	H = aQ
	goto t
v:
	y = *(*int32)(unsafe.Add(a, uint32(I)+32))
	ad = base.B2i32(y&1 == 0)
	if y&1 == 0 {
		al = ad
		o = y
		goto A
	}
	J = ad
	n = y
	goto w
x:
	ae = 0
	aU = m.G1
	if aU == 2 {
		goto Q
	}
	z = n
	L = 2000000001
	af = ae
R:
	a2 = m.G1
	if a2 == 2 {
		goto S
	}
	ag = ae
T:
	a9 = m.G1
	if a9 == 0 {
		goto U
	}
	N = af
V:
	bb = m.G1
	ah = 0
	if base.B2i32(bb == ah)|base.B2i32(ag == ah) != 0 {
		goto W
	}
	ai = z
X:
	be = m.G1
	if be == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = 1
	bo = m.G1
	if bo == ak {
		r = J
		s = n
		t = d
		u = e
		v = ak
		goto a
	}
	P = aj
	goto y
Q:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 12
	aY = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = *(*int32)(unsafe.Add(a, uint32(K)))
	a0 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	z = aZ
	L = a0
	af = a1
	goto R
Z:
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 4
	bk = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(O))) = z
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 12
	aj = 0
	goto c
S:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ag = a8
	goto T
U:
	ba = *(*int32)(unsafe.Add(a, _consts[8]))
	N = ba
	goto V
W:
	m.StepsLeft = b - 1
	bc = Fn8556(m, N, z, L)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		goto Z
	}
	ai = bc
	goto X
Y:
	aj = ai
	goto c
B:
	br = *(*int32)(unsafe.Add(a, _consts[9]))
	p = br
	goto C
D:
	am = bs
	goto E
F:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 2) != 0 {
		goto aa
	}
	Q = p
ab:
	bw = m.G1
	if bw == 0 {
		goto ac
	}
ad:
	A = Q
	goto G
aa:
	m.StepsLeft = b - 1
	bu = Fn9884(m, 25224241, 3)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		r = p
		s = o
		t = d
		u = e
		v = 2
		goto a
	}
	Q = bu
	goto ab
ac:
	*(*int32)(unsafe.Add(a, _consts[9])) = Q
	goto ad
H:
	*(*int32)(unsafe.Add(a, uint32(l))) = 2000000001
	goto I
J:
	an = 1
	m.StepsLeft = b - 1
	bz = Fn10772(m, o, A, an, l)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == an {
		r = A
		s = o
		t = d
		u = e
		v = 3
		goto a
	}
	ao = bz
	goto K
L:
	m.G0 = l + 16
	m.StepsLeft = b
	return R
M:
	m.StepsLeft = b - 1
	Fn5020(m, q, 25261108)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		r = q
		s = B
		t = C
		u = D
		v = 4
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn435(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, aD, aE, aF, aG, aH, k, aI, aJ, aK, aL, aM, c, Z, aa, l int32
	var n, aN, aO, aP, aQ, aR, aS, aT, g, aU, aV, ab, h, d, aW, aX int32
	var ac, ad, G, e, f, aY, x, H, I, aZ, ae, a0, a1, af, a2, ag int32
	var a3, J, a4, y, i, a5, ah, a6, ai, a7, a8, a9, ba, bb, K, bc int32
	var bd, be, z, L, aj, bf, bg, bh, bi, bj, bk, bl, ak, bm, bn, N int32
	var bo, al, bp, bq, am, br, bs, bt, bu, bv, bw, bx, O, by, bz, bA int32
	var an, ao, bB, P, bC, o, bD, bE, bF, Q, bG, ap, aq, ar, as, R int32
	var at, S, A, T, bH, au, bI, bJ, bK, bL, bM, B, bN, bO, bP, bQ int32
	var U, V, p, av, bR, bS, bT, bU, bV, bW, bX, aw, bY, bZ, W, X int32
	var b0, ax, b1, b2, ay, b3, b4, b5, b6, b7, b8, b9, C, ca, cb, cc int32
	var az, cd, aA, Y, aB, aC, ce, q, D, E, F, cf, cg, ch, r, s int32
	var t, u, v, ci, cj, ck, cl, cm, cn, w, co, cp, cq int32
	j = 0
	aD = m.G1
	if aD == 2 {
		goto e
	}
	c = l0
	Z = j
	aa = j
	l = j
	n = j
f:
	aN = m.G1
	if aN == 2 {
		goto g
	}
	g = j
h:
	aU = m.G1
	if aU == 0 {
		goto i
	}
	h = Z
	d = aa
j:
	aW = m.G1
	if aW == 0 {
		goto k
	}
	G = h
	e = l
	f = n
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	I = G
n:
	aZ = m.G1
	ae = 0
	if base.B2i32(aZ == ae)|base.B2i32(g == ae) != 0 {
		goto o
	}
p:
	a1 = m.G1
	if a1 == 0 {
		goto q
	}
	af = I
r:
	a2 = m.G1
	if a2 == 0 {
		goto s
	}
	y = c
	i = af
t:
	a5 = m.G1
	if i != 0 {
		goto u
	}
	ah = 1
v:
	if ah != 0 {
		goto w
	}
	o = y
x:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(g == 2) != 0 {
		goto y
	}
z:
	bF = m.G1
	if bF == 0 {
		goto A
	}
	S = o
	A = i
	T = e
B:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
	aA = S
D:
	Y = aA
	aB = A
	aC = T
E:
	ce = m.G1
	if ce == 0 {
		goto F
	}
	q = Y
	D = aB
	E = aC
	F = f
b:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 4) != 0 {
		goto G
	}
H:
	ch = m.G1
	if ch == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 20
	aH = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aI
	Z = aM
	aa = aJ
	l = aK
	n = aL
	goto f
a:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = v
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(w))) = r
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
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
	g = aT
	goto h
i:
	aV = m.G0
	ab = aV - 16
	m.G0 = ab
	h = base.B2i32(c == 0)
	d = ab
	goto j
k:
	if h != 0 {
		q = c
		D = h
		E = l
		F = n
		goto b
	}
	if c&3 != 0 {
		q = c
		D = h
		E = l
		F = n
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX&31 != 12 {
		q = c
		D = h
		E = l
		F = n
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ad = ac & -2
	G = ad
	e = ac
	f = ad
	goto l
m:
	x = G
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 25599972 {
		af = x
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if H != 0 {
		x = H
		goto J
	}
	I = H
	goto n
o:
	m.StepsLeft = b - 1
	Fn5019(m, f, 25599972)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		r = c
		s = I
		t = e
		u = f
		v = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ag = c + 20
	if e&1 == 0 {
		goto K
	}
	J = ag
L:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	y = J
	i = a4 & 128
	goto t
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	J = a3
	goto L
u:
	ah = a5
	goto v
w:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(g == 1) != 0 {
		goto M
	}
	P = y
N:
	bC = m.G1
	if bC == 0 {
		Y = P
		aB = i
		aC = e
		goto E
	}
	o = P
	goto x
M:
	ai = 0
	a7 = m.G1
	if a7 == 2 {
		goto O
	}
	z = 25340881
	L = 6
	aj = ai
P:
	bf = m.G1
	if bf == 2 {
		goto Q
	}
	ak = ai
R:
	bm = m.G1
	if bm == 0 {
		goto S
	}
	N = aj
T:
	bo = m.G1
	al = 0
	if base.B2i32(bo == al)|base.B2i32(ak == al) != 0 {
		goto U
	}
	am = z
V:
	br = m.G1
	if br == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ao = 1
	bB = m.G1
	if bB == ao {
		r = y
		s = i
		t = e
		u = f
		v = ao
		goto a
	}
	P = an
	goto N
O:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 12
	bb = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	bd = *(*int32)(unsafe.Add(a, uint32(K)+4))
	be = *(*int32)(unsafe.Add(a, uint32(K)+8))
	z = bc
	L = bd
	aj = be
	goto P
X:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 4
	bx = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(O))) = z
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + 12
	an = 0
	goto c
Q:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	ak = bl
	goto R
S:
	bn = *(*int32)(unsafe.Add(a, _consts[4]))
	N = bn
	goto T
U:
	m.StepsLeft = b - 1
	bp = Fn9443(m, N, z, L, 2)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto X
	}
	am = bp
	goto V
W:
	an = am
	goto c
y:
	m.StepsLeft = b - 1
	Fn475(m, o)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		r = o
		s = i
		t = e
		u = f
		v = 2
		goto a
	}
	goto z
A:
	Q = *(*int32)(unsafe.Add(a, uint32(o)+28))
	bG = *(*int32)(unsafe.Add(a, _consts[10]))
	if Q < 0 {
		goto Y
	}
	ap = 43
Z:
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = Q >> 31
	ar = aq ^ Q - aq
	as = 3600
	R = base.I32_div_u_s(ar, as)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = R
	at = base.I32_div_u_s((ar-R*as)&65535, int32(60))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = at
	S = at
	A = bG
	T = R
	goto B
Y:
	ap = 45
	goto Z
C:
	au = 0
	bI = m.G1
	if bI == 2 {
		goto aa
	}
	U = A
	V = 25293804
	p = d
	av = au
ab:
	bR = m.G1
	if bR == 2 {
		goto ac
	}
	aw = au
ad:
	bY = m.G1
	if bY == 0 {
		goto ae
	}
	X = av
af:
	b0 = m.G1
	ax = 0
	if base.B2i32(b0 == ax)|base.B2i32(aw == ax) != 0 {
		goto ag
	}
	ay = p
ah:
	b3 = m.G1
	if b3 == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cd = m.G1
	if cd == 1 {
		r = S
		s = A
		t = T
		u = f
		v = 3
		goto a
	}
	aA = az
	goto D
aa:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 16
	bM = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(B)))
	bO = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(B)+12))
	U = bN
	V = bO
	p = bP
	av = bQ
	goto ab
aj:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = 0
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(C))) = U
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = X
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 16
	az = 0
	goto d
ac:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	aw = bX
	goto ad
ae:
	bZ = m.G0
	W = bZ - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = p
	X = W
	goto af
ag:
	m.StepsLeft = b - 1
	b1 = Fn9295(m, U, V, p)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto aj
	}
	ay = b1
	goto ah
ai:
	m.G0 = X + 16
	az = ay
	goto d
F:
	m.G0 = d + 16
	m.StepsLeft = b
	return Y
G:
	m.StepsLeft = b - 1
	Fn5020(m, q, 25261108)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		r = q
		s = D
		t = E
		u = F
		v = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aY, aZ, a0, a1, a2, i, a3, a4, a5, a6, a7, a8, v, w, z int32
	var ar, as, x, a9, ba, bb, bc, bd, be, bf, g, bg, bh, at, A, d int32
	var bi, B, C, bj, D, au, R, E, S, bk, av, bl, bm, aw, F, G int32
	var f, bn, bo, ax, bp, j, bq, br, k, l, bs, bt, T, bu, bv, bw int32
	var bx, by, n, bz, bA, bB, bC, bD, bE, h, H, U, I, ay, az, bF int32
	var bG, bH, bI, bJ, bK, bL, aA, bM, bN, aB, J, c, bO, aC, aD, bP int32
	var aE, V, W, X, bQ, aF, bR, bS, Y, bT, bU, bV, Z, bW, bX, bY int32
	var bZ, b0, b1, b2, o, b3, b4, b5, aG, b6, aa, b7, aH, ab, K, b8 int32
	var L, b9, ca, cb, N, cc, ac, cd, ce, cf, cg, ch, ad, ci, cj, ck int32
	var ae, e, aI, cl, cm, cn, co, cp, cq, cr, af, cs, ct, ag, aJ, O int32
	var cu, cv, cw, aK, cx, cy, ah, cz, P, cA, cB, aL, cC, aM, cD, aN int32
	var aO, cE, cF, cG, cH, cI, cJ, ai, cK, cL, cM, aP, cN, aj, cO, ak int32
	var aQ, aR, aS, cP, aT, cQ, cR, cS, cT, cU, al, cV, cW, cX, Q, am int32
	var an, cY, cZ, c0, c1, c2, c3, c4, ao, c5, aU, c6, c7, ap, c8, aV int32
	var c9, da, aW, aX, db, dc, dd, de, df, dg, aq, dh, di, dj, dk, dl int32
	var p, q, r, s, t, dm, dn, do, dp, dq, dr, u, ds, dt, du int32
	var dv int64
	y = 0
	aY = m.G1
	if aY == 2 {
		goto i
	}
	v = l0
	w = l1
	z = l2
	ar = y
	as = y
	x = y
j:
	a9 = m.G1
	if a9 == 2 {
		goto k
	}
	g = y
l:
	bg = m.G1
	if bg == 0 {
		goto m
	}
	A = ar
	d = as
n:
	bi = m.G1
	if bi == 0 {
		goto o
	}
	B = v
	C = A
p:
	bj = m.G1
	if bj == 0 {
		goto q
	}
	E = B
	S = w
r:
	bk = m.G1
	av = 0
	if base.B2i32(bk == av)|base.B2i32(g == av) != 0 {
		goto s
	}
	aw = C
t:
	F = E
	G = S
	f = aw
b:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
	j = G
v:
	bq = m.G1
	if bq == 0 {
		goto w
	}
	k = F
	l = x
x:
	bs = m.G1
	if bs == 0 {
		goto y
	}
z:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	aa = f
B:
	b7 = m.G1
	if b7 != 0 {
		goto C
	}
	aH = k + aa
D:
	ab = aH
	K = aa
E:
	b8 = m.G1
	if b8 == 0 {
		goto F
	}
	L = ab
G:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
	N = L
I:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
	aj = N
K:
	cO = m.G1
	if cO == 0 {
		goto L
	}
	ak = aj
	aQ = j
	aR = K
	aS = l
M:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
O:
	dl = m.G1
	if dl == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 24
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	v = a3
	w = a8
	z = a4
	ar = a5
	as = a6
	x = a7
	goto j
a:
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = t
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 4
	dr = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(u))) = p
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 24
	m.StepsLeft = b
	return 0
k:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	g = bf
	goto l
m:
	bh = m.G0
	at = bh - 48
	m.G0 = at
	A = base.B2i32(2 <= uint32(v))
	d = at
	goto n
o:
	if A != 0 {
		ak = v
		aQ = w
		aR = A
		aS = x
		goto M
	}
	B = base.B2i32(v != 1)
	C = 0
	goto p
q:
	if B != 0 {
		F = B
		G = w
		f = C
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(w)))
	au = 0
	R = base.B2i32(D&1 == au)
	if R != au {
		E = D
		S = R
		goto r
	}
	F = D
	G = R
	f = D >> 1
	goto b
s:
	m.StepsLeft = b - 1
	bl = Fn7346(m, E)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		p = E
		q = S
		r = C
		s = x
		t = 0
		goto a
	}
	aw = bl
	goto t
u:
	m.StepsLeft = b - 1
	bo = Fn482(m, 25294515, z)
	a = m.M
	b = m.StepsLeft
	ax = 1
	bp = m.G1
	if bp == ax {
		p = F
		q = G
		r = f
		s = x
		t = ax
		goto a
	}
	j = bo
	goto v
w:
	br = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(br)
	dv = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dv
	k = d + 16 | 9
	l = base.B2i32(f <= 0)
	goto x
y:
	if l != 0 {
		ab = k
		K = f
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	goto z
A:
	T = 0
	bu = m.G1
	if bu == 2 {
		goto Q
	}
	h = k
	H = 18
	U = 25313284
	I = d
	ay = T
	az = T
R:
	bF = m.G1
	if bF == 2 {
		goto S
	}
	aA = T
T:
	bM = m.G1
	if bM == 0 {
		goto U
	}
	J = ay
	c = az
V:
	bO = m.G1
	if bO == 0 {
		goto W
	}
	W = H
	X = J
X:
	bQ = m.G1
	aF = 0
	if base.B2i32(bQ == aF)|base.B2i32(aA == aF) != 0 {
		goto Y
	}
	Y = X
Z:
	bT = m.G1
	if bT == 0 {
		goto aa
	}
ab:
	Z = Y
c:
	bW = m.G1
	if bW == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b6 = m.G1
	if b6 == 1 {
		p = k
		q = j
		r = f
		s = l
		t = 2
		goto a
	}
	aa = aG
	goto B
Q:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 24
	by = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	bA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bE = *(*int32)(unsafe.Add(a, uint32(n)+20))
	h = bz
	H = bA
	U = bB
	I = bC
	ay = bE
	az = bD
	goto R
ad:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(o))) = h
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = X
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 24
	aG = 0
	goto d
S:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aA = bL
	goto T
U:
	bN = m.G0
	aB = bN - 32
	m.G0 = aB
	J = base.B2i32(h == 0)
	c = aB
	goto V
W:
	if J == 0 {
		goto ae
	}
	aD = J
af:
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	bP = 520
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(bP)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 4382
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aE
	if h != 0 {
		goto ag
	}
	V = aE
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = V
	W = c + 4
	X = aD
	goto X
ae:
	aC = -1
	if H <= 0 {
		Z = aC
		goto c
	}
	aD = aC
	goto af
ag:
	V = H - 1
	goto ah
Y:
	m.StepsLeft = b - 1
	bR = Fn9299(m, W, U, I)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		goto ad
	}
	Y = bR
	goto Z
aa:
	if h == 0 {
		Z = Y
		goto c
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = 0
	*(*uint8)(unsafe.Add(a, uint32(bU))) = uint8(bV)
	goto ab
ac:
	m.G0 = c + 32
	aG = Z
	goto d
C:
	aH = k
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(ab))) = 8010277
	L = d + 16
	goto G
H:
	m.StepsLeft = b - 1
	ca = Fn482(m, L, z)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		p = L
		q = j
		r = K
		s = l
		t = 3
		goto a
	}
	N = ca
	goto I
J:
	ac = 0
	cd = m.G1
	if cd == 2 {
		goto ai
	}
	ae = j
	e = N
	aI = ac
aj:
	cl = m.G1
	if cl == 2 {
		goto ak
	}
	af = ac
al:
	cs = m.G1
	if cs == 0 {
		goto am
	}
	aJ = ac
	O = aI
an:
	cu = m.G1
	if cu == 0 {
		goto ao
	}
ap:
	cw = m.G1
	aK = 0
	if base.B2i32(cw == aK)|base.B2i32(af == aK) != 0 {
		goto aq
	}
	ah = e
ar:
	cz = m.G1
	if cz == 0 {
		goto as
	}
at:
	P = ah
au:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(af == 1) != 0 {
		goto av
	}
	aM = P
aw:
	cD = m.G1
	if cD == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cN = m.G1
	if cN == 1 {
		p = N
		q = j
		r = K
		s = l
		t = 4
		goto a
	}
	aj = aP
	goto K
ai:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 12
	ch = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(ad)))
	cj = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	ae = ci
	e = cj
	aI = ck
	goto aj
f:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = aO
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ae
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = O
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 12
	aP = 0
	goto e
ak:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 4
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	af = cr
	goto al
am:
	ct = m.G0
	ag = ct - 16
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = e
	aJ = base.B2i32(e == 0)
	O = ag
	goto an
ao:
	if aJ != 0 {
		goto g
	}
	if e&3 != 0 {
		goto g
	}
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	if cv&31 == 5 {
		P = e
		goto au
	}
g:
	goto ap
aq:
	m.StepsLeft = b - 1
	cx = Fn7561(m, e, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aN = e
		aO = 0
		goto f
	}
	ah = cx
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ah
	goto at
av:
	m.StepsLeft = b - 1
	cB = Fn9545(m, ae, P)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cC = m.G1
	if cC == aL {
		aN = P
		aO = aL
		goto f
	}
	aM = cB
	goto aw
ax:
	m.G0 = O + 16
	aP = aM
	goto e
L:
	m.G0 = d + 48
	m.StepsLeft = b
	return aj
N:
	aT = 0
	cQ = m.G1
	if cQ == 2 {
		goto ay
	}
	Q = ak
	am = aT
	an = 1
az:
	cY = m.G1
	if cY == 2 {
		goto aA
	}
	ao = aT
aB:
	c5 = m.G1
	aU = 0
	if base.B2i32(c5 == aU)|base.B2i32(ao == aU) != 0 {
		goto aC
	}
	ap = Q
aD:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(ao == 1) != 0 {
		goto aE
	}
aF:
	da = m.G1
	if da == 0 {
		goto aG
	}
aH:
	dk = m.G1
	if dk == 1 {
		p = ak
		q = aQ
		r = aR
		s = aS
		t = 5
		goto a
	}
	goto O
ay:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 12
	cU = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(al)))
	cW = *(*int32)(unsafe.Add(a, uint32(al)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(al)+8))
	Q = cV
	am = cW
	an = cX
	goto az
h:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = aX
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aW
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = an
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 12
	goto aH
aA:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	ao = c4
	goto aB
aC:
	m.StepsLeft = b - 1
	c6 = Fn10738(m, Q, am, an)
	a = m.M
	b = m.StepsLeft
	c7 = m.G1
	if c7 == 1 {
		aW = Q
		aX = 0
		goto h
	}
	ap = c6
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn5150(m, ap)
	a = m.M
	b = m.StepsLeft
	aV = 1
	c9 = m.G1
	if c9 == aV {
		aW = ap
		aX = aV
		goto h
	}
	goto aF
aG:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn508(m *base.Module, l0 int32, l1 int32, l2 float64, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, ab, ac, ad, ae, af, f, ag, ah, ai, aj, ak, al, b, e, v int32
	var H, I, h, am, an, ao, ap, aq, ar, as, l, at, au, J, w, d int32
	var av, aw, K, L, N, x, O, ax, ay, n, i, az, P, Q, aA, aB int32
	var o, aC, aD, R, S, aE, aF, T, p, j, aG, U, q, r, aH, y int32
	var aI, aJ, s, aK, V, W, z, aL, X, aM, aN, A, aO, t, u, Y int32
	var aP, Z, aa, aQ, B, C, D, E, F, aR, aS, aT, aU, aV, aW, g int32
	var aX, aY, aZ int32
	var a0, G float64
	k = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	b = l0
	e = l1
	G = l2
	v = l3
	H = k
	I = k
	h = k
f:
	am = m.G1
	if am == 2 {
		goto g
	}
	l = k
h:
	at = m.G1
	if at == 0 {
		goto i
	}
	w = H
	d = I
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	n = w
	i = h
l:
	az = m.G1
	P = 0
	if base.B2i32(az == P)|base.B2i32(l == P) != 0 {
		goto m
	}
	o = n
n:
	aC = m.G1
	if aC == 0 {
		goto o
	}
	R = o
	S = i
p:
	aE = m.G1
	if aE == 0 {
		goto q
	}
	T = R
r:
	p = T
	j = S
a:
	aG = m.G1
	if aG == 0 {
		goto s
	}
	q = b
	r = p
t:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(l == 1) != 0 {
		goto u
	}
	s = q
v:
	aK = m.G1
	if aK == 0 {
		goto w
	}
	z = e
x:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	A = s
z:
	aO = m.G1
	if aO == 0 {
		aa = A
		goto A
	}
	t = A
	u = z
b:
	Y = 1
	aP = m.G1
	if aP != 0 {
		goto B
	}
	Z = u<<(uint(Y)%32) | Y
C:
	aa = Z
A:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
E:
	m.StepsLeft = c
	return
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 32
	af = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	a0 = *(*float64)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+28))
	al = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b = ag
	e = al
	G = a0
	v = ah
	H = ai
	I = aj
	h = ak
	goto f
c:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = F
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = E
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 32
	m.StepsLeft = c
	return
g:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 4
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	l = as
	goto h
i:
	au = m.G0
	J = au - 48
	m.G0 = J
	w = base.B2i32(b == 0)
	d = J
	goto j
k:
	if w != 0 {
		goto d
	}
	if b&3 != 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	N = aw & 31
F:
	x = N - 10
	switch x {
	case 0:
		p = x
		j = h
		goto a
	default:
	case 5:
		goto G
	case 11:
		R = x
		S = h
		goto p
	}
H:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 1
	ay = *(*int32)(unsafe.Add(a, _consts[13]))
	n = ay
	i = d + 32
	goto l
G:
	O = *(*int32)(unsafe.Add(a, uint32(b+12)))
	ax = base.B2i32(O == 1)
	if O == 1 {
		t = b
		u = e
		goto b
	}
	p = ax
	j = h
	goto a
d:
	K = base.I32_rotl(b, int32(31))
	if int32(1)<<(uint(K)%32)&43 != 0 {
		goto I
	}
	L = 0
J:
	if L != 0 {
		goto H
	}
	N = b&1 | 20
	goto F
I:
	L = base.B2i32(uint32(K) <= 5)
	goto J
m:
	Q = 1
	m.StepsLeft = c - 1
	aA = Fn10772(m, b, n, Q, i)
	a = m.M
	c = m.StepsLeft
	aB = m.G1
	if aB == Q {
		B = b
		C = e
		D = n
		E = i
		F = 0
		goto c
	}
	o = aA
	goto n
o:
	aD = base.B2i32(o == 0)
	if o == 0 {
		p = aD
		j = i
		goto a
	}
	t = b
	u = e
	goto b
q:
	aF = base.B2i32(uint32(b) < 2)
	if uint32(b) < 2 {
		t = b
		u = e
		goto b
	}
	T = aF
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	if base.F64_lt(G, float64(0)) != 0 {
		goto K
	}
	U = 1168777
L:
	q = U
	r = d + 16
	goto t
K:
	U = 1168801
	goto L
u:
	y = 1
	m.StepsLeft = c - 1
	aI = Fn10772(m, q, 42, y, r)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == y {
		B = q
		C = e
		D = r
		E = j
		F = y
		goto c
	}
	s = aI
	goto v
w:
	V = 1
	W = e<<(uint(V)%32) | V
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	z = W
	goto x
y:
	X = 1
	m.StepsLeft = c - 1
	aM = Fn10772(m, s, 43, X, d)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == X {
		B = s
		C = z
		D = r
		E = j
		F = 2
		goto c
	}
	A = aM
	goto z
B:
	Z = t
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	m.G0 = d + 48
	goto E
}
func Fn595(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, V, W, X, Y, Z, i, aa, ab, ac, ad, ae, b, e, d, z int32
	var A, af, ag, ah, ai, aj, ak, al, t, am, B, n, f, an, C, u int32
	var D, ao, ap, aq, E, F, G, H, I, j, J, K, ar, as, o, v int32
	var g, k, at, au, L, av, p, q, aw, N, ax, ay, O, w, az, aA int32
	var P, aB, Q, aC, h, r, x, aD, y, R, aE, aF, S, T, U, aG int32
	var aH, aI, aJ, aK, aL, l, aM, aN, aO int32
	s = 0
	V = m.G1
	if V == 2 {
		goto e
	}
	b = l0
	e = l1
	d = l2
	z = s
	A = s
f:
	af = m.G1
	if af == 2 {
		goto g
	}
	t = s
h:
	am = m.G1
	if am == 0 {
		goto i
	}
	n = z
	f = A
j:
	an = m.G1
	if an == 0 {
		goto k
	}
	o = e
	v = d
	g = n
	k = f
l:
	at = m.G1
	if at == 0 {
		goto m
	}
	p = o
	q = v
n:
	aw = m.G1
	N = 0
	if base.B2i32(aw == N)|base.B2i32(t == N) != 0 {
		goto o
	}
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	O = p
	w = q
r:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(t == 1) != 0 {
		goto s
	}
	Q = b
t:
	aC = m.G1
	if aC == 0 {
		goto u
	}
	h = Q
	r = w
	x = k
b:
	aD = m.G1
	if aD == 0 {
		goto v
	}
a:
	m.StepsLeft = c
	return
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 20
	Z = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = *(*int32)(unsafe.Add(a, uint32(i)))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = aa
	e = ae
	d = ab
	z = ac
	A = ad
	goto f
c:
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = U
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK + 4
	aL = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = k
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 20
	m.StepsLeft = c
	return
g:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 4
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	t = al
	goto h
i:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	n = B
	f = base.I32_extend16_s(B)
	goto j
k:
	switch n {
	case 0:
		goto w
	case 1:
		h = b
		r = d
		x = f
		goto b
	case 2:
		goto x
	case 3:
		goto d
	default:
	}
	switch n - 65533 {
	case 0:
		goto d
	default:
	case 2:
		h = b
		r = d
		x = f
		goto b
	}
x:
	aq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aq
	E = 0
	if E < f {
		goto y
	}
	F = E - d
z:
	if 0 < F {
		goto A
	}
	G = -2
B:
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(G)
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(H) < uint32(I) {
		goto C
	}
	j = I
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	J = e + 16
	K = j << 2
	if K != 0 {
		goto E
	}
F:
	if d == -10 {
		goto a
	}
	ar = base.B2i32(d == 10)
	if d == 10 {
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	o = base.B2i32(uint32(as) <= uint32(j))
	v = ar
	g = j
	k = J
	goto l
d:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	if u < f {
		goto G
	}
	D = u - d
H:
	if 0 < D {
		goto I
	}
	ap = 65533
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(ap)
	m.StepsLeft = c
	return
w:
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	m.StepsLeft = c
	return
G:
	D = d
	goto H
I:
	ao = 3
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(ao)
	m.StepsLeft = c
	return
y:
	F = d
	goto z
A:
	G = 2
	goto B
C:
	j = H
	goto D
E:
	base.MemoryCopy(m, b+16, J, K)
	goto F
m:
	if o != 0 {
		O = o
		w = v
		goto r
	}
	if g != 0 {
		goto J
	}
	L = 0
K:
	av = *(*int32)(unsafe.Add(a, uint32(k+g<<2)))
	p = av
	q = L
	goto n
J:
	au = *(*int32)(unsafe.Add(a, uint32(k+g<<2-4)))
	L = au
	goto K
o:
	m.StepsLeft = c - 1
	Fn691(m, b, g, q, p)
	a = m.M
	c = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		S = p
		T = q
		U = 0
		goto c
	}
	goto p
q:
	m.StepsLeft = c
	return
s:
	m.StepsLeft = c - 1
	aA = Fn692(m, b, 0)
	a = m.M
	c = m.StepsLeft
	P = 1
	aB = m.G1
	if aB == P {
		S = O
		T = w
		U = P
		goto c
	}
	Q = aA
	goto t
u:
	m.StepsLeft = c
	return
v:
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 1
	y = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = y
	if y < x {
		goto L
	}
	R = y - r
M:
	if 0 < R {
		goto N
	}
	aF = 65535
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(aF)
	goto a
L:
	R = r
	goto M
N:
	aE = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(aE)
	m.StepsLeft = c
	return
}
func Fn602(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var L, bT, bU, bV, bW, bX, v, bY, bZ, b0, b1, b2, aW, as, N, O int32
	var P, b3, b4, b5, b6, b7, b8, b9, i, ca, cb, Q, c, R, cc, aX int32
	var at, cd, ce, cf, cg, ch, aY, ci, cj, S, aZ, ck, cl, cm, cn, co int32
	var cp, cq, a0, cr, a1, j, a2, cs, ct, cu, a3, cv, cw, au, cx, a4 int32
	var cy, cz, cA, cB, cC, cD, cE, a5, cF, cG, cH, a6, cI, a7, cJ, cK int32
	var T, cL, av, cM, cN, cO, cP, cQ, aw, cR, cS, cT, U, a8, ax, cU int32
	var cV, cW, cX, cY, cZ, c0, V, c1, c2, a9, w, c3, ba, c4, c5, x int32
	var c6, W, c7, X, c8, c9, da, Y, db, bb, dc, dd, Z, de, df, dg int32
	var ay, dh, di, dj, az, aA, aB, dk, dl, dm, dn, do, dp, aC, dq, dr int32
	var ds, bc, dt, du, aa, bd, dv, dw, f, be, g, dx, bf, y, bg, bh int32
	var z, dy, bi, A, bj, bk, B, dz, aD, C, bl, bm, D, dA, bn, bo int32
	var d, e, h, dB, ab, aE, dC, bp, bq, br, bs, aF, aG, ac, l, n int32
	var ad, bt, dD, bu, bv, aH, E, ae, o, p, dE, af, dF, bw, dG, dH int32
	var dI, dJ, dK, aI, dL, dM, dN, ag, aJ, ah, dO, dP, dQ, dR, dS, dT int32
	var dU, aK, dV, bx, dW, dX, ai, dY, by, dZ, d0, bz, bA, d1, d2, d3 int32
	var d4, d5, d6, aL, d7, d8, d9, bB, ea, aM, eb, bC, bD, ec, F, aj int32
	var ed, ak, ee, ef, eg, eh, ei, aN, ej, ek, el, G, bE, bF, em, en int32
	var eo, ep, eq, er, es, H, et, eu, bG, bH, k, bI, I, ev, ew, ex int32
	var bJ, ey, ez, aO, eA, al, eB, J, eC, eD, bK, eE, am, eF, bL, eG int32
	var an, eH, eI, eJ, aP, eK, aQ, eL, eM, eN, ao, ap, aq, eO, eP, eQ int32
	var eR, eS, eT, aR, eU, eV, eW, bM, eX, ar, eY, bN, eZ, e0, bO, bP int32
	var aS, aT, aU, e1, bQ, aV, e2, e3, e4, bR, bS, e5, q, r, s, t int32
	var u, e6, e7, e8, e9, fa, fb, K, fc, fd, fe int32
	var ff int64
	L = 0
	bT = m.G1
	if bT == 2 {
		goto q
	}
	aW = l0
	as = l1
	N = L
	O = L
	P = L
r:
	b3 = m.G1
	if b3 == 2 {
		goto s
	}
	i = L
t:
	ca = m.G1
	if ca == 0 {
		goto u
	}
	c = aW
	R = as
v:
	cc = m.G1
	aX = 0
	if base.B2i32(cc == aX)|base.B2i32(i == aX) != 0 {
		goto w
	}
	a7 = R
x:
	cJ = m.G1
	if cJ == 0 {
		goto y
	}
	T = a7
z:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
B:
	du = m.G1
	if du == 0 {
		goto C
	}
	E = T
	ae = N
	o = O
	p = P
D:
	dE = m.G1
	if dE == 0 {
		goto E
	}
	af = ae
F:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(i == 2) != 0 {
		goto G
	}
	aM = E
H:
	eb = m.G1
	if eb == 0 {
		goto I
	}
J:
	bC = aM
	bD = af
K:
	ec = m.G1
	if ec == 0 {
		goto L
	}
	F = bC
	aj = bD
M:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(i == 3) != 0 {
		goto N
	}
	ar = aj
O:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(i == 4) != 0 {
		goto P
	}
Q:
	e0 = m.G1
	if e0 == 0 {
		goto R
	}
	aS = F
	aT = ar
	aU = o
S:
	e1 = m.G1
	if e1 == 0 {
		goto T
	}
	aV = aS
U:
	e2 = m.G1
	if base.B2i32(e2 == 0)|base.B2i32(i == 5) != 0 {
		goto V
	}
	bR = aV
W:
	bS = bR
X:
	e5 = m.G1
	if e5 == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 20
	bX = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bX)))
	bY = *(*int32)(unsafe.Add(a, uint32(v)))
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aW = bY
	as = b2
	N = bZ
	O = b0
	P = b1
	goto r
b:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = u
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(K))) = c
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = t
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 20
	m.StepsLeft = b
	return 0
s:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	i = b9
	goto t
u:
	cb = m.G0
	Q = cb - 32
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = as
	c = Q
	R = Q + 28
	goto v
w:
	at = 0
	cd = m.G1
	if cd == 2 {
		goto Z
	}
	S = R
	aZ = at
aa:
	ck = m.G1
	if ck == 2 {
		goto ab
	}
	a0 = at
ac:
	cr = m.G1
	if cr == 0 {
		goto ad
	}
	j = aZ
	a2 = at
ae:
	cs = m.G1
	if cs == 0 {
		goto af
	}
ag:
	cu = m.G1
	a3 = 0
	if base.B2i32(cu == a3)|base.B2i32(a0 == a3) != 0 {
		goto ah
	}
	au = j
ai:
	cx = m.G1
	if cx == 0 {
		goto aj
	}
ak:
	a4 = au
al:
	cy = m.G1
	if cy == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cI = m.G1
	if cI == 1 {
		q = R
		r = N
		s = O
		t = P
		u = 0
		goto b
	}
	a7 = a6
	goto x
Z:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 8
	ch = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(aY)))
	cj = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	S = ci
	aZ = cj
	goto aa
an:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = S
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = j
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 8
	a6 = 0
	goto f
ab:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	a0 = cq
	goto ac
ad:
	a1 = *(*int32)(unsafe.Add(a, uint32(S)))
	j = a1
	a2 = base.B2i32(a1 == 0)
	goto ae
af:
	if a2 != 0 {
		goto g
	}
	if j&3 != 0 {
		goto g
	}
	ct = *(*int32)(unsafe.Add(a, uint32(j)))
	if ct&31 == 5 {
		a4 = j
		goto al
	}
g:
	goto ag
ah:
	m.StepsLeft = b - 1
	cv = Fn7561(m, j, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto an
	}
	au = cv
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(S))) = au
	goto ak
am:
	a6 = a4
	goto f
y:
	cK = *(*int32)(unsafe.Add(a, uint32(c)+28))
	T = cK
	goto z
A:
	av = 0
	cM = m.G1
	if cM == 2 {
		goto ao
	}
	U = T
	a8 = av
	ax = av
ap:
	cU = m.G1
	if cU == 2 {
		goto aq
	}
	V = av
ar:
	c1 = m.G1
	if c1 == 0 {
		goto as
	}
	w = a8
at:
	c3 = m.G1
	ba = 0
	if base.B2i32(c3 == ba)|base.B2i32(V == ba) != 0 {
		goto au
	}
	x = U
av:
	c6 = m.G1
	if c6 != 0 {
		goto aw
	}
	W = base.B2i32(x == -1)
ax:
	c7 = m.G1
	if c7 == 0 {
		goto ay
	}
	Y = x
az:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(V == 1) != 0 {
		goto aA
	}
aB:
	dd = m.G1
	if dd == 0 {
		goto aC
	}
	Z = Y
h:
	de = m.G1
	if de == 0 {
		goto aD
	}
	ay = Z
aE:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(V == 2) != 0 {
		goto aF
	}
aG:
	dj = m.G1
	if dj == 0 {
		goto aH
	}
i:
	bc = 1
	dt = m.G1
	if dt == bc {
		q = T
		r = N
		s = O
		t = P
		u = bc
		goto b
	}
	goto B
ao:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 12
	cQ = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cR = *(*int32)(unsafe.Add(a, uint32(aw)))
	cS = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	U = cR
	a8 = cT
	ax = cS
	goto ap
e:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = aB
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = az
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = aA
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 12
	goto i
aq:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	V = c0
	goto ar
as:
	c2 = m.G0
	a9 = c2 - 16
	m.G0 = a9
	w = a9
	goto at
au:
	m.StepsLeft = b - 1
	c4 = Fn4504(m, U)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		az = U
		aA = ax
		aB = 0
		goto e
	}
	x = c4
	goto av
aw:
	W = ax
	goto ax
ay:
	if W != 0 {
		da = *(*int32)(unsafe.Add(a, _consts[14]))
		Y = da
		goto az
	}
	if 3 <= uint32(x) {
		goto aI
	}
aJ:
	m.G0 = w + 16
	goto i
aI:
	m.StepsLeft = b - 1
	X = Fn4511(m, x)
	a = m.M
	b = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, uint32(X+12)))
	if c8 != 1 {
		Z = X
		goto h
	}
	m.StepsLeft = b - 1
	c9 = Fn4501(m, X)
	a = m.M
	b = m.StepsLeft
	if c9 != 0 {
		Z = X
		goto h
	}
	goto aJ
aA:
	m.StepsLeft = b - 1
	Fn4979(m, Y, 25186874, 0)
	a = m.M
	b = m.StepsLeft
	bb = 1
	dc = m.G1
	if dc == bb {
		az = Y
		aA = W
		aB = bb
		goto e
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	df = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	*(*int32)(unsafe.Add(a, uint32(w))) = df
	dg = *(*int32)(unsafe.Add(a, _consts[15]))
	ay = dg
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn4979(m, ay, 25205792, w)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		az = ay
		aA = W
		aB = 2
		goto e
	}
	goto aG
aH:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bd = aa + 16
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+1)))
	if dv&32 != 0 {
		goto aK
	}
	f = bd
aL:
	be = 0
	g = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	if f&3 == be {
		goto j
	}
	if g == 0 {
		goto j
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dx == 0 {
		goto aM
	}
	bf = 1
	y = g - bf
	bg = 0
	bh = base.B2i32(y != bg)
	z = f + bf
	if z&3 == bg {
		d = z
		e = y
		h = bh
		goto a
	}
	if y == 0 {
		d = z
		e = y
		h = bh
		goto a
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if dy == 0 {
		l = z
		n = y
		goto c
	}
	bi = 2
	A = g - bi
	bj = 0
	bk = base.B2i32(A != bj)
	B = f + bi
	if B&3 == bj {
		d = B
		e = A
		h = bk
		goto a
	}
	if A == 0 {
		d = B
		e = A
		h = bk
		goto a
	}
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if dz == 0 {
		l = B
		n = A
		goto c
	}
	aD = 3
	C = g - aD
	bl = 0
	bm = base.B2i32(C != bl)
	D = f + aD
	if D&aD == bl {
		d = D
		e = C
		h = bm
		goto a
	}
	if C == 0 {
		d = D
		e = C
		h = bm
		goto a
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if dA == 0 {
		l = D
		n = C
		goto c
	}
	bn = 4
	bo = g - bn
	d = f + bn
	e = bo
	h = base.B2i32(bo != 0)
a:
	if h == 0 {
		goto k
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if dB == 0 {
		aG = d
		ac = e
		goto l
	}
	if uint32(e) < 4 {
		aG = d
		ac = e
		goto l
	}
	ab = d
	aE = e
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dC = *(*int32)(unsafe.Add(a, uint32(ab)))
	bp = dC ^ 0
	bq = -2139062144
	if (16843008-bp|bp)&bq != bq {
		l = ab
		n = aE
		goto c
	}
	br = 4
	bs = ab + br
	aF = aE - br
	if 3 < uint32(aF) {
		ab = bs
		aE = aF
		goto aN
	}
	aG = bs
	ac = aF
l:
	if ac == 0 {
		goto k
	}
	l = aG
	n = ac
c:
	ad = l
	bt = n
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if 0 == dD {
		goto aP
	}
	bu = 1
	bv = bt - bu
	if bv != 0 {
		ad = ad + bu
		bt = bv
		goto aO
	}
k:
	aH = 0
aQ:
	E = aa
	ae = f
	o = aH
	p = base.B2i32(aH == 0)
	goto D
aK:
	dw = *(*int32)(unsafe.Add(a, uint32(bd)))
	f = dw
	goto aL
j:
	d = f
	e = g
	h = base.B2i32(g != be)
	goto a
aM:
	l = f
	n = g
	goto c
aP:
	aH = ad
	goto aQ
E:
	if p != 0 {
		bC = E
		bD = ae
		goto K
	}
	af = o - ae
	goto F
G:
	bw = 0
	dG = m.G1
	if dG == 2 {
		goto aR
	}
	ag = E
	aJ = bw
	ah = af
aS:
	dO = m.G1
	if dO == 2 {
		goto aT
	}
	aK = bw
aU:
	dV = m.G1
	bx = 0
	if base.B2i32(dV == bx)|base.B2i32(aK == bx) != 0 {
		goto aV
	}
	ai = ah
aW:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(aK == 1) != 0 {
		goto aX
	}
aY:
	d0 = m.G1
	if d0 == 0 {
		goto aZ
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ea = m.G1
	if ea == 1 {
		q = E
		r = af
		s = o
		t = p
		u = 2
		goto b
	}
	aM = bB
	goto H
aR:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 12
	dK = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(dK)))
	dL = *(*int32)(unsafe.Add(a, uint32(aI)))
	dM = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	ag = dL
	aJ = dM
	ah = dN
	goto aS
n:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = bA
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = ag
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = bz
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 12
	bB = 0
	goto m
aT:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	aK = dU
	goto aU
aV:
	m.StepsLeft = b - 1
	dW = Fn9529(m, ag, aJ, ah)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bz = ah
		bA = 0
		goto n
	}
	ai = dW
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn9509(m, ai, ag)
	a = m.M
	b = m.StepsLeft
	by = 1
	dZ = m.G1
	if dZ == by {
		bz = ai
		bA = by
		goto n
	}
	goto aY
aZ:
	bB = ai
	goto m
I:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aM
	goto J
L:
	F = c + 20
	aj = c + 28
	goto M
N:
	ak = 0
	ee = m.G1
	if ee == 2 {
		goto a0
	}
	G = aj
	bE = ak
	bF = ak
a1:
	em = m.G1
	if em == 2 {
		goto a2
	}
	H = ak
a3:
	et = m.G1
	if et == 0 {
		goto a4
	}
	k = bE
	bI = ak
	I = bF
a5:
	ev = m.G1
	if ev == 0 {
		goto a6
	}
a7:
	ex = m.G1
	bJ = 0
	if base.B2i32(ex == bJ)|base.B2i32(H == bJ) != 0 {
		goto a8
	}
	aO = k
a9:
	eA = m.G1
	if eA == 0 {
		goto ba
	}
bb:
	al = aO
bc:
	eB = m.G1
	if eB != 0 {
		goto bd
	}
	J = I + 12
be:
	eC = m.G1
	if base.B2i32(eC == 0)|base.B2i32(H == 1) != 0 {
		goto bf
	}
	am = al
bg:
	eF = m.G1
	if eF == 0 {
		goto bh
	}
	an = am
bi:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(H == 2) != 0 {
		goto bj
	}
bk:
	eJ = m.G1
	if eJ == 0 {
		goto bl
	}
	aP = an
bm:
	eK = m.G1
	if eK == 0 {
		goto bn
	}
	aQ = aP
bo:
	eL = m.G1
	if base.B2i32(eL == 0)|base.B2i32(H == 3) != 0 {
		goto bp
	}
bq:
	eN = m.G1
	if eN == 0 {
		goto br
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	eX = m.G1
	if eX == 1 {
		q = F
		r = aj
		s = o
		t = p
		u = 3
		goto b
	}
	ar = bM
	goto O
a0:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 12
	ei = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(aN)))
	ek = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	el = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	G = ej
	bE = ek
	bF = el
	goto a1
d:
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = aq
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS + 4
	eT = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = ao
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = I
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW + 12
	bM = 0
	goto o
a2:
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep - 4
	eq = m.G2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	H = es
	goto a3
a4:
	eu = m.G0
	bG = eu - 16
	m.G0 = bG
	bH = *(*int32)(unsafe.Add(a, uint32(G)))
	k = bH
	bI = base.B2i32(bH == 0)
	I = bG
	goto a5
a6:
	if bI != 0 {
		goto p
	}
	if k&3 != 0 {
		goto p
	}
	ew = *(*int32)(unsafe.Add(a, uint32(k)))
	if ew&31 == 5 {
		al = k
		goto bc
	}
p:
	goto a7
a8:
	m.StepsLeft = b - 1
	ey = Fn7561(m, k, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	ez = m.G1
	if ez == 1 {
		ao = G
		ap = k
		aq = 0
		goto d
	}
	aO = ey
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(G))) = aO
	goto bb
bd:
	J = G
	goto be
bf:
	m.StepsLeft = b - 1
	eD = Fn9516(m, al, J)
	a = m.M
	b = m.StepsLeft
	bK = 1
	eE = m.G1
	if eE == bK {
		ao = J
		ap = al
		aq = bK
		goto d
	}
	am = eD
	goto bg
bh:
	if am != 0 {
		aP = am
		goto bm
	}
	bL = *(*int32)(unsafe.Add(a, _consts[7]))
	eG = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if eG != 0 {
		aQ = bL
		goto bo
	}
	an = bL
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn4979(m, an, 25257646, 0)
	a = m.M
	b = m.StepsLeft
	eI = m.G1
	if eI == 1 {
		ao = J
		ap = an
		aq = 2
		goto d
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	m.G0 = I + 16
	bM = aP
	goto o
bp:
	m.StepsLeft = b - 1
	Fn4979(m, aQ, 25220787, 0)
	a = m.M
	b = m.StepsLeft
	eM = m.G1
	if eM == 1 {
		ao = J
		ap = aQ
		aq = 3
		goto d
	}
	goto bq
br:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bN = 1
	m.StepsLeft = b - 1
	Fn665(m, F, ar, 0, bN)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == bN {
		q = F
		r = ar
		s = o
		t = p
		u = 4
		goto b
	}
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	bO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bP = 2
	aS = bP
	aT = bO
	aU = base.B2i32(bO == bP)
	goto S
T:
	if aU != 0 {
		bS = aS
		goto X
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bQ
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aT
	ff = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = ff
	aV = bQ
	goto U
V:
	m.StepsLeft = b - 1
	e3 = Fn666(m, c)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		q = aV
		r = aT
		s = aU
		t = p
		u = 5
		goto b
	}
	bR = e3
	goto W
Y:
	m.G0 = c + 32
	m.StepsLeft = b
	return bS
}
func Fn613(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aA, aB, aC, aD, aE, g, aF, aG, aH, aI, aJ, n, T, U, x int32
	var V, aK, aL, aM, aN, aO, aP, aQ, y, aR, aS, z, o, p, c, aT int32
	var W, X, Y, aU, aV, A, aW, aX, Z, B, e, C, aY, aa, h, D int32
	var q, aZ, ab, r, ac, E, ad, ae, a0, af, F, G, s, H, ag, I int32
	var J, t, a1, i, u, K, ah, L, N, ai, aj, a2, O, a3, a4, a5 int32
	var a6, a7, P, a8, a9, ba, j, ak, al, bb, bc, bd, be, bf, bg, bh int32
	var am, bi, an, bj, v, w, bk, ao, Q, bl, bm, d, bn, R, ap, bo int32
	var aq, ar, bp, bq, br, bs, bt, bu, S, bv, bw, bx, as, at, by, au int32
	var k, bz, av, aw, ax, ay, az, bA, bB, bC, bD, bE, bF, l, bG, bH int32
	var bI int32
	f = 0
	aA = m.G1
	if aA == 2 {
		goto e
	}
	n = l0
	T = f
	U = f
	x = f
	V = f
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	y = f
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	o = T
	p = U
	c = V
j:
	aT = m.G1
	W = 0
	if base.B2i32(aT == W)|base.B2i32(y == W) != 0 {
		goto k
	}
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	B = n
	e = p
	C = x
n:
	aY = m.G1
	if aY == 0 {
		goto o
	}
	L = B
	N = o
	ai = e
	aj = C
p:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(y == 1) != 0 {
		goto q
	}
	au = N
r:
	k = au
a:
	bz = m.G1
	if bz == 0 {
		goto s
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 20
	aE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	n = aF
	T = aJ
	U = aI
	x = aG
	V = aH
	goto f
c:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = az
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ax
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 20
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
	y = aQ
	goto h
i:
	aS = m.G0
	z = aS - 16
	m.G0 = z
	o = 1
	p = z + 8
	c = z
	goto j
k:
	X = 0
	Y = 1
	m.StepsLeft = b - 1
	Fn575(m, p, n, X, Y)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == Y {
		av = n
		aw = o
		ax = p
		ay = x
		az = X
		goto c
	}
	goto l
m:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = A
	aW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(A)+12)))
	Z = aX + 3
	B = Z
	e = A
	C = base.B2i32(6 < uint32(Z&65535))
	goto n
o:
	if base.B2i32(C == 0)&(int32(base.Ui32(int32(93))>>(uint(B)%32))&1) != 0 {
		k = o
		goto a
	}
	aa = 1
	h = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 0 < h {
		goto t
	}
	if h == 0 {
		k = aa
		goto a
	}
	r = h
u:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ac == 0 {
		goto v
	}
	E = ac
	ad = 9
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = ad - 1
	a0 = base.I32_div_u_s(E, int32(10))
	if 9 < uint32(E) {
		E = a0
		ad = ae
		goto w
	}
	af = ae
x:
	F = *(*int32)(unsafe.Add(a, uint32(e+12+r<<2)))
	G = base.I32_rem_u_s(F, int32(10))
	s = 0
	if F == s {
		i = s
		u = G
		goto b
	}
	if G != 0 {
		i = s
		u = G
		goto b
	}
	H = F
	ag = s
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = ag - 1
	J = 10
	t = base.I32_div_u_s(H, J)
	a1 = base.I32_rem_u_s(t, J)
	if uint32(H) < uint32(J) {
		i = I
		u = t
		goto b
	}
	if a1 == 0 {
		H = t
		ag = I
		goto y
	}
	i = I
	u = t
b:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	K = i + (r*9 - af)
	if 0 <= K+1073741824 {
		goto z
	}
	L = K
	N = i
	ai = u
	aj = r
	goto p
t:
	D = e + h<<2 + 12
	q = h
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aZ != 0 {
		r = q
		goto u
	}
	ab = 1
	if ab < q {
		D = D - 4
		q = q - ab
		goto A
	}
	k = aa
	goto a
v:
	af = 9
	goto x
z:
	ah = 1
	k = K<<(uint(ah)%32) | ah
	goto a
q:
	O = 0
	a3 = m.G1
	if a3 == 2 {
		goto B
	}
	j = L
	ak = O
	al = O
C:
	bb = m.G1
	if bb == 2 {
		goto D
	}
	am = O
E:
	bi = m.G1
	if bi == 0 {
		goto F
	}
	v = ak
	w = al
G:
	bk = m.G1
	ao = 0
	if base.B2i32(bk == ao)|base.B2i32(am == ao) != 0 {
		goto H
	}
	d = v
I:
	bn = m.G1
	if bn == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = 1
	by = m.G1
	if by == at {
		av = L
		aw = N
		ax = ai
		ay = aj
		az = at
		goto c
	}
	au = as
	goto r
B:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 12
	a7 = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	a9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(P)+8))
	j = a8
	ak = a9
	al = ba
	goto C
K:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(S))) = j
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = w
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 12
	as = 0
	goto d
D:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	am = bh
	goto E
F:
	an = j >> 31
	bj = *(*int32)(unsafe.Add(a, _consts[16]))
	v = bj
	w = an ^ j - an
	goto G
H:
	Q = 1
	m.StepsLeft = b - 1
	bl = Fn4117(m, v, Q, Q)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == Q {
		goto K
	}
	d = bl
	goto I
J:
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if R&16384 != 0 {
		goto L
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = w
	aq = R
	ar = 1
M:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = ar
	if j < 0 {
		goto N
	}
O:
	as = d
	goto d
L:
	ap = R&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	aq = ap
	ar = w
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(d))) = aq & -8193
	goto O
s:
	m.G0 = c + 16
	m.StepsLeft = b
	return k
}
func Fn748(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, Z, aa, ab, ac, ad, g, ae, af, ag, ah, b, v, w, x, ai int32
	var aj, ak, al, am, an, ao, n, ap, y, z, A, aq, o, d, ar, h int32
	var as, at, B, au, e, p, av, C, aw, D, ax, ay, i, az, q, aA int32
	var aB, E, aC, F, G, H, aD, I, J, K, j, L, aE, aF, N, O int32
	var r, aG, aH, aI, P, k, Q, R, aJ, aK, S, aL, s, aM, aN, T int32
	var t, aO, U, V, aP, aQ, u, aR, aS, W, X, Y, aT, aU, aV, aW int32
	var aX, aY, l, aZ, a0, a1 int32
	f = 0
	Z = m.G1
	if Z == 2 {
		goto g
	}
	b = l0
	v = f
	w = f
	x = f
h:
	ai = m.G1
	if ai == 2 {
		goto i
	}
	n = f
j:
	ap = m.G1
	if ap == 0 {
		goto k
	}
	o = v
	d = w
l:
	ar = m.G1
	if ar == 0 {
		goto m
	}
	e = o
	p = x
n:
	av = m.G1
	if e != 0 {
		goto o
	}
	C = 1
p:
	if C == 0 {
		q = e
		goto b
	}
	aw = m.G1
	D = 0
	if base.B2i32(aw == D)|base.B2i32(n == D) != 0 {
		goto q
	}
	i = e
r:
	az = m.G1
	if az == 0 {
		goto s
	}
	q = i
b:
	aA = m.G1
	if aA == 0 {
		goto t
	}
	J = q
	K = p
u:
	j = J
	L = K
v:
	aE = m.G1
	if aE == 0 {
		goto w
	}
	N = j
x:
	O = N
	r = L
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aG = m.G1
	aH = m.G1
	if aH != 0 {
		goto z
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+32))
	P = *(*int32)(unsafe.Add(a, uint32(b)+36))
	k = P
	Q = base.B2i32(uint32(P+5) < uint32(aI))
A:
	if Q != 0 {
		goto B
	}
	R = 1
C:
	if R != 0 {
		goto D
	}
	t = k
E:
	aO = m.G1
	if aO == 0 {
		goto F
	}
a:
	aS = m.G1
	if aS == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 16
	ad = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b = ae
	v = ah
	w = af
	x = ag
	goto h
c:
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = Y
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX + 4
	aY = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(l))) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = X
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 16
	m.StepsLeft = c
	return 0
i:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	n = ao
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	z = 0
	if z < y {
		goto H
	}
	A = z
I:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+176))
	o = base.B2i32(aq == 0)
	d = A
	goto l
H:
	A = y
	goto I
m:
	if o != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if d < h {
		goto d
	}
	as = base.B2i32(h != d)
	if h != d {
		j = h
		L = as
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if at != 0 {
		goto a
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	au = *(*int32)(unsafe.Add(a, uint32(b)+36))
	e = base.B2i32(uint32(au+5) < uint32(B))
	p = B
	goto n
o:
	C = av
	goto p
q:
	m.StepsLeft = c - 1
	ax = Fn1684(m, b)
	a = m.M
	c = m.StepsLeft
	ay = m.G1
	if ay == 1 {
		W = e
		X = p
		Y = 0
		goto c
	}
	i = ax
	goto r
s:
	if i != 0 {
		q = i
		goto b
	}
	m.StepsLeft = c
	return 0
t:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+80))
	switch aB - 1 {
	case 0:
		F = 13
		goto e
	case 1:
		goto f
	case 2:
		goto J
	default:
	}
K:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = H
	aD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	I = aD + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = I
	J = H
	K = I
	goto u
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 1
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(F)
	goto K
f:
	F = 10
	goto e
J:
	E = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 1
	aC = 13
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(aC)
	goto f
w:
	aF = base.B2i32(d <= j)
	if d <= j {
		goto a
	}
	N = aF
	goto x
z:
	k = O
	Q = r
	goto A
B:
	R = aG
	goto C
D:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(n == 1) != 0 {
		goto L
	}
	s = k
M:
	aM = m.G1
	if aM != 0 {
		goto N
	}
	if s == 0 {
		goto O
	}
	aN = *(*int32)(unsafe.Add(a, uint32(b)+36))
	T = aN
P:
	t = T
	goto E
L:
	m.StepsLeft = c - 1
	aK = Fn1684(m, b)
	a = m.M
	c = m.StepsLeft
	S = 1
	aL = m.G1
	if aL == S {
		W = k
		X = r
		Y = S
		goto c
	}
	s = aK
	goto M
N:
	T = s
	goto P
O:
	m.StepsLeft = c
	return 0
F:
	U = 1
	V = t + U
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	aP = 32
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(aP)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	u = aQ + U
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = u
	aR = base.B2i32(u < d)
	if u < d {
		O = aR
		r = V
		goto y
	}
	goto a
G:
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = 4294967297
	m.StepsLeft = c
	return 1
}
func Fn1049(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aO, aP, aQ, aR, aS, d, aT, aU, aV, aW, aX, aY, aZ, a0, n int32
	var I, c, v, aa, ab, ac, J, a1, a2, a3, a4, a5, a6, a7, i, a8 int32
	var a9, ad, ba, w, j, e, bb, bc, ae, af, bd, be, bf, bg, bh, ag int32
	var bi, bj, x, ah, bk, bl, bm, bn, bo, bp, bq, ai, br, bs, y, bt int32
	var aj, K, bu, bv, k, bw, ak, bx, al, by, bz, bA, bB, bC, bD, am int32
	var bE, bF, bG, an, bH, ao, ap, o, bI, bJ, L, bK, bL, z, bM, N int32
	var bN, A, bO, O, bP, bQ, bR, bS, bT, P, bU, bV, bW, B, aq, ar int32
	var bX, bY, bZ, b0, b1, b2, b3, as, b4, at, C, h, b5, au, Q, R int32
	var S, b6, av, b7, b8, D, b9, ca, aw, ax, ay, cb, az, cc, aA, cd int32
	var ce, cf, cg, ch, ci, T, cj, ck, cl, aB, cm, f, cn, co, aC, aD int32
	var p, E, aE, aF, cp, aG, cq, cr, cs, ct, cu, aH, cv, cw, F, aI int32
	var cx, U, cy, cz, cA, cB, cC, cD, cE, cF, aJ, cG, cH, V, cI, aK int32
	var cJ, cK, W, cL, cM, cN, cO, cP, cQ, aL, cR, cS, cT, aM, cU, X int32
	var cV, G, Y, cW, cX, cY, Z, cZ, aN, H, c0, c1, q, r, s, t int32
	var u, c2, c3, c4, c5, c6, c7, g, c8, c9, da int32
	l = 0
	aO = m.G1
	if aO == 2 {
		goto h
	}
	n = l0
	I = l1
	c = l2
	v = l3
	aa = l
	ab = l
	ac = l
	J = l
i:
	a1 = m.G1
	if a1 == 2 {
		goto j
	}
	i = l
k:
	a8 = m.G1
	if a8 == 0 {
		goto l
	}
	w = aa
	j = ab
	e = ac
m:
	bb = m.G1
	if bb|w != 0 {
		goto n
	}
	ap = 1
	o = c<<(uint(ap)%32) | ap
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
q:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	z = n
s:
	bM = m.G1
	if bM == 0 {
		goto t
	}
	N = z
u:
	bN = m.G1
	if bN == 0 {
		goto v
	}
	A = N
w:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	f = j
y:
	cn = m.G1
	co = m.G1
	if co != 0 {
		goto z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	p = aD
	E = aC
	aE = base.B2i32(uint32(aD) <= uint32(c))
A:
	if aE != 0 {
		goto B
	}
	aF = 1
C:
	if aF != 0 {
		goto D
	}
	H = p
E:
	c0 = m.G1
	if c0 == 0 {
		goto F
	}
b:
	c1 = m.G1
	if c1 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 32
	aS = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = aT
	I = a0
	c = aU
	v = aV
	aa = aW
	ab = aX
	ac = aY
	J = aZ
	goto i
a:
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = u
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 4
	c7 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = J
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da + 32
	m.StepsLeft = b
	return 0
j:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	i = a7
	goto k
l:
	a9 = m.G0
	ad = a9 - 16
	m.G0 = ad
	ba = *(*int32)(unsafe.Add(a, _consts[17]))
	w = base.B2i32(1073741823 < uint32(c))
	j = ba
	e = ad
	goto m
n:
	bc = m.G1
	ae = 0
	if base.B2i32(bc == ae)|base.B2i32(i == ae) != 0 {
		goto H
	}
	ao = w
I:
	o = ao
	goto o
H:
	af = 0
	bd = m.G1
	if bd == 2 {
		goto J
	}
	x = c
	ah = af
K:
	bk = m.G1
	if bk == 2 {
		goto L
	}
	ai = af
M:
	br = m.G1
	if br == 0 {
		goto N
	}
	y = ah
O:
	bt = m.G1
	aj = 0
	if base.B2i32(bt == aj)|base.B2i32(ai == aj) != 0 {
		goto P
	}
	k = y
Q:
	bw = m.G1
	if bw == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bH = m.G1
	if bH == 1 {
		q = n
		r = c
		s = w
		t = j
		u = 0
		goto a
	}
	ao = an
	goto I
J:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 8
	bh = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(ag)))
	bj = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	x = bi
	ah = bj
	goto K
S:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(am))) = x
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = y
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 8
	an = 0
	goto c
L:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ai = bq
	goto M
N:
	bs = *(*int32)(unsafe.Add(a, _consts[16]))
	y = bs
	goto O
P:
	K = 1
	m.StepsLeft = b - 1
	bu = Fn4117(m, y, K, K)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == K {
		goto S
	}
	k = bu
	goto Q
R:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if ak&16384 != 0 {
		goto T
	}
	bx = *(*int32)(unsafe.Add(a, uint32(k+16)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = x
	al = 1
U:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = al
	an = k
	goto c
T:
	*(*int32)(unsafe.Add(a, uint32(k))) = ak&-16744449 | 32768
	al = x
	goto U
p:
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	goto q
r:
	L = 1
	m.StepsLeft = b - 1
	bK = Fn10772(m, n, j, L, e)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == L {
		q = n
		r = c
		s = o
		t = j
		u = L
		goto a
	}
	z = bK
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	N = base.B2i32(z == 2)
	goto u
v:
	if N != 0 {
		goto b
	}
	A = e + 12
	goto w
x:
	O = 0
	bP = m.G1
	if bP == 2 {
		goto V
	}
	B = A
	aq = O
	ar = O
W:
	bX = m.G1
	if bX == 2 {
		goto X
	}
	as = O
Y:
	b4 = m.G1
	if b4 == 0 {
		goto Z
	}
	C = aq
	h = ar
aa:
	b5 = m.G1
	if b5 == 0 {
		goto ab
	}
	S = C
ac:
	b6 = m.G1
	av = 0
	if base.B2i32(b6 == av)|base.B2i32(as == av) != 0 {
		goto ad
	}
	D = h
ae:
	b9 = m.G1
	if b9 == 0 {
		goto af
	}
	aw = S
ag:
	ax = aw
	ay = D
ah:
	cb = m.G1
	if cb == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cm = m.G1
	if cm == 1 {
		q = A
		r = c
		s = o
		t = j
		u = 2
		goto a
	}
	f = aB
	goto y
V:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 12
	bT = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(P)))
	bV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(P)+8))
	B = bU
	aq = bW
	ar = bV
	goto W
aj:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(T))) = B
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = S
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 12
	aB = 0
	goto d
X:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	as = b3
	goto Y
Z:
	at = *(*int32)(unsafe.Add(a, uint32(B)))
	C = base.B2i32(at == 0)
	h = at
	goto aa
ab:
	if C != 0 {
		R = C
		goto e
	}
	au = h & 3
	if au != 0 {
		R = au
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if Q&31 == 5 {
		ax = Q
		ay = h
		goto ah
	}
	R = Q
e:
	S = R
	goto ac
ad:
	m.StepsLeft = b - 1
	b7 = Fn7561(m, h, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto aj
	}
	D = b7
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(B))) = D
	ca = *(*int32)(unsafe.Add(a, uint32(D)))
	aw = ca
	goto ag
ai:
	az = ay + 16
	if ax&8192 != 0 {
		goto ak
	}
	aA = az
al:
	aB = aA
	goto d
ak:
	cc = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = cc
	goto al
z:
	p = A
	E = o
	aE = J
	goto A
B:
	aF = cn
	goto C
D:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(i == 3) != 0 {
		goto am
	}
	X = E
an:
	cV = m.G1
	if cV == 0 {
		goto ao
	}
	G = p
	Y = c
ap:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(i == 4) != 0 {
		goto aq
	}
	Z = G
ar:
	cZ = m.G1
	if cZ != 0 {
		goto as
	}
	aN = Z - f
at:
	H = aN
	goto E
am:
	aG = 0
	cq = m.G1
	if cq == 2 {
		goto au
	}
	F = E
	aI = aG
av:
	cx = m.G1
	if cx != 0 {
		goto aw
	}
	U = 0
ax:
	cy = m.G1
	cz = m.G1
	if cz == 2 {
		goto ay
	}
	aJ = aG
az:
	if base.B2i32(cy == 0)|base.B2i32(aJ == 0) != 0 {
		goto aA
	}
	V = F
aB:
	cI = m.G1
	if cI == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cU = m.G1
	if cU == 1 {
		q = p
		r = c
		s = E
		t = f
		u = 3
		goto a
	}
	X = aM
	goto an
aD:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = 0
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = F
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = U
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 8
	aM = 0
	goto f
au:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 8
	cu = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(aH)))
	cw = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	F = cv
	aI = cw
	goto av
aw:
	U = aI
	goto ax
ay:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	aJ = cF
	goto az
aA:
	m.StepsLeft = b - 1
	cG = Fn4504(m, F)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto aD
	}
	V = cG
	goto aB
aC:
	if V < 0 {
		W = U
		goto g
	}
	aK = V & 16777215
	cJ = *(*int32)(unsafe.Add(a, _consts[18]))
	if cJ <= aK {
		W = 0
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aK<<4)+uint32(_consts[19])))
	W = cK
g:
	aM = W
	goto f
ao:
	G = p + f
	Y = c + f
	goto ap
aq:
	m.StepsLeft = b - 1
	cX = Fn8855(m, X, f, Y, G)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		q = G
		r = Y
		s = X
		t = f
		u = 4
		goto a
	}
	Z = cX
	goto ar
as:
	aN = Z
	goto at
F:
	*(*int32)(unsafe.Add(a, uint32(v))) = H
	if H == 0 {
		goto b
	}
	base.MemoryCopy(m, I, f, H)
	goto b
G:
	m.G0 = e + 16
	m.StepsLeft = b
	return 1
}
func Fn1330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bJ, bK, bL, bM, bN, e, bO, bP, bQ, bR, bS, bT, bU, bV, g int32
	var d, c, x, aG, aH, aI, Y, bW, bX, bY, bZ, b0, b1, b2, o, b3 int32
	var b4, aJ, aK, y, h, i, b5, z, Z, aa, ab, aL, p, q, aM, aN int32
	var aO, ac, ad, ae, aP, aQ, aR, aS, af, ag, ah, aT, r, s, aU, aV int32
	var aW, ai, aj, ak, aX, aY, aZ, a0, j, b6, al, am, b7, a1, a2, b8 int32
	var b9, ca, cb, cc, an, cd, ce, cf, A, ao, a3, cg, ch, ci, cj, ck int32
	var cl, cm, a4, cn, co, ap, cp, a5, cq, cr, a6, cs, ct, cu, cv, cw int32
	var cx, cy, aq, cz, cA, cB, a7, cC, t, cD, cE, B, cF, C, cG, a8 int32
	var D, cH, ar, k, a9, ba, bb, bc, as, bd, be, bf, at, bg, bh, cI int32
	var u, bi, cJ, E, v, cK, bj, cL, cM, cN, cO, cP, F, cQ, cR, cS int32
	var cT, G, au, av, bk, cU, cV, cW, cX, cY, cZ, c0, bl, c1, c2, aw int32
	var c3, bm, c4, c5, bn, c6, c7, c8, c9, da, db, dc, H, dd, de, df int32
	var bo, bp, dg, I, dh, di, J, dj, K, dk, bq, L, dl, ax, l, br int32
	var bs, bt, bu, ay, bv, bw, bx, az, by, bz, dm, w, bA, dn, N, O int32
	var do, bB, dp, dq, dr, ds, dt, P, du, dv, dw, dx, Q, aA, aB, bC int32
	var dy, dz, dA, dB, dC, dD, dE, bD, dF, dG, aC, dH, bE, dI, dJ, bF int32
	var dK, dL, dM, dN, dO, dP, dQ, R, dR, dS, dT, bG, dU, aD, dV, dW int32
	var aE, dX, bH, dY, dZ, d0, bI, aF, d1, S, T, U, V, W, X, d2 int32
	var d3, d4, d5, d6, d7, f, d8, d9, ea int32
	_ = dY
	n = 0
	bJ = m.G1
	if bJ == 2 {
		goto m
	}
	g = l0
	d = l1
	c = l2
	x = l3
	aG = n
	aH = n
	aI = n
	Y = n
n:
	bW = m.G1
	if bW == 2 {
		goto o
	}
	o = n
p:
	b3 = m.G1
	if b3 == 0 {
		goto q
	}
	y = aG
	h = aH
	i = aI
r:
	b5 = m.G1
	if b5 == 0 {
		goto s
	}
	al = x
	am = i
t:
	b7 = m.G1
	a1 = 0
	if base.B2i32(b7 == a1)|base.B2i32(o == a1) != 0 {
		goto u
	}
	t = am
v:
	cD = m.G1
	if cD == 0 {
		goto w
	}
	E = y
	v = Y
x:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(o == 1) != 0 {
		goto y
	}
	I = d
z:
	dh = m.G1
	if dh == 0 {
		goto A
	}
	N = g
	O = E
B:
	do = m.G1
	if base.B2i32(do == 0)|base.B2i32(o == 2) != 0 {
		goto C
	}
	aD = N
D:
	dV = m.G1
	if dV == 0 {
		goto E
	}
	aE = aD
F:
	dX = m.G1
	if base.B2i32(dX == 0)|base.B2i32(o == 3) != 0 {
		goto G
	}
H:
	d0 = m.G1
	if d0 != 0 {
		goto I
	}
	bI = -1
J:
	aF = bI
g:
	d1 = m.G1
	if d1 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 32
	bN = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g = bO
	d = bV
	c = bP
	x = bQ
	aG = bR
	aH = bS
	aI = bT
	Y = bU
	goto n
b:
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = X
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 4
	d7 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = W
	d8 = m.G2
	d9 = m.G2
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = ea + 32
	m.StepsLeft = b
	return 0
o:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	o = b2
	goto p
q:
	b4 = m.G0
	aJ = b4 - 16
	m.G0 = aJ
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	y = aK - 70
	h = aJ
	i = aK
	goto r
s:
	switch y {
	case 0:
		af = i
		goto h
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		j = i
		goto a
	case 14:
		Z = i
		goto i
	default:
	}
	z = i - 102
	switch z {
	case 0:
		af = z
		goto h
	default:
		j = z
	case 14:
		Z = z
		goto i
	}
a:
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+256))
	al = b6
	am = j
	goto t
h:
	if x != 5 {
		j = af
		goto a
	}
	ag = c
	ah = 25262487
	aT = 5
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if s != 0 {
		goto M
	}
	aU = 0
N:
	if aU == 0 {
		goto O
	}
	if uint32((r-65)&255) < 26 {
		goto P
	}
	ai = r
Q:
	if uint32((s-65)&255) < 26 {
		goto R
	}
	aj = s
S:
	if ai == aj&255 {
		goto T
	}
	if base.I32_extend8_s(aj) < base.I32_extend8_s(ai) {
		goto U
	}
	aY = -1
V:
	aZ = aY
W:
	a0 = aZ
X:
	if a0 != 0 {
		j = af
		goto a
	}
	aF = 0
	goto g
i:
	if x != 4 {
		j = Z
		goto a
	}
	aa = c
	ab = 25256295
	aL = 4
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if q != 0 {
		goto Z
	}
	aM = 0
aa:
	if aM == 0 {
		goto ab
	}
	if uint32((p-65)&255) < 26 {
		goto ac
	}
	ac = p
ad:
	if uint32((q-65)&255) < 26 {
		goto ae
	}
	ad = q
af:
	if ac == ad&255 {
		goto ag
	}
	if base.I32_extend8_s(ad) < base.I32_extend8_s(ac) {
		goto ah
	}
	aQ = -1
ai:
	aR = aQ
aj:
	aS = aR
ak:
	if aS != 0 {
		j = Z
		goto a
	}
	aF = 1
	goto g
Z:
	aM = p
	goto aa
ab:
	if q&255 != 0 {
		goto al
	}
	aN = 0
am:
	if p != 0 {
		goto an
	}
	aO = aN
ao:
	aS = aO
	goto ak
al:
	aN = -1
	goto am
an:
	aO = 1
	goto ao
ac:
	ac = p | 32
	goto ad
ae:
	ad = q | 32
	goto af
ag:
	ae = 1
	aP = aL - ae
	if aP == 0 {
		aR = 0
		goto aj
	}
	aa = aa + ae
	ab = ab + ae
	aL = aP
	goto Y
ah:
	aQ = 1
	goto ai
M:
	aU = r
	goto N
O:
	if s&255 != 0 {
		goto ap
	}
	aV = 0
aq:
	if r != 0 {
		goto ar
	}
	aW = aV
as:
	a0 = aW
	goto X
ap:
	aV = -1
	goto aq
ar:
	aW = 1
	goto as
P:
	ai = r | 32
	goto Q
R:
	aj = s | 32
	goto S
T:
	ak = 1
	aX = aT - ak
	if aX == 0 {
		aZ = 0
		goto W
	}
	ag = ag + ak
	ah = ah + ak
	aT = aX
	goto L
U:
	aY = 1
	goto V
u:
	a2 = 0
	b8 = m.G1
	if b8 == 2 {
		goto at
	}
	A = 25204805
	ao = 24
	a3 = a2
au:
	cg = m.G1
	if cg == 2 {
		goto av
	}
	a4 = a2
aw:
	cn = m.G1
	if cn == 0 {
		goto ax
	}
	ap = a3
ay:
	cp = m.G1
	a5 = 0
	if base.B2i32(cp == a5)|base.B2i32(a4 == a5) != 0 {
		goto az
	}
	a6 = A
aA:
	cs = m.G1
	if cs == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cC = m.G1
	if cC == 1 {
		S = g
		T = d
		U = y
		V = am
		W = Y
		X = 0
		goto b
	}
	t = a7
	goto v
at:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 12
	cc = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(an)))
	ce = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(an)+8))
	A = cd
	ao = ce
	a3 = cf
	goto au
aC:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = A
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = ap
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 12
	a7 = 0
	goto j
av:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	a4 = cm
	goto aw
ax:
	co = *(*int32)(unsafe.Add(a, _consts[4]))
	ap = co
	goto ay
az:
	m.StepsLeft = b - 1
	cq = Fn9443(m, ap, A, ao, 2)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto aC
	}
	a6 = cq
	goto aA
aB:
	a7 = a6
	goto j
w:
	if d&3 == 0 {
		k = d
		goto c
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if cE == 0 {
		goto aD
	}
	B = d + 1
	if B&3 == 0 {
		k = B
		goto c
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cF == 0 {
		u = B
		goto d
	}
	C = d + 2
	if C&3 == 0 {
		k = C
		goto c
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if cG == 0 {
		u = C
		goto d
	}
	a8 = 3
	D = d + a8
	if D&a8 == 0 {
		k = D
		goto c
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if cH == 0 {
		u = D
		goto d
	}
	ar = d + 4
	if ar&3 != 0 {
		u = ar
		goto d
	}
	k = ar
c:
	a9 = k - 5
	ba = k - 4
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = 4
	bc = a9 + bb
	as = ba + bb
	bd = *(*int32)(unsafe.Add(a, uint32(as)))
	be = -2139062144
	if (16843008-bd|bd)&be == be {
		a9 = bc
		ba = as
		goto aE
	}
	bf = bc
	at = as
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = 1
	bh = bf + bg
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if cI != 0 {
		bf = bh
		at = at + bg
		goto aF
	}
	u = bh
d:
	bi = u - d
aG:
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+156))
	E = bi
	v = cJ
	goto x
aD:
	bi = 0
	goto aG
y:
	bj = 0
	cL = m.G1
	if cL == 2 {
		goto aH
	}
	G = d
	au = E
	av = v
	bk = bj
aI:
	cU = m.G1
	if cU == 2 {
		goto aJ
	}
	bl = bj
aK:
	c1 = m.G1
	if c1 == 0 {
		goto aL
	}
	aw = bk
aM:
	c3 = m.G1
	bm = 0
	if base.B2i32(c3 == bm)|base.B2i32(bl == bm) != 0 {
		goto aN
	}
	bn = G
aO:
	c6 = m.G1
	if c6 == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bp = 1
	dg = m.G1
	if dg == bp {
		S = g
		T = d
		U = E
		V = t
		W = v
		X = bp
		goto b
	}
	I = bo
	goto z
aH:
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO - 16
	cP = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = *(*int32)(unsafe.Add(a, uint32(F)))
	cR = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = cQ
	au = cR
	av = cS
	bk = cT
	goto aI
aQ:
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = 0
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 4
	dc = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = av
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = aw
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 16
	bo = 0
	goto k
aJ:
	cV = m.G2
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cX - 4
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	bl = c0
	goto aK
aL:
	c2 = *(*int32)(unsafe.Add(a, _consts[4]))
	aw = c2
	goto aM
aN:
	m.StepsLeft = b - 1
	c4 = Fn9412(m, aw, G, au, av)
	a = m.M
	b = m.StepsLeft
	c5 = m.G1
	if c5 == 1 {
		goto aQ
	}
	bn = c4
	goto aO
aP:
	bo = bn
	goto k
A:
	if c&3 == 0 {
		l = c
		goto e
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if di == 0 {
		goto aR
	}
	J = c + 1
	if J&3 == 0 {
		l = J
		goto e
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dj == 0 {
		w = J
		goto f
	}
	K = c + 2
	if K&3 == 0 {
		l = K
		goto e
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if dk == 0 {
		w = K
		goto f
	}
	bq = 3
	L = c + bq
	if L&bq == 0 {
		l = L
		goto e
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if dl == 0 {
		w = L
		goto f
	}
	ax = c + 4
	if ax&3 != 0 {
		w = ax
		goto f
	}
	l = ax
e:
	br = l - 5
	bs = l - 4
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = 4
	bu = br + bt
	ay = bs + bt
	bv = *(*int32)(unsafe.Add(a, uint32(ay)))
	bw = -2139062144
	if (16843008-bv|bv)&bw == bw {
		br = bu
		bs = ay
		goto aS
	}
	bx = bu
	az = ay
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = 1
	bz = bx + by
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if dm != 0 {
		bx = bz
		az = az + by
		goto aT
	}
	w = bz
f:
	bA = w - c
aU:
	dn = *(*int32)(unsafe.Add(a, uint32(g)+156))
	N = dn
	O = bA
	goto B
aR:
	bA = 0
	goto aU
C:
	bB = 0
	dp = m.G1
	if dp == 2 {
		goto aV
	}
	Q = c
	aA = O
	aB = N
	bC = bB
aW:
	dy = m.G1
	if dy == 2 {
		goto aX
	}
	bD = bB
aY:
	dF = m.G1
	if dF == 0 {
		goto aZ
	}
	aC = bC
a0:
	dH = m.G1
	bE = 0
	if base.B2i32(dH == bE)|base.B2i32(bD == bE) != 0 {
		goto a1
	}
	bF = Q
a2:
	dK = m.G1
	if dK == 0 {
		goto a3
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dU = m.G1
	if dU == 1 {
		S = N
		T = I
		U = O
		V = t
		W = v
		X = 2
		goto b
	}
	aD = bG
	goto D
aV:
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds - 16
	dt = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(dt)))
	du = *(*int32)(unsafe.Add(a, uint32(P)))
	dv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dw = *(*int32)(unsafe.Add(a, uint32(P)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(P)+12))
	Q = du
	aA = dv
	aB = dw
	bC = dx
	goto aW
a4:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = 0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(R))) = Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = aB
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aC
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 16
	bG = 0
	goto l
aX:
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB - 4
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	bD = dE
	goto aY
aZ:
	dG = *(*int32)(unsafe.Add(a, _consts[4]))
	aC = dG
	goto a0
a1:
	m.StepsLeft = b - 1
	dI = Fn9412(m, aC, Q, aA, aB)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		goto a4
	}
	bF = dI
	goto a2
a3:
	bG = bF
	goto l
E:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	dW = *(*int32)(unsafe.Add(a, _consts[20]))
	aE = dW
	goto F
G:
	bH = 3
	m.StepsLeft = b - 1
	dY = Fn10772(m, al, aE, bH, h)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		S = aE
		T = I
		U = O
		V = t
		W = v
		X = bH
		goto b
	}
	goto H
I:
	bI = c
	goto J
K:
	m.G0 = h + 16
	m.StepsLeft = b
	return aF
}
func Fn1394(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	a := m.M
	var e, aO, aP, aQ, aR, aS, aT, aU, N, h, b0, i, O int64
	var b, j, b1, aV, aW, aX, P, aY, aZ, a0, a1, a2, a3, a4, a5, Q int32
	var W, v, X, a6, Y, a7, Z, w, aa, k, ab, x, ac, y, ad, l int32
	var ae, a8, a9, ba, b2, bb, bc, bd, be, R, af, t, ag, z, ah, bf int32
	var ai, aj, ak, n, al, A, am, o, an, B, ao, bg, ap, bh, C, S int32
	var bi, b3, b4, bj, aq, ar, bk, bl, b5, bm, bn, bo, bp, b6, D, bq int32
	var br, bs, bt, bu, bv, bw, bx, T, as, E, at, by, au, bz, av, F int32
	var aw, p, ax, G, ay, H, az, q, aA, bA, bB, bC, b7, bD, bE, bF int32
	var bG, U, aB, u, aC, I, aD, bH, aE, aF, aG, r, aH, J, aI, s int32
	var aJ, K, aK, bI, aL, bJ, L, V, bK, b8, b9, bL, aM, aN, bM, bN int32
	var ca, bO, bP, bQ, bR, bS, d, f, g, bT, bU, bV, bW, bX, bY, bZ int32
	if l1 != 0 {
		e = *(*int64)(unsafe.Add(a, uint32(l0)+32))
		aO = 56
		aP = 65280
		aQ = 40
		aR = 16711680
		aS = 24
		aT = 4278190080
		aU = 8
		N = e<<(uint(aO)%64) | e&aP<<(uint(aQ)%64) | (e&aR<<(uint(aS)%64) | e&aT<<(uint(aU)%64)) | (int64(uint64(e)>>(uint(aU)%64))&aT | int64(uint64(e)>>(uint(aS)%64))&aR | (int64(uint64(e)>>(uint(aQ)%64))&aP | int64(uint64(e)>>(uint(aO)%64))))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
		b = l0 + 40
		j = int32(uint32(base.I32_wrap_i64(e))>>3) & 63
		if j != 0 {
			b1 = 128
			*(*uint8)(unsafe.Add(a, uint32(b+j))) = uint8(b1)
			aV = j + 1
			if uint32(j) <= 55 {
				aW = 55 - j
				if aW == 0 {
					O = N
				} else {
					base.MemoryFill(m, b+aV, int32(0), aW)
					O = N
				}
			} else {
				if j == 63 {
				} else {
					aX = j ^ 63
					if aX == 0 {
					} else {
						base.MemoryFill(m, b+aV, int32(0), aX)
					}
				}
				P = l0 + 40
				aY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				aZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
				a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
				a1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
				a2 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				a3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
				W = a0
				X = 0
				Y = aY
				Z = a2
				aa = a3
				ab = aZ
				ac = a1
				ad = a4
				ae = a5
				Q = W
				v = X
				a6 = Y
				a7 = Z
				w = aa
				k = ab
				x = ac
				y = ad
				l = ae
				for {
					c--
					if c < 0 {
						c = base.StepsOut(m, c)
					}
					a8 = *(*int32)(unsafe.Add(a, uint32(b+v)))
					a9 = 16711935
					ba = base.I32_rotr(a8&a9, int32(8)) | base.I32_rotr(a8, int32(24))&a9
					*(*int32)(unsafe.Add(a, uint32(l0+v+40))) = ba
					b2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[21])))
					bb = b2 + (a7 + (base.I32_rotl(k, int32(26)) ^ base.I32_rotl(k, int32(21)) ^ base.I32_rotl(k, int32(7))) + (x ^ (x^Q)&k) + ba)
					bc = bb + (base.I32_rotl(l, int32(30)) ^ base.I32_rotl(l, int32(19)) ^ base.I32_rotl(l, int32(10)) + (l&(y^w) ^ w&y))
					bd = a6 + bb
					be = v + 4
					if be != 64 {
						W = k
						X = be
						Y = w
						Z = x
						aa = y
						ab = bd
						ac = Q
						ad = l
						ae = bc
						Q = W
						v = X
						a6 = Y
						a7 = Z
						w = aa
						k = ab
						x = ac
						y = ad
						l = ae
						continue
					}
					break
					break
				}
				af = k
				ag = 30
				ah = l
				ai = x
				ak = 25738736
				al = bd
				am = Q
				an = bc
				ao = y
				ap = w
				R = af
				t = ag
				z = ah
				bf = ai
				aj = ak
				n = al
				A = am
				o = an
				B = ao
				bg = ap
				for {
					c--
					if c < 0 {
						c = base.StepsOut(m, c)
					}
					bh = 14
					C = 15
					S = 2
					bi = P + (t-bh)&C<<(uint(S)%32)
					b3 = *(*int32)(unsafe.Add(a, uint32(bi)))
					b4 = *(*int32)(unsafe.Add(a, uint32(P+(t-5)&C<<(uint(S)%32))))
					bj = 13
					aq = *(*int32)(unsafe.Add(a, uint32(P+(t-bj)&C<<(uint(S)%32))))
					ar = *(*int32)(unsafe.Add(a, uint32(P+t&C<<(uint(S)%32))))
					bk = 10
					bl = b3 + (b4 + (base.I32_rotl(aq, int32(25)) ^ base.I32_rotl(aq, bh) ^ int32(uint32(aq)>>3)) + (base.I32_rotl(ar, C) ^ base.I32_rotl(ar, bj) ^ int32(uint32(ar)>>(uint(bk)%32))))
					*(*int32)(unsafe.Add(a, uint32(bi))) = bl
					b5 = *(*int32)(unsafe.Add(a, uint32(aj)))
					bm = b5 + (bf + (base.I32_rotl(n, int32(26)) ^ base.I32_rotl(n, int32(21)) ^ base.I32_rotl(n, int32(7))) + (A ^ (A^R)&n)) + bl
					bn = base.I32_rotl(o, int32(30)) ^ base.I32_rotl(o, int32(19)) ^ base.I32_rotl(o, bk) + (o&(z^B) ^ z&B) + bm
					bo = bm + bg
					bp = t + 1
					if bp != 78 {
						af = n
						ag = bp
						ah = o
						ai = A
						ak = aj + 4
						al = bo
						am = R
						an = bn
						ao = z
						ap = B
						R = af
						t = ag
						z = ah
						bf = ai
						aj = ak
						n = al
						A = am
						o = an
						B = ao
						bg = ap
						continue
					}
					break
					break
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+28)) = A + a2
				*(*int32)(unsafe.Add(a, uint32(l0)+24)) = R + a1
				*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n + a0
				*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bo + aZ
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B + aY
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z + a3
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o + a4
				*(*int32)(unsafe.Add(a, uint32(l0))) = bn + a5
				h = 0
				*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
				*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
				*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
				*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
				*(*int64)(unsafe.Add(a, uint32(b))) = h
				b0 = *(*int64)(unsafe.Add(a, uint32(l0)+32))
				O = b0
			}
		} else {
			i = 0
			*(*int64)(unsafe.Add(a, uint32(b))) = i
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
			b6 = 128
			*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(b6)
			O = N
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+96)) = O
		D = l0 + 40
		bq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		bs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bt = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		bu = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		bv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		bw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		bx = *(*int32)(unsafe.Add(a, uint32(l0)))
		as = bs
		at = 0
		au = bq
		av = bu
		aw = bv
		ax = br
		ay = bt
		az = bw
		aA = bx
		T = as
		E = at
		by = au
		bz = av
		F = aw
		p = ax
		G = ay
		H = az
		q = aA
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			bA = *(*int32)(unsafe.Add(a, uint32(D+E)))
			bB = 16711935
			bC = base.I32_rotr(bA&bB, int32(8)) | base.I32_rotr(bA, int32(24))&bB
			*(*int32)(unsafe.Add(a, uint32(l0+E+40))) = bC
			b7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[21])))
			bD = b7 + (bz + (base.I32_rotl(p, int32(26)) ^ base.I32_rotl(p, int32(21)) ^ base.I32_rotl(p, int32(7))) + (G ^ (G^T)&p) + bC)
			bE = bD + (base.I32_rotl(q, int32(30)) ^ base.I32_rotl(q, int32(19)) ^ base.I32_rotl(q, int32(10)) + (q&(H^F) ^ F&H))
			bF = by + bD
			bG = E + 4
			if bG != 64 {
				as = p
				at = bG
				au = F
				av = G
				aw = H
				ax = bF
				ay = T
				az = q
				aA = bE
				T = as
				E = at
				by = au
				bz = av
				F = aw
				p = ax
				G = ay
				H = az
				q = aA
				continue
			}
			break
			break
		}
		aB = p
		aC = 30
		aD = q
		aE = G
		aG = 25738736
		aH = bF
		aI = T
		aJ = bE
		aK = H
		aL = F
		U = aB
		u = aC
		I = aD
		bH = aE
		aF = aG
		r = aH
		J = aI
		s = aJ
		K = aK
		bI = aL
		for {
			c--
			if c < 0 {
				c = base.StepsOut(m, c)
			}
			bJ = 14
			L = 15
			V = 2
			bK = D + (u-bJ)&L<<(uint(V)%32)
			b8 = *(*int32)(unsafe.Add(a, uint32(bK)))
			b9 = *(*int32)(unsafe.Add(a, uint32(D+(u-5)&L<<(uint(V)%32))))
			bL = 13
			aM = *(*int32)(unsafe.Add(a, uint32(D+(u-bL)&L<<(uint(V)%32))))
			aN = *(*int32)(unsafe.Add(a, uint32(D+u&L<<(uint(V)%32))))
			bM = 10
			bN = b8 + (b9 + (base.I32_rotl(aM, int32(25)) ^ base.I32_rotl(aM, bJ) ^ int32(uint32(aM)>>3)) + (base.I32_rotl(aN, L) ^ base.I32_rotl(aN, bL) ^ int32(uint32(aN)>>(uint(bM)%32))))
			*(*int32)(unsafe.Add(a, uint32(bK))) = bN
			ca = *(*int32)(unsafe.Add(a, uint32(aF)))
			bO = ca + (bH + (base.I32_rotl(r, int32(26)) ^ base.I32_rotl(r, int32(21)) ^ base.I32_rotl(r, int32(7))) + (J ^ (J^U)&r)) + bN
			bP = base.I32_rotl(s, int32(30)) ^ base.I32_rotl(s, int32(19)) ^ base.I32_rotl(s, bM) + (s&(I^K) ^ I&K) + bO
			bQ = bO + bI
			bR = u + 1
			if bR != 78 {
				aB = r
				aC = bR
				aD = s
				aE = J
				aG = aF + 4
				aH = bQ
				aI = U
				aJ = bP
				aK = I
				aL = K
				U = aB
				u = aC
				I = aD
				bH = aE
				aF = aG
				r = aH
				J = aI
				s = aJ
				K = aK
				bI = aL
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = J + bu
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = U + bt
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r + bs
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bQ + br
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = K + bq
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I + bv
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s + bw
		*(*int32)(unsafe.Add(a, uint32(l0))) = bP + bx
		bS = *(*int32)(unsafe.Add(a, uint32(l0)))
		d = 16711935
		f = 8
		g = 24
		*(*int32)(unsafe.Add(a, uint32(l1))) = base.I32_rotr(bS&d, f) | base.I32_rotr(bS, g)&d
		bT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = base.I32_rotr(bT&d, f) | base.I32_rotr(bT, g)&d
		bU = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = base.I32_rotr(bU&d, f) | base.I32_rotr(bU, g)&d
		bV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = base.I32_rotr(bV&d, f) | base.I32_rotr(bV, g)&d
		bW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		*(*int32)(unsafe.Add(a, uint32(l1)+16)) = base.I32_rotr(bW&d, f) | base.I32_rotr(bW, g)&d
		bX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_rotr(bX&d, f) | base.I32_rotr(bX, g)&d
		bY = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		*(*int32)(unsafe.Add(a, uint32(l1)+24)) = base.I32_rotr(bY&d, f) | base.I32_rotr(bY, g)&d
		bZ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l1)+28)) = base.I32_rotr(bZ&d, f) | base.I32_rotr(bZ, g)&d
	} else {
	}
	base.MemoryFill(m, l0, int32(0), int32(104))
	m.StepsLeft = c
	return 1
}
func Fn1425(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, aR, aS, aT, aU, aV, x, aW, aX, aY, aZ, c, y, o, ab, a0 int32
	var a1, a2, a3, a4, a5, a6, d, a7, a8, P, p, a9, ac, ad, ba, bb int32
	var bc, bd, be, bf, bg, e, bh, bi, bj, bk, bl, bm, bn, Q, bo, R int32
	var bp, bq, ae, af, ag, S, br, ah, bs, bt, bu, ai, bv, bw, aj, bx int32
	var by, bz, bA, bB, ak, bC, bD, bE, bF, bG, al, bH, am, bI, z, bJ int32
	var T, bK, bL, bM, bN, bO, an, bP, bQ, A, ao, bR, bS, bT, bU, bV int32
	var bW, bX, ap, bY, aq, g, ar, bZ, b0, b1, as, b2, b3, U, b4, at int32
	var b5, b6, b7, b8, b9, ca, cb, au, cc, cd, ce, av, aw, cf, ax, cg int32
	var t, ch, V, W, q, B, ci, ay, cj, ck, cl, C, cm, cn, co, cp int32
	var cq, D, cr, cs, ct, cu, f, r, u, az, cv, cw, cx, cy, cz, cA int32
	var cB, X, cC, s, cD, cE, aA, aB, aC, E, F, cF, Y, aD, cG, aE int32
	var cH, cI, cJ, aF, cK, aG, G, H, cL, cM, Z, cN, aH, cO, cP, aI int32
	var aJ, aK, aL, cQ, cR, cS, cT, cU, cV, I, cW, cX, cY, aM, cZ, h int32
	var c0, J, c1, aN, i, K, c2, c3, c4, c5, c6, aO, L, c7, v, w int32
	var c8, c9, da, aP, aQ, db, dc, aa, dd, de, df, j, k, l, n, dg int32
	var dh, di, dj, dk, dl, N, dm, dn, do int32
	O = 0
	aR = m.G1
	if aR == 2 {
		goto l
	}
	c = l0
	y = l1
	o = O
	ab = O
m:
	a0 = m.G1
	if a0 == 2 {
		goto n
	}
	d = O
o:
	a7 = m.G1
	if a7 == 0 {
		goto p
	}
	p = ab
q:
	a9 = m.G1
	ac = 0
	if base.B2i32(a9 == ac)|base.B2i32(d == ac) != 0 {
		goto r
	}
	am = y
s:
	bI = m.G1
	if bI != 0 {
		goto t
	}
	z = p + 12
u:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(d == 1) != 0 {
		goto v
	}
	ax = z
w:
	cg = m.G1
	if cg != 0 {
		goto x
	}
	t = base.B2i32(c == 0)
y:
	ch = m.G1
	if ch == 0 {
		goto z
	}
	q = t
	B = o
A:
	ci = m.G1
	if q != 0 {
		goto B
	}
	ay = 1
C:
	if ay != 0 {
		goto D
	}
E:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(d == 3) != 0 {
		goto F
	}
	h = B
G:
	c0 = m.G1
	if c0 == 0 {
		goto H
	}
	i = q
	K = h
I:
	c2 = m.G1
	if c2 == 0 {
		goto J
	}
K:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(d == 4) != 0 {
		goto L
	}
M:
	c5 = m.G1
	if c5 == 0 {
		goto N
	}
	aO = i
O:
	L = aO
e:
	c7 = m.G1
	if c7 == 0 {
		goto P
	}
	v = L
	w = K
b:
	c8 = m.G1
	if base.B2i32(c8 == 0)|base.B2i32(d == 5) != 0 {
		goto Q
	}
R:
	da = m.G1
	if da == 0 {
		goto S
	}
	aP = v
	aQ = w
T:
	db = m.G1
	if db == 0 {
		goto U
	}
	aa = c
V:
	dd = m.G1
	if base.B2i32(dd == 0)|base.B2i32(d == 6) != 0 {
		goto W
	}
X:
	df = m.G1
	if df == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 16
	aV = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	aX = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = aW
	y = aZ
	o = aX
	ab = aY
	goto m
a:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = n
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(N))) = j
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = p
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 16
	m.StepsLeft = b
	return 0
n:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	d = a6
	goto o
p:
	a8 = m.G0
	P = a8 - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = y
	p = P
	goto q
r:
	ad = 0
	ba = m.G1
	if ba == 2 {
		goto Z
	}
	e = c
aa:
	bh = m.G1
	if bh == 2 {
		goto ab
	}
	Q = ad
ac:
	bo = m.G1
	if bo != 0 {
		goto ad
	}
	R = base.B2i32(e == 0)
ae:
	bp = m.G1
	bq = m.G1
	if bq != 0 {
		goto af
	}
	if R != 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae&2048 != 0 {
		goto c
	}
	af = base.B2i32(ae&16415 != 16389)
ag:
	if af != 0 {
		goto ah
	}
	ag = 1
ai:
	S = 0
	br = m.G1
	if base.B2i32(br == S)|base.B2i32(Q == S) != 0 {
		goto aj
	}
	ah = S
ak:
	if ah != 0 {
		goto al
	}
am:
	bt = m.G1
	if bt == 0 {
		goto an
	}
c:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(Q == 1) != 0 {
		goto ao
	}
ap:
	bw = m.G1
	if bw == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bH = m.G1
	if bH == 1 {
		j = c
		k = y
		l = o
		n = 0
		goto a
	}
	am = al
	goto s
Z:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	e = bg
	goto aa
g:
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = aj
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ak = 4
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + ak
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = e
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ak
	al = 0
	goto f
ab:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	Q = bn
	goto ac
ad:
	R = ad
	goto ae
af:
	af = R
	goto ag
ah:
	ag = bp
	goto ai
aj:
	ah = ag
	goto ak
al:
	m.StepsLeft = b - 1
	Fn9456(m, e)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		aj = 0
		goto g
	}
	goto am
an:
	al = e
	goto f
ao:
	m.StepsLeft = b - 1
	Fn5120(m, e)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bv = m.G1
	if bv == ai {
		aj = ai
		goto g
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	z = am
	goto u
v:
	T = 0
	bK = m.G1
	if bK == 2 {
		goto ar
	}
	A = z
	ao = T
as:
	bR = m.G1
	if bR == 2 {
		goto at
	}
	ap = T
au:
	bY = m.G1
	if bY == 0 {
		goto av
	}
	g = ao
	ar = T
aw:
	bZ = m.G1
	if bZ == 0 {
		goto ax
	}
ay:
	b1 = m.G1
	as = 0
	if base.B2i32(b1 == as)|base.B2i32(ap == as) != 0 {
		goto az
	}
	U = g
aA:
	b4 = m.G1
	if b4 == 0 {
		goto aB
	}
aC:
	at = U
aD:
	b5 = m.G1
	if b5 == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aw = 1
	cf = m.G1
	if cf == aw {
		j = c
		k = z
		l = o
		n = aw
		goto a
	}
	ax = av
	goto w
ar:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 8
	bO = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(an)))
	bQ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	A = bP
	ao = bQ
	goto as
aF:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = 0
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(au))) = A
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = g
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 8
	av = 0
	goto h
at:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	ap = bX
	goto au
av:
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	g = aq
	ar = base.B2i32(aq == 0)
	goto aw
ax:
	if ar != 0 {
		goto i
	}
	if g&3 != 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b0&31 == 5 {
		at = g
		goto aD
	}
i:
	goto ay
az:
	m.StepsLeft = b - 1
	b2 = Fn7561(m, g, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		goto aF
	}
	U = b2
	goto aA
aB:
	*(*int32)(unsafe.Add(a, uint32(A))) = U
	goto aC
aE:
	av = at
	goto h
x:
	t = ax
	goto y
z:
	if t != 0 {
		v = t
		w = o
		goto b
	}
	if c&3 != 0 {
		v = t
		w = o
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	W = V & 2048
	if W != 0 {
		v = V
		w = W
		goto b
	}
	q = base.B2i32(V&16415 != 16389)
	B = W
	goto A
B:
	ay = ci
	goto C
D:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(d == 2) != 0 {
		goto aG
	}
aH:
	goto E
aG:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		j = c
		k = q
		l = B
		n = 2
		goto a
	}
	goto aH
F:
	C = 0
	cm = m.G1
	if cm == 2 {
		goto aI
	}
	f = c
	r = 25742780
	u = C
	az = C
aJ:
	cv = m.G1
	if cv == 2 {
		goto aK
	}
	X = C
aL:
	cC = m.G1
	if cC != 0 {
		goto aM
	}
	s = base.B2i32(f == 0)
aN:
	cD = m.G1
	if cD == 0 {
		goto aO
	}
	aC = C
	E = u
	F = s
aP:
	cF = m.G1
	if cF == 0 {
		goto aQ
	}
aR:
	cG = m.G1
	aE = 0
	if base.B2i32(cG == aE)|base.B2i32(X == aE) != 0 {
		goto aS
	}
aT:
	cI = m.G1
	if cI == 0 {
		goto aU
	}
aV:
	cJ = m.G1
	if cJ == 0 {
		goto aW
	}
	G = E
	H = F
d:
	cL = m.G1
	if cL == 0 {
		goto aX
	}
	Z = r
aY:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(X == 1) != 0 {
		goto aZ
	}
a0:
	cP = m.G1
	if cP == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	cZ = m.G1
	if cZ == 1 {
		j = c
		k = q
		l = B
		n = 3
		goto a
	}
	h = aM
	goto G
aI:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 16
	cq = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(D)))
	cs = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(D)+12))
	f = cr
	r = cs
	u = cu
	az = ct
	goto aJ
k:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aL
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(I))) = f
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aJ
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	aM = 0
	goto j
aK:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	X = cB
	goto aL
aM:
	s = az
	goto aN
aO:
	if s != 0 {
		G = u
		H = s
		goto d
	}
	if f&3 != 0 {
		G = u
		H = s
		goto d
	}
	cE = *(*int32)(unsafe.Add(a, uint32(f)))
	if cE&31 != 12 {
		G = u
		H = s
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aB = aA & -2
	aC = aB
	E = aA
	F = aB
	goto aP
aQ:
	Y = aC
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == Y {
		goto aV
	}
	aD = *(*int32)(unsafe.Add(a, uint32(Y+52)))
	if aD != 0 {
		Y = aD
		goto a2
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5019(m, F, r)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		aI = r
		aJ = E
		aK = F
		aL = 0
		goto k
	}
	goto aT
aU:
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	aF = f + 20
	if E&1 != 0 {
		goto a3
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = cK
a4:
	aM = aG
	goto j
a3:
	aG = aF
	goto a4
aX:
	cM = *(*int32)(unsafe.Add(a, uint32(r)))
	Z = cM
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn5020(m, f, Z)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cO = m.G1
	if cO == aH {
		aI = Z
		aJ = G
		aK = H
		aL = aH
		goto k
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	if h == 0 {
		aP = q
		aQ = h
		goto T
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if c1&2048 != 0 {
		goto a5
	}
	aN = 3
a6:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aN
	i = J
	K = base.B2i32(J == 0)
	goto I
a5:
	aN = 1
	goto a6
J:
	if K != 0 {
		L = i
		goto e
	}
	if i&3 != 0 {
		L = i
		goto e
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn5546(m, c, i)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		j = c
		k = i
		l = K
		n = 4
		goto a
	}
	goto M
N:
	c6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aO = c6
	goto O
P:
	m.G0 = p + 16
	m.StepsLeft = b
	return L
Q:
	m.StepsLeft = b - 1
	Fn5120(m, c)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		j = c
		k = v
		l = w
		n = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	dc = *(*int32)(unsafe.Add(a, _consts[22]))
	aa = dc
	goto V
W:
	m.StepsLeft = b - 1
	Fn4979(m, aa, 25238017, 0)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		j = aa
		k = aP
		l = aQ
		n = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1515(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bm, bn, bo, bp, bq, j, br, bs, bt, bu, bv, bw, C, d, Z int32
	var aa, w, e, bx, by, bz, bA, bB, bC, bD, g, bE, aw, D, bF, bG int32
	var bH, bI, bJ, E, bK, bL, bM, bN, f, k, x, ax, bO, bP, bQ, bR int32
	var bS, bT, bU, ab, bV, l, bW, bX, ay, az, aA, F, G, bY, ac, aB int32
	var bZ, aC, b0, b1, b2, aD, b3, aE, H, I, b4, b5, ad, b6, aF, b7 int32
	var b8, aG, aH, aI, aJ, b9, ca, cb, cc, cd, ce, J, cf, cg, ch, aK int32
	var ci, c, cj, aL, y, K, ck, L, cl, cm, cn, aM, co, aN, cp, cq int32
	var aO, h, z, cr, cs, aP, aQ, A, i, aR, aS, ct, N, cu, cv, cw int32
	var cx, cy, O, cz, cA, cB, cC, P, ae, aT, aU, cD, cE, cF, cG, cH int32
	var cI, cJ, aV, cK, cL, cM, af, ag, cN, aW, cO, cP, aX, cQ, cR, cS int32
	var cT, cU, cV, cW, Q, cX, cY, cZ, aY, c0, ah, c1, R, c2, ai, c3 int32
	var aZ, a0, a1, c4, c5, a2, S, aj, T, ak, c6, al, c7, c8, c9, da int32
	var db, U, dc, dd, de, df, V, am, a3, a4, dg, dh, di, dj, dk, dl int32
	var dm, a5, dn, do, dp, an, ao, dq, a6, dr, ds, a7, dt, du, dv, dw int32
	var dx, dy, dz, W, dA, dB, dC, a8, dD, a9, ap, B, aq, ar, dE, dF int32
	var X, dG, dH, dI, dJ, dK, dL, ba, dM, dN, as, Y, dO, dP, dQ, dR int32
	var dS, dT, dU, at, dV, bb, dW, dX, au, dY, dZ, bc, d0, bd, be, d1 int32
	var d2, d3, d4, d5, d6, bf, d7, d8, d9, ea, eb, bg, bh, bi, bj, bk int32
	var bl, ec, ed, av, ee, ef, eg, n, o, p, q, r, s, t, eh, ei int32
	var ej, ek, el, em, u, en, eo, ep int32
	_ = dZ
	v = 0
	bm = m.G1
	if bm == 2 {
		goto i
	}
	C = l0
	d = l1
	Z = v
	aa = v
	w = v
	e = v
j:
	bx = m.G1
	if bx == 2 {
		goto k
	}
	g = v
l:
	bE = m.G1
	aw = 0
	if base.B2i32(bE == aw)|base.B2i32(g == aw) != 0 {
		goto m
	}
	c = C
n:
	cj = m.G1
	if cj == 0 {
		goto o
	}
	y = Z
	K = aa
p:
	ck = m.G1
	if ck == 0 {
		goto q
	}
	L = K
r:
	cl = m.G1
	if cl|L == 0 {
		goto s
	}
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	aN = d
u:
	cp = m.G1
	if cp == 0 {
		goto v
	}
	aO = y
w:
	h = aN
	z = aO
x:
	cr = m.G1
	cs = m.G1
	if cs != 0 {
		goto y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = aP
	i = aQ
	aR = base.B2i32(aQ < aP)
z:
	if aR != 0 {
		goto A
	}
	aS = 1
B:
	if aS != 0 {
		goto C
	}
	R = z
D:
	c2 = m.G1
	if c2 == 0 {
		goto E
	}
	S = h
	aj = R
	T = A
	ak = e
F:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	a9 = aj
H:
	ap = S
	B = a9
	aq = T
	ar = ak
I:
	dE = m.G1
	if dE == 0 {
		goto J
	}
	X = c
K:
	dG = m.G1
	if base.B2i32(dG == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
M:
	eb = m.G1
	if eb == 0 {
		goto N
	}
	bg = X
	bh = ap
	bi = B
	bj = aq
	bk = i
	bl = ar
O:
	ec = m.G1
	if ec == 0 {
		goto P
	}
	av = bg
Q:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	eg = m.G1
	if eg == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	bs = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(j)+4))
	C = br
	d = bw
	Z = bs
	aa = bt
	w = bu
	e = bv
	goto j
a:
	eh = m.G2
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = t
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 4
	em = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = s
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 24
	m.StepsLeft = b
	return 0
k:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	g = bD
	goto l
m:
	D = 0
	bF = m.G1
	if bF == 2 {
		goto U
	}
	f = C
	k = 25742844
	x = D
	ax = D
V:
	bO = m.G1
	if bO == 2 {
		goto W
	}
	ab = D
X:
	bV = m.G1
	if bV != 0 {
		goto Y
	}
	l = base.B2i32(f == 0)
Z:
	bW = m.G1
	if bW == 0 {
		goto aa
	}
	aA = D
	F = x
	G = l
ab:
	bY = m.G1
	if bY == 0 {
		goto ac
	}
ad:
	bZ = m.G1
	aC = 0
	if base.B2i32(bZ == aC)|base.B2i32(ab == aC) != 0 {
		goto ae
	}
af:
	b1 = m.G1
	if b1 == 0 {
		goto ag
	}
ah:
	b2 = m.G1
	if b2 == 0 {
		goto ai
	}
	H = F
	I = G
b:
	b4 = m.G1
	if b4 == 0 {
		goto aj
	}
	ad = k
ak:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(ab == 1) != 0 {
		goto al
	}
am:
	b8 = m.G1
	if b8 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ci = m.G1
	if ci == 1 {
		n = C
		o = d
		p = Z
		q = aa
		r = w
		s = e
		t = 0
		goto a
	}
	c = aK
	goto n
U:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	bL = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(E)+12))
	f = bK
	k = bL
	x = bN
	ax = bM
	goto V
d:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = aJ
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(J))) = f
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = aI
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = aH
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 16
	aK = 0
	goto c
W:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	ab = bU
	goto X
Y:
	l = ax
	goto Z
aa:
	if l != 0 {
		H = x
		I = l
		goto b
	}
	if f&3 != 0 {
		H = x
		I = l
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if bX&31 != 12 {
		H = x
		I = l
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+16)))
	az = ay & -2
	aA = az
	F = ay
	G = az
	goto ab
ac:
	ac = aA
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == ac {
		goto ah
	}
	aB = *(*int32)(unsafe.Add(a, uint32(ac+52)))
	if aB != 0 {
		ac = aB
		goto ao
	}
	goto ad
ae:
	m.StepsLeft = b - 1
	Fn5019(m, G, k)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		aG = k
		aH = F
		aI = G
		aJ = 0
		goto d
	}
	goto af
ag:
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	aD = f + 20
	if F&1 != 0 {
		goto ap
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = b3
aq:
	aK = aE
	goto c
ap:
	aE = aD
	goto aq
aj:
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	ad = b5
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5020(m, f, ad)
	a = m.M
	b = m.StepsLeft
	aF = 1
	b7 = m.G1
	if b7 == aF {
		aG = ad
		aH = H
		aI = I
		aJ = aF
		goto d
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = aL
	K = base.B2i32(aL == 2)
	goto p
q:
	if K != 0 {
		bg = c
		bh = d
		bi = y
		bj = K
		bk = w
		bl = e
		goto O
	}
	L = base.B2i32(d&1 == 0)
	goto r
s:
	h = d >> 1
	z = y
	goto x
t:
	m.StepsLeft = b - 1
	cn = Fn7346(m, d)
	a = m.M
	b = m.StepsLeft
	aM = 1
	co = m.G1
	if co == aM {
		n = c
		o = d
		p = y
		q = L
		r = w
		s = e
		t = aM
		goto a
	}
	aN = cn
	goto u
v:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = cq
	goto w
y:
	A = L
	i = w
	aR = e
	goto z
A:
	aS = cr
	goto B
C:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(g == 2) != 0 {
		goto ar
	}
	ah = z
as:
	c1 = m.G1
	if c1 == 0 {
		ap = h
		B = ah
		aq = A
		ar = e
		goto I
	}
	R = ah
	goto D
ar:
	N = 0
	cu = m.G1
	if cu == 2 {
		goto at
	}
	P = 25403579
	ae = N
	aT = N
	aU = N
au:
	cD = m.G1
	if cD == 2 {
		goto av
	}
	aV = N
aw:
	cK = m.G1
	if cK == 0 {
		goto ax
	}
	af = aT
	ag = aU
ay:
	cN = m.G1
	aW = 0
	if base.B2i32(cN == aW)|base.B2i32(aV == aW) != 0 {
		goto az
	}
	aX = P
aA:
	cQ = m.G1
	if cQ == 0 {
		goto aB
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c0 = m.G1
	if c0 == 1 {
		n = c
		o = h
		p = z
		q = A
		r = i
		s = e
		t = 2
		goto a
	}
	ah = aY
	goto as
at:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 16
	cy = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(O)))
	cA = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(O)+12))
	P = cz
	ae = cA
	aT = cC
	aU = cB
	goto au
aC:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = 0
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = af
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 16
	aY = 0
	goto e
av:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	aV = cJ
	goto aw
ax:
	cL = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	cM = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	af = cL
	ag = cM
	goto ay
az:
	m.StepsLeft = b - 1
	cO = Fn9412(m, af, P, ae, ag)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		goto aC
	}
	aX = cO
	goto aA
aB:
	aY = aX
	goto e
E:
	ai = A - i
	c3 = base.B2i32(h < ai)
	if h < ai {
		goto aD
	}
	aZ = ai
aE:
	a0 = R + 16
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(R)+1)))
	c4 = base.B2i32(a1&32 == 0)
	if a1&32 == 0 {
		goto aF
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = c5
aG:
	S = a2 + i
	aj = c4
	T = aZ
	ak = c3
	goto F
aD:
	aZ = h
	goto aE
aF:
	a2 = a0
	goto aG
G:
	al = 0
	c7 = m.G1
	if c7 == 2 {
		goto aH
	}
	V = S
	am = T
	a3 = al
	a4 = al
aI:
	dg = m.G1
	if dg == 2 {
		goto aJ
	}
	a5 = al
aK:
	dn = m.G1
	if dn == 0 {
		goto aL
	}
	an = a3
	ao = a4
aM:
	dq = m.G1
	a6 = 0
	if base.B2i32(dq == a6)|base.B2i32(a5 == a6) != 0 {
		goto aN
	}
	a7 = V
aO:
	dt = m.G1
	if dt == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dD = m.G1
	if dD == 1 {
		n = c
		o = S
		p = aj
		q = T
		r = i
		s = ak
		t = 3
		goto a
	}
	a9 = a8
	goto H
aH:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 16
	db = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = *(*int32)(unsafe.Add(a, uint32(U)))
	dd = *(*int32)(unsafe.Add(a, uint32(U)+4))
	de = *(*int32)(unsafe.Add(a, uint32(U)+8))
	df = *(*int32)(unsafe.Add(a, uint32(U)+12))
	V = dc
	am = dd
	a3 = df
	a4 = de
	goto aI
aQ:
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 4
	dz = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = am
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = an
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 16
	a8 = 0
	goto f
aJ:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	a5 = dm
	goto aK
aL:
	do = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	dp = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	an = do
	ao = dp
	goto aM
aN:
	m.StepsLeft = b - 1
	dr = Fn9412(m, an, V, am, ao)
	a = m.M
	b = m.StepsLeft
	ds = m.G1
	if ds == 1 {
		goto aQ
	}
	a7 = dr
	goto aO
aP:
	a8 = a7
	goto f
J:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = dF
	goto K
L:
	dH = m.G1
	if dH == 2 {
		goto aR
	}
	as = B
	Y = X
aS:
	dO = m.G1
	if dO == 2 {
		goto aT
	}
	at = 0
aU:
	dV = m.G1
	bb = 0
	if base.B2i32(dV == bb)|base.B2i32(at == bb) != 0 {
		goto aV
	}
	au = Y
aW:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(at == 1) != 0 {
		goto aX
	}
g:
	ea = m.G1
	if ea == 1 {
		n = X
		o = ap
		p = B
		q = aq
		r = i
		s = ar
		t = 4
		goto a
	}
	goto M
aR:
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK - 8
	dL = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(dL)))
	dM = *(*int32)(unsafe.Add(a, uint32(ba)))
	dN = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	as = dM
	Y = dN
	goto aS
h:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = be
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = as
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = bd
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 8
	goto g
aT:
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR - 4
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	at = dU
	goto aU
aV:
	m.StepsLeft = b - 1
	dW = Fn4504(m, Y)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		bd = Y
		be = 0
		goto h
	}
	au = dW
	goto aW
aX:
	m.StepsLeft = b - 1
	dZ = Fn4536(m, as, au)
	a = m.M
	b = m.StepsLeft
	bc = 1
	d0 = m.G1
	if d0 == bc {
		bd = au
		be = bc
		goto h
	}
	goto g
N:
	m.StepsLeft = b
	return B
P:
	ed = *(*int32)(unsafe.Add(a, _consts[7]))
	av = ed
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4979(m, av, 25186551, 0)
	a = m.M
	b = m.StepsLeft
	ef = m.G1
	if ef == 1 {
		n = av
		o = bh
		p = bi
		q = bj
		r = bk
		s = bl
		t = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, aZ, a0, a1, a2, a3, i, a4, a5, a6, a7, a8, ab, e, c, f int32
	var ac, a9, ba, bb, bc, bd, be, bf, g, bg, bh, ad, d, w, bi, bj int32
	var ae, bk, bl, bm, bn, bo, bp, bq, x, br, bs, bt, bu, bv, bw, bx int32
	var by, af, ag, bz, bA, ah, bB, bC, bD, bE, bF, bG, ai, bH, bI, bJ int32
	var bK, bL, aj, bM, ak, h, bN, bO, N, bP, bQ, O, bR, y, bS, z int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, A, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, al, am, ca, cb, an, cc, cd, ce, cf, cg, ch, ao, ci, cj int32
	var ck, cl, cm, ap, cn, aq, B, co, C, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, D, cy, cz, cA, cB, cC, cD, cE, cF, ar, as, cG, cH, at int32
	var cI, cJ, cK, cL, cM, cN, au, cO, cP, cQ, cR, cS, av, cT, aw, E int32
	var cU, P, Q, R, ax, F, S, G, ay, az, aA, aB, aC, T, U, H int32
	var V, I, aD, aE, aF, aG, aH, aI, J, v, aJ, cV, cW, aK, cX, cY int32
	var cZ, c0, c1, aL, c2, c3, K, aM, c4, c5, c6, c7, c8, c9, da, aN int32
	var db, dc, L, dd, aO, W, de, df, j, dg, aP, dh, aQ, di, dj, dk int32
	var dl, dm, dn, aR, do, dp, dq, aS, dr, aT, X, ds, aU, aV, aW, dt int32
	var du, Y, dv, dw, dx, k, l, n, o, p, q, dy, dz, dA, dB, dC int32
	var dD, r, dE, dF, dG int32
	var dH, s, t, Z, aX, aY, u int64
	aa = 0
	aZ = m.G1
	if aZ == 2 {
		goto g
	}
	ab = l0
	e = l1
	c = l2
	f = l3
	ac = aa
	s = 0
h:
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	g = aa
j:
	bg = m.G1
	if bg == 0 {
		goto k
	}
	d = ab
	w = ac
l:
	bi = m.G1
	if bi|w != 0 {
		goto m
	}
	h = f >> 1
n:
	bN = m.G1
	if bN == 0 {
		goto o
	}
p:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(g == 1) != 0 {
		goto q
	}
	O = f
r:
	bR = m.G1
	if bR != 0 {
		goto s
	}
	y = O & -3
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
	z = y
v:
	bT = m.G1
	if bT|z != 0 {
		goto w
	}
	B = e >> 1
x:
	co = m.G1
	if co == 0 {
		goto y
	}
	C = e
	t = s
z:
	cp = m.G1
	if cp|C != 0 {
		goto A
	}
	E = c >> 1
B:
	cU = m.G1
	if cU == 0 {
		goto C
	}
	J = C
	v = B
D:
	aJ = 1
	cV = m.G1
	if cV|J == 0 {
		X = v<<(uint(aJ)%32) | aJ
		goto E
	}
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
	aT = v
G:
	X = aT
E:
	ds = m.G1
	if ds == 0 {
		goto H
	}
	aU = J
	aV = E
	aW = X
	aY = t
I:
	dt = m.G1
	if dt == 0 {
		goto J
	}
	Y = d
K:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
M:
	dx = m.G1
	if dx == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 28
	a3 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dH = *(*int64)(unsafe.Add(a, uint32(i)+20))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ab = a4
	e = a8
	c = a5
	f = a6
	ac = a7
	s = dH
	goto h
a:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = q
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(r)+20)) = u
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 28
	m.StepsLeft = b
	return 0
i:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	g = bf
	goto j
k:
	bh = m.G0
	ad = bh - 16
	m.G0 = ad
	d = ad
	w = base.B2i32(f&1 == 0)
	goto l
m:
	bj = m.G1
	ae = 0
	if base.B2i32(bj == ae)|base.B2i32(g == ae) != 0 {
		goto O
	}
	ak = w
P:
	h = ak
	goto n
O:
	bk = m.G1
	if bk == 2 {
		goto Q
	}
	x = f
R:
	br = m.G1
	bs = m.G1
	if bs == 2 {
		goto S
	}
	af = 0
T:
	if base.B2i32(br == 0)|base.B2i32(af == 0) != 0 {
		goto U
	}
	ah = x
V:
	bB = m.G1
	if bB == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bM = m.G1
	if bM == 1 {
		k = d
		l = e
		n = c
		o = f
		p = w
		u = s
		q = 0
		goto a
	}
	ak = aj
	goto P
Q:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	x = bq
	goto R
X:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = ag
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ai = 4
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + ai
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = x
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + ai
	aj = 0
	goto b
S:
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv - 4
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	af = by
	goto T
U:
	ag = 0
	m.StepsLeft = b - 1
	bz = Fn7372(m, x, ag)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto X
	}
	ah = bz
	goto V
W:
	aj = ah
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto p
q:
	N = 1
	m.StepsLeft = b - 1
	bP = Fn10772(m, f, 60, N, d)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == N {
		k = d
		l = e
		n = c
		o = f
		p = h
		u = s
		q = N
		goto a
	}
	O = bP
	goto r
s:
	y = O
	goto t
u:
	if y != 0 {
		aU = e
		aV = c
		aW = y
		aY = s
		goto I
	}
	z = base.B2i32(e&1 == 0)
	goto v
w:
	bU = m.G1
	if base.B2i32(bU == 0)|base.B2i32(g == 2) != 0 {
		goto Y
	}
	aq = z
Z:
	B = aq
	goto x
Y:
	bV = m.G1
	if bV == 2 {
		goto aa
	}
	A = e
ab:
	b2 = m.G1
	b3 = m.G1
	if b3 == 2 {
		goto ac
	}
	al = 0
ad:
	if base.B2i32(b2 == 0)|base.B2i32(al == 0) != 0 {
		goto ae
	}
	an = A
af:
	cc = m.G1
	if cc == 0 {
		goto ag
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cn = m.G1
	if cn == 1 {
		k = d
		l = e
		n = c
		o = z
		p = h
		u = s
		q = 2
		goto a
	}
	aq = ap
	goto Z
aa:
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY - 4
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	A = b1
	goto ab
ah:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = am
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + ao
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = A
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + ao
	ap = 0
	goto c
ac:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	al = b9
	goto ad
ae:
	am = 0
	m.StepsLeft = b - 1
	ca = Fn7372(m, A, am)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto ah
	}
	an = ca
	goto af
ag:
	ap = an
	goto c
y:
	C = base.B2i32(c&1 == 0)
	t = base.I64_extend_i32_u(h)
	goto z
A:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(g == 3) != 0 {
		goto ai
	}
	aw = c
aj:
	E = aw
	goto B
ai:
	cr = m.G1
	if cr == 2 {
		goto ak
	}
	D = c
al:
	cy = m.G1
	cz = m.G1
	if cz == 2 {
		goto am
	}
	ar = 0
an:
	if base.B2i32(cy == 0)|base.B2i32(ar == 0) != 0 {
		goto ao
	}
	at = D
ap:
	cI = m.G1
	if cI == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cT = m.G1
	if cT == 1 {
		k = d
		l = C
		n = c
		o = B
		p = h
		u = t
		q = 3
		goto a
	}
	aw = av
	goto aj
ak:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	D = cx
	goto al
ar:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = as
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + au
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = D
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + au
	av = 0
	goto d
am:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	ar = cF
	goto an
ao:
	as = 0
	m.StepsLeft = b - 1
	cG = Fn7372(m, D, as)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		goto ar
	}
	at = cG
	goto ap
aq:
	av = at
	goto d
C:
	P = -2147483648
	if t != 0 {
		goto as
	}
	U = P
at:
	H = B
	V = 0
	I = P
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if U&I != 0 {
		goto av
	}
	aE = V
aw:
	aF = 1
	aG = int32(uint32(H) >> (uint(aF) % 32))
	if H&aF != 0 {
		goto ax
	}
	aH = aG
ay:
	H = aH
	V = aE
	I = int32(uint32(I) >> 1)
	goto au
az:
	J = base.B2i32(1073741823 < uint32(aI))
	v = aI
	goto D
as:
	Z = t
	Q = P
	R = 3
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z&1 == 0 {
		T = Q
		goto e
	}
	ax = *(*int32)(unsafe.Add(a, uint32(R&31<<2)+uint32(_consts[23])))
	F = Q
	S = 0
	G = -2147483648
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G&ax != 0 {
		goto aC
	}
	az = S
aD:
	aA = 1
	aB = int32(uint32(F) >> (uint(aA) % 32))
	if F&aA != 0 {
		goto aE
	}
	aC = aB
aF:
	F = aC
	S = az
	G = int32(uint32(G) >> 1)
	goto aB
aG:
	U = T
	goto at
e:
	aX = Z >> 1
	if aX != 0 {
		Z = aX
		Q = T
		R = R + 1
		goto aA
	}
	goto aG
aC:
	ay = F ^ S
	if (G-1)&ax == 0 {
		T = ay
		goto e
	}
	az = ay
	goto aD
aE:
	aC = aB ^ -306674912
	goto aF
aH:
	aI = E ^ aD
	goto az
av:
	aD = H ^ V
	if (I-1)&U == 0 {
		goto aH
	}
	aE = aD
	goto aw
ax:
	aH = aG ^ -306674912
	goto ay
F:
	aK = 0
	cX = m.G1
	if cX == 2 {
		goto aI
	}
	K = v
	aM = aK
aJ:
	c4 = m.G1
	if c4 == 2 {
		goto aK
	}
	aN = aK
aL:
	db = m.G1
	if db == 0 {
		goto aM
	}
	L = aM
aN:
	dd = m.G1
	aO = 0
	if base.B2i32(dd == aO)|base.B2i32(aN == aO) != 0 {
		goto aO
	}
	j = L
aP:
	dg = m.G1
	if dg == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	dr = m.G1
	if dr == 1 {
		k = d
		l = J
		n = E
		o = v
		p = h
		u = t
		q = 4
		goto a
	}
	aT = aS
	goto G
aI:
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 - 8
	c1 = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(c1)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	c3 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	K = c2
	aM = c3
	goto aJ
aR:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = 0
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = K
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = L
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 8
	aS = 0
	goto f
aK:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 4
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	aN = da
	goto aL
aM:
	dc = *(*int32)(unsafe.Add(a, _consts[16]))
	L = dc
	goto aN
aO:
	W = 1
	m.StepsLeft = b - 1
	de = Fn4117(m, L, W, W)
	a = m.M
	b = m.StepsLeft
	df = m.G1
	if df == W {
		goto aR
	}
	j = de
	goto aP
aQ:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if aP&16384 != 0 {
		goto aS
	}
	dh = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = K
	aQ = 1
aT:
	*(*int32)(unsafe.Add(a, uint32(j+12))) = aQ
	aS = j
	goto f
aS:
	*(*int32)(unsafe.Add(a, uint32(j))) = aP&-16744449 | 32768
	aQ = K
	goto aT
H:
	m.G0 = d + 16
	m.StepsLeft = b
	return X
J:
	du = *(*int32)(unsafe.Add(a, _consts[7]))
	Y = du
	goto K
L:
	m.StepsLeft = b - 1
	Fn4979(m, Y, 25245816, 0)
	a = m.M
	b = m.StepsLeft
	dw = m.G1
	if dw == 1 {
		k = Y
		l = aU
		n = aV
		o = aW
		p = h
		u = aY
		q = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1973(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, a4, a5, a6, a7, a8, t, a9, ba, bb, bc, bd, c, d, au, u int32
	var v, be, bf, bg, bh, bi, bj, bk, f, bl, o, bm, bn, av, aw, g int32
	var X, e, bo, I, Y, Z, bp, ax, bq, br, ay, bs, az, aa, w, bt int32
	var bu, J, p, bv, aA, bw, bx, by, bz, bA, aB, bB, bC, K, aC, bD int32
	var bE, bF, bG, bH, bI, bJ, aD, bK, bL, aE, x, bM, bN, ab, aF, bO int32
	var ac, aG, ad, bP, aH, bQ, bR, ae, bS, bT, bU, bV, bW, bX, bY, aI int32
	var bZ, b0, b1, aJ, aK, b2, y, b3, L, aL, b4, b5, b6, b7, b8, q int32
	var b9, ca, cb, cc, cd, ce, z, af, N, ag, aM, aN, cf, cg, ch, ci int32
	var cj, ck, cl, ah, cm, cn, r, O, P, ai, co, aO, aP, cp, cq, aj int32
	var cr, cs, ak, ct, cu, aQ, cv, aR, cw, aS, aT, aU, cx, cy, cz, cA int32
	var cB, cC, s, cD, cE, cF, aV, cG, Q, cH, cI, cJ, A, B, C, D int32
	var cK, cL, cM, al, am, an, ao, cN, cO, R, cP, cQ, cR, S, E, T int32
	var U, V, cS, aW, cT, cU, cV, cW, cX, ap, cY, cZ, c0, F, aq, aX int32
	var c1, c2, c3, c4, c5, c6, c7, ar, c8, c9, W, aY, da, aZ, a0, db int32
	var dc, dd, de, as, df, a1, dg, dh, a2, a3, di, dj, dk, dl, dm, dn int32
	var at, do, dp, dq, dr, ds, h, i, j, k, l, n, dt, du, dv, dw int32
	var dx, dy, G, dz, dA, dB int32
	H = 0
	a4 = m.G1
	if a4 == 2 {
		goto i
	}
	c = l0
	d = l1
	au = H
	u = H
	v = H
j:
	be = m.G1
	if be == 2 {
		goto k
	}
	f = H
l:
	bl = m.G1
	if bl != 0 {
		goto m
	}
	o = base.B2i32(c == 0)
n:
	bm = m.G1
	if bm == 0 {
		goto o
	}
	g = o
	X = u
	e = v
p:
	bo = m.G1
	if bo == 0 {
		goto q
	}
	Z = X
r:
	bp = m.G1
	ax = 0
	if base.B2i32(bp == ax)|base.B2i32(f == ax) != 0 {
		goto s
	}
t:
	br = m.G1
	if br == 0 {
		goto u
	}
	ay = Z
v:
	bs = m.G1
	if bs == 0 {
		goto w
	}
	J = g
	p = ay
x:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
	y = J
z:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 2) != 0 {
		goto A
	}
	Q = d
B:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
D:
	cJ = m.G1
	if cJ == 0 {
		goto E
	}
	A = Q
	B = y
	C = p
	D = e
b:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	cM = m.G1
	if cM == 0 {
		goto H
	}
	al = A
	am = B
	an = C
	ao = D
I:
	cN = m.G1
	if cN == 0 {
		goto J
	}
	R = c
K:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	cR = m.G1
	if cR == 0 {
		goto N
	}
	S = R
	E = al
	T = am
	U = an
	V = ao
c:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(f == 6) != 0 {
		goto O
	}
P:
	ds = m.G1
	if ds == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 20
	a8 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = a9
	d = bd
	au = ba
	u = bb
	v = bc
	goto j
a:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = n
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = l
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 20
	m.StepsLeft = b
	return 0
k:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	f = bk
	goto l
m:
	o = au
	goto n
o:
	if o != 0 {
		A = d
		B = o
		C = u
		D = v
		goto b
	}
	if c&3 != 0 {
		A = d
		B = o
		C = u
		D = v
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if bn&31 != 12 {
		A = d
		B = o
		C = u
		D = v
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = av & -2
	g = aw
	X = aw
	e = av
	goto p
q:
	I = X
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I == 27705172 {
		ay = I
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(I)+52))
	if Y != 0 {
		I = Y
		goto R
	}
	Z = Y
	goto r
s:
	m.StepsLeft = b - 1
	Fn5019(m, g, 27705172)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		h = c
		i = d
		j = g
		k = Z
		l = e
		n = 0
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	az = c + 20
	if e&1 == 0 {
		goto S
	}
	w = az
T:
	if d == 0 {
		S = c
		E = d
		T = g
		U = w
		V = e
		goto c
	}
	if d&3 != 0 {
		S = c
		E = d
		T = g
		U = w
		V = e
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if bt&31 != 5 {
		S = c
		E = d
		T = g
		U = w
		V = e
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, _consts[24]))
	J = bu
	p = w
	goto x
S:
	aa = *(*int32)(unsafe.Add(a, uint32(az)))
	if aa == 0 {
		al = d
		am = g
		an = aa
		ao = e
		goto I
	}
	w = aa
	goto T
y:
	aA = 0
	bw = m.G1
	if bw == 2 {
		goto U
	}
	K = J
	aC = aA
V:
	bD = m.G1
	if bD == 2 {
		goto W
	}
	aD = aA
X:
	bK = m.G1
	if bK == 0 {
		goto Y
	}
	x = aC
Z:
	bM = m.G1
	if bM == 0 {
		goto aa
	}
	ad = K
ab:
	bP = m.G1
	aH = 0
	if base.B2i32(bP == aH)|base.B2i32(aD == aH) != 0 {
		goto ac
	}
ad:
	bR = m.G1
	if bR == 0 {
		goto ae
	}
	ae = ad
d:
	bS = m.G1
	if bS == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aK = 1
	b2 = m.G1
	if b2 == aK {
		h = c
		i = d
		j = J
		k = p
		l = e
		n = aK
		goto a
	}
	y = aJ
	goto z
U:
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz - 8
	bA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bB = *(*int32)(unsafe.Add(a, uint32(aB)))
	bC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	K = bB
	aC = bC
	goto V
ag:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = ad
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = x
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 8
	aJ = 0
	goto e
W:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	aD = bJ
	goto X
Y:
	bL = m.G0
	aE = bL - 16
	m.G0 = aE
	x = aE
	goto Z
aa:
	if K == 0 {
		goto ah
	}
	bN = *(*int32)(unsafe.Add(a, uint32(K+68)))
	ab = bN & 16777215
	aF = base.B2i32(255 < uint32(ab))
	if aF == 0 {
		goto ai
	}
	aG = aF
aj:
	*(*int32)(unsafe.Add(a, uint32(x))) = ab
	ad = aG
	goto ab
ah:
	ae = 2
	goto d
ai:
	bO = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	ac = Fn3937(m, bO, ab)
	a = m.M
	b = m.StepsLeft
	if ac != 2 {
		ae = ac
		goto d
	}
	aG = ac
	goto aj
ac:
	m.StepsLeft = b - 1
	Fn5009(m, 25183922, x)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		goto ag
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.G0 = x + 16
	aJ = ae
	goto e
A:
	L = 0
	aL = 2
	b4 = m.G1
	if b4 == aL {
		goto ak
	}
	z = d
	af = y
	N = L
	ag = aL
	aM = L
	aN = L
al:
	cf = m.G1
	if cf == 2 {
		goto am
	}
	ah = L
an:
	cm = m.G1
	if cm == 0 {
		goto ao
	}
	O = af
	P = aM
	ai = aN
ap:
	co = m.G1
	aO = 0
	if base.B2i32(co == aO)|base.B2i32(ah == aO) != 0 {
		goto aq
	}
	aj = O
ar:
	cr = m.G1
	if cr == 0 {
		goto as
	}
	ak = N
at:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(ah == 1) != 0 {
		goto au
	}
	aR = z
av:
	cw = m.G1
	if cw == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cG = m.G1
	if cG == 1 {
		h = c
		i = d
		j = y
		k = p
		l = e
		n = 2
		goto a
	}
	Q = aV
	goto B
ak:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 24
	b8 = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(q)))
	ca = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(q)+4))
	z = b9
	af = ce
	N = ca
	ag = cb
	aM = cc
	aN = cd
	goto al
g:
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = aU
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 4
	cC = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(s))) = z
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aT
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = ai
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 24
	aV = 0
	goto f
am:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	ah = cl
	goto an
ao:
	cn = m.G0
	r = cn - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = z
	O = r + 12
	P = r
	ai = r + 8
	goto ap
aq:
	aP = 1
	m.StepsLeft = b - 1
	cp = Fn10420(m, aP, O, ai, N, ag)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == aP {
		aS = O
		aT = N
		aU = 0
		goto g
	}
	aj = cp
	goto ar
as:
	cs = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ak = cs
	goto at
au:
	m.StepsLeft = b - 1
	cu = Fn10421(m, ak, z, aj)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cv = m.G1
	if cv == aQ {
		aS = aj
		aT = ak
		aU = aQ
		goto g
	}
	aR = cu
	goto av
aw:
	m.G0 = P + 16
	aV = aR
	goto f
C:
	m.StepsLeft = b - 1
	Fn1993(m, p, Q)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		h = c
		i = Q
		j = y
		k = p
		l = e
		n = 3
		goto a
	}
	goto D
E:
	m.StepsLeft = b
	return c
F:
	m.StepsLeft = b - 1
	Fn5020(m, c, 25217642)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		h = c
		i = A
		j = B
		k = C
		l = D
		n = 4
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	cO = *(*int32)(unsafe.Add(a, _consts[7]))
	R = cO
	goto K
L:
	m.StepsLeft = b - 1
	Fn4979(m, R, 25186616, 0)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		h = R
		i = al
		j = am
		k = an
		l = ao
		n = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	aW = 0
	cT = m.G1
	if cT == 2 {
		goto ax
	}
	F = E
	aq = 5
	aX = aW
ay:
	c1 = m.G1
	if c1 == 2 {
		goto az
	}
	ar = aW
aA:
	c8 = m.G1
	c9 = m.G1
	if c9 != 0 {
		goto aB
	}
	W = base.B2i32(F != 10)
aC:
	if W != 0 {
		goto aD
	}
	aY = 1
aE:
	if aY != 0 {
		goto aF
	}
aG:
	dd = m.G1
	if dd == 0 {
		goto aH
	}
	as = W
aI:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(ar == 1) != 0 {
		goto aJ
	}
aK:
	dh = m.G1
	if dh == 0 {
		goto aL
	}
aM:
	dr = m.G1
	if dr == 1 {
		h = S
		i = E
		j = T
		k = U
		l = V
		n = 6
		goto a
	}
	goto P
ax:
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW - 12
	cX = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(cX)))
	cY = *(*int32)(unsafe.Add(a, uint32(ap)))
	cZ = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	F = cY
	aq = cZ
	aX = c0
	goto ay
h:
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = a3
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 4
	dn = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(at))) = F
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = a2
	do = m.G2
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(do))) = dq + 12
	goto aM
az:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 4
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	ar = c7
	goto aA
aB:
	W = aX
	goto aC
aD:
	aY = c8
	goto aE
aF:
	da = m.G1
	aZ = 0
	if base.B2i32(da == aZ)|base.B2i32(ar == aZ) != 0 {
		goto aN
	}
aO:
	dc = m.G1
	if dc == 0 {
		goto aP
	}
	goto aG
aN:
	a0 = 0
	m.StepsLeft = b - 1
	Fn5009(m, 25280444, a0)
	a = m.M
	b = m.StepsLeft
	db = m.G1
	if db == 1 {
		a2 = W
		a3 = a0
		goto h
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	de = Fn5023(m, F)
	a = m.M
	b = m.StepsLeft
	as = de
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5022(m, F, as, aq)
	a = m.M
	b = m.StepsLeft
	a1 = 1
	dg = m.G1
	if dg == a1 {
		a2 = as
		a3 = a1
		goto h
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1976(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aT, aU, aV, aW, aX, r, aY, aZ, a0, a1, a2, d, c, s, t int32
	var as, a3, a4, a5, a6, a7, a8, a9, g, ba, h, bb, bc, at, au, T int32
	var f, e, bd, F, U, V, be, av, bf, bg, aw, bh, bi, ax, W, i int32
	var bj, bk, j, ay, az, bl, X, bm, bn, bo, bp, bq, G, br, bs, bt int32
	var bu, u, H, Y, aA, bv, bw, bx, by, bz, bA, bB, Z, bC, bD, aB int32
	var v, bE, aC, bF, bG, aa, bH, bI, bJ, ab, bK, ac, bL, bM, bN, aD int32
	var aE, bO, bP, bQ, bR, bS, bT, I, bU, bV, bW, aF, bX, bY, bZ, w int32
	var b0, ad, b1, b2, aG, J, b3, ae, aH, b4, b5, af, aI, b6, b7, ag int32
	var aJ, b8, b9, aK, K, ca, ah, ai, L, cb, cc, cd, x, y, z, A int32
	var ce, cf, cg, aj, ak, al, am, ch, ci, N, cj, ck, cl, O, B, P int32
	var Q, R, cm, aL, cn, co, cp, cq, cr, an, cs, ct, cu, C, ao, aM int32
	var cv, cw, cx, cy, cz, cA, cB, ap, cC, cD, S, aN, cE, aO, aP, cF int32
	var cG, cH, cI, aq, cJ, aQ, cK, cL, aR, aS, cM, cN, cO, cP, cQ, cR int32
	var ar, cS, cT, cU, cV, cW, k, l, n, o, p, q, cX, cY, cZ, c0 int32
	var c1, c2, D, c3, c4, c5 int32
	_ = bL
	E = 0
	aT = m.G1
	if aT == 2 {
		goto l
	}
	d = l0
	c = l1
	s = E
	t = E
	as = E
m:
	a3 = m.G1
	if a3 == 2 {
		goto n
	}
	g = E
o:
	ba = m.G1
	if ba != 0 {
		goto p
	}
	h = base.B2i32(d == 0)
q:
	bb = m.G1
	if bb == 0 {
		goto r
	}
	T = s
	f = t
	e = h
s:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	V = T
u:
	be = m.G1
	av = 0
	if base.B2i32(be == av)|base.B2i32(g == av) != 0 {
		goto v
	}
w:
	bg = m.G1
	if bg == 0 {
		goto x
	}
	aw = V
y:
	bh = m.G1
	bi = m.G1
	if bi != 0 {
		goto z
	}
	ax = d + 20
	if f&1 == 0 {
		goto A
	}
	i = ax
B:
	if c&255 != 14 {
		goto C
	}
D:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+94)))
	j = i
	ay = base.B2i32(bk != 1)
E:
	if ay != 0 {
		goto F
	}
	az = 1
G:
	if az != 0 {
		goto H
	}
I:
	bZ = m.G1
	if bZ == 0 {
		goto J
	}
	L = c
K:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 2) != 0 {
		goto L
	}
M:
	cd = m.G1
	if cd == 0 {
		goto N
	}
	x = L
	y = j
	z = f
	A = e
b:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(g == 3) != 0 {
		goto O
	}
P:
	cg = m.G1
	if cg == 0 {
		goto Q
	}
	aj = x
	ak = y
	al = z
	am = A
R:
	ch = m.G1
	if ch == 0 {
		goto S
	}
	N = d
T:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 4) != 0 {
		goto U
	}
V:
	cl = m.G1
	if cl == 0 {
		goto W
	}
	O = N
	B = aj
	P = ak
	Q = al
	R = am
c:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(g == 5) != 0 {
		goto X
	}
Y:
	cW = m.G1
	if cW == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	d = aY
	c = aZ
	s = a0
	t = a2
	as = a1
	goto m
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = q
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = o
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 20
	m.StepsLeft = b
	return 0
n:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	g = a9
	goto o
p:
	h = as
	goto q
r:
	if h != 0 {
		x = c
		y = s
		z = t
		A = h
		goto b
	}
	if d&3 != 0 {
		x = c
		y = s
		z = t
		A = h
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc&31 != 12 {
		x = c
		y = s
		z = t
		A = h
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	au = at & -2
	T = au
	f = at
	e = au
	goto s
t:
	F = T
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if F == 27705172 {
		aw = F
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if U != 0 {
		F = U
		goto aa
	}
	V = U
	goto u
v:
	m.StepsLeft = b - 1
	Fn5019(m, e, 27705172)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		k = d
		l = c
		n = V
		o = f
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
	j = aw
	ay = e
	goto E
A:
	W = *(*int32)(unsafe.Add(a, uint32(ax)))
	if W == 0 {
		aj = c
		ak = W
		al = f
		am = e
		goto R
	}
	i = W
	goto B
C:
	if c == 0 {
		O = d
		B = c
		P = i
		Q = f
		R = e
		goto c
	}
	if c&3 != 0 {
		O = d
		B = c
		P = i
		Q = f
		R = e
		goto c
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if bj&31 != 20 {
		O = d
		B = c
		P = i
		Q = f
		R = e
		goto c
	}
	goto D
F:
	az = bh
	goto G
H:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 1) != 0 {
		goto ab
	}
ac:
	bY = m.G1
	if bY == 0 {
		goto ad
	}
	goto I
ab:
	X = 0
	bm = m.G1
	if bm == 2 {
		goto ae
	}
	u = j
	H = c
	Y = X
	aA = X
af:
	bv = m.G1
	if bv == 2 {
		goto ag
	}
	Z = X
ah:
	bC = m.G1
	if bC == 0 {
		goto ai
	}
	v = aA
aj:
	bE = m.G1
	aC = 0
	if base.B2i32(bE == aC)|base.B2i32(Z == aC) != 0 {
		goto ak
	}
	aa = Y
al:
	bH = m.G1
	if bH == 0 {
		goto am
	}
	ab = aa
an:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(Z == 1) != 0 {
		goto ao
	}
e:
	bN = m.G1
	if bN == 0 {
		goto ap
	}
f:
	aF = 1
	bX = m.G1
	if bX == aF {
		k = d
		l = c
		n = j
		o = f
		p = e
		q = aF
		goto a
	}
	goto ac
ae:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	bs = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(G)+12))
	u = br
	H = bs
	Y = bu
	aA = bt
	goto af
g:
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = aE
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 4
	bT = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(I))) = u
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aD
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 16
	goto f
ag:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	Z = bB
	goto ah
ai:
	bD = m.G0
	aB = bD - 16
	m.G0 = aB
	v = aB
	goto aj
ak:
	m.StepsLeft = b - 1
	bF = Fn1943(m, u, H)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		aD = Y
		aE = 0
		goto g
	}
	aa = bF
	goto al
am:
	if aa != 0 {
		goto e
	}
	bI = *(*int32)(unsafe.Add(a, uint32(u)+80))
	bJ = *(*int32)(unsafe.Add(a, uint32(u)+84))
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ
	ab = bI
	goto an
ao:
	ac = 1
	m.StepsLeft = b - 1
	bL = Fn10772(m, H, ab, ac, v)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == ac {
		aD = ab
		aE = ac
		goto g
	}
	goto e
ap:
	m.G0 = v + 16
	goto f
ad:
	m.StepsLeft = b
	return d
J:
	w = 0
	b0 = m.G0
	ad = b0 - 16
	if c == w {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b1&31 != 20 {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ai = b2
h:
	L = ai
	goto K
d:
	if 44799 < uint32(c) {
		goto aq
	}
	aG = 8
ar:
	J = int32(uint32(c) >> (uint(aG) % 32))
	if J == 0 {
		ah = w
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(b3) <= uint32(J) {
		ah = w
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ae
	aH = ae + 20
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(ae+16))))
	if b4&1 == 0 {
		goto as
	}
	af = aH
at:
	aI = int32(uint32(J) >> 9)
	b6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if uint32(b6) <= uint32(aI) {
		K = w
		goto j
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(af+4)))
	ag = *(*int32)(unsafe.Add(a, uint32(b7+aI<<2)))
	if ag == 0 {
		K = w
		goto j
	}
	aJ = ag + 20
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(ag+16))))
	if b8&1 == 0 {
		goto au
	}
	aK = aJ
av:
	K = aK + J&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ad + 12
	if K == 0 {
		goto aw
	}
	ca = *(*int32)(unsafe.Add(a, uint32(K+4)))
	ah = ca
i:
	ai = ah
	goto h
aq:
	aG = 12
	goto ar
as:
	b5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	af = b5
	goto at
au:
	b9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = b9
	goto av
aw:
	ai = 0
	goto h
L:
	m.StepsLeft = b - 1
	Fn1993(m, j, L)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		k = d
		l = L
		n = j
		o = f
		p = e
		q = 2
		goto a
	}
	goto M
N:
	m.StepsLeft = b
	return d
O:
	m.StepsLeft = b - 1
	Fn5020(m, d, 25217642)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		k = d
		l = x
		n = y
		o = z
		p = A
		q = 3
		goto a
	}
	goto P
Q:
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ci = *(*int32)(unsafe.Add(a, _consts[7]))
	N = ci
	goto T
U:
	m.StepsLeft = b - 1
	Fn4979(m, N, 25186616, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		k = N
		l = aj
		n = ak
		o = al
		p = am
		q = 4
		goto a
	}
	goto V
W:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	aL = 0
	cn = m.G1
	if cn == 2 {
		goto ax
	}
	C = B
	ao = 20
	aM = aL
ay:
	cv = m.G1
	if cv == 2 {
		goto az
	}
	ap = aL
aA:
	cC = m.G1
	cD = m.G1
	if cD != 0 {
		goto aB
	}
	S = base.B2i32(C != 10)
aC:
	if S != 0 {
		goto aD
	}
	aN = 1
aE:
	if aN != 0 {
		goto aF
	}
aG:
	cH = m.G1
	if cH == 0 {
		goto aH
	}
	aq = S
aI:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(ap == 1) != 0 {
		goto aJ
	}
aK:
	cL = m.G1
	if cL == 0 {
		goto aL
	}
aM:
	cV = m.G1
	if cV == 1 {
		k = O
		l = B
		n = P
		o = Q
		p = R
		q = 5
		goto a
	}
	goto Y
ax:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 12
	cr = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(an)))
	ct = *(*int32)(unsafe.Add(a, uint32(an)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(an)+8))
	C = cs
	ao = ct
	aM = cu
	goto ay
k:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aS
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = C
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = aR
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	goto aM
az:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 4
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	ap = cB
	goto aA
aB:
	S = aM
	goto aC
aD:
	aN = cC
	goto aE
aF:
	cE = m.G1
	aO = 0
	if base.B2i32(cE == aO)|base.B2i32(ap == aO) != 0 {
		goto aN
	}
aO:
	cG = m.G1
	if cG == 0 {
		goto aP
	}
	goto aG
aN:
	aP = 0
	m.StepsLeft = b - 1
	Fn5009(m, 25280444, aP)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		aR = S
		aS = aP
		goto k
	}
	goto aO
aP:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	m.StepsLeft = b - 1
	cI = Fn5023(m, C)
	a = m.M
	b = m.StepsLeft
	aq = cI
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5022(m, C, aq, ao)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cK = m.G1
	if cK == aQ {
		aR = aq
		aS = aQ
		goto k
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2005(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aE, aF, aG, aH, aI, A, aJ, aK, aL, aM, c, q, r, V, aN int32
	var aO, aP, aQ, aR, aS, aT, g, aU, W, aV, X, i, aW, aX, Y, Z int32
	var J, u, d, aY, B, K, L, aZ, aa, a0, a1, ab, a2, a3, ac, N int32
	var O, ad, h, j, ae, af, a4, P, a5, a6, a7, a8, a9, ba, bb, e int32
	var bc, bd, be, bf, bg, bh, bi, ag, bj, Q, ah, v, ai, aj, ak, s int32
	var C, D, E, al, bk, R, am, F, G, S, bl, bm, bn, an, ao, bo int32
	var bp, ap, bq, br, bs, bt, bu, bv, bw, bx, aq, by, bz, bA, bB, bC int32
	var ar, bD, bE, bF, bG, as, bH, bI, bJ, bK, bL, bM, bN, at, bO, bP int32
	var bQ, bR, bS, bT, bU, au, bV, bW, H, bX, av, bY, bZ, T, b0, b1 int32
	var b2, b3, b4, b5, aw, b6, b7, b8, b9, ca, ax, cb, f, cc, cd, ce int32
	var t, cf, cg, ch, ay, az, aA, ci, w, x, y, cj, ck, cl, aB, aC int32
	var aD, cm, cn, U, co, cp, cq, k, l, n, o, p, cr, cs, ct, cu int32
	var cv, cw, I, cx, cy, cz int32
	var cA int64
	_, _ = bq, cg
	z = 0
	aE = m.G1
	if aE == 2 {
		goto j
	}
	c = l0
	q = z
	r = z
	V = z
k:
	aN = m.G1
	if aN == 2 {
		goto l
	}
	g = z
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	i = V
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	J = q
	u = r
	d = i
q:
	aY = m.G1
	if aY == 0 {
		goto r
	}
	L = J
s:
	aZ = m.G1
	aa = 0
	if base.B2i32(aZ == aa)|base.B2i32(g == aa) != 0 {
		goto t
	}
u:
	a1 = m.G1
	if a1 == 0 {
		goto v
	}
	ab = L
w:
	a2 = m.G1
	a3 = m.G1
	if a3 != 0 {
		goto x
	}
	ac = c + 20
	if u&1 == 0 {
		goto y
	}
	O = ac
z:
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	h = O
	j = ad
	ae = base.B2i32(ad&-3 == 0)
A:
	if ae != 0 {
		goto B
	}
	af = 1
C:
	if af == 0 {
		t = j
		goto b
	}
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(g == 1) != 0 {
		goto D
	}
E:
	bE = m.G1
	if bE == 0 {
		goto F
	}
G:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(g == 2) != 0 {
		goto H
	}
	f = j
I:
	cc = m.G1
	if cc == 0 {
		goto J
	}
K:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 3) != 0 {
		goto L
	}
M:
	t = f
b:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(g == 4) != 0 {
		goto N
	}
O:
	ay = h
	az = t
	aA = d
P:
	ci = m.G1
	if ci == 0 {
		goto Q
	}
	w = ay
	x = az
	y = aA
d:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(g == 5) != 0 {
		goto R
	}
S:
	cl = m.G1
	if cl == 0 {
		goto T
	}
	aB = w
	aC = x
	aD = y
U:
	cm = m.G1
	if cm == 0 {
		goto V
	}
	U = c
W:
	co = m.G1
	if base.B2i32(co == 0)|base.B2i32(g == 6) != 0 {
		goto X
	}
Y:
	cq = m.G1
	if cq == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 16
	aI = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	aK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c = aJ
	q = aM
	r = aL
	V = aK
	goto k
a:
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = p
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 4
	cw = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(I))) = k
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = o
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 16
	m.StepsLeft = b
	return 0
l:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	g = aT
	goto m
n:
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	W = 0
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if aV&2048 == W {
		X = W
		goto aa
	}
f:
	X = 6
aa:
	i = X
	goto o
p:
	if i != 0 {
		ay = q
		az = r
		aA = i
		goto P
	}
	if c == 0 {
		w = q
		x = r
		y = i
		goto d
	}
	if c&3 != 0 {
		w = q
		x = r
		y = i
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if aX&31 != 12 {
		w = q
		x = r
		y = i
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Z = Y & -2
	J = Z
	u = Y
	d = Z
	goto q
r:
	B = J
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 27705236 {
		ab = B
		goto w
	}
	K = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if K != 0 {
		B = K
		goto ab
	}
	L = K
	goto s
t:
	m.StepsLeft = b - 1
	Fn5019(m, d, 27705236)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		k = c
		l = L
		n = u
		o = d
		p = 0
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	h = ab
	j = u
	ae = d
	goto A
y:
	N = *(*int32)(unsafe.Add(a, uint32(ac)))
	if N == 0 {
		aB = N
		aC = u
		aD = d
		goto U
	}
	O = N
	goto z
B:
	af = a2
	goto C
D:
	P = 0
	a5 = m.G1
	if a5 == 2 {
		goto ac
	}
	e = j
ad:
	bc = m.G1
	if bc == 2 {
		goto ae
	}
	ag = P
af:
	bj = m.G1
	if bj == 0 {
		goto ag
	}
ah:
	bp = m.G1
	ap = 0
	if base.B2i32(bp == ap)|base.B2i32(ag == ap) != 0 {
		goto ai
	}
aj:
	bs = m.G1
	if bs == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ar = 1
	bD = m.G1
	if bD == ar {
		k = c
		l = h
		n = j
		o = d
		p = ar
		goto a
	}
	goto E
ac:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	e = bb
	goto ad
ak:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + aq
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = e
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + aq
	goto g
ae:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ag = bi
	goto af
ag:
	if e == 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q&-33519616 != 0 {
		goto c
	}
	ah = 15
	v = int32(uint32(Q)>>20) & ah
	ai = int32(uint32(Q)>>16) & ah
	if v == ai {
		goto c
	}
	if v == 0 {
		goto e
	}
	aj = e + 20
	ak = e + 16
	s = P
	C = P
	D = 1
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = C + 1
	al = C + ak
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bk != 0 {
		ao = s
		goto h
	}
	if uint32(E) < uint32(s) {
		goto am
	}
	R = E
an:
	if uint32(v) <= uint32(R) {
		goto e
	}
	if uint32(D) < uint32(s) {
		goto ao
	}
	am = D
ap:
	F = aj + am<<3
	G = R
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = G + ak
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if bl != 0 {
		goto ar
	}
	an = G + 1
	if uint32(an) < uint32(v) {
		F = F + 8
		G = an
		goto aq
	}
e:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = bo&-15728641 | ai<<20
c:
	goto ah
h:
	if v != E {
		s = ao
		C = E
		D = D + 1
		goto al
	}
	goto e
am:
	R = s
	goto an
ao:
	am = s
	goto ap
ar:
	cA = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(aj+C<<3))) = cA
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(bm)
	*(*int32)(unsafe.Add(a, uint32(F))) = 10
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(bn)
	ao = G + 1
	goto h
ai:
	m.StepsLeft = b - 1
	bq = Fn7541(m, e)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto ak
	}
	goto aj
F:
	bF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bF&-3 != 0 {
		t = j
		goto b
	}
	goto G
H:
	as = 0
	bH = m.G1
	if bH == 2 {
		goto as
	}
	at = as
at:
	bO = m.G1
	if bO == 2 {
		goto au
	}
	au = as
av:
	bV = m.G1
	if bV == 0 {
		goto aw
	}
	H = at
ax:
	bX = m.G1
	av = 0
	if base.B2i32(bX == av)|base.B2i32(au == av) != 0 {
		goto ay
	}
	T = H
az:
	b0 = m.G1
	if b0 == 0 {
		goto aA
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cb = m.G1
	if cb == 1 {
		k = c
		l = h
		n = j
		o = d
		p = 2
		goto a
	}
	f = ax
	goto I
as:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	at = bN
	goto at
aB:
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = 0
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aw = 4
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + aw
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = H
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + aw
	ax = 0
	goto i
au:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	au = bU
	goto av
aw:
	bW = *(*int32)(unsafe.Add(a, _consts[28]))
	H = bW
	goto ax
ay:
	m.StepsLeft = b - 1
	bY = Fn5542(m, H, 8, 40)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		goto aB
	}
	T = bY
	goto az
aA:
	*(*int64)(unsafe.Add(a, uint32(T+12))) = 2
	ax = T
	goto i
J:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	if f == 0 {
		t = f
		goto b
	}
	if f&3 != 0 {
		t = f
		goto b
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn5546(m, c, f)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		k = c
		l = h
		n = f
		o = d
		p = 3
		goto a
	}
	goto M
N:
	m.StepsLeft = b - 1
	cg = Fn7541(m, c)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		k = c
		l = h
		n = t
		o = d
		p = 4
		goto a
	}
	goto O
Q:
	m.StepsLeft = b
	return c
R:
	m.StepsLeft = b - 1
	Fn5020(m, c, 25167228)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		k = c
		l = w
		n = x
		o = y
		p = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
V:
	cn = *(*int32)(unsafe.Add(a, _consts[7]))
	U = cn
	goto W
X:
	m.StepsLeft = b - 1
	Fn4979(m, U, 25186403, 0)
	a = m.M
	b = m.StepsLeft
	cp = m.G1
	if cp == 1 {
		k = U
		l = aB
		n = aC
		o = aD
		p = 6
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2117(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aq, ar, as, at, au, p, av, aw, ax, ay, az, c, d, q, V int32
	var r, aA, aB, aC, aD, aE, aF, aG, f, aH, g, aI, aJ, W, X, J int32
	var s, D, aK, E, K, L, aL, Y, aM, aN, Z, aO, aa, aP, F, N int32
	var e, t, u, aQ, ab, aR, aS, ac, aT, G, aU, aV, aW, aX, ad, aY int32
	var aZ, ae, O, af, v, a0, h, w, a1, ag, ah, ai, x, y, z, A int32
	var a2, a3, a4, P, Q, R, S, a5, a6, a7, a8, a9, ba, bb, bc, H int32
	var bd, be, bf, bg, bh, bi, bj, T, bk, aj, bl, bm, I, bn, bo, ak int32
	var bp, al, bq, am, an, br, bs, bt, bu, bv, ao, bw, bx, by, bz, bA int32
	var ap, bB, U, bC, bD, bE, i, j, k, l, n, o, bF, bG, bH, bI int32
	var bJ, bK, B, bL, bM, bN int32
	_ = a1
	C = 0
	aq = m.G1
	if aq == 2 {
		goto e
	}
	c = l0
	d = l1
	q = C
	V = C
	r = C
f:
	aA = m.G1
	if aA == 2 {
		goto g
	}
	f = C
h:
	aH = m.G1
	if aH != 0 {
		goto i
	}
	g = base.B2i32(c == 0)
j:
	aI = m.G1
	if aI == 0 {
		goto k
	}
	J = q
	s = g
	D = r
l:
	aK = m.G1
	if aK == 0 {
		goto m
	}
	L = J
n:
	aL = m.G1
	Y = 0
	if base.B2i32(aL == Y)|base.B2i32(f == Y) != 0 {
		goto o
	}
p:
	aN = m.G1
	if aN == 0 {
		goto q
	}
	Z = L
r:
	aO = m.G1
	if aO == 0 {
		goto s
	}
	e = Z
	t = s
	u = D
t:
	aQ = m.G1
	if aQ|t == 0 {
		goto u
	}
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	G = t
w:
	aU = m.G1
	if aU == 0 {
		goto x
	}
y:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	ad = d
A:
	aY = m.G1
	if aY == 0 {
		goto B
	}
	ae = u
C:
	O = ad
	af = G
	v = ae
D:
	a0 = m.G1
	if a0 == 0 {
		goto E
	}
	x = O
	y = e
	z = af
	A = v
b:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
	P = x
	Q = y
	R = z
	S = A
I:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
	U = c
K:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	bE = m.G1
	if bE == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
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
	c = av
	d = az
	q = aw
	V = ax
	r = ay
	goto f
a:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = o
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(B))) = i
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
	m.StepsLeft = b
	return 0
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 4
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	f = aG
	goto h
i:
	g = V
	goto j
k:
	if g != 0 {
		x = d
		y = q
		z = g
		A = r
		goto b
	}
	if c&3 != 0 {
		x = d
		y = q
		z = g
		A = r
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ&31 != 12 {
		x = d
		y = q
		z = g
		A = r
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = W & -2
	J = X
	s = X
	D = W
	goto l
m:
	E = J
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 27705492 {
		Z = E
		goto r
	}
	K = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if K != 0 {
		E = K
		goto O
	}
	L = K
	goto n
o:
	m.StepsLeft = b - 1
	Fn5019(m, s, 27705492)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		i = c
		j = d
		k = L
		l = s
		n = D
		o = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	aa = c + 20
	if D&1 == 0 {
		goto P
	}
	F = aa
Q:
	N = *(*int32)(unsafe.Add(a, uint32(F)))
	if N == 0 {
		P = d
		Q = F
		R = s
		S = N
		goto I
	}
	e = F
	t = base.B2i32(d&1 == 0)
	u = N
	goto t
P:
	aP = *(*int32)(unsafe.Add(a, uint32(aa)))
	F = aP
	goto Q
u:
	ab = d >> 1
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ab
	O = ab
	af = t
	v = u
	goto D
v:
	m.StepsLeft = b - 1
	aS = Fn7346(m, d)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aT = m.G1
	if aT == ac {
		i = c
		j = d
		k = e
		l = t
		n = u
		o = ac
		goto a
	}
	G = aS
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = G
	goto y
z:
	m.StepsLeft = b - 1
	aW = Fn7346(m, d)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		i = c
		j = d
		k = e
		l = G
		n = u
		o = 2
		goto a
	}
	ad = aW
	goto A
B:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = aZ
	goto C
E:
	if O != 0 {
		goto R
	}
	h = -1
S:
	w = 0
	a1 = base.B2i32(w < h)
	if w < h {
		goto T
	}
	ag = w
U:
	*(*int32)(unsafe.Add(a, uint32(v)+404)) = ag
	if w < h {
		goto V
	}
	ah = 0
W:
	*(*int32)(unsafe.Add(a, uint32(v)+396)) = ah
	if w < h {
		goto X
	}
	ai = 0
Y:
	*(*int32)(unsafe.Add(a, uint32(v)+400)) = ai
	m.StepsLeft = b
	return c
R:
	h = 1000
	goto S
T:
	ag = h
	goto U
V:
	ah = 1332
	goto W
X:
	ai = e
	goto Y
F:
	m.StepsLeft = b - 1
	Fn5020(m, c, 25263425)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		i = c
		j = x
		k = y
		l = z
		n = A
		o = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a6 = m.G1
	if a6 == 2 {
		goto Z
	}
	H = 25228797
aa:
	bd = m.G1
	if bd == 2 {
		goto ab
	}
	T = 0
ac:
	bk = m.G1
	aj = 0
	if base.B2i32(bk == aj)|base.B2i32(T == aj) != 0 {
		goto ad
	}
	I = H
ae:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(T == 1) != 0 {
		goto af
	}
	al = I
ag:
	bq = m.G1
	if bq == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bB = m.G1
	if bB == 1 {
		i = c
		j = P
		k = Q
		l = R
		n = S
		o = 4
		goto a
	}
	U = ap
	goto K
Z:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	H = bc
	goto aa
d:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = an
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	ao = 4
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + ao
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = am
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA + ao
	ap = 0
	goto c
ab:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	T = bj
	goto ac
ad:
	m.StepsLeft = b - 1
	bl = Fn9438(m, H)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		am = H
		an = 0
		goto d
	}
	I = bl
	goto ae
af:
	m.StepsLeft = b - 1
	bo = Fn10504(m, I)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bp = m.G1
	if bp == ak {
		am = I
		an = ak
		goto d
	}
	al = bo
	goto ag
ah:
	ap = al
	goto c
L:
	m.StepsLeft = b - 1
	Fn4979(m, U, 25263313, 0)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		i = U
		j = P
		k = Q
		l = R
		n = S
		o = 5
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2256(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, J, K, L, N, O, e, P, Q, R, S, T, U, f, k, l int32
	var w, x, y, V, W, X, Y, Z, aa, ab, i, ac, ad, z, A, n int32
	var d, o, ae, B, b, C, af, ag, ah, ai, aj, ak, al, am, D, an int32
	var ao, ap, aq, p, ar, as, q, at, au, E, av, u, aw, ax, ay, az int32
	var aA, F, G, H, aB, aC, r, aD, aE, j, aF, aG, v, aH, aI, aJ int32
	var I, aK, s, t, aL, aM, aN, aO, aP, aQ, g, aR, aS, aT int32
	_, _ = ax, az
	h = 0
	J = m.G1
	if J == 2 {
		goto d
	}
	f = l0
	k = l1
	l = l2
	w = h
	x = h
	y = h
e:
	V = m.G1
	if V == 2 {
		goto f
	}
	i = h
g:
	ac = m.G1
	if ac == 0 {
		goto h
	}
	n = w
	d = x
	o = y
i:
	ae = m.G1
	if ae == 0 {
		goto j
	}
	b = n
	C = h
k:
	af = m.G1
	if af == 0 {
		goto l
	}
m:
	am = m.G1
	D = 0
	if base.B2i32(am == D)|base.B2i32(i == D) != 0 {
		goto n
	}
o:
	ao = m.G1
	if ao == 0 {
		j = b
		goto a
	}
c:
	ap = m.G1
	if ap == 0 {
		goto p
	}
	p = b
q:
	ar = m.G1
	if ar == 0 {
		goto r
	}
	q = p
s:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(i == 1) != 0 {
		goto t
	}
	u = q
u:
	aw = m.G1
	if aw == 0 {
		goto v
	}
	G = u
w:
	H = G
x:
	aB = m.G1
	if aB == 0 {
		goto y
	}
	r = H
z:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(i == 2) != 0 {
		goto A
	}
B:
	j = r
a:
	aF = m.G1
	if aF == 0 {
		goto C
	}
	v = j
D:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(i == 3) != 0 {
		goto E
	}
	I = k
F:
	aK = m.G1
	if aK == 0 {
		goto G
	}
H:
	m.StepsLeft = c
	return
d:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 24
	O = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(e)+16))
	U = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f = P
	k = Q
	l = R
	w = S
	x = T
	y = U
	goto e
b:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = t
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = o
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 24
	m.StepsLeft = c
	return
f:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	i = ab
	goto g
h:
	ad = m.G0
	z = ad - 16
	m.G0 = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+124))
	n = base.B2i32(A == 0)
	d = A
	o = z
	goto i
j:
	if n != 0 {
		j = n
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	b = B
	C = base.B2i32(B == 0)
	goto k
l:
	if C != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+380))
	if uint32(ag) <= uint32(d) {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+372))
	if uint32(ah) <= uint32(d) {
		goto J
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if !(uint32(d) < uint32(aj)) {
		ak = *(*int32)(unsafe.Add(a, uint32(b)+360))
		*(*int32)(unsafe.Add(a, uint32(d))) = ak
		*(*int32)(unsafe.Add(a, uint32(b)+360)) = d
		j = b
		goto a
	}
I:
	al = *(*int32)(unsafe.Add(a, uint32(b)+552))
	if al == 0 {
		goto c
	}
	goto m
J:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+368))
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d
	j = b
	goto a
n:
	m.StepsLeft = c - 1
	Fn2185(m, b, d)
	a = m.M
	c = m.StepsLeft
	an = m.G1
	if an == 1 {
		s = b
		t = 0
		goto b
	}
	goto o
p:
	aq = *(*int32)(unsafe.Add(a, _consts[29]))
	p = base.B2i32(aq == 0)
	goto q
r:
	if p != 0 {
		H = p
		goto x
	}
	as = *(*int32)(unsafe.Add(a, _consts[30]))
	q = as
	goto s
t:
	m.StepsLeft = c - 1
	au = m.T0[q].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c = m.StepsLeft
	E = 1
	av = m.G1
	if av == E {
		s = q
		t = E
		goto b
	}
	u = au
	goto u
v:
	ax = 28479688
	ay = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = ay - u
	az = 28479724
	aA = *(*int32)(unsafe.Add(a, _consts[32]))
	F = aA - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = F
	G = F
	goto w
y:
	aC = *(*int32)(unsafe.Add(a, _consts[33]))
	r = aC
	goto z
A:
	m.StepsLeft = c - 1
	m.T0[r].(func(*base.Module, int32))(m, d)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		s = r
		t = 2
		goto b
	}
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	v = aG
	goto D
E:
	m.StepsLeft = c - 1
	aI = Fn2272(m, v, k, l)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		s = v
		t = 3
		goto b
	}
	I = aI
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(f)+124)) = I
	m.G0 = o + 16
	goto H
}
func Fn2272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ap, aq, ar, as, at, i, au, av, aw, ax, ay, c, o, p, Q int32
	var R, az, aA, aB, aC, aD, aE, aF, q, aG, aH, e, aI, aJ, f, A int32
	var aK, S, aL, aM, T, r, h, aN, aO, B, U, aP, aQ, V, j, aR int32
	var C, aS, aT, aU, aV, aW, s, aX, aY, aZ, d, W, X, a0, a1, a2 int32
	var a3, a4, a5, a6, t, a7, Y, k, u, a8, Z, a9, aa, ba, bb, D int32
	var bc, E, bd, be, ab, bf, ac, g, bg, bh, bi, ad, bj, bk, bl, bm int32
	var bn, ae, af, bo, bp, bq, F, G, br, bs, bt, bu, bv, bw, v, bx int32
	var by, bz, H, ag, bA, I, bB, w, x, bC, bD, ah, ai, J, bE, bF int32
	var K, bG, bH, bI, bJ, bK, aj, bL, ak, L, bM, bN, bO, al, am, l int32
	var bP, an, bQ, N, O, P, bR, bS, bT, bU, bV, bW, n, bX, bY, bZ int32
	var b0, ao, b1, y int64
	z = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	c = l0
	o = l1
	p = l2
	Q = z
	R = z
g:
	az = m.G1
	if az == 2 {
		goto h
	}
	q = z
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	f = Q
	A = R
k:
	aK = m.G1
	S = 0
	if base.B2i32(aK == S)|base.B2i32(q == S) != 0 {
		goto l
	}
m:
	aM = m.G1
	if aM == 0 {
		goto n
	}
	r = o
	h = p
o:
	aN = m.G1
	if aN == 0 {
		goto p
	}
	j = r
q:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(q == 1) != 0 {
		goto r
	}
	I = h
s:
	bB = m.G1
	if bB == 0 {
		ai = j
		J = I
		goto t
	}
	w = j
	x = I
b:
	bC = m.G1
	if bC == 0 {
		goto u
	}
	ah = x
v:
	ai = w
	J = ah
t:
	bE = m.G1
	if bE == 0 {
		goto w
	}
	K = ai
x:
	bG = m.G1
	if bG == 0 {
		goto y
	}
	L = K
z:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(q == 2) != 0 {
		goto A
	}
B:
	bO = m.G1
	if bO == 0 {
		goto C
	}
a:
	bQ = m.G1
	if bQ == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	av = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = au
	o = ay
	p = av
	Q = aw
	R = ax
	goto g
c:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = P
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = A
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 20
	m.StepsLeft = b
	return 0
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
	aH = m.G0
	e = aH - 112
	m.G0 = e
	aI = 256
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(aI)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 70
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aJ
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = e + 32
	f = e
	A = e + 8
	goto k
l:
	m.StepsLeft = b - 1
	Fn2199(m, A, o, p)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		N = o
		O = p
		P = 0
		goto c
	}
	goto m
n:
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = base.B2i32(T == 0)
	h = T
	goto o
p:
	if r != 0 {
		w = r
		x = h
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)+24))
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(h+aO))) = uint8(B)
	U = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aP = base.B2i32(U == B)
	if U == B {
		w = aP
		x = h
		goto b
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	V = aQ & 4
	if V != 0 {
		w = V
		x = h
		goto b
	}
	j = f + 8
	goto q
r:
	C = 0
	aS = m.G1
	if aS == 2 {
		goto E
	}
	d = j
	W = C
	X = C
	ao = 0
F:
	a0 = m.G1
	if a0 == 2 {
		goto G
	}
	t = C
H:
	a7 = m.G1
	if a7 == 0 {
		goto I
	}
	k = W
	u = X
	y = ao
J:
	a8 = m.G1
	if u != 0 {
		goto K
	}
	Z = 1
L:
	if Z != 0 {
		goto M
	}
	E = k
N:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(t == 1) != 0 {
		goto O
	}
	ac = E
P:
	g = ac
Q:
	bg = m.G1
	bh = m.G1
	if bh != 0 {
		goto R
	}
	if g != 0 {
		goto S
	}
	bm = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ae = base.B2i32(bn == 0)
T:
	if ae != 0 {
		goto U
	}
	af = 1
V:
	if af != 0 {
		goto W
	}
X:
	bq = m.G1
	if bq == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ag = 1
	bA = m.G1
	if bA == ag {
		N = j
		O = h
		P = ag
		goto c
	}
	I = H
	goto s
E:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 20
	aW = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	aY = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b0 = *(*int64)(unsafe.Add(a, uint32(s)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = aX
	W = aZ
	X = aY
	ao = b0
	goto F
e:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = G
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = y
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 20
	H = 0
	goto d
G:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	t = a6
	goto H
I:
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	k = Y
	u = base.B2i32(Y == 0)
	y = b1 + 1
	goto J
K:
	Z = a8
	goto L
M:
	a9 = m.G1
	aa = 0
	if base.B2i32(a9 == aa)|base.B2i32(t == aa) != 0 {
		goto Z
	}
	D = k
aa:
	bc = m.G1
	if bc == 0 {
		g = D
		goto Q
	}
	E = D
	goto N
Z:
	m.StepsLeft = b - 1
	ba = Fn2210(m, k, y)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		F = k
		G = 0
		goto e
	}
	D = ba
	goto aa
O:
	m.StepsLeft = b - 1
	be = Fn2194(m, y)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bf = m.G1
	if bf == ab {
		F = E
		G = ab
		goto e
	}
	ac = be
	goto P
R:
	ae = u
	goto T
S:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = bi + 1
	if ad != 0 {
		goto ab
	}
ac:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	bl = bk | 4
	*(*uint8)(unsafe.Add(a, uint32(d)+21)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	H = g
	goto d
ab:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, g, bj, ad)
	goto ac
U:
	af = bg
	goto V
W:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(t == 2) != 0 {
		goto ad
	}
ae:
	goto X
ad:
	m.StepsLeft = b - 1
	Fn2206(m, d)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		F = g
		G = 2
		goto e
	}
	goto ae
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
	H = g
	goto d
u:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = bD
	goto v
w:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+28)))
	K = base.B2i32(bF != 7)
	goto x
y:
	if K != 0 {
		goto a
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+83)))
	if bH != 0 {
		goto a
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if bI != 0 {
		goto a
	}
	bJ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+83)) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(c)+220))
	if 0 < bK {
		goto af
	}
ag:
	aj = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+332)) = uint16(aj)
	bL = *(*int32)(unsafe.Add(a, uint32(c)+328))
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = bL + 1
	ak = *(*int32)(unsafe.Add(a, uint32(c)+288))
	if ak == aj {
		goto a
	}
	L = ak
	goto z
af:
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 1
	goto ag
A:
	m.StepsLeft = b - 1
	Fn2254(m, L, 25167726, 0)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		N = L
		O = J
		P = 2
		goto c
	}
	goto B
C:
	al = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = 7
	am = *(*int32)(unsafe.Add(a, uint32(al)+164))
	if am == 0 {
		goto a
	}
	l = am
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 7
	bP = *(*int32)(unsafe.Add(a, uint32(l)+40))
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = bP + 1
	an = *(*int32)(unsafe.Add(a, uint32(l)+164))
	if an != 0 {
		l = an
		goto ah
	}
	goto a
D:
	m.G0 = f + 112
	m.StepsLeft = b
	return J
}
func Fn2279(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, X, Y, Z, aa, ab, e, ac, ad, ae, af, ag, ah, c, f, A int32
	var B, C, D, ai, aj, ak, al, am, an, ao, r, ap, aq, E, ar, s int32
	var n, g, k, as, F, at, au, i, av, t, aw, G, u, ax, H, I int32
	var J, K, d, v, ay, L, az, aA, aB, o, aC, aD, N, aE, w, aF int32
	var l, aG, aH, aI, aJ, p, aK, aL, O, x, aM, P, Q, R, S, aN int32
	var aO, aP, aQ, aR, aS, h, aT, aU, aV int32
	var aW, T, q, U, V, aX, y, z, W int64
	j = 0
	X = m.G1
	if X == 2 {
		goto d
	}
	c = l0
	f = l1
	A = j
	B = j
	C = j
	T = 0
	D = j
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	r = j
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	s = A
	n = B
	g = C
	q = T
	k = D
i:
	as = m.G1
	F = 0
	if base.B2i32(as == F)|base.B2i32(r == F) != 0 {
		goto j
	}
	i = n
k:
	av = m.G1
	if av != 0 {
		goto l
	}
	t = base.B2i32(i == 0)
m:
	aw = m.G1
	if aw == 0 {
		goto n
	}
	u = t
o:
	ax = m.G1
	if ax == 0 {
		goto p
	}
	I = u
	J = i
q:
	K = I
	d = J
	v = g
	U = q
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = m.G1
	if ay == 0 {
		goto s
	}
	o = K
	z = U
t:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
	w = o
v:
	aF = m.G1
	if aF == 0 {
		goto w
	}
a:
	aL = m.G1
	if aL != 0 {
		goto x
	}
	O = 0
y:
	x = O
b:
	aM = m.G1
	if aM == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 32
	ab = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aW = *(*int64)(unsafe.Add(a, uint32(e)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ac
	f = ah
	A = ad
	B = ae
	C = af
	T = aW
	D = ag
	goto e
c:
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = S
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 4
	aS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = k
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 32
	m.StepsLeft = b
	return 0
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	r = ao
	goto g
h:
	aq = *(*int32)(unsafe.Add(a, uint32(c)+104))
	E = f * 48
	ar = *(*int32)(unsafe.Add(a, uint32(c)+100))
	s = E
	n = ar
	g = aq
	q = base.I64_extend_i32_u(E)
	k = 7
	goto i
j:
	m.StepsLeft = b - 1
	at = Fn2197(m, n, q)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		P = s
		Q = n
		R = g
		W = q
		S = 0
		goto c
	}
	i = at
	goto k
l:
	t = s
	goto m
n:
	if t != 0 {
		x = k
		goto b
	}
	G = (f - g) * 48
	if G != 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = i
	u = base.B2i32(f <= g)
	goto o
A:
	base.MemoryFill(m, i+g*48, int32(0), G)
	goto B
p:
	if u != 0 {
		goto a
	}
	H = g * 48
	I = H
	J = i + H
	goto q
s:
	L = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(d+20))) = L
	az = *(*int32)(unsafe.Add(a, uint32(c)+68))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if aA != 0 {
		goto C
	}
D:
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(c)+156)))
	y = aX
E:
	*(*int64)(unsafe.Add(a, uint32(d))) = y
	aB = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(d+24))) = aB
	o = L
	z = y
	goto t
C:
	V = *(*int64)(unsafe.Add(a, uint32(c)+80))
	if 0 < V {
		y = V
		goto E
	}
	goto D
u:
	m.StepsLeft = b - 1
	aD = Fn2516(m, o)
	a = m.M
	b = m.StepsLeft
	N = 1
	aE = m.G1
	if aE == N {
		P = o
		Q = d
		R = v
		W = z
		S = N
		goto c
	}
	w = aD
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(d+28))) = 1
	*(*int32)(unsafe.Add(a, uint32(d+16))) = w
	if w == 0 {
		x = k
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+232))
	if l != 0 {
		goto F
	}
G:
	p = v + 1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = p
	aK = base.B2i32(f != p)
	if f != p {
		K = aK
		d = d + 48
		v = p
		U = z
		goto r
	}
	goto a
F:
	aG = *(*int32)(unsafe.Add(a, uint32(l)+68))
	*(*int32)(unsafe.Add(a, uint32(d+32))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l)+76))
	*(*int32)(unsafe.Add(a, uint32(d+36))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(l)+80))
	*(*int32)(unsafe.Add(a, uint32(d+40))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+112))
	*(*int32)(unsafe.Add(a, uint32(d+44))) = aJ
	goto G
x:
	O = k
	goto y
z:
	m.StepsLeft = b
	return x
}
func Fn2364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var k, J, K, L, N, O, e, P, Q, R, S, T, U, V, l, n int32
	var d, b, x, y, z, W, X, Y, Z, aa, ab, ac, i, ad, ae, A int32
	var af, w, f, o, ag, B, p, ah, q, ai, C, aj, ak, D, al, E int32
	var am, r, F, an, ao, G, ap, aq, H, ar, s, as, at, I, t, au int32
	var av, aw, j, ax, ay, az, aA, aB, aC, aD, h, aE, u, v, aF, aG int32
	var aH, aI, aJ, aK, g, aL, aM, aN int32
	var aO, aP int64
	k = 0
	J = m.G1
	if J == 2 {
		goto c
	}
	l = l0
	n = l1
	d = l2
	b = l3
	x = k
	y = k
	z = k
d:
	W = m.G1
	if W == 2 {
		goto e
	}
	i = k
f:
	ad = m.G1
	if ad == 0 {
		goto g
	}
	w = x
	f = y
	o = z
h:
	ag = m.G1
	if ag == 0 {
		goto i
	}
	p = w
j:
	ah = m.G1
	if ah == 0 {
		goto k
	}
	q = p
l:
	ai = m.G1
	C = 0
	if base.B2i32(ai == C)|base.B2i32(i == C) != 0 {
		goto m
	}
n:
	ak = m.G1
	if ak == 0 {
		h = q
		goto a
	}
	D = q
o:
	al = m.G1
	if al != 0 {
		goto p
	}
	E = d + 8
	am = *(*int32)(unsafe.Add(a, uint32(b)+24))
	r = E
	F = base.B2i32(am < E)
q:
	an = m.G1
	if F|an == 0 {
		goto r
	}
	ap = m.G1
	if base.B2i32(ap == 0)|base.B2i32(i == 1) != 0 {
		goto s
	}
	s = r
t:
	as = m.G1
	if as == 0 {
		goto u
	}
	I = s
v:
	t = I
w:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(i == 2) != 0 {
		goto x
	}
	j = t
y:
	ax = m.G1
	if ax == 0 {
		goto z
	}
A:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(i == 3) != 0 {
		goto B
	}
C:
	h = j
a:
	aE = m.G1
	if aE == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	K = m.G2
	L = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(K))) = N - 28
	O = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(O)))
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	T = *(*int32)(unsafe.Add(a, uint32(e)+20))
	U = *(*int32)(unsafe.Add(a, uint32(e)+24))
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = P
	n = V
	d = Q
	b = R
	x = S
	y = T
	z = U
	goto d
b:
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = v
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ + 4
	aK = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = o
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 28
	m.StepsLeft = c
	return 0
e:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	i = ac
	goto f
g:
	ae = m.G0
	A = ae - 16
	m.G0 = A
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(af)
	w = 7
	f = A
	o = base.B2i32(2147483390 < uint32(d))
	goto h
i:
	if o != 0 {
		h = w
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(B)+48)))
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(B)+36)))
	p = base.B2i32(uint64(base.I64_extend_i32_u(n)+base.I64_extend_i32_u(d)) <= uint64(aO*aP))
	goto j
k:
	if p != 0 {
		D = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 88161
	*(*int32)(unsafe.Add(a, uint32(f))) = 25227700
	q = 11
	goto l
m:
	m.StepsLeft = c - 1
	Fn2179(m, 11, 25302729, f)
	a = m.M
	c = m.StepsLeft
	aj = m.G1
	if aj == 1 {
		u = q
		v = 0
		goto b
	}
	goto n
p:
	r = D
	F = o
	goto q
r:
	ao = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(ao)
	G = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	t = G
	goto w
s:
	m.StepsLeft = c - 1
	aq = Fn2255(m, b, r, 0)
	a = m.M
	c = m.StepsLeft
	H = 1
	ar = m.G1
	if ar == H {
		u = r
		v = H
		goto b
	}
	s = aq
	goto t
u:
	if s != 0 {
		h = s
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = at
	goto v
x:
	m.StepsLeft = c - 1
	av = Fn2436(m, l, n, d, t, 0)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		u = t
		v = 2
		goto b
	}
	j = av
	goto y
z:
	if j == 0 {
		goto E
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+17)))
	if aA&144 == 0 {
		goto F
	}
G:
	goto A
E:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d+ay))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	az = 16
	*(*uint16)(unsafe.Add(a, uint32(b)+16)) = uint16(az)
	h = 0
	goto a
F:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aB == 0 {
		h = j
		goto a
	}
	goto G
B:
	m.StepsLeft = c - 1
	Fn2327(m, b)
	a = m.M
	c = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		u = j
		v = 3
		goto b
	}
	goto C
D:
	m.G0 = f + 16
	m.StepsLeft = c
	return h
}
func Fn2505(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, ad, ae, af, ag, ah, r, ai, aj, ak, al, am, g, c, K, D int32
	var z, an, ao, ap, aq, ar, as, at, h, au, av, s, aw, L, ax, N int32
	var ay, az, A, aA, O, E, aB, e, aC, aD, P, aE, d, aF, t, aG int32
	var Q, B, aH, R, aI, aJ, S, aK, T, U, F, f, aL, aM, aN, G int32
	var H, aO, V, aP, aQ, W, i, aR, aS, aT, aU, C, aV, I, aW, J int32
	var aX, X, Y, Z, aa, u, v, j, w, aY, aZ, a0, ab, ac, a1, k int32
	var l, n, o, p, q, a2, a3, a4, a5, a6, a7, x, a8, a9, ba int32
	y = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	g = l0
	c = l1
	K = y
	D = y
	z = y
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	h = y
f:
	au = m.G1
	if au == 0 {
		goto g
	}
	s = K
h:
	aw = m.G1
	if s != 0 {
		goto i
	}
	L = 1
j:
	if L != 0 {
		goto k
	}
	E = s
l:
	aB = m.G1
	if aB != 0 {
		goto m
	}
	e = 7
n:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(h == 1) != 0 {
		goto o
	}
	d = E
p:
	aF = m.G1
	if aF != 0 {
		goto q
	}
	t = base.B2i32(d == 0)
r:
	aG = m.G1
	if aG == 0 {
		goto s
	}
	B = g
t:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(h == 2) != 0 {
		goto u
	}
	S = B
v:
	aK = m.G1
	if aK == 0 {
		goto w
	}
	F = S
	f = t
x:
	aL = m.G1
	if aL == 0 {
		goto y
	}
	H = F
z:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(h == 3) != 0 {
		goto A
	}
	W = H
B:
	i = W
C:
	aR = m.G1
	if i|aR == 0 {
		u = i
		v = c
		j = e
		w = f
		goto b
	}
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(h == 4) != 0 {
		goto D
	}
	C = e
E:
	aV = m.G1
	if aV == 0 {
		goto F
	}
	Y = i
	Z = c
	aa = C
G:
	u = Y
	v = Z
	j = aa
	w = f
b:
	aY = m.G1
	if base.B2i32(aY == 0)|base.B2i32(h == 5) != 0 {
		goto H
	}
I:
	a0 = m.G1
	if a0 != 0 {
		goto J
	}
	ab = j & 255
K:
	ac = ab
L:
	a1 = m.G1
	if a1 == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 20
	ah = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	aj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+12))
	al = *(*int32)(unsafe.Add(a, uint32(r)+16))
	am = *(*int32)(unsafe.Add(a, uint32(r)+4))
	g = ai
	c = am
	K = aj
	D = ak
	z = al
	goto d
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = q
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(x))) = k
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = p
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 20
	m.StepsLeft = b
	return 0
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	h = at
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	av = *(*int32)(unsafe.Add(a, _consts[34]))
	s = av
	goto h
i:
	L = aw
	goto j
k:
	ax = m.G1
	N = 0
	if base.B2i32(ax == N)|base.B2i32(h == N) != 0 {
		goto N
	}
	A = s
O:
	aA = m.G1
	if A != 0 {
		goto P
	}
	O = 1
Q:
	if O == 0 {
		ac = A
		goto L
	}
	E = A
	goto l
N:
	m.StepsLeft = b - 1
	ay = Fn2190(m)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		k = g
		l = c
		n = s
		o = D
		p = z
		q = 0
		goto a
	}
	A = ay
	goto O
P:
	O = aA
	goto Q
m:
	e = D
	goto n
o:
	m.StepsLeft = b - 1
	aD = Fn2271(m, 0)
	a = m.M
	b = m.StepsLeft
	P = 1
	aE = m.G1
	if aE == P {
		k = g
		l = c
		n = E
		o = e
		p = z
		q = P
		goto a
	}
	d = aD
	goto p
q:
	t = z
	goto r
s:
	if t != 0 {
		u = g
		v = c
		j = e
		w = t
		goto b
	}
	if g != 0 {
		goto R
	}
	Q = 27708128
S:
	B = Q
	goto t
R:
	Q = g
	goto S
u:
	R = 2
	m.StepsLeft = b - 1
	aI = Fn2258(m, d, B, -1, R, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		k = B
		l = c
		n = d
		o = e
		p = t
		q = R
		goto a
	}
	S = aI
	goto v
w:
	T = int32(*(*uint16)(unsafe.Add(a, uint32(d)+16)))
	U = 514
	F = T
	f = base.B2i32(T&U != U)
	goto x
y:
	if f != 0 {
		goto T
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(d)+18)))
	if aM == 1 {
		aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
		i = aN
		goto C
	}
T:
	G = F & 1
	if G != 0 {
		u = G
		v = c
		j = e
		w = f
		goto b
	}
	H = G
	goto z
A:
	V = 1
	m.StepsLeft = b - 1
	aP = Fn2203(m, d, V)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == V {
		k = H
		l = c
		n = d
		o = e
		p = f
		q = 3
		goto a
	}
	W = aP
	goto B
D:
	m.StepsLeft = b - 1
	aT = Fn2494(m, i, c, 6, 0)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		k = i
		l = c
		n = d
		o = e
		p = f
		q = 4
		goto a
	}
	C = aT
	goto E
F:
	if C != 0 {
		u = i
		v = c
		j = C
		w = f
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	aW = *(*int32)(unsafe.Add(a, uint32(I)+16))
	J = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(J)+78)))
	if aX&1 == 0 {
		goto U
	}
V:
	Y = J
	Z = I
	aa = 0
	goto G
U:
	X = 2
	*(*uint8)(unsafe.Add(a, uint32(J)+77)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(I)+80)) = uint8(X)
	goto V
H:
	m.StepsLeft = b - 1
	Fn2322(m, d)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		k = u
		l = v
		n = d
		o = j
		p = w
		q = 5
		goto a
	}
	goto I
J:
	ab = d
	goto K
M:
	m.StepsLeft = b
	return ac
}
func Fn2524(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var q, r, s, t, u, v, w, x, f, g, ab, d, e, ac, ad, D int32
	var E, c, ae, j, af, k, ag, F, l, ah, y, h, G, H, I, J int32
	var z, K, L, N, A, O, P, ai, i, Q, R, n, B, S, o, C int32
	var T, U, V, aj, W, p, X, ak, al, Y, Z, am, an, aa int32
	q = 0
	if l0 == q {
		goto g
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if r == 0 {
		goto h
	}
	if r&223 != 83 {
		goto i
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if s == 0 {
		goto j
	}
	if s&223 != 81 {
		goto k
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if t == 0 {
		goto l
	}
	if t&223 != 76 {
		goto m
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if u == 0 {
		goto n
	}
	if u&223 != 73 {
		goto o
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if v == 0 {
		goto p
	}
	if v&223 != 84 {
		goto q
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if w == 0 {
		goto r
	}
	if w&223 != 69 {
		goto s
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if x == 0 {
		goto t
	}
	if x == 95 {
		E = 7
		goto u
	}
	f = x + 27705872
	g = 25302668
b:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	d = g
	e = ab
a:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[35]))))
	if e == ad {
		goto v
	}
	D = 0
w:
	E = D
u:
	c = E + l0
	if c&3 == 0 {
		h = c
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ae == 0 {
		goto x
	}
	j = c + 1
	if j&3 == 0 {
		h = j
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if af == 0 {
		i = j
		goto d
	}
	k = c + 2
	if k&3 == 0 {
		h = k
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if ag == 0 {
		i = k
		goto d
	}
	F = 3
	l = c + F
	if l&F == 0 {
		h = l
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ah == 0 {
		i = l
		goto d
	}
	y = c + 4
	if y&3 != 0 {
		i = y
		goto d
	}
	h = y
c:
	G = h - 5
	H = h - 4
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = 4
	J = G + I
	z = H + I
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	L = -2139062144
	if (16843008-K|K)&L == L {
		G = J
		H = z
		goto y
	}
	N = J
	A = z
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = 1
	P = N + O
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ai != 0 {
		N = P
		A = A + O
		goto z
	}
	i = P
d:
	Q = i - c
A:
	R = c
	n = Q & 1073741823
B:
	B = q
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l0 == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[36])))
	if n == 0 {
		goto f
	}
	o = S
	C = R
	T = n + 1
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if U != 0 {
		goto E
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[35]))))
	Y = 0
	Z = al
F:
	if Y != Z {
		goto e
	}
f:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n+S))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[37]))))
	if an&70 != 0 {
		goto e
	}
	m.StepsLeft = b
	return 1
g:
	R = q
	n = 0
	goto B
h:
	d = 25302662
	e = 0
	goto a
i:
	f = r + 27705872
	g = 25302662
	goto b
j:
	d = 25302663
	e = 0
	goto a
k:
	f = s + 27705872
	g = 25302663
	goto b
l:
	d = 25302664
	e = 0
	goto a
m:
	f = t + 27705872
	g = 25302664
	goto b
n:
	d = 25302665
	e = 0
	goto a
o:
	f = u + 27705872
	g = 25302665
	goto b
p:
	d = 25302666
	e = 0
	goto a
q:
	f = v + 27705872
	g = 25302666
	goto b
r:
	d = 25302667
	e = 0
	goto a
s:
	f = w + 27705872
	g = 25302667
	goto b
t:
	d = 25302668
	e = 0
	goto a
v:
	D = 7
	goto w
x:
	Q = 0
	goto A
G:
	m.StepsLeft = b
	return 0
e:
	aa = B + 1
	if aa != 42 {
		B = aa
		goto C
	}
	goto G
E:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[35]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[35]))))
	if V != W {
		Y = V
		Z = W
		goto F
	}
	p = 1
	X = T - p
	if uint32(p) < uint32(X) {
		o = o + p
		C = C + p
		T = X
		goto D
	}
	goto f
	goto f
}
func Fn2527(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, K, L, N, O, P, u, Q, R, S, c, k, D, T, U, V int32
	var W, X, Y, Z, e, aa, ab, i, ac, E, ad, ae, af, F, ag, v int32
	var ah, ai, w, aj, ak, l, al, G, am, n, j, an, o, x, d, ao int32
	var ap, aq, p, y, ar, q, as, at, r, au, av, aw, z, ax, ay, az int32
	var aA, aB, H, I, J, aC, aD, s, aE, aF, A, B, aG, aH, aI, f int32
	var g, h, aJ, aK, aL, aM, aN, aO, C, aP, aQ, aR int32
	_, _ = ay, aA
	t = 0
	K = m.G1
	if K == 2 {
		goto d
	}
	c = l0
	k = t
	D = t
e:
	T = m.G1
	if T == 2 {
		goto f
	}
	e = t
g:
	aa = m.G1
	if aa == 0 {
		goto h
	}
	i = D
i:
	ac = m.G1
	E = 0
	if base.B2i32(ac == E)|base.B2i32(e == E) != 0 {
		goto j
	}
k:
	ae = m.G1
	if base.B2i32(ae == 0)|base.B2i32(e == 1) != 0 {
		goto l
	}
	v = k
m:
	ah = m.G1
	if ah == 0 {
		goto n
	}
	w = i
o:
	aj = m.G1
	if aj == 0 {
		goto p
	}
	x = v
	d = w
q:
	ao = m.G1
	if base.B2i32(ao == 0)|base.B2i32(e == 2) != 0 {
		goto r
	}
s:
	aq = m.G1
	if aq == 0 {
		goto t
	}
	q = x
u:
	as = m.G1
	if as == 0 {
		goto v
	}
	r = q
w:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(e == 3) != 0 {
		goto x
	}
	z = r
y:
	ax = m.G1
	if ax == 0 {
		goto z
	}
	I = z
A:
	J = I
B:
	aC = m.G1
	if aC == 0 {
		goto C
	}
	s = J
D:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 4) != 0 {
		goto E
	}
F:
	A = s
	B = d
b:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(e == 5) != 0 {
		goto G
	}
H:
	aI = m.G1
	if aI == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = m.G2
	N = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(L))) = O - 12
	P = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	R = *(*int32)(unsafe.Add(a, uint32(u)+8))
	S = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c = Q
	k = S
	D = R
	goto e
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = h
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(C))) = c
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = g
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 12
	m.StepsLeft = b
	return 0
f:
	U = m.G2
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(U))) = W - 4
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	e = Z
	goto g
h:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = ab
	goto i
j:
	m.StepsLeft = b - 1
	Fn2226(m, c)
	a = m.M
	b = m.StepsLeft
	ad = m.G1
	if ad == 1 {
		f = k
		g = i
		h = 0
		goto a
	}
	goto k
l:
	m.StepsLeft = b - 1
	af = Fn2528(m, c, 0)
	a = m.M
	b = m.StepsLeft
	F = 1
	ag = m.G1
	if ag == F {
		f = k
		g = i
		h = F
		goto a
	}
	v = af
	goto m
n:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+24))
	w = ai
	goto o
p:
	if w == 0 {
		goto J
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if al < 0 {
		n = l
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	G = *(*int32)(unsafe.Add(a, uint32(c)+28))
	am = *(*int32)(unsafe.Add(a, uint32(l)+32))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	j = l
K:
	an = *(*int32)(unsafe.Add(a, uint32(j)+36))
	o = an - 1
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = o
	if o != 0 {
		A = o
		B = j
		goto b
	}
	x = o
	d = j
	goto q
c:
	if n == 0 {
		A = v
		B = n
		goto b
	}
	j = n
	goto K
J:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = ak
	goto c
r:
	m.StepsLeft = b - 1
	Fn2529(m, c)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		f = x
		g = d
		h = 2
		goto a
	}
	goto s
t:
	p = *(*int32)(unsafe.Add(a, uint32(d)+44))
	y = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if y != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = p
M:
	if p != 0 {
		goto N
	}
O:
	ar = *(*int32)(unsafe.Add(a, _consts[29]))
	q = base.B2i32(ar == 0)
	goto u
L:
	*(*int32)(unsafe.Add(a, uint32(y)+44)) = p
	goto M
N:
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = y
	goto O
v:
	if q != 0 {
		J = q
		goto B
	}
	at = *(*int32)(unsafe.Add(a, _consts[30]))
	r = at
	goto w
x:
	m.StepsLeft = b - 1
	av = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		f = r
		g = d
		h = 3
		goto a
	}
	z = av
	goto y
z:
	ay = 28479688
	az = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = az - z
	aA = 28479724
	aB = *(*int32)(unsafe.Add(a, _consts[32]))
	H = aB - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = H
	I = H
	goto A
C:
	aD = *(*int32)(unsafe.Add(a, _consts[33]))
	s = aD
	goto D
E:
	m.StepsLeft = b - 1
	m.T0[s].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		f = s
		g = d
		h = 4
		goto a
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn2530(m, c)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		f = A
		g = B
		h = 5
		goto a
	}
	goto H
I:
	m.StepsLeft = b
	return 0
}
func Fn2724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var i, ac, ad, ae, af, ag, e, ah, ai, aj, ak, al, am, an, ao, j int32
	var h, u, l, b, C, D, E, ap, aq, ar, as, at, au, av, v, aw int32
	var ax, F, G, ay, n, d, g, H, az, I, aA, o, aB, J, aC, aD int32
	var K, aE, aF, L, w, p, aG, aH, q, N, k, O, aI, aJ, x, aK int32
	var r, P, aL, Q, R, S, aM, s, T, y, aN, z, aO, A, aP, aQ int32
	var U, aR, B, aS, V, aT, aU, W, t, aV, X, Y, Z, aa, ab, aW int32
	var aX, aY, aZ, a0, a1, f, a2, a3, a4 int32
	i = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	j = l0
	h = l1
	u = l2
	l = l3
	b = l4
	C = i
	D = i
	E = i
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	v = i
f:
	aw = m.G1
	if aw != 0 {
		goto g
	}
	ax = m.G0
	F = ax - 16
	m.G0 = F
	G = 1
	ay = *(*int32)(unsafe.Add(a, uint32(j)+4))
	n = G
	d = ay
	g = F
	H = base.B2i32(uint32(G) < uint32(h))
h:
	az = m.G1
	I = 0
	if H&base.B2i32(az == I) == I {
		goto i
	}
	w = j
	p = h
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	s = w
	T = l
	y = n
l:
	aN = m.G1
	if aN == 0 {
		goto m
	}
	A = s
n:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(v == 1) != 0 {
		goto o
	}
	B = A
p:
	aS = m.G1
	if aS == 0 {
		t = B
		goto a
	}
	V = B
q:
	aT = m.G1
	if aT == 0 {
		goto r
	}
	W = V
s:
	t = W
a:
	aV = m.G1
	if aV == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 32
	ag = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = *(*int32)(unsafe.Add(a, uint32(e)+20))
	an = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+28))
	j = ah
	h = ai
	u = aj
	l = ak
	b = al
	C = ao
	D = am
	E = an
	goto d
b:
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = ab
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 4
	a1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aa
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 32
	m.StepsLeft = c
	return 0
e:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	v = av
	goto f
g:
	n = C
	d = D
	g = E
	H = i
	goto h
i:
	aA = m.G1
	if aA == 0 {
		goto u
	}
	o = j
v:
	aB = m.G1
	J = 0
	if base.B2i32(aB == J)|base.B2i32(v == J) != 0 {
		goto w
	}
x:
	aD = m.G1
	if aD == 0 {
		t = o
		goto a
	}
	K = o
y:
	aE = m.G1
	if aE != 0 {
		goto z
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+48))
	L = base.B2i32(aF != 0)
A:
	w = K
	p = L
	goto j
u:
	if h != 0 {
		K = j
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 25337003
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 78884
	*(*int32)(unsafe.Add(a, uint32(g))) = 25227700
	o = 11
	goto v
w:
	m.StepsLeft = c - 1
	Fn2179(m, 11, 25302729, g)
	a = m.M
	c = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		X = o
		Y = h
		Z = l
		aa = n
		ab = 0
		goto b
	}
	goto x
z:
	L = h
	goto A
k:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	aH = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(q)
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N != 0 {
		goto B
	}
	Q = q
	R = n
	S = q
C:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aM)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	s = base.B2i32(u == 0)
	T = Q
	y = R
	goto l
B:
	k = N
	O = q
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)+64))
	if p == aI {
		goto E
	}
	r = O
F:
	P = *(*int32)(unsafe.Add(a, uint32(k)+24))
	if P != 0 {
		k = P
		O = r
		goto D
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = r
	R = r | 1
	S = aL
	goto C
E:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	x = 32
	aK = aJ | x
	*(*uint8)(unsafe.Add(a, uint32(k)+1)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(x)
	r = x
	goto F
m:
	if s != 0 {
		V = s
		goto q
	}
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(y)
	aO = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if aO != 0 {
		t = z
		goto a
	}
	A = z
	goto n
o:
	m.StepsLeft = c - 1
	aQ = Fn2725(m, d)
	a = m.M
	c = m.StepsLeft
	U = 1
	aR = m.G1
	if aR == U {
		X = A
		Y = p
		Z = T
		aa = y
		ab = U
		goto b
	}
	B = aQ
	goto p
r:
	aU = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(aU)
	W = 0
	goto s
t:
	m.G0 = g + 16
	m.StepsLeft = c
	return t
}
func Fn3004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, a4, a5, a6, a7, a8, j, a9, ba, bb, bc, bd, be, bf, k, p int32
	var l, q, au, av, aw, bg, bh, bi, bj, bk, bl, bm, A, bn, ax, bo int32
	var d, B, e, bp, bq, ay, az, aA, C, D, E, br, bs, F, bt, aB int32
	var bu, bv, bw, aC, aD, S, bx, G, H, n, I, T, by, aE, bz, aF int32
	var aG, J, t, h, r, aH, bA, aI, bB, K, L, bC, bD, N, bE, U int32
	var bF, bG, bH, bI, bJ, u, bK, bL, bM, bN, f, c, v, aJ, bO, bP int32
	var bQ, bR, bS, bT, bU, O, bV, aK, bW, i, aL, bX, bY, bZ, b0, b1 int32
	var aM, b2, b3, s, b4, aN, b5, aO, b6, b7, b8, P, aP, b9, ca, cb int32
	var V, W, cc, aQ, w, cd, aR, X, Y, Z, aa, ce, cf, cg, ch, ci int32
	var cj, x, ck, cl, cm, ab, aS, cn, ac, co, aT, cp, ad, ae, af, ag int32
	var aU, aV, aW, cq, cr, cs, Q, ct, aX, cu, cv, cw, cx, cy, ah, cz int32
	var cA, cB, R, y, ai, cC, cD, cE, cF, cG, cH, cI, aj, cJ, aY, cK int32
	var cL, g, cM, cN, aZ, cO, cP, cQ, cR, a0, a1, cS, cT, cU, cV, cW int32
	var cX, ak, cY, cZ, c0, al, c1, a2, c2, am, an, ao, ap, aq, ar, as int32
	var c3, c4, c5, c6, c7, c8, o, c9, da, db int32
	var dc, a3, at int64
	z = 0
	a4 = m.G1
	if a4 == 2 {
		goto j
	}
	k = l0
	p = l1
	l = l2
	q = l3
	au = z
	av = z
	aw = z
k:
	bg = m.G1
	if bg == 2 {
		goto l
	}
	A = z
m:
	bn = m.G1
	if bn == 0 {
		goto n
	}
	d = au
	B = av
	e = aw
o:
	bp = m.G1
	if bp == 0 {
		goto p
	}
	C = p
	D = d
	E = B
q:
	br = m.G1
	if br == 0 {
		goto r
	}
	F = k
s:
	bt = m.G1
	aB = 0
	if base.B2i32(bt == aB)|base.B2i32(A == aB) != 0 {
		goto t
	}
u:
	bv = m.G1
	if bv == 0 {
		goto v
	}
	aC = e
w:
	aD = F
	S = aC
x:
	bx = m.G1
	if bx == 0 {
		goto y
	}
	G = aD
	H = C
	n = D
	I = E
	T = S
f:
	by = m.G1
	if by == 0 {
		goto z
	}
	aF = I
	aG = T
A:
	J = G
	t = H
	h = n
	r = aF
	aH = aG
B:
	bA = m.G1
	if bA == 0 {
		goto C
	}
	K = l
	L = aH
D:
	bC = m.G1
	if bC == 0 {
		goto E
	}
	N = J
F:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(A == 1) != 0 {
		goto G
	}
	ac = N
H:
	co = m.G1
	if co == 0 {
		goto I
	}
	aT = ac
J:
	cp = m.G1
	if cp == 0 {
		goto K
	}
	ae = aT
	af = t
	ag = K
	aU = h
	aV = r
	aW = L
L:
	cq = m.G1
	if cq == 0 {
		goto M
	}
	Q = ae
N:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(A == 2) != 0 {
		goto O
	}
	a2 = Q
P:
	c2 = m.G1
	if c2 == 0 {
		goto Q
	}
R:
	m.StepsLeft = b
	return
j:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 28
	a8 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	ba = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+20))
	be = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+4))
	k = a9
	p = bf
	l = ba
	q = bb
	au = bc
	av = bd
	aw = be
	goto k
a:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = as
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ao
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ap
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = ar
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 28
	m.StepsLeft = b
	return
l:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 4
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	A = bm
	goto m
n:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+52))
	d = bo
	B = base.B2i32(ax == 0)
	e = ax
	goto o
p:
	if B != 0 {
		G = k
		H = p
		n = d
		I = B
		T = e
		goto f
	}
	bq = base.B2i32(d == 0)
	if d == 0 {
		G = k
		H = p
		n = d
		I = bq
		T = e
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay < e {
		J = k
		t = p
		h = d
		r = ay
		aH = e
		goto B
	}
	az = d + 8
	aA = *(*int32)(unsafe.Add(a, uint32(az+e<<4-16)))
	C = aA
	D = az
	E = base.B2i32(aA == 0)
	goto q
r:
	if E != 0 {
		aD = k
		S = e
		goto x
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	F = bs
	goto s
t:
	m.StepsLeft = b - 1
	Fn2186(m, F, C)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		am = F
		an = C
		ao = l
		ap = D
		aq = E
		ar = e
		as = 0
		goto a
	}
	goto u
v:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(l)+8)))
	aC = bw
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(D+S<<4-16))) = q
	m.StepsLeft = b
	return
z:
	aE = base.B2i32(n == 0)
	if n == 0 {
		ae = G
		af = H
		ag = l
		aU = n
		aV = I
		aW = aE
		goto L
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = bz
	aG = aE
	goto A
C:
	aI = r + 1
	*(*uint16)(unsafe.Add(a, uint32(l)+8)) = uint16(aI)
	bB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = base.B2i32(r < bB)
	L = aI
	goto D
E:
	if K != 0 {
		aT = J
		goto J
	}
	bD = *(*int32)(unsafe.Add(a, uint32(J)))
	N = bD
	goto F
G:
	U = 0
	bF = m.G1
	if bF == 2 {
		goto S
	}
	f = N
	c = h
	v = q
	aJ = U
	a3 = 0
T:
	bO = m.G1
	if bO == 2 {
		goto U
	}
	O = U
V:
	bV = m.G1
	if bV == 0 {
		goto W
	}
	i = aJ
	aL = U
X:
	bX = m.G1
	if bX == 0 {
		goto Y
	}
	at = a3
Z:
	b1 = m.G1
	aM = 0
	if base.B2i32(b1 == aM)|base.B2i32(O == aM) != 0 {
		goto aa
	}
	s = i
ab:
	b4 = m.G1
	if s != 0 {
		goto ac
	}
	aN = 1
ad:
	if aN == 0 {
		w = s
		goto ae
	}
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(O == 1) != 0 {
		goto af
	}
ag:
	b7 = m.G1
	b8 = m.G1
	if b8 != 0 {
		goto ah
	}
	P = base.B2i32(v == 0)
ai:
	if P != 0 {
		goto aj
	}
	aP = 1
ak:
	if aP != 0 {
		goto al
	}
am:
	cb = m.G1
	if cb == 0 {
		goto an
	}
	V = P
	W = s
g:
	cc = m.G1
	if cc != 0 {
		goto ao
	}
	aQ = V
ap:
	w = aQ
ae:
	cd = m.G1
	if cd == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aS = 1
	cn = m.G1
	if cn == aS {
		am = N
		an = t
		ao = K
		ap = h
		aq = r
		ar = L
		as = aS
		goto a
	}
	ac = ab
	goto H
S:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 24
	bJ = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(u)))
	bL = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dc = *(*int64)(unsafe.Add(a, uint32(u)+16))
	bN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	f = bK
	c = bN
	v = bL
	aJ = bM
	a3 = dc
	goto T
c:
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aa
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 4
	cj = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Z
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = at
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 24
	ab = 0
	goto b
U:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	O = bU
	goto V
W:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aK << 1
	bW = *(*int32)(unsafe.Add(a, uint32(f)+380))
	i = aK<<5 | 8
	aL = base.B2i32(uint32(bW) <= uint32(c))
	goto X
Y:
	if aL != 0 {
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)+372))
	if uint32(bY) <= uint32(c) {
		goto ar
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+376))
	if uint32(c) < uint32(bZ) {
		goto d
	}
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+334)))
	if uint32(i) <= uint32(b0) {
		V = c
		W = i
		goto g
	}
d:
	at = base.I64_extend_i32_u(i)
	goto Z
ar:
	if 129 <= uint32(i) {
		goto d
	}
	V = c
	W = i
	goto g
aa:
	m.StepsLeft = b - 1
	b2 = Fn2211(m, f, c, at)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		Y = c
		Z = i
		aa = 0
		goto c
	}
	s = b2
	goto ab
ac:
	aN = b4
	goto ad
af:
	m.StepsLeft = b - 1
	Fn2431(m, f, c)
	a = m.M
	b = m.StepsLeft
	aO = 1
	b6 = m.G1
	if b6 == aO {
		Y = c
		Z = s
		aa = aO
		goto c
	}
	goto ag
ah:
	P = c
	goto ai
aj:
	aP = b7
	goto ak
al:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(O == 2) != 0 {
		goto as
	}
at:
	goto am
as:
	m.StepsLeft = b - 1
	Fn2186(m, f, v)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		Y = P
		Z = s
		aa = 2
		goto c
	}
	goto at
an:
	ab = 0
	goto b
ao:
	aQ = W
	goto ap
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = aR + 1
	X = w + aR<<4
	*(*int32)(unsafe.Add(a, uint32(X+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(X+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(X+8))) = v
	ab = w
	goto b
I:
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = ac
	m.StepsLeft = b
	return
K:
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	ad = h + r<<4
	*(*int32)(unsafe.Add(a, uint32(ad+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(ad+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = q
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = h
	m.StepsLeft = b
	return
M:
	cr = 1
	*(*uint16)(unsafe.Add(a, uint32(ag)+8)) = uint16(cr)
	cs = *(*int32)(unsafe.Add(a, uint32(ae)))
	Q = cs
	goto N
O:
	aX = 0
	cu = m.G1
	if cu == 2 {
		goto au
	}
	R = Q
	y = q
	ai = aX
av:
	cC = m.G1
	if cC == 2 {
		goto aw
	}
	aj = aX
ax:
	cJ = m.G1
	aY = 0
	if base.B2i32(cJ == aY)|base.B2i32(aj == aY) != 0 {
		goto ay
	}
	g = ai
az:
	cM = m.G1
	if cM == 0 {
		goto aA
	}
aB:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(aj == 1) != 0 {
		goto aC
	}
aD:
	cP = m.G1
	if cP == 0 {
		goto aE
	}
aF:
	cQ = m.G1
	if cQ == 0 {
		goto aG
	}
h:
	cR = m.G1
	if cR == 0 {
		goto aH
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c1 = m.G1
	if c1 == 1 {
		am = Q
		an = af
		ao = ag
		ap = aU
		aq = aV
		ar = aW
		as = 2
		goto a
	}
	a2 = al
	goto P
au:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 12
	cy = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(ah)))
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	R = cz
	y = cB
	ai = cA
	goto av
i:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = a1
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = R
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = a0
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 12
	al = 0
	goto e
aw:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aj = cI
	goto ax
ay:
	m.StepsLeft = b - 1
	cK = Fn2210(m, R, 72)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		a0 = ai
		a1 = 0
		goto i
	}
	g = cK
	goto az
aA:
	if g != 0 {
		goto aF
	}
	if y == 0 {
		goto h
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn2186(m, R, y)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	cO = m.G1
	if cO == aZ {
		a0 = g
		a1 = aZ
		goto i
	}
	goto aD
aE:
	al = g
	goto e
aG:
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 17179869185
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = y
	goto h
aH:
	al = g
	goto e
Q:
	*(*int32)(unsafe.Add(a, uint32(af)+52)) = a2
	goto R
}
func Fn3248(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aP, aQ, aR, aS, aT, d, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var n, h, ae, B, af, C, D, E, F, a3, a4, a5, a6, a7, a8, a9 int32
	var s, ba, ag, o, G, bb, bc, ah, H, bd, ai, be, bf, g, bg, bh int32
	var aj, t, ak, bi, al, am, i, an, ao, u, ap, I, bj, aq, ar, J int32
	var p, c, bk, bl, v, bm, w, bn, as, x, bo, K, l, at, au, av int32
	var aw, L, ax, ay, az, N, aA, aB, bp, q, aC, aD, r, j, bq, aE int32
	var br, bs, aF, bt, O, bu, P, bv, bw, bx, aG, y, by, aH, aI, z int32
	var Q, bz, aJ, R, aK, bA, aL, aM, bB, aN, S, bC, T, U, V, W int32
	var X, Y, Z, aa, bD, bE, bF, bG, bH, bI, e, bJ, bK, bL int32
	var bM, aO, A, ab, k, ac, ad int64
	f = 0
	aP = m.G1
	if aP == 2 {
		goto f
	}
	n = l0
	h = l1
	ae = f
	B = f
	af = f
	aO = 0
	C = f
	D = f
	E = f
	F = f
g:
	a3 = m.G1
	if a3 == 2 {
		goto h
	}
	s = f
i:
	ba = m.G1
	if ba == 0 {
		goto j
	}
	o = ae
	G = af
k:
	bb = m.G1
	if bb == 0 {
		goto l
	}
	H = G
	A = aO
m:
	bd = m.G1
	ai = 0
	if base.B2i32(bd == ai)|base.B2i32(s == ai) != 0 {
		goto n
	}
	g = H
o:
	bg = m.G1
	if bg == 0 {
		goto p
	}
	t = o
	ak = B
q:
	bi = m.G1
	if bi == 0 {
		goto r
	}
	al = t
	am = D
s:
	i = al
	an = ak
	ab = A
	ao = C
	u = am
	ap = E
	I = F
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = m.G1
	if bj == 0 {
		goto u
	}
	J = an
	p = ao
	c = ap
v:
	bk = m.G1
	if bk == 0 {
		goto w
	}
	r = J
	k = ab
	j = I
x:
	bq = m.G1
	if r != 0 {
		goto y
	}
	aE = 1
z:
	if aE != 0 {
		goto A
	}
	P = r
B:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(s == 2) != 0 {
		goto C
	}
	aG = P
D:
	y = aG
E:
	by = m.G1
	if by == 0 {
		goto F
	}
	aI = p
G:
	ac = k
	z = aI
	Q = j
d:
	bz = m.G1
	if bz == 0 {
		goto H
	}
	aL = i
I:
	aM = aL
J:
	bB = m.G1
	if bB != 0 {
		goto K
	}
	aN = g
L:
	S = aN
e:
	bC = m.G1
	if bC == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 44
	aT = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bM = *(*int64)(unsafe.Add(a, uint32(d)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = aU
	h = a2
	ae = aV
	B = aW
	af = aX
	aO = bM
	C = aY
	D = aZ
	E = a0
	F = a1
	goto g
c:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aa
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = V
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = Z
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 44
	m.StepsLeft = b
	return 0
h:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	s = a9
	goto i
j:
	ag = 0
	o = ag
	G = base.B2i32(h == ag)
	goto k
l:
	if G != 0 {
		S = o
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	ah = bc<<2 + 4
	H = ah
	A = base.I64_extend_i32_u(ah)
	goto m
n:
	m.StepsLeft = b - 1
	be = Fn2210(m, n, A)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		T = o
		U = B
		V = H
		ad = A
		W = C
		X = D
		Y = E
		Z = F
		aa = 0
		goto c
	}
	g = be
	goto o
p:
	bh = base.B2i32(g == 0)
	if g == 0 {
		S = o
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	t = base.B2i32(aj <= 0)
	ak = bh
	goto q
r:
	if t != 0 {
		aM = t
		goto J
	}
	al = 4
	am = 0
	goto s
u:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, uint32(h+i)))
	J = base.B2i32(ar == aq)
	p = aq
	c = ar
	goto v
w:
	if J != 0 {
		ac = ab
		z = p
		Q = I
		goto d
	}
	if c&3 == 0 {
		l = c
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bl == 0 {
		goto N
	}
	v = c + 1
	if v&3 == 0 {
		l = v
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if bm == 0 {
		q = v
		goto b
	}
	w = c + 2
	if w&3 == 0 {
		l = w
		goto a
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if bn == 0 {
		q = w
		goto b
	}
	as = 3
	x = c + as
	if x&as == 0 {
		l = x
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if bo == 0 {
		q = x
		goto b
	}
	K = c + 4
	if K&3 != 0 {
		q = K
		goto b
	}
	l = K
a:
	at = l - 5
	au = l - 4
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 4
	aw = at + av
	L = au + av
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	ay = -2139062144
	if (16843008-ax|ax)&ay == ay {
		at = aw
		au = L
		goto O
	}
	az = aw
	N = L
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 1
	aB = az + aA
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bp != 0 {
		az = aB
		N = N + aA
		goto P
	}
	q = aB
b:
	aC = q - c
Q:
	aD = aC + 1
	r = base.B2i32(n == 0)
	k = base.I64_extend_i32_u(aD)
	j = aD
	goto x
N:
	aC = 0
	goto Q
y:
	aE = bq
	goto z
A:
	br = m.G1
	if base.B2i32(br == 0)|base.B2i32(s == 1) != 0 {
		goto R
	}
	O = r
S:
	bu = m.G1
	if bu == 0 {
		y = O
		goto E
	}
	P = O
	goto B
R:
	m.StepsLeft = b - 1
	bs = Fn2210(m, n, k)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bt = m.G1
	if bt == aF {
		T = i
		U = r
		V = g
		ad = k
		W = p
		X = u
		Y = c
		Z = j
		aa = aF
		goto c
	}
	O = bs
	goto S
C:
	m.StepsLeft = b - 1
	bw = Fn2194(m, k)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		T = i
		U = P
		V = g
		ad = k
		W = p
		X = u
		Y = c
		Z = j
		aa = 2
		goto c
	}
	aG = bw
	goto D
F:
	aH = 0
	if y == aH {
		ac = k
		z = aH
		Q = j
		goto d
	}
	if j != 0 {
		goto T
	}
U:
	aI = y
	goto G
T:
	base.MemoryCopy(m, y, c, j)
	goto U
H:
	*(*int32)(unsafe.Add(a, uint32(i+g))) = z
	aJ = i + 4
	R = u + 1
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	bA = base.B2i32(R < aK)
	if R < aK {
		i = aJ
		an = bA
		ab = ac
		ao = z
		u = R
		ap = c
		I = Q
		goto t
	}
	aL = aJ
	goto I
K:
	aN = aM
	goto L
M:
	m.StepsLeft = b
	return S
}
func Fn3855(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, N, O, P, Q, R, l, S, T, U, V, c, w, x, y, W int32
	var X, Y, Z, aa, ab, ac, e, ad, C, ae, af, D, f, n, d, ag int32
	var ah, o, ai, aj, p, ak, al, E, am, z, an, ao, ap, aq, ar, F int32
	var G, H, as, at, q, au, av, r, aw, ax, s, ay, az, aA, I, aB int32
	var aC, t, aD, aE, u, aF, aG, aH, A, aI, aJ, aK, aL, aM, J, K int32
	var L, aN, aO, B, aP, aQ, aR, g, h, i, j, aS, aT, aU, aV, aW int32
	var aX, v, aY, aZ, a0 int32
	_, _, _, _ = ao, aq, aJ, aL
	k = 0
	N = m.G1
	if N == 2 {
		goto b
	}
	c = l0
	w = k
	x = k
	y = k
c:
	W = m.G1
	if W == 2 {
		goto d
	}
	e = k
e:
	ad = m.G1
	C = 0
	if base.B2i32(ad == C)|base.B2i32(e == C) != 0 {
		goto f
	}
g:
	af = m.G1
	if af == 0 {
		goto h
	}
	f = w
	n = x
	d = y
i:
	ag = m.G1
	if ag == 0 {
		goto j
	}
	o = n
k:
	ai = m.G1
	if ai == 0 {
		goto l
	}
	p = o
m:
	ak = m.G1
	if base.B2i32(ak == 0)|base.B2i32(e == 1) != 0 {
		goto n
	}
	z = p
o:
	an = m.G1
	if an == 0 {
		goto p
	}
	G = z
q:
	H = G
r:
	as = m.G1
	if as == 0 {
		goto s
	}
	q = H
t:
	au = m.G1
	if base.B2i32(au == 0)|base.B2i32(e == 2) != 0 {
		goto u
	}
v:
	r = q
w:
	aw = m.G1
	if aw == 0 {
		goto x
	}
	s = f
y:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 3) != 0 {
		goto z
	}
	I = s
A:
	aB = m.G1
	if aB == 0 {
		goto B
	}
	t = I
C:
	aD = m.G1
	if aD == 0 {
		goto D
	}
	u = t
E:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(e == 4) != 0 {
		goto F
	}
	A = u
G:
	aI = m.G1
	if aI == 0 {
		goto H
	}
	K = A
I:
	L = K
J:
	aN = m.G1
	if aN == 0 {
		goto K
	}
	B = L
L:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 5) != 0 {
		goto M
	}
N:
	aR = m.G1
	if aR == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = m.G2
	P = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(O))) = Q - 16
	R = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(R)))
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	U = *(*int32)(unsafe.Add(a, uint32(l)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	c = S
	w = V
	x = T
	y = U
	goto c
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = j
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(v))) = c
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 16
	m.StepsLeft = b
	return 0
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 4
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	e = ac
	goto e
f:
	m.StepsLeft = b - 1
	Fn3856(m, c)
	a = m.M
	b = m.StepsLeft
	ae = m.G1
	if ae == 1 {
		g = w
		h = x
		i = y
		j = 0
		goto a
	}
	goto g
h:
	D = *(*int32)(unsafe.Add(a, uint32(c)+56))
	f = c + 56
	n = base.B2i32(D == 0)
	d = D
	goto i
j:
	if n != 0 {
		r = n
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, _consts[29]))
	o = base.B2i32(ah == 0)
	goto k
l:
	if o != 0 {
		H = o
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, _consts[30]))
	p = aj
	goto m
n:
	m.StepsLeft = b - 1
	al = m.T0[p].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b = m.StepsLeft
	E = 1
	am = m.G1
	if am == E {
		g = f
		h = p
		i = d
		j = E
		goto a
	}
	z = al
	goto o
p:
	ao = 28479688
	ap = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = ap - z
	aq = 28479724
	ar = *(*int32)(unsafe.Add(a, _consts[32]))
	F = ar - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = F
	G = F
	goto q
s:
	at = *(*int32)(unsafe.Add(a, _consts[33]))
	q = at
	goto t
u:
	m.StepsLeft = b - 1
	m.T0[q].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	av = m.G1
	if av == 1 {
		g = f
		h = q
		i = d
		j = 2
		goto a
	}
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = ax
	goto y
z:
	m.StepsLeft = b - 1
	az = Fn2248(m, s)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		g = s
		h = r
		i = d
		j = 3
		goto a
	}
	I = az
	goto A
B:
	aC = *(*int32)(unsafe.Add(a, _consts[29]))
	t = base.B2i32(aC == 0)
	goto C
D:
	if t != 0 {
		L = t
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, _consts[30]))
	u = aE
	goto E
F:
	m.StepsLeft = b - 1
	aG = m.T0[u].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		g = u
		h = r
		i = d
		j = 4
		goto a
	}
	A = aG
	goto G
H:
	aJ = 28479688
	aK = *(*int32)(unsafe.Add(a, _consts[31]))
	*(*int32)(unsafe.Add(a, _consts[31])) = aK - A
	aL = 28479724
	aM = *(*int32)(unsafe.Add(a, _consts[32]))
	J = aM - 1
	*(*int32)(unsafe.Add(a, _consts[32])) = J
	K = J
	goto I
K:
	aO = *(*int32)(unsafe.Add(a, _consts[33]))
	B = aO
	goto L
M:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		g = B
		h = r
		i = d
		j = 5
		goto a
	}
	goto N
O:
	m.StepsLeft = b
	return 0
}
func Fn4026(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ac, aL, aM, aN, aO, aP, ad, aQ, aR, n, ae, aS, aT, aU, aV, aW int32
	var aX, aY, d, aZ, a0, af, G, ag, a1, a2, v, a3, a4, H, ah, a5 int32
	var ai, a6, a7, w, a8, aj, x, a9, ak, y, ba, bb, bc, bd, be, i int32
	var bf, bg, bh, bi, bj, bk, z, I, J, K, L, al, bl, bm, bn, bo int32
	var bp, bq, br, am, bs, bt, N, bu, an, bv, bw, ao, bx, by, bz, bA int32
	var bB, bC, bD, j, bE, bF, bG, ap, bH, O, bI, c, aq, bJ, o, bK int32
	var P, p, bL, ar, bM, as, bN, bO, bP, bQ, at, bR, au, A, bS, bT int32
	var q, bU, av, bV, bW, bX, Q, bY, B, bZ, r, b0, b1, b2, b3, b4 int32
	var k, b5, b6, b7, b8, b9, ca, R, C, S, s, T, aw, cb, cc, cd int32
	var ce, cf, cg, ch, U, ci, cj, e, V, D, W, t, ck, ax, X, cl int32
	var ay, az, cm, cn, Y, co, aA, Z, aa, cp, cq, aB, cr, aC, cs, aD int32
	var aE, aF, aG, ct, cu, cv, cw, cx, cy, l, cz, cA, cB, aH, cC, E int32
	var cD, cE, cF, aI, ab, aJ, cG, u, F, cH, cI, cJ, f, g, h, cK int32
	var cL, cM, cN, cO, cP, aK, cQ, cR, cS int32
	ac = 0
	aL = m.G1
	if aL == 2 {
		goto f
	}
	n = l0
	ae = ac
g:
	aS = m.G1
	if aS == 2 {
		goto h
	}
	d = ac
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	v = ae
k:
	a3 = m.G1
	if a3 == 0 {
		goto l
	}
	x = v
m:
	a9 = m.G1
	ak = 0
	if base.B2i32(a9 == ak)|base.B2i32(d == ak) != 0 {
		goto n
	}
	O = n
o:
	bI = m.G1
	if bI == 0 {
		goto p
	}
	c = O
	aq = x
q:
	bJ = m.G1
	if bJ != 0 {
		goto r
	}
	o = base.B2i32(c == 0)
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	p = o
u:
	bL = m.G1
	if p != 0 {
		goto v
	}
	ar = 1
w:
	if ar != 0 {
		goto x
	}
y:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(d == 2) != 0 {
		goto z
	}
A:
	bQ = m.G1
	if bQ == 0 {
		goto B
	}
	A = p
C:
	bS = m.G1
	if bS == 0 {
		goto D
	}
	q = A
E:
	bU = m.G1
	if q != 0 {
		goto F
	}
	av = 1
G:
	if av != 0 {
		goto H
	}
	B = q
I:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
	E = B
K:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
	aI = c
M:
	ab = aI
	aJ = E
N:
	cG = m.G1
	if cG == 0 {
		goto O
	}
	u = ab
	F = aJ
b:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(d == 6) != 0 {
		goto P
	}
Q:
	cJ = m.G1
	if cJ == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 8
	aP = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	aR = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	n = aQ
	ae = aR
	goto g
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = h
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = f
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = g
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 8
	m.StepsLeft = b
	return 0
h:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	d = aY
	goto i
j:
	a0 = m.G0
	af = 16
	G = a0 - af
	m.G0 = G
	m.StepsLeft = b - 1
	ag = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ag
	a1 = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	m.StepsLeft = b - 1
	a2 = Fn10719(m, a1)
	a = m.M
	b = m.StepsLeft
	m.G0 = G + af
	v = base.B2i32(a2 != 0)
	goto k
l:
	if v != 0 {
		c = n
		aq = v
		goto q
	}
	a4 = m.G0
	H = a4 - 16
	m.G0 = H
	m.StepsLeft = b - 1
	ah = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ah
	a5 = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	m.StepsLeft = b - 1
	ai = Fn10743(m, a5)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		goto S
	}
	w = 0
T:
	m.G0 = H + 16
	if w&1 != 0 {
		goto U
	}
	m.StepsLeft = b - 1
	a8 = Fn9892(m, w)
	a = m.M
	b = m.StepsLeft
	aj = a8
V:
	x = aj
	goto m
S:
	a6 = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+32)))
	w = a7
	goto T
U:
	aj = w<<8 | 14
	goto V
n:
	y = 0
	ba = m.G1
	if ba == 2 {
		goto W
	}
	z = n
	I = x
	J = y
	K = y
	L = 1863
	al = y
X:
	bl = m.G1
	if bl == 2 {
		goto Y
	}
	am = y
Z:
	bs = m.G1
	if bs == 0 {
		goto aa
	}
	N = al
ab:
	bu = m.G1
	an = 0
	if base.B2i32(bu == an)|base.B2i32(am == an) != 0 {
		goto ac
	}
	ao = z
ad:
	bx = m.G1
	if bx == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bH = m.G1
	if bH == 1 {
		f = n
		g = x
		h = 0
		goto a
	}
	O = ap
	goto o
W:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 24
	be = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bk = *(*int32)(unsafe.Add(a, uint32(i)+20))
	z = bf
	I = bg
	J = bh
	K = bi
	L = bj
	al = bk
	goto X
af:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = N
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 24
	ap = 0
	goto c
Y:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	am = br
	goto Z
aa:
	m.StepsLeft = b - 1
	bt = Fn5187(m)
	a = m.M
	b = m.StepsLeft
	N = bt
	goto ab
ac:
	m.StepsLeft = b - 1
	bv = Fn4813(m, z, I, J, K, L, N)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		goto af
	}
	ao = bv
	goto ad
ae:
	ap = ao
	goto c
p:
	m.StepsLeft = b
	return O
r:
	o = aq
	goto s
t:
	if o != 0 {
		u = c
		F = o
		goto b
	}
	if c&3 != 0 {
		u = c
		F = o
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P&2048 != 0 {
		u = c
		F = P
		goto b
	}
	p = base.B2i32(P&16415 != 16389)
	goto u
v:
	ar = bL
	goto w
x:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(d == 1) != 0 {
		goto ag
	}
ah:
	goto y
ag:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	as = 1
	bN = m.G1
	if bN == as {
		f = c
		g = p
		h = as
		goto a
	}
	goto ah
z:
	m.StepsLeft = b - 1
	Fn3900(m, c)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		f = c
		g = p
		h = 2
		goto a
	}
	goto A
B:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&8192 != 0 {
		goto ai
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c+12)))
	au = bR
aj:
	A = base.B2i32(au < 2)
	goto C
ai:
	au = int32(uint32(at)>>15) & 127
	goto aj
D:
	if A != 0 {
		ab = c
		aJ = A
		goto N
	}
	bT = *(*int32)(unsafe.Add(a, _consts[39]))
	q = bT
	goto E
F:
	av = bU
	goto G
H:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(d == 3) != 0 {
		goto ak
	}
	Q = q
al:
	bY = m.G1
	if bY == 0 {
		goto am
	}
an:
	B = Q
	goto I
ak:
	m.StepsLeft = b - 1
	bW = Fn9884(m, 25169704, 7)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		f = c
		g = q
		h = 3
		goto a
	}
	Q = bW
	goto al
am:
	*(*int32)(unsafe.Add(a, _consts[39])) = Q
	goto an
J:
	r = 0
	b0 = m.G1
	if b0 == 2 {
		goto ao
	}
	R = c
	C = B
	S = r
	s = 1971
	T = r
	aw = r
ap:
	cb = m.G1
	if cb == 2 {
		goto aq
	}
	U = r
ar:
	ci = m.G1
	if ci == 0 {
		goto as
	}
	D = R
	W = S
	t = aw
at:
	ck = m.G1
	if D != 0 {
		goto au
	}
	ax = 1
av:
	X = 0
	cl = m.G1
	if base.B2i32(cl == X)|base.B2i32(U == X) != 0 {
		goto aw
	}
	ay = X
ax:
	if ay != 0 {
		goto ay
	}
	Y = W
az:
	co = m.G1
	if co == 0 {
		goto aA
	}
	Z = D
	aa = C
aB:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(U == 1) != 0 {
		goto aC
	}
	aC = s
aD:
	cs = m.G1
	if cs == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cC = m.G1
	if cC == 1 {
		f = c
		g = B
		h = 4
		goto a
	}
	E = aH
	goto K
ao:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 24
	b4 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ca = *(*int32)(unsafe.Add(a, uint32(k)+20))
	R = b5
	C = b6
	S = b7
	s = b8
	T = b9
	aw = ca
	goto ap
e:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = aG
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = t
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 24
	aH = 0
	goto d
aq:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 4
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	U = ch
	goto ar
as:
	cj = m.G0
	e = cj - 32
	m.G0 = e
	V = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = R
	D = base.B2i32(s == V)
	W = V
	t = e
	goto at
au:
	ax = ck
	goto av
aw:
	ay = ax
	goto ax
ay:
	az = 0
	m.StepsLeft = b - 1
	cm = Fn7989(m, s, T, az, -1)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		aD = D
		aE = C
		aF = W
		aG = az
		goto e
	}
	Y = cm
	goto az
aA:
	aA = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = aA
	Z = t + 8
	aa = aA
	goto aB
aC:
	m.StepsLeft = b - 1
	cq = Fn10979(m, 4974, Z, Y, aa)
	a = m.M
	b = m.StepsLeft
	aB = 1
	cr = m.G1
	if cr == aB {
		aD = Z
		aE = aa
		aF = Y
		aG = aB
		goto e
	}
	aC = cq
	goto aD
aE:
	m.G0 = t + 32
	aH = aC
	goto d
L:
	m.StepsLeft = b - 1
	cE = Fn3976(m, c, E)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		f = c
		g = E
		h = 5
		goto a
	}
	aI = cE
	goto M
O:
	m.StepsLeft = b
	return ab
P:
	m.StepsLeft = b - 1
	Fn5120(m, u)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		f = u
		g = F
		h = 6
		goto a
	}
	goto Q
R:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4536(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aa, ab, ac, ad, ae, g, af, ag, ah, ai, aj, ak, c, q, O int32
	var y, d, e, al, am, an, ao, ap, aq, ar, f, as, r, at, F, G int32
	var s, z, au, P, H, av, Q, aw, ax, ay, R, az, h, aA, aB, t int32
	var S, aC, aD, aE, A, aF, I, J, K, aG, L, T, N, U, aH, V int32
	var u, v, w, x, aI, aJ, aK, aL, aM, W, X, Y, Z, aN, B, C int32
	var D, E, aO, aP, aQ, i, j, k, l, n, aR, aS, aT, aU, aV, aW int32
	var o, aX, aY, aZ int32
	p = 0
	aa = m.G1
	if aa == 2 {
		goto e
	}
	c = l0
	q = l1
	O = p
	y = p
	d = p
	e = p
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	f = p
h:
	as = m.G1
	if as != 0 {
		goto i
	}
	r = base.B2i32(c == 0)
j:
	at = m.G1
	if at == 0 {
		goto k
	}
	s = r
	z = y
l:
	au = m.G1
	if s != 0 {
		goto m
	}
	P = 1
n:
	H = 0
	av = m.G1
	if base.B2i32(av == H)|base.B2i32(f == H) != 0 {
		goto o
	}
	Q = H
p:
	if Q != 0 {
		goto q
	}
r:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	h = z
t:
	aA = m.G1
	aB = m.G1
	if aB != 0 {
		goto u
	}
	t = base.B2i32(q == h)
v:
	if t != 0 {
		goto w
	}
	S = 1
x:
	if S != 0 {
		goto y
	}
	W = t
	X = h
	Y = d
	Z = e
z:
	aN = m.G1
	if aN == 0 {
		goto A
	}
	B = W
	C = X
	D = Y
	E = Z
b:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 5) != 0 {
		goto B
	}
C:
	aQ = m.G1
	if aQ == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 24
	ae = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = af
	q = ak
	O = ag
	y = ah
	d = ai
	e = aj
	goto f
a:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = n
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = l
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 24
	m.StepsLeft = b
	return 0
g:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	f = ar
	goto h
i:
	r = O
	goto j
k:
	if r != 0 {
		B = r
		C = y
		D = d
		E = e
		goto b
	}
	if c&3 != 0 {
		B = r
		C = y
		D = d
		E = e
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = F & 2048
	if G != 0 {
		B = F
		C = G
		D = d
		E = e
		goto b
	}
	s = base.B2i32(F&16415 != 16389)
	z = G
	goto l
m:
	P = au
	goto n
o:
	Q = P
	goto p
q:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		i = s
		j = z
		k = d
		l = e
		n = 0
		goto a
	}
	goto r
s:
	m.StepsLeft = b - 1
	ay = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	R = 1
	az = m.G1
	if az == R {
		i = s
		j = z
		k = d
		l = e
		n = R
		goto a
	}
	h = ay
	goto t
u:
	t = s
	goto v
w:
	S = aA
	goto x
y:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(f == 2) != 0 {
		goto E
	}
	A = d
F:
	aF = m.G1
	if aF == 0 {
		goto G
	}
	u = t
	v = h
	w = A
	x = e
H:
	aI = m.G1
	if aI == 0 {
		goto I
	}
J:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(f == 3) != 0 {
		goto K
	}
c:
	aL = m.G1
	if base.B2i32(aL == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	W = u
	X = v
	Y = w
	Z = x
	goto z
E:
	m.StepsLeft = b - 1
	aD = Fn4528(m, q)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		i = t
		j = h
		k = d
		l = e
		n = 2
		goto a
	}
	A = aD
	goto F
G:
	I = *(*int32)(unsafe.Add(a, uint32(A+12)))
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if J&3145728 != 1048576 {
		L = I
		goto d
	}
	if I != 1 {
		L = I
		goto d
	}
	K = 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(A+71))))
	if aG&K != 0 {
		L = K
		goto d
	}
	N = K
	U = J
N:
	aH = *(*int32)(unsafe.Add(a, uint32(h&16777215<<4)+uint32(_consts[19])))
	V = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	u = N
	v = V
	w = base.B2i32(V == N)
	x = U
	goto H
d:
	T = J & -3145729
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	N = L
	U = T
	goto N
I:
	if w != 0 {
		goto c
	}
	if x&31 != 5 {
		goto c
	}
	goto J
K:
	m.StepsLeft = b - 1
	Fn9513(m, c, v, u)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		i = u
		j = v
		k = w
		l = x
		n = 3
		goto a
	}
	goto c
L:
	m.StepsLeft = b - 1
	Fn4535(m, c, q)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		i = u
		j = v
		k = w
		l = x
		n = 4
		goto a
	}
	goto M
A:
	m.StepsLeft = b
	return c
B:
	m.StepsLeft = b - 1
	Fn5120(m, c)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		i = B
		j = C
		k = D
		l = E
		n = 5
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, Y, Z, aa, ab, ac, g, ad, ae, af, ag, ah, J, c, d, o int32
	var K, ai, aj, ak, al, am, an, ao, h, ap, aq, L, B, i, ar, j int32
	var as, C, at, p, k, au, q, N, av, aw, D, E, F, r, ax, O int32
	var ay, az, l, aA, aB, P, aC, f, aD, aE, aF, s, aG, aH, t, aI int32
	var G, Q, R, H, aJ, aK, aL, aM, aN, aO, S, aP, aQ, I, u, aR int32
	var aS, aT, aU, aV, aW, aX, T, aY, aZ, U, a0, V, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, W, a9, ba, bb, bc, bd, v, be, X, e, bf, w int32
	var x, y, z, bg, bh, bi, bj, bk, bl, n, bm, bn, bo int32
	A = 0
	Y = m.G1
	if Y == 2 {
		goto h
	}
	J = l0
	c = l1
	d = l2
	o = A
	K = A
i:
	ai = m.G1
	if ai == 2 {
		goto j
	}
	h = A
k:
	ap = m.G1
	if ap == 0 {
		goto l
	}
	B = J
	i = K
m:
	ar = m.G1
	if ar == 0 {
		goto n
	}
	F = B
	r = o
o:
	ax = m.G1
	O = 0
	if base.B2i32(ax == O)|base.B2i32(h == O) != 0 {
		goto p
	}
	l = F
q:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(h == 1) != 0 {
		goto r
	}
	f = r
s:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(h == 2) != 0 {
		goto t
	}
	s = c
u:
	aG = m.G1
	if aG == 0 {
		goto v
	}
	R = s
	H = f
w:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(h == 3) != 0 {
		goto x
	}
y:
	bd = m.G1
	if bd == 0 {
		goto z
	}
	v = H
c:
	be = m.G1
	if be != 0 {
		goto A
	}
	X = 2
B:
	e = X
a:
	bf = m.G1
	if bf == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+8))
	af = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = ad
	c = ah
	d = ae
	o = af
	K = ag
	goto i
b:
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = z
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + 4
	bl = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(n))) = w
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = i
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 20
	m.StepsLeft = b
	return 0
j:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	h = ao
	goto k
l:
	aq = m.G0
	L = aq - 16
	m.G0 = L
	B = base.B2i32(c == 0)
	i = L
	goto m
n:
	if B != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	j = 2
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	C = as & 31
	if 20 < uint32(C) {
		e = j
		goto a
	}
	if int32(1)<<(uint(C)%32)&1050720 != 0 {
		p = j
		goto e
	}
	if C != 12 {
		e = j
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if at&-2 != 27746192 {
		e = j
		goto a
	}
	p = j
e:
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	k = 2
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	q = au & 31
	if 20 < uint32(q) {
		e = k
		goto a
	}
	if int32(1)<<(uint(q)%32)&1050720 != 0 {
		D = q
		E = k
		goto g
	}
	if q != 12 {
		e = k
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+16)))
	av = base.B2i32(N&-2 != 27746192)
	if N&-2 != 27746192 {
		e = k
		goto a
	}
	D = av
	E = k
g:
	F = D
	r = E
	goto o
d:
	if c&255 != 14 {
		v = o
		goto c
	}
	p = o
	goto e
f:
	aw = base.B2i32(d&255 != 14)
	if d&255 != 14 {
		v = p
		goto c
	}
	D = aw
	E = p
	goto g
p:
	m.StepsLeft = b - 1
	ay = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		w = F
		x = c
		y = r
		z = 0
		goto b
	}
	l = ay
	goto q
r:
	m.StepsLeft = b - 1
	aB = Fn4504(m, d)
	a = m.M
	b = m.StepsLeft
	P = 1
	aC = m.G1
	if aC == P {
		w = l
		x = c
		y = r
		z = P
		goto b
	}
	f = aB
	goto s
t:
	m.StepsLeft = b - 1
	aE = Fn4540(m, c, d, l, f)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		w = l
		x = c
		y = f
		z = 2
		goto b
	}
	s = aE
	goto u
v:
	if s == 0 {
		v = f
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s+68)))
	t = aH & 16777215
	if uint32(t) <= 255 {
		goto D
	}
	Q = f
E:
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	R = t
	H = Q
	goto w
D:
	aI = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	G = Fn3937(m, aI, t)
	a = m.M
	b = m.StepsLeft
	if G != 2 {
		e = G
		goto a
	}
	Q = G
	goto E
x:
	aK = m.G1
	if aK == 2 {
		goto F
	}
	I = 25183922
	u = i
G:
	aR = m.G1
	if aR == 2 {
		goto H
	}
	T = 0
I:
	aY = m.G1
	if aY == 0 {
		goto J
	}
K:
	a0 = m.G1
	V = 0
	if base.B2i32(a0 == V)|base.B2i32(T == V) != 0 {
		goto L
	}
M:
	a2 = m.G1
	if a2 == 0 {
		goto N
	}
O:
	bc = m.G1
	if bc == 1 {
		w = l
		x = R
		y = H
		z = 3
		goto b
	}
	goto y
F:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 8
	aO = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(S)))
	aQ = *(*int32)(unsafe.Add(a, uint32(S)+4))
	I = aP
	u = aQ
	goto G
P:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(W))) = I
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = u
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	goto O
H:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	T = aX
	goto I
J:
	aZ = m.G0
	U = aZ - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = u
	goto K
L:
	m.StepsLeft = b - 1
	Fn5007(m, I, u)
	a = m.M
	b = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		goto P
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	X = v
	goto B
C:
	m.G0 = i + 16
	m.StepsLeft = b
	return e
}
func Fn4634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, bC, bD, bE, bF, bG, d, bH, bI, bJ, bK, bL, bM, bN, o, e int32
	var p, aL, Z, z, q, bO, bP, bQ, bR, bS, bT, bU, r, bV, bW, aM int32
	var aa, aN, bX, bY, A, bZ, b0, ab, aO, b1, aP, b2, b3, B, aQ, aR int32
	var aS, b4, aT, aU, ac, C, b5, aV, aW, b6, b7, b8, b9, ca, h, cb int32
	var cc, cd, ce, cf, cg, D, ad, ae, af, ag, aX, ch, ci, cj, ck, cl int32
	var cm, cn, aY, co, cp, ah, cq, aZ, cr, cs, a0, ct, cu, cv, cw, cx int32
	var cy, cz, i, cA, cB, cC, a1, cD, ai, cE, s, aj, E, cF, j, cG int32
	var cH, cI, cJ, cK, t, cL, cM, cN, cO, cP, a2, a3, a4, ak, F, cQ int32
	var cR, cS, cT, cU, cV, cW, G, cX, cY, a5, cZ, c0, u, H, I, c1 int32
	var a6, c2, a7, c3, c4, al, c5, J, c6, a8, K, c7, c8, a9, c9, v int32
	var da, ba, bb, am, an, db, dc, dd, bc, de, bd, df, ao, ap, aq, ar int32
	var dg, dh, di, dj, dk, dl, w, dm, dn, do, be, bf, dp, c, dq, dr int32
	var bg, as, bh, ds, dt, L, du, bi, dv, dw, dx, dy, dz, k, dA, dB int32
	var dC, dD, dE, dF, at, N, x, au, av, bj, dG, dH, dI, dJ, dK, dL int32
	var dM, aw, dN, dO, f, bk, O, ax, y, dP, bl, ay, dQ, bm, bn, dR int32
	var dS, az, dT, bo, aA, aB, dU, dV, bp, dW, bq, dX, br, bs, bt, bu int32
	var dY, dZ, d0, d1, d2, d3, l, d4, d5, d6, bv, d7, bw, d8, aC, d9 int32
	var aD, aE, bx, by, ea, P, aF, bz, aG, aH, eb, ec, bA, bB, ed, aI int32
	var Q, ee, ef, eg, eh, aJ, ei, R, aK, ej, S, T, U, V, W, X int32
	var Y, ek, el, em, en, eo, ep, g, eq, er, es int32
	_ = ef
	n = 0
	bC = m.G1
	if bC == 2 {
		goto h
	}
	o = l0
	e = l1
	p = l2
	aL = n
	Z = n
	z = n
	q = n
i:
	bO = m.G1
	if bO == 2 {
		goto j
	}
	r = n
k:
	bV = m.G1
	if bV == 0 {
		goto l
	}
	A = aL
m:
	bZ = m.G1
	if bZ == 0 {
		goto n
	}
	ac = A
	C = Z
o:
	b5 = m.G1
	aV = 0
	if base.B2i32(b5 == aV)|base.B2i32(r == aV) != 0 {
		goto p
	}
	ai = o
q:
	cE = m.G1
	if cE == 0 {
		goto r
	}
	s = ai
	aj = ac
	E = C
s:
	cF = m.G1
	if base.B2i32(cF == 0)|base.B2i32(r == 1) != 0 {
		goto t
	}
	c = z
u:
	dq = m.G1
	if dq == 0 {
		goto v
	}
	L = aj
w:
	du = m.G1
	if base.B2i32(du == 0)|base.B2i32(r == 2) != 0 {
		goto x
	}
	bw = s
y:
	d8 = m.G1
	if d8 == 0 {
		goto z
	}
	aE = bw
	bx = e
	by = E
A:
	ea = m.G1
	if ea == 0 {
		goto B
	}
	P = L
	aF = q
C:
	bz = aE
	aG = bx
	aH = by
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eb = m.G1
	if eb == 0 {
		goto E
	}
	aI = bz
	Q = aG
F:
	ee = m.G1
	if base.B2i32(ee == 0)|base.B2i32(r == 3) != 0 {
		goto G
	}
H:
	eh = m.G1
	if eh == 0 {
		goto I
	}
c:
	ej = m.G1
	if ej == 0 {
		goto J
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 28
	bG = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = bH
	e = bN
	p = bI
	aL = bJ
	Z = bK
	z = bL
	q = bM
	goto i
a:
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(el))) = Y
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 4
	ep = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = X
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 28
	m.StepsLeft = b
	return 0
j:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	r = bU
	goto k
l:
	bW = m.G0
	aM = 16
	aa = bW - aM
	m.G0 = aa
	m.StepsLeft = b - 1
	aN = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aN
	bX = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	m.StepsLeft = b - 1
	bY = Fn10719(m, bX)
	a = m.M
	b = m.StepsLeft
	m.G0 = aa + aM
	A = base.B2i32(bY != 0)
	goto m
n:
	if A != 0 {
		s = o
		aj = A
		E = Z
		goto s
	}
	b0 = m.G0
	ab = b0 - 16
	m.G0 = ab
	m.StepsLeft = b - 1
	aO = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aO
	b1 = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	m.StepsLeft = b - 1
	aP = Fn10743(m, b1)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto K
	}
	B = 0
L:
	m.G0 = ab + 16
	aQ = 0
	aR = base.B2i32(B&1 == aQ)
	if aR == aQ {
		goto M
	}
	m.StepsLeft = b - 1
	b4 = Fn9892(m, B)
	a = m.M
	b = m.StepsLeft
	aT = aR
	aU = b4
N:
	ac = aT
	C = aU
	goto o
K:
	b2 = *(*int32)(unsafe.Add(a, uint32(aP+8)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2+32)))
	B = b3
	goto L
M:
	aS = B << 8
	aT = aS
	aU = aS | 14
	goto N
p:
	aW = 0
	b6 = m.G1
	if b6 == 2 {
		goto O
	}
	D = p
	ad = C
	ae = o
	af = e
	ag = 2202
	aX = aW
P:
	ch = m.G1
	if ch == 2 {
		goto Q
	}
	aY = aW
R:
	co = m.G1
	if co == 0 {
		goto S
	}
	ah = aX
T:
	cq = m.G1
	aZ = 0
	if base.B2i32(cq == aZ)|base.B2i32(aY == aZ) != 0 {
		goto U
	}
	a0 = D
V:
	ct = m.G1
	if ct == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cD = m.G1
	if cD == 1 {
		S = o
		T = e
		U = ac
		V = C
		W = z
		X = q
		Y = 0
		goto a
	}
	ai = a1
	goto q
O:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 24
	ca = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ce = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+20))
	D = cb
	ad = cc
	ae = cd
	af = ce
	ag = cf
	aX = cg
	goto P
X:
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = 0
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy + 4
	cz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ah
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 24
	a1 = 0
	goto d
Q:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aY = cn
	goto R
S:
	m.StepsLeft = b - 1
	cp = Fn5187(m)
	a = m.M
	b = m.StepsLeft
	ah = cp
	goto T
U:
	m.StepsLeft = b - 1
	cr = Fn4813(m, D, ad, ae, af, ag, ah)
	a = m.M
	b = m.StepsLeft
	cs = m.G1
	if cs == 1 {
		goto X
	}
	a0 = cr
	goto V
W:
	a1 = a0
	goto d
r:
	m.StepsLeft = b
	return ai
t:
	j = 0
	cG = m.G1
	if cG == 2 {
		goto Y
	}
	a2 = j
	a3 = j
	a4 = j
	ak = j
	F = j
Z:
	cQ = m.G1
	if cQ == 2 {
		goto aa
	}
	G = j
ab:
	cX = m.G1
	if cX == 0 {
		goto ac
	}
	u = a2
	H = a3
	I = a4
ad:
	c1 = m.G1
	if H != 0 {
		goto ae
	}
	a6 = 1
af:
	if a6 != 0 {
		goto ag
	}
	J = u
ah:
	c6 = m.G1
	if c6 == 0 {
		goto ai
	}
	K = H
aj:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(G == 1) != 0 {
		goto ak
	}
	v = J
al:
	da = m.G1
	if da == 0 {
		goto am
	}
	am = K
	an = F
an:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(G == 2) != 0 {
		goto ao
	}
	bc = ak
ap:
	de = m.G1
	if de == 0 {
		goto aq
	}
ar:
	bd = v
as:
	df = m.G1
	if df == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bf = 1
	dp = m.G1
	if dp == bf {
		S = s
		T = e
		U = aj
		V = E
		W = z
		X = q
		Y = bf
		goto a
	}
	c = be
	goto u
Y:
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ - 20
	cK = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cK)))
	cL = *(*int32)(unsafe.Add(a, uint32(t)))
	cM = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(t)+12))
	cO = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cP = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a2 = cL
	a3 = cP
	a4 = cM
	ak = cO
	F = cN
	goto Z
b:
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = ar
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 4
	dl = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ao
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ak
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 20
	be = 0
	goto e
aa:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 4
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	G = cW
	goto ab
ac:
	cY = m.G0
	a5 = cY - 16
	m.G0 = a5
	cZ = *(*int32)(unsafe.Add(a, _consts[41]))
	m.StepsLeft = b - 1
	c0 = Fn5695(m, 24)
	a = m.M
	b = m.StepsLeft
	u = cZ
	H = base.B2i32(c0 == 0)
	I = a5
	goto ad
ae:
	a6 = c1
	goto af
ag:
	c2 = m.G1
	a7 = 0
	if base.B2i32(c2 == a7)|base.B2i32(G == a7) != 0 {
		goto au
	}
	al = u
av:
	c5 = m.G1
	if c5 == 0 {
		bd = al
		goto as
	}
	J = al
	goto ah
au:
	m.StepsLeft = b - 1
	c3 = Fn5542(m, u, 8199, 24)
	a = m.M
	b = m.StepsLeft
	c4 = m.G1
	if c4 == 1 {
		ao = u
		ap = H
		aq = F
		ar = 0
		goto b
	}
	al = c3
	goto av
ai:
	m.StepsLeft = b - 1
	a8 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a8
	K = a8
	goto aj
ak:
	m.StepsLeft = b - 1
	c8 = Fn5541(m, K, J, 7, 24)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	c9 = m.G1
	if c9 == a9 {
		ao = J
		ap = K
		aq = F
		ar = a9
		goto b
	}
	v = c8
	goto al
am:
	ba = v + 20
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = v + 12
	*(*int64)(unsafe.Add(a, uint32(bb))) = 0
	am = ba
	an = bb
	goto an
ao:
	m.StepsLeft = b - 1
	dc = Fn5639(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		ao = v
		ap = am
		aq = an
		ar = 2
		goto b
	}
	bc = dc
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	*(*int32)(unsafe.Add(a, uint32(am))) = bc
	goto ar
at:
	m.G0 = I + 16
	be = bd
	goto e
v:
	dr = m.G0
	bg = 16
	as = dr - bg
	m.G0 = as
	m.StepsLeft = b - 1
	bh = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bh
	ds = *(*int32)(unsafe.Add(a, uint32(bh+8)))
	m.StepsLeft = b - 1
	dt = Fn10718(m, ds)
	a = m.M
	b = m.StepsLeft
	m.G0 = as + bg
	L = base.B2i32(dt != 0)
	goto w
x:
	bi = 0
	dv = m.G1
	if dv == 2 {
		goto aw
	}
	at = p
	N = 3169
	x = 2199
	au = c
	av = L
	bj = bi
ax:
	dG = m.G1
	if dG == 2 {
		goto ay
	}
	aw = bi
az:
	dN = m.G1
	if dN == 0 {
		goto aA
	}
	O = at
	ax = av
	y = bj
aB:
	dP = m.G1
	if O != 0 {
		goto aC
	}
	bl = 1
aD:
	ay = 0
	dQ = m.G1
	if base.B2i32(dQ == ay)|base.B2i32(aw == ay) != 0 {
		goto aE
	}
	bm = ay
aF:
	if bm != 0 {
		goto aG
	}
	az = ax
aH:
	dT = m.G1
	if dT == 0 {
		goto aI
	}
	aA = O
	aB = N
aJ:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(aw == 1) != 0 {
		goto aK
	}
	bq = x
aL:
	dX = m.G1
	if dX == 0 {
		goto aM
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d7 = m.G1
	if d7 == 1 {
		S = s
		T = e
		U = L
		V = E
		W = c
		X = q
		Y = 2
		goto a
	}
	bw = bv
	goto y
aw:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 24
	dz = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(dz)))
	dA = *(*int32)(unsafe.Add(a, uint32(k)))
	dB = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(k)+16))
	dF = *(*int32)(unsafe.Add(a, uint32(k)+20))
	at = dA
	N = dB
	x = dC
	au = dD
	av = dE
	bj = dF
	goto ax
g:
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bu
	d0 = m.G2
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d0))) = d2 + 4
	d3 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = au
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = y
	d4 = m.G2
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d6 + 24
	bv = 0
	goto f
ay:
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ - 4
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	aw = dM
	goto az
aA:
	dO = m.G0
	f = dO - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = av
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = at
	bk = 0
	O = base.B2i32(x == bk)
	ax = bk
	y = f
	goto aB
aC:
	bl = dP
	goto aD
aE:
	bm = bl
	goto aF
aG:
	bn = 0
	m.StepsLeft = b - 1
	dR = Fn7989(m, x, au, bn, -1)
	a = m.M
	b = m.StepsLeft
	dS = m.G1
	if dS == 1 {
		br = O
		bs = N
		bt = ax
		bu = bn
		goto g
	}
	az = dR
	goto aH
aI:
	bo = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = bo
	aA = y + 8
	aB = bo
	goto aJ
aK:
	m.StepsLeft = b - 1
	dV = Fn10979(m, 4974, aA, az, aB)
	a = m.M
	b = m.StepsLeft
	bp = 1
	dW = m.G1
	if dW == bp {
		br = aA
		bs = aB
		bt = az
		bu = bp
		goto g
	}
	bq = dV
	goto aL
aM:
	m.G0 = y + 32
	bv = bq
	goto f
z:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC&8192 != 0 {
		goto aN
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aD = d9
aO:
	aE = base.B2i32(aD == 0)
	bx = aD
	by = aC
	goto A
aN:
	aD = int32(uint32(aC)>>15) & 127
	goto aO
B:
	if aE != 0 {
		goto c
	}
	P = c + 12
	aF = c + 20
	goto C
E:
	if aH&8192 != 0 {
		goto aP
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aF)))
	bA = ec
aQ:
	bB = aG - 1
	ed = *(*int32)(unsafe.Add(a, uint32(bA+bB<<2)))
	aI = ed
	Q = bB
	goto F
aP:
	bA = P
	goto aQ
G:
	m.StepsLeft = b - 1
	ef = Fn10971(m, aI)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		S = aI
		T = Q
		U = P
		V = aH
		W = c
		X = aF
		Y = 3
		goto a
	}
	goto H
I:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ&8192 != 0 {
		goto aR
	}
	ei = *(*int32)(unsafe.Add(a, uint32(P)))
	R = ei
aS:
	if R < Q {
		goto aT
	}
	aK = Q
aU:
	if aK != 0 {
		bz = R
		aG = aK
		aH = aJ
		goto D
	}
	goto c
aR:
	R = int32(uint32(aJ)>>15) & 127
	goto aS
aT:
	aK = R
	goto aU
J:
	m.StepsLeft = b
	return p
}
func Fn4646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, bx, by, bz, bA, bB, w, bC, bD, bE, bF, o, p, S, aK, bG int32
	var bH, bI, bJ, bK, bL, bM, c, bN, bO, aL, T, aM, bP, bQ, i, bR int32
	var bS, x, bT, aN, bU, bV, k, bW, bX, q, bY, aO, bZ, b0, b1, b2 int32
	var b3, b4, b5, aP, b6, b7, b8, b9, ca, cb, cc, aQ, cd, ce, y, cf int32
	var aR, aS, cg, ch, aT, ci, cj, ck, cl, cm, cn, aU, co, cp, cq, cr int32
	var cs, aV, aW, ct, r, cu, cv, cw, cx, cy, cz, U, cA, cB, cC, z int32
	var V, A, cD, cE, cF, cG, cH, cI, cJ, W, cK, aX, cL, cM, cN, aY int32
	var cO, cP, aZ, cQ, cR, cS, cT, cU, cV, X, cW, cX, cY, a0, cZ, Y int32
	var c0, s, B, a1, c1, a2, c2, c3, C, t, Z, c4, c5, c6, D, c7 int32
	var c8, E, c9, da, db, dc, dd, de, aa, df, dg, dh, F, ab, G, di int32
	var dj, dk, dl, dm, dn, do, ac, dp, a3, dq, dr, ds, a4, dt, du, a5 int32
	var dv, dw, dx, dy, dz, dA, ad, dB, dC, dD, a6, dE, a7, h, a8, H int32
	var dF, dG, u, dH, dI, dJ, dK, dL, dM, ae, dN, dO, dP, I, af, ag int32
	var dQ, dR, dS, dT, dU, dV, dW, ah, dX, a9, dY, dZ, d0, ba, d1, d2 int32
	var bb, d3, d4, d5, d6, d7, d8, ai, d9, ea, eb, ec, ed, J, ee, ef int32
	var eg, eh, ei, l, ej, ek, el, em, en, eo, aj, K, ak, L, al, bc int32
	var ep, eq, er, es, et, eu, ev, am, ew, ex, j, an, N, ao, v, ey int32
	var bd, ap, ez, be, bf, eA, eB, aq, eC, bg, ar, as, eD, eE, bh, eF int32
	var eG, bi, bj, bk, bl, eH, eI, eJ, eK, eL, eM, n, eN, eO, eP, eQ int32
	var eR, O, at, au, eS, av, eT, eU, eV, eW, eX, aw, eY, eZ, e0, P int32
	var ax, ay, e1, e2, e3, e4, e5, e6, e7, az, e8, bm, e9, fa, aA, fb int32
	var bn, fc, fd, bo, bp, fe, ff, fg, fh, fi, fj, aB, fk, fl, fm, fn int32
	var fo, aC, bq, br, fp, bs, fq, fr, fs, ft, fu, aD, fv, fw, fx, Q int32
	var aE, aF, fy, fz, fA, fB, fC, fD, fE, aG, fF, bt, fG, fH, aH, fI int32
	var bu, fJ, fK, bv, bw, fL, fM, fN, fO, fP, fQ, aI, fR, fS, fT, fU int32
	var fV, d, e, f, g, fW, fX, fY, fZ, f0, f1, R, f2, f3, f4 int32
	_, _, _, _ = cN, ds, d0, eE
	aJ = 0
	bx = m.G1
	if bx == 2 {
		goto m
	}
	o = l0
	p = l1
	S = l2
	aK = aJ
n:
	bG = m.G1
	if bG == 2 {
		goto o
	}
	c = aJ
p:
	bN = m.G1
	if bN == 0 {
		goto q
	}
	i = aK
r:
	bR = m.G1
	if bR == 0 {
		goto s
	}
	x = o
t:
	bT = m.G1
	aN = 0
	if base.B2i32(bT == aN)|base.B2i32(c == aN) != 0 {
		goto u
	}
	k = x
v:
	bW = m.G1
	if bW == 0 {
		goto w
	}
	q = p
x:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(c == 1) != 0 {
		goto y
	}
	r = i
z:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(c == 2) != 0 {
		goto A
	}
	Y = q
B:
	c0 = m.G1
	if c0 == 0 {
		h = k
		a8 = Y
		H = r
		goto C
	}
	s = k
	B = Y
	a1 = r
D:
	c1 = m.G1
	if c1 == 0 {
		goto E
	}
	C = s
	t = B
	Z = a1
F:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(c == 3) != 0 {
		goto G
	}
	D = C
H:
	c7 = m.G1
	if c7 == 0 {
		goto I
	}
	E = Z
J:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(c == 4) != 0 {
		goto K
	}
	a7 = t
L:
	h = D
	a8 = a7
	H = E
C:
	dF = m.G1
	if dF == 0 {
		goto M
	}
	u = a8
N:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(c == 5) != 0 {
		goto O
	}
P:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(c == 6) != 0 {
		goto Q
	}
R:
	eR = m.G1
	if eR == 0 {
		goto S
	}
	O = h
	at = u
	au = H
T:
	eS = m.G1
	if base.B2i32(eS == 0)|base.B2i32(c == 7) != 0 {
		goto U
	}
V:
	fo = m.G1
	if fo == 0 {
		goto W
	}
	aC = O
	bq = at
	br = au
X:
	fp = m.G1
	if base.B2i32(fp == 0)|base.B2i32(c == 8) != 0 {
		goto Y
	}
Z:
	fV = m.G1
	if fV == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 16
	bB = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	bD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	o = bC
	p = bF
	S = bD
	aK = bE
	goto n
a:
	fW = m.G2
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	*(*int32)(unsafe.Add(a, uint32(fX))) = g
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 + 4
	f1 = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(R))) = d
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = f
	f2 = m.G2
	f3 = m.G2
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f4 + 16
	m.StepsLeft = b
	return 0
o:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	c = bM
	goto p
q:
	bO = m.G0
	aL = 16
	T = bO - aL
	m.G0 = T
	m.StepsLeft = b - 1
	aM = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = aM
	bP = *(*int32)(unsafe.Add(a, uint32(aM+8)))
	m.StepsLeft = b - 1
	bQ = Fn10719(m, bP)
	a = m.M
	b = m.StepsLeft
	m.G0 = T + aL
	i = base.B2i32(base.B2i32(bQ != 0) == 0)
	goto r
s:
	if i != 0 {
		s = o
		B = p
		a1 = i
		goto D
	}
	if o != 0 {
		O = o
		at = p
		au = i
		goto T
	}
	bS = *(*int32)(unsafe.Add(a, _consts[42]))
	x = bS
	goto t
u:
	m.StepsLeft = b - 1
	bU = Fn7530(m, x)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		d = x
		e = p
		f = i
		g = 0
		goto a
	}
	k = bU
	goto v
w:
	bX = *(*int32)(unsafe.Add(a, _consts[43]))
	q = bX
	goto x
y:
	aO = 0
	bZ = m.G1
	if bZ == 2 {
		goto ab
	}
	aP = aO
ac:
	b6 = m.G1
	if b6 == 2 {
		goto ad
	}
	aQ = aO
ae:
	cd = m.G1
	if cd == 0 {
		goto af
	}
	y = aP
ag:
	cf = m.G1
	aR = 0
	if base.B2i32(cf == aR)|base.B2i32(aQ == aR) != 0 {
		goto ah
	}
	aT = y
ai:
	ci = m.G1
	if ci == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aW = 1
	ct = m.G1
	if ct == aW {
		d = k
		e = q
		f = i
		g = aW
		goto a
	}
	r = aV
	goto z
ab:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	aP = b5
	goto ac
ak:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = aS
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	aU = 4
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + aU
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = y
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + aU
	aV = 0
	goto b
ad:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aQ = cc
	goto ae
af:
	ce = *(*int32)(unsafe.Add(a, _consts[44]))
	y = ce
	goto ag
ah:
	aS = 0
	m.StepsLeft = b - 1
	cg = Fn7992(m, y, aS)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto ak
	}
	aT = cg
	goto ai
aj:
	aV = aT
	goto b
A:
	cv = m.G1
	if cv == 2 {
		goto al
	}
	z = k
	V = q
	A = r
am:
	cD = m.G1
	if cD == 2 {
		goto an
	}
	W = 0
ao:
	cK = m.G1
	aX = 0
	if base.B2i32(cK == aX)|base.B2i32(W == aX) != 0 {
		goto ap
	}
aq:
	cM = m.G1
	if base.B2i32(cM == 0)|base.B2i32(W == 1) != 0 {
		goto ar
	}
as:
	cP = m.G1
	if cP == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cZ = m.G1
	if cZ == 1 {
		d = k
		e = q
		f = r
		g = 2
		goto a
	}
	Y = a0
	goto B
al:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 12
	cz = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(U)))
	cB = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(U)+8))
	z = cA
	V = cB
	A = cC
	goto am
d:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = aZ
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(X))) = z
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = A
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 12
	a0 = 0
	goto c
an:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	W = cJ
	goto ao
ap:
	m.StepsLeft = b - 1
	Fn10596(m, z)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		aZ = 0
		goto d
	}
	goto aq
ar:
	m.StepsLeft = b - 1
	cN = Fn10600(m, z, V, A)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cO = m.G1
	if cO == aY {
		aZ = aY
		goto d
	}
	goto as
at:
	a0 = A
	goto c
E:
	a2 = base.B2i32(s != 1)
	if s != 1 {
		aC = s
		bq = B
		br = a2
		goto X
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(B)))
	c3 = *(*int32)(unsafe.Add(a, _consts[42]))
	C = c3
	t = c2
	Z = a2
	goto F
G:
	m.StepsLeft = b - 1
	c5 = Fn7530(m, C)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		d = C
		e = t
		f = Z
		g = 3
		goto a
	}
	D = c5
	goto H
I:
	c8 = *(*int32)(unsafe.Add(a, _consts[45]))
	E = c8
	goto J
K:
	da = m.G1
	if da == 2 {
		goto au
	}
	F = D
	ab = E
	G = t
av:
	di = m.G1
	if di == 2 {
		goto aw
	}
	ac = 0
ax:
	dp = m.G1
	a3 = 0
	if base.B2i32(dp == a3)|base.B2i32(ac == a3) != 0 {
		goto ay
	}
az:
	dr = m.G1
	if base.B2i32(dr == 0)|base.B2i32(ac == 1) != 0 {
		goto aA
	}
aB:
	du = m.G1
	if du == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dE = m.G1
	if dE == 1 {
		d = D
		e = t
		f = E
		g = 4
		goto a
	}
	a7 = a6
	goto L
au:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 12
	de = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aa)))
	dg = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	F = df
	ab = dg
	G = dh
	goto av
f:
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = a5
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 4
	dA = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = F
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = G
	dB = m.G2
	dC = m.G2
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dD + 12
	a6 = 0
	goto e
aw:
	dj = m.G2
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dl - 4
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	ac = do
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn10596(m, F)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == 1 {
		a5 = 0
		goto f
	}
	goto az
aA:
	m.StepsLeft = b - 1
	ds = Fn10600(m, F, ab, G)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	dt = m.G1
	if dt == a4 {
		a5 = a4
		goto f
	}
	goto aB
aC:
	a6 = G
	goto e
M:
	dG = *(*int32)(unsafe.Add(a, _consts[46]))
	u = dG
	goto N
O:
	dI = m.G1
	if dI == 2 {
		goto aD
	}
	I = h
	af = u
	ag = S
aE:
	dQ = m.G1
	if dQ == 2 {
		goto aF
	}
	ah = 0
aG:
	dX = m.G1
	a9 = 0
	if base.B2i32(dX == a9)|base.B2i32(ah == a9) != 0 {
		goto aH
	}
aI:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(ah == 1) != 0 {
		goto aJ
	}
aK:
	d2 = m.G1
	if d2 == 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ec = m.G1
	if ec == 1 {
		d = h
		e = u
		f = H
		g = 5
		goto a
	}
	goto P
aD:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 12
	dM = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(ae)))
	dO = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	I = dN
	af = dO
	ag = dP
	goto aE
h:
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = bb
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 + 4
	d8 = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = I
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ag
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 12
	goto g
aF:
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT - 4
	dU = m.G2
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	ah = dW
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn10596(m, I)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		bb = 0
		goto h
	}
	goto aI
aJ:
	m.StepsLeft = b - 1
	d0 = Fn10600(m, I, af, ag)
	a = m.M
	b = m.StepsLeft
	ba = 1
	d1 = m.G1
	if d1 == ba {
		bb = ba
		goto h
	}
	goto aK
Q:
	J = 0
	ee = m.G1
	if ee == 2 {
		goto aL
	}
	aj = h
	K = 3281
	ak = J
	L = 2262
	al = h
	bc = J
aM:
	ep = m.G1
	if ep == 2 {
		goto aN
	}
	am = J
aO:
	ew = m.G1
	if ew == 0 {
		goto aP
	}
	N = aj
	ao = ak
	v = bc
aQ:
	ey = m.G1
	if N != 0 {
		goto aR
	}
	bd = 1
aS:
	ap = 0
	ez = m.G1
	if base.B2i32(ez == ap)|base.B2i32(am == ap) != 0 {
		goto aT
	}
	be = ap
aU:
	if be != 0 {
		goto aV
	}
	aq = ao
aW:
	eC = m.G1
	if eC == 0 {
		goto aX
	}
	ar = N
	as = K
aY:
	eD = m.G1
	if base.B2i32(eD == 0)|base.B2i32(am == 1) != 0 {
		goto aZ
	}
a0:
	eG = m.G1
	if eG == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eQ = m.G1
	if eQ == 1 {
		d = h
		e = u
		f = H
		g = 6
		goto a
	}
	goto R
aL:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 24
	ei = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = *(*int32)(unsafe.Add(a, uint32(l)))
	ek = *(*int32)(unsafe.Add(a, uint32(l)+4))
	el = *(*int32)(unsafe.Add(a, uint32(l)+8))
	em = *(*int32)(unsafe.Add(a, uint32(l)+12))
	en = *(*int32)(unsafe.Add(a, uint32(l)+16))
	eo = *(*int32)(unsafe.Add(a, uint32(l)+20))
	aj = ej
	K = ek
	ak = el
	L = em
	al = en
	bc = eo
	goto aM
j:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = bl
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bk
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = v
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 24
	goto i
aN:
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es - 4
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	am = ev
	goto aO
aP:
	ex = m.G0
	j = ex - 32
	m.G0 = j
	an = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = an
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = aj
	N = base.B2i32(L == an)
	ao = an
	v = j
	goto aQ
aR:
	bd = ey
	goto aS
aT:
	be = bd
	goto aU
aV:
	bf = 0
	m.StepsLeft = b - 1
	eA = Fn7989(m, L, al, bf, -1)
	a = m.M
	b = m.StepsLeft
	eB = m.G1
	if eB == 1 {
		bi = N
		bj = K
		bk = ao
		bl = bf
		goto j
	}
	aq = eA
	goto aW
aX:
	bg = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(v)+28)) = bg
	ar = v + 8
	as = bg
	goto aY
aZ:
	m.StepsLeft = b - 1
	eE = Fn10979(m, 4974, ar, aq, as)
	a = m.M
	b = m.StepsLeft
	bh = 1
	eF = m.G1
	if eF == bh {
		bi = ar
		bj = as
		bk = aq
		bl = bh
		goto j
	}
	goto a0
a1:
	m.G0 = v + 32
	goto i
S:
	m.StepsLeft = b
	return h
U:
	av = 0
	eT = m.G1
	if eT == 2 {
		goto a2
	}
	P = O
	ax = av
	ay = av
a3:
	e1 = m.G1
	if e1 == 2 {
		goto a4
	}
	az = av
a5:
	e8 = m.G1
	bm = 0
	if base.B2i32(e8 == bm)|base.B2i32(az == bm) != 0 {
		goto a6
	}
	aA = P
a7:
	fb = m.G1
	if base.B2i32(fb == 0)|base.B2i32(az == 1) != 0 {
		goto a8
	}
a9:
	fd = m.G1
	if fd == 0 {
		goto ba
	}
bb:
	fn = m.G1
	if fn == 1 {
		d = O
		e = at
		f = au
		g = 7
		goto a
	}
	goto V
a2:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 12
	eX = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(eX)))
	eY = *(*int32)(unsafe.Add(a, uint32(aw)))
	eZ = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	e0 = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	P = eY
	ax = eZ
	ay = e0
	goto a3
k:
	fe = m.G2
	ff = *(*int32)(unsafe.Add(a, uint32(fe)))
	*(*int32)(unsafe.Add(a, uint32(ff))) = bp
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi + 4
	fj = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = bo
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = ay
	fk = m.G2
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm + 12
	goto bb
a4:
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 - 4
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	az = e7
	goto a5
a6:
	m.StepsLeft = b - 1
	e9 = Fn10738(m, P, ax, ay)
	a = m.M
	b = m.StepsLeft
	fa = m.G1
	if fa == 1 {
		bo = P
		bp = 0
		goto k
	}
	aA = e9
	goto a7
a8:
	m.StepsLeft = b - 1
	Fn5150(m, aA)
	a = m.M
	b = m.StepsLeft
	bn = 1
	fc = m.G1
	if fc == bn {
		bo = aA
		bp = bn
		goto k
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bs = 1
	fq = m.G1
	if fq == 2 {
		goto bc
	}
	Q = aC
	aE = bs
	aF = bs
bd:
	fy = m.G1
	if fy == 2 {
		goto be
	}
	aG = 0
bf:
	fF = m.G1
	bt = 0
	if base.B2i32(fF == bt)|base.B2i32(aG == bt) != 0 {
		goto bg
	}
	aH = Q
bh:
	fI = m.G1
	if base.B2i32(fI == 0)|base.B2i32(aG == 1) != 0 {
		goto bi
	}
bj:
	fK = m.G1
	if fK == 0 {
		goto bk
	}
bl:
	fU = m.G1
	if fU == 1 {
		d = aC
		e = bq
		f = br
		g = 8
		goto a
	}
	goto Z
bc:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 12
	fu = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(aD)))
	fw = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	fx = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	Q = fv
	aE = fw
	aF = fx
	goto bd
l:
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = bw
	fN = m.G2
	fO = m.G2
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(fN))) = fP + 4
	fQ = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = bv
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aF
	fR = m.G2
	fS = m.G2
	fT = *(*int32)(unsafe.Add(a, uint32(fS)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fT + 12
	goto bl
be:
	fz = m.G2
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fB - 4
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	aG = fE
	goto bf
bg:
	m.StepsLeft = b - 1
	fG = Fn10738(m, Q, aE, aF)
	a = m.M
	b = m.StepsLeft
	fH = m.G1
	if fH == 1 {
		bv = Q
		bw = 0
		goto l
	}
	aH = fG
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn5150(m, aH)
	a = m.M
	b = m.StepsLeft
	bu = 1
	fJ = m.G1
	if fJ == bu {
		bv = aH
		bw = bu
		goto l
	}
	goto bj
bk:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, bC, bD, bE, bF, bG, s, bH, bI, bJ, bK, bL, bM, aK, K, c int32
	var d, aL, p, bN, bO, bP, bQ, bR, bS, bT, e, bU, bV, aM, z, A int32
	var bW, bX, aN, ad, bY, bZ, b0, b1, b2, L, b3, b4, b5, b6, q, N int32
	var aO, ae, b7, b8, b9, ca, cb, cc, cd, af, ce, cf, O, cg, aP, ch int32
	var ci, f, cj, ag, ck, cl, aQ, cm, cn, aR, co, aS, aT, aU, cp, cq int32
	var cr, cs, ct, cu, P, cv, cw, cx, ah, cy, t, cz, aV, ai, cA, u int32
	var cB, cC, cD, cE, cF, Q, cG, cH, cI, cJ, aj, aW, aX, aY, cK, cL int32
	var cM, cN, cO, cP, cQ, ak, cR, cS, aZ, R, al, cT, a0, a1, a2, v int32
	var w, a3, am, S, a4, cU, a5, cV, an, a6, T, B, ao, ap, C, D int32
	var aq, ar, cW, a7, a8, cX, cY, U, a9, cZ, as, c0, V, W, c1, c2 int32
	var ba, c3, bb, bc, bd, c4, c5, c6, c7, c8, c9, X, da, db, dc, be int32
	var bf, dd, at, de, bg, au, df, dg, E, dh, di, dj, av, dk, Y, Z int32
	var dl, g, dm, dn, do, dp, dq, F, dr, ds, dt, du, dv, aw, ax, bh int32
	var bi, bj, dw, dx, dy, dz, dA, dB, dC, ay, dD, dE, bk, az, aA, dF int32
	var bl, bm, bn, bo, x, aB, aC, aD, bp, dG, bq, dH, aE, br, aa, aF int32
	var aG, G, aH, dI, bs, bt, dJ, dK, ab, dL, H, dM, bu, dN, bv, dO int32
	var bw, bx, dP, dQ, dR, dS, dT, dU, I, dV, dW, dX, by, dY, bz, r int32
	var h, dZ, d0, d1, i, d2, J, d3, d4, d5, bA, d6, d7, ac, d8, d9 int32
	var ea, bB, eb, aI, ec, ed, ee, ef, j, k, l, n, o, eg, eh, ei int32
	var ej, ek, el, y, em, en, eo int32
	_ = ed
	aJ = 0
	bC = m.G1
	if bC == 2 {
		goto o
	}
	aK = l0
	K = l1
	c = l2
	d = l3
	aL = l4
	p = aJ
p:
	bN = m.G1
	if bN == 2 {
		goto q
	}
	e = aJ
r:
	bU = m.G1
	if bU == 0 {
		goto s
	}
	z = aK
	A = aL
t:
	bW = m.G1
	if bW == 0 {
		goto u
	}
v:
	bX = m.G1
	aN = 0
	if base.B2i32(bX == aN)|base.B2i32(e == aN) != 0 {
		goto w
	}
	t = z
x:
	cz = m.G1
	if cz == 0 {
		goto y
	}
	ai = c
z:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(e == 1) != 0 {
		goto A
	}
	at = ai
B:
	de = m.G1
	if de == 0 {
		r = t
		h = at
		goto f
	}
	bg = t
	au = at
C:
	df = m.G1
	if df == 0 {
		goto D
	}
	E = bg
E:
	dh = m.G1
	if base.B2i32(dh == 0)|base.B2i32(e == 2) != 0 {
		goto F
	}
	av = au
G:
	dk = m.G1
	if dk == 0 {
		r = E
		h = av
		goto f
	}
	Y = E
	Z = av
g:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	bz = Z
I:
	r = Y
	h = bz
f:
	dZ = m.G1
	if base.B2i32(dZ == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
	i = d
K:
	d2 = m.G1
	if d2 != 0 {
		goto L
	}
	J = base.B2i32(i == 0)
M:
	d3 = m.G1
	if d3 == 0 {
		goto N
	}
O:
	d5 = m.G1
	if base.B2i32(d5 == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
	ac = r
Q:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(e == 6) != 0 {
		goto R
	}
	bB = ac
S:
	eb = m.G1
	if eb == 0 {
		goto h
	}
	aI = bB
T:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(e == 7) != 0 {
		goto U
	}
h:
	ef = m.G1
	if ef == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 24
	bG = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aK = bH
	K = bM
	c = bI
	d = bJ
	aL = bK
	p = bL
	goto p
a:
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = o
	ei = m.G2
	ej = m.G2
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	*(*int32)(unsafe.Add(a, uint32(ei))) = ek + 4
	el = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = n
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo + 24
	m.StepsLeft = b
	return 0
q:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	e = bT
	goto r
s:
	bV = m.G0
	aM = bV - 16
	m.G0 = aM
	z = 2
	A = aM
	goto t
u:
	switch c {
	case 0:
		Y = z
		Z = c
		goto g
	case 1:
		bg = z
		au = c
		goto C
	default:
	}
	goto v
w:
	ad = 0
	bY = m.G1
	if bY == 2 {
		goto W
	}
	q = c
	N = d
	aO = ad
	ae = ad
X:
	b7 = m.G1
	if b7 == 2 {
		goto Y
	}
	af = ad
Z:
	ce = m.G1
	if ce == 0 {
		goto aa
	}
	O = aO
ab:
	cg = m.G1
	aP = 0
	if base.B2i32(cg == aP)|base.B2i32(af == aP) != 0 {
		goto ac
	}
	f = O
ad:
	cj = m.G1
	if cj != 0 {
		goto ae
	}
	ag = base.B2i32(q <= 0)
af:
	ck = m.G1
	if ck == 0 {
		goto ag
	}
ah:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(af == 1) != 0 {
		goto ai
	}
aj:
	cn = m.G1
	if cn == 0 {
		goto ak
	}
d:
	co = m.G1
	if co == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cy = m.G1
	if cy == 1 {
		j = z
		k = c
		l = d
		n = p
		o = 0
		goto a
	}
	t = ah
	goto x
W:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 16
	b2 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	b4 = *(*int32)(unsafe.Add(a, uint32(L)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	q = b3
	N = b6
	aO = b4
	ae = b5
	goto X
i:
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = aU
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 4
	cu = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(P))) = q
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = aS
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aT
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 16
	ah = 0
	goto e
Y:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	af = cd
	goto Z
aa:
	cf = *(*int32)(unsafe.Add(a, _consts[41]))
	O = cf
	goto ab
ac:
	m.StepsLeft = b - 1
	ch = Fn3907(m, O, q)
	a = m.M
	b = m.StepsLeft
	ci = m.G1
	if ci == 1 {
		aS = O
		aT = ae
		aU = 0
		goto i
	}
	f = ch
	goto ad
ae:
	ag = ae
	goto af
ag:
	if ag != 0 {
		goto d
	}
	if N == 0 {
		goto d
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	Fn3911(m, f, 0, q, N, f)
	a = m.M
	b = m.StepsLeft
	aQ = 1
	cm = m.G1
	if cm == aQ {
		aS = f
		aT = ag
		aU = aQ
		goto i
	}
	goto aj
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if aR&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(f+12))) = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aR&-4161537 | q<<15
	ah = f
	goto e
al:
	ah = f
	goto e
y:
	aV = base.B2i32(c < 2)
	if c < 2 {
		Y = t
		Z = aV
		goto g
	}
	ai = aV
	goto z
A:
	u = 0
	cB = m.G1
	if cB == 2 {
		goto am
	}
	aj = t
	aW = u
	aX = u
	aY = u
an:
	cK = m.G1
	if cK == 2 {
		goto ao
	}
	ak = u
ap:
	cR = m.G1
	if cR == 0 {
		goto aq
	}
	v = aj
	w = aW
	a3 = u
	am = aX
	S = aY
	a4 = u
ar:
	cU = m.G1
	if cU == 0 {
		goto as
	}
	aq = v
	ar = w
at:
	cW = m.G1
	a7 = 0
	if base.B2i32(cW == a7)|base.B2i32(ak == a7) != 0 {
		goto au
	}
av:
	cY = m.G1
	if cY == 0 {
		goto aw
	}
	U = aq
	a9 = ar
ax:
	cZ = m.G1
	if cZ != 0 {
		goto ay
	}
	as = S + 12
az:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(ak == 1) != 0 {
		goto aA
	}
	ba = U
aB:
	c3 = m.G1
	if c3 == 0 {
		goto aC
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bf = 1
	dd = m.G1
	if dd == bf {
		j = t
		k = ai
		l = d
		n = p
		o = bf
		goto a
	}
	at = be
	goto B
am:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 16
	cF = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cF)))
	cG = *(*int32)(unsafe.Add(a, uint32(Q)))
	cH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	aj = cG
	aW = cH
	aX = cJ
	aY = cI
	goto an
k:
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = bd
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 + 4
	c9 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(X))) = bb
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = am
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 16
	be = 0
	goto j
ao:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 4
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	ak = cQ
	goto ap
aq:
	cS = m.G0
	aZ = 16
	R = cS - aZ
	m.G0 = R
	al = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = aj
	cT = *(*int32)(unsafe.Add(a, uint32(al+8)))
	a0 = *(*int32)(unsafe.Add(a, uint32(cT+aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = a1 & 2147418113
	v = a0
	w = a2
	a3 = base.B2i32(a2 == 858980353)
	am = al
	S = R
	a4 = a1
	goto ar
as:
	if a3 != 0 {
		C = v
		D = w
		goto b
	}
	if w == 1145307137 {
		C = v
		D = w
		goto b
	}
	if a4&2 == 0 {
		goto aD
	}
	T = v
	B = w
aE:
	if B == 858980353 {
		C = T
		D = B
		goto b
	}
	ao = base.B2i32(B == 1145307137)
	if B == 1145307137 {
		C = T
		D = ao
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(T-4)))
	if ap != 0 {
		U = ap
		a9 = ao
		goto ax
	}
	C = ap
	D = ao
b:
	aq = C
	ar = D
	goto at
aD:
	a5 = v
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a5-4)))
	an = cV & -4
	a6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if a6&2 == 0 {
		a5 = an
		goto aF
	}
	T = an
	B = a6 & 2147418113
	goto aE
au:
	a8 = 0
	m.StepsLeft = b - 1
	Fn10759(m, 25235016, 2, a8)
	a = m.M
	b = m.StepsLeft
	cX = m.G1
	if cX == 1 {
		bb = aq
		bc = ar
		bd = a8
		goto k
	}
	goto av
aw:
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	as = a9
	goto az
aA:
	V = 1
	W = 0
	m.StepsLeft = b - 1
	c1 = Fn10970(m, am, U, V, as, W, W, W, W, V)
	a = m.M
	b = m.StepsLeft
	c2 = m.G1
	if c2 == V {
		bb = U
		bc = as
		bd = V
		goto k
	}
	ba = c1
	goto aB
aC:
	m.G0 = S + 16
	be = ba
	goto j
D:
	dg = *(*int32)(unsafe.Add(a, uint32(d)))
	E = dg
	goto E
F:
	m.StepsLeft = b - 1
	di = Fn10971(m, E)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		j = E
		k = au
		l = d
		n = p
		o = 2
		goto a
	}
	av = di
	goto G
H:
	g = 0
	dm = m.G1
	if dm == 2 {
		goto aG
	}
	aw = g
	ax = g
	bh = g
	bi = g
	bj = g
aH:
	dw = m.G1
	if dw == 2 {
		goto aI
	}
	ay = g
aJ:
	dD = m.G1
	if dD == 0 {
		goto aK
	}
	bo = g
	x = bh
	aB = bi
	aC = g
	aD = bj
	bp = g
aL:
	dG = m.G1
	if dG == 0 {
		goto aM
	}
	aH = x
aN:
	dI = m.G1
	bs = 0
	if base.B2i32(dI == bs)|base.B2i32(ay == bs) != 0 {
		goto aO
	}
aP:
	dK = m.G1
	if dK == 0 {
		goto aQ
	}
	ab = aH
aR:
	dL = m.G1
	if base.B2i32(dL == 0)|base.B2i32(ay == 1) != 0 {
		goto aS
	}
	bv = ab
aT:
	dO = m.G1
	if dO == 0 {
		goto aU
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	dY = m.G1
	if dY == 1 {
		j = Y
		k = Z
		l = d
		n = p
		o = 3
		goto a
	}
	bz = by
	goto I
aG:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 20
	dq = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(F)))
	ds = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dt = *(*int32)(unsafe.Add(a, uint32(F)+8))
	du = *(*int32)(unsafe.Add(a, uint32(F)+12))
	dv = *(*int32)(unsafe.Add(a, uint32(F)+16))
	aw = dr
	ax = ds
	bh = dt
	bi = dv
	bj = du
	goto aH
m:
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = bx
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 4
	dU = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(dU)))
	*(*int32)(unsafe.Add(a, uint32(I))) = aw
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = aB
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 20
	by = 0
	goto l
aI:
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz - 4
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	ay = dC
	goto aJ
aK:
	dE = m.G0
	bk = 16
	az = dE - bk
	m.G0 = az
	aA = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	dF = *(*int32)(unsafe.Add(a, uint32(aA+8)))
	bl = *(*int32)(unsafe.Add(a, uint32(dF+bk)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = bm & 2147418113
	bo = base.B2i32(bn == 858980353)
	x = bl
	aB = aA
	aC = bn
	aD = az
	bp = bm
	goto aL
aM:
	if bo != 0 {
		G = x
		goto c
	}
	if aC == 1145307137 {
		G = x
		goto c
	}
	if bp&2 == 0 {
		goto aV
	}
	aa = x
	aF = aC
aW:
	if aF == 858980353 {
		G = aa
		goto c
	}
	if aF == 1145307137 {
		G = aa
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aa-4)))
	if aG != 0 {
		ab = aG
		goto aR
	}
	G = aG
c:
	aH = G
	goto aN
aV:
	bq = x
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = *(*int32)(unsafe.Add(a, uint32(bq-4)))
	aE = dH & -4
	br = *(*int32)(unsafe.Add(a, uint32(aE)))
	if br&2 == 0 {
		bq = aE
		goto aX
	}
	aa = aE
	aF = br & 2147418113
	goto aW
aO:
	bt = 0
	m.StepsLeft = b - 1
	Fn10759(m, 25235016, 2, bt)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		bw = aH
		bx = bt
		goto m
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	H = 0
	m.StepsLeft = b - 1
	dM = Fn10970(m, aB, ab, aw, ax, H, H, H, H, H)
	a = m.M
	b = m.StepsLeft
	bu = 1
	dN = m.G1
	if dN == bu {
		bw = ab
		bx = bu
		goto m
	}
	bv = dM
	goto aT
aU:
	m.G0 = aD + 16
	by = bv
	goto l
J:
	m.StepsLeft = b - 1
	d0 = Fn5914(m, K, h)
	a = m.M
	b = m.StepsLeft
	d1 = m.G1
	if d1 == 1 {
		j = r
		k = h
		l = d
		n = p
		o = 4
		goto a
	}
	i = d0
	goto K
L:
	J = p
	goto M
N:
	if J != 0 {
		goto n
	}
	if i&3 != 0 {
		goto n
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if d4&31 == 7 {
		aI = r
		goto T
	}
n:
	*(*int32)(unsafe.Add(a, uint32(A))) = r
	goto O
P:
	bA = 1
	m.StepsLeft = b - 1
	d6 = Fn3909(m, bA, A)
	a = m.M
	b = m.StepsLeft
	d7 = m.G1
	if d7 == bA {
		j = r
		k = h
		l = i
		n = J
		o = 5
		goto a
	}
	ac = d6
	goto Q
R:
	m.StepsLeft = b - 1
	d9 = Fn5930(m, K, h, ac)
	a = m.M
	b = m.StepsLeft
	ea = m.G1
	if ea == 1 {
		j = ac
		k = h
		l = i
		n = J
		o = 6
		goto a
	}
	bB = d9
	goto S
U:
	m.StepsLeft = b - 1
	ed = Fn3927(m, i, aI)
	a = m.M
	b = m.StepsLeft
	ee = m.G1
	if ee == 1 {
		j = aI
		k = h
		l = i
		n = J
		o = 7
		goto a
	}
	goto h
V:
	m.G0 = A + 16
	m.StepsLeft = b
	return 2
}
func Fn4960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, aq, ar, as, at, au, g, av, aw, ax, ay, az, aA, c, d, y int32
	var z, S, n, aB, aC, aD, aE, aF, aG, aH, h, aI, i, aJ, aK, T int32
	var U, V, A, e, aL, J, W, aM, X, aN, aO, aP, Y, aQ, Z, aa int32
	var aR, K, o, B, aS, aT, aU, ab, aV, ac, j, aW, p, aX, C, k int32
	var ad, aY, aZ, L, a0, a1, a2, a3, a4, N, a5, a6, a7, q, ae, af int32
	var a8, a9, ba, bb, bc, bd, be, ag, bf, ah, bg, D, E, bh, ai, O int32
	var bi, bj, f, bk, P, aj, bl, ak, al, bm, bn, bo, bp, bq, br, Q int32
	var bs, bt, bu, am, bv, an, F, bw, bx, by, ao, ap, R, bz, r, G int32
	var H, I, bA, bB, bC, s, t, u, v, w, bD, bE, bF, bG, bH, bI int32
	var l, bJ, bK, bL int32
	x = 0
	aq = m.G1
	if aq == 2 {
		goto d
	}
	c = l0
	d = l1
	y = l2
	z = l3
	S = x
	n = x
e:
	aB = m.G1
	if aB == 2 {
		goto f
	}
	h = x
g:
	aI = m.G1
	if aI != 0 {
		goto h
	}
	i = base.B2i32(c == 0)
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	V = x
	A = i
	e = n
k:
	aL = m.G1
	if aL == 0 {
		goto l
	}
m:
	aM = m.G1
	X = 0
	if base.B2i32(aM == X)|base.B2i32(h == X) != 0 {
		goto n
	}
o:
	aO = m.G1
	if aO == 0 {
		goto p
	}
q:
	aP = m.G1
	if aP == 0 {
		goto r
	}
	o = c
	B = A
s:
	aS = m.G1
	if aS|B == 0 {
		j = o >> 1
		goto t
	}
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(h == 1) != 0 {
		goto u
	}
	ac = o
v:
	j = ac
t:
	aW = m.G1
	if aW != 0 {
		goto w
	}
	p = base.B2i32(j <= 0)
x:
	aX = m.G1
	if aX == 0 {
		goto y
	}
	C = j
	k = d
z:
	ad = 1
	aY = m.G1
	if aY|C == 0 {
		F = k<<(uint(ad)%32) | ad
		goto A
	}
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(h == 2) != 0 {
		goto B
	}
	an = C
C:
	F = an
A:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(h == 3) != 0 {
		goto D
	}
E:
	by = m.G1
	if by != 0 {
		goto F
	}
	ao = 0
G:
	ap = F
	R = ao
H:
	bz = m.G1
	if bz == 0 {
		goto I
	}
	r = ap
	G = R
	H = p
	I = e
b:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
K:
	bC = m.G1
	if bC == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 24
	au = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+12))
	az = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	c = av
	d = aw
	y = ax
	z = ay
	S = az
	n = aA
	goto e
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = w
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = v
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 24
	m.StepsLeft = b
	return 0
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 4
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	h = aH
	goto g
h:
	i = S
	goto i
j:
	if i != 0 {
		r = c
		G = d
		H = i
		I = n
		goto b
	}
	if c&3 != 0 {
		r = c
		G = d
		H = i
		I = n
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK&31 != 12 {
		r = c
		G = d
		H = i
		I = n
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = T & -2
	V = U
	A = U
	e = T
	goto k
l:
	J = V
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J == 27746648 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if W != 0 {
		J = W
		goto M
	}
	goto m
n:
	m.StepsLeft = b - 1
	Fn5019(m, A, 27746648)
	a = m.M
	b = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		s = c
		t = d
		u = A
		v = e
		w = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Y = c + 20
	if e&1 == 0 {
		goto N
	}
	Z = Y
O:
	m.StepsLeft = b - 1
	aa = Fn3937(m, y, z)
	a = m.M
	b = m.StepsLeft
	if aa == 2 {
		goto P
	}
	K = aa
Q:
	o = K
	B = base.B2i32(K&1 == 0)
	goto s
N:
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = aQ
	goto O
P:
	aR = *(*int32)(unsafe.Add(a, uint32(Z+4)))
	K = aR
	goto Q
u:
	m.StepsLeft = b - 1
	aU = Fn7346(m, o)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aV = m.G1
	if aV == ab {
		s = o
		t = d
		u = B
		v = e
		w = ab
		goto a
	}
	ac = aU
	goto v
w:
	p = B
	goto x
y:
	if p != 0 {
		ap = j
		R = d
		goto H
	}
	C = base.B2i32(1073741824 < uint32(j))
	k = j - 1
	goto z
B:
	L = 0
	a0 = m.G1
	if a0 == 2 {
		goto R
	}
	q = k
	ae = L
	af = L
S:
	a8 = m.G1
	if a8 == 2 {
		goto T
	}
	ag = L
U:
	bf = m.G1
	if bf == 0 {
		goto V
	}
	D = ae
	E = af
W:
	bh = m.G1
	ai = 0
	if base.B2i32(bh == ai)|base.B2i32(ag == ai) != 0 {
		goto X
	}
	f = D
Y:
	bk = m.G1
	if bk == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bv = m.G1
	if bv == 1 {
		s = C
		t = k
		u = p
		v = e
		w = 2
		goto a
	}
	an = am
	goto C
R:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 12
	a4 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	a6 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(N)+8))
	q = a5
	ae = a6
	af = a7
	goto S
aa:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = q
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = E
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 12
	am = 0
	goto c
T:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ag = be
	goto U
V:
	ah = q >> 31
	bg = *(*int32)(unsafe.Add(a, _consts[16]))
	D = bg
	E = ah ^ q - ah
	goto W
X:
	O = 1
	m.StepsLeft = b - 1
	bi = Fn4117(m, D, O, O)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == O {
		goto aa
	}
	f = bi
	goto Y
Z:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if P&16384 != 0 {
		goto ab
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = E
	ak = P
	al = 1
ac:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = al
	if q < 0 {
		goto ad
	}
ae:
	am = f
	goto c
ab:
	aj = P&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	ak = aj
	al = E
	goto ac
ad:
	*(*int32)(unsafe.Add(a, uint32(f))) = ak & -8193
	goto ae
D:
	m.StepsLeft = b - 1
	Fn3924(m, y, z, F)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		s = F
		t = k
		u = p
		v = e
		w = 3
		goto a
	}
	goto E
F:
	ao = k
	goto G
I:
	m.StepsLeft = b
	return R
J:
	m.StepsLeft = b - 1
	Fn5020(m, r, 25166915)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		s = r
		t = G
		u = H
		v = I
		w = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, bF, bG, bH, bI, bJ, E, bK, bL, bM, bN, u, F, G, aO, bO int32
	var bP, bQ, bR, bS, bT, bU, h, bV, bW, aP, aQ, i, c, bX, aR, aS int32
	var aT, bY, H, af, ag, ah, ai, aj, bZ, aU, b0, b1, b2, b3, b4, aV int32
	var b5, b6, ak, I, b7, b8, b9, ca, cb, cc, cd, aW, ce, cf, aX, cg int32
	var aY, ch, ci, cj, ck, cl, cm, cn, co, aZ, cp, cq, cr, cs, ct, J int32
	var e, K, cu, cv, L, cw, cx, cy, cz, cA, N, cB, cC, cD, cE, O int32
	var al, am, an, cF, cG, cH, cI, cJ, cK, cL, ao, cM, cN, P, cO, a0 int32
	var a1, cP, cQ, v, cR, cS, cT, cU, ap, aq, ar, cV, cW, a2, cX, a3 int32
	var cY, a4, a5, a6, a7, a8, cZ, c0, c1, c2, c3, c4, Q, c5, c6, c7 int32
	var a9, ba, c8, as, c9, da, R, w, db, dc, dd, S, de, T, k, df int32
	var at, dg, dh, di, dj, dk, l, dl, dm, dn, do, dp, dq, j, U, au int32
	var V, bb, bc, dr, ds, dt, du, dv, dw, dx, bd, dy, dz, be, W, d int32
	var dA, bf, bg, dB, bh, av, aw, ax, dC, bi, dD, dE, ay, dF, dG, dH int32
	var az, dI, dJ, dK, dL, dM, dN, dO, n, dP, dQ, dR, bj, dS, bk, dT int32
	var x, dU, aA, dV, dW, dX, dY, dZ, X, d0, d1, d2, d3, f, y, bl int32
	var bm, d4, d5, d6, d7, d8, d9, ea, o, eb, ec, ed, z, Y, ee, bn int32
	var ef, eg, Z, eh, ei, p, ej, ek, bo, el, g, em, aB, en, aC, bp int32
	var aD, eo, ep, eq, aE, er, aF, bq, es, br, aa, et, eu, ev, ew, aG int32
	var ex, ey, ez, A, B, C, D, eA, eB, eC, eD, eE, eF, ab, eG, eH int32
	var eI, bs, eJ, aH, eK, bt, bu, bv, eL, eM, bw, bx, ac, by, eN, aI int32
	var eO, bz, eP, eQ, eR, eS, eT, aJ, eU, eV, eW, ad, aK, aL, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, bA, bB, e5, e6, bC, e7, e8, e9, fa, fb int32
	var fc, fd, aM, fe, ff, fg, bD, fh, bE, fi, q, r, s, t, fj, fk int32
	var fl, fm, fn, fo, ae, fp, fq, fr int32
	aN = 0
	bF = m.G1
	if bF == 2 {
		goto k
	}
	u = l0
	F = l1
	G = l2
	aO = aN
l:
	bO = m.G1
	if bO == 2 {
		goto m
	}
	h = aN
n:
	bV = m.G1
	if bV == 0 {
		goto o
	}
	i = G
	c = aO
p:
	bX = m.G1
	if bX == 0 {
		goto q
	}
	ah = u
	ai = F
	aj = i
r:
	bZ = m.G1
	aU = 0
	if base.B2i32(bZ == aU)|base.B2i32(h == aU) != 0 {
		goto s
	}
t:
	ct = m.G1
	if ct == 0 {
		goto u
	}
	J = ah
	e = ai
	K = aj
v:
	cu = m.G1
	if cu == 0 {
		goto w
	}
x:
	cv = m.G1
	if base.B2i32(cv == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	as = J
z:
	c9 = m.G1
	if c9 == 0 {
		goto A
	}
	R = as
	w = K
B:
	db = m.G1
	if base.B2i32(db == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	S = R
D:
	de = m.G1
	if de == 0 {
		goto E
	}
	T = S
	k = w
F:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(h == 3) != 0 {
		goto G
	}
	bk = T
H:
	dT = m.G1
	if dT != 0 {
		goto I
	}
	x = c + 31
J:
	dU = m.G1
	if base.B2i32(dU == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
	aH = e
L:
	eK = m.G1
	if eK == 0 {
		bx = x
		ac = aH
		by = k
		goto M
	}
	bt = x
	bu = aH
	bv = k
N:
	eL = m.G1
	if eL == 0 {
		goto O
	}
	bw = bu
P:
	bx = bt
	ac = bw
	by = bv
M:
	eN = m.G1
	if eN != 0 {
		goto Q
	}
	aI = c + 20
R:
	eO = m.G1
	if base.B2i32(eO == 0)|base.B2i32(h == 5) != 0 {
		goto S
	}
	bE = ac
T:
	fi = m.G1
	if fi == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 16
	bJ = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	bL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	u = bK
	F = bN
	G = bL
	aO = bM
	goto l
a:
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fk))) = t
	fl = m.G2
	fm = m.G2
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fn + 4
	fo = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(fo)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = q
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = c
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr + 16
	m.StepsLeft = b
	return 0
m:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	h = bU
	goto n
o:
	bW = m.G0
	aP = bW - 48
	m.G0 = aP
	if G != 0 {
		goto V
	}
	aQ = 2
W:
	i = aQ
	c = aP
	goto p
V:
	aQ = G
	goto W
q:
	if F != 0 {
		J = u
		e = F
		K = i
		goto v
	}
	if i == 2 {
		H = 25403579
		af = i
		goto c
	}
	aR = i + 16
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	aT = base.B2i32(aS&32 == 0)
	if aS&32 == 0 {
		H = aR
		af = aT
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aR)))
	H = bY
	af = aT
c:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	if u != 0 {
		goto X
	}
	ag = 25355046
Y:
	*(*int32)(unsafe.Add(a, uint32(c))) = ag
	ah = ag
	ai = H
	aj = af
	goto r
X:
	ag = u
	goto Y
s:
	b0 = m.G1
	if b0 == 2 {
		goto Z
	}
	ak = 25341788
	I = c
aa:
	b7 = m.G1
	if b7 == 2 {
		goto ab
	}
	aW = 0
ac:
	ce = m.G1
	if ce == 0 {
		goto ad
	}
ae:
	cg = m.G1
	aY = 0
	if base.B2i32(cg == aY)|base.B2i32(aW == aY) != 0 {
		goto af
	}
ag:
	ci = m.G1
	if ci == 0 {
		goto ah
	}
ai:
	cs = m.G1
	if cs == 1 {
		q = ah
		r = ai
		s = aj
		t = 0
		goto a
	}
	goto t
Z:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	ak = b5
	I = b6
	goto aa
aj:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ak
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = I
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	goto ai
ab:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aW = cd
	goto ac
ad:
	cf = m.G0
	aX = cf - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = I
	goto ae
af:
	m.StepsLeft = b - 1
	Fn5007(m, ak, I)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto aj
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = K
	goto x
y:
	L = 0
	cw = m.G1
	if cw == 2 {
		goto ak
	}
	O = J
	al = L
	am = L
	an = L
al:
	cF = m.G1
	if cF == 2 {
		goto am
	}
	ao = L
an:
	cM = m.G1
	if cM == 0 {
		goto ao
	}
	P = O
ap:
	cO = m.G1
	a0 = 0
	if base.B2i32(cO == a0)|base.B2i32(ao == a0) != 0 {
		goto aq
	}
ar:
	cQ = m.G1
	if cQ == 0 {
		goto as
	}
	v = P
at:
	cR = m.G1
	if cR == 0 {
		goto au
	}
	ap = al
	aq = am
	ar = an
av:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(ao == 1) != 0 {
		goto aw
	}
	a3 = v
ax:
	cY = m.G1
	if cY == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ba = 1
	c8 = m.G1
	if c8 == ba {
		q = J
		r = e
		s = K
		t = ba
		goto a
	}
	as = a9
	goto z
ak:
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz - 16
	cA = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(N)))
	cC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(N)+8))
	cE = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = cB
	al = cE
	am = cC
	an = cD
	goto al
e:
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = a8
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 4
	c4 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = a4
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a7
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = a5
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 16
	a9 = 0
	goto d
am:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 4
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	ao = cL
	goto an
ao:
	if O != 0 {
		v = O
		goto at
	}
	cN = *(*int32)(unsafe.Add(a, _consts[7]))
	P = cN
	goto ap
aq:
	a1 = 0
	m.StepsLeft = b - 1
	Fn4979(m, P, 25234939, a1)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		a4 = P
		a5 = al
		a6 = am
		a7 = an
		a8 = a1
		goto e
	}
	goto ar
as:
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cS = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	cT = Fn12614(m, v)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cU = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	ap = cT
	aq = cU
	ar = cS
	goto av
aw:
	m.StepsLeft = b - 1
	cW = Fn9412(m, ar, v, ap, aq)
	a = m.M
	b = m.StepsLeft
	a2 = 1
	cX = m.G1
	if cX == a2 {
		a4 = v
		a5 = ap
		a6 = aq
		a7 = ar
		a8 = a2
		goto e
	}
	a3 = cW
	goto ax
ay:
	a9 = a3
	goto d
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	da = *(*int32)(unsafe.Add(a, _consts[47]))
	R = da
	w = c + 44
	goto B
C:
	m.StepsLeft = b - 1
	dc = Fn9322(m, R, e, w)
	a = m.M
	b = m.StepsLeft
	dd = m.G1
	if dd == 1 {
		q = R
		r = e
		s = w
		t = 2
		goto a
	}
	S = dc
	goto D
E:
	if S != 0 {
		bt = S
		bu = e
		bv = w
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	T = c + 31
	k = c + 16
	goto F
G:
	at = 0
	dg = m.G1
	if dg == 2 {
		goto az
	}
	j = T
	U = 13
	au = 25293798
	V = k
	bb = at
	bc = at
aA:
	dr = m.G1
	if dr == 2 {
		goto aB
	}
	bd = at
aC:
	dy = m.G1
	if dy == 0 {
		goto aD
	}
	W = bb
	d = bc
aE:
	dA = m.G1
	if dA == 0 {
		goto aF
	}
	aw = U
	ax = W
aG:
	dC = m.G1
	bi = 0
	if base.B2i32(dC == bi)|base.B2i32(bd == bi) != 0 {
		goto aH
	}
	ay = ax
aI:
	dF = m.G1
	if dF == 0 {
		goto aJ
	}
aK:
	az = ay
f:
	dI = m.G1
	if dI == 0 {
		goto aL
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dS = m.G1
	if dS == 1 {
		q = T
		r = e
		s = k
		t = 3
		goto a
	}
	bk = bj
	goto H
az:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 24
	dk = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(l)))
	dm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(l)+8))
	do = *(*int32)(unsafe.Add(a, uint32(l)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(l)+16))
	dq = *(*int32)(unsafe.Add(a, uint32(l)+20))
	j = dl
	U = dm
	au = dn
	V = do
	bb = dq
	bc = dp
	goto aA
aM:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = 0
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = aw
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ax
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 24
	bj = 0
	goto g
aB:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 4
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	bd = dx
	goto aC
aD:
	dz = m.G0
	be = dz - 32
	m.G0 = be
	W = base.B2i32(j == 0)
	d = be
	goto aE
aF:
	if W == 0 {
		goto aN
	}
	bg = W
aO:
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	dB = 520
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(dB)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 4382
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bh
	if j != 0 {
		goto aP
	}
	av = bh
aQ:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = av
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = av
	aw = d + 4
	ax = bg
	goto aG
aN:
	bf = -1
	if U <= 0 {
		az = bf
		goto f
	}
	bg = bf
	goto aO
aP:
	av = U - 1
	goto aQ
aH:
	m.StepsLeft = b - 1
	dD = Fn9299(m, aw, au, V)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		goto aM
	}
	ay = dD
	goto aI
aJ:
	if j == 0 {
		az = ay
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dH = 0
	*(*uint8)(unsafe.Add(a, uint32(dG))) = uint8(dH)
	goto aK
aL:
	m.G0 = d + 32
	bj = az
	goto g
I:
	x = bk
	goto J
K:
	aA = 0
	dV = m.G1
	if dV == 2 {
		goto aR
	}
	f = e
	y = x
	bl = aA
	bm = aA
aS:
	d4 = m.G1
	if d4 == 2 {
		goto aT
	}
	o = aA
aU:
	eb = m.G1
	if eb == 0 {
		goto aV
	}
	z = bl
	Y = bm
aW:
	ee = m.G1
	bn = 0
	if base.B2i32(ee == bn)|base.B2i32(o == bn) != 0 {
		goto aX
	}
	Z = y
aY:
	eh = m.G1
	if eh == 0 {
		goto aZ
	}
	p = Y
a0:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(o == 1) != 0 {
		goto a1
	}
	g = Z
a2:
	em = m.G1
	if em != 0 {
		goto a3
	}
	aB = base.B2i32(f != 26)
a4:
	en = m.G1
	if en == 0 {
		goto a5
	}
	aD = aB
a6:
	eo = m.G1
	if base.B2i32(eo == 0)|base.B2i32(o == 2) != 0 {
		goto a7
	}
	aE = aD
a8:
	er = m.G1
	if er == 0 {
		aa = aE
		goto a9
	}
	aF = aE
h:
	bq = 1
	es = m.G1
	if es != 0 {
		goto ba
	}
	br = f<<(uint(bq)%32) | bq
bb:
	aa = br
a9:
	et = m.G1
	if base.B2i32(et == 0)|base.B2i32(o == 3) != 0 {
		goto bc
	}
bd:
	ev = m.G1
	if ev == 0 {
		goto be
	}
	aG = aa
bf:
	ex = m.G1
	if base.B2i32(ex == 0)|base.B2i32(o == 4) != 0 {
		goto bg
	}
bh:
	ez = m.G1
	if ez == 0 {
		goto bi
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eJ = m.G1
	if eJ == 1 {
		q = x
		r = e
		s = k
		t = 4
		goto a
	}
	aH = bs
	goto L
aR:
	dW = m.G2
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = dY - 16
	dZ = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d0 = *(*int32)(unsafe.Add(a, uint32(X)))
	d1 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	f = d0
	y = d3
	bl = d1
	bm = d2
	goto aS
b:
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(eB))) = D
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 4
	eF = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = f
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = C
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI + 16
	bs = 0
	goto i
aT:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 4
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	o = ea
	goto aU
aV:
	ec = *(*int32)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	ed = Fn12614(m, y)
	a = m.M
	b = m.StepsLeft
	z = ec
	Y = ed
	goto aW
aX:
	m.StepsLeft = b - 1
	ef = Fn9884(m, y, Y)
	a = m.M
	b = m.StepsLeft
	eg = m.G1
	if eg == 1 {
		A = y
		B = z
		C = Y
		D = 0
		goto b
	}
	Z = ef
	goto aY
aZ:
	ei = *(*int32)(unsafe.Add(a, _consts[49]))
	p = ei
	goto a0
a1:
	m.StepsLeft = b - 1
	ek = Fn4335(m, z, Z, p)
	a = m.M
	b = m.StepsLeft
	bo = 1
	el = m.G1
	if el == bo {
		A = Z
		B = z
		C = p
		D = bo
		goto b
	}
	g = ek
	goto a2
a3:
	aB = z
	goto a4
a5:
	if aB != 0 {
		goto bj
	}
	aC = 28500568
bk:
	*(*int32)(unsafe.Add(a, uint32(aC))) = g
	aF = aC
	goto h
bl:
	bp = base.B2i32(0 <= f+1073741824)
	if 0 <= f+1073741824 {
		aF = bp
		goto h
	}
	aD = bp
	goto a6
bj:
	if f != 6 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = g
	aC = 28500564
	goto bk
a7:
	m.StepsLeft = b - 1
	ep = Fn4138(m, f)
	a = m.M
	b = m.StepsLeft
	eq = m.G1
	if eq == 1 {
		A = g
		B = aD
		C = p
		D = 2
		goto b
	}
	aE = ep
	goto a8
ba:
	br = aF
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn10674(m, g, 25226115, aa)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		A = g
		B = aa
		C = p
		D = 3
		goto b
	}
	goto bd
be:
	ew = *(*int32)(unsafe.Add(a, _consts[47]))
	aG = ew
	goto bf
bg:
	m.StepsLeft = b - 1
	Fn9331(m, aG, f, g)
	a = m.M
	b = m.StepsLeft
	ey = m.G1
	if ey == 1 {
		A = g
		B = aG
		C = p
		D = 4
		goto b
	}
	goto bh
bi:
	bs = g
	goto i
O:
	eM = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bw = eM
	goto P
Q:
	aI = bx
	goto R
S:
	bz = 2
	eP = m.G1
	if eP == bz {
		goto bm
	}
	ad = bz
	aK = aI
	aL = ac
bn:
	eX = m.G1
	eY = m.G1
	if eY == 2 {
		goto bo
	}
	bA = 0
bp:
	if base.B2i32(eX == 0)|base.B2i32(bA == 0) != 0 {
		goto bq
	}
	bC = ad
br:
	e7 = m.G1
	if e7 == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	fh = m.G1
	if fh == 1 {
		q = aI
		r = ac
		s = by
		t = 5
		goto a
	}
	bE = bD
	goto T
bm:
	eQ = m.G2
	eR = m.G2
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	*(*int32)(unsafe.Add(a, uint32(eQ))) = eS - 12
	eT = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(eT)))
	eU = *(*int32)(unsafe.Add(a, uint32(aJ)))
	eV = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	ad = eU
	aK = eV
	aL = eW
	goto bn
bt:
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = bB
	fa = m.G2
	fb = m.G2
	fc = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fc + 4
	fd = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = ad
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = aK
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = aL
	fe = m.G2
	ff = m.G2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(fe))) = fg + 12
	bD = 0
	goto j
bo:
	eZ = m.G2
	e0 = m.G2
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	*(*int32)(unsafe.Add(a, uint32(eZ))) = e1 - 4
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	bA = e4
	goto bp
bq:
	bB = 0
	m.StepsLeft = b - 1
	e5 = Fn7551(m, ad, aK, aL, bB)
	a = m.M
	b = m.StepsLeft
	e6 = m.G1
	if e6 == 1 {
		goto bt
	}
	bC = e5
	goto br
bs:
	bD = bC
	goto j
U:
	m.G0 = c + 48
	m.StepsLeft = b
	return bE
}
func Fn5169(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aN, aO, aP, aQ, aR, g, aS, aT, aU, aV, aW, aX, d, f, V int32
	var W, X, Y, aY, aZ, a0, a1, a2, a3, a4, j, a5, a6, Z, c, a7 int32
	var aa, D, ab, ac, ad, ae, a8, a9, af, ba, E, F, q, r, bb, ag int32
	var bc, bd, e, be, bf, ah, bg, bh, bi, bj, bk, ai, bl, bm, s, aj int32
	var bn, bo, G, bp, bq, br, bs, bt, bu, bv, bw, ak, bx, by, al, bz int32
	var bA, bB, bC, bD, bE, bF, am, bG, bH, bI, an, ao, bJ, H, bK, t int32
	var bL, bM, k, bN, l, bO, bP, bQ, bR, bS, u, bT, bU, bV, bW, n int32
	var ap, aq, ar, bX, bY, bZ, b0, b1, b2, b3, as, b4, b5, at, au, av int32
	var aw, b6, ax, ay, az, b7, b8, b9, I, aA, J, K, L, aB, aC, N int32
	var ca, aD, cb, cc, cd, ce, cf, cg, ch, ci, v, cj, ck, cl, aE, cm int32
	var O, cn, w, P, co, aF, Q, cp, cq, cr, cs, ct, cu, aG, aH, R int32
	var o, aI, cv, cw, S, cx, aJ, T, U, aK, cy, p, cz, cA, x, cB int32
	var cC, aL, aM, cD, y, z, A, B, C, cE, cF, cG, cH, cI, cJ, h int32
	var cK, cL, cM int32
	_ = cq
	i = 0
	aN = m.G1
	if aN == 2 {
		goto f
	}
	d = l0
	f = l1
	V = i
	W = i
	X = i
	Y = i
g:
	aY = m.G1
	if aY == 2 {
		goto h
	}
	j = i
i:
	a5 = m.G1
	if a5 == 0 {
		goto j
	}
	c = V
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	F = W
	q = X
	r = Y
m:
	bb = m.G1
	ag = 0
	if base.B2i32(bb == ag)|base.B2i32(j == ag) != 0 {
		goto n
	}
	e = F
o:
	be = m.G1
	if be == 0 {
		goto p
	}
q:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(j == 1) != 0 {
		goto r
	}
	H = q
s:
	bK = m.G1
	if bK != 0 {
		goto t
	}
	t = base.B2i32(H == 0)
u:
	bL = m.G1
	if bL == 0 {
		goto v
	}
	k = d
w:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
	O = f
y:
	cn = m.G1
	if cn == 0 {
		goto z
	}
	w = k
	P = O
A:
	co = m.G1
	if co == 0 {
		goto B
	}
	Q = e
C:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(j == 3) != 0 {
		goto D
	}
E:
	cs = m.G1
	if cs == 0 {
		goto F
	}
	aG = Q
	aH = r
G:
	R = w
	o = aG
	aI = aH
H:
	cv = m.G1
	if cv != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(R+12))) = aI
	cw = m.G0
	S = cw - 16
	m.G0 = S
	if o == 0 {
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, _consts[6]))
	if cx != 0 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn12630(m, o)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = S + 16
	cC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aL = cC
K:
	aM = aL
L:
	cD = m.G1
	if cD == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 24
	aR = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = aS
	f = aX
	V = aT
	W = aU
	X = aV
	Y = aW
	goto g
a:
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = C
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI + 4
	cJ = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = r
	cK = m.G2
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cM + 24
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
	j = a4
	goto i
j:
	a6 = m.G0
	Z = a6 - 32
	m.G0 = Z
	c = Z
	goto k
l:
	aa = 0
	if f == aa {
		aM = aa
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = 10
	D = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	ab = 12
	ac = *(*int32)(unsafe.Add(a, uint32(d+ab)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d+28)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	a8 = *(*int32)(unsafe.Add(a, uint32(ae+44)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ad+ab)))
	af = base.B2i32(a8 != a9)
	if af == D {
		goto N
	}
	E = D
O:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
	F = E
	q = af
	r = ac
	goto m
N:
	ba = *(*int32)(unsafe.Add(a, uint32(ae+48)))
	E = ba
	goto O
n:
	m.StepsLeft = b - 1
	bc = Fn5715(m, 98328)
	a = m.M
	b = m.StepsLeft
	bd = m.G1
	if bd == 1 {
		y = d
		z = f
		A = F
		B = q
		C = 0
		goto a
	}
	e = bc
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51]))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	goto q
r:
	ah = 0
	bg = m.G1
	if bg == 2 {
		goto P
	}
	s = e
	aj = ah
Q:
	bn = m.G0
	bo = m.G1
	if bo != 0 {
		goto R
	}
	G = bn
S:
	bp = m.G1
	bq = m.G1
	if bq == 2 {
		goto T
	}
	ak = ah
U:
	if base.B2i32(bp == 0)|base.B2i32(ak == 0) != 0 {
		goto V
	}
	al = s
W:
	bz = m.G1
	if bz == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = 1
	bJ = m.G1
	if bJ == ao {
		y = d
		z = f
		A = e
		B = q
		C = ao
		goto a
	}
	H = an
	goto s
Y:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = 0
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(am))) = s
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = G
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 8
	an = 0
	goto d
P:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 8
	bk = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(ai)))
	bm = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	s = bl
	aj = bm
	goto Q
R:
	G = aj
	goto S
T:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	ak = bw
	goto U
V:
	m.StepsLeft = b - 1
	bx = Fn12298(m, s)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto Y
	}
	al = bx
	goto W
X:
	m.G0 = G
	an = al
	goto d
t:
	t = H
	goto u
v:
	if t != 0 {
		w = d
		P = f
		goto A
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = bM
	goto w
x:
	l = 0
	bO = m.G1
	if bO == 2 {
		goto Z
	}
	n = k
	ap = l
	aq = l
	ar = l
aa:
	bX = m.G1
	if bX == 2 {
		goto ab
	}
	as = l
ac:
	b4 = m.G1
	b5 = m.G1
	if b5 != 0 {
		goto ad
	}
	at = 12
	au = *(*int32)(unsafe.Add(a, uint32(n+at)))
	av = 16
	aw = au + av
	b6 = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(n+28)))
	az = *(*int32)(unsafe.Add(a, uint32(ay+av)))
	b7 = *(*int32)(unsafe.Add(a, uint32(az+44)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ay+at)))
	if b7 == b8 {
		goto ae
	}
	I = ax
af:
	aA = *(*int32)(unsafe.Add(a, uint32(au+20)))
	J = b6
	K = aA
	L = I
	aB = base.B2i32(I == aA)
ag:
	if aB != 0 {
		goto ah
	}
	aC = 1
ai:
	N = 0
	ca = m.G1
	if base.B2i32(ca == N)|base.B2i32(as == N) != 0 {
		goto aj
	}
	aD = N
ak:
	if aD != 0 {
		goto al
	}
am:
	cc = m.G1
	if cc == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	cm = m.G1
	if cm == 1 {
		y = k
		z = f
		A = e
		B = t
		C = 2
		goto a
	}
	O = aE
	goto y
Z:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 16
	bS = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	bU = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	n = bT
	ap = bW
	aq = bU
	ar = bV
	goto aa
ao:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 4
	ci = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = J
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 16
	aE = 0
	goto e
ab:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	as = b3
	goto ac
ad:
	J = ap
	K = aq
	L = ar
	aB = l
	goto ag
ae:
	b9 = *(*int32)(unsafe.Add(a, uint32(az+48)))
	I = b9
	goto af
ah:
	aC = b4
	goto ai
aj:
	aD = aC
	goto ak
al:
	m.StepsLeft = b - 1
	Fn11382(m, n, K, L)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto ao
	}
	goto am
an:
	aE = J
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	R = k
	o = e
	aI = r
	goto H
B:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	aF = w + 12
	*(*int32)(unsafe.Add(a, uint32(aF))) = c
	Q = aF
	goto C
D:
	m.StepsLeft = b - 1
	cq = Fn11081(m, P)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		y = w
		z = P
		A = Q
		B = t
		C = 3
		goto a
	}
	goto E
F:
	ct = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aG = cu
	aH = ct
	goto G
I:
	aL = R
	goto K
J:
	aJ = *(*int32)(unsafe.Add(a, _consts[52]))
	if aJ == 0 {
		goto ap
	}
	p = aJ
aq:
	if p == 0 {
		x = p
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, _consts[53]))
	if cz != 0 {
		x = p
		goto b
	}
	cA = *(*int32)(unsafe.Add(a, uint32(p+328)))
	m.StepsLeft = b - 1
	Fn5640(m, cA, o)
	a = m.M
	b = m.StepsLeft
	goto c
b:
	m.StepsLeft = b - 1
	cB = Fn5522(m, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5640(m, cB, o)
	a = m.M
	b = m.StepsLeft
	goto c
ap:
	m.StepsLeft = b - 1
	T = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = T
	U = 0
	if T == U {
		x = U
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(T+28)))
	if aK == 0 {
		x = U
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(aK+12)))
	p = cy
	goto aq
M:
	m.G0 = c + 32
	m.StepsLeft = b
	return aM
}
func Fn5223(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aN, aO, aP, aQ, aR, u, aS, aT, aU, aV, d, c, ag, ah, aW int32
	var aX, aY, aZ, a0, a1, a2, f, a3, a4, G, ai, a5, a6, a7, v, H int32
	var aj, I, ak, a8, J, al, am, K, a9, n, h, g, an, ba, ao, ap int32
	var w, bb, aq, L, bc, bd, be, bf, bg, N, bh, bi, bj, o, ar, as int32
	var bk, bl, bm, bn, bo, bp, bq, O, br, bs, P, bt, bu, bv, bw, x int32
	var Q, bx, at, by, bz, R, bA, bB, au, bC, bD, av, aw, bE, bF, bG int32
	var bH, bI, bJ, S, bK, bL, bM, bN, bO, T, bP, bQ, bR, bS, bT, U int32
	var bU, bV, bW, p, ax, ay, bX, bY, bZ, b0, b1, b2, b3, V, b4, b5 int32
	var W, b6, b7, b8, b9, y, X, ca, az, cb, cc, Y, cd, ce, aA, cf int32
	var cg, aB, aC, ch, ci, cj, ck, cl, cm, Z, cn, co, cp, aD, cq, cr int32
	var q, cs, ct, cu, cv, cw, z, r, cx, cy, cz, aE, cA, aF, aa, ab int32
	var cB, cC, A, cD, cE, cF, aG, ac, ad, cG, cH, B, cI, cJ, cK, C int32
	var e, D, cL, cM, aH, s, E, cN, aI, ae, cO, aJ, aK, af, cP, cQ int32
	var cR, i, j, k, l, cS, cT, cU, cV, cW, cX, F, cY, cZ, c0 int32
	var aL, aM int64
	t = 0
	aN = m.G1
	if aN == 2 {
		goto n
	}
	d = l0
	c = l1
	ag = t
	ah = t
o:
	aW = m.G1
	if aW == 2 {
		goto p
	}
	f = t
q:
	a3 = m.G1
	if a3 == 0 {
		goto r
	}
	h = ag
	g = ah
	an = t
s:
	ba = m.G1
	if ba == 0 {
		goto t
	}
	w = h
u:
	bb = m.G1
	aq = 0
	if base.B2i32(bb == aq)|base.B2i32(f == aq) != 0 {
		goto v
	}
w:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(f == 1) != 0 {
		goto x
	}
y:
	cr = m.G1
	if cr != 0 {
		goto z
	}
	q = g + 8
A:
	cs = m.G1
	if base.B2i32(cs == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
C:
	cu = m.G1
	if cu == 0 {
		goto D
	}
	z = d
	r = c
E:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	aE = z
G:
	cA = m.G1
	if cA == 0 {
		goto H
	}
	aF = aE
	aa = r
	ab = q
I:
	cB = m.G1
	if cB == 0 {
		goto J
	}
	A = aF
K:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	cF = m.G1
	if cF == 0 {
		goto N
	}
	aG = A
	ac = aa
	ad = ab
O:
	cG = m.G1
	if cG == 0 {
		goto P
	}
	B = aG
Q:
	cI = m.G1
	if base.B2i32(cI == 0)|base.B2i32(f == 5) != 0 {
		goto R
	}
S:
	cK = m.G1
	if cK == 0 {
		goto T
	}
	C = B
	e = ac
	D = ad
d:
	cL = m.G1
	if cL == 0 {
		goto U
	}
	af = C
V:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(f == 6) != 0 {
		goto W
	}
X:
	cR = m.G1
	if cR == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 16
	aR = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aR)))
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	aT = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d = aS
	c = aT
	ag = aV
	ah = aU
	goto o
a:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = l
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 4
	cX = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = k
	cY = m.G2
	cZ = m.G2
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = c0 + 16
	m.StepsLeft = b
	return 0
p:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 4
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	f = a2
	goto q
r:
	a4 = m.G0
	G = a4 - 16
	m.G0 = G
	ai = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = ai
	a5 = *(*int32)(unsafe.Add(a, uint32(ai+28)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+24)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+8)))
	v = 0
	H = *(*int32)(unsafe.Add(a, uint32(a7+16)))
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	I = aj & 2147418113
	if I == 858980353 {
		n = v
		goto b
	}
	if I == 1145307137 {
		n = v
		goto b
	}
	if aj&2 == 0 {
		goto Z
	}
	am = H
	K = I
aa:
	if K == 858980353 {
		n = v
		goto b
	}
	if K == 1145307137 {
		n = v
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(am-4)))
	n = a9
b:
	h = n
	g = G
	an = base.B2i32(n == 0)
	goto s
Z:
	ak = H
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ak-4)))
	J = a8 & -4
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al&2 == 0 {
		ak = J
		goto ab
	}
	am = J
	K = al & 2147418113
	goto aa
t:
	if an != 0 {
		aF = d
		aa = c
		ab = h
		goto I
	}
	if h&3 != 1 {
		aG = d
		ac = c
		ad = h
		goto O
	}
	if c == 0 {
		C = d
		e = c
		D = h
		goto d
	}
	if c&3 != 0 {
		C = d
		e = c
		D = h
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = base.B2i32(ao&30 != 2)
	if ao&30 != 2 {
		C = d
		e = c
		D = ap
		goto d
	}
	w = ap
	goto u
v:
	L = 0
	bc = m.G1
	if bc == 2 {
		goto ac
	}
	o = d
	ar = L
	as = L
ad:
	bk = m.G1
	if bk == 2 {
		goto ae
	}
	O = L
af:
	br = m.G1
	if br == 0 {
		goto ag
	}
	x = ar
	Q = as
ah:
	bx = m.G1
	at = 0
	if base.B2i32(bx == at)|base.B2i32(O == at) != 0 {
		goto ai
	}
	R = o
aj:
	bA = m.G1
	if bA == 0 {
		goto ak
	}
al:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(O == 1) != 0 {
		goto am
	}
an:
	bD = m.G1
	if bD == 0 {
		goto ao
	}
e:
	bN = m.G1
	if bN == 1 {
		i = d
		j = c
		k = w
		l = 0
		goto a
	}
	goto w
ac:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 12
	bg = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	bi = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(N)+4))
	o = bh
	ar = bj
	as = bi
	goto ad
f:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = aw
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(S))) = av
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = Q
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 12
	goto e
ae:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	O = bq
	goto af
ag:
	bs = m.G0
	P = bs - 16
	m.G0 = P
	aL = *(*int64)(unsafe.Add(a, uint32(o+80)))
	if aL == 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	bv = Fn4304(m, aL)
	a = m.M
	b = m.StepsLeft
	if bv == 0 {
		goto g
	}
h:
	m.G0 = P + 16
	goto e
g:
	bw = *(*int32)(unsafe.Add(a, _consts[54]))
	x = P
	Q = bw
	goto ah
ap:
	bt = *(*int32)(unsafe.Add(a, _consts[52]))
	if bt != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	bu = Fn8268(m)
	a = m.M
	b = m.StepsLeft
	if bu != 0 {
		goto h
	}
	goto g
ai:
	m.StepsLeft = b - 1
	by = Fn4307(m, o)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		av = o
		aw = 0
		goto f
	}
	R = by
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(x))) = R
	goto al
am:
	m.StepsLeft = b - 1
	Fn4979(m, Q, 25209716, x)
	a = m.M
	b = m.StepsLeft
	au = 1
	bC = m.G1
	if bC == au {
		av = R
		aw = au
		goto f
	}
	goto an
ao:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	T = 0
	bP = m.G1
	if bP == 2 {
		goto aq
	}
	p = c
	ax = T
	ay = T
ar:
	bX = m.G1
	if bX == 2 {
		goto as
	}
	V = T
at:
	b4 = m.G1
	if b4 == 0 {
		goto au
	}
	y = ax
	X = ay
av:
	ca = m.G1
	az = 0
	if base.B2i32(ca == az)|base.B2i32(V == az) != 0 {
		goto aw
	}
	Y = p
ax:
	cd = m.G1
	if cd == 0 {
		goto ay
	}
az:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(V == 1) != 0 {
		goto aA
	}
aB:
	cg = m.G1
	if cg == 0 {
		goto aC
	}
i:
	aD = 1
	cq = m.G1
	if cq == aD {
		i = d
		j = c
		k = w
		l = aD
		goto a
	}
	goto y
aq:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 12
	bT = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(U)))
	bV = *(*int32)(unsafe.Add(a, uint32(U)+8))
	bW = *(*int32)(unsafe.Add(a, uint32(U)+4))
	p = bU
	ax = bW
	ay = bV
	goto ar
j:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = aC
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = X
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 12
	goto i
as:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	V = b3
	goto at
au:
	b5 = m.G0
	W = b5 - 16
	m.G0 = W
	aM = *(*int64)(unsafe.Add(a, uint32(p+80)))
	if aM == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	b8 = Fn4304(m, aM)
	a = m.M
	b = m.StepsLeft
	if b8 == 0 {
		goto k
	}
l:
	m.G0 = W + 16
	goto i
k:
	b9 = *(*int32)(unsafe.Add(a, _consts[54]))
	y = W
	X = b9
	goto av
aD:
	b6 = *(*int32)(unsafe.Add(a, _consts[52]))
	if b6 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	b7 = Fn8268(m)
	a = m.M
	b = m.StepsLeft
	if b7 != 0 {
		goto l
	}
	goto k
aw:
	m.StepsLeft = b - 1
	cb = Fn4307(m, p)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		aB = p
		aC = 0
		goto j
	}
	Y = cb
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(y))) = Y
	goto az
aA:
	m.StepsLeft = b - 1
	Fn4979(m, X, 25209716, y)
	a = m.M
	b = m.StepsLeft
	aA = 1
	cf = m.G1
	if cf == aA {
		aB = Y
		aC = aA
		goto j
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	q = w
	goto A
B:
	m.StepsLeft = b - 1
	Fn5203(m, q, d, c)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == 1 {
		i = d
		j = c
		k = q
		l = 2
		goto a
	}
	goto C
D:
	cv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	z = cw
	r = cv
	goto E
F:
	m.StepsLeft = b - 1
	cy = Fn10994(m, r, z)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		i = z
		j = r
		k = q
		l = 3
		goto a
	}
	aE = cy
	goto G
H:
	m.G0 = g + 16
	m.StepsLeft = b
	return r
J:
	cC = *(*int32)(unsafe.Add(a, _consts[7]))
	A = cC
	goto K
L:
	m.StepsLeft = b - 1
	Fn4979(m, A, 25235016, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		i = A
		j = aa
		k = ab
		l = 4
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	cH = *(*int32)(unsafe.Add(a, _consts[7]))
	B = cH
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4979(m, B, 25266535, 0)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		i = B
		j = ac
		k = ad
		l = 5
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	cM = *(*int32)(unsafe.Add(a, _consts[14]))
	if e == 0 {
		goto m
	}
	if e&3 != 0 {
		goto m
	}
	s = e + 4
c:
	E = *(*int32)(unsafe.Add(a, uint32(s)))
	if E == 0 {
		goto aE
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if cN&8220 != 0 {
		goto aF
	}
	aJ = E
aG:
	aK = aJ
aH:
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	af = cM
	goto V
m:
	switch e {
	case 0:
		s = 28505444
		goto c
	default:
	case 2:
		goto aI
	case 6:
		goto aJ
	}
	if e&1 != 0 {
		goto aK
	}
	aH = 28506972
aL:
	s = aH
	goto c
aJ:
	s = 28505440
	goto c
aI:
	s = 28505436
	goto c
aK:
	aH = 28505372
	goto aL
aE:
	aK = 0
	goto aH
aF:
	aI = E
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = *(*int32)(unsafe.Add(a, uint32(aI+20)))
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if cO&8220 != 0 {
		aI = ae
		goto aM
	}
	aJ = ae
	goto aG
W:
	m.StepsLeft = b - 1
	Fn4979(m, af, 25357331, g)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		i = af
		j = e
		k = D
		l = 6
		goto a
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aG, aH, aI, aJ, aK, d, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var c, g, h, ac, L, t, ad, ae, k, aU, aV, aW, aX, aY, aZ, a0 int32
	var r, a1, a2, af, ag, a3, N, l, n, a4, ah, ai, a5, a6, a7, a8 int32
	var a9, aj, ba, bb, u, ak, bc, O, bd, be, bf, bg, bh, bi, bj, bk int32
	var al, bl, bm, P, bn, am, bo, bp, Q, bq, br, bs, bt, bu, bv, an int32
	var bw, bx, by, ao, bz, o, bA, v, bB, p, bC, bD, ap, bE, bF, aq int32
	var i, R, w, bG, bH, ar, bI, x, bJ, bK, y, bL, z, bM, as, A int32
	var bN, S, q, at, au, av, aw, T, ax, ay, az, U, aA, aB, bO, s int32
	var V, B, C, D, bP, bQ, bR, W, bS, bT, X, Y, Z, aa, bU, aC int32
	var bV, bW, aD, bX, ab, E, bY, bZ, b0, aE, b1, aF, j, b2, F, G int32
	var H, I, J, K, b3, b4, b5, b6, b7, b8, e, b9, ca, cb int32
	f = 0
	aG = m.G1
	if aG == 2 {
		goto h
	}
	c = l0
	g = l1
	h = l2
	ac = f
	L = f
	t = f
	ad = f
	ae = f
	k = f
i:
	aU = m.G1
	if aU == 2 {
		goto j
	}
	r = f
k:
	a1 = m.G1
	if a1 == 0 {
		goto l
	}
	N = ac
	l = ad
	n = ae
m:
	a4 = m.G1
	ah = 0
	if base.B2i32(a4 == ah)|base.B2i32(r == ah) != 0 {
		goto n
	}
	o = L
o:
	bA = m.G1
	if bA != 0 {
		goto p
	}
	v = base.B2i32(h == o)
q:
	bB = m.G1
	if bB == 0 {
		goto r
	}
	i = v
	R = o
	w = t
s:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(r == 1) != 0 {
		goto t
	}
	x = R
u:
	bJ = m.G1
	if bJ == 0 {
		goto v
	}
	B = x
	C = w
	D = k
w:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(r == 2) != 0 {
		goto x
	}
	W = C
y:
	bS = m.G1
	if bS == 0 {
		goto z
	}
A:
	X = i
	Y = B
	Z = W
	aa = D
e:
	bU = m.G1
	if bU == 0 {
		goto B
	}
	ab = g
	E = X
C:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(r == 3) != 0 {
		goto D
	}
	aE = c
E:
	b1 = m.G1
	if b1 != 0 {
		goto F
	}
	aF = aE ^ 1
G:
	j = aF
a:
	b2 = m.G1
	if b2 == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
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
	c = aL
	g = aT
	h = aM
	ac = aN
	L = aO
	t = aQ
	ad = aP
	ae = aR
	k = aS
	goto i
b:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = K
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = J
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 36
	m.StepsLeft = b
	return 0
j:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	r = a0
	goto k
l:
	a2 = m.G0
	af = a2 - 16
	m.G0 = af
	ag = g + 8
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	N = ag
	l = a3
	n = af
	goto m
n:
	ai = 0
	a5 = m.G1
	if a5 == 2 {
		goto I
	}
	u = l
	ak = ai
J:
	bc = m.G1
	if bc != 0 {
		goto K
	}
	O = 0
L:
	bd = m.G1
	be = m.G1
	if be == 2 {
		goto M
	}
	al = ai
N:
	if base.B2i32(bd == 0)|base.B2i32(al == 0) != 0 {
		goto O
	}
	P = u
P:
	bn = m.G1
	if bn == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bz = m.G1
	if bz == 1 {
		F = g
		G = N
		H = L
		I = t
		J = k
		K = 0
		goto b
	}
	o = ao
	goto o
R:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(an))) = u
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = O
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 8
	ao = 0
	goto f
I:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 8
	a9 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(aj)))
	bb = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	u = ba
	ak = bb
	goto J
K:
	O = ak
	goto L
M:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	al = bk
	goto N
O:
	m.StepsLeft = b - 1
	bl = Fn4504(m, u)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto R
	}
	P = bl
	goto P
Q:
	if P < 0 {
		Q = O
		goto g
	}
	am = P & 16777215
	bo = *(*int32)(unsafe.Add(a, _consts[18]))
	if bo <= am {
		Q = 0
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(am<<4)+uint32(_consts[19])))
	Q = bp
g:
	ao = Q
	goto f
p:
	v = N
	goto q
r:
	if v != 0 {
		X = v
		Y = o
		Z = t
		aa = k
		goto e
	}
	p = 1
	bC = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bC != p {
		j = p
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(h+71))))
	if bD&1 != 0 {
		j = p
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o+12)))
	bE = base.B2i32(ap != 1)
	if ap != 1 {
		j = p
		goto a
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(o+71))))
	aq = bF & 1
	if aq != 0 {
		j = p
		goto a
	}
	i = p
	R = aq
	w = bE
	goto s
t:
	m.StepsLeft = b - 1
	bH = Fn9433(m, l)
	a = m.M
	b = m.StepsLeft
	ar = 1
	bI = m.G1
	if bI == ar {
		F = g
		G = i
		H = R
		I = w
		J = k
		K = ar
		goto b
	}
	x = bH
	goto u
v:
	if x != 0 {
		X = i
		Y = x
		Z = w
		aa = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 1048576
	if c&3 == 0 {
		q = c
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bK == 0 {
		goto S
	}
	y = c + 1
	if y&3 == 0 {
		q = y
		goto c
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if bL == 0 {
		s = y
		goto d
	}
	z = c + 2
	if z&3 == 0 {
		q = z
		goto c
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bM == 0 {
		s = z
		goto d
	}
	as = 3
	A = c + as
	if A&as == 0 {
		q = A
		goto c
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bN == 0 {
		s = A
		goto d
	}
	S = c + 4
	if S&3 != 0 {
		s = S
		goto d
	}
	q = S
c:
	at = q - 5
	au = q - 4
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 4
	aw = at + av
	T = au + av
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	ay = -2139062144
	if (16843008-ax|ax)&ay == ay {
		at = aw
		au = T
		goto T
	}
	az = aw
	U = T
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = 1
	aB = az + aA
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if bO != 0 {
		az = aB
		U = U + aA
		goto U
	}
	s = aB
d:
	V = s - c
V:
	B = V
	C = V + c
	D = n + 12
	goto w
S:
	V = 0
	goto V
x:
	m.StepsLeft = b - 1
	bQ = Fn9429(m, c, C, h, D)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		F = g
		G = i
		H = B
		I = C
		J = D
		K = 2
		goto b
	}
	W = bQ
	goto y
z:
	if B != W {
		j = i
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if bT != 1048576 {
		j = i
		goto a
	}
	goto A
B:
	aC = l + 16
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	if bV&32 != 0 {
		goto W
	}
	aD = aC
X:
	bX = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ab = bX
	E = aD
	goto C
W:
	bW = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = bW
	goto X
D:
	m.StepsLeft = b - 1
	bZ = Fn5294(m, c, h, E, ab)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		F = ab
		G = E
		H = Y
		I = Z
		J = aa
		K = 3
		goto b
	}
	aE = bZ
	goto E
F:
	aF = E
	goto G
H:
	m.G0 = n + 16
	m.StepsLeft = b
	return j
}
func Fn5437(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, a0, a1, a2, a3, a4, i, a5, a6, a7, a8, a9, t, ai, aj, u int32
	var v, ba, bb, bc, bd, be, bf, bg, f, bh, ak, al, F, d, bi, am int32
	var an, bj, bk, bl, bm, bn, bo, bp, e, bq, br, bs, bt, bu, bv, bw int32
	var G, bx, H, by, bz, ao, ap, aq, I, bA, ar, bB, bC, bD, as, bE int32
	var bF, at, bG, bH, bI, bJ, bK, au, bL, bM, bN, bO, bP, av, bQ, J int32
	var bR, aw, bS, K, c, bT, ax, bU, bV, bW, bX, bY, bZ, b0, w, b1 int32
	var b2, b3, b4, b5, b6, b7, x, b8, ay, b9, az, ca, cb, y, cc, aA int32
	var aB, cd, ce, L, cf, aC, cg, ch, ci, N, cj, ck, cl, O, P, cm int32
	var cn, co, cp, cq, aD, cr, cs, ct, cu, cv, aE, cw, cx, aF, aG, Q int32
	var g, j, cy, aH, cz, cA, aI, z, cB, cC, cD, A, cE, cF, cG, B int32
	var cH, R, cI, cJ, cK, cL, cM, k, cN, cO, cP, cQ, cR, S, T, C int32
	var aJ, aK, cS, cT, cU, cV, cW, cX, cY, aL, cZ, c0, U, aM, c1, c2 int32
	var c3, V, W, c4, aN, c5, c6, aO, c7, c8, c9, da, db, dc, dd, l int32
	var de, df, dg, aP, dh, D, di, aQ, dj, dk, X, aR, aS, dl, aT, Y int32
	var aU, dm, aV, Z, dn, do, dp, aa, ab, dq, dr, ds, dt, du, dv, ac int32
	var dw, dx, dy, E, ad, ae, dz, dA, dB, dC, dD, dE, dF, af, dG, aW int32
	var dH, dI, ag, dJ, aX, dK, dL, aY, aZ, dM, dN, dO, dP, dQ, dR, ah int32
	var dS, dT, dU, dV, dW, n, o, p, q, r, dX, dY, dZ, d0, d1, d2 int32
	var s, d3, d4, d5 int32
	h = 0
	a0 = m.G1
	if a0 == 2 {
		goto i
	}
	t = l0
	ai = h
	aj = h
	u = h
	v = h
j:
	ba = m.G1
	if ba == 2 {
		goto k
	}
	f = h
l:
	bh = m.G1
	if bh == 0 {
		goto m
	}
	F = ai
	d = aj
n:
	bi = m.G1
	am = 0
	if base.B2i32(bi == am)|base.B2i32(f == am) != 0 {
		goto o
	}
	J = t
p:
	bR = m.G1
	if bR == 0 {
		goto q
	}
	K = J
	c = F
r:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
t:
	cx = m.G1
	if cx == 0 {
		goto u
	}
	Q = K
	g = u
	j = v
v:
	cy = m.G1
	if cy == 0 {
		goto w
	}
	z = Q
x:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
	A = z
z:
	cE = m.G1
	if cE == 0 {
		goto A
	}
	B = A
B:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(f == 3) != 0 {
		goto C
	}
	D = B
D:
	di = m.G1
	if di == 0 {
		goto E
	}
	aT = c
F:
	Y = D
	aU = aT
G:
	dm = m.G1
	if dm == 0 {
		goto H
	}
	aV = Y
	Z = aU
I:
	dn = m.G1
	if dn == 0 {
		goto J
	}
	aa = aV
	ab = Z
K:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(f == 4) != 0 {
		goto L
	}
M:
	dW = m.G1
	if dW == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 20
	a4 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	t = a5
	ai = a9
	aj = a6
	u = a7
	v = a8
	goto j
a:
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = r
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 4
	d2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(s))) = n
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = q
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 20
	m.StepsLeft = b
	return 0
k:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	f = bg
	goto l
m:
	ak = m.G0
	al = ak - 160
	m.G0 = al
	F = ak
	d = al
	goto n
o:
	an = 0
	bj = m.G1
	if bj == 2 {
		goto O
	}
	e = t
P:
	bq = m.G1
	if bq == 2 {
		goto Q
	}
	G = an
R:
	bx = m.G1
	if bx != 0 {
		goto S
	}
	H = base.B2i32(e == 0)
T:
	by = m.G1
	bz = m.G1
	if bz != 0 {
		goto U
	}
	if H != 0 {
		goto b
	}
	if e&3 != 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if ao&2048 != 0 {
		goto b
	}
	ap = base.B2i32(ao&16415 != 16389)
V:
	if ap != 0 {
		goto W
	}
	aq = 1
X:
	I = 0
	bA = m.G1
	if base.B2i32(bA == I)|base.B2i32(G == I) != 0 {
		goto Y
	}
	ar = I
Z:
	if ar != 0 {
		goto aa
	}
ab:
	bC = m.G1
	if bC == 0 {
		goto ac
	}
b:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(G == 1) != 0 {
		goto ad
	}
ae:
	bF = m.G1
	if bF == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bQ = m.G1
	if bQ == 1 {
		n = t
		o = F
		p = u
		q = v
		r = 0
		goto a
	}
	J = av
	goto p
O:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	e = bp
	goto P
e:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = at
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	au = 4
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + au
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = e
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + au
	av = 0
	goto d
Q:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 4
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	G = bw
	goto R
S:
	H = an
	goto T
U:
	ap = H
	goto V
W:
	aq = by
	goto X
Y:
	ar = aq
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn9456(m, e)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		at = 0
		goto e
	}
	goto ab
ac:
	av = e
	goto d
ad:
	m.StepsLeft = b - 1
	Fn5120(m, e)
	a = m.M
	b = m.StepsLeft
	as = 1
	bE = m.G1
	if bE == as {
		at = as
		goto e
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aw = J + 12
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	K = aw
	c = bS
	goto r
s:
	ax = 0
	bU = m.G1
	if bU == 2 {
		goto ag
	}
	w = c
ah:
	b1 = m.G1
	if b1 == 2 {
		goto ai
	}
	x = ax
aj:
	b8 = m.G1
	if b8 != 0 {
		goto ak
	}
	ay = base.B2i32(w == 0)
al:
	b9 = m.G1
	if b9 == 0 {
		goto am
	}
	y = w
an:
	cc = m.G1
	aA = 0
	if base.B2i32(cc == aA)|base.B2i32(x == aA) != 0 {
		goto ao
	}
ap:
	ce = m.G1
	if ce == 0 {
		goto aq
	}
	L = y
ar:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(x == 1) != 0 {
		goto as
	}
at:
	ch = m.G1
	if ch == 0 {
		goto au
	}
	N = L
av:
	cj = m.G1
	if base.B2i32(cj == 0)|base.B2i32(x == 2) != 0 {
		goto aw
	}
ax:
	cl = m.G1
	if cl == 0 {
		goto ay
	}
f:
	aE = 1
	cw = m.G1
	if cw == aE {
		n = K
		o = c
		p = u
		q = v
		r = aE
		goto a
	}
	goto t
ag:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	w = b0
	goto ah
c:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = P
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	aD = 4
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + aD
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = O
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + aD
	goto f
ai:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	x = b7
	goto aj
ak:
	ay = ax
	goto al
am:
	if ay != 0 {
		cb = *(*int32)(unsafe.Add(a, _consts[22]))
		y = cb
		goto an
	}
	az = *(*int32)(unsafe.Add(a, uint32(w+8)))
	ca = base.B2i32(az < 0)
	if az < 0 {
		L = ca
		goto ar
	}
	goto f
ao:
	aB = 0
	m.StepsLeft = b - 1
	Fn4979(m, y, 25238017, aB)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		O = y
		P = aB
		goto c
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
as:
	m.StepsLeft = b - 1
	Fn10084(m)
	a = m.M
	b = m.StepsLeft
	aC = 1
	cg = m.G1
	if cg == aC {
		O = L
		P = aC
		goto c
	}
	goto at
au:
	ci = *(*int32)(unsafe.Add(a, _consts[22]))
	N = ci
	goto av
aw:
	m.StepsLeft = b - 1
	Fn4979(m, N, 27749648, 0)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		O = N
		P = 2
		goto c
	}
	goto ax
ay:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aF = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aG = 2
	Q = aG
	g = aF
	j = base.B2i32(aF == aG)
	goto v
w:
	if j != 0 {
		Y = Q
		aU = c
		goto G
	}
	aH = g + 16
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if cz&32 != 0 {
		goto az
	}
	aI = aH
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = d + 8
	z = d + 152
	goto x
az:
	cA = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = cA
	goto aA
y:
	m.StepsLeft = b - 1
	cC = Fn10089(m, 2730, z, -1, 0, 4)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		n = z
		o = c
		p = g
		q = j
		r = 2
		goto a
	}
	A = cC
	goto z
A:
	cF = base.B2i32(A == -1)
	if A == -1 {
		aV = cF
		Z = c
		goto I
	}
	cG = *(*int32)(unsafe.Add(a, _consts[55]))
	B = cG
	goto B
C:
	R = 0
	cI = m.G1
	if cI == 2 {
		goto aB
	}
	S = B
	T = 152
	C = 27748264
	aJ = R
	aK = R
aC:
	cS = m.G1
	if cS == 2 {
		goto aD
	}
	aL = R
aE:
	cZ = m.G1
	if cZ == 0 {
		goto aF
	}
	V = aJ
	W = aK
aG:
	c4 = m.G1
	aN = 0
	if base.B2i32(c4 == aN)|base.B2i32(aL == aN) != 0 {
		goto aH
	}
	aO = C
aI:
	c7 = m.G1
	if c7 == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dh = m.G1
	if dh == 1 {
		n = B
		o = c
		p = g
		q = j
		r = 3
		goto a
	}
	D = aP
	goto D
aB:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 20
	cM = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cM)))
	cN = *(*int32)(unsafe.Add(a, uint32(k)))
	cO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+16))
	S = cN
	T = cO
	C = cP
	aJ = cR
	aK = cQ
	goto aC
aK:
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = 0
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc + 4
	dd = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = V
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 20
	aP = 0
	goto g
aD:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 4
	cW = m.G2
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	aL = cY
	goto aE
aF:
	c0 = m.G0
	U = c0 - 16
	m.G0 = U
	m.StepsLeft = b - 1
	aM = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aM
	c1 = *(*int32)(unsafe.Add(a, uint32(aM+28)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1+12)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+328)))
	V = c3
	W = U
	goto aG
aH:
	m.StepsLeft = b - 1
	c5 = Fn5553(m, V, S, T, C)
	a = m.M
	b = m.StepsLeft
	c6 = m.G1
	if c6 == 1 {
		goto aK
	}
	aO = c5
	goto aI
aJ:
	m.G0 = W + 16
	aP = aO
	goto g
E:
	aQ = D + 20
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(D+16))))
	if dj&1 == 0 {
		goto aL
	}
	X = aQ
aM:
	aR = 144
	base.MemoryCopy(m, X, d+8, aR)
	aS = X + aR
	dl = 1
	*(*uint8)(unsafe.Add(a, uint32(aS))) = uint8(dl)
	aT = aS
	goto F
aL:
	dk = *(*int32)(unsafe.Add(a, uint32(aQ)))
	X = dk
	goto aM
H:
	m.G0 = d + 160
	m.StepsLeft = b
	return Y
J:
	do = *(*int32)(unsafe.Add(a, _consts[56]))
	dp = *(*int32)(unsafe.Add(a, uint32(Z+24)))
	aa = do
	ab = dp
	goto K
L:
	dr = m.G1
	if dr == 2 {
		goto aN
	}
	E = 25187451
	ad = aa
	ae = ab
aO:
	dz = m.G1
	if dz == 2 {
		goto aP
	}
	af = 0
aQ:
	dG = m.G1
	aW = 0
	if base.B2i32(dG == aW)|base.B2i32(af == aW) != 0 {
		goto aR
	}
	ag = E
aS:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(af == 1) != 0 {
		goto aT
	}
aU:
	dL = m.G1
	if dL == 0 {
		goto aV
	}
aW:
	dV = m.G1
	if dV == 1 {
		n = aa
		o = ab
		p = g
		q = j
		r = 4
		goto a
	}
	goto M
aN:
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du - 12
	dv = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = *(*int32)(unsafe.Add(a, uint32(ac)))
	dx = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dy = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	E = dw
	ad = dx
	ae = dy
	goto aO
h:
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = aZ
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 4
	dR = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aY
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ae
	dS = m.G2
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dS))) = dU + 12
	goto aW
aP:
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC - 4
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	af = dF
	goto aQ
aR:
	m.StepsLeft = b - 1
	dH = Fn5113(m, E, ad, ae)
	a = m.M
	b = m.StepsLeft
	dI = m.G1
	if dI == 1 {
		aY = E
		aZ = 0
		goto h
	}
	ag = dH
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn5150(m, ag)
	a = m.M
	b = m.StepsLeft
	aX = 1
	dK = m.G1
	if dK == aX {
		aY = ag
		aZ = aX
		goto h
	}
	goto aU
aV:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5444(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, aI, aJ, aK, aL, aM, o, aN, aO, aP, aQ, d, l, X, Y, aR int32
	var aS, aT, aU, aV, aW, aX, e, aY, aZ, Z, n, q, a0, aa, a1, ab int32
	var a2, z, a3, a4, ac, a5, a6, a7, a8, a9, ba, bb, f, bc, bd, be int32
	var bf, bg, bh, bi, A, bj, B, bk, bl, ad, ae, af, C, bm, ag, bn int32
	var bo, bp, ah, bq, br, ai, bs, bt, bu, bv, bw, aj, bx, by, bz, bA int32
	var bB, ak, al, bC, D, bD, bE, c, bF, am, bG, bH, bI, bJ, bK, bL int32
	var bM, r, bN, bO, bP, bQ, bR, bS, bT, s, bU, an, bV, ao, bW, bX int32
	var t, bY, ap, aq, bZ, b0, E, b1, ar, b2, b3, b4, F, b5, b6, b7 int32
	var G, H, b8, b9, ca, cb, cc, as, cd, ce, cf, cg, ch, ci, cj, ck int32
	var cl, at, au, cm, cn, co, av, cp, aw, I, cq, cr, cs, ct, cu, cv int32
	var J, cw, cx, cy, u, K, L, cz, cA, cB, cC, cD, cE, cF, cG, ax int32
	var ay, cH, cI, az, cJ, cK, cL, cM, cN, cO, cP, N, cQ, cR, cS, aA int32
	var cT, v, cU, cV, aB, cW, cX, w, cY, cZ, c0, aC, c1, c2, c3, O int32
	var P, c4, c5, c6, c7, c8, c9, Q, da, db, dc, x, R, S, dd, de int32
	var df, dg, dh, di, dj, T, dk, aD, dl, dm, U, dn, aE, do, dp, aF int32
	var aG, dq, dr, ds, dt, du, dv, V, dw, dx, dy, dz, dA, h, i, j int32
	var dB, dC, dD, dE, dF, dG, p, dH, dI, dJ int32
	var dK, W, dL, aH, g, k int64
	y = 0
	aI = m.G1
	if aI == 2 {
		goto i
	}
	d = l0
	l = l1
	X = y
	Y = y
	W = 0
j:
	aR = m.G1
	if aR == 2 {
		goto k
	}
	e = y
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	n = X
	q = Y
n:
	a0 = m.G1
	if a0|q == 0 {
		goto o
	}
	a1 = m.G1
	ab = 0
	if base.B2i32(a1 == ab)|base.B2i32(e == ab) != 0 {
		goto p
	}
	aH = W
q:
	z = l
	g = aH
r:
	a3 = m.G1
	if a3 == 0 {
		goto s
	}
t:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(e == 1) != 0 {
		goto u
	}
	D = z
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	c = D
x:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(e == 2) != 0 {
		goto y
	}
z:
	cj = m.G1
	ck = m.G1
	if ck != 0 {
		goto A
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(c+12))))
	at = base.B2i32(cl&2 == 0)
B:
	if at != 0 {
		goto C
	}
	au = 1
D:
	if au != 0 {
		goto E
	}
	aB = d
F:
	cW = m.G1
	if cW == 0 {
		goto G
	}
	w = aB
H:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(e == 5) != 0 {
		goto I
	}
J:
	c0 = m.G1
	if c0 == 0 {
		goto K
	}
	aC = w
L:
	c1 = m.G1
	if c1 == 0 {
		goto M
	}
	O = aC
	P = c
N:
	c4 = m.G1
	if base.B2i32(c4 == 0)|base.B2i32(e == 6) != 0 {
		goto O
	}
P:
	dA = m.G1
	if dA == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 24
	aM = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(o)))
	aO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dK = *(*int64)(unsafe.Add(a, uint32(o)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = aN
	l = aQ
	X = aO
	Y = aP
	W = dK
	goto j
a:
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dC))) = j
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 4
	dG = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = q
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = k
	dH = m.G2
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dJ + 24
	m.StepsLeft = b
	return 0
k:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	e = aX
	goto l
m:
	aZ = m.G0
	Z = aZ - 16
	m.G0 = Z
	n = Z
	q = base.B2i32(l&1 == 0)
	goto n
o:
	aa = l >> 1
	z = aa
	g = base.I64_extend_i32_s(aa)
	goto r
p:
	m.StepsLeft = b - 1
	dL = Fn7374(m, l)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		h = d
		i = l
		k = W
		j = 0
		goto a
	}
	aH = dL
	goto q
s:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = g
	goto t
u:
	ac = 0
	a5 = m.G1
	if a5 == 2 {
		goto R
	}
	f = d
S:
	bc = m.G1
	if bc == 2 {
		goto T
	}
	A = ac
U:
	bj = m.G1
	if bj != 0 {
		goto V
	}
	B = base.B2i32(f == 0)
W:
	bk = m.G1
	bl = m.G1
	if bl != 0 {
		goto X
	}
	if B != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if ad&2048 != 0 {
		goto b
	}
	ae = base.B2i32(ad&16415 != 16389)
Y:
	if ae != 0 {
		goto Z
	}
	af = 1
aa:
	C = 0
	bm = m.G1
	if base.B2i32(bm == C)|base.B2i32(A == C) != 0 {
		goto ab
	}
	ag = C
ac:
	if ag != 0 {
		goto ad
	}
ae:
	bo = m.G1
	if bo == 0 {
		goto af
	}
b:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(A == 1) != 0 {
		goto ag
	}
ah:
	br = m.G1
	if br == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = 1
	bC = m.G1
	if bC == al {
		h = d
		i = z
		k = g
		j = al
		goto a
	}
	D = ak
	goto v
R:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	f = bb
	goto S
e:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = ai
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	aj = 4
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + aj
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = f
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + aj
	ak = 0
	goto d
T:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	A = bi
	goto U
V:
	B = ac
	goto W
X:
	ae = B
	goto Y
Z:
	af = bk
	goto aa
ab:
	ag = af
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn9456(m, f)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		ai = 0
		goto e
	}
	goto ae
af:
	ak = f
	goto d
ag:
	m.StepsLeft = b - 1
	Fn5120(m, f)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bq = m.G1
	if bq == ah {
		ai = ah
		goto e
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bE = *(*int32)(unsafe.Add(a, uint32(D+12)))
	c = bE
	goto x
y:
	am = 0
	bG = m.G1
	if bG == 2 {
		goto aj
	}
	r = c
ak:
	bN = m.G1
	if bN == 2 {
		goto al
	}
	s = am
am:
	bU = m.G1
	if bU != 0 {
		goto an
	}
	an = base.B2i32(r == 0)
ao:
	bV = m.G1
	if bV == 0 {
		goto ap
	}
	t = r
aq:
	bY = m.G1
	ap = 0
	if base.B2i32(bY == ap)|base.B2i32(s == ap) != 0 {
		goto ar
	}
as:
	b0 = m.G1
	if b0 == 0 {
		goto at
	}
	E = t
au:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(s == 1) != 0 {
		goto av
	}
aw:
	b3 = m.G1
	if b3 == 0 {
		goto ax
	}
	F = E
ay:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(s == 2) != 0 {
		goto az
	}
aA:
	b7 = m.G1
	if b7 == 0 {
		goto aB
	}
f:
	ci = m.G1
	if ci == 1 {
		h = d
		i = c
		k = g
		j = 2
		goto a
	}
	goto z
aj:
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ - 4
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	r = bM
	goto ak
c:
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = H
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + as
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = G
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + as
	goto f
al:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	s = bT
	goto am
an:
	an = am
	goto ao
ap:
	if an != 0 {
		bX = *(*int32)(unsafe.Add(a, _consts[22]))
		t = bX
		goto aq
	}
	ao = *(*int32)(unsafe.Add(a, uint32(r+8)))
	bW = base.B2i32(ao < 0)
	if ao < 0 {
		E = bW
		goto au
	}
	goto f
ar:
	aq = 0
	m.StepsLeft = b - 1
	Fn4979(m, t, 25238017, aq)
	a = m.M
	b = m.StepsLeft
	bZ = m.G1
	if bZ == 1 {
		G = t
		H = aq
		goto c
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
av:
	m.StepsLeft = b - 1
	Fn10084(m)
	a = m.M
	b = m.StepsLeft
	ar = 1
	b2 = m.G1
	if b2 == ar {
		G = E
		H = ar
		goto c
	}
	goto aw
ax:
	b4 = *(*int32)(unsafe.Add(a, _consts[22]))
	F = b4
	goto ay
az:
	m.StepsLeft = b - 1
	Fn4979(m, F, 27749648, 0)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		G = F
		H = 2
		goto c
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	at = q
	goto B
C:
	au = cj
	goto D
E:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(e == 3) != 0 {
		goto aC
	}
	av = d
aD:
	cp = m.G1
	if cp == 0 {
		goto aE
	}
	I = av
aF:
	cq = m.G1
	if base.B2i32(cq == 0)|base.B2i32(e == 4) != 0 {
		goto aG
	}
	v = I
aH:
	cU = m.G1
	if cU == 0 {
		goto aI
	}
	aB = v
	goto F
aC:
	m.StepsLeft = b - 1
	cn = Fn6217(m, d, 0)
	a = m.M
	b = m.StepsLeft
	co = m.G1
	if co == 1 {
		h = d
		i = c
		k = g
		j = 3
		goto a
	}
	av = cn
	goto aD
aE:
	aw = *(*int32)(unsafe.Add(a, uint32(c+8)))
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	I = aw
	goto aF
aG:
	cr = m.G1
	if cr == 2 {
		goto aJ
	}
	u = c
	K = 2740
	L = n
aK:
	cz = m.G1
	cA = m.G1
	if cA == 2 {
		goto aL
	}
	ax = 0
aM:
	if base.B2i32(cz == 0)|base.B2i32(ax == 0) != 0 {
		goto aN
	}
	az = u
aO:
	cJ = m.G1
	if cJ == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cT = m.G1
	if cT == 1 {
		h = I
		i = c
		k = g
		j = 4
		goto a
	}
	v = aA
	goto aH
aJ:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 12
	cv = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = *(*int32)(unsafe.Add(a, uint32(J)))
	cx = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(J)+8))
	u = cw
	K = cx
	L = cy
	goto aK
aQ:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = ay
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = L
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 12
	aA = 0
	goto g
aL:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	ax = cG
	goto aM
aN:
	ay = 0
	m.StepsLeft = b - 1
	cH = Fn10099(m, u, K, L, ay)
	a = m.M
	b = m.StepsLeft
	cI = m.G1
	if cI == 1 {
		goto aQ
	}
	az = cH
	goto aO
aP:
	aA = az
	goto g
aI:
	cV = base.B2i32(v < 0)
	if v < 0 {
		aC = cV
		goto L
	}
	m.G0 = n + 16
	m.StepsLeft = b
	return 1
G:
	cX = *(*int32)(unsafe.Add(a, _consts[22]))
	w = cX
	goto H
I:
	m.StepsLeft = b - 1
	Fn4979(m, w, 25248724, 0)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		h = w
		i = c
		k = g
		j = 5
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	c2 = *(*int32)(unsafe.Add(a, _consts[56]))
	c3 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	O = c2
	P = c3
	goto N
O:
	c5 = m.G1
	if c5 == 2 {
		goto aR
	}
	x = 25260856
	R = O
	S = P
aS:
	dd = m.G1
	if dd == 2 {
		goto aT
	}
	T = 0
aU:
	dk = m.G1
	aD = 0
	if base.B2i32(dk == aD)|base.B2i32(T == aD) != 0 {
		goto aV
	}
	U = x
aW:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(T == 1) != 0 {
		goto aX
	}
aY:
	dp = m.G1
	if dp == 0 {
		goto aZ
	}
a0:
	dz = m.G1
	if dz == 1 {
		h = O
		i = P
		k = g
		j = 6
		goto a
	}
	goto P
aR:
	c6 = m.G2
	c7 = m.G2
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = c8 - 12
	c9 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(c9)))
	da = *(*int32)(unsafe.Add(a, uint32(Q)))
	db = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	x = da
	R = db
	S = dc
	goto aS
h:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = aG
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aF
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = S
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 12
	goto a0
aT:
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg - 4
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	T = dj
	goto aU
aV:
	m.StepsLeft = b - 1
	dl = Fn5113(m, x, R, S)
	a = m.M
	b = m.StepsLeft
	dm = m.G1
	if dm == 1 {
		aF = x
		aG = 0
		goto h
	}
	U = dl
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn5150(m, U)
	a = m.M
	b = m.StepsLeft
	aE = 1
	do = m.G1
	if do == aE {
		aF = U
		aG = aE
		goto h
	}
	goto aY
aZ:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5616(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ad, ae, af, ag, ah, e, ai, aj, ak, al, am, an, f, D, E int32
	var F, G, H, ao, ap, aq, ar, as, at, au, p, av, aw, I, J, q int32
	var r, k, ax, s, K, t, L, N, ay, i, O, az, l, u, aA, aB int32
	var P, aC, aD, aE, aF, Q, aG, R, aH, v, S, w, aI, c, g, x int32
	var n, aJ, y, T, U, aK, aL, aM, aN, V, z, A, aO, W, aP, aQ int32
	var o, j, aR, aS, aT, B, C, aU, X, aV, aW, aX, Y, Z, aa, ab int32
	var ac, aY, aZ, a0, a1, a2, a3, h, a4, a5, a6 int32
	d = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	f = l0
	D = d
	E = d
	F = d
	G = d
	H = d
f:
	ao = m.G1
	if ao == 2 {
		goto g
	}
	p = d
h:
	av = m.G1
	if av == 0 {
		goto i
	}
	q = D
	r = E
	k = F
j:
	ax = m.G1
	if ax == 0 {
		goto k
	}
	c = q
	g = r
	x = G
	n = H
l:
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	z = x
	A = n
n:
	aO = m.G1
	W = 0
	if base.B2i32(aO == W)|base.B2i32(p == W) != 0 {
		goto o
	}
p:
	aQ = m.G1
	if aQ == 0 {
		goto a
	}
	o = z
	j = A
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	B = f
	C = g
s:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
u:
	aW = m.G1
	if aW == 0 {
		goto v
	}
a:
	aX = m.G1
	if aX == 0 {
		goto w
	}
x:
	m.StepsLeft = b
	return
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 24
	ah = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	am = *(*int32)(unsafe.Add(a, uint32(e)+16))
	an = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f = ai
	D = aj
	E = ak
	F = an
	G = al
	H = am
	goto f
b:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ac
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 24
	m.StepsLeft = b
	return
g:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	p = au
	goto h
i:
	aw = m.G0
	I = aw - 16
	m.G0 = I
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	q = J
	r = base.B2i32(J == 0)
	k = I
	goto j
k:
	if r != 0 {
		goto a
	}
	if q&3 != 0 {
		goto a
	}
	s = 0
	K = *(*int32)(unsafe.Add(a, _consts[52]))
	if K == s {
		goto y
	}
	i = K
z:
	O = i + 156
	if i != 0 {
		goto A
	}
B:
	l = i
	u = O
c:
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if aA == 1 {
		goto C
	}
D:
	if l == 0 {
		goto E
	}
	Q = l + 328
F:
	aG = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = aG
G:
	v = u
	S = R
H:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if w == 0 {
		goto a
	}
	if w&3 != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	c = w
	g = S
	x = v
	n = aI
	goto l
I:
	aH = *(*int32)(unsafe.Add(a, uint32(i+328)))
	v = O
	S = aH
	goto H
y:
	t = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = t
	L = 156
	if t == 0 {
		l = s
		u = L
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(t+28)))
	if N == 0 {
		l = s
		u = L
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(N+12)))
	i = ay
	goto z
A:
	az = *(*int32)(unsafe.Add(a, _consts[53]))
	if az == 0 {
		goto I
	}
	goto B
C:
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	P = aB + 616
	aC = *(*int32)(unsafe.Add(a, uint32(P)))
	if aC != 0 {
		Q = P
		goto F
	}
	goto D
E:
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	aE = *(*int32)(unsafe.Add(a, uint32(aD+32)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+328)))
	R = aF
	goto G
m:
	if n != 0 {
		o = x
		j = n
		goto q
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(g+16))))
	T = 0
	U = base.B2i32(y&1024 == T)
	if U != T {
		z = y
		A = U
		goto n
	}
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if aK == 0 {
		goto d
	}
	if y&128 != 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c&-65536)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL+36)))
	if aM != g {
		goto a
	}
d:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN&31 != 30 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if c == V {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	goto a
o:
	m.StepsLeft = b - 1
	Fn5606(m, g, c)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		Y = f
		Z = g
		aa = z
		ab = A
		ac = 0
		goto b
	}
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	aT = *(*int32)(unsafe.Add(a, uint32(j+4)))
	B = aT
	C = aS
	goto s
t:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32, int32))(m, c, C)
	a = m.M
	b = m.StepsLeft
	X = 1
	aV = m.G1
	if aV == X {
		Y = B
		Z = C
		aa = o
		ab = j
		ac = X
		goto b
	}
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	goto a
w:
	m.G0 = k + 16
	goto x
}
func Fn5668(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ac, C, D, e, E, F, G, n, f, o, p, h, i, d, ad int32
	var H, I, ae, J, q, r, K, L, N, j, g, af, O, ag, P, ah int32
	var ai, Q, R, aj, s, k, S, T, t, u, v, U, w, ak, x, al int32
	var l, y, z, V, W, am, an, X, Y, A, ao, Z, aa, B, ap, ab int32
	_, _ = al, am
	c = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0+468)))
	if ac == c {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+544)))
	if C == 0 {
		goto a
	}
	D = l0 + 464
	*(*int64)(unsafe.Add(a, uint32(D))) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+524)))
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if E == 0 {
		goto b
	}
	F = l0 + 468
	G = e + 8
	n = G
	f = c
	o = c
	p = c
	h = C
	i = c
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(d+18))))
	if ad == 0 {
		goto d
	}
	J = i
e:
	if f != p {
		goto f
	}
g:
	q = f + 1
	r = o
	K = h
	L = J
h:
	N = p + 1
	if E != N {
		n = n + 4
		f = q
		o = r
		p = N
		h = K
		i = L
		goto c
	}
	j = q
	g = r
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto j
	}
	Q = 0
	R = c
k:
	*(*int32)(unsafe.Add(a, uint32(l0+540))) = Q
	*(*int32)(unsafe.Add(a, uint32(l0+536))) = R
	if g == 0 {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, _consts[59]))
	s = g
	k = aj
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[60]))
	if k != 0 {
		goto n
	}
	z = S
o:
	V = (k + (z ^ -1)) << 2
	if V != 0 {
		goto p
	}
q:
	am = 28500960
	an = *(*int32)(unsafe.Add(a, _consts[59]))
	X = an - 1
	*(*int32)(unsafe.Add(a, _consts[59])) = X
	Y = *(*int32)(unsafe.Add(a, uint32(s+40)))
	if Y != 0 {
		s = Y
		k = X
		goto m
	}
	A = g
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(A+44)))
	m.StepsLeft = b - 1
	Fn12631(m, ao)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(A+40)))
	if Z != 0 {
		A = Z
		goto r
	}
	aa = l0 + 532
	B = g
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ap + 1
	ab = *(*int32)(unsafe.Add(a, uint32(B+40)))
	m.StepsLeft = b - 1
	Fn12631(m, B)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		B = ab
		goto s
	}
a:
	m.StepsLeft = b
	return
b:
	j = c
	g = c
	goto i
d:
	if h == 0 {
		I = i + 1
		*(*int32)(unsafe.Add(a, uint32(D))) = I
		ae = *(*int32)(unsafe.Add(a, uint32(F)))
		*(*int32)(unsafe.Add(a, uint32(d+40))) = ae
		*(*int32)(unsafe.Add(a, uint32(F))) = d
		J = I
		goto e
	}
	H = h - 1
	*(*int32)(unsafe.Add(a, uint32(l0+544))) = H
	*(*int32)(unsafe.Add(a, uint32(d+40))) = o
	q = f
	r = d
	K = H
	L = i
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(G+f<<2))) = d
	goto g
j:
	af = *(*int32)(unsafe.Add(a, uint32(e+8)))
	O = 44
	ag = *(*int32)(unsafe.Add(a, uint32(af+O)))
	P = 4
	ah = *(*int32)(unsafe.Add(a, uint32(e+j<<2+P)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+O)))
	Q = ai + 65536
	R = ag + P
	goto k
l:
	m.StepsLeft = b
	return
n:
	t = *(*int32)(unsafe.Add(a, uint32(s+44)))
	u = S
	v = k
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 1
	w = int32(uint32(u+v) >> (uint(U) % 32))
	ak = *(*int32)(unsafe.Add(a, uint32(T+w<<2)))
	x = *(*int32)(unsafe.Add(a, uint32(ak+44)))
	al = base.B2i32(uint32(x) < uint32(t))
	if uint32(x) < uint32(t) {
		goto u
	}
	l = u
v:
	if uint32(x) < uint32(t) {
		goto w
	}
	y = w
x:
	if uint32(l) < uint32(y) {
		u = l
		v = y
		goto t
	}
	z = l
	goto o
u:
	l = w + U
	goto v
w:
	y = v
	goto x
p:
	W = T + z<<2
	base.MemoryCopy(m, W, W+4, V)
	goto q
}
func Fn5806(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, U, V, W, X, Y, e, Z, aa, ab, ac, ad, ae, af, ag, ah int32
	var ai, c, v, w, x, y, z, A, B, C, D, aj, ak, al, am, an int32
	var ao, ap, E, aq, i, j, k, l, o, p, q, F, G, ar, as, r int32
	var at, g, H, I, J, au, av, aw, ax, K, ay, L, h, N, az, O int32
	var s, n, aA, P, aB, aC, aD, Q, aE, t, u, R, S, aF, aG, T int32
	var aH, aI, aJ, aK, aL, aM, f, aN, aO, aP int32
	d = 0
	U = m.G1
	if U == 2 {
		goto a
	}
	c = l0
	v = d
	w = d
	x = d
	y = d
	z = d
	A = d
	B = d
	C = d
	D = d
b:
	aj = m.G1
	if aj == 2 {
		goto c
	}
	E = d
d:
	aq = m.G1
	if aq == 0 {
		goto e
	}
	i = x
	j = y
	k = z
	l = A
	o = B
	p = C
	q = D
f:
	F = v
	G = w
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = m.G1
	if ar == 0 {
		goto h
	}
	r = F
i:
	at = m.G1
	if at == 0 {
		goto j
	}
	s = r
	n = G
k:
	aA = m.G1
	P = 0
	if base.B2i32(aA == P)|base.B2i32(E == P) != 0 {
		goto l
	}
m:
	aC = m.G1
	if aC == 0 {
		F = s
		G = n
		goto g
	}
n:
	aD = m.G1
	if aD == 0 {
		goto o
	}
p:
	m.StepsLeft = b
	return
a:
	V = m.G2
	W = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = X - 40
	Y = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+24))
	af = *(*int32)(unsafe.Add(a, uint32(e)+28))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = Z
	v = ai
	w = aa
	x = ab
	y = ac
	z = ad
	A = ae
	B = af
	C = ag
	D = ah
	goto b
q:
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 4
	aM = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = q
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 40
	m.StepsLeft = b
	return
c:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	E = ap
	goto d
e:
	i = c + 488
	j = c + 480
	k = c + 484
	l = c + 496
	o = c + 776
	p = c + 492
	q = c + 780
	goto f
h:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	r = as
	goto i
j:
	g = r
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if H == 1 {
		goto s
	}
	K = H - 1
	ay = *(*int32)(unsafe.Add(a, uint32(K<<2+g)))
	L = g
	h = ay
	N = K
t:
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if h == 10 {
		g = L
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	az = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	O = int32(uint32(az)>>5) & 1
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(O)
	s = O
	n = h
	goto k
s:
	I = g + 2000
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(I))) = au
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aw + 1
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	L = J
	h = av
	N = ax
	goto t
l:
	m.StepsLeft = b - 1
	Fn5717(m, n)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		goto q
	}
	goto m
o:
	Q = c + 500
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	t = c + 496
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(int32(uint32(u)>>1)) < uint32(aE) {
		goto u
	}
	T = u
v:
	*(*int32)(unsafe.Add(a, uint32(Q))) = T
	goto p
u:
	*(*int32)(unsafe.Add(a, uint32(t))) = u - 1
	R = c + 484
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	aF = *(*int32)(unsafe.Add(a, uint32(S+2000)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aF
	m.StepsLeft = b - 1
	Fn12631(m, S)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	T = aG
	goto v
}
func Fn5997(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, a1, a2, a3, a4, a5, K, a6, a7, a8, o, ad, L, a9, ba, bb int32
	var bc, bd, be, bf, f, bg, bh, ae, N, af, bi, bj, u, bk, bl, O int32
	var ag, bm, ah, bn, bo, v, ai, aj, bp, ak, w, P, bq, al, x, br int32
	var bs, bt, bu, bv, g, bw, bx, by, bz, bA, bB, y, Q, R, S, T int32
	var am, bC, bD, bE, bF, bG, bH, bI, an, bJ, bK, U, bL, ao, bM, bN int32
	var ap, bO, bP, bQ, bR, bS, bT, bU, h, bV, bW, bX, aq, bY, V, bZ int32
	var c, ar, as, b0, b1, at, b2, z, au, A, B, b3, C, b4, b5, b6 int32
	var b7, b8, i, b9, ca, cb, cc, cd, ce, j, D, E, av, aw, ax, cf int32
	var cg, ch, ci, cj, ck, cl, W, cm, cn, F, ay, az, co, cp, cq, G int32
	var p, X, cr, aA, aB, cs, ct, e, cu, cv, aC, k, Y, H, Z, cw int32
	var aD, aE, aF, aG, cx, aH, aI, aJ, aK, aL, cy, aM, cz, cA, aN, aO int32
	var aP, aQ, aR, cB, cC, cD, cE, cF, cG, l, cH, cI, cJ, aS, aT, cK int32
	var d, cL, cM, aU, aV, cN, aW, aX, aa, cO, cP, cQ, n, cR, aY, cS int32
	var aZ, I, cT, a0, cU, cV, cW, cX, ab, cY, cZ, c0, q, r, s, t int32
	var c1, c2, c3, c4, c5, c6, ac, c7, c8, c9 int32
	J = 0
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	o = l0
	ad = J
	L = J
i:
	a9 = m.G1
	if a9 == 2 {
		goto j
	}
	f = J
k:
	bg = m.G1
	if bg == 0 {
		goto l
	}
	u = ad
m:
	bk = m.G1
	if bk == 0 {
		goto n
	}
	w = u
	P = L
o:
	bq = m.G1
	al = 0
	if base.B2i32(bq == al)|base.B2i32(f == al) != 0 {
		goto p
	}
	V = o
q:
	bZ = m.G1
	if bZ == 0 {
		goto r
	}
	c = V
	ar = w
	as = P
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	A = ar
	B = as
u:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	d = A
w:
	cL = m.G1
	if cL == 0 {
		goto x
	}
	aa = B
y:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	n = aa
A:
	cR = m.G1
	if cR == 0 {
		goto B
	}
	I = c
C:
	cT = m.G1
	if I != 0 {
		goto D
	}
	a0 = 1
E:
	if a0 == 0 {
		goto b
	}
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	cW = m.G1
	if cW == 0 {
		goto H
	}
	ab = I
I:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
b:
	c0 = m.G1
	if c0 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	o = a6
	ad = a8
	L = a7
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
	ac = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = q
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = s
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 12
	m.StepsLeft = b
	return 0
j:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	f = bf
	goto k
l:
	bh = m.G0
	ae = 16
	N = bh - ae
	m.G0 = N
	m.StepsLeft = b - 1
	af = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = af
	bi = *(*int32)(unsafe.Add(a, uint32(af+8)))
	m.StepsLeft = b - 1
	bj = Fn10719(m, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + ae
	u = base.B2i32(bj != 0)
	goto m
n:
	if u != 0 {
		c = o
		ar = u
		as = L
		goto s
	}
	bl = m.G0
	O = bl - 16
	m.G0 = O
	m.StepsLeft = b - 1
	ag = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ag
	bm = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	m.StepsLeft = b - 1
	ah = Fn10743(m, bm)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto L
	}
	v = 0
M:
	m.G0 = O + 16
	ai = 0
	aj = base.B2i32(v&1 == ai)
	if aj == ai {
		goto N
	}
	m.StepsLeft = b - 1
	bp = Fn9892(m, v)
	a = m.M
	b = m.StepsLeft
	ak = bp
O:
	w = ak
	P = aj
	goto o
L:
	bn = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+32)))
	v = bo
	goto M
N:
	ak = v<<8 | 14
	goto O
p:
	x = 0
	br = m.G1
	if br == 2 {
		goto P
	}
	y = o
	Q = w
	R = x
	S = x
	T = 2848
	am = x
Q:
	bC = m.G1
	if bC == 2 {
		goto R
	}
	an = x
S:
	bJ = m.G1
	if bJ == 0 {
		goto T
	}
	U = am
U:
	bL = m.G1
	ao = 0
	if base.B2i32(bL == ao)|base.B2i32(an == ao) != 0 {
		goto V
	}
	ap = y
W:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bY = m.G1
	if bY == 1 {
		q = o
		r = w
		s = P
		t = 0
		goto a
	}
	V = aq
	goto q
P:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 24
	bv = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	y = bw
	Q = bx
	R = by
	S = bz
	T = bA
	am = bB
	goto Q
Y:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = U
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 24
	aq = 0
	goto d
R:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	an = bI
	goto S
T:
	m.StepsLeft = b - 1
	bK = Fn5187(m)
	a = m.M
	b = m.StepsLeft
	U = bK
	goto U
V:
	m.StepsLeft = b - 1
	bM = Fn4813(m, y, Q, R, S, T, U)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto Y
	}
	ap = bM
	goto W
X:
	aq = ap
	goto d
r:
	m.StepsLeft = b
	return V
t:
	b1 = *(*int32)(unsafe.Add(a, _consts[28]))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&32768 == 0 {
		goto Z
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	z = b2
aa:
	if 4 < uint32(z) {
		goto e
	}
	if uint32(z) <= 2 {
		goto e
	}
	au = z<<3 + 20
ab:
	A = au
	B = b1
	goto u
e:
	au = 40
	goto ab
Z:
	z = int32(uint32(at)>>16) & 15
	goto aa
v:
	C = 0
	b4 = m.G1
	if b4 == 2 {
		goto ac
	}
	j = B
	D = 8
	E = A
	av = C
	aw = C
	ax = C
ad:
	cf = m.G1
	if cf == 2 {
		goto ae
	}
	W = C
af:
	cm = m.G1
	if cm == 0 {
		goto ag
	}
	G = av
	p = aw
	X = ax
ah:
	cr = m.G1
	aA = 0
	if base.B2i32(cr == aA)|base.B2i32(W == aA) != 0 {
		goto ai
	}
	e = E
aj:
	cu = m.G1
	cv = m.G1
	if cv != 0 {
		goto ak
	}
	aC = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if e&3 != 0 {
		Y = j
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k&31 != 26 {
		Y = k
		goto c
	}
	if k&127002 == 53274 {
		Y = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k & -131078
	aE = k
	aF = aC
	aG = p
al:
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	aH = aE
	aI = aF
	aJ = aG
	aK = base.B2i32(cx&64 == 0)
am:
	if aK != 0 {
		goto an
	}
	aL = 1
ao:
	if aL != 0 {
		goto ap
	}
aq:
	cA = m.G1
	if cA == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aT = 1
	cK = m.G1
	if cK == aT {
		q = c
		r = A
		s = B
		t = aT
		goto a
	}
	d = aS
	goto w
ac:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 24
	b8 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = b9
	D = ce
	E = ca
	av = cb
	aw = cc
	ax = cd
	goto ad
g:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aR
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = X
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 24
	aS = 0
	goto f
ae:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	W = cl
	goto af
ag:
	cn = m.G0
	F = cn - 16
	m.G0 = F
	m.StepsLeft = b - 1
	ay = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ay
	az = 12
	co = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+az)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+328)))
	G = F
	p = cq
	X = F + az
	goto ah
ai:
	aB = 1
	m.StepsLeft = b - 1
	cs = Fn5539(m, p, j, D, aB, E, X)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == aB {
		aN = j
		aO = D
		aP = E
		aQ = p
		aR = 0
		goto g
	}
	e = cs
	goto aj
ak:
	aH = j
	aI = D
	aJ = p
	aK = j
	goto am
c:
	H = int32(uint32(aC-12) >> 2)
	Z = 127
	cw = base.B2i32(uint32(H) < uint32(Z))
	if uint32(H) < uint32(Z) {
		goto as
	}
	aD = Z
at:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aD<<19 | 1610612736
	aE = Y
	aF = H
	aG = cw
	goto al
as:
	aD = H
	goto at
an:
	aL = cu
	goto ao
ap:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(W == 1) != 0 {
		goto au
	}
av:
	goto aq
au:
	m.StepsLeft = b - 1
	Fn5540(m, e)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cz = m.G1
	if cz == aM {
		aN = aH
		aO = aI
		aP = e
		aQ = aJ
		aR = aM
		goto g
	}
	goto av
ar:
	m.G0 = G + 16
	aS = e
	goto f
x:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 2
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aU = 0
	aV = base.B2i32(cM&128 == aU)
	if aV == aU {
		goto aw
	}
	aX = aV
ax:
	aa = aX
	goto y
aw:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = cN | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	aX = aW
	goto ax
z:
	m.StepsLeft = b - 1
	cP = Fn5897(m, d, c)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		q = c
		r = d
		s = aa
		t = 2
		goto a
	}
	n = cP
	goto A
B:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&32768 == 0 {
		goto ay
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aZ = cS
az:
	I = base.B2i32(aZ == 0)
	goto C
ay:
	aZ = int32(uint32(aY)>>16) & 15
	goto az
D:
	a0 = cT
	goto E
F:
	m.StepsLeft = b - 1
	Fn5884(m, n, 2982, n)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		q = I
		r = d
		s = n
		t = 3
		goto a
	}
	goto G
H:
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if cX&-33521664 != 32768 {
		goto b
	}
	ab = d + 16
	goto I
J:
	m.StepsLeft = b - 1
	Fn9360(m, ab)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		q = ab
		r = d
		s = n
		t = 4
		goto a
	}
	goto b
K:
	m.StepsLeft = b
	return n
}
func Fn5999(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, a1, a2, a3, a4, a5, K, a6, a7, a8, o, ad, L, a9, ba, bb int32
	var bc, bd, be, bf, f, bg, bh, ae, N, af, bi, bj, u, bk, bl, O int32
	var ag, bm, ah, bn, bo, v, ai, aj, bp, ak, w, P, bq, al, x, br int32
	var bs, bt, bu, bv, g, bw, bx, by, bz, bA, bB, y, Q, R, S, T int32
	var am, bC, bD, bE, bF, bG, bH, bI, an, bJ, bK, U, bL, ao, bM, bN int32
	var ap, bO, bP, bQ, bR, bS, bT, bU, h, bV, bW, bX, aq, bY, V, bZ int32
	var c, ar, as, b0, b1, at, b2, z, au, A, B, b3, C, b4, b5, b6 int32
	var b7, b8, i, b9, ca, cb, cc, cd, ce, j, D, E, av, aw, ax, cf int32
	var cg, ch, ci, cj, ck, cl, W, cm, cn, F, ay, az, co, cp, cq, G int32
	var p, X, cr, aA, aB, cs, ct, e, cu, cv, aC, k, Y, H, Z, cw int32
	var aD, aE, aF, aG, cx, aH, aI, aJ, aK, aL, cy, aM, cz, cA, aN, aO int32
	var aP, aQ, aR, cB, cC, cD, cE, cF, cG, l, cH, cI, cJ, aS, aT, cK int32
	var d, cL, cM, aU, aV, cN, aW, aX, aa, cO, cP, cQ, n, cR, aY, cS int32
	var aZ, I, cT, a0, cU, cV, cW, cX, ab, cY, cZ, c0, q, r, s, t int32
	var c1, c2, c3, c4, c5, c6, ac, c7, c8, c9 int32
	J = 0
	a1 = m.G1
	if a1 == 2 {
		goto h
	}
	o = l0
	ad = J
	L = J
i:
	a9 = m.G1
	if a9 == 2 {
		goto j
	}
	f = J
k:
	bg = m.G1
	if bg == 0 {
		goto l
	}
	u = ad
m:
	bk = m.G1
	if bk == 0 {
		goto n
	}
	w = u
	P = L
o:
	bq = m.G1
	al = 0
	if base.B2i32(bq == al)|base.B2i32(f == al) != 0 {
		goto p
	}
	V = o
q:
	bZ = m.G1
	if bZ == 0 {
		goto r
	}
	c = V
	ar = w
	as = P
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	A = ar
	B = as
u:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	d = A
w:
	cL = m.G1
	if cL == 0 {
		goto x
	}
	aa = B
y:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(f == 2) != 0 {
		goto z
	}
	n = aa
A:
	cR = m.G1
	if cR == 0 {
		goto B
	}
	I = c
C:
	cT = m.G1
	if I != 0 {
		goto D
	}
	a0 = 1
E:
	if a0 == 0 {
		goto b
	}
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
G:
	cW = m.G1
	if cW == 0 {
		goto H
	}
	ab = I
I:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
b:
	c0 = m.G1
	if c0 == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 12
	a5 = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	a7 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	o = a6
	ad = a8
	L = a7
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
	ac = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = q
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = s
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 12
	m.StepsLeft = b
	return 0
j:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	f = bf
	goto k
l:
	bh = m.G0
	ae = 16
	N = bh - ae
	m.G0 = N
	m.StepsLeft = b - 1
	af = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = af
	bi = *(*int32)(unsafe.Add(a, uint32(af+8)))
	m.StepsLeft = b - 1
	bj = Fn10719(m, bi)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + ae
	u = base.B2i32(bj != 0)
	goto m
n:
	if u != 0 {
		c = o
		ar = u
		as = L
		goto s
	}
	bl = m.G0
	O = bl - 16
	m.G0 = O
	m.StepsLeft = b - 1
	ag = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ag
	bm = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	m.StepsLeft = b - 1
	ah = Fn10743(m, bm)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		goto L
	}
	v = 0
M:
	m.G0 = O + 16
	ai = 0
	aj = base.B2i32(v&1 == ai)
	if aj == ai {
		goto N
	}
	m.StepsLeft = b - 1
	bp = Fn9892(m, v)
	a = m.M
	b = m.StepsLeft
	ak = bp
O:
	w = ak
	P = aj
	goto o
L:
	bn = *(*int32)(unsafe.Add(a, uint32(ah+8)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn+32)))
	v = bo
	goto M
N:
	ak = v<<8 | 14
	goto O
p:
	x = 0
	br = m.G1
	if br == 2 {
		goto P
	}
	y = o
	Q = w
	R = x
	S = x
	T = 2848
	am = x
Q:
	bC = m.G1
	if bC == 2 {
		goto R
	}
	an = x
S:
	bJ = m.G1
	if bJ == 0 {
		goto T
	}
	U = am
U:
	bL = m.G1
	ao = 0
	if base.B2i32(bL == ao)|base.B2i32(an == ao) != 0 {
		goto V
	}
	ap = y
W:
	bO = m.G1
	if bO == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bY = m.G1
	if bY == 1 {
		q = o
		r = w
		s = P
		t = 0
		goto a
	}
	V = aq
	goto q
P:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 24
	bv = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	bx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	by = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	y = bw
	Q = bx
	R = by
	S = bz
	T = bA
	am = bB
	goto Q
Y:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = U
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 24
	aq = 0
	goto d
R:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 4
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	an = bI
	goto S
T:
	m.StepsLeft = b - 1
	bK = Fn5187(m)
	a = m.M
	b = m.StepsLeft
	U = bK
	goto U
V:
	m.StepsLeft = b - 1
	bM = Fn4813(m, y, Q, R, S, T, U)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto Y
	}
	ap = bM
	goto W
X:
	aq = ap
	goto d
r:
	m.StepsLeft = b
	return V
t:
	b1 = *(*int32)(unsafe.Add(a, _consts[28]))
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if at&32768 == 0 {
		goto Z
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	z = b2
aa:
	if 4 < uint32(z) {
		goto e
	}
	if uint32(z) <= 2 {
		goto e
	}
	au = z<<3 + 20
ab:
	A = au
	B = b1
	goto u
e:
	au = 40
	goto ab
Z:
	z = int32(uint32(at)>>16) & 15
	goto aa
v:
	C = 0
	b4 = m.G1
	if b4 == 2 {
		goto ac
	}
	j = B
	D = 8
	E = A
	av = C
	aw = C
	ax = C
ad:
	cf = m.G1
	if cf == 2 {
		goto ae
	}
	W = C
af:
	cm = m.G1
	if cm == 0 {
		goto ag
	}
	G = av
	p = aw
	X = ax
ah:
	cr = m.G1
	aA = 0
	if base.B2i32(cr == aA)|base.B2i32(W == aA) != 0 {
		goto ai
	}
	e = E
aj:
	cu = m.G1
	cv = m.G1
	if cv != 0 {
		goto ak
	}
	aC = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if e&3 != 0 {
		Y = j
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if k&31 != 26 {
		Y = k
		goto c
	}
	if k&127002 == 53274 {
		Y = k
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k & -131078
	aE = k
	aF = aC
	aG = p
al:
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	aH = aE
	aI = aF
	aJ = aG
	aK = base.B2i32(cx&64 == 0)
am:
	if aK != 0 {
		goto an
	}
	aL = 1
ao:
	if aL != 0 {
		goto ap
	}
aq:
	cA = m.G1
	if cA == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aT = 1
	cK = m.G1
	if cK == aT {
		q = c
		r = A
		s = B
		t = aT
		goto a
	}
	d = aS
	goto w
ac:
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 - 24
	b8 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(b8)))
	b9 = *(*int32)(unsafe.Add(a, uint32(i)))
	ca = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(i)+16))
	cd = *(*int32)(unsafe.Add(a, uint32(i)+20))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = b9
	D = ce
	E = ca
	av = cb
	aw = cc
	ax = cd
	goto ad
g:
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = aR
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF + 4
	cG = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = X
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 24
	aS = 0
	goto f
ae:
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci - 4
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	W = cl
	goto af
ag:
	cn = m.G0
	F = cn - 16
	m.G0 = F
	m.StepsLeft = b - 1
	ay = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ay
	az = 12
	co = *(*int32)(unsafe.Add(a, uint32(ay+28)))
	cp = *(*int32)(unsafe.Add(a, uint32(co+az)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp+328)))
	G = F
	p = cq
	X = F + az
	goto ah
ai:
	aB = 1
	m.StepsLeft = b - 1
	cs = Fn5539(m, p, j, D, aB, E, X)
	a = m.M
	b = m.StepsLeft
	ct = m.G1
	if ct == aB {
		aN = j
		aO = D
		aP = E
		aQ = p
		aR = 0
		goto g
	}
	e = cs
	goto aj
ak:
	aH = j
	aI = D
	aJ = p
	aK = j
	goto am
c:
	H = int32(uint32(aC-12) >> 2)
	Z = 127
	cw = base.B2i32(uint32(H) < uint32(Z))
	if uint32(H) < uint32(Z) {
		goto as
	}
	aD = Z
at:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = aD<<19 | 1610612736
	aE = Y
	aF = H
	aG = cw
	goto al
as:
	aD = H
	goto at
an:
	aL = cu
	goto ao
ap:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(W == 1) != 0 {
		goto au
	}
av:
	goto aq
au:
	m.StepsLeft = b - 1
	Fn5540(m, e)
	a = m.M
	b = m.StepsLeft
	aM = 1
	cz = m.G1
	if cz == aM {
		aN = aH
		aO = aI
		aP = e
		aQ = aJ
		aR = aM
		goto g
	}
	goto av
ar:
	m.G0 = G + 16
	aS = e
	goto f
x:
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 2
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	aU = 0
	aV = base.B2i32(cM&128 == aU)
	if aV == aU {
		goto aw
	}
	aX = aV
ax:
	aa = aX
	goto y
aw:
	cN = *(*int32)(unsafe.Add(a, uint32(d)))
	aW = cN | 32768
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	aX = aW
	goto ax
z:
	m.StepsLeft = b - 1
	cP = Fn5897(m, d, c)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == 1 {
		q = c
		r = d
		s = aa
		t = 2
		goto a
	}
	n = cP
	goto A
B:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY&32768 == 0 {
		goto ay
	}
	cS = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aZ = cS
az:
	I = base.B2i32(aZ == 0)
	goto C
ay:
	aZ = int32(uint32(aY)>>16) & 15
	goto az
D:
	a0 = cT
	goto E
F:
	m.StepsLeft = b - 1
	Fn5884(m, n, 2849, n)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == 1 {
		q = I
		r = d
		s = n
		t = 3
		goto a
	}
	goto G
H:
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if cX&-33521664 != 32768 {
		goto b
	}
	ab = d + 16
	goto I
J:
	m.StepsLeft = b - 1
	Fn9360(m, ab)
	a = m.M
	b = m.StepsLeft
	cZ = m.G1
	if cZ == 1 {
		q = ab
		r = d
		s = n
		t = 4
		goto a
	}
	goto b
K:
	m.StepsLeft = b
	return n
}
func Fn6095(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, bu, bv, bw, bx, by, w, bz, bA, bB, bC, T, x, av, o, bD int32
	var bE, bF, bG, bH, bI, bJ, d, bK, bL, y, z, n, bM, aw, U, bN int32
	var bO, bP, bQ, bR, ax, bS, bT, A, ay, bU, bV, bW, bX, bY, bZ, b0 int32
	var az, b1, aA, j, aB, b2, b3, b4, aC, b5, b6, V, b7, aD, b8, b9 int32
	var ca, cb, cc, cd, ce, aE, cf, cg, ch, aF, ci, aG, cj, ck, B, cl int32
	var cm, aH, cn, c, co, aI, cp, aJ, cq, W, aK, C, X, cr, Y, cs int32
	var ct, cu, cv, cw, aL, cx, cy, Z, aM, cz, aa, cA, cB, cC, cD, cE int32
	var cF, cG, cH, aN, cI, cJ, ab, cK, aO, cL, cM, ac, cN, cO, cP, cQ int32
	var cR, cS, aP, cT, cU, cV, aQ, cW, k, cX, cY, D, cZ, E, c0, p int32
	var c1, c2, c3, c4, c5, F, c6, c7, c8, c9, G, aR, aS, aT, da, db int32
	var dc, dd, de, df, dg, aU, dh, di, ad, aV, aW, aX, aY, aZ, dj, H int32
	var dk, a0, I, a1, J, dl, a2, dm, a3, a4, a5, a6, a7, dn, ae, af int32
	var do, a8, ag, dp, dq, dr, ds, dt, du, dv, dw, K, dx, dy, dz, dA int32
	var ah, dB, q, dC, dD, dE, dF, dG, dH, dI, l, dJ, dK, dL, dM, dN int32
	var dO, dP, dQ, a9, dR, dS, ba, ai, dT, aj, bb, ak, al, dU, bc, dV int32
	var bd, r, dW, dX, dY, dZ, d0, be, d1, d2, d3, d4, d5, am, d6, s int32
	var d7, d8, L, d9, ea, eb, ec, ed, N, ee, ef, eg, eh, O, an, ao int32
	var ap, ei, ej, ek, el, em, en, eo, aq, ep, eq, P, er, bf, bg, es int32
	var et, t, eu, ev, ew, ex, ar, as, at, ey, ez, bh, eA, bi, eB, bj int32
	var bk, bl, bm, bn, eC, eD, eE, eF, eG, eH, Q, eI, eJ, eK, bo, eL int32
	var bp, u, eM, eN, e, eO, bq, eP, eQ, au, eR, br, eS, eT, eU, eV int32
	var R, eW, eX, bs, bt, eY, eZ, e0, f, g, h, i, e1, e2, e3, e4 int32
	var e5, e6, S, e7, e8, e9 int32
	v = 0
	bu = m.G1
	if bu == 2 {
		goto p
	}
	T = l0
	x = v
	av = v
	o = v
q:
	bD = m.G1
	if bD == 2 {
		goto r
	}
	d = v
s:
	bK = m.G1
	if bK == 0 {
		goto t
	}
	z = T
	n = av
u:
	bM = m.G1
	aw = 0
	if base.B2i32(bM == aw)|base.B2i32(d == aw) != 0 {
		goto v
	}
	aG = z
w:
	cj = m.G1
	if cj == 0 {
		goto x
	}
	B = aG
y:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(d == 1) != 0 {
		goto z
	}
	c = B
A:
	co = m.G1
	if co == 0 {
		goto B
	}
	X = x
C:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(d == 2) != 0 {
		goto D
	}
	k = o
E:
	cX = m.G1
	if cX == 0 {
		goto F
	}
	D = X
G:
	cZ = m.G1
	if cZ == 0 {
		goto H
	}
	E = D
I:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(d == 3) != 0 {
		goto J
	}
K:
	ah = E
L:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(d == 4) != 0 {
		goto M
	}
	s = ah
N:
	d7 = m.G1
	if d7|s != 0 {
		goto O
	}
	u = 2
P:
	eM = m.G1
	if eM == 0 {
		goto Q
	}
R:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(d == 6) != 0 {
		goto S
	}
	R = k
T:
	eW = m.G1
	eX = m.G1
	if eX != 0 {
		goto U
	}
	bs = base.B2i32(R == 2)
V:
	if bs != 0 {
		goto W
	}
	bt = 1
X:
	if bt != 0 {
		goto Y
	}
Z:
	e0 = m.G1
	if e0 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 16
	by = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(by)))
	bz = *(*int32)(unsafe.Add(a, uint32(w)))
	bA = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(w)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(w)+4))
	T = bz
	x = bC
	av = bA
	o = bB
	goto q
a:
	e1 = m.G2
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = i
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 + 4
	e6 = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(S))) = f
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = h
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 16
	m.StepsLeft = b
	return 0
r:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	d = bJ
	goto s
t:
	bL = m.G0
	y = bL - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = T
	z = y + 8
	n = y
	goto u
v:
	U = 0
	bN = m.G1
	if bN == 2 {
		goto ab
	}
	A = z
	ay = U
ac:
	bU = m.G1
	if bU == 2 {
		goto ad
	}
	az = U
ae:
	b1 = m.G1
	if b1 == 0 {
		goto af
	}
	j = ay
	aB = U
ag:
	b2 = m.G1
	if b2 == 0 {
		goto ah
	}
ai:
	b4 = m.G1
	aC = 0
	if base.B2i32(b4 == aC)|base.B2i32(az == aC) != 0 {
		goto aj
	}
	V = j
ak:
	b7 = m.G1
	if b7 == 0 {
		goto al
	}
am:
	aD = V
an:
	b8 = m.G1
	if b8 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ci = m.G1
	if ci == 1 {
		f = z
		g = x
		h = o
		i = 0
		goto a
	}
	aG = aF
	goto w
ab:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 8
	bR = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(ax)))
	bT = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	A = bS
	ay = bT
	goto ac
ap:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 4
	ce = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = A
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = j
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + 8
	aF = 0
	goto e
ad:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	az = b0
	goto ae
af:
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	j = aA
	aB = base.B2i32(aA == 0)
	goto ag
ah:
	if aB != 0 {
		goto f
	}
	if j&3 != 0 {
		goto f
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if b3&31 == 5 {
		aD = j
		goto an
	}
f:
	goto ai
aj:
	m.StepsLeft = b - 1
	b5 = Fn7561(m, j, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == 1 {
		goto ap
	}
	V = b5
	goto ak
al:
	*(*int32)(unsafe.Add(a, uint32(A))) = V
	goto am
ao:
	aF = aD
	goto e
x:
	ck = *(*int32)(unsafe.Add(a, uint32(n)+8))
	B = ck
	goto y
z:
	m.StepsLeft = b - 1
	cm = Fn6091(m, B, 25268451)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cn = m.G1
	if cn == aH {
		f = B
		g = x
		h = o
		i = aH
		goto a
	}
	c = cm
	goto A
B:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	cp = base.B2i32(aI != 84)
	if aI != 84 {
		C = cp
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	cq = base.B2i32(aJ != 90)
	if aJ != 90 {
		C = cq
		goto c
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if W != 0 {
		C = W
		goto c
	}
	aK = 0
	*(*int32)(unsafe.Add(a, _consts[62])) = aK
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(aK)
	C = W
c:
	X = C
	goto C
D:
	Y = 0
	cs = m.G1
	if cs == 2 {
		goto aq
	}
	Z = Y
	aM = Y
ar:
	cz = m.G1
	if cz != 0 {
		goto as
	}
	aa = 0
at:
	cA = m.G1
	cB = m.G1
	if cB == 2 {
		goto au
	}
	aN = Y
av:
	if base.B2i32(cA == 0)|base.B2i32(aN == 0) != 0 {
		goto aw
	}
	ab = Z
ax:
	cK = m.G1
	if cK == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cW = m.G1
	if cW == 1 {
		f = c
		g = X
		h = o
		i = 2
		goto a
	}
	k = aQ
	goto E
aq:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(aL)))
	cy = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	Z = cy
	aM = cx
	goto ar
az:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aa
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = Z
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 8
	aQ = 0
	goto g
as:
	aa = aM
	goto at
au:
	cC = m.G2
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cE - 4
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	aN = cH
	goto av
aw:
	m.StepsLeft = b - 1
	cI = Fn4558(m)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == 1 {
		goto az
	}
	ab = cI
	goto ax
ay:
	if ab < 0 {
		ac = aa
		goto h
	}
	aO = ab & 16777215
	cL = *(*int32)(unsafe.Add(a, _consts[18]))
	if cL <= aO {
		ac = 0
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aO<<4)+uint32(_consts[19])))
	ac = cM
h:
	aQ = ac
	goto g
F:
	cY = *(*int32)(unsafe.Add(a, _consts[52]))
	D = cY
	goto G
H:
	if D != 0 {
		ah = D
		goto L
	}
	E = n + 12
	goto I
J:
	p = 0
	c1 = m.G1
	if c1 == 2 {
		goto aA
	}
	G = E
	aR = p
	aS = p
	aT = p
aB:
	da = m.G1
	if da == 2 {
		goto aC
	}
	aU = p
aD:
	dh = m.G1
	if dh == 0 {
		goto aE
	}
	a0 = p
	I = aR
	a1 = aS
	J = aT
aF:
	dl = m.G1
	if dl == 0 {
		goto aG
	}
	af = a1
aH:
	do = m.G1
	a8 = 0
	if base.B2i32(do == a8)|base.B2i32(aU == a8) != 0 {
		goto aI
	}
i:
	dq = m.G1
	if dq == 0 {
		goto aJ
	}
j:
	dA = m.G1
	if dA == 1 {
		f = c
		g = E
		h = k
		i = 3
		goto a
	}
	goto K
aA:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 16
	c5 = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(F)))
	c7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	G = c6
	aR = c9
	aS = c7
	aT = c8
	goto aB
aK:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = ag
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(K))) = G
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 16
	goto j
aC:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aU = dg
	goto aD
aE:
	di = m.G0
	ad = di - 16
	m.G0 = ad
	aV = *(*int32)(unsafe.Add(a, _consts[6]))
	aW = *(*int32)(unsafe.Add(a, _consts[52]))
	if aW != 0 {
		H = aW
		goto k
	}
	m.StepsLeft = b - 1
	aX = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = aX
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(aX+28)))
	if aZ == aY {
		H = aY
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(aZ+12)))
	H = dj
k:
	dk = *(*int32)(unsafe.Add(a, uint32(aV+44)))
	a0 = base.B2i32(H != dk)
	I = ad
	a1 = H
	J = aV
	goto aF
aG:
	if a0 == 0 {
		goto aL
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[52]))
	if a4 != 0 {
		ae = a4
		goto l
	}
	m.StepsLeft = b - 1
	a5 = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a5
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, uint32(a5+28)))
	if a7 == a6 {
		ae = a6
		goto l
	}
	dn = *(*int32)(unsafe.Add(a, uint32(a7+12)))
	ae = dn
l:
	af = ae
	goto aH
aL:
	a2 = J + 48
	dm = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = dm + 1
	*(*int32)(unsafe.Add(a, uint32(a2))) = a3
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	goto i
aI:
	ag = 0
	m.StepsLeft = b - 1
	Fn11375(m, af, J, ag, ag, G)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto aK
	}
	goto i
aJ:
	m.G0 = I + 16
	goto j
M:
	q = 0
	dC = m.G1
	if dC == 2 {
		goto aM
	}
	l = c
aN:
	dJ = m.G1
	dK = m.G1
	if dK == 2 {
		goto aO
	}
	a9 = q
aP:
	if base.B2i32(dJ == 0)|base.B2i32(a9 == 0) != 0 {
		goto aQ
	}
aR:
	dS = m.G1
	if dS == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d6 = m.G1
	if d6 == 1 {
		f = c
		g = ah
		h = k
		i = 4
		goto a
	}
	s = am
	goto N
aM:
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF - 4
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	l = dI
	goto aN
aT:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	be = 4
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + be
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = l
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + be
	am = 0
	goto d
aO:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 4
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	a9 = dQ
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn12443(m)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto aT
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	ba = Fn12606(m, l, 61)
	a = m.M
	b = m.StepsLeft
	if l == ba {
		goto aU
	}
	ai = ba - l
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ai+l))))
	if dT != 0 {
		r = q
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, _consts[64]))
	if aj == 0 {
		r = q
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bb == 0 {
		r = q
		goto b
	}
	ak = bb
	al = aj + 4
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	dU = Fn12616(m, l, ak, ai)
	a = m.M
	b = m.StepsLeft
	if dU == 0 {
		goto aW
	}
aX:
	bd = *(*int32)(unsafe.Add(a, uint32(al)))
	if bd != 0 {
		ak = bd
		al = al + 4
		goto aV
	}
	r = q
b:
	am = r
	goto d
aU:
	am = 0
	goto d
aY:
	r = bc + 1
	goto b
aW:
	bc = ak + ai
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if dV == 61 {
		goto aY
	}
	goto aX
O:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(d == 5) != 0 {
		goto aZ
	}
	bp = s
a0:
	u = bp
	goto P
aZ:
	L = 0
	d9 = m.G1
	if d9 == 2 {
		goto a1
	}
	O = s
	an = L
	ao = L
	ap = L
a2:
	ei = m.G1
	if ei == 2 {
		goto a3
	}
	aq = L
a4:
	ep = m.G1
	if ep == 0 {
		goto a5
	}
	P = O
a6:
	er = m.G1
	bf = 0
	if base.B2i32(er == bf)|base.B2i32(aq == bf) != 0 {
		goto a7
	}
a8:
	et = m.G1
	if et == 0 {
		goto a9
	}
	t = P
ba:
	eu = m.G1
	if eu == 0 {
		goto bb
	}
	ar = an
	as = ao
	at = ap
bc:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(aq == 1) != 0 {
		goto bd
	}
	bi = t
be:
	eB = m.G1
	if eB == 0 {
		goto bf
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	eL = m.G1
	if eL == 1 {
		f = c
		g = s
		h = k
		i = 5
		goto a
	}
	bp = bo
	goto a0
a1:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 16
	ed = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(N)))
	ef = *(*int32)(unsafe.Add(a, uint32(N)+4))
	eg = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eh = *(*int32)(unsafe.Add(a, uint32(N)+12))
	O = ee
	an = eh
	ao = ef
	ap = eg
	goto a2
n:
	eC = m.G2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	*(*int32)(unsafe.Add(a, uint32(eD))) = bn
	eE = m.G2
	eF = m.G2
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = eG + 4
	eH = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = bj
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = bl
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = bk
	eI = m.G2
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = eK + 16
	bo = 0
	goto m
a3:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	aq = eo
	goto a4
a5:
	if O != 0 {
		t = O
		goto ba
	}
	eq = *(*int32)(unsafe.Add(a, _consts[7]))
	P = eq
	goto a6
a7:
	bg = 0
	m.StepsLeft = b - 1
	Fn4979(m, P, 25234939, bg)
	a = m.M
	b = m.StepsLeft
	es = m.G1
	if es == 1 {
		bj = P
		bk = an
		bl = ao
		bm = ap
		bn = bg
		goto n
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	ev = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	ew = Fn12614(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ex = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	ar = ew
	as = ex
	at = ev
	goto bc
bd:
	m.StepsLeft = b - 1
	ez = Fn9412(m, at, t, ar, as)
	a = m.M
	b = m.StepsLeft
	bh = 1
	eA = m.G1
	if eA == bh {
		bj = t
		bk = ar
		bl = as
		bm = at
		bn = bh
		goto n
	}
	bi = ez
	goto be
bf:
	bo = bi
	goto m
Q:
	eN = *(*int32)(unsafe.Add(a, _consts[52]))
	if eN == 0 {
		goto bg
	}
bh:
	goto R
bg:
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	eO = *(*int32)(unsafe.Add(a, uint32(e+184)))
	bq = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if eO != bq {
		goto o
	}
	eP = *(*int32)(unsafe.Add(a, uint32(e+188)))
	eQ = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if eP != eQ {
		goto o
	}
	m.StepsLeft = b - 1
	Fn9990(m, e, bq)
	a = m.M
	b = m.StepsLeft
o:
	au = e + 48
	eR = *(*int32)(unsafe.Add(a, uint32(au)))
	br = eR - 1
	*(*int32)(unsafe.Add(a, uint32(au))) = br
	*(*int32)(unsafe.Add(a, uint32(n+12))) = br
	eS = *(*int32)(unsafe.Add(a, uint32(au)))
	if eS == 0 {
		goto bi
	}
bj:
	goto bh
bi:
	*(*int32)(unsafe.Add(a, uint32(e+44))) = 0
	m.StepsLeft = b - 1
	Fn9972(m, e+40)
	a = m.M
	b = m.StepsLeft
	goto bj
S:
	m.StepsLeft = b - 1
	eU = Fn5965(m, u, k)
	a = m.M
	b = m.StepsLeft
	eV = m.G1
	if eV == 1 {
		f = c
		g = u
		h = k
		i = 6
		goto a
	}
	R = eU
	goto T
U:
	bs = u
	goto V
W:
	bt = eW
	goto X
Y:
	eY = m.G1
	if base.B2i32(eY == 0)|base.B2i32(d == 7) != 0 {
		goto bk
	}
bl:
	goto Z
bk:
	m.StepsLeft = b - 1
	Fn5962(m, c, 0)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == 1 {
		f = c
		g = u
		h = R
		i = 7
		goto a
	}
	goto bl
aa:
	m.G0 = n + 16
	m.StepsLeft = b
	return R
}
func Fn6222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aJ, aK, aL, aM, aN, g, aO, aP, aQ, aR, aS, aT, aU, i, j int32
	var k, Y, Z, aa, ab, aV, aW, aX, aY, aZ, a0, a1, p, a2, a3, K int32
	var ac, L, a4, a5, N, c, q, u, O, a6, a7, l, a8, ad, ae, a9 int32
	var ba, bb, bc, bd, r, be, bf, bg, bh, bi, P, Q, v, s, af, bj int32
	var bk, bl, bm, bn, bo, bp, R, bq, br, ag, d, bs, ah, ai, bt, bu int32
	var w, bv, bw, bx, aj, by, ak, bz, al, am, bA, bB, bC, bD, bE, bF int32
	var t, bG, bH, bI, an, bJ, e, bK, ao, ap, S, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, x, bT, bU, bV, bW, bX, bY, bZ, b0, aq, ar, b1, b2 int32
	var as, b3, b4, b5, b6, b7, b8, at, b9, ca, cb, cc, cd, au, av, ce int32
	var T, cf, f, y, z, cg, aw, ax, ch, ci, ay, A, B, cj, az, ck int32
	var aA, cl, cm, cn, co, cp, U, cq, cr, cs, C, V, aB, ct, cu, cv int32
	var cw, cx, cy, cz, aC, cA, cB, aD, n, cC, aE, aF, cD, cE, cF, cG int32
	var cH, cI, cJ, cK, cL, cM, W, cN, cO, cP, cQ, cR, cS, X, cT, aG int32
	var cU, cV, aH, D, cW, E, F, G, H, I, J, cX, cY, cZ, c0, c1 int32
	var c2, h, c3, c4, c5 int32
	var aI, c6 int64
	o = 0
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	i = l0
	j = l1
	k = l2
	Y = o
	Z = o
	aa = o
	ab = o
i:
	aV = m.G1
	if aV == 2 {
		goto j
	}
	p = o
k:
	a2 = m.G1
	if a2 == 0 {
		goto l
	}
	c = Y
	q = Z
	u = aa
	O = ab
m:
	a6 = m.G1
	if a6 == 0 {
		goto n
	}
	l = u
o:
	a8 = m.G1
	ad = 0
	if base.B2i32(a8 == ad)|base.B2i32(p == ad) != 0 {
		goto p
	}
	e = q
q:
	bK = m.G1
	if bK == 0 {
		goto r
	}
	S = i
s:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
	T = S
u:
	cf = m.G1
	if cf == 0 {
		D = T
		goto b
	}
	f = T
	y = e
	z = l
c:
	cg = m.G1
	if cg == 0 {
		goto v
	}
	A = j
	B = k
w:
	cj = m.G1
	if A != 0 {
		goto x
	}
	az = 1
y:
	if az != 0 {
		goto z
	}
A:
	cS = m.G1
	if cS != 0 {
		goto B
	}
	X = c + 20
C:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(p == 3) != 0 {
		goto D
	}
	aH = f
E:
	D = aH
b:
	cW = m.G1
	if cW == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 28
	aN = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = aO
	j = aU
	k = aP
	Y = aQ
	Z = aR
	aa = aS
	ab = aT
	goto i
a:
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = J
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + 4
	c2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = O
	c3 = m.G2
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c5 + 28
	m.StepsLeft = b
	return 0
j:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 4
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	p = a1
	goto k
l:
	a3 = m.G0
	K = a3 - 48
	m.G0 = K
	ac = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = ac
	L = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	a4 = *(*int32)(unsafe.Add(a, uint32(L+248)))
	if a4 == 0 {
		goto G
	}
	N = 2
H:
	c = K
	q = N
	u = base.B2i32(N == 2)
	O = L
	goto m
G:
	a5 = *(*int32)(unsafe.Add(a, uint32(L+244)))
	N = a5
	goto H
n:
	if u != 0 {
		f = i
		y = q
		z = u
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	l = a7
	goto o
p:
	ae = 0
	a9 = m.G1
	if a9 == 2 {
		goto I
	}
	P = q
	Q = l
	v = j
	s = k
	af = ae
J:
	bj = m.G1
	if bj == 2 {
		goto K
	}
	R = ae
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
	d = af
N:
	bs = m.G1
	ah = 0
	if base.B2i32(bs == ah)|base.B2i32(R == ah) != 0 {
		goto O
	}
	w = v
P:
	bv = m.G1
	if bv == 0 {
		goto Q
	}
R:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(R == 1) != 0 {
		goto S
	}
	ak = s
T:
	bz = m.G1
	if bz == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bJ = m.G1
	if bJ == 1 {
		E = i
		F = j
		G = k
		H = q
		I = l
		J = 0
		goto a
	}
	e = an
	goto q
I:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 20
	bd = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(r)))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(r)+4))
	P = be
	Q = bi
	v = bf
	s = bg
	af = bh
	goto J
e:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = am
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(t))) = P
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = d
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 20
	an = 0
	goto d
K:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	R = bp
	goto L
M:
	br = m.G0
	ag = br - 32
	m.G0 = ag
	d = ag
	goto N
O:
	ai = 0
	m.StepsLeft = b - 1
	bt = Fn6531(m, v, s, ai)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == 1 {
		al = v
		am = ai
		goto e
	}
	w = bt
	goto P
Q:
	aI = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	goto R
S:
	m.StepsLeft = b - 1
	bx = Fn5194(m, 4270, d, 4271, w)
	a = m.M
	b = m.StepsLeft
	aj = 1
	by = m.G1
	if by == aj {
		al = w
		am = aj
		goto e
	}
	ak = bx
	goto T
U:
	m.G0 = d + 32
	an = ak
	goto d
r:
	if e == 10 {
		f = i
		y = e
		z = l
		goto c
	}
	ao = 0
	ap = base.B2i32(e&1 == ao)
	if ap != ao {
		S = ap
		goto s
	}
	if !(e < 0) {
		D = int32(uint32(e) >> 1)
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = 0 - e>>1
	D = -1
	goto b
t:
	bM = m.G1
	if bM == 2 {
		goto V
	}
	x = e
W:
	bT = m.G1
	bU = m.G1
	if bU == 2 {
		goto X
	}
	aq = 0
Y:
	if base.B2i32(bT == 0)|base.B2i32(aq == 0) != 0 {
		goto Z
	}
	as = x
aa:
	b3 = m.G1
	if b3 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	av = 1
	ce = m.G1
	if ce == av {
		E = S
		F = j
		G = k
		H = e
		I = l
		J = av
		goto a
	}
	T = au
	goto u
V:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	x = bS
	goto W
ac:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ar
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	at = 4
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + at
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = x
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + at
	au = 0
	goto f
X:
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX - 4
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aq = b0
	goto Y
Z:
	ar = 0
	m.StepsLeft = b - 1
	b1 = Fn7372(m, x, ar)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		goto ac
	}
	as = b1
	goto aa
ab:
	au = as
	goto f
v:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	ax = 8
	ch = *(*int32)(unsafe.Add(a, uint32(O+ax)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	ci = *(*int32)(unsafe.Add(a, uint32(f+ax)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ci
	ay = *(*int32)(unsafe.Add(a, uint32(f+128)))
	A = base.B2i32(ay == 2)
	B = ay
	goto w
x:
	az = cj
	goto y
z:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(p == 2) != 0 {
		goto ad
	}
ae:
	cR = m.G1
	if cR == 0 {
		goto af
	}
ag:
	goto A
ad:
	aA = 0
	cl = m.G1
	if cl == 2 {
		goto ah
	}
	C = c
	V = B
	aB = aA
ai:
	ct = m.G1
	if ct == 2 {
		goto aj
	}
	aC = aA
ak:
	cA = m.G1
	if cA == 0 {
		goto al
	}
	n = aB
am:
	cC = m.G1
	aE = 0
	if base.B2i32(cC == aE)|base.B2i32(aC == aE) != 0 {
		goto an
	}
ao:
	cE = m.G1
	if cE == 0 {
		goto ap
	}
g:
	cQ = m.G1
	if cQ == 1 {
		E = f
		F = A
		G = B
		H = y
		I = z
		J = 2
		goto a
	}
	goto ae
ah:
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co - 12
	cp = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cp)))
	cq = *(*int32)(unsafe.Add(a, uint32(U)))
	cr = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(U)+8))
	C = cq
	V = cr
	aB = cs
	goto ai
aq:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = 0
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(W))) = C
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = n
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	goto g
aj:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aC = cz
	goto ak
al:
	cB = m.G0
	aD = cB - 16
	m.G0 = aD
	n = aD
	goto am
an:
	aF = 1
	m.StepsLeft = b - 1
	Fn10273(m, n, V, aF)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == aF {
		goto aq
	}
	goto ao
ap:
	cF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c6 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(C))) = c6
	cG = base.I32_div_s(cF, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_s(cG)
	m.G0 = n + 16
	goto g
af:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c
	goto ag
B:
	X = A
	goto C
D:
	aG = 1
	m.StepsLeft = b - 1
	cU = Fn10099(m, f, 3049, X, aG)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == aG {
		E = f
		F = X
		G = B
		H = y
		I = z
		J = 3
		goto a
	}
	aH = cU
	goto E
F:
	m.G0 = c + 48
	m.StepsLeft = b
	return D
}
func Fn6411(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, az, aA, aB, aC, aD, q, aE, aF, aG, aH, aI, h, B, C, D int32
	var E, aJ, aK, aL, aM, aN, aO, aP, g, aQ, ac, aR, aS, F, aT, c int32
	var ad, ae, w, aU, aV, af, G, d, aW, ag, aX, aY, r, aZ, ah, a0 int32
	var a1, ai, a2, H, a3, s, a4, a5, aj, I, ak, a6, a7, t, a8, i int32
	var a9, ba, bb, bc, bd, e, be, bf, bg, bh, bi, bj, bk, bl, J, K int32
	var L, N, O, al, am, an, bm, bn, bo, bp, bq, br, bs, ao, bt, bu int32
	var P, Q, bv, bw, ap, x, R, S, T, bx, aq, by, bz, ar, bA, bB int32
	var bC, bD, bE, bF, bG, f, bH, bI, bJ, as, bK, U, bL, V, y, W int32
	var bM, bN, bO, at, au, z, A, bP, X, bQ, av, bR, aw, bS, Y, u int32
	var bT, bU, bV, bW, ax, bX, Z, bY, bZ, b0, aa, b1, ay, ab, b2, j int32
	var k, l, n, o, b3, b4, b5, b6, b7, b8, v, b9, ca, cb int32
	p = 0
	az = m.G1
	if az == 2 {
		goto e
	}
	h = l0
	B = p
	C = p
	D = p
	E = p
f:
	aJ = m.G1
	if aJ == 2 {
		goto g
	}
	g = p
h:
	aQ = m.G1
	ac = 0
	if base.B2i32(aQ == ac)|base.B2i32(g == ac) != 0 {
		goto i
	}
	F = C
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	c = D
l:
	ad = B
	ae = F
	w = E
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = m.G1
	if aU == 0 {
		goto n
	}
	G = ad
	d = ae
o:
	aW = m.G1
	if aW == 0 {
		goto p
	}
	r = G
q:
	aZ = m.G1
	if r != 0 {
		goto r
	}
	ah = 1
s:
	if ah != 0 {
		goto t
	}
	s = r
u:
	a4 = m.G1
	if a4 == 0 {
		goto v
	}
	t = w
w:
	a8 = m.G1
	if base.B2i32(a8 == 0)|base.B2i32(g == 2) != 0 {
		goto x
	}
	U = d
y:
	bL = m.G1
	if bL == 0 {
		au = s
		z = U
		A = t
		goto z
	}
	V = s
	y = U
	W = t
A:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
	at = y
C:
	au = V
	z = at
	A = W
z:
	bP = m.G1
	if bP != 0 {
		goto D
	}
	X = base.B2i32(z != 2)
E:
	bQ = m.G1
	if bQ == 0 {
		goto F
	}
	Y = X
	u = z
G:
	bT = m.G1
	if base.B2i32(bT == 0)|base.B2i32(g == 4) != 0 {
		goto H
	}
I:
	bV = m.G1
	if bV == 0 {
		goto J
	}
	Z = Y
K:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(g == 5) != 0 {
		goto L
	}
	aa = Z
M:
	b1 = m.G1
	if aa != 0 {
		goto N
	}
	ay = 1
O:
	if ay == 0 {
		ad = aa
		ae = u
		w = A
		goto m
	}
	ab = u
b:
	b2 = m.G1
	if b2 == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 20
	aD = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	aF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	h = aE
	B = aI
	C = aH
	D = aF
	E = aG
	goto f
a:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = o
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = n
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 20
	m.StepsLeft = b
	return 0
g:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	g = aP
	goto h
i:
	m.StepsLeft = b - 1
	aR = Fn6293(m, h)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		j = B
		k = C
		l = D
		n = E
		o = 0
		goto a
	}
	F = aR
	goto j
k:
	if F != 0 {
		c = h + 20
		goto l
	}
	m.StepsLeft = b
	return 2
n:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	af = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	G = base.B2i32(af == 0)
	d = af
	goto o
p:
	if G != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = base.B2i32(ag&31 == 11)
	if ag&31 == 11 {
		V = aX
		y = d
		W = w
		goto A
	}
c:
	aY = *(*int32)(unsafe.Add(a, _consts[65]))
	r = aY
	goto q
r:
	ah = aZ
	goto s
t:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(g == 1) != 0 {
		goto Q
	}
	H = r
R:
	a3 = m.G1
	if a3 == 0 {
		goto S
	}
T:
	s = H
	goto u
Q:
	m.StepsLeft = b - 1
	a1 = Fn9884(m, 25296871, 4)
	a = m.M
	b = m.StepsLeft
	ai = 1
	a2 = m.G1
	if a2 == ai {
		j = r
		k = d
		l = c
		n = w
		o = ai
		goto a
	}
	H = a1
	goto R
S:
	*(*int32)(unsafe.Add(a, _consts[65])) = H
	goto T
v:
	a5 = m.G0
	aj = 16
	I = a5 - aj
	m.G0 = I
	m.StepsLeft = b - 1
	ak = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = ak
	a6 = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	m.StepsLeft = b - 1
	a7 = Fn10718(m, a6)
	a = m.M
	b = m.StepsLeft
	m.G0 = I + aj
	t = base.B2i32(a7 != 0)
	goto w
x:
	i = 0
	a9 = m.G1
	if a9 == 2 {
		goto U
	}
	J = d
	K = s
	L = i
	N = i
	O = t
	al = i
	am = i
	an = i
V:
	bm = m.G1
	if bm == 2 {
		goto W
	}
	ao = i
X:
	bt = m.G1
	if bt == 0 {
		goto Y
	}
	x = O
	R = al
	S = am
	T = an
Z:
	bx = m.G1
	aq = 0
	if base.B2i32(bx == aq)|base.B2i32(ao == aq) != 0 {
		goto aa
	}
	ar = x
ab:
	bA = m.G1
	if bA == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bK = m.G1
	if bK == 1 {
		j = s
		k = d
		l = c
		n = t
		o = 2
		goto a
	}
	U = as
	goto y
U:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 32
	bd = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+28))
	J = be
	K = bf
	L = bg
	N = bh
	O = bi
	al = bl
	am = bj
	an = bk
	goto V
ad:
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = 0
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF + 4
	bG = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = T
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = R
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 32
	as = 0
	goto d
W:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	ao = bs
	goto X
Y:
	bu = m.G0
	P = bu - 16
	m.G0 = P
	Q = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = Q
	bv = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+12)))
	if O != 0 {
		goto ae
	}
	ap = 0
af:
	x = ap
	R = bw
	S = P
	T = Q
	goto Z
ae:
	ap = 3
	goto af
aa:
	m.StepsLeft = b - 1
	by = Fn10959(m, T, J, K, L, N, x, R)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		goto ad
	}
	ar = by
	goto ab
ac:
	m.G0 = S + 16
	as = ar
	goto d
B:
	m.StepsLeft = b - 1
	bN = Fn6358(m, y)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		j = V
		k = y
		l = c
		n = W
		o = 3
		goto a
	}
	at = bN
	goto C
D:
	X = au
	goto E
F:
	if X != 0 {
		ab = z
		goto b
	}
	av = 2
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bR+41))))
	bS = base.B2i32(aw == 255)
	if aw == 255 {
		ab = av
		goto b
	}
	Y = bS
	u = av
	goto G
H:
	m.StepsLeft = b - 1
	Fn6296(m, h)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		j = Y
		k = u
		l = c
		n = A
		o = 4
		goto a
	}
	goto I
J:
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	ax = bW + 41
	bX = 1
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(bX)
	Z = ax
	goto K
L:
	m.StepsLeft = b - 1
	bZ = Fn6293(m, h)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		j = Z
		k = u
		l = c
		n = A
		o = 5
		goto a
	}
	aa = bZ
	goto M
N:
	ay = b1
	goto O
P:
	m.StepsLeft = b
	return ab
}
func Fn6412(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, aV, aW, aX, aY, aZ, v, a0, a1, a2, a3, a4, j, J, K, L int32
	var N, a5, a6, a7, a8, a9, ba, bb, h, bc, ap, bd, be, O, bf, d int32
	var aq, ar, C, bg, bh, as, P, e, bi, at, bj, bk, w, bl, au, bm int32
	var bn, av, bo, Q, bp, x, bq, br, aw, R, ax, bs, bt, y, bu, k int32
	var bv, bw, bx, by, bz, f, bA, bB, bC, bD, bE, bF, bG, bH, S, T int32
	var U, V, W, ay, az, aA, bI, bJ, bK, bL, bM, bN, bO, aB, bP, bQ int32
	var X, Y, bR, bS, aC, D, Z, aa, ab, bT, aD, bU, bV, aE, bW, bX int32
	var bY, bZ, b0, b1, b2, g, b3, b4, b5, aF, b6, ac, b7, ad, E, ae int32
	var b8, aG, b9, ca, cb, cc, cd, ce, cf, c, cg, ch, ci, cj, ck, cl int32
	var cm, i, cn, af, co, cp, aH, aI, aJ, ag, cq, aK, cr, cs, z, ct int32
	var F, cu, cv, aL, cw, ah, cx, l, cy, cz, cA, aM, cB, cC, G, cD int32
	var cE, cF, ai, cG, cH, cI, cJ, aj, cK, cL, cM, n, o, cN, cO, cP int32
	var cQ, cR, aN, cS, cT, cU, cV, cW, aO, cX, aP, aQ, H, I, cY, ak int32
	var cZ, aR, c0, aS, c1, al, A, c2, c3, c4, c5, aT, c6, am, c7, c8 int32
	var c9, an, da, aU, ao, db, p, q, r, s, t, dc, dd, de, df, dg int32
	var dh, B, di, dj, dk int32
	u = 0
	aV = m.G1
	if aV == 2 {
		goto h
	}
	j = l0
	J = u
	K = u
	L = u
	N = u
i:
	a5 = m.G1
	if a5 == 2 {
		goto j
	}
	h = u
k:
	bc = m.G1
	ap = 0
	if base.B2i32(bc == ap)|base.B2i32(h == ap) != 0 {
		goto l
	}
	O = K
m:
	bf = m.G1
	if bf == 0 {
		goto n
	}
	d = L
o:
	aq = J
	ar = O
	C = N
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = m.G1
	if bg == 0 {
		goto q
	}
	P = aq
	e = ar
r:
	bi = m.G1
	if bi == 0 {
		goto s
	}
	w = P
t:
	bl = m.G1
	if w != 0 {
		goto u
	}
	au = 1
v:
	if au != 0 {
		goto w
	}
	x = w
x:
	bq = m.G1
	if bq == 0 {
		goto y
	}
	y = C
z:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(h == 2) != 0 {
		goto A
	}
	ac = e
B:
	b7 = m.G1
	if b7 == 0 {
		aQ = x
		H = ac
		I = y
		goto C
	}
	ad = x
	E = ac
	ae = y
D:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
	aP = E
F:
	aQ = ad
	H = aP
	I = ae
C:
	cY = m.G1
	if cY != 0 {
		goto G
	}
	ak = base.B2i32(H != 2)
H:
	cZ = m.G1
	if cZ == 0 {
		goto I
	}
	al = ak
	A = H
J:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(h == 4) != 0 {
		goto K
	}
L:
	c4 = m.G1
	if c4 == 0 {
		goto M
	}
	am = al
N:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(h == 5) != 0 {
		goto O
	}
	an = am
P:
	da = m.G1
	if an != 0 {
		goto Q
	}
	aU = 1
R:
	if aU == 0 {
		aq = an
		ar = A
		C = I
		goto p
	}
	ao = A
d:
	db = m.G1
	if db == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY - 20
	aZ = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	a1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	j = a0
	J = a4
	K = a3
	L = a1
	N = a2
	goto i
a:
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = t
	de = m.G2
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(de))) = dg + 4
	dh = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = s
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk + 20
	m.StepsLeft = b
	return 0
j:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	h = bb
	goto k
l:
	m.StepsLeft = b - 1
	bd = Fn6293(m, j)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		p = J
		q = K
		r = L
		s = N
		t = 0
		goto a
	}
	O = bd
	goto m
n:
	if O != 0 {
		d = j + 20
		goto o
	}
	m.StepsLeft = b
	return 2
q:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	as = *(*int32)(unsafe.Add(a, uint32(bh+4)))
	P = base.B2i32(as == 0)
	e = as
	goto r
s:
	if P != 0 {
		goto e
	}
	if e&3 != 0 {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	bj = base.B2i32(at&31 == 11)
	if at&31 == 11 {
		ad = bj
		E = e
		ae = C
		goto D
	}
e:
	bk = *(*int32)(unsafe.Add(a, _consts[66]))
	w = bk
	goto t
u:
	au = bl
	goto v
w:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(h == 1) != 0 {
		goto T
	}
	Q = w
U:
	bp = m.G1
	if bp == 0 {
		goto V
	}
W:
	x = Q
	goto x
T:
	m.StepsLeft = b - 1
	bn = Fn9884(m, 25257542, 7)
	a = m.M
	b = m.StepsLeft
	av = 1
	bo = m.G1
	if bo == av {
		p = w
		q = e
		r = d
		s = C
		t = av
		goto a
	}
	Q = bn
	goto U
V:
	*(*int32)(unsafe.Add(a, _consts[66])) = Q
	goto W
y:
	br = m.G0
	aw = 16
	R = br - aw
	m.G0 = R
	m.StepsLeft = b - 1
	ax = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = ax
	bs = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	m.StepsLeft = b - 1
	bt = Fn10718(m, bs)
	a = m.M
	b = m.StepsLeft
	m.G0 = R + aw
	y = base.B2i32(bt != 0)
	goto z
A:
	k = 0
	bv = m.G1
	if bv == 2 {
		goto X
	}
	S = e
	T = x
	U = k
	V = k
	W = y
	ay = k
	az = k
	aA = k
Y:
	bI = m.G1
	if bI == 2 {
		goto Z
	}
	aB = k
aa:
	bP = m.G1
	if bP == 0 {
		goto ab
	}
	D = W
	Z = ay
	aa = az
	ab = aA
ac:
	bT = m.G1
	aD = 0
	if base.B2i32(bT == aD)|base.B2i32(aB == aD) != 0 {
		goto ad
	}
	aE = D
ae:
	bW = m.G1
	if bW == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b6 = m.G1
	if b6 == 1 {
		p = x
		q = e
		r = d
		s = y
		t = 2
		goto a
	}
	ac = aF
	goto B
X:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 32
	bz = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bH = *(*int32)(unsafe.Add(a, uint32(f)+28))
	S = bA
	T = bB
	U = bC
	V = bD
	W = bE
	ay = bH
	az = bF
	aA = bG
	goto Y
ag:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(g))) = S
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = Z
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 32
	aF = 0
	goto f
Z:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aB = bO
	goto aa
ab:
	bQ = m.G0
	X = bQ - 16
	m.G0 = X
	Y = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = Y
	bR = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR+12)))
	if W != 0 {
		goto ah
	}
	aC = 0
ai:
	D = aC
	Z = bS
	aa = X
	ab = Y
	goto ac
ah:
	aC = 3
	goto ai
ad:
	m.StepsLeft = b - 1
	bU = Fn10959(m, ab, S, T, U, V, D, Z)
	a = m.M
	b = m.StepsLeft
	bV = m.G1
	if bV == 1 {
		goto ag
	}
	aE = bU
	goto ae
af:
	m.G0 = aa + 16
	aF = aE
	goto f
E:
	aG = 0
	b9 = m.G1
	if b9 == 2 {
		goto aj
	}
	c = E
ak:
	cg = m.G1
	if cg == 2 {
		goto al
	}
	i = aG
am:
	cn = m.G1
	if cn != 0 {
		goto an
	}
	af = base.B2i32(c == 0)
ao:
	co = m.G1
	cp = m.G1
	if cp != 0 {
		goto ap
	}
	if af != 0 {
		l = c
		goto c
	}
	if c&3 != 0 {
		l = c
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if aH&2048 != 0 {
		l = c
		goto c
	}
	aI = base.B2i32(aH&16415 != 16389)
aq:
	if aI != 0 {
		goto ar
	}
	aJ = 1
as:
	ag = 0
	cq = m.G1
	if base.B2i32(cq == ag)|base.B2i32(i == ag) != 0 {
		goto at
	}
	aK = ag
au:
	if aK != 0 {
		goto av
	}
aw:
	cs = m.G1
	if cs == 0 {
		goto ax
	}
	F = c
ay:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(i == 1) != 0 {
		goto az
	}
	ah = F
aA:
	cx = m.G1
	if cx == 0 {
		goto aB
	}
	l = ah
c:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(i == 2) != 0 {
		goto aC
	}
aD:
	cA = m.G1
	if cA == 0 {
		goto aE
	}
	aM = l
aF:
	cB = m.G1
	if cB == 0 {
		goto aG
	}
	G = aM
aH:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(i == 3) != 0 {
		goto aI
	}
aJ:
	cF = m.G1
	if cF == 0 {
		goto aK
	}
	ai = G
aL:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(i == 4) != 0 {
		goto aM
	}
aN:
	cI = m.G1
	if cI == 0 {
		goto aO
	}
	aj = ai
aP:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(i == 5) != 0 {
		goto aQ
	}
aR:
	cM = m.G1
	if cM == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cX = m.G1
	if cX == 1 {
		p = ad
		q = E
		r = d
		s = ae
		t = 3
		goto a
	}
	aP = aO
	goto F
aj:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	c = cf
	goto ak
b:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = o
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	aN = 4
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + aN
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = n
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + aN
	aO = 0
	goto g
al:
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj - 4
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	i = cm
	goto am
an:
	af = aG
	goto ao
ap:
	aI = af
	goto aq
ar:
	aJ = co
	goto as
at:
	aK = aJ
	goto au
av:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		n = c
		o = 0
		goto b
	}
	goto aw
ax:
	z = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if z == 0 {
		aM = z
		goto aF
	}
	ct = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if ct < 0 {
		ai = z
		goto aL
	}
	F = z
	goto ay
az:
	m.StepsLeft = b - 1
	cv = Fn6237(m, F)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cw = m.G1
	if cw == aL {
		n = F
		o = aL
		goto b
	}
	ah = cv
	goto aA
aB:
	aO = ah
	goto g
aC:
	m.StepsLeft = b - 1
	Fn5120(m, l)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		n = l
		o = 2
		goto b
	}
	goto aD
aE:
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	cC = *(*int32)(unsafe.Add(a, _consts[22]))
	G = cC
	goto aH
aI:
	m.StepsLeft = b - 1
	Fn4979(m, G, 25238017, 0)
	a = m.M
	b = m.StepsLeft
	cE = m.G1
	if cE == 1 {
		n = G
		o = 3
		goto b
	}
	goto aJ
aK:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	m.StepsLeft = b - 1
	Fn10084(m)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		n = ai
		o = 4
		goto b
	}
	goto aN
aO:
	cJ = *(*int32)(unsafe.Add(a, _consts[22]))
	aj = cJ
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn4979(m, aj, 27749648, 0)
	a = m.M
	b = m.StepsLeft
	cL = m.G1
	if cL == 1 {
		n = aj
		o = 5
		goto b
	}
	goto aR
aS:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ak = aQ
	goto H
I:
	if ak != 0 {
		ao = H
		goto d
	}
	aR = 2
	c0 = *(*int32)(unsafe.Add(a, uint32(d)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c0+41))))
	c1 = base.B2i32(aS == 255)
	if aS == 255 {
		ao = aR
		goto d
	}
	al = c1
	A = aR
	goto J
K:
	m.StepsLeft = b - 1
	Fn6296(m, j)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		p = al
		q = A
		r = d
		s = I
		t = 4
		goto a
	}
	goto L
M:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	aT = c5 + 41
	c6 = 1
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(c6)
	am = aT
	goto N
O:
	m.StepsLeft = b - 1
	c8 = Fn6293(m, j)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		p = am
		q = A
		r = d
		s = I
		t = 5
		goto a
	}
	an = c8
	goto P
Q:
	aU = da
	goto R
S:
	m.StepsLeft = b
	return ao
}
func Fn6463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, aH, aI, aJ, aK, aL, g, aM, aN, aO, aP, aQ, aR, aS, i, j int32
	var k, Y, Z, aa, ab, aT, aU, aV, aW, aX, aY, aZ, p, a0, a1, K int32
	var ac, L, a2, a3, N, c, q, u, O, a4, a5, l, a6, ad, ae, a7 int32
	var a8, a9, ba, bb, r, bc, bd, be, bf, bg, P, Q, v, s, af, bh int32
	var bi, bj, bk, bl, bm, bn, R, bo, bp, ag, d, bq, ah, br, bs, w int32
	var bt, bu, bv, ai, bw, aj, bx, ak, al, by, bz, bA, bB, bC, bD, t int32
	var bE, bF, bG, am, bH, e, bI, an, ao, S, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, x, bR, bS, bT, bU, bV, bW, bX, bY, ap, aq, bZ, b0, ar int32
	var b1, b2, b3, b4, b5, b6, as, b7, b8, b9, ca, cb, at, au, cc, T int32
	var cd, f, y, z, ce, av, aw, cf, cg, ax, A, B, ch, ay, ci, az int32
	var cj, ck, cl, cm, cn, U, co, cp, cq, C, V, aA, cr, cs, ct, cu int32
	var cv, cw, cx, aB, cy, cz, aC, n, cA, aD, aE, cB, cC, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, W, cL, cM, cN, cO, cP, cQ, X, cR, cS, cT int32
	var aF, D, cU, E, F, G, H, I, J, cV, cW, cX, cY, cZ, c0, h int32
	var c1, c2, c3 int32
	var aG, c4 int64
	o = 0
	aH = m.G1
	if aH == 2 {
		goto h
	}
	i = l0
	j = l1
	k = l2
	Y = o
	Z = o
	aa = o
	ab = o
i:
	aT = m.G1
	if aT == 2 {
		goto j
	}
	p = o
k:
	a0 = m.G1
	if a0 == 0 {
		goto l
	}
	c = Y
	q = Z
	u = aa
	O = ab
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	l = u
o:
	a6 = m.G1
	ad = 0
	if base.B2i32(a6 == ad)|base.B2i32(p == ad) != 0 {
		goto p
	}
	e = q
q:
	bI = m.G1
	if bI == 0 {
		goto r
	}
	S = i
s:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(p == 1) != 0 {
		goto t
	}
	T = S
u:
	cd = m.G1
	if cd == 0 {
		D = T
		goto b
	}
	f = T
	y = e
	z = l
c:
	ce = m.G1
	if ce == 0 {
		goto v
	}
	A = j
	B = k
w:
	ch = m.G1
	if A != 0 {
		goto x
	}
	ay = 1
y:
	if ay != 0 {
		goto z
	}
A:
	cQ = m.G1
	if cQ != 0 {
		goto B
	}
	X = c + 20
C:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(p == 3) != 0 {
		goto D
	}
	aF = f
E:
	D = aF
b:
	cU = m.G1
	if cU == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aI = m.G2
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aK - 28
	aL = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	aN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	i = aM
	j = aS
	k = aN
	Y = aO
	Z = aP
	aa = aQ
	ab = aR
	goto i
a:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = J
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = O
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 28
	m.StepsLeft = b
	return 0
j:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	p = aZ
	goto k
l:
	a1 = m.G0
	K = a1 - 48
	m.G0 = K
	ac = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = ac
	L = *(*int32)(unsafe.Add(a, uint32(ac+28)))
	a2 = *(*int32)(unsafe.Add(a, uint32(L+248)))
	if a2 == 0 {
		goto G
	}
	N = 2
H:
	c = K
	q = N
	u = base.B2i32(N == 2)
	O = L
	goto m
G:
	a3 = *(*int32)(unsafe.Add(a, uint32(L+244)))
	N = a3
	goto H
n:
	if u != 0 {
		f = i
		y = q
		z = u
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	l = a5
	goto o
p:
	ae = 0
	a7 = m.G1
	if a7 == 2 {
		goto I
	}
	P = q
	Q = l
	v = j
	s = k
	af = ae
J:
	bh = m.G1
	if bh == 2 {
		goto K
	}
	R = ae
L:
	bo = m.G1
	if bo == 0 {
		goto M
	}
	d = af
N:
	bq = m.G1
	ah = 0
	if base.B2i32(bq == ah)|base.B2i32(R == ah) != 0 {
		goto O
	}
	w = v
P:
	bt = m.G1
	if bt == 0 {
		goto Q
	}
R:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(R == 1) != 0 {
		goto S
	}
	aj = s
T:
	bx = m.G1
	if bx == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bH = m.G1
	if bH == 1 {
		E = i
		F = j
		G = k
		H = q
		I = l
		J = 0
		goto a
	}
	e = am
	goto q
I:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 20
	bb = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bb)))
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	bd = *(*int32)(unsafe.Add(a, uint32(r)+8))
	be = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bg = *(*int32)(unsafe.Add(a, uint32(r)+4))
	P = bc
	Q = bg
	v = bd
	s = be
	af = bf
	goto J
e:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = al
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(t))) = P
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = d
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 20
	am = 0
	goto d
K:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	R = bn
	goto L
M:
	bp = m.G0
	ag = bp - 32
	m.G0 = ag
	d = ag
	goto N
O:
	m.StepsLeft = b - 1
	br = Fn6531(m, v, s, 128)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		ak = v
		al = 0
		goto e
	}
	w = br
	goto P
Q:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = aG
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	goto R
S:
	m.StepsLeft = b - 1
	bv = Fn5194(m, 4272, d, 4271, w)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bw = m.G1
	if bw == ai {
		ak = w
		al = ai
		goto e
	}
	aj = bv
	goto T
U:
	m.G0 = d + 32
	am = aj
	goto d
r:
	if e == 10 {
		f = i
		y = e
		z = l
		goto c
	}
	an = 0
	ao = base.B2i32(e&1 == an)
	if ao != an {
		S = ao
		goto s
	}
	if !(e < 0) {
		D = int32(uint32(e) >> 1)
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = 0 - e>>1
	D = -1
	goto b
t:
	bK = m.G1
	if bK == 2 {
		goto V
	}
	x = e
W:
	bR = m.G1
	bS = m.G1
	if bS == 2 {
		goto X
	}
	ap = 0
Y:
	if base.B2i32(bR == 0)|base.B2i32(ap == 0) != 0 {
		goto Z
	}
	ar = x
aa:
	b1 = m.G1
	if b1 == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	au = 1
	cc = m.G1
	if cc == au {
		E = S
		F = j
		G = k
		H = e
		I = l
		J = au
		goto a
	}
	T = at
	goto u
V:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	x = bQ
	goto W
ac:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aq
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	as = 4
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + as
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = x
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + as
	at = 0
	goto f
X:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 4
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	ap = bY
	goto Y
Z:
	aq = 0
	m.StepsLeft = b - 1
	bZ = Fn7372(m, x, aq)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		goto ac
	}
	ar = bZ
	goto aa
ab:
	at = ar
	goto f
v:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = av
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	aw = 8
	cf = *(*int32)(unsafe.Add(a, uint32(O+aw)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cf
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f
	cg = *(*int32)(unsafe.Add(a, uint32(f+aw)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cg
	ax = *(*int32)(unsafe.Add(a, uint32(f+128)))
	A = base.B2i32(ax == 2)
	B = ax
	goto w
x:
	ay = ch
	goto y
z:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(p == 2) != 0 {
		goto ad
	}
ae:
	cP = m.G1
	if cP == 0 {
		goto af
	}
ag:
	goto A
ad:
	az = 0
	cj = m.G1
	if cj == 2 {
		goto ah
	}
	C = c
	V = B
	aA = az
ai:
	cr = m.G1
	if cr == 2 {
		goto aj
	}
	aB = az
ak:
	cy = m.G1
	if cy == 0 {
		goto al
	}
	n = aA
am:
	cA = m.G1
	aD = 0
	if base.B2i32(cA == aD)|base.B2i32(aB == aD) != 0 {
		goto an
	}
ao:
	cC = m.G1
	if cC == 0 {
		goto ap
	}
g:
	cO = m.G1
	if cO == 1 {
		E = f
		F = A
		G = B
		H = y
		I = z
		J = 2
		goto a
	}
	goto ae
ah:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 12
	cn = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	cp = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cq = *(*int32)(unsafe.Add(a, uint32(U)+8))
	C = co
	V = cp
	aA = cq
	goto ai
aq:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(W))) = C
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = n
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 12
	goto g
aj:
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu - 4
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	aB = cx
	goto ak
al:
	cz = m.G0
	aC = cz - 16
	m.G0 = aC
	n = aC
	goto am
an:
	aE = 1
	m.StepsLeft = b - 1
	Fn10273(m, n, V, aE)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == aE {
		goto aq
	}
	goto ao
ap:
	cD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c4 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(C))) = c4
	cE = base.I32_div_s(cD, int32(1000))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_s(cE)
	m.G0 = n + 16
	goto g
af:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c
	goto ag
B:
	X = A
	goto C
D:
	m.StepsLeft = b - 1
	cS = Fn10099(m, f, 3242, X, 2)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		E = f
		F = X
		G = B
		H = y
		I = z
		J = 3
		goto a
	}
	aF = cS
	goto E
F:
	m.G0 = c + 48
	m.StepsLeft = b
	return D
}
func Fn6710(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ac, ad, ae, af, ag, ah, ai, j, aj, ak, al, am, an, ao, ap int32
	var k, aq, l, w, ar, f, x, y, as, at, n, z, d, o, p, c int32
	var g, A, B, C, D, E, F, G, q, r, h, au, av, H, aw, ax int32
	var I, J, K, s, L, N, ay, O, P, Q, R, t, S, T, U, V int32
	var az, aA, i, aB, W, X, aC, aD, u, aE, aF, v, aG, Y, aH, aI int32
	var Z, aa, aJ, aK, aL, aM, aN, ab, aO, aP, aQ, aR, aS int32
	e = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	j = l0
d:
	aj = m.G1
	if aj == 2 {
		goto e
	}
	k = e
f:
	aq = m.G1
	if aq == 0 {
		goto g
	}
	f = j
	x = e
	y = e
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	i = f
j:
	aB = m.G1
	W = 0
	if base.B2i32(aB == W)|base.B2i32(k == W) != 0 {
		goto k
	}
l:
	aD = m.G1
	if aD == 0 {
		goto m
	}
	u = i
a:
	aE = m.G1
	if aE == 0 {
		goto n
	}
	v = u
o:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
q:
	aI = m.G1
	if aI == 0 {
		goto r
	}
	m.StepsLeft = b
	return
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	j = ai
	goto d
b:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aa
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	ab = 4
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + ab
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = Z
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + ab
	m.StepsLeft = b
	return
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	k = ap
	goto f
g:
	l = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	*(*int32)(unsafe.Add(a, uint32(l+20))) = l1
	w = l + 12
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	f = l
	x = base.B2i32(ar == 0)
	y = w
	goto h
i:
	if x == 0 {
		goto s
	}
t:
	m.StepsLeft = b
	return
u:
	aA = *(*int32)(unsafe.Add(a, _consts[67]))
	i = aA
	goto j
s:
	at = *(*int32)(unsafe.Add(a, uint32(f+16)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	z = f + 4
	d = at
	o = e
	p = e
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(d+n))))
	if c&1 == 0 {
		goto w
	}
	C = d + 1
	D = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(D) < uint32(C) {
		u = c
		goto a
	}
	t = int32(uint32(c) >> 1)
	S = C
	T = D
x:
	if uint32(T-o) <= uint32(t) {
		goto u
	}
	U = t + o
	*(*int32)(unsafe.Add(a, uint32(l1+p<<2))) = U
	V = p + 1
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(V) < uint32(az) {
		d = S
		o = U
		p = V
		goto v
	}
	goto t
y:
	E = g - 1
	F = 3
	G = E & F
	if uint32(g-2) < uint32(F) {
		goto z
	}
	q = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = q + 4
	if E&-4 != r {
		q = r
		goto A
	}
	h = d + (n - 3) + r
	au = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	H = 8
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	I = (au<<16|av<<(uint(H)%32)|aw)<<(uint(H)%32) | ax
	if G == 0 {
		R = I
		goto B
	}
	J = I
	K = q + 5
C:
	s = n + (K + d)
	L = J
	N = G
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	O = ay | L<<8
	P = 1
	Q = N - P
	if Q != 0 {
		s = s + P
		L = O
		N = Q
		goto D
	}
	R = O
B:
	t = R
	S = A
	T = B
	goto x
w:
	if c != 0 {
		goto E
	}
	g = 9
F:
	A = d + g
	B = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(A) <= uint32(B) {
		goto y
	}
	u = c
	goto a
E:
	g = base.I32_ctz(c) + 1
	goto F
z:
	J = int32(uint32(c) >> (uint(g) % 32))
	K = 1
	goto C
k:
	X = 0
	m.StepsLeft = b - 1
	Fn4979(m, i, 25273728, X)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		Z = i
		aa = X
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aF = *(*int32)(unsafe.Add(a, _consts[68]))
	v = aF
	goto o
p:
	m.StepsLeft = b - 1
	Fn4979(m, v, 25278933, 0)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aH = m.G1
	if aH == Y {
		Z = v
		aa = Y
		goto b
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7015(m *base.Module, l0 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var I, ap, aq, ar, as, at, z, au, av, g, J, aw, ax, ay, az, aA int32
	var aB, aC, A, aD, B, aE, p, aF, K, aG, L, aH, aI, b, aJ, i int32
	var N, O, P, v, h, c, Q, q, R, aK, aL, aM, r, s, w, x int32
	var C, S, T, U, V, W, aN, j, k, l, n, D, aO, aP, X, aQ int32
	var d, aR, o, Y, Z, aa, E, aS, aT, ab, ac, aU, aV, aW, aX, aY int32
	var aZ, F, a0, a1, a2 int32
	var a3, ad, ae, y, af, G, t, a4, a5, ag, a6, ah, ai, e, u, a7 int64
	var a8, aj, a9, ak, al, H, am, an, ao int64
	I = 0
	ap = m.G1
	if ap == 2 {
		goto f
	}
	g = l0
	J = I
	ad = 0
g:
	aw = m.G1
	if aw == 2 {
		goto h
	}
	A = I
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	B = J
	y = ad
k:
	aE = m.G1
	if aE == 0 {
		goto l
	}
	p = B
	G = y
m:
	aF = m.G1
	if p != 0 {
		goto n
	}
	K = 1
o:
	if K != 0 {
		goto p
	}
	D = p
q:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(A == 1) != 0 {
		goto r
	}
	d = D
s:
	aR = m.G1
	if aR == 0 {
		goto t
	}
	al = G
u:
	E = d
	H = al
b:
	aS = m.G1
	if aS == 0 {
		goto v
	}
	an = H
w:
	ao = an
x:
	aT = m.G1
	if aT == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 16
	at = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(z)))
	a3 = *(*int64)(unsafe.Add(a, uint32(z)+8))
	av = *(*int32)(unsafe.Add(a, uint32(z)+4))
	g = au
	J = av
	ad = a3
	goto g
c:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = ac
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = g
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = ab
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = G
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 16
	m.StepsLeft = f
	return 0
h:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	A = aC
	goto i
j:
	ae = *(*int64)(unsafe.Add(a, uint32(g+16)))
	B = base.B2i32(ae&1 == 0)
	y = ae
	goto k
l:
	if B != 0 {
		ao = y
		goto x
	}
	af = y & 12288
	p = base.B2i32(af == 0)
	G = af
	goto m
n:
	K = aF
	goto o
p:
	aG = m.G1
	L = 0
	if base.B2i32(aG == L)|base.B2i32(A == L) != 0 {
		goto z
	}
	b = p
A:
	aJ = m.G1
	if aJ == 0 {
		goto B
	}
	D = b
	goto q
z:
	m.StepsLeft = f - 1
	aH = Fn5715(m, 40)
	a = m.M
	f = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		ab = p
		ac = 0
		goto c
	}
	b = aH
	goto A
B:
	t = *(*int64)(unsafe.Add(a, uint32(g+16)))
	i = base.I32_wrap_i64(t)
	if i&1 == 0 {
		goto C
	}
	a6 = int64(uint64(t) >> 56)
	*(*uint32)(unsafe.Add(a, uint32(b)+12)) = uint32(a6)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(uint32(i) >> 24)
	N = 255
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.I32_wrap_i64(int64(uint64(t)>>32)) & N
	O = base.I32_wrap_i64(int64(uint64(t)>>40)) & N
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32(i)>>8) & 65535
	ah = t & 16384
	if ah == 0 {
		goto D
	}
	P = O - 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	ai = ah
F:
	v = b + 24
	h = 0
	e = *(*int64)(unsafe.Add(a, uint32(g+16)))
	c = base.I32_wrap_i64(e)
	if e&1 == 0 {
		goto G
	}
	Q = g + 17
H:
	q = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if c&1 == 0 {
		goto I
	}
	w = base.I32_wrap_i64(int64(uint64(e)>>48)) & 255
	if q&16 != 0 {
		goto J
	}
	x = h
K:
	C = int32(uint32(c)>>1) & 127
	if q&32 == 0 {
		j = h
		k = C
		l = x
		n = w
		goto a
	}
	S = base.I32_wrap_i64(int64(uint64(e) >> 8))
	T = base.I32_wrap_i64(int64(uint64(e)>>56)) + int32(uint32(c)>>24) + base.I32_wrap_i64(int64(uint64(e)>>32))&255 + int32(uint32(S)>>2)&1
	if S&16 == 0 {
		j = T
		k = C
		l = x
		n = w
		goto a
	}
	j = base.I32_wrap_i64(int64(uint64(e)>>48))&255 + T + 1
	k = C
	l = x
	n = w
a:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	E = b
	H = ai
	goto b
C:
	a4 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a5
	ag = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ai = ag
	goto F
D:
	P = 0
	goto E
G:
	Q = c
	goto H
d:
	aN = *(*int32)(unsafe.Add(a, uint32(c+36)))
	j = aN
	k = s
	l = W
	n = r
	goto a
L:
	U = 32
	V = *(*int32)(unsafe.Add(a, uint32(c+U)))
	if q&U == 0 {
		j = h
		k = s
		l = V
		n = r
		goto a
	}
	W = V
	goto d
I:
	if c == -24 {
		r = h
		s = 0
		goto e
	}
	R = 0
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if aK&48 == R {
		r = h
		s = R
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aM = *(*int32)(unsafe.Add(a, uint32(c+28)))
	r = aL
	s = aM
e:
	if q&16 != 0 {
		goto L
	}
	if q&32 != 0 {
		W = h
		goto d
	}
	j = h
	k = s
	l = h
	n = r
	goto a
J:
	x = base.I32_wrap_i64(int64(uint64(e)>>56)) + int32(uint32(c)>>24) + base.I32_wrap_i64(int64(uint64(e)>>32))&255 + int32(uint32(c)>>10)&1 + w
	goto K
r:
	m.StepsLeft = f - 1
	aP = Fn5715(m, 24)
	a = m.M
	f = m.StepsLeft
	X = 1
	aQ = m.G1
	if aQ == X {
		ab = D
		ac = X
		goto c
	}
	d = aP
	goto s
t:
	u = *(*int64)(unsafe.Add(a, uint32(g+16)))
	o = base.I32_wrap_i64(u)
	if o&1 == 0 {
		goto M
	}
	a9 = int64(uint64(u) >> 56)
	*(*uint32)(unsafe.Add(a, uint32(d)+12)) = uint32(a9)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = int32(uint32(o) >> 24)
	Y = 255
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = base.I32_wrap_i64(int64(uint64(u)>>32)) & Y
	Z = base.I32_wrap_i64(int64(uint64(u)>>40)) & Y
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(uint32(o)>>8) & 65535
	ak = u & 16384
	if ak == 0 {
		goto N
	}
	aa = Z - 1
O:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aa
	al = ak
	goto u
M:
	a7 = *(*int64)(unsafe.Add(a, uint32(o)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = a8
	aj = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aj
	E = d
	H = aj
	goto b
N:
	aa = 0
	goto O
v:
	am = base.I64_extend_i32_u(E)
	*(*int64)(unsafe.Add(a, uint32(g+16))) = am
	an = am
	goto w
y:
	m.StepsLeft = f
	return base.I32_wrap_i64(ao)
}
func Fn7044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aa, ab, ac, ad, ae, c, af, ag, ah, ai, aj, ak, al, am, an int32
	var ao, ap, u, v, w, x, y, g, z, i, A, B, C, aq, ar, as int32
	var at, au, av, aw, j, ax, K, L, ay, az, aA, aB, aC, D, aD, aE int32
	var aF, E, F, G, aG, aH, aI, aJ, aK, aL, aM, N, aN, s, aO, O int32
	var aP, aQ, P, aR, aS, aT, aU, aV, aW, aX, H, aY, aZ, a0, Q, a1 int32
	var d, a2, R, S, t, h, a3, I, a4, a5, f, a6, J, a7, T, a8 int32
	var U, a9, V, k, ba, W, X, bb, bc, Y, bd, Z, be, bf, bg, bh int32
	var bi, bj, bk, l, n, o, p, q, bl, bm, bn, bo, bp, bq, e, br int32
	var bs, bt int32
	var bu int64
	_ = bg
	r = 0
	aa = m.G1
	if aa == 2 {
		goto c
	}
	u = l0
	v = l1
	w = l2
	x = l3
	y = l4
	g = l5
	z = l6
	i = l7
	A = r
	B = r
	C = r
d:
	aq = m.G1
	if aq == 2 {
		goto e
	}
	j = r
f:
	ax = m.G1
	K = 0
	if base.B2i32(ax == K)|base.B2i32(j == K) != 0 {
		goto g
	}
	d = B
h:
	a2 = m.G1
	if a2 == 0 {
		goto i
	}
	t = A
	h = C
j:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(j == 1) != 0 {
		goto k
	}
	f = t
l:
	a6 = m.G1
	if a6 == 0 {
		goto m
	}
	k = i
n:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 2) != 0 {
		goto o
	}
p:
	bc = m.G1
	if g != 0 {
		goto q
	}
	Y = 1
r:
	if Y == 0 {
		goto s
	}
t:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(j == 3) != 0 {
		goto u
	}
v:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(j == 4) != 0 {
		goto w
	}
x:
	bk = m.G1
	if bk == 0 {
		goto y
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 44
	ae = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+24))
	al = *(*int32)(unsafe.Add(a, uint32(c)+28))
	am = *(*int32)(unsafe.Add(a, uint32(c)+32))
	an = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u = af
	v = ap
	w = ag
	x = ah
	y = ai
	g = aj
	z = ak
	i = al
	A = am
	B = an
	C = ao
	goto d
a:
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = q
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 4
	bq = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = p
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 44
	m.StepsLeft = b
	return 0
e:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 4
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	j = aw
	goto f
g:
	L = 0
	ay = m.G1
	if ay == 2 {
		goto z
	}
	E = 7
	F = L
	G = 16
A:
	aG = m.G1
	if aG == 2 {
		goto B
	}
	N = L
C:
	aN = m.G1
	if aN == 0 {
		goto D
	}
	s = E
E:
	aO = m.G1
	O = 0
	if base.B2i32(aO == O)|base.B2i32(N == O) != 0 {
		goto F
	}
	P = s
G:
	aR = m.G1
	if aR == 0 {
		goto H
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	a1 = m.G1
	if a1 == 1 {
		l = i
		n = A
		o = B
		p = C
		q = 0
		goto a
	}
	d = Q
	goto h
z:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 12
	aC = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	aE = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(D)+8))
	E = aD
	F = aE
	G = aF
	goto A
I:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(H))) = s
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = G
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 12
	Q = 0
	goto b
B:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 4
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	N = aM
	goto C
D:
	s = E<<12 | 256 | 26
	goto E
F:
	m.StepsLeft = b - 1
	aP = Fn5542(m, F, s, G)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		goto I
	}
	P = aP
	goto G
H:
	Q = P
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	R = d + 4
	*(*int64)(unsafe.Add(a, uint32(R))) = 0
	if g != 0 {
		goto J
	}
	S = 104
K:
	t = S
	h = R
	goto j
J:
	S = 112
	goto K
k:
	I = 1
	m.StepsLeft = b - 1
	a4 = Fn5554(m, I, t)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == I {
		l = i
		n = t
		o = d
		p = h
		q = I
		goto a
	}
	f = a4
	goto l
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(f+17))) = J
	a7 = 1
	*(*uint8)(unsafe.Add(a, uint32(f+16))) = uint8(a7)
	*(*int32)(unsafe.Add(a, uint32(f+20))) = J
	T = f + 86
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	if g != 0 {
		goto L
	}
	U = J
M:
	a9 = a8&65503 | U
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(a9)
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	if i != 0 {
		goto N
	}
	V = 28471632
O:
	k = V
	goto n
L:
	U = 32
	goto M
N:
	V = i
	goto O
o:
	W = 0
	X = 2
	m.StepsLeft = b - 1
	Fn7029(m, d, v, w, x, y, W, -1, g, W, z, X, k)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		l = k
		n = f
		o = d
		p = h
		q = X
		goto a
	}
	goto p
q:
	Y = bc
	goto r
s:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = 96
	be = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bu = *(*int64)(unsafe.Add(a, uint32(be+Z)))
	*(*int64)(unsafe.Add(a, uint32(bd+Z))) = bu
	goto t
u:
	m.StepsLeft = b - 1
	bg = Fn6671(m, d, u)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		l = k
		n = f
		o = d
		p = h
		q = 3
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn7030(m, d)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == 1 {
		l = k
		n = f
		o = d
		p = h
		q = 4
		goto a
	}
	goto x
y:
	m.StepsLeft = b
	return d
}
func Fn7216(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aJ, aK, aL, aM, aN, f, aO, aP, aQ, aR, aS, aT, c, d, af int32
	var ag, O, P, aU, aV, aW, aX, aY, aZ, a0, g, a1, a2, ah, ai, a3 int32
	var Q, a4, z, R, h, a5, o, a6, aj, a7, a8, i, a9, ak, al, ba int32
	var bb, A, am, bc, p, S, B, e, bd, be, j, q, bf, bg, an, bh int32
	var C, bi, bj, D, E, T, bk, bl, bm, bn, bo, bp, ao, bq, br, F int32
	var U, bs, bt, bu, bv, bw, bx, by, bz, ap, bA, bB, aq, bC, bD, bE int32
	var bF, bG, bH, bI, ar, bJ, bK, bL, as, bM, at, bN, bO, au, av, V int32
	var bP, aw, bQ, G, H, bR, I, bS, bT, bU, bV, bW, J, bX, bY, bZ int32
	var b0, K, W, X, Y, b1, b2, b3, b4, b5, b6, b7, Z, b8, b9, L int32
	var ca, ax, ay, cb, cc, r, cd, ce, cf, cg, aa, ab, ac, ch, ci, az int32
	var cj, aA, ck, aB, aC, aD, aE, aF, cl, cm, cn, co, cp, cq, N, cr int32
	var cs, ct, aG, cu, s, cv, cw, ad, ae, cx, cy, cz, aH, cA, cB, aI int32
	var k, cC, t, u, v, w, x, y, cD, cE, cF, cG, cH, cI, l, cJ int32
	var cK, cL int32
	_ = cy
	n = 0
	aJ = m.G1
	if aJ == 2 {
		goto i
	}
	c = l0
	d = l1
	af = n
	ag = n
	O = n
	P = n
j:
	aU = m.G1
	if aU == 2 {
		goto k
	}
	g = n
l:
	a1 = m.G1
	if a1 == 0 {
		goto m
	}
	R = af
	h = ag
n:
	a5 = m.G1
	if a5 == 0 {
		goto o
	}
	o = R
p:
	a6 = m.G1
	aj = 0
	if base.B2i32(a6 == aj)|base.B2i32(g == aj) != 0 {
		goto q
	}
	i = c
r:
	a9 = m.G1
	if a9 == 0 {
		goto s
	}
	p = i
	S = o
	B = O
	e = P
t:
	bd = m.G1
	if bd == 0 {
		goto u
	}
	j = S
	q = B
v:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(g == 1) != 0 {
		goto w
	}
	C = p
x:
	bi = m.G1
	if bi == 0 {
		goto y
	}
	D = C
	E = j
	T = q
z:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	at = D
B:
	bN = m.G1
	if bN == 0 {
		goto C
	}
D:
	au = at
	av = E
	V = T
E:
	bP = m.G1
	if bP == 0 {
		goto F
	}
	G = au
	H = av
G:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(g == 3) != 0 {
		goto H
	}
	s = H
I:
	cv = m.G1
	if cv == 0 {
		goto J
	}
	ad = G
	ae = d
K:
	cx = m.G1
	if base.B2i32(cx == 0)|base.B2i32(g == 4) != 0 {
		goto L
	}
M:
	aH = s
N:
	cA = m.G1
	if cA == 0 {
		goto O
	}
	aI = aH
P:
	k = aI
a:
	cC = m.G1
	if cC == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 24
	aN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aO
	d = aT
	af = aP
	ag = aQ
	O = aR
	P = aS
	goto j
b:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = y
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 24
	m.StepsLeft = b
	return 0
k:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	g = a0
	goto l
m:
	a2 = m.G0
	ah = a2 - 16
	m.G0 = ah
	if c&3 != 0 {
		goto R
	}
	ai = c
S:
	if ai == 0 {
		goto T
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = a3 & 31
	if 20 < uint32(Q) {
		goto c
	}
	if int32(1)<<(uint(Q)%32)&1050720 != 0 {
		goto U
	}
	if Q != 12 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if a4&-2 != 27746192 {
		goto c
	}
	z = 1
d:
	R = z
	h = ah
	goto n
R:
	ai = 0
	goto S
T:
	z = base.B2i32(c&255 == 14)
	goto d
c:
	z = 0
	goto d
U:
	z = 1
	goto d
o:
	if R != 0 {
		o = 2
		goto p
	}
	k = 2
	goto a
q:
	m.StepsLeft = b - 1
	a7 = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		t = c
		u = d
		v = o
		w = O
		x = P
		y = 0
		goto b
	}
	i = a7
	goto r
s:
	if i <= 0 {
		k = o
		goto a
	}
	ak = 0
	if i < ak {
		A = ak
		goto e
	}
	al = i & 16777215
	ba = *(*int32)(unsafe.Add(a, _consts[18]))
	if ba <= al {
		A = 0
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(al<<4)+uint32(_consts[19])))
	A = bb
e:
	if A == 0 {
		k = o
		goto a
	}
	switch i - 1 {
	case 0:
		goto V
	case 1:
		k = 0
		goto a
	default:
	}
	am = d + 131
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	p = d + 80
	S = am
	B = base.B2i32(bc != 1)
	e = A
	goto t
V:
	k = 6
	goto a
u:
	if B != 0 {
		D = p
		E = S
		T = B
		goto z
	}
	be = *(*int32)(unsafe.Add(a, uint32(e+4)))
	j = be
	q = h + 12
	goto v
w:
	m.StepsLeft = b - 1
	bg = Fn9322(m, p, j, q)
	a = m.M
	b = m.StepsLeft
	an = 1
	bh = m.G1
	if bh == an {
		t = p
		u = d
		v = j
		w = q
		x = e
		y = an
		goto b
	}
	C = bg
	goto x
y:
	bj = base.B2i32(C == 0)
	if C == 0 {
		au = bj
		av = j
		V = q
		goto E
	}
	aH = j
	goto N
A:
	bl = m.G1
	if bl == 2 {
		goto W
	}
	F = D
	U = 1
X:
	bs = m.G1
	bt = m.G1
	if bt == 2 {
		goto Y
	}
	ap = 0
Z:
	if base.B2i32(bs == 0)|base.B2i32(ap == 0) != 0 {
		goto aa
	}
	aq = F
ab:
	bC = m.G1
	if bC == 0 {
		goto ac
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bM = m.G1
	if bM == 1 {
		t = D
		u = d
		v = E
		w = T
		x = e
		y = 2
		goto b
	}
	at = as
	goto B
W:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 8
	bp = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(ao)))
	br = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	F = bq
	U = br
	goto X
ad:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = F
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = U
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 8
	as = 0
	goto f
Y:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ap = bz
	goto Z
aa:
	m.StepsLeft = b - 1
	bA = Fn9306(m, F, 27863064, U)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		goto ad
	}
	aq = bA
	goto ab
ac:
	as = aq
	goto f
C:
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(bO)
	goto D
F:
	aw = e + 4
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)))
	G = aw
	H = bQ
	goto G
H:
	I = 0
	bS = m.G1
	if bS == 2 {
		goto ae
	}
	K = H
	W = I
	X = I
	Y = I
af:
	b1 = m.G1
	if b1 == 2 {
		goto ag
	}
	Z = I
ah:
	b8 = m.G1
	if b8 == 0 {
		goto ai
	}
	L = K
aj:
	ca = m.G1
	ax = 0
	if base.B2i32(ca == ax)|base.B2i32(Z == ax) != 0 {
		goto ak
	}
al:
	cc = m.G1
	if cc == 0 {
		goto am
	}
	r = L
an:
	cd = m.G1
	if cd == 0 {
		goto ao
	}
	aa = W
	ab = X
	ac = Y
ap:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(Z == 1) != 0 {
		goto aq
	}
	aA = r
ar:
	ck = m.G1
	if ck == 0 {
		goto as
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cu = m.G1
	if cu == 1 {
		t = G
		u = d
		v = H
		w = V
		x = e
		y = 3
		goto b
	}
	s = aG
	goto I
ae:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 16
	bW = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(J)))
	bY = *(*int32)(unsafe.Add(a, uint32(J)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(J)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = bX
	W = b0
	X = bY
	Y = bZ
	goto af
h:
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = aF
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 4
	cq = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aB
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aC
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct + 16
	aG = 0
	goto g
ag:
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 - 4
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	Z = b7
	goto ah
ai:
	if K != 0 {
		r = K
		goto an
	}
	b9 = *(*int32)(unsafe.Add(a, _consts[7]))
	L = b9
	goto aj
ak:
	ay = 0
	m.StepsLeft = b - 1
	Fn4979(m, L, 25234939, ay)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aB = L
		aC = W
		aD = X
		aE = Y
		aF = ay
		goto h
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	ce = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	cf = Fn12614(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cg = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	aa = cf
	ab = cg
	ac = ce
	goto ap
aq:
	m.StepsLeft = b - 1
	ci = Fn9412(m, ac, r, aa, ab)
	a = m.M
	b = m.StepsLeft
	az = 1
	cj = m.G1
	if cj == az {
		aB = r
		aC = aa
		aD = ab
		aE = ac
		aF = az
		goto h
	}
	aA = ci
	goto ar
as:
	aG = aA
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = s
	cw = *(*int32)(unsafe.Add(a, uint32(G)))
	ad = cw
	ae = d + 80
	goto K
L:
	m.StepsLeft = b - 1
	cy = Fn9325(m, ae, ad, s)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		t = ad
		u = ae
		v = s
		w = V
		x = e
		y = 4
		goto b
	}
	goto M
O:
	cB = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aI = cB
	goto P
Q:
	m.G0 = h + 16
	m.StepsLeft = b
	return k
}
func Fn7687(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aX, aY, aZ, a0, a1, d, a2, a3, a4, a5, a6, a7, a8, a9, am int32
	var c, an, o, e, f, g, h, ba, bb, bc, bd, be, bf, bg, s, bh int32
	var bi, ao, t, i, bj, ap, aq, Z, bk, ar, bl, bm, as, bn, at, au int32
	var u, l, bo, av, bp, aw, bq, br, bs, bt, bu, ax, bv, bw, A, ay int32
	var bx, aa, by, bz, bA, bB, bC, bD, bE, bF, az, bG, bH, ab, bI, aA int32
	var bJ, bK, ac, bL, bM, bN, bO, bP, bQ, aB, bR, bS, bT, aC, aD, bU int32
	var B, bV, ad, bW, bX, aE, C, n, p, q, bY, aF, bZ, b0, b1, b2 int32
	var b3, v, b4, b5, b6, b7, b8, D, ae, af, E, aG, b9, ca, cb, cc int32
	var cd, ce, cf, aH, cg, ch, ag, ci, aI, cj, ck, aJ, cl, cm, cn, co int32
	var cp, cq, cr, w, cs, ct, cu, aK, cv, r, cw, x, cx, cy, cz, cA int32
	var aL, cB, aM, aN, aO, F, y, G, H, I, J, cC, K, L, N, O int32
	var P, Q, cD, aP, cE, cF, cG, cH, cI, ah, cJ, cK, cL, z, ai, aQ int32
	var cM, cN, cO, cP, cQ, cR, cS, aj, cT, cU, R, aR, cV, aS, aT, cW int32
	var cX, cY, cZ, ak, c0, aU, c1, c2, aV, aW, c3, c4, c5, c6, c7, c8 int32
	var al, c9, da, db, dc, dd, S, T, U, V, W, X, Y, de, df, dg int32
	var dh, di, dj, j, dk, dl, dm int32
	k = 0
	aX = m.G1
	if aX == 2 {
		goto h
	}
	am = l0
	c = l1
	an = k
	o = k
	e = k
	f = k
	g = k
	h = k
i:
	ba = m.G1
	if ba == 2 {
		goto j
	}
	s = k
k:
	bh = m.G1
	if bh == 0 {
		goto l
	}
	t = am
	i = an
m:
	bj = m.G1
	if bj == 0 {
		goto n
	}
	Z = t
o:
	bk = m.G1
	ar = 0
	if base.B2i32(bk == ar)|base.B2i32(s == ar) != 0 {
		goto p
	}
	as = Z
q:
	bn = m.G1
	if bn == 0 {
		goto r
	}
	u = as
	l = o
s:
	bo = m.G1
	if u != 0 {
		goto t
	}
	av = 1
u:
	if av == 0 {
		F = u
		y = l
		G = e
		H = f
		I = g
		J = h
		goto b
	}
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(s == 1) != 0 {
		goto v
	}
	B = e
w:
	bV = m.G1
	if bV == 0 {
		goto x
	}
	C = u
	n = f
	p = g
	q = h
y:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(s == 2) != 0 {
		goto z
	}
	r = C
A:
	cw = m.G1
	if cw == 0 {
		goto B
	}
	aN = l
	aO = B
C:
	F = r
	y = aN
	G = aO
	H = n
	I = p
	J = q
b:
	cC = m.G1
	if cC == 0 {
		goto D
	}
	K = F
	L = y
	N = G
	O = H
	P = I
	Q = J
c:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(s == 3) != 0 {
		goto E
	}
F:
	dd = m.G1
	if dd == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 32
	a1 = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = a2
	c = a9
	an = a3
	o = a4
	e = a5
	f = a6
	g = a7
	h = a8
	goto i
a:
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(df))) = Y
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 4
	dj = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(j))) = S
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = X
	dk = m.G2
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = dm + 32
	m.StepsLeft = b
	return 0
j:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	s = bg
	goto k
l:
	bi = m.G0
	ao = bi - 16
	m.G0 = ao
	t = base.B2i32(c == 0)
	i = ao
	goto m
n:
	if t != 0 {
		K = t
		L = o
		N = e
		O = f
		P = g
		Q = h
		goto c
	}
	if c&3 != 0 {
		K = t
		L = o
		N = e
		O = f
		P = g
		Q = h
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	aq = base.B2i32(ap&31 != 5)
	if ap&31 != 5 {
		K = aq
		L = o
		N = e
		O = f
		P = g
		Q = h
		goto c
	}
	Z = aq
	goto o
p:
	m.StepsLeft = b - 1
	bl = Fn5338(m, c)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		S = Z
		T = o
		U = e
		V = f
		W = g
		X = h
		Y = 0
		goto a
	}
	as = bl
	goto q
r:
	at = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = at
	au = 0
	u = base.B2i32(at <= au)
	l = au
	goto s
t:
	av = bo
	goto u
v:
	aw = 0
	bq = m.G1
	if bq == 2 {
		goto H
	}
	A = c
	ay = aw
I:
	bx = m.G1
	if bx != 0 {
		goto J
	}
	aa = 0
K:
	by = m.G1
	bz = m.G1
	if bz == 2 {
		goto L
	}
	az = aw
M:
	if base.B2i32(by == 0)|base.B2i32(az == 0) != 0 {
		goto N
	}
	ab = A
O:
	bI = m.G1
	if bI == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aD = 1
	bU = m.G1
	if bU == aD {
		S = u
		T = l
		U = e
		V = f
		W = g
		X = h
		Y = aD
		goto a
	}
	B = aC
	goto w
Q:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = A
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = aa
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 8
	aC = 0
	goto d
H:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 8
	bu = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(ax)))
	bw = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	A = bv
	ay = bw
	goto I
J:
	aa = ay
	goto K
L:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 4
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	az = bF
	goto M
N:
	m.StepsLeft = b - 1
	bG = Fn4504(m, A)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		goto Q
	}
	ab = bG
	goto O
P:
	if ab < 0 {
		ac = aa
		goto e
	}
	aA = ab & 16777215
	bJ = *(*int32)(unsafe.Add(a, _consts[18]))
	if bJ <= aA {
		ac = 0
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aA<<4)+uint32(_consts[19])))
	ac = bK
e:
	aC = ac
	goto d
x:
	ad = c + 16
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bW&32 != 0 {
		goto R
	}
	aE = ad
S:
	C = aE
	n = ad
	p = i + 12
	q = i + 8
	goto y
R:
	bX = *(*int32)(unsafe.Add(a, uint32(ad)))
	aE = bX
	goto S
z:
	aF = 0
	bZ = m.G1
	if bZ == 2 {
		goto T
	}
	D = C
	ae = p
	af = q
	E = B
	aG = aF
U:
	b9 = m.G1
	if b9 == 2 {
		goto V
	}
	aH = aF
W:
	cg = m.G1
	if cg == 0 {
		goto X
	}
	ag = aG
Y:
	ci = m.G1
	aI = 0
	if base.B2i32(ci == aI)|base.B2i32(aH == aI) != 0 {
		goto Z
	}
	aJ = D
aa:
	cl = m.G1
	if cl == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cv = m.G1
	if cv == 1 {
		S = C
		T = l
		U = B
		V = n
		W = p
		X = q
		Y = 2
		goto a
	}
	r = aK
	goto A
T:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 20
	b3 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(b3)))
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	b5 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+16))
	D = b4
	ae = b5
	af = b6
	E = b7
	aG = b8
	goto U
ac:
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = 0
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 4
	cr = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(w))) = D
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = ag
	cs = m.G2
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cs))) = cu + 20
	aK = 0
	goto f
V:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aH = cf
	goto W
X:
	m.StepsLeft = b - 1
	ch = Fn4500(m, E)
	a = m.M
	b = m.StepsLeft
	ag = base.B2i32(2 < uint32(ch))
	goto Y
Z:
	m.StepsLeft = b - 1
	cj = Fn5370(m, D, ae, af, ag, E)
	a = m.M
	b = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto ac
	}
	aJ = cj
	goto aa
ab:
	aK = aJ
	goto f
B:
	x = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if x <= 0 {
		F = r
		y = l
		G = x
		H = n
		I = p
		J = q
		goto b
	}
	if x == 1 {
		goto ad
	}
ae:
	cy = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if cz&32 != 0 {
		goto af
	}
	aL = n
ag:
	cB = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if uint32(cy+r) < uint32(aL+cB) {
		goto ah
	}
	aM = 0
ai:
	aN = aM
	aO = x
	goto C
ad:
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if cx == 47 {
		F = r
		y = l
		G = x
		H = n
		I = p
		J = q
		goto b
	}
	goto ae
af:
	cA = *(*int32)(unsafe.Add(a, uint32(n)))
	aL = cA
	goto ag
ah:
	aM = 6
	goto ai
D:
	m.G0 = i + 16
	m.StepsLeft = b
	return y
E:
	aP = 0
	cE = m.G1
	if cE == 2 {
		goto aj
	}
	z = c
	ai = 5
	aQ = aP
ak:
	cM = m.G1
	if cM == 2 {
		goto al
	}
	aj = aP
am:
	cT = m.G1
	cU = m.G1
	if cU != 0 {
		goto an
	}
	R = base.B2i32(z != 10)
ao:
	if R != 0 {
		goto ap
	}
	aR = 1
aq:
	if aR != 0 {
		goto ar
	}
as:
	cY = m.G1
	if cY == 0 {
		goto at
	}
	ak = R
au:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(aj == 1) != 0 {
		goto av
	}
aw:
	c2 = m.G1
	if c2 == 0 {
		goto ax
	}
ay:
	dc = m.G1
	if dc == 1 {
		S = K
		T = L
		U = N
		V = O
		W = P
		X = Q
		Y = 3
		goto a
	}
	goto F
aj:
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
	ai = cK
	aQ = cL
	goto ak
g:
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = aW
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 + 4
	c8 = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(al))) = z
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = aV
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db + 12
	goto ay
al:
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP - 4
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	aj = cS
	goto am
an:
	R = aQ
	goto ao
ap:
	aR = cT
	goto aq
ar:
	cV = m.G1
	aS = 0
	if base.B2i32(cV == aS)|base.B2i32(aj == aS) != 0 {
		goto az
	}
aA:
	cX = m.G1
	if cX == 0 {
		goto aB
	}
	goto as
az:
	aT = 0
	m.StepsLeft = b - 1
	Fn5009(m, 25280444, aT)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		aV = R
		aW = aT
		goto g
	}
	goto aA
aB:
	base.Wasm_trap_unreachable()
	for {
	}
at:
	m.StepsLeft = b - 1
	cZ = Fn5023(m, z)
	a = m.M
	b = m.StepsLeft
	ak = cZ
	goto au
av:
	m.StepsLeft = b - 1
	Fn5022(m, z, ak, ai)
	a = m.M
	b = m.StepsLeft
	aU = 1
	c1 = m.G1
	if c1 == aU {
		aV = ak
		aW = aU
		goto g
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var z, S, T, A, B, U, V, g, j, C, W, k, D, E int64
	var X, Y, Z, aa, ab, e, ac, ad, ae, af, ag, ah, h, q, r, l int32
	var s, t, ai, aj, ak, al, am, an, ao, u, ap, i, aq, F, G, ar int32
	var n, v, o, as, H, at, au, b, av, w, I, aw, J, ax, p, x int32
	var y, ay, az, K, aA, c, aB, L, aC, N, O, P, Q, R, aD, aE int32
	var aF, aG, aH, aI, f, aJ, aK, aL int32
	z = 0
	X = m.G1
	if X == 2 {
		goto c
	}
	h = l0
	q = l1
	r = l2
	l = l3
	s = l4
	t = l5
	A = z
	B = z
d:
	ai = m.G1
	if ai == 2 {
		goto e
	}
	u = 0
f:
	ap = m.G1
	if ap == 0 {
		goto g
	}
	n = r
	v = s
	o = t
	g = A
	j = B
h:
	as = m.G1
	H = 0
	if base.B2i32(as == H)|base.B2i32(u == H) != 0 {
		goto i
	}
	b = n
j:
	av = m.G1
	if av == 0 {
		goto k
	}
	p = h
	x = l
	y = o
	k = g
l:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(u == 1) != 0 {
		goto m
	}
	c = y
n:
	aB = m.G1
	if aB == 0 {
		goto o
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 40
	ab = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+20))
	S = *(*int64)(unsafe.Add(a, uint32(e)+24))
	T = *(*int64)(unsafe.Add(a, uint32(e)+32))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = ac
	q = ah
	r = ad
	l = ae
	s = af
	t = ag
	A = S
	B = T
	goto d
a:
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = R
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH + 4
	aI = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = Q
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = j
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL + 40
	m.StepsLeft = d
	return 0
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	u = ao
	goto f
g:
	U = *(*int64)(unsafe.Add(a, uint32(t+8)))
	V = *(*int64)(unsafe.Add(a, uint32(s)))
	i = r
p:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if i == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	if aq&32512 != 4608 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if F != 0 {
		i = F
		goto p
	}
b:
	G = h + 204
	ar = *(*int32)(unsafe.Add(a, uint32(G)))
	n = ar
	v = G
	o = i
	g = V
	j = U
	goto h
i:
	m.StepsLeft = d - 1
	at = Fn7305(m, n, 20, 40, 4)
	a = m.M
	d = m.StepsLeft
	au = m.G1
	if au == 1 {
		N = h
		O = n
		P = l
		Q = o
		E = g
		R = 0
		goto a
	}
	b = at
	goto j
k:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b+4))) = C
	*(*int64)(unsafe.Add(a, uint32(b+12))) = C
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = 5120
	*(*int64)(unsafe.Add(a, uint32(b+12))) = j
	*(*int64)(unsafe.Add(a, uint32(b+4))) = g
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+32))) = o
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 0
	w = h + 208
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = I
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aw&32767 | base.I32_wrap_i64(g)<<15
	J = I + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = J
	W = *(*int64)(unsafe.Add(a, uint32(l)))
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	p = w
	x = ax
	y = J
	k = W
	goto l
m:
	m.StepsLeft = d - 1
	az = Fn7305(m, x, 19, 36, 4)
	a = m.M
	d = m.StepsLeft
	K = 1
	aA = m.G1
	if aA == K {
		N = p
		O = b
		P = x
		Q = y
		E = k
		R = K
		goto a
	}
	c = az
	goto n
o:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(c+4))) = D
	*(*int64)(unsafe.Add(a, uint32(c+12))) = D
	*(*int32)(unsafe.Add(a, uint32(c+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = 4864
	*(*int64)(unsafe.Add(a, uint32(c+12))) = j
	*(*int64)(unsafe.Add(a, uint32(c+4))) = k
	*(*int32)(unsafe.Add(a, uint32(c+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = b
	*(*int32)(unsafe.Add(a, uint32(c+24))) = q
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = L
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aC&32767 | base.I32_wrap_i64(k)<<15
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 1
	m.StepsLeft = d
	return c
}
func Fn7893(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, bW, bX, bY, bZ, b0, l, b1, b2, b3, b4, b5, b6, b7, n, i int32
	var o, ab, aQ, ac, aR, b8, b9, ca, cb, cc, cd, ce, j, cf, cg, aS int32
	var ch, aT, ad, aU, ci, k, ae, cj, aV, ck, cl, C, cm, H, cn, aW int32
	var co, aX, I, af, cp, p, cq, cr, cs, ct, cu, e, cv, cw, cx, cy int32
	var cz, cA, cB, cC, cD, c, D, ag, J, ah, aY, aZ, a0, ai, cE, cF int32
	var cG, cH, cI, cJ, cK, aj, cL, cM, a1, cN, cO, cP, a2, a3, cQ, cR int32
	var K, L, ak, al, cS, a4, cT, cU, a5, cV, a6, cW, cX, a7, cY, cZ int32
	var c0, N, am, an, ao, c1, c2, a8, c3, a9, c4, ba, bb, bc, bd, be int32
	var c5, c6, c7, c8, c9, da, f, db, dc, dd, bf, de, ap, aq, df, ar int32
	var dg, dh, di, dj, dk, as, dl, dm, dn, E, bg, bh, do, dp, dq, dr int32
	var ds, dt, du, at, dv, dw, dx, dy, O, P, au, dz, bi, dA, dB, F int32
	var dC, dD, dE, bj, bk, dF, dG, bl, dH, dI, bm, bn, dJ, dK, dL, dM int32
	var dN, dO, av, dP, dQ, dR, bo, dS, Q, dT, dU, dV, y, z, A, dW int32
	var dX, dY, aw, dZ, ax, d0, d1, bp, ay, bq, d2, R, d3, d4, d5, d6 int32
	var d7, d8, br, d9, ea, S, az, eb, ec, ed, ee, ef, eg, eh, ei, bs int32
	var ej, ek, bt, el, em, en, eo, ep, eq, er, bu, es, et, eu, bv, ev int32
	var T, ew, aA, ex, ey, ez, eA, eB, aB, eC, eD, eE, q, bw, bx, eF int32
	var eG, eH, eI, eJ, eK, eL, aC, eM, eN, by, aD, U, eO, eP, V, eQ int32
	var bz, eR, eS, aE, eT, eU, W, eV, bA, eW, eX, aF, eY, bB, bC, bD int32
	var bE, eZ, e0, e1, e2, e3, e4, aG, e5, e6, e7, e8, e9, fa, r, fb int32
	var fc, fd, fe, ff, g, fg, fh, fi, fj, fk, fl, fm, fn, fo, d, G int32
	var aH, X, aI, bF, bG, bH, aJ, fp, fq, fr, fs, ft, fu, fv, aK, fw int32
	var fx, bI, fy, fz, fA, bJ, bK, fB, fC, Y, Z, aL, aM, fD, bL, fE int32
	var fF, bM, fG, bN, fH, fI, bO, fJ, fK, fL, aa, aN, aO, aP, fM, fN int32
	var bP, fO, bQ, fP, bR, bS, bT, bU, bV, fQ, fR, fS, fT, fU, fV, h int32
	var fW, fX, fY, fZ, f0, s, t, u, v, w, f1, f2, f3, f4, f5, f6 int32
	var x, f7, f8, f9 int32
	_ = dG
	B = 0
	bW = m.G1
	if bW == 2 {
		goto m
	}
	n = l0
	i = l1
	o = l2
	ab = B
	aQ = B
	ac = B
	aR = B
n:
	b8 = m.G1
	if b8 == 2 {
		goto o
	}
	j = B
p:
	cf = m.G1
	if cf == 0 {
		goto q
	}
	k = aQ
	ae = aR
r:
	cj = m.G1
	aV = 0
	if base.B2i32(cj == aV)|base.B2i32(j == aV) != 0 {
		goto s
	}
	C = ab
t:
	cm = m.G1
	if cm != 0 {
		goto u
	}
	H = base.B2i32(C == 0)
v:
	cn = m.G1
	if cn == 0 {
		goto w
	}
	I = C
	af = H
x:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(j == 1) != 0 {
		goto y
	}
z:
	ap = I
	aq = af
A:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(j == 2) != 0 {
		goto B
	}
	Q = i
C:
	dT = m.G1
	if dT == 0 {
		goto D
	}
	y = o
	z = ap
	A = aq
E:
	dW = m.G1
	if base.B2i32(dW == 0)|base.B2i32(j == 3) != 0 {
		goto F
	}
	aw = Q
G:
	dZ = m.G1
	if dZ != 0 {
		goto H
	}
	ax = base.B2i32(aw != 2)
I:
	d0 = m.G1
	if d0 == 0 {
		goto J
	}
	R = ax
K:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(j == 4) != 0 {
		goto L
	}
	T = R
M:
	ew = m.G1
	if base.B2i32(ew == 0)|base.B2i32(j == 5) != 0 {
		goto N
	}
O:
	e9 = m.G1
	if e9 == 0 {
		goto P
	}
Q:
	fa = m.G1
	if base.B2i32(fa == 0)|base.B2i32(j == 6) != 0 {
		goto R
	}
b:
	f0 = m.G1
	if f0 == 0 {
		goto S
	}
T:
	m.StepsLeft = b
	return
m:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 28
	b0 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	b5 = *(*int32)(unsafe.Add(a, uint32(l)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = b1
	i = b7
	o = b2
	ab = b3
	aQ = b4
	ac = b5
	aR = b6
	goto n
a:
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	*(*int32)(unsafe.Add(a, uint32(f2))) = w
	f3 = m.G2
	f4 = m.G2
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f5 + 4
	f6 = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(x))) = n
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = ae
	f7 = m.G2
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f7))) = f9 + 28
	m.StepsLeft = b
	return
o:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	j = ce
	goto p
q:
	cg = m.G0
	aS = cg - 32
	m.G0 = aS
	ch = m.G0
	aT = 16
	ad = ch - aT
	m.G0 = ad
	m.StepsLeft = b - 1
	aU = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aU
	ci = *(*int32)(unsafe.Add(a, uint32(aU+76)))
	m.G0 = ad + aT
	k = aS
	ae = ci
	goto r
s:
	m.StepsLeft = b - 1
	ck = Fn7904(m, n, i, o)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		s = i
		t = o
		u = ab
		v = ac
		w = 0
		goto a
	}
	C = ck
	goto t
u:
	H = ac
	goto v
w:
	if H != 0 {
		ap = C
		aq = H
		goto A
	}
	aW = 4
	co = *(*int32)(unsafe.Add(a, uint32(i+aW)))
	aX = *(*int32)(unsafe.Add(a, uint32(co+aW)))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = aX
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	I = k + 16
	af = aX
	goto x
y:
	p = 0
	cq = m.G1
	if cq == 2 {
		goto U
	}
	c = n
	D = p
	ag = 25367325
	J = I
	ah = p
	aY = p
	aZ = p
	a0 = p
	ai = p
V:
	cE = m.G1
	if cE == 2 {
		goto W
	}
	aj = p
X:
	cL = m.G1
	if cL == 0 {
		goto Y
	}
	K = D
	L = aY
	ak = aZ
	al = a0
Z:
	cS = m.G1
	a4 = 0
	if base.B2i32(cS == a4)|base.B2i32(aj == a4) != 0 {
		goto aa
	}
	a5 = K
ab:
	cV = m.G1
	if cV == 0 {
		goto ac
	}
	N = c
	am = a5
	an = ah
	ao = ai
ad:
	c1 = m.G1
	if base.B2i32(c1 == 0)|base.B2i32(aj == 1) != 0 {
		goto ae
	}
	a9 = N
af:
	c4 = m.G1
	if c4 == 0 {
		goto ag
	}
c:
	bf = 1
	de = m.G1
	if de == bf {
		s = i
		t = o
		u = I
		v = af
		w = bf
		goto a
	}
	goto z
U:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 36
	cu = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(e)))
	cw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cC = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = cv
	D = cD
	ag = cw
	J = cx
	ah = cy
	aY = cz
	aZ = cA
	a0 = cB
	ai = cC
	goto V
d:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = be
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = bc
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = L
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ak
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = al
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bd
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 36
	goto c
W:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	aj = cK
	goto X
Y:
	cM = m.G0
	a1 = cM - 16
	m.G0 = a1
	if D != 0 {
		goto ah
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c+40)))
	cP = *(*int32)(unsafe.Add(a, uint32(c+36)))
	a2 = cO - cP
	a3 = c + 144
ai:
	cQ = *(*int32)(unsafe.Add(a, uint32(a3)))
	cR = *(*int32)(unsafe.Add(a, uint32(c+180)))
	K = cR
	L = a1
	ak = a2
	al = cQ
	goto Z
ah:
	cN = *(*int32)(unsafe.Add(a, uint32(D+12)))
	a2 = cN
	a3 = D + 8
	goto ai
aa:
	m.StepsLeft = b - 1
	cT = Fn6218(m, K)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == 1 {
		ba = c
		bb = K
		bc = ah
		bd = ai
		be = 0
		goto d
	}
	a5 = cT
	goto ab
ac:
	a6 = c + 240
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	cX = cW | 4096
	*(*uint16)(unsafe.Add(a, uint32(a6))) = uint16(cX)
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = J
	a7 = c + 260
	cY = *(*int32)(unsafe.Add(a, uint32(a7)))
	cZ = *(*int32)(unsafe.Add(a, uint32(c+152)))
	c0 = *(*int32)(unsafe.Add(a, uint32(c+156)))
	N = c0
	am = a7
	an = cY
	ao = cZ
	goto ad
ae:
	m.StepsLeft = b - 1
	c2 = Fn4978(m, an, ao, al, ak, N, ag, J)
	a = m.M
	b = m.StepsLeft
	a8 = 1
	c3 = m.G1
	if c3 == a8 {
		ba = N
		bb = am
		bc = an
		bd = ao
		be = a8
		goto d
	}
	a9 = c2
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(am))) = a9
	m.G0 = L + 16
	goto c
B:
	ar = 0
	dg = m.G1
	if dg == 2 {
		goto aj
	}
	E = i
	bg = ar
	bh = ar
ak:
	do = m.G1
	if do == 2 {
		goto al
	}
	at = ar
am:
	dv = m.G1
	if dv == 0 {
		goto an
	}
	O = E
	P = bg
	au = bh
ao:
	dz = m.G1
	bi = 0
	if base.B2i32(dz == bi)|base.B2i32(at == bi) != 0 {
		goto ap
	}
	F = O
aq:
	dC = m.G1
	dD = m.G1
	if dD != 0 {
		goto ar
	}
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(F)+2)))
	bj = dE & 48
as:
	if bj != 0 {
		goto at
	}
	bk = 1
au:
	if bk != 0 {
		goto av
	}
aw:
	dI = m.G1
	if dI == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	dS = m.G1
	if dS == 1 {
		s = i
		t = o
		u = ap
		v = aq
		w = 2
		goto a
	}
	Q = bo
	goto C
aj:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 12
	dk = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(dk)))
	dl = *(*int32)(unsafe.Add(a, uint32(as)))
	dm = *(*int32)(unsafe.Add(a, uint32(as)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(as)+4))
	E = dl
	bg = dn
	bh = dm
	goto ak
f:
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = bn
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN + 4
	dO = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(av))) = bm
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = au
	dP = m.G2
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dP))) = dR + 12
	bo = 0
	goto e
al:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 4
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	at = du
	goto am
an:
	dw = *(*int32)(unsafe.Add(a, uint32(E+12)))
	dx = *(*int32)(unsafe.Add(a, uint32(E+8)))
	dy = *(*int32)(unsafe.Add(a, uint32(E+4)))
	O = dy
	P = dw
	au = dx
	goto ao
ap:
	m.StepsLeft = b - 1
	dA = Fn9603(m, P, au, O)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		bm = O
		bn = 0
		goto f
	}
	F = dA
	goto aq
ar:
	bj = P
	goto as
at:
	bk = dC
	goto au
av:
	dF = m.G1
	if base.B2i32(dF == 0)|base.B2i32(at == 1) != 0 {
		goto ay
	}
az:
	goto aw
ay:
	m.StepsLeft = b - 1
	dG = Fn9432(m, F)
	a = m.M
	b = m.StepsLeft
	bl = 1
	dH = m.G1
	if dH == bl {
		bm = F
		bn = bl
		goto f
	}
	goto az
ax:
	bo = F
	goto e
D:
	dU = *(*int32)(unsafe.Add(a, uint32(n+148)))
	dV = *(*int32)(unsafe.Add(a, uint32(n+144)))
	y = o & 255
	z = dU
	A = dV
	goto E
F:
	m.StepsLeft = b - 1
	dX = Fn8705(m, Q, y, z, A)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		s = Q
		t = y
		u = z
		v = A
		w = 3
		goto a
	}
	aw = dX
	goto G
H:
	ax = aw
	goto I
J:
	if ax != 0 {
		goto b
	}
	d1 = m.G0
	bp = 16
	ay = d1 - bp
	m.G0 = ay
	m.StepsLeft = b - 1
	bq = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ay)+12)) = bq
	d2 = *(*int32)(unsafe.Add(a, uint32(bq+76)))
	m.G0 = ay + bp
	R = d2
	goto K
L:
	d4 = m.G1
	if d4 == 2 {
		goto aA
	}
	S = R
	az = 3601
aB:
	eb = m.G1
	ec = m.G1
	if ec == 2 {
		goto aC
	}
	bs = 0
aD:
	if base.B2i32(eb == 0)|base.B2i32(bs == 0) != 0 {
		goto aE
	}
	bt = S
aF:
	el = m.G1
	if el == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ev = m.G1
	if ev == 1 {
		s = R
		t = y
		u = z
		v = A
		w = 4
		goto a
	}
	T = bv
	goto M
aA:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 8
	d8 = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(br)))
	ea = *(*int32)(unsafe.Add(a, uint32(br)+4))
	S = d9
	az = ea
	goto aB
aH:
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(en))) = 0
	eo = m.G2
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eo))) = eq + 4
	er = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = S
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = az
	es = m.G2
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(es))) = eu + 8
	bv = 0
	goto g
aC:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bs = ei
	goto aD
aE:
	m.StepsLeft = b - 1
	ej = Fn10580(m, S, az, 2)
	a = m.M
	b = m.StepsLeft
	ek = m.G1
	if ek == 1 {
		goto aH
	}
	bt = ej
	goto aF
aG:
	bv = bt
	goto g
N:
	aA = 0
	ex = m.G1
	if ex == 2 {
		goto aI
	}
	q = ae
	bw = aA
	bx = aA
aJ:
	eF = m.G1
	if eF == 2 {
		goto aK
	}
	aC = aA
aL:
	eM = m.G1
	if eM == 0 {
		goto aM
	}
	aD = bw
	U = bx
aN:
	eO = m.G1
	if eO == 0 {
		goto aO
	}
	V = aD
aP:
	eQ = m.G1
	bz = 0
	if base.B2i32(eQ == bz)|base.B2i32(aC == bz) != 0 {
		goto aQ
	}
	aE = V
aR:
	eT = m.G1
	if eT == 0 {
		goto aS
	}
	W = q
aT:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(aC == 1) != 0 {
		goto aU
	}
aV:
	eX = m.G1
	if eX == 0 {
		goto aW
	}
	aF = W
h:
	eY = m.G1
	if eY == 0 {
		goto aX
	}
i:
	e8 = m.G1
	if e8 == 1 {
		s = T
		t = y
		u = z
		v = A
		w = 5
		goto a
	}
	goto O
aI:
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA - 12
	eB = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(eB)))
	eC = *(*int32)(unsafe.Add(a, uint32(aB)))
	eD = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	q = eC
	bw = eE
	bx = eD
	goto aJ
j:
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(e0))) = bE
	e1 = m.G2
	e2 = m.G2
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)))
	*(*int32)(unsafe.Add(a, uint32(e1))) = e3 + 4
	e4 = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = bC
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = U
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 12
	goto i
aK:
	eG = m.G2
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eG))) = eI - 4
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	aC = eL
	goto aL
aM:
	eN = m.G0
	by = eN - 16
	m.G0 = by
	aD = base.B2i32(q == 2)
	U = by
	goto aN
aO:
	if aD != 0 {
		aF = q
		goto h
	}
	eP = *(*int32)(unsafe.Add(a, _consts[69]))
	V = eP
	goto aP
aQ:
	m.StepsLeft = b - 1
	eR = Fn7537(m, q, V)
	a = m.M
	b = m.StepsLeft
	eS = m.G1
	if eS == 1 {
		bC = q
		bD = V
		bE = 0
		goto j
	}
	aE = eR
	goto aR
aS:
	if aE != 0 {
		aF = q
		goto h
	}
	eU = *(*int32)(unsafe.Add(a, _consts[14]))
	W = eU
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn4979(m, W, 25376686, 0)
	a = m.M
	b = m.StepsLeft
	bA = 1
	eW = m.G1
	if eW == bA {
		bC = W
		bD = aE
		bE = bA
		goto j
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	m.StepsLeft = b - 1
	bB = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bB
	*(*int32)(unsafe.Add(a, uint32(bB+76))) = aF
	m.G0 = U + 16
	goto i
P:
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	goto Q
R:
	r = 0
	fb = m.G1
	if fb == 2 {
		goto aY
	}
	d = n
	G = r
	aH = 25387446
	X = k
	aI = r
	bF = r
	bG = r
	bH = r
	aJ = r
aZ:
	fp = m.G1
	if fp == 2 {
		goto a0
	}
	aK = r
a1:
	fw = m.G1
	if fw == 0 {
		goto a2
	}
	Y = G
	Z = bF
	aL = bG
	aM = bH
a3:
	fD = m.G1
	bL = 0
	if base.B2i32(fD == bL)|base.B2i32(aK == bL) != 0 {
		goto a4
	}
	bM = Y
a5:
	fG = m.G1
	if fG == 0 {
		goto a6
	}
	aa = d
	aN = bM
	aO = aI
	aP = aJ
a7:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(aK == 1) != 0 {
		goto a8
	}
	bQ = aa
a9:
	fP = m.G1
	if fP == 0 {
		goto ba
	}
k:
	fZ = m.G1
	if fZ == 1 {
		s = T
		t = y
		u = z
		v = A
		w = 6
		goto a
	}
	goto b
aY:
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe - 36
	ff = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ff)))
	fg = *(*int32)(unsafe.Add(a, uint32(g)))
	fh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(g)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(g)+16))
	fk = *(*int32)(unsafe.Add(a, uint32(g)+20))
	fl = *(*int32)(unsafe.Add(a, uint32(g)+24))
	fm = *(*int32)(unsafe.Add(a, uint32(g)+28))
	fn = *(*int32)(unsafe.Add(a, uint32(g)+32))
	fo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = fg
	G = fo
	aH = fh
	X = fi
	aI = fj
	bF = fk
	bG = fl
	bH = fm
	aJ = fn
	goto aZ
l:
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fR))) = bV
	fS = m.G2
	fT = m.G2
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fU + 4
	fV = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(fV)))
	*(*int32)(unsafe.Add(a, uint32(h))) = bR
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = bS
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = bT
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aL
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aM
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = bU
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY + 36
	goto k
a0:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	aK = fv
	goto a1
a2:
	fx = m.G0
	bI = fx - 16
	m.G0 = bI
	if G != 0 {
		goto bb
	}
	fz = *(*int32)(unsafe.Add(a, uint32(d+40)))
	fA = *(*int32)(unsafe.Add(a, uint32(d+36)))
	bJ = fz - fA
	bK = d + 144
bc:
	fB = *(*int32)(unsafe.Add(a, uint32(bK)))
	fC = *(*int32)(unsafe.Add(a, uint32(d+180)))
	Y = fC
	Z = bI
	aL = bJ
	aM = fB
	goto a3
bb:
	fy = *(*int32)(unsafe.Add(a, uint32(G+12)))
	bJ = fy
	bK = G + 8
	goto bc
a4:
	m.StepsLeft = b - 1
	fE = Fn6218(m, Y)
	a = m.M
	b = m.StepsLeft
	fF = m.G1
	if fF == 1 {
		bR = d
		bS = Y
		bT = aI
		bU = aJ
		bV = 0
		goto l
	}
	bM = fE
	goto a5
a6:
	bN = d + 240
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(bN))))
	fI = fH | 4096
	*(*uint16)(unsafe.Add(a, uint32(bN))) = uint16(fI)
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = X
	bO = d + 260
	fJ = *(*int32)(unsafe.Add(a, uint32(bO)))
	fK = *(*int32)(unsafe.Add(a, uint32(d+152)))
	fL = *(*int32)(unsafe.Add(a, uint32(d+156)))
	aa = fL
	aN = bO
	aO = fJ
	aP = fK
	goto a7
a8:
	m.StepsLeft = b - 1
	fN = Fn4978(m, aO, aP, aM, aL, aa, aH, X)
	a = m.M
	b = m.StepsLeft
	bP = 1
	fO = m.G1
	if fO == bP {
		bR = aa
		bS = aN
		bT = aO
		bU = aP
		bV = bP
		goto l
	}
	bQ = fN
	goto a9
ba:
	*(*int32)(unsafe.Add(a, uint32(aN))) = bQ
	m.G0 = Z + 16
	goto k
S:
	m.G0 = k + 32
	goto T
}
func Fn7894(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var G, bh, bi, bj, bk, bl, p, bm, bn, bo, bp, bq, br, j, q, x int32
	var ar, as, at, bs, bt, bu, bv, bw, bx, by, r, bz, bA, au, av, k int32
	var y, e, bB, aw, bC, ax, bD, bE, s, bF, ay, bG, bH, H, bI, l int32
	var bJ, bK, bL, bM, bN, f, bO, bP, bQ, bR, bS, bT, bU, bV, bW, c int32
	var z, V, I, W, az, aA, aB, X, bX, bY, bZ, b0, b1, b2, b3, Y int32
	var b4, b5, aC, b6, b7, b8, aD, aE, b9, ca, J, K, Z, aa, cb, aF int32
	var cc, cd, aG, ce, aH, cf, cg, aI, ch, ci, cj, L, ab, ac, ad, ck int32
	var cl, aJ, cm, aK, cn, aL, aM, aN, aO, aP, co, cp, cq, cr, cs, ct int32
	var g, cu, cv, cw, aQ, cx, ae, af, cy, aR, aS, ag, cz, aT, t, aU int32
	var aV, cA, aW, cB, A, u, cC, cD, v, cE, cF, cG, n, cH, aX, cI int32
	var aY, N, cJ, o, cK, cL, cM, cN, cO, h, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, cX, d, B, ah, O, ai, aZ, a0, a1, aj, cY, cZ, c0, c1 int32
	var c2, c3, c4, ak, c5, c6, a2, c7, c8, c9, a3, a4, da, db, P, Q int32
	var al, am, dc, a5, dd, de, a6, df, a7, dg, dh, a8, di, dj, dk, R int32
	var an, ao, ap, dl, dm, a9, dn, ba, do, bb, bc, bd, be, bf, dp, dq int32
	var dr, ds, dt, du, i, dv, dw, dx, dy, dz, S, aq, dA, dB, T, U int32
	var dC, bg, dD, C, D, E, F, dE, dF, dG, dH, dI, dJ, w, dK, dL int32
	var dM int32
	G = 0
	bh = m.G1
	if bh == 2 {
		goto h
	}
	j = l0
	q = l1
	x = l2
	ar = G
	as = G
	at = G
i:
	bs = m.G1
	if bs == 2 {
		goto j
	}
	r = G
k:
	bz = m.G1
	if bz == 0 {
		goto l
	}
	k = ar
	y = as
	e = at
m:
	bB = m.G1
	if y != 0 {
		goto n
	}
	aw = 1
o:
	if aw == 0 {
		ae = k
		af = y
		goto c
	}
	bC = m.G1
	ax = 0
	if base.B2i32(bC == ax)|base.B2i32(r == ax) != 0 {
		goto p
	}
	s = y
q:
	bF = m.G1
	if bF == 0 {
		goto r
	}
	H = k
s:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(r == 1) != 0 {
		goto t
	}
u:
	ae = H
	af = s
c:
	cy = m.G1
	if cy == 0 {
		goto v
	}
	aS = q
	ag = ae
w:
	cz = m.G1
	if ag != 0 {
		goto x
	}
	aT = 1
y:
	if aT != 0 {
		goto z
	}
A:
	dD = m.G1
	if dD == 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
h:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 24
	bl = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bl)))
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	bn = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(p)+20))
	br = *(*int32)(unsafe.Add(a, uint32(p)+4))
	j = bm
	q = br
	x = bn
	ar = bo
	as = bp
	at = bq
	goto i
a:
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = F
	dG = m.G2
	dH = m.G2
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	*(*int32)(unsafe.Add(a, uint32(dG))) = dI + 4
	dJ = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = e
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 24
	m.StepsLeft = b
	return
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
	au = bA - 32
	m.G0 = au
	av = *(*int32)(unsafe.Add(a, uint32(q+24)))
	k = av
	y = base.B2i32(av == 0)
	e = au
	goto m
n:
	aw = bB
	goto o
p:
	m.StepsLeft = b - 1
	bD = Fn7904(m, j, k, x)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		C = q
		D = k
		E = y
		F = 0
		goto a
	}
	s = bD
	goto q
r:
	if s == 0 {
		ae = k
		af = s
		goto c
	}
	ay = 4
	bG = *(*int32)(unsafe.Add(a, uint32(k+ay)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+ay)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bH
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	H = e + 16
	goto s
t:
	l = 0
	bJ = m.G1
	if bJ == 2 {
		goto D
	}
	c = j
	z = l
	V = 25367325
	I = H
	W = l
	az = l
	aA = l
	aB = l
	X = l
E:
	bX = m.G1
	if bX == 2 {
		goto F
	}
	Y = l
G:
	b4 = m.G1
	if b4 == 0 {
		goto H
	}
	J = z
	K = az
	Z = aA
	aa = aB
I:
	cb = m.G1
	aF = 0
	if base.B2i32(cb == aF)|base.B2i32(Y == aF) != 0 {
		goto J
	}
	aG = J
K:
	ce = m.G1
	if ce == 0 {
		goto L
	}
	L = c
	ab = aG
	ac = W
	ad = X
M:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(Y == 1) != 0 {
		goto N
	}
	aK = L
O:
	cn = m.G1
	if cn == 0 {
		goto P
	}
d:
	aQ = 1
	cx = m.G1
	if cx == aQ {
		C = q
		D = H
		E = s
		F = aQ
		goto a
	}
	goto u
D:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 36
	bN = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bT = *(*int32)(unsafe.Add(a, uint32(f)+24))
	bU = *(*int32)(unsafe.Add(a, uint32(f)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+32))
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = bO
	z = bW
	V = bP
	I = bQ
	W = bR
	az = bS
	aA = bT
	aB = bU
	X = bV
	goto E
e:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aP
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aO
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 36
	goto d
F:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	Y = b3
	goto G
H:
	b5 = m.G0
	aC = b5 - 16
	m.G0 = aC
	if z != 0 {
		goto Q
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	b8 = *(*int32)(unsafe.Add(a, uint32(c+36)))
	aD = b7 - b8
	aE = c + 144
R:
	b9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	ca = *(*int32)(unsafe.Add(a, uint32(c+180)))
	J = ca
	K = aC
	Z = aD
	aa = b9
	goto I
Q:
	b6 = *(*int32)(unsafe.Add(a, uint32(z+12)))
	aD = b6
	aE = z + 8
	goto R
J:
	m.StepsLeft = b - 1
	cc = Fn6218(m, J)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		aL = c
		aM = J
		aN = W
		aO = X
		aP = 0
		goto e
	}
	aG = cc
	goto K
L:
	aH = c + 240
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	cg = cf | 4096
	*(*uint16)(unsafe.Add(a, uint32(aH))) = uint16(cg)
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = I
	aI = c + 260
	ch = *(*int32)(unsafe.Add(a, uint32(aI)))
	ci = *(*int32)(unsafe.Add(a, uint32(c+152)))
	cj = *(*int32)(unsafe.Add(a, uint32(c+156)))
	L = cj
	ab = aI
	ac = ch
	ad = ci
	goto M
N:
	m.StepsLeft = b - 1
	cl = Fn4978(m, ac, ad, aa, Z, L, V, I)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	cm = m.G1
	if cm == aJ {
		aL = L
		aM = ab
		aN = ac
		aO = ad
		aP = aJ
		goto e
	}
	aK = cl
	goto O
P:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aK
	m.G0 = K + 16
	goto d
v:
	aR = *(*int32)(unsafe.Add(a, uint32(q+32)))
	aS = aR
	ag = base.B2i32(aR == 0)
	goto w
x:
	aT = cz
	goto y
z:
	t = aS
	aU = ag
	aV = af
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = m.G1
	if cA == 0 {
		goto T
	}
	A = aU
	u = aV
U:
	cC = m.G1
	if cC == 0 {
		goto V
	}
	v = A
W:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(r == 2) != 0 {
		goto X
	}
	n = u
Y:
	cH = m.G1
	if cH == 0 {
		goto Z
	}
	N = v
aa:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(r == 3) != 0 {
		goto ab
	}
ac:
	dz = m.G1
	if dz == 0 {
		T = N
		U = n
		goto b
	}
	S = N
	aq = n
ad:
	dA = m.G1
	if base.B2i32(dA == 0)|base.B2i32(r == 4) != 0 {
		goto ae
	}
af:
	T = S
	U = aq
b:
	dC = m.G1
	if dC == 0 {
		goto ag
	}
ah:
	goto A
T:
	aW = *(*int32)(unsafe.Add(a, uint32(t+24)))
	cB = *(*int32)(unsafe.Add(a, uint32(aW)))
	A = aW
	u = int32(uint32(cB)>>8)&127 - 63
	goto U
V:
	switch u {
	case 0:
	case 1:
		S = A
		aq = u
		goto ad
	default:
		T = A
		U = u
		goto b
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A+24)))
	v = cD
	goto W
X:
	m.StepsLeft = b - 1
	cF = Fn7904(m, j, v, x)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == 1 {
		C = t
		D = v
		E = u
		F = 2
		goto a
	}
	n = cF
	goto Y
Z:
	if n == 0 {
		T = v
		U = n
		goto b
	}
	aX = 4
	cI = *(*int32)(unsafe.Add(a, uint32(v+aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(cI+aX)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aY
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	N = aY
	goto aa
ab:
	o = 0
	cK = m.G1
	if cK == 2 {
		goto ai
	}
	d = j
	B = o
	ah = 25367325
	O = e
	ai = o
	aZ = o
	a0 = o
	a1 = o
	aj = o
aj:
	cY = m.G1
	if cY == 2 {
		goto ak
	}
	ak = o
al:
	c5 = m.G1
	if c5 == 0 {
		goto am
	}
	P = B
	Q = aZ
	al = a0
	am = a1
an:
	dc = m.G1
	a5 = 0
	if base.B2i32(dc == a5)|base.B2i32(ak == a5) != 0 {
		goto ao
	}
	a6 = P
ap:
	df = m.G1
	if df == 0 {
		goto aq
	}
	R = d
	an = a6
	ao = ai
	ap = aj
ar:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(ak == 1) != 0 {
		goto as
	}
	ba = R
at:
	do = m.G1
	if do == 0 {
		goto au
	}
f:
	dy = m.G1
	if dy == 1 {
		C = t
		D = N
		E = n
		F = 3
		goto a
	}
	goto ac
ai:
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN - 36
	cO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cO)))
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	cT = *(*int32)(unsafe.Add(a, uint32(h)+20))
	cU = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(h)+28))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+32))
	cX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = cP
	B = cX
	ah = cQ
	O = cR
	ai = cS
	aZ = cT
	a0 = cU
	a1 = cV
	aj = cW
	goto aj
g:
	dp = m.G2
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = bf
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 4
	du = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bd
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = al
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = am
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = be
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 36
	goto f
ak:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	ak = c4
	goto al
am:
	c6 = m.G0
	a2 = c6 - 16
	m.G0 = a2
	if B != 0 {
		goto av
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(d+40)))
	c9 = *(*int32)(unsafe.Add(a, uint32(d+36)))
	a3 = c8 - c9
	a4 = d + 144
aw:
	da = *(*int32)(unsafe.Add(a, uint32(a4)))
	db = *(*int32)(unsafe.Add(a, uint32(d+180)))
	P = db
	Q = a2
	al = a3
	am = da
	goto an
av:
	c7 = *(*int32)(unsafe.Add(a, uint32(B+12)))
	a3 = c7
	a4 = B + 8
	goto aw
ao:
	m.StepsLeft = b - 1
	dd = Fn6218(m, P)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		bb = d
		bc = P
		bd = ai
		be = aj
		bf = 0
		goto g
	}
	a6 = dd
	goto ap
aq:
	a7 = d + 240
	dg = int32(*(*uint16)(unsafe.Add(a, uint32(a7))))
	dh = dg | 4096
	*(*uint16)(unsafe.Add(a, uint32(a7))) = uint16(dh)
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = O
	a8 = d + 260
	di = *(*int32)(unsafe.Add(a, uint32(a8)))
	dj = *(*int32)(unsafe.Add(a, uint32(d+152)))
	dk = *(*int32)(unsafe.Add(a, uint32(d+156)))
	R = dk
	an = a8
	ao = di
	ap = dj
	goto ar
as:
	m.StepsLeft = b - 1
	dm = Fn4978(m, ao, ap, am, al, R, ah, O)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dn = m.G1
	if dn == a9 {
		bb = R
		bc = an
		bd = ao
		be = ap
		bf = a9
		goto g
	}
	ba = dm
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(an))) = ba
	m.G0 = Q + 16
	goto f
ae:
	m.StepsLeft = b - 1
	Fn7894(m, j, S, x)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		C = t
		D = S
		E = aq
		F = 4
		goto a
	}
	goto af
ag:
	bg = *(*int32)(unsafe.Add(a, uint32(t+32)))
	if bg != 0 {
		t = bg
		aU = T
		aV = U
		goto S
	}
	goto ah
B:
	m.G0 = e + 32
	goto C
}
func Fn8004(m *base.Module) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ao, ap, aq, ar, as, p, at, au, av, aw, O, P, Q, x, ax int32
	var ay, az, aA, aB, aC, aD, q, aE, aF, y, R, aG, r, z, S, A int32
	var T, aH, B, U, V, C, aI, i, d, c, s, aJ, W, j, g, X int32
	var Y, aK, aL, aM, Z, aN, aO, aa, t, e, aP, ab, aQ, aR, k, aS int32
	var o, aT, ac, ad, ae, aU, af, D, E, F, aV, ag, aW, u, v, aX int32
	var aY, ah, aZ, G, a0, ai, a1, aj, ak, l, n, h, a2, al, am, an int32
	var a3, a4, H, a5, a6, a7, I, J, K, L, N, a8, a9, ba, bb, bc int32
	var bd, w, be, bf, bg int32
	var bh int64
	f = 0
	ao = m.G1
	if ao == 2 {
		goto d
	}
	O = f
	P = f
	Q = f
	x = f
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	q = f
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	d = O
	c = P
	s = Q
i:
	aJ = m.G1
	if aJ == 0 {
		goto j
	}
	j = s
	g = x
	X = f
	Y = f
k:
	aK = m.G1
	if aK == 0 {
		goto l
	}
	t = d
	e = j
m:
	aP = m.G1
	ab = 0
	if base.B2i32(aP == ab)|base.B2i32(q == ab) != 0 {
		goto n
	}
	k = g
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	ac = t
	ad = e
	ae = k
q:
	aU = m.G1
	if aU != 0 {
		goto r
	}
	af = 1
s:
	D = ac
	E = af
	F = ae
t:
	aV = m.G1
	if aV == 0 {
		goto u
	}
	u = D
	v = E
v:
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(q == 1) != 0 {
		goto w
	}
	G = u
x:
	a0 = m.G1
	if a0 == 0 {
		goto y
	}
	ak = F
z:
	l = G
	n = v
	h = ak
a:
	a2 = m.G1
	if a2 == 0 {
		goto A
	}
	al = l
	am = n
	an = h
B:
	a3 = m.G1
	if a3 == 0 {
		goto C
	}
	H = c
D:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(q == 2) != 0 {
		goto E
	}
F:
	a7 = m.G1
	if a7 == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 16
	as = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(as)))
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	au = *(*int32)(unsafe.Add(a, uint32(p)+4))
	av = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(p)+12))
	O = at
	P = au
	Q = av
	x = aw
	goto e
c:
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = N
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc + 4
	bd = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(w))) = I
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = L
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg + 16
	m.StepsLeft = b
	return 0
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	q = aD
	goto g
h:
	aF = m.G0
	y = aF - 32
	m.G0 = y
	R = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = R
	aG = *(*int32)(unsafe.Add(a, uint32(R+8)))
	r = 0
	z = *(*int32)(unsafe.Add(a, uint32(aG+16)))
	S = *(*int32)(unsafe.Add(a, uint32(z)))
	A = S & 2147418113
	if A == 858980353 {
		i = r
		goto b
	}
	if A == 1145307137 {
		i = r
		goto b
	}
	if S&2 == 0 {
		goto H
	}
	V = z
	C = A
I:
	if C == 858980353 {
		i = r
		goto b
	}
	if C == 1145307137 {
		i = r
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(V-4)))
	i = aI
b:
	d = i
	c = y
	s = base.B2i32(i == 0)
	goto i
H:
	T = z
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(T-4)))
	B = aH & -4
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if U&2 == 0 {
		T = B
		goto J
	}
	V = B
	C = U & 2147418113
	goto I
j:
	if s != 0 {
		al = d
		am = s
		an = x
		goto B
	}
	W = d & 3
	j = 0
	g = -1
	X = W - 1
	Y = W
	goto k
l:
	switch X {
	case 0:
		D = d
		E = j
		F = g
		goto t
	default:
	case 2:
		ac = d
		ad = j
		ae = g
		goto q
	}
	if d&255 == 14 {
		l = d
		n = j
		h = g
		goto a
	}
	if Y == 0 {
		goto K
	}
L:
	aM = 3
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(aM)
	Z = d + 20
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(d+16))))
	if aN&1 == 0 {
		goto M
	}
	aa = Z
N:
	t = c + 28
	e = aa
	goto m
K:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL&31 == 20 {
		l = d
		n = j
		h = g
		goto a
	}
	goto L
M:
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aO
	goto N
n:
	m.StepsLeft = b - 1
	aQ = Fn8000(m, e, t)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		I = t
		J = c
		K = e
		L = g
		N = 0
		goto c
	}
	k = aQ
	goto o
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if aT&2 != 0 {
		goto O
	}
	if o != -1 {
		l = o
		n = e
		h = k
		goto a
	}
P:
	l = o
	n = e
	h = k ^ -1
	goto a
O:
	if o != k {
		goto P
	}
	l = o
	n = e
	h = k
	goto a
r:
	af = ad
	goto s
u:
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(E)
	ag = D & -4
	bh = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bh
	aW = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aW
	u = c + 12
	v = c + 28
	goto v
w:
	m.StepsLeft = b - 1
	aY = Fn8000(m, u, v)
	a = m.M
	b = m.StepsLeft
	ah = 1
	aZ = m.G1
	if aZ == ah {
		I = u
		J = c
		K = v
		L = F
		N = ah
		goto c
	}
	G = aY
	goto x
y:
	ai = -1
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if a1 == ai {
		goto Q
	}
	aj = 0
R:
	ak = aj ^ G
	goto z
Q:
	aj = ai
	goto R
A:
	m.G0 = c + 32
	m.StepsLeft = b
	return h
C:
	a4 = *(*int32)(unsafe.Add(a, _consts[7]))
	H = a4
	goto D
E:
	m.StepsLeft = b - 1
	Fn4979(m, H, 25235016, 0)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		I = al
		J = H
		K = am
		L = an
		N = 2
		goto c
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, aP, aQ, aR, aS, aT, n, aU, aV, aW, aX, aY, f, E, F, ac int32
	var ad, aZ, a0, a1, a2, a3, a4, a5, o, a6, a7, c, ae, s, a8, af int32
	var a9, G, ba, ag, ah, ai, aj, bb, t, ak, al, H, am, an, bc, ao int32
	var I, ap, bd, be, bf, bg, bh, aq, bi, J, u, p, bj, K, L, q int32
	var h, bk, ar, bl, bm, N, bn, bo, O, bp, as, at, au, g, av, i int32
	var aw, bq, j, ax, br, bs, ay, az, bt, k, d, bu, aA, bv, aB, bw int32
	var bx, by, P, bz, bA, bB, bC, bD, Q, bE, bF, bG, e, R, aC, bH int32
	var bI, bJ, bK, bL, bM, bN, S, bO, bP, bQ, bR, v, bS, T, aD, bT int32
	var w, U, V, l, bU, aE, bV, bW, W, bX, bY, aF, bZ, X, Y, aG int32
	var aH, aI, Z, aa, b0, b1, aJ, b2, aK, aL, aM, b3, b4, b5, b6, b7 int32
	var b8, ab, b9, ca, cb, cc, cd, ce, cf, x, cg, aN, aO, ch, y, z int32
	var A, B, C, ci, cj, ck, cl, cm, cn, r, co, cp, cq int32
	_ = b1
	D = 0
	aP = m.G1
	if aP == 2 {
		goto l
	}
	f = l0
	E = l1
	F = l3
	ac = D
	ad = D
m:
	aZ = m.G1
	if aZ == 2 {
		goto n
	}
	o = D
o:
	a6 = m.G1
	if a6 == 0 {
		goto p
	}
	K = E
	L = F
	q = ac
	h = ad
q:
	bk = m.G1
	ar = 0
	if base.B2i32(bk == ar)|base.B2i32(o == ar) != 0 {
		goto r
	}
	N = f
s:
	bn = m.G1
	if bn == 0 {
		goto t
	}
	O = N
u:
	bp = m.G1
	if bp == 0 {
		goto v
	}
	at = O
	au = L
w:
	g = at
	av = K
	i = au
	aw = q
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = m.G1
	if bq == 0 {
		goto y
	}
	k = av
	d = aw
z:
	bu = m.G1
	if k != 0 {
		goto A
	}
	aA = 1
B:
	if aA != 0 {
		goto C
	}
D:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(o == 2) != 0 {
		goto E
	}
f:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(o == 3) != 0 {
		goto F
	}
G:
	cf = m.G1
	if cf == 0 {
		goto H
	}
	x = d
d:
	cg = m.G1
	if cg != 0 {
		goto I
	}
	aN = 0
J:
	aO = aN
K:
	ch = m.G1
	if ch == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 20
	aT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	f = aU
	E = aV
	F = aW
	ac = aY
	ad = aX
	goto m
b:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = C
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(r))) = y
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = B
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	m.StepsLeft = b
	return 0
n:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	o = a5
	goto o
p:
	a7 = m.G0
	c = a7 - 32
	m.G0 = c
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(ae)
	s = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3948
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	a8 = base.B2i32(f == s)
	if f == s {
		u = a8
		p = s
		goto e
	}
	af = f & 3
	if af != 0 {
		u = af
		p = 0
		goto e
	}
	a9 = m.G0
	G = a9 - 16
	m.G0 = G
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = *(*int32)(unsafe.Add(a, _consts[52]))
	if ag != 0 {
		t = ag
		goto g
	}
	m.StepsLeft = b - 1
	ah = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ah
	ai = 0
	aj = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	if aj == ai {
		t = ai
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	t = bb
g:
	ak = *(*int32)(unsafe.Add(a, uint32(ba+44)))
	m.G0 = G + 16
	al = base.B2i32(base.B2i32(ak == t) == 0)
	if base.B2i32(ak == t) == 0 {
		u = al
		p = 0
		goto e
	}
	H = 0
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	an = am + 584
	bc = *(*int32)(unsafe.Add(a, uint32(an)))
	if bc == H {
		J = H
		goto h
	}
	ao = 0
	I = ao
	ap = ao
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if bd == 0 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(am+580)))
	bf = *(*int32)(unsafe.Add(a, uint32(be+I)))
	bg = *(*int32)(unsafe.Add(a, uint32(f&-65536)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+36)))
	if bf == bh {
		goto i
	}
	aq = ap + 1
	bi = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(aq) < uint32(bi) {
		I = I + 12
		ap = aq
		goto M
	}
	J = H
h:
	u = al
	p = J
e:
	bj = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+30)) = uint16(bj)
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(p)
	K = u
	L = p
	q = ae
	h = c
	goto q
N:
	J = 1
	goto h
i:
	goto N
r:
	m.StepsLeft = b - 1
	bl = Fn8304(m, f, h)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		y = f
		z = K
		A = L
		B = q
		C = 0
		goto b
	}
	N = bl
	goto s
t:
	if N != 0 {
		aO = q
		goto K
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)+8))
	O = base.B2i32(bo == 0)
	goto u
v:
	if O != 0 {
		x = q
		goto d
	}
	as = 0
	at = as
	au = as
	goto w
y:
	j = *(*int32)(unsafe.Add(a, uint32(h)+24))
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if ax&8192 == 0 {
		goto O
	}
	if uint32(int32(uint32(ax)>>15)&127) <= uint32(g) {
		x = j
		goto d
	}
	ay = j + 12
P:
	az = *(*int32)(unsafe.Add(a, uint32(ay+i)))
	bt = *(*int32)(unsafe.Add(a, uint32(az)))
	k = base.B2i32(bt&31 != 7)
	d = az
	goto z
O:
	br = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if br <= g {
		x = j
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(j+20)))
	ay = bs
	goto P
A:
	aA = bu
	goto B
C:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(o == 1) != 0 {
		goto Q
	}
R:
	bx = m.G1
	if bx == 0 {
		goto f
	}
	goto D
Q:
	m.StepsLeft = b - 1
	Fn3900(m, d)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bw = m.G1
	if bw == aB {
		y = g
		z = k
		A = i
		B = d
		C = aB
		goto b
	}
	goto R
E:
	P = 0
	bz = m.G1
	if bz == 2 {
		goto S
	}
	e = d
	R = P
	aC = P
T:
	bH = m.G1
	if bH == 2 {
		goto U
	}
	S = P
V:
	bO = m.G1
	if bO == 0 {
		goto W
	}
	v = aC
X:
	bS = m.G1
	if bS == 0 {
		goto Y
	}
	V = R
	l = v
Z:
	bU = m.G1
	aE = 0
	if base.B2i32(bU == aE)|base.B2i32(S == aE) != 0 {
		goto aa
	}
	W = V
ab:
	bX = m.G1
	if bX == 0 {
		goto ac
	}
	aH = W
	aI = l
ad:
	Z = aH
	aa = aI
j:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(S == 1) != 0 {
		goto ae
	}
a:
	cc = m.G1
	if cc == 1 {
		y = g
		z = k
		A = i
		B = d
		C = 2
		goto b
	}
	goto f
S:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 12
	bD = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(Q)))
	bF = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	e = bE
	R = bG
	aC = bF
	goto T
k:
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = aM
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 4
	b8 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = e
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aK
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + 12
	goto a
U:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	S = bN
	goto V
W:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if bP&31 != 1 {
		goto a
	}
	bQ = *(*int32)(unsafe.Add(a, _consts[52]))
	if bQ != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bR = Fn5581(m, e)
	a = m.M
	b = m.StepsLeft
	v = base.B2i32(bR == 0)
	goto X
Y:
	if v != 0 {
		Z = R
		aa = v
		goto j
	}
	if e == 0 {
		goto c
	}
	if e&3 != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if T&31 != 26 {
		goto c
	}
	if T&127002 == 53274 {
		goto c
	}
	if T&131072 != 0 {
		goto af
	}
	aD = 1610612736
ag:
	w = aD
ah:
	U = w & 335544320
	if U != 0 {
		Z = U
		aa = w
		goto j
	}
	V = U
	l = w
	goto Z
c:
	bT = *(*int32)(unsafe.Add(a, uint32(e+8)))
	w = bT
	goto ah
af:
	aD = 1879048193
	goto ag
aa:
	m.StepsLeft = b - 1
	bV = Fn9236(m, l)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		aK = V
		aL = l
		aM = 0
		goto k
	}
	W = bV
	goto ab
ac:
	if W&67108864 != 0 {
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, _consts[70]))
	aF = bY + l&524287*20
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(aF+16))))
	X = int32(uint32(l)>>19) & 255
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(aF+17))))
	if uint32(Y) < uint32(X) {
		goto ai
	}
	aG = Y
aj:
	if uint32(aG) <= uint32(bZ) {
		goto a
	}
	aH = Y
	aI = X
	goto ad
ai:
	aG = X
	goto aj
ae:
	m.StepsLeft = b - 1
	b1 = Fn5566(m, e)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	b2 = m.G1
	if b2 == aJ {
		aK = Z
		aL = aa
		aM = aJ
		goto k
	}
	goto a
F:
	m.StepsLeft = b - 1
	Fn8255(m, d)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		y = g
		z = k
		A = i
		B = d
		C = 3
		goto b
	}
	goto G
H:
	g = g + 1
	av = k
	i = i + 4
	aw = d
	goto x
I:
	aN = x
	goto J
L:
	m.G0 = h + 32
	m.StepsLeft = b
	return aO
}
func Fn8692(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aG, aH, aI, aJ, aK, f, aL, aM, aN, aO, aP, aQ, I, J, Z int32
	var u, K, v, aR, aS, aT, aU, aV, aW, aX, g, aY, aZ, i, w, c int32
	var a0, aa, L, a1, a2, a3, a4, a5, ab, a6, a7, x, ac, a8, a9, ba int32
	var bb, bc, bd, be, ad, bf, ae, d, af, bg, bh, bi, ag, bj, bk, N int32
	var bl, ah, bm, bn, bo, bp, bq, br, bs, ai, bt, bu, bv, aj, bw, ak int32
	var bx, y, al, by, bz, O, bA, z, j, k, bB, am, bC, bD, bE, bF int32
	var bG, an, bH, bI, A, ao, bJ, P, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var ap, bS, bT, Q, bU, aq, bV, bW, R, bX, bY, bZ, b0, b1, b2, ar int32
	var b3, b4, b5, as, at, b6, B, b7, l, n, b8, b9, ca, S, cb, au int32
	var T, U, cc, C, av, cd, ce, cf, aw, D, E, F, cg, ax, ch, ci int32
	var cj, ck, cl, ay, cm, cn, G, az, co, V, cp, cq, cr, cs, ct, cu int32
	var cv, cw, aA, cx, cy, W, cz, aB, cA, cB, X, cC, cD, cE, cF, cG int32
	var cH, aC, cI, cJ, cK, aD, cL, H, cM, Y, cN, cO, cP, aE, aF, cQ int32
	var o, p, q, r, s, t, cR, cS, cT, cU, cV, cW, h, cX, cY, cZ int32
	e = 0
	aG = m.G1
	if aG == 2 {
		goto h
	}
	I = l0
	J = e
	Z = e
	u = e
	K = e
	v = e
i:
	aR = m.G1
	if aR == 2 {
		goto j
	}
	g = e
k:
	aY = m.G1
	if aY == 0 {
		goto l
	}
	w = I
	c = Z
m:
	a0 = m.G1
	aa = 0
	if base.B2i32(a0 == aa)|base.B2i32(g == aa) != 0 {
		goto n
	}
	ak = w
o:
	bx = m.G1
	if bx == 0 {
		goto p
	}
	z = ak
	j = J
	k = K
q:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 1) != 0 {
		goto r
	}
	B = z
s:
	b7 = m.G1
	if b7 == 0 {
		goto t
	}
	l = u
	n = v
u:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 2) != 0 {
		goto v
	}
	S = j
w:
	cb = m.G1
	if cb == 0 {
		goto x
	}
	T = B
	U = S
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	D = T
	E = U
	F = k
A:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 3) != 0 {
		goto B
	}
	H = D
C:
	cM = m.G1
	if cM != 0 {
		goto D
	}
	Y = c + 16
E:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(g == 4) != 0 {
		goto F
	}
	aE = H
G:
	aF = aE
H:
	cQ = m.G1
	if cQ == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 24
	aK = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	I = aL
	J = aP
	Z = aQ
	u = aM
	K = aN
	v = aO
	goto i
a:
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = t
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 4
	cW = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cW)))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = s
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 24
	m.StepsLeft = b
	return 0
j:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	g = aX
	goto k
l:
	aZ = m.G0
	i = aZ - 128
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+124)) = I
	base.MemoryFill(m, i+16, int32(0), int32(90))
	w = i + 124
	c = i
	goto m
n:
	L = 0
	a1 = m.G1
	if a1 == 2 {
		goto J
	}
	x = w
	ac = L
K:
	a8 = m.G1
	if a8 == 2 {
		goto L
	}
	ad = L
M:
	bf = m.G1
	if bf == 0 {
		goto N
	}
	d = ac
	af = L
O:
	bg = m.G1
	if bg == 0 {
		goto P
	}
Q:
	bi = m.G1
	ag = 0
	if base.B2i32(bi == ag)|base.B2i32(ad == ag) != 0 {
		goto R
	}
	N = d
S:
	bl = m.G1
	if bl == 0 {
		goto T
	}
U:
	ah = N
V:
	bm = m.G1
	if bm == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bw = m.G1
	if bw == 1 {
		o = w
		p = J
		q = u
		r = K
		s = v
		t = 0
		goto a
	}
	ak = aj
	goto o
J:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 8
	a5 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a5)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	x = a6
	ac = a7
	goto K
X:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = 0
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = x
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = d
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 8
	aj = 0
	goto b
L:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	ad = be
	goto M
N:
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	d = ae
	af = base.B2i32(ae == 0)
	goto O
P:
	if af != 0 {
		goto c
	}
	if d&3 != 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if bh&31 == 5 {
		ah = d
		goto V
	}
c:
	goto Q
R:
	m.StepsLeft = b - 1
	bj = Fn7561(m, d, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto X
	}
	N = bj
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(x))) = N
	goto U
W:
	aj = ah
	goto b
p:
	y = *(*int32)(unsafe.Add(a, uint32(c)+124))
	al = y + 16
	by = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	if by&32 != 0 {
		goto Y
	}
	O = al
Z:
	bA = *(*int32)(unsafe.Add(a, uint32(y+12)))
	z = y
	j = O
	k = O + bA
	goto q
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(al)))
	O = bz
	goto Z
r:
	am = 0
	bC = m.G1
	if bC == 2 {
		goto aa
	}
	A = z
	ao = am
ab:
	bJ = m.G1
	if bJ != 0 {
		goto ac
	}
	P = 0
ad:
	bK = m.G1
	bL = m.G1
	if bL == 2 {
		goto ae
	}
	ap = am
af:
	if base.B2i32(bK == 0)|base.B2i32(ap == 0) != 0 {
		goto ag
	}
	Q = A
ah:
	bU = m.G1
	if bU == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = 1
	b6 = m.G1
	if b6 == at {
		o = z
		p = j
		q = u
		r = k
		s = v
		t = at
		goto a
	}
	B = as
	goto s
aj:
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = 0
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 4
	b2 = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = A
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = P
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 + 8
	as = 0
	goto d
aa:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 8
	bG = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(an)))
	bI = *(*int32)(unsafe.Add(a, uint32(an)+4))
	A = bH
	ao = bI
	goto ab
ac:
	P = ao
	goto ad
ae:
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO - 4
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	ap = bR
	goto af
ag:
	m.StepsLeft = b - 1
	bS = Fn4504(m, A)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		goto aj
	}
	Q = bS
	goto ah
ai:
	if Q < 0 {
		R = P
		goto e
	}
	aq = Q & 16777215
	bV = *(*int32)(unsafe.Add(a, _consts[18]))
	if bV <= aq {
		R = 0
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aq<<4)+uint32(_consts[19])))
	R = bW
e:
	as = R
	goto d
t:
	l = c + 120
	n = c + 16
	goto u
v:
	m.StepsLeft = b - 1
	b9 = Fn8670(m, j, k, B, l, n, 0)
	a = m.M
	b = m.StepsLeft
	ca = m.G1
	if ca == 1 {
		o = B
		p = j
		q = l
		r = k
		s = n
		t = 2
		goto a
	}
	S = b9
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 124
	au = 2
	T = au
	U = base.B2i32(S != au)
	goto y
z:
	if U != 0 {
		aF = T
		goto H
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+124))
	av = C + 16
	cd = *(*int32)(unsafe.Add(a, uint32(C+12)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	if ce&32 != 0 {
		goto ak
	}
	aw = av
al:
	D = C
	E = aw
	F = cd
	goto A
ak:
	cf = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = cf
	goto al
B:
	ax = 0
	ch = m.G1
	if ch == 2 {
		goto am
	}
	G = D
	az = ax
an:
	co = m.G1
	if co != 0 {
		goto ao
	}
	V = 0
ap:
	cp = m.G1
	cq = m.G1
	if cq == 2 {
		goto aq
	}
	aA = ax
ar:
	if base.B2i32(cp == 0)|base.B2i32(aA == 0) != 0 {
		goto as
	}
	W = G
at:
	cz = m.G1
	if cz == 0 {
		goto au
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cL = m.G1
	if cL == 1 {
		o = D
		p = E
		q = l
		r = F
		s = n
		t = 3
		goto a
	}
	H = aD
	goto C
av:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = G
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = V
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 8
	aD = 0
	goto f
am:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 8
	cl = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(ay)))
	cn = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	G = cm
	az = cn
	goto an
ao:
	V = az
	goto ap
aq:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	aA = cw
	goto ar
as:
	m.StepsLeft = b - 1
	cx = Fn4504(m, G)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		goto av
	}
	W = cx
	goto at
au:
	if W < 0 {
		X = V
		goto g
	}
	aB = W & 16777215
	cA = *(*int32)(unsafe.Add(a, _consts[18]))
	if cA <= aB {
		X = 0
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aB<<4)+uint32(_consts[19])))
	X = cB
g:
	aD = X
	goto f
D:
	Y = l
	goto E
F:
	m.StepsLeft = b - 1
	cO = Fn8693(m, E, F, H, 0, Y)
	a = m.M
	b = m.StepsLeft
	cP = m.G1
	if cP == 1 {
		o = H
		p = E
		q = Y
		r = F
		s = n
		t = 4
		goto a
	}
	aE = cO
	goto G
I:
	m.G0 = c + 128
	m.StepsLeft = b
	return aF
}
func Fn8772(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, ae, af, ag, ah, ai, i, aj, ak, al, am, an, d, c, F, G int32
	var H, ao, ap, aq, ar, as, at, au, j, av, v, w, aw, f, ax, ay int32
	var az, I, aA, aB, o, h, g, aC, J, aD, aE, p, aF, aG, x, aH int32
	var aI, K, aJ, k, aK, aL, aM, y, aN, aO, aP, L, aQ, N, q, aR int32
	var aS, O, aT, P, aU, Q, aV, R, r, z, A, S, aW, aX, T, B int32
	var U, V, aY, W, aZ, X, C, D, Y, a0, a1, Z, E, aa, ab, ac int32
	var ad, e, a2, s, t, u, a3, a4, a5, a6, a7, a8, l, a9, ba, bb int32
	n = 0
	ae = m.G1
	if ae == 2 {
		goto c
	}
	d = l0
	c = l1
	F = n
	G = n
	H = n
d:
	ao = m.G1
	if ao == 2 {
		goto e
	}
	j = n
f:
	av = m.G1
	if av == 0 {
		goto g
	}
	v = F
	w = H
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	o = v
	h = G
	g = w
j:
	aC = m.G1
	J = 0
	if base.B2i32(aC == J)|base.B2i32(j == J) != 0 {
		goto k
	}
	p = o
l:
	aF = m.G1
	if aF == 0 {
		goto m
	}
	x = p
n:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(j == 1) != 0 {
		goto o
	}
	k = x
p:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(j == 2) != 0 {
		goto q
	}
	y = h
r:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(j == 3) != 0 {
		goto s
	}
	L = k
t:
	aQ = m.G1
	if aQ == 0 {
		goto u
	}
	ad = g
v:
	e = ad
a:
	a2 = m.G1
	if a2 == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	al = *(*int32)(unsafe.Add(a, uint32(i)+12))
	am = *(*int32)(unsafe.Add(a, uint32(i)+16))
	an = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = aj
	c = an
	F = ak
	G = al
	H = am
	goto d
b:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = u
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = g
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 20
	m.StepsLeft = b
	return 0
e:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	j = au
	goto f
g:
	v = base.B2i32(d == c)
	w = 6
	goto h
i:
	if v != 0 {
		e = w
		goto a
	}
	f = 0
	if c == f {
		e = f
		goto a
	}
	if c&3 != 0 {
		e = f
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax&31 != 13 {
		e = f
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if ay == 0 {
		e = f
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if az == 0 {
		e = f
		goto a
	}
	I = 12
	aA = *(*int32)(unsafe.Add(a, uint32(c+I)))
	aB = *(*int32)(unsafe.Add(a, uint32(d+I)))
	o = aB
	h = aA
	g = f
	goto j
k:
	m.StepsLeft = b - 1
	aD = Fn9556(m, o, h)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		s = o
		t = h
		u = 0
		goto b
	}
	p = aD
	goto l
m:
	aG = base.B2i32(p == 0)
	if p == 0 {
		e = g
		goto a
	}
	x = aG
	goto n
o:
	m.StepsLeft = b - 1
	aI = Fn8751(m, d)
	a = m.M
	b = m.StepsLeft
	K = 1
	aJ = m.G1
	if aJ == K {
		s = x
		t = h
		u = K
		goto b
	}
	k = aI
	goto p
q:
	m.StepsLeft = b - 1
	aL = Fn8751(m, c)
	a = m.M
	b = m.StepsLeft
	aM = m.G1
	if aM == 1 {
		s = k
		t = h
		u = 2
		goto b
	}
	y = aL
	goto r
s:
	m.StepsLeft = b - 1
	aO = Fn8708(m, k, y)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		s = k
		t = y
		u = 3
		goto b
	}
	L = aO
	goto t
u:
	if L == 0 {
		e = g
		goto a
	}
	N = 28
	q = *(*int32)(unsafe.Add(a, uint32(d+N)))
	aR = *(*int32)(unsafe.Add(a, uint32(c+N)))
	if q != aR {
		e = g
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	O = aS & 8192
	if O != 0 {
		goto x
	}
	P = d + 36
y:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = aU & 8192
	if Q != 0 {
		goto z
	}
	R = c + 36
A:
	r = q << 2
	if r != 0 {
		goto B
	}
C:
	V = 0
D:
	if V != 0 {
		e = g
		goto a
	}
	if O != 0 {
		goto E
	}
	W = q<<2 + d + 36
F:
	if Q != 0 {
		goto G
	}
	X = c + q<<2 + 36
H:
	if r != 0 {
		goto I
	}
J:
	ab = 0
K:
	if ab != 0 {
		goto L
	}
	ac = 6
M:
	ad = ac
	goto v
x:
	aT = *(*int32)(unsafe.Add(a, uint32(d+44)))
	P = aT
	goto y
z:
	aV = *(*int32)(unsafe.Add(a, uint32(c+44)))
	R = aV
	goto A
B:
	z = P
	A = R
	S = r
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	T = aW - aX
	if T != 0 {
		V = T
		goto D
	}
	B = 1
	U = S - B
	if U != 0 {
		z = z + B
		A = A + B
		S = U
		goto N
	}
	goto C
E:
	aY = *(*int32)(unsafe.Add(a, uint32(d+48)))
	W = aY
	goto F
G:
	aZ = *(*int32)(unsafe.Add(a, uint32(c+48)))
	X = aZ
	goto H
I:
	C = W
	D = X
	Y = r
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	Z = a0 - a1
	if Z != 0 {
		ab = Z
		goto K
	}
	E = 1
	aa = Y - E
	if aa != 0 {
		C = C + E
		D = D + E
		Y = aa
		goto O
	}
	goto J
L:
	ac = 0
	goto M
w:
	m.StepsLeft = b
	return e
}
func Fn9033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aw, ax, ay, az, aA, d, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var c, K, u, L, ab, ac, N, g, h, aK, aL, aM, aN, aO, aP, aQ int32
	var l, aR, ad, O, P, n, aS, ae, i, aT, aU, aV, aW, aX, o, aY int32
	var aZ, a0, a1, a2, Q, R, p, af, ag, a3, a4, a5, a6, a7, a8, a9 int32
	var S, ba, bb, T, ah, bc, U, ai, v, bd, be, w, bf, aj, ak, bg int32
	var bh, V, bi, bj, bk, bl, W, bm, bn, al, bo, am, bp, an, ao, ap int32
	var bq, br, bs, bt, bu, bv, q, bw, bx, by, aq, bz, j, bA, k, bB int32
	var bC, ar, as, X, r, s, bD, x, Y, Z, bE, at, bF, bG, au, bH int32
	var av, bI, y, bJ, z, A, bK, bL, bM, aa, bN, t, B, C, D, bO int32
	var bP, bQ, E, F, G, H, I, J, bR, bS, bT, bU, bV, bW, e, bX int32
	var bY, bZ int32
	f = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	c = l0
	K = l1
	u = l2
	L = l3
	ab = f
	ac = f
	N = f
	g = f
	h = f
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	l = f
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	P = ab
	n = ac
j:
	aS = m.G1
	ae = 0
	if base.B2i32(aS == ae)|base.B2i32(l == ae) != 0 {
		goto k
	}
	j = N
l:
	bA = m.G1
	if bA != 0 {
		goto m
	}
	k = base.B2i32(c == 0)
n:
	bB = m.G1
	if bB == 0 {
		goto o
	}
	X = k
	r = g
	s = h
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	Z = X
r:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	bG = m.G1
	if bG == 0 {
		goto u
	}
	au = Z
v:
	bH = m.G1
	if bH == 0 {
		goto w
	}
	z = c
	A = au
x:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	aa = z
z:
	bN = m.G1
	if bN == 0 {
		goto A
	}
	t = aa
	B = A
	C = r
	D = s
b:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(l == 3) != 0 {
		goto B
	}
C:
	bQ = m.G1
	if bQ == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 36
	aA = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aB
	K = aJ
	u = aC
	L = aD
	ab = aE
	ac = aF
	N = aG
	g = aH
	h = aI
	goto f
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = J
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 36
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
	l = aQ
	goto h
i:
	ad = m.G0
	O = ad - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = c
	P = ad
	n = O
	goto j
k:
	i = 0
	aT = m.G1
	if aT == 2 {
		goto E
	}
	Q = i
	R = i
	p = 27861308
	af = i
	ag = i
F:
	a3 = m.G1
	if a3 == 2 {
		goto G
	}
	S = i
H:
	ba = m.G1
	if ba == 0 {
		goto I
	}
	U = af
	ai = i
	v = ag
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	w = Q
L:
	bf = m.G1
	aj = 0
	if base.B2i32(bf == aj)|base.B2i32(S == aj) != 0 {
		goto M
	}
N:
	bh = m.G1
	if bh == 0 {
		goto O
	}
	V = w
P:
	bi = m.G1
	if bi == 0 {
		goto Q
	}
	W = v
R:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(S == 1) != 0 {
		goto S
	}
	am = p
T:
	bp = m.G1
	if bp == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bz = m.G1
	if bz == 1 {
		E = c
		F = P
		G = N
		H = g
		I = h
		J = 0
		goto a
	}
	j = aq
	goto l
E:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Q = aY
	R = aZ
	p = a0
	af = a2
	ag = a1
	goto F
d:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ap
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = U
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
	aq = 0
	goto c
G:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	S = a9
	goto H
I:
	bb = m.G0
	T = bb - 16
	m.G0 = T
	m.StepsLeft = b - 1
	ah = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ah
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(p+60))))
	U = T
	ai = base.B2i32(bc&2 == 0)
	v = ah
	goto J
K:
	if ai != 0 {
		V = Q
		goto P
	}
	be = *(*int32)(unsafe.Add(a, _consts[14]))
	w = be
	goto L
M:
	ak = 0
	m.StepsLeft = b - 1
	Fn4979(m, w, 25299769, ak)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		an = w
		ao = v
		ap = ak
		goto d
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(v+28)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+328)))
	W = bl
	goto R
S:
	m.StepsLeft = b - 1
	bn = Fn5550(m, W, V, 0, R, p, 24)
	a = m.M
	b = m.StepsLeft
	al = 1
	bo = m.G1
	if bo == al {
		an = V
		ao = W
		ap = al
		goto d
	}
	am = bn
	goto T
U:
	m.G0 = U + 16
	aq = am
	goto c
m:
	k = P
	goto n
o:
	if k != 0 {
		t = c
		B = k
		C = g
		D = h
		goto b
	}
	if c&3 != 0 {
		t = c
		B = k
		C = g
		D = h
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if bC&31 != 12 {
		t = c
		B = k
		C = g
		D = h
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	as = ar & -2
	X = as
	r = ar
	s = as
	goto p
q:
	x = X
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 27861244 {
		au = x
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if Y != 0 {
		x = Y
		goto V
	}
	Z = Y
	goto r
s:
	m.StepsLeft = b - 1
	Fn5019(m, s, 27861244)
	a = m.M
	b = m.StepsLeft
	at = 1
	bF = m.G1
	if bF == at {
		E = c
		F = Z
		G = j
		H = r
		I = s
		J = at
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	av = c + 20
	if r&1 == 0 {
		goto W
	}
	y = av
X:
	*(*int32)(unsafe.Add(a, uint32(y+8))) = u
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 1
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	z = bJ
	A = j + 20
	goto x
W:
	bI = *(*int32)(unsafe.Add(a, uint32(av)))
	y = bI
	goto X
y:
	m.StepsLeft = b - 1
	bL = Fn9035(m, z, 4251, K, u, L)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		E = z
		F = A
		G = j
		H = r
		I = s
		J = 2
		goto a
	}
	aa = bL
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(A))) = aa
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	m.G0 = n + 16
	m.StepsLeft = b
	return j
B:
	m.StepsLeft = b - 1
	Fn5020(m, t, 25217089)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		E = t
		F = B
		G = j
		H = C
		I = D
		J = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aw, ax, ay, az, aA, d, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var c, K, u, L, ab, ac, N, g, h, aK, aL, aM, aN, aO, aP, aQ int32
	var l, aR, ad, O, P, n, aS, ae, i, aT, aU, aV, aW, aX, o, aY int32
	var aZ, a0, a1, a2, Q, R, p, af, ag, a3, a4, a5, a6, a7, a8, a9 int32
	var S, ba, bb, T, ah, bc, U, ai, v, bd, be, w, bf, aj, ak, bg int32
	var bh, V, bi, bj, bk, bl, W, bm, bn, al, bo, am, bp, an, ao, ap int32
	var bq, br, bs, bt, bu, bv, q, bw, bx, by, aq, bz, j, bA, k, bB int32
	var bC, ar, as, X, r, s, bD, x, Y, Z, bE, at, bF, bG, au, bH int32
	var av, bI, y, bJ, z, A, bK, bL, bM, aa, bN, t, B, C, D, bO int32
	var bP, bQ, E, F, G, H, I, J, bR, bS, bT, bU, bV, bW, e, bX int32
	var bY, bZ int32
	f = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	c = l0
	K = l1
	u = l2
	L = l3
	ab = f
	ac = f
	N = f
	g = f
	h = f
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	l = f
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	P = ab
	n = ac
j:
	aS = m.G1
	ae = 0
	if base.B2i32(aS == ae)|base.B2i32(l == ae) != 0 {
		goto k
	}
	j = N
l:
	bA = m.G1
	if bA != 0 {
		goto m
	}
	k = base.B2i32(c == 0)
n:
	bB = m.G1
	if bB == 0 {
		goto o
	}
	X = k
	r = g
	s = h
p:
	bD = m.G1
	if bD == 0 {
		goto q
	}
	Z = X
r:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	bG = m.G1
	if bG == 0 {
		goto u
	}
	au = Z
v:
	bH = m.G1
	if bH == 0 {
		goto w
	}
	z = c
	A = au
x:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(l == 2) != 0 {
		goto y
	}
	aa = z
z:
	bN = m.G1
	if bN == 0 {
		goto A
	}
	t = aa
	B = A
	C = r
	D = s
b:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(l == 3) != 0 {
		goto B
	}
C:
	bQ = m.G1
	if bQ == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 36
	aA = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = aB
	K = aJ
	u = aC
	L = aD
	ab = aE
	ac = aF
	N = aG
	g = aH
	h = aI
	goto f
a:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = J
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = I
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 36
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
	l = aQ
	goto h
i:
	ad = m.G0
	O = ad - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = c
	P = ad
	n = O
	goto j
k:
	i = 0
	aT = m.G1
	if aT == 2 {
		goto E
	}
	Q = i
	R = i
	p = 27861308
	af = i
	ag = i
F:
	a3 = m.G1
	if a3 == 2 {
		goto G
	}
	S = i
H:
	ba = m.G1
	if ba == 0 {
		goto I
	}
	U = af
	ai = i
	v = ag
J:
	bd = m.G1
	if bd == 0 {
		goto K
	}
	w = Q
L:
	bf = m.G1
	aj = 0
	if base.B2i32(bf == aj)|base.B2i32(S == aj) != 0 {
		goto M
	}
N:
	bh = m.G1
	if bh == 0 {
		goto O
	}
	V = w
P:
	bi = m.G1
	if bi == 0 {
		goto Q
	}
	W = v
R:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(S == 1) != 0 {
		goto S
	}
	am = p
T:
	bp = m.G1
	if bp == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bz = m.G1
	if bz == 1 {
		E = c
		F = P
		G = N
		H = g
		I = h
		J = 0
		goto a
	}
	j = aq
	goto l
E:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 20
	aX = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	Q = aY
	R = aZ
	p = a0
	af = a2
	ag = a1
	goto F
d:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = ap
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = U
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 20
	aq = 0
	goto c
G:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 4
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	S = a9
	goto H
I:
	bb = m.G0
	T = bb - 16
	m.G0 = T
	m.StepsLeft = b - 1
	ah = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = ah
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(p+60))))
	U = T
	ai = base.B2i32(bc&2 == 0)
	v = ah
	goto J
K:
	if ai != 0 {
		V = Q
		goto P
	}
	be = *(*int32)(unsafe.Add(a, _consts[14]))
	w = be
	goto L
M:
	ak = 0
	m.StepsLeft = b - 1
	Fn4979(m, w, 25299769, ak)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == 1 {
		an = w
		ao = v
		ap = ak
		goto d
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	bj = *(*int32)(unsafe.Add(a, uint32(v+28)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+12)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+328)))
	W = bl
	goto R
S:
	m.StepsLeft = b - 1
	bn = Fn5550(m, W, V, 0, R, p, 24)
	a = m.M
	b = m.StepsLeft
	al = 1
	bo = m.G1
	if bo == al {
		an = V
		ao = W
		ap = al
		goto d
	}
	am = bn
	goto T
U:
	m.G0 = U + 16
	aq = am
	goto c
m:
	k = P
	goto n
o:
	if k != 0 {
		t = c
		B = k
		C = g
		D = h
		goto b
	}
	if c&3 != 0 {
		t = c
		B = k
		C = g
		D = h
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if bC&31 != 12 {
		t = c
		B = k
		C = g
		D = h
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+16)))
	as = ar & -2
	X = as
	r = ar
	s = as
	goto p
q:
	x = X
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if x == 27861244 {
		au = x
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(x+52)))
	if Y != 0 {
		x = Y
		goto V
	}
	Z = Y
	goto r
s:
	m.StepsLeft = b - 1
	Fn5019(m, s, 27861244)
	a = m.M
	b = m.StepsLeft
	at = 1
	bF = m.G1
	if bF == at {
		E = c
		F = Z
		G = j
		H = r
		I = s
		J = at
		goto a
	}
	goto t
u:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	av = c + 20
	if r&1 == 0 {
		goto W
	}
	y = av
X:
	*(*int32)(unsafe.Add(a, uint32(y+8))) = u
	*(*int32)(unsafe.Add(a, uint32(y+4))) = 2
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	z = bJ
	A = j + 20
	goto x
W:
	bI = *(*int32)(unsafe.Add(a, uint32(av)))
	y = bI
	goto X
y:
	m.StepsLeft = b - 1
	bL = Fn9035(m, z, 4252, K, u, L)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		E = z
		F = A
		G = j
		H = r
		I = s
		J = 2
		goto a
	}
	aa = bL
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(A))) = aa
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 12
	m.G0 = n + 16
	m.StepsLeft = b
	return j
B:
	m.StepsLeft = b - 1
	Fn5020(m, t, 25217089)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		E = t
		F = B
		G = j
		H = C
		I = D
		J = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9210(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, af, ag, ah, ai, aj, o, ak, al, am, an, ao, p, c, L, N int32
	var d, ap, aq, ar, as, at, au, av, e, aw, O, F, f, y, ax, P int32
	var ay, az, G, aA, g, aB, z, A, q, aC, Q, aD, R, aE, aF, aG int32
	var S, B, aH, T, U, H, r, s, aI, C, I, J, aJ, aK, aL, V int32
	var aM, W, aN, X, D, E, aO, aP, aQ, Y, Z, aa, ab, aR, t, h int32
	var u, v, aS, aT, aU, ac, K, ad, ae, aV, aW, aX, i, j, k, l int32
	var n, aY, aZ, a0, a1, a2, a3, w, a4, a5, a6 int32
	_ = aP
	x = 0
	af = m.G1
	if af == 2 {
		goto c
	}
	p = l0
	c = l1
	L = x
	N = x
	d = x
d:
	ap = m.G1
	if ap == 2 {
		goto e
	}
	e = x
f:
	aw = m.G1
	if aw == 0 {
		goto g
	}
	f = L
	y = N
h:
	ax = m.G1
	P = 0
	if base.B2i32(ax == P)|base.B2i32(e == P) != 0 {
		goto i
	}
	G = p
j:
	aA = m.G1
	if aA != 0 {
		goto k
	}
	g = G & -3
l:
	aB = m.G1
	if aB == 0 {
		goto m
	}
	A = g
	q = f
n:
	aC = m.G1
	if q != 0 {
		goto o
	}
	Q = 1
p:
	if Q != 0 {
		goto q
	}
	B = A
r:
	aH = m.G1
	if aH == 0 {
		goto s
	}
	H = B
	r = q
	s = d
t:
	aI = m.G1
	if aI == 0 {
		goto u
	}
	J = H
v:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
x:
	aL = m.G1
	if aL == 0 {
		goto y
	}
	V = J
z:
	aM = m.G1
	if aM == 0 {
		goto A
	}
	D = V
	E = c
B:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	Y = D
	Z = E
	aa = r
	ab = s
E:
	aR = m.G1
	if aR == 0 {
		goto F
	}
	t = Y
	h = Z
	u = aa
	v = ab
b:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 4) != 0 {
		goto G
	}
H:
	aU = m.G1
	if aU == 0 {
		goto I
	}
	ac = t
	K = h
	ad = u
	ae = v
J:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(e == 5) != 0 {
		goto K
	}
L:
	aX = m.G1
	if aX == 0 {
		goto M
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ag = m.G2
	ah = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ai - 20
	aj = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	an = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = ak
	c = ao
	L = al
	N = am
	d = an
	goto d
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = n
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = l
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 20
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
	e = av
	goto f
g:
	O = m.G0
	F = O - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = p
	f = O
	y = F
	goto h
i:
	m.StepsLeft = b - 1
	ay = Fn10971(m, p)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		i = p
		j = c
		k = f
		l = d
		n = 0
		goto a
	}
	G = ay
	goto j
k:
	g = G
	goto l
m:
	if g != 0 {
		Y = g
		Z = c
		aa = f
		ab = d
		goto E
	}
	if c == 0 {
		t = g
		h = c
		u = f
		v = d
		goto b
	}
	if c&3 != 0 {
		t = g
		h = c
		u = f
		v = d
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z&2048 != 0 {
		t = z
		h = c
		u = f
		v = d
		goto b
	}
	A = z
	q = base.B2i32(z&16415 != 16389)
	goto n
o:
	Q = aC
	goto p
q:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(e == 1) != 0 {
		goto N
	}
O:
	aF = m.G1
	if aF != 0 {
		goto P
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	S = aG
Q:
	B = S
	goto r
N:
	m.StepsLeft = b - 1
	Fn9456(m, c)
	a = m.M
	b = m.StepsLeft
	R = 1
	aE = m.G1
	if aE == R {
		i = A
		j = c
		k = q
		l = d
		n = R
		goto a
	}
	goto O
P:
	S = A
	goto Q
s:
	if B&31 != 12 {
		ac = B
		K = c
		ad = q
		ae = d
		goto J
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = T & -2
	H = U
	r = U
	s = T
	goto t
u:
	C = H
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 27861500 {
		V = C
		goto z
	}
	I = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if I != 0 {
		C = I
		goto R
	}
	J = I
	goto v
w:
	m.StepsLeft = b - 1
	Fn5019(m, r, 27861500)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		i = J
		j = c
		k = r
		l = s
		n = 2
		goto a
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	W = c + 20
	if s&1 != 0 {
		goto S
	}
	aN = *(*int32)(unsafe.Add(a, uint32(W)))
	X = aN
T:
	D = X
	E = y + 12
	goto B
S:
	X = W
	goto T
C:
	m.StepsLeft = b - 1
	aP = Fn9374(m, D, E)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		i = D
		j = E
		k = r
		l = s
		n = 3
		goto a
	}
	goto D
F:
	m.G0 = y + 16
	m.StepsLeft = b
	return 0
G:
	m.StepsLeft = b - 1
	Fn5120(m, h)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		i = t
		j = h
		k = u
		l = v
		n = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn5020(m, K, 25185173)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		i = ac
		j = K
		k = ad
		l = ae
		n = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9392(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ax, ay, az, aA, aB, c, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var j, h, J, q, r, s, t, u, v, aL, aM, aN, aO, aP, aQ, aR int32
	var w, aS, K, aT, aU, x, aV, aW, k, g, aX, L, aY, aZ, y, a0 int32
	var a1, N, O, P, a2, Q, R, z, A, l, B, C, D, S, E, T int32
	var F, U, G, a3, V, W, X, i, n, f, o, a4, Y, a5, a6, Z int32
	var a7, aa, a8, ab, ac, ad, ae, af, a9, H, ba, ag, bb, bc, bd, be int32
	var bf, ah, bg, bh, I, p, bi, bj, bk, bl, bm, bn, bo, ai, bp, bq int32
	var aj, br, ak, bs, bt, bu, bv, bw, bx, by, bz, al, bA, bB, bC, am int32
	var bD, bE, an, ao, bF, ap, aq, ar, as, at, au, av, aw, bG, bH, bI int32
	var bJ, bK, bL, d, bM, bN, bO int32
	e = 0
	ax = m.G1
	if ax == 2 {
		goto c
	}
	j = l0
	h = l1
	J = e
	q = e
	r = e
	s = e
	t = e
	u = e
	v = e
d:
	aL = m.G1
	if aL == 2 {
		goto e
	}
	w = e
f:
	aS = m.G1
	if aS == 0 {
		goto g
	}
	k = j
	g = J
h:
	aX = m.G1
	L = 0
	if base.B2i32(aX == L)|base.B2i32(w == L) != 0 {
		goto i
	}
	y = k
j:
	a0 = m.G1
	if a0 == 0 {
		goto k
	}
	Q = y
	R = q
	z = u
	A = v
l:
	B = Q
	D = R
	E = r
	F = s
	G = t
	l = B
	C = D
	S = E
	T = F
	U = G
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	i = C
	n = S
	f = T
	o = U
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	H = o
q:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(w == 1) != 0 {
		goto r
	}
s:
	bE = m.G1
	if bE == 0 {
		goto t
	}
	an = f
	ao = H
u:
	bF = m.G1
	if bF == 0 {
		goto v
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 36
	aB = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = aC
	h = aK
	J = aD
	q = aE
	r = aF
	s = aG
	t = aH
	u = aI
	v = aJ
	goto d
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = aw
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aq
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ar
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = au
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = av
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 36
	m.StepsLeft = b
	return 0
e:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	w = aR
	goto f
g:
	K = j + 20
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(j+16))))
	if aT&1 == 0 {
		goto w
	}
	x = K
x:
	aV = *(*int32)(unsafe.Add(a, uint32(x+12)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	k = aW
	g = x
	goto h
w:
	aU = *(*int32)(unsafe.Add(a, uint32(K)))
	x = aU
	goto x
i:
	m.StepsLeft = b - 1
	aY = m.T0[k].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		ap = k
		aq = q
		ar = r
		as = s
		at = t
		au = u
		av = v
		aw = 0
		goto a
	}
	y = aY
	goto j
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	N = 2147483647
	O = y & N
	if O != 0 {
		goto y
	}
	P = N
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(g+16)))
	Q = 1
	R = P
	z = a1 - 1
	A = a2
	goto l
y:
	P = O
	goto z
n:
	V = C & z
	W = A + V<<3
	X = *(*int32)(unsafe.Add(a, uint32(W+4)))
	i = W
	n = V
	f = X
	o = base.B2i32(uint32(X) < 2)
	goto o
p:
	if o != 0 {
		ae = f
		af = o
		goto b
	}
	Y = base.B2i32(f == 2)
	if f == 2 {
		goto A
	}
	a5 = base.B2i32(h != f)
	if h != f {
		ae = a5
		af = Y
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a6 < 0 {
		goto B
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = a8 - 1
	ab = 0
	ac = ab
	ad = ab
C:
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	*(*int32)(unsafe.Add(a, uint32(i+4))) = ad
	m.StepsLeft = b
	return h
A:
	H = Y
	goto q
b:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a9 < 0 {
		an = ae
		ao = af
		goto u
	}
	m.StepsLeft = b
	return 0
B:
	Z = g + 8
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a7 + aa
	ac = -2147483648
	ad = aa
	goto C
r:
	ag = 0
	bb = m.G1
	if bb == 2 {
		goto D
	}
	I = 25166944
	p = ag
E:
	bi = m.G1
	if bi == 2 {
		goto F
	}
	ai = ag
G:
	bp = m.G1
	if bp == 0 {
		goto H
	}
I:
	br = m.G1
	ak = 0
	if base.B2i32(br == ak)|base.B2i32(ai == ak) != 0 {
		goto J
	}
K:
	bt = m.G1
	if bt == 0 {
		goto L
	}
M:
	am = 1
	bD = m.G1
	if bD == am {
		ap = l
		aq = i
		ar = n
		as = f
		at = H
		au = z
		av = A
		aw = am
		goto a
	}
	goto s
D:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 8
	bf = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(ah)))
	bh = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	I = bg
	p = bh
	goto E
N:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(al))) = I
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = p
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 8
	goto M
F:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	ai = bo
	goto G
H:
	bq = m.G0
	aj = bq - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = p
	goto I
J:
	m.StepsLeft = b - 1
	Fn5007(m, I, p)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto N
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	B = l + 1
	D = l + n
	E = n
	F = an
	G = ao
	l = B
	C = D
	S = E
	T = F
	U = G
	goto m
}
func Fn9400(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, az, aA, aB, aC, aD, f, aE, aF, aG, aH, aI, aJ, c, J, K int32
	var s, t, u, aK, aL, aM, aN, aO, aP, aQ, v, aR, L, j, d, aS int32
	var aT, w, k, l, n, aU, N, O, o, x, aV, P, y, aW, Q, aX int32
	var aY, p, aZ, R, S, a0, a1, z, T, a2, U, V, W, A, X, a3 int32
	var Y, Z, aa, g, ab, h, ac, ad, ae, a4, B, a5, a6, C, D, E int32
	var F, a7, af, ag, q, r, a8, ah, a9, ba, ai, bb, aj, G, bc, ak int32
	var al, bd, be, H, bf, am, I, bg, an, ao, ap, aq, ar, bh, as, at int32
	var au, av, aw, ax, ay, bi, bj, bk, bl, bm, bn, i, bo, bp, bq int32
	e = 0
	az = m.G1
	if az == 2 {
		goto e
	}
	c = l0
	J = e
	K = e
	s = e
	t = e
	u = e
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	v = e
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	j = J
	d = K
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	w = j
	k = s
	l = t
	n = u
l:
	aU = m.G1
	if aU == 0 {
		goto m
	}
	o = w
	x = d
n:
	aV = m.G1
	if o != 0 {
		goto o
	}
	P = 1
p:
	y = 0
	aW = m.G1
	if base.B2i32(aW == y)|base.B2i32(v == y) != 0 {
		goto q
	}
	Q = y
r:
	if Q != 0 {
		goto s
	}
	p = x
t:
	aZ = m.G1
	if aZ == 0 {
		goto u
	}
	U = c
	V = o
v:
	W = U
	A = V
	X = p
w:
	a3 = m.G1
	if a3 == 0 {
		goto x
	}
	g = W
	ab = A
	h = X
	ac = k
	ad = l
	ae = n
y:
	a4 = m.G1
	if a4 != 0 {
		goto z
	}
	B = base.B2i32(g == 0)
A:
	a5 = m.G1
	if a5 == 0 {
		goto B
	}
	C = B
	D = ac
	E = ad
	F = ae
C:
	a7 = m.G1
	if a7 == 0 {
		goto D
	}
	q = C
	r = h
E:
	a8 = m.G1
	if q != 0 {
		goto F
	}
	ah = 1
G:
	if ah != 0 {
		goto H
	}
	G = r
I:
	bc = m.G1
	if bc == 0 {
		goto J
	}
	am = q
K:
	I = am
L:
	bg = m.G1
	if bg != 0 {
		goto M
	}
	an = I + (D + E) + 16
	ao = 24
	if uint32(ao) < uint32(an) {
		goto N
	}
	ap = ao
O:
	aq = ap
P:
	ar = aq
Q:
	bh = m.G1
	if bh == 0 {
		goto R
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
	f = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aE
	J = aJ
	K = aI
	s = aF
	t = aG
	u = aH
	goto f
a:
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = ay
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm + 4
	bn = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = au
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = av
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = ax
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 24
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
	v = aQ
	goto h
i:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	j = L & 8192
	d = L
	goto j
k:
	if j != 0 {
		g = c
		ab = j
		h = d
		ac = s
		ad = t
		ae = u
		goto y
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c+12)))
	w = 1
	k = int32(uint32(d)>>14) & 4
	l = aT
	n = base.B2i32(uint32(d&532676608) < 12582912)
	goto l
m:
	if n != 0 {
		W = c
		A = w
		X = d
		goto w
	}
	N = 127
	O = int32(uint32(d)>>22) & N
	o = base.B2i32(O != N)
	x = O
	goto n
o:
	P = aV
	goto p
q:
	Q = P
	goto r
s:
	m.StepsLeft = b - 1
	aX = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		as = c
		at = o
		au = x
		av = k
		aw = l
		ax = n
		ay = 0
		goto a
	}
	p = aX
	goto t
u:
	R = 0
	if p < R {
		z = R
		goto b
	}
	S = p & 16777215
	a0 = *(*int32)(unsafe.Add(a, _consts[18]))
	if a0 <= S {
		z = 0
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(S<<4)+uint32(_consts[19])))
	z = a1
b:
	T = z + 12
	a2 = *(*int32)(unsafe.Add(a, uint32(T)))
	U = T
	V = a2
	goto v
x:
	Y = A + (k + l) + 16
	Z = 24
	if uint32(Z) < uint32(Y) {
		goto S
	}
	aa = Z
T:
	m.StepsLeft = b
	return aa
S:
	aa = Y
	goto T
z:
	B = ab
	goto A
B:
	if B != 0 {
		goto c
	}
	if g&3 != 0 {
		goto c
	}
	if h&1073876992 != 0 {
		ar = 24
		goto Q
	}
c:
	a6 = *(*int32)(unsafe.Add(a, uint32(g+20)))
	C = 1
	D = int32(uint32(h)>>14) & 4
	E = a6
	F = base.B2i32(uint32(h&532676608) < 12582912)
	goto C
D:
	if F != 0 {
		I = C
		goto L
	}
	af = 127
	ag = int32(uint32(h)>>22) & af
	q = base.B2i32(ag != af)
	r = ag
	goto E
F:
	ah = a8
	goto G
H:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(v == 1) != 0 {
		goto U
	}
	aj = r
V:
	G = aj
	goto I
U:
	m.StepsLeft = b - 1
	ba = Fn4504(m, g)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bb = m.G1
	if bb == ai {
		as = g
		at = q
		au = r
		av = D
		aw = E
		ax = F
		ay = ai
		goto a
	}
	aj = ba
	goto V
J:
	ak = 0
	if G < ak {
		H = ak
		goto d
	}
	al = G & 16777215
	bd = *(*int32)(unsafe.Add(a, _consts[18]))
	if bd <= al {
		H = 0
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(al<<4)+uint32(_consts[19])))
	H = be
d:
	bf = *(*int32)(unsafe.Add(a, uint32(H+12)))
	am = bf
	goto K
M:
	aq = I
	goto P
N:
	ap = an
	goto O
R:
	m.StepsLeft = b
	return ar
}
func Fn9662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, aF, aG, aH, aI, aJ, q, aK, aL, aM, aN, aO, x, r, d, ac int32
	var y, aP, aQ, aR, aS, aT, aU, aV, f, aW, aX, ad, e, aY, ae, aZ int32
	var a0, i, a1, a2, s, a3, a4, a5, a6, a7, t, a8, a9, ba, bb, bc int32
	var c, af, ag, Q, R, bd, be, bf, bg, bh, bi, bj, z, bk, ah, A int32
	var B, bl, ai, bm, aj, bn, bo, g, bp, C, S, D, E, bq, ak, al int32
	var F, G, br, am, bs, bt, an, bu, ao, T, bv, bw, ap, bx, aq, ar int32
	var U, V, by, bz, bA, bB, as, j, bC, at, W, X, Y, Z, aa, bD int32
	var bE, bF, bG, bH, bI, u, bJ, bK, bL, au, bM, bN, bO, av, aw, H int32
	var I, bP, ax, bQ, bR, bS, ay, J, bT, az, aA, bU, bV, K, bW, h int32
	var p, bX, L, bY, v, bZ, b0, b1, aB, b2, N, b3, b4, b5, O, b6 int32
	var b7, aC, b8, b9, aD, aE, ca, cb, cc, ab, cd, ce, cf, k, l, n int32
	var o, cg, ch, ci, cj, ck, cl, w, cm, cn, co int32
	P = 0
	aF = m.G1
	if aF == 2 {
		goto f
	}
	x = l0
	r = l1
	d = l2
	ac = P
	y = P
g:
	aP = m.G1
	if aP == 2 {
		goto h
	}
	f = P
i:
	aW = m.G1
	if aW == 0 {
		goto j
	}
	e = ac
k:
	aY = m.G1
	ae = 0
	if base.B2i32(aY == ae)|base.B2i32(f == ae) != 0 {
		goto l
	}
	i = x
m:
	a1 = m.G1
	if a1 == 0 {
		goto n
	}
o:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(f == 1) != 0 {
		goto p
	}
q:
	bN = m.G1
	if bN == 0 {
		goto r
	}
	H = r
	I = y
s:
	bP = m.G1
	if I != 0 {
		goto t
	}
	ax = 1
u:
	if ax != 0 {
		goto v
	}
	J = H
w:
	bT = m.G1
	if bT == 0 {
		goto x
	}
	h = J
	p = I
y:
	bX = m.G1
	if bX == 0 {
		goto z
	}
	L = i
A:
	bY = m.G1
	if bY == 0 {
		goto B
	}
	v = L
C:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(f == 3) != 0 {
		goto D
	}
E:
	b1 = m.G1
	if b1 == 0 {
		aC = v
		goto F
	}
	aB = v
G:
	b2 = m.G1
	if b2 != 0 {
		goto H
	}
	N = e + 12
I:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
	O = N
K:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(f == 5) != 0 {
		goto L
	}
M:
	aC = O
F:
	b8 = m.G1
	if b8 == 0 {
		goto N
	}
	aE = aC
O:
	ca = m.G1
	if ca == 0 {
		goto P
	}
	ab = aE
Q:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(f == 6) != 0 {
		goto R
	}
S:
	cf = m.G1
	if cf == 0 {
		goto T
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 20
	aJ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	aL = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(q)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	x = aK
	r = aO
	d = aL
	ac = aM
	y = aN
	goto g
a:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = o
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + 4
	cl = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = n
	cm = m.G2
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = co + 20
	m.StepsLeft = b
	return 0
h:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	f = aV
	goto i
j:
	aX = m.G0
	ad = aX - 16
	m.G0 = ad
	e = ad
	goto k
l:
	m.StepsLeft = b - 1
	aZ = Fn9755(m, x, r, 24576)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		k = x
		l = r
		n = y
		o = 0
		goto a
	}
	i = aZ
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	goto o
p:
	s = 0
	a3 = m.G1
	if a3 == 2 {
		goto U
	}
	c = d
	af = s
	ag = s
	Q = s
	R = s
V:
	bd = m.G1
	if bd == 2 {
		goto W
	}
	z = s
X:
	bk = m.G1
	if bk == 0 {
		goto Y
	}
	A = af
	B = ag
Z:
	bl = m.G1
	if B != 0 {
		goto aa
	}
	ai = 1
ab:
	if ai == 0 {
		j = A
		goto b
	}
	bm = m.G1
	aj = 0
	if base.B2i32(bm == aj)|base.B2i32(z == aj) != 0 {
		goto ac
	}
ad:
	bo = m.G1
	if bo == 0 {
		goto ae
	}
	C = A
	S = B
	D = Q
	E = R
af:
	bq = m.G1
	if bq == 0 {
		goto ag
	}
	F = C
	G = S
ah:
	br = m.G1
	if G != 0 {
		goto ai
	}
	am = 1
aj:
	if am != 0 {
		goto ak
	}
	T = F
al:
	bv = m.G1
	if bv == 0 {
		goto am
	}
	aq = T
	ar = G
an:
	U = aq
	V = ar
ao:
	by = m.G1
	if base.B2i32(by == 0)|base.B2i32(z == 2) != 0 {
		goto ap
	}
aq:
	bA = m.G1
	if bA == 0 {
		goto ar
	}
	as = U
as:
	j = as
b:
	bC = m.G1
	at = 3145728
	if base.B2i32(bC == 0)&base.B2i32(j&at == at) != 0 {
		goto at
	}
d:
	au = 1
	bM = m.G1
	if bM == au {
		k = i
		l = r
		n = y
		o = au
		goto a
	}
	goto q
U:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 20
	a7 = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(t)))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c = a8
	af = bc
	ag = a9
	Q = ba
	R = bb
	goto V
c:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aa
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = Z
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 20
	goto d
W:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	z = bj
	goto X
Y:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	A = ah
	B = base.B2i32(ah&1074288640 == 0)
	goto Z
aa:
	ai = bl
	goto ab
ac:
	m.StepsLeft = b - 1
	Fn9418(m, c)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		W = A
		X = B
		Y = Q
		Z = R
		aa = 0
		goto c
	}
	goto ad
ae:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g&8192 == 0 {
		j = g
		goto b
	}
	if c == 0 {
		j = g
		goto b
	}
	if c&3 != 0 {
		j = g
		goto b
	}
	if g&1073745920 == 0 {
		j = g
		goto b
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c+12)))
	C = g
	S = 1
	D = bp
	E = base.B2i32(uint32(g&532676608) < 12582912)
	goto af
ag:
	if E != 0 {
		U = C
		V = S
		goto ao
	}
	ak = 127
	al = int32(uint32(C)>>22) & ak
	F = al
	G = base.B2i32(al != ak)
	goto ah
ai:
	am = br
	goto aj
ak:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(z == 1) != 0 {
		goto au
	}
	ao = F
av:
	T = ao
	goto al
au:
	m.StepsLeft = b - 1
	bt = Fn4504(m, c)
	a = m.M
	b = m.StepsLeft
	an = 1
	bu = m.G1
	if bu == an {
		W = F
		X = G
		Y = D
		Z = E
		aa = an
		goto c
	}
	ao = bt
	goto av
am:
	m.StepsLeft = b - 1
	bw = Fn4511(m, T)
	a = m.M
	b = m.StepsLeft
	ap = bw + 12
	bx = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = ap
	ar = bx
	goto an
ap:
	m.StepsLeft = b - 1
	Fn9402(m, c, D, 0, V)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		W = U
		X = V
		Y = D
		Z = E
		aa = 2
		goto c
	}
	goto aq
ar:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bB
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(c))) = j & -3145729
	goto d
r:
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	av = 127
	aw = int32(uint32(bO)>>22) & av
	H = aw
	I = base.B2i32(aw != av)
	goto s
t:
	ax = bP
	goto u
v:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(f == 2) != 0 {
		goto aw
	}
	ay = H
ax:
	J = ay
	goto w
aw:
	m.StepsLeft = b - 1
	bR = Fn4504(m, d)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		k = i
		l = H
		n = I
		o = 2
		goto a
	}
	ay = bR
	goto ax
x:
	az = 0
	if J < az {
		K = az
		goto e
	}
	aA = J & 16777215
	bU = *(*int32)(unsafe.Add(a, _consts[18]))
	if bU <= aA {
		K = 0
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aA<<4)+uint32(_consts[19])))
	K = bV
e:
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(K+71))))
	h = K
	p = bW & 1
	goto y
z:
	if p != 0 {
		aE = i
		goto O
	}
	L = base.B2i32(uint32(i) < 4194304)
	goto A
B:
	if L != 0 {
		aB = L
		goto G
	}
	v = e + 12
	goto C
D:
	m.StepsLeft = b - 1
	Fn9756(m, d, d, v, h)
	a = m.M
	b = m.StepsLeft
	b0 = m.G1
	if b0 == 1 {
		k = v
		l = h
		n = p
		o = 3
		goto a
	}
	goto E
H:
	N = aB
	goto I
J:
	m.StepsLeft = b - 1
	b4 = Fn9757(m, d, N, h)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		k = N
		l = h
		n = p
		o = 4
		goto a
	}
	O = b4
	goto K
L:
	m.StepsLeft = b - 1
	Fn9482(m, d, O)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == 1 {
		k = O
		l = h
		n = p
		o = 5
		goto a
	}
	goto M
N:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.G0 = e + 16
	if b9&262144 != 0 {
		goto ay
	}
	aD = 2
az:
	m.StepsLeft = b
	return aD
ay:
	aD = d
	goto az
P:
	cb = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	cc = *(*int32)(unsafe.Add(a, _consts[15]))
	ab = cc
	goto Q
R:
	m.StepsLeft = b - 1
	Fn4979(m, ab, 25205154, e)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		k = ab
		l = h
		n = p
		o = 6
		goto a
	}
	goto S
T:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9791(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, ac, ad, ae, af, ag, d, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, k, J, K, L, N, O, P, Q, R, S, ar, as, at, au, av int32
	var aw, ax, i, ay, u, T, az, aA, v, aB, U, B, w, x, l, aC int32
	var V, C, D, j, W, E, F, n, aD, aE, y, aF, X, G, aG, aH int32
	var f, aI, aJ, z, g, aK, aL, Y, aM, h, aN, aO, aP, aQ, o, Z int32
	var aR, aS, aT, H, aU, A, aV, aW, aX, aa, ab, aY, I, aZ, a0, p int32
	var q, r, s, t, a1, a2, a3, a4, a5, a6, e, a7, a8, a9 int32
	c = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	k = l0
	J = c
	K = c
	L = c
	N = c
	O = c
	P = c
	Q = c
	R = c
	S = c
d:
	ar = m.G1
	if ar == 2 {
		goto e
	}
	i = c
f:
	ay = m.G1
	if ay == 0 {
		goto g
	}
	B = J
	w = L
	x = N
	l = O
h:
	aC = m.G1
	if aC == 0 {
		goto i
	}
	V = k
	C = Q
	D = R
j:
	j = V
	W = B
	E = K
	F = P
	n = S
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = m.G1
	if aD == 0 {
		goto l
	}
	y = W
m:
	aF = m.G1
	X = 0
	if base.B2i32(aF == X)|base.B2i32(i == X) != 0 {
		goto n
	}
	f = y
o:
	aI = m.G1
	if aI == 0 {
		goto p
	}
	z = E
	g = F
q:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
	h = z
s:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(i == 2) != 0 {
		goto t
	}
u:
	aP = m.G1
	aQ = m.G1
	if aQ != 0 {
		goto v
	}
	o = base.B2i32(g == 0)
w:
	if o != 0 {
		goto x
	}
	Z = 1
y:
	if Z != 0 {
		goto z
	}
	A = h
A:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(i == 4) != 0 {
		goto B
	}
	aa = A
C:
	ab = aa
D:
	aY = m.G1
	if aY == 0 {
		goto E
	}
b:
	a0 = m.G1
	if a0 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 40
	ag = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	al = *(*int32)(unsafe.Add(a, uint32(d)+24))
	am = *(*int32)(unsafe.Add(a, uint32(d)+28))
	an = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = ah
	J = aq
	K = ap
	L = ai
	N = aj
	O = ak
	P = al
	Q = am
	R = an
	S = ao
	goto d
a:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = t
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 4
	a6 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = s
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 + 40
	m.StepsLeft = b
	return 0
e:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	i = ax
	goto f
g:
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	T = u + 16
	az = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if az&32 != 0 {
		goto G
	}
	v = T
H:
	aB = *(*int32)(unsafe.Add(a, uint32(u+12)))
	U = v + aB
	B = base.B2i32(uint32(U) <= uint32(v))
	w = v
	x = u
	l = U
	goto h
G:
	aA = *(*int32)(unsafe.Add(a, uint32(T)))
	v = aA
	goto H
i:
	if B != 0 {
		goto b
	}
	V = w
	C = k + 8
	D = k + 4
	goto j
l:
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	y = aE
	goto m
n:
	G = 0
	m.StepsLeft = b - 1
	aG = Fn8894(m, y, j, l, j, G, G)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		p = y
		q = E
		r = F
		s = n
		t = G
		goto a
	}
	f = aG
	goto o
p:
	if f <= 0 {
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	z = j - w
	g = aJ
	goto q
r:
	m.StepsLeft = b - 1
	aL = Fn9529(m, x, z, f)
	a = m.M
	b = m.StepsLeft
	Y = 1
	aM = m.G1
	if aM == Y {
		p = f
		q = z
		r = g
		s = n
		t = Y
		goto a
	}
	h = aL
	goto s
t:
	m.StepsLeft = b - 1
	Fn9509(m, h, x)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		p = f
		q = h
		r = g
		s = n
		t = 2
		goto a
	}
	goto u
v:
	o = n
	goto w
x:
	Z = aP
	goto y
z:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(i == 3) != 0 {
		goto I
	}
	H = h
J:
	aU = m.G1
	if aU == 0 {
		ab = H
		goto D
	}
	A = H
	goto A
I:
	m.StepsLeft = b - 1
	aS = Fn3927(m, g, h)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		p = f
		q = h
		r = g
		s = o
		t = 3
		goto a
	}
	H = aS
	goto J
B:
	m.StepsLeft = b - 1
	aW = Fn10971(m, A)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		p = f
		q = A
		r = g
		s = o
		t = 4
		goto a
	}
	aa = aW
	goto C
E:
	I = j + f
	aZ = base.B2i32(uint32(I) < uint32(l))
	if uint32(I) < uint32(l) {
		j = I
		W = aZ
		E = ab
		F = g
		n = o
		goto k
	}
	goto b
F:
	m.StepsLeft = b
	return 2
}
func Fn9813(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, cO, cP, cQ, cR, cS, v, cT, cU, cV, cW, cX, cY, aa, ab, ac int32
	var bH, p, bI, cZ, c0, c1, c2, c3, c4, c5, f, c6, c7, bJ, bK, bL int32
	var k, ad, w, c8, bM, c9, da, db, dc, dd, de, df, ae, dg, dh, di int32
	var dj, dk, dl, dm, dn, bN, do, dp, bO, dq, dr, ds, dt, du, dv, bP int32
	var dw, dx, dy, dz, dA, bQ, dB, c, dC, af, dD, dE, dF, dG, dH, ag int32
	var dI, dJ, dK, dL, aT, bR, aU, aV, dM, dN, dO, dP, dQ, dR, dS, ah int32
	var dT, dU, ai, aj, x, dV, bS, dW, dX, ak, dY, bT, dZ, al, am, d0 int32
	var d1, bU, d2, an, d3, d4, d5, bV, d6, aW, aX, aY, aZ, d7, d8, d9 int32
	var ea, eb, ec, ao, ed, ee, ef, bW, bX, eg, a0, eh, ei, G, bY, ej int32
	var a1, ek, el, em, en, eo, a2, ep, eq, er, d, bZ, b0, es, et, eu int32
	var ev, ew, ex, ey, H, ez, eA, b1, a3, I, eB, eC, b2, b3, b4, ap int32
	var eD, b5, eE, eF, a4, eG, y, b6, eH, b7, eI, q, J, eJ, eK, b8 int32
	var eL, aq, eM, a5, ar, eN, eO, eP, b9, a6, ca, eQ, a7, cb, eR, eS int32
	var a8, eT, eU, eV, as, at, au, eW, eX, eY, eZ, e0, e1, a9, e2, e3 int32
	var e4, cc, e5, e, e6, av, e7, e8, e9, fa, fb, K, fc, fd, fe, ff int32
	var fg, r, L, cd, ce, cf, fh, fi, fj, fk, fl, fm, fn, aw, fo, fp int32
	var cg, ch, N, ax, O, fq, ci, fr, cj, fs, ft, ay, fu, fv, fw, az int32
	var ba, fx, z, fy, fz, ck, fA, bb, fB, cl, fC, fD, fE, cm, fF, bc int32
	var fG, cn, aA, fH, bd, be, bf, fI, fJ, fK, fL, fM, fN, P, fO, fP int32
	var fQ, co, fR, bg, fS, Q, fT, fU, aB, fV, fW, fX, fY, fZ, R, f0 int32
	var f1, f2, f3, f4, S, A, cp, cq, bh, f5, f6, f7, f8, f9, ga, gb int32
	var aC, gc, gd, cr, ge, gf, bi, l, gg, aD, gh, cs, gi, gj, aE, gk int32
	var gl, aF, gm, gn, ct, gp, bj, gq, gr, gs, bk, bl, bm, gt, cu, gu int32
	var gv, gw, bn, bo, bp, bq, br, gx, gy, gz, gA, gB, gC, T, gD, gE int32
	var gF, gG, gH, gI, cv, aG, gJ, aH, gK, gL, gM, gN, gO, U, gP, gQ int32
	var gR, gS, gT, V, bs, cw, bt, bu, gU, gV, gW, gX, gY, gZ, g0, s int32
	var g1, g2, aI, aJ, W, g3, cx, g4, g5, n, g6, g7, o, t, g8, g9 int32
	var ha, hb, cy, hc, cz, hd, bv, he, hf, hg, aK, hh, hi, hj, aL, hk int32
	var hl, hm, aM, hn, ho, hp, bw, hq, hr, hs, B, C, D, E, ht, hu int32
	var hv, hw, hx, hy, X, hz, hA, hB, hC, aN, hD, hE, hF, cA, hG, hH int32
	var hI, hJ, hK, aO, hL, hM, hN, hO, aP, u, aQ, cB, hP, hQ, hR, hS int32
	var hT, hU, hV, bx, hW, hX, cC, Y, hY, cD, hZ, h0, h1, h2, by, h3 int32
	var h4, cE, bz, h5, bA, h6, h7, h8, cF, cG, cH, h9, ia, ib, ic, id int32
	var ie, aR, ig, ih, ii, ij, ik, cI, cJ, il, im, in, io, ip, iq, bB int32
	var ir, is, it, aS, bC, bD, iu, iv, iw, ix, iy, iz, iA, bE, iB, cK int32
	var iC, iD, bF, iE, cL, iF, iG, cM, cN, iH, iI, iJ, iK, iL, iM, bG int32
	var iN, iO, iP, iQ, iR, g, h, i, j, iS, iT, iU, iV, iW, iX, F int32
	var iY, iZ, i0 int32
	_, _ = gu, h6
	Z = 0
	cO = m.G1
	if cO == 2 {
		goto v
	}
	aa = l0
	ab = l1
	ac = l2
	bH = Z
	p = Z
	bI = Z
w:
	cZ = m.G1
	if cZ == 2 {
		goto x
	}
	f = Z
y:
	c6 = m.G1
	if c6 == 0 {
		goto z
	}
	k = aa
	ad = bH
	w = bI
A:
	c8 = m.G1
	bM = 0
	if base.B2i32(c8 == bM)|base.B2i32(f == bM) != 0 {
		goto B
	}
	c = ab
C:
	dC = m.G1
	if base.B2i32(dC == 0)|base.B2i32(f == 1) != 0 {
		goto D
	}
	a0 = ad
E:
	eh = m.G1
	ei = m.G1
	if ei != 0 {
		goto F
	}
	G = base.B2i32(a0 == 0)
G:
	if G != 0 {
		goto H
	}
	bY = 1
I:
	if bY != 0 {
		goto J
	}
	cI = G
	cJ = p
K:
	il = m.G1
	if base.B2i32(il == 0)|base.B2i32(f == 8) != 0 {
		goto L
	}
M:
	iR = m.G1
	if iR == 0 {
		goto N
	}
	m.StepsLeft = b
	return
v:
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR - 24
	cS = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(v)))
	cU = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cV = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cW = *(*int32)(unsafe.Add(a, uint32(v)+16))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+20))
	cY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aa = cT
	ab = cY
	ac = cU
	bH = cV
	p = cW
	bI = cX
	goto w
a:
	iS = m.G2
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = j
	iU = m.G2
	iV = m.G2
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	*(*int32)(unsafe.Add(a, uint32(iU))) = iW + 4
	iX = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(iX)))
	*(*int32)(unsafe.Add(a, uint32(F))) = k
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = w
	iY = m.G2
	iZ = m.G2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = i0 + 24
	m.StepsLeft = b
	return
x:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	f = c5
	goto y
z:
	c7 = m.G0
	bJ = c7 - 16
	m.G0 = bJ
	bK = *(*int32)(unsafe.Add(a, _consts[71]))
	if aa != 0 {
		goto O
	}
	bL = bK
P:
	k = bL
	ad = bK
	w = bJ
	goto A
O:
	bL = aa
	goto P
B:
	c9 = m.G1
	if c9 == 2 {
		goto Q
	}
	ae = ab
R:
	dg = m.G1
	dh = m.G1
	if dh == 2 {
		goto S
	}
	bN = 0
T:
	if base.B2i32(dg == 0)|base.B2i32(bN == 0) != 0 {
		goto U
	}
	bO = ae
V:
	dq = m.G1
	if dq == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dB = m.G1
	if dB == 1 {
		g = ab
		h = ad
		i = p
		j = 0
		goto a
	}
	c = bQ
	goto C
Q:
	da = m.G2
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(da))) = dc - 4
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	ae = df
	goto R
X:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	bP = 4
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + bP
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = ae
	dy = m.G2
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = dA + bP
	bQ = 0
	goto i
S:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	bN = dn
	goto T
U:
	m.StepsLeft = b - 1
	do = Fn7561(m, ae, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		goto X
	}
	bO = do
	goto V
W:
	bQ = bO
	goto i
D:
	af = 0
	dD = m.G1
	if dD == 2 {
		goto Y
	}
	aT = c
	bR = af
	aU = af
	aV = af
Z:
	dM = m.G1
	if dM == 2 {
		goto aa
	}
	ah = af
ab:
	dT = m.G1
	if dT == 0 {
		goto ac
	}
	aj = aT
	x = bR
ad:
	dV = m.G1
	bS = 0
	if base.B2i32(dV == bS)|base.B2i32(ah == bS) != 0 {
		goto ae
	}
	ak = aV
af:
	dY = m.G1
	if dY == 0 {
		goto ag
	}
	al = aj
	am = aU
ah:
	d0 = m.G1
	if base.B2i32(d0 == 0)|base.B2i32(ah == 1) != 0 {
		goto ai
	}
	an = al
aj:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(ah == 2) != 0 {
		goto ak
	}
	bV = an
al:
	d6 = m.G1
	if d6 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	bX = 1
	eg = m.G1
	if eg == bX {
		g = c
		h = ad
		i = p
		j = bX
		goto a
	}
	a0 = bW
	goto E
Y:
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG - 16
	dH = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = *(*int32)(unsafe.Add(a, uint32(ag)))
	dJ = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aT = dI
	bR = dL
	aU = dJ
	aV = dK
	goto Z
d:
	d7 = m.G2
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = aZ
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb + 4
	ec = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(ec)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aW
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = aX
	*(*int32)(unsafe.Add(a, uint32(ao)+12)) = aY
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef + 16
	bW = 0
	goto j
aa:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	ah = dS
	goto ab
ac:
	dU = m.G0
	ai = dU - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = aT
	aj = ai + 12
	x = ai
	goto ad
ae:
	m.StepsLeft = b - 1
	dW = Fn9512(m, aj)
	a = m.M
	b = m.StepsLeft
	dX = m.G1
	if dX == 1 {
		aW = aj
		aX = aU
		aY = aV
		aZ = 0
		goto d
	}
	ak = dW
	goto af
ag:
	bT = *(*int32)(unsafe.Add(a, uint32(x)+12))
	dZ = *(*int32)(unsafe.Add(a, uint32(bT+12)))
	al = bT
	am = dZ
	goto ah
ai:
	m.StepsLeft = b - 1
	d1 = Fn4506(m, al)
	a = m.M
	b = m.StepsLeft
	bU = 1
	d2 = m.G1
	if d2 == bU {
		aW = al
		aX = am
		aY = ak
		aZ = bU
		goto d
	}
	an = d1
	goto aj
ak:
	m.StepsLeft = b - 1
	d4 = Fn9877(m, ak, am, an, 0)
	a = m.M
	b = m.StepsLeft
	d5 = m.G1
	if d5 == 1 {
		aW = an
		aX = am
		aY = ak
		aZ = 2
		goto d
	}
	bV = d4
	goto al
am:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = x + 12
	m.G0 = x + 16
	bW = base.B2i32(bV == 10)
	goto j
F:
	G = a0
	goto G
H:
	bY = eh
	goto I
J:
	ej = m.G1
	if base.B2i32(ej == 0)|base.B2i32(f == 2) != 0 {
		goto an
	}
	e = G
ao:
	e6 = m.G1
	if base.B2i32(e6 == 0)|base.B2i32(f == 3) != 0 {
		goto ap
	}
	bg = p
aq:
	fS = m.G1
	if fS != 0 {
		goto ar
	}
	Q = base.B2i32(bg == 0)
as:
	fT = m.G1
	if fT == 0 {
		goto at
	}
au:
	fU = m.G1
	if base.B2i32(fU == 0)|base.B2i32(f == 4) != 0 {
		goto av
	}
aw:
	gH = m.G1
	if gH == 0 {
		goto ax
	}
	aG = Q
ay:
	gJ = m.G1
	if base.B2i32(gJ == 0)|base.B2i32(f == 5) != 0 {
		goto az
	}
aA:
	aN = aG
aB:
	hD = m.G1
	if base.B2i32(hD == 0)|base.B2i32(f == 6) != 0 {
		goto aC
	}
aD:
	hF = m.G1
	if base.B2i32(hF == 0)|base.B2i32(f == 7) != 0 {
		goto aE
	}
aF:
	ik = m.G1
	if ik == 0 {
		goto aG
	}
	cI = e
	cJ = aN
	goto K
an:
	a1 = 0
	ek = m.G1
	if ek == 2 {
		goto aH
	}
	d = c
	bZ = a1
	b0 = a1
aI:
	es = m.G1
	if es == 2 {
		goto aJ
	}
	H = a1
aK:
	ez = m.G1
	if ez == 0 {
		goto aL
	}
	a3 = bZ
	I = b0
aM:
	eB = m.G1
	if eB|a3 == 0 {
		goto aN
	}
	ap = a3
aO:
	eD = m.G1
	b5 = 0
	if base.B2i32(eD == b5)|base.B2i32(H == b5) != 0 {
		goto aP
	}
	a4 = d
aQ:
	eG = m.G1
	if eG == 0 {
		a6 = a4
		ca = ap
		goto aR
	}
	y = a4
	b6 = ap
aS:
	eH = m.G1
	if eH == 0 {
		goto aT
	}
	q = y
	J = b6
e:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(H == 1) != 0 {
		goto aU
	}
	aq = J
aV:
	eM = m.G1
	if base.B2i32(eM == 0)&base.B2i32(aq == 2) != 0 {
		a7 = q
		cb = aq
		goto aW
	}
	a5 = q
	ar = aq
aX:
	eN = m.G1
	if base.B2i32(eN == 0)|base.B2i32(H == 2) != 0 {
		goto aY
	}
	b9 = a5
aZ:
	a6 = b9
	ca = ar
aR:
	eQ = m.G1
	if eQ == 0 {
		goto a0
	}
	a7 = a6
	cb = ca
aW:
	eR = m.G1
	if eR == 0 {
		goto a1
	}
	a8 = a7
a2:
	eT = m.G1
	if base.B2i32(eT == 0)|base.B2i32(H == 3) != 0 {
		goto a3
	}
a4:
	eV = m.G1
	if eV == 0 {
		goto a5
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	e5 = m.G1
	if e5 == 1 {
		g = c
		h = G
		i = p
		j = 2
		goto a
	}
	e = cc
	goto ao
aH:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 12
	eo = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(a2)))
	eq = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	er = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	d = ep
	bZ = er
	b0 = eq
	goto aI
c:
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = au
	eY = m.G2
	eZ = m.G2
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = e0 + 4
	e1 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(e1)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = as
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = at
	*(*int32)(unsafe.Add(a, uint32(a9)+8)) = I
	e2 = m.G2
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e4 + 12
	cc = 0
	goto k
aJ:
	et = m.G2
	eu = m.G2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ev - 4
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	ey = *(*int32)(unsafe.Add(a, uint32(ex)))
	H = ey
	goto aK
aL:
	eA = m.G0
	b1 = eA - 16
	m.G0 = b1
	a3 = base.B2i32(d&255 == 14)
	I = b1
	goto aM
aN:
	eC = base.B2i32(d == 0)
	if d == 0 {
		q = d
		J = eC
		goto e
	}
	b2 = d & 3
	if b2 != 0 {
		q = d
		J = b2
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	b4 = base.B2i32(b3&31 != 20)
	if b3&31 != 20 {
		y = d
		b6 = b4
		goto aS
	}
	ap = b4
	goto aO
aP:
	m.StepsLeft = b - 1
	eE = Fn9874(m, d)
	a = m.M
	b = m.StepsLeft
	eF = m.G1
	if eF == 1 {
		as = d
		at = ap
		au = 0
		goto c
	}
	a4 = eE
	goto aQ
aT:
	b7 = *(*int32)(unsafe.Add(a, uint32(y)))
	eI = base.B2i32(b7&31 != 5)
	if b7&31 != 5 {
		q = y
		J = eI
		goto e
	}
	a5 = y
	ar = y
	goto aX
aU:
	m.StepsLeft = b - 1
	eK = Fn7564(m, q, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	b8 = 1
	eL = m.G1
	if eL == b8 {
		as = q
		at = J
		au = b8
		goto c
	}
	aq = eK
	goto aV
aY:
	m.StepsLeft = b - 1
	eO = Fn9886(m, ar)
	a = m.M
	b = m.StepsLeft
	eP = m.G1
	if eP == 1 {
		as = a5
		at = ar
		au = 2
		goto c
	}
	b9 = eO
	goto aZ
a0:
	m.G0 = I + 16
	cc = a6
	goto k
a1:
	*(*int32)(unsafe.Add(a, uint32(I))) = a7
	eS = *(*int32)(unsafe.Add(a, _consts[14]))
	a8 = eS
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn4979(m, a8, 25250227, I)
	a = m.M
	b = m.StepsLeft
	eU = m.G1
	if eU == 1 {
		as = a8
		at = cb
		au = 3
		goto c
	}
	goto a4
a5:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	av = 0
	e7 = m.G1
	if e7 == 2 {
		goto a6
	}
	r = k
	L = e
	cd = av
	ce = av
	cf = av
a7:
	fh = m.G1
	if fh == 2 {
		goto a8
	}
	aw = av
a9:
	fo = m.G1
	if fo == 0 {
		goto ba
	}
	N = cd
	ax = ce
	O = cf
bb:
	fq = m.G1
	if ax != 0 {
		goto bc
	}
	ci = 1
bd:
	if ci == 0 {
		aA = N
		goto f
	}
	fr = m.G1
	cj = 0
	if base.B2i32(fr == cj)|base.B2i32(aw == cj) != 0 {
		goto be
	}
	ay = ax
bf:
	fu = m.G1
	if fu == 0 {
		goto bg
	}
	az = N
	ba = ay
bh:
	fx = m.G1
	if fx == 0 {
		goto bi
	}
	z = az
bj:
	fy = m.G1
	if base.B2i32(fy == 0)|base.B2i32(aw == 1) != 0 {
		goto bk
	}
	bb = ba
bl:
	fB = m.G1
	if bb != 0 {
		goto bm
	}
	cl = 1
bn:
	if cl == 0 {
		bc = z
		goto l
	}
	fC = m.G1
	if base.B2i32(fC == 0)|base.B2i32(aw == 2) != 0 {
		goto bo
	}
	cm = r
bp:
	fF = m.G1
	if cm|fF == 0 {
		aA = z
		goto f
	}
	bc = z
l:
	fG = m.G1
	if fG != 0 {
		goto bq
	}
	cn = 6
br:
	aA = cn
f:
	fH = m.G1
	if fH == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fR = m.G1
	if fR == 1 {
		g = c
		h = e
		i = p
		j = 3
		goto a
	}
	bg = co
	goto aq
a6:
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa - 20
	fb = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(fb)))
	fc = *(*int32)(unsafe.Add(a, uint32(K)))
	fd = *(*int32)(unsafe.Add(a, uint32(K)+8))
	fe = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(K)+16))
	fg = *(*int32)(unsafe.Add(a, uint32(K)+4))
	r = fc
	L = fg
	cd = fd
	ce = fe
	cf = ff
	goto a7
g:
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fJ))) = bf
	fK = m.G2
	fL = m.G2
	fM = *(*int32)(unsafe.Add(a, uint32(fL)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fM + 4
	fN = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(P))) = r
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = bd
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = be
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = O
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ + 20
	co = 0
	goto m
a8:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 4
	fl = m.G2
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	aw = fn
	goto a9
ba:
	fp = m.G0
	cg = fp - 16
	m.G0 = cg
	ch = 0
	N = ch
	ax = base.B2i32(r == ch)
	O = cg
	goto bb
bc:
	ci = fq
	goto bd
be:
	m.StepsLeft = b - 1
	fs = Fn10660(m, r, L, O)
	a = m.M
	b = m.StepsLeft
	ft = m.G1
	if ft == 1 {
		bd = N
		be = ax
		bf = 0
		goto g
	}
	ay = fs
	goto bf
bg:
	fv = base.B2i32(ay == 0)
	if ay == 0 {
		aA = N
		goto f
	}
	fw = *(*int32)(unsafe.Add(a, uint32(O)+8))
	az = base.B2i32(fw != 10)
	ba = fv
	goto bh
bi:
	if az != 0 {
		bc = az
		goto l
	}
	z = 0
	goto bj
bk:
	m.StepsLeft = b - 1
	fz = Fn10640(m, r, L, 0)
	a = m.M
	b = m.StepsLeft
	ck = 1
	fA = m.G1
	if fA == ck {
		bd = z
		be = ba
		bf = ck
		goto g
	}
	bb = fz
	goto bl
bm:
	cl = fB
	goto bn
bo:
	m.StepsLeft = b - 1
	fD = Fn10638(m, r, L)
	a = m.M
	b = m.StepsLeft
	fE = m.G1
	if fE == 1 {
		bd = z
		be = bb
		bf = 2
		goto g
	}
	cm = fD
	goto bp
bq:
	cn = bc
	goto br
bs:
	m.G0 = O + 16
	co = aA
	goto m
ar:
	Q = bg
	goto as
at:
	if Q != 0 {
		aN = Q
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	goto au
av:
	aB = 0
	fV = m.G1
	if fV == 2 {
		goto bt
	}
	S = 25384512
	A = w
	cp = aB
	cq = aB
	bh = aB
bu:
	f5 = m.G1
	if f5 == 2 {
		goto bv
	}
	aC = aB
bw:
	gc = m.G1
	if gc == 0 {
		goto bx
	}
	bi = cp
	l = cq
by:
	gg = m.G1
	if gg == 0 {
		goto bz
	}
	aD = bi
bA:
	gh = m.G1
	cs = 0
	if base.B2i32(gh == cs)|base.B2i32(aC == cs) != 0 {
		goto bB
	}
	aE = aD
bC:
	gk = m.G1
	if gk == 0 {
		goto bD
	}
	aF = bh
bE:
	gm = m.G1
	if base.B2i32(gm == 0)|base.B2i32(aC == 1) != 0 {
		goto bF
	}
	bj = A
bG:
	gq = m.G1
	if gq == 0 {
		goto bH
	}
	bk = S
	bl = bj
	bm = aE
bI:
	gt = m.G1
	if base.B2i32(gt == 0)|base.B2i32(aC == 2) != 0 {
		goto bJ
	}
n:
	gw = m.G1
	if gw == 0 {
		goto bK
	}
o:
	gG = m.G1
	if gG == 1 {
		g = c
		h = e
		i = Q
		j = 4
		goto a
	}
	goto aw
bt:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 20
	fZ = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f0 = *(*int32)(unsafe.Add(a, uint32(R)))
	f1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(R)+16))
	f4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = f0
	A = f4
	cp = f1
	cq = f2
	bh = f3
	goto bu
h:
	gx = m.G2
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	*(*int32)(unsafe.Add(a, uint32(gy))) = br
	gz = m.G2
	gA = m.G2
	gB = *(*int32)(unsafe.Add(a, uint32(gA)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gB + 4
	gC = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(gC)))
	*(*int32)(unsafe.Add(a, uint32(T))) = bn
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = bp
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(T)+16)) = bq
	gD = m.G2
	gE = m.G2
	gF = *(*int32)(unsafe.Add(a, uint32(gE)))
	*(*int32)(unsafe.Add(a, uint32(gD))) = gF + 20
	goto o
bv:
	f6 = m.G2
	f7 = m.G2
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	*(*int32)(unsafe.Add(a, uint32(f6))) = f8 - 4
	f9 = m.G2
	ga = *(*int32)(unsafe.Add(a, uint32(f9)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	aC = gb
	goto bw
bx:
	gd = m.G0
	cr = gd - 16
	m.G0 = cr
	m.StepsLeft = b - 1
	ge = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	bi = base.B2i32(gf == 2)
	l = cr
	goto by
bz:
	if bi != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = A
	aD = l + 8
	goto bA
bB:
	m.StepsLeft = b - 1
	gi = Fn11036(m, aD)
	a = m.M
	b = m.StepsLeft
	gj = m.G1
	if gj == 1 {
		bn = S
		bo = A
		bp = aD
		bq = bh
		br = 0
		goto h
	}
	aE = gi
	goto bC
bD:
	gl = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aF = gl
	goto bE
bF:
	m.StepsLeft = b - 1
	gn = Fn4987(m, 0, aE, aF, S, A)
	a = m.M
	b = m.StepsLeft
	ct = 1
	gp = m.G1
	if gp == ct {
		bn = S
		bo = A
		bp = aE
		bq = aF
		br = ct
		goto h
	}
	bj = gn
	goto bG
bH:
	gr = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bj
	gs = *(*int32)(unsafe.Add(a, _consts[73]))
	bk = gr
	bl = gs
	bm = l + 12
	goto bI
bJ:
	cu = 1
	m.StepsLeft = b - 1
	gu = Fn10891(m, bk, bl, cu, bm)
	a = m.M
	b = m.StepsLeft
	gv = m.G1
	if gv == cu {
		bn = bk
		bo = bl
		bp = bm
		bq = aF
		br = 2
		goto h
	}
	goto n
bK:
	m.G0 = l + 16
	goto o
ax:
	if e&1 != 0 {
		goto bL
	}
	m.StepsLeft = b - 1
	gI = Fn9892(m, e)
	a = m.M
	b = m.StepsLeft
	cv = gI
bM:
	aG = cv
	goto ay
bL:
	cv = e<<8 | 14
	goto bM
az:
	aH = 0
	gK = m.G1
	if gK == 2 {
		goto bN
	}
	V = k
	bs = aG
	cw = aH
	bt = aH
	bu = aH
bO:
	gU = m.G1
	if gU == 2 {
		goto bP
	}
	s = aH
bQ:
	g1 = m.G1
	if g1 == 0 {
		goto bR
	}
	aJ = bs
	W = cw
bS:
	g3 = m.G1
	cx = 0
	if base.B2i32(g3 == cx)|base.B2i32(s == cx) != 0 {
		goto bT
	}
	n = aJ
bU:
	g6 = m.G1
	if g6 == 0 {
		goto bV
	}
	o = bt
	t = bu
bW:
	g8 = m.G1
	if g8 == 0 {
		goto bX
	}
bY:
	ha = m.G1
	if base.B2i32(ha == 0)|base.B2i32(s == 1) != 0 {
		goto bZ
	}
	cz = n
b0:
	hd = m.G1
	if hd == 0 {
		goto b1
	}
	bv = cz
b2:
	he = m.G1
	if base.B2i32(he == 0)|base.B2i32(s == 2) != 0 {
		goto b3
	}
	aK = bv
b4:
	hh = m.G1
	if hh == 0 {
		goto b5
	}
	aL = aK
b6:
	hk = m.G1
	if base.B2i32(hk == 0)|base.B2i32(s == 3) != 0 {
		goto b7
	}
b8:
	hm = m.G1
	if hm == 0 {
		goto b9
	}
	aM = aL
p:
	hn = m.G1
	if base.B2i32(hn == 0)|base.B2i32(s == 4) != 0 {
		goto ca
	}
	bw = aM
cb:
	hq = m.G1
	if base.B2i32(hq == 0)|base.B2i32(s == 5) != 0 {
		goto cc
	}
cd:
	hs = m.G1
	if hs == 0 {
		goto ce
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	hC = m.G1
	if hC == 1 {
		g = c
		h = e
		i = aG
		j = 5
		goto a
	}
	goto aA
bN:
	gL = m.G2
	gM = m.G2
	gN = *(*int32)(unsafe.Add(a, uint32(gM)))
	*(*int32)(unsafe.Add(a, uint32(gL))) = gN - 20
	gO = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = *(*int32)(unsafe.Add(a, uint32(U)))
	gQ = *(*int32)(unsafe.Add(a, uint32(U)+8))
	gR = *(*int32)(unsafe.Add(a, uint32(U)+12))
	gS = *(*int32)(unsafe.Add(a, uint32(U)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = gP
	bs = gT
	cw = gQ
	bt = gR
	bu = gS
	goto bO
b:
	ht = m.G2
	hu = *(*int32)(unsafe.Add(a, uint32(ht)))
	*(*int32)(unsafe.Add(a, uint32(hu))) = E
	hv = m.G2
	hw = m.G2
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hx + 4
	hy = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(hy)))
	*(*int32)(unsafe.Add(a, uint32(X))) = V
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = D
	hz = m.G2
	hA = m.G2
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hB + 20
	goto q
bP:
	gV = m.G2
	gW = m.G2
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gV))) = gX - 4
	gY = m.G2
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	s = g0
	goto bQ
bR:
	g2 = m.G0
	aI = g2 - 16
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = bs
	aJ = aI + 12
	W = aI
	goto bS
bT:
	m.StepsLeft = b - 1
	g4 = Fn9907(m, aJ)
	a = m.M
	b = m.StepsLeft
	g5 = m.G1
	if g5 == 1 {
		B = aJ
		C = bt
		D = bu
		E = 0
		goto b
	}
	n = g4
	goto bU
bV:
	g7 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	o = g7
	t = base.B2i32(n == 0)
	goto bW
bX:
	if t != 0 {
		bv = n
		goto b2
	}
	m.StepsLeft = b - 1
	g9 = Fn9900(m, n)
	a = m.M
	b = m.StepsLeft
	if g9 == 0 {
		aM = n
		goto p
	}
	goto bY
bZ:
	m.StepsLeft = b - 1
	hb = Fn10644(m, V, n)
	a = m.M
	b = m.StepsLeft
	cy = 1
	hc = m.G1
	if hc == cy {
		B = n
		C = o
		D = t
		E = cy
		goto b
	}
	cz = hb
	goto b0
b1:
	m.G0 = W + 16
	goto q
b3:
	m.StepsLeft = b - 1
	hf = Fn9916(m, o)
	a = m.M
	b = m.StepsLeft
	hg = m.G1
	if hg == 1 {
		B = bv
		C = o
		D = t
		E = 2
		goto b
	}
	aK = hf
	goto b4
b5:
	hi = base.B2i32(aK == 0)
	if aK == 0 {
		aM = hi
		goto p
	}
	hj = *(*int32)(unsafe.Add(a, uint32(W)+12))
	aL = hj
	goto b6
b7:
	m.StepsLeft = b - 1
	Fn10658(m, V, aL)
	a = m.M
	b = m.StepsLeft
	hl = m.G1
	if hl == 1 {
		B = aL
		C = o
		D = t
		E = 3
		goto b
	}
	goto b8
b9:
	base.Wasm_trap_unreachable()
	for {
	}
ca:
	m.StepsLeft = b - 1
	ho = Fn9426(m, 25267590, 49)
	a = m.M
	b = m.StepsLeft
	hp = m.G1
	if hp == 1 {
		B = aM
		C = o
		D = t
		E = 4
		goto b
	}
	bw = ho
	goto cb
cc:
	m.StepsLeft = b - 1
	Fn10626(m, bw, V, o)
	a = m.M
	b = m.StepsLeft
	hr = m.G1
	if hr == 1 {
		B = bw
		C = o
		D = t
		E = 5
		goto b
	}
	goto cd
ce:
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	m.StepsLeft = b - 1
	Fn10501(m, ac, k, c)
	a = m.M
	b = m.StepsLeft
	hE = m.G1
	if hE == 1 {
		g = c
		h = e
		i = aN
		j = 6
		goto a
	}
	goto aD
aE:
	cA = 0
	hG = m.G1
	if hG == 2 {
		goto cf
	}
	aP = k
	u = e
	aQ = ac
	cB = cA
cg:
	hP = m.G1
	if hP == 2 {
		goto ch
	}
	bx = cA
ci:
	hW = m.G1
	if hW == 0 {
		goto cj
	}
	Y = cB
ck:
	hY = m.G1
	cD = 0
	if base.B2i32(hY == cD)|base.B2i32(bx == cD) != 0 {
		goto cl
	}
cm:
	h0 = m.G1
	if h0 == 0 {
		goto cn
	}
	by = aQ
co:
	h3 = m.G1
	if h3 == 0 {
		goto cp
	}
	bz = u
cq:
	h5 = m.G1
	if base.B2i32(h5 == 0)|base.B2i32(bx == 1) != 0 {
		goto cr
	}
r:
	h8 = m.G1
	if h8 == 0 {
		goto cs
	}
s:
	ij = m.G1
	if ij == 1 {
		g = c
		h = e
		i = aN
		j = 7
		goto a
	}
	goto aF
cf:
	hH = m.G2
	hI = m.G2
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hJ - 16
	hK = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = *(*int32)(unsafe.Add(a, uint32(aO)))
	hM = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	aP = hL
	u = hM
	aQ = hN
	cB = hO
	goto cg
t:
	h9 = m.G2
	ia = *(*int32)(unsafe.Add(a, uint32(h9)))
	*(*int32)(unsafe.Add(a, uint32(ia))) = cH
	ib = m.G2
	ic = m.G2
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	*(*int32)(unsafe.Add(a, uint32(ib))) = id + 4
	ie = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(ie)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aP
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = cG
	*(*int32)(unsafe.Add(a, uint32(aR)+12)) = Y
	ig = m.G2
	ih = m.G2
	ii = *(*int32)(unsafe.Add(a, uint32(ih)))
	*(*int32)(unsafe.Add(a, uint32(ig))) = ii + 16
	goto s
ch:
	hQ = m.G2
	hR = m.G2
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hS - 4
	hT = m.G2
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)))
	bx = hV
	goto ci
cj:
	hX = m.G0
	cC = hX - 16
	m.G0 = cC
	Y = cC
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn10632(m, aP, u, aQ)
	a = m.M
	b = m.StepsLeft
	hZ = m.G1
	if hZ == 1 {
		cF = u
		cG = aQ
		cH = 0
		goto t
	}
	goto cm
cn:
	h1 = *(*int32)(unsafe.Add(a, _consts[6]))
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h1+200))))
	by = base.B2i32(h2&1 == 0)
	goto co
cp:
	if by != 0 {
		goto r
	}
	if u&1 != 0 {
		goto ct
	}
	m.StepsLeft = b - 1
	h4 = Fn9892(m, u)
	a = m.M
	b = m.StepsLeft
	cE = h4
cu:
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = cE
	bz = Y + 12
	goto cq
ct:
	cE = u<<8 | 14
	goto cu
cr:
	bA = 1
	m.StepsLeft = b - 1
	h6 = Fn10856(m, aP, 2929, bA, bz)
	a = m.M
	b = m.StepsLeft
	h7 = m.G1
	if h7 == bA {
		cF = bz
		cG = by
		cH = bA
		goto t
	}
	goto r
cs:
	m.G0 = Y + 16
	goto s
aG:
	m.G0 = w + 16
	m.StepsLeft = b
	return
L:
	im = m.G1
	if im == 2 {
		goto cv
	}
	aS = 25182365
	bC = k
	bD = c
cw:
	iu = m.G1
	if iu == 2 {
		goto cx
	}
	bE = 0
cy:
	iB = m.G1
	cK = 0
	if base.B2i32(iB == cK)|base.B2i32(bE == cK) != 0 {
		goto cz
	}
	bF = aS
cA:
	iE = m.G1
	if base.B2i32(iE == 0)|base.B2i32(bE == 1) != 0 {
		goto cB
	}
cC:
	iG = m.G1
	if iG == 0 {
		goto cD
	}
cE:
	iQ = m.G1
	if iQ == 1 {
		g = c
		h = cI
		i = cJ
		j = 8
		goto a
	}
	goto M
cv:
	in = m.G2
	io = m.G2
	ip = *(*int32)(unsafe.Add(a, uint32(io)))
	*(*int32)(unsafe.Add(a, uint32(in))) = ip - 12
	iq = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = *(*int32)(unsafe.Add(a, uint32(bB)))
	is = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	it = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	aS = ir
	bC = is
	bD = it
	goto cw
u:
	iH = m.G2
	iI = *(*int32)(unsafe.Add(a, uint32(iH)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = cN
	iJ = m.G2
	iK = m.G2
	iL = *(*int32)(unsafe.Add(a, uint32(iK)))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iL + 4
	iM = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(iM)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = cM
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = bC
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = bD
	iN = m.G2
	iO = m.G2
	iP = *(*int32)(unsafe.Add(a, uint32(iO)))
	*(*int32)(unsafe.Add(a, uint32(iN))) = iP + 12
	goto cE
cx:
	iv = m.G2
	iw = m.G2
	ix = *(*int32)(unsafe.Add(a, uint32(iw)))
	*(*int32)(unsafe.Add(a, uint32(iv))) = ix - 4
	iy = m.G2
	iz = *(*int32)(unsafe.Add(a, uint32(iy)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	bE = iA
	goto cy
cz:
	m.StepsLeft = b - 1
	iC = Fn9428(m, aS)
	a = m.M
	b = m.StepsLeft
	iD = m.G1
	if iD == 1 {
		cM = aS
		cN = 0
		goto u
	}
	bF = iC
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn9806(m, bF, bC, bD)
	a = m.M
	b = m.StepsLeft
	cL = 1
	iF = m.G1
	if iF == cL {
		cM = bF
		cN = cL
		goto u
	}
	goto cC
cD:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, ap, aq, ar, as, at, n, au, av, aw, ax, ay, u, v, w, F int32
	var T, az, aA, aB, aC, aD, aE, aF, e, aG, aH, o, f, aI, U, aJ int32
	var aK, aL, aM, aN, x, aO, aP, aQ, aR, c, y, p, G, aS, aT, aU int32
	var aV, aW, aX, aY, V, aZ, a0, H, a1, W, I, a2, X, a3, a4, J int32
	var a5, a6, a7, a8, a9, ba, bb, bc, z, bd, be, bf, Y, bg, d, bh int32
	var bi, Z, A, g, bj, aa, K, L, bk, ab, bl, B, bm, C, bn, bo int32
	var bp, q, bq, r, br, N, O, bs, ac, bt, bu, bv, bw, bx, ad, by int32
	var bz, P, D, bA, bB, bC, bD, bE, bF, bG, ae, bH, bI, af, bJ, ag int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, ah, bS, bT, bU, bV, bW, h, bX int32
	var bY, bZ, ai, b0, b1, b2, b3, b4, aj, b5, b6, Q, E, b7, b8, b9 int32
	var ca, cb, cc, cd, ak, ce, cf, al, cg, am, ch, ci, cj, ck, cl, cm int32
	var cn, co, an, cp, cq, cr, cs, ct, s, cu, cv, cw, ao, cx, i, j int32
	var k, l, cy, cz, cA, cB, cC, cD, t, cE, cF, cG int32
	var R int64
	S = 0
	ap = m.G1
	if ap == 2 {
		goto g
	}
	u = l0
	v = l1
	w = l2
	F = l3
	T = S
h:
	az = m.G1
	if az == 2 {
		goto i
	}
	e = S
j:
	aG = m.G1
	if aG == 0 {
		goto k
	}
	f = T
l:
	aI = m.G1
	U = 0
	if base.B2i32(aI == U)|base.B2i32(e == U) != 0 {
		goto m
	}
	d = w
n:
	bh = m.G1
	if bh == 0 {
		goto o
	}
	A = u
	g = v
p:
	bj = m.G1
	if bj == 0 {
		goto q
	}
	L = A
r:
	bk = m.G1
	if base.B2i32(bk == 0)|base.B2i32(e == 1) != 0 {
		goto s
	}
t:
	B = L
b:
	bm = m.G1
	if bm == 0 {
		goto u
	}
	C = B
v:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(e == 2) != 0 {
		goto w
	}
	q = d
x:
	bq = m.G1
	if bq != 0 {
		goto y
	}
	r = base.B2i32(q&1 == 0)
z:
	br = m.G1
	if br == 0 {
		goto A
	}
	O = q
B:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(e == 3) != 0 {
		goto C
	}
D:
	bW = m.G1
	if bW == 0 {
		goto E
	}
	h = O
F:
	bX = m.G1
	if bX == 0 {
		goto G
	}
H:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(e == 4) != 0 {
		goto I
	}
J:
	ct = m.G1
	if ct == 0 {
		goto K
	}
	s = h
c:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(e == 5) != 0 {
		goto L
	}
	ao = s
M:
	cx = m.G1
	if cx == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 20
	at = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	av = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(n)+4))
	u = au
	v = ay
	w = av
	F = aw
	T = ax
	goto h
a:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = l
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = f
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 20
	m.StepsLeft = b
	return 0
i:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	e = aF
	goto j
k:
	aH = m.G0
	o = aH - 32
	m.G0 = o
	R = 0
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(o))) = R
	f = o
	goto l
m:
	aJ = m.G1
	if aJ == 2 {
		goto O
	}
	c = f
	y = u
	p = v
	G = w
P:
	aS = m.G1
	if aS == 2 {
		goto Q
	}
	V = 0
R:
	aZ = m.G1
	if aZ == 0 {
		goto S
	}
	H = G
T:
	a1 = m.G1
	if a1 == 0 {
		goto U
	}
	I = y
V:
	a2 = m.G1
	X = 0
	if base.B2i32(a2 == X)|base.B2i32(V == X) != 0 {
		goto W
	}
X:
	a4 = m.G1
	if a4 == 0 {
		goto Y
	}
	J = I
d:
	a5 = m.G1
	if a5 == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bg = m.G1
	if bg == 1 {
		i = u
		j = v
		k = w
		l = 0
		goto a
	}
	d = Y
	goto n
O:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	aP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(x)+12))
	c = aO
	y = aP
	p = aQ
	G = aR
	goto P
aa:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = 0
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = H
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
	Y = 0
	goto e
Q:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	V = aY
	goto R
S:
	m.StepsLeft = b - 1
	a0 = Fn4500(m, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1610612736
	*(*int32)(unsafe.Add(a, uint32(c))) = -1073733627
	H = a0
	goto T
U:
	if y != 0 {
		J = y
		goto d
	}
	W = 25403579
	if p == 0 {
		J = W
		goto d
	}
	I = W
	goto V
W:
	m.StepsLeft = b - 1
	Fn5015(m, 25298578, 755, 25209196, 25341829)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		goto aa
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(c))) = H<<22 | -1073733627
	a6 = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(c+20))) = p
	*(*int32)(unsafe.Add(a, uint32(c+16))) = J
	*(*int32)(unsafe.Add(a, uint32(c+12))) = p
	*(*int32)(unsafe.Add(a, uint32(c+4))) = a6
	Y = c
	goto e
o:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	Z = F | bi&-3145729
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	A = base.B2i32(d == 0)
	g = Z
	goto p
q:
	if A != 0 {
		B = A
		goto b
	}
	aa = d & 3
	if aa != 0 {
		B = aa
		goto b
	}
	K = g & 2048
	if K != 0 {
		B = K
		goto b
	}
	L = K
	goto r
s:
	m.StepsLeft = b - 1
	Fn10498(m, d)
	a = m.M
	b = m.StepsLeft
	ab = 1
	bl = m.G1
	if bl == ab {
		i = L
		j = g
		k = d
		l = ab
		goto a
	}
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	C = f + 24 | 1
	goto v
w:
	m.StepsLeft = b - 1
	bo = Fn9390(m, 28472024, C, 0)
	a = m.M
	b = m.StepsLeft
	bp = m.G1
	if bp == 1 {
		i = C
		j = g
		k = d
		l = 2
		goto a
	}
	q = bo
	goto x
y:
	r = C
	goto z
A:
	if r != 0 {
		h = q
		goto F
	}
	N = *(*int32)(unsafe.Add(a, uint32(q&-2)))
	if N&255 == 14 {
		s = N
		goto c
	}
	O = N
	goto B
C:
	ac = 0
	bt = m.G1
	if bt == 2 {
		goto ab
	}
	P = 25236632
	D = ac
ac:
	bA = m.G1
	if bA == 2 {
		goto ad
	}
	ae = ac
ae:
	bH = m.G1
	if bH == 0 {
		goto af
	}
ag:
	bJ = m.G1
	ag = 0
	if base.B2i32(bJ == ag)|base.B2i32(ae == ag) != 0 {
		goto ah
	}
ai:
	bL = m.G1
	if bL == 0 {
		goto aj
	}
ak:
	bV = m.G1
	if bV == 1 {
		i = r
		j = g
		k = O
		l = 3
		goto a
	}
	goto D
ab:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 8
	bx = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(ad)))
	bz = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	P = by
	D = bz
	goto ac
al:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = P
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = D
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 8
	goto ak
ad:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	ae = bG
	goto ae
af:
	bI = m.G0
	af = bI - 16
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = D
	goto ag
ah:
	m.StepsLeft = b - 1
	Fn5007(m, P, D)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		goto al
	}
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	if h == 0 {
		goto f
	}
	if h&2 != 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if bY&31 == 20 {
		s = h
		goto c
	}
f:
	goto H
I:
	ai = 0
	b0 = m.G1
	if b0 == 2 {
		goto am
	}
	Q = 25236632
	E = ai
an:
	b7 = m.G1
	if b7 == 2 {
		goto ao
	}
	ak = ai
ap:
	ce = m.G1
	if ce == 0 {
		goto aq
	}
ar:
	cg = m.G1
	am = 0
	if base.B2i32(cg == am)|base.B2i32(ak == am) != 0 {
		goto as
	}
at:
	ci = m.G1
	if ci == 0 {
		goto au
	}
av:
	cs = m.G1
	if cs == 1 {
		i = r
		j = g
		k = h
		l = 4
		goto a
	}
	goto J
am:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 8
	b4 = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(b4)))
	b5 = *(*int32)(unsafe.Add(a, uint32(aj)))
	b6 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	Q = b5
	E = b6
	goto an
aw:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = 0
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(an))) = Q
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = E
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 8
	goto av
ao:
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca - 4
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ak = cd
	goto ap
aq:
	cf = m.G0
	al = cf - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = E
	goto ar
as:
	m.StepsLeft = b - 1
	Fn5007(m, Q, E)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		goto aw
	}
	goto at
au:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	cv = Fn9874(m, s)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		i = r
		j = g
		k = s
		l = 5
		goto a
	}
	ao = cv
	goto M
N:
	m.G0 = f + 32
	m.StepsLeft = b
	return ao
}
func Fn9932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aj, ak, al, am, an, c, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, j, t, u, n, F, G, H, I, J, K, L, az, aA, aB int32
	var aC, aD, aE, aF, v, aG, aH, N, O, w, x, g, aI, P, Q, R int32
	var k, S, T, f, U, h, y, aJ, V, i, o, aK, aL, z, W, X int32
	var aM, p, A, aN, Y, aO, aP, q, aQ, l, aR, aS, aT, r, aU, B int32
	var aV, aW, Z, aX, aY, aa, aZ, ab, s, C, a0, a1, D, E, a2, a3 int32
	var ac, ad, ae, a4, af, a5, ag, ah, ai, a6, a7, a8, a9, ba, bb, d int32
	var bc, bd, be int32
	e = 0
	aj = m.G1
	if aj == 2 {
		goto d
	}
	j = l0
	t = l1
	u = l2
	n = l3
	F = e
	G = e
	H = e
	I = e
	J = e
	K = e
	L = e
e:
	az = m.G1
	if az == 2 {
		goto f
	}
	v = e
g:
	aG = m.G1
	if aG == 0 {
		goto h
	}
	w = F
	x = G
	g = I
i:
	aI = m.G1
	if aI == 0 {
		goto j
	}
	Q = x
	R = J
	k = K
	S = L
k:
	T = w
	f = Q
	U = H
	h = R
	y = S
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = m.G1
	if aJ == 0 {
		goto m
	}
	i = T
	o = U
n:
	aK = m.G1
	if aK == 0 {
		goto o
	}
	p = i
	A = o
p:
	aN = m.G1
	Y = 0
	if base.B2i32(aN == Y)|base.B2i32(v == Y) != 0 {
		goto q
	}
	q = p
r:
	aQ = m.G1
	if aQ != 0 {
		goto s
	}
	l = base.B2i32(q != 4)
t:
	aR = m.G1
	if aR == 0 {
		goto u
	}
	r = q
v:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(v == 1) != 0 {
		goto w
	}
	Z = r
x:
	aX = m.G1
	if aX == 0 {
		goto y
	}
	ab = l
z:
	s = Z
	C = ab
A:
	a0 = m.G1
	if a0 == 0 {
		goto B
	}
	D = s
	E = C
b:
	a2 = m.G1
	if a2 == 0 {
		goto C
	}
	ac = D
D:
	ad = ac
	ae = E
E:
	a4 = m.G1
	if a4 == 0 {
		goto F
	}
a:
	a5 = m.G1
	if a5 == 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
d:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 44
	an = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	at = *(*int32)(unsafe.Add(a, uint32(c)+24))
	au = *(*int32)(unsafe.Add(a, uint32(c)+28))
	av = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = ao
	t = ay
	u = ap
	n = aq
	F = ar
	G = as
	H = at
	I = au
	J = av
	K = aw
	L = ax
	goto e
c:
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ai
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 4
	bb = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = y
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be + 44
	m.StepsLeft = b
	return
f:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 4
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	v = aF
	goto g
h:
	aH = m.G0
	N = aH - 16
	m.G0 = N
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	w = base.B2i32(O <= 0)
	x = O
	g = N
	goto i
j:
	if w != 0 {
		goto a
	}
	P = 0
	Q = P
	R = x - 1
	k = j + 12
	S = P
	goto k
m:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	i = V
	o = base.B2i32(V == 0)
	goto n
o:
	if o != 0 {
		D = i
		E = o
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	z = 2
	W = *(*int32)(unsafe.Add(a, uint32(f+aL<<(uint(z)%32)+i)))
	X = base.B2i32(uint32(W) < uint32(z))
	if uint32(W) < uint32(z) {
		D = i
		E = X
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i+f)))
	p = aM
	A = X
	goto p
q:
	m.StepsLeft = b - 1
	aO = m.T0[t].(func(*base.Module, int32, int32) int32)(m, p, n)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		ag = p
		ah = A
		ai = 0
		goto c
	}
	q = aO
	goto r
s:
	l = A
	goto t
u:
	if l != 0 {
		s = q
		C = l
		goto A
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	aT = *(*int32)(unsafe.Add(a, uint32(f+aS)))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = aT
	r = g + 12
	goto v
w:
	B = 1
	m.StepsLeft = b - 1
	aV = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, r, n, B)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == B {
		ag = r
		ah = l
		ai = B
		goto c
	}
	Z = aV
	goto x
y:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = f + aY
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aZ
	ab = aa
	goto z
B:
	a1 = base.B2i32(s == 1)
	if s == 1 {
		goto a
	}
	if h != 0 {
		ad = a1
		ae = C
		goto E
	}
	goto a
C:
	a3 = base.B2i32(h == 0)
	if h == 0 {
		goto a
	}
	ac = a3
	goto D
F:
	af = 1
	T = ad
	f = f + 4
	U = ae
	h = h - af
	y = y + af
	goto l
G:
	m.G0 = g + 16
	goto H
}
func Fn10026(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ac, ad, ae, af, ag, e, ah, ai, aj, ak, al, am, f, c, N int32
	var O, n, o, an, ao, ap, aq, ar, as, at, p, au, av, P, g, q int32
	var aw, ax, ay, Q, az, aA, R, S, F, h, v, i, aB, w, G, H int32
	var aC, T, aD, aE, U, aF, V, aG, d, aH, x, aI, y, I, aJ, aK int32
	var W, aL, J, aM, r, j, s, t, u, aN, aO, aP, X, K, Y, Z int32
	var aa, aQ, aR, L, aS, aT, aU, z, A, B, C, D, E, aV, aW, aX int32
	var aY, aZ, a0, k, a1, a2, a3 int32
	var ab, a4 int64
	l = 0
	ac = m.G1
	if ac == 2 {
		goto c
	}
	f = l0
	c = l1
	N = l
	O = l
	n = l
	o = l
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	p = l
f:
	au = m.G1
	if au == 0 {
		goto g
	}
	g = N
	q = O
h:
	aw = m.G1
	if aw == 0 {
		goto i
	}
	F = f
	h = g
	v = n
	i = o
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	H = F
l:
	aC = m.G1
	T = 0
	if base.B2i32(aC == T)|base.B2i32(p == T) != 0 {
		goto m
	}
n:
	aE = m.G1
	if aE == 0 {
		goto o
	}
	U = H
p:
	aF = m.G1
	if aF == 0 {
		goto q
	}
	y = U
	I = v
r:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(p == 1) != 0 {
		goto s
	}
	J = c
t:
	aM = m.G1
	if aM == 0 {
		goto u
	}
	r = y
	j = J
	s = h
	t = I
	u = i
b:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(p == 2) != 0 {
		goto v
	}
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	X = r
	K = j
	Y = s
	Z = t
	aa = u
y:
	aQ = m.G1
	if aQ == 0 {
		goto z
	}
	L = X
A:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(p == 3) != 0 {
		goto B
	}
C:
	aU = m.G1
	if aU == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 24
	ag = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+16))
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = ah
	c = am
	N = ai
	O = aj
	n = ak
	o = al
	goto d
a:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = E
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = B
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = D
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 24
	m.StepsLeft = b
	return 0
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	p = at
	goto f
g:
	av = m.G0
	P = av - 16
	m.G0 = P
	g = base.B2i32(c == 0)
	q = P
	goto h
i:
	if g != 0 {
		r = f
		j = c
		s = g
		t = n
		u = o
		goto b
	}
	if c&3 != 0 {
		r = f
		j = c
		s = g
		t = n
		u = o
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax&31 != 12 {
		r = f
		j = c
		s = g
		t = n
		u = o
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+8)))
	Q = 16
	az = *(*int32)(unsafe.Add(a, uint32(ay+Q)))
	aA = *(*int32)(unsafe.Add(a, uint32(az-12)))
	R = *(*int32)(unsafe.Add(a, uint32(c+Q)))
	S = R & -2
	F = S
	h = S
	v = R
	i = aA
	goto j
k:
	w = F
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if w == 27865536 {
		U = w
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(w+52)))
	if G != 0 {
		w = G
		goto E
	}
	H = G
	goto l
m:
	m.StepsLeft = b - 1
	Fn5019(m, h, 27865536)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		z = H
		A = c
		B = h
		C = v
		D = i
		E = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	V = c + 20
	if v&1 == 0 {
		goto F
	}
	d = V
G:
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = *(*int64)(unsafe.Add(a, uint32(aH+192)))
	x = d + 8
	a4 = *(*int64)(unsafe.Add(a, uint32(x)))
	if ab != a4 {
		goto H
	}
I:
	aI = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if aI == 0 {
		X = d
		K = c
		Y = h
		Z = x
		aa = i
		goto y
	}
	y = d
	I = x
	goto r
F:
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	d = aG
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d
	*(*int64)(unsafe.Add(a, uint32(x))) = ab
	*(*int32)(unsafe.Add(a, uint32(d+32))) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = d
	goto I
s:
	m.StepsLeft = b - 1
	aK = Fn10027(m, c, y, i)
	a = m.M
	b = m.StepsLeft
	W = 1
	aL = m.G1
	if aL == W {
		z = y
		A = c
		B = h
		C = I
		D = i
		E = W
		goto a
	}
	J = aK
	goto t
u:
	m.G0 = q + 16
	m.StepsLeft = b
	return J
v:
	m.StepsLeft = b - 1
	Fn5020(m, j, 25257382)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		z = r
		A = j
		B = s
		C = t
		D = u
		E = 2
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, uint32(q))) = K
	aR = *(*int32)(unsafe.Add(a, _consts[14]))
	L = aR
	goto A
B:
	m.StepsLeft = b - 1
	Fn4979(m, L, 25285610, q)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		z = L
		A = K
		B = Y
		C = Z
		D = aa
		E = 3
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10027(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aq, ar, as, at, au, d, av, aw, ax, ay, az, aA, aB, aC, aD int32
	var c, e, i, A, N, O, n, P, B, aE, aF, aG, aH, aI, aJ, aK int32
	var j, aL, aM, Q, R, o, p, k, aN, aO, aP, S, T, U, V, l int32
	var C, h, D, W, X, aQ, Y, aR, aS, aT, aU, aV, Z, aa, ab, E int32
	var q, r, aW, aX, aY, s, aZ, a0, ac, a1, a2, ad, a3, a4, G, H int32
	var I, J, K, a5, a6, F, a7, a8, a9, ae, af, ag, ah, ai, aj, ba int32
	var ak, bb, bc, bd, be, bf, bg, bh, al, bi, bj, bk, bl, bm, bn, bo int32
	var am, bp, bq, L, br, an, ao, bs, bt, bu, bv, bw, bx, by, ap, bz int32
	var bA, bB, bC, bD, bE, bF, t, u, v, w, x, y, z, bG, bH, bI int32
	var bJ, bK, bL, f, bM, bN, bO int32
	g = 0
	aq = m.G1
	if aq == 2 {
		goto c
	}
	c = l0
	e = l1
	i = l2
	A = g
	N = g
	O = g
	n = g
	P = g
	B = g
d:
	aE = m.G1
	if aE == 2 {
		goto e
	}
	j = g
f:
	aL = m.G1
	if aL == 0 {
		goto g
	}
	o = N
	p = O
	k = P
h:
	aN = m.G1
	aO = m.G1
	if aO != 0 {
		goto i
	}
	if o != 0 {
		G = A
		H = o
		I = n
		J = k
		K = B
		goto j
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if aP&2 != 0 {
		ae = c
		af = A
		ag = o
		ah = n
		ai = k
		aj = B
		goto k
	}
	S = e + 20
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = e + 16
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	l = U
	C = T
	h = S
	D = V
	W = base.B2i32(T < V)
l:
	if W != 0 {
		goto m
	}
	X = 1
n:
	if X != 0 {
		goto o
	}
	E = C
	q = k
	r = D
p:
	aW = m.G1
	if aW == 0 {
		goto q
	}
	s = E
r:
	aZ = m.G1
	if aZ == 0 {
		goto s
	}
t:
	a0 = m.G1
	if base.B2i32(a0 == 0)|base.B2i32(j == 1) != 0 {
		goto u
	}
b:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(j == 2) != 0 {
		goto v
	}
w:
	a4 = m.G1
	if a4 == 0 {
		goto x
	}
	G = l
	H = s
	I = h
	J = q
	K = r
j:
	a5 = m.G1
	if a5 == 0 {
		goto y
	}
	F = c
z:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(j == 3) != 0 {
		goto A
	}
B:
	a9 = m.G1
	if a9 == 0 {
		goto C
	}
	ae = F
	af = G
	ag = H
	ah = I
	ai = J
	aj = K
k:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 4) != 0 {
		goto D
	}
E:
	bF = m.G1
	if bF == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ar = m.G2
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = at - 36
	au = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(au)))
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	c = av
	e = aw
	i = ax
	A = aD
	N = ay
	O = az
	n = aA
	P = aB
	B = aC
	goto d
a:
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = z
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 4
	bL = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = w
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = u
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 36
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
	j = aK
	goto f
g:
	aM = m.G0
	Q = aM - 16
	m.G0 = Q
	R = *(*int32)(unsafe.Add(a, uint32(e+28)))
	o = base.B2i32(R == 0)
	p = Q
	k = R
	goto h
i:
	l = A
	C = o
	h = n
	D = B
	W = n
	goto l
m:
	X = aN
	goto n
o:
	aQ = m.G1
	Y = 0
	if base.B2i32(aQ == Y)|base.B2i32(j == Y) != 0 {
		goto G
	}
H:
	aS = m.G1
	if aS != 0 {
		goto I
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e+28)))
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	Z = aT
	aa = aU
	ab = aV
J:
	E = ab
	q = Z
	r = aa
	goto p
G:
	m.StepsLeft = b - 1
	Fn10236(m, e)
	a = m.M
	b = m.StepsLeft
	aR = m.G1
	if aR == 1 {
		t = c
		u = l
		v = C
		w = h
		x = k
		y = D
		z = 0
		goto a
	}
	goto H
I:
	Z = k
	aa = D
	ab = C
	goto J
q:
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
	aX = *(*int32)(unsafe.Add(a, uint32(e+24)))
	aY = base.I32_rem_s(aX+E, r)
	*(*int32)(unsafe.Add(a, uint32(q+aY<<2))) = i
	s = base.B2i32(i == 0)
	goto r
s:
	if s != 0 {
		goto b
	}
	if i&3 != 0 {
		goto b
	}
	goto t
u:
	m.StepsLeft = b - 1
	Fn5546(m, c, i)
	a = m.M
	b = m.StepsLeft
	ac = 1
	a1 = m.G1
	if a1 == ac {
		t = c
		u = l
		v = s
		w = h
		x = q
		y = r
		z = ac
		goto a
	}
	goto b
v:
	ad = 1
	m.StepsLeft = b - 1
	Fn10029(m, e, ad)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == ad {
		t = c
		u = l
		v = s
		w = h
		x = q
		y = r
		z = 2
		goto a
	}
	goto w
x:
	m.G0 = p + 16
	m.StepsLeft = b
	return c
y:
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	a6 = *(*int32)(unsafe.Add(a, _consts[14]))
	F = a6
	goto z
A:
	m.StepsLeft = b - 1
	Fn4979(m, F, 25285610, p)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		t = F
		u = G
		v = H
		w = I
		x = J
		y = K
		z = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ak = 0
	bb = m.G1
	if bb == 2 {
		goto K
	}
	al = ak
L:
	bi = m.G1
	if bi == 2 {
		goto M
	}
	am = ak
N:
	bp = m.G1
	if bp == 0 {
		goto O
	}
	L = al
P:
	br = m.G1
	an = 0
	if base.B2i32(br == an)|base.B2i32(am == an) != 0 {
		goto Q
	}
R:
	bt = m.G1
	if bt == 0 {
		goto S
	}
T:
	bE = m.G1
	if bE == 1 {
		t = ae
		u = af
		v = ag
		w = ah
		x = ai
		y = aj
		z = 4
		goto a
	}
	goto E
K:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	al = bh
	goto L
U:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = ao
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	ap = 4
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + ap
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = L
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + ap
	goto T
M:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	am = bo
	goto N
O:
	bq = *(*int32)(unsafe.Add(a, _consts[74]))
	L = bq
	goto P
Q:
	ao = 0
	m.StepsLeft = b - 1
	Fn4979(m, L, 25288565, ao)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto U
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10063(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ak, al, am, an, ao, g, ap, aq, ar, as, at, au, O, c, W int32
	var n, o, p, av, aw, ax, ay, az, aA, aB, q, aC, h, aD, aE, X int32
	var Y, P, e, f, aF, r, Z, Q, R, S, aG, aa, aH, aI, ab, s int32
	var aJ, ac, aK, i, d, aL, ad, ae, y, z, A, T, B, aM, C, U int32
	var V, aN, af, aO, aP, ag, aQ, ah, aR, ai, aj, j, t, u, v, w int32
	var aS, aT, aU, x, D, E, F, G, aV, aW, aX, H, I, J, K, L int32
	var N, aY, aZ, a0, a1, a2, a3, k, a4, a5, a6 int32
	var a7, a8, a9 int64
	l = 0
	ak = m.G1
	if ak == 2 {
		goto d
	}
	O = l0
	c = l1
	W = l
	n = l
	o = l
	p = l
e:
	av = m.G1
	if av == 2 {
		goto f
	}
	q = l
g:
	aC = m.G1
	if aC != 0 {
		goto h
	}
	h = base.B2i32(c == 0)
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	P = h
	e = o
	f = p
k:
	aF = m.G1
	if aF == 0 {
		goto l
	}
	R = P
	S = n
m:
	aG = m.G1
	aa = 0
	if base.B2i32(aG == aa)|base.B2i32(q == aa) != 0 {
		goto n
	}
o:
	aI = m.G1
	if aI == 0 {
		goto p
	}
	ab = R
	s = S
q:
	aJ = m.G1
	if aJ == 0 {
		goto r
	}
	y = c
	z = ab
	A = s
	T = e
	B = f
s:
	aM = m.G1
	if aM == 0 {
		goto t
	}
	V = T
u:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(q == 1) != 0 {
		goto v
	}
w:
	aP = m.G1
	if aP == 0 {
		goto x
	}
	ag = V
y:
	aQ = m.G1
	if aQ == 0 {
		goto z
	}
	j = y
	t = z
	u = A
	v = ag
	w = B
b:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(q == 2) != 0 {
		goto A
	}
B:
	aU = m.G1
	if aU == 0 {
		goto C
	}
	x = j
	D = t
	E = u
	F = v
	G = w
c:
	aV = m.G1
	if base.B2i32(aV == 0)|base.B2i32(q == 3) != 0 {
		goto D
	}
E:
	aX = m.G1
	if aX == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	al = m.G2
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(al))) = an - 24
	ao = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	aq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(g)+8))
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(g)+16))
	au = *(*int32)(unsafe.Add(a, uint32(g)+20))
	O = ap
	c = aq
	W = ar
	n = au
	o = as
	p = at
	goto e
a:
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = N
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 4
	a3 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = J
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 24
	m.StepsLeft = b
	return 0
f:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	q = aB
	goto g
h:
	h = W
	goto i
j:
	if h != 0 {
		j = c
		t = h
		u = n
		v = o
		w = p
		goto b
	}
	if c&3 != 0 {
		j = c
		t = h
		u = n
		v = o
		w = p
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE&31 != 12 {
		j = c
		t = h
		u = n
		v = o
		w = p
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = X & -2
	P = Y
	e = X
	f = Y
	goto k
l:
	r = P
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = base.B2i32(r == 27865728)
	if r == 27865728 {
		ab = r
		s = Z
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if Q != 0 {
		r = Q
		goto G
	}
	R = Q
	S = Z
	goto m
n:
	m.StepsLeft = b - 1
	Fn5019(m, f, 27865728)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		H = c
		I = R
		J = S
		K = e
		L = f
		N = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ac = c + 20
	if e&1 == 0 {
		goto H
	}
	i = ac
I:
	d = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if d == 0 {
		x = d
		D = i
		E = s
		F = e
		G = f
		goto c
	}
	if d&3 != 0 {
		x = d
		D = i
		E = s
		F = e
		G = f
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL&31 != 12 {
		x = d
		D = i
		E = s
		F = e
		G = f
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ae = ad & -2
	y = d
	z = i
	A = ae
	T = ae
	B = ad
	goto s
H:
	aK = *(*int32)(unsafe.Add(a, uint32(ac)))
	i = aK
	goto I
t:
	C = T
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 27864832 {
		ag = C
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if U != 0 {
		C = U
		goto J
	}
	V = U
	goto u
v:
	m.StepsLeft = b - 1
	Fn5019(m, A, 27864832)
	a = m.M
	b = m.StepsLeft
	af = 1
	aO = m.G1
	if aO == af {
		H = y
		I = z
		J = A
		K = V
		L = B
		N = af
		goto a
	}
	goto w
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ah = y + 20
	if B&1 != 0 {
		goto K
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = aR
L:
	a7 = *(*int64)(unsafe.Add(a, uint32(ai)))
	if a7 == 0 {
		goto M
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(z+8)))
	a9 = *(*int64)(unsafe.Add(a, uint32(O+32)))
	if a8 == a9 {
		goto N
	}
	aj = 0
O:
	m.StepsLeft = b
	return aj
K:
	ai = ah
	goto L
M:
	m.StepsLeft = b
	return 0
N:
	aj = 6
	goto O
A:
	m.StepsLeft = b - 1
	Fn5020(m, j, 25209502)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		H = j
		I = t
		J = u
		K = v
		L = w
		N = 2
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	m.StepsLeft = b - 1
	Fn5020(m, x, 25171187)
	a = m.M
	b = m.StepsLeft
	aW = m.G1
	if aW == 1 {
		H = x
		I = D
		J = E
		K = F
		L = G
		N = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, bS, bT, bU, bV, bW, w, bX, bY, bZ, b0, b1, b2, c, t, j int32
	var aW, x, y, b3, b4, b5, b6, b7, b8, b9, g, ca, A, cb, cc, ar int32
	var as, cd, aX, at, ce, cf, cg, ch, ci, au, cj, ck, cl, d, aY, aZ int32
	var cm, cn, co, cp, cq, cr, cs, J, ct, cu, a0, K, B, cv, L, cw int32
	var av, cx, a1, cy, aw, ax, cz, a2, cA, cB, N, cC, O, cD, cE, a3 int32
	var cF, a4, P, ay, cG, az, a5, cH, cI, aA, cJ, cK, cL, aB, aC, aD int32
	var cM, cN, cO, cP, cQ, cR, aE, cS, cT, cU, a6, cV, f, cW, cX, a7 int32
	var u, e, h, cY, a8, Q, cZ, a9, c0, c1, c2, c3, c4, ba, c5, c6 int32
	var k, bb, c7, c8, c9, da, db, dc, dd, R, de, df, C, dg, bc, dh int32
	var bd, di, dj, S, dk, dl, be, dm, dn, do, bf, dp, dq, dr, bg, ds int32
	var aF, aG, dt, du, dv, dw, dx, dy, bh, dz, dA, dB, bi, bj, dC, T int32
	var dD, aH, dE, dF, dG, dH, dI, U, dJ, dK, dL, dM, aI, aJ, bk, bl int32
	var dN, dO, dP, dQ, dR, dS, dT, bm, dU, dV, D, V, W, aK, dW, bn int32
	var dX, dY, bo, dZ, d0, aL, bp, d1, d2, d3, d4, d5, d6, X, d7, d8 int32
	var d9, bq, ea, br, eb, i, v, ec, bs, ed, bt, ee, ef, eg, eh, ei int32
	var ej, ek, bu, el, em, en, eo, ep, eq, er, bv, es, et, Y, eu, bw int32
	var ev, ew, aM, ex, ey, ez, eA, eB, eC, bx, eD, eE, eF, eG, eH, by int32
	var eI, Z, eJ, eK, eL, eM, eN, eO, aN, eP, eQ, eR, aa, aO, ab, eS int32
	var eT, eU, eV, eW, eX, eY, aP, eZ, bz, e0, e1, e2, bA, e3, e4, bB int32
	var e5, e6, e7, e8, e9, fa, aQ, fb, fc, fd, bC, fe, bD, ff, fg, bE int32
	var bF, ac, fh, fi, fj, fk, fl, fm, bG, fn, fo, ad, aR, fp, fq, fr int32
	var fs, ft, fu, fv, fw, bH, fx, fy, bI, fz, fA, fB, fC, fD, fE, fF int32
	var bJ, fG, fH, fI, bK, fJ, ae, fK, fL, fM, bL, bM, aS, bN, fN, E int32
	var af, ag, ah, ai, aj, fO, bO, fP, fQ, fR, fS, fT, aT, fU, fV, fW int32
	var aU, ak, F, fX, fY, fZ, f0, f1, f2, f3, G, f4, f5, bP, f6, bQ int32
	var f7, f8, al, f9, ga, am, gb, gc, bR, gd, H, ge, gf, an, gg, gh int32
	var gi, gj, gk, gl, ao, ap, aq, gm, gn, gp, gq, gr, gs, aV, gt, gu int32
	var gv, gw, gx, l, n, o, p, q, r, s, gy, gz, gA, gB, gC, gD int32
	var z, gE, gF, gG int32
	_, _, _ = dl, e2, gh
	I = 0
	bS = m.G1
	if bS == 2 {
		goto o
	}
	c = l0
	t = l1
	j = l2
	aW = I
	x = I
	y = I
p:
	b3 = m.G1
	if b3 == 2 {
		goto q
	}
	g = I
r:
	ca = m.G1
	if ca != 0 {
		goto s
	}
	A = base.B2i32(c == 0)
t:
	cb = m.G1
	if cb == 0 {
		goto u
	}
	as = A
v:
	cd = m.G1
	aX = 0
	if base.B2i32(cd == aX)|base.B2i32(g == aX) != 0 {
		goto w
	}
	f = as
x:
	cW = m.G1
	if cW == 0 {
		goto y
	}
	u = t
	e = x
	h = y
z:
	cY = m.G1
	if cY == 0 {
		goto A
	}
	Q = j
B:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 1) != 0 {
		goto C
	}
	T = c
D:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	br = T
F:
	eb = m.G1
	if eb == 0 {
		goto G
	}
	i = br
	v = Q
H:
	ec = m.G1
	if e != 0 {
		goto I
	}
	bs = 1
J:
	if bs != 0 {
		goto K
	}
	ac = u
L:
	fh = m.G1
	if base.B2i32(fh == 0)|base.B2i32(g == 5) != 0 {
		goto M
	}
	ae = i
N:
	fK = m.G1
	if base.B2i32(fK == 0)|base.B2i32(g == 6) != 0 {
		goto O
	}
	bL = ac
P:
	bM = ae
	aS = bL
	bN = v
Q:
	fN = m.G1
	if fN == 0 {
		goto R
	}
	E = bM
	af = aS
	ag = bN
	ah = f
	ai = e
	aj = h
c:
	fO = m.G1
	if base.B2i32(fO == 0)|base.B2i32(g == 7) != 0 {
		goto S
	}
T:
	gx = m.G1
	if gx == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 24
	bW = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(w)))
	bY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = bX
	t = b2
	j = bY
	aW = bZ
	x = b0
	y = b1
	goto p
a:
	gy = m.G2
	gz = *(*int32)(unsafe.Add(a, uint32(gy)))
	*(*int32)(unsafe.Add(a, uint32(gz))) = s
	gA = m.G2
	gB = m.G2
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	*(*int32)(unsafe.Add(a, uint32(gA))) = gC + 4
	gD = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(gD)))
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = r
	gE = m.G2
	gF = m.G2
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	*(*int32)(unsafe.Add(a, uint32(gE))) = gG + 24
	m.StepsLeft = b
	return 0
q:
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 - 4
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	g = b9
	goto r
s:
	A = aW
	goto t
u:
	if A != 0 {
		E = c
		af = t
		ag = j
		ah = A
		ai = x
		aj = y
		goto c
	}
	if c&3 != 0 {
		E = c
		af = t
		ag = j
		ah = A
		ai = x
		aj = y
		goto c
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	ar = cc & 8
	if ar != 0 {
		E = c
		af = t
		ag = j
		ah = ar
		ai = x
		aj = y
		goto c
	}
	as = ar
	goto v
w:
	at = 0
	ce = m.G1
	if ce == 2 {
		goto V
	}
	d = t
	aY = at
	aZ = at
W:
	cm = m.G1
	if cm == 2 {
		goto X
	}
	J = at
Y:
	ct = m.G1
	if ct == 0 {
		goto Z
	}
	K = aY
	B = aZ
aa:
	cv = m.G1
	if cv == 0 {
		goto ab
	}
	L = K
ac:
	cw = m.G1
	if cw == 0 {
		goto ad
	}
	ax = L
ae:
	cz = m.G1
	a2 = 0
	if base.B2i32(cz == a2)|base.B2i32(J == a2) != 0 {
		goto af
	}
	N = ax
ag:
	cC = m.G1
	if base.B2i32(cC == 0)&base.B2i32(N == 2) != 0 {
		az = d
		a5 = N
		goto ah
	}
	O = N
ai:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(J == 1) != 0 {
		goto aj
	}
	a4 = d
ak:
	P = a4
	ay = O
g:
	cG = m.G1
	if cG == 0 {
		goto al
	}
	az = P
	a5 = ay
ah:
	cH = m.G1
	if cH == 0 {
		goto am
	}
	aA = az
an:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(J == 2) != 0 {
		goto ao
	}
ap:
	cL = m.G1
	if cL == 0 {
		goto aq
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cV = m.G1
	if cV == 1 {
		l = c
		n = t
		o = j
		p = as
		q = x
		r = y
		s = 0
		goto a
	}
	f = a6
	goto x
V:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 12
	ci = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(au)))
	ck = *(*int32)(unsafe.Add(a, uint32(au)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(au)+4))
	d = cj
	aY = cl
	aZ = ck
	goto W
d:
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = aD
	cO = m.G2
	cP = m.G2
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cQ + 4
	cR = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aB
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = B
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 12
	a6 = 0
	goto h
X:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	J = cs
	goto Y
Z:
	cu = m.G0
	a0 = cu - 16
	m.G0 = a0
	K = base.B2i32(d&255 == 14)
	B = a0
	goto aa
ab:
	if K != 0 {
		P = d
		ay = K
		goto g
	}
	L = base.B2i32(d == 0)
	goto ac
ad:
	if L != 0 {
		aw = L
		goto e
	}
	av = d & 3
	if av != 0 {
		aw = av
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if cx&31 == 20 {
		P = d
		ay = av
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	cy = base.B2i32(a1&31 != 5)
	if a1&31 != 5 {
		aw = cy
		goto e
	}
	O = d
	goto ai
e:
	ax = aw
	goto ae
af:
	m.StepsLeft = b - 1
	cA = Fn7564(m, d, 5, 25250284, 3377)
	a = m.M
	b = m.StepsLeft
	cB = m.G1
	if cB == 1 {
		aB = d
		aC = ax
		aD = 0
		goto d
	}
	N = cA
	goto ag
aj:
	m.StepsLeft = b - 1
	cE = Fn9891(m, O)
	a = m.M
	b = m.StepsLeft
	a3 = 1
	cF = m.G1
	if cF == a3 {
		aB = d
		aC = O
		aD = a3
		goto d
	}
	a4 = cE
	goto ak
al:
	m.G0 = B + 16
	a6 = P
	goto h
am:
	*(*int32)(unsafe.Add(a, uint32(B))) = az
	cI = *(*int32)(unsafe.Add(a, _consts[14]))
	aA = cI
	goto an
ao:
	m.StepsLeft = b - 1
	Fn4979(m, aA, 25250227, B)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		aB = aA
		aC = a5
		aD = 2
		goto d
	}
	goto ap
aq:
	base.Wasm_trap_unreachable()
	for {
	}
y:
	cX = *(*int32)(unsafe.Add(a, uint32(c)))
	a7 = 2
	u = a7
	e = cX & 33554432
	h = base.B2i32(j != a7)
	goto z
A:
	if h != 0 {
		i = c
		v = j
		goto H
	}
	a8 = base.B2i32(e == 0)
	if e == 0 {
		bM = c
		aS = u
		bN = a8
		goto Q
	}
	Q = a8
	goto B
C:
	a9 = 0
	c0 = m.G1
	if c0 == 2 {
		goto ar
	}
	k = c
	bb = a9
as:
	c7 = m.G1
	if c7 == 2 {
		goto at
	}
	R = a9
au:
	de = m.G1
	if de == 0 {
		goto av
	}
	C = bb
aw:
	dg = m.G1
	if C != 0 {
		goto ax
	}
	bc = 1
ay:
	if bc != 0 {
		goto az
	}
	bf = C
aA:
	dp = m.G1
	if base.B2i32(dp == 0)|base.B2i32(R == 2) != 0 {
		goto aB
	}
	bg = k
aC:
	ds = m.G1
	if ds == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bj = 1
	dC = m.G1
	if dC == bj {
		l = c
		n = u
		o = Q
		p = f
		q = e
		r = h
		s = bj
		goto a
	}
	T = bi
	goto D
ar:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 8
	c4 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ba)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	k = c5
	bb = c6
	goto as
f:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = aG
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = k
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = aF
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 8
	bi = 0
	goto i
at:
	c8 = m.G2
	c9 = m.G2
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	*(*int32)(unsafe.Add(a, uint32(c8))) = da - 4
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	R = dd
	goto au
av:
	df = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	C = df & 2
	goto aw
ax:
	bc = dg
	goto ay
az:
	dh = m.G1
	bd = 0
	if base.B2i32(dh == bd)|base.B2i32(R == bd) != 0 {
		goto aE
	}
	S = C
aF:
	dk = m.G1
	if base.B2i32(dk == 0)|base.B2i32(R == 1) != 0 {
		goto aG
	}
aH:
	dn = m.G1
	if dn == 0 {
		goto aI
	}
aJ:
	bf = S
	goto aA
aE:
	m.StepsLeft = b - 1
	di = Fn5893(m)
	a = m.M
	b = m.StepsLeft
	dj = m.G1
	if dj == 1 {
		aF = C
		aG = 0
		goto f
	}
	S = di
	goto aF
aG:
	m.StepsLeft = b - 1
	dl = Fn10599(m, k, 3633, S)
	a = m.M
	b = m.StepsLeft
	be = 1
	dm = m.G1
	if dm == be {
		aF = S
		aG = be
		goto f
	}
	goto aH
aI:
	do = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = do | 33554432
	goto aJ
aB:
	m.StepsLeft = b - 1
	dq = Fn10583(m, k, 3633)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		aF = bf
		aG = 2
		goto f
	}
	bg = dq
	goto aC
aD:
	bi = bg
	goto i
E:
	aH = 0
	dE = m.G1
	if dE == 2 {
		goto aK
	}
	aI = T
	aJ = f
	bk = aH
	bl = aH
aL:
	dN = m.G1
	if dN == 2 {
		goto aM
	}
	bm = aH
aN:
	dU = m.G1
	if dU == 0 {
		goto aO
	}
	V = aJ
	W = bk
	aK = bl
aP:
	dW = m.G1
	bn = 0
	if base.B2i32(dW == bn)|base.B2i32(bm == bn) != 0 {
		goto aQ
	}
	bo = V
aR:
	dZ = m.G1
	if dZ == 0 {
		goto aS
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ea = m.G1
	if ea == 1 {
		l = T
		n = u
		o = Q
		p = f
		q = e
		r = h
		s = 2
		goto a
	}
	br = bq
	goto F
aK:
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH - 16
	dI = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = *(*int32)(unsafe.Add(a, uint32(U)))
	dK = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dM = *(*int32)(unsafe.Add(a, uint32(U)+12))
	aI = dJ
	aJ = dK
	bk = dL
	bl = dM
	goto aL
aT:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aI
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = V
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = aK
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 16
	bq = 0
	goto j
aM:
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ - 4
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	bm = dT
	goto aN
aO:
	dV = m.G0
	D = dV - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = aJ
	V = D + 12
	W = D
	aK = D + 8
	goto aP
aQ:
	m.StepsLeft = b - 1
	dX = Fn5921(m, aI, V, aK)
	a = m.M
	b = m.StepsLeft
	dY = m.G1
	if dY == 1 {
		goto aT
	}
	bo = dX
	goto aR
aS:
	d0 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	m.G0 = W + 16
	if bo != 0 {
		goto aU
	}
	aL = 10
aV:
	if aL == 10 {
		goto aW
	}
	bp = aL
aX:
	bq = bp
	goto j
aU:
	aL = d0
	goto aV
aW:
	bp = 2
	goto aX
G:
	m.StepsLeft = b
	return 2
I:
	bs = ec
	goto J
K:
	ed = m.G1
	if base.B2i32(ed == 0)|base.B2i32(g == 3) != 0 {
		goto aY
	}
	Z = u
aZ:
	eJ = m.G1
	if base.B2i32(eJ == 0)|base.B2i32(g == 4) != 0 {
		goto a0
	}
	bD = Z
a1:
	ff = m.G1
	if ff == 0 {
		goto a2
	}
	bF = bD
a3:
	ac = bF
	goto L
aY:
	bt = 0
	ee = m.G1
	if ee == 2 {
		goto a4
	}
	bu = bt
a5:
	el = m.G1
	if el == 2 {
		goto a6
	}
	bv = bt
a7:
	es = m.G1
	if es == 0 {
		goto a8
	}
	Y = bu
a9:
	eu = m.G1
	bw = 0
	if base.B2i32(eu == bw)|base.B2i32(bv == bw) != 0 {
		goto ba
	}
	aM = Y
bb:
	ex = m.G1
	if ex == 0 {
		goto bc
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	eI = m.G1
	if eI == 1 {
		l = i
		n = u
		o = v
		p = f
		q = e
		r = h
		s = 3
		goto a
	}
	Z = by
	goto aZ
a4:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bu = ek
	goto a5
bd:
	ey = m.G2
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = 0
	eA = m.G2
	eB = m.G2
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	bx = 4
	*(*int32)(unsafe.Add(a, uint32(eA))) = eC + bx
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eE))) = Y
	eF = m.G2
	eG = m.G2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	*(*int32)(unsafe.Add(a, uint32(eF))) = eH + bx
	by = 0
	goto k
a6:
	em = m.G2
	en = m.G2
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	*(*int32)(unsafe.Add(a, uint32(em))) = eo - 4
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	bv = er
	goto a7
a8:
	et = *(*int32)(unsafe.Add(a, _consts[28]))
	Y = et
	goto a9
ba:
	m.StepsLeft = b - 1
	ev = Fn5542(m, Y, 8, 40)
	a = m.M
	b = m.StepsLeft
	ew = m.G1
	if ew == 1 {
		goto bd
	}
	aM = ev
	goto bb
bc:
	*(*int64)(unsafe.Add(a, uint32(aM+12))) = 2
	by = aM
	goto k
a0:
	eK = m.G1
	if eK == 2 {
		goto be
	}
	aa = i
	aO = 3633
	ab = Z
bf:
	eS = m.G1
	if eS == 2 {
		goto bg
	}
	aP = 0
bh:
	eZ = m.G1
	bz = 0
	if base.B2i32(eZ == bz)|base.B2i32(aP == bz) != 0 {
		goto bi
	}
bj:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(aP == 1) != 0 {
		goto bk
	}
bl:
	e4 = m.G1
	if e4 == 0 {
		goto bm
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	fe = m.G1
	if fe == 1 {
		l = i
		n = Z
		o = v
		p = f
		q = e
		r = h
		s = 4
		goto a
	}
	bD = bC
	goto a1
be:
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN - 12
	eO = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(eO)))
	eP = *(*int32)(unsafe.Add(a, uint32(aN)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	eR = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	aa = eP
	aO = eQ
	ab = eR
	goto bf
m:
	e5 = m.G2
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	*(*int32)(unsafe.Add(a, uint32(e6))) = bB
	e7 = m.G2
	e8 = m.G2
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e9 + 4
	fa = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aa
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = ab
	fb = m.G2
	fc = m.G2
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fd + 12
	bC = 0
	goto l
bg:
	eT = m.G2
	eU = m.G2
	eV = *(*int32)(unsafe.Add(a, uint32(eU)))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eV - 4
	eW = m.G2
	eX = *(*int32)(unsafe.Add(a, uint32(eW)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	aP = eY
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn10596(m, aa)
	a = m.M
	b = m.StepsLeft
	e0 = m.G1
	if e0 == 1 {
		bB = 0
		goto m
	}
	goto bj
bk:
	m.StepsLeft = b - 1
	e2 = Fn10600(m, aa, aO, ab)
	a = m.M
	b = m.StepsLeft
	bA = 1
	e3 = m.G1
	if e3 == bA {
		bB = bA
		goto m
	}
	goto bl
bm:
	bC = ab
	goto l
a2:
	fg = *(*int32)(unsafe.Add(a, uint32(i)))
	bE = fg | 33554432
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	bF = bE
	goto a3
M:
	fi = m.G1
	if fi == 2 {
		goto bn
	}
	ad = i
	aR = 3633
bo:
	fp = m.G1
	fq = m.G1
	if fq == 2 {
		goto bp
	}
	bH = 0
bq:
	if base.B2i32(fp == 0)|base.B2i32(bH == 0) != 0 {
		goto br
	}
	bI = ad
bs:
	fz = m.G1
	if fz == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fJ = m.G1
	if fJ == 1 {
		l = i
		n = ac
		o = v
		p = f
		q = e
		r = h
		s = 5
		goto a
	}
	ae = bK
	goto N
bn:
	fj = m.G2
	fk = m.G2
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	*(*int32)(unsafe.Add(a, uint32(fj))) = fl - 8
	fm = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(fm)))
	fn = *(*int32)(unsafe.Add(a, uint32(bG)))
	fo = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	ad = fn
	aR = fo
	goto bo
bu:
	fA = m.G2
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	*(*int32)(unsafe.Add(a, uint32(fB))) = 0
	fC = m.G2
	fD = m.G2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(fC))) = fE + 4
	fF = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = ad
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = aR
	fG = m.G2
	fH = m.G2
	fI = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fI + 8
	bK = 0
	goto n
bp:
	fr = m.G2
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	*(*int32)(unsafe.Add(a, uint32(fr))) = ft - 4
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	bH = fw
	goto bq
br:
	m.StepsLeft = b - 1
	fx = Fn10580(m, ad, aR, 2)
	a = m.M
	b = m.StepsLeft
	fy = m.G1
	if fy == 1 {
		goto bu
	}
	bI = fx
	goto bs
bt:
	bK = bI
	goto n
O:
	m.StepsLeft = b - 1
	fL = Fn5930(m, ae, f, v)
	a = m.M
	b = m.StepsLeft
	fM = m.G1
	if fM == 1 {
		l = ae
		n = ac
		o = v
		p = f
		q = e
		r = h
		s = 6
		goto a
	}
	bL = fL
	goto P
R:
	m.StepsLeft = b
	return aS
S:
	bO = 0
	fP = m.G1
	if fP == 2 {
		goto bv
	}
	aU = E
	ak = 25196311
	F = bO
bw:
	fX = m.G1
	if fX == 2 {
		goto bx
	}
	G = bO
by:
	f4 = m.G1
	if f4 == 0 {
		goto bz
	}
bA:
	f6 = m.G1
	bQ = 0
	if base.B2i32(f6 == bQ)|base.B2i32(G == bQ) != 0 {
		goto bB
	}
	al = F
bC:
	f9 = m.G1
	if f9 == 0 {
		goto bD
	}
	am = ak
bE:
	gb = m.G1
	if base.B2i32(gb == 0)|base.B2i32(G == 1) != 0 {
		goto bF
	}
	H = al
bG:
	ge = m.G1
	if ge == 0 {
		goto bH
	}
	an = am
bI:
	gg = m.G1
	if base.B2i32(gg == 0)|base.B2i32(G == 2) != 0 {
		goto bJ
	}
bK:
	gj = m.G1
	if base.B2i32(gj == 0)|base.B2i32(G == 3) != 0 {
		goto bL
	}
bM:
	gl = m.G1
	if gl == 0 {
		goto bN
	}
bO:
	gw = m.G1
	if gw == 1 {
		l = E
		n = af
		o = ag
		p = ah
		q = ai
		r = aj
		s = 7
		goto a
	}
	goto T
bv:
	fQ = m.G2
	fR = m.G2
	fS = *(*int32)(unsafe.Add(a, uint32(fR)))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fS - 12
	fT = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = *(*int32)(unsafe.Add(a, uint32(aT)))
	fV = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	fW = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aU = fU
	ak = fV
	F = fW
	goto bw
b:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = aq
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = ap
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 12
	goto bO
bx:
	fY = m.G2
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	*(*int32)(unsafe.Add(a, uint32(fY))) = f0 - 4
	f1 = m.G2
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	G = f3
	goto by
bz:
	f5 = m.G0
	bP = f5 - 16
	m.G0 = bP
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = F
	goto bA
bB:
	m.StepsLeft = b - 1
	f7 = Fn9304(m, ak, F)
	a = m.M
	b = m.StepsLeft
	f8 = m.G1
	if f8 == 1 {
		ao = ak
		ap = F
		aq = 0
		goto b
	}
	al = f7
	goto bC
bD:
	ga = *(*int32)(unsafe.Add(a, _consts[75]))
	am = ga
	goto bE
bF:
	m.StepsLeft = b - 1
	gc = Fn4983(m, am, al)
	a = m.M
	b = m.StepsLeft
	bR = 1
	gd = m.G1
	if gd == bR {
		ao = am
		ap = al
		aq = bR
		goto b
	}
	H = gc
	goto bG
bH:
	gf = *(*int32)(unsafe.Add(a, _consts[76]))
	an = gf
	goto bI
bJ:
	m.StepsLeft = b - 1
	gh = Fn10599(m, H, an, aU)
	a = m.M
	b = m.StepsLeft
	gi = m.G1
	if gi == 1 {
		ao = an
		ap = H
		aq = 2
		goto b
	}
	goto bK
bL:
	m.StepsLeft = b - 1
	Fn5150(m, H)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		ao = an
		ap = H
		aq = 3
		goto b
	}
	goto bM
bN:
	base.Wasm_trap_unreachable()
	for {
	}
U:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aw, ax, ay, az, aA, e, aB, aC, aD, aE, aF, aG, aH, aI, T int32
	var h, E, F, U, V, W, X, aJ, aK, aL, aM, aN, aO, aP, l, aQ int32
	var Y, aR, aS, G, i, aT, aU, p, aV, d, aW, aX, q, aY, r, aZ int32
	var Z, s, a0, H, j, aa, ab, ac, ad, I, ae, af, ag, J, ah, ai int32
	var a1, n, K, L, o, t, N, a2, aj, u, a3, a4, a5, a6, a7, v int32
	var a8, a9, ba, bb, w, O, ak, al, bc, bd, be, bf, bg, bh, bi, am int32
	var bj, bk, bl, P, Q, bm, an, bn, bo, ao, bp, bq, br, bs, bt, bu int32
	var bv, x, bw, bx, by, ap, bz, c, bA, aq, bB, bC, k, bD, ar, R int32
	var S, bE, as, bF, bG, y, bH, bI, bJ, bK, bL, bM, bN, at, bO, au int32
	var z, bP, bQ, bR, av, A, bS, B, C, D, bT, bU, bV, bW, bX, bY int32
	var f, bZ, b0, b1 int32
	var b2 int64
	g = 0
	aw = m.G1
	if aw == 2 {
		goto i
	}
	T = l0
	h = l1
	E = l2
	F = g
	U = g
	V = g
	W = g
	X = g
j:
	aJ = m.G1
	if aJ == 2 {
		goto k
	}
	l = g
l:
	aQ = m.G1
	if aQ == 0 {
		goto m
	}
	G = T
	i = U
n:
	aT = m.G1
	if aT == 0 {
		goto o
	}
	p = G
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	L = p
	o = V
	t = W
	N = X
r:
	a2 = m.G1
	aj = 0
	if base.B2i32(a2 == aj)|base.B2i32(l == aj) != 0 {
		goto s
	}
	c = L
t:
	bA = m.G1
	if bA == 0 {
		goto u
	}
	S = F
v:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(l == 1) != 0 {
		goto w
	}
x:
	bG = m.G1
	if bG != 0 {
		goto y
	}
	y = base.B2i32(c == 0)
z:
	bH = m.G1
	if bH == 0 {
		goto A
	}
B:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(l == 2) != 0 {
		goto C
	}
a:
	bL = m.G1
	if base.B2i32(bL == 0)|base.B2i32(l == 3) != 0 {
		goto D
	}
	at = c
E:
	bO = m.G1
	if bO == 0 {
		goto F
	}
	z = at
f:
	bP = m.G1
	if bP == 0 {
		goto G
	}
	av = i
H:
	A = av
e:
	bS = m.G1
	if bS == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 32
	aA = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	aC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	T = aB
	h = aI
	E = aC
	F = aD
	U = aE
	V = aF
	W = aG
	X = aH
	goto j
b:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = D
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = N
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 32
	m.StepsLeft = b
	return 0
k:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	l = aP
	goto l
m:
	Y = 0
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	G = base.B2i32(aS == Y)
	i = Y
	goto n
o:
	if G != 0 {
		A = i
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h+12)))
	p = aU
	goto p
q:
	if p != 0 {
		z = p
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aW = base.B2i32(d == 0)
	if d == 0 {
		A = i
		goto e
	}
	if d&3 == 0 {
		j = d
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aX == 0 {
		goto J
	}
	q = d + 1
	if q&3 == 0 {
		j = q
		goto c
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aY == 0 {
		n = q
		goto d
	}
	r = d + 2
	if r&3 == 0 {
		j = r
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aZ == 0 {
		n = r
		goto d
	}
	Z = 3
	s = d + Z
	if s&Z == 0 {
		j = s
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if a0 == 0 {
		n = s
		goto d
	}
	H = d + 4
	if H&3 != 0 {
		n = H
		goto d
	}
	j = H
c:
	aa = j - 5
	ab = j - 4
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = 4
	ad = aa + ac
	I = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = I
		goto K
	}
	ag = ad
	J = I
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = 1
	ai = ag + ah
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if a1 != 0 {
		ag = ai
		J = J + ah
		goto L
	}
	n = ai
d:
	K = n - d
M:
	L = aW
	o = K
	t = K + 10
	N = d
	goto r
J:
	K = 0
	goto M
s:
	u = 0
	a3 = m.G1
	if a3 == 2 {
		goto N
	}
	w = u
	O = t
	ak = u
	al = u
O:
	bc = m.G1
	if bc == 2 {
		goto P
	}
	am = u
Q:
	bj = m.G1
	if bj == 0 {
		goto R
	}
	P = ak
	Q = al
S:
	bm = m.G1
	an = 0
	if base.B2i32(bm == an)|base.B2i32(am == an) != 0 {
		goto T
	}
	ao = w
U:
	bp = m.G1
	if bp == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bz = m.G1
	if bz == 1 {
		B = L
		C = F
		D = 0
		goto b
	}
	c = ap
	goto t
N:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 16
	a7 = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	a9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(v)+12))
	w = a8
	O = a9
	ak = bb
	al = ba
	goto O
W:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = P
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 16
	ap = 0
	goto g
P:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	am = bi
	goto Q
R:
	bk = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	bl = Fn4522(m)
	a = m.M
	b = m.StepsLeft
	P = bk
	Q = bl
	goto S
T:
	m.StepsLeft = b - 1
	bn = Fn9412(m, P, w, O, Q)
	a = m.M
	b = m.StepsLeft
	bo = m.G1
	if bo == 1 {
		goto W
	}
	ao = bn
	goto U
V:
	ap = ao
	goto g
u:
	aq = c + 16
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bB&32 != 0 {
		goto X
	}
	k = aq
Y:
	bD = int32(*(*uint16)(unsafe.Add(a, _consts[77])))
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(bD)
	b2 = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(k))) = b2
	if o == 0 {
		R = k
		goto h
	}
	if o == 0 {
		R = k
		goto h
	}
	ar = k + 10
	base.MemoryCopy(m, ar, N, o)
	R = ar
h:
	S = R
	goto v
X:
	bC = *(*int32)(unsafe.Add(a, uint32(aq)))
	k = bC
	goto Y
w:
	m.StepsLeft = b - 1
	Fn9453(m, c, t)
	a = m.M
	b = m.StepsLeft
	as = 1
	bF = m.G1
	if bF == as {
		B = c
		C = S
		D = as
		goto b
	}
	goto x
y:
	y = S
	goto z
A:
	if y != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bI&8 != 0 {
		goto a
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn10498(m, c)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		B = c
		C = y
		D = 2
		goto b
	}
	goto a
D:
	m.StepsLeft = b - 1
	bM = Fn7161(m, c)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		B = c
		C = y
		D = 3
		goto b
	}
	at = bM
	goto E
F:
	au = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if au != 0 {
		z = au
		goto f
	}
	m.StepsLeft = b
	return 0
G:
	bQ = *(*int32)(unsafe.Add(a, uint32(z+44)))
	if bQ != 1 {
		A = i
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(z+4)))
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	av = 1
	goto H
I:
	m.StepsLeft = b
	return A
}
func Fn10418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var af, aW, aX, aY, aZ, a0, w, a1, a2, a3, a4, a5, h, e, i, c int32
	var ag, a6, a7, a8, a9, ba, bb, bc, j, bd, H, be, s, bf, bg, bh int32
	var k, bi, ah, bj, bk, f, bl, bm, ai, bn, g, bo, I, bp, aj, P int32
	var x, bq, ak, br, bs, bt, bu, bv, al, bw, bx, J, am, by, Q, bz int32
	var bA, bB, bC, bD, bE, bF, bG, an, bH, bI, R, bJ, ao, bK, bL, S int32
	var bM, bN, bO, bP, bQ, bR, ap, bS, bT, bU, aq, bV, T, bW, bX, bY int32
	var ar, bZ, b0, K, y, z, b1, b2, b3, U, b4, as, V, b5, t, b6 int32
	var b7, b8, b9, ca, u, cb, cc, cd, ce, cf, cg, d, at, W, au, av int32
	var aw, ch, ci, cj, ck, cl, cm, cn, ax, co, cp, cq, ay, az, aA, cr int32
	var X, aB, Y, cs, aC, aD, L, A, Z, aE, ct, cu, cv, aa, cw, aF int32
	var cx, cy, cz, aG, aH, cA, ab, aI, cB, cC, cD, aJ, cE, cF, cG, cH int32
	var cI, cJ, cK, cL, v, cM, cN, cO, cP, aK, aL, aM, cQ, B, C, D int32
	var E, F, cR, aN, cS, cT, cU, cV, cW, aO, cX, cY, ac, N, cZ, c0 int32
	var c1, c2, c3, c4, c5, aP, c6, c7, aQ, c8, aR, c9, da, db, dc, dd int32
	var de, df, dg, aS, dh, di, dj, dk, dl, O, ad, ae, aT, aU, dm, dn int32
	var do, aV, dp, l, n, o, p, q, r, dq, dr, ds, dt, du, dv, G int32
	var dw, dx, dy int32
	af = 0
	aW = m.G1
	if aW == 2 {
		goto g
	}
	h = l0
	e = l1
	i = l2
	c = l3
	ag = af
h:
	a6 = m.G1
	if a6 == 2 {
		goto i
	}
	j = af
j:
	bd = m.G1
	if bd != 0 {
		goto k
	}
	H = base.B2i32(c == 2)
l:
	be = m.G1
	if be == 0 {
		goto m
	}
	s = H
n:
	bf = m.G1
	if bf == 0 {
		goto o
	}
	k = s
p:
	bi = m.G1
	ah = 0
	if base.B2i32(bi == ah)|base.B2i32(j == ah) != 0 {
		goto q
	}
	f = c
r:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	g = i
t:
	bo = m.G1
	if bo != 0 {
		goto u
	}
	I = base.B2i32(g == 0)
v:
	bp = m.G1
	if bp == 0 {
		goto w
	}
	P = I
	x = e
x:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(j == 2) != 0 {
		goto y
	}
	T = P
z:
	bW = m.G1
	if bW == 0 {
		goto A
	}
	K = T
	y = x
	z = f
B:
	b1 = m.G1
	if base.B2i32(b1 == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
	U = K
D:
	b4 = m.G1
	if b4 == 0 {
		goto E
	}
	V = U
F:
	b5 = m.G1
	if base.B2i32(b5 == 0)|base.B2i32(j == 4) != 0 {
		goto G
	}
H:
	aK = V
	aL = y
	aM = z
I:
	cQ = m.G1
	if cQ == 0 {
		goto J
	}
	B = aK
	C = aL
	D = g
	E = aM
	F = k
b:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(j == 5) != 0 {
		goto K
	}
L:
	dl = m.G1
	if dl == 0 {
		goto M
	}
	O = B
	ad = C
	ae = D
	aT = E
	aU = F
N:
	dm = m.G1
	if base.B2i32(dm == 0)|base.B2i32(j == 6) != 0 {
		goto O
	}
	aV = O
P:
	dp = m.G1
	if dp == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ - 20
	a0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	a2 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = a1
	e = a5
	i = a2
	c = a3
	ag = a4
	goto h
a:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = r
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(G))) = l
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = q
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 20
	m.StepsLeft = b
	return 0
i:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	j = bc
	goto j
k:
	H = ag
	goto l
m:
	if H != 0 {
		O = h
		ad = e
		ae = i
		aT = c
		aU = H
		goto N
	}
	s = base.B2i32(c == 0)
	goto n
o:
	if s != 0 {
		B = h
		C = e
		D = i
		E = c
		F = s
		goto b
	}
	if c&3 != 0 {
		B = h
		C = e
		D = i
		E = c
		F = s
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg&2079 != 2056 {
		B = h
		C = e
		D = i
		E = c
		F = s
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, _consts[79]))
	k = bh
	goto p
q:
	m.StepsLeft = b - 1
	bj = Fn5914(m, c, k)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		l = h
		n = e
		o = i
		p = c
		q = k
		r = 0
		goto a
	}
	f = bj
	goto r
s:
	m.StepsLeft = b - 1
	bm = Fn10389(m, h, e, i)
	a = m.M
	b = m.StepsLeft
	ai = 1
	bn = m.G1
	if bn == ai {
		l = h
		n = e
		o = i
		p = f
		q = k
		r = ai
		goto a
	}
	g = bm
	goto t
u:
	I = h
	goto v
w:
	if I != 0 {
		aK = I
		aL = e
		aM = f
		goto I
	}
	aj = base.B2i32(f != 2)
	if aj != 0 {
		P = aj
		x = f + 16
		goto x
	}
	m.StepsLeft = b
	return g
y:
	ak = 0
	br = m.G1
	if br == 2 {
		goto R
	}
	J = f
	am = ak
S:
	by = m.G1
	if by != 0 {
		goto T
	}
	Q = 0
U:
	bz = m.G1
	bA = m.G1
	if bA == 2 {
		goto V
	}
	an = ak
W:
	if base.B2i32(bz == 0)|base.B2i32(an == 0) != 0 {
		goto X
	}
	R = J
Y:
	bJ = m.G1
	if bJ == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bV = m.G1
	if bV == 1 {
		l = P
		n = x
		o = g
		p = f
		q = k
		r = 2
		goto a
	}
	T = aq
	goto z
aa:
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 4
	bR = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = J
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = Q
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 8
	aq = 0
	goto c
R:
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu - 8
	bv = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bv)))
	bw = *(*int32)(unsafe.Add(a, uint32(al)))
	bx = *(*int32)(unsafe.Add(a, uint32(al)+4))
	J = bw
	am = bx
	goto S
T:
	Q = am
	goto U
V:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 4
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	an = bG
	goto W
X:
	m.StepsLeft = b - 1
	bH = Fn4504(m, J)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto aa
	}
	R = bH
	goto Y
Z:
	if R < 0 {
		S = Q
		goto d
	}
	ao = R & 16777215
	bK = *(*int32)(unsafe.Add(a, _consts[18]))
	if bK <= ao {
		S = 0
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ao<<4)+uint32(_consts[19])))
	S = bL
d:
	aq = S
	goto c
A:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	if bX&32 != 0 {
		goto ab
	}
	ar = x
ac:
	bZ = *(*int32)(unsafe.Add(a, uint32(f+12)))
	b0 = *(*int32)(unsafe.Add(a, uint32(T+4)))
	K = b0
	y = ar
	z = bZ
	goto B
ab:
	bY = *(*int32)(unsafe.Add(a, uint32(x)))
	ar = bY
	goto ac
C:
	m.StepsLeft = b - 1
	b2 = Fn10415(m, g, y, z, K)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		l = K
		n = y
		o = g
		p = z
		q = k
		r = 3
		goto a
	}
	U = b2
	goto D
E:
	as = base.B2i32(U == -1)
	if as != 0 {
		V = as
		goto F
	}
	m.StepsLeft = b
	return g
G:
	t = 0
	b6 = m.G1
	if b6 == 2 {
		goto ad
	}
	d = g
	at = t
	W = t
	au = t
	av = t
	aw = t
ae:
	ch = m.G1
	if ch == 2 {
		goto af
	}
	ax = t
ag:
	co = m.G1
	if co == 0 {
		goto ah
	}
	X = at
	aB = W
	Y = aw
ai:
	cs = m.G1
	if cs == 0 {
		goto aj
	}
	aC = X
	aD = aB
	L = av
ak:
	A = aC
	Z = aD
	aE = au
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = m.G1
	if ct == 0 {
		goto am
	}
	aa = aE
an:
	cw = m.G1
	aF = 0
	if base.B2i32(cw == aF)|base.B2i32(ax == aF) != 0 {
		goto ao
	}
ap:
	cy = m.G1
	if cy == 0 {
		goto aq
	}
e:
	cC = m.G1
	if cC == 0 {
		goto ar
	}
f:
	cP = m.G1
	if cP == 1 {
		l = V
		n = y
		o = g
		p = z
		q = k
		r = 4
		goto a
	}
	goto H
ad:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 24
	ca = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ca)))
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	cc = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(u)+12))
	ce = *(*int32)(unsafe.Add(a, uint32(u)+16))
	cf = *(*int32)(unsafe.Add(a, uint32(u)+20))
	cg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d = cb
	at = cg
	W = cc
	au = cd
	av = ce
	aw = cf
	goto ae
as:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = 0
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(v))) = d
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = Y
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 24
	goto f
af:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	ax = cn
	goto ag
ah:
	cp = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if cp != 0 {
		goto at
	}
	az = W
au:
	aA = d + 60
	cr = *(*int32)(unsafe.Add(a, uint32(aA)))
	X = base.B2i32(cr <= 0)
	aB = az
	Y = aA
	goto ai
at:
	cq = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ay = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.StepsLeft = b - 1
	Fn5740(m, cq, ay)
	a = m.M
	b = m.StepsLeft
	az = ay
	goto au
aj:
	if X != 0 {
		goto e
	}
	aC = 16
	aD = 0
	L = d + 48
	goto ak
am:
	cu = *(*int32)(unsafe.Add(a, uint32(L)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+A-16)))
	aa = cv
	goto an
ao:
	m.StepsLeft = b - 1
	Fn10396(m, aa)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		goto as
	}
	goto ap
aq:
	cz = *(*int32)(unsafe.Add(a, uint32(L)))
	aG = cz + A
	aH = *(*int32)(unsafe.Add(a, uint32(aG-12)))
	cA = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.StepsLeft = b - 1
	Fn5740(m, aH, cA-aH)
	a = m.M
	b = m.StepsLeft
	ab = Z + 1
	aI = *(*int32)(unsafe.Add(a, uint32(Y)))
	cB = base.B2i32(ab < aI)
	if ab < aI {
		A = A + 24
		Z = ab
		aE = cB
		goto al
	}
	goto e
ar:
	cD = *(*int32)(unsafe.Add(a, uint32(d+44)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d+32)))
	m.StepsLeft = b - 1
	Fn5740(m, aJ, cD-aJ)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(d+48)))
	cF = *(*int32)(unsafe.Add(a, uint32(d+56)))
	m.StepsLeft = b - 1
	Fn5740(m, cE, cF*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5740(m, d, 108)
	a = m.M
	b = m.StepsLeft
	goto f
J:
	m.StepsLeft = b
	return 0
K:
	aN = 0
	cS = m.G1
	if cS == 2 {
		goto av
	}
	ac = 25246571
	N = aN
aw:
	cZ = m.G1
	if cZ == 2 {
		goto ax
	}
	aP = aN
ay:
	c6 = m.G1
	if c6 == 0 {
		goto az
	}
aA:
	c8 = m.G1
	aR = 0
	if base.B2i32(c8 == aR)|base.B2i32(aP == aR) != 0 {
		goto aB
	}
aC:
	da = m.G1
	if da == 0 {
		goto aD
	}
aE:
	dk = m.G1
	if dk == 1 {
		l = B
		n = C
		o = D
		p = E
		q = F
		r = 5
		goto a
	}
	goto L
av:
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV - 8
	cW = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cW)))
	cX = *(*int32)(unsafe.Add(a, uint32(aO)))
	cY = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	ac = cX
	N = cY
	goto aw
aF:
	db = m.G2
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = 0
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df + 4
	dg = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(dg)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = ac
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = N
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 8
	goto aE
ax:
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 - 4
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	aP = c5
	goto ay
az:
	c7 = m.G0
	aQ = c7 - 16
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ)+12)) = N
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5007(m, ac, N)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aF
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	m.StepsLeft = b - 1
	dn = Fn10389(m, O, ad, ae)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		l = O
		n = ad
		o = ae
		p = aT
		q = aU
		r = 6
		goto a
	}
	aV = dn
	goto P
Q:
	m.StepsLeft = b
	return aV
}
func Fn10568(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aA, aB, aC, aD, aE, g, aF, aG, aH, aI, aJ, aK, c, V, F int32
	var W, l, h, aL, aM, aN, aO, aP, aQ, aR, r, aS, aT, X, aU, s int32
	var d, aV, G, Y, H, aW, Z, I, aX, aY, aZ, a0, a1, aa, a2, a3 int32
	var ab, ac, a4, a5, a6, a7, a8, a9, ba, ad, bb, bc, ae, bd, t, u int32
	var be, bf, af, v, bg, ag, bh, bi, ah, J, bj, bk, bl, bm, bn, bo int32
	var bp, ai, bq, br, bs, aj, bt, e, bu, bv, ak, bw, al, i, w, bx int32
	var x, by, bz, y, n, o, bA, bB, am, bC, z, bD, an, bE, ao, ap int32
	var j, A, B, C, aq, bF, ar, K, L, N, p, bG, as, bH, D, O int32
	var bI, at, au, av, bJ, E, P, bK, bL, bM, aw, bN, ax, bO, q, bP int32
	var ay, az, bQ, Q, R, S, T, U, bR, bS, bT, bU, bV, bW, k, bX int32
	var bY, bZ int32
	f = 0
	aA = m.G1
	if aA == 2 {
		goto g
	}
	c = l0
	V = f
	F = f
	W = f
	l = f
	h = f
h:
	aL = m.G1
	if aL == 2 {
		goto i
	}
	r = f
j:
	aS = m.G1
	if aS == 0 {
		goto k
	}
	s = V
	d = W
l:
	aV = m.G1
	if aV == 0 {
		goto m
	}
	H = s
n:
	aW = m.G1
	Z = 0
	if base.B2i32(aW == Z)|base.B2i32(r == Z) != 0 {
		goto o
	}
	e = F
p:
	bu = m.G1
	if bu == 0 {
		goto q
	}
	i = H
	w = l
r:
	bx = m.G1
	if bx == 0 {
		goto s
	}
	y = e
	n = w
	o = h
t:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(r == 1) != 0 {
		goto u
	}
	z = y
v:
	bD = m.G1
	if bD == 0 {
		goto w
	}
	ao = i
	ap = z
x:
	j = ao
	A = ap
	B = n
	C = o
a:
	if j != 0 {
		goto y
	}
	aq = c + 16
z:
	bF = m.G1
	if bF != 0 {
		goto A
	}
	ar = aq
B:
	K = j
	L = B
	N = C
	p = ar
c:
	bG = m.G1
	if bG == 0 {
		goto C
	}
	D = K
	O = L
D:
	bI = m.G1
	if D != 0 {
		goto E
	}
	at = 1
F:
	if at != 0 {
		goto G
	}
	az = D
H:
	bQ = m.G1
	if bQ == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 24
	aE = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = aF
	V = aK
	F = aJ
	W = aG
	l = aH
	h = aI
	goto h
b:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = U
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 4
	bW = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = S
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = T
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 24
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
	r = aR
	goto j
k:
	aT = m.G0
	X = aT - 16
	m.G0 = X
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	s = base.B2i32(aU&1 == 0)
	d = X
	goto l
m:
	if s == 0 {
		goto J
	}
	Y = s
K:
	K = Y
	L = l
	N = h
	p = c + 16
	goto c
L:
	H = G
	goto n
J:
	G = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if G != 0 {
		goto L
	}
	Y = G
	goto K
o:
	I = 0
	aX = m.G1
	if aX == 2 {
		goto M
	}
	ab = I
	ac = I
N:
	a4 = m.G1
	if a4 == 2 {
		goto O
	}
	ad = I
P:
	bb = m.G1
	if bb == 0 {
		goto Q
	}
	t = ab
	u = ac
R:
	be = m.G1
	if be == 0 {
		goto S
	}
	v = t
T:
	bg = m.G1
	ag = 0
	if base.B2i32(bg == ag)|base.B2i32(ad == ag) != 0 {
		goto U
	}
	ah = v
V:
	J = ah
d:
	bj = m.G1
	if bj == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bt = m.G1
	if bt == 1 {
		Q = H
		R = F
		S = l
		T = h
		U = 0
		goto b
	}
	e = aj
	goto p
M:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 8
	a1 = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = a2
	ac = a3
	goto N
X:
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = 0
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo + 4
	bp = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = v
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = u
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 8
	aj = 0
	goto e
O:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	ad = ba
	goto P
Q:
	bc = m.G0
	ae = bc - 16
	m.G0 = ae
	bd = *(*int32)(unsafe.Add(a, _consts[80]))
	t = bd
	u = ae
	goto R
S:
	if t == 0 {
		goto Y
	}
	bf = *(*int32)(unsafe.Add(a, _consts[81]))
	if bf == 0 {
		J = t
		goto d
	}
	m.StepsLeft = b - 1
	af = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = af
	v = af
	goto T
Y:
	J = 28489568
	goto d
U:
	m.StepsLeft = b - 1
	bh = Fn11085(m, v)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto X
	}
	ah = bh
	goto V
W:
	m.G0 = u + 16
	aj = J
	goto e
q:
	if e == 0 {
		goto f
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(e+72))))
	if bv != 0 {
		goto f
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(e+73))))
	if ak == 0 {
		K = ak
		L = l
		N = h
		p = c + 16
		goto c
	}
f:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	al = 0
	i = al
	w = base.B2i32(bw&1 == al)
	goto r
s:
	if w != 0 {
		j = i
		A = e
		B = w
		C = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+96)))
	by = base.B2i32(x == 0)
	if x == 0 {
		j = i
		A = e
		B = x
		C = by
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	y = bz
	n = x
	o = d + 12
	goto t
u:
	m.StepsLeft = b - 1
	bB = Fn9322(m, n, y, o)
	a = m.M
	b = m.StepsLeft
	am = 1
	bC = m.G1
	if bC == am {
		Q = i
		R = y
		S = n
		T = o
		U = am
		goto b
	}
	z = bB
	goto v
w:
	an = base.B2i32(z == 0)
	if z == 0 {
		j = i
		A = an
		B = n
		C = o
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = bE
	ap = an
	goto x
y:
	aq = j
	goto z
A:
	ar = A
	goto B
C:
	as = p + 12
	bH = *(*int32)(unsafe.Add(a, uint32(as)))
	D = bH
	O = as
	goto D
E:
	at = bI
	goto F
G:
	au = D
	av = N
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = m.G1
	if bJ == 0 {
		goto aa
	}
	E = au
	P = av
ab:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(r == 2) != 0 {
		goto ac
	}
	aw = E
ad:
	bN = m.G1
	if bN == 0 {
		goto ae
	}
	ay = aw
af:
	az = ay
	goto H
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 10
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 2
	E = d + 8
	P = d + 4
	goto ab
ac:
	m.StepsLeft = b - 1
	bL = Fn8365(m, c, p, 0, E, P)
	a = m.M
	b = m.StepsLeft
	bM = m.G1
	if bM == 1 {
		Q = E
		R = p
		S = O
		T = P
		U = 2
		goto b
	}
	aw = bL
	goto ad
ae:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ax == 10 {
		goto ag
	}
	q = ax
ah:
	bP = base.B2i32(q == 0)
	if q == 0 {
		au = q
		av = bP
		goto Z
	}
	ay = q
	goto af
ag:
	bO = *(*int32)(unsafe.Add(a, uint32(O)))
	q = bO
	goto ah
I:
	m.G0 = d + 16
	m.StepsLeft = b
	return az
}
func Fn10700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, aG, aH, aI, aJ, aK, e, aL, aM, aN, aO, aP, aQ, aR, aS, F int32
	var G, k, ae, af, ag, l, g, aT, aU, aV, aW, aX, aY, aZ, s, a0 int32
	var a1, ah, ai, c, H, n, a2, I, a3, J, t, a4, aj, K, a5, ak int32
	var L, a6, a7, a8, a9, ba, al, bb, bc, am, an, bd, be, bf, bg, bh int32
	var bi, bj, ao, bk, bl, ap, bm, u, v, bn, bo, aq, w, bp, ar, bq int32
	var br, as, N, bs, bt, bu, bv, bw, bx, by, at, bz, bA, bB, au, bC int32
	var d, bD, bE, bF, bG, av, i, x, bH, O, bI, y, o, p, bJ, bK int32
	var aw, bL, z, bM, bN, ax, j, A, B, C, ay, bO, az, P, Q, R int32
	var D, bP, bQ, bR, aA, bS, bT, bU, bV, bW, q, bX, bY, bZ, b0, b1 int32
	var S, T, E, U, V, b2, b3, b4, b5, b6, b7, b8, W, b9, aB, ca int32
	var cb, X, cc, cd, Y, ce, cf, aC, cg, ch, aD, aE, aF, ci, cj, ck int32
	var cl, cm, cn, r, co, cp, cq, cr, cs, Z, aa, ab, ac, ad, ct, cu int32
	var cv, cw, cx, cy, f, cz, cA, cB int32
	_ = cf
	h = 0
	aG = m.G1
	if aG == 2 {
		goto j
	}
	F = l0
	G = l1
	k = l2
	ae = h
	af = h
	ag = h
	l = h
	g = h
k:
	aT = m.G1
	if aT == 2 {
		goto l
	}
	s = h
m:
	a0 = m.G1
	if a0 == 0 {
		goto n
	}
	c = G
	H = ae
	n = ag
o:
	a2 = m.G1
	if a2 == 0 {
		goto p
	}
	J = H
	t = af
q:
	a4 = m.G1
	if a4 == 0 {
		goto r
	}
	K = J
s:
	a5 = m.G1
	ak = 0
	if base.B2i32(a5 == ak)|base.B2i32(s == ak) != 0 {
		goto t
	}
	d = t
u:
	bD = m.G1
	if bD == 0 {
		goto v
	}
	i = K
	x = l
w:
	bH = m.G1
	if bH == 0 {
		goto x
	}
	y = d
	o = x
	p = g
y:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(s == 1) != 0 {
		goto z
	}
	z = y
A:
	bM = m.G1
	if bM == 0 {
		goto B
	}
	ax = i
C:
	j = ax
	A = z
	B = o
	C = p
b:
	if j != 0 {
		goto D
	}
	ay = c + 16
E:
	bO = m.G1
	if bO != 0 {
		goto F
	}
	az = ay
G:
	P = A
	Q = B
	R = C
	D = az
d:
	bP = m.G1
	if bP == 0 {
		goto H
	}
I:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(s == 2) != 0 {
		goto J
	}
a:
	cs = m.G1
	if cs == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aH = m.G2
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aJ - 32
	aK = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	F = aL
	G = aS
	k = aM
	ae = aN
	af = aO
	ag = aP
	l = aQ
	g = aR
	goto k
c:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = ad
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aa
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ab
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ac
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 32
	m.StepsLeft = b
	return 0
l:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 4
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	s = aZ
	goto m
n:
	a1 = m.G0
	ah = a1 - 16
	m.G0 = ah
	ai = *(*int32)(unsafe.Add(a, uint32(G+8)))
	c = ai
	H = base.B2i32(ai == 0)
	n = ah
	goto o
p:
	if H != 0 {
		goto a
	}
	if c&3 != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	a3 = base.B2i32(I&30 != 2)
	if I&30 != 2 {
		goto a
	}
	J = base.B2i32(I&65536 == 0)
	t = a3
	goto q
r:
	if J == 0 {
		goto L
	}
M:
	P = t
	Q = l
	R = g
	D = c + 16
	goto d
N:
	K = aj
	goto s
L:
	aj = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if aj != 0 {
		goto N
	}
	goto M
t:
	L = 0
	a6 = m.G1
	if a6 == 2 {
		goto O
	}
	am = L
	an = L
P:
	bd = m.G1
	if bd == 2 {
		goto Q
	}
	ao = L
R:
	bk = m.G1
	if bk == 0 {
		goto S
	}
	u = am
	v = an
T:
	bn = m.G1
	if bn == 0 {
		goto U
	}
	w = u
V:
	bp = m.G1
	ar = 0
	if base.B2i32(bp == ar)|base.B2i32(ao == ar) != 0 {
		goto W
	}
	as = w
X:
	N = as
e:
	bs = m.G1
	if bs == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	bC = m.G1
	if bC == 1 {
		Z = K
		aa = t
		ab = l
		ac = g
		ad = 0
		goto c
	}
	d = au
	goto u
O:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 8
	ba = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(al)))
	bc = *(*int32)(unsafe.Add(a, uint32(al)+4))
	am = bb
	an = bc
	goto P
Z:
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = 0
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 4
	by = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(at))) = w
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = v
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + 8
	au = 0
	goto f
Q:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 4
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	ao = bj
	goto R
S:
	bl = m.G0
	ap = bl - 16
	m.G0 = ap
	bm = *(*int32)(unsafe.Add(a, _consts[80]))
	u = bm
	v = ap
	goto T
U:
	if u == 0 {
		goto aa
	}
	bo = *(*int32)(unsafe.Add(a, _consts[81]))
	if bo == 0 {
		N = u
		goto e
	}
	m.StepsLeft = b - 1
	aq = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = aq
	w = aq
	goto V
aa:
	N = 28489568
	goto e
W:
	m.StepsLeft = b - 1
	bq = Fn11085(m, w)
	a = m.M
	b = m.StepsLeft
	br = m.G1
	if br == 1 {
		goto Z
	}
	as = bq
	goto X
Y:
	m.G0 = v + 16
	au = N
	goto f
v:
	if d == 0 {
		goto g
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(d+72))))
	if bE != 0 {
		goto g
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d+73))))
	if bF == 0 {
		P = d
		Q = l
		R = g
		D = c + 16
		goto d
	}
g:
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	av = 0
	i = av
	x = base.B2i32(bG&1 == av)
	goto w
x:
	if x != 0 {
		j = i
		A = d
		B = x
		C = g
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+96)))
	if O == 0 {
		j = i
		A = d
		B = O
		C = g
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	y = bI
	o = O
	p = n + 12
	goto y
z:
	m.StepsLeft = b - 1
	bK = Fn9322(m, o, y, p)
	a = m.M
	b = m.StepsLeft
	aw = 1
	bL = m.G1
	if bL == aw {
		Z = i
		aa = y
		ab = o
		ac = p
		ad = aw
		goto c
	}
	z = bK
	goto A
B:
	if z == 0 {
		j = i
		A = z
		B = o
		C = p
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ax = bN
	goto C
D:
	ay = j
	goto E
F:
	az = j
	goto G
H:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(D+78))))
	if bQ&1 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = F
	goto I
J:
	aA = 0
	bS = m.G1
	if bS == 2 {
		goto ab
	}
	S = 4917
	T = c
	E = k
	U = k
	V = aA
ac:
	b2 = m.G1
	if b2 == 2 {
		goto ad
	}
	W = aA
ae:
	b9 = m.G1
	aB = 0
	if base.B2i32(b9 == aB)|base.B2i32(W == aB) != 0 {
		goto af
	}
	X = E
ag:
	cc = m.G1
	if cc == 0 {
		goto ah
	}
	Y = V
ai:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(W == 1) != 0 {
		goto aj
	}
ak:
	ch = m.G1
	if ch == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cr = m.G1
	if cr == 1 {
		Z = D
		aa = P
		ab = Q
		ac = R
		ad = 2
		goto c
	}
	goto a
ab:
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV - 20
	bW = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bW)))
	bX = *(*int32)(unsafe.Add(a, uint32(q)))
	bY = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	S = bX
	T = b1
	E = bY
	U = bZ
	V = b0
	goto ac
i:
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = aF
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + 4
	cn = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = aE
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq + 20
	goto h
ad:
	b3 = m.G2
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b5 - 4
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	W = b8
	goto ae
af:
	m.StepsLeft = b - 1
	ca = Fn5591(m, E)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aD = E
		aE = V
		aF = 0
		goto i
	}
	X = ca
	goto ag
ah:
	m.StepsLeft = b - 1
	cd = Fn5197(m)
	a = m.M
	b = m.StepsLeft
	Y = cd
	goto ai
aj:
	m.StepsLeft = b - 1
	cf = Fn10144(m, S, T, X, U, 0, Y)
	a = m.M
	b = m.StepsLeft
	aC = 1
	cg = m.G1
	if cg == aC {
		aD = X
		aE = Y
		aF = aC
		goto i
	}
	goto ak
K:
	m.G0 = n + 16
	m.StepsLeft = b
	return 0
}
func Fn10789(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, bm, bn, bo, bp, bq, B, br, bs, bt, bu, d, g, am, an, bv int32
	var bw, bx, by, bz, bA, bB, q, bC, bD, ao, c, s, bE, bF, S, C int32
	var bG, ap, bH, aq, bI, T, bJ, ar, j, t, bK, as, bL, bM, D, bN int32
	var at, bO, bP, e, k, au, av, aw, E, F, bQ, ax, bR, bS, bT, bU int32
	var bV, bW, bX, G, bY, bZ, b0, b1, b2, b3, b4, b5, ay, az, b6, b7 int32
	var aA, b8, b9, ca, cb, cc, cd, aB, ce, cf, cg, ch, ci, aC, cj, U int32
	var ck, u, aD, cl, cm, V, H, cn, aE, co, aF, cp, W, cq, aG, l int32
	var v, cr, aH, cs, ct, I, cu, aI, cv, cw, f, n, aJ, aK, aL, aM int32
	var w, aN, cx, aO, r, h, cy, aP, J, cz, cA, cB, cC, cD, cE, cF int32
	var cG, K, cH, cI, cJ, cK, cL, cM, cN, cO, aQ, aR, cP, cQ, aS, cR int32
	var cS, cT, cU, cV, cW, aT, cX, cY, cZ, c0, c1, aU, aV, c2, X, c3 int32
	var Y, c4, Z, aa, ab, aW, c5, ac, aX, ad, c6, c7, ae, L, af, c8 int32
	var c9, da, db, dc, dd, de, aY, df, dg, ag, N, dh, di, dj, dk, dl int32
	var dm, dn, aZ, do, dp, a0, dq, a1, dr, ds, dt, du, dv, dw, dx, dy int32
	var a2, dz, dA, dB, dC, dD, a3, a4, a5, dE, dF, a6, o, i, p, dG int32
	var ah, ai, aj, dH, a7, dI, dJ, dK, dL, dM, a8, dN, dO, ak, O, dP int32
	var dQ, dR, dS, dT, dU, dV, a9, dW, dX, ba, dY, bb, dZ, d0, d1, d2 int32
	var d3, d4, d5, d6, bc, d7, d8, d9, ea, eb, bd, be, bf, ec, bg, ed int32
	var ee, ef, eg, eh, bh, ei, ej, al, P, ek, el, em, en, eo, ep, eq int32
	var bi, er, es, bj, et, bk, eu, ev, ew, ex, ey, ez, eA, eB, bl, eC int32
	var eD, eE, eF, eG, x, y, z, A, eH, eI, eJ, eK, eL, eM, Q, eN int32
	var eO, eP int32
	R = 0
	bm = m.G1
	if bm == 2 {
		goto k
	}
	d = l0
	g = l1
	am = R
	an = R
l:
	bv = m.G1
	if bv == 2 {
		goto m
	}
	q = R
n:
	bC = m.G1
	if bC == 0 {
		goto o
	}
	c = am
	s = an
p:
	bE = m.G1
	if bE == 0 {
		goto q
	}
	E = d
	F = g
r:
	bQ = m.G1
	ax = 0
	if base.B2i32(bQ == ax)|base.B2i32(q == ax) != 0 {
		goto s
	}
	U = F
t:
	ck = m.G1
	if ck == 0 {
		o = E
		i = U
		p = c
		goto c
	}
	u = E
	aD = U
u:
	cl = m.G1
	if cl == 0 {
		goto v
	}
	aK = u
	aL = aD
w:
	aM = aK
	w = aL
	aN = c
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = m.G1
	if cx == 0 {
		goto y
	}
	r = aM
	h = aN
z:
	cy = m.G1
	if cy == 0 {
		goto A
	}
	J = w
B:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(q == 1) != 0 {
		goto C
	}
	X = J
D:
	c3 = m.G1
	if c3 == 0 {
		o = r
		i = X
		p = h
		goto c
	}
	Y = X
E:
	c4 = m.G1
	if c4 == 0 {
		goto F
	}
	ab = r
	aW = Y
G:
	c5 = m.G1
	if c5 == 0 {
		goto H
	}
	ac = ab
	aX = aW
	ad = h
I:
	c6 = m.G1
	if c6 == 0 {
		goto J
	}
	ae = ac
	L = aX
	af = ad
K:
	c8 = m.G1
	if c8 == 0 {
		goto L
	}
M:
	c9 = m.G1
	if base.B2i32(c9 == 0)|base.B2i32(q == 2) != 0 {
		goto N
	}
O:
	dD = m.G1
	if dD == 0 {
		goto P
	}
	a3 = ae
	a4 = L
	a5 = af
Q:
	dE = m.G1
	if dE == 0 {
		goto R
	}
	a6 = a4
S:
	o = a3
	i = a6
	p = a5
c:
	dG = m.G1
	if dG == 0 {
		goto T
	}
	ah = o
	ai = i
	aj = p
U:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(q == 3) != 0 {
		goto V
	}
W:
	eb = m.G1
	if eb == 0 {
		goto X
	}
	bd = ah
	be = ai
	bf = aj
Y:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(q == 4) != 0 {
		goto Z
	}
aa:
	eG = m.G1
	if eG == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 16
	bq = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(B)))
	bs = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(B)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(B)+4))
	d = br
	g = bu
	am = bs
	an = bt
	goto l
d:
	eH = m.G2
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = A
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL + 4
	eM = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = x
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = s
	eN = m.G2
	eO = m.G2
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(eN))) = eP + 16
	m.StepsLeft = b
	return 0
m:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	q = bB
	goto n
o:
	bD = m.G0
	ao = bD - 16
	m.G0 = ao
	c = g - 1
	s = ao
	goto p
q:
	switch c {
	case 0:
		a3 = d
		a4 = g
		a5 = c
		goto Q
	case 1:
	case 2:
		u = d
		aD = g
		goto u
	case 3:
		ac = d
		aX = g
		ad = c
		goto I
	default:
		ae = d
		L = g
		af = c
		goto K
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bF&2 == 0 {
		goto ac
	}
	ar = d
ad:
	j = 0
	t = *(*int32)(unsafe.Add(a, uint32(ar-8)))
	if t == j {
		e = j
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(t)))
	switch int32(uint32(bK)>>12)&31 - 1 {
	case 0:
		goto ae
	case 1:
		goto af
	default:
		e = j
	case 5:
		goto ag
	}
a:
	k = e
e:
	if k == 0 {
		ah = k
		ai = g
		aj = c
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(k+8)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	aw = base.B2i32(av&32 == 0)
	if av&32 == 0 {
		o = aw
		i = au
		p = c
		goto c
	}
	E = aw
	F = au
	goto r
ac:
	S = d
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(S-8)))
	if C == 0 {
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(C)))
	switch int32(uint32(bG)>>12)&31 - 1 {
	case 0:
		e = C
		goto a
	default:
	case 5:
		goto ai
	}
f:
	bI = *(*int32)(unsafe.Add(a, uint32(S-4)))
	T = bI & -4
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if bJ&2 == 0 {
		S = T
		goto ah
	}
	ar = T
	goto ad
ai:
	ap = *(*int32)(unsafe.Add(a, uint32(C+8)))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bH&15 != 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	if aq != 0 {
		e = aq
		goto a
	}
	goto f
af:
	D = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if D == 0 {
		e = j
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(D)))
	switch int32(uint32(bN)>>12)&31 - 1 {
	case 0:
		goto aj
	default:
		e = j
		goto a
	case 5:
		goto ak
	}
ae:
	k = t
	goto e
ag:
	as = *(*int32)(unsafe.Add(a, uint32(t+8)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bL&15 != 0 {
		e = j
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(as+12)))
	k = bM
	goto e
aj:
	e = D
	goto a
ak:
	at = *(*int32)(unsafe.Add(a, uint32(D+8)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bO&15 != 0 {
		e = j
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(at+12)))
	k = bP
	goto e
s:
	bR = m.G1
	if bR == 2 {
		goto al
	}
	G = F
am:
	bY = m.G1
	bZ = m.G1
	if bZ == 2 {
		goto an
	}
	ay = 0
ao:
	if base.B2i32(bY == 0)|base.B2i32(ay == 0) != 0 {
		goto ap
	}
	aA = G
aq:
	b8 = m.G1
	if b8 == 0 {
		goto ar
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	cj = m.G1
	if cj == 1 {
		x = E
		y = F
		z = c
		A = 0
		goto d
	}
	U = aC
	goto t
al:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	G = bX
	goto am
as:
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = 0
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	aB = 4
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + aB
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = G
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + aB
	aC = 0
	goto i
an:
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 - 4
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	ay = b5
	goto ao
ap:
	az = 1
	m.StepsLeft = b - 1
	b6 = Fn4345(m, G, az, 10)
	a = m.M
	b = m.StepsLeft
	b7 = m.G1
	if b7 == az {
		goto as
	}
	aA = b6
	goto aq
ar:
	aC = aA
	goto i
v:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if cm&2 == 0 {
		goto at
	}
	aG = u
au:
	l = 0
	v = *(*int32)(unsafe.Add(a, uint32(aG-8)))
	if v == l {
		f = l
		goto b
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	switch int32(uint32(cr)>>12)&31 - 1 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
		f = l
	case 5:
		goto ax
	}
b:
	n = f
g:
	aJ = base.B2i32(n == 0)
	if n == 0 {
		bd = aJ
		be = n
		bf = c
		goto Y
	}
	aK = aJ
	aL = n
	goto w
at:
	V = u
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = *(*int32)(unsafe.Add(a, uint32(V-8)))
	if H == 0 {
		goto h
	}
	cn = *(*int32)(unsafe.Add(a, uint32(H)))
	switch int32(uint32(cn)>>12)&31 - 1 {
	case 0:
		f = H
		goto b
	default:
	case 5:
		goto az
	}
h:
	cp = *(*int32)(unsafe.Add(a, uint32(V-4)))
	W = cp & -4
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cq&2 == 0 {
		V = W
		goto ay
	}
	aG = W
	goto au
az:
	aE = *(*int32)(unsafe.Add(a, uint32(H+8)))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if co&15 != 0 {
		goto h
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE+12)))
	if aF != 0 {
		f = aF
		goto b
	}
	goto h
aw:
	I = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if I == 0 {
		f = l
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(I)))
	switch int32(uint32(cu)>>12)&31 - 1 {
	case 0:
		goto aA
	default:
		f = l
		goto b
	case 5:
		goto aB
	}
av:
	n = v
	goto g
ax:
	aH = *(*int32)(unsafe.Add(a, uint32(v+8)))
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if cs&15 != 0 {
		f = l
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aH+12)))
	n = ct
	goto g
aA:
	f = I
	goto b
aB:
	aI = *(*int32)(unsafe.Add(a, uint32(I+8)))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if cv&15 != 0 {
		f = l
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aI+12)))
	n = cw
	goto g
y:
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	r = aO
	h = aO & 524288
	goto z
A:
	if h != 0 {
		Y = w
		goto E
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if r&2097152 == 0 {
		o = r
		i = aP
		p = h
		goto c
	}
	J = aP
	goto B
C:
	cA = m.G1
	if cA == 2 {
		goto aC
	}
	K = J
aD:
	cH = m.G1
	cI = m.G1
	if cI == 2 {
		goto aE
	}
	aQ = 0
aF:
	if base.B2i32(cH == 0)|base.B2i32(aQ == 0) != 0 {
		goto aG
	}
	aS = K
aH:
	cR = m.G1
	if cR == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aV = 1
	c2 = m.G1
	if c2 == aV {
		x = r
		y = J
		z = h
		A = aV
		goto d
	}
	X = aU
	goto D
aC:
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD - 4
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	K = cG
	goto aD
aJ:
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = 0
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	aT = 4
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + aT
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cY))) = K
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 + aT
	aU = 0
	goto j
aE:
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL - 4
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	aQ = cO
	goto aF
aG:
	aR = 1
	m.StepsLeft = b - 1
	cP = Fn4345(m, K, aR, 10)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == aR {
		goto aJ
	}
	aS = cP
	goto aH
aI:
	aU = aS
	goto j
F:
	Z = Y + 12
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa != 0 {
		aM = Z
		w = aa
		aN = h
		goto x
	}
	ab = Z
	aW = aa
	goto G
H:
	o = ab
	i = 10
	p = h
	goto c
J:
	c7 = *(*int32)(unsafe.Add(a, _consts[82]))
	o = ac
	i = c7
	p = ad
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	goto M
N:
	da = m.G1
	if da == 2 {
		goto aK
	}
	ag = 25295290
	N = s
aL:
	dh = m.G1
	if dh == 2 {
		goto aM
	}
	aZ = 0
aN:
	do = m.G1
	if do == 0 {
		goto aO
	}
aP:
	dq = m.G1
	a1 = 0
	if base.B2i32(dq == a1)|base.B2i32(aZ == a1) != 0 {
		goto aQ
	}
aR:
	ds = m.G1
	if ds == 0 {
		goto aS
	}
aT:
	dC = m.G1
	if dC == 1 {
		x = ae
		y = L
		z = af
		A = 2
		goto d
	}
	goto O
aK:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 8
	de = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(de)))
	df = *(*int32)(unsafe.Add(a, uint32(aY)))
	dg = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ag = df
	N = dg
	goto aL
aU:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = 0
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = ag
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = N
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 8
	goto aT
aM:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 4
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	aZ = dn
	goto aN
aO:
	dp = m.G0
	a0 = dp - 16
	m.G0 = a0
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = N
	goto aP
aQ:
	m.StepsLeft = b - 1
	Fn5007(m, ag, N)
	a = m.M
	b = m.StepsLeft
	dr = m.G1
	if dr == 1 {
		goto aU
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	base.Wasm_trap_unreachable()
	for {
	}
R:
	dF = *(*int32)(unsafe.Add(a, _consts[83]))
	a6 = dF
	goto S
T:
	m.G0 = s + 16
	m.StepsLeft = b
	return i
V:
	a7 = 0
	dI = m.G1
	if dI == 2 {
		goto aV
	}
	ak = 25272182
	O = a7
aW:
	dP = m.G1
	if dP == 2 {
		goto aX
	}
	a9 = a7
aY:
	dW = m.G1
	if dW == 0 {
		goto aZ
	}
a0:
	dY = m.G1
	bb = 0
	if base.B2i32(dY == bb)|base.B2i32(a9 == bb) != 0 {
		goto a1
	}
a2:
	d0 = m.G1
	if d0 == 0 {
		goto a3
	}
a4:
	ea = m.G1
	if ea == 1 {
		x = ah
		y = ai
		z = aj
		A = 3
		goto d
	}
	goto W
aV:
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL - 8
	dM = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(a8)))
	dO = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ak = dN
	O = dO
	goto aW
a5:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = 0
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = ak
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = O
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 8
	goto a4
aX:
	dQ = m.G2
	dR = m.G2
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dS - 4
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	a9 = dV
	goto aY
aZ:
	dX = m.G0
	ba = dX - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = O
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn5007(m, ak, O)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		goto a5
	}
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bg = 0
	ed = m.G1
	if ed == 2 {
		goto a6
	}
	al = 25272182
	P = bg
a7:
	ek = m.G1
	if ek == 2 {
		goto a8
	}
	bi = bg
a9:
	er = m.G1
	if er == 0 {
		goto ba
	}
bb:
	et = m.G1
	bk = 0
	if base.B2i32(et == bk)|base.B2i32(bi == bk) != 0 {
		goto bc
	}
bd:
	ev = m.G1
	if ev == 0 {
		goto be
	}
bf:
	eF = m.G1
	if eF == 1 {
		x = bd
		y = be
		z = bf
		A = 4
		goto d
	}
	goto aa
a6:
	ee = m.G2
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = eg - 8
	eh = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(eh)))
	ei = *(*int32)(unsafe.Add(a, uint32(bh)))
	ej = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	al = ei
	P = ej
	goto a7
bg:
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ex))) = 0
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 4
	eB = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = al
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = P
	eC = m.G2
	eD = m.G2
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	*(*int32)(unsafe.Add(a, uint32(eC))) = eE + 8
	goto bf
a8:
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en - 4
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	bi = eq
	goto a9
ba:
	es = m.G0
	bj = es - 16
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = P
	goto bb
bc:
	m.StepsLeft = b - 1
	Fn5007(m, al, P)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		goto bg
	}
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, aw, ax, ay, az, aA, d, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var x, y, N, k, l, n, q, Y, Z, aK, aL, aM, aN, aO, aP, aQ int32
	var O, aR, aS, g, P, b, aa, z, aT, aU, aV, A, B, C, aW, ab int32
	var Q, aX, aY, aZ, a0, a1, h, a2, a3, a4, a5, a6, a7, a8, r, s int32
	var o, e, R, ac, S, a9, ba, bb, bc, bd, be, bf, t, bg, bh, bi int32
	var D, bj, ad, bk, bl, i, bm, bn, u, bo, bp, ae, bq, E, br, bs int32
	var af, ag, bt, bu, bv, T, bw, U, bx, by, bz, bA, bB, ah, ai, bC int32
	var F, G, H, I, J, bD, bE, bF, bG, bH, bI, j, bJ, bK, bL, aj int32
	var bM, ak, bN, bO, bP, al, am, p, K, V, L, bQ, W, bR, v, X int32
	var an, bS, bT, ao, bU, ap, bV, aq, ar, as, at, au, av, bW, bX, bY int32
	var bZ, b0, b1, f, b2, b3, b4 int32
	w = 0
	aw = m.G1
	if aw == 2 {
		goto e
	}
	x = l0
	y = l1
	N = l2
	k = l3
	l = l4
	n = l5
	q = l6
	Y = w
	Z = w
f:
	aK = m.G1
	if aK == 2 {
		goto g
	}
	O = w
h:
	aR = m.G1
	if aR == 0 {
		goto i
	}
	b = Y
	aa = w
	z = Z
j:
	aT = m.G1
	if aT == 0 {
		goto k
	}
	A = k
	B = n
	C = z
l:
	aW = m.G1
	ab = 0
	if base.B2i32(aW == ab)|base.B2i32(O == ab) != 0 {
		goto m
	}
	ak = l
n:
	bN = m.G1
	if bN == 0 {
		goto o
	}
	al = A
	am = C
p:
	p = al
	K = ak
	V = B
	L = am
b:
	bQ = m.G1
	if bQ == 0 {
		goto q
	}
	X = y
	an = V
r:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(O == 1) != 0 {
		goto s
	}
	ap = p
t:
	bV = m.G1
	if bV == 0 {
		goto u
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 36
	aA = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	x = aB
	y = aC
	N = aD
	k = aE
	l = aF
	n = aG
	q = aH
	Y = aI
	Z = aJ
	goto f
c:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = av
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ar
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = at
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = au
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 36
	m.StepsLeft = c
	return 0
g:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	O = aQ
	goto h
i:
	aS = m.G0
	g = aS - 96
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 4926
	*(*int64)(unsafe.Add(a, uint32(g))) = 42962300954
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(g)+92)) = k
	if q != 0 {
		goto v
	}
	P = 0
w:
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = P
	b = g
	aa = base.B2i32(k < 129)
	z = P
	goto j
v:
	P = 64
	goto w
k:
	if aa != 0 {
		p = k
		K = l
		V = n
		L = z
		goto b
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n+8)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if aV&15 != 0 {
		p = k
		K = l
		V = n
		L = z
		goto b
	}
	A = b + 80
	B = b + 88
	C = b + 92
	goto l
m:
	Q = 0
	aX = m.G1
	if aX == 2 {
		goto x
	}
	r = A
	s = l
	o = B
	e = C
	R = q
	ac = Q
	S = Q
y:
	a9 = m.G1
	if a9 == 2 {
		goto z
	}
	t = Q
A:
	bg = m.G1
	if bg == 0 {
		goto B
	}
	D = ac
C:
	bj = m.G1
	ad = 0
	if base.B2i32(bj == ad)|base.B2i32(t == ad) != 0 {
		goto D
	}
	i = D
E:
	bm = m.G1
	if bm == 0 {
		goto F
	}
	u = S
G:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(t == 1) != 0 {
		goto H
	}
	E = s
I:
	br = m.G1
	bs = m.G1
	if bs != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
	af = base.B2i32(R == 0)
K:
	if af != 0 {
		goto L
	}
	ag = 1
M:
	if ag != 0 {
		goto N
	}
	U = e
O:
	bx = m.G1
	if bx == 0 {
		goto P
	}
Q:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(t == 3) != 0 {
		goto R
	}
	ah = U
S:
	ai = ah
T:
	bC = m.G1
	if bC == 0 {
		goto U
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bM = m.G1
	if bM == 1 {
		aq = y
		ar = A
		as = l
		at = B
		au = C
		av = 0
		goto c
	}
	ak = aj
	goto n
x:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 28
	a1 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	r = a2
	s = a8
	o = a3
	e = a4
	R = a5
	ac = a6
	S = a7
	goto y
a:
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = J
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 4
	bI = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = I
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 28
	aj = 0
	goto d
z:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	t = bf
	goto A
B:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bh | 1
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	D = bi
	goto C
D:
	m.StepsLeft = c - 1
	bk = Fn3914(m, D)
	a = m.M
	c = m.StepsLeft
	bl = m.G1
	if bl == 1 {
		F = s
		G = e
		H = D
		I = S
		J = 0
		goto a
	}
	i = bk
	goto E
F:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	u = bn
	goto G
H:
	m.StepsLeft = c - 1
	bp = Fn3929(m, i, s, u)
	a = m.M
	c = m.StepsLeft
	ae = 1
	bq = m.G1
	if bq == ae {
		F = s
		G = e
		H = i
		I = u
		J = ae
		goto a
	}
	E = bp
	goto I
J:
	af = E
	goto K
L:
	ag = br
	goto M
N:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(t == 2) != 0 {
		goto V
	}
	T = e
W:
	bw = m.G1
	if bw == 0 {
		ai = T
		goto T
	}
	U = T
	goto O
V:
	m.StepsLeft = c - 1
	bu = Fn3930(m, i)
	a = m.M
	c = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		F = E
		G = e
		H = i
		I = u
		J = 2
		goto a
	}
	T = bu
	goto W
P:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = by | 64
	goto Q
R:
	m.StepsLeft = c - 1
	bA = Fn5893(m)
	a = m.M
	c = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		F = E
		G = U
		H = i
		I = u
		J = 3
		goto a
	}
	ah = bA
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = ai
	aj = r
	goto d
o:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+92))
	al = bP
	am = bO
	goto p
q:
	W = x + 80
	bR = *(*int32)(unsafe.Add(a, uint32(W)))
	v = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 303130
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+73)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(base.B2i32(q != v))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b + 44
	X = b + 52
	an = W
	goto r
s:
	m.StepsLeft = c - 1
	bT = Fn10877(m, x, X, K)
	a = m.M
	c = m.StepsLeft
	ao = 1
	bU = m.G1
	if bU == ao {
		aq = X
		ar = p
		as = K
		at = an
		au = L
		av = ao
		goto c
	}
	ap = bT
	goto t
u:
	m.G0 = b + 96
	m.StepsLeft = c
	return ap
}
func Fn10866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, as, at, au, av, aw, g, ax, ay, az, aA, aB, aC, aD, o, e int32
	var j, d, P, Q, R, aE, aF, aG, aH, aI, aJ, aK, p, aL, aM, S int32
	var aN, q, r, k, aO, T, v, aP, U, aQ, aR, aS, aT, aU, V, aV int32
	var aW, w, s, aX, aY, aZ, a0, a1, a2, a3, W, a4, a5, X, a6, Y int32
	var a7, a8, a9, ba, bb, bc, bd, be, Z, bf, bg, bh, bi, bj, aa, bk int32
	var ab, t, l, bl, bm, ac, x, bn, bo, ad, y, z, bp, bq, br, bs int32
	var bt, bu, A, bv, bw, bx, B, C, D, by, bz, bA, bB, bC, bD, bE int32
	var ae, bF, u, bG, af, bH, bI, ag, bJ, bK, bL, bM, bN, bO, bP, E int32
	var bQ, bR, bS, ah, ai, bT, c, bU, bV, F, bW, bX, bY, bZ, b0, h int32
	var aj, G, f, ak, b1, al, am, an, H, ao, ap, aq, b2, ar, b3, b4 int32
	var b5, I, J, K, L, N, O, b6, b7, b8, b9, ca, cb, i, cc, cd int32
	var ce int32
	n = 0
	as = m.G1
	if as == 2 {
		goto d
	}
	o = l0
	e = l1
	j = l2
	d = l3
	P = n
	Q = n
	R = n
e:
	aE = m.G1
	if aE == 2 {
		goto f
	}
	p = n
g:
	aL = m.G1
	if aL == 0 {
		goto h
	}
	q = P
	r = Q
	k = R
i:
	aO = m.G1
	if aO == 0 {
		goto j
	}
	v = o
k:
	aP = m.G1
	U = 0
	if base.B2i32(aP == U)|base.B2i32(p == U) != 0 {
		goto l
	}
m:
	bj = m.G1
	if bj == 0 {
		goto n
	}
	aa = v
o:
	bk = m.G1
	if bk != 0 {
		goto p
	}
	ab = 0
q:
	t = aa
	l = ab
r:
	bl = m.G1
	if bl == 0 {
		goto s
	}
	z = q
t:
	bp = m.G1
	if base.B2i32(bp == 0)|base.B2i32(p == 1) != 0 {
		goto u
	}
	c = z
v:
	bU = m.G1
	if bU == 0 {
		goto w
	}
	H = t
	ao = e
	ap = j
	aq = l
x:
	b2 = m.G1
	if H != 0 {
		goto y
	}
	ar = 1
z:
	if ar != 0 {
		goto A
	}
B:
	b5 = m.G1
	if b5 == 0 {
		goto C
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 28
	aw = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	az = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aC = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = ax
	e = aD
	j = ay
	d = az
	P = aA
	Q = aB
	R = aC
	goto e
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = O
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = N
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = k
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 28
	m.StepsLeft = b
	return 0
f:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	p = aK
	goto g
h:
	aM = m.G0
	S = aM - 16
	m.G0 = S
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	q = aN&31 - 2
	r = e
	k = S
	goto i
j:
	switch q {
	case 0:
		t = o
		l = r
		goto r
	case 1:
		aa = o
		goto o
	default:
	}
	m.StepsLeft = b - 1
	T = Fn5720(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	v = T
	goto k
l:
	aQ = m.G1
	if aQ == 2 {
		goto D
	}
	w = 25204313
	s = k
E:
	aX = m.G1
	if aX == 2 {
		goto F
	}
	W = 0
G:
	a4 = m.G1
	if a4 == 0 {
		goto H
	}
I:
	a6 = m.G1
	Y = 0
	if base.B2i32(a6 == Y)|base.B2i32(W == Y) != 0 {
		goto J
	}
K:
	a8 = m.G1
	if a8 == 0 {
		goto L
	}
M:
	bi = m.G1
	if bi == 1 {
		I = v
		J = e
		K = j
		L = q
		N = r
		O = 0
		goto a
	}
	goto m
D:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 8
	aU = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(V)))
	aW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	w = aV
	s = aW
	goto E
N:
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = 0
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd + 4
	be = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = w
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = s
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh + 8
	goto M
F:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	W = a3
	goto G
H:
	a5 = m.G0
	X = a5 - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = s
	goto I
J:
	m.StepsLeft = b - 1
	Fn5007(m, w, s)
	a = m.M
	b = m.StepsLeft
	a7 = m.G1
	if a7 == 1 {
		goto N
	}
	goto K
L:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ab = r
	goto q
s:
	bm = base.B2i32(d == 0)
	if d == 0 {
		y = bm
		goto b
	}
	ac = d + 4
	x = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = x + 1
	bn = base.B2i32(x == 0)
	if x == 0 {
		y = bn
		goto b
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ad = bo | 64
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ad)
	y = ad
b:
	z = y
	goto t
u:
	bq = m.G1
	if bq == 2 {
		goto O
	}
	B = 6
	C = l
	D = 20
P:
	by = m.G1
	if by == 2 {
		goto Q
	}
	ae = 0
R:
	bF = m.G1
	if bF == 0 {
		goto S
	}
	u = B
T:
	bG = m.G1
	af = 0
	if base.B2i32(bG == af)|base.B2i32(ae == af) != 0 {
		goto U
	}
	ag = u
V:
	bJ = m.G1
	if bJ == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ai = 1
	bT = m.G1
	if bT == ai {
		I = t
		J = e
		K = j
		L = z
		N = l
		O = ai
		goto a
	}
	c = ah
	goto v
O:
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt - 12
	bu = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	bw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(A)+8))
	B = bv
	C = bw
	D = bx
	goto P
X:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(E))) = u
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = D
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 12
	ah = 0
	goto c
Q:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	ae = bE
	goto R
S:
	u = B<<12 | 256 | 26
	goto T
U:
	m.StepsLeft = b - 1
	bH = Fn5542(m, C, u, D)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		goto X
	}
	ag = bH
	goto V
W:
	ah = ag
	goto c
w:
	bV = m.G0
	F = bV - 16
	m.G0 = F
	bW = *(*int32)(unsafe.Add(a, _consts[52]))
	if bW == 0 {
		goto Y
	}
Z:
	m.G0 = F + 16
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	*(*int32)(unsafe.Add(a, uint32(c+12))) = t
	*(*int32)(unsafe.Add(a, uint32(c+8))) = d
	bY = *(*int32)(unsafe.Add(a, uint32(c)))
	bZ = *(*int32)(unsafe.Add(a, _consts[6]))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ+200))))
	h = bY
	aj = l
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = h&-1835009 | ((b0^-1)&1<<20 | j<<18)
	if h != G {
		goto ab
	}
	al = h
	am = G
	an = aj
ac:
	H = base.B2i32(d == 0)
	ao = al
	ap = am
	aq = an
	goto x
Y:
	m.StepsLeft = b - 1
	bX = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = bX
	goto Z
ab:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == h {
		goto ad
	}
	ak = f
ae:
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	b1 = base.B2i32(h != f)
	if h != f {
		h = f
		aj = f
		goto aa
	}
	al = f
	am = b1
	an = f
	goto ac
ad:
	ak = G
	goto ae
y:
	ar = b2
	goto z
A:
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(p == 2) != 0 {
		goto af
	}
ag:
	goto B
af:
	m.StepsLeft = b - 1
	Fn10867(m, c)
	a = m.M
	b = m.StepsLeft
	b4 = m.G1
	if b4 == 1 {
		I = H
		J = ao
		K = ap
		L = c
		N = aq
		O = 2
		goto a
	}
	goto ag
C:
	m.G0 = k + 16
	m.StepsLeft = b
	return c
}
func Fn10895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, aL, aM, aN, aO, aP, f, aQ, aR, aS, aT, aU, aV, aW, C, D int32
	var d, c, aj, E, ak, aX, aY, aZ, a0, a1, a2, a3, F, a4, a5, al int32
	var u, G, a6, am, an, a7, a8, g, a9, H, ba, I, ao, bb, n, v int32
	var J, bc, K, L, bd, be, o, U, V, h, bf, W, bg, X, N, bh int32
	var ap, bi, aq, bj, Y, bk, ar, i, w, bl, as, bm, bn, O, bo, at int32
	var bp, bq, e, j, br, P, Q, R, S, x, y, Z, p, bs, bt, au int32
	var bu, z, bv, A, bw, aa, av, aw, ax, ay, bx, az, q, r, s, k int32
	var t, by, aA, aB, aC, aD, aE, bz, aF, bA, bB, bC, bD, bE, aG, bF int32
	var bG, ab, T, bH, bI, bJ, bK, bL, bM, bN, aH, bO, bP, aI, bQ, aJ int32
	var bR, bS, bT, bU, bV, bW, bX, bY, aK, bZ, b0, b1, b2, b3, ac, ad int32
	var ae, af, ag, ah, ai, b4, b5, b6, b7, b8, b9, l, ca, cb, cc int32
	B = 0
	aL = m.G1
	if aL == 2 {
		goto h
	}
	C = l0
	D = l1
	d = l2
	c = l3
	aj = B
	E = B
	ak = B
i:
	aX = m.G1
	if aX == 2 {
		goto j
	}
	F = B
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	u = aj
	G = ak
m:
	a6 = m.G1
	am = 0
	if base.B2i32(a6 == am)|base.B2i32(F == am) != 0 {
		goto n
	}
	g = D
o:
	a9 = m.G1
	if a9 != 0 {
		goto p
	}
	H = base.B2i32(g == 0)
q:
	ba = m.G1
	if ba == 0 {
		goto r
	}
	n = H
	v = u
	J = E
s:
	bc = m.G1
	if bc == 0 {
		goto t
	}
	x = n
	y = d
	Z = v
	p = J
u:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(F == 1) != 0 {
		goto v
	}
	z = Z
w:
	bv = m.G1
	if bv == 0 {
		goto x
	}
	av = x
	aw = y
	ax = z
	ay = p
y:
	bx = m.G1
	if bx != 0 {
		goto z
	}
	az = g
A:
	q = av
	r = aw
	s = c
	k = az
	t = ay
b:
	by = m.G1
	if by == 0 {
		goto B
	}
	aA = q
	aB = r
	aC = s
	aD = k
	aE = t
C:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(F == 2) != 0 {
		goto D
	}
E:
	b3 = m.G1
	if b3 == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 28
	aP = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	aR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = aQ
	D = aW
	d = aR
	c = aS
	aj = aT
	E = aU
	ak = aV
	goto i
c:
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = ai
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 4
	b9 = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ag
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = G
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc + 28
	m.StepsLeft = b
	return 0
j:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	F = a3
	goto k
l:
	a5 = m.G0
	al = a5 - 16
	m.G0 = al
	u = 0
	G = al
	goto m
n:
	an = 0
	m.StepsLeft = b - 1
	a7 = Fn10835(m, C, D, c, an)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		ac = C
		ad = D
		ae = d
		af = c
		ag = u
		ah = E
		ai = an
		goto c
	}
	g = a7
	goto o
p:
	H = C
	goto q
r:
	if H != 0 {
		q = H
		r = d
		s = c
		k = u
		t = E
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(g+8)))
	ao = base.B2i32(I == 0)
	if I == 0 {
		q = I
		r = d
		s = c
		k = u
		t = ao
		goto b
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	n = bb&15 - 7
	v = 0
	J = ao
	goto s
t:
	switch n {
	case 0:
		q = n
		r = d
		s = c
		k = v
		t = J
		goto b
	default:
		av = n
		aw = d
		ax = v
		ay = J
		goto y
	case 4:
	}
	if d == 0 {
		goto G
	}
	K = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = K
	L = 2
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	be = *(*int32)(unsafe.Add(a, uint32(K+4)))
	o = bd + be<<(uint(L)%32)
	U = *(*int32)(unsafe.Add(a, uint32(K+8)))
	if uint32(o) <= uint32(U) {
		P = o
		Q = d
		R = U
		S = L
		goto d
	}
	V = U
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(V+16)))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bf&128 == 0 {
		goto I
	}
	W = V + 28
	if uint32(W) < uint32(o) {
		V = W
		goto H
	}
	P = o
	Q = h
	R = W
	S = L
d:
	x = P
	y = Q
	Z = R
	p = S
	goto u
G:
	P = n
	Q = d
	R = v
	S = 2
	goto d
I:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if bg&2 == 0 {
		goto J
	}
	ar = h
K:
	i = 0
	w = *(*int32)(unsafe.Add(a, uint32(ar-8)))
	if w == i {
		e = i
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	switch int32(uint32(bl)>>12)&31 - 1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
		e = i
	case 5:
		goto N
	}
a:
	j = e
e:
	if j == 0 {
		aA = o
		aB = h
		aC = c
		aD = j
		aE = L
		goto C
	}
	br = *(*int32)(unsafe.Add(a, uint32(j+4)))
	P = o
	Q = h
	R = j
	S = br
	goto d
J:
	X = h
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(X-8)))
	if N == 0 {
		goto f
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	switch int32(uint32(bh)>>12)&31 - 1 {
	case 0:
		e = N
		goto a
	default:
	case 5:
		goto P
	}
f:
	bj = *(*int32)(unsafe.Add(a, uint32(X-4)))
	Y = bj & -4
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if bk&2 == 0 {
		X = Y
		goto O
	}
	ar = Y
	goto K
P:
	ap = *(*int32)(unsafe.Add(a, uint32(N+8)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if bi&15 != 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	if aq != 0 {
		e = aq
		goto a
	}
	goto f
M:
	O = *(*int32)(unsafe.Add(a, uint32(w+4)))
	if O == 0 {
		e = i
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(O)))
	switch int32(uint32(bo)>>12)&31 - 1 {
	case 0:
		goto Q
	default:
		e = i
		goto a
	case 5:
		goto R
	}
L:
	j = w
	goto e
N:
	as = *(*int32)(unsafe.Add(a, uint32(w+8)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bm&15 != 0 {
		e = i
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(as+12)))
	j = bn
	goto e
Q:
	e = O
	goto a
R:
	at = *(*int32)(unsafe.Add(a, uint32(O+8)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	if bp&15 != 0 {
		e = i
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(at+12)))
	j = bq
	goto e
v:
	m.StepsLeft = b - 1
	bt = Fn10896(m, p, g, c)
	a = m.M
	b = m.StepsLeft
	au = 1
	bu = m.G1
	if bu == au {
		ac = x
		ad = g
		ae = y
		af = c
		ag = Z
		ah = p
		ai = au
		goto c
	}
	z = bt
	goto w
x:
	if z == 0 {
		aa = c
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if A == 0 {
		aa = A
		goto g
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bw&15 != 7 {
		q = x
		r = y
		s = A
		k = z
		t = p
		goto b
	}
	aa = A
g:
	q = x
	r = y
	s = aa
	k = 0
	t = p
	goto b
z:
	az = ax
	goto A
B:
	m.G0 = G + 16
	m.StepsLeft = b
	return k
D:
	aF = 0
	bA = m.G1
	if bA == 2 {
		goto S
	}
	ab = 25272182
	T = aF
T:
	bH = m.G1
	if bH == 2 {
		goto U
	}
	aH = aF
V:
	bO = m.G1
	if bO == 0 {
		goto W
	}
X:
	bQ = m.G1
	aJ = 0
	if base.B2i32(bQ == aJ)|base.B2i32(aH == aJ) != 0 {
		goto Y
	}
Z:
	bS = m.G1
	if bS == 0 {
		goto aa
	}
ab:
	b2 = m.G1
	if b2 == 1 {
		ac = aA
		ad = g
		ae = aB
		af = aC
		ag = aD
		ah = aE
		ai = 2
		goto c
	}
	goto E
S:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 8
	bE = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(aG)))
	bG = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ab = bF
	T = bG
	goto T
ac:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = 0
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ab
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = T
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 8
	goto ab
U:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	aH = bN
	goto V
W:
	bP = m.G0
	aI = bP - 16
	m.G0 = aI
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = T
	goto X
Y:
	m.StepsLeft = b - 1
	Fn5007(m, ab, T)
	a = m.M
	b = m.StepsLeft
	bR = m.G1
	if bR == 1 {
		goto ac
	}
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, bz, bA, bB, bC, bD, r, bE, bF, bG, bH, bI, B, ac, ad, C int32
	var aN, bJ, bK, bL, bM, bN, bO, bP, s, bQ, bR, aO, g, bS, ae, aP int32
	var t, D, E, bT, F, af, bU, aQ, aR, bV, ag, aS, bW, aT, bX, bY int32
	var G, H, bZ, ah, u, b0, ai, aU, b1, b2, aj, aV, b3, b4, ak, aW int32
	var b5, b6, aX, I, al, am, aY, b7, b8, h, an, ao, ap, b9, aZ, J int32
	var ca, cb, cc, cd, ce, v, cf, cg, ch, ci, cj, w, l, a0, a1, aq int32
	var ck, cl, cm, cn, co, cp, cq, K, cr, cs, a2, ct, cu, ar, e, cv int32
	var L, cw, a3, cx, cy, N, cz, cA, O, cB, cC, a4, cD, as, cE, cF int32
	var cG, at, au, av, cH, a5, cI, cJ, cK, aw, ax, ay, az, aA, cL, cM int32
	var cN, cO, cP, cQ, x, cR, cS, cT, cU, cV, cW, a6, n, P, o, cX int32
	var a7, a8, cY, aB, a9, cZ, y, c0, aC, Q, c1, ba, c2, bb, c3, aD int32
	var c4, bc, i, z, c5, bd, c6, c7, R, c8, be, c9, da, c, p, bf int32
	var db, bg, j, f, q, dc, bh, dd, de, df, dg, aE, dh, di, dj, dk int32
	var dl, S, dm, dn, do, dp, k, T, bi, aF, dq, dr, ds, dt, du, dv int32
	var dw, aG, dx, dy, U, dz, bj, dA, dB, d, dC, aH, dD, dE, bk, dF int32
	var dG, bl, dH, bm, bn, bo, dI, dJ, dK, dL, dM, dN, V, dO, dP, dQ int32
	var aI, dR, bp, aJ, aK, W, dS, bq, br, bs, dT, bt, dU, dV, dW, dX int32
	var dY, bu, dZ, d0, aL, X, d1, d2, d3, d4, d5, d6, d7, bv, d8, d9 int32
	var bw, ea, bx, eb, ec, ed, ee, ef, eg, eh, ei, by, ej, ek, el, em int32
	var en, Y, Z, aa, ab, eo, ep, eq, er, es, et, A, eu, ev, ew int32
	_ = cI
	aM = 0
	bz = m.G1
	if bz == 2 {
		goto o
	}
	B = l0
	ac = l1
	ad = l2
	C = l3
	aN = aM
p:
	bJ = m.G1
	if bJ == 2 {
		goto q
	}
	s = aM
r:
	bQ = m.G1
	if bQ == 0 {
		goto s
	}
	g = aN
t:
	bS = m.G1
	if bS == 0 {
		goto u
	}
	t = B
	D = ac
	E = ad
v:
	bT = m.G1
	if bT == 0 {
		goto w
	}
	an = t
	ao = D
	ap = E
x:
	b9 = m.G1
	aZ = 0
	if base.B2i32(b9 == aZ)|base.B2i32(s == aZ) != 0 {
		goto y
	}
z:
	cV = m.G1
	if cV == 0 {
		goto A
	}
	a6 = an
B:
	n = a6
	P = ao
	o = ap
d:
	cX = m.G1
	if cX == 0 {
		goto C
	}
	j = n
	f = P
	q = o
D:
	dc = m.G1
	if base.B2i32(dc == 0)|base.B2i32(s == 1) != 0 {
		goto E
	}
F:
	de = m.G1
	if base.B2i32(de == 0)&base.B2i32(j == 1) != 0 {
		goto G
	}
	dg = m.G1
	if base.B2i32(dg == 0)|base.B2i32(s == 2) != 0 {
		goto H
	}
	bp = j
I:
	aJ = f
	aK = q
	W = bp
j:
	dS = m.G1
	if dS == 0 {
		goto J
	}
	bq = W
	br = aJ
	bs = aK
K:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(s == 3) != 0 {
		goto L
	}
M:
	en = m.G1
	if en == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC - 20
	bD = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	bF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	B = bE
	ac = bI
	ad = bF
	C = bG
	aN = bH
	goto p
c:
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(ep))) = ab
	eq = m.G2
	er = m.G2
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = es + 4
	et = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Y
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = g
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 20
	m.StepsLeft = b
	return 0
q:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	s = bP
	goto r
s:
	bR = m.G0
	aO = bR - 16
	m.G0 = aO
	g = aO
	goto t
u:
	if B != 0 {
		j = B
		f = ac
		q = ad
		goto D
	}
	ae = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ae
	aP = *(*int32)(unsafe.Add(a, uint32(ae+8)))
	t = ae
	D = aP
	E = base.B2i32(aP == -28)
	goto v
w:
	if E != 0 {
		n = t
		P = D
		o = E
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(D+36)))
	af = base.B2i32(F == 0)
	if F == 0 {
		n = t
		P = F
		o = af
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(F+4)))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(bU+84))))
	aR = base.B2i32(aQ&31 != 1)
	if aQ&31 != 1 {
		n = t
		P = aR
		o = af
		goto d
	}
	bV = m.G0
	ag = bV - 16
	m.G0 = ag
	m.StepsLeft = b - 1
	aS = Fn11031(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = aS
	bW = *(*int32)(unsafe.Add(a, uint32(aS+8)))
	m.StepsLeft = b - 1
	aT = Fn10743(m, bW)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto O
	}
	G = 0
P:
	m.G0 = ag + 16
	H = 0
	bZ = m.G0
	ah = bZ - 16
	if 174 < uint32(G) {
		goto Q
	}
	u = G
R:
	if u == 0 {
		h = H
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(b0) <= uint32(u) {
		h = H
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = ai
	aU = ai + 20
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+16))))
	if b1&1 == 0 {
		goto S
	}
	aj = aU
T:
	aV = int32(uint32(u) >> 9)
	b3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if uint32(b3) <= uint32(aV) {
		I = H
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(b4+aV<<2)))
	if ak == 0 {
		I = H
		goto k
	}
	aW = ak + 20
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(ak+16))))
	if b5&1 == 0 {
		goto U
	}
	aX = aW
V:
	I = aX + u&511<<3 + 8
k:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ah + 12
	al = 0
	if I == al {
		h = al
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if am == 0 {
		h = al
		goto b
	}
	aY = am + 16
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+1)))
	if b7&32 == 0 {
		h = aY
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aY)))
	h = b8
b:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	an = h
	ao = aR
	ap = af
	goto x
O:
	bX = *(*int32)(unsafe.Add(a, uint32(aT+8)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX+32)))
	G = bY
	goto P
Q:
	u = int32(uint32(G) >> 4)
	goto R
S:
	b2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	aj = b2
	goto T
U:
	b6 = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = b6
	goto V
y:
	J = 0
	ca = m.G1
	if ca == 2 {
		goto W
	}
	w = 25187253
	l = g
	a0 = J
	a1 = J
	aq = J
X:
	ck = m.G1
	if ck == 2 {
		goto Y
	}
	K = J
Z:
	cr = m.G1
	if cr == 0 {
		goto aa
	}
	ar = a0
	e = a1
ab:
	cv = m.G1
	if cv == 0 {
		goto ac
	}
	L = ar
ad:
	cw = m.G1
	a3 = 0
	if base.B2i32(cw == a3)|base.B2i32(K == a3) != 0 {
		goto ae
	}
	N = L
af:
	cz = m.G1
	if cz == 0 {
		goto ag
	}
	O = aq
ah:
	cB = m.G1
	if base.B2i32(cB == 0)|base.B2i32(K == 1) != 0 {
		goto ai
	}
	as = l
aj:
	cE = m.G1
	if cE == 0 {
		goto ak
	}
	at = w
	au = as
	av = N
al:
	cH = m.G1
	if base.B2i32(cH == 0)|base.B2i32(K == 2) != 0 {
		goto am
	}
l:
	cK = m.G1
	if cK == 0 {
		goto an
	}
m:
	cU = m.G1
	if cU == 1 {
		Y = an
		Z = ao
		aa = ap
		ab = 0
		goto c
	}
	goto z
W:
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
	w = cf
	l = cj
	a0 = cg
	a1 = ch
	aq = ci
	goto X
e:
	cL = m.G2
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = aA
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 4
	cQ = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(x))) = aw
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ay
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = az
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT + 20
	goto m
Y:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	K = cq
	goto Z
aa:
	cs = m.G0
	a2 = cs - 16
	m.G0 = a2
	m.StepsLeft = b - 1
	ct = Fn10914(m)
	a = m.M
	b = m.StepsLeft
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	ar = base.B2i32(cu == 2)
	e = a2
	goto ab
ac:
	if ar != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l
	L = e + 8
	goto ad
ae:
	m.StepsLeft = b - 1
	cx = Fn11036(m, L)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aw = w
		ax = l
		ay = L
		az = aq
		aA = 0
		goto e
	}
	N = cx
	goto af
ag:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = cA
	goto ah
ai:
	m.StepsLeft = b - 1
	cC = Fn4987(m, 0, N, O, w, l)
	a = m.M
	b = m.StepsLeft
	a4 = 1
	cD = m.G1
	if cD == a4 {
		aw = w
		ax = l
		ay = N
		az = O
		aA = a4
		goto e
	}
	as = cC
	goto aj
ak:
	cF = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = as
	cG = *(*int32)(unsafe.Add(a, _consts[73]))
	at = cF
	au = cG
	av = e + 12
	goto al
am:
	a5 = 1
	m.StepsLeft = b - 1
	cI = Fn10891(m, at, au, a5, av)
	a = m.M
	b = m.StepsLeft
	cJ = m.G1
	if cJ == a5 {
		aw = at
		ax = au
		ay = av
		az = O
		aA = 2
		goto e
	}
	goto l
an:
	m.G0 = e + 16
	goto m
A:
	cW = *(*int32)(unsafe.Add(a, _consts[40]))
	a6 = cW
	goto B
C:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	a7 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+16)))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if cY&128 != 0 {
		goto ao
	}
	y = a8
ap:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if c0&2 == 0 {
		goto aq
	}
	bc = y
ar:
	i = 0
	z = *(*int32)(unsafe.Add(a, uint32(bc-8)))
	if z == i {
		c = i
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(z)))
	switch int32(uint32(c5)>>12)&31 - 1 {
	case 0:
		goto as
	case 1:
		goto at
	default:
		c = i
	case 5:
		goto au
	}
a:
	p = c
f:
	if p == 0 {
		bq = p
		br = y
		bs = o
		goto K
	}
	bf = p + 16
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	bg = C | db&240
	*(*uint8)(unsafe.Add(a, uint32(bf))) = uint8(bg)
	aJ = bg
	aK = o
	W = 2
	goto j
ao:
	aB = a7 + 44
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(aB)))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if cZ&128 != 0 {
		aB = aB + 28
		goto av
	}
	y = a9
	goto ap
aq:
	aC = y
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(aC-8)))
	if Q == 0 {
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	switch int32(uint32(c1)>>12)&31 - 1 {
	case 0:
		c = Q
		goto a
	default:
	case 5:
		goto ax
	}
g:
	c3 = *(*int32)(unsafe.Add(a, uint32(aC-4)))
	aD = c3 & -4
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if c4&2 == 0 {
		aC = aD
		goto aw
	}
	bc = aD
	goto ar
ax:
	ba = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if c2&15 != 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ba+12)))
	if bb != 0 {
		c = bb
		goto a
	}
	goto g
at:
	R = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if R == 0 {
		c = i
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(R)))
	switch int32(uint32(c8)>>12)&31 - 1 {
	case 0:
		goto ay
	default:
		c = i
		goto a
	case 5:
		goto az
	}
as:
	p = z
	goto f
au:
	bd = *(*int32)(unsafe.Add(a, uint32(z+8)))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if c6&15 != 0 {
		c = i
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(bd+12)))
	p = c7
	goto f
ay:
	c = R
	goto a
az:
	be = *(*int32)(unsafe.Add(a, uint32(R+8)))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if c9&15 != 0 {
		c = i
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(be+12)))
	p = da
	goto f
E:
	m.StepsLeft = b - 1
	Fn10943(m, q, j, f, C)
	a = m.M
	b = m.StepsLeft
	bh = 1
	dd = m.G1
	if dd == bh {
		Y = j
		Z = f
		aa = q
		ab = bh
		goto c
	}
	goto F
G:
	df = *(*int32)(unsafe.Add(a, uint32(f)))
	aJ = f
	aK = q
	W = df
	goto j
H:
	aE = 0
	dh = m.G1
	if dh == 2 {
		goto aA
	}
	k = j
	T = f
	bi = aE
	aF = aE
aB:
	dq = m.G1
	if dq == 2 {
		goto aC
	}
	aG = aE
aD:
	dx = m.G1
	if dx == 0 {
		goto aE
	}
	U = bi
aF:
	dz = m.G1
	bj = 0
	if base.B2i32(dz == bj)|base.B2i32(aG == bj) != 0 {
		goto aG
	}
	d = U
aH:
	dC = m.G1
	if dC != 0 {
		goto aI
	}
	aH = base.B2i32(k <= 0)
aJ:
	dD = m.G1
	if dD == 0 {
		goto aK
	}
aL:
	dE = m.G1
	if base.B2i32(dE == 0)|base.B2i32(aG == 1) != 0 {
		goto aM
	}
aN:
	dG = m.G1
	if dG == 0 {
		goto aO
	}
h:
	dH = m.G1
	if dH == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dR = m.G1
	if dR == 1 {
		Y = j
		Z = f
		aa = q
		ab = 2
		goto c
	}
	bp = aI
	goto I
aA:
	di = m.G2
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(di))) = dk - 16
	dl = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dl)))
	dm = *(*int32)(unsafe.Add(a, uint32(S)))
	dn = *(*int32)(unsafe.Add(a, uint32(S)+8))
	do = *(*int32)(unsafe.Add(a, uint32(S)+12))
	dp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	k = dm
	T = dp
	bi = dn
	aF = do
	goto aB
n:
	dI = m.G2
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = bo
	dK = m.G2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dM + 4
	dN = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(V))) = k
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = bm
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = bn
	dO = m.G2
	dP = m.G2
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dQ + 16
	aI = 0
	goto i
aC:
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt - 4
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	aG = dw
	goto aD
aE:
	dy = *(*int32)(unsafe.Add(a, _consts[41]))
	U = dy
	goto aF
aG:
	m.StepsLeft = b - 1
	dA = Fn3907(m, U, k)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		bm = U
		bn = aF
		bo = 0
		goto n
	}
	d = dA
	goto aH
aI:
	aH = aF
	goto aJ
aK:
	if aH != 0 {
		goto h
	}
	if T == 0 {
		goto h
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn3911(m, d, 0, k, T, d)
	a = m.M
	b = m.StepsLeft
	bk = 1
	dF = m.G1
	if dF == bk {
		bm = d
		bn = aH
		bo = bk
		goto n
	}
	goto aN
aO:
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if bl&8192 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d+12))) = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bl&-4161537 | k<<15
	aI = d
	goto i
aP:
	aI = d
	goto i
J:
	m.G0 = g + 16
	m.StepsLeft = b
	return W
L:
	bt = 0
	dU = m.G1
	if dU == 2 {
		goto aQ
	}
	aL = 25272182
	X = bt
aR:
	d1 = m.G1
	if d1 == 2 {
		goto aS
	}
	bv = bt
aT:
	d8 = m.G1
	if d8 == 0 {
		goto aU
	}
aV:
	ea = m.G1
	bx = 0
	if base.B2i32(ea == bx)|base.B2i32(bv == bx) != 0 {
		goto aW
	}
aX:
	ec = m.G1
	if ec == 0 {
		goto aY
	}
aZ:
	em = m.G1
	if em == 1 {
		Y = bq
		Z = br
		aa = bs
		ab = 3
		goto c
	}
	goto M
aQ:
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX - 8
	dY = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(dY)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	d0 = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	aL = dZ
	X = d0
	goto aR
a0:
	ed = m.G2
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh + 4
	ei = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(by))) = aL
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = X
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el + 8
	goto aZ
aS:
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 - 4
	d5 = m.G2
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	bv = d7
	goto aT
aU:
	d9 = m.G0
	bw = d9 - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = X
	goto aV
aW:
	m.StepsLeft = b - 1
	Fn5007(m, aL, X)
	a = m.M
	b = m.StepsLeft
	eb = m.G1
	if eb == 1 {
		goto a0
	}
	goto aX
aY:
	m.StepsLeft = b - 1
	Fn5010(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aa, aB, aC, aD, aE, aF, i, aG, aH, aI, aJ, aK, c, f, g, e int32
	var C, aL, aM, aN, aO, aP, aQ, aR, q, aS, ab, r, aT, aU, aV, aW int32
	var aX, D, aY, aZ, a0, d, ac, ad, a1, a2, a3, a4, a5, a6, a7, s int32
	var a8, a9, ae, t, j, ba, af, k, bb, u, ag, bc, ah, E, bd, ai int32
	var be, aj, bf, l, bg, ak, bh, bi, bj, bk, F, bl, bm, bn, G, H int32
	var bo, bp, bq, br, bs, bt, I, bu, bv, bw, bx, by, J, bz, bA, bB int32
	var v, bC, bD, bE, bF, bG, bH, K, bI, bJ, bK, w, L, N, bL, bM int32
	var bN, bO, bP, bQ, bR, bS, al, bT, bU, am, bV, bW, bX, bY, bZ, b0 int32
	var b1, O, b2, b3, b4, an, ao, b5, P, b6, x, ap, b7, Q, aq, b8 int32
	var ar, h, b9, ca, cb, cc, cd, ce, R, cf, cg, ch, y, S, T, ci int32
	var cj, ck, cl, cm, cn, co, cp, as, cq, cr, at, cs, ct, cu, cv, cw int32
	var cx, cy, U, cz, cA, cB, au, cC, n, cD, V, av, z, A, cE, cF int32
	var aw, ax, ay, W, cG, cH, cI, o, az, B, aA, X, Y, Z, cJ, cK int32
	var cL, cM, cN, cO, p, cP, cQ, cR int32
	aa = 0
	aB = m.G1
	if aB == 2 {
		goto j
	}
	c = l0
	f = l1
	g = l2
	e = l3
	C = aa
k:
	aL = m.G1
	if aL == 2 {
		goto l
	}
	q = aa
m:
	aS = m.G1
	ab = 0
	if base.B2i32(aS == ab)|base.B2i32(q == ab) != 0 {
		goto n
	}
o:
	by = m.G1
	if by != 0 {
		goto p
	}
	J = base.B2i32(c == 0)
q:
	bz = m.G1
	if bz == 0 {
		goto r
	}
	v = J
s:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	P = f
u:
	b6 = m.G1
	if b6 == 0 {
		z = P
		A = v
		goto a
	}
	x = P
	ap = v
v:
	b7 = m.G1
	if b7 == 0 {
		goto w
	}
	h = ap
x:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(q == 2) != 0 {
		goto y
	}
	n = x
z:
	cD = m.G1
	if cD == 0 {
		goto A
	}
	z = n
	A = h
a:
	cE = m.G1
	if cE != 0 {
		goto B
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c+8)))
	aw = cF
C:
	ax = z
	ay = A
	W = aw
D:
	cG = m.G1
	if cG == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 20
	aF = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = aG
	f = aK
	g = aH
	e = aI
	C = aJ
	goto k
b:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = Z
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = Y
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 20
	m.StepsLeft = b
	return 0
l:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	q = aR
	goto m
n:
	r = 0
	aT = m.G1
	if aT == 2 {
		goto F
	}
	d = c
	ac = r
	ad = r
G:
	a1 = m.G1
	if a1 == 2 {
		goto H
	}
	s = r
I:
	a8 = m.G1
	if a8 == 0 {
		goto J
	}
	t = ac
	j = ad
K:
	ba = m.G1
	if ba == 0 {
		goto L
	}
	u = t
	ag = r
M:
	bc = m.G1
	if bc == 0 {
		goto N
	}
	E = u
O:
	bd = m.G1
	ai = 0
	if base.B2i32(bd == ai)|base.B2i32(s == ai) != 0 {
		goto P
	}
Q:
	aj = E
R:
	bf = m.G1
	if bf == 0 {
		goto S
	}
	l = aj
c:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(s == 1) != 0 {
		goto T
	}
U:
	bi = m.G1
	if bi == 0 {
		goto V
	}
	F = l
W:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(s == 2) != 0 {
		goto X
	}
Y:
	bn = m.G1
	if bn == 0 {
		goto Z
	}
e:
	bx = m.G1
	if bx == 1 {
		X = f
		Y = C
		Z = 0
		goto b
	}
	goto o
F:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 12
	aX = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	d = aY
	ac = aZ
	ad = a0
	goto G
d:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = H
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	I = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(I))) = d
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = j
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 12
	goto e
H:
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 - 4
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	s = a7
	goto I
J:
	a9 = m.G0
	ae = a9 - 16
	m.G0 = ae
	t = base.B2i32(d == 0)
	j = ae
	goto K
L:
	if t != 0 {
		l = t
		goto c
	}
	af = d & 3
	if af != 0 {
		l = af
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if base.B2i32(k&31 == 26)&base.B2i32(k&127002 != 53274) == 0 {
		goto aa
	}
ab:
	u = k
	ag = base.B2i32(k&16415 != 16389)
	goto M
aa:
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(d+11))))
	if bb&8 != 0 {
		l = k
		goto c
	}
	goto ab
N:
	if ag != 0 {
		aj = u
		goto R
	}
	ah = u & -16411
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	E = ah
	goto O
P:
	m.StepsLeft = b - 1
	Fn5122(m, d)
	a = m.M
	b = m.StepsLeft
	be = m.G1
	if be == 1 {
		G = E
		H = 0
		goto d
	}
	goto Q
S:
	m.G0 = j + 16
	goto e
T:
	m.StepsLeft = b - 1
	Fn10597(m, d)
	a = m.M
	b = m.StepsLeft
	ak = 1
	bh = m.G1
	if bh == ak {
		G = l
		H = ak
		goto d
	}
	goto U
V:
	bj = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	bk = Fn7518(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	F = bj
	goto W
X:
	m.StepsLeft = b - 1
	Fn4979(m, F, 25385789, j)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		G = F
		H = 2
		goto d
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	J = C
	goto q
r:
	if J == 0 {
		goto ac
	}
ad:
	bB = *(*int32)(unsafe.Add(a, uint32(c+8)))
	v = bB
	goto s
ac:
	bA = base.B2i32(c&3 == 0)
	if c&3 == 0 {
		x = f
		ap = bA
		goto v
	}
	goto ad
t:
	bD = m.G1
	if bD == 2 {
		goto ae
	}
	w = c
	L = f
	N = g
af:
	bL = m.G1
	bM = m.G1
	if bM == 2 {
		goto ag
	}
	al = 0
ah:
	if base.B2i32(bL == 0)|base.B2i32(al == 0) != 0 {
		goto ai
	}
	am = w
aj:
	bV = m.G1
	if bV == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = 1
	b5 = m.G1
	if b5 == ao {
		X = f
		Y = v
		Z = ao
		goto b
	}
	P = an
	goto u
ae:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 12
	bH = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	bJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(K)+8))
	w = bI
	L = bJ
	N = bK
	goto af
al:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(O))) = w
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = N
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	an = 0
	goto f
ag:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	al = bS
	goto ah
ai:
	m.StepsLeft = b - 1
	bT = Fn10600(m, w, L, N)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		goto al
	}
	am = bT
	goto aj
ak:
	an = am
	goto f
w:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q&31 != 26 {
		goto g
	}
	if Q&127002 == 53274 {
		goto g
	}
	if Q&131072 != 0 {
		goto am
	}
	aq = 1610612736
an:
	ar = aq
ao:
	h = ar
	goto x
g:
	b8 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	ar = b8
	goto ao
am:
	aq = 1879048193
	goto an
y:
	ca = m.G1
	if ca == 2 {
		goto ap
	}
	y = c
	S = x
	T = g
aq:
	ci = m.G1
	cj = m.G1
	if cj == 2 {
		goto ar
	}
	as = 0
as:
	if base.B2i32(ci == 0)|base.B2i32(as == 0) != 0 {
		goto at
	}
	at = y
au:
	cs = m.G1
	if cs == 0 {
		goto av
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cC = m.G1
	if cC == 1 {
		X = x
		Y = h
		Z = 2
		goto b
	}
	n = au
	goto z
ap:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 12
	ce = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(R)))
	cg = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(R)+8))
	y = cf
	S = cg
	T = ch
	goto aq
aw:
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = 0
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx + 4
	cy = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(U))) = y
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	cz = m.G2
	cA = m.G2
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cB + 12
	au = 0
	goto h
ar:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	as = cp
	goto as
at:
	m.StepsLeft = b - 1
	cq = Fn10600(m, y, S, T)
	a = m.M
	b = m.StepsLeft
	cr = m.G1
	if cr == 1 {
		goto aw
	}
	at = cq
	goto au
av:
	au = at
	goto h
A:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if V&31 != 26 {
		z = n
		A = h
		goto a
	}
	if V&127002 == 53274 {
		z = n
		A = h
		goto a
	}
	if V&131072 != 0 {
		goto ax
	}
	av = 1610612736
ay:
	ax = n
	ay = h
	W = av
	goto D
ax:
	av = 1879048193
	goto ay
B:
	aw = c
	goto C
E:
	if W&67108864 != 0 {
		goto i
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if cH&64 != 0 {
		goto az
	}
	*(*int64)(unsafe.Add(a, uint32(e+16))) = base.I64_extend_i32_u(ax) | (base.I64_extend_i32_u(ay<<8&134217472) | base.I64_extend_i32_u(W&524287)<<27)
	cI = *(*int32)(unsafe.Add(a, uint32(e)))
	o = cI
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = o | 262144
	if az == o {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B == o {
		goto aB
	}
	aA = B
aC:
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if o != B {
		o = B
		goto aA
	}
i:
	m.StepsLeft = b
	return g
az:
	*(*int64)(unsafe.Add(a, uint32(e+16))) = -1
	m.StepsLeft = b
	return g
aB:
	aA = az
	goto aC
}
func Fn11285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var e, ap, aq, ar, as, at, c, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, h, Q, b, k, l, n, o, p, q, r int32
	var s, t, u, v, w, aJ, aK, aL, aM, aN, aO, aP, x, aQ, aR, i int32
	var aS, aT, y, z, R, S, T, aU, U, V, aV, j, A, aW, W, X int32
	var aX, aY, g, B, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, C, D, E, F, G, H, I, J, K, L, N, O, P, bd int32
	var be, Y, bf, Z, bg, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an, ao, bh, bi, bj, bk, bl, bm, d, bn, bo, bp int32
	e = 0
	ap = m.G1
	if ap == 2 {
		goto c
	}
	h = l0
	Q = l1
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
d:
	aJ = m.G1
	if aJ == 2 {
		goto e
	}
	x = e
f:
	aQ = m.G1
	if aQ == 0 {
		goto g
	}
	i = Q
h:
	aS = m.G1
	if aS == 0 {
		goto i
	}
	j = h
	A = i
j:
	aW = m.G1
	W = 0
	if base.B2i32(aW == W)|base.B2i32(x == W) != 0 {
		goto k
	}
l:
	aY = m.G1
	if aY == 0 {
		goto m
	}
	g = j
	B = A
a:
	aZ = m.G1
	if aZ == 0 {
		goto n
	}
	C = B
	D = b
	E = l
	F = n
	G = o
	H = p
	I = q
	J = r
	K = s
	L = t
	N = u
	O = v
	P = w
o:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(x == 1) != 0 {
		goto p
	}
	Z = g
q:
	bg = m.G1
	if bg == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 60
	at = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(at)))
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+16))
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(c)+40))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+52))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+56))
	h = au
	Q = av
	b = aw
	k = ax
	l = aI
	n = ay
	o = az
	p = aA
	q = aB
	r = aC
	s = aD
	t = aE
	u = aF
	v = aG
	w = aH
	goto d
b:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = ao
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + 4
	bm = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = af
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aj
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = am
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = an
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ad
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp + 60
	m.StepsLeft = f
	return 0
e:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 4
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	x = aP
	goto f
g:
	aR = *(*int32)(unsafe.Add(a, _consts[52]))
	i = aR
	goto h
i:
	if i != 0 {
		g = h
		B = i
		goto a
	}
	aT = m.G0
	y = 16
	z = aT - y
	m.G0 = z
	m.StepsLeft = f - 1
	R = Fn11031(m)
	a = m.M
	f = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = R
	S = *(*int32)(unsafe.Add(a, uint32(R+28)))
	T = *(*int32)(unsafe.Add(a, uint32(S+12)))
	aU = *(*int32)(unsafe.Add(a, uint32(S+y)))
	U = *(*int32)(unsafe.Add(a, uint32(aU+32)))
	m.G0 = z + y
	V = base.B2i32(U == T)
	if U == T {
		g = h
		B = V
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[84]))
	j = aV
	A = V
	goto j
k:
	X = 0
	m.StepsLeft = f - 1
	Fn4979(m, j, 25209573, X)
	a = m.M
	f = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		aa = j
		ab = A
		ac = b
		ad = l
		ae = n
		af = o
		ag = p
		ah = q
		ai = r
		aj = s
		ak = t
		al = u
		am = v
		an = w
		ao = X
		goto b
	}
	goto l
m:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)))
	a1 = *(*int32)(unsafe.Add(a, uint32(b+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(b+8)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b+12)))
	a4 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	a5 = *(*int32)(unsafe.Add(a, uint32(b+20)))
	a6 = *(*int32)(unsafe.Add(a, uint32(b+24)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	a8 = *(*int32)(unsafe.Add(a, uint32(b+32)))
	a9 = *(*int32)(unsafe.Add(a, uint32(b+36)))
	ba = *(*int32)(unsafe.Add(a, uint32(b+40)))
	bb = *(*int32)(unsafe.Add(a, uint32(b+44)))
	bc = *(*int32)(unsafe.Add(a, uint32(b+48)))
	C = a0
	D = bc
	E = bb
	F = a1
	G = a2
	H = a3
	I = a4
	J = a5
	K = a6
	L = a7
	N = a8
	O = a9
	P = ba
	goto o
p:
	m.StepsLeft = f - 1
	be = m.T0[k].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, g, C, F, G, H, I, J, K, L, N, O, P, E, D)
	a = m.M
	f = m.StepsLeft
	Y = 1
	bf = m.G1
	if bf == Y {
		aa = g
		ab = C
		ac = D
		ad = E
		ae = F
		af = G
		ag = H
		ah = I
		ai = J
		aj = K
		ak = L
		al = N
		am = O
		an = P
		ao = Y
		goto b
	}
	Z = be
	goto q
r:
	m.StepsLeft = f
	return Z
}
func Fn11411(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, at, au, av, aw, ax, f, ay, az, aA, aB, aC, c, ab, g, ac int32
	var h, aD, aE, aF, aG, aH, aI, aJ, i, aK, aL, N, d, j, aM, aN int32
	var ad, ae, O, r, s, aO, t, P, Q, aP, af, aQ, aR, ag, aS, ah int32
	var aT, R, ai, u, e, k, aU, aV, l, aW, aj, aX, aY, n, aZ, v int32
	var ak, al, am, w, a0, x, y, a1, a2, z, A, S, T, a3, an, a4 int32
	var a5, a6, a7, a8, B, a9, ba, bb, bc, C, U, V, W, bd, be, bf int32
	var bg, bh, bi, bj, bk, ao, ap, bl, bm, aq, bn, bo, bp, bq, br, bs int32
	var bt, D, bu, bv, bw, ar, bx, as, X, Y, Z, aa, by, o, E, F int32
	var G, bz, bA, bB, H, I, J, K, L, bC, bD, bE, bF, bG, bH, p int32
	var bI, bJ, bK int32
	q = 0
	at = m.G1
	if at == 2 {
		goto f
	}
	c = l0
	ab = l1
	g = q
	ac = q
	h = q
g:
	aD = m.G1
	if aD == 2 {
		goto h
	}
	i = q
i:
	aK = m.G1
	if aK == 0 {
		goto j
	}
	d = ab
	j = ac
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	O = d
	r = g
	s = h
m:
	aO = m.G1
	if aO == 0 {
		goto n
	}
	Q = O
o:
	aP = m.G1
	af = 0
	if base.B2i32(aP == af)|base.B2i32(i == af) != 0 {
		goto p
	}
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	ag = Q
s:
	aS = m.G1
	if aS == 0 {
		goto t
	}
	u = ag
	e = r
	k = s
u:
	aU = m.G1
	if aU == 0 {
		goto v
	}
	l = u
w:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(i == 1) != 0 {
		goto x
	}
y:
	aY = m.G1
	if aY == 0 {
		X = c
		Y = l
		Z = e
		aa = k
		goto c
	}
	n = l
z:
	aZ = m.G1
	if aZ == 0 {
		goto A
	}
	z = c
	A = n
	S = e
	T = k
B:
	a3 = m.G1
	if base.B2i32(a3 == 0)|base.B2i32(i == 2) != 0 {
		goto C
	}
	as = z
D:
	X = as
	Y = A
	Z = S
	aa = T
c:
	by = m.G1
	if by == 0 {
		goto E
	}
	o = X
	E = Y
	F = Z
	G = aa
b:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
G:
	bB = m.G1
	if bB == 0 {
		goto H
	}
	m.StepsLeft = b
	return
f:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 20
	ax = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = ay
	ab = aC
	g = az
	ac = aA
	h = aB
	goto g
a:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = L
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(p))) = H
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = K
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 20
	m.StepsLeft = b
	return
h:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 4
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	i = aJ
	goto i
j:
	aL = m.G0
	N = aL - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = c
	d = base.B2i32(c == 0)
	j = N
	goto k
l:
	if d != 0 {
		o = c
		E = d
		F = g
		G = h
		goto b
	}
	if c&3 != 0 {
		o = c
		E = d
		F = g
		G = h
		goto b
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN&31 != 12 {
		o = c
		E = d
		F = g
		G = h
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+16)))
	ae = ad & -2
	O = ae
	r = ae
	s = ad
	goto m
n:
	t = O
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if t == 27871792 {
		ag = t
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(t+52)))
	if P != 0 {
		t = P
		goto I
	}
	Q = P
	goto o
p:
	m.StepsLeft = b - 1
	Fn5019(m, r, 27871792)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		H = c
		I = Q
		J = r
		K = s
		L = 0
		goto a
	}
	goto q
r:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ah = c + 20
	if s&1 == 0 {
		goto J
	}
	R = ah
K:
	ai = *(*int32)(unsafe.Add(a, uint32(R+16)))
	u = R
	e = base.B2i32(ai == 0)
	k = ai
	goto u
J:
	aT = *(*int32)(unsafe.Add(a, uint32(ah)))
	R = aT
	goto K
v:
	if e != 0 {
		n = u
		goto z
	}
	aV = *(*int32)(unsafe.Add(a, uint32(u+20)))
	l = aV
	goto w
x:
	m.StepsLeft = b - 1
	m.T0[k].(func(*base.Module, int32, int32))(m, c, l)
	a = m.M
	b = m.StepsLeft
	aj = 1
	aX = m.G1
	if aX == aj {
		H = c
		I = l
		J = e
		K = k
		L = aj
		goto a
	}
	goto y
A:
	v = *(*int32)(unsafe.Add(a, uint32(n+28)))
	ak = *(*int32)(unsafe.Add(a, _consts[52]))
	if ak != 0 {
		x = ak
		y = e
		goto d
	}
	al = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = al
	am = 0
	w = *(*int32)(unsafe.Add(a, uint32(al+28)))
	if w == am {
		x = am
		y = w
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w+12)))
	x = a0
	y = w
d:
	a1 = base.B2i32(x != v)
	if x != v {
		X = a1
		Y = n
		Z = y
		aa = v
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n+24)))
	z = a2
	A = j + 8
	S = y
	T = v
	goto B
C:
	an = 2
	a4 = m.G1
	if a4 == an {
		goto L
	}
	C = z
	U = 1
	V = A
	W = an
M:
	bd = m.G1
	be = m.G1
	if be == 2 {
		goto N
	}
	ao = 0
O:
	if base.B2i32(bd == 0)|base.B2i32(ao == 0) != 0 {
		goto P
	}
	aq = C
Q:
	bn = m.G1
	if bn == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bx = m.G1
	if bx == 1 {
		H = z
		I = A
		J = S
		K = T
		L = 2
		goto a
	}
	as = ar
	goto D
L:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 16
	a8 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	ba = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(B)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(B)+12))
	C = a9
	U = ba
	V = bb
	W = bc
	goto M
S:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = ap
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	D = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = W
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 16
	ar = 0
	goto e
N:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ao = bk
	goto O
P:
	ap = 0
	m.StepsLeft = b - 1
	bl = Fn7997(m, C, U, V, W, ap)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto S
	}
	aq = bl
	goto Q
R:
	ar = aq
	goto e
E:
	m.G0 = j + 16
	m.StepsLeft = b
	return
F:
	m.StepsLeft = b - 1
	Fn5020(m, o, 25177768)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		H = o
		I = E
		J = F
		K = G
		L = 3
		goto a
	}
	goto G
H:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var A, Q, R, S, T, U, q, V, W, X, Y, Z, d, c, f, r int32
	var F, aa, ab, ac, ad, ae, af, ag, g, ah, i, ai, aj, G, H, I int32
	var h, e, ak, D, J, al, K, am, an, ao, L, ap, N, aq, B, O int32
	var ar, s, j, as, at, P, au, av, aw, ax, C, ay, az, aA, aB, t int32
	var u, v, aC, aD, aE, w, x, y, aF, aG, E, aH, aI, aJ, k, l int32
	var n, o, p, aK, aL, aM, aN, aO, aP, z, aQ, aR, aS int32
	_ = at
	A = 0
	Q = m.G1
	if Q == 2 {
		goto e
	}
	d = l0
	c = l1
	f = l2
	r = A
	F = A
f:
	aa = m.G1
	if aa == 2 {
		goto g
	}
	g = A
h:
	ah = m.G1
	if ah != 0 {
		goto i
	}
	i = base.B2i32(d == 0)
j:
	ai = m.G1
	if ai == 0 {
		goto k
	}
	I = A
	h = r
	e = i
l:
	ak = m.G1
	if ak == 0 {
		goto m
	}
n:
	al = m.G1
	K = 0
	if base.B2i32(al == K)|base.B2i32(g == K) != 0 {
		goto o
	}
p:
	an = m.G1
	if an == 0 {
		goto q
	}
r:
	ao = m.G1
	if ao == 0 {
		goto s
	}
	s = h
	j = e
t:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(g == 1) != 0 {
		goto u
	}
v:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
x:
	ax = m.G1
	if ax != 0 {
		goto y
	}
	C = base.B2i32(f == 0)
z:
	ay = m.G1
	if ay == 0 {
		goto A
	}
B:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
c:
	aB = m.G1
	if aB == 0 {
		goto D
	}
	t = C
	u = s
	v = j
d:
	aC = m.G1
	if base.B2i32(aC == 0)|base.B2i32(g == 4) != 0 {
		goto E
	}
F:
	aE = m.G1
	if aE == 0 {
		goto G
	}
	w = t
	x = u
	y = v
b:
	aF = m.G1
	if aF == 0 {
		goto H
	}
	E = d
I:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(g == 5) != 0 {
		goto J
	}
K:
	aJ = m.G1
	if aJ == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = m.G2
	S = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = T - 20
	U = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(U)))
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	W = *(*int32)(unsafe.Add(a, uint32(q)+4))
	X = *(*int32)(unsafe.Add(a, uint32(q)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(q)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(q)+16))
	d = V
	c = W
	f = X
	r = Z
	F = Y
	goto f
a:
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = p
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO + 4
	aP = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = n
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 20
	m.StepsLeft = b
	return 0
g:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	g = ag
	goto h
i:
	i = F
	goto j
k:
	if i != 0 {
		t = c
		u = r
		v = i
		goto d
	}
	if d&3 != 0 {
		t = c
		u = r
		v = i
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj&31 != 12 {
		t = c
		u = r
		v = i
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+16)))
	H = G & -2
	I = H
	h = G
	e = H
	goto l
m:
	D = I
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 27871996 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if J != 0 {
		D = J
		goto M
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn5019(m, e, 27871996)
	a = m.M
	b = m.StepsLeft
	am = m.G1
	if am == 1 {
		k = d
		l = c
		n = h
		o = e
		p = 0
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	L = d + 20
	if h&1 == 0 {
		goto N
	}
	N = L
O:
	if c&255 == 14 {
		w = c
		x = h
		y = e
		goto b
	}
	if c == 0 {
		w = c
		x = h
		y = e
		goto b
	}
	if c&3 != 0 {
		w = c
		x = h
		y = e
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	B = aq & 31
	if int32(1)<<(uint(B)%32)&1049616 != 0 {
		goto P
	}
	O = 0
Q:
	if O != 0 {
		w = c
		x = B
		y = e
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	s = B
	j = ar
	goto t
N:
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	N = ap
	goto O
P:
	O = base.B2i32(uint32(B) <= 20)
	goto Q
u:
	m.StepsLeft = b - 1
	at = Fn9325(m, j, c, f)
	a = m.M
	b = m.StepsLeft
	P = 1
	au = m.G1
	if au == P {
		k = d
		l = c
		n = s
		o = j
		p = P
		goto a
	}
	goto v
w:
	m.StepsLeft = b - 1
	Fn5546(m, d, c)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		k = d
		l = c
		n = s
		o = j
		p = 2
		goto a
	}
	goto x
y:
	C = c
	goto z
A:
	if C != 0 {
		goto c
	}
	if f&3 != 0 {
		goto c
	}
	goto B
C:
	m.StepsLeft = b - 1
	Fn5546(m, d, f)
	a = m.M
	b = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		k = d
		l = C
		n = s
		o = j
		p = 3
		goto a
	}
	goto c
D:
	m.StepsLeft = b
	return f
E:
	m.StepsLeft = b - 1
	Fn5020(m, d, 25223136)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		k = d
		l = t
		n = u
		o = v
		p = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aG = *(*int32)(unsafe.Add(a, _consts[7]))
	E = aG
	goto I
J:
	m.StepsLeft = b - 1
	Fn4979(m, E, 25270039, 0)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		k = E
		l = w
		n = x
		o = y
		p = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11514(m *base.Module, l0 int32, l1 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aF, aG, aH, aI, aJ, d, aK, aL, aM, aN, aO, aP, aQ, aR, aS int32
	var aT, f, ad, ae, af, ag, q, A, B, j, k, aU, aV, aW, aX, aY int32
	var aZ, a0, C, a1, a2, D, E, ah, F, n, r, o, s, a3, G, t int32
	var ai, aj, u, h, g, l, i, a4, a5, ak, H, v, I, al, am, a6 int32
	var p, w, x, a7, an, a8, a9, J, ba, K, y, L, N, bb, O, P int32
	var Q, R, S, T, U, bc, V, W, X, Y, Z, aa, ab, bd, ao, be int32
	var bf, bg, bh, bi, bj, bk, ap, bl, bm, bn, bo, bp, bq, br, aq, bs int32
	var bt, ac, bu, ar, as, bv, bw, bx, by, bz, bA, bB, bC, at, bD, bE int32
	var bF, bG, bH, au, bI, bJ, av, aw, ax, ay, az, aA, aB, aC, bK, bL int32
	var bM, bN, bO, bP, e, bQ, bR, bS int32
	var z, aD, aE int64
	_ = bv
	c = 0
	aF = m.G1
	if aF == 2 {
		goto d
	}
	f = l0
	ad = c
	ae = c
	af = c
	ag = c
	q = c
	A = c
	B = c
	j = c
	k = c
e:
	aU = m.G1
	if aU == 2 {
		goto f
	}
	C = c
g:
	a1 = m.G1
	if a1 == 0 {
		goto h
	}
	n = ad
	r = ae
	o = af
	s = ag
i:
	a3 = m.G1
	if a3 == 0 {
		goto j
	}
	u = n
	h = r
	g = q
	l = A
	i = B
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	p = u
	w = j
	x = k
m:
	a7 = m.G1
	an = 0
	if base.B2i32(a7 == an)|base.B2i32(C == an) != 0 {
		goto n
	}
	J = h
o:
	ba = m.G1
	if ba == 0 {
		goto p
	}
q:
	K = p
	y = J
	L = w
	N = x
r:
	bb = m.G1
	if bb == 0 {
		goto s
	}
t:
	O = K
	P = y
	Q = g
	R = l
	S = i
	T = L
	U = N
a:
	bc = m.G1
	if bc == 0 {
		goto u
	}
	V = O
	W = P
	X = Q
	Y = R
	Z = S
	aa = T
	ab = U
b:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(C == 1) != 0 {
		goto v
	}
w:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
	m.StepsLeft = b
	return
d:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 40
	aJ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+36))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = aK
	ad = aT
	ae = aS
	af = aL
	ag = aM
	q = aN
	A = aO
	B = aP
	j = aQ
	k = aR
	goto e
c:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aC
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = ay
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = az
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = aA
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aB
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 40
	m.StepsLeft = b
	return
f:
	aV = m.G2
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = aX - 4
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	C = a0
	goto g
h:
	a2 = m.G0
	D = a2 - 32
	m.G0 = D
	z = l1
	E = 0
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = 10
	aE = base.I64_div_u_s(z, aD)
	ah = base.I32_wrap_i64(z-aE*aD) | 48
	*(*uint8)(unsafe.Add(a, uint32(E+D+19))) = uint8(ah)
	F = E - 1
	if 9 < uint64(z) {
		z = aE
		E = F
		goto y
	}
	n = base.B2i32(F == 0)
	r = ah
	o = F
	s = D
	goto i
j:
	if n != 0 {
		O = n
		P = r
		Q = q
		R = A
		S = B
		T = j
		U = k
		goto a
	}
	G = 0 - o
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(t^-1) < uint32(G) {
		V = n
		W = r
		X = q
		Y = t
		Z = G
		aa = j
		ab = k
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+4)))
	aj = t - o
	u = base.B2i32(uint32(ai) < uint32(aj))
	h = ai
	g = aj
	l = t
	i = G
	goto k
l:
	if u == 0 {
		goto z
	}
	ak = 1
	if uint32(h) <= uint32(ak) {
		goto A
	}
	H = h
B:
	if 2 <= uint32(g) {
		goto C
	}
	al = H
D:
	am = f + 8
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	p = al
	w = a6
	x = am
	goto m
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(f+8)))
	K = u
	y = a5
	L = j
	N = k
	goto r
A:
	H = ak
	goto B
C:
	v = H
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v < 0 {
		V = v
		W = h
		X = g
		Y = l
		Z = i
		aa = j
		ab = k
		goto b
	}
	I = v << 1
	if uint32(I) < uint32(g) {
		v = I
		goto E
	}
	al = I
	goto D
n:
	m.StepsLeft = b - 1
	a8 = Fn5735(m, w, p, h)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == 1 {
		av = p
		aw = h
		ax = g
		ay = l
		az = i
		aA = w
		aB = x
		aC = 0
		goto c
	}
	J = a8
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = p
	*(*int32)(unsafe.Add(a, uint32(x))) = J
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	if i == 0 {
		O = K
		P = y
		Q = g
		R = l
		S = i
		T = L
		U = N
		goto a
	}
	base.MemoryCopy(m, y+l, o+s+20, i)
	goto t
u:
	m.G0 = s + 32
	m.StepsLeft = b
	return
v:
	ao = 0
	be = m.G1
	if be == 2 {
		goto F
	}
	ap = ao
G:
	bl = m.G1
	if bl == 2 {
		goto H
	}
	aq = ao
I:
	bs = m.G1
	if bs == 0 {
		goto J
	}
	ac = ap
K:
	bu = m.G1
	ar = 0
	if base.B2i32(bu == ar)|base.B2i32(aq == ar) != 0 {
		goto L
	}
M:
	bx = m.G1
	if bx == 0 {
		goto N
	}
O:
	au = 1
	bI = m.G1
	if bI == au {
		av = V
		aw = W
		ax = X
		ay = Y
		az = Z
		aA = aa
		aB = ab
		aC = au
		goto c
	}
	goto w
F:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	ap = bk
	goto G
P:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = 0
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	at = 4
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + at
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = ac
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + at
	goto O
H:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 4
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	aq = br
	goto I
J:
	bt = *(*int32)(unsafe.Add(a, _consts[85]))
	ac = bt
	goto K
L:
	as = 1
	m.StepsLeft = b - 1
	bv = Fn12575(m, 25392768, 33, as, ac)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == as {
		goto P
	}
	goto M
N:
	m.StepsLeft = b - 1
	Fn12422(m)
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
func Fn11569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, ah, ai, aj, ak, al, d, am, an, ao, ap, aq, ar, as, at, p int32
	var f, z, A, k, H, q, r, au, av, aw, ax, ay, az, aA, l, aB int32
	var s, aC, t, aD, aE, aF, I, g, J, n, o, aG, aH, B, K, L int32
	var u, aI, N, aJ, aK, O, c, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var P, aU, Q, R, aV, aW, aX, S, aY, aZ, a0, a1, a2, a3, a4, T int32
	var a5, a6, C, D, E, a7, U, a8, a9, ba, bb, bc, bd, be, V, bf int32
	var bg, bh, bi, bj, bk, bl, W, bm, bn, h, F, bo, X, bp, bq, br int32
	var bs, bt, bu, bv, bw, Y, bx, by, bz, bA, bB, bC, bD, Z, aa, ab int32
	var bE, ac, bF, bG, bH, bI, bJ, bK, bL, ad, bM, bN, bO, bP, bQ, bR int32
	var bS, ae, bT, bU, i, G, bV, af, bW, bX, bY, bZ, b0, b1, b2, b3 int32
	var ag, b4, b5, b6, b7, b8, b9, ca, v, w, x, y, cb, cc, cd, ce int32
	var cf, cg, e, ch, ci, cj int32
	_, _ = bp, bW
	j = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	p = l0
	f = l1
	z = l2
	A = l3
	k = l4
	H = j
	q = j
	r = j
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	l = j
g:
	aB = m.G1
	if aB != 0 {
		goto h
	}
	s = base.B2i32(331 <= uint32(k))
i:
	aC = m.G1
	if aC == 0 {
		goto j
	}
	g = s
	J = j
	n = q
	o = r
k:
	aG = m.G1
	if aG == 0 {
		goto l
	}
m:
	aI = m.G1
	N = 0
	if base.B2i32(aI == N)|base.B2i32(l == N) != 0 {
		goto n
	}
	O = g
o:
	c = O
p:
	aL = m.G1
	if aL == 0 {
		goto q
	}
r:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(l == 1) != 0 {
		goto s
	}
t:
	a6 = m.G1
	if a6 == 0 {
		goto u
	}
	C = c
	D = n
	E = o
v:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(l == 2) != 0 {
		goto w
	}
x:
	bD = m.G1
	if bD == 0 {
		goto y
	}
	Z = C
	aa = D
	ab = E
z:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(l == 3) != 0 {
		goto A
	}
B:
	ca = m.G1
	if ca == 0 {
		goto C
	}
	m.StepsLeft = b
	return
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 32
	al = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+24))
	as = *(*int32)(unsafe.Add(a, uint32(d)+28))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = am
	f = at
	z = an
	A = ao
	k = ap
	H = aq
	q = ar
	r = as
	goto e
a:
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = y
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf + 4
	cg = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = x
	ch = m.G2
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = cj + 32
	m.StepsLeft = b
	return
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	l = aA
	goto g
h:
	s = H
	goto i
j:
	if s != 0 {
		C = s
		D = q
		E = r
		goto v
	}
	t = k * 12
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[86]))))
	if aD != 0 {
		Z = t
		aa = q
		ab = r
		goto z
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[87]))))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[88])))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	g = I
	J = base.B2i32(I == 0)
	n = aE
	o = aF
	goto k
l:
	if J != 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+4)))
	B = *(*int32)(unsafe.Add(a, uint32(g+8)))
	K = aH - B
	L = g + B
	u = (-12 - L) & 3
	if uint32(K) < uint32(u) {
		goto b
	}
	if !(uint32(K-u) < 24) {
		*(*int32)(unsafe.Add(a, uint32(g+8))) = u + B + 24
		c = u + (L + 12)
		goto p
	}
b:
	goto m
n:
	m.StepsLeft = b - 1
	aJ = Fn11503(m, p, 24, 4)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		v = g
		w = n
		x = o
		y = 0
		goto a
	}
	O = aJ
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto r
s:
	aN = m.G1
	if aN == 2 {
		goto D
	}
	P = 0
E:
	aU = m.G1
	if aU == 0 {
		goto F
	}
G:
	aX = m.G1
	S = 0
	if base.B2i32(aX == S)|base.B2i32(P == S) != 0 {
		goto H
	}
I:
	aZ = m.G1
	if aZ == 0 {
		goto J
	}
c:
	T = 1
	a5 = m.G1
	if a5 == T {
		v = c
		w = n
		x = o
		y = T
		goto a
	}
	goto t
K:
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = 0
	a2 = m.G2
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = a4 + 4
	goto c
D:
	aO = m.G2
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aQ - 4
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	P = aT
	goto E
F:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q == -1 {
		goto G
	}
	R = f + 4
	aV = *(*int32)(unsafe.Add(a, uint32(R)))
	if aV == 0 {
		goto L
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = c
M:
	*(*int32)(unsafe.Add(a, uint32(f))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = c
	goto c
L:
	*(*int32)(unsafe.Add(a, uint32(R))) = c
	goto M
H:
	m.StepsLeft = b - 1
	Fn11603(m)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto K
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.StepsLeft = b
	return
w:
	U = 0
	a8 = m.G1
	if a8 == 2 {
		goto N
	}
	V = U
O:
	bf = m.G1
	if bf == 2 {
		goto P
	}
	W = U
Q:
	bm = m.G1
	if bm == 0 {
		goto R
	}
	F = V
S:
	bo = m.G1
	X = 0
	if base.B2i32(bo == X)|base.B2i32(W == X) != 0 {
		goto T
	}
U:
	br = m.G1
	if br == 0 {
		goto V
	}
W:
	bC = m.G1
	if bC == 1 {
		v = C
		w = D
		x = E
		y = 2
		goto a
	}
	goto x
N:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 4
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	V = be
	goto O
X:
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = 0
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	Y = 4
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + Y
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(by))) = F
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB + Y
	goto W
P:
	bg = m.G2
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = bi - 4
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	W = bl
	goto Q
R:
	bn = m.G0
	h = bn - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 2077
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 25229070
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 25298642
	*(*int32)(unsafe.Add(a, uint32(h))) = 25339504
	F = h
	goto S
T:
	m.StepsLeft = b - 1
	bp = Fn12569(m, 28474384, 25401602, F)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto X
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ac = 0
	bF = m.G1
	if bF == 2 {
		goto Y
	}
	ad = ac
Z:
	bM = m.G1
	if bM == 2 {
		goto aa
	}
	ae = ac
ab:
	bT = m.G1
	if bT == 0 {
		goto ac
	}
	G = ad
ad:
	bV = m.G1
	af = 0
	if base.B2i32(bV == af)|base.B2i32(ae == af) != 0 {
		goto ae
	}
af:
	bY = m.G1
	if bY == 0 {
		goto ag
	}
ah:
	b9 = m.G1
	if b9 == 1 {
		v = Z
		w = aa
		x = ab
		y = 3
		goto a
	}
	goto B
Y:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	ad = bL
	goto Z
ai:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = 0
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + ag
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = G
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + ag
	goto ah
aa:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 4
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	ae = bS
	goto ab
ac:
	bU = m.G0
	i = bU - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 2081
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 25229070
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25298642
	*(*int32)(unsafe.Add(a, uint32(i))) = 25263614
	G = i
	goto ad
ae:
	m.StepsLeft = b - 1
	bW = Fn12569(m, 28474384, 25401602, G)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto ai
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11612(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, am, an, ao, ap, aq, j, ar, as, at, au, av, p, d, f, q int32
	var A, aw, ax, ay, az, aA, aB, aC, t, aD, B, u, c, aE, C, k int32
	var g, D, aF, aG, v, E, F, r, aH, G, aI, aJ, H, aK, aL, I int32
	var l, n, aM, w, J, s, K, x, L, N, O, e, h, P, aN, Q int32
	var R, y, S, aO, T, U, V, W, X, aP, Y, Z, aa, aQ, ab, aR int32
	var aS, aT, aU, aV, aW, aX, ac, aY, aZ, a0, a1, a2, a3, a4, ad, a5 int32
	var a6, z, a7, ae, af, a8, a9, ba, bb, bc, bd, be, bf, ag, bg, bh int32
	var bi, bj, bk, ah, bl, bm, ai, aj, ak, al, bn, bo, bp, bq, br, bs int32
	var o, bt, bu, bv int32
	var bw, bx, by int64
	_ = a8
	i = 0
	am = m.G1
	if am == 2 {
		goto c
	}
	p = l0
	d = l1
	f = l2
	q = i
	A = i
d:
	aw = m.G1
	if aw == 2 {
		goto e
	}
	t = i
f:
	aD = m.G1
	if aD == 0 {
		goto g
	}
	u = i
	c = A
h:
	aE = m.G1
	if aE == 0 {
		goto i
	}
	k = u
	g = q
	D = i
j:
	aF = m.G1
	if aF == 0 {
		goto k
	}
l:
	aH = m.G1
	G = 0
	if base.B2i32(aH == G)|base.B2i32(t == G) != 0 {
		goto m
	}
	H = g
n:
	aK = m.G1
	if aK == 0 {
		goto o
	}
	I = c
p:
	l = H
	n = I
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	T = d
	U = n
s:
	V = T
	W = l
	X = U
t:
	aP = m.G1
	if aP == 0 {
		goto u
	}
	Y = V
	Z = W
	aa = X
v:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(t == 1) != 0 {
		goto w
	}
x:
	bm = m.G1
	if bm == 0 {
		goto y
	}
	m.StepsLeft = b
	return
c:
	an = m.G2
	ao = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ap - 20
	aq = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	as = *(*int32)(unsafe.Add(a, uint32(j)+4))
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	av = *(*int32)(unsafe.Add(a, uint32(j)+16))
	p = ar
	d = as
	f = at
	q = av
	A = au
	goto d
a:
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = al
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 4
	bs = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ak
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aj
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 20
	m.StepsLeft = b
	return
e:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	t = aC
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	u = base.B2i32(B == 0)
	c = B
	goto h
i:
	if u != 0 {
		V = d
		W = q
		X = c
		goto t
	}
	if 1073741824 <= uint32(c) {
		Y = d
		Z = q
		aa = c
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	k = C
	g = c << 2
	D = base.B2i32(C == 0)
	goto j
k:
	if D != 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k+4)))
	v = *(*int32)(unsafe.Add(a, uint32(k+8)))
	E = aG - v
	F = k + v
	r = (-12 - F) & 3
	if uint32(E) < uint32(r) {
		goto b
	}
	if !(uint32(E-r) < uint32(g)) {
		*(*int32)(unsafe.Add(a, uint32(k+8))) = r + (g + v)
		l = r + (F + 12)
		n = c
		goto q
	}
b:
	goto l
m:
	m.StepsLeft = b - 1
	aI = Fn11503(m, d, g, 4)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		ai = d
		aj = g
		ak = c
		al = 0
		goto a
	}
	H = aI
	goto n
o:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	I = aL
	goto p
r:
	w = 4
	J = *(*int32)(unsafe.Add(a, uint32(f+w)))
	s = (J - w) & -32
	K = s | w
	x = J - K
	L = x >> 2
	if x != 0 {
		goto z
	}
A:
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if N != 0 {
		goto B
	}
	y = s
	S = n
C:
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	*(*int32)(unsafe.Add(a, uint32(p))) = s
	*(*int32)(unsafe.Add(a, uint32(f+4))) = l
	T = y
	U = S
	goto s
z:
	base.MemoryCopy(m, l+(n-L)<<2, K, x)
	goto A
B:
	O = 2
	e = N
	h = l + (n<<(uint(O)%32) - L<<(uint(O)%32)) - 28
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = 28
	aN = *(*int32)(unsafe.Add(a, uint32(e+P)))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aN
	bw = *(*int64)(unsafe.Add(a, uint32(e+20)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(e+12)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(e+4)))
	*(*int64)(unsafe.Add(a, uint32(h))) = by
	Q = h - P
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R != 0 {
		e = R
		h = Q
		goto D
	}
	y = e
	S = Q
	goto C
u:
	m.StepsLeft = b
	return
w:
	ab = 0
	aR = m.G1
	if aR == 2 {
		goto E
	}
	ac = ab
F:
	aY = m.G1
	if aY == 2 {
		goto G
	}
	ad = ab
H:
	a5 = m.G1
	if a5 == 0 {
		goto I
	}
	z = ac
J:
	a7 = m.G1
	ae = 0
	if base.B2i32(a7 == ae)|base.B2i32(ad == ae) != 0 {
		goto K
	}
L:
	ba = m.G1
	if ba == 0 {
		goto M
	}
N:
	ah = 1
	bl = m.G1
	if bl == ah {
		ai = Y
		aj = Z
		ak = aa
		al = ah
		goto a
	}
	goto x
E:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 4
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	ac = aX
	goto F
O:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = 0
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + ag
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = z
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk + ag
	goto N
G:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	ad = a4
	goto H
I:
	a6 = *(*int32)(unsafe.Add(a, _consts[85]))
	z = a6
	goto J
K:
	af = 1
	m.StepsLeft = b - 1
	a8 = Fn12575(m, 25392768, 33, af, z)
	a = m.M
	b = m.StepsLeft
	a9 = m.G1
	if a9 == af {
		goto O
	}
	goto L
M:
	m.StepsLeft = b - 1
	Fn12422(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var t, Z, aa, ab, ac, ad, f, ae, af, ag, ah, ai, aj, ak, j, u int32
	var c, n, k, J, p, al, am, an, ao, ap, aq, ar, v, as, at, b int32
	var au, av, aw, o, q, K, g, ax, w, x, y, z, A, B, ay, L int32
	var az, aA, C, aB, D, h, e, N, aC, r, aD, l, E, aE, O, aF int32
	var s, aG, P, F, G, H, Q, aH, aI, R, aJ, S, I, aK, T, U int32
	var V, W, X, Y, aL, aM, aN, aO, aP, aQ, i, aR, aS, aT int32
	t = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	j = l0
	u = l1
	c = l2
	n = l3
	k = l4
	J = t
	p = t
e:
	al = m.G1
	if al == 2 {
		goto f
	}
	v = t
g:
	as = m.G1
	if as == 0 {
		goto h
	}
	b = J
i:
	au = m.G1
	if au == 0 {
		goto j
	}
	z = u
	A = n
	B = p
k:
	ay = m.G1
	L = 0
	if base.B2i32(ay == L)|base.B2i32(v == L) != 0 {
		goto l
	}
	C = j
m:
	aB = m.G1
	if aB == 0 {
		goto n
	}
	D = C
	h = z
	e = A
	N = B
o:
	aC = m.G1
	if aC != 0 {
		goto p
	}
	r = base.B2i32(b == 0)
q:
	aD = m.G1
	if aD == 0 {
		goto r
	}
	H = b
	Q = r
s:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(v == 1) != 0 {
		goto t
	}
	S = H
u:
	I = S
v:
	aK = m.G1
	if aK == 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 28
	ad = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	af = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	j = ae
	u = ak
	c = af
	n = ag
	k = ah
	J = ai
	p = aj
	goto e
c:
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = Y
	aN = m.G2
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aP + 4
	aQ = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(i))) = T
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = X
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT + 28
	m.StepsLeft = d
	return 0
f:
	am = m.G2
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(am))) = ao - 4
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	v = ar
	goto g
h:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	b = at
	goto i
j:
	if n != 0 {
		D = j
		h = u
		e = n
		N = p
		goto o
	}
	av = base.B2i32(b == 0)
	if b == 0 {
		w = av
		x = n
		y = p
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b+4)))
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	q = aw - o
	K = o + b
	g = (k - 1) & (-12 - K)
	if uint32(q) < uint32(g) {
		w = o
		x = g
		y = q
		goto a
	}
	ax = base.B2i32(uint32(q-g) < uint32(c))
	if uint32(q-g) < uint32(c) {
		w = o
		x = g
		y = ax
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = g + (o + c)
	m.StepsLeft = d
	return g + (K + 12)
a:
	z = w
	A = x
	B = y
	goto k
l:
	m.StepsLeft = d - 1
	az = Fn11503(m, j, c, k)
	a = m.M
	d = m.StepsLeft
	aA = m.G1
	if aA == 1 {
		T = j
		U = z
		V = A
		W = b
		X = B
		Y = 0
		goto c
	}
	C = az
	goto m
n:
	m.StepsLeft = d
	return C
p:
	r = N
	goto q
r:
	if r == 0 {
		goto x
	}
	aF = base.B2i32(uint32(e) < uint32(c))
	if uint32(e) < uint32(c) {
		F = aF
		G = r
		goto b
	}
	m.StepsLeft = d
	return h
b:
	H = F
	Q = G
	goto s
y:
	s = (k - 1) & (0 - E)
	aG = *(*int32)(unsafe.Add(a, uint32(b+4)))
	P = aG - l
	if uint32(P) < uint32(s) {
		F = b
		G = l
		goto b
	}
	if uint32(P-s) < uint32(c) {
		F = b
		G = l
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = s + (c + l)
	I = s + E
	goto v
x:
	l = *(*int32)(unsafe.Add(a, uint32(b+8)))
	E = l + b + 12
	if E != h+e {
		goto z
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+4)))
	O = l - e
	if !(uint32(aE-O) < uint32(c)) {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = c + O
		m.StepsLeft = d
		return h
	}
z:
	if uint32(e) < uint32(c) {
		goto y
	}
	m.StepsLeft = d
	return h
t:
	m.StepsLeft = d - 1
	aI = Fn11503(m, D, c, k)
	a = m.M
	d = m.StepsLeft
	R = 1
	aJ = m.G1
	if aJ == R {
		T = D
		U = h
		V = e
		W = H
		X = Q
		Y = R
		goto c
	}
	S = aI
	goto u
w:
	if e != 0 {
		goto A
	}
B:
	m.StepsLeft = d
	return I
A:
	base.MemoryCopy(m, I, h, e)
	goto B
}
func Fn12026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aR, aS, aT, aU, aV, d, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, f, q, A, Q, R, aj, ak, r, o, p, a6, a7, a8, a9, ba int32
	var bb, bc, B, bd, be, al, C, c, bf, am, an, bg, bh, bi, bj, bk int32
	var ao, bl, bm, D, s, bn, bo, bp, bq, br, bs, bt, ap, bu, bv, aq int32
	var bw, bx, ar, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, as, bI, bJ int32
	var bK, at, bL, t, bM, bN, j, bO, g, bP, E, au, av, aw, F, u int32
	var ax, S, ay, bQ, az, T, aA, G, H, I, J, K, bR, aB, bS, v int32
	var w, x, y, z, bT, U, bU, aC, bV, L, V, aD, bW, N, bX, bY int32
	var bZ, b0, b1, k, b2, b3, b4, b5, b6, b7, b8, O, W, X, Y, Z int32
	var aa, aE, b9, ca, cb, cc, cd, ce, cf, aF, cg, aG, l, aH, ch, ci int32
	var ab, aI, aJ, P, cj, aK, ck, cl, aL, h, cm, cn, co, cp, cq, cr int32
	var cs, ct, n, cu, cv, cw, aM, cx, aN, cy, ac, ad, ae, af, ag, ah int32
	var ai, cz, cA, cB, cC, cD, cE, e, cF, cG, cH int32
	var cI, aO, aP, cJ, aQ, cK int64
	i = 0
	aR = m.G1
	if aR == 2 {
		goto f
	}
	f = l0
	q = l1
	A = l2
	Q = l3
	R = i
	aj = i
	ak = i
	r = i
	o = i
	p = i
g:
	a6 = m.G1
	if a6 == 2 {
		goto h
	}
	B = i
i:
	bd = m.G1
	if bd == 0 {
		goto j
	}
	C = aj
	c = ak
k:
	bf = m.G1
	am = 0
	if base.B2i32(bf == am)|base.B2i32(B == am) != 0 {
		goto l
	}
	t = R
m:
	bM = m.G1
	if bM == 0 {
		goto n
	}
	j = C
o:
	bO = m.G1
	if bO == 0 {
		goto p
	}
	G = t
	H = j
	I = r
	J = o
	K = p
q:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(B == 1) != 0 {
		goto r
	}
s:
	v = G
	w = H
	x = I
	y = J
	z = K
a:
	bT = m.G1
	if bT == 0 {
		goto t
	}
	L = f
	V = v
	aD = w
u:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(B == 2) != 0 {
		goto v
	}
	aN = L
w:
	cy = m.G1
	if cy == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU - 40
	aV = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aV)))
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = aW
	q = a5
	A = aX
	Q = aY
	R = aZ
	aj = a0
	ak = a1
	r = a2
	o = a3
	p = a4
	goto g
b:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = ai
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ad
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = af
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ah
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 40
	m.StepsLeft = b
	return 0
h:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 4
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	B = bc
	goto i
j:
	be = m.G0
	al = be - 32
	m.G0 = al
	C = f + 364
	c = al
	goto k
l:
	an = 0
	bg = m.G1
	if bg == 2 {
		goto y
	}
	D = C
	s = A
z:
	bn = m.G1
	if bn == 2 {
		goto A
	}
	ap = an
B:
	bu = m.G1
	bv = m.G1
	if bv != 0 {
		goto C
	}
	aq = base.B2i32(s == 0)
D:
	if bu|aq == 0 {
		goto E
	}
F:
	bx = m.G1
	ar = 0
	if base.B2i32(bx == ar)|base.B2i32(ap == ar) != 0 {
		goto G
	}
H:
	bz = m.G1
	if bz == 0 {
		goto I
	}
J:
	bA = m.G1
	if bA == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bL = m.G1
	if bL == 1 {
		ac = f
		ad = R
		ae = C
		af = r
		ag = o
		ah = p
		ai = 0
		goto b
	}
	t = at
	goto m
y:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 8
	bk = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(ao)))
	bm = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	D = bl
	s = bm
	goto z
L:
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = 0
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 4
	bH = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(as))) = D
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = s
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK + 8
	at = 0
	goto c
A:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ap = bt
	goto B
C:
	aq = an
	goto D
E:
	bw = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if uint32(s) <= uint32(bw) {
		goto J
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn12479(m, 25253896, 25298520, 310, 25182128)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto L
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bB = *(*int32)(unsafe.Add(a, uint32(D+4)))
	at = bB + s<<3 - 8
	goto c
n:
	bN = *(*int32)(unsafe.Add(a, uint32(t+4)))
	j = base.B2i32(bN != 2)
	goto o
p:
	if j != 0 {
		v = t
		w = j
		x = r
		y = o
		z = p
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bP != 95 {
		v = g
		w = j
		x = r
		y = o
		z = p
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if E == 48 {
		v = g
		w = j
		x = E
		y = o
		z = p
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(q)+4))
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if base.B2i32(uint32((E-48)&255) < 10) == 0 {
		v = g
		w = j
		x = E
		y = au
		z = av
		goto a
	}
	aw = 0
	F = g
	u = 2
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(u) < 8 {
		goto N
	}
	ax = 8
	cI = *(*int64)(unsafe.Add(a, uint32(F)))
	aO = cI ^ base.I64_extend_i32_u(aw)*72340172838076673
	aP = -9187201950435737472
	if (72340172838076672-aO|aO)&aP == aP {
		F = F + ax
		u = u - ax
		goto M
	}
O:
	S = 0
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = S + F
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if bQ == aw {
		T = ay
		goto Q
	}
	az = S + 1
	if u != az {
		S = az
		goto P
	}
R:
	T = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	if T != 0 {
		goto S
	}
	aA = 2
T:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aA
	cJ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cJ
	G = f + 276
	H = c + 8
	I = f + 4
	J = au
	K = av
	goto q
N:
	if u == 0 {
		goto R
	}
	goto O
S:
	aA = T - g
	goto T
r:
	m.StepsLeft = b - 1
	Fn11575(m, I, G, K, J, 213, H)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bS = m.G1
	if bS == aB {
		ac = f
		ad = G
		ae = H
		af = I
		ag = J
		ah = K
		ai = aB
		goto b
	}
	goto s
t:
	U = f + 28
	bU = *(*int32)(unsafe.Add(a, uint32(U)))
	aC = bU + 1
	*(*int32)(unsafe.Add(a, uint32(U))) = aC
	aQ = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aQ
	bV = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aQ
	L = bV
	V = aC
	aD = U
	goto u
v:
	N = 0
	bX = m.G1
	if bX == 2 {
		goto U
	}
	O = L
	W = V
	X = N
	Y = c
	Z = A
	aa = Q
	aE = N
V:
	b9 = m.G1
	if b9 == 2 {
		goto W
	}
	aF = N
X:
	cg = m.G1
	if cg == 0 {
		goto Y
	}
	l = aE
	aH = N
Z:
	ch = m.G1
	if ch == 0 {
		goto aa
	}
ab:
	cj = m.G1
	aK = 0
	if base.B2i32(cj == aK)|base.B2i32(aF == aK) != 0 {
		goto ac
	}
	aL = l
ad:
	h = aL
ae:
	cm = m.G1
	if cm == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cx = m.G1
	if cx == 1 {
		ac = L
		ad = V
		ae = aD
		af = x
		ag = y
		ah = z
		ai = 2
		goto b
	}
	aN = aM
	goto w
U:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 28
	b1 = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(b1)))
	b2 = *(*int32)(unsafe.Add(a, uint32(k)))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	b8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	O = b2
	W = b8
	X = b3
	Y = b4
	Z = b5
	aa = b6
	aE = b7
	goto V
ag:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(n))) = O
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = l
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 28
	aM = 0
	goto d
W:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 4
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	aF = cf
	goto X
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(O)))
	l = aG
	aH = base.B2i32(aG == 0)
	goto Z
aa:
	if aH != 0 {
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(l+8)))
	aI = ci - ab
	aJ = l + ab
	P = (-12 - aJ) & 3
	if uint32(aI) < uint32(P) {
		goto e
	}
	if !(uint32(aI-P) < 24) {
		*(*int32)(unsafe.Add(a, uint32(l+8))) = P + ab + 24
		h = P + (aJ + 12)
		goto ae
	}
e:
	goto ab
ac:
	m.StepsLeft = b - 1
	ck = Fn11503(m, O, 24, 4)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		goto ag
	}
	aL = ck
	goto ad
af:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = W
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(X)
	cn = 98
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(cn)
	cK = *(*int64)(unsafe.Add(a, uint32(Y)))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = cK
	aM = h
	goto d
x:
	m.G0 = c + 32
	m.StepsLeft = b
	return aN
}
func Fn12031(m *base.Module, l0 int32, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ad, ae, af, ag, ah, d, ai, aj, ak, al, am, an, ao, ap, aq int32
	var b, h, i, I, J, K, L, N, O, ar, as, at, au, av, aw, ax int32
	var j, ay, az, P, Q, C, f, q, aA, aB, aC, aD, R, aE, aF, aG int32
	var D, k, r, s, aH, S, T, aI, aJ, aK, aL, aM, U, aN, aO, t int32
	var u, aP, aQ, aR, aS, aT, aU, aV, V, aW, aX, W, X, aY, Y, aZ int32
	var a0, a1, Z, a2, aa, a3, a4, a5, a6, a7, a8, ab, a9, ba, bb, bc int32
	var bd, l, n, o, p, be, ac, bf, bg, bh, bi, bj, bk, E, F, G int32
	var H, bl, bm, bn, v, w, x, y, z, A, B, bo, bp, bq, br, bs int32
	var bt, e, bu, bv, bw int32
	var bx int64
	g = 0
	ad = m.G1
	if ad == 2 {
		goto e
	}
	b = l0
	h = l1
	i = l2
	I = g
	J = g
	K = g
	L = g
	N = g
	O = g
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	j = g
h:
	ay = m.G1
	if ay == 0 {
		goto i
	}
	C = J
	f = K
	q = L
j:
	aA = m.G1
	if aA == 0 {
		goto k
	}
	D = I
	k = C
	r = N
	s = O
l:
	aH = m.G1
	S = 0
	if base.B2i32(aH == S)|base.B2i32(j == S) != 0 {
		goto m
	}
n:
	bd = m.G1
	if bd == 0 {
		goto o
	}
	l = k
	n = q
	o = r
	p = s
p:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
r:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(j == 2) != 0 {
		goto s
	}
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	E = h
	F = i
	G = l
	H = n
v:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(j == 3) != 0 {
		goto w
	}
b:
	bn = m.G1
	if bn == 0 {
		goto x
	}
y:
	m.StepsLeft = c
	return
e:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 36
	ah = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	am = *(*int32)(unsafe.Add(a, uint32(d)+16))
	an = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	b = ai
	h = aj
	i = ak
	I = aq
	J = al
	K = am
	L = an
	N = ao
	O = ap
	goto f
a:
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = B
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 4
	bt = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = D
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw + 36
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
	j = ax
	goto h
i:
	az = m.G0
	P = az - 16
	m.G0 = P
	Q = *(*int32)(unsafe.Add(a, uint32(b+196)))
	C = base.B2i32(Q != 11)
	f = P
	q = Q
	goto j
k:
	if C != 0 {
		goto c
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(b+328))))
	if aB&64 == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+316)))
	aD = *(*int32)(unsafe.Add(a, uint32(b+320)))
	R = *(*int32)(unsafe.Add(a, uint32(aC+aD<<3)))
	if R == 6 {
		goto b
	}
	if R == 33 {
		goto b
	}
c:
	aE = *(*int32)(unsafe.Add(a, uint32(b+172)))
	aF = *(*int32)(unsafe.Add(a, uint32(b+200)))
	aG = *(*int32)(unsafe.Add(a, uint32(b+204)))
	D = aG
	k = aF
	r = aE
	s = f + 8
	goto l
m:
	T = 0
	aI = m.G1
	if aI == 2 {
		goto z
	}
	t = s
	u = q
A:
	aP = m.G1
	if aP == 2 {
		goto B
	}
	V = T
C:
	aW = m.G1
	aX = m.G1
	if aX != 0 {
		goto D
	}
	W = base.B2i32(4294967125 < uint32(u-171))
E:
	if W != 0 {
		goto F
	}
	X = 1
G:
	if X != 0 {
		goto H
	}
I:
	a1 = m.G1
	if a1 == 0 {
		goto J
	}
d:
	bc = m.G1
	if bc == 1 {
		v = h
		w = i
		x = k
		y = q
		z = r
		A = s
		B = 0
		goto a
	}
	goto n
z:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 8
	aM = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	aO = *(*int32)(unsafe.Add(a, uint32(U)+4))
	t = aN
	u = aO
	goto A
K:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = t
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = u
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 8
	goto d
B:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	V = aV
	goto C
D:
	W = T
	goto E
F:
	X = aW
	goto G
H:
	aY = m.G1
	Y = 0
	if base.B2i32(aY == Y)|base.B2i32(V == Y) != 0 {
		goto L
	}
M:
	a0 = m.G1
	if a0 == 0 {
		goto N
	}
	goto I
L:
	m.StepsLeft = c - 1
	Fn12479(m, 25372750, 25298290, 723, 25249020)
	a = m.M
	c = m.StepsLeft
	aZ = m.G1
	if aZ == 1 {
		goto K
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	Z = u << 1
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[89]))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[90]))))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = a2 - aa
	*(*int32)(unsafe.Add(a, uint32(t))) = aa + 27887792
	goto d
o:
	bx = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = bx
	l = D - k
	n = b + 4
	o = k - r
	p = b + 276
	goto p
q:
	m.StepsLeft = c - 1
	Fn11575(m, n, p, o, l, 91, f)
	a = m.M
	c = m.StepsLeft
	ac = 1
	bf = m.G1
	if bf == ac {
		v = h
		w = i
		x = l
		y = n
		z = o
		A = p
		B = ac
		goto a
	}
	goto r
s:
	m.StepsLeft = c - 1
	Fn11874(m, b)
	a = m.M
	c = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		v = h
		w = i
		x = l
		y = n
		z = o
		A = p
		B = 2
		goto a
	}
	goto t
u:
	bj = *(*int32)(unsafe.Add(a, uint32(b+184)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj*12)+uint32(_consts[91])))
	E = h & 4
	F = (i + 1) & 65535
	G = f + 8
	H = bk
	goto v
w:
	m.StepsLeft = c - 1
	Fn11914(m, G, b, H, E, 97, F)
	a = m.M
	c = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		v = E
		w = F
		x = G
		y = H
		z = o
		A = p
		B = 3
		goto a
	}
	goto b
x:
	m.G0 = f + 16
	goto y
}
func Fn12087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var q, aA, aB, aC, aD, aE, k, aF, aG, aH, aI, aJ, aK, e, f, g int32
	var R, S, r, aL, aM, aN, aO, aP, aQ, aR, s, aS, aT, T, aU, b int32
	var l, aV, aW, U, V, aX, aY, aZ, a0, a1, a2, a3, W, a4, a5, a6 int32
	var a7, a8, a9, ba, X, bb, bc, n, y, bd, Y, be, bf, bg, bh, bi int32
	var bj, bk, bl, Z, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, aa, ab int32
	var bw, ac, bx, by, bz, bA, bB, bC, bD, ad, bE, bF, bG, bH, bI, bJ int32
	var bK, ae, bL, bM, o, z, bN, af, bO, bP, bQ, bR, bS, bT, bU, bV int32
	var ag, bW, bX, bY, bZ, b0, ah, b1, b2, b3, ai, b4, aj, A, ak, al int32
	var t, am, an, b5, ao, b6, B, u, C, ap, D, b7, v, b8, b9, ca int32
	var cb, cc, h, cd, ce, cf, cg, ch, ci, cj, w, E, F, G, H, I int32
	var aq, ck, cl, cm, cn, co, cp, cq, ar, cr, as, i, at, cs, ct, J int32
	var au, av, x, cu, aw, cv, cw, ax, d, cx, cy, cz, cA, cB, cC, cD int32
	var cE, j, cF, cG, cH, ay, cI, az, cJ, K, L, N, O, P, Q, cK int32
	var cL, cM, cN, cO, cP, p, cQ, cR, cS int32
	var cT, cU, cV, cW, cX, cY int64
	_, _ = be, bO
	q = 0
	aA = m.G1
	if aA == 2 {
		goto d
	}
	e = l0
	f = l1
	g = l2
	R = q
	S = q
	r = q
e:
	aL = m.G1
	if aL == 2 {
		goto f
	}
	s = q
g:
	aS = m.G1
	if aS == 0 {
		goto h
	}
	b = R
	l = S
i:
	aV = m.G1
	if aV == 0 {
		goto j
	}
k:
	aW = m.G1
	U = 0
	if base.B2i32(aW == U)|base.B2i32(s == U) != 0 {
		goto l
	}
m:
	bs = m.G1
	if bs == 0 {
		goto n
	}
o:
	bt = m.G1
	bu = m.G1
	if bu != 0 {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	aa = base.B2i32(bv == 95)
q:
	if aa != 0 {
		goto r
	}
	ab = 1
s:
	if ab != 0 {
		goto t
	}
u:
	b3 = m.G1
	if b3 == 0 {
		goto v
	}
	B = e
	u = f
	C = g
	ap = l
	D = r
w:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(s == 2) != 0 {
		goto x
	}
	az = u
y:
	cJ = m.G1
	if cJ == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aB = m.G2
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = aD - 24
	aE = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aE)))
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	aG = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = aF
	f = aK
	g = aG
	R = aH
	S = aI
	r = aJ
	goto e
a:
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = Q
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 4
	cP = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cP)))
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = O
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = P
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 24
	m.StepsLeft = c
	return 0
f:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	s = aR
	goto g
h:
	aT = m.G0
	T = aT - 48
	m.G0 = T
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	b = T
	l = aU - 151
	goto i
j:
	switch l {
	case 0, 15:
		goto o
	default:
	}
	goto k
l:
	V = 0
	aX = m.G1
	if aX == 2 {
		goto A
	}
	W = V
B:
	a4 = m.G1
	if a4 == 2 {
		goto C
	}
	X = V
D:
	bb = m.G1
	if bb == 0 {
		goto E
	}
	y = W
F:
	bd = m.G1
	Y = 0
	if base.B2i32(bd == Y)|base.B2i32(X == Y) != 0 {
		goto G
	}
H:
	bg = m.G1
	if bg == 0 {
		goto I
	}
J:
	br = m.G1
	if br == 1 {
		K = e
		L = f
		N = g
		O = l
		P = r
		Q = 0
		goto a
	}
	goto m
A:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	W = a3
	goto B
K:
	bh = m.G2
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = 0
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	Z = 4
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl + Z
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = y
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + Z
	goto J
C:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	X = ba
	goto D
E:
	bc = m.G0
	n = bc - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 5816
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = 25259182
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25298506
	*(*int32)(unsafe.Add(a, uint32(n))) = 25311500
	y = n
	goto F
G:
	m.StepsLeft = c - 1
	be = Fn12569(m, 28474384, 25401602, y)
	a = m.M
	c = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		goto K
	}
	goto H
I:
	m.StepsLeft = c - 1
	Fn12422(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	aa = l
	goto q
r:
	ab = bt
	goto s
t:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(s == 1) != 0 {
		goto L
	}
M:
	b2 = m.G1
	if b2 == 0 {
		goto N
	}
	goto u
L:
	ac = 0
	bx = m.G1
	if bx == 2 {
		goto O
	}
	ad = ac
P:
	bE = m.G1
	if bE == 2 {
		goto Q
	}
	ae = ac
R:
	bL = m.G1
	if bL == 0 {
		goto S
	}
	z = ad
T:
	bN = m.G1
	af = 0
	if base.B2i32(bN == af)|base.B2i32(ae == af) != 0 {
		goto U
	}
V:
	bQ = m.G1
	if bQ == 0 {
		goto W
	}
X:
	ah = 1
	b1 = m.G1
	if b1 == ah {
		K = e
		L = f
		N = g
		O = l
		P = r
		Q = ah
		goto a
	}
	goto M
O:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ad = bD
	goto P
Y:
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = 0
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	ag = 4
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + ag
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = z
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + ag
	goto X
Q:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 4
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ae = bK
	goto R
S:
	bM = m.G0
	o = bM - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 5817
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 25259182
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25298506
	*(*int32)(unsafe.Add(a, uint32(o))) = 25315784
	z = o
	goto T
U:
	m.StepsLeft = c - 1
	bO = Fn12569(m, 28474384, 25401602, z)
	a = m.M
	c = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		goto Y
	}
	goto V
W:
	m.StepsLeft = c - 1
	Fn12422(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ai = e + 28
	b4 = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = b4 + 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	A = 8
	ak = *(*int32)(unsafe.Add(a, uint32(g+A)))
	al = 4
	t = *(*int32)(unsafe.Add(a, uint32(f+al)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak - t
	am = *(*int32)(unsafe.Add(a, uint32(e+172)))
	an = t - am
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = an
	b5 = *(*int32)(unsafe.Add(a, uint32(f+A)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b5 - t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(g+al)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak - ao
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ao - am
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	cT = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cT
	cU = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b))) = cV
	B = b + 16
	u = b6
	C = b + A
	ap = t
	D = aj
	goto w
x:
	v = 0
	b8 = m.G1
	if b8 == 2 {
		goto Z
	}
	w = u
	E = D
	F = v
	G = B
	H = C
	I = b
	aq = v
aa:
	ck = m.G1
	if ck == 2 {
		goto ab
	}
	ar = v
ac:
	cr = m.G1
	if cr == 0 {
		goto ad
	}
	i = aq
	at = v
ae:
	cs = m.G1
	if cs == 0 {
		goto af
	}
ag:
	cu = m.G1
	aw = 0
	if base.B2i32(cu == aw)|base.B2i32(ar == aw) != 0 {
		goto ah
	}
	ax = i
ai:
	d = ax
aj:
	cx = m.G1
	if cx == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cI = m.G1
	if cI == 1 {
		K = B
		L = u
		N = C
		O = ap
		P = D
		Q = 2
		goto a
	}
	az = ay
	goto y
Z:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 28
	cc = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	ce = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ch = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ci = *(*int32)(unsafe.Add(a, uint32(h)+24))
	cj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	w = cd
	E = cj
	F = ce
	G = cf
	H = cg
	I = ch
	aq = ci
	goto aa
al:
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = 0
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 4
	cE = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = i
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 28
	ay = 0
	goto b
ab:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	ar = cq
	goto ac
ad:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	i = as
	at = base.B2i32(as == 0)
	goto ae
af:
	if at != 0 {
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(i+4)))
	J = *(*int32)(unsafe.Add(a, uint32(i+8)))
	au = ct - J
	av = i + J
	x = (-12 - av) & 3
	if uint32(au) < uint32(x) {
		goto c
	}
	if !(uint32(au-x) < 32) {
		*(*int32)(unsafe.Add(a, uint32(i+8))) = x + J + 32
		d = x + (av + 12)
		goto aj
	}
c:
	goto ag
ah:
	m.StepsLeft = c - 1
	cv = Fn11503(m, w, 32, 4)
	a = m.M
	c = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto al
	}
	ax = cv
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = E
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(F)
	cy = 110
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(cy)
	cW = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = cY
	ay = d
	goto b
z:
	m.G0 = b + 48
	m.StepsLeft = c
	return az
}
func Fn12423(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var g, ah, ai, aj, ak, al, b, am, an, ao, ap, aq, ar, as, at, h int32
	var p, d, F, G, H, q, r, au, av, aw, ax, ay, az, aA, s, aB int32
	var aC, I, J, t, f, u, aD, K, L, i, v, aE, N, aF, aG, j int32
	var aH, O, P, k, l, w, x, y, aI, aJ, Q, aK, z, aL, aM, R int32
	var n, aN, S, T, U, V, W, X, aO, aP, aQ, aR, aS, aT, c, aU int32
	var aV, aW int32
	var Y, aX, aY, Z, A, B, aa, ab, ac, ad, o, C, ae, D, E, af int64
	var ag int64
	g = 0
	Y = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	h = l0
	p = l1
	d = l2
	F = g
	G = g
	H = g
	Z = Y
	A = Y
	q = g
	r = g
e:
	au = m.G1
	if au == 2 {
		goto f
	}
	s = g
g:
	aB = m.G1
	if aB == 0 {
		goto h
	}
	t = F
	f = G
	u = H
i:
	aD = m.G1
	if aD == 0 {
		goto j
	}
	i = t
	v = u
	o = Z
	C = A
k:
	aE = m.G1
	N = 0
	if base.B2i32(aE == N)|base.B2i32(s == N) != 0 {
		goto l
	}
	j = i
m:
	aH = m.G1
	if aH == 0 {
		goto n
	}
	k = d
	l = j
	w = v
	D = o
	E = C
	x = q
	y = r
o:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(s == 1) != 0 {
		goto p
	}
	z = k
q:
	aL = m.G1
	if aL == 0 {
		goto r
	}
	R = l
s:
	n = R
a:
	aN = m.G1
	if aN == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 48
	al = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aX = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+40))
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	at = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = am
	p = at
	d = an
	F = ao
	G = ap
	H = aq
	Z = aX
	A = aY
	q = ar
	r = as
	goto e
b:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = X
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = af
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = W
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 48
	m.StepsLeft = e
	return 0
f:
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax - 4
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	s = aA
	goto g
h:
	aC = m.G0
	I = aC - 32
	m.G0 = I
	J = int32(uint32(d&503316480-33554432) >> 25)
	t = J
	f = I
	u = base.B2i32(9 < uint32(J))
	goto i
j:
	if u == 0 {
		goto u
	}
v:
	*(*int32)(unsafe.Add(a, _consts[56])) = 28
	n = -1
	goto a
c:
	i = f + 8
	v = L
	o = ad
	C = ac
	goto k
w:
	if d&67108864 != 0 {
		goto x
	}
	B = -4211012
y:
	aa = B | 4194625
	if d&268435456 != 0 {
		goto z
	}
	ab = B
A:
	ac = aa
	ad = ab
	goto c
u:
	K = int32(1) << (uint(t) % 32)
	L = K & 642
	if L != 0 {
		goto w
	}
	if K&9 != 0 {
		ac = A
		ad = -4211012
		goto c
	}
	goto v
x:
	B = -4194626
	goto y
z:
	ab = aa
	goto A
l:
	m.StepsLeft = e - 1
	aF = Fn12393(m, h, i)
	a = m.M
	e = m.StepsLeft
	aG = m.G1
	if aG == 1 {
		S = d
		T = i
		U = v
		af = o
		ag = C
		V = q
		W = r
		X = 0
		goto b
	}
	j = aF
	goto m
n:
	if j == 0 {
		O = -1
		P = 4095
		ae = *(*int64)(unsafe.Add(a, uint32(f)+24))
		k = d & P
		l = O
		w = int32(uint32(d^O)>>24) & 1
		D = ae & o
		E = ae
		x = int32(uint32(d)>>12) & P
		y = f + 4
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = j
	n = -1
	goto a
p:
	m.StepsLeft = e - 1
	aJ = Fn12412(m, h, w, p, x, D, E, k, y)
	a = m.M
	e = m.StepsLeft
	Q = 1
	aK = m.G1
	if aK == Q {
		S = k
		T = l
		U = w
		af = D
		ag = E
		V = x
		W = y
		X = Q
		goto b
	}
	z = aJ
	goto q
r:
	if z == 0 {
		aM = *(*int32)(unsafe.Add(a, uint32(f)+4))
		R = aM
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = z
	n = l
	goto a
t:
	m.G0 = f + 32
	m.StepsLeft = e
	return n
}
func Fn12461(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ba, bb, bc, bd, be, d, bf, bg, bh, bi, bj, bk, bl, k, c int32
	var l, aC, n, D, E, bm, bn, bo, bp, bq, br, bs, g, bt, bu, aD int32
	var h, bv, bw, aE, aF, bx, by, bz, bA, bB, o, bC, bD, bE, bF, bG int32
	var F, G, H, ab, aG, bH, bI, bJ, bK, bL, bM, bN, ac, bO, bP, ad int32
	var I, J, bQ, K, bR, aH, aI, bS, bT, ae, bU, af, bV, bW, aJ, bX int32
	var aK, aL, bY, aM, aN, bZ, b0, b1, b2, b3, b4, p, b5, b6, b7, aO int32
	var b8, i, b9, ca, cb, cc, L, N, O, q, cd, aP, ce, cf, cg, ch int32
	var ci, r, cj, ck, cl, cm, cn, P, Q, R, ag, aQ, co, cp, cq, cr int32
	var cs, ct, cu, ah, cv, cw, ai, S, T, cx, U, cy, aR, aS, cz, cA int32
	var aj, cB, ak, cC, cD, aT, cE, aU, aV, cF, aW, aX, cG, cH, cI, cJ int32
	var cK, cL, s, cM, cN, cO, aY, aZ, cP, al, cQ, V, a0, am, an, W int32
	var cR, X, cS, a1, cT, cU, t, cV, cW, cX, Y, ao, ap, cY, a2, cZ int32
	var c0, a3, j, aq, ar, as, a4, c1, c2, at, c3, a5, c4, c5, c6, c7 int32
	var c8, u, c9, da, db, dc, dd, au, av, aw, ax, ay, a6, de, Z, df int32
	var dg, dh, di, dj, dk, dl, dm, a7, dn, do, az, dp, dq, dr, ds, dt int32
	var du, dv, v, dw, dx, dy, aA, dz, aB, dA, aa, dB, a8, a9, dC, w int32
	var x, y, z, A, B, C, dD, dE, dF, dG, dH, dI, e, dJ, dK, dL int32
	f = 0
	ba = m.G1
	if ba == 2 {
		goto h
	}
	k = l0
	c = l1
	l = f
	aC = f
	n = f
	D = f
	E = f
i:
	bm = m.G1
	if bm == 2 {
		goto j
	}
	g = f
k:
	bt = m.G1
	if bt == 0 {
		goto l
	}
	h = aC
m:
	bv = m.G1
	if bv != 0 {
		goto n
	}
	V = k
	a0 = l
	am = n
	an = D
	W = E
o:
	cR = m.G1
	if cR != 0 {
		goto p
	}
	X = h + 8
q:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	t = X
s:
	cV = m.G1
	if cV == 0 {
		goto t
	}
	Y = V
	ao = am
	ap = an
u:
	cY = m.G1
	if base.B2i32(cY == 0)|base.B2i32(g == 3) != 0 {
		goto v
	}
	a3 = Y
w:
	j = a3
	aq = t
	ar = ao
	as = ap
	a4 = W
x:
	c1 = m.G1
	if c1 == 0 {
		goto y
	}
	at = c
z:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(g == 4) != 0 {
		goto A
	}
	aB = j
B:
	dA = m.G1
	if dA == 0 {
		a9 = aB
		goto C
	}
	aa = aB
b:
	dB = m.G1
	if dB == 0 {
		goto D
	}
	a8 = aa
E:
	a9 = a8
C:
	dC = m.G1
	if dC == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 28
	be = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bk = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bf
	c = bl
	l = bg
	aC = bh
	n = bi
	D = bj
	E = bk
	goto i
a:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = C
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = B
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 28
	m.StepsLeft = b
	return 0
j:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	g = bs
	goto k
l:
	bu = m.G0
	aD = bu - 16
	m.G0 = aD
	h = aD
	goto m
n:
	bw = m.G1
	aE = 0
	if base.B2i32(bw == aE)|base.B2i32(g == aE) != 0 {
		goto G
	}
	i = l
H:
	b9 = m.G1
	if b9 == 0 {
		goto I
	}
	L = k
	N = n
	O = D
	q = E
J:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(g == 1) != 0 {
		goto K
	}
	al = L
L:
	cQ = m.G1
	if cQ == 0 {
		j = al
		aq = i
		ar = N
		as = O
		a4 = q
		goto x
	}
	V = al
	a0 = i
	am = N
	an = O
	W = q
	goto o
G:
	aF = 0
	bx = m.G1
	if bx == 2 {
		goto M
	}
	F = k
	G = l
	H = 28744604
	ab = n
	aG = aF
N:
	bH = m.G1
	if bH == 2 {
		goto O
	}
	ac = aF
P:
	bO = m.G1
	if bO == 0 {
		goto Q
	}
	I = ab
	J = aG
R:
	bQ = m.G1
	if bQ == 0 {
		goto S
	}
	K = I
T:
	bR = m.G1
	aH = 0
	if base.B2i32(bR == aH)|base.B2i32(ac == aH) != 0 {
		goto U
	}
	ae = K
V:
	bU = m.G1
	if bU == 0 {
		aL = ae
		goto W
	}
	af = ae
X:
	bV = m.G1
	if base.B2i32(bV == 0)|base.B2i32(ac == 1) != 0 {
		goto Y
	}
	aK = af
Z:
	aL = aK
W:
	bY = m.G1
	if bY == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b8 = m.G1
	if b8 == 1 {
		w = k
		x = c
		y = l
		z = n
		A = D
		B = E
		C = 0
		goto a
	}
	i = aO
	goto H
M:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 20
	bB = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(o)))
	bD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bE = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bG = *(*int32)(unsafe.Add(a, uint32(o)+4))
	F = bC
	G = bG
	H = bD
	ab = bE
	aG = bF
	goto N
e:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = aN
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = J
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 20
	aO = 0
	goto d
O:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ac = bN
	goto P
Q:
	bP = m.G0
	ad = bP - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ab
	I = 0
	J = ad
	goto R
S:
	if I != 0 {
		af = I
		goto X
	}
	K = J + 12
	goto T
U:
	aI = 0
	m.StepsLeft = b - 1
	bS = Fn12442(m, F, G, H, K, aI)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		aM = K
		aN = aI
		goto e
	}
	ae = bS
	goto V
Y:
	m.StepsLeft = b - 1
	bW = Fn12470(m, F, G, H)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	bX = m.G1
	if bX == aJ {
		aM = af
		aN = aJ
		goto e
	}
	aK = bW
	goto Z
aa:
	m.G0 = J + 16
	aO = aL
	goto d
I:
	ca = base.B2i32(i == -1)
	if i == -1 {
		aa = ca
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, _consts[92]))
	cc = *(*int32)(unsafe.Add(a, _consts[93]))
	L = h + 12
	N = cb
	O = 28744596
	q = cc
	goto J
K:
	aP = 0
	ce = m.G1
	if ce == 2 {
		goto ab
	}
	P = c
	Q = L
	R = 28744596
	ag = q
	aQ = aP
ac:
	co = m.G1
	if co == 2 {
		goto ad
	}
	ah = aP
ae:
	cv = m.G1
	if cv == 0 {
		goto af
	}
	S = ag
	T = aQ
ag:
	cx = m.G1
	if cx == 0 {
		goto ah
	}
	U = S
ai:
	cy = m.G1
	aR = 0
	if base.B2i32(cy == aR)|base.B2i32(ah == aR) != 0 {
		goto aj
	}
	aj = U
ak:
	cB = m.G1
	if cB == 0 {
		aV = aj
		goto al
	}
	ak = aj
am:
	cC = m.G1
	if base.B2i32(cC == 0)|base.B2i32(ah == 1) != 0 {
		goto an
	}
	aU = ak
ao:
	aV = aU
al:
	cF = m.G1
	if cF == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aZ = 1
	cP = m.G1
	if cP == aZ {
		w = L
		x = c
		y = i
		z = N
		A = O
		B = q
		C = aZ
		goto a
	}
	al = aY
	goto L
ab:
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch - 20
	ci = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	ck = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(r)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cn = *(*int32)(unsafe.Add(a, uint32(r)+4))
	P = cj
	Q = cn
	R = ck
	ag = cl
	aQ = cm
	goto ac
g:
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = aX
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 4
	cL = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = T
	cM = m.G2
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cM))) = cO + 20
	aY = 0
	goto f
ad:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	ah = cu
	goto ae
af:
	cw = m.G0
	ai = cw - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ag
	S = 0
	T = ai
	goto ag
ah:
	if S != 0 {
		ak = S
		goto am
	}
	U = T + 12
	goto ai
aj:
	aS = 0
	m.StepsLeft = b - 1
	cz = Fn12442(m, P, Q, R, U, aS)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		aW = U
		aX = aS
		goto g
	}
	aj = cz
	goto ak
an:
	m.StepsLeft = b - 1
	cD = Fn12470(m, P, Q, R)
	a = m.M
	b = m.StepsLeft
	aT = 1
	cE = m.G1
	if cE == aT {
		aW = ak
		aX = aT
		goto g
	}
	aU = cD
	goto ao
ap:
	m.G0 = T + 16
	aY = aV
	goto f
p:
	X = a0
	goto q
r:
	a1 = 1
	m.StepsLeft = b - 1
	cT = Fn12442(m, V, X, 28744604, 28744608, a1)
	a = m.M
	b = m.StepsLeft
	cU = m.G1
	if cU == a1 {
		w = V
		x = c
		y = X
		z = am
		A = an
		B = W
		C = 2
		goto a
	}
	t = cT
	goto s
t:
	cW = base.B2i32(t == -1)
	if t == -1 {
		aa = cW
		goto b
	}
	cX = *(*int32)(unsafe.Add(a, _consts[92]))
	Y = h + 12
	ao = cX
	ap = 28744596
	goto u
v:
	a2 = 1
	m.StepsLeft = b - 1
	cZ = Fn12442(m, c, Y, 28744596, 28744600, a2)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == a2 {
		w = Y
		x = c
		y = t
		z = ao
		A = ap
		B = W
		C = 3
		goto a
	}
	a3 = cZ
	goto w
y:
	if j == -1 {
		aa = j
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(as)))
	at = c2
	goto z
A:
	a5 = 0
	c4 = m.G1
	if c4 == 2 {
		goto aq
	}
	au = aq
	av = ar
	aw = j
	ax = at
	ay = a5
ar:
	a6 = 1
	de = m.G1
	if de != 0 {
		goto as
	}
	Z = int32(uint32(ay)>>(uint(a6)%32)) & a6
at:
	df = m.G1
	dg = m.G1
	if dg == 2 {
		goto au
	}
	a7 = a5
av:
	if base.B2i32(df == 0)|base.B2i32(a7 == 0) != 0 {
		goto aw
	}
	az = Z
ax:
	dp = m.G1
	if dp == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dz = m.G1
	if dz == 1 {
		w = j
		x = at
		y = aq
		z = ar
		A = as
		B = a4
		C = 4
		goto a
	}
	aB = aA
	goto B
az:
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = 0
	ds = m.G2
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = du + 4
	dv = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ax
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Z
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy + 20
	aA = 0
	goto c
aq:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 20
	c8 = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(u)))
	da = *(*int32)(unsafe.Add(a, uint32(u)+4))
	db = *(*int32)(unsafe.Add(a, uint32(u)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(u)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(u)+16))
	au = c9
	av = da
	aw = db
	ax = dc
	ay = dd
	goto ar
as:
	Z = ay
	goto at
au:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	a7 = dm
	goto av
aw:
	m.StepsLeft = b - 1
	dn = Fn12411(m, au, Z, av, aw, ax)
	a = m.M
	b = m.StepsLeft
	do = m.G1
	if do == 1 {
		goto az
	}
	az = dn
	goto ax
ay:
	if az != 0 {
		*(*int32)(unsafe.Add(a, _consts[56])) = az
		aA = -1
		goto c
	}
	aA = 0
	goto c
D:
	*(*int32)(unsafe.Add(a, _consts[56])) = 44
	a8 = -1
	goto E
F:
	m.G0 = h + 16
	m.StepsLeft = b
	return a9
}
func Fn12462(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, a6, a7, a8, a9, ba, d, bb, bc, bd, be, bf, bg, bh, k, c int32
	var l, aA, n, B, C, bi, bj, bk, bl, bm, bn, bo, g, bp, bq, aB int32
	var h, br, bs, aC, aD, bt, bu, bv, bw, bx, o, by, bz, bA, bB, bC int32
	var D, E, F, ab, aE, bD, bE, bF, bG, bH, bI, bJ, ac, bK, bL, ad int32
	var G, H, bM, I, bN, aF, aG, bO, bP, ae, bQ, af, bR, bS, aH, bT int32
	var aI, aJ, bU, aK, aL, bV, bW, bX, bY, bZ, b0, p, b1, b2, b3, aM int32
	var b4, i, b5, b6, b7, b8, J, K, L, q, b9, aN, ca, cb, cc, cd int32
	var ce, r, cf, cg, ch, ci, cj, N, O, P, ag, aO, ck, cl, cm, cn int32
	var co, cp, cq, ah, cr, cs, ai, Q, R, ct, S, cu, aP, aQ, cv, cw int32
	var aj, cx, ak, cy, cz, aR, cA, aS, aT, cB, aU, aV, cC, cD, cE, cF int32
	var cG, cH, s, cI, cJ, cK, aW, aX, cL, al, cM, T, aY, am, an, U int32
	var cN, V, cO, aZ, cP, cQ, t, cR, cS, cT, W, ao, ap, cU, a0, cV int32
	var cW, a1, j, aq, ar, as, a2, cX, cY, at, cZ, c0, c1, c2, c3, c4 int32
	var X, c5, c6, c7, c8, au, av, aw, Y, c9, da, db, dc, dd, de, df int32
	var dg, a3, dh, di, ax, dj, dk, dl, dm, dn, do, dp, Z, dq, dr, ds int32
	var ay, dt, az, du, aa, dv, a4, a5, dw, u, v, w, x, y, z, A int32
	var dx, dy, dz, dA, dB, dC, e, dD, dE, dF int32
	f = 0
	a6 = m.G1
	if a6 == 2 {
		goto h
	}
	k = l0
	c = l1
	l = f
	aA = f
	n = f
	B = f
	C = f
i:
	bi = m.G1
	if bi == 2 {
		goto j
	}
	g = f
k:
	bp = m.G1
	if bp == 0 {
		goto l
	}
	h = aA
m:
	br = m.G1
	if br != 0 {
		goto n
	}
	T = k
	aY = l
	am = n
	an = B
	U = C
o:
	cN = m.G1
	if cN != 0 {
		goto p
	}
	V = h + 8
q:
	cO = m.G1
	if base.B2i32(cO == 0)|base.B2i32(g == 2) != 0 {
		goto r
	}
	t = V
s:
	cR = m.G1
	if cR == 0 {
		goto t
	}
	W = T
	ao = am
	ap = an
u:
	cU = m.G1
	if base.B2i32(cU == 0)|base.B2i32(g == 3) != 0 {
		goto v
	}
	a1 = W
w:
	j = a1
	aq = t
	ar = ao
	as = ap
	a2 = U
x:
	cX = m.G1
	if cX == 0 {
		goto y
	}
	at = c
z:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 4) != 0 {
		goto A
	}
	az = j
B:
	du = m.G1
	if du == 0 {
		a5 = az
		goto C
	}
	aa = az
b:
	dv = m.G1
	if dv == 0 {
		goto D
	}
	a4 = aa
E:
	a5 = a4
C:
	dw = m.G1
	if dw == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	a7 = m.G2
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = a9 - 28
	ba = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ba)))
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	be = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = bb
	c = bh
	l = bc
	aA = bd
	n = be
	B = bf
	C = bg
	goto i
a:
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dy))) = A
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 4
	dC = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(dC)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = z
	dD = m.G2
	dE = m.G2
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dF + 28
	m.StepsLeft = b
	return 0
j:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	g = bo
	goto k
l:
	bq = m.G0
	aB = bq - 16
	m.G0 = aB
	h = aB
	goto m
n:
	bs = m.G1
	aC = 0
	if base.B2i32(bs == aC)|base.B2i32(g == aC) != 0 {
		goto G
	}
	i = l
H:
	b5 = m.G1
	if b5 == 0 {
		goto I
	}
	J = k
	K = n
	L = B
	q = C
J:
	b9 = m.G1
	if base.B2i32(b9 == 0)|base.B2i32(g == 1) != 0 {
		goto K
	}
	al = J
L:
	cM = m.G1
	if cM == 0 {
		j = al
		aq = i
		ar = K
		as = L
		a2 = q
		goto x
	}
	T = al
	aY = i
	am = K
	an = L
	U = q
	goto o
G:
	aD = 0
	bt = m.G1
	if bt == 2 {
		goto M
	}
	D = k
	E = l
	F = 28744604
	ab = n
	aE = aD
N:
	bD = m.G1
	if bD == 2 {
		goto O
	}
	ac = aD
P:
	bK = m.G1
	if bK == 0 {
		goto Q
	}
	G = ab
	H = aE
R:
	bM = m.G1
	if bM == 0 {
		goto S
	}
	I = G
T:
	bN = m.G1
	aF = 0
	if base.B2i32(bN == aF)|base.B2i32(ac == aF) != 0 {
		goto U
	}
	ae = I
V:
	bQ = m.G1
	if bQ == 0 {
		aJ = ae
		goto W
	}
	af = ae
X:
	bR = m.G1
	if base.B2i32(bR == 0)|base.B2i32(ac == 1) != 0 {
		goto Y
	}
	aI = af
Z:
	aJ = aI
W:
	bU = m.G1
	if bU == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b4 = m.G1
	if b4 == 1 {
		u = k
		v = c
		w = l
		x = n
		y = B
		z = C
		A = 0
		goto a
	}
	i = aM
	goto H
M:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 20
	bx = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	bz = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(o)+4))
	D = by
	E = bC
	F = bz
	ab = bA
	aE = bB
	goto N
e:
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = aL
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ + 4
	b0 = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = aK
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = H
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 20
	aM = 0
	goto d
O:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 4
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	ac = bJ
	goto P
Q:
	bL = m.G0
	ad = bL - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ab
	G = 0
	H = ad
	goto R
S:
	if G != 0 {
		af = G
		goto X
	}
	I = H + 12
	goto T
U:
	aG = 0
	m.StepsLeft = b - 1
	bO = Fn12442(m, D, E, F, I, aG)
	a = m.M
	b = m.StepsLeft
	bP = m.G1
	if bP == 1 {
		aK = I
		aL = aG
		goto e
	}
	ae = bO
	goto V
Y:
	m.StepsLeft = b - 1
	bS = Fn12470(m, D, E, F)
	a = m.M
	b = m.StepsLeft
	aH = 1
	bT = m.G1
	if bT == aH {
		aK = af
		aL = aH
		goto e
	}
	aI = bS
	goto Z
aa:
	m.G0 = H + 16
	aM = aJ
	goto d
I:
	b6 = base.B2i32(i == -1)
	if i == -1 {
		aa = b6
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[92]))
	b8 = *(*int32)(unsafe.Add(a, _consts[93]))
	J = h + 12
	K = b7
	L = 28744596
	q = b8
	goto J
K:
	aN = 0
	ca = m.G1
	if ca == 2 {
		goto ab
	}
	N = c
	O = J
	P = 28744596
	ag = q
	aO = aN
ac:
	ck = m.G1
	if ck == 2 {
		goto ad
	}
	ah = aN
ae:
	cr = m.G1
	if cr == 0 {
		goto af
	}
	Q = ag
	R = aO
ag:
	ct = m.G1
	if ct == 0 {
		goto ah
	}
	S = Q
ai:
	cu = m.G1
	aP = 0
	if base.B2i32(cu == aP)|base.B2i32(ah == aP) != 0 {
		goto aj
	}
	aj = S
ak:
	cx = m.G1
	if cx == 0 {
		aT = aj
		goto al
	}
	ak = aj
am:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(ah == 1) != 0 {
		goto an
	}
	aS = ak
ao:
	aT = aS
al:
	cB = m.G1
	if cB == 0 {
		goto ap
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aX = 1
	cL = m.G1
	if cL == aX {
		u = J
		v = c
		w = i
		x = K
		y = L
		z = q
		A = aX
		goto a
	}
	al = aW
	goto L
ab:
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd - 20
	ce = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ce)))
	cf = *(*int32)(unsafe.Add(a, uint32(r)))
	cg = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	N = cf
	O = cj
	P = cg
	ag = ch
	aO = ci
	goto ac
g:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aV
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(s))) = N
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aU
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = R
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 20
	aW = 0
	goto f
ad:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	ah = cq
	goto ae
af:
	cs = m.G0
	ai = cs - 16
	m.G0 = ai
	*(*int32)(unsafe.Add(a, uint32(ai)+12)) = ag
	Q = 0
	R = ai
	goto ag
ah:
	if Q != 0 {
		ak = Q
		goto am
	}
	S = R + 12
	goto ai
aj:
	aQ = 0
	m.StepsLeft = b - 1
	cv = Fn12442(m, N, O, P, S, aQ)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		aU = S
		aV = aQ
		goto g
	}
	aj = cv
	goto ak
an:
	m.StepsLeft = b - 1
	cz = Fn12470(m, N, O, P)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cA = m.G1
	if cA == aR {
		aU = ak
		aV = aR
		goto g
	}
	aS = cz
	goto ao
ap:
	m.G0 = R + 16
	aW = aT
	goto f
p:
	V = aY
	goto q
r:
	aZ = 1
	m.StepsLeft = b - 1
	cP = Fn12442(m, T, V, 28744604, 28744608, aZ)
	a = m.M
	b = m.StepsLeft
	cQ = m.G1
	if cQ == aZ {
		u = T
		v = c
		w = V
		x = am
		y = an
		z = U
		A = 2
		goto a
	}
	t = cP
	goto s
t:
	cS = base.B2i32(t == -1)
	if t == -1 {
		aa = cS
		goto b
	}
	cT = *(*int32)(unsafe.Add(a, _consts[92]))
	W = h + 12
	ao = cT
	ap = 28744596
	goto u
v:
	a0 = 1
	m.StepsLeft = b - 1
	cV = Fn12442(m, c, W, 28744596, 28744600, a0)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == a0 {
		u = W
		v = c
		w = t
		x = ao
		y = ap
		z = U
		A = 3
		goto a
	}
	a1 = cV
	goto w
y:
	if j == -1 {
		aa = j
		goto b
	}
	cY = *(*int32)(unsafe.Add(a, uint32(as)))
	at = cY
	goto z
A:
	c0 = m.G1
	if c0 == 2 {
		goto aq
	}
	au = aq
	av = ar
	aw = j
	Y = at
ar:
	c9 = m.G1
	da = m.G1
	if da == 2 {
		goto as
	}
	a3 = 0
at:
	if base.B2i32(c9 == 0)|base.B2i32(a3 == 0) != 0 {
		goto au
	}
	ax = Y
av:
	dj = m.G1
	if dj == 0 {
		goto aw
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	dt = m.G1
	if dt == 1 {
		u = j
		v = at
		w = aq
		x = ar
		y = as
		z = a2
		A = 4
		goto a
	}
	az = ay
	goto B
aq:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 16
	c4 = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(X)))
	c6 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	au = c5
	av = c6
	aw = c7
	Y = c8
	goto ar
ax:
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = 0
	dm = m.G2
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = do + 4
	dp = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = au
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = Y
	dq = m.G2
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(dq))) = ds + 16
	ay = 0
	goto c
as:
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd - 4
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	a3 = dg
	goto at
au:
	m.StepsLeft = b - 1
	dh = Fn12415(m, au, av, aw, Y)
	a = m.M
	b = m.StepsLeft
	di = m.G1
	if di == 1 {
		goto ax
	}
	ax = dh
	goto av
aw:
	if ax != 0 {
		*(*int32)(unsafe.Add(a, _consts[56])) = ax
		ay = -1
		goto c
	}
	ay = 0
	goto c
D:
	*(*int32)(unsafe.Add(a, _consts[56])) = 44
	a4 = -1
	goto E
F:
	m.G0 = h + 16
	m.StepsLeft = b
	return a5
}
func Fn12543(m *base.Module, l0 float64) float64 {
	var d int64
	var e int32
	var a, b, f, c, g, h float64
	d = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(d)>>52)) & 2047
	if uint32(e) <= 1074 {
		goto b
	}
	h = l0
c:
	return h
b:
	if uint32(e) <= 1021 {
		goto d
	}
	a = base.F64_abs(l0)
	b = base.F64_sub(base.F64_add(base.F64_add(a, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), a)
	if base.F64_gt(b, float64(0.5)) != 0 {
		goto e
	}
	f = base.F64_add(a, b)
	if base.F64_le(b, float64(-0.5)) == 0 {
		c = f
		goto a
	}
	c = base.F64_add(f, float64(1))
a:
	if d < 0 {
		goto f
	}
	g = c
g:
	h = g
	goto c
d:
	return base.F64_mul(l0, float64(0))
e:
	c = base.F64_add(base.F64_add(a, b), float64(-1))
	goto a
f:
	g = base.F64_neg(c)
	goto g
}
