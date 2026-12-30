package p133

import (
	base "github.com/syumai/rubywasm2go/base"
	_ "github.com/syumai/rubywasm2go/p123"
	"unsafe"
)

func Fn67(m *base.Module, l0 int32) int32 {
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
	ck = Fn9533(m, x)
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
	cn = Fn9565(m, N)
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
	Fn11205(m, y)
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
	cI = Fn9958(m, 25240606, 4)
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
	a0 = Fn4623(m)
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
	Fn5048(m, S, 25235307, a2)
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
	dd = Fn12688(m, A)
	a = m.M
	b = m.StepsLeft
	ar = dc
	as = dd
	goto aC
aD:
	m.StepsLeft = b - 1
	df = Fn9485(m, ar, A, as, aq)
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
	bc = Fn4623(m)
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
	Fn5048(m, Y, 25235307, be)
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
	dU = Fn12688(m, B)
	a = m.M
	b = m.StepsLeft
	ax = dT
	ay = dU
	goto aT
aU:
	m.StepsLeft = b - 1
	dW = Fn9485(m, ax, B, ay, aw)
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
	eb = Fn10846(m, d, r, 2, q)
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
	ab = 25404212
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
	ez = Fn9516(m, aC, ab, aB, br)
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
	e4 = Fn10965(m, ad, 2865, aH, aH)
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
	e7 = Fn9558(m, af)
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
	fa = Fn4635(m)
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
	fd = Fn4631(m)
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
	by = Fn4570(m, t)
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
	fj = Fn9506(m, c)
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
	fn = Fn4575(m, c)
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
	fs = Fn9506(m, c)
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
	fw = Fn9652(m, c)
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
func Fn234(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aO, aP, aQ, aR, aS, h, aT, aU, aV, aW, aX, aY, d, K, aa int32
	var ab, i, L, aZ, a0, a1, a2, a3, a4, a5, l, a6, a7, q, a8, r int32
	var s, f, a9, ac, ad, ba, bb, bc, bd, be, t, bf, bg, bh, bi, u int32
	var N, O, P, bj, bk, bl, bm, bn, bo, bp, bq, ae, af, br, bs, ag int32
	var bt, bu, bv, bw, bx, by, bz, v, bA, bB, bC, ah, bD, c, bE, n int32
	var bF, Q, bG, w, x, bH, ai, bI, aj, bJ, bK, bL, bM, bN, ak, bO int32
	var bP, g, al, bQ, bR, bS, bT, bU, bV, bW, am, bX, bY, R, bZ, b0 int32
	var S, b1, an, ao, b2, b3, ap, aq, b4, b5, b6, b7, b8, b9, ca, ar int32
	var cb, cc, cd, as, at, ce, y, cf, cg, au, z, T, ch, av, ci, aw int32
	var ax, e, A, B, cj, ck, cl, ay, C, az, aA, cm, cn, co, cp, aB int32
	var U, cq, cr, cs, aC, aD, aE, aF, ct, o, D, E, cu, aG, cv, cw int32
	var cx, cy, cz, V, cA, cB, cC, p, W, aH, cD, cE, cF, cG, cH, cI int32
	var cJ, X, cK, cL, F, aI, cM, aJ, aK, cN, cO, cP, cQ, Y, cR, aL int32
	var cS, cT, aM, aN, cU, cV, cW, cX, cY, cZ, Z, c0, c1, c2, c3, c4 int32
	var G, H, I, J, c5, c6, c7, c8, c9, da, j, db, dc, dd int32
	k = 0
	aO = m.G1
	if aO == 2 {
		goto f
	}
	d = l0
	K = l1
	aa = k
	ab = k
	i = k
	L = k
g:
	aZ = m.G1
	if aZ == 2 {
		goto h
	}
	l = k
i:
	a6 = m.G1
	if a6 == 0 {
		goto j
	}
	r = K
	s = aa
	f = ab
k:
	a9 = m.G1
	ac = 0
	if base.B2i32(a9 == ac)|base.B2i32(l == ac) != 0 {
		goto l
	}
	c = r
m:
	bE = m.G1
	if bE != 0 {
		goto n
	}
	n = base.B2i32(c == 0)
o:
	bF = m.G1
	if bF == 0 {
		goto p
	}
	w = n
	x = i
q:
	bH = m.G1
	if x != 0 {
		goto r
	}
	ai = 1
s:
	if ai != 0 {
		goto t
	}
	z = c
	T = w
u:
	ch = m.G1
	if ch == 0 {
		goto v
	}
	e = z
	A = T
	B = x
w:
	cj = m.G1
	ck = m.G1
	if ck != 0 {
		goto x
	}
	if A != 0 {
		aE = e
		aF = A
		goto y
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	C = ay
	az = base.B2i32(uint32(e) <= uint32(cl-ay))
z:
	if az != 0 {
		goto A
	}
	aA = 1
B:
	if aA != 0 {
		goto C
	}
	U = C
D:
	cq = m.G1
	if cq == 0 {
		goto E
	}
	aD = e
F:
	aE = aD
	aF = U
y:
	ct = m.G1
	if ct == 0 {
		goto G
	}
	o = aE
	D = aF
	E = B
b:
	cu = m.G1
	if base.B2i32(cu == 0)|base.B2i32(l == 3) != 0 {
		goto H
	}
I:
	c4 = m.G1
	if c4 == 0 {
		goto J
	}
	m.StepsLeft = b
	return
f:
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR - 24
	aS = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	aU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = aT
	K = aY
	aa = aU
	ab = aV
	i = aW
	L = aX
	goto g
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = J
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = L
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 24
	m.StepsLeft = b
	return
h:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 4
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	l = a5
	goto i
j:
	a7 = m.G0
	q = a7 - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = K
	a8 = *(*int32)(unsafe.Add(a, _consts[8]))
	r = a8
	s = q + 4
	f = q
	goto k
l:
	ad = 2
	ba = m.G1
	if ba == ad {
		goto K
	}
	u = r
	N = 1
	O = s
	P = ad
L:
	bj = m.G1
	bk = m.G1
	if bk == 2 {
		goto M
	}
	ae = 0
N:
	if base.B2i32(bj == 0)|base.B2i32(ae == 0) != 0 {
		goto O
	}
	ag = u
P:
	bt = m.G1
	if bt == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bD = m.G1
	if bD == 1 {
		G = r
		H = s
		I = i
		J = 0
		goto a
	}
	c = ah
	goto m
K:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bf
	N = bg
	O = bh
	P = bi
	goto L
R:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = af
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = P
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 16
	ah = 0
	goto c
M:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ae = bq
	goto N
O:
	af = 0
	m.StepsLeft = b - 1
	br = Fn8070(m, u, N, O, P, af)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		goto R
	}
	ag = br
	goto P
Q:
	ah = ag
	goto c
n:
	n = s
	goto o
p:
	if n != 0 {
		o = c
		D = n
		E = i
		goto b
	}
	if c&3 != 0 {
		o = c
		D = n
		E = i
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if Q&31 != 5 {
		o = c
		D = Q
		E = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	bG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = Q
	x = base.B2i32(bG == 0)
	goto q
r:
	ai = bH
	goto s
t:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(l == 1) != 0 {
		goto S
	}
	y = c
T:
	cf = m.G1
	if cf != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	cg = *(*int32)(unsafe.Add(a, uint32(y)))
	au = cg
V:
	z = y
	T = au
	goto u
S:
	aj = 0
	bJ = m.G1
	if bJ == 2 {
		goto W
	}
	g = c
	al = aj
X:
	bQ = m.G1
	if bQ == 2 {
		goto Y
	}
	am = aj
Z:
	bX = m.G1
	if bX == 0 {
		goto aa
	}
	R = al
ab:
	bZ = m.G1
	if bZ == 0 {
		goto ac
	}
	S = R
ad:
	b1 = m.G1
	an = 0
	if base.B2i32(b1 == an)|base.B2i32(am == an) != 0 {
		goto ae
	}
	ap = g
af:
	aq = ap
ag:
	b4 = m.G1
	if b4 == 0 {
		goto ah
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	at = 1
	ce = m.G1
	if ce == at {
		G = c
		H = w
		I = x
		J = at
		goto a
	}
	y = as
	goto T
W:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 8
	bN = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(ak)))
	bP = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	g = bO
	al = bP
	goto X
ai:
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + 4
	ca = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = g
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = S
	cb = m.G2
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = cd + 8
	as = 0
	goto d
Y:
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT - 4
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	am = bW
	goto Z
aa:
	bY = *(*int32)(unsafe.Add(a, uint32(g)))
	R = base.B2i32(bY&18432 == 2048)
	goto ab
ac:
	if R != 0 {
		aq = g
		goto ag
	}
	m.StepsLeft = b - 1
	b0 = Fn7591(m, g)
	a = m.M
	b = m.StepsLeft
	S = b0
	goto ad
ae:
	ao = 1
	m.StepsLeft = b - 1
	b2 = Fn9492(m, S, g, ao)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == ao {
		goto ai
	}
	ap = b2
	goto af
ah:
	as = aq
	goto d
U:
	au = w
	goto V
v:
	av = z + 16
	if T&8192 != 0 {
		goto aj
	}
	aw = av
ak:
	ax = *(*int32)(unsafe.Add(a, uint32(z)+12))
	e = ax
	A = base.B2i32(ax == 0)
	B = aw
	goto w
aj:
	ci = *(*int32)(unsafe.Add(a, uint32(av)))
	aw = ci
	goto ak
x:
	C = A
	az = L
	goto z
A:
	aA = cj
	goto B
C:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(l == 2) != 0 {
		goto al
	}
am:
	co = m.G1
	if co != 0 {
		goto an
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aB = cp
ao:
	U = aB
	goto D
al:
	m.StepsLeft = b - 1
	Fn221(m, d, e)
	a = m.M
	b = m.StepsLeft
	cn = m.G1
	if cn == 1 {
		G = e
		H = C
		I = B
		J = 2
		goto a
	}
	goto am
an:
	aB = C
	goto ao
E:
	if e != 0 {
		goto ap
	}
aq:
	cs = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aC = cs + e
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aC
	aD = aC
	goto F
ap:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	base.MemoryCopy(m, cr+U, B, e)
	goto aq
G:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 12
	m.G0 = f + 16
	m.StepsLeft = b
	return
H:
	aG = 0
	cv = m.G1
	if cv == 2 {
		goto ar
	}
	p = o
	W = 5
	aH = aG
as:
	cD = m.G1
	if cD == 2 {
		goto at
	}
	X = aG
au:
	cK = m.G1
	cL = m.G1
	if cL != 0 {
		goto av
	}
	F = base.B2i32(p != 10)
aw:
	if F != 0 {
		goto ax
	}
	aI = 1
ay:
	if aI != 0 {
		goto az
	}
aA:
	cP = m.G1
	if cP == 0 {
		goto aB
	}
	Y = F
aC:
	cR = m.G1
	if base.B2i32(cR == 0)|base.B2i32(X == 1) != 0 {
		goto aD
	}
aE:
	cT = m.G1
	if cT == 0 {
		goto aF
	}
aG:
	c3 = m.G1
	if c3 == 1 {
		G = o
		H = D
		I = E
		J = 3
		goto a
	}
	goto I
ar:
	cw = m.G2
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = cy - 12
	cz = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(cz)))
	cA = *(*int32)(unsafe.Add(a, uint32(V)))
	cB = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(V)+8))
	p = cA
	W = cB
	aH = cC
	goto as
e:
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = aN
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 4
	cZ = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(cZ)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = p
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aM
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 12
	goto aG
at:
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG - 4
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	X = cJ
	goto au
av:
	F = aH
	goto aw
ax:
	aI = cK
	goto ay
az:
	cM = m.G1
	aJ = 0
	if base.B2i32(cM == aJ)|base.B2i32(X == aJ) != 0 {
		goto aH
	}
aI:
	cO = m.G1
	if cO == 0 {
		goto aJ
	}
	goto aA
aH:
	aK = 0
	m.StepsLeft = b - 1
	Fn5078(m, 25280699, aK)
	a = m.M
	b = m.StepsLeft
	cN = m.G1
	if cN == 1 {
		aM = F
		aN = aK
		goto e
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	m.StepsLeft = b - 1
	cQ = Fn5092(m, p)
	a = m.M
	b = m.StepsLeft
	Y = cQ
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5091(m, p, Y, W)
	a = m.M
	b = m.StepsLeft
	aL = 1
	cS = m.G1
	if cS == aL {
		aM = Y
		aN = aL
		goto e
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
J:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn454(m *base.Module, l0 int32) int32 {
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
	if x == 25600836 {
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
	Fn5088(m, d, 25600836)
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
	ba = *(*int32)(unsafe.Add(a, _consts[9]))
	N = ba
	goto V
W:
	m.StepsLeft = b - 1
	bc = Fn8629(m, N, z, L)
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
	br = *(*int32)(unsafe.Add(a, _consts[10]))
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
	bu = Fn9958(m, 25224345, 3)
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
	*(*int32)(unsafe.Add(a, _consts[10])) = Q
	goto ad
H:
	*(*int32)(unsafe.Add(a, uint32(l))) = 2000000001
	goto I
J:
	an = 1
	m.StepsLeft = b - 1
	bz = Fn10846(m, o, A, an, l)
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
	Fn5089(m, q, 25261317)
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
func Fn478(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, R, S, T, U, V, g, W, X, Y, Z, aa, ab, e, i, z int32
	var F, G, A, ac, ad, ae, af, ag, ah, ai, j, aj, ak, H, al, k int32
	var d, am, I, an, J, ao, ap, B, aq, n, ar, f, as, C, at, au int32
	var c, av, o, aw, ax, D, K, p, L, ay, az, q, r, aA, N, aB int32
	var aC, E, aD, O, s, t, aE, aF, P, aG, aH, Q, u, aI, v, w int32
	var x, y, aJ, aK, aL, aM, aN, aO, h, aP, aQ, aR int32
	l = 0
	R = m.G1
	if R == 2 {
		goto e
	}
	e = l0
	i = l1
	z = l2
	F = l
	G = l
	A = l
f:
	ac = m.G1
	if ac == 2 {
		goto g
	}
	j = l
h:
	aj = m.G1
	if aj == 0 {
		goto i
	}
	k = F
	d = G
j:
	am = m.G1
	if k != 0 {
		goto k
	}
	I = 1
l:
	if I != 0 {
		goto m
	}
	n = k
n:
	ar = m.G1
	if ar == 0 {
		goto o
	}
	f = A
p:
	as = m.G1
	if base.B2i32(as == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
	c = n
r:
	av = m.G1
	if av == 0 {
		goto s
	}
	o = i
t:
	aw = m.G1
	if aw == 0 {
		goto u
	}
	q = o
	r = f
v:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(j == 2) != 0 {
		goto w
	}
	E = q
x:
	aD = m.G1
	if E != 0 {
		goto y
	}
	O = 1
z:
	if O == 0 {
		u = e
		goto b
	}
	s = E
	t = r
c:
	aE = m.G1
	if aE == 0 {
		goto A
	}
B:
	aF = m.G1
	if base.B2i32(aF == 0)|base.B2i32(j == 3) != 0 {
		goto C
	}
	Q = e
D:
	u = Q
b:
	aI = m.G1
	if aI == 0 {
		goto E
	}
F:
	m.StepsLeft = b
	return
e:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 24
	V = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(V)))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = W
	i = ab
	z = X
	F = Y
	G = Z
	A = aa
	goto f
a:
	aJ = m.G2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = y
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN + 4
	aO = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = x
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + 24
	m.StepsLeft = b
	return
g:
	ad = m.G2
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = af - 4
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	j = ai
	goto h
i:
	ak = m.G0
	H = ak - 48
	m.G0 = H
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	k = al
	d = H
	goto j
k:
	I = am
	goto l
m:
	an = m.G1
	J = 0
	if base.B2i32(an == J)|base.B2i32(j == J) != 0 {
		goto G
	}
	B = k
H:
	aq = m.G1
	if aq == 0 {
		goto I
	}
J:
	n = B
	goto n
G:
	m.StepsLeft = b - 1
	ao = Fn9958(m, 25172624, 3)
	a = m.M
	b = m.StepsLeft
	ap = m.G1
	if ap == 1 {
		v = i
		w = k
		x = A
		y = 0
		goto a
	}
	B = ao
	goto H
I:
	*(*int32)(unsafe.Add(a, _consts[11])) = B
	goto J
o:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 426895435
	f = d + 32
	goto p
q:
	C = 1
	m.StepsLeft = b - 1
	at = Fn10846(m, e, n, C, f)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == C {
		v = i
		w = n
		x = f
		y = C
		goto a
	}
	c = at
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	o = base.B2i32(c == 0)
	goto t
u:
	if o != 0 {
		goto d
	}
	if c&3 != 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	p = o
	L = ax & 31
K:
	switch L - 10 {
	case 0:
		s = p
		t = f
		goto c
	default:
	case 5:
		goto L
	case 11:
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	az = *(*int32)(unsafe.Add(a, _consts[12]))
	q = az
	r = d + 16
	goto v
L:
	ay = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ay != 1 {
		s = p
		t = f
		goto c
	}
	u = e
	goto b
M:
	if 2 <= uint32(c) {
		s = p
		t = f
		goto c
	}
	u = e
	goto b
d:
	D = base.I32_rotl(c, int32(31))
	if int32(1)<<(uint(D)%32)&43 != 0 {
		goto O
	}
	K = 0
P:
	if K != 0 {
		goto N
	}
	p = D
	L = c&1 | 20
	goto K
O:
	K = base.B2i32(uint32(D) <= 5)
	goto P
w:
	N = 1
	m.StepsLeft = b - 1
	aB = Fn10846(m, c, q, N, r)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == N {
		v = q
		w = c
		x = r
		y = 2
		goto a
	}
	E = aB
	goto x
y:
	O = aD
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(d))) = 426895435
	goto B
C:
	P = 1
	m.StepsLeft = b - 1
	aG = Fn10846(m, e, 37, P, d)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == P {
		v = s
		w = c
		x = t
		y = 3
		goto a
	}
	Q = aG
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(z))) = u >> 1
	m.G0 = d + 48
	goto F
}
func Fn535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, a3, a4, a5, a6, a7, g, a8, a9, ba, bb, bc, bd, d, c, u int32
	var aq, ar, as, be, bf, bg, bh, bi, bj, bk, e, bl, bm, at, bn, z int32
	var bo, A, bp, au, B, bq, U, h, av, aw, ax, ay, V, az, aA, aB int32
	var W, aC, aD, br, v, X, aE, Y, C, i, bs, bt, D, bu, aF, bv int32
	var bw, bx, by, bz, E, bA, bB, bC, bD, F, Z, aa, ab, bE, bF, bG int32
	var bH, bI, bJ, bK, bL, aG, bM, bN, aH, bO, bP, bQ, bR, bS, bT, bU int32
	var G, bV, bW, bX, aI, bY, H, bZ, b0, aJ, aK, b1, aL, ac, I, b2 int32
	var b3, aM, b4, j, b5, b6, b7, b8, b9, ca, cb, cc, J, cd, ce, cf int32
	var cg, K, ad, ae, af, ch, ci, cj, ck, cl, cm, cn, co, aN, cp, cq int32
	var aO, cr, cs, ct, cu, cv, cw, cx, L, cy, cz, cA, aP, cB, N, cC int32
	var k, aQ, l, cD, O, cE, ag, cF, aR, ah, ai, aS, cG, w, cH, cI int32
	var P, cJ, aT, aj, f, cK, cL, cM, n, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, Q, cV, cW, cX, cY, R, ak, al, am, cZ, c0, c1, c2, c3, c4 int32
	var c5, c6, aU, c7, c8, aV, c9, da, db, dc, dd, de, df, S, dg, dh int32
	var di, aW, dj, x, dk, an, aX, dl, dm, dn, do, dp, dq, dr, ds, T int32
	var dt, du, dv, dw, dx, dy, dz, ao, dA, aY, dB, dC, ap, dD, aZ, dE int32
	var dF, a0, a1, dG, dH, dI, dJ, dK, a2, dL, dM, dN, dO, dP, dQ, dR int32
	var o, dS, p, q, r, s, dT, dU, dV, dW, dX, dY, t, dZ, d0, d1 int32
	y = 0
	a3 = m.G1
	if a3 == 2 {
		goto k
	}
	d = l0
	c = l1
	u = l2
	aq = y
	ar = y
	as = y
l:
	be = m.G1
	if be == 2 {
		goto m
	}
	e = y
n:
	bl = m.G1
	if bl == 0 {
		goto o
	}
	Y = aq
	C = ar
	i = as
p:
	bs = m.G1
	if bs == 0 {
		goto q
	}
	D = Y
r:
	bu = m.G1
	aF = 0
	if base.B2i32(bu == aF)|base.B2i32(e == aF) != 0 {
		goto s
	}
	H = D
t:
	bZ = m.G1
	if bZ == 0 {
		goto u
	}
	ac = H
	I = C
v:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(e == 1) != 0 {
		goto w
	}
	j = ac
x:
	b5 = m.G1
	if b5 == 0 {
		goto y
	}
z:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(e == 2) != 0 {
		goto A
	}
	N = j
B:
	cC = m.G1
	if cC == 0 {
		goto C
	}
	k = i
D:
	aQ = N
	l = I
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = m.G1
	if cD == 0 {
		goto F
	}
	aj = aQ
	f = l
G:
	cK = m.G1
	if base.B2i32(cK == 0)|base.B2i32(e == 3) != 0 {
		goto H
	}
	n = aj
I:
	cN = m.G1
	if cN == 0 {
		goto J
	}
K:
	cP = m.G1
	if base.B2i32(cP == 0)|base.B2i32(e == 4) != 0 {
		goto L
	}
	x = n
M:
	dk = m.G1
	if dk == 0 {
		goto N
	}
	an = x
	aX = f
O:
	dl = m.G1
	if base.B2i32(dl == 0)|base.B2i32(e == 5) != 0 {
		goto P
	}
Q:
	dR = m.G1
	if dR == 0 {
		goto R
	}
	o = an
b:
	dS = m.G1
	if dS == 0 {
		goto S
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 - 24
	a7 = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	a9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = a8
	c = bd
	u = a9
	aq = ba
	ar = bb
	as = bc
	goto l
a:
	dT = m.G2
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = s
	dV = m.G2
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dX + 4
	dY = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = r
	dZ = m.G2
	d0 = m.G2
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(dZ))) = d1 + 24
	m.StepsLeft = b
	return 0
m:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 4
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	e = bk
	goto n
o:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	at = 0
	*(*uint8)(unsafe.Add(a, uint32(bm))) = uint8(at)
	if c&3 == at {
		h = c
		goto c
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bn == 0 {
		goto T
	}
	z = c + 1
	if z&3 == 0 {
		h = z
		goto c
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if bo == 0 {
		v = z
		goto d
	}
	A = c + 2
	if A&3 == 0 {
		h = A
		goto c
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bp == 0 {
		v = A
		goto d
	}
	au = 3
	B = c + au
	if B&au == 0 {
		h = B
		goto c
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if bq == 0 {
		v = B
		goto d
	}
	U = c + 4
	if U&3 != 0 {
		v = U
		goto d
	}
	h = U
c:
	av = h - 5
	aw = h - 4
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 4
	ay = av + ax
	V = aw + ax
	az = *(*int32)(unsafe.Add(a, uint32(V)))
	aA = -2139062144
	if (16843008-az|az)&aA == aA {
		av = ay
		aw = V
		goto U
	}
	aB = ay
	W = V
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = 1
	aD = aB + aC
	br = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if br != 0 {
		aB = aD
		W = W + aC
		goto V
	}
	v = aD
d:
	X = v - c
W:
	aE = 0
	Y = aE
	C = base.B2i32(X == aE)
	i = X
	goto p
T:
	X = 0
	goto W
q:
	if C != 0 {
		o = Y
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	D = bt
	goto r
s:
	bv = m.G1
	if bv == 2 {
		goto X
	}
	F = D
	Z = 100
	aa = c
	ab = u
Y:
	bE = m.G1
	bF = m.G1
	if bF == 2 {
		goto Z
	}
	aG = 0
aa:
	if base.B2i32(bE == 0)|base.B2i32(aG == 0) != 0 {
		goto ab
	}
	aH = F
ac:
	bO = m.G1
	if bO == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	bY = m.G1
	if bY == 1 {
		p = D
		q = C
		r = i
		s = 0
		goto a
	}
	H = aI
	goto t
X:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 16
	bz = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	bB = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(E)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	F = bA
	Z = bB
	aa = bC
	ab = bD
	goto Y
ae:
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 0
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 4
	bU = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = ab
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 16
	aI = 0
	goto g
Z:
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI - 4
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	aG = bL
	goto aa
ab:
	m.StepsLeft = b - 1
	bM = Fn590(m, F, Z, aa, ab)
	a = m.M
	b = m.StepsLeft
	bN = m.G1
	if bN == 1 {
		goto ae
	}
	aH = bM
	goto ac
ad:
	aI = aH
	goto g
u:
	if H != 0 {
		o = H
		goto b
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if aJ == 0 {
		goto af
	}
	aL = aJ
ag:
	ac = aL
	I = 1024
	goto v
af:
	aK = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[13]))
	if b1 != 68 {
		o = aK
		goto b
	}
	aL = aK
	goto ag
w:
	m.StepsLeft = b - 1
	b3 = Fn5787(m, 1024)
	a = m.M
	b = m.StepsLeft
	aM = 1
	b4 = m.G1
	if b4 == aM {
		p = ac
		q = I
		r = i
		s = aM
		goto a
	}
	j = b3
	goto x
y:
	b6 = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(b6)
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	goto z
A:
	b8 = m.G1
	if b8 == 2 {
		goto ah
	}
	K = j
	ad = 1024
	ae = c
	af = u
ai:
	ch = m.G1
	ci = m.G1
	if ci == 2 {
		goto aj
	}
	aN = 0
ak:
	if base.B2i32(ch == 0)|base.B2i32(aN == 0) != 0 {
		goto al
	}
	aO = K
am:
	cr = m.G1
	if cr == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cB = m.G1
	if cB == 1 {
		p = j
		q = I
		r = i
		s = 2
		goto a
	}
	N = aP
	goto B
ah:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 16
	cc = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cc)))
	cd = *(*int32)(unsafe.Add(a, uint32(J)))
	ce = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(J)+8))
	cg = *(*int32)(unsafe.Add(a, uint32(J)+12))
	K = cd
	ad = ce
	ae = cf
	af = cg
	goto ai
ao:
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = 0
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 4
	cx = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = af
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA + 16
	aP = 0
	goto h
aj:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 4
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aN = co
	goto ak
al:
	m.StepsLeft = b - 1
	cp = Fn590(m, K, ad, ae, af)
	a = m.M
	b = m.StepsLeft
	cq = m.G1
	if cq == 1 {
		goto ao
	}
	aO = cp
	goto am
an:
	aP = aO
	goto h
C:
	if N != 0 {
		o = N
		goto b
	}
	k = i << 10
	goto D
F:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	cE = m.G0
	ag = cE - 16
	m.G0 = ag
	if O == 0 {
		goto f
	}
	cF = *(*int32)(unsafe.Add(a, _consts[6]))
	if cF != 0 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn12704(m, O)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = ag + 16
	aT = base.B2i32(uint32(k) <= uint32(l))
	if uint32(k) <= uint32(l) {
		an = aT
		aX = l
		goto O
	}
	aj = aT
	f = l << 1
	goto G
ap:
	aR = *(*int32)(unsafe.Add(a, _consts[14]))
	if aR == 0 {
		goto aq
	}
	w = aR
ar:
	if w == 0 {
		P = w
		goto e
	}
	cH = *(*int32)(unsafe.Add(a, _consts[15]))
	if cH != 0 {
		P = w
		goto e
	}
	cI = *(*int32)(unsafe.Add(a, uint32(w+328)))
	m.StepsLeft = b - 1
	Fn5712(m, cI, O)
	a = m.M
	b = m.StepsLeft
	goto f
e:
	m.StepsLeft = b - 1
	cJ = Fn5594(m, P)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5712(m, cJ, O)
	a = m.M
	b = m.StepsLeft
	goto f
aq:
	m.StepsLeft = b - 1
	ah = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = ah
	ai = 0
	if ah == ai {
		P = ai
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(ah+28)))
	if aS == 0 {
		P = ai
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(aS+12)))
	w = cG
	goto ar
H:
	m.StepsLeft = b - 1
	cL = Fn5787(m, f)
	a = m.M
	b = m.StepsLeft
	cM = m.G1
	if cM == 1 {
		p = aj
		q = f
		r = k
		s = 3
		goto a
	}
	n = cL
	goto I
J:
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(cO)
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	goto K
L:
	cQ = m.G1
	if cQ == 2 {
		goto as
	}
	R = n
	ak = f
	al = c
	am = u
at:
	cZ = m.G1
	c0 = m.G1
	if c0 == 2 {
		goto au
	}
	aU = 0
av:
	if base.B2i32(cZ == 0)|base.B2i32(aU == 0) != 0 {
		goto aw
	}
	aV = R
ax:
	c9 = m.G1
	if c9 == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	dj = m.G1
	if dj == 1 {
		p = n
		q = f
		r = k
		s = 4
		goto a
	}
	x = aW
	goto M
as:
	cR = m.G2
	cS = m.G2
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = cT - 16
	cU = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	cW = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	cX = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	R = cV
	ak = cW
	al = cX
	am = cY
	goto at
az:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = am
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 16
	aW = 0
	goto i
au:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 4
	c4 = m.G2
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	aU = c6
	goto av
aw:
	m.StepsLeft = b - 1
	c7 = Fn590(m, R, ak, al, am)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto az
	}
	aV = c7
	goto ax
ay:
	aW = aV
	goto i
N:
	if x != 0 {
		o = x
		goto b
	}
	aQ = x
	l = f
	goto E
P:
	dm = m.G1
	if dm == 2 {
		goto aA
	}
	T = c
aB:
	dt = m.G1
	if dt == 2 {
		goto aC
	}
	ao = 0
aD:
	dA = m.G1
	aY = 0
	if base.B2i32(dA == aY)|base.B2i32(ao == aY) != 0 {
		goto aE
	}
	ap = T
aF:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(ao == 1) != 0 {
		goto aG
	}
aH:
	dF = m.G1
	if dF == 0 {
		goto aI
	}
aJ:
	dQ = m.G1
	if dQ == 1 {
		p = an
		q = aX
		r = k
		s = 5
		goto a
	}
	goto Q
aA:
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp - 4
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	T = ds
	goto aB
j:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = a1
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	a2 = 4
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + a2
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = a0
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + a2
	goto aJ
aC:
	du = m.G2
	dv = m.G2
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	*(*int32)(unsafe.Add(a, uint32(du))) = dw - 4
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	ao = dz
	goto aD
aE:
	m.StepsLeft = b - 1
	dB = Fn5180(m, T)
	a = m.M
	b = m.StepsLeft
	dC = m.G1
	if dC == 1 {
		a0 = T
		a1 = 0
		goto j
	}
	ap = dB
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn5222(m, ap)
	a = m.M
	b = m.StepsLeft
	aZ = 1
	dE = m.G1
	if dE == aZ {
		a0 = ap
		a1 = aZ
		goto j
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
	m.StepsLeft = b
	return o
}
func Fn671(m *base.Module, l0 int32) int32 {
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
	Fn633(m, p, n, X, Y)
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
	bl = Fn4186(m, v, Q, Q)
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
func Fn1086(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ag, ah, ai, aj, ak, r, al, am, an, ao, ap, c, O, s, P int32
	var t, aq, ar, as, at, au, av, aw, f, ax, ay, Q, i, g, az, aA int32
	var R, S, y, F, e, aB, z, G, H, aC, T, aD, aE, U, aF, V int32
	var aG, W, A, h, aH, aI, aJ, aK, aL, aM, aN, aO, d, aP, aQ, aR int32
	var aS, aT, aU, aV, X, aW, Y, aX, Z, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, aa, a6, a7, a8, a9, ba, ab, ac, bb, B, bc, C, bd, be, bf int32
	var D, bg, u, v, w, bh, bi, bj, I, J, K, bk, bl, E, bm, bn int32
	var bo, ad, ae, L, af, bp, bq, br, N, bs, bt, bu, j, k, l, n int32
	var o, bv, bw, bx, by, bz, bA, x, bB, bC, bD int32
	var p int64
	q = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	c = l0
	O = q
	s = q
	P = q
	t = q
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	f = q
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	i = O
	g = P
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	y = i
	F = s
	e = t
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	H = F
m:
	aC = m.G1
	T = 0
	if base.B2i32(aC == T)|base.B2i32(f == T) != 0 {
		goto n
	}
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	U = H
q:
	aF = m.G1
	if aF == 0 {
		goto r
	}
	A = y
	h = U
s:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	B = A
u:
	bc = m.G1
	if bc == 0 {
		goto v
	}
	C = B
w:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	D = C
y:
	bg = m.G1
	if bg == 0 {
		goto z
	}
	u = D
	v = h
	w = e
b:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	bj = m.G1
	if bj == 0 {
		goto C
	}
	I = u
	J = v
	K = w
D:
	bk = m.G1
	if bk == 0 {
		goto E
	}
	E = c
F:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	bo = m.G1
	if bo == 0 {
		goto I
	}
	ad = E
	ae = I
	L = J
	af = K
J:
	bp = m.G1
	if bp == 0 {
		goto K
	}
	N = ad
L:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	bu = m.G1
	if bu == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	am = *(*int32)(unsafe.Add(a, uint32(r)+8))
	an = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = al
	O = ap
	s = am
	P = an
	t = ao
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = o
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 20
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
	ay = m.G0
	Q = ay + -64
	m.G0 = Q
	i = base.B2i32(c == 0)
	g = Q
	goto i
j:
	if i != 0 {
		u = i
		v = s
		w = t
		goto b
	}
	if c&3 != 0 {
		u = i
		v = s
		w = t
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 != 12 {
		u = i
		v = s
		w = t
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = R & -2
	y = S
	F = S
	e = R
	goto k
l:
	z = F
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 25644728 {
		U = z
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if G != 0 {
		z = G
		goto P
	}
	H = G
	goto m
n:
	m.StepsLeft = b - 1
	Fn5088(m, y, 25644728)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		j = c
		k = y
		l = H
		n = e
		o = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	V = c + 20
	if e&1 == 0 {
		goto Q
	}
	W = V
R:
	A = g + 8
	h = W
	goto s
Q:
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aG
	goto R
t:
	aI = m.G1
	if aI == 2 {
		goto S
	}
	d = A
T:
	aP = m.G1
	if aP == 2 {
		goto U
	}
	X = 0
V:
	aW = m.G1
	if d != 0 {
		goto W
	}
	Y = 1
X:
	if Y != 0 {
		goto Y
	}
Z:
	a0 = m.G1
	if a0 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = 1
	bb = m.G1
	if bb == ac {
		j = c
		k = A
		l = h
		n = e
		o = ac
		goto a
	}
	B = ab
	goto u
S:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	d = aO
	goto T
ab:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + aa
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = d
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + aa
	ab = 0
	goto c
U:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	X = aV
	goto V
W:
	Y = aW
	goto X
Y:
	aX = m.G1
	Z = 0
	if base.B2i32(aX == Z)|base.B2i32(X == Z) != 0 {
		goto ac
	}
ad:
	aZ = m.G1
	if aZ == 0 {
		goto ae
	}
	goto Z
ac:
	m.StepsLeft = b - 1
	Fn12553(m, 25178575, 25298934, 690, 25254845)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto ab
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = p
	ab = 1
	goto c
v:
	if B == 0 {
		I = B
		J = h
		K = e
		goto D
	}
	C = g + 8
	goto w
x:
	m.StepsLeft = b - 1
	be = Fn802(m, h, C)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		j = c
		k = C
		l = h
		n = e
		o = 2
		goto a
	}
	D = be
	goto y
z:
	if D == 0 {
		ad = c
		ae = D
		L = h
		af = e
		goto J
	}
	m.G0 = g - -64
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	Fn5089(m, c, 25215028)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		j = c
		k = u
		l = v
		n = w
		o = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bl = *(*int32)(unsafe.Add(a, _consts[17]))
	E = bl
	goto F
G:
	m.StepsLeft = b - 1
	Fn5048(m, E, 25178464, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		j = E
		k = I
		l = J
		n = K
		o = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	br = *(*int32)(unsafe.Add(a, _consts[17]))
	N = br
	goto L
M:
	m.StepsLeft = b - 1
	Fn5048(m, N, 25208608, g)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		j = N
		k = ae
		l = L
		n = af
		o = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1091(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ag, ah, ai, aj, ak, r, al, am, an, ao, ap, c, O, s, P int32
	var t, aq, ar, as, at, au, av, aw, f, ax, ay, Q, i, g, az, aA int32
	var R, S, y, F, e, aB, z, G, H, aC, T, aD, aE, U, aF, V int32
	var aG, W, A, h, aH, aI, aJ, aK, aL, aM, aN, aO, d, aP, aQ, aR int32
	var aS, aT, aU, aV, X, aW, Y, aX, Z, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, aa, a6, a7, a8, a9, ba, ab, ac, bb, B, bc, C, bd, be, bf int32
	var D, bg, u, v, w, bh, bi, bj, I, J, K, bk, bl, E, bm, bn int32
	var bo, ad, ae, L, af, bp, bq, br, N, bs, bt, bu, j, k, l, n int32
	var o, bv, bw, bx, by, bz, bA, x, bB, bC, bD int32
	var p int64
	q = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	c = l0
	O = q
	s = q
	P = q
	t = q
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	f = q
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	i = O
	g = P
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	y = i
	F = s
	e = t
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	H = F
m:
	aC = m.G1
	T = 0
	if base.B2i32(aC == T)|base.B2i32(f == T) != 0 {
		goto n
	}
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	U = H
q:
	aF = m.G1
	if aF == 0 {
		goto r
	}
	A = y
	h = U
s:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	B = A
u:
	bc = m.G1
	if bc == 0 {
		goto v
	}
	C = B
w:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	D = C
y:
	bg = m.G1
	if bg == 0 {
		goto z
	}
	u = D
	v = h
	w = e
b:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	bj = m.G1
	if bj == 0 {
		goto C
	}
	I = u
	J = v
	K = w
D:
	bk = m.G1
	if bk == 0 {
		goto E
	}
	E = c
F:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	bo = m.G1
	if bo == 0 {
		goto I
	}
	ad = E
	ae = I
	L = J
	af = K
J:
	bp = m.G1
	if bp == 0 {
		goto K
	}
	N = ad
L:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	bu = m.G1
	if bu == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	am = *(*int32)(unsafe.Add(a, uint32(r)+8))
	an = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = al
	O = ap
	s = am
	P = an
	t = ao
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = o
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 20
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
	ay = m.G0
	Q = ay + -64
	m.G0 = Q
	i = base.B2i32(c == 0)
	g = Q
	goto i
j:
	if i != 0 {
		u = i
		v = s
		w = t
		goto b
	}
	if c&3 != 0 {
		u = i
		v = s
		w = t
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 != 12 {
		u = i
		v = s
		w = t
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = R & -2
	y = S
	F = S
	e = R
	goto k
l:
	z = F
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 25644728 {
		U = z
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if G != 0 {
		z = G
		goto P
	}
	H = G
	goto m
n:
	m.StepsLeft = b - 1
	Fn5088(m, y, 25644728)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		j = c
		k = y
		l = H
		n = e
		o = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	V = c + 20
	if e&1 == 0 {
		goto Q
	}
	W = V
R:
	A = g + 8
	h = W
	goto s
Q:
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aG
	goto R
t:
	aI = m.G1
	if aI == 2 {
		goto S
	}
	d = A
T:
	aP = m.G1
	if aP == 2 {
		goto U
	}
	X = 0
V:
	aW = m.G1
	if d != 0 {
		goto W
	}
	Y = 1
X:
	if Y != 0 {
		goto Y
	}
Z:
	a0 = m.G1
	if a0 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = 1
	bb = m.G1
	if bb == ac {
		j = c
		k = A
		l = h
		n = e
		o = ac
		goto a
	}
	B = ab
	goto u
S:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	d = aO
	goto T
ab:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + aa
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = d
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + aa
	ab = 0
	goto c
U:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	X = aV
	goto V
W:
	Y = aW
	goto X
Y:
	aX = m.G1
	Z = 0
	if base.B2i32(aX == Z)|base.B2i32(X == Z) != 0 {
		goto ac
	}
ad:
	aZ = m.G1
	if aZ == 0 {
		goto ae
	}
	goto Z
ac:
	m.StepsLeft = b - 1
	Fn12553(m, 25178575, 25298934, 918, 25254912)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto ab
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(d))) = 8
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = p
	ab = 1
	goto c
v:
	if B == 0 {
		I = B
		J = h
		K = e
		goto D
	}
	C = g + 8
	goto w
x:
	m.StepsLeft = b - 1
	be = Fn802(m, h, C)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		j = c
		k = C
		l = h
		n = e
		o = 2
		goto a
	}
	D = be
	goto y
z:
	if D == 0 {
		ad = c
		ae = D
		L = h
		af = e
		goto J
	}
	m.G0 = g - -64
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	Fn5089(m, c, 25215028)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		j = c
		k = u
		l = v
		n = w
		o = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bl = *(*int32)(unsafe.Add(a, _consts[17]))
	E = bl
	goto F
G:
	m.StepsLeft = b - 1
	Fn5048(m, E, 25178541, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		j = E
		k = I
		l = J
		n = K
		o = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	br = *(*int32)(unsafe.Add(a, _consts[17]))
	N = br
	goto L
M:
	m.StepsLeft = b - 1
	Fn5048(m, N, 25208608, g)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		j = N
		k = ae
		l = L
		n = af
		o = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1093(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, ag, ah, ai, aj, ak, r, al, am, an, ao, ap, c, O, s, P int32
	var t, aq, ar, as, at, au, av, aw, f, ax, ay, Q, i, g, az, aA int32
	var R, S, y, F, e, aB, z, G, H, aC, T, aD, aE, U, aF, V int32
	var aG, W, A, h, aH, aI, aJ, aK, aL, aM, aN, aO, d, aP, aQ, aR int32
	var aS, aT, aU, aV, X, aW, Y, aX, Z, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, aa, a6, a7, a8, a9, ba, ab, ac, bb, B, bc, C, bd, be, bf int32
	var D, bg, u, v, w, bh, bi, bj, I, J, K, bk, bl, E, bm, bn int32
	var bo, ad, ae, L, af, bp, bq, br, N, bs, bt, bu, j, k, l, n int32
	var o, bv, bw, bx, by, bz, bA, x, bB, bC, bD int32
	var p int64
	q = 0
	ag = m.G1
	if ag == 2 {
		goto d
	}
	c = l0
	O = q
	s = q
	P = q
	t = q
e:
	aq = m.G1
	if aq == 2 {
		goto f
	}
	f = q
g:
	ax = m.G1
	if ax == 0 {
		goto h
	}
	i = O
	g = P
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	y = i
	F = s
	e = t
k:
	aB = m.G1
	if aB == 0 {
		goto l
	}
	H = F
m:
	aC = m.G1
	T = 0
	if base.B2i32(aC == T)|base.B2i32(f == T) != 0 {
		goto n
	}
o:
	aE = m.G1
	if aE == 0 {
		goto p
	}
	U = H
q:
	aF = m.G1
	if aF == 0 {
		goto r
	}
	A = y
	h = U
s:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 1) != 0 {
		goto t
	}
	B = A
u:
	bc = m.G1
	if bc == 0 {
		goto v
	}
	C = B
w:
	bd = m.G1
	if base.B2i32(bd == 0)|base.B2i32(f == 2) != 0 {
		goto x
	}
	D = C
y:
	bg = m.G1
	if bg == 0 {
		goto z
	}
	u = D
	v = h
	w = e
b:
	bh = m.G1
	if base.B2i32(bh == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	bj = m.G1
	if bj == 0 {
		goto C
	}
	I = u
	J = v
	K = w
D:
	bk = m.G1
	if bk == 0 {
		goto E
	}
	E = c
F:
	bm = m.G1
	if base.B2i32(bm == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
H:
	bo = m.G1
	if bo == 0 {
		goto I
	}
	ad = E
	ae = I
	L = J
	af = K
J:
	bp = m.G1
	if bp == 0 {
		goto K
	}
	N = ad
L:
	bs = m.G1
	if base.B2i32(bs == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	bu = m.G1
	if bu == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ah = m.G2
	ai = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = aj - 20
	ak = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	am = *(*int32)(unsafe.Add(a, uint32(r)+8))
	an = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(r)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = al
	O = ap
	s = am
	P = an
	t = ao
	goto e
a:
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = o
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 4
	bA = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = n
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 20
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
	ay = m.G0
	Q = ay + -64
	m.G0 = Q
	i = base.B2i32(c == 0)
	g = Q
	goto i
j:
	if i != 0 {
		u = i
		v = s
		w = t
		goto b
	}
	if c&3 != 0 {
		u = i
		v = s
		w = t
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA&31 != 12 {
		u = i
		v = s
		w = t
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = R & -2
	y = S
	F = S
	e = R
	goto k
l:
	z = F
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if z == 25644728 {
		U = z
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if G != 0 {
		z = G
		goto P
	}
	H = G
	goto m
n:
	m.StepsLeft = b - 1
	Fn5088(m, y, 25644728)
	a = m.M
	b = m.StepsLeft
	aD = m.G1
	if aD == 1 {
		j = c
		k = y
		l = H
		n = e
		o = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	V = c + 20
	if e&1 == 0 {
		goto Q
	}
	W = V
R:
	A = g + 8
	h = W
	goto s
Q:
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	W = aG
	goto R
t:
	aI = m.G1
	if aI == 2 {
		goto S
	}
	d = A
T:
	aP = m.G1
	if aP == 2 {
		goto U
	}
	X = 0
V:
	aW = m.G1
	if d != 0 {
		goto W
	}
	Y = 1
X:
	if Y != 0 {
		goto Y
	}
Z:
	a0 = m.G1
	if a0 == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ac = 1
	bb = m.G1
	if bb == ac {
		j = c
		k = A
		l = h
		n = e
		o = ac
		goto a
	}
	B = ab
	goto u
S:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	d = aO
	goto T
ab:
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a2))) = 0
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	aa = 4
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + aa
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = d
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + aa
	ab = 0
	goto c
U:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	X = aV
	goto V
W:
	Y = aW
	goto X
Y:
	aX = m.G1
	Z = 0
	if base.B2i32(aX == Z)|base.B2i32(X == Z) != 0 {
		goto ac
	}
ad:
	aZ = m.G1
	if aZ == 0 {
		goto ae
	}
	goto Z
ac:
	m.StepsLeft = b - 1
	Fn12553(m, 25178575, 25298934, 973, 25254878)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		goto ab
	}
	goto ad
ae:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = p
	*(*int32)(unsafe.Add(a, uint32(d))) = 10
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = p
	ab = 1
	goto c
v:
	if B == 0 {
		I = B
		J = h
		K = e
		goto D
	}
	C = g + 8
	goto w
x:
	m.StepsLeft = b - 1
	be = Fn802(m, h, C)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		j = c
		k = C
		l = h
		n = e
		o = 2
		goto a
	}
	D = be
	goto y
z:
	if D == 0 {
		ad = c
		ae = D
		L = h
		af = e
		goto J
	}
	m.G0 = g - -64
	m.StepsLeft = b
	return c
A:
	m.StepsLeft = b - 1
	Fn5089(m, c, 25215028)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		j = c
		k = u
		l = v
		n = w
		o = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	bl = *(*int32)(unsafe.Add(a, _consts[17]))
	E = bl
	goto F
G:
	m.StepsLeft = b - 1
	Fn5048(m, E, 25178502, 0)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		j = E
		k = I
		l = J
		n = K
		o = 4
		goto a
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(g))) = bq
	br = *(*int32)(unsafe.Add(a, _consts[17]))
	N = br
	goto L
M:
	m.StepsLeft = b - 1
	Fn5048(m, N, 25208608, g)
	a = m.M
	b = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		j = N
		k = ae
		l = L
		n = af
		o = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ba = *(*int32)(unsafe.Add(a, _consts[18]))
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
	bu = Fn4186(m, y, K, K)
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
	bK = Fn10846(m, n, j, L, e)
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
	b7 = Fn7634(m, h, 5, 25250488, 3377)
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
	cG = Fn4573(m, F)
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
	cJ = *(*int32)(unsafe.Add(a, _consts[19]))
	if cJ <= aK {
		W = 0
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aK<<4)+uint32(_consts[20])))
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
	cX = Fn8928(m, X, f, Y, G)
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
func Fn1394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ah = 25262696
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
	ab = 25256504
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
	A = 25204895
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
	cq = Fn9516(m, ap, A, ao, 2)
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
	c4 = Fn9485(m, aw, G, au, av)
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
	dI = Fn9485(m, aC, Q, aA, aB)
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
	dW = *(*int32)(unsafe.Add(a, _consts[21]))
	aE = dW
	goto F
G:
	bH = 3
	m.StepsLeft = b - 1
	dY = Fn10846(m, al, aE, bH, h)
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
func Fn1463(m *base.Module, l0 int32, l1 int32) int32 {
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
					b2 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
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
				ak = 25739696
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
			b7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[22])))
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
		aG = 25739696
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
func Fn1494(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn9529(m, e)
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
	Fn5192(m, e)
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
	b2 = Fn7634(m, g, 5, 25250488, 3377)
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
	Fn9529(m, c)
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
	r = 25743740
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
	Fn5088(m, F, r)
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
	Fn5089(m, f, Z)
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
	Fn5618(m, c, i)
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
	Fn5192(m, c)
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
	dc = *(*int32)(unsafe.Add(a, _consts[23]))
	aa = dc
	goto V
W:
	m.StepsLeft = b - 1
	Fn5048(m, aa, 25238196, 0)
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
func Fn1514(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, bj, bk, bl, bm, bn, w, bo, bp, bq, br, bs, o, g, x, aB int32
	var aC, bt, bu, bv, bw, bx, by, bz, h, bA, bB, aa, aD, bC, ab, aE int32
	var bD, bE, S, p, bF, bG, ac, aF, bH, aG, bI, bJ, aH, bK, y, bL int32
	var aI, ad, bM, bN, bO, bP, bQ, s, bR, bS, bT, bU, bV, bW, T, ae int32
	var af, ag, ah, aJ, bX, bY, bZ, b0, b1, b2, b3, aK, b4, b5, ai, b6 int32
	var aL, b7, b8, aM, b9, ca, cb, cc, cd, ce, cf, t, cg, ch, ci, aN int32
	var cj, aj, ck, e, aO, cl, f, cm, cn, aP, co, aQ, cp, aR, cq, z int32
	var cr, aS, cs, ct, cu, cv, cw, aT, cx, cy, c, aU, cz, cA, cB, cC int32
	var cD, cE, cF, u, cG, A, cH, ak, B, cI, aV, al, cJ, aW, cK, cL int32
	var cM, aX, cN, q, cO, cP, cQ, aY, cR, C, cS, cT, cU, am, cV, cW int32
	var U, cX, cY, cZ, an, ao, c0, c1, ap, c2, c3, c4, D, E, F, c5 int32
	var c6, c7, c8, c9, da, aZ, db, dc, dd, a0, de, V, df, dg, dh, G int32
	var di, a1, a2, aq, H, dj, dk, dl, a3, dm, I, dn, a4, do, dp, dq int32
	var dr, ds, a5, dt, du, d, a6, dv, dw, dx, dy, dz, dA, dB, v, dC int32
	var J, dD, ar, K, dE, a7, as, dF, a8, dG, dH, dI, a9, dJ, r, dK int32
	var dL, dM, ba, dN, L, dO, dP, dQ, at, dR, dS, W, dT, dU, dV, au int32
	var av, dW, dX, aw, dY, dZ, d0, N, O, P, d1, d2, d3, d4, d5, d6 int32
	var bb, d7, d8, d9, bc, ea, X, eb, ec, ed, Q, ee, bd, be, ax, ay int32
	var Y, az, ef, bf, bg, bh, bi, eg, eh, aA, ei, ej, ek, i, j, k int32
	var l, n, el, em, en, eo, ep, eq, R, er, es, et int32
	Z = 0
	bj = m.G1
	if bj == 2 {
		goto l
	}
	o = l0
	g = l1
	x = l2
	aB = Z
	aC = Z
m:
	bt = m.G1
	if bt == 2 {
		goto n
	}
	h = Z
o:
	bA = m.G1
	if bA == 0 {
		goto p
	}
	S = aB
	p = aC
q:
	bF = m.G1
	if bF == 0 {
		goto r
	}
	y = S
s:
	bL = m.G1
	aI = 0
	if base.B2i32(bL == aI)|base.B2i32(h == aI) != 0 {
		goto t
	}
	aj = x
u:
	ck = m.G1
	if ck == 0 {
		ax = o
		ay = g
		Y = aj
		az = y
		goto f
	}
	e = aj
	aO = y
v:
	cl = m.G1
	if cl != 0 {
		goto w
	}
	f = p + 4
x:
	cm = m.G1
	if base.B2i32(cm == 0)|base.B2i32(h == 1) != 0 {
		goto y
	}
	aQ = o
z:
	cp = m.G1
	if cp == 0 {
		goto A
	}
	z = aQ
B:
	cr = m.G1
	if base.B2i32(cr == 0)|base.B2i32(h == 2) != 0 {
		goto C
	}
	V = g
D:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(h == 3) != 0 {
		goto E
	}
	G = V
F:
	di = m.G1
	if di == 0 {
		goto G
	}
	a2 = z
H:
	aq = a2
	H = G
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(h == 4) != 0 {
		goto J
	}
	a3 = aq
K:
	dm = m.G1
	if dm != 0 {
		goto L
	}
	I = p + 4
M:
	dn = m.G1
	if base.B2i32(dn == 0)|base.B2i32(h == 5) != 0 {
		goto N
	}
	X = H
O:
	eb = m.G1
	if base.B2i32(eb == 0)|base.B2i32(h == 6) != 0 {
		goto P
	}
	Q = X
Q:
	ee = m.G1
	if ee == 0 {
		goto R
	}
	be = I
S:
	ax = be
	ay = Q
	Y = e
	az = f
f:
	ef = m.G1
	if ef == 0 {
		goto T
	}
	bf = ax
	bg = ay
	bh = Y
	bi = az
U:
	eg = m.G1
	if eg == 0 {
		goto V
	}
	aA = bf
W:
	ei = m.G1
	if base.B2i32(ei == 0)|base.B2i32(h == 7) != 0 {
		goto X
	}
Y:
	ek = m.G1
	if ek == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 20
	bn = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	bp = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bq = *(*int32)(unsafe.Add(a, uint32(w)+12))
	br = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bs = *(*int32)(unsafe.Add(a, uint32(w)+4))
	o = bo
	g = bs
	x = bp
	aB = bq
	aC = br
	goto m
a:
	el = m.G2
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	*(*int32)(unsafe.Add(a, uint32(em))) = n
	en = m.G2
	eo = m.G2
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	*(*int32)(unsafe.Add(a, uint32(en))) = ep + 4
	eq = m.G2
	R = *(*int32)(unsafe.Add(a, uint32(eq)))
	*(*int32)(unsafe.Add(a, uint32(R))) = i
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = p
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 20
	m.StepsLeft = b
	return 0
n:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 4
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	h = bz
	goto o
p:
	bB = m.G0
	aa = 16
	aD = bB - aa
	m.G0 = aD
	bC = m.G0
	ab = bC - aa
	m.G0 = ab
	m.StepsLeft = b - 1
	aE = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aE
	bD = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	m.StepsLeft = b - 1
	bE = Fn10793(m, bD)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + aa
	S = base.B2i32(bE != 0)
	p = aD
	goto q
r:
	if S != 0 {
		e = x
		aO = S
		goto v
	}
	bG = m.G0
	ac = bG - 16
	m.G0 = ac
	m.StepsLeft = b - 1
	aF = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = aF
	bH = *(*int32)(unsafe.Add(a, uint32(aF+8)))
	m.StepsLeft = b - 1
	aG = Fn10817(m, bH)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto aa
	}
	aH = 0
ab:
	m.G0 = ac + 16
	m.StepsLeft = b - 1
	bK = Fn9966(m, aH)
	a = m.M
	b = m.StepsLeft
	y = bK
	goto s
aa:
	bI = *(*int32)(unsafe.Add(a, uint32(aG+8)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI+32)))
	aH = bJ
	goto ab
t:
	ad = 0
	bM = m.G1
	if bM == 2 {
		goto ac
	}
	T = x
	ae = y
	af = o
	ag = g
	ah = ad
	aJ = ad
ad:
	bX = m.G1
	if bX == 2 {
		goto ae
	}
	aK = ad
af:
	b4 = m.G1
	if b4 == 0 {
		goto ag
	}
	ai = aJ
ah:
	b6 = m.G1
	aL = 0
	if base.B2i32(b6 == aL)|base.B2i32(aK == aL) != 0 {
		goto ai
	}
	aM = T
aj:
	b9 = m.G1
	if b9 == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	cj = m.G1
	if cj == 1 {
		i = o
		j = g
		k = x
		l = y
		n = 0
		goto a
	}
	aj = aN
	goto u
ac:
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP - 24
	bQ = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bU = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bV = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bW = *(*int32)(unsafe.Add(a, uint32(s)+20))
	T = bR
	ae = bS
	af = bT
	ag = bU
	ah = bV
	aJ = bW
	goto ad
al:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ai
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 24
	aN = 0
	goto g
ae:
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 - 4
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	aK = b3
	goto af
ag:
	m.StepsLeft = b - 1
	b5 = Fn5259(m)
	a = m.M
	b = m.StepsLeft
	ai = b5
	goto ah
ai:
	m.StepsLeft = b - 1
	b7 = Fn4882(m, T, ae, af, ag, ah, ai)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto al
	}
	aM = b7
	goto aj
ak:
	aN = aM
	goto g
w:
	f = aO
	goto x
y:
	m.StepsLeft = b - 1
	cn = Fn1546(m, e, f, o, g)
	a = m.M
	b = m.StepsLeft
	aP = 1
	co = m.G1
	if co == aP {
		i = o
		j = g
		k = e
		l = f
		n = aP
		goto a
	}
	aQ = cn
	goto z
A:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cq = base.B2i32(aR == 0)
	if aR == 0 {
		bf = cq
		bg = g
		bh = e
		bi = f
		goto U
	}
	z = p + 4
	goto B
C:
	aS = 0
	cs = m.G1
	if cs == 2 {
		goto am
	}
	c = e
	aU = aS
an:
	cz = m.G1
	if cz == 2 {
		goto ao
	}
	u = aS
ap:
	cG = m.G1
	if cG != 0 {
		goto aq
	}
	A = base.B2i32(c == 0)
ar:
	cH = m.G1
	if cH == 0 {
		goto as
	}
	B = A
at:
	cI = m.G1
	if B != 0 {
		goto au
	}
	aV = 1
av:
	al = 0
	cJ = m.G1
	if base.B2i32(cJ == al)|base.B2i32(u == al) != 0 {
		goto aw
	}
	aW = al
ax:
	if aW != 0 {
		goto ay
	}
az:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(u == 1) != 0 {
		goto aA
	}
	q = B
aB:
	cO = m.G1
	if cO == 0 {
		goto aC
	}
	C = q
d:
	cS = m.G1
	if base.B2i32(cS == 0)|base.B2i32(u == 2) != 0 {
		goto aD
	}
aE:
	cU = m.G1
	if cU == 0 {
		goto aF
	}
	am = C
aG:
	cV = m.G1
	if cV == 0 {
		goto aH
	}
	U = c
aI:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(u == 3) != 0 {
		goto aJ
	}
aK:
	cZ = m.G1
	if cZ == 0 {
		goto aL
	}
	an = U
	ao = am
h:
	c0 = m.G1
	if c0 == 0 {
		goto aM
	}
	ap = an
aN:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(u == 4) != 0 {
		goto aO
	}
aP:
	c4 = m.G1
	if c4 == 0 {
		goto aQ
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	de = m.G1
	if de == 1 {
		i = z
		j = g
		k = e
		l = f
		n = 2
		goto a
	}
	V = a0
	goto D
am:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 8
	cw = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(cw)))
	cx = *(*int32)(unsafe.Add(a, uint32(aT)))
	cy = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	c = cx
	aU = cy
	goto an
b:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = F
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = D
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = E
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 8
	a0 = 0
	goto i
ao:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	u = cF
	goto ap
aq:
	A = aU
	goto ar
as:
	if A != 0 {
		C = A
		goto d
	}
	if c&3 != 0 {
		C = A
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak&2048 != 0 {
		C = ak
		goto d
	}
	B = base.B2i32(ak&16415 != 16389)
	goto at
au:
	aV = cI
	goto av
aw:
	aW = aV
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn9529(m, c)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		D = c
		E = B
		F = 0
		goto b
	}
	goto az
aA:
	m.StepsLeft = b - 1
	cM = Fn5093(m, c, 25743740)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cN = m.G1
	if cN == aX {
		D = c
		E = B
		F = aX
		goto b
	}
	q = cM
	goto aB
aC:
	if q == 0 {
		am = q
		goto aG
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if cP&1 == 0 {
		an = c
		ao = q
		goto h
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(cQ)+16)))
	cR = base.B2i32(aY&1 == 0)
	if aY&1 == 0 {
		an = cR
		ao = q
		goto h
	}
	a0 = q
	goto i
aD:
	m.StepsLeft = b - 1
	Fn5192(m, c)
	a = m.M
	b = m.StepsLeft
	cT = m.G1
	if cT == 1 {
		D = c
		E = C
		F = 2
		goto b
	}
	goto aE
aF:
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	cW = *(*int32)(unsafe.Add(a, _consts[23]))
	U = cW
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5048(m, U, 25238196, 0)
	a = m.M
	b = m.StepsLeft
	cY = m.G1
	if cY == 1 {
		D = U
		E = am
		F = 3
		goto b
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	c1 = *(*int32)(unsafe.Add(a, _consts[23]))
	ap = c1
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn5048(m, ap, 25252107, 0)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		D = ap
		E = ao
		F = 4
		goto b
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	dg = Fn1547(m, z, V)
	a = m.M
	b = m.StepsLeft
	dh = m.G1
	if dh == 1 {
		i = z
		j = V
		k = e
		l = f
		n = 3
		goto a
	}
	G = dg
	goto F
G:
	a1 = base.B2i32(G == 2)
	if G == 2 {
		ax = a1
		ay = G
		Y = e
		az = f
		goto f
	}
	a2 = a1
	goto H
J:
	m.StepsLeft = b - 1
	dk = Fn11045(m, H)
	a = m.M
	b = m.StepsLeft
	dl = m.G1
	if dl == 1 {
		i = aq
		j = H
		k = e
		l = f
		n = 4
		goto a
	}
	a3 = dk
	goto K
L:
	I = a3
	goto M
N:
	a4 = 0
	do = m.G1
	if do == 2 {
		goto aR
	}
	d = e
	a6 = a4
aS:
	dv = m.G1
	if dv == 2 {
		goto aT
	}
	v = a4
aU:
	dC = m.G1
	if dC != 0 {
		goto aV
	}
	J = base.B2i32(d == 0)
aW:
	dD = m.G1
	if dD == 0 {
		goto aX
	}
	K = J
aY:
	dE = m.G1
	if K != 0 {
		goto aZ
	}
	a7 = 1
a0:
	as = 0
	dF = m.G1
	if base.B2i32(dF == as)|base.B2i32(v == as) != 0 {
		goto a1
	}
	a8 = as
a2:
	if a8 != 0 {
		goto a3
	}
a4:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(v == 1) != 0 {
		goto a5
	}
	r = K
a6:
	dK = m.G1
	if dK == 0 {
		goto a7
	}
	L = r
e:
	dO = m.G1
	if base.B2i32(dO == 0)|base.B2i32(v == 2) != 0 {
		goto a8
	}
a9:
	dQ = m.G1
	if dQ == 0 {
		goto ba
	}
	at = L
bb:
	dR = m.G1
	if dR == 0 {
		goto bc
	}
	W = d
bd:
	dT = m.G1
	if base.B2i32(dT == 0)|base.B2i32(v == 3) != 0 {
		goto be
	}
bf:
	dV = m.G1
	if dV == 0 {
		goto bg
	}
	au = W
	av = at
j:
	dW = m.G1
	if dW == 0 {
		goto bh
	}
	aw = au
bi:
	dY = m.G1
	if base.B2i32(dY == 0)|base.B2i32(v == 4) != 0 {
		goto bj
	}
bk:
	d0 = m.G1
	if d0 == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ea = m.G1
	if ea == 1 {
		i = I
		j = H
		k = e
		l = f
		n = 5
		goto a
	}
	X = bc
	goto O
aR:
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr - 8
	ds = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(a5)))
	du = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	d = dt
	a6 = du
	goto aS
c:
	d1 = m.G2
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = P
	d3 = m.G2
	d4 = m.G2
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d3))) = d5 + 4
	d6 = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = N
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = O
	d7 = m.G2
	d8 = m.G2
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d7))) = d9 + 8
	bc = 0
	goto k
aT:
	dw = m.G2
	dx = m.G2
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	*(*int32)(unsafe.Add(a, uint32(dw))) = dy - 4
	dz = m.G2
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	v = dB
	goto aU
aV:
	J = a6
	goto aW
aX:
	if J != 0 {
		L = J
		goto e
	}
	if d&3 != 0 {
		L = J
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if ar&2048 != 0 {
		L = ar
		goto e
	}
	K = base.B2i32(ar&16415 != 16389)
	goto aY
aZ:
	a7 = dE
	goto a0
a1:
	a8 = a7
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn9529(m, d)
	a = m.M
	b = m.StepsLeft
	dG = m.G1
	if dG == 1 {
		N = d
		O = K
		P = 0
		goto c
	}
	goto a4
a5:
	m.StepsLeft = b - 1
	dI = Fn5093(m, d, 25743740)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dJ = m.G1
	if dJ == a9 {
		N = d
		O = K
		P = a9
		goto c
	}
	r = dI
	goto a6
a7:
	if r == 0 {
		at = r
		goto bb
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if dL&1 == 0 {
		au = d
		av = r
		goto j
	}
	dM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(dM)+16)))
	dN = base.B2i32(ba&1 == 0)
	if ba&1 == 0 {
		au = dN
		av = r
		goto j
	}
	bc = r
	goto k
a8:
	m.StepsLeft = b - 1
	Fn5192(m, d)
	a = m.M
	b = m.StepsLeft
	dP = m.G1
	if dP == 1 {
		N = d
		O = L
		P = 2
		goto c
	}
	goto a9
ba:
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	dS = *(*int32)(unsafe.Add(a, _consts[23]))
	W = dS
	goto bd
be:
	m.StepsLeft = b - 1
	Fn5048(m, W, 25238196, 0)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == 1 {
		N = W
		O = at
		P = 3
		goto c
	}
	goto bf
bg:
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	dX = *(*int32)(unsafe.Add(a, _consts[23]))
	aw = dX
	goto bi
bj:
	m.StepsLeft = b - 1
	Fn5048(m, aw, 25252107, 0)
	a = m.M
	b = m.StepsLeft
	dZ = m.G1
	if dZ == 1 {
		N = aw
		O = av
		P = 4
		goto c
	}
	goto bk
bl:
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	ec = Fn1547(m, I, X)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		i = I
		j = X
		k = e
		l = f
		n = 6
		goto a
	}
	Q = ec
	goto Q
R:
	bd = base.B2i32(Q != 2)
	if Q != 2 {
		aq = bd
		H = Q
		goto I
	}
	be = bd
	goto S
T:
	m.G0 = p + 16
	m.StepsLeft = b
	return Y
V:
	eh = *(*int32)(unsafe.Add(a, _consts[7]))
	aA = eh
	goto W
X:
	m.StepsLeft = b - 1
	Fn5048(m, aA, 25266280, 0)
	a = m.M
	b = m.StepsLeft
	ej = m.G1
	if ej == 1 {
		i = aA
		j = bg
		k = bh
		l = bi
		n = 7
		goto a
	}
	goto Y
Z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1551(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, Z, aa, ab, ac, ad, e, ae, af, ag, ah, ai, aj, ak, al, am int32
	var k, t, c, E, F, G, H, I, B, an, ao, ap, aq, ar, as, at int32
	var l, au, C, J, K, u, n, d, f, i, av, L, N, o, p, aw int32
	var O, ax, ay, v, az, P, aA, aB, Q, aC, aD, j, w, R, S, x int32
	var aE, aF, q, T, aG, aH, aI, aJ, aK, U, aL, aM, D, V, W, X int32
	var r, s, aN, Y, y, z, A, aO, aP, aQ, aR, aS, aT, g, aU, aV int32
	var aW int32
	h = 0
	Z = m.G1
	if Z == 2 {
		goto d
	}
	k = l0
	t = l1
	c = l2
	E = h
	F = h
	G = h
	H = h
	I = h
	B = h
e:
	an = m.G1
	if an == 2 {
		goto f
	}
	l = h
g:
	au = m.G1
	if au == 0 {
		goto h
	}
	u = E
	n = F
	d = G
	f = H
	i = I
i:
	av = m.G1
	if av == 0 {
		goto j
	}
	o = u
	p = B
k:
	aw = m.G1
	O = 0
	if base.B2i32(aw == O)|base.B2i32(l == O) != 0 {
		goto l
	}
m:
	ay = m.G1
	if ay != 0 {
		goto n
	}
	v = o + n
o:
	az = m.G1
	if base.B2i32(az == 0)|base.B2i32(l == 1) != 0 {
		goto p
	}
q:
	aB = m.G1
	if aB == 0 {
		goto r
	}
	S = v
	x = p
s:
	aE = m.G1
	aF = m.G1
	if aF != 0 {
		goto t
	}
	q = base.B2i32(f <= 0)
u:
	if q != 0 {
		goto v
	}
	T = 1
w:
	if T != 0 {
		goto x
	}
y:
	aK = m.G1
	if aK == 0 {
		goto z
	}
	W = q
	X = x
A:
	r = W
	s = X
b:
	aN = m.G1
	if aN == 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return
d:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 36
	ad = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	af = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+24))
	al = *(*int32)(unsafe.Add(a, uint32(e)+28))
	am = *(*int32)(unsafe.Add(a, uint32(e)+32))
	k = ae
	t = af
	c = ag
	E = ah
	F = am
	G = ai
	H = aj
	I = ak
	B = al
	goto e
a:
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = A
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS + 4
	aT = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = n
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 36
	m.StepsLeft = b
	return
f:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	l = at
	goto g
h:
	C = *(*int32)(unsafe.Add(a, uint32(k)+8))
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	u = base.B2i32(c <= C)
	n = K
	d = J
	f = C - K
	i = C
	goto i
j:
	if u != 0 {
		S = u
		x = B
		goto s
	}
	L = 0
	if f < L {
		goto D
	}
	N = n
E:
	o = c - N
	p = L
	goto k
D:
	N = i
	goto E
l:
	m.StepsLeft = b - 1
	Fn9584(m, d, o)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		y = o
		z = p
		A = 0
		goto a
	}
	goto m
n:
	v = o
	goto o
p:
	m.StepsLeft = b - 1
	Fn9526(m, d, v)
	a = m.M
	b = m.StepsLeft
	P = 1
	aA = m.G1
	if aA == P {
		y = v
		z = p
		A = P
		goto a
	}
	goto q
r:
	Q = d + 16
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aC&32 != 0 {
		goto F
	}
	j = Q
G:
	if 0 <= f {
		r = j
		s = p
		goto b
	}
	w = 0
	R = w - f
	if R == w {
		r = j
		s = w
		goto b
	}
	base.MemoryCopy(m, c+j, j+i, R)
	r = j
	s = w
	goto b
F:
	aD = *(*int32)(unsafe.Add(a, uint32(Q)))
	j = aD
	goto G
t:
	q = S
	goto u
v:
	T = aE
	goto w
x:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(l == 2) != 0 {
		goto H
	}
I:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(l == 3) != 0 {
		goto J
	}
K:
	goto y
H:
	m.StepsLeft = b - 1
	Fn9584(m, d, f)
	a = m.M
	b = m.StepsLeft
	aH = m.G1
	if aH == 1 {
		y = q
		z = x
		A = 2
		goto a
	}
	goto I
J:
	m.StepsLeft = b - 1
	Fn9526(m, d, i)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		y = q
		z = x
		A = 3
		goto a
	}
	goto K
z:
	U = d + 16
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aL&32 != 0 {
		goto L
	}
	D = U
M:
	if f <= c {
		goto c
	}
	V = f - c
	if V == 0 {
		goto c
	}
	base.MemoryFill(m, D+n, int32(0), V)
c:
	W = D
	X = i - c
	goto A
L:
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	D = aM
	goto M
B:
	if c != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	goto C
N:
	if t != 0 {
		goto P
	}
	Y = r
Q:
	base.MemoryCopy(m, r+s, Y, c)
	goto O
P:
	Y = t
	goto Q
}
func Fn1561(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, be, bf, bg, bh, bi, h, bj, bk, bl, bm, bn, bo, i, j, ar int32
	var ab, y, as, bp, bq, br, bs, bt, bu, bv, g, bw, at, ac, F, z int32
	var bx, au, G, by, bz, bA, bB, bC, H, bD, bE, bF, bG, e, k, A int32
	var av, bH, bI, bJ, bK, bL, bM, bN, ad, bO, l, bP, bQ, aw, ax, ay int32
	var I, J, bR, ae, az, bS, aA, bT, bU, bV, aB, bW, aC, K, L, bX int32
	var bY, af, bZ, aD, b0, b1, aE, aF, aG, aH, b2, b3, b4, b5, b6, b7 int32
	var N, b8, b9, ca, aI, cb, c, cc, O, cd, ce, cf, cg, ch, P, ci int32
	var cj, ck, cl, f, n, B, aJ, cm, cn, co, cp, cq, cr, cs, ag, ct int32
	var o, cu, cv, aK, aL, aM, Q, R, cw, ah, aN, cx, aO, cy, cz, cA int32
	var aP, cB, aQ, S, T, cC, cD, ai, cE, aR, cF, cG, aS, aT, aU, aV int32
	var cH, cI, cJ, cK, cL, cM, U, cN, cO, cP, aW, aX, cQ, d, cR, V int32
	var cS, cT, aj, C, W, cU, ak, al, cV, cW, am, cX, an, D, p, cY int32
	var cZ, c0, c1, c2, aY, X, E, c3, ao, c4, c5, c6, c7, c8, ap, c9 int32
	var da, db, q, Y, aZ, dc, dd, de, df, dg, dh, di, a0, dj, dk, Z int32
	var a1, dl, a2, dm, a3, dn, do, dp, a4, a5, a6, dq, dr, ds, dt, du int32
	var dv, dw, aq, dx, dy, dz, a7, dA, aa, dB, a8, a9, ba, dC, bb, bc int32
	var bd, dD, dE, dF, r, s, t, u, v, dG, dH, dI, dJ, dK, dL, w int32
	var dM, dN, dO int32
	var dP int64
	x = 0
	be = m.G1
	if be == 2 {
		goto k
	}
	i = l0
	j = l1
	ar = x
	ab = x
	y = x
	as = x
l:
	bp = m.G1
	if bp == 2 {
		goto m
	}
	g = x
n:
	bw = m.G1
	if bw == 0 {
		goto o
	}
	F = ar
	z = as
p:
	bx = m.G1
	au = 0
	if base.B2i32(bx == au)|base.B2i32(g == au) != 0 {
		goto q
	}
	c = ab
r:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	d = j
t:
	cR = m.G1
	if cR != 0 {
		goto u
	}
	V = base.B2i32(d == c)
v:
	cS = m.G1
	if cS == 0 {
		goto w
	}
	C = V
	W = y
x:
	cU = m.G1
	if cU == 0 {
		goto y
	}
	al = W
z:
	cV = m.G1
	if base.B2i32(cV == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
B:
	am = al
e:
	cX = m.G1
	if cX == 0 {
		goto C
	}
	D = C
	p = am
D:
	cY = m.G1
	if cY == 0 {
		goto E
	}
F:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
b:
	c1 = m.G1
	if c1 == 0 {
		goto H
	}
	X = d
	E = D
I:
	c3 = m.G1
	if base.B2i32(c3 == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
	aa = X
K:
	dB = m.G1
	if dB == 0 {
		goto L
	}
M:
	a8 = aa
	a9 = E
	ba = p
N:
	dC = m.G1
	if dC == 0 {
		goto O
	}
	bb = a8
	bc = a9
	bd = ba
P:
	dD = m.G1
	if base.B2i32(dD == 0)|base.B2i32(g == 5) != 0 {
		goto Q
	}
R:
	dF = m.G1
	if dF == 0 {
		goto S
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
	h = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bn = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = bj
	j = bo
	ar = bk
	ab = bl
	y = bm
	as = bn
	goto l
a:
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dH))) = v
	dI = m.G2
	dJ = m.G2
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dK + 4
	dL = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(w))) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = z
	dM = m.G2
	dN = m.G2
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dO + 24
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
	at = m.G0
	ac = at - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = j
	F = at
	z = ac
	goto p
q:
	G = 0
	by = m.G1
	if by == 2 {
		goto T
	}
	e = i
	k = 25743804
	A = G
	av = G
U:
	bH = m.G1
	if bH == 2 {
		goto V
	}
	ad = G
W:
	bO = m.G1
	if bO != 0 {
		goto X
	}
	l = base.B2i32(e == 0)
Y:
	bP = m.G1
	if bP == 0 {
		goto Z
	}
	ay = G
	I = A
	J = l
aa:
	bR = m.G1
	if bR == 0 {
		goto ab
	}
ac:
	bS = m.G1
	aA = 0
	if base.B2i32(bS == aA)|base.B2i32(ad == aA) != 0 {
		goto ad
	}
ae:
	bU = m.G1
	if bU == 0 {
		goto af
	}
ag:
	bV = m.G1
	if bV == 0 {
		goto ah
	}
	K = I
	L = J
c:
	bX = m.G1
	if bX == 0 {
		goto ai
	}
	af = k
aj:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(ad == 1) != 0 {
		goto ak
	}
al:
	b1 = m.G1
	if b1 == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cb = m.G1
	if cb == 1 {
		r = j
		s = F
		t = ab
		u = y
		v = 0
		goto a
	}
	c = aI
	goto r
T:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 16
	bC = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	bE = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(H)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(H)+12))
	e = bD
	k = bE
	A = bG
	av = bF
	goto U
g:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = aH
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 4
	b7 = m.G2
	N = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(N))) = e
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = aE
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = aG
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = aF
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 16
	aI = 0
	goto f
V:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	ad = bN
	goto W
X:
	l = av
	goto Y
Z:
	if l != 0 {
		K = A
		L = l
		goto c
	}
	if e&3 != 0 {
		K = A
		L = l
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bQ&31 != 12 {
		K = A
		L = l
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e+16)))
	ax = aw & -2
	ay = ax
	I = aw
	J = ax
	goto aa
ab:
	ae = ay
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == ae {
		goto ag
	}
	az = *(*int32)(unsafe.Add(a, uint32(ae+52)))
	if az != 0 {
		ae = az
		goto an
	}
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5088(m, J, k)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == 1 {
		aE = k
		aF = I
		aG = J
		aH = 0
		goto g
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	aB = e + 20
	if I&1 != 0 {
		goto ao
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = bW
ap:
	aI = aC
	goto f
ao:
	aC = aB
	goto ap
ai:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	af = bY
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn5089(m, e, af)
	a = m.M
	b = m.StepsLeft
	aD = 1
	b0 = m.G1
	if b0 == aD {
		aE = af
		aF = K
		aG = L
		aH = aD
		goto g
	}
	goto al
am:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	O = 0
	cd = m.G1
	if cd == 2 {
		goto aq
	}
	f = j
	n = 25743804
	B = O
	aJ = O
ar:
	cm = m.G1
	if cm == 2 {
		goto as
	}
	ag = O
at:
	ct = m.G1
	if ct != 0 {
		goto au
	}
	o = base.B2i32(f == 0)
av:
	cu = m.G1
	if cu == 0 {
		goto aw
	}
	aM = O
	Q = B
	R = o
ax:
	cw = m.G1
	if cw == 0 {
		goto ay
	}
az:
	cx = m.G1
	aO = 0
	if base.B2i32(cx == aO)|base.B2i32(ag == aO) != 0 {
		goto aA
	}
aB:
	cz = m.G1
	if cz == 0 {
		goto aC
	}
aD:
	cA = m.G1
	if cA == 0 {
		goto aE
	}
	S = Q
	T = R
d:
	cC = m.G1
	if cC == 0 {
		goto aF
	}
	ai = n
aG:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(ag == 1) != 0 {
		goto aH
	}
aI:
	cG = m.G1
	if cG == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aX = 1
	cQ = m.G1
	if cQ == aX {
		r = j
		s = F
		t = c
		u = y
		v = aX
		goto a
	}
	d = aW
	goto t
aq:
	ce = m.G2
	cf = m.G2
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = cg - 16
	ch = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ch)))
	ci = *(*int32)(unsafe.Add(a, uint32(P)))
	cj = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(P)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(P)+12))
	f = ci
	n = cj
	B = cl
	aJ = ck
	goto ar
i:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aV
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(U))) = f
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = aU
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = aT
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 16
	aW = 0
	goto h
as:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ag = cs
	goto at
au:
	o = aJ
	goto av
aw:
	if o != 0 {
		S = B
		T = o
		goto d
	}
	if f&3 != 0 {
		S = B
		T = o
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if cv&31 != 12 {
		S = B
		T = o
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f+16)))
	aL = aK & -2
	aM = aL
	Q = aK
	R = aL
	goto ax
ay:
	ah = aM
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == ah {
		goto aD
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	if aN != 0 {
		ah = aN
		goto aK
	}
	goto az
aA:
	m.StepsLeft = b - 1
	Fn5088(m, R, n)
	a = m.M
	b = m.StepsLeft
	cy = m.G1
	if cy == 1 {
		aS = n
		aT = Q
		aU = R
		aV = 0
		goto i
	}
	goto aB
aC:
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	aP = f + 20
	if Q&1 != 0 {
		goto aL
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = cB
aM:
	aW = aQ
	goto h
aL:
	aQ = aP
	goto aM
aF:
	cD = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = cD
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn5089(m, f, ai)
	a = m.M
	b = m.StepsLeft
	aR = 1
	cF = m.G1
	if cF == aR {
		aS = ai
		aT = S
		aU = T
		aV = aR
		goto i
	}
	goto aI
aJ:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	V = F
	goto v
w:
	if V != 0 {
		a8 = d
		a9 = V
		ba = y
		goto N
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cT
	aj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	C = aj
	W = base.B2i32(aj == 0)
	goto x
y:
	if W != 0 {
		am = W
		goto e
	}
	ak = C & 3
	if ak != 0 {
		am = ak
		goto e
	}
	al = ak
	goto z
A:
	m.StepsLeft = b - 1
	Fn5618(m, i, C)
	a = m.M
	b = m.StepsLeft
	cW = m.G1
	if cW == 1 {
		r = d
		s = C
		t = c
		u = al
		v = 2
		goto a
	}
	goto B
C:
	dP = *(*int64)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = an
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dP
	D = an
	p = base.B2i32(an == 0)
	goto D
E:
	if p != 0 {
		goto b
	}
	if D&3 != 0 {
		goto b
	}
	goto F
G:
	m.StepsLeft = b - 1
	Fn5618(m, i, D)
	a = m.M
	b = m.StepsLeft
	c0 = m.G1
	if c0 == 1 {
		r = d
		s = D
		t = c
		u = p
		v = 3
		goto a
	}
	goto b
H:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(c2)
	aY = 16
	X = d + aY
	E = c + aY
	goto I
J:
	ao = 0
	c4 = m.G1
	if c4 == 2 {
		goto aN
	}
	q = E
	Y = X
	aZ = ao
aO:
	dc = m.G1
	if dc == 2 {
		goto aP
	}
	a0 = ao
aQ:
	dj = m.G1
	if dj == 0 {
		goto aR
	}
	Z = aZ
	a1 = ao
aS:
	dl = m.G1
	if a1 != 0 {
		goto aT
	}
	a2 = 1
aU:
	if a2 != 0 {
		goto aV
	}
	a6 = Z
aW:
	dq = m.G1
	if dq == 0 {
		goto aX
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	dA = m.G1
	if dA == 1 {
		r = X
		s = E
		t = c
		u = p
		v = 4
		goto a
	}
	aa = a7
	goto K
aN:
	c5 = m.G2
	c6 = m.G2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c7 - 12
	c8 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(c8)))
	c9 = *(*int32)(unsafe.Add(a, uint32(ap)))
	da = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	db = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	q = c9
	Y = da
	aZ = db
	goto aO
aY:
	dr = m.G2
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	*(*int32)(unsafe.Add(a, uint32(ds))) = 0
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 4
	dw = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = q
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = Z
	dx = m.G2
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dx))) = dz + 12
	a7 = 0
	goto j
aP:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	a0 = di
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn8966(m, q, Y)
	a = m.M
	b = m.StepsLeft
	dk = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = 0
	a1 = dk
	goto aS
aT:
	a2 = dl
	goto aU
aV:
	dm = m.G1
	a3 = 0
	if base.B2i32(dm == a3)|base.B2i32(a0 == a3) != 0 {
		goto aZ
	}
a0:
	do = m.G1
	if do != 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn8966(m, q, Y)
	a = m.M
	b = m.StepsLeft
	dp = *(*int32)(unsafe.Add(a, uint32(q)))
	if dp != 0 {
		goto a2
	}
	a4 = -5
a3:
	a5 = a4
a4:
	a6 = a5
	goto aW
aZ:
	m.StepsLeft = b - 1
	Fn5769(m)
	a = m.M
	b = m.StepsLeft
	dn = m.G1
	if dn == 1 {
		goto aY
	}
	goto a0
a1:
	a5 = Z
	goto a4
a2:
	a4 = 0
	goto a3
aX:
	a7 = a6
	goto j
L:
	if aa != 0 {
		bb = aa
		bc = E
		bd = p
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = z + 12
	goto M
O:
	m.G0 = z + 16
	m.StepsLeft = b
	return i
Q:
	m.StepsLeft = b - 1
	Fn5599(m)
	a = m.M
	b = m.StepsLeft
	dE = m.G1
	if dE == 1 {
		r = bb
		s = bc
		t = c
		u = bd
		v = 5
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bz = Fn7445(m, x, ag)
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
	bP = Fn10846(m, f, 60, N, d)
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
	ca = Fn7445(m, A, am)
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
	cG = Fn7445(m, D, as)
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
	ax = *(*int32)(unsafe.Add(a, uint32(R&31<<2)+uint32(_consts[24])))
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
	de = Fn4186(m, L, W, W)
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
	Fn5048(m, Y, 25246020, 0)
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
func Fn2074(m *base.Module, l0 int32) int32 {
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
	if B == 27706196 {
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
	Fn5088(m, d, 27706196)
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
	bq = Fn7614(m, e)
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
	bW = *(*int32)(unsafe.Add(a, _consts[25]))
	H = bW
	goto ax
ay:
	m.StepsLeft = b - 1
	bY = Fn5614(m, H, 8, 40)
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
	Fn5618(m, c, f)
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
	cg = Fn7614(m, c)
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
	Fn5089(m, c, 25167228)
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
	Fn5048(m, U, 25186454, 0)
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
func Fn2115(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, as, at, au, av, aw, q, ax, ay, az, aA, aB, c, T, r, U int32
	var s, aC, aD, aE, aF, aG, aH, aI, e, aJ, aK, V, g, t, aL, aM int32
	var W, X, u, H, d, aN, C, I, J, aO, Y, aP, aQ, D, aR, Z int32
	var K, aa, v, f, aS, aT, ab, aU, w, aV, ac, x, ad, aW, ae, aX int32
	var af, aY, aZ, a0, a1, a2, ag, a3, a4, E, ah, a5, a6, a7, a8, a9 int32
	var ba, bb, ai, bc, bd, F, be, aj, L, bf, bg, h, bh, ak, bi, al int32
	var bj, bk, bl, bm, bn, bo, am, bp, bq, br, an, bs, ao, N, bt, i int32
	var y, z, A, bu, bv, bw, ap, O, P, Q, bx, by, G, bz, bA, bB int32
	var R, aq, S, ar, bC, bD, bE, j, k, l, n, o, bF, bG, bH, bI int32
	var bJ, bK, B, bL, bM, bN int32
	p = 0
	as = m.G1
	if as == 2 {
		goto d
	}
	c = l0
	T = p
	r = p
	U = p
	s = p
e:
	aC = m.G1
	if aC == 2 {
		goto f
	}
	e = p
g:
	aJ = m.G1
	if aJ == 0 {
		goto h
	}
	g = T
	t = U
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	u = g
	H = r
	d = s
k:
	aN = m.G1
	if aN == 0 {
		goto l
	}
	J = H
m:
	aO = m.G1
	Y = 0
	if base.B2i32(aO == Y)|base.B2i32(e == Y) != 0 {
		goto n
	}
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	D = J
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	v = c
	f = u
s:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	w = D
u:
	aV = m.G1
	if aV != 0 {
		goto v
	}
	if w < 0 {
		R = v
		aq = f
		S = w
		ar = d
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)+12))
	x = ac
	ad = base.B2i32(1073741823 < uint32(ac))
x:
	aW = m.G1
	if ad|aW == 0 {
		goto y
	}
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	ao = x
A:
	N = ao
B:
	bt = m.G1
	if bt == 0 {
		goto C
	}
	i = N
	y = f
	z = w
	A = d
b:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
E:
	bw = m.G1
	if bw == 0 {
		goto F
	}
	ap = i
	O = y
	P = z
	Q = A
G:
	bx = m.G1
	if bx == 0 {
		goto H
	}
	G = ap
I:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bB = m.G1
	if bB == 0 {
		goto L
	}
	R = G
	aq = O
	S = P
	ar = Q
w:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(e == 5) != 0 {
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
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+12))
	az = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = ax
	T = aB
	r = aA
	U = ay
	s = az
	goto e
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
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
	m.StepsLeft = b
	return 0
f:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	e = aI
	goto g
h:
	aK = m.G0
	V = aK - 16
	m.G0 = V
	g = base.B2i32(c == 0)
	t = V
	goto i
j:
	if g != 0 {
		i = c
		y = g
		z = r
		A = s
		goto b
	}
	if c&3 != 0 {
		i = c
		y = g
		z = r
		A = s
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM&31 != 12 {
		i = c
		y = g
		z = r
		A = s
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = W & -2
	u = X
	H = X
	d = W
	goto k
l:
	C = H
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 27706260 {
		D = C
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(C)+52))
	if I != 0 {
		C = I
		goto P
	}
	J = I
	goto m
n:
	m.StepsLeft = b - 1
	Fn5088(m, u, 27706260)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		j = c
		k = u
		l = J
		n = d
		o = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Z = c + 20
	if d&1 == 0 {
		goto Q
	}
	aa = Z
R:
	v = aa
	f = t + 12
	goto s
Q:
	K = *(*int32)(unsafe.Add(a, uint32(Z)))
	if K == 0 {
		ap = K
		O = u
		P = D
		Q = d
		goto G
	}
	aa = K
	goto R
t:
	m.StepsLeft = b - 1
	aT = Fn2090(m, v, f)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aU = m.G1
	if aU == ab {
		j = v
		k = f
		l = D
		n = d
		o = ab
		goto a
	}
	w = aT
	goto u
v:
	x = v
	ad = f
	goto x
y:
	ae = 1
	N = x<<(uint(ae)%32) | ae
	goto B
z:
	af = 0
	aY = m.G1
	if aY == 2 {
		goto S
	}
	E = x
	ah = af
T:
	a5 = m.G1
	if a5 == 2 {
		goto U
	}
	ai = af
V:
	bc = m.G1
	if bc == 0 {
		goto W
	}
	F = ah
X:
	be = m.G1
	aj = 0
	if base.B2i32(be == aj)|base.B2i32(ai == aj) != 0 {
		goto Y
	}
	h = F
Z:
	bh = m.G1
	if bh == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bs = m.G1
	if bs == 1 {
		j = x
		k = f
		l = w
		n = d
		o = 2
		goto a
	}
	ao = an
	goto A
S:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	E = a3
	ah = a4
	goto T
ab:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(am))) = E
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = F
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	an = 0
	goto c
U:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ai = bb
	goto V
W:
	bd = *(*int32)(unsafe.Add(a, _consts[16]))
	F = bd
	goto X
Y:
	L = 1
	m.StepsLeft = b - 1
	bf = Fn4186(m, F, L, L)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == L {
		goto ab
	}
	h = bf
	goto Z
aa:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if ak&16384 != 0 {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = E
	al = 1
ad:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = al
	an = h
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(h))) = ak&-16744449 | 32768
	al = E
	goto ad
C:
	m.G0 = t + 16
	m.StepsLeft = b
	return N
D:
	m.StepsLeft = b - 1
	Fn5089(m, i, 25217687)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		j = i
		k = y
		l = z
		n = A
		o = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	by = *(*int32)(unsafe.Add(a, _consts[7]))
	G = by
	goto I
J:
	m.StepsLeft = b - 1
	Fn5048(m, G, 25186637, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		j = G
		k = O
		l = P
		n = Q
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn2124(m, R, S)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		j = R
		k = aq
		l = S
		n = ar
		o = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2116(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, as, at, au, av, aw, q, ax, ay, az, aA, aB, c, T, r, U int32
	var s, aC, aD, aE, aF, aG, aH, aI, e, aJ, aK, V, g, t, aL, aM int32
	var W, X, u, H, d, aN, C, I, J, aO, Y, aP, aQ, D, aR, Z int32
	var K, aa, v, f, aS, aT, ab, aU, w, aV, ac, x, ad, aW, ae, aX int32
	var af, aY, aZ, a0, a1, a2, ag, a3, a4, E, ah, a5, a6, a7, a8, a9 int32
	var ba, bb, ai, bc, bd, F, be, aj, L, bf, bg, h, bh, ak, bi, al int32
	var bj, bk, bl, bm, bn, bo, am, bp, bq, br, an, bs, ao, N, bt, i int32
	var y, z, A, bu, bv, bw, ap, O, P, Q, bx, by, G, bz, bA, bB int32
	var R, aq, S, ar, bC, bD, bE, j, k, l, n, o, bF, bG, bH, bI int32
	var bJ, bK, B, bL, bM, bN int32
	p = 0
	as = m.G1
	if as == 2 {
		goto d
	}
	c = l0
	T = p
	r = p
	U = p
	s = p
e:
	aC = m.G1
	if aC == 2 {
		goto f
	}
	e = p
g:
	aJ = m.G1
	if aJ == 0 {
		goto h
	}
	g = T
	t = U
i:
	aL = m.G1
	if aL == 0 {
		goto j
	}
	u = g
	H = r
	d = s
k:
	aN = m.G1
	if aN == 0 {
		goto l
	}
	J = H
m:
	aO = m.G1
	Y = 0
	if base.B2i32(aO == Y)|base.B2i32(e == Y) != 0 {
		goto n
	}
o:
	aQ = m.G1
	if aQ == 0 {
		goto p
	}
	D = J
q:
	aR = m.G1
	if aR == 0 {
		goto r
	}
	v = c
	f = u
s:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
	w = D
u:
	aV = m.G1
	if aV != 0 {
		goto v
	}
	if w < 0 {
		R = v
		aq = f
		S = w
		ar = d
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(t)+12))
	x = ac
	ad = base.B2i32(1073741823 < uint32(ac))
x:
	aW = m.G1
	if ad|aW == 0 {
		goto y
	}
	aX = m.G1
	if base.B2i32(aX == 0)|base.B2i32(e == 2) != 0 {
		goto z
	}
	ao = x
A:
	N = ao
B:
	bt = m.G1
	if bt == 0 {
		goto C
	}
	i = N
	y = f
	z = w
	A = d
b:
	bu = m.G1
	if base.B2i32(bu == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
E:
	bw = m.G1
	if bw == 0 {
		goto F
	}
	ap = i
	O = y
	P = z
	Q = A
G:
	bx = m.G1
	if bx == 0 {
		goto H
	}
	G = ap
I:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(e == 4) != 0 {
		goto J
	}
K:
	bB = m.G1
	if bB == 0 {
		goto L
	}
	R = G
	aq = O
	S = P
	ar = Q
w:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(e == 5) != 0 {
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
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 20
	aw = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(aw)))
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	ay = *(*int32)(unsafe.Add(a, uint32(q)+12))
	az = *(*int32)(unsafe.Add(a, uint32(q)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	c = ax
	T = aB
	r = aA
	U = ay
	s = az
	goto e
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
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = n
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 20
	m.StepsLeft = b
	return 0
f:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 4
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	e = aI
	goto g
h:
	aK = m.G0
	V = aK - 16
	m.G0 = V
	g = base.B2i32(c == 0)
	t = V
	goto i
j:
	if g != 0 {
		i = c
		y = g
		z = r
		A = s
		goto b
	}
	if c&3 != 0 {
		i = c
		y = g
		z = r
		A = s
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM&31 != 12 {
		i = c
		y = g
		z = r
		A = s
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = W & -2
	u = X
	H = X
	d = W
	goto k
l:
	C = H
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 27706260 {
		D = C
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(C)+52))
	if I != 0 {
		C = I
		goto P
	}
	J = I
	goto m
n:
	m.StepsLeft = b - 1
	Fn5088(m, u, 27706260)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		j = c
		k = u
		l = J
		n = d
		o = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Z = c + 20
	if d&1 == 0 {
		goto Q
	}
	aa = Z
R:
	v = aa
	f = t + 12
	goto s
Q:
	K = *(*int32)(unsafe.Add(a, uint32(Z)))
	if K == 0 {
		ap = K
		O = u
		P = D
		Q = d
		goto G
	}
	aa = K
	goto R
t:
	m.StepsLeft = b - 1
	aT = Fn2092(m, v, f)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aU = m.G1
	if aU == ab {
		j = v
		k = f
		l = D
		n = d
		o = ab
		goto a
	}
	w = aT
	goto u
v:
	x = v
	ad = f
	goto x
y:
	ae = 1
	N = x<<(uint(ae)%32) | ae
	goto B
z:
	af = 0
	aY = m.G1
	if aY == 2 {
		goto S
	}
	E = x
	ah = af
T:
	a5 = m.G1
	if a5 == 2 {
		goto U
	}
	ai = af
V:
	bc = m.G1
	if bc == 0 {
		goto W
	}
	F = ah
X:
	be = m.G1
	aj = 0
	if base.B2i32(be == aj)|base.B2i32(ai == aj) != 0 {
		goto Y
	}
	h = F
Z:
	bh = m.G1
	if bh == 0 {
		goto aa
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bs = m.G1
	if bs == 1 {
		j = x
		k = f
		l = w
		n = d
		o = 2
		goto a
	}
	ao = an
	goto A
S:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 8
	a2 = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(a2)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	a4 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	E = a3
	ah = a4
	goto T
ab:
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = 0
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn + 4
	bo = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(am))) = E
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = F
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br + 8
	an = 0
	goto c
U:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 4
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ai = bb
	goto V
W:
	bd = *(*int32)(unsafe.Add(a, _consts[16]))
	F = bd
	goto X
Y:
	L = 1
	m.StepsLeft = b - 1
	bf = Fn4186(m, F, L, L)
	a = m.M
	b = m.StepsLeft
	bg = m.G1
	if bg == L {
		goto ab
	}
	h = bf
	goto Z
aa:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if ak&16384 != 0 {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = E
	al = 1
ad:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = al
	an = h
	goto c
ac:
	*(*int32)(unsafe.Add(a, uint32(h))) = ak&-16744449 | 32768
	al = E
	goto ad
C:
	m.G0 = t + 16
	m.StepsLeft = b
	return N
D:
	m.StepsLeft = b - 1
	Fn5089(m, i, 25217687)
	a = m.M
	b = m.StepsLeft
	bv = m.G1
	if bv == 1 {
		j = i
		k = y
		l = z
		n = A
		o = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	by = *(*int32)(unsafe.Add(a, _consts[7]))
	G = by
	goto I
J:
	m.StepsLeft = b - 1
	Fn5048(m, G, 25186637, 0)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		j = G
		k = O
		l = P
		n = Q
		o = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn2124(m, R, S)
	a = m.M
	b = m.StepsLeft
	bD = m.G1
	if bD == 1 {
		j = R
		k = aq
		l = S
		n = ar
		o = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2125(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, aj, ak, al, am, an, w, ao, ap, aq, ar, c, S, o, p, as int32
	var at, au, av, aw, ax, ay, f, az, l, aA, aB, T, U, x, H, d int32
	var aC, y, I, J, aD, V, aE, aF, z, aG, W, X, A, Y, Z, aa int32
	var e, K, aH, aI, ab, aJ, B, aK, aL, C, ac, ad, D, aM, aN, q int32
	var aO, aP, aQ, aR, aS, aT, r, aU, ae, af, L, E, aV, n, s, t int32
	var u, aW, aX, aY, ag, N, O, P, aZ, a0, F, a1, a2, a3, Q, ah int32
	var R, ai, a4, a5, a6, g, h, i, j, k, a7, a8, a9, ba, bb, bc int32
	var G, bd, be, bf int32
	_ = aP
	v = 0
	aj = m.G1
	if aj == 2 {
		goto c
	}
	c = l0
	S = v
	o = v
	p = v
d:
	as = m.G1
	if as == 2 {
		goto e
	}
	f = v
f:
	az = m.G1
	if az != 0 {
		goto g
	}
	l = base.B2i32(c == 0)
h:
	aA = m.G1
	if aA == 0 {
		goto i
	}
	x = l
	H = o
	d = p
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	J = H
l:
	aD = m.G1
	V = 0
	if base.B2i32(aD == V)|base.B2i32(f == V) != 0 {
		goto m
	}
n:
	aF = m.G1
	if aF == 0 {
		goto o
	}
	z = J
p:
	aG = m.G1
	if aG == 0 {
		goto q
	}
	e = c
	K = x
r:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	B = z
t:
	aK = m.G1
	aL = m.G1
	if aL != 0 {
		goto u
	}
	C = base.B2i32(B < 0)
v:
	if C != 0 {
		goto w
	}
	ac = 1
x:
	if ac != 0 {
		goto y
	}
	L = C
	E = B
z:
	aV = m.G1
	if aV == 0 {
		goto A
	}
	n = e
	s = L
	t = E
	u = d
b:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 4) != 0 {
		goto B
	}
C:
	aY = m.G1
	if aY == 0 {
		goto D
	}
	ag = n
	N = s
	O = t
	P = u
E:
	aZ = m.G1
	if aZ == 0 {
		goto F
	}
	F = ag
G:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 5) != 0 {
		goto H
	}
I:
	a3 = m.G1
	if a3 == 0 {
		goto J
	}
	Q = F
	ah = N
	R = O
	ai = P
K:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(f == 6) != 0 {
		goto L
	}
M:
	a6 = m.G1
	if a6 == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 16
	an = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(an)))
	ao = *(*int32)(unsafe.Add(a, uint32(w)))
	ap = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(w)+4))
	c = ao
	S = ar
	o = aq
	p = ap
	goto d
a:
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = k
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 4
	bc = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(G))) = g
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = j
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 16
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
	f = ay
	goto f
g:
	l = S
	goto h
i:
	if l != 0 {
		n = c
		s = l
		t = o
		u = p
		goto b
	}
	if c&3 != 0 {
		n = c
		s = l
		t = o
		u = p
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if aB&31 != 12 {
		n = c
		s = l
		t = o
		u = p
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+16))
	U = T & -2
	x = U
	H = U
	d = T
	goto j
k:
	y = H
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 27706260 {
		z = y
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if I != 0 {
		y = I
		goto O
	}
	J = I
	goto l
m:
	m.StepsLeft = b - 1
	Fn5088(m, x, 27706260)
	a = m.M
	b = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		g = c
		h = x
		i = J
		j = d
		k = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	W = c + 20
	X = d & 1
	if X == 0 {
		goto P
	}
	Z = W
	aa = X
Q:
	e = Z
	K = aa
	goto r
P:
	A = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = base.B2i32(A == 0)
	if A == 0 {
		ag = A
		N = Y
		O = z
		P = d
		goto E
	}
	Z = A
	aa = Y
	goto Q
s:
	m.StepsLeft = b - 1
	aI = Fn2093(m, e, 0)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aJ = m.G1
	if aJ == ab {
		g = e
		h = K
		i = z
		j = d
		k = ab
		goto a
	}
	B = aI
	goto t
u:
	C = K
	goto v
w:
	ac = aK
	goto x
y:
	ad = C
	D = B
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = m.G1
	if aM == 0 {
		goto S
	}
	q = ad
T:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(f == 2) != 0 {
		goto U
	}
V:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(f == 3) != 0 {
		goto W
	}
	r = D
X:
	aU = m.G1
	if aU == 0 {
		goto Y
	}
	af = q
Z:
	L = af
	E = r
	goto z
S:
	aN = *(*int32)(unsafe.Add(a, uint32(e)+356))
	q = aN
	goto T
U:
	m.StepsLeft = b - 1
	aP = Fn11045(m, q)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		g = e
		h = q
		i = D
		j = d
		k = 2
		goto a
	}
	goto V
W:
	m.StepsLeft = b - 1
	aS = Fn2093(m, e, 0)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		g = e
		h = q
		i = D
		j = d
		k = 3
		goto a
	}
	r = aS
	goto X
Y:
	ae = base.B2i32(0 <= r)
	if 0 <= r {
		ad = ae
		D = r
		goto R
	}
	af = ae
	goto Z
A:
	if E != -1 {
		Q = e
		ah = L
		R = E
		ai = d
		goto K
	}
	m.StepsLeft = b
	return 2
B:
	m.StepsLeft = b - 1
	Fn5089(m, n, 25217687)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		g = n
		h = s
		i = t
		j = u
		k = 4
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
F:
	a0 = *(*int32)(unsafe.Add(a, _consts[7]))
	F = a0
	goto G
H:
	m.StepsLeft = b - 1
	Fn5048(m, F, 25186637, 0)
	a = m.M
	b = m.StepsLeft
	a2 = m.G1
	if a2 == 1 {
		g = F
		h = N
		i = O
		j = P
		k = 5
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	Fn2124(m, Q, R)
	a = m.M
	b = m.StepsLeft
	a5 = m.G1
	if a5 == 1 {
		g = Q
		h = ah
		i = R
		j = ai
		k = 6
		goto a
	}
	goto M
N:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2241(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, az, aA, aB, aC, aD, x, aE, aF, aG, aH, c, p, Y, q, aI int32
	var aJ, aK, aL, aM, aN, aO, d, aP, l, aQ, aR, Z, aa, L, e, f int32
	var aS, y, N, O, aT, ab, aU, aV, r, aW, ac, aX, n, aY, aZ, a0 int32
	var z, a1, ad, a2, a3, a4, a5, a6, a7, a8, ae, a9, ba, bb, bc, bd int32
	var be, bf, af, bg, bh, A, bi, ag, bj, bk, P, bl, bm, bn, bo, bp int32
	var bq, ah, br, bs, bt, bu, bv, ai, aj, bw, s, bx, by, B, bz, bA int32
	var bB, ak, bC, o, t, u, v, bD, bE, bF, Q, C, D, E, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, F, bO, bP, bQ, bR, bS, bT, bU, R, bV int32
	var al, bW, bX, G, bY, bZ, am, b0, an, b1, ao, ap, b2, b3, b4, b5 int32
	var b6, aq, b7, b8, b9, ca, cb, ar, cc, H, cd, ce, cf, S, T, U int32
	var V, cg, ch, ci, cj, ck, cl, cm, cn, I, co, cp, cq, cr, cs, ct int32
	var cu, W, cv, as, cw, cx, J, cy, cz, at, cA, au, cB, av, aw, cC int32
	var cD, cE, cF, cG, ax, cH, cI, cJ, cK, cL, ay, cM, X, cN, cO, cP int32
	var g, h, i, j, k, cQ, cR, cS, cT, cU, cV, K, cW, cX, cY int32
	w = 0
	az = m.G1
	if az == 2 {
		goto h
	}
	c = l0
	p = w
	Y = w
	q = w
i:
	aI = m.G1
	if aI == 2 {
		goto j
	}
	d = w
k:
	aP = m.G1
	if aP != 0 {
		goto l
	}
	l = base.B2i32(c == 0)
m:
	aQ = m.G1
	if aQ == 0 {
		goto n
	}
	L = p
	e = l
	f = q
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	O = L
q:
	aT = m.G1
	ab = 0
	if base.B2i32(aT == ab)|base.B2i32(d == ab) != 0 {
		goto r
	}
s:
	aV = m.G1
	if aV == 0 {
		goto t
	}
	r = O
u:
	aW = m.G1
	if aW == 0 {
		goto v
	}
	z = c
w:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	s = r
y:
	bx = m.G1
	if bx == 0 {
		goto z
	}
	B = z
A:
	bz = m.G1
	if base.B2i32(bz == 0)|base.B2i32(d == 2) != 0 {
		goto B
	}
	ak = B
C:
	bC = m.G1
	if bC == 0 {
		goto D
	}
	o = ak
	t = s
	u = e
	v = f
b:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(d == 3) != 0 {
		goto E
	}
F:
	bF = m.G1
	if bF == 0 {
		goto G
	}
	Q = o
	C = t
	D = u
	E = v
H:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(d == 4) != 0 {
		goto I
	}
	H = Q
J:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(d == 5) != 0 {
		goto K
	}
L:
	cf = m.G1
	if cf == 0 {
		goto M
	}
	S = H
	T = C
	U = D
	V = E
N:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(d == 6) != 0 {
		goto O
	}
	X = S
P:
	cN = m.G1
	if base.B2i32(cN == 0)|base.B2i32(d == 7) != 0 {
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
h:
	aA = m.G2
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aC - 16
	aD = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(aD)))
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(x)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	c = aE
	p = aH
	Y = aF
	q = aG
	goto i
a:
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cR))) = k
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU + 4
	cV = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = j
	cW = m.G2
	cX = m.G2
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = cY + 16
	m.StepsLeft = b
	return 0
j:
	aJ = m.G2
	aK = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aL - 4
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	d = aO
	goto k
l:
	l = Y
	goto m
n:
	if l != 0 {
		o = c
		t = p
		u = l
		v = q
		goto b
	}
	if c&3 != 0 {
		o = c
		t = p
		u = l
		v = q
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR&31 != 12 {
		o = c
		t = p
		u = l
		v = q
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aa = Z & -2
	L = aa
	e = aa
	f = Z
	goto o
p:
	y = L
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == 27706520 {
		r = y
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if N != 0 {
		y = N
		goto T
	}
	O = N
	goto q
r:
	m.StepsLeft = b - 1
	Fn5088(m, e, 27706520)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		g = c
		h = O
		i = e
		j = f
		k = 0
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	ac = c + 20
	if f&1 == 0 {
		goto U
	}
	n = ac
V:
	aY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+52)))
	if aZ&2 != 0 {
		Q = n
		C = r
		D = e
		E = f
		goto H
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a0 == 0 {
		S = n
		T = r
		U = e
		V = f
		goto N
	}
	z = n
	goto w
U:
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	n = aX
	goto V
x:
	ad = 0
	a2 = m.G1
	if a2 == 2 {
		goto W
	}
	ae = ad
X:
	a9 = m.G1
	if a9 == 2 {
		goto Y
	}
	af = ad
Z:
	bg = m.G1
	if bg == 0 {
		goto aa
	}
	A = ae
ab:
	bi = m.G1
	ag = 0
	if base.B2i32(bi == ag)|base.B2i32(af == ag) != 0 {
		goto ac
	}
	P = A
ad:
	bl = m.G1
	if bl == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = 1
	bw = m.G1
	if bw == aj {
		g = z
		h = r
		i = e
		j = f
		k = aj
		goto a
	}
	s = ai
	goto y
W:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	ae = a8
	goto X
af:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	ah = 4
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + ah
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = A
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + ah
	ai = 0
	goto c
Y:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	af = bf
	goto Z
aa:
	bh = *(*int32)(unsafe.Add(a, _consts[25]))
	A = bh
	goto ab
ac:
	m.StepsLeft = b - 1
	bj = Fn5614(m, A, 8, 40)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == 1 {
		goto af
	}
	P = bj
	goto ad
ae:
	*(*int64)(unsafe.Add(a, uint32(P+12))) = 2
	ai = P
	goto c
z:
	by = *(*int32)(unsafe.Add(a, uint32(z)))
	B = by
	goto A
B:
	m.StepsLeft = b - 1
	bA = Fn2245(m, s, B)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		g = B
		h = s
		i = e
		j = f
		k = 2
		goto a
	}
	ak = bA
	goto C
D:
	m.StepsLeft = b
	return s
E:
	m.StepsLeft = b - 1
	Fn5089(m, o, 25181723)
	a = m.M
	b = m.StepsLeft
	bE = m.G1
	if bE == 1 {
		g = o
		h = t
		i = u
		j = v
		k = 3
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	bH = m.G1
	if bH == 2 {
		goto ag
	}
	F = 25228972
ah:
	bO = m.G1
	if bO == 2 {
		goto ai
	}
	R = 0
aj:
	bV = m.G1
	al = 0
	if base.B2i32(bV == al)|base.B2i32(R == al) != 0 {
		goto ak
	}
	G = F
al:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(R == 1) != 0 {
		goto am
	}
	an = G
an:
	b1 = m.G1
	if b1 == 0 {
		goto ao
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cc = m.G1
	if cc == 1 {
		g = Q
		h = C
		i = D
		j = E
		k = 4
		goto a
	}
	H = ar
	goto J
ag:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	F = bN
	goto ah
e:
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ap
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	aq = 4
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + aq
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ao
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb + aq
	ar = 0
	goto d
ai:
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR - 4
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	R = bU
	goto aj
ak:
	m.StepsLeft = b - 1
	bW = Fn9511(m, F)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		ao = F
		ap = 0
		goto e
	}
	G = bW
	goto al
am:
	m.StepsLeft = b - 1
	bZ = Fn10578(m, G)
	a = m.M
	b = m.StepsLeft
	am = 1
	b0 = m.G1
	if b0 == am {
		ao = G
		ap = am
		goto e
	}
	an = bZ
	goto an
ao:
	ar = an
	goto d
K:
	m.StepsLeft = b - 1
	Fn5048(m, H, 25263551, 0)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		g = H
		h = C
		i = D
		j = E
		k = 5
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	ch = m.G1
	if ch == 2 {
		goto ap
	}
	I = 25228972
aq:
	co = m.G1
	if co == 2 {
		goto ar
	}
	W = 0
as:
	cv = m.G1
	as = 0
	if base.B2i32(cv == as)|base.B2i32(W == as) != 0 {
		goto at
	}
	J = I
au:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(W == 1) != 0 {
		goto av
	}
	au = J
aw:
	cB = m.G1
	if cB == 0 {
		goto ax
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	cM = m.G1
	if cM == 1 {
		g = S
		h = T
		i = U
		j = V
		k = 6
		goto a
	}
	X = ay
	goto P
ap:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 4
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	I = cn
	goto aq
g:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aw
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	ax = 4
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + ax
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = av
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + ax
	ay = 0
	goto f
ar:
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr - 4
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	W = cu
	goto as
at:
	m.StepsLeft = b - 1
	cw = Fn9511(m, I)
	a = m.M
	b = m.StepsLeft
	cx = m.G1
	if cx == 1 {
		av = I
		aw = 0
		goto g
	}
	J = cw
	goto au
av:
	m.StepsLeft = b - 1
	cz = Fn10578(m, J)
	a = m.M
	b = m.StepsLeft
	at = 1
	cA = m.G1
	if cA == at {
		av = J
		aw = at
		goto g
	}
	au = cz
	goto aw
ax:
	ay = au
	goto f
Q:
	m.StepsLeft = b - 1
	Fn5048(m, X, 25180777, 0)
	a = m.M
	b = m.StepsLeft
	cO = m.G1
	if cO == 1 {
		g = X
		h = T
		i = U
		j = V
		k = 7
		goto a
	}
	goto R
S:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, W, X, Y, Z, aa, e, ab, ac, ad, ae, af, ag, ah, b, d int32
	var j, x, H, I, y, ai, aj, ak, al, am, an, ao, g, ap, aq, J int32
	var k, z, ar, K, as, A, l, at, au, L, B, av, aw, N, C, ax int32
	var h, i, ay, az, O, P, D, aA, Q, aB, aC, R, aD, n, aE, aF int32
	var o, aG, S, aH, aI, aJ, p, aK, aL, T, E, aM, aN, aO, aP, F int32
	var aQ, U, G, aR, V, aS, aT, aU, q, r, s, t, u, v, aV, aW int32
	var aX, aY, aZ, a0, f, a1, a2, a3 int32
	_ = aS
	w = 0
	W = m.G1
	if W == 2 {
		goto d
	}
	b = l0
	d = l1
	j = l2
	x = l3
	H = w
	I = w
	y = w
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	g = w
g:
	ap = m.G1
	if ap == 0 {
		goto h
	}
	k = H
	z = I
i:
	ar = m.G1
	if ar == 0 {
		goto j
	}
	A = k
	l = y
k:
	at = m.G1
	if at|l != 0 {
		goto l
	}
	C = 0
m:
	ax = m.G1
	if ax == 0 {
		goto n
	}
o:
	h = C
	i = l
c:
	ay = m.G1
	if ay == 0 {
		goto p
	}
q:
	az = m.G1
	if az|d == 0 {
		goto r
	}
	D = j
s:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
u:
	aC = m.G1
	if aC == 0 {
		goto a
	}
	R = D
v:
	aD = m.G1
	if aD == 0 {
		goto w
	}
	n = R
x:
	aE = m.G1
	if aE == 0 {
		goto y
	}
	o = d
z:
	aG = m.G1
	if o != 0 {
		goto A
	}
	S = 1
B:
	if S != 0 {
		goto C
	}
	E = o
D:
	aM = m.G1
	if aM == 0 {
		goto E
	}
F:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 3) != 0 {
		goto G
	}
	F = E
H:
	aQ = m.G1
	if aQ == 0 {
		goto I
	}
	G = b
J:
	aR = m.G1
	if base.B2i32(aR == 0)|base.B2i32(g == 4) != 0 {
		goto K
	}
a:
	aU = m.G1
	if aU == 0 {
		goto L
	}
M:
	m.StepsLeft = c
	return
d:
	X = m.G2
	Y = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Z - 28
	aa = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = ab
	d = ah
	j = ac
	x = ad
	H = ae
	I = af
	y = ag
	goto e
b:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = v
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = u
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 28
	m.StepsLeft = c
	return
f:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	g = ao
	goto g
h:
	aq = m.G0
	J = aq - 16
	m.G0 = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	k = base.B2i32(d == 3082)
	z = J
	goto i
j:
	if k != 0 {
		h = k
		i = y
		goto c
	}
	if d&251 != 10 {
		h = k
		i = y
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	as = *(*int32)(unsafe.Add(a, uint32(K)+68))
	A = K
	l = as
	goto k
l:
	au = m.G1
	L = 0
	if base.B2i32(au == L)|base.B2i32(g == L) != 0 {
		goto N
	}
	N = A
O:
	C = N
	goto m
N:
	B = 0
	m.StepsLeft = c - 1
	av = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, A, B, B)
	a = m.M
	c = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		q = b
		r = d
		s = j
		t = A
		u = l
		v = B
		goto b
	}
	N = av
	goto O
n:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto o
p:
	if j != 0 {
		n = j
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	goto q
r:
	O = *(*int32)(unsafe.Add(a, uint32(b)+312))
	P = base.B2i32(O == 0)
	if O == 0 {
		R = P
		goto v
	}
	D = P
	goto s
t:
	m.StepsLeft = c - 1
	Fn2331(m, b, d)
	a = m.M
	c = m.StepsLeft
	Q = 1
	aB = m.G1
	if aB == Q {
		q = b
		r = d
		s = D
		t = h
		u = i
		v = Q
		goto b
	}
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = -1
	goto a
y:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+312))
	o = aF
	goto z
A:
	S = aG
	goto B
C:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(g == 2) != 0 {
		goto P
	}
	p = o
Q:
	aK = m.G1
	if aK == 0 {
		goto R
	}
	T = p
S:
	E = T
	goto D
P:
	m.StepsLeft = c - 1
	aI = Fn2340(m, b)
	a = m.M
	c = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		q = b
		r = o
		s = n
		t = h
		u = i
		v = 2
		goto b
	}
	p = aI
	goto Q
R:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = p
	aL = base.B2i32(p == 0)
	if p == 0 {
		goto a
	}
	T = aL
	goto S
E:
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = x
	goto F
G:
	m.StepsLeft = c - 1
	aO = Fn2341(m, b, n, x)
	a = m.M
	c = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		q = b
		r = E
		s = n
		t = h
		u = i
		v = 3
		goto b
	}
	F = aO
	goto H
I:
	U = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if U == 0 {
		goto a
	}
	G = U
	goto J
K:
	V = 1
	m.StepsLeft = c - 1
	aS = Fn2327(m, G, F, -1, V, 1431)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == V {
		q = G
		r = F
		s = n
		t = h
		u = i
		v = 4
		goto b
	}
	goto a
L:
	m.G0 = z + 16
	goto M
}
func Fn2341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2268(m, A, o, p)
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
	ba = Fn2279(m, k, y)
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
	be = Fn2263(m, y)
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
	Fn2275(m, d)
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
	Fn2323(m, L, 25167726, 0)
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
func Fn2433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25337530
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 88161
	*(*int32)(unsafe.Add(a, uint32(f))) = 25227875
	q = 11
	goto l
m:
	m.StepsLeft = c - 1
	Fn2248(m, 11, 25303109, f)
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
	aq = Fn2324(m, b, r, 0)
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
	av = Fn2505(m, l, n, d, t, 0)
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
	Fn2396(m, b)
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
func Fn2574(m *base.Module, l0 int32, l1 int32) int32 {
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
	av = *(*int32)(unsafe.Add(a, _consts[26]))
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
	ay = Fn2259(m)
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
	aD = Fn2340(m, 0)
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
	Q = 27709088
S:
	B = Q
	goto t
R:
	Q = g
	goto S
u:
	R = 2
	m.StepsLeft = b - 1
	aI = Fn2327(m, d, B, -1, R, 0)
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
	aP = Fn2272(m, d, V)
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
	aT = Fn2563(m, i, c, 6, 0)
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
	Fn2391(m, d)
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
func Fn2593(m *base.Module, l0 int32) int32 {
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
	f = x + 27706832
	g = 25303048
b:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	d = g
	e = ab
a:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[27]))))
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
	S = *(*int32)(unsafe.Add(a, uint32(B<<2)+uint32(_consts[28])))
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
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[27]))))
	Y = 0
	Z = al
F:
	if Y != Z {
		goto e
	}
f:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(n+S))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[29]))))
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
	d = 25303042
	e = 0
	goto a
i:
	f = r + 27706832
	g = 25303042
	goto b
j:
	d = 25303043
	e = 0
	goto a
k:
	f = s + 27706832
	g = 25303043
	goto b
l:
	d = 25303044
	e = 0
	goto a
m:
	f = t + 27706832
	g = 25303044
	goto b
n:
	d = 25303045
	e = 0
	goto a
o:
	f = u + 27706832
	g = 25303045
	goto b
p:
	d = 25303046
	e = 0
	goto a
q:
	f = v + 27706832
	g = 25303046
	goto b
r:
	d = 25303047
	e = 0
	goto a
s:
	f = w + 27706832
	g = 25303047
	goto b
t:
	d = 25303048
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
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U)+uint32(_consts[27]))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[27]))))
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
func Fn2596(m *base.Module, l0 int32) int32 {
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
	Fn2295(m, c)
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
	af = Fn2597(m, c, 0)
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
	Fn2598(m, c)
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
	*(*int32)(unsafe.Add(a, _consts[30])) = p
M:
	if p != 0 {
		goto N
	}
O:
	ar = *(*int32)(unsafe.Add(a, _consts[31]))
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
	at = *(*int32)(unsafe.Add(a, _consts[32]))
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
	ay = 28480744
	az = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = az - z
	aA = 28480780
	aB = *(*int32)(unsafe.Add(a, _consts[34]))
	H = aB - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = H
	I = H
	goto A
C:
	aD = *(*int32)(unsafe.Add(a, _consts[35]))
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
	Fn2599(m, c)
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
func Fn2793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 25337530
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 78884
	*(*int32)(unsafe.Add(a, uint32(g))) = 25227875
	o = 11
	goto v
w:
	m.StepsLeft = c - 1
	Fn2248(m, 11, 25303109, g)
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
	aQ = Fn2794(m, d)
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
func Fn2865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var w, an, ao, ap, aq, ar, d, as, at, au, av, aw, f, b, g, T int32
	var U, ax, ay, az, aA, aB, aC, aD, o, aE, V, p, h, aF, q, aG int32
	var W, aH, aI, x, aJ, X, Y, y, aK, aL, Z, z, aM, aN, aO, aP int32
	var A, aa, aQ, i, j, r, aR, ab, aS, aT, ac, aU, s, aV, ad, ae int32
	var B, k, aW, af, C, ag, ah, aX, aY, D, E, F, t, ai, aZ, a0 int32
	var a1, aj, u, a2, G, H, I, J, K, L, a3, a4, a5, a6, a7, a8 int32
	var e, a9, ba, bb int32
	var bc, bd, l, N, ak, be, al, bf, n, v, O, P, Q, am, R, S int64
	w = 0
	an = m.G1
	if an == 2 {
		goto d
	}
	f = l0
	b = l1
	g = l2
	l = l3
	T = w
	U = w
	N = 0
e:
	ax = m.G1
	if ax == 2 {
		goto f
	}
	o = w
g:
	aE = m.G1
	if aE == 0 {
		goto h
	}
	p = T
	h = U
i:
	aF = m.G1
	if aF == 0 {
		goto j
	}
	q = p
k:
	aG = m.G1
	W = 0
	if base.B2i32(aG == W)|base.B2i32(o == W) != 0 {
		goto l
	}
	x = h
m:
	aJ = m.G1
	if x != 0 {
		goto n
	}
	X = 1
o:
	if X == 0 {
		u = q
		goto a
	}
	Y = q
	y = x
p:
	aK = m.G1
	if aK == 0 {
		goto q
	}
	i = f
	j = g
	n = l
	r = Y
	v = N
r:
	aR = m.G1
	if j != 0 {
		goto s
	}
	ab = 1
t:
	if ab != 0 {
		goto u
	}
	B = j
	k = r
v:
	aW = m.G1
	if aW == 0 {
		goto w
	}
	D = i
	E = b
	F = B
	Q = n
	t = k
	ai = y
	am = v
x:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(o == 2) != 0 {
		goto y
	}
	aj = t
z:
	u = aj
a:
	a2 = m.G1
	if a2 == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 36
	ar = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bc = *(*int64)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(d)+20))
	av = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bd = *(*int64)(unsafe.Add(a, uint32(d)+28))
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	f = as
	b = aw
	g = at
	l = bc
	T = au
	U = av
	N = bd
	goto e
b:
	a3 = m.G2
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = L
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 4
	a8 = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(a8)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = R
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = S
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb + 36
	m.StepsLeft = c
	return 0
f:
	ay = m.G2
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = aA - 4
	aB = m.G2
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	o = aD
	goto g
h:
	V = *(*int32)(unsafe.Add(a, _consts[36]))
	p = base.B2i32(V == 0)
	h = V
	goto i
j:
	if p != 0 {
		Y = p
		y = h
		goto p
	}
	q = 266
	goto k
l:
	m.StepsLeft = c - 1
	aH = m.T0[h].(func(*base.Module, int32) int32)(m, 201)
	a = m.M
	c = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		G = f
		H = b
		I = g
		R = l
		J = q
		K = h
		S = N
		L = 0
		goto b
	}
	x = aH
	goto m
n:
	X = aJ
	goto o
q:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if aL != 0 {
		goto B
	}
C:
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	ak = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Z
	z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+24))
	be = int64(*(*int32)(unsafe.Add(a, uint32(aM)+192)))
	if be < ak {
		A = z
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if aO < 3 {
		A = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	A = aP
c:
	aa = *(*int32)(unsafe.Add(a, uint32(A)+12))
	al = base.I64_extend_i32_s(aa)
	bf = base.I64_rem_s(l, al)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	i = aa
	j = aQ
	n = bf
	r = 0
	v = al
	goto r
B:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	goto C
s:
	ab = aR
	goto t
u:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(o == 1) != 0 {
		goto D
	}
	s = j
E:
	aV = m.G1
	if aV != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s
	if s != 0 {
		goto G
	}
	ad = 7
H:
	ae = ad
I:
	B = s
	k = ae
	goto v
D:
	m.StepsLeft = c - 1
	aT = Fn2263(m, v)
	a = m.M
	c = m.StepsLeft
	ac = 1
	aU = m.G1
	if aU == ac {
		G = i
		H = b
		I = j
		R = n
		J = r
		K = y
		S = v
		L = ac
		goto b
	}
	s = aT
	goto E
F:
	ae = r
	goto I
G:
	ad = 0
	goto H
w:
	if n == 0 {
		u = k
		goto a
	}
	if k != 0 {
		u = k
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	C = base.I32_wrap_i64(n)
	O = *(*int64)(unsafe.Add(a, uint32(b)+8))
	P = *(*int64)(unsafe.Add(a, uint32(b)))
	ag = i - C
	if O < base.I64_extend_i32_s(ag)+P {
		goto J
	}
	ah = ag
K:
	aX = *(*int32)(unsafe.Add(a, uint32(af)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	D = ah
	E = aY
	F = C + B
	Q = P
	t = af
	ai = C
	am = O
	goto x
J:
	ah = base.I32_wrap_i64(O - P)
	goto K
y:
	m.StepsLeft = c - 1
	a0 = m.T0[E].(func(*base.Module, int32, int32, int32, int64) int32)(m, t, F, D, Q)
	a = m.M
	c = m.StepsLeft
	a1 = m.G1
	if a1 == 1 {
		G = D
		H = E
		I = F
		R = Q
		J = t
		K = ai
		S = am
		L = 2
		goto b
	}
	aj = a0
	goto z
A:
	m.StepsLeft = c
	return u
}
func Fn2913(m *base.Module, l0 int32) int32 {
	d := m.StepsLeft
	b := m.M
	var a, c, i, s, t, f, j, k, u, v, w, x, y, z, l, n int32
	var o, A, B, C, D, e, h, g, E, p, q, r int32
	a = 0
b:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c = l0 + a
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	switch i - 9 {
	case 0, 1, 2, 3, 4, 23:
		goto e
	case 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37:
		goto a
	case 38:
		goto f
	default:
	}
	switch i - 194 {
	case 0:
		goto g
	default:
	case 31:
		goto h
	case 32:
		goto i
	case 33:
		goto j
	case 45:
		goto k
	}
a:
	m.StepsLeft = d
	return a
l:
	e = a + 2
m:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	h = l0 + e
	g = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if g != 226 {
		goto n
	}
	E = int32(*(*uint8)(unsafe.Add(b, uint32(h+1))))
	if E != 128 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(b, uint32(h+2))))
	if p&254 == 168 {
		goto o
	}
c:
	e = e + 1
	goto m
g:
	D = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	if D != 160 {
		goto a
	}
	a = a + 2
	goto b
h:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	if B != 154 {
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	if C != 128 {
		goto a
	}
	a = a + 3
	goto b
i:
	z = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	switch z - 128 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto a
	}
j:
	x = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	if x != 128 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	if y != 128 {
		goto a
	}
	a = a + 3
	goto b
k:
	v = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	if v != 187 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	if w != 191 {
		goto a
	}
	a = a + 3
	goto b
f:
	s = int32(*(*uint8)(unsafe.Add(b, uint32(c+1))))
	switch s - 42 {
	case 0:
		goto r
	default:
		goto a
	case 5:
		goto l
	}
e:
	a = a + 1
	goto b
r:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	if t == 0 {
		goto a
	}
	f = a + 4
s:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	j = l0 + f
	k = int32(*(*uint8)(unsafe.Add(b, uint32(j-1))))
	if k != 47 {
		goto t
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(j-2))))
	if u == 42 {
		a = f
		goto b
	}
u:
	f = f + 1
	goto s
t:
	if k == 0 {
		goto a
	}
	goto u
q:
	A = int32(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	if A != 159 {
		goto a
	}
	a = a + 3
	goto b
p:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(c+2))))
	if 0 <= base.I32_extend8_s(l) {
		goto a
	}
	n = l & 255
	if 139 <= uint32(n) {
		goto v
	}
w:
	a = a + 3
	goto b
v:
	o = n - 168
	if 7 < uint32(o) {
		goto a
	}
	if int32(1)<<(uint(o)%32)&131 == 0 {
		goto a
	}
	goto w
d:
	a = q + base.B2i32(r != 0)
	goto b
o:
	q = e + 2
	r = p
	goto d
n:
	if 13 < uint32(g) {
		goto c
	}
	if int32(1)<<(uint(g)%32)&9217 == 0 {
		goto c
	}
	q = e
	r = g
	goto d
}
func Fn3272(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, K, L, N, O, P, i, Q, R, S, T, U, d, f, C, D int32
	var E, V, W, X, Y, Z, aa, ab, j, ac, ad, g, y, ae, z, e int32
	var o, af, p, ag, F, ah, ai, G, aj, ak, H, q, r, al, am, s int32
	var an, ao, I, ap, aq, A, ar, as, k, at, au, av, aw, B, ax, ay int32
	var az, b, aA, aB, aC, t, aD, u, v, w, x, aE, aF, aG, aH, aI int32
	var aJ, l, aK, aL, aM int32
	var J, h int64
	_ = ao
	n = 0
	K = m.G1
	if K == 2 {
		goto c
	}
	d = l0
	f = l1
	C = n
	D = n
	E = n
d:
	V = m.G1
	if V == 2 {
		goto e
	}
	j = n
f:
	ac = m.G1
	if ac == 0 {
		goto g
	}
	z = C
	e = D
	o = E
h:
	af = m.G1
	if af == 0 {
		goto i
	}
	p = z
j:
	ag = m.G1
	F = 0
	if base.B2i32(ag == F)|base.B2i32(j == F) != 0 {
		goto k
	}
	G = p
l:
	aj = m.G1
	if aj == 0 {
		goto m
	}
	q = G
	r = o
n:
	al = m.G1
	if al == 0 {
		goto o
	}
	s = r
p:
	an = m.G1
	if base.B2i32(an == 0)|base.B2i32(j == 1) != 0 {
		goto q
	}
r:
	aq = m.G1
	if aq == 0 {
		goto s
	}
t:
	A = s
u:
	ar = m.G1
	if ar == 0 {
		goto v
	}
	k = q
w:
	at = m.G1
	if base.B2i32(at == 0)|base.B2i32(j == 2) != 0 {
		goto x
	}
y:
	av = m.G1
	if av == 0 {
		goto z
	}
	B = d
A:
	ax = m.G1
	if base.B2i32(ax == 0)|base.B2i32(j == 3) != 0 {
		goto B
	}
	b = k
C:
	aA = m.G1
	if aA == 0 {
		goto D
	}
E:
	t = b
b:
	aD = m.G1
	if aD == 0 {
		goto F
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
	i = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	T = *(*int32)(unsafe.Add(a, uint32(i)+16))
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = Q
	f = U
	C = R
	D = S
	E = T
	goto d
a:
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = x
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI + 4
	aJ = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + 20
	m.StepsLeft = c
	return 0
e:
	W = m.G2
	X = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(W))) = Y - 4
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	j = ab
	goto f
g:
	ad = m.G0
	g = ad - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 1443
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1444
	y = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = y
	ae = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+24)) = uint16(ae)
	z = y
	e = g
	o = base.B2i32(f == y)
	goto h
i:
	if o != 0 {
		t = z
		goto b
	}
	p = e + 4
	goto j
k:
	m.StepsLeft = c - 1
	ah = Fn2478(m, p, f)
	a = m.M
	c = m.StepsLeft
	ai = m.G1
	if ai == 1 {
		u = d
		v = p
		w = o
		x = 0
		goto a
	}
	G = ah
	goto l
m:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(e)+24)))
	if ak == 0 {
		H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+242)))
		q = H
		r = base.B2i32(uint32(H) < 2)
		goto n
	}
	t = f
	goto b
o:
	if r != 0 {
		A = r
		goto u
	}
	am = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+242)) = uint8(am)
	J = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1470
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 1471
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	s = e + 4
	goto p
q:
	m.StepsLeft = c - 1
	ao = Fn2478(m, s, f)
	a = m.M
	c = m.StepsLeft
	I = 1
	ap = m.G1
	if ap == I {
		u = d
		v = q
		w = s
		x = I
		goto a
	}
	goto r
s:
	*(*uint8)(unsafe.Add(a, uint32(d)+242)) = uint8(q)
	goto t
v:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	k = as
	goto w
x:
	m.StepsLeft = c - 1
	Fn2255(m, k, f)
	a = m.M
	c = m.StepsLeft
	au = m.G1
	if au == 1 {
		u = d
		v = k
		w = A
		x = 2
		goto a
	}
	goto y
z:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	B = aw
	goto A
B:
	m.StepsLeft = c - 1
	ay = Fn2279(m, B, 52)
	a = m.M
	c = m.StepsLeft
	az = m.G1
	if az == 1 {
		u = B
		v = k
		w = A
		x = 3
		goto a
	}
	b = ay
	goto C
D:
	if b != 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
		*(*int64)(unsafe.Add(a, uint32(b))) = h
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
		aB = 65535
		*(*uint16)(unsafe.Add(a, uint32(b)+34)) = uint16(aB)
		aC = 122
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aC)
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
		goto E
	}
	t = 0
	goto b
F:
	m.G0 = e + 32
	m.StepsLeft = c
	return t
}
func Fn3317(m *base.Module, l0 int32, l1 int32) int32 {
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
	be = Fn2279(m, n, A)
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
	bs = Fn2279(m, n, k)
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
	bw = Fn2263(m, k)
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
func Fn3413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var N, an, ao, ap, aq, ar, h, as, at, au, av, aw, ax, d, c, e int32
	var g, U, O, ay, az, aA, aB, aC, aD, aE, k, aF, x, aG, V, aH int32
	var W, l, aI, X, aJ, aK, aL, n, P, aM, aN, f, i, aO, Y, aP int32
	var aQ, o, aR, Z, aS, p, y, aT, aa, aU, aV, ab, aW, ac, aX, Q int32
	var aY, aZ, q, z, R, A, ad, S, a0, a1, a2, ae, af, r, s, B int32
	var ag, a3, a4, t, a5, a6, a7, ah, ai, aj, T, ak, al, am, a8, u int32
	var v, w, C, D, E, a9, ba, F, G, H, I, J, K, L, bb, bc int32
	var bd, be, bf, bg, j, bh, bi, bj int32
	N = 0
	an = m.G1
	if an == 2 {
		goto d
	}
	d = l0
	c = l1
	e = l2
	g = l3
	U = N
	O = N
e:
	ay = m.G1
	if ay == 2 {
		goto f
	}
	k = N
g:
	aF = m.G1
	if aF != 0 {
		goto h
	}
	x = base.B2i32(c == 0)
i:
	aG = m.G1
	if aG == 0 {
		goto j
	}
	n = x
	P = O
k:
	aM = m.G1
	if aM == 0 {
		goto l
	}
	f = g
	i = P
m:
	aO = m.G1
	Y = 0
	if base.B2i32(aO == Y)|base.B2i32(k == Y) != 0 {
		goto n
	}
	o = d
o:
	aR = m.G1
	if aR == 0 {
		goto p
	}
	p = c
	y = n
q:
	aT = m.G1
	if y != 0 {
		goto r
	}
	aa = 1
s:
	if aa != 0 {
		goto t
	}
	Q = o
u:
	aY = m.G1
	if aY == 0 {
		goto v
	}
	z = Q
	R = p
	A = f
	ad = y
	S = i
w:
	a0 = m.G1
	if a0 == 0 {
		goto x
	}
	ae = R
	af = ad
y:
	r = ae
	s = e
	B = A
	ag = af
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = m.G1
	if a3 == 0 {
		goto A
	}
	t = ag
B:
	a5 = m.G1
	if base.B2i32(a5 == 0)|base.B2i32(k == 2) != 0 {
		goto C
	}
D:
	a7 = m.G1
	if a7 == 0 {
		goto E
	}
	ak = r
	al = s
	am = B
F:
	a8 = m.G1
	if a8 == 0 {
		goto a
	}
	u = z
	v = ak
	w = al
	C = am
	D = t
	E = S
c:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(k == 3) != 0 {
		goto G
	}
a:
	m.StepsLeft = b
	return
d:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 24
	ar = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = *(*int32)(unsafe.Add(a, uint32(h)+12))
	av = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(h)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = as
	c = ax
	e = at
	g = au
	U = av
	O = aw
	goto e
b:
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = L
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf + 4
	bg = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = K
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj + 24
	m.StepsLeft = b
	return
f:
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB - 4
	aC = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	k = aE
	goto g
h:
	x = U
	goto i
j:
	if x != 0 {
		u = d
		v = c
		w = e
		C = g
		D = x
		E = O
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if V == 176 {
		goto H
	}
	W = V
I:
	l = W & 255
	if l != 177 {
		goto J
	}
	X = c
K:
	aJ = *(*int32)(unsafe.Add(a, uint32(X)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK < 2 {
		u = d
		v = c
		w = e
		C = g
		D = c
		E = l
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	n = base.B2i32(aL&16 == 0)
	P = l
	goto k
H:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	W = aH
	goto I
J:
	if l != 139 {
		u = d
		v = c
		w = e
		C = g
		D = c
		E = l
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	X = aI
	goto K
l:
	if n != 0 {
		z = d
		R = c
		A = g
		ad = n
		S = P
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f = aN
	i = g - 1
	goto m
n:
	m.StepsLeft = b - 1
	aP = Fn3281(m, d, c)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		F = d
		G = c
		H = e
		I = f
		J = n
		K = i
		L = 0
		goto b
	}
	o = aP
	goto o
p:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+108))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+112))
	p = Z
	y = base.B2i32(Z < aS)
	goto q
r:
	aa = aT
	goto s
t:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(k == 1) != 0 {
		goto L
	}
	ac = o
M:
	aX = m.G1
	if aX == 0 {
		goto N
	}
	Q = ac
	goto u
L:
	m.StepsLeft = b - 1
	aV = Fn2494(m, f, 81, o, e, i)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aW = m.G1
	if aW == ab {
		F = o
		G = p
		H = e
		I = f
		J = y
		K = i
		L = ab
		goto b
	}
	ac = aV
	goto M
N:
	m.StepsLeft = b
	return
v:
	*(*int32)(unsafe.Add(a, uint32(f)+108)) = p + 1
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+104))
	q = aZ + p*20
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(q))) = 81
	m.StepsLeft = b
	return
x:
	a1 = base.B2i32(A == 0)
	if A == 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(R)+20))
	ae = a2 + 8
	af = a1
	goto y
A:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	t = a4
	goto B
C:
	m.StepsLeft = b - 1
	Fn3059(m, z, t, s)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		F = z
		G = r
		H = s
		I = B
		J = t
		K = S
		L = 2
		goto b
	}
	goto D
E:
	ah = r + 16
	ai = 1
	aj = s + ai
	T = B - ai
	if T != 0 {
		r = ah
		s = aj
		B = T
		ag = t
		goto z
	}
	ak = ah
	al = aj
	am = T
	goto F
G:
	m.StepsLeft = b - 1
	Fn3059(m, u, v, w)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		F = u
		G = v
		H = w
		I = C
		J = D
		K = E
		L = 3
		goto b
	}
	goto a
	goto a
}
func Fn3924(m *base.Module, l0 int32) int32 {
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
	Fn3925(m, c)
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
	ah = *(*int32)(unsafe.Add(a, _consts[31]))
	o = base.B2i32(ah == 0)
	goto k
l:
	if o != 0 {
		H = o
		goto r
	}
	aj = *(*int32)(unsafe.Add(a, _consts[32]))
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
	ao = 28480744
	ap = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = ap - z
	aq = 28480780
	ar = *(*int32)(unsafe.Add(a, _consts[34]))
	F = ar - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = F
	G = F
	goto q
s:
	at = *(*int32)(unsafe.Add(a, _consts[35]))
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
	az = Fn2317(m, s)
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
	aC = *(*int32)(unsafe.Add(a, _consts[31]))
	t = base.B2i32(aC == 0)
	goto C
D:
	if t != 0 {
		L = t
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, _consts[32]))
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
	aJ = 28480744
	aK = *(*int32)(unsafe.Add(a, _consts[33]))
	*(*int32)(unsafe.Add(a, _consts[33])) = aK - A
	aL = 28480780
	aM = *(*int32)(unsafe.Add(a, _consts[34]))
	J = aM - 1
	*(*int32)(unsafe.Add(a, _consts[34])) = J
	K = J
	goto I
K:
	aO = *(*int32)(unsafe.Add(a, _consts[35]))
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
func Fn3928(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, ab, ac, ad, ae, af, e, ag, ah, ai, aj, ak, c, E, F, G int32
	var H, al, am, an, ao, ap, aq, ar, u, as, v, at, au, av, I, J int32
	var w, aw, i, j, ax, ay, x, y, z, K, az, aA, L, A, N, f int32
	var l, O, B, d, P, C, aB, Q, n, D, aC, aD, R, aE, aF, o int32
	var k, aG, S, aH, T, aI, aJ, p, aK, aL, q, aM, aN, U, aO, r int32
	var aP, aQ, V, W, X, aR, aS, aT, Y, Z, aU, aV, aW, aX, aY, aZ int32
	var g, a0, a1, a2 int32
	var a3, aa, s, t int64
	h = 0
	ab = m.G1
	if ab == 2 {
		goto e
	}
	c = l0
	E = h
	F = h
	G = h
	aa = 0
	H = h
f:
	al = m.G1
	if al == 2 {
		goto g
	}
	u = h
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	B = E
	d = F
	P = G
	C = H
j:
	aB = m.G1
	if aB == 0 {
		goto k
	}
	n = B
	D = P
l:
	aC = m.G1
	if aC == 0 {
		goto m
	}
	o = n
	k = D
	t = aa
n:
	aG = m.G1
	if k != 0 {
		goto o
	}
	S = 1
p:
	if S == 0 {
		q = k
		goto b
	}
	aH = m.G1
	T = 0
	if base.B2i32(aH == T)|base.B2i32(u == T) != 0 {
		goto q
	}
	p = k
r:
	aK = m.G1
	if aK == 0 {
		goto s
	}
	q = p
b:
	aM = m.G1
	if base.B2i32(aM == 0)|base.B2i32(u == 1) != 0 {
		goto t
	}
	r = o
u:
	aP = m.G1
	if aP != 0 {
		goto v
	}
	if r == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = r
	*(*uint32)(unsafe.Add(a, uint32(c)+64)) = uint32(t)
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
	V = aQ
x:
	W = r
	X = V
y:
	aR = m.G1
	if aR == 0 {
		goto z
	}
c:
	aT = m.G1
	if aT == 0 {
		goto A
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 28
	af = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a3 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = ag
	E = ak
	F = ah
	G = ai
	aa = a3
	H = aj
	goto f
d:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = Z
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Y
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = C
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 28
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
	u = ar
	goto h
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)+16))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if at != 0 {
		goto B
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)+72))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au)+4)))
	I = v + av*104
	J = *(*int32)(unsafe.Add(a, uint32(I)+152))
	if J != 0 {
		goto C
	}
	w = 0
D:
	aw = *(*int32)(unsafe.Add(a, uint32(I)+156))
	i = aw - 1
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ax = base.B2i32(j < 0)
	if j < 0 {
		l = ax
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if i < j {
		goto E
	}
	x = j
F:
	if x != 0 {
		goto G
	}
H:
	f = 0
I:
	if 0 <= f {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	l = f
a:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = O
	B = base.B2i32(i == O)
	d = i
	P = l
	C = w
	goto j
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 1
	m.StepsLeft = b
	return 0
C:
	w = J + 1
	goto D
E:
	x = i
	goto F
G:
	y = ay
	z = w
	K = x
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	L = az - aA
	if L != 0 {
		f = L
		goto I
	}
	A = 1
	N = K - A
	if N != 0 {
		y = y + A
		z = z + A
		K = N
		goto L
	}
	goto H
J:
	if f != 0 {
		l = f
		goto a
	}
	if i <= j {
		l = f
		goto a
	}
	goto K
k:
	if B != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+64))
	n = Q
	D = base.B2i32(uint32(Q) < uint32(d))
	goto l
m:
	if D == 0 {
		goto M
	}
	if n != 0 {
		goto N
	}
	R = 64
O:
	s = base.I64_extend_i32_s(R)
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(s) < uint64(base.I64_extend_i32_u(d)) {
		s = s << 1
		goto P
	}
	aE = *(*int32)(unsafe.Add(a, _consts[26]))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	o = aF
	k = aE
	t = s
	goto n
M:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	W = aD
	X = 0
	goto y
N:
	R = n
	goto O
o:
	S = aG
	goto p
q:
	m.StepsLeft = b - 1
	aI = Fn2259(m)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		Y = k
		Z = 0
		goto d
	}
	p = aI
	goto r
s:
	aL = base.B2i32(p == 0)
	if p == 0 {
		q = aL
		goto b
	}
	m.StepsLeft = b
	return 7
t:
	m.StepsLeft = b - 1
	aN = Fn2266(m, o, t)
	a = m.M
	b = m.StepsLeft
	U = 1
	aO = m.G1
	if aO == U {
		Y = q
		Z = U
		goto d
	}
	r = aN
	goto u
v:
	V = q
	goto x
w:
	m.StepsLeft = b
	return 7
z:
	if d != 0 {
		goto Q
	}
R:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = d + aS
	goto c
Q:
	base.MemoryCopy(m, W+X, C, d)
	goto R
A:
	m.StepsLeft = b
	return 0
}
func Fn3954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, aX, aY, aZ, a0, a1, d, a2, a3, a4, a5, a6, a7, a8, a9, h int32
	var i, j, O, P, as, Q, at, ba, bb, bc, bd, be, bf, bg, k, bh int32
	var bi, au, bj, D, e, bk, av, R, bl, bm, bn, bo, bp, q, bq, br int32
	var bs, bt, bu, S, T, E, aw, ax, bv, bw, bx, by, bz, bA, bB, ay int32
	var bC, bD, U, az, bE, bF, bG, V, W, bH, aA, bI, bJ, aB, bK, bL int32
	var bM, bN, bO, bP, bQ, r, bR, bS, bT, aC, bU, l, bV, aD, bW, bX int32
	var X, c, bY, bZ, aE, b0, s, b1, b2, Y, b3, b4, b5, b6, b7, F int32
	var G, H, b8, I, b9, ca, cb, cc, cd, n, ce, cf, cg, ch, ci, cj int32
	var Z, J, aa, t, ab, aF, ck, cl, cm, cn, co, cp, cq, ac, cr, cs int32
	var g, ad, K, ae, u, ct, aG, af, cu, aH, aI, cv, cw, ag, cx, aJ int32
	var ah, ai, cy, cz, aK, cA, aL, cB, aM, aN, aO, aP, cC, cD, cE, cF int32
	var cG, cH, o, cI, cJ, cK, aQ, cL, aR, cM, cN, aj, cO, cP, ak, L int32
	var cQ, al, v, cR, am, aS, cS, cT, an, aT, cU, cV, ao, aU, cW, cX int32
	var aV, N, ap, aq, aW, cY, cZ, p, ar, c0, c1, c2, c3, c4, w, x int32
	var y, z, A, B, c5, c6, c7, c8, c9, da, f, db, dc, dd int32
	C = 0
	aX = m.G1
	if aX == 2 {
		goto g
	}
	h = l0
	i = l1
	j = l2
	O = l3
	P = l4
	as = C
	Q = C
	at = C
h:
	ba = m.G1
	if ba == 2 {
		goto i
	}
	k = C
j:
	bh = m.G1
	if bh == 0 {
		goto k
	}
	D = as
	e = at
l:
	bk = m.G1
	av = 0
	if base.B2i32(bk == av)|base.B2i32(k == av) != 0 {
		goto m
	}
	l = Q
n:
	bV = m.G1
	if bV == 0 {
		goto o
	}
	c = D
p:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(k == 1) != 0 {
		goto q
	}
	s = l
r:
	b1 = m.G1
	if b1 == 0 {
		goto s
	}
t:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(k == 2) != 0 {
		goto u
	}
v:
	b4 = m.G1
	if b4 == 0 {
		goto w
	}
	F = h
	G = i
	H = j
x:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(k == 3) != 0 {
		goto y
	}
	aR = F
z:
	cM = m.G1
	if cM == 0 {
		goto A
	}
	aj = aR
B:
	cO = m.G1
	if cO == 0 {
		goto C
	}
	ar = s
D:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(k == 4) != 0 {
		goto E
	}
F:
	c2 = m.G1
	if c2 == 0 {
		goto G
	}
H:
	c3 = m.G1
	if c3 == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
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
	h = a2
	i = a9
	j = a3
	O = a4
	P = a5
	as = a6
	Q = a8
	at = a7
	goto h
a:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = B
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = A
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 32
	m.StepsLeft = b
	return 0
i:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 4
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	k = bg
	goto j
k:
	bi = m.G0
	au = bi - 16
	m.G0 = au
	bj = *(*int32)(unsafe.Add(a, _consts[37]))
	D = bj
	e = au
	goto l
m:
	R = 0
	bl = m.G1
	if bl == 2 {
		goto J
	}
	S = D
	T = 128
	E = 27745620
	aw = R
	ax = R
K:
	bv = m.G1
	if bv == 2 {
		goto L
	}
	ay = R
M:
	bC = m.G1
	if bC == 0 {
		goto N
	}
	V = aw
	W = ax
O:
	bH = m.G1
	aA = 0
	if base.B2i32(bH == aA)|base.B2i32(ay == aA) != 0 {
		goto P
	}
	aB = E
Q:
	bK = m.G1
	if bK == 0 {
		goto R
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bU = m.G1
	if bU == 1 {
		w = h
		x = i
		y = j
		z = D
		A = Q
		B = 0
		goto a
	}
	l = aC
	goto n
J:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	br = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(q)+16))
	S = bq
	T = br
	E = bs
	aw = bu
	ax = bt
	goto K
S:
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = 0
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 4
	bQ = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(r))) = S
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = V
	bR = m.G2
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bT + 20
	aC = 0
	goto c
L:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	ay = bB
	goto M
N:
	bD = m.G0
	U = bD - 16
	m.G0 = U
	m.StepsLeft = b - 1
	az = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = az
	bE = *(*int32)(unsafe.Add(a, uint32(az+28)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE+12)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF+328)))
	V = bG
	W = U
	goto O
P:
	m.StepsLeft = b - 1
	bI = Fn5625(m, V, S, T, E)
	a = m.M
	b = m.StepsLeft
	bJ = m.G1
	if bJ == 1 {
		goto S
	}
	aB = bI
	goto Q
R:
	m.G0 = W + 16
	aC = aB
	goto c
o:
	aD = l + 20
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if bW&1 == 0 {
		goto T
	}
	X = aD
U:
	*(*int32)(unsafe.Add(a, uint32(X)+120)) = base.B2i32(P&-3 != 0)
	c = X
	goto p
T:
	bX = *(*int32)(unsafe.Add(a, uint32(aD)))
	X = bX
	goto U
q:
	m.StepsLeft = b - 1
	bZ = Fn3955(m, l, h, O, i, j)
	a = m.M
	b = m.StepsLeft
	aE = 1
	b0 = m.G1
	if b0 == aE {
		w = h
		x = i
		y = j
		z = c
		A = l
		B = aE
		goto a
	}
	s = bZ
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	goto t
u:
	Y = 2
	m.StepsLeft = b - 1
	Fn3956(m, c, Y, Y, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		w = h
		x = i
		y = j
		z = c
		A = s
		B = Y
		goto a
	}
	goto v
w:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = b7
	G = b5
	H = b6
	goto x
y:
	I = 0
	b9 = m.G1
	if b9 == 2 {
		goto V
	}
	Z = F
	J = G
	aa = I
	t = 1915
	ab = H
	aF = I
W:
	ck = m.G1
	if ck == 2 {
		goto X
	}
	ac = I
Y:
	cr = m.G1
	if cr == 0 {
		goto Z
	}
	K = Z
	ae = aa
	u = aF
aa:
	ct = m.G1
	if K != 0 {
		goto ab
	}
	aG = 1
ac:
	af = 0
	cu = m.G1
	if base.B2i32(cu == af)|base.B2i32(ac == af) != 0 {
		goto ad
	}
	aH = af
ae:
	if aH != 0 {
		goto af
	}
	ag = ae
ag:
	cx = m.G1
	if cx == 0 {
		goto ah
	}
	ah = K
	ai = J
ai:
	cy = m.G1
	if base.B2i32(cy == 0)|base.B2i32(ac == 1) != 0 {
		goto aj
	}
	aL = t
ak:
	cB = m.G1
	if cB == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cL = m.G1
	if cL == 1 {
		w = F
		x = G
		y = H
		z = c
		A = s
		B = 3
		goto a
	}
	aR = aQ
	goto z
V:
	ca = m.G2
	cb = m.G2
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = cc - 24
	cd = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(cd)))
	ce = *(*int32)(unsafe.Add(a, uint32(n)))
	cf = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ch = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(n)+20))
	Z = ce
	J = cf
	aa = cg
	t = ch
	ab = ci
	aF = cj
	goto W
e:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aP
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aO
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ab
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = u
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 24
	aQ = 0
	goto d
X:
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn - 4
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	ac = cq
	goto Y
Z:
	cs = m.G0
	g = cs - 32
	m.G0 = g
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
	K = base.B2i32(t == ad)
	ae = ad
	u = g
	goto aa
ab:
	aG = ct
	goto ac
ad:
	aH = aG
	goto ae
af:
	aI = 0
	m.StepsLeft = b - 1
	cv = Fn8062(m, t, ab, aI, -1)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		aM = K
		aN = J
		aO = ae
		aP = aI
		goto e
	}
	ag = cv
	goto ag
ah:
	aJ = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(u)+28)) = aJ
	ah = u + 8
	ai = aJ
	goto ai
aj:
	m.StepsLeft = b - 1
	cz = Fn11053(m, 5030, ah, ag, ai)
	a = m.M
	b = m.StepsLeft
	aK = 1
	cA = m.G1
	if cA == aK {
		aM = ah
		aN = ai
		aO = ag
		aP = aK
		goto e
	}
	aL = cz
	goto ak
al:
	m.G0 = u + 32
	aQ = aL
	goto d
A:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aj = cN
	goto B
C:
	if aj != 0 {
		goto H
	}
	cP = *(*int32)(unsafe.Add(a, _consts[7]))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = 0
	cQ = m.G0
	al = cQ - 16
	if 174 < uint32(ak) {
		goto am
	}
	v = ak
an:
	if v == 0 {
		p = L
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(cR) <= uint32(v) {
		p = L
		goto b
	}
	am = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = am
	aS = am + 20
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(am+16))))
	if cS&1 == 0 {
		goto ao
	}
	an = aS
ap:
	aT = int32(uint32(v) >> 9)
	cU = *(*int32)(unsafe.Add(a, uint32(an)))
	if uint32(cU) <= uint32(aT) {
		N = L
		goto f
	}
	cV = *(*int32)(unsafe.Add(a, uint32(an+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(cV+aT<<2)))
	if ao == 0 {
		N = L
		goto f
	}
	aU = ao + 20
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ao+16))))
	if cW&1 == 0 {
		goto aq
	}
	aV = aU
ar:
	N = aV + v&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = al + 12
	ap = 0
	if N == ap {
		p = ap
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if aq == 0 {
		p = ap
		goto b
	}
	aW = aq + 16
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+1)))
	if cY&32 == 0 {
		p = aW
		goto b
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aW)))
	p = cZ
b:
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	ar = cP
	goto D
am:
	v = int32(uint32(ak) >> 4)
	goto an
ao:
	cT = *(*int32)(unsafe.Add(a, uint32(aS)))
	an = cT
	goto ap
aq:
	cX = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = cX
	goto ar
E:
	m.StepsLeft = b - 1
	Fn5048(m, ar, 25236469, e)
	a = m.M
	b = m.StepsLeft
	c1 = m.G1
	if c1 == 1 {
		w = aj
		x = G
		y = H
		z = c
		A = ar
		B = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 12
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	m.G0 = e + 16
	m.StepsLeft = b
	return c4
}
func Fn4051(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, aF, aG, aH, aI, aJ, e, aK, aL, aM, aN, aO, aP, aQ, aR, n int32
	var z, P, Q, R, S, T, U, aS, aT, aU, aV, aW, aX, aY, A, aZ int32
	var V, W, X, o, B, Y, Z, i, s, a0, aa, ab, a1, a2, ac, ad int32
	var h, t, a3, ae, af, ag, C, D, a4, ah, E, a5, a6, a7, a8, a9 int32
	var j, ba, bb, bc, bd, be, bf, u, v, F, w, G, ai, bg, p, bh int32
	var bi, bj, bk, bl, bm, bn, H, bo, aj, I, bp, bq, d, br, bs, ak int32
	var q, bt, J, K, al, bu, L, am, bv, an, bw, bx, ao, ap, aq, ar int32
	var by, bz, bA, bB, bC, bD, k, bE, bF, bG, as, bH, at, c, au, bI int32
	var x, bJ, av, r, bK, aw, bL, bM, bN, ax, bO, y, bP, bQ, ay, bR int32
	var N, bS, az, l, bT, O, bU, aA, aB, bV, aC, aD, aE, bW, bX, bY int32
	var bZ, b0, b1, f, b2, b3, b4 int32
	g = 0
	aF = m.G1
	if aF == 2 {
		goto i
	}
	n = l0
	z = l1
	P = g
	Q = g
	R = g
	S = g
	T = g
	U = g
j:
	aS = m.G1
	if aS == 2 {
		goto k
	}
	A = g
l:
	aZ = m.G1
	if aZ == 0 {
		goto m
	}
	W = R
	X = S
	o = T
	B = U
n:
	Y = P
	Z = Q
	i = W
	s = X
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = m.G1
	if a0 == 0 {
		goto p
	}
	h = Y
	t = Z
q:
	a3 = m.G1
	if a3 == 0 {
		goto r
	}
	D = t
s:
	a4 = m.G1
	ah = 0
	if base.B2i32(a4 == ah)|base.B2i32(A == ah) != 0 {
		goto t
	}
	at = h
u:
	c = at
	au = D
v:
	bI = m.G1
	if bI != 0 {
		goto w
	}
	x = base.B2i32(c == 0)
x:
	bJ = m.G1
	if bJ == 0 {
		goto y
	}
	y = x
z:
	bP = m.G1
	if base.B2i32(bP == 0)|base.B2i32(A == 1) != 0 {
		goto A
	}
	N = y
B:
	bS = m.G1
	if N != 0 {
		goto C
	}
	az = 1
D:
	if az == 0 {
		aB = c
		goto E
	}
	l = N
a:
	bT = m.G1
	if bT == 0 {
		goto F
	}
	O = c
b:
	bU = m.G1
	if bU != 0 {
		goto G
	}
	aA = 2
H:
	aB = aA
E:
	bV = m.G1
	if bV == 0 {
		goto I
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aG = m.G2
	aH = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aI - 32
	aJ = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+28))
	aR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	n = aK
	z = aR
	P = aL
	Q = aM
	R = aN
	S = aO
	T = aP
	U = aQ
	goto j
c:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = aE
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aD
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = B
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 32
	m.StepsLeft = b
	return 0
k:
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV - 4
	aW = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	A = aY
	goto l
m:
	V = 0
	W = V
	X = V
	o = n + 12
	B = n + 20
	goto n
p:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if aa&8192 == 0 {
		goto J
	}
	if uint32(int32(uint32(aa)>>15)&127) <= uint32(i) {
		O = o
		goto b
	}
	ac = o
K:
	ad = *(*int32)(unsafe.Add(a, uint32(ac+s)))
	h = ad
	t = base.B2i32(ad == 0)
	goto q
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	ac = a2
	goto K
J:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	a1 = base.B2i32(i < ab)
	if i < ab {
		goto L
	}
	O = a1
	goto b
r:
	if t != 0 {
		C = t
		goto d
	}
	ae = h & 3
	if ae != 0 {
		C = ae
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	ag = base.B2i32(af&31 == 7)
	if af&31 == 7 {
		c = h
		au = ag
		goto v
	}
	C = ag
d:
	D = C
	goto s
t:
	E = 0
	a5 = m.G1
	if a5 == 2 {
		goto M
	}
	u = h
	v = 7
	F = 25170098
	w = 3361
	G = E
	ai = E
N:
	bg = m.G1
	if bg != 0 {
		goto O
	}
	p = 2
P:
	bh = m.G1
	if bh == 2 {
		goto Q
	}
	H = E
R:
	bo = m.G1
	aj = 0
	if base.B2i32(bo == aj)|base.B2i32(H == aj) != 0 {
		goto S
	}
	d = G
T:
	br = m.G1
	if br == 0 {
		goto U
	}
	L = v
	am = p
V:
	bv = m.G1
	if base.B2i32(bv == 0)|base.B2i32(H == 1) != 0 {
		goto W
	}
X:
	bx = m.G1
	if bx == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bH = m.G1
	if bH == 1 {
		aC = h
		aD = D
		aE = 0
		goto c
	}
	at = as
	goto u
f:
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ar
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 4
	bD = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ap
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG + 24
	as = 0
	goto e
M:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 24
	a9 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	bb = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bf = *(*int32)(unsafe.Add(a, uint32(j)+20))
	u = ba
	v = bb
	F = bc
	w = bd
	G = be
	ai = bf
	goto N
O:
	p = ai
	goto P
Q:
	bi = m.G2
	bj = m.G2
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = bk - 4
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	H = bn
	goto R
S:
	I = 0
	m.StepsLeft = b - 1
	bp = Fn11026(m, u, w, I, I)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		ao = v
		ap = p
		aq = G
		ar = I
		goto f
	}
	d = bp
	goto T
U:
	switch d - 2 {
	case 0, 8:
		al = p
		goto Z
	default:
	}
	if d == 0 {
		goto g
	}
	if d&3 != 0 {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	J = p
	K = bs & 31
h:
	if K != v {
		goto aa
	}
	al = d
Z:
	as = al
	goto e
aa:
	m.StepsLeft = b - 1
	bu = Fn9968(m, w)
	a = m.M
	b = m.StepsLeft
	L = bu
	am = J
	goto V
g:
	ak = 1
	q = base.I32_rotl(d, int32(31))
	if base.B2i32(uint32(q) <= 5)&(int32(base.Ui32(int32(43))>>(uint(q)%32))&ak) == 0 {
		J = q
		K = d&ak | 20
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[41])))
	J = q
	K = bt
	goto h
W:
	m.StepsLeft = b - 1
	Fn5114(m, u, F, L, d)
	a = m.M
	b = m.StepsLeft
	an = 1
	bw = m.G1
	if bw == an {
		ao = L
		ap = am
		aq = d
		ar = an
		goto f
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	x = au
	goto x
y:
	if x != 0 {
		l = x
		goto a
	}
	av = c & 3
	if av != 0 {
		l = av
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = base.B2i32(r&31 != 7)
	if r&31 != 7 {
		l = bK
		goto a
	}
	if r&8192 == 0 {
		goto ab
	}
	bN = base.B2i32(r&4128768 == 0)
	if r&4128768 == 0 {
		l = bN
		goto a
	}
	ax = c + 12
ac:
	bO = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	y = bO
	goto z
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(c+12)))
	bL = base.B2i32(aw <= 1)
	if aw <= 1 {
		l = bL
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ax = bM
	goto ac
A:
	m.StepsLeft = b - 1
	bQ = Fn4043(m, y, z)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bR = m.G1
	if bR == ay {
		aC = c
		aD = y
		aE = ay
		goto c
	}
	N = bQ
	goto B
C:
	az = bS
	goto D
F:
	Y = c
	Z = l
	i = i + 1
	s = s + 4
	goto o
G:
	aA = O
	goto H
I:
	m.StepsLeft = b
	return aB
}
func Fn4081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, aP, aQ, aR, aS, aT, B, aU, aV, aW, aX, C, V, c, i, aY int32
	var aZ, a0, a1, a2, a3, a4, g, a5, ao, D, d, a6, a7, a8, W, X int32
	var E, ap, aq, Y, Z, aa, a9, ar, ba, bb, as, at, au, bc, av, ab int32
	var ac, ad, bd, be, F, bf, ae, bg, bh, aw, bi, e, f, r, bj, bk int32
	var G, s, ax, ay, bl, bm, bn, af, bo, bp, bq, br, bs, t, bt, bu int32
	var bv, bw, bx, H, I, u, ag, az, by, bz, bA, bB, bC, bD, bE, v int32
	var bF, w, bG, aA, x, J, bH, bI, aB, bJ, bK, aC, h, bL, aD, bM int32
	var y, ah, bN, aE, K, L, N, bO, bP, aF, bQ, ai, bR, O, aj, ak int32
	var bS, aG, bT, bU, aH, aI, aJ, bV, bW, al, bX, bY, bZ, P, Q, R int32
	var S, b0, b1, b2, b3, b4, b5, z, b6, b7, b8, aK, b9, A, ca, aL int32
	var cb, aM, T, cc, cd, ce, am, aN, aO, cf, j, k, l, cg, ch, ci int32
	var n, o, p, q, cj, ck, cl, cm, cn, co, U, cp, cq, cr int32
	_ = cd
	an = 0
	aP = m.G1
	if aP == 2 {
		goto e
	}
	C = l0
	V = l1
	c = l2
	i = an
f:
	aY = m.G1
	if aY == 2 {
		goto g
	}
	g = an
h:
	a5 = m.G1
	if a5 == 0 {
		goto i
	}
	D = C
	d = V
j:
	a6 = m.G1
	if a6 == 0 {
		goto k
	}
	Y = D
	Z = d
	aa = i
l:
	a9 = m.G1
	ar = 0
	if base.B2i32(a9 == ar)|base.B2i32(g == ar) != 0 {
		goto m
	}
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	as = Y
	at = Z
	au = aa
p:
	bc = m.G1
	if bc != 0 {
		goto q
	}
	av = c + 12
r:
	ab = at
	ac = au
	ad = av
s:
	bd = m.G1
	if bd == 0 {
		goto t
	}
	F = ad
u:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(g == 1) != 0 {
		goto v
	}
	aw = ab
w:
	bi = m.G1
	if bi == 0 {
		goto x
	}
	e = F
	f = aw
	r = ac
y:
	bj = m.G1
	bk = m.G1
	if bk != 0 {
		goto z
	}
	if c == 0 {
		j = e
		k = f
		l = r
		goto b
	}
	if c&3 != 0 {
		j = e
		k = f
		l = r
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G&2048 != 0 {
		j = e
		k = f
		l = G
		goto b
	}
	s = G
	ax = base.B2i32(G&16415 != 16389)
A:
	if ax != 0 {
		goto B
	}
	ay = 1
C:
	if ay != 0 {
		goto D
	}
E:
	bn = m.G1
	if base.B2i32(bn == 0)|base.B2i32(g == 3) != 0 {
		goto F
	}
	A = e
G:
	ca = m.G1
	if ca == 0 {
		goto H
	}
	T = f
I:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 4) != 0 {
		goto J
	}
K:
	am = A
	aN = T
	aO = s
L:
	cf = m.G1
	if cf == 0 {
		goto M
	}
	j = am
	k = aN
	l = aO
b:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(g == 5) != 0 {
		goto N
	}
O:
	ci = m.G1
	if ci == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 16
	aT = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	aV = *(*int32)(unsafe.Add(a, uint32(B)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(B)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(B)+4))
	C = aU
	V = aX
	c = aV
	i = aW
	goto f
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = q
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(U))) = n
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = p
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 16
	m.StepsLeft = b
	return 0
g:
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 - 4
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	g = a4
	goto h
i:
	if C != 0 {
		e = C
		f = V
		r = i
		goto y
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	D = ao & 8192
	d = ao
	goto j
k:
	if D == 0 {
		goto Q
	}
	W = d & 4161536
	if W != 0 {
		as = W
		at = d
		au = i
		goto p
	}
	X = W
R:
	if c == 0 {
		j = X
		k = d
		l = i
		goto b
	}
	E = c & 3
	if E|d&2048 != 0 {
		j = X
		k = d
		l = E
		goto b
	}
	ap = 2
	aq = base.B2i32(d&16415 != 16389)
	if d&16415 != 16389 {
		am = ap
		aN = aq
		aO = E
		goto L
	}
	Y = ap
	Z = aq
	aa = E
	goto l
Q:
	a7 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if a7 == 0 {
		X = D
		goto R
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c+20)))
	ab = d
	ac = i
	ad = a8
	goto s
m:
	m.StepsLeft = b - 1
	Fn9529(m, c)
	a = m.M
	b = m.StepsLeft
	ba = m.G1
	if ba == 1 {
		n = Y
		o = Z
		p = aa
		q = 0
		goto a
	}
	goto n
o:
	m.StepsLeft = b
	return 2
q:
	av = as
	goto r
t:
	be = *(*int32)(unsafe.Add(a, uint32(ad)))
	F = be
	goto u
v:
	ae = 1
	m.StepsLeft = b - 1
	bg = Fn4001(m, c, ae)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == ae {
		n = F
		o = ab
		p = ac
		q = ae
		goto a
	}
	aw = bg
	goto w
x:
	m.StepsLeft = b
	return F
z:
	s = r
	ax = r
	goto A
B:
	ay = bj
	goto C
D:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(g == 2) != 0 {
		goto S
	}
T:
	goto E
S:
	m.StepsLeft = b - 1
	Fn9529(m, c)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		n = e
		o = f
		p = s
		q = 2
		goto a
	}
	goto T
F:
	af = 0
	bo = m.G1
	if bo == 2 {
		goto U
	}
	H = e
	I = f
	u = c
	ag = af
	az = af
V:
	by = m.G1
	if by == 2 {
		goto W
	}
	v = af
X:
	bF = m.G1
	if bF != 0 {
		goto Y
	}
	w = base.B2i32(2 <= uint32(H))
Z:
	bG = m.G1
	if bG == 0 {
		goto aa
	}
	x = H
	J = I
ab:
	bH = m.G1
	if bH|J == 0 {
		h = x >> 1
		goto ac
	}
	bI = m.G1
	aB = 0
	if base.B2i32(bI == aB)|base.B2i32(v == aB) != 0 {
		goto ad
	}
	aC = w
ae:
	h = aC
ac:
	bL = m.G1
	if bL == 0 {
		goto af
	}
	K = x
	L = J
	N = h
ag:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(v == 1) != 0 {
		goto ah
	}
	ai = K
ai:
	bR = m.G1
	if bR == 0 {
		goto aj
	}
	O = ai
	aj = L
	ak = N
ak:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(v == 2) != 0 {
		goto al
	}
am:
	bU = m.G1
	if bU == 0 {
		goto an
	}
	aH = O
	aI = aj
	aJ = ak
ao:
	bV = m.G1
	if bV == 0 {
		goto ap
	}
	al = aH
aq:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(v == 3) != 0 {
		goto ar
	}
as:
	bZ = m.G1
	if bZ == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b9 = m.G1
	if b9 == 1 {
		n = e
		o = f
		p = s
		q = 3
		goto a
	}
	A = aK
	goto G
U:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 20
	bs = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	bu = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(t)+16))
	bx = *(*int32)(unsafe.Add(a, uint32(t)+4))
	H = bt
	I = bx
	u = bu
	ag = bv
	az = bw
	goto V
c:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = S
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 4
	b5 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(z))) = P
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = R
	b6 = m.G2
	b7 = m.G2
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b8 + 20
	aK = 0
	goto d
W:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	v = bE
	goto X
Y:
	w = az
	goto Z
aa:
	if w != 0 {
		O = H
		aj = I
		ak = w
		goto ak
	}
	aA = *(*int32)(unsafe.Add(a, uint32(I)))
	x = aA
	J = base.B2i32(aA&1 == 0)
	goto ab
ad:
	m.StepsLeft = b - 1
	bJ = Fn7419(m, x)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		P = x
		Q = J
		R = w
		S = 0
		goto c
	}
	aC = bJ
	goto ae
af:
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	if aD&8192 != 0 {
		goto au
	}
	bM = *(*int32)(unsafe.Add(a, uint32(u+12)))
	y = bM
av:
	if h <= y {
		goto aw
	}
	ah = y
ax:
	bN = *(*int32)(unsafe.Add(a, _consts[42]))
	if ag != 0 {
		goto ay
	}
	aE = 0
az:
	K = aE
	L = ah
	N = bN
	goto ag
au:
	y = int32(uint32(aD)>>15) & 127
	goto av
aw:
	if h < 0 {
		aH = y
		aI = h
		aJ = h
		goto ao
	}
	ah = h
	goto ax
ay:
	aE = y - ah
	goto az
ah:
	m.StepsLeft = b - 1
	bP = Fn4008(m, u, N, K, L)
	a = m.M
	b = m.StepsLeft
	aF = 1
	bQ = m.G1
	if bQ == aF {
		P = K
		Q = L
		R = N
		S = aF
		goto c
	}
	ai = bP
	goto ai
aj:
	aK = ai
	goto d
al:
	aG = 1
	m.StepsLeft = b - 1
	Fn10811(m, O, 0, aG)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == aG {
		P = O
		Q = aj
		R = ak
		S = 2
		goto c
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	bW = *(*int32)(unsafe.Add(a, _consts[7]))
	al = bW
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5048(m, al, 25254250, 0)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		P = al
		Q = aI
		R = aJ
		S = 3
		goto c
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if aL&8192 != 0 {
		goto aA
	}
	cb = *(*int32)(unsafe.Add(a, uint32(A+12)))
	aM = cb
aB:
	T = aM
	goto I
aA:
	aM = int32(uint32(aL)>>15) & 127
	goto aB
J:
	m.StepsLeft = b - 1
	cd = Fn4001(m, c, T)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == 1 {
		n = A
		o = T
		p = s
		q = 4
		goto a
	}
	goto K
M:
	m.StepsLeft = b
	return am
N:
	m.StepsLeft = b - 1
	Fn5192(m, c)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		n = j
		o = k
		p = l
		q = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, aB, aC, aD, aE, aF, p, aG, aH, aI, aJ, b, z, A, X, aK int32
	var aL, aM, aN, aO, aP, aQ, q, aR, aS, Y, Z, h, aT, B, aU, aa int32
	var ab, ac, d, r, C, s, aV, j, ad, k, aW, ae, af, ag, D, t int32
	var ah, aX, ai, aj, E, ak, al, u, l, aY, am, an, aZ, a0, F, a1 int32
	var G, H, a2, I, a3, a4, J, a5, ao, ap, f, g, e, a6, aq, K int32
	var L, a7, N, a8, a9, ba, bb, bc, n, bd, be, bf, bg, bh, v, w int32
	var O, ar, P, bi, bj, bk, bl, bm, bn, bo, Q, bp, bq, as, i, br int32
	var at, bs, bt, R, bu, bv, au, av, S, bw, aw, bx, by, ax, ay, az int32
	var aA, bz, bA, bB, bC, bD, bE, o, bF, bG, bH, bI, bJ, T, U, V int32
	var W, bK, bL, bM, bN, bO, bP, x, bQ, bR, bS int32
	y = 0
	aB = m.G1
	if aB == 2 {
		goto f
	}
	b = l0
	z = l1
	A = l2
	X = y
g:
	aK = m.G1
	if aK == 2 {
		goto h
	}
	q = y
i:
	aR = m.G1
	if aR == 0 {
		goto j
	}
	Z = y
	h = X
k:
	aT = m.G1
	if aT == 0 {
		goto l
	}
	B = z
m:
	aU = m.G1
	if aU == 0 {
		goto n
	}
	u = B
	l = A
o:
	aY = m.G1
	am = 0
	if base.B2i32(aY == am)|base.B2i32(q == am) != 0 {
		goto p
	}
	F = u
q:
	a1 = m.G1
	if a1 == 0 {
		goto r
	}
	H = F
s:
	a2 = m.G1
	if base.B2i32(a2 == 0)|base.B2i32(q == 1) != 0 {
		goto t
	}
	J = b
u:
	a5 = m.G1
	if a5 == 0 {
		goto v
	}
	ap = l
w:
	f = J
	g = H
	e = ap
a:
	a6 = m.G1
	if a6 == 0 {
		goto x
	}
	aq = f
	K = g
	L = e
y:
	a7 = m.G1
	if base.B2i32(a7 == 0)|base.B2i32(q == 2) != 0 {
		goto z
	}
A:
	bJ = m.G1
	if bJ == 0 {
		goto B
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aC = m.G2
	aD = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aE - 16
	aF = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(aF)))
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	b = aG
	z = aH
	A = aI
	X = aJ
	goto g
b:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = W
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(x))) = T
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = h
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 16
	m.StepsLeft = c
	return 0
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	q = aQ
	goto i
j:
	aS = m.G0
	Y = aS - 32
	m.G0 = Y
	Z = base.B2i32(b == 2)
	h = Y
	goto k
l:
	if Z != 0 {
		aq = b
		K = z
		L = A
		goto y
	}
	B = base.B2i32(b&1 == 0)
	goto m
n:
	if B == 0 {
		goto C
	}
	if b == 0 {
		goto c
	}
	if b&2 != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d&31 != 10 {
		goto c
	}
	if d&16384 == 0 {
		goto D
	}
	j = 0
	ad = d & 16744448
	if ad == j {
		f = b
		g = d
		e = j
		goto a
	}
	k = b + 12
	aW = *(*int32)(unsafe.Add(a, uint32(k)))
	if aW != 0 {
		E = k
		goto d
	}
	if ad == 32768 {
		f = k
		g = d
		e = j
		goto a
	}
	ae = int32(uint32(d)>>15) & 511
	if ae == 0 {
		f = k
		g = d
		e = j
		goto a
	}
	af = k
	ag = j
	D = ae
E:
	t = D<<2 + af - 4
	ah = D
F:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if aX != 0 {
		E = t
		goto d
	}
	ai = t - 4
	aj = ah - 1
	if aj != 0 {
		t = ai
		ah = aj
		goto F
	}
	f = ai
	g = d
	e = ag
	goto a
C:
	aa = 1
	ab = b >> 31
	if aa < b {
		goto G
	}
	ac = ab
H:
	f = b
	g = ab
	e = ac
	goto a
G:
	ac = aa
	goto H
c:
	al = 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = al
	u = h + 16
	l = al
	goto o
d:
	if d&8192 != 0 {
		goto I
	}
	ak = -1
J:
	f = E
	g = d
	e = ak
	goto a
D:
	r = 0
	C = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if C == r {
		f = b
		g = d
		e = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if aV != 0 {
		E = s
		goto d
	}
	if C != 1 {
		af = s
		ag = r
		D = C
		goto E
	}
	f = s
	g = d
	e = r
	goto a
I:
	ak = 1
	goto J
p:
	an = 1
	m.StepsLeft = c - 1
	aZ = Fn10846(m, b, 62, an, u)
	a = m.M
	c = m.StepsLeft
	a0 = m.G1
	if a0 == an {
		T = b
		U = u
		V = l
		W = 0
		goto b
	}
	F = aZ
	goto q
r:
	G = F & -3
	if G != 0 {
		f = b
		g = G
		e = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	H = G
	goto s
t:
	I = 1
	m.StepsLeft = c - 1
	a3 = Fn10846(m, b, 60, I, h)
	a = m.M
	c = m.StepsLeft
	a4 = m.G1
	if a4 == I {
		T = b
		U = H
		V = l
		W = I
		goto b
	}
	J = a3
	goto u
v:
	if J&-3 != 0 {
		goto K
	}
	ao = 0
L:
	ap = ao
	goto w
K:
	ao = -1
	goto L
x:
	m.G0 = h + 32
	m.StepsLeft = c
	return e
z:
	N = 0
	a8 = m.G1
	if a8 == 2 {
		goto M
	}
	v = K
	w = L
	O = 25239939
	ar = N
	P = N
N:
	bi = m.G1
	if bi == 2 {
		goto O
	}
	Q = N
P:
	bp = m.G1
	if bp == 0 {
		goto Q
	}
	i = ar
R:
	br = m.G1
	at = 0
	if base.B2i32(br == at)|base.B2i32(Q == at) != 0 {
		goto S
	}
	R = w
T:
	bu = m.G1
	if bu == 0 {
		goto U
	}
	av = v
	S = P
V:
	bw = m.G1
	if base.B2i32(bw == 0)|base.B2i32(Q == 1) != 0 {
		goto W
	}
X:
	by = m.G1
	if by == 0 {
		goto Y
	}
Z:
	bI = m.G1
	if bI == 1 {
		T = aq
		U = K
		V = L
		W = 2
		goto b
	}
	goto A
M:
	a9 = m.G2
	ba = m.G2
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bb - 20
	bc = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(bc)))
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	be = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v = bd
	w = bh
	O = be
	ar = bf
	P = bg
	goto N
e:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = aA
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ay
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = az
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 20
	goto Z
O:
	bj = m.G2
	bk = m.G2
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = bl - 4
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	Q = bo
	goto P
Q:
	bq = m.G0
	as = bq - 16
	m.G0 = as
	i = as
	goto R
S:
	m.StepsLeft = c - 1
	bs = Fn4467(m, w)
	a = m.M
	c = m.StepsLeft
	bt = m.G1
	if bt == 1 {
		ax = v
		ay = w
		az = P
		aA = 0
		goto e
	}
	R = bs
	goto T
U:
	bv = *(*int32)(unsafe.Add(a, _consts[7]))
	m.StepsLeft = c - 1
	au = Fn7591(m, v)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	av = au
	S = bv
	goto V
W:
	m.StepsLeft = c - 1
	Fn5048(m, S, 25207716, i)
	a = m.M
	c = m.StepsLeft
	aw = 1
	bx = m.G1
	if bx == aw {
		ax = av
		ay = R
		az = S
		aA = aw
		goto e
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, bl, bm, bn, bo, bp, v, bq, br, bs, bt, bu, f, e, az, ac int32
	var w, bv, bw, bx, by, bz, bA, bB, x, bC, G, bD, bE, bF, aA, ad int32
	var aB, bG, bH, y, H, bI, bJ, aC, ae, bK, bL, bM, bN, bO, aD, bP int32
	var bQ, l, aE, bR, bS, bT, bU, bV, bW, bX, af, bY, aF, I, aG, bZ int32
	var J, b0, aH, b1, b2, ag, b3, z, aI, b4, b5, ah, b6, b7, aJ, b8 int32
	var aK, b9, aL, aM, aN, ca, cb, cc, cd, ce, cf, aO, cg, ch, ci, ai int32
	var cj, K, ck, aP, i, c, cl, aQ, cm, cn, aR, L, N, d, n, co int32
	var aS, cp, aj, cq, cr, cs, ct, cu, O, cv, cw, cx, cy, P, Q, aT int32
	var aU, cz, cA, cB, cC, cD, cE, cF, ak, cG, cH, al, j, am, cI, aV int32
	var aW, aX, cJ, cK, an, cL, ao, cM, cN, R, S, cO, cP, ap, cQ, aY int32
	var cR, cS, cT, aZ, aq, cU, a0, a1, a2, cV, cW, cX, cY, cZ, c0, T int32
	var c1, c2, c3, a3, a4, c4, a5, A, c5, c6, a6, o, B, C, D, E int32
	var c7, a7, c8, c9, da, db, dc, ar, dd, de, df, U, as, at, dg, dh int32
	var di, dj, dk, dl, dm, au, dn, a8, do, dp, av, dq, a9, dr, ds, ba int32
	var bb, dt, du, dv, dw, dx, dy, aw, dz, dA, dB, dC, dD, ax, p, g int32
	var q, r, dE, bc, bd, s, t, h, u, k, dF, be, bf, ay, bg, bh int32
	var dG, bi, dH, dI, dJ, bj, bk, dK, V, W, X, Y, Z, aa, dL, dM int32
	var dN, dO, dP, dQ, F, dR, dS, dT int32
	ab = 0
	bl = m.G1
	if bl == 2 {
		goto l
	}
	f = l0
	e = l1
	az = l2
	ac = ab
	w = ab
m:
	bv = m.G1
	if bv == 2 {
		goto n
	}
	x = ab
o:
	bC = m.G1
	if bC != 0 {
		goto p
	}
	G = base.B2i32(f <= 0)
q:
	bD = m.G1
	if bD == 0 {
		goto r
	}
	y = G
	H = ac
s:
	bI = m.G1
	if bI|H == 0 {
		goto t
	}
	bJ = m.G1
	aC = 0
	if base.B2i32(bJ == aC)|base.B2i32(x == aC) != 0 {
		goto u
	}
	K = H
v:
	ck = m.G1
	if ck == 0 {
		goto w
	}
	i = f
	c = K
e:
	cl = m.G1
	if cl == 0 {
		goto x
	}
	L = i
	N = e
	d = y
	n = w
y:
	co = m.G1
	if L != 0 {
		goto z
	}
	aS = 1
A:
	if aS != 0 {
		goto B
	}
	A = N
C:
	c5 = m.G1
	if c5 == 0 {
		goto D
	}
	o = L
	B = A
	C = d
	D = c
	E = n
c:
	c7 = m.G1
	if base.B2i32(c7 == 0)|base.B2i32(x == 2) != 0 {
		goto E
	}
F:
	dD = m.G1
	if dD == 0 {
		goto G
	}
	ax = o
	p = B
	g = C
	q = D
	r = E
f:
	dE = m.G1
	if dE == 0 {
		goto H
	}
	bd = ax
I:
	s = bd
	t = p
	h = g
	u = q
	k = r
a:
	dF = m.G1
	if dF != 0 {
		goto J
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	bf = *(*int32)(unsafe.Add(a, _consts[43]))
	ay = bf
	bg = be
	bh = base.B2i32(be != bf)
K:
	dG = m.G1
	bi = 0
	if base.B2i32(bh|dG == bi)&base.B2i32(k == 10) == bi {
		goto L
	}
	bk = h
M:
	dK = m.G1
	if dK == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bm = m.G2
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bo - 20
	bp = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	br = *(*int32)(unsafe.Add(a, uint32(v)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(v)+16))
	bu = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = bq
	e = bu
	az = br
	ac = bs
	w = bt
	goto m
b:
	dL = m.G2
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	*(*int32)(unsafe.Add(a, uint32(dM))) = aa
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP + 4
	dQ = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(F))) = V
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = Z
	dR = m.G2
	dS = m.G2
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	*(*int32)(unsafe.Add(a, uint32(dR))) = dT + 20
	m.StepsLeft = b
	return 0
n:
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by - 4
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	x = bB
	goto o
p:
	G = az
	goto q
r:
	if G != 0 {
		o = f
		B = e
		C = G
		D = ac
		E = w
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f<<2+e-4)))
	bF = m.G0
	aA = 16
	ad = bF - aA
	m.G0 = ad
	m.StepsLeft = b - 1
	aB = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = aB
	bG = *(*int32)(unsafe.Add(a, uint32(aB+8)))
	m.StepsLeft = b - 1
	bH = Fn10792(m, bG)
	a = m.M
	b = m.StepsLeft
	m.G0 = ad + aA
	y = bE
	H = bH
	goto s
t:
	i = f
	c = 2
	goto e
u:
	ae = 0
	bK = m.G1
	if bK == 2 {
		goto O
	}
	l = y
	aE = ae
P:
	bR = m.G1
	if bR == 2 {
		goto Q
	}
	af = ae
R:
	bY = m.G1
	if bY == 0 {
		goto S
	}
	I = aE
	aG = ae
T:
	bZ = m.G1
	if bZ == 0 {
		goto U
	}
	J = I
V:
	b0 = m.G1
	aH = 0
	if base.B2i32(b0 == aH)|base.B2i32(af == aH) != 0 {
		goto W
	}
	ag = l
X:
	b3 = m.G1
	if b3 == 0 {
		goto Y
	}
	z = ag
	aI = J
Z:
	b4 = m.G1
	if b4 == 0 {
		goto aa
	}
	ah = aI
ab:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(af == 1) != 0 {
		goto ac
	}
	aK = z
ad:
	b9 = m.G1
	if b9 == 0 {
		goto ae
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cj = m.G1
	if cj == 1 {
		V = f
		W = e
		X = y
		Y = H
		Z = w
		aa = 0
		goto b
	}
	K = ai
	goto v
O:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 8
	bO = m.G2
	aD = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(aD)))
	bQ = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	l = bP
	aE = bQ
	goto P
g:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = aN
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aL
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aM
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 8
	ai = 0
	goto d
Q:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	af = bX
	goto R
S:
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	I = aF
	aG = aF & 32768
	goto T
U:
	if aG != 0 {
		z = l
		aI = I
		goto Z
	}
	J = int32(uint32(I)>>16) & 15
	goto V
W:
	m.StepsLeft = b - 1
	b1 = Fn5968(m, l, J)
	a = m.M
	b = m.StepsLeft
	b2 = m.G1
	if b2 == 1 {
		aL = l
		aM = J
		aN = 0
		goto g
	}
	ag = b1
	goto X
Y:
	ai = ag
	goto d
aa:
	b5 = *(*int32)(unsafe.Add(a, uint32(z+28)))
	ah = b5
	goto ab
ac:
	m.StepsLeft = b - 1
	b7 = Fn5968(m, z, ah)
	a = m.M
	b = m.StepsLeft
	aJ = 1
	b8 = m.G1
	if b8 == aJ {
		aL = z
		aM = ah
		aN = aJ
		goto g
	}
	aK = b7
	goto ad
ae:
	ai = aK
	goto d
w:
	aP = f - 1
	if aP != 0 {
		i = aP
		c = K
		goto e
	}
	o = 0
	B = e
	C = y
	D = K
	E = w
	goto c
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 2 <= uint32(i) {
		goto af
	}
	aR = 10
ag:
	L = base.B2i32(c == 2)
	N = 1
	d = aQ
	n = aR
	goto y
af:
	cm = base.B2i32(i != 2)
	if i != 2 {
		o = i
		B = e
		C = aQ
		D = c
		E = cm
		goto c
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aR = cn
	goto ag
z:
	aS = co
	goto A
B:
	cp = m.G1
	if base.B2i32(cp == 0)|base.B2i32(x == 1) != 0 {
		goto ah
	}
	a5 = N
ai:
	A = a5
	goto C
ah:
	aj = 0
	cq = m.G1
	if cq == 2 {
		goto aj
	}
	P = c
	Q = 1
	aT = aj
	aU = aj
ak:
	cz = m.G1
	if cz == 2 {
		goto al
	}
	ak = aj
am:
	cG = m.G1
	if cG == 0 {
		goto an
	}
	j = aT
	am = aU
ao:
	cI = m.G1
	aV = 0
	if base.B2i32(cI == aV)|base.B2i32(ak == aV) != 0 {
		goto ap
	}
	an = P
aq:
	cL = m.G1
	if cL != 0 {
		goto ar
	}
	ao = base.B2i32(an == 0)
as:
	cM = m.G1
	if cM == 0 {
		goto at
	}
	R = ao
	S = Q
au:
	cO = m.G1
	if cO == 0 {
		goto av
	}
	ap = R
aw:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(ak == 1) != 0 {
		goto ax
	}
ay:
	cS = m.G1
	if cS == 0 {
		goto az
	}
aA:
	cT = m.G1
	if cT != 0 {
		goto aB
	}
	aZ = 0
aC:
	aq = aZ
h:
	cU = m.G1
	if cU == 0 {
		goto aD
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	a4 = 1
	c4 = m.G1
	if c4 == a4 {
		V = L
		W = N
		X = d
		Y = c
		Z = n
		aa = a4
		goto b
	}
	a5 = a3
	goto ai
aj:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 16
	cu = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = *(*int32)(unsafe.Add(a, uint32(O)))
	cw = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(O)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(O)+4))
	P = cv
	Q = cy
	aT = cw
	aU = cx
	goto ak
j:
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cW))) = a2
	cX = m.G2
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cX))) = cZ + 4
	c0 = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(T))) = a0
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = a1
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = am
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 + 16
	a3 = 0
	goto i
al:
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC - 4
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	ak = cF
	goto am
an:
	cH = m.G0
	al = cH - 16
	m.G0 = al
	j = al
	am = al + 12
	goto ao
ap:
	aW = 0
	aX = 1
	m.StepsLeft = b - 1
	cJ = Fn4464(m, P, 27758756, aW, aX, am)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == aX {
		a0 = P
		a1 = Q
		a2 = aW
		goto j
	}
	an = cJ
	goto aq
ar:
	ao = an
	goto as
at:
	if ao != 0 {
		aq = Q
		goto h
	}
	cN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	R = cN
	S = 1
	goto au
av:
	switch R {
	case 0:
		goto aA
	default:
	case 6:
		aq = S
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 25228261
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = R
	cP = *(*int32)(unsafe.Add(a, _consts[7]))
	ap = cP
	goto aw
ax:
	m.StepsLeft = b - 1
	Fn5048(m, ap, 27758720, j)
	a = m.M
	b = m.StepsLeft
	aY = 1
	cR = m.G1
	if cR == aY {
		a0 = ap
		a1 = S
		a2 = aY
		goto j
	}
	goto ay
az:
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	aZ = S
	goto aC
aD:
	m.G0 = j + 16
	a3 = aq
	goto i
D:
	c6 = base.B2i32(d == 0)
	if d == 0 {
		ax = c6
		p = A
		g = d
		q = c
		r = n
		goto f
	}
	a6 = d & 3
	if a6 != 0 {
		ax = a6
		p = A
		g = d
		q = c
		r = n
		goto f
	}
	s = d + 4
	t = A
	h = d
	u = c
	k = n
	goto a
E:
	a7 = 2
	c8 = m.G1
	if c8 == a7 {
		goto aE
	}
	U = o
	as = 1
	at = a7
aF:
	dg = m.G1
	if dg == 2 {
		goto aG
	}
	au = 0
aH:
	dn = m.G1
	a8 = 0
	if base.B2i32(dn == a8)|base.B2i32(au == a8) != 0 {
		goto aI
	}
	av = U
aJ:
	dq = m.G1
	if base.B2i32(dq == 0)|base.B2i32(au == 1) != 0 {
		goto aK
	}
aL:
	ds = m.G1
	if ds == 0 {
		goto aM
	}
aN:
	dC = m.G1
	if dC == 1 {
		V = o
		W = B
		X = C
		Y = D
		Z = E
		aa = 2
		goto b
	}
	goto F
aE:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 12
	dc = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(dc)))
	dd = *(*int32)(unsafe.Add(a, uint32(ar)))
	de = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	df = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	U = dd
	as = de
	at = df
	goto aF
k:
	dt = m.G2
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	*(*int32)(unsafe.Add(a, uint32(du))) = bb
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx + 4
	dy = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ba
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = as
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = at
	dz = m.G2
	dA = m.G2
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = dB + 12
	goto aN
aG:
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj - 4
	dk = m.G2
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	au = dm
	goto aH
aI:
	m.StepsLeft = b - 1
	do = Fn10812(m, U, as, at)
	a = m.M
	b = m.StepsLeft
	dp = m.G1
	if dp == 1 {
		ba = U
		bb = 0
		goto k
	}
	av = do
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5222(m, av)
	a = m.M
	b = m.StepsLeft
	a9 = 1
	dr = m.G1
	if dr == a9 {
		ba = av
		bb = a9
		goto k
	}
	goto aL
aM:
	base.Wasm_trap_unreachable()
	for {
	}
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	switch g {
	case 0:
		s = 28506500
		t = p
		h = g
		u = q
		k = r
		goto a
	default:
	case 2:
		goto aO
	case 6:
		goto aP
	}
	if g&1 != 0 {
		goto aQ
	}
	bc = 28507996
aR:
	bd = bc
	goto I
aP:
	s = 28506496
	t = p
	h = g
	u = q
	k = r
	goto a
aO:
	s = 28506492
	t = p
	h = g
	u = q
	k = r
	goto a
aQ:
	bc = 28506428
	goto aR
J:
	ay = s
	bg = u
	bh = u
	goto K
L:
	dH = m.G1
	if base.B2i32(dH == 0)|base.B2i32(x == 3) != 0 {
		goto aS
	}
	bj = h
aT:
	bk = bj
	goto M
aS:
	m.StepsLeft = b - 1
	dI = Fn4517(m, ay, h, k, t)
	a = m.M
	b = m.StepsLeft
	dJ = m.G1
	if dJ == 1 {
		V = ay
		W = t
		X = h
		Y = bg
		Z = k
		aa = 3
		goto b
	}
	bj = dI
	goto aT
N:
	m.StepsLeft = b
	return bk
}
func Fn4577(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var j, aa, ab, ac, ad, ae, o, af, ag, ah, ai, b, g, H, I, aj int32
	var ak, al, am, an, ao, ap, p, aq, ar, J, q, k, as, at, K, L int32
	var au, x, av, r, aw, f, N, ax, y, ay, az, O, aA, aB, l, h int32
	var P, Q, aC, R, aD, aE, s, aF, S, T, t, aG, aH, z, aI, e int32
	var d, aJ, aK, U, aL, i, aM, A, aN, V, aO, W, X, u, v, n int32
	var aP, B, Y, Z, aQ, aR, C, aS, aT, aU, D, E, F, G, aV, aW int32
	var aX, aY, aZ, a0, w, a1, a2, a3 int32
	j = 0
	aa = m.G1
	if aa == 2 {
		goto d
	}
	b = l0
	g = j
	H = j
	I = j
e:
	aj = m.G1
	if aj == 2 {
		goto f
	}
	p = j
g:
	aq = m.G1
	if aq == 0 {
		goto h
	}
	q = H
	k = I
i:
	as = m.G1
	at = m.G1
	if at != 0 {
		goto j
	}
	if q != 0 {
		e = g
		d = q
		goto a
	}
	K = b & 3
	if K != 0 {
		e = g
		d = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	au = base.B2i32(L&31 != 12)
	if L&31 != 12 {
		e = g
		d = au
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+16)))
	av = base.B2i32(x&-2 != 27747152)
	if x&-2 != 27747152 {
		e = g
		d = av
		goto a
	}
	r = b + 20
	if x&1 == 0 {
		goto k
	}
	f = r
l:
	N = 0
	if f != 0 {
		goto m
	}
	y = N
n:
	ay = *(*int32)(unsafe.Add(a, _consts[19]))
	if y < ay {
		goto o
	}
	O = N
p:
	if O != f {
		e = f
		d = r
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f+68)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA&16777215<<4)+uint32(_consts[44])))
	l = f
	h = r
	P = aB
q:
	if P != 0 {
		goto r
	}
	Q = 1
s:
	if Q != 0 {
		goto t
	}
	t = l
u:
	aG = m.G1
	if aG == 0 {
		goto v
	}
	e = t
	d = h
a:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(p == 1) != 0 {
		goto w
	}
	i = e
x:
	aM = m.G1
	if aM == 0 {
		goto y
	}
	W = b
	X = d
z:
	u = W
	v = i
	n = X
b:
	aP = m.G1
	if aP == 0 {
		goto A
	}
	B = u
	Y = v
	Z = n
B:
	aQ = m.G1
	if aQ == 0 {
		goto C
	}
	C = B
D:
	aS = m.G1
	if base.B2i32(aS == 0)|base.B2i32(p == 2) != 0 {
		goto E
	}
F:
	aU = m.G1
	if aU == 0 {
		goto G
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 16
	ae = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b = af
	g = ai
	H = ag
	I = ah
	goto e
c:
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = G
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 4
	a0 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(w))) = D
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = k
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 16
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
	p = ap
	goto g
h:
	ar = m.G0
	J = ar - 16
	m.G0 = J
	q = base.B2i32(b == 0)
	k = J
	goto i
j:
	l = g
	h = q
	P = j
	goto q
k:
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	f = aw
	goto l
m:
	ax = *(*int32)(unsafe.Add(a, uint32(f+68)))
	y = ax & 16777215
	goto n
o:
	az = *(*int32)(unsafe.Add(a, uint32(y<<4)+uint32(_consts[20])))
	O = az
	goto p
r:
	Q = as
	goto s
t:
	aC = m.G1
	R = 0
	if base.B2i32(aC == R)|base.B2i32(p == R) != 0 {
		goto H
	}
	s = l
I:
	aF = m.G1
	if aF == 0 {
		goto J
	}
	T = s
K:
	t = T
	goto u
H:
	m.StepsLeft = c - 1
	aD = Fn4572(m, l)
	a = m.M
	c = m.StepsLeft
	aE = m.G1
	if aE == 1 {
		D = b
		E = l
		F = h
		G = 0
		goto c
	}
	s = aD
	goto I
J:
	S = base.B2i32(s < 0)
	if s < 0 {
		e = S
		d = h
		goto a
	}
	T = S
	goto K
v:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	z = aH & 1
	if z != 0 {
		u = z
		v = t
		n = h
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	u = z
	v = t
	n = aI
	goto b
w:
	m.StepsLeft = c - 1
	aK = Fn4578(m, b)
	a = m.M
	c = m.StepsLeft
	U = 1
	aL = m.G1
	if aL == U {
		D = b
		E = e
		F = d
		G = U
		goto c
	}
	i = aK
	goto x
y:
	if i < 0 {
		B = b
		Y = i
		Z = d
		goto B
	}
	A = i & 16777215
	aN = *(*int32)(unsafe.Add(a, _consts[19]))
	if aN <= A {
		u = A
		v = i
		n = 0
		goto b
	}
	V = A << 4
	aO = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[20])))
	W = V + 28494916
	X = aO
	goto z
A:
	m.G0 = k + 16
	m.StepsLeft = c
	return n
C:
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	aR = *(*int32)(unsafe.Add(a, _consts[7]))
	C = aR
	goto D
E:
	m.StepsLeft = c - 1
	Fn5048(m, C, 25387849, k)
	a = m.M
	c = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		D = C
		E = Y
		F = Z
		G = 2
		goto c
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aN = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = aN
	bX = *(*int32)(unsafe.Add(a, uint32(aN+8)))
	m.StepsLeft = b - 1
	bY = Fn10793(m, bX)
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
	aO = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = aO
	b1 = *(*int32)(unsafe.Add(a, uint32(aO+8)))
	m.StepsLeft = b - 1
	aP = Fn10817(m, b1)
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
	b4 = Fn9966(m, B)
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
	ag = 2258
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
	cp = Fn5259(m)
	a = m.M
	b = m.StepsLeft
	ah = cp
	goto T
U:
	m.StepsLeft = b - 1
	cr = Fn4882(m, D, ad, ae, af, ag, ah)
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
	cZ = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	c0 = Fn5767(m, 24)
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
	c3 = Fn5614(m, u, 8199, 24)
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
	a8 = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = a8
	K = a8
	goto aj
ak:
	m.StepsLeft = b - 1
	c8 = Fn5613(m, K, J, 7, 24)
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
	dc = Fn5711(m, 0, 4)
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
	bh = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = bh
	ds = *(*int32)(unsafe.Add(a, uint32(bh+8)))
	m.StepsLeft = b - 1
	dt = Fn10792(m, ds)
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
	x = 2255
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
	dR = Fn8062(m, x, au, bn, -1)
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
	bo = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = bo
	aA = y + 8
	aB = bo
	goto aJ
aK:
	m.StepsLeft = b - 1
	dV = Fn11053(m, 5030, aA, az, aB)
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
	ef = Fn11045(m, aI)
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
func Fn4969(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var w, Y, Z, aa, ab, ac, o, ad, ae, af, ag, ah, c, f, x, L int32
	var d, ai, aj, ak, al, am, an, ao, e, ap, g, aq, y, z, p, ar int32
	var N, as, O, at, au, av, P, A, aw, Q, R, D, q, h, ax, B int32
	var E, F, ay, S, az, aA, T, aB, U, aC, r, G, C, aD, aE, aF int32
	var aG, s, t, u, aH, aI, aJ, H, I, J, aK, aL, aM, V, W, X int32
	var aN, aO, K, aP, aQ, aR, i, j, k, l, n, aS, aT, aU, aV, aW int32
	var aX, v, aY, aZ, a0 int32
	w = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	c = l0
	f = l1
	x = w
	L = w
	d = w
e:
	ai = m.G1
	if ai == 2 {
		goto f
	}
	e = w
g:
	ap = m.G1
	if ap != 0 {
		goto h
	}
	g = base.B2i32(c == 0)
i:
	aq = m.G1
	if aq == 0 {
		goto j
	}
	z = x
	p = g
k:
	ar = m.G1
	if p != 0 {
		goto l
	}
	N = 1
m:
	if N != 0 {
		goto n
	}
	A = z
o:
	aw = m.G1
	if aw == 0 {
		goto p
	}
	D = A
	q = p
	h = d
q:
	ax = m.G1
	if ax == 0 {
		goto r
	}
	F = D
s:
	ay = m.G1
	if base.B2i32(ay == 0)|base.B2i32(e == 1) != 0 {
		goto t
	}
u:
	aA = m.G1
	if aA == 0 {
		goto v
	}
	T = F
w:
	aB = m.G1
	if aB == 0 {
		goto x
	}
	G = T
	C = q
y:
	aD = m.G1
	if aD == 0 {
		goto z
	}
A:
	aE = m.G1
	if base.B2i32(aE == 0)|base.B2i32(e == 2) != 0 {
		goto B
	}
b:
	aG = m.G1
	if aG == 0 {
		goto C
	}
	s = G
	t = C
	u = h
c:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(e == 3) != 0 {
		goto D
	}
E:
	aJ = m.G1
	if aJ == 0 {
		goto F
	}
	H = s
	I = t
	J = u
G:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(e == 4) != 0 {
		goto H
	}
I:
	aM = m.G1
	if aM == 0 {
		goto J
	}
	V = H
	W = I
	X = J
K:
	aN = m.G1
	if aN == 0 {
		goto L
	}
	K = c
M:
	aP = m.G1
	if base.B2i32(aP == 0)|base.B2i32(e == 5) != 0 {
		goto N
	}
O:
	aR = m.G1
	if aR == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 20
	ac = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(o)+16))
	c = ad
	f = ae
	x = af
	L = ag
	d = ah
	goto e
a:
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = n
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW + 4
	aX = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = l
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 + 20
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
	e = ao
	goto g
h:
	g = L
	goto i
j:
	if g != 0 {
		s = x
		t = g
		u = d
		goto c
	}
	if c&3 != 0 {
		s = x
		t = g
		u = d
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y&2048 != 0 {
		s = y
		t = g
		u = d
		goto c
	}
	z = y
	p = base.B2i32(y&16415 != 16389)
	goto k
l:
	N = ar
	goto m
n:
	as = m.G1
	O = 0
	if base.B2i32(as == O)|base.B2i32(e == O) != 0 {
		goto Q
	}
R:
	au = m.G1
	if au != 0 {
		goto S
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	P = av
T:
	A = P
	goto o
Q:
	m.StepsLeft = b - 1
	Fn9529(m, c)
	a = m.M
	b = m.StepsLeft
	at = m.G1
	if at == 1 {
		i = c
		j = z
		k = p
		l = d
		n = 0
		goto a
	}
	goto R
S:
	P = z
	goto T
p:
	if A&31 != 12 {
		H = A
		I = p
		J = d
		goto G
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	R = Q & -2
	D = R
	q = R
	h = Q
	goto q
r:
	B = D
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 27747544 {
		T = B
		goto w
	}
	E = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if E != 0 {
		B = E
		goto U
	}
	F = E
	goto s
t:
	m.StepsLeft = b - 1
	Fn5088(m, q, 27747544)
	a = m.M
	b = m.StepsLeft
	S = 1
	az = m.G1
	if az == S {
		i = c
		j = F
		k = q
		l = h
		n = S
		goto a
	}
	goto u
v:
	base.Wasm_trap_unreachable()
	for {
	}
x:
	U = c + 20
	if h&1 == 0 {
		goto V
	}
	r = U
W:
	if r == 0 {
		V = r
		W = q
		X = h
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = f
	G = r
	C = base.B2i32(f == 0)
	goto y
V:
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	r = aC
	goto W
z:
	if C != 0 {
		goto b
	}
	if f&3 != 0 {
		goto b
	}
	goto A
B:
	m.StepsLeft = b - 1
	Fn5618(m, c, f)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		i = c
		j = G
		k = C
		l = h
		n = 2
		goto a
	}
	goto b
C:
	m.StepsLeft = b
	return c
D:
	m.StepsLeft = b - 1
	Fn5192(m, c)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		i = c
		j = s
		k = t
		l = u
		n = 3
		goto a
	}
	goto E
F:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn5089(m, c, 25212490)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		i = c
		j = H
		k = I
		l = J
		n = 4
		goto a
	}
	goto I
J:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aO = *(*int32)(unsafe.Add(a, _consts[7]))
	K = aO
	goto M
N:
	m.StepsLeft = b - 1
	Fn5048(m, K, 25212478, 0)
	a = m.M
	b = m.StepsLeft
	aQ = m.G1
	if aQ == 1 {
		i = K
		j = V
		k = W
		l = X
		n = 5
		goto a
	}
	goto O
P:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4984(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, ae, af, ag, ah, ai, s, aj, ak, al, am, an, c, Q, t, u int32
	var R, ao, ap, aq, ar, as, at, au, d, av, aw, S, g, A, ax, ay int32
	var T, U, B, G, h, az, C, H, I, aA, V, aB, aC, J, aD, W int32
	var aE, e, aF, D, aG, X, E, f, i, j, aH, Y, aI, aJ, Z, aK int32
	var aa, aL, ab, ac, F, aM, aN, ad, aO, aP, v, aQ, aR, aS, aT, k int32
	var w, x, y, aU, aV, aW, K, L, N, O, aX, aY, P, aZ, a0, a1 int32
	var l, n, o, p, q, a2, a3, a4, a5, a6, a7, z, a8, a9, ba int32
	_ = aR
	r = 0
	ae = m.G1
	if ae == 2 {
		goto d
	}
	c = l0
	Q = r
	t = r
	u = r
	R = r
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	d = r
g:
	av = m.G1
	if av == 0 {
		goto h
	}
	g = Q
	A = R
i:
	ax = m.G1
	if ax == 0 {
		goto j
	}
	B = g
	G = t
	h = u
k:
	az = m.G1
	if az == 0 {
		goto l
	}
	I = G
m:
	aA = m.G1
	V = 0
	if base.B2i32(aA == V)|base.B2i32(d == V) != 0 {
		goto n
	}
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
	J = I
q:
	aD = m.G1
	if aD == 0 {
		goto r
	}
	E = c
	f = B
	i = J
	j = h
s:
	aH = m.G1
	if j != 0 {
		goto t
	}
	Y = 1
u:
	if Y != 0 {
		goto v
	}
	ac = E
w:
	F = ac
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = m.G1
	if aM == 0 {
		goto y
	}
z:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(d == 2) != 0 {
		goto A
	}
	v = F
B:
	aQ = m.G1
	if base.B2i32(aQ == 0)|base.B2i32(d == 3) != 0 {
		goto C
	}
D:
	aT = m.G1
	if aT == 0 {
		F = v
		goto x
	}
	k = v
	w = f
	x = i
	y = j
b:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(d == 4) != 0 {
		goto E
	}
F:
	aW = m.G1
	if aW == 0 {
		goto G
	}
	K = k
	L = w
	N = x
	O = y
c:
	aX = m.G1
	if aX == 0 {
		goto H
	}
	P = K
I:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(d == 5) != 0 {
		goto J
	}
K:
	a1 = m.G1
	if a1 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = m.G2
	ag = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ah - 20
	ai = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+8))
	al = *(*int32)(unsafe.Add(a, uint32(s)+12))
	am = *(*int32)(unsafe.Add(a, uint32(s)+16))
	an = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c = aj
	Q = an
	t = ak
	u = al
	R = am
	goto e
a:
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = q
	a4 = m.G2
	a5 = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a6 + 4
	a7 = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = A
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba + 20
	m.StepsLeft = b
	return 0
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	d = au
	goto g
h:
	aw = m.G0
	S = aw - 16
	m.G0 = S
	g = base.B2i32(c == 0)
	A = S
	goto i
j:
	if g != 0 {
		k = c
		w = g
		x = t
		y = u
		goto b
	}
	if c&3 != 0 {
		k = c
		w = g
		x = t
		y = u
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay&31 != 12 {
		k = c
		w = g
		x = t
		y = u
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+16)))
	U = T & -2
	B = U
	G = U
	h = T
	goto k
l:
	C = G
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if C == 27747988 {
		J = C
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(C+52)))
	if H != 0 {
		C = H
		goto M
	}
	I = H
	goto m
n:
	m.StepsLeft = b - 1
	Fn5088(m, B, 27747988)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		l = c
		n = B
		o = I
		p = h
		q = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	W = c + 20
	if h&1 == 0 {
		goto N
	}
	e = W
O:
	aF = base.B2i32(e == 0)
	if e == 0 {
		K = aF
		L = e
		N = J
		O = h
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+4)))
	aG = base.B2i32(D == 10)
	if D == 10 {
		K = aG
		L = e
		N = D
		O = h
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	E = 2
	f = X
	i = D
	j = base.B2i32(X == 10)
	goto s
N:
	aE = *(*int32)(unsafe.Add(a, uint32(W)))
	e = aE
	goto O
t:
	Y = aH
	goto u
v:
	aI = m.G1
	if base.B2i32(aI == 0)|base.B2i32(d == 1) != 0 {
		goto P
	}
	aa = E
Q:
	aL = m.G1
	if aL != 0 {
		goto R
	}
	ab = f
S:
	ac = ab
	goto w
P:
	m.StepsLeft = b - 1
	aJ = Fn11045(m, f)
	a = m.M
	b = m.StepsLeft
	Z = 1
	aK = m.G1
	if aK == Z {
		l = E
		n = f
		o = i
		p = j
		q = Z
		goto a
	}
	aa = aJ
	goto Q
R:
	ab = aa
	goto S
y:
	*(*int32)(unsafe.Add(a, uint32(A))) = F
	goto z
A:
	ad = 1
	m.StepsLeft = b - 1
	aO = Fn10846(m, i, 3569, ad, A)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == ad {
		l = F
		n = f
		o = i
		p = j
		q = 2
		goto a
	}
	v = aO
	goto B
C:
	m.StepsLeft = b - 1
	aR = Fn11045(m, v)
	a = m.M
	b = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		l = v
		n = f
		o = i
		p = j
		q = 3
		goto a
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn5089(m, k, 25219233)
	a = m.M
	b = m.StepsLeft
	aV = m.G1
	if aV == 1 {
		l = k
		n = w
		o = x
		p = y
		q = 4
		goto a
	}
	goto F
G:
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aY = *(*int32)(unsafe.Add(a, _consts[7]))
	P = aY
	goto I
J:
	m.StepsLeft = b - 1
	Fn5048(m, P, 25219198, 0)
	a = m.M
	b = m.StepsLeft
	a0 = m.G1
	if a0 == 1 {
		l = P
		n = L
		o = N
		p = O
		q = 5
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if J == 27747608 {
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
	Fn5088(m, A, 27747608)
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
	aa = Fn4006(m, y, z)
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
	aU = Fn7419(m, o)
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
	bi = Fn4186(m, D, O, O)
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
	Fn3993(m, y, z, F)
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
	Fn5089(m, r, 25166915)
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
func Fn5061(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, bD, bE, bF, bG, bH, s, bI, bJ, bK, bL, bM, j, q, aJ, aK int32
	var aa, bN, bO, bP, bQ, bR, bS, bT, f, bU, bV, aL, bW, y, g, bX int32
	var aM, bY, bZ, b0, b1, b2, b3, b4, z, b5, b6, b7, b8, b9, ca, cb int32
	var cc, aN, aO, cd, ce, aP, cf, cg, ch, ci, cj, ck, aQ, cl, cm, cn int32
	var co, cp, aR, cq, A, cr, cs, d, ct, cu, cv, cw, cx, cy, aS, cz int32
	var cA, ab, B, cB, cC, cD, cE, cF, cG, cH, cI, aT, ac, cJ, cK, C int32
	var cL, aU, cM, aV, cN, cO, cP, cQ, cR, cS, aW, cT, cU, cV, aX, aY int32
	var cW, r, cX, cY, aZ, a0, cZ, ad, c0, c1, c2, c3, c4, ae, c5, c6 int32
	var c7, af, a1, a2, c8, c9, da, db, dc, dd, de, a3, df, dg, ag, dh int32
	var D, ah, E, di, a4, dj, dk, ai, dl, dm, a5, dn, do, dp, dq, dr int32
	var ds, aj, dt, du, dv, a6, dw, F, dx, a7, a8, a9, dy, dz, dA, G int32
	var H, I, dB, dC, dD, dE, dF, dG, J, dH, dI, dJ, dK, K, ak, al int32
	var am, dL, dM, dN, dO, dP, dQ, dR, dS, ba, bb, dT, dU, bc, dV, dW int32
	var dX, dY, dZ, d0, d1, L, d2, d3, d4, bd, d5, be, d6, N, t, an int32
	var d7, d8, O, d9, ea, eb, ec, ed, P, ee, ef, eg, eh, c, bf, ao int32
	var u, ei, ej, ek, el, em, en, eo, Q, ep, R, eq, er, bg, S, T int32
	var es, bh, et, eu, e, ev, U, ew, ex, bi, V, W, ey, ez, bj, eA int32
	var bk, eB, eC, bl, bm, bn, bo, bp, eD, bq, br, bs, bt, eE, eF, ap int32
	var eG, eH, eI, aq, ar, as, at, au, eJ, eK, eL, eM, eN, eO, X, eP int32
	var eQ, eR, bu, eS, v, eT, eU, Y, eV, eW, eX, bv, eY, eZ, e0, av int32
	var aw, ax, e1, bw, Z, e2, e3, e4, e5, e6, h, e7, e8, e9, fa, fb int32
	var fc, fd, fe, ay, az, aA, aB, aC, bx, by, bz, ff, fg, fh, fi, fj int32
	var fk, fl, bA, fm, fn, aD, aE, fo, fp, bB, aF, aG, aH, aI, fq, bC int32
	var fr, fs, ft, fu, fv, fw, fx, fy, fz, i, fA, fB, fC, fD, fE, k int32
	var l, n, o, p, fF, fG, fH, fI, fJ, fK, w, fL, fM, fN int32
	_ = fr
	x = 0
	bD = m.G1
	if bD == 2 {
		goto l
	}
	j = l0
	q = l1
	aJ = x
	aK = x
	aa = x
m:
	bN = m.G1
	if bN == 2 {
		goto n
	}
	f = x
o:
	bU = m.G1
	if bU == 0 {
		goto p
	}
	y = aJ
	g = aK
q:
	bX = m.G1
	aM = 0
	if base.B2i32(bX == aM)|base.B2i32(f == aM) != 0 {
		goto r
	}
	A = y
s:
	cr = m.G1
	if cr == 0 {
		goto t
	}
	d = aa
u:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	r = A
w:
	cX = m.G1
	cY = m.G1
	if cY != 0 {
		goto x
	}
	aZ = base.B2i32(r == 0)
y:
	if aZ != 0 {
		goto z
	}
	a0 = 1
A:
	if a0 != 0 {
		goto B
	}
	a9 = r
C:
	dy = m.G1
	if dy == 0 {
		goto D
	}
	G = j
	H = q
	I = a9
E:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(f == 3) != 0 {
		goto F
	}
	be = G
G:
	d6 = m.G1
	if d6 == 0 {
		goto c
	}
	N = be
	t = H
	an = I
H:
	d7 = m.G1
	if d7 == 0 {
		goto I
	}
J:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(f == 4) != 0 {
		goto K
	}
	v = N
L:
	eT = m.G1
	if eT == 0 {
		goto M
	}
	Y = an
N:
	eV = m.G1
	if base.B2i32(eV == 0)|base.B2i32(f == 5) != 0 {
		goto O
	}
	bv = v
P:
	eY = m.G1
	if eY == 0 {
		goto Q
	}
	av = bv
	aw = t
	ax = Y
R:
	e1 = m.G1
	if base.B2i32(e1 == 0)|base.B2i32(f == 6) != 0 {
		goto S
	}
c:
	fE = m.G1
	if fE == 0 {
		goto T
	}
U:
	m.StepsLeft = b
	return
l:
	bE = m.G2
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bG - 20
	bH = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bL = *(*int32)(unsafe.Add(a, uint32(s)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = bI
	q = bM
	aJ = bJ
	aK = bK
	aa = bL
	goto m
a:
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fG))) = p
	fH = m.G2
	fI = m.G2
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(fH))) = fJ + 4
	fK = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(fK)))
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = o
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 20
	m.StepsLeft = b
	return
n:
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ - 4
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	f = bT
	goto o
p:
	bV = m.G0
	aL = bV - 16
	m.G0 = aL
	bW = *(*int32)(unsafe.Add(a, _consts[45]))
	y = bW
	g = aL
	goto q
r:
	bY = m.G1
	if bY == 2 {
		goto V
	}
	z = y
W:
	b5 = m.G1
	b6 = m.G1
	if b6 == 2 {
		goto X
	}
	aN = 0
Y:
	if base.B2i32(b5 == 0)|base.B2i32(aN == 0) != 0 {
		goto Z
	}
	aP = z
aa:
	cf = m.G1
	if cf == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	cq = m.G1
	if cq == 1 {
		k = j
		l = q
		n = y
		o = aa
		p = 0
		goto a
	}
	A = aR
	goto s
V:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 4
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	z = b4
	goto W
ac:
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = 0
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aQ = 4
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck + aQ
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = z
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + aQ
	aR = 0
	goto d
X:
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 - 4
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	aN = cc
	goto Y
Z:
	aO = 1
	m.StepsLeft = b - 1
	cd = Fn4414(m, z, aO, 10)
	a = m.M
	b = m.StepsLeft
	ce = m.G1
	if ce == aO {
		goto ac
	}
	aP = cd
	goto aa
ab:
	aR = aP
	goto d
t:
	cs = *(*int32)(unsafe.Add(a, _consts[46]))
	d = cs
	goto u
v:
	cu = m.G1
	if cu == 2 {
		goto ad
	}
	ab = A
	B = d
ae:
	cB = m.G1
	cC = m.G1
	if cC == 2 {
		goto af
	}
	aT = 0
ag:
	if base.B2i32(cB == 0)|base.B2i32(aT == 0) != 0 {
		goto ah
	}
	C = B
ai:
	cL = m.G1
	if cL == 0 {
		goto aj
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aY = 1
	cW = m.G1
	if cW == aY {
		k = j
		l = q
		n = A
		o = d
		p = aY
		goto a
	}
	r = aX
	goto w
ad:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 8
	cy = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(aS)))
	cA = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	ab = cz
	B = cA
	goto ae
ak:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = ac
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = ab
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = B
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 8
	aX = 0
	goto e
af:
	cD = m.G2
	cE = m.G2
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cF - 4
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	aT = cI
	goto ag
ah:
	ac = 0
	m.StepsLeft = b - 1
	cJ = Fn10909(m, ab, B, ac, ac)
	a = m.M
	b = m.StepsLeft
	cK = m.G1
	if cK == 1 {
		goto ak
	}
	C = cJ
	goto ai
aj:
	if C == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if aU == 0 {
		goto f
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if cM&15 != 7 {
		aV = C
		goto al
	}
f:
	aV = 0
al:
	aX = aV
	goto e
x:
	aZ = d
	goto y
z:
	a0 = cX
	goto A
B:
	cZ = m.G1
	if base.B2i32(cZ == 0)|base.B2i32(f == 2) != 0 {
		goto am
	}
	F = r
an:
	dx = m.G1
	if dx == 0 {
		goto ao
	}
	a8 = F
ap:
	a9 = a8
	goto C
am:
	ad = 0
	c0 = m.G1
	if c0 == 2 {
		goto aq
	}
	af = r
	a1 = ad
	a2 = ad
ar:
	c8 = m.G1
	if c8 == 2 {
		goto as
	}
	a3 = ad
at:
	df = m.G1
	if df == 0 {
		goto au
	}
	D = af
	ah = a1
	E = a2
av:
	di = m.G1
	a4 = 0
	if base.B2i32(di == a4)|base.B2i32(a3 == a4) != 0 {
		goto aw
	}
	ai = D
ax:
	dl = m.G1
	if dl == 0 {
		goto ay
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dw = m.G1
	if dw == 1 {
		k = j
		l = q
		n = r
		o = d
		p = 2
		goto a
	}
	F = a6
	goto an
aq:
	c1 = m.G2
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c3 - 12
	c4 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(c4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	c6 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	af = c5
	a1 = c7
	a2 = c6
	goto ar
az:
	dn = m.G2
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(do))) = 0
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 4
	ds = m.G2
	aj = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = D
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = ah
	dt = m.G2
	du = m.G2
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	*(*int32)(unsafe.Add(a, uint32(dt))) = dv + 12
	a6 = 0
	goto g
as:
	c9 = m.G2
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(c9))) = db - 4
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	a3 = de
	goto at
au:
	dg = m.G0
	ag = dg - 16
	m.G0 = ag
	dh = *(*int32)(unsafe.Add(a, uint32(af+8)))
	D = dh
	ah = ag + 12
	E = ag
	goto av
aw:
	m.StepsLeft = b - 1
	dj = Fn8075(m, D, ah)
	a = m.M
	b = m.StepsLeft
	dk = m.G1
	if dk == 1 {
		goto az
	}
	ai = dj
	goto ax
ay:
	dm = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.G0 = E + 16
	if ai != dm {
		goto aA
	}
	a5 = 0
aB:
	a6 = a5 ^ ai
	goto g
aA:
	a5 = -1
	goto aB
ao:
	a7 = base.B2i32(F != 1)
	if F != 1 {
		N = j
		t = q
		an = a7
		goto H
	}
	a8 = a7
	goto ap
D:
	dz = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = j
	dA = *(*int32)(unsafe.Add(a, _consts[46]))
	G = dA
	H = g + 12
	I = dz
	goto E
F:
	dC = m.G1
	if dC == 2 {
		goto aC
	}
	K = I
	ak = G
	al = 1
	am = H
aD:
	dL = m.G1
	dM = m.G1
	if dM == 2 {
		goto aE
	}
	ba = 0
aF:
	if base.B2i32(dL == 0)|base.B2i32(ba == 0) != 0 {
		goto aG
	}
	bc = K
aH:
	dV = m.G1
	if dV == 0 {
		goto aI
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	d5 = m.G1
	if d5 == 1 {
		k = G
		l = H
		n = I
		o = d
		p = 3
		goto a
	}
	be = bd
	goto G
aC:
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
	K = dH
	ak = dI
	al = dJ
	am = dK
	goto aD
aJ:
	dW = m.G2
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = 0
	dY = m.G2
	dZ = m.G2
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = d0 + 4
	d1 = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(d1)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = am
	d2 = m.G2
	d3 = m.G2
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	*(*int32)(unsafe.Add(a, uint32(d2))) = d4 + 16
	bd = 0
	goto h
aE:
	dN = m.G2
	dO = m.G2
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dP - 4
	dQ = m.G2
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	ba = dS
	goto aF
aG:
	bb = 1
	m.StepsLeft = b - 1
	dT = Fn10879(m, K, ak, al, am, bb)
	a = m.M
	b = m.StepsLeft
	dU = m.G1
	if dU == bb {
		goto aJ
	}
	bc = dT
	goto aH
aI:
	bd = bc
	goto h
I:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = N
	goto J
K:
	O = 0
	d9 = m.G1
	if d9 == 2 {
		goto aK
	}
	c = 1
	bf = O
	ao = O
	u = O
aL:
	ei = m.G1
	if ei == 2 {
		goto aM
	}
	Q = O
aN:
	ep = m.G1
	if ep != 0 {
		goto aO
	}
	R = base.B2i32(c < 0)
aP:
	eq = m.G1
	if eq == 0 {
		goto aQ
	}
	S = R
	T = ao
aR:
	es = m.G1
	bh = 0
	if base.B2i32(es == bh)|base.B2i32(Q == bh) != 0 {
		goto aS
	}
	e = S
aT:
	ev = m.G1
	if ev == 0 {
		goto aU
	}
	U = T
aV:
	ew = m.G1
	if ew == 0 {
		goto aW
	}
	V = U
	W = u
aX:
	ey = m.G1
	if base.B2i32(ey == 0)|base.B2i32(Q == 1) != 0 {
		goto aY
	}
	bk = c
aZ:
	eB = m.G1
	if eB == 0 {
		goto a0
	}
	bm = bk
a1:
	bn = bm
	bo = V
	bp = W
a2:
	eD = m.G1
	if eD == 0 {
		goto a3
	}
	bq = bn
	br = e
	bs = bo
	bt = bp
a4:
	eE = m.G1
	if eE == 0 {
		goto a5
	}
	ap = bq
a6:
	eG = m.G1
	if base.B2i32(eG == 0)|base.B2i32(Q == 2) != 0 {
		goto a7
	}
a8:
	eI = m.G1
	if eI == 0 {
		goto a9
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eS = m.G1
	if eS == 1 {
		k = N
		l = t
		n = an
		o = d
		p = 4
		goto a
	}
	v = bu
	goto L
aK:
	ea = m.G2
	eb = m.G2
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	*(*int32)(unsafe.Add(a, uint32(ea))) = ec - 16
	ed = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(ed)))
	ee = *(*int32)(unsafe.Add(a, uint32(P)))
	ef = *(*int32)(unsafe.Add(a, uint32(P)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(P)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(P)+4))
	c = ee
	bf = eh
	ao = ef
	u = eg
	goto aL
b:
	eJ = m.G2
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	*(*int32)(unsafe.Add(a, uint32(eK))) = au
	eL = m.G2
	eM = m.G2
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = eN + 4
	eO = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(eO)))
	*(*int32)(unsafe.Add(a, uint32(X))) = aq
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = as
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = at
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR + 16
	bu = 0
	goto i
aM:
	ej = m.G2
	ek = m.G2
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(ej))) = el - 4
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	Q = eo
	goto aN
aO:
	R = bf
	goto aP
aQ:
	if R != 0 {
		bq = c
		br = R
		bs = ao
		bt = u
		goto a4
	}
	er = *(*int32)(unsafe.Add(a, _consts[25]))
	if 4 < uint32(c) {
		goto j
	}
	if uint32(c) <= 2 {
		goto j
	}
	bg = c<<3 + 20
ba:
	S = er
	T = bg
	goto aR
j:
	bg = 40
	goto ba
aS:
	m.StepsLeft = b - 1
	et = Fn5614(m, S, 8, T)
	a = m.M
	b = m.StepsLeft
	eu = m.G1
	if eu == 1 {
		aq = c
		ar = S
		as = T
		at = u
		au = 0
		goto b
	}
	e = et
	goto aT
aU:
	*(*int64)(unsafe.Add(a, uint32(e+12))) = 2
	U = base.B2i32(uint32(c) < 5)
	goto aV
aW:
	if U != 0 {
		bn = c
		bo = U
		bp = u
		goto a2
	}
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	if ex&16777216 != 0 {
		goto bb
	}
	bi = 27749984
bc:
	V = e + 16
	W = bi
	goto aX
bb:
	bi = 27749872
	goto bc
aY:
	m.StepsLeft = b - 1
	ez = Fn9379(m, V, W, c)
	a = m.M
	b = m.StepsLeft
	bj = 1
	eA = m.G1
	if eA == bj {
		aq = c
		ar = e
		as = V
		at = W
		au = bj
		goto b
	}
	bk = ez
	goto aZ
a0:
	eC = *(*int32)(unsafe.Add(a, uint32(e)))
	bl = eC | 32768
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	bm = bl
	goto a1
a3:
	bu = e
	goto i
a5:
	eF = *(*int32)(unsafe.Add(a, _consts[7]))
	ap = eF
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn5048(m, ap, 25356850, 0)
	a = m.M
	b = m.StepsLeft
	eH = m.G1
	if eH == 1 {
		aq = ap
		ar = br
		as = bs
		at = bt
		au = 2
		goto b
	}
	goto a8
a9:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	eU = *(*int32)(unsafe.Add(a, _consts[47]))
	Y = eU
	goto N
O:
	m.StepsLeft = b - 1
	eW = Fn6002(m, v, Y, t)
	a = m.M
	b = m.StepsLeft
	eX = m.G1
	if eX == 1 {
		k = v
		l = t
		n = Y
		o = d
		p = 5
		goto a
	}
	bv = eW
	goto P
Q:
	eZ = *(*int32)(unsafe.Add(a, _consts[46]))
	e0 = *(*int32)(unsafe.Add(a, _consts[45]))
	av = e0
	aw = eZ
	ax = g + 4
	goto R
S:
	bw = 2
	Z = 0
	e2 = m.G1
	if e2 == bw {
		goto bd
	}
	ay = av
	az = aw
	aA = bw
	aB = ax
	aC = 1
	bx = Z
	by = Z
	bz = Z
be:
	ff = m.G1
	if ff == 2 {
		goto bf
	}
	bA = Z
bg:
	fm = m.G1
	if fm == 0 {
		goto bh
	}
	aF = aC
	aG = bx
	aH = by
	aI = bz
bi:
	fq = m.G1
	bC = 0
	if base.B2i32(fq == bC)|base.B2i32(bA == bC) != 0 {
		goto bj
	}
bk:
	ft = m.G1
	if ft == 0 {
		goto bl
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	fD = m.G1
	if fD == 1 {
		k = av
		l = aw
		n = ax
		o = d
		p = 6
		goto a
	}
	goto c
bd:
	e3 = m.G2
	e4 = m.G2
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	*(*int32)(unsafe.Add(a, uint32(e3))) = e5 - 32
	e6 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(e6)))
	e7 = *(*int32)(unsafe.Add(a, uint32(h)))
	e8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fb = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fc = *(*int32)(unsafe.Add(a, uint32(h)+20))
	fd = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fe = *(*int32)(unsafe.Add(a, uint32(h)+28))
	ay = e7
	az = e8
	aA = e9
	aB = fa
	aC = fb
	bx = fe
	by = fc
	bz = fd
	goto be
bm:
	fu = m.G2
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	*(*int32)(unsafe.Add(a, uint32(fv))) = 0
	fw = m.G2
	fx = m.G2
	fy = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fw))) = fy + 4
	fz = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(fz)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aA
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aH
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aI
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aG
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 32
	goto k
bf:
	fg = m.G2
	fh = m.G2
	fi = *(*int32)(unsafe.Add(a, uint32(fh)))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fi - 4
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	bA = fl
	goto bg
bh:
	fn = m.G0
	aD = fn - 16
	m.G0 = aD
	aE = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = aE
	fo = *(*int32)(unsafe.Add(a, uint32(aE+8)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo+12)))
	if aC != 0 {
		goto bn
	}
	bB = 1
bo:
	aF = bB
	aG = fp
	aH = aD
	aI = aE
	goto bi
bn:
	bB = 4
	goto bo
bj:
	m.StepsLeft = b - 1
	fr = Fn11033(m, aI, ay, az, aA, aB, aF, aG)
	a = m.M
	b = m.StepsLeft
	fs = m.G1
	if fs == 1 {
		goto bm
	}
	goto bk
bl:
	m.G0 = aH + 16
	goto k
T:
	m.G0 = g + 16
	goto U
}
func Fn5516(m *base.Module, l0 int32, l1 int32) int32 {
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
	dL = Fn7447(m, l)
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
	Fn9529(m, f)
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
	Fn5192(m, f)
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
		bX = *(*int32)(unsafe.Add(a, _consts[23]))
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
	Fn5048(m, t, 25238196, aq)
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
	Fn10158(m)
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
	b4 = *(*int32)(unsafe.Add(a, _consts[23]))
	F = b4
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5048(m, F, 27750608, 0)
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
	cn = Fn6289(m, d, 0)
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
	K = 2796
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
	cH = Fn10173(m, u, K, L, ay)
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
	cX = *(*int32)(unsafe.Add(a, _consts[23]))
	w = cX
	goto H
I:
	m.StepsLeft = b - 1
	Fn5048(m, w, 25248928, 0)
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
	c2 = *(*int32)(unsafe.Add(a, _consts[13]))
	c3 = *(*int32)(unsafe.Add(a, uint32(c+24)))
	O = c2
	P = c3
	goto N
O:
	c5 = m.G1
	if c5 == 2 {
		goto aR
	}
	x = 25261065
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
	dl = Fn5184(m, x, R, S)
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
	Fn5222(m, U)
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
func Fn5521(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, ah, ai, aj, ak, al, k, am, an, ao, ap, aq, d, c, e, R int32
	var f, ar, as, at, au, av, aw, ax, i, ay, az, l, S, aA, T, aB int32
	var aC, n, aD, aE, U, V, J, g, h, aF, A, K, L, aG, W, aH int32
	var aI, o, aJ, X, aK, p, aL, Y, Z, B, N, C, D, aM, E, O int32
	var P, aN, aO, aP, aa, aQ, Q, aR, ab, ac, ad, ae, af, ag, aS, j int32
	var q, r, s, aT, aU, aV, F, G, H, I, aW, aX, aY, t, u, v int32
	var w, x, aZ, a0, a1, a2, a3, a4, y, a5, a6, a7 int32
	z = 0
	ah = m.G1
	if ah == 2 {
		goto d
	}
	d = l0
	c = l1
	e = z
	R = z
	f = z
e:
	ar = m.G1
	if ar == 2 {
		goto f
	}
	i = z
g:
	ay = m.G1
	az = m.G1
	if az != 0 {
		goto h
	}
	l = base.B2i32(d == c)
i:
	if l != 0 {
		goto j
	}
	S = 1
k:
	if S != 0 {
		goto l
	}
	ad = c
	ae = e
	af = l
	ag = f
m:
	aS = m.G1
	if aS == 0 {
		goto n
	}
	j = ad
	q = ae
	r = af
	s = ag
b:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 3) != 0 {
		goto o
	}
p:
	aV = m.G1
	if aV == 0 {
		goto q
	}
	F = j
	G = q
	H = r
	I = s
c:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(i == 4) != 0 {
		goto r
	}
s:
	aY = m.G1
	if aY == 0 {
		goto t
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ai = m.G2
	aj = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ak - 20
	al = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(al)))
	am = *(*int32)(unsafe.Add(a, uint32(k)))
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d = am
	c = aq
	e = an
	R = ao
	f = ap
	goto e
a:
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = x
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 + 4
	a4 = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = w
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 + 20
	m.StepsLeft = b
	return 0
f:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	i = ax
	goto g
h:
	l = R
	goto i
j:
	S = ay
	goto k
l:
	aA = m.G1
	T = 0
	if base.B2i32(aA == T)|base.B2i32(i == T) != 0 {
		goto u
	}
	n = l
v:
	aD = m.G1
	if aD == 0 {
		goto w
	}
	J = e
	g = n
	h = f
x:
	aF = m.G1
	if aF == 0 {
		goto y
	}
	L = J
z:
	aG = m.G1
	if base.B2i32(aG == 0)|base.B2i32(i == 1) != 0 {
		goto A
	}
B:
	aI = m.G1
	if aI == 0 {
		goto C
	}
	o = L
D:
	aJ = m.G1
	if aJ == 0 {
		goto E
	}
	B = c
	N = o
	C = g
	D = h
F:
	aM = m.G1
	if aM == 0 {
		goto G
	}
	P = N
H:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(i == 2) != 0 {
		goto I
	}
J:
	aP = m.G1
	if aP == 0 {
		goto K
	}
	aa = P
L:
	aQ = m.G1
	if aQ == 0 {
		goto M
	}
	ac = aa
N:
	ad = B
	ae = ac
	af = C
	ag = D
	goto m
u:
	m.StepsLeft = b - 1
	aB = Fn7605(m, d, c)
	a = m.M
	b = m.StepsLeft
	aC = m.G1
	if aC == 1 {
		t = c
		u = e
		v = l
		w = f
		x = 0
		goto a
	}
	n = aB
	goto v
w:
	if c == 0 {
		j = c
		q = e
		r = n
		s = f
		goto b
	}
	if c&3 != 0 {
		j = c
		q = e
		r = n
		s = f
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if aE&31 != 12 {
		j = c
		q = e
		r = n
		s = f
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+16)))
	V = U & -2
	J = V
	g = V
	h = U
	goto x
y:
	A = J
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if A == 27749224 {
		o = A
		goto D
	}
	K = *(*int32)(unsafe.Add(a, uint32(A+52)))
	if K != 0 {
		A = K
		goto O
	}
	L = K
	goto z
A:
	m.StepsLeft = b - 1
	Fn5088(m, g, 27749224)
	a = m.M
	b = m.StepsLeft
	W = 1
	aH = m.G1
	if aH == W {
		t = c
		u = L
		v = g
		w = h
		x = W
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	X = c + 20
	if h&1 == 0 {
		goto P
	}
	p = X
Q:
	if d == 0 {
		F = p
		G = o
		H = g
		I = h
		goto c
	}
	if d&3 != 0 {
		F = p
		G = o
		H = g
		I = h
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if aL&31 != 12 {
		F = p
		G = o
		H = g
		I = h
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d+16)))
	Z = Y & -2
	B = p
	N = Z
	C = Z
	D = Y
	goto F
P:
	aK = *(*int32)(unsafe.Add(a, uint32(X)))
	p = aK
	goto Q
G:
	E = N
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if E == 27749224 {
		aa = E
		goto L
	}
	O = *(*int32)(unsafe.Add(a, uint32(E+52)))
	if O != 0 {
		E = O
		goto R
	}
	P = O
	goto H
I:
	m.StepsLeft = b - 1
	Fn5088(m, C, 27749224)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		t = B
		u = P
		v = C
		w = D
		x = 2
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	Q = d + 20
	if D&1 != 0 {
		goto S
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	ab = aR
T:
	base.MemoryCopy(m, ab, B, int32(152))
	ac = Q
	goto N
S:
	ab = Q
	goto T
n:
	m.StepsLeft = b
	return d
o:
	m.StepsLeft = b - 1
	Fn5089(m, j, 25187572)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		t = j
		u = q
		v = r
		w = s
		x = 3
		goto a
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	Fn5089(m, d, 25187572)
	a = m.M
	b = m.StepsLeft
	aX = m.G1
	if aX == 1 {
		t = F
		u = G
		v = H
		w = I
		x = 4
		goto a
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5647(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aD, aE, aF, aG, aH, v, aI, aJ, aK, d, R, S, aL, aM, aN int32
	var aO, aP, aQ, aR, g, aS, T, U, c, i, V, aT, aU, W, aV, X int32
	var w, Y, aW, Z, x, aa, y, z, aX, ab, aY, aZ, a0, ac, e, j int32
	var a1, h, a2, a3, A, a4, ad, a5, a6, a7, a8, a9, ae, ba, bb, f int32
	var af, bc, bd, be, bf, bg, bh, bi, ag, bj, bk, B, bl, ah, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, ai, bw, bx, by, aj, bz, bA, C int32
	var bB, D, bC, bD, bE, bF, bG, E, bH, bI, bJ, q, ak, al, bK, bL int32
	var bM, bN, bO, bP, bQ, am, bR, an, bS, bT, F, G, bU, ao, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, H, b4, b5, b6, b7, b8, I, b9, r int32
	var ca, cb, ap, cc, cd, ce, cf, cg, aq, ch, ci, s, ar, cj, ck, cl int32
	var cm, cn, co, cp, as, cq, cr, J, cs, at, ct, cu, cv, cw, cx, cy int32
	var cz, cA, au, cB, cC, cD, cE, cF, cG, t, cH, cI, cJ, cK, cL, K int32
	var cM, cN, cO, u, av, aw, cP, cQ, cR, cS, cT, cU, cV, ax, cW, cX int32
	var ay, az, L, k, aA, cY, cZ, c0, N, O, c1, aB, aC, c2, c3, c4 int32
	var c5, c6, c7, c8, c9, da, P, db, dc, dd, de, l, n, o, df, dg int32
	var dh, di, dj, dk, Q, dl, dm, dn int32
	_, _, _, _ = bm, bV, ct, c2
	p = 0
	aD = m.G1
	if aD == 2 {
		goto l
	}
	d = l0
	R = p
	S = p
m:
	aL = m.G1
	if aL == 2 {
		goto n
	}
	g = p
o:
	aS = m.G1
	if aS == 0 {
		goto p
	}
	c = R
	i = S
	V = p
q:
	aT = m.G1
	if aT == 0 {
		goto r
	}
	z = i
s:
	aX = m.G1
	ab = 0
	if base.B2i32(aX == ab)|base.B2i32(g == ab) != 0 {
		goto t
	}
u:
	aZ = m.G1
	if aZ == 0 {
		goto v
	}
	ac = c
w:
	e = ac
	j = z
b:
	a1 = m.G1
	if a1 != 0 {
		goto x
	}
	h = e&31 - 5
y:
	a2 = m.G1
	if a2 == 0 {
		goto z
	}
	A = e
A:
	a4 = m.G1
	if base.B2i32(a4 == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
C:
	bA = m.G1
	if bA == 0 {
		goto D
	}
	C = A
E:
	bB = m.G1
	if base.B2i32(bB == 0)|base.B2i32(g == 2) != 0 {
		goto F
	}
G:
	b8 = m.G1
	if b8 == 0 {
		goto H
	}
	I = C
I:
	b9 = m.G1
	if b9 == 0 {
		goto J
	}
	r = I
K:
	ca = m.G1
	if ca == 0 {
		goto L
	}
M:
	cb = m.G1
	if base.B2i32(cb == 0)|base.B2i32(g == 3) != 0 {
		goto N
	}
O:
	cF = m.G1
	if cF == 0 {
		goto P
	}
Q:
	cG = m.G1
	if base.B2i32(cG == 0)|base.B2i32(g == 4) != 0 {
		goto R
	}
c:
	m.StepsLeft = b
	return
l:
	aE = m.G2
	aF = m.G2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aG - 12
	aH = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(v)+8))
	d = aI
	R = aJ
	S = aK
	goto m
a:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = o
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = d
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = n
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 12
	m.StepsLeft = b
	return
n:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	g = aR
	goto o
p:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = T & 31
	c = T
	i = U
	V = base.B2i32(uint32(U) < 4)
	goto q
r:
	if V != 0 {
		e = c
		j = i
		goto b
	}
	aU = base.B2i32(i != 26)
	if aU == 0 {
		goto S
	}
	if i != 26 {
		goto g
	}
	if c&127002 == 53274 {
		goto g
	}
	if c&131072 != 0 {
		goto T
	}
	Y = 1610612736
U:
	Z = Y
V:
	x = Z & 67633151
	if x != 0 {
		y = x
		goto d
	}
	e = c
	j = x
	goto b
d:
	z = y
	goto s
W:
	aa = base.B2i32(c&131072 == 0)
	if c&131072 == 0 {
		e = c
		j = aa
		goto b
	}
	y = aa
	goto d
S:
	if c&127007 == 53274 {
		goto W
	}
	if c&127002 != 53274 {
		goto X
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d+8)))
	X = aV
Y:
	w = X & 67633151
	if w != 0 {
		y = w
		goto d
	}
	e = c
	j = w
	goto b
X:
	if c&131072 != 0 {
		goto Z
	}
	W = 1610612736
aa:
	X = W
	goto Y
Z:
	W = 1879048193
	goto aa
g:
	aW = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Z = aW
	goto V
T:
	Y = 1879048193
	goto U
t:
	m.StepsLeft = b - 1
	Fn10643(m, d)
	a = m.M
	b = m.StepsLeft
	aY = m.G1
	if aY == 1 {
		l = c
		n = z
		o = 0
		goto a
	}
	goto u
v:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = a0
	goto w
x:
	h = j
	goto y
z:
	switch h {
	case 0:
	default:
		goto c
	case 15:
		C = e
		goto E
	case 21:
		I = e
		goto I
	}
	a3 = base.B2i32(e&536870912 == 0)
	if e&536870912 == 0 {
		goto c
	}
	A = a3
	goto A
B:
	ad = 0
	a5 = m.G1
	if a5 == 2 {
		goto ab
	}
	f = d
	af = ad
ac:
	bc = m.G1
	if bc == 2 {
		goto ad
	}
	ag = ad
ae:
	bj = m.G1
	if bj == 0 {
		goto af
	}
	B = af
ag:
	bl = m.G1
	ah = 0
	if base.B2i32(bl == ah)|base.B2i32(ag == ah) != 0 {
		goto ah
	}
ai:
	bo = m.G1
	if bo == 0 {
		goto aj
	}
h:
	aj = 1
	bz = m.G1
	if bz == aj {
		l = A
		n = h
		o = aj
		goto a
	}
	goto C
ab:
	a6 = m.G2
	a7 = m.G2
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a8 - 8
	a9 = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	bb = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	f = ba
	af = bb
	goto ac
ak:
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(br))) = 0
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 4
	bv = m.G2
	ai = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = f
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = B
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 8
	goto h
ad:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 4
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	ag = bi
	goto ae
af:
	bk = *(*int32)(unsafe.Add(a, _consts[48]))
	B = bk
	goto ag
ah:
	m.StepsLeft = b - 1
	bm = Fn9465(m, B, f)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		goto ak
	}
	goto ai
aj:
	if f == 0 {
		goto i
	}
	if f&3 != 0 {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = bp & -536870913
i:
	goto h
D:
	m.StepsLeft = b
	return
F:
	D = 0
	bC = m.G1
	if bC == 2 {
		goto al
	}
	q = d
	ak = D
	al = D
am:
	bK = m.G1
	if bK == 2 {
		goto an
	}
	am = D
ao:
	bR = m.G1
	if bR == 0 {
		goto ap
	}
	F = ak
	G = al
aq:
	bU = m.G1
	ao = 0
	if base.B2i32(bU == ao)|base.B2i32(am == ao) != 0 {
		goto ar
	}
as:
	bX = m.G1
	if bX == 0 {
		goto at
	}
e:
	b7 = m.G1
	if b7 == 1 {
		l = C
		n = h
		o = 2
		goto a
	}
	goto G
al:
	bD = m.G2
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bF - 12
	bG = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(E)))
	bI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(E)+8))
	q = bH
	ak = bJ
	al = bI
	goto am
au:
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 0
	b0 = m.G2
	b1 = m.G2
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b2 + 4
	b3 = m.G2
	H = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(H))) = q
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = F
	b4 = m.G2
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = b6 + 12
	goto e
an:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	am = bQ
	goto ao
ap:
	an = q + 16
	bS = *(*int32)(unsafe.Add(a, uint32(an)))
	if bS == 0 {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, _consts[49]))
	F = an
	G = bT
	goto aq
ar:
	m.StepsLeft = b - 1
	bV = Fn9465(m, G, q)
	a = m.M
	b = m.StepsLeft
	bW = m.G1
	if bW == 1 {
		goto au
	}
	goto as
at:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	goto e
H:
	m.StepsLeft = b
	return
J:
	r = int32(uint32(I)>>12)&31 - 6
	goto K
L:
	switch r {
	case 0:
		goto Q
	default:
		goto c
	case 4:
	}
	goto M
N:
	ap = 0
	cc = m.G1
	if cc == 2 {
		goto av
	}
	s = d
	ar = ap
aw:
	cj = m.G1
	if cj == 2 {
		goto ax
	}
	as = ap
ay:
	cq = m.G1
	if cq == 0 {
		goto az
	}
	J = ar
aA:
	cs = m.G1
	at = 0
	if base.B2i32(cs == at)|base.B2i32(as == at) != 0 {
		goto aB
	}
j:
	cE = m.G1
	if cE == 1 {
		l = r
		n = h
		o = 3
		goto a
	}
	goto O
av:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 8
	cg = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(aq)))
	ci = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	s = ch
	ar = ci
	goto aw
aC:
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = 0
	cx = m.G2
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cz + 4
	cA = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(cA)))
	*(*int32)(unsafe.Add(a, uint32(au))) = s
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = J
	cB = m.G2
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cD + 8
	goto j
ax:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	as = cp
	goto ay
az:
	cr = *(*int32)(unsafe.Add(a, _consts[6]))
	J = cr + 628
	goto aA
aB:
	m.StepsLeft = b - 1
	ct = Fn9412(m, J, s, 5006, s)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		goto aC
	}
	goto j
P:
	m.StepsLeft = b
	return
R:
	t = 0
	cH = m.G1
	if cH == 2 {
		goto aD
	}
	u = d
	av = t
	aw = t
aE:
	cP = m.G1
	if cP == 2 {
		goto aF
	}
	ax = t
aG:
	cW = m.G1
	if cW == 0 {
		goto aH
	}
	L = av
	k = aw
	aA = t
aI:
	cY = m.G1
	if cY == 0 {
		goto aJ
	}
	N = u
	O = L
aK:
	c1 = m.G1
	aB = 0
	if base.B2i32(c1 == aB)|base.B2i32(ax == aB) != 0 {
		goto aL
	}
f:
	c4 = m.G1
	if c4 == 0 {
		goto aM
	}
k:
	de = m.G1
	if de == 1 {
		l = r
		n = h
		o = 4
		goto a
	}
	goto c
aD:
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK - 12
	cL = m.G2
	K = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(K)))
	cN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	cO = *(*int32)(unsafe.Add(a, uint32(K)+8))
	u = cM
	av = cO
	aw = cN
	goto aE
aN:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = aC
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	P = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(P))) = N
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = O
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 12
	goto k
aF:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	ax = cV
	goto aG
aH:
	cX = m.G0
	ay = cX - 16
	m.G0 = ay
	az = *(*int32)(unsafe.Add(a, uint32(u+8)))
	L = az
	k = ay
	aA = base.B2i32(az == 0)
	goto aI
aJ:
	if aA != 0 {
		goto f
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if cZ&16 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = u
	c0 = *(*int32)(unsafe.Add(a, _consts[6]))
	N = c0 + 668
	O = k + 12
	goto aK
aL:
	aC = 0
	m.StepsLeft = b - 1
	c2 = Fn9408(m, N, O, aC)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		goto aN
	}
	goto f
aM:
	m.G0 = k + 16
	goto k
}
func Fn5734(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var g, ai, aj, ak, al, am, h, an, ao, ap, aq, ar, as, at, au, b int32
	var F, G, H, I, J, K, L, av, aw, ax, ay, az, aA, aB, N, aC int32
	var O, P, aD, Q, u, v, w, x, aE, R, S, T, y, z, U, V int32
	var A, p, aF, aG, W, aH, j, l, aI, X, aJ, B, aK, Y, q, r int32
	var aL, Z, aM, aN, k, aO, aP, d, aQ, n, o, aa, ab, aR, C, aS int32
	var D, aT, ac, ad, e, f, aU, E, ae, af, ag, aV, ah, s, aW, aX int32
	var aY, aZ, a0, a1, a2, i, a3, a4, a5 int32
	var t int64
	g = 0
	ai = m.G1
	if ai == 2 {
		goto c
	}
	b = l0
	F = g
	G = g
	H = g
	I = g
	J = g
	K = g
	L = g
d:
	av = m.G1
	if av == 2 {
		goto e
	}
	N = g
f:
	aC = m.G1
	if aC == 0 {
		goto g
	}
	u = F
	v = G
	w = H
	x = J
h:
	aE = m.G1
	if aE == 0 {
		goto i
	}
	S = w
	T = I
	y = K
	z = L
j:
	U = u
	V = v
	A = S
	p = T
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aF = m.G1
	if aF == 0 {
		goto l
	}
	j = U
	l = V
m:
	aI = m.G1
	if aI == 0 {
		goto n
	}
	q = j
	r = l
o:
	aL = m.G1
	Z = 0
	if base.B2i32(aL == Z)|base.B2i32(N == Z) != 0 {
		goto p
	}
	k = q
q:
	aO = m.G1
	if aO == 0 {
		goto r
	}
	ac = k
	ad = r
s:
	e = ac
	f = ad
a:
	aU = m.G1
	if aU == 0 {
		goto t
	}
	ag = e
u:
	aV = m.G1
	if aV != 0 {
		goto v
	}
	ah = 0
w:
	s = ah
b:
	aW = m.G1
	if aW == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 32
	am = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(h)+20))
	as = *(*int32)(unsafe.Add(a, uint32(h)+24))
	at = *(*int32)(unsafe.Add(a, uint32(h)+28))
	au = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = an
	F = au
	G = ao
	H = ap
	I = aq
	J = ar
	K = as
	L = at
	goto d
y:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = z
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 32
	m.StepsLeft = c
	return 0
e:
	aw = m.G2
	ax = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ay - 4
	az = m.G2
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	N = aB
	goto f
g:
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	P = O + 584
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = 0
	u = Q
	v = base.B2i32(aD == Q)
	w = O
	x = P
	goto h
i:
	if v != 0 {
		s = u
		goto b
	}
	R = 0
	S = R
	T = R
	y = b & 3
	z = w + 580
	goto j
l:
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	W = *(*int32)(unsafe.Add(a, uint32(p+aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(W+536)))
	j = W
	l = base.B2i32(uint32(b) < uint32(aH))
	goto m
n:
	if l != 0 {
		e = j
		f = l
		goto a
	}
	if y != 0 {
		e = j
		f = l
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(j+540)))
	aJ = base.B2i32(uint32(X) < uint32(b))
	if uint32(X) < uint32(b) {
		e = j
		f = aJ
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(j+524)))
	if B != 0 {
		goto z
	}
	Y = 0
A:
	q = Y
	r = B + 8
	goto o
z:
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	Y = aK
	goto A
p:
	m.StepsLeft = c - 1
	aM = Fn12660(m, b, r, q, 4, 2810)
	a = m.M
	c = m.StepsLeft
	aN = m.G1
	if aN == 1 {
		goto y
	}
	k = aM
	goto q
r:
	aP = base.B2i32(k == 0)
	if k == 0 {
		e = k
		f = aP
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	aQ = base.B2i32(d == 0)
	if d == 0 {
		e = d
		f = aQ
		goto a
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d+18))))
	if n == 0 {
		e = d
		f = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if uint32(b) < uint32(o) {
		e = d
		f = n
		goto a
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d+16))))
	ab = base.B2i32(uint32(o+aa*n) <= uint32(b))
	if uint32(o+aa*n) <= uint32(b) {
		e = d
		f = ab
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(d+8)))
	aR = base.B2i32(uint64(t) <= uint64(t*base.I64_extend_i32_u(b-o)&281474976710655))
	if uint64(t) <= uint64(t*base.I64_extend_i32_u(b-o)&281474976710655) {
		e = aR
		f = ab
		goto a
	}
	C = 1
	aS = *(*int32)(unsafe.Add(a, uint32(b)))
	D = aS & 31
	if 30 < uint32(D) {
		s = C
		goto b
	}
	aT = base.B2i32(int32(1)<<(uint(D)%32)&1610612737 == 0)
	if int32(1)<<(uint(D)%32)&1610612737 == 0 {
		s = C
		goto b
	}
	ac = C
	ad = aT
	goto s
t:
	E = A + 1
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	af = base.B2i32(uint32(E) < uint32(ae))
	if uint32(E) < uint32(ae) {
		U = af
		V = f
		A = E
		p = p + 12
		goto k
	}
	ag = af
	goto u
v:
	ah = ag
	goto w
x:
	m.StepsLeft = c
	return s
}
func Fn6069(m *base.Module, l0 int32) int32 {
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
	af = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = af
	bi = *(*int32)(unsafe.Add(a, uint32(af+8)))
	m.StepsLeft = b - 1
	bj = Fn10793(m, bi)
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
	ag = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ag
	bm = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	m.StepsLeft = b - 1
	ah = Fn10817(m, bm)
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
	bp = Fn9966(m, v)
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
	T = 2904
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
	bK = Fn5259(m)
	a = m.M
	b = m.StepsLeft
	U = bK
	goto U
V:
	m.StepsLeft = b - 1
	bM = Fn4882(m, y, Q, R, S, T, U)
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
	b1 = *(*int32)(unsafe.Add(a, _consts[25]))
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
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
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
	ay = Fn11105(m)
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
	cs = Fn5611(m, p, j, D, aB, E, X)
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
	Fn5612(m, e)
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
	cP = Fn5969(m, d, c)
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
	Fn5956(m, n, 3038, n)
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
	Fn9433(m, ab)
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
func Fn6071(m *base.Module, l0 int32) int32 {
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
	af = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = af
	bi = *(*int32)(unsafe.Add(a, uint32(af+8)))
	m.StepsLeft = b - 1
	bj = Fn10793(m, bi)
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
	ag = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ag
	bm = *(*int32)(unsafe.Add(a, uint32(ag+8)))
	m.StepsLeft = b - 1
	ah = Fn10817(m, bm)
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
	bp = Fn9966(m, v)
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
	T = 2904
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
	bK = Fn5259(m)
	a = m.M
	b = m.StepsLeft
	U = bK
	goto U
V:
	m.StepsLeft = b - 1
	bM = Fn4882(m, y, Q, R, S, T, U)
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
	b1 = *(*int32)(unsafe.Add(a, _consts[25]))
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
	cx = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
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
	ay = Fn11105(m)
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
	cs = Fn5611(m, p, j, D, aB, E, X)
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
	Fn5612(m, e)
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
	cP = Fn5969(m, d, c)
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
	Fn5956(m, n, 2905, n)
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
	Fn9433(m, ab)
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
func Fn6074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, aX, aY, aZ, a0, a1, f, a2, a3, a4, a5, a6, a7, a8, h, q int32
	var d, Z, aa, ab, ac, a9, ba, bb, bc, bd, be, bf, r, bg, bh, ad int32
	var bi, ae, bj, i, bk, af, ag, ah, ai, x, y, j, s, bl, aj, z int32
	var bm, bn, bo, bp, bq, k, br, bs, bt, bu, bv, bw, l, A, B, ak int32
	var al, am, bx, by, bz, bA, bB, bC, bD, Q, bE, bF, C, an, ao, bG int32
	var bH, bI, D, t, R, bJ, ap, aq, bK, bL, e, bM, bN, ar, n, S int32
	var E, T, bO, as, at, au, av, bP, aw, ax, ay, az, aA, bQ, aB, bR int32
	var bS, aC, aD, aE, aF, aG, bT, bU, bV, bW, bX, bY, o, bZ, b0, b1 int32
	var aH, b2, c, b3, b4, aI, aJ, b5, aK, aL, U, b6, b7, aM, b8, u int32
	var b9, ca, F, aN, G, v, aO, aP, cb, cc, H, w, cd, ce, cf, V int32
	var cg, aQ, W, aR, aS, aT, aU, aV, aW, ch, ci, X, cj, Y, ck, cl int32
	var cm, I, J, K, L, N, O, P, cn, co, cp, cq, cr, cs, g, ct int32
	var cu, cv int32
	p = 0
	aX = m.G1
	if aX == 2 {
		goto g
	}
	h = l0
	q = l1
	d = l2
	Z = p
	aa = p
	ab = p
	ac = p
h:
	a9 = m.G1
	if a9 == 2 {
		goto i
	}
	r = p
j:
	bg = m.G1
	if bg == 0 {
		goto k
	}
	x = Z
	y = aa
	j = ab
	s = ac
l:
	bl = m.G1
	aj = 0
	if base.B2i32(bl == aj)|base.B2i32(r == aj) != 0 {
		goto m
	}
	c = x
n:
	b3 = m.G1
	if b3 == 0 {
		goto o
	}
	U = y
p:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(r == 1) != 0 {
		goto q
	}
	u = d
r:
	b9 = m.G1
	ca = m.G1
	if ca != 0 {
		goto s
	}
	F = base.B2i32(h <= 0)
t:
	if F != 0 {
		goto u
	}
	aN = 1
v:
	if aN != 0 {
		goto w
	}
	aT = h
	aU = q
	aV = F
	aW = s
x:
	ch = m.G1
	if ch == 0 {
		goto y
	}
	X = aT
z:
	cj = m.G1
	if cj == 0 {
		goto A
	}
	Y = X
B:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(r == 3) != 0 {
		goto C
	}
c:
	cm = m.G1
	if cm == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 28
	a1 = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	a3 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	h = a2
	q = a8
	d = a3
	Z = a4
	aa = a5
	ab = a6
	ac = a7
	goto h
a:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = P
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = N
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = O
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 28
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
	r = bf
	goto j
k:
	bh = m.G0
	ad = bh - 16
	m.G0 = ad
	bi = *(*int32)(unsafe.Add(a, _consts[25]))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae&32768 == 0 {
		goto E
	}
	bj = *(*int32)(unsafe.Add(a, uint32(d+28)))
	i = bj
F:
	bk = base.B2i32(4 < uint32(i))
	if 4 < uint32(i) {
		ag = bk
		goto d
	}
	af = base.B2i32(uint32(i) <= 2)
	if uint32(i) <= 2 {
		ag = af
		goto d
	}
	ah = af
	ai = i<<3 + 20
G:
	x = ai
	y = bi
	j = ad
	s = ah
	goto l
d:
	ah = ag
	ai = 40
	goto G
E:
	i = int32(uint32(ae)>>16) & 15
	goto F
m:
	z = 0
	bm = m.G1
	if bm == 2 {
		goto H
	}
	l = y
	A = 8
	B = x
	ak = z
	al = z
	am = z
I:
	bx = m.G1
	if bx == 2 {
		goto J
	}
	Q = z
K:
	bE = m.G1
	if bE == 0 {
		goto L
	}
	D = ak
	t = al
	R = am
M:
	bJ = m.G1
	ap = 0
	if base.B2i32(bJ == ap)|base.B2i32(Q == ap) != 0 {
		goto N
	}
	e = B
O:
	bM = m.G1
	bN = m.G1
	if bN != 0 {
		goto P
	}
	ar = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if e&3 != 0 {
		S = l
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if n&31 != 26 {
		S = n
		goto b
	}
	if n&127002 == 53274 {
		S = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n & -131078
	at = n
	au = ar
	av = t
Q:
	bP = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	aw = at
	ax = au
	ay = av
	az = base.B2i32(bP&64 == 0)
R:
	if az != 0 {
		goto S
	}
	aA = 1
T:
	if aA != 0 {
		goto U
	}
V:
	bS = m.G1
	if bS == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b2 = m.G1
	if b2 == 1 {
		I = h
		J = q
		K = d
		L = x
		N = y
		O = s
		P = 0
		goto a
	}
	c = aH
	goto n
H:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 24
	bq = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	bs = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+20))
	bw = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = br
	A = bw
	B = bs
	ak = bt
	al = bu
	am = bv
	goto I
f:
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = aG
	bV = m.G2
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bX + 4
	bY = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = aD
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = aF
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = R
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 + 24
	aH = 0
	goto e
J:
	by = m.G2
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(by))) = bA - 4
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	Q = bD
	goto K
L:
	bF = m.G0
	C = bF - 16
	m.G0 = C
	m.StepsLeft = b - 1
	an = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = an
	ao = 12
	bG = *(*int32)(unsafe.Add(a, uint32(an+28)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+ao)))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+328)))
	D = C
	t = bI
	R = C + ao
	goto M
N:
	aq = 1
	m.StepsLeft = b - 1
	bK = Fn5611(m, t, l, A, aq, B, R)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == aq {
		aC = l
		aD = A
		aE = B
		aF = t
		aG = 0
		goto f
	}
	e = bK
	goto O
P:
	aw = l
	ax = A
	ay = t
	az = l
	goto R
b:
	E = int32(uint32(ar-12) >> 2)
	T = 127
	bO = base.B2i32(uint32(E) < uint32(T))
	if uint32(E) < uint32(T) {
		goto X
	}
	as = T
Y:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = as<<19 | 1610612736
	at = S
	au = E
	av = bO
	goto Q
X:
	as = E
	goto Y
S:
	aA = bM
	goto T
U:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(Q == 1) != 0 {
		goto Z
	}
aa:
	goto V
Z:
	m.StepsLeft = b - 1
	Fn5612(m, e)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bR = m.G1
	if bR == aB {
		aC = aw
		aD = ax
		aE = e
		aF = ay
		aG = aB
		goto f
	}
	goto aa
W:
	m.G0 = D + 16
	aH = e
	goto e
o:
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 2
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aI = 0
	aJ = base.B2i32(b4&128 == aI)
	if aJ == aI {
		goto ab
	}
	aL = aJ
ac:
	U = aL
	goto p
ab:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	aK = b5 | 32768
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	aL = aK
	goto ac
q:
	m.StepsLeft = b - 1
	b7 = Fn5969(m, c, d)
	a = m.M
	b = m.StepsLeft
	aM = 1
	b8 = m.G1
	if b8 == aM {
		I = h
		J = q
		K = d
		L = c
		N = U
		O = s
		P = aM
		goto a
	}
	u = b7
	goto r
s:
	F = U
	goto t
u:
	aN = b9
	goto v
w:
	G = h
	v = q
	aO = F
	aP = s
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = m.G1
	if cb == 0 {
		goto ae
	}
	H = aO
	w = aP
af:
	cd = m.G1
	if base.B2i32(cd == 0)|base.B2i32(r == 2) != 0 {
		goto ag
	}
	V = H
ah:
	cg = m.G1
	if cg == 0 {
		goto ai
	}
	aR = G
	aS = v
aj:
	aT = aR
	aU = aS
	aV = V
	aW = w
	goto x
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cc
	H = j + 12
	w = j + 8
	goto af
ag:
	m.StepsLeft = b - 1
	ce = Fn5993(m, u, H, w)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		I = G
		J = v
		K = u
		L = c
		N = H
		O = w
		P = 2
		goto a
	}
	V = ce
	goto ah
ai:
	aQ = v + 4
	W = G - 1
	if W != 0 {
		G = W
		v = aQ
		aO = V
		aP = w
		goto ad
	}
	aR = W
	aS = aQ
	goto aj
y:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	X = base.B2i32(ci&-33521664 != 32768)
	goto z
A:
	if X != 0 {
		goto c
	}
	Y = c + 16
	goto B
C:
	m.StepsLeft = b - 1
	Fn9433(m, Y)
	a = m.M
	b = m.StepsLeft
	cl = m.G1
	if cl == 1 {
		I = Y
		J = aU
		K = u
		L = c
		N = aV
		O = aW
		P = 3
		goto a
	}
	goto c
D:
	m.G0 = j + 16
	m.StepsLeft = b
	return u
}
func Fn6084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, aK, aL, aM, aN, aO, o, aP, aQ, aR, aS, aT, h, K, c, al int32
	var am, aU, aV, aW, aX, aY, aZ, a0, g, a1, a2, L, w, e, a3, an int32
	var a4, ao, x, a5, ap, a6, aq, N, ar, a7, a8, y, d, a9, z, ba int32
	var as, O, bb, at, p, bc, bd, be, bf, bg, q, bh, bi, bj, bk, bl int32
	var r, i, au, av, P, bm, bn, bo, bp, bq, br, bs, A, bt, bu, aw int32
	var bv, bw, Q, f, bx, B, by, ax, bz, bA, C, bB, bC, D, bD, bE int32
	var ay, bF, R, bG, bH, bI, S, T, U, bJ, az, bK, bL, bM, V, W int32
	var X, Y, Z, bN, bO, bP, bQ, bR, bS, s, bT, bU, bV, bW, bX, bY int32
	var t, bZ, aA, b0, b1, E, b2, b3, b4, b5, aa, b6, F, b7, u, b8 int32
	var b9, ca, aB, cb, G, cc, cd, ab, ce, cf, aC, ac, ad, H, cg, ae int32
	var aD, aE, ch, aF, ci, cj, ck, cl, cm, af, cn, co, cp, I, ag, ah int32
	var cq, cr, cs, ct, cu, cv, cw, ai, cx, aG, cy, cz, aj, cA, aH, cB int32
	var cC, aI, aJ, cD, cE, cF, cG, cH, cI, ak, cJ, cK, cL, cM, cN, j int32
	var k, l, n, cO, cP, cQ, cR, cS, cT, v, cU, cV, cW int32
	_ = bK
	J = 0
	aK = m.G1
	if aK == 2 {
		goto h
	}
	h = l0
	K = l1
	c = l2
	al = J
	am = J
i:
	aU = m.G1
	if aU == 2 {
		goto j
	}
	g = J
k:
	a1 = m.G1
	if a1 == 0 {
		goto l
	}
	w = al
	e = am
m:
	a3 = m.G1
	if a3 == 0 {
		goto n
	}
	x = w
o:
	a5 = m.G1
	if a5 == 0 {
		goto p
	}
	y = h
	d = x
q:
	a9 = m.G1
	if a9 == 0 {
		goto r
	}
	z = y
s:
	ba = m.G1
	if z != 0 {
		goto t
	}
	as = 1
u:
	O = 0
	bb = m.G1
	if base.B2i32(bb == O)|base.B2i32(g == O) != 0 {
		goto v
	}
	at = O
w:
	if at != 0 {
		goto x
	}
y:
	bX = m.G1
	if bX == 0 {
		goto z
	}
	t = z
A:
	bZ = m.G1
	if base.B2i32(bZ == 0)|base.B2i32(g == 1) != 0 {
		goto B
	}
C:
	b1 = m.G1
	if b1 == 0 {
		ab = t
		goto c
	}
	E = t
D:
	b2 = m.G1
	if b2|d == 0 {
		ac = E
		ad = d
		H = 6
		goto d
	}
	b3 = m.G1
	if base.B2i32(b3 == 0)|base.B2i32(g == 2) != 0 {
		goto E
	}
	aa = E
F:
	b6 = m.G1
	if b6 != 0 {
		goto G
	}
	F = base.B2i32(aa == 0)
H:
	b7 = m.G1
	if b7 == 0 {
		goto I
	}
	u = F
J:
	b8 = m.G1
	if base.B2i32(b8 == 0)|base.B2i32(g == 3) != 0 {
		goto K
	}
L:
	ca = m.G1
	if ca == 0 {
		ab = u
		goto c
	}
	aB = u
M:
	cb = m.G1
	if cb != 0 {
		goto N
	}
	G = e + 8
O:
	cc = m.G1
	if base.B2i32(cc == 0)|base.B2i32(g == 4) != 0 {
		goto P
	}
Q:
	ab = G
c:
	ce = m.G1
	if ce != 0 {
		goto R
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aC = cf
S:
	ac = ab
	ad = d
	H = aC
d:
	cg = m.G1
	if cg == 0 {
		goto T
	}
	ae = ac
	aD = H
	aE = ad
U:
	ch = m.G1
	if base.B2i32(ch == 0)|base.B2i32(g == 5) != 0 {
		goto V
	}
W:
	cN = m.G1
	if cN == 0 {
		goto X
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 20
	aO = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	h = aP
	K = aT
	c = aQ
	al = aR
	am = aS
	goto i
a:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = n
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = e
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 20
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
	g = a0
	goto k
l:
	a2 = m.G0
	L = a2 - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 0
	w = base.B2i32(2 <= uint32(h))
	e = L
	goto m
n:
	if w != 0 {
		ae = h
		aD = c
		aE = w
		goto U
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&32768 == 0 {
		goto Y
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ao = a4
Z:
	x = ao
	goto o
Y:
	ao = int32(uint32(an)>>16) & 15
	goto Z
p:
	ap = 0
	if x == ap {
		ac = h
		ad = x
		H = ap
		goto d
	}
	a6 = m.G0
	aq = 16
	N = a6 - aq
	m.G0 = N
	m.StepsLeft = b - 1
	ar = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = ar
	a7 = *(*int32)(unsafe.Add(a, uint32(ar+8)))
	m.StepsLeft = b - 1
	a8 = Fn10793(m, a7)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + aq
	y = base.B2i32(h == 0)
	d = base.B2i32(a8 != 0)
	goto q
r:
	if y != 0 {
		E = y
		goto D
	}
	z = base.B2i32(d == 0)
	goto s
t:
	as = ba
	goto u
v:
	at = as
	goto w
x:
	p = 0
	bc = m.G1
	if bc == 2 {
		goto aa
	}
	r = 25288745
	i = p
	au = p
	av = p
	P = p
ab:
	bm = m.G1
	if bm == 2 {
		goto ac
	}
	A = p
ad:
	bt = m.G1
	if bt == 0 {
		goto ae
	}
	Q = au
	f = av
af:
	bx = m.G1
	if bx == 0 {
		goto ag
	}
	B = Q
ah:
	by = m.G1
	ax = 0
	if base.B2i32(by == ax)|base.B2i32(A == ax) != 0 {
		goto ai
	}
	C = B
aj:
	bB = m.G1
	if bB == 0 {
		goto ak
	}
	D = P
al:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(A == 1) != 0 {
		goto am
	}
	R = i
an:
	bG = m.G1
	if bG == 0 {
		goto ao
	}
	S = r
	T = R
	U = C
ap:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(A == 2) != 0 {
		goto aq
	}
e:
	bM = m.G1
	if bM == 0 {
		goto ar
	}
f:
	bW = m.G1
	if bW == 1 {
		j = z
		k = c
		l = d
		n = 0
		goto a
	}
	goto y
aa:
	bd = m.G2
	be = m.G2
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = bf - 20
	bg = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bg)))
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	bi = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bk = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bl = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = bh
	i = bl
	au = bi
	av = bj
	P = bk
	goto ab
b:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = Z
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(s))) = V
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = X
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = Y
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 20
	goto f
ac:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 4
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	A = bs
	goto ad
ae:
	bu = m.G0
	aw = bu - 16
	m.G0 = aw
	m.StepsLeft = b - 1
	bv = Fn10988(m)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	Q = base.B2i32(bw == 2)
	f = aw
	goto af
ag:
	if Q != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = i
	B = f + 8
	goto ah
ai:
	m.StepsLeft = b - 1
	bz = Fn11110(m, B)
	a = m.M
	b = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		V = r
		W = i
		X = B
		Y = P
		Z = 0
		goto b
	}
	C = bz
	goto aj
ak:
	bC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	D = bC
	goto al
am:
	m.StepsLeft = b - 1
	bE = Fn5056(m, 0, C, D, r, i)
	a = m.M
	b = m.StepsLeft
	ay = 1
	bF = m.G1
	if bF == ay {
		V = r
		W = i
		X = C
		Y = D
		Z = ay
		goto b
	}
	R = bE
	goto an
ao:
	bH = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = R
	bI = *(*int32)(unsafe.Add(a, _consts[46]))
	S = bH
	T = bI
	U = f + 12
	goto ap
aq:
	az = 1
	m.StepsLeft = b - 1
	bK = Fn10965(m, S, T, az, U)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == az {
		V = S
		W = T
		X = U
		Y = D
		Z = 2
		goto b
	}
	goto e
ar:
	m.G0 = f + 16
	goto f
z:
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bY
	t = e + 8
	goto A
B:
	m.StepsLeft = b - 1
	Fn5956(m, c, 3048, t)
	a = m.M
	b = m.StepsLeft
	aA = 1
	b0 = m.G1
	if b0 == aA {
		j = t
		k = c
		l = d
		n = aA
		goto a
	}
	goto C
E:
	m.StepsLeft = b - 1
	b4 = Fn8076(m)
	a = m.M
	b = m.StepsLeft
	b5 = m.G1
	if b5 == 1 {
		j = E
		k = c
		l = d
		n = 2
		goto a
	}
	aa = b4
	goto F
G:
	F = aa
	goto H
I:
	if F != 0 {
		aB = F
		goto M
	}
	u = e + 8
	goto J
K:
	m.StepsLeft = b - 1
	Fn5956(m, c, 3049, u)
	a = m.M
	b = m.StepsLeft
	b9 = m.G1
	if b9 == 1 {
		j = u
		k = c
		l = d
		n = 3
		goto a
	}
	goto L
N:
	G = aB
	goto O
P:
	m.StepsLeft = b - 1
	Fn5956(m, c, 3050, G)
	a = m.M
	b = m.StepsLeft
	cd = m.G1
	if cd == 1 {
		j = G
		k = c
		l = d
		n = 4
		goto a
	}
	goto Q
R:
	aC = c
	goto S
T:
	m.G0 = e + 16
	m.StepsLeft = b
	return H
V:
	aF = 0
	ci = m.G1
	if ci == 2 {
		goto as
	}
	I = ae
	ag = aF
	ah = 1
at:
	cq = m.G1
	if cq == 2 {
		goto au
	}
	ai = aF
av:
	cx = m.G1
	aG = 0
	if base.B2i32(cx == aG)|base.B2i32(ai == aG) != 0 {
		goto aw
	}
	aj = I
ax:
	cA = m.G1
	if base.B2i32(cA == 0)|base.B2i32(ai == 1) != 0 {
		goto ay
	}
az:
	cC = m.G1
	if cC == 0 {
		goto aA
	}
aB:
	cM = m.G1
	if cM == 1 {
		j = ae
		k = aD
		l = aE
		n = 5
		goto a
	}
	goto W
as:
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl - 12
	cm = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(cm)))
	cn = *(*int32)(unsafe.Add(a, uint32(af)))
	co = *(*int32)(unsafe.Add(a, uint32(af)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(af)+8))
	I = cn
	ag = co
	ah = cp
	goto at
g:
	cD = m.G2
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = aJ
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH + 4
	cI = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aI
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ah
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 12
	goto aB
au:
	cr = m.G2
	cs = m.G2
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = ct - 4
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	ai = cw
	goto av
aw:
	m.StepsLeft = b - 1
	cy = Fn10812(m, I, ag, ah)
	a = m.M
	b = m.StepsLeft
	cz = m.G1
	if cz == 1 {
		aI = I
		aJ = 0
		goto g
	}
	aj = cy
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn5222(m, aj)
	a = m.M
	b = m.StepsLeft
	aH = 1
	cB = m.G1
	if cB == aH {
		aI = aj
		aJ = aH
		goto g
	}
	goto az
aA:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6167(m *base.Module, l0 int32) int32 {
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
	b5 = Fn7634(m, j, 5, 25250488, 3377)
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
	cm = Fn6163(m, B, 25268660)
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
	*(*int32)(unsafe.Add(a, _consts[51])) = aK
	*(*uint8)(unsafe.Add(a, _consts[52])) = uint8(aK)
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
	cI = Fn4627(m)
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
	cL = *(*int32)(unsafe.Add(a, _consts[19]))
	if cL <= aO {
		ac = 0
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aO<<4)+uint32(_consts[20])))
	ac = cM
h:
	aQ = ac
	goto g
F:
	cY = *(*int32)(unsafe.Add(a, _consts[14]))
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
	aW = *(*int32)(unsafe.Add(a, _consts[14]))
	if aW != 0 {
		H = aW
		goto k
	}
	m.StepsLeft = b - 1
	aX = Fn11105(m)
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
	a4 = *(*int32)(unsafe.Add(a, _consts[14]))
	if a4 != 0 {
		ae = a4
		goto l
	}
	m.StepsLeft = b - 1
	a5 = Fn11105(m)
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
	Fn11449(m, af, J, ag, ag, G)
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
	Fn12517(m)
	a = m.M
	b = m.StepsLeft
	dR = m.G1
	if dR == 1 {
		goto aT
	}
	goto aR
aS:
	m.StepsLeft = b - 1
	ba = Fn12680(m, l, 61)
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
	aj = *(*int32)(unsafe.Add(a, _consts[53]))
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
	dU = Fn12690(m, l, ak, ai)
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
	Fn5048(m, P, 25235114, bg)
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
	ew = Fn12688(m, t)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ex = Fn4591(m)
	a = m.M
	b = m.StepsLeft
	ar = ew
	as = ex
	at = ev
	goto bc
bd:
	m.StepsLeft = b - 1
	ez = Fn9485(m, at, t, ar, as)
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
	eN = *(*int32)(unsafe.Add(a, _consts[14]))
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
	Fn10064(m, e, bq)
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
	Fn10046(m, e+40)
	a = m.M
	b = m.StepsLeft
	goto bj
S:
	m.StepsLeft = b - 1
	eU = Fn6037(m, u, k)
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
	Fn6034(m, c, 0)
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
func Fn6783(m *base.Module, l0 int32, l1 int32) {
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
	aA = *(*int32)(unsafe.Add(a, _consts[54]))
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
	Fn5048(m, i, 25273983, X)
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
	aF = *(*int32)(unsafe.Add(a, _consts[17]))
	v = aF
	goto o
p:
	m.StepsLeft = b - 1
	Fn5048(m, v, 25279188, 0)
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
func Fn6923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aU, aV, aW, aX, aY, c, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, g, C, D, E, ag, ah, ai, aj, ak, al, a9, ba, bb, bc, bd int32
	var be, bf, F, bg, bh, am, r, bi, an, bj, bk, G, bl, s, t, H int32
	var l, n, bm, bn, o, j, bo, ao, ap, bp, I, u, bq, aq, br, J int32
	var K, L, v, bs, ar, k, bt, bu, bv, bw, bx, e, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, p, w, N, q, as, at, au, av, aw, bH, bI int32
	var bJ, bK, bL, bM, bN, x, bO, bP, O, ax, bQ, P, bR, ay, Q, R int32
	var y, S, T, bS, az, aA, bT, bU, h, bV, bW, z, bX, bY, aB, bZ int32
	var b0, b1, b2, b3, b4, b5, U, V, W, b6, b7, b8, b9, ca, cb, f int32
	var cc, cd, ce, cf, cg, aC, aD, aE, aF, aG, aH, X, aI, Y, A, ch int32
	var Z, aJ, aa, B, ci, aK, aL, ab, cj, ac, ad, ae, af, aM, ck, aN int32
	var cl, cm, aO, aP, aQ, aR, aS, aT, cn, co, cp, cq, cr, cs, d, ct int32
	var cu, cv int32
	i = 0
	aU = m.G1
	if aU == 2 {
		goto h
	}
	g = l0
	C = l1
	D = l2
	E = l3
	ag = i
	ah = i
	ai = i
	aj = i
	ak = i
	al = i
i:
	a9 = m.G1
	if a9 == 2 {
		goto j
	}
	F = i
k:
	bg = m.G1
	if bg == 0 {
		goto l
	}
	s = ag
	t = ah
	H = aj
	l = ak
	n = al
m:
	bm = m.G1
	if bm == 0 {
		goto n
	}
	J = E
	K = t
	L = ai
	v = H
o:
	bs = m.G1
	ar = 0
	if base.B2i32(bs == ar)|base.B2i32(F == ar) != 0 {
		goto p
	}
q:
	cg = m.G1
	if cg == 0 {
		goto r
	}
	aE = J
	aF = s
	aG = v
s:
	aH = aE
	X = aF
	aI = K
	Y = L
	A = aG
t:
	ch = m.G1
	if ch == 0 {
		goto u
	}
	ae = aH
	af = aI
	aM = A
v:
	ck = m.G1
	if base.B2i32(ck == 0)|base.B2i32(F == 1) != 0 {
		goto w
	}
x:
	cm = m.G1
	if cm == 0 {
		goto y
	}
z:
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
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	g = aZ
	C = a0
	D = a1
	E = a2
	ag = a8
	ah = a3
	ai = a4
	aj = a5
	ak = a6
	al = a7
	goto i
d:
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	*(*int32)(unsafe.Add(a, uint32(co))) = aT
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 4
	cs = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aQ
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aR
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aS
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = aP
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv + 40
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
	F = bf
	goto k
l:
	bh = m.G0
	am = bh - 16
	m.G0 = am
	r = *(*int32)(unsafe.Add(a, uint32(g+4)))
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(r+86))))
	an = bi & 32
	if an != 0 {
		goto A
	}
	G = r
B:
	bl = *(*int32)(unsafe.Add(a, uint32(G+8)))
	s = an
	t = G
	H = r
	l = bl
	n = am
	goto m
A:
	bj = *(*int32)(unsafe.Add(a, uint32(r+108)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj+4)))
	G = bk
	goto B
n:
	if l == 0 {
		goto C
	}
	bn = *(*int32)(unsafe.Add(a, uint32(t+24)))
	o = bn
	j = 0
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if bo == E {
		goto E
	}
	ao = o + 4
	ap = j + 1
	if l != ap {
		o = ao
		j = ap
		goto D
	}
	I = ao
	u = -1
e:
	bq = *(*int32)(unsafe.Add(a, uint32(g+8)))
	aq = bq - -64
	br = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	J = aq
	K = I
	L = u
	v = br
	goto o
C:
	I = t
	u = -1
	goto e
E:
	bp = base.B2i32(0 <= j)
	if 0 <= j {
		aH = bp
		X = s
		aI = o
		Y = j
		A = H
		goto t
	}
	I = o
	u = j
	goto e
p:
	k = 0
	bt = m.G1
	if bt == 2 {
		goto F
	}
	p = g
	w = v
	N = 25296430
	q = n
	as = k
	at = k
	au = k
	av = k
	aw = k
G:
	bH = m.G1
	if bH == 2 {
		goto H
	}
	x = k
I:
	bO = m.G1
	if bO == 0 {
		goto J
	}
	Q = as
	R = at
	y = au
	S = av
	T = aw
K:
	bS = m.G1
	az = 0
	if base.B2i32(bS == az)|base.B2i32(x == az) != 0 {
		goto L
	}
	h = q
M:
	bV = m.G1
	if bV == 0 {
		goto N
	}
	z = w
O:
	bX = m.G1
	if bX == 0 {
		goto P
	}
Q:
	bY = m.G1
	if base.B2i32(bY == 0)|base.B2i32(x == 1) != 0 {
		goto R
	}
a:
	b0 = m.G1
	if base.B2i32(b0 == 0)|base.B2i32(x == 2) != 0 {
		goto S
	}
T:
	b2 = m.G1
	if b2 == 0 {
		goto b
	}
U:
	b3 = m.G1
	if b3 == 0 {
		goto V
	}
b:
	b5 = m.G1
	if b5 == 0 {
		goto W
	}
f:
	cf = m.G1
	if cf == 1 {
		aO = J
		aP = s
		aQ = K
		aR = L
		aS = v
		aT = 0
		goto d
	}
	goto q
F:
	bu = m.G2
	bv = m.G2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bw - 36
	bx = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(bx)))
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bD = *(*int32)(unsafe.Add(a, uint32(e)+24))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+32))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = by
	w = bG
	N = bz
	q = bA
	as = bB
	at = bC
	au = bD
	av = bE
	aw = bF
	goto G
c:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = W
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = N
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = T
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 36
	goto f
H:
	bI = m.G2
	bJ = m.G2
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bK - 4
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	x = bN
	goto I
J:
	bP = m.G0
	O = bP - 16
	m.G0 = O
	ax = p + 8
	bQ = *(*int32)(unsafe.Add(a, uint32(ax)))
	P = *(*int32)(unsafe.Add(a, uint32(bQ)))
	m.StepsLeft = b - 1
	bR = Fn7121(m, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = q
	if P != 6 {
		goto X
	}
	ay = 0
Y:
	Q = P
	R = O
	y = ax
	S = ay
	T = bR
	goto K
X:
	ay = P
	goto Y
L:
	aA = 0
	m.StepsLeft = b - 1
	bT = Fn5047(m, S, T, w, -1, aA, N, q)
	a = m.M
	b = m.StepsLeft
	bU = m.G1
	if bU == 1 {
		U = w
		V = q
		W = aA
		goto c
	}
	h = bT
	goto M
N:
	switch Q {
	case 0:
		goto U
	default:
		goto b
	case 2:
	}
	bW = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = h
	z = base.B2i32(h == 0)
	goto O
P:
	if z != 0 {
		goto a
	}
	if h&3 != 0 {
		goto a
	}
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5618(m, p, h)
	a = m.M
	b = m.StepsLeft
	aB = 1
	bZ = m.G1
	if bZ == aB {
		U = z
		V = h
		W = aB
		goto c
	}
	goto a
S:
	m.StepsLeft = b - 1
	Fn5280(m, h)
	a = m.M
	b = m.StepsLeft
	b1 = m.G1
	if b1 == 1 {
		U = z
		V = h
		W = 2
		goto c
	}
	goto T
V:
	b4 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b4))) = 6
	goto b
W:
	m.G0 = R + 16
	goto f
r:
	aC = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC+86))))
	aE = aD
	aF = aD & 32
	aG = aC
	goto s
u:
	Z = 0
	if X == Z {
		ac = Z
		ad = A
		goto g
	}
	aJ = g
	aa = Z
	B = A
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ci = *(*int32)(unsafe.Add(a, uint32(B+108)))
	if ci == aJ {
		ac = aa
		ad = B
		goto g
	}
	aK = aa + 1
	aL = *(*int32)(unsafe.Add(a, uint32(B+104)))
	ab = *(*int32)(unsafe.Add(a, uint32(aL+4)))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ab+86))))
	if cj&32 != 0 {
		aJ = aL
		aa = aK
		B = ab
		goto Z
	}
	ac = aK
	ad = ab
g:
	ae = l - Y
	af = ac
	aM = ad
	goto v
w:
	m.StepsLeft = b - 1
	Fn6757(m, g, C, D, ae, af)
	a = m.M
	b = m.StepsLeft
	aN = 1
	cl = m.G1
	if cl == aN {
		aO = ae
		aP = X
		aQ = af
		aR = Y
		aS = aM
		aT = aN
		goto d
	}
	goto x
y:
	m.G0 = n + 16
	goto z
}
func Fn7019(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, at, au, av, aw, ax, i, ay, az, aA, aB, aC, aD, d, e, I int32
	var S, T, U, aE, aF, aG, aH, aI, aJ, aK, f, aL, aM, V, W, X int32
	var Y, aN, w, x, s, t, aO, aP, Z, aQ, j, y, aR, aa, aS, aT int32
	var g, aU, aV, h, aW, aX, ab, aY, z, aZ, a0, A, a1, ac, a2, a3 int32
	var a4, a5, a6, B, a7, a8, a9, ba, J, K, C, ad, bb, bc, bd, be int32
	var bf, bg, bh, L, bi, bj, D, bk, ae, bl, bm, E, af, bn, N, bo int32
	var ag, bp, bq, ah, ai, aj, br, bs, bt, bu, bv, bw, F, bx, by, bz int32
	var ak, bA, c, bB, al, bC, O, G, H, bD, u, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, P, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var am, bY, bZ, b0, b1, b2, b3, b4, an, b5, b6, b7, b8, b9, ca, ao int32
	var cb, ap, aq, Q, ar, as, cc, cd, R, ce, cf, cg, k, l, n, o int32
	var p, q, ch, ci, cj, ck, cl, cm, r, cn, co, cp int32
	v = 0
	at = m.G1
	if at == 2 {
		goto g
	}
	d = l0
	e = l1
	I = l2
	S = v
	T = v
	U = v
h:
	aE = m.G1
	if aE == 2 {
		goto i
	}
	f = v
j:
	aL = m.G1
	if aL == 0 {
		goto k
	}
	w = I
	x = S
	s = T
	t = U
l:
	aO = m.G1
	if aO == 0 {
		goto m
	}
	j = w
	y = x
n:
	aR = m.G1
	aa = 0
	if base.B2i32(aR == aa)|base.B2i32(f == aa) != 0 {
		goto o
	}
	g = y
p:
	aU = m.G1
	if aU == 0 {
		goto q
	}
	h = s
r:
	aW = m.G1
	if base.B2i32(aW == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	z = d
t:
	aZ = m.G1
	if aZ == 0 {
		goto u
	}
	A = j
v:
	a1 = m.G1
	if base.B2i32(a1 == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	c = z
x:
	bB = m.G1
	if bB == 0 {
		goto y
	}
	G = e
	H = A
z:
	bD = m.G1
	if bD == 0 {
		goto A
	}
	u = G
B:
	bE = m.G1
	if bE == 0 {
		goto C
	}
D:
	bG = m.G1
	if base.B2i32(bG == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
b:
	bI = m.G1
	if base.B2i32(bI == 0)|base.B2i32(f == 4) != 0 {
		goto F
	}
G:
	ao = u
H:
	cb = m.G1
	if cb == 0 {
		goto I
	}
	ap = c
	aq = ao
	Q = H
	ar = g
	as = h
J:
	cc = m.G1
	if cc == 0 {
		goto K
	}
	R = ap
L:
	ce = m.G1
	if base.B2i32(ce == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
N:
	cg = m.G1
	if cg == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	au = m.G2
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(au))) = aw - 24
	ax = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d = ay
	e = aD
	I = az
	S = aA
	T = aB
	U = aC
	goto h
a:
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = q
	cj = m.G2
	ck = m.G2
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = cl + 4
	cm = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = t
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp + 24
	m.StepsLeft = b
	return 0
i:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 4
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	f = aK
	goto j
k:
	aM = m.G0
	V = aM - 16
	m.G0 = V
	W = 4
	X = (I-1)&-4 + W
	Y = *(*int32)(unsafe.Add(a, uint32(d - -64)))
	aN = *(*int32)(unsafe.Add(a, uint32(Y+W)))
	w = X
	x = Y
	s = base.B2i32(uint32(aN) <= uint32(X))
	t = V
	goto l
m:
	if s != 0 {
		ap = d
		aq = e
		Q = w
		ar = x
		as = s
		goto J
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	Z = aP + w
	aQ = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	j = Z
	y = aQ
	goto n
o:
	m.StepsLeft = b - 1
	aS = Fn6775(m, d, y)
	a = m.M
	b = m.StepsLeft
	aT = m.G1
	if aT == 1 {
		k = d
		l = e
		n = j
		o = y
		p = s
		q = 0
		goto a
	}
	g = aS
	goto p
q:
	aV = *(*int32)(unsafe.Add(a, uint32(j+12)))
	h = aV
	goto r
s:
	m.StepsLeft = b - 1
	aX = Fn6775(m, d, h)
	a = m.M
	b = m.StepsLeft
	ab = 1
	aY = m.G1
	if aY == ab {
		k = d
		l = e
		n = j
		o = g
		p = h
		q = ab
		goto a
	}
	z = aX
	goto t
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	A = a0
	goto v
w:
	ac = 0
	a2 = m.G1
	if a2 == 2 {
		goto P
	}
	J = g
	K = z
	C = A
	ad = ac
Q:
	bb = m.G1
	if bb == 2 {
		goto R
	}
	L = ac
S:
	bi = m.G1
	if bi == 0 {
		goto T
	}
	D = ad
U:
	bk = m.G1
	ae = 0
	if base.B2i32(bk == ae)|base.B2i32(L == ae) != 0 {
		goto V
	}
	E = D
W:
	if C != 0 {
		goto X
	}
	af = 0
Y:
	bn = m.G1
	if bn != 0 {
		goto Z
	}
	N = af
aa:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(L == 1) != 0 {
		goto ab
	}
ac:
	bq = m.G1
	if bq == 0 {
		goto ad
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bA = m.G1
	if bA == 1 {
		k = z
		l = e
		n = A
		o = g
		p = h
		q = 2
		goto a
	}
	c = ak
	goto x
P:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 16
	a6 = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(a6)))
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	a8 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(B)+4))
	J = a7
	K = ba
	C = a8
	ad = a9
	goto Q
d:
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = aj
	bt = m.G2
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bt))) = bv + 4
	bw = m.G2
	F = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(F))) = J
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ai
	bx = m.G2
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	*(*int32)(unsafe.Add(a, uint32(bx))) = bz + 16
	ak = 0
	goto c
R:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	L = bh
	goto S
T:
	bj = *(*int32)(unsafe.Add(a, _consts[55]))
	D = bj
	goto U
V:
	m.StepsLeft = b - 1
	bl = Fn7603(m, D)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		ah = C
		ai = D
		aj = 0
		goto d
	}
	E = bl
	goto W
X:
	af = 6
	goto Y
Z:
	N = C
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn8565(m, E, J, K, N)
	a = m.M
	b = m.StepsLeft
	ag = 1
	bp = m.G1
	if bp == ag {
		ah = N
		ai = E
		aj = ag
		goto d
	}
	goto ac
ad:
	ak = E
	goto c
y:
	al = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if al < 0 {
		goto ae
	}
	O = al
af:
	G = base.B2i32(O&64 == 0)
	H = O
	goto z
ae:
	if c == 0 {
		goto e
	}
	if c&3 != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 0
e:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	O = bC
	goto af
A:
	if G != 0 {
		ao = G
		goto H
	}
	u = base.B2i32(c == 0)
	goto B
C:
	if u != 0 {
		goto b
	}
	if c&3 != 0 {
		goto b
	}
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if bF&8 != 0 {
		goto b
	}
	goto D
E:
	m.StepsLeft = b - 1
	Fn10572(m, c)
	a = m.M
	b = m.StepsLeft
	bH = m.G1
	if bH == 1 {
		k = c
		l = u
		n = H
		o = g
		p = h
		q = 3
		goto a
	}
	goto b
F:
	bJ = m.G1
	if bJ == 2 {
		goto ag
	}
	P = c
ah:
	bQ = m.G1
	bR = m.G1
	if bR == 2 {
		goto ai
	}
	am = 0
aj:
	if base.B2i32(bQ == 0)|base.B2i32(am == 0) != 0 {
		goto ak
	}
al:
	bZ = m.G1
	if bZ == 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ca = m.G1
	if ca == 1 {
		k = c
		l = u
		n = H
		o = g
		p = h
		q = 4
		goto a
	}
	goto G
ag:
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM - 4
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	P = bP
	goto ah
am:
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = 0
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	an = 4
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + an
	b5 = m.G2
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = P
	b7 = m.G2
	b8 = m.G2
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = b9 + an
	goto f
ai:
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU - 4
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	am = bX
	goto aj
ak:
	m.StepsLeft = b - 1
	Fn8328(m, P)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		goto am
	}
	goto al
I:
	m.G0 = t + 16
	m.StepsLeft = b
	return c
K:
	*(*int32)(unsafe.Add(a, uint32(t))) = Q
	cd = *(*int32)(unsafe.Add(a, _consts[54]))
	R = cd
	goto L
M:
	m.StepsLeft = b - 1
	Fn5048(m, R, 25281075, t)
	a = m.M
	b = m.StepsLeft
	cf = m.G1
	if cf == 1 {
		k = R
		l = aq
		n = Q
		o = ar
		p = as
		q = 5
		goto a
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7035(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, cn, co, cp, cq, cr, o, cs, ct, cu, cv, cw, l, A, aa, ab int32
	var ac, cx, cy, cz, cA, cB, cC, cD, d, cE, a7, n, cF, cG, cH, cI int32
	var cJ, p, cK, cL, cM, cN, cO, a8, a9, ba, ad, B, cP, cQ, cR, cS int32
	var cT, cU, cV, C, cW, cX, bb, cY, cZ, q, D, E, c0, bc, c1, bd int32
	var c2, c3, ae, c4, F, c5, be, G, c6, c7, bf, c8, r, c9, bg, bh int32
	var af, ag, da, db, dc, bi, dd, bj, de, ah, ai, aj, ak, df, dg, dh int32
	var di, dj, dk, s, dl, dm, dn, bk, do, c, dp, bl, dq, dr, bm, al int32
	var H, ds, am, t, dt, an, bn, du, dv, ao, bo, dw, dx, ap, bp, dy int32
	var dz, bq, I, dA, aq, br, J, e, dB, dC, bs, dD, bt, dE, bu, ar int32
	var K, dF, bv, f, bw, dG, L, dH, bx, dI, by, as, N, dJ, at, u int32
	var dK, au, bz, dL, dM, av, bA, dN, dO, aw, bB, dP, dQ, bC, O, dR int32
	var ax, bD, dS, dT, bE, ay, P, dU, az, v, dV, aA, bF, dW, dX, aB int32
	var bG, dY, dZ, aC, bH, d0, d1, bI, Q, d2, aD, bJ, R, d3, bK, d4 int32
	var d5, d6, d7, d8, aE, d9, ea, eb, aF, aG, bL, ec, ed, ee, ef, eg int32
	var eh, ei, bM, ej, ek, S, T, aH, el, bN, bO, em, en, bP, eo, ep int32
	var eq, er, es, et, eu, aI, ev, ew, ex, bQ, ey, aJ, ez, aK, bR, bS int32
	var aL, eA, aM, eB, aN, eC, aO, bT, eD, eE, aP, eF, eG, bU, aQ, bV int32
	var eH, eI, bW, U, eJ, bX, bY, aR, aS, eK, bZ, eL, eM, eN, eO, eP int32
	var aT, eQ, eR, eS, V, aU, b0, eT, eU, eV, eW, eX, eY, eZ, b1, e0 int32
	var e1, aV, e2, b2, b3, e3, e4, b4, e5, e6, e7, e8, e9, fa, fb, aW int32
	var fc, fd, fe, b5, ff, b6, w, x, fg, b7, fh, fi, fj, fk, fl, aX int32
	var fm, fn, fo, aY, aZ, b8, fp, fq, fr, fs, ft, fu, fv, b9, fw, fx int32
	var W, X, a0, fy, ca, cb, fz, fA, cc, fB, fC, fD, fE, fF, fG, fH int32
	var a1, fI, fJ, fK, cd, fL, a2, fM, ce, cf, fN, fO, fP, fQ, fR, a3 int32
	var fS, fT, fU, Y, a4, cg, fV, fW, fX, fY, fZ, f0, f1, ch, f2, f3 int32
	var a5, f4, ci, cj, f5, f6, ck, f7, f8, f9, ga, gb, gc, gd, a6, ge int32
	var gf, gg, cl, gh, Z, gi, gj, gk, cm, gl, g, h, i, j, k, gm int32
	var gn, gp, gq, gr, gs, y, gt, gu, gv int32
	z = 0
	cn = m.G1
	if cn == 2 {
		goto p
	}
	l = l0
	A = l1
	aa = z
	ab = z
	ac = z
q:
	cx = m.G1
	if cx == 2 {
		goto r
	}
	d = z
s:
	cE = m.G1
	a7 = 0
	if base.B2i32(cE == a7)|base.B2i32(d == a7) != 0 {
		goto t
	}
	c = ab
u:
	dp = m.G1
	if dp == 0 {
		goto v
	}
	J = aa
	e = ac
w:
	dB = m.G1
	if base.B2i32(dB == 0)|base.B2i32(d == 1) != 0 {
		goto x
	}
	bt = J
y:
	dE = m.G1
	if dE == 0 {
		goto z
	}
	ar = l
	K = bt
A:
	dF = m.G1
	if K != 0 {
		goto B
	}
	bv = 1
C:
	if bv != 0 {
		goto D
	}
	bS = ar
	aL = K
E:
	eA = m.G1
	if eA == 0 {
		goto F
	}
	aR = bS
	aS = aL
G:
	eK = m.G1
	if base.B2i32(eK == 0)|base.B2i32(d == 3) != 0 {
		goto H
	}
	b6 = aR
I:
	w = aS
	x = b6
c:
	fg = m.G1
	if base.B2i32(fg == 0)|base.B2i32(d == 4) != 0 {
		goto J
	}
	a2 = x
K:
	fM = m.G1
	if base.B2i32(fM == 0)|base.B2i32(d == 5) != 0 {
		goto L
	}
	Z = a2
M:
	gi = m.G1
	if base.B2i32(gi == 0)|base.B2i32(d == 6) != 0 {
		goto N
	}
	cm = Z
O:
	gl = m.G1
	if gl == 0 {
		goto P
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	co = m.G2
	cp = m.G2
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	*(*int32)(unsafe.Add(a, uint32(co))) = cq - 20
	cr = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	ct = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cv = *(*int32)(unsafe.Add(a, uint32(o)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	l = cs
	A = cw
	aa = ct
	ab = cu
	ac = cv
	goto q
a:
	gm = m.G2
	gn = *(*int32)(unsafe.Add(a, uint32(gm)))
	*(*int32)(unsafe.Add(a, uint32(gn))) = k
	gp = m.G2
	gq = m.G2
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr + 4
	gs = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(gs)))
	*(*int32)(unsafe.Add(a, uint32(y))) = g
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = j
	gt = m.G2
	gu = m.G2
	gv = *(*int32)(unsafe.Add(a, uint32(gu)))
	*(*int32)(unsafe.Add(a, uint32(gt))) = gv + 20
	m.StepsLeft = b
	return 0
r:
	cy = m.G2
	cz = m.G2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cA - 4
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	d = cD
	goto s
t:
	n = 0
	cF = m.G1
	if cF == 2 {
		goto Q
	}
	a8 = n
	a9 = n
	ba = n
	ad = n
	B = n
R:
	cP = m.G1
	if cP == 2 {
		goto S
	}
	C = n
T:
	cW = m.G1
	if cW == 0 {
		goto U
	}
	q = a8
	D = a9
	E = ba
V:
	c0 = m.G1
	if D != 0 {
		goto W
	}
	bc = 1
X:
	if bc != 0 {
		goto Y
	}
	F = q
Z:
	c5 = m.G1
	if c5 == 0 {
		goto aa
	}
	G = D
ab:
	c6 = m.G1
	if base.B2i32(c6 == 0)|base.B2i32(C == 1) != 0 {
		goto ac
	}
	r = F
ad:
	c9 = m.G1
	if c9 == 0 {
		goto ae
	}
	af = G
	ag = B
af:
	da = m.G1
	if base.B2i32(da == 0)|base.B2i32(C == 2) != 0 {
		goto ag
	}
	bi = ad
ah:
	dd = m.G1
	if dd == 0 {
		goto ai
	}
aj:
	bj = r
ak:
	de = m.G1
	if de == 0 {
		goto al
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	do = m.G1
	if do == 1 {
		g = l
		h = aa
		i = ab
		j = ac
		k = 0
		goto a
	}
	c = bk
	goto u
Q:
	cG = m.G2
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = cI - 20
	cJ = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = *(*int32)(unsafe.Add(a, uint32(p)))
	cL = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	cO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a8 = cK
	a9 = cO
	ba = cL
	ad = cN
	B = cM
	goto R
b:
	df = m.G2
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = ak
	dh = m.G2
	di = m.G2
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	*(*int32)(unsafe.Add(a, uint32(dh))) = dj + 4
	dk = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(dk)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ah
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ai
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ad
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 20
	bk = 0
	goto d
S:
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS - 4
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	C = cV
	goto T
U:
	cX = m.G0
	bb = cX - 16
	m.G0 = bb
	cY = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	cZ = Fn5767(m, 24)
	a = m.M
	b = m.StepsLeft
	q = cY
	D = base.B2i32(cZ == 0)
	E = bb
	goto V
W:
	bc = c0
	goto X
Y:
	c1 = m.G1
	bd = 0
	if base.B2i32(c1 == bd)|base.B2i32(C == bd) != 0 {
		goto am
	}
	ae = q
an:
	c4 = m.G1
	if c4 == 0 {
		bj = ae
		goto ak
	}
	F = ae
	goto Z
am:
	m.StepsLeft = b - 1
	c2 = Fn5614(m, q, 8199, 24)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		ah = q
		ai = D
		aj = B
		ak = 0
		goto b
	}
	ae = c2
	goto an
aa:
	m.StepsLeft = b - 1
	be = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = be
	G = be
	goto ab
ac:
	m.StepsLeft = b - 1
	c7 = Fn5613(m, G, F, 7, 24)
	a = m.M
	b = m.StepsLeft
	bf = 1
	c8 = m.G1
	if c8 == bf {
		ah = F
		ai = G
		aj = B
		ak = bf
		goto b
	}
	r = c7
	goto ad
ae:
	bg = r + 20
	*(*int32)(unsafe.Add(a, uint32(bg))) = 0
	bh = r + 12
	*(*int64)(unsafe.Add(a, uint32(bh))) = 0
	af = bg
	ag = bh
	goto af
ag:
	m.StepsLeft = b - 1
	db = Fn5711(m, 0, 4)
	a = m.M
	b = m.StepsLeft
	dc = m.G1
	if dc == 1 {
		ah = r
		ai = af
		aj = ag
		ak = 2
		goto b
	}
	bi = db
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	*(*int32)(unsafe.Add(a, uint32(af))) = bi
	goto aj
al:
	m.G0 = E + 16
	bk = bj
	goto d
v:
	bl = A + 84
	dq = *(*int32)(unsafe.Add(a, uint32(bl)))
	dr = *(*int32)(unsafe.Add(a, uint32(l+20)))
	bm = 4
	al = *(*int32)(unsafe.Add(a, uint32(dq+dr<<2-bm)))
	H = 0
	ds = m.G0
	am = ds - 16
	if 174 < uint32(al) {
		goto ao
	}
	t = al
ap:
	if t == 0 {
		aq = H
		goto e
	}
	dt = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(dt) <= uint32(t) {
		aq = H
		goto e
	}
	an = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = an
	bn = an + 20
	du = int32(*(*uint8)(unsafe.Add(a, uint32(an+16))))
	if du&1 == 0 {
		goto aq
	}
	ao = bn
ar:
	bo = int32(uint32(t) >> 9)
	dw = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(dw) <= uint32(bo) {
		I = H
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	ap = *(*int32)(unsafe.Add(a, uint32(dx+bo<<2)))
	if ap == 0 {
		I = H
		goto f
	}
	bp = ap + 20
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ap+16))))
	if dy&1 == 0 {
		goto as
	}
	bq = bp
at:
	I = bq + t&511<<3 + 8
f:
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = am + 12
	if I == 0 {
		goto au
	}
	dA = *(*int32)(unsafe.Add(a, uint32(I+4)))
	aq = dA
e:
	br = aq
av:
	J = br
	e = bl
	goto w
ao:
	t = int32(uint32(al) >> (uint(bm) % 32))
	goto ap
aq:
	dv = *(*int32)(unsafe.Add(a, uint32(bn)))
	ao = dv
	goto ar
as:
	dz = *(*int32)(unsafe.Add(a, uint32(bp)))
	bq = dz
	goto at
au:
	br = 0
	goto av
x:
	m.StepsLeft = b - 1
	dC = Fn3996(m, c, J)
	a = m.M
	b = m.StepsLeft
	bs = 1
	dD = m.G1
	if dD == bs {
		g = l
		h = J
		i = c
		j = e
		k = bs
		goto a
	}
	bt = dC
	goto y
z:
	bu = *(*int32)(unsafe.Add(a, uint32(l+16)))
	ar = bu
	K = base.B2i32(bu == 0)
	goto A
B:
	bv = dF
	goto C
D:
	f = ar
	bw = K
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = m.G1
	if dG == 0 {
		goto ax
	}
	R = bw
ay:
	d3 = m.G1
	if base.B2i32(d3 == 0)|base.B2i32(d == 2) != 0 {
		goto az
	}
	aJ = R
aA:
	ez = m.G1
	if ez == 0 {
		goto aB
	}
	bR = f
aC:
	bS = bR
	aL = aJ
	goto E
ax:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if L != 37 {
		goto aD
	}
	dS = *(*int32)(unsafe.Add(a, uint32(e)))
	dT = *(*int32)(unsafe.Add(a, uint32(f+20)))
	bE = 4
	ay = *(*int32)(unsafe.Add(a, uint32(dS+dT<<2-bE)))
	P = 0
	dU = m.G0
	az = dU - 16
	if 174 < uint32(ay) {
		goto aE
	}
	v = ay
aF:
	if v == 0 {
		aD = P
		goto g
	}
	dV = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(dV) <= uint32(v) {
		aD = P
		goto g
	}
	aA = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(az)+12)) = aA
	bF = aA + 20
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aA+16))))
	if dW&1 == 0 {
		goto aG
	}
	aB = bF
aH:
	bG = int32(uint32(v) >> 9)
	dY = *(*int32)(unsafe.Add(a, uint32(aB)))
	if uint32(dY) <= uint32(bG) {
		Q = P
		goto h
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(aB+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(dZ+bG<<2)))
	if aC == 0 {
		Q = P
		goto h
	}
	bH = aC + 20
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(aC+16))))
	if d0&1 == 0 {
		goto aI
	}
	bI = bH
aJ:
	Q = bI + v&511<<3 + 8
h:
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = az + 12
	if Q == 0 {
		goto aK
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	aD = d2
g:
	bJ = aD
aL:
	R = bJ
	goto ay
aD:
	if L != 42 {
		aR = f
		aS = L
		goto G
	}
	dH = *(*int32)(unsafe.Add(a, uint32(A+84)))
	bx = 16
	dI = *(*int32)(unsafe.Add(a, uint32(f+bx)))
	by = 4
	as = *(*int32)(unsafe.Add(a, uint32(dH+dI<<2-by)))
	N = 0
	dJ = m.G0
	at = dJ - bx
	if 174 < uint32(as) {
		goto aM
	}
	u = as
aN:
	if u == 0 {
		ax = N
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(dK) <= uint32(u) {
		ax = N
		goto i
	}
	au = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = au
	bz = au + 20
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(au+16))))
	if dL&1 == 0 {
		goto aO
	}
	av = bz
aP:
	bA = int32(uint32(u) >> 9)
	dN = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(dN) <= uint32(bA) {
		O = N
		goto j
	}
	dO = *(*int32)(unsafe.Add(a, uint32(av+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(dO+bA<<2)))
	if aw == 0 {
		O = N
		goto j
	}
	bB = aw + 20
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(aw+16))))
	if dP&1 == 0 {
		goto aQ
	}
	bC = bB
aR:
	O = bC + u&511<<3 + 8
j:
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = at + 12
	if O == 0 {
		goto aS
	}
	dR = *(*int32)(unsafe.Add(a, uint32(O+4)))
	ax = dR
i:
	bD = ax
aT:
	w = L
	x = bD
	goto c
aM:
	u = int32(uint32(as) >> (uint(by) % 32))
	goto aN
aO:
	dM = *(*int32)(unsafe.Add(a, uint32(bz)))
	av = dM
	goto aP
aQ:
	dQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = dQ
	goto aR
aS:
	bD = 0
	goto aT
aE:
	v = int32(uint32(ay) >> (uint(bE) % 32))
	goto aF
aG:
	dX = *(*int32)(unsafe.Add(a, uint32(bF)))
	aB = dX
	goto aH
aI:
	d1 = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = d1
	goto aJ
aK:
	bJ = 0
	goto aL
az:
	bK = 0
	d4 = m.G1
	if d4 == 2 {
		goto aU
	}
	aF = c
	aG = R
	bL = bK
aV:
	ec = m.G1
	if ec == 2 {
		goto aW
	}
	bM = bK
aX:
	ej = m.G1
	if ej == 0 {
		goto aY
	}
	T = aG
	aH = bL
aZ:
	el = m.G1
	bN = 0
	if base.B2i32(el == bN)|base.B2i32(bM == bN) != 0 {
		goto a0
	}
	bP = T
a1:
	eo = m.G1
	if eo == 0 {
		goto a2
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ey = m.G1
	if ey == 1 {
		g = f
		h = R
		i = c
		j = e
		k = 2
		goto a
	}
	aJ = bQ
	goto aA
aU:
	d5 = m.G2
	d6 = m.G2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	*(*int32)(unsafe.Add(a, uint32(d5))) = d7 - 12
	d8 = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(d8)))
	d9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	ea = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	aF = d9
	aG = ea
	bL = eb
	goto aV
a3:
	ep = m.G2
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	*(*int32)(unsafe.Add(a, uint32(eq))) = 0
	er = m.G2
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er))) = et + 4
	eu = m.G2
	aI = *(*int32)(unsafe.Add(a, uint32(eu)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aF
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = aH
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 12
	bQ = 0
	goto k
aW:
	ed = m.G2
	ee = m.G2
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	*(*int32)(unsafe.Add(a, uint32(ed))) = ef - 4
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	bM = ei
	goto aX
aY:
	ek = m.G0
	S = ek - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = aG
	T = S + 12
	aH = S
	goto aZ
a0:
	bO = 1
	m.StepsLeft = b - 1
	em = Fn4003(m, bO, T, aF)
	a = m.M
	b = m.StepsLeft
	en = m.G1
	if en == bO {
		goto a3
	}
	bP = em
	goto a1
a2:
	m.G0 = aH + 16
	bQ = bP
	goto k
aB:
	aK = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if aK != 0 {
		f = aK
		bw = aJ
		goto aw
	}
	bR = aK
	goto aC
F:
	aM = 0
	eB = m.G0
	aN = eB - 16
	eC = *(*int32)(unsafe.Add(a, _consts[39]))
	if uint32(eC) <= 154 {
		bX = aM
		goto a4
	}
	aO = *(*int32)(unsafe.Add(a, _consts[40]))
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = aO
	bT = aO + 20
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aO+16))))
	if eD&1 == 0 {
		goto a5
	}
	aP = bT
a6:
	eF = *(*int32)(unsafe.Add(a, uint32(aP)))
	if uint32(eF) <= 0 {
		U = aM
		goto l
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aP+4)))
	bU = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(eG+bU)))
	if aQ == bU {
		U = aM
		goto l
	}
	bV = aQ + 20
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+16))))
	if eH&1 == 0 {
		goto a7
	}
	bW = bV
a8:
	U = bW + 1240
l:
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = aN + 12
	if U == 0 {
		goto a9
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(U+4)))
	bX = eJ
a4:
	bY = bX
ba:
	w = aL
	x = bY
	goto c
a5:
	eE = *(*int32)(unsafe.Add(a, uint32(bT)))
	aP = eE
	goto a6
a7:
	eI = *(*int32)(unsafe.Add(a, uint32(bV)))
	bW = eI
	goto a8
a9:
	bY = 0
	goto ba
H:
	bZ = 0
	eL = m.G1
	if eL == 2 {
		goto bb
	}
	V = 25348014
	aU = 3
	b0 = bZ
bc:
	eT = m.G1
	if eT == 2 {
		goto bd
	}
	b1 = bZ
be:
	e0 = m.G1
	if e0 == 0 {
		goto bf
	}
	aV = b0
bg:
	e2 = m.G1
	b2 = 0
	if base.B2i32(e2 == b2)|base.B2i32(b1 == b2) != 0 {
		goto bh
	}
	b4 = V
bi:
	e5 = m.G1
	if e5 == 0 {
		goto bj
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ff = m.G1
	if ff == 1 {
		g = aR
		h = aS
		i = c
		j = e
		k = 3
		goto a
	}
	b6 = b5
	goto I
bb:
	eM = m.G2
	eN = m.G2
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eO - 12
	eP = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	eR = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	eS = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	V = eQ
	aU = eR
	b0 = eS
	goto bc
bk:
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e7))) = b3
	e8 = m.G2
	e9 = m.G2
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	*(*int32)(unsafe.Add(a, uint32(e8))) = fa + 4
	fb = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(fb)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = V
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(aW)+8)) = aV
	fc = m.G2
	fd = m.G2
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	*(*int32)(unsafe.Add(a, uint32(fc))) = fe + 12
	b5 = 0
	goto m
bd:
	eU = m.G2
	eV = m.G2
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	*(*int32)(unsafe.Add(a, uint32(eU))) = eW - 4
	eX = m.G2
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	b1 = eZ
	goto be
bf:
	e1 = *(*int32)(unsafe.Add(a, _consts[4]))
	aV = e1
	goto bg
bh:
	b3 = 0
	m.StepsLeft = b - 1
	e3 = Fn9516(m, aV, V, aU, b3)
	a = m.M
	b = m.StepsLeft
	e4 = m.G1
	if e4 == 1 {
		goto bk
	}
	b4 = e3
	goto bi
bj:
	b5 = b4
	goto m
J:
	b7 = 0
	fh = m.G1
	if fh == 2 {
		goto bl
	}
	aY = c
	aZ = x
	b8 = b7
bm:
	fp = m.G1
	if fp == 2 {
		goto bn
	}
	b9 = b7
bo:
	fw = m.G1
	if fw == 0 {
		goto bp
	}
	X = aZ
	a0 = b8
bq:
	fy = m.G1
	ca = 0
	if base.B2i32(fy == ca)|base.B2i32(b9 == ca) != 0 {
		goto br
	}
	cc = X
bs:
	fB = m.G1
	if fB == 0 {
		goto bt
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	fL = m.G1
	if fL == 1 {
		g = x
		h = w
		i = c
		j = e
		k = 4
		goto a
	}
	a2 = cd
	goto K
bl:
	fi = m.G2
	fj = m.G2
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fk - 12
	fl = m.G2
	aX = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = *(*int32)(unsafe.Add(a, uint32(aX)))
	fn = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	aY = fm
	aZ = fn
	b8 = fo
	goto bm
bu:
	fC = m.G2
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	*(*int32)(unsafe.Add(a, uint32(fD))) = 0
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 4
	fH = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(fH)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = aY
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = a0
	fI = m.G2
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fK + 12
	cd = 0
	goto n
bn:
	fq = m.G2
	fr = m.G2
	fs = *(*int32)(unsafe.Add(a, uint32(fr)))
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs - 4
	ft = m.G2
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fv = *(*int32)(unsafe.Add(a, uint32(fu)))
	b9 = fv
	goto bo
bp:
	fx = m.G0
	W = fx - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = aZ
	X = W + 12
	a0 = W
	goto bq
br:
	cb = 1
	m.StepsLeft = b - 1
	fz = Fn4003(m, cb, X, aY)
	a = m.M
	b = m.StepsLeft
	fA = m.G1
	if fA == cb {
		goto bu
	}
	cc = fz
	goto bs
bt:
	m.G0 = a0 + 16
	cd = cc
	goto n
L:
	ce = 2
	cf = 0
	fN = m.G1
	if fN == ce {
		goto bv
	}
	Y = 25335637
	a4 = ce
	cg = cf
bw:
	fV = m.G1
	if fV == 2 {
		goto bx
	}
	ch = cf
by:
	f2 = m.G1
	if f2 == 0 {
		goto bz
	}
	a5 = cg
bA:
	f4 = m.G1
	ci = 0
	if base.B2i32(f4 == ci)|base.B2i32(ch == ci) != 0 {
		goto bB
	}
	ck = Y
bC:
	f7 = m.G1
	if f7 == 0 {
		goto bD
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	gh = m.G1
	if gh == 1 {
		g = a2
		h = w
		i = c
		j = e
		k = 5
		goto a
	}
	Z = cl
	goto M
bv:
	fO = m.G2
	fP = m.G2
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fQ - 12
	fR = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(a3)))
	fT = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	fU = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	Y = fS
	a4 = fT
	cg = fU
	goto bw
bE:
	f8 = m.G2
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = cj
	ga = m.G2
	gb = m.G2
	gc = *(*int32)(unsafe.Add(a, uint32(gb)))
	*(*int32)(unsafe.Add(a, uint32(ga))) = gc + 4
	gd = m.G2
	a6 = *(*int32)(unsafe.Add(a, uint32(gd)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = Y
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(a6)+8)) = a5
	ge = m.G2
	gf = m.G2
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(ge))) = gg + 12
	cl = 0
	goto o
bx:
	fW = m.G2
	fX = m.G2
	fY = *(*int32)(unsafe.Add(a, uint32(fX)))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fY - 4
	fZ = m.G2
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)))
	ch = f1
	goto by
bz:
	f3 = *(*int32)(unsafe.Add(a, _consts[4]))
	a5 = f3
	goto bA
bB:
	cj = 0
	m.StepsLeft = b - 1
	f5 = Fn9516(m, a5, Y, a4, cj)
	a = m.M
	b = m.StepsLeft
	f6 = m.G1
	if f6 == 1 {
		goto bE
	}
	ck = f5
	goto bC
bD:
	cl = ck
	goto o
N:
	m.StepsLeft = b - 1
	gj = Fn4026(m, c, Z)
	a = m.M
	b = m.StepsLeft
	gk = m.G1
	if gk == 1 {
		g = Z
		h = w
		i = c
		j = e
		k = 6
		goto a
	}
	cm = gj
	goto O
P:
	m.StepsLeft = b
	return cm
}
func Fn7112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var n, Y, Z, aa, ab, ac, d, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, g, A, h, B, o, C, D, p, I, q, J, ao, ap, aq int32
	var ar, as, at, au, k, av, aw, K, ax, ay, b, r, az, aA, l, L int32
	var E, f, aB, N, aC, aD, aE, aF, aG, O, aH, aI, s, F, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, P, Q, aR, aS, R, aT, S, aU, aV, aW int32
	var aX, aY, aZ, T, a0, a1, a2, U, a3, t, a4, a5, a6, G, a7, a8 int32
	var V, u, a9, ba, W, bb, v, bc, bd, be, i, j, bf, H, bg, bh int32
	var bi, bj, bk, bl, X, w, x, y, z, bm, bn, bo, bp, bq, br, e int32
	var bs, bt, bu int32
	_, _ = bd, bh
	n = 0
	Y = m.G1
	if Y == 2 {
		goto d
	}
	g = l0
	A = l1
	h = l2
	B = l3
	o = l4
	C = l5
	D = l6
	p = l7
	I = n
	q = n
	J = n
e:
	ao = m.G1
	if ao == 2 {
		goto f
	}
	k = n
g:
	av = m.G1
	if av == 0 {
		goto h
	}
	b = I
	r = J
i:
	az = m.G1
	if az == 0 {
		goto j
	}
	E = q
	f = r
k:
	aB = m.G1
	N = 0
	if base.B2i32(aB == N)|base.B2i32(k == N) != 0 {
		goto l
	}
	t = E
m:
	a4 = m.G1
	if a4 == 0 {
		goto n
	}
	u = t
o:
	a9 = m.G1
	if base.B2i32(a9 == 0)|base.B2i32(k == 1) != 0 {
		goto p
	}
	v = u
q:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(k == 2) != 0 {
		goto r
	}
s:
	i = v
	j = f
a:
	bf = m.G1
	if bf == 0 {
		goto t
	}
	H = g
u:
	bg = m.G1
	if base.B2i32(bg == 0)|base.B2i32(k == 3) != 0 {
		goto v
	}
w:
	bj = m.G1
	if bj == 0 {
		goto x
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 44
	ac = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+32))
	al = *(*int32)(unsafe.Add(a, uint32(d)+36))
	am = *(*int32)(unsafe.Add(a, uint32(d)+40))
	an = *(*int32)(unsafe.Add(a, uint32(d)+4))
	g = ad
	A = an
	h = ae
	B = af
	o = ag
	C = ah
	D = ai
	p = aj
	I = ak
	q = al
	J = am
	goto e
b:
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = z
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq + 4
	br = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = y
	bs = m.G2
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bu + 44
	m.StepsLeft = c
	return 0
f:
	ap = m.G2
	aq = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ar - 4
	as = m.G2
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	k = au
	goto g
h:
	aw = m.G0
	K = aw - 48
	m.G0 = K
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	ay = *(*int32)(unsafe.Add(a, uint32(ax+572)))
	b = K
	r = base.B2i32(ay&16 == 0)
	goto i
j:
	if r != 0 {
		i = q
		j = r
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	l = *(*int32)(unsafe.Add(a, uint32(aA+560)))
	if h&-3 == 0 {
		i = q
		j = l
		goto a
	}
	L = base.B2i32(l&-3 == 0)
	if l&-3 == 0 {
		i = L
		j = l
		goto a
	}
	E = L
	f = l
	goto k
l:
	aC = m.G1
	if aC == 2 {
		goto y
	}
	s = f
	F = h
z:
	aJ = m.G1
	aK = m.G1
	if aK == 2 {
		goto A
	}
	P = 0
B:
	if base.B2i32(aJ == 0)|base.B2i32(P == 0) != 0 {
		goto C
	}
	R = s
D:
	aT = m.G1
	if aT == 0 {
		goto E
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	a3 = m.G1
	if a3 == 1 {
		w = g
		x = E
		y = f
		z = 0
		goto b
	}
	t = U
	goto m
y:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 8
	aG = m.G2
	O = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	aI = *(*int32)(unsafe.Add(a, uint32(O)+4))
	s = aH
	F = aI
	goto z
F:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = Q
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	T = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(T))) = s
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = F
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 8
	U = 0
	goto c
A:
	aL = m.G2
	aM = m.G2
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aN - 4
	aO = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	P = aQ
	goto B
C:
	Q = 0
	m.StepsLeft = c - 1
	aR = Fn5985(m, s, F, Q)
	a = m.M
	c = m.StepsLeft
	aS = m.G1
	if aS == 1 {
		goto F
	}
	R = aR
	goto D
E:
	if R != 0 {
		goto G
	}
	S = 0
H:
	U = S
	goto c
G:
	S = 6
	goto H
n:
	if t&-3 != 0 {
		i = t
		j = f
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g+40)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5+380)))
	G = a6 + o - 2
	if G < 0 {
		i = G
		j = f
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, _consts[6]))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7+572)))
	if a8&8 != 0 {
		goto I
	}
	V = G
J:
	u = V
	goto o
I:
	V = 0
	goto J
p:
	m.StepsLeft = c - 1
	ba = Fn10299(m, u)
	a = m.M
	c = m.StepsLeft
	W = 1
	bb = m.G1
	if bb == W {
		w = g
		x = u
		y = f
		z = W
		goto b
	}
	v = ba
	goto q
r:
	m.StepsLeft = c - 1
	bd = Fn6002(m, f, h, v)
	a = m.M
	c = m.StepsLeft
	be = m.G1
	if be == 1 {
		w = g
		x = v
		y = f
		z = 2
		goto b
	}
	goto s
t:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 28472592
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	H = b + 8
	goto u
v:
	m.StepsLeft = c - 1
	bh = Fn5264(m, 3447, H, p)
	a = m.M
	c = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		w = H
		x = i
		y = j
		z = 3
		goto b
	}
	goto w
x:
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m.G0 = b + 48
	if bk != 0 {
		goto K
	}
	X = bl
L:
	m.StepsLeft = c
	return X
K:
	X = 0
	goto L
}
func Fn7289(m *base.Module, l0 int32, l1 int32) int32 {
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
	if a4&-2 != 27747152 {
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
	a7 = Fn4573(m, c)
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
	ba = *(*int32)(unsafe.Add(a, _consts[19]))
	if ba <= al {
		A = 0
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(al<<4)+uint32(_consts[20])))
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
	bg = Fn9395(m, p, j, q)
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
	bA = Fn9379(m, F, 27864024, U)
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
	Fn5048(m, L, 25235114, ay)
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
	cf = Fn12688(m, r)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cg = Fn4591(m)
	a = m.M
	b = m.StepsLeft
	aa = cf
	ab = cg
	ac = ce
	goto ap
aq:
	m.StepsLeft = b - 1
	ci = Fn9485(m, ac, r, aa, ab)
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
	cy = Fn9398(m, ae, ad, s)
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
func Fn7448(m *base.Module, l0 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, aG, aH, aI, aJ, aK, n, aL, aM, aN, aO, V, W, X, Y, aP int32
	var aQ, aR, aS, aT, aU, aV, f, aW, aX, Z, g, c, F, d, aY, o int32
	var aZ, a0, h, a1, a2, p, q, a3, aa, ab, a4, a5, a6, a7, a8, ac int32
	var a9, ba, r, ad, bb, bc, bd, be, bf, bg, bh, ae, bi, bj, O, G int32
	var bk, af, bl, bm, bn, ag, bo, bp, bq, br, bs, bt, bu, ah, bv, bw int32
	var bx, ai, by, H, bz, bA, aj, bB, bC, s, I, J, bD, bE, bF, bG int32
	var bH, bI, ak, bJ, t, bK, bL, bM, bN, bO, bP, bQ, P, bR, al, bS int32
	var bT, bU, bV, Q, bW, am, bX, bY, an, ao, bZ, b0, b1, b2, b3, b4 int32
	var ap, b5, b6, b7, b8, b9, i, u, j, ca, cb, cc, k, cd, aq, ar int32
	var ce, K, L, N, cf, as, at, au, cg, av, ch, ci, cj, ck, cl, aw int32
	var cm, cn, R, S, co, cp, cq, cr, cs, ct, cu, cv, ax, cw, cx, cy int32
	var cz, cA, cB, cC, cD, ay, cE, cF, cG, cH, cI, v, w, x, y, cJ int32
	var cK, cL, cM, cN, cO, z, cP, cQ, cR int32
	var cS, az, e, aA, cT, T, cU, A, aB, aC, aD, U, l, aE, B, aF int64
	var C int64
	var D, cV float64
	_ = bl
	E = 0
	aG = m.G1
	if aG == 2 {
		goto h
	}
	V = l0
	W = E
	az = 0
	X = E
	Y = E
i:
	aP = m.G1
	if aP == 2 {
		goto j
	}
	f = E
k:
	aW = m.G1
	if aW == 0 {
		goto l
	}
	g = X
m:
	c = V
	F = W
	e = az
	d = Y
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = m.G1
	if aY == 0 {
		goto o
	}
	o = F
p:
	aZ = m.G1
	if aZ == 0 {
		goto q
	}
	h = o
r:
	a1 = m.G1
	if a1 == 0 {
		goto s
	}
	p = h
	q = d
t:
	a3 = m.G1
	aa = 0
	if base.B2i32(a3 == aa)|base.B2i32(f == aa) != 0 {
		goto u
	}
	H = c
v:
	bz = m.G1
	if bz == 0 {
		goto w
	}
x:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(f == 1) != 0 {
		goto y
	}
z:
	bC = m.G1
	if bC == 0 {
		goto A
	}
	s = H
	I = p
	J = q
B:
	bD = m.G1
	if base.B2i32(bD == 0)|base.B2i32(f == 2) != 0 {
		goto C
	}
	U = e
D:
	b9 = m.G1
	if b9 == 0 {
		K = s
		L = I
		B = U
		N = J
		goto b
	}
	i = s
	u = I
	l = U
	j = J
c:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	k = i
F:
	cd = m.G1
	if cd == 0 {
		goto G
	}
	ar = u
H:
	ce = m.G1
	if ce != 0 {
		goto I
	}
	aE = base.I64_extend_i32_s(k >> 1)
J:
	K = k
	L = ar
	B = aE
	N = j
b:
	cf = m.G1
	if cf == 0 {
		goto K
	}
	as = K
	at = L
	aF = B
	au = N
L:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(f == 4) != 0 {
		goto M
	}
N:
	cI = m.G1
	if cI == 0 {
		goto O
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
	n = *(*int32)(unsafe.Add(a, uint32(aK)))
	aL = *(*int32)(unsafe.Add(a, uint32(n)))
	aM = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cS = *(*int64)(unsafe.Add(a, uint32(n)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(n)+4))
	V = aL
	W = aO
	az = cS
	X = aM
	Y = aN
	goto i
a:
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cK))) = y
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 4
	cO = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(z))) = v
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = w
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = x
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 24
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
	f = aV
	goto k
l:
	aX = m.G0
	Z = aX - 48
	m.G0 = Z
	g = Z
	goto m
o:
	if c == 2 {
		as = c
		at = F
		aF = e
		au = d
		goto L
	}
	if c&1 == 0 {
		o = base.B2i32(c == 0)
		goto p
	}
	K = c
	L = F
	B = base.I64_extend_i32_s(c >> 1)
	N = d
	goto b
q:
	if o != 0 {
		i = c
		u = o
		l = e
		j = d
		goto c
	}
	if c&2 != 0 {
		i = c
		u = o
		l = e
		j = d
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	h = a0&31 - 4
	goto r
s:
	switch h {
	case 0:
	default:
		i = c
		u = h
		l = e
		j = d
		goto c
	case 6:
		s = c
		I = h
		J = d
		goto B
	}
	D = *(*float64)(unsafe.Add(a, uint32(c+12)))
	if base.F64_lt(D, float64(1.8446744073709552e+19)) == 0 {
		goto d
	}
	if base.F64_ge(D, float64(-9.223372036854776e+18)) == 0 {
		goto d
	}
	if base.F64_ge(D, float64(0)) != 0 {
		goto P
	}
	aA = base.I64_trunc_sat_f64_s(D)
Q:
	K = c
	L = h
	B = aA
	N = d
	goto b
d:
	a2 = *(*int32)(unsafe.Add(a, _consts[56]))
	p = a2
	q = g + 16
	goto t
P:
	aA = base.I64_trunc_sat_f64_u(D)
	goto Q
u:
	ab = 0
	a4 = m.G1
	if a4 == 2 {
		goto R
	}
	r = q
	ad = ab
S:
	bb = m.G1
	if bb == 2 {
		goto T
	}
	ae = ab
U:
	bi = m.G1
	if bi == 0 {
		goto V
	}
	G = ad
W:
	bk = m.G1
	af = 0
	if base.B2i32(bk == af)|base.B2i32(ae == af) != 0 {
		goto X
	}
Y:
	bn = m.G1
	if bn == 0 {
		goto Z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	by = m.G1
	if by == 1 {
		v = c
		w = p
		C = e
		x = q
		y = 0
		goto a
	}
	H = ai
	goto v
R:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 8
	a8 = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(a8)))
	a9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ba = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	r = a9
	ad = ba
	goto S
aa:
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = 0
	br = m.G2
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	*(*int32)(unsafe.Add(a, uint32(br))) = bt + 4
	bu = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = r
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = G
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx + 8
	ai = 0
	goto e
T:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 4
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ae = bh
	goto U
V:
	bj = m.G0
	O = bj - 16
	m.G0 = O
	cV = *(*float64)(unsafe.Add(a, uint32(c+12)))
	*(*float64)(unsafe.Add(a, uint32(O))) = cV
	G = O
	goto W
X:
	m.StepsLeft = b - 1
	bl = Fn9373(m, r, 24, 25252860, G)
	a = m.M
	b = m.StepsLeft
	bm = m.G1
	if bm == 1 {
		goto aa
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	ag = Fn12679(m, r, 32)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto ab
	}
ac:
	m.G0 = G + 16
	ai = r
	goto e
ab:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(bo)
	goto ac
w:
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	goto x
y:
	m.StepsLeft = b - 1
	Fn5048(m, p, 25248632, g)
	a = m.M
	b = m.StepsLeft
	aj = 1
	bB = m.G1
	if bB == aj {
		v = H
		w = p
		C = e
		x = q
		y = aj
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	bE = m.G1
	if bE == 2 {
		goto ad
	}
	t = s
	T = 0
ae:
	bK = m.G1
	if bK == 2 {
		goto af
	}
	P = 0
ag:
	bR = m.G1
	al = 0
	if base.B2i32(bR == al)|base.B2i32(P == al) != 0 {
		goto ah
	}
	A = T
ai:
	bT = m.G1
	if bT == 0 {
		goto aj
	}
	Q = t
ak:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(P == 1) != 0 {
		goto al
	}
am:
	bY = m.G1
	if bY == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b8 = m.G1
	if b8 == 1 {
		v = s
		w = I
		C = e
		x = J
		y = 2
		goto a
	}
	U = aD
	goto D
ad:
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH - 12
	bI = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	cT = *(*int64)(unsafe.Add(a, uint32(ak)+4))
	t = bJ
	T = cT
	goto ae
g:
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = ao
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 + 4
	b4 = m.G2
	ap = *(*int32)(unsafe.Add(a, uint32(b4)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = an
	*(*int64)(unsafe.Add(a, uint32(ap)+4)) = aC
	b5 = m.G2
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b7 + 12
	aD = 0
	goto f
af:
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN - 4
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	P = bQ
	goto ag
ah:
	m.StepsLeft = b - 1
	cU = Fn4241(m, t, 25248699)
	a = m.M
	b = m.StepsLeft
	bS = m.G1
	if bS == 1 {
		an = t
		aC = T
		ao = 0
		goto g
	}
	A = cU
	goto ai
aj:
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	if bU&32 != 0 {
		goto ao
	}
	if 9223372036854775808 < uint64(A) {
		goto ap
	}
	aB = 0 - A
aq:
	aD = aB
	goto f
ap:
	bV = *(*int32)(unsafe.Add(a, _consts[56]))
	Q = bV
	goto ak
ao:
	aB = A
	goto aq
al:
	m.StepsLeft = b - 1
	Fn5048(m, Q, 25248676, 0)
	a = m.M
	b = m.StepsLeft
	am = 1
	bX = m.G1
	if bX == am {
		an = Q
		aC = A
		ao = am
		goto g
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	cb = Fn7639(m, i)
	a = m.M
	b = m.StepsLeft
	cc = m.G1
	if cc == 1 {
		v = i
		w = u
		C = l
		x = j
		y = 3
		goto a
	}
	k = cb
	goto F
G:
	aq = base.B2i32(k&1 == 0)
	if k&1 == 0 {
		c = k
		F = aq
		e = l
		d = j
		goto n
	}
	ar = aq
	goto H
I:
	aE = l
	goto J
K:
	m.G0 = g + 48
	m.StepsLeft = b
	return B
M:
	av = 2
	ch = m.G1
	if ch == av {
		goto ar
	}
	R = av
	S = 25218673
as:
	co = m.G1
	cp = m.G1
	if cp == 2 {
		goto at
	}
	ax = 0
au:
	if base.B2i32(co == 0)|base.B2i32(ax == 0) != 0 {
		goto av
	}
aw:
	cx = m.G1
	if cx == 0 {
		goto ax
	}
ay:
	cH = m.G1
	if cH == 1 {
		v = as
		w = at
		C = aF
		x = au
		y = 4
		goto a
	}
	goto N
ar:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 8
	cl = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(aw)))
	cn = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	R = cm
	S = cn
	goto as
az:
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	*(*int32)(unsafe.Add(a, uint32(cz))) = 0
	cA = m.G2
	cB = m.G2
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cC + 4
	cD = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(cD)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = R
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = S
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 8
	goto ay
at:
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs - 4
	ct = m.G2
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	ax = cv
	goto au
av:
	m.StepsLeft = b - 1
	Fn5111(m, R, S, 25253072)
	a = m.M
	b = m.StepsLeft
	cw = m.G1
	if cw == 1 {
		goto az
	}
	goto aw
ax:
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aQ, aR, aS, aT, aU, g, aV, aW, aX, aY, aZ, a0, a1, n, f int32
	var c, o, I, ac, ad, a2, a3, a4, a5, a6, a7, a8, p, a9, ba, ae int32
	var e, q, bb, af, h, ag, ah, bc, ai, j, d, bd, be, bf, bg, bh int32
	var aj, ak, bi, r, J, bj, al, am, an, ao, K, ap, L, s, t, u int32
	var aq, bk, ar, as, v, bl, w, N, bm, at, bn, bo, x, O, bp, bq int32
	var br, bs, bt, au, av, bu, y, P, bv, aw, ax, ay, az, Q, aA, R int32
	var z, A, B, aB, bw, aC, aD, aE, S, aF, T, U, bx, C, aG, aH int32
	var aI, by, aJ, k, D, E, bz, aK, V, F, bA, bB, G, H, bC, aL int32
	var bD, bE, aM, aN, aO, aP, bF, bG, W, bH, bI, bJ, X, Y, Z, aa int32
	var ab, bK, bL, bM, bN, bO, bP, i, bQ, bR, bS int32
	l = 0
	aQ = m.G1
	if aQ == 2 {
		goto e
	}
	n = l0
	f = l1
	c = l2
	o = l3
	I = l
	ac = l
	ad = l
f:
	a2 = m.G1
	if a2 == 2 {
		goto g
	}
	p = l
h:
	a9 = m.G1
	if a9 == 0 {
		goto i
	}
	e = ac
	q = ad
j:
	bb = m.G1
	if q != 0 {
		goto k
	}
	af = 1
l:
	if af == 0 {
		k = n
		D = I
		E = q
		goto a
	}
	h = n
	ag = I
	ah = q
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = m.G1
	if bc == 0 {
		goto n
	}
	j = ag
	d = ah
o:
	bd = m.G1
	if bd == 0 {
		goto p
	}
	w = h
	N = j
q:
	bm = m.G1
	at = 0
	if base.B2i32(bm == at)|base.B2i32(p == at) != 0 {
		goto r
	}
s:
	bo = m.G1
	if bo == 0 {
		goto t
	}
	x = w
	O = N
u:
	bp = m.G1
	if bp == 0 {
		goto v
	}
	aF = O
w:
	T = x
	U = aF
x:
	bx = m.G1
	if bx == 0 {
		goto y
	}
	aH = T
	aI = d
z:
	by = m.G1
	if by != 0 {
		goto A
	}
	aJ = f
B:
	k = aJ
	D = U
	E = aI
a:
	bz = m.G1
	if bz == 0 {
		goto C
	}
	aK = k
	V = D
	F = E
D:
	bA = m.G1
	if bA == 0 {
		goto E
	}
	G = aK
	H = f
F:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(p == 1) != 0 {
		goto G
	}
H:
	bE = m.G1
	if bE == 0 {
		goto I
	}
	aM = G
	aN = H
	aO = V
	aP = F
J:
	bF = m.G1
	if bF == 0 {
		goto K
	}
	W = aM
L:
	bH = m.G1
	if base.B2i32(bH == 0)|base.B2i32(p == 2) != 0 {
		goto M
	}
N:
	bJ = m.G1
	if bJ == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 28
	aU = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	n = aV
	f = aW
	c = aX
	o = aY
	I = a1
	ac = aZ
	ad = a0
	goto f
b:
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = ab
	bM = m.G2
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bM))) = bO + 4
	bP = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(i))) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = aa
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = Z
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS + 28
	m.StepsLeft = b
	return 0
g:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	p = a8
	goto h
i:
	ba = m.G0
	ae = ba - 32
	m.G0 = ae
	e = ae
	q = base.B2i32(uint32(f) <= uint32(n))
	goto j
k:
	af = bb
	goto l
n:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	j = ai - 33
	d = ai
	goto o
p:
	switch j {
	case 0:
		goto P
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 28:
		k = h
		D = j
		E = d
		goto a
	case 27, 29:
		x = h
		O = j
		goto u
	default:
	}
	if d != 95 {
		k = h
		D = j
		E = d
		goto a
	}
P:
	be = 27759510
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if bf == c&255 {
		goto Q
	}
	bg = 27759511
	bh = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if bh == c&255 {
		s = bg
		t = 10
		goto c
	}
	aj = 9
	ak = 27759512
	bi = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if bi == c&255 {
		ap = ak
		L = aj
		goto R
	}
	r = ak
	J = aj
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	al = bj ^ c&255*16843009
	am = -2139062144
	if (16843008-al|al)&am != am {
		s = r
		t = J
		goto c
	}
	an = 4
	ao = r + an
	K = J - an
	if 3 < uint32(K) {
		r = ao
		J = K
		goto S
	}
	ap = ao
	L = K
R:
	if L == 0 {
		goto T
	}
	s = ap
	t = L
c:
	u = s
	aq = t
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if c&255 == bk {
		goto V
	}
	ar = 1
	as = aq - ar
	if as != 0 {
		u = u + ar
		aq = as
		goto U
	}
T:
	v = 0
W:
	if v != 0 {
		T = h
		U = v
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 27759510
	bl = *(*int32)(unsafe.Add(a, _consts[7]))
	w = bl
	N = v
	goto q
Q:
	s = be
	t = 11
	goto c
V:
	v = u
	goto W
r:
	m.StepsLeft = b - 1
	Fn5048(m, w, 25201972, e)
	a = m.M
	b = m.StepsLeft
	bn = m.G1
	if bn == 1 {
		X = w
		Y = f
		Z = N
		aa = d
		ab = 0
		goto b
	}
	goto s
t:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	bq = 27759510
	br = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if br == c&255 {
		goto X
	}
	bs = 27759511
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if bt == c&255 {
		z = bs
		A = 10
		goto d
	}
	au = 9
	av = 27759512
	bu = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	if bu == c&255 {
		aA = av
		R = au
		goto Y
	}
	y = av
	P = au
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	aw = bv ^ c&255*16843009
	ax = -2139062144
	if (16843008-aw|aw)&ax != ax {
		z = y
		A = P
		goto d
	}
	ay = 4
	az = y + ay
	Q = P - ay
	if 3 < uint32(Q) {
		y = az
		P = Q
		goto Z
	}
	aA = az
	R = Q
Y:
	if R == 0 {
		goto aa
	}
	z = aA
	A = R
d:
	B = z
	aB = A
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if c&255 == bw {
		goto ac
	}
	aC = 1
	aD = aB - aC
	if aD != 0 {
		B = B + aC
		aB = aD
		goto ab
	}
aa:
	aE = 0
ad:
	if aE == 0 {
		aK = x
		V = O
		F = d
		goto D
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	if S != 0 {
		aM = x
		aN = f
		aO = S
		aP = d
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	aF = S
	goto w
X:
	z = bq
	A = 11
	goto d
ac:
	aE = B
	goto ad
y:
	C = T + 1
	aG = base.B2i32(f != C)
	if f != C {
		h = C
		ag = U
		ah = aG
		goto m
	}
	aH = C
	aI = aG
	goto z
A:
	aJ = aH
	goto B
C:
	m.G0 = e + 32
	m.StepsLeft = b
	return k
E:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 27759510
	bB = *(*int32)(unsafe.Add(a, _consts[7]))
	G = bB
	H = e + 16
	goto F
G:
	m.StepsLeft = b - 1
	Fn5048(m, G, 25201972, H)
	a = m.M
	b = m.StepsLeft
	aL = 1
	bD = m.G1
	if bD == aL {
		X = G
		Y = H
		Z = V
		aa = F
		ab = aL
		goto b
	}
	goto H
I:
	base.Wasm_trap_unreachable()
	for {
	}
K:
	bG = *(*int32)(unsafe.Add(a, _consts[56]))
	W = bG
	goto L
M:
	m.StepsLeft = b - 1
	Fn5048(m, W, 25369612, 0)
	a = m.M
	b = m.StepsLeft
	bI = m.G1
	if bI == 1 {
		X = W
		Y = aN
		Z = aO
		aa = aP
		ab = 2
		goto b
	}
	goto N
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7967(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	bD = Fn7977(m, j, k, x)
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
	V = 25367913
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
	cc = Fn6290(m, J)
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
	cl = Fn5047(m, ac, ad, aa, Z, L, V, I)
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
	cF = Fn7977(m, j, v, x)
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
	ah = 25367913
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
	dd = Fn6290(m, P)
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
	dm = Fn5047(m, ao, ap, am, al, R, ah, O)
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
	Fn7967(m, j, S, x)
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
func Fn8077(m *base.Module) int32 {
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
	R = *(*int32)(unsafe.Add(a, _consts[38]))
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
	aQ = Fn8073(m, e, t)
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
	aY = Fn8073(m, u, v)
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
	Fn5048(m, H, 25235191, 0)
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
func Fn8079(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ai, aj, ak, al, am, p, an, ao, ap, aq, H, I, J, K, ar int32
	var as, at, au, av, aw, ax, x, i, c, y, z, A, ay, L, az, aA int32
	var q, aB, N, B, f, d, aC, aD, aE, j, C, aF, e, aG, O, P int32
	var Q, k, r, l, g, aH, D, R, aI, S, aJ, aK, aL, T, aM, U int32
	var aN, V, h, aO, W, aP, aQ, aR, X, Y, Z, aa, aS, ab, E, F int32
	var s, G, aT, t, n, u, v, aU, ac, aV, aW, ad, ae, af, ag, ah int32
	var aX, aY, aZ, a0, a1, a2, w, a3, a4, a5 int32
	o = 0
	ai = m.G1
	if ai == 2 {
		goto e
	}
	H = l1
	I = o
	J = o
	K = o
f:
	ar = m.G1
	if ar == 2 {
		goto g
	}
	x = o
h:
	i = l0
	c = H
	y = I
	z = J
	A = K
b:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = m.G1
	if ay == 0 {
		goto i
	}
	B = i
	f = y
	d = A
j:
	aC = m.G1
	if aC == 0 {
		goto k
	}
	Q = B
	k = c
	r = f
	l = z
	g = d
l:
	aH = m.G1
	if aH == 0 {
		goto m
	}
n:
	aI = m.G1
	S = 0
	if base.B2i32(aI == S)|base.B2i32(x == S) != 0 {
		goto o
	}
p:
	aK = m.G1
	if aK == 0 {
		goto q
	}
r:
	aL = m.G1
	if aL == 0 {
		goto s
	}
	X = k
	Y = r
	Z = l
	aa = g
t:
	aS = m.G1
	if aS != 0 {
		goto u
	}
	ab = 0
v:
	E = X
	F = Y
	s = ab
	G = aa
c:
	aT = m.G1
	if aT == 0 {
		goto w
	}
	t = E
	n = F
	u = s
	v = G
a:
	aU = m.G1
	if base.B2i32(aU == 0)|base.B2i32(x == 1) != 0 {
		goto x
	}
y:
	aW = m.G1
	if aW == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 16
	am = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(am)))
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	ao = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+12))
	H = an
	I = ao
	J = aq
	K = ap
	goto f
d:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = ah
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = ad
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ag
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = af
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 16
	m.StepsLeft = b
	return 0
g:
	as = m.G2
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(as))) = au - 4
	av = m.G2
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	x = ax
	goto h
i:
	L = i + 20
	az = int32(*(*uint8)(unsafe.Add(a, uint32(i+16))))
	if az&1 == 0 {
		goto A
	}
	q = L
B:
	if c != 0 {
		goto C
	}
D:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	B = N
	f = q
	d = base.B2i32(N == 3)
	goto j
A:
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	q = aA
	goto B
C:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	*(*int32)(unsafe.Add(a, uint32(c))) = base.B2i32(aB&512 == 0)
	goto D
k:
	if d == 0 {
		goto E
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f+4)))
	i = aE
	y = f
	A = d
	goto b
F:
	j = 0
	C = *(*int32)(unsafe.Add(a, uint32(f+12)))
	aF = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if aF != 3828 {
		E = c
		F = C
		s = j
		G = d
		goto c
	}
	if c != 0 {
		goto G
	}
H:
	e = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if e == 0 {
		t = c
		n = e
		u = j
		v = d
		goto a
	}
	if e&3 != 0 {
		t = c
		n = e
		u = j
		v = d
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if aG&31 != 12 {
		t = c
		n = e
		u = j
		v = d
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e+16)))
	P = O & -2
	Q = P
	k = O
	r = e
	l = j
	g = P
	goto l
E:
	switch B - 1 {
	case 0:
		goto F
	case 1:
		X = c
		Y = f
		Z = z
		aa = d
		goto t
	default:
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f+12)))
	m.StepsLeft = b
	return aD
G:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	goto H
m:
	D = Q
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D == 27855904 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(D+52)))
	if R != 0 {
		D = R
		goto I
	}
	goto n
o:
	m.StepsLeft = b - 1
	Fn5088(m, g, 27855904)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		ad = k
		ae = r
		af = l
		ag = g
		ah = 0
		goto d
	}
	goto p
q:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	T = r + 20
	if k&1 != 0 {
		goto J
	}
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aM
K:
	aN = *(*int32)(unsafe.Add(a, uint32(U+16)))
	V = aN
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = *(*int32)(unsafe.Add(a, uint32(V+8)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	W = aO & 15
	if W != 6 {
		goto M
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h+8)))
	V = aR
	goto L
J:
	U = T
	goto K
M:
	switch W {
	case 0:
		goto N
	default:
		E = k
		F = h
		s = l
		G = g
		goto c
	case 4:
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	i = aQ
	c = 0
	y = h
	z = l
	A = g
	goto b
N:
	aP = *(*int32)(unsafe.Add(a, uint32(h+8)))
	m.StepsLeft = b
	return aP
u:
	ab = Z
	goto v
w:
	m.StepsLeft = b
	return s
x:
	m.StepsLeft = b - 1
	Fn5089(m, n, 25282144)
	a = m.M
	b = m.StepsLeft
	ac = 1
	aV = m.G1
	if aV == ac {
		ad = t
		ae = n
		af = u
		ag = v
		ah = ac
		goto d
	}
	goto y
z:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8483(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, aC, aD, aE, aF, aG, s, aH, aI, aJ, aK, c, Y, Z, e, aL int32
	var aM, aN, aO, aP, aQ, aR, f, aS, aT, aa, g, D, aU, E, ab, F int32
	var ac, ad, aV, n, ae, aW, G, H, aX, aY, I, af, ag, aZ, ah, ai int32
	var a0, a1, t, d, a2, aj, a3, a4, a5, u, a6, ak, a7, a8, a9, v int32
	var ba, bb, bc, o, bd, al, be, bf, bg, bh, p, bi, am, bj, bk, an int32
	var bl, J, bm, K, ao, L, ap, bn, w, bo, N, bp, bq, aq, ar, as int32
	var br, bs, x, bt, at, bu, O, bv, P, bw, Q, au, R, av, bx, y int32
	var by, S, bz, bA, aw, ax, bB, T, bC, q, U, bD, bE, bF, bG, bH int32
	var ay, bI, l, z, V, bJ, az, A, aA, B, aB, bK, bL, bM, W, bN int32
	var bO, bP, X, bQ, bR, h, i, j, k, bS, bT, bU, bV, bW, bX, C int32
	var bY, bZ, b0 int32
	r = 0
	aC = m.G1
	if aC == 2 {
		goto h
	}
	c = l0
	Y = r
	Z = r
	e = r
i:
	aL = m.G1
	if aL == 2 {
		goto j
	}
	f = r
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	t = Y
	d = Z
m:
	a2 = m.G1
	aj = 0
	if base.B2i32(a2 == aj)|base.B2i32(f == aj) != 0 {
		goto n
	}
o:
	a4 = m.G1
	if a4 == 0 {
		goto p
	}
	u = t
q:
	a6 = m.G1
	if base.B2i32(a6 == 0)|base.B2i32(f == 1) != 0 {
		goto r
	}
s:
	a8 = m.G1
	if a8 == 0 {
		goto t
	}
	v = u
u:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(f == 2) != 0 {
		goto v
	}
w:
	bc = m.G1
	if bc == 0 {
		goto x
	}
	o = v
y:
	bd = m.G1
	if o != 0 {
		goto z
	}
	al = 1
A:
	if al != 0 {
		goto B
	}
	an = o
C:
	bl = m.G1
	if bl == 0 {
		goto D
	}
	x = an
E:
	bt = m.G1
	if base.B2i32(bt == 0)|base.B2i32(f == 5) != 0 {
		goto F
	}
G:
	O = x
d:
	bv = m.G1
	if bv == 0 {
		goto H
	}
	T = O
I:
	bC = m.G1
	if bC == 0 {
		goto J
	}
	az = c
	A = T
	aA = e
K:
	B = az
	aB = aA
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = m.G1
	if bK == 0 {
		goto M
	}
	W = aB
N:
	bN = m.G1
	if base.B2i32(bN == 0)|base.B2i32(f == 6) != 0 {
		goto O
	}
P:
	bP = m.G1
	if bP == 0 {
		goto Q
	}
c:
	bR = m.G1
	if bR == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
h:
	aD = m.G2
	aE = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aF - 16
	aG = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	aI = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	c = aH
	Y = aI
	Z = aJ
	e = aK
	goto i
a:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = k
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	C = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = j
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 16
	m.StepsLeft = b
	return
j:
	aM = m.G2
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aO - 4
	aP = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	f = aR
	goto k
l:
	aT = m.G0
	aa = 16
	g = aT - aa
	m.G0 = g
	D = 0
	aU = m.G0
	E = aU - aa
	m.G0 = E
	ab = *(*int32)(unsafe.Add(a, _consts[14]))
	if ab == D {
		goto T
	}
	n = ab
U:
	ae = n + 156
	if n != 0 {
		goto V
	}
W:
	G = ae
	H = n
e:
	m.StepsLeft = b - 1
	aX = Fn5594(m, H)
	a = m.M
	b = m.StepsLeft
	I = G
	af = aX
X:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if ag != 0 {
		goto Y
	}
	ah = 0
Z:
	ai = 0
	*(*uint16)(unsafe.Add(a, uint32(g)+9)) = uint16(ai)
	*(*uint8)(unsafe.Add(a, uint32(g)+11)) = uint8(ai)
	a0 = ah & 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(a0)
	m.G0 = E + 16
	a1 = *(*int32)(unsafe.Add(a, uint32(c+260)))
	t = a1
	d = g
	goto m
aa:
	aY = *(*int32)(unsafe.Add(a, uint32(n+328)))
	I = ae
	af = aY
	goto X
T:
	m.StepsLeft = b - 1
	F = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = F
	ac = 156
	if F == 0 {
		G = ac
		H = D
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(F+28)))
	if ad == 0 {
		G = ac
		H = D
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	n = aV
	goto U
V:
	aW = *(*int32)(unsafe.Add(a, _consts[15]))
	if aW == 0 {
		goto aa
	}
	goto W
Y:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(ag+8))))
	ah = aZ
	goto Z
n:
	m.StepsLeft = b - 1
	Fn5683(m, d, t)
	a = m.M
	b = m.StepsLeft
	a3 = m.G1
	if a3 == 1 {
		h = c
		i = t
		j = e
		k = 0
		goto a
	}
	goto o
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(c+256)))
	u = a5
	goto q
r:
	m.StepsLeft = b - 1
	Fn5683(m, d, u)
	a = m.M
	b = m.StepsLeft
	ak = 1
	a7 = m.G1
	if a7 == ak {
		h = c
		i = u
		j = e
		k = ak
		goto a
	}
	goto s
t:
	a9 = *(*int32)(unsafe.Add(a, uint32(c+80)))
	v = a9
	goto u
v:
	m.StepsLeft = b - 1
	Fn5683(m, d, v)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		h = c
		i = v
		j = e
		k = 2
		goto a
	}
	goto w
x:
	o = 1
	goto y
z:
	al = bd
	goto A
B:
	be = m.G1
	if base.B2i32(be == 0)|base.B2i32(f == 3) != 0 {
		goto ab
	}
ac:
	bg = m.G1
	if bg == 0 {
		goto ad
	}
	p = o
ae:
	bi = m.G1
	if base.B2i32(bi == 0)|base.B2i32(f == 4) != 0 {
		goto af
	}
ag:
	bk = m.G1
	if bk == 0 {
		O = p
		goto d
	}
	an = p
	goto C
ab:
	m.StepsLeft = b - 1
	Fn8313(m, d, c)
	a = m.M
	b = m.StepsLeft
	bf = m.G1
	if bf == 1 {
		h = c
		i = o
		j = e
		k = 3
		goto a
	}
	goto ac
ad:
	bh = *(*int32)(unsafe.Add(a, uint32(c+120)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bh
	p = d + 12
	goto ae
af:
	am = 1
	m.StepsLeft = b - 1
	Fn5693(m, am, p)
	a = m.M
	b = m.StepsLeft
	bj = m.G1
	if bj == am {
		h = c
		i = p
		j = e
		k = 4
		goto a
	}
	goto ag
D:
	J = 0
	bm = m.G0
	K = bm - 16
	m.G0 = K
	ao = *(*int32)(unsafe.Add(a, _consts[14]))
	if ao == J {
		goto ah
	}
	w = ao
ai:
	if w != 0 {
		goto aj
	}
ak:
	N = w
f:
	m.StepsLeft = b - 1
	bp = Fn5594(m, N)
	a = m.M
	b = m.StepsLeft
	aq = bp
al:
	ar = 16
	as = int32(*(*uint8)(unsafe.Add(a, uint32(aq+ar))))
	m.G0 = K + ar
	br = base.B2i32(int32(uint32(as)>>7) == 0)
	if int32(uint32(as)>>7) == 0 {
		O = br
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c+120)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bs
	x = d + 12
	goto E
am:
	bq = *(*int32)(unsafe.Add(a, uint32(w+328)))
	aq = bq
	goto al
ah:
	m.StepsLeft = b - 1
	L = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = L
	if L == 0 {
		N = J
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(L+28)))
	if ap == 0 {
		N = J
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ap+12)))
	w = bn
	goto ai
aj:
	bo = *(*int32)(unsafe.Add(a, _consts[15]))
	if bo == 0 {
		goto am
	}
	goto ak
F:
	at = 1
	m.StepsLeft = b - 1
	Fn5693(m, at, x)
	a = m.M
	b = m.StepsLeft
	bu = m.G1
	if bu == at {
		h = c
		i = x
		j = e
		k = 5
		goto a
	}
	goto G
H:
	P = 0
	bw = m.G0
	Q = bw - 16
	m.G0 = Q
	au = *(*int32)(unsafe.Add(a, _consts[14]))
	if au == P {
		goto an
	}
	y = au
ao:
	if y != 0 {
		goto ap
	}
aq:
	S = y
g:
	m.StepsLeft = b - 1
	bz = Fn5594(m, S)
	a = m.M
	b = m.StepsLeft
	aw = bz
ar:
	ax = 16
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(aw+ax))))
	m.G0 = Q + ax
	T = int32(uint32(bB) >> 7)
	goto I
as:
	bA = *(*int32)(unsafe.Add(a, uint32(y+328)))
	aw = bA
	goto ar
an:
	m.StepsLeft = b - 1
	R = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = R
	if R == 0 {
		S = P
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(R+28)))
	if av == 0 {
		S = P
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(av+12)))
	y = bx
	goto ao
ap:
	by = *(*int32)(unsafe.Add(a, _consts[15]))
	if by == 0 {
		goto as
	}
	goto aq
J:
	if T == 0 {
		goto at
	}
au:
	z = c + 108
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	bJ = base.B2i32(V == z)
	if V == z {
		goto c
	}
	az = V
	A = z
	aA = bJ
	goto K
at:
	q = 0
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	bD = *(*int32)(unsafe.Add(a, _consts[14]))
	if bD == q {
		goto av
	}
aw:
	bF = *(*int32)(unsafe.Add(a, uint32(U+584)))
	if bF != 0 {
		l = q
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, _consts[60]))
	if bG != 0 {
		l = q
		goto b
	}
	bH = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if bH&1 != 0 {
		l = q
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(U+32)))
	if ay == 0 {
		l = 1
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ay+332)))
	l = base.B2i32(bI == 0)
b:
	if l == 0 {
		goto c
	}
	goto au
av:
	bE = *(*int32)(unsafe.Add(a, uint32(U+24)))
	if bE != 1 {
		l = q
		goto b
	}
	goto aw
M:
	bL = *(*int32)(unsafe.Add(a, uint32(B-8)))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	W = bM
	goto N
O:
	m.StepsLeft = b - 1
	Fn5683(m, d, W)
	a = m.M
	b = m.StepsLeft
	bO = m.G1
	if bO == 1 {
		h = B
		i = A
		j = W
		k = 6
		goto a
	}
	goto P
Q:
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	bQ = base.B2i32(A != X)
	if A != X {
		B = X
		aB = bQ
		goto L
	}
	goto c
R:
	m.G0 = d + 16
	goto S
}
func Fn8511(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, Y, Z, aa, ab, ac, f, ad, ae, af, ag, ah, ai, d, e, N int32
	var O, o, p, aj, ak, al, am, an, ao, ap, g, aq, ar, P, c, h int32
	var as, at, Q, R, H, z, A, au, B, I, J, av, S, aw, ax, T int32
	var ay, U, az, K, V, aA, aB, W, aC, L, i, j, k, aD, aE, X int32
	var aF, q, aG, r, aH, aI, aJ, C, aK, aL, aM, s, D, E, F, G int32
	var aN, aO, aP, t, u, v, w, x, y, aQ, aR, aS, aT, aU, aV, l int32
	var aW, aX, aY int32
	n = 0
	Y = m.G1
	if Y == 2 {
		goto c
	}
	d = l0
	e = l1
	N = n
	O = n
	o = n
	p = n
d:
	aj = m.G1
	if aj == 2 {
		goto e
	}
	g = n
f:
	aq = m.G1
	if aq == 0 {
		goto g
	}
	c = N
	h = O
h:
	as = m.G1
	if as == 0 {
		goto i
	}
	H = h
	z = o
	A = p
j:
	au = m.G1
	if au == 0 {
		goto k
	}
	J = H
l:
	av = m.G1
	S = 0
	if base.B2i32(av == S)|base.B2i32(g == S) != 0 {
		goto m
	}
n:
	ax = m.G1
	if ax == 0 {
		goto o
	}
	T = J
p:
	ay = m.G1
	if ay == 0 {
		goto q
	}
	L = d
	i = T
	j = z
	k = A
r:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(g == 1) != 0 {
		goto s
	}
	q = L
t:
	aG = m.G1
	if aG == 0 {
		goto u
	}
	r = e
v:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(g == 2) != 0 {
		goto w
	}
	C = q
x:
	aK = m.G1
	if base.B2i32(aK == 0)|base.B2i32(g == 3) != 0 {
		goto y
	}
z:
	aM = m.G1
	if aM == 0 {
		goto A
	}
	s = C
	D = r
	E = i
	F = j
	G = k
b:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(g == 4) != 0 {
		goto B
	}
C:
	aP = m.G1
	if aP == 0 {
		goto D
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Z = m.G2
	aa = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab - 24
	ac = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = ad
	e = ai
	N = ae
	O = af
	o = ag
	p = ah
	goto d
a:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = y
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = x
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 24
	m.StepsLeft = b
	return 0
e:
	ak = m.G2
	al = m.G2
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = am - 4
	an = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	g = ap
	goto f
g:
	ar = m.G0
	P = ar - 32
	m.G0 = P
	c = P
	h = base.B2i32(d == 0)
	goto h
i:
	if h != 0 {
		s = d
		D = e
		E = h
		F = o
		G = p
		goto b
	}
	if d&3 != 0 {
		s = d
		D = e
		E = h
		F = o
		G = p
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if at&31 != 12 {
		s = d
		D = e
		E = h
		F = o
		G = p
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+16)))
	R = Q & -2
	H = R
	z = Q
	A = R
	goto j
k:
	B = H
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == 27856576 {
		T = B
		goto p
	}
	I = *(*int32)(unsafe.Add(a, uint32(B+52)))
	if I != 0 {
		B = I
		goto E
	}
	J = I
	goto l
m:
	m.StepsLeft = b - 1
	Fn5088(m, A, 27856576)
	a = m.M
	b = m.StepsLeft
	aw = m.G1
	if aw == 1 {
		t = d
		u = e
		v = J
		w = z
		x = A
		y = 0
		goto a
	}
	goto n
o:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	U = d + 20
	if z&1 == 0 {
		goto F
	}
	K = U
G:
	V = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = V
	aA = *(*int32)(unsafe.Add(a, uint32(K)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+20)))
	W = K + 4
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 6
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	L = W
	i = V
	j = aB
	k = aC
	goto r
F:
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	K = az
	goto G
s:
	m.StepsLeft = b - 1
	aE = Fn3978(m, 2, c)
	a = m.M
	b = m.StepsLeft
	X = 1
	aF = m.G1
	if aF == X {
		t = L
		u = e
		v = i
		w = j
		x = k
		y = X
		goto a
	}
	q = aE
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = q
	r = c + 16
	goto v
w:
	m.StepsLeft = b - 1
	aI = Fn8340(m, i, q, 0)
	a = m.M
	b = m.StepsLeft
	aJ = m.G1
	if aJ == 1 {
		t = q
		u = r
		v = i
		w = j
		x = k
		y = 2
		goto a
	}
	C = aI
	goto x
y:
	m.StepsLeft = b - 1
	Fn8335(m, r, C, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		t = C
		u = r
		v = i
		w = j
		x = k
		y = 3
		goto a
	}
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 28
	m.G0 = c + 32
	m.StepsLeft = b
	return 2
B:
	m.StepsLeft = b - 1
	Fn5089(m, s, 25264182)
	a = m.M
	b = m.StepsLeft
	aO = m.G1
	if aO == 1 {
		t = s
		u = D
		v = E
		w = F
		x = G
		y = 4
		goto a
	}
	goto C
D:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8551(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, aP, aQ, aR, aS, aT, n, aU, aV, aW, aX, aY, aZ, g, h, aj int32
	var ak, K, al, a0, a1, a2, a3, a4, a5, a6, o, a7, a8, L, a9, am int32
	var an, q, c, ao, i, N, ba, d, ap, bb, aq, A, bc, ar, r, bd int32
	var be, bf, bg, bh, j, bi, bj, bk, bl, bm, bn, bo, O, s, P, as int32
	var at, B, C, bp, bq, br, bs, bt, bu, bv, D, bw, bx, au, E, F int32
	var by, bz, G, bA, av, aw, bB, bC, t, bD, ax, H, bE, ay, bF, az int32
	var bG, k, bH, aA, bI, aB, Q, R, bJ, bK, bL, S, bM, T, U, V int32
	var W, X, bN, bO, bP, bQ, bR, bS, l, bT, bU, bV, aC, bW, aD, e int32
	var bX, bY, aE, bZ, b0, b1, I, b2, b3, b4, Y, b5, aF, aG, aH, Z int32
	var aa, J, b6, b7, b8, ab, b9, ac, ca, ad, aI, cb, aJ, cc, ae, af int32
	var aK, ag, aL, cd, aM, ce, ah, ai, cf, cg, ch, aN, aO, ci, u, v int32
	var w, x, y, z, cj, ck, cl, cm, cn, co, p, cp, cq, cr int32
	_ = bY
	f = 0
	aP = m.G1
	if aP == 2 {
		goto e
	}
	g = l0
	h = l1
	aj = f
	ak = f
	K = f
	al = f
f:
	a0 = m.G1
	if a0 == 2 {
		goto g
	}
	o = f
h:
	a7 = m.G1
	if a7 == 0 {
		goto i
	}
	q = aj
	c = ak
	ao = f
	i = al
	N = f
j:
	ba = m.G1
	if ba == 0 {
		goto k
	}
	d = K
	ap = N
l:
	bb = m.G1
	if bb == 0 {
		goto m
	}
	A = q
n:
	bc = m.G1
	ar = 0
	if base.B2i32(bc == ar)|base.B2i32(o == ar) != 0 {
		goto o
	}
	aD = A
p:
	e = aD
q:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(o == 1) != 0 {
		goto r
	}
s:
	b0 = m.G1
	if b0 == 0 {
		goto t
	}
	I = g
u:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(o == 2) != 0 {
		goto v
	}
w:
	b4 = m.G1
	if b4 == 0 {
		goto x
	}
	Z = I
	aa = h
	J = c
y:
	b6 = m.G1
	if base.B2i32(b6 == 0)|base.B2i32(o == 3) != 0 {
		goto z
	}
	ab = J
A:
	b9 = m.G1
	if b9 == 0 {
		goto B
	}
	ae = Z
	af = aa
	aK = e
	ag = ab
	aL = d
C:
	cd = m.G1
	if cd == 0 {
		goto D
	}
	ah = ae
	ai = aK
E:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(o == 4) != 0 {
		goto F
	}
G:
	ch = m.G1
	if ch != 0 {
		goto H
	}
	aN = 1
I:
	aO = aN
J:
	ci = m.G1
	if ci == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 24
	aT = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	aV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+20))
	g = aU
	h = aV
	aj = aW
	ak = aX
	K = aZ
	al = aY
	goto f
a:
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = z
	cl = m.G2
	cm = m.G2
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cn + 4
	co = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(p))) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = y
	cp = m.G2
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cr + 24
	m.StepsLeft = b
	return 0
g:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	o = a6
	goto h
i:
	a8 = m.G0
	L = a8 - 16
	m.G0 = L
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	am = a9 + 31
	an = int32(uint32(am) >> 5)
	q = L
	c = an
	ao = am
	i = L
	N = base.B2i32(an == 0)
	goto j
k:
	if N != 0 {
		ae = g
		af = h
		aK = q
		ag = c
		aL = K
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	d = c << 2
	ap = base.B2i32(8191 < uint32(ao))
	goto l
m:
	if ap != 0 {
		A = i + 12
		goto n
	}
	aq = q - (d+15)&1073741808
	m.G0 = aq
	e = aq
	goto q
o:
	r = 0
	bd = m.G1
	if bd == 2 {
		goto L
	}
	O = A
	s = d
	P = 1
	as = r
	at = r
	B = r
	C = r
M:
	bp = m.G1
	if bp == 2 {
		goto N
	}
	D = r
O:
	bw = m.G1
	if bw == 0 {
		goto P
	}
	E = as
	F = at
Q:
	by = m.G1
	if by == 0 {
		goto R
	}
	G = O
S:
	bA = m.G1
	av = 0
	if base.B2i32(bA == av)|base.B2i32(D == av) != 0 {
		goto T
	}
U:
	bC = m.G1
	if bC == 0 {
		goto V
	}
	t = G
W:
	bD = m.G1
	if bD == 0 {
		goto X
	}
	H = E
Y:
	bE = m.G1
	if base.B2i32(bE == 0)|base.B2i32(D == 1) != 0 {
		goto Z
	}
	k = H
aa:
	bH = m.G1
	if bH == 0 {
		goto ab
	}
	Q = B
	R = C
ac:
	bJ = m.G1
	if base.B2i32(bJ == 0)|base.B2i32(D == 2) != 0 {
		goto ad
	}
	S = t
ae:
	bM = m.G1
	if bM == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	bW = m.G1
	if bW == 1 {
		u = g
		v = h
		w = A
		x = c
		y = d
		z = 0
		goto a
	}
	aD = aC
	goto p
L:
	be = m.G2
	bf = m.G2
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(be))) = bg - 28
	bh = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(bh)))
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	bj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bk = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+24))
	bo = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = bi
	s = bo
	P = bj
	as = bk
	at = bl
	B = bm
	C = bn
	goto M
b:
	bN = m.G2
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = X
	bP = m.G2
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = bR + 4
	bS = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = W
	bT = m.G2
	bU = m.G2
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bV + 28
	aC = 0
	goto c
N:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	D = bv
	goto O
P:
	bx = m.G0
	au = bx - 16
	m.G0 = au
	E = base.B2i32(0 <= s)
	F = au
	goto Q
R:
	if E != 0 {
		t = O
		goto W
	}
	bz = *(*int32)(unsafe.Add(a, _consts[7]))
	G = bz
	goto S
T:
	aw = 0
	m.StepsLeft = b - 1
	Fn5048(m, G, 25356811, aw)
	a = m.M
	b = m.StepsLeft
	bB = m.G1
	if bB == 1 {
		T = G
		U = E
		V = B
		W = C
		X = aw
		goto b
	}
	goto U
V:
	base.Wasm_trap_unreachable()
	for {
	}
X:
	m.StepsLeft = b - 1
	ax = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ax
	H = ax
	goto Y
Z:
	ay = 0
	m.StepsLeft = b - 1
	bF = Fn5610(m, H, ay, 32794, 1610612736, ay, 16)
	a = m.M
	b = m.StepsLeft
	az = 1
	bG = m.G1
	if bG == az {
		T = t
		U = H
		V = B
		W = C
		X = az
		goto b
	}
	k = bF
	goto aa
ab:
	m.StepsLeft = b - 1
	Fn5620(m, k)
	a = m.M
	b = m.StepsLeft
	aA = k + 12
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(bI)
	aB = k + 4
	*(*int64)(unsafe.Add(a, uint32(aB))) = 0
	*(*int32)(unsafe.Add(a, uint32(t))) = k
	Q = aA
	R = aB
	goto ac
ad:
	m.StepsLeft = b - 1
	bK = Fn5787(m, s)
	a = m.M
	b = m.StepsLeft
	bL = m.G1
	if bL == 1 {
		T = t
		U = k
		V = Q
		W = R
		X = 2
		goto b
	}
	S = bK
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = s
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	*(*uint8)(unsafe.Add(a, uint32(Q))) = uint8(P)
	m.G0 = F + 16
	aC = S
	goto c
r:
	m.StepsLeft = b - 1
	bY = Fn8515(m, e, d, c)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bZ = m.G1
	if bZ == aE {
		u = g
		v = h
		w = e
		x = c
		y = d
		z = aE
		goto a
	}
	goto s
t:
	b1 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	I = b1
	goto u
v:
	m.StepsLeft = b - 1
	m.T0[I].(func(*base.Module, int32, int32, int32))(m, h, e, c)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		u = I
		v = h
		w = e
		x = c
		y = d
		z = 2
		goto a
	}
	goto w
x:
	Y = e + c<<2
	b5 = *(*int32)(unsafe.Add(a, uint32(Y-4)))
	aF = base.B2i32(1 < uint32(b5))
	if aF == 0 {
		goto ag
	}
	aH = c
ah:
	Z = Y
	aa = aF
	J = aH
	goto y
ag:
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG
	aH = c + aG
	goto ah
z:
	m.StepsLeft = b - 1
	b7 = Fn4212(m, e, J, 4, 0, 66)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		u = Z
		v = aa
		w = e
		x = J
		y = d
		z = 3
		goto a
	}
	ab = b7
	goto A
B:
	if d != 0 {
		goto ai
	}
aj:
	ac = i + 12
	ca = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ca == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(ac))) = aI
	if ad == aI {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ad+8)))
	aJ = ad + 4
	cc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = 0
	m.StepsLeft = b - 1
	Fn5812(m, cc, cb)
	a = m.M
	b = m.StepsLeft
d:
	aO = ab
	goto J
ai:
	base.MemoryFill(m, e, int32(0), d)
	goto aj
D:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	aM = 8
	ce = *(*int32)(unsafe.Add(a, uint32(ae+aM)))
	ah = ce
	ai = i + aM
	goto E
F:
	m.StepsLeft = b - 1
	m.T0[ah].(func(*base.Module, int32, int32, int32))(m, af, ai, 0)
	a = m.M
	b = m.StepsLeft
	cg = m.G1
	if cg == 1 {
		u = ah
		v = af
		w = ai
		x = ag
		y = aL
		z = 4
		goto a
	}
	goto G
H:
	aN = ag
	goto I
K:
	m.G0 = i + 16
	m.StepsLeft = b
	return aO
}
func Fn8671(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, aT, aU, aV, aW, aX, j, aY, aZ, a0, a1, a2, a3, h, u, am int32
	var an, ao, ap, a4, a5, a6, a7, a8, a9, ba, k, bb, bc, aq, ar, D int32
	var R, i, bd, S, be, E, T, bf, as, bg, bh, g, bi, at, c, U int32
	var bj, bk, au, av, aw, F, bl, ax, bm, bn, bo, bp, bq, V, br, bs int32
	var bt, l, v, ay, bu, bv, bw, bx, by, bz, bA, G, bB, az, bC, H int32
	var aA, bD, aB, bE, bF, W, bG, d, bH, I, bI, bJ, bK, bL, aC, bM int32
	var X, bN, n, bO, bP, bQ, aD, bR, Y, Z, aa, bS, bT, bU, bV, bW int32
	var bX, ab, bY, bZ, b0, J, aE, b1, ac, b2, o, K, b3, L, b4, aF int32
	var b5, b6, aG, w, ad, b7, aH, e, aI, b8, b9, ca, aJ, cb, cc, cd int32
	var ce, cf, ae, cg, ch, ci, p, x, aK, cj, ck, cl, cm, cn, co, cp int32
	var N, cq, aL, cr, O, aM, cs, aN, ct, cu, af, cv, f, cw, P, cx int32
	var cy, cz, cA, aO, cB, ag, cC, q, cD, cE, cF, aP, cG, ah, ai, aj int32
	var cH, cI, cJ, cK, cL, cM, ak, cN, cO, cP, Q, cQ, al, cR, r, cS int32
	var cT, aQ, cU, cV, aR, aS, cW, cX, y, z, A, B, C, cY, cZ, c0 int32
	var c1, c2, c3, s, c4, c5, c6 int32
	t = 0
	aT = m.G1
	if aT == 2 {
		goto k
	}
	h = l0
	u = l1
	am = t
	an = t
	ao = t
	ap = t
l:
	a4 = m.G1
	if a4 == 2 {
		goto m
	}
	k = t
n:
	bb = m.G1
	if bb == 0 {
		goto o
	}
	D = am
	R = an
	i = ap
p:
	bd = m.G1
	if bd == 0 {
		goto q
	}
	E = R
	T = ao
r:
	bf = m.G1
	as = 0
	if base.B2i32(bf == as)|base.B2i32(k == as) != 0 {
		goto s
	}
	g = E
t:
	bi = m.G1
	if bi == 0 {
		goto u
	}
	c = D
	U = T
v:
	bj = m.G1
	if bj|U == 0 {
		goto w
	}
	F = U
x:
	bl = m.G1
	if base.B2i32(bl == 0)|base.B2i32(k == 1) != 0 {
		goto y
	}
	ac = c
z:
	b2 = m.G1
	if b2 == 0 {
		w = ac
		ad = F
		goto A
	}
	o = ac
	K = F
d:
	b3 = m.G1
	if b3 == 0 {
		goto B
	}
	L = K
C:
	b4 = m.G1
	if base.B2i32(b4 == 0)|base.B2i32(k == 2) != 0 {
		goto D
	}
	aG = o
E:
	w = aG
	ad = L
A:
	b7 = m.G1
	if b7 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	e = aH
	aI = aH & 1
G:
	b8 = m.G1
	if aI|b8 == 0 {
		goto H
	}
I:
	ca = m.G1
	if base.B2i32(ca == 0)|base.B2i32(k == 3) != 0 {
		goto J
	}
	al = e
K:
	cR = m.G1
	if cR == 0 {
		aS = al
		goto L
	}
	r = al
e:
	cS = m.G1
	if cS == 0 {
		goto M
	}
N:
	cT = m.G1
	if base.B2i32(cT == 0)|base.B2i32(k == 4) != 0 {
		goto O
	}
	aR = r
P:
	aS = aR
L:
	cW = m.G1
	if cW == 0 {
		goto Q
	}
f:
	cX = m.G1
	if cX == 0 {
		goto R
	}
S:
	m.StepsLeft = b
	return
k:
	aU = m.G2
	aV = m.G2
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aU))) = aW - 24
	aX = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	a3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	h = aY
	u = a3
	am = aZ
	an = a0
	ao = a1
	ap = a2
	goto l
a:
	cY = m.G2
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = C
	c0 = m.G2
	c1 = m.G2
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c2 + 4
	c3 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(s))) = y
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = i
	c4 = m.G2
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c6 + 24
	m.StepsLeft = b
	return
m:
	a5 = m.G2
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = a7 - 4
	a8 = m.G2
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	k = ba
	goto n
o:
	bc = m.G0
	aq = bc - 32
	m.G0 = aq
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	D = ar
	R = base.B2i32(ar == 3)
	i = aq
	goto p
q:
	if R != 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	be = base.B2i32(S == 3)
	if S == 3 {
		goto f
	}
	E = S
	T = be
	goto r
s:
	m.StepsLeft = b - 1
	bg = Fn8627(m, D, E)
	a = m.M
	b = m.StepsLeft
	bh = m.G1
	if bh == 1 {
		y = h
		z = D
		A = E
		B = T
		C = 0
		goto a
	}
	g = bg
	goto t
u:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	c = at
	U = at & 1
	goto v
w:
	bk = base.B2i32(c == 0)
	if c == 0 {
		o = c
		K = bk
		goto d
	}
	au = c & 2
	if au != 0 {
		o = c
		K = au
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = base.B2i32(av&31 != 10)
	if av&31 != 10 {
		o = c
		K = aw
		goto d
	}
	F = aw
	goto x
y:
	ax = 0
	bm = m.G1
	if bm == 2 {
		goto T
	}
	l = c
	v = g
	ay = ax
U:
	bu = m.G1
	if bu == 2 {
		goto V
	}
	G = ax
W:
	bB = m.G1
	az = 1
	bC = m.G1
	if bC != 0 {
		goto X
	}
	H = base.B2i32(l&az == 0)
Y:
	if H != 0 {
		goto Z
	}
	aA = az
aa:
	if aA != 0 {
		goto ab
	}
	d = l
ac:
	bH = m.G1
	if bH != 0 {
		goto ad
	}
	I = base.B2i32(d == 0)
ae:
	bI = m.G1
	if bI == 0 {
		goto af
	}
ag:
	bK = m.G1
	if base.B2i32(bK == 0)|base.B2i32(G == 1) != 0 {
		goto ah
	}
	X = d
ai:
	bN = m.G1
	if bN == 0 {
		goto aj
	}
	n = X
g:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(G == 2) != 0 {
		goto ak
	}
	aD = n
al:
	bR = m.G1
	if bR == 0 {
		goto am
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aE = 1
	b1 = m.G1
	if b1 == aE {
		y = h
		z = c
		A = g
		B = F
		C = aE
		goto a
	}
	ac = J
	goto z
T:
	bn = m.G2
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bn))) = bp - 12
	bq = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = *(*int32)(unsafe.Add(a, uint32(V)))
	bs = *(*int32)(unsafe.Add(a, uint32(V)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(V)+4))
	l = br
	v = bt
	ay = bs
	goto U
h:
	bS = m.G2
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	*(*int32)(unsafe.Add(a, uint32(bT))) = aa
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW + 4
	bX = m.G2
	ab = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = Y
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = Z
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 12
	J = 0
	goto b
V:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	G = bA
	goto W
X:
	H = ay
	goto Y
Z:
	aA = bB
	goto aa
ab:
	bD = m.G1
	aB = 0
	if base.B2i32(bD == aB)|base.B2i32(G == aB) != 0 {
		goto an
	}
	W = l
ao:
	bG = m.G1
	if bG == 0 {
		goto ap
	}
	d = W
	goto ac
an:
	m.StepsLeft = b - 1
	bE = Fn7430(m, l, v, 3697)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		Y = l
		Z = H
		aa = 0
		goto h
	}
	W = bE
	goto ao
ap:
	J = W
	goto b
ad:
	I = H
	goto ae
af:
	if I != 0 {
		n = d
		goto g
	}
	if d&2 != 0 {
		n = d
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if bJ&31 != 10 {
		n = d
		goto g
	}
	goto ag
ah:
	m.StepsLeft = b - 1
	bL = Fn4272(m, d, v)
	a = m.M
	b = m.StepsLeft
	aC = 1
	bM = m.G1
	if bM == aC {
		Y = d
		Z = I
		aa = aC
		goto h
	}
	X = bL
	goto ai
aj:
	J = X
	goto b
ak:
	m.StepsLeft = b - 1
	bP = Fn7463(m, n, v)
	a = m.M
	b = m.StepsLeft
	bQ = m.G1
	if bQ == 1 {
		Y = n
		Z = I
		aa = 2
		goto h
	}
	aD = bP
	goto al
am:
	J = aD
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	L = i + 16
	goto C
D:
	aF = 1
	m.StepsLeft = b - 1
	b5 = Fn10846(m, o, 3697, aF, L)
	a = m.M
	b = m.StepsLeft
	b6 = m.G1
	if b6 == aF {
		y = h
		z = o
		A = g
		B = L
		C = 2
		goto a
	}
	aG = b5
	goto E
F:
	e = h
	aI = w
	goto G
H:
	if e == 0 {
		r = e
		goto e
	}
	if e&2 != 0 {
		r = e
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b9&31 != 10 {
		r = e
		goto e
	}
	goto I
J:
	aJ = 0
	cb = m.G1
	if cb == 2 {
		goto aq
	}
	p = e
	x = g
	aK = aJ
ar:
	cj = m.G1
	if cj == 2 {
		goto as
	}
	N = aJ
at:
	cq = m.G1
	aL = 1
	cr = m.G1
	if cr != 0 {
		goto au
	}
	O = base.B2i32(p&aL == 0)
av:
	if O != 0 {
		goto aw
	}
	aM = aL
ax:
	if aM != 0 {
		goto ay
	}
	f = p
az:
	cw = m.G1
	if cw != 0 {
		goto aA
	}
	P = base.B2i32(f == 0)
aB:
	cx = m.G1
	if cx == 0 {
		goto aC
	}
aD:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(N == 1) != 0 {
		goto aE
	}
	ag = f
aF:
	cC = m.G1
	if cC == 0 {
		goto aG
	}
	q = ag
i:
	cD = m.G1
	if base.B2i32(cD == 0)|base.B2i32(N == 2) != 0 {
		goto aH
	}
	aP = q
aI:
	cG = m.G1
	if cG == 0 {
		goto aJ
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	cQ = m.G1
	if cQ == 1 {
		y = e
		z = w
		A = g
		B = ad
		C = 3
		goto a
	}
	al = Q
	goto K
aq:
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce - 12
	cf = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(cf)))
	cg = *(*int32)(unsafe.Add(a, uint32(ae)))
	ch = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	p = cg
	x = ci
	aK = ch
	goto ar
j:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = aj
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	ak = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = ah
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = ai
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 12
	Q = 0
	goto c
as:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 4
	cn = m.G2
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	N = cp
	goto at
au:
	O = aK
	goto av
aw:
	aM = cq
	goto ax
ay:
	cs = m.G1
	aN = 0
	if base.B2i32(cs == aN)|base.B2i32(N == aN) != 0 {
		goto aK
	}
	af = p
aL:
	cv = m.G1
	if cv == 0 {
		goto aM
	}
	f = af
	goto az
aK:
	m.StepsLeft = b - 1
	ct = Fn7430(m, p, x, 3697)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		ah = p
		ai = O
		aj = 0
		goto j
	}
	af = ct
	goto aL
aM:
	Q = af
	goto c
aA:
	P = O
	goto aB
aC:
	if P != 0 {
		q = f
		goto i
	}
	if f&2 != 0 {
		q = f
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if cy&31 != 10 {
		q = f
		goto i
	}
	goto aD
aE:
	m.StepsLeft = b - 1
	cA = Fn4272(m, f, x)
	a = m.M
	b = m.StepsLeft
	aO = 1
	cB = m.G1
	if cB == aO {
		ah = f
		ai = P
		aj = aO
		goto j
	}
	ag = cA
	goto aF
aG:
	Q = ag
	goto c
aH:
	m.StepsLeft = b - 1
	cE = Fn7463(m, q, x)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		ah = q
		ai = P
		aj = 2
		goto j
	}
	aP = cE
	goto aI
aJ:
	Q = aP
	goto c
M:
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	goto N
O:
	aQ = 1
	m.StepsLeft = b - 1
	cU = Fn10846(m, r, 3697, aQ, i)
	a = m.M
	b = m.StepsLeft
	cV = m.G1
	if cV == aQ {
		y = r
		z = w
		A = g
		B = ad
		C = 4
		goto a
	}
	aR = cU
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(u))) = aS
	goto f
R:
	m.G0 = i + 32
	goto S
}
func Fn8727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, X, Y, Z, aa, ab, d, ac, ad, ae, af, ag, ah, c, r, s int32
	var t, u, G, ai, aj, ak, al, am, an, ao, H, ap, aq, I, k, ar int32
	var J, K, e, v, w, as, L, at, au, l, av, aw, N, ax, ay, O int32
	var az, x, y, P, f, n, o, Q, aA, z, aB, A, aC, aD, B, C int32
	var R, S, aE, aF, h, aG, aH, aI, aJ, i, aK, D, aL, T, E, F int32
	var U, aM, j, aN, aO, p, aP, aQ, aR, aS, aT, aU, aV, g, aW, aX int32
	var aY int32
	var V, W int64
	q = 0
	X = m.G1
	if X == 2 {
		goto e
	}
	c = l0
	r = l1
	s = l2
	t = l4
	u = q
	G = q
f:
	ai = m.G1
	if ai == 2 {
		goto g
	}
	H = q
h:
	ap = m.G1
	if ap == 0 {
		goto i
	}
	e = r
	v = s
	w = G
j:
	as = m.G1
	L = 0
	if base.B2i32(as == L)|base.B2i32(H == L) != 0 {
		goto k
	}
	l = u
l:
	av = m.G1
	if av == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = m.G2
	Z = m.G2
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aa - 24
	ab = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+20))
	c = ac
	r = ad
	s = ae
	t = af
	u = ah
	G = ag
	goto f
n:
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	aS = m.G2
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + 4
	aV = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = u
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 24
	m.StepsLeft = b
	return 0
g:
	aj = m.G2
	ak = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = al - 4
	am = m.G2
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	H = ao
	goto h
i:
	aq = *(*int32)(unsafe.Add(a, uint32(c+16)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	I = c + 28
	k = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	ar = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	J = 1
	if k != 0 {
		goto o
	}
	K = J
p:
	e = k
	v = K
	w = I
	goto j
o:
	K = k << (uint(J) % 32)
	goto p
k:
	m.StepsLeft = b - 1
	at = Fn5711(m, v, 4)
	a = m.M
	b = m.StepsLeft
	au = m.G1
	if au == 1 {
		goto n
	}
	l = at
	goto l
m:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	N = aw & 8192
	if N != 0 {
		goto q
	}
	O = c + 36
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	x = O
	y = O + az<<2
r:
	if e <= 0 {
		goto c
	}
	P = 0
	if e != 1 {
		goto s
	}
	C = P
t:
	R = l + C<<3
	S = C << 2
	aE = *(*int32)(unsafe.Add(a, uint32(x+S)))
	*(*int32)(unsafe.Add(a, uint32(R))) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(S+y)))
	*(*int32)(unsafe.Add(a, uint32(R+4))) = aF
c:
	if t == 0 {
		goto d
	}
	if N != 0 {
		goto u
	}
v:
	i = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if i == 0 {
		goto d
	}
	aK = m.G0
	D = aK - 16
	m.G0 = D
	if i == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, _consts[6]))
	if aL != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn12704(m, i)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = D + 16
	*(*int64)(unsafe.Add(a, uint32(c+20))) = 0
d:
	m.StepsLeft = b
	return l
q:
	ax = *(*int32)(unsafe.Add(a, uint32(c+44)))
	ay = *(*int32)(unsafe.Add(a, uint32(c+48)))
	x = ax
	y = ay
	goto r
s:
	f = l
	n = x
	o = y
	Q = P
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	z = 4
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(f+z))) = aB
	A = 8
	aC = *(*int32)(unsafe.Add(a, uint32(n+z)))
	*(*int32)(unsafe.Add(a, uint32(f+A))) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(o+z)))
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aD
	B = Q + 2
	if e&2147483646 != B {
		f = f + 16
		n = n + A
		o = o + A
		Q = B
		goto x
	}
	if e&1 == 0 {
		goto c
	}
	C = B
	goto t
u:
	h = c + 36
	if h != 0 {
		goto y
	}
z:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(c+44))) = W
	*(*int64)(unsafe.Add(a, uint32(h))) = W
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ & -8193
	goto v
y:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < aG {
		goto A
	}
B:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(h))) = V
	goto z
A:
	aH = *(*int32)(unsafe.Add(a, uint32(c+44)))
	m.StepsLeft = b - 1
	Fn12704(m, aH)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(c+48)))
	m.StepsLeft = b - 1
	Fn12704(m, aI)
	a = m.M
	b = m.StepsLeft
	goto B
w:
	T = *(*int32)(unsafe.Add(a, _consts[14]))
	if T == 0 {
		goto C
	}
	j = T
D:
	if j == 0 {
		p = j
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, _consts[15]))
	if aN != 0 {
		p = j
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j+328)))
	m.StepsLeft = b - 1
	Fn5712(m, aO, i)
	a = m.M
	b = m.StepsLeft
	goto b
a:
	m.StepsLeft = b - 1
	aP = Fn5594(m, p)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5712(m, aP, i)
	a = m.M
	b = m.StepsLeft
	goto b
C:
	m.StepsLeft = b - 1
	E = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = E
	F = 0
	if E == F {
		p = F
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(E+28)))
	if U == 0 {
		p = F
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(U+12)))
	j = aM
	goto D
}
func Fn9082(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, ab, ac, ad, ae, af, g, ag, ah, ai, aj, ak, al, am, t, c int32
	var F, L, G, u, N, an, ao, ap, aq, ar, as, at, i, au, av, O int32
	var P, Q, aw, R, d, j, ax, v, ay, S, T, az, aA, k, aB, w int32
	var aC, x, y, aD, U, aE, H, z, aF, I, aG, V, W, aH, X, e int32
	var f, aI, A, aJ, aK, aL, B, aM, C, aN, D, E, aO, aP, Y, Z int32
	var aQ, J, aR, aS, K, aa, aT, aU, aV, aW, n, o, p, q, r, s int32
	var aX, aY, aZ, a0, a1, a2, h, a3, a4, a5 int32
	l = 0
	ab = m.G1
	if ab == 2 {
		goto c
	}
	t = l0
	c = l1
	F = l2
	L = l
	G = l
	u = l
	N = l
d:
	an = m.G1
	if an == 2 {
		goto e
	}
	i = l
f:
	au = m.G1
	if au == 0 {
		goto g
	}
	d = L
	j = N
h:
	ax = m.G1
	if ax == 0 {
		goto i
	}
	v = t
j:
	ay = m.G1
	S = 0
	if base.B2i32(ay == S)|base.B2i32(i == S) != 0 {
		goto k
	}
l:
	aA = m.G1
	if aA == 0 {
		goto b
	}
	k = v
m:
	aB = m.G1
	if aB != 0 {
		goto n
	}
	w = base.B2i32(uint32(d) <= uint32(c))
o:
	aC = m.G1
	if aC == 0 {
		goto p
	}
	x = w
	y = u
q:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(i == 1) != 0 {
		goto r
	}
s:
	H = x
	z = y
t:
	aF = m.G1
	if aF == 0 {
		goto u
	}
	e = c
	f = d
v:
	aI = m.G1
	if aI == 0 {
		goto w
	}
	A = k
x:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(i == 2) != 0 {
		goto y
	}
z:
	aL = m.G1
	if aL == 0 {
		goto b
	}
	B = A
A:
	aM = m.G1
	if aM != 0 {
		goto B
	}
	C = base.B2i32(uint32(f) <= uint32(e))
C:
	aN = m.G1
	if aN == 0 {
		goto D
	}
	D = B
	E = C
E:
	aO = m.G1
	if base.B2i32(aO == 0)|base.B2i32(i == 3) != 0 {
		goto F
	}
G:
	Y = D
	Z = E
H:
	aQ = m.G1
	if aQ == 0 {
		goto I
	}
	K = Y
	aa = e
J:
	aT = m.G1
	if base.B2i32(aT == 0)|base.B2i32(i == 4) != 0 {
		goto K
	}
L:
	aV = m.G1
	if aV == 0 {
		goto M
	}
b:
	aW = m.G1
	if aW == 0 {
		goto N
	}
O:
	m.StepsLeft = b
	return
c:
	ac = m.G2
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae - 28
	af = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+16))
	al = *(*int32)(unsafe.Add(a, uint32(g)+20))
	am = *(*int32)(unsafe.Add(a, uint32(g)+24))
	t = ag
	c = ah
	F = ai
	L = aj
	G = ak
	u = am
	N = al
	goto d
a:
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = s
	aZ = m.G2
	a0 = m.G2
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a1 + 4
	a2 = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = r
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 + 28
	m.StepsLeft = b
	return
e:
	ao = m.G2
	ap = m.G2
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = aq - 4
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	i = at
	goto f
g:
	av = m.G0
	O = av - 16
	m.G0 = O
	P = 58
	m.StepsLeft = b - 1
	Q = Fn12680(m, c, P)
	a = m.M
	b = m.StepsLeft
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if aw == P {
		goto P
	}
	R = 0
Q:
	d = R
	j = O
	goto h
P:
	R = Q
	goto Q
i:
	if d != 0 {
		k = t
		goto m
	}
	v = t + 20
	goto j
k:
	T = 0
	m.StepsLeft = b - 1
	Fn9083(m, 25241286, v, c, T)
	a = m.M
	b = m.StepsLeft
	az = m.G1
	if az == 1 {
		n = v
		o = c
		p = d
		q = G
		r = u
		s = T
		goto a
	}
	goto l
n:
	w = G
	goto o
p:
	if w != 0 {
		H = w
		z = u
		goto t
	}
	x = k + 20
	y = d - c
	goto q
r:
	m.StepsLeft = b - 1
	Fn9083(m, 25241286, x, c, y)
	a = m.M
	b = m.StepsLeft
	U = 1
	aE = m.G1
	if aE == U {
		n = k
		o = c
		p = d
		q = x
		r = y
		s = U
		goto a
	}
	goto s
u:
	I = d + 1
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aG == 0 {
		goto b
	}
	V = 58
	m.StepsLeft = b - 1
	W = Fn12680(m, I, V)
	a = m.M
	b = m.StepsLeft
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aH == V {
		goto R
	}
	X = 0
S:
	e = I
	f = X
	goto v
R:
	X = W
	goto S
w:
	if f != 0 {
		B = k
		goto A
	}
	A = k + 28
	goto x
y:
	m.StepsLeft = b - 1
	Fn9083(m, 25241338, A, e, 0)
	a = m.M
	b = m.StepsLeft
	aK = m.G1
	if aK == 1 {
		n = A
		o = e
		p = f
		q = H
		r = z
		s = 2
		goto a
	}
	goto z
B:
	C = H
	goto C
D:
	if C != 0 {
		Y = B
		Z = C
		goto H
	}
	D = B + 28
	E = f - e
	goto E
F:
	m.StepsLeft = b - 1
	Fn9083(m, 25241338, D, e, E)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		n = D
		o = e
		p = f
		q = E
		r = z
		s = 3
		goto a
	}
	goto G
I:
	J = f + 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aR == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	aS = *(*int32)(unsafe.Add(a, _consts[17]))
	K = aS
	aa = J
	goto J
K:
	m.StepsLeft = b - 1
	Fn5048(m, K, 25204869, j)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		n = K
		o = aa
		p = f
		q = Z
		r = z
		s = 4
		goto a
	}
	goto L
M:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	m.G0 = j + 16
	goto O
}
func Fn9229(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, aQ, aR, aS, aT, aU, l, aV, aW, aX, aY, aZ, n, L, af, ag int32
	var d, a0, a1, a2, a3, a4, a5, a6, f, a7, a8, N, ah, a9, O, ai int32
	var ba, bb, y, e, bc, bd, P, aj, be, ak, bf, bg, z, al, am, an int32
	var bh, ao, ap, o, A, bi, aq, B, bj, bk, bl, bm, bn, g, bo, bp int32
	var bq, br, bs, bt, C, Q, R, S, T, ar, bu, bv, bw, bx, by, bz int32
	var bA, as, bB, bC, U, bD, at, bE, bF, au, bG, bH, bI, bJ, bK, bL int32
	var bM, h, bN, bO, bP, av, bQ, V, bR, c, i, W, bS, aw, bT, bU int32
	var bV, bW, bX, bY, bZ, ax, b0, b1, b2, b3, b4, b5, b6, ay, b7, b8 int32
	var D, b9, az, ca, cb, X, cc, cd, ce, cf, cg, ch, aA, ci, cj, ck int32
	var cl, cm, aB, aC, cn, j, co, aD, p, E, cp, aE, Y, cq, aF, aG int32
	var cr, aH, aI, Z, F, q, cs, G, aa, ab, ct, cu, cv, aJ, cw, ac int32
	var cx, aK, cy, aL, ad, H, cz, cA, cB, cC, aM, ae, aN, aO, aP, cD int32
	var r, I, J, K, cE, cF, cG, s, t, u, v, w, cH, cI, cJ, cK int32
	var cL, cM, x, cN, cO, cP int32
	k = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	n = l0
	L = k
	af = k
	ag = k
	d = k
h:
	a0 = m.G1
	if a0 == 2 {
		goto i
	}
	f = k
j:
	a7 = m.G1
	if a7 == 0 {
		goto k
	}
	y = af
	e = ag
l:
	bc = m.G1
	if bc == 0 {
		goto m
	}
	o = L
	A = y
n:
	bi = m.G1
	aq = 0
	if base.B2i32(bi == aq)|base.B2i32(f == aq) != 0 {
		goto o
	}
	V = n
p:
	bR = m.G1
	if bR == 0 {
		ae = V
		aN = o
		aO = A
		aP = d
		goto q
	}
	c = V
	i = o
	W = A
r:
	bS = m.G1
	if base.B2i32(bS == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	j = W
t:
	co = m.G1
	if co == 0 {
		goto u
	}
	Z = i
	F = j
	q = d
v:
	cs = m.G1
	if cs == 0 {
		goto w
	}
	ab = Z
x:
	ct = m.G1
	if base.B2i32(ct == 0)|base.B2i32(f == 2) != 0 {
		goto y
	}
z:
	cv = m.G1
	if cv == 0 {
		goto A
	}
	aJ = ab
B:
	cw = m.G1
	if cw == 0 {
		goto C
	}
	ad = aJ
	H = F
D:
	cz = m.G1
	if base.B2i32(cz == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
F:
	cB = m.G1
	if cB == 0 {
		goto G
	}
	aM = c
H:
	ae = aM
	aN = ad
	aO = H
	aP = q
q:
	cD = m.G1
	if cD == 0 {
		goto I
	}
	r = ae
	I = aN
	J = aO
	K = aP
c:
	cE = m.G1
	if base.B2i32(cE == 0)|base.B2i32(f == 4) != 0 {
		goto J
	}
K:
	cG = m.G1
	if cG == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	aW = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	n = aV
	L = aZ
	af = aY
	ag = aW
	d = aX
	goto h
a:
	cH = m.G2
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = w
	cJ = m.G2
	cK = m.G2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cL + 4
	cM = m.G2
	x = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(x))) = s
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = v
	cN = m.G2
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cN))) = cP + 20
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
	N = 16
	ah = a8 - N
	m.G0 = ah
	a9 = m.G0
	O = a9 - N
	m.G0 = O
	m.StepsLeft = b - 1
	ai = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = ai
	ba = *(*int32)(unsafe.Add(a, uint32(ai+8)))
	m.StepsLeft = b - 1
	bb = Fn10793(m, ba)
	a = m.M
	b = m.StepsLeft
	m.G0 = O + N
	y = base.B2i32(bb != 0)
	e = ah
	goto l
m:
	if y != 0 {
		c = n
		i = L
		W = y
		goto r
	}
	bd = m.G0
	P = bd - 16
	m.G0 = P
	m.StepsLeft = b - 1
	aj = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = aj
	be = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	m.StepsLeft = b - 1
	ak = Fn10817(m, be)
	a = m.M
	b = m.StepsLeft
	if ak != 0 {
		goto M
	}
	z = 0
N:
	m.G0 = P + 16
	al = 0
	am = base.B2i32(z&1 == al)
	if am == al {
		goto O
	}
	m.StepsLeft = b - 1
	bh = Fn9966(m, z)
	a = m.M
	b = m.StepsLeft
	ao = am
	ap = bh
P:
	o = ap
	A = ao
	goto n
M:
	bf = *(*int32)(unsafe.Add(a, uint32(ak+8)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+32)))
	z = bg
	goto N
O:
	an = z << 8
	ao = an
	ap = an | 14
	goto P
o:
	B = 0
	bj = m.G1
	if bj == 2 {
		goto Q
	}
	C = n
	Q = o
	R = B
	S = B
	T = 4394
	ar = B
R:
	bu = m.G1
	if bu == 2 {
		goto S
	}
	as = B
T:
	bB = m.G1
	if bB == 0 {
		goto U
	}
	U = ar
V:
	bD = m.G1
	at = 0
	if base.B2i32(bD == at)|base.B2i32(as == at) != 0 {
		goto W
	}
	au = C
X:
	bG = m.G1
	if bG == 0 {
		goto Y
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bQ = m.G1
	if bQ == 1 {
		s = n
		t = o
		u = A
		v = d
		w = 0
		goto a
	}
	V = av
	goto p
Q:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 24
	bn = m.G2
	g = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	br = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(g)+20))
	C = bo
	Q = bp
	R = bq
	S = br
	T = bs
	ar = bt
	goto R
Z:
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL + 4
	bM = m.G2
	h = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = T
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = U
	bN = m.G2
	bO = m.G2
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = bP + 24
	av = 0
	goto d
S:
	bv = m.G2
	bw = m.G2
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bx - 4
	by = m.G2
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	as = bA
	goto T
U:
	m.StepsLeft = b - 1
	bC = Fn5259(m)
	a = m.M
	b = m.StepsLeft
	U = bC
	goto V
W:
	m.StepsLeft = b - 1
	bE = Fn4882(m, C, Q, R, S, T, U)
	a = m.M
	b = m.StepsLeft
	bF = m.G1
	if bF == 1 {
		goto Z
	}
	au = bE
	goto X
Y:
	av = au
	goto d
s:
	aw = 0
	bT = m.G1
	if bT == 2 {
		goto aa
	}
	ax = aw
ab:
	b0 = m.G1
	if b0 == 2 {
		goto ac
	}
	ay = aw
ad:
	b7 = m.G1
	if b7 == 0 {
		goto ae
	}
	D = ax
af:
	b9 = m.G1
	az = 0
	if base.B2i32(b9 == az)|base.B2i32(ay == az) != 0 {
		goto ag
	}
	X = D
ah:
	cc = m.G1
	if cc == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = 1
	cn = m.G1
	if cn == aC {
		s = c
		t = i
		u = W
		v = d
		w = aC
		goto a
	}
	j = aB
	goto t
aa:
	bU = m.G2
	bV = m.G2
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = bW - 4
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	ax = bZ
	goto ab
aj:
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(ce))) = 0
	cf = m.G2
	cg = m.G2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	aA = 4
	*(*int32)(unsafe.Add(a, uint32(cf))) = ch + aA
	ci = m.G2
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(cj))) = D
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm + aA
	aB = 0
	goto e
ac:
	b1 = m.G2
	b2 = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = b3 - 4
	b4 = m.G2
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	ay = b6
	goto ad
ae:
	b8 = *(*int32)(unsafe.Add(a, _consts[25]))
	D = b8
	goto af
ag:
	m.StepsLeft = b - 1
	ca = Fn5614(m, D, 8, 40)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		goto aj
	}
	X = ca
	goto ah
ai:
	*(*int64)(unsafe.Add(a, uint32(X+12))) = 2
	aB = X
	goto e
u:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	if c == 0 {
		goto f
	}
	if c&3 != 0 {
		goto f
	}
	p = c + 4
b:
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if E == 0 {
		goto ak
	}
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if cp&8220 != 0 {
		goto al
	}
	aF = E
am:
	aG = aF
an:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aG
	if c == 0 {
		r = c
		I = i
		J = j
		K = d
		goto c
	}
	if c&3 != 0 {
		r = c
		I = i
		J = j
		K = d
		goto c
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	if cr&31 != 12 {
		r = c
		I = i
		J = j
		K = d
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c+16)))
	aI = aH & -2
	Z = aI
	F = aI
	q = aH
	goto v
f:
	switch c {
	case 0:
		p = 28506500
		goto b
	default:
	case 2:
		goto ao
	case 6:
		goto ap
	}
	if c&1 != 0 {
		goto aq
	}
	aD = 28507996
ar:
	p = aD
	goto b
ap:
	p = 28506496
	goto b
ao:
	p = 28506492
	goto b
aq:
	aD = 28506428
	goto ar
ak:
	aG = 0
	goto an
al:
	aE = E
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(aE+20)))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if cq&8220 != 0 {
		aE = Y
		goto as
	}
	aF = Y
	goto am
w:
	G = Z
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if G == 27862460 {
		aJ = G
		goto B
	}
	aa = *(*int32)(unsafe.Add(a, uint32(G+52)))
	if aa != 0 {
		G = aa
		goto at
	}
	ab = aa
	goto x
y:
	m.StepsLeft = b - 1
	Fn5088(m, F, 27862460)
	a = m.M
	b = m.StepsLeft
	cu = m.G1
	if cu == 1 {
		s = c
		t = ab
		u = F
		v = q
		w = 2
		goto a
	}
	goto z
A:
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ac = c + 20
	if q&1 != 0 {
		goto au
	}
	cx = *(*int32)(unsafe.Add(a, uint32(ac)))
	aK = cx
av:
	cy = *(*int32)(unsafe.Add(a, uint32(aK+8)))
	if cy == 27862524 {
		goto aw
	}
	aL = 0
ax:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aL
	ad = ac
	H = e + 4
	goto D
au:
	aK = ac
	goto av
aw:
	aL = 6
	goto ax
E:
	m.StepsLeft = b - 1
	Fn9201(m, c, 4395, H)
	a = m.M
	b = m.StepsLeft
	cA = m.G1
	if cA == 1 {
		s = c
		t = ad
		u = H
		v = q
		w = 3
		goto a
	}
	goto F
G:
	cC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = cC
	goto H
I:
	m.G0 = e + 16
	m.StepsLeft = b
	return ae
J:
	m.StepsLeft = b - 1
	Fn5089(m, r, 25185224)
	a = m.M
	b = m.StepsLeft
	cF = m.G1
	if cF == 1 {
		s = r
		t = I
		u = J
		v = K
		w = 4
		goto a
	}
	goto K
L:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9278(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, P, Q, R, S, T, s, U, V, W, X, Y, Z, e, o, D int32
	var E, F, t, aa, ab, ac, ad, ae, af, ag, f, ah, ai, G, aj, ak int32
	var y, p, g, al, H, am, an, A, ao, ap, w, I, aq, ar, J, as int32
	var d, at, au, c, av, aw, ax, q, ay, az, z, aA, aB, aC, r, aD int32
	var aE, aF, aG, x, aH, aI, aJ, aK, aL, K, aM, B, L, N, C, O int32
	var aN, aO, aP, aQ, h, i, j, k, l, n, aR, aS, aT, aU, aV, aW int32
	var u, aX, aY, aZ int32
	_, _ = aE, aO
	v = 0
	P = m.G1
	if P == 2 {
		goto c
	}
	e = l0
	o = l1
	D = v
	E = v
	F = v
	t = v
d:
	aa = m.G1
	if aa == 2 {
		goto e
	}
	f = v
f:
	ah = m.G1
	if ah == 0 {
		goto g
	}
	y = D
	p = E
	g = F
h:
	al = m.G1
	H = 0
	if base.B2i32(al == H)|base.B2i32(f == H) != 0 {
		goto i
	}
	A = y
j:
	ao = m.G1
	ap = m.G1
	if ap != 0 {
		goto k
	}
	w = base.B2i32(A == 0)
l:
	if w != 0 {
		goto m
	}
	I = 1
n:
	if I != 0 {
		goto o
	}
	B = e
	L = o
	N = w
	C = g
	O = t
p:
	aN = m.G1
	if base.B2i32(aN == 0)|base.B2i32(f == 7) != 0 {
		goto q
	}
b:
	aQ = m.G1
	if aQ == 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = m.G2
	R = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = S - 24
	T = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	V = *(*int32)(unsafe.Add(a, uint32(s)+8))
	W = *(*int32)(unsafe.Add(a, uint32(s)+12))
	X = *(*int32)(unsafe.Add(a, uint32(s)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(s)+20))
	Z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = U
	o = Z
	D = V
	E = W
	F = X
	t = Y
	goto d
a:
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = n
	aT = m.G2
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = aV + 4
	aW = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = l
	aX = m.G2
	aY = m.G2
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aX))) = aZ + 24
	m.StepsLeft = b
	return 0
e:
	ab = m.G2
	ac = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ad - 4
	ae = m.G2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	f = ag
	goto f
g:
	ai = m.G0
	G = ai - 16
	m.G0 = G
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	ak = *(*int32)(unsafe.Add(a, _consts[62]))
	y = ak
	p = G
	g = aj
	goto h
i:
	m.StepsLeft = b - 1
	am = Fn7610(m, e, y)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		h = e
		i = o
		j = y
		k = g
		l = t
		n = 0
		goto a
	}
	A = am
	goto j
k:
	w = A
	goto l
m:
	I = ao
	goto n
o:
	aq = m.G1
	if base.B2i32(aq == 0)|base.B2i32(f == 1) != 0 {
		goto s
	}
	d = w
t:
	at = m.G1
	if at == 0 {
		goto u
	}
	c = o
v:
	av = m.G1
	if base.B2i32(av == 0)|base.B2i32(f == 2) != 0 {
		goto w
	}
	q = t
x:
	ay = m.G1
	if ay == 0 {
		goto y
	}
	z = e
z:
	aA = m.G1
	if base.B2i32(aA == 0)|base.B2i32(f == 3) != 0 {
		goto A
	}
B:
	aC = m.G1
	if aC == 0 {
		goto C
	}
	r = z
D:
	aD = m.G1
	if base.B2i32(aD == 0)|base.B2i32(f == 4) != 0 {
		goto E
	}
F:
	aG = m.G1
	if aG == 0 {
		goto G
	}
	x = g
H:
	aH = m.G1
	if base.B2i32(aH == 0)|base.B2i32(f == 5) != 0 {
		goto I
	}
J:
	aJ = m.G1
	if base.B2i32(aJ == 0)|base.B2i32(f == 6) != 0 {
		goto K
	}
	K = r
L:
	aM = m.G1
	if aM == 0 {
		goto b
	}
	B = K
	L = c
	N = d
	C = x
	O = q
	goto p
s:
	m.StepsLeft = b - 1
	ar = Fn5638(m, e)
	a = m.M
	b = m.StepsLeft
	J = 1
	as = m.G1
	if as == J {
		h = e
		i = o
		j = w
		k = g
		l = t
		n = J
		goto a
	}
	d = ar
	goto t
u:
	au = *(*int32)(unsafe.Add(a, uint32(o+8)))
	c = au
	goto v
w:
	m.StepsLeft = b - 1
	aw = Fn5986(m, c, d)
	a = m.M
	b = m.StepsLeft
	ax = m.G1
	if ax == 1 {
		h = e
		i = c
		j = d
		k = g
		l = t
		n = 2
		goto a
	}
	q = aw
	goto x
y:
	switch q {
	case 0:
		goto b
	default:
		r = e
		goto D
	case 6:
	}
	az = *(*int32)(unsafe.Add(a, _consts[7]))
	z = az
	goto z
A:
	m.StepsLeft = b - 1
	Fn5048(m, z, 25185768, 0)
	a = m.M
	b = m.StepsLeft
	aB = m.G1
	if aB == 1 {
		h = z
		i = c
		j = d
		k = g
		l = q
		n = 3
		goto a
	}
	goto B
C:
	base.Wasm_trap_unreachable()
	for {
	}
E:
	m.StepsLeft = b - 1
	aE = Fn6002(m, c, d, 6)
	a = m.M
	b = m.StepsLeft
	aF = m.G1
	if aF == 1 {
		h = r
		i = c
		j = d
		k = g
		l = q
		n = 4
		goto a
	}
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = g
	x = p + 4
	goto H
I:
	m.StepsLeft = b - 1
	Fn9201(m, r, 4399, x)
	a = m.M
	b = m.StepsLeft
	aI = m.G1
	if aI == 1 {
		h = r
		i = c
		j = d
		k = x
		l = q
		n = 5
		goto a
	}
	goto J
K:
	m.StepsLeft = b - 1
	aK = Fn6002(m, c, d, 0)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		h = r
		i = c
		j = d
		k = x
		l = q
		n = 6
		goto a
	}
	K = aK
	goto L
q:
	m.StepsLeft = b - 1
	aO = Fn9228(m, C, B)
	a = m.M
	b = m.StepsLeft
	aP = m.G1
	if aP == 1 {
		h = B
		i = L
		j = N
		k = C
		l = O
		n = 7
		goto a
	}
	goto b
r:
	m.G0 = p + 16
	m.StepsLeft = b
	return 0
}
func Fn9564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, bg, bh, bi, bj, bk, w, bl, bm, bn, bo, d, s, l, aw, bp int32
	var bq, br, bs, bt, bu, bv, f, bw, bx, ax, n, ay, by, bz, az, U int32
	var bA, bB, bC, bD, bE, V, bF, bG, bH, t, aA, aB, bI, bJ, bK, bL int32
	var bM, bN, bO, aC, bP, aD, bQ, x, y, bR, aE, W, bS, bT, g, bU int32
	var X, aF, bV, aG, aH, bW, bX, bY, bZ, b0, b1, Y, b2, b3, b4, aI int32
	var b5, aJ, aK, z, b6, b7, b8, aL, b9, o, ca, cb, A, cc, aM, u int32
	var B, cd, aN, Z, ce, aO, aP, C, cf, cg, ch, aQ, c, aa, ci, p int32
	var cj, ck, cl, cm, cn, q, co, cp, cq, cr, cs, ct, e, aR, aS, D int32
	var ab, E, cu, cv, cw, cx, cy, cz, cA, ac, cB, ad, cC, aT, aU, F int32
	var ae, cD, af, ag, ah, aV, cE, v, G, H, I, J, cF, aW, cG, cH int32
	var ai, cI, aj, ak, al, am, an, cJ, cK, aX, cL, aY, K, cM, aZ, a0 int32
	var a1, a2, a3, a4, cN, cO, cP, cQ, cR, cS, r, cT, cU, cV, a5, cW int32
	var L, cX, cY, cZ, c0, c1, c2, ao, c3, c4, c5, N, ap, O, c6, c7 int32
	var c8, c9, da, db, dc, aq, dd, a6, de, df, dg, a7, dh, di, a8, dj int32
	var dk, dl, dm, dn, do, ar, dp, dq, dr, a9, ds, ba, dt, bb, as, bc int32
	var bd, be, at, au, P, du, dv, Q, dw, dx, dy, R, dz, dA, dB, bf int32
	var av, dC, h, i, j, k, dD, dE, dF, dG, dH, dI, S, dJ, dK, dL int32
	_ = dg
	T = 0
	bg = m.G1
	if bg == 2 {
		goto l
	}
	d = l0
	s = l1
	l = l2
	aw = T
m:
	bp = m.G1
	if bp == 2 {
		goto n
	}
	f = T
o:
	bw = m.G1
	if bw != 0 {
		goto p
	}
	bx = m.G0
	ax = bx - 16
	m.G0 = ax
	n = ax
	ay = base.B2i32(l+1073741824 < 0)
q:
	by = m.G1
	if ay|by != 0 {
		goto r
	}
	aK = 1
	z = l<<(uint(aK)%32) | aK
s:
	b6 = m.G1
	if b6 == 0 {
		goto t
	}
u:
	b7 = m.G1
	if base.B2i32(b7 == 0)|base.B2i32(f == 1) != 0 {
		goto v
	}
	o = z
w:
	ca = m.G1
	if ca == 0 {
		goto x
	}
	A = s
y:
	cc = m.G1
	if cc == 0 {
		goto z
	}
	C = A
A:
	cf = m.G1
	if base.B2i32(cf == 0)|base.B2i32(f == 2) != 0 {
		goto B
	}
	aQ = d
C:
	c = aQ
	aa = C
D:
	ci = m.G1
	if base.B2i32(ci == 0)|base.B2i32(f == 3) != 0 {
		goto E
	}
	L = aa
F:
	cX = m.G1
	if base.B2i32(cX == 0)|base.B2i32(f == 4) != 0 {
		goto G
	}
	ba = L
H:
	dt = m.G1
	if dt == 0 {
		goto I
	}
	au = ba
	P = o
J:
	du = m.G1
	if du == 0 {
		goto K
	}
	Q = au
L:
	dw = m.G1
	if base.B2i32(dw == 0)|base.B2i32(f == 5) != 0 {
		goto M
	}
	R = c
N:
	dz = m.G1
	if base.B2i32(dz == 0)|base.B2i32(f == 6) != 0 {
		goto O
	}
	bf = R
P:
	av = bf
d:
	dC = m.G1
	if dC == 0 {
		goto Q
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 16
	bk = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	bm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+12))
	d = bl
	s = bm
	l = bn
	aw = bo
	goto m
a:
	dD = m.G2
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = k
	dF = m.G2
	dG = m.G2
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(dF))) = dH + 4
	dI = m.G2
	S = *(*int32)(unsafe.Add(a, uint32(dI)))
	*(*int32)(unsafe.Add(a, uint32(S))) = h
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = n
	dJ = m.G2
	dK = m.G2
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dL + 16
	m.StepsLeft = b
	return 0
n:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 4
	bt = m.G2
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	f = bv
	goto o
p:
	n = aw
	ay = T
	goto q
r:
	bz = m.G1
	az = 0
	if base.B2i32(bz == az)|base.B2i32(f == az) != 0 {
		goto R
	}
	aJ = l
S:
	z = aJ
	goto s
R:
	U = 0
	bA = m.G1
	if bA == 2 {
		goto T
	}
	t = l
	aA = U
	aB = U
U:
	bI = m.G1
	if bI == 2 {
		goto V
	}
	aC = U
W:
	bP = m.G1
	if bP == 0 {
		goto X
	}
	x = aA
	y = aB
Y:
	bR = m.G1
	aE = 0
	if base.B2i32(bR == aE)|base.B2i32(aC == aE) != 0 {
		goto Z
	}
	g = x
aa:
	bU = m.G1
	if bU == 0 {
		goto ab
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b5 = m.G1
	if b5 == 1 {
		h = d
		i = s
		j = l
		k = 0
		goto a
	}
	aJ = aI
	goto S
T:
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD - 12
	bE = m.G2
	V = *(*int32)(unsafe.Add(a, uint32(bE)))
	bF = *(*int32)(unsafe.Add(a, uint32(V)))
	bG = *(*int32)(unsafe.Add(a, uint32(V)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(V)+8))
	t = bF
	aA = bG
	aB = bH
	goto U
ac:
	bW = m.G2
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = 0
	bY = m.G2
	bZ = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0 + 4
	b1 = m.G2
	Y = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = t
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = y
	b2 = m.G2
	b3 = m.G2
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = b4 + 12
	aI = 0
	goto e
V:
	bJ = m.G2
	bK = m.G2
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bL - 4
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	aC = bO
	goto W
X:
	aD = t >> 31
	bQ = *(*int32)(unsafe.Add(a, _consts[16]))
	x = bQ
	y = aD ^ t - aD
	goto Y
Z:
	W = 1
	m.StepsLeft = b - 1
	bS = Fn4186(m, x, W, W)
	a = m.M
	b = m.StepsLeft
	bT = m.G1
	if bT == W {
		goto ac
	}
	g = bS
	goto aa
ab:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if X&16384 != 0 {
		goto ad
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = y
	aG = X
	aH = 1
ae:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = aH
	if t < 0 {
		goto af
	}
ag:
	aI = g
	goto e
ad:
	aF = X&-16744449 | 32768
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	aG = aF
	aH = y
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(g))) = aG & -8193
	goto ag
t:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(n))) = s
	goto u
v:
	m.StepsLeft = b - 1
	b8 = Fn3978(m, 2, n)
	a = m.M
	b = m.StepsLeft
	aL = 1
	b9 = m.G1
	if b9 == aL {
		h = d
		i = s
		j = z
		k = aL
		goto a
	}
	o = b8
	goto w
x:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	A = base.B2i32(cb&8 == 0)
	goto y
z:
	if A != 0 {
		c = d
		aa = A
		goto D
	}
	if d == 0 {
		goto f
	}
	if d&3 != 0 {
		goto f
	}
	u = d + 4
b:
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	if B == 0 {
		goto ah
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if cd&8220 != 0 {
		goto ai
	}
	aO = B
aj:
	aP = aO
ak:
	C = aP
	goto A
f:
	switch d {
	case 0:
		u = 28506500
		goto b
	default:
	case 2:
		goto al
	case 6:
		goto am
	}
	if d&1 != 0 {
		goto an
	}
	aM = 28507996
ao:
	u = aM
	goto b
am:
	u = 28506496
	goto b
al:
	u = 28506492
	goto b
an:
	aM = 28506428
	goto ao
ah:
	aP = 0
	goto ak
ai:
	aN = B
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(aN+20)))
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if ce&8220 != 0 {
		aN = Z
		goto ap
	}
	aO = Z
	goto aj
B:
	m.StepsLeft = b - 1
	cg = Fn9522(m, C, d)
	a = m.M
	b = m.StepsLeft
	ch = m.G1
	if ch == 1 {
		h = d
		i = C
		j = o
		k = 2
		goto a
	}
	aQ = cg
	goto C
E:
	p = 0
	cj = m.G1
	if cj == 2 {
		goto aq
	}
	e = o
	aR = p
	aS = p
	D = p
	ab = p
	E = p
ar:
	cu = m.G1
	if cu == 2 {
		goto as
	}
	ac = p
at:
	cB = m.G1
	if cB != 0 {
		goto au
	}
	ad = base.B2i32(e == 0)
av:
	cC = m.G1
	if cC == 0 {
		goto aw
	}
	F = ad
	ae = aS
ax:
	cD = m.G1
	if cD == 0 {
		goto ay
	}
	v = F
	G = ae
	H = D
	I = ab
	J = E
az:
	cF = m.G1
	aW = 0
	if base.B2i32(cF == aW)|base.B2i32(ac == aW) != 0 {
		goto aA
	}
	ai = G
aB:
	cI = m.G1
	if cI == 0 {
		goto aC
	}
aD:
	aj = v
	ak = ai
	al = H
	am = I
	an = J
g:
	cJ = m.G1
	if base.B2i32(cJ == 0)|base.B2i32(ac == 1) != 0 {
		goto aE
	}
	aY = e
aF:
	K = aY
c:
	cM = m.G1
	if cM == 0 {
		goto aG
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	cW = m.G1
	if cW == 1 {
		h = c
		i = aa
		j = o
		k = 3
		goto a
	}
	L = a5
	goto F
aq:
	ck = m.G2
	cl = m.G2
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cm - 24
	cn = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = *(*int32)(unsafe.Add(a, uint32(q)))
	cp = *(*int32)(unsafe.Add(a, uint32(q)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(q)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(q)+20))
	cs = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ct = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e = co
	aR = ct
	aS = cs
	D = cp
	ab = cq
	E = cr
	goto ar
i:
	cN = m.G2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	*(*int32)(unsafe.Add(a, uint32(cO))) = a4
	cP = m.G2
	cQ = m.G2
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cR + 4
	cS = m.G2
	r = *(*int32)(unsafe.Add(a, uint32(cS)))
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = aZ
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = a0
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = a1
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = a3
	cT = m.G2
	cU = m.G2
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cV + 24
	a5 = 0
	goto h
as:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 4
	cy = m.G2
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	ac = cA
	goto at
au:
	ad = aR
	goto av
aw:
	if ad != 0 {
		K = e
		goto c
	}
	if e&3 != 0 {
		K = e
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	aU = aT & 2048
	if aU != 0 {
		K = e
		goto c
	}
	F = aT & 16789504
	ae = aU
	goto ax
ay:
	if F != 0 {
		aj = F
		ak = ae
		al = D
		am = ab
		an = E
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ag = e + 16
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah <= af {
		aj = af
		ak = ah
		al = D
		am = ag
		an = E
		goto g
	}
	aV = e + 20
	cE = *(*int32)(unsafe.Add(a, uint32(aV)))
	v = af
	G = ah
	H = cE
	I = ag
	J = aV
	goto az
aA:
	m.StepsLeft = b - 1
	cG = Fn5810(m, H, v, 4, G)
	a = m.M
	b = m.StepsLeft
	cH = m.G1
	if cH == 1 {
		aZ = v
		a0 = G
		a1 = H
		a2 = I
		a3 = J
		a4 = 0
		goto i
	}
	ai = cG
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(I))) = v
	*(*int32)(unsafe.Add(a, uint32(J))) = ai
	goto aD
aE:
	m.StepsLeft = b - 1
	cK = Fn7614(m, e)
	a = m.M
	b = m.StepsLeft
	aX = 1
	cL = m.G1
	if cL == aX {
		aZ = aj
		a0 = ak
		a1 = al
		a2 = am
		a3 = an
		a4 = aX
		goto i
	}
	aY = cK
	goto aF
aG:
	a5 = K
	goto h
G:
	cY = m.G1
	if cY == 2 {
		goto aH
	}
	N = c
	ap = 174
	O = L
aI:
	c6 = m.G1
	if c6 == 2 {
		goto aJ
	}
	aq = 0
aK:
	dd = m.G1
	a6 = 0
	if base.B2i32(dd == a6)|base.B2i32(aq == a6) != 0 {
		goto aL
	}
aM:
	df = m.G1
	if base.B2i32(df == 0)|base.B2i32(aq == 1) != 0 {
		goto aN
	}
aO:
	di = m.G1
	if di == 0 {
		goto aP
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ds = m.G1
	if ds == 1 {
		h = c
		i = L
		j = o
		k = 4
		goto a
	}
	ba = a9
	goto H
aH:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 12
	c2 = m.G2
	ao = *(*int32)(unsafe.Add(a, uint32(c2)))
	c3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	c4 = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	N = c3
	ap = c4
	O = c5
	goto aI
k:
	dj = m.G2
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	*(*int32)(unsafe.Add(a, uint32(dk))) = a8
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn + 4
	do = m.G2
	ar = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = N
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = O
	dp = m.G2
	dq = m.G2
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = dr + 12
	a9 = 0
	goto j
aJ:
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 - 4
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	aq = dc
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn10670(m, N)
	a = m.M
	b = m.StepsLeft
	de = m.G1
	if de == 1 {
		a8 = 0
		goto k
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	dg = Fn10674(m, N, ap, O)
	a = m.M
	b = m.StepsLeft
	a7 = 1
	dh = m.G1
	if dh == a7 {
		a8 = a7
		goto k
	}
	goto aO
aP:
	a9 = O
	goto j
I:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	as = bb | 16384
	if as&16415 == 16389 {
		goto aQ
	}
	bc = as
aR:
	bd = 0
	be = base.B2i32(c&3 == bd) & base.B2i32(c != bd)
	if be != 0 {
		goto aS
	}
	at = as
aT:
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	au = base.B2i32(be != 1)
	P = at
	goto J
aQ:
	bc = bb & -16411
	goto aR
aS:
	at = bc
	goto aT
K:
	if au != 0 {
		av = c
		goto d
	}
	if P&2048 != 0 {
		av = c
		goto d
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Q = dv
	goto L
M:
	m.StepsLeft = b - 1
	dx = Fn9488(m, c, Q)
	a = m.M
	b = m.StepsLeft
	dy = m.G1
	if dy == 1 {
		h = c
		i = Q
		j = P
		k = 5
		goto a
	}
	R = dx
	goto N
O:
	m.StepsLeft = b - 1
	dA = Fn7614(m, R)
	a = m.M
	b = m.StepsLeft
	dB = m.G1
	if dB == 1 {
		h = R
		i = Q
		j = P
		k = 6
		goto a
	}
	bf = dA
	goto P
Q:
	m.G0 = n + 16
	m.StepsLeft = b
	return av
}
func Fn9566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, bO, bP, bQ, bR, bS, h, bT, bU, bV, bW, bX, bY, f, i, z int32
	var aF, aG, aH, bZ, b0, b1, b2, b3, b4, b5, r, b6, b7, aI, af, ag int32
	var aJ, aK, A, j, s, B, b8, b9, aL, ca, cb, ah, cc, aM, cd, aN int32
	var aO, aP, t, ce, aQ, aR, ai, C, u, cf, aS, D, cg, aj, ch, ci int32
	var cj, ck, cl, k, cm, cn, co, cp, cq, cr, ak, E, F, G, aT, aU int32
	var cs, ct, cu, cv, cw, cx, cy, al, cz, cA, am, aV, cB, cC, cD, H int32
	var I, an, cE, aW, aX, cF, cG, d, cH, cI, aY, J, K, ao, cJ, aZ int32
	var a0, a1, cK, a2, a3, a4, a5, cL, a6, cM, cN, a7, a8, a9, ba, cO int32
	var cP, cQ, cR, cS, cT, l, cU, cV, cW, bb, bc, cX, v, cY, bd, be int32
	var ap, cZ, bf, L, c0, aq, c1, c2, c3, c4, c5, n, c6, c7, c8, c9 int32
	var da, db, ar, N, O, P, bg, bh, dc, dd, de, df, dg, dh, di, as int32
	var dj, dk, at, bi, dl, dm, dn, Q, R, au, do, bj, bk, dp, dq, e int32
	var dr, ds, bl, S, T, av, dt, bm, bn, bo, du, bp, bq, br, bs, dv int32
	var bt, dw, dx, bu, bv, bw, bx, dy, dz, dA, dB, dC, dD, o, dE, dF int32
	var dG, by, dH, p, dI, aw, dJ, w, x, dK, dL, dM, dN, dO, U, dP int32
	var dQ, dR, dS, g, bz, bA, V, dT, dU, dV, dW, dX, dY, dZ, W, d0 int32
	var d1, bB, d2, ax, c, bC, d3, bD, ay, X, d4, az, d5, bE, d6, d7 int32
	var Y, d8, d9, bF, ea, aA, eb, bG, bH, ec, ed, ee, aB, aC, aD, ef int32
	var eg, eh, ei, ej, ek, Z, el, em, en, bI, eo, aE, ep, eq, bJ, er int32
	var aa, ab, ac, ad, ae, es, et, eu, ev, ew, ex, q, ey, ez, eA int32
	var bK, bL, bM, bN int64
	y = 0
	bO = m.G1
	if bO == 2 {
		goto k
	}
	f = l0
	i = l1
	z = l2
	aF = y
	aG = y
	aH = y
l:
	bZ = m.G1
	if bZ == 2 {
		goto m
	}
	r = y
n:
	b6 = m.G1
	if b6 == 0 {
		goto o
	}
	A = z
	j = aF
	s = aG
	B = aH
p:
	b8 = m.G1
	if b8 == 0 {
		goto q
	}
r:
	b9 = m.G1
	aL = 0
	if base.B2i32(b9 == aL)|base.B2i32(r == aL) != 0 {
		goto s
	}
	ah = i
t:
	cc = m.G1
	if cc == 0 {
		goto u
	}
	aN = ah
	aO = B
v:
	aP = aN
	t = aO
w:
	ce = m.G1
	if ce == 0 {
		goto x
	}
	C = aP
	u = A
y:
	cf = m.G1
	if cf == 0 {
		goto z
	}
	D = C
A:
	cg = m.G1
	if base.B2i32(cg == 0)|base.B2i32(r == 1) != 0 {
		goto B
	}
	v = u
C:
	cY = m.G1
	if cY == 0 {
		goto D
	}
	be = D
	ap = v
E:
	cZ = m.G1
	if cZ == 0 {
		goto F
	}
	L = be
G:
	c0 = m.G1
	if base.B2i32(c0 == 0)|base.B2i32(r == 2) != 0 {
		goto H
	}
	p = ap
I:
	dI = m.G1
	if dI == 0 {
		goto J
	}
	aw = f
K:
	dJ = m.G1
	if base.B2i32(dJ == 0)|base.B2i32(r == 3) != 0 {
		goto L
	}
	aE = j
M:
	ep = m.G1
	if ep == 0 {
		goto N
	}
O:
	bJ = p
P:
	er = m.G1
	if er == 0 {
		goto Q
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
	h = *(*int32)(unsafe.Add(a, uint32(bS)))
	bT = *(*int32)(unsafe.Add(a, uint32(h)))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+4))
	f = bT
	i = bY
	z = bU
	aF = bV
	aG = bW
	aH = bX
	goto l
a:
	es = m.G2
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(et))) = ae
	eu = m.G2
	ev = m.G2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ew + 4
	ex = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(ex)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = s
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ad
	ey = m.G2
	ez = m.G2
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	*(*int32)(unsafe.Add(a, uint32(ey))) = eA + 24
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
	r = b5
	goto n
o:
	b7 = m.G0
	aI = b7 - 16
	m.G0 = aI
	af = 1
	ag = 0
	aJ = z >> (uint(af) % 32)
	if ag < aJ {
		goto R
	}
	aK = ag
S:
	A = i - 2
	j = (ag - z&af) & aK
	s = aI
	B = af
	goto p
R:
	aK = aJ
	goto S
q:
	switch A {
	case 0, 8:
		aP = i
		t = B
		goto w
	default:
	}
	goto r
s:
	m.StepsLeft = b - 1
	ca = Fn4577(m, i)
	a = m.M
	b = m.StepsLeft
	cb = m.G1
	if cb == 1 {
		aa = f
		ab = i
		ac = A
		ad = B
		ae = 0
		goto a
	}
	ah = ca
	goto t
u:
	aM = ah + 8
	cd = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = aM
	aO = cd
	goto v
x:
	aQ = j + t + 16
	aR = 24
	if uint32(aR) < uint32(aQ) {
		goto T
	}
	ai = aR
U:
	C = base.B2i32(base.B2i32(uint32(ai) < 513) == 0)
	u = ai
	goto y
T:
	ai = aQ
	goto U
z:
	if C != 0 {
		be = C
		ap = u
		goto E
	}
	aS = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aS
	D = aS
	goto A
B:
	aj = 0
	ch = m.G1
	if ch == 2 {
		goto V
	}
	ak = D
	E = f
	F = 5
	G = u
	aT = aj
	aU = aj
W:
	cs = m.G1
	if cs == 2 {
		goto X
	}
	al = aj
Y:
	cz = m.G1
	if cz == 0 {
		goto Z
	}
	H = ak
	I = aT
	an = aU
aa:
	cE = m.G1
	aW = 0
	if base.B2i32(cE == aW)|base.B2i32(al == aW) != 0 {
		goto ab
	}
	d = H
ac:
	cH = m.G1
	cI = m.G1
	if cI != 0 {
		goto ad
	}
	aY = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if d&3 != 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if J&31 != 26 {
		goto b
	}
	if J&127002 == 53274 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = J & -131078
	a0 = J
	a1 = aY
ae:
	cK = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	a2 = a0
	a3 = a1
	a4 = base.B2i32(cK&64 == 0)
af:
	if a4 != 0 {
		goto ag
	}
	a5 = 1
ah:
	if a5 != 0 {
		goto ai
	}
aj:
	cN = m.G1
	if cN == 0 {
		goto ak
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	bc = 1
	cX = m.G1
	if cX == bc {
		aa = f
		ab = D
		ac = u
		ad = t
		ae = bc
		goto a
	}
	v = bb
	goto C
V:
	ci = m.G2
	cj = m.G2
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = ck - 24
	cl = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(cl)))
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	cn = *(*int32)(unsafe.Add(a, uint32(k)+8))
	co = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cp = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+20))
	cr = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ak = cm
	E = cr
	F = cn
	G = co
	aT = cp
	aU = cq
	goto W
f:
	cO = m.G2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	*(*int32)(unsafe.Add(a, uint32(cP))) = ba
	cQ = m.G2
	cR = m.G2
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cS + 4
	cT = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = a8
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = a9
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = an
	cU = m.G2
	cV = m.G2
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cU))) = cW + 24
	bb = 0
	goto e
X:
	ct = m.G2
	cu = m.G2
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cv - 4
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	al = cy
	goto Y
Z:
	cA = m.G0
	am = cA - 16
	m.G0 = am
	aV = 12
	cB = *(*int32)(unsafe.Add(a, uint32(ak+28)))
	cC = *(*int32)(unsafe.Add(a, uint32(cB+aV)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC+328)))
	H = cD
	I = am
	an = am + aV
	goto aa
ab:
	aX = 1
	m.StepsLeft = b - 1
	cF = Fn5611(m, H, E, F, aX, G, an)
	a = m.M
	b = m.StepsLeft
	cG = m.G1
	if cG == aX {
		a7 = H
		a8 = F
		a9 = G
		ba = 0
		goto f
	}
	d = cF
	goto ac
ad:
	a2 = F
	a3 = G
	a4 = E
	goto af
b:
	K = int32(uint32(aY-12) >> 2)
	ao = 127
	cJ = base.B2i32(uint32(K) < uint32(ao))
	if uint32(K) < uint32(ao) {
		goto al
	}
	aZ = ao
am:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = aZ<<19 | 1610612736
	a0 = cJ
	a1 = K
	goto ae
al:
	aZ = K
	goto am
ag:
	a5 = cH
	goto ah
ai:
	cL = m.G1
	if base.B2i32(cL == 0)|base.B2i32(al == 1) != 0 {
		goto an
	}
ao:
	goto aj
an:
	m.StepsLeft = b - 1
	Fn5612(m, d)
	a = m.M
	b = m.StepsLeft
	a6 = 1
	cM = m.G1
	if cM == a6 {
		a7 = d
		a8 = a2
		a9 = a3
		ba = a6
		goto f
	}
	goto ao
ak:
	m.G0 = I + 16
	bb = d
	goto e
D:
	bd = 0
	*(*uint8)(unsafe.Add(a, uint32(v+16))) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(v+12))) = bd
	bJ = v
	goto P
F:
	bf = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = bf
	L = bf
	goto G
H:
	aq = 0
	c1 = m.G1
	if c1 == 2 {
		goto ap
	}
	ar = L
	N = f
	O = 8197
	P = 24
	bg = aq
	bh = aq
aq:
	dc = m.G1
	if dc == 2 {
		goto ar
	}
	as = aq
as:
	dj = m.G1
	if dj == 0 {
		goto at
	}
	Q = ar
	R = bg
	au = bh
au:
	do = m.G1
	bj = 0
	if base.B2i32(do == bj)|base.B2i32(as == bj) != 0 {
		goto av
	}
	e = Q
aw:
	dr = m.G1
	ds = m.G1
	if ds != 0 {
		goto ax
	}
	bl = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if e&3 != 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if S&31 != 26 {
		goto c
	}
	if S&127002 == 53274 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = S & -131078
	bn = S
	bo = bl
ay:
	du = int32(*(*uint8)(unsafe.Add(a, _consts[50])))
	bp = bn
	bq = bo
	br = base.B2i32(du&64 == 0)
az:
	if br != 0 {
		goto aA
	}
	bs = 1
aB:
	if bs != 0 {
		goto aC
	}
aD:
	dx = m.G1
	if dx == 0 {
		goto aE
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dH = m.G1
	if dH == 1 {
		aa = f
		ab = L
		ac = ap
		ad = t
		ae = 2
		goto a
	}
	p = by
	goto I
ap:
	c2 = m.G2
	c3 = m.G2
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = c4 - 24
	c5 = m.G2
	n = *(*int32)(unsafe.Add(a, uint32(c5)))
	c6 = *(*int32)(unsafe.Add(a, uint32(n)))
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	da = *(*int32)(unsafe.Add(a, uint32(n)+20))
	db = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ar = c6
	N = db
	O = c7
	P = c8
	bg = c9
	bh = da
	goto aq
h:
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	*(*int32)(unsafe.Add(a, uint32(dz))) = bx
	dA = m.G2
	dB = m.G2
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dC + 4
	dD = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(dD)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = bw
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = au
	dE = m.G2
	dF = m.G2
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	*(*int32)(unsafe.Add(a, uint32(dE))) = dG + 24
	by = 0
	goto g
ar:
	dd = m.G2
	de = m.G2
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	*(*int32)(unsafe.Add(a, uint32(dd))) = df - 4
	dg = m.G2
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	as = di
	goto as
at:
	dk = m.G0
	at = dk - 16
	m.G0 = at
	bi = 12
	dl = *(*int32)(unsafe.Add(a, uint32(ar+28)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl+bi)))
	dn = *(*int32)(unsafe.Add(a, uint32(dm+328)))
	Q = dn
	R = at
	au = at + bi
	goto au
av:
	bk = 1
	m.StepsLeft = b - 1
	dp = Fn5611(m, Q, N, O, bk, P, au)
	a = m.M
	b = m.StepsLeft
	dq = m.G1
	if dq == bk {
		bu = Q
		bv = O
		bw = P
		bx = 0
		goto h
	}
	e = dp
	goto aw
ax:
	bp = O
	bq = P
	br = N
	goto az
c:
	T = int32(uint32(bl-12) >> 2)
	av = 127
	dt = base.B2i32(uint32(T) < uint32(av))
	if uint32(T) < uint32(av) {
		goto aF
	}
	bm = av
aG:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = bm<<19 | 1610612736
	bn = dt
	bo = T
	goto ay
aF:
	bm = T
	goto aG
aA:
	bs = dr
	goto aB
aC:
	dv = m.G1
	if base.B2i32(dv == 0)|base.B2i32(as == 1) != 0 {
		goto aH
	}
aI:
	goto aD
aH:
	m.StepsLeft = b - 1
	Fn5612(m, e)
	a = m.M
	b = m.StepsLeft
	bt = 1
	dw = m.G1
	if dw == bt {
		bu = e
		bv = bp
		bw = bq
		bx = bt
		goto h
	}
	goto aI
aE:
	m.G0 = R + 16
	by = e
	goto g
J:
	*(*int32)(unsafe.Add(a, uint32(p+20))) = j
	*(*int64)(unsafe.Add(a, uint32(p+12))) = 0
	aw = p + 16
	goto K
L:
	w = 1
	x = 0
	dK = m.G1
	if dK == 2 {
		goto aJ
	}
	g = j
	bz = x
	bA = x
	V = x
aK:
	dT = m.G1
	if dT == 2 {
		goto aL
	}
	W = x
aM:
	d0 = m.G1
	if d0 == 0 {
		goto aN
	}
	ax = bz
	c = bA
	bC = x
	bL = 0
aO:
	d3 = m.G1
	if d3 == 0 {
		goto aP
	}
	az = V
aQ:
	d5 = m.G1
	bE = 0
	if base.B2i32(d5 == bE)|base.B2i32(W == bE) != 0 {
		goto aR
	}
aS:
	d7 = m.G1
	if d7 == 0 {
		goto aT
	}
	Y = az
aU:
	d8 = m.G1
	if base.B2i32(d8 == 0)|base.B2i32(W == 1) != 0 {
		goto aV
	}
	aA = g
aW:
	eb = m.G1
	if eb == 0 {
		goto aX
	}
	bG = aA
	bH = Y
aY:
	ec = m.G1
	if base.B2i32(ec == 0)|base.B2i32(W == 2) != 0 {
		goto aZ
	}
a0:
	ee = m.G1
	if ee == 0 {
		goto a1
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	eo = m.G1
	if eo == 1 {
		aa = aw
		ab = L
		ac = p
		ad = t
		ae = 3
		goto a
	}
	aE = bI
	goto M
aJ:
	dL = m.G2
	dM = m.G2
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	*(*int32)(unsafe.Add(a, uint32(dL))) = dN - 16
	dO = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(dO)))
	dP = *(*int32)(unsafe.Add(a, uint32(U)))
	dQ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dR = *(*int32)(unsafe.Add(a, uint32(U)+8))
	dS = *(*int32)(unsafe.Add(a, uint32(U)+12))
	g = dP
	bz = dS
	bA = dQ
	V = dR
	goto aK
d:
	ef = m.G2
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(eg))) = aD
	eh = m.G2
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	*(*int32)(unsafe.Add(a, uint32(eh))) = ej + 4
	ek = m.G2
	Z = *(*int32)(unsafe.Add(a, uint32(ek)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = aC
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = ax
	el = m.G2
	em = m.G2
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	*(*int32)(unsafe.Add(a, uint32(el))) = en + 16
	bI = 0
	goto i
aL:
	dU = m.G2
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dU))) = dW - 4
	dX = m.G2
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	W = dZ
	goto aM
aN:
	d1 = m.G0
	bB = d1 - 32
	m.G0 = bB
	bK = base.I64_extend_i32_u(g) * base.I64_extend_i32_u(w)
	d2 = *(*int32)(unsafe.Add(a, _consts[7]))
	ax = d2
	c = bB
	bC = base.I32_wrap_i64(int64(uint64(bK) >> 32))
	bL = bK
	goto aO
aP:
	if bC != 0 {
		X = V
		goto j
	}
	bM = base.I64_extend_i32_u(w)
	bN = bM * bM
	if base.I32_wrap_i64(int64(uint64(bN)>>32)) != 0 {
		X = V
		goto j
	}
	bD = base.I32_wrap_i64(bL)
	ay = bD + base.I32_wrap_i64(bN)
	if uint32(bD) <= uint32(ay) {
		Y = ay
		goto aU
	}
	X = ay
j:
	m.StepsLeft = b - 1
	d4 = Fn5597(m)
	a = m.M
	b = m.StepsLeft
	if d4 != 0 {
		bG = g
		bH = X
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(c+16))) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	az = X
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn5598(m, ax, 25281029, c)
	a = m.M
	b = m.StepsLeft
	d6 = m.G1
	if d6 == 1 {
		aB = g
		aC = az
		aD = 0
		goto d
	}
	goto aS
aT:
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	m.StepsLeft = b - 1
	d9 = Fn5787(m, Y)
	a = m.M
	b = m.StepsLeft
	bF = 1
	ea = m.G1
	if ea == bF {
		aB = g
		aC = Y
		aD = bF
		goto d
	}
	aA = d9
	goto aW
aX:
	m.G0 = c + 32
	bI = aA
	goto i
aZ:
	m.StepsLeft = b - 1
	Fn5599(m)
	a = m.M
	b = m.StepsLeft
	ed = m.G1
	if ed == 1 {
		aB = bG
		aC = bH
		aD = 2
		goto d
	}
	goto a0
a1:
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(aw))) = aE
	eq = 0
	*(*uint8)(unsafe.Add(a, uint32(aE))) = uint8(eq)
	goto O
Q:
	m.G0 = s + 16
	m.StepsLeft = b
	return bJ
}
func Fn9736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	aZ = Fn9829(m, x, r, 24576)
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
	Fn9491(m, c)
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
	bt = Fn4573(m, c)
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
	bw = Fn4580(m, T)
	a = m.M
	b = m.StepsLeft
	ap = bw + 12
	bx = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = ap
	ar = bx
	goto an
ap:
	m.StepsLeft = b - 1
	Fn9475(m, c, D, 0, V)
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
	bR = Fn4573(m, d)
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
	bU = *(*int32)(unsafe.Add(a, _consts[19]))
	if bU <= aA {
		K = 0
		goto e
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aA<<4)+uint32(_consts[20])))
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
	Fn9830(m, d, d, v, h)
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
	b4 = Fn9831(m, d, N, h)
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
	Fn9556(m, d, O)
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
	cc = *(*int32)(unsafe.Add(a, _consts[63]))
	ab = cc
	goto Q
R:
	m.StepsLeft = b - 1
	Fn5048(m, ab, 25205244, e)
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
func Fn9982(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var n, aQ, aR, aS, aT, aU, o, aV, aW, aX, aY, aZ, c, aa, ab, ac int32
	var J, a0, a1, a2, a3, a4, a5, a6, i, a7, a8, p, ad, w, x, f int32
	var a9, ae, ba, bb, g, bc, j, bd, y, be, z, af, K, L, bf, ag int32
	var bg, bh, bi, bj, bk, ah, bl, bm, N, A, bn, bo, bp, bq, br, bs int32
	var bt, ai, bu, bv, aj, bw, ak, bx, by, bz, bA, bB, bC, bD, bE, al int32
	var bF, bG, bH, am, bI, bJ, k, O, bK, an, ao, ap, e, aq, bL, ar int32
	var as, bM, P, at, au, av, aw, ax, Q, R, B, bN, l, h, C, bO int32
	var S, bP, bQ, bR, bS, bT, ay, bU, bV, d, az, bW, bX, bY, bZ, b0 int32
	var b1, b2, aA, b3, D, aB, b4, b5, T, U, b6, aC, b7, b8, aD, E int32
	var b9, ca, cb, cc, cd, ce, cf, aE, cg, ch, ci, F, cj, G, ck, cl int32
	var cm, cn, co, cp, cq, aF, cr, cs, V, H, ct, cu, cv, cw, cx, cy int32
	var cz, aG, cA, cB, aH, cC, aI, cD, cE, cF, cG, cH, cI, cJ, cK, aJ int32
	var cL, cM, cN, cO, cP, W, X, Y, cQ, aK, cR, cS, cT, cU, cV, aL int32
	var cW, cX, Z, I, cY, cZ, c0, c1, c2, c3, c4, aM, c5, c6, aN, c7 int32
	var aO, c8, c9, da, db, dc, dd, de, df, aP, dg, dh, di, dj, dk, q int32
	var r, s, t, u, dl, dm, dn, do, dp, dq, v, dr, ds, dt int32
	n = 0
	aQ = m.G1
	if aQ == 2 {
		goto h
	}
	c = l0
	aa = n
	ab = n
	ac = n
	J = n
i:
	a0 = m.G1
	if a0 == 2 {
		goto j
	}
	i = n
k:
	a7 = m.G1
	if a7 == 0 {
		goto l
	}
	w = aa
	x = ab
	f = ac
m:
	a9 = m.G1
	ae = 0
	if base.B2i32(a9 == ae)|base.B2i32(i == ae) != 0 {
		goto n
	}
	g = w
o:
	bc = m.G1
	if bc != 0 {
		goto p
	}
	j = base.B2i32(g == 0)
q:
	bd = m.G1
	if bd == 0 {
		goto r
	}
	y = x
s:
	be = m.G1
	if be == 0 {
		goto t
	}
	K = g
	L = y
u:
	bf = m.G1
	if base.B2i32(bf == 0)|base.B2i32(i == 1) != 0 {
		goto v
	}
w:
	bJ = m.G1
	if bJ == 0 {
		goto x
	}
	k = K
	O = L
y:
	bK = m.G1
	if bK == 0 {
		goto z
	}
	ap = O
A:
	e = k
	aq = ap
B:
	bL = m.G1
	if bL == 0 {
		goto C
	}
	av = c
	aw = e
	ax = aq
D:
	Q = av
	R = aw
	B = ax
d:
	bN = m.G1
	if bN == 0 {
		goto E
	}
	l = Q
	h = R
	C = B
e:
	bO = m.G1
	if base.B2i32(bO == 0)|base.B2i32(i == 2) != 0 {
		goto F
	}
	G = C
G:
	ck = m.G1
	if ck == 0 {
		goto H
	}
I:
	cl = m.G1
	if base.B2i32(cl == 0)|base.B2i32(i == 3) != 0 {
		goto J
	}
K:
	cP = m.G1
	if cP == 0 {
		goto L
	}
	W = l
	X = h
	Y = G
f:
	cQ = m.G1
	if base.B2i32(cQ == 0)|base.B2i32(i == 4) != 0 {
		goto M
	}
N:
	dk = m.G1
	if dk == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	aR = m.G2
	aS = m.G2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = aT - 20
	aU = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	aW = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c = aV
	aa = aZ
	ab = aW
	ac = aX
	J = aY
	goto i
a:
	dl = m.G2
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	*(*int32)(unsafe.Add(a, uint32(dm))) = u
	dn = m.G2
	do = m.G2
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = dp + 4
	dq = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(v))) = q
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = t
	dr = m.G2
	ds = m.G2
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	*(*int32)(unsafe.Add(a, uint32(dr))) = dt + 20
	m.StepsLeft = b
	return 0
j:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 4
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	i = a6
	goto k
l:
	a8 = m.G0
	p = a8 - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = c
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = ad
	w = p + 24 | 1
	x = ad
	f = p
	goto m
n:
	m.StepsLeft = b - 1
	ba = Fn9462(m, 28472984, w)
	a = m.M
	b = m.StepsLeft
	bb = m.G1
	if bb == 1 {
		q = c
		r = w
		s = x
		t = J
		u = 0
		goto a
	}
	g = ba
	goto o
p:
	j = J
	goto q
r:
	if j != 0 {
		Q = c
		R = g
		B = x
		goto d
	}
	y = base.B2i32(g&1 == 0)
	goto s
t:
	if y != 0 {
		k = g
		O = y
		goto y
	}
	z = *(*int32)(unsafe.Add(a, uint32(g&-2)))
	af = base.B2i32(z&255 == 14)
	if z&255 == 14 {
		e = z
		aq = af
		goto B
	}
	K = z
	L = af
	goto u
v:
	ag = 0
	bg = m.G1
	if bg == 2 {
		goto P
	}
	N = 25236807
	A = ag
Q:
	bn = m.G1
	if bn == 2 {
		goto R
	}
	ai = ag
S:
	bu = m.G1
	if bu == 0 {
		goto T
	}
U:
	bw = m.G1
	ak = 0
	if base.B2i32(bw == ak)|base.B2i32(ai == ak) != 0 {
		goto V
	}
W:
	by = m.G1
	if by == 0 {
		goto X
	}
Y:
	am = 1
	bI = m.G1
	if bI == am {
		q = c
		r = K
		s = L
		t = j
		u = am
		goto a
	}
	goto w
P:
	bh = m.G2
	bi = m.G2
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bj - 8
	bk = m.G2
	ah = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = *(*int32)(unsafe.Add(a, uint32(ah)))
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	N = bl
	A = bm
	goto Q
Z:
	bz = m.G2
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = 0
	bB = m.G2
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = bD + 4
	bE = m.G2
	al = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(al))) = N
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = A
	bF = m.G2
	bG = m.G2
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = bH + 8
	goto Y
R:
	bo = m.G2
	bp = m.G2
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bq - 4
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	ai = bt
	goto S
T:
	bv = m.G0
	aj = bv - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = A
	goto U
V:
	m.StepsLeft = b - 1
	Fn5076(m, N, A)
	a = m.M
	b = m.StepsLeft
	bx = m.G1
	if bx == 1 {
		goto Z
	}
	goto W
X:
	m.StepsLeft = b - 1
	Fn5079(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if k&2 != 0 {
		W = c
		X = k
		Y = O
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	ao = base.B2i32(an&31 != 20)
	if an&31 != 20 {
		W = c
		X = k
		Y = ao
		goto f
	}
	ap = ao
	goto A
C:
	if e&255 == 14 {
		goto aa
	}
	ar = e & 3
	if ar != 0 {
		l = c
		h = e
		C = ar
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	bM = base.B2i32(as&31 != 20)
	if as&31 != 20 {
		l = c
		h = e
		C = bM
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(e+20)))
	at = P & -15
	if at != 0 {
		goto ab
	}
	au = 0
ac:
	av = at
	aw = P
	ax = au
	goto D
aa:
	Q = c
	R = e
	B = int32(uint32(e) >> 8)
	goto d
ab:
	au = P
	goto ac
E:
	m.G0 = f + 32
	m.StepsLeft = b
	return B
F:
	S = 0
	bP = m.G1
	if bP == 2 {
		goto ad
	}
	d = h
	az = S
ae:
	bW = m.G1
	if bW == 2 {
		goto af
	}
	aA = S
ag:
	b3 = m.G1
	if b3 == 0 {
		goto ah
	}
	D = az
	aB = S
ai:
	b4 = m.G1
	if b4 == 0 {
		goto aj
	}
	U = D
ak:
	b6 = m.G1
	aC = 0
	if base.B2i32(b6 == aC)|base.B2i32(aA == aC) != 0 {
		goto al
	}
	aD = U
am:
	E = aD
c:
	b9 = m.G1
	if b9 == 0 {
		goto an
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	cj = m.G1
	if cj == 1 {
		q = l
		r = h
		s = C
		t = j
		u = 2
		goto a
	}
	G = F
	goto G
ad:
	bQ = m.G2
	bR = m.G2
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bS - 8
	bT = m.G2
	ay = *(*int32)(unsafe.Add(a, uint32(bT)))
	bU = *(*int32)(unsafe.Add(a, uint32(ay)))
	bV = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	d = bU
	az = bV
	goto ae
ao:
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(cb))) = 0
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 4
	cf = m.G2
	aE = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = d
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = U
	cg = m.G2
	ch = m.G2
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ci + 8
	F = 0
	goto b
af:
	bX = m.G2
	bY = m.G2
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	*(*int32)(unsafe.Add(a, uint32(bX))) = bZ - 4
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	aA = b2
	goto ag
ah:
	if d == 2 {
		goto ap
	}
	if d&1 != 0 {
		goto aq
	}
	D = 25238920
	aB = base.B2i32(d&254 == 14)
	goto ai
ap:
	F = 25239959
	goto b
aq:
	F = 25218673
	goto b
aj:
	if aB != 0 {
		E = D
		goto c
	}
	if d == 0 {
		goto g
	}
	if d&2 != 0 {
		goto g
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b5&31 == 20 {
		E = D
		goto c
	}
g:
	if d == 6 {
		goto ar
	}
	T = 25262696
as:
	switch d {
	case 0, 6:
		E = T
		goto c
	default:
	}
	U = T
	goto ak
ar:
	T = 25256504
	goto as
al:
	m.StepsLeft = b - 1
	b7 = Fn10584(m, d)
	a = m.M
	b = m.StepsLeft
	b8 = m.G1
	if b8 == 1 {
		goto ao
	}
	aD = b7
	goto am
an:
	F = E
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	goto I
J:
	cm = m.G1
	if cm == 2 {
		goto at
	}
	V = 25270632
	H = f
au:
	ct = m.G1
	if ct == 2 {
		goto av
	}
	aG = 0
aw:
	cA = m.G1
	if cA == 0 {
		goto ax
	}
ay:
	cC = m.G1
	aI = 0
	if base.B2i32(cC == aI)|base.B2i32(aG == aI) != 0 {
		goto az
	}
aA:
	cE = m.G1
	if cE == 0 {
		goto aB
	}
aC:
	cO = m.G1
	if cO == 1 {
		q = l
		r = h
		s = G
		t = j
		u = 3
		goto a
	}
	goto K
at:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 8
	cq = m.G2
	aF = *(*int32)(unsafe.Add(a, uint32(cq)))
	cr = *(*int32)(unsafe.Add(a, uint32(aF)))
	cs = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	V = cr
	H = cs
	goto au
aD:
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = 0
	cH = m.G2
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	*(*int32)(unsafe.Add(a, uint32(cH))) = cJ + 4
	cK = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(cK)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = V
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = H
	cL = m.G2
	cM = m.G2
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	*(*int32)(unsafe.Add(a, uint32(cL))) = cN + 8
	goto aC
av:
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw - 4
	cx = m.G2
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	aG = cz
	goto aw
ax:
	cB = m.G0
	aH = cB - 16
	m.G0 = aH
	*(*int32)(unsafe.Add(a, uint32(aH)+12)) = H
	goto ay
az:
	m.StepsLeft = b - 1
	Fn5076(m, V, H)
	a = m.M
	b = m.StepsLeft
	cD = m.G1
	if cD == 1 {
		goto aD
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn5079(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	base.Wasm_trap_unreachable()
	for {
	}
M:
	aK = 0
	cR = m.G1
	if cR == 2 {
		goto aE
	}
	Z = 25236807
	I = aK
aF:
	cY = m.G1
	if cY == 2 {
		goto aG
	}
	aM = aK
aH:
	c5 = m.G1
	if c5 == 0 {
		goto aI
	}
aJ:
	c7 = m.G1
	aO = 0
	if base.B2i32(c7 == aO)|base.B2i32(aM == aO) != 0 {
		goto aK
	}
aL:
	c9 = m.G1
	if c9 == 0 {
		goto aM
	}
aN:
	dj = m.G1
	if dj == 1 {
		q = W
		r = X
		s = Y
		t = j
		u = 4
		goto a
	}
	goto N
aE:
	cS = m.G2
	cT = m.G2
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cU - 8
	cV = m.G2
	aL = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = *(*int32)(unsafe.Add(a, uint32(aL)))
	cX = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	Z = cW
	I = cX
	goto aF
aO:
	da = m.G2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(db))) = 0
	dc = m.G2
	dd = m.G2
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	*(*int32)(unsafe.Add(a, uint32(dc))) = de + 4
	df = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = Z
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = I
	dg = m.G2
	dh = m.G2
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	*(*int32)(unsafe.Add(a, uint32(dg))) = di + 8
	goto aN
aG:
	cZ = m.G2
	c0 = m.G2
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	*(*int32)(unsafe.Add(a, uint32(cZ))) = c1 - 4
	c2 = m.G2
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	aM = c4
	goto aH
aI:
	c6 = m.G0
	aN = c6 - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = I
	goto aJ
aK:
	m.StepsLeft = b - 1
	Fn5076(m, Z, I)
	a = m.M
	b = m.StepsLeft
	c8 = m.G1
	if c8 == 1 {
		goto aO
	}
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn5079(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn10019(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, ad, ae, af, ag, ah, c, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, i, t, u, B, C, D, E, F, G, H, as, at, au, av, aw int32
	var ax, ay, I, az, aA, J, v, K, aB, aC, w, aD, x, f, j, aE int32
	var L, N, O, k, l, g, P, Q, y, aF, R, h, n, aG, aH, z int32
	var S, T, aI, o, p, aJ, U, aK, aL, A, aM, V, W, aN, q, aO int32
	var aP, X, aQ, Y, aR, Z, aa, ab, r, s, aS, ac, aT, aU, aV, aW int32
	var aX, aY, aZ, d, a0, a1, a2 int32
	e = 0
	ad = m.G1
	if ad == 2 {
		goto c
	}
	i = l0
	t = l1
	u = l2
	B = e
	C = e
	D = e
	E = e
	F = e
	G = e
	H = e
d:
	as = m.G1
	if as == 2 {
		goto e
	}
	I = e
f:
	az = m.G1
	if az == 0 {
		goto g
	}
	x = i
	f = C
	j = E
h:
	aE = m.G1
	if aE == 0 {
		goto i
	}
	N = x
	O = F
	k = G
	l = H
j:
	g = N
	P = B
	Q = D
	y = O
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = m.G1
	if aF == 0 {
		goto l
	}
	h = P
	n = Q
m:
	aG = m.G1
	if aG == 0 {
		goto n
	}
	o = h
	p = n
o:
	aJ = m.G1
	U = 0
	if base.B2i32(aJ == U)|base.B2i32(I == U) != 0 {
		goto p
	}
	A = o
q:
	aM = m.G1
	if aM == 0 {
		goto r
	}
	aa = A
	ab = p
s:
	r = aa
	s = ab
b:
	aS = m.G1
	if aS == 0 {
		goto t
	}
a:
	aT = m.G1
	if aT == 0 {
		goto u
	}
v:
	m.StepsLeft = b
	return
c:
	ae = m.G2
	af = m.G2
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = ag - 40
	ah = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	an = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	i = ai
	t = ar
	u = aj
	B = ak
	C = al
	D = am
	E = an
	F = ao
	G = ap
	H = aq
	goto d
w:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	aZ = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 + 40
	m.StepsLeft = b
	return
e:
	at = m.G2
	au = m.G2
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(at))) = av - 4
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	I = ay
	goto f
g:
	aA = m.G0
	J = 16
	v = aA - J
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i
	K = i + 20
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i+J))))
	if aB&1 == 0 {
		goto x
	}
	w = K
y:
	aD = *(*int32)(unsafe.Add(a, uint32(w+12)))
	x = base.B2i32(aD == 0)
	f = w
	j = v
	goto h
x:
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	w = aC
	goto y
i:
	if x != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if L <= 0 {
		goto a
	}
	N = 0
	O = L
	k = f + 12
	l = f + 8
	goto j
l:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	h = R
	n = base.B2i32(R == 0)
	goto m
n:
	if n != 0 {
		r = h
		s = n
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	z = 2
	S = *(*int32)(unsafe.Add(a, uint32(h+(aH<<(uint(z)%32)+g))))
	T = base.B2i32(uint32(S) < uint32(z))
	if uint32(S) < uint32(z) {
		r = h
		s = T
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g+h)))
	o = aI
	p = T
	goto o
p:
	m.StepsLeft = b - 1
	aK = m.T0[t].(func(*base.Module, int32, int32) int32)(m, o, u)
	a = m.M
	b = m.StepsLeft
	aL = m.G1
	if aL == 1 {
		goto w
	}
	A = aK
	goto q
r:
	V = A - 1
	switch V {
	case 0:
		goto a
	case 1:
	default:
		r = V
		s = p
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	q = W + (aN<<2 + g)
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aO&1 == 0 {
		goto z
	}
A:
	X = f + 4
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = aQ - Y
	*(*int32)(unsafe.Add(a, uint32(g+W))) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	Z = aR & Y
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	aa = q
	ab = Z
	goto s
z:
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = aP - 1
	goto A
t:
	ac = y - 1
	if ac != 0 {
		g = g + 4
		P = r
		Q = s
		y = ac
		goto k
	}
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 12
	m.G0 = j + 16
	goto v
}
func Fn10100(m *base.Module, l0 int32, l1 int32) int32 {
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
	if w == 27866496 {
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
	Fn5088(m, h, 27866496)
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
	aK = Fn10101(m, c, y, i)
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
	Fn5089(m, j, 25257591)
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
	aR = *(*int32)(unsafe.Add(a, _consts[64]))
	L = aR
	goto A
B:
	m.StepsLeft = b - 1
	Fn5048(m, L, 25285955, q)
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
func Fn10171(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, aJ, aK, aL, aM, aN, l, aO, aP, aQ, aR, n, T, U, V, aS int32
	var aT, aU, aV, aW, aX, aY, j, aZ, K, W, X, Y, Z, aa, ab, ac int32
	var o, L, e, ad, p, a0, a1, a2, a3, q, r, a4, ae, a5, a6, af int32
	var a7, ag, s, a8, ah, a9, N, f, ba, t, bb, bc, bd, be, bf, u int32
	var bg, bh, bi, bj, d, g, k, ai, bk, bl, bm, bn, bo, bp, bq, O int32
	var br, h, bs, bt, aj, ak, al, v, w, bu, P, am, bv, an, bw, bx int32
	var by, ao, bz, ap, x, y, bA, bB, Q, bC, aq, bD, bE, ar, as, at int32
	var au, bF, bG, bH, bI, bJ, bK, z, bL, bM, bN, av, aw, bO, c, bP int32
	var bQ, ax, A, bR, bS, ay, bT, az, B, C, bU, bV, D, bW, bX, aA int32
	var bY, aB, R, aC, bZ, aD, aE, aF, aG, aH, aI, b0, b1, S, b2, b3 int32
	var b4, b5, E, F, G, H, I, b6, b7, b8, b9, ca, cb, J, cc, cd int32
	var ce int32
	i = 0
	aJ = m.G1
	if aJ == 2 {
		goto f
	}
	n = l0
	T = i
	U = i
	V = i
g:
	aS = m.G1
	if aS == 2 {
		goto h
	}
	j = i
i:
	aZ = m.G1
	if aZ == 0 {
		goto j
	}
	o = n
	L = T
	e = U
	ad = i
	p = V
k:
	a0 = m.G1
	if a0 == 0 {
		goto l
	}
	q = o
	r = L
m:
	a4 = m.G1
	ae = 0
	if base.B2i32(a4 == ae)|base.B2i32(j == ae) != 0 {
		goto n
	}
	af = q
o:
	a7 = m.G1
	if a7 == 0 {
		goto c
	}
	ag = af
	s = r
p:
	a8 = m.G1
	if a8 == 0 {
		goto q
	}
	N = ag
	f = p
r:
	ba = m.G1
	if base.B2i32(ba == 0)|base.B2i32(j == 1) != 0 {
		goto s
	}
	c = N
t:
	bP = m.G1
	if bP == 0 {
		goto u
	}
	A = s
v:
	bR = m.G1
	if bR == 0 {
		goto w
	}
	B = A
	C = e
x:
	bU = m.G1
	if bU == 0 {
		goto y
	}
	D = C
z:
	bW = m.G1
	if base.B2i32(bW == 0)|base.B2i32(j == 2) != 0 {
		goto A
	}
B:
	aA = D
C:
	bY = m.G1
	if bY == 0 {
		goto D
	}
	aE = c
	aF = B
E:
	aG = aE
	aH = aF
	aI = aA
F:
	b0 = m.G1
	if b0 == 0 {
		goto G
	}
	S = aG
H:
	b2 = m.G1
	if base.B2i32(b2 == 0)|base.B2i32(j == 3) != 0 {
		goto I
	}
J:
	b4 = m.G1
	if b4 == 0 {
		goto K
	}
c:
	b5 = m.G1
	if b5 == 0 {
		goto L
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 16
	aN = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	n = aO
	T = aP
	U = aR
	V = aQ
	goto g
a:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = I
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	J = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(J))) = E
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = G
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 16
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
	j = aY
	goto i
j:
	K = 4
	W = *(*int32)(unsafe.Add(a, uint32(n+K)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = *(*int32)(unsafe.Add(a, uint32(W+K)))
	*(*int32)(unsafe.Add(a, uint32(X+K))) = Y
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+140)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+28)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+244)))
	o = Z
	L = ab
	e = ac
	ad = base.B2i32(ac == 2)
	p = aa
	goto k
l:
	if ad != 0 {
		ag = o
		s = L
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	a2 = *(*int32)(unsafe.Add(a, uint32(p+24)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2+12)))
	q = a1
	r = a3
	goto m
n:
	m.StepsLeft = b - 1
	a5 = Fn9166(m, e, q, r)
	a = m.M
	b = m.StepsLeft
	a6 = m.G1
	if a6 == 1 {
		E = q
		F = r
		G = e
		H = p
		I = 0
		goto a
	}
	af = a5
	goto o
q:
	ah = s + 8
	a9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	N = ah
	f = a9
	goto r
s:
	t = 0
	bb = m.G1
	if bb == 2 {
		goto M
	}
	d = f
	g = 27870608
	k = t
	ai = t
N:
	bk = m.G1
	if bk == 2 {
		goto O
	}
	O = t
P:
	br = m.G1
	if br != 0 {
		goto Q
	}
	h = base.B2i32(d == 0)
R:
	bs = m.G1
	if bs == 0 {
		goto S
	}
	al = t
	v = k
	w = h
T:
	bu = m.G1
	if bu == 0 {
		goto U
	}
V:
	bv = m.G1
	an = 0
	if base.B2i32(bv == an)|base.B2i32(O == an) != 0 {
		goto W
	}
X:
	bx = m.G1
	if bx == 0 {
		goto Y
	}
Z:
	by = m.G1
	if by == 0 {
		goto aa
	}
	x = v
	y = w
b:
	bA = m.G1
	if bA == 0 {
		goto ab
	}
	Q = g
ac:
	bC = m.G1
	if base.B2i32(bC == 0)|base.B2i32(O == 1) != 0 {
		goto ad
	}
ae:
	bE = m.G1
	if bE == 0 {
		goto af
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aw = 1
	bO = m.G1
	if bO == aw {
		E = N
		F = s
		G = e
		H = f
		I = aw
		goto a
	}
	c = av
	goto t
M:
	bc = m.G2
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = be - 16
	bf = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(bf)))
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	bh = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(u)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(u)+12))
	d = bg
	g = bh
	k = bj
	ai = bi
	goto N
e:
	bF = m.G2
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = au
	bH = m.G2
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bH))) = bJ + 4
	bK = m.G2
	z = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(z))) = d
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ar
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = as
	bL = m.G2
	bM = m.G2
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN + 16
	av = 0
	goto d
O:
	bl = m.G2
	bm = m.G2
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bl))) = bn - 4
	bo = m.G2
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	O = bq
	goto P
Q:
	h = ai
	goto R
S:
	if h != 0 {
		x = k
		y = h
		goto b
	}
	if d&3 != 0 {
		x = k
		y = h
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if bt&31 != 12 {
		x = k
		y = h
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+16)))
	ak = aj & -2
	al = ak
	v = aj
	w = ak
	goto T
U:
	P = al
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == P {
		goto Z
	}
	am = *(*int32)(unsafe.Add(a, uint32(P+52)))
	if am != 0 {
		P = am
		goto ag
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn5088(m, w, g)
	a = m.M
	b = m.StepsLeft
	bw = m.G1
	if bw == 1 {
		ar = g
		as = v
		at = w
		au = 0
		goto e
	}
	goto X
Y:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	ao = d + 20
	if v&1 != 0 {
		goto ah
	}
	bz = *(*int32)(unsafe.Add(a, uint32(ao)))
	ap = bz
ai:
	av = ap
	goto d
ah:
	ap = ao
	goto ai
ab:
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = bB
	goto ac
ad:
	m.StepsLeft = b - 1
	Fn5089(m, d, Q)
	a = m.M
	b = m.StepsLeft
	aq = 1
	bD = m.G1
	if bD == aq {
		ar = Q
		as = x
		at = y
		au = aq
		goto e
	}
	goto ae
af:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(c+160))))
	ax = 3
	A = base.B2i32(bQ&ax == ax)
	goto v
w:
	if A != 0 {
		aG = c
		aH = A
		aI = e
		goto F
	}
	bS = *(*int32)(unsafe.Add(a, uint32(c+24)))
	ay = bS + 16
	bT = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = bT | 2
	az = *(*int32)(unsafe.Add(a, uint32(c+192)))
	B = az
	C = base.B2i32(az == 0)
	goto x
y:
	if C != 0 {
		aA = C
		goto C
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c+196)))
	D = bV
	goto z
A:
	m.StepsLeft = b - 1
	m.T0[B].(func(*base.Module, int32))(m, D)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		E = c
		F = B
		G = D
		H = f
		I = 2
		goto a
	}
	goto B
D:
	aB = c + 160
	R = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	aC = 1
	if uint32(R&3-aC) <= uint32(aC) {
		goto aj
	}
ak:
	aD = f & -3
	if aD != 0 {
		goto c
	}
	aE = aD
	aF = R
	goto E
aj:
	bZ = R & 252
	*(*uint8)(unsafe.Add(a, uint32(aB))) = uint8(bZ)
	goto ak
G:
	b1 = *(*int32)(unsafe.Add(a, _consts[65]))
	S = b1
	goto H
I:
	m.StepsLeft = b - 1
	Fn5048(m, S, 25293846, 0)
	a = m.M
	b = m.StepsLeft
	b3 = m.G1
	if b3 == 1 {
		E = S
		F = aH
		G = aI
		H = f
		I = 3
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b
	return 2
}
func Fn10210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, I, J, K, L, N, k, O, P, Q, p, q, r, R, S, T int32
	var U, V, W, X, s, Y, Z, t, aa, ab, l, ac, u, v, d, c int32
	var e, ad, w, ae, af, x, y, f, i, z, ag, ah, ai, aj, ak, A int32
	var al, B, am, an, ao, ap, aq, C, g, D, E, j, n, F, ar, as int32
	var G, H, at, au, av, aw, ax, ay, o, az, aA, aB int32
	_ = am
	h = 0
	I = m.G1
	if I == 2 {
		goto d
	}
	p = h
	q = h
	r = h
e:
	R = m.G1
	if R == 2 {
		goto f
	}
	s = h
g:
	Y = m.G1
	if Y == 0 {
		goto h
	}
	v = l0
	d = p
	c = q
	e = r
i:
	ad = m.G1
	if ad == 0 {
		goto j
	}
k:
	al = m.G1
	B = 0
	if base.B2i32(al == B)|base.B2i32(s == B) != 0 {
		goto l
	}
a:
	ao = m.G1
	if ao == 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = m.G2
	K = m.G2
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(J))) = L - 12
	N = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(N)))
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	P = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+4))
	p = O
	q = Q
	r = P
	goto e
n:
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = m.G2
	aw = m.G2
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ax + 4
	ay = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = e
	az = m.G2
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(az))) = aB + 12
	m.StepsLeft = b
	return 0
f:
	S = m.G2
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(S))) = U - 4
	V = m.G2
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	s = X
	goto g
h:
	Z = m.G0
	t = Z - 16
	m.G0 = t
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if aa&32 != 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	l = ab
p:
	ac = *(*int32)(unsafe.Add(a, uint32(l+4)))
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	v = base.B2i32(u == 0)
	d = u
	c = t
	e = ac
	goto i
o:
	l = l1 + 12
	goto p
j:
	if v != 0 {
		goto a
	}
	w = 0
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+572))))
	if af&8 != w {
		goto k
	}
	x = d + 12
	y = d + 20
	f = w
	i = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z&8192 == 0 {
		goto r
	}
	if uint32(int32(uint32(z)>>15)&127) <= uint32(i) {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f+d+12)))
	if ak == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	A = x
s:
	*(*int32)(unsafe.Add(a, uint32(A+f))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
c:
	f = f + 4
	i = i + 1
	goto q
r:
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if ag <= i {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(y)))
	ai = *(*int32)(unsafe.Add(a, uint32(f+ah)))
	if ai == 2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	A = aj
	goto s
l:
	m.StepsLeft = b - 1
	am = Fn4046(m, d)
	a = m.M
	b = m.StepsLeft
	an = m.G1
	if an == 1 {
		goto n
	}
	goto a
m:
	if e == 0 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if ap&32 != 0 {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e+20)))
	C = aq
u:
	g = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = g + 12
	E = 0
	j = E
	n = E
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F&8192 == 0 {
		goto w
	}
	if uint32(int32(uint32(F)>>15)&127) <= uint32(j) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	G = D
x:
	H = 1
	*(*int32)(unsafe.Add(a, uint32(G+n))) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 12
	j = j + H
	n = n + 4
	goto v
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return 0
t:
	C = e + 12
	goto u
w:
	ar = *(*int32)(unsafe.Add(a, uint32(D)))
	if ar <= j {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	as = *(*int32)(unsafe.Add(a, uint32(g+20)))
	G = as
	goto x
}
func Fn10257(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	cA = Fn7637(m, d, 5, 25250488, 3377)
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
	cE = Fn9965(m, O)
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
	cI = *(*int32)(unsafe.Add(a, _consts[64]))
	aA = cI
	goto an
ao:
	m.StepsLeft = b - 1
	Fn5048(m, aA, 25250431, B)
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
	di = Fn5965(m)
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
	dl = Fn10673(m, k, 3633, S)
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
	dq = Fn10657(m, k, 3633)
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
	dX = Fn5993(m, aI, V, aK)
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
	et = *(*int32)(unsafe.Add(a, _consts[25]))
	Y = et
	goto a9
ba:
	m.StepsLeft = b - 1
	ev = Fn5614(m, Y, 8, 40)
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
	Fn10670(m, aa)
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
	e2 = Fn10674(m, aa, aO, ab)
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
	fx = Fn10654(m, ad, aR, 2)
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
	fL = Fn6002(m, ae, f, v)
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
	ak = 25196362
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
	f7 = Fn9377(m, ak, F)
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
	ga = *(*int32)(unsafe.Add(a, _consts[66]))
	am = ga
	goto bE
bF:
	m.StepsLeft = b - 1
	gc = Fn5052(m, am, al)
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
	gf = *(*int32)(unsafe.Add(a, _consts[67]))
	an = gf
	goto bI
bJ:
	m.StepsLeft = b - 1
	gh = Fn10673(m, H, an, aU)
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
	Fn5222(m, H)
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
func Fn10364(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var av, cc, cd, ce, cf, cg, t, ch, ci, cj, ck, ab, d, a3, aw, cl int32
	var c, cm, cn, co, cp, cq, cr, cs, n, ct, a4, u, cu, cv, cw, cx int32
	var cy, v, cz, cA, cB, cC, cD, e, w, x, a5, a6, cE, cF, cG, cH int32
	var cI, cJ, cK, ac, cL, cM, a7, o, y, cN, cO, a8, a9, ax, z, A int32
	var cP, ad, ay, az, cQ, ba, cR, cS, bb, cT, bc, cU, ae, cV, B, C int32
	var D, cW, bd, cX, cY, be, bf, bg, cZ, c0, c1, aA, c2, c3, c4, aB int32
	var aC, aD, aE, c5, c6, c7, c8, c9, da, E, db, dc, dd, bh, de, p int32
	var df, aF, dg, dh, di, af, bi, aG, dj, F, dk, dl, dm, dn, do, G int32
	var dp, dq, dr, ds, dt, f, H, I, bj, bk, du, dv, dw, dx, dy, dz int32
	var dA, ag, dB, dC, bl, q, J, dD, dE, bm, bn, aH, K, L, dF, ah int32
	var aI, aJ, dG, bo, dH, dI, bp, dJ, bq, dK, ai, dL, N, O, P, dM int32
	var br, dN, dO, bs, bt, bu, dP, dQ, dR, aK, dS, dT, dU, aL, aM, aN int32
	var aO, dV, dW, dX, dY, dZ, d0, Q, d1, d2, d3, bv, bw, d4, r, d5 int32
	var aj, d6, bx, by, bz, ak, d7, bA, d8, d9, ea, eb, ec, aP, ed, bB int32
	var ee, ef, eg, eh, ei, ej, ek, bC, el, bD, em, al, en, bE, bF, eo int32
	var ep, g, eq, bG, bH, bI, er, bJ, es, et, eu, ev, ew, ex, ey, aQ int32
	var ez, eA, eB, aR, eC, aS, eD, bK, bL, eE, bM, aT, s, eF, am, eG int32
	var bN, eH, bO, eI, eJ, eK, eL, eM, aU, eN, bP, eO, eP, eQ, eR, eS int32
	var eT, eU, bQ, eV, bR, eW, an, eX, bS, bT, eY, eZ, h, e0, bU, bV int32
	var bW, e1, bX, e2, e3, e4, e5, e6, e7, e8, aV, e9, fa, fb, aW, fc int32
	var aX, fd, bY, fe, bZ, ao, ff, fg, fh, fi, fj, fk, b0, fl, fm, ap int32
	var aY, fn, fo, fp, fq, fr, fs, ft, fu, b1, fv, fw, b2, fx, fy, fz int32
	var fA, fB, fC, fD, b3, fE, fF, fG, b4, fH, b5, R, fI, S, T, U int32
	var V, W, fJ, fK, fL, fM, fN, fO, X, fP, fQ, fR int32
	var fS, aq, b6, ar, as, Y, fT, fU, k, b7, b8, i, aZ, a0, b9, at int64
	var au, Z, fV, fW, l, ca, cb, j, a1, a2, aa int64
	av = 0
	cc = m.G1
	if cc == 2 {
		goto n
	}
	ab = l0
	d = l1
	aq = 0
	a3 = av
	aw = av
o:
	cl = m.G1
	if cl != 0 {
		goto p
	}
	c = 0
q:
	cm = m.G1
	if cm == 2 {
		goto r
	}
	n = av
s:
	ct = m.G1
	a4 = 0
	if base.B2i32(ct == a4)|base.B2i32(n == a4) != 0 {
		goto t
	}
	p = aw
u:
	df = m.G1
	if df != 0 {
		goto v
	}
	aF = base.B2i32(d == 0)
w:
	dg = m.G1
	if dg == 0 {
		goto x
	}
	aG = aF
y:
	dj = m.G1
	if base.B2i32(dj == 0)|base.B2i32(n == 1) != 0 {
		goto z
	}
	r = d
A:
	d5 = m.G1
	if d5 == 0 {
		goto B
	}
	aj = aG
	ar = aq
C:
	d6 = m.G1
	if d6 == 0 {
		goto D
	}
	ak = aj
	Y = ar
E:
	d7 = m.G1
	if base.B2i32(d7 == 0)|base.B2i32(n == 2) != 0 {
		goto F
	}
	aS = c
G:
	eD = m.G1
	if eD == 0 {
		aT = ak
		a0 = Y
		s = aS
		goto i
	}
	bK = ak
	aZ = Y
	bL = aS
H:
	eE = m.G1
	if eE != 0 {
		goto I
	}
	bM = base.I32_wrap_i64(aZ)
J:
	aT = bK
	a0 = aZ
	s = bM
i:
	eF = m.G1
	if eF == 0 {
		goto K
	}
	am = aT
	at = a0
L:
	eG = m.G1
	if eG == 0 {
		goto M
	}
	Z = at
N:
	eH = m.G1
	if base.B2i32(eH == 0)|base.B2i32(n == 3) != 0 {
		goto O
	}
	aX = r
P:
	fd = m.G1
	if fd == 0 {
		ao = aX
		a2 = Z
		goto j
	}
	bY = aX
	a1 = Z
Q:
	fe = m.G1
	if fe != 0 {
		goto R
	}
	bZ = base.I32_wrap_i64(a1)
S:
	ao = bZ
	a2 = a1
j:
	ff = m.G1
	if base.B2i32(ff == 0)|base.B2i32(n == 4) != 0 {
		goto T
	}
	b5 = s
U:
	R = b5
b:
	fI = m.G1
	if fI == 0 {
		goto V
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cd = m.G2
	ce = m.G2
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = cf - 24
	cg = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(cg)))
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	fS = *(*int64)(unsafe.Add(a, uint32(t)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(t)+16))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+20))
	ck = *(*int32)(unsafe.Add(a, uint32(t)+4))
	ab = ch
	d = ck
	aq = fS
	a3 = ci
	aw = cj
	goto o
a:
	fJ = m.G2
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	*(*int32)(unsafe.Add(a, uint32(fK))) = W
	fL = m.G2
	fM = m.G2
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fL))) = fN + 4
	fO = m.G2
	X = *(*int32)(unsafe.Add(a, uint32(fO)))
	*(*int32)(unsafe.Add(a, uint32(X))) = S
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = T
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = V
	fP = m.G2
	fQ = m.G2
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	*(*int32)(unsafe.Add(a, uint32(fP))) = fR + 24
	m.StepsLeft = b
	return 0
p:
	c = a3
	goto q
r:
	cn = m.G2
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cn))) = cp - 4
	cq = m.G2
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	n = cs
	goto s
t:
	u = 0
	cu = m.G1
	if cu == 2 {
		goto W
	}
	e = ab
	w = u
	x = u
	a5 = u
	a6 = u
X:
	cE = m.G1
	if cE == 2 {
		goto Y
	}
	ac = u
Z:
	cL = m.G1
	if cL == 0 {
		goto aa
	}
	o = a5
	y = a6
ab:
	cN = m.G1
	if cN == 0 {
		goto ac
	}
	ax = w
	z = x
	A = o
ad:
	cP = m.G1
	if cP == 0 {
		goto ae
	}
	az = ax
af:
	cQ = m.G1
	ba = 0
	if base.B2i32(cQ == ba)|base.B2i32(ac == ba) != 0 {
		goto ag
	}
ah:
	cS = m.G1
	if cS == 0 {
		goto ai
	}
	bb = az
aj:
	cT = m.G1
	if cT == 0 {
		goto ak
	}
	B = bb
	C = z
	D = A
c:
	cW = m.G1
	if base.B2i32(cW == 0)|base.B2i32(ac == 1) != 0 {
		goto al
	}
am:
	cY = m.G1
	if cY == 0 {
		goto an
	}
	be = B
	bf = C
	bg = D
ao:
	cZ = m.G1
	if cZ == 0 {
		goto ap
	}
	aA = be
aq:
	c2 = m.G1
	if base.B2i32(c2 == 0)|base.B2i32(ac == 2) != 0 {
		goto ar
	}
as:
	c4 = m.G1
	if c4 == 0 {
		goto at
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	de = m.G1
	if de == 1 {
		S = ab
		T = d
		aa = aq
		U = c
		V = aw
		W = 0
		goto a
	}
	p = bh
	goto u
W:
	cv = m.G2
	cw = m.G2
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cx - 20
	cy = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(cy)))
	cz = *(*int32)(unsafe.Add(a, uint32(v)))
	cA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(v)+16))
	e = cz
	w = cA
	x = cD
	a5 = cB
	a6 = cC
	goto X
d:
	c5 = m.G2
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	*(*int32)(unsafe.Add(a, uint32(c6))) = aE
	c7 = m.G2
	c8 = m.G2
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c9 + 4
	da = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(da)))
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = aD
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = aC
	db = m.G2
	dc = m.G2
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	*(*int32)(unsafe.Add(a, uint32(db))) = dd + 20
	bh = 0
	goto k
Y:
	cF = m.G2
	cG = m.G2
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cH - 4
	cI = m.G2
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ac = cK
	goto Z
aa:
	cM = m.G0
	a7 = cM - 16
	m.G0 = a7
	o = base.B2i32(e == 0)
	y = a7
	goto ab
ac:
	if o != 0 {
		B = w
		C = x
		D = o
		goto c
	}
	if e&3 != 0 {
		B = w
		C = x
		D = o
		goto c
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if cO&31 != 12 {
		B = w
		C = x
		D = o
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	a9 = a8 & -2
	ax = a9
	z = a8
	A = a9
	goto ad
ae:
	ad = ax
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad == 27867056 {
		bb = ad
		goto aj
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ad+52)))
	if ay != 0 {
		ad = ay
		goto au
	}
	az = ay
	goto af
ag:
	m.StepsLeft = b - 1
	Fn5088(m, A, 27867056)
	a = m.M
	b = m.StepsLeft
	cR = m.G1
	if cR == 1 {
		aB = az
		aC = z
		aD = A
		aE = 0
		goto d
	}
	goto ah
ai:
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	bc = e + 20
	if z&1 == 0 {
		goto av
	}
	ae = bc
aw:
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(ae+28))))
	if cV&14336 == 6144 {
		be = ae
		bf = z
		bg = A
		goto ao
	}
	m.G0 = y + 16
	bh = ae
	goto k
av:
	cU = *(*int32)(unsafe.Add(a, uint32(bc)))
	ae = cU
	goto aw
al:
	m.StepsLeft = b - 1
	Fn5089(m, e, 25267125)
	a = m.M
	b = m.StepsLeft
	bd = 1
	cX = m.G1
	if cX == bd {
		aB = B
		aC = C
		aD = D
		aE = bd
		goto d
	}
	goto am
an:
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	c0 = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	c1 = Fn7591(m, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(y))) = c1
	aA = c0
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn5048(m, aA, 25386467, y)
	a = m.M
	b = m.StepsLeft
	c3 = m.G1
	if c3 == 1 {
		aB = aA
		aC = bf
		aD = bg
		aE = 2
		goto d
	}
	goto as
at:
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aF = ab
	goto w
x:
	if aF != 0 {
		R = c
		goto b
	}
	if d&3 != 0 {
		R = c
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, uint32(d)))
	if dh&31 != 12 {
		R = c
		goto b
	}
	di = *(*int32)(unsafe.Add(a, uint32(d+16)))
	af = di & -2
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af == 27867056 {
		goto ay
	}
	bi = *(*int32)(unsafe.Add(a, uint32(af+52)))
	if bi != 0 {
		af = bi
		goto ax
	}
	R = c
	goto b
ay:
	aG = af
	goto y
z:
	F = 0
	dk = m.G1
	if dk == 2 {
		goto az
	}
	f = d
	H = F
	I = F
	bj = F
	bk = F
aA:
	du = m.G1
	if du == 2 {
		goto aB
	}
	ag = F
aC:
	dB = m.G1
	if dB == 0 {
		goto aD
	}
	q = bj
	J = bk
aE:
	dD = m.G1
	if dD == 0 {
		goto aF
	}
	aH = H
	K = I
	L = q
aG:
	dF = m.G1
	if dF == 0 {
		goto aH
	}
	aJ = aH
aI:
	dG = m.G1
	bo = 0
	if base.B2i32(dG == bo)|base.B2i32(ag == bo) != 0 {
		goto aJ
	}
aK:
	dI = m.G1
	if dI == 0 {
		goto aL
	}
	bp = aJ
aM:
	dJ = m.G1
	if dJ == 0 {
		goto aN
	}
	N = bp
	O = K
	P = L
e:
	dM = m.G1
	if base.B2i32(dM == 0)|base.B2i32(ag == 1) != 0 {
		goto aO
	}
aP:
	dO = m.G1
	if dO == 0 {
		goto aQ
	}
	bs = N
	bt = O
	bu = P
aR:
	dP = m.G1
	if dP == 0 {
		goto aS
	}
	aK = bs
aT:
	dS = m.G1
	if base.B2i32(dS == 0)|base.B2i32(ag == 2) != 0 {
		goto aU
	}
aV:
	dU = m.G1
	if dU == 0 {
		goto aW
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	bw = 1
	d4 = m.G1
	if d4 == bw {
		S = aG
		T = d
		aa = aq
		U = c
		V = p
		W = bw
		goto a
	}
	r = bv
	goto A
az:
	dl = m.G2
	dm = m.G2
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dn - 20
	do = m.G2
	G = *(*int32)(unsafe.Add(a, uint32(do)))
	dp = *(*int32)(unsafe.Add(a, uint32(G)))
	dq = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(G)+12))
	dt = *(*int32)(unsafe.Add(a, uint32(G)+16))
	f = dp
	H = dq
	I = dt
	bj = dr
	bk = ds
	goto aA
f:
	dV = m.G2
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dW))) = aO
	dX = m.G2
	dY = m.G2
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dX))) = dZ + 4
	d0 = m.G2
	Q = *(*int32)(unsafe.Add(a, uint32(d0)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = f
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = aM
	d1 = m.G2
	d2 = m.G2
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = d3 + 20
	bv = 0
	goto l
aB:
	dv = m.G2
	dw = m.G2
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	*(*int32)(unsafe.Add(a, uint32(dv))) = dx - 4
	dy = m.G2
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	ag = dA
	goto aC
aD:
	dC = m.G0
	bl = dC - 16
	m.G0 = bl
	q = base.B2i32(f == 0)
	J = bl
	goto aE
aF:
	if q != 0 {
		N = H
		O = I
		P = q
		goto e
	}
	if f&3 != 0 {
		N = H
		O = I
		P = q
		goto e
	}
	dE = *(*int32)(unsafe.Add(a, uint32(f)))
	if dE&31 != 12 {
		N = H
		O = I
		P = q
		goto e
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bn = bm & -2
	aH = bn
	K = bm
	L = bn
	goto aG
aH:
	ah = aH
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 27867056 {
		bp = ah
		goto aM
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ah+52)))
	if aI != 0 {
		ah = aI
		goto aX
	}
	aJ = aI
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn5088(m, L, 27867056)
	a = m.M
	b = m.StepsLeft
	dH = m.G1
	if dH == 1 {
		aL = aJ
		aM = K
		aN = L
		aO = 0
		goto f
	}
	goto aK
aL:
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	bq = f + 20
	if K&1 == 0 {
		goto aY
	}
	ai = bq
aZ:
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(ai+28))))
	if dL&14336 == 6144 {
		bs = ai
		bt = K
		bu = L
		goto aR
	}
	m.G0 = J + 16
	bv = ai
	goto l
aY:
	dK = *(*int32)(unsafe.Add(a, uint32(bq)))
	ai = dK
	goto aZ
aO:
	m.StepsLeft = b - 1
	Fn5089(m, f, 25267125)
	a = m.M
	b = m.StepsLeft
	br = 1
	dN = m.G1
	if dN == br {
		aL = N
		aM = O
		aN = P
		aO = br
		goto f
	}
	goto aP
aQ:
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	dQ = *(*int32)(unsafe.Add(a, _consts[64]))
	m.StepsLeft = b - 1
	dR = Fn7591(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J))) = dR
	aK = dQ
	goto aT
aU:
	m.StepsLeft = b - 1
	Fn5048(m, aK, 25386467, J)
	a = m.M
	b = m.StepsLeft
	dT = m.G1
	if dT == 1 {
		aL = aK
		aM = bt
		aN = bu
		aO = 2
		goto f
	}
	goto aV
aW:
	base.Wasm_trap_unreachable()
	for {
	}
B:
	b6 = *(*int64)(unsafe.Add(a, uint32(p)))
	aj = base.B2i32(b6&1 == 0)
	ar = b6
	goto C
D:
	if aj != 0 {
		bK = aj
		aZ = ar
		bL = c
		goto H
	}
	as = ar >> 1
	bx = base.B2i32(2147483647 < uint64(as+1073741824))
	if bx != 0 {
		ak = bx
		Y = as
		goto E
	}
	by = 1
	bz = base.I32_wrap_i64(as) << (uint(by) % 32)
	aT = bz
	a0 = as
	s = bz | by
	goto i
F:
	bA = 0
	d8 = m.G1
	if d8 == 2 {
		goto a0
	}
	k = Y
	bB = bA
	b7 = 0
a1:
	ee = m.G1
	if ee == 2 {
		goto a2
	}
	bC = bA
a3:
	el = m.G1
	if el == 0 {
		goto a4
	}
	al = bB
	i = b7
a5:
	en = m.G1
	bE = 0
	if base.B2i32(en == bE)|base.B2i32(bC == bE) != 0 {
		goto a6
	}
	g = al
a7:
	eq = m.G1
	if eq == 0 {
		goto a8
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	eC = m.G1
	if eC == 1 {
		S = ak
		T = r
		aa = Y
		U = c
		V = p
		W = 2
		goto a
	}
	aS = aR
	goto G
a0:
	d9 = m.G2
	ea = m.G2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	*(*int32)(unsafe.Add(a, uint32(d9))) = eb - 20
	ec = m.G2
	aP = *(*int32)(unsafe.Add(a, uint32(ec)))
	fT = *(*int64)(unsafe.Add(a, uint32(aP)))
	fU = *(*int64)(unsafe.Add(a, uint32(aP)+12))
	ed = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	k = fT
	bB = ed
	b7 = fU
	goto a1
a9:
	et = m.G2
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(eu))) = 0
	ev = m.G2
	ew = m.G2
	ex = *(*int32)(unsafe.Add(a, uint32(ew)))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ex + 4
	ey = m.G2
	aQ = *(*int32)(unsafe.Add(a, uint32(ey)))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = k
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(aQ)+12)) = i
	ez = m.G2
	eA = m.G2
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	*(*int32)(unsafe.Add(a, uint32(ez))) = eB + 20
	aR = 0
	goto g
a2:
	ef = m.G2
	eg = m.G2
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	*(*int32)(unsafe.Add(a, uint32(ef))) = eh - 4
	ei = m.G2
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	bC = ek
	goto a3
a4:
	if !(uint64(k+1073741824) <= 2147483647) {
		b8 = k >> 63
		em = *(*int32)(unsafe.Add(a, _consts[16]))
		al = em
		i = b8 ^ k - b8
		goto a5
	}
	bD = 1
	aR = base.I32_wrap_i64(k)<<(uint(bD)%32) | bD
	goto g
a6:
	bF = 1
	m.StepsLeft = b - 1
	eo = Fn4186(m, al, 2, bF)
	a = m.M
	b = m.StepsLeft
	ep = m.G1
	if ep == bF {
		goto a9
	}
	g = eo
	goto a7
a8:
	bG = *(*int32)(unsafe.Add(a, uint32(g)))
	if bG&16384 != 0 {
		goto ba
	}
	er = *(*int32)(unsafe.Add(a, uint32(g+16)))
	*(*int64)(unsafe.Add(a, uint32(er))) = i
	if 4294967296 <= uint64(i) {
		goto bb
	}
	bJ = base.B2i32(base.I32_wrap_i64(i) != 0)
bc:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = bJ
bd:
	if k < 0 {
		goto be
	}
bf:
	aR = g
	goto g
ba:
	*(*int64)(unsafe.Add(a, uint32(g+12))) = i
	if base.I32_wrap_i64(i) != 0 {
		goto bg
	}
	bH = 0
bh:
	if 4294967296 <= uint64(i) {
		goto bi
	}
	bI = bH
bj:
	*(*int32)(unsafe.Add(a, uint32(g))) = bG&-16744449 | bI
	goto bd
bg:
	bH = 32768
	goto bh
bi:
	bI = 65536
	goto bj
bb:
	bJ = 2
	goto bc
be:
	es = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = es & -8193
	goto bf
I:
	bM = bL
	goto J
K:
	b9 = *(*int64)(unsafe.Add(a, uint32(r)))
	am = base.B2i32(b9&1 == 0)
	at = b9
	goto L
M:
	if am != 0 {
		bY = r
		a1 = at
		goto Q
	}
	au = at >> 1
	if !(uint64(au+1073741824) <= 2147483647) {
		Z = au
		goto N
	}
	bN = 1
	ao = base.I32_wrap_i64(au)<<(uint(bN)%32) | bN
	a2 = au
	goto j
O:
	bO = 0
	eI = m.G1
	if eI == 2 {
		goto bk
	}
	l = Z
	bP = bO
	ca = 0
bl:
	eO = m.G1
	if eO == 2 {
		goto bm
	}
	bQ = bO
bn:
	eV = m.G1
	if eV == 0 {
		goto bo
	}
	an = bP
	j = ca
bp:
	eX = m.G1
	bS = 0
	if base.B2i32(eX == bS)|base.B2i32(bQ == bS) != 0 {
		goto bq
	}
	h = an
br:
	e0 = m.G1
	if e0 == 0 {
		goto bs
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	fc = m.G1
	if fc == 1 {
		S = am
		T = r
		aa = Z
		U = s
		V = p
		W = 3
		goto a
	}
	aX = aW
	goto P
bk:
	eJ = m.G2
	eK = m.G2
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eL - 20
	eM = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(eM)))
	fV = *(*int64)(unsafe.Add(a, uint32(aU)))
	fW = *(*int64)(unsafe.Add(a, uint32(aU)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	l = fV
	bP = eN
	ca = fW
	goto bl
bt:
	e3 = m.G2
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	*(*int32)(unsafe.Add(a, uint32(e4))) = 0
	e5 = m.G2
	e6 = m.G2
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)))
	*(*int32)(unsafe.Add(a, uint32(e5))) = e7 + 4
	e8 = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(e8)))
	*(*int64)(unsafe.Add(a, uint32(aV))) = l
	*(*int32)(unsafe.Add(a, uint32(aV)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(aV)+12)) = j
	e9 = m.G2
	fa = m.G2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fb + 20
	aW = 0
	goto h
bm:
	eP = m.G2
	eQ = m.G2
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eR - 4
	eS = m.G2
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	bQ = eU
	goto bn
bo:
	if !(uint64(l+1073741824) <= 2147483647) {
		cb = l >> 63
		eW = *(*int32)(unsafe.Add(a, _consts[16]))
		an = eW
		j = cb ^ l - cb
		goto bp
	}
	bR = 1
	aW = base.I32_wrap_i64(l)<<(uint(bR)%32) | bR
	goto h
bq:
	bT = 1
	m.StepsLeft = b - 1
	eY = Fn4186(m, an, 2, bT)
	a = m.M
	b = m.StepsLeft
	eZ = m.G1
	if eZ == bT {
		goto bt
	}
	h = eY
	goto br
bs:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if bU&16384 != 0 {
		goto bu
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*int64)(unsafe.Add(a, uint32(e1))) = j
	if 4294967296 <= uint64(j) {
		goto bv
	}
	bX = base.B2i32(base.I32_wrap_i64(j) != 0)
bw:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = bX
bx:
	if l < 0 {
		goto by
	}
bz:
	aW = h
	goto h
bu:
	*(*int64)(unsafe.Add(a, uint32(h+12))) = j
	if base.I32_wrap_i64(j) != 0 {
		goto bA
	}
	bV = 0
bB:
	if 4294967296 <= uint64(j) {
		goto bC
	}
	bW = bV
bD:
	*(*int32)(unsafe.Add(a, uint32(h))) = bU&-16744449 | bW
	goto bx
bA:
	bV = 32768
	goto bB
bC:
	bW = 65536
	goto bD
bv:
	bX = 2
	goto bw
by:
	e2 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e2 & -8193
	goto bz
R:
	bZ = bY
	goto S
T:
	fg = m.G1
	if fg == 2 {
		goto bE
	}
	ap = s
	aY = ao
bF:
	fn = m.G1
	fo = m.G1
	if fo == 2 {
		goto bG
	}
	b1 = 0
bH:
	if base.B2i32(fn == 0)|base.B2i32(b1 == 0) != 0 {
		goto bI
	}
	b2 = ap
bJ:
	fx = m.G1
	if fx == 0 {
		goto bK
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	fH = m.G1
	if fH == 1 {
		S = am
		T = ao
		aa = a2
		U = s
		V = p
		W = 4
		goto a
	}
	b5 = b4
	goto U
bE:
	fh = m.G2
	fi = m.G2
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	*(*int32)(unsafe.Add(a, uint32(fh))) = fj - 8
	fk = m.G2
	b0 = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = *(*int32)(unsafe.Add(a, uint32(b0)))
	fm = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	ap = fl
	aY = fm
	goto bF
bL:
	fy = m.G2
	fz = *(*int32)(unsafe.Add(a, uint32(fy)))
	*(*int32)(unsafe.Add(a, uint32(fz))) = 0
	fA = m.G2
	fB = m.G2
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	*(*int32)(unsafe.Add(a, uint32(fA))) = fC + 4
	fD = m.G2
	b3 = *(*int32)(unsafe.Add(a, uint32(fD)))
	*(*int32)(unsafe.Add(a, uint32(b3))) = ap
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = aY
	fE = m.G2
	fF = m.G2
	fG = *(*int32)(unsafe.Add(a, uint32(fF)))
	*(*int32)(unsafe.Add(a, uint32(fE))) = fG + 8
	b4 = 0
	goto m
bG:
	fp = m.G2
	fq = m.G2
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fr - 4
	fs = m.G2
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)))
	b1 = fu
	goto bH
bI:
	m.StepsLeft = b - 1
	fv = Fn7585(m, ap, aY)
	a = m.M
	b = m.StepsLeft
	fw = m.G1
	if fw == 1 {
		goto bL
	}
	b2 = fv
	goto bJ
bK:
	b4 = b2
	goto m
V:
	m.StepsLeft = b
	return R
}
func Fn10481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	bl = Fn4591(m)
	a = m.M
	b = m.StepsLeft
	P = bk
	Q = bl
	goto S
T:
	m.StepsLeft = b - 1
	bn = Fn9485(m, P, w, O, Q)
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
	bD = int32(*(*uint16)(unsafe.Add(a, _consts[68])))
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(bD)
	b2 = *(*int64)(unsafe.Add(a, _consts[69]))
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
	Fn9526(m, c, t)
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
	Fn10572(m, c)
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
	bM = Fn7234(m, c)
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
func Fn10492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bh = *(*int32)(unsafe.Add(a, _consts[70]))
	k = bh
	goto p
q:
	m.StepsLeft = b - 1
	bj = Fn5986(m, c, k)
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
	bm = Fn10463(m, h, e, i)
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
	bH = Fn4573(m, J)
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
	bK = *(*int32)(unsafe.Add(a, _consts[19]))
	if bK <= ao {
		S = 0
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(ao<<4)+uint32(_consts[20])))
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
	b2 = Fn10489(m, g, y, z, K)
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
	Fn5812(m, cq, ay)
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
	Fn10470(m, aa)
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
	Fn5812(m, aH, cA-aH)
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
	Fn5812(m, aJ, cD-aJ)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(d+48)))
	cF = *(*int32)(unsafe.Add(a, uint32(d+56)))
	m.StepsLeft = b - 1
	Fn5812(m, cE, cF*24)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5812(m, d, 108)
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
	ac = 25246775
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
	Fn5076(m, ac, N)
	a = m.M
	b = m.StepsLeft
	c9 = m.G1
	if c9 == 1 {
		goto aF
	}
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn5079(m)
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
	dn = Fn10463(m, O, ad, ae)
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
func Fn10642(m *base.Module, l0 int32) int32 {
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
	bd = *(*int32)(unsafe.Add(a, _consts[71]))
	t = bd
	u = ae
	goto R
S:
	if t == 0 {
		goto Y
	}
	bf = *(*int32)(unsafe.Add(a, _consts[72]))
	if bf == 0 {
		J = t
		goto d
	}
	m.StepsLeft = b - 1
	af = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = af
	v = af
	goto T
Y:
	J = 28490624
	goto d
U:
	m.StepsLeft = b - 1
	bh = Fn11159(m, v)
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
	bB = Fn9395(m, n, y, o)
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
	bL = Fn8438(m, c, p, 0, E, P)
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
func Fn10654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, aE, aF, aG, aH, aI, k, aJ, aK, aL, aM, aN, aO, c, g, d int32
	var U, V, n, aP, aQ, aR, aS, aT, aU, aV, r, aW, aX, W, A, e int32
	var aY, aZ, s, a0, X, a1, B, C, Y, Z, aa, a2, ab, ac, a3, D int32
	var ad, ae, a4, a5, af, ag, t, E, a6, ah, a7, a8, f, a9, F, ai int32
	var ba, G, H, u, bb, aj, v, w, bc, bd, ak, be, I, bf, bg, al int32
	var J, K, bh, h, x, o, y, am, bi, an, ao, p, ap, aq, ar, bj int32
	var as, at, au, av, L, bk, aw, ax, ay, az, aA, bl, bm, aB, bn, i int32
	var bo, bp, z, N, O, bq, br, bs, aC, j, bt, P, Q, R, S, bu int32
	var bv, bw, bx, by, bz, l, bA, bB, bC int32
	var T, aD int64
	q = 0
	aE = m.G1
	if aE == 2 {
		goto i
	}
	c = l0
	g = l1
	d = l2
	U = q
	V = q
	n = q
j:
	aP = m.G1
	if aP == 2 {
		goto k
	}
	r = q
l:
	aW = m.G1
	if aW == 0 {
		goto m
	}
	A = U
	e = V
n:
	aY = m.G1
	if aY == 0 {
		goto o
	}
	s = A
p:
	a0 = m.G1
	if a0 == 0 {
		goto q
	}
	E = s
r:
	a6 = m.G1
	ah = 0
	if base.B2i32(a6 == ah)|base.B2i32(r == ah) != 0 {
		goto s
	}
	f = c
t:
	a9 = m.G1
	if a9 == 0 {
		goto u
	}
	H = E
	u = n
v:
	bb = m.G1
	if bb == 0 {
		goto w
	}
	v = f
	w = H
x:
	bc = m.G1
	if base.B2i32(bc == 0)|base.B2i32(r == 1) != 0 {
		goto y
	}
	I = v
z:
	bf = m.G1
	if bf == 0 {
		goto A
	}
	J = I
	K = w
B:
	bh = m.G1
	if bh == 0 {
		goto C
	}
	z = J
	N = K
	O = u
f:
	bq = m.G1
	if base.B2i32(bq == 0)|base.B2i32(r == 2) != 0 {
		goto D
	}
	aC = d
E:
	j = aC
a:
	bt = m.G1
	if bt == 0 {
		goto F
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aF = m.G2
	aG = m.G2
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aH - 24
	aI = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	aK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(k)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = aJ
	g = aO
	d = aK
	U = aL
	V = aM
	n = aN
	goto j
c:
	bu = m.G2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int32)(unsafe.Add(a, uint32(bv))) = S
	bw = m.G2
	bx = m.G2
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = by + 4
	bz = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = R
	bA = m.G2
	bB = m.G2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bC + 24
	m.StepsLeft = b
	return 0
k:
	aQ = m.G2
	aR = m.G2
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aS - 4
	aT = m.G2
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	r = aV
	goto l
m:
	aX = m.G0
	W = aX - 16
	m.G0 = W
	A = base.B2i32(c == 0)
	e = W
	goto n
o:
	if A != 0 {
		j = d
		goto a
	}
	if c&3 != 0 {
		j = d
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	s = base.B2i32(aZ&30 != 2)
	goto p
q:
	if s != 0 {
		t = s
		goto d
	}
	T = *(*int64)(unsafe.Add(a, uint32(c+80)))
	if T == 0 {
		goto G
	}
	a3 = m.G0
	D = a3 - 16
	m.G0 = D
	ad = *(*int32)(unsafe.Add(a, _consts[14]))
	if ad == 0 {
		goto H
	}
	af = ad
I:
	aD = *(*int64)(unsafe.Add(a, uint32(af+8)))
	m.G0 = D + 16
	ag = base.B2i32(base.B2i32(T == aD) == 0)
	if base.B2i32(T == aD) == 0 {
		z = c
		N = ag
		O = n
		goto f
	}
	t = ag
d:
	E = t
	goto r
G:
	X = *(*int32)(unsafe.Add(a, _consts[14]))
	if X != 0 {
		t = X
		goto d
	}
	a1 = m.G0
	B = 16
	C = a1 - B
	m.G0 = C
	m.StepsLeft = b - 1
	Y = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(Y+28)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	a2 = *(*int32)(unsafe.Add(a, uint32(Z+B)))
	ab = *(*int32)(unsafe.Add(a, uint32(a2+32)))
	m.G0 = C + B
	ac = base.B2i32(ab == aa)
	if ab == aa {
		t = ac
		goto d
	}
	z = c
	N = ac
	O = n
	goto f
H:
	m.StepsLeft = b - 1
	ae = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = ae
	a4 = *(*int32)(unsafe.Add(a, uint32(ae+28)))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4+12)))
	af = a5
	goto I
s:
	m.StepsLeft = b - 1
	a7 = Fn10641(m, c)
	a = m.M
	b = m.StepsLeft
	a8 = m.G1
	if a8 == 1 {
		P = c
		Q = E
		R = n
		S = 0
		goto c
	}
	f = a7
	goto t
u:
	if f == 0 {
		j = d
		goto a
	}
	if f&3 != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F&31 != 26 {
		goto e
	}
	if F&127002 == 53274 {
		goto e
	}
	if F&131072 != 0 {
		goto J
	}
	ai = 1610612736
K:
	G = ai
L:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	H = G
	u = base.B2i32(G&67108864 == 0)
	goto v
e:
	ba = *(*int32)(unsafe.Add(a, uint32(f+8)))
	G = ba
	goto L
J:
	ai = 1879048193
	goto K
w:
	if u != 0 {
		J = f
		K = H
		goto B
	}
	aj = 12
	v = f + aj
	w = e + aj
	goto x
y:
	m.StepsLeft = b - 1
	bd = Fn9395(m, v, g, w)
	a = m.M
	b = m.StepsLeft
	ak = 1
	be = m.G1
	if be == ak {
		P = v
		Q = w
		R = u
		S = ak
		goto c
	}
	I = bd
	goto z
A:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if I != 0 {
		goto M
	}
	al = d
N:
	j = al
	goto a
M:
	al = bg
	goto N
C:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(h)
	if 174 < uint32(g) {
		goto O
	}
	x = g
P:
	o = *(*int32)(unsafe.Add(a, _consts[73]))
	y = o + K&524287*20
	am = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if am == 0 {
		goto g
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(y+16))))
	if uint32(bi) < 10 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, _consts[74]))
	ao = an + am<<4 - 16
	if ao == 0 {
		i = h
		goto b
	}
	p = ao
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if x != ap {
		goto R
	}
	bj = *(*int32)(unsafe.Add(a, uint32(p+4)))
	az = o + bj&524287*20
S:
	aA = 20
	bl = base.I32_div_s(az-o, aA)
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(o+bl&524287*aA+16))))
	aB = 1
	bn = bm - aB
	*(*uint8)(unsafe.Add(a, uint32(e+11))) = uint8(bn)
	i = aB
b:
	if i == 0 {
		j = d
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e)+11)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo<<2+J+12)))
	j = bp
	goto a
O:
	x = int32(uint32(g) >> 4)
	goto P
g:
	au = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if au == 524287 {
		i = h
		goto b
	}
	av = au
	L = y
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if bk == x {
		az = L
		goto S
	}
	aw = 524287
	ax = o + av&aw*20
	ay = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	if ay != aw {
		av = ay
		L = ax
		goto T
	}
	i = h
	goto b
U:
	i = h
	goto b
h:
	at = an + as<<4 - 16
	if at != 0 {
		p = at
		goto Q
	}
	goto U
R:
	if uint32(x) < uint32(ap) {
		goto V
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if ar != 0 {
		as = ar
		goto h
	}
	i = h
	goto b
V:
	aq = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if aq == 0 {
		i = h
		goto b
	}
	as = aq
	goto h
D:
	m.StepsLeft = b - 1
	br = Fn10655(m, z, g, d)
	a = m.M
	b = m.StepsLeft
	bs = m.G1
	if bs == 1 {
		P = z
		Q = N
		R = O
		S = 2
		goto c
	}
	aC = br
	goto E
F:
	m.G0 = e + 16
	m.StepsLeft = b
	return j
}
func Fn10870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 4982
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
	bk = Fn3983(m, D)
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
	bp = Fn3998(m, i, s, u)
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
	bu = Fn3999(m, i)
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
	bA = Fn5965(m)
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
	bT = Fn10951(m, x, X, K)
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
func Fn10921(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, aJ, aK, aL, aM, aN, d, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var i, ab, ac, ad, F, G, H, I, J, aX, aY, aZ, a0, a1, a2, a3 int32
	var p, a4, a5, ae, a6, a7, q, r, f, a8, s, a9, af, j, ba, bb int32
	var bc, bd, be, t, bf, bg, bh, bi, u, ag, ah, ai, bj, bk, bl, bm int32
	var bn, bo, bp, aj, bq, br, K, ak, al, am, an, ao, bs, v, bt, ap int32
	var w, aq, x, bu, ar, bv, as, at, au, av, aw, bw, L, N, bx, ax int32
	var O, by, bz, bA, bB, bC, bD, bE, bF, y, bG, bH, bI, bJ, ay, bK int32
	var z, az, bL, bM, k, bN, aA, aB, aC, bO, h, A, B, l, C, n int32
	var D, bP, aD, o, bQ, bR, aE, bS, P, bT, bU, aF, E, aG, Q, bV int32
	var R, bW, bX, bY, bZ, b0, g, b1, aH, b2, b3, S, b4, aI, b5, T int32
	var U, V, W, X, Y, Z, aa, b6, b7, b8, b9, ca, cb, e, cc, cd int32
	var ce int32
	c = 0
	aJ = m.G1
	if aJ == 2 {
		goto h
	}
	i = l0
	ab = c
	ac = c
	ad = c
	F = c
	G = c
	H = c
	I = c
	J = c
i:
	aX = m.G1
	if aX == 2 {
		goto j
	}
	p = c
k:
	a4 = m.G1
	if a4 == 0 {
		goto l
	}
	q = ab
	r = ac
	f = ad
m:
	a8 = m.G1
	if a8 == 0 {
		goto n
	}
	s = q
o:
	a9 = m.G1
	af = 0
	if base.B2i32(a9 == af)|base.B2i32(p == af) != 0 {
		goto p
	}
q:
	ay = s
r:
	bK = m.G1
	if bK == 0 {
		goto s
	}
	h = ay
	A = r
	B = F
	l = G
	C = H
	n = I
	D = J
t:
	bP = m.G1
	if bP == 0 {
		goto u
	}
	o = B
v:
	bQ = m.G1
	if base.B2i32(bQ == 0)|base.B2i32(p == 1) != 0 {
		goto w
	}
	P = l
x:
	bT = m.G1
	if bT == 0 {
		goto y
	}
	aF = h
z:
	E = aF
	aG = o
	Q = P
A:
	bV = m.G1
	if bV == 0 {
		goto B
	}
	R = A
C:
	bW = m.G1
	if bW == 0 {
		goto D
	}
E:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(p == 2) != 0 {
		goto F
	}
a:
	bZ = m.G1
	if bZ == 0 {
		goto G
	}
H:
	m.StepsLeft = b
	return
h:
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM - 36
	aN = m.G2
	d = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = aO
	ab = aW
	ac = aP
	ad = aQ
	F = aR
	G = aV
	H = aS
	I = aT
	J = aU
	goto i
b:
	b6 = m.G2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b7))) = aa
	b8 = m.G2
	b9 = m.G2
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = ca + 4
	cb = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(cb)))
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = Y
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = Z
	cc = m.G2
	cd = m.G2
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = ce + 36
	m.StepsLeft = b
	return
j:
	aY = m.G2
	aZ = m.G2
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = a0 - 4
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	p = a3
	goto k
l:
	a5 = m.G0
	ae = a5 - 16
	m.G0 = ae
	a6 = *(*int32)(unsafe.Add(a, _consts[6]))
	a7 = *(*int32)(unsafe.Add(a, _consts[14]))
	q = a7
	r = a6
	f = ae
	goto m
n:
	if q != 0 {
		ay = q
		goto r
	}
	s = f + 12
	goto o
p:
	j = 0
	ba = m.G1
	if ba == 2 {
		goto I
	}
	u = s
	ag = j
	ah = j
	ai = j
J:
	bj = m.G1
	if bj == 2 {
		goto K
	}
	aj = j
L:
	bq = m.G1
	if bq == 0 {
		goto M
	}
	ap = j
	w = ag
	aq = ah
	x = ai
N:
	bu = m.G1
	if bu == 0 {
		goto O
	}
	N = aq
P:
	bx = m.G1
	ax = 0
	if base.B2i32(bx == ax)|base.B2i32(aj == ax) != 0 {
		goto Q
	}
c:
	bz = m.G1
	if bz == 0 {
		goto R
	}
d:
	bJ = m.G1
	if bJ == 1 {
		T = s
		U = r
		V = F
		W = G
		X = H
		Y = I
		Z = J
		aa = 0
		goto b
	}
	goto q
I:
	bb = m.G2
	bc = m.G2
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bd - 16
	be = m.G2
	t = *(*int32)(unsafe.Add(a, uint32(be)))
	bf = *(*int32)(unsafe.Add(a, uint32(t)))
	bg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(t)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(t)+12))
	u = bf
	ag = bi
	ah = bg
	ai = bh
	goto J
S:
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = O
	bC = m.G2
	bD = m.G2
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bE + 4
	bF = m.G2
	y = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(y))) = u
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = w
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 16
	goto d
K:
	bk = m.G2
	bl = m.G2
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = bm - 4
	bn = m.G2
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	aj = bp
	goto L
M:
	br = m.G0
	K = br - 16
	m.G0 = K
	ak = *(*int32)(unsafe.Add(a, _consts[6]))
	al = *(*int32)(unsafe.Add(a, _consts[14]))
	if al != 0 {
		v = al
		goto e
	}
	m.StepsLeft = b - 1
	am = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = am
	an = 0
	ao = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if ao == an {
		v = an
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ao+12)))
	v = bs
e:
	bt = *(*int32)(unsafe.Add(a, uint32(ak+44)))
	ap = base.B2i32(v != bt)
	w = K
	aq = v
	x = ak
	goto N
O:
	if ap == 0 {
		goto T
	}
	at = *(*int32)(unsafe.Add(a, _consts[14]))
	if at != 0 {
		L = at
		goto f
	}
	m.StepsLeft = b - 1
	au = Fn11105(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = au
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(au+28)))
	if aw == av {
		L = av
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	L = bw
f:
	N = L
	goto P
T:
	ar = x + 48
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bv + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	goto c
Q:
	O = 0
	m.StepsLeft = b - 1
	Fn11449(m, N, x, O, O, u)
	a = m.M
	b = m.StepsLeft
	by = m.G1
	if by == 1 {
		goto S
	}
	goto c
R:
	m.G0 = w + 16
	goto d
s:
	z = *(*int32)(unsafe.Add(a, uint32(r+716)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = z
	az = z + 20
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(z+16))))
	if bL&1 == 0 {
		goto U
	}
	k = az
V:
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	aA = k + 4
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = k + 8
	bO = *(*int32)(unsafe.Add(a, uint32(aC)))
	h = aB
	A = k
	B = base.B2i32(aB != bO)
	l = bN
	C = z
	n = aA
	D = aC
	goto t
U:
	bM = *(*int32)(unsafe.Add(a, uint32(az)))
	k = bM
	goto V
u:
	if B != 0 {
		E = h
		aG = B
		Q = l
		goto A
	}
	if h != 0 {
		goto W
	}
	aD = 16
X:
	o = aD
	goto v
W:
	aD = h << 1
	goto X
w:
	m.StepsLeft = b - 1
	bR = Fn5810(m, l, o, 4, h)
	a = m.M
	b = m.StepsLeft
	aE = 1
	bS = m.G1
	if bS == aE {
		T = h
		U = A
		V = o
		W = l
		X = C
		Y = n
		Z = D
		aa = aE
		goto b
	}
	P = bR
	goto x
y:
	*(*int32)(unsafe.Add(a, uint32(D))) = o
	*(*int32)(unsafe.Add(a, uint32(A))) = P
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	aF = bU
	goto z
B:
	*(*int32)(unsafe.Add(a, uint32(n))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(Q+E<<2))) = i
	R = base.B2i32(i == 0)
	goto C
D:
	if R != 0 {
		goto a
	}
	if i&3 != 0 {
		goto a
	}
	goto E
F:
	m.StepsLeft = b - 1
	Fn5618(m, C, i)
	a = m.M
	b = m.StepsLeft
	bY = m.G1
	if bY == 1 {
		T = E
		U = R
		V = aG
		W = Q
		X = C
		Y = n
		Z = D
		aa = 2
		goto b
	}
	goto a
G:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 8
	b0 = *(*int32)(unsafe.Add(a, _consts[14]))
	if b0 == 0 {
		goto Y
	}
Z:
	m.G0 = f + 16
	goto H
Y:
	g = *(*int32)(unsafe.Add(a, _consts[6]))
	b1 = *(*int32)(unsafe.Add(a, uint32(g+184)))
	aH = *(*int32)(unsafe.Add(a, uint32(g+44)))
	if b1 != aH {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g+188)))
	b3 = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if b2 != b3 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn10064(m, g, aH)
	a = m.M
	b = m.StepsLeft
g:
	S = g + 48
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	aI = b4 - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = aI
	*(*int32)(unsafe.Add(a, uint32(f+12))) = aI
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if b5 == 0 {
		goto aa
	}
ab:
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(g+44))) = 0
	m.StepsLeft = b - 1
	Fn10046(m, g+40)
	a = m.M
	b = m.StepsLeft
	goto ab
}
func Fn11244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn5194(m, d)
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
	Fn10671(m, d)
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
	bj = *(*int32)(unsafe.Add(a, _consts[75]))
	m.StepsLeft = b - 1
	bk = Fn7591(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	F = bj
	goto W
X:
	m.StepsLeft = b - 1
	Fn5048(m, F, 25386377, j)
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
	bT = Fn10674(m, w, L, N)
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
	cq = Fn10674(m, y, S, T)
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
func Fn11254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Z, aa, ab, ac, ad, ae, af, u, ag, ah, v, w, x, y, g, z int32
	var ai, e, i, aj, j, A, B, C, k, l, c, D, n, o, f, ak int32
	var al, am, an, p, E, F, G, d, H, q, I, J, r, K, L, s int32
	var N, O, ao, P, Q, ap, aq, ar, as, at, au, av, R, aw, ax, ay int32
	var az, aA, aB, aC, S, aD, aE, T, U, t, aF, V, W, aG, aH, aI int32
	var aJ, aK, aL, aM, X, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY int32
	var Y, h int64
	Z = m.G1
	if Z == 2 {
		goto b
	}
	u = 0
c:
	ag = m.G1
	if ag == 0 {
		goto d
	}
e:
	ao = m.G1
	P = 0
	if base.B2i32(ao == P)|base.B2i32(u == P) != 0 {
		goto f
	}
g:
	aT = m.G1
	if aT == 0 {
		goto h
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aU = m.G2
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = 0
	aW = m.G2
	aX = m.G2
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	*(*int32)(unsafe.Add(a, uint32(aW))) = aY + 4
	m.StepsLeft = b
	return 0
b:
	aa = m.G2
	ab = m.G2
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ac - 4
	ad = m.G2
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	u = af
	goto c
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	v = 8
	w = *(*int32)(unsafe.Add(a, uint32(ah+v)))
	x = *(*int32)(unsafe.Add(a, uint32(w+v)))
	y = 16
	g = *(*int32)(unsafe.Add(a, uint32(x+y)))
	Y = *(*int64)(unsafe.Add(a, uint32(g+y)))
	z = base.I32_wrap_i64(Y)
	if z&1 == 0 {
		goto j
	}
	e = base.I32_wrap_i64(int64(uint64(Y)>>40)) & 255
k:
	i = 8
	aj = *(*int32)(unsafe.Add(a, uint32(x+i)))
	j = 4
	A = l1 + j
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(l2+16)))
	k = 2
	l = B - C<<(uint(k)%32)
	*(*int32)(unsafe.Add(a, uint32(A))) = l - j
	c = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	D = 28
	n = c - D
	o = *(*int32)(unsafe.Add(a, uint32(g+i)))
	f = o<<(uint(k)%32) + l
	ak = *(*int32)(unsafe.Add(a, uint32(g+j)))
	if uint32(f+ak<<(uint(k)%32)+D) < uint32(n) {
		goto l
	}
	goto e
j:
	ai = *(*int32)(unsafe.Add(a, uint32(z+4)))
	e = ai
	goto k
l:
	al = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	am = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	p = o - e
	if p <= 0 {
		goto a
	}
	E = p & 7
	if uint32(e-o) <= 4294967288 {
		goto m
	}
	I = 0
n:
	J = 2
	r = B + (e<<2 + I<<(uint(J)%32) - C<<(uint(J)%32))
	K = E
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 2
	L = K - 1
	if L != 0 {
		r = r + 4
		K = L
		goto o
	}
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	s = 8
	N = f + s
	*(*int32)(unsafe.Add(a, uint32(N))) = 286326787
	*(*int32)(unsafe.Add(a, uint32(f+4))) = al
	*(*int64)(unsafe.Add(a, uint32(c-s))) = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	O = 12
	*(*int32)(unsafe.Add(a, uint32(c-O))) = N
	*(*int32)(unsafe.Add(a, uint32(c-20))) = aj
	*(*int32)(unsafe.Add(a, uint32(c-24))) = f + O
	*(*int32)(unsafe.Add(a, uint32(c-16))) = am
	*(*int32)(unsafe.Add(a, uint32(l0+s))) = n
	m.StepsLeft = b
	return 10
m:
	F = 0
	G = F
	d = l + e<<2
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 8589934594
	*(*int64)(unsafe.Add(a, uint32(d))) = h
	*(*int64)(unsafe.Add(a, uint32(d+24))) = h
	*(*int64)(unsafe.Add(a, uint32(d+16))) = h
	H = 8
	*(*int64)(unsafe.Add(a, uint32(d+H))) = h
	q = G - H
	if F-p&2147483640 != q {
		G = q
		d = d + 32
		goto p
	}
	if E == 0 {
		goto a
	}
	I = 0 - q
	goto n
f:
	Q = 0
	ap = m.G1
	if ap == 2 {
		goto q
	}
	R = Q
r:
	aw = m.G1
	if aw == 2 {
		goto s
	}
	S = Q
t:
	aD = m.G1
	if aD == 0 {
		goto u
	}
	t = R
v:
	aF = m.G1
	V = 0
	if base.B2i32(aF == V)|base.B2i32(S == V) != 0 {
		goto w
	}
x:
	aH = m.G1
	if aH == 0 {
		goto y
	}
z:
	aS = m.G1
	if aS == 1 {
		goto i
	}
	goto g
q:
	aq = m.G2
	ar = m.G2
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = as - 4
	at = m.G2
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	R = av
	goto r
A:
	aI = m.G2
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 0
	aK = m.G2
	aL = m.G2
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	X = 4
	*(*int32)(unsafe.Add(a, uint32(aK))) = aM + X
	aN = m.G2
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = t
	aP = m.G2
	aQ = m.G2
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aR + X
	goto z
s:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 4
	aA = m.G2
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	S = aC
	goto t
u:
	aE = m.G0
	T = aE - 16
	m.G0 = T
	U = *(*int32)(unsafe.Add(a, _consts[38]))
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = U
	t = U
	goto v
w:
	W = 1
	m.StepsLeft = b - 1
	Fn10804(m, t, W)
	a = m.M
	b = m.StepsLeft
	aG = m.G1
	if aG == W {
		goto A
	}
	goto x
y:
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11401(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aw, ax, ay, az, aA, f, aB, aC, aD, aE, aF, aG, c, V, l int32
	var W, n, o, aH, aI, aJ, aK, aL, aM, aN, g, aO, aP, N, h, p int32
	var aQ, aR, X, Y, O, A, q, aS, r, Z, P, Q, R, aT, aa, aU int32
	var aV, B, C, aW, ab, aX, S, aY, D, d, aZ, ac, a0, a1, a2, a3 int32
	var a4, ad, a5, a6, E, ae, a7, a8, a9, ba, bb, bc, bd, af, be, bf int32
	var T, bg, ag, bh, bi, ah, bj, bk, bl, bm, bn, bo, bp, ai, bq, br int32
	var bs, aj, ak, bt, i, bu, bv, F, bw, al, am, j, s, U, bx, by int32
	var bz, G, bA, bB, bC, bD, an, H, ao, ap, aq, ar, as, at, au, av int32
	var bE, t, I, J, K, L, bF, bG, bH, u, v, w, x, y, z, bI int32
	var bJ, bK, bL, bM, bN, k, bO, bP, bQ int32
	_ = bB
	e = 0
	aw = m.G1
	if aw == 2 {
		goto d
	}
	c = l0
	V = e
	l = e
	W = e
	n = e
	o = e
e:
	aH = m.G1
	if aH == 2 {
		goto f
	}
	g = e
g:
	aO = m.G1
	if aO == 0 {
		goto h
	}
	h = V
	p = W
i:
	aQ = m.G1
	if aQ == 0 {
		goto j
	}
	O = h
	A = l
	q = n
k:
	aS = m.G1
	if aS == 0 {
		goto l
	}
	Q = O
	R = o
m:
	aT = m.G1
	aa = 0
	if base.B2i32(aT == aa)|base.B2i32(g == aa) != 0 {
		goto n
	}
o:
	aV = m.G1
	if aV == 0 {
		goto p
	}
	B = Q
	C = R
q:
	aW = m.G1
	if aW == 0 {
		goto r
	}
	D = c
	d = A
s:
	aZ = m.G1
	if base.B2i32(aZ == 0)|base.B2i32(g == 1) != 0 {
		goto t
	}
	i = q
u:
	bu = m.G1
	if bu == 0 {
		goto v
	}
	F = D
w:
	bw = m.G1
	if bw == 0 {
		goto x
	}
	al = F
	am = B
y:
	j = al
	s = am
	U = C
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = m.G1
	if base.B2i32(bx == 0)|base.B2i32(g == 2) != 0 {
		goto A
	}
	G = U
B:
	bA = m.G1
	if base.B2i32(bA == 0)|base.B2i32(g == 3) != 0 {
		goto C
	}
D:
	bD = m.G1
	if bD == 0 {
		goto E
	}
	aq = j
	ar = s
	as = G
F:
	at = aq
	au = ar
	av = as
G:
	bE = m.G1
	if bE == 0 {
		goto H
	}
	t = at
	I = au
	J = d
	K = i
	L = av
b:
	bF = m.G1
	if base.B2i32(bF == 0)|base.B2i32(g == 4) != 0 {
		goto I
	}
J:
	bH = m.G1
	if bH == 0 {
		goto K
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ax = m.G2
	ay = m.G2
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = az - 24
	aA = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	aC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = aB
	V = aG
	l = aC
	W = aD
	n = aF
	o = aE
	goto e
a:
	bI = m.G2
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = z
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 4
	bN = m.G2
	k = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = y
	bO = m.G2
	bP = m.G2
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ + 24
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
	aP = m.G0
	N = aP - 16
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = c
	h = base.B2i32(c == 0)
	p = N
	goto i
j:
	if h != 0 {
		t = c
		I = h
		J = l
		K = n
		L = o
		goto b
	}
	if c&3 != 0 {
		t = c
		I = h
		J = l
		K = n
		L = o
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR&31 != 12 {
		t = c
		I = h
		J = l
		K = n
		L = o
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = X & -2
	O = Y
	A = Y
	q = X
	goto k
l:
	r = O
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = base.B2i32(r == 27872312)
	if r == 27872312 {
		B = r
		C = Z
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(r+52)))
	if P != 0 {
		r = P
		goto L
	}
	Q = P
	R = Z
	goto m
n:
	m.StepsLeft = b - 1
	Fn5088(m, A, 27872312)
	a = m.M
	b = m.StepsLeft
	aU = m.G1
	if aU == 1 {
		u = c
		v = Q
		w = A
		x = q
		y = R
		z = 0
		goto a
	}
	goto o
p:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ab = c + 20
	if q&1 == 0 {
		goto M
	}
	S = ab
N:
	aY = *(*int32)(unsafe.Add(a, uint32(S)))
	D = aY
	d = S
	goto s
M:
	aX = *(*int32)(unsafe.Add(a, uint32(ab)))
	S = aX
	goto N
t:
	ac = 0
	a0 = m.G1
	if a0 == 2 {
		goto O
	}
	E = D
	ae = ac
P:
	a7 = m.G1
	if a7 == 2 {
		goto Q
	}
	af = ac
R:
	be = m.G1
	if be == 0 {
		goto S
	}
	T = ae
T:
	bg = m.G1
	ag = 0
	if base.B2i32(bg == ag)|base.B2i32(af == ag) != 0 {
		goto U
	}
	ah = E
V:
	bj = m.G1
	if bj == 0 {
		goto W
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ak = 1
	bt = m.G1
	if bt == ak {
		u = D
		v = B
		w = d
		x = q
		y = C
		z = ak
		goto a
	}
	i = aj
	goto u
O:
	a1 = m.G2
	a2 = m.G2
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a3 - 8
	a4 = m.G2
	ad = *(*int32)(unsafe.Add(a, uint32(a4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	E = a5
	ae = a6
	goto P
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
	*(*int32)(unsafe.Add(a, uint32(ai))) = E
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = T
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs + 8
	aj = 0
	goto c
Q:
	a8 = m.G2
	a9 = m.G2
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = ba - 4
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	af = bd
	goto R
S:
	bf = *(*int32)(unsafe.Add(a, _consts[42]))
	T = bf
	goto T
U:
	m.StepsLeft = b - 1
	bh = Fn3976(m, T, E)
	a = m.M
	b = m.StepsLeft
	bi = m.G1
	if bi == 1 {
		goto X
	}
	ah = bh
	goto V
W:
	aj = ah
	goto c
v:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	F = base.B2i32(bv <= 0)
	goto w
x:
	if F != 0 {
		at = F
		au = B
		av = C
		goto G
	}
	al = d + 12
	am = 0
	goto y
A:
	m.StepsLeft = b - 1
	by = Fn11402(m, j)
	a = m.M
	b = m.StepsLeft
	bz = m.G1
	if bz == 1 {
		u = j
		v = s
		w = d
		x = i
		y = U
		z = 2
		goto a
	}
	G = by
	goto B
C:
	m.StepsLeft = b - 1
	bB = Fn3996(m, i, G)
	a = m.M
	b = m.StepsLeft
	bC = m.G1
	if bC == 1 {
		u = j
		v = s
		w = d
		x = i
		y = G
		z = 3
		goto a
	}
	goto D
E:
	an = j + 12
	H = s + 1
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = base.B2i32(H < ao)
	if H < ao {
		j = an
		s = H
		U = ap
		goto z
	}
	aq = an
	ar = H
	as = ap
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p + 12
	m.G0 = p + 16
	m.StepsLeft = b
	return i
I:
	m.StepsLeft = b - 1
	Fn5089(m, t, 25280504)
	a = m.M
	b = m.StepsLeft
	bG = m.G1
	if bG == 1 {
		u = t
		v = I
		w = J
		x = K
		y = L
		z = 4
		goto a
	}
	goto J
K:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if D == 27872956 {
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
	Fn5088(m, e, 27872956)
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
	at = Fn9398(m, j, c, f)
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
	Fn5618(m, d, c)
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
	Fn5618(m, d, f)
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
	Fn5089(m, d, 25223240)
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
	Fn5048(m, E, 25270277, 0)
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
func Fn11593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	i := m.M
	var f, b, c, d, g, j, e, k, h int32
	f = l0 >> 31
	b = l0 ^ f - f
	c = 0
	for {
		a--
		if a < 0 {
			a = base.StepsOut(m, a)
		}
		d = 10
		g = base.I32_div_u_s(b, d)
		j = b - g*d | 48
		*(*uint8)(unsafe.Add(i, uint32(l1-c&255+d))) = uint8(j)
		e = c + 1
		if 9 < uint32(b) {
			b = g
			c = e
			continue
		}
		break
		break
	}
	if l0 < 0 {
		k = 45
		*(*uint8)(unsafe.Add(i, uint32(l1-e&255+10))) = uint8(k)
		h = c + 2
	} else {
		h = e
	}
	m.StepsLeft = a
	return h & 255
}
func Fn11643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[76]))))
	if aD != 0 {
		Z = t
		aa = q
		ab = r
		goto z
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[77]))))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[78])))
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
	aJ = Fn11577(m, p, 24, 4)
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
	Fn11677(m)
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
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 25229245
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 25299022
	*(*int32)(unsafe.Add(a, uint32(h))) = 25340031
	F = h
	goto S
T:
	m.StepsLeft = b - 1
	bp = Fn12643(m, 28475344, 25402235, F)
	a = m.M
	b = m.StepsLeft
	bq = m.G1
	if bq == 1 {
		goto X
	}
	goto U
V:
	m.StepsLeft = b - 1
	Fn12496(m)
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
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 25229245
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25299022
	*(*int32)(unsafe.Add(a, uint32(i))) = 25263823
	G = i
	goto ad
ae:
	m.StepsLeft = b - 1
	bW = Fn12643(m, 28475344, 25402235, G)
	a = m.M
	b = m.StepsLeft
	bX = m.G1
	if bX == 1 {
		goto ai
	}
	goto af
ag:
	m.StepsLeft = b - 1
	Fn12496(m)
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
func Fn12080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var x, y, l, c, z, j, d, n, U, A, B, C, D, o, E, V int32
	var p, q, F, e, G, H, I, r, f, J, k, g, s, W, K, t int32
	var L, N, O, u, P, X, v, w, Q, h, R, S, T, i int32
	var Y, Z, aa, ab int64
	x = 1
	y = int32(*(*uint16)(unsafe.Add(b, uint32(l0))))
	switch y - 89 {
	case 0, 8:
		goto c
	case 1, 2, 3, 4, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35:
		i = x
		goto a
	case 18, 36:
		goto b
	default:
	}
	if y == 17 {
		goto b
	}
	m.StepsLeft = a
	return 1
a:
	m.StepsLeft = a
	return i
c:
	r = *(*int32)(unsafe.Add(b, uint32(l1+288)))
	f = *(*int32)(unsafe.Add(b, uint32(r+16)))
	if f != 0 {
		goto d
	}
e:
	i = 0
	goto a
b:
	l = *(*int32)(unsafe.Add(b, uint32(l1+460)))
	c = *(*int32)(unsafe.Add(b, uint32(l)))
	if c == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(b, uint32(l+8)))
	j = z
	d = 0
	n = c + 3
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	U = *(*int32)(unsafe.Add(b, uint32(j)))
	if l0 == U {
		goto h
	}
	I = d + 1
	if c != I {
		j = j + 4
		d = I
		n = n + 3
		goto g
	}
	i = x
	goto a
f:
	m.StepsLeft = a
	return 1
h:
	A = c - 1
	*(*int32)(unsafe.Add(b, uint32(l))) = A
	if uint32(A) <= uint32(d) {
		goto i
	}
	B = c - d
	if (B-1)&3 != 0 {
		goto j
	}
	q = d
k:
	if uint32(B-2) < 3 {
		goto l
	}
	F = q ^ -1 + c
	e = z + q<<2
m:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 4
	Y = *(*int64)(unsafe.Add(b, uint32(e+G)))
	*(*int64)(unsafe.Add(b, uint32(e))) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(e+12)))
	*(*int64)(unsafe.Add(b, uint32(e+8))) = Z
	H = F - G
	if H != 0 {
		F = H
		e = e + 16
		goto m
	}
	m.StepsLeft = a
	return 1
i:
	m.StepsLeft = a
	return 1
j:
	C = 0
	D = C
	o = j
n:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	E = o + 4
	V = *(*int32)(unsafe.Add(b, uint32(E)))
	*(*int32)(unsafe.Add(b, uint32(o))) = V
	p = D - 1
	if C-n&3 != p {
		D = p
		o = E
		goto n
	}
	q = d - p
	goto k
l:
	m.StepsLeft = a
	return 1
d:
	J = *(*int32)(unsafe.Add(b, uint32(r+24)))
	k = J
	g = 0
	s = f + 3
o:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = *(*int32)(unsafe.Add(b, uint32(k)))
	if l0 == W {
		goto p
	}
	T = g + 1
	if f != T {
		k = k + 4
		g = T
		s = s + 3
		goto o
	}
	goto e
p:
	K = f - 1
	*(*int32)(unsafe.Add(b, uint32(r+16))) = K
	t = 0
	if uint32(K) <= uint32(g) {
		i = t
		goto a
	}
	L = f - g
	if (L-1)&3 != 0 {
		goto q
	}
	w = g
r:
	if uint32(L-2) < 3 {
		i = t
		goto a
	}
	Q = w ^ -1 + f
	h = J + w<<2
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	R = 4
	aa = *(*int64)(unsafe.Add(b, uint32(h+R)))
	*(*int64)(unsafe.Add(b, uint32(h))) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(h+12)))
	*(*int64)(unsafe.Add(b, uint32(h+8))) = ab
	S = Q - R
	if S != 0 {
		Q = S
		h = h + 16
		goto s
	}
	i = t
	goto a
q:
	N = 0
	O = N
	u = k
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	P = u + 4
	X = *(*int32)(unsafe.Add(b, uint32(P)))
	*(*int32)(unsafe.Add(b, uint32(u))) = X
	v = O - 1
	if N-s&3 != v {
		O = v
		u = P
		goto t
	}
	w = g - v
	goto r
}
func Fn12105(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn12553(m, 25373338, 25298670, 723, 25249224)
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
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[79]))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+uint32(_consts[80]))))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = a2 - aa
	*(*int32)(unsafe.Add(a, uint32(t))) = aa + 27888752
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
	Fn11649(m, n, p, o, l, 91, f)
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
	Fn11948(m, b)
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj*12)+uint32(_consts[81])))
	E = h & 4
	F = (i + 1) & 65535
	G = f + 8
	H = bk
	goto v
w:
	m.StepsLeft = c - 1
	Fn11988(m, G, b, H, E, 97, F)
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
func Fn12515(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, aZ, a0, a1, a2, a3, j, a4, a5, a6, a7, a8, t, aa, I, ab int32
	var ac, a9, ba, bb, bc, bd, be, bf, J, bg, bh, K, u, f, v, bi int32
	var ad, ae, bj, bk, k, bl, L, bm, bn, N, O, g, bo, P, bp, bq int32
	var br, bs, bt, w, bu, bv, bw, bx, l, n, x, y, by, bz, bA, bB int32
	var bC, bD, bE, Q, bF, bG, af, bH, bI, ag, bJ, bK, R, bL, z, bM int32
	var bN, ah, bO, ai, bP, aj, ak, bQ, bR, bS, bT, bU, bV, A, bW, bX int32
	var bY, S, al, bZ, am, b0, b1, d, b2, B, b3, C, b4, an, D, b5 int32
	var T, h, ao, ap, aq, ar, U, as, at, au, V, av, aw, b6, o, E int32
	var c, b7, b8, ax, ay, az, aA, b9, aB, aC, ca, F, cb, G, cc, aD int32
	var H, cd, W, i, aE, aF, aG, aH, X, aI, aJ, aK, Y, aL, aM, ce int32
	var p, aN, aO, aP, Z, aQ, aR, q, cf, aS, cg, ch, ci, cj, ck, cl int32
	var cm, aT, r, cn, aU, aV, aW, aX, aY, co, cp, cq, cr, cs, ct, s int32
	var cu, cv, cw int32
	_, _, _ = cg, ci, cj
	e = 0
	aZ = m.G1
	if aZ == 2 {
		goto j
	}
	t = l0
	aa = e
	I = e
	ab = e
	ac = e
k:
	a9 = m.G1
	if a9 == 2 {
		goto l
	}
	J = e
m:
	bg = m.G1
	if bg == 0 {
		goto n
	}
	u = aa
	f = ab
	v = ac
o:
	bi = m.G1
	ad = 0
	if base.B2i32(bi == ad)|base.B2i32(J == ad) != 0 {
		goto p
	}
	k = t
q:
	bl = m.G1
	if bl != 0 {
		goto r
	}
	L = base.B2i32(k == -1)
s:
	bm = m.G1
	if bm == 0 {
		goto t
	}
	N = L
	O = I
	g = v
u:
	bo = m.G1
	if base.B2i32(bo == 0)|base.B2i32(J == 1) != 0 {
		goto v
	}
	am = k
w:
	b0 = m.G1
	if b0 == 0 {
		goto x
	}
	aT = g
y:
	r = aT
a:
	cn = m.G1
	if cn == 0 {
		goto z
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	a0 = m.G2
	a1 = m.G2
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	*(*int32)(unsafe.Add(a, uint32(a0))) = a2 - 20
	a3 = m.G2
	j = *(*int32)(unsafe.Add(a, uint32(a3)))
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	a5 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = a4
	aa = a8
	I = a5
	ab = a6
	ac = a7
	goto k
g:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = aY
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aV
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aW
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = aX
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 20
	m.StepsLeft = b
	return 0
l:
	ba = m.G2
	bb = m.G2
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bc - 4
	bd = m.G2
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	J = bf
	goto m
n:
	bh = m.G0
	K = bh - 160
	m.G0 = K
	u = K + 156
	f = K
	v = -1
	goto o
p:
	ae = 1
	m.StepsLeft = b - 1
	bj = Fn12516(m, t, u, 28745592, 28745596, ae)
	a = m.M
	b = m.StepsLeft
	bk = m.G1
	if bk == ae {
		aU = t
		aV = u
		aW = I
		aX = v
		aY = 0
		goto g
	}
	k = bj
	goto q
r:
	L = u
	goto s
t:
	if L != 0 {
		r = v
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, _consts[82]))
	N = bn
	O = f + 8
	g = -1
	goto u
v:
	P = 0
	bp = m.G1
	if bp == 2 {
		goto A
	}
	l = k
	n = N
	x = O
	y = P
B:
	by = m.G1
	if by == 2 {
		goto C
	}
	Q = P
D:
	bF = m.G1
	bG = m.G1
	if bG != 0 {
		goto E
	}
	af = base.B2i32(l == -2)
F:
	if bF|af == 0 {
		goto G
	}
H:
	bI = m.G1
	ag = 0
	if base.B2i32(bI == ag)|base.B2i32(Q == ag) != 0 {
		goto I
	}
	R = l
J:
	bL = m.G1
	if bL == 0 {
		goto K
	}
	z = R
L:
	bM = m.G1
	if base.B2i32(bM == 0)|base.B2i32(Q == 1) != 0 {
		goto M
	}
	ai = z
N:
	bP = m.G1
	if bP == 0 {
		goto O
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	al = 1
	bZ = m.G1
	if bZ == al {
		aU = k
		aV = N
		aW = O
		aX = g
		aY = al
		goto g
	}
	am = S
	goto w
A:
	bq = m.G2
	br = m.G2
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bs - 16
	bt = m.G2
	w = *(*int32)(unsafe.Add(a, uint32(bt)))
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	bv = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(w)+12))
	l = bu
	n = bv
	x = bw
	y = bx
	goto B
h:
	bQ = m.G2
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = ak
	bS = m.G2
	bT = m.G2
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU + 4
	bV = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(A))) = aj
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = y
	bW = m.G2
	bX = m.G2
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	*(*int32)(unsafe.Add(a, uint32(bW))) = bY + 16
	S = 0
	goto f
C:
	bz = m.G2
	bA = m.G2
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = bB - 4
	bC = m.G2
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	Q = bE
	goto D
E:
	af = P
	goto F
G:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bH != 47 {
		z = l
		goto L
	}
	goto H
I:
	m.StepsLeft = b - 1
	bJ = Fn12540(m, n, x, y)
	a = m.M
	b = m.StepsLeft
	bK = m.G1
	if bK == 1 {
		aj = l
		ak = 0
		goto h
	}
	R = bJ
	goto J
K:
	S = R
	goto f
M:
	m.StepsLeft = b - 1
	bN = Fn12503(m, z, n, x, y)
	a = m.M
	b = m.StepsLeft
	ah = 1
	bO = m.G1
	if bO == ah {
		aj = z
		ak = ah
		goto h
	}
	ai = bN
	goto N
O:
	S = ai
	goto f
x:
	if am == -1 {
		r = g
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if b1&61440 != 16384 {
		goto P
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+156))
	if d&3 == 0 {
		h = d
		goto b
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if b2 == 0 {
		goto Q
	}
	B = d + 1
	if B&3 == 0 {
		h = B
		goto b
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if b3 == 0 {
		o = B
		goto c
	}
	C = d + 2
	if C&3 == 0 {
		h = C
		goto b
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if b4 == 0 {
		o = C
		goto c
	}
	an = 3
	D = d + an
	if D&an == 0 {
		h = D
		goto b
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if b5 == 0 {
		o = D
		goto c
	}
	T = d + 4
	if T&3 != 0 {
		o = T
		goto c
	}
	h = T
b:
	ao = h - 5
	ap = h - 4
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = 4
	ar = ao + aq
	U = ap + aq
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	at = -2139062144
	if (16843008-as|as)&at == at {
		ao = ar
		ap = U
		goto R
	}
	au = ar
	V = U
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = 1
	aw = au + av
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if b6 != 0 {
		au = aw
		V = V + av
		goto S
	}
	o = aw
c:
	E = o - d
T:
	c = *(*int32)(unsafe.Add(a, _consts[82]))
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if b7 != 46 {
		goto i
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if b8 != 0 {
		goto i
	}
	ax = 1
	ay = 0
	az = E + ax
	aO = az
	aP = az
	Z = ay
	aQ = ax
	aR = ay
U:
	m.StepsLeft = b - 1
	q = Fn12702(m, aO+aR+1)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto V
	}
	cf = 47
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(cf)
	aS = q + 1
	m.StepsLeft = b - 1
	cg = Fn12682(m, aS, d)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto W
	}
X:
	if aQ == 0 {
		goto Y
	}
Z:
	cj = 28475332
	ck = *(*int32)(unsafe.Add(a, _consts[83]))
	*(*int32)(unsafe.Add(a, _consts[83])) = q
	cl = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if cl != 0 {
		goto aa
	}
ab:
	cm = 1
	*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(cm)
	aT = 0
	goto y
P:
	*(*int32)(unsafe.Add(a, _consts[13])) = 54
	r = g
	goto a
Q:
	E = 0
	goto T
i:
	aA = E + 1
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aB = 0
	aC = base.B2i32(b9 != aB)
	if c&3 == aB {
		i = c
		goto d
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ca == 0 {
		goto ac
	}
	F = c + 1
	if F&3 == 0 {
		i = F
		goto d
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if cb == 0 {
		p = F
		goto e
	}
	G = c + 2
	if G&3 == 0 {
		i = G
		goto d
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if cc == 0 {
		p = G
		goto e
	}
	aD = 3
	H = c + aD
	if H&aD == 0 {
		i = H
		goto d
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if cd == 0 {
		p = H
		goto e
	}
	W = c + 4
	if W&3 != 0 {
		p = W
		goto e
	}
	i = W
d:
	aE = i - 5
	aF = i - 4
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = 4
	aH = aE + aG
	X = aF + aG
	aI = *(*int32)(unsafe.Add(a, uint32(X)))
	aJ = -2139062144
	if (16843008-aI|aI)&aJ == aJ {
		aE = aH
		aF = X
		goto ad
	}
	aK = aH
	Y = X
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = 1
	aM = aK + aL
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if ce != 0 {
		aK = aM
		Y = Y + aL
		goto ae
	}
	p = aM
e:
	aN = p - c
af:
	aO = aA + aC
	aP = aA
	Z = aC
	aQ = e
	aR = aN
	goto U
ac:
	aN = 0
	goto af
V:
	*(*int32)(unsafe.Add(a, _consts[13])) = 48
	r = g
	goto a
W:
	ch = 47
	*(*uint8)(unsafe.Add(a, uint32(q+aP))) = uint8(ch)
	goto X
Y:
	m.StepsLeft = b - 1
	ci = Fn12682(m, Z+(E+aS), c)
	a = m.M
	b = m.StepsLeft
	goto Z
aa:
	m.StepsLeft = b - 1
	Fn12705(m, ck)
	a = m.M
	b = m.StepsLeft
	goto ab
z:
	m.G0 = f + 160
	m.StepsLeft = b
	return r
}
func Fn12535(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = 28745628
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
	bS = Fn12516(m, F, G, H, K, aI)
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
	bW = Fn12544(m, F, G, H)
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
	cb = *(*int32)(unsafe.Add(a, _consts[85]))
	cc = *(*int32)(unsafe.Add(a, _consts[86]))
	L = h + 12
	N = cb
	O = 28745620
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
	R = 28745620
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
	cz = Fn12516(m, P, Q, R, U, aS)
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
	cD = Fn12544(m, P, Q, R)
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
	cT = Fn12516(m, V, X, 28745628, 28745632, a1)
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
	cX = *(*int32)(unsafe.Add(a, _consts[85]))
	Y = h + 12
	ao = cX
	ap = 28745620
	goto u
v:
	a2 = 1
	m.StepsLeft = b - 1
	cZ = Fn12516(m, c, Y, 28745620, 28745624, a2)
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
	dn = Fn12485(m, au, Z, av, aw, ax)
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
		*(*int32)(unsafe.Add(a, _consts[13])) = az
		aA = -1
		goto c
	}
	aA = 0
	goto c
D:
	*(*int32)(unsafe.Add(a, _consts[13])) = 44
	a8 = -1
	goto E
F:
	m.G0 = h + 16
	m.StepsLeft = b
	return a9
}
func Fn12536(m *base.Module, l0 int32, l1 int32) int32 {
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
	F = 28745628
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
	bO = Fn12516(m, D, E, F, I, aG)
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
	bS = Fn12544(m, D, E, F)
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
	b7 = *(*int32)(unsafe.Add(a, _consts[85]))
	b8 = *(*int32)(unsafe.Add(a, _consts[86]))
	J = h + 12
	K = b7
	L = 28745620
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
	P = 28745620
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
	cv = Fn12516(m, N, O, P, S, aQ)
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
	cz = Fn12544(m, N, O, P)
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
	cP = Fn12516(m, T, V, 28745628, 28745632, aZ)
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
	cT = *(*int32)(unsafe.Add(a, _consts[85]))
	W = h + 12
	ao = cT
	ap = 28745620
	goto u
v:
	a0 = 1
	m.StepsLeft = b - 1
	cV = Fn12516(m, c, W, 28745620, 28745624, a0)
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
	dh = Fn12489(m, au, av, aw, Y)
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
		*(*int32)(unsafe.Add(a, _consts[13])) = ax
		ay = -1
		goto c
	}
	ay = 0
	goto c
D:
	*(*int32)(unsafe.Add(a, _consts[13])) = 44
	a4 = -1
	goto E
F:
	m.G0 = h + 16
	m.StepsLeft = b
	return a5
}
func Fn12632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, aQ, aR, aS, aT, aU, e, aV, aW, aX, aY, aZ, a0, a1, b, I int32
	var g, ac, ad, ae, J, a2, a3, a4, a5, a6, a7, a8, K, a9, ba, h int32
	var af, bb, ag, bc, v, w, n, L, bd, ah, ai, x, be, bf, bg, bh int32
	var bi, o, bj, bk, bl, bm, bn, N, O, p, aj, ak, bo, bp, bq, br int32
	var bs, bt, bu, al, bv, bw, am, i, an, P, bx, y, by, ao, bz, bA int32
	var Q, bB, bC, ap, R, bD, bE, bF, bG, bH, bI, bJ, q, bK, bL, bM int32
	var aq, bN, z, bO, ar, S, as, bP, at, d, j, A, T, bQ, au, bR int32
	var bS, r, bT, av, U, bU, aw, ax, ay, az, bV, bW, B, C, D, E int32
	var bX, F, bY, bZ, b0, b1, b2, s, b3, b4, b5, b6, b7, V, W, t int32
	var aA, aB, b8, b9, ca, cb, cc, cd, ce, aC, cf, cg, aD, k, aE, X int32
	var ch, G, ci, aF, cj, ck, Y, cl, cm, aG, Z, cn, co, cp, cq, cr int32
	var cs, ct, u, cu, cv, cw, aH, aI, cx, H, cy, aJ, cz, aa, cA, aK int32
	var ab, cB, aL, aM, aN, aO, aP, cC, cD, cE, cF, cG, cH, f, cI, cJ int32
	var cK int32
	l = 0
	aQ = m.G1
	if aQ == 2 {
		goto g
	}
	b = l0
	I = l1
	g = l2
	ac = l
	ad = l
	ae = l
	J = l
h:
	a2 = m.G1
	if a2 == 2 {
		goto i
	}
	K = l
j:
	a9 = m.G1
	if a9 == 0 {
		goto k
	}
	v = I
	w = ac
	n = ad
	L = ae
l:
	bd = m.G1
	ah = 0
	if base.B2i32(bd == ah)|base.B2i32(K == ah) != 0 {
		goto m
	}
	z = v
n:
	bO = m.G1
	if bO == 0 {
		goto o
	}
	S = w
	as = J
p:
	bP = m.G1
	if bP == 0 {
		goto q
	}
	at = S
r:
	d = z
	j = at
	A = L
	T = as
s:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bQ = m.G1
	if bQ == 0 {
		goto t
	}
	B = d
	C = j
	D = A
	E = T
u:
	bX = m.G1
	if base.B2i32(bX == 0)|base.B2i32(K == 1) != 0 {
		goto v
	}
	H = B
w:
	cy = m.G1
	if base.B2i32(cy == 0)&base.B2i32(H != E) != 0 {
		d = H
		j = C
		A = D
		T = E
		goto s
	}
	aJ = H
x:
	cz = m.G1
	if cz != 0 {
		goto y
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aa
	cA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cA + aa
	aK = g
z:
	ab = aK
a:
	cB = m.G1
	if cB == 0 {
		goto A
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
	e = *(*int32)(unsafe.Add(a, uint32(aU)))
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = aV
	I = a1
	g = aW
	ac = aX
	ad = aY
	ae = aZ
	J = a0
	goto h
b:
	cC = m.G2
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	*(*int32)(unsafe.Add(a, uint32(cD))) = aP
	cE = m.G2
	cF = m.G2
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cG + 4
	cH = m.G2
	f = *(*int32)(unsafe.Add(a, uint32(cH)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aM
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = aN
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aO
	cI = m.G2
	cJ = m.G2
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cK + 28
	m.StepsLeft = c
	return 0
i:
	a3 = m.G2
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = a5 - 4
	a6 = m.G2
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	K = a8
	goto j
k:
	ba = m.G0
	h = ba - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = I
	af = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	bb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ag = bb - af
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ag
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	v = bc
	w = ag
	n = h
	L = 2
	goto l
m:
	ai = 2
	x = 0
	be = m.G1
	if be == ai {
		goto B
	}
	N = v
	O = n
	p = ai
	aj = x
	ak = x
C:
	bo = m.G1
	if bo == 2 {
		goto D
	}
	al = x
E:
	bv = m.G1
	if bv == 0 {
		goto F
	}
	i = aj
	an = x
	P = ak
G:
	bx = m.G1
	if bx == 0 {
		goto H
	}
	y = P
I:
	by = m.G1
	ao = 0
	if base.B2i32(by == ao)|base.B2i32(al == ao) != 0 {
		goto J
	}
	Q = p
K:
	bB = m.G1
	if bB == 0 {
		goto L
	}
	ap = y
M:
	R = ap
c:
	bD = m.G1
	if bD == 0 {
		goto N
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	bN = m.G1
	if bN == 1 {
		aL = v
		aM = w
		aN = L
		aO = J
		aP = 0
		goto b
	}
	z = aq
	goto n
B:
	bf = m.G2
	bg = m.G2
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = bh - 20
	bi = m.G2
	o = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	bk = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(o)+16))
	N = bj
	O = bk
	p = bl
	aj = bn
	ak = bm
	goto C
O:
	bE = m.G2
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = 0
	bG = m.G2
	bH = m.G2
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI + 4
	bJ = m.G2
	q = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = i
	bK = m.G2
	bL = m.G2
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bM + 20
	aq = 0
	goto d
D:
	bp = m.G2
	bq = m.G2
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bp))) = br - 4
	bs = m.G2
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	al = bu
	goto E
F:
	bw = m.G0
	am = bw - 16
	m.G0 = am
	i = am
	an = base.B2i32(0 <= p)
	P = -1
	goto G
H:
	if an != 0 {
		*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
		y = i + 12
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 28
	R = P
	goto c
J:
	m.StepsLeft = c - 1
	bz = Fn12481(m, N, O, p, y)
	a = m.M
	c = m.StepsLeft
	bA = m.G1
	if bA == 1 {
		goto O
	}
	Q = bz
	goto K
L:
	if Q == 0 {
		bC = *(*int32)(unsafe.Add(a, uint32(i)+12))
		ap = bC
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = Q
	R = -1
	goto c
N:
	m.G0 = i + 16
	aq = R
	goto d
o:
	ar = g + w
	S = base.B2i32(ar == z)
	as = ar
	goto p
q:
	if S != 0 {
		aJ = z
		goto x
	}
	at = n
	goto r
t:
	if d < 0 {
		goto P
	}
	r = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bT = base.B2i32(uint32(r) < uint32(d))
	if uint32(r) < uint32(d) {
		goto Q
	}
	av = 0
R:
	U = av + j
	bU = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(r) < uint32(d) {
		goto S
	}
	aw = 0
T:
	ax = d - aw
	*(*int32)(unsafe.Add(a, uint32(U))) = bU + ax
	if uint32(r) < uint32(d) {
		goto U
	}
	ay = 4
V:
	az = ay + j
	bV = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = bV - ax
	bW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	B = bW
	C = U
	D = A - bT
	E = T - d
	goto u
P:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bR | 32
	if A == 2 {
		ab = au
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ab = g - bS
	goto a
Q:
	av = 8
	goto R
S:
	aw = r
	goto T
U:
	ay = 12
	goto V
v:
	F = 0
	bY = m.G1
	if bY == 2 {
		goto W
	}
	V = B
	W = C
	t = D
	aA = F
	aB = F
X:
	b8 = m.G1
	if b8 == 2 {
		goto Y
	}
	aC = F
Z:
	cf = m.G1
	if cf == 0 {
		goto aa
	}
	k = aA
	aE = F
	X = aB
ab:
	ch = m.G1
	if ch == 0 {
		goto ac
	}
	G = X
ad:
	ci = m.G1
	aF = 0
	if base.B2i32(ci == aF)|base.B2i32(aC == aF) != 0 {
		goto ae
	}
	Y = t
af:
	cl = m.G1
	if cl == 0 {
		goto ag
	}
	aG = G
ah:
	Z = aG
e:
	cn = m.G1
	if cn == 0 {
		goto ai
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aI = 1
	cx = m.G1
	if cx == aI {
		aL = B
		aM = C
		aN = D
		aO = E
		aP = aI
		goto b
	}
	H = aH
	goto w
W:
	bZ = m.G2
	b0 = m.G2
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b1 - 20
	b2 = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(b2)))
	b3 = *(*int32)(unsafe.Add(a, uint32(s)))
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	V = b3
	W = b4
	t = b5
	aA = b7
	aB = b6
	goto X
aj:
	co = m.G2
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	*(*int32)(unsafe.Add(a, uint32(cp))) = 0
	cq = m.G2
	cr = m.G2
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cs + 4
	ct = m.G2
	u = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(u))) = V
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = k
	cu = m.G2
	cv = m.G2
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	*(*int32)(unsafe.Add(a, uint32(cu))) = cw + 20
	aH = 0
	goto f
Y:
	b9 = m.G2
	ca = m.G2
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = cb - 4
	cc = m.G2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	aC = ce
	goto Z
aa:
	cg = m.G0
	aD = cg - 16
	m.G0 = aD
	k = aD
	aE = base.B2i32(0 <= t)
	X = -1
	goto ab
ac:
	if aE != 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
		G = k + 12
		goto ad
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = 28
	Z = X
	goto e
ae:
	m.StepsLeft = c - 1
	cj = Fn12481(m, V, W, t, G)
	a = m.M
	c = m.StepsLeft
	ck = m.G1
	if ck == 1 {
		goto aj
	}
	Y = cj
	goto af
ag:
	if Y == 0 {
		cm = *(*int32)(unsafe.Add(a, uint32(k)+12))
		aG = cm
		goto ah
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = Y
	Z = -1
	goto e
ai:
	m.G0 = k + 16
	aH = Z
	goto f
y:
	aK = aJ
	goto z
A:
	m.G0 = n + 16
	m.StepsLeft = c
	return ab
}
